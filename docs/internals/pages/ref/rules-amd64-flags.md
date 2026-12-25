title: amd64 rules: flags and branches
tab: amd64 rules: flags
chapter: R.18
place: 4
need: Reference, made from the text of the rules. All of them are optional.
search: The rewrite rules of the Gloss compiler for comparisons on amd64: constants and loads in a comparison, tests of bits, bools made of flags, conditional moves and branches.

A comparison sets the flags, and a `SET`, a `CMOV` or a branch reads them. `InvertFlags f` stands for the flags of the comparison with its operands exchanged, and is no instruction: whatever reads it asks for the opposite order. Flags that are known are one of five values: `FlagEQ`, or, for `x` and `y` that differ, `FlagLT_ULT`, `FlagLT_UGT`, `FlagGT_ULT` and `FlagGT_UGT`, for the order with a sign and that without. [amd64 rules](rules-amd64.md) explains the other names. The rules further up are tried first.

## Comparisons

Constants and loads go in, and the operands are put into a fixed order, so that two comparisons of the same values are found to be equal. A comparison with 0 is a `TEST` of the value with itself, which is shorter.

{{rules AMD64 | CMP(Q|L|W|B) CMP(Q|L|W|B)const}}

## Tests of bits

`TESTQ x y` sets the flags of `x & y`.

{{rules AMD64 | TEST(Q|L|W|B) TEST(Q|L|W|B)const}}

## Conditional moves

`InvertFlags` and known flags are taken in first. The last rules look through a bool: flags that were made a bool, extended, and tested against 0 are the flags themselves. They do so only in one block, since elsewhere the flags would have to be computed again.

{{rules AMD64 | CMOVQ* CMOVL* CMOVW*}}

## Branches on a bool, and comparisons at the edge

The rules for bools (`SET`) and for branches, whose names are the conditions alone, are for the most part the same, and are shown together from here on. They stand in the order of the file.

A branch on a bool becomes one on the flags behind it. No number without a sign is below 0. A comparison with 128 becomes one with 127, which fits in one byte.

{{rules AMD64 | SET(EQ|NE|L|LE|G|GE|B|BE|A|AE) EQ NE LT LE GT GE ULT ULE UGT UGE :: (NE (TESTB (SETL cmp) (SETL cmp)) yes no) :: (GE c:(CMP(Q|L)const [128] z) yes no)}}

## Tests of a single bit

`BT` puts the bit into the carry flag, so "not equal to 0" becomes "below", and "equal" becomes "not below". The [general rules](rules-generic-shifts.md) have turned some masks of the first or the last bit into two shifts, which are found here as well.

{{rules AMD64 | SET(EQ|NE|L|LE|G|GE|B|BE|A|AE) EQ NE LT LE GT GE ULT ULE UGT UGE :: ((NE|EQ) (TESTL (SHLL (MOVLconst [1]) x) y)) :: (NE (TESTB (SETNEF cmp) (SETNEF cmp)) yes no)}}

## Exchanged operands, and known flags

`InvertFlags` is taken in by asking for the opposite order: "less" becomes "greater", and "equal" stays. If the flags are known, a bool is a constant and a branch goes one way.

{{rules AMD64 | SET(EQ|NE|L|LE|G|GE|B|BE|A|AE) EQ NE LT LE GT GE ULT ULE UGT UGE :: (SETL (InvertFlags x)) :: ((SETEQ|SETL|SETLE|SETB|SETBE) (FlagGT_UGT))}}

## Flags that an operation has set

`BLSR` and an addition set the flags for their result, so a test for 0 after them is not needed. The rules for `VPTEST` do that for vectors.

{{rules AMD64 | SET(EQ|NE|L|LE|G|GE|B|BE|A|AE) EQ NE LT LE GT GE ULT ULE UGT UGE :: (SETEQ (TEST(Q|L) s:(Select0 blsr:(BLSR(Q|L) _)) s)) :: (EQ (VPTEST x:(VPANDN(D|Q)512 j k) y) yes no)}}

## Through a bool and back

A bool that is made of flags, extended and tested against 0 again is those flags.

{{rules AMD64 | SET(EQ|NE|L|LE|G|GE|B|BE|A|AE) EQ NE LT LE GT GE ULT ULE UGT UGE :: (NE t:(TESTQ x:(MOVBQZX s:(SET(EQ|NE|L|G|LE|GE|A|B|AE|BE|EQF|NEF|GF|GEF) flags)) x) yes no) :: $}}
