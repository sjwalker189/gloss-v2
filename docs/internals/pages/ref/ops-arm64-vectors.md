title: Operations of arm64 on vectors
tab: arm64 vector operations
chapter: R.13
place: 2
need: Optional. Nothing in the tree makes these operations; a rebuild can leave them out.
search: The SSA operations of the Gloss compiler for the vector instructions of arm64, which serve an experiment that is off. The table gives the registers, the instruction, the auxiliary value and the flags of each.

No program makes these operations: the experiment that they serve is off. The columns are those of [the other operations of arm64](ops-arm64.md), and the sets of registers too.

The end of a name says how the 128 bits of a register are split: `16B` is sixteen bytes, `8H` eight numbers of 16 bits, `4S` four of 32, `2D` two of 64. The instruction's own description, in Arm's manual, says what it computes.

{{table ops-arm64-vectors}}
