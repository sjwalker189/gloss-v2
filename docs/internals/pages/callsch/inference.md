title: Type inference
tab: Type inference
chapter: 2.12
place: 1
need: Required. The prelude's methods are generic functions, and nearly every program calls one without type arguments.
search: How the Gloss checker finds the type arguments that a generic call leaves out: peeking at arguments, the order in which the expected result, the arguments, constraints, untyped constants and arrow functions speak, and unify, which matches two types. With the pseudocode and calls worked through step by step.

{{check callsch-learned}}
| Step in `each(xs, x => fmt.sprint(x))` | The parameter's type | Matched with | Found |
| --- | --- | --- | --- |
| the argument `xs` | `List<T>` | `List<int>` | `T` is `int` |
| the arrow function, expected to be `fn(int) U` | `fn(T) U` | `fn(x: int) string` | `U` is `string` |

`each` is declared as `fn each<T, U any>(xs: List<T>, f: fn(T) U) List<U>`. The call says neither `T` nor `U`. The first argument gives `T`. Now the type of `x` is known, so the body of the arrow function can be checked, and its result is `U`. In the other order it would not work, for nobody could say what `x` is.

So **[[type inference]]** is a matter of order. Each piece of a call can say something about the [[type parameters => 2.4]], and the first that speaks is believed. This page has the order and the matching. [The next](instances.md) has what comes after: the constraints, and generic functions that are not called.

What comes in is a call and a signature with type parameters. What goes out is the signature with types in their place, and a note at the call of the [[instance]] that is meant. The later stages [[make the code of the instance => 3.21]] from this note.

## The order

```pseudo | The type arguments of the call c of a function with the signature s. It gives the signature without type parameters and the arrow functions that have been looked at, or none after a message.
inferred(c, s, hint):
    m <- []
    ps <- placed(c, s)
    learnAll(s, ps, m, hint)
    done <- arrows(c, s, ps, m)
    if done = none:
        for a in c.args:
            if inner(a.value)
                    is not ArrowFn:
                look(a, none)
        return none
    p <- first(p for p in s.tparams
        if found(m, p) = none
        and any(names(q.typ, p)
            for q in s.params))
    why <- "cannot infer, arguments"
    if p = none and not any(q[1]
            = basic(UntypedNil)
            for q in m):
        p <- first(p for p in s.tparams
            if found(m, p) = none)
        why <- "cannot infer"
    if p /= none:
        error(c.at, why, p.name)
        for a in c.args:
            v <- a.value
            if v = none
                    or a.known /= none:
                look(a, none)
            else if not any(q[0] = v
                    for q in done)
                    and inner(v)
                    is not ArrowFn:
                expr(v, first(q[1]
                    for q in ps
                    if q[0] = v))
        return none
    args <- filled(s, m)
    if any(names(t, basic(Invalid))
            for t in args):
        for a in c.args:
            if not any(q[0] = a.value
                    for q in done):
                look(a, none)
        return none
    instanceAt(c.node, args)
    verify(c.node, s.tparams, args,
        s.given)
    if any(t = basic(UntypedNil)
            for t in args):
        return none
    return [instance(s, args), done]

filled(s, m):
    return [found(m, p) ?? p
        for p in s.tparams]

found(m, p):
    return first(q[1] for q in m
        if q[0] = p)
```

The examples call these functions. `xs` is a `List<int>`, `n` an `int`, `w` an `i64` and `f` a `fn(int) int`.

```gloss-part
fn same<T any>(x: T) T
fn most<T ~int | ~i64 | ~f64>(a: T, b: T) T
fn both<A, B any>(a: A, b: B) (A, B)
fn all<T any>(xs: ...T) List<T>
fn each<T, U any>(xs: List<T>, f: fn(T) U) List<U>
fn first<S ~List<E>, E any>(s: S) E
fn size<S ~List<E>, E any>(s: S) int
fn zero<T any>() ?T
fn back<A, B any>(a: A) ?B
fn key<K comparable>(k: K) int
fn blank<T any>(f: fn(T) int)
fn use(f: fn(List<int>) int)
```

`m` is a list of pairs, a type parameter and the type that is found for it. It is empty at first. A pair is only ever added, and never changed. The pieces speak in this order:

