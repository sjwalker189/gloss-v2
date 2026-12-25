title: Signals
tab: Table of signals
chapter: R.34
need: Reference. The tables are made from the source each time the site is; the check sends the signals to a program.
search: The signals of Linux and macOS with their numbers, their flags in the Gloss runtime, and what each does to a Gloss program that has not asked for it; the meaning of the flags; and the structures that a signal handler is given, field by field, on arm64 and amd64.

A system tells a program by a signal that a key was pressed, that a timer ran out, or that an instruction could not be done. Each has a number, and the runtime has a table with a row for each: a word of flags and a text. When the program starts, the runtime goes through the table and installs its handler, the same for all signals, and the handler looks into the table again. So the table decides what a signal does. [[8.14]] explains the handler; [[8.15]] one signal, SIGURG, that the runtime sends to itself.

The two systems number their signals differently. 1 to 6, 8, 9, 11, 13 to 15, 21, 22 and 24 to 28 are the same on both, and the order of the rows is that of the numbers, because the number is the index.

## The flags

{{table record-values | Flags of signals}}

## What a signal does

- **Handler** says whether the runtime installs its handler when the program starts. SIGHUP and SIGINT are left alone if they were ignored before, as `nohup` does it.
- **Sent by a program** is what follows if another program sends the signal, or the program itself, and nobody asked for it with `os.signals`. *Ends it* means that the program ends by the signal, and whoever waits for it sees that. A *report* is the text of the signal and the tasks with their stacks. *Nothing* also stands where the handler has a use for the signal: SIGPROF takes a sample if the profile runs, SIGURG stops a task, and 33 on Linux makes a thread repeat a system call.
- **Raised by the processor** is what follows if an instruction was the reason; no instruction raises those with a `-`. The panic comes only if a task was running code that may grow its stack; in the runtime itself, and in C, the program ends with a report. The panic for a bad address is an ordinary one, which `recover` gets, only for an address below 4096. Any other address ends the program, unless the task's field `paniconfault` is set, for which `std` has no function.

The handler asks in this order: is it SIGPROF, or 33 on Linux; is it a request to stop a task; was it raised by an instruction, and does the flag say panic; did somebody ask for it; was it ignored when the program started; does the flag say kill; does it say throw or panic. The first that fits decides, except that a request to stop a task goes on to the next. A fault in the function `abort`, which the runtime calls to end the program, never becomes a panic.

One case is not in the table. A write to a closed pipe raises SIGPIPE, for which the table says *nothing*, and the write fails with EPIPE. If it was a write to the standard output or the standard error, `std` then ends the program by SIGPIPE, as other programs do.

{{table signals}}

## What the handler is given

The kernel calls the handler with three arguments: the number, the address of a `siginfo`, and that of a `ucontext`. The runtime changes the program counter and other registers in the `ucontext` to make a panic of a fault. When the handler returns, the thread goes on with what stands there. So these structures have to agree with the kernel's to the byte. [Tasks and threads, field by field](task-records.md#how-to-read-the-tables) says how to read the columns, and *none* that a machine has no such structure.

{{table records | Signals}}

The vector registers of `neonstate64` need an alignment of 16 in C, so there it ends with 8 more unused bytes, and with it `mcontext64`. The runtime has only their address and never copies one, and the offsets are the same.

{{table signal-fields}}

## What holds this page

The check runs a program that sends every signal to a copy of itself, on the machine of the check, and compares what becomes of it with the column *Sent by a program*: signals 1 to 31 on macOS and 1 to 64 on Linux. Those that stop a program from a terminal are also right if they do nothing, since the check may have no terminal. The numbers and the sizes of the structures are compared with the headers of the system where there is a C compiler, but `sigactiont`, `ucontext` and what is in it on Linux are not: the C library has other ones than the kernel. Their offsets and sizes were compared once with the headers of the kernel itself, `asm/ucontext.h` and `asm/sigcontext.h`, for both machines, on 26 December 2026, and were equal. Handlers and the last column are worked out from the flags and not run.

This is the program, and it can test a runtime of your own:

{{code docs/internals/running/signals.gl main}}

{{code docs/internals/running/signals.gl outcome}}
