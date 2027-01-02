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
boot=$(GLOSS_BOOTSTRAP_TAG=bootstrap-20261129-cf071be399 scripts/fetch-bootstrap.sh)
host=$("$boot/bin/gloss" env GOHOSTOS)_$("$boot/bin/gloss" env GOHOSTARCH) # (that release's names)
"$boot/pkg/tool/$host/glosstool" v1 ./...
```

Most passes use the types of the code, so the code must type-check with
that release before a pass runs. Run them in this order, committing in
between, and read the diffs.

<!-- doccheck: off -->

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
  replace Go's import forms. String paths (`import "p" as { a, b }`),
  which came between, are errors now: section 12.

## 3. Declarations (`glosstool valvar`)

| Before | After |
|---|---|
| `x := v` | `val x = v`, or `var x = v` if `x` is assigned later |
| `for i, x := range xs` | `for i, x in xs` (`for x in xs` over the elements) |
| `if P := v; ...` | `if val P = v` |
| `const n = 4` in a function | `val n = 4` (a `val` of constants is a constant) |

`:=` is an error.

<!-- doccheck: on -->

## 4. Packages and builds (by hand)

- There are no Go modules: delete `gloss.mod` and `gloss.sum`. A program
  imports its own packages by their path from its root (`import parser;`),
  and other projects by owner and name through a `gloss.toml`
  (docs/packages.md);
  the `package` clause is optional (`main` when the package has
  `fn main`, otherwise the directory's name).
- Build constraints are `#build expr` (`#build darwin || linux`), not
  `//go:build`.
- Compiler directives are attributes on the declaration: `//go:noinline`
  is `@noinline`, `//go:nosplit` is `@nosplit`, `//go:linkname x pkg.y`
  is `@linkname("pkg.y")`, and so on. `//go:embed f` is `#embed("f")`.
  `//go:` lines are errors.
- The `gloss` command is no longer Go's, and Go's `GO*` variables are
  ignored. Its environment is `GLOSS_ROOT`, `GLOSS_OS`, `GLOSS_ARCH` and
  `GLOSS_CACHE` (section 7 has every name).
- Debug with lldb (or gdb on Linux), not Delve: the debug information
  no longer says its language is Go. `scripts/dlv` is gone; load <!-- doccheck: ignore -->
  `scripts/lldb/gloss.py` in lldb instead of `gloss.star` in Delve.

## 5. Go packages

`import std.runtime.p` (`import "golang/p"` before, an error now: section 12) still reaches Go's
library, translated to Gloss, and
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

## 7. Environment variables (by hand)

Every environment variable Gloss reads is named `GLOSS_<NAME>`, with an
underscore: the `gloss` command's, the compiler's, assembler's and
linker's, and those the runtime of every built program reads. Before,
some were Go's (`GOMAXPROCS`, `GODEBUG`) and some were Gloss's without
the underscore (`GLOSSROOT`, `GLOSSOS`).

**The old names are ignored.** Nothing reads them, there is no fallback
and no warning: a script that still sets `GLOSSOS=linux` builds for the
machine it runs on, and a service started with `GOMAXPROCS=4` uses every
processor. Rename them where they are set: shell profiles, scripts, CI
configuration, service units, container images and editor settings.

The `gloss` command (`gloss env` prints the first eight, by these names
only):

| Before | Now |
|---|---|
| `GLOSSROOT`, `GOROOT` | `GLOSS_ROOT` |
| `GLOSSOS`, `GOOS` | `GLOSS_OS` |
| `GLOSSARCH`, `GOARCH` | `GLOSS_ARCH` |
| `GLOSSHOSTOS`, `GOHOSTOS` | `GLOSS_HOST_OS` |
| `GLOSSHOSTARCH`, `GOHOSTARCH` | `GLOSS_HOST_ARCH` |
| `GLOSSCACHE`, `GOCACHE` | `GLOSS_CACHE` |
| `GLOSSTOOLDIR`, `GOTOOLDIR` | `GLOSS_TOOLDIR` |
| `GLOSSVERSION`, `GOVERSION` | `GLOSS_VERSION` |
| `GLOSSPACKAGES` | `GLOSS_PACKAGES` |
| `GLOSSBIN` | `GLOSS_BIN` |

Programs built by Gloss (the runtime):

| Before | Now |
|---|---|
| `GOMAXPROCS` | `GLOSS_MAXPROCS` |
| `GOGC` | `GLOSS_GC` |
| `GOMEMLIMIT` | `GLOSS_MEMLIMIT` |
| `GODEBUG` | `GLOSS_DEBUG` |
| `GOTRACEBACK` | `GLOSS_TRACEBACK` |
| `GOROOT` (what `runtime.Root` reports) | `GLOSS_ROOT` |

The settings inside `GLOSS_DEBUG` keep their names
(`GLOSS_DEBUG=gctrace=1`), and so do the values of the others
(`GLOSS_GC=off`, `GLOSS_TRACEBACK=all`, `GLOSS_MEMLIMIT=2GiB`).

The compiler, assembler and linker, run by themselves. `gloss build`
takes the first three away from them, as it did before, since the build
cache doesn't key by them: a program that it makes runs on every arm64 or
amd64 processor, and no variable makes it one for newer ones only.

| Before | Now |
|---|---|
| `GOEXPERIMENT` | `GLOSS_EXPERIMENT` |
| `GOAMD64`, `GOARM64` | `GLOSS_AMD64`, `GLOSS_ARM64` |
| `GO386`, `GOARM`, `GOMIPS`, `GOMIPS64`, `GOPPC64`, `GORISCV64`, `GOWASM` | none: Gloss does not build for these processors |
| `GOFIPS140` | none: Gloss has no such mode |
| `GO_EXTLINK_ENABLED` | `GLOSS_EXTLINK_ENABLED` |
| `GOCOMPILEDEBUG` | `GLOSS_COMPILEDEBUG` |
| `GOSSAFUNC`, `GOSSADIR` | `GLOSS_SSAFUNC`, `GLOSS_SSADIR` |
| `GOCLOBBERDEADHASH` | `GLOSS_CLOBBERDEADHASH` |
| `GLOSSFRONTPROF`, `GLOSSFRONTTIME` | `GLOSS_FRONT_PROF`, `GLOSS_FRONT_TIME` |

The toolchain's own tests:

| Before | Now |
|---|---|
| `GLOSSTREE` | `GLOSS_TREE` |
| `GLOSSSTRICT` | `GLOSS_STRICT` |
| `GLOSSSURVEY`, `GLOSSPROG`, `GLOSSBYEXAMPLE` | `GLOSS_SURVEY`, `GLOSS_PROG`, `GLOSS_BYEXAMPLE` |

`GOFLAGS`, `GOPATH`, `GOTOOLCHAIN` and `GORACE` have no successor: Gloss
never read them. The names that already had the underscore are
unchanged: `GLOSS_BOOTSTRAP` (and `_TAG`, `_REPO`), `GLOSS_HOT`,
`GLOSS_UPDATE`, `GLOSS_GOLDEN_UPDATE`, `GLOSS_TLS_NETWORK` and the
`GLOSS_GUI_...` family.

What is not an environment variable keeps its name: the assembler's
`GOOS_linux`, `GOARCH_arm64` and `GOAMD64_v3` macros, and `#build` terms.
The runtime's functions and constants of those names are renamed too:
see the next section.

A bootstrap release from before this change (up to
`bootstrap-20261221-51c4169ff0`) reads the old names and not the new,
and the scripts no longer set the old ones for it: build the tree with
`bootstrap-20261221-bb1a8be828` or a later release. If you run an
earlier release's `gloss` yourself, as the example at the top of this
page does, give it the names it knows.

## 8. Names are written as declared (by hand)

A function, a method or a field may be named with a capital letter or
without one (`pub fn Div`, a method `Get`, a field `Name`, a component
`fn Card`), and every name is written as it is declared, in its own
package and in the ones that import it: functions, methods, types,
constants, variables, and the fields of structs and of variants. Names
that differ in case are different names.

Before, another package had to write a function lowerCamel whatever its
declaration said; a method and a struct's field were found by either
case of the first letter (a field also by the lowerCamel form of its
name, `url` for `URL`); and inside a package a function, type, constant
or variable was found by the other case of its first letter too.
Nothing changes for code that writes each name as its declaration
does, as the standard library does.

What does change, each with an error that gives the name to write (the
last, which is a program that still builds, with a warning):

