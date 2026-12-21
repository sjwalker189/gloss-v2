#!/bin/sh
# gloss runs the Gloss toolchain of this checkout. Symlink it into a
# directory on PATH (for example ln -s $PWD/misc/gloss/gloss-wrapper.sh
# ~/.local/bin/gloss). (The gloss command finds its tree from where it
# is, through symbolic links, so a symlink to bin/gloss works too.)
here=$(cd "$(dirname "$(readlink -f "$0")")" && pwd)
. "$here/layout.sh"
exec "$root/bin/gloss" "$@"
