#!/bin/sh
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# install.sh builds and installs the Gloss toolchain of this checkout: the
# gloss command (bin/gloss), and the compiler, assembler, linker and
# glosstool (gloss fmt, gloss lsp) in pkg/tool/<os>_<arch>: glossc,
# glossasm, glosslink and glosstool. With -parser it also rebuilds the
# Neovim tree-sitter parser from editor/tree-sitter-gloss.
#
# Gloss is written in Gloss, so a Gloss toolchain builds it: the one in
# $GLOSS_BOOTSTRAP (a Gloss tree, or a directory misc/gloss/bootstrap.sh
# made, holding bin/gloss and pkg/tool/<os>_<arch>), or else the one this
# checkout has installed, which builds its successor. A checkout with
# neither fetches a published one (misc/gloss/fetch-bootstrap.sh). It builds the
# toolchain twice: with the bootstrap (stage 1), then with stage 1
# (stage 2, which is installed).
set -e
root=$(cd "$(dirname "$(readlink -f "$0")")/../.." && pwd)
# GLOSS_ROOT names the tree to the stages' gloss commands (they don't run
# from its bin), and the target is this machine.
export GLOSS_ROOT="$root"
unset GLOSS_OS GLOSS_ARCH
# Until the next bootstrap release: the bootstrap's gloss and tools read
# these variables by their earlier names (GLOSSROOT, GLOSSOS, GLOSSARCH,
# GLOSSCACHE), which the toolchain of this tree ignores. Stage 0 is given
# those too; the three marked lines go when the bootstrap reads GLOSS_ROOT.
export GLOSSROOT="$root"                                 # until the next bootstrap
unset GLOSSOS GLOSSARCH                                  # until the next bootstrap
[ -z "$GLOSS_CACHE" ] || export GLOSSCACHE="$GLOSS_CACHE" # until the next bootstrap
boot=${GLOSS_BOOTSTRAP:-$root}
if [ -z "$GLOSS_BOOTSTRAP" ] && [ ! -x "$boot/bin/gloss" ]; then
	# A fresh checkout: fetch a published bootstrap toolchain.
	boot=$("$root/misc/gloss/fetch-bootstrap.sh") || {
		echo "install.sh: no Gloss toolchain to build with: set GLOSS_BOOTSTRAP to one (see misc/gloss/bootstrap.sh)" >&2
		exit 2
	}
fi
if [ ! -x "$boot/bin/gloss" ]; then
	echo "install.sh: no Gloss toolchain in $boot (bin/gloss)" >&2
	exit 2
fi
# glossenv prints a variable of the bootstrap's gloss env. (Until the
# next bootstrap release it may know the variable by its earlier name
# only, the second argument.)
glossenv() {
	v=$("$boot/bin/gloss" env "$1")
	[ -n "$v" ] || v=$("$boot/bin/gloss" env "$2")
	echo "$v"
}
host=$(glossenv GLOSS_HOST_OS GLOSSHOSTOS)_$(glossenv GLOSS_HOST_ARCH GLOSSHOSTARCH)
if [ ! -x "$boot/pkg/tool/$host/glossc" ]; then
	echo "install.sh: $boot has no Gloss toolchain for $host (pkg/tool/$host/glossc)" >&2
	exit 2
fi
tooldir=$root/pkg/tool/$host
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

# The headers the runtime's assembly includes.
mkdir -p "$root/pkg/include"
for h in textflag.h funcdata.h asm_amd64.h; do
	cp "$root/src/runtime/$h" "$root/pkg/include/$h"
done

# Stage 0 is the bootstrap's (copied: the stages replace the tools of
# this checkout, which may be the bootstrap).
mkdir "$work/s0"
cp "$boot/bin/gloss" "$work/s0/gloss"
for t in glossc glossasm glosslink glosstool; do
	cp "$boot/pkg/tool/$host/$t" "$work/s0/$t"
done

# stage builds the toolchain into $work/$2 with the one in $work/$1.
stage() {
	mkdir -p "$tooldir" "$work/$2"
	for t in glossc glossasm glosslink; do
		rm -f "$tooldir/$t"
		cp "$work/$1/$t" "$tooldir/$t"
	done
	for t in glossc glossc/glossasm glossc/glosslink glossc/glosstool glossc/gloss; do
		(cd "$root/src/cmd" && "$work/$1/gloss" build -o "$work/$2/$(basename "$t")" "./$t")
	done
}
stage s0 s1
stage s1 s2
# Each tool is removed before it is copied: macOS kills a signed binary
# overwritten in place, as the kernel still holds the old file's signature.
for t in glossc glossasm glosslink glosstool; do
	rm -f "$tooldir/$t"
	cp "$work/s2/$t" "$tooldir/$t"
done
mkdir -p "$root/bin"
rm -f "$root/bin/gloss"
cp "$work/s2/gloss" "$root/bin/gloss"
echo "gloss: $("$root/bin/gloss" version)"

if [ "$1" = "-parser" ] && command -v nvim >/dev/null 2>&1; then
	nvim --headless -c "lua require('nvim-treesitter').install({'gloss'}, {force = true}):wait(240000)" -c 'qa!' 2>&1 | tail -1
	echo
fi
