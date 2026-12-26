title: Export data and unit codes
tab: Unit codes
chapter: R.7
need: Reference. The numbers are made from the source each time the site is. The fields are written by hand, and a program that knows them only from this page reads the units of the whole tree with them.
search: The byte grammar of Gloss's units and export data. For each code of types, objects, constants, declarations, statements, assignees and expressions it gives the fields that follow in their order, with the rules for names, places, bodies, dictionaries and sync markers.

`total += area(s);` leaves the front end as a row of small numbers: a code that says what kind of statement it is, a place in the source, and its parts, each of which begins with a code of its own. Nothing in the file says where a part ends, or what it is. A reader has to know, for each code, what follows it. This page has all of that.

Two files are written so. The [[unit]] goes from the front end to the back end, and the [[export data]] from a compiled package to those that import it. They are one format with one set of codes. [What differs](#export-data) is listed below.

[[3.1]] teaches the [[container]], [[3.3]] the types and objects, [[3.5]] how bodies are written, and [[3.20]] how they are read.

## The container

All numbers here are of 4 bytes, the lowest first.

{{dump unit header | version, flags | The first 48 bytes. The flag 1 would say that the file has sync markers.}}

- After the ten ends of the sections comes a number for each element of all sections, in their order: where its bytes end, counted from the first byte of the first element. An element begins where the one before it ends.
- The elements follow, with nothing between them.
- The last 8 bytes are the [[fingerprint]]: the first 8 of the SHA-256 of all bytes before them.

The sections are these, in this order:

{{check unitform-sections}}
| Section | An element is | How it is reached |
| --- | --- | --- |
| `String` | the bytes of a text and nothing else, each text once | `string` |
| `Meta` | element 0 is `PublicRoot`, and element 1 `UnitRoot` or `ExportRoot` | a reader begins here |
| `PosBase` | a source file | `pos` |
| `Pkg` | a package | `pkg` |
| `Name` | the name and the kind of an object | with `Obj` |
| `Type` | a type | `typ` |
| `Obj` | an object, as every package may see it | `obj` |
| `ObjExt` | what the back end alone reads of it | with `Obj` |
| `ObjDict` | its type parameters and its dictionary | with `Obj` |
| `Body` | the body of a function | `funcExt`, `funcLit`, `ExportRoot` |

An object is four elements that have the same number in the sections `Name`, `Obj`, `ObjExt` and `ObjDict`.

## An element

An element that is not a string begins with its **references**: a `uint` that says how many, and for each a `uint` for the section and one for the element. Then come its fields. Where a field names another element it has the place in this list, counted from 0, and not the element's number.

The references stand in the order in which the fields first use them, each is there once, and all are used. So a reader that has lost its way finds out soon: it uses reference 5 before 4, or expects a type where a string is.

## The notation

The column *Fields* of the tables below says what stands in the file, from the left to the right, in this notation:

| Written | In the file |
| --- | --- |
| `bool` | a byte, 0 or 1 |
| `uint` | 7 bits to a byte, the lowest first. The top bit of a byte is 1 if another follows. No longer than it has to be |
| `int` | a `uint` of twice the number, or for a number *n* below 0 of -2*n* - 1: 0, -1, 1, -2 are 0, 1, 2, 3 |
| `ref.Type` | a `uint`: the place in the list of references of an element, which is in the section `Type` |
| `code.Types` | a `uint`, the code, and then the fields of the row that has it in the table of that name |
| `code.Statements...` | the same again and again, up to and with the code 0 |
| `number.Objects` | a code without its fields |
| `fields.Objects` | the fields without the code |
| `pos`, `expr` | the fields of the rule of this name |
| `left:expr` | `expr`, which the table's other columns call *left* |
| `[A]` | a `bool`, and if it is 1, *A* |
| `[A / B]` | a `bool`, then *A* if it is 1 and *B* if it is 0. *A* may be nothing |
| `{A}` | a `uint`, and then *A* that many times |
| `(if ...: A / B)` | *A* if the condition holds, else *B* or nothing. The condition is not in the file: it follows from what has been read |
| `(each ...: A)` | *A* as often as there is one of these. The number is not in the file at this place |
| `@EOF` | nothing, in a file without [sync markers](#sync-markers) |

These are the conditions. One of them is written `(with markers: ...)`:

{{check unitform-conditions}}
| If | It holds when |
| --- | --- |
| `path is not builtin or unsafe` | the string *path* is another one than these two |
| `it is a function` | the element of the same number in `Name` has the kind `ObjFunc` |
| `it is a type` | it has `ObjType` |
| `it is a variable` | it has `ObjVar` |
| `there are no methods and one embed` | *methods* is 0 and *embeds* is 1 |
| `complex` | *complex* is 1 |
| `index is negative` | *index* is less than 0 |
| `field is negative` | *field* is less than 0 |
| `length is negative` | *length* is less than 0 |
| `static is 0 or more` | *static* is not -1 |
| `static is 0 or less` | *static* is not 1 |
| `op is ODEFER` | *op* is 119 |
| `the guard has a name` | the bool *guard* is 1 |
| `the callee is append, copy, delete or unsafe.Slice` | *callee* is the code `exprGlobal`, and its object has the package `builtin` and one of the first three names, or the package `unsafe` and the name `Slice` |
| `x is a map` | the type of the expression *x* is a map, see below |
| `type is a map` | *type* is a map, or a pointer to one |
| `markers` | the file has sync markers |

And these are the lists whose length stands elsewhere:

{{check unitform-lists}}
| Each | How many |
| --- | --- |
| `method` | in a type, *methods*; in `ObjExt`, as many methods as the type has in `Obj` without the *generic* ones |
| `embed` | *embeds* |
| `receiver and explicit` | *receivers* and *explicits* |
| `type parameter` | *implicits*, *receivers* and *explicits* |
| `explicit` | the *explicits* of the object's dictionary |
| `receiver` | the *receivers* of the object's dictionary |
| `receiver, parameter and result` | those of the function: first the receiver, if it is a method, then the parameters, then the results |
| `receiver and parameter` | the same without the results |
| `assignee that is not _` | those of the *assignList* before it whose code is not `assignBlank` |
| `of depth` | *depth* |
| `step into an embedded field` | *field* without its sign |
| `element of a struct` | *length* without its sign, if *type* is a struct or a pointer to one, else none |
| `element of a map` | the same for a map |
| `element of a list or an array` | the same for a list or an array |

### When x is a map

A reader cannot do without types. After `x[i]`, and in a loop over `x`, the type of the map follows if `x` is a map, and no field says whether it does. The type of `x` is known from what stands before it:

- Nearly every expression begins with `exprReshape` and its type. Where that is missing, `exprConst`, `exprZero`, `exprConvert`, `exprAssert`, `exprMake`, `exprGlossPack`, `exprGlossTransmute` and the values of composite types have one too.
- A local, a captured variable and a global variable have the type of their declaration, and a temporary that of its value.
- A field has the type that the struct gives it, `x[i]` is an element, `*x` is what a pointer leads to, and a part of `x` has its type.
- A named type is what it stands for, and that may be declared in another package.
- A type parameter is a map if its constraint allows only maps.

This is enough for every `x` in the tree.

## An example

{{dump unitform Obj area | signature | The object of `area`, after its references: offset, bytes, field, value. There are no codes in it, for the code of an object is in its name.}}

The first four bytes are the place: a 1 because there is one, reference 0, which is the file, line 9, column 4. The two bytes of a name are its package and its text, both references.

{{dump unitform Body area :: 0000 :: _tag | stmtAssign, stmtSwitch, exprFieldVal | How the body of `area` begins. The `match` has become a variable without a value for the result, `.t1`, and a switch over the tag of a copy of `s`.}}

The parameter and the result of `area` have the locals 0 and 1, `.t1` is 2 and `.t2` 3. No number is written where a local is declared. The reader counts.

## The rules

*Read by* names the function of the back end that reads the rule, in `reader.gl`, `unified.gl` or `decoder.gl`. [Sync markers](#sync-markers) explains the column of that name.

{{table unit-parts}}

The back end does not read the list of imports in `Pkg`, which is copied for the importer, nor the field *generic* of `ObjType`. That is for the importer too, which would otherwise not know that these functions are methods.

### Whose dictionary

A place in a dictionary, as `derived` in `typ`, says nothing of whose it is. It is that of the object that is being read: the `Obj`, `ObjExt` and `ObjDict` of one number, the bodies that this `ObjExt` names, and the functions without a name in those. An element of `Type` that has such a place is made of type parameters itself. It is in the list `derived` of an object, and has that object's.

## The codes

The names are those of the source. The codes of types, objects and constants are in `pkgbits/codes.gl`, the others in `noder/codes.gl` and once more in `unified/codes.gl`, and the check compares the two. Those that begin with `exprGloss`, and `TypeGlossArrayOf` and `ObjOverload`, are Gloss's own; the others come from Go.

{{table unit-codes}}

An operation, the rule `op`, is a number of [the back end's tree](tree-operations.md).

## Export data

The back end writes it when it has compiled the package. It copies elements out of the unit and out of the export data of other packages, with new numbers in their references, and makes some anew. These things differ from a unit:

- Element 1 of `Meta` is `ExportRoot`.
- An object of another package that is needed is there whole, copied from that package's file. The kind `ObjStub` is left for what `builtin` and `unsafe` declare.
- In `ObjExt`, the package's own functions and types have been compiled. A function has the first form of `funcExt`, without a body, and *index* is the symbol's number in the object where it was -1. A generic function keeps its body, for it is compiled where it is used.
- The section `Body` has the functions that may be inlined, which `ExportRoot` lists, those that are generic, and the functions without a name inside both. The list has the symbol of a function without its package: `f`, `T.m` for a method, or `(*T).m` if its receiver is a pointer, with `[...]` after `T` if the type has arguments. A reader needs the object of `f` or `T` before it can read the body, which begins with the parameters.
- The path of the package itself is written out, not empty.
- An element of `Pkg` has references that no field uses. Each time one is copied, the back end adds the path to the end of its list of references and leaves those that were there. So the path is the last reference, and a package that has been handed on through four others names it four times more than it has to.

## The basic types

The number that follows the code `TypeBasic`.

{{table unit-basics}}

## Attributes as bits

The number in `pragmas`. A function with several attributes has the bits of all of them. Three attributes bring others with them.

{{table unit-attributes}}

## Sync markers

A **sync marker** is a number that says what comes next. With the flag 1 in the header, each rule with a marker in the table above has it before its first field, each code before the code, and each `bool`, `int`, `uint` and reference before itself. After the marker's number, a `uint`, comes a `uint` that says how many strings follow, and that many references to strings: the lines of the writer that wrote it. A reader that finds another marker than the one it expects can say at once where, instead of failing somewhere after it.

Usually no file has them. With `-d=syncframes=0` both ends put them into what they write, and with a greater number that many lines of the writer. The back end copies elements out of the files of other packages, so all packages have to be compiled with it: `gloss build -gcflags=all=-d=syncframes=0`. Someone who writes a front end of their own should put them in from the start, for both sides, and compare. The marker 0 is none.

{{table unit-markers}}

## What does not occur

A reader has to be ready for all of the above. But these are in no unit and no export data of the tree, nor in those of the running program and of `running/unitform.gl`, a program made of what the tree does not use. If you have only Gloss's own front end to read from, you can leave out what it never writes. *is there* and *is empty* are said of a list, 1 and 0 of a bool. *each* and *no* are said of a list whose length stands elsewhere: that it had something, or nothing.

{{table unit-never}}

## How the page is tested

The check of the site has a reader, `gen/unitread.gl`, that takes the fields of every rule and every code from the two tables of this page. Of its own it has the container, the notation, the conditions and lists, and the types as far as *x is a map* asks for them. It reads the unit and the export data of every package of the toolchain, the library and the runtime for the machine that the check runs on, and the units of the two programs. It fails

- if a byte of an element is left over, or missing;
- if a `bool` is not 0 or 1, or a `uint` is longer than it has to be;
- if a reference is to another section than the field says, is used before one that stands earlier, or is not used;
- if a code has no row, or a local, a captured variable or a temporary has a number that was not declared;
- if an element cannot be reached from the two roots;
- if the last 8 bytes are not the hash of the rest;
- or if what is listed above as never read is read, or something else is not.

A second check compares the rows with the back end's reader: the calls in the arm of a code, or in the function of a rule, have to be the fields of the row in their order. It covers the codes that no file has. The rules whose function does more than read the row, or reads it in pieces, 21 of 64, are left to the first check alone. So a form of one of these that [never occurs](#what-does-not-occur), as the name in `typeCases`, is held to nothing.

Neither can see what a field is for. If two neighbours are of one kind, as *x* and *y* in `exprBinaryOp`, it is the text beside them that says which is which, and that was written by reading the source.

To test a front end of your own, give its unit to such a reader first. It says at which byte the two part, and the back end does not.