| Before | Now |
|---|---|
| `shapes.div()` for a `pub fn Div` (the only spelling allowed outside the package) | `shapes.Div()`: `write shapes.Div, not shapes.div`; likewise `import shapes.{Div}` and `<shapes.Card/>` |
| `shapes.urlPath()` or `shapes.URLPath()` for a `pub fn URLPath` | `shapes.URLPath()` only |
| `shapes.urlMax` for a `pub const URLMax`, found without a word | `write shapes.URLMax, not shapes.urlMax`; the same for a variable or a type of several words |
| `xs.Map(f)`, `opt.Unwrap(0)`: a method by the other case | `xs.map(f)`: `write map, not Map: a method is called by the name it is declared with` |
| inside a package, `Scale(p)` for `fn scale`, `limit` for `const Limit`, `point` for `struct Point` | `write scale, not Scale: a name is written as it is declared` |
| `p.Name`, `P(Name: v)`, `{Name: v}` or `<P Name="x"/>` for a field `name`; `s.url` or `s.Url` for a field `URL`, in the package or outside it | `write name, not Name: a field is written as it is declared` |
| `c.Count`, uncalled, for a method `Count` beside a field `count`: the field | the method `Count`, as written: the two are different names |
| inside a package, `Max(xs)` for its own `pub fn max` (a `pub` function named as a predeclared function or type), or `copy(a, b)` for its own `pub fn copy` where the predeclared `copy` doesn't take the arguments | `Max does not name this package's pub fn max, and max is the predeclared function here`: the package has no name for it. Rename the function, or move its body to a private function and call that from both (below) |
| `New(s)` for a package's own `pub fn new` | `new(s)`: `new`, `close` and `complex` are not predeclared, so the name is the function's. (`new(s)` compiled before, and was Go's `new`: a pointer) |
| `some(1)`, `ok(v)`, `err(e)`, `Inspect(x)`: the prelude's `Some`, `Ok`, `Err` and `inspect` by the other case | `write Some, not some: a name is written as it is declared` |
| `c.Int`, `c.Cstring`, `c.Malloc(n)` for `std.c`'s `int`, `cstring` and `malloc`; `unsafe.Sizeof(x)`, `unsafe.Slice(p, n)` | `write c.int, not c.Int`; `write unsafe.sizeof, not unsafe.Sizeof` |
| a pattern `Circle(radius: r)` for a variant `Circle(Radius: f64)`; a field name the variant doesn't have was not checked | `write Radius, not radius: a field is written as it is declared`, or `Circle has no field depth` |
| another package's variant field `Radius`, constructed and matched as `radius` | written `Radius`, as declared |
| a pattern `limit` beside `const Limit`: compared with the constant | binds a new name `limit`, as any other name does. No error says so: look for patterns that name a constant in the other case |
| a method `print` implementing an interface's `Print`, or the reverse | `missing method Print (it has print: a method is named as it is declared)`: name them alike. A private interface implemented by `pub` methods marks its methods `pub` (`pub fn replace(self, s: string) string;`) |
| `pub fn div` beside another `Div` (or a private `fn Div`), two methods `get` and `Get` with `get` pub, two fields `name` and `Name` with `name` pub, a `pub` field `size` beside a method `Size` | an error where the second is declared: they are exported under one name (the back end failed on these before) |
| `v.(I)`, or `match typeof(v) { I => ... }`, finding a method `get` for an interface's `Get` when the program runs (1.0.0-rc.1 did, though the compiler refused the assignment) | the assertion fails, as the assignment does: name them alike |
| a method `Error` implementing `error`, or another method declared with a capital letter implementing an interface of a package below the standard library; `error` assigned to an interface that declares `Error` | `missing method error (it has Error: a method is named as it is declared)`: declare it `pub fn error(self) string` |
| an interface written in a signature, `fn take(x: interface { pub fn Get(self) int; })`, accepting another package's type with `get` | the same error as for a named interface |
| `pub fn String`, `Error`, `Format`, `Unwrap`, `Is` or `As`: a method the standard library looks for when the program runs, declared with a capital letter, and found by `fmt`, `${x}`, `inspect`, a panic's message and `errors.is`/`errors.as` | **a warning, and other output**: `warning: String is not the method fmt and ${} call: that is string (a method is found by the name it is declared with)`. The program builds, the method is not found and nothing calls it. Declare it `pub fn string`, `error`, `format`, `unwrap`, `is`, `as` |

The last row has a warning where the others have an error, because
the compiler has nothing to refuse: a type that is printed, or passed
as an `error` it already is by another method, is never assigned to
the interface whose method it means to have. The program builds, and
prints the value's fields (`{1}`) where it printed what `String`
returned, a panic with the value prints `(main.T) 0x...`, and
`errors.is` and `errors.as` stop at the error whose `Unwrap`, `Is` or
`As` they called before. The warning is at the method's declaration,
for `String`, `Error`, `DebugString`, `Format`, `Unwrap`, `Is` and `As`
with the signatures the standard library looks for, in a type that
doesn't also have the method by its own name; build with it gone. No
warning tells of a method another library finds with `v.(I)` rather
than by a parameter's type, for which the same holds. To find them all:

```sh
rg 'fn (String|Error|Format|DebugString|Unwrap|Is|As)\('
```

A `pub` function named as a predeclared one is a warning now where it is
declared (`max is the predeclared function inside this package, which
cannot call its own pub fn max`), and the program builds. It is given
for the packages of the project that is built, the members of its
workspace included, and not for those it depends on. Other packages
call it as before, `stats.max(xs)`. If its own package, its tests
included, called it `Max`, give the body a private name:

```gloss
pub fn max(xs: List<int>) int { return largest(xs); }

