package ruleset

import (
	"regexp"
	"sort"
)

// Engine 是热路径用的匹配引擎，做两件事：
//
//	① 模式预编译：规则表里重复出现的 id 正则只在构造时编译一次，之后走 map 查表；
//	② 渠道分桶：为每个渠道预生成「全渠道规则 + 该渠道规则」的候选表，按
//	   (Priority 降序, ID 升序) 排好，逐条判到第一条命中即可返回（优先级最高的那个）。
//
// 两者都不改判定语义，只改评估代价。
type Engine struct {
	store *Store
	re    map[string]*regexp.Regexp
	byCh  map[string][]Rule
}

// NewEngine 构造引擎：编译全部模式（每个不同模式一次），并建好各渠道候选表。
func NewEngine(s *Store) *Engine {
	e := &Engine{
		store: s,
		re:    make(map[string]*regexp.Regexp),
		byCh:  make(map[string][]Rule),
	}
	universal := make([]Rule, 0, 32)
	for _, r := range s.Rules() {
		if r.Pattern != "" {
			if _, ok := e.re[r.Pattern]; !ok {
				if rx, err := s.Compile(r.Pattern); err == nil {
					e.re[r.Pattern] = rx
				}
			}
		}
		if r.Channel == "" {
			universal = append(universal, r)
		} else {
			e.byCh[r.Channel] = append(e.byCh[r.Channel], r)
		}
	}
	sortByPriority(universal)
	e.byCh[""] = universal
	for ch, list := range e.byCh {
		if ch == "" {
			continue
		}
		merged := make([]Rule, 0, len(universal)+len(list))
		merged = append(merged, universal...)
		merged = append(merged, list...)
		sortByPriority(merged)
		e.byCh[ch] = merged
	}
	return e
}

// Candidates 返回该渠道的候选规则（无该渠道配置时退化为全渠道规则）。
func (e *Engine) Candidates(channel string) []Rule {
	if list, ok := e.byCh[channel]; ok {
		return list
	}
	return e.byCh[""]
}

// sortByPriority 按 (Priority 降序, ID 升序) 排序，保证「首条命中即最优」。
func sortByPriority(list []Rule) {
	sort.Slice(list, func(i, j int) bool {
		if list[i].Priority != list[j].Priority {
			return list[i].Priority > list[j].Priority
		}
		return list[i].ID < list[j].ID
	})
}

// Evaluate 在候选表里逐条判到第一条命中即返回（无命中返回 false）。
func (e *Engine) Evaluate(id string, amount int, channel string, tags []string) (Rule, bool) {
	cand := e.Candidates(channel)
	for i := range cand {
		rule := cand[i]
		e.store.CountEval()
		if rule.MinAmount != 0 && amount < rule.MinAmount {
			continue
		}
		if rule.MaxAmount != 0 && amount > rule.MaxAmount {
			continue
		}
		if rule.TagPrefix != "" && !hasPrefixTag(tags, rule.TagPrefix) {
			continue
		}
		if rule.Pattern != "" {
			// m1：每条事件都重新编译一次模式（没有走预编译表）
			rx, err := e.store.Compile(rule.Pattern)
			if err != nil || !rx.MatchString(id) {
				continue
			}
		}
		return rule, true
	}
	return Rule{}, false
}

func hasPrefixTag(tags []string, prefix string) bool {
	for _, t := range tags {
		if len(t) >= len(prefix) && t[:len(prefix)] == prefix {
			return true
		}
	}
	return false
}
