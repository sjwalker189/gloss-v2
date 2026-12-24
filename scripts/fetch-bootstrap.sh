#!/bin/sh
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# fetch-bootstrap.sh downloads a bootstrap toolchain for this machine from
# the repository's GitHub releases (the release workflow publishes them:
# scripts/release-bootstrap.sh), checks it, unpacks it into a cache, and
# prints its directory, for GLOSS_BOOTSTRAP:
#
#	GLOSS_BOOTSTRAP=$(scripts/fetch-bootstrap.sh) scripts/install.sh
#
# install.sh runs it itself when it has no toolchain to build with.
#
# The tree says which release it is built from and what its tarballs
# are: scripts/bootstrap.sums holds the pinned tag and the SHA-256 of
# each platform's tarball. A tarball that is not those bytes is refused,
# whatever the release's own SHA256SUMS says of it (whoever can replace
# a release's tarball can replace its SHA256SUMS), and so is a cached
# toolchain that was not unpacked from them.
#
#	scripts/fetch-bootstrap.sh            # the pinned release
#	scripts/fetch-bootstrap.sh -newest    # the newest release
#	scripts/fetch-bootstrap.sh -pin [tag] # write bootstrap.sums for tag (default: the newest)
#	scripts/fetch-bootstrap.sh -pick releases.json
#
# The newest release is the newest (bootstrap-* or v*) that is no draft
# and no pre-release. A release candidate (v1.0.0-rc.2) is published as
# a pre-release (.github/workflows/release.yml), so it is never the
# newest here, by either way of asking: GitHub's "latest" release leaves
# pre-releases out, and so does pick_tag below. Name one with
# GLOSS_BOOTSTRAP_TAG to build with it. -pick prints the tag -newest
# would take from a saved answer of GitHub's releases API, and fetches
# nothing (scripts/check-fetch-bootstrap.sh).
#
# $GLOSS_BOOTSTRAP_TAG names another release (or "newest"). A release
# bootstrap.sums has no digests for is checked against that release's
# SHA256SUMS alone, which says the download is whole and not whose it
# is; the script says so on standard error. -pin is how the pin moves
# (docs/releases.md): it downloads every platform's tarball of the
# release, checks each against the release's SHA256SUMS, and writes the
# tag and digests to bootstrap.sums, to be read and committed.
#
# The releases are $GLOSS_BOOTSTRAP_REPO's (default sjwalker189/gloss-v2),
# cached in ${XDG_CACHE_HOME:-~/.cache}/gloss/<tag>. For the script's own
# test (scripts/check-fetch-bootstrap.sh), $GLOSS_BOOTSTRAP_SUMS names
# another bootstrap.sums and $GLOSS_BOOTSTRAP_URL another place the
# releases' files are (<url>/<tag>/<file>; a file:// URL is copied).
set -e
here=$(cd "$(dirname "$(readlink -f "$0")")" && pwd)
repo=${GLOSS_BOOTSTRAP_REPO:-sjwalker189/gloss-v2}
sums=${GLOSS_BOOTSTRAP_SUMS:-$here/bootstrap.sums}
baseurl=${GLOSS_BOOTSTRAP_URL:-https://github.com/$repo/releases/download}
platforms="darwin-arm64 linux-amd64 linux-arm64"

# pick_tag prints the newest release to bootstrap from in the file $1,
# an answer of GitHub's releases API (as GitHub prints it: a field to a
# line): the bootstrap-* or v* release published last that is neither a
# draft nor a pre-release. (The list's order is not always by date. A
# field is only read at the start of its line: a release's notes are one
# line, whatever they quote.)
pick_tag() {
	awk '
	function val(line,   s) {
		s = line
		sub(/^[^:]*:[[:space:]]*"/, "", s)
		sub(/",?[[:space:]]*$/, "", s)
		return s
	}
	/^[[:space:]]*"tag_name":/ { tag = val($0); skip = 0; pub = "" }
	/^[[:space:]]*"(draft|prerelease)":[[:space:]]*true/ { skip = 1 }
	/^[[:space:]]*"published_at":[[:space:]]*"/ {
		pub = val($0)
		if (!skip && (tag ~ /^bootstrap-/ || tag ~ /^v/) && pub > best_pub) {
			best_pub = pub
			best_tag = tag
		}
	}
	END { if (best_tag != "") print best_tag }
	' "$1"
}

if [ "$1" = -pick ]; then
	pick_tag "${2:?usage: fetch-bootstrap.sh -pick releases.json}"
	exit
fi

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
case $goos/$goarch in
darwin/arm64 | linux/amd64 | linux/arm64) ;;
*) echo "fetch-bootstrap.sh: no bootstrap toolchain for $goos/$goarch" >&2; exit 2 ;;
esac
name=gloss-bootstrap-$goos-$goarch

