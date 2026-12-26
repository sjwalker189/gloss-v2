title: arm64 rules: vectors
tab: arm64 rules: vectors
chapter: R.17
place: 7
need: Not needed. No program makes the operations of these rules.
search: The rewrite rules of the Gloss compiler for the vector operations of arm64. They serve an experiment that is off, so nothing applies them.

The compiler has operations for vectors of 128 bits, from Go, where a library of vector types makes them. The experiment is off in Gloss, and the library is not in the tree, so no value has these operations. A rebuild can leave them out. [General rules](rules-generic.md) says how to read the rules.

They stand here in the order of their file, which the compiler reads after the one with the other rules for arm64.

## Upper halves

Some instructions work on the upper half of a register, whose name ends in `2`. Taking the upper half out first is then not needed.

{{rules simdARM64 | * :: (ZeroSIMD <t>) :: (VUXTL8H (VDUPDextr}}

## One operation for each

The name of a general vector operation gives the kind of number and how many there are: `Int8x16` is 16 whole numbers of 8 bits with a sign. In that of the machine, `16B`, `8H`, `4S` and `2D` are 16 parts of 8 bits, 8 of 16, 4 of 32 and 2 of 64. A bitwise operation does not care for the parts, so all share one instruction.

{{rules simdARM64 | * :: (AbsFloat32x4 ...) :: $}}
