title: Whether a type argument satisfies a constraint
tab: Constraints and type sets
chapter: 2.5
place: 3
need: Required for generic code.
search: What a constraint of a type parameter allows in Gloss: methods, listed types with and without a tilde, comparable, a single type. How a type argument is checked against it, how a type parameter that is given as an argument is checked by the types it may be, how lists of types are cut with one another, and where the checker accepts too much.

{{check relations-answers satisfies}}
| The argument | The constraint | Answer |
| --- | --- | --- |
| `int` | `any` | yes |
| `Meters` | `~int \| ~f64` | yes |
| `Meters` | `int \| f64` | Meters is not one of int \| f64 |
| `string` | `Number` | string does not satisfy Number |
| `Shape` | `HasArea` | yes |
| `Point` | `comparable` | yes |
| `List<int>` | `comparable` | List<int> is not comparable |
| `Point` | `Key` | yes |
| `*Point` | `*Point` | yes |
| `Vector` | `Point` | Vector is not Point |

`fn sum<N ~int | ~f64>(xs: List<N>) N` may add its elements, since every type that `N` may be has `+`. The part after the name `N` is its [[constraint]]. It promises something to the body of the function, and each use of `sum` has to keep the promise: the type that is given for `N` has to **satisfy** the constraint. This page has that check. What the body may do with an `N` is said in [[2.10]], and how the argument is found if the program does not write it, in [[2.12]].

## What a constraint can be

| Written | Record | Satisfied by |
| --- | --- | --- |
| `any`, or nothing | an `Interface` with nothing in it | every type |
| `HasArea` | an `Interface` with methods | the types that [implement it](implements.md) |
| `comparable` | an `Interface` with `comparable` | the types with [`==`](comparable.md) |
| `~int \| ~f64` | an `Interface` with two `terms`, both with `tilde` | `int`, `f64` and all declared types made of them |
| `int \| ~f64` | an `Interface` with two `terms`, one with `tilde` | `int` alone, `f64` and what is made of it |
| `int \| string` | a `Union` | these two |
| `*Point`, `List<T>` | the type itself | this one |

Without a `~` a list of types looks like a union, and is read as one. The parser cannot know that a constraint is meant. With a `~` it can be nothing else, and all its types become terms. An interface may have a list among its methods, `interface Number { ~int | ~f64 }`, and may embed other interfaces. Then all that is written has to hold at once.

The list inside of an interface does not go into the `terms` of that interface. It is read as a type of its own and becomes one of the `embeddeds`. So `Number` has no terms, and one embedded `Interface` that has two. A list without `~` inside of an interface is an embedded `Union`.

A type parameter cannot be a constraint. `fn f<A, B A>` is refused where it is read, and the record has `any` in this place.

## The types a constraint lists

Many rules ask which types are listed, so there is a function for that:

```pseudo | The types that a constraint lists, or [] if it lists none.
members(c):
    u <- under(c)
    if u is Union: return u.members
    if u is Interface:
        out <- [x.typ for x in u.terms]
        for e in u.embeddeds:
            out <- out + members(e)
        return out
    if c = basic(Invalid) or param(c):
        return []
    return [c]
```

`[]` means that nothing is listed, and not that nothing is allowed. The answer is rough. It says nothing of the `~`, and for an interface that embeds two lists it gives both, one behind the other, though only what is in both is allowed. For [`assignable`](assignable.md) that is good enough: whoever asks "for each of them" gets a no too often and never a wrong yes.

{{check relations-answers members}}
| The constraint | Answer |
| --- | --- |
| `Number` | [int, f64] |
| `int \| string` | [int, string] |
| `*Point` | [*Point] |
| `HasArea` | [] |
| `any` | [] |

