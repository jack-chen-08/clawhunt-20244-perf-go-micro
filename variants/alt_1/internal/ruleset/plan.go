package ruleset

import "regexp"

// Plan 是匹配引擎的第二套实现：不用 map[string][]Rule 存整条规则，
// 而是把规则表摊平成切片，按「渠道 → 下标表」索引，正则按规则下标单独存一份。
// 判定语义与第一套实现一致：条件全满足才命中；命中后取 (Priority 最大, ID 最小)。
type Plan struct {
	st    *Store
	rules []Rule
	idx   map[string][]int
	rx    map[int]*regexp.Regexp
}

// BuildPlan 建索引：先把每条规则的模式编译一次（只编译一次，键是规则下标），
// 再按渠道收集下标并按优先级排序。
func BuildPlan(st *Store) *Plan {
	p := &Plan{st: st, rules: st.Rules(), idx: map[string][]int{}, rx: map[int]*regexp.Regexp{}}
	for i := range p.rules {
		if pat := p.rules[i].Pattern; pat != "" {
			if rx, err := st.Compile(pat); err == nil {
				p.rx[i] = rx
			}
		}
	}
	keys := []string{"", "wallet", "card", "bank", "cash", "crypto"}
	for _, k := range keys {
		list := make([]int, 0, 64)
		for i := range p.rules {
			if p.rules[i].Channel == "" || (k != "" && p.rules[i].Channel == k) {
				list = append(list, i)
			}
		}
		orderByRank(list, p.rules)
		p.idx[k] = list
	}
	return p
}

// orderByRank 用插入排序按 (Priority 降序, ID 升序) 排列下标（表长 ≤ 60，插入排序足够）。
func orderByRank(list []int, rules []Rule) {
	for i := 1; i < len(list); i++ {
		for j := i; j > 0; j-- {
			a, b := rules[list[j-1]], rules[list[j]]
			swapping := a.Priority < b.Priority || (a.Priority == b.Priority && a.ID > b.ID)
			if !swapping {
				break
			}
			list[j-1], list[j] = list[j], list[j-1]
		}
	}
}

// Evaluate 顺着下标表走一遍，命中的第一条（排序后即最优）直接返回。
func (p *Plan) Evaluate(id string, amount int, channel string, tags []string) (Rule, bool) {
	list, ok := p.idx[channel]
	if !ok {
		list = p.idx[""]
	}
	for _, i := range list {
		r := p.rules[i]
		p.st.CountEval()
		if r.MinAmount > 0 && amount < r.MinAmount {
			continue
		}
		if r.MaxAmount > 0 && amount > r.MaxAmount {
			continue
		}
		if r.TagPrefix != "" && !prefixHit(tags, r.TagPrefix) {
			continue
		}
		if r.Pattern != "" {
			rx := p.rx[i]
			if rx == nil || !rx.MatchString(id) {
				continue
			}
		}
		return r, true
	}
	return Rule{}, false
}

func prefixHit(tags []string, prefix string) bool {
	for _, t := range tags {
		if len(t) >= len(prefix) && t[:len(prefix)] == prefix {
			return true
		}
	}
	return false
}
