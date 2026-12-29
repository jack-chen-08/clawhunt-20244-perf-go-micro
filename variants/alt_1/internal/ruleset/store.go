package ruleset

import (
	"regexp"
	"sync/atomic"
)

// Stats 是服务运行时计数器（/v1/stats 的输出形状）：
//
//	PatternCompiles 每次调用 Compile 加 1（正则编译次数）
//	RuleEvals       每次「一条规则对一条事件做匹配判断」加 1
//	Requests        收下的 POST /v1/evaluate 请求数（含被拒的）
//	Items           收下的事件条数（含被拒请求里的）
//	Rejected        被拒（4xx）的请求数
type Stats struct {
	PatternCompiles int64 `json:"pattern_compiles"`
	RuleEvals       int64 `json:"rule_evals"`
	Requests        int64 `json:"requests"`
	Items           int64 `json:"items"`
	Rejected        int64 `json:"rejected"`
}

// Store 持有规则表与全部计数器。
type Store struct {
	rules    []Rule
	compiles int64
	evals    int64
	requests int64
	items    int64
	rejected int64
}

// New 装载规则表并返回 Store。
func New() *Store {
	return &Store{rules: loadRules()}
}

// Rules 返回全表（按 ID 升序），调用方不得改切片内容。
func (s *Store) Rules() []Rule { return s.rules }

// Compile 编译一条 id 正则，并给编译计数器加 1。
func (s *Store) Compile(pattern string) (*regexp.Regexp, error) {
	atomic.AddInt64(&s.compiles, 1)
	return regexp.Compile(pattern)
}

// CountEval 给规则评估计数器加 1。
func (s *Store) CountEval() { atomic.AddInt64(&s.evals, 1) }

// CountRequest 记录一次请求与它带的事件条数。
func (s *Store) CountRequest(items int) {
	atomic.AddInt64(&s.requests, 1)
	atomic.AddInt64(&s.items, int64(items))
}

// CountRejected 记录一次被拒请求。
func (s *Store) CountRejected() { atomic.AddInt64(&s.rejected, 1) }

// Stats 读回当前计数器快照。
func (s *Store) Stats() Stats {
	return Stats{
		PatternCompiles: atomic.LoadInt64(&s.compiles),
		RuleEvals:       atomic.LoadInt64(&s.evals),
		Requests:        atomic.LoadInt64(&s.requests),
		Items:           atomic.LoadInt64(&s.items),
		Rejected:        atomic.LoadInt64(&s.rejected),
	}
}
