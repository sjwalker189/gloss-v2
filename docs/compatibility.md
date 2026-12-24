# Gloss 1 and the future of Gloss programs

It follows the decisions of 4 and 20 December 2026 and
`docs/releases.md`.

## The promise

A program that compiles and runs correctly with Gloss 1.0 will compile
and run correctly, unchanged, with every later Gloss 1.x release.

Versions are `major.minor.patch`. A patch release fixes bugs. A minor
release adds things. Nothing covered here is removed or changed in
meaning before Gloss 2, and there is no plan for a Gloss 2.

## What it covers

- **The language**, as the language reference defines it: its syntax,
  its types, and what each construct means.
- **`gloss/std`**: every `pub` name in the standard library reference,
  with its type and its documented behaviour.
- **The prelude**: `Option`, `Result`, `List`, `Map`, `Set`, `Iterator`,
  `Stream`, `Bytes` and their methods, and the built-in functions.
- **The `gloss` command**: `build`, `run`, `test`, `fmt`, `install`,
  `list`, `clean`, `env`, `version` and `lsp`, their documented flags,
  and `GLOSS_OS`, `GLOSS_ARCH`, `GLOSS_ROOT` and `GLOSS_CACHE`.
- **The platforms** 1.0 ships on: darwin/arm64, linux/arm64 and
  linux/amd64. One is dropped only when its vendor has stopped
  supporting it, and a release ahead says so.

## What it does not cover

- **`gloss/sys` and `gloss/ui`.** They ship in 1.0 as experimental and
  may change in any minor release. Each joins the promise in the 1.x
  release that says it has.
- **Anything unsafe.** Code using `unsafe`, `rawptr`, `foreign` or
  `export` depends on how values are laid out and how functions are
  called, and neither is promised.
- **What is not specified.** The order a map is iterated in, the
  addresses of values, how tasks are scheduled, when memory is
  collected, the layout of structs and enums, the exact size or speed
  of a program. A program that depends on one of these is not correct
  in the sense above.
- **Bugs.** If the compiler or a library does not do what the reference
  says, it will be made to, even where a program has come to depend on
  what it did.
- **Security.** A flaw that cannot be fixed compatibly will be fixed
  anyway. The release notes will say what changed.
- **Text meant for people.** Compiler error messages, the wording of
  errors a library returns, `debug` and `inspect` output, everything
  the `gloss` command prints (`gloss list`, `gloss env` and
  `gloss test` included), and what `gloss fmt` makes of a given file.
  Match on an error's type or variant, not its text; a script goes by
  a command's exit status.
- **The toolchain's insides.** `glossc`, `glossasm`, `glosslink` and
  `glosstool`, their flags, object files, the build cache, and debug
  information beyond what debuggers need.

## What a minor release may add

New packages; new `pub` functions, types, constants and methods in
existing packages; new optional parameters with defaults; new language
features whose syntax was an error before; new commands and flags.

Three kinds of addition could break a program that was correct, and
each has a rule:

- **A method added to a type a program has extended.** An extension
  method with the name of a method the type has itself is a compile
  error. So a program that had extended a std type with a name std
  later takes stops compiling, and the fix is to rename its method; it
  never goes on compiling with a different meaning. This is the one
  addition the promise lets break a program.
- **A variant added to a `pub` enum.** Only an enum marked `@open`
  gains variants. A match on one in another package needs a `_` arm,
  so it compiles before and after. Every other `pub` enum in
  `gloss/std` keeps exactly its variants.
- **A field added to a `pub` struct.** Only a struct marked `@open`
  gains fields, each with a default value. Another package constructs
  one with its fields named, never by position. Every other `pub`
  struct in `gloss/std` keeps exactly its `pub` fields.

## Deprecation

A name that has a better replacement is marked
`@deprecated("use x")`, and keeps working for all of Gloss 1. The
compiler warns of its uses in other packages, without failing, and
the language server marks them for an editor to strike out.

What the release candidates deprecated is not part of Gloss 1 at
all. Two things 1.0.0-rc.2 still read with a warning are errors in 1.0:
an import whose path is a string (`import "fmt";`; an import is
`import std.fmt;`), and the prelude by its earlier name, `std.core`
(it is `std.prelude`). The error names the line to write, and
`glosstool imports` rewrites a tree ([migrating.md](migrating.md),
sections 10 and 12).

## Holding to it

The promise is kept by checks, not by care alone.

**The API.** `api/1.0.txt` records the `pub` API of 1.0: every `pub`
name of `gloss/std`, every `pub` name of the prelude, the methods of
strings and numbers among them, and the names the compiler predeclares.
An `internal` package is no other tree's to import, but a type of one
that a promised package re-exports or names is promised like any
other, and is recorded with its variants, fields and methods: the
prelude's `Option`, `Result` and `ContextError`; `json.Value` and the
`Error` of `json`, `toml`, `csv` and `codec` (one type, with
`url.DecodeError`); and `crypto/hash`'s `Hash`. The check fails when a
recorded declaration names a type that no recorded line declares, so
such a type cannot be left out. The file has a line for each
declaration, as written in the source:

```
fs: fn readText: pub fn readText(path: string) Result<string, Error>
http: struct Cookie: pub struct Cookie {name, value, path, maxAge, httpOnly, secure}
http: field Cookie.name: pub name: string
gloss/prelude: method List.push: pub fn push(&self, xs: ...T)  in impl<T> List<T>
```

(A method's line ends with the header of the `impl` block that
declares it when the block has type parameters: to constrain one is to
take the method from the types that do not meet the constraint.)

`glosstool api` writes the listing from the source, for all three
platforms on whichever machine runs it: a declaration that only some
have ends `[only linux/amd64, linux/arm64]`. `scripts/check-api.sh`
compares the tree with what is recorded, and fails when

