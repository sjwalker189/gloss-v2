title: Pipelines
tab: Pipelines
chapter: 2.12
place: 3
need: Optional. No part of the compiler or of std needs a pipeline.
search: How the Gloss checker treats x |> f(a): where the value goes, the placeholder _, type arguments, a conversion in a pipeline, and the messages. With the pseudocode.

`3 |> double |> clamp(0, _, 5)` is `clamp(0, double(3), 5)`. The value on the left becomes the first argument, or goes where a `_` stands. The parser makes a `BinaryExpr` with the operator `|>` and two sides, and knows nothing of calls. So `clamp(0, _, 5)` is a call in the tree that is not one: it has an argument too few, and a `_` that means nothing by itself.

```pseudo | lhs |> rhs. c is what the value goes into, more the arguments that are written.
piping(e, hint):
    x <- valued(e.lhs, none)
    r <- e.rhs
    if x.mode = Invalid:
        expr(r, none)
        return x
    c <- r
    more <- []
    if r is CallExpr:
        c <- r.callee
        more <- r.args
        n <- placeholder(c)
        if n /= none:
            standFor(n, x)
            return expr(r, hint)
    f <- check(c, none,
        c is InstantiateExpr
        or c is FieldExpr
        and c.base /= none)
    if f.mode = TypeExpr:
        return intoType(e, x, c, f.type,
            more)
    s <- under(f.type)
    if f.mode = Invalid:
        return f
    if f.mode = BuiltinMode:
        return error(r, "piped, builtin",
            c)
    if s is not Signature:
        return error(r, "piped, no "
            + "function", f.type)
    if shrunk and isVariant(c):
        return error(c,
            "variant as function", c)
    if not declared(c, f):
        s <- withoutDefaults(s)
    return intoFunction(e, x, s, c, more,
        hint)

placeholder(c):
    if c is InstantiateExpr:
        return placeholder(c.base)
    if c is FieldExpr and c.base
            is NameExpr
            and code(c.base) = "_":
        return c.base
    return none
```

There are three forms:

