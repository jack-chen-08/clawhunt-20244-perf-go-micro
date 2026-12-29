# 溯源说明（PROVENANCE）

## 一、交付物身份

- pid：20244
- 题型：B5 性能优化 · Go 微服务 · 中等（`rulechk` 风控规则命中服务）
- 交付形态：完整题包（任务说明 + 初始 workspace + 参考解 + verifier + 五态证据）

## 二、构建链路（本单如何从零产出）

1. 对齐客户 5 项 acceptance_criteria，设计题域「风控规则命中服务」：POST 批量支付事件 → 命中规则。
2. 规则表 200 条由 `internal/ruleset/rules.go` 固定公式生成（`i=0..199`，Priority=1000-i，可重算、无随机）。
3. 编写参考解 `03_reference`：新增 `internal/ruleset/engine.go`（模式预编译 + 渠道候选表预排序），
   `internal/httpapi/handler.go` 补校验、上限与计数器。
4. 派生存量：`02_starter`（植入 P1–P6 缺口）、`variants/alt_1`（换索引结构/换读体方式/手写校验）、
   `mutants/m1`（热路径逐条重编译，语义不变性能预算崩）、`mutants/m2`（候选表合并后未重排优先级）。
5. 独立编写 verifier（自带对照实现 oracleEval，只看 HTTP 行为）并实跑落证据。

## 三、五态派生关系与实测

| 目标 | 关系 | 实测 |
|------|------|------|
| 03_reference | 唯一正确基准 | 26/26（PASS） |
| 02_starter | 参考解删改 P1–P6 → 缺口 | 16/26（FAIL，10 条红） |
| variants/alt_1 | 换索引结构/读体方式/手写校验，行为等价 | 26/26（PASS） |
| mutants/m1 | 热路径逐条重编译模式 | 25/26（FAIL，仅 TestPerfPatternCompilesBudget 红） |
| mutants/m2 | 渠道候选表合并后未重排优先级 | 18/26（FAIL，8 条红） |

## 四、证据清单

- `evidence/run_starter.txt` / `run_reference.txt` / `run_alt_1.txt` / `run_m1.txt` / `run_m2.txt`：逐态实跑输出（真实运行，非手写）。
- `evidence/matrix_four_state.json`：五目标矩阵汇总，`all_matched: true`。
- `evidence/smoke_local.txt`：起服务打 healthz / evaluate / 空批 400 / stats 的原始响应。
- `evidence/manifest.json`：schema 1.0，范围台账（03_reference 全量 sha256）+ 8 项 criteria。
- `evidence/SHA256SUMS.txt`：全包文件哈希（`python3 scripts/gen_sha256sums.py . --check` 可验）。
- `evidence/review_scope_20261229.md`、`evidence/review_rights_20261229.md`：两份只读复核记录。

## 五、生成方式披露

题包由 Hermes Agent 辅助起草，全部数字来自本机实跑（Go 1.26.8 / Python 3.13，2026-12-29），
未引用任何客户生产数据或第三方代码。
