title: Shared numbers
tab: Shared numbers
chapter: R.28
need: Reference. The numbers are made from the source each time the site is, from two files that have to agree, and are held to the functions in the running program's objects.
search: The numbers that the Gloss compiler, assembler, linker and runtime have to agree on: the funcID of the functions that the runtime treats in a special way, the flags of a function, the tables by program counter (PCDATA), the data of a function (FUNCDATA), and the values for places where a task may not be stopped.

The compiler, the assembler, the linker and the runtime are four programs, and they tell each other about functions by numbers. The numbers stand in `runtime/lib/internal/abi/symtab.gl`, which the first three import too. Code in assembly cannot import it. For it `runtime/lib/funcdata.h` has some of them again, and the site's check compares the two.

A function has a record in the executable, with its `funcID`, its flags, and offsets of its tables. [[Chapter 5.16 => 5.16]] makes the tables, and [[chapter 6.8 => 6.8]] the records.

## Functions that the runtime knows

The runtime has to recognize some of its own functions, on every step through a stack. It compares a byte and not a name. The compiler and the assembler give the number by the function's name, and the number of `Wrapper` to every function that they make to pass a call on.

{{table funcnum-ids}}

*Nothing today* is said where the runtime's code has no test for the number. The numbers have to stay, as long as others do not move.

A wrapper is left out of a trace because no program has it in its text. If it called `gopanic`, `sigpanic` or `panicwrap` it is shown, for then the failure is the wrapper's own.

## Flags of a function

{{table funcnum-flags}}

## Tables by program counter

[[`PCDATA` => PCDATA]] with a number is a table that has a value for each instruction of the function. The assembler has an instruction of this name, `PCDATA $1, $0`, which makes no code: from here on, the table with the number 1 has the value 0.

{{table funcnum-pcdata}}

When the runtime looks at a frame, it has the address that a call returns to. It takes 1 from it, so that it finds the values that held at the call.

### Which check failed

The value in `PanicBounds` is `9 * c + check`. The check compared two numbers, x and y:

{{table funcnum-checks}}

If x is negative, the message has nothing of y. `c` says where the two numbers are, in these bits. x is the first, y the second:

{{check funcnum-bounds}}
| Bits | Meaning |
| --- | --- |
| 0 | the first number is in a register |
| 1 | the second is |
| 2 | if the first is in a register: it has a sign |
| 6 to 3 | the register of the first |
| 6 to 2 | if it is not in one: its value |
| 10 to 7 | the register of the second |
| 11 to 7 | if it is not in one: its value |

### Where a task may be stopped

The values of `UnsafePoint` say what happens if a signal comes to stop the task here. The runtime looks at more than this table: [[chapter 8.15 => 8.15]] has all of its conditions.

{{table funcnum-points}}

## Data of a function

[[`FUNCDATA` => FUNCDATA]] with a number is a symbol with data on the function. The assembler has an instruction for it too, `FUNCDATA $0, sym(SB)`. The numbers are the places in the list of offsets that the function's record ends with. The names are those of the [table of names](symbol-kinds.md#names).

{{table funcnum-funcdata}}

## Limits of the stack

These numbers stand in `runtime/lib/internal/abi`, too, and the compiler's check at the start of a function depends on them.

{{check funcnum-limits}}
| Name | Value | Meaning |
| --- | --- | --- |
| `StackSmall` | 128 | a function with a frame of at most so many bytes compares the stack pointer itself with the limit |
| `StackBig` | 4096 | one with a frame of at most so many compares the stack pointer less the frame. Above it, the subtraction might pass zero, and has a check of its own |
| `StackNosplitBase` | 800 | the bytes that a chain of functions without a check may use |
| `ArgsSizeUnknown` | -0x80000000 | the size of the arguments of a function in assembly that does not say it |
| `MINFUNC` | 16 | the shortest function, in bytes. The table that finds a function by its address counts on it |

## How the page is checked

The numbers are those of the source, and each list has to count up from 0 without a gap. In the objects of the running program, for the three machines, every function has to have the `funcID` of the table by its name, or that of a wrapper, or 0, and every function of the table has to be there, but for `handleAsyncEvent`. No function has another flag. The data with each number of `FUNCDATA` has to have a name of the kind that the table says, and every kind has to occur. *Nothing today* is held to the source of the runtime, and the bits of `PanicBounds` to the shifts of the function that makes it, `BoundsEncode`. What the runtime does with a number, and what stands in the tables, is prose.
