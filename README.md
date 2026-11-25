# Gloss

Gloss is a programming language with enums, unions, tuples, pattern
matching, `Result` and `?`, arrow functions, an implicit context, and a
Gleam-style syntax for values, compiled to native code as fast as Go's.
It is written in Gloss: its compiler, assembler, linker, build command,
runtime and libraries.

- [GLOSS.md](GLOSS.md): the language, building and testing.
- [Gloss by Example](doc/byexample): annotated example programs.
- [doc/gloss](doc/gloss): the design, and how Gloss came to build itself
  (`selfhost.md`).

Building needs a Gloss toolchain; on a fresh checkout `install.sh`
downloads one from the repository's releases (needs `gh`, signed in; see
GLOSS.md, "Building"):

```sh
misc/gloss/install.sh
```

Gloss began as a fork of the Go toolchain, and much of it is Go's code,
translated to Gloss: see [LICENSE](LICENSE).
