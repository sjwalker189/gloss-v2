#!/bin/bash
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# check-stddocs.sh holds the examples in the standard library's doc
# comments to the language and to the library: an example that is no
# longer Gloss, or that calls what a package no longer has, fails.
#
# An example is a block of a doc comment: lines whose text begins with a
# tab, in the non-test files of std/lib and prelude/lib (but internal
# packages, and std/lib/math, whose blocks are formulas). A block is
# read as Gloss if a line of it ends with ; or { , begins with a keyword
# or is a call (fs.remove(path)); the tables of fmt's verbs and the like
# are not. Each is
# checked twice (a block with a function at its margin as a file, any
# other as the statements of a function):
#
#   - by the compiler's parser (glosstool syntax), as a file or as the
#     statements of a function: the syntax of today, with the parser's
#     words for the older forms;
#   - by the compiler: the block is made a package that imports the std
#     packages it names (sync.spawn imports std.sync; a name is first
#     the package the comment is in), and compiled. An example is a
#     fragment, so what it leaves out is not held against it: a name of
#     its own that it doesn't declare (undefined: user), a variable it
#     doesn't go on to use, a ? in what would be the function around it.
#     Everything else is: a function a package doesn't have
#     (undefined: fs.readTxt), a wrong number of arguments, a type that
#     doesn't fit.
#
# A block that is Gloss in outline only (signatures, a shape with ...)
# says so in its first line, which is a comment beginning "// sketch",
# and is not read.
#
# It prints file:line: and what is wrong, for the line of the source file
# the example is in, and exits 1 if anything is. It takes a few seconds
# and wants the tree's toolchain installed (scripts/install.sh).
#
#	scripts/check-stddocs.sh [-v]     # -v: say what was checked

set -eo pipefail
here=$(cd "$(dirname "$(readlink -f "$0")")" && pwd)
. "$here/layout.sh"
cd "$root"
export GLOSS_ROOT=$root PATH=$root/bin:$PATH
unset GLOSS_OS GLOSS_ARCH
verbose=
if [ "$1" = -v ]; then
	verbose=1
fi

tmp=$(mktemp -d "${TMPDIR:-/tmp}/stddocs.XXXXXX")
trap 'rm -rf "$tmp"' EXIT
mkdir "$tmp/syntax" "$tmp/pkgs"

# The files: std and the prelude, without tests, test data, internal
# packages and math.
find std/lib prelude/lib -name '*.gl' ! -name '*_test.gl' \
	! -path '*/testdata/*' ! -path '*/internal/*' ! -path 'std/lib/math/*' | sort >"$tmp/files"

# The std packages by the name a program calls them: "name dotted.path
# dir", the shallowest first, so that a name two packages share is the
# one nearer the root unless the comment's own package says otherwise.
find std/lib -type d ! -path '*/testdata*' ! -path '*/internal*' | while read -r d; do
	ls "$d"/*.gl >/dev/null 2>&1 || continue
	rel=${d#std/lib/}
	echo "$(tr -cd / <<<"$rel" | wc -c | tr -d ' ') ${rel##*/} std.$(tr / . <<<"$rel") $d"
done | sort -n | cut -d' ' -f2- >"$tmp/packages"

