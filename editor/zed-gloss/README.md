# Gloss for Zed

Highlighting, brackets, indentation and the outline for `.gl` files, from
the tree-sitter grammar in `../tree-sitter-gloss`, and the language
server, `gloss lsp`.

## Install

`gloss` must be on your `PATH`. In Zed, run **zed: install dev extension**
and choose this directory. Zed builds the extension (it needs Rust, from
rustup) and fetches the grammar at the commit `extension.toml` names.

To use another gloss command:

```json
{ "lsp": { "gloss": { "binary": { "path": "/path/to/gloss", "arguments": ["lsp"] } } } }
```

## Changing it

- `languages/gloss/highlights.scm` is written by `queries.sh` from the
  grammar's own queries; change those and run it.
- After the grammar changes, set `rev` in `extension.toml` to a commit
  that has it.
