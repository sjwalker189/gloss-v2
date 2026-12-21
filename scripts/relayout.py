#!/usr/bin/env python3
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

"""relayout.py rewrites what names the tree's directories in text, for
relayout.sh, which moves them.

	relayout.py links map root file.md...
		The relative links of Markdown files, moved as the map says
		(relimports.py describes a map), so each still means the file
		it meant. A link whose target is not in the tree stays.

	relayout.py text [-packages] names root file...
		The paths written from the tree's root in prose, commands and
		comments (misc/gloss/install.sh, src/gloss/std/fmt,
		doc/gloss/packages.md), by the rules below. With -packages
		the rules for src/ are left out: a package's source says
		src/... of the tree that has it. names is a file of lines
		"kind<TAB>name": what relayout.sh found to move.

	relayout.py left root file...
		Prints the lines that still name a directory of the tree of
		before, for someone to read.

links and text print the files they change.
"""

import os
import re
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import relimports  # noqa: E402

# Not after a letter, a digit, _ or -: src/gloss in ~/src/gloss/editor is
# someone's checkout, and gloss-misc/gloss is nothing of ours.
B = r"(?<![A-Za-z0-9_-])"
# Not before more of a name.
E = r"(?![A-Za-z0-9_-])"


def alt(names):
    return "(" + "|".join(re.escape(n) for n in sorted(names, key=len, reverse=True)) + ")"


def rules(names, packages):
    """The rewrites, in order: (pattern, replacement)."""
    out = []
    if not packages:
        out += [
            (B + r"src/gloss/std" + E, "std/lib"),
            (B + r"src/gloss/core" + E, "prelude/lib"),
            (B + r"src/gloss/sys" + E, "sys/lib"),
            (B + r"src/gloss/ui" + E, "ui/lib"),
            # (A glob over all of them, as GLOSS.md's table of tests has.)
            (B + r"src/gloss/\*\*", "{std,sys,ui}/lib/**"),
        ]
        if names["program"]:
            out.append((B + r"src/cmd/glossc/" + alt(names["program"]) + E, r"compiler/bin/\1"))
        out += [
            (B + r"src/cmd/glossc/([A-Za-z0-9_]+\.gl)" + E, r"compiler/bin/glossc/\1"),
            (B + r"src/cmd/glossc/", "compiler/lib/"),
            (B + r"src/cmd/glossc" + E, "compiler"),
            (B + r"src/runtime" + E, "runtime/lib"),
            (B + r"src/internal" + E, "runtime/lib/internal"),
        ]
        if names["runtime"]:
            out.append((B + r"src/" + alt(names["runtime"]) + E, r"runtime/lib/\1"))
    out.append((B + r"test/gloss" + E, "compiler/tests"))
    if names["bench"]:
        out.append((B + r"misc/gloss/perf/" + alt(names["bench"]) + E, r"tools/bin/\1"))
    out.append((B + r"misc/gloss/perf" + E, "tools/perf"))
    if names["tool"]:
        out.append((B + r"misc/gloss/" + alt(names["tool"]) + E, r"tools/bin/\1"))
    if names["uitest"]:
        out.append((B + r"misc/gloss/ui/" + alt(names["uitest"]) + E, r"ui/tests/\1"))
    out += [
        (B + r"misc/gloss/ui" + E, "ui/bin"),
        (B + r"misc/gloss" + E, "scripts"),
    ]
    if names["history"]:
        out.append((B + r"doc/gloss/" + alt(names["history"]) + E, r"docs/history/\1"))
    out += [
        (B + r"doc/gloss" + E, "docs"),
        (B + r"doc/(byexample|reference)" + E, r"docs/\1"),
    ]
    return [(re.compile(p), r) for p, r in out]


def load_names(path):
    names = {"program": [], "runtime": [], "bench": [], "tool": [], "uitest": [], "history": []}
    with open(path) as f:
        for line in f:
            parts = line.rstrip("\n").split("\t")
            if len(parts) == 2 and parts[0] in names:
                names[parts[0]].append(parts[1])
    return names


def read(path):
    try:
        with open(path, encoding="utf-8") as f:
            return f.read()
    except (UnicodeDecodeError, IsADirectoryError, FileNotFoundError):
        return None


def text(args):
    packages = False
    if args and args[0] == "-packages":
        packages = True
        args = args[1:]
    names, root, files = load_names(args[0]), args[1], args[2:]
    rs = rules(names, packages)
    for rel in files:
        path = os.path.join(root, rel)
        old = read(path)
        if old is None:
            continue
        new = old
        for pat, repl in rs:
            new = pat.sub(repl, new)
        if new != old:
            with open(path, "w", encoding="utf-8") as f:
                f.write(new)
            print(rel)


# [text](target) and [name]: target, the target without spaces.
LINK = re.compile(r'(\]\(|^\[[^\]\n]+\]:[ \t]*)([^)\s]+)', re.M)


def links(args):
    pairs, _ = relimports.load(args[0])
    root, files = args[1], args[2:]
    back = [(b, a) for a, b in pairs]
    for rel in files:
        path = os.path.join(root, rel)
        old = read(path)
        if old is None:
            continue
        new_dir = os.path.dirname(rel)
        old_file = relimports.mapped(back, rel)
        if old_file is None or relimports.mapped(pairs, old_file) != rel:
            old_file = rel
        old_dir = os.path.dirname(old_file)

        def sub(m):
            target = m.group(2)
            if re.match(r"[A-Za-z][A-Za-z0-9+.-]*:", target) or target.startswith(("#", "/", "<")):
                return m.group(0)
            where, sep, frag = target.partition("#")
            if not where:
                return m.group(0)
            old_target = os.path.normpath(os.path.join(old_dir, where))
            if old_target.startswith(".."):
                return m.group(0)
            new_target = relimports.mapped(pairs, old_target) or old_target
            if not os.path.exists(os.path.join(root, new_target)):
                return m.group(0)
            r = os.path.relpath(new_target, new_dir or ".")
            if where.endswith("/") and not r.endswith("/"):
                r += "/"
            if os.path.normpath(r) == os.path.normpath(where):
                return m.group(0)
            return m.group(1) + r + sep + frag

        new = LINK.sub(sub, old)
        if new != old:
            with open(path, "w", encoding="utf-8") as f:
                f.write(new)
            print(rel)


LEFT = re.compile(r"(?<!~/)" + B + r"(src/(gloss|cmd|runtime|internal)|misc/gloss|test/gloss|doc/(gloss|byexample|reference))" + E)


def left(args):
    root, files = args[0], args[1:]
    for rel in files:
        old = read(os.path.join(root, rel))
        if old is None:
            continue
        for i, line in enumerate(old.split("\n")):
            if LEFT.search(line):
                print("%s:%d: %s" % (rel, i + 1, line.strip()[:160]))


def main(args):
    if len(args) >= 3 and args[0] == "links":
        links(args[1:])
    elif len(args) >= 3 and args[0] == "text":
        text(args[1:])
    elif len(args) >= 2 and args[0] == "left":
        left(args[1:])
    else:
        sys.stderr.write(__doc__)
        sys.exit(2)


if __name__ == "__main__":
    main(sys.argv[1:])