In `fn f<T int | T>` the list of `T` contains `T`, and whoever asks [`assignable`](assignable.md#constants) for each type of the list goes round in a circle. So when the constraints of a declaration have been read, each parameter is followed through the parameters that its list has in it, and those that their lists have. If that leads back, the declaration is refused. `T string | List<T>` is no such case, for `List<T>` is a type of its own and not a parameter.

## One type among the listed

```pseudo | Whether v implements the interface t. As a constraint the interface may list types, and ask for ==.
implements(v, t):
    i <- under(t)
    if i is not Interface:
        return text(t)
            + " is not an interface"
    if not inSet(v, i, 0):
        return text(v)
            + " does not satisfy "
            + text(t)
    if needsEq(i, 0)
            and withoutEq(v) /= none:
        return text(v)
            + " is not comparable"
    return hasMethods(v, t, i)

inSet(v, i, depth):
    if depth > 16: return true
    if i.terms /= []
            and not any(inTerm(v, x)
                for x in i.terms):
        return false
    for e in i.embeddeds:
        u <- under(e)
        if u is Interface and not
                inSet(v, u, depth + 1):
            return false
        if u is Union
                and not isMember(v, u):
            return false
        if u is not Interface
                and u is not Union
                and e /= basic(Invalid)
                and not identical(v, e):
            return false
    return true

inTerm(v, x):
    if x.tilde:
        return identical(under(v),
            under(x.typ))
    return identical(v, x.typ)

needsEq(i, depth):
    if i.comparable: return true
    if depth > 16: return false
    for e in i.embeddeds:
        u <- under(e)
        if u is Interface
                and needsEq(u, depth + 1):
            return true
    return false
```

`~int` stands for all types whose underlying type is `int`. For a term without `~` the type itself has to be there. Each interface inside is asked on its own, and all have to agree. That is how the types that two lists have in common are found, without making the list.

An embedded type that is neither an interface nor a union allows itself alone: `interface Odd { Point; }` is satisfied by `Point`. Such a thing is of little use, but to pass over it would allow every type.

The limit of 16 is for interfaces that embed themselves, which [[2.8]] refuses. Deeper ones are taken for good, and that is wrong for a sound program with 17 interfaces in a row, each embedding the next, and a list in the last. That list is at the depth 17. Nobody writes such a program.

For `~T` with an enum in place of `T` the [rule for enums](identical.md#the-rule) decides. `~Option<int>` is satisfied by `Option<int>`, by a type that is declared as one, and by no other enum with the same variants.

## The question

```pseudo | Whether the type argument v satisfies the constraint c.
satisfies(v, c):
    p <- unalias(v)
    if p is TypeParam:
        return paramSatisfies(p, c)
    u <- under(c)
    if u is Interface:
        return implements(v, c)
    if u is Union:
        if isMember(v, u): return ok
        return text(v) + " is not one of "
            + text(c)
    if c = basic(Invalid)
            or identical(v, c):
        return ok
    return text(v) + " is not " + text(c)
```

Unlike an assignment this has no conversion. A `*Point` can be assigned to a `?*Point`, and does not satisfy it:

{{check relations-answers satisfies}}
| The argument | The constraint | Answer |
| --- | --- | --- |
| `*Point` | `?*Point` | `*Point` is not `Option<*Point>` |
| `List<int>` | `~List<int>` | yes |

If the argument is an untyped constant's type, the caller takes its [default type](identical.md#the-type-of-a-constant) first. For a constant parameter, `N const int`, nothing is asked here. Its argument is a constant of that type, and [[2.7]] sees to it. If the constraint mentions other parameters, as in `fn f<E any, S ~List<E>>`, the caller has [put their arguments in](instances.md#methods-with-parameters-of-their-own).

## What a parameter may be

Generic functions call each other. In

```gloss-part
fn total<N ~int | ~f64>(xs: List<N>) N { return sum(xs); }
```

the argument of `sum` is the `N` of `total`. It is not a type that could be looked up in a list. Everything that `N` *may be* has to satisfy the constraint of `sum`.

```pseudo | satisfies, for a type parameter p. listed and tilde write the reason.
paramSatisfies(p, c):
    if identical(p.constraint, c)
            or c = basic(Invalid)
            or p.constraint
                = basic(Invalid)
            or param(c):
        return ok
    set <- terms(p.constraint, 0)
    may <- set ?? []
    if set /= none
            and not any(x.tilde
                for x in may):
        return eachSatisfies(p, may, c)
    i <- under(c)
    if i is not Interface
            or not within(may, i, 0):
        return text(p)
            + " does not satisfy "
            + text(c) + ": it may be "
            + listed(may)
    if needsEq(i, 0) and not
            hasEq(p.constraint, []):
        return text(p)
            + " does not satisfy "
            + text(c) + ": it may be a "
            + "type without =="
    return hasMethods(p, c, i)

eachSatisfies(p, may, c):
    for x in may:
        s <- Subst(params: [p],
            args: [x.typ])
        if satisfies(x.typ,
                apply(s, p.constraint))
                = ok:
            r <- satisfies(x.typ,
                apply(s, c))
            if r /= ok:
                return text(p)
                    + " may be "
                    + text(x.typ) + ": "
                    + r
    return ok

listed(may):
    if may = []: return "any type"
    return join([tilde(x) + text(x.typ)
        for x in may], " | ")

tilde(x):
    if x.tilde: return "~"
    return ""
```

The steps, in words:

1. If the two constraints are identical, there is nothing to do.
2. `terms` finds the types that `p` may be. This time the list is exact, for the wrong answer would be a yes.
3. If they are single types, without `~`, each of them is tried as an argument in its own right. In the constraint `c`, and in that of `p`, it is put in the place of `p` first, for both may mention it, as `Ordered<T>` does. A listed type that `p`'s own constraint refuses for another reason, such as a missing method, is left out.
4. If there is a `~`, the types cannot be counted. Then the lists are compared: each term of `p` has to be covered by one of `c`, the word `comparable` has to follow from the constraint of `p`, and its methods have to be those of `c`.
5. If nothing is listed, `may` is empty, and `p` may be any type. A constraint that lists types is then not satisfied.

{{check relations-answers satisfies}}
| The argument | The constraint | Answer |
| --- | --- | --- |
| `N` | `Number` | yes |
| `N` | `~int \| ~f64 \| ~string` | yes |
| `N` | `~int` | N does not satisfy interface { ~int }: it may be ~int \| ~f64 |
| `T` | `~int` | T does not satisfy interface { ~int }: it may be any type |
| `T` | `any` | yes |
| `U` | `comparable` | U may be List<u8>: List<u8> is not comparable |
| `K` | `comparable` | yes |
| `T` | `comparable` | T does not satisfy comparable: it may be a type without == |
| `A` | `HasArea` | yes |
| `N` | `~string \| ~bool` | N does not satisfy interface { ~string \| ~bool }: it may be ~int \| ~f64 |

The last row shows why step 1 has to compare the types in the lists. Both lists have two entries, and a comparison that only counts them would accept this program, and compile the body of `g` for a type that it was never checked for:

```gloss-part
fn g<S ~string | ~bool>(s: S) { }
fn f<N ~int | ~f64>(n: N) { g<N>(n); }
```

## Lists that are cut with one another

```pseudo | The types that the constraint c allows, as terms, or none if it lists none.
terms(c, depth):
    u <- under(c)
    if u is Union:
        return [Term(tilde: false, typ: m)
            for m in u.members]
    if u is not Interface:
        return [Term(tilde: false,
            typ: c)]
    out <- none
    if u.terms /= []: out <- u.terms
    if depth > 16: return out
    for e in u.embeddeds:
        ts <- terms(e, depth + 1)
        if ts /= none:
            if out = none: out <- ts
            else: out <- both(out, ts)
    return out

both(xs, ys):
    out <- []
    for a in xs:
        for b in ys:
            n <- a
            w <- b
            if a.tilde:
                n <- b
                w <- a
            if covered([n], [w])
                    and not listedIn(n,
                        out):
                append n to out
    return out

listedIn(n, ts):
    return any(x.tilde = n.tilde
        and identical(x.typ, n.typ)
        for x in ts)
```

Two interfaces inside a third allow what is in both lists. For each pair of terms `both` keeps the narrower one, if it is in the other: of `~int` and `int` that is `int`, of `~int` and `Meters` it would be `Meters` if that is an `int` underneath, and of `~int` and `~int` it is `~int`. A term that is in the result already is not added again. The order is that of the first list, then that of the second.

If nothing is left, the result is an empty list, which is something else than `none`. No type satisfies such a constraint. Step 3 then has nothing to try, and says yes to any `c`. That is right, for a function with such a parameter can never be called.

```pseudo | Whether all types of the list may are allowed by the interface i, and whether terms cover others.
within(may, i, depth):
    if depth > 16: return true
    if i.terms /= []
            and not covered(may, i.terms):
        return false
    for e in i.embeddeds:
        u <- under(e)
        if u is Interface and not
                within(may, u, depth + 1):
            return false
        if u is not Interface
                and e /= basic(Invalid):
            return false
    return true

covered(may, ts):
    return may /= []
        and all(any(admits(b, a)
            for b in ts) for a in may)

admits(b, a):
    if b.tilde:
        return identical(under(a.typ),
            under(b.typ))
    return not a.tilde
        and identical(a.typ, b.typ)
```

`within` is asked in step 4 only, where the list is empty or has a term with `~`. A union lists single types, so it never covers such a list, and the answer is no without a look.

{{check relations-answers satisfies}}
| The argument | The constraint | Answer |
| --- | --- | --- |
| `N` | `interface { Number; ~int \| ~f64 \| ~string; }` | yes |
| `N` | `interface { Number; ~int \| ~string; }` | N does not satisfy interface { Number; interface { ~int \| ~string } }: it may be ~int \| ~f64 |
| `Meters` | `interface { Number; ~f64; }` | yes |

## What it costs, and what can wait

A constraint has few terms, and all these loops are short. The work is done once for each use of a generic function or type, not for each instance.

A first version needs `implements` with `comparable`, unions without `~`, and single types. The prelude uses `~`, so `terms` with `tilde` comes next. Lists in embedded interfaces are used in few places.

## How to test your own

Ask for all pairs of a set of arguments and a set of constraints. Among the arguments must be type parameters with every sort of constraint in the table above, for `paramSatisfies` has the most steps and real programs reach few of them. Among the constraints there should be two that differ in a `~` alone, and one that nothing satisfies.

A program can ask with `fn want<Q CONSTRAINT>() {}` and `fn ask<P OTHER>() { want<P>(); }`. The site's check asks more than a hundred thousand such questions of made types, and compares the reasons word by word.
