title: Object file records
tab: Object file
chapter: R.26
need: Reference. The offsets and numbers are made from the source each time the site is; a program that knows only this page's tables reads the objects of the running program and of the library to the last byte.
search: Every record of a Gloss object file, with the offset, size and meaning of each field: the header, the 18 blocks, symbols, relocations, auxiliary symbols, references, hashes, names, and the FuncInfo of a function. With the header of a member of an archive, and the code of a reader.

An object is the machine code and data of one package, as the linker reads it. The compiler makes one for the package, and the assembler one for each file in assembly. [[Chapter 6.2 => 6.2]] builds one from the start, and [[chapter 6.3 => 6.3]] puts it into an archive. This page has the records.

All numbers have their lowest byte first. Records are not aligned: a symbol takes 21 bytes, and the next begins right behind it. An offset counts from the first byte of the object, unless the table says otherwise.

## The archive around it

An [[archive]] begins with the 8 bytes `!<arch>` and a line feed. Members follow, each with a header of 60 bytes of text. A member begins at an even offset: after one of odd size stands a zero byte, which its size does not count.

{{table objfile-member}}

The first member, `__.PKGDEF`, is for the compilation of other packages. The second, `_go_.o`, has the compiler's object. Those of the assembler come next, under the names of their files with `.o` in place of `.s`.

Each member begins with lines of text. The first has `go object`, the system, the machine, the version of the toolchain, the version of the processor and the experiments that are on. All objects of a program have to have the same. What follows depends on who writes it:

{{check objread-text}}
| Member | From the second line up to the contents | Contents, up to the end |
| --- | --- | --- |
| `__.PKGDEF` | `build id "ID"\n` if the compiler was given one, `main\n` if the package is a program, `\n\n$$B\n` | `u`, the [[export data]] and `\n$$\n` |
| `_go_.o` | `build id "ID"\n` if the compiler was given one, `main\n` if the package is a program, `\n\n!\n` | the object |
| `_go_.o` of a package that uses functions of C, or is used by C | `build id "ID"\n` if the compiler was given one, `main\n` if the package is a program, `\n\n$$\n\n$$\n\n\n$$  // cgo\n`, `LIST`, `\n\n$$\n\n\n!\n` | the object |
| of the assembler | `!\n` | the object |

`ID` stands for the [[build ID]], and `LIST` for a line of JSON: a list of lists of strings, one for each such function. To find the object, the linker looks for a line that is only `!`, with an even number of lines before it that begin with `$$`.

## The blocks

The header says where each of 18 blocks begins. The strings stand between the header and the first block, and the blocks one after the other, so each ends where the next begins and the number of its entries follows from its size.

{{table objfile-blocks}}

{{dump object blocks | | The blocks of the package `main` of the running program.}}

Four blocks have the [[symbols]] that the object defines: `SymbolDefs`, `Hashed64Defs`, `HashedDefs` and `NonPkgDefs`. They count as one list. `RelocIndex`, `AuxIndex` and `DataIndex` have an entry for each symbol of it and one more, the number of all relocations, auxiliary symbols or bytes. What symbol i has are the entries from `RelocIndex[i]` up to but not with `RelocIndex[i+1]`.

A symbol goes into the first of these that fits:

