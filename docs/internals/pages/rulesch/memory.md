title: When a rule may touch memory
tab: Rules and memory
chapter: 4.7
place: 2
need: The functions on addresses are speed. canMergeLoad is needed for amd64 as soon as a rule puts a load into another instruction. A wrong yes from any of them makes wrong code.
search: How the rewrite rules of the Gloss compiler know that two addresses are the same, that two pieces of memory do not overlap, that a load can become a part of another instruction, and what is in a symbol with read-only data.

{{rulesch-trace swap middle opt in running/rulesch.gl | The last lines of `swap` are `p.y = p.x; p.x = y; p.y`. The load at the end is known without loading.}}

This is `swap`:

{{code docs/internals/running/rulesch.gl swap}}

{{dump ssa swap divmod in running/rulesch.gl :: v9 = OffPtr :: v22 = | v22 = Load | `swap` before that pass. `v6` is the pointer `p`, `v8` its nil check, `v9` the address of `p.y` and `v12` that of `p.x`. The pass `opt` could do nothing here: there each use of `p` still had a nil check of its own.}}

Between a store and a load of the same place there may be other stores. To give the load the value that was stored, a rule has to know that the two addresses are the same, and that the stores between them went somewhere else. Memory is one value in SSA, so the stores stand in a chain, and a rule can look a few links back. It never knows everything about two addresses. So each question here has a safe answer, and "no" means "not known".

## The same address

`isSamePtr(p, q)` is true only if the two are certainly equal.

```pseudo | Whether p and q are known to be the same address.
same(p, q):
    if p is q: return true
    if p's operation is not q's:
        while p is an OffPtr by 0:
            p <- its argument
        while q is an OffPtr by 0:
            q <- its argument
        if p is q: return true
        if p's operation is still not q's:
            return false
    if both are an OffPtr:
        return whether their numbers are
                equal, and same(their
                arguments)
    if both are an Addr, or both are a
            LocalAddr:
        return whether they have the same
                symbol
    if both are an AddPtr:
        return whether their second
                arguments are one value,
                and same(their first
                arguments)
    return false
```

Two loads of one pointer are two values, and `same` does not see that they are equal. [[The search for equal values => 4.22]] makes one of them first.

## Memory that does not overlap

`disjoint(p, n, q, m)` is true if the n bytes at p and the m bytes at q certainly share none.

```pseudo | Whether n bytes at p and m bytes at q are known to be apart.
if n = 0 or m = 0: return true
if p is q: return false
if apart(p's type, q's type): return true
(a, i) <- base(p)
(b, j) <- base(q)
if same(a, b):
    return i + n <= j or j + m <= i
return the table below says so for a and b

base(p):
    offset <- 0
    while p is an OffPtr:
        offset <- offset + its number
        p <- its argument
    if p's operation has nilCheck:
        p <- its first argument
    return (p, offset)
```

If the bases are not known to be the same, they may still belong to things that are never in one place:

| a is | Apart from b, if b is |
| --- | --- |
| `Addr` or `LocalAddr` | `Addr`, `LocalAddr` or `SP`; also `Arg` or `ArgIntReg`, if the argument of a is `SP` |
| `Arg` or `ArgIntReg` | `SP` or `LocalAddr` |
| `SP` | `Addr`, `LocalAddr`, `Arg`, `ArgIntReg` or `SP` |
| anything else | nothing |

These are operations from before lowering. The rules of `lower` ask too, when addresses may already be an `ADDconst` or a `MOVDaddr`. `base` does not look through these. Two addresses can still have the same such base, or be apart by their types, but the table says no.

Two `Addr` or `LocalAddr` that are not the same are of two variables. A parameter that is a pointer cannot point into this function's own [[frame]], which did not exist when it was made. It can point to a global, though.

`apart` goes by the types. Both have to be pointers `*T`, not `unsafe.Pointer` and not a number, and neither T may be one that is kept off the heap. If one T is 8 bytes large and holds a pointer, and the other holds none, the two never share memory: a word is used as a pointer or it is not. Nothing else is concluded from types. A `*i64` and a `*f64` may point to one place.

In `swap` the base of both addresses is `v6`, the pointer p. The store to `p.x` has the offsets 0 to 7 and the load 8 to 15, so the rule looks one store further back, finds the same address, and takes what was stored there.

## A load inside another operation

amd64 can add a number from memory without loading it into a register first. A rule makes one operation of the load and the sum:

```text
(ADDQ x l:(MOVQload [off] {sym} ptr mem)) && canMergeLoadClobber(v, l, x) && clobber(l) => (ADDQload x [off] {sym} ptr mem)
```

The load then happens where the sum is, later than before. That is wrong if memory has changed in between. The order of values in a block is not fixed yet, but the chain of memory is: if the sum needs, by whatever way, a state of memory that comes after the one that the load reads, it cannot be moved there. `canMergeLoad(target, load)` searches backwards from target for such a state.