// largest is what the package calls.
fn largest(xs: List<int>) int { return xs.reduce((a, b) => max(a, b), xs[0]); }
```

A type of a package that a file doesn't import (the result of another
package's function) follows the same rules now: its private fields are
private there, and its methods and fields are written as declared.
Before, such a type's private fields with a capital letter could be
read, and a method declared with one (`Get`) had to be written `get`.

There is no rewriting tool: each error names its fix at its position,
and the language server offers it as a quick fix.
`glosstool rename` (lines `dir name newName`) renames a declaration and
its uses, if you would rather make the declaration lowerCamel than
change its callers:

```sh
echo "shapes Div div" | gloss tool glosstool rename -w -
```

A running program tells `fn Get` from `pub fn get` by the names they
are linked under, and those names show in stack traces and debuggers: a
method declared with a capital letter is its name followed by `~`
(`main.T.Get~`), and a `pub` method declared without one is, as
before, its name with a capital letter (`main.T.Get`). Calls and
dispatch cost what they did.

Not changed: a `pub const` or `pub var` starts with a capital letter;
`gloss test` finds `pub fn testName`, `pub fn TestName` and
`fn TestName` (and examples as `pub fn exampleName` or
`pub fn ExampleName`). The toolchain's packages that
keep Go's names (the code translated from Go, and the runtime's) find
their names by either case, as before.

## 9. The runtime's names (by hand)

What package `runtime` shows under a name of Go's has a name of its own.
The old names are gone: a use of one is an "undefined" error, and the
fix is the rename.

| Before | Now |
|---|---|
| `runtime.GOMAXPROCS(n)` | `runtime.MaxProcs(n)` |
| `runtime.SetDefaultGOMAXPROCS()` | `runtime.SetDefaultMaxProcs()` |
| `runtime.GOOS` | `runtime.OS` |
| `runtime.GOARCH` | `runtime.Arch` |
| `runtime.GOROOT()` | `runtime.Root()` |
| `runtime.Gosched()` | `runtime.Yield()` |
| `runtime.Goexit()` | `runtime.ExitTask()` |
| `sys.Goarch` (`gloss/sys`) | `sys.Arch` |

Nothing else about them changes. The runtime's messages name them the
new way (`no tasks (main called runtime.ExitTask) - deadlock!`). What a
tool reads keeps its text: a trace's stop reason `runtime.Gosched`, the
stop-the-world reason `GOMAXPROCS`, the wait reason
`GOMAXPROCS updater (idle)` in a task dump, and the metric
`/sched/gomaxprocs:threads`.

Programs seldom need these: `os.system()` and `os.arch()` report the
target, and `GLOSS_MAXPROCS` sets the number of processors from outside.

## 10. The prelude is `std.prelude` (`glosstool imports -rename`)

The prelude, the package every file imports without saying so, is
`gloss/prelude`, and `std.prelude` where an import names it. It was
`gloss/core` and `std.core`. Few programs name it: its names (`Option`,
`List`, the methods of strings) need no import. One that does, to
qualify a name a declaration of its own hides, gets an error with the
line to write:

```
main.gl:3:12: std.core is now std.prelude: write import std.prelude as core; (glosstool imports -rename std.core=std.prelude rewrites a file's imports)
```

```sh
gloss tool glosstool imports -w -rename std.core=std.prelude .
```

1.0.0-rc.2 read the old name with a warning; it is gone since. What
changes:

- `import std.core;` bound `core`, and the rewrite keeps that name with
  an `as`; a `.{names}` or `.*` import is rewritten as it is.
- A string import, `import "gloss/core";`, is an error as every string
  import is (section 12). `glosstool imports -w` writes
  `import std.prelude;`, which binds `prelude` where the string bound
  `core`: change the uses, or add `as core`.
- The prelude's own functions and types are `gloss/prelude.Name` in a
  stack trace, a profile and the debug information, and
  `reflect.Type.pkgPath()` of its types is `gloss/prelude`. `Option` and
  `Result` are `internal/core.Option` and `internal/core.Result` there,
  as before.

## 11. The `gloss` command checks what it is given (by hand)

After 1.0.0-rc.1 the command stopped accepting what it had ignored.
Scripts and `gloss.toml` files that relied on that need a look:

- **Flags.** A flag a command doesn't have is an error (`gloss build
  -zzz` built; now it prints the usage). `gloss help <command>` lists
  each command's flags. Go's test flags that mean nothing here
  (`-json`, `-cover`, `-coverprofile`, `-covermode`, `-coverpkg`,
  `-vet`, `-exec`, `-cpu`, `-parallel`, `-shuffle`) are still taken and
  ignored.
- **Exit status.** A command line that is wrong (an unknown command,
  flag or help topic, a flag without its value) exits with 2; a command
  that fails at what it was asked exits with 1, as before. An unknown
  command used to exit with 1.
- **`gloss env -json`** prints one JSON object. It printed
  `"NAME": "value"` lines, which no JSON reader took.
- **`gloss clean`** takes `-trim` and `-size` and no other argument (it
  ignored them), and refuses to remove a `GLOSS_CACHE` directory that
  holds anything but a build cache. The build cache now trims itself
  (README.md, section 3; `GLOSS_CACHE_TRIM=off` turns that off).
- **`gloss install`** makes `$GLOSS_BIN` if it isn't there; it wrote
  the program to a file of that name. `gloss build -o dir/` and
  `-o dir/name` make `dir`.
- **`gloss run`** and **`gloss watch`** with no package, in a project
  with `bin/main.gl` and other programs below `bin/`, mean `bin/`; they
  said to name one.
- **`git =` in `gloss.toml`** is `https://`, `ssh://` or
  `user@host:path`; in your own project also `http://`, `git://`,
  `file://` or a directory by its whole path. A directory that isn't a
  whole path (`git = "../ui"`) was taken from wherever `gloss` ran: use
  `path = "../ui"`, or the whole path. A package from git can no longer
  name `http://`, `git://`, `file://` or a directory at all.
- **`tag =` and `branch =`** have letters, digits and `. - _ / + @`
  only, and **`rev =`** is hexadecimal (4 to 64 digits): `rev = "HEAD~2"`
  and `rev = "main"` are errors. Use `branch`, or the commit's name.
- **Packages from git** are refused if a commit has a symbolic link
  that leads up (`..`) or to a whole path, two names that differ only
  by case, or a file named `..` or `.git` (docs/packages.md, Trust).

## 12. String imports are gone (`glosstool imports`)

An import is a dotted path, `import std.fmt;` (docs/reference.md,
Packages and imports). The forms that wrote the path as a string are
not part of Gloss 1, and each is a compile error that names the import
to write:

```
main.gl:1:8: string imports are no longer part of Gloss: write import std.fmt; (glosstool imports rewrites a file's imports)
```

| Before | After |
|---|---|
| `import "fmt";` | `import std.fmt;` |
| `import "text" as t;` | `import std.text as t;` |
| `import "math" as { sqrt, Pi };` | `import std.math.{sqrt, Pi};` |
| `import "slices" as *;` | `import std.slices.*;` |
| `import "os" as _;` | `import std.os as _;` |
| `import ( "fmt"; "os" )`, a group | an import a line |
| `import "gloss/ui/html";`, `"gloss/sys/x"` | `import std.ui.html;`, `import std.sys.x;` |
| `import "golang/strconv";`, `import "runtime/strconv";` | `import std.runtime.strconv;` |
| `import "unsafe";` | `import std.unsafe;` |
| `import "acme/ui/forms";`, of a dependency in `gloss.toml` | `import acme.ui.forms;` |
| `import "acme/app/forms";`, in the project `acme/app` itself | `import app.forms;` |
| `import "./shapes";`, `import "../shapes";`, by the path from the file | `import shapes;`, by the path from the project's root (or `import app.shapes;` for `lib/shapes`) |

```sh
gloss tool glosstool imports -w .
```

rewrites the imports of every `.gl` file below the directory, and of
the ```` ```gloss ```` blocks of its `.md` files, and orders them in
three groups: the standard library's, dependencies', the project's own.
In an editor, the error's quick fix does the same for one file.

Which release you come from:

- **1.0.0-rc.2** compiled string imports and `import std.core;`, and
  warned of those it had another line to write for. It was silent for a
  path that has no dotted form (the list below) and for every string
  import of a file with a `// Code generated` header, and these are
  errors now too. So a build without warnings there doesn't say that
  nothing is left: run the tool, which names each file it can't
  rewrite. Have a generator write dotted imports.
- **1.0.0-rc.1** and **0.x** compiled them silently. Run the tool, and
  section 10's for `std.core`.

What the tool leaves to you, saying which file and import:

- A path with no dotted form keeps its file as it was. The compiler's
  error and the tool say why, and what to do:

  | The path | What to do |
  |---|---|
  | goes through a directory whose name is no identifier (`"./my-dir/x"`) | rename the directory |
  | starts, from the project's root, with a directory whose name is a keyword (`"./match"`, `"./type"`) | rename the directory, or move it into `lib/`: `import app.match as m;` |
  | goes anywhere through a directory named `struct`, `interface`, `fn`, `pub` or `mut` | rename the directory |
  | starts, from the project's root, with a directory named `std`, as the project itself or as the owner of a dependency, which a dotted path means instead | rename the directory, or move it into `lib/` |
  | is outside the project's root | make it a dependency in `gloss.toml` (docs/packages.md) |
  | is an `"owner/name"` that `gloss.toml` doesn't list | list it in `[dependencies]` |
  | is `"strings"` or `"strconv"` | `import std.text;`, whose functions differ |
  | is another `internal` package of the Gloss tree's, or `"C"` | no program imports these |

- A file whose import lines hold a `/* */` comment, or a comment that
  is above no import, is kept too: write its imports by hand. So is one
  whose import lines hold other code or don't parse (Go's
  `import f "fmt"`).
- A foreign import among the imports is moved after them.
- A plain string import bound the name its package declares, a dotted
  one the path's last segment. Where they differ the tool adds an `as`
  with the declared name.

A foreign import is no import of a package and keeps its string:
`foreign import libc "system:c";`. So do the paths of `#embed("file")`,
`gloss.toml`, and the package paths the `gloss` command takes and
prints (`gloss test gloss/std/fmt`, `acme/ui` in `[dependencies]`).

## 13. Checks 1.0.0-rc.2 did not make (by hand)

A program that did one of these compiled, and did something other than
it says; each is an error now, or does what docs/reference.md says.

