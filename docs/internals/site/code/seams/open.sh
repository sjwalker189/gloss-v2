# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

mkdir tree
(cd "$ROOT" && tar cf - gloss.toml compiler prelude runtime std sys) |
	(cd tree && tar xf -)
ln -s "$ROOT/pkg" tree/pkg
cd tree/compiler/lib
sed 's/^pub fn scan(/fn ownScan(/' "$ROOT/compiler/lib/syntax/syntax.gl" >syntax/syntax.gl
sed 's/^pub fn parse(/fn ownParse(/' "$ROOT/compiler/lib/cst/parser.gl" >cst/parser.gl
cp ../../../seams/scan.gl syntax/seam.gl
cp ../../../seams/parse.gl cst/seam.gl
cd ../bin/glossc
GLOSS_ROOT=$(cd ../../.. && pwd) gloss build -trimpath -o ../../../../glossc-open .
