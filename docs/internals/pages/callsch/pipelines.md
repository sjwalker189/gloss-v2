title: Pipelines
tab: Checking pipelines
chapter: 2.12
place: 3
need: Optional. No part of the compiler or of std needs a pipeline.
search: How the Gloss checker treats x |> f(a): where the value goes, the placeholder _, type arguments, a conversion in a pipeline, and the messages. With the pseudocode.

`3 |> double |> clamp(0, _, 5)` is `clamp(0, double(3), 5)`. The value on the left becomes the first argument, or goes where a `_` stands. The parser makes a `BinaryExpr` with the operator `|>` and two sides, and knows nothing of calls. So `clamp(0, _, 5)` is a call in the tree that is not one: its `_` means nothing by itself.

A pipeline into a function has to do all that a call does. So there is no second set of rules for it here: this page makes the record `Call` that [the first page of 2.11](calls.md) and [inference](inference.md) work on.

```pseudo | lhs |> rhs. to is what the value goes into, more the arguments that are written.
piping(e, hint):
    x <- valued(e.lhs, none)
    r <- e.rhs
    to <- r
    more <- []
    if r is CallExpr:
        to <- r.callee
        more <- r.args
        n <- placeholder(to)
        if n /= none:
            standFor(n, x)
            return expr(r, hint)
    as <- withPiped(e.lhs, x, more)
    f <- check(to, hint, true)
    if x.mode = Invalid:
        lookAll(as)
        return x
    if f.mode = TypeExpr:
        if more /= []:
            lookAll(as)
            return error(r,
                "piped into a type", to)
        return intoType(e, x, f.type)
    if f.mode = BuiltinMode:
        lookAll(as)
        return error(r, "piped, builtin",
            to)
    if shrunk and isVariant(to):
        lookAll(as)
        return error(to,
            "variant as function", to)
    bad <- first(a for a in more
        if a.label /= none
        or a.value is SpreadExpr)
    if bad /= none:
        lookAll(as)
        return error(bad,
            "piped, in order")
    return calling(Call(node: e, at: r,
        callee: to, args: as), f, hint)

placeholder(c):
    if c is InstantiateExpr:
        return placeholder(c.base)
    if c is FieldExpr and c.base
            is NameExpr
            and code(c.base) = "_":
        return c.base
    return none

withPiped(v, x, more):
    p <- Arg(label: none, value: v,
        known: x)
    as <- []
    hole <- false
    for a in more:
        if code(a) = "_" and not hole:
            append p to as
            hole <- true
        else:
            append a to as
    if hole: return as
    return [p] + as
```

There are three forms:

