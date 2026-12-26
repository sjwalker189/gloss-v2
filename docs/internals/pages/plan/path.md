title: What you will build
tab: What you will build
search: The whole path from a Gloss source file to a running program on one page. It names the programs and the libraries, follows one expression of the running program through nine forms, lists what each stage hands to the next, and builds the program with the compiler and the linker called by hand.
chapter: L.1
place: 1
need: Required. The rest of the site says how each stage works; this page says what goes into it and what comes out.

{{dump asm area :: CBNZW :: JMP | FMULD | The machine code of the arm `Circle(r) => 3.14 * r * r`, for arm64: offset, bytes, line of the source, instruction. It tests which variant `s` is, loads 3.14, and multiplies twice.}}

On its way from that arm to a running program the code has nine forms. Each is made from the one before it, by a stage that knows only those two. A person who writes a compiler as one piece has to understand all of it at once. Here each stage can be understood, built and tested by itself, and this page is the map of them.

## The programs

Four programs do the work, and four bodies of source go into every program that they make.

```graph right | From the source to a program. The boxes in the middle are programs. `glossc` has two halves, which hand each other a file. `gloss`, which calls them all, is not drawn.
src -> front
front -> back : unit
back -> arch
asm -> glossasm
glossasm -> arch
arch -> link
link -> prog
src : main.gl / package
asm : one.s / assembly
front : glossc / front end
back : glossc / back end
glossasm : glossasm
arch : main.a / archive
link : glosslink
prog : area / program
```

| Program | It reads | It writes | Lines, tests left out |
| --- | --- | --- | --- |
| `gloss` | the project, and the time and contents of its files | nothing itself: it calls the others, once for each package, and keeps what they made | {{m plan.lines.build}} |
| `glossc`, front end | the source of one package, and the [[export data]] of those that it imports | the [[unit]], or messages | {{m plan.lines.front}} |
| `glossc`, back end | the unit, and the same export data | an [[archive]]: export data and an object | {{m plan.lines.back}}, of which {{m lines.rewrite}} are rewrite rules written out |
| `glossasm` | a file in assembly | an object, which goes into the archive of its package | {{m plan.lines.asm}}, with the encoders of both machines, which `glossc` uses too |
| `glosslink` | the archives of all packages | the program | {{m plan.lines.link}} |

A fifth, `glosstool`, formats source and serves editors. Nothing needs it to build a program.

A program that prints one line is made of {{m plan.packages}} packages besides its own. They are compiled like any other, from these four places in the tree:

| Source | What it is |
| --- | --- |
| `runtime/lib` | the runtime: start, memory, tasks, maps, and the packages it stands on. A part is assembly |
| `sys/lib` | what the library asks of the operating system |
| `prelude/lib` | what every file has without an import: `Option`, the methods of lists, the helpers that the compiler calls |
| `std/lib` | the standard library: `std.fmt` |

So the compiler is not the whole of the work. `fmt.println` in the running program is a function in Gloss, and your compiler has to compile it, and all below it, before the line appears. [The first subset](first.md) shows how to put that off.

## One expression through nine forms

This is `3.14 * r * r` on its way. The names of the forms are used on the whole site. Do not try to read each dump now: the point is what is added and what is lost from one to the next.

**1. Tokens.** The lexer cuts the bytes into names, numbers and operators. Nothing is lost.

{{tape 3.14 * r * r | | Nine tokens. The spaces are tokens too.}}

**2. The tree.** The parser finds what belongs to what: the first `*` is inside the second. Nothing is lost here either: the leaves of the tree are the tokens.

{{dump tree area :: BinaryExpr 154..166 :: Ident "r" +3 | BinaryExpr | The same expression as nodes, with the offsets of their first byte and of the byte after their last. White space is left out of the dump.}}

**3. Types.** The checker finds what each name means and what type each expression has. The tree stays as it is; the answers stand in tables beside it.

{{dump types :: 154     3.14 * r * r :: +4 | Constant | The offset, the expression, its type, and whether it is a value, a variable or a constant. The number has no type of its own yet, and the operator gives it that of `r`.}}

**4. The unit.** The front end writes all that it knows as a file, and ends. The names of the source and their places are still in it. The layout of the file is not that of the memory: it is made to be read in parts.

{{dump unit sections | Body | The sections of the unit of the running program, and how many pieces each has. The two functions are the two of `Body`.}}

**5. The back end's tree.** The back end reads the unit into nodes of its own. Here `match` is gone: an enum is a struct with a tag, and `Circle(r)` has become a test of the tag and a load from the first slot.

