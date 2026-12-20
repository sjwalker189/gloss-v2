# nvim-gloss

Gloss for Neovim 0.11 or later: the filetype for `.gl` files, the
language server (`gloss lsp`), and the tree-sitter grammar's highlight,
fold, indent and locals queries.

## Install

`gloss` must be on your `PATH` (see doc/gloss/first-hour.md).

The plugin is this directory of the Gloss repository. With a checkout of
the repository, add it to the runtime path:

```lua
vim.opt.runtimepath:append('~/src/gloss/editor/nvim-gloss')
```

or, with lazy.nvim:

```lua
{ dir = '~/src/gloss/editor/nvim-gloss' }
```

That is all the language server needs: open a `.gl` file and it starts,
with diagnostics, hover, go to definition, completion, references,
rename, formatting and code actions.

## Highlighting

Highlighting needs the parser, built once from the grammar. With
[nvim-treesitter](https://github.com/nvim-treesitter/nvim-treesitter)
(its `main` branch), the plugin registers the grammar, so:

```vim
:TSInstall gloss
```

To build from your checkout rather than from GitHub, name it before the
plugin loads:

```lua
vim.g.gloss_grammar = '~/src/gloss/editor/tree-sitter-gloss'
```

Without nvim-treesitter, build the parser yourself and put it where
Neovim looks for parsers:

```sh
cd editor/tree-sitter-gloss
cc -shared -fPIC -O2 -I src src/parser.c src/scanner.c -o ~/.local/share/nvim/site/parser/gloss.so
```

## Settings

- `vim.g.gloss_lsp = false`: don't start the language server.
- `vim.g.gloss_grammar = path`: the grammar to build the parser from.

To format on save:

```lua
vim.api.nvim_create_autocmd('BufWritePre', {
  pattern = '*.gl',
  callback = function() vim.lsp.buf.format() end,
})
```
