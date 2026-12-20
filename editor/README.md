# Gloss in your editor

Everything here is built on two things: the language server, `gloss lsp`
(errors as you type, hover, go to definition, completion, references,
rename, formatting, code actions, semantic tokens), and the tree-sitter
grammar in `tree-sitter-gloss`.

| Editor | Package | Has |
| --- | --- | --- |
| Neovim 0.11+ | [nvim-gloss](nvim-gloss) | filetype, language server, tree-sitter queries |
| Visual Studio Code | [vscode-gloss](vscode-gloss) | TextMate grammar, language server, format on save |
| Zed | [zed-gloss](zed-gloss) | tree-sitter grammar and queries, language server |
| Helix | below | language server, tree-sitter grammar |

Each package's README says how to install it from a checkout of this
repository. None is in an editor's marketplace yet.

## Helix

Add to `~/.config/helix/languages.toml`:

```toml
[[language]]
name = "gloss"
scope = "source.gloss"
file-types = ["gl"]
roots = ["gloss.toml", ".git"]
comment-token = "//"
block-comment-tokens = { start = "/*", end = "*/" }
indent = { tab-width = 4, unit = "\t" }
language-servers = ["gloss"]
auto-format = true

[language-server.gloss]
command = "gloss"
args = ["lsp"]

[[grammar]]
name = "gloss"
source = { git = "https://github.com/sjwalker189/gloss-v2", rev = "v1", subpath = "editor/tree-sitter-gloss" }
```

then build the grammar with `hx --grammar fetch && hx --grammar build`.
The grammar's queries are written for Neovim; Helix needs its own under
`~/.config/helix/runtime/queries/gloss/`, and there are none here yet,
so Helix has the language server without highlighting.

## Any other editor

Run `gloss lsp` for `*.gl` files: it speaks the Language Server Protocol
over standard input and output.
