# 范围复核记录（scope review）

- 复核人：no2（只读复核，不改被测代码）
- 日期：2026-12-29
- 对象：pid 20244 交付包（rulechk · Go 微服务·性能优化）源码与文档

## 覆盖范围

| 目录 | 内容 | 复核结论 |
|------|------|----------|
| 01_requirement | 需求说明（接口契约/规则表公式/校验顺序/计数器口径）+ AC 5 条对照 | 与实现口径一致，校验顺序与错误码逐条可对 |
| 02_starter | 初始 workspace（缺口 P1–P6，`FIX_LOG.md` 登记、代码内 `BUG(Pn)` 标位） | 本次复跑 16/26，10 条红，符合「带缺口」预期 |
| 03_reference | 参考解（`internal/ruleset/engine.go` 模式预编译 + 渠道候选表预排序） | 本次复跑 26/26 全绿，exit 0 |
| variants/alt_1 | 等价实现（换索引结构/换读体方式/手写 id 与渠道校验） | 26/26 全绿，证明锁定行为而非实现 |
| mutants/m1、m2 | 两类规避实现 | 各被抓红（25/26、18/26） |
| 04_verifier | verifier（3 个 `*_test.go` + `run_verifier.py` + rubric） | 26 用例，自带独立对照实现 oracleEval |
| evidence | 五态实跑 + 矩阵 + 冒烟 + manifest + SHA256 清单 | 数字与本次复跑一致 |

## 本次复核动作

1. `python3 04_verifier/run_verifier.py --target 03_reference` → passed=26 failed=0 exit=0
2. `python3 04_verifier/run_verifier.py --target 02_starter` → passed=16 failed=10 exit=1
3. 五态 `go build ./...` 全部 rc=0（02_starter / 03_reference / variants/alt_1 / mutants/m1 / mutants/m2）
4. `python3 scripts/gen_sha256sums.py . --check` → 全量哈希一致
5. `python3 verify_sources.py` → exit 0

## 结论

范围与 5 项 acceptance_criteria 一一对应；四态矩阵实测符合「starter 失败、reference/alt_1 通过、
m1/m2 抓红」。未发现越界素材或未落盘声称。
