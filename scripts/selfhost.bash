#!/usr/bin/env bash
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# selfhost.bash checks that Gloss builds itself (docs/history/selfhost.md).
# The toolchain is glossc (compiler), glossasm (assembler), glosslink
# (linker), glosstool (gloss fmt, gloss lsp) and gloss (the build command):
#
#   stage 1: the toolchain, built by the installed toolchain
#   stage 2: the toolchain, built by stage 1: its gloss running its
#            glossc, glossasm and glosslink
#
# with everything rebuilt (-a) and build IDs left out. Stage 1 and stage 2
# must be the same bytes, and so must a program built by either.
#
#	scripts/selfhost.bash
set -euo pipefail
here=$(cd "$(dirname "$(readlink -f "$0")")" && pwd)
. "$here/layout.sh"
# (Stage 1's gloss runs outside the tree's bin: GLOSS_ROOT names the tree.)
export GLOSS_ROOT="$root" PATH="$root/bin:$PATH"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
mkdir "$work/stage1" "$work/stage1cmp" "$work/stage2"

# The wrapper runs stage 1's tools in place of the installed ones.
cat >"$work/exec.sh" <<EOF
#!/usr/bin/env bash
tool=\$1; shift
case \$(basename "\$tool") in
glossc|glossasm|glosslink) exec -a "\$(basename "\$tool")" "$work/stage1/\$(basename "\$tool")" "\$@" ;;
*) exec "\$tool" "\$@" ;;
esac
EOF
chmod +x "$work/exec.sh"
flags=(-a -trimpath -ldflags=-buildid=)
# For comparing, also no tool build ID (it names the linker that linked the
# tool) and no Mach-O UUID (a hash of what the linker wrote; without one,
# macOS won't run the program, so stage 1 is built both ways).
cmpflags=(-a -trimpath "-ldflags=-buildid= -B none -X=cmd/glossc/internal/objabi.buildID=")
tools=(glossc glossasm glosslink glosstool gloss)

echo "stage 1: built by the installed toolchain"
for t in "${tools[@]}"; do
	cd "$(tooldir "$t")"
	gloss build "${flags[@]}" -o "$work/stage1/$t" .
	gloss build "${cmpflags[@]}" -o "$work/stage1cmp/$t" .
done
echo "stage 2: built by stage 1"
for t in "${tools[@]}"; do
	cd "$(tooldir "$t")"
	"$work/stage1/gloss" build "${cmpflags[@]}" -toolexec="$work/exec.sh" -o "$work/stage2/$t" .
done
for t in "${tools[@]}"; do
	b=$t
	cmp "$work/stage1cmp/$b" "$work/stage2/$b"
	echo "ok: $b: stage 1 and stage 2 are the same ($(wc -c <"$work/stage2/$b" | tr -d ' ') bytes)"
done

cd "$examples/hello-world"
gloss build "${flags[@]}" -o "$work/hello.1" .
"$work/stage1/gloss" build "${flags[@]}" -toolexec="$work/exec.sh" -o "$work/hello.2" .
cmp "$work/hello.1" "$work/hello.2"
echo "ok: hello world is the same built by either toolchain"
