// Package ruleset 装载风控规则表，并为 HTTP 层提供规则读取与计数器。
package ruleset

import "fmt"

// Rule 是一条风控规则。字段语义（题面口径，不可改）：
//
//	Channel   "" 表示任意渠道，否则只对该渠道生效
//	MinAmount 下界（含），0 表示不设下界
//	MaxAmount 上界（含），0 表示不设上界
//	TagPrefix 非空时要求该笔事件至少有一个标签以它开头
//	Pattern   非空时要求事件 id 命中该正则
type Rule struct {
	ID        string `json:"id"`
	Priority  int    `json:"priority"`
	Decision  string `json:"decision"`
	Channel   string `json:"channel"`
	MinAmount int    `json:"min_amount"`
	MaxAmount int    `json:"max_amount"`
	TagPrefix string `json:"tag_prefix"`
	Pattern   string `json:"pattern"`
}

// Channels 是渠道白名单（请求里出现其它渠道即非法）。
var Channels = []string{"wallet", "card", "bank", "cash", "crypto"}

// tagPrefixes 与 idPatterns 是规则表里会出现的标签前缀与 id 正则（固定表）。
var (
	tagPrefixes = []string{"new-", "night", "vip-", "risk-", "promo-"}
	idPatterns  = []string{
		"^I-1[0-9]{2}$", "^I-2[0-9]{2}$", "^I-3[0-9]{2}$",
		"^I-4[0-9]{3}$", "^I-8[0-9]{3}$", "^I-9[0-9]{2}$",
	}
)

// loadRules 按固定公式生成 200 条规则（无随机、无外部文件、可重算）。
// 规则表结构：20 条全渠道（Channel==""，即 i%10==0）+ 180 条单渠道；
// 优先级 Priority=1000-i，全部互不相同，r.Rules() 按 ID 升序返回。
func loadRules() []Rule {
	rules := make([]Rule, 0, 200)
	for i := 0; i < 200; i++ {
		r := Rule{
			ID:       fmt.Sprintf("R-%03d", i+1),
			Priority: 1000 - i,
		}
		switch {
		case i%7 == 0:
			r.Decision = "block"
		case i%3 == 0:
			r.Decision = "review"
		default:
			r.Decision = "allow"
		}
		if i%10 == 0 {
			r.Channel = ""
		} else {
			r.Channel = Channels[i%5]
		}
		r.MinAmount = (i % 12) * 5000
		r.MaxAmount = r.MinAmount + 20000 + (i%5)*10000
		if i%6 == 0 {
			r.TagPrefix = tagPrefixes[(i/6)%5]
		}
		if i%4 == 2 {
			r.Pattern = idPatterns[(i/4)%6]
		}
		rules = append(rules, r)
	}
	return rules
}
