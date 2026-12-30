#!/bin/sh
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# release-notes.sh prints the text of a GitHub release: the notes written
# for its tag, docs/release-notes/<tag>.md, without their title (the
# release has one), and then what its archives are. release.yml publishes
# what it prints.
#
#	scripts/release-notes.sh <tag> [commit]
#
# A v tag must have its notes: it fails without them. Any other tag (a
# bootstrap release's) has none, and gets the second part alone.
#
# The notes are read on the release's page, where a link to a file beside
# them leads nowhere. So it fails on one that is not a whole address.
#
# Of the machine it wants sh, sed and grep only, and no toolchain.
set -e
here=$(cd "$(dirname "$(readlink -f "$0")")" && pwd)
tag=${1:?usage: release-notes.sh tag [commit]}
commit=${2:-$(git -C "$here" rev-parse HEAD)}
notes=$here/../docs/release-notes/$tag.md
case $tag in
v*)
	if [ ! -s "$notes" ]; then
		echo "release-notes.sh: $tag has no notes: write docs/release-notes/$tag.md" >&2
		exit 1
	fi
	if grep -nE '\]\([^)]*\)' "$notes" | grep -vE '^[0-9]+:([^]]|\][^(]|\]\((https://|#)[^)]*\))*$' >&2; then
		echo "release-notes.sh: docs/release-notes/$tag.md: these links are not whole addresses, and lead nowhere on the release's page" >&2
		exit 1
	fi
	sed -e '1{/^# /d;}' "$notes" | sed -e '/./,$!d'
	printf '\n---\n\n'
	;;
esac
cat <<X
Gloss built from $commit, natively on each platform: macOS arm64, Linux amd64 and arm64. gloss-<version>-<os>-<arch>.tar.gz is the tree with its toolchain built (unpack it and put gloss/bin on PATH); gloss-bootstrap-<os>-<arch>.tar.gz is the toolchain alone, for scripts/install.sh (scripts/fetch-bootstrap.sh).
X
