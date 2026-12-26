title: Where a field is
tab: Laying out a record
chapter: 7.2
place: 1
need: Required. The steps are those of every struct, and the runtime cannot do without the few offsets that are fixed.
search: How the offsets of the fields of a struct follow from their types, step by step, with the records of the Gloss runtime for tasks, threads and processors as the example: the sizes and alignments of all types, the odd cases, and the offsets that the compiler and the assembly rely on.

{{contract-steps g linux/arm64 stack atomicstatus | The start of `g`, the record of a task. Each field begins at the end of the one before it, or at the next multiple of its alignment.}}

The runtime has a record for each [[task]], [[thread]] and [[processor]], and one more for what they share. [The next page](together.md) says what is in them and how they hold each other. This one is about something smaller: at which byte a field is.

In a program nobody asks. The compiler knows, and `x.f` is right. But these records are also used where no compiler helps. The first instruction of nearly every function compares the stack pointer with a number in the record of the task. The compiler writes this instruction, for a program that never saw the type `g`. The assembly that changes from one stack to another stores six registers into it. A debugger reads it from outside. If one of them has an offset of yesterday, the processor reads the neighbour of the field, and nothing says so.

## The size of a type

Every type has a size and an [[alignment => 3.14]]: a value of it begins only at addresses that are a multiple of the alignment. On all machines of Gloss an address has 8 bytes.

{{check contract-plain}}
| Type | Size | Alignment |
| --- | --- | --- |
| `bool`, `i8`, `u8`, `byte` | 1 | 1 |
| `i16`, `u16` | 2 | 2 |
| `i32`, `u32`, `rune`, `f32` | 4 | 4 |
| `i64`, `u64`, `int`, `uint`, `uintptr`, `f64` | 8 | 8 |
| `rawptr`, `*T`, `?*T`, `Map<int, T>`, `fn(int) bool` | 8 | 8 |
| `string`, `any`, `error` | 16 | 8 |
| `List<T>` | 24 | 8 |

