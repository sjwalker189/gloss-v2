title: arm64 rules: arithmetic, shifts and fields of bits
tab: arm64 rules: arithmetic
chapter: R.17
place: 3
need: Reference, made from the text of the rules. All of them are optional.
search: The rewrite rules of the Gloss compiler that improve arithmetic for arm64: constants and shifts inside instructions, multiplications by constants, multiply and add, extensions, fields of bits, and floating point.

An instruction of arm64 can do more than one step: its second operand may be a small constant or a register that is shifted on the way, and it can multiply and add at once. These rules look for operations that fit into one instruction. Those with `uses == 1` do so only if nothing else needs the inner result. `clobberIfDead` always holds: a shift goes into the instruction even if something else needs it too. [arm64 rules](rules-arm64.md) explains the names. The rules further up are tried first.

## Sums and differences

Constants go into the instruction. A product that is added or taken away makes `MADD a x y`, which is `a + x*y`, or `MSUB`, which is `a - x*y`. A shifted operand goes in as such.

{{rules ARM64 | ADD SUB ADDconst SUBconst NEG}}

The carry of one long addition goes straight into the next.

{{rules ARM64 | ADCSflags SBCSflags ADDSflags}}

## Products by constants

One or two additions of a shifted operand are quicker than a multiplication. So a product by a power of two, by one more or less than that, or by 3, 5, 7 or 9 times one is written with shifts. `mulStrengthReduce` does it for `MUL`, and the rules for the others.

{{rules ARM64 | MUL MULW MNEG MNEGW}}

`MADD` with a constant for either factor, or for `a`:

{{rules ARM64 | MADD MADDW}}

And the same for `MSUB`:

{{rules ARM64 | MSUB MSUBW}}

## Division

Constants are worked out, and a remainder without a sign becomes a division and an `MSUB`, so that a program that wants both quotient and remainder divides once.

{{rules ARM64 | DIV DIVW UDIV UDIVW MOD MODW UMOD UMODW}}

## And, or, exclusive or, not

`BIC x y` is `x &^ y`, `ORN` is `x | ^y`, `EON` is `x ^ ^y`, and `MVN` is `^y`. A field of bits that is set in a word whose place was cleared is `BFI`, or `BFXIL` if the field comes from higher up in its source.

{{rules ARM64 | AND OR XOR BIC ORN EON MVN ANDconst ORconst XORconst}}

## Shifts and fields of bits

A shift there and back, or a shift with an extension or a mask, takes a field out of a word or puts it in its place. One instruction does it: `UBFX` takes out `width` bits from the bit `lsb`, `UBFIZ` puts the lowest `width` bits at `lsb` and clears the rest, and `SBFX` and `SBFIZ` do the same with the sign. `armBFAuxInt(lsb, width)` is the number of such an operation. The condition on each rule finds out which of them it is.

{{rules ARM64 | SLL SRL SRA SLLconst SRLconst SRAconst ROR RORW UBFX UBFIZ SBFX}}

## Extensions

An extension goes if the value has no higher bits that count, and joins a shift or a mask beside it.

{{rules ARM64 | MOVBreg MOVBUreg MOVHreg MOVHUreg MOVWreg MOVWUreg MOVDreg MOVDnop}}

## Operands that are shifted

If both operands are constants, or the same, the result is known. If the first is a constant it is better there than the shift, as an instruction cannot have both.

{{rules ARM64 | NEGshift* MVNshift* SUBshift* ANDshift* BICshift* ORNshift* EONshift*}}

Two shifted parts of the same word that are put together again can be an exchange of bytes, `REV16`. Two parts of two words are `EXTR`, which takes 64 bits out of a pair of registers and with the same register twice is a rotation.

{{rules ARM64 | ADDshift* ORshift* XORshift* REV REVW REV16}}

## Floating point

A product and a sum in one instruction round once and not twice, so the result can differ in its last bit. `useFMA` says whether the compiler may do that here. A function that was computed with 64 bits for a number of 32 is computed with 32.

{{rules ARM64 | FADD(S|D) FSUB(S|D) FMUL(S|D) FNMUL(S|D) FNEG(S|D) FCVTDS}}

An argument that came in a register or on the stack is taken into the kind of register that needs it.

{{rules ARM64 | FMOVDfpgp FMOVDgpfp}}
