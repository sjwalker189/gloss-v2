title: arm64: the word of an instruction
tab: arm64 encoding
chapter: 5.11
place: 1
need: Required for arm64. Vectors, cryptography and most system instructions can wait: the end of the page has the least set.
search: How the Gloss assembler turns one arm64 instruction into its words of 32 bits: the base word, the fields for registers, constants, shifts, conditions, offsets and elements, and the sequences of several instructions. It follows the function area word by word.

{{dump asm area :: 0010 :: 0018 | 21 08 60 1e | Three instructions of `area`: the offset, the bytes in hexadecimal, the line of the source and the instruction.}}

Every instruction of arm64 is a word of 32 bits. It has to say what is done, and to which registers, and a register alone takes 5 bits. So the word is cut into fields, and nearly every kind of instruction cuts it in its own way. The assembler of the tree knows more than 600 opcodes. If each had code of its own, that code would be long, and most of it would say the same thing again.

This page is about one instruction and its words. [The next page](layout.md) is about what an instruction cannot know alone: how far a branch goes, where a large constant stands, and what is left for the linker.

## What comes in

Four things have been done when the encoder starts. Each has a chapter of its own, and a sentence is enough here.

- The function is a list of instructions. Each is a record with an opcode, perhaps the suffix `.P` or `.W`, and [five places for operands](../ref/arm64.md#the-five-places): `from`, `reg`, `from3`, `to` and `to2` ([[5.1]]).
- The instructions that open and close the [[frame]], and that check the stack, are in the list like any others, and a `RET` is a plain jump through a register ([[5.8]]). The size of the frame is known.
- A few operands have been rewritten: `$0` is `ZR` in most moves, and a floating-point constant is a [[symbol]] in memory unless it fits 8 bits. [The reference page](../ref/arm64.md#the-five-places) has the list.
- Each instruction has its **row**: the first line of a table that has its opcode and takes the classes of its [[operands]] ([[5.10]], and [how a row is found](../ref/arm64.md#how-a-row-is-found)). The row names the **case**, which is a formula, and a size in bytes.

The classes come before everything here, because they decide the size of an instruction and so the place of all that follow it. If you have not written that stage yet, write it first, with the four rules that are easy to miss: a constant of a 32-bit instruction [is cut to 32 bits](../ref/arm64.md#the-class-of-a-constant) before it is classed, one of 64 bits that fits nothing smaller is classed by the number of moves that load it, so is one beside `ZR` where the short form has `RSP`, and the offset of a named place is counted from `RSP`, with [the size of the frame](../ref/arm64-cases.md#places-in-the-frame) in it.

Out come one to five words, at most one [[relocation]], and at most one constant that has to stand somewhere near. Bytes are written with the lowest first, so the word `1e600821` stands in memory as `21 08 60 1e`.

## A base word and fields

This is one word of `area`, cut into its fields:

```bits 32 1e610800 | `FMULD F1, F0, F0`, the instruction at 20. In ARM's syntax it is `fmul d0, d0, d1`.
31-24 = 00011110
23-22 ftype = 01 : the operands are `f64`
21 = 1
20-16 Rm = 00001 : `from`, which is F1
15-10 = 000010 : multiply
9-5 Rn = 00000 : `reg`, which is F0
4-0 Rd = 00000 : `to`, F0
```

`FDIVD` has the same fields, and `000110` for the multiplication's `000010`. `FMULS` has `00` for the type. So there is one formula: the operands are shifted to their places, and what differs is a constant. That constant is the **base word** of the opcode: the word with zeros in all the fields that the operands fill.

```pseudo | Case 54, for all operations of floating point with two operands.
word = REG | from<<16
           | (reg or to)<<5 | to
```

An operand's name alone stands for the number of its register, and `reg or to` is `to` if there is no `reg`. `<<` binds tighter than `|`. `REG` is a table from an opcode to its base word. `1e600800` stands there for `FMULD`, `1e601800` for `FDIVD`, `1e602800` for `FADDD`. An opcode may have up to three base words, because an instruction that takes a constant is another one for the machine than the instruction with registers of the same name:

- `REG`, for operands in registers,
- `IMM`, for a constant inside the word, and for branches,
- `MEM`, for a load. The word that stores is the same one with the bits 23 and 22 cleared, and for registers of 128 bits only bit 22.

[The table of opcodes](../ref/arm64-opcodes.md#the-opcodes) has all of them. In the source they are written as sums of small fields, such as `s64 | 0<<29 | 0x0b<<24`, over many functions. A table of finished words does the same.

## The encoder

With rows, cases and base words as data, what is left is short.

```pseudo | One instruction to words. out has the bytes of the function so far.
encode(p):
    f = the formula of the case of p's row
    run f with p's operands
        -- it gives words, and perhaps
        -- a relocation and a constant
    if a "must" of f is false:
        report p; go on with the next
    if it gave a relocation:
        add it, at the place len(out)
    for w in words:
        append w to out, lowest byte first
```

The formulas are all on [one page](../ref/arm64-cases.md), in a small language [that is explained there](../ref/arm64-cases.md#how-to-read-a-formula). You can write a program that reads that language, or copy each formula into the language you use. The site's check does the first, and compares the words with those of `glossasm`.

An error does not end the work. The assembler prints it and goes on, so that one run shows all of them, and writes no object at the end. The two that a person meets most are "illegal combination", when no row takes the operands, and a limit of a formula, such as "shift amount out of range".

After `encode` the number of words must be the size that the row promised, for the places of all later instructions were worked out from it. Test it in your own program, at every instruction. The assembler of the tree does not, and it broke the promise for years: `CMP $1, ZR` came to a row of three words and filled two. The third stayed 0, which is an instruction that stops the program. Nobody had written that line, so nobody had seen it. It is why [a constant beside `ZR`](../ref/arm64.md#the-class-of-a-constant) has a class of its own.

## Where the fields are

The machine's designers put the same thing into the same place where they could. These fields are worth knowing by heart, since every dump has them. The two instructions of a row differ in the field, in every bit of it, and in nothing else.

{{check arm64enc-fields}}
| Field | Bits | Holds | Between |
|---|---|---|---|
| Rd, Rt | 4-0 | the result; the register that is loaded or stored | `ADD R1, R2, R0`, `ADD R1, R2, ZR` |
| Rn | 9-5 | the first operand, `reg`; the base of an address | `ADD R1, R0, R3`, `ADD R1, ZR, R3` |
| Rm | 20-16 | the second operand, `from`; an index | `ADD R0, R1, R2`, `ADD ZR, R1, R2` |
| Ra | 14-10 | the third operand of `MADD` | `MADD R1, R0, R2, R3`, `MADD R1, ZR, R2, R3` |
| Rt2 | 14-10 | the second register of a pair | `LDP (R1), (R2, R0)`, `LDP (R1), (R2, ZR)` |
| sf | 31 | 64 bits or 32 | `ADDW R1, R2, R3`, `ADD R1, R2, R3` |
| op | 30 | subtract | `ADD R1, R2, R3`, `SUB R1, R2, R3` |
| S | 29 | set the flags | `ADD R1, R2, R3`, `ADDS R1, R2, R3` |
| shift | 23-22 | `<<`, `>>`, `->` or `@>` | `AND R1<<1, R2, R3`, `AND R1@>1, R2, R3` |
| option | 15-13 | how a register is widened | `ADD R1.UXTB, R2, R3`, `ADD R1.SXTX, R2, R3` |
| imm12 | 21-10 | a constant | `ADD $1, R1, R2`, `ADD $0xffe, R1, R2` |
| sh | 22 | the constant counts in units of 4096 | `ADD $1, R1, R2`, `ADD $0x1000, R1, R2` |
| imm16 | 20-5 | a constant of a move or a system call | `SVC $1`, `SVC $0xfffe` |
| hw | 22-21 | the quarter that the 16 bits go to | `MOVZ $1, R1`, `MOVZ $0x1000000000000, R1` |
| immr | 21-16 | a turn to the right | `UBFM $0, R1, $0, R2`, `UBFM $63, R1, $0, R2` |
| imms | 15-10 | the last bit of a field | `UBFM $0, R1, $0, R2`, `UBFM $0, R1, $63, R2` |
| cond | 15-12 | a [condition](../ref/arm64-cases.md#the-conditions) of a choice. A branch has it in 3-0 | `CSEL EQ, R1, R2, R3`, `CSEL NV, R1, R2, R3` |
| size | 31-30 | in a load: 1, 2, 4 or 8 bytes | `MOVBU (R1), R2`, `MOVD (R1), R2` |
| imm9 | 20-12 | an offset in bytes, with a sign | `MOVD.P 255(R1), R2`, `MOVD.P -256(R1), R2` |
| imm7 | 21-15 | the offset of a pair, with a sign | `LDP 504(R1), (R2, R3)`, `LDP -512(R1), (R2, R3)` |
| imm26 | 25-0 | the distance of `B` and `BL`, in words | `a: NOOP; B a`, `NOOP; a: B a` |
| imm19 | 23-5 | that of other branches, and to a constant | `a: NOOP; CBZ R1, a`, `NOOP; a: CBZ R1, a` |
| imm14 | 18-5 | that of `TBZ` and `TBNZ` | `a: NOOP; TBZ $1, R1, a`, `NOOP; a: TBZ $1, R1, a` |
| b5, b40 | 31, 23-19 | the bit that `TBZ` tests, in two parts | `TBZ $0, R1, 2(PC)`, `TBZ $63, R1, 2(PC)` |
| Q | 30 | a vector of 128 bits and not of 64 | `VADD V1.B8, V2.B8, V3.B8`, `VADD V1.B16, V2.B16, V3.B16` |
| size | 23-22 | in a vector operation: elements of 8 to 64 bits | `VADD V1.B16, V2.B16, V3.B16`, `VADD V1.D2, V2.D2, V3.D2` |

## Number 31 and operands that are left out

A register field has the values 0 to 31, and there are 31 general registers. The last number means one of two things: the **zero register**, `ZR`, which reads as 0 and forgets what is written, or the stack pointer, `RSP`. The *instruction* decides which, not the operand, and nothing in the word tells you that you were wrong.

| In the place of | Number 31 is |
|---|---|
| the base of an address | `RSP`. So `(ZR)` is refused, but not in a jump, where the number means `ZR` |
| Rd and Rn of an addition with a constant, or with an extended register | `RSP`. With the S bit, only Rn |
| Rd of `AND`, `ORR` and `EOR` with a constant, but not of `ANDS` | `RSP` |
| any other | `ZR` |

So `ADD R1, RSP, R2` cannot be the ordinary addition of registers: that one would add to zero. The row of the table for `RSP` leads to another case, [[arm64enc-case:27]], whose word has bit 21 set and a widening of `R1` that changes nothing. A move to or from `RSP` is an `ADD` of 0 for the same reason, where any other move between registers is an `ORR` with `ZR`:

{{check arm64enc-words}}
| Instruction | Words | |
|---|---|---|
| `ADD R1, R3, R2` | `8b010062` | the ordinary addition |
| `ADD R1, RSP, R2` | `8b2163e2` | the one with an extended register |
| `MOVD R1, R2` | `aa0103e2` | `ORR R1, ZR, R2` |
| `MOVD RSP, R2` | `910003e2` | `ADD $0, RSP, R2` |

An operand that is not written has a value all the same, and which one depends on its place:

- No `reg`: it is the register of the result. `ADD R1, R2` is `ADD R1, R2, R2`.
- No `to`, in a comparison: the result goes to number 31, `ZR`. `CMP R1, R2` is a `SUBS` whose result is forgotten.
- No base in an address: the address is that of a named place in the frame, and the base is `RSP`.

The formulas write this as `reg or to` and `to or 31`. The order matters where both are missing: `Rd = to or 31` comes first, and then `Rn = reg or Rd`.

## Shifts are moves of a field

There is no instruction that shifts by a constant. There is one, `UBFM`, that moves a field of bits, and the shifts are special cases of it. It has two numbers, `immr` and `imms`. If `imms` is at least `immr`, it takes the bits `immr` to `imms` of the source and puts them at the bottom of the result. If not, it takes the lowest `imms + 1` bits and puts them so that they begin at the bit `width - immr`. The rest of the result is 0. `SBFM` fills the bits above the field with copies of its highest, and `BFM` leaves the rest of the result as it was.

For `LSL $n` the lowest `width - n` bits have to begin at `n`. That is the second form, with `immr = width - n` and `imms = width - n - 1`. For `n = 0` the first number would be 64, which has no room. It is taken modulo the width, and becomes the first form, with all bits.

```pseudo | immr and imms of everything that is made of these moves. w is the width, 64 or 32.
LSL $n        (w - n) % w     w - 1 - n
LSR $n, ASR   n               w - 1
UBFX $b, $k   b               b + k - 1
UBFIZ $b, $k  (w - b) % w     k - 1
MOVBU, MOVB   0               7
MOVHU, MOVH   0               15
MOVW          0               31
```

`ASR`, `MOVB`, `MOVH`, `MOVW` and the names that begin with `S` use `SBFM`, and `BFI` and `BFXIL` use `BFM`. `MOVWU` between registers is none of them: every instruction on 32 bits clears the upper half of its result, so it is a 32-bit `ORR`. `ROR $n` is `EXTR`, which cuts `width` bits out of two registers side by side, with the same register twice.

The first instruction of `area` is such a move. `MOVBU R0, R0` clears all but the lowest byte of the tag: `d3400000 | 7<<10` is `d3401c00`.

## Loads and stores

A load has four forms of address, and the bits 24, 21, 11 and 10 tell them apart.

| Form | Bits | The offset |
|---|---|---|
| scaled | 24 = 1 | 12 bits, from 0 up, in units of what is loaded |
| unscaled | 24 = 0, 21 = 0, 11-10 = 00 | 9 bits with a sign, in bytes |
| `.P` and `.W` | 24 = 0, 21 = 0, 11-10 = 01 and 11 | 9 bits with a sign, in bytes. The base is changed after the load, or before it |
| index | 24 = 0, 21 = 1, 11-10 = 10 | a register, perhaps widened, and shifted by the size or not at all |

An offset such as 8 fits the first form and the second. The formula has to choose, and always takes the scaled form if the offset is not negative and is a multiple of the size:

```pseudo | A load or store with an offset. z is the size as a power of two: bits 31-30 of the word, or 4 for FMOVQ.
if v < 0 or v % (1<<z) != 0:
    must -256 <= v < 256
    word = MEM | (v & 511)<<12
               | Rn<<5 | Rt
else:
    word = MEM | 1<<24 | (v>>z)<<10
               | Rn<<5 | Rt
```

{{check arm64enc-words}}
| Instruction | Words | |
|---|---|---|
| `MOVD 8(R1), R2` | `f9400422` | one unit of 8 bytes |
| `MOVD 1(R1), R2` | `f8401022` | not a multiple of 8 |
| `MOVD -8(R1), R2` | `f85f8022` | negative |
| `MOVD R2, -8(R1)` | `f81f8022` | the store: bit 22 is 0 |
| `MOVD.P 8(R1), R2` | `f8408422` | then `R1` is 8 more |
| `MOVD.W 8(R1), R2` | `f8408c22` | the 8 is added first |
| `MOVD (R1)(R3<<3), R2` | `f8637822` | bit 12 says "shifted" |
| `MOVW (R1), R2` | `b9800022` | with its sign: bits 23-22 are 10 |
| `MOVWU (R1), R2` | `b9400022` | with zeros: 01 |

An offset that fits neither has other rows, with cases that take two or three instructions. They are on [the next page](layout.md#offsets-that-are-too-large).

A pair, `LDP` or `STP`, has 7 bits for the offset, with a sign and in units of one register. The way the base changes stands elsewhere, in the bits 24 and 23: 01 for `.P`, 11 for `.W`, and 10 if it does not.

The machine does not say what happens if `LDP` loads one register twice, or if a load with `.P` or `.W` also loads its own base. The words exist. The formulas refuse them, because what a processor does with them may differ from one to the next.

## Conditions

A condition is 4 bits, and its lowest bit turns it over: 0 is equal, 1 is not equal. `CSEL` chooses between two registers. `CSET EQ, R0`, which writes 1 or 0, has no word of its own. It is `CSINC` with `ZR` twice, which gives `ZR` if the condition holds, and `ZR + 1` if not. So the condition has to be turned over, by `^ 1`: `CSET EQ` holds the number of `NE`. `CSETM`, `CINC`, `CINV` and `CNEG` are made in the same way ([[arm64enc-case:18]]).

This is also why `CSET AL` is refused. "Always" turned over is `NV`, and that means "always" too.

The branches on a condition have it in the bits 3 to 0. `BNE` is the base word `54000001`: the condition is a part of it, and each such opcode has its own.

## Floating point and vectors

The registers `F0` to `F31` and `V0` to `V31` are the same 32 registers under two names. An `F` operand is one number, and the field `ftype` in the bits 23 and 22 gives its size, 00 for `f32` and 01 for `f64`. It is a part of the base word, because `FMULS` and `FMULD` are two opcodes.

A `V` operand is written with an **arrangement**: `V1.S4` is four elements of 32 bits. The opcode `VADD` is one for all of them, so here the size is an operand. It gives two fields: `Q` is 1 if all 128 bits are used, and `size` is the size of the element, 0 for `B` to 3 for `D`. For floating point only `S` and `D` exist, and `size` is one bit, 0 or 1. The logical operations do not have elements at all. They are written with `B8` or `B16`, and their size field is a part of the base word.

Three shapes are less regular:

- **One element**, `V1.S[3]`, is a field of 5 bits that holds the size and the index together. The lowest 1 says the size, and the index stands above it: `(2*3 + 1)<<2` is `11100`. With `B` elements the 1 is at the bottom and 4 bits are left for the index, with `D` it is the fourth and leaves 1.
- **A shift by a constant** holds the size and the shift in one number in the same way. For elements of `b` bits a shift to the left by `n` is `b + n`, and one to the right is `2*b - n`.
- **A list**, `[V1.B16, V2.B16]`, has only its first register in the word. The number of registers is a part of the opcode field, with values that follow no rule: 7 for one, 10 for two, 6 for three, 2 for four.

The formulas for them are under [elements](../ref/arm64-cases.md#vectors-elements), [shapes that differ](../ref/arm64-cases.md#vectors-shapes-that-differ) and [loads and stores](../ref/arm64-cases.md#vectors-loads-and-stores).

A constant for `FMOVD` fits the word if it is one of 256 numbers: a sixteenth of 16 to 31, times a power of two from 1/8 to 16, with either sign. The 8 bits go to 20-13. `main` has three of them, 1.0, 3.0 and 4.0. The 3.14 of `area` is none, and is loaded from memory.

## Several instructions for one

arm64 has no instruction that loads from a symbol, or that adds a constant such as `0x123456`. The assembler's language has them all the same, and gives a short sequence. Where the sequence needs a register to hold something in between, it is `R27`. Compiled code never has a value there, and a person who writes assembly has to know that the instruction may destroy it.

```arm64enc-list | One line of the source, one to three instructions.
MOVD ·x(SB), R1 -- the page of the symbol, and a load from its place there
MOVD $·x(SB), R1 -- the same with an addition. It needs no other register than `R1`
ADD $0x123456, R1, R2 -- twice 12 bits
ADD $0x123456789, R1, R2 -- three moves into `R27`, then the addition
REM R1, R2, R3 -- a division, a multiplication and a subtraction
RET
```

The formula checks that `R27` is not also an operand that is still needed: `ADD $0x123456789, R27, R1` is refused. The rows that use several instructions but not `R27` have a mark, `NOTUSETMP`. It is needed [when a signal stops the program](layout.md#where-the-program-may-be-stopped) in the middle of a sequence.

## All of area

Here is the function `area` with everything that this page has explained. The base word is what the opcode gives, and the difference between it and the word is what the operands give.

{{arm64enc-function area | `area` for linux/arm64. The number of a case leads to its formula. The numbers in `CBNZW`, `JMP` and `BNE` are offsets in the function.}}

Four of them by hand:

- `CBNZW R0, 28` stands at 4. The distance is 24 bytes, 6 words: `35000000 | 6<<5 | 0` is `350000c0`.
- `FMULD F0, F1, F1`: `1e600800 | 0<<16 | 1<<5 | 1` is `1e600821`.
- `FMOVD $f64.40091eb851eb851f(SB), F1` loads 3.14 from its symbol. The first word is `ADRP` into `R27`, with zeros where the linker will put the page. The second is the load, `fc400000 | 1<<24 | 27<<5 | 1`, also with an offset of 0. A relocation of 8 bytes at the offset 8 names the symbol, and the linker fills both words.
- `RET (R30)`: `d65f0000 | 30<<5` is `d65f03c0`.

`CMPW $1, R0` has no `to`, so the result goes to number 31, and `reg` is `R0`: `71000000 | 1<<10 | 0<<5 | 31`. And `FMOVD ZR, F0` moves the bits of a general register, the zero register, because 0.0 is not among the 256 numbers.

## Why a table of cases

This form is older than the machine. The assembler comes from Go's, and that from the loaders of Plan 9, where a row held classes of operands and a number, and one large switch had the code for each number. The numbers have no meaning. Cases were added over many years, each with the next number that was free.

The other way is to describe every instruction as data, with its fixed bits and its fields, and have one small program that fills them in. The tree has that too, for [the scalable vectors](../ref/arm64-vectors.md), whose tables are made from ARM's own description ([[5.12]]). It suits instructions that map one to one to the machine's. The cases can do more: choose between two forms by a value, and write several instructions.

What goes wrong most, in either way, is silent. A register in the wrong field, a missing scale or `RSP` for `ZR` gives a valid word that does something else. The assembler of the tree itself took most of [what it refuses now](../ref/arm64.md#what-is-refused) for years, and wrote something else. So the words have to be compared with those of a program that shares no code with yours.

## What it costs

An instruction costs a look at its row and a few shifts. The row is found once and its number kept in the instruction, for it is asked for several times: when the size is needed, when a constant may be needed, when a branch may not reach, and when the words are written. Without that, finding rows would be most of the work.

## The least set

Not every case is needed to run compiled programs. The cases in this table were counted once, on 26 December 2026, over all functions of the tree for linux/arm64 and darwin/arm64, 102,847 of them. Each case stands in the first row that it belongs to.

{{check arm64enc-used}}
| Used by | Cases |
|---|---|
| functions that the compiler made | 1, 2, 3, 4, 5, 6, 7, 8, 9, 12, 13, 15, 16, 17, 18, 20, 21, 22, 23, 24, 25, 27, 29, 30, 31, 32, 39, 40, 43, 44, 45, 46, 47, 48, 51, 52, 53, 54, 55, 56, 58, 59, 62, 64, 65, 66, 67, 68, 74, 75, 76, 77, 83, 85, 87, 88, 91, 98, 99 |
| only assembly: the runtime, cryptography, copying and searching | 10, 14, 19, 26, 35, 36, 37, 49, 63, 69, 72, 73, 78, 81, 82, 84, 89, 90, 93, 94, 95, 97, 100, 107 |
| nothing in the tree | 0, 11, 28, 33, 34, 38, 41, 42, 50, 57, 60, 61, 70, 71, 79, 80, 86, 92, 96, 102, 103, 104, 105, 106, 108, 109, 110 |

Even the first row can be cut down. Cases 6, 5, 7, 39 and 2 with the cases for registers (1, 24, 9, 15), one load and one store (21, 20), an address (68), a load from a symbol (65) and constants made of moves (12, 32) are enough for a small program. Everything else can be refused, loudly, and added when a program asks for it. What is left out costs speed and not function, as long as the compiler does not ask for it: without case 53, for example, it has to load every mask into a register.

The second row is needed to assemble the runtime as it is. [[The smallest runtime => 7.10]] needs little of it: 10 is the call of the system, 35 and 36 read and write system registers, among them the one that belongs to the thread, and 90 is a stop.

## Testing yours

The formulas are easy to test one by one, and the test has to be done by comparison.

1. **Every row.** [The table of rows](../ref/arm64.md#the-rows) has an example of each with its words. Assemble the examples and compare. Then do the same with the examples of [every opcode](../ref/arm64-opcodes.md#the-opcodes), which finds wrong base words.
2. **Every refusal.** The instructions under [what is refused](../ref/arm64.md#what-is-refused) must give no words.
3. **Every bit of every field.** For each row try the registers 0, 1, 15, 30 and 31, and constants at the limits and one beyond them. A field that is one bit too short is found by nothing else.
4. **Real code**, function by function. `glossasm` and `glossc` print the instructions of a function with their offsets, and below them the bytes and the relocations:

```run
GLOSS_OS=linux GLOSS_ARCH=arm64 gloss build -a -o /dev/null -gcflags=-S main.gl 2>&1 | grep -A 60 'main.area STEXT' | grep -m 1 'rel '
```

```output
	rel 8+8 t=R_ARM64_PCREL_LDST64 $f64.40091eb851eb851f+0
```

For a file of assembly in the tree it is `$T/glossasm -p main -I pkg/include -S -o x.o x.s`, with `GLOSS_ARCH=arm64`. If ARM's own names help you more than Gloss's, `objdump -d` of LLVM reads the words back.

A program written from these pages and the reference made the same bytes as the compiler and the assembler for every one of those 102,847 functions. The site's check does it again for the functions of one package.
