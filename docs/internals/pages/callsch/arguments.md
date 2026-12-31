title: Matching arguments with parameters
tab: Matching arguments
chapter: 2.11
place: 2
need: Required. A first version needs arguments in order. Names, defaults and `...` can come later, one by one.
search: How the Gloss checker matches the arguments of a call with the parameters of the function: in order, by name, with default values and a variadic parameter, a list or a tuple spread with ..., and the results of another call. With the pseudocode, all counts and the messages.

```gloss-part
fn greet(name: string, greeting: string = "hello", times: int = 1) string
fn sum(base: int, rest: ...int) int

greet("a")                    // in order; two defaults
greet(times: 3, name: "a")    // by name, in any order
sum(1, 2, 3)                  // 2 and 3 are for rest
sum(1, 2, ...xs)              // and so are the elements of xs
sum(...pair())                // one tuple gives two arguments
```

Each argument needs the parameter that it is for, since the parameter's type is what [is expected](../operands/modes.md#down-and-up) of the argument. And each parameter needs an argument or a default. In the plain case the third argument belongs to the third parameter. The other forms move the count: a tuple stands for several arguments, and a variadic parameter takes many.

What comes in is [the record `Call`](calls.md#what-stands-before-the-parentheses) of a call or a pipeline, and a signature: `params` with their names, types and `hasDefault`, `results`, and `variadic`, which says that the last parameter is a `...T`. Its type is then a list of `T`.

## The order of the questions

```pseudo | A call c of a function with the signature s.
arguments(c, s, hint):
    named <- any(a.label /= none
        for a in c.args)
    if named and any(a.label = none
            for a in c.args):
        lookAll(c.args)
        return error(c.at,
            "by name and in order")
    done <- []
    if s.tparams /= []:
        g <- inferred(c, s, hint)
        if g = none: return invalid()
        s <- g[0]
        done <- g[1]
    if named: return byName(c, s, done)
    ts <- resultsOf(c, s)
    if ts /= none:
        return ofSeveral(c, s, ts)
    if any(spreads(a.value)
            for a in c.args):
        return spreadOut(c, s, done)
    if c.node is BinaryExpr
            and miscounted(c, s):
        return invalid()
    return inOrder(c, s, done)
```

Names and places do not mix. `f(1, b: 2)` is refused as a whole, and its arguments are looked at with nothing expected. `miscounted` is [for pipelines](pipelines.md): they count their arguments before they look at them.

If the function has type parameters, [`inferred`](inference.md) finds their arguments first, and gives the signature with these filled in. Some arrow functions have been looked at by then. `done` has a pair for each, the node of the argument and its operand. They are not looked at twice, for each time their bodies would give the same messages again. But they are compared with their parameters like all others.

`...xs` before a value is a spread. The older form `xs...` is still read, for a list that is the last argument. Both are a `SpreadExpr`; `isBehind` says that the dots come after the value.

```pseudo | Which argument is a spread, and whether the last one has its dots behind.
spreads(v):
    return v is SpreadExpr
        and not v.isBehind

dots(as):
    v <- as[len(as) - 1].value
    return v is SpreadExpr
        and v.isBehind
```

## In order

```pseudo | The type for argument k, counted from 0. And the plain case.
paramAt(s, k):
    n <- len(s.params)
    if s.variadic and k >= n - 1:
        return under(
            s.params[n - 1].typ).elem
    if k < n: return s.params[k].typ
    return none

inOrder(c, s, done):
    as <- c.args
    n <- len(s.params)
    to <- code(c.callee)
    for k from 0 to len(as) - 1:
        t <- paramAt(s, k)
        rest <- k = len(as) - 1
            and s.variadic
            and k >= n - 1
        if rest and dots(as):
            t <- s.params[n - 1].typ
        if t /= none and not rest
                and as[k].value
                is SpreadExpr:
            noDots(as[k])
        else if t /= none:
            give(as[k], t,
                "argument to " + to, done)
        else:
            error(as[k],
                "too many arguments", n)
            look(as[k], none)
    last <- len(s.params) - 1
    for k from len(as) to last:
        byDefault(c, s.params[k])
    if len(as) < needed(s):
        error(c.at, "too few arguments",
            to, len(as), needed(s))
    return resultOf(s)

needed(s):
    n <- len(s.params)
    if s.variadic: n <- n - 1
    while n > 0
            and mayMiss(s.params[n - 1]):
        n <- n - 1
    return n

mayMiss(p):
    u <- under(p.typ)
    return p.hasDefault or u is Struct
        and u.fields = []

byDefault(c, p):
    if p.zeroDefault and noZero(p.typ):
        error(c.at, "nothing left out",
            p.name, noValue(p.typ))
```

For `sum`, `paramAt` gives `int` for `k` = 0 by the first parameter, and `int` for every other `k` as the element of the list `rest`. `xs...` is for the list itself, and makes no sense in any other place.

`needed` counts how many arguments there have to be. Parameters with a default are left out from the end backwards, up to the first that has none. So is a parameter of an empty struct type, and with it `void`: `Ok()` for a `Result<void, E>` needs no value. The variadic parameter is never needed.

A generic function may have a default that is the zero value of a type parameter, `fn given<T>(x: T, y: T = T())`, and `zeroDefault` marks such a parameter. Its type is known at the call. If that has no zero value, `byDefault` refuses the call that relies on it.

```pseudo | One argument a for a parameter of the type t. place is for the message: "argument to greet".
give(a, t, place, done):
    v <- a.value
    if v = none:
        o <- findName(a.label)
        if o = none:
            error(a.label, "undefined",
                a.label)
        else:
            fit(meant(o), t, a, place)
        return none
    x <- a.known
    if x /= none: place <- "pipeline"
    if x = none:
        x <- first(q[1] for q in done
            if q[0] = v)
        if x = none: x <- valued(v, t)
        else if saidAlready(v, x, t):
            return none
    if x.type is Signature
            and x.type.tparams /= []
            and under(t) is Signature:
        x <- asInstance(x, t, v)
    fit(x, t, v, place)

saidAlready(v, x, t):
    if tooMany(v, t): return false
    if under(t) is Signature:
        return x.type.results = []
            and under(t).results /= []
            and not valueless(inner(v))
    return any(p.typ = basic(Invalid)
        for p in x.type.params)
```

`:n` is short for `n: n`. The parser gives such an argument a label and no value, and [the name's object](../operands/modes.md#names) is what is given. A generic function as an argument becomes [an instance](instances.md#a-generic-function-as-a-value). A value that has been looked at already is taken as it is: what a pipeline has on its left, and an arrow function in `done`. `saidAlready` keeps the comparison from giving a second message about such an arrow function. If its body was wrong, its type has no result though one is expected. That is so for `x => home()` too, whose body is right and gives no value. `valueless` tells the two apart, and here the comparison speaks. It speaks too if the arrow function [has more parameters](../operands/fitting.md) than it is passed values: the `x` of `x => x` is of no type then, and nothing has said why. If no function was expected, it has a parameter without a type, and [that has been reported](inference.md#arrow-functions).

{{check callsch-says}}
| In a function | What the checker says |
| --- | --- |
| `_ = add(1);` | `not enough arguments in call to add: have 1, want 2` |
| `_ = add(1, 2, 3);` | `too many arguments in call: want 2` |
| `_ = greet();` | `not enough arguments in call to greet: have 0, want 1` |
| `_ = sum();` | `not enough arguments in call to sum: have 0, want 1` |
| `_ = sum(1, xs...);` | accepted |
| `_ = add(xs..., 1);` | `xs... is for a variadic parameter, whose values the list has: here it has no meaning` |
| `_ = f("a");` | `cannot use "a" (untyped string constant) as int value in argument to f` |
| `nothing();` | accepted |

## By name

```pseudo | The arguments by the names of the parameters.
byName(c, s, done):
    f <- code(c.callee)
    last <- len(s.params) - 1
    if last >= 0 and all(p.name = ""
            for p in s.params)
            and len(s.results) = 1
            and ofEnum(s.results[0].typ):
        error(c.at,
            "elements have no names",
            s.results[0].typ)
        lookAll(c.args)
        return resultOf(s)
    seen <- []
    unknown <- false
    for a in c.args:
        n <- code(a.label)
        i <- placeOf(s, n)
        if n in seen:
            error(a, "given twice", n)
            look(a, none)
        else if i = none:
            error(a, "no such parameter",
                f, n)
            unknown <- true
            look(a, none)
        else if s.variadic and i = last:
            error(a, "variadic by name",
                n)
            look(a, none)
        else:
            give(a, s.params[i].typ,
                "argument to " + f, done)
        append n to seen
    for i from 0 to last:
        p <- s.params[i]
        if not unknown
                and p.name not in seen
                and not p.hasDefault
                and not (s.variadic
                    and i = last):
            error(c.at,
                "missing argument",
                p.name, f)
        else if not unknown
                and p.name not in seen:
            byDefault(c, p)
    return resultOf(s)

placeOf(s, n):
    for i from 0 to len(s.params) - 1:
        if s.params[i].name = n: return i
    return none

ofEnum(t):
    u <- under(t)
    if u is Pointer: u <- under(u.elem)
    return u is Enum
```

A name that is unknown is one mistake and not two. `add(a: 1, c: 2)` says that there is no `c`, and `unknown` keeps it from saying that `b` is missing.

A name is compared to the letter. A variadic parameter cannot be named, for `rest: 1` would not say whether 1 is the list or an element. The parameters of a function type, and those of a variant such as `Move(int, int)`, have no name at all. For a variant this has its own message.

{{check callsch-says}}
| In a function | What the checker says |
| --- | --- |
| `_ = add(b: 1, a: 2);` | accepted |
| `_ = add(:n, b: 1);` | `add has no parameter named n` |
| `_ = add(a: 1, a: 2);` | `duplicate argument a` `missing argument b in call to add` |
| `_ = add(a: 1, c: 2);` | `add has no parameter named c` |
| `_ = greet(times: 3, name: "a");` | accepted |
| `_ = sum(base: 1);` | accepted |
| `_ = sum(base: 1, rest: 2);` | `cannot label the variadic argument rest` |
| `_ = f(a: 1);` | `f has no parameter named a` |

## The results of a call

`add(pair())` is allowed, where `pair` returns `(int, int)`. The two results are the two arguments. `add(1 |> twice)` is the same, for [a pipeline](pipelines.md) is a call. It is so only if the call is the one argument and the function takes several: it has more than one parameter, or a variadic one. So `fmt.println(pair())` writes two values.

A function with a variadic parameter alone could also take the tuple as one argument. It does so if its elements are tuples, so that `pairs.push(pair())` adds one, and if the tuple is the one result of a generic function. `fmt.println(best.unwrap((0, 0)))` writes a pair in parentheses, for the `T` of `unwrap` is a pair here. `givesSeveral(v)` tells the two sorts of call apart.

```pseudo | The types that a call gives as arguments, or none. And what is checked of them.
resultsOf(c, s):
    if len(c.args) /= 1
            or len(s.params) < 2
            and not s.variadic:
        return none
    v <- c.args[0].value
    if v is not CallExpr
            and not isPipe(v)
            or c.args[0].known /= none:
        return none
    t <- peek(v, none)
    if t is not Tuple: return none
    if len(s.params) = 1
            and (under(paramAt(s, 0))
                is Tuple
            or not givesSeveral(v)):
        return none
    return t.elems

isPipe(v):
    return v is BinaryExpr
        and v.op = "|>"

ofSeveral(c, s, ts):
    v <- c.args[0].value
    valued(v, none)
    n <- len(s.params)
    if len(ts) > n and not s.variadic:
        error(c.at,
            "too many arguments", n)
        return resultOf(s)
    if len(ts) < n - 1 or len(ts) < n
            and not s.variadic:
        error(c.at, "too few values",
            len(ts), n)
        return resultOf(s)
    for k from 0 to len(ts) - 1:
        element(v, ts[k], s, k)
    return resultOf(s)
```

`peek(v, none)` looks at the argument with `valued`'s rules and leaves nothing behind: [it is explained with inference](inference.md#peeking). It is needed here because `f(g())` with one result of `g` is a plain call with one argument.

[`element`](#spreads) compares each type with its parameter. These types come out of a function, so no constant is among them, and `assignable` is enough. No conversion is noted, since there is no node for each value. So a list does not become an `Iterator` here. No default fills in for a result that is missing, either.

## Spreads

```pseudo | Arguments of which some are spreads. k is the place that the next value is for.
spreadOut(c, s, done):
    n <- len(s.params)
    k <- 0
    tuples <- false
    lists <- false
    for a in c.args:
        v <- a.value
        if spreads(v):
            x <- valued(v, none)
            u <- under(x.type)
            if u is Tuple:
                tuples <- true
                for t in u.elems:
                    element(v, t, s, k)
                    k <- k + 1
            else:
                if s.variadic
                        and k >= n - 1:
                    lists <- true
                    p <- s.params[n - 1]
                    fit(x, p.typ, v,
                        "argument")
                else if x.mode /= Invalid:
                    error(v, "spread too "
                        + "early", v)
                k <- k + 1
        else:
            t <- paramAt(s, k)
            if t /= none:
                give(a, t, "argument",
                    done)
            else:
                look(a, none)
                error(a,
                    "too many arguments",
                    n)
            k <- k + 1
    if tuples:
        counted(c, s, k, lists)
    return resultOf(s)

element(v, t, s, k):
    p <- paramAt(s, k)
    if p = none:
        error(v, "too many values")
    else:
        why <- assignable(t, p)
        if why /= ok:
            error(v, "in a place", why,
                "argument")
        else if under(t) is Union
                and under(p) is Union
                and not identical(t, p):
            error(v, "union widened",
                local(t), local(p))

counted(c, s, k, lists):
    n <- len(s.params)
    if s.variadic: n <- n - 1
    if lists:
        error(c.at, "tuple and list")
    else if k < n:
        if s.params[k].hasDefault:
            error(c.at,
                "default and tuple",
                k, n, s.params[k].name)
        else:
            error(c.at, "too few values",
                k, n)
```

The kind of a spread is seen from its type. The elements of a tuple take one place each. A list has no length that the compiler knows, so it can only go where any number is allowed: into the variadic parameter, among other values if need be.

Three things that would make sense are refused. The later stage that writes the call has no code for them, and the messages say what to write instead:

- a tuple and a list in one call,
- a default for a parameter that the tuple does not reach,
- a value of a union for a parameter of a larger one, `int | string` for `int | string | bool`. An argument with an expression of its own may be that.

{{check callsch-says}}
| In a function | What the checker says |
| --- | --- |
| `_ = add(...t);` | accepted |
| `_ = add(1, ...t);` | `too many arguments in call` |
| `_ = sum(1, 2, ...xs, 3);` | accepted |
| `_ = sum(...xs);` | `cannot spread ...xs here: a list spreads only into a variadic parameter's values` |
| `_ = sum(...t, ...xs);` | `a call spreads a tuple's elements or a list's, and this spreads both: take the tuple apart first (val a, b = t)` |
| `_ = greet(...("a", "b"));` | `not enough arguments in call: have 2, want 3 (times's default isn't used with a spread tuple: give it a value)` |

## Why so

Matching could be done in one pass over the arguments, with one list of places that all forms fill. The reference implementation has a branch for each form instead, and so has the pseudocode, for the messages of the forms differ. The danger is in what one branch knows and another does not: the count of a tuple's elements, or which parameter a name means. If you write your own, make the list of pairs of argument and parameter type first, for all forms, as [`placed`](inference.md#pairs-of-arguments-and-parameters) does it for inference, and then check each pair.

The arguments are checked from left to right, and each once. The cost is one step for each argument, and by name one for each pair of argument and parameter, which are few.
