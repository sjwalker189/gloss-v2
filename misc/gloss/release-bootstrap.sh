#!/bin/sh
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# release-bootstrap.sh publishes bootstrap toolchains, the ones
# misc/gloss/bootstrap.sh makes, as a GitHub release, so that install.sh
# can fetch one on a machine that has no Gloss (misc/gloss/fetch-bootstrap.sh).
#
#	misc/gloss/release-bootstrap.sh
#
# It builds the toolchain of HEAD, which must be committed and pushed, for
# each platform Gloss supports, and uploads gloss-bootstrap-<goos>-<goarch>.tar.gz
# and SHA256SUMS to the release bootstrap-<yyyymmdd>-<commit>. It needs gh,
# signed in to the repository ($GLOSS_BOOTSTRAP_REPO, default
# sjwalker189/gloss-v2).
set -e
GOROOT=$(cd "$(dirname "$(readlink -f "$0")")/../.." && pwd)
export GOROOT
repo=${GLOSS_BOOTSTRAP_REPO:-sjwalker189/gloss-v2}
platforms="darwin/arm64 linux/arm64 linux/amd64"
cd "$GOROOT"
if [ -n "$(git status --porcelain)" ]; then
	echo "release-bootstrap.sh: the tree has uncommitted changes" >&2
	exit 2
fi
commit=$(git rev-parse HEAD)
if [ -z "$(git branch -r --contains "$commit")" ]; then
	echo "release-bootstrap.sh: HEAD ($commit) is not pushed" >&2
	exit 2
fi
tag=bootstrap-$(date -u +%Y%m%d)-$(git rev-parse --short=10 HEAD)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

for p in $platforms; do
	name=gloss-bootstrap-${p%/*}-${p#*/}
	misc/gloss/bootstrap.sh "$work/$name" "$p"
	tar -C "$work" -czf "$work/$name.tar.gz" "$name"
done
(cd "$work" && shasum -a 256 ./*.tar.gz | sed 's| \./| |' >SHA256SUMS)

gh release create "$tag" -R "$repo" --target "$commit" \
	--title "Bootstrap toolchain $tag" \
	--notes "Gloss toolchains built from $commit, for misc/gloss/install.sh on a machine with no Gloss (misc/gloss/fetch-bootstrap.sh)." \
	"$work"/*.tar.gz "$work/SHA256SUMS"
echo "release-bootstrap.sh: published $tag"
