-- Copyright 2026 The Gloss Authors. All rights reserved.
-- Use of this source code is governed by a BSD-style
-- license that can be found in the LICENSE file.

-- Per-buffer settings for Gloss. `gloss fmt` indents with tabs.
vim.bo.commentstring = '// %s'
vim.bo.comments = 's1:/*,mb:*,ex:*/,://'
vim.bo.expandtab = false
vim.bo.suffixesadd = '.gl'

-- Highlighting, folds and indents come from the tree-sitter parser, if
-- it is installed (see the README).
if pcall(vim.treesitter.start) then
  vim.bo.syntax = ''
end