| Right side | It means | Who does it |
| --- | --- | --- |
| `_.map(f)`, `_.map<int>(f)` | `x.map(f)` | the right side is checked as the call that it is. `standFor` keeps the operand of `x` for this `_`, and `piped(e)` [finds it](../operands/modes.md#names) |
| `f`, `f(a)`, `v.m(a)` | `f(x)`, `f(x, a)`, `v.m(x, a)` | `intoFunction` |
| `f64`, `Meters` | `f64(x)` | `intoType` |

## Into a function

```pseudo | The value x goes into a function with the signature s.
intoFunction(e, x, s, c, more, hint):
    r <- e.rhs
    vs <- []
    hole <- false
    bad <- first(a for a in more
        if a.label /= none
        or spreads(a.value))
    if bad /= none:
        for a in more: look(a)
        return error(bad,
            "piped, in order")
    for a in more:
        if code(a) = "_" and not hole:
            append e.lhs to vs
            hole <- true
        else:
            append a.value to vs
    if not hole: vs <- [e.lhs] + vs
    if s.tparams /= []
            and s.params /= []:
        s <- pipedInstance(e, s, vs, hint)
        if s = none: return invalid()
    n <- len(s.params)
    how <- "enough"
    if len(vs) > n and not s.variadic:
        how <- "too many"
    if len(vs) < leastPiped(s):
        how <- "not enough"
        n <- leastPiped(s)
    if how /= "enough":
        for v in vs:
            if v /= e.lhs: expr(v, none)
        return error(r, "piped, arity",
            how, c, len(vs), n)
    for k from 0 to len(vs) - 1:
        t <- paramAt(s, k)
        if vs[k] = e.lhs:
            fitPiped(x, t, e.lhs)
        else:
            y <- valued(vs[k], t)
            if y.type is Signature
                    and y.type.tparams
                        /= []
                    and under(t)
                    is Signature:
                y <- asInstance(y, t,
                    vs[k])
            fit(y, t, vs[k], "argument")
    return resultOf(s)

leastPiped(s):
    n <- len(s.params)
    if s.variadic: return n - 1
    while n > 0
            and s.params[n - 1].hasDefault:
        n <- n - 1
    return n

fitPiped(x, t, at):
    i <- iterated(t)
    if i /= none
            and under(x.type) is Slice
            and identical(i,
                under(x.type).elem):
        convert(at, ToSeq, x.type, t)
        return none
    why <- assignable(x.type, t)
    if why = ok or wholeFraction(x)
            and kindIn(t, integers()):
        holds(x, t, at, "pipeline")
    else:
        error(at, "in a place", why,
            "pipeline")
```

`vs` is the list of values in the order of the parameters, with the left side in its place. From here on it goes as with [arguments in order](arguments.md#in-order), with messages of its own. Names and spreads are not allowed, since nobody could see at a glance where the value goes. `x` has been looked at already, with nothing expected, and is not looked at again; so `[] |> f` does not work, for an empty list needs to know its type.

```pseudo | Type arguments, found as for a call.
pipedInstance(e, s, vs, hint):
    m <- []
    ps <- []
    for k from 0 to len(vs) - 1:
        t <- paramAt(s, k)
        if t /= none:
            q <- [vs[k], t, none]
            append q to ps
    learnAll(s, ps, m, hint)
    done <- arrows(s, ps, m)
    p <- first(p for p in s.tparams
        if found(m, p) = none)
    if p /= none:
        for v in vs:
            if v /= e.lhs
                    and v not in done
                    and v is not ArrowFn:
                expr(v, none)
        error(e.rhs,
            "cannot infer, piped", p.name)
        return none
    args <- known(s, m)
    instanceAt(e, args)
    verify(e, s.tparams, args, s.given)
    return instance(s, args)
```

The instance is noted at the node of the pipeline, not at the call on its right side, for there is no such call.

{{check callsch-says}}
| In a function | What the checker says |
| --- | --- |
| `_ = 3 \|> add(1);` | accepted |
| `_ = 3 \|> add;` | `not enough arguments in pipeline into add: have 1 with the value piped, want 2` |
| `_ = 3 \|> add(b: 1);` | `a pipeline's other arguments are written in order, without labels or spreads: write the call out, f(x, ...)` |
| `_ = "a" \|> add(1);` | `cannot use untyped string constant as int value in pipeline` |
| `_ = xs \|> each(x => fmt.sprint(x));` | accepted |
| `_ = 3 \|> len;` | `cannot pipe into len, which is no function value: write len(...) out` |
| `_ = 1.0 \|> Shape.Circle;` | `Shape.Circle is a variant with values, not a function: write Shape.Circle(...), or x => Shape.Circle(x) for a function that makes one` |
| `_ = 3 \|> n;` | `cannot pipe into int: not a function` |

## Into a type

```pseudo | x |> T, a conversion.
intoType(e, x, c, t, more):
    r <- e.rhs
    if more /= [] and shrunk:
        for a in more: look(a)
        return error(r,
            "piped into a type", c)
    m <- []
    if openArgs(t):
        unify(under(t), under(x.type), m)
        if any(found(m, p) = none
                for p in t.tparams):
            return error(r,
                "piped, type arguments",
                t.name)
        args <- known(t, m)
        verify(r, t.tparams, args, none)
        return value(instance(t, args))
    if t is Alias and t.tparams /= []:
        what <- "list"
        if t.name = "Map": what <- "map"
        if t.name = "Array":
            return error(r,
                "no pipe to an array")
        error(r, "no pipe to it", t.name,
            what)
        unify(t.rhs, under(x.type), m)
        return value(instance(t,
            known(t, m)))
    y <- default(x.type)
    if not shrunk: return value(t)
    if not identical(y, t):
        p <- opaqueIn(y)
        if p /= none:
            return error(r,
                "opaque converted",
                closed(y, p), t)
        p <- opaqueIn(t)
        if p /= none:
            return error(r, "into opaque",
                closed(t, p))
    if not converts(y, t) or raw(y)
            or raw(t):
        return error(r,
            "piped, cannot convert",
            e.lhs, y, t)
    return convertedTo(x, t, r)
```

It takes what [`T(x)`](converting.md) takes, but for `rawptr`: what needs an `unsafe` block is to be seen as a call. A constant on the left gets its default type before the types are compared, and the constant itself is compared with `T` after that.

{{check callsch-says}}
| In a function | What the checker says |
| --- | --- |
| `_ = 300 \|> u8;` | `cannot convert 300 to u8: overflows u8` |
| `_ = word \|> int;` | `cannot convert word (string) to int in pipeline` |
| `_ = n \|> f64(3);` | `a pipeline into a type converts the value piped, and takes no other: write f64(...) out` |

## Why so

The parser could write `f(x, a)` into the tree in place of the pipeline, and this page would not be needed. It would have to know that `T` in `x |> T` is a type, which it cannot. And each message would show a call that the author has not written. The reference implementation pays for the choice with a second copy of the matching, and [nine of its faults](testing.md#what-the-compiler-does-wrongly) are in this copy alone: a constant that is too large goes through, for one. The pseudocode shares `learnAll` and `arrows` with the call, and your version should.
