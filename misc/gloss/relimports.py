#!/usr/bin/env python3
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

"""relimports.py keeps relative imports meaning the same packages when
directories move.

A map file says which directories moved: a line is "from<TAB>to", both
from the tree's root, and the longest "from" that a path is in or below
counts. A relative import (import "../build";) in a .gl file names a
directory; where the importing file's directory and that one are not the
same distance apart after the move as before, the import is rewritten.

	relimports.py moved map root
		The move has been made: rewrite the files of root in place.
		(relayout.sh, after its git mv.)

	relimports.py copy map root out
		Copy the directories of the map's lines that end in <TAB>copy
		from root to out, as moved, their imports rewritten for a tree
		in which every line's move has been made. (compiletime.sh,
		which shows a release the tree in the layout it reads.)

It prints the files it rewrote.
"""

import os
import re
import shutil
import sys

IMPORT = re.compile(r'^(\s*import\s+")(\.{1,2}(?:/[^"]*)?)(")', re.M)


def load(mapfile):
    pairs, copies = [], []
    with open(mapfile) as f:
        for line in f:
            parts = line.rstrip("\n").split("\t")
            if len(parts) < 2 or not parts[0]:
                continue
            a, b = parts[0].strip("/"), parts[1].strip("/")
            pairs.append((a, b))
            if len(parts) > 2 and parts[2] == "copy":
                copies.append((a, b))
    return pairs, copies


def mapped(pairs, path):
    """Where path is after the moves of pairs: None if nothing moved it."""
    best = None
    for a, b in pairs:
        if path == a or path.startswith(a + "/"):
            if best is None or len(a) > len(best[0]):
                best = (a, b)
    if best is None:
        return None
    return best[1] + path[len(best[0]):]


def rewrite(text, old_dir, new_dir, pairs):
    def sub(m):
        rel = m.group(2)
        old_target = os.path.normpath(os.path.join(old_dir, rel))
        if old_target.startswith(".."):
            return m.group(0)
        new_target = mapped(pairs, old_target) or old_target
        r = os.path.relpath(new_target, new_dir)
        if not r.startswith("."):
            r = "./" + r
        if r == rel or r == os.path.normpath(rel):
            return m.group(0)
        return m.group(1) + r + m.group(3)

    return IMPORT.sub(sub, text)


def gl_files(top):
    for d, dirs, files in os.walk(top):
        dirs[:] = [x for x in dirs if x != ".git"]
        for f in files:
            if f.endswith(".gl"):
                yield os.path.join(d, f)


def moved(mapfile, root):
    pairs, _ = load(mapfile)
    back = [(b, a) for a, b in pairs]
    for _, b in sorted(pairs):
        top = os.path.join(root, b)
        for path in sorted(gl_files(top)):
            new_dir = os.path.relpath(os.path.dirname(path), root)
            # (The directory may be below a more specific line's.)
            old_dir = mapped(back, new_dir)
            if old_dir is None or mapped(pairs, old_dir) != new_dir:
                continue
            with open(path, encoding="utf-8") as f:
                text = f.read()
            out = rewrite(text, old_dir, new_dir, pairs)
            if out != text:
                with open(path, "w", encoding="utf-8") as f:
                    f.write(out)
                print(os.path.relpath(path, root))


def copy(mapfile, root, out):
    pairs, copies = load(mapfile)
    for a, b in copies:
        src = os.path.join(root, a)
        for d, dirs, files in os.walk(src):
            rel = os.path.relpath(d, root)
            # A directory with a line of its own is that line's.
            dirs[:] = [x for x in dirs if not any(p[0] == os.path.join(rel, x) for p in pairs)]
            old_dir = rel
            new_dir = mapped(pairs, old_dir)
            os.makedirs(os.path.join(out, new_dir), exist_ok=True)
            for f in files:
                s, t = os.path.join(d, f), os.path.join(out, new_dir, f)
                if not f.endswith(".gl"):
                    shutil.copy2(s, t)
                    continue
                with open(s, encoding="utf-8") as fh:
                    text = fh.read()
                with open(t, "w", encoding="utf-8") as fh:
                    fh.write(rewrite(text, old_dir, new_dir, pairs))


def main(args):
    if len(args) == 3 and args[0] == "moved":
        moved(args[1], args[2])
    elif len(args) == 4 and args[0] == "copy":
        copy(args[1], args[2], args[3])
    else:
        sys.stderr.write("usage: relimports.py moved map root | relimports.py copy map root out\n")
        sys.exit(2)


if __name__ == "__main__":
    main(sys.argv[1:])
