title: General rules: arithmetic
tab: General rules: arithmetic
chapter: R.15
place: 2
need: Reference, made from the text of the rules.
search: The machine-independent rewrite rules of the Gloss compiler for sums, differences, products, negation, bitwise operations, division, remainders, floating point and counting bits.

These rules work out what is known, remove what does nothing, and bring what is left into one form, so that equal computations look equal to the passes that search for them. [General rules](rules-generic.md) says how to read them. Those further up are tried first.

Most of them are for whole numbers of 8, 16, 32 and 64 bits alike. The number of a constant is kept with its sign, so `[-1]` is the number with every bit set, whatever its width.

## Sums

Two constants become their sum. A sum with 0 or with a negated number becomes something simpler, and so does one in which a number is added and taken away again. `x + x` becomes a shift, because more rules know what to do with shifts; both machines turn it back in the end.

{{rules generic | Add(8|16|32|64) :: (Add8 (Const8 [c]) (Const8 [d])) :: (Add(64|32|16|8) x (Add(64|32|16|8) y (Sub(64|32|16|8) z x)))}}

Constants move out of the inner sums until two of them meet, and are then added. `x + (3 + y) + 4` becomes `3 + (x + y) + 4` and in the end `7 + (x + y)`. The conditions keep a rule from moving a constant past another constant, which would go on for ever.

{{rules generic | Add(8|16|32|64) :: (Add64 (Add64 i:(Const64 <t>) z) x) :: (Add8 (Const8 <t> [c]) (Sub8}}

## Differences

Taking away a constant becomes adding its opposite, so that the rules for constants in sums serve both. `x - x` is 0, and what is added and taken away again goes, which happens with lengths: `len(s[i:i+5])` is `(i+5) - i`.

{{rules generic | Sub(8|16|32|64) :: (Sub8 (Const8 [c]) (Const8 [d])) :: (Sub(64|32|16|8) x (Add(64|32|16|8) x y))}}

Then constants move outwards, as they do in sums.

{{rules generic | Sub(8|16|32|64) :: (Sub64 x (Sub64 i:(Const64 <t>) z)) :: (Sub8 (Const8 <t> [c]) (Add8}}

## Products

Constants are multiplied, 1, 0 and -1 are removed, and signs are moved into the constant. A product of a sum with a constant is written as a sum, so that `a[i].b` and `a[i+1].b` share the product. At the end a power of two becomes a shift. That rule waits until after the pass `opt`, because [[passes:prove]] knows a remainder by its form `x - (x/c)*c`.

{{rules generic | Mul(8|16|32|64)}}

## Products of double width, carries and results in pairs

An operation with two results is a tuple, and `Select0` and `Select1` take them out. If both numbers are constants the tuple is made at once, and the selections fall away.

{{rules generic | Mul(32|64)uhilo Mul(32|64)uover Add64carry Div128u Select(0|1)}}

## Negation and complement

`Neg` is `-x` and `Com` is `^x`. Two of them cancel, and `-^x` is `x + 1`.

{{rules generic | Neg(8|16|32|64) Com(8|16|32|64)}}

## And

An `and` with itself, with 0 or with all bits set goes away. So does one of a shifted number with a mask that asks only for bits that the shift has cleared.

{{rules generic | And(8|16|32|64)}}

## Or, and exclusive or

As for `and`. An `or` that sets every bit that an `and` inside it has cleared makes that `and` useless, which is how two bits of a word are replaced by constants.

{{rules generic | Or(8|16|32|64) Xor(8|16|32|64) :: (Or8 (Const8 [c]) (Const8 [d])) :: (Xor8 (Const8 <t> [c]) (Xor8 (Const8 <t> [d]) x))}}

## Rotations written as shifts

`x<<c | x>>(64-c)` is a rotation, and so is the same with `+` or `^`, because the two parts have no bit in common. If the distance is not a constant, one of the shifts must be known to be shorter than the number is wide. With a distance of 65 both shifts give 0, and a rotation would not. `canRotate` asks whether the machine has the rotation.

{{rules generic | Add(8|16|32|64) Or(8|16|32|64) Xor(8|16|32|64) :: ((Add64|Or64|Xor64) (Lsh64x64 x z:(Const64 <t> [c])) :: $}}

## Division

Constants are divided unless the divisor is 0, whose panic must stay. A negative divisor becomes a positive one, with the sign put on the result. The smallest number has no opposite, so it has rules of its own: dividing by it gives 1 for itself and 0 for all else, and the sign bit of `x & -x` tells which. An unsigned division by a power of two is a shift. All other divisions by a constant wait for the [rules of divmod](rules-parts.md#division-by-a-constant).

{{rules generic | Div(8|16|32|64) Div(8|16|32|64)u}}

## Remainder

By a power of two, and of a number that is not negative, the remainder is an `and`. By any other constant it is `x - (x/c)*c`, whose division then becomes a multiplication.

{{rules generic | Mod(8|16|32|64) Mod(8|16|32|64)u}}

## Floating point

Floating point follows other laws than whole numbers, so there are few rules. `x + 0` stays, because it changes the sign of -0. Constants are worked out if the result is not a NaN: the condition `c+d == c+d` says so, as a NaN is not equal to itself. A division becomes a multiplication only if the reciprocal is exact.

{{rules generic | Add(32|64)F Sub(32|64)F Mul(32|64)F Div(32|64)F Neg(32|64)F}}

The functions of `math` that the compiler knows are worked out for constants.

{{rules generic | Floor Ceil Trunc RoundToEven Sqrt}}

## Counting bits

The length of a number, its set bits and its zeros at the end, for constants. The result has the width of an `int`, so each has a rule for either size of a pointer.

{{rules generic | BitLen(8|16|32|64) PopCount(8|16|32|64) Ctz(8|16|32|64)}}
