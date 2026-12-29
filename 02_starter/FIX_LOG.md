# FIX_LOG（初始工程已登记缺口，P1–P6）

本文件是初始工程自带的缺口清单，只写**现象与期望行为**，不写做法。
`internal/httpapi/handler.go` 与 `internal/ruleset/` 里用 `BUG(Pn)` 标在同一位点。

| 编号 | 位点 | 现象 | 期望（契约口径见 01_requirement/需求说明.md） |
|---|---|---|---|
| P1 | handler 判定循环 | 每条事件 × 每条规则都重新编译一次 id 正则 | 同一模式只编译一次，之后复用 |
| P2 | handler 判定循环 | 每条事件都从规则表头扫到表尾 | 每条事件的规则评估次数落在该渠道候选表长度以内 |
| P3 | 读请求体 | 不设上限，超过 1 MiB 的请求体照单全收 | 超 1 MiB 回 413 `PAYLOAD_TOO_LARGE` |
| P4 | 批长度 | 不检查单批条数 | 超 2000 条回 413 `TOO_MANY_ITEMS` |
| P5 | 字段校验 | id / channel / amount / tags 都不校验，脏数据照样进判定 | 逐条校验，整批前缀错误码 400；首条非法即整批拒 |
| P6 | 解码失败 | 把解码器内部错误原文回显给调用方 | 只回 `{"error":"BAD_JSON"}`，状态 400 |

补充口径（starter 已具备、改的时候不要弄坏）：

- 判定语义：条件全满足才命中（channel 空=任意渠道、MinAmount/MaxAmount 含端点且 0 表示不设、
  TagPrefix 要求至少一个标签以它开头、Pattern 要求 id 命中正则）；
  多条命中取 `Priority` 最大，同优先级取 `ID` 最小；无命中回 `{"rule":"","decision":"allow","priority":0}`。
- 结果数组与请求数组同序同长，`count` 等于本批条数。
- 计数器：`rule_evals` 每做一次「规则对事件」的匹配判断加 1；
  `requests`/`items` 含被拒请求；`rejected` 只加在被拒请求上。
- `/v1/healthz` 回 `{"ok":true}`；未知路径 404 `NOT_FOUND`；方法不对 405 `METHOD_NOT_ALLOWED`。
