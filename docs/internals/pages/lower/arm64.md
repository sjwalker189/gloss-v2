title: Lowering to arm64
tab: Lowering to arm64
chapter: 4.16
need: Required, but not all of it: about 330 of the 1,300 lines of rules make a compiler that works. The others make its code smaller and quicker.
search: How the Gloss compiler turns general operations into instructions of arm64 by rewrite rules. What has to be gone afterwards and what may stay, the two passes and why there are two, the kinds of improvements, the smallest set of rules that compiles the whole library correctly, and what amd64 does otherwise.

{{dump ssa at writebarrier in running/lower.gl :: b4: :: Ret | Lsh64x64, OffPtr, Load | `ps[i].y * 8 + ps[i].x` after the bounds check, with the operations that are the same for every machine. A `Point` has 16 bytes.}}

{{dump ssa at lower in running/lower.gl :: b4: :: Ret | ADDshiftLL, MOVDload | The same block one pass later. Each line but the last is one instruction of arm64, and there are fewer of them: a sum takes a shifted operand, and a load has a constant to add to its address.}}

Up to here a function was written in [[operations => operation]] that belong to no machine. `Add64` adds, wherever it runs. **Lowering** replaces each by one or more operations that stand for instructions, or by none. It decides which instruction a value becomes. It does not decide in which register or in which order: those are [[4.20]] and [[4.19]].

This is the function of the figure:

{{code docs/internals/running/lower.gl at}}

**In** comes a function with general operations, each value of a type that fits a register, and with the checks and [[write barriers => write barrier]] that the language asks for. **Out** goes the same function, [[lowered]]. Every value has an operation of the machine, apart from the few below. The blocks have kinds of the machine too: `If` is gone, and `UGT` or `TBNZ` stands in its place.

## All of it is rules

The pass `lower` applies [the rules for arm64](../ref/rules-arm64.md), and [the driver](../rulesch/driver.md) goes over the function until none fits. The conditions in the rules call small functions, which [another page](../rulesch/helpers.md) has. There is no other code. The passes are three:

1. `lower` applies `ARM64.rules`, and after it `simdARM64.rules`, which nothing in the library needs.
2. `late lower` applies `ARM64latelower.rules`.
3. `checkLower` looks at every value, and stops the compiler if a general operation is left that has no business there.

The pass `addressing modes` between 1 and 2 has nothing to do on arm64. Between 2 and 3 a few others tidy up. The first, `pair`, joins [[neighbouring loads and stores => 4.27]]. One finds [[equal values => 4.22]] again, since lowering has made new ones. The last removes [[dead code]].

A rule may give a general operation as its result. `(Div8 x y) => (DIVW (SignExt8to32 x) (SignExt8to32 y))` is half done, and the next round lowers the extensions. So one rule is enough for each operation, and widths that the machine does not have need no rules of their own for everything.

{{rulesch-trace middle lower in running/lower.gl | `w >> 4 & 0xff`. At first each operation becomes an instruction or two, and then they shrink to a single one, which takes 8 bits from bit 4 on.}}

## From operations to instructions

[The first reference page](../ref/rules-arm64-lower.md) has the rules for all general operations, group by group. Most only change the name. These are the groups where the machine and the language differ, and what a rule has to do about it:

| Group | What the rules do | One of them |
| --- | --- | --- |
| narrow numbers | the upper bits of a register are anything at all. Sums, products and logic do not look at them. Where they count, an extension comes first: in a division, a comparison, a shift to the right | `(Less8U x y) => (LessThanU (CMPW (ZeroExt8to32 x) (ZeroExt8to32 y)))` |
| shifts | the instruction takes the distance modulo 64, and the language gives 0 for 64 and more. So the result is chosen by a comparison, unless the distance is known to be small, which `[bounded]` says. A shift to the right with a sign chooses the distance 63 instead of the result 0 | `(Rsh64Ux64 <t> x y) && !shiftIsBounded(v) => (CSEL [opARM64LessThanU] (SRL <t> x y) (Const64 <t> [0]) (CMPconst [64] y))` |
| comparisons | one operation sets the flags, and a second makes a bool of them | `(Less64 x y) => (LessThan (CMP x y))` |
| branches | the branch on a bool looks behind it for the flags. If there are none, it asks the lowest bit | `(If cond yes no) => (TBNZ [0] cond yes no)` |
| loads | the type says the width, the kind of register, and whether the sign is copied into the upper bits | `(Load <t> ptr mem) && (is8BitInt(t) && t.isSigned()) => (MOVBload ptr mem)` |
| clearing n bytes | up to 16 with one or two stores, which may overlap. From 17 to 191 `LoweredZero`, which becomes a row of stores, and from 192 on a loop | `(Zero [7] ptr mem) => (MOVWstore [3] ptr (MOVDconst [0]) (MOVWstore ptr (MOVDconst [0]) mem))` |
| copying n bytes | up to 64 with loads and stores of up to 32 bytes, which may overlap too. From 65 to 191 `LoweredMove`, from 192 on a loop | `(Move [16] dst src mem) => (FMOVQstore dst (FMOVQload src mem) mem)` |

