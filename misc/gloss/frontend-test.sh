#!/bin/sh
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# frontend-test.sh runs packages' tests with glossc's own front end (M2 of
# doc/gloss/selfhost.md): it builds cmd/glossc from this checkout, then
# runs gloss test with that glossc as the compiler (-toolexec) and
# GLOSSFRONT naming the packages it compiles with its front end (the
# others compile with v1's). A fresh build cache keeps v1's objects out.
#
#	misc/gloss/frontend-test.sh                 # gloss/std/...
#	GLOSSFRONT=gloss/ misc/gloss/frontend-test.sh gloss/std/strings
set -e
root=$(cd "$(dirname "$(readlink -f "$0")")/../.." && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
(cd "$root/src/cmd/glossc" && gloss build -o "$work/glossc" .)
cat > "$work/toolexec" <<EOF
#!/bin/sh
tool="\$1"; shift
case "\$(basename "\$tool")" in
glossc) exec "$work/glossc" "\$@" ;;
*) exec "\$tool" "\$@" ;;
esac
EOF
chmod +x "$work/toolexec"
cd "$root/src"
GLOSSFRONT=${GLOSSFRONT:-gloss/std/} GOCACHE="$work/cache" \
	gloss test -toolexec="$work/toolexec" "${@:-gloss/std/...}"
