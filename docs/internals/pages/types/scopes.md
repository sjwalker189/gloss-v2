title: Scopes
tab: Scopes of names
chapter: 2.2
place: 2
need: Required. Entries that are made when they are first asked for can wait until there are packages to import.
search: The tables in which the Gloss checker looks up names. The page gives the record of a scope, its five operations as pseudocode, entries that are read from an import only when somebody asks for them, and the chain from the innermost scope over the file, the package and the prelude to the universe.

```graph | The scopes that one line of `main` is in. The first line in a box says which scope it is, and the second which names it has. Each has a pointer to the one around it. A name is looked up at the top first, and then further down.
*block : the loop / s
body : the function main / total
file : the file / fmt
package : the package / Shape, area, main
context : context / context
prelude : the prelude / Some, Option, ...
universe : the universe / int, len, true, ...
block -> body
body -> file
file -> package
package -> context
context -> prelude
prelude -> universe
```

`s` is known only inside the loop, `total` everywhere in `main` after its declaration, `area` in the whole package, and `int` in every program. A **[[scope]]** is a table with the names of one such stretch. It has a pointer to its **parent**, the scope around it.

{{check fields compiler/lib/types/objects.gl Scope}}
| Field | Holds | Meaning |
| --- | --- | --- |
| `parent` | `?*Scope` | the scope around it. Only the universe has none |
| `elems` | `Map<string, Object>` | what each name stands for here |
| `lazy` | `Map<string, List<fn()>>` | for names that are not in `elems` yet: functions that will put them there |

A name is in `elems` once at most, whatever sort of thing it is. A package cannot have a type and a function of one name.

## The operations

```pseudo | All that is done with scopes, but for set. Each works on the scope s.
lookup(s, name):
    resolve(s, name)
    return s.elems[name], or nothing

lookupParent(s, name):
    repeat:
        o <- lookup(s, name)
        if o is there: return s and o
        if s has no parent: return nothing
        s <- s.parent

insert(s, o):
    old <- lookup(s, o.name)
    if old is there: return old
    s.elems[o.name] <- o
    return nothing

declareLazily(s, name, f):
    append f to the list s.lazy[name]

resolve(s, name):
    if s.lazy has a list for name:
        fs <- that list
        remove it from s.lazy
        for each f in fs, in order: f()

names(s):
    while s.lazy is not empty:
        for each name in s.lazy:
            resolve(s, name)
    return the names in s.elems, sorted
```

