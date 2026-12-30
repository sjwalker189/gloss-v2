title: From an import to a package
tab: Import paths
chapter: 2.7
place: 1
need: Required. Projects and dependencies can wait until you compile more than one program.
search: How Gloss finds the package that a dotted import means. The page gives the three steps from the words of the import to an import path, how the project of a file is found, which path a directory has, which imports are refused, and how the build command tells the compiler where the compiled package is.

{{check resolveplaces-table}}
| In | Written | The package's path |
| --- | --- | --- |
| `app/bin` | `std.fmt` | `gloss/std/fmt` |
| `app/bin` | `app.forms` | `acme/app/forms` |
| `app/bin` | `blue.kit.deep` | `blue/kit/deep` |
| `app/bin` | `tools.gen` | `_/.../app/tools/gen` |
| `prog` | `syntax.tree` | `_/.../prog/syntax/tree` |

All five are written alike: words with dots between them. The first is a package of the library. The second is one of the project that the file is in, `acme/app`, and the third belongs to another project. The last two are plain directories. The import does not say which of the four it is, so somebody has to decide it.

What comes out is an [[import path]], a text such as `gloss/std/fmt` that names one package and no other. Everything after this page uses it: the names of symbols begin with it, and two types of the name `Shape` are different if their packages have different paths.

This chapter goes from the text of a file to its declarations. This page is about paths, [the next](names.md) about the names that an import gives. Then come [the names that a package declares](order.md), [types as they are written](written.md) and [what each declaration makes](heads.md). [All messages](../ref/declaration-messages.md) are in tables of their own, and so are [the places where the compiler is wrong](../ref/declaration-faults.md).

## The directories of the example

```text
app/gloss.toml   name = "acme/app"
                 "blue/kit" is a dependency
app/lib/         app/lib/forms/
app/bin/         app/tools/gen/
kit/gloss.toml   name = "blue/kit"
kit/lib/         kit/lib/deep/
prog/            no gloss.toml
prog/syntax/     prog/syntax/tree/
```

A package is a directory with files that end in `.gl`. A **project** is a directory with a file `gloss.toml`, which has a name, `owner/name`, and lists the other projects that this one uses, its **dependencies**. The packages under `lib/` are what a project offers to others. `prog` is a program without such a file. The chapters on [[finding the source => B.1]] and on [[projects => B.5]] have the rest of this. Here the project of a file is these three things:

| Part | What it is |
| --- | --- |
| `root` | a directory, as an absolute path |
| `name` | `owner/name`, or nothing if there is no `gloss.toml` |
| `deps` | the names of the dependencies |

```pseudo | The project of the files in the directory dir.
project(dir):
    d <- dir
    loop:
        if d has a file gloss.toml:
            return (d, the name in it, the
                names of its dependencies)
        if d is "/": leave the loop
        d <- the directory above d
    -- a program without gloss.toml
    d <- dir
    while the directory above d has
            a file that ends in .gl:
        d <- the directory above d
    return (d, nothing, no names)
```

So a program without `gloss.toml` begins at the highest directory that still has Gloss files, if every directory between has some too. For a file in `prog/syntax/tree` that is `prog`. An import in this file is read as if it stood in `prog/main.gl`, and that is the purpose: `import syntax.tree` means one thing in the whole program.

## Three steps

```pseudo | The import path of the package that words, the parts of the dotted path, mean to a file in dir. from is the import path of the package that this file belongs to.
packageOf(words, dir, from):
    p <- written(words)
    if p begins with "@/":
        p <- place(words, dir)
        if p is a directory:
            return pathOf(p)
    return standard(p, from)
```

### Step 1: what the words say by themselves

```pseudo | The path that follows from the words alone.
written(words):
    all <- words, joined with "/"
    if words[0] is not "std",
            or it is the only one:
        return "@/" all
    rest <- all without "std/"
    if words[1] is ui, sys or prelude:
        return "gloss/" rest
    return rest
```

