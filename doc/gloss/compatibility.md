# Gloss 1 and the future of Gloss programs

**Draft.** The five questions at the end are open; the rest follows
decisions already made (4 December 2026) and `doc/gloss/releases.md`.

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
  and `GLOSSOS`, `GLOSSARCH`, `GLOSSROOT` and `GLOSSCACHE`.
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
  errors a library returns, `debug` and `inspect` output, the format of
  `gloss test`'s output, and what `gloss fmt` makes of a given file. Match
  on an error's type or variant, not its text.
- **The toolchain's insides.** `glossc`, `glossasm`, `glosslink` and
  `glosstool`, their flags, object files, the build cache, and debug
  information beyond what debuggers need.

## What a minor release may add

New packages; new `pub` functions, types, constants and methods in
existing packages; new optional parameters with defaults; new language
features whose syntax was an error before; new commands and flags.

Three kinds of addition can break a program that was correct, and the
promise needs a rule for each (see the open questions):

- a method added to a type a program has extended with a method of
  that name;
- a variant added to a `pub` enum a program matches exhaustively;
- a field added to a `pub` struct a program builds by position.

## Deprecation

A name that has a better replacement is marked deprecated in its doc
comment, with what to use instead, and keeps working for all of
Gloss 1. (There is no way yet for the tools to show this: question 5.)

## Bootstrapping

Each release builds with the release before it. A release may use
language features only after a release that has them.

## Open questions

1. **Extension methods against later additions.** Today a type's own
   method silently wins over a program's extension method of the same
   name: `impl List<int> { fn first(self) ... }` compiles and is never
   called. So adding a method to a std type could change what a program
   does without an error. Options: make a clashing extension a compile
   error (a std addition then breaks loudly, and the fix is a rename);
   or let the program's extension win inside its own package (nothing
   breaks, but two meanings of one name).
2. **Enums in `gloss/std`.** 60 are `pub`. Either the promise says no
   variant is ever added to one, or enums that may grow are marked so
   and a match on one needs a `_` arm.
3. **Struct construction.** Either `pub` structs in std never gain
   fields, or the ones that may are built only by field name or by a
   constructor function.
4. **The `gloss` command's output.** Whether the text of `gloss list`
   and `gloss env` is promised (scripts parse them) or only their exit
   status.
5. **Marking deprecation.** Nothing in the language or the tools knows
   a name is deprecated. Either a doc comment convention is enough for
   1.0, or an attribute (`@deprecated("use x")`) that the language
   server shows is added before the freeze.
