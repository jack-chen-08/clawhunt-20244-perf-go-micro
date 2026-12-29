package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

func TestRuleTableShape(t *testing.T) {
	rules := newHarness(t).st.Rules()
	if len(rules) != 200 {
		t.Fatalf("规则条数期望 200，实际 %d", len(rules))
	}
	seen := map[int]bool{}
	universal := 0
	bucket := map[string]int{}
	for i, r := range rules {
		if r.Priority != 1000-i {
			t.Fatalf("规则 %s 的 priority 期望 %d，实际 %d", r.ID, 1000-i, r.Priority)
		}
		if seen[r.Priority] {
			t.Fatalf("priority 出现重复：%d", r.Priority)
		}
		seen[r.Priority] = true
		if r.Channel == "" {
			universal++
		} else {
			bucket[r.Channel]++
		}
	}
	if universal != 20 {
		t.Fatalf("全渠道规则条数期望 20，实际 %d", universal)
	}
	for _, ch := range []string{"wallet", "card", "bank", "cash", "crypto"} {
		if bucket[ch] == 0 {
			t.Fatalf("渠道 %s 一条规则都没有", ch)
		}
	}
}

// lookupStore 构造一个只用于读表结构的 Store。

func TestHealthz(t *testing.T) {
	x := newHarness(t)
	rec := x.do(http.MethodGet, "/v1/healthz", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /v1/healthz 期望 200，实际 %d", rec.Code)
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("healthz 响应不是 JSON：%s", trunc(rec.Body.String()))
	}
	if ok, _ := body["ok"].(bool); !ok {
		t.Fatalf("healthz 期望 ok=true，实际 %s", trunc(rec.Body.String()))
	}
}

func TestNotFound(t *testing.T) {
	x := newHarness(t)
	rec := x.do(http.MethodGet, "/v2/anything", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("未知路径期望 404，实际 %d", rec.Code)
	}
	if code := errCode(t, rec); code != "NOT_FOUND" {
		t.Fatalf("未知路径错误码期望 NOT_FOUND，实际 %q", code)
	}
}

func TestMethodNotAllowed(t *testing.T) {
	x := newHarness(t)
	rec := x.do(http.MethodGet, "/v1/evaluate", "")
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET /v1/evaluate 期望 405，实际 %d", rec.Code)
	}
	if code := errCode(t, rec); code != "METHOD_NOT_ALLOWED" {
		t.Fatalf("错误码期望 METHOD_NOT_ALLOWED，实际 %q", code)
	}
	rec = x.do(http.MethodPost, "/v1/stats", "{}")
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST /v1/stats 期望 405，实际 %d", rec.Code)
	}
}

func TestBadJSON(t *testing.T) {
	x := newHarness(t)
	rec := x.post(`{"items":[{"id":`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("坏 JSON 期望 400，实际 %d", rec.Code)
	}
	if code := errCode(t, rec); code != "BAD_JSON" {
		t.Fatalf("错误码期望 BAD_JSON，实际 %q", code)
	}
	for _, leak := range []string{"invalid character", "unexpected", "EOF", "json:", "cannot unmarshal"} {
		if strings.Contains(rec.Body.String(), leak) {
			t.Fatalf("400 响应体回显了内部错误文本 %q：%s", leak, trunc(rec.Body.String()))
		}
	}
}

func TestEmptyBatch(t *testing.T) {
	x := newHarness(t)
	for _, body := range []string{`{"items":[]}`, `{}`} {
		rec := x.post(body)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("批量为空（body=%s）期望 400，实际 %d", body, rec.Code)
		}
		if code := errCode(t, rec); code != "EMPTY_BATCH" {
			t.Fatalf("错误码期望 EMPTY_BATCH，实际 %q", code)
		}
	}
}

func TestBadItemID(t *testing.T) {
	x := newHarness(t)
	bad := []string{"", "X-001", "I-", "I-1234567", "i-001", "I001", "I-0a1"}
	for _, id := range bad {
		rec := x.post(batchBody([]Item{Item{ID: id, Amount: 5000, Channel: "wallet"}}))
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("非法 id %q 期望 400，实际 %d", id, rec.Code)
		}
		if code := errCode(t, rec); code != "BAD_ITEM_ID" {
			t.Fatalf("id=%q 错误码期望 BAD_ITEM_ID，实际 %q", id, code)
		}
	}
	// 整批里只要有一条非法就整批拒。
	rec := x.post(batchBody([]Item{
		{ID: "I-001", Amount: 5000, Channel: "wallet"},
		{ID: "bad", Amount: 5000, Channel: "wallet"},
	}))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("含一条非法 id 的批次期望 400，实际 %d", rec.Code)
	}
}

