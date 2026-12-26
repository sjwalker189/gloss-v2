title: arm64 rules
tab: Rules for arm64
chapter: R.17
place: 1
need: Reference, made from the text of the rules. A back end for arm64 needs the rules of the next page; the others make its code better.
search: The rewrite rules that turn the operations of the Gloss compiler into arm64 instructions: how they are ordered over the pages, which are required, how the machine's operations are named, and an index of all operations with rules.

The pass [[passes:lower]] turns the general operations into those of the machine, each of which is one instruction or a short fixed sequence. The same pass improves what comes out, as one set of rules does both and goes on until nothing changes. The pages keep the two apart:

- [From operations to instructions](rules-arm64-lower.md): the rules for general operations. One for each operation is what a first back end needs.
- [Arithmetic, shifts and fields of bits](rules-arm64-arithmetic.md), [flags and branches](rules-arm64-flags.md), [addresses, loads and stores](rules-arm64-memory.md): the rules for the machine's own operations. They only make the code faster and shorter.
- [Late rules](rules-arm64-late.md): applied by a pass of their own, when all others are done. The first group of them is required, because the rules before it make constants that no instruction can hold.
- [Vector rules](rules-arm64-vectors.md): not used.

[General rules](rules-generic.md) says how to read a rule and which one is applied, and [[4.16]] explains lowering.

## Names of operations

General operations are written `Add64`, those of the machine in capitals, `ADD`. The end of a name says more:

| Name | Meaning |
| --- | --- |
| `ADDconst [c] x` | the second operand is the number `c` |
| `ADDshiftLL [c] x y` | the second operand is `y<<c`. `RL` is a shift to the right, `RA` one that copies the sign, `RO` a rotation to the right |
| `MULW`, `CMPW` | the instruction works on the lower 32 bits of its registers |
| `ADDSflags` | the instruction sets the flags as well as a result |
| `MOVBload`, `MOVHload`, `MOVWload`, `MOVDload` | loads of 8, 16, 32 and 64 bits. The first three copy the sign into the upper bits, and `MOVBUload` and so on clear them |
| `MOVBreg`, `MOVBUreg` | the same extension of a value in a register |
| `MOVDloadidx p i` | loads from `p+i`; `MOVDloadidx8` loads from `p + 8*i` |
| `FMOVSload`, `FMOVDload`, `FMOVQload` | loads into a floating-point register, of 32, 64 and 128 bits |
| `FMOVDgpfp`, `FMOVDfpgp` | the bits of a general register moved to a floating-point one, and back |
| `Lowered...` | several instructions, which are written when the code is |

A value of fewer than 64 bits lies in the lower part of its register, and what stands above it is anything at all. So a truncation is a copy, and where the upper bits count, as in a comparison, an extension comes first.

## The operations

Every operation, or kind of block, that a rule for arm64 has as its root, with the number of its rules when they are written out, and the headings that they stand under. The rules of the late pass are counted too; for an operation that has both, the heading of the late page is the last.

{{table rules-arm64}}
