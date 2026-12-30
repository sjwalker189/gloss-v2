title: The names that an import gives
tab: Names of imports
chapter: 2.7
place: 2
need: Required. Imports with `.*` can wait: the library and the compiler have few of them.
search: Which names a Gloss file knows from its imports. The page gives the tables that are kept for a file, the steps for a plain import, one with a list of names and one with a star, what happens when two imports have the same name, why that is an error only where the name is used, and where the compiler is silent.

{{check resolvepage-binds}}
| Imports of a file | Name | Stands for |
| --- | --- | --- |
| `import std.toml.{Value};` | `Value` | `toml.Value` |
| `import std.toml.{Value};` | `toml` | the package `toml` |
| `import std.toml.*;` | `Value` | `toml.Value` |
| `import std.toml.*; import std.json.*;` | `Value` | one of two, `std.toml` and `std.json` |
| `import std.toml.*; import std.json.*; import std.json.{Value};` | `Value` | `json.Value` |
| `import std.toml.*; struct Value {}` | `Value` | nothing |

An import does two things. It says that this package needs another one, and it gives the file names for what is in it. The path is settled by now, and the compiled package has been [[read => 3.4]]: a [scope](../ref/carriers.md) with an object for each of its names. This page is about the second thing.

The names go into the scope of the *file*, not into that of the package. Another file of the package that uses `toml` has to import it as well. The scope of a file lies between that of the package and the bodies of its functions, so [[a name that is looked up => 2.2]] is looked for in the function, then among the imports, then in the package.

Four forms exist, and each gives the package's own name too:

| Written | Names |
| --- | --- |
| `import std.toml;` | `toml` |
| `import std.toml as t;` | `t`, and not `toml` |
| `import std.toml.{Value, parse};` | `toml`, `Value` and `parse` |
| `import std.toml.*;` | `toml`, and every `pub` name of the package |

`as` cannot be put after the last two. `as _` gives no name at all: the package is linked, and [[set up at the start => 2.16]], but nothing in the file can mention it.

## When two imports have one name

An import with a star brings names that the author of the file may not know of. If such a name were an error as soon as it met another, a new function in `std.json` could break a file that has never heard of it. So names from a star give way to all others, and two of them get in each other's way only where somebody uses the name.

What follows `say` in the steps is a row of the [table of messages](messages.md).

The steps keep five things for each file, all empty at first:

| Kept for the file `f` | What it is |
| --- | --- |
| `f.names` | the scope of the file: for each name its object |
| `f.star` | for each name that is in `f.names` because of a star, the path as it was written, `std.toml` |
| `f.ever` | all names that a star has given at some time, even if they were taken out again |
| `f.listed` | the names that stood in a list `.{ }` |
| `f.two` | for each name that two stars have, a text with both paths, `std.toml and std.json` |

```pseudo | The names of the imports of the file f.
imports(f):
    for each import i of f, in order:
        path <- its words with dots
        last <- the last word
        if path is std.strings or
                std.strconv, and this
                package is not below the
                library:
            say libraryOnly at last
            go on with the next import
        p <- the package that it means
        if there is none:
            say noPackage at last
            go on with the next import
        if p is unsafe:
            f.importsUnsafe <- true
            enter rawptr in f.names,
                unless it is there
        name <- the word after "as",
            or last
        if name is not "_":
            package(f, name, p,
                last, path)
        if i ends in ".*":
            star(f, p, path)
        for each word n of its list:
            listed(f, p, n, path)

package(f, name, p, last, path):
    old <- f.names[name]
    if old is not there,
            or name is in f.star:
        take name out of f.star
        f.names[name] <- the package p
    else if old is a package:
        if it is not p:
            say boundTwice at last
    else:
        say nameTaken at last

star(f, p, path):
    for each pub object o of p,
            with its name n:
        if n is in f.star:
            if f.star[n] is not path:
                f.two[n] <- f.star[n]
                    " and " path
                take n out of f.names
            -- n stays in f.star
        else if n is in f.two, f.listed
                or f.names:
            do nothing
        else:
            f.names[n] <- o
            f.star[n] <- path
            put n in f.ever

listed(f, p, n, path):
    o <- the object n of p
    if there is none:
        say noSuch at n
        return
    if o is not pub:
        say privateName at n
    if n is in f.star:
        take n out of f.star
            and out of f.names
    take n out of f.two
    put n in f.listed
    if n is not in f.names:
        f.names[n] <- o
```

