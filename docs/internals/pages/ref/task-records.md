title: Tasks and threads, field by field
tab: Task and thread records
chapter: R.31
place: 1
need: Reference. Offsets, sizes, writers and readers are made from the source each time the site is; what a field holds is written by hand.
search: Every field of the records of the Gloss runtime for a task (g), its saved registers, a place in a queue (sudog), a deferred call, a panic, a thread (m), a lock, a note, a function value and a channel, with offsets for each machine, what it holds, and the functions that write and read it.

A [[task]] is a record of the type `g`, and a [[thread]] one of the type `m`. The runtime's code in assembly and the compiled code of every function reach into both by offset, and a mistake in one offset is not found by any compiler. [[7.2]] explains how the records work together; these are their fields, all of them.

## How to read the tables

- **Offset** and **size** are in bytes: `unsafe.Offsetof` and `unsafe.Sizeof`, compiled for the three machines. One number is right for all; three are `linux/arm64 / linux/amd64 / darwin/arm64`, and *none* says that a machine has no such field.
- **Written by** are the functions that assign the field or a part of it, or give its address to an operation of `atomic` that writes. A name after `&` only takes its address, or calls a method that may change it; whether that function writes is not decided here, and a field whose readers are given as `-` may be read in this way. A lock and a `note` are always used so.
- **Read by** are all other functions with the field in them, in Gloss and in assembly.
- Both lists begin with the functions that have the most places, and name four. The compiler's checker finds them, over the files of all three machines, so they are complete for code that names the field. Not in them: a record that is assigned or cleared as a whole, and memory reached through a worked-out address. Functions that differ only in the size of the object that they allocate count as one, `mallocgcSmallNoScanSC*`.
- What Gloss does not use is here too, and said to be so: a field moves all those after it.

{{table records | Tasks and threads}}

The order matters in three places. `stack`, `stackguard0` and `stackguard1` are the first fields of a `g`, because the compiler, the assembler and code in C have their offsets 0, 16 and 24 as numbers. `g0` is the first field of an `m`, for C. And what assembly uses besides, such as `g_sched` and `gobuf_sp`, it takes from a header that the compiler writes from the struct ([[assembly header]]), so those fields may move.

A pointer to a `g`, an `m` or a `p` often stands in a field of the type `guintptr`, `muintptr` or `puintptr`. This is a number to the collector, and assigning it needs no [[write barrier]]. All three kinds of record are also in a list that the collector does see, so none is freed too early.

{{table task-fields}}

## The states of a task

{{table record-values | Task states}}

## What holds this page

The offsets and the sizes are the compiler's, and the lists of functions the checker's; a field that is added, moved or taken away changes the page or fails the check. The sentences on what a field holds are written by hand from the source, and no program holds them.

To test your own records, print the offsets with a debugger, `print &((runtime.g*)0)->sched` or its like, and compare.