| Right side | It means | Who does it |
| --- | --- | --- |
| `f`, `f(a)`, `f(a, _)`, `v.m(a)`, `v?.m(a)` | `f(x)`, `f(x, a)`, `f(a, x)`, `v.m(x, a)`, `v?.m(x, a)` | [`calling`](calls.md#what-stands-before-the-parentheses), as for a call |
| `_.map(f)`, `_.map<int>(f)`, `_?.left()` | `x.map(f)`, `x.map<int>(f)`, `x?.left()` | the right side is checked as the call that it is. `standFor` keeps the operand of `x` for this `_`, and `piped(e)` [finds it](../operands/modes.md#names) |
| `f64`, `Meters` | `f64(x)` | `intoType` |

**Into a function**, a pipeline is a call, and is checked by the same steps. `withPiped` makes the list of its arguments: those that are written, and `x` as an argument of its own, in front or in the place of the first `_`. A second `_` stays a name, and `_` alone is no value. What is in the list as `x` is never looked at again, not even by `lookAll`. `calling` then asks everything that it asks of a call: whether the function is opaque or foreign, whether it has defaults, what its type arguments are, and whether each argument fits.

Five things are different, and this list is complete:

1. **`x` is looked at once, before `f`, and with nothing expected.** Whoever reads from left to right has a value before knowing where it goes. The operand stands in the argument's field `known`, and inference and `give` take it from there. So `[] |> f` is refused, for an empty list needs to know its type, and so is `same |> use` with a generic function on the left. An untyped constant is still open: in `val z: f64 = 1 |> same` the 1 speaks after the expected type, as in `same(1)`, and `T` is `f64`. A list like `[1]` has its type already: `val z: List<any> = [1] |> same` is refused, though `same([1])` is not. The program does it in the same order: `x() |> f(a(), _)` calls `x` before `a`.
2. **`x` is one value.** If `pair()` returns two, `add(pair())` is a call with two arguments, and `pair() |> add` has one too few.
3. **The other arguments are written in order.** Names and spreads, in front or behind, are refused, since nobody could see at a glance where `x` goes.
4. **A wrong number of arguments gets a message of its own**, which counts `x` and says so. Then nothing is compared, and the pipeline is invalid.
5. **If `x` is wrong, the pipeline is invalid.** Its message has been given, and the rest is looked at for mistakes of its own only.

```pseudo | Whether the call c that a pipeline makes has too many or too few arguments. It gives the message.
miscounted(c, s):
    have <- len(c.args)
    n <- len(s.params)
    how <- "too many"
    if have < needed(s):
        how <- "not enough"
        n <- needed(s)
    else if have <= n or s.variadic:
        return false
    for k from 0 to have - 1:
        look(c.args[k], paramAt(s, k))
    error(c.at, "piped, arity", how,
        c.callee, have, n)
    return true
```

Even a name of several functions, `fn of = { ofInt, ofText }`, can stand on the right: the one is taken that the call would take.

`give` has said for `x` that its place is "pipeline", so that the message does not speak of an argument that nobody sees in the brackets. The type arguments are noted at the node of the pipeline, not at the call on its right side, for that is no call: it has an argument too few.

{{check callsch-says}}
| In a function | What the checker says |
| --- | --- |
| `_ = 3 \|> add(1);` | accepted |
| `_ = 3 \|> add(1, _);` | accepted |
| `_ = 3 \|> add;` | `not enough arguments in pipeline into add: have 1 with the value piped, want 2` |
| `_ = pair() \|> add;` | `not enough arguments in pipeline into add: have 1 with the value piped, want 2` |
| `_ = 3 \|> add(b: 1);` | `a pipeline's other arguments are written in order, without labels or spreads: write the call out, f(x, ...)` |
| `_ = 3 \|> sum(...xs);` | `a pipeline's other arguments are written in order, without labels or spreads: write the call out, f(x, ...)` |
| `_ = xs \|> each(x => fmt.sprint(x));` | accepted |
| `_ = [] \|> size;` | `cannot infer type of empty list` |
| `_ = 3 \|> len;` | `cannot pipe into len, which is no function value: write len(...) out` |
| `_ = 1.0 \|> Shape.Circle;` | `Shape.Circle is a variant with values, not a function: write Shape.Circle(...), or x => Shape.Circle(x) for a function that makes one` |
| `_ = 3 \|> n;` | `cannot pipe into int: not a function` |

{{check callsch-infers}}
| Call | Expected | Type arguments | Which step decides |
| --- | --- | --- | --- |
| `xs \|> each(f)` | nothing | `int, int` | 1, by `xs` and by `f` |
| `1 \|> same` | nothing | `int` | 4 |
| `w \|> most(1)` | nothing | `i64` | 1, by `w` |

## Into a type

```pseudo | x |> T, a conversion.
intoType(e, x, t):
    r <- e.rhs
    m <- []
    if t is Alias and t.tparams /= []:
        what <- everyOne(t)
        if what /= none:
            return error(r,
                "no pipe to it", t.name,
                what)
        if t = universe("Array").typ:
            return error(r,
                "no pipe to an array")
        return error(r,
            "piped, type arguments",
            t.name)
    if openArgs(t):
        unify(under(t), under(x.type), m)
        if any(found(m, p) = none
                for p in t.tparams):
            return error(r,
                "piped, type arguments",
                t.name)
        args <- filled(t, m)
        verify(r, t.tparams, args, none)
        t <- instance(t, args)
    y <- default(x.type)
    if not identical(y, t):
        p <- opaqueIn(y)
        if p /= none
                and not asItIs(t, y):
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

This is the conversion [`T(x)`](converting.md#which-types-convert), and never a construction: `5 |> Point` is refused, and so is `5 |> Single` for a struct of one field. `openArgs`, `everyOne`, `converts` and `convertedTo` are those of `T(x)`. A `rawptr` is refused on both sides, since what needs an `unsafe` block is to be seen as a call. `x` has been looked at already, so a constant gets its default type before the types are compared, and the constant itself is compared with `T` after that. The node gets the full type, `Row<int>` for `xs |> Row`, and no type arguments are noted beside it.

{{check callsch-says}}
| In a function | What the checker says |
| --- | --- |
| `_ = 300 \|> u8;` | `cannot convert 300 to u8: overflows u8` |
| `_ = word \|> int;` | `cannot convert word (string) to int in pipeline` |
| `_ = n \|> f64(3);` | `a pipeline into a type converts the value piped, and takes no other: write f64(...) out` |

## Why so

The parser could write `f(x, a)` into the tree in place of the pipeline, and this page would not be needed. It would have to know that `T` in `x |> T` is a type, which it cannot. And each message would show a call that the author has not written. But a pipeline can make the record that a call makes, and be checked by the same procedures. The reference implementation had a second copy of the matching and of the inference instead, and this copy did not know all that the first one knew. A constant that was too large went through, a foreign function needed no `unsafe` block, and defaults before a variadic parameter did not count. Two copies of one rule are two rules after a while.
