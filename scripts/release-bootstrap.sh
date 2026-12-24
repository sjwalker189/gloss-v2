#!/bin/sh
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# release-bootstrap.sh publishes a Gloss release: the toolchain of HEAD,
# which must be committed and pushed, for each platform Gloss supports
# (darwin/arm64, linux/arm64, linux/amd64), as the release
# bootstrap-<yyyymmdd>-<commit>. install.sh fetches its bootstrap
# toolchains on a machine that has no Gloss (scripts/fetch-bootstrap.sh).
#
#	scripts/release-bootstrap.sh          # built natively, by GitHub Actions
#	scripts/release-bootstrap.sh -local   # cross-built here
#	scripts/release-bootstrap.sh -pack dir   # -local's tarballs in dir, not published
#
# By default it runs the release workflow (.github/workflows/release.yml)
# on HEAD's branch and waits for it: each platform is built, tested and
# packaged on a machine of its own, from the pinned release's bootstrap
# (scripts/bootstrap.sums).
# A change that release can't build (the compiler's, or the std's it
# uses) needs -local first: it builds the bootstrap toolchains with this
# checkout's installed one, for every platform, and uploads them alone.
# Both need gh, signed in to the repository ($GLOSS_BOOTSTRAP_REPO,
# default sjwalker189/gloss-v2).
#
# -local's tarballs hold what scripts/dist.sh's bootstrap tarball holds:
# the five programs and the licence (LICENSE, PATENTS, NOTICE), packed
# by scripts/pack.sh (the commit's time, owned by 0) and checked by
# scripts/check-licence.sh before anything is published. -pack dir
# builds, packs and checks them the same way and leaves them and their
# SHA256SUMS in dir: nothing is published, HEAD need not be pushed, and
# gh is not needed.
#
# Publishing a release does not make the tree build from it: the tree
# builds from the release scripts/bootstrap.sums pins, held to the
# digests there. To move the pin (docs/releases.md), run
# scripts/fetch-bootstrap.sh -pin <tag>, compare the digests it writes
# with the ones this script (or the workflow's Publish step) printed,
# move tools/perf/anchor's pin with it, and commit the two together.
set -e
here=$(cd "$(dirname "$(readlink -f "$0")")" && pwd)
. "$here/layout.sh"
repo=${GLOSS_BOOTSTRAP_REPO:-sjwalker189/gloss-v2}
platforms="darwin/arm64 linux/arm64 linux/amd64"
cd "$root"
if [ -n "$(git status --porcelain --untracked-files=no)" ]; then
	echo "release-bootstrap.sh: the tree has uncommitted changes" >&2
	exit 2
fi
commit=$(git rev-parse HEAD)
if [ "$1" = "-pack" ]; then
	packdir=${2:?usage: release-bootstrap.sh -pack dir}
	mkdir -p "$packdir"
	packdir=$(cd "$packdir" && pwd)
elif [ -z "$(git branch -r --contains "$commit")" ]; then
	echo "release-bootstrap.sh: HEAD ($commit) is not pushed" >&2
	exit 2
fi

if [ "$1" != "-local" ] && [ "$1" != "-pack" ]; then
	branch=$(git rev-parse --abbrev-ref HEAD)
	if [ "$(git rev-parse "origin/$branch" 2>/dev/null)" != "$commit" ]; then
		echo "release-bootstrap.sh: HEAD is not origin/$branch's head, which the workflow builds" >&2
		exit 2
	fi
	gh workflow run release.yml -R "$repo" --ref "$branch"
	sleep 5
	run=$(gh run list -R "$repo" --workflow release.yml --branch "$branch" --limit 1 --json databaseId --jq '.[0].databaseId')
	echo "release-bootstrap.sh: running https://github.com/$repo/actions/runs/$run"
	gh run watch "$run" -R "$repo" --exit-status
	tag=$(gh release list -R "$repo" --limit 1 --json tagName --jq '.[0].tagName')
	echo "release-bootstrap.sh: published $tag"
	echo "release-bootstrap.sh: to build the tree from it: scripts/fetch-bootstrap.sh -pin $tag (docs/releases.md)"
	exit 0
fi

tag=bootstrap-$(date -u +%Y%m%d)-$(git rev-parse --short=10 HEAD)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
# The licence goes with the programs (the BSD licence asks that binaries
# carry it), and the tarballs are packed as scripts/dist.sh packs its
# own (scripts/pack.sh): the committed files' time, owned by 0.
mkdir "$work/stamp"
git archive --format=tar -o "$work/stamp.tar" HEAD LICENSE PATENTS NOTICE
tar -C "$work/stamp" -xf "$work/stamp.tar"
rm "$work/stamp.tar"
for p in $platforms; do
	name=gloss-bootstrap-${p%/*}-${p#*/}
	"$here/bootstrap.sh" "$work/$name" "$p"
	cp "$work/stamp/LICENSE" "$work/stamp/PATENTS" "$work/stamp/NOTICE" "$work/$name/"
	"$here/pack.sh" "$work/$name" "$work/stamp/LICENSE" "$work/$name.tar.gz"
done
"$here/check-licence.sh" "$work"/*.tar.gz
(cd "$work" && shasum -a 256 ./*.tar.gz | sed 's| \./| |' >SHA256SUMS)
cat "$work/SHA256SUMS"
if [ -n "$packdir" ]; then
	cp "$work"/*.tar.gz "$work/SHA256SUMS" "$packdir/"
	echo "release-bootstrap.sh: packed in $packdir, and not published"
	exit 0
fi
# (--latest: the newest release is the one fetch-bootstrap.sh -newest
# and -pin take, as the workflow's are.)
gh release create "$tag" -R "$repo" --target "$commit" --latest \
	--title "Bootstrap toolchain $tag" \
	--notes "Gloss toolchains cross-built from $commit, for scripts/install.sh on a machine with no Gloss (scripts/fetch-bootstrap.sh)." \
	"$work"/*.tar.gz "$work/SHA256SUMS"
echo "release-bootstrap.sh: published $tag"
