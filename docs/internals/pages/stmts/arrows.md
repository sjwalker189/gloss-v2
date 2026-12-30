title: return, and functions without a name
tab: Returns and arrow functions
chapter: 2.13
place: 4
need: Required.
search: How the Gloss checker compares the values of a return with the results of the function, and how an arrow function gets the types of its parameters from the place where it stands and its result from its body, with void, several results, tails, and pseudocode.

```stmts-steps | Two arrow functions. The first gets the type of `x` from the parameter of `map`, and its result from its body. The second has everything written.
val a = xs.map(x => x * 2).collect(); val b = (y: int) => { return y > 0; }; _ = (a, b);
```

`x => x * 2` does not say what `x` is, nor what comes back. The place where it stands says the first: `map` of a `List<int>` wants a function of an `int`. The body says the second. A declared function says both itself, and then a `return` only has to agree.

## return

```pseudo | return v, w. at is the node for a message about all of them.
returned(vs, at):
    fn <- here.fn
    if fn.infer: returnedFirst(vs, at)
    else if fn.generator:
        if vs /= []:
            error(at, "ends generator")
        for v in vs: expr(v, none)
    else if len(vs) = 1
            and len(fn.results) > 1:
        asTuple(vs[0], fn.results, at)
    else:
        for i from 0 to len(vs) - 1:
            if i < len(fn.results):
                t <- fn.results[i]
                fit(valued(vs[i], t), t,
                    vs[i],
                    "return statement")
            else:
                error(vs[i],
                    "too many results",
                    text(len(
                        fn.results)))
                expr(vs[i], none)
        n <- len(fn.results)
        if vs /= [] and len(vs) < n:
            error(at, "too few results",
                text(len(vs)), text(n))
        if vs = [] and n > 0
                and not fn.named
                and not fn.optional:
            error(at, "no result",
                text(n))

asTuple(v, ts, at):
    t <- Tuple(elems: ts)
    if v is TupleExpr and
            len(v.elements) = len(ts):
        for i from 0 to len(ts) - 1:
            e <- v.elements[i]
            fit(valued(e, ts[i]),
                ts[i], e,
                "return statement")
        note(v, value(t))
        return none
    x <- valued(v, t)
    if x.type is Tuple
            and len(x.type.elems)
                = len(ts):
        for i from 0 to len(ts) - 1:
            why <- assignable(
                x.type.elems[i], ts[i])
            if why /= ok:
                error(v, "one result", v,
                    x.type, t,
                    text(i + 1), why)
                return none
    else if x.mode /= Invalid:
        error(at, "too few results",
            text(1), text(len(ts)))
```

`return (a, b)` and `return a, b` are the same, and `return f()` may hand on all results of `f`. A function with named results may say only `return`. The names hold what is returned.

In a generator `return` ends the values, and has none.

## Finding the result

An arrow function may stand where nobody wants a certain result: `val f = (c: bool) => { ... }`. Then the first `return` decides, and all others have to agree with it.

```pseudo | return in a function whose result is not known yet.
returnedFirst(vs, at):
    fn <- here.fn
    if vs = []:
        if fn.found /= none and not
                isVoid(fn.found):
            error(at, "no result",
                text(1))
        fn.bare <- true
        return none
    x <- valued(vs[0], fn.found)
    if fn.found /= none:
        fit(x, fn.found, vs[0],
            "return statement")
    else:
        if fn.bare and x.mode
                /= Invalid:
            error(vs[0], "result after")
        fn.found <- noNil(settled(x,
            vs[0]), vs[0])
    for v in vs[1:]:
        valued(v, fn.found)
        error(v, "one result only")
```

