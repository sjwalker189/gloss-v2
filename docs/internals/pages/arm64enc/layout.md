title: arm64: constants, distances and layout
tab: arm64 layout
chapter: 5.11
place: 2
need: Required for arm64. Constants after the code and the replacement of long branches can wait until a program needs them. A program that meets one and has neither must be refused.
search: How the Gloss assembler gives every arm64 instruction its place. Constants of 12, 16 and any number of bits, bit-pattern immediates both ways, large offsets, the pool of constants after the code, branches that do not reach, padding, relocations, and where a signal may stop the program.

```arm64enc-list | A load whose offset fits no instruction. The assembler puts the offset behind the code, as a constant, and loads it from there.
MOVD 0x1234567(R1), R2 -- loads the word at 12 into `R27`, and then from `R1 + R27`
RET
: WORD -- the offset
```

An instruction has 32 bits, so a number of 32 bits does not fit into it. Small numbers do, and arm64 has several clever ways to write some larger ones. The assembler must know them all, choose one, and have a way out when none fits. That way out changes the function: more instructions, or a constant between them. Then the places of all that follows change too, and with them the distances of the branches.

[The page before](bits.md) turned one instruction into words. This one is about the whole function. It has two halves: numbers, and places.

## The order of the work

```pseudo | From a function's list of instructions to its bytes.
1. for each instruction p, in order:
     find its row, and so its size
     give it its place, pc
     if it needs a constant of the pool:
       put the constant into the pool
     if the pool must not wait longer:
       put the pool here
2. repeat until nothing is replaced:
     give every instruction its pc again
     replace the first branch that is
       too far from its goal
3. for each instruction: write its words,
     or its padding, and its relocation
4. fill up with zeros to 16 bytes
5. mark where a signal may not stop it
6. write the tables of jump addresses
```

A `pc` is the offset of an instruction from the start of its function, in bytes. Where the function will stand is not known yet.

