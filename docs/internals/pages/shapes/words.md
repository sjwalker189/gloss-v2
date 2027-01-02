title: The dictionary of a running program
tab: Dictionary words
chapter: 3.21
place: 3
need: Required with shared bodies. Without them there is no such dictionary.
search: The layout of the dictionary that a Gloss program passes to a generic function that is compiled for a shape. An array of words with methods, dictionaries of other instances, type descriptors and interface tables, in this order, how it is written, how circles between dictionaries are cut, and how a body reads a word.

A shared body has questions that only its caller can answer. The answers are addresses: of a function, of another dictionary, of a descriptor, of the table of an interface. All of them are known when the program is linked. So a dictionary is an array of words in read-only memory, one for each instance, which nobody ever changes.

## The layout

Five groups follow each other without a gap. They have a word for each item of the four lists of [the compiler's dictionary](names.md#the-dictionary-of-the-compiler), in their order, and the first list has two groups.

| Group | The word for an item |
| --- | --- |
| `methodExprs` | the address of the code of the method, compiled for a receiver of the type `T` itself |
| `methodExprs` again | the address of the descriptor of `E`, if `T` is the pointer `*E` and the method takes an `E`; else 0. [The next page](calls.md#a-receiver-that-is-loaded-now) needs it |
| `subdicts` | the address of the dictionary of that instance |
| `rtypes` | the address of the descriptor |
| `itabs` | the address of the [table of the interface](../ref/descriptors.md) for the type, or 0 |

These are the dictionaries of [the program of this chapter](sharing.md):

{{table shapes-words-of}}

There is no length in it and no mark between the groups. The body knows the counts, since it was compiled from the same element. So the caller and the body must have been compiled from one version of the generic function. `gloss build` sees to that, as it does for everything that is inlined: when a package has changed, it compiles the packages that import it again.

```pseudo | Where the groups begin, in words. k counts from 0 in its group.
receiverAt(d, k):
    return count(d.methodExprs) + k

subdictionaryAt(d, k):
    return receiverAt(d,
        count(d.methodExprs)) + k

descriptorAt(d):
    return subdictionaryAt(d,
        count(d.subdicts))

tableAt(d, k):
    return descriptorAt(d) +
        count(d.rtypes) + k

wordsOf(d):
    return tableAt(d, count(d.itabs))
```

## Writing one

```pseudo | The symbol of the dictionary d, which is written at its first mention.
dictionaryName(d):
    must(not d.shaped)
    s <- symbolIn(d.sym.pkg,
        ".dict." + d.sym.name)
    if s.def /= none:
        return s.def
    n <- NAME(pos: now.noFile, sym: s,
        typ: Array(len: wordsOf(d),
        elem: basic("uintptr")),
        class: PEXTERN, tc: 1)
    s.def <- n
    words <- []
    for m in d.methodExprs:
        append linkName(methodSymbol(
            d.targs[m.parameter],
            m.method)) to words
    for m in d.methodExprs:
        t <- d.targs[m.parameter]
        if takesElem(t, m.method) and
                not outside(t.elem):
            append "type:" +
                linkText(t.elem) to words
        else:
            append none to words
    for i in d.subdicts:
        o <- dictionaryOf(d.unit, i.index,
            typesAt(d.unit, i.args, d))
        append linkName(o.sym) to words
    for t in d.rtypes:
        append "type:" + linkText(typeOf(
            d.unit, t, d)) to words
    for p in d.itabs:
        append tableName(typeOf(d.unit,
            p.typ, d), typeOf(d.unit,
            p.iface, d)) to words
    append Table(sym: s, words: words)
        to now.tables
    return n

takesElem(t, m):
    if t is not Pointer:
        return false
    f <- methodExpr(now.noFile, t, m)
    return f.selection.typ.recv.typ
        is not Pointer

dictionaryOf(u, index, explicit):
    s, kind <- nameOf(u, index)
    if kind = "ObjStub":
        return dictionaryOf(s.reader.unit,
            s.reader.index, explicit)
    d <- dictionary(u, index, [],
        explicit, false)
    d.sym <- mangled(s, d)
    return dictionaryName(d)

tableName(t, iface):
    if t is Interface or
            iface is not Interface or
            iface is EmptyInterface:
        return none
    return "go:itab." + linkText(t) +
        "," + linkText(iface)
```

1. The symbol is that of the instance with `.dict.` in front, in the same package: `main..dict.both[main.Point]`. If it has a node, the dictionary is written, or is just being written.
2. **The node is declared before the words are made.** Two functions that call each other have dictionaries that point at each other. The inner call of `dictionaryName` finds the node, takes its address, and goes no further.
3. A word is a reference in the object file, of 8 bytes with the type [`R_ADDR`](../ref/relocations.md), at 8 times its number. The word `none` has no reference, and stays 0.
4. A table for an interface has no meaning if the type is an interface too, or if the interface is empty. So does a pair whose second type is no interface at all: a loop over a `Map<K, V>` has the pairs of `K` with `K` and of `V` with `V`. The front end writes a pair wherever a value may become an interface, whatever the types are later. The place is kept: another instance needs it.

The symbol is read-only, may be there more than once ([`DUPOK`](../ref/symbol-kinds.md)), and has the size of its words. A dictionary without words has the size 0, and is still passed.

Beside the addresses each descriptor and each type of a pair has a mark without a size, `R_USEIFACE`, at the start of the symbol. It tells the linker that a value of this type may become an interface here, so that [[its methods are kept => 6.5]]. Without the marks a program that finds a method by reflection would find it gone.

```graph right | The dictionaries of the call `both(p)`. An arrow is an address in a word.
both.2 -> boxed
both.3 -> list
both.4 -> type
boxed.2 -> type
list.2 -> ltype
both : .dict.both[Point] / boxed for T / boxed for List of T / descriptor of T
boxed : .dict.boxed[Point] / descriptor of T / 0
list : .dict.boxed[[]Point] / descriptor of its T / 0
type : type:main.Point
ltype : type:[]main.Point
```

`both` passes the first word on to `boxed` when it calls it for `x`, and the second when it calls it for the list. It builds nothing. All dictionaries that a program can need are there before it starts, and that is why [endless instances](sharing.md#what-it-costs) have to be refused: their dictionaries would have no end.

## Reading a word

```pseudo | The dictionary in a body, and its words. findDictionary is called when the variables of the function are there.
findDictionary(r):
    f <- r.func
    if r.dict = none or
            not r.dict.shaped:
        return none
    if f.oClosure /= none:
        r.dictParam <- last(f.closureVars)
    else:
        r.dictParam <- first(v
            for v in f.dcl
            if v.sym.name = ".dict")

wordAt(r, pos, k):
    must(r.dictParam /= none)
    return value(INDEX(pos: pos,
        x: r.dictParam,
        index: whole(pos, k)))

dictionaryWord(r, pos, k):
    return value(CONVNOP(pos: pos,
        typ: Pointer(
        elem: basic("uint8")),
        x: wordAt(r, pos, k)))

derivedDescriptor(r, pos, k):
    t <- typeOf(r.unit, r.dict.rtypes[k],
        r.dict)
    if r.dict.mono:
        return t, typeWord(pos, t)
    return t, dictionaryWord(r, pos,
        descriptorAt(r.dict) + k)

wordOfType(r, k):
    if r.dict.mono:
        return none
    return 1 + descriptorAt(r.dict) + k
```

The type of `.dict` is a pointer to an array of as many words as there are, `*[3]uintptr` for `both`. So `INDEX` with a constant below that number needs no test, and is a single load. The value is a plain number to the compiler, and a conversion makes it what it is: a pointer to a descriptor, a function, or an array of words again.

A closure in a shared body needs the dictionary as well. The reader of [a function literal](../reading/expressions.md#closures) captures `.dict` behind all the variables that the program captures, and `findDictionary` takes the last.

`wordOfType` serves variables. A variable of a type with a shape [keeps the number of the word](../nodes/names.md) that has its descriptor, counted from 1 so that 0 means "none". When the variable is [[moved to the heap => 3.31]], the runtime is told the real type and not the shape.

**What goes wrong otherwise.** If a body takes the address of `type:go.shape.float64` in place of the word, all works until somebody asks what is in the `any`. A type switch then falls through, and `fmt.println` prints a name that no program has. If the counts of the groups are added up wrongly, a descriptor is called as a function. A test with one item in each group finds this; one with descriptors alone does not.
