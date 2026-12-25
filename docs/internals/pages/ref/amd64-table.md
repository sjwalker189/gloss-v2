title: amd64 instructions: the tables
tab: amd64 instruction tables
chapter: R.23
place: 2
need: Reference, for a reader who builds for amd64. The tables are made from the assembler's source each time the site is.
search: Every amd64 instruction of Gloss's assembler without VEX and EVEX: its list of forms, its prefix and the bytes of its row, and the lists of forms with the operands and the case of each line.

[The page on amd64's encoding](amd64.md) says how these two tables are used. In short: an instruction's row names a list of forms, the first line of the list that takes the operands gives the case, and the case's formula says how the row's bytes and the operands are written.

## Lists of forms

The order of the lines matters, for the first that fits is taken. `yaddl` has a line for a constant of one byte before that for `AX`, so `ADDL $5, AX` has three bytes and not five. Its line for `AX` stands before that for any register, so `ADDL $1000, AX` has five bytes and not six.

The column *Bytes* says how many bytes of the row belong to the line. The row is shared out from its start: the line's own bytes begin after those of the lines before it. In a row that starts with `0F` each line has one more. So for `BTQ`, with the list `ybtl` and the row `0f ba 04 0f a3`, the first line has `0f ba 04` and the second `0f a3`.

{{check amd64-bytes}}
| Instruction | Bytes | Line |
| --- | --- | --- |
| `ADDL $5, AX` | `83 c0 05` | `yaddl`, 1 |
| `ADDL $1000, AX` | `05 e8 03 00 00` | 2 |
| `ADDL $1000, BX` | `81 c3 e8 03 00 00` | 3 |
| `ADDL AX, BX` | `01 c3` | 4: both 4 and 5 would do |
| `ADDL (BX), AX` | `03 03` | 5 |
| `BTQ $3, AX` | `48 0f ba e0 03` | `ybtl`, 1 |
| `BTQ BX, AX` | `48 0f a3 d8` | 2 |

{{table amd64-forms}}

## Other names

A few instructions have more than one name in the language of the assembler. The first column is the name that the tables use, and that `glossasm -S` prints. For a jump the last one says when it is taken. The instructions that begin with `SET` and `CMOV` end in the same letters as the jumps, `SETHI` like `JHI`, but have no other names. `MOVD` is `MOVQ` and so moves 64 bits, though Intel's `movd` moves 32.

{{table amd64-names}}

## Instructions

The bytes are those of the source. Where a row has fewer than a line asks for, the rest are zero, and some rows end with a zero that means the end of an opcode. Four instructions have no forms. `ADJSP` becomes an addition to `SP`, or a subtraction, before anything is encoded, `END` is the end of a file, and `ENTER` and `FFREE` cannot be used.

{{table amd64-instructions}}
