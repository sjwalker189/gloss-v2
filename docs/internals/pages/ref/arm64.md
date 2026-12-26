title: arm64 instructions
tab: arm64 instructions
chapter: R.21
place: 1
need: Reference. The table is made from the assembler's source each time the site is. The examples are written by hand, and assembled and read back by the check.
search: The table by which the Gloss assembler encodes arm64 instructions: opcode, classes of operands, encoding case and size, in the order of the search, with an example of every row, its words and its text in ARM's syntax. It explains the classes of operands, and what the assembler does not check.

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
- Another floating-point constant that does not [fit 8 bits](arm64-cases.md#helpers), and also `$(2.0)`, whose 8 bits are all 0, and any constant of `VMOVS`, `VMOVD` and `VMOVQ`, is put into a [[symbol]], and the operand becomes that symbol. For `FMOVS` the number is rounded to 32 bits, and one that becomes 0 by this is `ZR` too.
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

`arm64operandsQuarter` gives the place of the 16 bits that hold all ones of a number, 0 for the lowest and also for the number 0, or -1, and `arm64operandsBitmask` is -1 for what is [not a bit mask](arm64-cases.md#two-programs). The opcode has a say in four ways:

- For `MOVW`, and for the 32-bit forms of `ADD`, `SUB`, `CMP`, `CMN` and of all logical instructions, the constant is cut to its lower 32 bits, and `width` is 32. The class is that of the number that is left, and the formulas get that number, too: `$-1` is `0xffffffff` there. This comes after `$0` has become `ZR`. `MOVWU` is not among these opcodes.
- `ADDCON2` becomes `LCON` for `ADDS`, `SUBS` and their 32-bit forms: two additions would set the flags twice.
- For `MOVD` and the 64-bit forms of additions, comparisons and logical instructions, a constant that came out as `LCON` or `VCON` is classed again, by the number of instructions that [load it](arm64-cases.md#two-programs): 1 is `MOVCON`, 2 `MOVCON2`, 3 `MOVCON3` and 4 `VCON`.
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

## What the assembler does not check

These instructions are wrong, and the assembler of the tree accepts them. A rebuild should refuse them, as the formulas do. In the second column are the words that the assembler makes, in the last the opcodes for which it is so. The lines were found by trying every opcode with the operands of all rows, and every vector opcode with all arrangements, and by reading the words back with LLVM's disassembler. A second assembler, written from these pages, then made 270,000 instructions with random operands. Its words were the same, and what it refused and `glossasm` took had one of the reasons below. Other limits, of constants in instructions that have few forms, were tried one by one. There may be more.

{{check arm64-unchecked}}

| Instruction | Words | Opcodes | What is wrong |
| --- | --- | --- | --- |
| `CMP $1, ZR` | `d280003b eb1b03ff 00000000` | `CMP CMN` | The short row takes `RSP` and not `ZR`, so the instruction comes to a row of 12 bytes. One word loads the constant, and the third stays 0, which stops the program. `$0` and `$-1` are refused. `CMPW` is right |
| `AND $0x1000, R1, ZR` | `d282001b 8a1b003f 00000000` | `AND BIC ORR ORN EOR EON` | The same, but not for all constants: `AND $1, R1, ZR` has two words |
| `MOVD (ZR), R1` | `f94003e1` | `MOVD` | The base is `RSP`. So it is for every address |
| `DWORD $x-8(SP)` | `00000000 00000000` | `DWORD` | A place in the frame is no constant. The assembler takes it for the address of a symbol `x` |
| `MOVWU $0x12340000, R4` | `00000000` | `MOVWU` | A constant for `MOVWU` gives the word 0, which stops the program. `MOVW` and `MOVD` are right |
| `SWPD R1, x-0(SP), R2` | `f8218002` | `SWPD` | With a named place at the bottom of the frame the base register is lost, and the word has `R0`. So it is for all opcodes with the rows of `SWPD` |
| `CASPD (R2, R3), x-0(SP), (R4, R5)` | `48227c04` | `CASPD CASPW` | The same |
| `ADR 5(PC), R4` | `10000004` | `ADR` | A distance in instructions counts as 0, also in `ADRP`. A label is right |
| `MOVD.P 0x100000008(R1), R2` | `f8408422` | `MOVD MOVW MOVWU MOVH MOVHU MOVB MOVBU` | With `.P` or `.W` an offset loses all bits above 32, and what is left is taken. So it is for stores, and for `FMOVS`, `FMOVD` and `FMOVQ` |
| `CCMN EQ, R1, $33, $1` | `ba410821` | `CCMN CCMNW CCMP CCMPW` | A constant above 31 loses its upper bits |
| `CCMN EQ, R1, R2, $77` | `ba42006d` | `CCMN CCMNW CCMP CCMPW` | A value above 15 for the flags spoils other fields |
| `LSR $0x100000001, R1, R2` | `d341fc22` | `LSL LSR ASR ROR LSLW LSRW ASRW RORW` | A constant that has to be small loses the bits above 32 before it is looked at. `LSL` and `LSLW` do so with a negative one, such as `$-0xffffffff` |
| `TBZ $0x100000001, R1, 2(PC)` | `36080041` | `TBZ TBNZ` | The same |
| `EXTR $0x100000001, R1, R2, R3` | `93c10443` | `EXTR EXTRW` | The same |
| `UBFM $0x100000001, R1, $5, R2` | `d3411422` | `BFM BFMW SBFM SBFMW UBFM UBFMW` | The same |
| `PRFM (R1), $0x100000001` | `f9800021` | `PRFM` | The same |
| `RPRFM (R1), R2, $0x100000001` | `f8a24839` | `RPRFM` | The same |
| `BFI $60, R1, $30, R2` | `b3447422` | `BFI BFIW SBFIZ SBFIZW UBFIZ UBFIZW` | The field goes beyond the register, and becomes another operation |
| `UBFX $3, R1, $0, R2` | `d3430822` | `BFXIL BFXILW SBFX SBFXW UBFX UBFXW` | A field without a bit becomes another operation |
| `FCMPS $(1.0), F1` | `1e202028` | `FCMPS FCMPD FCMPES FCMPED` | The comparison is with 0, whatever the constant is |
| `PRFM 1(R1), PLDL1KEEP` | `f9800020` | `PRFM` | An offset that is no multiple of 8 is rounded down |
| `VSHL $-1, V1.S4, V2.S4` | `4f1f5422` | `VSHL VSLI VSQSHL VUQSHL` | A negative shift changes the size of the elements |
| `VLD2 (R1), [V1.B16]` | `4c408021` | `VLD2 VLD3 VLD4 VLD2R VLD3R VLD4R` | The number of registers is compared with the opcode only if the base moves by a constant that is written, as in `VLD2.P 32(R1)` |
| `VST2 [V1.B16], (R1)` | `4c008021` | `VST2 VST3 VST4` | The same |
| `VLD1R (R1), [V1.B16, V2.B16]` | `4d40c021` | `VLD1R` | The same |
| `VLD1.P (R1)(R2<<1), V1.B[1]` | `0dc20421` | `VLD1` | A shift or a widening of the index is lost. So it is for `VST1`. With a list both are refused |
| `VST1.P V1.B[1], (R1)(R2<<1)` | `0d820421` | `VST1` | The same |
| `VLD2 (R1), [V4.D1, V5.D1]` | `0c408c24` | `VLD2 VLD3 VLD4 VST2 VST3 VST4` | There is no such instruction |
| `VLD1 5(R1), V1.B[1]` | `0d5f0421` | `VLD1` | An offset without `.P` changes other fields. So it is for `VST1` |
| `VFCVTN V2.H8, V4.B8` | `0e616844` | `VFCVTN VFCVTN2` | Any arrangement gives the words for D and S |
| `VFCVTL V2.S4, V4.D2` | `0e617844` | `VFCVTL VFCVTL2` | This is the word for `V2.S2`. `VFCVTL2` accepts `V2.S2` in the same way |
| `VDUP V2.S[1], V4.B16` | `4e030444` | `VDUP` | The index is counted in elements of the result |
| `VTBL V2.B16, [V5.H8], V4.B16` | `4e0200a4` | `VTBL VTBX` | The arrangement of the table is not looked at |
| `VREV32 V2.D2, V4.D2` | `6ee00844` | `VREV32 VREV64` | There is no such instruction |
| `VSHADD V2.D2, V3.D2, V4.D2` | `4ee20464` | `VSHADD VSRHADD VUHADD VURHADD` | There is no such instruction |
| `SVC $0x12345` | `d40468a1` | `SVC HVC SMC BRK HLT DCPS1 DCPS2 DCPS3` | The constant loses the bits for which there is no room |
| `DMB $33` | `d50331bf` | `DMB DSB ISB` | The same |
| `HINT $133` | `d50320bf` | `HINT` | The same |
| `CLREX $33` | `d503315f` | `CLREX` | The same |
| `STXP (R2, RSP), (R1), R6` | `c8267c22` | `STXP STXPW STLXP STLXPW` | `RSP` in a pair is taken for `ZR`. `STP` and `LDP` refuse it |
| `LDXP (R1), (RSP, R5)` | `c87f143f` | `LDXP LDXPW LDAXP LDAXPW` | The same |
| `STXP (F2, F3), (R1), R6` | `c8260c22` | `STXP STXPW STLXP STLXPW` | Registers for floating point in a pair are taken for general ones |
| `LDXP (R1), (F4, F5)` | `c87f1424` | `LDXP LDXPW LDAXP LDAXPW` | The same |
| `CASPD (F2, F3), (R1), (F6, F7)` | `48227c26` | `CASPD CASPW` | The same |

In two places it is the other way round: the assembler refuses a load or store that is right. An offset of more than 32 bits stands after the code, but is examined by its lower 32 bits. `MOVD 0x100000008(R1), R2` is refused for its 8, and `MOVD 0x112345678(R1), R2` is taken. And an index with a shift of 0, `VLD1.P (R1)(R2<<0), [V1.B16]`, is refused, though it says no more than `(R2)`.
