# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# layout.sh says where the tree keeps things. The scripts beside it read
# it, having set here to their own directory:
#
#	here=$(cd "$(dirname "$(readlink -f "$0")")" && pwd)
#	. "$here/layout.sh"
#
# The tree is a workspace of projects: std, prelude, sys, ui, runtime,
# compiler and tools, each with a lib/ or a bin/, and these scripts in
# scripts (the toolchain's side of it is
# compiler/lib/internal/importpath/tree.gl).
#
# It sets:
#
#	root       the tree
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
root=$(cd "$here/.." && pwd)
rtlib=$root/runtime/lib
examples=$root/docs/byexample/examples
perf=$root/tools/perf
benches=$root/tools/bin
tests=$root/compiler/tests
refcheck=$root/tools/bin/refcheck
testgloss=$root/tools/bin/testgloss
members="std prelude sys ui runtime compiler"

tooldir() {
	echo "$root/compiler/bin/$1"
}
