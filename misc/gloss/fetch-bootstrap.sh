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
# ${XDG_CACHE_HOME:-~/.cache}/gloss/<tag>.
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
case $goos/$goarch in
darwin/arm64 | linux/amd64 | linux/arm64) ;;
*) echo "fetch-bootstrap.sh: no bootstrap toolchain for $goos/$goarch" >&2; exit 2 ;;
esac
name=gloss-bootstrap-$goos-$goarch

download() {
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

	# Fallback: query the releases API and pick the newest bootstrap-* or v*
	# release by published_at (the API list order is not always chronological).
	api=$(mktemp)
	if download "https://api.github.com/repos/$repo/releases?per_page=100" "$api"; then
		awk '
		function val(line,   s) {
			s = line
			sub(/^[^:]*:[[:space:]]*"/, "", s)
			sub(/",?[[:space:]]*$/, "", s)
			return s
		}
		/"tag_name":/ { tag = val($0); draft = 0; pub = "" }
		/"draft":[[:space:]]*true/ { draft = 1 }
		/"published_at":/ {
			pub = val($0)
			if (!draft && (tag ~ /^bootstrap-/ || tag ~ /^v/) && pub > best_pub) {
				best_pub = pub
				best_tag = tag
			}
		}
		END { if (best_tag != "") print best_tag }
		' "$api"
	fi
	rm -f "$api"
}

tag=${GLOSS_BOOTSTRAP_TAG:-$(latest_tag)}
if [ -z "$tag" ]; then
	echo "fetch-bootstrap.sh: $repo has no bootstrap-* or v* release" >&2
	exit 2
fi

dir=${XDG_CACHE_HOME:-$HOME/.cache}/gloss/$tag
if [ ! -x "$dir/$name/bin/gloss" ]; then
	echo "fetch-bootstrap.sh: downloading $name from $repo $tag" >&2
	work=$(mktemp -d)
	trap 'rm -rf "$work"' EXIT
	base=https://github.com/$repo/releases/download/$tag
	download "$base/$name.tar.gz" "$work/$name.tar.gz"
	download "$base/SHA256SUMS" "$work/SHA256SUMS"
	if command -v shasum >/dev/null 2>&1; then sum="shasum -a 256"; else sum=sha256sum; fi
	line=$(cd "$work" && grep " $name.tar.gz\$" SHA256SUMS)
	(cd "$work" && printf '%s\n' "$line" | $sum -c - >&2)
	tar -C "$work" -xzf "$work/$name.tar.gz"
	mkdir -p "$dir"
	rm -rf "$dir/$name"
	mv "$work/$name" "$dir/$name"
fi
echo "$dir/$name"
