#!/usr/bin/env bash
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# relayout.sh moves the tree from one source directory (src, with misc,
# test and doc beside it) to a workspace of projects, each a directory
# with a gloss.toml, a lib/ and perhaps a bin/:
#
#	std       the standard library         src/gloss/std -> std/lib
#	prelude   what every package imports   src/gloss/core -> prelude/lib
#	sys       the operating system         src/gloss/sys -> sys/lib
#	ui        user interfaces              src/gloss/ui -> ui/lib, misc/gloss/ui -> ui/bin
#	runtime   the runtime and what is      src/runtime -> runtime/lib,
#	          below the standard library   src/internal, src/sync, ... -> runtime/lib/...
#	compiler  the toolchain                src/cmd/glossc -> compiler/lib and compiler/bin,
#	                                       test/gloss -> compiler/tests
#	tools     the tree's own programs      misc/gloss/{testgloss,refcheck,perf} -> tools
#	scripts   these scripts                misc/gloss -> scripts
#	docs      the documentation            doc -> docs
#
# It is run once, in a clean checkout, when a bootstrap release reads
# both layouts (its toolchain was built from a tree with
# src/cmd/glossc/internal/importpath/tree.gl): install.sh in the moved
# tree needs one.
#
#	misc/gloss/relayout.sh [-commit]
#
# Every move is a git mv: no package's path, and nothing in its code,
# changes, but for the relative imports of the toolchain's programs,
# which are further from the packages they import (import "../build" is
# "../../lib/build"). It then writes each project's gloss.toml and
# README.md and the root's gloss.toml, rewrites the links between the
# documents and the paths that scripts, workflows and prose name, and
# lists what still names the layout of before, for someone to read.
# With -commit it commits each step. What it moves it finds by looking
# (a directory of src/cmd/glossc with a main is a program), so it does
# not go stale as the tree changes; it stops if something is where it
# does not expect.
set -euo pipefail
here=$(cd "$(dirname "$(readlink -f "$0")")" && pwd)
root=$(cd "$here/../.." && pwd)
cd "$root"
commit=
if [ "${1:-}" = -commit ]; then
	commit=1
