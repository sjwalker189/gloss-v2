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

The link of a row leads to its rule and its sample, and the step is that of the sample. It was found by running the checker on the sample beside mistakes whose steps are known, with both messages at one place.

**A message about a type as it is written** is said by whichever step reads the type, and here it stands under one of them. `struct S { a: List }` is wrong in step 8, `fn f(a: List) {}` in step 12, and `val x: List = y;` in a function in step 18, with one text. The same goes for a parameter: that of a method is read in step 10, and that of a function in step 12.

{{table package-messages}}

## A mistake for each step

The messages are sorted at the end, so the order of the steps cannot be seen in them, with one exception. Messages of *one* place stay in the order in which they were found. The table uses this. Two files with the same name are made. In one a mistake of one row is moved to line 1, column 90, and in the other a mistake of another row. Both messages are said of one place then, and the first is of the earlier step. The site's check does this for every two rows, and for every row with itself.

Where the table says *names*, `abe` in the second file comes before `zed` in the first. Where it says *files*, the first file does. In step 1 all is said of the first file before anything is said of the second.

{{check package-order}}
| Step | What is done | Goes by | A file that is wrong there | What is said |
| --- | --- | --- | --- | --- |
| 1 | the parser's errors | files | `fn zed() { _ = 1 + ; }` | `expected an expression` |
| 1 | attributes | files | `@zed fn zed() {}` | `unknown attribute @zed` |
| 1 | # forms | files | `#zed` | `unknown #zed` |
| 1 | opaque types | files | `opaque struct Zed {}` | `opaque goes on a pub type` |
| 1 | older forms | files | `struct Zed { fn zed = { a } }` | `fn zed = { ... } names a set of functions` |
| 3 | imports | files | `import std.fmt.{noZed};` | `std.fmt has no noZed` |
| 3 | declarations | files | `var zed = 1; var zed = 2;` | `zed redeclared in this package` |
| 5 | constants | files | `const zed = 1; const zed = 2;` | `zed redeclared in this package` |
| 6 | aliases | names | `type Zed = NoZed;` | `undefined: NoZed` |
| 7 | aliases made of themselves | names | `type Zed = Zed \| f64;` | `invalid recursive type Zed: an alias` |
| 8 | the other types | names | `struct Zed { a: NoZed }` | `undefined: NoZed` |
| 9 | types that contain themselves | names | `struct Zed { a: Zed }` | `invalid recursive type Zed` |
| 10 | heads of `impl` blocks | files | `impl NoZed { fn f(self) {} }` | `undefined: NoZed` |
| 11 | `impl I for T` | files | `struct Zed {} interface Zeds { fn f(self); } impl Zeds for Zed {}` | `sample.Zed does not implement sample.Zeds` |
| 12 | signatures | names | `fn zed(a: NoZed) {}` | `undefined: NoZed` |
| 13 | `fn init` | files | `fn init() { noZed; }` | `undefined: noZed` |
| 14 | values without a name | files | `var _ = noZed;` | `undefined: noZed` |
| 15 | default methods | names | `interface Zed { fn f(self) { noZed; } }` | `undefined: noZed` |
| 16 | static functions | files | `struct Zed {} impl Zed { fn new() Self { noZed } }` | `undefined: noZed` |
| 16 | extension methods | files | `impl int { fn zed(self) { noZed; } }` | `undefined: noZed` |
| 17 | methods | files | `struct Zed {} impl Zed { fn f(self) { noZed; } }` | `undefined: noZed` |
| 18 | bodies of functions | names | `fn zed() { noZed; }` | `undefined: noZed` |
| 18 | values of variables | names | `var zed = noZed;` | `undefined: noZed` |
| 18 | defaults of fields | names | `struct zed { a: int = noZed }` | `undefined: noZed` |
| 19 | instances without end | found | `fn zed<T any>(x: T) { zed([x]); }` | `instances without end` |
| 20 | late questions | found | `struct Zed {} impl Zed { pub fn String(self) string { "" } }` | `String is not the method` |
| 21 | functions for C | files | `import std.c; export fn zed() string { "" }` | `export fn zed returns string` |
| 22 | structs for C | files | `extern struct Zed { a: string }` | `extern struct Zed: field a` |
| 23 | `@linkname` | files | `@linkname("zed") fn zed();` | `@linkname is for a file` |

*Found* is the order in which earlier steps came to the thing. The questions of steps 21 and 22 are [with the foreign code](../errors/foreign.md#what-the-checker-asks), in the order in which they are asked of one function. The rows of one number are one walk: in step 3 the imports of a file come before its declarations, and both before the next file.

## The six warnings

Everything that the checker says is an error but for these six messages. The list is complete, and [the marks](../package/messages.md#what-a-message-is) are fields of a message:

{{check package-flags}}
| A file | What is said | Marks |
| --- | --- | --- |
| `import std.unsafe; fn f() { unsafe { val x = 1; _ = x; } }` | `unsafe block with nothing unsafe in it` | `warning` |
| `import std.fmt; fn f() { val fmt = 1; _ = fmt; }` | `fmt hides package std.fmt` | `warning` |
| `struct S {} impl S { pub fn String(self) string { "" } }` | `String is not the method fmt and ${} call: that is string` | `warning` |
| `import std.iter; fn f(q: iter.Seq<int>) { _ = q; }` | `iter.Seq is deprecated: use Iterator<V>` | `warning`, `deprecated` |
| `pub fn len() {}` | `len is the predeclared function inside this package` | `warning`, `ownOnly` |
| `pub struct max {}` | `max is the predeclared function in this package's expressions` | `warning`, `ownOnly` |

The second and the last two are said only of files outside of Gloss's own tree. There a local name such as `src` hides a package in many places, and nobody wants to read of it.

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
| `otherCase` | names that an import with `.*` brings, by the other case of the first letter, each with the name as it is declared: for the message about one that is written so | step 3 |
| `dottedPkgs` | the names of imported packages, for a warning about a variable that hides one | step 3 |
| `lost` | names that an import would have given whose package is not found, for one mistake is one message | step 3 |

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