The word *memory* is used as [for the rounds](driver.md#the-rounds): a value is memory if its type is `mem`, or if it has several results and the last is `mem`. The call that gives a new state is memory, and so is the part that takes this state out of its results. A load of the ordinary kind is not.

```pseudo | Whether the load can be done where target is.
if the two are in different blocks:
    return false
if the load has not exactly one use:
    return false
m <- the memory that the load reads
work <- target's arguments in this block,
        but for the load
before <- not known yet
turns <- 0
while work is not empty:
    if turns = 100: return false
    turns <- turns + 1
    v <- take the last of work
    if v is a Phi: go on with the next
    if v is a pair whose second part is
            memory: return false
    if v's operation takes the address of
            a variable: return false
    if v is memory:
        if before is not known yet:
            before <- states(m)
        if v is in before:
            go on with the next
        return false
    if v's last argument is m:
        go on with the next
    add v's arguments that are in this
            block to work, in order
return true

states(m):
    list <- empty
    50 times:
        if m is a Phi, or in another
                block:
            stop
        add m to list
        if m's last argument is no memory:
            stop
        m <- m's last argument
    return list
```

- What comes from another block is worked out before this block begins, and so is a [[phi]].
- A state of memory at or before m cannot come after the load. That is `states(m)`, and `m` itself is in it.
- A value that reads m says that m is still the state at that point, so nothing before it needs to be looked at.
- An operation that takes the address of a variable, `symEffect` with `addr`, must stay behind the `VarDef` that begins the variable's life. Moving the load could force the order to break that.
- The limits of 100 and 50 only keep the search short. They give up with "no".

Only a use in the same block helps, and the load must have no other use: it would have to be done twice.

`canMergeLoadClobber(target, load, x)` asks one thing more. An instruction of amd64 puts its result into the register of its first operand, x. If x is needed afterwards it has to be copied, and nothing is gained. So x may have only one use, target. A phi x that has target as one of its two arguments may have two, if target has only one: this is `sum += a[i]`, where the sum goes round the loop and comes back into the same register. And target must not be [deeper in loops](loops.md) than the block of x, or x would be needed on each turn. After that it is `canMergeLoad`.

The loops are those of the function when the first such question is asked. The blocks do not change while rules are applied.

## What is in a symbol

Constant texts, tables and descriptions of types are [[symbols]] in the read-only data. The compiler makes them itself, so it can look at their bytes. `symIsRO` says when that is allowed: the symbol is of the kind [[symkind-object:SRODATA]], and has no [[relocations]], for where one is the bytes are filled in by the linker. `read8` to `read64` read them. An offset below 0, or at the end of the symbol or beyond, gives 0. If the offset is inside and the end is met on the way, the bytes that are missing count as 0. Both are met only in code that is never reached.

So a comparison with a short constant text becomes one with a number: `s == "Rect"` loads four bytes of `s` and compares them with 0x74636552.

The text itself is a symbol by the function `fe.stringData`, which gives the same symbol for the same text. Its name is `go:string.` and the text in quotes, up to 100 bytes. For a longer one it is `go:string..gostring.`, the length, a dot, and a hash: SHA-256 of a byte 1 and the text, the first 16 bytes of it in base64 with `=` at the end.

**Fixed loads.** `isFixedLoad(v, sym, off)` is true for two more kinds of loads, and `rewriteFixedLoad` replaces them:

1. v is a word that is a pointer, or a `uintptr`, and the symbol is read-only. Then the answer is yes if it has a relocation for an address at exactly this offset with nothing added, and otherwise no: the second case is not tried. v becomes `Addr` of the symbol that the relocation names. This turns the call of a method through a [table of methods](../ref/descriptors.md) into a call of a function that is known.
2. Else, the symbol is [the descriptor of a type](../ref/descriptors.md). Its bytes may not be written yet, so the compiler asks the type. If there is a field of a type that is `copyCompatibleType` with v at this offset, and it is `Size_`, `PtrBytes`, `Hash`, `Kind_` or `GCData`, v becomes that number or address: a `Const64` for `Size_` and `PtrBytes`, a `Const32` for `Hash`, a `Const8` for `Kind_`, and an `Addr` for `GCData`. Any other field at this offset is a no. For a type `*T` a load at the offset of the field `Elem` is known too, whatever the type of v is, and becomes the `Addr` of T's descriptor.

The type of v stays. Every `Addr` made here has the argument `sb` of the rule, the base of the globals.

Whoever finds a descriptor like this has to say that its type may now be put into an interface, or the linker may leave its methods out. The compiler notes that [with the function](../ref/object-file.md).

## Whether an interface holds a pointer

An [interface](../ref/descriptors.md) is two words: what the value is, and the value or a pointer to it. If the type is one word and a pointer itself, such as `*T`, the second word is the value. If such values can be compared too, two interfaces of that type are compared as two words, without a call. Two functions say when that is certain.

`isDirectAndComparableType(v)` asks this of the first word of an `any`:

- v is an `Addr` of a type's descriptor: the type decides.
- v is `ITab` of an `IMake`: the first argument of the `IMake` decides, by these same rules.
- Anything else is not known, a nil and a phi among them.

`isDirectAndComparableIface(v)` asks it of the first word of an interface with methods, which is the address of a table of methods:

```pseudo | It starts with table(v, 9). Only interfaces are followed through phis, and not the words themselves.
table(v, deep):
    if deep = 0: return false
    if v is an Addr: return whether its
            symbol is a table of methods
            of such a type
    if v is a ConstNil: return true
    if v is an ITab:
        return interface(v's argument,
                deep - 1)
    return false

interface(v, deep):
    if deep = 0: return false
    if v is an IMake:
        return table(v's first argument,
                deep - 1)
    if v is a Phi:
        return whether interface(a,
                deep - 1) is true for each
                argument a
    return false
```

A nil is good here, for the second word is nil then as well.

## Testing your own

Here a wrong "no" is a slow program, and nobody notices. A wrong "yes" is met only when two addresses really are the same. For `disjoint` make random chains of `OffPtr` over three or four bases, give the bases numbers so that the table is right, and compare with the ranges of numbers. Then compare the functions of std with the compiler's, as [for all rules](driver.md#testing-your-own): the rules that use these functions are applied some thousands of times there.
