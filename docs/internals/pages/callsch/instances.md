title: Constraints and instances
tab: Instances of functions
chapter: 2.12
place: 2
need: Required. A first version can leave out the check of constraints: it only refuses programs.
search: What the Gloss checker does once the type arguments of a call are known: checking them against the constraints, noting the instance, a generic function used as a value where a function type is expected, and type arguments that are written, id<int>. With the pseudocode.

`most<string>("a", "b")` has its type argument, but `most` compares its arguments with `>` and allows only `~int`, `~i64` and `~f64`. Whether the type arguments are allowed is asked after they are known, wherever they came from.

## The constraints

```pseudo | Whether the types args may stand for the parameters ps. given is what was filled in before. It stops at the first message.
verify(at, ps, args, given):
    for i from 0 to len(args) - 1:
        if args[i] = basic(UntypedNil):
            error(at, "nil says nothing",
                ps[i].name)
            return none
    all <- Subst(params: ps[:len(args)],
        args: args)
    if given /= none:
        all <- Subst(
            params: given.params
                + all.params,
            args: given.args + all.args)
        ds <- given.params
        for i from 0 to len(ds) - 1:
            p <- ds[i]
            if any(limits(p.constraint, q)
                    for q in ps)
                    and not meets(at, p,
                        given.args[i],
                        ps, all):
                return none
    for i from 0 to len(args) - 1:
        if not meets(at, ps[i], args[i],
                ps, all):
            return none

meets(at, p, a, ps, all):
    if a = basic(Invalid)
            or any(q /= p
                and unknown(q, all)
                and limits(p.constraint,
                    q) for q in ps):
        return true
    why <- satisfies(default(a),
        apply(all, p.constraint))
    if why = ok: return true
    error(at, "constraint", why, p.name)
    return false

unknown(q, all):
    a <- apply(all, q)
    return a = q or a = basic(Invalid)
```

[[`satisfies` => 2.5]] says whether one type is allowed by one constraint. The constraint may mention other parameters, as `S ~List<E>` does, so the arguments are put into it first. If one that it mentions has no argument yet, nothing is said: for `first<List<int>>` alone `E` is open, and the call will ask again.

{{check callsch-says}}
| In a function | What the checker says |
| --- | --- |
| `_ = most("a", "b");` | `string does not satisfy interface { ~int \| ~i64 \| ~f64 } (T's constraint)` |
| `_ = key(xs);` | `List<int> is not comparable (K's constraint)` |
| `_ = key(any1);` | `T does not satisfy comparable: it may be a type without == (K's constraint)` |

