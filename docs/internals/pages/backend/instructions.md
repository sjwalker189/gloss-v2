title: Instructions before they have bytes
tab: Abstract instructions
chapter: 5.1
place: 1
need: Required. The registers and operands of scalable vectors can be left out, and so can the machine that you do not build for.
search: The form in which the Gloss compiler and assembler keep machine code before it is encoded - a list of records with an opcode and operands, for arm64 and amd64 - with every kind of operand, its fields, the numbers of registers and opcodes, the pseudo-registers SB, FP, SP and PC, and the instructions that make no code.

{{dump backend abstract area | $(3.1400000000000001), CBNZW, main.area(SB), PCDATA | `area` as the code generator hands it to the assembler of the compiler. No line has an address, or bytes. Behind the number of the line stand its place in the source, an opcode and operands.}}

[[SSA => 4.5]] knows values and blocks. The processor wants 32 bits for each instruction, or on amd64 between one and fifteen bytes. Going from one to the other in one step is hard, because much is not known yet: how far a jump goes, how large the frame is, where 3.14 will lie, whether the function needs a check of the stack. So there is a form between the two. It has the machine's instructions, one after another, but each is a record, and what is not known is a name.

Two programs make this form: the code generator of the compiler, [[from SSA => 5.4]], and the assembler, `glossasm`, [[from a file => A.2]]. One package reads it and makes the bytes. This page has the record. [The next](symbols.md) has the symbols that it names, and [the last](listing.md) how all of it is printed, which is how you will compare yours with the real one.

## The record

An **abstract instruction** is a `Prog`. The instructions of a function are a list, linked by `link`. The first is `TEXT`, which stands for the function itself.