{{check resolveplaces-written}}
| Written | What step 1 gives |
| --- | --- |
| `std.fmt` | `fmt` |
| `std.crypto.sha256` | `crypto/sha256` |
| `std.ui.html` | `gloss/ui/html` |
| `std.sys.os` | `gloss/sys/os` |
| `std.prelude` | `gloss/prelude` |
| `std.unsafe` | `unsafe` |
| `std` | `@/std` |
| `app.forms` | `@/app/forms` |

Only this step is the same for every file. The parser's [view of an import](../ref/node-views.md) does it, and so an import is known by this path wherever no more is needed. The `@/` marks a path that cannot be understood without the project.

The library's paths have no `std` in them because they are older than the dotted form. `std.core`, which was the prelude's name for a while, is refused with a message that names `std.prelude`.

### Step 2: what a project says

```pseudo | What a path that does not begin with std means to a file in dir: the import path of a package, or a directory.
place(words, dir):
    (root, name, deps) <- project(dir)
    all <- words, joined with "/"
    if name is there:
        (owner, short) <- name, cut at "/"
        if words[0] = short:
            below <- all without short
            if owner is "gloss":
                return treePath(
                    root "/lib" below)
            return name below
    for each d of deps:
        if the owner of d is words[0]:
            return all
    return the directory root "/" all
```

The project's own library goes by the *second* half of its name, and a dependency by the first. In `acme/app` the library is `app`, while in another project it is `acme.app`. This is why the first word has two meanings here, and their order matters: if a project `acme/blue` has the dependency `blue/kit`, then `import blue.kit` means its own `lib/kit`. The compiler is silent about it.

