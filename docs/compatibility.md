# Gloss 1 and the future of Gloss programs

It follows the decisions of 4 and 20 December 2026 and
`doc/gloss/releases.md`.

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
- **The prelude**: `Option`, `Result`, `List`, `Map`, `Set`, `Seq`,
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

## Bootstrapping

Each release builds with the release before it. A release may use
language features only after a release that has them.
