#!/bin/sh
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# smoke.sh checks a release's two archives for this machine (dist.sh's)
# work where they are unpacked, with no GLOSS_ROOT set and nothing of
# the checkout they were made from:
#
#	scripts/smoke.sh gloss-<version>-<os>-<arch>.tar.gz [tag]
#
# The distribution: its RELEASE file names a tag (the one given, if one
# is) and a commit, its gloss says its version with that tag, formats,
# builds and runs a program, serves an editor (gloss lsp), and runs two
# packages' tests.
#
# The bootstrap toolchain, gloss-bootstrap-<os>-<arch>.tar.gz beside
# it, which every later build of the tree starts from: it holds the
# gloss command and the four tools, and it builds the distribution's
# tree from nothing (scripts/install.sh there, with the tree's own
# toolchain taken away), whose gloss then builds and runs a program.
# SMOKE_BOOTSTRAP=0 leaves that half out (it builds the toolchain twice
# over).
set -e
case $1 in
*/gloss-*.tar.gz | gloss-*.tar.gz) ;;
*)
	echo "usage: smoke.sh gloss-<version>-<os>-<arch>.tar.gz [tag]" >&2
	exit 2
	;;
esac
dir=$(cd "$(dirname "$1")" && pwd)
tarball=$dir/$(basename "$1")
want=$2
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
fail() {
	echo "smoke.sh: $*" >&2
	exit 1
}
tar -C "$work" -xzf "$tarball"
unset GLOSS_ROOT GLOSS_OS GLOSS_ARCH GLOSS_BOOTSTRAP
export GLOSS_CACHE="$work/cache" HOME="$work"
gloss=$work/gloss/bin/gloss

# RELEASE: "<tag> <commit>".
[ -f "$work/gloss/RELEASE" ] || fail "the distribution has no RELEASE file"
read -r tag commit rest <"$work/gloss/RELEASE" || true
[ -n "$tag" ] && [ -z "$rest" ] || fail "RELEASE is \"$(cat "$work/gloss/RELEASE")\", not a tag and a commit"
case $commit in
*[!0-9a-f]* | "") fail "RELEASE names the commit \"$commit\", which is no commit" ;;
esac
[ ${#commit} = 40 ] || fail "RELEASE names the commit \"$commit\", which is no full commit"
if [ -n "$want" ] && [ "$tag" != "$want" ]; then
	fail "RELEASE names the tag $tag, not $want"
fi
version=$("$gloss" version)
echo "$version"
case $version in
"gloss version gloss"*" ($tag)") ;;
*) fail "gloss version does not end with the release's tag, ($tag)" ;;
esac
os=$("$gloss" env GLOSS_HOST_OS)
arch=$("$gloss" env GLOSS_HOST_ARCH)
[ "$("$gloss" env GLOSS_ROOT)" = "$work/gloss" ] || fail "gloss env GLOSS_ROOT is $("$gloss" env GLOSS_ROOT), not where it was unpacked"

# hello dir gloss: gloss formats, builds and runs a program in dir.
hello() {
	mkdir "$1"
	cat >"$1/main.gl" <<'GL'
import std.fmt;

fn main() {
	val greet = (who: string) => "hello, " + who;
	fmt.println(greet("gloss"));
}
GL
	cp "$1/main.gl" "$1/main.gl.orig"
	(cd "$1" && "$2" fmt main.gl >/dev/null) || fail "gloss fmt failed"
	cmp -s "$1/main.gl" "$1/main.gl.orig" || fail "gloss fmt changed a formatted program"
	got=$(cd "$1" && "$2" run main.gl)
	[ "$got" = "hello, gloss" ] || fail "hello printed \"$got\""
	(cd "$1" && "$2" build -o hello main.gl)
	got=$("$1/hello")
	[ "$got" = "hello, gloss" ] || fail "the built hello printed \"$got\""
}
hello "$work/hello" "$gloss"
echo "smoke.sh: hello ok"

# The language server, as an editor starts it: it reads the packages of the
# tree it was unpacked with.
message() { printf 'Content-Length: %d\r\n\r\n%s' "${#1}" "$1"; }
lsp() {
	uri=file://$work/hello/main.gl
	message '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"processId":null,"rootUri":"file://'"$work"'/hello","capabilities":{}}}'
	message '{"jsonrpc":"2.0","method":"initialized","params":{}}'
	message '{"jsonrpc":"2.0","method":"textDocument/didOpen","params":{"textDocument":{"uri":"'"$uri"'","languageId":"gloss","version":1,"text":"import std.fmt;\n\nfn main() {\n\tfmt.println(1);\n}\n"}}}'
	message '{"jsonrpc":"2.0","id":2,"method":"textDocument/hover","params":{"textDocument":{"uri":"'"$uri"'"},"position":{"line":3,"character":7}}}'
	message '{"jsonrpc":"2.0","id":3,"method":"shutdown"}'
	message '{"jsonrpc":"2.0","method":"exit"}'
}
said=$(lsp | (cd "$work/hello" && "$gloss" lsp)) || fail "gloss lsp failed"
case $said in
*"fn fmt.println("*) ;;
*) fail "gloss lsp does not know fmt.println: $said" ;;
esac
echo "smoke.sh: the language server ok"
(cd "$work/gloss" && "$gloss" test gloss/std/internal/strings gloss/std/json)
echo "smoke.sh: the distribution ok"

if [ "${SMOKE_BOOTSTRAP:-1}" = 0 ]; then
	echo "smoke.sh: ok (the bootstrap toolchain not checked: SMOKE_BOOTSTRAP=0)"
	exit 0
fi
name=gloss-bootstrap-$os-$arch
[ -f "$dir/$name.tar.gz" ] || fail "no $name.tar.gz beside the distribution"
mkdir "$work/boot" "$work/fresh"
tar -C "$work/boot" -xzf "$dir/$name.tar.gz"
boot=$work/boot/$name
for f in bin/gloss "pkg/tool/${os}_$arch/glossc" "pkg/tool/${os}_$arch/glossasm" "pkg/tool/${os}_$arch/glosslink" "pkg/tool/${os}_$arch/glosstool"; do
	[ -x "$boot/$f" ] || fail "$name.tar.gz has no $f"
done
# The tree as a fresh checkout has it: no toolchain, no cache of the
# distribution's (the cache is another directory), and built by the
# bootstrap toolchain alone.
tar -C "$work/fresh" -xzf "$tarball"
fresh=$work/fresh/gloss
rm -rf "${fresh:?}/bin" "${fresh:?}/pkg" "${fresh:?}/RELEASE"
export GLOSS_CACHE="$work/cache2"
GLOSS_BOOTSTRAP=$boot "$fresh/scripts/install.sh" || fail "the bootstrap toolchain does not build the tree"
[ -x "$fresh/bin/gloss" ] || fail "install.sh from the bootstrap toolchain left no bin/gloss"
hello "$work/hello2" "$fresh/bin/gloss"
echo "smoke.sh: the bootstrap toolchain ok: it builds the tree, and the tree's gloss a program"
echo "smoke.sh: ok"
