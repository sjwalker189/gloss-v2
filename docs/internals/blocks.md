# What the areas add to the pages

`README.md` has the checks, directives, fences and stages that every
writer needs. The ones here were made for one chapter or table, and
another page may use them. An area that adds one adds its line, anywhere
in the table: git keeps both lines when two branches do, and the site's
check fails for a name without a line and for a line without a name. The
tables that `{{table NAME}}` can show are listed on the page
`site/reference.html`.

A **check** stands before a table of the page, `{{check NAME}}`. What it
is held to is in the last column.

| Name | Kind | What stands there | Held to, or made from |
| --- | --- | --- | --- |
| `amd64-bytes` | check | an instruction, and its bytes | the page's encoder and `glossasm` |
| `amd64-refused` | check | an instruction that `glossasm` refuses | `glossasm` |
| `amd64-same` | check | an instruction, and the one it is encoded as | both have the same bytes |
| `amd64-suffixes` | check | every suffix of an EVEX instruction | the assembler's list, and what is tried |
| `amd64-words` | check | the words of the formulas; `narrow`, or `wide` for VEX and EVEX | the formulas: each word is there, and no other |
| `arm64-conditions` | check | the numbers and names of the conditions | the bits that `glossasm` writes |
| `arm64-frames` | check | a size in `TEXT`, the whole frame, and two offsets | the instructions that `glossasm` makes |
| `arm64-limits` | check | an instruction that is refused, and the opcodes for which it is so | the page's formulas and `glossasm`, for each of the opcodes |
| `arm64-refused` | check | an instruction that does not exist | the page's formulas and `glossasm` refuse it |
| `arm64-same` | check | two ways to write one instruction | both have the same bytes and relocations |
| `arm64-symbols` | check | an instruction, and the symbol of its constant | the relocation that `glossasm` makes |
| `attributes-says` | check | a file, and a part of what is said of it, or "accepted" | the checker |
| `carriers-gives` | check | a package, a name that the front end adds, and what it is | the front end |
| `carriers-names` | check | a package, a name in it, and that name in the unit | the front end |
| `carriers-writes` | check | a path, and the prefixes that a package there gets | the front end |
| `execs-cie` | check | the common record of frames, for each machine | the executables, to the byte |
| `execs-dwarfsections` | check | the sections of the debug information | the executables have these and no others |
| `execs-elfsym` | check | the fields of a symbol in ELF | the executables |
| `execs-header` | check | the fields of a header in the debug information; its name follows | the executables, to the byte |
| `execs-notes` | check | the notes of ELF | the executables |
| `execs-operands` | check | what follows a form or an operation of DWARF | the executables, read to the last byte |
| `execs-symbols` | check | the types of symbols in Mach-O | the executables |
| `funcnum-bounds` | check | the bits of the number of a failed bounds check | the function that makes it |
| `funcnum-limits` | check | names and values | the constants of `internal/abi` |
| `grammar-parses` | check | a sample, and "taken" or "refused" | the parser |
| `grammar-reads` | check | an expression, what it is read as, and a kind of node that shows it | the parser: the tree has this kind, and no other of the column |
| `nodeviews-gives` | check | a statement, a function of a view, and what it gives | the views of `compiler/lib/ast` |
| `objread-text` | check | the text before and after the contents of a member | every archive of the tree |
| `ops-float` | check | a comparison of two floating-point numbers, and the flags after it | the formulas, on both machines |
| `pathrules-roots` | check | the first names of the paths of the base layer | the compiler's two lists |
| `predeclared-gives` | check | an expression, and its type or the error | the checker |
| `reference-asked` | check | a question, and links to the pages that answer it | every reference page is an answer |
| `reloc-stub` | check | the words of a stub for a call into a library, with their relocations | the executable for macOS |
| `reloc-weak` | check | the relocations that keep nothing | the executables |
| `relocread-marks` | check | the symbols that the linker sets, and where | the executables |
| `runtimecalls-own` | check | functions with rules of their own for registers, for both machines | the runtime's assembly has each register that is named |
| `symkind-become` | check | the kinds that change by a symbol's name | the executables |
| `symkind-segments` | check | sections, and the segment of each | the executables |
| `unitform-conditions` | check | every condition in the notation of units | the reader made from the page |
| `unitform-lists` | check | every list that has no count in the file | the reader made from the page |
| `unitform-sections` | check | the sections of a unit | the source |
| `assembly` | directive | `{{assembly FILE NAME \| CAPTION}}`: a function of a file in assembly | the file |
| `grammar` | directive | `{{grammar SECTION}}`: a section of the grammar, each rule with its address | `grammar/gloss.ebnf` |
| `lookahead` | directive | `{{lookahead}}`: every look-ahead rule, with its samples | `grammar/lookahead.txt` |
| `rules` | directive | `{{rules FILE \| OPERATIONS :: FIRST :: LAST}}`: the rewrite rules of a file for these operations, `Add(8\|16) Sub*`, or those from the one that starts with `FIRST` to `LAST` (`$`: the last). Every rule has to be on one page, and those of an operation in their order | `rules/text` |
| `arm64-case` | fence | the formula of a case of the assembler's table, by its number | `glossasm`, for the example of each row |
| `arm64-def` | fence | a function that such formulas use | the same |
| `descriptor` | stage | `descriptor TYPE`: the whole descriptor of a type | an executable for Linux |
| `dwarf` | stage | `dwarf unit`, `dwarf lines`, `dwarf lines FUNC`, `dwarf frame`, `dwarf frame FUNC`: debug information with its bytes | an executable |
| `function` | stage | `function FUNC`: the runtime's record of a function, and the offsets behind it | an executable for Linux |
| `unitform` | stage | `unitform Obj NAME`, and `Body`, `ObjExt`, `ObjDict`, `Name`: an element of the unit with the fields that page R.7 gives it | the unit |
| `look` | link | `[[look:7]]`: a look-ahead rule | `grammar/lookahead.txt` |
| `rule` | link | `[[rule:FnDecl]]`: a rule or a set of the grammar | `grammar/gloss.ebnf` |
| `maps-versions` | check | the type of a map, and the function that an assignment calls | the compiler |
| `pkgbits-constants` | check | a constant, its type, and how it is written | the front end |
| `pkgbits-int` | check | a number with a sign, and its bytes | the page's reader and writer |
| `pkgbits-limits` | check | constants at the edge of a code, and the code | the front end |
| `pkgbits-marks` | check | a field, and the markers before it | the source, and a file with markers |
| `pkgbits-uint` | check | a number without a sign, and its bytes | the page's reader and writer |
| `pkgbits-versions` | check | the versions of the format, and what each has | the source |
| `regalloc-added` | check | the operations that the pass adds | the compiler |
| `regalloc-distances` | check | what a way between two blocks adds | the constants of the source |
| `regalloc-state` | check | the fields of the allocator's state | the source |
| `maps` | fence | a figure of a map in memory: see `gen/mapsshow.gl` | a map that the runtime made |
| `maps-loop` | fence | a loop over a map, step by step | the same |
| `regalloc` | directive | the steps of the second allocator for a function: see `gen/regallocshow.gl` | the second allocator, which is held to the compiler's |
| `regalloc-edges` | directive | the moves on an edge | the same |
| `regalloc-live` | directive | the values that live at the end of a block | the same, and the compiler's |
| `regalloc-uses` | directive | the distances to the next use | the same |
| `pkgbits` | stage | `pkgbits marked SECTION N`: an element of a file with markers | the export data |
| `pkgbitsmove` | stage | the steps that make export data from the unit | export data, equal to the compiler's |
| `backend-phases` | check | steps of the back end, by the functions that `gc.Main` calls | the calls in the source, in their order |
| `backend-timed` | check | the parts in the file of `-bench` | a run |
| `backend-packages` | check | the packages that the back end makes: path, name, prefix | the source |
| `backend-refused` | check | a command line, what the compiler says, its status | the compiler, and the steps of the page |
| `backend-starts` | check | the settings that do not begin as 0 | the source |
| `backend-hashes` | check | the settings that choose places by a hash, and their names in what is printed | the source |
| `backend-patterns` | check | a pattern, ends of hashes, whether the place is done and printed | the steps of the page, which are compared with the compiler's |
| `backend-kinds` | check | the kinds of operands, their numbers, and the fields that must be empty | the source |
| `backend-names` | check | what an address counts from, and its number; after the name those left out | the source |
| `backend-pseudo` | check | the opcodes of every machine, and their numbers | the source |
| `backend-made` | check | the flags of functions and data, and their numbers | the source |
| `backend-attributes` | check | the bits of a symbol's attributes, and their words | the source |
| `backend-ranges` | check | the numbers of arm64's registers: from, to, and what both are printed as | the source |
| `backend-packed` | check | the bits of operands that are packed into a number | some examples, by the printer of the pages |
| `backend-symbol-errors` | check | what the steps for symbols report | the messages in the source |
| `backend-constants` | check | the names of the symbols of constants | the listings of some packages |
| `backend-suffixes` | check | after the name a machine: the suffixes of its opcodes, by their numbers | the source |
| `backend-printed` | check | an operand by its fields, and how it is printed | the printer of the pages, which is compared with the compiler's |
| `backend-workers` | directive | `{{backend-workers 2 in FILE \| CAPTION}}`: so many workers at the functions of a program | the steps of the page, with what the compiler prepares |
| `backend` | stage | `backend order`: what is prepared and compiled; `backend abstract FUNC`: instructions before the assembler; `backend times`; `backend hash PATTERN`; `backend producer` | the compiler |
