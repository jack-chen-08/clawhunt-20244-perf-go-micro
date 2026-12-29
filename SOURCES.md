# 素材来源说明（SOURCES）

## 一、逐条来源对照（客户 AC 5 条）

| 验收标准 | 素材来源 | 位置 |
|----------|----------|------|
| 1 任务说明、初始 workspace、参考解、verifier 齐全 | 本单原创：题面 `01_requirement/需求说明.md`（接口契约/规则表公式/预算）＋ `01_requirement/AC.md`；初始 workspace `02_starter/`（缺口 P1–P6 登记在 `02_starter/FIX_LOG.md`）；参考解 `03_reference/`；verifier `04_verifier/`（4 个文件、26 用例） | 全包 |
| 2 环境能独立启动并稳定复现 | 原创 Go 服务，仅标准库、无网络、无外部数据；规则表由固定公式生成可重算；`scripts/smoke.sh` 起服务打 healthz/evaluate/stats；`-count=1` 禁缓存 | `README.md`、`RUN_LOG.md`、`scripts/smoke.sh` |
| 3 verifier 独立设计复核，覆盖功能与回归，含正确性 | 原创 verifier `04_verifier/run_verifier.py` + 3 个 `*_test.go`；自带独立对照实现 `oracleEval`（不看被测包匹配代码），与 400 条随机事件逐条比对 | `04_verifier/`、`evidence/review_scope_20261229.md` |
| 4 不完整实现与规避测试不通过，不同正确实现均通过 | 四态矩阵实跑：starter 16/26、reference 26/26、alt_1 26/26、m1 25/26、m2 18/26 | `evidence/matrix_four_state.json`、`evidence/run_*.txt` |
| 5 附来源与授权说明 | `RIGHTS.md`（勾选 B 原创合成）、`SOURCES.md`、`05_license/LICENSE.txt`（MIT）、`05_license/来源说明.md`、`PROVENANCE.md`、`source-manifest.json` + `verify_sources.py` | 根目录、`05_license/` |

## 二、第三方组件

| 组件 | 许可证 | 用途 |
|------|--------|------|
| Go 标准库（net/http、encoding/json、regexp、sort、sync、sync/atomic、testing 等） | BSD-3-Clause（Go 官方发行） | 服务实现与测试，仅调用公开 API |
| Python 3 标准库（argparse/json/shutil/subprocess/tempfile/hashlib） | PSF License | 验收器与清单脚本 |

无其它第三方依赖（各态 `go.mod` 无 require 项），无开源/购买素材需要附版权页。

## 三、素材性质

全部素材（代码、文档、verifier、证据）均为本单原创合成，来源单一、可追溯、无外部未授权内容；
`rulechk` 与规则 `R-001`…`R-200` 均为虚构合成，不对应任何真实机构规则集。
