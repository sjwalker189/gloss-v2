#!/bin/sh
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# check-fetch-bootstrap.sh tests how scripts/fetch-bootstrap.sh holds a
# bootstrap toolchain to the digests the tree pins (scripts/bootstrap.sums),
# with releases made up here: nothing is downloaded and no real cache is
# read or written. It also checks the tree's own bootstrap.sums is whole:
# a pin, a digest for each platform, and digests for the release the
# performance gates pin.
#
# And it checks which release fetch-bootstrap.sh -newest (and -pin, to
# move the pin) takes, from saved answers of GitHub's releases API (it
# asks nobody: fetch-bootstrap.sh -pick): the newest bootstrap-* or v*
# release that is neither a draft nor a pre-release, wherever it is in
# the list. A release candidate is a pre-release, and must not become
# what the pin moves to by being the newest.
#
#	scripts/check-fetch-bootstrap.sh
set -e
here=$(cd "$(dirname "$(readlink -f "$0")")" && pwd)
. "$here/layout.sh"
fetch=$here/fetch-bootstrap.sh
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
failed=0

case $(uname -s) in Darwin) goos=darwin ;; *) goos=linux ;; esac
case $(uname -m) in arm64 | aarch64) goarch=arm64 ;; *) goarch=amd64 ;; esac
name=gloss-bootstrap-$goos-$goarch
if command -v sha256sum >/dev/null 2>&1; then
	sha256() { sha256sum "$1" | awk '{print $1}'; }
else
	sha256() { shasum -a 256 "$1" | awk '{print $1}'; }
fi

# release tag text makes a release in $work/rel/tag: a tarball for each
# platform, whose bin/gloss prints text, and its SHA256SUMS.
release() {
	mkdir -p "$work/rel/$1" "$work/mk"
	for p in darwin-arm64 linux-amd64 linux-arm64; do
		n=gloss-bootstrap-$p
		rm -rf "$work/mk/$n"
		mkdir -p "$work/mk/$n/bin"
		printf '#!/bin/sh\necho "%s %s"\n' "$2" "$p" >"$work/mk/$n/bin/gloss"
		chmod +x "$work/mk/$n/bin/gloss"
		tar -C "$work/mk" -czf "$work/rel/$1/$n.tar.gz" "$n"
	done
	(cd "$work/rel/$1" && for f in *.tar.gz; do echo "$(sha256 "$f")  $f"; done >SHA256SUMS)
}

