title: The program's tables, field by field
tab: moduledata and functions
chapter: R.30
place: 2
need: Reference. Offsets, sizes and readers are made from the source each time the site is; what a field holds is written by hand.
search: The records that the Gloss linker leaves for the runtime: every field of moduledata, the header of the tables of functions, the record of a function with the tables behind it, inlined calls, stack maps, stack objects and initialization tasks, with offsets, writers and readers.

When a program starts, the runtime knows one address: that of the variable `runtime.firstmoduledata`. The linker has filled it. From there the runtime finds the bounds of the code and of the variables, the types, what to initialize, and for each address in the code its function. [[6.10]] explains how the linker works out each value, [[6.8]] the tables of functions, and [[8.8]] how the runtime walks through them.

[Type descriptors, field by field](descriptors.md#how-to-read-the-tables) says how to read the columns. One more mark is used here: "address of `runtime.text`" means the address of that symbol, which the linker makes.

{{table records | The program's tables}}

The linker writes `moduledata` by position: a number, then the next, without the names of the fields. So the order of the rows is the format. If the runtime's struct changes and the linker does not, everything still compiles and links, and the program fails before its first line.

## Finding a function

`ftab` has an entry for each function in the order of their addresses, and one more for the end. A search in it would take a step for each doubling of the program, and the runtime looks up an address for every frame of every stack that it scans. So `findfunctab`, the [[find-function index]], has a record of 20 bytes for each 4096 bytes of code, and this gives a function that is near:

```pseudo
off = pc - moduledata.text
b = findfunctab[off / 4096]
i = b.idx + b.subbuckets[off % 4096 / 256]
while ftab[i + 1].entryoff <= off
    i = i + 1
f = pclntable + ftab[i].funcoff
```

No function is shorter than 16 bytes, so the loop makes 16 steps at most.

## The record of a function

`_func` has 44 bytes, and what follows it is as long as its counts say: `npcdata` offsets of tables, and `nfuncdata` offsets of data. The next record begins at the next multiple of 8. The table itself is filled up to a multiple of 8, as the other four are.

{{dump function area plain | npcdata, nfuncdata, none | The record of `area`, compiled without optimization, so that the function is there. One table by program counter follows it, and six offsets of data, three of which are none.}}

## The records

{{table module-fields}}

## What holds this page

The check of the site links the running program for Linux on both machines and reads the file with the offsets of this page. Each field that is said to be the address of a symbol has that address; each list has a room equal to its length, and those said to be empty are. The header leads to the same five tables as `moduledata`. Then it goes through the whole table of functions: every record begins where the rule above puts it after the one before, the last one ends with the table, and the buckets lead from the first and the last byte of every function to its record. At least nine in ten functions have the address of the symbol with their name; the others share a name, or have none in the symbol table.

A program for macOS has the same records, but its file has links for the loader in place of addresses, and the check does not read it. The other columns are prose, and nothing holds them.

To test your own linker, do the same with its output, and then start it: the runtime itself checks the header and that the addresses in `ftab` never fall (`moduledataverify1`).