- **Patterns** are the same in `match`, `if val` and `for val`
  (docs/reference.md, Patterns). `if val Some(int) = v`, where `v` holds
  a union, named the union `int`; a type is tested by a whole arm of a
  `match`, and this is an error. `if val Limit = n` and `for val Limit =
  n` declared a new `Limit`; they test for the constant. `for val [x,
  ...rest] = xs` took the list apart once and ran for ever; it tests the
  list before each turn. `if val Some(nil) = v` was accepted where no
  value there is `nil`, and is an error. New: `Some(1)` and
  `Some(Color.Red)` in a `match` test a union's value, as they did in `if
  val`, and `Some(v)` names it.
- **More of the same patterns.** `|`, a literal alone (`if val 0 | 1 =
  n`) and a variant without its payload after its enum's name (`if val
  Tree.Node = t`) are patterns of an `if val` and a `for val` as they are
  a `match`'s: `if val Some(1 | 2) = o` tested for the number `1 | 2`,
  which is 3. `Tree<int>.Leaf`, a constant of an enum's type, and
  `Some(x)` of an interface value that may be `nil` are a `match`'s as
  they were an `if val`'s. What is written before a variant's name must
  be the enum: `Other.Leaf` was taken for the `Leaf` of whatever enum was
  matched. An `if val` whose pattern is any other expression (`Some(a +
  1)`) is an error: name the part and compare it.
- **A type parameter in an interface's body**, `interface L<T> { T }`, is an
  error, as `<T U>` is: it is no constraint. `L<int>` allowed any type.
- **`...v` in a struct value** needs a struct `v`, or a pointer to one:
  `User(...3)` and `User(...o)` of an `Option` were a `User` of zeros. A
  field whose type is not the one wanted is an error in `{...v}` as it was
  in `User(...v)`, and also where `v` is a pointer.
- **A constant in a pattern has the value's type**, or none of its own
  (docs/reference.md, Patterns), as `==` asks. A `match` compared one of
  another number type by its value: `Y` of a `const Y: i32`, or `u8.Max`,
  was an arm of a `match` on an `int`. Leave the type out (`const Y = 3`),
  or match with a condition, `x if x == int(Y)`. `if val Y = n` was an
  error already.
- **A `val` of a constant whose address is taken**, by `&x` or a
  `&self` method, is a variable (docs/reference.md, Variables). It was
  a constant, `&x` pointed to a copy, and what was stored there was
  lost. It has the constant's default type, so a `val x = 1` with an
  `&x` is an `int`, no longer a `u8` where one is wanted, nor an array's
  length: write `val x: u8 = 1`, or give the pointer a variable of its
  own.
- **A constant has no address** (docs/reference.md, Constants). `&K`,
  where `K` is declared with `const`, in this package or another,
  pointed to a copy, and `K.grow()` changed one where `grow` takes
  `&self` and returns something: what was stored there was lost. Both
  are errors, as they were for a computed constant (`const Primes = [2,
  3]`). Give the pointer a variable: `var v = K;` and `&v`. An array
  that is a computed constant can't be sliced any more either, since
  what is stored in the slice changed the constant.
- **Type arguments satisfy the constraints** (docs/reference.md,
  Constraints). They were checked for a generic function and not for a
  generic type: with `struct Set<T comparable>`, `Set<List<int>>` was
  accepted wherever it was written. So was a type parameter whose own
  constraint doesn't imply the one it is given to, for functions too:
  `fn add<T>(s: Set<T>, x: T)` needs `<T comparable>`. Write the
  constraint on the parameter that is passed on, or leave out one the
  type doesn't need. An argument for a parameter that may be one type
  only, `<T int>`, was not checked at all.
- **`==`, `!=` and a map's keys** need a type with `==` where they are
  written (docs/reference.md, Constraints). `a == b` of two `?T`, or of
  any other type made of a `T` that may be any type, compiled until the
  function was used for a type without `==`, and a `Map<T, V>` was not
  checked: write `<T comparable>`, or `a.isNone()` for `a == None`.
  `None == a` is refused where `a == None` is.

## 14. A field's name in JSON is the name it is declared with (by hand)

**This changes what programs write and read.** The codecs of the
standard library (`json`, `toml`, `csv`, `sql`, `config`, `codec`, and
the queries, forms and path parameters of `url` and `http`) wrote a
field that is declared with a capital letter with a small one. They use
the declared name now, for encoding, for decoding (which has always
found a field by exactly its name) and in errors:

| Field | Before | After |
|---|---|---|
| `pub Title: string` | `"title"` | `"Title"` |
| `pub URLPath: string` | `"urlPath"` | `"URLPath"` |
| `pub iOSVersion: string`, `pub uRL2: string` (a small letter, and then two capitals or more) | `"iosVersion"`, `"urL2"` | `"iOSVersion"`, `"uRL2"` |
| `pub iD: int`, `pub xY: int` (a small letter and a capital, and no more) | `"id"`, `"xy"` | `"iD"`, `"xY"` |
| `pub url: string`, `pub displayName: string` | `"url"`, `"displayName"` | the same |
| `` pub Title: string `json:"title"` `` | `"title"` | the same |

The fields of an enum variant's payload follow the same rule:
`Circle(Radius: f64)` is `{"type": "circle", "Radius": 1}`. A variant's
own name does not change: `Circle` is `"circle"`.

Nothing in the compiler tells of it. To keep a format as it is, for the
files and the programs that have it already, name the field:

```gloss-part
pub Title: string `json:"title"`,   // in JSON
pub Pages: int `codec:"pages"`,     // in every format
```

or declare it with a small letter. To find the fields of structs, those
of one line among them, and then those of variants (the second finds
constructions with such a field as well):

```sh
rg '\bpub ([A-Z]\w*|[a-z][A-Z]([A-Z]\w*)?): '
rg '\b[A-Z]\w*\(([^)]*, )?([A-Z]\w*|[a-z][A-Z]([A-Z]\w*)?): '
```

Two kinds of field were not what the documentation said, and are now. A
field that is not `pub` but starts with a capital, `Secret: string`, was
written, as `"secret"`, and read: it is left out, as every private field
is. A `pub` field whose name does not start with a letter of ASCII,
`pub _id` or `pub été`, was left out: it is written, and must be there
to be read unless it is a `?T` or has a default. To keep
what a program wrote, make the first `` pub Secret: string
`codec:"secret"` ``, and give the second the tag `` `codec:"-"` ``.

A column of a query (`sql`) finds the field of its name, or of its name
in camelCase (`user_id` is `userId`), so a column `title` needs `pub
title`, or `` pub Title: string `sql:"title"` ``. The flags of `cli` and
the flags and environment variables of `config` have no capitals to
keep, and stay as they were: `pub URL` is `--url` and `URL`, `pub
iOSVersion` is `--ios-version` and `IOS_VERSION`, and `pub iD` is `--id`
and `ID`. Only the key of `config`'s file is `URL` where it was `url`.

A field of `cli` with a `codec` tag could not be set (`` pub Name:
string `codec:"nm"` `` took `--name` and then missed `--nm`). Its flag is
the field's own, `--name`; to give the flag another name write
`` `cli:"name=nm"` ``.

## 15. What 1.0.0-rc.4 refuses, or does otherwise than 1.0.0-rc.3 (by hand)

The compiler was held against the reference, rule by rule. Nearly all that
follows is a program that rc.3 accepted, and that then did something
other than it says, followed a pointer to nothing, or stopped the compiler.
No tool rewrites these: the message of each error says what to write.

Compile first, and mend what is refused. What needs an edit most often:

- `fn f(a, b: int)` is `fn f(a: int, b: int)`
  ([The source text](#the-source-text));
- a variable, a field or a `T()` of a type without a zero value, among
  them `sync.Guarded`, `regex.Regex` and the other types that only the
  library makes, needs [a value](#values-that-nothing-gave);
- a generic container that makes a `T` from nothing does not take a `*T`:
  let it hold and return a `?T`;
- an arm of a `match` that ends in a function of your own that never
  returns, `Err(e) => die(e)`, needs a
  [value or a type](#where-a-function-ends-and-what-a-test-shows).

Then these changes are left, which no message tells of. The program
compiles as before and may give other results:

- operands and arguments run [from left to right](#operands-and-calls);
- `pair() |> fmt.println` writes one value, and `xs.push(pair())` of a
  `List<any>` pushes two;
- a field that a struct value leaves out has
  [its default](#values-that-nothing-gave), however the value is written:
  with `retries: int = 3`, `{url: u}` had 0 retries, and has 3;
- the variables of a package are set in
  [an order](#declarations) that knows more of what each needs;
- a [union](#the-standard-library-and-what-a-program-does-as-it-runs) in
  JSON, and in the other formats, is the value that it holds: the 1 of an
  `int | string` was `"1"`, and is `1`;
- and smaller ones, each of which was a fault: what is
  [after an operand that panics](#operands-and-calls), a
  [constant](#types-constants-and-conversions) that a conversion cut off,
  `&xs[1:]`, a [`Box<int>` in an arm](#patterns-and-match) for a
  `Box<string>`, and the braces at the ends of a
  [template](#the-standard-library-and-what-a-program-does-as-it-runs).

And some programs compile, and
[panic or return an error](#the-standard-library-and-what-a-program-does-as-it-runs)
where they went on: `xs[:n]` with `n` beyond `len(xs)`, a function that
recovers and has no result to give, and `json.decode` and its like of a type
with a field that nothing can give.

### The source text

- **Numbers** (docs/reference.md, Integer literals). A whole number
  starts with no `0`: `0644` was octal, 420, and is an error, written
  `0o644`, and `07` is written `7`. A `_` is between two digits, once:
  `1__000`, `1_` and `0x_ff` were accepted. `0b12`, `08`, `0x1.8` and
  `2i`, which failed inside the compiler, are errors that say what is
  wrong.
- **A character literal holds one character.** `'ab'` was `'a'`. A `\`
  before a line break in a string was kept as a `\`, and is an error as
  any other escape that is not one: write `\\`. In an element's
  attribute, a string with such an escape, or a line break, was the empty
  string. New: `\'` in a string and `\"` in a character.
- **A name has letters, digits and `_`** (docs/reference.md, Names). Curved
  quotes, symbols and no-break spaces were taken for letters; a no-break
  space between two tokens is a space to write. New: a byte order mark
  at the start of a file is ignored.
- **A function that nothing can call by its name.** `fn range(n: int)`
  could be declared, and `range(1)` not written. Where such a function
  (docs/reference.md, Keywords) isn't `pub`, or is a program's, it is an
  error: give it another name.
- **`mut` is an error** wherever it was read and ignored, and `mut fn
  f(self)`, the older form of `fn f(&self)`, is too: write `&self`.
  `cast(T) x`, which converted, is written `T(x)`; `auto_cast x` failed
  inside the compiler, and is an error.
- **`#build` starts its line.** Blanks may come before it: such a line was
  skipped by `gloss build`, with the imports after it, so the file was
  in every build. After a comment on its line it is an error, and so are
  a `#build` with nothing after it and a second one, which replaced the
  first, and a no-break space in one.
- **Words that meant nothing** are errors: `extern` before anything but a
  `struct`, `foreign` before a declaration, and `pub` or another such word
  before an `import`. Take them out. So is a field named by a literal,
  `nil int`, the last of the older fields without a colon.
- **Words written twice**, `pub pub fn` and `@open @open`, and **names of
  arguments** where they mean nothing, `int(x: 1)` and `len(s: "a")`,
  are errors.
- **`fn f(a, b: int)`** is written `fn f(a: int, b: int)`, in every list of
  names with types, and **`val ( a = 1; b: int = 2 );` in a function** as `val a = 1;
  val b: int = 2;`. Both are errors that show what to write. Groups at
  package level stay.
- **`self` outside of an `impl` block**, `fn f(self) {}`, was a function
  without parameters. **Names in a tuple type**, `(x: int, y: int)`, were
  forgotten: write `(int, int)`, or a struct. Both are errors.
- **A group of declarations at the end of a body**, `if a { 1 } else { 2 }
  var (_ = f();)`, was left out, and the value before it returned. The
  group is the last statement: such a body has no value.

### Declarations

- **Names that clash.** Two lists that name two things, `import
  std.math.{max}; import std.slices.{max};`, took the first. A name that
  two `.*` imports export was the language's or the prelude's of that name,
  if there is one. `import std.ui.gui.*` brought `Blue` as `blue` too, which
  `gui.blue` never was: write `Blue`. The prelude's private types (`IntType`,
  `Text`) could be named. Two type parameters, two types of one block, a
  result and a parameter, `self` and a parameter, a parameter and a type
  parameter, and a field and a method that are both `pub`, or both not, can
  no longer have one name: one of them was lost without a word.
