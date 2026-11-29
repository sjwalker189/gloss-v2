#!/bin/sh
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# frontend-test.sh runs packages' tests with the glossc of this checkout
# (doc/gloss/selfhost.md): it builds cmd/glossc, then runs gloss test with
# that glossc as the compiler (-toolexec), so a change to the front end is
# tested without installing it. glossc's own front end compiles every
# package; GLOSSFRONT=v1 compiles with v1's instead, and GLOSSFRONT=
# prefix,... only those packages with glossc's (for bisecting). A fresh
# build cache keeps other objects out.
#
#	misc/gloss/frontend-test.sh                     # gloss/...
#	GLOSSFRONT=gloss/ misc/gloss/frontend-test.sh gloss/std/strings
set -e
root=$(cd "$(dirname "$(readlink -f "$0")")/../.." && pwd)
export GOROOT="$root"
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
GOCACHE="$work/cache" gloss test -toolexec="$work/toolexec" "${@:-gloss/...}"
