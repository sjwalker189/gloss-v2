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
| `Lexer(src: s)` | fields that are not named get their zero value: 0, empty, or the first variant of an enum |
| `enum Color { Red, Green }` | a type with a fixed set of variants; a variant may carry fields, as `Circle(r: f64)` does |
| `Color.Red`, `Red` | the same variant: the type's name may be left out where it is known |
| `impl Lexer { fn peek(self) byte { } }` | methods of `Lexer`: `self` is the value it is called on |
| `fn push(&self)` | a method that may change the value it is called on |
| `match x { 1 => a, _ => b }` | the first arm whose pattern fits; `_` fits anything, and `_ => {}` does nothing |
| `A \| B => x` | one arm for either pattern |
| `Some(k) => k` | the pattern gives the name `k` to what the value holds |
| `for cond { }` | repeats while the condition holds; Gloss has no `while` |
| `for x in xs { }`, `for i, x in xs { }` | once for each element; the second form has its index too |
| `Option<T>`, `?T` | the same type: a value `Some(x)`, or `None` |
| `List<T>`, `Map<K, V>` | a growable array, a hash table |
| `xs[a:b]` | the part of a list or a string from index `a` up to, not including, `b` |
| `make(List<T>, 0, n)` | an empty list with room for `n` elements |
| `append(xs, x)`, `append(xs, ...ys)` | the list with `x` added; with all elements of `ys` added |
| `len(xs)`, `min(a, b)` | the number of elements or bytes; the smaller of two |
| `ch => ch != '\n'` | a function without a name |
| `fn(u8) bool` | the type of a function that takes a `u8` and gives a `bool` |
| `u32(n)` | `n` converted to another type of number |
| `u8`, `u32`, `int` | integers of 8 and 32 bits without a sign, and of 64 bits with one; `byte` is another name for `u8` |
| `pub` | usable from other packages |

A **package** is a directory of source files that are compiled together. `string` is a row of bytes, nearly always UTF-8 text, and indexing one gives a byte.

A block's last expression, without a `;`, is the block's value. Two things in the quoted code can puzzle. It sometimes has a pair of braces inside another pair, which a program left behind when it rewrote the source from an earlier form of the language; they mean nothing. And some of its comments are older than the code, and show that earlier form (`x := 1`, `type string` without a colon) or name things that are gone. Where a comment and the text differ, the text is right.

In pseudocode, `<-` assigns, `--` starts a comment, and indentation shows what belongs together.

## Words of the language

Part 1 names a few parts of Gloss before the pages that explain them. This is enough to follow it.

| Word | Meaning |
|---|---|
| operand | a piece of code that stands for a value and that an operator can be applied to: in `a + f(2)` the operands of `+` are `a` and `f(2)` |
| literal | a value written out: `42`, `"a"`, `true` |
| type argument | a type between `<` and `>` that completes another: the `int` of `List<int>` |
| constraint, type set | what a type argument must be able to do: in `fn f<T any>` it is `any`. A type set lists the types allowed, and `~int` in one is every type made from `int` |
| tuple | a few values together without names, `(1, "a")`; its parts are `t.0` and `t.1` |
| union | a type that holds a value of any of several types, `int \| string` |
| attribute | a word for the compiler before a declaration: `@nosplit` |
| generator | a function that gives a series of values, one at each `yield` |
| channel | a queue between two tasks. Programs use a type of the library; the operator `<-` is only for the packages that implement it |
| imaginary number | a multiple of the square root of -1, written with an `i` in some languages: `2i`. Gloss has none, and says so where one is written |
| element | a piece of a user interface, written like HTML: `<P>text</P>` |

## Notation

Offsets and lengths are in bytes and count from 0. `0x1f` is a hexadecimal number. A range written `a`-`z` includes both ends. In drawings and tables of tokens, `·` is a space, `⇥` a tab, `↵` a line break, and `∅` a token of no bytes; `\x80` is a byte that is no character by itself.

