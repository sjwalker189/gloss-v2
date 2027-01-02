title: Calls and construction in the unit
tab: Calls in the unit
search: How the Gloss compiler writes calls into the unit: receivers, methods and dictionaries, arguments by name, default values, rest parameters, spread, pipelines, variants, constructors, struct updates and built-in functions.
need: Required. Struct values made from others, pipelines and defaults from other packages can wait.
chapter: 3.5
place: 3

```bodies-written | Two calls that leave arguments out. `add` has the parameters `a: int, b: int = 3, c: int = next()`.
fn f(n: int) int { return add(a: n, c: 5) + add(n); }
```

The back end knows one kind of call: a callee, and an argument for each parameter in their order. A call in the source can leave arguments out, name all of them, spread a list or a tuple over them, or come from the left through a [pipe](../callsch/pipelines.md). It can also be no call: `Point(x: 1)` makes a struct, `Circle(1.0)` a variant, `f64(n)` a conversion and `len(xs)` a number. This page tells them apart and fills in what is missing.

The checker has [matched arguments and parameters](../callsch/arguments.md) and left the result:

{{check bodies-facts}}
| Fields | Of | What they are |
| --- | --- | --- |
| `callee`, `signature`, `calls` | a call | what stands before the parentheses; the parameters and results, with the type arguments put in; the generic function with its type arguments, or `none` |
| `params`, `results`, `variadic` | a signature | its parameters (`name`, `type`, `default`), the types of its results, and whether the last parameter takes the rest. `results` of a call is there if it has several |
| `several` | a call | whether its only argument is a call with several results |
| `extends`, `how` | a callee | the extension method that it finds: `instance` or `symbol`, the type of its receiver, and whether that is the "address" or the "dereference" of what is there |
| `ofInstance`, `wraps` | a callee | whether it selects from a type with type arguments, as `p.m` or as `Pack<int>.m`; whether it is `Some`, `Ok` or `Err` of the prelude |
| `wantsPointer` | a method | whether its receiver is a pointer. Its `type` is that of the value it is called on, `args` are its own type arguments |
| `function` | a method | its full name, if it has type parameters of its own |
| `converts`, `builtin`, `asAny`, `embeds` | a call | whether `T(x)` converts to a struct; the name of the built-in function; whether that has `<any>` behind it; the text of a file that `#embed` names |
| `onHole`, `isHole` | a call, an argument | whether it is `_.m()` behind a pipe; whether the argument is `_` |
| `pushes` | a call | whether it is `push` of a list, and [a statement](hoisting.md#what-has-to-go) |
| `apart` | a method | whether it is generic itself, and so a function of its own for the back end |

An argument that is only a name, `:x`, has no `value` but the `object`, and what a name has otherwise. The name before the colon is its `label`, and `to` is then the number of the parameter or field that it goes to.

A function of the [[prelude]] is written here with its bare name, `Gloss_str`. It is an object of the package `gloss/prelude`, whatever the package that is compiled, and the unit has it as `gloss/prelude.Gloss_str`.

{{check bodies-elsewhere}}
| Procedures | What they do | Page |
| --- | --- | --- |
| `typeOf`, `expr`, `conv`, `convert`, `as`, `implicit`, `cast` | types, and expressions for a place of a type | [Expressions](expressions.md#conversions) |
| `default`, `isUntyped`, `zero`, `variantOf`, `variantValue`, `runs`, `appended` | the type of an untyped constant, whether a type is that of one, zero values, enums and lists | [Expressions](expressions.md#a-value-in-an-enum) |
| `writer`, `begin`, `finish`, `addLocal`, `localOf`, `closure`, `returnValue` | a writer for a function, its statements and locals | [Function bodies](statements.md#the-writer) |
| `several`, `elements` | the values of a call with several results, and of a tuple | [Function bodies](statements.md#declarations-and-assignments) |
| `held`, `needsHoist` | the variable that has an expression's value; whether it needs statements | [Hoisting](hoisting.md) |

## Which kind of call

```pseudo | A call. The record Called is a call, or the right side of a pipe with its left side as an argument.
call(b, e):
    if e.embeds /= none:
        return cast(e.pos,
            basic("string"),
            typeOf(b, e),
            exprConst(pos: e.pos,
                type: basic("string"),
                value: e.embeds))
    f <- unparen(e.callee)
    if f.mode = "TypeExpr":
        return made(b, e)
    if f.mode = "Builtin":
        return builtin(b, e)
    return callOf(b, Called(node: e,
        pos: e.pos, type: typeOf(b, e),
        callee: e.callee, args: e.args))

unparen(e):
    while e is ParenExpr: e <- e.inner
    return e

callOf(b, c):
    f <- unparen(c.callee)
    if f.variant /= none:
        return variantCall(b, c,
            f.variant.index)
    if f.wraps and len(c.args) = 1
            and c.args[0].label = none
            and not c.args[0].spread:
        return variantCall(b, c,
            variantOf(c.type, f.name))
    if f.extends /= none:
        return extension(b, c, f,
            f.extends)
    g <- f
    if f is InstantiateExpr: g <- f.base
    s <- none
    if g is FieldExpr: s <- g.selects
    if s is Method and held(b, g) = none
            and g.base.mode /= "TypeExpr":
        x, to <- receiver(b, g, s)
        callee <- Bound(x: x,
            method: methodOf(g, s, to))
    else if c.node.calls /= none:
        callee <- Instance(pos: f.pos,
            object: c.node.calls)
    else: callee <- expr(b, f)
    x <- called(b, c, callee, [])
    if f is FieldExpr and f.ofInstance
            and len(
                c.node.signature.results)
                = 1:
        x <- exprReshape(type: c.type,
            x: x)
    return x

called(b, c, callee, before):
    args <- arguments(b, c, before)
    return exprCall(callee: callee,
        pos: c.pos, args: args,
        spread: any(a.spread
            and not isTuple(b, a.value)
            for a in c.args), rtype: none)

isTuple(b, e):
    return typeOf(b, e).under is Tuple
```

`Some`, `Ok` and `Err` are functions of the prelude, because `xs.map(Some)` has to work. A call of one with one argument is written as [the variant](expressions.md#a-value-in-an-enum) at once.

A method `x.m` that is held already, for an `x` of a type parameter, [is a value in a variable](hoisting.md#the-order-of-evaluation), and called as one.

A method of a generic type gets an `exprReshape` more around its call. The function that is called was compiled for the type's form, and gives its result in that form.

```pseudo | x |> f(a, _) puts x where the hole is, or first. For x |> _.m() the callee is written while pipe is set.
pipeline(b, e):
    to <- e.right
    f <- to
    args <- [Arg(value: e.left,
        spread: false, label: none,
        to: none)]
    if to is CallExpr:
        if to.onHole:
            was <- b.pipe
            b.pipe <- e.left
            x <- expr(b, to)
            b.pipe <- was
            return x
        f <- to.callee
        i <- first(i
            for i in indexes(to.args)
            if to.args[i].isHole)
        if i = none:
            args <- args + to.args
        else:
            args <- to.args[:i] + args
                + to.args[i + 1:]
    if unparen(f).mode = "TypeExpr":
        return convert(b, e.left,
            typeOf(b, e), false)
    return callOf(b, Called(node: e,
        pos: e.pos, type: typeOf(b, e),
        callee: f, args: args))
```

## Receivers and methods

```pseudo | The receiver as the method wants it, and the method itself.
receiver(b, e, s):
    base <- e.base
    t <- s.type
    from <- typeOf(b, base)
    if s.wantsPointer and from /= t
            and not isPointer(t)
            and base.mode = "Variable":
        x <- exprUnaryOp(op: "OADDR",
            pos: base.pos,
            x: expr(b, base))
        x <- implicit(base.pos,
            pointerTo(from), pointerTo(t),
            x)
        t <- pointerTo(t)
    else: x <- conv(b, base, t)
    how, to <- fitted(s, t)
    return exprRecv(x: x, pos: e.pos,
        how: how), to

fitted(s, t):
    if isPointer(t)
            and not s.wantsPointer:
        return "dereference", t.under.elem
    if s.wantsPointer
            and not isPointer(t):
        return "address", pointerTo(t)
    return none, t

isPointer(t):
    return t.isPointer

methodOf(e, s, to):
    type <- s.signature
    if s.apart: type <- none
    return MethodExpr(recv: to,
        type: type,
        pos: e.pos, name: s.name,
        by: dictionaryOf(s, to))

dictionaryOf(s, to):
    if to is TypeParam:
        return "parameter " + to.text
            + "." + s.name
    if to.under is Interface: return none
    if isPointer(to): to <- to.under.elem
    if s.apart:
        return instance(s.function,
            to.args + s.args)
    if to.args /= []:
        return instance(to.origin,
            to.args)
    return none

extension(b, c, f, s):
    base <- f.base
    if s.instance /= none:
        callee <- Instance(pos: f.pos,
            object: s.instance)
    else:
        callee <- exprGlobal(
            object: s.symbol)
    if s.how = "address":
        x <- exprUnaryOp(op: "OADDR",
            pos: base.pos,
            x: expr(b, base))
    else if s.how = "dereference":
        x <- exprUnaryOp(op: "ODEREF",
            pos: base.pos,
            x: expr(b, base))
    else: x <- conv(b, base, s.type)
    return called(b, c, callee, [x])
```

A method has a [[receiver]] `self`, a value, or `&self`, a pointer. What stands before the dot can be either. So there are four cases: nothing to do, take the address, follow the pointer, and an interface, which stays as it is. `exprRecv` has two bools for this, *how* in the pseudocode.

The type can differ too, if the value has the type under a named one. Then it is converted first. For a method with `&self` the pointer must be converted, not the value: a converted value is a copy, and the method would change the copy.

`dictionaryOf` says by which row of [the function's dictionary](../ref/unit-codes.md#whose-dictionary) the method is found: none for an interface or a type without type arguments, else the type with its arguments. A method with type parameters of its own is [a function](../methods/entries.md) with the receiver's type arguments before its own.

An [[extension method]] is a function whose first parameter is the receiver. So is `Point.sum` in `Point.sum(p)`: what stands before the dot is a type, and [the function that it gives](expressions.md#names-fields-and-operators) is called like any other.

## The arguments

```pseudo | One argument for each parameter.
arguments(b, c, before):
    sig <- c.node.signature
    ps <- sig.params
    fixed <- len(ps)
    if sig.variadic: fixed <- fixed - 1
    if c.node.several or any(a.spread
            and isTuple(b, a.value)
            for a in c.args):
        types <- [p.type
            for p in ps[:fixed]]
        n <- 0
        for a in c.args:
            if a.spread or c.node.several:
                n <- n + len(typeOf(b,
                    a.value).under.elems)
            else: n <- n + 1
        while len(types) < n:
            append last(
                ps).type.under.elem
                to types
        if c.node.several and before = []:
            return several(b, c.pos,
                types[:n],
                c.args[0].value)
        return before
            + inOrder(b, c, types, false)
    plain <- [a for a in c.args
        if a.label = none]
    out <- before
    for i in indexes(ps):
        p <- ps[i]
        rest <- plain[i:]
        if sig.variadic
                and i = len(ps) - 1:
            return out + rested(b, c, p,
                rest)
        if rest /= []:
            append conv(b, rest[0].value,
                p.type) to out
        else:
            append leftOut(b, c, p, i)
                to out
    return out

leftOut(b, c, p, i):
    for a in c.args:
        if a.label /= none and a.to = i:
            return argument(b, c.pos, a,
                p.type)
    if isVoid(p.type.under):
        return zero(p.type, c.pos)
    return defaultOf(b, p.default, p.type,
        c.pos)

isVoid(t):
    return t is Struct and t.fields = []

rested(b, c, p, rest):
    elem <- p.type.core.elem
    if not any(a.spread for a in rest):
        return [conv(b, a.value, elem)
            for a in rest]
    if len(rest) = 1:
        return [conv(b, rest[0].value,
            p.type)]
    return [appended(b, c.pos, p.type,
        elem,
        none, runs(rest))]

inOrder(b, c, types, atCall):
    out <- []
    for a in c.args:
        ts <- types[len(out):]
        if a.spread or c.node.several:
            at <- a.value.pos
            if atCall: at <- c.pos
            out <- out + elements(b,
                a.value,
                ts, at)
        else:
            append conv(b, a.value, ts[0])
                to out
    return out

argumentAt(args, k):
    for i in indexes(args):
        if (args[i].to ?? i) = k:
            return args[i]
    return none

argument(b, at, a, t):
    if a.value /= none:
        return conv(b, a.value, t)
    return nameAs(b, at, a, t)

nameAs(b, at, a, t):
    v <- held(b, a)
    if v /= none:
        return as(b, at, v.type,
            localOf(b, v), t)
    if a.instance /= none:
        return exprFuncInst(pos: at,
            object: a.instance)
    o <- a.object
    if a.const /= none:
        x <- exprConst(pos: at,
            type: a.type, value: a.const)
    else if o is Var and not o.global:
        x <- localOf(b, o)
    else if o is ConstParam:
        x <- exprGlossConstParam(pos: at,
            parameter: o.type,
            isBool: o.isBool)
    else:
        x <- exprGlobal(object: o.symbol)
    c <- a.implicit
    if c is ToSeq:
        x <- as(b, at, a.type, x, c.list)
        return callInstance("Gloss_seqOf",
            [c.elem], at, [x])
    return as(b, at, a.type, x, t)
```

The simple case is the loop at the end of `arguments`:

1. An argument without a name goes to the parameter at its place, converted to its type.
2. For a parameter without one, the arguments with names are asked, then its default.
3. The last parameter of a function with a rest gets all that is left. Without a spread the values are given one by one, and the back end makes the list. With one spread list and nothing else that list is handed over, without a copy, and the call is marked. If there are both, a new list is made.

The other branch is for tuples. A call that spreads both a tuple and a list is refused by the checker, so here each spread is a tuple. A call with several results as the only argument is [handed on](statements.md#declarations-and-assignments), `f(two())`. A spread tuple gives one argument for each of its elements. The type of the rest's elements stands in the list of types as often as they need it.

The arguments come out in the order of the parameters. If names have changed the order, and it matters, [each has a variable by now](hoisting.md#the-order-of-evaluation).

{{check bodies-written}}
| Program | The body of `f` |
| --- | --- |
| `fn f(xs: List<int>) int { return sumOf(1, ...xs) + sumOf(1, 2, 3); }` | `return (sumOf(1, ...xs) + sumOf(1, 2, 3));` |
| `fn f(xs: List<int>) int { return sumOf(1, 2, ...xs); }` | `return sumOf(1, ...append(List<int>{2}, ...xs));` |
| `fn f(p: Point) int { var q = p; return q.move(1) + p.sum(); }` | `var q = p; return (&q.move(1) + p.sum());` |
| `fn f(n: int) int { return n \|> add(1, _); }` | `return add(1, n, next());` |
| `fn f() string { return "a".doubled(); }` | `return glossExt_doubled_0_0("a");` |

## Defaults

```pseudo | The default value d of a parameter or a field, at the place `at` of the call.
defaultOf(b, d, t, at):
    if d is Zero: return zero(t, at)
    if d is Imported:
        if d.const /= none:
            x <- exprConst(pos: at,
                type: d.type,
                value: d.const)
        else:
            x <- callTo(d.symbol, at, [])
        return as(b, at, d.type, x, t)
    v <- d.value
    if not needsHoist(b, v):
        return conv(b, v, t)
    return atOnce(b, v, [t])

atOnce(b, v, ts):
    f <- writer(v.pos, ts, b)
    for t in ts: addLocal(f, none)
    outer <- begin(f)
    returnValue(f, v)
    body <- Body(stmts: finish(f, outer),
        end: v.end)
    return exprCall(callee: closure(b, f,
        v.pos, "fn()" + given(ts), body),
        pos: v.pos, args: [],
        spread: false,
        rtype: none)

given(ts):
    if len(ts) = 1:
        return " " + ts[0].text
    return " ["
        + join([t.text for t in ts],
        ", ") + "]"
```

A default is worked out at each call that leaves the argument out, by the caller. From another package its tree is not there. That package offers a function for it, or the value if it is a constant: `Imported`.

A default can itself need statements, as `ask(1) ?? 2` does. They cannot go before the statement of the call, because they stand elsewhere in the source and the arguments before it would come too late. `atOnce` puts them into a function that is called where it stands. That function has a local without a name for its result, like every function, and this counts.

## Making values

```pseudo | Variants, conversions, zero values and structs.
variantCall(b, c, i):
    v <- c.type.under.variants[i]
    types <- [f.type for f in v.fields]
    if c.node.several or any(a.spread
            for a in c.args):
        values <- inOrder(b, c, types,
            true)
    else:
        values <- []
        for k in indexes(types):
            a <- argumentAt(c.args, k)
            if a = none:
                append none to values
            else:
                append argument(b, c.pos,
                    a,
                    types[k]) to values
    return variantValue(b, c.type, i,
        c.pos,
        values)

made(b, e):
    t <- typeOf(b, e)
    if t.under is Struct
            and not e.converts:
        return construct(b, e, t)
    if t.under is Chan:
        return exprMake(pos: e.pos,
            type: t,
            typePos: e.pos,
            sizes: [argument(b, e.pos, a,
                basic("int"))
                for a in e.args],
                    rtype: t)
    if e.args /= []:
        return convert(b, e.args[0].value,
            t,
            false)
    d <- e.default
    if d is Variant:
        return variantValue(b, t, d.index,
            e.pos, [])
    if d is Imported and d.const /= none:
        return exprConst(pos: e.pos,
            type: t,
            value: d.const)
    if d is Imported:
        return callTo(d.symbol, e.pos, [])
    return zero(t, e.pos)

construct(b, e, t):
    if any(a.spread for a in e.args):
        return spreadLit(b, e.pos, t,
            e.args)
    fs <- t.under.fields
    parts <- []
    byField <- len(e.args) /= len(fs)
        or any(a.label /= none
            for a in e.args)
    for i in indexes(fs):
        f <- fs[i]
        a <- argumentAt(e.args, i)
        k <- none
        if byField: k <- i
        if a /= none:
            append Part(pos: a.pos,
                field: k,
                value: argument(b, a.pos,
                    a,
                    f.type)) to parts
        else if f.default /= none:
            append Part(pos: e.pos,
                field: k,
                value: defaultOf(b,
                    f.default, f.type,
                    e.pos)) to parts
    return exprCompLit(pos: e.pos,
        type: t,
        parts: parts)
```

`T()` without arguments gives the default of `T`: that of an enum can be one of its variants, and that of another package's type is a function there. A struct gets its parts in the order of the fields, by number if one is left out. A field that has neither argument nor default is left to the zero.

```pseudo | A struct from others, More(...b, c: true). The last one that has a field gives it.
spreadLit(b, pos, t, xs):
    fs <- t.under.fields
    from <- [giver(b, xs, i, fs[i])
        for i in indexes(fs)]
    sources <- []
    for x in xs:
        if x.spread: y <- expr(b, x.value)
        else:
            y <- argument(b, pos, x,
                fs[x.to].type)
        at <- pos
        if x.value /= none:
            at <- x.value.pos
        append Source(pos: at, x: y)
            to sources
    taken <- []
    for i in indexes(fs):
        f <- fs[i]
        g <- from[i]
        if g = none and f.default /= none:
            append Source(pos: pos,
                x: defaultOf(b, f.default,
                    f.type, pos))
                        to sources
            g <- Given(source:
                len(sources) - 1,
                field: none)
        if g /= none:
            append taking(i, f, g)
                to taken
    return exprGlossSpreadLit(pos: pos,
        type: t, sources: sources,
        fields: taken)

giver(b, xs, i, f):
    out <- none
    for j in indexes(xs):
        x <- xs[j]
        if x.spread:
            g <- fieldNamed(
                typeOf(b, x.value),
                f.name)
            if g /= none:
                out <- Given(source: j,
                    field: g)
        else if x.to = i:
            out <- Given(source: j,
                field: none)
    return out

fieldNamed(t, name):
    if t.under is Pointer:
        t <- t.under.elem
    return first(f for f in t.under.fields
        if f.name = name)

taking(i, f, g):
    name <- none
    from <- none
    to <- none
    if g.field /= none:
        name <- g.field.selector
        if g.field.type /= f.type:
            from <- g.field.type
            to <- f.type
    return Taken(field: i,
        source: g.source,
        name: name, from: from, to: to)
```

`exprGlossSpreadLit` first works out all sources in the order in which they are written, then takes the fields from them. Defaults are sources behind the others. The checker has made sure that each field without a default has a giver.

```bodies-written | Base has a and b, More has c besides. The second source is the constant.
fn f(b: Base) More { return More(...b, c: false); }
```

## Built-in functions

```pseudo | Functions that the back end or the prelude knows. described is the type whose descriptor the back end needs.
builtin(b, e):
    name <- e.builtin
    xs <- [a.value for a in e.args]
    result <- typeOf(b, e)
    if name = "new":
        if xs[0].mode = "TypeExpr":
            return exprNew(pos: e.pos,
                x: none,
                type: typeOf(b, xs[0]))
        return exprNew(pos: e.pos,
            x: expr(b, xs[0]), type: none)
    if name = "make":
        rtype <- result
        if result.under is Slice:
            rtype <- result.under.elem
        return exprMake(pos: e.pos,
            type: result,
            typePos: xs[0].pos,
            sizes: [conv(b, x,
                basic("int"))
                for x in xs[1:]],
            rtype: rtype)
    if name in ["clone", "matches"]:
        t <- typeOf(b, xs[0])
        if isUntyped(t) and len(xs) = 2:
            t <- typeOf(b, xs[1])
        t <- default(t)
        if e.asAny: t <- basic("any")
        f <- "Gloss_cmp"
        if name = "clone":
            f <- "Gloss_clone"
        return callInstance(f, [t], e.pos,
            [conv(b, x, t) for x in xs])
    dots <- any(a.spread for a in e.args)
    if name = "append" and dots
            and len(xs) > 2:
        return appended(b, e.pos, result,
            result.core.elem, xs[0],
            runs(e.args[1:]))
    out <- []
    for i in indexes(xs):
        append conv(b, xs[i],
            wanted(b, name,
            i, xs, result, dots)) to out
    return exprCall(callee: exprGlobal(
        object: e.symbol), pos: e.pos,
        args: out, spread: dots,
        rtype: described(b, name, xs,
            result))

wanted(b, name, i, xs, result, dots):
    if name = "append" and i > 0
            and not dots:
        return result.core.elem
    if name = "panic": return basic("any")
    if name in ["print", "println"]:
        return default(typeOf(b, xs[i]))
    if name = "delete" and i = 1:
        return typeOf(b, xs[0]).core.key
    if name in ["max", "min"]:
        return result
    return none

described(b, name, xs, result):
    if name in ["append", "unsafe.Slice"]:
        return result.core.elem
    if name = "copy":
        return typeOf(b, xs[0]).core.elem
    if name = "delete":
        return typeOf(b, xs[0])
    return none

callTo(name, pos, args):
    return exprCall(
        callee: exprGlobal(object: name),
        pos: pos, args: args,
        spread: false,
        rtype: none)

callInstance(name, types, pos, args):
    return exprCall(callee: Instance(
        pos: pos,
        object: instance(name, types)),
        pos: pos, args: args,
        spread: false,
        rtype: none)

instance(name, types):
    return name + "<" + join([t.text
        for t in types], ", ") + ">"
```

Most of them are a call of a global with the name of the function. The table in `wanted` says which argument is converted to which type; for the others the default type will do. `new`, `make`, `clone` and `matches` have elements or functions of their own.

## Why so

All that is decided here could be decided by the back end, if the unit had the names of parameters and the trees of defaults. But calls are also written into [[export data]], for functions that other packages copy into their own. There, less is better: what is once filled in is the same everywhere, and a package does not have to know which defaults another had.

## Cost

A call with n arguments and p parameters looks for names n times p times at most. Both are small.

## What can wait

The running program has one call of a function, one of a method from another package, and two variants. Next come defaults and names, because the standard library uses them everywhere. `spreadLit`, tuples as arguments and `embeds` can wait long.

## How to test your own

Give a function three parameters with defaults that print, and call it with each set of arguments, by place and by name, in each order. The output says who was worked out when, and what arrived. Do the same with receivers: a value, a pointer, an element of a list, a field, the result of a call, for `self` and for `&self`, and look at the variable afterwards. A method that changed a copy shows only there.
