title: General rules: shifts, rotations and widths
tab: General rules: shifts
chapter: R.15
place: 3
need: Reference, made from the text of the rules.
search: The machine-independent rewrite rules of the Gloss compiler for shifts, rotations, truncation, sign and zero extension, and conversions between whole numbers and floating point.

The name of a shift gives both widths: `Rsh32Ux8` shifts an unsigned number of 32 bits to the right, by a distance of 8 bits. Without the `U` the number has a sign, and its highest bit is copied in. A shift by the width of the number or more gives 0 in Gloss, or the sign everywhere. [General rules](rules-generic.md) says how to read the rules. Those further up are tried first.

## Left shifts, and right shifts without a sign

Constants are shifted. A constant distance is first made one of 64 bits, so that the rules below need one form each and not four.

{{rules generic | Lsh* Rsh(8|16|32|64)U* :: (Lsh64x64 (Const64 [c]) (Const64 [d])) :: (Rsh8Ux8 x (Const8 [c]))}}

A shift by 0 goes away, one of 0 is 0, and so is one by the whole width.

{{rules generic | Lsh* Rsh(8|16|32|64)U* :: (Lsh(64|32|16|8)x64 x (Const64 [0])) :: ((Lsh8|Rsh8U)x64 _ (Const64 [c]))}}

Two shifts the same way are one by the sum, unless the sum overflows. A shift there and back clears bits at one end, which an `and` does as well, and three shifts can be one.

{{rules generic | Lsh* Rsh(8|16|32|64)U* :: (Lsh64x64 <t> (Lsh64x64 x (Const64 [c])) :: (Lsh(64|32|16|8)x64 (Rsh(64|32|16|8)Ux64}}

A shift there and back by 8, 16, 32 or so keeps a whole byte, half or word, and is written as a truncation and an extension, which every machine has an instruction for. The shift of a field that was already cut out is moved inside, where it joins the first.

{{rules generic | Lsh* Rsh(8|16|32|64)U* :: (Rsh16Ux64 (Lsh16x64 x (Const64 [8])) (Const64 [8])) :: (Lsh8x64 (And8 (Rsh(8|8U)x64 <t> x (Const64 <t2> [c])) (Const8 [d])) (Const64 [e])) && c < e}}

The number `[true]` of a shift says that its distance is known to be less than the width, so that no code for the other case is needed. Any constant distance that is in range gets the mark. Of the four widths of a constant only 64 bits is left when these rules are reached.

{{rules generic | Lsh* Rsh(8|16|32|64)U* :: (Lsh64x(8|16|32|64) [false] :: $}}

## Right shifts with a sign

The same for `>>` of a number with a sign. A shift by the whole width or more has no rule here: it does not give 0.

{{rules generic | Rsh(8|16|32|64)x*}}

## Rotations

A rotation by a multiple of the width does nothing. So a mask or a sum on the distance goes if it leaves the bits that count alone, and two rotations are one by the sum of the distances.

{{rules generic | RotateLeft*}}

## Making a number narrower

`Trunc32to8` keeps the lowest 8 of 32 bits. After an extension it undoes it, whole or in part, and an `and` below it goes if it keeps all the bits that stay.

{{rules generic | Trunc16to8 Trunc32to(8|16) Trunc64to(8|16|32)}}

## Making a number wider

`ZeroExt8to32` fills up with zeros and `SignExt8to32` with the sign. After a shift that has moved the bits far enough to the right, a truncation and an extension together do nothing.

{{rules generic | ZeroExt* SignExt*}}

## Conversions of constants

A conversion of a constant is worked out here if the result is defined. A floating-point number that does not fit the whole number stays for the machine. `Round32F` drops what a machine may have kept beyond 32 bits, and a constant has nothing beyond. The square root of a number of 32 bits is taken at that width, though the program asks for it by way of 64: the result is the same.

{{rules generic | Cvt(32|64)to(32|64)F Cvt(32|64)Fto(32|64) Cvt32Fto64F Cvt64Fto32F Round(32|64)F CvtBoolToUint8}}
