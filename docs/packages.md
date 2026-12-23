# Projects and packages

A project is a directory with a `gloss.toml`. It names the project and
lists the other projects it uses: from a git repository or from a
directory. There is no registry, and git does the fetching, with your
own keys and passwords.

```sh
gloss new acme/hello        # a program, in ./hello
gloss new -lib acme/ui      # a library for other projects, in ./ui
```

`gloss new acme/hello` writes:

```
hello/
	gloss.toml
	lib/
		hello.gl         the library: package acme/hello
		hello_test.gl
	bin/
		main.gl          the program hello, which imports lib/: import hello;
	.gitignore
```

`gloss new -lib` writes the same without `bin/`.

```toml
[package]
name = "acme/hello"
version = "0.1.0"

[dependencies]
```

A program without a `gloss.toml` still builds, as before. It only needs
one to use other projects.

## Names

A project's name is `owner/name`, in lower-case letters, digits, `_` and
`-`. The `name` part names the package in code, so it starts with a
letter and has no `-`. The owner can't be the first part of a standard
package's path (`fmt`, `gloss`, `text`, ...) or `std`, so `import acme.ui`
never means a standard package. Use your organisation's name or your
own as the owner.

## Layout

A project keeps its library in `lib/` and its programs in `bin/`:

- **`lib/`** is what other projects can import. `lib/` itself is the
  package with the project's name, and each directory below it is a
  package named by its path: in a project `acme/ui`, `lib/` is `acme/ui`
  (named `ui` in code) and `lib/forms/` is `acme/ui/forms` (named
  `forms`).
- **`bin/`** holds the programs. `bin/` itself is the program named as
  the project (`ui`), and each directory below it is a program named as
  the directory (`bin/migrate/` is `migrate`). Nothing imports them.
- Any other directory, such as `examples/` or `tools/`, holds packages of
  the project that nothing imports by name.

Every package of the project imports `lib/` by the project's name
without its owner: in `acme/ui`, `import ui;` from `bin/main.gl` is
`lib/`, and `import ui.forms;` is `lib/forms`. A package of `lib/` imports only `lib/`'s packages,
so the library never depends on the programs.

In the project's directory, with no packages named:

| Command | Means |
|---|---|
| `gloss run` | the program in `bin/`, if there is one; otherwise name it: `gloss run ./bin/migrate` |
| `gloss build`, `gloss install` | every program in `bin/`. `build` writes them to the project's directory |
| `gloss test`, `gloss list` | every package of the project (`./...`) |

## Dependencies

```toml
[dependencies]
"acme/ui" = { git = "https://example.com/acme/ui.git", tag = "v1.2.0" }
"acme/markdown" = { git = "git@example.com:docs/markdown.git", branch = "main" }
"acme/shared" = { path = "../shared" }
```

