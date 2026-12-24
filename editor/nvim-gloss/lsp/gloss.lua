-- Copyright 2026 The Gloss Authors. All rights reserved.
-- Use of this source code is governed by a BSD-style
-- license that can be found in the LICENSE file.

-- The Gloss language server, for Neovim 0.11 or later: this file is found
-- on the runtime path by vim.lsp.enable('gloss').
return {
  cmd = { 'gloss', 'lsp' },
  filetypes = { 'gloss' },
  root_markers = { 'gloss.toml', '.git' },
}
