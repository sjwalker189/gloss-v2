#!/bin/sh
# gloss runs the Gloss toolchain of this checkout. Symlink it into a
# directory on PATH (for example ln -s $PWD/misc/gloss/gloss-wrapper.sh
# ~/.local/bin/gloss). It pins GOROOT to the checkout, because tools such
# as mise export a GOROOT for stock Go, which would otherwise win.
GOROOT=$(cd "$(dirname "$(readlink -f "$0")")/../.." && pwd)
export GOROOT
exec "$GOROOT/bin/gloss" "$@"
