title: The functions of the language
tab: Checking builtins
chapter: 2.11
place: 5
need: Required are len, append, make, panic, min and max. The functions of unsafe are needed by the runtime and by std.
search: How the Gloss checker treats len, cap, append, copy, clear, delete, min, max, make, panic, print, matches, typeof, clone and the functions of std.unsafe: how many arguments, which types, the expected types, constant results, and the messages. With the pseudocode.

`len` takes a string, a list, an array or a map. No declaration in Gloss can say that. So the names of [the predeclared functions](../ref/predeclared.md#the-functions) stand in the outermost scope as objects of their own kind, `Builtin`, and the checker has a rule for each. If one of these names is called, the operand of the callee has the mode `BuiltinMode`.

Most of these functions are for the runtime and std. A program calls `xs.push(1)`, a method of [[the prelude => P.1]], and `append` is what this method calls.

```pseudo | A call of the predeclared function name. The arguments are looked at once, with what the function expects.
builtin(e, name, hint):
    as <- e.args
    least, most <- arity(name)
    if len(as) < least or most /= none
            and len(as) > most:
        lookAll(as)
        want <- text(least)
        if most = none:
            want <- "at least " + want
        else if most /= least:
            want <- want + " to "
                + text(most)
        how <- "not enough"
        if len(as) >= least:
            how <- "too many"
        return error(e, "arity", how,
            inFull(name), len(as), want)
    a <- first(a for a in as
        if a.label /= none)
    if a /= none:
        error(a.label, "no names here",
            name)
        operands(as, none)
        return invalid()
    for i from 0 to len(as) - 1:
        v <- as[i].value
        if v is SpreadExpr
                and (name /= "append"
                or i = 0 or v.isBehind
                and i < len(as) - 1):
            operands(as, none)
            return error(as[i],
                "dots nowhere", as[i])
    if name in ["append", "make",
            "delete"]:
        return onCollection(e, name, hint)
    if name in unsafeNames():
        return ofUnsafe(e, name)
    if name = "new": return newOf(e)
    if name = "matches":
        return matches(e)
    h <- none
    if name in ["min", "max", "clone",
            "echo"]:
        h <- hint
    xs <- operands(as, h)
    good <- takes(name, as, xs)
    if name = "clear" and good:
        clears(as[0], coreOf(xs[0].type))
    if name in ["panic", "print",
            "println", "clear", "close"]:
        return nothingBack()
    if not good: return invalid()
    if name in ["len", "cap"]:
        return lengthOf(name, xs[0])
    if name in ["min", "max"]:
        return extreme(name, as, xs)
    if name = "copy":
        return value(basic(Int))
    if name = "recover":
        return value(universe("any").typ)
    if name = "typeof":
        if e.parent is not MatchExpr:
            error(e, "typeof as a value")
        return value(universe("any").typ)
    if name in ["complex", "real",
            "imag"]:
        return ofComplex(name, xs[0].type)
    if len(xs) /= 1:
        return nothingBack()
    return value(xs[0].type)

operands(as, h):
    return [valued(a.value, h)
        for a in as if a.value /= none]

nothingBack():
    return Operand(mode: NoValue,
        type: basic(Invalid))
```

| Function | Expected of the arguments | Result |
| --- | --- | --- |
| `len` `cap` | nothing | `int`, sometimes [a constant](#lengths-and-the-least-of-several) |
| `min` `max` `clone` `echo` | the type that is expected of the call | the type of the value; for `min` and `max` see below |
| `append` | of the list the type that is expected of the call, of the others the element's type | the list's type |
| `delete` | of the key the type of the map's keys | no value |
| `make` | a type, then whole numbers | the type |
| `copy` | nothing | `int`: how many elements |
| `matches` | of the second the type of the first, [if that has one](#matches) | `bool` |
| `panic` `print` `println` `clear` `close` | nothing | no value |
| `typeof` | nothing | `any`; it stands [[in a match => 2.15]] only |
| `new` `recover` `complex` `real` `imag` | nothing | only in [the packages that keep Go's features](../ref/path-rules.md) |

```pseudo | The least and the most arguments, none for no limit.
arity(name):
    if name in ["append", "min", "max"]:
        return 1, none
    if name = "make": return 1, 3
    if name in ["print", "println",
            "echo"]:
        return 0, none
    if name = "recover": return 0, 0
    if name in ["delete", "copy",
            "matches", "complex", "add",
            "slice", "string"]:
        return 2, 2
    return 1, 1

inFull(name):
    if name in unsafeNames():
        return "unsafe." + name
    return name

unsafeNames():
    return ["sizeof", "alignof",
        "offsetof", "add", "slice",
        "string", "stringData",
        "sliceData"]
```

`clone x` and `echo x` have [forms of their own](../operands/operators.md), and come here only with parentheses. `echo` gives the value of one argument, and with none or several no value.

## What each takes

```pseudo | Whether the arguments xs are of types that the function takes, with a message for the first that is not.
takes(name, as, xs):
    loose <- not shrunk
        or name in ["print", "println"]
        and goNamedPath(current.path)
    if loose or any(x.mode = Invalid
            or x.type = basic(Invalid)
            for x in xs):
        return true
    for i from 0 to len(xs) - 1:
        t <- xs[i].type
        what <- toBe(name)
        good <- true
        if name in ["print", "println"]:
            v <- as[i].value
            if noNil(settled(xs[i], v), v)
                    = basic(Invalid):
                return false
            good <- printable(t)
        else if name in ["min", "max"]:
            good <- kindIn(t, ordered())
        else if name = "copy" and i = 1:
            d <- coreOf(xs[0].type)
            good <- copies(t, d.elem)
            what <- "a list of "
                + local(d.elem)
                + " to copy from"
        else if what /= none:
            good <- all(form(m)
                in forms(name)
                for m in oneOf(t))
                and oneOf(t) /= []
        if not good:
            error(as[i], "not taken",
                name, what, as[i],
                operand(xs[i]))
            return false
    if name in ["min", "max"]:
        return oneType(name, as, xs)
    return true

oneOf(t):
    if not param(t): return [t]
    return members(unalias(t).constraint)

form(t):
    u <- under(t)
    if u is Pointer
            and under(u.elem) is Array:
        u <- under(u.elem)
    if u is Slice: return "list"
    if u is Array: return "array"
    if u is MapType: return "map"
    if u is Chan: return "channel"
    if kindIn(t, texts()): return "text"
    return ""

copies(t, elem):
    return oneOf(t) /= [] and all(
        kindIn(m, texts())
            and identical(elem, basic(U8))
        or under(m) is Slice
            and identical(under(m).elem,
                elem)
        for m in oneOf(t))

printable(t):
    if param(t):
        return oneOf(t) /= [] and all(
            printable(m)
            for m in oneOf(t))
    return under(t) is not Tuple, Array,
        Struct, Enum or Union

ordered():
    return integers() + texts()
        + [F32, F64, UntypedFloat]

clears(a, u):
    if u is Slice and blank(u.elem):
        error(a, "cleared of nothing", a,
            noValue(u.elem))
```

```pseudo | The words for a message, for what the argument has to be, and which forms are taken.
toBe(name):
    if name in ["print", "println"]:
        return "numbers, strings, bools, "
            + "and what is written as a "
            + "pointer (fmt.println "
            + "writes any value)"
    if name in ["min", "max"]:
        return "numbers or strings"
    if name = "len":
        return "a string, a list, an "
            + "array or a map"
    if name = "cap":
        return "a list or an array"
    if name = "append":
        return "a list to add to"
    if name = "clear":
        return "a list or a map"
    if name = "delete":
        return "a map and a key of it"
    if name = "copy":
        return "a list to copy into"
    if name = "close": return "a channel"
    return none

forms(name):
    if name = "len":
        return ["text", "list", "array",
            "map", "channel"]
    if name = "cap":
        return ["list", "array",
            "channel"]
    if name = "clear":
        return ["list", "map"]
    if name = "delete": return ["map"]
    if name = "close":
        return ["channel"]
    return ["list"]
```

For a type parameter the question is asked of all types that it may be. A pointer to an array counts as the array. `loose` is for packages that keep Go's features, whose code the [[back end => 3.35]] checks again, and for `print` in the runtime itself.

{{check callsch-says}}
| In a function | What the checker says |
| --- | --- |
| `_ = len(n);` | `len takes a string, a list, an array or a map: n (variable of type int) is not one` |
| `_ = len(two);` | accepted |
| `_ = cap(two);` | `cap takes a list or an array: two (variable of type L) is not one` |
| `_ = len();` | `not enough arguments in call to len: have 0, want 1` |
| `_ = len(x: xs);` | `the arguments of len have no names: write them in order` |
| `_ = copy(xs, words);` | `copy takes a list of int to copy from: words (variable of type List<string>) is not one` |
| `println(p);` | `println takes numbers, strings, bools, and what is written as a pointer (fmt.println writes any value): p (variable of type Point) is not one` |

## Lengths, and the least of several

```pseudo | The results of len, cap, min and max.
lengthOf(name, x):
    u <- under(x.type)
    if u is Pointer: u <- under(u.elem)
    if u is Array and u.lenOf = none:
        return constant(basic(Int),
            asConst(u.len))
    if name = "len" and x.const /= none
            and kindIn(x.type, texts()):
        return constant(basic(Int),
            asConst(len(textIn(x.const))))
    return value(basic(Int))

oneType(name, as, xs):
    t <- first(x.type for x in xs
        if not untyped(x.type))
    for i from 0 to len(xs) - 1:
        x <- xs[i]
        if t /= none and untyped(x.type):
            fit(x, t, as[i].value,
                "argument to " + name)
        else if t /= none:
            if not identical(x.type, t):
                error(as[i], "mismatched "
                    + "in a call",
                    local(t),
                    local(x.type), name)
                return false
        else if kindIn(x.type, texts())
                /= kindIn(xs[0].type,
                    texts()):
            error(as[i],
                "mismatched in a call",
                xs[0].type, x.type, name)
            return false
    return true

extreme(name, as, xs):
    if any(x.mode = Invalid for x in xs):
        return invalid()
    t <- first(x.type for x in xs
        if not untyped(x.type))
    if t /= none: return value(t)
    t <- xs[0].type
    best <- xs[0].const
    for x in xs:
        t <- later(t, x.type)
        if best /= none
                and x.const /= none:
            c <- x.const
            if name = "min"
                    and less(c, best)
                    or name = "max"
                    and less(best, c):
                best <- c
        else:
            best <- none
    if best = none:
        t <- default(t)
        for i from 0 to len(xs) - 1:
            if unfitShift(xs[i], t,
                        as[i].value)
                    or xs[i].const /= none
                    and unfitPart(
                        as[i].value, t):
                return value(t)
        return value(t)
    return constant(t, best)
```

The length of an array is a part of its type and so a constant, even for a variable: `Array<int, len(four)>` is a type. If the length is [[a constant parameter => 2.4]], it is known only for each instance, and the result is a plain value. `asConst(n)` is the constant of the whole number `n`, and `textIn(v)` the string that the constant `v` is. Its length is counted in bytes.

`min` and `max` want one type. A typed operand gives it, and the constants have to be values of it. If all are constants, the result is one too: `max(1, 2.5)` is the untyped constant 2.5, and `max(1.0, 2)` the untyped *float* 2. In `max(1 << n, 2.5)` [the shift](../operands/operators.md#shifts) would have to be a fraction, and [`unfitShift`](../operands/operators.md#shifts) says so.

{{check callsch-gives}}
| Expression | Expected | Mode | Type | Value |
| --- | --- | --- | --- | --- |
| `len(four)` | nothing | `Constant` | `int` | `4` |
| `len("abc")` | nothing | `Constant` | `int` | `3` |
| `len(xs)` | nothing | `Value` | `int` | |
| `max(1.0, 2)` | nothing | `Constant` | `untyped float` | `2` |
| `min(1, w)` | nothing | `Value` | `i64` | |

{{check callsch-says}}
| In a function | What the checker says |
| --- | --- |
| `_ = min(n, b);` | `mismatched types int and u8 in call to min` |
| `_ = min(n, 1.5);` | `cannot use 1.5 (untyped float constant) as int value in argument to min` |
| `_ = min("a", 1);` | `mismatched types untyped string and untyped int in call to min` |

## append, delete and make

```pseudo | Functions whose second argument depends on the first.
onCollection(e, name, hint):
    as <- e.args
    if name = "make": return made(e)
    h <- none
    if name = "append": h <- hint
    x <- valued(as[0].value, h)
    u <- coreOf(x.type)
    good <- takes(name, as[:1], [x])
    for i from 1 to len(as) - 1:
        v <- as[i].value
        if name = "delete":
            k <- none
            if u is MapType: k <- u.key
            y <- valued(v, k)
            if k /= none and shrunk:
                fit(y, k, v,
                    "argument to delete")
        else:
            elem <- none
            if u is Slice: elem <- u.elem
            appended(e, v, elem)
    if name = "delete":
        return nothingBack()
    if not good: return invalid()
    return value(x.type)

appended(e, v, elem):
    if not spreads(v)
            and not dots(e.args):
        y <- valued(v, elem)
        if elem /= none:
            fit(y, elem, v,
                "append element")
        return none
    y <- valued(v, none)
    if elem = none: return none
    if y.type = basic(UntypedNil):
        error(v, "nil appended")
    else if not kindIn(y.type, texts())
            and not byteTexts(y.type)
            or not identical(elem,
                basic(U8)):
        fit(y, Slice(elem: elem), v,
            "append")
```

A spread, `...ys`, has to be a list of the same elements. A string can be spread among bytes.

```pseudo | make(T, n, capacity).
made(e):
    as <- e.args
    x <- expr(as[0].value, none)
    t <- x.type
    u <- coreOf(t)
    for i from 1 to len(as) - 1:
        v <- as[i].value
        position(v)
        c <- constAt(v)
        if c /= none and formOf(c)
                in [Whole, Fraction]
                and negative(c):
            error(v, "below zero", v)
        if i = 1 and u is Slice
                and noZero(u.elem)
                and not none0(c)
                and code(v) /= "0":
            error(e,
                "elements of nothing", e,
                noValue(u.elem), t)
    if not shrunk or t = basic(Invalid)
            and x.mode not in [NoValue,
                BuiltinMode, PkgMode]:
        return value(t)
    if x.mode /= TypeExpr
            or oneOf(t) = []
            or not all(under(m) is Slice,
                MapType or Chan
                for m in oneOf(t)):
        return error(e, "nothing to make",
            as[0])
    lists <- all(under(m) is Slice
        for m in oneOf(t))
    if lists and len(as) = 1:
        return error(e, "no length", e,
            local(t))
    if not lists and len(as) = 3:
        return error(e, "no capacity")
    return value(t)

none0(c):
    return c /= none
        and formOf(c) = Whole and zero(c)
```

`make` is the one function that takes a type. `constAt(v)` is the constant that `note` has written down for the node `v`, or `none`. A list with `n` elements needs `n` zero values, so `make(List<*int>, 3)` is refused. Only a size that is a constant 0 makes none. That the capacity is less than the length is found when the program runs.

{{check callsch-says}}
| In a function | What the checker says |
| --- | --- |
| `_ = append(xs, "a");` | `cannot use "a" (untyped string constant) as int value in append element` |
| `_ = append(bytes, ...word);` | accepted |
| `delete(m, 1);` | `cannot use 1 (untyped int constant) as string value in argument to delete` |
| `_ = make(List<int>);` | `make(List<int>): a list is made with its length: make(List<int>, n)` |
| `_ = make(Map<int, int>, 3, 4);` | `too many arguments in call to make: only a list has a capacity (make(List<T>, n, capacity))` |
| `_ = make(List<*int>, 3);` | `make(List<*int>, 3): *int has no zero value; make it empty (make(List<*int>, 0, n)) and append` |
| `_ = make(List<int>, -1);` | `-1 is negative, and make takes a number of elements` |

## matches

```pseudo | Whether two values are equal in depth: matches(a, b).
matches(e):
    a <- e.args[0].value
    b <- e.args[1].value
    each <- contains(code(e.callee),
        "<any>")
    x <- valued(a, none)
    if not each and x.mode /= Invalid
            and untyped(x.type) and x.type
            /= basic(UntypedNil):
        y <- valued(b, none)
        if y.mode /= Invalid and y.type
                /= basic(Invalid)
                and not untyped(y.type):
            matched(x, y.type, a)
        else:
            matched(y, settled(x, a), b)
        return value(basic(Bool))
    t <- settled(x, a)
    h <- none
    if t /= basic(Invalid): h <- t
    y <- valued(b, h)
    if not each: matched(y, t, b)
    return value(basic(Bool))

matched(x, t, at):
    if x.mode = Invalid
            or x.type = basic(Invalid)
            or t = basic(Invalid):
        return none
    if wholeFraction(x)
            and mayBeWhole(t):
        holds(x, t, at,
            "argument to matches")
    else if assignable(x.type, t) /= ok:
        error(at, "mismatched in a call",
            local(t), local(x.type),
            "matches")
    else if not unfitShift(x, t, at):
        holds(x, t, at,
            "argument to matches")
```

The two are compared as one type, that of the first. If the first is an untyped constant and the second has a type, it is that of the second: `matches(1, k)` compares two `i64` for a `k` of that type, as `1 == k` does.

`matches<any>(a, b)` compares the two as `any`, so any types will do.

## The functions of unsafe

`unsafe.sizeof(x)` and its two relatives look at the type of `x` and at nothing else. They are constants of the type `uintptr` where the checker knows the layout: `sizeOf`, `alignOf` and `offsetOf` are [[the sizes of the types => 3.14]] measured, and `none` for an enum or a union, whose layout is settled later, and for a type parameter. The others have to be in an [[`unsafe` block => 2.13]].

```pseudo | A function of std.unsafe. raw says whether a type is rawptr.
ofUnsafe(e, name):
    as <- e.args
    xs <- operands(as, none)
    if name in ["sizeof", "alignof"]:
        x <- xs[0]
        v <- as[0].value
        if x.mode /= Invalid
                and noNil(settled(x, v),
                    v) = basic(Invalid):
            return invalid()
        n <- sizeOf(xs[0].type)
        if name = "alignof":
            n <- alignOf(xs[0].type)
        if n = none:
            return value(basic(Uintptr))
        return constant(basic(Uintptr),
            asConst(n))
    if name = "offsetof":
        if xs[0].mode = Invalid:
            return value(basic(Uintptr))
        return offsetIn(e, as[0].value)
    what <- "unsafe." + name
    if name = "add":
        what <- "pointer arithmetic, "
            + "unsafe.add,"
    unsafely(e, what)
    if any(x.mode = Invalid
            or x.type = basic(Invalid)
            for x in xs):
        return backFrom(name, xs[0])
    t <- xs[0].type
    u <- coreOf(t)
    wants <- none
    if name = "add" and not raw(t)
            and u is not Pointer:
        wants <- "a rawptr"
    if name = "slice"
            and u is not Pointer:
        wants <- "a pointer to the first "
            + "element, *T"
    if name = "string" and assignable(t,
            Pointer(elem: basic(U8)))
            /= ok:
        wants <- "a pointer to the first "
            + "byte, *u8"
    if name = "stringData"
            and not kindIn(t, texts()):
        wants <- "a string"
    if name = "sliceData"
            and u is not Slice:
        wants <- "a list"
    i <- 0
    if wants = none and len(xs) = 2
            and not kindIn(xs[1].type,
                integers())
            and not wholeFraction(xs[1]):
        i <- 1
        wants <- "a number of elements"
        if name = "add":
            wants <- "a number of bytes"
    if wants /= none:
        return error(as[i], "not taken",
            "unsafe." + name, wants,
            as[i], operand(xs[i]))
    return backFrom(name, xs[0])

backFrom(name, x):
    u <- coreOf(x.type)
    if name = "string":
        return value(basic(String))
    if name = "stringData":
        return value(Pointer(
            elem: basic(U8)))
    if name = "slice" and u is Pointer:
        return value(Slice(elem: u.elem))
    if name = "sliceData" and u is Slice:
        return value(Pointer(
            elem: u.elem))
    return value(basic(UnsafePointer))

offsetIn(e, v):
    if v is FieldExpr
            and v.base /= none:
        t <- typed(v.base)
        s <- lookup(t, code(v.field))
        if s is Field:
            n <- offsetOf(t, s.field)
            if n = none:
                return value(
                    basic(Uintptr))
            return constant(
                basic(Uintptr),
                asConst(n))
    return error(v, "no field to find", v)
```

{{check callsch-says}}
| In a function | What the checker says |
| --- | --- |
| `_ = unsafe.sizeof(p);` | accepted |
| `_ = unsafe.sizeof(nil);` | `nothing here says what type this nil is of: write the type` |
| `_ = unsafe.offsetof(n);` | `unsafe.offsetof takes a field of a struct value, x.f, and n is not one` |
| `unsafe { _ = unsafe.slice(n, 1); }` | `unsafe.slice takes a pointer to the first element, *T: n (variable of type int) is not one` |
| `_ = unsafe.add(rawptr(q), 1);` | `pointer arithmetic, unsafe.add, must be inside an unsafe { } block` |

## Go's own

```pseudo | new, and the three functions for complex numbers. A program has none of them.
newOf(e):
    x <- expr(e.args[0].value, none)
    if x.mode = Invalid: return x
    return value(Pointer(
        elem: default(x.type)))

ofComplex(name, t):
    small <- default(t).kind
        in [F32, Complex64]
    if name = "complex":
        if small:
            return value(basic(Complex64))
        return value(basic(Complex128))
    if small: return value(basic(F32))
    return value(basic(F64))
```

They are left in packages that were translated from Go. If your compiler has its own runtime, leave them out.

## A function of the package with the same name

A package may declare `pub fn max`. It does not hide the predeclared one inside the package: there `max(1, 2)` stays the function of the language, and other packages call `slices.max(xs)`. [[2.2]] has the rule for names. One addition belongs to calls. If the predeclared function does not take the arguments and the package's own does, the author has meant the other one, and the message says so. For this the call is checked twice, the second time as a call of the package's function, and the messages of the first are dropped if the second has fewer. A first version can leave it out. It changes a message and no result.

Whoever adds it has to take care of [the peeks](inference.md#peeking). The decision needs the errors of the arguments, so a peek at such a call has to check them after all, and a peek at a call around it does the same: the work doubles with each call around, again. Remember the decision for each of these calls until the outermost one is done, with the types of the parameters of the arrow functions around it, since those are checked again with other types. And what a call within only peeks at has no part in the decision.
