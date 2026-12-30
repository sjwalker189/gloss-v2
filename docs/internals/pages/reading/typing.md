title: Typing the nodes that the back end makes
tab: Typing expressions
chapter: 3.18
place: 1
need: Required. The checks marked must can be left out.
search: How the Gloss back end gives a type to the nodes that it makes itself. The state of a node, what a node is expected to be, untyped constants and untyped comparisons, which operation an assignment or a conversion becomes, the length of a list, slices, indexes and builtins, all as pseudocode that is run and compared with the compiler.

The front end has checked the program and knows the type of every expression. Yet the unit does not say it. For `r * r` the file has the operation and the two operands, and no type, because it follows from them. And later steps make nodes that no program had: a call to the runtime, a copy of a value, a test for nil. Both need the same thing: a function that takes a node whose parts are done, and finds its type and its final operation.

This is much less than [checking](../exprs/operands.md). There are no messages, for whatever is wrong now is a fault of the compiler. Nothing is inferred, and there are no enums, no patterns and no templates. What is left is small and must be exact, for [[escape analysis => 3.31]], [[walk => 3.34]] and [[the maker of SSA => 4.8]] read these types and operations, and ask nobody again.

## How to read the steps

The pseudocode of this chapter and of the next two is one program. The generator of this site runs it on real units and compares the trees that it makes with those that `glossc -W=2` prints. So these words have exact meanings:

- `KIND(a: x)` makes a node or a record. A field that nobody has set is `none`, and an empty list if it holds a list. The operations are those of [the reference page](../ref/tree-operations.md), without the `O`.
- `n is A, B` asks whether the operation of `n` is one of them, and `n is not A, B` whether it is none of them. `n.op <- A` changes the operation and keeps the fields.
- `t is Pointer` asks about a type and looks through its name: after `type Num int;`, `Num` is `Integer`. `Number` is any integer, float or complex number.
- `<-` sets, `=` compares. `a ?? b` is `b` if `a` is `none`. Lists are shared: `append` changes the list that all see, `+` makes a new one.
- `must(x)` stops the compiler if `x` is not so.

`now` holds what belongs to the whole compile: `now.package`, `now.func`, the function whose body is being made, and `now.place`, the position that is given to nodes that have none of their own.

## A node is typed once

```pseudo | The door to typing: every node goes through typeNode. as says what is wanted of the node.
typeNode(n, as):
    if n = none:
        return none
    before <- now.place
    goTo(n)
    if n.tc = 0 or n is NAME:
        must(n.tc /= 2)
        n.tc <- 2
        n <- typeNew(n, as)
        n.tc <- 1
    now.place <- before
    return n

value(n):
    return typeNode(n, [Value])

statement(n):
    return typeNode(n, [Statement])

values(list):
    for i from 0 to count(list) - 1:
        list[i] <- value(list[i])

statements(list):
    for i from 0 to count(list) - 1:
        list[i] <- statement(list[i])

goTo(n):
    if hasOwnPlace(n):
        now.place <- n.pos

hasOwnPlace(n):
    if n is NAME or n.pos = none:
        return false
    if n is LITERAL, NIL, TYPE:
        return n.sym = none
    return true
```

The field `tc` is 0 for a new node, 2 while it is typed and 1 when it is done. A second visit does nothing, so any step may ask for a type without knowing whether there is one. If a node is met with 2, it is below itself, and typing would never end.

The answer can be **another node** than the one that was asked about: `a + b` of strings becomes one `ADDSTR`. That is why each line above stores what comes back. Whoever forgets it keeps the old node in the tree.

