package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"rulechk/internal/ruleset"
)

// 验收器独立实现：不复用被测包的匹配逻辑，规则表与判定在这里另写一遍，
// 用它当对照答案（oracle）逐条比对 HTTP 输出；性能预算按规则表结构算出来。

type oracleRule struct {
	ID        string
	Priority  int
	Decision  string
	Channel   string
	MinAmount int
	MaxAmount int
	TagPrefix string
	Pattern   string
	re        *regexp.Regexp
}

func oracleRules() []oracleRule {
	channels := []string{"wallet", "card", "bank", "cash", "crypto"}
	prefixes := []string{"new-", "night", "vip-", "risk-", "promo-"}
	patterns := []string{
		"^I-1[0-9]{2}$", "^I-2[0-9]{2}$", "^I-3[0-9]{2}$",
		"^I-4[0-9]{3}$", "^I-8[0-9]{3}$", "^I-9[0-9]{2}$",
	}
	out := make([]oracleRule, 0, 200)
	for i := 0; i < 200; i++ {
		r := oracleRule{ID: fmt.Sprintf("R-%03d", i+1), Priority: 1000 - i}
		switch {
		case i%7 == 0:
			r.Decision = "block"
		case i%3 == 0:
			r.Decision = "review"
		default:
			r.Decision = "allow"
		}
		if i%10 != 0 {
			r.Channel = channels[i%5]
		}
		r.MinAmount = (i % 12) * 5000
		r.MaxAmount = r.MinAmount + 20000 + (i%5)*10000
		if i%6 == 0 {
			r.TagPrefix = prefixes[(i/6)%5]
		}
		if i%4 == 2 {
			r.Pattern = patterns[(i/4)%6]
			r.re = regexp.MustCompile(r.Pattern)
		}
		out = append(out, r)
	}
	return out
}

func oracleSplit(rs []oracleRule) (universal int, maxBucket int) {
	bucket := map[string]int{}
	for _, r := range rs {
		if r.Channel == "" {
			universal++
		} else {
			bucket[r.Channel]++
		}
	}
	for _, n := range bucket {
		if n > maxBucket {
			maxBucket = n
		}
	}
	return universal, maxBucket
}

func oracleHasPrefix(tags []string, prefix string) bool {
	for _, t := range tags {
		if strings.HasPrefix(t, prefix) {
			return true
		}
	}
	return false
}

// oracleMatch 返回该事件应得的 (rule, decision, priority)。
func oracleMatch(rs []oracleRule, id string, amount int, channel string, tags []string) (string, string, int) {
	bestID, bestDec, bestPri := "", "allow", 0
	for _, r := range rs {
		if r.Channel != "" && r.Channel != channel {
			continue
		}
		if amount < r.MinAmount {
			continue
		}
		if r.MaxAmount != 0 && amount > r.MaxAmount {
			continue
		}
		if r.TagPrefix != "" && !oracleHasPrefix(tags, r.TagPrefix) {
			continue
		}
		if r.re != nil && !r.re.MatchString(id) {
			continue
		}
		if bestID == "" || r.Priority > bestPri || (r.Priority == bestPri && r.ID < bestID) {
			bestID, bestDec, bestPri = r.ID, r.Decision, r.Priority
		}
	}
	return bestID, bestDec, bestPri
}

// genItems 生成确定性批次（固定种子、固定取值池，无随机性）。
func genItems(n int) []Item {
	channels := []string{"wallet", "card", "bank", "cash", "crypto"}
	tagPool := []string{"new-user", "night", "vip-9", "risk-2", "promo-x", "plain"}
	out := make([]Item, 0, n)
	for i := 0; i < n; i++ {
		id := fmt.Sprintf("I-%03d", (i*13)%900+1)
		if i%17 == 0 {
			id = fmt.Sprintf("I-4%03d", (i*29)%900)
		} else if i%23 == 0 {
			id = fmt.Sprintf("I-8%03d", (i*31)%900)
		}
		amount := 1000 + ((i*7919)%200)*500
		if i%11 == 0 {
			amount = ((i * 5) % 12) * 5000
			if amount == 0 {
				amount = 5000
			}
		}
		tags := []string{}
		if i%3 != 2 {
			tags = append(tags, tagPool[i%len(tagPool)])
		}
		if i%7 == 0 {
			tags = append(tags, tagPool[(i+3)%len(tagPool)])
		}
		out = append(out, Item{
			ID:      id,
			Amount:  amount,
			Channel: channels[i%len(channels)],
			Tags:    tags,
		})
	}
	return out
}

type harness struct {
	t  *testing.T
	st *ruleset.Store
	h  http.Handler
	rs []oracleRule
}

func newHarness(t *testing.T) *harness {
	st := ruleset.New()
	srv := NewServer(st)
	if srv == nil {
		t.Fatalf("NewServer 返回 nil")
	}
	return &harness{t: t, st: st, h: srv.Handler(), rs: oracleRules()}
}

func (x *harness) do(method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	x.h.ServeHTTP(rec, req)
	return rec
}

func (x *harness) post(body string) *httptest.ResponseRecorder {
	return x.do(http.MethodPost, "/v1/evaluate", body)
}

func (x *harness) stats() ruleset.Stats {
	return x.st.Stats()
}

func batchBody(items []Item) string {
	b, err := json.Marshal(map[string]any{"items": items})
	if err != nil {
		panic(err)
	}
	return string(b)
}

type evalResp struct {
	Results []Result `json:"results"`
	Count   int      `json:"count"`
}

func (x *harness) mustEvaluate(items []Item) evalResp {
	rec := x.post(batchBody(items))
	if rec.Code != http.StatusOK {
		x.t.Fatalf("POST /v1/evaluate 期望 200，实际 %d，body=%s", rec.Code, trunc(rec.Body.String()))
	}
	var out evalResp
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		x.t.Fatalf("响应不是合法 JSON：%v body=%s", err, trunc(rec.Body.String()))
	}
	return out
}

// assertOracle 逐条比对结果与 oracle。
func (x *harness) assertOracle(items []Item, got []Result) {
	if len(got) != len(items) {
		x.t.Fatalf("结果条数期望 %d，实际 %d", len(items), len(got))
	}
	for i, it := range items {
		wantRule, wantDec, wantPri := oracleMatch(x.rs, it.ID, it.Amount, it.Channel, it.Tags)
		g := got[i]
		if g.ID != it.ID {
			x.t.Fatalf("第 %d 条 id 期望 %s，实际 %s（结果须与请求同序）", i, it.ID, g.ID)
		}
		if g.Rule != wantRule || g.Decision != wantDec || g.Priority != wantPri {
			x.t.Fatalf("第 %d 条（%s amount=%d channel=%s tags=%v）期望 rule=%q decision=%q priority=%d，实际 rule=%q decision=%q priority=%d",
				i, it.ID, it.Amount, it.Channel, it.Tags, wantRule, wantDec, wantPri, g.Rule, g.Decision, g.Priority)
		}
	}
}

func trunc(s string) string {
	if len(s) > 200 {
		return s[:200]
	}
	return s
}

func errCode(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("错误响应不是 JSON：%s", trunc(rec.Body.String()))
	}
	code, _ := body["error"].(string)
	return code
}