A **trace** is a table with one row for each step. Its columns for the state, such as depth or mode, show the state after the step.

## Required and optional

Each section says under its title which it is.

- **Required**: without it some correct programs do not compile, or do not run as they should. This includes things that look like luxuries, such as the garbage collector.
- **Optional**: it makes programs or the compiler faster, or helps people work. Leave it out and every correct program still gives the same results. Most optimizations, the profiler and the debugging information are optional.
- **For exactness**: needed only to treat *incorrect* or unusual input in the same way as the real compiler. A first version can differ here.

## A plan for a rebuild

The parts follow the path of a program, and they can be built in that order, because each stage can be tested before the next one exists. Gloss has places where one side can be exchanged: the list of tokens, the syntax tree, the file the front end hands to the back end, the object file, the executable, and the packages of the runtime. Put your stage between the real stages of a released toolchain, and compare what it gives with what the real one gives there.

These are the steps, each with something that runs or can be compared at its end.

1. The lexer and the parser. The tokens put end to end must give back the file, and so must the tree.
2. The checker. It must refuse the programs the real one refuses, and give the same types for the rest.
3. The front end's output, which is called the unit. Given to the real back end, it makes a program that prints its line.
4. The back end down to the intermediate form, with the rewrites that are required. Leave the optimizations out.
5. SSA with only the passes that a correct program needs, and one machine.
6. The assembler's encoder and the object file. The real linker can link it.
7. The linker, for one system.
8. The smallest runtime: start-up, memory that is never given back, printing, and exit. A program that calls `area` and prints with the runtime's own `print` now goes through nothing but your code.
9. The real runtime: scheduler, growing stacks, garbage collector. It needs exact tables from the back end, and is what proves them.
10. The prelude, the core of the library and the build command. The running program needs all three.
11. The compiler compiled with itself.

The optional chapters, most of them optimizations, can come at any time after the stage they belong to. Each is tested against the plain compiler: the same programs must print the same.

Without a released toolchain to compare with, the order is the same, but only the finished chain can be run. Then keep each stage as plain as it can be until step 8, for the part of the language that such a small program uses, and widen it afterwards.

## Which language to write it in

A compiler written in its own language needs an earlier compiler to build it the first time. Gloss's own history had one: Gloss began as a changed copy of the Go compiler, written in Go, and was moved into Gloss piece by piece. Today each new version is built with a downloaded release of an earlier one.

With a released toolchain at hand you can write in Gloss from the start. To do without one, write the first version in any language you know that runs on your machine. When it can compile the whole language, translate it to Gloss, compile that with the first version, and then compile it again with the result. When a third build gives the same bytes as the second, the first version can be thrown away. Bootstrapping is a planned page of its own.

For that first version, prefer the plain parts of the language you choose: records, arrays, maps, functions. What you write this way is quick to translate.

## How large it is

These are the lines of Gloss in the tree, tests left out, counted on {{m tree.date}} at commit `{{m tree.commit}}`.

| Part | Lines |
|---|---|
| the toolchain: compiler, assembler, linker, build command and tools (`compiler`) | {{m lines.compiler}} |
| the runtime and the packages below the standard library (`runtime/lib`) | {{m lines.runtime}} |
| the prelude (`prelude/lib`) | {{m lines.prelude}} |
| the operating system layer (`sys/lib`) | {{m lines.sys}} |
| the standard library (`std/lib`) | {{m lines.std}} |

The first number misleads. {{m lines.rewrite}} of its lines are the optimizer's rewrite rules, which a program once wrote out from a much shorter list, and more are tables of instructions. The runtime's number holds large tables too, and the code for several systems. The lexer, which the first section teaches whole, is a few hundred lines.

## What the site covers

Every package of the toolchain and the runtime is listed in a file with the page that teaches it, the planned chapters that will, or the reason that none does, and the site's check fails when a package is missing from the list. These are taught by the pages written so far.

{{coverage}}