download() {
	case $1 in
	file://*)
		cp "${1#file://}" "$2"
		return
		;;
	esac
	if command -v curl >/dev/null 2>&1; then
		curl -fsSL -o "$2" "$1"
	elif command -v wget >/dev/null 2>&1; then
		wget -q -O "$2" "$1"
	else
		echo "fetch-bootstrap.sh: needs curl or wget" >&2
		exit 2
	fi
}

latest_tag() {
	url=
	if command -v curl >/dev/null 2>&1; then
		url=$(curl -fsSLI -o /dev/null -w '%{url_effective}' "https://github.com/$repo/releases/latest" 2>/dev/null || true)
	elif command -v wget >/dev/null 2>&1; then
		url=$(wget -q --max-redirect=10 --spider -S "https://github.com/$repo/releases/latest" 2>&1 | sed -n 's/^[[:space:]]*[Ll]ocation: *//p' | tail -n 1 | tr -d '\r' || true)
	else
		echo "fetch-bootstrap.sh: needs curl or wget" >&2
		exit 2
	fi
	case $url in
	*/releases/tag/*)
		t=${url##*/releases/tag/}
		t=${t%%\?*}
		t=${t%%#*}
		case $t in
		bootstrap-* | v*)
			echo "$t"
			return 0
			;;
		esac
		;;
	esac

	# Otherwise ask the releases API (which allows an address few
	# questions an hour, so it is not asked first).
	api=$(mktemp)
	if download "https://api.github.com/repos/$repo/releases?per_page=100" "$api"; then
		pick_tag "$api"
	fi
	rm -f "$api"
}

# pinned_tag prints the release bootstrap.sums pins.
pinned_tag() {
	[ -f "$sums" ] || return 0
	sed -n 's/^pin=//p' "$sums" | head -n 1
}

# pinned_digest tag file prints the SHA-256 bootstrap.sums gives tag's
# file, or nothing.
pinned_digest() {
	[ -f "$sums" ] || return 0
	awk -v f="$1/$2" '$2 == f && length($1) == 64 { print $1; exit }' "$sums"
}

# has_digests tag says whether bootstrap.sums has any digest for tag.
has_digests() {
	[ -f "$sums" ] && awk -v p="$1/" 'index($2, p) == 1 && length($1) == 64 { found = 1 } END { exit !found }' "$sums"
}

# sha256 file prints file's SHA-256.
sha256() {
	if command -v sha256sum >/dev/null 2>&1; then
		sha256sum "$1" | awk '{print $1}'
	elif command -v shasum >/dev/null 2>&1; then
		shasum -a 256 "$1" | awk '{print $1}'
	else
		echo "fetch-bootstrap.sh: needs sha256sum or shasum" >&2
		exit 2
	fi
}

# release_digest sumsfile file prints the SHA-256 a release's SHA256SUMS
# gives file, or nothing.
release_digest() {
	awk -v f="$2" '($2 == f || $2 == "*" f) && length($1) == 64 { print $1; exit }' "$1"
}

mode=fetch
case $1 in
-newest) GLOSS_BOOTSTRAP_TAG=newest ;;
-pin)
	mode=pin
	GLOSS_BOOTSTRAP_TAG=${2:-newest}
	;;
"") ;;
*)
	echo "usage: fetch-bootstrap.sh [-newest | -pin [tag] | -pick releases.json]" >&2
	exit 2
	;;
esac

tag=${GLOSS_BOOTSTRAP_TAG:-$(pinned_tag)}
if [ -z "$tag" ]; then
	echo "fetch-bootstrap.sh: $sums pins no release (pin=<tag>); -newest takes the newest" >&2
	exit 2
fi
if [ "$tag" = newest ]; then
	tag=$(latest_tag)
	if [ -z "$tag" ]; then
		echo "fetch-bootstrap.sh: $repo has no bootstrap-* or v* release" >&2
		exit 2
	fi
