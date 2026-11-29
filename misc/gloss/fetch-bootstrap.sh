#!/bin/sh
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# fetch-bootstrap.sh downloads a bootstrap toolchain for this machine from
# the repository's GitHub releases (the release workflow publishes them:
# misc/gloss/release-bootstrap.sh), checks it against the release's SHA256SUMS, unpacks it
# into a cache, and prints its directory, for GLOSS_BOOTSTRAP:
#
#	GLOSS_BOOTSTRAP=$(misc/gloss/fetch-bootstrap.sh) misc/gloss/install.sh
#
# install.sh runs it itself when it has no toolchain to build with.
#
# It takes the newest release (bootstrap-* or v*), or $GLOSS_BOOTSTRAP_TAG, from
# $GLOSS_BOOTSTRAP_REPO (default sjwalker189/gloss-v2), and caches it in
# ${XDG_CACHE_HOME:-~/.cache}/gloss/<tag>. It needs gh, signed in
# (gh auth login): the repository is private.
set -e
repo=${GLOSS_BOOTSTRAP_REPO:-sjwalker189/gloss-v2}

case $(uname -s) in
Darwin) goos=darwin ;;
Linux) goos=linux ;;
*) echo "fetch-bootstrap.sh: no bootstrap toolchain for $(uname -s)" >&2; exit 2 ;;
esac
case $(uname -m) in
arm64 | aarch64) goarch=arm64 ;;
x86_64 | amd64) goarch=amd64 ;;
*) echo "fetch-bootstrap.sh: no bootstrap toolchain for $(uname -m)" >&2; exit 2 ;;
esac
name=gloss-bootstrap-$goos-$goarch

if ! command -v gh >/dev/null 2>&1; then
	echo "fetch-bootstrap.sh: needs gh (https://cli.github.com), signed in with gh auth login" >&2
	exit 2
fi
tag=${GLOSS_BOOTSTRAP_TAG:-$(gh release list -R "$repo" --limit 100 --json tagName \
	--jq '[.[].tagName | select(startswith("bootstrap-") or startswith("v"))][0] // empty')}
if [ -z "$tag" ]; then
	echo "fetch-bootstrap.sh: $repo has no bootstrap-* release" >&2
	exit 2
fi

dir=${XDG_CACHE_HOME:-$HOME/.cache}/gloss/$tag
if [ ! -x "$dir/$name/bin/gloss" ]; then
	echo "fetch-bootstrap.sh: downloading $name from $repo $tag" >&2
	work=$(mktemp -d)
	trap 'rm -rf "$work"' EXIT
	gh release download "$tag" -R "$repo" -D "$work" -p "$name.tar.gz" -p SHA256SUMS
	if command -v shasum >/dev/null 2>&1; then sum="shasum -a 256"; else sum=sha256sum; fi
	(cd "$work" && grep " $name.tar.gz\$" SHA256SUMS | $sum -c - >&2)
	tar -C "$work" -xzf "$work/$name.tar.gz"
	mkdir -p "$dir"
	rm -rf "$dir/$name"
	mv "$work/$name" "$dir/$name"
fi
echo "$dir/$name"
