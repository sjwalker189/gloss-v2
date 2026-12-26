title: arm64 rules: from operations to instructions
tab: arm64 rules: lowering
chapter: R.17
place: 2
need: Reference, made from the text of the rules. These are the rules that a back end for arm64 cannot do without.
search: The rewrite rules of the Gloss compiler that turn each general operation into instructions of arm64: arithmetic, division, rotations, shifts, constants, conversions, comparisons, addresses, loads, stores, copies, calls, checks, atomic operations and branches.

Each rule here has a general operation as its root. Many are renames. Where the machine has no instruction for a width, the operands are extended first; where it has none for an operation, a few others do it. Some results are general operations again, and are rewritten in the next round. [arm64 rules](rules-arm64.md) explains the names.

## Sums, differences and products

Whole numbers of all widths share an instruction, because the upper bits do not count. `Hmul` is the upper half of a product.

{{rules ARM64 | Add(8|16|32|64) AddPtr Sub(8|16|32|64) SubPtr Mul(8|16|32|64) Hmul32 Hmul64 Hmul32u Hmul64u Neg(8|16|32|64) Avg64u}}

## Division and remainder

The machine divides 32 and 64 bits. The number of a signed division is `[true]` only on amd64, where it says that the divisor is not -1 or the other number not the smallest. This machine needs no such mark: it gives the smallest number for the smallest number divided by -1, as the language does. The instruction gives 0 for a division by 0; the test and the panic are made before.

{{rules ARM64 | Div(8|16|32|64) Div(8|16|32|64)u Mod(8|16|32|64) Mod(8|16|32|64)u}}

## And, or, not

These work on all 64 bits whatever the width, as each bit depends only on those at its place.

{{rules ARM64 | And(8|16|32|64) Or(8|16|32|64) Xor(8|16|32|64) Com(8|16|32|64)}}

A bool is 0 or 1 in a register.

{{rules ARM64 | AndB OrB EqB NeqB Not}}

## Floating point

The machine has an instruction for each. That for the minimum and the maximum gives a NaN if one side is one, and takes -0 for less than 0. On amd64 several instructions are needed for that.

{{rules ARM64 | Add(32|64)F Sub(32|64)F Mul(32|64)F Div(32|64)F Neg(32|64)F Min(32|64)F Max(32|64)F Abs Sqrt Sqrt32 Ceil Floor Round RoundToEven Trunc FMA Round(32|64)F}}

## Counting and reversing bits

The machine counts zeros from the top. The zeros at the bottom are those at the top after the bits are reversed. For 8 and 16 bits a bit is set just above, so that the count ends there. Set bits can be counted only in a vector register.

{{rules ARM64 | Ctz* BitLen* PopCount* Bswap* BitRev*}}

## Rotations

The instruction rotates to the right, so the distance is negated. For 16 bits the number is written twice into 32 bits first. For 8 bits two shifts do it.

{{rules ARM64 | RotateLeft*}}

## Shifts

The instruction uses only the lowest 6 bits of the distance, and a distance of 64 would shift by 0. If the distance is not known to be less than 64, a comparison and a conditional selection come in. They choose 0 for a left shift and a right one without a sign. For a right shift with a sign they choose the distance 63 instead, which leaves the sign everywhere. A number of fewer bits is shifted as one of 64: to the right it is extended first, and to the left its upper bits do not count.

{{rules ARM64 | Lsh* Rsh*}}

## Constants, widths and conversions

Every constant is one of 64 bits, `MOVDconst`, with its sign. A truncation is a copy, and an extension is the instruction for the narrower width, always up to 64 bits. `Slicemask` copies the sign of `-x` to all bits.

{{rules ARM64 | Const* Slicemask Trunc(16|32|64)to8 Trunc(32|64)to16 Trunc64to32 ZeroExt* SignExt*}}

The instructions for floating point to whole numbers of 32 and 64 bits give the nearest number that fits, and 0 for a NaN, as the language asks.

{{rules ARM64 | Cvt*}}

## Comparisons

A comparison is two operations: one that sets the flags, and one that makes a bool of them. `LessThan` reads them for numbers with a sign, `LessThanU` for those without, `LessThanF` for floating point, where a NaN makes it false.

{{rules ARM64 | Eq(8|16|32|64) EqPtr Eq(32|64)F Neq(8|16|32|64) NeqPtr Neq(32|64)F Less(8|16|32|64)(|U) Less(32|64)F Leq(8|16|32|64)(|U) Leq(32|64)F IsNonNil IsInBounds IsSliceInBounds}}

`flagArg` finds the comparison behind a bool, and the selection then reads the flags directly.

{{rules ARM64 | CondSelect}}

## Addresses

`SB` is the base of all global variables, `SP` the stack pointer. An address on the stack that holds pointers is tied to the state of memory (`SPanchored`), so that it is not computed before the variable begins to live.

{{rules ARM64 | OffPtr Addr LocalAddr}}

## Loads and stores

The type decides on the register and on the extension.

{{rules ARM64 | Load Store}}

## Clearing memory

Up to 16 bytes are cleared by one or two stores, which may overlap: 7 bytes are two stores of 4. More takes a sequence that is written with the code, and from 192 bytes on a loop.

{{rules ARM64 | Zero}}

## Copying memory

As for clearing, with loads and stores of up to 32 bytes at once.

{{rules ARM64 | Move}}

## Calls and what the runtime asks for

Each kind of call is one operation of the machine. The others ask for what only the code itself can know, such as the address it returns to, and are `Lowered` operations. `PubBarrier` is `DMB` with the number of the barrier for stores.

{{rules ARM64 | StaticCall ClosureCall InterCall TailCall TailCallInter GetClosurePtr GetCallerSP GetCallerPC MemEq WB PubBarrier PrefetchCache PrefetchCacheStreamed}}

A call of `memmove` with a small constant length is also found here, once the constants are the machine's.

{{rules ARM64 | SelectN}}

## Checks

A failed bounds check hands over the index and the length. Each can be a register (`R`) or a constant (`C`), which gives four forms of the same call.

{{rules ARM64 | NilCheck PanicBounds LoweredPanicBounds*}}

## Atomic operations

The `Variant` of an operation is the one instruction that newer processors have for it, and is chosen by a test when the program runs.

{{rules ARM64 | Atomic*}}

## Operations with two results

`Select0` and `Select1` take one result of a pair. A carry goes in and out as 0 or 1: adding -1 to it sets the carry flag exactly if it was 1.

{{rules ARM64 | Select0 Select1}}

## Branches

A branch on a bool becomes one on the flags, if a comparison made it, and otherwise on the lowest bit of the register.

{{rules ARM64 | If JumpTable}}
