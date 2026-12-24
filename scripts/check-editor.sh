#!/bin/bash
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# check-editor.sh holds the editor packages (editor/) to the compiler.
#
# Always, with nothing but the tree's toolchain:
#
#   - every keyword, operator and predeclared name of the compiler is a
#     word of the tree-sitter grammar and is named by its highlight
#     queries and the Visual Studio Code extension's TextMate grammar,
#     and syntax the parser refuses (switch, :=, extend) is named by
#     none, nor completed by the language server: the test
#     testEditorGrammars of cmd/glossc/check, which gloss test
#     cmd/glossc/... runs too;
#   - Zed's highlight queries are what editor/zed-gloss/queries.sh
#     writes from the grammar's;
#   - Neovim's queries are the grammar's.
#
# With the tree-sitter command (it is not installed here: a step it is
# needed for is SKIPPED, and says so):
#
#   - src/parser.c is what tree-sitter generate writes from grammar.js;
#   - the grammar's tests pass (tree-sitter test);
#   - every tracked .gl file but the errorcheck tests parses without an
#     ERROR or MISSING node, except those of
#     editor/tree-sitter-gloss/test/known-failures.txt, which must each
#     still fail;
#   - each query file of the grammar and of Zed is a query of the grammar.
#
# With node: the extension's script and its JSON files parse, and, if
# its test's modules are installed (npm ci in editor/vscode-gloss), the
# TextMate grammar gives a program's tokens their scopes.
#
#	scripts/check-editor.sh [-strict]
#
# -strict makes a skipped step a failure, for a machine that should have
# the tools. It takes a few seconds, and wants the tree's toolchain
# installed (scripts/install.sh).

set -o pipefail
here=$(cd "$(dirname "$(readlink -f "$0")")" && pwd)
. "$here/layout.sh"
cd "$root" || exit 2
export GLOSS_ROOT=$root PATH=$root/bin:$PATH
unset GLOSS_OS GLOSS_ARCH

strict=false
for a in "$@"; do
	case $a in
	-strict) strict=true ;;
	*)
		echo "usage: scripts/check-editor.sh [-strict]" >&2
		exit 2
		;;
	esac
done

status=0
skipped=0
fail() {
	echo "check-editor.sh: FAILED: $*" >&2
	status=1
}
skip() {
	skipped=$((skipped + 1))
	echo "check-editor.sh: ******** SKIPPED: $* ********" >&2
}
tmp=$(mktemp -d "${TMPDIR:-/tmp}/check-editor.XXXXXX")
trap 'rm -rf "$tmp"' EXIT

ts=editor/tree-sitter-gloss
zed=editor/zed-gloss

# The compiler's words against the grammars. (Run where the tree is, the
# test does not skip: a skip here is a failure.)
if out=$(gloss test -v -run '^TestEditorGrammars$' cmd/glossc/check 2>&1) && grep -q -- '--- PASS: TestEditorGrammars' <<<"$out"; then
	grep 'held against' <<<"$out" | sed 's/^ *[^ ]*: /check-editor.sh: /'
else
	echo "$out" >&2
	fail "the grammars and the compiler differ (testEditorGrammars of cmd/glossc/check)"
fi

# Zed's queries are written from the grammar's.
cp "$zed/languages/gloss/highlights.scm" "$tmp/zed-highlights.scm"
if sh "$zed/queries.sh" && cmp -s "$zed/languages/gloss/highlights.scm" "$tmp/zed-highlights.scm"; then
	:
else
	diff "$tmp/zed-highlights.scm" "$zed/languages/gloss/highlights.scm" | head -20 >&2
	cp "$tmp/zed-highlights.scm" "$zed/languages/gloss/highlights.scm"
	fail "$zed/languages/gloss/highlights.scm is not what $zed/queries.sh writes: run it"
fi

# Neovim reads the grammar's queries.
if [ "$(cd editor/nvim-gloss/queries/gloss 2>/dev/null && pwd -P)" != "$(cd $ts/queries && pwd -P)" ]; then
	fail "editor/nvim-gloss/queries/gloss is not $ts/queries"
fi

# Zed fetches the grammar at a commit: say how far that is from the tree.
rev=$(sed -n 's/^rev = "\(.*\)"/\1/p' "$zed/extension.toml")
if git cat-file -e "$rev^{commit}" 2>/dev/null; then
	n=$(git diff --stat "$rev" -- "$ts/grammar.js" "$ts/src/scanner.c" "$ts/queries" | tail -1)
	echo "check-editor.sh: $zed/extension.toml has the grammar at ${rev:0:10}; since then:${n:- no change}"
else
	echo "check-editor.sh: $zed/extension.toml has the grammar at ${rev:0:10}, a commit this repository does not have"
fi

