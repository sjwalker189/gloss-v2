title: amd64 instructions: an example of every form
tab: amd64 examples
chapter: R.23
place: 3
need: Reference, to test an encoder for amd64 with. Each example is encoded by the formulas of these pages, by Gloss's assembler, and read back by the disassembler of LLVM.
search: One example for each line of the forms of every amd64 instruction in Gloss's assembler, with its bytes, what the linker has to fill in, and the same instruction as Intel's manual writes it.

`ADDQ.1` is the first line of [the list of forms](amd64-table.md) of `ADDQ`, and its example is an instruction that this line encodes. A reader who writes an encoder can give it these instructions and compare the bytes. The examples of VEX and EVEX stand in [their own tables](amd64-vex-table.md).

A note for the linker has the offset in the instruction, the size, the kind and the symbol with a number to add. [The page on the encoding](amd64.md#notes-for-the-linker) explains them. `0(PC)` as the target of a jump is the jump itself.

The bytes come from the formulas. The check of the site compares them, and the notes, with what `glossasm` makes. The last column is what the disassembler of LLVM 22 read in them. It is the same instruction written the other way round, with the result first, and shows what a name of the assembler's means: `MOVLQSX` is Intel's `movsxd`. The check holds its operands to those of the example. The meaning of the names is not compared by a program, but was read through once.

{{table amd64-examples}}
