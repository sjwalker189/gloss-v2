title: System calls
tab: System calls
chapter: R.35
place: 1
need: Reference. The numbers, names and callers are made from the source each time the site is; what a call is for is written by hand.
search: The system calls that the Gloss runtime makes on Linux, with their numbers on arm64 and amd64, the functions of the system library that it calls on macOS, the functions of the package syscall, and all numbers of calls that it names.

The runtime needs memory, threads, a clock, and a way to sleep and to be woken. All of it comes from the kernel. On Linux the runtime calls the kernel itself, and on macOS a library of the system, since Apple changes the numbers of the calls and not the names in the library. [[S.1]] and [[S.2]] explain both ways.

## How a call is made on Linux

| | arm64 | amd64 |
| --- | --- | --- |
| Instruction | `SVC` | `SYSCALL` |
| Number of the call | R8 | AX |
| Arguments, in order | R0, R1, R2, R3, R4, R5 | DI, SI, DX, R10, R8, R9 |
| Result | R0, R1 | AX, DX |
| What the call destroys | R0, R1 | AX, DX, CX, R11 |

A result from -4095 to -1 is an error, and its number is the result with the sign turned. This is the function for all calls that are written in Gloss, for arm64 and for amd64:

{{assembly runtime/lib/internal/runtime/syscall/linux/asm_linux_arm64.s Syscall6 | `Syscall6` on arm64, with the arguments on the stack: ABI0.}}

{{assembly runtime/lib/internal/runtime/syscall/linux/asm_linux_amd64.s Syscall6 | `Syscall6` on amd64, with the arguments in Gloss's registers. The number is in AX already, and the last two arguments are where they have to be.}}

The runtime itself makes these calls. The numbers differ between the machines, because amd64 kept its old ones. *Called in* names the functions, in assembly where the call has one of its own.

{{table linux-calls}}

## How a call is made on macOS

Each function has a few lines in assembly that take the arguments from a record and call the library by C's rules, on the thread's own stack. A function that can fail returns -1, and its error is at the address that `__error` gives. All of them are in `/usr/lib/libSystem.B.dylib`.

{{table macos-calls}}

## The calls of the package syscall

`std` opens files and sockets through the package `syscall`. The functions below do nothing but make one call: they turn texts into C's, put the arguments in order, and make an `Errno` of the error's number. *Scheduler* says whether the scheduler is told before the call: if so, the task's processor can be given to another thread while the call lasts, and if not, the call is one that does not wait.

{{table std-calls}}

## All numbers

These are the numbers that the package names. Most are never used, and on macOS no function uses them: a program can give one to `syscall.Syscall`, which goes through the library's function `syscall` there.

{{table call-numbers}}

## What holds this page

The names and the numbers are those of the runtime's files. Programs with the first two tables have run on both systems, and a wrong number for `mmap` or `clone` would keep them from starting. That says nothing of the calls of the last two tables, which nobody makes here. They were once compared with the headers of macOS and of Linux on arm64, on 26 December 2026, and all those that the headers have were equal.

To test your own numbers, compile a program in C that includes `sys/syscall.h` and compares each `SYS_` name with yours.
