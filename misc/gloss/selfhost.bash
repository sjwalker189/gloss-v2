#!/usr/bin/env bash
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# selfhost.bash checks that Gloss builds itself (doc/gloss/selfhost.md).
# The toolchain written in Gloss is glossc (compiler), glossasm
# (assembler) and glosslink (linker):
#
#   stage 1: the three, built by the bootstrap toolchain (Go's compile,
#            asm and link)
#   stage 2: the three, built by stage 1
#
# with everything rebuilt (-a) and build IDs left out. Stage 1 and stage 2
# must be the same bytes, and so must a program built by either.
#
#	GOROOT=$PWD misc/gloss/selfhost.bash
set -euo pipefail
: "${GOROOT:?set GOROOT to the Gloss tree}"
export PATH="$GOROOT/bin:$PATH"
# The go command runs compile, asm and link: the bootstrap's, or, through
# the wrapper, stage 1's.
export GLOSSBOOTSTRAP=1
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
mkdir "$work/stage1" "$work/stage2"

cat >"$work/exec.sh" <<EOF
#!/usr/bin/env bash
tool=\$1; shift
case \$(basename "\$tool") in
compile) exec -a compile "$work/stage1/glossc" "\$@" ;;
asm) exec -a asm "$work/stage1/glossasm" "\$@" ;;
link) exec -a link "$work/stage1/glosslink" "\$@" ;;
*) exec "\$tool" "\$@" ;;
esac
EOF
chmod +x "$work/exec.sh"
flags=(-a -trimpath -ldflags=-buildid=)
# For comparing, also no tool build ID (the go command gives toolchain
# programs one made from the action that links them, which names the
# linker, link or glosslink) and no Mach-O UUID (a hash of what the linker
# wrote, tool build ID included).
cmpflags=(-a -trimpath "-ldflags=-buildid= -B none -X=cmd/internal/objabi.buildID= -X=cmd/glossc/internal/objabi.buildID=")
tools=(glossc glossc/glossasm glossc/glosslink)
mkdir "$work/stage1cmp"

cd "$GOROOT/src/cmd"
echo "stage 1: built by the bootstrap toolchain"
for t in "${tools[@]}"; do
	gloss build "${flags[@]}" -o "$work/stage1/$(basename "$t")" "./$t"
	gloss build "${cmpflags[@]}" -o "$work/stage1cmp/$(basename "$t")" "./$t"
done
echo "stage 2: built by stage 1"
for t in "${tools[@]}"; do
	gloss build "${cmpflags[@]}" -toolexec="$work/exec.sh" -o "$work/stage2/$(basename "$t")" "./$t"
done
for t in "${tools[@]}"; do
	b=$(basename "$t")
	cmp "$work/stage1cmp/$b" "$work/stage2/$b"
	echo "ok: $b: stage 1 and stage 2 are the same ($(wc -c <"$work/stage2/$b" | tr -d ' ') bytes)"
done

cd "$GOROOT/doc/byexample/examples/hello-world"
gloss build "${flags[@]}" -o "$work/hello.boot" .
gloss build "${flags[@]}" -toolexec="$work/exec.sh" -o "$work/hello.gloss" .
cmp "$work/hello.boot" "$work/hello.gloss"
echo "ok: hello world is the same built by either toolchain"
