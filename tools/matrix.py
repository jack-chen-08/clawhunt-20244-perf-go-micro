#!/usr/bin/env python3
"""四态矩阵：把 04_verifier 依次套到 starter / reference / alt_1 / m1 / m2 上，落一份 json。

用法：python3 tools/matrix.py [--out evidence/matrix_four_state.json]
期望：
  02_starter  verdict=fail（expect fail）
  03_reference verdict=pass（全绿）
  variants/alt_1 verdict=pass（全绿）
  mutants/m1   verdict=fail（被 verifier 抓红）
  mutants/m2   verdict=fail（被 verifier 抓红）
每行带 passed / failed / 首个失败用例，便于核对抓到的缺陷点。
"""
import argparse
import json
import os
import subprocess
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
KIT = os.path.dirname(HERE)
RUNNER = os.path.join(KIT, "04_verifier", "run_verifier.py")

CASES = [
    ("02_starter", "02_starter", "fail", "初始工程：功能与性能缺口都在，应被 verifier 判红"),
    ("03_reference", "03_reference", "pass", "参考解：全绿"),
    ("variants/alt_1", "variants/alt_1", "pass", "另一套正确实现（换索引结构、换读体方式、手写校验）：全绿"),
    ("mutants/m1", "mutants/m1", "fail", "变异体 1：热路径逐条重编译模式，语义不变但性能预算崩"),
    ("mutants/m2", "mutants/m2", "fail", "变异体 2：渠道候选表合并后未重排优先级，命中结果错"),
]


def run_case(rel, tmpdir):
    out = os.path.join(tmpdir, rel.replace("/", "_") + ".json")
    p = subprocess.run([sys.executable, RUNNER, "--target", os.path.join(KIT, rel), "--json", out],
                       capture_output=True, text=True)
    data = {}
    if os.path.isfile(out):
        try:
            data = json.load(open(out, encoding="utf-8"))
        except Exception:
            data = {}
    return {
        "passed": data.get("passed", 0),
        "failed": data.get("failed", 0),
        "failed_cases": data.get("failed_cases", []),
        "stdout_tail": (p.stdout or "").strip().splitlines()[-3:],
    }


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--out", default=os.path.join(KIT, "evidence", "matrix_four_state.json"))
    ap.add_argument("--tmp", default="/tmp/matrix44")
    args = ap.parse_args()
    os.makedirs(args.tmp, exist_ok=True)
    rows, ok = [], True
    for rel, target, want, note in CASES:
        r = run_case(target, args.tmp)
        verdict = "pass" if (r["failed"] == 0 and r["passed"] > 0) else "fail"
        good = (verdict == want)
        ok = ok and good
        rows.append({"case": rel, "want": want, "verdict": verdict, "ok": good,
                     "passed": r["passed"], "failed": r["failed"],
                     "failed_cases": r["failed_cases"][:6], "note": note})
        print("%-16s want=%-4s got=%-4s %s passed=%d failed=%d %s" %
              (rel, want, verdict, "OK" if good else "MISMATCH", r["passed"], r["failed"],
               ",".join(r["failed_cases"][:3])))
    doc = {"kit": KIT, "all_matched": ok, "rows": rows}
    os.makedirs(os.path.dirname(args.out), exist_ok=True)
    with open(args.out, "w", encoding="utf-8") as fh:
        json.dump(doc, fh, ensure_ascii=False, indent=1)
    print("all_matched=%s out=%s" % (ok, args.out))
    sys.exit(0 if ok else 1)


if __name__ == "__main__":
    main()
