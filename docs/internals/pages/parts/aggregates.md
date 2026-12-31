title: Taking aggregates apart
tab: Aggregates taken apart
chapter: 4.13
place: 1
need: Required. A register holds one word, so no value of several words may reach the registers.
search: How the Gloss compiler takes structs, arrays of one, strings, lists and interfaces apart into single words in SSA form. The pieces of each type, a phi that becomes several, what the rewrite rules do with loads, stores and selections, the names that a debugger sees, and why it is done in two passes.

{{dump ssa chooseText decompose builtin in running/partsmade.gl :: b2: <- :: Ret | v18 = Phi, v19 = Phi, v13 = StringMake, DEAD | `fn chooseText(b: bool, s: string, t: string) string`, which gives `s` or `t`. Before, `v13` was a phi of two strings. Now there is a phi for the address and one for the length, and nothing needs the string itself.}}

The [builder](../build/state.md) makes one value of a string, of a list, of a small struct. That is right for most passes: `len(s)` of a string that is the same everywhere is found by looking at one value. But a register holds one word. Before the machine's instructions are chosen, every such [[aggregate]] has to be gone.

There is one idea in all of it. An aggregate has an operation that **makes** it from its pieces, and one for each piece that **selects** it. If every aggregate in the function comes from a make operation, then each selection finds its piece as an argument there, and the make operation is dead. So the work is to bring a make operation to every place where an aggregate begins:

