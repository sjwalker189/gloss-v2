title: arm64: the opcodes and their base words
tab: arm64 opcodes
chapter: R.21
place: 3
need: Reference. The words and the groups are made from the assembler's source each time the site is. The examples are written by hand, and assembled and read back by the check.
search: Every arm64 opcode that the Gloss assembler knows, with the opcode whose rows it uses, its constant bits for the form with registers, with a constant and in memory, and an example with its words and its text in ARM's syntax.

Most opcodes differ from a neighbour only in a few constant bits: `ADD`, `SUB` and `ADDSW` take the same operands, in the same places. So they share the rows of one of them, which are in [the table of rows](arm64.md#the-rows), and each has its own **base words**, which the [formulas](arm64-cases.md) complete.

## The columns

*Rows of* is the opcode under which the rows stand. When the assembler starts, it makes a table from each opcode to its rows, so the search is a look-up, and then a walk along a few rows.

| Column | The base word for |
| --- | --- |
| `REG` | operands in registers. Also for instructions with one operand, jumps through a register, and atomic loads and stores |
| `IMM` | a constant or a distance in the word, and for instructions without operands |
| `MEM` | a load, or a store and a load of a pair. For a single register the word is that of the load, for stores too: `store` in the formulas makes the other |

A cell is empty if the opcode has no such form, or if its case has the constant bits in the formula. `MOVD` shows how forms are borrowed: its `REG` is the word of an `ORR` with registers, its `IMM` that of an `ADD` with a constant, for moves from and to `RSP`, and its `MEM` that of a load.

Two forms have no words of their own. An addition with an extended register is `REG` with bit 21 set, and a load with an index `MEM` with bit 21 set. The check of the site holds the source's words for these to the rule.

## What a name says

A `W` at the end stands for registers of 32 bits, and `S`, `D` and `Q` in floating point for numbers of 32, 64 and 128. For integers, `ADDS` and `ADDSW` are the forms of `ADD` and `ADDW` that set the flags, and so it is for the other names of this kind. In loads, `B`, `H`, `W` and `D` are 1, 2, 4 and 8 bytes; the plain ones widen with the sign, and `BU`, `HU` and `WU` with zeros. In atomic instructions `A` is for acquire and `L` for release, before the size: `LDADDALW`. `LDCLR` clears the bits that are ones in its operand, and `LDOR` is ARM's `ldset`. A vector's opcode begins with `V`, and most go on with ARM's name. `VMOV` has many forms.

Seven names have no rows: `MOVP`, `MOVPD`, `MOVPQ`, `MOVPS`, `MOVPSW`, `MOVPW` and `PRFUM`. They are refused in any use.

## The opcodes

{{table arm64-opcodes}}
