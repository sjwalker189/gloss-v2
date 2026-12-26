title: amd64 rules: vectors, masks, loads and stores
tab: amd64 rules: vectors
chapter: R.18
place: 7
need: Not needed. No program makes the operations of these rules.
search: The rewrite rules of the Gloss compiler for vector masks, loads and stores of amd64. They serve an experiment that is off, so nothing applies them.

The compiler has operations for vectors of 128, 256 and 512 bits, from Go, where a library of vector types makes them. The experiment is off in Gloss, and the library is not in the tree, so no value has these operations. A rebuild can leave them out. [General rules](rules-generic.md) says how to read the rules.

This page and the next three have the rules in the order of their file, which the compiler reads after the one with the other rules for amd64. An operation can have rules on several of them.

A mask says for each part of a vector whether something is done to it. It is either a vector itself, with every bit of a part set or none, or a number with one bit for each part in one of eight mask registers, which came with the vectors of 512 bits. `VPMOVMToVec8x16` makes the first of the second, and `VPMOVVec8x16ToM` the second of the first.

## Masks and numbers

A mask that is made of a number goes through a mask register. The other way, vectors of 128 and 256 bits have an instruction that collects the highest bit of each part, unless the parts have 16 bits: `VPMOVMSKB128` is the one for 8 bits. A load or store of such a number uses the mask register directly.

{{rules simdAMD64 | * :: (Cvt16toMask8x16 <t> x) :: (KMOVQk l:(MOVQload}}

## Loads and stores

A whole vector, or the parts that a mask chooses. Zero vectors, and tests for zero and for NaN, stand among them.

{{rules simdAMD64 | * :: (Load <t> ptr mem) && t.size() == 16 :: (ZeroSIMD <t>) && t.size() == 64}}

## Tests for a NaN, joined

`VCMPP [3] x y` is true where `x` or `y` is a NaN, so two tests with an `or` are one. The two rules with `KORB` and `KORW` do the same for tests that have been made into bit masks. Go has them for `KANDB` and `KANDW`, which is wrong: "both are NaNs" is another question.

{{rules simdAMD64 | * :: (VPOR128 (VCMPP(S|D)128 [3] x x) :: (KORW (VCMPPS512 [3] x x)}}

## Logic on masks

An operation on two masks that were made vectors is done on the masks, and a mask that was turned into a vector and back is the mask.

{{rules simdAMD64 | * :: (VPAND128 (VPMOVMToVec8x16 x) (VPMOVMToVec8x16 y)) :: (VPMOVVec64x8ToM (VPMOVMToVec64x8 x))}}

An `and` with a mask is a move that leaves out the other parts.

{{rules simdAMD64 | * :: (VPANDQ512 x (VPMOVMToVec64x8 k)) :: (VPAND256 x (VPMOVMToVec64x4 k))}}

## Single parts and addresses

One number put into a vector of zeros is a move into the vector register, which clears the rest. If it was just loaded, the vector register loads it. Offsets and symbols move into loads and stores of whole vectors.

{{rules simdAMD64 | * :: (VPINSRQ128 [0] (Zero128 <t>) y) :: (VMOVDQUstore(128|256|512) [off1] {sym1} x:(LEAQ}}
