title: Operations of arm64
tab: arm64 operations
chapter: R.13
place: 1
need: Required for arm64. The tables are made from the source each time the site is; what an operation computes is written by hand.
search: Every SSA operation of the Gloss compiler for arm64 with a formula for what it computes, the registers its arguments and results may be in, its instruction, its auxiliary value and its flags. The page also has the registers, the named sets of them, and the kinds of blocks.

[[Lowering => 4.16]] replaces the general operations by these. [How the tables are read](ops.md) explains the columns and the formulas; this page adds the registers.

{{dump ssa area regalloc :: b6: :: Plain | FMULD, F0 | The first arm of `area` with its registers.}}

The end of a name says how large a number is, and whether its sign is extended when it is loaded: `D` 64 bits, `W` 32, `H` 16 and `B` 8, and with `U` after it no sign. In the name of a floating-point operation `D` is `f64` and `S` is `f32`. An operation without such an end has 64 bits. Further ends are:

| End | Meaning |
| --- | --- |
| `const` | the second number is `auxInt` |
| `shiftLL`, `shiftRL`, `shiftRA`, `shiftRO` | the last number is first shifted by `auxInt`: to the left, to the right, to the right with the sign, or turned |
| `load`, `store` | from or to memory, at an address in a register plus `auxInt` and a symbol |
| `idx`, `idx2`, `idx4`, `idx8` | the address is the sum of two registers, the second times 1, 2, 4 or 8 |
| `W` before an end | only the lowest 32 bits count, and a result has 0 above them |
| `Variant` | made of an instruction of the LSE extension, where the processor has it |

## Registers

The register allocator has numbers of its own for the registers, 0 to 63, so that a set of them is a word of 64 bits. R18 and R27 are not among them: R18 belongs to the operating system, and R27 to the assembler, which puts constants there that do not fit into an instruction.

{{table ops-arm64-registers}}

An operation says for each argument and each result which registers it may be in. There are few such sets, and they have names here. The compiler has only the masks.

{{table ops-arm64-sets}}

`gp-R25` is the set without that register, and `R16+R17+R30` are three. In the column *Registers* below, the arguments stand in their order, `->`, and the results. A `-` stands for an argument that is in no register, such as flags, and one after the last that is written is in none either: it is the memory. `none` is the same of a result. After `!` are registers that are overwritten besides. `gpg gpg -> gp` takes two numbers and gives one, and any of them may be the same register, unless a flag says otherwise.

An argument may be in `g`, the register of the current task, where a result may not: `g` can be read like any other, and only the runtime writes it.

A call has more than its row says. The registers of its arguments and results depend on the function that is called, and are added for each call.

## The operations

{{table ops-arm64}}

The shifts by `n` take one from 0 to 63, or to 31 if the operation has 32 bits. In the atomic operations `n` must be 0, because their instructions have no room for an offset.

Some of these are never made. The pass that would make the comparisons that depend on a condition, `CCMP` to `CCMNWconst`, is written, but left out of the [list of passes](passes.md). `FlagConstant` and `InvertFlags` are for the rules, which must have replaced them all before instructions are made.

## Kinds of blocks

The control is `a`. For `Z`, `NZ`, `ZW`, `NZW`, `TBZ` and `TBNZ` it is a register, and the instruction compares and branches at once. For the others it is flags. The kinds with `noov` are for the flags of a sum or a difference that is compared with 0, where the sign of the result decides, whether it fitted or not.

{{table ops-arm64-blocks}}
