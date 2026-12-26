title: amd64 instructions with VEX and EVEX
tab: VEX and EVEX
chapter: R.24
place: 1
need: Reference, for a reader who builds for amd64. The runtime's assembly uses both prefixes. The cases and their formulas encode every row of the two tables as the assembler does.
search: The two long prefixes of amd64's vector instructions in Gloss's assembler: the bits of VEX and EVEX, when the short form of VEX is used, masks, zeroing, broadcast and rounding, displacements that count in units, the formula of each case, and how to read the tables.

The newer instructions of amd64 have a prefix that says more than `66`, `F2`, `F3`, `0F` and REX together, in fewer bytes. [[VEX]] has room for a third operand. [[EVEX]] has 32 vector registers, vectors of 512 bits, a mask that chooses parts of a vector, and more. This page explains the prefixes and the notation of the two tables: [general registers, masks and floating point](amd64-vex-table.md), and [integers](amd64-vex-integers.md). It builds on [the page on all other instructions](amd64.md), whose classes, [[ModRM]] and way through the tables hold here as well. [[5.15]] teaches the subject.

## The prefix VEX

`VPADDD Y9, Y12, Y1` adds eight numbers of 32 bits in `Y9` and `Y12` and puts the sums in `Y1`.

```bits 40 c4c11dfec9 | `VPADDD Y9, Y12, Y1`: three bytes of prefix, the opcode and ModRM.
39-32 = 11000100 : `C4`, VEX in three bytes
31 R = 1 : the fourth bit of ModRM's reg, inverted
30 X = 1 : of the index in SIB, inverted
29 B = 0 : of r/m or the base, inverted: `Y9` has it
28-24 map = 00001 : the map of opcodes: 1 for `0F`, 2 for `0F 38`, 3 for `0F 3A`
23 W = 0
22-19 *vvvv = 0011 : the number of the second source, inverted: `Y12`
18 L = 1 : 256 bits
17-16 pp = 01 : 0 for no prefix, 1 for `66`, 2 for `F3`, 3 for `F2`
15-8 opcode = 11111110
7-0 ModRM = 11001001 : reg is `Y1`, and r/m `Y9`
```

VEX in two bytes, `C5`, has only R, vvvv, L and pp. It is used whenever X and B are both 1, W is 0 and the map is 1. So `VPADDD Y1, Y12, Y1` has one byte less than the instruction above.

An instruction with no second source has vvvv 1111.

{{code docs/internals/gen/x86enc.gl X86encState.vex}}

`fields` is the row's first byte for this form. It has W in bit 7, a 1 in bit 6 that means nothing, the map in bits 5 to 3, L in bit 2 and pp in bits 1 and 0. A reader who writes the tables as they are shown needs no such byte.

## The prefix EVEX

```bits 56 62e1f5da58527f | `VADDPD.BCST.Z 1016(DX), Z1, K2, Z18`: four bytes of prefix, the opcode, ModRM and one byte of displacement.
55-48 = 01100010 : `62`
47 R = 1 : the fourth bit of ModRM's reg, inverted
46 X = 1 : the fourth bit of the index, or the fifth of a register in r/m, inverted
45 B = 1 : the fourth bit of r/m or of the base, inverted
44 R' = 0 : the fifth bit of reg, inverted: `Z18` has it
43-42 = 00
41-40 map = 01 : as in VEX
39 W = 1
38-35 vvvv = 1110 : the lower four bits of the second source, inverted: `Z1`
34 = 1
33-32 pp = 01 : as in VEX
31 z = 1 : zeroing
30-29 L'L = 10 : 0 for 128 bits, 1 for 256, 2 for 512, or the rounding
28 *b = 1 : broadcast, rounding or no exceptions
27 V' = 1 : the fifth bit of vvvv, or of a vector of indexes, inverted
26-24 aaa = 010 : the mask, `K2`; 0 for none
23-16 opcode = 01011000
15-8 ModRM = 01010010
7-0 displacement = 01111111 : 127 units of 8 bytes
```

{{code docs/internals/gen/x86enc.gl X86encState.evex}}

`fields` has W in bit 7, a 1 in bit 6, the map in bits 5 and 4, L'L in bits 3 and 2 and pp in bits 1 and 0. `more` has the power of two of N in bits 7 to 5, the size of a broadcast in bits 4 and 3 (1 for 4 bytes, 2 for 8), and a bit each for zeroing, rounding and no exceptions.

### A mask

A mask is one of `K1` to `K7`, and stands before the result: `VADDPD Z1, Z2, K3, Z4`. Only the elements whose bit is set in the mask are written. The others keep their values, or become zero with the suffix `.Z`. `K0` cannot be given, because its number means no mask.

### Suffixes

A suffix stands behind the name. A row says in its column *Allows* which it takes.

{{check amd64-suffixes}}
| Suffix | Needs | In the prefix |
| --- | --- | --- |
| `.Z` | `Z` in the row, and a mask | z = 1 |
| `.BCST` | a number under *Copies*, and memory | b = 1: one element of so many bytes is read and used for all |
| `.SAE` | `SAE` in the row, and registers only | b = 1: no exceptions are raised. L'L stays as in the row. LLVM writes 0 there, and reads both alike |
| `.RN_SAE`, `.RD_SAE`, `.RU_SAE`, `.RZ_SAE` | `RC` in the row, and registers only | b = 1, and L'L is 0, 1, 2 or 3: rounds to the nearest, down, up, or toward zero |

