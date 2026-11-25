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
# The toolchain is built by the bootstrap compiler, cmd/compile.
GLOSSBOOTSTRAP=1 go install cmd/go cmd/compile cmd/link cmd/asm cmd/compile/glosstool
# The toolchain written in Gloss (doc/gloss/selfhost.md): glossc, glossasm
# and glosslink, which the go command uses in place of compile, asm and
# link when they are installed (GLOSSBOOTSTRAP=1 uses Go's), and gloss,
# the go command in Gloss, which bin/gloss is, and glosstool (gloss fmt,
# gloss lsp), over the Go one. They are installed only if
# their translation (cmd/glossc/goport) is of the current Go sources;
# otherwise bin/gloss is bin/go under the name the toolchain looks for.
goport=$GOROOT/src/cmd/glossc/goport
tools=$GOROOT/pkg/tool/$(go env GOHOSTOS)_$(go env GOHOSTARCH)
if [ "$(cat "$goport/SOURCES" 2>/dev/null)" = "$("$goport/stamp.sh")" ]; then
	GLOSSBOOTSTRAP=1 go install cmd/glossc cmd/glossc/glossasm cmd/glossc/glosslink cmd/glossc/gloss cmd/glossc/glosstool
	rm -f "$GOROOT/bin/gloss"
	cp "$tools/gloss" "$GOROOT/bin/gloss"
else
	rm -f "$tools/glossc" "$tools/glossasm" "$tools/glosslink" "$tools/gloss" "$GOROOT/bin/gloss"
	ln -sf go "$GOROOT/bin/gloss"
	echo "gloss: the Gloss toolchain is out of date with Go's: run src/cmd/glossc/goport/port.sh (using Go's tools until then)"
fi
echo "gloss: $("$GOROOT/bin/gloss" version)"

if [ "$1" = "-parser" ] && command -v nvim >/dev/null 2>&1; then
	nvim --headless -c "lua require('nvim-treesitter').install({'gloss'}, {force = true}):wait(240000)" -c 'qa!' 2>&1 | tail -1
	echo
fi
