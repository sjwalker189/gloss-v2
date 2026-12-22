# prelude: what every package has

The one package that every Gloss package imports without saying so:
`Option` and `Result`, `List`, `Map` and `Set`, `Iterator`, the methods
of strings and numbers, `Context`, sorting and comparison.

- `lib/` is the package. Its path is `gloss/prelude`, the project's
  name, and `std.prelude` where an import names it (few do: its names
  are there without one).
- There is no `bin/`.

```sh
cd prelude
gloss build ./lib           # compiles it: it has no tests of its own
gloss test gloss/std/...    # what is built on it tests it
```

It is below the standard library, so it may import only `std.sys` and
`std.runtime`: nothing in `std` (which is built on it), `ui`, `compiler`
or `tools`. The compiler knows many of its names (a `for` over an
`Iterator`, `?` on a `Result`), so a change here is often a change in
`compiler/lib` too.