- a recorded line is **removed**: the name is gone, or is no longer
  `pub`, or is spelled in another case;
- a recorded line is **changed**: a parameter, a result, a field's
  type, a default value, a constant's value. The line of a struct that
  is not `@open` lists its fields and that of an enum its variants, so
  one more is a change to it; an `@open` type's line does not, so there
  it is an addition. An interface's line lists its methods;
- a line is **added** and not recorded.

An addition is promised from the release that has it, so it is made
on purpose: `scripts/check-api.sh -record` writes it to
`api/next.txt`, which is committed with the change that adds the name.
At a minor release `next.txt` becomes that release's file (`1.1.txt`),
never to change either, and a new one is begun.

Until `v1.0.0` is tagged, `scripts/check-api.sh -freeze` writes
`api/1.0.txt` anew from the tree, for a change the release candidates
still allow; the change to the file shows in review what it took away.
Once the tag exists the script refuses, and `1.0.txt` is not edited.

Two kinds of change the promise allows still alter a recorded line,
and are entered by hand in `api/except.txt`, the line as recorded
under a comment that says why, with the new line recorded by
`-record`:

- a function that gains a parameter with a default (its callers
  compile as before);
- what [the promise does not cover](#what-it-does-not-cover): a bug or
  a security flaw whose fix cannot keep the declaration.

The listing is of declarations as they are spelled, so it cannot tell
a change of spelling that changes no meaning (a type written through
another alias) from one that does: such a change is entered in
`except.txt` too. And it knows nothing of behaviour: that a function
goes on doing what its documentation says is for its tests.

**Programs.** There is no corpus of programs kept from an earlier
release, because the release candidates before 1.0 changed the
language on purpose ([migrating.md](migrating.md) lists how). The
programs of 1.0 are the corpus from 1.0 on: each program of the
language reference is compiled and run on every push
(`tools/bin/refcheck`), with the language tests of `compiler/tests`,
and `gloss run ./gen -check` in `docs/byexample` runs every example of
Gloss by Example. A program or a test taken out, or changed to keep
compiling, after 1.0 is a change the promise forbids, and is reviewed
as one.

**The documents.** `scripts/check-docs.sh` fails when a document names
a path, a command or a flag that the tree does not have, when this
page names a prelude type or a command that is not there, and when a
Gloss example outside the reference is not today's syntax.

## Operating system versions

The promise names three platforms. This is what is known of the
versions of each, as of 24 December 2026: what the programs record,
what is tested, and what nobody has tried. No minimum version is
promised yet; the oldest version below that is *tested* is the only one
there is evidence for.

**darwin/arm64**

- Every program the linker writes records macOS 13.0 as its minimum
  (`LC_BUILD_VERSION`, `minos 13.0`): the constant in
  `compiler/lib/backend/link/ld/macho.gl`. macOS refuses to start it on
  anything older.
- Programs are dynamically linked against `/usr/lib/libSystem.B.dylib`
  alone; a `gloss/ui/gui` program also against `libobjc`, AppKit,
  CoreGraphics, CoreText, CoreFoundation and Metal.
- Tested: macOS 15 (the `macos-15` runner, every push and every
  release) and macOS 27.2 (`scripts/ci.sh` on a developer's Mac).
- Not tested: macOS 13, 14 and 26. That a program starts on 13 or 14
  rests on the recorded minimum and nothing else.

**linux/amd64 and linux/arm64**

- A program is a statically linked ELF executable with no interpreter
  and no shared libraries, unless it imports `gloss/sys/ffi`, itself or
  through a package that calls C (`gloss/ui/gui` does, for fonts and
  Vulkan). It makes system calls itself and does not use
  the system's C library, so it does not depend on glibc or its
  version. A linux/arm64 hello world built on a Mac ran unchanged on
  Debian 13 (glibc 2.41), Ubuntu 22.04 (glibc 2.35), Ubuntu 24.04
  (glibc 2.39) and Alpine 3.25 (musl), in containers on one kernel
  (7.0); that was done by hand once, on 24 December 2026, and no
  check repeats it.
- A program that imports `gloss/sys/ffi` is dynamically linked against
  `libc.so.6` (interpreter `/lib64/ld-linux-x86-64.so.2` on amd64) and
  needs glibc; docs/ui.md gives 2.34 as the oldest. It will not start
  on a musl system. Neither statement is tested: such programs run
  only on Debian stable's glibc in CI.
- Tested: Debian stable (`debian:stable-slim`, today Debian 13 with
  glibc 2.41) on GitHub's `ubuntu-24.04` runners, whose kernel the
  container shares (amd64 on every push; arm64 when a release is
  built).
- Not tested: any other distribution or libc for the toolchain itself
  and the test suite; any kernel older than the runners'. The tree
  states no minimum kernel. One test skips itself on a kernel before
  5.3 (`copy_file_range`), so older ones were had in mind, but none has
  been run.

The toolchain's own programs (`gloss`, `glossc`, `glossasm`,
`glosslink`, `glosstool`) are ordinary programs in this sense: static
on Linux, libSystem alone on macOS.

## Bootstrapping

Each release builds with the release before it. A release may use
language features only after a release that has them.

What is checked is this: on every push the tree is built from nothing
but the published release it pins (`scripts/install.sh` fetches it, and
holds it to the SHA-256 in `scripts/bootstrap.sums`), on
each platform, as the release workflow builds it too; that build then
builds the toolchain again, and again, and the last two must be the
same bytes (`scripts/selfhost.bash`). So the tree at any commit builds with
the release before it, and a release with its predecessor. It does not
check that a release builds with one older than that: to come forward
several releases, build each in turn.