A directory comes last. `import server;` finds the directory `server` of the project only if neither the library nor a dependency has this first word. `treePath` is for [Gloss's own projects](#the-tree-s-directories).

A directory has an import path as well, for another package may ask for it by another way:

```pseudo | The import path of the package in the directory d.
pathOf(d):
    if d is in Gloss's own tree:
        return treePath(d)
    (root, name, deps) <- project(d)
    if name is there, and d is root "/lib"
            or below it:
        return name, and what follows
            root "/lib" in d
    return "_" d
```

`_/home/ann/prog/syntax` is such a path: `_`, and the absolute name of the directory. No import can be written that gives it directly, so it never clashes with another.

### Step 3: which package of the library

Two packages can have one short path. `sync` is the package of the runtime that the scheduler uses, and `gloss/std/sync` the one of the library, which is made from it.

```pseudo | The package that p, a path without "@/", is for the package from.
standard(p, from):
    if p is "unsafe", or begins with
            "gloss/": return p
    if p begins with "runtime/", and the
            next part is neither "cgo"
            nor "secret":
        return p without "runtime/"
    if p is "testing", and from is not
            of the base layer:
        return "gloss/std/testing"
    if from is gloss/prelude, gloss/sys,
            below that, or of the base
            layer:
        return p
    if there is a package "gloss/std/" p:
        return "gloss/std/" p
    return p
```

Whether a package is of the [[base layer]] is [a question to its path](../ref/path-rules.md#kinds-of-packages). `std.runtime.sync` always means the runtime's `sync`, whoever writes it. For a program `std.sync` is the library's. The packages below the library cannot use the library, which is built on them, and for them `std.sync` is the runtime's too. `std.syscall` is one that has nothing in the library, so the last line gives `syscall`.

{{check resolveplaces-table}}
| In | Written | The package's path |
| --- | --- | --- |
| `prog` | `std.sync` | `gloss/std/sync` |
| `prog` | `std.runtime.sync` | `sync` |
| `prog` | `std.runtime` | `runtime` |
| `prog` | `std.syscall` | `syscall` |
| `prog` | `std.ui.html` | `gloss/ui/html` |
| `prog/syntax` | `syntax.tree` | `_/.../prog/syntax/tree` |
| `app/bin` | `app` | `acme/app` |
| `app/lib` | `app.forms` | `acme/app/forms` |
| `app/tools/gen` | `blue.kit` | `blue/kit` |
| `kit/lib` | `kit.deep` | `blue/kit/deep` |

## What is refused

A path always comes out of the three steps. Whether there is a package is another question. The build command reads the imports of every file before anything is compiled, and refuses these:

- a path without files: "cannot find package";
- `blue.other`, if only `blue/kit` is a dependency. The owner has decided what the import means, and the project has to be in the list as well;
- in a package under `lib/`, a directory outside of it. What a project offers to others cannot stand on what it does not;
- a path with `internal` as one of its parts, unless `from` begins with what stands before that part. `gloss/std/internal/strings` can be imported by `gloss/std/text` and not by a program. Gloss's own tree has no such limit;
- a circle of packages. `a` cannot import `b` if `b`, by way of others or not, imports `a`.

The checker, which comes after it, refuses `std.strings` and `std.strconv` itself. They are the library's own, and `std.text` has what they do.

## Who takes the steps

The compiler gets one package at a time, and never looks for a file by itself. The build command takes the steps for each import and writes the results in a file, the [[import configuration]]:

```text
importmap fmt=gloss/std/fmt
importmap @/app/forms=acme/app/forms
packagefile gloss/std/fmt=/cache/7f/7f3a...-d
packagefile acme/app/forms=/cache/02/02b8...-d
```

To the left of an `importmap` is what step 1 gives, and to the right what comes out at the end. The line is there only if the two differ. `packagefile` says where the compiled package is. So a compiler needs only step 1 and this file. The order is that of [[the build => B.2]].

```run | What the build has found for the running program.
gloss list -f '{{.ImportMap}}' main.gl
```

```output
[fmt=gloss/std/fmt]
```

The compiler of Gloss does more than it must. It takes step 3 itself for a path of the library, and asks for `gloss/std/fmt` directly. That is from a time when it was also started without a build command, and an editor does it so today. If you do the same, the two have to agree: an import that the build reads as one package and the checker as another gives types that are nearly the same, and messages that nobody understands.

## The tree's directories

The packages of Gloss itself are in a few projects, whose owner is `gloss`. Their import paths are older than these directories, so they do not follow `pathOf`. `treePath` is this table. A row with `fmt`, `os`, `html`, `types`, `gloss` or `sync` stands for whatever is at this place in both columns, with all that follows:

{{check resolveplaces-tree}}
| Directory in the tree | Import path |
| --- | --- |
| `std/lib/fmt` | `gloss/std/fmt` |
| `prelude/lib` | `gloss/prelude` |
| `sys/lib/os` | `gloss/sys/os` |
| `ui/lib/html` | `gloss/ui/html` |
| `compiler/lib/types` | `cmd/glossc/types` |
| `compiler/bin/glossc` | `cmd/glossc` |
| `compiler/bin/gloss` | `cmd/glossc/gloss` |
| `runtime/lib` | `runtime` |
| `runtime/lib/cgo`, `runtime/lib/secret` | `runtime/cgo`, `runtime/secret` |
| `runtime/lib/sync` | `sync` |

`import compiler.types;` in a file under `compiler/` is the project's own library. `place` returns `cmd/glossc/types`, and `standard` leaves it as it is.

## What goes wrong otherwise

- **The path is read from the file's own directory.** `import syntax.tree` would mean `syntax/syntax/tree` in a file of `syntax`, and one import would have several meanings in one program.
- **A directory is asked for before the dependencies.** Then making a directory `blue` in your project changes what `import blue.kit` means in files that nobody has touched. With the order above it does not. Making a directory in your *library* still does nothing to others, because they reach it by the full name.
- **The import path is taken to be the last word.** Two packages `forms` are then one, and their types are mixed.

## How to test your own

`gloss list` shows the end of it for each package, and is what the site's check asks:

```text
gloss list -f '{{.ImportPath}} {{.ImportMap}}' ./...
```

The check takes the steps of this page for all imports of the library, the toolchain and the runtime. It also makes two dozen sets of three projects, in which owners, projects and directories have only three names between them, and compares every import.
