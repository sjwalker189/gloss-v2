#!/bin/sh
# install.sh brings the toolchain linked as `gloss` (misc/gloss/gloss-wrapper.sh)
# up to date with this checkout: the gloss command, the compiler and linker,
# and glosstool (gloss lsp, gloss fmt). With -parser it also rebuilds the
# Neovim tree-sitter parser from editor/tree-sitter-gloss.
#
# It is incremental, so after a small change it takes a few seconds. For a
# change to the runtime or the bootstrap, run src/make.bash instead.
set -e
GOROOT=$(cd "$(dirname "$(readlink -f "$0")")/../.." && pwd)
export GOROOT
PATH=$GOROOT/bin:$PATH
export PATH

cd "$GOROOT/src"
go install cmd/go cmd/compile cmd/link cmd/asm cmd/compile/glosstool
# bin/gloss is bin/go under the name the toolchain looks for.
[ -L "$GOROOT/bin/gloss" ] || ln -sf go "$GOROOT/bin/gloss"
echo "gloss: $("$GOROOT/bin/gloss" version)"

if [ "$1" = "-parser" ] && command -v nvim >/dev/null 2>&1; then
	nvim --headless -c "lua require('nvim-treesitter').install({'gloss'}, {force = true}):wait(240000)" -c 'qa!' 2>&1 | tail -1
	echo
fi
