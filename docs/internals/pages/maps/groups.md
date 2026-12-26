title: Maps
tab: Maps in memory
chapter: 8.5
place: 1
need: Required: the compiler, the library and nearly every program use maps. The part on tombstones that are taken back can be left out, and says so.
search: How a Gloss map lies in memory and how it is searched, filled, grown and emptied: groups of eight slots with a control word, the three parts of a hash, the probe sequence, the map of one group, tables that double, tables that split under a directory, and what a deletion leaves behind.

```maps seed=118 | Four shapes stand on a plane, and a map says which stands where. Its memory has eight slots. Under each stands the slot's control byte: `80` for an empty one, and for the others seven bits of the key's hash.
put 0..3
show
```

`at[p]` has to find the shape at the point `p` without looking at every point there is. The usual way is a **hash table**: a function makes a number from the key, the number says where in an array the entry should be, and the search begins there. What is left to decide is what happens when two keys want one place, when the array is full, and when an entry goes away. A program does this so often that each step counts, and so does each byte that is loaded from memory.

Gloss's map is a **Swiss table**. The entries stand in **groups** of eight. Beside the eight there is a word with one byte for each, and one comparison of that word tells which of the eight can be the key at all.

This page has the memory and everything that is done to a single entry. [The next one](loops.md) has loops over a map that changes, the versions of the functions for common keys, and what is done about programs that use a map wrongly. Not all of it is needed for a first version: [what can wait](#what-can-be-left-out-at-first) is listed near the end.

## What it is given

The program that the page follows puts ten shapes into a map, takes one out, and adds up the others:

{{code docs/internals/running/maps.gl Point}}

{{code docs/internals/running/maps.gl main}}

The map code knows nothing of `Point` and `Shape`. It gets addresses of keys and elements, and a [[type descriptor]], the [`MapType`](../ref/descriptors.md), in which the compiler has written all that differs from one map type to another. These are the parts that the page uses:

- `Hasher(key, seed)` returns the [[hash => 8.4]] of a key: 64 bits, of which every one depends on every bit of the key and of the seed. Two keys that are equal have the same hash if the seed is the same. The function may panic, for a key such as a list in an `any`.
- `Key.Equal(a, b)` says whether two keys are equal, as `==` does.
- `Group` describes one group, for the allocator and the [[garbage collector]]. [[Memory from the allocator => 8.3]] is zero, and never moves.
- `GroupSize`, `KeysOff`, `KeyStride`, `ElemsOff`, `ElemStride` say where things are in a group, and four `Flags` ask for special care.

From elsewhere come `rand()`, a [[random number => 7.6]] of 64 bits, and `typedmemmove` and `typedmemclr`, which copy and clear a value and [[tell the collector => 8.16]] of the pointers in it. A first version without a collector that runs beside the program copies bytes.

### The hash of the figures

A map takes a new random seed each time it is made, so no two runs of a program give the same memory. The figures here are still the memory of a map that the runtime made: the site's generator gives it a fixed seed, and a type whose `Hasher` is this function. It is the runtime's own hash of 8 bytes for a machine without instructions for AES, with fixed numbers for two that the runtime draws when it starts. With it and the seed you can work out the figures on this page, except the table of [what a search costs](#what-a-search-costs), whose keys are random. The seed of the figures with points is 118. That of the two tables of a map that grows, whose keys are the numbers 0, 1, 2 and so on, is 1.

```pseudo | The hash of a key of 8 bytes, here with the constants of the figures. mul gives all 128 bits of a product.
mix(a, b):
    high, low <- mul(a, b)
    return high xor low

hash(key, seed):
    K0 <- 0x243f6a8885a308d3
    K1 <- 0x13198a2e03707344
    x <- mix(key xor K1,
             key xor seed xor K0)
    K2 <- 0x1d8e4e27c47d124f
    return mix(K2 xor 8, x)
```

A `Point` is two numbers of 32 bits, so as a number of 8 bytes it is `x + y * 2^32`. The point 0,0 has the hash `ee36c9fce1111ce5`, and [further down](#the-first-table) are those of twelve more. For a key of 16 bytes, two numbers `a` and `b`, the last two steps are `x <- mix(a xor K1, b xor seed xor K0)` and `mix(K2 xor 16, x)`. The hashes of other keys are in [[the chapter on them => 8.4]].

## A group

```layout 264 | A group of the map from `Point` to `Shape`. The offsets of the first key and the first element, and the distance to the next, are in the descriptor.
8 *control word : one byte for each slot, that of slot 0 at the lowest address
8 key 0 : `KeysOff`: 8
24 element 0 : `ElemsOff`: 16
8 key 1 : `KeysOff + KeyStride`: 40
24 element 1 : `ElemsOff + ElemStride`: 48
192 slots 2 to 7
```

A **slot** is room for a key and its element, side by side, laid out as a struct of the two. A group is a struct of the control word and an array of eight slots, so [[the rules for structs => 3.10]] give all offsets: the slots begin at 8 or at the alignment of a slot, if that were larger, and a slot's size is a multiple of its alignment.

Two sizes are limited. A key of more than 128 bytes is not in the slot. The slot has the address of a piece of memory of its own, and the flag 4 says so. Elements are treated alike, with the flag 8. Without the limit a map with large elements would copy many bytes when it grows, and waste as many in each empty slot.

{{table maps-layouts}}

The table is read from the descriptors of such maps. `Map<int, Array<int, 0>>` has an element without bytes and still 16 bytes to a slot: a struct whose last field has no size gets a byte after it, so that the field's address is inside the struct, and that byte costs eight here. If neither the key nor the element has any bytes, the array of slots has none, and the same rule gives the group 16 bytes. `ElemOff` is the distance from a key to its element.

### Control bytes

| Byte | Bits | The slot |
|---|---|---|
| `80` | `1000 0000` | is empty |
| `fe` | `1111 1110` | is deleted: a [tombstone](#deleting) |
| `00` to `7f` | `0hhh hhhh` | is full, and `h` are the lowest seven bits of the key's hash |

A new group has the control word `8080808080808080`. It is not zero, so whoever makes groups has to write it into each.

Two rules hold for every group, and the rest of the page depends on them:

1. **A group never has an empty slot and a deleted one at the same time.**
2. **The element of a slot that is not full is zero.** The key in such a slot may be anything, unless it has or is a pointer: then it is zero too, so that it keeps nothing alive.

## Four questions to a control word

All eight bytes are looked at in one step. The answer to a question is a word with the highest bit of a byte set if the byte's slot is meant.

```pseudo | The four questions, with ^ for all bits the other way round. Constants of eight equal bytes are written as one byte and "x 8".
matchH2(ctrl, h):         -- full, with h
    v <- ^(ctrl xor (h x 8))
    return ((v and 7f x 8) + (01 x 8))
           and v and 80 x 8

matchEmpty(ctrl):
    return ctrl and ^(ctrl << 6)
           and 80 x 8

matchEmptyOrDeleted(ctrl):
    return ctrl and 80 x 8

matchFull(ctrl):
    return ^ctrl and 80 x 8
```

`h` has seven bits, and `h x 8` is `h * 0x0101010101010101`. In `matchH2` a byte that is equal to `h` becomes `ff` in `v`, and is the only one in which the addition reaches the highest bit while `v` has it too. No addition overflows into the next byte, since `7f + 1` is `80`, so the answer is exact. `matchEmpty` tells `80` from `fe` by the second bit from the right: the shift by six brings it to the place of the highest.

The slots of an answer are taken from the lowest to the highest. The number of the first is the number of zero bits below the lowest one, divided by 8. `answer and (answer - 1)` removes it. **The order from the lowest is part of the result**: it decides which slot a new entry gets.

On arm64 this is what the machine does. `EON` makes `v`, and the last `AND` is the answer:

{{dump asm runtime.mapaccess2_fast64 of internal/runtime/maps on linux/arm64 :: MOVD (R8), R9 :: $-9187201950435737472 | EON | The question for equal bytes, in a function that looks a key up. R3 has the seven bits, R9 the control word, and the decimal number is 80 in each of eight bytes.}}

On amd64 the compiler replaces the four functions and those that take an answer apart by [vector instructions](../ref/intrinsics.md). An answer there has one bit for each slot, so the division by 8 falls away.

{{dump asm runtime.mapaccess2_fast64 of internal/runtime/maps on linux/amd64 :: MOVQ R8, X0 :: PMOVMSKB | PCMPEQB, PMOVMSKB | The same question on amd64. Two instructions copy the seven bits into every byte, `PCMPEQB` compares all bytes at once, and `PMOVMSKB` collects the highest bit of each.}}

## The parts of a hash

A hash is used in three places, and each takes its own bits.

```bits 64 b725b8d4b36c85bb | The hash of the point 8,64, for a map whose directory has four entries and whose tables have four groups each.
63-62 table = 10 : the highest `globalDepth` bits choose the table, here the entry 2 of the directory
61-9 = 11011100100101101110001101010010110011011011001000010 : for this size without use. The next splits take bits from the left end, and a table that grows takes them from the right
8-7 group = 11 : the lowest bits of H1, as many as there are to the number of a group, choose the first group: 3 of 0 to 3
6-0 *H2 = 0111011 : the control byte, `3b`
```

**H1** is `hash >> 7`, and **H2** is `hash & 0x7f`. The group comes from the low end of H1 and the table from the high end, so that knowing the table says nothing about the group. If both used the same bits, all keys of a table would begin in a few of its groups.

## The records

Groups belong to a **table**, and tables to a map.

```layout 48 of=runtime/lib/internal/runtime/maps/map.gl:Map | What a variable of a map type points to.
8 used
8 seed
8 dirPtr
8 dirLen
1 globalDepth
1 globalShift
1 writing
1 tombstonePossible
4 -
8 clearSeq
```

{{check fields runtime/lib/internal/runtime/maps/map.gl Map}}
| Field | Type | Meaning |
|---|---|---|
| `used` | `u64` | the number of entries. It is first because `len(m)` is a load of these 8 bytes |
| `seed` | `uintptr` | the [[hash seed]] |
| `dirPtr` | `rawptr` | the [[directory => directory of tables]], an array of addresses of tables; in a small map the address of its one group; `nil` if there is no memory yet |
| `dirLen` | `int` | the length of the directory, 1, 2, 4 and so on, or 0 for a small map |
| `globalDepth` | `u8` | how many bits of the hash choose the table: `dirLen` is `1 << globalDepth`, unless it is 0 |
| `globalShift` | `u8` | `64 - globalDepth`, or 0 in a map that has always been small |
| `writing` | `u8` | 1 while the map is being changed, see [misuse](loops.md#two-tasks-at-once) |
| `tombstonePossible` | `bool` | whether a tombstone was made since the last `clear`. It is not reset when the tombstone goes |
| `clearSeq` | `u64` | how often the map was cleared, for [loops](loops.md#keys-that-are-not-equal-to-themselves) |

```layout 32 of=runtime/lib/internal/runtime/maps/table.gl:table | A table. Its groups are one array, in memory of their own.
2 used
2 capacity
2 growthLeft
1 localDepth
1 -
8 index
16 groups : the address of the array, and `lengthMask`
```

{{check fields runtime/lib/internal/runtime/maps/table.gl table}}
| Field | Type | Meaning |
|---|---|---|
| `used` | `u16` | the entries in this table |
| `capacity` | `u16` | its slots: a power of two from 16 to 1,024 |
| `growthLeft` | `u16` | how many empty slots may still be filled before the table has to grow |
| `localDepth` | `u8` | by how many of the highest bits of the hash its keys were chosen: they are the same in all of them |
| `index` | `int` | the first entry of the directory that points to it, or -1 for a table that was replaced |
| `groups` | `groupsReference` | `data`, the address of the first group, and `lengthMask`, the number of groups less one |

The slots of a table have numbers too: slot `s` of the table is slot `s mod 8` of the group `s / 8`.

For a table these equations hold between any two operations. **Tombstones** is the number of its deleted slots.

```pseudo
capacity     = 8 * (lengthMask + 1)
growthLeft   = capacity * 7 / 8
               - used - tombstones
dirLen       = 2 ^ globalDepth
localDepth  <= globalDepth
2 ^ (globalDepth - localDepth) entries
    of the directory, from index on,
    point to it, and no others do
```

So at least an eighth of the slots is always empty: the [[load factor]] is 7/8. Every search counts on it.

## Searching

A search begins at the group that H1 names. If the key is not there, it may be that the group was full when the key came, and the key went on to another group. So the search goes on too, in the same order, until it meets a group with an empty slot: a key that came to such a group would have been put there. This walk is [[probing]].

```pseudo | Looking a key up. The table's index is 0 if dirLen is 1, since a shift by 64 is not what all machines do alike.
find(m, key):
    if m is nil or m.used = 0:
        return nothing
    hash <- Hasher(key, m.seed)
    if m.dirLen = 0:
        look at the one group, as below
        return the slot, or nothing
    if m.dirLen = 1: d <- 0
    else: d <- hash >> m.globalShift
    t <- directory[d]
    g <- (hash >> 7) and t.lengthMask
    step <- 0
    loop:
        ctrl <- control word of group g
        for each slot of matchH2(ctrl,
                hash and 7f):
            if Equal(key, its key):
                return the slot
        if matchEmpty(ctrl) is not 0:
            return nothing
        step <- step + 1
        g <- (g + step) and t.lengthMask
```

The groups are at distances of 0, 1, 3, 6, 10 and so on from the first. When the number of groups is a power of two, this sequence comes to each group once before it repeats. As some group has an empty slot, the search ends.

The steps grow so that keys that begin in neighbouring groups soon part. With steps of one, a run of full groups would catch every key that begins in it and become longer still.

A byte that matches is only a hint, since one in 128 other keys has the same seven bits. The comparison of the keys decides. Tombstones match no H2 and are not empty, so the search passes over them.

## The small map

Most maps are small. Until a map has had more than eight entries at once it has no directory and no table: `dirPtr` is the address of a single group, and `dirLen` is 0. `used` is in the map alone.

- **All eight slots may be full.** With a single group there is nowhere to go on to, so no empty slot has to end the search.
- **There are no tombstones.** A deleted slot is empty again, at once.
- The group is made at the first write, not with the map, or is there from the start if [the compiler has put it on the stack](loops.md#what-the-compiler-does-itself).

## Putting an entry in

`m[k] = v` is two steps. The runtime finds the slot for `k`, a new one if need be, and returns the address of its element. Compiled code writes `v` there. The key is written by the runtime.

```pseudo | The slot for a key. The hash is worked out once. If the map has tables, the next listing goes on from here.
slotFor(m, key):
    hash <- Hasher(key, m.seed)
    if m.dirPtr = nil:
        make a group, all slots empty
    if m.dirLen > 0:
        go on with the next listing
    if the key is in the group:
        return its slot
    if a slot is empty:
        slot <- the lowest empty one
        fill slot
    else:
        t <- firstTable(m)
        slot <- place(t, hash, key)
    m.used <- m.used + 1
    return slot
```

`firstTable` and `place` are [below](#the-first-table).

To **fill** a slot is to write the key, and H2 into the control byte. The element is zero already, by the second rule for groups. This matters: `m[k] += 1` for a new `k` adds to what is in the slot.

In a map with tables the way is that of a search, with one thing to remember: the first tombstone that is met. When the search has ended without the key, a new entry may take that slot. It is nearer to the first group than the empty slot at the end.

```pseudo | The slot for a key: a map with tables.
again:
    t, g, step <- as in find, by hash
    grave <- none
    loop:
        if the key is in group g:
            return its slot
        if group g has an empty slot:
            leave the loop
        if grave = none and group g has
                a deleted slot:
            grave <- the lowest one of g
        step <- step + 1
        g <- (g + step) and t.lengthMask

    if grave is not none:
        slot <- grave
        fill slot
    else:
        slot <- the lowest empty one of g
        if t.growthLeft = 0:
            prune(m, t)     -- optional
        if t.growthLeft = 0:
            rehash(m, t)
            go to again
        fill slot
        t.growthLeft <- t.growthLeft - 1
    t.used <- t.used + 1
    m.used <- m.used + 1
    return slot
```

A tombstone that is filled does not change `growthLeft`: a deleted slot became a used one, and the number of empty slots is the same. So a table that is out of room can still take a key whose way leads past a tombstone.

After `rehash` everything about `t` is out of date, and the key may belong to another table. That is why the search starts anew, from the directory.

If the key is there and `NeedKeyUpdate`, the flag 1, is set, the new key is written over the old one before the slot is returned. The two are equal but may not be the same: `0.0` and `-0.0`, or two strings with the same bytes, of which the older may be a part of a large text that should be freed. The flag is set if the key is or contains a float, a string or an interface. A key with memory of its own is written into the memory that it has.

If the key or the element has memory of its own, filling a slot makes that memory, writes its address into the slot, and copies the key there. What `slotFor` gives to compiled code is then the address of the element's own memory, and `find` too follows the address in the slot.

## The first table

The ninth key does not fit. The map makes a table of 16 slots, two groups, and puts the old entries into it. Every hash is worked out again, since a slot keeps only seven bits of it.

```pseudo | The small map becomes one with a table.
firstTable(m):
    t <- a table of 16 slots, with
         index 0 and localDepth 0
    for i from 0 to 7, in the one group:
        hash <- Hasher(key i, m.seed)
        insert(t, hash, key i, element i)
    m.dirPtr <- a directory: only t
    m.dirLen <- 1
    m.globalDepth <- 0
    m.globalShift <- 64
    return t
```

A new table has the control word `8080808080808080` in each group, `used` 0, and `growthLeft` at 7/8 of its slots. To put an entry into it is simpler than the general way: the key is known not to be there, there are no tombstones, and there is room.

```pseudo | Putting an entry into a table that is being built. place is for a new key, and insert for an entry that moves.
place(t, hash, key):
    g <- (hash >> 7) and t.lengthMask
    step <- 0
    while group g has no empty slot:
        step <- step + 1
        g <- (g + step) and t.lengthMask
    slot <- the lowest empty one of g
    fill slot
    t.used <- t.used + 1
    t.growthLeft <- t.growthLeft - 1
    return slot

insert(t, hash, key, element):
    slot <- place(t, hash, key)
    copy the element into slot
```

An entry that moves keeps the memory of its own that its key or element may have. `insert` then copies only the address, and makes no new memory.

These are the hashes of the points of the program in a map with two groups. The seed, 118, was chosen so that one group overflows.

```maps seed=118 | The ten points of the program, and three that are not in the map. The group is the lowest bit of H1.
put 0..9
hashes 0..12
```

```maps seed=118 | The map after all ten were put in. Nine of them begin in group 1. The point 8,64 found it full and went on to group 0.
put 0..9
show
```

Here is the search for that point, and one for a point that is not there but has the seven bits of another:

```maps seed=118 | Two groups are looked at.
put 0..9
find 8
```

```maps seed=118 | One key is compared for nothing. The empty slot in group 0 ends the search.
put 0..9
find 12
```

## Growing

A table with `growthLeft` 0 has used or spoilt seven slots of eight. It is replaced as a whole. The number of groups changes where every key begins, so the entries cannot stay where they are.

```pseudo | A table that is out of room.
rehash(m, t):
    if 2 * t.capacity <= 1024:
        grow(m, t)
    else:
        split(m, t)

grow(m, t):
    n <- a table of 2 * t.capacity slots,
         with t's index and localDepth
    for each group of t, in order:
        for each full slot, in order:
            hash <- Hasher(key, m.seed)
            insert(n, hash, key, element)
    let every directory entry that points
        to t point to n
    t.index <- -1
```

The order, by group and then by slot, decides where entries stand in the new table. Tombstones are not copied, so a new table has none.

`t` is left as it is, with its entries. A [loop](loops.md#when-the-table-is-replaced) may still be going through it, and the `index` of -1 tells the loop. If none is, the garbage collector takes the memory.

Copying all entries costs time in proportion to their number, but it happens only after as many new ones. A table with a capacity of `c` begins with 7/16 of `c` entries and is replaced at 14/16. So for each entry that is put in, about one is moved. The capacities and what the map does at which entry can be read from a map that gets the numbers 0, 1, 2 and so on as keys:

{{table maps-growth}}

A larger map would take longer and longer to copy, and the one write that starts it would wait. So no table has more than 1,024 slots. From there on a map grows by having more tables, and no replacement moves more than 896 entries. The directory is copied too when it doubles, but that is one address for each 1,024 slots or so. The number 1,024 is a guess of those who wrote it, as they say in the source, and not measured.

## Splitting a table

The highest bits of a hash choose the table. While there is one table they choose nothing: `globalDepth` is 0. When it is split, the highest bit is taken into use. The keys whose hash begins with a 0 go to the left table, and the others to the right one.

Later one of the two is full again, and is split by the second bit. The other is not, and stays whole. The directory now has four entries, one for each value of the two bits, and two of them point to the table that is still whole. The map of [the numbers 0, 1, 2 and so on](#growing) is in this state when it has 1,800 entries:

{{table maps-directory}}

Table A has been split off once and serves the entries 0 and 1: its keys agree in the first bit of their hashes. B and C come from a second split, and the keys of each agree in two bits. A table is only as deep as it has been split, and that is its `localDepth`. At entry 1,820 table A is full too. Its split finds room in the directory, which stays as long as it is. The technique is known as **extendible hashing**.

```pseudo | Splitting. A table of depth d has the bit 64 - d of the hash as its last one: the highest for d = 1.
split(m, t):
    d <- t.localDepth + 1
    left, right <- two tables of 1024
                   slots, localDepth d
    for each group of t, in order:
        for each full slot, in order:
            hash <- Hasher(key, m.seed)
            if bit 64 - d of hash is 0:
                to <- left
            else:
                to <- right
            insert(to, hash, key, element)

    if t.localDepth = m.globalDepth:
        make a directory twice as long:
            its entries 2i and 2i + 1 are
            the old entry i
        double the index of every table
        m.globalDepth <- m.globalDepth + 1
        m.globalShift <- m.globalShift - 1

    n <- 2 ^ (m.globalDepth - d)
    left.index <- t.index
    right.index <- t.index + n
    n entries from left.index on: left
    n entries from right.index on: right
    t.index <- -1
```

The hash that chooses the half has to be the one that `insert` gets. For a [NaN](loops.md#keys-that-are-not-equal-to-themselves), a float that is no number, `Hasher` gives another one each time. Such a key may later be in a table to which its next hash does not lead. That does no harm, since nothing looks for it.

`t.index` is the one after the doubling. A table that has several entries in the directory is in it several times, and its index must be doubled once only.

Both halves are given 1,024 slots, though each gets about 448 entries. Nothing makes the split even. If all keys go to one side that table is full at once, and the next turn of `slotFor` splits it again. With hashes that agree in their first bits a directory could become very long without being of use, and this is one reason for [the seed](#why-the-seed-changes).

A split costs a write of 896 entries. With a map of a million entries, tables are split at different times, because their hashes differ, and no single write pays for all.

## Deleting

```maps seed=118 | The map of the program after `delete(at, Point(3, 9))`. Group 1 was full, so the slot has a tombstone.
put 0..9
delete 3
show
```

It is not enough to mark the slot as empty. The point 8,64 begins in group 1 and stands in group 0. If group 1 had an empty slot, a search for 8,64 would end there and say that the point is not in the map.

So the byte becomes `fe`: a [[tombstone]], a slot without an entry that a search has to pass over. It is needed only if the group is full. If a group has an empty slot, it has never been full: a key that comes to such a group stays there, and a full group gets tombstones and no empty slots. So no key has ever gone past it, and the slot can be made empty. This is also why the first rule for groups holds. (A group whose tombstones were [taken back](#tombstones-that-are-taken-back) has been full and has empty slots. But that is done only if no key of the table has gone past it.)

```pseudo | Taking an entry out.
delete(m, key):
    slot <- find(m, key)
    if there is none: return
    clear the element in the slot
    if the slot's key has pointers:
        clear the key in the slot
    m.used <- m.used - 1
    if m is small:
        the byte of slot <- 80
    else:
        t.used <- t.used - 1
        if its group has an empty slot:
            the byte of slot <- 80
            t.growthLeft <- it + 1
        else:
            the byte of slot <- fe
            m.tombstonePossible <- true
    if m.used = 0:
        m.seed <- rand()
```

If the key or the element has memory of its own, the slot has a pointer in any case. That address is cleared, even if the key itself has no pointers, and the memory behind it is left as it is. Someone may still read what is there: a loop that has just returned it.

A map never becomes smaller. A map that once had a million entries keeps their tables. A program that wants the memory back makes a new map.

### Why the seed changes

Whoever knows the seed can choose keys that all begin in one group with the same seven bits, and then every operation compares with all of them. A web server puts what strangers send into maps. The seed is random, so a stranger cannot know which keys to send, but might find out by measuring how long answers take. An empty map has no hashes in it that would become wrong, so `delete` takes the chance and draws a new seed when the last entry goes. The tombstones that may still be there have no hash.

## Tombstones that are taken back

This part is optional. Without it `slotFor` calls `rehash` as soon as `growthLeft` is 0. All results are the same, and maps with many deletions take more memory.

Think of a map that is a queue: an entry comes for each one that goes, and there are never more than a hundred. Full groups fill with tombstones, `growthLeft` comes to 0, and the table doubles for a hundred entries. It would be enough to throw the tombstones away. But a tombstone may be thrown away only if no search needs to pass it, and entries may not be moved, because a loop may be going over them.

`prune` finds out which groups are passed by looking up every key of the table.

```pseudo | Making empty slots of tombstones, or nothing. n is the number of groups.
prune(m, t):
    if tombstones * 10 < t.capacity:
        return
    needed <- n bits, all 0
    for each full slot of t, in group h:
        if its key is not equal to itself:
            go on with the next
        hash <- Hasher(its key, m.seed)
        for each group g that a search for
                hash passes before h:
            needed[g] <- 1
    for each group g with an empty slot:
        needed[g] <- 1
    k <- how many deleted slots are in the
         groups g with needed[g] = 0
    if k * 10 < t.capacity: return
    in all groups g with needed[g] = 0:
        make the deleted slots empty
    t.growthLeft <- t.growthLeft + k
```

A key that is not equal to itself, a NaN, is passed over because no search ever finds it. `tombstones` is `t.capacity * 7 / 8 - t.used - t.growthLeft`. A group is needed as a whole, since one empty slot in it ends a search. So either all its tombstones go or none, and the first rule for groups stays true.

Both tests ask for a tenth of the slots. The work is in proportion to the size of the table, and a tenth of its size in new room pays for it. If the function made room for a single entry, the next write would come back for another.

Afterwards the entry goes into the empty slot that was found before: no group on its way had a tombstone, or that one would have been taken, so nothing on its way has changed.

**The runtime does this only for some types of maps**: those with a key of 4 or 8 bytes that is compared byte by byte, such as an `int`, a `Point` or a pointer, or with a string as key, and with an element of at most 128 bytes. They are the maps that have [functions of their own](loops.md#versions-for-common-keys). For all others, such as one with two `int`s as key, the table just grows. If you compare your memory with the runtime's, prune for the first kind and not for the second.

## Clearing, and making room before

`clear(m)` keeps all memory and empties it:

```pseudo | clear. For a map that is nil it does nothing.
clear(m):
    if m.used = 0 and
            not m.tombstonePossible:
        return
    if m is small:
        set the group to zero, and its
            control word to 80 x 8
    else for each table t, once:
        if t.used = 0 and t.growthLeft
                = t.capacity * 7 / 8:
            go on with the next
        look <- t.used * 4 <= t.lengthMask
                or KeyStride > 32
        for each group of t:
            if a slot is full or not look:
                set the group to zero
            its control word <- 80 x 8
        t.used <- 0
        t.growthLeft <- t.capacity * 7 / 8
    m.tombstonePossible <- false
    m.used <- 0
    m.clearSeq <- m.clearSeq + 1
    m.seed <- rand()
```

The flag is reset even if every table is passed over. That happens: a table with tombstones grows, the new one has none, and then each of its entries is deleted from a group with an empty slot. No tombstone is left, and the flag still says that there may be one.

`look` is for speed: if few groups have an entry, or groups are large, it pays to ask first. Where a group without entries is passed over, keys without pointers that were deleted earlier stay in its slots. Nothing reads them.

`make(Map<K, V>, hint)` gives a map with room for `hint` entries. One that is to have a thousand then does not grow seven times.

```pseudo | A new map. All divisions leave the rest away.
make(hint):
    m.seed <- rand()
    if hint <= 8: return m  -- small
    target <- hint * 8 / 7
    n <- target / 1024, rounded up, then
         up to a power of two
    m.dirLen <- n
    m.globalDepth <- log2(n)
    m.globalShift <- 64 - m.globalDepth
    for i from 0 to n - 1:
        directory[i] <- a table with
            index i, m's globalDepth as
            its localDepth, and target / n
            slots, up to a power of two
    return m
```

`target / n` is at least 10, so no table has fewer than 16 slots.

{{table maps-hints}}

A negative hint counts as 0. A hint that is too large for memory gives a map without room, and no error: `target` smaller than `hint`, which is an overflow, or `n * 1024 * GroupSize` larger than 2^48. The hint is a wish, and the map would be right without it. For a map of several tables the room is only likely to be enough, since the entries are not spread evenly.

To **copy** a map, copy its record, seed and all, then each table once, with its groups byte for byte, and build a directory with the same repetitions. Keys and elements with memory of their own are copied into new memory. This is much faster than putting every entry in again, because no key is hashed.

## What a search costs

{{table maps-probes}}

For each row forty tables were filled with random keys, and every key was looked up, and as many that are not there. "Groups" is how many groups a search looks at, on average and in the worst case of all. "Other keys compared" is for a key that is not there: how many comparisons with a wrong key its seven bits cost.

Just before a table grows it is as full as it ever gets, 896 of 1,024, and even then a key that is there is found in the first group in most cases. This is what the control bytes buy. A table that compared key after key could not be so full: it would look at far more slots.

A slot costs memory whether it is used or not. After a split a table is 7/16 full, and before the next 14/16, so a large map of `int` to `int` takes between 19 and 39 bytes for each entry of 16.

## Why it is made this way

**Eight slots, not sixteen.** The table of Google's library Abseil, after which this one is made, compares sixteen bytes at once with vector instructions. Eight need only ordinary arithmetic, which every machine has.

**The key beside its element**, not eight keys and then eight elements. After the comparison of the key the element is usually wanted next, and is likely to have been loaded with it. It wastes room if the two are of different sizes: `Map<u8, int>` needs 16 bytes for 9. The compiler and the runtime can also lay a group out the other way, by a setting named `mapsplitgroup` that is off. The offsets in the descriptor cover both.

**A linked list for each place**, the older way, needs a pointer and a piece of memory for every entry, and a load from a new place in memory for each step.

## What can be left out at first

A first version can do without pruning, `make`'s hint, the test `look`, and memory of their own for large keys and elements, if the compiler then sets no such flags. It can also do without tables above one: let the table double without a limit. But `capacity` is then too narrow with 16 bits, and one write may take very long. The small map is worth having from the start, since the compiler counts on it, and it is a good first step: search, put and delete in one group are forty lines.

## How to test your own

1. **Against a simple model.** Do millions of random operations on your map and on a list of pairs that is searched from the front. Few keys, so that they meet again: 12, 60, 1,000. After each operation compare the result and `used`.
2. **The equations** of [the records](#the-records) and the two rules for groups, after every operation in a small map and now and then in a large one. Look up every key that stands in a slot.
3. **What is rare.** Count how often each of these happens, and make sure that none is never: a tombstone filled again, a split without and with a longer directory, a table with four entries in the directory, a split that sends nothing to one side, a prune that succeeds and one that gives up at each of its two tests, a `clear` that passes over every table while `tombstonePossible` is set. For pruning use a queue: put in key `i` and delete key `i - 780`. For uneven splits take only keys whose hash begins with four zeros.
4. **Against the real one, byte by byte.** With [the hash and the seeds of the figures](#the-hash-of-the-figures) your map must have the control words that they show, and grow at the entries of the table. For more than that, let a program print the memory of its own maps. This is enough to look into one:

```file maps/look.gl | A program that prints the memory of a map: first its record, then each table and the control words of its groups.
import std.fmt;
import std.unsafe;

fn word(p: rawptr, i: int) u64 {
	unsafe { return *(*u64)(unsafe.add(p, 8 * i)); }
}

fn pointer(p: rawptr, i: int) rawptr {
	unsafe { return *(*rawptr)(unsafe.add(p, 8 * i)); }
}

// look prints a map whose groups have so many bytes.
fn look(m: rawptr, groupSize: int) {
	val directory = pointer(m, 2);
	val n = int(word(m, 3));
	fmt.printf("used %d, seed %016x, dirLen %d\n", word(m, 0), word(m, 1), n);
	if n == 0 {
		fmt.printf("  %016x\n", word(directory, 0));
	}
	for i in n {
		val t = pointer(directory, i);
		val first = word(t, 0);
		fmt.printf("entry %d: used %d, capacity %d, growthLeft %d, localDepth %d, index %d\n", i, first & 0xffff, first >> 16 & 0xffff, first >> 32 & 0xffff, first >> 48 & 0xff, word(t, 1));
		for g in int(word(t, 3)) + 1 {
			fmt.printf("  %016x\n", word(pointer(t, 2), g * groupSize / 8));
		}
	}
}

fn main() {
	var m: Map<int, int> = {};
	for i in 20 {
		m[i] = i * i;
	}
	unsafe {
		// A map's variable holds the address of its record. The seed may
		// be changed as long as the map is empty.
		look(*(*rawptr)(unsafe.Pointer(&m)), 136);
	}
}
```

```run | Its output is another on each run. The numbers of the table are always the same.
gloss run maps/look.gl | grep entry
```

```output
entry 0: used 20, capacity 32, growthLeft 8, localDepth 0, index 0
```

The hash that the program itself uses has two numbers in it that are drawn at the start, `hashkey[0]` and `hashkey[1]` of `internal/runtime/maps`. They are `K0` and `K1` above. A program sees them with `@linkname("internal/runtime/maps.hashkey") var hashkey: Array<uint, 4>;` if it is linked with `-ldflags=-checklinkname=0`, and the hash is the one above if it runs with `GLOSS_DEBUG=cpu.aes=off`.

The site's generator does all this. It has a second map, `gen/mapsmodel.gl`, that was written from the pseudocode of these two pages and has the same words in memory. The check runs {{m maps.operations}} random operations on it and on the runtime's map, with loops among them, compares every result, and compares the memory of the two again and again. It fails if one of the rare things in the third point never happens.