A [[constant parameter => 2.4]] allows every constant here, for its argument has been compared with its type before. The same message at the same place is given once: `error` leaves out a "constraint" that is the last message, as it does with ["nil of no type"](../operands/modes.md#literals).

`instanceAt(e, args)` notes the type arguments at the node. This is all that a later stage gets: which function it is stands at the name, and which instance stands here. For [[types that grow without end => 2.8]] the checker also keeps, for each argument that is made of the type parameters around, which parameter it goes to.

## A generic function as a value

`each(xs, same<int>)` gives a function by its name and type argument. `use(size)` leaves the argument out. Here no arguments of a call can tell, but the expected type can: `use` wants an `fn(List<int>) int`.

```pseudo | A generic function comes to a place of the type t, a function type. The first is what 2.10's fit calls.
ofGeneric(x, t, at, place):
    y <- asInstance(x, t, at)
    why <- assignable(y.type, t)
    if y.mode /= Invalid and why /= ok:
        error(at, "in a place", why,
            place)

asInstance(x, t, at):
    s <- x.type
    m <- []
    unify(s, under(t), m)
    fromConstraints(s.tparams, s.given, m)
    p <- first(p for p in s.tparams
        if found(m, p) = none)
    if p /= none:
        return error(at,
            "cannot infer, type", p.name,
            t)
    args <- filled(s, m)
    n <- inner(at)
    instanceAt(n, earlier(n, x) + args)
    verify(at, s.tparams, args, s.given)
    y <- value(instance(s, args))
    note(at, y)
    note(n, y)
    return y with object: x.object

earlier(n, x):
    f <- x.object
    if f is Func and len(f.sig.tparams)
            > len(x.type.tparams):
        return instanceOf(n)[
            :len(f.sig.tparams)
            - len(x.type.tparams)]
    return []
```

The two signatures are matched as types. The instance is noted at the name itself, [inside of parentheses](calls.md#what-stands-before-the-parentheses), and has all type arguments. Some may have been noted there [when they were written](#type-arguments-that-are-written), as in `each<int>`, and a static method of a generic type has the type's arguments before its own. `earlier` gives as many of them as the function has type parameters more than the operand.

{{check callsch-says}}
| In a function | What the checker says |
| --- | --- |
| `use(size);` | accepted |
| `val z: fn(int) int = same; _ = z;` | accepted |
| `val z: fn(int) string = same; _ = z;` | `cannot use value of type fn(x: int) int as fn(int) string value in declaration` |
| `_ = each(xs, same);` | `cannot infer U from the arguments: write the type arguments` |

The last row is a limit. While the type arguments of `each` are being found, `same` is skipped, since its own type parameters say nothing. `U` could only come from it. With a result that is expected, `val z: List<int> = each(xs, same)`, all is known. It holds for a pipeline too: `xs |> each(same)`.

## Type arguments that are written

```pseudo | id<int>, with or without a call around it. called says that a call is around it.
instantiated(e, called):
    chain <- false
    before <- []
    b <- e
    if e is TypeExpr:
        x <- function(functionAt(e))
    else:
        b <- e.base
        x <- check(b, none, called
            and b is FieldExpr)
        if x.type is Signature:
            before <- earlier(inner(b), x)
        if chainedIn(b):
            t <- inOption(x.type)
            if t /= none:
                x <- value(t)
                chain <- true
    if x.mode = BuiltinMode: return x
    s <- x.type
    args <- argsAt(e)
    if x.mode = TypeExpr:
        return ofNamedType(e, s, args)
    if x.mode = Invalid
            or noOperand(x, b):
        return invalid()
    if s is not Signature
            or s.tparams = []:
        return error(e, "not generic", s)
    if len(args) > len(s.tparams):
        return error(e,
            "too many type arguments",
            len(args), len(s.tparams))
    if args = []:
        return error(e,
            "no type arguments", e)
    instanceAt(e, before + args)
    verify(e, s.tparams, args, s.given)
    r <- instance(s, args)
    p <- first(p for p in r.tparams
        if not reachable(p, s))
    if p /= none:
        return error(e,
            "cannot infer, left out",
            p.name)
    if chain: r <- optionOf(r)
    y <- value(r)
    return y with object: x.object

reachable(p, s):
    return any(names(v.typ, p) for v
            in s.params + s.results)
        or any(q /= p and any(names(t, p)
                for t
                in members(q.constraint))
            for q in s.tparams)

ofNamedType(e, t, args):
    if args = []:
        return error(e,
            "no type arguments", e)
    instanceAt(e, args)
    if shrunk and (t is Basic
            or TypeParam or t is Named
            and t.tparams = []):
        return error(e,
            "not a generic type", e.base)
    n <- len(t.tparams)
    if len(args) /= n:
        return error(e,
            "other type arguments",
            t.name,
            several(n, "type argument"),
            len(args))
    return typeOperand(instance(t, args))
```

Fewer arguments than parameters may be written. The others stay type parameters of the result, for a call to find: `both<int>(1, "a")`. One that no parameter, no result and no constraint mentions could never be found, and is reported here.

`argsAt(e)` gives the types between `<` and `>`, and for a [[constant parameter => 2.4]] the constant. A `_` at the end stands for those that are left out, `sum<int, _>(xs)`. `chain` is for `x?.m<int>(...)`: the method's type is taken out of its `Option`, and put back. For a `TypeExpr` the function is the one that its path names, `functionAt(e)`. A type whose name has a small letter gets here too, and is a type and no value.

{{check callsch-says}}
| In a function | What the checker says |
| --- | --- |
| `_ = same<int, int>(1);` | `2 type arguments for 1 type parameters` |
| `_ = same<>(1);` | `same<> gives no type arguments: write them, or leave out the <>` |
| `_ = home<int>();` | `fn() is not generic` |
| `_ = int<string>(1);` | `int is not a generic type: it takes no type arguments` |
| `_ = near?.mix<int>(1, x => x);` | accepted |

## Two calls worked through

The running program calls no generic function, so these two calls are from the examples. First `each(xs, x => 1)`, where a `List<f64>` is expected:

{{check callsch-learned expected=List<f64>}}
| Step in `each(xs, x => 1)` | The parameter's type | Matched with | Found |
| --- | --- | --- | --- |
| 1: the argument `xs` | `List<T>` | `List<int>` | `T` is `int` |
| 3: the expected type | `List<U>` | `List<f64>` | `U` is `f64` |

1. `placed` gives two triples, `xs` with `List<T>` and the arrow function with `fn(T) U`.
2. `wanted` gets `U` = `f64` from the result type. The type of `xs` is no bare parameter, so this helps nobody.
3. `peek(xs, none)` is `List<int>`. `unify` goes into the list and adds `T` = `int` to `m`.
4. Both constraints are `any` and say nothing. The expected type adds `U` = `f64`. `late` is empty.
5. The arrow function is not blind, as `T` is known. It is checked against `fn(int) f64`. The 1 is a constant that an `f64` can hold, so the arrow function's type is `fn(x: int) f64`. Matching it finds nothing new.
6. `T` and `U` are both found. `instanceAt` notes `int, f64` at the call, and the signature becomes `fn(xs: List<int>, f: fn(int) f64) List<f64>`.
7. `inOrder` looks at `xs` with `List<int>` expected, compares the operand of the arrow function, which `done` has, with `fn(int) f64`, and the result is a `List<f64>`.

The second is one call in another, `Some(Some(1))`, where a `??int` is expected, that is, an `Option<Option<int>>`:

{{check callsch-learned expected=??int}}
| Step in `Some(Some(1))` | The parameter's type | Matched with | Found |
| --- | --- | --- | --- |
| 1: the argument `Some(1)`, peeked at with `Option<int>` | `T` | `Option<int>` | `T` is `Option<int>` |

The parameter of `Some` is a bare `T`. `wanted` says that it is an `Option<int>`, so the inner call is peeked at with this type, and gives it. Without an expected type the inner 1 would still be an `int`, by step 4 of the inner call. With `??u8` expected only this way makes it a `u8`.

## Why so

The constraint is checked last, and takes no part in finding. `most("a", "b")` finds `string` and then refuses it. If the constraint had a say, the message would be that nothing fits, and not which type is wrong and why.
