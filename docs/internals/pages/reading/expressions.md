title: Reading bodies: expressions
tab: Bodies: expressions
chapter: 3.20
place: 2
need: Required.
search: How the Gloss back end reads an expression from the unit and makes its nodes. Locals and constants, operators, selectors, the tag of an enum that is a pointer, calls, methods, several results, conversions with the descriptors and tables they need, type tests, literals, spread, new and closures, with pseudocode that is run and compared with the compiler.

{{dump ir area before devirtualize-and-inline :: LITERAL-3.14 :: # | LITERAL-3.14 | One leaf of the tree of `area`: a constant with its type and its place.}}

A statement says what to do, and there is little to decide. An expression has a value that has to be made: by a conversion that needs a descriptor, through an address that needs a variable, by a function that has to be compiled first. All of that is written in the unit, and reading is putting it into nodes. The words that the pseudocode takes from elsewhere, beside those of the pages before:

{{check reading-words}}
| Word | What it gives |
| --- | --- |
| `operationNumber(n)` | [an operation](../ref/tree-operations.md) by its number |
| `size(n)` | a number without its sign |
| `last(l)` | the last item of a list |
| `zeroOf(t)` | `false`, `""` or 0 |
| `canHold(t, v)` | whether the constant is of the kind of `t`: a number, a text or a bool |
| `sizeOf(t)`, `alignOf(t)`, `offsetOf(t, k)` | [the layout](../backtypes/sizes.md) of a type, and the place of its field `k` |
| `linkText(t)` | [the type as the symbols have it](../backtypes/types.md) |
| `identicalStrict(a, b)` | `identical`, but a type and the shape that stands for it are two |
| `isAddressable(n)` | whether `&n` is possible: a variable, what a pointer leads to, a field or an element of one of these, an element of a list |
| `outerValue(n)` | the variable in `v.f[2].g`, going through structs, arrays and `CONVNOP`, but not through pointers |
| `isOnePointer(t)` | whether `t` is [an enum without a tag](../backtypes/pointers.md#an-enum-that-is-one-pointer) |
| `hasShape(t)` | whether `t` is [a shape](../backtypes/types.md#shapes) or made of one |
| `curried`, `wrapped`, `itsReceiver`, `ownReceiver`, `mayWrite`, `instanceRef`, `instanceMethod`, `parameterMethod`, `derivedDescriptor`, `dictionaryWord`, `tableAt` | the work on generic functions, [[in 3.21 => 3.21]] |
| `noteMethodValue` | remembers a method that is used as a value, for [the function that it needs](../wrappers/methods.md#a-method-as-a-value) |

```pseudo | The door, and the leaves.
expression(r):
    n <- run(code(r, Expressions), r)
    must(n = none or n.tc = 1)
    return n

optional(r):
    if bool(r):
        return expression(r)
    return none

expressions(r):
    return [expression(r)
        for i in upTo(uint(r))]

operation(r):
    return operationNumber(uint(r))

exprLocal(r):
    return value(useLocal(r))

useLocal(r):
    if bool(r):
        return r.locals[uint(r)]
    return r.captured[uint(r)]

exprGlobal(r):
    return typeNode(object(r),
        [Value, Callee])

exprConst(r):
    pos <- position(r)
    t <- type(r)
    return LITERAL(pos: pos, typ: t,
        val: constant(r, t), tc: 1)

exprZero(r):
    pos <- position(r)
    t <- type(r)
    if hasNil(t):
        return NIL(pos: pos, typ: t,
            tc: 1)
    return LITERAL(pos: pos, typ: t,
        tc: 1, val: zeroOf(t))

exprSizeof(r):
    pos <- position(r)
    return wordOf(pos, sizeOf(type(r)))

exprAlignof(r):
    pos <- position(r)
    return wordOf(pos, alignOf(type(r)))

exprOffsetof(r):
    pos <- position(r)
    t <- type(r)
    offset <- 0
    for i from 0 to uint(r):
        k <- uint(r)
        offset <- offset + offsetOf(t, k)
        t <- t.fields[k].typ
    return wordOf(pos, offset)

wordOf(pos, n):
    return LITERAL(pos: pos, val: n,
        tc: 1, typ: basic("uintptr"))
```

`exprLocal` gives the variable's own node, not a copy. `exprZero` is the value that a type begins with, if it is a number, a text or something that can be nil. `exprOffsetof` has a path of at least one field, so the number in the unit is one less than there are fields, and the loop runs once more than it says.

{{table reading-expressions}}

The bytes of each code are in [the reference page](../ref/unit-codes.md).

## Operators and parts

```pseudo | Operators, indexes, slices, and x.f.
exprUnaryOp(r):
    op <- operation(r)
    pos <- position(r)
    x <- expression(r)
    if op = ADDR:
        return addressOf(pos, x)
    n <- NEG(pos: pos, x: x)
    n.op <- op
    return value(n)

exprBinaryOp(r):
    op <- operation(r)
    x <- expression(r)
    pos <- position(r)
    n <- ADD(pos: pos, x: x,
        y: expression(r))
    n.op <- op
    return value(n)

exprIndex(r):
    x <- expression(r)
    pos <- position(r)
    n <- value(INDEX(pos: pos, x: x,
        index: expression(r)))
    if n is INDEXMAP:
        n.rType <- descriptor(r, pos)
    return n

exprSlice(r):
    return readSlice(r, none)

exprGlossSliceInLen(r):
    return readSlice(r, true)

readSlice(r, inLen):
    x <- expression(r)
    pos <- position(r)
    n <- SLICE(pos: pos, x: x,
        low: optional(r),
        high: optional(r),
        max: optional(r), inLen: inLen)
    if n.max /= none:
        n.op <- SLICE3
    return value(n)

exprFieldVal(r):
    x <- expression(r)
    pos <- position(r)
    s <- selector(r)
    t <- x.typ
    if t is Pointer:
        t <- t.elem
    if isOnePointer(t):
        if s = t.fields[2].sym:
            return variantOf(pos, x, t)
    return value(XDOT(pos: pos, x: x,
        sel: s))

variantOf(pos, x, t):
    slot <- value(XDOT(pos: pos, x: x,
        sel: t.fields[1].sym))
    empty <- NIL(pos: now.place, tc: 1,
        typ: basic("untyped nil"))
    full <- fit(value(NE(pos: pos,
        x: slot, y: empty)),
        basic("bool"))
    return CONV(pos: pos, x: full, tc: 1,
        typ: basic("uint8"))
```

In an index the map's descriptor comes behind it, for the runtime asks for it. The position of an operation is read between its operands, or after them, and always before the operation is made.

**The tag of an enum that is a pointer.** For [`?*T` and its like](../backtypes/pointers.md#an-enum-that-is-one-pointer) no byte is spent on the tag. The front end does not know that, and writes "the field `_tag`". So the reader makes the tag from the pointer: 1 if it is not nil, and 0 if it is. In a literal of such an enum the tag is [left out](#literals).

## Calls

```pseudo | Calls, the forms of a method, and several values from one.
exprCall(r):
    later <- r.later
    r.later <- false
    first <- []
    word <- none
    if bool(r):
        recv <- expression(r)
        m, f, dict <- methodRef(r)
        word <- r.receiver
        if f is METHEXPR:
            recv, f <- loaded(recv, f)
        if recv.typ is Interface and
                f is METHEXPR:
            f <- typeNode(XDOT(pos: f.pos,
                x: recv, sel: f.sel),
                [Value, Callee])
        else:
            first <- [recv]
        if dict /= none:
            append dict to first
    else if bool(r):
        fpos <- position(r)
        w, f, dict <- instanceRef(r, fpos)
        if dict /= none:
            first <- [dict]
    else:
        f <- expression(r)
    pos <- position(r)
    args <- several(r)
    if word /= none and (later or
            any(mayWrite(a)
            for a in args)):
        first[0] <- ownReceiver(r, pos,
            first[0], word)
    n <- typeNode(CALL(pos: pos, fun: f,
        args: first + args,
        isDDD: bool(r)),
        [Statement, Value])
    if n is APPEND, COPY, DELETE,
            UNSAFESLICE:
        n.rType <- descriptor(r, pos)
    return n

loaded(x, m):
    if x.typ is not Pointer or
            m.selection.typ.recv.typ
            is Pointer:
        return x, m
    v <- DEREF(pos: m.pos, x: x, tc: 1,
        typ: x.typ.elem, implicit: true)
    return v, methodExpr(m.pos, v.typ,
        m.sel)

several(r):
    if not bool(r):
        return expressions(r)
    pos <- position(r)
    call <- expression(r)
    a <- AS2(pos: pos, lhs: [],
        rhs: [call], def: true)
    out <- []
    for i from 1 to uint(r):
        t <- temporary(pos, type(r))
        t.defn <- a
        append DCL(pos: pos, x: t)
            to a.init
        append t to a.lhs
        append converted2(r, pos, t)
            to out
    out[0] <- after([statement(a)],
        out[0])
    return out

converted2(r, pos, x):
    if not bool(r):
        return x
    n <- CONV(pos: pos, typ: type(r),
        x: x, implicit: true)
    w, s <- conversionWords(r, pos)
    n.typeWord <- w
    n.srcRType <- s
    return value(n)

methodRef(r):
    r.receiver <- none
    recv <- type(r)
    own <- bool(r)
    t <- none
    if not own:
        t <- type(r)
    pos <- position(r)
    s <- selector(r)
    if bool(r):
        return parameterMethod(r, pos,
            recv, s, t)
    whole <- recv
    if own:
        whole <- none
    if bool(r):
        return instanceMethod(r, pos,
            whole, s, uint(r))
    if bool(r):
        return instanceMethod(r, pos,
            whole, s, none)
    m <- methodExpr(pos, recv, s)
    return m, m, none

exprRecv(r):
    x <- expression(r)
    pos <- position(r)
    for i from 1 to uint(r):
        x <- fieldOf(pos, x, uint(r))
    if bool(r):
        return DEREF(pos: pos, x: x,
            tc: 1, typ: x.typ.elem,
            implicit: true)
    if not bool(r):
        return x
    init <- []
    if not isAddressable(x) and
            x is not COMPLIT, STRUCTLIT:
        x <- keptIn(pos, x, init)
    a <- addressOf(pos, x)
    a.implicit <- true
    return after(init, a)

fieldOf(pos, x, k):
    n <- DOT(pos: pos, x: x, tc: 1,
        implicit: true)
    t <- x.typ
    if t is Pointer:
        t <- t.elem
        n.op <- DOTPTR
    n.selection <- t.fields[k]
    n.sel <- t.fields[k].sym
    n.typ <- t.fields[k].typ
    return n

exprMethodVal(r):
    x <- expression(r)
    pos <- position(r)
    m, f, dict <- methodRef(r)
    if m is METHEXPR:
        x <- itsReceiver(pos, x, m)
        n <- value(XDOT(pos: pos, x: x,
            sel: m.sel))
        noteMethodValue(n)
        return n
    x <- ownReceiver(r, pos, x,
        r.receiver)
    return curried(r, pos, f, x, dict)

exprMethodExpr(r):
    recv <- type(r)
    path <- [uint(r)
        for i in upTo(uint(r))]
    deref <- bool(r)
    addr <- false
    if not deref:
        addr <- bool(r)
    pos <- position(r)
    m, f, dict <- methodRef(r)
    if m /= none and path = [] and
            not deref and not addr:
        return m
    if m /= none and not hasShape(recv):
        return methodExpr(pos, recv,
            m.sel)
    return wrapped(r, pos, recv, path,
        deref, addr, f, dict)
```

A call begins with two marks: whether it is a call of a method, and if not, whether it calls an instance of a generic function. `s.m(x)` comes as the receiver, then the method, then the arguments, and becomes `S.m(s, x)`. Only a method of an interface stays what it was. `exprRecv` brings the receiver into the form that the method wants, with an address or a value behind a pointer. If there is nothing to take the address of, the value is put into a temporary first.

With an `x` of a type parameter the front end cannot know whether `x.m` has to load a value. `loaded` does it where the type argument is known, and `ownReceiver` in a shared body, [[for calls that come later => 3.21]].

`several` reads the values of an assignment, a `return` or a call. If one call gives them all, its results go to temporaries, and each is converted by itself. The assignment hangs in front of the first value, so that it happens before any is used.

`x.m` without a call is a `METHVALUE`, and `T.m` a `METHEXPR`. If the method belongs to a generic type, a small closure is made that has the dictionary; `curried` and `wrapped` do it, [[in 3.21 => 3.21]].

## Conversions

```pseudo | T(x), x as an interface, and tests of a type.
exprConvert(r):
    implicit <- bool(r)
    t <- type(r)
    pos <- position(r)
    w, s <- conversionWords(r, pos)
    toParameter <- bool(r)
    same <- bool(r)
    x <- expression(r)
    if toParameter and x is LITERAL:
        if canHold(t, x.val):
            c <- LITERAL(pos: x.pos,
                typ: t,
                val: rounded(x.val, t),
                tc: 1)
            return CONVNOP(pos: pos,
                typ: t, x: c, tc: 1,
                implicit: true)
    n <- value(CONV(pos: pos, typ: t,
        x: fit(x, t), typeWord: w,
        srcRType: s, implicit: implicit))
    if not same and n is CONVNOP and
            n.typ is Interface:
        if n.typ is not EmptyInterface and
                (hasShape(n.typ) or
                hasShape(n.x.typ)):
            n.op <- CONVIFACE
    return n

conversionWords(r, pos):
    s, sword <- descriptorOf(r, pos)
    d, dword <- descriptorOf(r, pos)
    tab <- tableWord(r, pos, s, d)
    if d is not Interface:
        return none, none
    if s is Interface:
        if d is EmptyInterface:
            return none, none
        return dword, none
    if d is EmptyInterface:
        return sword, sword
    return tab, sword

tableWord(r, pos, s, d):
    index <- none
    if bool(r):
        index <- uint(r)
    if s is Interface or
            d is not Interface or
            d is EmptyInterface:
        return none
    if index /= none and not r.dict.mono:
        return dictionaryWord(r, pos,
            tableAt(r.dict, index))
    return linkAddress(pos, "go:itab." +
        linkText(s) + "," + linkText(d))

descriptor(r, pos):
    t, word <- descriptorOf(r, pos)
    return word

descriptorOf(r, pos):
    if bool(r):
        return derivedDescriptor(r, pos,
            uint(r))
    t <- type(r)
    return t, typeWord(pos, t)

typeWord(pos, t):
    return linkAddress(pos,
        "type:" + linkText(t))

linkAddress(pos, name):
    return addressOf(pos,
        LINKSYMOFFSET(typ: basic("uint8"),
        linksym: name, tc: 1))

typeExpression(r):
    pos <- position(r)
    if bool(r):
        t, word <- descriptorOf(r, pos)
        d, dword <- descriptorOf(r, pos)
        tab <- tableWord(r, pos, t, d)
        if t is not Interface:
            word <- none
    else:
        t, word <- descriptorOf(r, pos)
        tab <- none
        if not bool(r):
            return typeName(t)
    for w in [word, tab]:
        if w is ADDR:
            return typeName(t)
    return DYNAMICTYPE(pos: pos,
        rType: word, iTab: tab, typ: t,
        tc: 1)

exprAssert(r):
    x <- expression(r)
    pos <- position(r)
    t <- typeExpression(r)
    from <- descriptor(r, pos)
    if t is DYNAMICTYPE:
        return DYNAMICDOTTYPE(pos: pos,
            x: x, rType: t.rType,
            iTab: t.iTab, srcRType: from,
            typ: t.typ, tc: 1)
    return value(DOTTYPE(pos: pos, x: x,
        typ: t.typ))

exprReshape(r):
    t <- type(r)
    x <- expression(r)
    if identicalStrict(x.typ, t):
        return x
    if x.typ is Untyped and t is Bool:
        return x
    x.typ <- t
    if x is CALLFUNC, CALLINTER, APPEND:
        x.reshape <- true
    return x
```

A value in an interface has two words: what it is, and where it is. What the first is depends on the interface. For `any` it is the descriptor of the type, a symbol `type:T`. For an interface with methods it is a table for the pair, `go:itab.T,I`. A conversion between interfaces has to find the table at run time, and needs the descriptor of the interface it goes to. `conversionWords` gives the first word, and the descriptor of the source, which the allocator wants.

{{check reading-itabs}}
| From | To | First word | Of the source |
| --- | --- | --- | --- |
| a type | `any` | `type:T` | `type:T` |
| a type | with methods | `go:itab.T,I` | `type:T` |
| an interface | with methods | `type:I` | none |
| an interface | `any` | none | none |

The front end writes both types down even where it could have known the answer, since the names of the symbols are [the back end's business](../contract/names.md). In an instance the types may come from the dictionary, and then so do the words.

`exprReshape` is no operation at all. It says "this value has that type", where a shared instance has given a type that is made alike.

## Literals

```pseudo | Lists, maps, structs, and literals that take over fields.
exprCompLit(r):
    pos <- position(r)
    whole <- type(r)
    t <- whole
    if t is Pointer:
        t <- t.elem
    word <- none
    if t is Map:
        word <- descriptor(r, pos)
    n <- int(r)
    if t is Struct:
        list <- structParts(r, t, n)
    else:
        list <- listParts(r, t, n)
    n <- literal(pos, t, list, word)
    if whole is Pointer:
        n <- addressOf(pos, n)
        n.typ <- whole
    return n

literal(pos, t, list, word):
    n <- value(COMPLIT(pos: pos, typ: t,
        list: list))
    n.rType <- word
    return n

listParts(r, t, n):
    out <- []
    for i from 1 to size(n):
        keyed <- t is Map
        if n < 0 and t is not Map:
            keyed <- bool(r)
        if keyed:
            kpos <- position(r)
            key <- expression(r)
            append KEY(pos: kpos,
                key: key,
                value: expression(r))
                to out
        else:
            append expression(r) to out
    return out

structParts(r, t, n):
    out <- []
    for i from 0 to size(n) - 1:
        pos <- position(r)
        k <- i
        if n < 0:
            k <- int(r)
        f <- t.fields[k]
        x <- expression(r)
        if k /= 2 or not isOnePointer(t):
            append part(pos, f, x) to out
    return out

part(pos, f, x):
    return STRUCTKEY(pos: pos, field: f,
        value: x)

exprGlossSpreadLit(r):
    pos <- position(r)
    t <- type(r)
    init <- []
    temps <- []
    for i from 1 to uint(r):
        epos <- position(r)
        append keptIn(epos, expression(r),
            init) to temps
    list <- []
    for i from 1 to uint(r):
        f <- t.fields[uint(r)]
        x <- temps[uint(r)]
        if bool(r):
            x <- value(XDOT(pos: pos,
                x: x, sel: selector(r)))
            x <- converted2(r, pos, x)
        append part(pos, f, x) to list
    return after(init,
        literal(pos, t, list, none))

exprGlossPack(r):
    pos <- position(r)
    t <- type(r)
    a <- AS2(pos: pos, lhs: [], def: true,
        rhs: [expression(r)])
    list <- []
    for f in t.fields:
        v <- temporary(pos, f.typ)
        v.defn <- a
        append DCL(pos: pos, x: v)
            to a.init
        append v to a.lhs
        append part(pos, f, v) to list
    n <- value(COMPLIT(pos: pos, typ: t,
        list: list))
    return after([statement(a)], n)
```

The number in front is negative if the elements are not in their order. Then every element of a struct says its field, and every element of a list whether it has a key.

A **spread**, `S(...a, b: x)`, computes all its parts in the order of the source, each into a temporary, and then says for every field which temporary it comes from.

## The rest

```pseudo | make, new, and the forms that only Gloss has.
exprMake(r):
    pos <- position(r)
    t <- typeExpression(r)
    n <- value(MAKE(pos: pos,
        args: [t] + expressions(r)))
    n.rType <- descriptor(r, pos)
    return n

exprNew(r):
    pos <- position(r)
    if not bool(r):
        return value(NEW(pos: pos,
            x: typeExpression(r)))
    x <- fit(expression(r), none)
    if x is COMPLIT, STRUCTLIT, ARRAYLIT,
            SLICELIT, MAPLIT:
        return addressOf(pos, x)
    init <- []
    t <- keptIn(pos, x, init)
    a <- addressOf(pos, t)
    a.init <- init
    return a

exprGlossTemp(r):
    k <- uint(r)
    pos <- position(r)
    init <- []
    t <- keptIn(pos, expression(r), init)
    append Kept(number: k, temp: t)
        to r.temps
    return after(init, t)

exprGlossTempRef(r):
    k <- uint(r)
    return last([w.temp
        for w in r.temps if w.number = k])

exprGlossTransmute(r):
    pos <- position(r)
    t <- type(r)
    init <- []
    v <- keptIn(pos, expression(r), init)
    raw <- value(CONV(pos: pos,
        typ: basic("unsafe.Pointer"),
        x: addressOf(pos, v)))
    p <- value(CONV(pos: pos, x: raw,
        typ: Pointer(elem: t)))
    return after(init,
        value(DEREF(pos: pos, x: p)))

exprGlossStrData(r):
    pos <- position(r)
    x <- value(UNSAFESTRINGDATA(pos: pos,
        x: expression(r)))
    return convertTo(x,
        basic("unsafe.Pointer"))

exprGlossStrLen(r):
    pos <- position(r)
    n <- value(LEN(pos: pos,
        x: expression(r)))
    return convertTo(n, basic("uint64"))

exprGlossStrHeader(r):
    pos <- position(r)
    p <- convertTo(expression(r),
        basic("unsafe.Pointer"))
    return value(STRINGHEADER(pos: pos,
        ptr: p, len: expression(r),
        typ: basic("string")))

convertTo(x, t):
    if identicalStrict(x.typ, t):
        return x
    return value(CONV(pos: now.place,
        x: x, typ: t))

exprGlossConstParam(r):
    pos <- position(r)
    n <- type(r).len
    if bool(r):
        return known(pos, n /= 0)
    return fit(whole(pos, n),
        basic("int"))

exprGlossZeroless(r):
    pos <- position(r)
    return known(pos,
        isZeroless(type(r).elem))

known(pos, yes):
    return LITERAL(pos: pos, val: yes,
        tc: 1, typ: basic("bool"))

isZeroless(t):
    if t is Pointer, Chan:
        return true
    if t is Array:
        return t.len > 0 and
            isZeroless(t.elem)
    if t is not Struct or t.fields = []:
        return false
    f <- t.fields[0]
    if f.note = 'gloss:"variants"':
        list <- f.typ.elem.fields
        if list = []:
            return false
        if list[0].sym.name = "Ok" and
                f.sym.pkg.path =
                "internal/core":
            return true
        return isZeroless(list[0].typ)
    if f.note = 'gloss:"union"':
        return count(t.fields) < 2 or
            t.fields[1].sym.name /= "Nil"
    return any(isZeroless(f.typ)
        for f in t.fields)
```

`&T(...)` with a literal is the address of the literal. For another value a variable is made and set, and then its address is taken: [[escape analysis => 3.31]] decides later that it lives in the heap.

## Closures

```pseudo | A function inside a function, and what it captures. addressOf is at the end, because it must know closures too.
exprFuncLit(r):
    pos <- position(r)
    t <- signature(r, none)
    must(not bool(r))
    r.closures <- r.closures + 1
    f <- newClosure(pos, pos, CLOSURE, t,
        r.func, r.closures)
    for i from 1 to uint(r):
        vpos <- position(r)
        v <- captured(vpos, f,
            useLocal(r))
    if r.dictParam /= none:
        v <- captured(r.dictParam.pos, f,
            r.dictParam)
    f.reader <- At(unit: r.unit,
        dict: r.dict, index: ref(r, Body))
    readBody(f)
    return f.oClosure

newClosure(fpos, pos, why, t, outer,
        number):
    f <- newFunc(fpos, fpos,
        closureSymbol(outer, why, number),
        t)
    f.dupok <- outer.dupok
    c <- CLOSURE(pos: pos, Func: f,
        typ: t, tc: 1)
    f.oClosure <- c
    f.nname.defn <- f
    append f to now.funcs
    return f

closureSymbol(outer, why, number):
    p <- outer.nname.sym.pkg
    name <- outer.nname.sym.name
    if number = 0:
        outer.goDefers <-
            (outer.goDefers ?? 0) + 1
        number <- outer.goDefers
    middle <- "."
    if why = GO:
        middle <- ".gowrap"
    if why = DEFER:
        middle <- ".deferwrap"
    if why = CLOSURE and
            outer.oClosure = none:
        middle <- ".func"
    return symbolIn(p,
        name + middle + text(number))

captured(pos, f, v):
    must(v.class /= PEXTERN)
    c <- NAME(pos: pos, sym: v.sym,
        typ: v.typ, class: PAUTOHEAP,
        isClosureVar: true,
        defn: original(v), outer: v,
        func: f, tc: 1)
    append c to f.closureVars
    return c

original(v):
    if v.isClosureVar and v.defn /= none:
        return v.defn
    return v

addressOf(pos, x):
    return addressNode(pos, value(x))

addressNode(pos, x):
    n <- ADDR(pos: pos, x: x, tc: 1,
        typ: Pointer(elem: x.typ))
    if x is ARRAYLIT, MAPLIT, SLICELIT,
            STRUCTLIT:
        n.op <- PTRLIT
        return n
    v <- outerValue(x)
    if v is NAME:
        v.addrtaken <- true
        if v.isClosureVar and not v.byval:
            original(v).addrtaken <- true
    return n
```

The body of a closure is read at once and not queued, because the numbers of its captured variables only mean something here. For each of them it gets a node of its own, `PAUTOHEAP`, that knows the original. [The page on names](../nodes/names.md#variables-of-a-closure) has the fields, and how closures are called.

Taking an address is a fact about the **original**. If a closure does `&n`, then `n` outside may no longer live in a register, and so the flag goes to both. Without it the outer function would keep a copy that the closure never sees.

`exprGlossZeroless` is a question of the prelude. When a list gets shorter, `pop` and its like put zeros in the place that is left, so that nothing is kept alive from there. That is wrong if zeros are [no value of the element's type](../ref/predeclared.md#elements-without-a-value), since another list may still see the place; then an element that stays is written there again. A pointer in Gloss is never nil, so zeros are no pointer, and what contains one in place has the same trouble. Of an enum the first variant decides, for its tag is 0. `isZeroless` sees that from [the layout](../backtypes/pointers.md): the first field of an enum has a list of the variants in its type, that of a union has the note `union`, and the variant for `nil` is called `Nil`. A `Result` counts too, though its bits would do: nobody has made that `Ok`. It is known by the package of that first field, which is the one that declares the enum, `internal/core`: an enum of a program with an `Ok` is no `Result`, and has a zero. An enum that is a pointer, like `?*T`, has the first variant `None`, and so has a zero.

The answer is a constant here, so the branch that does not apply is gone before any code is made.
