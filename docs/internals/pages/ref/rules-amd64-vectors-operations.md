title: amd64 rules: one operation for each vector operation
tab: amd64 rules: operations
chapter: R.18
place: 8
need: Not needed. No program makes the operations of these rules.
search: The rewrite rules of the Gloss compiler that turn each general vector operation into an instruction of amd64. They serve an experiment that is off, so nothing applies them.

These are the vector operations from A to Z, and what each becomes. [The page before](rules-amd64-vectors.md) says why nothing applies them, and [General rules](rules-generic.md) how to read them. In a general name, `Int8x16` is 16 whole numbers of 8 bits with a sign. In that of the machine, 128, 256 and 512 are the bits of the vector.

## From A to D

Where a comparison of 512 bits gives a mask register, `VPMOVMToVec` makes the vector of it that the operation should give.

{{rules simdAMD64 | * :: (AESDecryptLastRoundUint8x16 ...) :: (DotProductPairsSaturatedUint8x64 ...)}}

## From E to N

A comparison of floating point holds its condition as a number: 0 is equal, 1 less, 2 less or equal, 4 not equal, 13 greater or equal, 14 greater. `GetLo` and `GetHi` take out half of a vector, and `Expand` needs its mask in a mask register.

{{rules simdAMD64 | * :: (EqualFloat32x4 x y) :: (NotEqualUint64x8 x y)}}

## From O to X

A shift by a constant holds it in the instruction. `amd64CapAVXShift` makes a larger distance 255, which shifts everything out.

{{rules simdAMD64 | * :: (OnesCountInt8x16 ...) :: (XorUint64x8 ...)}}

## Names with a small letter

Selections by a mask, one part copied to all places, and operations that the library offers only through others. Shifts of masked vectors by 0 stand among them.

{{rules simdAMD64 | * :: (blendInt8x16 ...) :: (ternUint64x8 ...)}}