1. The arguments from left to right, but for arrow functions and those that are only literals.
2. The constraints of the parameters that are found by now.
3. The type that is expected of the call.
4. The arguments that are only literals, with their default types.
5. The constraints again, if step 4 had anything to say.
6. The arrow functions, from left to right. What one gives is known to the next.

{{check callsch-infers}}
| Call | Expected | Type arguments | Which step decides |
| --- | --- | --- | --- |
| `most(1, w)` | nothing | `i64` | 1, by `w`. The 1 waits for step 4, and `T` is known then |
| `most(1, 2.5)` | nothing | `int` | 4, by the 1. Then 2.5 is no `int`, and the call is refused |
| `same(1)` | `f64` | `f64` | 3 |
| `same(n)` | `f64` | `int` | 1. The call gives an `int`, which is no `f64` |
| `first(xs)` | nothing | `List<int>, int` | 2: `S ~List<E>` gives `E` |
| `each([1, 2], f)` | nothing | `int, int` | 1 and 4 |
| `each(xs, x => 1)` | `List<f64>` | `int, f64` | 3, so the arrow function has to give an `f64` |

If a parameter is not found, the type arguments have to be written, and the call is an error. There are two messages. If the type of some parameter mentions it, an argument could have told. Otherwise nothing in the call could. One case is left to [`verify`](instances.md): an untyped `nil` that was the only word on a parameter gives a message of its own there. And if a type argument has a part that is wrong, as in `same([unknown])`, one of the arguments was wrong. They are looked at for its message, and the call gives nothing.

## Pairs of arguments and parameters

```pseudo | A triple for each piece: the argument or none, the parameter's type, and the piece's type if it is known already.
placed(c, s):
    ps <- []
    k <- 0
    ts <- resultsOf(c, s)
    if ts /= none:
        fromTuple(ts, s, k, ps)
        return ps
    for a in c.args:
        t <- paramOf(c, s, a, k)
        v <- a.value
        k <- k + 1
        if spreads(v):
            u <- peek(v, none)
            if u /= none
                    and under(u) is Tuple:
                ts <- under(u).elems
                fromTuple(ts, s, k - 1,
                    ps)
                k <- k - 1 + len(ts)
            else if u /= none
                    and s.variadic:
                n <- len(s.params)
                q <- [none,
                    s.params[n - 1].typ,
                    u]
                append q to ps
        else if t /= none:
            q <- [v, t, typeOfArg(a)]
            append q to ps
    return ps

typeOfArg(a):
    if a.known /= none:
        return a.known.type
    if a.value /= none: return none
    o <- findName(a.label)
    if o = none: return basic(Invalid)
    return meant(o).type

fromTuple(ts, s, k, ps):
    for t in ts:
        p <- paramAt(s, k)
        if p /= none:
            q <- [none, p, t]
            append q to ps
        k <- k + 1

paramOf(c, s, a, k):
    if a.label /= none:
        i <- placeOf(s, code(a.label))
        if i = none: return none
        return s.params[i].typ
    n <- len(s.params)
    if dots(c.args) and s.variadic
            and k >= n - 1
            and k = len(c.args) - 1:
        return s.params[n - 1].typ
    return paramAt(s, k)
```

The arguments can be named, spread, or the results of one call, as [the page on arguments](arguments.md) has them. Here each form becomes the same list. `k` is the place of the next value. A spread tuple gives one triple for each of its elements, and moves `k` by as many. The third part is there if nobody has to look: for the elements of a tuple, for `:n`, and for the value on the left of a pipeline. It is `Invalid` for a name that does not exist.

## Learning

