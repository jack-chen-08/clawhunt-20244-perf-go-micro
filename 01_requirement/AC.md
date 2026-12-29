# 验收标准对照（客户 AC 5 条 → 本包交付物）

| # | 客户 AC（原文） | 本包怎么满足 | 证据 |
|---|---|---|---|
| 1 | 一道完整的「Go 微服务·性能优化」题：任务说明、初始 workspace、参考解、verifier 齐全 | `01_requirement/需求说明.md`（题面+契约+规则表公式+预算）；`02_starter`（可 build 可起的初始工程，缺口 P1–P6 登记在 `02_starter/FIX_LOG.md`）；`03_reference`（参考解）；`04_verifier/`（4 个 `*_test.go` + `run_verifier.py`，26 个用例） | `evidence/run_starter.txt`、`evidence/run_reference.txt` |
| 2 | 环境能独立启动并稳定复现 | 纯 Go 标准库、无第三方依赖、无网络、无外部数据；规则表公式生成可重算；`scripts/smoke.sh` 起服务打 healthz/evaluate/stats；同一目标重复跑 `run_verifier.py` 结果一致（`-count=1` 禁用缓存） | `evidence/smoke_local.txt`、`evidence/matrix_four_state.json` |
| 3 | verifier 由工程师独立设计复核，覆盖功能与回归，含正确性检查，适用时含性能/交互 | 验收器自带独立对照实现（`04_verifier/verifier_test.go` 的 `oracleEval`，不看被测包匹配代码）；功能 9 例、契约健壮性 13 例、并发 1 例、代价 3 例；独立复核记录两篇 | `evidence/review_scope_20261229.md`、`evidence/review_rights_20261229.md`、`evidence/run_reference.txt`（26/26） |
| 4 | 不完整实现与规避测试不通过；不同正确实现均通过 | 初始工程 16 过/10 红；`mutants/m1`（重编译模式）与 `mutants/m2`（优先级未重排）各被判红；`variants/alt_1`（换索引结构/换读体/手写校验）与参考解同为 26/26 全绿 | `evidence/matrix_four_state.json`、`evidence/run_alt_1.txt`、`evidence/run_m1.txt`、`evidence/run_m2.txt` |
| 5 | 附来源与授权说明 | `SOURCES.md`（全部自研，无第三方素材）、`RIGHTS.md`（勾选 B 原创合成，客户脱敏 A 未勾）、`05_license/LICENSE.txt`（MIT）、`05_license/来源说明.md`、`PROVENANCE.md`（生成方式与时间）、`source-manifest.json` + `verify_sources.py`（可校验） | `verify_sources.py` 输出、`evidence/SHA256SUMS.txt` |

## 四态矩阵（同 `evidence/matrix_four_state.json`）

| 目标 | 期望 | 实测 passed | 实测 failed |
|---|---|---|---|
| 02_starter（初始工程） | 红 | 16 | 10 |
| 03_reference（参考解） | 绿 | 26 | 0 |
| variants/alt_1（另一实现） | 绿 | 26 | 0 |
| mutants/m1（重编译模式） | 红 | 25 | 1 |
| mutants/m2（优先级未重排） | 红 | 18 | 8 |
