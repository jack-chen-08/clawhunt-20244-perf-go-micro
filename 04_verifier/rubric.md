# Verifier 评分口径（rubric · pid 20244 rulechk）

## 定位

`04_verifier/run_verifier.py` 是把 `04_verifier/*_test.go` 注入目标工程临时副本后跑 `go test -count=1`
的验收器；3 个测试文件自带独立对照实现 `oracleEval`（不读被测包匹配代码），
只看 HTTP 行为与 `/v1/stats` 计数器，属「独立设计复核」。用例合计 26 个。

## 判定口径

- 每个 `go test` 用例二态：pass / fail；26 个全过才 exit 0，任一失败 exit 1。
- 结果解析走 `go test -json`：只统计顶层 `Test`（`/` 子测试不计），失败用例名逐个打印。
- 通过判据：`exit 0 且 passed > 0 且 failed == 0`。
- 耗时软闸 `TestPerfLatencySoft` 为 3 秒上限（宽松上限，防机器负载误判红）。

## 分组与覆盖（26）

| 组 | 用例 | 条数 |
|----|------|------|
| 功能 | TestRuleTableShape / TestNoMatchDefault / TestPriorityOrder / TestResultsOrderPreserved / TestOracleBatch / TestTagPrefixEffect / TestPatternEffect / TestAmountBoundary / TestDeterminism | 9 |
| 契约与健壮性 | TestHealthz / TestNotFound / TestMethodNotAllowed / TestBadJSON / TestEmptyBatch / TestBadItemID / TestBadChannel / TestBadAmount / TestTooManyTags / TestBodyTooLarge / TestTooManyItems / TestRejectedCounter / TestStatsEndpoint | 13 |
| 并发 | TestConcurrentEvaluate（16 路并发，结果与串行一致） | 1 |
| 代价 | TestPerfPatternCompilesBudget / TestPerfRuleEvalsBudget / TestPerfLatencySoft | 3 |

## 代价预算（按规则表结构算，不看实现）

- `TestPerfPatternCompilesBudget`：首趟 400 条事件的正则编译增量 ≤ 200（规则总数）；
  **第二趟同一批次增量必须 == 0**。
- `TestPerfRuleEvalsBudget`：`rule_evals` 增量 ≤ `n × (全渠道条数 + 最大渠道桶) + 200`
  （本表 = 20 + 40 = 60 条/事件），n 取 400 与 2000 各跑一次。
- `TestPerfLatencySoft`：预热后 2000 条事件单请求 ≤ 3 秒。
- 校验顺序：体长 → JSON → 空批 → 条数 → 逐条（id → channel → amount → tags），首错即整批拒。

## 反规避设计

- `mutants/m1`（热路径逐条重编译）：语义不变，仅 `TestPerfPatternCompilesBudget` 红 —— 证明代价由计数器锁定，
  不看绝对耗时、也不看代码结构。
- `mutants/m2`（候选表合并后未重排优先级）：红 8 条（TestPriorityOrder / TestResultsOrderPreserved /
  TestOracleBatch / TestTagPrefixEffect / TestPatternEffect / TestAmountBoundary / TestPerfPatternCompilesBudget /
  TestPerfRuleEvalsBudget）—— 证明「只求快不求对」的合并优化被判定正确性抓出。
- `variants/alt_1`（换索引结构、换读体方式、手写 id/渠道校验）：26/26 全绿 —— 证明锁定行为而非实现。

## 四态矩阵预期（实跑见 evidence/matrix_four_state.json）

| 目标 | 预期 | 实测 |
|------|------|------|
| 02_starter | FAIL | 16/26（10 红） |
| 03_reference | PASS | 26/26 |
| variants/alt_1 | PASS | 26/26 |
| mutants/m1 | FAIL | 25/26（1 红） |
| mutants/m2 | FAIL | 18/26（8 红） |
