title: Maps: loops, common keys, misuse
tab: Loops over maps
chapter: 8.5
place: 2
need: Required, but for the versions for common keys, without which programs are slower, and the test for misuse.
search: How a loop goes over a Gloss map that is changed by the loop's own body: the two random offsets, the record of the loop, what happens when a table is replaced or split under it, and keys that are not equal to themselves. Then the versions of the map functions for common keys, what the compiler does by itself, and how two tasks in one map are noticed.

```maps-loop seed=118 entries=5 tables=0 | A loop over the ten points of the program. In the middle of it five points are put in, and one that the loop has not come to is deleted. `entryIdx` is the loop's counter before the step. The last column has the number of the slot in the table in which the loop began, also after that table has been replaced.
put 0..9
loop
next 4
put 10..14
delete 6
next 9
```

`for p, s in at` visits every entry of a map. The body of the loop may do what it likes with the map meanwhile: delete the entry it is at, or others, change them, and put in new ones, so many that the table is replaced by a larger one, in which every entry stands somewhere else. The loop has to go on, and must give no entry twice.

[The page before](groups.md) has the memory of a map and the operations on it. This one uses its names. Of the loop, the random beginning and the jumps over empty slots can wait, and so can the versions for common keys and the test for misuse: [what each costs you](#what-can-be-left-out-at-first).

## What a loop promises

1. Each entry that is there from the beginning of the loop to its end is visited exactly once.
2. An entry that is deleted before the loop has come to it is not visited.
3. An entry whose element is changed before the loop has come to it is visited with the new element.
4. An entry that is put in during the loop is visited once or not at all.
5. There is no promised order, and two loops over the same map may differ.

An entry that is deleted and put in again counts as a new one: it may be visited a second time.

The fifth looks like a freedom, but the runtime takes trouble over it. If the order were the same each time, programs would come to rely on it without meaning to, and break when a seed or a table's size changes. So a loop begins at a random place.

## The record of a loop

The compiler makes room for this record in the frame of the function, sets it to zero, and calls `mapIterStart(type, map, record)`. After each turn it calls `mapIterNext(record)`. The loop ends when `key` is `nil`. `key` and `elem` are the first two fields because compiled code reads them itself, and it copies what they point to into the loop's variables before the body runs.

```layout 96 of=runtime/lib/internal/runtime/maps/table.gl:Iter | The record of a loop. A body that starts another loop over the same map has a second one.
8 key
8 elem
8 typ
8 m
8 entryOffset
8 dirOffset
8 clearSeq
1 globalDepth
7 -
8 dirIdx
8 tab
8 group
8 entryIdx
```

{{check fields runtime/lib/internal/runtime/maps/table.gl Iter}}
| Field | Type | Meaning |
|---|---|---|
| `key` | `rawptr` | the address of the present key, `nil` at the end |
| `elem` | `rawptr` | the address of its element |
| `typ` | `?*abi.MapType` | the map's type |
| `m` | `?*Map` | the map, or `None` if it was empty at the start |
| `entryOffset` | `u64` | a random number: where in each table the loop begins |
| `dirOffset` | `u64` | another one: where in the directory it begins |
| `clearSeq` | `u64` | the map's `clearSeq` at the start |
| `globalDepth` | `u8` | the map's `globalDepth` when `mapIterNext` was last called |
| `dirIdx` | `int` | how many entries of the directory are done, or -1 if the map was small at the start |
| `tab` | `?*table` | the table that the loop is in, or `None` before it has looked the next one up |
| `group` | `groupReference` | the group that it is in; for a map that was small the one group |
| `entryIdx` | `u64` | how many slots of the table are done |

`dirIdx` and `entryIdx` count from 0. The places they stand for are found by adding the offsets and taking the rest by the length, which is a power of two. So the loop goes over all tables in a circle, and over the slots of each in a circle, each time from the same offset.

```pseudo | The start, mapIterStart. All fields of the record are zero before it.
start(it, m):
    if m is nil or m.used = 0:
        return     -- key and m stay nil
    it.m <- m
    it.entryOffset <- rand()    -- first
    it.dirOffset <- rand()      -- second
    it.clearSeq <- m.clearSeq
    it.globalDepth <- m.globalDepth
    if m is small:
        it.dirIdx <- -1
        it.group <- m's group
    next(it)

next(it):          -- mapIterNext
    if it.m is nil:
        return
    if it.dirIdx = -1:
        nextSmall(it)
    else:
        nextLarge(it)
```

`dirIdx` keeps its -1 for the whole loop, whatever becomes of the map. In the listings below `m` is `it.m`. A loop that has ended may be asked again, and ends again: its counters are at the end and stay there, also if the directory doubles.

## One entry

A step of the loop finds a full slot. If the slot is in memory that still belongs to the map, the key and the element are there. If not, the slot says only which key it was, and the map is asked what has become of it. `find` is the search of [the page before](groups.md#searching), which goes to the table that the key belongs to now.

```pseudo | What the loop gives for a full slot. moved says that the slot is in a table or a group that the map has replaced.
current(it, slot, moved):
    if not moved:
        return the slot's key and element
    now <- find(it.m, key of slot)
    if now is a slot:
        return the key and element of now
    if key of slot is not equal to itself
            and it.clearSeq = m.clearSeq:
        return the slot's key and element
    return nothing
```

Both the key and the element are taken from the new place. The key may have been written again since, if [its type asks for that](groups.md#putting-an-entry-in).

## A map that was small

```pseudo | The next entry, if the map was small when the loop began.
nextSmall(it):
    while it.entryIdx < 8:
        i <- (it.entryIdx
              + it.entryOffset) mod 8
        add 1 to it.entryIdx
        if slot i of it.group is full:
            e <- current(it, slot i,
                         m.dirLen > 0)
            if e is not nothing:
                return e
    it.key <- nil
```

"Return" here and below means to put the two addresses into `it.key` and `it.elem`.

If the map gets a ninth entry during the loop, it makes a table and copies the entries. The old group stays as it was, and `it.group` still points to it. It says which keys the loop has to give, and nobody writes to it any more.

## A map with tables

```pseudo | The next entry, if the map had tables when the loop began.
nextLarge(it):
    more <- m.globalDepth - it.globalDepth
    it.dirIdx <- it.dirIdx << more
    it.dirOffset <- it.dirOffset << more
    it.globalDepth <- m.globalDepth

    while it.dirIdx < m.dirLen:
        if it.tab is None:
            d <- (it.dirIdx
                  + it.dirOffset)
                 and (m.dirLen - 1)
            it.tab <- directory[d]
            it.dirOffset <- it.dirOffset
                - (d - it.tab.index)
        e <- nextIn(it, it.tab)
        if e is not nothing:
            return e
        n <- m.globalDepth
             - it.tab.localDepth
        it.dirIdx <- it.dirIdx + 2 ^ n
        it.tab <- None
        it.entryIdx <- 0
    it.key <- nil
```

`it.tab` is kept from one call to the next, and not looked up again. This is the heart of it.

`dirOffset` is corrected once at most. The random place may be in the middle of several entries of the directory that point to one table. The loop then moves its beginning back to the first of them. From there on it goes from the first entry of one table to the first entry of the next, and after `dirLen` entries it is where it began.

`nextIn` goes over the slots of one table by their numbers: slot `s` is slot `s mod 8` of the group `s / 8`.

```pseudo | The next entry of a table, or nothing if it is at its end.
nextIn(it, t):
    c <- t.capacity
    if it.entryIdx >= c: return nothing

    s <- (it.entryIdx + it.entryOffset)
         and (c - 1)
    it.entryIdx <- it.entryIdx + 1
    if slot s is full:
        e <- current(it, s, t.index = -1)
        if e is not nothing: return e

    while it.entryIdx < c:
        s <- (it.entryIdx
              + it.entryOffset)
             and (c - 1)
        j <- the first full slot from s on
             in the group of s
        if there is none:
            j <- the first slot of the
                 next group
            it.entryIdx <- it.entryIdx
                           + j - s
            go on with the while
        it.entryIdx <- it.entryIdx + j - s
        if it.entryIdx >= c:
            return nothing
        k <- the first full slot after j
             in its group, or the first
             slot of the next group
        it.entryIdx <- it.entryIdx + k - j
        e <- current(it, j, t.index = -1)
        if e is not nothing: return e
    return nothing
```

The first half looks at a single slot. In a table that is well filled the next slot is nearly always full, and this is the shortest way to it. The second half reads a control word and jumps from one full slot to the next. It makes loops over almost empty tables fast, such as one that was made with a large hint.

A loop that steps from slot to slot, without jumps, keeps the five promises as well. The two differ in what they do with new entries. The second half has already moved `entryIdx` past the slots that were empty, so an entry that the body puts into one of them is not visited.

## The loop at the top of the page

The seed is 118, as on the page before, `entryOffset` is 5, and `dirOffset` 0. The table has 16 slots, so the loop begins at slot 5 of group 0. That one and the next two are empty. `nextIn` looks at one of them alone and at the others by their control word, and finds slot 8, the first of group 1. It leaves with `entryIdx` at 4, which the next row shows. 4 stands for slot 9, the next full one.

After four turns the body puts in five points. The first four find room: the points 10,100 to 13,169 all go to group 0, where slots 2 to 5 are free. The slot of 13,169 is the one that the loop looked at first, so it will not come there again. Entry 15, which is 14,196, finds `growthLeft` at 0. The table is replaced by one of 32 slots, and gets an `index` of -1.

The loop goes on through the old table and asks the map for each key. 6,36 is gone, so it goes on to the next. The points 10,100 to 12,144 are in the old table and are visited. 14,196 never was in it, and is not.

This figure was made by a map that is written from the pseudocode, since nobody can choose the random numbers of a real one. The site's check compares the two, turn by turn.

## When the table is replaced

What can happen to the tables while a loop runs, and why the promises hold:

**Another table is replaced or split.** If the loop has been there, nothing is left to do. If not, it finds the new table in the directory when it comes there, with every entry in it.

**The loop's own table is replaced by a larger one.** The loop goes on through the old one. No one writes to it, so each key that was in it when it was replaced stands in one slot, and is given at most once. The map is asked about each, so deletions and changes are seen. Entries that came later are only in the new table, and are not visited, which the fourth promise allows. If the loop went to the new table instead, it could not know which entries it has given already: they stand in another order there.

**The loop's own table is split.** The same holds. When the old table is done, the loop has to pass over both halves. It advances by `2 ^ (globalDepth - localDepth)` entries of the directory, with the `localDepth` of the *old* table. That covers all entries that ever pointed to it, whatever stands there now.

**The directory doubles.** What was entry `i` is now `2i` and `2i + 1`. So `dirIdx` and `dirOffset` are doubled too, once for each doubling, and stand for the same place as before. A rest by a power of two allows it: `2a mod 2n` is `2 (a mod n)`.

**Tombstones are made empty.** No entry moves, so the loop does not notice.

**A new entry fills a slot of the loop's own table.** If the loop has not come to that slot yet it is visited, else not.

Entries never move inside a table. Many tables of this kind clean themselves by moving entries when there are too many tombstones. Here that would break loops, and it is why a table with many tombstones is replaced, or [pruned](groups.md#tombstones-that-are-taken-back) without moving anything.

A loop costs time in proportion to the slots of the map and not to its entries. A map that was large once and has ten entries left still has all its groups, and a loop reads the control word of each.

## Keys that are not equal to themselves

A float that is not a number, a NaN, is not equal to anything, not even to itself. Such a key can be put into a map again and again, and each time makes a new entry. It cannot be found, and not deleted. Only a loop shows it, and only `clear` removes it. Since all NaNs would have the same hash and fill the same groups, `Hasher` gives a random number for one.

In a table that was replaced this makes trouble: the loop asks the map for the key and gets nothing, as if it had been deleted. But a NaN cannot have been deleted. So `current` tests whether the key is equal to itself, and if not, takes the entry from the old slot. It cannot have been changed either. The only thing that may have happened to it is `clear`, and that is what `clearSeq` is for: if the map was cleared since the loop began, the entry is gone.

```file maps/nan.gl | Three entries with a NaN as key. The body makes the map grow, and the second time clears it.
import std.fmt;

fn turns(clearing: bool) int {
	val m: Map<f64, int> = {};
	var zero = 0.0;
	for i in 3 {
		m[zero / zero] = i;
	}
	var n = 0;
	for k, _ in m {
		if k != k {
			n++;
		}
		for i in 100 {
			m[f64(i)] = i;
		}
		if clearing {
			clear(m);
		}
	}
	return n;
}

fn main() {
	fmt.println(turns(false), turns(true));
}
```

```run | How many of the three are visited.
gloss run maps/nan.gl
```

```output
3 1
```

## What the compiler does itself

[[The compiler => 3.34]] turns each operation into a call, and [the list of these functions](../ref/runtime-calls.md) has their exact types. This is what it expects from them, and what it does without them.

**Reading** `m[k]` calls `mapaccess1`, which returns the address of an element and never `nil`. If the key is not there it is the address of 1,024 bytes of zero that all types share, and so the value is zero. For a larger element the call is `mapaccess1_fat`, with the address of a larger piece of zeros. `val v, ok = m[k]` calls `mapaccess2`, which returns `ok` too. Nobody may write to what these return.

**Writing** calls `mapassign`, and then writes the element to the address that it returns. `m[k] += 1` reads and writes there, with one call. `/=` and `%=` read with a call of their own first, since a division by zero panics and must not leave a new entry behind. The runtime is done with the map before the element is written.

**A `nil` map** reads as empty. A write through a variable makes the map first: the compiler puts the test in front of the call. Where it cannot, because the map is a parameter, `mapassign` panics.

**`len(m)`** is no call: it is 0 for `nil`, and else a load of the first 8 bytes.

**A map on the stack.** If a map does not outlive its function, its record is in the function's frame, and so is its first group if the hint is at most 8. The program's map is such a one. Its record gets a seed and the address of the group, with no call but that of `rand`:

{{dump asm main in running/maps.gl :: $main..autotmp_22-144(SP), R0 :: CALL runtime.rand +1 | $-9187201950435737472, runtime.rand | The map of the program is made: 48 bytes of zero for the record, 264 for the group, `80` in every control byte, the group's address at the offset 16 of the record, and the seed at the offset 8.}}

If the hint is known only when the program runs, the compiled code compares it with 8, takes a group from the frame if it is not larger, and calls `makemap(type, hint, record)`. The runtime then does what [`make`](groups.md#clearing-and-making-room-before) says to the record that it is given, and leaves the `dirPtr` that it finds there if the hint is at most 8. If the last argument is `nil` it makes the record too.

The runtime does not know where the memory is. When the map grows, the table is made in the heap, and the group in the frame is left alone. A small map on the stack costs no allocation at all, which is the most important thing that is done for small maps.

**A loop that only deletes**, `for k in m { delete(m, k); }`, becomes `clear(m)` if every value of the key's type is equal to itself.

## Versions for common keys

The functions of the page before call `Hasher` and `Equal` through the descriptor, and take the key's address. For an `int` this is far more work than the comparison of two numbers. So there are more versions of `mapaccess1`, `mapaccess2`, `mapassign` and `mapdelete`, which get the key itself in a register. All give the same results, and may be used on one map in turn. The memory is the same too, but for the last point below. The compiler chooses one by the type of the map:

```pseudo | The ending of the function's name.
if the element is larger than 128 bytes:
    the general one
if a key is equal to another just when its
        bytes are the same:
    4 bytes, no pointer:   fast32
    8 bytes, no pointer:   fast64
    8 bytes, a pointer:    fast64,
        and for mapassign  fast64ptr
if the key is a string, or a struct with
        a string and nothing else:
    faststr
else the general one
```

{{check maps-versions}}
| Type of the map | `mapassign` | Why |
|---|---|---|
| `Map<int, int>` | `fast64` | |
| `Map<Point, int>` | `fast64` | two `i32` side by side are 8 bytes without a gap |
| `Map<*Point, int>` | `fast64ptr` | the collector has to be told of the pointer that is written |
| `Map<rune, int>` | `fast32` | |
| `Map<Array<u16, 2>, int>` | `fast32` | |
| `Map<string, int>` | `faststr` | |
| `Map<Name, int>` | `faststr` | `Name` is `struct { s: string }` |
| `Map<int, Array<int, 16>>` | `fast64` | the element has 128 bytes |
| `Map<int, Array<int, 17>>` | `general` | and here 136 |
| `Map<bool, int>`, `Map<u8, int>`, `Map<Suit, int>` | `general` | there is no version for one byte. `Suit` is an enum without fields |
| `Map<f64, int>` | `general` | `0.0` and `-0.0` are equal and have other bytes |
| `Map<Segment, int>` | `general` | 16 bytes: two points |
| `Map<Mixed, int>` | `general` | an `i32` and an `i64`, with a gap between them |
| `Map<any, int>`, `Map<Shape, int>` | `general` | equality depends on what is in the value |

What they do in another way than the general ones:

- **The hash** is a direct call of the function for 4 bytes, for 8 or for a string. It has to be the same number that `Hasher` would give, since a table that grows uses `Hasher`, as does a loop.
- **A small map is read without a hash**, if the key has 4 or 8 bytes. Eight comparisons of numbers cost less. The slot has to be full *and* have the key, since an empty slot may hold any old key.
- **A long string that is read in a small map.** To hash more than 64 bytes would cost more than the search. So each full slot is tested for the same length, the same first 8 bytes and the same last 8. If none passes, the key is not there. If one does, it is compared in full, and that decides. If several do, the search begins anew with the hash.
- **A string is written again** each time it is assigned to, as [`NeedKeyUpdate`](groups.md#putting-an-entry-in) asks. The keys of the other two never need it.
- **`mapdelete`** in these versions only passes the key's address on to the general one.
- **Pruning** is done by these versions of `mapassign`, and not by the general one. The source gives no reason, and Go's has the same difference. It looks forgotten: `prune` has a line for a key that is not equal to itself, and one for a key in memory of its own, and no key of these versions is either. A queue of a hundred entries with a struct of two `int`s as key soon has a table of 512 or 1,024 slots, where 256 are enough with pruning. The larger table can be the faster one, though. With 150 entries, a trial of the general version with pruning took about one and a half times as long for each entry that came and went, since the table was looked through again and again. With 100, 200 and more there was no such difference. A version of yours can prune in all of them. Its tables are then not the same as the runtime's for such keys, and everything else is.

## Two tasks at once

A map has no lock. A program that uses one from several tasks has to [[lock it itself => 8.27]] if one of them writes. If it does not, the table is soon wrong: a slot is lost, or a table that has been replaced gets a new entry. The runtime cannot prevent it cheaply, but it can often notice, and then it stops the program.

`writing` is 0 as long as no one changes the map.

```pseudo | Around every put, delete and clear.
if m.writing is not 0:
    fatal "concurrent map writes"
hash <- Hasher(key, m.seed)
m.writing <- m.writing xor 1
...                    -- the change
if m.writing is 0:
    fatal "concurrent map writes"
m.writing <- m.writing xor 1
```

If two tasks pass the first test together, both flip the bit. After the second it is 0 again, and the first of them that comes to the second test finds it so. A plain store of 1 would hide that. The bit is flipped only after the hash was worked out, since `Hasher` may panic. A program that catches the panic would be left with a map that seems to be written for ever.

A read only tests once, at its start. A read or a delete in a map without entries returns before the first test, and so does a `clear` that has nothing to do. All of these are ordinary loads and stores, not atomic ones, so the test may miss a race. It never reports one that is not there.

| Who finds the bit set | The program ends with `fatal error:` and |
|---|---|
| a put, a delete or `clear` | `concurrent map writes` |
| a read | `concurrent map read and map write` |
| the next step of a loop | `concurrent map iteration and map write` |
| a copy | `concurrent map clone and map write` |

These are not panics. No [[deferred call => 8.9]] runs and nothing catches them, because the memory may be wrong already. The program ends with status 2.

A loop asks when it takes the next entry. The body is free to change the map, since each change is over before the body goes on.

## Keys that have no hash, and nil

A key of the type `any` may hold a value that cannot be compared, such as a list. `Hasher` panics for it. An empty map does not call `Hasher`, but the same mistake should not depend on how many entries there are. So a read or a delete in an empty or `nil` map looks at the key too, if the flag 2, `HashMightPanic`, is set: it walks through the parts of the key by its type, and panics if a part that is an `any` or an interface holds something without `Equal`.

```file maps/misuse.gl | Five mistakes. For the first three the program sets the bit itself, as another task might have.
import std.fmt;
import std.os;
import std.unsafe;

fn put(m: Map<int, int>) { m[1] = 1; }

fn main() {
	val m = {1: 2, 3: 4};
	val mistake = os.args().get(0).unwrap("");
	if ["write", "read", "loop"].contains(mistake) {
		unsafe {
			val record = *(*rawptr)(unsafe.Pointer(&m));
			*(*u8)(unsafe.add(record, 34)) = 1;
		}
	}
	val list = [1];
	val any1: Map<any, int> = {};
	match mistake {
		"write" => { delete(m, 1); },
		"read" => fmt.println(m[1]),
		"loop" => for k in m { fmt.println(k); },
		"key" => fmt.println(any1[list]),
		_ => put(nil),
	}
}
```

```run | The first line that each prints, and the status it ends with.
gloss build -o misuse maps/misuse.gl
for mistake in write read loop key nil; do
	status=0
	./misuse $mistake 2>out || status=$?
	echo "$status $(head -n 1 out)"
done
```

```output
2 fatal error: concurrent map writes
2 fatal error: concurrent map read and map write
2 fatal error: concurrent map iteration and map write
2 panic: hash of unhashable type: []int
2 panic: assignment to entry in nil map
```

The fourth names the type in Go's way, and says it otherwise than for a map with entries in it, where the text is `runtime error: hash of unhashable type []int`. Both are mistakes of the runtime and nothing to copy: the type is a `List<int>`.

## What it costs

| Nanoseconds for one | 8 entries | 1,000 | 1,000,000 |
|---|---|---|---|
| read, an `int` that is there | {{m maps.get8}} | {{m maps.get1000}} | {{m maps.get1000000}} |
| read, an `int` that is not | {{m maps.miss8}} | {{m maps.miss1000}} | {{m maps.miss1000000}} |
| read, a string of about 19 characters | {{m maps.text8}} | {{m maps.text1000}} | {{m maps.text1000000}} |
| read, a pair of `int`s, by the general version | {{m maps.pair8}} | {{m maps.pair1000}} | {{m maps.pair1000000}} |
| put into a new map that grows | {{m maps.put8}} | {{m maps.put1000}} | {{m maps.put1000000}} |
| put into a new map with a hint | {{m maps.room8}} | {{m maps.room1000}} | {{m maps.room1000000}} |
| a turn of a loop | {{m maps.loop8}} | {{m maps.loop1000}} | {{m maps.loop1000000}} |

Measured on an {{m maps.machine}} on {{m maps.date}}, with random keys, each number the best of seven rounds (`gloss run ./gen -measure -area maps`). Other programs ran on the machine at the same time, so the numbers are rough. In a map of a million entries most reads wait for memory: a search loads the entry of the directory, the table, and a group, each from another place.

## What can be left out at first

- **The versions for common keys.** Let every ending be another name of the general function, with the key put into memory. The results are the same.
- **The jump by control words** in loops, and the random beginning. With both offsets 0 the promises still hold.
- **The test for two tasks**, in a runtime with one thread. Keep the byte in the record: its place is known to the compiler.
- The case of a key that is not equal to itself cannot be left out if maps with floats as keys exist. The first loop over such a map that grows would lose entries.

## How to test your own

1. **The promises, against a model.** Keep a list of the entries, and for each running loop the entries that were there at its start and have not been deleted since. When a loop gives a key, it must be in the map now, with that element, and must not have been given before, unless it was deleted in between. When the loop ends, none of those that were there all the time may be missing. Let several loops run at once, and do some random operations between two turns: puts, deletes, and now and then a `clear`.
2. **Make the hard cases frequent.** A loop has to be running when its table is replaced, when it is split with and without a longer directory, and when the directory doubles twice between two turns. Start loops when a table is nearly full. For a table that is in several entries of the directory, use keys whose hash begins with four zeros, and let loops begin at every offset.
3. **The order**, against the real one, if you want the same: a program can run a loop by reflection, `reflect.valueOf(m).mapRange()`, and read the record. It starts 24 bytes into the `MapIter`. After the first turn its `entryOffset` is the random number, and its `dirOffset` too, but for the correction, which changes nothing in the order. Give both to your own loop, and it must give the same keys in the same turns.
4. **The versions against each other.** The same operations through the general functions and through the others must give the same memory, as long as there are fewer tombstones than a tenth of a table.
