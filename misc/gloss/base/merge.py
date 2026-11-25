# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# merge.py merges a package's translations for Gloss's targets (see
# translate.sh): srcdir pkgdir targetsdir importpath target...
import os, sys, shutil
srcdir, outdir, tdir, path = sys.argv[1:5]
targets = sys.argv[5:]
os.makedirs(outdir, exist_ok=True)
for f in os.listdir(outdir):
    if f.endswith(".gl") or f == "DROP":
        os.remove(os.path.join(outdir, f))
files = {}  # name -> {target: text}
for t in targets:
    d = os.path.join(tdir, t.replace("/", "_"), path.replace("/", "%"))
    if not os.path.isdir(d):
        continue
    for f in os.listdir(d):
        if f.endswith(".gl"):
            files.setdefault(f, {})[t] = open(os.path.join(d, f)).read()
status = 0
for f, by in sorted(files.items()):
    texts = list(by.values())
    if any(x != texts[0] for x in texts[1:]):
        # Report the difference, and keep the first target's.
        print(f"{path}/{f}: the translations differ between targets {', '.join(by)}", file=sys.stderr)
        status = 1
    open(os.path.join(outdir, f), "w").write(texts[0])
gofiles = [f for f in os.listdir(srcdir) if f.endswith(".go") and not f.endswith("_test.go")]
drop = [f for f in gofiles if f[:-3] + ".gl" not in files]
with open(os.path.join(outdir, "DROP"), "w") as w:
    for f in sorted(drop):
        w.write(f + "\n")
sys.exit(status)