- **A name stands for one value.** `for i, i in xs` named the value only,
  and the second field of `Move(x: int, x: int)`, a variant, could not be
  given or matched by its name. Both are errors: give each its own name, or
  `_`.
- **No variable is named `init`.** `var init = 1`, or a constant that is
  worked out as the program starts, failed inside the compiler, and is an
  error that says so.
- **`fn main` has no parameters and no result.** `fn main(a: int) int`
  was compiled, and `a` was whatever was there.
- **Declarations of `_`** are checked: `fn _() { ... }` and `struct _ { ... }`
  could say anything. So is the text of `@deprecated`, which is a string and
  no template.
- **A variant has no value of its own.** `Red = 1`, and whatever else stood
  there, was read and ignored: take it out.
- **A set of functions is no member of a type** (docs/reference.md, Overload
  sets). `fn show = { a, b }` in the braces of a struct, an enum, an
  interface or an `impl` was ignored: move it to package level. `impl T: I
  { ... }`, which was read as `impl T`, is `impl I for T { ... }`.
- **An extension method, or a static function, of a name that the type has**
  for a method is an error wherever it stands. Below the type's own it was
  refused, and above it never called.
- **Default values** belong to the parameters of a declared function. One
  of an arrow function, `(a: int = 3) => a`, was ignored and is an
  error. One in an interface's method is checked, and a call
  through the interface may leave the argument out, which it could not. An
  implementation with other defaults keeps them for calls on its own type.
- **Declarations with too many values,** `const A = 1, 2;`, or with too few
  for several names, are errors.
- **Type arguments and unions.** `int<3>`, `Box<int, 3>` for a `Box` of one
  parameter, `any<int>`, `nil | nil` and `~int | nil` are errors; the part
  that means nothing was dropped.
- **Constraints are compared by the types they list.** A function whose `N`
  may be an `int` or an `f64` could call one that wants a string or a
  bool. `nil` was a value of a type parameter that may be an `int` (0).
  `interface I { Point; }` allowed every type as a constraint. A constraint
  that lists its own parameter, `<T int | T>`, stopped the compiler.
- **`impl Vec<3>`** of a `Vec<N const int>` of the package gave its methods
  to every `Vec`.
- **`@linkname`** is for a file with `import std.unsafe;`, and names the
  symbol of a function or variable of the package. On a method it did
  nothing.
- **The order of a package's variables** knows of default values, of
  methods of generic types, of those a type has from an interface, and of the
  methods of a value that becomes an interface's, that is printed or that
  stands in a template. A variable that was needed so was read as 0, or as a
  pointer to nothing. One that needs itself through a name is an error, and
  so is one without a zero value that a method may read before it is set:
  make it a `?*T`, and set it in `fn init()`. A cycle was not reported if the
  package had a warning.

### Values that nothing gave

- **No value where there is no zero value** (docs/reference.md, Zero
  values). `var p: *T;`, `var r: Result<int, string>;` and `var s: S;` of
  an `S` that holds such a field were accepted at package level, and
  `{n: 1}`, `T(...v)`, a variant and an element could leave the field out:
  `*p` then stopped the program, and a `Result` was an `Ok` that no one
  made. Give a value, a default in the struct (`next: *T = &first`), or
  make the field an `Option`. The same is so of a `Result` and a union in
  `make(List<T>, n)` (`make(List<T>, 0, n)`, and `push`), in `m[k]`
  (`m.get(k)`), in a named result (`(r: Result<int, string>)`: `return` the
  value) and in an enum's first variant (put one without it first), and of
  these forms for all of them: `clear(xs)` of a list (`xs = []`), an array
  literal with fewer elements than the array, and a type nested deeper
  than ten structs.
- **`T()`** of a union without `nil`, and of a pointer, is an error: they
  have no zero value (docs/reference.md, Zero values). It gave the first
  member's, and a pointer to nothing.
- **A tuple that holds a pointer** has no zero value, as a struct that does has
  none: `make(List<(int, *int)>, 2)`, `m[key]` of such a map and `S()` of a
  struct with such a field gave a pointer to nothing.
- **`val v, ok = x.(*T)`** gives `v` nothing if `ok` is `false`, and `v` is
  read only where `ok` is known to be `true`. After `if !ok { fail(); }`
  the compiler does not know that `fail` never returns, `t.fatal` of a
  test among them: add a `return;`. A function that gives back both, `return
  v, ok;`, returns an `Option`: `if ok { Some(v) } else { None }`.
- **A generic function or type that makes a `T` from nothing**, by `T()`,
  `var x: T;`, `make(List<T>, n)` or `m[k]`, takes no type without a zero
  value: `first<*int>` is an error if `first` returns `T()` for an empty
  list. Return a `?T`. `val v, ok = m[k]` with `v` read where `ok` is true
  makes nothing.