- `?*T` is a pointer or `None`, and one word: 0 if there is none.
- A type with a name of its own, `type guintptr uintptr`, is as large as the one it is made of.
- An array has the alignment of its elements, and n times their size. The elements stand without gaps, since a size is always a multiple of the alignment.
- A struct is laid out by the steps below, and its size and alignment count for a field of that type.
- Any other enum is a struct of slots for the values, and the tag, a `u8`, after them: [the page on calls](calls.md#the-facts-of-a-type) has the rule in short. None of the four records holds one.
- A struct without fields has the size 0 and the alignment 1.

## The steps

```pseudo | The offset of each field of a struct, and the struct's own size and alignment. The fields are taken in the order of the source, those named _ too.
place(fields):
    end <- 0; most <- 1
    for each field f:
        f.offset <- up(end, f.alignment)
        end <- f.offset + f.size
        most <- the larger of most and
                f.alignment
    if end > 0 and the last field has
            the size 0:
        end <- end + 1
    size <- up(end, most)
    alignment <- most

up(n, a):
    the least multiple of a that is >= n
```

The compiler never changes the order. Two `bool` with an `i64` between them take 24 bytes, and side by side in front of it 16. This is why `g` has its many `bool` in one row.

Four cases are easy to get wrong:

- **The end is rounded up.** The size is a multiple of the alignment, so that in an array each element is aligned. The fields of `gQueue`, two addresses and an `i32`, take 20 bytes, and it is 24 long.
- **A last field without bytes** costs one byte, and with the rounding often eight. Its address would else be the end of the struct, which may be the start of another object, and a pointer to it would [[keep that one alive => 8.18]]. A field without bytes anywhere else costs nothing, but its alignment counts: `Array<uintptr, 0>` as the first field aligns a struct to 8.
- **A struct without any bytes** has the size 0, and no byte is added.
- **A struct inside another** is a unit. Its own padding stays, and no field of the outer one is put into it.

{{contract-steps p linux/arm64 id oldm | The start of `p`. `sysmontick` and `pcache` are structs of 24 bytes, and stand in it as they are.}}

There is one exception, for 32-bit machines: a type of the name `align64` in `internal/runtime/atomic` and `sync/atomic` has no bytes and the alignment 8. The numbers of 64 bits that atomic operations use contain it. On the machines of Gloss they have this alignment anyway.

## The four records

{{contract-steps schedt linux/arm64 goidgen npidle | The start of `schedt`, of which there is one, the variable `sched`. The `i32` before `mnext` ends at 72, so nothing is left out; the one before `nmfreed` does as well.}}

The reference pages have all fields with their types, in their order: [`g` and `m`](../ref/task-records.md), [`p` and `schedt`](../ref/scheduler-records.md), and most of the types that these hold by value. `pthreadmutex` and `pthreadcond`, in the `mOS` of macOS, are with [the structures of the system](../ref/system-structures.md). A name with a dot in it, such as `mspancache.len` or `chain.tail`, is a field of a struct without a name: lay out the fields with the same first part as a struct of their own, and count it as one field of the record. These are the types that have no table there, at whatever depth:

{{table contract-sizes}}

Three arrays have a name for their length:

{{check contract-lengths}}
| Name | Length | In |
| --- | --- | --- |
| `tlsSlots` | 6 | `m.tls` |
| `wbBufEntries` | 512 | `wbBuf.buf` |
| `gc.NumSizeClasses` | 68 | `gcWork.stats` |

With these the steps give every offset on every machine. Where do the machines differ?

- `m` holds an `mOS`, whose fields are the system's: 24 bytes on Linux and 128 on macOS. `sigset` has 8 bytes on one and 4 on the other, but the next field begins at a multiple of 8, so nothing moves before `mOS`. All that stands after it is 104 bytes further on macOS.
- `p` ends with room for the vector registers of a stopped task, 512 bytes on arm64 and 2,112 on amd64. Nothing stands after it, so only the size of `p` differs.
- `g` and `schedt` are the same on all three.

Your own records need not be these. A runtime works with any fields in any order, if everyone who reads them uses the same offsets. Only what follows is fixed.

## The fixed places

The compiler has two offsets of `g` as numbers, 16 and 24, in the code that [[begins each function => 5.8]]. It has them for every program and does not read the runtime for it.

```layout 48 | The start of `g`. The compiler relies on the second and the third row.
16 stack : `lo` and `hi`, the bounds of the stack
8 *stackguard0 : 16. The start of a function compares the stack pointer with it
8 *stackguard1 : 24. The same for functions marked `@systemstack`
8 _panic
8 _defer
```

`g0` is the first field of `m`, at 0, for C code that starts a thread. The rest of what assembly uses it gets by name. While the compiler compiles a package with assembly it writes the [[assembly header]] `go_asm.h`, with a line for each struct and each constant that the package declares outside of functions:

| Line | For |
| --- | --- |
| `#define g__size 464` | the size of each struct |
| `#define g_sched 56` | the offset of each field but `_` |
| `#define const_stackGuard 928` | each constant that is no floating-point number |

The assembler reads this file after it, so `MOVD (g_sched+gobuf_sp)(g), R0` is always right. Structs with type parameters are not in it. These are the names that the runtime's assembly uses of the records of this chapter:

{{check contract-assembly}}
| Record | On both | On arm64 only | On amd64 only |
| --- | --- | --- | --- |
| `g` | `m` `sched` `secret` `stack` `stackguard0` `stackguard1` `syscallsp` | | |
| `stack` | `lo` `hi` | | |
| `gobuf` | `sp` `pc` `g` `ctxt` `bp` | `lr` | |
| `m` | `g0` `morebuf` `procid` `gsignal` `curg` `p` `ncgo` `cgoCallersUse` `cgoCallers` `vdsoSP` `vdsoPC` | | `tls` |
| `p` | `wbBuf` `xRegs` | | |

```layout 48 of=runtime/lib/runtime2.gl:gobuf | `gobuf`: the registers of a task that does not run. All others are lost when a task stops in a call, and were saved by the function that made the call.
8 sp : the stack pointer
8 pc : where to go on
8 g : the task, as a number
8 ctxt : the closure register
8 lr : the link register of arm64
8 bp : the frame pointer
```

One record needs a certain address besides. A [[lock of the runtime => 7.7]] keeps the address of the first thread that waits for it in the bits of a number from bit 10 on, and other things in the lower ones. So an `m` in the heap has to begin 8 bytes after a multiple of 1,024. It is allocated as a struct with padding, 2,040 bytes long in all, which with the [[header of an object => 8.3]] of 8 bytes is just the [[size class]] of 2,048.

## How to test your own

- Print the offsets with a program: `unsafe.offsetof(x.f)` and `unsafe.sizeof(x)`, in a package that can name the type, or read `go_asm.h`, which `glossc -asmhdr FILE` writes for any package.
- For the steps, make structs at random from types of all sizes, with empty ones among them and at the end. The check of this page does so for some 130, and lays out every record of the runtime with its more than 500 fields, on three machines.
- In a debugger, `p &((runtime.g*)0)->sched` or its like gives the offset in a finished program. If it differs from the number in your assembly, the header was not made again.
