title: The table of operations
tab: The operation table
chapter: 4.5
place: 1
need: Required. A first version needs only the operations that its own rules and builder make, and can leave out the fields marked as speed.
search: What the Gloss compiler knows of each SSA operation, field by field, and which passes rely on it. It explains how registers are numbered and sets of them written, how a call gets registers of its own, and how a short table of operations gives the compiler's table again.

{{dump ssa area lower :: b6: :: Plain | FMULD | The first arm of `area`. Three passes later somebody has to know that `FMULD` reads two registers for floating-point numbers, and which instruction it is.}}

A [[value]] of SSA says little about itself: its [[operation]], its type, its arguments. All that is true of every `FMULD` is said once, in a table with an entry for each operation. The passes ask the table, and hardly any of them names an operation. The pass that removes dead values does not know what a call is. It asks whether the entry says `call`.

So a new instruction needs an entry, a rule that makes it and a line where instructions are written, and no pass has to change. The price is that an entry must be right in every field, for a pass believes it.

{{check rulesch-counts}}
| What | How many |
| --- | --: |
| operations | 6,457 |
| general operations | 445 |
| operations of arm64 | 354 |
| operations of amd64 | 680 |
| operations on vectors | 4,978 |

The last row is for [an experiment that is off](../ref/ops.md). Without it the table has 1,479 entries. They are all in the reference: [the general ones](../ref/ops-general.md), [arm64's](../ref/ops-arm64.md) and [amd64's](../ref/ops-amd64.md), each with the registers, the flags and a formula for what it computes. [How they are read](../ref/ops.md) is explained there. This page is about the record behind a row, and who reads which part of it.

## An entry

An operation is a number, and the table a list in the order of the numbers. The compiler has it written out, 13 lines for each entry:

{{code compiler/lib/backend/ssa/opGen.gl opcodeTable :: name:        "FMULD", :: asm:}}

In the source `asm` is a constant named after the instruction, `arm64.afmuld` for the assembler's `FMULD`. These are the fields, with the passes that go wrong without each. *Speed* means that a wrong `false`, or an empty field, only makes slower code.