{{check fields compiler/lib/internal/obj/link.gl Prog}}
| Field | Type | What it is |
| --- | --- | --- |
| `ctxt` | `*Link` | [the link context](symbols.md#the-context). A record without it cannot be printed |
| `link` | `*Prog` | the next instruction |
| `from` | `Addr` | the first operand that is read |
| `restArgs` | `List<AddrPos>` | more operands, each with a mark whether it is read or written |
| `to` | `Addr` | the operand that is written |
| `pool` | `*Prog` | arm64: a constant that the assembler laid down behind the code |
| `forwd` | `*Prog` | an instruction farther on, to find a jump's target quickly |
| `rel` | `*Prog` | amd64: the next jump that waits for the address of the same instruction |
| `pc` | `i64` | its number in the list, and later its offset in bytes |
| `pos` | `src.XPos` | its [[position => 3.12]] in the source |
| `spadj` | `i32` | by how many bytes it moves the stack pointer down |
| `as` | `As` | the opcode |
| `reg` | `i16` | a second operand that is read, if it is a register |
| `regTo2` | `i16` | a second operand that is written, if it is a register |
| `mark` | `u16` | notes of the machine's assembler |
| `optab` | `u16` | the row of the [table of encodings](../ref/arm64.md) that fits, once it is found |
| `scond` | `u8` | what a suffix of the opcode says, such as the `.P` of `MOVD.P` |
| `back` | `u8` | amd64: whether a jump goes back |
| `ft` | `u8` | amd64: the class of `from`, once it is found |
| `tt` | `u8` | the same of `to` |
| `Isize` | `u8` | amd64: the size in bytes |

Whoever makes the list fills `ctxt`, `link`, `as`, `pos`, `pc` and the operands, and `scond` if there is a suffix. All else is empty and belongs to the assembler.

**The operands stand from left to right** as the instruction is written: what is read, and at the end what is written. `ADD $24, R2, R0` adds 24 to R2 and puts the sum into R0, the other way round from ARM's own notation. Two places are enough for most instructions, and not for all. So there are five:

| Written | `from` | `reg` | `restArgs`, read | `to` | `regTo2` |
| --- | --- | --- | --- | --- | --- |
| `MOVD R0, R2` | `R0` | | | `R2` | |
| `ADD $24, R2, R0` | `$24` | `R2` | | `R0` | |
| `ADD R1<<1, R0, R2` | `R1<<1` | `R0` | | `R2` | |
| `CMP $2, R1` | `$2` | `R1` | | | |
| `CSEL EQ, R1, R2, R3` | `EQ` | `R1` | `R2` | `R3` | |
| `SHLXQ CX, AX, DX` on amd64 | `CX` | | `AX` | `DX` | |
| `STLXR R1, (R2), R3` | `R1` | | | `(R2)` | `R3` |
| `CBNZW R0, 32` | `R0` | | | the instruction 32 | |
| `CALL main.area(SB)` | | | | `main.area(SB)` | |
| `PCDATA $1, $0` | `$1` | | | `$0` | |

A comparison writes nothing but flags, so both of its operands are read: on arm64 they are in `from` and `reg`. On amd64 the second one is in `to`, as in `CMPQ AX, $2`, though nothing is written there. Which operand goes where for each instruction is a matter of the two sides: whoever makes the record, and the row of the encoding that reads it. [The rows of arm64](../ref/arm64.md#the-rows) have a column for each of the five places. For the assembler's language, [[A.2]] has the rule.

A second operand in `reg` is the same as one that is first in `restArgs`, and only the first form is used where a register is meant and the table has a place for it.

The record is large, 200 bytes, and a function may have thousands. The compiler makes an array of 10,000 records when it starts, gives each worker its share, and uses it again for the next function. Not with `-S`: then the records have to live until they are printed.

### What `pc` is

While the list is made, `pc` counts the records: 0, 1, 2. Some are put in between afterwards, at the start of a function that takes arguments in registers, so the numbers need not go up. A jump leads to a record and not to a number. The [[assembler => 5.7]] then overwrites `pc` with the offset from the start of the function, for each record. An instruction that makes no code has the offset of the one behind it.

## The operand

An operand is an `Addr`, and one form serves for all:

{{check fields compiler/lib/internal/obj/link.gl Addr}}
| Field | Type | What it is |
| --- | --- | --- |
| `reg` | `i16` | a register, by its number, or 0 |
| `index` | `i16` | a second register that is added to an address, or the number of an element of a vector |
| `scale` | `i16` | by how much `index` is multiplied |
| `Type` | `AddrType` | the kind of operand |
| `name` | `AddrName` | what `sym` and `offset` count from |
| `class` | `i8` | the class that the assembler has found, and 0 before |
| `offset` | `i64` | a number |
| `sym` | `*LSym` | [a symbol](symbols.md), or none |
| `val` | `any` | what fits into none of these |

```layout 48 of=compiler/lib/internal/obj/link.gl:Addr | An operand in memory. Most of it is empty most of the time.
2 reg
2 index
2 scale
1 Type
1 name
1 class
7 -
8 offset
8 sym : a pointer
16 val : any value, with its type
```

The kind decides which fields count. The last column has those that must be empty. The assembler checks them before it does anything with the list, for `from`, `to` and each of `restArgs`, and reports "invalid encoding for argument" and the instruction. A field that is in neither column is not looked at.

{{check backend-kinds REGREG2}}
| Kind | Number | What it is, and which fields it uses | Must be empty |
| --- | --- | --- | --- |
| `NONE` | 0 | no operand | |
| `BRANCH` | 1 | the target of a jump: the instruction in `val`, or a function in `sym`. An assembler may leave a number of instructions in `offset`, which is replaced by the instruction | `reg` `index` `scale` `name` |
| `TEXTSIZE` | 2 | the last operand of `TEXT`: the size of the locals in `offset`, that of the arguments in `val`, as an `i32` | `reg` `index` `scale` `name` |
| `MEM` | 3 | a place in memory. Its address is the sum of [what `name` says](#names-for-places), `sym`, `offset`, `reg`, and `index` times `scale` | |
| `CONST` | 4 | the number `offset` | `reg` `scale` `name` `sym` `val` |
| `FCONST` | 5 | the `f64` in `val`, for `f32` too | `reg` `index` `scale` `name` `offset` `sym` |
| `SCONST` | 6 | a string in `val`. Only `DATA` of the assembler has one | `reg` `index` `scale` `name` `offset` `sym` |
| `REG` | 7 | the register `reg`. A part of a vector has its number in `index`. A few instructions of amd64 have a small constant in `offset` | `scale` `name` `sym` |
| `ADDR` | 8 | the address of a `MEM` with the same fields, and not what is there | `val` |
| `SHIFT` | 9 | arm64: a register that is shifted, [packed into `offset`](#packed-into-the-offset) | `index` `scale` `name` `sym` `val` |
| `REGREG` | 10 | two registers, one in `reg` and one in `offset` | `index` `scale` `name` `sym` `val` |
| `INDIR` | 12 | amd64: a jump to the address that is stored at the symbol `sym` | `reg` `index` `scale` `offset` `val` |
| `REGLIST` | 13 | a list of vector registers, packed into `offset` | |
| `SPECIAL` | 14 | arm64: a word such as a condition, by [its number](#words-that-are-operands) in `offset` | `reg` `index` `scale` `name` `class` `sym` |

The number 11 is for a machine that Gloss does not have. `INDIR` must have `name` and `sym`. A constant and an address are kept apart strictly: an `ADDR` of which `reg`, `index`, `scale`, `name` and `sym` are all empty is refused too, with "should be TYPE_CONST", and a `CONST` with one of the first three of these, `name` or `sym`, with "should be TYPE_ADDR". Else each side would have to handle both forms.

### Names for places

`name` says what an address counts from, if not from a register alone:

{{check backend-names TOCREF}}
| Name | Number | The address is | Its pseudo-register |
| --- | --- | --- | --- |
| `NONE` | 0 | only what the other fields say | |
| `EXTERN` | 1 | that of the symbol, wherever the linker puts it | `SB` |
| `STATIC` | 2 | the same, for a symbol of this file. The assembler replaces it by `EXTERN` when it has found the symbol | `SB` |
| `AUTO` | 3 | that of a local variable. `offset` counts from the end of the locals downwards, and is negative | `SP` |
| `PARAM` | 4 | that of an argument or a result on the stack. `offset` counts upwards | `FP` |
| `GOTREF` | 5 | that of an entry that has the symbol's address: the code of a library may lie too far away for a direct one | `SB` |

A **pseudo-register** is a word for such a starting point. No processor has them.

- `SB`, the static base, is the beginning of the program's memory. `main.area(SB)` is the symbol, and `main.area+8(SB)` is eight bytes behind it.
- `FP`, the frame pointer, is the beginning of the arguments: `main.s+8(FP)` is eight bytes into them. The name before it is for the reader, and the offset is what counts.
- `SP`, the stack pointer, is the end of the locals. `main..autotmp_14-64(SP)` begins 64 bytes below it. The register of the processor is another thing, and moves. arm64's is written `RSP`, so there the two are easy to tell. On amd64 both are `SP`: with a name before it, it is the pseudo-register, and without one, the real one. `8(SP)` is a place that counts from the real one.
- `PC` is the place of the instruction, and is counted in instructions. `3(PC)` is the third from here on.

The two of the frame are there because nobody knows the size of the frame while the code is made: how many registers are saved, and whether the call of another function needs room, comes out at the end. [[The step that adds the prologue => 5.8]] replaces them by the real register and an offset.

The compiler fills `reg` as well, with the real stack pointer. So its listings say `main..autotmp_14-64(RSP)`, with a name, a negative offset and the real register. It means the same.

### Packed into the offset

Some operands need more than the fields have, and are put into the 64 bits of `offset`:

{{check backend-packed}}
| Operand | Bits |
| --- | --- |
| `SHIFT` | 20 to 16 the register, 23 and 22 the sort (`<<` `>>` `->` `@>`), 15 to 10 the count |
| `REGLIST` on arm64 | 60 always 1, 30 and 11 to 10 the arrangement, 15 to 12 how many registers (7 one, 10 two, 6 three, 2 four), 4 to 0 the first. These are the bits of the instruction itself. The bits 30, 11 and 10, read as one number from 0 to 7, stand for `B8 H4 S2 D1 B16 H8 S4 D2` |
| `REGLIST` on amd64 | 61 always 1, 31 to 16 the last register, 15 to 0 the first |

The bits 60 and 61 tell one machine's list from the other's. The sorts of shift are numbered in the order of the table: `<<` is 0. `->` is a shift to the right that keeps the sign, and `@>` turns the bits round.

## Numbers of registers

A register is a number, and each machine has a range of them, so that a wrong mixture is noticed. 0 is no register. arm64 begins at 8192, and most of its numbers are not registers of the processor, but a register with something about it:

{{check backend-ranges}}
| From | To | Printed as |
| --- | --- | --- |
| 8192 | 8219 | `R0` to `R27` |
| 8220 | 8220 | `g`: the register R28, which holds the current task |
| 8221 | 8222 | `R29`, the frame pointer, and `R30`, the return address |
| 8223 | 8223 | `ZR`: it is always 0 |
| 8224 | 8255 | `F0` to `F31` |
| 8256 | 8287 | `V0` to `V31`: the same registers, as vectors |
| 8288 | 8319 | `Z0` to `Z31`: the same, for scalable vectors |
| 8320 | 8335 | `P0` to `P15`: masks of these |
| 8336 | 8351 | `PN0` to `PN15` |
| 8383 | 8383 | `RSP`: the stack pointer |
| 8704 | 8959 | `R0<<0` to `R31<<7`: an index that is shifted |
| 9216 | 9727 | `V0.B8` to `V31.Z`: a vector and what it is cut into |
| 9728 | 10239 | `V0.B8` to `V31.Z`: one part of it, whose number is in the field for the index |
| 12288 | 14335 | `R0.UXTB` to `ZR.SXTX<<7`: a register whose lowest part is widened |

The instruction's five bits are the lowest five of the number, for all of them: 8192, 8224 and 9216 are multiples of 32, and `RSP` is 8383 because the processor writes it as 31, like `ZR`.

```bits 16 2762 | 10082, which is `V2.S[1]` with the 1 in the field for the index.
15-13 = 001 : arm64
12-9 = 0011 : 9728, a part of a vector
8-5 = 1011 : t is 11, `S`
4-0 = 00010 : V2
```

In the last three rows the number is made of parts. With `r` the register, 0 to 31:

- `Rr<<n` is 8704 + 32 · n + r. As an index of a `MEM` it has `scale` 0.
- `Vr.T` is 9216 + 32 · t + r, and `Vr.T[i]` is 9728 + 32 · t + r, with t from 0 to 15 for `B8 B16 D1 H4 H8 S2 S4 D2 Q1 B H S D Q M Z`.
- `Rr.EXT<<n` is 12288 + 256 · e + 32 · n + r, with e from 0 to 7 for `UXTB UXTH UXTW UXTX SXTB SXTH SXTW SXTX`. `<<0` is not written, and the register 31 is `ZR`.

From 10240 to 12287 are the parts of scalable vectors, which [a section of a later page](listing.md#scalable-vectors) has. From 16385 on are [the system's registers](../ref/arm64-system.md), one number for each name. The compiler uses none of these, and nothing depends on which number a name has.

amd64 begins at 2048, and has only plain registers:

{{table backend-amd64-numbers}}

The numbers of a rebuild may be others, for they are never written to a file. Two things depend on them. The lowest bits go into the instruction, on arm64. And an operand of the kind `REG` is printed by its number, as [a later page](listing.md) shows.

## Numbers of opcodes

An opcode is a number too, an `i16`. The first 15 are the same on every machine:

{{check backend-pseudo}}
| Opcode | Number | What it does |
| --- | --- | --- |
| `XXX` | 0 | nothing: it is the empty value, and an error if it is met |
| `CALL` | 1 | calls a function |
| `DUFFCOPY` | 2 | calls into the middle of a function that is one long row of copies, `to` with its offset |
| `DUFFZERO` | 3 | the same for clearing |
| `END` | 4 | ends the list. The compiler has one at the end, which is thrown away |
| `FUNCDATA` | 5 | the function has data of the kind `from`: the symbol `to` |
| `JMP` | 6 | jumps |
| `NOP` | 7 | makes no code. It keeps a position, or a place to jump to |
| `PCALIGN` | 8 | fills up, so that the next instruction begins at a multiple of `from` |
| `PCALIGNMAX` | 9 | the same, if at most `to` bytes are needed for it |
| `PCDATA` | 10 | from here on the table with the number `from` has the value `to` |
| `RET` | 11 | returns. It may become several instructions |
| `GETCALLERPC` | 12 | puts the return address into a register |
| `TEXT` | 13 | begins a function: its symbol, its flags, and its sizes |
| `UNDEF` | 14 | an instruction that stops the program: control never comes here |

These are **pseudo-instructions**: they make no code, or code that depends on the function around them. What `PCDATA` and `FUNCDATA` say, and with which numbers, is [in a table](../ref/shared-numbers.md#tables-by-program-counter), and [[5.16]] teaches what is made of them.

The machine's own opcodes begin at 6144 + 15 on amd64 and at 10240 + 15 on arm64. Each machine has a range of 2048, so the lowest eleven bits of an opcode can be the place in an array: the array of names for printing, and the array that leads to the rows of encodings. The order inside the range means nothing. [All names of arm64](../ref/arm64-opcodes.md) and [the rows of amd64](../ref/amd64-table.md) are in the reference.

The names are not those of the manuals. arm64's `ldr x0, [x1]` is `MOVD (R1), R0`: every move of 64 bits is a `MOVD`, whether from memory, to memory, of a constant or of a register, and the operands tell which. The assembler chooses the instruction, and makes several if one does not do: `MOVD $1000000, R2` becomes two. So the code generator may ask for any constant. It does better to know the limits all the same. `ADD $1000000, R0, R0` is taken too, but a constant that is in a register of its own can be used twice, so the compiler [[puts such a one => 4.16]] into a register by a `MOVD`, and adds that.

## Words that are operands

On arm64 a condition, such as the `EQ` of `CSET EQ, R0`, is an operand of the kind `SPECIAL`, with a number in `offset`. From 128 to 143 these are `EQ NE HS LO MI PL VS VC HI LS GE LT GT LE AL NV`. The four lowest bits are the condition in the instruction. The compiler makes no others. The assembler also has the hints for `PRFM` and the operations on caches: [all of them](#all-words-that-are-operands) stand at the end of this page, for they are only looked up.

## An example

The list at the top, line by line:

- `TEXT main.area(SB), ABIInternal, $0-24`: no locals, and 24 bytes of arguments, where a caller keeps room for `s`. `ABIInternal` comes from [the symbol](symbols.md#attributes), and is not an operand.
- Four times `FUNCDATA`: the maps of the pointers in the arguments and the locals, and what a trace needs to know of `s`. `PCDATA $3, $1` belongs to the last.
- `MOVBU R0, R0` keeps the lowest byte of the tag and clears the rest. `CBNZW R0, 12` jumps to the instruction 12 if the variant is not `Circle`.
- `FMOVD $(3.1400000000000001), F1` moves a constant that no instruction has room for. It is one record here. The assembler makes a symbol with the eight bytes of 3.14, and two instructions that load it.
- Then two products, and a `JMP` to the only `RET`. The result is in `F0`.
- `END` is number 18, and the last.

{{dump listing area :: 0x0004 00004 :: 0x0010 00016 | $f64.40091eb851eb851f(SB), 28 | The same place after the assembler: the constant has a symbol, and the jump leads to the offset 28.}}

`area` has no prologue, because it calls nothing and has no locals. For `main` the size in `TEXT` is $112-0 before and $128-0 after: the return address and the frame pointer have been added.

## How to test your own

`glossc -c=1 -S -v` prints each function as in the figure at the top, before the assembler has touched it, one line `obj: ` for each record. Give your generator the same function and compare the text, from the opcode on. The numbers in front are the values of `pc`, and have to agree too if the jumps are to.

For an assembler, `glossasm -debug` prints the same of a file in assembly.

## All words that are operands

The operands of the kind `SPECIAL` have one row of numbers, from 0 to 150. A row of the table begins with the number of its first word, and each word after it is one more.

{{table backend-specials}}
