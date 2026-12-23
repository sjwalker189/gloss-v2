#!/bin/sh
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# check-fetch-bootstrap.sh checks which release fetch-bootstrap.sh takes
# to build the tree with, from saved answers of GitHub's releases API
# (it asks nobody: fetch-bootstrap.sh -pick): the newest bootstrap-* or
# v* release that is neither a draft nor a pre-release, wherever it is in
# the list. A release candidate is a pre-release, and must not become
# what every checkout builds with by being the newest.
#
#	scripts/check-fetch-bootstrap.sh
set -e
here=$(cd "$(dirname "$(readlink -f "$0")")" && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
failed=0

# want tag file what: fetch-bootstrap.sh -pick file prints tag.
want() {
	got=$("$here/fetch-bootstrap.sh" -pick "$2")
	if [ "$got" != "$1" ]; then
		echo "check-fetch-bootstrap.sh: $3: picked \"$got\", want \"$1\"" >&2
		failed=1
	fi
}

want bootstrap-20261223-9330706190 "$here/testdata/releases.json" \
	"a draft, a pre-release and another kind of tag are newer"

# A full v* release is taken when it is the newest.
sed 's/"published_at": "2026-12-06T01:00:00Z"/"published_at": "2026-12-30T00:00:00Z"/' \
	"$here/testdata/releases.json" >"$work/full.json"
want v1.0.0-rc.1 "$work/full.json" "a full v* release is the newest"

# Nothing to take: only drafts and pre-releases.
sed 's/"prerelease": false/"prerelease": true/' "$here/testdata/releases.json" >"$work/pre.json"
want "" "$work/pre.json" "every release is a draft or a pre-release"

# No releases, and what is no list of releases.
echo '[]' >"$work/none.json"
want "" "$work/none.json" "no releases"
echo '{"message": "API rate limit exceeded", "documentation_url": "https://docs.github.com/"}' >"$work/limit.json"
want "" "$work/limit.json" "the API refuses"

[ "$failed" = 0 ] || exit 1
echo "check-fetch-bootstrap.sh: ok"