1. `Hashed64Defs`: the compiler marks the symbol as known by its contents, it has at most 8 bytes and no relocation, and its name has none of the endings and beginnings that need a [section of their own](symbol-kinds.md#names).
2. `HashedDefs`: it is marked so, and does not fit there.
3. `NonPkgDefs`: several objects may define it, or it is used by [[`@linkname` => linkname]], or the object is the assembler's and others may see it.
4. `SymbolDefs`: all others.

## The records

A `string` in a record is 8 bytes and a `symbol` too. They are the first two.

{{table objfile-records}}

### The strings

A text is there once, whatever refers to it. The first is the empty one. The names of the imported packages, of the packages referred to, of the symbols and of the files follow, without a byte between them. The reader below finds that every byte belongs to a string which a record names, with one exception: the names of functions of other packages that were inlined here are among the strings, and only a `FuncInfo` refers to these functions, by number.

## A reference to a symbol

A reference has two numbers. `SymIdx` counts in a list, and `PkgIdx` says in which:

{{table objfile-packages}}

A smaller `PkgIdx`, from 1 on, is a package by its place in `PkgIndex`. `SymIdx` then counts in the `SymbolDefs` of that package's own object. So a package has to be compiled again when one that it imports has changed the order of its symbols, and the linker compares the [[fingerprints]] to find out if somebody did not.

{{code docs/internals/gen/objread.gl ObjreadObject.symbol}}

This is a method of the reader that checks this page. `field` gives a number of a record by the names of the tables above, `count` the entries of a block, and `defined` those of the four blocks together; `bad` notes that something is wrong.

## Flags

`Flags` of the header describes the object. `Flag` and `Flag2` describe a symbol. The first value of `Flags` that is missing here, 2, was used by an older format.

{{table objfile-flags}}

## Auxiliary symbols

An [[auxiliary symbol]] holds something on another. A symbol's stand in the order of this table. Most of them have no name, and the others often have that of a function with an ending.

{{table objfile-aux}}

{{dump object symbol main.area | 21 | The record of `area`, its data, its relocation and its auxiliary symbols.}}

## A function

The data of the auxiliary symbol `FuncInfo` is a record of its own. The symbol has the kind `SDATA` and no name, and never gets to the executable: the linker makes the function's entry in its tables from it.

{{code docs/internals/gen/objread.gl ObjreadObject.function}}

`file` and `line` of an inlined call say where the call is written, and `Func` what was called. The nodes of calls that were inlined into an inlined call have a `parent`.

## Hashes

All hashes that the toolchain writes into files are SHA-256, cut to their first bytes, in one of three forms. The second and the third are only there to be different from the first.

- Plain: the fingerprint of the export data.
- With the first of the 32 bytes inverted, that is, combined with 0xff by exclusive or: for a text that is there whole. Such are the names `gclocals·*`, the second note of [an executable for Linux](elf.md#the-build-ids) and the UUID of one for macOS.
- With a byte 1 before the text: for what is hashed piece by piece, such as the block `Hash`.

## How the page is checked

The offsets are added up from the fields that a comment of `compiler/lib/internal/goobj/objfile.gl` lists, and from the two functions that write a `FuncInfo`. A comment can be wrong. So the site's check has a reader, `docs/internals/gen/objread.gl`, which takes every offset, size, number and name of a flag from the tables above, and knows no other. It reads the archives of the running program and all that it imports, the runtime among them, for each of the three machines, and those of the whole library for the machine that it runs on. It fails unless

- the fields of each record fill it, and the members fill the archive, the blocks fill the object, and each block is a whole number of entries;
- the strings fill the space between the header and the first block;
- the three index blocks begin with 0, never go down, and end with the size of what they lead to;
- every flag, kind, type and number of a package has a name in a table, and every reference leads to a symbol;
- a relocation lies inside its symbol, and no lower than the one before it;
- a `FuncInfo` ends with its last node;
- a short hash is the symbol's data, the name of a `gclocals·` is the hash of its data, and the fingerprint that of the export data;
- a name in `RefNames` is that of the symbol with this number in the other package's object, and a fingerprint in `Autolib` that of its header and the end of its export data.

What it does not prove: the record of `RefFlags`, which no object has, and the names of the flags that are never seen; how the 16 bytes in `Hash` are made, which is in [[chapter 6.1 => 6.1]], what the bytes of a symbol mean, and the prose in the tables. *Seen* is held to the objects of the running program.

To test a writer of your own, put its archive in the place of a package's in a real build, and link and run the program. The linker refuses an object whose magic is wrong. It trusts the rest, so a wrong offset shows as a crash of the linker or of the program. A reader like this one finds the place.
