#!/bin/sh
# Reads a Gloss interface through AT-SPI2 as a screen reader does (pyatspi
# in a container, the app on a headless sway in a D-Bus session): its
# tree, a press by its action, and a focus event.
# Usage: misc/gloss/ui/linux/atspi.sh [arm64|amd64]
set -e
arch=${1:-arm64}
here=$(cd "$(dirname "$0")" && pwd)
out="$HOME/.cache/gloss-atspi"
mkdir -p "$out"
docker build -q --platform "linux/$arch" -t "gloss-fonts:$arch" "$here" >/dev/null
docker build -q --platform "linux/$arch" --build-arg ARCH="$arch" -t "gloss-wayland:$arch" "$here/wayland" >/dev/null
docker build -q --platform "linux/$arch" --build-arg ARCH="$arch" -t "gloss-atspi:$arch" "$here/atspi" >/dev/null
(cd "$here/wlinput" && GOOS=linux GOARCH="$arch" gloss build -o "$out/wlinput" .)
cp "$here/wayland/sway.sh" "$here/atspi/run.sh" "$here/atspi/reader.py" "$out/"
got=$(docker run --rm --platform "linux/$arch" -v "$out":/t "gloss-atspi:$arch" dbus-run-session -- /t/sway.sh /t/run.sh 2>/dev/null | grep -v "SpiRegistry")
echo "$got"
echo "$got" | grep -q "button 'go'" && echo "$got" | grep -q "^pressed" && echo "$got" | grep -q "focus events: \[\"entry 'name'\"\]" && echo "$got" | grep -q "clicks: 1" || { echo FAIL; exit 1; }
echo PASS
