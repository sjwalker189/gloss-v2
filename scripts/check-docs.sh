#!/bin/bash
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# check-docs.sh holds the tree's documents to the tree: every Markdown
# file but docs/history (which is of its time) and the generated sites.
# It fails on
#
#   - a path of the tree that a document names and that is not there,
#     the paths of the layout before this one among them (misc/gloss,
#     doc/gloss, src/gloss);
#   - a gloss or glosstool command, or a flag straight after one, that
#     the installed tools do not have (gloss help and glosstool's usage
#     are asked), and Go's own command;
#   - a ```gloss block outside docs/reference.md that is not today's
#     syntax (glosstool syntax -part: the compiler's parser and its
#     errors for the older forms). The reference's blocks are run, by
#     tools/bin/refcheck. A block that shows an older form on purpose
#     is fenced ```gloss old;
#   - docs/compatibility.md naming a prelude type or a gloss command
#     that is not there, and docs/releases.md showing another major or
#     minor version than the tree's as what gloss version prints.
#
# tools/bin/doccheck does the first three, and its own doc comment says
# how a document marks what it names on purpose though it is gone. It
# takes a few seconds, and wants the tree's toolchain installed
# (scripts/install.sh).
#
#	scripts/check-docs.sh

set -eo pipefail
here=$(cd "$(dirname "$(readlink -f "$0")")" && pwd)
. "$here/layout.sh"
cd "$root"
export GLOSS_ROOT=$root PATH=$root/bin:$PATH
unset GLOSS_OS GLOSS_ARCH
status=0

gloss test ./tools/bin/doccheck || status=1
gloss run ./tools/bin/doccheck --root "$root" || status=1

# The promise names what there is. Its prelude types are the words in
# code on the line that begins "**The prelude**" and the one after; its
# commands likewise for "**The `gloss` command**".
promise=docs/compatibility.md
named() {
	# The code spans of the bullet that starts with $1, up to the next.
	awk -v start="$1" '
		index($0, start) == 1 { on = 1 }
		on && NR > first && /^- \*\*/ && index($0, start) != 1 { on = 0 }
		on { if (!first) first = NR; print }
	' "$promise" | { grep -o '`[^`]*`' || true; } | tr -d '`'
}
listing=$("$here/check-api.sh" -list)
types=$(named '- **The prelude**')
if [ -z "$types" ]; then
	echo "$promise: no line beginning \"- **The prelude**\" with the types it promises" >&2
	status=1
fi
for t in $types; do
	if ! grep -q -e "^gloss/prelude: [a-z]* $t: " -e "^builtin: type $t: " <<<"$listing"; then
		echo "$promise: the prelude has no pub type $t" >&2
		status=1
	fi
done
# (Each tool's output is taken whole before it is searched: a reader
# that stops early would fail the writer, and pipefail the check.)
help=$(gloss help)
commands=$(awk '/The commands are:/ { on = 1; next } on && NF == 0 && seen { on = 0 } on && NF { seen = 1; print $1 }' <<<"$help")
env=$(gloss env)
promised=$(named '- **The `gloss` command**')
if [ -z "$promised" ]; then
	echo "$promise: no line beginning \"- **The \`gloss\` command**\" with the commands it promises" >&2
	status=1
fi
for c in $promised; do
	case $c in
	gloss) ;;
	GLOSS_*)
		if ! grep -q "^$c=" <<<"$env"; then
			echo "$promise: gloss env has no $c" >&2
			status=1
		fi
		;;
	*)
		if ! grep -qx "$c" <<<"$commands"; then
			echo "$promise: gloss has no command $c" >&2
			status=1
		fi
		;;
	esac
done

# The version docs/releases.md shows is the tree's.
version=$(sed -n 's/^const version = `\(.*\)`;$/\1/p' compiler/lib/internal/buildcfg/zbootstrap.gl)
shown=$(sed -n 's/^gloss version \(gloss[^ ]*\) .*/\1/p' docs/releases.md | head -n 1)
# (gloss1.0-devel and gloss1.0.0 are both gloss1.0: setting the version
# for a release does not make the document wrong.)
minor() { sed 's/^\(gloss[0-9]*\.[0-9]*\).*/\1/' <<<"$1"; }
if [ -z "$version" ] || [ "$(minor "$shown")" != "$(minor "$version")" ]; then
	echo "docs/releases.md: shows gloss version $shown, and the tree's version is $version (compiler/lib/internal/buildcfg/zbootstrap.gl)" >&2
	status=1
fi

if [ $status != 0 ]; then
	echo "check-docs.sh: FAILED: the documents name what the tree does not have" >&2
	exit 1
fi
echo "check-docs.sh: ok"
