title: arm64 rules: late rules
tab: arm64 rules: late
chapter: R.17
place: 6
need: Reference, made from the text of the rules. The first group is required together with the rules that make constants a part of instructions.
search: The rewrite rules that the Gloss compiler applies to arm64 code after all others: constants that do not fit an instruction, extensions that the instruction before has done already, the zero register, and shifts by one.

The pass [[passes:late lower]] runs once the other rules find nothing more. Some of its rules undo what those have done, so they could not be in one set: the two would go on for ever. [General rules](rules-generic.md) says how to read them. The rules further up are tried first.

## Constants that do not fit

The rules before made `ADDconst [c]` for any `c`, because such constants can still be joined. An addition holds 12 bits, or 12 bits that are shifted by 12, and `isARM64addcon` tests for that. A logical instruction holds a pattern of bits that repeats, tested by `isARM64bitcon`. What does not fit goes into a register again.

{{rules ARM64latelower | ADDconst SUBconst ANDconst ORconst XORconst TSTconst TSTWconst CMPconst CMPWconst CMNconst CMNWconst ADDSconstflags}}

## Extensions that are done already

A load has cleared the upper bits of its register or filled them with the sign, and so has an extension. Another extension after it is a move, `MOVDreg`. These rules come late because an instruction could still change into one that does not extend. `zeroUpper32Bits` knows the instructions that clear the upper half, and looks through phis and selections from a pair, up to three deep.

{{rules ARM64latelower | MOVBreg MOVBUreg MOVHreg MOVHUreg MOVWreg MOVWUreg}}

A move of a value that nothing else uses is no instruction, `MOVDnop`, which gives the register allocator one value less.

{{rules ARM64latelower | MOVDreg MOVDnop}}

## Zero, and shifts by one

The machine has a register that is always 0. A sum is as quick as a shift by 1, and most processors can do more sums at once than shifts.

{{rules ARM64latelower | MOVDconst SLLconst}}
