# prelude: what every package has

The one package that every Gloss package imports without saying so:
`Option` and `Result`, `List`, `Map` and `Set`, `Iterator`, the methods
of strings and numbers, `Context`, sorting and comparison.

- `lib/` is the package. Its path is `gloss/core` (`std.core` where it is
  named), not the project's name; a later change renames it.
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