elif [ $# -gt 0 ]; then
	echo "usage: relayout.sh [-commit]" >&2
	exit 2
fi

die() {
	echo "relayout.sh: $*" >&2
	exit 1
}
[ -d src/gloss/core ] && [ -d src/cmd/glossc ] && [ -d misc/gloss ] || die "this is not a tree with src/gloss/core, src/cmd/glossc and misc/gloss"
for d in std prelude sys ui runtime compiler tools scripts docs gloss.toml; do
	[ ! -e "$d" ] || die "$d exists already"
done
[ -z "$(git status --porcelain --untracked-files=no)" ] || die "the tree has uncommitted changes"
command -v python3 >/dev/null || die "python3 is needed (for the links and the relative imports)"
[ -f "$here/relimports.py" ] && [ -f "$here/relayout.py" ] || die "relimports.py and relayout.py belong beside this script"

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
# The moves made, "from<TAB>to", for the links and the relative imports;
# and the names found, "kind<TAB>name", for the paths in text.
map=$work/map
names=$work/names
: >"$map"
: >"$names"
# (The helpers move with the scripts: they are run from a copy.)
cp "$here/relimports.py" "$here/relayout.py" "$work/"

# move from to: git mv, the directory of to made first.
move() {
	[ -e "$1" ] || die "$1 is not there"
	[ ! -e "$2" ] || die "$2 exists already (moving $1)"
	mkdir -p "$(dirname "$2")"
	git mv "$1" "$2"
	printf '%s\t%s\n' "$1" "$2" >>"$map"
}

# hasgloss dir: whether dir has Gloss source in it or below.
hasgloss() {
	[ -n "$(find "$1" -name '*.gl' -print -quit)" ]
}

# isprogram dir: whether the package in dir is a program: a file of it
# (not a test) has a main, and none says it is another package.
isprogram() {
	local f found=
	for f in "$1"/*.gl; do
		case $f in
		*_test.gl) continue ;;
		esac
		[ -f "$f" ] || continue
		if grep -qE '^package ' "$f" && ! grep -qE '^package main;' "$f"; then
			return 1
		fi
		if grep -qE '^fn main\(' "$f"; then
			found=1
		fi
	done
	[ -n "$found" ]
}

# manifest dir name description: the project's gloss.toml.
manifest() {
	cat >"$1/gloss.toml" <<EOF
[package]
name = "gloss/$2"
version.workspace = true
license.workspace = true
description = "$3"
EOF
	git add "$1/gloss.toml"
}

step() {
	echo "relayout.sh: $1"
}

# done_step message: commits the step, with -commit.
done_step() {
	if [ -n "$commit" ]; then
		git add -A
		git commit -q -m "$1"
	fi
}

# ---------------------------------------------------------------- std
step "std: src/gloss/std -> std/lib"
move src/gloss/std std/lib
manifest std std "The Gloss standard library"
cat >std/README.md <<'EOF'
# std: the standard library

The packages a Gloss program imports as `std.<name>`: `std.fmt`,
`std.json`, `std.http`, `std.crypto.sha256`. They are written in Gloss,
on the prelude, on `sys` for what the operating system does, and on the
runtime's packages (`std.runtime.sync` is the `sync` that `std.sync` is
built on). [The reference](../docs/reference) is generated from them.

- `lib/` is the library. `lib/fmt` is the package `gloss/std/fmt`, which
  programs import as `std.fmt`. The directories named `internal`
  (`lib/internal`, `lib/crypto/internal`) are for the standard library
  and the toolchain only.
- There is no `bin/`.

The project is named `gloss/std`, but its packages do not take their
paths from that name as another project's would: the toolchain knows
where the standard library is (`compiler/lib/internal/importpath`), and
no project lists it in `[dependencies]`.

```sh
cd std
gloss test                  # every package
gloss test ./lib/json       # one
gloss test gloss/std/json   # the same, by its path, from anywhere
```

It may import the prelude (implicitly, as every package does), `std.sys`
and `std.runtime`. It imports nothing of `ui`, `compiler` or `tools`.
Compatibility is promised for what `lib/` exports
([docs/compatibility.md](../docs/compatibility.md)).
EOF
git add std/README.md
done_step "std: the standard library moves to std/lib

relayout.sh: git mv src/gloss/std std/lib. The packages are gloss/std/...
as before."

# ------------------------------------------------------------ prelude
step "prelude: src/gloss/core -> prelude/lib"
move src/gloss/core prelude/lib
manifest prelude prelude "What every Gloss package imports without saying so"
cat >prelude/README.md <<'EOF'
# prelude: what every package has

The one package that every Gloss package imports without saying so:
`Option` and `Result`, `List`, `Map` and `Set`, `Iterator`, the methods
of strings and numbers, `Context`, sorting and comparison.

- `lib/` is the package. Its path is `gloss/core` (`std.core` where it is
  named), not the project's name; a later change renames it.
- There is no `bin/`.

```sh
cd prelude
gloss build ./lib           # compiles it: it has no tests of its own
gloss test gloss/std/...    # what is built on it tests it
```

It is below the standard library, so it may import only `std.sys` and
`std.runtime`: nothing in `std` (which is built on it), `ui`, `compiler`
or `tools`. The compiler knows many of its names (a `for` over an
`Iterator`, `?` on a `Result`), so a change here is often a change in
`compiler/lib` too.
EOF
git add prelude/README.md
done_step "prelude: the prelude moves to prelude/lib

relayout.sh: git mv src/gloss/core prelude/lib. The package is gloss/core
as before."

# ---------------------------------------------------------------- sys
step "sys: src/gloss/sys -> sys/lib"
move src/gloss/sys sys/lib
manifest sys sys "The operating system, below the standard library"
cat >sys/README.md <<'EOF'
# sys: the operating system

What the standard library asks the machine for: files, processes,
sockets and the clock (`lib/os`, `lib/host`), calls into C and
Objective-C (`lib/ffi`, `lib/objc`), atomics, and the window systems the
GUI draws on (`lib/wayland`, `lib/x11`, `lib/vulkan`, `lib/dbus`).
Programs import it as `std.sys.<name>`; it is experimental, and its API
is not under the compatibility promise.

- `lib/` is the library: `lib/os` is the package `gloss/sys/os`.
- There is no `bin/`.

```sh
cd sys
gloss test                  # every package
gloss test ./lib/ffi        # one
```

It is the lowest of the Gloss packages: it does not import the prelude
(which is built on it), and may import only the runtime's packages
(`std.runtime.syscall`, `std.runtime.unsafe`). The seam between Gloss and
the machine is here and in `runtime`, and nowhere else.
EOF
git add sys/README.md
done_step "sys: gloss/sys moves to sys/lib

relayout.sh: git mv src/gloss/sys sys/lib. The packages are gloss/sys/...
as before."

# ----------------------------------------------------------------- ui
step "ui: src/gloss/ui -> ui/lib, misc/gloss/ui -> ui/bin and ui/tests"
move src/gloss/ui ui/lib
for d in misc/gloss/ui/*/; do
	n=$(basename "$d")
	# A directory with a program at its top is a demo; any other is a
	# test harness (the Linux container's).
	if ls "$d"*.gl >/dev/null 2>&1; then
		move "misc/gloss/ui/$n" "ui/bin/$n"
		printf 'demo\t%s\n' "$n" >>"$names"
	else
		move "misc/gloss/ui/$n" "ui/tests/$n"
		printf 'uitest\t%s\n' "$n" >>"$names"
	fi
done
[ -z "$(git ls-files misc/gloss/ui)" ] || die "misc/gloss/ui has files of its own: $(git ls-files misc/gloss/ui)"
manifest ui ui "User interfaces: signals, HTML, the terminal and native windows"
cat >ui/README.md <<'EOF'
# ui: user interfaces

One model of an interface, signals and the elements that read them
(`lib/`), and three places to show it: `lib/html` (pages rendered on
the server and made live in the browser), `lib/tui` (the terminal) and
`lib/gui` (native windows, drawn by Gloss itself on Metal or Vulkan).
Programs import it as `std.ui` and `std.ui.<name>`; it is experimental,
and its API is not under the compatibility promise.
[docs/ui.md](../docs/ui.md) describes it.

- `lib/` is the library: `lib/` itself is the package `gloss/ui`, and
  `lib/gui` is `gloss/ui/gui`.
- `bin/` has the demos, each a program: `bin/gallery` (every control),
  `bin/todo-web`, `bin/todo-tui` and `bin/todo-gui` (one application
  three ways), `bin/guidev` and `bin/portable`.
- `tests/linux` runs the GUI's tests in a Linux container, under X11
  and Wayland.

```sh
cd ui
gloss test ./lib/...        # the library's tests
gloss run ./bin/gallery     # a demo
gloss build                 # every demo, into this directory
```

It may import the standard library, the prelude, `std.sys` and
`std.runtime`. Nothing in `std` imports it.
EOF
git add ui/README.md
done_step "ui: gloss/ui moves to ui/lib, its demos to ui/bin

relayout.sh: git mv src/gloss/ui ui/lib, and each directory of
misc/gloss/ui to ui/bin (a program) or ui/tests (a harness). The
packages are gloss/ui/... as before."

# ------------------------------------------------------------ runtime
step "runtime: src/runtime -> runtime/lib, src/internal and the packages beside them -> runtime/lib/..."
move src/runtime runtime/lib
move src/internal runtime/lib/internal
for d in src/*/; do
	n=$(basename "$d")
	case $n in
	cmd | gloss) continue ;;
	esac
	move "src/$n" "runtime/lib/$n"
	printf 'runtime\t%s\n' "$n" >>"$names"
done
# (Tracked ones: a checkout that has been worked in has files git does
# not know, the Finder's and built programs, and they stay where they are.)
own=$(git ls-files src | grep -v '^src/.*/' || true)
[ -z "$own" ] || die "src has files of its own: $own"
manifest runtime runtime "The runtime, and the packages below the standard library"
cat >runtime/README.md <<'EOF'
# runtime: the runtime, and what is below the standard library

The code every Gloss program carries: the scheduler, the garbage
collector, the allocator, maps, channels and panics (`lib/`), and the
packages that came with it from Go and are still written in its style,
which the standard library is built on: `sync`, `strconv`, `math`,
`reflect`, `syscall`, `errors`, `slices`, `iter`, `cmp`, `unicode`,
`unsafe`, and `internal/...`. A program names them `std.runtime` and
`std.runtime.<name>` (`std.runtime.sync` is not `std.sync`, which is
the standard library's and is built on it).

- `lib/` is the package `runtime`, with its assembly and the headers
  that assembly includes (`textflag.h`, `funcdata.h`), which
  `scripts/install.sh` copies to `pkg/include`. `lib/cgo` and
  `lib/secret` are `runtime/cgo` and `runtime/secret`.
- Every other directory of `lib/` is a package with a path of its own:
  `lib/sync` is `sync`, `lib/internal/abi` is `internal/abi`.
- There is no `bin/`.

```sh
cd runtime
gloss build ./lib ./lib/sync    # compiles the runtime, and a package beside it
```

It has no tests of its own: every program is one, and the language
tests and the standard library's are what hold it. After a change to
`lib/` itself, build and run a program before installing (`gloss run
./docs/byexample/examples/hello-world` from the root): a toolchain
built with a broken runtime does not run. (`lib/unsafe` is the
compiler's own and is not built alone.)

It imports nothing outside itself: not the prelude, not `sys`, not
`std`. The compiler and the linker know its symbols by name, so a
package's path here does not change when its directory does.
EOF
git add runtime/README.md
done_step "runtime: the runtime and the packages beside it move to runtime/lib

relayout.sh: git mv src/runtime runtime/lib, src/internal
runtime/lib/internal, and each other package directory of src (sync,
strconv, ...) to runtime/lib. The packages are runtime, internal/...,
sync and so on, as before."

# ----------------------------------------------------------- compiler
step "compiler: src/cmd/glossc -> compiler/lib and compiler/bin, test/gloss -> compiler/tests"
mkdir -p compiler/bin/glossc compiler/lib
# The files of src/cmd/glossc itself are the program glossc.
printf 'src/cmd/glossc\tcompiler/bin/glossc\n' >>"$map"
printf 'program\tglossc\n' >>"$names"
for e in src/cmd/glossc/*; do
	n=$(basename "$e")
	if [ -f "$e" ]; then
		# (A file git does not have, a build's output, moves too.)
		git mv "$e" "compiler/bin/glossc/$n" 2>/dev/null || mv "$e" "compiler/bin/glossc/$n"
	elif isprogram "$e"; then
		# A directory with a main is a program of the toolchain.
		move "src/cmd/glossc/$n" "compiler/bin/$n"
		printf 'program\t%s\n' "$n" >>"$names"
	else
		move "src/cmd/glossc/$n" "compiler/lib/$n"
	fi
done
[ -n "$(ls compiler/bin/glossc)" ] || die "src/cmd/glossc had no files of its own: where is the program glossc?"
move test/gloss compiler/tests
[ ! -d test ] || rmdir test 2>/dev/null || [ -z "$(git ls-files test)" ] || die "test has more than test/gloss: $(git ls-files test | head -5)"
manifest compiler compiler "The Gloss toolchain: compiler, assembler, linker, build command, formatter and language server"
cat >compiler/README.md <<'EOF'
# compiler: the toolchain

Everything that turns Gloss source into a program, and the tools that
work on source: the compiler, the assembler, the linker, the build
command, the formatter and the language server. It is written in Gloss
and builds itself.

- `bin/` has the programs: `bin/glossc` (the compiler), `bin/glossasm`
  (the assembler), `bin/glosslink` (the linker), `bin/gloss` (the build
  command: `gloss build`, `gloss test`, `gloss new`) and `bin/glosstool`
  (`gloss fmt`, `gloss lsp`, `gloss doc`, and the rewrites that migrate
  source).
- `lib/` has their packages: the front end (`lib/syntax`, `lib/cst`,
  `lib/ast`, `lib/check`, `lib/types`, `lib/unified`, `lib/importer`),
  the back end, the assembler and the linker (`lib/backend`), the build
  driver (`lib/build`), the formatter (`lib/format`), the language
  server (`lib/lsp`) and what they share (`lib/internal`).
  `lib/internal/importpath` is where the toolchain learns how this
  tree is laid out.
- `tests/` has the language tests: programs with the output they must
  print, and programs with the errors the compiler must report. Each
  package's own tests are beside it in `lib/`.

The packages' paths are `cmd/glossc/<directory of lib>` and, for a
program, `cmd/glossc/<its name>` (`cmd/glossc` itself for `bin/glossc`),
whatever the project is called: the linker and the build cache know
them by those paths.

```sh
scripts/install.sh                   # build and install the toolchain (from the root)
cd compiler
gloss test ./lib/...                 # the packages' tests
gloss test ./lib/build               # one package's
gloss run ../tools/bin/testgloss ./tests    # the language tests
gloss build                          # every program, into this directory
```

`scripts/install.sh` is how a change gets used: it builds the toolchain
with the installed one, then again with the result, and installs that.
`scripts/selfhost.bash` checks that the result builds itself to the
same bytes; run it before pushing.

It may import the standard library, the prelude, `std.sys` and
`std.runtime`, and nothing of `ui` or `tools`. Its source is compiled
by the last bootstrap release, so it may use only the language and the
library that release has ([docs/releases.md](../docs/releases.md)).
EOF
git add compiler/README.md
done_step "compiler: the toolchain moves to compiler/lib and compiler/bin, the language tests to compiler/tests

relayout.sh: git mv each directory of src/cmd/glossc with a main to
compiler/bin and the others to compiler/lib, the files of src/cmd/glossc
itself to compiler/bin/glossc, and test/gloss to compiler/tests. The
packages are cmd/glossc/... as before. (The programs' relative imports
are rewritten in the last step, when every move has been made: they are
a directory further from lib/.)"

# ---------------------------------------------------- tools and scripts
step "tools: the tree's programs and benchmarks; scripts: misc/gloss"
for d in misc/gloss/perf/*; do
	n=$(basename "$d")
	if [ -d "$d" ] && hasgloss "$d"; then
		move "misc/gloss/perf/$n" "tools/bin/$n"
		printf 'bench\t%s\n' "$n" >>"$names"
	else
		move "misc/gloss/perf/$n" "tools/perf/$n"
	fi
done
for d in misc/gloss/*/; do
	n=$(basename "$d")
	if hasgloss "$d"; then
		move "misc/gloss/$n" "tools/bin/$n"
		printf 'tool\t%s\n' "$n" >>"$names"
	fi
done
find misc/gloss -type d -empty -delete
move misc/gloss scripts
[ ! -d misc ] || rmdir misc 2>/dev/null || [ -z "$(git ls-files misc)" ] || die "misc has more than misc/gloss: $(git ls-files misc | head -5)"
manifest tools tools "The Gloss tree's own programs: test runners and benchmarks"
cat >tools/README.md <<'EOF'
# tools: the tree's own programs

Programs that check and measure Gloss, written in Gloss, for the people
who work on it. Nothing here ships to someone who only uses Gloss.

- `bin/testgloss` runs the language tests of `compiler/tests`.
- `bin/refcheck` runs every program of the language reference
  (`docs/reference.md`) against the compiler.
- `bin/glbench` and `bin/stdbench` are the benchmarks the performance
  gate times (the language's own workloads; the standard library where a
  network program leans on it), and `bin/cmd/glmain` runs the workloads
  once, for profiling.
- `bin/zerocost` has the pairs that hold abstractions to costing
  nothing: each written with the abstraction and by hand. `known` beside
  them lists the pairs that are not there yet.
- `perf/` has what the gates measure against: `anchor` (the release
  they compare with, and the limits), `baseline.md` (where Gloss stands
  against Go) and `compiletime.py`.
- There is no `lib/`: nothing imports these.

```sh
gloss run ./tools/bin/testgloss      # from the root: the language tests
gloss run ./tools/bin/refcheck       # the reference's programs
cd tools
gloss test ./bin/glbench             # the benchmarks' checksums
gloss build                          # every program, into this directory
scripts/perfgate.sh                  # (from the root) both gates, as CI runs them
scripts/zerocost.sh                  # the pairs
```

They may import the standard library and what is below it. The
benchmarks must stay as they are for the gates to mean anything: a
change to `bin/glbench`, `bin/stdbench`, `bin/zerocost/known` or
`perf/anchor` is a decision about the gate, not a fix.
EOF
git add tools/README.md
done_step "tools, scripts: the tree's programs move to tools/bin, the scripts to scripts

relayout.sh: git mv each directory of misc/gloss and misc/gloss/perf
that holds Gloss source to tools/bin, the rest of misc/gloss/perf to
tools/perf, and misc/gloss to scripts."

# --------------------------------------------------------------- docs
step "docs: doc -> docs, the design documents of their day -> docs/history"
for d in doc/*/; do
	n=$(basename "$d")
	[ "$n" = gloss ] || move "doc/$n" "docs/$n"
done
mkdir -p docs/history
for f in doc/gloss/plan.md doc/gloss/selfhost.md doc/gloss/stdlib*.md doc/gloss/base-removal.md doc/gloss/runtime-idiomatic.md; do
	[ -e "$f" ] || continue
	n=$(basename "$f")
	move "doc/gloss/$n" "docs/history/$n"
	printf 'history\t%s\n' "$n" >>"$names"
done
printf 'doc/gloss\tdocs\n' >>"$map"
for e in doc/gloss/*; do
	n=$(basename "$e")
	[ ! -e "docs/$n" ] || die "docs/$n exists already (moving $e)"
	git mv "$e" "docs/$n"
done
rmdir doc/gloss doc 2>/dev/null || [ -z "$(git ls-files doc)" ] || die "doc has more than was moved: $(git ls-files doc | head -5)"
done_step "docs: the documentation moves to docs

relayout.sh: git mv doc/byexample and doc/reference to docs, the
documents of doc/gloss to docs, and the design documents of their day
(the plan, self-hosting, the standard library's port) to docs/history."

# --------------------------------------------------------------- root
step "root: the workspace's gloss.toml, what is left over, and the paths in text"
# What Go left at the root, and nothing reads.
git rm -q -r --ignore-unmatch go.env lib
rm -f VERSION.cache
rm -rf src/cmd/bin src/cmd/pkg
find src -type d -empty -delete 2>/dev/null || true
[ ! -e src ] || [ -z "$(git ls-files src)" ] || die "src still has: $(git ls-files src | head -5)"

cat >gloss.toml <<'EOF'
# The Gloss tree is a workspace: each member is a project with a
# gloss.toml of its own, a lib/ (what is imported) and perhaps a bin/
# (programs). README.md has the map.
#
# The members' packages keep the standard paths they have always had
# (std/lib/fmt is gloss/std/fmt, compiler/lib/build is cmd/glossc/build),
# which the toolchain knows: compiler/lib/internal/importpath/tree.gl.
[workspace]
members = ["std", "prelude", "sys", "ui", "runtime", "compiler", "tools"]
# What is in no project: programs there build as programs without a
# gloss.toml do (the examples of docs/byexample).
exclude = ["docs", "editor", "scripts"]

[workspace.package]
version = "1.0.0-devel"
license = "BSD-3-Clause"
EOF
git add gloss.toml

# The built programs of the members, which gloss build writes beside
# their gloss.toml.
{
	sed -e '/^\/VERSION\.cache$/d' .gitignore
	echo
	echo "# Built by gloss build in a project of the tree."
	awk -F'\t' '$1 == "program" { print "/compiler/" $2 } $1 == "tool" { print "/tools/" $2 } $1 == "demo" { print "/ui/" $2 }' "$names"
} >"$work/gitignore"
cp "$work/gitignore" .gitignore

# Every move has been made. The relative imports first (once: a second
# run would read what the first wrote as the layout of before): the
# toolchain's programs are a directory further from the packages they
# import. Then the links between the documents, then the paths written
# out in text.
python3 "$work/relimports.py" moved "$map" "$root" | sed 's/^/	relative imports: /'
git ls-files -z '*.md' | xargs -0 python3 "$work/relayout.py" links "$map" "$root" | sed 's/^/	links: /'
# Not rewritten: test data and the language tests (what they print is
# compared), the anchor and the list of known pairs (the gates'), the
# documents of docs/history (they say what was so in their day), and
# what describes or handles both layouts.
keep='(^|/)testdata/|^compiler/tests/|^docs/history/|^tools/perf/anchor$|^tools/bin/zerocost/known$|^scripts/(layout\.sh|relayout\.sh|relayout\.py|relimports\.py)$|^compiler/lib/internal/importpath/tree(_test)?\.gl$|^(LICENSE|PATENTS)$|\.golden$'
# A package's own source keeps what it says of src (the tree that has
# one is still read), and only its source is touched, not what it
# embeds or compares; compiletime.sh lays a tree out as src.
packages='^(std|prelude|sys|runtime|compiler)/|^ui/lib/|^scripts/compiletime\.sh$'
git ls-files | grep -Ev "$keep" | grep -E "$packages" | grep -E '\.(gl|s|h|md|sh)$' | tr '\n' '\0' | xargs -0 python3 "$work/relayout.py" text -packages "$names" "$root" | sed 's/^/	text: /'
git ls-files | grep -Ev "$keep" | grep -Ev "$packages" | tr '\n' '\0' | xargs -0 python3 "$work/relayout.py" text "$names" "$root" | sed 's/^/	text: /'

# README.md is the map of the projects.
python3 - "$root/README.md" <<'EOF'
import re, sys
path = sys.argv[1]
text = open(path, encoding="utf-8").read()
table = """### Where things live

The tree is a workspace of projects (`gloss.toml` at the root lists
them). Each has a `gloss.toml`, a `README.md` that says what it is and
how to work on it alone, a `lib/` with the packages others import, and
perhaps a `bin/` with programs.

| Project | What it is | Programs import it as |
|---|---|---|
| [`std`](std) | The standard library | `std.fmt`, `std.json`, ... |
| [`prelude`](prelude) | What every package imports without saying so: `Option`, `Result`, collections, `Iterator`, `Context` | (nothing to write) |
| [`sys`](sys) | The operating system, below the standard library | `std.sys.os`, ... |
| [`ui`](ui) | User interfaces: signals, HTML, the terminal, native windows; demos in `ui/bin` | `std.ui`, `std.ui.html`, ... |
| [`runtime`](runtime) | The runtime, and the packages the standard library is built on | `std.runtime`, `std.runtime.sync`, ... |
| [`compiler`](compiler) | The toolchain: `bin/glossc`, `glossasm`, `glosslink`, `gloss`, `glosstool`; their packages in `lib`; the language tests in `tests` | |
| [`tools`](tools) | The tree's own programs: test runners, benchmarks, the gates' anchor | |

Beside them:

| What | Where |
|---|---|
| Build, bootstrap, release and test scripts | [`scripts`](scripts) |
| Documentation: the reference, guides, Gloss by Example, the generated API reference | [`docs`](docs) |
| How Gloss got here: the design documents of their day | [`docs/history`](docs/history) |
| Editor support: tree-sitter grammar, Neovim, VS Code, Zed | [`editor`](editor) |

A project builds and tests alone (`cd std && gloss test`), and from
anywhere in the tree by name (`gloss test -p std`); `gloss test
--workspace` at the root tests them all.

"""
m = re.search(r"^### Where things live\n.*?(?=^\[GLOSS\.md\]|^#{2,3} )", text, re.S | re.M)
if m:
    text = text[:m.start()] + table + text[m.end():]
else:
    sys.stderr.write("relayout.sh: README.md has no \"### Where things live\": the map of the projects was not written\n")
text = text.replace("The compiler, tools and libraries are all\n   under `src/`, and the table below shows where each part lives.",
                    "The compiler, tools and libraries are\n   each a project of the tree, and the table below shows where each part lives.")
text = text.replace("- [docs](docs): the design (`plan.md`), the standard library\n  (`stdlib.md`), and how Gloss came to build itself (`selfhost.md`).",
                    "- [docs](docs): the guides. [docs/history](docs/history) has the design\n  (`plan.md`), the standard library's port (`stdlib.md`), and how Gloss\n  came to build itself (`selfhost.md`).")
open(path, "w", encoding="utf-8").write(text)
EOF
done_step "the tree is a workspace of projects

relayout.sh: the root's gloss.toml lists the members; go.env and
lib/time (Go's, which nothing read) go; the relative imports of the
toolchain's programs, the links between the documents and the paths
that scripts, workflows and prose name are rewritten."

echo "relayout.sh: moved. What still names the layout of before, to read by hand:"
git ls-files | grep -Ev "$keep" | grep -Ev "$packages" | tr '\n' '\0' | xargs -0 python3 "$work/relayout.py" left "$root" || true
echo "relayout.sh: next: GLOSS_BOOTSTRAP=<a release that reads both layouts> scripts/install.sh, then scripts/ci.sh"