# Each block becomes three files: as it is, as the statements of a
# function (on the first line, so that lines keep their numbers), and
# as a package to compile. blocks lists "n file line form".
xargs awk -v tmp="$tmp" -v pkgfile="$tmp/packages" '
function flush(   i, code, sketch, form, f, name, path, used, imports, line, rest, m, own) {
	if (n == 0) return
	code = 0
	for (i = 1; i <= n; i++) {
		line = buf[i]
		if (line ~ /;[ \t]*(\/\/.*)?$/ || line ~ /\{[ \t]*(\/\/.*)?$/ ||
			line ~ /^[ \t]*(val|var|const|import|pub|fn|for|if|match|struct|enum|impl|return|package|defer|interface) [A-Za-z_({]/ ||
			line ~ / := / || line ~ /^[ \t]*[a-z][A-Za-z0-9]*(\.[a-z][A-Za-z0-9]*)+\(.*\)[ \t]*(\/\/.*)?$/)
			code = 1
	}
	sketch = buf[1] ~ /^[ \t]*\/\/ sketch/
	if (code && !sketch) {
		blocks++
		# As a file if it begins with a declaration that only a file has.
		form = "part"
		for (i = 1; i <= n; i++) {
			if (buf[i] ~ /^[ \t]*$/ || buf[i] ~ /^[ \t]*\/\//) continue
			if (buf[i] ~ /^(pub |fn |impl |import |package |interface |const |@)/) form = "file"
			break
		}
		for (i = 1; i <= n; i++) if (buf[i] ~ /^(pub )?fn /) form = "file"
		f = sprintf("%s/syntax/b%04d.gl", tmp, blocks)
		if (form == "part") printf "fn part() Result<void, error> { " > f
		for (i = 1; i <= n; i++) print buf[i] > f
		if (form == "part") print "}" > f
		close(f)
		# The packages it names, its own first.
		own = FILENAME
		sub(/\/[^\/]*$/, "", own)
		delete used
		imports = ""
		# (A name the block declares is its own: val c = ..., c => ...)
		for (i = 1; i <= n; i++) {
			rest = buf[i]
			while (match(rest, /(val|var|for) [a-z][A-Za-z0-9]*|[a-z][A-Za-z0-9]* =>|[a-z][A-Za-z0-9]*: /)) {
				name = substr(rest, RSTART, RLENGTH)
				sub(/^(val|var|for) /, "", name)
				sub(/( =>|: )$/, "", name)
				used[name] = 1
				rest = substr(rest, RSTART + RLENGTH)
			}
		}
		for (i = 1; i <= n; i++) {
			rest = buf[i]
			sub(/\/\/.*$/, "", rest)
			while (match(rest, /[a-z][A-Za-z0-9]*\./)) {
				name = substr(rest, RSTART, RLENGTH - 1)
				# (Not a field or method of something: x.name.)
				if (!(RSTART > 1 && substr(rest, RSTART - 1, 1) ~ /[A-Za-z0-9_.)\]]/) && !(name in used)) {
					used[name] = 1
					path = ""
					if ((name, own) in bydir) path = bydir[name, own]
					else if (name in byname) path = byname[name]
					if (path != "") imports = imports "import " path "; "
				}
				rest = substr(rest, RSTART + RLENGTH)
			}
		}
		system("mkdir -p " sprintf("%s/pkgs/b%04d", tmp, blocks))
		f = sprintf("%s/pkgs/b%04d/b.gl", tmp, blocks)
		printf "package b%04d; %s", blocks, imports > f
		if (form == "part") printf "fn part() Result<void, error> { " > f
		for (i = 1; i <= n; i++) print buf[i] > f
		if (form == "part") print "return Ok(); }" > f
		close(f)
		printf "%04d %s %d %s\n", blocks, FILENAME, start, form > (tmp "/blocks")
	} else if (sketch) {
		sketches++
	}
	n = 0; pend = 0
}
BEGIN {
	while ((getline line < pkgfile) > 0) {
		split(line, p, " ")
		if (!(p[1] in byname)) byname[p[1]] = p[2]
		bydir[p[1], p[3]] = p[2]
	}
}
FNR == 1 { flush() }
{
	line = $0
	sub(/^[ \t]*/, "", line)
	if (line ~ /^\/\/\t/) {
		if (n == 0) start = FNR
		for (; pend > 0; pend--) buf[++n] = ""
		buf[++n] = substr(line, 4)
	} else if (line == "//" && n > 0) {
		pend++
	} else {
		flush()
	}
}
END { flush(); printf "%d %d\n", blocks, sketches > (tmp "/count") }
' <"$tmp/files"

read -r count sketches <"$tmp/count"
if [ "$count" -lt 40 ]; then
	echo "check-stddocs.sh: found $count examples in the doc comments of std: it has read the wrong files, or lost its way in them" >&2
	exit 1
fi

# report file prints the findings of a tool, "bNNNN...:line:col: what",
# at the lines of the source files.
report() {
	awk -v blocks="$tmp/blocks" '
	BEGIN { while ((getline line < blocks) > 0) { split(line, b, " "); file[b[1]] = b[2]; first[b[1]] = b[3] } }
	match($0, /b[0-9][0-9][0-9][0-9][^:]*:[0-9]+:[0-9]+: /) {
		n = substr($0, RSTART + 1, 4)
		rest = substr($0, RSTART, RLENGTH)
		split(rest, parts, ":")
		printf "%s:%d: %s\n", file[n], first[n] + parts[2] - 1, substr($0, RSTART + RLENGTH)
	}' "$1"
}

status=0

# The parser. (Its status is 1 when it has anything to say.)
(cd "$tmp/syntax" && gloss tool glosstool syntax b*.gl) >"$tmp/syntax.out" 2>&1 || true
if grep -v '^b[0-9]*\.gl:[0-9]*:[0-9]*: ' "$tmp/syntax.out" | grep -q .; then
	echo "check-stddocs.sh: glosstool syntax said what is no finding:" >&2
	grep -v '^b[0-9]*\.gl:[0-9]*:[0-9]*: ' "$tmp/syntax.out" | head -5 >&2
	exit 1
fi
if [ -s "$tmp/syntax.out" ]; then
	report "$tmp/syntax.out" | sed 's/: /: not today'\''s Gloss: /' >&2
	status=1
fi

# The compiler, on the blocks the parser took: all at once, each a
# package. What a fragment leaves out is not a finding.
bad=$(sed 's/^b\([0-9]*\).*/\1/' "$tmp/syntax.out" | sort -u)
for n in $bad; do
	rm -rf "$tmp/pkgs/b$n"
done
if ls "$tmp/pkgs" | grep -q .; then
	(cd "$tmp/pkgs" && gloss build ./...) >"$tmp/build.out" 2>&1 || true
	if ! grep -q . "$tmp/build.out"; then
		: # every block compiled
	elif ! grep -q '^\./b[0-9]*/b\.gl:[0-9]*:[0-9]*: \|^b[0-9]*/b\.gl:[0-9]*:[0-9]*: ' "$tmp/build.out"; then
		echo "check-stddocs.sh: the compiler said what is no finding:" >&2
		head -5 "$tmp/build.out" >&2
		exit 1
	fi
	# A line that uses a name the fragment does not declare has no types
	# to speak of: only a package's missing name is held against it.
	grep 'b[0-9]*/b\.gl:[0-9]*:[0-9]*: ' "$tmp/build.out" | sed 's/^\.\///' >"$tmp/build.lines" || true
	awk '
	{
		split($0, p, ":")
		at = p[1] ":" p[2]
		what = $0
		sub(/^[^:]*:[0-9]*:[0-9]*: /, "", what)
		line[NR] = $0; where[NR] = at; said[NR] = what
		if (what ~ /^undefined: [A-Za-z_][A-Za-z0-9_]*$/) { free[at] = 1; frees[p[1]] = 1 }
	}
	END {
		for (i = 1; i <= NR; i++) {
			w = said[i]
			if (w ~ /^undefined: [A-Za-z_][A-Za-z0-9_]*$/ || w ~ /^declared and not used: / || w ~ /invalid type/ || w == "too many errors") continue
			if (where[i] in free && w !~ /^undefined: [A-Za-z_][A-Za-z0-9_]*\./) continue
			# (Nor, anywhere in its block, what could not be inferred for it.)
			split(where[i], q, ":")
			if (q[1] in frees && (w ~ /^cannot infer / || w ~ /^\? needs /)) continue
			print line[i]
		}
	}' "$tmp/build.lines" >"$tmp/build.findings"
	if [ -s "$tmp/build.findings" ]; then
		report "$tmp/build.findings" >&2
		status=1
	fi
fi

if [ -n "$verbose" ] || [ $status = 0 ]; then
	echo "check-stddocs.sh: $count examples in doc comments read ($sketches marked sketches left out)"
fi
if [ -n "$verbose" ]; then
	awk '{ print "  " $2 ":" $3 " (" $4 ")" }' "$tmp/blocks"
fi
exit $status
