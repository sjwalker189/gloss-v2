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
	main.gl
	main_test.gl
	.gitignore
```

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
package's path (`fmt`, `gloss`, `text`, ...), so `import "acme/ui"`
never means a standard package. Use your organisation's name or your
own as the owner.

The packages of a project are the directories below its `gloss.toml`.
Each is named by the project's name and its directory below the
`gloss.toml`. The package in the `gloss.toml`'s own directory has the
project's name. A project `acme/ui` with these files

```
ui/
	gloss.toml
	ui.gl
	forms/
		field.gl
```

has the packages `acme/ui`, named `ui` in code, and `acme/ui/forms`,
named `forms`.

## Dependencies

```toml
[dependencies]
"acme/ui" = { git = "https://example.com/acme/ui.git", tag = "v1.2.0" }
"acme/markdown" = { git = "git@example.com:docs/markdown.git", branch = "main" }
"acme/shared" = { path = "../shared" }
```

For `git`, give a `tag`, a `branch` or a `rev` (a commit), or none of
them for the default branch. A `path` is relative to the `gloss.toml`
that has it. The name on the left must be the `name` in the package's
own `gloss.toml`. The repository's `gloss.toml` is at its root.

A program imports them by name, with the import syntax it uses for
everything else:

```gloss
import "fmt";
import "acme/ui";
import "acme/ui/forms";
import "./server";

fn main() {
	fmt.println(ui.button("Save"), forms.field("name"));
	server.start();
}
```

- The files of a project import each other by relative path, as any
  program's do (`import "./forms"`). They mean the same in the project
  itself as in a program that uses it.
- A project can import only the packages in its own `[dependencies]`,
  not the ones those packages use. Each package can do the same, and
  never sees the packages of the program that uses it.
- `internal` works as for the standard library: `acme/ui/internal/x`
  can be imported only by the packages of `acme/ui`.
- What isn't `pub` stays private to its package.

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

## The commands

| Command | Does |
|---|---|
| `gloss new [-lib] owner/name [dir]` | makes a project |
| `gloss deps` | fetches the project's packages, writes `gloss.lock`, lists them |
| `gloss update [names]` | moves packages from git to what their tag or branch names now |
| `gloss build`, `run`, `test`, `install`, `watch` | fetch what is missing, then build |
| `gloss list`, `gloss lsp` | never fetch: they say to run `gloss deps` |

`gloss test ./...` tests the project's own packages. It stops at a
directory with a `gloss.toml` of its own, which is another project.

## Making a library

`gloss new -lib acme/ui` makes a project without a `main`. `gloss test`
works in it as in any other. To publish a version, push a tag:

```sh
git tag v1.0.0
git push origin v1.0.0
```

A `path` dependency of a package from git must stay inside that
package's repository. Programs that use a package don't run its tests.

## The cache

Packages from git are kept in `$GLOSSPACKAGES`, or `gloss-packages` in
your cache directory (`~/Library/Caches` on macOS, `~/.cache` on
Linux). Each project uses the same cache:

- `repos/` holds a bare clone of each repository.
- `src/owner/name/commit/` holds the files of each commit that a project
  uses.

You can delete it at any time. `gloss clean` removes the build cache,
not this one.