| An aggregate begins | What is done | By |
| --- | --- | --- |
| as a phi | a phi for each piece, and a make operation of them | this page |
| as a constant or a load | a constant or a load of each piece | [the rules](#what-the-rules-do) |
| as a parameter, or as the result of a call | the registers or the places of the pieces | [the next page](calls.md) |

It ends, too: as an operand of a store, which becomes a store for each piece, and as an argument of a call or a result of the function, where the pieces go into registers.

## What these pages borrow

The three pages of this chapter and [write barriers](barriers.md) have complete pseudocode, in the notation of [the builder](../build/state.md#the-steps-are-a-program). A `for` walks a list as it was when the loop began: what is added meanwhile is not visited. `first(x for ... if ...)` is the first of them or `none`; `sum`, `any` and `all` are used in the same way. In a pattern such as `op in [Load, Store]` the list has operations. A name of a function in capitals is a table.

These things come from other chapters:

| Word | What you need to know of it | Chapter |
| --- | --- | --- |
| `newValue(b, pos, op, typ, args, num, sym)` | a new value at the end of block b. Its number is the one that was given back last, or else the next new one. `num` is what the dump has in `[ ]`, 0 if it is not given; `sym` is what it has in `{ }`. The [silent operations](../build/state.md) get the mark `-` in their position | 4.2 |
| `become(v, op, args, num, sym)` | v keeps its number, type, block and position, and is this operation from now on. A constant leaves the table of constants | 4.2 |
| `copyOf(v, w)` | v becomes a `Copy` of w and gets its type; nothing happens if they are the same | 4.2 |
| `constant(op, typ, num)` | the one constant of this kind in the entry, made if it is missing, without a position | 4.2 |
| `release(v)` | v is in no block any more, and [its number is given back](../ssa/values.md#numbers-and-constants) | 4.2 |
| `v.uses` | how many arguments and controls v is. A name is no use | 4.2 |
| `entry`, `blocks`, `start`, `sp`, `sb`, `nowhere` | the first block, all blocks, the values `InitMem`, `SP` and `SB`, and the unknown position | 4.8 |
| `marked(p, m)` | the position p with the mark m. An unknown one stays as it is | 4.6 |
| `names`, `values` | the variables that a debugger can ask for, and the values that each one was | 4.2 |
| `canBe(t)` | whether a variable of this type is a value at all: size 0; or at most 32 bytes, 64 for an enum or a tuple, with at most 4 fields and no array of two or more. A struct that is one pointer may have more fields, of no size | [4.8](../build/state.md#which-variables-are-values) |
| the places of arguments and results | for each one the registers of its words, or its offset on the stack | [4.1](../ssa/convention.md) |
| `applyRules(file, keep)` | the [rounds of the rules](../rulesch/driver.md#the-rounds), until nothing changes. With `keep`, a value without a use is passed over and stays, instead of becoming `Invalid` | 4.6 |

A type has a `kind`, a `size` and an `align`. A list, an array and a pointer have an `elem`, an array a `len`, a struct its `fields`, each with `typ`, `offset` and `name`. By now an enum, a tuple and an `Option` that is not a plain pointer are structs.

## The pieces of a type

{{check parts-pieces}}
| Kind | Made by | Its pieces |
| --- | --- | --- |
| `STRUCT` | `StructMake` | `StructSelect` |
| `ARRAY` | `ArrayMake1` | `ArraySelect` |
| `STRING` | `StringMake` | `StringPtr` `StringLen` |
| `SLICE` | `SliceMake` | `SlicePtr` `SliceLen` `SliceCap` |
| `INTER` | `IMake` | `ITab` `IData` |

A struct has a `StructSelect` for each field, whose `num` is the number of the field. All other kinds are one word, which has no pieces.

```pseudo | `pieces` gives `none` for what is one word.
pieces(t):
    if t.size = 0:
        return Pieces(make: Empty,
            list: [])
    if t.kind = STRUCT:
        return Pieces(make: StructMake,
            list: [piece(StructSelect,
                    t.fields[i].typ, i)
                for i in upto(0,
                    len(t.fields) - 1)])
    if t.kind = ARRAY:
        return Pieces(make: ArrayMake1,
            list: [piece(ArraySelect,
                t.elem)])
    if t.kind = STRING:
        return Pieces(make: StringMake,
            list: [
                piece(StringPtr, bytePtr),
                piece(StringLen, int)])
    if t.kind = SLICE:
        return Pieces(make: SliceMake,
            list: [piece(SlicePtr,
                    ptr(t.elem)),
                piece(SliceLen, int),
                piece(SliceCap, int)])
    if t.kind = INTER:
        return Pieces(make: IMake,
            list: [piece(ITab, uintptr),
                piece(IData, bytePtr)])
    return none

piece(op, t, num):
    return Piece(op: op, typ: t,
        num: num ?? 0)
```

- **A type of size 0** has no pieces and is made by `Empty`, whatever its kind is: an empty struct, a struct of empty structs, an array of nothing. No instruction ever stands for it. It is asked first, so an empty array never comes to `ArrayMake1`.
- **An array** is only ever asked for with one element, for a longer one is no value.
- The first word of an interface is a plain number, `uintptr`. It points to a type or a table of methods, and neither lies in the heap, so the collector need not follow it. The second is a pointer, though the interface may hold an `int`, for that [[lies in a box => 3.35]].

## A phi of an aggregate

```pseudo | The two passes. The rules of `dec` stand between the phis and the names.
decomposeUser():
    splitPhis([STRUCT, ARRAY])
    splitNames([STRUCT, ARRAY])

decomposeBuiltin():
    decomposeUser()
    splitPhis([STRING, SLICE, INTER])
    applyRules("dec", true)
    splitNames([STRING, SLICE, INTER])

splitPhis(kinds):
    for b in blocks:
        for v in b.values:
            if v.op = Phi:
                splitPhi(v, kinds)

splitPhi(v, kinds):
    if not v.typ.kind in kinds: return
    q <- pieces(v.typ)
    phis <- [newValue(v.block, v.pos,
            Phi, x.typ)
        for x in q.list]
    for a in v.args:
        for i in upto(0, len(phis) - 1):
            x <- q.list[i]
            addArg(phis[i],
                newValue(a.block, v.pos,
                    x.op, x.typ, [a],
                    x.num))
    become(v, q.make, phis)
    for x in phis: splitPhi(x, kinds)
```

`splitPhi` turns one phi around:

1. Make a phi for each piece, without arguments yet. They stand in the block of the old one, with its position.
2. For each argument of the old phi, in order, and for each piece, make the selection. It stands **in the block of the argument** and not in the block of the phi: an argument of a phi is used on the way there, and a selection in the phi's block would come too late.
3. The old phi becomes the make operation of the new ones. It keeps its number, so nobody who uses it has to be told.
4. If a piece is an aggregate of the same sort, do the same with its phi.

Two passes do this, for a reason. **Structs and arrays** go first, before any optimization, in [[passes:decompose user]]. Each field is then a value like any other, and all later passes see through the struct. **Strings, lists and interfaces** stay whole until [[passes:decompose builtin]], after calls have their registers. The passes between know that a string has a length that is not negative, or that two strings are one value, and can say so of one value more easily than of two.

The second pass begins with the first one's work again, to clean up after the calls: a parameter that was one `Arg` is a make operation by now. It costs a look at each value.

## What the rules do

What is not a phi is the work of [rewrite rules](../rulesch/language.md). [[passes:opt]] has those for structs and arrays among the general ones, and `decompose builtin` applies [those for the other three kinds](../ref/rules-parts.md), the file `dec`. They come in four sorts:

1. **A selection of a make operation is the argument.** `(StringLen (StringMake _ len)) => len`.
2. **A load is taken apart.** `(Load <t> ptr mem)` of a string is `(StringMake (Load ptr mem) (Load (OffPtr [8] ptr) mem))`. Both loads take the same memory. So nothing can come between them, although they are two instructions now.
3. **A store is taken apart**, into a chain of stores: `(Store dst (StringMake ptr len) mem)` stores the pointer to the memory that was there, and the length after it. All of them stand in the block of the old one.
4. **A selection of a load** is a load of that piece only, `(StringLen x:(Load <t> ptr mem)) => @x.block (Load (OffPtr [8] ptr) mem)`. It must stand in the block of the old load: the address and the memory are known there, and a block later the memory may be another.

The order in which stores are chained is not a matter of taste. The compiler has the pointer of a string first in memory order, then the length, and [write barriers](barriers.md) and [[the pass that joins stores => 4.27]] look at stores that follow each other.

An interface needs care where a struct meets it. A struct of one pointer is held in the second word itself, without a box. So `(IMake typ (StructMake p))` is `(IMake typ p)`, and `(IData x)` can have the type of a struct. While the argument is still a make operation, the rule for `IData` waits: the pointer inside is wanted, and a general rule brings it.

The make operations that nothing uses any more are kept during these rounds, for the next step reads from them which piece was which. A `Copy` is not kept. As soon as everybody who used it uses its argument, it is `Invalid`, and after the last round every `Invalid` value goes, block by block, and gives its number back.

## Names

A debugger asks for `x`, a string, and there is no value any more that is `x`. So the names are taken apart as well. `x` becomes `x.ptr` and `x.len`, and each gets the arguments of the make operations that `x` was.

```pseudo | `parts` collects the new names, and they go behind the old ones. `partOfName` finds the name of a piece, and `slot` gives the one record for a variable, an offset and a type.
splitNames(kinds):
    parts <- []
    for s in names:
        if s.typ.kind in kinds:
            splitName(s, kinds, parts)
    if STRUCT in kinds:
        names <- [s for s in names
            if not s.typ.kind in kinds]
    else: tidyNames()
    names <- names + parts

splitName(s, kinds, parts):
    q <- pieces(s.typ)
    mine <- [partOfName(s, i)
        for i in upto(0,
            len(q.list) - 1)]
    for p in mine:
        if not p in values:
            values[p] <- []
            if not p.typ.kind in kinds:
                append p to parts
    for v in values[s]:
        if v.op = q.make:
            for i in upto(0,
                    len(mine) - 1):
                append v.args[i]
                    to values[mine[i]]
    for p in mine:
        if p.typ.kind in kinds:
            splitName(p, kinds, parts)

partOfName(s, i):
    t <- s.typ
    x <- pieces(t).list[i]
    at <- 8 * i
    suffix <- "[0]"
    if t.kind = STRUCT:
        at <- t.fields[i].offset
        suffix <- t.fields[i].name
    if x.op in SUFFIXES:
        suffix <- SUFFIXES[x.op]
    if x.op = ITab and t.empty:
        suffix <- ".type"
    n <- s.sym
    if n.class /= auto or n.addrtaken:
        return slot(n, s.offset + at,
            x.typ)
    n <- newLocal(n.link + suffix,
        x.typ)
    return slot(n, 0, x.typ, s, at)

SUFFIXES <- {StringPtr: ".ptr",
    StringLen: ".len", SlicePtr: ".ptr",
    SliceLen: ".len", SliceCap: ".cap",
    ITab: ".itab", IData: ".data"}
```

```pseudo | What the second pass does with the old names, from the last to the first.
tidyNames():
    for i in downto(len(names) - 1, 0):
        s <- names[i]
        l <- values[s]
        q <- pieces(s.typ)
        if q: l <- without(l, q.make)
        values[s] <- without(l, Invalid)
        if not l:
            names <- takeOut(names, i)

without(l, op):
    for i in downto(len(l) - 1, 0):
        if l[i].op = op:
            l <- takeOut(l, i)
    return l

takeOut(l, i):
    n <- len(l) - 1
    l[i] <- l[n]
    return l[:n]
```

- **A parameter or a result**, and any variable whose address is taken, has a place that others know. Its pieces are offsets in that place: `s+8`.
- **A local variable** has no place yet. Each piece becomes a variable of its own, so that the [[frame => 4.21]] need not keep room for all of it if only one piece has to be saved. The name of a field is put behind that of the variable without a dot, `xn` for `x.n`, and nobody but a dump shows it.
- A value that is no make operation cannot be taken apart, for example a `Load` that was too large. For strings, lists and interfaces it stays with the old name. For structs and arrays the name goes, so nothing says any more which registers are such a parameter.

- **The order** of the names is that of the registers that a dump and a debugger list, so it is a part of the result. Old names stay in front, and new ones come behind them in the order in which they were first met. A name that goes is replaced by the last one in the list, and so is a value that goes. That is why `tidyNames` walks from the end.
- A name goes if it has no values, or only make operations. One whose values had all become `Invalid` stays, without any. This is an accident of the compiler, and it harms nobody.

Nothing in the program depends on the names. If your compiler writes nothing for debuggers, leave them out.

## An example

`chooseText` before the second pass had three strings, `v9` and `v10` from the parameters and the phi `v13`. This is its entry afterwards:

{{dump ssa chooseText decompose builtin in running/partsmade.gl :: v6 = ArgIntReg :: If v8 | v6 = ArgIntReg, v5 = ArgIntReg, v4 = ArgIntReg, v3 = ArgIntReg | The registers of the two strings. `v9` and `v10` are the make operations that `expand calls` has left.}}

1. `splitPhis` finds `v13` and makes `v18` and `v19`, one of the type `*uint8` and one of the type `int`.
2. For `v9` it makes a `StringPtr` and a `StringLen` in `b1`, and for `v10` too. `v13` becomes `StringMake v18 v19`.
3. The rules see `StringPtr v9`, and `v9` is `StringMake v6 v5`. So it is a copy of `v6`, and the phi `v18` gets `v6` itself. After the same for the others the phis are `Phi v6 v4` and `Phi v5 v3`. The four selections are copies that nothing uses now, and are taken out.
4. `MakeResult` had two selections of `v13` since the pass before, and now takes `v18` and `v19`.
5. The variable `x`, which was `v9`, `v10` and `v13`, becomes `x.ptr` with `v6`, `v4` and `v18`, and `x.len` with `v5`, `v3` and `v19`.

## What goes wrong otherwise

- **Selections in the block of the phi.** The value depends on an argument that need not have been computed on the way that was taken. The [checker](../ssa/checker.md) says that an argument does not dominate its use.
- **A piece forgotten in a load.** `len` gets the bytes of the pointer. The program runs until the first index.
- **An aggregate that is left.** [[Lowering => 4.16]] has no rule for `StringMake`, and the compiler stops with `not lowered: v13, StringMake`. Look at who uses the value: that operation is the one without a rule.

## Cost, and what to leave out

Both passes look at each value once, and the time goes to the rounds of `dec`. In `std.http`, `decompose builtin` takes 2.0% of the time that all passes take, less than a tenth of the registers' part.

A first version can do all of it in one pass before `opt`, and lose the rules that know strings and lists as a whole. The compiler's own order needs both. Leave out the names, and leave out arrays of one, if you say in `canBe` that an array is no value.

## Testing your own

[The text form](form.md) of a function has everything that these steps ask for, and says how two functions are compared. The check of this site takes the steps of this page from it, runs them on more than 1,000 functions as they were before each pass, counted over both machines, and compares every line with what the compiler made: the values in their order, their numbers and positions, the names and the free numbers. It also puts some fifty mistakes into the steps of these pages, one at a time, and a function that was made for the purpose has to show each.

Functions with one aggregate each find most mistakes: a string, a list, an interface, a struct with a string in it, a struct of nothing, and a struct in an interface, each chosen by an `if`, and each carried round a loop. For the names take two variables that are aggregates and one that is not, for only then the order shows. Then ask your own program after `decompose builtin` for any value whose type has `pieces` and that something needs. There must be none.
