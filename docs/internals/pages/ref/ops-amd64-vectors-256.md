title: Operations of amd64 on vectors of 256 bits
tab: amd64 vectors, 256 bits
chapter: R.14
place: 3
need: Optional. Nothing in the tree makes these operations; a rebuild can leave them out.
search: The SSA operations of the Gloss compiler for the vector instructions of amd64 with 256 bits, which serve an experiment that is off. The tables give the registers, the instruction, the auxiliary value and the flags of each.

No program makes these operations: the experiment that they serve is off. The columns are those of [the other operations of amd64](ops-amd64.md), and the sets of registers too.

A name is the instruction with the size of the vector after it. `Masked` stands for an argument in a mask register, which says for which elements the result is wanted; the others are 0, or, with `Merging`, those of the first argument. `const` is a shift by `auxInt`, and `load` means that the last operand is in memory. Intel's manual says what each instruction computes.

{{table ops-amd64-vectors | 256 bits, registers | 256 bits, an operand in memory}}