{{check fields compiler/lib/backend/ssa/op.gl OpInfo}}
| Field | Type | Who relies on it, and for what |
| --- | --- | --- |
| `name` | `string` | dumps |
| `reg` | `RegInfo` | [[4.20]], for the registers of arguments and results |
| `auxType` | `AuxType` | everyone who reads `auxInt` or `aux`: it says [what they hold](../ref/ops.md#what-an-operation-keeps) |
| `argLen` | `i32` | [[the checker => 4.3]]: a value has exactly so many arguments, or any number for -1 |
| `asm` | `obj.As` | [[5.4]] and [[5.6]]: the instruction, for operations that are one |
| `generic` | `bool` | the pass `checkLower`: after [[lowering => 4.16]] only a few of these are left |
| `rematerializeable` | `bool` | the register allocator makes the value again in place of keeping it. Speed |
| `commutative` | `bool` | [the rules](language.md#matching), which try both orders; the search for equal values. Speed |
| `resultInArg0` | `bool` | the register allocator. Without it the instruction gets a register it does not write |
| `resultNotInArgs` | `bool` | the register allocator. Without it a result overwrites an argument that is still needed |
| `clobberFlags` | `bool` | [[4.18]]: flags are made again after such a value. An operation that gives flags as a result needs no such mark, for that says the same (only `MULQU` and `MULLU` have both) |
| `needIntTemp` | `bool` | the register allocator, which finds one more register |
| `call` | `bool` | whoever removes values, for a call stays although nothing uses its result; the register allocator, the order of values and the maps of live pointers, for at a call every register is lost |
| `tailCall` | `bool` | the same, for a call that never comes back |
| `nilCheck` | `bool` | whoever removes values, for it stays although nothing uses it; `disjoint` looks through it |
| `faultOnNilArg0` | `bool` | the removal of nil checks, which is speed; and [the position of a rule's result](driver.md#the-result) |
| `faultOnNilArg1` | `bool` | the same |
| `hasSideEffects` | `bool` | whoever removes values |
| `zeroWidth` | `bool` | the locations for a debugger |
| `unsafePoint` | `bool` | [[5.8]]: a task must not be stopped inside |
| `fixedReg` | `bool` | the register allocator: a value with one place for ever |
| `earlyOk` | `bool` | motion out of loops. Speed |
| `addrSinkArg0` | `bool` | [[4.21]]: whether a variable's address goes on in the result. Without it more variables count as live |
| `addrSinkArg1` | `bool` | the same |
| `symEffect` | `SymEffect` | the liveness of variables on the stack, and `canMergeLoad` |
| `scale` | `u8` | [[5.6]]: what an index of amd64 is multiplied by |

R.12 defines [each flag](../ref/ops.md#the-flags-of-an-operation) and counts the operations that have it.

**A second example.** `MOVDload` is a load of 8 bytes. It takes an address and [[memory => memory value]], so `argLen` is 2, and `auxType` is `auxSymOff`: a symbol and an offset that are added to the address. It has `faultOnNilArg0`, so a nil check directly before it can go. `addrSinkArg0` says that the address stays here: what is loaded is not that address. And `symEffect` is `symRead`, because if `aux` names a variable of the function, this reads it. It is not commutative and has no side effect: if nothing uses it, it goes.

`FMULD` has none of these and is `commutative` and `earlyOk`. It touches no memory and cannot fault, so motion out of loops may work it out before anyone knows that it is needed.

## Registers

{{check fields compiler/lib/backend/ssa/op.gl RegInfo}}
| Field of `reg` | Type | Meaning |
| --- | --- | --- |
| `inputs` | `List<InputInfo>` | pairs of the place of an argument and the set of registers it may be in |
| `clobbers` | `RegMask` | registers whose contents are lost, the results' apart |
| `clobbersArg0` | `bool` | the first argument is no longer in its register afterwards |
| `clobbersArg1` | `bool` | the same of the second |
| `outputs` | `List<OutputInfo>` | the same pairs for the results |

The registers of a machine have numbers from 0 on, made for this table and without gaps: R19 of arm64 has the number 18, because R18 is not used. A set of registers is a word with a bit for each number. The source has two words, for machines with more than 64, and the second is always 0.

An argument that is in no register, such as memory or [[flags]], has no pair. An argument that is always in one register, such as `SP`, needs no pair of a special kind: the set for an address has the bit of that register among the others.

**The order of the pairs** is that in which the allocator gives out registers: the pair with the fewest registers first, and of two with as many the one that comes first in the operation. If the argument with one possible register came last, another could already sit there. The results are sorted by the same rule. So for an operation of amd64 that also gives flags the first pair of `outputs` can be the empty set of the flags, with the number 1.

**How many there are.** The registers look different in every entry, but few sets make them all:

{{check rulesch-counts}}
| What | How many |
| --- | --: |
| different register entries, without vectors | 119 |
| different sets of registers, without vectors | 41 |

Of the 41 sets, ten for each machine have names on the reference pages, such as `gp` and `fp` for [arm64](../ref/ops-arm64.md#registers), and the others are these with a register more or less, or a few single ones. So nobody writes masks. `gp gp -> gp` is the whole of `reg` for most operations on two numbers, and a short program makes the words.

**Calls.** The entry of a call has only what is the same for all calls: the register for the address of the code, or for the closure, and that all registers are overwritten. Where its arguments and results are depends on the function that is called. That is worked out [[from its type => 4.1]], and kept with the reference in `aux`. The allocator then reads the pairs of the one call: first those of the arguments, then those of the entry, whose places come after them.

## What the table does not say

**The type of the result.** A rule that makes a new value of `Add64` has to say the type, for it can be `int` or `u64`. `Less64` gives a truth value every time, and there the rules leave it out. The rule compiler has these types from `rules/ops`, and writes them into its code. The compiler's own table has them no longer.

**What an operation computes.** The compiler knows it only as far as the rules show it, and the code that writes the instructions. For a rebuild the formulas of the reference are the definition. They are [run against the compiler](../ref/ops.md#how-the-formulas-are-held-to-the-compiler).

## Writing your own

Keep the table as text, one line for an operation, and let a program expand it. This is enough for everything above: the name, the number of arguments, the registers, the type of the result, the instruction, what `auxInt` and `aux` hold, and the flags, with `-` for nothing.

```text
FMULD     2  fp fp -> fp  -       FMULD  -       commutative earlyOk
MOVDload  2  addr -> gp   uInt64  MOVD   SymOff  faultOnNilArg0 addrSinkArg0 symEffect=read
```

The type of the result is for the rule compiler, and no field of the entry. The tables of the reference have the same columns, and the number of the operation besides. To expand a line:

1. Number the operations in the order of the lines: amd64's, arm64's, the general ones. The [order of the numbers](../ref/ops.md#the-order-of-the-numbers) decides what some rules do.
2. Turn each name of a set into a word, with the lists of registers of R.13 and R.14.
3. Give each argument and each result that has a set its place, and sort by the number of registers. The sort has to keep the order of equal ones.

The check of the site expands the reference pages like this and compares all 6,457 entries with the compiler's, field by field. A rebuilt table can be tested the same way against those pages.

A mistake in a flag is seen late. For the first operations of your own, write a small function for each, compile it with every optional pass off and then with all, and compare what it gives.