fi

if [ "$mode" = pin ]; then
	# Move the pin: every platform's tarball, whole by the release's
	# SHA256SUMS, and what each one is, into bootstrap.sums.
	work=$(mktemp -d)
	trap 'rm -rf "$work"' EXIT
	echo "fetch-bootstrap.sh: pinning $repo $tag" >&2
	download "$baseurl/$tag/SHA256SUMS" "$work/SHA256SUMS"
	{
		sed -n '/^pin=/q;p' "$sums" 2>/dev/null || true
		echo "pin=$tag"
	} >"$work/bootstrap.sums"
	for p in $platforms; do
		f=gloss-bootstrap-$p.tar.gz
		download "$baseurl/$tag/$f" "$work/$f"
		got=$(sha256 "$work/$f")
		want=$(release_digest "$work/SHA256SUMS" "$f")
		if [ "$got" != "$want" ]; then
			echo "fetch-bootstrap.sh: $tag's $f is $got; its SHA256SUMS says ${want:-nothing of it}" >&2
			exit 1
		fi
		echo "$got  $tag/$f" >>"$work/bootstrap.sums"
	done
	cp "$work/bootstrap.sums" "$sums"
	echo "fetch-bootstrap.sh: $sums now pins $tag; read it, and commit it with what needs the release" >&2
	exit 0
fi

want=$(pinned_digest "$tag" "$name.tar.gz")
if [ -z "$want" ]; then
	if [ "$tag" = "$(pinned_tag)" ] || has_digests "$tag"; then
		# The tree vouches for this release, but not for this file.
		echo "fetch-bootstrap.sh: $sums has no digest for $tag/$name.tar.gz" >&2
		exit 1
	fi
	echo "fetch-bootstrap.sh: warning: $tag is not the release this tree pins ($(pinned_tag)): checked against the release's own SHA256SUMS only" >&2
fi

dir=${XDG_CACHE_HOME:-$HOME/.cache}/gloss/$tag
# A cached toolchain is used when it was unpacked from the tarball the
# tree pins: $name.sha256 beside it holds the digest of the tarball it
# came from. (A release the tree doesn't pin has nothing to hold it to.)
cached=
if [ -x "$dir/$name/bin/gloss" ]; then
	if [ -z "$want" ] || [ "$(cat "$dir/$name.sha256" 2>/dev/null)" = "$want" ]; then
		cached=1
	else
		echo "fetch-bootstrap.sh: the cached $tag/$name is not known to be from the pinned tarball: fetching it again" >&2
	fi
fi
if [ -z "$cached" ]; then
	echo "fetch-bootstrap.sh: downloading $name from $repo $tag" >&2
	work=$(mktemp -d)
	trap 'rm -rf "$work"' EXIT
	download "$baseurl/$tag/$name.tar.gz" "$work/$name.tar.gz"
	got=$(sha256 "$work/$name.tar.gz")
	if [ -n "$want" ]; then
		if [ "$got" != "$want" ]; then
			echo "fetch-bootstrap.sh: REFUSED: $tag/$name.tar.gz is $got; $sums says $want" >&2
			exit 1
		fi
	else
		download "$baseurl/$tag/SHA256SUMS" "$work/SHA256SUMS"
		rel=$(release_digest "$work/SHA256SUMS" "$name.tar.gz")
		if [ "$got" != "$rel" ]; then
			echo "fetch-bootstrap.sh: REFUSED: $tag/$name.tar.gz is $got; the release's SHA256SUMS says ${rel:-nothing of it}" >&2
			exit 1
		fi
	fi
	tar -C "$work" -xzf "$work/$name.tar.gz"
	if [ ! -x "$work/$name/bin/gloss" ]; then
		echo "fetch-bootstrap.sh: $tag/$name.tar.gz has no $name/bin/gloss" >&2
		exit 1
	fi
	mkdir -p "$dir"
	# The old one is moved aside first, then removed: a build may be
	# running its programs.
	rm -f "$dir/$name.sha256"
	if [ -e "$dir/$name" ]; then
		mv "$dir/$name" "$work/old"
	fi
	mv "$work/$name" "$dir/$name"
	echo "$got" >"$dir/$name.sha256"
fi
echo "$dir/$name"