- `lookup` does not go to the parent. It is for questions such as "does the package `kit` have an `area`?", where the parents of the package's scope must not answer.
- `lookupParent` returns the scope as well. The caller has to know whether `len` was found in the package or in the universe, because [some names mean other things there](finding.md#names-of-the-universe-that-a-package-has-too).
- `insert` never replaces. It gives back what is there already, and the caller reports that a name is declared twice, or does nothing.

There is a sixth operation, which is only an assignment: `s.elems[name] <- o`. In this chapter it is called **set**. It puts the new object in the place of the old one. The names of variables in functions are entered so, and [the next page](finding.md#when-a-name-begins) says why.

`names` sorts by the bytes of the names, so the order does not depend on the map. Many steps of the checker go through the names of a package in this order, and the order of their messages, and of what is written into the unit, follows from it.

## Entries that wait

A package like `std.http` declares hundreds of names, and a program uses three of them. To read a declaration from the export data costs time, and it brings the declarations that it mentions with it. So the importer does not read them. For each name it calls `declareLazily`, with a function that reads this one declaration and inserts the object. The first `lookup` of the name runs the function.

The list is taken out of `lazy` **before** the functions run. A function that reads the type `Node` meets `Node` again in one of its fields, and looks it up in this scope. Were its entry still in `lazy`, it would run a second time, inside itself.

Several functions can wait for one name, because the export data [spells names in another way](../ref/carriers.md#how-a-name-is-spelled) than the program, and two of its names can be one name here. They run in the order in which they were given. A function may insert objects under other names than the one it waited for, or insert nothing at all. Then the lookup finds nothing.

`names` has to run all that is left, and runs it in the order of a map, which is another each time. So these functions must not depend on each other's order. And `names` of an import is expensive. A plain import never asks for it. `import kit.*` does.

In the function `lookupParent` of the source the steps of `lookup` are written out once more. The effect is the same.

## The chain

When the checker starts on a package, it makes these scopes. The steps around it are in the chapter on [[checking a package => 2.6]].

| Scope | How many | What is in it | Its parent |
| --- | --- | --- | --- |
| universe | one for the whole run | [the names of the language](finding.md#the-universe) | none |
| prelude | one: that of the package `gloss/prelude`, read as an import | the prelude's declarations | universe |
| context | one for each package | the variable `context`, whose type is the prelude's `Context` | prelude |
| package | one for each package | what its files declare | context |
| file | one for each file | the names of its imports, and `rawptr` if it imports `std.unsafe` | package |
| and further in | as [the constructs of the language](finding.md#what-opens-a-scope) make them | type parameters, parameters, variables, local types | the scope around the construct |

The scope of a file is **inside** that of the package, and not around it. So the name of an import would hide a declaration of the package, in this one file, and is refused:

{{check types-finds}}
| Program | Name | What the last use of the name is |
| --- | --- | --- |
| `import std.fmt; fn fmt() {} fn main() { fmt(); }` | `fmt` | refused: `fmt is the name of a declaration of this package, which the import hides: write import std.fmt as another name` |
| `import std.text.*; fn join() int { 1 } fn main() { val x = join(); _ = x; }` | `x` | `int` |

In the first program the function `fmt` could not be called from this file, so [the import is an error](../resolve/names.md#every-other-name-of-an-import-has-to-be-its-own). The second shows the exception. `import std.text.*` brings all names of a package, and nobody can know them all, so a name that the package declares itself goes before them. The checker reaches this by taking such names out of the file's scope again, once all files have entered their declarations. Within the imports of a file, the name of a package and a name in `.{ }` go before one of a `.*`, in whatever order they stand. A name that two `.*` bring is entered for neither, and is [an error where it is used](finding.md#if-the-name-is-not-found), also if the prelude or the language has the name: `max` of `std.slices` and of `std.math` is not the `max` of the language. If two lists `.{max}` bring two objects, the second is an error at once, "max imported twice". The same object may come twice.

`context` has a scope of its own because it is no declaration of any package. A package may declare another `context`, and then has that.

### Other chains

- **The prelude itself** has no context and no prelude. The parent of its scope is the universe.
- **A package of the [[base layer]]** has another prelude, `internal/core`. Of this only the names that are `pub` are visible: they are put into a new scope. Its parent is a scope with `float`, and the parent of that is the universe.
- **`internal/core`** has the scope with `float` as its parent.
- **A package that is read as an import** has the universe as its parent. Nothing looks further than its own table.
- If the prelude cannot be read, the message is "can't import the prelude", and the parent is the scope with `float`, so that not every `int` brings one more.

The prelude's scope has private names too, those that a `pub` declaration mentions, and [the types that hold the methods of numbers](finding.md#where-the-methods-of-a-number-are). A name that is found there and is not `pub` counts as not found:

{{check types-finds}}
| Program | Name | What the last use of the name is |
| --- | --- | --- |
| `fn f(x: IntType) { _ = x; }` | `x` | refused: `undefined: IntType` |
| `fn f(x: Recorder) { _ = x; }` | `x` | refused: `undefined: Recorder` |

## Cost

A lookup is one question to a map for each scope on the way. `int` in a deep loop goes through ten of them. This does not matter beside the rest of the checker's work. If it does in your language, enter the names as numbers and compare those.

Most blocks declare nothing. A scope could be made at the first declaration only. The compiler makes one for each block.

## How to test your own

Take the operations as a small language, with a line for each, and run the same lines through two implementations. Choose few names, five or six, so that the same name is met again and again, in a scope and in its parents. Let `declareLazily` be given functions that insert another name, several, or none. The site's check does so with forty-eight thousand such lines, and compares the pseudocode above with the compiler's scopes. The names in programs are tested [on the next page](finding.md#how-to-test-your-own).
