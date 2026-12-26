title: How a listing is printed
tab: The -S listing
chapter: 5.1
place: 3
need: Not needed to compile, but the best test there is of all that comes before. Write it early.
search: The exact form of what the Gloss compiler prints with -S - the head of a symbol, instructions with offset and position, every kind of operand, attributes, bytes and relocations - for arm64 and amd64, so that a listing of your own can be compared with the compiler's text for text.

{{dump listing area | main.area STEXT, MOVBU, rel 8+8 | The listing of `area`: a head, a line for each instruction, the bytes, and a relocation.}}

You have a code generator, and no assembler yet. Or an assembler, and no linker. In both cases the only thing to look at is a list in memory. Printed in the same form as the compiler's, it can be compared with a program that is known to be right, for every function of the library, by `diff`. For that the form has to be the same to the last blank. This page has it.

`$` stands at the beginning of many lines below as a part of the text, and *tab* for the byte 9.

## The head

A symbol begins with a line without a tab. Its parts are, with one blank between two of them:

1. the name. With `-S=2` or more, `<0>` or `<1>` follows directly, the number of the calling convention, and with `-S=3` or more also `<idx P S>` behind it, with `pkgIdx` and `symIdx`;
2. the [kind](../ref/symbol-kinds.md#kinds-in-an-object), if it has one;
3. those of these words that are true, in this order: `static`, `dupok`, `cfunc`, `nosplit` for [the attributes](symbols.md#attributes) of these names, `topframe`, and `asm` for a function from the assembler;
4. `size=N`, in decimal, and `align=0xN`, in hexadecimal;
5. for a function `args=0xN`, `locals=0xN` and `funcid=0xN`, and `leaf`, if it has the attribute.

`args` and `locals` are numbers of 32 bits with a sign, and are printed as 64 bits without one. A function in assembly that does not say how many arguments it has gets the number -2147483648, and the listing has `args=0xffffffff80000000`. No other number here has zeros in front.

## An instruction

```text
	0x0004 00004 (main.gl:11)	CBNZW	R0, 28
```

This is a tab, `pc` in hexadecimal with at least four digits after the `0x`, a blank, `pc` in decimal with at least five digits, a blank, the position in parentheses, a tab, and the instruction.

The position is the name of the file, a colon and the line, without a column. If it is not known, it is `<unknown line number>`. For code that has been inlined there are two answers, and `-S` prints the innermost one, the line where the code is written. `-S=2` and more print the outermost, the line of the call in this function.

The instruction is its opcode, [the suffix](#suffixes) if there is one, a tab, and the operands with `, ` between them. Without operands there is no tab. The order is

```pseudo | The operands of an instruction p.
from of p, if it has a kind
reg of p, if it is not 0
those of restArgs that are read, in
        their order
if p is TEXT:
    the words for the attributes of its
            symbol, if there are any
to of p, if it has a kind
regTo2 of p, if it is not 0
those of restArgs that are written
```

**The words of `TEXT`** are joined by `|`. They stand in this order: `DUPOK`, `CFUNC`, `NOSPLIT`, `LEAF`, `REFLECTMETHOD`, `LOCAL`, `WRAPPER`, `NEEDCTXT`, `NOFRAME`, `STATIC`, `ABIWRAPPER`, `PKGINIT`, `LINKNAME`, `LINKNAMESTD`, `ABIInternal`, `TOPFRAME`. It is not quite the order of the bits. The two attributes without a word would give `UnknownAttribute(N)`, with N the sum of their bits, between `ABIInternal` and `TOPFRAME`. So would a number of the convention other than 0 and 1, which stands in the bits from 21 on; it does not occur.

## An operand

```pseudo | place(a): what a MEM, an ADDR, an INDIR or a CONST has in it. A register is printed by its name.
off <- offset in decimal
if name is NONE:
    if reg is 0: return off
    if offset is 0: off <- empty
    return off, "(", reg, ")"
if offset is 0: off <- empty
if offset is more than 0:
    put "+" before off
base <- reg; if that is 0:
    SP for AUTO, FP for PARAM, else SB
s <- the name of sym, or empty
if name is STATIC: append "<>" to s
append off to s
if name is GOTREF: append "@GOT" to s
return s, "(", base, ")"
```

A negative offset has its own `-`. With the kind in front of it, this is the whole, for operands whose fields [that must be empty](instructions.md#the-operand) are:

| Kind | Printed as |
| --- | --- |
| `MEM` | place(a). If `index` is not 0, then `(INDEX)`, or `(INDEX*SCALE)` if `scale` is not 0 |
| `ADDR` | `$` and place(a). The index is not printed |
| `INDIR` | `*` and place(a) |
| `CONST` | `$` and place(a) |
| `FCONST` | `$(`, [the number](#numbers-of-floating-point), `)` |
| `SCONST` | `$` and the text in quotes, [with escapes](#texts) |
| `REG` | the name of the register, from [the table of its numbers](instructions.md#numbers-of-registers). On arm64 a part of a vector is followed by `[INDEX]`. On amd64, if `offset` is not 0, `$OFFSET,` stands before it, without a blank |
| `BRANCH` | the name of `sym` and `(SB)`, if there is one. Else the `pc` of the instruction that it leads to, in decimal. Else `OFFSET(PC)` |
| `TEXTSIZE` | `$LOCALS-ARGS`, or only `$LOCALS` if the size of the arguments is -2147483648 |
| `SHIFT` | the name of the register, so that 28 is `g` and 31 is `ZR`, the sort of shift, and the count: `R5->9` |
| `REGREG` | `(FIRST, SECOND)` |
| `REGLIST` | on arm64 `[V4.S4,V5.S4]`: each register with [its arrangement](instructions.md#packed-into-the-offset), without blanks, and after 31 comes 0. On amd64 `[X0-X3]` |
| `SPECIAL` | [the word](instructions.md#words-that-are-operands) with the number `offset` |

Some examples, with the fields that are not empty. The numbers of registers are arm64's, but where it says amd64:

{{check backend-printed}}
| Fields | Printed |
| --- | --- |
| `MEM reg=8193` | `(R1)` |
| `MEM reg=8193 offset=-8` | `-8(R1)` |
| `MEM reg=8193 index=8194` | `(R1)(R2)` |
| `MEM reg=8193 index=8770` | `(R1)(R2<<2)` |
| `MEM reg=8193 index=12868` | `(R1)(R4.UXTW<<2)` |
| `MEM reg=2064 index=2067 scale=8 offset=16` on amd64 | `16(AX)(BX*8)` |
| `MEM offset=16` | `16` |
| `MEM AUTO sym=main.x offset=-64` | `main.x-64(SP)` |
| `MEM AUTO sym=main.x offset=-64 reg=8383` | `main.x-64(RSP)` |
| `MEM PARAM sym=main.s offset=8` | `main.s+8(FP)` |
| `MEM PARAM offset=8` | `+8(FP)` |
| `MEM EXTERN sym=main.total` | `main.total(SB)` |
| `MEM STATIC sym=table offset=4` | `table<>+4(SB)` |
| `MEM GOTREF sym=main.total` | `main.total@GOT(SB)` |
| `ADDR EXTERN sym=main.total` | `$main.total(SB)` |
| `INDIR EXTERN sym=main.f` on amd64 | `*main.f(SB)` |
| `CONST` | `$0` |
| `CONST offset=-1` | `$-1` |
| `FCONST number=1` | `$(1.0)` |
| `FCONST number=0.1` | `$(0.10000000000000001)` |
| `FCONST number=1e100` | `$(1e+100)` |
| `REG reg=8220` | `g` |
| `REG reg=9408` | `V0.S4` |
| `REG reg=10082 index=1` | `V2.S[1]` |
| `REG reg=2112 offset=1` on amd64 | `$1,X4` |
| `BRANCH to=28` | `28` |
| `BRANCH offset=3` | `3(PC)` |
| `BRANCH sym=main.f to=28` | `main.f(SB)` |
| `TEXTSIZE offset=112 args=0` | `$112-0` |
| `TEXTSIZE offset=-8 args=24` | `$-8-24` |
| `SHIFT offset=8725504` | `R5->9` |
| `SHIFT offset=1838080` | `g<<3` |
| `REGLIST offset=1152921505680631812` | `[V4.S4,V5.S4]` |
| `REGREG reg=8223 offset=8223` | `(ZR, ZR)` |
| `SPECIAL offset=128` | `EQ` |

Some numbers stand for nothing. They are printed all the same, with the number in decimal, so that the mistake can be seen:

| What has no name | Printed as |
| --- | --- |
| the register 0, where a register has to be | `NONE` |
| another register, on arm64 from 8192 to 17407 | `badreg(N)` |
| any other register | `R???N` |
| a `SPECIAL` below 0 or above 150 | `SPC???N` |
| a `REGLIST` without the bit of its machine | `RL???N` |
| an opcode | `A???N` |
| a kind of operand | `type=N` |

If you see one of these, a record was not filled.

### Numbers of floating point

A number has up to 17 digits, which are enough to tell each `f64` from all others. 3.14 is therefore printed as `3.1400000000000001`: that is the `f64` that lies nearest.

1. Round to 17 decimal digits, and to the even one if two are equally near. Take the zeros off at the end.
2. If the number is less than 0.0001 or not less than 10 to the power of 17, apart from the sign, and is not 0, write one digit, a dot, the others if there are any, `e`, the sign of the exponent, and the exponent with at least two digits: `1e-05`, `1.2345678901234568e+17`. Without other digits there is no dot.
3. Else write it plainly: `0.10000000000000001`, `100`.
4. If there is neither a `.` nor an `e` in the text now, append `.0`.

The others are `+Inf.0`, `-Inf.0` and `NaN.0`, by the last step. -0 is `-0.0`. This is the form `%.17g` of C, but for the last step.

### Texts

A text stands between two `"`. In it `"` and `\` get a `\` before them. The bytes 7 to 13 are `\a` `\b` `\t` `\n` `\v` `\f` `\r`. Any other character below 32, the character 127, and each byte that is no part of valid UTF-8 are `\x` and two digits. A character above 127 stands as it is if it can be seen. One that cannot, such as a space that is not the usual one, is `\u` and four digits, or `\U` and eight if four are not enough. The digits are hexadecimal, and the letters among them small.

### Suffixes

`scond` has eight bits.

On **arm64** the bits 4 to 7 are `.S`, `.P`, `.W` and `.U`, and those that are set are printed in this order. `.P` and `.W` are used, for loads and stores that change their base register: `MOVD.P 16(R0), R1` moves the base after the load, and `MOVD.W` before it. The four lowest bits are 0 in every instruction of arm64. They come from an older machine, where each instruction may have a condition. If they are not 0, the printer still puts that condition before the others, by the number of the four bits:

{{check backend-suffixes arm64}}
| From | Suffixes |
| --- | --- |
| 1 | `NV` `GT` `LE` `GE` `LT` `HI` `LS` `VS` |
| 9 | `VC` `MI` `PL` `CS` `CC` `EQ` `NE` |

So 33 is `.NV.P`. `CS` and `CC` are the older names of `HS` and `LO`. You need this list only to print the same as the compiler for a record that is wrong.

On **amd64** `scond` is a number, the place in this list, printed with a dot before it:

{{check backend-suffixes amd64}}
| From | Suffixes |
| --- | --- |
| 1 | `Z` `SAE` `SAE.Z` `RN_SAE` `RZ_SAE` `RD_SAE` `RU_SAE` |
| 8 | `RN_SAE.Z` `RZ_SAE.Z` `RD_SAE.Z` `RU_SAE.Z` `BCST` `BCST.Z` |
| 14 | `<bad suffix>` |

They are for [vectors with masks](../ref/amd64-vex.md), and the compiler's code for a program without them has none. 14 is for the assembler: it is what a suffix gets that is not in the list. No number is above it, and the printer would stop with a panic.

### Scalable vectors

arm64's scalable vectors have forms of their own. No program that the compiler makes has them, and a first version leaves them out. Z registers here are those from 8288 to 8319 and from 10240 to 11263.

**Registers with parts.** Below, r is the five lowest bits of the number, t the four bits above them, and T the arrangement with the number t [from the list](instructions.md#numbers-of-registers). A register P with r of 16 or more is written `PN`, with r less 16.

| From | To | Printed as |
| --- | --- | --- |
| 10240 | 10751 | `Zr.T` |
| 10752 | 11263 | `Zr.T[i]`, with i in `index` |
| 11264 | 11775 | `Zr[i]`, or `Pr[i]` if the lowest bit of t is 1. There is no arrangement |
| 11776 | 12287 | `Pr.T` |

**An operand `REG` with the bit 62 of `offset` set** is one element of a mask, chosen by a register and a number. `reg` is not looked at.

```pseudo | An element of a mask. All numbers are cut out of offset.
n <- bits 13 to 9
i <- bits 19 to 14
m <- bits 4 to 0
t <- bits 8 to 5
T <- .B .H .S .D .Q for t = 9 10 11 12 13,
        else nothing, and no dot
P <- "P" and m, or "PN" and m - 16
        if m is 16 or more
print "[", the name of the register
        8192 + n, ",$", i, "](", P, T, ")"
```

**A `MEM`** has another form if its `scale` is negative, or if it has an `index` and that or `reg` is a Z register. `name` and `sym` are not looked at.

```pseudo | A place in memory of a scalable vector. Bits are those of scale, as a number of 16 bits.
if index is 0:
    v <- "-VL" if offset is negative,
            else "VL"
    print "(", v, "*", offset without
            its sign, ")(", reg, ")"
else:
    e <- empty
    if scale is negative:
        e <- .UXTW or .SXTW, if the bits
                11 to 9 are 1 or 2
        s <- bits 14 to 12
        if s is not 0: append "<<", s to e
    print "(", reg, e, ")(", index, ")"
```

**Lists.** The bits 33 and 32 are the letter of the registers: 0 for `V`, 1 for `Z`, 2 for `P`. Here P goes up to 31, and there is no `PN`. The arrangement is in four bits, 31 and 30 before 11 and 10. From 0 to 7 it is that of [a plain list](instructions.md#packed-into-the-offset); 9, 10 and 11 are `B H S`, and 13 and 14 are `D Q`. For the others nothing follows the dot. If 1 or 3 stands where the number of registers is, the list is a range of 2 or of 4 registers and is written with its first and its last, whatever the letter. After 31 comes 0 here too.

{{check backend-printed}}
| Fields | Printed |
| --- | --- |
| `REG reg=10624` | `Z0.D` |
| `REG reg=11139 index=2` | `Z3.D[2]` |
| `REG reg=11267 index=2` | `Z3[2]` |
| `REG reg=11299 index=2` | `P3[2]` |
| `REG reg=11315 index=2` | `PN3[2]` |
| `REG reg=12243` | `PN3.M` |
| `REG offset=4611686018427443528` | `[R12,$3](P8.H)` |
| `REG offset=4611686018427443208` | `[R12,$3](P8)` |
| `REG offset=4611686018427451709` | `[g,$3](PN13.B)` |
| `MEM reg=8193 scale=-32768 offset=3` | `(VL*3)(R1)` |
| `MEM reg=8193 scale=-32768 offset=-3` | `(-VL*3)(R1)` |
| `MEM reg=8193 index=8291` | `(R1)(Z3)` |
| `MEM reg=8309 index=8199 scale=-32256` | `(Z21.UXTW)(R7)` |
| `MEM reg=8309 index=8199 scale=-7168` | `(Z21.SXTW<<6)(R7)` |
| `REGLIST offset=1152921512123081728` | `[Z0.D,Z1.D]` |
| `REGLIST offset=1152921515344307231` | `[P31.B,P0.B]` |
| `REGLIST offset=1152921511049311232` | `[Z0.B-Z3.B]` |
| `REGLIST offset=1152921505680595969` | `[V1.D2-V2.D2]` |

## The bytes

Sixteen bytes make a line:

```text
	0x0000 00 1c 40 d3 c0 00 00 35 1b 00 00 90 61 03 40 fd  ..@....5....a.@.
```

It is a tab, the offset as above, a blank and two hexadecimal digits for each byte, two blanks, and the bytes as text. In the text a byte from 32 to 126 is itself, and any other a dot. If the last line has fewer than 16, three blanks stand for each missing one before the text, and the text is shorter.

If the symbol is larger than its bytes, nothing says so but `size`.

## The relocations

```text
	rel 16+4 t=R_CALLARM64 runtime.convTstring+0
```

This is a tab, `rel `, the offset, `+`, the size, ` t=`, the type, a blank, the name of the symbol, `+`, and the number to add, which may be negative: `main.x+-8`. With `-S=2` or more the name is followed by the number of the convention, `<0>` or `<1>`, and never by `<idx P S>`. If there is no symbol, there is neither a name nor a number, but for the type `R_TLS_LE` the name is `TLS`.

A **weak** type has no name in the table of names, and is printed as a number: `RelocType(-32763)` is a weak `R_ADDROFF`, 5 less 32768. The listing of nearly every program has some.

The relocations are sorted by their offset, as they are in the object. Two with the same offset, as the marks without a size often have, stay in the order in which they were added if the symbol has no more than twelve relocations. With more, only a copy of the library's sort gives the same order, so compare such lines as a set.

## The whole listing

`-S` prints when the object is written, and by one task:

1. the functions, in the order of the list `text`;
2. the data, in the order of the list `data`, with the constants at the end, sorted by name;
3. with `-S=2` or more, the symbols that belong to another and are for a debugger: for each function its ranges, its places of variables, its lines and its description, and for each variable its description, if they are not empty. Their heads have the name `aux for ` and that of the symbol that they belong to.

With `-v` each function is also printed before it is assembled, [in another order](queue.md#compiling-the-queue): a line for each record, `obj: `, the number with five digits, a blank, the *outermost* position in parentheses, a tab and the instruction.

## How to test your own

Print your own records, and compare with `glossc -S` of the same package. While your code is not the same, compare one part after another: the heads give the order and the sizes, the lines from the second tab on the instructions, and the lines that begin with `rel` the relocations.

To test the printing alone, read a listing into your records and print them again. The check of this site does so with some fifty thousand lines of the compiler and the assembler, for both machines: the running program with `-S`, `-S=2` and `-S=3`, some packages, and the examples of the reference pages. It cannot find a field that is read and printed wrongly in the same way. So the steps of this page were also given half a million lines of records made by chance, each with a value in every field that may have one, and printed the same as the compiler's own functions.