In a copy with two loads, both take the memory as it was *before* the first store. So [the scheduler](schedule.md#what-has-to-wait) puts both before it, and a copy of a variable onto itself is right.

An operation whose name begins with `Lowered` becomes several instructions, which the code generator writes ([[5.5]]). It is used where registers of its own or a loop are needed, and where nothing may come between the instructions, as in an atomic operation.

## What may stay

A few general operations are no work for the machine, or the [register allocator](../regalloc/walk.md) deals with them. `checkLower` lets these pass, and no others:

{{check lower-left}}
| Operation | Why it stays |
| --- | --- |
| `Phi` | a choice between ways in, which the register allocator makes disappear |
| `InitMem`, `VarDef`, `VarLive`, `KeepAlive` | they are about memory and about what is alive, and make no code |
| `Arg`, `ArgIntReg`, `ArgFloatReg` | where a parameter is when the function begins |
| `SP`, `SB`, `GetG` | a register that always holds the same thing: the stack pointer, the base of the global variables, the current [[task]]. `GetG` passes only on a machine that keeps a register for it, and arm64 does |
| `SPanchored` | `SP`, tied to a state of memory. [[4.19]] removes it |
| `Select0`, `Select1`, `SelectN` | one result of an operation that has several |
| `MakeResult` | the results of the function, together. Only as the first control value of its block |
| `Convert` | a pointer taken as a number or the other way, which the collector has to know |
| `InlMark` | the place of a call that was replaced by the function's body |
| `WBend` | the end of a stretch in which the collector must not start |

The check stands after dead code has been removed, because a rule can leave the old operation behind with nobody using it. If something else is found, the compiler stops with `not lowered:`, the value, and the types of its arguments. This is the most useful message of the whole back end while you write rules. It means that a rule is missing, or that a condition of the last rule for an operation is false for this type.

## Better instructions

An instruction of arm64 can do more than one operation. The rules that use this have an operation of the machine at their root, and find it after the first round. [R.17](../ref/rules-arm64.md) has them all; these are the ideas.

| Idea | Example | What has to hold |
| --- | --- | --- |
| a constant goes into the instruction | `(ADD x (MOVDconst <t> [c])) && !t.isPtr() => (ADDconst [c] x)` | the constant is no pointer. Whether it fits into an instruction is asked later |
| a shift goes into an operand | `x + y<<3` is one `ADDshiftLL` | the shift has no other user |
| a sum goes into an address | `(MOVDload [8] p)`, and with an index `MOVDloadidx8` | the sum of the constants fits 32 bits |
| a comparison goes into the branch | `EQ`, `ZW` for "is 0", `TBNZ` for one bit | |
| a comparison with 0 goes into the operation before | `x & y == 0` is `TST` | the result has no other user |
| two operations are one | `a + x*y` is `MADD`; a shift and a mask are `UBFX` | the first has no other user |
| the result is known | `(ADDconst [c] (MOVDconst [d]))` is a constant | |

**"No other user"** is `x.uses == 1` or `clobberIfDead(x)` in a rule. Without it the program would still be right, but the shift would be made twice, once in the sum and once for the other user. A rule that makes something worse in this way costs time in every function, and no test finds it.

**Flags.** A comparison gives a value of the type `flags`, which stands for the four condition bits of the processor. `LessThan` makes a bool of them, and the kind of a block `LT` a branch. If both a comparison and what reads it are changed together, two operations help that no processor has. `InvertFlags` says that the operands were exchanged: `5 < x` compares x with 5, and whoever reads the flags turns its question round. `FlagConstant` says that the result is known. Both must be gone at the end, for the code generator refuses them. So each operation and each kind of block that reads flags needs a rule for `FlagConstant` and one for `InvertFlags`. There are two exceptions. What reads flags of floating point has none for `FlagConstant`, as no rule makes one of such a comparison. The other is the kinds with `noov`.

Joining a sum with the comparison with 0 after it is the most delicate part. `x + y < 0` can ask the sign of the sum, `CMN x y`. But if the sum overflows, "less than" of the processor corrects the sign, and the language wants the wrapped number. So the result is `LTnoov`, "less without the overflow", which looks at the sign alone. (`LEnoov` and `GTnoov` look at the sign and at whether the result is 0.) For `==` and `!=` there is no difference. These kinds have no rule for `InvertFlags`, because none would be right: if x - y is the smallest number, y - x is the same number, and its sign does not turn. So only the flags of a sum may be read in this way, for which the order of x and y never matters. A comparison of a difference with 0 becomes the sum of x and -y.

## Late rules

The rules above put any constant into `ADDconst`, although the machine has room for 12 bits only, or 12 bits followed by 12 zeros, and for no sign. (A negative constant has become the constant of a `SUBconst`.) This is on purpose. Two such sums can still become one, and an address can take the constant. Only when nothing more is found does it matter whether the constant fits, and if not, it goes into a register again:

`(ADDconst [c] x) && !isARM64addcon(c) => (ADD x (MOVDconst [c]))`

In one set with the others this rule and the first one of the table would undo each other for ever. That is why there is a second pass. The [late rules](../ref/rules-arm64-late.md) do the same for the other instructions with constants, and have four more groups:

- An extension after a load or another extension that has done the same is dropped. An early rule could still have turned the load into something that does not extend.
- `(MOVDreg x) && x.uses == 1 => (MOVDnop x)`: what is left of a dropped extension is a move, and if nobody else needs x, it needs no instruction at all.
- `(MOVDconst [0]) => (ZERO)`: a register of the machine is always 0. Earlier, a 0 in this form would have been missed by all rules that look for a constant.
- `(SLLconst [1] x) => (ADD x x)`, because processors have more units for sums. Earlier, no rule for shifts would have found it.

What these have in common is the question to ask of a rule of your own: does it hide something that another rule looks for? Then it is late.

## The least set

How few rules are enough? The question has an answer, for one can leave rules out and try. The compiler was built with these alone:

{{check lower-least}}
| Part | Lines | Which |
| --- | --: | --- |
| general | 284 | all with a general operation or kind of block at the root, and no operation of the machine on the left side. For most operations there is one line. `Load`, `Store`, `Zero`, `Move` and the shifts have several, by type or size |
| the test of the barrier | 1 | `(CMPW x (MOVDconst [c])) => (CMPWconst [i32(c)] x)` |
| variables in addresses | 22 | `(ADDconst [c] (MOVDaddr ...))`, and loads and stores whose address is a `MOVDaddr` |
| products and sums | 20 | `FMADDD` and its relatives |
| late | 1 | the one for `ADDconst` above |

For the run the second line was limited to a constant 0, since a larger constant would need its late rule too. The library, the runtime and the compiler were compiled with this set. All 116 packages with tests, of the compiler and of the library, passed them. The user interfaces and one long test of the cryptography were left out. The machine code of the running program with its runtime was 28% larger than with all rules. This was tried once, on 31 December 2026, and is not repeated by the check of this site. What the check does repeat is a part of it: it lowers a quarter of its test functions with these rules, and looks for general operations that are left.

Each of the small parts is there for a reason that has nothing to do with speed:

- **The test of the barrier.** The compiler has to know [[between which instructions a task must not be stopped => 5.8]]. It finds the load of the barrier's flag by going back from the branch, from each value to its only argument. A comparison of two registers has two arguments, and the compiler stops with `write barrier control value has more than one argument`.
- **Variables in addresses.** `r.x = 1` for a variable r of the [[frame]] is a store to an address. As long as the address is a value of its own, the liveness of variables on the stack sees only that somebody takes the address of r, before anything was written to it. It has to assume a read, and stops with `bad live variable at entry`. With the address inside the store it sees a write.
- **Products and sums.** `a + x*y` in floating point is rounded once by `FMADDD`, and twice by two instructions. The last bit can differ. Without these rules only the tests of `math` failed, which compare each bit with numbers that were worked out on arm64. If you do not need the same bits, leave the rules out.

So write the general rules first, get a program running, and add the others by how often they apply.

## What amd64 does otherwise

[[4.17]] has the rules for the other machine. The method is the same, and `checkLower` allows the same operations. The differences come from the machine:

- **The result takes the place of an operand.** `ADDQ` computes `x = x + y`. The rules do not care: `(ADDQ x y)` is a value like any other. The operation's entry says `resultInArg0`, and [the register allocator](../regalloc/walk.md) makes a copy if x is needed afterwards.
- **An operand can be in memory.** `(ADDQ x (MOVQload p mem))` becomes `ADDQload`. The load may move only if [no store lies between](../rulesch/memory.md#a-load-inside-another-operation).
- **Addresses have a base, a scaled index and a constant.** There are so many forms that a pass of its own, `addressing modes`, puts them together after `lower`.
- **Flags are easily lost.** Nearly every arithmetic instruction sets them. On arm64 an instruction sets them only if it is asked to. This makes [the next chapter](flags.md) matter more there.
- **Shifts by 64 or more.** A mask made from a comparison with 64 takes the place of the conditional selection.
- **Floating-point comparisons** need two tests, since a NaN shows in a flag of its own.
- **Products and sums are not joined**, for the first processors of this kind do not have the instruction. The one rule that joins them holds only if the compiler is told that the processor is newer, with `GLOSS_AMD64=v3` or more. So `a + x*y` can differ in its last bit between the two machines.

## What it costs

The rounds are the cost. In {{m rulesch.lower.functions}} functions of the library the middle number of rounds in `lower` was {{m rulesch.lower.middle}}, and the largest {{m rulesch.lower.most}}. Each round tries for each value only the rules for its operation.

## Testing your own

1. `checkLower` over the whole library. It finds what is missing, at once and by name.
2. Compare a function with the compiler's after the pass:

```text
gloss build -a -o /dev/null -gcflags='-d=ssa/lower/dump=at,ssa/late_lower/dump=at' main.gl
```

The files are named after the function and the pass. Order the values of a block as you like, and match new values by their operation, arguments and constants. [Applying rules](../rulesch/driver.md#testing-your-own) says how the numbers and the order come about, if you want them too.

3. Run every general operation with random numbers and with the edges: 0, -1, the smallest number, a shift by 63, 64 and 65, a NaN. A wrong rule for a shift by 64 or for a comparison without a sign passes most programs.
4. For each improvement, one function that it fits and one that it just does not: another user, a constant one too large.