```pseudo | Steps 1 to 5.
learnAll(s, ps, m, hint):
    late <- []
    wanted <- []
    r <- none
    if hint /= none
            and len(s.results) = 1
            and under(hint)
            is not Interface:
        r <- s.results[0].typ
        unify(r, hint, wanted)
    for q in ps:
        if q[2] /= none
                or inner(q[0])
                is not ArrowFn:
            learn(q[0], q[1], q[2],
                wanted, m, late)
    fromConstraints(s.tparams, s.given, m)
    if r /= none: unify(r, hint, m)
    for q in late:
        unify(q[0], default(q[1]), m)
    if late /= []:
        fromConstraints(s.tparams,
            s.given, m)

learn(v, t, x, wanted, m, late):
    sure <- x /= none
    if not sure:
        w <- found(wanted, t)
        if w /= none and under(w)
                is Interface:
            w <- none
        x <- peek(v, w)
    if x = none or x is Signature
            and x.tparams /= []:
        return none
    if untyped(x) or not sure
            and (v is ObjectExpr
            or onlyLiterals(v)):
        append [t, x] to late
    else:
        unify(t, x, m)

onlyLiterals(e):
    if e is Literal or ListExpr:
        return true
    if e is ParenExpr:
        return onlyLiterals(e.inner)
    if e is PrefixExpr:
        return onlyLiterals(e.operand)
    if e is TupleExpr:
        return all(onlyLiterals(v)
            for v in e.elements)
    return false
```

An argument is **peeked** at to know its type. Mostly nothing is expected of it then, since the parameter's type still has holes. There is one exception. If the parameter's type is a type parameter alone, and the expected result says what it is, then the argument is peeked at with this type. In `val z: Result<?int, string> = Ok(None)` the expected type gives `T` as `?int`, and only so does `None` have a type. `wanted` holds what the expected type says. It serves this purpose only, since an argument that has its own type goes before it.

An interface that is expected says nothing. `fmt.println(same(n))` expects an `any` from `same`, and an `any` made of an `int` would be of no use to anyone.

`late` has the literals. In `most(1, w)` the 1 could be any number, and must not make `T` an `int` before `w` is heard. The same goes for an untyped constant whose type is `sure`, one that is given as `:n` or stands on the left of a pipeline. A list literal such as `[1]` is late too, for `Some([1])` may be wanted as an `Option<List<any>>`. That needs a second look at the literal with the type that has been found, and what is `sure` gets none: a list on the left of a pipeline speaks at once. `default` gives an untyped one its type in the end; a list has its type already.

## Peeking

`peek(e, hint)` is `expr(e, hint)`, with everything that it leaves behind taken away again: notes, conversions, instances and messages. It returns the type if the expression is a value, and `none` if it is wrong or no value. The argument is looked at again when its parameter's type is known, and only that time counts.

This has a price. The argument of a generic call may be a generic call. It is peeked at once and then checked. If a peek did all that a check does, then each argument in it would be looked at both times, and with each call inside a call the work would double:

| `same(same(... 1 ...))` | Times that the 1 would be looked at |
| --- | --: |
| 1 call | 2 |
| 2 calls | 4 |
| 10 calls | 1,024 |

But a peek only asks for the type of a call, and that never depends on whether the arguments fit: `resultOf` is all that comes out, right or wrong. So while something is peeked at, `give` and `look` have nothing to do, and an argument is looked at only as far as `learn` and `arrows` ask for it, once. A call inside n others is looked at n times then, and the 1 above 30 times and not a thousand million. Nothing has to be remembered from one peek to the next, so nothing can be out of date. The pseudocode shows none of this, for it changes no answer.