"First" is meant in the order of the text. `return 1` before `return 2.5` makes an `int` function and an error, and the other way round both are an `f64`. The last expression of the body is [a tail](values.md#the-value-of-a-tail), and counts as a `return` at its place.

## The type of an arrow function

```pseudo | The type of e, where hint is expected or none. setAside and takeBack are about what tests have shown.
arrow(e, hint):
    alone <- here.fn = none
    if alone: begin(e)
    w <- none
    if hint /= none
            and under(hint) is
                Signature:
        w <- under(hint)
    m <- setAside(e)
    ps <- paramsOf(e, w)
    enter()
    for p in ps: bring(p)
    if e.block = none:
        rs <- ofExpression(e, w)
    else: rs <- ofBody(e, w)
    leave()
    takeBack(m)
    if alone: finish(e)
    return value(signature(e, ps, rs,
        w))

paramsOf(e, w):
    ps <- []
    for i from 0 to len(e.params) - 1:
        p <- e.params[i]
        t <- basic(Invalid)
        if p.defaultValue /= none:
            error(p.defaultValue,
                "default in an arrow")
        if p.typ /= none:
            t <- typeOf(p.typ)
        else if w = none:
            error(p, "arrow parameter")
        else if i < len(w.params):
            t <- w.params[i].typ
        if p.isVariadic:
            if i < len(e.params) - 1:
                error(p,
                    "variadic not last")
            t <- Slice(elem: t)
        append parameter(e, i, t) to ps
    if w /= none:
        for v in w.params[
                min(len(ps),
                    len(w.params)):]:
            append unnamed1(v) to ps
    return ps
```

`parameter(e, i, t)` is the variable for number `i`, with the type `t`. `unnamed1(v)` is one without a name and with the type of `v`: an arrow function may leave out parameters at the end, and has them all the same, so that its type is the one that is wanted. `signature` puts all together. The result takes any number of arguments if the last parameter is `...T`, or if the wanted function does and has as many parameters.

```pseudo | The results of x => v. known(w) are the results that are wanted, or none if they are not all known yet.
ofExpression(e, w):
    v <- e.value
    ts <- known(w)
    h <- none
    if ts /= none and len(ts) = 1:
        h <- ts[0]
    if ts /= none and len(ts) > 1:
        h <- Tuple(elems: ts)
    outer <- here.fn
    here.fn <- functionOf1(ts, w)
    if ts = [] and v is MatchExpr:
        x <- matched(v, none, false)
        note(v, x)
    else: x <- worth(v, h)
    here.fn <- outer
    if x.mode = Invalid or ts = []:
        return []
    if x.mode = NoValue:
        if mayBeVoid(w): return [void]
        return []
    if ts /= none and len(ts) = 1:
        fit(x, ts[0], v,
            "arrow function result")
        return ts
    if x.type is Tuple and (ts /= none
            or v is CallExpr
            and not (w /= none and
                len(w.results) = 1)):
        return severalOf(x, v, ts)
    return [noNil(settled(x, v), v)]

severalOf(x, v, ts):
    es <- x.type.elems
    if ts = none
            or len(ts) /= len(es):
        return es
    for i from 0 to len(es) - 1:
        why <- assignable(es[i], ts[i])
        if why /= ok:
            error(v, "in arrow", why)
            return ts
    return ts

known(w):
    if w = none or any(open(r.typ)
            for r in w.results):
        return none
    return [r.typ for r in w.results]

functionOf1(ts, w):
    return Function(results: ts ?? [],
        infer: ts = none, found: none,
        bare: false,
        named: w /= none
            and w.results /= []
            and w.results[0].name
                /= "",
        generator: false,
        optional: ts /= none
            and len(ts) = 1
            and isVoid(ts[0]))

mayBeVoid(w):
    return w /= none
        and len(w.results) = 1
        and (isVoid(w.results[0].typ)
            or open(w.results[0].typ))
```

```pseudo | The results of x => { ... }.
ofBody(e, w):
    b <- e.block
    ts <- known(w)
    fn <- functionOf1(ts, w)
    fn.generator <- yields(b)
        and ts /= none
    t <- none
    if fn.infer or ts /= []:
        t <- tail("function", none,
            not fn.infer
                and not fn.optional)
        t.ret <- true
    if fn.generator: t <- none
    within(b, fn, t)
    over <- not fn.generator
        and (t = none
            or tailOf(b) = none)
        and not ends(b)
    if not fn.infer:
        if over and ts /= []
                and not fn.optional:
            error(closing(b),
                "missing return")
        return ts
    if fn.found = none:
        if mayBeVoid(w): return [void]
        return []
    if not isVoid(fn.found):
        if t /= none: report(t)
        if over:
            error(closing(b),
                "missing return")
    return [fn.found]
```

In `xs.forEach(x => match x { ... })` nobody wants a result. Such a `match` is looked at like one that [stands alone](values.md#a-match), and its arms may give a value or none.

`worth` looks at a value of which it is not yet known whether it is one:

```pseudo | Like valued, but a call without a value is no mistake here.
worth(e, hint):
    x <- expr(e, hint)
    if x.mode = TypeExpr:
        return error(e, "type as value",
            x.type)
    if x.mode in
            [PkgMode, BuiltinMode]:
        noOperand(x, e)
        return invalid()
    return x
```

`open(t)` says that a type parameter in `t` is [[still to be found => 2.12]]. In `xs.map(x => x > 1)` the wanted function is `fn(int) U`, and `U` is open: so `known` gives `none`, the result comes from the body, and the inference learns that `U` is `bool`.

`isVoid` is true for `void` and for every struct without fields that has no name. `void` is a type with one value, which takes no room. So `fn() void` has a result, and still nobody has to write it. An arrow function that ends without a value is one of `void` where a `void` is wanted, or where nothing is known: `sync.spawn(() => work())` makes a `Task<void>`.

A type is printed with the names of the parameters, and `void` as [`struct {}`](../types/text.md).

{{check stmts-gives}}
| Expression | Expected | Type |
| --- | --- | --- |
| `(x: int) => x > 1` | nothing | `fn(x: int) bool` |
| `x => x + 1` | `fn(int) int` | `fn(x: int) int` |
| `() => 1` | `fn(int, string) int` | `fn(int, string) int` |
| `(x: int) => save()` | nothing | `fn(x: int)` |
| `() => pair()` | nothing | `fn() (int, string)` |
| `() => (1, "a")` | nothing | `fn() (int, string)` |
| `() => (1, "a")` | `fn() (int, string)` | `fn() (int, string)` |
| `() => save()` | `fn() void` | `fn() struct {}` |
| `() => { save(); }` | nothing | `fn()` |
| `(c: bool) => { if c { return 1; } 2 }` | nothing | `fn(c: bool) int` |
| `(xs: ...int) => len(xs)` | nothing | `fn(xs: ...int) int` |

{{check stmts-says}}
| In a function, or a program | What the checker says |
| --- | --- |
| `val f = x => x; _ = f;` | `cannot infer the type of the arrow function's parameter: write it` |
| `val f = () => { if c { return 1; } return "a"; }; _ = f;` | `cannot use "a" (untyped string constant) as int value in return statement` |
| `val f = () => { if c { return 1; } }; _ = f;` | `missing return` |
| `val f = () => { if c { return; } return 5; }; _ = f;` | `too many return values: a return before this one has none` |
| `val f = () => { if c { return 5; } return; }; _ = f;` | `not enough return values: want 1` |
| `val f = () => { if c { return; } 5 }; _ = f;` | `too many return values: 5 ends the body without a ;, and a return before it has no value` |
| `val f = () => { return 1, 2; }; _ = f;` | `too many return values: want 1 (a function of several results says so: fn(...) (A, B) { ... })` |
| `val f: fn() int = () => "a"; _ = f;` | `cannot use "a" (untyped string constant) as int value in arrow function result` |
| `val f: fn() int = () => { save(); }; _ = f;` | `missing return` |
| `val f = (x: int = 1) => x; _ = f;` | `only the parameters of a declared function can have default values` |
| `fn f() (int, string) { return 1; }` | `not enough return values: have 1, want 2` |
| `fn f() (int, string) { return pair(); } fn pair() (int, int) { (1, 2) }` | `cannot use pair() (value of type (int, int)) as (int, string) value in return statement: result 2: cannot use value of type int as string value` |
| `fn f() int { return; }` | `not enough return values: want 1` |
| `fn f() { return 1; }` | `too many return values: want 0` |
| `fn f() (n: int) { n = 3; return; }` | accepted |

## The older form

`fn(x: int) int { ... }` in an expression is a node `FnLit`, an older form that the parser still takes. All of its types are written. Its body is a list of statements without a tail, so `fn(x: int) int { x }` says "x is not used":

```pseudo | fn(a: T) R { ... } as an expression.
older(e):
    alone <- here.fn = none
    if alone: begin(e)
    s <- headOf(e)
    fn <- functionOf1([r.typ
        for r in s.results], s)
    fn.generator <- yields(e.body)
    m <- setAside(e)
    enter()
    for v in s.params + s.results:
        bring(v)
    within(e.body, fn, none)
    if s.results /= []
            and not fn.generator
            and not ends(e.body):
        error(closing(e.body),
            "missing return")
    leave()
    takeBack(m)
    if alone: finish(e)
    return value(s)
```

`headOf` makes the signature from [[the types that are written => 2.7]].

## What the compiler does wrongly

{{check stmts-faults}}
| Program | What the compiler says | What is right |
| --- | --- | --- |
| `fn main() { val f = fn(x: int) int { if x > 0 { return 1; } }; _ = f; }` | accepted | `missing return` |
| `fn main() { val f: fn() Iterator<int> = () => { yield 1; }; _ = f; }` | `missing return` | accepted |
| `var f = () => { val z = 1; };` | accepted | `declared and not used: z` |

The first is accepted by the checker only: the back end stops with an internal error. In the second the message for a `yield` in an arrow function gives an advice that does not help, for the compiler does not see that the function is a generator. And of an arrow function that stands outside of every function, the names are never asked about at the end, and [neither are the variables without a value](assigned.md#what-the-compiler-does-wrongly).

## What can wait

A first version can do without arrow functions altogether: the running program has none. `asTuple` is needed once functions have two results.
