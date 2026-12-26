title: arm64: the bits of each case
tab: arm64 encoding cases
chapter: R.21
place: 2
need: Reference. A formula is written by hand, and the site's check runs it: what it gives for every example is compared with the assembler's bytes.
search: The formula of every encoding case of the Gloss assembler for arm64: which operand goes into which bits, how large constants and offsets are split, which relocation is written and what is refused. The formulas are run by the site's check against glossasm.

A row of the table of [arm64 instructions](arm64.md) ends in a number, its **case**. The case says how the instruction words are put together from the operands. This page has all of them.

## How to read a formula

`from`, `reg`, `from3`, `to` and `to2` are the operands, by the places that [the first page](arm64.md#the-five-places) gives them. Alone, such a name is the number of the register, 0 to 31, or the value of the constant. `RSP` and `ZR` both have the number 31. A part of an operand has a name after a dot:

| Operand | Example | Its parts |
| --- | --- | --- |
| a general register | `R1`, `RSP`, `ZR` | `.SP` and `.ZR`: is it this one? `.R`: is it a general register at all? |
| memory | `8(R1)`, `x-8(SP)`, `·a+4(SB)` | `.base`, the register, absent for a named place; `.SP`: is the base `RSP`?; `.off`; `.sym`, the symbol; `.align`, its alignment if one is known |
| memory with an index | `(R1)(R2.SXTW<<3)` | `.base`, `.SP`, `.index`; `.option`, as for an extended register, absent without a name for it; `.amount`, 0 if none is written |
| an address as a constant | `$8(R1)`, `$x-8(SP)`, `$·a(SB)` | `.base`, `.off`, `.sym` |
| a shifted register | `R1<<2` | `.amount`; `.kind` is 0 for `<<`, 1 for `>>`, 2 for `->`, 3 for `@>` |
| an extended register | `R1.UXTW<<2` | `.amount`; `.option` is 0 to 7 for `UXTB`, `UXTH`, `UXTW`, `UXTX`, `SXTB`, `SXTH`, `SXTW`, `SXTX` |
| a vector with an arrangement | `V1.H8` | `.T`, the arrangement; `.Q`, 1 if all 128 bits are used; `.size`, the size of an element: 0 for B, 1 for H, 2 for S, 3 for D, 4 for Q |
| an element | `V1.S[3]` | `.size`; `.i`, the index |
| a list, of one to four registers in a row, `V0` after `V31`, all with one arrangement, which is not `Q1` | `[V1.B16, V2.B16]` | `.first`, `.count`, `.Q`, `.size` |
| a pair, without `RSP` | `(R1, R2)` | `.first`, `.second`; `.float`: are they registers for floating point? |
| a floating-point constant | `$(1.5)` | `.bits`, the 64 bits of the number |
| a place in the code | `3(PC)`, a label | `.dist`, the bytes from this instruction to it; `.page`, the distance in pages of 4096 bytes: the number of the page of the place less that of the page of the instruction, both counted from the start of the function; `.sym` for a function |
| a condition | `EQ` | its [number](#the-conditions) |
| any other name | `PLDL1KEEP` | `.name`, the name; alone it is the name too |
| a system register | `TPIDR_EL0` | its bits as the number, `.name`, `.readable`, `.writable` |

`.class` is the [class](arm64.md#all-classes) of any operand. Below, `has(x)` asks if the operand or the part `x` is there. A part of an operand that is not there is not there either, but `.SP`, `.ZR` and `.R` are false for it. So are they for an operand of another kind. What is not there is equal to nothing: `==` is false and `!=` is true.

### Places in the frame

A place that has a name is counted from an edge of the frame, and `.off` is its offset from `RSP`, which is the base. The size that a program writes in `TEXT` is not that of the whole frame. The assembler adds 8 bytes for the return address, and then 8 or 16 more, so that the sum is a multiple of 16; the saved frame pointer is there. A function without a call and with the size 0 has no frame, nor has one with `NOFRAME`.

- To the number in `x-8(SP)` it adds the size in `TEXT` and 8, or 0 if there is no frame. That is the size of the whole frame less the 8 or 16 bytes.
- To the number in `x+8(FP)` it adds the size of the whole frame and 8.

{{check arm64-frames}}

| Size in `TEXT` | Whole frame | `x-8(SP)` | `x+8(FP)` |
| --- | --- | --- | --- |
| no frame | 0 | -8 | 16 |
| 0 | 16 | 0 | 32 |
| 8 | 32 | 8 | 48 |
| 16 | 32 | 16 | 48 |
| 24 | 48 | 24 | 64 |
| 32 | 48 | 32 | 64 |
| 40 | 64 | 40 | 80 |

The functions of the examples have no frame.

### The conditions

The lowest bit turns a condition over, so `EQ` and `NE` are neighbours. N, Z, C and V are the flags: the result is negative, is zero, there was a carry, there was an overflow. A subtraction sets C if it did not borrow.

{{check arm64-conditions}}

| Number | Name | True if | After `CMP R2, R1` |
| --- | --- | --- | --- |
| 0 | `EQ` | Z | R1 is equal to R2 |
| 1 | `NE` | not Z | not equal |
| 2 | `HS`, `CS` | C | higher or the same, without signs |
| 3 | `LO`, `CC` | not C | lower, without signs |
| 4 | `MI` | N | the difference is negative |
| 5 | `PL` | not N | it is not |
| 6 | `VS` | V | the difference has overflowed |
| 7 | `VC` | not V | it has not |
| 8 | `HI` | C and not Z | higher, without signs |
| 9 | `LS` | not C, or Z | lower or the same, without signs |
| 10 | `GE` | N is equal to V | greater or equal, with signs |
| 11 | `LT` | N is not equal to V | less, with signs |
| 12 | `GT` | not Z, and N is equal to V | greater, with signs |
| 13 | `LE` | Z, or N is not equal to V | less or equal, with signs |
| 14 | `AL` | always | |
| 15 | `NV` | always, too | |

### The language of the formulas

`op` is the opcode, and `size` the size that the row gives. `post` and `pre` are true for an opcode with `.P` and `.W`. `REG`, `IMM` and `MEM` are the [base words of the opcode](arm64-opcodes.md), and `REG[ADD]` is the one of `ADD`.

The operators and what binds tighter are those of Gloss: `<<`, `>>`, `&` and `&^` bind like a multiplication, `|` and `^` like an addition. So `a<<5 | b` needs no parentheses. `a or b` is `b` if `a`, an operand or a part of one, is not there; it binds weakest of all. `&&` and `||` look at their second side only if the first does not decide. `a in [b, c]` is true if `a` is one of the list. A name in capitals that is none of these stands for itself: an opcode, a class, an arrangement, a type of relocation. `if` and `match` choose between lines, or between values where a value is needed; an `else` may stand on the line after the brace. A `match` without a line for its value refuses the instruction. The last line of a helper is its value, also if that line is an `if`.

Numbers have 64 bits and a sign, and what does not fit is cut off: `0xffff<<48` is negative. `>>` keeps the sign. `^` before a number turns all 64 bits over. A word is the lowest 32 bits of what stands after `word`.

Four more tables are used like `REG`: `SYSOP` has the bits of the [operations by name](arm64-system.md#operations-by-name) and `NEEDS` whether a register follows; `PRFOP` and `RPRFOP` have the numbers of the [hints](arm64-system.md#hints) for `PRFM` and `RPRFM`.

| Line | Meaning |
| --- | --- |
| `word x` | the next instruction word is `x` |
| `words l` | the next words are those of the list `l` |
| `must x` | if `x` is false, the instruction is refused |
| `reloc T n x` | a relocation of the type `R_T`, at the first word of the instruction, for `n` bytes, with the symbol and the offset of `x` |
| `literal v, n` | the constant `v` is put after the code, in `n` bytes, or found there. From here on `there` is the distance to it from the instruction, and `kept` the bytes that it has: `n`, or the other length if [it was there already](../arm64enc/layout.md#the-pool-of-constants) |

Register 27 is kept for the assembler. The longer sequences use it, so a program that has something in `R27` loses it at such an instruction.

## Helpers

These stand for what several cases do.

```arm64-def | A constant for an addition: 12 bits, or 12 bits shifted by 12. The class of the operand has made sure that it is one or the other.
def imm12(v) {
	if v & 0xfff000 != 0 { 1<<22 | v>>12<<10 } else { v<<10 }
}
```

```arm64-def | A signed field of `n` bits, for distances and small offsets.
def signed(v, n) {
	must -(1<<(n-1)) <= v && v < 1<<(n-1)
	v & (1<<n - 1)
}
```

```arm64-def | What a base word says about its instruction: whether it works on 64 or 32 bits, the size of what is loaded as a power of two, and the word that stores where this one loads.
def width(w) { if w>>31 & 1 == 1 { 64 } else { 32 } }
def is16(w) { w>>26 & 1 == 1 && w>>23 & 1 == 1 }
def scale(w) { if is16(w) { 4 } else { w>>30 } }
def store(w) {
	if is16(w) { w &^ (1<<22) } else { w &^ (3<<22) }
}
```

```arm64-def | The option that adds a register to `RSP` as it is: `UXTX`, or `UXTW` for 32 bits.
def plain(w) { if width(w) == 64 { 3 } else { 2 } }
```

```arm64-def | The 8 bits for a floating-point constant, from the 64 bits of the number: its sign, one bit of the exponent, and the six bits after that part of the exponent which all such numbers share. These are the 256 numbers `n/16 * 2^e`, with `n` from 16 to 31 and `e` from -3 to 4, and their negatives. 2.0 is one of them, but never comes here: [it is put into a symbol](arm64.md#the-five-places).
def float8(b) {
	must b & (1<<48 - 1) == 0
	must b>>54 & 0x1ff in [0x100, 0x0ff]
	(b>>63 & 1)<<7 | (b>>54 & 1)<<6 | b>>48 & 63
}
```

A constant that is 16 bits in one of the four quarters goes into a `MOVZ`, or, if it is such a constant after all bits are turned over, into a `MOVN`. A bit mask is loaded with an `ORR` to the zero register. The mask has the precedence when the operand's class is `ABCON0`, `ABCON` or `BITCON`, and not when it is `MBCON`.

```arm64-def | One instruction that loads a constant of `w` bits into the register `rd`. `zr` says that `rd` is the zero register.
def quarter(v) {
	if v &^ 0xffff == 0 { 0 }
	else if v &^ (0xffff<<16) == 0 { 1 }
	else if v &^ (0xffff<<32) == 0 { 2 }
	else if v &^ (0xffff<<48) == 0 { 3 }
	else { -1 }
}
def move(rd, zr, v, class, w) {
	ones = if w == 64 { -1 } else { 0xffffffff }
	x = v & ones
	y = ^v & ones
	sf = (if w == 64 { 1 } else { 0 })<<31
	q = if quarter(x) >= 0 { quarter(x) } else { quarter(y) }
	if class in [ABCON0, ABCON, BITCON] && !zr {
		sf | 0x32000000 | bitmask(x, w) | 31<<5 | rd
	} else if quarter(x) >= 0 {
		sf | 0x52800000 | q<<21 | (x>>(16*q) & 0xffff)<<5 | rd
	} else {
		must q >= 0
		sf | 0x12800000 | q<<21 | (y>>(16*q) & 0xffff)<<5 | rd
	}
}
```

`bitmask(v, w)` is the 13 bits N, immr and imms of a mask, in their place. `load(rd, v, w)` is the list of instructions that load any constant. Both are programs, given in [the last section](#two-programs).

An offset that is too large for one instruction is split into a part for an `ADD` and a part for the load.

```arm64-def | The part of the offset `v` for the `ADD`: 12 bits, or 12 bits shifted by 12. What is left fits the 12 bits of the load, times its size `1<<z`. If there is no such part, the result is -1.
def high(v, z) {
	most = 0xfff<<z
	a = max(v - most, v & (1<<z - 1))
	b = min(v - (v>>z & 0xfff)<<z, 0xfff000)
	if v < 0 || v > 0xfff000 + most { -1 }
	else if a <= 0xfff { a }
	else if b & 0xfff == 0 && (v - b) & (1<<z - 1) == 0 { b }
	else { -1 }
}
```

```arm64-def | How many bytes an offset takes after the code, and the load of what stands there into `R27`. The load is as long as the constant there is.
def bytes(v) {
	if 0 <= v && v < 1<<31 { 4 } else { 8 }
}
def nearby() {
	0x18000000 | (kept>>3)<<30 | (there>>2)<<5 | 27
}
```

## What is no instruction

```arm64-case 0 | Nothing. `PCALIGN` is padding, which the layout of the function makes, and the others are for the tables of the function.
```

```arm64-case 14 | A word of data. An address does not fit.
must !has(to.sym)
word to
```

```arm64-case 11 | Two words of data, the lower first. A place in the frame is no data: `off` without a base.
must has(to.sym) || has(to.base) || !has(to.off)
if has(to.sym) {
	word 0
	word 0
	reloc ADDR 8 to
} else {
	v = to.off or to
	word v
	word v>>32
}
```

```arm64-case 90 | `UNDEF`: the word 0 is `udf`, which stops the program.
word 0
```

## Arithmetic and logic with registers

```arm64-case 1 | Two registers and a result.
Rd = to or 31
Rn = reg or Rd
word REG | from<<16 | Rn<<5 | Rd
```

```arm64-case 9 | A shift by a register.
word REG | from<<16 | (reg or to)<<5 | to
```

```arm64-case 17 | `NGC`: the first operand of the subtraction is the zero register.
word REG | from<<16 | 31<<5 | to
```

```arm64-case 25 | `NEG`, the same with one or two operands.
word REG | (from or to)<<16 | 31<<5 | to
```

```arm64-case 3 | The second operand is shifted by a constant. The additions have no `@>`.
Rd = to or 31
Rn = if op in [MVN, MVNW, NEG, NEGW, NEGS, NEGSW] { 31 } else { reg or Rd }
must from.amount < width(REG)
must from.kind < 3 || REG>>24 & 31 == 0xa
word REG | from.kind<<22 | from<<16 | from.amount<<10 | Rn<<5 | Rd
```

```arm64-case 27 | An addition with `RSP` or with an extended register. In this form 31 is `RSP`, and not `ZR`.
must !(op in [ADDS, ADDSW, SUBS, SUBSW] && to.SP)
must (from.amount or 0) <= 4
Rd = to or 31
Rn = reg or Rd
word REG | 1<<21 | from<<16 | (from.option or plain(REG))<<13 | (from.amount or 0)<<10 | Rn<<5 | Rd
```

```arm64-case 24 | A move between registers. It is an `ORR` with the zero register, but `ORR` cannot name `RSP`: then it is an `ADD` of 0.
if to.SP || from.SP {
	word IMM | from<<5 | to
} else {
	word REG | from<<16 | 31<<5 | to
}
```

```arm64-case 15 | Multiplication, and multiplication with an addition. `MUL` adds the zero register.
if has(from3) {
	word REG | from<<16 | reg<<10 | from3<<5 | to
} else {
	word REG | from<<16 | 31<<10 | (reg or to)<<5 | to
}
```

```arm64-case 16 | The remainder: a division into `R27`, and `MSUB`, which subtracts the product.
Rn = reg or to
word REG | from<<16 | Rn<<5 | 27
word REG[MSUBW] | REG & (1<<31) | from<<16 | Rn<<10 | 27<<5 | to
```

```arm64-case 46 | One operand.
word REG | from<<5 | to
```

```arm64-case 45 | A register is widened, with its sign or with zeros. It is a move of the lowest `n` bits, whose last is `n - 1`.
if from.ZR || op == MOVWU {
	word REG[MOVWU] | from<<16 | 31<<5 | to
} else {
	w = match op {
		MOVB, SXTB, MOVH, SXTH, MOVW, SXTW => IMM[SBFM]
		MOVBU, UXTB, MOVHU, UXTH, UXTW => IMM[UBFM]
		SXTBW, SXTHW => IMM[SBFMW]
		UXTBW, UXTHW => IMM[UBFMW]
	}
	n = match op {
		MOVB, SXTB, SXTBW, MOVBU, UXTB, UXTBW => 8
		MOVH, SXTH, SXTHW, MOVHU, UXTH, UXTHW => 16
		MOVW, SXTW, UXTW => 32
	}
	word w | (n - 1)<<10 | from<<5 | to
}
```

```arm64-case 18 | A choice by a condition. The short names stand for a choice between one register and a changed form of it, and the condition is turned over, by its lowest bit.
if has(from3) {
	word REG | from3<<16 | from<<12 | reg<<5 | to
} else {
	must from < 14
	Rn = reg or 31
	word REG | Rn<<16 | (from ^ 1)<<12 | Rn<<5 | to
}
```

```arm64-case 19 | A comparison that depends on a condition. If the condition is false, the flags become the constant `to`.
must 0 <= to && to < 16
if from3.R {
	word REG | from3<<16 | from<<12 | reg<<5 | to
} else {
	must 0 <= from3 && from3 < 32
	word IMM | from3<<16 | from<<12 | reg<<5 | to
}
```

## Arithmetic and logic with constants

```arm64-case 2 | A constant for an addition.
must !(op in [ADDS, ADDSW, SUBS, SUBSW] && to.SP)
Rd = to or 31
word IMM | imm12(from) | (reg or Rd)<<5 | Rd
```

```arm64-case 48 | A constant of 24 bits: two additions.
word IMM | (from & 0xfff)<<10 | (reg or to)<<5 | to
word IMM | 1<<22 | from>>12<<10 | to<<5 | to
```

```arm64-case 53 | A bit mask. `BIC`, `ORN` and `EON` have no form with a constant: the constant is turned over.
Rd = to or 31
must !reg.SP && (has(reg) || !to.SP)
v = if op in [BIC, BICW, BICS, BICSW, ORN, ORNW, EON, EONW] { ^from } else { from }
word IMM | bitmask(v, width(IMM)) | (reg or Rd)<<5 | Rd
```

```arm64-case 62 | A constant that one instruction loads into `R27` first.
must !(has(reg) && reg == 27)
must !(op in [ADDS, ADDSW, SUBS, SUBSW] && to.SP)
Rd = to or 31
Rn = reg or Rd
word move(27, false, from, from.class, width(REG))
if to.SP || reg.SP {
	word REG | 1<<21 | 27<<16 | plain(REG)<<13 | Rn<<5 | Rd
} else {
	word REG | 27<<16 | Rn<<5 | Rd
}
```

```arm64-def | Whether a constant takes more than one instruction to load, as the rows of cases 13 and 28 promise. With `ZR` in a place that the shorter rows keep for `RSP`, as in `CMP $1, ZR`, a smaller constant comes to them too: [the assembler takes it](arm64.md#what-the-assembler-does-not-check). `load` has no answer for 0 and -1, and is not asked.
def long(class) {
	width(REG) == 32 || class in [ADDCON, ADDCON2, MOVCON2, MOVCON3, VCON]
}
```

```arm64-case 13 | An addition or comparison with a constant that takes two to four instructions to load.
must long(from.class)
must !(has(reg) && reg == 27)
must !(op in [ADDS, ADDSW, SUBS, SUBSW] && to.SP)
Rd = to or 31
Rn = reg or Rd
words load(27, from, width(REG))
if to.SP || has(to) && reg.SP {
	word REG | 1<<21 | 27<<16 | 3<<13 | Rn<<5 | Rd
} else {
	word REG | 27<<16 | Rn<<5 | Rd
}
```

```arm64-case 28 | The same for logic, which has no form for `RSP`.
must long(from.class)
must !(has(reg) && reg == 27)
Rd = to or 31
words load(27, from, width(REG))
word REG | 27<<16 | (reg or Rd)<<5 | Rd
```

```arm64-case 8 | A shift by a constant is a move of a field of bits.
w = width(REG)
Rn = reg or to
must 0 <= from && from < w
if op in [LSL, LSLW] {
	b = if w == 64 { IMM[UBFM] } else { IMM[UBFMW] }
	word b | ((w - from) & (w - 1))<<16 | (w - 1 - from)<<10 | Rn<<5 | to
}
if op in [LSR, LSRW] {
	b = if w == 64 { IMM[UBFM] } else { IMM[UBFMW] }
	word b | from<<16 | (w - 1)<<10 | Rn<<5 | to
}
if op in [ASR, ASRW] {
	b = if w == 64 { IMM[SBFM] } else { IMM[SBFMW] }
	word b | from<<16 | (w - 1)<<10 | Rn<<5 | to
}
if op in [ROR, RORW] {
	b = if w == 64 { IMM[EXTR] } else { IMM[EXTRW] }
	word b | Rn<<16 | from<<10 | Rn<<5 | to
}
```

```arm64-case 42 | A field of bits, as the machine has it: turn to the right by `from`, and `from3` is the last bit.
w = width(IMM)
must 0 <= from && from < w && 0 <= from3 && from3 < w
word IMM | from<<16 | from3<<10 | reg<<5 | to
```

```arm64-case 43 | A field by its lowest bit `from` and its width `from3`. The first group puts a field in, the second takes one out.
w = if op in [BFI, BFXIL, SBFIZ, SBFX, UBFIZ, UBFX] { 64 } else { 32 }
b = match op {
	BFI, BFXIL => IMM[BFM]
	BFIW, BFXILW => IMM[BFMW]
	SBFIZ, SBFX => IMM[SBFM]
	SBFIZW, SBFXW => IMM[SBFMW]
	UBFIZ, UBFX => IMM[UBFM]
	UBFIZW, UBFXW => IMM[UBFMW]
}
puts = op in [BFI, BFIW, SBFIZ, SBFIZW, UBFIZ, UBFIZW]
r = if puts && from != 0 { w - from } else { from }
s = if puts { from3 - 1 } else { from + from3 - 1 }
must 0 <= from && from < w && 1 <= from3 && from + from3 <= w
word b | r<<16 | s<<10 | (reg or to)<<5 | to
```

```arm64-case 44 | A piece of two registers.
must 0 <= from && from < width(IMM)
word IMM | reg<<16 | from<<10 | from3<<5 | to
```

## Loading a constant or an address

```arm64-case 32 | One instruction.
must op in [MOVD, MOVW]
word move(to, to.ZR, from, from.class, if op == MOVD { 64 } else { 32 })
```

```arm64-case 12 | Two to four instructions.
must op in [MOVD, MOVW]
words load(to, from, if op == MOVD { 64 } else { 32 })
```

```arm64-case 33 | The instructions of the machine for 16 bits, written with the constant in its place. 0 is refused, for its place is not to be seen.
q = quarter(from)
must from != 0 && q >= 0 && (q < 2 || width(IMM) == 64)
word IMM | q<<21 | (from>>(16*q) & 0xffff)<<5 | to
```

```arm64-case 4 | The address of something in the frame, or near a register.
b = if from.off < 0 { IMM[SUB] } else { IMM[ADD] }
v = if from.off < 0 { -from.off } else { from.off }
Rn = from.base or 31
if size == 4 {
	word b | imm12(v) | Rn<<5 | to
} else {
	word b | 1<<22 | v>>12<<10 | Rn<<5 | to
	word b | (v & 0xfff)<<10 | to<<5 | to
}
```

```arm64-case 34 | The same with an offset that no two additions make. It is always 8 bytes after the code.
literal from.off, 8
word nearby()
word REG[ADD] | 1<<21 | 27<<16 | 3<<13 | (from.base or 31)<<5 | to
```

```arm64-case 68 | The address of a symbol: its page, then its place in the page. The linker fills both.
must op != MOVW
word IMM[ADRP] | to
word IMM[ADD] | to<<5 | to
reloc ADDRARM64 8 from
```

```arm64-case 60 | The page of a label. The assembler counts pages from the start of the function.
d = signed(from.page, 21)
word IMM | (d & 3)<<29 | d>>2<<5 | to
```

```arm64-case 61 | The address of a label.
d = signed(from.dist, 21)
word IMM | (d & 3)<<29 | d>>2<<5 | to
```

```arm64-case 69 | A variable of the thread, in an executable: its offset, which the linker puts into a `MOVZ`.
must from.off == 0
word IMM[MOVZ] | to
reloc ARM64_TLS_LE 4 from
```

```arm64-case 70 | The same with `-shared`: the offset is loaded from a table.
must from.off == 0
word IMM[ADRP] | 27
word MEM[MOVD] | 1<<24 | 27<<5 | to
reloc ARM64_TLS_IE 8 from
```

```arm64-case 71 | With `-dynlink`, the address of a symbol is loaded from a table.
word IMM[ADRP] | 27
word MEM[MOVD] | 1<<24 | 27<<5 | to
reloc ARM64_GOTPCREL 8 from
```

## Loads and stores

The unit of the offset in a load is the size of what is loaded. `scale` gives it as a power of two.

```arm64-case 21 | A load with an offset of 12 bits, in units, or of 9 bits with a sign, in bytes.
v = from.off
z = scale(MEM)
Rn = from.base or 31
if v < 0 || v % (1<<z) != 0 {
	word MEM | signed(v, 9)<<12 | Rn<<5 | to
} else {
	word MEM | 1<<24 | v>>z<<10 | Rn<<5 | to
}
```

```arm64-case 20 | The same for a store.
v = to.off
z = scale(MEM)
Rn = to.base or 31
if v < 0 || v % (1<<z) != 0 {
	word store(MEM) | signed(v, 9)<<12 | Rn<<5 | from
} else {
	word store(MEM) | 1<<24 | v>>z<<10 | Rn<<5 | from
}
```

```arm64-case 22 | A load that changes its base register, after the load (`.P`) or before it (`.W`).
must !(to.R && to == from.base && !from.SP)
word MEM | signed(from.off, 9)<<12 | (if post { 1 } else { 3 })<<10 | from.base<<5 | to
```

```arm64-case 23 | The same for a store.
must !(from.R && from == to.base && !to.SP)
word store(MEM) | signed(to.off, 9)<<12 | (if post { 1 } else { 3 })<<10 | to.base<<5 | from
```

```arm64-case 31 | A load with a larger offset. Which of the three forms it takes depends on the offset alone.
v = from.off
z = scale(MEM)
Rn = from.base or 31
if -4095 <= v && v <= 4095 {
	word (if v < 0 { IMM[SUB] } else { IMM[ADD] }) | (if v < 0 { -v } else { v })<<10 | Rn<<5 | 27
	word MEM | 1<<24 | 27<<5 | to
} else if high(v, z) >= 0 {
	h = high(v, z)
	word IMM[ADD] | imm12(h) | Rn<<5 | 27
	word MEM | 1<<24 | (v - h)>>z<<10 | 27<<5 | to
} else {
	must to != 27 && Rn != 27
	literal v, bytes(v)
	word nearby()
	word MEM | 1<<21 | 27<<16 | 3<<13 | 2<<10 | Rn<<5 | to
}
```

```arm64-case 30 | The same for a store.
v = to.off
z = scale(MEM)
Rn = to.base or 31
if -4095 <= v && v <= 4095 {
	word (if v < 0 { IMM[SUB] } else { IMM[ADD] }) | (if v < 0 { -v } else { v })<<10 | Rn<<5 | 27
	word store(MEM) | 1<<24 | 27<<5 | from
} else if high(v, z) >= 0 {
	h = high(v, z)
	word IMM[ADD] | imm12(h) | Rn<<5 | 27
	word store(MEM) | 1<<24 | (v - h)>>z<<10 | 27<<5 | from
} else {
	must from != 27 && Rn != 27
	literal v, bytes(v)
	word nearby()
	word store(MEM) | 1<<21 | 27<<16 | 3<<13 | 2<<10 | Rn<<5 | from
}
```

```arm64-case 98 | A load with an index, which may be shifted by the size of what is loaded, or not at all. It may be widened by `UXTW`, `SXTW` or `SXTX`.
must !has(from.option) || from.option in [2, 6, 7]
must from.amount in [0, scale(MEM)]
s = if from.amount == 0 { 0 } else { 1 }
word MEM | 1<<21 | from.index<<16 | (from.option or 3)<<13 | s<<12 | 2<<10 | from.base<<5 | to
```

```arm64-case 99 | The same for a store.
must !has(to.option) || to.option in [2, 6, 7]
must to.amount in [0, scale(MEM)]
s = if to.amount == 0 { 0 } else { 1 }
word store(MEM) | 1<<21 | to.index<<16 | (to.option or 3)<<13 | s<<12 | 2<<10 | to.base<<5 | from
```

A load from a symbol needs its page and its place in the page. If the place is a multiple of the size, the load itself can hold it, and the sequence is two instructions, not the three of the row's size. The assembler knows this if the offset is such a multiple, and the symbol has no smaller alignment that is known. [The layout](../arm64enc/layout.md#symbols-and-relocations) asks the same question for the size. The vector forms, and `FMOVQ`, always take three.

```arm64-def | Whether the place in the page goes into the load, and the relocation for it.
def two(off, align) {
	unit = 1<<scale(MEM)
	!(op in [VMOVS, VMOVD, VMOVQ, FMOVQ]) && off % unit == 0 && (align or unit) >= unit
}
def inload() {
	match scale(MEM) {
		0 => ARM64_PCREL_LDST8
		1 => ARM64_PCREL_LDST16
		2 => ARM64_PCREL_LDST32
		3 => ARM64_PCREL_LDST64
	}
}
```

```arm64-case 65 | A load from a symbol.
word IMM[ADRP] | 27
if two(from.off, from.align) {
	word MEM | 1<<24 | 27<<5 | to
	reloc (inload()) 8 from
} else {
	word IMM[ADD] | 27<<5 | 27
	word MEM | 1<<24 | 27<<5 | to
	reloc ADDRARM64 8 from
}
```

```arm64-case 64 | A store to a symbol.
must from != 27
word IMM[ADRP] | 27
if two(to.off, to.align) {
	word store(MEM) | 1<<24 | 27<<5 | from
	reloc (inload()) 8 to
} else {
	word IMM[ADD] | 27<<5 | 27
	word store(MEM) | 1<<24 | 27<<5 | from
	reloc ADDRARM64 8 to
}
```

```arm64-case 91 | A hint that memory will be read. The offset is in units of 8 bytes.
v = if has(to.name) { PRFOP[to.name] } else { to }
must from.off % 8 == 0
must 0 <= v && v < 32
word IMM | from.off>>3<<10 | from.base<<5 | v
```

```arm64-case 110 | The same for a range, given by a register. Six bits of the operation are spread over the word.
v = if has(to.name) { RPRFOP[to.name] } else { to }
must 0 <= v && v < 64
word IMM | reg<<16 | (v>>5)<<15 | (v>>4 & 1)<<13 | (v>>3 & 1)<<12 | from.base<<5 | v & 7
```

## Pairs of registers

The offset has 7 bits with a sign, in units of one register.

```arm64-def | A load (`l` is 1) or a store of a pair.
def pairscale(w) {
	if w>>26 & 1 == 1 { 2 + w>>30 } else { 2 + w>>31 }
}
def pair(l, v, Rn, a, b, float) {
	must float == (MEM>>26 & 1 == 1)
	z = pairscale(MEM)
	how = if post { 1 } else if pre { 3 } else { 2 }
	must v % (1<<z) == 0
	MEM | how<<23 | l<<22 | signed(v>>z, 7)<<15 | b<<10 | Rn<<5 | a
}
```

```arm64-case 66 | A load of a pair. It may not load one register twice, nor the base that it changes.
must to.first != to.second
if op in [LDP, LDPW, LDPSW] && (post || pre) && !from.SP {
	must from.base != to.first && from.base != to.second
}
word pair(1, from.off, from.base or 31, to.first, to.second, to.float)
```

```arm64-case 67 | A store of a pair.
if op in [STP, STPW] && (post || pre) && !to.SP {
	must to.base != from.first && to.base != from.second
}
word pair(0, to.off, to.base or 31, from.first, from.second, from.float)
```

```arm64-def | The address of a pair that is further away, in `R27`.
def nearpair(v, Rn) {
	(if v < 0 { IMM[SUB] } else { IMM[ADD] }) | (if v < 0 { -v } else { v })<<10 | Rn<<5 | 27
}
```

```arm64-case 74 | A load of a pair, up to 4095 bytes away.
must to.first != to.second
word nearpair(from.off, from.base or 31)
word pair(1, 0, 27, to.first, to.second, to.float)
```

```arm64-case 76 | A store of a pair, up to 4095 bytes away.
must from.first != 27 && from.second != 27
word nearpair(to.off, to.base or 31)
word pair(0, 0, 27, from.first, from.second, from.float)
```

```arm64-case 75 | A load of a pair from anywhere. Here the lower part of the offset is added first.
must to.first != to.second
v = from.off
Rn = from.base or 31
must Rn != 27
if high(v, 0) >= 0 {
	h = high(v, 0)
	word IMM[ADD] | (v - h)<<10 | Rn<<5 | 27
	word IMM[ADD] | imm12(h) | 27<<5 | 27
} else {
	must op in [LDP, LDPW, FLDPQ, STP, STPW, FSTPQ]
	literal v, bytes(v)
	word nearby()
	word REG[ADD] | 1<<21 | 27<<16 | 3<<13 | Rn<<5 | 27
}
word pair(1, 0, 27, to.first, to.second, to.float)
```

```arm64-case 77 | A store of a pair to anywhere.
v = to.off
Rn = to.base or 31
must Rn != 27 && from.first != 27 && from.second != 27
if high(v, 0) >= 0 {
	h = high(v, 0)
	word IMM[ADD] | (v - h)<<10 | Rn<<5 | 27
	word IMM[ADD] | imm12(h) | 27<<5 | 27
} else {
	must op in [LDP, LDPW, FLDPQ, STP, STPW, FSTPQ]
	literal v, bytes(v)
	word nearby()
	word REG[ADD] | 1<<21 | 27<<16 | 3<<13 | Rn<<5 | 27
}
word pair(0, 0, 27, from.first, from.second, from.float)
```

```arm64-case 88 | A load of a pair from a symbol.
must to.first != to.second
word IMM[ADRP] | 27
word IMM[ADD] | 27<<5 | 27
word pair(1, 0, 27, to.first, to.second, to.float)
reloc ADDRARM64 8 from
```

```arm64-case 87 | A store of a pair to a symbol.
must from.first != 27 && from.second != 27
word IMM[ADRP] | 27
word IMM[ADD] | 27<<5 | 27
word pair(0, 0, 27, from.first, from.second, from.float)
reloc ADDRARM64 8 to
```

## Atomic instructions

```arm64-case 58 | A load with an order, or one that watches the address. A field that is not used is all ones.
if has(to.first) {
	must to.first != to.second && !to.float
	word REG | 31<<16 | to.second<<10 | from.base<<5 | to.first
} else {
	word REG | 31<<16 | 31<<10 | from.base<<5 | to
}
```

```arm64-case 59 | A store with an order, or one that says in `to2` whether it was done. That register has to be another than those it depends on.
a = from.first or from
if has(to2) {
	must to2 != a && (to.SP || to2 != to.base)
	must !has(from.second) || to2 != from.second && !from.float
}
word REG | (to2 or 31)<<16 | (from.second or 31)<<10 | to.base<<5 | a
```

```arm64-case 47 | An operation on memory that gives the old value.
must has(to.base)
word REG | from<<16 | to.base<<5 | to2
```

```arm64-case 106 | A comparison and exchange of two registers. Each pair starts at an even one.
must from.first & 1 == 0 && to2.first & 1 == 0
must from.second == from.first + 1 && to2.second == to2.first + 1
must !from.float && !to2.float
must has(to.base)
word REG | from.first<<16 | to.base<<5 | to2.first
```

## Branches

```arm64-case 5 | A jump or a call. To a symbol, the linker writes the distance.
if has(to.sym) {
	word IMM
	reloc CALLARM64 4 to
} else {
	word IMM | signed(to.dist>>2, 26)
}
```

```arm64-case 6 | A jump, a call or a return through a register. The relocation has no size: it tells the linker of the call, for the check of the stack.
word REG | (to.base or to)<<5
if op == BL {
	reloc CALLIND 0
}
```

```arm64-case 7 | A branch on the flags.
word IMM | signed(to.dist>>2, 19)<<5
```

```arm64-case 39 | A branch if a register is zero, or is not.
word IMM | signed(to.dist>>2, 19)<<5 | from
```

```arm64-case 40 | A branch by one bit of a register. The number of the bit stands in two places.
must 0 <= from && from < 64
word IMM | (from>>5)<<31 | (from & 31)<<19 | signed(to.dist>>2, 14)<<5 | reg
```

A branch of case 7, 39 or 40 to a label that is too far away is replaced before the words are written, so `signed` never refuses one. Three instructions take its place. The branch goes to the third, the second jumps over it, and the third is a `B` to the label:

```text | What becomes of `TBZ $1, R1, L`, if `L` is too far.
0   TBZ $1, R1, 8
4   B   12
8   B   L
12  what followed the TBZ
```

Too far is a distance of 32758 bytes or more in either direction for case 40, and of 1048566 or more for the others. That is 10 bytes less than the field could hold. The code grows by this, so other branches may become too long: the assembler lays out the function again until none is replaced.

## Floating point

```arm64-case 54 | Two operands, or a move.
if op in [FMOVS, FMOVD] {
	word REG | from<<5 | to
} else {
	word REG | from<<16 | (reg or to)<<5 | to
}
```

```arm64-case 29 | One operand, among it a move between the two kinds of registers.
if op in [FMOVS, FMOVD] {
	b = if op == FMOVD { 0x9e660000 } else { 0x1e260000 }
	word b | (if from.R { 1 } else { 0 })<<16 | from<<5 | to
} else {
	word REG | from<<5 | to
}
```

```arm64-case 55 | A constant that fits 8 bits.
word 0x1e201000 | (if op == FMOVD { 1 } else { 0 })<<22 | float8(from.bits)<<13 | to
```

```arm64-case 56 | A comparison, with a register or with 0.
if has(from.bits) {
	must from.bits &^ (1<<63) == 0
	word REG | 8 | reg<<5
} else {
	word REG | from<<16 | reg<<5
}
```

```arm64-case 57 | A comparison that depends on a condition.
must 0 <= to && to < 16
word REG | reg<<16 | from<<12 | from3<<5 | to
```

## Vectors: the same shape for all operands

`T` is an arrangement. An element is `1<<size` bytes long, and `Q` says whether the operation is on 16 bytes or on 8.

```arm64-def | The size field: that of the elements, or for floating point 0 for S and 1 for D.
def fsize(x) {
	must x == 2 || x == 3
	x - 2
}
```

```arm64-case 72 | Three operands of one arrangement. The logical ones work on bits: their size field is a part of the opcode.
must from.T == reg.T && from.T == to.T && from.T != D1 && from.T != Q1
s = if op in [VAND, VEOR, VBIC, VORN, VORR, VBIT, VBIF, VBSL] {
	onlybytes(from.size)
} else if op in [VFMLA, VFMLS, VFCMEQ, VFCMGE, VFCMGT, VFADD, VFSUB, VFMUL, VFDIV, VFMAX, VFMAXNM, VFMAXP, VFADDP, VFMIN, VFMINNM, VFMINP, VFMAXNMP, VFMINNMP] {
	fsize(from.size)
} else if op == VRAX1 {
	onlyd2(from.T)
} else {
	from.size
}
must !(from.T == D2 && op in [VSHADD, VSRHADD, VUHADD, VURHADD, VUMAX, VUMIN, VUMAXP, VUMINP, VMUL, VMLA, VMLS, VSMAX, VSMIN, VSMAXP, VSMINP])
word REG | from.Q<<30 | s<<22 | from<<16 | reg<<5 | to
```

```arm64-def | For the operations that have one arrangement only.
def onlybytes(x) {
	must x == 0
	0
}
def onlyd2(t) {
	must t == D2
	0
}
```

```arm64-case 83 | Two operands of one arrangement.
must from.T == to.T && from.T != D1 && from.T != Q1
must !(op in [VMOV, VRBIT, VCNT, VREV16, VNOT]) || from.size == 0
must !(op in [VREV32, VREV64]) || from.size < (if op == VREV32 { 2 } else { 3 })
must !(op in [VCLS, VCLZ]) || from.size != 3
s = if op in [VFABS, VFNEG, VFSQRT, VFRINTN, VFRINTP, VFRINTM, VFRINTZ, VFCVTZS, VFCVTZU, VSCVTF, VUCVTF] {
	fsize(from.size)
} else if op == VRBIT {
	1
} else {
	from.size
}
word REG | from.Q<<30 | s<<22 | (if op == VMOV { from } else { 0 })<<16 | from<<5 | to
```

```arm64-case 109 | A comparison with 0.
must if has(from.bits) { from.bits &^ (1<<63) == 0 } else { from == 0 }
must reg.T == to.T && reg.T != D1 && reg.T != Q1
s = if has(from.bits) { fsize(reg.size) } else { reg.size }
word IMM | reg.Q<<30 | s<<22 | reg<<5 | to
```

```arm64-case 85 | One result from all elements.
must from.T in [B8, B16, H4, H8, S4]
s = if op in [VFMAXV, VFMINV, VFMAXNMV, VFMINNMV] { fsize(from.size) } else { from.size }
word REG | from.Q<<30 | s<<22 | from<<5 | to
```

```arm64-case 89 | An addition of 64 bits in vector registers.
b = match op { VADD => 0x5ee08400, VSUB => 0x7ee08400 }
word b | from<<16 | (reg or to)<<5 | to
```

```arm64-case 86 | One byte for every element.
must to.T in [B8, B16] && 0 <= from && from < 256
word 0x0f00e400 | to.Q<<30 | from>>5<<16 | (from & 31)<<5 | to
```

## Vectors: elements

The place of an element is a field of 5 bits: a 1 whose position says the size, and the index above it.

```arm64-def | The field for the element `i` of the size `s`.
def element(i, s) {
	must 0 <= i && i < 16>>s
	(2*i + 1)<<s
}
```

```arm64-case 73 | An element into a general register.
word 0x0e003c00 | (if from.size == 3 { 1 } else { 0 })<<30 | element(from.i, from.size)<<16 | from<<5 | to
```

```arm64-case 78 | A general register into an element.
word 0x4e001c00 | element(to.i, to.size)<<16 | from<<5 | to
```

```arm64-case 92 | An element into an element.
must from.size == to.size && 0 <= from.i && from.i < 16>>from.size
word 0x6e000400 | element(to.i, to.size)<<16 | from.i<<from.size<<11 | from<<5 | to
```

```arm64-case 80 | An element into a whole register, the rest of which becomes 0.
word 0x5e000400 | element(from.i, from.size)<<16 | from<<5 | to
```

```arm64-case 79 | An element into every element.
must to.T != D1 && to.T != Q1 && from.size == to.size
word 0x0e000400 | to.Q<<30 | element(from.i, to.size)<<16 | from<<5 | to
```

```arm64-case 82 | A general register into every element.
must to.T != D1 && to.T != Q1
word 0x0e000c00 | to.Q<<30 | element(0, to.size)<<16 | from<<5 | to
```

## Vectors: shapes that differ

```arm64-case 93 | The elements of the result are twice as long. The opcodes that end in 2 read the upper half of their operands.
q = if op in [VPMULL2, VSMLAL2, VSMLSL2, VSMULL2, VUMLAL2, VUMLSL2, VUMULL2] { 1 } else { 0 }
must from.T == reg.T && from.Q == q && to.Q == 1 && to.size == from.size + 1
must if op in [VPMULL, VPMULL2] { from.size in [0, 3] } else { from.size < 3 }
word REG | q<<30 | from.size<<22 | from<<16 | reg<<5 | to
```

```arm64-case 105 | One operand has the elements of the result, and one those of half the size.
q = if op == VUADDW2 { 1 } else { 0 }
must reg.T == to.T && from.Q == q && to.Q == 1 && to.size == from.size + 1 && from.size < 3
word REG | q<<30 | from.size<<22 | from<<16 | reg<<5 | to
```

```arm64-case 102 | A shift to the left into elements twice as long, or no shift.
q = if op in [VUXTL2, VSXTL2, VUSHLL2, VSSHLL2, VFCVTL2] { 1 } else { 0 }
Rn = reg or from
if op in [VFCVTL, VFCVTL2] {
	must from.size == 2 && from.Q == q && to.T == D2
	word IMM | q<<30 | Rn<<5 | to
} else {
	Q = reg.Q or from.Q
	s = reg.size or from.size
	n = if has(reg) { from } else { 0 }
	must Q == q && to.Q == 1 && to.size == s + 1 && s < 3
	must 0 <= n && n < 8<<s
	word IMM | q<<30 | (8<<s | n)<<16 | Rn<<5 | to
}
```

```arm64-case 95 | A shift by a constant, or a narrowing. The field for the shift is the length of an element and the shift, added for a shift to the left and subtracted from twice the length for one to the right.
narrow = op in [VSHRN, VSHRN2, VXTN, VXTN2, VSQXTN, VSQXTN2, VSQXTUN, VSQXTUN2, VUQXTN, VUQXTN2, VFCVTN, VFCVTN2]
Rn = reg or from
T = reg.T or from.T
must to.T != D1 && to.T != Q1
if narrow {
	q = if op in [VSHRN2, VXTN2, VSQXTN2, VSQXTUN2, VUQXTN2, VFCVTN2] { 1 } else { 0 }
	must to.Q == q && (reg.Q or from.Q) == 1 && (reg.size or from.size) == to.size + 1 && to.size < 3
} else {
	must T == to.T
}
bits = 8<<to.size
if op in [VFCVTN, VFCVTN2] {
	must to.size == 2
	word IMM | to.Q<<30 | Rn<<5 | to
} else if !has(reg) {
	word IMM | to.Q<<30 | to.size<<22 | Rn<<5 | to
} else if op in [VSHL, VSLI, VSQSHL, VUQSHL] {
	must 0 <= from && from < bits
	word IMM | to.Q<<30 | (bits + from & 127)<<16 | Rn<<5 | to
} else {
	must 1 <= from && from <= bits
	word IMM | to.Q<<30 | (2*bits - from)<<16 | Rn<<5 | to
}
```

```arm64-case 94 | A piece of two vectors, from the byte `from` on.
must from3.T == reg.T && from3.T == to.T && to.size == 0
must 0 <= from && from < 8<<to.Q
word IMM | to.Q<<30 | reg<<16 | from<<11 | from3<<5 | to
```

```arm64-case 100 | A look-up of bytes in a table of one to four registers.
must from.T == to.T && to.size == 0 && from3.Q == 1 && from3.size == 0
word 0x0e000000 | to.Q<<30 | from<<16 | (from3.count - 1)<<13 | (if op == VTBX { 1 } else { 0 })<<12 | from3.first<<5 | to
```

## Vectors: loads and stores

```arm64-def | The kind of load: how many registers, and whether their elements are interleaved. `n`, `Q` and `z` are of the list. One element of 64 bits in each register cannot be interleaved.
def lanes(n, Q, z) {
	must match op {
		VLD1, VST1 => true
		VLD1R => n == 1
		VLD2, VST2 => n == 2 && !(Q == 0 && z == 3)
		VLD3, VST3 => n == 3 && !(Q == 0 && z == 3)
		VLD4, VST4 => n == 4 && !(Q == 0 && z == 3)
		VLD2R => n == 2
		VLD3R => n == 3
		VLD4R => n == 4
	}
	match op {
		VLD1, VST1 => match n { 1 => 7, 2 => 10, 3 => 6, 4 => 2 }
		VLD1R, VLD2R => 12
		VLD3R, VLD4R => 14
		VLD2, VST2 => 8
		VLD3, VST3 => 4
		VLD4, VST4 => 0
	}
}
```

```arm64-def | After a load with `.P` the base moves by a register, as it is, or by exactly the bytes that were loaded: then the field is 31. The offset may be left out, and is the same: `VLD1.P (R0), [V1.B16]`.
def moved(index, how, by, off, n, Q, z) {
	many = if op in [VLD1R, VLD2R, VLD3R, VLD4R] { n<<z } else { n * (8<<Q) }
	must if has(index) { !has(how) && by == 0 } else { off == many || off == 0 }
	1<<23 | (index or 31)<<16
}
```

```arm64-case 81 | Loads of whole registers.
word REG | (if post { moved(from.index, from.option, from.amount, from.off, to.count, to.Q, to.size) } else { 0 }) | to.Q<<30 | lanes(to.count, to.Q, to.size)<<12 | to.size<<10 | from.base<<5 | to.first
```

```arm64-case 84 | Stores of whole registers.
word 0x0c000000 | (if post { moved(to.index, to.option, to.amount, to.off, from.count, from.Q, from.size) } else { 0 }) | from.Q<<30 | lanes(from.count, from.Q, from.size)<<12 | from.size<<10 | to.base<<5 | from.first
```

```arm64-def | One element: its place in the register, in bytes, is spread over Q, S and size, and above them stands the kind.
def one(i, z) {
	must 0 <= i && i < 16>>z
	p = i<<z
	k = match z { 0 => 0, 1 => 2, 2 => 4, 3 => 4 }
	(p>>3)<<30 | k<<13 | (p>>2 & 1)<<12 | (if z == 3 { 1 } else { p & 3 })<<10
}
```

```arm64-case 97 | A load of one element.
if post {
	must if has(from.index) { !has(from.option) && from.amount == 0 } else { from.off == 1<<to.size }
	word 0x0dc00000 | (from.index or 31)<<16 | one(to.i, to.size) | from.base<<5 | to
} else {
	must from.off == 0
	word 0x0d400000 | one(to.i, to.size) | from.base<<5 | to
}
```

```arm64-case 96 | A store of one element.
if post {
	must if has(to.index) { !has(to.option) && to.amount == 0 } else { to.off == 1<<from.size }
	word 0x0d800000 | (to.index or 31)<<16 | one(from.i, from.size) | to.base<<5 | from
} else {
	must to.off == 0
	word 0x0d000000 | one(from.i, from.size) | to.base<<5 | from
}
```

## Cryptography

```arm64-case 26 | One operand. The arrangement may be left out.
T = match op {
	AESD, AESE, AESIMC, AESMC => B16
	SHA1SU1, SHA256SU0 => S4
	SHA512SU0 => D2
	SHA1H => Q1
}
must !has(from.T) || op != SHA1H && from.T == T && to.T == T
word REG | from<<5 | to
```

```arm64-case 49 | Two operands. The arrangement of the first may be left out.
T = if op in [SHA512H, SHA512H2] { D2 } else { S4 }
must !has(from.T) || from.T == T
word REG | from<<16 | reg<<5 | to
```

```arm64-case 63 | Two operands with an arrangement.
T = if op == SHA512SU1 { D2 } else { S4 }
must from.T == T && reg.T == T && to.T == T
word REG | from<<16 | reg<<5 | to
```

```arm64-case 103 | Three operands.
must from.T == B16 && reg.T == B16 && from3.T == B16 && to.T == B16
word REG | reg<<16 | from<<10 | from3<<5 | to
```

```arm64-case 104 | An exclusive or that is turned to the right.
must reg.T == D2 && from3.T == D2 && to.T == D2 && 0 <= from && from < 64
word IMM | reg<<16 | from<<10 | from3<<5 | to
```

## The system

```arm64-case 35 | A system register into a general one. Its number is 15 bits, in their place: [system registers](arm64-system.md).
must from.readable
word REG[MRS] | from | to
```

```arm64-case 36 | A general register into a system register.
must to.writable
word REG[MSR] | to | from
```

```arm64-case 37 | A constant into a field of the state of the processor. `$0` is not among them: it is written as `ZR`, and takes case 36.
must 0 <= from && from < 16
f = match to.name {
	SPSel => 5<<5
	DIT => 3<<16 | 2<<5
	DAIFSet => 3<<16 | 6<<5
	DAIFClr => 3<<16 | 7<<5
}
word IMM[MSR] | f | from<<8
```

```arm64-case 10 | A call of the system, or a stop, with a number of 16 bits.
must 0 <= (from or 0) && (from or 0) < 1<<16
word IMM | (from or 0)<<5
```

```arm64-case 41 | No operand.
word IMM
```

```arm64-case 38 | `CLREX`.
must 0 <= (to or 15) && (to or 15) < 16
word IMM | (to or 15)<<8
```

```arm64-case 51 | A barrier.
must 0 <= from && from < 16
word IMM | from<<8
```

```arm64-case 52 | A hint.
must 0 <= from && from < 128
word IMM | from<<5
```

```arm64-case 50 | Any system instruction, by its number, with its bits in their place.
must from &^ 0x7ffe0 == 0
word IMM | from | (to or 31)
```

```arm64-case 107 | An operation on the caches or the tables of addresses, by its name: [the names](arm64-system.md#operations-by-name). `NEEDS` says whether one has a register.
must SYSOP[from]>>12 & 15 == (if op == TLBI { 8 } else { 7 })
must has(to) == NEEDS[from]
word IMM | SYSOP[from] | (to or 31)
```

```arm64-case 108 | A place that indirect branches may go to.
word IMM[NOOP] | 32<<5 | (match from { C => 1, J => 2, JC => 3 })<<6
```

## Two programs

`bitmask` looks for the pattern by trying them all. [The chapter](../arm64enc/layout.md#patterns-of-bits) has a faster way, with the same result. `load` is [the six lines](../arm64enc/layout.md#any-constant) that the chapter explains. It is not asked for 0 or -1.

{{code docs/internals/gen/arm64operands.gl arm64operandsBitmask}}

{{code docs/internals/gen/arm64operands.gl arm64operandsLoad}}
