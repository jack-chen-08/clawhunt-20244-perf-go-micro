# 运行日志（RUN_LOG）

本包在 Hermes no2 会话（2026-12-29）实跑核对，命令与结果如下，均可复现。

## 1. 构建验证

```bash
cd ~/work/b5/won/20244/pkg
for d in 02_starter 03_reference variants/alt_1 mutants/m1 mutants/m2; do
  (cd "$d" && go build ./...) && echo "$d BUILD_OK"
done
```

结果：5 个模块全部 BUILD_OK（rc=0），仅用 Go 标准库，`go.mod` 无 require 项。

## 2. 验收器实跑（本次复核复跑）

```bash
python3 04_verifier/run_verifier.py --target 03_reference   # passed=26 failed=0 exit=0
python3 04_verifier/run_verifier.py --target 02_starter     # passed=16 failed=10 exit=1
```

starter 的 10 条红用例：TestBadJSON / TestBadItemID / TestBadChannel / TestBadAmount /
TestTooManyTags / TestPerfPatternCompilesBudget / TestPerfRuleEvalsBudget /
TestBodyTooLarge / TestTooManyItems / TestRejectedCounter。

## 3. 四态矩阵

```bash
python3 tools/matrix.py --out evidence/matrix_four_state.json
```

结果（`all_matched: true`）：

```text
02_starter      want=fail  verdict=fail  passed=16 failed=10  ok
03_reference    want=pass  verdict=pass  passed=26 failed=0   ok
variants/alt_1  want=pass  verdict=pass  passed=26 failed=0   ok
mutants/m1      want=fail  verdict=fail  passed=25 failed=1   ok
mutants/m2      want=fail  verdict=fail  passed=18 failed=8   ok
```

## 4. 冒烟

```bash
bash scripts/smoke.sh 18344
```

结果见 `evidence/smoke_local.txt`：healthz `{"ok":true}`；3 条事件 200（I-150→R-003/allow/998、
I-777→无命中、I-4050→R-005/allow/996）；空批 400 `EMPTY_BATCH`；
stats `{"pattern_compiles":6,"rule_evals":44,"requests":2,"items":3,"rejected":1}`。

## 5. 清单与来源校验

```bash
python3 scripts/gen_sha256sums.py . --check
python3 verify_sources.py
```

## 6. 环境

- Go 1.26.8（本机实测），`go.mod` 声明 `go 1.22`，1.22+ 均可构建。
- Python 3.13（验收器与脚本，仅标准库）。
- Docker：`Dockerfile` 为 `golang:1.22` 多阶段构建写法，本机未跑 docker 镜像构建（无 daemon）。
