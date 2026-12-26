title: Where the pointers are
tab: Pointers in types
need: Required as soon as there is a garbage collector or a stack that moves. The enum that is one pointer is required to work with the released front end and library.
chapter: 3.14
place: 2
search: How the Gloss back end finds the pointers inside a value of any type: how far they reach, which words are marked and which are left out on purpose, the bit mask that the garbage collector reads and its name, what fits into an interface without an allocation, and enums such as Option of a pointer that are stored as the pointer alone.

{{dump backtype Scene in running/btypes.gl | pointers up to 88 | A struct of 104 bytes. Pointers are at 0, in the string, and at 80, and none is behind the first 88 bytes.}}

When the [[garbage collector]] looks at a `Scene`, it has to follow `start`, and the address in `name`. It must not take the number in `limit` for an address. When a stack moves, the same question comes for each value on it: which words are addresses, and have to be changed? A value does not say so itself, so the answer has to come from its type, at compile time.

This page gives two answers for every type. The short one is a number: how far the pointers reach. The long one is a bit for each word. It uses the sizes and offsets of [the page before](sizes.md).

## How far the pointers reach

`ptrBytes` is the number of bytes from the beginning of a value to the end of its last pointer. It is 0 if there is none. The collector looks at no more than this part, so a large buffer behind one pointer costs it nothing.

`P` is the size of an address, 8 on all machines.

