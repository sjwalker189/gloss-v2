title: amd64 instructions: from operands to bytes
tab: amd64 encoding
chapter: R.23
place: 1
need: Reference, for a reader who builds for amd64. The classes, the prefixes and the rows are made from the assembler's source. The formulas are written by hand, and encode every row as the assembler does.
search: How an amd64 instruction becomes bytes in Gloss's assembler: the classes of operands and which includes which, the prefixes of the rows, a formula for each case, the rules for REX, ModRM, SIB and displacements, the table of moves to special registers, and what the assembler gets wrong.

An instruction for amd64 has from one to fifteen bytes, and which it has depends on its operands. `ADDQ` alone has five forms: one for a small constant, one for a constant and `AX`, one for any other constant, and two for registers and memory, with the register first or last. This is the last `ADDQ` of the running program:

{{dump asm main on linux/amd64 :: ADDQ $104 | 48 83 c4 68 | `main` gives its frame back.}}

```bits 32 4883c468 | The four bytes one after the other: a prefix, an opcode, a byte for the operands, and the constant.
31-24 REX = 01001000 : its bit W asks for 64 bits
23-16 opcode = 10000011 : with the digit 0 behind it, an addition of a constant of one byte
15-14 mod = 11 : the second operand is a register, not memory
13-11 reg = 000 : the digit 0 of the opcode
10-8 *r/m = 100 : `SP`, register 4
7-0 constant = 01101000 : 104
```

The assembler has two tables for this [[encoding]]. A row of the first has an instruction, the name of a **list of forms**, a **prefix** and up to 31 bytes. A list of forms is shared by all instructions that take the same kinds of operands. Each of its lines has the classes of the operands, the **case** that writes them, and how many of the row's bytes are its own. [The tables](amd64-table.md) are on a page of their own, and so is [an example of every line](amd64-examples.md). This page says how they are used. [[5.13]] and [[5.14]] teach the subject. The instructions with the prefixes VEX and EVEX are in the same machinery, with more prefixes and cases: [VEX and EVEX](amd64-vex.md).

## The way through the tables

`ADDQ $104, SP` goes this way. Its row is `yaddl`, `pw`, `83 00 05 81 00 01 03`.

1. Each operand gets the narrowest [[operand class]] that it has: `yu7` for the constant 104, `yrl` for `SP`.
2. The lines of `yaddl` are tried in their order. The first that takes both operands is used, even if a later one would be shorter. Here it is the first, for `yi8` and `yml`: a `yu7` is also a `yi8`, and a `yrl` also a `yml`.
3. A **cursor** says where the line's own bytes begin in the row. It moves on by the number of bytes of each line that was passed over. Here it stands at the start, on `83 00`.
4. The row's prefix is written: `pw` asks for 64 bits, the bit W of the prefix REX.
5. The line's case, `zibo_m`, writes the rest. Its formula below is `op; modrm(n, /z1); ib(1)`: the byte at the cursor, a ModRM byte for the last operand with the byte after the cursor as its digit, and the first operand as one byte.
6. The [[REX prefix]] is put in its place, if one of its bits was asked for.

{{code docs/internals/gen/x86enc.gl x86encFind}}

{{code docs/internals/gen/x86enc.gl x86encFits}}

This is code of the generator that makes these pages, and so is all code below. It has the assembler's tables and shares no code with it. The check of the site encodes thousands of instructions with it and compares each byte, and each note for the linker, with what `glossasm` makes.

Two things in it are easy to miss. If a row starts with the byte `0F`, every line has one byte more than its list says, a `0F` of its own. And the prefix `px1` belongs to `DECL` and `INCL`, whose first line is for machines of 32 bits: it is passed over, because its opcodes are REX prefixes on amd64.

