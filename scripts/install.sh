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
# $GLOSS_BOOTSTRAP (a Gloss tree, or a directory scripts/bootstrap.sh
# made, holding bin/gloss and pkg/tool/<os>_<arch>), or else the one this
# checkout has installed, which builds its successor. A checkout with
# neither fetches the published one the tree pins, and refuses it if it
# is not the bytes scripts/bootstrap.sums says (scripts/fetch-bootstrap.sh).
# It builds the
# toolchain twice: with the bootstrap (stage 1), then with stage 1
# (stage 2, which is installed).
#
#	scripts/install.sh            # for working in this checkout
#	scripts/install.sh -release   # for packaging (scripts/dist.sh)
#
# -release builds with -trimpath, and a third time: the programs name
# their sources by package (cmd/glossc/check/resolve.gl), not by where
# this checkout is, so the same commit and bootstrap give the same bytes
# in any directory (scripts/check-repro.sh checks that they do). Without
# it they hold this checkout's paths, which a debugger opens.
set -e
here=$(cd "$(dirname "$(readlink -f "$0")")" && pwd)
. "$here/layout.sh"
# GLOSS_ROOT names the tree to the stages' gloss commands (they don't run
# from its bin), and the target is this machine.
export GLOSS_ROOT="$root"
unset GLOSS_OS GLOSS_ARCH
boot=${GLOSS_BOOTSTRAP:-$root}
if [ -z "$GLOSS_BOOTSTRAP" ] && [ ! -x "$boot/bin/gloss" ]; then
	# A fresh checkout: fetch the pinned bootstrap toolchain.
	boot=$("$here/fetch-bootstrap.sh") || {
		echo "install.sh: no Gloss toolchain to build with: set GLOSS_BOOTSTRAP to one (see scripts/bootstrap.sh)" >&2
		exit 2
	}
fi
if [ ! -x "$boot/bin/gloss" ]; then
	echo "install.sh: no Gloss toolchain in $boot (bin/gloss)" >&2
	exit 2
fi
host=$("$boot/bin/gloss" env GLOSS_HOST_OS)_$("$boot/bin/gloss" env GLOSS_HOST_ARCH)
if [ ! -x "$boot/pkg/tool/$host/glossc" ]; then
	echo "install.sh: $boot has no Gloss toolchain for $host (pkg/tool/$host/glossc)" >&2
	exit 2
fi
tooldir=$root/pkg/tool/$host
flags=
parser=
for arg; do
	case $arg in
	-release) flags=-trimpath ;;
	-parser) parser=1 ;;
	*)
		echo "usage: install.sh [-release] [-parser]" >&2
		exit 2
		;;
	esac
done
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

# The headers the runtime's assembly includes.
mkdir -p "$root/pkg/include"
for h in textflag.h funcdata.h asm_amd64.h; do
	cp "$rtlib/$h" "$root/pkg/include/$h"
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
	for t in glossc glossasm glosslink glosstool gloss; do
		(cd "$(tooldir "$t")" && "$work/$1/gloss" build $flags -o "$work/$2/$t" .)
	done
}
stage s0 s1
stage s1 s2
if [ -n "$flags" ]; then
	# A third time for a release. Stage 1 is the bootstrap's work and
	# may say where it was built (a bootstrap from before -trimpath was
	# whole does); stage 2 does not, but its build IDs hold stage 1's;
	# stage 3 holds only stage 2's.
	stage s2 s3
	rm -rf "$work/s2"
	mv "$work/s3" "$work/s2"
fi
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

if [ -n "$parser" ] && command -v nvim >/dev/null 2>&1; then
	nvim --headless -c "lua require('nvim-treesitter').install({'gloss'}, {force = true}):wait(240000)" -c 'qa!' 2>&1 | tail -1
	echo
fi
