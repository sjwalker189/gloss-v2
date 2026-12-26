title: Orders that reach the output
tab: Orders in the output
chapter: L.3
place: 3
need: Required to give the same bytes as the released compiler. A compiler that need not do so may use any heap, any sort and any random numbers.
search: Where the order in which equal things are taken changes the bytes that the Gloss compiler and linker write: a heap, an unstable sort and a generator of random numbers. The page gives the three algorithms exactly, with every constant, says where each is used, and shows by experiment which uses can be seen in the output.

```seams-heap | A heap of six blocks. Each has its depth in a tree and a letter, and the deepest has to come out first. `b`, `c` and `f` are equally deep. They come out as `b`, `f`, `c`: neither in the order of the letters nor in the opposite one, but always in this one.
a:2 b:5 c:5 d:1 e:3 f:5
init
pop
pop
pop
```

A priority queue gives back the entry that comes first. A sort puts a list in order. Both are used everywhere, and any book has them. But what do they do with two entries of which *neither* comes first? Any answer is right, and the answers are not the same. If the entries are phis that get numbers, or relocations that are written to a file, the answer can be seen in the compiler's output.

So a rebuild that has another queue or another sort makes programs that work and are not the same bytes. That costs you the best test there is, [to compare with the real one](stages.md). This page has the three pieces for which the answer matters, exactly enough to copy: a heap that two passes use, a sort that is called in more than forty places, and random numbers that are drawn only on request. After them it says [which uses can be seen in the output](#where-equal-entries-can-be-seen).

## The heap

The queue is a list in which the entry at the place *i* never comes after those at 2*i* + 1 and 2*i* + 2. So the first entry of all is at the place 0. Its **parent** is what the entry at 2*i* + 1 or 2*i* + 2 has at *i*.

The heap does not know what the entries are. Its user gives it five functions: how many there are, whether the entry at one place comes *before* that at another, how to exchange two, how to add one at the end, and how to take the last one away.

```pseudo | The heap. The list has the places 0 to its length - 1. div gives the whole part. before(j, i) asks whether the entry at the place j comes strictly before the one at i.
init():
    n <- length of the list
    for i from n div 2 - 1 down to 0:
        down(i, n)

push(x):
    append x to the list
    j <- length of the list - 1
    while j > 0:
        i <- (j - 1) div 2   -- the parent
        if not before(j, i):
            return
        swap the entries at i and j
        j <- i

pop():            -- of a list not empty
    n <- length of the list - 1
    swap the entries at 0 and n
    down(0, n)
    take the last entry away and return it

down(i, n):   -- only the first n places
    loop:
        j <- 2*i + 1
        if j >= n:
            return
        if j + 1 < n and before(j + 1, j):
            j <- j + 1
        if not before(j, i):
            return
        swap the entries at i and j
        i <- j
```

Four things decide what happens to equal entries:

- `down` takes the left of two equal children.
- An entry moves only if it comes strictly before the other. An equal one stays.
- `pop` brings the *last* entry to the front, and lets it sink.
- `init` begins with the last entry that has a child and goes to the first. Pushing the entries one by one would also give a heap, and another one.

The pass that places phis fills its list and calls `init` once, then takes entries out and pushes new ones in turns. The scheduler starts with an empty list and only pushes. With an empty list, or one of one entry, `init` does nothing. The package has two more functions, to take an entry out of the middle and to move one that has changed. Nothing calls them.

An entry takes at most as many steps as the tree is high, so a queue of 1,000 entries needs about ten for each push and pop.

## The unstable sort

The sort is a **pattern-defeating quicksort**. A quicksort chooses an entry, the *pivot*, puts everything smaller before it and the rest after it, and does the same with both parts. This one adds four things: short lists are sorted by insertion, a list that is nearly in order is noticed, one in which the choice of the pivot was bad several times is sorted with a heap, and entries equal to a pivot that is known already are set aside.

It is the function `sortUnstableBy` of the library, and [[the chapter on sorting => P.5]] compares it with the stable one. It stands here because the compiler's output depends on each of its numbers. In the boxes `less(i, j)` asks whether the entry at the place *i* is strictly less than the one at *j*. The comparison is only ever asked this question. `bits(n)` is how many binary digits *n* has: 0 for 0, 1 for 1, 4 for 13, 5 for 16. Where a box says `return` in a loop, the whole function ends.

```pseudo | A list of n entries is sorted by sort(0, n, bits(n)). a is the first place of a part, and b the first behind it. limit belongs to the call: what a call takes away from it is not seen by its caller.
sort(a, b, limit):
    balanced <- true
    divided <- true
    loop:
        size <- b - a
        if size <= 12:
            insertion(a, b)
            return
        if limit = 0:
            heapsort(a, b)
            return
        if not balanced:
            scatter(a, b)
            limit <- limit - 1
        pivot, order <- choose(a, b)
        if order = falling:
            reverse the places a to b-1
            pivot <- (b - 1) - (pivot - a)
            order <- rising
        if balanced and divided
                and order = rising:
            if nearly(a, b):
                return
        if a > 0 and
                not less(a - 1, pivot):
            a <- equal(a, b, pivot)
            go on with the next turn
        m, divided <- divide(a, b, pivot)
        if m - a < b - m:
            balanced <-
                m - a >= size div 8
            sort(a, m, limit)
            a <- m + 1
        else:
            balanced <-
                b - m >= size div 8
            sort(m + 1, b, limit)
            b <- m
```

After a division the smaller part is sorted by a call, and the loop goes on with the larger one. So the calls are never nested deeper than `bits(n)`.

```pseudo | Short parts, and the choice of the pivot. choose is only called for more than twelve entries. No entry moves in it: median exchanges places in its own three variables, and counts.
insertion(a, b):
    for i from a + 1 to b - 1:
        j <- i
        while j > a and less(j, j - 1):
            swap(j, j - 1)
            j <- j - 1

choose(a, b):
    size <- b - a
    swaps <- 0      -- median counts in it
    q <- size div 4
    i, j, k <- a + q, a + 2*q, a + 3*q
    if size >= 50:
        i <- median(i - 1, i, i + 1)
        j <- median(j - 1, j, j + 1)
        k <- median(k - 1, k, k + 1)
    j <- median(i, j, k)
    if swaps = 0:
        return j, rising
    if swaps = 12:
        return j, falling
    return j, unknown

median(x, y, z):         -- three places
    if less(y, x):
        exchange x and y
        swaps <- swaps + 1
    if less(z, y):
        exchange y and z
        swaps <- swaps + 1
    if less(y, x):
        exchange x and y
        swaps <- swaps + 1
    return y
```

Twelve is all four medians with three exchanges each. A part of fewer than 50 entries has one median and never more than three, so it is never found to be falling.

```pseudo | The two ways to divide. The pivot waits at the place a. divide leaves it at m, with the smaller ones before it, and also says whether nothing had to be exchanged. equal is for a part that has nothing smaller than the pivot; it returns the first place of what is greater.
divide(a, b, pivot):
    swap(a, pivot)
    i, j <- a + 1, b - 1
    untouched <- true
    loop:
        while i <= j and less(i, a):
            i <- i + 1
        while i <= j and not less(j, a):
            j <- j - 1
        if i > j:
            swap(j, a)
            return j, untouched
        swap(i, j)
        i, j <- i + 1, j - 1
        untouched <- false

equal(a, b, pivot):
    swap(a, pivot)
    i, j <- a + 1, b - 1
    loop:
        while i <= j and not less(a, i):
            i <- i + 1
        while i <= j and less(a, j):
            j <- j - 1
        if i > j:
            return i
        swap(i, j)
        i, j <- i + 1, j - 1
```

Why `equal` is right: the entry at `a - 1` is a pivot of an earlier division, or the last of those set aside, and nothing from `a` on is less than it. If it is not less than the new pivot either, the two are equal, and so the new pivot is a least entry of the part.

```pseudo | A part that seems to be in order gets five repairs. True means that it is sorted now.
nearly(a, b):
    i <- a + 1
    5 times:
        while i < b and
                not less(i, i - 1):
            i <- i + 1
        if i = b:
            return true
        if b - a < 50:
            return false
        swap(i, i - 1)
        if i - a >= 2:
            j <- i - 1
            while j >= 1 and
                    less(j, j - 1):
                swap(j, j - 1)
                j <- j - 1
        if b - i >= 2:
            j <- i + 1
            while j < b and
                    less(j, j - 1):
                swap(j, j - 1)
                j <- j + 1
    return false
```

`i` is not put back after a repair: the next search begins where the last one ended. After five repairs the function gives up without looking whether the last one was enough. `j >= 1` is right although the part begins at `a`: nothing in the part is less than what stands before it, so the loop ends there at the latest.

```pseudo | What is done after a bad division, and at last. r is a number of 64 bits without a sign, and what is shifted out is lost.
scatter(a, b):
    size <- b - a
    r <- size
    mask <- 2^bits(size) - 1
    mid <- a + 2 * (size div 4)
    for t from mid - 1 to mid + 1:
        r <- r xor (r << 13)
        r <- r xor (r >> 7)
        r <- r xor (r << 17)
        o <- r and mask
        if o >= size:
            o <- o - size
        swap(t, a + o)

heapsort(a, b):
    n <- b - a
    for i from (n - 1) div 2 down to 0:
        sift(a, i, n)
    for i from n - 1 down to 0:
        swap(a, a + i)
        sift(a, 0, i)

sift(a, i, n):     -- the greatest goes up
    loop:
        c <- 2*i + 1
        if c >= n:
            return
        if c + 1 < n and
                less(a + c, a + c + 1):
            c <- c + 1
        if not less(a + i, a + c):
            return
        swap(a + i, a + c)
        i <- c
```

The random numbers of `scatter` have the size of the part as their seed, so the same list always gives the same result. This is not the generator of the next section.

{{check seams-sorted}}
| Keys | Places after the sort | |
| --- | --- | --- |
| `2 1 2 1` | `1 3 0 2` | twelve entries or fewer: as a stable sort |
| `1 1 1 1 1 1 1 1 1 1 1 1 1` | `0 1 2 3 4 5 6 7 8 9 10 11 12` | in order already, so nothing moves |
| `2 2 2 2 2 2 2 2 2 2 2 2 1` | `12 6 2 3 4 5 0 7 8 9 10 11 1` | a stable sort would give 12, 0, 1 and so on |
| `1 0 1 0 1 0 1 0 1 0 1 0 1 0` | `9 1 13 3 7 5 11 12 6 0 10 8 4 2` | the zeros first, and neither they nor the ones in their old order |

The places count from 0, in the list before the sort. Work out the third row by hand if yours differs: 13 entries, so `choose` takes the places 3, 6 and 9 and finds no exchange; `nearly` finds the last entry out of place and gives up, since the part is short; `divide` brings the pivot from the place 6 to the front, exchanges the entry at 1 with the smaller one at the end, and at last exchanges that with the pivot.

The order of what is *not* equal is always right, and that of equal entries depends on where they stood. So the input has to be in the same order too.

## The random numbers

The toolchain draws random numbers for two settings that shake it. In a normal build it draws none. They are here for whoever wants to look at the same shaken build as the real compiler:

- `-randlayout=N` of the linker puts the functions of a program in an order drawn with the seed N, or leaves them as they are for 0. It is there to see whether the speed of a program depends on where its functions lie. The linker calls `shuffle` once, for its list of functions without the first, if that is `go:buildid`, and without those of C objects behind it. Then it sorts the list by the kind of symbol with a stable sort.
- `-d=ssa/check/seed=N` of the compiler shuffles the values of each block before each pass, as long as [[they are not scheduled => 4.18]], to find a pass that depends on their order. `-d=ssa/check/on` does so with the seed 0.

The generator is the one known as SplitMix64. Its state is one number of 64 bits, and the seed is the first state. A negative seed is its 64 bits without a sign. All sums and products are cut to 64 bits.

```pseudo | The generator, and what is made with it. m is a new list of n numbers.
next():
    state <- state + 0x9e3779b97f4a7c15
    z <- state
    z <- z xor (z >> 30)
    z <- z * 0xbf58476d1ce4e5b9
    z <- z xor (z >> 27)
    z <- z * 0x94d049bb133111eb
    return z xor (z >> 31)

below(n):         -- 0 to n-1; n is not 0
    limit <- 2^63 - (2^63 mod n)
    loop:
        v <- next() >> 1
        if v < limit:
            return v mod n

permutation(n):
    for i from 0 to n - 1:
        j <- below(i + 1)
        m[i] <- m[j]
        m[j] <- i
    return m

shuffle(n):       -- a list that is there
    for i from n - 1 down to 1:
        j <- below(i + 1)
        swap the entries at i and j
```

`below` throws a number away and draws another if it is one of the last few that would make small results more likely than large ones. For an *n* below a million that happens once in more than nine million million draws. With the large *n* of the table's fourth row it happens to one draw in four, and there a program shows whether it does this step. `permutation` draws a number also for *i* = 0, where only one is possible, and `shuffle` does not.

{{check seams-random}}
| Asked | Seed | Gives |
| --- | --- | --- |
| three times `next()` | `1` | `910a2dec89025cc1 beeb8da1658eec67 f893a2eefb32555e` |
| three times `next()` | `-1` | `e4d971771b652c20 e99ff867dbf682c9 382ff84cb27281e9` |
| five times `below(10)` | `1` | `2 9 5 7 0` |
| five times `below(6917529027641081857)` | `3` | `1046394712501569526 6459067610863555780 5653693546300468864 672077022357742823 1996298423616916683` |
| `permutation(10)` | `1` | `8 3 7 6 5 9 1 0 4 2` |
| `shuffle(10)` of 0 to 9 | `1` | `6 0 1 9 5 4 8 7 3 2` |

The shuffling of the values is a loop of its own. The seed is the [CRC-32](numbers.md#hashes-and-checksums) of the function's name combined with N by exclusive or, so each function has the same numbers whichever others are compiled. The generator is made once for a function, and goes on from pass to pass.

```pseudo | Before each pass, for a function that is not scheduled yet, for each block in order. The list has the block's values.
n <- length of the list
for i from 0 to n - 2:
    j <- i + below(n - i)
    swap the entries at i and j
```

What this setting shows is worth knowing before you compare anything. The passes are right for any order of the values, but their output is not the same. With the seed 1, {{m seams.shaken1}} of the {{m seams.packages}} packages came out otherwise, and with the seed 2 it was {{m seams.shaken2}}. So the order of the values in a block is a part of what a pass hands on. A rebuild whose dumps have the right values in another order will not end with the same bytes.

## Where equal entries can be seen

It was tried. In a copy of the compiler one piece was replaced by another that is also right, and both compilers were given the {{m seams.packages}} packages of the compiler itself with those of the runtime and the library that it needs. This is how many of the compiled packages were then not the same:

| Replaced | By | Packages that differ |
| --- | --- | --- |
| the heap | a queue that takes, of equal entries, the one that came first | {{m seams.heapFirst}} |
| the heap | one that takes the one that came last | {{m seams.heapLast}} |
| the unstable sort, in the back end | a stable one | {{m seams.sortStable}} |
| the unstable sort, in the back end | a stable one that is given the list backwards | {{m seams.sortBack}} |

The third row says for how many packages a stable sort will not do. The last one is a sort that shares nothing with the real one but that the result is in order.

The heap has two users. [[Placing phis => 4.10]] has a heap only in a function of more than 500 blocks. Its entries are blocks, a deeper block in the tree of [[dominators]] comes first, and blocks of one depth are equal. The order in which the blocks come out is that in which the phis are made and get their numbers. [[Scheduling => 4.18]] has one for each block. Its comparison ends with the numbers of the two values, so no two are equal, and there any priority queue gives the same result.

The unstable sort is called in more than forty places. Where the comparison ends with a number or a name that is there once, no two entries are equal, and any sort will do. In these places the choice of the sort could be seen in the output, each with the packages that changed when only this one sort was made stable:

{{check seams-ties}}
| What is sorted | By | In | Packages |
| --- | --- | --- | --- |
| a symbol's relocations, before they are written | the offset | `compiler/lib/internal/obj/objfile.gl`, `writeObjFile` | {{m seams.siteRelocs}} |
| values that may be equal, to find out which are | the classes of their arguments | `compiler/lib/backend/ssa/cse.gl`, `cse` | {{m seams.siteSplit}} |
| a class of equal values, to find one that all others can be replaced by | the place of its block in the tree of dominators | `compiler/lib/backend/ssa/cse.gl`, `cse` | {{m seams.siteClass}} |
| loads that may be joined to pairs | operation, address, memory and offset | `compiler/lib/backend/ssa/pair.gl`, `pairLoads` | {{m seams.sitePairs}} |
| types and method tables, in the linker | what they are, then their text | `compiler/lib/backend/link/ld/data.gl`, `DodataState.dodataSect` | the program |
| the units of debugging information, in the linker | the address of their first function | `compiler/lib/backend/link/ld/dwarf.gl`, `Dwctxt.dwarfGenerateDebugSyms` | the program |
| the symbols of an executable for macOS, in the linker | kind and name | `compiler/lib/backend/link/ld/macho.gl`, `machosymorder` | the program |

The first row has a simple cause. Some relocations change no bytes and only tell the linker that a type or a method is needed. All of them have the offset 0, and a symbol of debugging information can have hundreds. Other lists have equal entries too, such as the loops of a function by their depth, or the edges between values by the number of the first. There the order did not reach the output of these packages. That is no proof that it never does.

Two things follow for a rebuild. Use the algorithms above wherever the compiler does, and do not turn an unstable sort into a stable one because it is safer. And if a list of twelve entries or fewer comes out in another order, the sort is not to blame: up to that size the unstable sort is a stable one.

## Maps

A map gives its entries in another order each time, [by intent](../maps/loops.md). Nothing of the output may come from such a loop directly. The compiler has three ways out, and a rebuild in a language whose maps have an order should keep to them all the same, for it would not notice that it relies on that order:

1. It collects the keys and sorts them. The names or numbers by which they are sorted have to be there once, or else it must not matter which of two equal entries is first: with a map even the same sort gives another order in the next run.
2. It keeps a list beside the map, in the order in which things were found, and goes over the list.
3. It uses the loop only for what does not depend on an order: to count, to find a greatest number, to fill another map.

A test for this costs little: compile everything twice, and compare. Each run has other maps.

## A list that divides badly

Whoever answers the questions of the sort can lead it astray. The entries have no keys at first. When the sort compares two of them that both have none, one gets the smallest key that is left. That is the pivot, if one of the two is likely to be it, and so each pivot turns out to be among the smallest. At the end the keys are the list:

```pseudo | n keys on which the sort above ends in heapsort, for each n from 36 to 49 and some larger ones, 123 the first of them. An entry keeps its key when it changes its place.
no entry has a key; next <- 0
likely <- the entry at the place 0
sort n entries, and each time the sort
        asks whether x is less than y:
    if neither x nor y has a key:
        if x = likely:  key of x <- next
        else:           key of y <- next
        next <- next + 1
    if x has no key:      likely <- x
    else if y has none:   likely <- y
    the answer is yes if x has a key,
        and y has a greater one or none
every entry without a key gets the key n
the keys are the list, in the order in
        which the entries stood at first
```

## How to test yours

- **The heap and the sort** against the tables here, and then against the real ones. The compiler's own packages cannot be imported by a program outside it, for the build command refuses. [Compiling by hand](numbers.md#asking-the-real-ones) goes round that. Give both lists with few different keys: with keys that are all different any sort passes. Use lengths around 12, 13, 49, 50 and some hundreds, lists that rise, that fall, and that repeat a pattern. To reach `heapsort` a list has to divide badly time after time; [the box above](#a-list-that-divides-badly) makes one. But its keys are nearly all different, and `sift` meets no equal entries. So take the larger keys in groups of two, three or five that follow each other, and make those of a group equal. Take lists of 50 entries and more that *fall* and have equal keys, too. A sort that never reverses a falling part passes with all other lists. In some of them put ten entries elsewhere, or the pivot's place after the reversal is never used. And take rising lists of 50 entries and more with four or five faults, one of them in the last two entries: only there is the second loop of `nearly` seen to be asked at the right places.
- **In place**: build the compiler with your piece in place of the real one, and compile the compiler with it, as [the page on opening a seam](open.md#a-package-of-the-tree) shows. All packages have to come out the same.
- The heap has no test of its own in the tree. The [tests of the sort](../lexer-cost.md) are the library's, and say nothing of equal entries, since the library promises nothing about them.