{{dump ir area before walk :: MUL float64 :: +4 | LITERAL-3.14 | The expression as the back end has it, with the types under their inner names. `# main.gl:11:16` is the place in the source.}}

**6. SSA.** The tree becomes a graph of values. Each value is computed once, and a variable is only a name for the value that it has at a place. Most of the optimizer works on this form.

{{dump ssa area start :: b6: :: Plain | Mul64F | The arm as a block of SSA, before any pass. `v15` is the field of the enum, and `v16` the constant, which an earlier block has.}}

**7. Instructions.** The passes replace operations by those of the machine, give each value a register and put the blocks in a row. What was a graph is a list again.

{{dump ssa area genssa :: FMOVD	$(3 :: FMULD	F1 | F1 | The same three values as instructions. Where a jump goes and how a constant is loaded is not settled yet.}}

**8. The object.** The assembler's half of `glossc` turns the instructions into bytes. An address in another place is not known yet. A [[relocation]] says where one is missing.

{{dump asm area :: rel :: rel | R_ARM64_PCREL_LDST64 | The relocation in `area`: the eight bytes from offset 8 on load the constant, and the linker has to put its address in.}}

**9. The program.** The linker keeps what is reached from the start, gives everything an address, and fills in the relocations.

{{dump symbols main. plain on linux/arm64 | main.area | The program's own functions in the executable. Here inlining is off: otherwise `area` is copied into `main` and has no symbol.}}

**The run.** The system loads the file and jumps to the runtime, which makes the first task and calls `main.main`. It prints `total 15.14`.

## What is handed on

At six of these places the form can be exchanged: your stage reads what the real one wrote, or the real one reads what yours wrote. Such a place is a [[seam]]. Seams make it possible to test a stage before the next one exists. Without them all stages would have to be ready before the first test, and one wrong number at the end would have to tell in which of them the mistake is.

| Seam | What is handed on | Where it is | Yours is right if |
| --- | --- | --- | --- |
| tokens | a list of kinds, starts and lengths | in memory | it is equal, token for token |
| tree | nodes and tokens | in memory; `cst.dump` prints it | it is equal, node for node |
| unit | one checked package | a file, `glossunit-` and a number, in `TMPDIR` | the real back end makes a program of it that runs. Equal bytes need the same numbers for the pieces too |
| object archive | export data and an object | a file, `main.a` | the real linker takes it, and the program runs. Function by function the bytes can be equal |
| executable | the program | a file | it runs, and prints the same |
| runtime packages | a package with the names that the compiler and the other packages expect | a directory of source | programs built with it do the same |

The forms between two seams, 5 to 7 in the list above, are made of pointers in one process. Nothing can be exchanged there, but the real compiler prints each of them, and the text can be compared. [[The chapter on testing => T.1]] has the command for each seam, and says how to find the first difference.

## The path by hand

`gloss build` hides the steps. These commands are the same without it: the first asks for the compiled packages, the others compile and link.

```run | The running program is `main.gl`. `$T` is the directory of the tools, `pkg/tool/` and the name of the machine in the tree. On macOS the compiler gets the flag `-shared`, since a program there may be loaded anywhere.
gloss list -deps -export -f '{{if .Export}}packagefile {{.ImportPath}}={{.Export}}{{end}}' main.gl >importcfg
case $(uname) in Darwin) shared=-shared ;; *) shared= ;; esac
"$T/glossc" -p main $shared -importcfg importcfg -pack -o main.a main.gl
"$T/glosslink" -importcfg importcfg -o area main.a
./area
```

```output
total 15.14
```

The file `importcfg` has a line for each package, with the path of its archive. The compiler looks up the packages that `main.gl` imports, and the linker all of them. When your compiler takes the place of `glossc` in the third line, or your linker that of `glosslink` in the fourth, the last line tells whether it worked.

## Three targets

| Target | Processor | System | Files |
| --- | --- | --- | --- |
| `darwin/arm64` | arm64 | macOS | Mach-O |
| `linux/arm64` | arm64 | Linux | ELF |
| `linux/amd64` | amd64, also called x86-64 | Linux | ELF |

You need one of them. The first four forms are the same for all three, but for the sizes of a few constants of the runtime. The text builds arm64 first and amd64 after it, each in full; [the order](order.md#your-machine) says which chapters you can pass over.

The compiler does not care on which machine it runs: with `GLOSS_OS` and `GLOSS_ARCH` set, `gloss build` makes a program for any of the three on each of them. So the bytes for all three can be compared on one machine, and only the last step, the run, needs the other.
