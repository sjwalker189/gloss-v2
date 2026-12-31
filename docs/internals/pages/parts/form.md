title: Functions as text, with all that a pass asks for
tab: The text form
chapter: 4.13
place: 3
need: Required for testing. Without it a pass can be compared only by reading dumps.
search: The text form in which the Gloss guide gives a function in SSA to a pass and takes it back, with types, symbols, variables, the places of arguments, positions and free numbers. When two functions are equal whatever their numbers are, and how to test passes with it.

Read this page before the other three if you mean to write these passes. A pass takes a function and leaves a function. So it can be tested alone: give it what the compiler's pass got, and compare what comes out. [The dump](../ssa/dump.md) is not enough for this. It does not say which type is a struct with which fields, where a call expects its arguments, or which of two calls with one name is meant. So the passes of this chapter and of [write barriers](barriers.md) are compared in a form that says it. `docs/internals/running/parts/hook.gl` writes it. It is compiled into the compiler's package `ssa` by the check of this site, never by a build.

```text | `givesArray` before `expand calls`. The first 20 types are always the same, and are left out here if nothing uses them.
=== before expand calls
func "givesArray" arm64 frame 8
ids v15 [v7 v5 v4 v3 v2] b2 []
type t9 INT size 8 align 8 "int"
type t17 MEM "mem"
type t20 PTR size 8 align 8 pointers elem t21 "*[3]int"
type t21 ARRAY size 24 align 8 elem t9 len 3 "[3]int"
type t22 RESULTS fields [t9 t17] "(int, mem)"
sym y0 "main.passArray"
var n0 param t20 at 0 "a"
var n1 result t9 at 0 "~r0"
call c0 y0 abi 1 args [t21@8 t9:i0] results [t9:i0]
slot s0 n0+0 t20
own abi 1 args [n0:t20:i0] results [n1:t9:i0]
names [s0]
values s0 [v6]
kept [v10]
block b1 Ret (+2:97:40) entry on [v14] from [] to []
  v1 = InitMem t17 (?)
  v6 = Arg t20 {n0} (-2:97:4)
  v10 = Const64 t9 [1] (?)
  v8 = NilCheck t20 v6 v1 (+2:97:50)
  v9 = Dereference t21 v8 v1 (2:97:40)
  v11 = StaticLECall t22 {c0} [32] v9 v10 v1 (2:97:40)
  v12 = SelectN t17 [1] v11 (2:97:40)
  v13 = SelectN t9 v11 (2:97:40)
  v14 = MakeResult t22 v13 v12 (2:97:40)
end
```

