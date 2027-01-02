#!/bin/sh
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# broken.sh EDIT: makes ./glossc, a compiler whose pass phiopt has been
# changed by the sed command EDIT
set -eu
ssa=$ROOT/compiler/lib/backend/ssa
sed "$1" "$ssa/phiopt.gl" >phiopt.gl
! cmp -s "$ssa/phiopt.gl" phiopt.gl
gloss list -deps -export -f \
	'{{if .Export}}packagefile {{.ImportPath}}={{.Export}}{{end}}' \
	cmd/glossc >all
others=$(gloss list -f '{{.GoFiles}}' cmd/glossc/backend/ssa |
	tr -d '[]' | tr ' ' '\n' | grep -v '^phiopt.gl$' |
	sed "s|^|$ssa/|")
"$T/glossc" -p cmd/glossc/backend/ssa -std -importcfg all \
	-pack -o ssa.a phiopt.gl $others
sed 's|^\(packagefile cmd/glossc/backend/ssa\)=.*|\1=ssa.a|' \
	all >broken
"$T/glosslink" -importcfg broken -o glossc \
	"$(sed -n 's/^packagefile cmd\/glossc=//p' all)"