If no line fits, the second table, of [special moves](#moves-to-and-from-special-registers), is tried. If that has no row either, the instruction does not exist.

## Registers

A register has a kind and a number. The numbers go up in the order of the row. Four bits of a number are used by most instructions: three in the byte that names the operands, and the fourth in a prefix.

{{table amd64-registers}}

The general registers are not in the order of the alphabet: `AX` is 0, `CX` 1, `DX` 2 and `BX` 3. An instruction for a byte reads the numbers 4 to 7 in two ways. With any REX prefix they are the lowest bytes of `SP`, `BP`, `SI` and `DI`; without one they are `AH`, `CH`, `DH` and `BH`.

## Classes of operands

The first column is the name in the assembler's source. The third lists the classes that a class includes. A line for `yml` therefore takes an operand of the class `yax` too.

{{table amd64-classes}}

The lists are complete and are not to be extended by reasoning: `ycl` is in `ycx`, and `ycx` in `yrl`, but `ycl` is not in `yrl`. So `CL` is never taken for a register of 64 bits, and `CX` is taken for the count of a shift.

What an operand's own class is, this function says. For memory it is decided by the index register only.

{{code docs/internals/gen/x86enc.gl x86encClass}}

An address with `SP` as its index has no encoding, hence the class `yxxx`, which no line has. The classes with `Multi4` are for a list such as `[Z4-Z7]`, whose registers are four in a row. The first does not have to be a multiple of four: the assembler does not look.

### What has been changed before

Earlier steps have replaced some instructions, and the tables see only what they left. A name on the stack is already an offset from `SP`: see [[5.9]]. Some instructions have a second name, such as `JZ` for `JEQ`, and [a table](amd64-table.md#other-names) has them all. These are the other changes to a single instruction, in a program for Linux that is not a shared library:

{{check amd64-same}}
| Written | Encoded as | Which |
| --- | --- | --- |
| `MOVQ $x·y+8(SB), AX` | `LEAQ x·y+8(SB), AX` | `MOVQ` and `MOVL` of an address |
| `MOVQ $8(SP), AX` | `LEAQ 8(SP), AX` | the same |
| `CMPPS X1, X2, 0` | `CMPPS X1, X2, $0` | `CMPPS`, `CMPPD`, `CMPSS` and `CMPSD`, whose last operand may be written without its `$` |
| `MOVSD $(0.0), X9` | `XORPS X9, X9` | `MOVSD`, `MOVSS`, `VMOVSD` and `VMOVSS` of zero to `X0` to `X15`, but not of `-0.0` |
| `ADDSD $(1.5), X9` | `ADDSD x·y(SB), X9` | any other constant with a point, in the instructions for one `f32` or `f64`: the assembler makes a variable for it |
| `MOVQ TLS, AX` | `NOP` | `MOVQ` and `MOVL` of `TLS` to a register: nothing is written |
| `MOVQ 8(AX)(TLS*1), BX` | `MOVQ 8(TLS), BX` | an address with `TLS` as its index, in the first operand or the last: the base goes |

## Prefixes of a row

What the prefix writes is the first thing after the byte of a segment. `W` stands for the bit W of REX, which is not written at once. `W?` is `W` only if the cursor is at 8 or beyond. `byte` makes `AL` of `AX`, `R9B` of `R9` and so on, for the first operand and the last.

{{table amd64-prefixes}}

A memory operand on a segment register, `8(FS)` or `(AX)(GS*1)`, puts a byte before all of this: `26` for `ES`, `2E` for `CS`, `3E` for `DS`, `64` for `FS` and `65` for `GS`. `(TLS)` is `64` on Linux as well. `SS` has none. In 64-bit mode a processor obeys only the bytes of `FS` and `GS`, so nothing is lost by that.

The assembler looks for a segment in the first operand and the last. In three operands or more, memory may stand between them, and there [the byte is forgotten](#what-the-assembler-does-wrongly). An encoder of your own should look at every operand.

{{code docs/internals/gen/x86enc.gl x86encSegment}}

## Formulas

A formula has parts, split by semicolons, that are done from left to right. In them:

- `1`, `2` and so on are the operands from the left, as the assembler's language has them, with the result last. `n` is the last. `2?` is the second if there are three or more, and nothing otherwise.
- `op` is the byte at the cursor, and `z1`, `z2` those after it. If the byte at the cursor is `0F`, it has been written already and the cursor stands behind it. This is done for every case, before its formula.

{{check amd64-words narrow}}
| Part | What it does |
| --- | --- |
| `op`, `z1` | Writes this byte of the row. |
| `z1 of XABORT` | Writes the byte for `XABORT` only, whose opcode has two. |
| `literal` | Writes the row's bytes from the cursor on, up to the first zero. |
| `8D` | Writes this byte. |
| `op+r(1)` | Writes the opcode plus the lower three bits of the register's number. The fourth goes to the bit B of REX. |
| `modrm(1, 2)` | Writes ModRM for operand 1, in memory or a register, and the register 2, and after it SIB and a displacement if the address needs them. The fourth bit of 2 goes to the bit R of REX. |
| `modrm(1, /z1)` | The same with a digit of the opcode in place of the register: here the byte after the cursor. |
| `R(1)` | Writes nothing. The fourth bit of the register's number goes to the bit R of REX. |
| `ib(1)` | Writes the lowest byte of the constant. |
| `iw?(1)` | Writes the lowest two bytes of the constant, if there is one. |
| `iz(1)` | Writes the lowest four bytes of the constant, or two if the row's prefix is `pe`. |
| `i(1)` | As `iz` if the line's first class is `yi32`, and as `ib` otherwise. |
| `media` | If the line has two bytes or more of the row and the first is `66`, `F2` or `F3`, writes it and moves the cursor on. Then writes `0F`, unless that was the last byte written, and the byte at the cursor. |
| `byte(1)` | Takes `AL` for `AX` and so on, in this operand. |
| `no REX.W` | Takes back the bit W that the prefix asked for. |
| `mov64(1, n)` | Writes a constant to a register: see [below](#a-constant-to-a-register). |
| `double` | A shift with two registers: see [below](#moves-to-and-from-special-registers). |
| `jump(n)` | A jump: see [below](#jumps). |
| `call(n)` | Writes four zero bytes, and a note `R_CALL` for the linker with the name of the function. |
| `at(n)` | Writes four zero bytes and a note `R_PCREL` with the constant as its [[addend]] and no name. |
| `through(1)` | Writes four zero bytes and a note `R_PCREL` with the variable's name. |
| `mark(1)` | Writes nothing. A note `R_CALLIND` at the start of the instruction says that this is a call of what is in a register or memory. |
| `data(1)` | Writes the constant in as many bytes as the byte at the cursor says. |
| `nothing` | Writes nothing. |

A `-` in place of a formula means that no instruction can get there.

{{table amd64-cases | The first table}}

## ModRM, SIB and the displacement

The byte [[ModRM]] has two bits for the kind of the first operand, three for a register or a digit of the opcode, and three for the register that is the operand or its base. [[SIB]] follows if an address needs more, and then the [[displacement]].

```bits 8 | ModRM.
7-6 mod : 3 for a register. For memory, 0, 1 or 2: no displacement, one of a byte, one of four bytes
5-3 reg : a register, or a digit of the opcode
2-0 r/m : a register, or the base of an address
```

```bits 8 | SIB, which follows if r/m is 4 and mod is not 3.
7-6 scale : 0, 1, 2 or 3, for 1, 2, 4 or 8
5-3 index : the register that is scaled; 4 for none
2-0 base
```

{{code docs/internals/gen/x86enc.gl X86encState.modrm}}

The exceptions come from the numbers 4 and 5, which are used for something else:

- r/m 4 means that SIB follows. So `SP` and `R12` as a base always have a SIB byte, `24` if there is no index.
- mod 0 with r/m 5 is not `BP` but an address counted from the end of the instruction. This is how a global is reached. So `BP` and `R13` as a base have a displacement always, if only a zero byte.
- mod 0 with the base 5 in SIB means no base, and four bytes of displacement. An address without a base register is written so: `100`, `(AX*8)`, `8(FS)`.
- index 4 means none, so `SP` cannot be an index. `R12` can: its fourth bit tells them apart.

`MOVQ` with each kind of address, by the assembler:

{{check amd64-bytes}}
| Instruction | Bytes | Why |
| --- | --- | --- |
| `MOVQ (AX), CX` | `48 8b 08` | mod 0 |
| `MOVQ 8(AX), CX` | `48 8b 48 08` | mod 1, a byte |
| `MOVQ 200(AX), CX` | `48 8b 88 c8 00 00 00` | mod 2: 200 is more than 127 |
| `MOVQ (SP), CX` | `48 8b 0c 24` | r/m 4, and SIB with no index |
| `MOVQ (BP), CX` | `48 8b 4d 00` | r/m 5 needs mod 1 |
| `MOVQ (R13), CX` | `49 8b 4d 00` | the same, with the bit B |
| `MOVQ (AX)(R12*8), CX` | `4a 8b 0c e0` | SIB, with the bit X |
| `MOVQ 100, CX` | `48 8b 0c 25 64 00 00 00` | no base |
| `MOVQ x·y+8(SB), CX` | `48 8b 0d 00 00 00 00` | the linker fills in the distance |

A displacement has to fit in 32 bits with its sign, and a larger one is an error. The one exception is `LEAL`, where it is cut to its lowest 32 bits before anything else is decided: `LEAL 4294967296(AX), BX` has none.

### Notes for the linker

{{code docs/internals/gen/x86enc.gl X86encState.fixup}}

A [[relocation]] has an offset, a size, a kind, a symbol and a number to add. The processor counts an address from the end of the instruction, and the linker from the end of the four bytes that it fills in. If a constant follows them, the two are not the same. So the length of what follows is subtracted from the addend: `ADDL $7, x·y+8(SB)` has the addend 7, because one byte comes after the address.

## REX

REX is one byte, `40` with four bits. It is there if one of the bits is, or if the instruction names `SIB`, `DIB` or `BPB`, or `SP` as a byte.

```bits 8 | The prefix REX.
7-4 = 0100
3 W : operands of 64 bits
2 R : the fourth bit of reg in ModRM
1 X : the fourth bit of the index in SIB
0 B : the fourth bit of r/m, of the base in SIB, or of a register in the opcode
```

{{code docs/internals/gen/x86enc.gl X86encState.extend}}

{{code docs/internals/gen/x86enc.gl X86encState.finish}}

The processor ignores a REX that is not directly before the opcode, so it goes behind the prefixes `66`, `F2` and `F3`, though Intel's manual shows these as a part of the opcode.

## A constant to a register

`MOVQ $c, R` picks the shortest of three ways. A constant from 0 to 2^32 - 1 is written with `B8` plus the register, four bytes and no W: writing the lower half of a register clears the upper. One from -2^31 to -1 is written with `C7 /0`, W and four bytes, which the processor extends with the sign. Any other takes W, `B8` plus the register, and eight bytes.

{{code docs/internals/gen/x86enc.gl X86encState.constant}}

## Jumps

A jump inside a function has a short form with one byte for the distance, and most have a long one with four. The row of a jump has the opcode of each. `JCXZL`, `JCXZW`, `JCXZQ`, `LOOP`, `LOOPEQ` and `LOOPNE` have the short form only, and a target out of reach is an error. `XBEGIN` has the long one only. Before the target of a conditional jump there may be `$0` or `$1`. It was a hint for old processors, and nothing is written for it.

{{code docs/internals/gen/x86enc.gl X86encState.jump}}

A jump that was once made long stays long. When all lengths are settled, some targets would be near enough for the short form, and the long one is there all the same: the code of the compiler has such jumps.

The distance given here is from the start of the jump to its target. The one written is from the end of the jump. How the assembler finds the lengths when jumps depend on each other, and where it puts padding, is told in [[5.14]]. `JMP` to the name of a function has always the long form, with a note `R_CALL`.

## Moves to and from special registers

The second table is for operands that no line of the first takes. It has the classes of an instruction's operands, a case and four bytes. No prefix and no `0F` is written before the case. The first row that fits is taken.

{{table amd64-cases | The second table}}

A double shift, `SHLQ $3, AX, BX`, moves the bits of `BX` up and fills in with the highest of `AX`. Its row starts with `48` or `66`, or with neither, for operands of 64, 16 and 32 bits. `48` sets W, `66` is written. The opcode is `0F` and the next byte if the first operand is a constant, or `0F` and the one after that if it is `CL` or `CX`. ModRM has the third operand as r/m and the second as reg. A constant follows in one byte.

{{code docs/internals/gen/x86enc.gl X86encState.double}}

{{table amd64-moves}}

## All of it

The parts above, put together. `vex` and `evex` are on [the page on VEX and EVEX](amd64-vex.md).

{{code docs/internals/gen/x86enc.gl X86encState}}

{{code docs/internals/gen/x86enc.gl x86encode}}

{{code docs/internals/gen/x86enc.gl X86encState.write}}

{{code docs/internals/gen/x86enc.gl X86encState.put}}

{{code docs/internals/gen/x86enc.gl X86encState.number}}

{{code docs/internals/gen/x86enc.gl x86encByte}}

{{code docs/internals/gen/x86enc.gl x86encArgument}}

## What the assembler does wrongly

These are mistakes of Gloss's assembler. The bytes are what it writes now, and the check fails when one of them is put right.

{{check amd64-faults}}
| Instruction | `glossasm` makes | What is wrong |
| --- | --- | --- |
| `ADDQ $0x89abcdef, R9` | `49 81 c1 ef cd ab 89` | The class `yi32` takes constants up to 2^32 - 1, but the processor extends the four bytes with their sign. This adds a negative number. All instructions with W and `iz` do so, and `PUSHQ`. |
| `ADDB $300, R9` | `41 80 c1 2c` | What does not fit is cut off without a word. Every constant in one or two bytes is cut so, if its class is `yi32`. |
| `JCXZL 0(PC)` | `67 e3 fe` | The jump has three bytes, and with a target behind it the distance is counted as if it had two. It ends one byte too far. |
| `MOVB AH, R9B` | `41 88 e1` | With REX the number 4 is not `AH` but the lowest byte of `SP`. |
| `MOVQ M5, M6` | `48 0f 6e f5` | The class `ymm` includes the MMX registers, and the opcode reads a general one: this moves `BP`. `PEXTRD`, `PEXTRQ`, `PEXTRB`, `PINSRB`, `PINSRD` and `PINSRQ` take MMX registers likewise. |
| `BOUNDW BP, (R9)` | `66 41 62 29` | The instruction is not there in 64-bit mode, where `62` starts EVEX. `PUSHAW`, `POPAW`, and `PUSHL` and `POPL` or `PUSHW` and `POPW` of `CS`, `SS`, `DS` and `ES`, are not refused either. |
| `FUCOMPP F0, F7` | `da ef` | Only `F1` has an encoding. The same is true of `FCOMDPP`. |
| `FLDENV (R9)` | `refused` | The operand counts as one that is written, and the case looks for one that is read. |
| `IMUL3Q $7, 8(GS), R9` | `4c 6b 0c 25 08 00 00 00 07` | The byte `65` for `GS` is missing, because the memory is neither the first operand nor the last. This reads another place in memory. The same is true of every instruction with memory between two others, as `PSHUFD $1, (AX)(FS*1), X2`. |
| `CALL 0(PC)` | `crash` | A call of a place in the same function is reported, and then the assembler reads through a null pointer. |

`JCXZW` is the same instruction as `JCXZQ`: on amd64 there is none that tests 16 bits of `CX`.

## Testing your own encoder

Encode [the example of each line](amd64-examples.md) and compare the bytes. That finds a wrong row, and not a wrong rule for addresses. For those, encode `MOVQ` with every base, every index and scale, and the displacements 0, 127, 128, -128 and -129, and compare with `glossasm -S`, or give the bytes to a disassembler. The check of the site does this for the code on this page, and with every register in every place and the constants around each limit. Last, it encodes all assembly that the runtime, the compiler and the library have for amd64, some 11,000 instructions in files that end in `.s`, and compares each with what `glossasm -S` prints. That is a good last test of any encoder.
