title: Sizes and comparison classes
tab: Sizes and classes
need: Required.
chapter: 3.14
place: 1
search: How the Gloss back end works out the size and the alignment of every type, the offsets of struct fields with their padding, the extra byte after a last field without a size, the class that says how two values are compared, and how sizes of types that contain themselves are put off with a stack.

```layout 40 of=docs/internals/running/btypes.gl:Node | A `Node` in memory: `struct Node { at: Point, next: ?*Node, near: List<Node> }`.
8 at : a `Point`: two numbers of 4 bytes
8 next : an `Option` that is one pointer
24 near : an address, a length and a capacity
```

To load `n.next` the machine has to be given a number: 8 bytes after the beginning of `n`. The program says nothing of 8. The back end works it out from the types of the fields, and with it the size of a `Node`, so that the next one in an array can be found and enough memory is asked for.

A processor reads eight bytes fastest at an address that is a multiple of eight, and some instructions need it. So each type has an **alignment**: a value of the type stands only at multiples of it. Alignments are 1, 2, 4 and 8, and never more, also for types of 16 bytes.

What comes in is a type, as [the chapter before](types.md) describes it. What goes out are six numbers in its record: the size, the alignment, the comparison class, the reach of its pointers, which is [the subject of the next page](pointers.md), and two numbers of registers. For a struct each field gets its offset. One function, `calcSize`, does all this at once.

## Types without parts

Three constants describe a machine: `P`, the size of an address, `R`, the size of a register, and `M`, the limit for sizes. The first two are 8 and `M` is 2^50 on all machines that Gloss has: `linux/arm64`, `linux/amd64` and `darwin/arm64` give the same result for every type on this page. The rules are written with the names all the same, so that they can be tried with other numbers.

{{check btypes-layouts}}
| Type | Size | Alignment | Class | Whole registers | Float registers |
| --- | --: | --: | --- | --: | --: |
| `bool` | 1 | 1 | `MEM` | 1 | 0 |
| `u8` | 1 | 1 | `MEM` | 1 | 0 |
| `i16` | 2 | 2 | `MEM` | 1 | 0 |
| `i32` | 4 | 4 | `MEM` | 1 | 0 |
| `i64` | 8 | 8 | `MEM` | 1 | 0 |
| `int` | 8 | 8 | `MEM` | 1 | 0 |
| `f32` | 4 | 4 | `FLOAT32` | 0 | 1 |
| `f64` | 8 | 8 | `FLOAT64` | 0 | 1 |
| `complex64` | 8 | 4 | `CPLX64` | 0 | 2 |
| `complex128` | 16 | 8 | `CPLX128` | 0 | 2 |
| `rawptr` | 8 | 8 | `MEM` | 1 | 0 |
| `*i32` | 8 | 8 | `MEM` | 1 | 0 |
| `*noalg {x: i32}` | 8 | 8 | `NOALG` | 1 | 0 |
| `chan i32` | 8 | 8 | `MEM` | 1 | 0 |
| `Map<i32, i32>` | 8 | 8 | `NOEQ` | 1 | 0 |
| `fn(i32)` | 8 | 8 | `NOEQ` | 1 | 0 |
| `string` | 16 | 8 | `STRING` | 2 | 0 |
| `any` | 16 | 8 | `NILINTER` | 2 | 0 |
| `error` | 16 | 8 | `INTER` | 2 | 0 |
| `List<i32>` | 24 | 8 | `NOEQ` | 3 | 0 |

