title: arm64 instructions
tab: arm64 instructions
chapter: R.21
place: 1
need: Reference. The table is made from the assembler's source each time the site is. The examples are written by hand, and assembled and read back by the check.
search: The table by which the Gloss assembler encodes arm64 instructions: opcode, classes of operands, encoding case and size, in the order of the search, with an example of every row, its words and its text in ARM's syntax. It explains the classes of operands, and what the assembler refuses.

The assembler finds the bits of an instruction in three steps. It gives each operand a class. It looks for the first row of a table that has the opcode and takes these classes. The row names a case, which is a formula for the bits. This page has the classes and the rows, [the second](arm64-cases.md) the formulas, and [the third](arm64-opcodes.md) the opcodes with the constant parts of their words. With the three, and [the system registers](arm64-system.md), you can write an assembler for all that the Gloss toolchain uses. Chapters [[5.10 => 5.10]] and [[5.11 => 5.11]] teach how it is done; the scalable vectors have [tables of their own](arm64-vectors.md).

## The five places

An instruction has five places for operands: `from`, `reg`, `from3`, `to` and `to2`. An operand of the source text goes into a place by its position. The destination is written last.

| Operands | Places | For |
| --- | --- | --- |
| 1 | `to` | `B`, `BL`, `RET`, `BEQ` and the other branches by the flags, `WORD`, `DWORD`, `CLREX` |
| 1 | `from` | all others |
| 2 | `from`, `reg` | `CMP`, `CMPW`, `CMN`, `CMNW`, `TST`, `TSTW`, `FCMPS`, `FCMPD`, `FCMPES`, `FCMPED` |
| 2 | `from`, `to` | all others |
| 3 | `from`, `to`, `to2` | atomic instructions: names that begin with `LDADD`, `LDCLR`, `LDEOR`, `LDOR`, `SWP`, `CAS`, `STXR`, `STXP`, `STLXR` or `STLXP` |
| 3 | `from`, `from3`, `to` | `VTBL`, `VTBX`, `VMOVQ` |
| 3 | `from`, `reg`, `to` | all others |
| 4 | `from`, `reg`, `from3`, `to` | all |

So in `ADD R1, R2, R3` the first register is `from`, the second `reg`, and the result goes to `to`, which is `R3`. In ARM's syntax the result stands first, and the order of the others is turned around too: `add x3, x2, x1`.

Some names stand for others. The instruction in the second column gives the same bytes:

{{check arm64-same}}

| Written | The same |
| --- | --- |
| `CALL ·a(SB)` | `BL ·a(SB)` |
| `CALL (R1)` | `BL (R1)` |
| `JMP ·a(SB)` | `B ·a(SB)` |
| `CSEL CS, R1, R2, R3` | `CSEL HS, R1, R2, R3` |
| `CSEL CC, R1, R2, R3` | `CSEL LO, R1, R2, R3` |
| `BCS 2(PC)` | `BHS 2(PC)` |
| `BCC 2(PC)` | `BLO 2(PC)` |
| `MOVD LR, R1` | `MOVD R30, R1` |

Register 28 is written `g` and register 18 `R18_PLATFORM`; the names `R28` and `R18` are refused, so that nobody uses the two by accident. There is no `R31`: the number stands for `ZR` or `RSP`, whichever the instruction takes.

Before the search, a few instructions are rewritten:

- `$0` becomes `ZR` in `MOVD`, `MOVW`, `MOVWU`, `MOVH`, `MOVHU`, `MOVB`, `MOVBU`, `ADC` and `SBC` in all their forms, and `MSR`; and `$(0.0)` in `FMOVS` and `FMOVD`.
- Another floating-point constant that does not [fit 8 bits](arm64-cases.md#helpers), and any constant of `VMOVS`, `VMOVD` and `VMOVQ`, is put into a [[symbol]], and the operand becomes that symbol. For `FMOVS` the number is rounded to 32 bits, and one that becomes 0 by this is `ZR` too.
- A register shifted by `<<`, beside an `RSP` in `reg` or `to`, becomes an extended register: its class is `EXTREG` and not `SHIFT`.
- `RET` always gets the form `(R30)`, or that of the register it names. `B`, `BL` and `RET` with a symbol get the class of a place in the code. A `RET` in a function with a [[frame]] becomes several instructions ([[5.8 => 5.8]]), of which the return is the last.
- With `-dynlink`, what other files may define is reached through a table of addresses. `MOVD $·a(SB)` with an offset becomes two instructions, and so does a load or store of a symbol. Symbols with `<>` and variables of the thread are left as they are.

{{check arm64-same}}

| With the flag | Becomes |
| --- | --- |
| `-dynlink MOVD $·a+8(SB), R4` | `-dynlink MOVD $·a(SB), R4; ADD $8, R4` |
| `-dynlink MOVD ·a+8(SB), R4` | `-dynlink MOVD $·a(SB), R27; MOVD 8(R27), R4` |
| `-dynlink FMOVD F1, ·a(SB)` | `-dynlink MOVD $·a(SB), R27; FMOVD F1, (R27)` |

The symbol of a constant is named by its kind and its bits in hexadecimal, so equal constants of a program share one. `VMOVQ` has two constants of 64 bits, the lower one first.

{{check arm64-symbols}}

| Instruction | Symbol |
| --- | --- |
| `FMOVD $(0.1), F1` | `$f64.3fb999999999999a` |
| `FMOVD $(-0.0), F1` | `$f64.8000000000000000` |
| `FMOVS $(0.1), F1` | `$f32.3dcccccd` |
| `VMOVS $1, V3` | `$i32.00000001` |
| `VMOVD $1, V3` | `$i64.0000000000000001` |
| `VMOVQ $1, $2, V3` | `$i128.00000000000000020000000000000001` |

## The class of a constant

The class of an operand is the smallest set that it belongs to. For most operands it is plain from how they are written. For a constant it depends on the value, because instructions have room for constants of different shapes: 12 bits, perhaps shifted by 12, for an addition; 16 bits in one of four places for a move; a repeated run of ones for logic.

{{code docs/internals/gen/arm64operands.gl arm64operandsConstant}}

`arm64operandsQuarter` gives the place of the 16 bits that hold all ones of a number, 0 for the lowest and also for the number 0, or -1, and `arm64operandsBitmask` is -1 for what is [not a bit mask](arm64-cases.md#two-programs). The opcode has a say in five ways:

- For `MOVW` and `MOVWU`, and for the 32-bit forms of `ADD`, `SUB`, `CMP`, `CMN` and of all logical instructions, the constant is cut to its lower 32 bits, and `width` is 32. The class is that of the number that is left, and the formulas get that number, too: `$-1` is `0xffffffff` there. This comes after `$0` has become `ZR`. `MOVW` and `MOVWU` do the same with a constant: both make the upper half of the register 0.
- `ADDCON2` becomes `LCON` for `ADDS`, `SUBS` and their 32-bit forms: two additions would set the flags twice.
- For `MOVD` and the 64-bit forms of additions, comparisons and logical instructions, a constant that came out as `LCON` or `VCON` is classed again, by the number of instructions that [load it](arm64-cases.md#two-programs): 1 is `MOVCON`, 2 `MOVCON2`, 3 `MOVCON3` and 4 `VCON`.
- The same is done with a `BITCON` or an `ABCON` where `ZR` stands in a place that the forms for them keep for `RSP`: second in `CMP` and `CMN`, and last in `MOVD`, `AND`, `ORR`, `EOR`, `BIC`, `ORN` and `EON`. So `AND $0x1000, R1, ZR` has a `MOVCON`. Without this rule it comes to a row of 12 bytes, of which two words are used.
- A constant in any other instruction keeps its class and all its bits. `VCON` takes all of them, so the rows for shifts and the like say `VCON`, and the formula of the case checks the limits.

## The class of an offset

An offset from a register is classed by its size and by what it is a multiple of. The first line that fits is the class:

{{code docs/internals/gen/arm64operands.gl arm64operandsOffsets}}

What fits none is `L`. The name of the class has `OREG` put into it, or `AUTO` for a named place in the frame: `NS_16` is `NSOREG_16`, and `U8K_4` is `UOREG8K_4`. The size of the frame counts in the offset of an `AUTO`. The two kinds have separate rows because the base register of an `AUTO` is not written: it is `RSP`.

A load or store may need a constant after the code. Then the class is `LOREGPOOL` or `LAUTOPOOL`, and not the one that the list gives. That is so if all of this is true:

- the opcode is a `MOV` of an integer, `FMOVS`, `FMOVD`, `FMOVQ`, `LDP`, `LDPW`, `STP`, `STPW`, `FLDPQ` or `FSTPQ`, without `.P` and `.W`;
- the offset is not from -4095 to 4095;
- it is not, for a single register, a multiple of the size of what is loaded, up to 4095 times that size;
- it cannot be split in two: `high` of the offset [is -1](arm64-cases.md#helpers), with the size of what is loaded, and 0 for a pair.

An address that is written as a constant, `$8(R1)`, is `AACON` if the offset or its negative fits one addition, `AACON2` if it is positive and has at most 24 bits, and otherwise `LACON`.

## All classes

The number of a class matters: rows are sorted by it. A row takes an operand if the classes are the same, or if the class of the operand is among those under *Also takes* for the class of the row.

{{table arm64-classes}}

## How a row is found

The rows of an opcode are tried in the order of the table below, and the first is taken that has the same suffix and takes the class of every operand. An operand that is not there has the class `NONE`, which only `NONE` takes. If no row fits, the instruction is refused.

The order is by the numbers of the classes, first of `from`, then of `reg`, `from3` and `to`, and a row without a suffix comes before one with `.P`, and that before `.W`. It decides which form is chosen when several would do. A constant of 12 bits is an `ADDCON` and a `MOVCON`, but the row for `ADDCON` comes first, and gives one instruction where the other gives two. The numbers were chosen for this: a class has a lower number than those that contain it.

In the source the table is not in this order: the assembler sorts it when it starts. A few rows are there twice, and are shown once here.

## The rows

The operands have a column for each place. An empty cell is `NONE`. *Size* is the number of bytes. For a load or store of a symbol, rows of 12 bytes become 8 when [the offset fits](arm64-cases.md#loads-and-stores), and the layout of a function has to decide it as the formula does. *More* has these words:

| Word | Meaning |
| --- | --- |
| `REGSP` | the base register is `RSP`, because the operand does not name one |
| `REGFROM` | the base register is the one of the operand, or `RSP` |
| `LFROM`, `LTO` | the offset of `from`, or of `to`, is put after the code as a constant |
| `NOTUSETMP` | the sequence has several instructions and does not use `R27`, so the program may be stopped between them |
| `BRANCH14BITS`, `BRANCH19BITS` | the distance has 14 or 19 bits, and a branch that is too long [is replaced by three](arm64-cases.md#branches) |

The example has the opcode for which the row is written, and the other [opcodes with the same rows](arm64-opcodes.md) are used in the same way. An example has the smallest function around it: no frame, and nothing before it. `·a` is a symbol, `·tls` a variable of the thread, and `L20` a label 20 bytes after the instruction. An example that starts with `-shared` or `-dynlink` is assembled with that flag. Where a constant stands after the code, it comes behind the word 0, which the assembler puts at the end of a function that runs into it. The last column is what LLVM's disassembler reads in the words; `.+12` is a place 12 bytes further on.

A row without an example is never used, or never gives an instruction. Its last cells say why.

{{table arm64-rows}}

## What is refused

These are examples of the limits that the formulas state with `must`. Both the assembler and the formulas refuse them.

{{check arm64-refused}}

| Instruction | Why |
| --- | --- |
| `ADD $1, R1, F2` | no row takes the register |
| `ADDS $1, R1, RSP` | with the flags, 31 is `ZR` as a result |
| `ADD R1@>3, R2, R3` | additions have no rotation |
| `ADDW R1<<32, R2, R3` | 32 bits have shifts up to 31 |
| `ADD R1.UXTW<<5, R2, R3` | an extended register is shifted by at most 4 |
| `ADD $0x123456789, R27, R1` | the constant is loaded into `R27` |
| `LSL $64, R1, R2` | shifts go up to 63 |
| `MOVK $0, R1` | the place of the 16 bits is not to be seen |
| `MOVK $0x12345, R1` | more than 16 bits |
| `MOVD.P 256(R1), R2` | 9 bits with a sign end at 255 |
| `MOVD.W 8(R1), R1` | the base would be changed twice |
| `MOVD (R1)(R2<<2), R3` | the index is shifted by the size, 3, or not at all |
| `LDP 8(R1), (R2, R2)` | one register is loaded twice |
| `LDP.P 16(R1), (R1, R2)` | the base would be changed twice |
| `LDP.P 4(R1), (R2, R3)` | not a multiple of 8 |
| `STXR R1, (R2), R1` | the register for the outcome is the one stored |
| `STXR R1, (R2), R2` | or the base |
| `CASPD (R1, R2), (R3), (R4, R5)` | a pair starts at an even register |
| `CASPD (F4, F5), (R9), (R14, R15)` | and is of general registers |
| `LDXP (R9), (F4, F5)` | so is this one |
| `MOVD (ZR), R1` | `ZR` cannot be a base: its number, 31, is that of `RSP` there |
| `MOVD $0x3000000000(ZR), R4` | nor that of an address |
| `ADD RSP<<7, R1, R4` | nor can `RSP` be shifted or widened |
| `MOVD (R9)(RSP), R1` | nor `RSP` an index: there 31 is `ZR` |
| `VLD1.P (R9)(ZR), [V1.B16]` | after `.P` 31 means "by what is loaded" |
| `MOVD $(R1)(R2), R3` | no instruction adds an index to an address |
| `MOVD x-8(SP)(R2), R3` | nor to a named place |
| `VLD1.P (R1)(R2<<1), V1.B[1]` | nor shifts one here |
| `DWORD $x-8(SP)` | the address of a place in the frame is no data |
| `ADRP 2(PC), R4` | the page of a place in the code is not known |
| `VMOVS $0x123456789, V1` | the constant has 32 bits |
| `WORD $0x1ffffffff` | and so has this one |
| `TBZ $64, R1, 2(PC)` | a register has 64 bits |
| `CSET AL, R1` | "always" cannot be turned over |
| `FCCMPS EQ, F1, F2, $16` | there are four flags |
| `VAND V1.H8, V2.H8, V3.H8` | logic is on bytes |
| `VFADD V1.H8, V2.H8, V3.H8` | floating point is on S and D |
| `VADD V1.S4, V2.S4, V3.D2` | the arrangements differ |
| `VMOV V1.S[4], R1` | there are 4 elements |
| `VUSHR $33, V1.S4, V2.S4` | a shift to the right goes up to the length of the element |
| `VSHL $32, V1.S4, V2.S4` | one to the left ends before it |
| `VEXT $8, V1.B8, V2.B8, V3.B8` | there are 8 bytes |
| `VLD1.P 8(R1), [V1.B16]` | the base moves by what is loaded, 16 |
| `VLD1.P (R1), V1.B[1]` | for one element the offset is written, `1(R1)` |
| `VLD2 (R1), [V1.B16, V2.H8]` | a list has one arrangement |
| `VLD2 (R1), [V1.B16, V3.B16]` | and its registers follow one another |
| `MOVD ·tls+8(SB), R4` | a variable of the thread is named without an offset |
| `MOVD $·tls(SB), R4` | its address is another one in every thread |
| `MOVD R28, R1` | the register is written `g` |
| `MOVD R18, R1` | and this one `R18_PLATFORM` |
| `MRS ELR_EL1, F1` | no row takes the register |
| `MSR $16, DAIFSet` | four bits |
| `TLBI VMALLE1IS, R1` | the operation has no register |
| `DC IVAC` | the operation has one |

These limits hold for several opcodes, and each was tried with all of them:

{{check arm64-limits}}

| Instruction | Opcodes | Why |
| --- | --- | --- |
| `MOVD.P 0x100000008(R1), R2` | `MOVD MOVW MOVWU MOVH MOVHU MOVB MOVBU` | With `.P` or `.W` the offset has 9 bits with a sign. So it is for stores, and for `FMOVS`, `FMOVD` and `FMOVQ` |
| `CCMN EQ, R1, $33, $1` | `CCMN CCMNW CCMP CCMPW` | The constant has five bits |
| `CCMN EQ, R1, R2, $77` | `CCMN CCMNW CCMP CCMPW` | There are four flags |
| `LSR $0x100000001, R1, R2` | `LSL LSR ASR ROR LSLW LSRW ASRW RORW` | A shift is from 0 to 63, or to 31. All bits of the constant count, also those above 32 |
| `TBZ $0x100000001, R1, 2(PC)` | `TBZ TBNZ` | The same for the number of a bit |
| `EXTR $0x100000001, R1, R2, R3` | `EXTR EXTRW` | The same |
| `UBFM $0x100000001, R1, $5, R2` | `BFM BFMW SBFM SBFMW UBFM UBFMW` | The same |
| `PRFM (R1), $0x100000001` | `PRFM` | A hint is a number from 0 to 31 |
| `RPRFM (R1), R2, $0x100000001` | `RPRFM` | And here from 0 to 63 |
| `BFI $60, R1, $30, R2` | `BFI BFIW SBFIZ SBFIZW UBFIZ UBFIZW` | The field would go beyond the register |
| `UBFX $3, R1, $0, R2` | `BFXIL BFXILW SBFX SBFXW UBFX UBFXW` | A field has a bit at least |
| `FCMPS $(1.0), F1` | `FCMPS FCMPD FCMPES FCMPED` | The only constant to compare with is 0 |
| `PRFM 1(R1), PLDL1KEEP` | `PRFM` | The offset is a multiple of 8 |
| `VSHL $-1, V1.S4, V2.S4` | `VSHL VSLI VSQSHL VUQSHL` | A shift to the left goes from 0 |
| `VLD2 (R1), [V1.B16]` | `VLD2 VLD3 VLD4 VLD2R VLD3R VLD4R` | The list has as many registers as the name of the opcode says |
| `VST2 [V1.B16], (R1)` | `VST2 VST3 VST4` | The same |
| `VLD1R (R1), [V1.B16, V2.B16]` | `VLD1R` | The same |
| `VLD1.P (R1)(R2<<1), V1.B[1]` | `VLD1 VLD2 VLD1R` | The index is added as it is. It cannot be shifted or widened |
| `VST1.P V1.B[1], (R1)(R2<<1)` | `VST1 VST2` | The same |
| `VLD2 (R1), [V4.D1, V5.D1]` | `VLD2 VLD3 VLD4 VST2 VST3 VST4` | There is no such instruction: `D1` is for `VLD1`, `VST1` and the forms with `R` |
| `VLD1 5(R1), V1.B[1]` | `VLD1` | An offset is only for `.P`. So it is for `VST1` |
| `VFCVTN V2.H8, V4.B8` | `VFCVTN VFCVTN2` | It makes S of D. The machine has a form from S to H, which the assembler does not know |
| `VFCVTL V2.S4, V4.D2` | `VFCVTL VFCVTL2` | `VFCVTL` takes `V2.S2`, and `VFCVTL2` takes `V2.S4` |
| `VDUP V2.S[1], V4.B16` | `VDUP` | The element and the result have one size |
| `VTBL V2.B16, [V5.H8], V4.B16` | `VTBL VTBX` | A table is of bytes, `B16` |
| `VREV32 V2.D2, V4.D2` | `VREV32 VREV64` | There is no such instruction |
| `VSHADD V2.D2, V3.D2, V4.D2` | `VSHADD VSRHADD VUHADD VURHADD` | There is no such instruction |
| `SVC $0x12345` | `SVC HVC SMC BRK HLT DCPS1 DCPS2 DCPS3` | The constant has 16 bits |
| `DMB $33` | `DMB DSB ISB` | Four bits |
| `HINT $133` | `HINT` | Seven bits |
| `CLREX $33` | `CLREX` | Four bits |
| `STXP (R2, RSP), (R1), R6` | `STXP STXPW STLXP STLXPW` | `RSP` cannot be in a pair: its number is that of `ZR` there |
| `LDXP (R1), (RSP, R5)` | `LDXP LDXPW LDAXP LDAXPW` | The same |
| `STXP (F2, F3), (R1), R6` | `STXP STXPW STLXP STLXPW` | A pair is of general registers |
| `LDXP (R1), (F4, F5)` | `LDXP LDXPW LDAXP LDAXPW` | The same |
| `CASPD (F2, F3), (R1), (F6, F7)` | `CASPD CASPW` | The same |

An offset that stands after the code has up to 64 bits: `MOVD 0x100000008(R1), R2` is taken. Only the pairs of the opcodes in [the list above](#the-class-of-an-offset) can have one.

In one place the assembler refuses what is right: an index with a shift of 0, `VLD1.P (R1)(R2<<0), [V1.B16]`, though it says no more than `(R2)`.
