# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# usage: byhand.sh NAME PACKAGE...: compiles seams/NAME.gl to NAME
name=$1
shift
(cd "$ROOT" && gloss list -deps -export -f \
	'{{if .Export}}packagefile {{.ImportPath}}={{.Export}}{{end}}' "$@") >importcfg
"$T/glossc" -p main -importcfg importcfg -pack -o $name.a seams/$name.gl
"$T/glosslink" -importcfg importcfg -o $name $name.a
