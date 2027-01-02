# The plan of the site

This is what the site will hold when it is complete, chapter by chapter, and in what order it is written. It is for the people who write it. `README.md` has the format of a page and what is checked.

The aim is the owner's: "Someone who reads the entire site should be able to implement the project again on their own." So the plan has **211 chapters on 276 pages**, and **36 reference chapters**, written, whose 85 pages are made from the source. **167 chapters are required** to build a working Gloss again; 44 are optional, and each says what is lost without it. That is about 690,000 words, estimated from the sizes of the chapters.

The chapters are in reading order and in building order at once: none depends on a later one. Supporting chapters (system calls, testing, the prelude) stand where they are first needed, so their letters recur along the way.

The site's check holds this file to the tree and to the site. Every source a chapter names exists, no chapter comes before one it builds on, and each is in `pages/index.txt` under the same title or names the pages it was written as. A page says at its start which chapter it is, so this file and the index stay as they are when a chapter is written. `coverage.txt` says which chapter teaches each package.

| Part | Chapters | Pages | Required | Optional | Words, about |
| --- | --: | --: | --: | --: | --: |
| Language definition and plan (L) | 3 | 4 | 3 | 0 | 8,600 |
| 1 Reading source | 11 | 11 | 10 | 1 | 28,800 |
| 2 Understanding it | 18 | 24 | 18 | 0 | 61,700 |
| 3 Lowering | 42 | 65 | 34 | 8 | 128,700 |
| 4 SSA | 27 | 47 | 20 | 7 | 99,200 |
| 5 Machine code | 16 | 18 | 10 | 6 | 53,200 |
| The assembler's language (A) | 3 | 3 | 3 | 0 | 7,600 |
| 6 The executable | 20 | 22 | 13 | 7 | 57,200 |
| 7 Start-up | 10 | 12 | 10 | 0 | 35,600 |
| System calls (S) | 3 | 3 | 3 | 0 | 10,400 |
| 8 The runtime | 32 | 37 | 25 | 7 | 117,100 |
| The prelude and the core of std (P) | 6 | 6 | 6 | 0 | 17,600 |
| Building and caching (B) | 7 | 7 | 4 | 3 | 19,200 |
| Bootstrapping (Z) | 3 | 6 | 2 | 1 | 18,800 |
| Testing and debugging each stage (T) | 6 | 6 | 6 | 0 | 13,200 |
| Tools on the same trees (X) | 4 | 5 | 0 | 4 | 11,000 |
| **All** | **211** | **276** | **167** | **44** | **687,900** |

## What most threatens the aim

1. **Settled: the 8,389 rewrite rules say what the code does.** The rules are comments beside code that is edited by hand. `rules/` has them in short form, with a rule compiler in Gloss that makes the same code from them, token for token, and a compiler built from that code is the same, byte for byte (26 December 2026). `gloss run ./rules/check` keeps it so.
2. **What an operation computes, and its result type, are not in the compiler's source any more.** The result types are in `rules/ops/*.ops`, taken from the repository's history, for all 6,457 operations. What an operation computes was only in that history (the parent of 5ca6703f12). R.12 to R.14 now have it, as formulas that the site's check runs against the compiler.
3. **Two grammars are missing:** function bodies in the unit, and Gloss's syntax as the compiler parses it (the editor's tree-sitter grammar is a separate, second description). Both must be written, and checked by a decoder and a sentence generator made from the pages.
4. **No one has built Gloss from nothing.** The first binary came from a Go fork. The smallest runtime (7.10) and the first compiler (Z.1) are new work, and the site has the code of both. The step after them, from a compiler for a small subset to one that can compile the toolchain, is long, and only a reader who takes it can show that nothing is missing.
5. **The tests of instruction encoding are thin.** That the toolchain rebuilds itself says nothing about instructions it never uses. Every table row needs one assembled example and an independent disassembler.
6. **The source moves.** Every number, table and dump on a page must come from the source by script, and the site's check must fail when it no longer does.

## What the owner has decided

- **amd64 is taught in full**, not as a list of differences from arm64. Its chapters say everything a rebuild for that machine needs, in the order and the depth of arm64's, even where the two are alike: a reader may build for amd64 alone. They come after arm64's and are marked optional only because one machine is enough for a working Gloss; for a reader whose machine is amd64 they are the required ones, and arm64's are not. A chapter of the runtime that has machine code in it has the code of both.
- **The site includes a small first compiler as working code** (Z.1), beside the smallest runtime (7.10). Both are given whole, in pieces over their pages; the generator puts the pieces together, and the site's check compiles and runs them (`README.md`, "Code that readers copy").

## Milestones

What a reader can run after each group of chapters. "Real" means from the released toolchain.

| After | The reader has | The test |
| --- | --- | --- |
| 1.10 | a lexer and a parser | the same tokens and trees for every file of the tree |
| 2.18 | a checker | the same diagnostics, types and conversions for compiler/tests and std |
| 3.8 | a front end | its unit, given to the real back end, makes a program that prints "total 15.14" |
| 3.42 | the tree and its rewrites | the same trees as -W=2 before and after each step |
| 4.21 | the 26 required passes for arm64 | the checker is silent over std; dumps agree |
| 5.16, A.3 | an assembler and code generator | the same bytes for every function and .s file |
| 6.3 | a compiler | its archive links with the real linker and runs |
| 6.14 | a linker | the real objects linked by it run; then its own |
| 7.10 | the smallest runtime | area() prints its total with no collector and one thread |
| 8.27, 8.31 | the runtime | runtimetest, with 1, 2 and many processors |
| P.6 | prelude and core of std | std's own tests |
| B.6 | a build command | it builds the tree |
| Z.2 | Gloss | it builds itself twice to the same bytes |

Optional chapters can be read or skipped at their place. The exceptions to "optional" that matter: inlining (3.25) for speed, and the amd64 chapters (4.17, 5.6, 5.9, 5.13 to 5.15), which are the required ones for a reader who builds for amd64 in place of arm64.

## Rules for every page

- It says what comes in, what goes out, and the stage's place on the way. A section ends with how to test one's own version, from the chapter's entry here. No quizzes and no exercises.
- Required and optional are marked for the page and, where they differ, for the part of the page. An optional part says what is lost without it.
- Every dump of `area` and `main` is made by the site's generator from the tree's own toolchain, never pasted (`{{dump}}`, in `README.md`). A number that changes with the tree is measured, and named.
- Code is given in full wherever a rebuild must agree to the byte or to the instruction. Elsewhere the page has the data structure, the invariant and the algorithm.
- A function that quoted code calls is quoted too, or its page says what it does.
- A table that a rebuilder copies is held to the source by a check, or run through the compiler. If neither is possible, the page or `README.md` says so.
- What the compiler does wrongly is said to be wrong, with a check that fails when it is put right.
- A term is explained where it is first used and is in one glossary, `pages/glossary.md`, which all writers share.
- Pages built on code translated from Go keep its licence notice; so do the pages of rules and tables.

After a section is written, someone who has only its text builds the stage again. The lexer was the first: a lexer written from its pages gave the same tokens as the real one on 15,909 hidden inputs. The two places where its author had to guess were both functions that quoted code called and no page showed.

## How each chapter is tested

Gloss has seams where one side can be replaced: the list of tokens, the tree, the unit (the file that the front end writes and the back end reads), the object archive, the executable, and the packages of the runtime. A stage built from the site is put between real stages of the released toolchain, and its output is compared with the real one. This was tried by hand for two of them: a unit written by a separate program went through the real back end, its archive through the real linker, and the program printed "total 15.14".

Each chapter's entry has a line *Test* that says what to compare. These commands show the real state of a stage; on a page, `{{dump}}` shows most of them, for all three machines, and a block of commands is run by the check. `main.gl` is the running program, `$T` is `pkg/tool/` and the machine's name, such as `darwin_arm64`, and `area` is the function to look at. Use `-a`: messages are replayed from the build cache, and `GLOSS_SSAFUNC` is not a part of its key, so a second build may write nothing. `area` is copied into `main` in an ordinary build; `-gcflags='-N -l'` keeps it.

| Stage | Command | Shows |
| --- | --- | --- |
| Tokens | a `lex table` block of a page, or `syntax.tokenize` | each token with its place |
| Tree | `CSTFILE=/abs/main.gl gloss test -v -run TestDumpFile ./lib/cst`, in `compiler` | the nodes, indented |
| Syntax errors | `$T/glossc parse main.gl` | nothing, or file:line:column: message |
| Foreign rewrite | `DESUGAR=/abs/f.gl gloss test -v -run Desugar ./lib/check`, in `compiler` | the rewritten text |
| Checked types | `check.checkPackage`, as `gen/stages.gl` calls it | the tables of `Info` |
| Import configuration | `gloss list -deps -export -f '{{if .Export}}packagefile {{.ImportPath}}={{.Export}}{{end}}' main.gl` | a line for each package |
| A unit through the back end | `$T/glossc -p main -glossunit copy.unit -importcfg importcfg -pack -o main.a main.gl` | an archive. The front end does not run |
| The tree of the back end | `gloss build -a -o /dev/null -gcflags=-W=2 main.gl` | before inlining, escape analysis, order and walk, and after walk |
| Inlining and escape | `gloss build -a -o /dev/null -gcflags=-m=2 main.gl` | the cost of each function, and what goes to the heap |
| Every SSA pass | `GLOSS_SSAFUNC=area+ GLOSS_SSADIR=/abs/dir gloss build -a -o /dev/null main.gl` | 56 passes as text, and a page of HTML |
| Only the required passes | the same with `-gcflags='-N -l'` | 26 passes |
| The SSA checker | `gloss build -a -o /dev/null -gcflags=-d=ssa/check/on main.gl` | nothing when all is right |
| Live pointers | `gloss build -a -o /dev/null -gcflags=-live main.gl` | what is live at each call |
| Instructions and bytes | `gloss build -a -o prog -gcflags=-S main.gl` | also relocations and data |
| Tables by program counter | `gloss build -a -o /dev/null -gcflags=-d=pctab=pctospadj main.gl` | also `pctofile`, `pctoline`, `pctoinline`, `pctopcdata` |
| Assembler | `$T/glossasm -p main -I pkg/include -S -o add.o add.s`, in the tree | a listing with bytes; with `-debug`, the parsed instructions |
| Link by hand | `$T/glosslink -importcfg importcfg -o prog main.a` | a program that runs |
| Linker | `gloss build -a -o prog -ldflags=-v main.gl` | how many symbols, and how many are reachable; `-dumpdep`, `-debugnosplit` and `-benchmark=cpu` show more |
| Mach-O | `otool -h -l prog`, `codesign -dvvv prog`, `dyld_info -imports prog` | load commands, signature, library functions |
| ELF | `GLOSS_OS=linux GLOSS_ARCH=arm64 gloss build -o prog main.gl`, then `objdump -h -t prog` | sections and symbols |
| Package initialization | `GLOSS_DEBUG=inittrace=1 ./prog` | each package with its time |
| Scheduler | `GLOSS_DEBUG=schedtrace=1,scheddetail=1 ./prog` | processors, threads, tasks |
| Collector | `GLOSS_GC=1 GLOSS_DEBUG=gctrace=1,gccheckmark=1 ./prog` | a line for each collection, and a second marking to compare |
| Every command of a build | `gloss build -a -x -o /dev/null main.gl` | the commands, with the import configurations |
| The compiler by itself | `scripts/selfhost.bash` | that five tools are the same after another round |

## The chapters

Sizes: S about 1,200 words, M 2,400, L 4,000, XL 3,500 for each page. "After" lists the chapters it builds on. "Watch" is something writers and rebuilders get wrong.

### L. The language and the plan

**L.1 What you will build, and in what order** (required, S, 1 page)  
The whole path on one page, with area() and main() at every stage. The six places where one side can be swapped for a rebuild (tokens, tree, unit, object archive, executable, runtime packages). The milestones table below. How a page marks required and optional, and what "optional" costs. Targets: darwin/arm64, linux/arm64, linux/amd64; the text builds arm64 first, and amd64 after it in as much detail; which chapters a reader of amd64 alone can pass over.  
*Test:* The running program, built by the released toolchain, prints "total 15.14".  
*Sources:* `docs/history/selfhost.md`, `compiler/README.md`, `compiler/bin/glossc`

**L.2 The language, stated for an implementer** (required, L, 2 pages)  
Page 1: the reference's 14 sections as the contract, with an index from every rule to the chapter that implements it; how its blocks are tests (gloss, output, gloss-error, gloss-part). Page 2: the two subsets a rebuilder needs, as lists of constructs: the smallest that compiles the running program, and the one the toolchain's own source uses.  
*Watch:* The reference is linked, not restated. No list of the toolchain's subset exists today; it has to be made.  
*Test:* `gloss run ./tools/bin/refcheck` runs every block with whatever gloss is on PATH. The second subset must be computed by a script over the source (node kinds and names used), never written from memory.  
*After:* L.1  
*Sources:* `docs/reference.md`, `docs/compatibility.md`, `tools/bin/refcheck/main.gl`