# sums tag... writes $work/sums pinning the first tag, with the digests
# of each tag's tarballs as they are now.
sums() {
	echo "# a test's bootstrap.sums" >"$work/sums"
	echo "pin=$1" >>"$work/sums"
	for t in "$@"; do
		for f in "$work/rel/$t"/*.tar.gz; do
			echo "$(sha256 "$f")  $t/$(basename "$f")" >>"$work/sums"
		done
	done
}

# run [VAR=value...] [-- args...] runs fetch-bootstrap.sh on the made-up
# releases with a cache of the test's: its output in $out, standard error
# in $work/err, its status in $status.
run() {
	status=0
	out=$(env -u GLOSS_BOOTSTRAP_TAG -u GLOSS_BOOTSTRAP_REPO \
		GLOSS_BOOTSTRAP_SUMS="$work/sums" GLOSS_BOOTSTRAP_URL="file://$work/rel" \
		XDG_CACHE_HOME="$work/cache" "$@" 2>"$work/err") || status=$?
}

# check name condition... reports one case.
check() {
	what=$1
	shift
	if "$@"; then
		echo "ok: $what"
	else
		echo "FAILED: $what" >&2
		echo "  status $status, printed \"$out\", standard error:" >&2
		sed 's/^/  | /' "$work/err" >&2
		failed=1
	fi
}
refused() { [ "$status" -ne 0 ] && [ -z "$out" ] && grep -q "$1" "$work/err"; }
fetched() { [ "$status" -eq 0 ] && [ "$out" = "$work/cache/gloss/$1/$name" ] && [ "$("$out/bin/gloss")" = "$2 $goos-$goarch" ]; }
quiet() { fetched "$@" && ! grep -q warning "$work/err"; }
nocache() { [ ! -e "$work/cache/gloss/$1/$name" ]; }

release pinned-1 good
release other-1 other
sums pinned-1

# The pinned release, by default.
run "$fetch"
check "the pinned release is fetched, with no tag given" fetched pinned-1 good
check "its digest is kept beside the cached toolchain" [ "$(cat "$work/cache/gloss/pinned-1/$name.sha256")" = "$(sha256 "$work/rel/pinned-1/$name.tar.gz")" ]

# The cache is used without a download (there is nowhere to download from).
run GLOSS_BOOTSTRAP_URL="file://$work/nowhere" "$fetch"
check "a cached toolchain from the pinned tarball is used as it is" fetched pinned-1 good

# A cached toolchain with no record of its tarball (an older script's) is
# fetched again; so is one whose record is another tarball's.
rm "$work/cache/gloss/pinned-1/$name.sha256"
printf '#!/bin/sh\necho planted\n' >"$work/cache/gloss/pinned-1/$name/bin/gloss"
run "$fetch"
check "a cached toolchain with no digest beside it is fetched again" fetched pinned-1 good
echo 0000 >"$work/cache/gloss/pinned-1/$name.sha256"
printf '#!/bin/sh\necho planted\n' >"$work/cache/gloss/pinned-1/$name/bin/gloss"
run "$fetch"
check "a cached toolchain with another digest beside it is fetched again" fetched pinned-1 good
echo 0000 >"$work/cache/gloss/pinned-1/$name.sha256"
run GLOSS_BOOTSTRAP_URL="file://$work/nowhere" "$fetch"
check "and is not used when it can't be fetched" refused .

# A replaced tarball: the release's SHA256SUMS agrees with it, the tree's
# digest does not.
rm -rf "$work/cache"
release pinned-1 replaced
run "$fetch"
check "a replaced tarball is refused, though the release's SHA256SUMS matches it" refused "REFUSED: pinned-1/$name.tar.gz"
check "and nothing of it is cached" nocache pinned-1
run GLOSS_BOOTSTRAP_TAG=pinned-1 "$fetch"
check "the same with the pinned tag named" refused "REFUSED: pinned-1/$name.tar.gz"

# A truncated download.
release pinned-1 good
sums pinned-1
f=$work/rel/pinned-1/$name.tar.gz
head -c $(($(wc -c <"$f") / 2)) "$f" >"$work/half" && cp "$work/half" "$f"
run "$fetch"
check "a truncated tarball is refused" refused "REFUSED: pinned-1/$name.tar.gz"
check "and nothing of it is cached" nocache pinned-1

# No digest for this platform's tarball of the pinned release.
release pinned-1 good
sums pinned-1
grep -v "/$name.tar.gz\$" "$work/sums" >"$work/sums.less" && cp "$work/sums.less" "$work/sums"
run "$fetch"
check "a pinned release with no digest for this platform is refused" refused "has no digest for pinned-1/$name.tar.gz"
check "and nothing is cached" nocache pinned-1

# No pin at all.
echo "# nothing" >"$work/sums"
run "$fetch"
check "a bootstrap.sums with no pin is refused" refused "pins no release"
rm "$work/sums"
run "$fetch"
check "a missing bootstrap.sums is refused" refused "pins no release"

# The pin names one release and the digests are another's: the tag does
# not match, so the pinned release has no digest.
sums pinned-1
sed 's|pin=pinned-1|pin=other-1|' "$work/sums" >"$work/sums.t" && cp "$work/sums.t" "$work/sums"
run "$fetch"
check "a pin whose digests are another tag's is refused" refused "has no digest for other-1/$name.tar.gz"

# Another release, asked for by name: checked against its own SHA256SUMS,
# and the script says that is all.
sums pinned-1
run GLOSS_BOOTSTRAP_TAG=other-1 "$fetch"
check "an unpinned release is fetched when named" fetched other-1 other
check "with a warning that the tree does not vouch for it" grep -q "warning: other-1 is not the release this tree pins (pinned-1)" "$work/err"
rm -rf "$work/cache"
echo "$(printf '%064d' 0)  $name.tar.gz" >"$work/rel/other-1/SHA256SUMS"
run GLOSS_BOOTSTRAP_TAG=other-1 "$fetch"
check "an unpinned release that is not what its SHA256SUMS says is refused" refused "REFUSED: other-1/$name.tar.gz"
: >"$work/rel/other-1/SHA256SUMS"
run GLOSS_BOOTSTRAP_TAG=other-1 "$fetch"
check "an unpinned release whose SHA256SUMS lacks the tarball is refused" refused "says nothing of it"
check "and nothing of it is cached" nocache other-1

# A second release with digests in bootstrap.sums is held to them.
release other-1 other
sums pinned-1 other-1
run GLOSS_BOOTSTRAP_TAG=other-1 "$fetch"
check "a release with digests that is not the pin is fetched without a warning" quiet other-1 other
rm -rf "$work/cache"
release other-1 replaced
run GLOSS_BOOTSTRAP_TAG=other-1 "$fetch"
check "and refused when its tarball is replaced" refused "REFUSED: other-1/$name.tar.gz"

# -pin writes the pin and each platform's digest.
release new-2 new
sums pinned-1
run "$fetch" -pin new-2
check "-pin writes bootstrap.sums" [ "$status" -eq 0 ]
check "with the new pin" [ "$(sed -n 's/^pin=//p' "$work/sums")" = new-2 ]
check "a digest for each platform" [ "$(grep -c '  new-2/gloss-bootstrap-.*\.tar\.gz$' "$work/sums")" = 3 ]
check "none of the old pin's" [ "$(grep -c 'pinned-1' "$work/sums")" = 0 ]
check "and the comment at its head" [ "$(head -n 1 "$work/sums")" = "# a test's bootstrap.sums" ]
run "$fetch"
check "the new pin is then what is fetched" fetched new-2 new
echo junk >>"$work/rel/new-2/gloss-bootstrap-linux-arm64.tar.gz"
sums pinned-1
run "$fetch" -pin new-2
check "-pin refuses a release that is not what its SHA256SUMS says" refused "its SHA256SUMS says"
check "and leaves bootstrap.sums alone" [ "$(sed -n 's/^pin=//p' "$work/sums")" = pinned-1 ]
run "$fetch" -frob
check "an unknown flag is refused" refused usage

# The tree's own bootstrap.sums.
real=$here/bootstrap.sums
pin=$(sed -n 's/^pin=//p' "$real")
status=0 out= ; : >"$work/err"
check "scripts/bootstrap.sums pins one release" [ "$(grep -c '^pin=.' "$real")" = 1 ]
for p in darwin-arm64 linux-amd64 linux-arm64; do
	check "scripts/bootstrap.sums has a SHA-256 for $pin/gloss-bootstrap-$p.tar.gz" \
		grep -Eq "^[0-9a-f]{64}  $pin/gloss-bootstrap-$p\.tar\.gz\$" "$real"
done
check "every line of it is a comment, the pin or a digest" \
	[ "$(grep -Evc '^#|^pin=[A-Za-z0-9._-]+$|^[0-9a-f]{64}  [A-Za-z0-9._-]+/gloss-bootstrap-[a-z0-9]+-[a-z0-9]+\.tar\.gz$' "$real")" = 0 ]
anchor=$(sed -n 's/^pin=//p' "$perf/anchor")
check "the performance gates' pin ($anchor) has digests in it" grep -q "  $anchor/$name\.tar\.gz\$" "$real"

# Which release is the newest.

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

if [ "$failed" != 0 ]; then
	echo "check-fetch-bootstrap.sh: FAILED" >&2
	exit 1
fi
echo "check-fetch-bootstrap.sh: ok"
