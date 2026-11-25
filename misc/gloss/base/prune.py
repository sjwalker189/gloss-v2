# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# prune.py removes the imports that the compiler reports unused, reading
# its output (file:line:col: "p" imported and not used) on standard input.
# It prints the number of imports removed.
import os, re, sys
lines = {}
for l in sys.stdin:
    m = re.match(r"\s*(\S+\.gl):(\d+):\d+: \"[^\"]+\" imported (?:as \S+ )?and not used", l.strip())
    if m:
        lines.setdefault(os.path.realpath(m.group(1)), set()).add(int(m.group(2)))
n = 0
for path, nums in lines.items():
    src = open(path).read().split("\n")
    for k in sorted(nums, reverse=True):
        t = src[k - 1].strip()
        if t.startswith("import") or t.startswith('"') or re.match(r'^\w+ "', t):
            del src[k - 1]
            n += 1
    open(path, "w").write("\n".join(src))
print(n)