**T.1 How a rebuild is tested: oracles and seams** (required, M, 1 page)  
Two situations: with the released toolchain (each stage of yours is put between real stages) and with none (Z.1). For each seam, the real output, the command that shows it, what must be equal to the byte and what only in meaning. The acceptance suites: compiler/tests (462 entries, with .out files and // ERROR comments), std's tests, runtimetest, the self-build fixed point. How to reduce a failing case.  
*Test:* Every command of the page is run when the site is checked.  
*After:* L.1  
*Sources:* `compiler/tests`, `compiler/lib/check/errorcheck_test.gl`, `tools/bin/testgloss`, `scripts/selfhost.bash`

**L.3 The plumbing under the toolchain** (required, M, 1 page)  
What the back end, assembler and linker assume: byte readers and writers, buffered output, memory-mapped files, byte orders, flags and response files, formatting, logging, temporary files. For each the interface and the guarantee callers use, so any library can stand in. The heap and pseudo-random helpers whose exact order affects output bytes.  
*Test:* Each package's own tests, run against the replacement.  
*After:* L.1  
*Sources:* `compiler/lib/internal/{stream,bufstream,bio,osfile,fmt,flag,binary,hash,log,bytesx,pathx,quoted,heap,prng,saferio,inflate}`

### Part 1. Reading source

**1.1 The front end in one page** (required, S, 1 page)  
glossc from arguments to unit: the `parse` subcommand, else frontEnd() then compile(). The exact order in frontEnd: scan arguments, refuse non-.gl files, 128 MB starting heap, parse every file, importer over importcfg, checkPackage, print diagnostics (ownOnly hidden under -dependency), exit 2 on an error, write the unit to $TMPDIR/glossunit-<pid>, put `-glossunit file` before the arguments, back end reads and deletes it. Exit 3 and one line for an internal error.  
*Watch:* A unit named by hand on the command line wins over the front end's own, and is then deleted. Keep a copy.  
*Test:* Exit statuses 0, 2, 3 and message format on three small files.  
*After:* L.2, T.1  
*Sources:* `compiler/bin/glossc/{main,front}.gl`, `compiler/lib/check/ice.gl`

**1.2 Tokens and the lexer** (required, M, 1 page)  
*Written:* [From bytes to tokens](pages/lexer.md) and the pages after it, to [Cost and tests](pages/lexer-cost.md). One idea on a page made 15 pages of 1.2 and 1.3.  
Token{kind, start, len}; the list covers every byte, trivia included, and ends with an empty EOF. Rule by first byte, longest match; upper-case first letter gives TypeIdent; characters outside ASCII in names, by the tables of Unicode; numbers (a '.' only before a digit, and no fraction after a dot: t.0.1), strings over lines, chars, block comments that do not nest, #forms; Error tokens. What is wrong with a number, an escape, a character or a name, as a list of messages with their places. Contextual words stay Ident, opaque becomes a keyword in a pass afterwards; which keywords may be names.  
*Test:* Token lists of every .gl file from both lexers are equal, and so are the messages; the texts joined give the source. `docs/internals/gen/lexer_model.gl` does this for a lexer made from the pages' own tables.  
*After:* 1.1  
*Sources:* `compiler/lib/syntax/{token,syntax,literal,semis}.gl`

**1.3 Lexer modes: templates and elements** (required, S, 1 page)  
*Written:* [Templates](pages/lexer-templates.md), [When < opens an element](pages/lexer-elements.md), [Inside an element](pages/lexer-modes.md)  
The three things the lexer remembers: brace depth, the depth inside each open ${, the open elements. TemplateHead, Middle and Tail. When '<' starts an element: the previous significant token does not end an operand, nor is a reserved word used as a name, and a letter or '>' follows. Content, tag and code modes.  
*Required or optional:* Templates are required (the running program has one); element mode only for JSX-like syntax.  
*Test:* As 1.2 over ui/ and docs/byexample, plus a<b, f()<3, return <div>.  
*After:* 1.2  
*Sources:* `compiler/lib/syntax/syntax.gl`

**1.4 The lossless tree** (required, M, 1 page)  
Flat lists of tokens, nodes and children; a node's children are one run; identity is the node's index. The builder: checkpoint, startNodeAt (a binary expression wraps its left side), finishNode. Invariants: bottom-up, root last, every token a leaf once, text(root) == source for any input, where trivia goes. The dump format.  
*Watch:* `>>`, `>=` and `??` are split while parsing, so the tree keeps the parser's token list, not the lexer's.  
*Test:* cst.dump of every file compared; the text invariant over mutated input.  
*After:* 1.2  
*Sources:* `compiler/lib/cst/{tree,kind,dump}.gl`

**1.5 Parsing declarations** (required, L, 1 page)  
The parser's machinery (nth, bump, eat, expect, remap, splitCurrent) and the grammar in EBNF for files, imports, modifiers, attributes, functions, generic parameters, struct, enum, interface, type, const and var, overload sets, impl, extend.  
*Test:* Dump comparison over std, prelude and compiler. A generator makes sentences from R.3's grammar and both parsers must accept them.  
*After:* 1.3, 1.4  
*Sources:* `compiler/lib/cst/parser.gl`, `docs/reference.md`

**1.6 Parsing types, and the '<' question** (required, M, 1 page)  
The type grammar, including the older forms the runtime layer uses. typeArgsAhead's scan to the matching '>' and typeArgsFollow's list of tokens that may follow; splitting closers; constant arguments and their smaller operator set.  
*Test:* Dumps of listed ambiguous snippets: f(a < b, c > d), List<List<int>>(), Array<int, N * 2>.  
*After:* 1.5  
*Sources:* `compiler/lib/cst/parser.gl`

**1.7 Parsing expressions** (required, L, 1 page)  
Precedence climbing with six levels: || and ??; &&; comparisons, is, matches; |>; + - | ^; * / % << >> & &^. Prefix and postfix chains, atoms, call arguments. Every look-ahead rule: arrow or parentheses, object or block, list or type, the header flag, the guard flag, keywords used as names.  
*Watch:* << and & are at the level of *, |> lies between comparison and +. The parser is the authority.  
*Test:* Tree shape for every ordered pair of operators; dump comparison.  
*After:* 1.6  
*Sources:* `compiler/lib/cst/parser.gl`

**1.8 Parsing statements, blocks and patterns** (required, L, 1 page)  
Statement and pattern grammar. The `;` rule (needed unless the statement ends in '}'; the last one without it is the block's value). Statement and value arms of match. How a file is judged to be the older line-ended kind is on [After the loop](pages/lexer-after.md). The base layer's select, go and goto (switch and fallthrough are refused everywhere).  
*Required or optional:* The base layer's forms are required only to compile the runtime as it is written.  
*Test:* Dump comparison over compiler/tests and docs/byexample.  
*After:* 1.7  
*Sources:* `compiler/lib/cst/parser.gl`, `compiler/lib/syntax/semis.gl`

**1.9 Syntax errors and recovery** (required, M, 1 page)  
Parsing never fails: one error at a position (and when there are two), the lexer's among them, Error nodes, closers left alone but for a loop that would not move. Every rule of the grammar with what it says and reads on a mistake, held to the parser by `gloss run ./grammar`. Where a missing ';' is reported; resynchronising at declarations; the "is a } missing above?" rule. Tailored messages for other languages' habits and for older Gloss.  
*Required or optional:* The tailored messages are optional.  
*Test:* The fuzz corpora of lsp/testdata must end with a lossless tree; `glossc parse` on every *_err.gl.  
*After:* 1.8  
*Sources:* `compiler/lib/cst/parser.gl`, `compiler/lib/check/oldforms.gl`

**1.10 Typed views over the tree** (required, M, 1 page)  
No second tree: each struct wraps a node and reads parts on demand, missing parts are None. The sums Decl, Stmt, Expr, TypeRef, Pattern. Rules the views own: `a, b T` groups, declaration groups, parts before and after a token. tailOf, breakTarget, hasElse, which later passes depend on.  
*Test:* Every node of the tree's sources belongs to exactly one sum or to a listed helper kind.  
*After:* 1.8  
*Sources:* `compiler/lib/ast`

**1.11 Foreign blocks and export fn** (optional, M, 1 page)  
A rewrite of the text before parsing that keeps every line: exact output for each declaration, the inserted ranges, and origin() which maps columns back.  
*Required or optional:* Without it there is no C interoperation from source.  
*Test:* DESUGAR=file with the package's Desugar test prints the rewritten text; compare.  
*After:* 1.2, 1.5  
*Sources:* `compiler/lib/syntax/foreign.gl`, `compiler/lib/check/foreign.gl`

### Part 2. Understanding it: types and checking

**2.1 The type model** (required, M, 1 page)  
Type and all its cases with their fields; List, Map and Array as other names of built-in types; Named with origin and arguments, and its lazy underlying type; how a type prints, which messages and exhaustiveness depend on.  
*Test:* Printed types of std's declarations from both checkers.  
*After:* 1.10  
*Sources:* `compiler/lib/types/types.gl`

**2.2 Objects, scopes and the predeclared names** (required, M, 1 page)  
Object cases and flags; Scope with lazy entries; the chain block, function, file, package, prelude, universe. Every predeclared name. Which hidden type holds the methods of string and of each number type. Package and its side tables.  
*Test:* Universe names and types printed and compared; definitions and uses of the running program.  
*After:* 2.1  
*Sources:* `compiler/lib/types/{objects,universe}.gl`, `compiler/lib/check/{check,predeclared}.gl`

**2.3 Relations between types** (required, M, 1 page)  
identical, case by case; assignable's rules in order; default types; what can be compared; what has no zero value. The predicates on package paths that change the rules for the runtime, prelude and toolchain.  
*Watch:* Ignore the path predicates and neither the runtime nor the back end compiles.  
*Test:* A table of type pairs through both, compared with the reason given.  
*After:* 2.2  
*Sources:* `compiler/lib/types/predicates.gl`

**2.4 Substitution and instances** (required, S, 1 page)  
apply over every type; what outer parameters became; instances whose underlying type and methods are substituted when asked for; aliases at once; constant arguments.  
*Test:* Instances of the prelude's types printed at several arguments.  
*After:* 2.1  
*Sources:* `compiler/lib/types/subst.gl`

**2.5 Selectors, method sets and constraints** (required, M, 1 page)  
lookup: exact names then other spellings, through one pointer, methods before promoted fields, depth 8. Method sets with &self; implements; type sets, ~T and satisfaction. Names as declared, and their field tags.  
*Test:* Constraint and interface programs of compiler/tests; selections over std.  
*After:* 2.3, 2.4  
*Sources:* `compiler/lib/types/lookup.gl`

**2.6 Checking a package: the order of the passes** (required, M, 1 page)  
checkPackage step by step, and why: syntax errors, attributes, prelude and scopes, declarations, bodies, endless instances, late callbacks, init cycles only when nothing else is wrong, sorting. Files and line tables; Diagnostic and its flags; every attribute and #form.  
*Test:* Diagnostics of every compiler/tests program, line by line. Until 3.4 exists, imports are checked from source.  
*After:* 2.5, 1.9  
*Sources:* `compiler/lib/check/check.gl`

**P.1 The prelude as the compiler sees it** (required, M, 1 page)  
Every name the compiler takes for granted, with signature, the construct that uses it and its meaning: Option, Result, Iterator, the carriers of built-in methods, Context, and the Gloss_ helpers (text of numbers, clone, compare, context, sequences, echo, todo). internal/core as the runtime layer's prelude. A stub prelude of a page that is enough for the running program.  
*Test:* The Gloss_ names found by rg in compiler/lib equal the page's table; the stub compiles the running program.  
*After:* 2.2, 2.6  
*Sources:* `prelude/lib`, `runtime/lib/internal/core`, `compiler/lib/unified/more.gl`, `compiler/lib/types/universe.gl`

**2.7 Imports and declarations** (required, XL, 2 pages)  
Page 1: from a dotted import to a package path, globs, ambiguity on use. Page 2: the order names are resolved in (imports, names, constants late, aliases, types, impl and extend, conformances, functions and values), type syntax to types, generic scopes, signatures.  
*Test:* check.apiOf from source equals the package's export data as the released compiler wrote it.  
*After:* 2.6, P.1  
*Sources:* `compiler/lib/check/resolve.gl`, `compiler/lib/internal/importpath`

**2.8 Recursive types** (required, M, 1 page)  
Alias cycles; the depth-first search over what a type holds by value; the enum variant that is stored behind a pointer; interfaces that embed themselves; the graph of growing instances.  
*Watch:* The first variant may not hold its own enum: the zero value would never end.  
*Test:* The set of boxed variants over the whole tree.  
*After:* 2.7  
*Sources:* `compiler/lib/check/{cycles,instances}.gl`

**2.9 Constants** (required, M, 1 page)  
Value kinds and exact arithmetic, untyped types and how they mix, ranges, conversions, shifts, which union member a constant takes, constants computed at start-up. What precision is needed (512-bit floats) and what may be simplified. Operator tokens shared with the back end.  
*Test:* A generated list of constant expressions folded by both.  
*After:* 2.3  
*Sources:* `compiler/lib/check/constant.gl`, `compiler/lib/internal/{go/constant,go/token,big}`

**2.10 Checking expressions** (required, XL, 2 pages)  
Page 1: Operand and its modes, types flowing down as a hint and up as a result, names, literals, operators, fields, lists, objects. Page 2: fitting a value to a type and the implicit conversions (untyped, interface, union, Option, collection, sequence), and what can be changed: val, parameters, self and &self.  
*Test:* The mode, type, constant and conversion of every expression compared.  
*After:* 2.7, 2.9  
*Sources:* `compiler/lib/check/{expr,operand,more,addressed,stmt}.gl`

**2.11 Calls, construction and builtins** (required, XL, 2 pages)  
Page 1: what can be called; matching positional, labelled, default, variadic and spread arguments; constructing structs. Page 2: the table of builtins and the table of conversions.  
*Test:* As 2.10; the argument error tests.  
*After:* 2.10  
*Sources:* `compiler/lib/check/call.gl`

**2.12 Type inference** (required, M, 1 page)  
The order: result, arguments but not arrows, constraints, expected result, untyped defaults, constraints again, then arrows. unify's cases. Two calls worked through.  
*Watch:* Peeking at an argument must not record types.  
*Test:* The instances recorded for std and compiler/tests.  
*After:* 2.11  
*Sources:* `compiler/lib/check/call.gl`

**2.13 Functions and statements** (required, L, 1 page)  
Function context, scopes, assignment, every for form, returns, generators, arrows typed by their context, unused names, what counts as not reaching the end, targets of break and continue.  
*Test:* Error tests of compiler/tests.  
*After:* 2.12  
*Sources:* `compiler/lib/check/{stmt,keywords,rangefunc}.gl`

**2.14 Blocks as values** (required, S, 1 page)  
How a tail is marked before it is checked and then gives its value to the function, branch, arm or loop around it; which tail fixes the type.  
*Test:* Types of block and match expressions compared.  
*After:* 2.13  
*Sources:* `compiler/lib/check/tail.gl`, `compiler/lib/ast/stmt.gl`

**2.15 Patterns and exhaustive matching** (required, L, 1 page)  
A name's three meanings; every pattern against every type; the search for a value no arm matches, for enums, tuples, lists, unions and bools; arms never reached. The places where the search is an approximation, exactly.  
*Watch:* An exact algorithm would refuse programs this one accepts.  
*Test:* Generated small enums and arms against brute force, with the listed approximations expected.  
*After:* 2.13  
*Sources:* `compiler/lib/check/stmt.gl`

**2.16 Flow: narrowing, assignment, initialization order** (required, L, 4 pages)  
Four pages. Narrowing by tests of paths, as a list that goes with the walk. What ends it. Definite assignment with 64-bit states joined by AND. The order in which package variables are set, and cycles.  
*Required or optional:* Definite assignment is optional as a diagnostic; narrowing and the order are not.  
*Test:* Narrowings recorded; assigned_err and initcycle tests.  
*After:* 2.15  
*Sources:* `compiler/lib/check/{narrow,assigned,addressed,initcycle}.gl`

**2.17 Static, extension and default methods** (required, M, 1 page)  
All three become functions with hidden names; own methods and extensions; matching a receiver; own methods win; impl I for T and its defaults.  
*Required or optional:* A first compiler can leave out extensions and defaults: no package of the tree declares any.  
*Test:* The hidden names and extension selections compared.  
*After:* 2.12, 2.5  
*Sources:* `compiler/lib/check/{static,extension,conform}.gl`

**2.18 What checking leaves behind** (required, S, 1 page)  
Info: each table, what keys it, who writes it, who reads it. The key of file, start, end, kind and index. The running program's complete tables.  
*Test:* The dump for the running program has 35 types, 9 definitions, 13 uses, 4 variants, 1 conversion.  
*After:* 2.16, 2.17, 2.14  
*Sources:* `compiler/lib/check/info.gl`

### Part 3. Lowering: the unit, the tree and its rewrites

**3.1 The container format: pkgbits** (required, M, 2 pages)  
Page 1: header, ten sections, element ends, 8-byte fingerprint; each element's reference table; varints, strings, constants. Page 2: writing it, and moving elements to another file; sync markers and how to use them to find a reader that has lost its place; versions.  
*Test:* Decode and encode every export file of std to the same bytes.  
*After:* 1.1  
*Sources:* `compiler/lib/internal/pkgbits`

**3.2 How sums, unions and tuples are laid out** (required, M, 1 page)  
An enum is slots shared by all variants and a tag byte at the end; how a payload is cut into atoms, first-fit slots, tags on fields, boxed variants, _noeq; generic enums laid out once; the Option of a pointer that is one pointer. Unions have the tag first. Tuples. Shape is two f64 slots and a tag.  
*Watch:* Back end, reflection, debugger scripts and assembly all assume exactly this layout.  
*Test:* Slots and tags of every enum in the tree.  
*After:* 2.8, 2.18  
*Sources:* `compiler/lib/unified/enum.gl`, `compiler/lib/unified/export.gl`, `compiler/lib/importer/importer.gl`

**3.3 Export data: types, objects and names** (required, L, 1 page)  
The public root, package references, the 13 type codes and the object codes with their fields, dictionaries, methods written as functions, how Gloss names become linker names, and the constants that carry what the format has no place for.  
*Test:* Check from source, export, import, compare; and the real compiler imports a rebuilt package.  
*After:* 3.1, 3.2  
*Sources:* `compiler/lib/unified/{export,unit}.gl`

**3.4 Reading other packages** (required, L, 1 page)  
importcfg lines; the archive's first member and its 60-byte header; packages, objects and types read on first use; one object for a name across packages; layouts turned back into enums, unions and tuples; names turned back.  
*Watch:* Register an object before reading its type, or recursive types never end.  
*Test:* For each package of std, the view from source equals the view from export data.  
*After:* 3.3  
*Sources:* `compiler/lib/importer`, `compiler/bin/glossc/front.gl`

**3.5 Writing function bodies** (required, XL, 4 pages)  
Page 1: the writer's record, what the checker has left, locals, scopes, statements, loops, labels, functions without a name. Page 2: types and conversions, constants, names, operators, enums and unions as structs, lists, maps, objects, templates. Page 3: calls, receivers, arguments by name, defaults, construction, built-in functions. Page 4: the private root: linknames, pragmas, initialization, declarations.  
*Watch:* No written grammar exists; noder/doc.gl stops at "TODO: Define". It must be made from writer and reader together, and checked by a decoder that consumes every byte.  
*Test:* The unit is read by the released back end (-glossunit): the program runs, and its -W=2 trees equal the real ones.  
*After:* 3.4  
*Sources:* `compiler/lib/unified/{codes,unit,more,directives,narrow,tail}.gl`, `compiler/lib/backend/noder/reader.gl`

**3.6 Hoisting expressions into statements** (required, L, 1 page)  
The back end has no match, ?, ??, ?. or block expressions: each becomes statements and a temporary before the statement that holds it. Keeping the order of evaluation by spilling earlier operands; && and || turned into ifs.  
*Test:* Programs that print from every operand.  
*After:* 3.5  
*Sources:* `compiler/lib/unified/{pattern,try}.gl`

**3.7 Lowering match** (required, L, 4 pages)  
Parts of the subject as things that write themselves; conditions and bindings; the plain form (tests in order) and the keyed form (a switch on tag, number or string); when the last arm loses its test. area() in full. Guards that need statements; if val, for val and val P = v; unions, match typeof, x is T, and the copy that && needs.  
*Required or optional:* The keyed form is an optimization.  
*Test:* The tree of area has a switch on _tag with cases 0 and 1.  
*After:* 3.6  
*Sources:* `compiler/lib/unified/pattern.gl`

**3.8 Loops over iterators, and generators** (required, S, 2 pages)  
The loop body as a function that answers whether to go on; break, continue, return and ? through it; a generator's body as the function an iterator is.  
*Test:* Generator tests of compiler/tests.  
*After:* 3.5  
*Sources:* `compiler/lib/unified/rangefunc.gl`, `compiler/lib/check/rangefunc.gl`

**3.9 Elements** (optional, S, 1 page)  
A struct tag as a construction, a function tag as a call, fragments, text and white space; checking and writing side by side.  
*Required or optional:* Only programs with JSX-like syntax need it.  
*Test:* The ui module's tests.  
*After:* 3.5, 1.3  
*Sources:* `compiler/lib/check/element.gl`, `compiler/lib/unified/element.gl`

**T.2 Testing the front end** (required, M, 1 page)  
One oracle for each stage so far, what it does not catch, and the dump program for tokens, checked types and units. Error comments, the gate over std and examples, the round trip, fuzz targets, compiler and language server agreeing.  
*Test:* The page is itself the list of checks.  
*After:* 3.8  
*Sources:* `compiler/lib/cst/zz_coverage_test.gl`, `compiler/lib/check/{errorcheck,gate,std,api}_test.gl`, `compiler/lib/unified/{unit,export}_test.gl`, `compiler/lib/lsp/{agree,fuzz}_test.gl`

**3.10 The back end from end to end** (required, M, 1 page)  
gc.Main in its exact order, which phases run one function at a time and which in parallel, the queue (long functions first, closures after their parent), the loop that repeats until no new types, functions or globals appear.  
*Watch:* The coverage and b.Loop steps never do anything in Gloss: the build command passes neither, and the package path they look for does not exist.  
*Test:* The page's list of phases compared with gc.Main; -bench=FILE prints those that ran.  
*After:* 3.5  
*Sources:* `compiler/lib/backend/gc/{main,compile}.gl`

**3.11 Flags, diagnostics and debugging switches** (required, M, 1 page)  
Flag tables read by reflection, -d settings, importcfg and embedcfg, the sorted error list, timings, the JSON optimization log, choosing functions by hash to find a miscompiled one.  
*Required or optional:* Hash selection, timings and the log are optional.  
*Test:* -d=help and -d=ssa/help print the same text.  
*After:* 3.10  
*Sources:* `compiler/lib/backend/{base,logopt}`, `compiler/lib/internal/bisect`

**3.12 Source positions** (required, S, 1 page)  
A position in 64 bits, the table of bases, line and column limits, statement marks, and the inlining index that lets one instruction name several functions.  
*Test:* Round trips; the positions in a -S listing.  
*After:* 3.10  
*Sources:* `compiler/lib/internal/src`

**3.13 The back end's types** (required, L, 1 page)  
Type with a part for each kind, the 37 kinds, interned symbols and packages, identity with cycles, the three ways a type prints and which is the identity, hashes, shapes, and the pseudo-types SSA uses.  
*Test:* identical(a, b) exactly when linkString(a) == linkString(b).  
*After:* 3.10  
*Sources:* `compiler/lib/backend/types`

**3.14 Size, alignment, pointers and comparison class** (required, M, 1 page)  
calcSize for each kind, padding after a zero-size last field, sizes put off for recursive types, how far pointers reach, the comparison classes; tagged enums and the pointer-only Option as the back end meets them.  
*Test:* sizeof, alignof and offsets printed by compiled programs for generated types.  
*After:* 3.13, 3.2  
*Sources:* `compiler/lib/backend/types/{size,alg,gloss}.gl`, `compiler/lib/backend/typecheck/gloss.gl`

**3.15 The tree: nodes and operations** (required, L, 3 pages)  
The 149 operations, the structs that hold them, Name with its class, Func and the order of its variables, init lists, the walkers.  
*Test:* The running program's tree equals -W=2.  
*After:* 3.13, 3.12  
*Sources:* `compiler/lib/backend/ir`

**3.16 Printing the tree** (optional, M, 2 pages)  
The source-like printer and the indented dump: op, flags, class, escape, position. -W, -W=2, -d=astdump.  
*Required or optional:* Without it no stage of this part can be looked at. Build it early.  
*Test:* Text comparison with -W=2.  
*After:* 3.15  
*Sources:* `compiler/lib/backend/ir/{fmt,dump,html}.gl`

**3.17 The contract between compiler, linker and runtime** (required, L, 1 page)  
One place for everything the three must agree on: the 227 runtime functions and variables the compiler calls, by topic, with signatures and the construct that calls each; symbols the linker supplies; attributes (nosplit, nowritebarrier, noescape, linkname); numbers shared by all (stack guard, funcID, PCDATA, FUNCDATA). Which chapter teaches each.  
*Test:* Names extracted from builtin.gl equal the table, and each has a declaration in the runtime with the same type.  
*After:* 3.15  
*Sources:* `compiler/lib/backend/typecheck/builtin.gl`, `compiler/lib/internal/goobj/builtinlist.gl`, `compiler/lib/types/predicates.gl`, `compiler/lib/unified/directives.gl`, `runtime/lib/internal/abi`

**3.18 Typing the nodes the back end makes** (required, L, 1 page)  
Typing by context; choosing the operation of an assignment or conversion; untyped constants; embedded fields and methods; variadic and several-result calls; go and defer reduced to calls without arguments; the struct a closure is.  
*Test:* The runtime declarations check; trees of 3.20.  
*After:* 3.17, 3.14  
*Sources:* `compiler/lib/backend/typecheck`

**3.19 Reading the unit: packages, types and objects** (required, L, 1 page)  
The reader's side of 3.3 and 3.5: caches, objects resolved when wanted, position bases, public and private roots.  
*Test:* Every byte of every element is consumed.  
*After:* 3.18, 3.3  
*Sources:* `compiler/lib/backend/noder/{noder,unified,import,reader}.gl`

**3.20 Reading function bodies** (required, L, 1 page)  
Each statement and expression code to its nodes; conversions, temporaries, closures, spread calls; package initialization.  
*Test:* The first -W=2 dump for every language test.  
*After:* 3.19  
*Sources:* `compiler/lib/backend/noder/reader.gl`

**3.21 Generics: dictionaries, shapes, single instances** (required, L, 5 pages)  
What a dictionary holds and its layout; which types share a shape; Gloss's rule for compiling an instance for its real arguments; constant parameters; symbol names; instances shared between packages.  
*Required or optional:* Some way to make instances is required; the last two rules save time and size.  
*Test:* Instance symbols in the object file.  
*After:* 3.20  
*Sources:* `compiler/lib/backend/noder/{reader,unified}.gl`

**3.22 Method wrappers** (required, S, 1 page)  
Which wrappers exist, who must define each, when one is a jump, and why recover must be able to see them.  
*Test:* The set of wrapper symbols.  
*After:* 3.21  
*Sources:* `compiler/lib/backend/noder/reader.gl`

**3.23 Call graph order and single assignment** (required, S, 3 pages)  
Strongly connected components from the bottom up, with the change for closures; the oracle for "is this variable set once"; the notation of the pseudocode of 3.23, 3.29 and 3.31, and the text form of a package on which it is run.  
*Test:* Random graphs; the steps on packages of the tree and on random programs, against the compiler.  
*After:* 3.15  
*Sources:* `compiler/lib/backend/ir/{scc,reassignment}.gl`

**3.24 Calls through interfaces with one known type** (optional, S, 1 page)  
Following an interface value back to its only concrete type, and when that is not allowed.  
*Required or optional:* Slower calls without it.  
*Test:* -m lines "devirtualizing".  
*After:* 3.23  
*Sources:* `compiler/lib/backend/devirtualize/devirtualize.gl`

**3.25 Inlining** (optional, L, 2 pages)  
Page 1: what an operation costs, the budget of 80 and its exceptions, what is refused. Page 2: how a body is read again into its caller, position bases, the loop that alternates with 3.24 until nothing changes.  
*Required or optional:* Programs are correct without it, and much slower: chains of small methods are Gloss's normal style.  
*Test:* -m=2 gives the same decision and cost for every function (area 48, main 203).  
*After:* 3.24, 3.21  
*Sources:* `compiler/lib/backend/inline/inl.gl`, `compiler/lib/backend/inline/interleaved`, `compiler/lib/backend/noder/reader.gl`

**3.26 Scoring call sites** (optional, M, 1 page)  
Properties of functions, parameters and results; fifteen adjustments with their values; how they travel in export data.  
*Watch:* `mayMustAdj` (in `scoring.gl`) is Go's but for one row, which pairs a flag with itself there.  
*Test:* -d=dumpinlcallsitescores=1.  
*After:* 3.25  
*Sources:* `compiler/lib/backend/inline/inlheur`

**3.27 Using a profile** (optional, M, 1 page)  
The profile's fields that are read, edges by weight, the hot threshold, the larger budget, the guarded direct call.  
*Required or optional:* Only for -pgo builds.  
*Test:* The package's tests; -d=pgodebug=1.  
*After:* 3.25  
*Sources:* `compiler/lib/backend/pgoir`, `compiler/lib/backend/devirtualize/pgo.gl`, `compiler/lib/internal/{profile,pgo}`

**3.28 Generated clone and compare** (required, M, 1 page)  
The prelude's clone and compare replaced by functions made for the type; when a copy must be deep; reading an enum's layout; equality and hash for enums whose strings are split over two slots. Why it runs after inlining.  
*Required or optional:* Equality and hash for split strings are required; the rest is speed.  
*Test:* Generated and reflective versions agree on random values.  
*After:* 3.21, 3.14  
*Sources:* `compiler/lib/backend/reflectdata/gloss_deep.gl`

**3.29 A new loop variable for each turn** (required, S, 1 page)  
When a captured or addressed loop variable is copied, and the rewrite of a three-part loop.  
*Test:* Loop capture tests.  
*After:* 3.15  
*Sources:* `compiler/lib/backend/loopvar`

**3.30 Removing dead locals and single-variable pointers** (optional, S, 1 page)  
Unused assignments; turning a pointer that only ever names one variable back into that variable, which undoes the cost of inlined &self methods.  
*Test:* -d=nodeadlocals=1 gives the same output.  
*After:* 3.25  
*Sources:* `compiler/lib/backend/deadlocals`

**3.31 Escape analysis** (required, L, 5 pages)  
Page 1: locations, edges weighted by dereferences, holes, and the order of the work. Page 2: loop depth, and the edges of each statement and expression. Page 3: calls, closures, method values, defer, and numbers that are addresses. Page 4: solving it, what outlives what, and what a parameter leaks. Page 5: sizes, constants, the 8-byte summary of each parameter in export data, and the messages.  
*Required or optional:* A first version may send every addressed variable to the heap, but then the runtime does not compile: it forbids that.  
*Test:* -m output, line by line.  
*After:* 3.23, 3.29  
*Sources:* `compiler/lib/backend/escape`

**3.32 Keeping slices on the stack** (optional, M, 1 page)  
The property that makes it safe, the operations that keep it, and the move to the heap before the return that needs it.  
*Required or optional:* More allocation without it.  
*Test:* Allocation counts.  
*After:* 3.31  
*Sources:* `compiler/lib/backend/slice`, `compiler/lib/backend/escape/alias.gl`

**3.33 Order: fixing the order of evaluation** (required, M, 1 page)  
Temporaries for everything with an effect, their reuse, map reads and receives alone in assignments, map updates, look-ups by bytes.  
*Test:* -W=2 "before walk".  
*After:* 3.31, 3.18  
*Sources:* `compiler/lib/backend/walk/{order,temp}.gl`

**3.34 Walk: assignments, calls, lists and maps** (required, XL, 2 pages)  
Page 1: the contract of walk, runtime calls, parallel assignment, append and growth, copy, clear, make. Page 2: maps by key size, division, print, min and max, closures, method values, go and defer.  
*Test:* -W=2 "after walk".  
*After:* 3.33  
*Sources:* `compiler/lib/backend/walk/{walk,expr,assign,builtin,closure,stmt}.gl`

**3.35 Walk: conversions and interfaces** (required, M, 1 page)  
Making an interface value in each case; strings, bytes and runes with their 32-byte buffers; type assertions, their caches and descriptors.  
*Test:* -W=2.  
*After:* 3.34  
*Sources:* `compiler/lib/backend/walk/{convert,expr}.gl`

**3.36 Walk: literals, comparison and loops** (required, L, 1 page)  
Literals as static data plus the rest; comparing structs, arrays, strings and interfaces; ranges over each type; clearing loops; select by number of cases.  
*Test:* -W=2.  
*After:* 3.34  
*Sources:* `compiler/lib/backend/walk/{complit,compare,range,select}.gl`

**3.37 Walk: switches** (required, M, 1 page)  
Tests in order, binary search, jump tables from 8 cases, tables of constant results, strings by length, type switches by hash.  
*Required or optional:* Tests in order are enough; the rest is speed.  
*Test:* -W=2 for area and for larger generated switches.  
*After:* 3.36  
*Sources:* `compiler/lib/backend/walk/switch.gl`

**3.38 Equality and hash functions** (required, M, 1 page)  
Runs of plain memory, cheap tests first, the signature that lets types share one function, helpers by size.  
*Test:* Signatures in symbol names.  
*After:* 3.28, 3.36  
*Sources:* `compiler/lib/backend/compare`, `compiler/lib/backend/reflectdata/alg.gl`

**3.39 Type descriptors, byte by byte** (required, L, 1 page)  
The common part, the part for each kind, methods, names; offsets as relocations; which package emits a type; the map's group type; interface tables; what tells the linker that a type is used in an interface; pointer masks, ready-made or made when wanted; Gloss's sums in tags.  
*Test:* Decode every descriptor of a program and print its type.  
*After:* 3.38  
*Sources:* `compiler/lib/backend/reflectdata`, `compiler/lib/backend/rttype`, `runtime/lib/internal/abi/type.gl`

**3.40 Static data** (required, S, 1 page)  
Writing addresses, lists and constants into symbols; strings named by content; function values; embedded files.  
*Test:* Data symbols in a -S listing.  
*After:* 3.15  
*Sources:* `compiler/lib/backend/{staticdata,objw}`

**3.41 Static initialization and the init task** (required, M, 1 page)  
Which assignments become data, when that is not safe, large map literals; the record of a package's init functions.  
*Required or optional:* Evaluating at compile time is optional, except for the runtime's own early variables.  
*Test:* -%% lists what stayed dynamic; the record in the object.  
*After:* 3.40, 3.36  
*Sources:* `compiler/lib/backend/{staticinit,pkginit}`

**3.42 Writing the final export data** (required, M, 1 page)  
Copying elements from the unit and from imports into one file that stands alone, strings and packages once, results of escape analysis and inlining added, the fingerprint.  
*Test:* A dependent package compiles against it; __.PKGDEF is the same to the byte.  
*After:* 3.31, 3.19  
*Sources:* `compiler/lib/backend/noder/{linker,export}.gl`

### Part 4. SSA

**4.1 The calling convention** (required, L, 1 page)  
How a value is given registers, all of it or none; results start again from the first register; the spill area; the register lists of arm64 and of amd64, each in full, with what each register is kept for; the older stack convention assembly uses; argument information for tracebacks. Worked on area for both machines: on arm64 F0, F1, R0 in and F0 out, on amd64 X0, X1, AX in and X0 out.  
*Watch:* Parameters of size zero are always "on the stack".  
*Test:* Assignments for many generated signatures against the "expand calls" dumps.  
*After:* 3.14  
*Sources:* `compiler/lib/backend/abi`, `compiler/lib/backend/ssagen/abi.gl`

**4.2 Values, blocks, functions and memory** (required, L, 1 page)  
Value, Block and Func with every field; edges and their back indexes; phi arguments in the order of predecessors; memory as a value passed through stores; named values; use counts; how to read a dump, on area.  
*Test:* Parse a dump, build the function, print it again.  
*After:* 4.1, 3.15  
*Sources:* `compiler/lib/backend/ssa/{value,block,func,id,location,cache,allocators,print}.gl`

**4.3 The checker and the pass list** (required, M, 1 page)  
The 59 passes with the 26 that are required and the 3 that are off, the 42 rules of order, and every rule the checker holds the function to. Build the checker before the passes.  
*Required or optional:* The checker is optional in name only.  
*Watch:* -N runs exactly 26 passes and compiles the whole program, runtime included . That is the first pipeline to build, in 4.8 to 4.21; what follows T.3 is optional.  
*Test:* -d=ssa/check/on over std; random order of values with a seed.  
*After:* 4.2  
*Sources:* `compiler/lib/backend/ssa/{compile,check}.gl`

**4.4 Dominators, loops and sparse sets** (required, M, 1 page)  
Postorder, dominators, ancestor tests in constant time, lowest common ancestor, the loop nest, sparse sets and maps.  
*Test:* Random graphs against the plain definition.  
*After:* 4.2  
*Sources:* `compiler/lib/backend/ssa/{dom,sparsetree,lca,likelyadjust,sparseset,sparsemap,uses}.gl`

**4.5 The operation table** (required, L, 1 page)  
Every field of an operation's entry and what later passes rely on it for; register constraints (143 different ones, made of about ten sets for each machine); auxiliary values; both machines' registers. How to read R.12 to R.14.  
*Watch:* The compiler's table has no result type and no description of what an operation computes. Both are needed. The result types are in `rules/ops/*.ops`; what each computes is in R.12 to R.14.  
*Test:* The compact table expanded equals opcodeTable field by field.  
*After:* 4.2  
*Sources:* `compiler/lib/backend/ssa/{op,opGen,config}.gl`, `docs/internals/rules/ops/*.ops`

**4.6 The rewrite language and its compiler** (required, L, 1 page)  
The rule notation in full; matching, commutative operands, conditions, results, how alternatives expand; the driver that runs to a fixed point and notices a cycle. The rule compiler of `rules/compile`, given in full; the compiler itself does not use it.  
*Watch:* The first rule in the file wins.  
*Test:* Generate code from R.15 to R.18 and compare it with rewrite*.gl, as `rules/check` does.  
*After:* 4.5  
*Sources:* `docs/internals/rules/README.md`, `docs/internals/rules/compile/*.gl`, `compiler/lib/backend/ssa/{rewrite,opt,lower}.gl`, `git 5ca6703f12^ _gen/rulegen.go`

**4.7 Conditions and helpers of the rules** (required, L, 1 page)  
The helpers rules call, by group: conversions of auxiliary values, packed offsets, merging of loads, symbols that cannot overlap, flags, bit fields, multiplying by constants, dividing by magic numbers.  
*Test:* Exhaustive checks at 8 bits; magic_test.  
*After:* 4.6  
*Sources:* `compiler/lib/backend/ssa/{rewrite,magic,config}.gl`

**4.8 From the tree to SSA: variables and control flow** (required, L, 4 pages)  
Page 1: the builder's state, and which variables can be values (four words, or eight for enums and tuples). Page 2: the tree and the SSA as text. Page 3: the entry sequence and the return. Page 4: if, for, switch, jump tables.  
*Test:* The steps of the pages run on recorded trees, against the compiler's page of a function (`GLOSS_SSAFUNC`).  
*After:* 4.3, 3.34  
*Sources:* `compiler/lib/backend/ssagen/{ssa,arch}.gl`

**4.9 From the tree to SSA: expressions, checks, calls** (required, XL, 9 pages)  
Page 1: operations by type. Page 2: addresses, nil and bounds, slices. Page 3: conversions that saturate. Page 4: stores split for the write barrier. Page 5: new objects on the heap. Page 6: calls and closures. Page 7: the three kinds of defer. Page 8: append. Page 9: type assertions.  
*Required or optional:* Open-coded defers are optional.  
*Test:* The first dump of every language test; the tests' output.  
*After:* 4.8  
*Sources:* `compiler/lib/backend/ssagen/ssa.gl`

**4.10 Placing phis** (required, S, 1 page)  
Resolving a variable read before its definition is known: the simple algorithm, and the one for functions of more than 500 blocks.  
*Required or optional:* One algorithm is enough.  
*Test:* Both on the same function.  
*After:* 4.8, 4.4  
*Sources:* `compiler/lib/backend/ssagen/phi.gl`, `compiler/lib/internal/heap`

**4.11 Intrinsics** (required, M, 1 page)  
Calls replaced by operations, by machine, package and function; aliases; tests of the processor at run time.  
*Required or optional:* Atomics, the current task and the closure pointer are required.  
*Test:* The list in intrinsics_test.gl.  
*After:* 4.9  
*Sources:* `compiler/lib/backend/ssagen/intrinsics.gl`

**4.12 Copies, phis and dead code** (required, M, 1 page)  
Dead code with statement marks kept, one value for each constant base, splitting edges, and the optional clean-ups: copies, short circuits, joining blocks, trimming.  
*Test:* Pass dumps; the packages' tests.  
*After:* 4.3  
*Sources:* `compiler/lib/backend/ssa/{deadcode,zcse,critical,numberlines,copyelim,shortcircuit,fuse,fuse_comparisons,trim}.gl`

**4.13 Taking aggregates apart** (required, L, 3 pages)  
Structs, calls, strings, lists and interfaces turned into single words; arguments into registers and stack; selectors moved beside what makes them.  
*Test:* No aggregate is left before lowering; "expand calls" dumps.  
*After:* 4.1, 4.6  
*Sources:* `compiler/lib/backend/ssa/{decompose,expand_calls,softfloat,tuple}.gl`

**4.14 The machine-independent rules** (required, L, 1 page)  
The 1,656 general rules and 61 division rules by topic, with the idea behind each group and the few that are required because an operation has no machine form. 68 general rules (as written out) and 9 division rules never apply in Gloss, most of them because they are for machines of 32 bits; the reference pages mark them.  
*Required or optional:* Most are speed.  
*Test:* As 4.6; -d=ssa/opt/debug=2 names each rewrite.  
*After:* 4.7, 4.13  
*Sources:* `docs/internals/rules/text/{generic,divmod,divisible,dec}.rules`; the code made of them, `compiler/lib/backend/ssa/{rewritegeneric,rewritedivmod,rewritedivisible,rewritedec}.gl`

**4.15 Write barriers** (required, M, 1 page)  
Which stores need one, a run of stores behind one test, the buffer entries, copies and clears, marking what cannot be interrupted, and the check that the runtime's barrier-free functions have none. The runtime's side is only named; 8.18 teaches it.  
*Required or optional:* Not needed until marking runs beside the program.  
*Test:* -d=wb=1; writebarrier_test.  
*After:* 4.9, 3.17  
*Sources:* `compiler/lib/backend/ssa/writebarrier.gl`, `compiler/lib/backend/ssagen/nowb.gl`

**4.16 Lowering to arm64** (required, L, 1 page)  
The 1,411 rules, 508 renames and 82 late rules by group: arithmetic, constants, shifts, flags, addresses, moves, atomics, blocks. The least set that compiles the library: 328 lines, most of them one for each operation and size.  
*Required or optional:* Peephole rules are optional.  
*Test:* checkLower over std; as 4.6.  
*After:* 4.14  
*Sources:* `docs/internals/rules/text/{ARM64,ARM64latelower}.rules`; `compiler/lib/backend/ssa/{lower,rewriteARM64,rewriteARM64latelower}.gl`

**4.17 Lowering to amd64** (optional, L, 1 page)  
The 4,961 rules, 1,131 renames and 42 late rules of amd64 by group, in full and not by comparison with arm64: arithmetic, constants, shifts, flags, addresses, moves, atomics, blocks. What only amd64 has: operations whose result takes the place of an operand, loads folded into arithmetic and split again late, addresses of a base, a scaled index and a constant. The least set: one rule for each operation. The 2,800 vector rules that nothing uses are on a page apart (R.18).  
*Required or optional:* Needed only for the second machine.  
*Test:* As 4.16.  
*After:* 4.14  
*Sources:* `docs/internals/rules/text/{AMD64,AMD64latelower,AMD64splitload}.rules`; `compiler/lib/backend/ssa/{rewriteAMD64,rewriteAMD64latelower,rewriteAMD64splitload,addressingmodes}.gl`

**4.18 Moving values** (required, S, 2 pages)  
Values moved near their use without growing what is live; motion out of loops.  
*Required or optional:* Motion out of loops is optional.  
*Test:* Pass dumps.  
*After:* 4.16, 4.4  
*Sources:* `compiler/lib/backend/ssa/{tighten,licm}.gl`

**4.19 Layout, scheduling and flags** (required, M, 4 pages)  
The order of blocks, likely branches, the order of values in a block by class with its ties, flags computed again where they are needed, turning loops round.  
*Required or optional:* Prediction and rotation are optional.  
*Test:* Dumps equal for std: ties must break the same way.  
*After:* 4.18  
*Sources:* `compiler/lib/backend/ssa/{layout,schedule,likelyadjust,flagalloc,looprotate}.gl`

**4.20 Register allocation** (required, XL, 3 pages)  
Page 1: state, and the distance to each next use. Page 2: the walk over a block, choosing, evicting the farthest use, two-address operations, values made again. Page 3: where spills go, phis, and the parallel move on each edge.  
*Watch:* The result is no longer strict SSA; dead code must not run after it.  
*Test:* A checker that replays the code: every argument is in an allowed register and holds the right value.  
*After:* 4.19, 4.12, 4.5  
*Sources:* `compiler/lib/backend/ssa/regalloc.gl`

**4.21 Stack slots and the frame** (required, M, 1 page)  
Slots shared by values that never live together, variables merged by lifetime, the order of variables and the frame's layout.  
*Required or optional:* Merging is optional.  
*Test:* No two live variables overlap; frame sizes equal.  
*After:* 4.20  
*Sources:* `compiler/lib/backend/ssa/stackalloc.gl`, `compiler/lib/backend/liveness/{mergelocals,intervals}.gl`, `compiler/lib/backend/ssagen/pgen.gl`

**T.3 Testing and debugging SSA** (required, S, 1 page)  
Dumps for each pass and the HTML page, the checker with random order, one pass off at a time, -N against the full list, finding a function by hash, tests of small functions.  
*Test:* Every command is run by the site's check.  
*After:* 4.21, 3.11  
*Sources:* `compiler/lib/backend/ssa/{html,func_test,export_test}.gl`, `compiler/lib/backend/base/hashdebug.gl`

**4.22 Common values and known constants** (optional, M, 1 page)  
Classes refined until stable and replacement by dominance; constants through branches; known bits.  
*Test:* The packages' tests; output unchanged.  
*After:* 4.12, 4.4  
*Sources:* `compiler/lib/backend/ssa/{cse,sccp,known_bits}.gl`

**4.23 A partial order that can undo** (optional, M, 1 page)  
The structure behind bounds-check removal: a forest of small graphs, strict edges, unequal pairs, and an undo stack.  
*Test:* Random comparison with a full matrix.  
*After:* 4.2  
*Sources:* `compiler/lib/backend/ssa/poset.gl`

**4.24 Proving checks unnecessary** (optional, XL, 2 pages)  
Page 1: facts and limits for each value, how operations pass them on, the walk over the dominator tree. Page 2: loops and their counters, lists of equal length, counting down, what is removed.  
*Required or optional:* Every index keeps its check without it.  
*Test:* -d=ssa/check_bce/debug=1 lists the checks left; limits by brute force at 8 bits.  
*After:* 4.23, 4.4  
*Sources:* `compiler/lib/backend/ssa/{prove,loopbce,downward_counting_loop,checkbce}.gl`

**4.25 Going past a branch whose answer is known** (optional, M, 1 page)  
A block that tests a phi of constants, as chains of Option and Result make; paths sent straight on; the other phis repaired.  
*Test:* Blocks left after "early fuse" in chains of Option.  
*After:* 4.12, 4.10  
*Sources:* `compiler/lib/backend/ssa/{phicompare,fuse_branchredirect}.gl`

**4.26 Branches, nil checks and dead stores** (optional, M, 1 page)  
Branches turned into selects and what each machine will pay for; nil checks removed by dominance and by faulting loads; stores nothing reads.  
*Test:* The packages' tests; -d=nil=1.  
*After:* 4.12, 4.4  
*Sources:* `compiler/lib/backend/ssa/{phiopt,branchelim,nilcheck,deadstore}.gl`

**4.27 Combining memory operations** (optional, M, 1 page)  
Neighbouring bytes read or written as one word, with swapped bytes; arm64's pairs.  
*Test:* Instructions of the byte-order helpers.  
*After:* 4.16  
*Sources:* `compiler/lib/backend/ssa/{memcombine,pair}.gl`

### Part 5. Machine code

**5.1 Abstract instructions and symbols** (required, L, 1 page)  
Prog, every form of operand, LSym and its attributes, the Link context, opcode and register numbers, the pseudo-registers SB, FP, SP, PC, the pseudo-instructions, and how an instruction prints.  
*Test:* The running program's list against -S.  
*After:* 4.21  
*Sources:* `compiler/lib/internal/obj/{link,util,textflag,ld}.gl`, `compiler/lib/internal/sys`

**5.2 Relocations** (required, M, 1 page)  
Offset, size, type, addend, symbol. For each type the three targets use: the formula, the range, who makes it. The markers of size zero that only inform the linker.  
*Test:* Applied by hand to one function and compared with the executable.  
*After:* 5.1  
*Sources:* `compiler/lib/internal/objabi/reloctype.gl`, `compiler/lib/backend/link/ld/data.gl`, `compiler/lib/backend/link/{arm64,amd64}/asm.gl`

**5.3 Which pointers are live** (required, M, 1 page)  
Tracked variables, definitions and uses, the backward solution, points where the program may not be stopped, stack maps and their encoding, stack objects.  
*Test:* -live and -live=2; the maps decoded.  
*After:* 4.21, 3.39  
*Sources:* `compiler/lib/backend/liveness/{plive,arg,bvset}.gl`, `compiler/lib/backend/{typebits,bitvec}`

**5.4 From SSA values to instructions** (required, M, 1 page)  
The machine's interface, the walk over blocks, branches patched afterwards, tables of positions and stack maps, jump tables, clearing a frame, workers sharing one array of instructions.  
*Test:* -d=ssa/genssa/dump=area.  
*After:* 5.3  
*Sources:* `compiler/lib/backend/ssagen/{ssa,arch,pgen}.gl`, `compiler/lib/backend/objw/prog.gl`

**5.5 arm64: what each operation becomes** (required, L, 1 page)  
Operations by shape, copies and clears, atomics with and without the newer instructions, calls, barriers, bounds failures, block endings, reserved registers.  
*Test:* Instruction text for std, function by function.  
*After:* 5.4, 4.16  
*Sources:* `compiler/lib/backend/arm64`

**5.6 amd64: what each operation becomes** (optional, L, 1 page)  
Operations by shape, as in 5.5 and as completely: arithmetic on two addresses, memory operands, copies and clears by 16 bytes, division with its fixed registers, float comparisons that need two branches, atomics, calls, barriers, bounds failures, block endings, reserved registers, and when setting a register to 0 may destroy flags.  
*Required or optional:* Needed only for the second machine.  
*Test:* As 5.5 with GLOSS_ARCH=amd64.  
*After:* 5.4, 4.17  
*Sources:* `compiler/lib/backend/amd64`

**5.7 From a list to a function's bytes** (required, S, 1 page)  
Splitting the list into functions, added tables for assembly functions, then the fixed order of steps: check, patch, prologue, assemble, tables, debug information.  
*Test:* One function through glossasm -S.  
*After:* 5.4, 5.2  
*Sources:* `compiler/lib/internal/obj/{plist,pass,ld}.gl`

**5.8 arm64: prologue and stack check** (required, M, 1 page)  
The frame, leaf functions, small and large frames, the three forms of check, the call that grows the stack, rewriting returns, constants and address forms.  
*Watch:* A large frame saves its return address before SP moves, so that a signal never sees half a frame.  
*Test:* Frames of 0, 8, 16, 0xf0, 0x100, 4096 and 1<<20 bytes; -d=pctab=pctospadj.  
*After:* 5.7  
*Sources:* `compiler/lib/internal/obj/arm64/obj7.gl`, `runtime/lib/internal/abi/stack.gl`

**5.9 amd64: prologue and stack check** (optional, M, 1 page)  
The frame with the return address that the call pushed and the frame pointer below it, leaf functions, small, large and huge frames, the three forms of check, the call that grows the stack and what it must keep (the closure register), rewriting returns, the current task in R14 and in thread-local storage, address forms and the position-independent ones.  
*Required or optional:* Second machine.  
*Test:* The frame sizes of 5.8, with GLOSS_ARCH=amd64.  
*After:* 5.7  
*Sources:* `compiler/lib/internal/obj/x86/obj6.gl`

**5.10 arm64 encoding: finding the form** (required, L, 1 page)  
Operand classes and which includes which, the table's rows, sharing rows between opcodes, look-up.  
*Test:* One instruction for each row, by both assemblers and by a disassembler that is neither.  
*After:* 5.8  
*Sources:* `compiler/lib/internal/obj/arm64/{asm7,a.out}.gl`

**5.11 arm64 encoding: the bits** (required, XL, 2 pages)  
Page 1: the encoding cases by shape, with their fields. Page 2: immediates that shift, bit-pattern immediates, constants in up to four instructions, literal pools, branches that do not reach, padding, relocations.  
*Watch:* A row's size also decides between two address forms; the encoder must decide the same way.  
*Test:* Bytes of every arm64 .s file; every bit-pattern immediate decoded.  
*After:* 5.10  
*Sources:* `compiler/lib/internal/obj/arm64/asm7.gl`

**5.12 arm64 encoding: scalable vectors** (optional, S, 1 page)  
The second encoder, driven by data.  
*Required or optional:* Nothing in the compiler, runtime or std uses these instructions.  
*Test:* One instance of each row.  
*After:* 5.11  
*Sources:* `compiler/lib/internal/obj/arm64/{inst,inst_gen,encoding_gen,goops_gen}.gl`

**5.13 amd64 encoding: finding the form** (optional, L, 1 page)  
Operand types and what covers what, lines of forms for each opcode, the cursor through the opcode bytes, special moves.  
*Required or optional:* Second machine.  
*Test:* One instruction for each line.  
*After:* 5.9  
*Sources:* `compiler/lib/internal/obj/x86/{asm6,ytab,a.out}.gl`

**5.14 amd64 encoding: the bytes** (optional, XL, 2 pages)  
Page 1: prefixes, ModRM, SIB and displacements in every addressing mode. Page 2: the cases by shape, relocations, branch sizes that only grow, padding.  
*Required or optional:* Second machine.  
*Test:* Bytes of every amd64 .s file; a disassembler.  
*After:* 5.13  
*Sources:* `compiler/lib/internal/obj/x86/asm6.gl`

**5.15 amd64 encoding: VEX and EVEX** (optional, M, 1 page)  
The longer prefixes, compressed displacements, masks, broadcast and rounding.  
*Required or optional:* VEX is needed for the amd64 assembly of the runtime.  
*Test:* One instance of each row, against a disassembler.  
*After:* 5.14  
*Sources:* `compiler/lib/internal/obj/x86/{evex,avx_optabs,asm6}.gl`

**5.16 Tables by program counter** (required, M, 1 page)  
Pairs of value change and distance as variable-length numbers; stack depth, file, line, inlining; numbered tables; the inline tree; where the program may not be interrupted; equal tables shared.  
*Watch:* Counting starts from -1. Stack growth, collection and tracebacks all read these.  
*Test:* -d=pctab=... prints each table.  
*After:* 5.7, 5.3  
*Sources:* `compiler/lib/internal/obj/{pcln,inl,plist}.gl`, `compiler/lib/internal/goobj/funcinfo.gl`, `runtime/lib/internal/abi/symtab.gl`

### A. The assembler's language

**A.1 Tokens and the preprocessor** (required, M, 1 page)  
Identifiers with the middle dot, combined tokens, macros, conditions, includes, predefined names, the three headers; build lines.  
*Test:* Token streams of every .s file.  
*After:* 5.1  
*Sources:* `compiler/lib/backend/asm/{lex,flags}`, `compiler/lib/internal/{scanner,go/build/constraint}`, `runtime/lib/{textflag,funcdata}.h`

**A.2 Statements, operands and registers** (required, L, 1 page)  
The grammar, every operand form, TEXT, GLOBL, DATA and the table instructions, name+off(FP), statics, expressions, which operand goes where for one to six operands, and where the order differs from the manual's.  
*Test:* glossasm -debug prints the parsed list of every .s file.  
*After:* A.1, 5.11  
*Sources:* `compiler/lib/backend/asm/{asm,arch}`, `compiler/lib/internal/obj/arm64/doc.gl`, `compiler/lib/backend/asmmain`, `compiler/bin/glossasm`

**A.3 Where compiled code and assembly meet** (required, S, 1 page)  
The order of the four commands, the list of assembly symbols, wrappers between the two conventions, the generated go_asm.h, tables for functions without a body.  
*Test:* Symbol lists and the runtime's go_asm.h, as text.  
*After:* A.2, 4.1  
*Sources:* `compiler/lib/backend/ssagen/abi.gl`, `compiler/lib/backend/gc/export.gl`, `compiler/lib/backend/asm/asm/parse.gl`

### Part 6. The executable

**6.1 Symbols by content** (required, M, 1 page)  
Kinds and names, duplicates, the index spaces, numbering, and the two hashes that let equal data be kept once.  
*Required or optional:* Hashing is an optimization the format leaves room for.  
*Watch:* Trailing zeros are left out of the hash, so of two equal symbols the larger must be kept. The hash is not plain SHA-256.  
*Test:* Both hashes recomputed for every symbol.  
*After:* 5.16  
*Sources:* `compiler/lib/internal/obj/{sym,link,objfile}.gl`, `compiler/lib/internal/hash`, `compiler/lib/internal/objabi`

**6.2 The object file, byte by byte** (required, L, 1 page)  
Header, 19 blocks, the record of each, references, auxiliary symbols, function information, the runtime functions known by number.  
*Test:* A small reader lists every block; a rebuilt writer gives the same bytes; the real linker takes it.  
*After:* 6.1  
*Sources:* `compiler/lib/internal/goobj`, `compiler/lib/internal/obj/objfile.gl`, `compiler/lib/internal/bio`

**6.3 Archives and importcfg** (required, M, 1 page)  
The archive's members, the line that says what made it, export data inside it, assembled members added, both import configurations, the fingerprint check at link time.  
*Test:* One archive replaced by the rebuild's in a real build.  
*After:* 6.2, 3.42  
*Sources:* `compiler/lib/backend/gc/{obj,export}.gl`, `compiler/lib/internal/{archive,exportdata}`, `compiler/lib/internal/objabi/util.gl`

**6.4 The linker: phases and symbols** (required, L, 2 pages)  
Page 1: every phase in order. Page 2: loading: numbers for symbols across files, names by convention, attributes as bit sets, symbols the linker makes, and which duplicate wins.  
*Test:* -ldflags=-v (107,874 symbols, 32,560 reachable) and -ldflags=-benchmark=cpu.  
*After:* 6.3  
*Sources:* `compiler/lib/backend/link/ld/{main,lib,ld}.gl`, `compiler/lib/backend/link/{loader,sym}`, `compiler/lib/backend/linkmain`, `compiler/bin/glosslink`

**6.5 Keeping only what is reachable** (optional, M, 1 page)  
The flood over relocations; methods kept only if some interface could call them; what turns that off; weak references.  
*Required or optional:* Without it a program holds three times the symbols.  
*Test:* -ldflags=-dumpdep.  
*After:* 6.4, 3.39  
*Sources:* `compiler/lib/backend/link/ld/{deadcode,decodesym,heap}.gl`

**6.6 Initialization order between packages** (required, S, 1 page)  
A topological order that takes the first name that is ready; packages with nothing to run.  
*Test:* GLOSS_DEBUG=inittrace=1.  
*After:* 6.4, 3.41  
*Sources:* `compiler/lib/backend/link/ld/link.gl`, `compiler/lib/backend/pkginit`

**6.7 Laying out code** (required, M, 1 page)  
The order of functions, alignment, addresses, and stubs for calls that do not reach.  
*Required or optional:* Stubs are needed only above 128 MB of code.  
*Test:* -ldflags=-debugtramp=2 forces them and the program still runs.  
*After:* 6.6, 5.2  
*Sources:* `compiler/lib/backend/link/ld/{link,data}.gl`, `compiler/lib/backend/link/arm64/asm.gl`

**6.8 From a code address to a function and a line** (required, L, 1 page)  
The header, tables of names, files and functions, the function record with its trailing tables, and the two-level index for fast look-up.  
*Test:* Every address of the program looked up and compared with debug information.  
*After:* 6.7, 5.16  
*Sources:* `compiler/lib/backend/link/ld/{pcln,link}.gl`, `runtime/lib/internal/abi/symtab.gl`

**6.9 Laying out data** (required, L, 1 page)  
72 kinds in order, sections and segments, sorting and alignment, symbols that mark ends, groups under one symbol, and the pointer mask of all globals as a small program.  
*Test:* Section names, sizes and order; the mask expanded.  
*After:* 6.7  
*Sources:* `compiler/lib/backend/link/ld/{data,link}.gl`, `compiler/lib/backend/link/sym`, `compiler/lib/internal/gcprog`

**6.10 What the linker tells the runtime** (required, S, 1 page)  
moduledata, field by field: how each is computed and who reads it.  
*Watch:* Written by position. Changing the runtime's struct alone breaks start-up, not the build.  
*Test:* The record read from the file and checked against nm.  
*After:* 6.9, 6.8  
*Sources:* `compiler/lib/backend/link/ld/{link,symtab}.gl`, `runtime/lib/symtab.gl`

**6.11 Shared libraries** (required, M, 1 page)  
How the runtime names a library function, stubs and address tables, pointers fixed at load, thread-local forms, for both formats.  
*Required or optional:* On Linux only programs that import C libraries need it.  
*Test:* dyld_info -imports; one stub disassembled.  
*After:* 6.9  
*Sources:* `compiler/lib/backend/link/ld/{go,data}.gl`, `compiler/lib/backend/link/{arm64,amd64}/asm.gl`

**6.12 Writing Mach-O** (required, L, 2 pages)  
Page 1: header, segments, sections, every load command in order. Page 2: rebase and bind programs, exported names, symbol tables.  
*Test:* otool, nm and dyld_info on both files; the program runs.  
*After:* 6.11, 6.10  
*Sources:* `compiler/lib/backend/link/ld/{macho,outbuf,asmb,target}.gl`, `compiler/lib/internal/macho`

**6.13 Signature, UUID and build IDs** (required, S, 1 page)  
The ad-hoc signature macOS demands, page hashes, the UUID, build IDs, build information.  
*Watch:* Signed last, over 4096-byte pages, in big-endian. Without a UUID macOS will not start the program.  
*Test:* codesign -v.  
*After:* 6.12  
*Sources:* `compiler/lib/internal/codesign`, `compiler/lib/backend/link/ld/{macho,macho_update_uuid,link}.gl`

**6.14 Writing ELF** (required, L, 1 page)  
Header, program headers, sections, symbols, notes; the static form, and what a dynamic program adds.  
*Test:* objdump on both files; run on Linux.  
*After:* 6.11, 6.10  
*Sources:* `compiler/lib/backend/link/ld/{elf,outbuf,asmb,target}.gl`, `compiler/lib/backend/link/{amd64,arm64}/obj.gl`

**6.15 The check of functions without a stack check** (optional, S, 1 page)  
The deepest chain of such functions must fit in 800 bytes: heights over the call graph.  
*Required or optional:* Without it a change to the runtime can overflow a stack and say nothing.  
*Test:* -ldflags=-debugnosplit.  
*After:* 6.4, 5.16  
*Sources:* `compiler/lib/backend/link/ld/stackcheck.gl`, `compiler/lib/internal/objabi/stack.gl`

**T.4 Testing machine code and executables** (required, M, 1 page)  
Comparing bytes with the real assembler, compiler and linker; what may differ; a third opinion from a disassembler; running each tool by hand with an importcfg; a small object reader; looking at a file that will not start.  
*Test:* Every command is run by the site's check.  
*After:* 6.14, A.3  
*Sources:* `compiler/lib/internal/obj/{arm64,x86}/asm_test.gl`, `scripts/check-cross.sh`

**6.16 Where variables are, for a debugger** (optional, L, 1 page)  
Following each variable through registers and slots, joining at merges with balanced trees that share, the encoded lists.  
*Test:* The step files in ssa/testdata.  
*After:* 4.20, 4.21  
*Sources:* `compiler/lib/backend/ssa/debug.gl`, `compiler/lib/backend/abt`

**6.17 DWARF: functions, scopes and lines** (optional, L, 1 page)  
Abbreviations, entries for functions, inlined calls, scopes and variables, the line program, corrections for inlined variables.  
*Required or optional:* Programs run without it and cannot be debugged.  
*Test:* dwarfdump on both, as text, and --verify.  
*After:* 6.16, 6.2  
*Sources:* `compiler/lib/internal/dwarf`, `compiler/lib/internal/obj/dwarf.gl`, `compiler/lib/backend/dwarfgen`

**6.18 DWARF: types, units and tables** (optional, L, 1 page)  
Types made from descriptors, enums as variants, units, frames, version 5 on Linux and older tables on macOS, compression.  
*Test:* scripts/check-debug.sh.  
*After:* 6.17, 6.9  
*Sources:* `compiler/lib/backend/link/ld/{dwarf,decodesym}.gl`

**6.19 Debugger scripts** (optional, S, 1 page)  
Showing enums, unions, tuples, strings, lists and maps in lldb and gdb.  
*Test:* A session that prints s = Shape.Circle(r: 1).  
*After:* 6.18  
*Sources:* `scripts/lldb`, `scripts/gdb`, `runtime/lib/runtime-gdb.py`

**6.20 What the linker has and Gloss does not use** (optional, S, 1 page)  
C objects, the external linker, Windows, AIX, plug-ins, shared builds: what the files are, why they are there, and what a rebuild may leave out.  
*Required or optional:* The build command never passes a C object.  
*Test:* -ldflags=-linkmode=external still gives a program that runs.  
*After:* 6.14  
*Sources:* `compiler/lib/backend/link/{loadelf,loadmacho,loadpe,loadxcoff}`, `compiler/lib/internal/{debug,xcoff,zstd,extcmd}`

### Part 7. Start-up

**7.1 What the runtime is made of** (required, S, 1 page)  
The layers runtime, sys, prelude, std; which package may use what (nil pointers, tasks, channels); what runtime code must not do, and the attributes that hold it to that; the experiments that are on; the 58 packages the running program needs.  
*Test:* `gloss list -deps` equals the page's list.  
*After:* 3.17  
*Sources:* `runtime/README.md`, `runtime/lib/{stubs,stubs2,linkname}.gl`, `runtime/lib/internal/{goarch,goos,goexperiment}`

**7.2 Tasks, threads and processors as data** (required, M, 1 page)  
Every field of g, m, p and sched that a rebuild needs, who writes it and under which lock; the states; saved registers; links the collector does not see; the offsets that assembly knows.  
*Test:* Offsets read from debug information by lldb.  
*After:* 7.1, A.3  
*Sources:* `runtime/lib/{runtime2,runtime,extern}.gl`

**7.3 Atomics and bit operations** (required, L, 1 page)  
Each operation as instructions on arm64, with and without the newer atomics, and on amd64, with the lock prefix and what needs none; the memory order promised, and why amd64 gives most of it unasked; typed wrappers, bits, overflow-checked products, byte orders.  
*Test:* One function for each, with -S.  
*After:* 7.1, 4.11  
*Sources:* `runtime/lib/internal/runtime/{atomic,sys,math}`, `runtime/lib/math/bits`, `runtime/lib/sync/atomic`, `runtime/lib/internal/byteorder`, `runtime/lib/atomic_pointer.gl`

**7.4 Copying, clearing, comparing, searching** (required, XL, 2 pages)  
Page 1: the simple correct version, then the size ladder and the vector loops of arm64. Page 2: the same routines on amd64 in full, with 16 and 32 bytes at a time, and the string instructions where they win.  
*Required or optional:* A loop over words is enough; the rest is speed.  
*Watch:* A pointer must never be copied in two halves: the collector may be reading it.  
*Test:* The memory tests of runtimetest.  
*After:* A.3  
*Sources:* `runtime/lib/{memmove,memclr}_*.s`, `runtime/lib/internal/{bytealg,stringslite}`

**7.5 Registers, the current task, switching stacks** (required, XL, 2 pages)  
Page 1, arm64, and page 2, amd64: where g lives, in a register and in thread-local storage; each routine in full: gogo, mcall, systemstack, goexit, asmcgocall; frame pointers at a root.  
*Test:* The page's code assembled gives the same bytes as in a program.  
*After:* 7.2  
*Sources:* `runtime/lib/asm_{arm64,amd64}.s`, `runtime/lib/tls_*`, `runtime/lib/{go_tls,textflag}.h`

**S.1 System calls on macOS** (required, M, 1 page)  
No stable kernel interface, so everything goes through the system library: the trampolines, the switch to the thread's own stack, errno; the 50 or so calls; making a thread; processors and page size.  
*Test:* nm -u of a program.  
*After:* 7.5, 6.11  
*Sources:* `runtime/lib/{sys_darwin,sys_libc,os_darwin,mem_darwin,defs_darwin_arm64}.gl`, `runtime/lib/sys_darwin_arm64.s`

**S.2 System calls on Linux** (required, L, 1 page)  
The call conventions of arm64 and amd64 and their errors, clone and the child's first instructions on each, futex, the clock without a system call, signal return, counting processors; what changes when a C library is present.  
*Required or optional:* The clock and random numbers without system calls are optional.  
*Test:* strace -f, on Linux. The Linux builds have been made but not yet run for this plan.  
*After:* 7.5  
*Sources:* `runtime/lib/sys_linux_*.s`, `runtime/lib/{os_linux,mem_linux,vdso_linux,vgetrandom_linux}.gl`, `runtime/lib/internal/runtime/syscall/linux`

**7.6 Settings, the processor's features, random numbers** (required, M, 1 page)  
GLOSS_DEBUG and the other variables, read before there is an allocator; finding features; seeds, ChaCha8 and the cheap generator; how many processors to use, and Linux's limits.  
*Required or optional:* Features and a random source are required.  
*Test:* ChaCha8 from a fixed seed.  
*After:* S.1, S.2  
*Sources:* `runtime/lib/{runtime1,rand,cpuflags,cgroup_linux}.gl`, `runtime/lib/internal/{cpu,chacha8rand,godebugs,runtime/cgroup}`

**7.7 Locks and sleeping threads** (required, L, 1 page)  
The lock's word and its states, spinning, the stack of waiters, one-shot sleep and wake on both systems, the order in which locks may be taken, lists without locks.  
*Required or optional:* A plain futex lock would do.  
*Test:* runtimetest's lock tests with 1, 2 and many processors.  
*After:* 7.6, 7.3  
*Sources:* `runtime/lib/{lock_spinbit,lock_futex,lock_sema,lockrank,lfstack,tagptr_64bit,rwmutex,list_manual}.gl`

**7.8 From the kernel to the first task** (required, L, 1 page)  
The entry point and rt0_go line by line, for arm64 and for amd64, arguments and environment, schedinit in its exact order and why each step is where it is. Parts taught later are named by what they must provide.  
*Watch:* Random numbers before the allocator, the processor's features before hashing, hashing before any map.  
*Test:* lldb prints the order in which the functions run.  
*After:* 7.7, 6.10  
*Sources:* `runtime/lib/rt0_*.s`, `runtime/lib/asm_arm64.s`, `runtime/lib/{proc,runtime1,env_posix,security_unix,fds_unix}.gl`

**7.9 main, initialization and exit** (required, S, 1 page)  
What the first task does, the init records, main, leaving while other tasks run, exit hooks.  
*Test:* GLOSS_DEBUG=inittrace=1.  
*After:* 7.8, 6.6  
*Sources:* `runtime/lib/proc.gl`, `runtime/lib/internal/runtime/exithook`, `runtime/lib/panic.gl`

**7.10 The first boot: the smallest runtime** (required, M, 1 page)  
A runtime of a few hundred lines, given whole as code, that runs area(): one thread, one task with a large stack, memory handed out and never taken back, print by write, panic by exit. Which of the 227 functions it must have and which may stop the program. The order in which part 8 replaces its pieces.  
*Test:* The page's code is built and prints "total 15.14". It does not exist yet: it must be written and tested with the page.  
*After:* 7.9, 7.4  
*Sources:* `runtime/lib/stubs.gl`, `runtime/lib/print.gl`, `compiler/lib/backend/typecheck/builtin.gl`

### Part 8. The runtime

**8.1 Type descriptors at run time** (required, M, 1 page)  
Finding a type from an offset, several modules, equal types that are not the same pointer, methods, types as text with Gloss's names put back.  
*Test:* Every type symbol of a program printed and compared.  
*After:* 7.10, 3.39  
*Sources:* `runtime/lib/{type,typetext}.gl`, `runtime/lib/internal/abi/type.gl`

**8.2 Address space and pages** (required, XL, 2 pages)  
Page 1: states of memory, arenas, spans and finding one from an address, fixed-size allocators. Page 2: the page allocator: bitmaps, a tree of summaries, first fit, a cache for each processor.  
*Required or optional:* A list of free pages can stand in at first.  
*Test:* A trace of requests through both.  
*After:* 7.7  
*Sources:* `runtime/lib/{mheap,mpagealloc,mpagealloc_64bit,mpallocbits,mpagecache,mranges,mem,mfixalloc,malloc}.gl`

**8.3 Allocating an object** (required, L, 1 page)  
68 size classes, the three levels from processor to heap, each path of mallocgc, zeroing, what is charged to the collector, the versions made for one size.  
*Required or optional:* Versions for one size and the tiny allocator are optional.  
*Test:* Class and rounded size of every size to 32,768.  
*After:* 8.2, 8.1  
*Sources:* `runtime/lib/{malloc,malloc_stubs,malloc_generated,malloc_tables_generated,mcache,mcentral,mspanset,msize}.gl`, `runtime/lib/internal/runtime/gc`

**8.4 Equality and hashing** (required, M, 1 page)  
Plain memory, floats, interfaces, unhashable types, the hash with the AES instructions of arm64 and of amd64 and without, seeds.  
*Required or optional:* The AES form is optional.  
*Test:* Fixed inputs and keys with cpu.all=off.  
*After:* 8.1, 3.38  
*Sources:* `runtime/lib/alg.gl`, `runtime/lib/internal/runtime/maps/{runtime_alg,runtime_hash64}.gl`, `runtime/lib/internal/runtime/maps/memhash_*.s`

**8.5 Maps** (required, XL, 2 pages)  
Page 1: groups of 8, control bytes, probing, small maps, growing and splitting, deleting. Page 2: iteration while the map changes, the versions for common keys, detecting misuse.  
*Test:* Random operations, with changes during iteration, against a simple model.  
*After:* 8.4, 8.3  
*Sources:* `runtime/lib/internal/runtime/maps`, `runtime/lib/{map,map_fast32,map_fast64,map_faststr}.gl`, `runtime/lib/internal/abi/map.gl`

**8.6 Strings and lists** (required, M, 1 page)  
The two headers, growth to the number, buffers on the stack, joining, bytes and runes, bad UTF-8, the library's string functions.  
*Test:* Capacity after push for many sizes.  
*After:* 8.3, 7.4  
*Sources:* `runtime/lib/{slice,string,utf8}.gl`, `runtime/lib/internal/unsafeheader`, `sys/lib/str`

**8.7 Interfaces and type switches** (required, M, 1 page)  
Both interface forms, the table of method tables, filling one, caches at each site, small values that need no memory.  
*Required or optional:* Site caches are optional.  
*Test:* Messages of failed assertions.  
*After:* 8.4, 8.3  
*Sources:* `runtime/lib/iface.gl`, `runtime/lib/internal/abi/{iface,switch}.gl`

**8.8 Finding frames** (required, L, 1 page)  
From an address to a function; from a function to its frame, on every kind of stack; inlined calls; printing a traceback with arguments.  
*Test:* Every address against debug information.  
*After:* 7.10, 6.8  
*Sources:* `runtime/lib/{symtab,symtabinl,traceback,stkframe}.gl`, `runtime/lib/internal/abi/symtab.gl`

**8.9 Defer, panic and recover** (required, L, 1 page)  
The three kinds of defer, the panic's walk, the exact rule for recover, leaving through the function's own return, messages and exit status, errors that cannot be recovered.  
*Test:* Crash tests: output and status.  
*After:* 8.8, 4.9  
*Sources:* `runtime/lib/{panic,print}.gl`

**8.10 Failed checks and error values** (required, S, 1 page)  
The packed number that says which bound failed and where its values are; the messages; errors as values, wrapping.  
*Test:* Encoding and decoding over all inputs.  
*After:* 8.9  
*Sources:* `runtime/lib/{error,panic}.gl`, `runtime/lib/internal/abi/bounds.gl`, `runtime/lib/errors`

**8.11 Tasks and queues** (required, L, 1 page)  
Making a task and its first frame, parking and waking, the queue of 256 without locks, the shared queue, taking half, leaving, what a new task inherits.  
*Test:* runtimetest's task tests with 1, 2 and many processors.  
*After:* 8.3, 7.9  
*Sources:* `runtime/lib/{proc,gloss}.gl`

**8.12 Finding work** (required, L, 1 page)  
The search in its order, stealing, how many threads may look at once and the barrier that keeps a task from being missed, threads sleeping and starting, detecting that all are asleep.  
*Required or optional:* One shared queue would run programs.  
*Test:* schedtrace; the deadlock message.  
*After:* 8.11  
*Sources:* `runtime/lib/proc.gl`

**8.13 System calls, the monitor, stopping the world** (required, L, 1 page)  
Leaving a processor behind and taking it back, the monitor's intervals, stopping and starting everything, changing the number of processors.  
*Test:* Tests of system calls and of changing MaxProcs.  
*After:* 8.12  
*Sources:* `runtime/lib/proc.gl`

**8.14 Signals** (required, L, 1 page)  
The table, stacks for handlers, the handler's decisions, a fault made into a panic, delivery to the program, ending with the right status; the record of saved registers of each of the three targets, field by field.  
*Required or optional:* Delivery to programs is optional.  
*Test:* Signal and crash tests.  
*After:* 8.13, 8.9  
*Sources:* `runtime/lib/{signal_unix,signal_arm64,signal_amd64,signal_darwin,sigtab_linux_generic,sigqueue}.gl`

**8.15 Interrupting a task** (required, L, 1 page)  
At a stack check, and anywhere by a signal: which places are safe, saving every register on arm64 and on amd64 (with the wide vector registers), continuing.  
*Required or optional:* Without the signal, a loop with no calls can hold up a collection for ever.  
*Test:* testPreemptTightLoop.  
*After:* 8.14, 5.16  
*Sources:* `runtime/lib/{preempt,preempt_xreg,signal_unix}.gl`, `runtime/lib/preempt_*.s`

**8.16 Where the pointers are** (required, L, 1 page)  
Masks for types, heap objects by size, globals and stack frames; masks as programs; finding an object from any address inside it.  
*Test:* Masks against the symbols of -S.  
*After:* 8.3, 5.3, 8.8  
*Sources:* `runtime/lib/{mbitmap,type,stkframe,symtab}.gl`

**8.17 Stacks that grow** (required, L, 1 page)  
The guard, growing by copying, every pointer that must be corrected, shrinking, pools.  
*Required or optional:* Shrinking is optional.  
*Watch:* Nothing in the heap may point into a stack.  
*Test:* Tests of deep recursion and of pointers into stacks.  
*After:* 8.16, 8.15  
*Sources:* `runtime/lib/stack.gl`, `runtime/lib/asm_arm64.s`

**8.18 Marking** (required, XL, 3 pages)  
Page 1: the phases and their two short stops. Page 2: the write barrier, why it shades both pointers, its buffer. Page 3: roots, work lists, workers, large objects in pieces, scanning a stack, knowing that marking has ended.  
*Required or optional:* Marking with the world stopped is a valid first version.  
*Test:* GLOSS_GC=1 GLOSS_DEBUG=gccheckmark=1 marks again and compares.  
*After:* 8.17, 4.15  
*Sources:* `runtime/lib/{mgc,mgcmark,mgcwork,mbarrier,mwbbuf,mgcstack}.gl`

**8.19 Sweeping and giving memory back** (required, L, 1 page)  
One counter that says a span's state, mark bits become allocation bits, sweeping in the background and on demand; memory returned to the system at a steady cost.  
*Required or optional:* Giving memory back is optional.  
*Test:* gctrace and scavtrace; clobberfree=1.  
*After:* 8.18  
*Sources:* `runtime/lib/{mgcsweep,mgcscavenge}.gl`

**8.20 When to collect** (required, M, 1 page)  
The goal and the trigger, a quarter of the processors, work asked of allocating tasks, a memory limit, the cap.  
*Required or optional:* A goal and a trigger are enough.  
*Test:* The numbers of gcpacertrace recomputed.  
*After:* 8.19  
*Sources:* `runtime/lib/{mgcpacer,mgclimit}.gl`

**8.21 Marking a span at a time** (optional, M, 1 page)  
The form that is on in this build: queue spans instead of objects, two sets of bits, ownership, kernels for wide vectors.  
*Required or optional:* Marking object by object finds the same.  
*Test:* The plain versions in the source.  
*After:* 8.18  
*Sources:* `runtime/lib/mgcmark_greenteagc.gl`, `runtime/lib/internal/runtime/gc/scan`

**8.22 Finalizers, cleanups, weak and pinned pointers** (optional, M, 1 page)  
Records attached to a span, their queues and tasks, when an object may come back.  
*Required or optional:* No library package uses them.  
*Test:* testFinalizerAndCleanup.  
*After:* 8.19  
*Sources:* `runtime/lib/{mfinal,mcleanup,pinner,mheap}.gl`

**8.23 Timers and clocks** (required, M, 1 page)  
A heap of four children on each processor, changes left for later, timers of channels, sleeping, how the scheduler waits for the next one.  
*Test:* Timer tests.  
*After:* 8.12  
*Sources:* `runtime/lib/{time,timestub,time_nofake}.gl`

**8.24 Waiting for the network** (optional, M, 1 page)  
One record for each descriptor, registration once, a list of tasks to wake, waking the waiter, stale events, deadlines.  
*Required or optional:* Without it each blocked read holds a thread.  
*Test:* net_test of runtimetest.  
*After:* 8.23  
*Sources:* `runtime/lib/{netpoll,netpoll_kqueue,netpoll_kqueue_event,netpoll_epoll}.gl`, `sys/lib/host/net.gl`

**8.25 Channels** (required, M, 1 page)  
The record and its three invariants, sending and receiving as lists of cases, copying straight into a waiting task's stack, closing.  
*Test:* chan_test.  
*After:* 8.12, 8.17  
*Sources:* `runtime/lib/chan.gl`

**8.26 Select** (required, M, 1 page)  
Two orders, one random and one by address; three passes; the race for a waiting task; the short forms.  
*Test:* Select tests, fairness among them.  
*After:* 8.25  
*Sources:* `runtime/lib/select.gl`, `std/lib/sync/tasks.gl`

**8.27 Semaphores and the locks on them** (required, L, 1 page)  
Waiting by address; the mutex's word and starvation; read locks, groups, once, conditions, pools, the concurrent map.  
*Test:* sync_test.  
*After:* 8.12  
*Sources:* `runtime/lib/sema.gl`, `runtime/lib/internal/sync`, `runtime/lib/sync`

**8.28 Running an iterator by hand** (optional, S, 1 page)  
Two tasks that change places without the queues.  
*Required or optional:* Only pulling needs it.  
*Test:* Generator tests.  
*After:* 8.12, 3.8  
*Sources:* `runtime/lib/coro.gl`, `runtime/lib/iter`

**8.29 Calling C** (optional, L, 1 page)  
The block of registers and stack, the C conventions of the three targets, leaving the scheduler meanwhile, loading libraries, what importing ffi does to a Linux program.  
*Required or optional:* macOS's own system calls use the same idea.  
*Test:* Tests of std.c and sys.ffi.  
*After:* 8.13, 1.11  
*Sources:* `runtime/lib/{gloss_ffi,cgocall}.gl`, `runtime/lib/gloss_ffi_*.s`, `sys/lib/ffi`, `std/lib/c`

**8.30 C calling Gloss** (optional, M, 1 page)  
The 256 entries, the way back to the task's stack, threads C made, panics in a callback, and exported functions as named symbols in the executable.  
*Test:* compiler/tests foreign_threads; nm -g.  
*After:* 8.29, 6.12  
*Sources:* `runtime/lib/{gloss_callback,cgocall,proc}.gl`, `runtime/lib/gloss_callback_*.s`, `compiler/lib/backend/link/ld/go.gl`

**8.31 Reflection** (required, XL, 2 pages)  
Page 1: a value with its type and flags, reading everything. Page 2: calling, making functions and types.  
*Required or optional:* fmt needs page 1; page 2 is optional.  
*Test:* fmt's tests.  
*After:* 8.7, 8.5, 4.1  
*Sources:* `runtime/lib/reflect`, `runtime/lib/internal/reflectlite`, `sys/lib/reflect`

**8.32 Profiles, traces and metrics** (optional, M, 1 page)  
The design of each and the formats they write; who reads them.  
*Required or optional:* glossc -cpuprofile is lost without it.  
*Test:* A written profile opened by another reader.  
*After:* 8.14, 8.8  
*Sources:* `runtime/lib/{cpuprof,profbuf,mprof,trace,tracebuf,metrics,histogram}.gl`, `runtime/lib/internal/trace/tracev2`, `compiler/lib/internal/pprof`

**T.5 Testing and debugging a runtime** (required, M, 1 page)  
The order to bring it up in, the settings that find faults, reading a fatal error, lldb scripts for its structures, the stress run, and not installing a broken one.  
*Watch:* A toolchain built with a broken runtime does not run. Try one program under a time limit before installing.  
*Test:* Every command is run by the site's check.  
*After:* 8.27, 8.20  
*Sources:* `std/lib/internal/runtimetest`, `scripts/{check-runtime,runtime-stress}.sh`, `runtime/lib/mcheckmark.gl`

### P. The prelude and the core of std

**P.2 Numbers to text and back** (required, L, 1 page)  
Integers, shortest floats, fixed digits, parsing by the fast way and the exact way, quoting. One algorithm in three copies.  
*Watch:* Needed by the compiler itself, for literals.  
*Test:* Every f32 and random f64 values, both ways.  
*After:* 7.3  
*Sources:* `runtime/lib/internal/strconv`, `runtime/lib/strconv`, `std/lib/internal/strconv`

**P.3 Unicode and mathematics** (required, M, 1 page)  
Range tables and their search, UTF-8 by first byte; which functions are instructions, which assembly, and how the others reduce their argument.  
*Required or optional:* Most of mathematics is optional.  
*Test:* Every rune in every category against Unicode 17.0.0.  
*After:* 7.3  
*Sources:* `runtime/lib/unicode`, `runtime/lib/unicode/utf8`, `runtime/lib/math`

**P.4 Option, Result, collections and iterators** (required, L, 1 page)  
internal/core and what the prelude adds; methods of built-in types; iterators as functions and the operations over them; the functions that are set later to avoid an import cycle.  
*Test:* The prelude's own tests on the rebuild.  
*After:* P.2, 3.8, 8.6, 8.5  
*Sources:* `runtime/lib/internal/core`, `prelude/lib/{core,collections,string,number,debug,deep}.gl`

**P.5 Sorting, streams and the context** (required, M, 1 page)  
The stable sort and the fast one; pushing values through; the context a task carries, inherits, and puts back.  
*Required or optional:* Only the context's hooks are known to the compiler.  
*Test:* The prelude's tests.  
*After:* P.4, 8.11  
*Sources:* `prelude/lib/{sort,text,stream,context}.gl`, `runtime/lib/{slices,cmp}`

**S.3 The seam between std and the system** (required, L, 1 page)  
What std asks for and where it comes from; files, processes, clocks, sockets; error numbers; starting a program with fork and exec, and what the child may not do.  
*Required or optional:* Sockets are optional, and wait through 8.24.  
*Test:* sys/host's tests; scripts/check-sys-linux.sh.  
*After:* S.1, S.2, 8.13  
*Sources:* `sys/lib/{sys.gl,host,os,atomic}`, `runtime/lib/syscall`, `runtime/lib/internal/oserror`

**P.6 The std packages the compiler knows, and println** (required, M, 1 page)  
sync's spawn, channels and select; c's hooks; testing's program; and the whole path of fmt.println(`total ${total}`) to the write.  
*Required or optional:* c and testing are optional.  
*Test:* The paths found by rg in compiler/lib equal the page's list.  
*After:* P.4, S.3, 8.26, 8.31  
*Sources:* `std/lib/{sync,c,testing,fmt}`, `compiler/lib/unified/more.gl`, `compiler/lib/build/test.gl`

### B. Building and caching

**B.1 Finding the source** (required, L, 1 page)  
A directory is a package; reading only the head of a file; conditions and file suffixes; how the tree's directories become import paths; the prelude everyone imports; packages others may not import.  
*Test:* gloss list -deps -json for every package.  
*After:* 2.7  
*Sources:* `compiler/lib/build/{load,header,config}.gl`, `compiler/lib/internal/{importpath,buildcfg}`

**B.2 The graph of actions and the cache** (required, L, 1 page)  
One task for each package, the exact commands, the text that is hashed to name an action, content against action, cache files, saved messages, how many at once.  
*Required or optional:* The cache is optional: without it everything is built again.  
*Watch:* Messages are replayed from the cache, and environment switches such as GLOSS_SSAFUNC are not in the key. At a release version the key does not see that the compiler changed: use -a or a new cache.  
*Test:* A key recomputed by hand; gloss build -x.  
*After:* B.1, 6.3, A.3  
*Sources:* `compiler/lib/build/action.gl`

**B.3 Linking through the cache, and trimming it** (optional, S, 1 page)  
The link's name, a tool's name made only of what it is compiled from, skipping a link, dropping what is five days old.  
*Test:* The package's cache, trim and trimpath tests.  
*After:* B.2, 6.13  
*Sources:* `compiler/lib/build/{action,trim}.gl`

**B.4 gloss test** (optional, M, 1 page)  
Finding tests, the package built again with them, the generated program, time limits and results.  
*Required or optional:* Needed to run this project's tests.  
*Test:* Generated programs compared.  
*After:* B.2, P.6  
*Sources:* `compiler/lib/build/test.gl`

**B.5 Projects, dependencies and the lock file** (required, L, 1 page)  
gloss.toml, names, one version for each package, git sources and their cache, gloss.lock.  
*Required or optional:* The tree needs the project file and path dependencies; fetching from git is optional.  
*Test:* The package's tests with file:// repositories.  
*After:* B.1  
*Sources:* `compiler/lib/build/packages.gl`, `docs/packages.md`

**B.6 Workspaces** (required, M, 1 page)  
Members, what they inherit, one lock file, choosing what to build. The tree itself is one.  
*Required or optional:* Required only in the form the tree uses.  
*Test:* The package's tests.  
*After:* B.5  
*Sources:* `compiler/lib/build/{workspace,patterns}.gl`

**B.7 The rest of the gloss command** (optional, S, 1 page)  
Commands and exit statuses, run, install, list, watch, flags passed on, finding the tree.  
*Test:* The package's command and flag tests.  
*After:* B.2  
*Sources:* `compiler/lib/build/{main,list,watch}.gl`, `compiler/bin/gloss`

### Z. Bootstrapping

**Z.1 A compiler with no compiler** (required, XL, 4 pages)  
Page 1: how this project got its first binary, and the way for someone with none: the stages, and what each has to be able to compile. Pages 2 to 4: the first compiler, whole, as working code. Page 2: its lexer and parser for the smaller subset of L.2. Page 3: its types and its plain code: every value has a slot on the stack, and each operation is a load, an instruction and a store, for the reader's machine. Page 4: the executable it writes itself, linked with the runtime of 7.10, and the least of prelude and std in the form it can read; then how it is widened to the second subset, the one the toolchain's own source uses, and a script in place of the build command.  
*Watch:* New writing; the source only records history, and no one has walked this path in this form. The compiler is small because its subset is. The site has the code for the first subset; for the second it says what to add, in what order, and how each step is tested. It is written in a language that a machine without Gloss has a compiler for, and in that language's plain parts (C is what the check can most often find); where there is none, the check says SKIPPED.  
*Test:* The pieces on the pages are put together, compiled and run by the site's check: the first compiler compiles the running program, which prints "total 15.14", on arm64 and on amd64. For a reader who has widened it, its output, given as GLOSS_BOOTSTRAP, must lead to the same second stage as the published release.  
*After:* B.2, L.2, 7.10  
*Sources:* `docs/history/{selfhost,base-removal}.md`, `docs/releases.md`

**Z.2 Stages and the fixed point** (required, M, 1 page)  
Built by the old, by the new, and by itself; what must be equal to the byte and what is left out of the comparison; replacing tools that are running.  
*Test:* scripts/selfhost.bash.  
*After:* Z.1, 6.13  
*Sources:* `scripts/{install,bootstrap,layout}.sh`, `scripts/selfhost.bash`

**Z.3 Releases that can be made again** (optional, M, 1 page)  
The pinned release and its digests, moving the pin, every source of difference and how it is removed, archives, what equality proves.  
*Watch:* The tree may use only what the pinned release knows; a new feature takes two steps.  
*Test:* scripts/repro.sh.  
*After:* Z.2  
*Sources:* `scripts/{fetch-bootstrap,dist,pack,repro,release-bootstrap,smoke}.sh`, `scripts/bootstrap.sums`, `docs/releases.md`

**T.6 Testing the whole** (required, M, 1 page)  
The order in which the project's own checks run, what each holds, finding a miscompiled function by halves, speed measured in pairs over three link orders.  
*Test:* scripts/ci.sh.  
*After:* Z.2  
*Sources:* `scripts/{ci,test,runtime,perfgate,zerocost,compiletime}.sh`, `scripts/check-*.sh`, `compiler/lib/backend/link/benchmark`

### X. Tools on the same trees

**X.1 The formatter** (optional, M, 1 page)  
Every token, comment and line break stays; spacing from right to left; depth from brackets; the check that the shape is unchanged.  
*Test:* The tree is unchanged by it; twice equals once.  
*After:* 1.11  
*Sources:* `compiler/lib/format`, `compiler/bin/glosstool/main.gl`

**X.2 The language server** (optional, L, 2 pages)  
Page 1: messages, documents, when to check, finding export data, columns in UTF-16. Page 2: each question answered from Info.  
*Test:* Its errors equal the compiler's on every program of compiler/tests.  
*After:* 2.18, X.1, B.1  
*Sources:* `compiler/lib/lsp`

**X.3 Programs that rewrite source** (optional, M, 1 page)  
Collect edits, order them, apply; a short entry for each migration; why a self-hosted compiler needs them.  
*Test:* rewrite_test and its data.  
*After:* X.1, 2.18  
*Sources:* `compiler/lib/{semis,colons,impls,collections,strmethods,imports,switches,idiom}`, `compiler/bin/glosstool`

**X.4 Documentation and API lists** (optional, S, 1 page)  
Doc comments as JSON; the public surface as text and the check that holds it.  
*Test:* scripts/check-api.sh.  
*After:* 1.10  
*Sources:* `compiler/bin/glosstool/{doc,api}`, `docs/compatibility.md`

## Reference pages: how complete tables are given

A chapter teaches the shape of a table and how to read it. R.1, R.19 and R.32 are examples of the three ways to make one: all by script, by script with columns written by hand, and by a program that the page prints (`README.md`, "Reference pages"). The whole table is on a reference page that a script makes from the source each time the site is built, and the site's check fails if the two differ. "Script" means the rows come from the source without retyping; "by hand" means a person writes that column and the named test holds it.

**Rewrite rules.** The notation is one rule on a line: `(Add64 (Const64 [c]) (Const64 [d])) => (Const64 [c+d])`, with a condition after `&&` where there is one. 4.6 defines it in full and gives the rule compiler. In the source every rule stands as three comments (`// match:`, `// cond:`, `// result:`); plain renames are one-line match arms. The shorter text, before alternatives such as (8|16|32) are written out, is in `rules/text`, and `rules/README.md` has the notation. The code in the short text is in Gloss's spelling, and in the comments it is in Go's (`i64(c)`, `int64(c)`). The page shows the short text; `rules/check` holds it to the comments and to the code.

**Operations.** One line each: name, what it computes, number of arguments, result type, registers, instruction, auxiliary value, flags, number. The registers are written with the names of about ten sets for each machine, `gpg gpg -> gp`, which are in a table of their own.

**Vector operations.** 4,978 of the 6,457 operations, 2,757 of the 4,961 amd64 rules and 99 of the 1,411 arm64 rules serve an experiment that is off, and the library that would call them is not in the tree. They are in files of their own, `rules/ops/simd*.ops` and `rules/text/simd*.rules`, and go on separate pages, marked unused.

**Instruction tables.** A row is opcode, operand classes, case number, size. What a case does is a formula of bit fields and is written by hand; one assembled example for each row tests it.

**How many.** A number after the name of a table is that of its rows, after `NAME.rules` that of the rules in `rules/text` as written out, without renames, and in R.3 that of the rules, sets and look-ahead rules of the grammar. The site's check compares it with the source, and fails when it is wrong by more than a tenth. The page [Which table answers which question](pages/reference.md) has the numbers of today, of all tables.

**Tables made by a program.** Where the program is shorter than its output, the page prints the program and the check compares its output with the file.

| Page | Contents | How many | Source | Notation | Made by |
| --- | --- | --- | --- | --- | --- |
| R.1 | Tokens and keywords | `tokens` 125 | `syntax/token.gl` | kind, spelling, may be a name, who assigns it | script |
| R.2 | Node kinds and views | `node-kinds` 105, `node-views` 326 | `cst/kind.gl, ast/*.gl` | kind, example, grammar rule, view and its accessors | script; rule names by hand |
| R.3 | The grammar | `grammar-rules` 184, `grammar-sets` 26, `look-ahead` 21 | `cst/parser.gl; editor/tree-sitter-gloss/grammar.js to compare` | EBNF, plus numbered look-ahead rules | by hand; checked by generated sentences |
| R.4 | Predeclared names, builtins, conversions | `predeclared` 60, `builtins` 32, `conversions` 19 | `types/universe.gl, check/call.gl` | name, arguments, result; from-to matrix | names by script, rules by hand |
| R.5 | Every diagnostic | `diagnostics` 645, `diagnostic-parts` 76 | `check/*.gl, cst/parser.gl` | message text with holes, position, the rule it holds, a test that shows it | script; rule by hand |
| R.6 | Attributes, #forms and path rules | `attributes` 18, `forms` 8, `path-rules` 177 | `check/check.gl, unified/directives.gl, types/predicates.gl` | name, where, arguments, bits; path pattern by rule | script |
| R.7 | Export data and unit codes | `unit-codes` 83, `unit-parts` 64 | `internal/pkgbits/*.gl, unified/codes.gl, noder/codes.gl` | the byte grammar: code, then its fields in order | numbers by script, fields by hand; checked by a decoder made from the page |
| R.8 | Names that carry declarations | `carriers` 18 | `unified/unit.gl, importer/importer.gl` | prefix, what follows, value, reader | script |
| R.9 | Tree operations | `tree-operations` 151, `tree-fields` 202 | `backend/ir/node.gl, node_gen.gl` | operation, struct, fields, meaning | script |
| R.10 | Runtime functions the compiler calls | `runtime-calls` 299, of which the compiler declares 228; `runtime-names` 46 | `typecheck/builtin.gl, goobj/builtinlist.gl` | Gloss signature, construct, chapter; the number is part of the object format | script; construct by hand |
| R.11 | Compiler flags and -d settings | `flags-compiler` 71, `flags-debug` 73, `flags-ssa` 22, `flags-assembler` 17, `flags-linker` 60, `flags-build` 19, `flags-variables` 33 | `backend/base/{flag,debug}.gl` | name, meaning | script |
| R.12 | General SSA operations | `ops-generic` 445, `ops-generic-vectors` 1,567 | `rules/ops/{generic,simdgeneric}.ops; history genericOps.go for what it computes` | one line: name, arguments, result type, aux, flags, what it computes | script, compared field by field with opcodeTable; what it computes by hand, and run |
| R.13 | arm64 operations | `ops-arm64` 354, `ops-arm64-vectors` 306 | `rules/ops/{ARM64,simdARM64}.ops, ssa/opGen.gl for registers and instruction; history ARM64Ops.go for what it computes` | as R.12, with the registers and the instruction | script; what it computes by hand, and run |
| R.14 | amd64 operations | `ops-amd64` 680, `ops-amd64-vectors` 3,105 | `rules/ops/{AMD64,simdAMD64}.ops, ssa/opGen.gl for registers and instruction; history AMD64Ops.go for what it computes` | as R.13 | script; what it computes by hand, and run; vectors apart |
| R.15 | General rules | `generic.rules` 1,656 (1,015 before alternatives expand) | `rules/text/generic.rules` | rule notation of 4.6, by root operation and topic; those that never apply marked, 68 when written out | script |
| R.16 | Rules for aggregates and division | `dec.rules` 47, `dec64.rules` 129, `divisible.rules` 32, `divmod.rules` 29 | `rules/text/{dec,dec64,divisible,divmod}.rules` | as R.15; dec64 and 8 of the 29 in divmod are for 32-bit machines, and one more of divmod is never reached: marked | script |
| R.17 | arm64 rules | `ARM64.rules` 1,318, `ARM64latelower.rules` 82, `simdARM64.rules` 99, and 508 renames | `rules/text/{ARM64,ARM64latelower,simdARM64}.rules` | as R.15 | script |
| R.18 | amd64 rules | `AMD64.rules` 2,204, `AMD64latelower.rules` 9, `AMD64splitload.rules` 33, `simdAMD64.rules` 2,757, and 1,131 renames | `rules/text/{AMD64,AMD64latelower,AMD64splitload,simdAMD64}.rules` | as R.15; the 2,757 vector rules on four pages of their own | script |
| R.19 | Passes and their order | `passes` 59, `pass-order` 42 | `ssa/compile.gl` | name, function, required, off, must follow | script |
| R.20 | Intrinsics | `intrinsics` 262 | `ssagen/intrinsics.gl` | package.function, machines, operation or recipe | list by script, recipes by hand |
| R.21 | arm64 instructions | `arm64-rows` 546, `arm64-opcodes` 655, `arm64-classes` 116 | `obj/arm64/{asm7,a.out}.gl` | opcodes sharing a row, operand classes, case, size; base words; a bit-field formula for each case | rows by script, formulas by hand; checked by assembling one of each |
| R.22 | arm64 scalable vectors, system registers | `arm64-vectors` 1,395, `arm64-registers` 431, `arm64-operations` 106 | `obj/arm64/{inst_gen,encoding_gen,sysRegEnc}.gl` | syntax, fixed bits, operand fields | script |
| R.23 | amd64 instructions | `amd64-instructions` 868, `amd64-examples` 1,323, `amd64-classes` 89 | `obj/x86/{asm6,aenum,anames}.gl` | opcode, form list, prefix, bytes; forms as 'operands -> case' | script; a formula for each case by hand |
| R.24 | amd64 VEX and EVEX | `amd64-wide` 2,226 | `obj/x86/avx_optabs.gl` | operands, fields, opcode byte | script |
| R.25 | Relocation types | `reloc-types` 18, `reloc-markers` 8, `reloc-rare` 15 | `objabi/reloctype.gl` | number, size, formula, range, target | numbers by script |
| R.26 | Object file records | `objfile-blocks` 19, `objfile-records` 44 | `goobj/{objfile,funcinfo}.gl` | offset tables | offsets by script, meanings by hand; checked by a reader made from the page |
| R.27 | Symbol kinds, sections, names | `symkind-object` 26, `symkind-link` 73, `symkind-names` 31 | `link/sym/symkind.gl, objabi/symkind.gl` | kind, segment, section, writable, pointers | script |
| R.28 | Shared numbers | `funcnum-ids` 24, `funcnum-flags` 4, `funcnum-pcdata` 5, `funcnum-funcdata` 8 | `runtime/lib/internal/abi/{symtab,stack}.gl, funcdata.h` | four tables | script |
| R.29 | Mach-O, ELF and DWARF constants used | `elf-constants` 111, `macho-constants` 41, `dwarf-constants` 109, `dwarf-abbrevs` 49 | `link/ld/{macho,elf}.gl, internal/dwarf` | name, value, use; hex dumps of the running program | script; the rest by reference to the public standards |
| R.30 | Descriptor, moduledata and function records | `descriptor-fields` 82, `module-fields` 98 | `internal/abi/type.gl, runtime/lib/symtab.gl` | offset, size, field, writer, reader | offsets from debug information |
| R.31 | g, m, p, sched, span and heap records | `task-fields` 244, `scheduler-fields` 141, `heap-fields` 231 | `runtime/lib/{runtime2,mheap}.gl` | as R.30, for each target | as R.30 |
| R.32 | Size classes | `size-classes` 67, and the class 0 | `internal/runtime/gc/sizeclasses.gl` | size, pages; divisor and look-ups by rule | script |
| R.33 | Runtime settings, wait reasons, lock ranks | `settings-variables` 6, `settings-debug` 34, `settings-waits` 47, `settings-ranks` 67 | `runtime/lib/{runtime1,runtime2,lockrank}.gl` | name, default, effect; text; what may be held | script; effects by hand |
| R.34 | Signals | `signals` 97 | `runtime/lib/{signal_darwin,sigtab_linux_generic}.gl` | number, name, flags | script |
| R.35 | System calls, errors and structures | `linux-calls` 44, `macos-calls` 49, `call-numbers` 674, `system-errors` 153, `system-constants` 2,751, `std-fields` 570 | `runtime/lib/syscall/z*.gl, runtime/lib/defs_*.gl` | for each target: the calls used here in full, the rest as a listing | script |
| R.36 | Tables given by the program that makes them | Unicode ranges, powers of ten, printable runes, log2, size-specialized allocators, register saving | `runtime/lib/{unicode,internal/strconv,strconv}, malloc_generated.gl, preempt_*.s` | the generator, printed in full; the table is not printed | the generator's output must equal the file |

Counts from the source, of 25 December 2026: 59 passes, 26 required, 3 off, 42 order rules; 1,656 general rules, 1,417 for arm64, 4,961 for amd64, and 129, 82, 47, 33, 32, 29 and 9 in the rest (8,395); 6,457 operations; 125 token kinds; 105 node kinds; 67 size classes and the class 0; 202 package directories.

## What is left out, and what is not settled

Left out, with the reasons in `coverage.txt`: coverage and `b.Loop` support, which never act in Gloss; Windows, AIX and plug-ins; the sanitizers and the race detector, which Gloss does not have; experiments that are off; the desktop protocols under `sys`.

Found out for this plan, by reading the source or by running it:

- With a unit named by `-glossunit` the front end does nothing, and the file is not deleted. Only the front end's own unit is.
- `-N` runs 26 passes and the full list runs 56 for `area`; with every package built `-N -l` the program still prints "total 15.14".
- The coverage phase has nothing to do because the build command never passes a coverage configuration. The `b.Loop` phase looks for a package path, "testing", that no Gloss package has.
- Two amd64 vector rules are not Go's: `(KORB ...` and `(KORW ...` of `rules/text/simdAMD64.rules`, which turn "x is a NaN or y is a NaN" into one comparison. Go has them for `KANDB` and `KANDW`, where they are wrong. Nothing in the tree makes these operations.
- Of the 5,533 rules that are not for vectors, 232 never apply in Gloss: 157 are for machines of 32 bits, and R.15 to R.18 mark the others with the reason. There may be more.
- Two arm64 rules were wrong, as Go's are: `CSINV` with a condition known to fail turned over one bit of its result and not all, and the sign of `c - x * y` was asked of `x * y - c`. Both are mended, and R.17 says what the second was.

Not settled: how the Linux builds behave when run.

## Writing it, in batches

Writers in one batch do not depend on one another's text. Each has its chapters' entries from this file, the glossary, and the chapters named under "After". Every batch ends with the site's check, and with a reader who has only the pages and says what could not be built from them.

| Batch | Chapters | Why together |
| --- | --- | --- |
| 0 | The dumps, the glossary and R.1, R.19, R.32 (done); the other reference pages with their extractors (done); the rule compiler (done) | Everything else quotes them. The rule compiler answers the first risk before anyone writes about rules |
| 1, a trial | 1.2 and 1.3 (written), 3.1, 4.20, 8.5, 5.11 | One easy, one format, three of the hardest and one table-driven. Written ahead of the chapters they build on; rebuild each from its text, then fix the rules for pages |
| 2 | L.1 to L.3, T.1, rest of part 1, 3.17, 5.1, 7.1, 7.2 | The formats and contracts others refer to |
| 3 | Part 2 with P.1; 3.10 to 3.16; 4.1 to 4.7 | Three separate areas |
| 4 | 3.2 to 3.9, T.2; 3.18 to 3.32; 4.8 to 4.19 | Continue the same three |
| 5 | 3.33 to 3.42; 4.21, T.3; rest of part 5 and A; 7.3 to 7.10 with S.1, S.2 | The path to a program that runs |
| 6 | 6.1 to 6.15, T.4; 8.1 to 8.15 | Linker beside the first half of the runtime |
| 7 | 8.16 to 8.27, 8.31, T.5; P.2 to P.6, S.3; B.1 to B.7 | Completes what is required |
| 8 | Z.1 to Z.3, T.6 | They need all of it |
| 9 | 4.22 to 4.27, 6.16 to 6.20, 8.28 to 8.30, 8.32, part X | Optional only. The site is usable before this |

One writer keeps a run of linked chapters (inference with calls, the three pages of register allocation, marking with sweeping), at most about 12,000 words. One editor reads the whole path of area() after each batch.