After each function `before` a pass stands the same one `after` it. A text in quotes is escaped with `\`, as a Gloss string is.

## The lines

{{check parts-words}}
| Line | What it says |
| --- | --- |
| `func` | the name, the machine, the bytes between the stack pointer and the first argument at a call. `runtime` stands behind if the package is the runtime |
| `ids` | the next new number of a value, and the [free numbers](../ssa/values.md#numbers-and-constants), the one that is taken first in front; then the same for blocks |
| `type` | a type: its number, kind, `size`, `align`, words, and its name in the whole program |
| `sym` | a symbol. What is behind the name is [below](#symbols) |
| `var` | a variable: `param`, `result`, `auto` or `other`, its type, for the first two the offset `at` from the start of the arguments, `addrtaken` if somebody has its address |
| `call` | what a call knows: the symbol of the function or `-`, and the place of each argument and result. `t12:i0,i1` is a type in two registers, `t21@8` one on the stack at 8 bytes above the stack pointer |
| `slot` | a variable, an offset and a type, for the names. `of` and `at` say of which other slot it is a part, and at which offset |
| `own` | the places of the function itself, each with its variable. Here too the offsets count from the stack pointer at the call, so they are larger than `at` of the variable by the number in `func` |
| `names`, `values` | the variables in their order, and the values that each one was |
| `kept` | the values that are in [the table of constants](../ssa/values.md#numbers-and-constants), by number. One that becomes something else leaves it |
| `block` | a block: its kind and position, `entry`, `likely` or `unlikely`, the values that it decides `on`, the blocks that lead `from` somewhere to it, and the ways `to` others. `b3:1` is the way into `b3` that is number 1 in its list |

A line with two blanks before it is a value of the block above: number, operation, type, `{…}` if there is one, `[number]` unless it is 0, the arguments, the position. The operation `Invalid` is written `OpInvalid`. In `{…}` stands `t`, `y`, `n` or `c` with a number for a type, a symbol, a variable or a call, `n0+8` for a part of a parameter, a text in quotes, or one or two bare numbers for a failed check of bounds. A floating-point constant has its bits as a number of 64 bits with a sign.

A **position** is `(?)`, or the file, the line and the column, with `+` or `-` in front if it has a [mark](../rulesch/driver.md#the-marks-for-a-debugger), and `:1` or `:2` at the end if it belongs to the [[start or end of the function => 5.8]].

These words can stand in a type:

{{check parts-words}}
| Word | Meaning |
| --- | --- |
| `pointers` | it has a pointer that the collector follows |
| `outside` | it is memory that is not in the heap, or a pointer to such |
| `value` | it is an enum or a tuple |
| `empty` | it is an interface without methods |
| `elem`, `len`, `fields` | what it is made of. A field is `t9:8:n`: type, offset, name |
| `brief` | only its size and alignment are said here, for nothing asks for more |

The kinds have the names of the builder. `RAWPTR` is an `unsafe.Pointer`, `RESULTS` what a call gives, with the memory last, and `TUPLE` the pair that an instruction gives. The steps also ask for `t.direct`: whether the type has pointers and is 8 bytes long.

Two types are the same if kind and name are. This holds for types that a pass makes, too: `ptr(t)` has the name `*` and that of t.

### Symbols

Only the [conditions of rules](../rulesch/helpers.md) ask what is in a symbol. `rodata` says that it is read-only, `data` has its bytes in hexadecimal, and `long` stands for more than 4,096 of them. `points [8:y3+0]` says that the word at byte 8 is the address of `y3`; `:other` stands behind if it is an address of another form. The same offset may be there twice. `itab` marks a table of methods, and `word` means that a value of this type stands in an interface itself, and can be compared.

`describes` begins what [the description of a type](../ref/descriptors.md) says, for its bytes may not be written yet: `size` at offset 0, `ptrbytes` at 8, `hash` at 16 with 4 bytes, `kind` at 23 with one, and `elem` at 48 for a pointer. An address at 32, of the map of its pointers, is not in the form. A rule that asks for it can only be left out.

## When two functions are equal

The numbers of values say when something was made. You may make things in another order and be right. So this is compared:

1. **Blocks.** There must be as many, in the same order. For each one that can be reached: kind, `likely`, number, and the same blocks at the same places in both lists of ways.
2. **Values that something needs.** What a block decides on is needed; calls, nil checks and marks of inlining are needed because of what they do; and so are the arguments of what is needed, which includes every store whose memory is used later. A name needs nothing. A value for a way that nobody can take is not. Everything else, such as `v7 = SB` above, is left out on both sides.
3. In each block the needed values must be the same: operation, type, number, symbol, and as arguments the values that they are paired with. Types, symbols, variables and calls are compared by what their lines say.
4. **Names**, by the needed values that each one was. A name may still have the number of a value that is gone, and another value may have got that number since. The compiler does not take such numbers out before it uses them again, so [a name can stand at a value that it never was](../ssa/dump.md#the-names-in-parentheses). Leave out every number that is in no block before the pass.

If you follow the steps to the letter, the order in the blocks is the compiler's as well, and so are the numbers and the positions. That is worth having, for the first difference is then a line in the text, and `diff` finds it. It needs the free numbers: the number that was given back last is given out first. The check of this site compares every line in this way. At first it compared names without their order, and values without columns, and two wrong orders of names went through it.

## How to test

The recorder is built by the check itself:

```text
cd docs/internals
gloss run ./gen -page parts/aggregates
```

It compiles the package `ssa` with two more files, writes the functions of five programs and of `std.json` for both machines, before and after ten passes, and compares what the steps of the pages make. With `PARTS_ASK=file` the same compiler reads functions **from** a file, runs the pass that each one's first line names, and writes the result. So you can ask it about functions that no source gives you: a parameter at an odd offset, a phi with itself as an argument. A file may be written by hand, and `docs/internals/running/parts-cases.txt` has some of these.

1. Write the reader and the writer first. Read each function and write it again: the same bytes must come out.
2. Test [the comparison](#when-two-functions-are-equal) with changed functions: another number, two arguments exchanged, a value moved to another block, one way in taken for another. Each must be said. Then renumber all values, and nothing may be said.
3. Take the passes in the order `decompose user`, `decompose builtin`, `writebarrier`, `expand calls`, first with functions of one block.
4. Then make functions at random, small ones and about one thing only: types with one more field than fits, stores in random order. A case for each rule finds more than long random programs do: [chapter 4.14 says why](rules.md#testing-your-own).
5. Put a mistake into your pass on purpose, and see that the test finds it. A test that has never failed has not been tested. When the check of this site was given 17 of them, four went unseen at first: the names were not compared at all, two kinds of functions were missing, and one mistake was given to the wrong pass. Let functions of your own show each mistake. One that only a function of a library shows is lost when the library changes.