if command -v tree-sitter >/dev/null; then
	# The parser is the grammar's. (The generated C differs between
	# versions of tree-sitter in more than its parse tables: grammar.json
	# and node-types.json do not.)
	mkdir "$tmp/src" && cp "$ts/src/grammar.json" "$ts/src/node-types.json" "$ts/src/parser.c" "$tmp/src/"
	if (cd $ts && tree-sitter generate >"$tmp/generate.out" 2>&1); then
		for f in grammar.json node-types.json; do
			if ! cmp -s "$ts/src/$f" "$tmp/src/$f"; then
				fail "$ts/src/$f is not what tree-sitter generate writes from grammar.js: run it in $ts and commit src/"
			fi
		done
		if ! cmp -s "$ts/src/parser.c" "$tmp/src/parser.c"; then
			if [ $status = 0 ]; then
				echo "check-editor.sh: note: this tree-sitter ($(tree-sitter --version)) writes another parser.c from the same grammar: the committed one is kept and tested"
			fi
		fi
		# (The committed files are what is tested, and what stays.)
		cp "$tmp/src/grammar.json" "$tmp/src/node-types.json" "$tmp/src/parser.c" "$ts/src/"
	else
		cat "$tmp/generate.out" >&2
		fail "tree-sitter generate"
	fi

	if ! (cd $ts && tree-sitter test >"$tmp/test.out" 2>&1); then
		tail -60 "$tmp/test.out" >&2
		fail "tree-sitter test in $ts"
	else
		echo "check-editor.sh: $(grep 'Total parses' "$tmp/test.out" | sed 's/;.*//') of the grammar's tests"
	fi

	# The tree's files.
	git ls-files '*.gl' | grep -v '_err\.gl$' | while read -r f; do
		[ -f "$f" ] && echo "$root/$f"
	done >"$tmp/files"
	(cd $ts && tree-sitter parse -q --paths "$tmp/files" 2>/dev/null) |
		awk '/\((ERROR|MISSING)/ { print $1 }' | sed "s|^$root/||" | sort -u >"$tmp/failing"
	sed -e 's/[ 	]*#.*//' -e '/^$/d' "$ts/test/known-failures.txt" | sort -u >"$tmp/known"
	new=$(comm -23 "$tmp/failing" "$tmp/known")
	fixed=$(comm -13 "$tmp/failing" "$tmp/known")
	if [ -n "$new" ]; then
		echo "$new" | sed 's/^/	/' >&2
		fail "the tree-sitter grammar does not parse these files (tree-sitter parse in $ts shows where): the grammar is behind the compiler's parser"
	fi
	if [ -n "$fixed" ]; then
		echo "$fixed" | sed 's/^/	/' >&2
		fail "these files of $ts/test/known-failures.txt parse now (or are gone): take them from it"
	fi
	echo "check-editor.sh: $(wc -l <"$tmp/files" | tr -d ' ') files parsed by the tree-sitter grammar, $(wc -l <"$tmp/failing" | tr -d ' ') with errors, $(wc -l <"$tmp/known" | tr -d ' ') known"

	# The queries name nodes the grammar has.
	sample=$root/docs/byexample/examples/hello-world/hello-world.gl
	[ -f "$sample" ] || sample=$(head -1 "$tmp/files")
	for q in "$root/$ts"/queries/*.scm "$root/$zed"/languages/gloss/*.scm; do
		if ! (cd $ts && tree-sitter query "$q" "$sample" >"$tmp/query.out" 2>&1); then
			tail -5 "$tmp/query.out" >&2
			fail "${q#"$root"/} is not a query of the grammar"
		fi
	done
else
	skip "tree-sitter is not installed: the grammar's tests were not run, no file of the tree was parsed with it, and its queries were not compiled"
fi

if command -v node >/dev/null; then
	vs=editor/vscode-gloss
	node --check "$vs/extension.js" || fail "$vs/extension.js"
	for f in "$vs/package.json" "$vs/language-configuration.json" "$vs/syntaxes/gloss.tmLanguage.json" "$ts/tree-sitter.json" "$ts/package.json"; do
		node -e 'JSON.parse(require("fs").readFileSync(process.argv[1], "utf8"))' "$f" || fail "$f is not JSON"
	done
	if [ -d "$vs/node_modules/vscode-textmate" ] && [ -d "$vs/node_modules/vscode-oniguruma" ]; then
		(cd "$vs" && node test/grammar.js) || fail "$vs/test/grammar.js"
	else
		skip "the modules of $vs are not installed (npm ci there): its TextMate grammar's test was not run"
	fi
else
	skip "node is not installed: the Visual Studio Code extension was not checked"
fi

if [ $skipped != 0 ]; then
	echo "check-editor.sh: $skipped steps SKIPPED (see above)" >&2
	if $strict; then
		fail "-strict: steps were skipped"
	fi
fi
if [ $status != 0 ]; then
	echo "check-editor.sh: FAILED" >&2
	exit 1
fi
echo "check-editor.sh: ok"