Everything after step 1 takes the size of an instruction for granted. So the size is decided once, from the row, and the formula that writes the words has to come to the same number. For one kind of row that takes care: see [loads from a symbol](#symbols-and-relocations).

## 12 bits, or 12 bits higher

An addition, a subtraction and a comparison have 12 bits for a constant, and one bit more that says whether it counts in ones or in units of 4096. So `0` to `0xfff` fit, and so do `0x1000`, `0x2000` and so on up to `0xfff000`. A constant like `0x123456` is made of both, and takes two instructions:

{{check arm64enc-words}}
| Instruction | Words | |
|---|---|---|
| `ADD $0xfff, R1, R2` | `913ffc22` | |
| `ADD $0x1000, R1, R2` | `91400422` | 1, in units of 4096 |
| `ADD $0x123456, R1, R2` | `91115822 91448c42` | first the lower half, then the upper one |
| `ADDS $0x123456, R1, R2` | `d2868adb f2a0025b ab1b0022` | the flags need one addition: the constant is loaded first |
| `ADD $-1, R1, R2` | `9280001b 8b1b0022` | a negative constant, loaded with one move |
| `ADDW $0x100123456, R1, R2` | `11115822 11448c42` | 32 bits: the 1 above them does not count |

The flags are the exception. `ADDS` sets them from its result, and after two additions they would be those of the second one alone. So for `ADDS`, `SUBS` and their 32-bit forms such a constant is loaded into `R27`, and added from there.

For the 32-bit forms, and for `MOVW` and `MOVWU`, the constant is cut to its lower 32 bits before any of this, once and for all. If only the class is found from the cut number, and the word from the whole one, the 1 in the last line goes into the field `sh` and beyond it, and the word is another instruction.

A negative constant is not turned into a subtraction here. The compiler does that, in its rules; the assembler does what is written.

## 16 bits in a quarter

A move has 16 bits, and 2 more that say which quarter of the register they go to. There are three of these moves. `MOVZ` clears the other quarters. `MOVN` does the same and then turns every bit over, so it is right for numbers whose other quarters are all ones, such as small negative ones. `MOVK` keeps the other quarters. With one of the first two and then `MOVK`s any constant can be built, in four instructions at most.

## Patterns of bits

The logical instructions `AND`, `ORR` and `EOR` have 13 bits for a constant. As a plain number that would be little use for them, since masks are what logic needs. So the machine takes the 13 bits as the description of a pattern, a [[bit-pattern immediate]]:

1. Take a unit of 2, 4, 8, 16, 32 or 64 bits.
2. Fill its lowest bits with a run of ones, at least one and not all.
3. Turn the unit to the right by some number of places.
4. Repeat it until the register is full.

`0x0ff00ff00ff00ff0` is such a pattern. The unit has 16 bits, 8 of them are ones, and they are turned to the right by 12, which is the same as to the left by 4. There are 5,334 of these constants for 64 bits and 1,302 for 32. 0 and the number with all bits set are not among them, because the run is neither empty nor full.

The 13 bits are `N`, `immr` with 6 and `imms` with 6. `immr` is the number of places. `imms` holds two things: the number of ones less 1, and above it the size of the unit, as a row of ones that ends in a 0.

{{check arm64enc-units}}
| Unit | N | imms |
|---|---|---|
| 64 | 1 | `xxxxxx` |
| 32 | 0 | `0xxxxx` |
| 16 | 0 | `10xxxx` |
| 8 | 0 | `110xxx` |
| 4 | 0 | `1110xx` |
| 2 | 0 | `11110x` |

```bits 32 920c9c22 | `AND $0x0ff00ff00ff00ff0, R1, R2`.
31 sf = 1
30-23 = 00100100 : `AND` with a constant
22 N = 0 : the unit has fewer than 64 bits
21-16 immr = 001100 : 12 places to the right
15-10 imms = 100111 : a unit of 16 bits, and 7 + 1 ones
9-5 Rn = 00001
4-0 Rd = 00010
```

The assembler goes the other way: it is given a number and has to find out if it is a pattern, and which.

1. For an instruction of 32 bits, put the number into both halves of 64 bits.
2. 0 and all ones are no patterns.
3. Find the unit. Start with 64 bits, and halve it as long as both halves are the same.
4. Find where the run of ones begins. If the lowest bit of the unit is 0, it is the lowest 1. If it is 1, the run may go over the top of the unit to the bottom, and it begins above the highest 0.
5. Count the ones, and build a unit with that many from that place on. If it is not the unit, there are several runs, and the number is no pattern.
6. `immr` is the size of the unit less the place where the run begins, modulo the size.

In this program `<<` and `>>` bind like a multiplication, as everywhere in Gloss, so `1 << ones - 1` is a row of `ones` ones. A shift by 64 gives 0. It occurs for a unit of 64 bits when `first`, or `turn` in the second program, is 0. In C it is undefined, and needs a test of its own.

{{code docs/internals/gen/arm64encmask.gl arm64encmaskEncode}}

The way back is what the machine does, and what you need to test the first.

{{code docs/internals/gen/arm64encmask.gl arm64encmaskDecode}}

Not every combination of the fields is allowed: `imms` with all ones below the size would be a full run, and `N` cannot be 1 in an instruction of 32 bits. `immr` may be written with bits above the size, which the machine ignores. The assembler leaves them 0.

The site's check makes all patterns from the four steps above, encodes each, decodes it again, and compares it with what `glossasm` makes of `AND`. The reference page has [another program for the same](../ref/arm64-cases.md#two-programs), which tries every pattern. It is slower and gives the same bits, so you need only one of the two.

`BIC`, `ORN` and `EON` work with the opposite of their operand, and have no form with a constant. For them the constant is turned over, and the word is that of `AND`, `ORR` or `EOR`. `MOVD $1, R1` in `main` is a pattern too. It could be a `MOVZ`. Where both fit, the assembler takes the pattern if the constant would also fit an addition, and the move if not, so `$0xffff` is a `MOVZ`. Both are one instruction, and nothing depends on the choice, but your bytes will differ if you choose otherwise. It comes from [the classes](../ref/arm64.md#the-class-of-a-constant): `ABCON0`, `ABCON` and `BITCON` give an `ORR`, `MBCON` a move.

## Any constant

What is no pattern and does not fit one quarter is loaded in two to four instructions. The assembler looks at the four quarters of 16 bits, and takes the first line that is true:

1. At least two quarters are `0000`: `MOVZ` for the lowest quarter that is not, and `MOVK` for the others that are not, upwards.
2. At least two are `ffff`: `MOVN` for the lowest quarter that is not, with its bits turned over, and `MOVK` for the others that are not.
3. The number is a pattern but for one quarter: `ORR` with the pattern, and `MOVK` for that quarter.
4. One quarter is `0000`: `MOVZ` and two `MOVK`.
5. One is `ffff`: `MOVN` and two `MOVK`.
6. `MOVZ` and three `MOVK`.

The third line needs a search: which quarter is wrong, and what should stand there? If the rest is a pattern with a unit of at most 16 bits, every quarter is the same, so the right value is that of the quarter before it. If the unit has 32 bits, it is that of the quarter before the one before. So for each quarter from the lowest up, and for a turn to the left by 16 and then by 32 bits, the quarter is replaced by the same bits of the turned number, and the result is tested. The first pattern is taken. A unit of 64 bits is not looked for, though one would sometimes be found.

Such numbers are not rare. A division by a constant becomes a multiplication by a number like `0xaaaaaaaaaaaaaaab`, which is a pattern in all but its lowest quarter.

{{check arm64enc-words}}
| Instruction | Words | |
|---|---|---|
| `MOVD $1, R1` | `b24003e1` | a pattern |
| `MOVD $5, R1` | `d28000a1` | `MOVZ` |
| `MOVD $-2, R1` | `92800021` | `MOVN $1`. It is a pattern too, but fits no addition |
| `MOVD $-6, R1` | `928000a1` | `MOVN $5` |
| `MOVD $0x12345678, R1` | `d28acf01 f2a24681` | line 1 |
| `MOVD $-0x12345678, R1` | `928acee1 f2bdb961` | line 2 |
| `MOVD $0xaaaaaaaaaaaaaaab, R1` | `b201f3e1 f2955561` | line 3 |
| `MOVD $0x123400005678, R1` | `d28acf01 f2c24681` | line 1, with a quarter left out |
| `MOVD $0x123456789abc, R1` | `d2935781 f2aacf01 f2c24681` | line 4 |
| `MOVD $0x1234ffff56789abc, R1` | `928ca861 f2aacf01 f2e24681` | line 5 |
| `MOVD $0x123456789abcdef0, R1` | `d29bde01 f2b35781 f2cacf01 f2e24681` | line 6 |
| `MOVW $0x12345678, R1` | `528acf01 72a24681` | 32 bits: always `MOVZ` and `MOVK` |

[The same as a program](../ref/arm64-cases.md#two-programs) is on the reference page. The six lines are asked twice: once to find the class of the constant, which is the number of instructions, and once to write them. 0 and -1 never come here: they fit one move, and no quarter would be left to begin with.

`ADD`, `CMP` and the logical instructions use the same sequence for a constant that they cannot hold. It loads `R27`, and the instruction with registers follows. A constant that is a value itself is never taken from the pool. In the longest case that would save four bytes, and cost a load.

## Offsets that are too large

A load has 12 bits for its offset, in units of its size, or 9 bits with a sign. For `MOVD` that is up to 32,760 in steps of 8. The assembler tries these ways in this order, for a load or store of one register of the size `s`:

1. One word: the offset is a multiple of `s` from 0 to `4095 * s`, or it is from -256 to 255.
2. An `ADD` or `SUB` into `R27` and a load from there: the offset is from -4095 to 4095.
3. An `ADD` of a part of the offset, and a load with the rest as its own offset.
4. A constant after the code.

For the third way the offset `v` is split into `high`, which an `ADD` can hold, and `low`, which the load can. There are often many ways to split a number. The bytes are the same only if you take the same one:

```pseudo | high and low for an offset v, from 0 to 0xfff000 + 4095*s.
high = the larger of v - 4095*s
              and v % s
if high <= 0xfff:
    low = v - high
    done
low = (v/s % 4096) * s
high = v - low
if high > 0xfff000:
    high = 0xfff000
    low = v - high
if high % 0x1000 == 0 and low % s == 0:
    done
there is no way to split it
```

The first try leaves as much as it can for the load, and takes the smallest `high`. The second gives the load the lowest 12 bits that it can hold, in units of its size, and what remains has to end in twelve zeros. With an offset that is no multiple of `s` this works only if the number is small enough for the first try.

{{check arm64enc-words}}
| Instruction | Words | |
|---|---|---|
| `MOVD 32760(R1), R2` | `f97ffc22` | the last offset for one word |
| `MOVD 257(R1), R2` | `9104043b f9400362` | an `ADD`, and a load without offset |
| `MOVD -4095(R1), R2` | `d13ffc3b f9400362` | a `SUB` |
| `MOVD 32768(R1), R2` | `9100203b f97fff62` | `ADD $8`, and 32,760 for the load |
| `MOVD 0x12340(R1), R2` | `9140403b f951a362` | `ADD $0x10000`, and `0x2340` for the load |
| `MOVD 0x1234568(R1), R2` | `1800007b f87b6822` | too large for both |

A pair has only 7 bits for its offset. For it the second way is the same, and the third is another, up to an offset of `0xffffff`: `ADD` of the lower part, `ADD` of the upper one, and the load without an offset, three instructions. The two parts are found by the same program with `s` as 1. The fourth way takes three too.

[The rows](../ref/arm64.md#the-class-of-an-offset) know which way will be taken: an offset that needs a constant has a class of its own, `LOREGPOOL` or `LAUTOPOOL`.

## The pool of constants

A constant that stands near the code is loaded with a distance: `LDR` has 19 bits for it, in words, so it reaches 1 MiB in both directions. The constants wait in a list, the [[literal pool]], and are put after the function's last instruction, or earlier if the function is so long that they would come too late.

Only three kinds of instruction need one: a load or store with an offset that no other way can hold, the same for the pairs `LDP`, `LDPW`, `STP`, `STPW`, `FLDPQ` and `FSTPQ`, and the address `$n(R1)` with an `n` that two additions cannot make. Compiled code hardly ever has them. In the whole tree there are six functions with a pool, all in assembly and all in the runtime: they call a function whose arguments take 32 MiB or more, and so their own frames are as large.

An entry is a value and a length, 4 or 8 bytes. The value is the whole offset from the base register, for a named place in the frame the one from `RSP`. The length:

- For a load or store it is 4 if the value is from 0 to `0x7fffffff`, and 8 otherwise.
- For an address, `MOVD $n(R1), R2`, it is always 8.
- If the same value already waits, that entry is used, *whatever its length is*. The word that loads it says how long it is.

The third point is easy to get wrong. In the example below the first line makes an entry of 4 bytes, and so the second loads 4 bytes, though alone it would have made one of 8. A load of 4 bytes clears the upper half of the register, and the values that may have 4 bytes are not negative, so the number is the same.

```arm64enc-list | Two values, three uses.
MOVD 0x1234567(R1), R2 -- `18`: a load of 4 bytes, at a distance of 36
MOVD $0x1234567(R1), R3 -- the same constant, at 28
MOVD R2, -0x1234567(R1) -- `58`: a load of 8 bytes
CBZ R1, 2(PC)
ADD $1, R3
RET
: WORD -- shared
: DWORD -- eight bytes, at a multiple of 4 only
```

Whether the pool has to be written now is asked after every instruction, when the pool is not empty. `start` is the pc of the first instruction that uses it, `size` its bytes so far, and `pc` the place of the instruction just looked at:

```pseudo | When the pool goes into the code.
if p is the last of the list
      or pc + 4 + size - start + 8
              >= 524288:
    if p is not a B, a RET or an ERET:
        if p is the last: add UNDEF
        else: add a B to the instruction
                after p
    add the constants, in the order of
            their first uses
    the pool is empty again
```

524,288 is half of what the load can reach. The assembler does this before it replaces long branches, and never moves a constant afterwards. The other half is left for what the replacements may add. It is a margin and not a proof. A function made of hardly anything but branches that are too long would grow to three times its size, and its constants would be out of reach; then the assembler stops with "branch too far".

Two details change the bytes:

- "The last of the list" counts everything in the list, also marks that make no bytes. If a mark follows the `RET`, then the mark is the last, it is no `RET`, and a word `UNDEF` is added that nobody can reach.
- For `size` a constant of 8 bytes is counted as if it stood at a multiple of 8. It does not: the constants follow one another directly. Only the moment at which the pool is written depends on it.

## Branches that do not reach

A branch holds its distance in words, with a sign. How far it reaches depends on the bits that are left for it.

{{check arm64enc-reach}}
| Instruction | Bits | Reaches |
|---|---|---|
| `B`, `BL` | 26 | 128 MiB |
| `BEQ` and the like, `CBZ`, `CBNZ` | 19 | 1 MiB |
| `TBZ`, `TBNZ` | 14 | 32 KiB |

The largest function of the tree has 272,608 bytes. But most branches are short, and only one function of the tree has any that do not reach: the assembler's own function with the code of all cases, 48,912 bytes, in which two are replaced. A branch that does not reach is replaced by three, of which the last has 26 bits.

```arm64enc-list | A `TBZ` over 32 KiB. It goes to the third instruction now, and the second jumps over that.
TBZ $1, R1, on -- 8 bytes on
8190 * NOOP
on: RET
: B 12 -- the bit is not 0: go on
: B 3 -- the bit is 0: go to `on`
```

It would be shorter to turn the condition over and jump over one `B`. The assembler does not do so.

Which branches are too far depends on the places, and a replacement moves everything behind it by 8 bytes, which may put other branches out of reach. So the assembler begins again after each:

1. Go through the list from the start. Give each instruction its pc: the sum of the sizes before it.
2. If nothing was replaced yet in this round, and the instruction is a branch with 14 or 19 bits to a place in the function: take the distance `d` from its pc to that of its goal. If `d >= 2^(bits+1) - 10` or `d <= -(2^(bits+1) - 10)`, replace it.
3. If something was replaced, do another round.

The goal of a branch forward still has its pc from the round before. That is right as long as nothing has been replaced in this one, which is why only one branch is replaced in a round. The two new instructions need their pcs in the same round, 4 and 8 bytes after the branch. If they keep the 0 that a new record has, the next round measures the distance to 0. From a branch far down in the function that is too far again, and the work never ends.

The limit is 32,758 and 1,048,566 bytes. The true one is 32,764 forward and 32,768 back for 14 bits. The 10 is a margin that is not needed, and a rebuild that wants the same bytes needs it too.

The replaced branch itself now has a distance of 8. The two new ones are `B`, with 26 bits, and are never replaced. A function of more than 128 MiB, in which these do not reach, stops the assembler. A call to another function that is too far is the linker's matter ([[6.7]]).

## Padding

`PCALIGN $n` asks that the next instruction stands at a multiple of `n`, a power of two from 8 to 2048. As many `NOOP`s are written as that needs. `PCALIGNMAX $n, $m` does the same if at most `m` bytes are needed, and otherwise nothing. `m` is at least 0 and less than `n`; anything else is refused. The compiler uses the second before loops, with 64 for `n` ([[5.4]]); the first is for assembly.

A pc is an offset in the function. So the offsets are right in memory only if the function itself starts at a multiple of `n`. The largest `n` of a function becomes its alignment, in the record of its symbol, also when `PCALIGNMAX` gave up. Without any, the record says 0, and the linker puts the function at a multiple of 16, as it does with all.

Padding has another size after each change of the places before it, so its size is worked out again in each round of the layout. It can become smaller, too: a replaced branch adds 8 bytes, and the padding after it may lose them again.

After the last word the function is filled up with zeros to a multiple of 16 bytes. The constants belong to the function, and so do these zeros.

## Placing, as a program

The program below is all of the first two steps. It knows nothing of words or operands. For each instruction it needs six things: its size, whether it is padding and to what, whether it leaves (`B`, `RET`, `ERET`), its goal if it is a branch, the 14 or 19 bits if it is one that may be replaced, and the constant that it needs. The fields `scratch`, `again` and `mark` are not used here, but in [the last step](#where-the-program-may-be-stopped). The site's check runs it with the formulas of the reference page, and compares the bytes with those of `glossasm` and of the compiler.

{{code docs/internals/gen/arm64enclayout.gl Arm64enclayoutOne}}

{{code docs/internals/gen/arm64enclayout.gl Arm64enclayoutOne.length}}

{{code docs/internals/gen/arm64enclayout.gl arm64enclayoutPools}}

{{code docs/internals/gen/arm64enclayout.gl arm64enclayoutReach}}

Goals are kept as pointers to instructions, not as numbers. An instruction that is added between two others then needs no correction anywhere else.

## Symbols and relocations

An address of another [[symbol]] is not known before the [[linker]] has placed everything. The assembler writes the words with zeros where the address belongs, and a [[relocation]] that says what to put there. An address in arm64 code takes two instructions: `ADRP` gives a page of 4096 bytes by its distance from the page of the instruction, and the second adds the place in the page. One relocation of 8 bytes stands for both.

{{check arm64enc-relocs}}
| Instruction | Type | Size | What the linker writes |
|---|---|---|---|
| `BL ·f(SB)` | `R_CALLARM64` | 4 | the distance, 26 bits. A `B` to a symbol has the same |
| `BL (R1)` | `R_CALLIND` | 0 | nothing: it says that a call is here, for the check of the stack |
| `MOVD $·x(SB), R1` | `R_ADDRARM64` | 8 | the page, and the place in it into an `ADD` |
| `MOVBU ·x(SB), R1` | `R_ARM64_PCREL_LDST8` | 8 | the page, and the place into the load |
| `MOVHU ·x(SB), R1` | `R_ARM64_PCREL_LDST16` | 8 | the same, in units of 2 |
| `MOVWU ·x(SB), R1` | `R_ARM64_PCREL_LDST32` | 8 | in units of 4 |
| `MOVD ·x(SB), R1` | `R_ARM64_PCREL_LDST64` | 8 | in units of 8 |
| `MOVD ·x+4(SB), R1` | `R_ADDRARM64` | 8 | 4 is no multiple of 8: `ADRP`, `ADD` and a load |
| `MOVD ·tls(SB), R1` | `R_ARM64_TLS_LE` | 4 | the offset of a variable of the thread |
| `-shared MOVD ·tls(SB), R1` | `R_ARM64_TLS_IE` | 8 | the page and place of a table's entry with that offset |
| `-dynlink MOVD $·x(SB), R1` | `R_ARM64_GOTPCREL` | 8 | the page and place of a table's entry with the address |
| `DWORD ·x(SB)` | `R_ADDR` | 8 | the address, as data |

The offset of the relocation is the pc of the first word, the symbol is that of the operand, and the number to add is the operand's offset. They are written in the order of the instructions. The compiler may have put relocations of size 0 before them, which only say what a function uses. [The reference page](../ref/relocations.md#types-that-change-bytes) has the formulas.

**Two instructions or three.** The row for a load from a symbol says 12 bytes: `ADRP`, `ADD`, load. The load can do the addition itself if the place in the page is a multiple of its size, and then the size is 8. The size of the address is not known, but this much of it is:

1. The number that is added to the symbol must be a multiple of the size.
2. If the symbol's record has an alignment, it must be at least the size. If it has none, which is a 0, the linker chooses one that is large enough for an object of that size, and all is well.

The answer is needed twice, for the size of the row and for the words. Ask one function both times. If the two disagree, every pc after the instruction is wrong, and every branch over it goes to the wrong place.

Both apply to the loads and stores of integers, `FMOVS` and `FMOVD`, and nothing else. `FMOVQ` and the vector forms always take three.

**Labels.** `ADR` takes the address of a label in the same function, without a relocation. `ADRP` with a label is refused. It would need the number of the page, and the assembler could count pages only from the start of the function. That is right only if the function starts at a multiple of 4096, which nothing ensures.

**Tables of jumps.** A `match` over many numbers may load the address of its arm from a table ([[5.4]]). The table is a symbol of its own. When the places are final, the assembler writes into it, for each entry, the function's symbol and the pc of the arm, as a relocation `R_ADDR` of 8 bytes.

In `main` there are five calls, four addresses, and the number 3.14 three times:

{{dump asm main :: rel 116 :: $ | rel 116+8 | The relocations of `main` that change bytes. The load at 116 is the 3.14 that `area` needs, from the copy of `area` in the loop.}}

## Where the program may be stopped

The runtime can stop a [[task]] with a signal at nearly any instruction, to let another run or to collect garbage ([[8.15]]). It then makes the task look as if it had called a function, and that uses `R27`. A sequence that has put something into `R27` must not be stopped in the middle, or it has to be begun again.

The assembler knows where that is, and marks it. A mark says what holds from a pc on until the next:

| Mark | Meaning |
|---|---|
| -1 | the program may be stopped anywhere |
| -2 | it may not be stopped |
| -3, -4 | it may be stopped, and goes on from the start of the sequence |

An instruction whose text names `R27` gets -2. The assembler looks at `from`, `reg` and `to`, at the base of an address and at both registers of a pair, but not at an index or at a shifted register. An instruction that uses `R27` only by itself, and has more than one word, gets -3 or -4: its operands are unchanged until its last word, so it can be done again. The two values alternate, so that two such sequences side by side can be told apart. The rows with [`NOTUSETMP`](../ref/arm64.md#the-rows) need none of this, since they have several words and do not use `R27`.

The list may have marks of its own, `PCDATA $0, $-2`, as the [[prologue]] has. Between -2 and the next one nothing is added.

{{code docs/internals/gen/arm64enclayout.gl arm64enclayoutMarks}}

`scratch` is set for the first kind of instruction and `again` for the second. How the marks are stored is in [[5.16]].

## What it costs

The first step and the last go through the list once each, and step 2 once for a function that has no branch to replace. Each replaced branch costs one more round over the whole function, and each constant a search through those that wait. Both are quadratic, and neither is felt: of the 51,358 functions of the tree for linux/arm64 none has more than two such branches or six constants.

## The first version

Start with [the steps in order](#the-order-of-the-work) and these pieces: 12 bits with and without the shift, `MOVZ`, `MOVN` and `MOVK`, relocations, and `B`, `CBZ` and `BEQ` within reach. Patterns of bits are needed soon, because compiled code is full of them; a first version may load the constant in four moves instead, and its programs run. They only have other bytes.

What can wait is the pool, the replaced branches and the marks. Leave a refusal in their place. A branch that is too far and is cut to its bits goes somewhere else in the function, and the program does something that no one can explain.

Without marks nothing goes wrong until the runtime stops tasks by signals. Mark every function with -2 until then.

## Testing yours

- **Patterns.** Make all 5,334 and 1,302 from the four steps, and see that your encoder's fields decode to the number again. Then compare all of them with `glossasm`, in one file of `AND $c, R1, R2`. Try each number plus one, too: most are no patterns.
- **Constants.** Every number with quarters from `0000`, `0001`, `ffff`, `fffe` and `5678` is 625 constants, and reaches every line of the list but the third. For that one, take patterns and change a quarter.
- **Offsets**, for each size and for pairs: 255, 256 and 257, -256 and -257, 4095 and 4096, `4095 * s` with one unit more and less, `0xfff000 + 4095 * s` with the same, and all of them plus 1.
- **The pool**: a value used twice; the same value first from a load and then from an address, and the other way round; a function that ends in an `ADD`; one with a mark after its `RET`; and one of 600 KiB, with a use at its start and one at its end.
- **Limits of branches**: a function with `TBZ` over 8,187 to 8,192 `NOOP`s, forward and back, and with `CBZ` over 512 times `PCALIGN $2048`.
- **Padding** after a branch that is replaced.
- **Functions of the tree**, all of them. `glossasm -S` and the compiler's `-S` print the pc of each instruction, those that the assembler has added among them, so the first line that differs is the cause.
