# compiler: the toolchain

Everything that turns Gloss source into a program, and the tools that
work on source: the compiler, the assembler, the linker, the build
command, the formatter and the language server. It is written in Gloss
and builds itself.

- `bin/` has the programs: `bin/glossc` (the compiler), `bin/glossasm`
  (the assembler), `bin/glosslink` (the linker), `bin/gloss` (the build
  command: `gloss build`, `gloss test`, `gloss new`) and `bin/glosstool`
  (`gloss fmt`, `gloss lsp`, `glosstool doc`, `glosstool api`, and the rewrites that migrate
  source).
- `lib/` has their packages: the front end (`lib/syntax`, `lib/cst`,
  `lib/ast`, `lib/check`, `lib/types`, `lib/unified`, `lib/importer`),
  the back end, the assembler and the linker (`lib/backend`), the build
  driver (`lib/build`), the formatter (`lib/format`), the language
  server (`lib/lsp`) and what they share (`lib/internal`).
  `lib/internal/importpath` is where the toolchain learns how this
  tree is laid out.
- `tests/` has the language tests: programs with the output they must
  print, and programs with the errors the compiler must report. Each
  package's own tests are beside it in `lib/`.

The packages' paths are `cmd/glossc/<directory of lib>` and, for a
program, `cmd/glossc/<its name>` (`cmd/glossc` itself for `bin/glossc`),
whatever the project is called: the linker and the build cache know
them by those paths.

```sh
scripts/install.sh                   # build and install the toolchain (from the root)
cd compiler
gloss test ./lib/...                 # the packages' tests
gloss test ./lib/build               # one package's
gloss run ../tools/bin/testgloss ./tests    # the language tests
gloss build                          # every program, into this directory
```

`scripts/install.sh` is how a change gets used: it builds the toolchain
with the installed one, then again with the result, and installs that.
`scripts/selfhost.bash` checks that the result builds itself to the
same bytes; run it before pushing.

It may import the standard library, the prelude, `std.sys` and
`std.runtime`, and nothing of `ui` or `tools`. Its source is compiled
by the last bootstrap release, so it may use only the language and the
library that release has ([docs/releases.md](../docs/releases.md)).
