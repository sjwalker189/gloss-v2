title: Operations of amd64
tab: amd64 operations
chapter: R.14
place: 1
need: Required for amd64. The tables are made from the source each time the site is; what an operation computes is written by hand.
search: Every SSA operation of the Gloss compiler for amd64 with a formula for what it computes, the registers its arguments and results may be in, its instruction, its auxiliary value and its flags. The page also has the registers, the named sets of them, and the kinds of blocks.

[[Lowering => 4.17]] replaces the general operations by these. [How the tables are read](ops.md) explains the columns and the formulas; this page adds the registers.

{{dump ssa area regalloc on linux/amd64 :: b6: :: Plain | MULSD | The first arm of `area` with its registers. A product takes the place of its first argument.}}

The end of a name says how large a number is: `Q` 64 bits, `L` 32, `W` 16 and `B` 8. In the name of a floating-point operation `SD` is `f64` and `SS` is `f32`. An operation with `L` leaves 0 in the upper half of the register. Those with `W` and `B` leave there what was there before, so nothing is promised. Further ends are:

| End | Meaning |
| --- | --- |
| `const` | the second number is `auxInt`, of 32 bits with its sign extended |
| `load`, `store` | from or to memory, at an address in a register plus `auxInt` and a symbol. After the name of an arithmetic operation `load` means that the second number is in memory |
| `modify` | the first number and the result are in memory |
| `constmodify`, `constload`, `storeconst` | the same with a number that is in `auxInt` beside the offset |
| `idx1`, `idx2`, `idx4`, `idx8` | the address is the sum of two registers, the second times that number |
| `SX`, `ZX` | the sign is extended, or 0 is put above the number |
| `lock` | with the prefix that makes the instruction [[atomic => 7.3]] |

## Registers

The register allocator has numbers of its own for the registers, 0 to 56, so that a set of them is a word of 64 bits.

{{table ops-amd64-registers}}

An operation says for each argument and each result which registers it may be in. There are few such sets, and they have names here. The compiler has only the masks.

{{table ops-amd64-sets}}

`gp-AX` is the set without that register. In the column *Registers* below, the arguments stand in their order, `->`, and the results. A `-` stands for an argument that is in no register, such as flags, and one after the last that is written is in none either: it is the memory. `none` is the same of a result. After `!` are registers that are overwritten besides.

Most operations have the flag `resultInArg0`: the instruction writes over its first operand. `ADDQ` and `ADDL` do not have it, because there is another instruction, `LEAQ`, for the case that the registers differ; the instructions are chosen when the registers are known. The shifts without an X need their count in CX, and a product with 128 bits, a division and `CMPXCHG` need AX and DX. These few give the register allocator most of its work on this machine.

A call has more than its row says. The registers of its arguments and results depend on the function that is called, and are added for each call.

## Which processor

The compiler can make code for four levels of processors, v1 to v4, but `gloss build` always asks for v1, which every amd64 machine has. So the operations whose row says that they need a newer processor are made in two ways only:

- `POPCNT`, `ROUNDSD` and `VFMADD231SD` stand behind a test of the processor, `LoweredHasCPUFeature`, with a call of ordinary code for the older ones.
- The rest, with BMI1, BMI2, LZCNT, MOVBE, SSSE3 or AVX-512, are never in a program that `gloss build` made. The check of the formulas asks the compiler for v3 to see them.

## The operations

{{table ops-amd64}}

The comparisons with an index, `CMPQloadidx8` and the others, last only for a moment: the pass "addressing modes" makes them and splits them at once into a load and a comparison, which has turned out to be faster than the one instruction. The operations under *Groups of a map* are made for the functions of the runtime that look for a key in eight slots at a time ([intrinsics](intrinsics.md)).

## Kinds of blocks

The control is `a`, the flags. `OS` and `OC` ask whether a number did not fit, `ORD` and `NAN` whether two floating-point numbers can be compared, and `EQF` and `NEF` need two jumps each.

{{table ops-amd64-blocks}}
