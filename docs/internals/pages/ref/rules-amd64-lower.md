title: amd64 rules: from operations to instructions
tab: amd64 rules: lowering
chapter: R.18
place: 2
need: Reference, made from the text of the rules. These are the rules that a back end for amd64 cannot do without.
search: The rewrite rules of the Gloss compiler that turn each general operation into instructions of amd64: arithmetic, division, shifts, constants, conversions, comparisons, conditional moves, loads, stores, copies, calls, checks, atomic operations and branches.

Each rule here has a general operation as its root. Many are renames. Where the machine has no instruction for a width, the operands are extended first; where it has none for an operation, a few others do it. Some results are general operations again, and are rewritten in the next round. [amd64 rules](rules-amd64.md) explains the names.

## Sums, differences and products

Numbers of 8 and 16 bits use the instructions for 32, because the upper bits do not count.

{{rules AMD64 | Add(8|16|32|64) AddPtr Sub(8|16|32|64) SubPtr Mul(8|16|32|64) Hmul32 Hmul64 Hmul32u Hmul64u Mul64uhilo Neg(8|16|32|64) Avg64u}}

## Division and remainder

One instruction gives both, as a pair. It faults if the smallest number is divided by -1, so for a signed division the code tests for that, unless the number `[a]` of the operation says that it cannot be. 8 bits are divided as 16, which cannot go wrong.

{{rules AMD64 | Div(8|16|32|64) Div(8|16|32|64)u Mod(8|16|32|64) Mod(8|16|32|64)u Div128u}}

## And, or, not

Numbers of 8 and 16 bits use the instructions for 32 here as well. A bool is 0 or 1 in a register, so its opposite is an exclusive or with 1.

{{rules AMD64 | And(8|16|32|64) Or(8|16|32|64) Xor(8|16|32|64) Com(8|16|32|64) AndB OrB Not}}

## Floating point

The sign is flipped by an exclusive or with -0. `ROUNDSD` takes the way of rounding as a number. The machine's minimum gives its second operand if one is a NaN or both are zeros, so it is taken twice, and the bits of the two results are joined. The maximum is made of the minimum.

{{rules AMD64 | Add(32|64)F Sub(32|64)F Mul(32|64)F Div(32|64)F Neg(32|64)F Min(32|64)F Max(32|64)F Sqrt Sqrt32 RoundToEven Floor Ceil Trunc FMA Round(32|64)F}}

## Counting and reversing bits

The older instructions for zeros at either end leave the result open if the number is 0. So a bit is set just beyond the number, or, for 64 bits, a conditional move puts the right result there. From level 3 on the machine has others that are defined for 0.

{{rules AMD64 | Ctz* BitLen* PopCount* Bswap*}}

## Shifts and rotations

The instructions use only the lowest 5 or 6 bits of the distance. If it is not known to be in range, a mask is made of a comparison: `SBBQcarrymask` has every bit set if the distance is less than the width, and none otherwise. An `and` with it gives 0 for a distance too large. For a right shift with a sign the distance itself is given all its bits instead, and the sign is left everywhere.

{{rules AMD64 | Lsh* Rsh* RotateLeft*}}

## Constants, widths and conversions

An extension always goes to 64 bits.

{{rules AMD64 | Const* Slicemask Trunc(16|32|64)to8 Trunc(32|64)to16 Trunc64to32 ZeroExt* SignExt* CvtBoolToUint8}}

The instruction for a conversion to a whole number gives the smallest number for all that does not fit. The code that the language asks for in such a case is there already when these rules are reached, from the [[construction of SSA => 4.9]]. `base.convertHash` is a switch for finding errors in the compiler. In a usual build it matches nothing, so the rules with `!` in front of it are the ones applied.

{{rules AMD64 | Cvt(32|64)to(32|64)F Cvt(32|64)Fto(32|64) Cvt32Fto64F Cvt64Fto32F}}

## Comparisons

One operation sets the flags, and one makes a bool of them. `Less` of floating point exchanges its operands and asks for "greater", because only that is false for a NaN.

{{rules AMD64 | Eq(8|16|32|64|B) EqPtr Eq(32|64)F Neq(8|16|32|64|B) NeqPtr Neq(32|64)F Less* Leq* IsNonNil IsInBounds IsSliceInBounds}}

## Conditional moves

A selection reads the flags that its condition was made of. Any other condition is compared with 0. The operands are exchanged: `CMOVQLT y x f` is `x` if the condition holds.

{{rules AMD64 | CondSelect}}

The next two are made only with the compiler's flag `-spectre`. They keep a processor that guesses a branch from using an index that is out of range.

{{rules AMD64 | SpectreIndex SpectreSliceIndex}}

## Addresses

The address of a variable is a `LEAQ` with its symbol. An offset of more than 32 bits needs a register. The address of a variable on the stack that holds pointers is tied to the state of memory (`SPanchored`), so that it is not computed before the variable begins to live.

{{rules AMD64 | OffPtr Addr LocalAddr}}

## Loads and stores

The type decides on the instruction: the size, and the kind of register.

{{rules AMD64 | Load Store}}

## Clearing memory

Up to 15 bytes are cleared by one or two stores of a constant, which may overlap. Up to 1408 bytes take a sequence or a loop that is written with the code, and beyond that the machine's own instruction for clearing does it, 8 bytes at a time.

{{rules AMD64 | Zero}}

## Copying memory

As for clearing: up to 16 bytes by one or two loads and stores, which may overlap, then a sequence, from 192 bytes on a loop, and beyond 1408 bytes the machine's own instruction for copying, 8 bytes at a time. If the length is no multiple of 8, the first 8 bytes are copied by themselves, and the rest may overlap them.

{{rules AMD64 | Move}}

## Calls and what the runtime asks for

Each kind of call is one operation of the machine. The others ask for what only the code itself can know, such as the address it returns to, and are `Lowered` operations. `GetG` has a rule only for functions that take their arguments on the stack: in all others a register always holds `g`.

{{rules AMD64 | StaticCall ClosureCall InterCall TailCall TailCallInter GetG GetClosurePtr GetCallerPC GetCallerSP HasCPUFeature WB PrefetchCache PrefetchCacheStreamed}}

A call of `memmove` with a small constant length is also found here, once the constants are the machine's.

{{rules AMD64 | SelectN}}

## Checks

A failed bounds check hands over the index and the length. Each can be a register (`R`) or a constant (`C`), which gives four forms of the same call.

{{rules AMD64 | NilCheck PanicBounds LoweredPanicBounds*}}

## Atomic operations

A load needs nothing special on this machine. A store is an exchange, whose result is dropped, as only that keeps a later load from being done before it. An addition gives the old value and is made to give the new one by adding once more, which often falls away.

{{rules AMD64 | Atomic*}}

## Operations with two results

`Select0` and `Select1` take one result of a pair. A carry goes in and out as 0 or 1: `NEGLflags` sets the carry flag unless its operand is 0.

{{rules AMD64 | Select0 Select1}}

## Branches

Of the conditions of floating point only "greater" and "not less" are used, for the reason given above, and they read the same flags as numbers without a sign.

{{rules AMD64 | If JumpTable}}
