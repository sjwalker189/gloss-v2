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

An import does two things. It says that this package needs another one, and it gives the file names for what is in it. The path is settled by now, and the compiled package has been [[read => 3.4]]: a [[scope]] with an object for each of its names. This page is about the second thing.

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

What follows `say` in the steps is a row of the [table of messages](../ref/declaration-messages.md).

The steps keep three things for each file, all empty at first:

| Kept for the file `f` | What it is |
| --- | --- |
| `f.names` | the scope of the file: for each name its object |
| `f.star` | for each name that a star gave first, and no list and no package has taken since: the path of that star as it was written, `std.toml` |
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
    for each pub object o of p, with the
            name n it is declared
            with:
        if n is in f.star:
            if f.star[n] is not path:
                f.two[n] <- f.star[n]
                    " and " path
                take n out of f.names
            -- n stays in f.star
        else if n is in f.names:
            do nothing
        else:
            f.names[n] <- o
            f.star[n] <- path

listed(f, p, n, path):
    o <- the object n of p
    if there is none:
        o <- the pub function, constant or
            variable of p that is n but
            for the case of the first
            letter
        if there is none:
            say noSuch at n
            return
        if not toolchains(n, p):
            say spelled at n
    if o is not pub:
        say privateName at n
    if toolchains(n, p):
        say toolchainName at n
    if n is in f.star:
        take n out of f.star
            and out of f.names
    take n out of f.two
    if n is not in f.names:
        f.names[n] <- o
    else if f.names[n] is not o:
        say listedTwice at n

toolchains(n, p):
    return n begins with "Gloss_",
        and p is a package of the
            toolchain,
        and this package is none
```

The prelude and the library have some names that are `pub` only because the compiler and their other packages use them: `Gloss_str`, or `Gloss_Test` in `std.testing`. A program may not use one, wherever it is found, and may declare a `Gloss_mine` of its own. The program that `gloss test` writes may, and so may what [foreign blocks](../errors/foreign.md) are turned into.

`last` and `n` are tokens, and the message stands at the first byte of the token.

"Below the library" are [the base layer](../ref/path-rules.md#kinds-of-packages), `gloss/sys` and what is under it. The library has two packages of its own in `gloss/std/internal`, and no other uses the short names.

The object is that of the other package itself, and not a copy. So `Value` and `toml.Value` are one type.

**With the name it is declared with.** In the export data what is no type stands under both spellings, `E` and `e` for the constant `E` of `std.math`. A star enters the first alone. Otherwise the function `text` of `std.ui.html` would clash with the type `Text` of `std.ui.tui`. For a name that is not found the message says `otherCase` if one of the stars of the file would have it with the first letter in the other case: "write E, not e".

`rawptr` is the type of an address of anything. It is no name of the language: a file has it only if it imports `std.unsafe`.

`import std.math.{pi}` finds `Pi`, says `spelled`, and enters the object as `pi`, so that its uses bring no more messages. The compiler finds it because of [how names are spelled in the export data](../ref/carriers.md#how-a-name-is-spelled): what is no type is there under both spellings. If your export data has each name once, as it is declared, you may as well say `noSuch`.

### The package's own names win over a star

What the package declares is known only when all files have been read. After that, and [before any type is looked at](order.md#the-order), one more step is needed:

```pseudo | When all declarations of the package are entered.
ownNames():
    for each file f, each n in f.star:
        if the package declares n:
            take n out of f.names
```

A name that came by a star first and then by a list is no longer in `f.star`, and stays.

### Every other name of an import has to be its own

The scope of the file is asked before that of the package. So after `import std.math;` a function `math` of the package could not be called in this file, and a reader of either would take the one for the other. That is refused, at the import, whichever file the declaration is in:

```pseudo | After ownNames, for each file f.
hiding(f):
    for each import of f:
        name <- the word after "as", or
            the last of its path
        if hidden(f, name):
            say hidesOwn there
        for each word n of its list:
            if hidden(f, n):
                say hidesOwnName at n

hidden(f, n):
    return the package declares n,
        and n is in f.names
```

### Where the error is said

When a name in this file is looked up, [[the scopes are asked from the inside to the outside => 2.2]]: those of the function, that of the file, that of the package. If the name was in none of them, and it is in `f.two`, the search ends there, before the prelude and the language are asked. The name means nothing, and the message is `ofTwo`, with both paths, in the place of `undefined`.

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
| `import std.slices.{max}; import std.math.{max};` | `max imported twice: leave it out here, and write math.max` |
| `import std.slices.*; import std.math.*; fn f(x: max) {}` | `max is exported by both std.slices and std.math: import it by name, as in import a.b.{max}` |
| `import std.ui.tui.*; import std.ui.html.*; fn f(x: Text) {}` | accepted |
| `import std.math.*; fn f(x: e) {}` | `write E, not e: a name is written as it is declared` |
| `import std.math; fn math() {}` | `math is the name of a declaration of this package, which the import hides: write import std.math as another name` |
| `import std.math.{max}; fn max() {}` | `max is the name of a declaration of this package, which the import hides: leave it out here, and write math.max` |
| `import std.math.*; fn max() {}` | accepted |
| `import std.testing; import std.prelude.{Gloss_str}; fn f(t: testing.Gloss_Test) {}` | `Gloss_str is not for programs: a name that starts with Gloss_ is the toolchain's own` `Gloss_Test is not for programs: a name that starts with Gloss_ is the toolchain's own` |

A variable in a function may have the name of a package that the file imports. The compiler gives a warning for it.

{{check resolvepage-binds}}
| Imports of a file | Name | Stands for |
| --- | --- | --- |
| `import std.slices.*; import std.math.*;` | `max` | one of two, `std.slices` and `std.math` |
| `import std.slices.*;` | `max` | `slices.max` |
| `import std.math as m;` | `m` | the package `math` |

## Cost, and what to leave out

Reading a package's names costs time, and `std.math` has nearly ninety. So [[its objects are made when they are asked for => 2.2]], and an import without a star asks for few. A star asks for all, which is one more reason to write few of them.

A first version can do with `package` and `listed`. Then `f.star` and `f.two` are not needed.

## How to test your own

Give the compiler a file with your imports and a function `fn f(x: N) {}` for a type `N`, or `fn f() { n; }` for anything else. What it says of the use tells you what the name stands for. The site's check makes some thousand packages with imports from nine packages of the library, among which `Value`, `Error` and `Mixed` occur several times, and compares all tables of each file.
