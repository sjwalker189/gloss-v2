# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# layout.sh says where the tree keeps things. The scripts beside it read
# it, having set here to their own directory:
#
#	here=$(cd "$(dirname "$(readlink -f "$0")")" && pwd)
#	. "$here/layout.sh"
#
# The tree is laid out in one of two ways, and the scripts work in both
# (the toolchain does too: src/cmd/glossc/internal/importpath/tree.gl).
# Today's has every package in src, and these scripts in misc/gloss. The
# tree as a workspace of projects has std, prelude, sys, ui, runtime,
# compiler and tools, each with a lib/ or a bin/, and these scripts in
# scripts. It is the second if it has std/lib.
#
# It sets:
#
#	root       the tree
#	layout     src or projects
#	rtlib      the runtime's directory (its assembly headers)
#	examples   the programs of Gloss by Example
#	perf       the performance gates' anchor
#	benches    the directory of the benchmarks: glbench, stdbench, zerocost
#	tests      the language tests
#	refcheck, testgloss   the programs that check the reference and run the tests
#	members    the directories of the root that hold the tree's packages
#
# and tooldir name, which prints the directory of a program of the
# toolchain: glossc, glossasm, glosslink, glosstool or gloss.
if [ -d "$here/../std/lib" ]; then
	root=$(cd "$here/.." && pwd)
	layout=projects
	rtlib=$root/runtime/lib
	examples=$root/docs/byexample/examples
	perf=$root/tools/perf
	benches=$root/tools/bin
	tests=$root/compiler/tests
	refcheck=$root/tools/bin/refcheck
	testgloss=$root/tools/bin/testgloss
	members="std prelude sys ui runtime compiler"
else
	root=$(cd "$here/../.." && pwd)
	layout=src
	rtlib=$root/src/runtime
	examples=$root/doc/byexample/examples
	perf=$root/misc/gloss/perf
	benches=$root/misc/gloss/perf
	tests=$root/test/gloss
	refcheck=$root/misc/gloss/refcheck
	testgloss=$root/misc/gloss/testgloss
	members="src"
fi

tooldir() {
	if [ "$layout" = projects ]; then
		echo "$root/compiler/bin/$1"
	elif [ "$1" = glossc ]; then
		echo "$root/src/cmd/glossc"
	else
		echo "$root/src/cmd/glossc/$1"
	fi
}