| Kind | `ptrBytes` |
| --- | --- |
| numbers, `bool` | 0 |
| pointer, `rawptr`, function, map, channel | `P` |
| string | `P`: the address comes first, and the length is none |
| interface | `2 * P` |
| slice | `P`, or 0 if the element is [not in the heap](types.md#the-record) |

```pseudo | How far the pointers of the type t reach, and what calcSize stores for an array and a struct.
reach(t):
    calcSize(t)
    if t is a pointer, and what it
            points to is not in the heap:
        return 0
    return t.ptrBytes

array of n elements of e:
    if n > 0 and reach(e) > 0:
        t.ptrBytes <- e.size * (n - 1)
                      + reach(e)
    else: t.ptrBytes <- 0

struct:
    t.ptrBytes <- 0
    for each field f, from the last back:
        if reach(f.type) > 0:
            t.ptrBytes <- f.offset
                          + reach(f.type)
            stop
```

A pointer has `P` in its record in any case, and `reach` corrects it. The pointer to a named type can be made before the back end knows what the name stands for, and so before it knows whether that is in the heap. All others ask `reach`, and never look at the record. The answer is certain only when the size of the element is known, for a struct may get the flag [not before that](types.md#making-a-type). If such a type contains itself, the answer can be `P` at first and 0 later, and a struct keeps the one that it got. No type of the runtime is like that.

"Has this type pointers?" means `reach(t) > 0`, and is asked all over the back end: a value without pointers needs no [[write barrier]], and memory for such values is never searched.

{{check btypes-layouts}}
| Type | Size | Pointers | Words | In an interface |
| --- | --: | --: | --- | --- |
| `Point` | 8 | 0 | | an address |
| `*Point` | 8 | 8 | 0 | itself |
| `string` | 16 | 8 | 0 | an address |
| `any` | 16 | 16 | 1 | an address |
| `List<Point>` | 24 | 8 | 0 | an address |
| `Map<i32, string>` | 8 | 8 | 0 | itself |
| `fn(i32)` | 8 | 8 | 0 | itself |
| `{n: i64, p: *Point, m: i64}` | 24 | 16 | 1 | an address |
| `{p: *Point}` | 8 | 8 | 0 | itself |
| `{z: {}, p: *Point}` | 8 | 8 | 0 | itself |
| `{p: *Point, z: {}}` | 16 | 8 | 0 | an address |
| `{e: any, s: string}` | 32 | 24 | 1, 2 | an address |
| `Array<*Point, 1>` | 8 | 8 | 0 | itself |
| `Array<string, 3>` | 48 | 40 | 0, 2, 4 | an address |
| `Array<*Point, 0>` | 0 | 0 | | an address |

## Which words

```pseudo | Marking the pointers of a value of the type t that begins at the byte at. words is a row of bits, all 0 before the first call.
mark(t, at, words):
    if reach(t) = 0: return
    pointer, rawptr, function, map,
    channel, string, slice:
        words[at / P] <- 1
    interface:
        words[at / P + 1] <- 1
    array of n elements of e:
        for i from 0 to n - 1:
            mark(e, at + i * e.size,
                 words)
    struct:
        for each field f:
            mark(f.type, at + f.offset,
                 words)
```

`at` is a multiple of `P` whenever a word is marked, because the alignment of such a type is `P`.

**The first word of an interface is an address and is not marked.** It is that of a type descriptor or of an [[interface table]]. The compiler's descriptors are not in the heap, nor are the tables. A descriptor that reflection makes at run time is, and reflection keeps a reference to each that it has made. So the collector would only lose time there. A collector that moved objects would have to mark this word too.

It follows that `ptrBytes` of an interface is 16 though the first word is not marked, and that the first bit of a mask can be 0. The last bit is never 0: `reach` ends with a marked word.

## The mask

The collector gets the bits as bytes, the [[pointer mask]]. The word `i` is the bit `i mod 8` of the byte `i / 8`, counted from the lowest. The number of bytes is `reach / P / 8`, rounded up, and then rounded up to a multiple of 8, so that the runtime can read whole words of it.

{{check btypes-masks}}
| Type | Words | Mask |
| --- | --- | --- |
| `main.Scene` | 0, 10 | `0104000000000000` |
| `main.Node` | 1, 2 | `0600000000000000` |

Each mask becomes a symbol of its own, and is named by its contents, `runtime.gcbits.` and the bytes in hexadecimal. Types with the same mask share it in one package and between packages. A type without pointers has the mask of no bytes, `runtime.gcbits.` with nothing after it. The type descriptor has the address of the mask, and `ptrBytes` tells how many bits count.

{{dump object symbol type:main.Scene in running/btypes.gl :: R_ADDR, runtime.gcbits | gcbits | In the object file the descriptor of `Scene` refers to its mask.}}

The mask for an array of a million strings would be larger than the program. So a type with more than 128 words up to the end of its last pointer, `reach / P > 128`, gets no mask. Its descriptor has the address of a variable of `P` bytes without a value, whose name is `type:.gcmask.` and the [text for symbols](identity.md#three-texts-of-a-type). The runtime makes the mask when it is needed for the first time, by the same rule, and puts its address there. A variable on the stack whose address is taken is the exception: the table of these variables, [[5.3]], refers to the whole mask of the type, however long it is. The limit is `MaxPtrmaskBytes`, 16 bytes, and the runtime's source says that it is an estimate that nobody has measured.

The same function `mark` describes a stack frame, with each variable at its place in the frame. There an address in a register is found otherwise; [[5.3]] has all of it.

## What an interface can hold

An interface has one word for its value. A type fits into it as it is if it is a single pointer: `size = P` and `reach = P`. Of all other values the interface gets the address of a copy, mostly in the heap. A struct with one pointer fits too, and so does an array of one. An `i64` has the right size but does not fit, since the collector takes the second word for an address.

This rule is asked wherever an interface is made, taken apart or compared, and the runtime uses it too, by the flag `TFlagDirectIface` in the descriptor. If the two sides disagree on one type, a program reads an address as a value.

## An enum that is one pointer

`next: ?*Node` is `Option<*Node>`, an enum with the variants `None` and `Some(*Node)`. Laid out [like every enum](types.md#the-types-that-arrive) it takes 16 bytes: a slot and a tag. But an address is never 0, so the 0 can stand for `None`, and the tag is not needed. A `List<?*Node>` would be twice as large without this.

{{dump backtype core.Option[*main.Node] core.Option[int] in running/btypes.gl | [0]uint8 | An `Option` of a pointer and one of a number. In the first the tag has the type `[0]uint8`, which has no size.}}

The front end cannot decide this. The library has `Option<T>` once, with a slot of the type `T`, and whether `T` is a pointer is known when an instance is made. So the decision is made by the reader of the unit, each time that it has read the fields of a struct:

```pseudo | Whether the struct is an enum that is stored as one pointer: all of this must be true. A note must be equal to the text to the last character.
there are 3 fields
note of field 0 = gloss:"variants"
note of field 2 = gloss:"enum"
field 0 is an array; its element is a
    struct with 2 fields
        note of the first
            = gloss:"variant"
        note of the second
            = gloss:"variant,1" or
              gloss:"variant,*1"
field 1 is a pointer or rawptr
```

The first two notes say that this is an enum. The notes inside say that the first variant has no payload, and that the second has all of its payload in slot 1; with the `*` it is boxed, as [[3.2]] has it, and slot 1 is the address of the payload. If all of it is true, the type of the third field is replaced by `[0]uint8`. The offsets, the size and the pointers then follow from the rules for structs.

The tag still exists for the rest of the unit: a `match` reads the field `_tag`, and a constructor sets it. Two places in the reader make up for it:

- **Reading `_tag`** becomes the expression `_0 != nil`, converted to a number: 1 is the second variant, 0 the first.
- **A value that is constructed** drops what it is given for `_tag`. The pointer decides.

All else that knows the layout of enums has to know the exception: the generated functions that compare and copy, reflection, and the debugger's scripts. They see it by the type of the tag, which is an array here.

The order matters for the variants. `enum Link { To(p: *Node), End }` has the variant with the pointer first, and keeps its tag. So does an enum with a third variant.

## What it costs, and what can wait

Finding the words takes a step for each word of an array, and it is done for each variable of each frame. That is why a type without pointers is left at once, and why it is worth asking `reach` first.

Without a collector and with stacks that do not move, nothing of this is needed but the rule for interfaces. For the first collector the masks alone are enough: `ptrBytes` could be the size, and the program would only be slower.

## Testing your own

`gloss build -a -o prog -gcflags=-S main.gl` prints for each type descriptor the names that it refers to, and `runtime.gcbits.` is followed by the mask. So your masks can be compared as text for every type that a program prints or puts into an `any`. Take a type in which a pointer stands behind the 512th byte, one of 128 words and one of 129, and an array of a type with a hole in it.

A wrong mask shows itself late. `GLOSS_GC=1` starts a collection each time the heap has grown by a hundredth, and `GLOSS_DEBUG=gccheckmark=1` makes it mark twice and compare.
