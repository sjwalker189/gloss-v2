# tree-sitter-gloss

A [tree-sitter](https://tree-sitter.github.io) grammar for Gloss (`.gl`
files), the Go-based language in this repository (see `../../GLOSS.md`).

`grammar.js` extends the Go grammar of
[tree-sitter-go](https://github.com/tree-sitter/tree-sitter-go)
(vendored as `go.js`, MIT, see `LICENSE-tree-sitter-go`) with the Gloss
constructs: enums, tuples, unions, `move struct` types, arrow functions,
switch expressions and patterns with guards, `x?`, `x is T`, `.Variant`,
`...spread`, `if let`, constructors (`User(name: "a")`, `(k: v)`), list and
map literals (`[1, 2]`, `["a": 1]`, `[:]`), pipelines (`x |> f`), casts, overload sets, template literals (`` `a ${x}` ``), `echo` and `todo`. The queries in `queries/` are based
on nvim-treesitter's Go queries (Apache-2.0).

```sh
tree-sitter generate   # regenerate src/ after editing grammar.js
tree-sitter test       # run test/corpus
```

Neovim (nvim-treesitter `main` branch) can install it from this directory:

```lua
require('nvim-treesitter.parsers').gloss = {
  install_info = { path = '/path/to/gloss/editor/tree-sitter-gloss', queries = 'queries' },
  filetype = 'gloss',
}
```

`echo` and `todo` are keywords in this grammar, although Gloss lets them
be shadowed, so code using a package or variable named `echo` (such as
`echo.New()`) is parsed as an echo expression.
