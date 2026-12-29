# 20244 · rulechk：风控规则命中服务（Go 微服务 · 性能优化 · 中等）

一单一件。本包是一道可实跑的「Go 微服务 · 性能优化」题：初始工程能编译、能启动、能判出结果，
但在热路径上把 200 条规则每条都重新编译正则、并且对事件逐条做全表扫描；
验收器同时盯正确性（与独立实现的判定答案逐条对拍）与代价（正则编译次数、规则评估次数、并发与健壮性）。

## 题目一句话

把 `POST /v1/evaluate`（批量事件 → 命中的风控规则）做到：**判定语义一字不改，同时把每条事件的
规则评估次数压到渠道候选表以内、把正则编译压到构造期一次**。

## 目录

```
01_requirement/需求说明.md   题面：接口契约、规则表公式、字段校验、计数器口径
01_requirement/AC.md         验收标准 5 条 → 交付物对照表
02_starter/                  初始工程（能 build、能起、能判；热路径与校验有缺口）
03_reference/                参考解（全绿）
04_verifier/                 验收器：verifier_test.go + verifier_func_test.go
                             + verifier_perf_test.go + run_verifier.py
variants/alt_1/              另一套正确实现（换索引结构/换读体方式/手写校验）
mutants/m1/                  变异体 1：热路径逐条重编译模式 → 性能预算红
mutants/m2/                  变异体 2：渠道候选表合并后未重排优先级 → 判定错
tools/matrix.py              四态矩阵跑批（一次跑五个目标并落 json）
scripts/smoke.sh             起服务打接口的冒烟脚本
scripts/gen_sha256sums.py    全包 SHA256 生成/校验
evidence/                    实跑痕迹：run_*.txt / smoke_local.txt / matrix_four_state.json
                             / manifest.json / SHA256SUMS.txt / 两份复核记录
```

## 怎么跑

```
# 1) 验收器打初始工程（应红）
python3 04_verifier/run_verifier.py --target 02_starter

# 2) 验收器打参考解（应 26/26 全绿）
python3 04_verifier/run_verifier.py --target 03_reference

# 3) 四态矩阵一次跑完（starter / reference / alt_1 / m1 / m2）
python3 tools/matrix.py --out evidence/matrix_four_state.json

# 4) 起服务冒烟（healthz → evaluate → stats）
bash scripts/smoke.sh 18344

# 5) 验清单
python3 scripts/gen_sha256sums.py . --check
python3 verify_sources.py
```

`run_verifier.py` 会把 `04_verifier/*_test.go` 拷进目标的临时副本里跑 `go test -count=1`，不改动目标目录。

## 四态矩阵（2026-12-29 实跑，evidence/matrix_four_state.json）

| 目标 | 期望 | 实测 | passed | failed | 抓到的失败用例 |
|---|---|---|---|---|---|
| 02_starter | 红 | 红 | 16 | 10 | TestBadJSON / TestBadItemID / TestBadChannel / TestOracleBatch / TestPerf* 等 |
| 03_reference | 绿 | 绿 | 26 | 0 | — |
| variants/alt_1 | 绿 | 绿 | 26 | 0 | — |
| mutants/m1 | 红 | 红 | 25 | 1 | TestPerfPatternCompilesBudget |
| mutants/m2 | 红 | 红 | 18 | 8 | TestPriorityOrder / TestOracleBatch / TestTagPrefixEffect 等 |

## 验收器盯什么（26 个用例）

- 正确性：`TestOracleBatch`（400 条事件与验收器自带对照实现逐条比对）、`TestPriorityOrder`、
  `TestResultsOrderPreserved`、`TestTagPrefixEffect`、`TestPatternEffect`、`TestAmountBoundary`、
  `TestNoMatchDefault`、`TestDeterminism`、`TestRuleTableShape`。
- 接口与健壮性：healthz / stats / 404 / 405 / 坏 JSON / 空批 / 条数上限（2001 → 413）/
  id 形状 / 渠道白名单 / amount 边界 / 标签数上限 / 请求体上限 1 MiB / 拒绝计数。
- 代价：`TestPerfPatternCompilesBudget`（二次请求后编译计数不增）、`TestPerfRuleEvalsBudget`
  （每条事件评估次数 ≤ 该渠道候选表长度）、`TestPerfLatencySoft`（2000 条事件 3 秒软闸）、
  `TestConcurrentDeterministic`（并发 8 路判定结果一致）。

## 复现环境

Go 1.26（`go.mod` 写 `go 1.22`，1.22+ 均可），无第三方依赖、无网络、无外部数据；
规则表由 `internal/ruleset/rules.go` 的固定公式生成（200 条，可重算）。
Dockerfile 用 `golang:1.22` 多阶段构建，可离线跑单测。

## 边界（诚实说明）

- 性能判定用的是**计数器口径**（编译次数、评估次数）+ 3 秒软闸，不是绝对毫秒数；
  软闸给的是宽松上限，避免机器负载把正确解判红。
- 初始工程与参考解的差异集中在 `internal/ruleset/engine.go`（参考解新增）与
  `internal/httpapi/handler.go`（校验/上限/计数）；starter 的缺口在 `FIX_LOG.md` 段落里已标号。
