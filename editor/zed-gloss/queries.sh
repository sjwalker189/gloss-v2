#!/bin/sh
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# Writes languages/gloss/highlights.scm from the tree-sitter grammar's
# queries, which are written for Neovim: Zed has its own names for some
# captures and doesn't know Neovim's predicates. Run it after
# ../tree-sitter-gloss/queries/highlights.scm changes.
set -e
cd "$(dirname "$0")"
{
	echo "; Written by queries.sh from ../tree-sitter-gloss/queries/highlights.scm."
	echo "; Don't edit: change that file and run queries.sh."
	echo
	# The spell-checking patterns are Neovim's alone.
	awk '
		/^; Spell$/ { skip = 2 }
		skip > 0 { if ($0 ~ /not-has-parent/) { skip = 0 } ; next }
		{ print }
	' ../tree-sitter-gloss/queries/highlights.scm |
		sed -e 's/ @spell//' \
			-e 's/#lua-match?/#match?/' \
			-e 's/@variable\.member/@property/g' \
			-e 's/@variable\.builtin/@variable.special/g' \
			-e 's/@comment\.documentation/@comment.doc/g' \
			-e 's/@string\.regexp/@string.regex/g' \
			-e 's/@character\.special/@string.special/g' \
			-e 's/@character/@string/g' \
			-e 's/@module/@namespace/g' \
			-e 's/@keyword\.directive/@preproc/g' \
			-e 's/@tag\.delimiter/@punctuation.bracket/g' \
			-e 's/@tag\.attribute/@attribute/g'
} >languages/gloss/highlights.scm
