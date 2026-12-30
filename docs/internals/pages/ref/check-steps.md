title: Which step says what, and what the checker keeps
tab: Messages by step
chapter: R.5
place: 2
need: Reference. A rebuild that is to give the messages of one place in the compiler's order needs the first table. The records are for looking up.
search: For every message of the Gloss checker about a declaration the step of checking a package that says it, found by running the checker. Then the fields of the record of a source file, and what the checker keeps from one step to a later one.

[Checking a package](../package/passes.md) goes in 26 steps, and messages of one place stay in the order in which the steps found them. This page says which step a message is of, and which step fills and which reads the records of the checker.

## Messages by step

A message that is not in the table is of one of these steps:

| The message | Its step |
| --- | --- |
| those under *Syntax* and *Foreign blocks* in [the list of all](diagnostics.md#all-messages) | 1, at its beginning |
| those under *Older forms* there, and those about attributes, # forms and `opaque` | 1, in the order of [the page on attributes](../package/attributes.md) and [the one on older forms](older-forms.md) |
| every other | 13 to 18, the inside of functions and values |

The step is that of the row's sample. It was found by running the checker on the sample beside mistakes whose steps are known, with both messages at one place.

**A message about a type as it is written** is said by whichever step reads the type, and here it stands under one of them. `struct S { a: List }` is wrong in step 8, `fn f(a: List) {}` in step 12, and `val x: List = y;` in a function in step 18, with one text. The same goes for a parameter: that of a method is read in step 10, and that of a function in step 12.

{{table package-messages}}

## The record of a file

[A file that has been parsed](../package/passes.md#what-comes-in-and-what-goes-out) is this record. *Before* is what is filled in when the checker gets it.

{{check fields compiler/lib/check/check.gl File}}
| Field | What it holds | Filled |
| --- | --- | --- |
| `name` | the name as it was given on the command line. Every message begins with it | before |
| `dir` | the name without its last part. Older relative imports are looked for from there | before |
| `src` | the text that was parsed. It is the file's, unless there was [foreign code](../errors/foreign.md) in it | before |
| `tree` | the [tree](../tree/tree.md), with the errors of the lexer and the parser | before |
| `root` | the [view](../ref/node-views.md) of the root | before |
| `lines` | the offsets in `src` at which lines begin: 0, and the offset after each line feed | before |
| `rewrite` | what was put into the lines of `src`, from which a column is found | before |
| `scope` | the names of the file's imports. It is new and empty at first | step 3 |
| `importsUnsafe` | whether the file imports `std.unsafe` | step 3 |
| `foreign` | the functions of its foreign blocks, by name | before |
| `exports` | the names of its `export fn`s | before |
| `foreignErrors` | what is wrong with the foreign blocks, each with its offset | before |
| `ambiguous` | names that two imports with `.*` both have, with the two packages | step 3 |
| `dottedPkgs` | the names of imported packages, for a warning about a variable that hides one | step 3 |
| `lost` | names that an import of older Gloss would have given | step 3 |

## What the checker keeps

The steps share one record. Most of its many fields belong to a single chapter. These hold the steps together:

| Kept | From step | Read by |
| --- | --- | --- |
| the package with its scope | 3 | all |
| for each name of the package the declaration, with its file | 3, 5 | 4, 6 to 9, 12, 18: they go through the names, and take the syntax from here |
| the constants, as they were met | 3 | 5 |
| the names that imports with `.*` have given | 3 | 5 |
| the `impl` blocks with their files; for each its type, or that it extends another's | 3; 10 | 10, 11, 16, 17 |
| the bodies that belong to no name: of default methods, static functions, extension methods | 8, 10 | 15 and 16, which are one walk through this list |
| the functions `init`, and the `var _` | 3 | 13, 14 |
| the late questions | 6 to 18 | 20 |
| which type parameter was given to which | 6 to 18 | 19 |
| the file that is being looked at | each | all messages |
| the answers of the [rules by path](path-rules.md#every-place-that-asks) | the start | all |

Steps 15 and 16 are one because an interface is a type and is worked out in step 8, and the `impl` blocks follow in step 10. So the default methods of interfaces are in the list first.

Two answers of the rules by path are in variables of the whole program and not in the record: whether a pointer may be `nil` here, and which package is being checked. Functions about types ask for them that have no checker at hand. They are set at the start, and put back at the end, because an editor checks one package while it is in the middle of another.
