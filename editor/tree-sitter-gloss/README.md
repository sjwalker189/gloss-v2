# tree-sitter-gloss

A [tree-sitter](https://tree-sitter.github.io) grammar for Gloss (`.gl`
files), the Go-based language in this repository (see `../../GLOSS.md`).

`grammar.js` extends the Go grammar of
[tree-sitter-go](https://github.com/tree-sitter/tree-sitter-go)
(vendored as `go.js`, MIT, see `LICENSE-tree-sitter-go`) with the Gloss
syntax:

- `fn` in place of Go's `func` (declarations, methods, literals, types),
  and `pub` before a top-level `fn`, `type`, `var` or `const`;
- Go's `const` declarations;
- enums, tuples, unions and overload sets; keyword-first type declarations with methods in their braces
  (`fn area = { areaCircle, areaRect }`);
- arrow functions, switch expressions and patterns with guards, `x?`,
  `x is T`, `.Variant`, `...spread`, casts, `clone x`;
- declarations `val x = v` and `var x = v` (Go's `:=` is gone), range
  loops `for k, v in m`, pattern tests `if val Some(x) = v { ... }` and
  loops `for val Some(e) = cur { ... }`;
- constructors with labeled arguments (`User(name: "a")`, `f(:a, :b)`),
  object literals (`{f: v}`, `{...s, f: v}`, `{1, 2}`, `{"a": 1}`, `{}`)
  and list literals (`[1, 2]`);
- channel directions `send chan T` / `recv chan T` and channel
  constructors `chan T(n)`;
- `go { ... }` / `defer { ... }` blocks, `yield v`;
- pipelines (`x |> f(a)`, `x |> _.m()`), template literals
  (`` `a ${x}` ``), `echo` and `todo`;
- keywords as names after `.` and as method names (`xs.map(f)`,
  `fn (l List[T]) map[U any](...)`).

A file holds declarations only: unlike tree-sitter-go, statements are not
accepted at the top level. The queries in `queries/` are based on
nvim-treesitter's Go queries (Apache-2.0).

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

`val` is contextual, as in the compiler: the external scanner
(`src/scanner.c`) makes it a keyword only where a name follows it, or a
space and `.`, `(` or `[` (a pattern), so `val = 1`, `val.f()`,
`val, ok = m[k]` and `for val in xs` use a variable named `val`.

`echo` and `todo` are keywords in this grammar, although Gloss lets them
be shadowed, so code using a package or variable named `echo` (such as
`echo.New()`) is parsed as an echo expression.