"Below the library" are [the base layer](../ref/path-rules.md#kinds-of-packages), `gloss/sys` and what is under it. The library has two packages of its own in `gloss/std/internal`, and no other uses the short names.

The object is that of the other package itself, and not a copy. So `Value` and `toml.Value` are one type.

`rawptr` is the type of an address of anything. It is no name of the language: a file has it only if it imports `std.unsafe`.

The importer finds a function, a constant or a variable by its name with a small first letter too, because of [how names are spelled in the export data](../ref/carriers.md#how-a-name-is-spelled). `import std.math.{pi}` therefore finds `Pi`, says `spelled`, and enters the object under `pi`, so that its uses bring no more messages. A star enters both spellings: after `import std.math.*` the name `e` leads to `E`, and the message is `otherCase`. The `Text` of `std.ui.tui` and the `text` of `std.ui.html` even count as one name of two stars, which is wrong. If your export data has each name once, as it is declared, you need none of this.

### The package's own names win over a star

What the package declares is known only when all files have been read. After that, and [before any type is looked at](order.md#the-order), one more step is needed:

```pseudo | When all declarations of the package are entered.
ownNames():
    for each file f, each n in f.ever:
        if the package declares n:
            take n out of f.names
```

`f.ever` is used here where `f.star` would be better. If a name has come by a star first and by a list later, the package's own wins over the list too, which it does not do otherwise.

### Where the error is said

When a name in this file is looked up and nothing is found in any scope, the checker looks into `f.two` before it says `undefined`. If the name is there, it says `ofTwo`, with both paths.

{{check resolvepage-gives}}
| A file | What is said |
| --- | --- |
| `import std.toml.*; import std.json.*;` | accepted |
| `import std.toml.*; import std.json.*; fn f(v: Value) {}` | `Value is exported by both std.toml and std.json: import it by name, as in import a.b.{Value}` |
| `import std.toml.*; import std.json.*; struct Value {} fn f(v: Value) {}` | accepted |
| `import std.toml.*; import std.toml.*; fn f(v: Value) {}` | accepted |
| `import std.sync; import std.runtime.sync;` | `sync imported twice: std.runtime.sync has the last segment of another import; give one of them as name` |
| `import std.sync; import std.sync.{Atomic};` | accepted |
| `import std.math.{max}; import std.text as max;` | `max imported twice` |
| `import std.text as max; import std.math.*;` | accepted |

## What the compiler does wrong

Three collisions are silent, and a rebuild should report them.

- **Two lists with one name.** In `import std.slices.{max}; import std.math.{max};` the first wins. `listed` should ask whether the name is in `f.listed` with another object.
- **A name of two stars that the language has as well.** `slices` and `math` both have a `max`. After `import std.slices.*; import std.math.*;` neither is in `f.names`, so the lookup goes on outwards and finds the function of the language. It is found, and `f.two` is never asked. The question to `f.two` belongs in the lookup, at the scope of the file.
- **An import and a declaration of the package.** After `import std.math;` a function `math` of the package cannot be called in this file, for the scope of the file is asked first. Nothing says so.

{{check resolvepage-binds}}
| Imports of a file | Name | Stands for |
| --- | --- | --- |
| `import std.slices.{max}; import std.math.{max};` | `max` | `slices.max` |
| `import std.slices.*; import std.math.*;` | `max` | one of two, `std.slices` and `std.math` |
| `import std.slices.*;` | `max` | `slices.max` |
| `import std.math; fn math() {}` | `math` | the package `math` |

## Cost, and what to leave out

Reading a package's names costs time, and `std.math` has hundreds. So [its objects are made when they are asked for](../ref/carriers.md), and an import without a star asks for few. A star asks for all, which is one more reason to write few of them.

A first version can do with `package` and `listed`. Then `f.star`, `f.ever` and `f.two` are not needed, and `f.listed` neither.

## How to test your own

Give the compiler a file with your imports and a function `fn f(x: N) {}` for a type `N`, or `fn f() { n; }` for anything else. What it says of the use tells you what the name stands for. The site's check makes some thousand packages with imports from nine packages of the library, among which `Value`, `Error` and `Mixed` occur several times, and compares all tables of each file.
