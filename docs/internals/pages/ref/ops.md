title: Operations: how the tables are read
tab: SSA operations
chapter: R.12
place: 1
need: Required to read the tables of operations. The tables are made from the source each time the site is; what an operation computes is written by hand, and most of it is run against the compiler.
search: How to read the tables of the SSA operations of the Gloss compiler: the columns, the formulas that say what an operation computes, the flags of an operation, and what it keeps beside its arguments. It says how the formulas are held to the compiler.

{{dump ssa area lower :: b6: :: Plain | FMULD | The first arm of `area` for arm64. `FMULD` is an operation, `v17` a value of it with the arguments `v16` and `v5`.}}

Each [[value]] of a function in [[SSA]] form has an [[operation]], which says how the value is made of its arguments. The **general operations** are the same for every machine: `Mul64F` multiplies two numbers of 64 bits. When the function is [[lowered]], they are replaced by operations of the machine, which stand for one instruction or a few: on arm64 `FMULD`, on amd64 `MULSD`.

The compiler has one table of them all. These pages give the table in full, for each operation all that the compiler knows of it, and what it computes, which the compiler does not say.

| Page | Operations |
| --- | --- |
| [General operations](ops-general.md) | those that every machine has, and the kinds of blocks |
| [General operations on vectors](ops-general-vectors.md) | unused |
| [Operations of arm64](ops-arm64.md) | with its registers and its kinds of blocks |
| [Operations of arm64 on vectors](ops-arm64-vectors.md) | unused |
| [Operations of amd64](ops-amd64.md) | with its registers and its kinds of blocks |
| Operations of amd64 on vectors of [128](ops-amd64-vectors-128.md), [256](ops-amd64-vectors-256.md) and [512](ops-amd64-vectors-512.md) bits | unused |

The operations on vectors serve an experiment that is off. The library whose calls would become such operations is not in the tree, so nothing makes them, and a compiler without them compiles the same programs. They have pages of their own so that the others stay short.

## The columns

