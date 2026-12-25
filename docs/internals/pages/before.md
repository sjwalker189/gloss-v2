title: Before you start
tab: Before you start
search: What to know before rebuilding the Gloss compiler and runtime from this site. How to read its Gloss code and pseudocode, what required and optional mean, which language to write the first version in, and how large the whole is.

This page has what the rest of the site assumes: how to read the code shown, what the marks mean, and a plan for building the whole in steps that can each be tested.

You need to be at home in one programming language that has structs, arrays and maps. You do not need to have written a compiler, or to know Gloss.

## Reading the code

Two kinds of code appear. **Quoted code** is taken from the compiler's source when the site is generated; the line under it names the file and the declaration. **Pseudocode** is written for the page, and has a caption that says what it does.

Quoted code is Gloss. This is what you need to follow it.

| Gloss | Meaning |
|---|---|
| `val x = 1;` | a variable that is not assigned again |
| `var x = 1;` | a variable that may be |
| `fn f(a: int, b: string) bool { }` | a function: the result's type comes after the parameters |
| `struct Token { kind: TokenKind, start: u32 }` | a record with named fields |
| `Token(kind: k, start: 0)` | a new value of it |
| `enum Color { Red, Green }` | a type with a fixed set of variants; a variant may carry fields, as `Circle(r: f64)` does |
| `impl Lexer { fn peek(self) byte { } }` | methods of `Lexer`: `self` is the value it is called on |
| `fn push(&self)` | a method that may change the value it is called on |
| `match x { 1 => a, _ => b }` | the first arm whose pattern fits; `_` fits anything |
| `Option<T>`, `?T` | the same type: a value `Some(x)`, or `None` |
| `List<T>`, `Map<K, V>` | a growable array, a hash table |
| `xs[a:b]` | the part of a list or a string from index `a` up to, not including, `b` |
| `ch => ch != '\n'` | a function without a name |
| `u8`, `u32`, `int` | integers of 8 and 32 bits without a sign, and of 64 bits with one; `byte` is another name for `u8` |
| `pub` | usable from other packages |

A **package** is a directory of source files that are compiled together. `string` is a row of bytes, nearly always UTF-8 text, and indexing one gives a byte.

A block's last expression, without a `;`, is the block's value. Some of the quoted code has a pair of braces inside another pair, for no reason that matters: it was left by a program that rewrote the source from an earlier form of the language.

In pseudocode, `<-` assigns, `--` starts a comment, and indentation shows what belongs together.

## Notation

Offsets and lengths are in bytes and count from 0. `0x1f` is a hexadecimal number. A range written `a`-`z` includes both ends. In drawings and tables of tokens, `·` is a space, `⇥` a tab, `↵` a line break, and `∅` a token of no bytes; `\x80` is a byte that is no character by itself.

## Required and optional

Each section says under its title which it is.

- **Required**: without it some correct programs do not compile, or do not run as they should. This includes things that look like luxuries, such as the garbage collector.
- **Optional**: it makes programs or the compiler faster, or helps people work. Leave it out and every correct program still gives the same results. Most optimizations, the profiler, the race detector and the debugging information are optional.
- **For exactness**: needed only to treat *incorrect* or unusual input in the same way as the real compiler. A first version can differ here.

## A plan for a rebuild

A compiler can be built so that something runs early and each step is tested against the one before. The parts of this site follow the path of a program, and the order below is the order of work. They differ in one respect: the simplest back end comes before the good one.

1. Write the lexer and the parser. Test them on files alone: the tokens put end to end must give back the file, and so must the tree.
2. Write the checker for the part of the language the running program uses: functions, numbers, enums, `match`, lists.
3. Lower to the intermediate form, and write an interpreter for it. It is slow, it is small, and it gives the right answer to compare everything later with.
4. Write a back end that keeps every variable in memory and turns each operation into a few fixed instructions. Leave out all optimization.
5. Write the assembler's encoder for those instructions, and a linker that writes a file for one system. Link against a small runtime: start-up, an allocator that never frees, printing, and exit.
6. The running program now prints its line. Widen the checker and the lowering until they take the whole language.
7. Write the real runtime: scheduler, growing stacks, garbage collector. The collector needs exact tables from the back end, so the two are written together.
8. Write the SSA form, register allocation and the optimizations, one pass at a time, each compared with the simple back end's results.
9. Compile the compiler with itself.

## Which language to write it in

A compiler written in its own language needs an earlier compiler to build it the first time. Gloss's own history had one: Gloss began as a changed copy of the Go compiler, written in Go, and was moved into Gloss piece by piece. Today each new version is built with a downloaded release of an earlier one.

A rebuilder has no such release, so write the first version in any language you know that runs on your machine. When it can compile the whole language, translate it to Gloss, compile that with the first version, and then compile it again with the result. When a third build gives the same bytes as the second, the first version can be thrown away. Bootstrapping is a planned page of its own.

Until then, prefer the plain parts of the language you choose: records, arrays, maps, functions. What you write this way is quick to translate.

## How large it is

These are the lines of Gloss in the tree, tests left out, counted on {{m date}} at commit `{{m commit}}`.

| Part | Lines |
|---|---|
| the toolchain: compiler, assembler, linker, build command and tools (`compiler`) | {{m lines.compiler}} |
| the runtime and the packages below the standard library (`runtime/lib`) | {{m lines.runtime}} |
| the prelude (`prelude/lib`) | {{m lines.prelude}} |
| the operating system layer (`sys/lib`) | {{m lines.sys}} |
| the standard library (`std/lib`) | {{m lines.std}} |

The first number misleads. About 195,000 of its lines are the optimizer's rewrite rules, which a program once wrote out from a much shorter list of rules, and more are tables of instructions. The runtime's number holds large tables too, and the code for several systems. The lexer, which the first section teaches whole, is a few hundred lines.

## What the site covers

Every package of the toolchain and the runtime is listed in a file with the page that teaches it, the part that will, or the reason that none does, and the site's check fails when a package is missing from the list. These are taught by the pages written so far.

{{coverage}}
