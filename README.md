# Gloss

Gloss is a programming language with enums, unions, tuples, pattern
matching, `Result` and `?`, arrow functions, an implicit context, and a
Gleam-style syntax for values, compiled to native code as fast as Go's.
It is written in Gloss: its compiler, assembler, linker, build command,
runtime and libraries.

- [Your first hour](docs/first-hour.md): install a release, write
  a program with a package and tests, build it for another machine.
- [docs/reference.md](docs/reference.md): the language
  reference. Every program in it is run against the compiler.
- [GLOSS.md](GLOSS.md): building, testing, and where things live.
- [Gloss by Example](docs/byexample): annotated example programs.
- [How Gloss is made](docs/internals): a site that explains the compiler and
  the runtime, stage by stage. The section on the lexer is written.
- [docs](docs): the guides. [docs/history](docs/history) has the design
  (`plan.md`), the standard library's port (`stdlib.md`), and how Gloss
  came to build itself (`selfhost.md`).

## Getting started

### 1. Prerequisites

- **macOS on Apple silicon, or Linux on arm64 or amd64.** These are the
  platforms with a published bootstrap toolchain.
- **git**.
- **curl** (or **wget**). The first build downloads a bootstrap toolchain
  from the repository's releases.

You don't need Go or a C compiler. Gloss builds itself.

To use Gloss without building it, download a release instead: each has
`gloss-<version>-<os>-<arch>.tar.gz` for macOS arm64, Linux amd64 and
Linux arm64, built and tested on that platform (the
`gloss-bootstrap-*` files are the toolchain alone, for `install.sh`).
Unpack it anywhere and put `gloss/bin` on your PATH:

```sh
curl -fsSLO https://github.com/sjwalker189/gloss-v2/releases/latest/download/SHA256SUMS
file=$(grep -E ' gloss-[0-9v][^ ]*-linux-amd64\.tar\.gz$' SHA256SUMS | awk '{print $2}')
curl -fsSLO "https://github.com/sjwalker189/gloss-v2/releases/latest/download/$file"
grep " $file\$" SHA256SUMS | sha256sum -c -
tar -xzf "$file" && export PATH=$PWD/gloss/bin:$PATH
```

### 2. Clone and build

```sh
git clone https://github.com/sjwalker189/gloss-v2.git gloss
cd gloss
git checkout v1            # active development happens on v1
scripts/install.sh
```

Because Gloss is written in Gloss, a Gloss toolchain has to build it. On a
fresh checkout, `install.sh` downloads one for your machine from the newest
`bootstrap-*` (or `v*`) release, checks it against the release's `SHA256SUMS`, and
caches it in `~/.cache/gloss`. It then builds this tree's toolchain twice:
once with the downloaded toolchain, then again with that result. It
installs the second build into `bin/gloss` and `pkg/tool/<os>_<arch>/`
(`glossc`, `glossasm`, `glosslink` and `glosstool`). This takes a minute
or two. Every later build uses the toolchain the checkout already has, so
it never downloads anything again.

### 3. Put `gloss` on your PATH

`gloss` finds its tree (its compiler and libraries) from where it is: the
directory above its `bin`, through symbolic links. Put the checkout's
`bin` on your PATH, or link the command (or the wrapper) into a directory
on it:

```sh
export PATH=$PWD/bin:$PATH
# or
ln -s "$PWD/scripts/gloss-wrapper.sh" ~/.local/bin/gloss   # any directory on PATH
```

`GLOSS_ROOT` overrides the tree; `gloss env` shows the configuration
(`GLOSS_ROOT`, `GLOSS_OS`/`GLOSS_ARCH`, the target, and `GLOSS_CACHE`, the
build cache). Every variable Gloss reads is named `GLOSS_...`: Go's
(`GOROOT`, `GOOS`, ...) mean nothing to it, so a stock Go's don't get in
the way.

The build cache (`gloss env GLOSS_CACHE`: `gloss-build` in your cache
directory unless `GLOSS_CACHE` names another) keeps every package as
it was compiled, so that only what changed is built again. Once a day
a command that builds removes from it what no build has used for five
days; `GLOSS_CACHE_TRIM` sets another number of days, or `off`.

```sh
gloss clean -size     # how many files it has, and how big they are
gloss clean -trim     # remove what hasn't been used for five days, now
gloss clean           # remove all of it: everything is built again
```

`gloss clean` removes the directory only if it holds nothing but a
build cache.

### 4. Check it works

```sh
mkdir /tmp/hello && cd /tmp/hello
cat > main.gl <<'EOF'
import std.fmt;

fn main() {
	fmt.println("hello, gloss");
}
EOF
gloss run .
```

`gloss` works like Go's command: `gloss build`, `gloss run`,
`gloss test`, `gloss fmt` and `gloss lsp`. Source files end in `.gl`.

### 5. Set up your editor (optional)

- **Language server:** run `gloss lsp` for `*.gl` files. In Neovim 0.11+:

  ```lua
  vim.filetype.add({ extension = { gl = 'gloss' } })
  vim.lsp.config('gloss', { cmd = { 'gloss', 'lsp' }, filetypes = { 'gloss' }, root_markers = { '.git' } })
  vim.lsp.enable('gloss')
  ```

- **Syntax highlighting:** the tree-sitter grammar is in
  [editor/tree-sitter-gloss](editor/tree-sitter-gloss). Its README shows
  how to register it with nvim-treesitter. After that,
  `scripts/install.sh -parser` also rebuilds and reinstalls the parser.

