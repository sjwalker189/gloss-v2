# Migrating code from Gloss 0.x

Gloss changed a great deal on the way to 1.0. This page lists what code
written for earlier versions needs, in the order the changes were made,
and which tool rewrites each one.

The tools of sections 1 to 3 are not in the current toolchain (section
6's is): they did their work on the Gloss tree itself and were removed
(commit 3c776e2453). They ship in the bootstrap releases up to and including
`bootstrap-20261129-cf071be399`. To use them, fetch that release and run
its `glosstool` on your code:

```sh
boot=$(GLOSS_BOOTSTRAP_TAG=bootstrap-20261129-cf071be399 misc/gloss/fetch-bootstrap.sh)
host=$("$boot/bin/gloss" env GOHOSTOS)_$("$boot/bin/gloss" env GOHOSTARCH)
"$boot/pkg/tool/$host/glosstool" v1 ./...
```

Most passes use the types of the code, so the code must type-check with
that release before a pass runs. Run them in this order, committing in
between, and read the diffs.

## 1. Constructions (`glosstool fix`)

Go-style composite literals became Gleam-style constructor calls.

| Before | After |
|---|---|
| `User{Name: "a"}` | `User(Name: "a")` |
| `Shape.Rect{w: 2, h: 3}` | `Shape.Rect(w: 2, h: 3)` |
| `[]int{1, 2}` | `[1, 2]`, or `List<int>([1, 2])` where the type can't be inferred |
| `map[string]int{"a": 1}` | `["a": 1]`, or `Map<string, int>([...])` |
| `case .Rect{w, h}:` | `case .Rect(w, h):` |

`glosstool fix -tour` also rewrites the forms of the earlier tour syntax.
`glosstool lits` does the same for code in Go's own style (`T{a, b}`,
`&T{...}`, `iota` groups, `x.(type)` switches).

## 2. The v1 language (`glosstool v1`)

`glosstool v1` runs every pass below; flags select some of them.

| Flag | Before | After |
|---|---|---|
| `-ref` | `Ref[T]`, `Ref(v)`, `r.get()`, `r.set(v)` | `*T`, `&v`, `*r`, `*r = v` |
| `-decls` | `type T struct {...}`; `fn (r *T) m()` | `struct T {...}` (likewise `enum`, `interface`), methods inside the braces: `mut fn m()`, `fn m()`, receiver `self` |
| `-lazy` | eager `List.map`, `filter`, `keys`... used as lists | lazy `Seq`s, with `.collect()` added where a List is needed |
| `-generics` | `fn f[T any]`, `List[int]`, `map[K]V` | `fn f<T any>`, `List<int>`, `map<K, V>` |
| `-types` | `int32`, `uint8`, `float64` | `i32`, `u8`, `f64` (Go's names are errors) |

These changes have no tool and are made by hand:

- `todo("msg")` is `todo "msg"`.
- `()` as a type or value is `void`: `Result<void, E>`, `Ok()`.
- There is no `char` type: bytes are `u8`, code points `rune`.
- `go f()`, `chan T`, `<-ch` and the `select` statement are errors. Use
  package `sync`: `sync.spawn(() => f())` returns a `Task<T>`,
  `Channel<T>(n)` has `send`, `receive` and `close`, and `sync.select(...)`
  chooses among `ch.onReceive(...)`, `ch.onSend(...)` and `otherwise(...)`.
- Typestate (methods on instantiations, move types) is gone.
- `import std.p as name`, `import std.p.{a, b}` and `import std.p.*`
  replace Go's import forms. String paths (`import "p" as { a, b }`)
  are deprecated and are removed before 1.0: they compile with a
  warning, and `glosstool imports -w` rewrites them as dotted ones.

## 3. Declarations (`glosstool valvar`)

| Before | After |
|---|---|
| `x := v` | `val x = v`, or `var x = v` if `x` is assigned later |
| `for i, x := range xs` | `for i, x in xs` (`for x in xs` over the elements) |
| `if P := v; ...` | `if val P = v` |
| `const n = 4` in a function | `val n = 4` (a `val` of constants is a constant) |

`:=` is an error.

## 4. Packages and builds (by hand)

- There are no Go modules: delete `gloss.mod` and `gloss.sum`. A program
  imports its own packages by their path from its root (`import parser;`),
  and other projects by owner and name through a `gloss.toml`
  (doc/gloss/packages.md);
  the `package` clause is optional (`main` when the package has
  `fn main`, otherwise the directory's name).
- Build constraints are `#build expr` (`#build darwin || linux`), not
  `//go:build`.
- Compiler directives are attributes on the declaration: `//go:noinline`
  is `@noinline`, `//go:nosplit` is `@nosplit`, `//go:linkname x pkg.y`
  is `@linkname("pkg.y")`, and so on. `//go:embed f` is `#embed("f")`.
  `//go:` lines are errors.
- The `gloss` command is no longer Go's. Its environment is
  `GLOSSROOT`, `GLOSSOS`, `GLOSSARCH` and `GLOSSCACHE`; the `GO*`
  variables are ignored. `gloss env GOHOSTOS` and `GOHOSTARCH` still
  answer, for scripts.
- Debug with lldb (or gdb on Linux), not Delve: the debug information
  no longer says its language is Go. `misc/gloss/dlv` is gone; load
  `misc/gloss/lldb/gloss.py` in lldb instead of `gloss.star` in Delve.

## 5. Go packages

`import "golang/p"` still reaches Go's library, translated to Gloss, and
a Go function's `(T, error)` results still arrive as a `Result`. Both
are going away before 1.0: use `gloss/std` packages, which are the
default for every import path they cover.

## 6. Collection types (`glosstool collections`)

The collection types became named generics, and every list and map has
the collection methods, so nothing wraps them any more.

| Before | After |
|---|---|
| `[]T` | `List<T>` |
| `[N]T` | `Array<T, N>` (`N` is any constant expression) |
| `[...]T{...}` | `Array<T, _>` (the length comes from the literal) |
| `map<K, V>` | `Map<K, V>` |
| `List(xs).filter(p)`, `xs \|> List \|> ...` | `xs.filter(p)`, `xs \|> ...` |
| `Map(m).get(k)` | `m.get(k)` |
| `xs.slice()` | `xs` (`slice` still works and returns the list) |

Unlike the earlier passes, this tool is in the current toolchain, and it
works on the syntax alone, so the code need not type-check:

```sh
gloss tool glosstool collections .         # list the files that would change
gloss tool glosstool collections -w .      # rewrite them
```

A path is a `.gl` file, a `.md` file (its ```` ```gloss ```` blocks) or a
directory. It leaves `List(x)` and `Map(x)` alone in a package that
declares its own `List` or `Map`, and it doesn't touch comments. The old
forms are errors that name the new one: `write List<int>, not []int`,
`write xs, not List(xs): every list has List's methods`.
