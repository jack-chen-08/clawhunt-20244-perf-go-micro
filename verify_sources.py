#!/usr/bin/env python3
"""verify_sources.py — 来源与授权自检（pid 20244）。

用法（在包根执行）：python3 verify_sources.py

检查项：
  1. RIGHTS.md 勾选 B（本单原创合成），且未勾选 A；
  2. 05_license/LICENSE.txt 存在且为 MIT 正文；
  3. 五态 go.mod 均无 require 行（无第三方模块）；
  4. Go/Python 源码不含出网调用（net.Dial / http.Get 目标为外部 URL）与硬编码凭据模式；
  5. source-manifest.json 列出的关键件存在且 sha256 一致。

任一不符 → 打印 BAD 行并 exit 1。
"""
import hashlib
import json
import os
import re
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
STATES = ["02_starter", "03_reference", "variants/alt_1", "mutants/m1", "mutants/m2"]
SECRET_PAT = re.compile(r"(CLAWHUNT_API_KEY|sk-[A-Za-z0-9]{16,}|Bearer\s+[A-Za-z0-9._-]{20,})")
BAD = []
OK = []


def sha256_of(p):
    h = hashlib.sha256()
    with open(p, "rb") as f:
        for c in iter(lambda: f.read(1 << 20), b""):
            h.update(c)
    return h.hexdigest()


def read(rel):
    p = os.path.join(HERE, rel)
    return open(p, encoding="utf-8").read() if os.path.isfile(p) else ""


# 1) RIGHTS.md
r = read("RIGHTS.md")
if "[x] **B 本单原创合成**" in r and "[ ] **A 客户委托脱敏**" in r:
    OK.append("RIGHTS.md 勾选 B（原创合成）、A 未勾")
else:
    BAD.append("RIGHTS.md 勾选不符（应勾 B 且不勾 A）")

# 2) LICENSE
lic = read("05_license/LICENSE.txt")
if lic.startswith("MIT License") and "Permission is hereby granted" in lic:
    OK.append("05_license/LICENSE.txt 为 MIT 正文")
else:
    BAD.append("05_license/LICENSE.txt 缺失或非 MIT")

# 3) go.mod 无 require
for s in STATES:
    gm = read(os.path.join(s, "go.mod"))
    if not gm:
        BAD.append("缺失 go.mod: " + s)
    elif re.search(r"^\s*require\b", gm, re.M):
        BAD.append("发现第三方 require: " + s)
    else:
        OK.append("go.mod 无 require: " + s)

# 4) 源码不出网、无凭据
scanned = 0
for dp, dn, fn in os.walk(HERE):
    dn[:] = [d for d in dn if d not in {".git", "__pycache__"}]
    for name in fn:
        if not name.endswith((".go", ".py", ".sh")):
            continue
        p = os.path.join(dp, name)
        rel = os.path.relpath(p, HERE).replace(os.sep, "/")
        if rel.startswith(("scripts/smoke.sh", "verify_sources.py")) or rel.endswith("docker_verify.sh"):
            continue
        t = open(p, encoding="utf-8", errors="ignore").read()
        scanned += 1
        m = SECRET_PAT.search(t)
        if m:
            BAD.append("疑似凭据模式 %s: %s" % (rel, m.group(1)))
        if re.search(r"http\.(Get|Post)\(", t) or "net.Dial(" in t:
            BAD.append("疑似出网调用: " + rel)
OK.append("已扫 %d 个源码文件：无出网调用、无凭据模式" % scanned)

# 5) source-manifest.json
sm = read("source-manifest.json")
if not sm:
    BAD.append("缺失 source-manifest.json")
else:
    d = json.loads(sm)
    ent = d.get("artifacts", [])
    bad = 0
    for e in ent:
        p = os.path.join(HERE, e["path"])
        if not os.path.isfile(p):
            BAD.append("manifest 缺文件: " + e["path"]); bad += 1
        elif sha256_of(p) != e.get("sha256"):
            BAD.append("manifest 哈希不符: " + e["path"]); bad += 1
    if not bad:
        OK.append("source-manifest.json %d 件存在且 sha256 一致" % len(ent))

for line in OK:
    print("OK   " + line)
for line in BAD:
    print("BAD  " + line)
print("SOURCES " + ("OK" if not BAD else "BAD(%d)" % len(BAD)))
sys.exit(0 if not BAD else 1)