## Working on Gloss

### The edit–build–test loop

1. Edit the `.gl` sources. The compiler, tools and libraries are
   each a project of the tree, and the table below shows where each part lives.
2. Rebuild and reinstall: `scripts/install.sh` (add `-parser` if you
   changed the tree-sitter grammar). Run it after every change, so that
   `gloss` and the language server use your latest code.
3. Run the tests:

```sh
gloss run ./tools/bin/testgloss                  # language tests in compiler/tests/*.gl (~25s)
gloss test gloss/... cmd/glossc/...               # unit tests (~10s)
(cd docs/byexample && gloss run ./gen)             # builds and runs every Gloss by Example program (~10s)
scripts/selfhost.bash                          # the toolchain rebuilds itself identically (~75s)
scripts/check-api.sh                           # the pub API is the one recorded in api/ (~1s)
scripts/check-docs.sh                          # the documents name what the tree has (~2s)
scripts/check-fuzz.sh                          # fuzzes every fuzz target of the standard library (~90s; FUZZTIME=10m for longer)
```

A change that adds a `pub` name to the standard library or the prelude
records it with `scripts/check-api.sh -record` (docs/compatibility.md
says why, and what a removed or changed name means).

Run `selfhost.bash` before pushing any change to the compiler, assembler,
linker or build command. It checks that the toolchain is a fixed point:
the first and second builds must come out byte-identical.

Compile speed and the speed of built programs are design goals, and CI
holds both to a pinned release: run `scripts/perfgate.sh` after a
change to the compiler, the runtime or the standard library
(`tools/perf/baseline.md` has where Gloss stands against Go).

### Where things live

The tree is a workspace of projects (`gloss.toml` at the root lists
them). Each has a `gloss.toml`, a `README.md` that says what it is and
how to work on it alone, a `lib/` with the packages others import, and
perhaps a `bin/` with programs.

| Project | What it is | Programs import it as |
|---|---|---|
| [`std`](std) | The standard library | `std.fmt`, `std.json`, ... |
| [`prelude`](prelude) | What every package imports without saying so: `Option`, `Result`, collections, `Iterator`, `Context` | (nothing to write) |
| [`sys`](sys) | The operating system, below the standard library | `std.sys.os`, ... |
| [`ui`](ui) | User interfaces: signals, HTML, the terminal, native windows; demos in `ui/bin` | `std.ui`, `std.ui.html`, ... |
| [`runtime`](runtime) | The runtime, and the packages the standard library is built on | `std.runtime`, `std.runtime.sync`, ... |
| [`compiler`](compiler) | The toolchain: `bin/glossc`, `glossasm`, `glosslink`, `gloss`, `glosstool`; their packages in `lib`; the language tests in `tests` | |
| [`tools`](tools) | The tree's own programs: test runners, benchmarks, the gates' anchor | |

Beside them:

| What | Where |
|---|---|
| Build, bootstrap, release and test scripts | [`scripts`](scripts) |
| Documentation: the reference, guides, Gloss by Example, the generated API reference | [`docs`](docs) |
| How Gloss got here: the design documents of their day | [`docs/history`](docs/history) |
| Editor support: tree-sitter grammar, Neovim, VS Code, Zed | [`editor`](editor) |

A project builds and tests alone (`cd std && gloss test`), and from
anywhere in the tree by name (`gloss test -p std`); `gloss test
--workspace` at the root tests them all.

[GLOSS.md](GLOSS.md#where-gloss-lives) has the full map.

### Conventions

- **Commit messages** start with the area changed, then a short summary
  in lower case: `gloss: ...`, `glossc: ...`, `types2: ...`,
  `tree-sitter-gloss: ...`.
- **Gloss is implemented in Gloss.** Don't add Go source, or forward Gloss
  code to Go code to save effort.
- **Releases:** `scripts/release-bootstrap.sh` (after pushing) runs
  the release workflow (`.github/workflows/release.yml`): GitHub Actions
  builds the toolchain natively on macOS arm64, Linux amd64 and Linux
  arm64, runs the language and unit tests on each, and
  publishes one release of all three. Pushing a `v*` tag does the same.
  Each platform builds from the newest release, so if the compiler's own
  source starts using a feature that release can't compile, publish a
  cross-built bootstrap first, `scripts/release-bootstrap.sh -local`,
  then the release. If you skip this, fresh checkouts fail to build.

### Troubleshooting

| Symptom | Fix |
|---|---|
| `install.sh: no Gloss toolchain to build with` | Ensure `curl` or `wget` is installed and you can reach GitHub, or point `GLOSS_BOOTSTRAP` at a toolchain directory made with `scripts/bootstrap.sh` |
| `gloss` can't find the Gloss tree | Run the checkout's `bin/gloss` (or a link to it), or set `GLOSS_ROOT` to the checkout |
| Your installed toolchain can't build an older commit | Build with the release made around that commit (see the [releases page](https://github.com/sjwalker189/gloss-v2/releases)): `GLOSS_BOOTSTRAP=$(GLOSS_BOOTSTRAP_TAG=bootstrap-<date>-<commit> scripts/fetch-bootstrap.sh) scripts/install.sh` |
| Build changes don't show up in the editor | Run `scripts/install.sh` again, then restart the language server |

## License

Gloss began as a fork of the Go toolchain, and much of it is Go's code,
translated to Gloss: see [LICENSE](LICENSE).
