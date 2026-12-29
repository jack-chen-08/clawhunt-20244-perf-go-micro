package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"
)

// 性能预算：直接按规则表结构算出上限，不看实现做了什么优化。
func TestPerfPatternCompilesBudget(t *testing.T) {
	x := newHarness(t)
	universal, maxBucket := oracleSplit(x.rs)
	if universal+maxBucket == 0 {
		t.Fatalf("oracle 规则表为空")
	}
	items := genItems(400)

	// 第一趟：允许在启动/首趟把规则里的 id 正则编译掉。
	before := x.stats().PatternCompiles
	got := x.mustEvaluate(items)
	x.assertOracle(items, got.Results)
	first := x.stats().PatternCompiles - before
	if first > 200 {
		t.Fatalf("首趟 400 条事件触发了 %d 次正则编译，超过规则总条数 200（说明每条事件都在重新编译模式）", first)
	}

	// 第二趟：同样的批次再来一次，正则编译不得再增长。
	before2 := x.stats().PatternCompiles
	x.mustEvaluate(items)
	second := x.stats().PatternCompiles - before2
	if second != 0 {
		t.Fatalf("第二趟同样批次又触发了 %d 次正则编译，期望 0（模式应由规则表一次性预编译）", second)
	}
}

func TestPerfRuleEvalsBudget(t *testing.T) {
	x := newHarness(t)
	universal, maxBucket := oracleSplit(x.rs)
	bound := universal + maxBucket // 单条事件最多可能碰到的候选规则条数
	if bound <= 0 {
		t.Fatalf("oracle 规则表为空")
	}

	for _, n := range []int{400, 2000} {
		items := genItems(n)
		before := x.stats().RuleEvals
		got := x.mustEvaluate(items)
		if len(got.Results) != n {
			t.Fatalf("批次 %d 条，结果只有 %d 条", n, len(got.Results))
		}
		delta := x.stats().RuleEvals - before
		budget := int64(n*bound) + 200
		if delta > budget {
			t.Fatalf("%d 条事件的规则判定次数 %d，超过预算 %d（每条事件至多 %d 条候选规则）", n, delta, budget, bound)
		}
		x.assertOracle(items, got.Results)
	}
}

func TestPerfLatencySoft(t *testing.T) {
	x := newHarness(t)
	items := genItems(2000)
	body := batchBody(items)
	// 预热一趟，再计时一趟，排除首次编译影响。
	if rec := x.post(body); rec.Code != http.StatusOK {
		t.Fatalf("预热请求期望 200，实际 %d", rec.Code)
	}
	start := time.Now()
	rec := x.post(body)
	elapsed := time.Since(start)
	if rec.Code != http.StatusOK {
		t.Fatalf("计时请求期望 200，实际 %d", rec.Code)
	}
	if elapsed > 3*time.Second {
		t.Fatalf("2000 条事件的单次请求耗时 %v，超过 3s 上限", elapsed)
	}
}

func TestBodyTooLarge(t *testing.T) {
	x := newHarness(t)
	pad := strings.Repeat("x", 1024*1024+1024)
	body := `{"items":[{"id":"I-001","amount":5000,"channel":"wallet","tags":[]}],"pad":"` + pad + `"}`
	rec := x.post(body)
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("请求体超 1MiB 期望 413，实际 %d", rec.Code)
	}
	if code := errCode(t, rec); code != "PAYLOAD_TOO_LARGE" {
		t.Fatalf("错误码期望 PAYLOAD_TOO_LARGE，实际 %q", code)
	}
}

func TestTooManyItems(t *testing.T) {
	x := newHarness(t)
	items := make([]Item, 2001)
	for i := range items {
		items[i] = Item{ID: "I-001", Amount: 5000, Channel: "wallet"}
	}
	rec := x.post(batchBody(items))
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("单批 2001 条期望 413，实际 %d", rec.Code)
	}
	if code := errCode(t, rec); code != "TOO_MANY_ITEMS" {
		t.Fatalf("错误码期望 TOO_MANY_ITEMS，实际 %q", code)
	}
	// 2000 条是允许的上限。
	rec = x.post(batchBody(items[:2000]))
	if rec.Code != http.StatusOK {
		t.Fatalf("单批 2000 条期望 200，实际 %d", rec.Code)
	}
}

func TestRejectedCounter(t *testing.T) {
	x := newHarness(t)
	before := x.stats().Rejected
	x.post(`{"items":[]}`)
	x.post(`{"items":[{"id":"bad","amount":1,"channel":"wallet"}]}`)
	if delta := x.stats().Rejected - before; delta < 2 {
		t.Fatalf("两次被拒请求后 rejected 只增加了 %d，期望 >= 2", delta)
	}
	if delta := x.stats().Items; delta != 0 {
		t.Fatalf("被拒请求不应计入 items，实际 items=%d", delta)
	}
}

func TestConcurrentEvaluate(t *testing.T) {
	x := newHarness(t)
	items := genItems(50)
	body := batchBody(items)
	want := func() []Result {
		return x.mustEvaluate(items).Results
	}()

	const workers = 16
	var wg sync.WaitGroup
	errs := make(chan string, workers)
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			rec := x.post(body)
			if rec.Code != http.StatusOK {
				errs <- "状态码不是 200"
				return
			}
			var out evalResp
			if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
				errs <- "响应不是合法 JSON"
				return
			}
			if len(out.Results) != len(want) {
				errs <- "结果条数不一致"
				return
			}
			for i := range want {
				if out.Results[i] != want[i] {
					errs <- "并发下的判定结果与串行不一致"
					return
				}
			}
		}()
	}
	wg.Wait()
	close(errs)
	for msg := range errs {
		t.Fatalf("并发请求出错：%s", msg)
	}
	st := x.stats()
	if st.Requests != workers+1 {
		t.Fatalf("requests 期望 %d，实际 %d", workers+1, st.Requests)
	}
	if st.Items != int64((workers+1)*len(items)) {
		t.Fatalf("items 期望 %d，实际 %d", (workers+1)*len(items), st.Items)
	}
}
