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
| `arm64enc-fields` | check | a field of a word, its bits, and two instructions that differ in it | the words of both, which differ in every bit of the field and in no other |
| `arm64enc-reach` | check | branches, the bits of their distance, and how far they reach | the words that `glossasm` makes |
| `arm64enc-relocs` | check | an instruction, and its relocation | `glossasm` |
| `arm64enc-units` | check | the sizes of a pattern's unit, `N` and `imms` | the encoder of the page |
| `arm64enc-used` | check | who uses which cases | the cases of the page R.21, each once |
| `arm64enc-words` | check | an instruction, and its words | the page's formulas and `glossasm` |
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
| `exprs-arms` | check | an arm, and the kind of its body in a match that is a statement and in one that is a value | the compiler's parser and the pages' |
| `exprs-levels` | check | the operators by their levels | the comparison of the pages' parser with the compiler's |
| `exprs-older` | check | a statement that the parser takes and the checker refuses, a node in it, and the message | both |
| `exprs-patterns` | check | a pattern, and its nodes from the outside in | the parser |
| `exprs-shapes` | check | an expression, and the same with parentheses that show how it is read | the parser |
| `exprs-switches` | check | a switch of the parser, and which procedures turn it on, off, and ask it | the pages' pseudocode, which is run |
| `typesunion-universe` | check | names of the universe, the sort of their object, the record of a type, and the text of the underlying type | the compiler's outermost scope: each name once |
| `types-basics` | check | the basic types by their texts, with their kinds, and which are whole numbers, numbers and untyped | the checker's records, and the source for the kinds |
| `types-carriers` | check | the basic types, and the private types of the prelude with their methods | the function that knows them, and the prelude |
| `types-finds` | check | a program, a name, and the type of what the name stands for at its last use, or "refused" and a part of the first message | the checker, and the page's steps, which must find the same declarations |
| `types-prints` | check | a type as it is written, and as it is printed in a program; a third column is for the package `acme/kit` | the checker, with the declarations of `running/types.gl` |
| `types-records` | check | the records of some files that have a method, and their fields; the files, split by `,`, and the method follow the name | the source |
| `types-under` | check | a type, and its underlying type | the checker |
| `stmts-says` | check | statements of the function `ask` in `running/stmts.gl`, or a program, and the messages, or "accepted" | the checker, and the pseudocode of the pages, which `running/stmts` runs |
| `stmts-gives` | check | an expression, the type expected of it, and its type | the same two |
| `stmts-names` | check | a statement, and the names that it declares with their types | the same two |
| `stmts-ends` | check | the body of a function, and "reached" or "not reached": its end | the pseudocode, and the checker |
| `stmts-sets` | check | the statements of `running/stmtsflow.gl`, with the assigned variables before and behind each | the pseudocode |
| `stmts-messages` | check | the names and texts of messages on statements | the pseudocode uses each; an example gives each, with the checker's text |
| `stmts-words` | check | the words that the pseudocode on statements takes from elsewhere | `running/stmts/host.gl`, each once, and the pseudocode |
| `stmts-crashes` | check | programs that would follow a pointer to nothing, and what a checker has to know to refuse them | the checker, and the pseudocode, with `running/stmtscrash.gl` |
| `stmts-planted` | check | a mistake in a rule of flow, and the page with the rule | `running/stmts/planted.txt`: one of 100 made bodies shows each |
| `stmts-order` | check | variables of a package, and the order in which they are set | the pseudocode, and the program, whose values print their names |
| `stmts-unset` | check | programs whose variable `a` needs `b`, and by what way | each is run: `a` has the value of `b` |
| `bodies-written` | check | a function `f`, with others or alone, and its body in the unit, written as text in one line. `running/bodies/made.txt` has the declarations that it can use | the unit that the compiler writes, and the pseudocode, which `running/bodies` runs |
| `bodies-written` | fence | such a function. What it becomes is shown below it | the same |
| `bodies-facts` | check | the fields that the pseudocode reads of what the checker left. Several tables have each once | the pseudocode, and `running/bodies`, which makes the records |
| `bodies-words` | check | the words that no page defines, all of them | `running/bodies/host.gl` |
| `bodies-others` | check | the kinds of nodes that chapters 3.5 and 3.6 leave to others, or that no body has: "nowhere" in the third column | the grammar's list of kinds, the bodies of the tree, and `running/bodies/apart.txt` |
| `bodies-elsewhere` | check | the procedures that a page takes from the other pages of 3.5 and 3.6, with a link to the page in the third column | the pseudocode |
| `bodies-planted` | check | mistakes of `running/bodies/planted.txt` | the made programs, which show each of them |
| `arms-written` | check | a function `f` with a match, a loop over an iterator, a `yield` or an element, and its body in the unit in one line. `running/arms/made.txt` has the declarations that it can use | the unit, and the pseudocode of chapters 3.5 to 3.9, which `running/bodies` runs |
| `arms-written` | fence | such a function. What it becomes is shown below it | the same |
| `arms-read` | check | a body in the unit piece by piece, all together the whole of it, and what each is. `arms-read above` is of the listing above the table, `arms-read F` of the function `F` of `running/main.gl` | the unit |
| `arms-change` | fence | `arms-change PAGE`: lines of the pseudocode on `pages/bodies/PAGE.md`, where one with `- ` before it goes, and one with `+ ` comes | the lines are on that page once, and the changed pseudocode is compared |
| `arms-facts` | check | the fields that only the pages of 3.7 to 3.9 read of what the checker left. All tables together have each once | the pseudocode, and `running/arms`, `loops` and `elements` |
| `arms-elsewhere` | check | the procedures that a page takes from other pages of 3.5 to 3.9, with a link to the page in the third column | the pseudocode |
| `arms-planted` | check | mistakes of `planted.txt` in `running/arms`, `loops` and `elements` | the made programs, which show each of them |
| `arms-faults` | check | what the compiler does otherwise than the pages say. All tables together have each once | `running/arms/faults.txt` and `broken.txt`: the compiler still does it |
| `stmts-steps` | fence | `main`, or statements: each statement of the walk with the names that it declares | the pseudocode, run |
| `stmts-paths` | fence | a function: each statement with the paths that are narrowed before it | the same |
| `stmts-tails` | fence | a function: each last expression, what it is the value of, and the type that is wanted | the same |
| `stmts-part` | fence | lines that a page adds to the pseudocode of another one | `running/stmts/changes.txt`, whose changes are made before the pages are run |
| `types-graph` | directive | `{{types-graph NAME... in FILE \| CAPTION}}`: the checker's records of types as a drawing | the checker |
| `typedata` | stage | `typedata NAME...`: the same as lines of data | the checker |
| `scopes` | stage | `scopes FUNC`: the scopes around the body of a function, with their names | the checker |
| `names` | stage | `names FUNC` or `names Type.name`: the names in a function, and what each use stands for | the page's steps, which are held to the checker |
| `frame-facts` | check | the facts of an operation that the steps of 4.21 ask for, and the flag that says each | the steps |
| `frame-places` | check | the variables of `price` in `running/frame.gl`, their offsets, and their distance from SP on two machines | the bytes of its instructions |
| `frame-state` | check | the fields of the records of 4.21 | the program that reads a function for the steps |
| `funcnum-bounds` | check | the bits of the number of a failed bounds check | the function that makes it |
| `funcnum-limits` | check | names and values | the constants of `internal/abi` |
| `grammar-parses` | check | a sample, and "taken" or "refused" | the parser |
| `grammar-reads` | check | an expression, what it is read as, and a kind of node that shows it | the parser: the tree has this kind, and no other of the column |
| `nodeviews-gives` | check | a statement, a function of a view, and what it gives | the views of `compiler/lib/ast` |
| `objread-text` | check | the text before and after the contents of a member | every archive of the tree |
| `ops-float` | check | a comparison of two floating-point numbers, and the flags after it | the formulas, on both machines |
| `pathrules-roots` | check | the first names of the paths of the base layer | the compiler's two lists |
| `plan-needs` | check | a milestone, a target, `near` or `everything`, and the chapters | the plan, by the steps of the page |
| `plan-optional` | check | optional chapters, and what is lost without them | the plan has these optional chapters and no others |
| `plan-passed` | check | the chapters that a target passes over, and those in their place | the steps that make the tables of milestones |
| `plancontract-blocks` | check | a program of the language reference, by its kind and a piece of its text; its files, and its output | the reference |
| `plancontract-files` | check | the lines of a program of the language reference, and its files with their bytes | the reader of the reference |
| `planfirst-both` | check | a statement, and whether the first subset has it by its grammar and by its constructs | the reader of grammars with the page's grammar, and the patterns |
| `planfirst-constructs` | check | constructs; `program` for those of the running program, `library` for what the least library adds | the two files |
| `planforms-has` | check | a file or a statement, and its constructs | the patterns, on the tree of the compiler's parser |
| `planforms-kinds` | check | the kinds of nodes that no pattern names | the source |
| `planforms-notation` | check | a pattern, what it means, code that it fits and code that it does not | the program that follows the patterns |
| `plannames-has` | check | a file or a statement, and the predeclared names that it uses | the steps of the page, on the tree of the compiler's parser |
| `plansubset-layers` | check | constructs, and the layers T, L and R that have them | every file of the toolchain |
| `plansubset-never` | check | `forms` or `names` that no file of the toolchain has | every file of the toolchain |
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
| `arm64enc-function` | directive | `{{arm64enc-function NAME \| CAPTION}}`: a compiled function of the running program, each instruction with its case and its base word | the page's formulas and the compiler |
| `rules` | directive | `{{rules FILE \| OPERATIONS :: FIRST :: LAST}}`: the rewrite rules of a file for these operations, `Add(8\|16) Sub*`, or those from the one that starts with `FIRST` to `LAST` (`$`: the last). Every rule has to be on one page, and those of an operation in their order | `rules/text` |
| `arm64-case` | fence | the formula of a case of the assembler's table, by its number | `glossasm`, for the example of each row |
| `arm64-def` | fence | a function that such formulas use | the same |
| `arm64enc-list` | fence | a function in assembly, with a note for some lines; `:` stands before what the assembler adds | the page's layout and `glossasm` |
| `descriptor` | stage | `descriptor TYPE`: the whole descriptor of a type | an executable for Linux |
| `dwarf` | stage | `dwarf unit`, `dwarf lines`, `dwarf lines FUNC`, `dwarf frame`, `dwarf frame FUNC`: debug information with its bytes | an executable |
| `function` | stage | `function FUNC`: the runtime's record of a function, and the offsets behind it | an executable for Linux |
| `unitform` | stage | `unitform Obj NAME`, and `Body`, `ObjExt`, `ObjDict`, `Name`: an element of the unit with the fields that page R.7 gives it | the unit |
| `unitsite-config` | check | the lines of an `importcfg` file, an import, and the file it is read from, or "refused" | `glossc`, and the pseudocode; the table shows every step of it |
| `unitsite-fields` | check | a type, and the fields of the struct that it is laid out as | the pseudocode of 3.2, whose export data has the compiler's bytes |
| `unitsite-names` | check | declarations, and the names (with the values of what is added) in their export data | the pseudocode of 3.3, whose export data has the compiler's bytes |
| `unitsite-records` | check | the records that a checked package is given as, and their fields | what the pseudocode of 3.2 and 3.3 reads of the packages it is run on |
| `unitsite-relies` | check | the files that know the layout of enums, unions and tuples | the files of the tree with one of its notes |
| `unitsite-seen` | check | declarations of a package `kit`, those of one that imports it, and what is said of the second, or "accepted" | `glossc` |
| `unitsite-slots` | check | declarations, the first enum's slots, and the notes of its variants | the pseudocode of 3.2, whose export data has the compiler's bytes |
| `unitsite-types` | check | declarations, and the elements of the section `Type` in order: the code, or the kind of a basic type | the pseudocode of 3.3, whose export data has the compiler's bytes |
| `unitsite-words` | check | the words that the pseudocode of 3.2 to 3.4 takes from elsewhere | the pseudocode uses each, no page defines it, and the table has it once |
| `unitsite` | stage | `unitsite laid NAME`: the fields a type is laid out as; `names`: the objects of the export data; `found WORD`: what the reader finds, the lines with this word; `config`: the program's `importcfg` | the pseudocode of 3.2 to 3.4, after its export data was compared with the compiler's |
| `look` | link | `[[look:7]]`: a look-ahead rule | `grammar/lookahead.txt` |
| `arm64enc-case` | link | `[[arm64enc-case:27]]`: the formula of a case | the page R.21 |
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
| `exprs-climb` | fence | an expression, and the steps in which its operators are read | the pages' pseudocode, which is run |
| `exprs-tree` | fence | an expression on each line, and its tree as boxes | the parser |
| `maps` | fence | a figure of a map in memory: see `gen/mapsshow.gl` | a map that the runtime made |
| `maps-loop` | fence | a loop over a map, step by step | the same |
| `relations-answers` | check | `relations-answers QUESTION`: types of `running/relations.gl`, and the answer to `identical`, `assignable`, `lookup` and the other questions of `gen/relationsask.gl` | the compiler's functions, and the pages' pseudocode, which is run |
| `relations-kinds` | check | the kinds of the checker's records, and their fields | the source; the pseudocode reads no others |
| `relations-misses` | check | a program that the compiler accepts and should not, and how it ends | the program is run |
| `relations-tags` | check | a field as it is declared, and its notes | the compiler's function, and the pseudocode |
| `relations-order` | check | the steps in which the procedures of 2.3 to 2.5 can be written: none calls one of a later step, and each belongs to one | the pseudocode |
| `relations-declared` | directive | `{{relations-declared NAME... \| CAPTION}}`: declarations of `running/relations.gl` | the file |
| `relations-steps` | fence | `relations-steps QUESTION PROCEDURE...`: the calls of these procedures while the question about the types in the body is answered | the pseudocode, run |
| `regalloc` | directive | the steps of the second allocator for a function: see `gen/regallocshow.gl` | the second allocator, which is held to the compiler's |
| `regalloc-edges` | directive | the moves on an edge | the same |
| `regalloc-live` | directive | the values that live at the end of a block | the same, and the compiler's |
| `regalloc-uses` | directive | the distances to the next use | the same |
| `pkgbits` | stage | `pkgbits marked SECTION N`: an element of a file with markers | the export data |
| `pkgbitsmove` | stage | the steps that make export data from the unit | export data, equal to the compiler's |
| `seams-args` | check | the text of a file, and its words | the toolchain's own packages, asked by `running/seamsprobe.gl` |
| `seams-flags` | check | words, and what the flags of a tool are after them | the same |
| `seams-hash` | check | a text, two forms of its hash and its CRC-32 | the same |
| `seams-order` | check | a number in 2, 4 and 8 bytes, in both orders | the same |
| `seams-random` | check | what is asked of the random numbers, a seed, and the answer | the same, and the page's boxes |
| `seams-room` | check | a size, a count, and for how many room is made | the same packages |
| `seams-sorted` | check | keys, and their places after the unstable sort | the same, and the page's boxes |
| `seams-split` | check | the value of a flag that is a list, and its words | the same packages |
| `seams-status` | check | an exit status, and the tools that end with it | the tools, run with each of these mistakes |
| `seams-ties` | check | a list, its order, and the function that sorts it | the source |
| `seams-uvarint` | check | bytes, and the number read without a sign and with one | the same packages as `seams-args` |
| `seams-verbs` | check | a pattern, a value and the text | the library's `fmt`, and the patterns in the source |
| `seams-heap` | fence | a heap after each of its steps: entries `NAME:DEPTH`, then lines `init`, `pop` and `push NAME:DEPTH` | the page's boxes |
| `seams-free` | check | what is changed in a unit, and whether the archive is the same | the real back end |
| `seams-moved` | check | what is changed in an archive, and what program comes of it, for `main` and for two packages that are imported | the real linker |
| `seams-refused` | check | what is wrong in a unit or an archive, the status and a part of the message | the same |
| `seams-judged` | check | an `ERROR` comment, the messages on its line, and how it is judged | the functions of `tools/bin/testgloss`, also for 600 made cases |
| `seams-patterns` | check | what occurs in the expressions of `ERROR` comments | the language tests |
| `seams-kinds` | check | the first lines of the language tests | `tools/bin/testgloss`, and the tests |
| `seams-shaken` | check | the settings under which the runtime is tested | `scripts/check-runtime.sh` |
| `tree-breaks` | check | the inside of a function, what its `break` ends, and whether something is passed on the way | the compiler's `breakTarget` |
| `tree-configs` | check | a line of an import configuration, and what the compiler says of it | `glossc` |
| `tree-front` | check | a command line of `glossc`, its status, what it prints, and whether a unit is left behind | `glossc`, and the steps of 1.1 done by the generator |
| `tree-notnames` | check | the kinds of tokens that are no names in a declaration | the source |
| `tree-quotes` | check | the text of a token, and what a dump of the tree has for it | the compiler's dump, and that of the second builder |
| `tree-sums` | check | a sum of the views, how many kinds of nodes are in it, and which | the source |
| `tree-tails` | check | the inside of a function, and the statement that gives it its value, or none | the compiler's `tailOf` |
| `tree-trims` | check | a list of `-trimpath`, the name of a file, and what it becomes | the steps of 1.1, and the compiler's function, on made lists too |
| `tree-unread` | check | why a file cannot be read, and what the compiler says for a source file and for a response file | `glossc`, and the steps of 1.1 |
| `tree-words` | check | the text of a response file, and its words | `glossc`, and the steps of 1.1 |
| `tree-dump` | fence | the dump of the tree of a small source: `tree-dump [bytes]` | the second builder, which is held to the compiler's parser |
| `tree-lists` | fence | the lists of nodes and children of a small source. `root=4 of=14,15 tokens=13` are what the text says of them | the same |
| `tree-moves` | fence | moves of the builder, each on a line, and the dump of what they make of the text behind the name | the second builder |
| `tree-steps` | fence | the moves that make the first node of a kind, with what is pending after each: `tree-steps KIND [bytes]` | the same, with moves worked out from the compiler's tree |
| `tree-view` | fence | what the functions of a view give for a piece of code: `tree-view FnDecl` | the compiler's views |
| `decls-answers` | check | a sample with a § before a token, and what a procedure of the pages answers there; its name follows | the pseudocode of 1.5 and 1.6, run |
| `decls-base` | check | directories, and whether files in them have channels, `unsafe` in a type, and fields without a name | every file of the tree |
| `decls-files` | check | a whole file, and "taken" or "refused" | the parser, and the pseudocode, run |
| `decls-without` | check | a file, and what comes of it with the compiler's parser and with the pages' without the lines that can be left out | the parser, and the pseudocode, run |
| `decls-today` | directive | `{{decls-today PROC \| CAPTION}}`: a procedure without its lines for older Gloss | the pseudocode |
| `decls-shapes` | check | a type, and the kinds of the nodes in its tree | the parser, and the pseudocode of 1.6 |
| `decls-state` | check | the variables that the parser of 1.5 keeps | the pseudocode |
| `decls-scan` | fence | `decls-scan PROC VARIABLE...`: what a look ahead does at each token of a sample, from the § on | the pseudocode, run |
| `decls-steps` | fence | which procedure reads which token of a sample | the same |
| `decls-tree` | fence | a sample, and its tree from the first node of a kind on | the parser; the pseudocode has to give the same |
| `errors-counts` | check | a number of errors, and how many files have so many when one token of the running program is left out. `errors-counts TEXT`: only the tokens with this text | the parser |
| `errors-first` | check | a file, and all that the parser says of it, in order | the parser |
| `errors-foreign` | check | a file, and code that is in the text for the parser, or "unchanged" | the rewrite of foreign code |
| `errors-older` | check | a file, and "older" or "today's" | `usesSemicolons` |
| `errors-parts` | check | a set of `grammar/recovery.ebnf`, and its tokens | the file, which `gloss run ./grammar` holds to the parser |
| `errors-program` | directive | `{{errors-program NAME \| CAPTION}}`: a program of `running/`, and the text that the parser reads of it | the rewrite, by the page's steps and by the compiler |
| `errors-rules` | directive | `{{errors-rules SECTION}}`: the rules of a section of `grammar/recovery.ebnf`, with what the parser says of each sample | the parser |
| `errors` | fence | a file with what the parser says of it below each place. `edit`: lines of the running program to be changed, `- old` and `+ new`; `tree=KIND`: the first node of the kind | the parser |
| `errors-columns` | fence | `errors-columns WORD WORD`: a file with foreign code, and where the words are before and after the rewrite | the compiler |
| `errors-rewrite` | fence | a file with foreign code, and the text that the parser reads | the compiler |
| `contract-assembly` | check | a record, and its fields that assembly names, on both processors, and on one | the runtime's files in assembly |
| `contract-declared` | check | a construct, the function that it calls, the compiler's declaration, the types to fill in, the result, and the runtime's declaration | the compiler, and the source |
| `contract-ends` | check | the functions that never return | the names in the code generator |
| `contract-facts` | check | the size, the alignment, the class and the registers of the plain types | the table by which the page's steps choose a function |
| `contract-layers` | check | the directories of the layers, and from which others each imports | the imports of every package of the tree |
| `contract-lengths` | check | the lengths of arrays that are names, their values, and a field with each | the arrays of all records that the four hold |
| `contract-linked` | check | names that the linker gives to the runtime | the source of both |
| `contract-may` | check | the kinds of packages, and what they may write | the compiler's functions, for every package and made paths |
| `contract-moves` | check | the changes of a task's state, and the functions that make them | the source of the runtime: these and no others |
| `contract-needed` | check | fields of a record, and functions that write them; its name follows | the compiler's checker, as on page R.31 |
| `contract-plain` | check | types, their size and alignment | the compiler |
| `contract-processors` | check | the states of a processor, and who sets them | the source of the runtime |
| `contract-reached` | check | a symbol in assembly of the library, the mark of its declaration, and whether a program may refer to it from Gloss and from assembly | the page's steps, and the linker |
| `contract-refused` | check | a path, a file, and what the compiler says, or "accepted" | the whole compiler, front end and back end |
| `contract-registers` | check | the registers with one purpose, and their names | the constants of the two assemblers |
| `contract-types` | check | the types of the compiler's declarations, and the registers they take | every type of the declarations has a row |
| `contract-variables` | check | variables that compiled code reads, and their types | the source of the runtime |
| `contract-wrappers` | check | a function, its calling convention, and that of its wrapper | the page's steps, which are held to the compiler |
| `contract-steps` | directive | `{{contract-steps RECORD MACHINE FIRST LAST \| CAPTION}}`: how the offsets of a record of the runtime are worked out | the page's steps, which are held to the compiler |
| `contract-barriers` | stage | what the compiler says of a file that is compiled as a part of the runtime | the compiler |
| `contract-snapshot` | stage | what the runtime prints of its tasks, threads and processors | a recorded run, and new ones, by the page's six rules |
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
| `btypes-hashes` | check | a type, its text for symbols, and its hash | the back end's own functions, called by `running/btypesprobe.gl` |
| `btypes-inlined` | check | bases, positions and inlined calls, and the positions that come of them | the same |
| `btypes-kinds` | check | every kind of type of the back end, with its number | the source |
| `btypes-layouts` | check | a type, and columns of what is worked out of it: `Size`, `Alignment`, `Offsets`, `Class`, `Pointers`, `Words`, `Whole registers`, `Float registers`, `In an interface`. `gen/btypestables.gl` says how types are written | the back end's own functions |
| `btypes-marks` | check | the marks of a position | the source |
| `btypes-masks` | check | a type of `running/btypes.gl`, its words that are pointers, and the mask | the descriptor in the object file |
| `btypes-packages` | check | the packages that only the back end has: path, prefix, name | the source |
| `btypes-pairs` | check | two types, whether they are identical, and by the strict rule | the back end's own functions |
| `btypes-texts` | check | a type, and its three texts | the same |
| `btypes-words` | check | a line, a column and marks, the place, and how it is printed | the same |
| `backsteps` | stage | `backsteps TYPE`: the steps that work out the size of a type of `gen/btypestables.gl` | a program that does what the page says, held to the back end's |
| `backtype` | stage | `backtype NAME...`: types of a program as the back end has them, with sizes, classes and fields | the back end, which reads the program's unit |
| `nodes-address` | check | an expression, the node for its address, and which variables are marked | the second maker of nodes, which was compared with the compiler's |
| `nodes-addressable` | check | operations, and whether they have an address | the operations that the function of the source names |
| `nodes-answers` | check | a question that every node answers, and the structs that do not give the empty answer | the source |
| `nodes-asked` | check | ways to name functions for `-d=astdump` | the examples are tried by the page's rule |
| `nodes-classes` | check | the classes that a name can have | the source |
| `nodes-closures` | check | names of functions that have none | the page's rule |
| `nodes-declared` | check | parameters, results, variables that are added, and the names in `dcl` | the same |
| `nodes-forms` | check | operations, the source text of a node whose fields are names, and the flags or missing fields it needs. Every operation with a form has a row, and every flag that changes it | the second printer, which is held to the compiler's |
| `nodes-functions` | check | functions of `running/nodesnames.gl`, and the names that the back end gives them | the compiler |
| `nodes-levels` | check | how tightly each operation binds | the source |
| `nodes-same` | check | the operations of two equal expressions | the operations that the function of the source names |
| `nodes-titles` | check | the titles of `-W=2` | the compiler |
| `nodes-typed` | check | the functions that make a node with its type | the source |
| `nodes-written` | check | how an operation is written, and which are | the source |
| `package-calls` | check | a file, and the functions `Gloss_...` of the prelude that the front end calls for it | the names in its unit |
| `package-core` | check | the `pub` names of `internal/core`, all in the first column | the source |
| `package-flags` | check | a file, a part of what is said of it, and the marks of that diagnostic | the checker, for a file outside of the tree |
| `package-functions` | check | the attributes that only functions have, in one cell | the checker's list, and that of the pages' program |
| `package-judges` | check | an attribute, a condition, and what is said | the messages of the pages' program, which is compared with the checker |
| `package-lacks` | check | a prelude, a file, and what the compiler says of it with that prelude | `glossc`, run on both |
| `package-late` | check | a question that the checker puts off, a file, and what is said of it | the checker, the number of such places in its source, and the order of the answers |
| `package-links` | check | the `#` forms that go to the linker, in one cell | as `package-functions` |
| `package-older` | check | a kind of node, a condition, a place, and what is said | as `package-judges` |
| `package-order` | check | a step of the checker, what it goes by, a file that is wrong there, and what is said | the checker: every two rows are put at one place of two files with one name, and the first message is that of the earlier step |
| `package-push` | check | a statement that calls `push`, and whether an `append` or a call is written for it | the names in the unit |
| `package-says` | check | an import path, files with their names, and all that is said, or "accepted" | the checker, to the letter and in the order |
| `nodes-source` | directive | `{{nodes-source FUNC STEP \| CAPTION}}`: the statements of a function after a step of `ir`, as source text | the second printer |
| `nodes-walk` | directive | `{{nodes-walk FUNC STEP \| CAPTION}}`: the nodes of a function in the order of a walk | the tree that `-W=2` prints |
| `ssaabi-numbers` | check | a constant, and its value | the constants of `internal/abi` |
| `ssaabi-others` | check | the registers without an argument, and what a call does to them; `ARM64` or `AMD64` | the compiler's tables of registers and operations |
| `ssaabi-parts` | check | types, and the offsets and sorts of their parts | the page's rules, which are held to the compiler's package |
| `ssabreak-keeps` | check | the sorts of what an operation keeps, and which of `aux` and `auxInt` may be there | the arms of the compiler's checker |
| `ssabreak-never` | check | why, and a message of the SSA checker that cannot come up | the messages of the source, in their order |
| `ssabreak-rules` | check | a rule of the SSA checker, and its message | the same, and a mistake for each that the page's checker refuses by this rule |
| `ssabreak-sizes` | check | operations with N and M in their names, and the values of both | the compiler's checker, and the page's |
| `ssatext-forms` | check | the sorts of what an operation keeps, an example, and its text in a dump | the page's writer, which is held to the dumps; the sorts are all that an operation has |
| `ssatext-magic` | check | constants without a number, their operation, and the number they are looked up under | the source |
| `ssatext-required` | check | passes that a compiler needs | the source |
| `ssatext-types` | check | types, and their texts in a dump | the dump of `running/ssatext.gl` |
| `ssaabi` | fence | structs and a function: where its parameters and results are on both machines | the page's rules |
| `ssaabi-trace` | directive | `{{ssaabi-trace FUNC \| CAPTION}}`: the bytes that tell a trace where the arguments are | the page's rules, which are held to the compiler's output |
| `ssatext-passes` | directive | `{{ssatext-passes FUNC [plain] \| CAPTION}}`: the passes that change a function, with its size after each | the dumps |
| `rulesch-combos` | check | the instructions of which products by a constant are made, with their costs | the source, in its order |
| `rulesch-conditions` | check | each condition of arm64, when it holds, its opposite, and what it is for exchanged operands | the source, and all 16 flags |
| `rulesch-counts` | check | what is counted of operations, registers and recipes, and how many there are | the tables of operations, and the second engine |
| `rulesch-expands` | check | a rule with alternatives, and the rules it stands for | the second engine's reader |
| `rulesch-gives` | check | code as it stands in rules, and its value; the machine follows, amd64 if none does | the second engine, which is held to the compiler |
| `rulesch-kinds` | check | what an operation keeps beside its arguments, and the types a rule sees | the rule compiler's list |
| `rulesch-ops` | check | operations, and what each of the functions named after the check does with them; an empty cell if it does not name them. `AMD64` or `ARM64` before the functions leaves out the operations of the other machine | the functions in the source |
| `rulesch-names` | check | what the code of a rule reads by a dot | the rules: each is there, and no other |
| `rulesch-fit` | directive | `{{rulesch-fit FUNC PASS vN RULE \| CAPTION}}`: the search for a match, step by step | the second engine |
| `rulesch-tour` | directive | `{{rulesch-tour FUNC PASS \| CAPTION}}`: the walk round the tree of dominators, and the table over it | `gen/ruleschgraph.gl`, on the compiler's blocks |
| `rulesch-trace` | directive | `{{rulesch-trace FUNC PASS :: FIRST :: LAST \| CAPTION}}`: the rules that a pass applies, in their order | the second engine, whose result must be the compiler's |
| `rulesch-tree` | directive | `{{rulesch-tree FUNC PASS \| CAPTION}}`: postorder, dominators and loops of each block | `gen/ruleschgraph.gl`, on the compiler's blocks |
| `rulesch-set` | fence | a sparse set, changed line by line | the steps of the page |
| `methods-names` | check | a package, and all its functions with hidden names, each with its type | the checker, and the steps of 2.17 |
| `methods-calls` | check | declarations, an expression with a call, and the extension method that is called with its types, or a part of the message | the same |
| `methods-gets` | check | a package, and the methods that its types get of interfaces, or a part of a message | the same |
| `info-names` | check | a file, and all names in it: those in `defs`, those in `uses`, those in neither | the checker, and the rules of the page, which are held to every name of all packages |
| `info-patterns` | check | a file, a pattern in it, and its entries in the tables of `Info` | the checker |
| `info-gives` | check | a file, a table of `Info`, and some of its entries, as the stage `info` writes them without the places. No entries: the table is empty | the checker |
| `info-keys` | check | a table of `Info`, and the kinds of nodes that have an entry in it | the tables of all packages of std and the front end, and of the programs that test the compiler |
| `info-read` | check | a table of `Info`, and the directories of `compiler/lib` that read it | the source |
| `info-skipped` | check | why, a file, and nodes that have no entry in `types`; after "but" those that have one | the checker, and the rules of the page, which are held to all packages |
| `info` | stage | `info TABLE`: a table of `Info`, a line for each entry | the checker |
| `build-bounds` | check | the numbers with which a failed check of an index says what failed | the source |
| `build-marks` | check | the marks on variables that no text of the SSA shows | how often the source sets each, and the steps of the pages |
| `build-outside` | check | the words of a tree that the pages leave out | the words by which functions are left out of the comparison |
| `build-procs` | check | a page, and those of its procedures that other pages use | the steps of the pages |
| `build-ssa` | directive | `{{build-ssa FUNC [on MACHINE] [in FILE] [:: FIRST [:: LAST]] \| CAPTION}}`: what the pages build of a function, in the form of build/text. FIRST and LAST are how the lines begin, behind the position | the steps of the pages, whose result is the compiler's |
| `build-state` | check | the names that the steps share, by the first column | the names that the reader of the steps knows |
| `build-words` | check | the words of a tree in text form | `running/build/tree.gl`, which writes them |
| `buildtree` | stage | `{{dump buildtree FUNC}}`: the tree that SSA is built of, in the form of build/text | `running/build/record.gl`, which is the compiler with that one addition |
| `callorder-words` | check | the words that a line of callorder/text can have | `running/escape/tree.gl`, which writes them |
| `escape-graph` | directive | `{{escape-graph FUNC [in FILE] \| CAPTION}}`: the locations of a function with what flows into each, and what is known of each at the end | the steps of the pages, whose result is compared with the compiler's |
| `escape-limits` | check | a limit by its name in the compiler, what it is, and what it is with `-smallframes` | the source |
| `escape-marks` | check | the marks of a location, by the first column | the source |
| `escape-says` | check | a function `fn f(...)`, and the lines that `-m` writes of it | the compiler |
| `escape-messages` | stage | `{{dump escape-messages [WORDS]}}`: the lines of `-m`; with WORDS those that have one of them | the compiler |
| `escape-once` | stage | `{{dump escape-once FUNC...}}`: which variables of these functions are set once, and what is known of their values | the compiler |
| `escape-order` | stage | `{{dump escape-order}}`: the groups of the call graph, in their order | the compiler |
| `escape-tree` | stage | `{{dump escape-tree STEP FUNC}}`: a function in the form of callorder/text, where STEP is `loops`, `turned`, `escape` or `after`. `STEP types` has the types, the places and the functions of other packages | `running/escape/record.gl`, which is the compiler with that one addition |
| `parts-needed` | check | how rules begin, that every function needs to come through the lowering | the steps of 4.13 with these rules only: each function is lowered, and without any one of them some is not |
| `parts-often` | check | how often rules were applied, how they begin, and what they do | `measured/parts.txt` |
| `parts-pieces` | check | a kind of type, what makes a value of it, and what selects its pieces | the steps of the page |
| `parts-topics` | check | a topic, its operations, and three counts of its rules | the text of the rules, each in one row, and `measured/parts.txt` |
| `parts-words` | check | the words of a function in text form | `running/parts/hook.gl`, which writes them |
| `lower-classes` | check | the classes of the scheduler: number, name in the compiler, what is in it, why | the constants in the source, in their order |
| `lower-facts` | check | the facts of operations that the steps of 4.18 and 4.19 ask for | the steps of the pages |
| `lower-least` | check | the parts of the least set of lowering rules, and how many lines each has | the text of the rules; `gen/lower.gl` lowers made functions with them alone |
| `lower-ideas` | check | ideas, a rule of arm64 for each, and `applied too` or `not applied`: what becomes of the rule if something else needs the inner value | the text of the rules, and the case `idea-N` of `running/lower/rules.txt` for row N, which the compiler's pass and the pages' rules lower |
| `lower-left` | check | the general operations that may stay after lowering | `checkLower` in the source |
| `lower-state` | check | the records that the steps of 4.18 and 4.19 work on, with their fields | the reader of functions, `gen/lowertext.gl`, and the steps of the pages |
| `lower-stays` | check | the operations that `tighten` never moves | the source |
| `stored` | stage | `{{dump stored FUNC PASS}}`: what `ssa` shows, with the values of each block as they stand in the list. The compiler prints values that have no order yet in another. PASS is one of those that `running/lower/text.gl` records | `running/lower/record.gl`, which is the compiler with that one addition |
| `phis-kinds` | check | a pass, and the changes of blocks that it asks for, in their order | the source |
| `phis-shapes` | check | the shapes of blocks in which other phis can be repaired, as conditions in words | the steps of the page, on the made functions of `running/phis-cases.txt` |
| `phis-words` | check | the operations of a list; `poor`, `nomark` or `divides` says which | the source |
| `phiscalls-steps` | check | a function of the runtime, and the values that stand for its call | the dumps of the maps; for the others the operations of R.20 |
| `phiscalls-switches` | check | the switch of the processor, and the operations that ask it | the values that the compiler makes |
| `phiscalls-types` | check | operations, what they give, and its type. Operations behind the name need not be met | the values that the compiler makes of a call of each intrinsic, for both machines |
| `phis-roots` | directive | `{{phis-roots FUNC VARIABLE \| CAPTION}}`: the blocks that the algorithm for large functions takes for a variable | the steps of the page |
| `phis-steps` | directive | `{{phis-steps FUNC \| CAPTION}}`: the reads that the simple algorithm resolves, in order | the steps of the page, whose result is the compiler's |
| `consts-gives` | check | a constant expression, its type, and its value in full, "none", or "refused" and a part of the message | the checker, and the pages' evaluator |
| `consts-near` | check | a value, and the bits of its nearest `f64` and `f32` | the same, and a program that prints them |
| `consts-says` | check | a value, and how a message has it | the same |
| `consts-default` | check | the untyped types, a constant of each, and its default | the checker's types |
| `consts-operators` | check | operators, and the kinds of constants on which they are defined | the checker, and the pages' evaluator |
| `consts-becomes` | check | an untyped type, and the types that its constants can be stored as | the same |
| `consts-ranges` | check | integer types, and the least and the greatest number of each | the same |
| `consts-takes` | check | a type or `default`, a constant, and "taken" or the whole message | the same |
| `consts-unions` | check | a union, a constant, and the member that it becomes | the same |
| `consts-computed` | check | declarations, and whether `A` is a constant or computed | the checker |
| `consts-values` | check | declarations, and the type and the value of `A`, or a message | the checker |
| `consts-messages` | check | a sample, the message with words in capitals, one text for a word that is there twice, and its place | the checker, with every message about 12,000 made expressions |
| `consts-steps` | fence | constant expressions, one on a line, and the operand of each of their parts | the pages' evaluator, which is held to the checker |
| `patterns-calls` | check | a tuple of enums or of `bool`, the arms in one of three forms, and how often `unmatched` is called, as it is on the page and without its two short cuts | the pseudocode, run |
| `patterns-messages` | check | the names that the pseudocode of 2.15 has for messages, and their texts | the pseudocode uses each; the texts are compared with the compiler's when it is run |
| `patterns-misses` | check | the type of a value, the patterns of the arms, and the case that none takes, or nothing | the search of the pages, which is run |
| `patterns-says` | check | a match in the function `ask` of `running/patterns.gl`, or a whole program, and all messages, or "accepted" | the compiler's checker, and the pseudocode |
| `patterns-search` | fence | the type of a value, and a pattern to a line. | the pseudocode, run: the calls of the search |
| `patterns-steps` | fence | a match in that function to a line | the pseudocode, run: the calls of `pattern` |
| `patterns-words` | check | words that the pseudocode of 2.15 takes from elsewhere | `running/patterns` has a function for each, and all tables together have every one once |
| `operands-gives` | check | an expression in the function `ask` of `running/operands.gl`, the type that is expected or nothing, and what the record has: the columns Mode, Type, Value and Conversion | the compiler's checker, and the pages' pseudocode, which is run |
| `operands-messages` | check | the names that the pseudocode of 2.10 has for messages, and their texts | the pseudocode uses each, and no other; the texts are compared with the compiler's when it is run |
| `operands-says` | check | statements in that function, or a whole program, and all messages, or "accepted" | the compiler's checker, and the pseudocode |
| `operands-steps` | fence | an expression in that function, a line each, with `TYPE <- ` before it if a type is expected | the pseudocode, run: the calls of `check` |
| `operands-words` | check | words that the pseudocode of 2.10 takes from elsewhere | the pseudocode uses each, no page defines it, and all tables together have every such word once |
| `callsch-says` | check | a statement of the function `ask` in `running/callsch.gl`, or a program, and the messages, or "accepted" | the checker, and the pseudocode of the pages, which `running/operands` runs |
| `callsch-gives` | check | an expression, the type expected of it, and its mode, type, value and conversion | the same two |
| `callsch-infers` | check | a call, the type expected of it, and its type arguments | the same two |
| `callsch-learned` | check | the steps of the inference of the call in the first column's title, and what each finds. `expected=T`: the type expected of the call | the pseudocode, step by step, and the checker's result |
| `callsch-messages` | check | the names and texts of messages on calls | the pseudocode uses each; an example gives each, with the checker's text |
| `callsch-words` | check | the words that the pseudocode on calls takes from elsewhere | `running/operands/calls.gl`, each once, and the pseudocode |
| `resolvepage-gives` | check | a package, with ` -- ` between its files, and what comes of it: lines as `{{dump declared}}` has them, and all that is said, or "accepted" | the checker, and the steps of chapters 2.7 and 2.8, which have to agree |
| `resolvepage-messages` | check | the short name of a message, the message with its words in capitals to be filled in, and a sample | the checker; the packages made at random bring no message that is not there |
| `resolvepage-binds` | check | a file, a name, and what the file's imports give it | the checker, and the steps of the page |
| `resolvepage-held` | check | a package, a generic type of it, and the type parameters that it holds by value | the steps |
| `resolvepage-boxed` | check | a program or package of the tree, and its boxed variants | the checker, for the whole library and the programs that test the compiler |
| `resolveplaces-table` | check | a directory of the page's example, an import written there, and the import path | `gloss list`, and the steps of the page |
| `resolveplaces-written` | check | a dotted path, and what its words say alone | the compiler's view of an import |
| `resolveplaces-tree` | check | directories of the tree, and their import paths | `gloss list`, by way of all imports of the tree |
| `declared` | stage | `{{dump declared [NAME ...]}}`: what a program declares, a line for each thing | the checker, and the steps of chapters 2.7 and 2.8 |
| `outline` | stage | `{{dump outline [NAME ...]}}`: the declarations of a program as those steps see them | the parser |
| `reading-conversions` | check | two types and the operation that converts the first into the second | `glossc -W=2` of a function that does it |
| `reading-itabs` | check | what is converted to an interface, and the two words that the node gets | `glossc -W=2` of a function that does it |
| `reading-selectors` | check | an expression with `p`, a `Point`, `q`, a `*Point`, and `s`, an interface, and its operation | `glossc -W=2` |
| `reading-structs` | check | a function `f` that returns a closure, and the struct of the closure | the trees after walk of `glossc -W=2` |
| `reading-texts` | check | a type, or a value of it, and how the dump of a tree writes the type | `glossc -W=2` of a function that has it |
| `reading-words` | check | words that the pseudocode of 3.18 to 3.20 takes from elsewhere | the pseudocode uses each, no page of the area defines it, and all tables together have every such word once |
| `resolvepage-order` | fence | a package, and the order in which its types are worked out | the steps, whose result has to be the checker's |
| `resolvepage-walk` | fence | a package, and the questions of the walk over what types hold | the steps, whose result has to be the checker's |
| `resolvepage-given` | fence | a package, and the graph of its type parameters | the steps, whose result has to be the checker's |
| `shapes-shared` | check | the constraint of a `T`, two arguments for it, whether they have one body, and the shape of the first | the instances that `glossc -W=2` prints for a function that is called with both |
| `shapes-methods` | check | the type of a receiver, a method, and the symbol of its function | the functions that `glossc -S` compiles for the programs in `running/shapes` |
| `shapes-words` | check | words that the pseudocode of 3.21 takes from elsewhere | the pseudocode, as for `reading-words` |
| `wrappers-frames` | check | the calls that `running/recovers.gl` defers, the functions on the stack with and without the mark `Wrapper`, and whether a panic is stopped | the marks in the dump of `glossc -W=2`, and what the program prints |
| `wrappers-words` | check | words that the pseudocode of 3.22 takes from elsewhere | the pseudocode, as for `reading-words` |