`as` is a list of what the place allows: `Value`, `Statement`, `Callee` for what stands before the `(` of a call, `Multi` for a call with several results, and `Assign` for the left side of an assignment. It is not a type. The type that a place expects is dealt with [below](#untyped-values).

A name is visited every time it occurs, for one reason: to read a variable sets its flag `used`, and to assign to it does not.

```pseudo | The dispatch. The parts are typed first, then the node.
typeNew(n, as):
    if n is NAME:
        if n.builtin = none and
                Assign not in as:
            must(not blank(n))
            n.used <- true
        return n
    if n is DCL, BREAK, CONTINUE, GOTO,
            FALL:
        return n
    if n is ADD, SUB, MUL, DIV, MOD, AND,
            OR, XOR, ANDNOT, ANDAND, OROR:
        return typeBinary(n)
    if n is EQ, NE, LT, LE, GT, GE:
        return typeComparison(n)
    if n is LSH, RSH:
        n.x <- value(n.x)
        n.y <- fit(value(n.y),
            basic("uint"))
        n.typ <- n.x.typ
        return n
    if n is NEG, PLUS, NOT, BITNOT:
        n.x <- value(n.x)
        n.typ <- n.x.typ
        return n
    if n is CONV:
        return typeConversion(n)
    if n is COMPLIT:
        return typeLiteral(n)
    if n is XDOT, DOT:
        return typeSelector(n, as)
    if n is CALL:
        return typeCall(n, as)
    if n is AS, AS2, ASOP:
        return typeAssignment(n)
    if n is DEFER, GO:
        return typeGoDefer(n)
    if n is BLOCK, LABEL, IF, FOR, RANGE,
            SWITCH, SELECT, RETURN, SEND:
        return typeStatement(n)
    return typeOther(n)
```

## Operators

```pseudo | Arithmetic and comparison.
typeBinary(n):
    n.x <- value(n.x)
    n.y <- value(n.y)
    l, r <- unite(n.x, n.y)
    if n is ADD and l.typ is String:
        return joined(n, l, r)
    n.x <- l
    n.y <- r
    n.typ <- l.typ
    return n

joined(n, l, r):
    if l is ADDSTR:
        l.pos <- n.pos
    else:
        l <- ADDSTR(pos: n.pos,
            typ: l.typ, list: [l])
    if r is ADDSTR:
        l.list <- l.list + r.list
    else:
        append r to l.list
    return l

typeComparison(n):
    n.x <- value(n.x)
    n.y <- value(n.y)
    l, r <- unite(n.x, n.y)
    must(identical(l.typ, r.typ))
    if l.typ is Untyped:
        l <- fit(l, none)
        r <- fit(r, none)
    n.x <- l
    n.y <- r
    n.typ <- basic("untyped bool")
    return n
```

`x + y + z` of strings is `(x + y) + z`, and each `+` would allocate. `joined` makes one flat list, so that [[walk => 3.34]] can call the runtime once with all pieces.

A comparison gives an **untyped** bool, as in the language: in `val f: Flag = a == b;` it becomes a `Flag` without a conversion.

## Untyped values

```pseudo | An untyped value takes the type of its place.
unite(l, r):
    if l.typ is not Untyped:
        return l, fit(r, l.typ)
    if r.typ is not Untyped:
        return fit(l, r.typ), r
    return l, r

fit(n, t):
    if n = none or n.typ is not Untyped:
        return n
    if n is NIL:
        must(hasNil(t))
        return NIL(pos: n.pos, typ: t,
            tc: 1)
    if t is not Number, Bool, String:
        must(n.typ is Bool)
        t <- basic("bool")
    if n is LITERAL:
        return LITERAL(pos: n.pos, typ: t,
            val: rounded(n.val, t), tc: 1)
    if n is NOT:
        n.x <- fit(n.x, t)
    else if n is ANDAND, OROR:
        n.x <- fit(n.x, t)
        n.y <- fit(n.y, t)
    else:
        must(n is EQ, NE, LT, LE, GT, GE)
    must((t is Bool) = (n.typ is Bool))
    n.typ <- t
    return n
```

`none` as the type stands for "the usual one". That is always `bool`: a number whose type nobody asks for never comes this far, since the front end has chosen for it. `rounded(v, t)` is [the value that `t` can hold](../consts/taking.md).

For `!(a == b)` or `a == b && c == d` the type goes down to the parts. The front end does not say anything about them.

## Assigning

```pseudo | A value that is assigned, passed, returned or sent.
assigned(n, t):
    n <- fit(n, t)
    if t is Blank or identical(n.typ, t):
        return n
    op <- assignOp(n.typ, t)
    must(op /= none)
    c <- converted(op, n, t)
    c.implicit <- true
    return c

converted(op, x, t):
    c <- CONV(pos: now.place, typ: t,
        x: x, tc: 1)
    c.op <- op
    return c

assignOp(s, d):
    if identical(s, d):
        return CONVNOP
    if identical(under(s), under(d)):
        if s is Interface:
            if s.allMethods = []:
                return CONVNOP
        else if s.sym = none or
                d.sym = none:
            return CONVNOP
    if d is Interface and s is not Nil:
        return CONVIFACE
    if s is Chan and d is Chan and
            s.dir = Both and
            identical(s.elem, d.elem):
        return CONVNOP
    return none
```

There are few answers. If both have the same type, or one of them has no name and they are made alike, the bits are right already, and `CONVNOP` only changes the type. If the place is an interface, the value has to be wrapped: `CONVIFACE`. One interface becomes another also by `CONVIFACE`, even if both have the same methods, because their tables of methods are different objects. Only the interface without methods is spared, for it has no table.

The reader of bodies hardly ever comes to `converted`, because the front end writes the conversions into the unit. There is one exception today: the keys of a map literal whose key type is an interface.

## Converting

```pseudo | T(x) in the source, and the operation that does it.
typeConversion(n):
    n.x <- fit(value(n.x), n.typ)
    s <- n.x.typ
    d <- n.typ
    op <- assignOp(s, d) ??
        conversionOp(s, d)
    must(op /= none)
    if op = CONVNOP and s is Float:
        op <- CONV
    n.op <- op
    if op = STR2RUNES and n.x is LITERAL:
        return runesOf(n)
    if op = BYTES2STR:
        n.x <- plainList(n.x,
            basic("byte"), basic("uint8"))
    if op = RUNES2STR:
        n.x <- plainList(n.x,
            basic("rune"), basic("int32"))
    return n

conversionOp(s, d):
    a <- under(s)
    b <- under(d)
    if sameButNotes(a, b):
        return CONVNOP
    if a is Pointer and b is Pointer and
            sameButNotes(under(a.elem),
            under(b.elem)):
        return CONVNOP
    if a is Number and b is Number:
        if sameNumbers(a, b):
            return CONVNOP
        return CONV
    if a is Integer and b is String:
        return RUNESTR
    if a is Slice and b is String:
        if a.elem is Byte:
            return BYTES2STR
        return RUNES2STR
    if a is String and b is Slice:
        if b.elem is Byte:
            return STR2BYTES
        return STR2RUNES
    if a is UnsafePointer and
            b is Pointer, Uintptr:
        return CONVNOP
    if b is UnsafePointer and
            a is Pointer, Uintptr:
        return CONVNOP
    if a is Slice and b is Array:
        return SLICE2ARR
    must(a is Slice and b is Pointer)
    return SLICE2ARRPTR

plainList(x, elem, other):
    if x.typ.elem in [elem, other]:
        return x
    return CONVNOP(pos: x.pos, tc: 1,
        x: x, typ: Slice(elem: elem))

runesOf(n):
    list <- []
    for c in characters(n.x.val):
        k <- whole(now.place, count(list))
        append KEY(pos: now.place, key: k,
            value: whole(now.place, c))
            to list
    return value(COMPLIT(pos: now.place,
        typ: n.typ, list: list))

whole(pos, i):
    return LITERAL(pos: pos, val: i,
        tc: 1, typ: basic("untyped int"))
```

Three details are easy to miss:

- `f64(x)` of an `f64` is not nothing. It ends the precision: the machine must round here, and may not melt `x * y` and a `+` behind it into one instruction. So a float keeps its `CONV`.
- `sameNumbers` counts `int` as `i64`, and `uint` and `uintptr` as `u64`. Nothing has to be done between them.
- `List<rune>("abc")` of a constant becomes a list literal of its characters, and is laid out by the compiler.

{{check reading-conversions}}
| From | To | Operation |
| --- | --- | --- |
| `string` | `List<byte>` | `STR2BYTES` |
| `List<byte>` | `string` | `BYTES2STR` |
| `string` | `List<rune>` | `STR2RUNES` |
| `List<rune>` | `string` | `RUNES2STR` |
| `rune` | `string` | `RUNESTR` |
| `int` | `f64` | `CONV` |
| `int` | `i64` | `CONVNOP` |
| `u8` | `int` | `CONV` |
| `f64` | `f64` | `CONV` |
| `List<int>` | `Array<int, 2>` | `SLICE2ARR` |
| `List<int>` | `*Array<int, 2>` | `SLICE2ARRPTR` |
| `rawptr` | `*int` | `CONVNOP` |
| `int` | `any` | `CONVIFACE` |
| `error` | `any` | `CONVIFACE` |
| `any` | `any` | `CONVNOP` |

## Literals

```pseudo | COMPLIT becomes one of four operations.
typeLiteral(n):
    t <- n.typ
    before <- now.place
    goTo(n)
    if t is Map:
        n.op <- MAPLIT
        for e in n.list:
            goTo(e)
            e.key <- assigned(
                value(e.key), t.key)
            e.value <- assigned(
                value(e.value), t.elem)
    else if t is Struct:
        n.op <- STRUCTLIT
        for e in n.list:
            goTo(e)
            e.value <- assigned(value(
                e.value), e.field.typ)
    else:
        length <- typeElements(n.list,
            t.elem)
        n.op <- ARRAYLIT
        if t is Slice:
            n.op <- SLICELIT
            n.len <- length
    now.place <- before
    return n

typeElements(list, elem):
    next <- 0
    length <- 0
    for i from 0 to count(list) - 1:
        e <- list[i]
        goTo(e)
        if e is KEY:
            e.key <- value(e.key)
            next <- numberOf(e.key.val)
            e.value <- assigned(
                value(e.value), elem)
        else:
            list[i] <- assigned(value(e),
                elem)
        next <- next + 1
        if next > length:
            length <- next
    return length
```

The keys of a list literal are places. An element without a key takes the place after the one before it, and the length is one more than the highest place that was used, not than the last. `Array<int, 6>({4: 3, 1: 2})` has its length from its type.

## All other expressions

```pseudo | Index, slice, builtins, and what has one operand.
typeOther(n):
    if n is INDEX:
        return typeIndex(n)
    if n is SLICE, SLICE3:
        return typeSlice(n)
    if n is APPEND, DELETE, MAKE, PRINT,
            PRINTLN, MIN, MAX, RECOVER:
        return typeListed(n)
    if n is NEW:
        n.typ <- Pointer(elem: n.x.typ)
        return n
    if n is STRINGHEADER:
        n.ptr <- value(n.ptr)
        n.len <- fit(value(n.len),
            basic("int"))
        return n
    n.x <- value(n.x)
    t <- n.x.typ
    if n is DEREF:
        n.typ <- t.elem
    else if n is LEN, CAP:
        n.typ <- basic("int")
    else if n is RECV:
        n.typ <- t.elem
    else if n is PANIC:
        n.x <- assigned(n.x, now.anything)
    else if n is COMPLEX:
        n.y <- value(n.y)
        l, r <- unite(n.x, n.y)
        n.x <- l
        n.y <- r
        n.typ <- basic("complex128")
        if under(n.x.typ) =
                basic("float32"):
            n.typ <- basic("complex64")
    else if n is REAL, IMAG:
        n.typ <- basic("float64")
        if under(t) = basic("complex64"):
            n.typ <- basic("float32")
    else if n is ITAB:
        n.typ <- Pointer(
            elem: basic("uintptr"))
    else if n is UNSAFESTRINGDATA:
        n.typ <-
            Pointer(elem: basic("byte"))
    else if n is UNSAFESLICEDATA:
        n.typ <- Pointer(elem: t.elem)
    else if n is COPY:
        n.y <- value(n.y)
        n.typ <- basic("int")
    else if n is UNSAFEADD, UNSAFESLICE,
            UNSAFESTRING:
        n.y <- fit(value(n.y),
            basic("int"))
        n.typ <- t
        if n is UNSAFESLICE:
            n.typ <- Slice(elem: t.elem)
        if n is UNSAFESTRING:
            n.typ <- basic("string")
    else:
        must(n is DOTTYPE, CONVNOP, CLEAR,
            CLOSE, CHECKNIL)
    return n

typeIndex(n):
    n.x <- throughPointer(value(n.x))
    n.index <- value(n.index)
    t <- n.x.typ
    if t is Map:
        n.index <- assigned(n.index,
            t.key)
        n.op <- INDEXMAP
    else:
        n.index <- fit(n.index,
            basic("int"))
    if t is String:
        n.typ <- basic("byte")
    else:
        n.typ <- t.elem
    return n

throughPointer(x):
    if x.typ is Pointer and
            x.typ.elem is Array:
        return value(DEREF(pos: now.place,
            x: x, implicit: true))
    return x

typeSlice(n):
    n.x <- value(n.x)
    n.low <- fit(value(n.low),
        basic("int"))
    n.high <- fit(value(n.high),
        basic("int"))
    n.max <- fit(value(n.max),
        basic("int"))
    if n.x.typ is Array:
        n.x <- addressOf(now.place, n.x)
        n.x.implicit <- true
    t <- n.x.typ
    n.typ <- t
    if t is String:
        n.op <- SLICESTR
    if t is Pointer:
        n.typ <- Slice(elem: t.elem.elem)
        if n is SLICE3:
            n.op <- SLICE3ARR
        else:
            n.op <- SLICEARR
    return n

typeListed(n):
    if n is MAKE:
        return typeMake(n)
    values(n.args)
    if n is APPEND:
        n.typ <- n.args[0].typ
        if not n.isDDD:
            for i from 1
                    to count(n.args) - 1:
                n.args[i] <- assigned(
                    n.args[i], n.typ.elem)
    if n is DELETE:
        n.args[1] <- assigned(n.args[1],
            n.args[0].typ.key)
    if n is MIN, MAX:
        n.typ <- n.args[0].typ
    if n is RECOVER:
        n.typ <- now.anything
    return n

typeMake(n):
    t <- n.args[0].typ
    sizes <- [fit(value(x), basic("int"))
        for x in n.args[1:]]
    m <- MAKESLICE(pos: n.pos, typ: t,
        len: whole(now.place, 0))
    if count(sizes) > 0:
        m.len <- sizes[0]
    if count(sizes) > 1:
        m.cap <- sizes[1]
    if t is Map:
        m.op <- MAKEMAP
    if t is Chan:
        m.op <- MAKECHAN
    return m
```

A slice of an array is a slice of the array's memory. So the array is replaced by its address here, and [a variable that is sliced has its address taken](../nodes/names.md#the-facts), with all that follows for [[escape analysis => 3.31]]. The byte of a string, on the other hand, can only be read.

## Words from other chapters

{{check reading-words}}
| Word | What it gives |
| --- | --- |
| `must(x)` | stops the compiler unless `x` |
| `count(l)` | how many items a list has |
| `basic(s)` | the type that is built in under this name; `untyped int` and the like are types too |
| `under(t)` | [the type behind a name](../backtypes/types.md) |
| `identical(a, b)` | [whether both are one type](../backtypes/identity.md) |
| `sameButNotes(a, b)` | the same, but the notes of struct fields may differ |
| `sameNumbers(a, b)` | whether two numeric types are one when `int` counts as `i64`, `uint` and `uintptr` as `u64` |
| `hasNil(t)` | whether `t` is a pointer, a function, a list, a map, a channel, an interface or `rawptr` |
| `rounded(v, t)` | [the constant in the type](../consts/taking.md): the nearest `f32` or `f64`, a whole number for an integer type |
| `characters(v)` | the characters of a constant string, as numbers |
| `numberOf(v)` | a constant as a number of the compiler |
| `blank(n)` | whether `n` is a name spelled `_` |

## What it costs, and what can wait

Every node is typed once and looks only at its parts, so the work grows with the tree. The one exception is `joined`, which copies a list for each `+` on the right.

In a first version, leave out every `must`, `COMPLEX`, `REAL` and `IMAG`, which only the library's own packages can reach, and the retyping of parts: as long as only the reader calls it, the parts are always done.