func TestBadChannel(t *testing.T) {
	x := newHarness(t)
	for _, ch := range []string{"", "paypal", "WALLET", "wallet2"} {
		rec := x.post(batchBody([]Item{Item{ID: "I-001", Amount: 5000, Channel: ch}}))
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("非法渠道 %q 期望 400，实际 %d", ch, rec.Code)
		}
		if code := errCode(t, rec); code != "BAD_CHANNEL" {
			t.Fatalf("渠道 %q 错误码期望 BAD_CHANNEL，实际 %q", ch, code)
		}
	}
}

func TestBadAmount(t *testing.T) {
	x := newHarness(t)
	for _, amt := range []int{0, -1, -5000, 100000001, 200000000} {
		rec := x.post(batchBody([]Item{Item{ID: "I-001", Amount: amt, Channel: "wallet"}}))
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("非法金额 %d 期望 400，实际 %d", amt, rec.Code)
		}
		if code := errCode(t, rec); code != "BAD_AMOUNT" {
			t.Fatalf("金额 %d 错误码期望 BAD_AMOUNT，实际 %q", amt, code)
		}
	}
	// 边界值合法。
	rec := x.post(batchBody([]Item{Item{ID: "I-001", Amount: 100000000, Channel: "wallet"}}))
	if rec.Code != http.StatusOK {
		t.Fatalf("金额取上限 100000000 期望 200，实际 %d", rec.Code)
	}
}

func TestTooManyTags(t *testing.T) {
	x := newHarness(t)
	six := []string{"a", "b", "c", "d", "e", "f"}
	rec := x.post(batchBody([]Item{Item{ID: "I-001", Amount: 5000, Channel: "wallet", Tags: six}}))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("6 个标签期望 400，实际 %d", rec.Code)
	}
	if code := errCode(t, rec); code != "BAD_TAGS" {
		t.Fatalf("错误码期望 BAD_TAGS，实际 %q", code)
	}
	rec = x.post(batchBody([]Item{Item{ID: "I-001", Amount: 5000, Channel: "wallet", Tags: six[:5]}}))
	if rec.Code != http.StatusOK {
		t.Fatalf("5 个标签期望 200，实际 %d", rec.Code)
	}
}

func TestNoMatchDefault(t *testing.T) {
	x := newHarness(t)
	items := []Item{Item{ID: "I-777", Amount: 1, Channel: "wallet", Tags: []string{}}}
	got := x.mustEvaluate(items)
	if got.Count != 1 || len(got.Results) != 1 {
		t.Fatalf("count/长度期望 1，实际 count=%d len=%d", got.Count, len(got.Results))
	}
	r := got.Results[0]
	if r.Rule != "" || r.Decision != "allow" || r.Priority != 0 {
		t.Fatalf("无命中期望 rule=\"\" decision=\"allow\" priority=0，实际 %+v", r)
	}
}

func TestPriorityOrder(t *testing.T) {
	x := newHarness(t)
	items := []Item{
		{ID: "I-150", Amount: 30000, Channel: "card", Tags: []string{"vip-9"}},
		{ID: "I-250", Amount: 60000, Channel: "bank", Tags: []string{"new-user", "night"}},
		{ID: "I-4050", Amount: 12000, Channel: "crypto", Tags: []string{"promo-x"}},
		{ID: "I-999", Amount: 88000, Channel: "cash", Tags: []string{"risk-2"}},
		{ID: "I-100", Amount: 25000, Channel: "wallet", Tags: []string{"night", "vip-9"}},
	}
	got := x.mustEvaluate(items)
	x.assertOracle(items, got.Results)
	// 必须真的出现「多条规则同时命中、取优先级最高」的情形。
	multi := 0
	for _, it := range items {
		n := 0
		for _, r := range x.rs {
			if r.Channel != "" && r.Channel != it.Channel {
				continue
			}
			if it.Amount < r.MinAmount || (r.MaxAmount != 0 && it.Amount > r.MaxAmount) {
				continue
			}
			if r.TagPrefix != "" { continue }
			if r.re != nil && !r.re.MatchString(it.ID) { continue }
			n++
		}
		if n > 1 { multi++ }
	}
	if multi == 0 {
		t.Fatalf("用例设计失效：没有出现多规则同时命中的事件")
	}
}