- **Types of the standard library that only it can make** are
  [opaque](reference.md#opaque-types) now. `var g: sync.Guarded<int>;`
  crashed where `g` was used, and `var re: regex.Regex;`, `fs.File()` (which
  was the standard input) and the like did, or waited for ever, or
  encrypted with an empty key. Call the function that makes one,
  `sync.guard(0)`, and where it comes later hold a `?regex.Regex`. In place
  of `var re: regex.Regex; match regex.compile(s) { Ok(r) => re = r, ... }`
  write `val re = match regex.compile(s) { Ok(r) => r, ... };`. They are:
  `sync`'s `Guarded`, `Atomic`, `AtomicInt`, `Lazy`, `Limit`, `Scope`, `Task`
  and `Case`; `io`'s `BufferedReader`, `BufferedWriter` and `PipeWriter`;
  `net`'s `Conn`, `Listener` and `UdpSocket`; `http`'s `Request`, `Socket`,
  `Takeover` and `TestServer`; `fs.File`, `process.Child`, `regex.Regex`,
  `sql.Db`, `sql.Tx`, `log.Memory`, `compress.Writer`, `time.Zone`,
  `time.ZonedDateTime`, `testing.F`, `testing.B` and the prelude's `Stream`;
  and the keys, ciphers, hashes and connections of `crypto`. In `std.ui`:
  `Signal`, `Memo`, `Key`, `Runtime` and `Owner`, `gui.Toaster`, and the
  `App`s, elements and nodes. What holds one has no zero value either, such
  as `x509.Certificate`, `x509.PublicKey` and `x509.PrivateKey`. A
  `sync.Channel<T>` has none: `sync.Channel<T>()` makes one. The `pub`
  fields of such a type are read, and set in a copy of it, as before. A test
  that made an `http.Request` of its own to call a handler with starts an
  `http.testServer(handler)` and asks that.
- **`json.decode` and the other decoders** (`toml`, `csv`, `config`, `cli`)
  give an error for a type with a field that no document gives, since it is
  private or has the tag `"-"`, and that has no zero value: `at: *T`. It
  was a pointer to nothing. Make it a `?*T`, or decode into a struct without
  it. A union is an error too: an object with `V1` and `V2` was taken for
  one. `regex.captures` panics for such a field.
- **A `Result` is assigned before it is read** also after a `for val`, a
  `break` out of an operand, below a label or with a value, a label before
  a `match`, in an arrow function outside of all functions, and as the
  65th such variable of a function. It read as `Ok(0)`.
- **A field left out of a struct value has its default value**, however the
  value is written. `{f: 1}`, `T(...v)` and a struct declared in a function
  gave it the zero value of its type. (`json.decode` still says of such a
  field that it is missing, unless it is a `?T`.) A field without a zero value, `at:
  *int`, has to be given in `{...}` too, as in `T(...)`.

### Types, constants and conversions

- **`int | string` is one type in all packages.** A union without a name of
  its own was another type in each package that wrote it: a value of the one
  did not go where the other was wanted, or, held in an `any`, was not equal
  to it and was in no arm for it. `v is T` of a union that another package
  declares, and a pattern with the names of the fields of a `pub` enum that
  holds itself, failed inside the compiler. All of these work now.
- **Constants.** `-9223372036854775808 / -1` was the negative number again,
  `string(4294967361)` was `"A"`, and `-(-u16(255.0))` was 255. The first is
  9223372036854775808, which no `int` holds, the second `"\uFFFD"` and the
  third an error. A result beyond 2^(2^31) was no error. `1.5 * (1 << n)`
  is an error of the checker: write `1.5 * f64(int(1) << n)`.
- **A constant with a fraction or an exponent** where an integer is expected
  fits it, as any other constant does. `val b: u8 = 1e3` was 232.
- **A constant converted to `f32` or `f64` fits it**, as one converted to an
  integer type does: `f32(1e100)` failed inside the compiler.
- **Constants fit** where `matches(b, 300)` compares them with a `u8`, and
  `max(1 << n, 2.5)` is an `f64`, which a shift is not: it was 2.
- **A constant of a type parameter** fits each type it may be. `300` was taken
  for `T ~u16 | ~u8`, and `T(7) / T(2)` was worked out once for all types.
- **The elements of a list agree.** `[n, r]` of an `int` and an `f64` made a
  `List<int>`, with 2.7 as 2, and a string and an `int` 65 gave `"A"`. Convert
  one, `[f64(n), r]`, or say what the list is of, `List<any>`.
- **Private fields and opaque types** are closed to a tuple and to `{...}` as
  they are to `T(...)`: `val t: time.Instant = (1, 2)` is an error.
- **`T(...v)`** of a field whose type is a union, or a `?*T`, that `v` has as
  a member's type or a `*T`, failed inside the compiler. It is an error,
  as for any field of another type: set the field after the spread.
- **`transmute(T) x`** needs what docs/reference.md (Conversions) says: two
  types of one size, neither of which holds a pointer. `transmute(string)
  n` made a string of memory that is none. Where the size of a type is
  the compiler's to choose, an enum's or a union's, it is refused too.
- **`&` of an expression that is no variable** (`&xs[1:]`, `&(clone xs)`,
  `&a.(int)`) points to a new variable that holds its value, as `&f()` did.
  It pointed to memory that held something else.
- **`&m[k]`** and `&(m[k])` are errors, as `&m[k].x` was. For a missing
  key they pointed to a zero that all maps share. A `&self` method on
  `m[k]` or on a part of it is one also if it returns something: it changed
  a copy. Copy the value to a `var`, change that, and store it.

### Operands and calls

- **Operands are read from left to right** (docs/reference.md, Operators,
  Order). A program that counted on another order gives other results now.
  In `n + f()`, `f(n, g())`, `(n, g())` and `n += f()` a call that changes
  `n` came first, and so did a block, `n + { n = 5; 0 }`; in `a().m({ ...
  })` and `xs[a()] = { ... }` the block ran before `a`; and arguments given
  by name were evaluated in the order of the parameters. The `x` of `x |>
  f(a, _)` and of `x |> v?.m(a)` came after `a` and after the test of `v`,
  or, if there is no `v`, not at all. An operand before a block was
  evaluated after it, or twice: in `(f() + 1) + (if c { 10 } else { 20 })`
  `f` was called two times, and in `two(f(), match g() { ... })` `g` was
  called before `f`.
- **An operand that panics stops what is after it**, which shows where the
  panic is recovered. `a / b + f()` with a `b` of 0 called `f` first, `p.x,
  p.y = 1, a / b` had set `p.x`, and `x, m[k] = 1, xs[i]` left the map with
  the key `k` and a zero value for it.
- **`return`, `?` and `yield` stand in a function.** In the value of a
  package's variable, or in a default value, they are errors: `?` of a `None`
  gave a zero value there, or a pointer to nothing, and the others stopped the
  compiler. Write `var port = parse(s).unwrap(80);`, or `expect("...")`.
- **`a, b++`** took 1 from `a` and left `b` as it was, and is an error:
  write a statement for each. A label needs a statement after it.
- **Assignments are counted and compared.** `v, ok = m[k]` into variables of
  other types and `var a, b: *int;` are errors.
- **`...xs`** stands in a call, a list, a struct value or a `yield`. Elsewhere
  it failed inside the compiler, or was taken as `xs`; a conversion,
  `List<int>(...xs)`, is no such call, and takes one value. In an element, `<Div {x}>` and `<Div
  {...props}>` were ignored, whatever `x` was: write each attribute with
  its name; for a list of children write `{xs}`, not `{...xs}`.
- **`xs[1::3]`** was `xs[1:3]`. A slice with a second colon says where it
  ends, `xs[1:2:3]`.
- **A pipeline into a function is the call it stands for.** `300 |> small`
  gave a `u8` parameter 44, `3 |> f(_, _)` gave 3 to both, `n |> abs` called
  a foreign function outside of `unsafe`, and `x |> it` called an `Iterator`.
  `x |> h` of a variable `h` has no defaults, as `h(x)` has none.
- **An arrow function is compared with its parameter.** `each(xs, (x: string)
  => ...)` for a `List<int>` was not, and more parameters than there are
  values for them, or a type parameter that nothing gives, stopped the
  compiler or reached the back end.
- **Given twice or too often**: `Point(x: 1, x: 2)`, a second size for a
  channel, a value after a tuple that fills the parameters (`add(...t, 3)`),
  and a second type argument for a type that has one. `f<_, int>(x)` took the
  `int` for the first.
- **`xs...` and `...xs`** are errors where no variadic parameter takes the
  list, as in `len(...xs)`.
- **`make`** takes a type, and `make(xs, 3)` of a list `xs` is an error. For a
  type parameter, each type it may be is a list, a map or a channel; `copy`
  asks the same of both its arguments. `append(xs, ...s)` spreads a string `s`
  among bytes only.
- **`Wrap(q)`**, for a struct `Wrap` of one field, is a `Wrap` with `q` in the
  field if `q` fits it, and converts a `q` with the same field otherwise. It
  was refused, or the compiler converted what it had checked as a field.
- **An `Option` of a function** is no function: `maybe(1)` stopped the
  compiler. Take the function out, `if val Some(f) = maybe { f(1) }`, or
  write `maybe.map(f => f(1))`. A field or method that is one is called as
  before, `x?.done(1)`. A function out of a list or a tuple has no defaults.
- **`xs.push(g())`** of a `List<any>`, for a `g` with several results, pushes
  each of them, as every variadic function takes them. It pushed one tuple.
- **`pair() |> fmt.println`** writes one value, `(1, 2)`: what is piped is one.
- **The context** is changed for the function by `context.x++` and `context.x,
  y = a, b` too, and nothing may point into it. They changed what the callers
  and other tasks have.

### Patterns and `match`

- **A match that leaves a value out** (docs/reference.md, Match) is an
  error wherever the value differs from the others. `Circle(_)` and
  `Rect(0, _)` were taken for all shapes, `(Some(true), _)` and `(None, _)`
  for all pairs, and so were lists of which two elements are tested, arms
  that all have a condition where the value is a list, an array or a
  struct, and `match typeof(x)` with a condition, without `nil`, or with
  `int` for a `~int`. For such a value no arm ran, and the match gave a
  zero value or a pointer to nothing. Add the arm that the message names.
  An `@open` enum of another package needs `_` within an option or a tuple
  too.
- **An arm took a value that is not its own**: `Box<string>` a `Box<int>`,
  one of two types with the same name in two packages the other, and `nil` in a `match typeof(x)`, where the union has no
  nil, its first type. The first two are right now, the others errors. So
  are `int => ...` where the value is of a type parameter's type, which
  named the value `int`; a field given twice in a pattern, or a name, as in
  `(b, b)`; two `...` in a
  list's; and a constant that another package keeps for itself.
- **An arm of a `match`** on a union is one of its types, and `Some(x) =>` or
  `Colour.Red =>` there is an error, as a pattern `(a, b)` is where the
  value is no tuple. They failed inside the compiler.
- **A tuple's elements have no names** in a pattern. `(x: 5, _)` was
  taken as `(_)`, so the arm matched every pair: write `(5, _)`. A
  pattern for more or fewer elements than the tuple has is an error.
- **A constant that a pattern names in a method** is compared as elsewhere.
  `K => ...`, with `K = 300`, matched the `u8` 44.

### Where a function ends, and what a test shows

- **The end of a function with a result** (docs/reference.md, Blocks as
  values). `for val P = v { ... }` ends when `v` doesn't match, a `break`
  in an operand or below a label leaves its loop, and only the language's
  `panic` and `todo` and `std.os`'s `exit` and `fail` stop the program,
  not a function called `todos`, nor one of your own that calls them.
  Write `die(e); panic("unreachable")` in an arm that has no value, or
  `return die(e);`, and let such a function be of any type, so that it can
  stand wherever a value is wanted: `fn die<T>(e: string) T {
  log.error(e); os.exit(1) }` (a statement is `die<void>(e);` then). A
  function that reached its end so returned 0, or a pointer to nothing. An
  `fn(x: int) int { ... }` without its last `return` failed inside the
  compiler.
- **Every arm of a `match` that has a value gives one**, or leaves. `match n
  { 1 => 1, _ => { save(); } }` gave 0, or a pointer to nothing. What a
  `defer { ... }` runs has no result to give: `return 5;` and `yield 1;` in
  it are errors, and `return;` ends the block.
- **What a test against `None` shows** ends where other code may have
  changed the variable (docs/reference.md, Pointers): `&p`, an assignment
  in the condition, `|>`, templates, `echo`, `yield`, iterators, `defer`
  blocks, functions made further down, default values, and calls, for a
  variable of the package. A test after an `else`, in an arm or below a
  label, `if b { ... } else if p == None { return; }`, says nothing of what
  follows, and `&(p)` is a `*?*T`, as `&p` is. Test again, or give what was
  found a name: `if val Some(q) = p`. New: what every branch leaves holds
  behind an `if` or a `match`, `!(p == None)` is a test, and so is one of a
  variable that was tested before.

### The standard library, and what a program does as it runs

- **A list that gets shorter** (`pop`, `removeAt`, `removeRange`, `retain`,
  `compactBy`, `clear`) leaves an element, and no pointer to nothing, in
  the places that it gives up, for a second list that still has them. So do
  `removeRange`, `retain`, `replace`, `compact` and `compactBy` of
  `std.slices`, which return the shorter list and leave the one they were
  given as long as it was: go on with what they return. What has a zero value
  leaves that, as before.
- **These panic now.** `xs[:n]` with `n` beyond `len(xs)`, where the
  elements have no zero value, and in a generic function where they are
  of a type parameter's type: append instead of slicing up to the capacity.
  A function that recovers a panic and whose result has no zero value, a
  `Result` among them: it returned a pointer to nothing, or an `Ok` that no
  one made. Give the result to a variable around it, as the second example
  of docs/reference.md, Panics, does.
- **`cmp.or`** takes one argument at least: `cmp.or(...xs)` of a list is
  `cmp.or(first, ...xs)`.
- **A union is written as the value it holds** by `json.encode` and the
  other formats. It was the text of that value: the 1 of an `int | string`
  was `"1"`, a struct `"{4}"` and `nil` `"nil"`. They are `1`, an object and
  `null`. No decoder reads a union, now as before.
- **`sync.mapAll`** in a cancelled context calls its function for the
  elements that are left, too. It returned a list with zero values for them.
- **A template** keeps a `}` at the start of a piece, and a `\${` at the end:
  `` `}a${x}` `` lost the first.

### The compiler's flags

- **`-gcflags`** takes no `-E`, `-j`, `-complete` and `-errorurl` any more, and
  its `-d` no `gccheck`, `gcprog`, `interfacecycles` and `simd`. They showed
  nothing and checked nothing, and are errors now: take them out.

### New: what was refused, or stopped the compiler

- A label may open the block of an `if Debug { rows: for ... }`, a
  variable may be named `spawn` before `in` and `is`, and the message of a
  `todo` may be a template with insertions.
- `(_, (a, b))` and lists within a tuple's pattern;
  `Box<int>` and `Box<string>` as arms of one match; `time.Duration`, and
  the name of a union, as an arm; `3 => ...` where the value is a
  `T int | u8`.
- Right programs that were refused. `[10, 20][i] * 2`;
  `transmute(struct { a: i32; b: i32 }) x`; `>` and `>>` in the brackets of
  a constant argument, `Array<int, min(n >> 1, 8)>`; `if f(loop { break 1;
  }) {}` and `if match a { 1 => loop { break true; }, _ => false } {}`;
  variables named `map` and `chan` in parentheses; and a string with
  a line that starts with `#cgo_`.
- An enum's static functions can be called, `Colour.parse(s)`. A
  default value of a generic struct's field may be `Some(3)`, which has
  nothing of the struct's `T`. `*A | *B => ...` is an arm for two types.
- A block that ends in `break;` or `continue;` needs no value in a
  `match` or an `if` that gives one, as an arm that leaves needs none. An
  arrow function may take any number of values, `(xs: ...int) => len(xs)`.
  An arrow function that ends in a call of several results is one that
  gives a tuple, where one value is expected: `xs.map(s => s.cut("=")
  .unwrap(("", "")))` was a list of the first result alone.
- Right programs that were refused, some only with certain names of
  types. `struct A { v: Vec<3> }` before a `struct Vec<N const int>`;
  `struct S { a: ?*Z } type Z S;`; `struct S { e: E } enum E { Leaf,
  Node(S) }`; generic types that hold instances of each other; `impl<T>
  Box<T>` in a package that has a type `T`; `f32` constants just below the
  limit; `x?.size()` of a type with a private field `size` and a `pub`
  method `size()`, or a `pub` field and a private method; and a
  `~Option<int>` constraint.
- `int | int` is `int`, and no type of its own.
- Right programs that were refused or stopped the compiler. A guard may
  have a `?`, an `if`, a `match` or a block, and a function that uses the
  names of the pattern; so may a default value. `if 2 == match k { ... }`;
  `b.items[0]()` beside a method `items`; a pointer field with a default;
  `type J I;` with the default methods of `I`; one package imported under two
  names; `Some<int>` and `Option<int>.Some` as values, `Option.None` where an
  option is expected, and `~x`. `type Same<T> = Box<T>` is `Box` in
  `Same.of(1)` too.
- Right calls that were refused or stopped the compiler. In a generic
  call the arguments may have names in any order, `:name` too; an arrow
  function may be named, or stand in parentheses; `all(1, w)` takes its type
  from `w`; a tuple's elements and a call's results say what a type parameter
  is, and become an `int | string` or a `?*T`, also in a variant,
  `Rect(...t)`, and in a method added by an `impl`; `append(xs, 1, ...ys)`;
  `Point(...p, :x)`, which lost `x`; `sync.spawn(() => { 3 })`, and one with a
  `return` anywhere on a line. A pipeline takes a list for an `Iterator`, more
  than one value for a variadic parameter, `v?.m(a)` and `_?.m()`, and a name
  of several functions. Generic calls inside each other no longer take twice
  the time to compile with each one.
- `string(1 << n)`, whose `1` is an `int`, `sync.Channel<int>(:buffer)`,
  and a package's variable that is a tuple, `var x = pair();`, or holds a tuple
  that a call gives. Each stopped the compiler.
- A label before any statement, `L: if c { break L; }`; `break L` out
  of a loop with a value; an arrow function that yields, where an iterator
  is wanted; `var a, b = v;` of a package, `v` any tuple.
- A value of an opaque type may go into a union that has the type, and
  be converted to an interface.
- `match typeof(s.state)` of a field that holds a union: in an arm that names
  one type `s.state` has it, and stopped the compiler where it was used.
- `1 + (if c { 1 } else { 2 })` where an `any` or a union is wanted, and `x?.m()
  ?? y` in a `break` or in what is piped.

### Assembly

`glossasm`, which assembles a package's `.s` files, refuses instructions
that it cannot encode. It took them before, and wrote other
ones. Only a file with such an instruction is affected, and the message
names its line.

**amd64**

- **A constant that does not fit** was cut off: `ADDB $300, R9` added 44.
  A constant of 8, 16 or 32 bits may have a sign or not, so `ADDB $255`
  and `ADDB $-1` are both right. This is so for `BYTE`, `WORD` and `LONG`
  too.
- **A constant from 0x80000000 on in an operation of 64 bits** was made
  negative by the processor, which extends 32 bits with their sign. `ADDQ
  $0x89abcdef, R9` is an error. If the negative number was meant, write
  it: `ANDQ $-16, SP`, not `ANDQ $0xfffffff0, SP`. If not, load the
  constant into a register with `MOVQ` first.
- **`AH`, `CH`, `DH` and `BH`** cannot stand beside `R8` to `R15`, `SIB`
  or `DIB`, or in an operation of 64 bits: `MOVB AH, R9B` moved the
  lowest byte of `SP`.
- **`.Z`** needs a register for its result. A general register is refused
  where an MMX one belongs, and the other way round, and `FUCOMPP` and
  `FCOMDPP` take `F1` only. `BOUNDW`, `PUSHAW`, `POPAW`, `PUSHL FS`, and
  pushes and pops of `CS`, `DS`, `ES` and `SS` are not there in 64-bit
  mode, nor are `TR6` and `TR7`.
- **An instruction that needs memory** does not take a register: `INVLPG
  AX` was `SWAPGS`, and `XRSTOR AX` was `LFENCE`. The others are
  `INVPCID`, `CMPXCHG8B`, `CMPXCHG16B`, `XRSTORS`, `MOVNTIL`, `MOVNTIQ`,
  `MOVNTO`, `MOVNTPD`, `MOVNTPS` and `MOVNTQ`.
- **`NEG`, `NOT`, `MOVSWW` and `MOVZWW`** of 16 bits or more take no
  register of 8 bits. `NEGL AH` negated `SP`; write `NEGL AX` for `NEGL
  AL`.
- **`$8(AX)`** is taken by `MOVQ` and `MOVL` only. `ADDQ $8(AX), R9` added
  8.
- These are right now: memory on `FS` or `GS` between two other operands
  (`IMUL3Q $7, 8(GS), R9` read another address), `MOVQ M5, M6`,
  a `JCXZL` to a place behind it, and `FLDENV`, which was refused.

**arm64**

- **Offsets and constants out of range** are errors: an offset above 255
  with `.P` or `.W`, one that is no multiple of 8 in `PRFM`, and
  constants in `CCMP`, `CCMN`, `SVC` and its like, `DMB`, `DSB`, `ISB`,
  `HINT`, `CLREX` and `VSHL`. So are a field of bits that goes beyond the
  register or has no bit (`BFI`, `UBFX` and their like), and a comparison
  such as `FCMPS $(1.0), F1`, which compared with 0.
- **Vectors:** the number of registers in the list of `VLD2` and its like
  has to be that of the name, and the arrangements of `VDUP`, `VTBL`,
  `VFCVTL`, `VFCVTN`, `VREV64` and `VSHADD` have to be those of the
  machine.
- **Pairs** of `LDXP`, `STXP` and `CASPD` and their like are of general
  registers. `RSP` in one was `ZR`, and `F4` was `R4`.
- **`ZR` as a base** was `RSP`, and `RSP` as an index was `ZR`: `MOVD (ZR),
  R1`, `MOVD $8(ZR), R1` and `MOVD (R9)(RSP), R1` are errors, and so is
  `VLD1.P (R9)(ZR), …`, which moved the base by the size of the list.
- **An index** beside an address or a named place was dropped: `MOVD
  $(R1)(R2), R3` was `MOVD R1, R3`. Use `ADD`. A shift of the index in
  `VLD1.P (R1)(R2<<1), V1.B[1]` and in `VST1.P` was dropped too.
- **`DWORD`** takes a number or the address of a symbol. `DWORD $x-8(SP)`
  became the address of a symbol `x`, and `DWORD $8(R1)` the number 8.
- **`ADRP`** is refused. It counted pages from the start of the function,
  which is right only if that is the start of a page. Use `ADR`.
- **`WORD` and `VMOVS`** take 32 bits.
- **Scalable vectors:** a predicate or a vector of 128 bits is refused
  where a scalable one belongs, and the other way round, and the mask of
  `ZAND` and its like has to fit the elements.
- These are right now: a constant beside `ZR`, as in `CMP $1, ZR`, `AND
  $0x1000, R1, ZR` and `MOVD $0x1000, ZR`, which left a word 0 in the code
  that stops the program; `MOVWU` of a constant, `ADR 3(PC), R1`, atomic
  operations on a named place at the bottom of the frame (`SWPD R1,
  x-0(SP), R2`), loads and stores with an offset above 32 bits, and
  `MRS GMID_EL1, R1`.

**Both:** the constant of `DATA x+0(SB)/1, $300` has to fit the bytes
that it is given, and a `TEXT` with a frame or arguments of more than 1 GB
is refused.

## 16. After 1.0.0-rc.4 (by hand)

- **Braces around one expression in an arm** are a block, whether the
  `match` is a statement or a value: `return match n { 1 => { 2 }, _ => 3 };`
  was refused, since `{ 2 }` was the value of a struct. Only a struct of one
  field written so in an arm needs an edit: for `_ => { size }` write
  `_ => {size: size}` or `_ => Box(size)`.
- **A constant that a variable shifts** has to be a value of the type it
  takes there, as every other constant: `val x: u8 = 300 << n` compiled, and
  shifted what is left of 300 in a `u8`. Write that number, or shift an
  `int` and convert the result: `u8(int(300) << n)`.
- **How far a shift goes** is an `int` where nothing else gives its type. In
  `b << (1 << n)` of a `u8` `b` the 1 was a `u8`, and for an `n` of 8 the
  count 0. A program that relied on this has to convert the count,
  `b << u8(1 << n)`.
- **`xs...` in a struct value** is an error: `Size(n...)` was `Size(n)`. The
  dots are for a function's variadic parameter: take them out.
- **`x?` in a component's attribute**, `<Badge count={x?}/>`, and in the
  attributes of the elements that it is given, is an error. `return` and
  `yield` there, and a `break` or `continue` for a loop around the element,
  stopped the compiler; `x?` did so in a function that returns a `Result`.
  In one that returns an option it was evaluated twice, and from an element
  within another component's tags it didn't return. Write `val count = x?;`
  before the element.
- **A name that a test has shown to hold a type** is a copy of what the
  variable holds, and can no longer be changed: `if x is int { x = 5; }`
  compiled, and behind the block `x` had its old value. So did `x += 1`,
  `x.f = v`, `&x`, `x[:]` of an array, and a method with `&self`, in an `if`,
  behind `&&` and in an arm of a `match` on a union or on `typeof(x)`. To
  change the variable, assign to it where it has its own type:

      val next = if x is int { x + 1 } else { 0 };
      x = next;

  To work on the copy, give it a name, `var own = x;`. A method that only
  reads should take `self`.
- **`for x in f` of a function**, a `fn(fn(int) bool)`, is an error: a loop
  goes over an `Iterator<T>`, as the reference said, and nothing made such a
  function stop at a `break`. Write it as a generator, `fn visit()
  Iterator<int> { yield 1; }`, and loop over `visit()`; or call it with a
  function, `visit(n => { ...; return true; });`.
- **What an element leaves out** has its default value, as in a call:
  `<Badge label="a"/>` of a `fn Badge(label: string, count: int = 7)` gave a
  `count` of 0, and `<Card/>` a field `size: int = 5` of 0. A parameter
  without a default value has to be given: that it was 0, `""` or `None` is
  now an error. Write the attribute, or give the parameter a default value.
  An attribute or children for a variadic parameter are an error, too; they
  stopped the compiler, or were lost.
- **An attribute that is given twice**, `<Box size={1} size={2}/>`, is an
  error, as a field and an argument are: the last one counted. So are
  `children={...}` beside something between the tags, and `attrs={...}`
  beside an attribute that is an entry of it, as `data-id`. Take one out.
- **An arm of a `match` that no value gets to** is an error whenever the
  arms before it take all that it does, by one of them or together: the `2`
  of `1 | 2 => ..., 2 => ...`, `Some(b)` behind `Some(true)` and
  `Some(false)`, `n =>` behind every variant, a second `int` in a `match
  typeof(v)`, and a type behind an interface that it implements. Only an arm
  written twice, or behind one that takes every value, was. Take the arm
  out, or move it up if it was meant to come first. A `_` at the end stays.
- **A constraint is the type of no value.** `var x: cmp.Ordered;`, a field, a
  parameter, a `List<Number>` and `v.(Number)` of an `interface Number {
  ~int | ~f64; }` were taken for an interface that every value implements,
  and so was `comparable`. Write a type parameter, `fn sum<T Number>(xs:
  List<T>) T`, `any` where any value will do, or a union of the types meant,
  `int | f64`.
- **`{a}` with fewer values than the struct has fields** is an error, as
  `T(a)` was: `val p: Point = {1};` left `y` to its default. Name what you
  give, `{x: 1}`.
- **An unnamed struct with a private field** is a type of the package that
  writes it: `val p: struct { n: int } = shapes.make();` was refused by the
  compiler's back end, or, held in an `any`, was in no arm for it. The error
  now says so where it is written, and also of two unnamed structs with
  other tags. Declare a `pub struct` in the one package, or make the fields
  `pub`.
- **An import that hides a declaration of the package** is an error at the
  import: with `import std.text;` and a `fn text()`, the function could not
  be named in that file. Write `import std.text as texts;`, or, of a name in
  a `.{ }`, leave it out and write `text.split`.
- **`1 << n` as a `T ~int | ~f64`** is an error, as it is as an `f64`: only
  whole numbers are shifted, and `T` may be a type that has others. It
  was compiled, whatever `T` was. Write `T(int(1) << n)`.
- **`[1, xs...]`** is an error: in a list literal the dots come first,
  `[1, ...xs]`. The editor's quick fix writes it.
- **`matches(300 << n, w)`** of a `u8` `w` is an error, as `matches(w, 300
  << n)` was: 300 is no `u8`. `matches(4, w)` and `matches(1 << n, w)`,
  which were errors, compare two `u8`s.
- **`fs.File`, `net.Conn` and `crypto/tls.Conn` are `io.Closer`s**: their
  `close` gives a `Result<void, io.Error>`, where a `File`'s gave an
  `fs.Error` and a `Conn`'s nothing. `f.close();` and `defer c.close();`
  stand as they are. In a function that returns an `fs.Error`, `f.close()?`
  is an error: write `f.close().mapErr(e => ...)?`. What implements
  `tls.Transport` returns `Ok()` from its `close`. The `close` of an
  `io.bufferedWriter` closes the file or connection under it, as it said
  it did; closing a `File` again is `Closed`, and closes nothing else.
- **`x?` or `return` between an element's tags**, `<Div>{x?}</Div>`, or in an
  attribute that is followed as it changes, is an error, as in a component's
  attribute, and so is a `defer`. The `x` was evaluated twice, and from an
  element within a component's tags a `None` didn't return; a `defer` ran at
  the end of the part, not of the function. Take the value before the
  element, `val v = x?;`, and defer there.
- **`Gloss_` names of the prelude and the library**, `Gloss_str(1)` or
  `conn.Gloss_fd()`, are an error in a program. They are `pub` for the
  compiler's sake, and never were part of the library: write
  `fmt.sprint(1)`.
- **`pub fn size` and `pub fn size_` beside a `struct Size`**, or anything
  called `Size_` there, are an error: the two would be linked under one
  name, and stopped the compiler. Name one of them otherwise.
- **`fmt` prints an enum in a private field** as it prints one anywhere
  else: `{None}` for a `struct S { a: ?int }`, where it was `{{[] 0 0}}`, the
  slots that the enum is stored in. A test that compares such output changes.
- **A type declared from `Result` has no zero value**, as `Result` has none:
  with `type Parsed Result<int, string>`, a `var p: Parsed;` that is read
  before it is assigned, a `Parsed` field that is left out and
  `make(List<Parsed>, n)` are refused, where they gave `Ok(0)`. Give the
  value: `var p = Parsed.Ok(0);`.
- **`x?`, `x?.f` and `x ?? d` are for `Option` and `Result`**, and the types
  declared from them. An enum of a program that has a `Some` and a `None`, or
  an `Ok` and an `Err`, was taken for one; match on it, or use the
  prelude's.
- **The default values of a method `_` of an interface**, and of the methods
  of an `interface _`, are checked as those of any other are: `interface I {
  fn _(self, n: int = "x"); }` compiled.
- **A `T` limited to `int | string` is no `int | string`.** It stands for the
  one or the other, and a value of type `T` was taken for the union, which
  stopped the compiler. `val u: int | string = x;`, `U(x)` and a return of
  `x` as the union are errors now: go through `any`, `match typeof(x)`. The
  other way was accepted too: an `int` can't be returned, or assigned, as
  such a `T`, which may be `string`. Return an `int`, or take the value as a
  `T`.
