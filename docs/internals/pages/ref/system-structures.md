title: Errors, constants and structures of the systems
tab: System structures
chapter: R.35
place: 2
need: Reference. Everything is made from the source each time the site is, and a part is compared with the system's headers.
search: The error numbers of Linux and macOS with their texts, the constants that the Gloss runtime gives to the kernel, and every structure that it and the package syscall exchange with the kernel, with the offset and size of each field on each machine.

What a program and a kernel exchange are numbers and blocks of memory, and both sides have to agree on every bit. In C the headers of the system see to that. Gloss reads no headers: it has the numbers and the structures in its own source, for each of the three machines.

## Errors

A failed call gives a number, and `syscall` makes an `Errno` of it with a text. The numbers 1 to 34 are the same on both systems, except 11: it is EAGAIN on Linux and EDEADLK on macOS, and 35 is the other of the two on each. Above 35 no number has the same name on both. The texts are those of the runtime's own table; it asks no library for them.

{{table system-errors}}

## The runtime's own constants

These are what the runtime itself gives to the calls of [the first table](system-calls.md#how-a-call-is-made-on-linux) and reads from their results. A name begins with `_` where the C name does not.

{{table runtime-constants}}

## The runtime's own structures

The structures for signals are on the page [Signals](signals.md#what-the-handler-is-given). [Tasks and threads, field by field](task-records.md#how-to-read-the-tables) says how to read the columns. The five types `pthread` are filled by the system's library, and only their size matters.

{{table records | Time, events and threads}}

{{table system-fields}}

## The structures of the package syscall

Offsets and sizes are given once where the machines agree, and else for `linux/arm64 / linux/amd64 / darwin/arm64`. A field whose type differs between the machines has a row for each type. *The whole* is the size of the structure with what is unused at its end; a field without a name, `_`, is left out. The rows are in the order of `linux/arm64`, and those that it does not have come after, so for another machine take the rows that have a number for it, in the order of their offsets.

Two sizes are not those of C. `InotifyEvent` has 20 bytes and not 16, because Gloss gives a list of no length at the end of a structure room of its own; the name begins at 16 in both. And `Log2phys_t` on macOS is wrong: C packs `struct log2phys` to multiples of 4, so its fields are at 0, 4 and 12 and it has 20 bytes. No function in Gloss uses it.

{{table std-fields}}

## What holds this page

Where the site is checked on a machine with a C compiler, a program in C compares with the headers of that system the errors, the numbers of signals, the runtime's constants, the sizes of the runtime's structures that C has too, and the structures of the package `syscall`: the size of each, and the offset and the size of each field. So the check compares only the numbers of the machine it runs on. It was run for all three on 26 December 2026.

Left out are ELAST, the last number of a system, since a newer system has more; fields that only fill up; `RawSockaddrAny`, which C does not have; `Ustat_t` and `Fbootstraptransfer_t`, which the headers have no longer; and `Log2phys_t`.