`.Z` may follow one of the others and is always last. No other two go together. An instruction with a suffix passes over the lines of VEX, even if one fits.

### Displacements count in units

A [[displacement]] of one byte is multiplied by **N**, the number of bytes that the instruction reads or writes. With `.BCST` it is the size of the one element. So a byte reaches 64 times as far for a vector of 64 bytes, but only in whole steps: a displacement that is no multiple of N takes four bytes.

{{check amd64-bytes}}
| Instruction | Bytes | Displacement |
| --- | --- | --- |
| `VADDPD 100(DX), Y1, Y2` | `c5 f5 58 52 64` | VEX: 100 itself |
| `VADDPD 64(DX), Z1, Z2` | `62 f1 f5 48 58 52 01` | N is 64: one unit |
| `VADDPD 8128(DX), Z1, Z2` | `62 f1 f5 48 58 52 7f` | 127 units |
| `VADDPD 8192(DX), Z1, Z2` | `62 f1 f5 48 58 92 00 20 00 00` | 128 units are too many |
| `VADDPD 100(DX), Z1, Z2` | `62 f1 f5 48 58 92 64 00 00 00` | not a multiple of 64 |
| `VADDPD.BCST 8(DX), Z1, Z2` | `62 f1 f5 58 58 52 01` | N is 8 |

## How the tables are read

A row is one encoding of one instruction. The rows of an instruction stand in the order in which the assembler tries them, and the first that takes the operands is used. For most instructions VEX comes first, so that EVEX is used only for what VEX cannot do: a register from 16 on, a mask, a suffix, or 512 bits.

{{check amd64-bytes}}
| Instruction | Bytes | |
| --- | --- | --- |
| `VADDPD X1, X2, X3` | `c5 e9 58 d9` | VEX |
| `VADDPD X17, X2, X3` | `62 b1 ed 08 58 d9` | the same with a register that needs EVEX |

**Operands** are [classes](amd64.md#classes-of-operands) in the order of the assembler's language: the result is last, and a constant first. Two lines that share a row are written as one:

- `{yknot0}` stands for a line without the mask, and after it one with it.
- `yu8|yi8` stands for a line with the first class, and after it one with the second: a constant may be given from -128 to 255.

**Case** names the formula, below. Where it has two, the second is for the line with the mask.

**Encoding** has the fields in the manner of Intel's manual: the prefix, the length, `66`, `F3` or `F2` if there is one, the map, W, the opcode, and what follows. `/r` is a ModRM with a register in reg, and `/2` one with this digit of the opcode. `ib` is a constant of one byte, and `/is4` a register in the upper half of a byte. `W0` is also written where the processor does not look at W, and `128` where it does not look at the length.

**N**, **Copies** and **Allows** are explained above. A row of VEX has none of them.

**Example** is an instruction that this row encodes, with its bytes, and what the disassembler of LLVM reads in them. The check of the site encodes one for every line, also those that are not shown. It compares its bytes with the assembler's and with those that LLVM was asked about, and the operands that LLVM read with those of the instruction. A row whose example is *none* is never used. It is in the assembler's table because Intel's manual has two encodings of one instruction.

## Formulas

The parts are those of [the other cases](amd64.md#formulas), and three more:

{{check amd64-words wide}}
| Part | What it does |
| --- | --- |
| `vex(1, 2?, n)` | Writes VEX. The operands are those for r/m, for vvvv and for reg; `-` is none. |
| `evex(1, 2, n, 3)` | Writes EVEX. The fourth operand is the mask. |
| `is4(1)` | Writes the register's number in the upper half of a byte. |
| `z2` | Writes the second byte after the cursor. |

The bytes of a row, for a line of VEX, are `op`, the fields of the prefix; `z1`, the opcode; and `z2`, the digit if there is one. For EVEX they are `op` and `z1`, the fields; `z2`, the opcode; and `z3`, the digit.

{{table amd64-cases | VEX | EVEX}}

`zevex_rm_v_r` is also the case of instructions with one source, which have no operand for vvvv. With a mask those have a case of their own, `zevex_rm_k_r`: there the second of three operands is the mask.

## What is refused

{{check amd64-faults}}
| Instruction | `glossasm` says | Why |
| --- | --- | --- |
| `VPGATHERDD Y2, (AX)(Y7*4), Y2` | `refused` | The mask, the index and the result of a gather have to be three registers. The processor would stop the program. |
| `VPGATHERDD (AX)(Y7*4), K1, Y7` | `refused` | With EVEX, the index and the result. |
| `VADDPD.Z Z1, Z2, Z3` | `refused` | Zeroing without a mask. |
| `VADDPD.RU_SAE (AX), Z2, Z3` | `refused` | Rounding with memory. |
| `VADDPD.BCST Z1, Z2, Z3` | `refused` | Broadcast without memory. |
| `VADDPD Z1, Z2, K0, Z3` | `refused` | `K0` as a mask. |

The encoder on this page does not look for the first two. The rest it refuses, and the check gives it every form of EVEX with every suffix. Whatever it accepts is read by LLVM as well, with a displacement of three units.

One thing is accepted and should not be:

{{check amd64-faults}}
| Instruction | `glossasm` makes | What is wrong |
| --- | --- | --- |
| `VMOVUPD.Z Z1, K1, (AX)` | `62 f1 fd c9 11 08` | A processor does not zero parts of memory, and stops the program at this. The same is true of `.Z` in every other instruction that takes it and whose result is in memory. |
