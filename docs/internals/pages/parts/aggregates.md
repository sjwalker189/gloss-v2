title: Values that are one word
tab: Aggregates taken apart
chapter: 4.13
place: 1
need: Required.
search: What happens to values of several words in the Gloss compiler, step by step, with the algorithm, a worked example, its cost and its test, for those who write their own compiler and need every detail of it.

{{check parts-pieces}}
| Kind | Made by | Its pieces |
| --- | --- | --- |
| `STRUCT` | `StructMake` | `StructSelect` |
| `ARRAY` | `ArrayMake1` | `ArraySelect` |
| `STRING` | `StringMake` | `StringPtr` `StringLen` |
| `SLICE` | `SliceMake` | `SlicePtr` `SliceLen` `SliceCap` |
| `INTER` | `IMake` | `ITab` `IData` |

```pseudo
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

```pseudo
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

```pseudo
splitNames(kinds):
    old <- names
    names <- []
    for s in old:
        if s.typ.kind in kinds:
            splitName(s, kinds)
        else if values[s]
                and not s in names:
            append s to names

splitName(s, kinds):
    q <- pieces(s.typ)
    left <- []
    parts <- [partOfName(s, i)
        for i in upto(0,
            len(q.list) - 1)]
    for p in parts:
        if not p in values:
            values[p] <- []
    for v in values[s]:
        if v.op = q.make:
            for i in upto(0,
                    len(parts) - 1):
                append v.args[i]
                    to values[parts[i]]
        else: append v to left
    values[s] <- left
    if left and s.typ.kind in
            [STRING, SLICE, INTER]
            and not s in names:
        append s to names
    for p in parts:
        if p.typ.kind in kinds:
            splitName(p, kinds)
        else if not p in names:
            append p to names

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
    if not s.split: s.split <- empty()
    if not i in s.split:
        s.split[i] <- newLocal(
            n.link + suffix, x.typ)
    return slot(s.split[i], 0, x.typ,
        s, at)

SUFFIXES <- {StringPtr: ".ptr",
    StringLen: ".len", SlicePtr: ".ptr",
    SliceLen: ".len", SliceCap: ".cap",
    ITab: ".itab", IData: ".data"}
```
