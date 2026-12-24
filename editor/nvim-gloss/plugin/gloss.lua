-- Copyright 2026 The Gloss Authors. All rights reserved.
-- Use of this source code is governed by a BSD-style
-- license that can be found in the LICENSE file.

-- Gloss for Neovim: the language server and the tree-sitter grammar.
if vim.g.loaded_gloss then
  return
end
vim.g.loaded_gloss = true

-- The server: `gloss lsp`, from lsp/gloss.lua. Set vim.g.gloss_lsp = false
-- to start it yourself.
if vim.g.gloss_lsp ~= false and vim.lsp.enable then
  vim.lsp.enable('gloss')
end

-- The grammar, for nvim-treesitter (its main branch): `:TSInstall gloss`
-- then builds the parser from the Gloss repository. vim.g.gloss_grammar
-- names a checkout of editor/tree-sitter-gloss to build from instead.
local function register()
  local ok, parsers = pcall(require, 'nvim-treesitter.parsers')
  if not ok then
    return
  end
  local info
  if vim.g.gloss_grammar then
    info = { path = vim.fn.expand(vim.g.gloss_grammar), generate = false }
  else
    info = {
      url = 'https://github.com/sjwalker189/gloss-v2',
      branch = 'v1',
      location = 'editor/tree-sitter-gloss',
      generate = false,
    }
  end
  parsers.gloss = { install_info = info, filetype = 'gloss' }
end

register()
-- nvim-treesitter loads its table of parsers afresh when it installs or
-- updates one, and says so.
vim.api.nvim_create_autocmd('User', { pattern = 'TSUpdate', callback = register })
vim.treesitter.language.register('gloss', 'gloss')
