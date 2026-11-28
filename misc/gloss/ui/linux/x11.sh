#!/bin/sh
# Runs a Gloss interface on an X server (Xvfb, in a container, no window
# manager) and checks typing, clicking, the clipboard, the primary
# selection and drag and drop (XDND, between two of them) reach it; the
# screenshot is left in $HOME/.cache/gloss-x11/x11.png.
# Usage: misc/gloss/ui/linux/x11.sh [arm64|amd64]
set -e
arch=${1:-arm64}
here=$(cd "$(dirname "$0")" && pwd)
out="$HOME/.cache/gloss-x11"
mkdir -p "$out"
docker build -q --platform "linux/$arch" -t "gloss-fonts:$arch" "$here" >/dev/null
docker build -q --platform "linux/$arch" --build-arg ARCH="$arch" -t "gloss-x11:$arch" "$here/x11" >/dev/null
(cd "$here/wlinput" && GOOS=linux GOARCH="$arch" gloss build -o "$out/wlinput" .)
cp "$here/x11/run.sh" "$here/x11/data.sh" "$out/"
got=$(docker run --rm --platform "linux/$arch" -v "$out":/t "gloss-x11:$arch" /t/run.sh | tr '\n' '|')
echo "$got"
[ "$got" = "paste: Gloss!|name: Gloss! clicks: 2|" ] || { echo FAIL; exit 1; }
data=$(docker run --rm --platform "linux/$arch" -v "$out":/t "gloss-x11:$arch" /t/data.sh | tr '\n' '|')
echo "$data"
[ "$data" = "dropped: from gloss|primary: selected words|name: from primary clicks|" ] || { echo FAIL; exit 1; }
echo PASS
