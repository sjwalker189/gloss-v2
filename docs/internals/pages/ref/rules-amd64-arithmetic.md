title: amd64 rules: arithmetic, shifts and addresses
tab: amd64 rules: arithmetic
chapter: R.18
place: 3
need: Reference, made from the text of the rules. All of them are optional.
search: The rewrite rules of the Gloss compiler that improve arithmetic for amd64: constants and loads as operands, sums written as addresses, bit operations, shifts, rotations, extensions and floating point.

Most instructions of amd64 put their result in the place of their first operand, and can take the second from memory or as a constant. These rules use that. A constant has 32 bits at most, which `is32Bit(c)` tests. `canMergeLoadClobber(v, l, x)` asks whether the load `l` may move into `v`: nothing else needs it, nothing is stored between, and `x`, whose register is lost, is not needed again. [amd64 rules](rules-amd64.md) explains the names. The rules further up are tried first.

## Sums and differences

Constants go into the instruction. A sum with a shifted number, or of two numbers and a constant, is written as an address, which one instruction works out without losing an operand. A constant is never taken away but added.

{{rules AMD64 | ADDQ ADDL SUBQ SUBL :: (ADD(L|Q) (SHR(L|Q)const [1] x) (SHR(L|Q)const [1] x)) :: (SUB(Q|L) x x)}}

The same where a constant is in the instruction already: it joins the constant of an address, or a second one. A negated difference is the difference the other way round.

{{rules AMD64 | ADDQconst ADDLconst SUBQconst SUBLconst NEGQ NEGL}}

## Sums written as addresses

`LEAQ8 [c] {s} x y` is `x + 8*y + c`. Constants, symbols and shifts move into it as far as there is room, and one that has become a plain sum is written as one. The stack pointer and `SB` cannot be the part that is multiplied.

{{rules AMD64 | LEAQ LEAL LEAQ1 LEAL1 LEAQ2 LEAL2 LEAQ4 LEAL4 LEAQ8 LEAL8}}

## Carries

A sum of several words hands the carry flag on. A constant goes into the instruction, and with a carry that is known to be 0 the plain addition is enough. `SBBQcarrymask` makes 0 or -1 of the flag, which is worked out for known flags.

{{rules AMD64 | ADCQ ADCQconst ADDQcarry SBBQ SBBQconst SUBQborrow SBBQcarrymask SBBLcarrymask}}

## Products

`mulStrengthReduce` writes a product with a small constant as sums and shifts, for each constant that has a recipe in `config.mulRecipes`. The upper half of a product needs its first operand in one register, `AX`, so an operand that is easily made again goes there.

{{rules AMD64 | MULQ MULL MULQconst MULLconst HMULQ HMULL HMULQU HMULLU}}

## And, or, exclusive or, not

Beside constants, these find the operations on a single bit. A bit in the upper half cannot be a constant of the instruction, and then `BTS`, `BTC` and `BTR` are shorter.

{{rules AMD64 | ANDQ ANDL ORQ ORL XORQ XORL :: (OR(Q|L) (SHL(Q|L) (MOV(Q|L)const [1]) y) x) :: (XOR(Q|L) x x)}}

An exclusive or of a condition with 1 is the opposite condition.

{{rules AMD64 | ANDQconst ANDLconst ORQconst ORLconst XORQconst XORLconst NOTQ NOTL ANDNQ ANDNL}}

## Loads as operands

The second operand may be a load that nothing else needs.

{{rules AMD64 | (ADD|SUB|AND|OR|XOR)(Q|L) :: ((ADD|SUB|AND|OR|XOR)Q x l:(MOVQload :: ((ADD|SUB|AND|OR|XOR)L x l:(MOVLload}}

## Instructions of level 3

`ANDN x y` is `x &^ y`. `BLSI` keeps the lowest bit that is set, `BLSR` clears it, and `BLSMSK` sets all bits up to it and clears the rest.

{{rules AMD64 | ANDQ ANDL XORQ XORL :: (AND(Q|L) x (NOT(Q|L) y)) && buildcfg :: $}}

## Single bits

Two operations on the same bit are the later one, and a test of a shifted number is a test of another bit before the shift.

{{rules AMD64 | BTQconst BTLconst BTSQconst BTRQconst BTCQconst BSFQ}}

## Shifts

Only the lowest 5 or 6 bits of a distance count, so a mask or a sum that leaves them alone goes. From level 3 on, a shift can load what it shifts.

{{rules AMD64 | SHLQ SHLL SHRQ SHRL SHRW SHRB SARQ SARL SARW SARB}}

By a constant distance. A shift by 0 goes, one of a constant is worked out, and a shift to the left by 1 is a sum.

{{rules AMD64 | SHLQconst SHLLconst SHRQconst SHRLconst SHRWconst SHRBconst SARQconst SARLconst SARWconst SARBconst}}

A shift that loads what it shifts takes its distance from a register only. If the distance turns out to be constant, the two are taken apart again.

{{rules AMD64 | SHLXQload SHLXLload SHRXQload SHRXLload SARXQload SARXLload}}

## Rotations and the order of bytes

A rotation by a negated distance is one the other way, and with a constant distance all are rotations to the left. Exchanging the bytes twice does nothing. From level 3 on, `MOVBE` loads and exchanges in one instruction.

{{rules AMD64 | ROL(Q|L|W|B) ROR(Q|L|W|B) ROL(Q|L|W|B)const BSWAPQ BSWAPL}}

## Extensions

A load can extend what it loads. It is made in the block of the old load (`@x.block`), so that two states of memory are never alive at once.

{{rules AMD64 | MOVBQZX MOVBQSX MOVWQZX MOVWQSX MOVLQZX MOVLQSX}}

## Floating point

The second operand can be a load. From level 3 on, a product and a sum are one instruction, `VFMADD231SD`, which rounds once and not twice; `useFMA` can forbid it. A rounding to a whole number that was done with 64 bits for a number of 32 is done with 32.

{{rules AMD64 | ADDSD ADDSS SUBSD SUBSS MULSD MULSS DIVSD DIVSS CVTSD2SS}}

An argument that came in on the stack is loaded into the kind of register that needs it.

{{rules AMD64 | MOVQf2i MOVLf2i MOVQi2f MOVLi2f}}