For `git`, give a `tag`, a `branch` or a `rev` (a commit's hexadecimal
name, or the start of it), or none of them for the default branch. The
URL is `https://`, `ssh://` or `user@host:path`; your own project can
also name `http://`, `git://`, `file://` and a directory by its whole
path (see [Trust](#trust)). A `path` is relative to the `gloss.toml`
that has it. The name on the left must be the `name` in the package's
own `gloss.toml`. The repository's `gloss.toml` is at its root (or, in a
repository that is a [workspace](#workspaces), a member's is in the
member's directory).

A program imports them by owner and name, with the import syntax it
uses for everything else:

```gloss
import std.fmt;

import acme.ui;
import acme.ui.forms;

import server;

fn main() {
	fmt.println(ui.button("Save"), forms.field("name"));
	server.start();
}
```

- The files of a project import each other by their path from the
  project's root, the directory of its `gloss.toml` (`import server;`,
  `import tools.gen;`), and its `lib/` by the project's name
  (`import ui.forms;`). They mean the same in the project itself as in
  a program that uses it.
- A project can import only the packages in its own `[dependencies]`,
  not the ones those packages use. Each package can do the same, and
  never sees the packages of the program that uses it.
- Only `lib/` can be imported, less the packages the project lists as
  private (see below).
- What isn't `pub` stays private to its package.

## Private packages

A library lists the packages of `lib/` that only its own packages may
import:

```toml
[package]
name = "acme/ui"
private = ["render", "codec/tables"]
```

`"render"` is `lib/render`, and the packages below it are private too.
Any package of `acme/ui` can import `acme/ui/render`, but another
project's `import acme.ui.render;` is an error. Each entry must be a
directory of `lib/`.

This takes the place of Go's `internal` directories: in a project,
`internal` is a name like any other. (The standard library's own
`gloss/std/internal` packages are still closed to programs.)

## Versions

`gloss.lock` holds the exact commit of each package from git, including
the ones that your dependencies use. Keep it in git, and everyone who
builds the project gets the same code. It changes only when
`[dependencies]` does, or with

```sh
gloss update                # all packages from git
gloss update acme/ui        # one of them
```

which looks up what each tag or branch names now.

A program has one version of each package. If two packages ask for
different versions of a third, that's an error until the project lists
the third one in its own `[dependencies]`: the project's choice counts
for all. So you can try a change to a package that others use by
listing it with `path` in place of `git`.

The `gloss.lock` files of dependencies are ignored. Only the project
being built has its versions chosen.

## Workspaces

A workspace is several projects that are built together: one
`gloss.lock`, and one version of each package, for all of them. Its root
is a `gloss.toml` with a `[workspace]`:

```toml
[workspace]
members = ["std", "tools/*"]
exclude = ["tools/old"]
```

```
gloss.toml           the workspace's root
gloss.lock           the one lock file
std/
	gloss.toml       the member acme/std
	lib/
tools/
	gen/
		gloss.toml   the member acme/gen
		bin/
```

- **`members`** lists the directories of the member projects, by their
  path from the root. A `*` stands for one directory's name, or part of
  it: `"tools/*"` is each directory of `tools/` that has a `gloss.toml`.
- **`exclude`** lists directories that are not in the workspace, with
  everything below them. Under a root that is no project itself, what
  is in them is in no project: a program there builds as one without a
  `gloss.toml` does (examples, say, or documentation with programs in
  it).
- A project below the root that a member uses by `path` is a member
  too, without being listed.

The root can be a project itself, with a `[package]` beside its
`[workspace]`, or have only the `[workspace]`. With only that, it has no
`[dependencies]` of its own and no packages that import other projects.

A project finds its workspace in the directories above it: the nearest
`gloss.toml` with a `[workspace]` that doesn't exclude it. A member
elsewhere names the root:

```toml
[package]
name = "acme/shared"
workspace = "../main"       # and ../main lists it: members = ["../shared"]
```

A project below a workspace's root that isn't a member is an error, and
the error says what to write: add it to `members`, or to `exclude`. A
member can't have a `[workspace]` of its own, or a `gloss.lock`: the
root's is the only one, and `gloss deps` and `gloss update` in any
member write that one.

### What members share

```toml
# gloss.toml of the root
[workspace]
members = ["std", "app"]

[workspace.package]
version = "1.4.0"
license = "MIT"

[workspace.dependencies]
"acme/ui" = { git = "https://example.com/acme/ui.git", tag = "v1.2.0" }
```

```toml
# app/gloss.toml
[package]
name = "acme/app"
version.workspace = true
license.workspace = true

[dependencies]
"acme/ui" = { workspace = true }
"acme/std" = { workspace = true }
```

- `version`, `description` and `license` can be taken from
  `[workspace.package]` with `.workspace = true`.
- A dependency with `{ workspace = true }` is the one of that name in
  `[workspace.dependencies]`, where a `path` is from the root. If the
  name isn't there, it is the member of that name: `"acme/std"` above
  is the project in `std/`. A member can also name another by its
  `path`, as any project can.
- `[workspace.dependencies]` only says where packages come from. A
  member uses a package by listing it in its own `[dependencies]`.

The members have one version of each package between them. What a
member lists counts for the packages they use, as a project's own
`[dependencies]` do. Two members that list different versions of one
package are an error: list it once in `[workspace.dependencies]` and
write `{ workspace = true }` in both.

### Commands in a workspace

In a member's directory the commands mean that member, as in any
project. In the root, with no packages named:

| The root | `gloss build`, `test`, `fmt`, `list`, `install` mean |
|---|---|
| has only `[workspace]` | every member |
| is a project too | that project, as without the `[workspace]` |
| lists `default-members = ["app"]` | those members |

In the root or in any member:

```sh
gloss test -p acme/std          # one member
gloss build -p std -p gen       # the name without its owner, if one member has it
gloss test --workspace          # every member
```

`gloss build` writes each program to its own member's directory. For a
member without programs it builds the library, so the build says what is
wrong with it. `gloss run` and `gloss watch` in the root need a `-p`
unless the members have one program between them. `gloss clean` removes
the build cache, which all projects share.

`gloss new` in a workspace's root makes the project a member: it adds
the directory to `members` unless a `*` there has it already.

A repository that is a workspace gives its members by name: a project
that lists `"acme/gen" = { git = "..." }` gets the member named
`acme/gen`, wherever it is in the repository.

## The commands

| Command | Does |
|---|---|
| `gloss new [-lib] owner/name [dir]` | makes a project |
| `gloss deps` | fetches the project's packages, writes `gloss.lock`, lists them |
| `gloss update [names]` | moves packages from git to what their tag or branch names now |
| `gloss build`, `run`, `test`, `install`, `watch` | fetch what is missing, then build |
| `gloss list`, `gloss lsp` | never fetch: they say to run `gloss deps` |
| `-p owner/name`, `--workspace` | with `build`, `run`, `test`, `fmt`, `list`, `install`, `watch`: choose members of a workspace |

`gloss test ./...` tests the project's own packages. It stops at a
directory with a `gloss.toml` of its own, which is another project.

## Making a library

`gloss new -lib acme/ui` makes a project without a `main`. `gloss test`
works in it as in any other. To publish a version, push a tag:

```sh
git tag v1.0.0
git push origin v1.0.0
```

Programs that use a package don't run its tests.

## The cache

Packages from git are kept in `$GLOSS_PACKAGES`, or `gloss-packages` in
your cache directory (`~/Library/Caches` on macOS, `~/.cache` on
Linux). Each project uses the same cache:

- `repos/` holds a bare clone of each repository.
- `src/owner/name/commit/` holds the files of each commit that a project
  uses.

You can delete it at any time. `gloss clean` removes the build cache
(compiled packages, `gloss env GLOSS_CACHE`), not this one. The build
cache trims itself: once a day a command that builds removes what no
build has used for five days (`GLOSS_CACHE_TRIM` sets the days, or
`off`), and `gloss clean -trim` does that now. The package cache is
never trimmed.

## Trust

Building a project reads the `gloss.toml` of every package it uses, and
fetches what they list in turn. Those files are other people's, and
`gloss` treats them so.

**What you trust.** The code of the packages you list, and of the
packages they list, becomes part of your program: read it as you would
any dependency. `gloss` runs none of it to fetch or build (there are no
build scripts or hooks), and `gloss.lock` holds the commit of each
package, which names its contents exactly, so the code you read is the
code everyone builds until `gloss update` moves it. Your own
`gloss.toml`, your environment and your git configuration are yours:
`gloss` does what they say.

**What a package's `gloss.toml` can do.** Name packages, and nothing
else:

- A package from git names other packages by `https://`, `ssh://` or
  `user@host:path` only. It can't name `file://` or a directory of your
  machine, so it can't have a repository of yours cloned into its
  build; nor `http://` or `git://`, which anyone on the network can
  answer for.
- Its `path` dependencies stay inside its own repository, and so do
  those of the packages it has by `path`.
- The URL, tag, branch and rev of every `gloss.toml`, yours included,
  are checked before git sees them: a URL can't start with `-`, name a
  host that does, hold spaces or control characters, or be one of git's
  transports that run a program (`ext::`); a tag or a branch has
  letters, digits and `. - _ / + @` only; a rev is hexadecimal. `gloss`
  runs git without a shell, puts `--` before the URL, and limits git to
  the https, ssh, http, git and file transports
  (`GIT_ALLOW_PROTOCOL`, unless you set it yourself).
- A package's name is `owner/name` in lower-case letters, digits, `_`
  and `-`: never a path. Two names can't differ only by case.
- A `gloss.toml` or `gloss.lock` of more than 1 MiB is an error.

**What a package's files can do.** Be read by the compiler, from the
package's directory in the cache. Before the files of a commit are
written there, `gloss` refuses a commit with a file named `..` or
`.git`, with two names that differ only by case, or with a symbolic
link that leads up (`..`) or to a whole path (`/etc/...`): links to the
package's own files, below where the link is, are fine.

**What isn't checked.** `gloss` doesn't verify signatures, and trusts
the server to serve the repository you named: use `https://` or
`ssh://` URLs, and keep `gloss.lock` in git. The commit in `gloss.lock`
protects you from a tag that moves; it does not vouch for the code at
that commit. The package cache is your own directory, and what is in
it is used as it is: nothing re-checks the files of a commit already
there.

A URL that needs a password typed fails, since `gloss` never prompts:
use an ssh key or a credential helper. To use a mirror, or to work
without the network, tell git, which rewrites the URLs for every
package however deep:

```sh
git config --global url."file:///srv/mirror/".insteadOf "https://example.com/"
```
