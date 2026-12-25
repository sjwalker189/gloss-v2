title: Errors, constants and structures of the systems
tab: System structures
chapter: R.35
place: 2
need: Reference. Everything is made from the source each time the site is, and a part is compared with the system's headers.
search: The error numbers of Linux and macOS with their texts, the constants that the Gloss runtime gives to the kernel, and every structure that it and the package syscall exchange with the kernel, with the offset and size of each field on each machine.

What a program and a kernel exchange are numbers and blocks of memory, and both sides have to agree on every bit. In C the headers of the system see to that. Gloss reads no headers: it has the numbers and the structures in its own source, for each of the three machines.

## Errors

A failed call gives a number, and `syscall` makes an `Errno` of it with a text. The numbers up to 34 are the same on both systems, except 11 and 35: on Linux 11 is EAGAIN and 35 EDEADLK, and on macOS it is the other way round. The texts are those of the runtime's own table; it asks no library for them.

{{table system-errors}}

## The runtime's own constants

These are what the runtime itself gives to the calls of [the first table](system-calls.md#how-a-call-is-made-on-linux) and reads from their results. A name begins with `_` where the C name does not.

{{table runtime-constants}}

## The runtime's own structures

The structures for signals are on the page [Signals](signals.md#what-the-handler-is-given). [Tasks and threads, field by field](task-records.md#how-to-read-the-tables) says how to read the columns. The five types `pthread` are filled by the system's library, and only their size matters.

{{table records | Time, events and threads}}

{{table system-fields}}

## The structures of the package syscall

Offsets and sizes are given once where the machines agree, and else for `linux/arm64 / linux/amd64 / darwin/arm64`. A field whose type differs between the machines has a row for each type. *The whole* is the size of the structure with what is unused at its end; a field without a name, `_`, is left out.

{{table std-fields}}

## What holds this page

Where the site is checked on a machine with a C compiler, a program in C compares the errors, the numbers of signals, the runtime's constants, and the sizes of the runtime's structures that C has too, with the headers of that system. So the check compares only the numbers of the machine it runs on. ELAST is left out: it is the last number of a system, and a newer system has more. The structures of the package `syscall` have the offsets that the compiler gives them, and nothing compares these with C's.