One place still asks twice: `resultsOf` peeks at an argument that is a call, and `learn` peeks at it again. Hand the first answer on if nothing was expected the second time either. And one thing must not be taken away: [the value of a package's variable or constant](../consts/declared.md) is checked once, when somebody first needs its type. If that is during a peek, what was said of it has to stay.

## Arrow functions

```pseudo | Step 6.
arrows(c, s, ps, m):
    done <- []
    for q in ps:
        if inner(q[0]) is ArrowFn
                and q[2] = none:
            if blind(inner(q[0]), q[1],
                    s, m):
                return done
            x <- valued(q[0], apply(Subst(
                params: s.tparams,
                args: filled(s, m)),
                q[1]))
            append [q[0], x] to done
            if surplus(inner(q[0]), q[1],
                    x, m):
                t <- apply(Subst(
                    params: s.tparams,
                    args: filled(s, m)),
                    q[1])
                many <- ofParameters(q[0])
                error(q[0],
                    "cannot use, why",
                    q[0], many, t,
                    "argument to "
                    + code(c.callee),
                    calledWith(t))
                return none
            unify(q[1], x.type, m)
    return done

surplus(v, t, x, m):
    f <- under(t)
    if f is not Signature
            or x.mode = Invalid
            or len(v.params)
                <= len(f.params):
        return false
    if x.type.results /= []:
        unify(t, x.type, m)
    return true

blind(v, t, s, m):
    f <- under(t)
    if f is not Signature: return false
    for i from 0 to len(f.params) - 1:
        if not written(v, i)
                and any(found(m, p) = none
                    and names(f.params[i]
                    .typ, p)
                    for p in s.tparams):
            return true
    return false

written(v, i):
    return any(p.typ /= none
        for p in v.params[i:])
```

An arrow function is not peeked at. It is checked for good, with what is known of its type put in and the unknown parameters left as they are. Parentheses around it change nothing. Its operand goes into `done`, and [`give`](arguments.md#in-order) compares it later. [[2.13]] has the rules for its body. Three of them matter here:

- A parameter without a written type gets that of the expected function type. A type parameter that is still unknown stays in it, and must not come to a parameter that the body uses: that is what `blind` is for.
- If the result type that is expected still has an unknown parameter, the body decides, and a body that gives no value makes the result `void`. That is why `each(xs, x => { save(x); })` is a `List<void>`. If the result is known, the body is compared with it, and the arrow function has this result.
- If no function type is expected, as in `same(x => x)`, a parameter without a written type is an error there: `cannot infer the type of the arrow function's parameter: write it`.

If a parameter of the arrow function has no written type, and the expected one is not known, the function is **blind**. Its body cannot be checked, and the call is stuck there. `written` looks at the parameters from `i` on, because in `(a, b: int) => a` the type after `b` is meant for both. An arrow function may leave out its last parameters, `x => 1` for an `fn(T, U) int`. It says nothing of their types either, so `blind` goes through the parameters that are expected. It may not have more of them than that. Nobody passes a value for the `y` of `each(xs, (x, y) => 1)`, so it has no type, and `surplus` ends the inference there.

{{check callsch-says}}
| In a function | What the checker says |
| --- | --- |
| `_ = all();` | `cannot infer T from the arguments: write the type arguments` |
| `_ = zero();` | `cannot infer T: nothing here says what it is; write the type arguments` |
| `_ = same(nil);` | `nil doesn't say what T is: write the type arguments` |
| `_ = most(1, 2.5);` | `cannot use 2.5 (untyped float constant) as int value in argument to most` |
| `blank((x: int) => 1);` | accepted |

## Matching two types

```pseudo | p is a type with type parameters in it, a the type that it is matched with. What is found goes into m.
unify(p, a, m):
    if p is TypeParam:
        if found(m, p) = none:
            append [p, a] to m
        return none
    q <- coreOf(a)
    if p is Pointer and q is Pointer
            or p is Slice and q is Slice:
        unify(p.elem, q.elem, m)
    if p is Array and q is Array:
        unify(p.elem, q.elem, m)
        if p.lenOf /= none:
            n <- q.lenOf
            if n = none:
                n <- ConstArg(
                    value: q.len,
                    typ: basic(Int))
            unify(p.lenOf, n, m)
    if p is MapType and q is MapType:
        unify(p.key, q.key, m)
        unify(p.elem, q.elem, m)
    if p is Signature and q is Signature:
        pairs([v.typ for v in p.params],
            [v.typ for v in q.params], m)
        pairs([v.typ for v in p.results],
            [v.typ for v in q.results], m)
        if len(p.results) = 1
                and q.results = []:
            unify(p.results[0].typ, void,
                m)
    if p is Tuple and a is Tuple:
        pairs(p.elems, a.elems, m)
    if p is Named:
        ofNamed(p, a, m)

pairs(ps, as, m):
    for i from 0 to len(ps) - 1:
        if i < len(as):
            unify(ps[i], as[i], m)

ofNamed(p, a, m):
    b <- unalias(a)
    if b is Named and (p.origin ?? p)
            = (b.origin ?? b):
        pairs(p.targs, b.targs, m)
    else if isOption(p)
            and under(a) is Pointer:
        unify(p.targs[0], a, m)
    else if iterated(p) /= none
            and not param(a)
            and under(a) is Slice:
        unify(iterated(p),
            under(a).elem, m)
    else if p.targs /= []:
        unify(under(p), under(a), m)
```

`unify` never fails. Where the two types have different forms it finds nothing, and the comparison that comes after, `fit`, has the message. So it needs no way back either.

| Case | For example |
| --- | --- |
| Two instances of one declared type are matched argument by argument | `Box<T>` with `Box<int>` |
| A `?T` takes a pointer | `?T` with `*int`: `T` is `*int`. `?*T` with `*int`: `T` is `int` |
| An `Iterator<T>` takes a list | `Iterator<T>` with `List<int>` |
| Another instance is matched by what is under it | a `Row<T>` that is a `List<T>` with `List<int>` |
| A function without a result gives `void` | `fn() T` with `fn()` |
| The other side is itself a type parameter with one type | `List<T>` with an `L ~List<int>`, by [`coreOf`](../operands/parts.md#an-element) |

Not all forms are there. Nothing is found in a union, an anonymous struct or a channel: for `fn f(x: T | string)` the type argument has to be written.

## Constraints that say something

```pseudo | What the constraints of the parameters ps say. g is what has been filled in before, or none.
fromConstraints(ps, g, m):
    if g /= none:
        for i from 0 to len(g.params) - 1:
            c <- g.params[i].constraint
            if any(limits(c, p)
                    for p in ps):
                fromMember(c, g.args[i],
                    m)
    for p in ps:
        t <- found(m, p)
        if t /= none:
            fromMember(p.constraint, t, m)
```

In `fn first<S ~List<E>, E any>(s: S) E` no argument has the type `E`. But once `S` is known, its constraint has only one type in it, and matching `~List<E>` with it gives `E`. A constraint with several types says nothing.

For `first<List<int>>(xs)` the parameter `S` is gone from the signature before the call is looked at, and only `E` is left. So a signature keeps what was filled in, in its field `given`, a [[substitution => 2.4]], and the constraints there are asked too.

```pseudo | Matching with the one type of a constraint c. t is the argument.
fromMember(c, t, m):
    ms <- members(c)
    if len(ms) /= 1: return none
    if unalias(ms[0]) is Named:
        unify(ms[0], onlyType(t) ?? t, m)
    unify(ms[0], coreOf(t), m)

onlyType(t):
    if not param(t): return none
    c <- unalias(t).constraint
    if c = basic(Invalid) or param(c)
            or under(c)
            is Interface or Union:
        return none
    return c

limits(c, p):
    return names(c, p)
        or any(names(t, p)
            for t in members(c))

names(t, p):
    if t = p: return true
    if t is Pointer, Slice or Chan:
        return names(t.elem, p)
    if t is Array:
        return names(t.elem, p)
            or t.lenOf = p
    if t is MapType:
        return names(t.key, p)
            or names(t.elem, p)
    ts <- []
    if t is Tuple: ts <- t.elems
    if t is Union: ts <- t.members
    if t is Named: ts <- t.targs
    if t is Signature:
        ts <- [v.typ for v
            in t.params + t.results]
    return any(names(u, p) for u in ts)
```

`limits` and `names` ask whether a constraint or a type is made of a given parameter, and `names` is asked for `basic(Invalid)` too. `onlyType` is for the type parameter of the code around, whose constraint is a single declared type: an `I Iterator<int>` that is given for an `S Iterator<T>`.

{{check callsch-learned}}
| Step in `first([1, 2])` | The parameter's type | Matched with | Found |
| --- | --- | --- | --- |
| the literal, after all others | `S` | `List<int>` | `S` is `List<int>` |
| the constraint of `S` | `List<E>` | `List<int>` | `E` is `int` |

## Why so

The usual textbook way is to put a variable for each unknown type, to write down an equation for each use, and to solve them all. It finds more: in `fold([], (a, x) => a + x)` it would go back to the empty list. But one mistake then turns up far from its place, as two types that cannot be one. Here each step takes what is known and never goes back. A reader can follow it with a finger, and the message is about the one argument that did not fit.

The price is that order shows. An arrow function that needs what a later one gives is not helped. The author of a generic function can help: put the parameters that tell the types first.

## What can wait

A first version needs steps 1, 4 and 6 and `unify` for lists, functions and declared types. Without step 3 `None` and `Ok(1)` do not work, so it comes next. The constraints are needed for the prelude's and std's functions on named list types.