- `int`, `uint` and `uintptr` have the size `P`. Of the numbers, only those of 8 bytes and `complex128` have the alignment `R`; the others have their own size, but `complex64` has 4.
- An address of any kind has the size and the alignment `P`: pointers, functions, maps and channels.
- A string is two words, an interface two and a slice three, with the alignment `P`.
- `noalg` stands here for the flag [`typeNoalg`](types.md#the-record), which no program can set. A pointer to a type that has it has the flag too, and so the class `NOALG`. The other columns are the same for every pointer.
- On a machine with registers of 4 bytes a whole number of 8 bytes would take `8 / R` registers.

The registers are for passing the value to a function, and [[4.1]] teaches that. They are counted here because the count is a sum over the parts, like the size.

## Structs

The fields stand in the order of the source. The compiler does not move them, so whoever writes `{a: u8, b: i64, c: u8}` pays 24 bytes for 10.

```pseudo | The layout of a struct t. round(n, a) is the next multiple of a from n on: (n + a - 1) and not (a - 1), since a is a power of two. To refuse is to report an error: nothing is compiled then.
F <- M, but 2^31 - 1 if M < 2^32
at <- 0; most <- 1
if t is named align64, and its package
        is sync/atomic or
        internal/runtime/atomic:
    most <- 8
for each field f, in order:
    calcSize(f.type)
    at <- round(at, f.type.align)
    f.offset <- at
    at <- at + f.type.size
    if at >= F: refuse
    most <- the larger of most and
            f.type.align
if at > 0 and the last field has size 0,
        and its note is not that of
        the tag of an enum:
    at <- at + 1
t.size <- round(at, most)
if P = 4 and t.size >= 2^31: refuse
t.align <- most
registers <- the sums over the fields,
    but both 255 if one is above 255
```

{{check btypes-layouts}}
| Type | Offsets | Size | Alignment |
| --- | --- | --: | --: |
| `Point` | 0, 4 | 8 | 4 |
| `{a: u8, b: i64, c: u8}` | 0, 8, 16 | 24 | 8 |
| `{b: i64, a: u8, c: u8}` | 0, 8, 9 | 16 | 8 |
| `{a: u8, b: i32, c: i16}` | 0, 4, 8 | 12 | 4 |
| `{}` | | 0 | 1 |
| `{a: i64, z: {}}` | 0, 8 | 16 | 8 |
| `{a: u8, z: {}}` | 0, 1 | 2 | 1 |
| `{z: {}, a: i64}` | 0, 0 | 8 | 8 |
| `{z: {}}` | 0 | 0 | 1 |
| `{z: Array<i64, 0>}` | 0 | 0 | 8 |
| `{a: i32, z: Array<i64, 0>}` | 0, 8 | 16 | 8 |

**The end of the last field is not yet the size.** The size is a multiple of the alignment, so that in an array each element is aligned when the first is.

**The byte after a last field without a size.** A program can take the address of the field `z` in `{a: i64, z: {}}`. Without the extra byte that address would be the end of the struct, and so the beginning of whatever lies behind it in the heap. The collector would see a pointer to that other object and keep it. With the byte the address stays inside. The byte is rounded up to a whole alignment, so it costs 8 here. A struct in which nothing has a size needs no byte. The tag of an enum that is stored as a pointer has no size either, but nobody can take its address, and the note of the field, `gloss:"enum"`, says so.

A field may have an alignment without a size, as `Array<i64, 0>` does, and it counts. The first field of every enum is one like that.

The struct `align64` has a rule by its name, since structs with counters of 64 bits have a field of it, and the instructions on such a counter need the alignment 8 whatever `R` is. The type has no fields and no size.

The limit `F` is another than `M` on small machines only, because the descriptor of a struct has offsets of 31 bits there. It also means that a machine with an `M` below 2^31 would not hold structs to it.

## Arrays

```pseudo | The layout of an array t of n elements of the type e.
calcSize(e)
if e.size > 0
        and n > (M - 1) / e.size:
    refuse
t.size <- e.size * n
if P = 4 and t.size >= 2^31: refuse
t.align <- e.align
registers <- none if n = 0,
    those of e if n = 1, else 255 and 255
```

The elements of an array follow each other without a gap, since the size of each is a multiple of its alignment already. An array of more than one element is never passed in registers: `a[i]` with an `i` that is not known until run time would have to choose a register by a number.

## The comparison class

`a == b` for two values of `i32` is one instruction. For strings it is not. The bytes of the two values differ if they stand in different memory, though the texts are the same. The bytes of 0.0 and -0.0 differ too, and the two are equal. A struct has to be compared field by field if one field is like that, or if between two fields there are bytes that nobody has set. The **comparison class** says how it is with a type. There are 18 numbers in the source, and `calcSize` gives one of these 11:

| Class | Values are compared |
| --- | --- |
| `MEM` | as bytes, all of them |
| `STRING`, `INTER`, `NILINTER` | by the function for strings, for interfaces with methods, for those without |
| `FLOAT32`, `FLOAT64`, `CPLX64`, `CPLX128` | as numbers: 0.0 is -0.0, and a value that is not a number is not equal to itself |
| `SPECIAL` | by a function that the compiler writes for this type |
| `NOEQ` | not at all |
| `NOALG` | not at all, since a part has the flag [`typeNoalg`](types.md#the-record) |

The hash for a map follows the same classes. [[3.38]] teaches the functions, which are chosen by the class and the size. An enum is `SPECIAL` or `NOEQ`, since its first field is called `_`, and by the rule below that is never `MEM`. The function for it looks at the tag, and compares only the slots of that variant.

```pseudo | Raising the class of t to c. It never goes down.
raise(t, c):
    rank: MEM 0;
        STRING, INTER, NILINTER, FLOAT32,
        FLOAT64, CPLX64, CPLX128 1;
        SPECIAL 2; NOEQ 3; NOALG 4
    if rank(c) > rank(t.class):
        t.class <- c
```

```pseudo | The class of t, whatever its kind. A type without parts gets that of the first table on this page.
t.class <- MEM,
    or NOALG if t has typeNoalg

a type without parts:
    raise(t, its class in the table)

array of n elements of e:
    c <- e.class
    if c is MEM, NOEQ or NOALG, or n = 1:
        raise(t, c)
    else if n > 1:
        raise(t, SPECIAL)

struct with one field f, not named _:
    raise(t, f.type.class)

any other struct:
    for each field f:
        c <- f.type.class
        end <- the offset of the next
               field, or the size of t
        if c is MEM and (f is named _ or
                f.offset + f.type.size
                < end):
            c <- SPECIAL
        else if c is not MEM, NOEQ or
                NOALG:
            c <- SPECIAL
        raise(t, c)
```

{{check btypes-layouts}}
| Type | Size | Class |
| --- | --: | --- |
| `Point` | 8 | `MEM` |
| `{}` | 0 | `MEM` |
| `{a: i64, b: u8}` | 16 | `SPECIAL` |
| `{a: i64, _: i64}` | 16 | `SPECIAL` |
| `{_: i64}` | 8 | `SPECIAL` |
| `{s: string}` | 16 | `STRING` |
| `{f: f64}` | 8 | `FLOAT64` |
| `{f: f64, g: f64}` | 16 | `SPECIAL` |
| `{p: Point, n: i64}` | 16 | `MEM` |
| `{a: i64, l: List<u8>}` | 32 | `NOEQ` |
| `{a: i64, _: fn()}` | 16 | `NOEQ` |
| `Array<Point, 4>` | 32 | `MEM` |
| `Array<string, 1>` | 16 | `STRING` |
| `Array<string, 2>` | 32 | `SPECIAL` |
| `Array<string, 0>` | 0 | `MEM` |
| `Array<fn(), 0>` | 0 | `NOEQ` |
| `noalg {x: i32}` | 4 | `NOALG` |
| `{p: *noalg {x: i32}}` | 8 | `NOALG` |
| `{p: *noalg {x: i32}, f: fn()}` | 16 | `NOALG` |
| `List<noalg {x: i32}>` | 24 | `NOEQ` |

A field named `_` is not compared by the language, so its bytes must not count, and neither must those of padding: `{a: i64, b: u8}` has seven bytes after `b` in which anything may be. But a `_` that cannot be compared makes the whole struct incomparable. A struct with one field is that field. If the field is called `_`, the other rule holds.

Mistakes here are quiet. If a struct with padding is `MEM`, two equal keys of a map differ now and then, by what was in the memory before.

## Types that contain themselves

The size of `Node` needs those of its fields. The size of `near`, a `List<Node>`, does not need that of `Node`: it is 24. Yet the size of `Node` has to be known some time, and asking for it here would go round in a circle. So `calcSize` asks for some parts now, and for others only *later*.

| Kind | Now | Later |
| --- | --- | --- |
| struct | the types of all fields | |
| array | the element | |
| slice | | the element |
| map | | the element, the key |
| function | | the parameters and the results |
| channel | | the element, and then that it has less than 64 KiB |
| pointer | | nothing: its size is known when it is made, and whoever needs that of the element asks for it |

The later step of a function also counts the bytes of its parameters, for code that passes all of them in memory. The receiver and the parameters are laid out from 0 on like the fields of a struct, the sum is rounded up to a multiple of `R`, the results follow, and the sum is rounded once more.

*Later* is a stack of types that wait, and a counter that says how many are not to be disturbed.

```pseudo | holding is a counter, 0 at the start, and waiting a stack, empty at the start. Both are there once for the whole back end.
hold():
    holding <- holding + 1

checkSize(t):          -- "later"
    if holding = 0:
        calcSize(t)
    else if t has not typeDeferwidth:
        set it
        push t on waiting

release():
    if holding = 1:
        while waiting is not empty:
            t <- pop from waiting
            clear typeDeferwidth of t
            calcSize(t)
    holding <- holding - 1

calcSize(t):           -- "now"
    if t.size = -2:
        t contains itself; stop
    if t.align > 0: return
    hold()
    t.size <- -2
    work out t by its kind
    t.size, t.align <- the result
    release()
```

`release` empties the stack while the counter is still 1. So whatever `calcSize` finds in this loop goes on the stack too, and is worked out by the same loop, and not from inside another type. The alignment is written last and is what says "done", since a size may be 0. An alignment is never 0: that of `{}` is 1.

{{dump backsteps Node | has to wait, taken from the stack | The steps for a type that contains `*Node`, `List<Node>` and an array of two points. The indentation shows what is worked out inside what. `Node` itself waits, and when its turn comes it is done.}}

A struct that contains itself directly, `struct N { v: int, next: N }`, would find the size -2. The front end has refused it before: "invalid recursive type N". The reader of the unit also calls `hold` while a named type [is without its meaning](types.md#named-types): a type that contains it must not be worked out yet.

While functions are compiled in parallel nothing is worked out any more, because several threads would write. A flag says so, and `calcSize` stops the compiler if a size is missing then. So whoever makes a type late asks for its size at once.

## Limits

| What | Limit | Who refuses it |
| --- | --- | --- |
| a struct or an array | less than 2^50 bytes | the front end: "struct T is larger than the address space" |
| the key or the element of a map | less than 2^31 bytes | the back end, if the size is known by then: "map key type too large" |
| the element of a channel | less than 2^16 bytes | the back end |
| the methods of an interface | fewer than `M / P` | the back end: "interface too large" |

The two limits for `P` = 4 and for a small `M` stand in the pseudocode of structs and arrays.

The front end does not add up the parameters of a function and the parts of a tuple. The back end does, and stops with an internal error if they reach 2^50 bytes together. That is a mistake in the compiler; it should say what the first row says. The check at a map is made before the element is certain to have a size, and misses one that has none yet.

## What it costs, and what can wait

Each type is worked out once. The struct that a name stands for and the name have a record each, and each is worked out, with the same result.

A first version can leave out the registers, and may have only four classes: bytes, `NOEQ`, `NOALG` and "field by field". A type that is `SPECIAL` where `MEM` would do is only slower. The extra byte at the end must not wait: without it a program is wrong once in a while, and only when the collector runs.

## Testing your own

The back end writes the size and the offsets of all structs of a package, if it is asked to, as definitions for the assembler:

```text
gloss build -a -o prog -gcflags=-asmhdr=/tmp/sizes.h main.gl
```

`Node__size` is the size, and `Node_near` the offset of the field `near`. `unsafe.Sizeof`, `unsafe.Alignof` and `unsafe.Offsetof` give the same numbers in a program. For the class, look at the descriptor: the function that compares is one for bytes, for strings, one with a name like `type:.eq.` and the text of the type, or none.

Types made at random find more than those of real programs. Let one in five be a name for another, let arrays have 0, 1 and 2 elements, and call many fields `_`. Try constants that no machine has too: with `P` = `R` = 4 the alignment of an `i64` is 4, and a rule in which an 8 was written for a `P` shows itself. The site's check compares a program written from this page with the back end on such types, and on more than 10,000 of the tree.
