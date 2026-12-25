title: arm64 rules: flags and branches
tab: arm64 rules: flags
chapter: R.17
place: 4
need: Reference, made from the text of the rules. All of them are optional.
search: The rewrite rules of the Gloss compiler for comparisons on arm64: constants and shifted operands in a comparison, bools made of flags, conditional selection, and branches on flags, on a register or on one bit.

A comparison sets four flags, and everything here reads them or avoids them. Three operations need an explanation. `InvertFlags f` stands for the flags that a comparison with its operands exchanged would have set, and is no instruction: whatever reads it asks for the opposite order. `FlagConstant` stands for flags that are known. And the endings `Noov` and `noov` say that a condition is read without the overflow flag, because the sum that set the flags may have overflowed, where a comparison of that sum with 0 would not have. [arm64 rules](rules-arm64.md) explains the other names. The rules further up are tried first.

## Comparisons

`CMP x y` sets the flags of `x - y`, `CMN` those of `x + y`, and `TST` those of `x & y`. Constants and shifts go into the instruction. The operands are put into a fixed order, so that two comparisons of the same values are found to be equal.

{{rules ARM64 | CMP CMPW CMPconst CMPWconst CMN CMNW CMNconst CMNWconst TST TSTW TSTconst TSTWconst}}

With a shifted second operand. If one of the two is a constant, the instruction takes that in, and the shift is worked out or becomes an operation of its own.

{{rules ARM64 | CMPshift* CMNshift* TSTshift*}}

Floating point is compared with 0 without a register for the 0.

{{rules ARM64 | FCMPS FCMPD}}

## Bools made of flags

If the comparison is one of a sum, a product or an `and` with 0, the instruction for that can set the flags by itself.

{{rules ARM64 | Equal NotEqual LessThan LessThanU LessThanF LessThanNoov LessEqual LessEqualU LessEqualF GreaterThan GreaterThanU GreaterThanF GreaterEqual GreaterEqualU GreaterEqualF GreaterEqualNoov}}

## Conditional selection

`CSEL [cc] x y f` is `x` if the condition `cc` holds for the flags `f`, and otherwise `y`. The instruction can also add 1 to `y` (`CSINC`), complement it (`CSINV`) or negate it (`CSNEG`). `CSEL0` has 0 for `y`, and `CSETM` gives -1 or 0. `ccARM64Eval` is 1 if the condition is known to hold, -1 if it is known not to, and else 0.

One of the rules is wrong, here and in Go. `CSINV` with a condition that is known to fail gives the complement of `y`, which is `MVN y`. The rule makes `Not y`, the opposite of a bool, which flips only the lowest bit. A program that chooses between a number and `^y` by a condition that only this pass can work out gets a wrong number.

{{rules ARM64 | CSEL CSEL0 CSETM CSINC CSINV CSNEG}}

## Branches on flags

The kinds of blocks are named for their conditions: `LT` is less with a sign, `ULT` without, `FLT` for floating point. With known flags the branch goes one way. A comparison with 0 needs no instruction of its own for equality, or for the sign.

{{rules ARM64 | EQ NE LT LE GT GE LTnoov LEnoov GTnoov GEnoov}}

The same without a sign, and for floating point. A number without a sign is not below 0, so "at most 0" is "equal to 0".

{{rules ARM64 | ULT ULE UGT UGE FLT FLE FGT FGE}}

## Branches on a register or a bit

`Z` and `NZ` branch if a register is 0 or not, `ZW` and `NZW` look at its lower 32 bits, and `TBZ [n]` and `TBNZ [n]` at bit `n`. None of them needs flags. If what they look at was shifted, they look at another bit before the shift.

{{rules ARM64 | Z NZ ZW NZW TBZ TBNZ}}