func TestResultsOrderPreserved(t *testing.T) {
	x := newHarness(t)
	items := []Item{
		{ID: "I-005", Amount: 30000, Channel: "wallet", Tags: []string{"new-user"}},
		{ID: "I-002", Amount: 88000, Channel: "crypto", Tags: []string{"vip-9"}},
		{ID: "I-004", Amount: 12000, Channel: "bank", Tags: nil},
		{ID: "I-001", Amount: 45000, Channel: "card", Tags: []string{"night"}},
		{ID: "I-003", Amount: 25000, Channel: "cash", Tags: []string{"promo-x"}},
	}
	got := x.mustEvaluate(items)
	x.assertOracle(items, got.Results)
}

func TestOracleBatch(t *testing.T) {
	x := newHarness(t)
	items := genItems(400)
	got := x.mustEvaluate(items)
	if got.Count != len(items) {
		t.Fatalf("count 期望 %d，实际 %d", len(items), got.Count)
	}
	x.assertOracle(items, got.Results)
}

func TestTagPrefixEffect(t *testing.T) {
	x := newHarness(t)
	withTag := []Item{Item{ID: "I-777", Amount: 20000, Channel: "wallet", Tags: []string{"new-user"}}}
	without := []Item{Item{ID: "I-777", Amount: 20000, Channel: "wallet", Tags: []string{}}}
	a := x.mustEvaluate(withTag)
	b := x.mustEvaluate(without)
	x.assertOracle(withTag, a.Results)
	x.assertOracle(without, b.Results)
	if a.Results[0].Rule == b.Results[0].Rule {
		t.Fatalf("带 new- 前缀标签与不带时命中了同一条规则 %q，标签前缀条件没有生效", a.Results[0].Rule)
	}
}

func TestPatternEffect(t *testing.T) {
	x := newHarness(t)
	items := []Item{
		{ID: "I-150", Amount: 10000, Channel: "bank", Tags: []string{"vip-9"}},
		{ID: "I-777", Amount: 10000, Channel: "bank", Tags: []string{"vip-9"}},
	}
	got := x.mustEvaluate(items)
	x.assertOracle(items, got.Results)
	if got.Results[0].Rule == got.Results[1].Rule {
		t.Fatalf("id 命中正则（I-150）与不命中正则（I-777）得到了同一条规则 %q，正则条件没有生效", got.Results[0].Rule)
	}
	if got.Results[0].Rule == "" || got.Results[1].Rule == "" {
		t.Fatalf("两条事件都应命中规则，实际 %q / %q", got.Results[0].Rule, got.Results[1].Rule)
	}
}

func TestAmountBoundary(t *testing.T) {
	x := newHarness(t)
	cases := []Item{
		{ID: "I-777", Amount: 20000, Channel: "wallet", Tags: []string{}},
		{ID: "I-777", Amount: 20001, Channel: "wallet", Tags: []string{}},
		{ID: "I-777", Amount: 25000, Channel: "wallet", Tags: []string{"new-user"}},
		{ID: "I-777", Amount: 45000, Channel: "wallet", Tags: []string{"new-user"}},
		{ID: "I-777", Amount: 45001, Channel: "wallet", Tags: []string{"new-user"}},
	}
	got := x.mustEvaluate(cases)
	x.assertOracle(cases, got.Results)
}

func TestDeterminism(t *testing.T) {
	items := genItems(60)
	body := batchBody(items)
	x := newHarness(t)
	first := x.post(body).Body.String()
	second := x.post(body).Body.String()
	if first != second {
		t.Fatalf("同一批次两次请求的响应不一致：\n%s\n%s", trunc(first), trunc(second))
	}
}

func TestStatsEndpoint(t *testing.T) {
	x := newHarness(t)
	items := genItems(3)
	x.mustEvaluate(items)
	rec := x.do(http.MethodGet, "/v1/stats", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /v1/stats 期望 200，实际 %d", rec.Code)
	}
	var s struct {
		PatternCompiles int64 `json:"pattern_compiles"`
		RuleEvals       int64 `json:"rule_evals"`
		Requests        int64 `json:"requests"`
		Items           int64 `json:"items"`
		Rejected        int64 `json:"rejected"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &s); err != nil {
		t.Fatalf("stats 响应不是 JSON：%s", trunc(rec.Body.String()))
	}
	st := x.stats()
	if s.Requests != st.Requests || s.Items != st.Items || s.RuleEvals != st.RuleEvals ||
		s.PatternCompiles != st.PatternCompiles || s.Rejected != st.Rejected {
		t.Fatalf("stats 端点与 Store.Stats() 不一致：端点 %+v，Store %+v", s, st)
	}
	if s.Requests != 1 || s.Items != 3 {
		t.Fatalf("一次 3 条请求后期望 requests=1 items=3，实际 requests=%d items=%d", s.Requests, s.Items)
	}
}