| Column | Meaning |
| --- | --- |
| Operation | its name, as it stands in a dump. In the compiler's source it is `opMul64F`, or `opARM64FMULD` for one of a machine |
| What it computes | a formula, then what else there is to say. An operation without a formula is described in words |
| Checked | `run` if the formula is [held to the compiler](#how-the-formulas-are-held-to-the-compiler) by running it, `rule` if it is held to a rewrite rule |
| Args | how many arguments it takes, the memory among them |
| Type | the type of the result, if the operation decides it. Without one, a rule or the builder of SSA has to say it. `mem` is memory, `flags` the processor's flags, `void` nothing, and two in parentheses are a pair |
| Registers | on the pages of a machine: where the arguments and the results may be |
| Instruction | on the pages of a machine: the instruction in the assembler's name for it. An operation without one is made of several, or of none |
| Aux | what the operation keeps [beside its arguments](#what-an-operation-keeps) |
| Flags | what else is true of it: [the flags](#the-flags-of-an-operation) |
| No. | its number. [Its order](#the-order-of-the-numbers) is explained below |

The column *Type* is from `rules/ops`, which has it from Go's compiler. The rule compiler needs it to make a value for which a rule gives no type. The compiler itself has it no longer: its rules are written out, with the types in them.

## How to read a formula

A formula is in Gloss's operators, with Gloss's precedence, but its numbers have no limit of size: `a + b` is the whole sum. Of the result an operation keeps the lowest bits: a machine's operation 64, or all 128 of a vector, and a general one as many as its type has.

So `a + b` is right for `Add8` and for `Add64`, whether the numbers have a sign or not. A division needs to know, and says `i8(a) / i8(b)` or `u8(a) / u8(b)`. `/` rounds toward zero, `%` has the sign of the left number, and `x >> k` is `x` divided by 2 to the power of `k` and rounded down, which shifts copies of the sign in. A shift by a large count needs no rule of its own: `a << u16(b)` leaves nothing in the lowest 8 bits if `b` is 8 or more.

**The upper bits of a register.** A value of 8, 16 or 32 bits is in the lowest bits of its register, and what is above it may be anything. An operation that depends on those bits must clear them first. Formulas are exact about this: `u32(a + b)` of `ADDL` says that amd64 clears the upper half, while the `a + b` of arm64's `ADD` leaves there whatever the sum has. `low8(x)` says that nothing is promised above the lowest 8 bits.

The promise is the operation's, and lasts as long as the operation does. `SUBLconst` clears the upper half, but the rule `(SUBLconst [0] x) => x` puts a value in its place that may have anything there, and it is right: a value of 32 bits has no upper half. So a rule that leaves an extension out, because the operation below it has cleared the bits already, must come when no other rule is applied any more. That is why these rules have a pass of their own, [[late lower => passes:late lower]].

A truth value is 1 or 0. General operations and those of amd64 promise it in the lowest byte only, for that is all that `SETEQ` writes. Those of arm64 fill the register. Where a formula calculates with one it is the number, as in `a + b + c.C`.

**Memory** is an argument, the last one, and if the type is `mem` or a pair with `mem`, a result too. Formulas do not name it: `store32(a, b)` changes the memory that came in, and the result is the memory after it.

{{table ops-notation}}

### The flags of a comparison

A comparison leaves four or five bits, and a condition reads them. They are fields in the formulas: `a.Z`. For the sum `x + y + k` of numbers of `w` bits, where `k` is 0 or 1:

{{code docs/internals/gen/opsform.gl opsformFlags}}

This is the code that the check of the formulas uses. On arm64 a subtraction is this sum with `^y` for `y` and 1 for `k`, so C is 1 if nothing was borrowed. On amd64 C is turned round: it is 1 if something was. There N has the name S, and V the name O. The flag P is promised by `eflagsFloat` alone: after whole numbers it tells of the lowest byte, which nothing asks for.

{{check ops-float}}
| Comparing `x` with `y` as floating-point numbers | arm64: N Z C V | amd64: Z P C |
| --- | --- | --- |
| `x < y` | 1 0 0 0 | 0 0 1 |
| `x == y` | 0 1 1 0 | 1 0 0 |
| `x > y` | 0 0 1 0 | 0 0 0 |
| one of them is a NaN | 0 0 1 1 | 1 1 1 |

This is why amd64 has conditions of its own for floating-point numbers: after a comparison with a NaN, Z and C are 1, and "equal" and "less" would hold. `SETEQF` asks for P as well, and "less" is asked for as "greater" with the two exchanged.

## What an operation keeps

A value has two fields beside its arguments: `auxInt`, a number of 64 bits, and `aux`, a reference. The [[auxiliary value]] is a part of the operation: `ADDconst [7]` adds 7. This table says what the two hold for each kind, and how a dump shows them.

{{table ops-aux}}

A number that is narrower than 64 bits is kept with its sign extended, even if its type has no sign: the `u8` 200 is kept as -56. Two values are the same only if `auxInt` is, so a constant must have one form.

## The flags of an operation

The columns on the right count the operations with the flag on the pages that are not about vectors.

{{table ops-flags}}

The entry of an operation has one more thing that a rebuild may forget: the arguments are listed in the order in which the register allocator picks their registers, and not in their own. The one that may be in the fewest registers comes first, and of two with as many the one that comes first in the operation. Results are listed by the same rule, so one that is in no register, such as flags, comes before the others. The tables here have both in their own order, and the check sorts them by this rule and compares.

## The order of the numbers

An operation's number is its place in the table: amd64's come first, then arm64's, then the general ones. Two places in the compiler compare them. The pass that finds [[values that are computed twice => 4.22]] sorts values by operation before anything else. And the rules that put the two numbers of a comparison into a fixed order ask `canonLessThan`:

{{code compiler/lib/backend/ssa/rewrite.gl canonLessThan}}

With other numbers a compiler would still make correct code. For the same bytes it needs the same order.

## How the formulas are held to the compiler

`gen/opscases.gl` has about a thousand small functions, such as `a << b` for each pair of types. The check of this site runs them on many numbers, and notes what goes in and what comes out. It also compiles them for arm64 and amd64, and has the compiler write each function down after several passes. Then it works the written form out, value by value, with nothing but the formulas and the kinds of blocks of these pages, and compares the result, and the bytes in memory, with what the program did. Wherever a formula promises nothing about a bit, the check puts a 0 or a 1 there by a fixed pattern, so a formula that relies on it is found.

An operation is marked `run` if it was in one of those functions, and if a wrong result of it would have been seen: the check makes the result wrong on purpose and wants another outcome.

This does not prove a formula for every number, and on an arm64 machine it runs no instruction of amd64. Some things cannot be seen in it: what amd64 makes of a number that does not fit into an integer, because the compiler replaces the result, and what is in the upper half of a register if nothing reads it. It shows that the formulas agree with each other, with the rules and with the program's results.

An operation that no program can make the compiler use is not met that way, but a [[rewrite rule => 4.6]] may have it. The rule `(Hmul32 x y) => (SRAconst (MULL x y) [32])` says that both sides give the same. The check works the two sides out with many numbers, and marks `Hmul32` with `rule` if they agree, if the other operations of the rule are marked already, and if a wrong result of `Hmul32` would have been seen. This is weaker: it shows that the formula is what the rules take the operation to be, and for a result of 32 bits it says nothing of the upper half of the register. The table by which the pass "addressing modes" joins an address with a load is read as such rules too.

Where the column says `-`, no program checks the formula or the words. They are from the comments of Go's tables, corrected where the code that makes the instructions says something else. Nearly all these operations stand for a part of a value, for a call, or for a note between two passes, or are never made: they are for vectors, for a machine that Gloss does not have, or for a pass that is off.

To test your own table of operations, do the same: a small evaluator of SSA is a few hundred lines, and it finds a wrong rule too.
