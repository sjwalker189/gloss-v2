#!/usr/bin/env bash
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# selfhost.bash checks that Gloss compiles itself (doc/gloss/selfhost.md):
#
#   stage 1: glossc, built by the bootstrap compiler (v1, cmd/compile)
#   stage 2: glossc, built by stage 1
#
# with everything rebuilt (-a) and build IDs left out, and that the two
# are the same bytes. It also checks that a program built by glossc is
# the same as one built by the bootstrap compiler.
#
#	GOROOT=$PWD misc/gloss/selfhost.bash
set -euo pipefail
: "${GOROOT:?set GOROOT to the Gloss tree}"
export PATH="$GOROOT/bin:$PATH"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

# A -toolexec wrapper that runs $work/glossc as the compiler.
cat >"$work/exec.sh" <<EOF
#!/usr/bin/env bash
tool=\$1; shift
case \$(basename "\$tool") in
compile) exec -a compile "$work/glossc" "\$@" ;;
*) exec "\$tool" "\$@" ;;
esac
EOF
chmod +x "$work/exec.sh"
flags=(-a -trimpath -ldflags=-buildid=)

cd "$GOROOT/src/cmd/glossc"
echo "stage 1: glossc built by the bootstrap compiler"
time gloss build "${flags[@]}" -o "$work/stage1" .
cp "$work/stage1" "$work/glossc"
echo "stage 2: glossc built by stage 1"
time gloss build "${flags[@]}" -toolexec="$work/exec.sh" -o "$work/stage2" .
cmp "$work/stage1" "$work/stage2"
echo "ok: stage 1 and stage 2 are the same ($(wc -c <"$work/stage1") bytes)"

cd "$GOROOT/doc/byexample/examples/hello-world"
gloss build "${flags[@]}" -o "$work/hello.boot" .
gloss build "${flags[@]}" -toolexec="$work/exec.sh" -o "$work/hello.glossc" .
cmp "$work/hello.boot" "$work/hello.glossc"
echo "ok: hello world is the same built by either compiler"
