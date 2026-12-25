title: Processors and the scheduler, field by field
tab: Scheduler records
chapter: R.31
place: 2
need: Reference. Offsets, sizes, writers and readers are made from the source each time the site is; what a field holds is written by hand.
search: Every field of the Gloss runtime's record of a processor (p), of what all threads share (schedt), of queues of tasks and of timers, with offsets for each machine, what it holds, and the functions that write and read it.

A thread needs a [[processor]] to run tasks: a record of the type `p` with a queue of tasks, spans to allocate from and work for the collector, all of which only one thread uses at a time. What the threads have to share is in one variable, `sched`. [[8.12]] explains the search for work that uses both.

[Tasks and threads, field by field](task-records.md#how-to-read-the-tables) says how to read the columns.

{{table records | Processors and the scheduler}}

The offsets in `p` are the same on all machines. Its size is not: the last field has room for the vector registers of a stopped task, 512 bytes on arm64 and 2112 on amd64. It is the last field, so nothing after it moves. Assembly uses its offset, that of `wbBuf`, and that of `m.p`, by the names of the [[assembly header]].

The queue `runq` is a ring of 256 entries between `runqhead` and `runqtail`, two numbers that only grow and are taken modulo 256. The owner alone writes the tail and the entries. Head and tail are read and written by atomic operations, in the order that [[8.11]] gives, and this order is what makes taking tasks from another processor's queue safe.

{{table scheduler-fields}}

## The states

{{table record-values | Processor states | Timer states}}
