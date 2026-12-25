title: Memory, field by field
tab: Heap records
chapter: R.31
place: 3
need: Reference. Offsets, sizes, writers and readers are made from the source each time the site is; what a field holds is written by hand.
search: Every field of the Gloss runtime's records of the heap: mheap, arenas, spans, their marks, the caches for each class and processor, the page allocator, special records such as finalizers, and the collector's work, with offsets for each machine, what it holds, and who writes and reads it.

The heap is made of [[spans]], and what is known of each is in a record of the type `mspan`. The rest of these records exist to find the right span: for an address, for a size, for a processor, or for the sweep. [[8.2]] and [[8.3]] explain how they work together, and [[8.18]] and [[8.19]] what the collector does with them.

[Tasks and threads, field by field](task-records.md#how-to-read-the-tables) says how to read the columns.

{{table records | Memory}}

None of these records is an object of the heap that it describes. `mheap_` is a variable, and the others come from allocators of its own, `fixalloc` for the most part, which ask the system for memory. So the collector does not look at them, and a pointer from one of them to an object keeps nothing alive.

`mheap` differs between the machines because of the cache's lines, which the runtime takes to be 128 bytes long on arm64 and 64 on amd64. Everything after the first field that is filled up to a line has two offsets.

What is not a record of its own is not here: the variables `work`, `gcController` and `scavenge` with the numbers of a collection, which [[8.18]], [[8.19]] and [[8.20]] explain, and the records of profiles and of the tracer.

{{table heap-fields}}

## The states of a span, and the kinds of special records

A special record is found by the object's offset in its span and its kind. The list of a span is sorted by both, in this order, and the numbers are chosen for it: `_KindSpecialTinyBlock` has to come before those for finalizers and cleanups.

{{table record-values | Span states | Kinds of special records}}
