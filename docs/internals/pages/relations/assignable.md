title: Whether a value fits
tab: Assignable types
chapter: 2.3
place: 2
need: Required.
search: The rules by which the Gloss checker decides whether a value of one type may stand where another type is expected, in the order in which they are tried, with the reason that is given when none applies: constants, nil, unnamed types, type parameters, interfaces, unions and pointers in an Option.

{{check relations-answers assignable}}
| A value of | in a variable of | Answer |
| --- | --- | --- |
| `Shape` | `HasArea` | yes |
| `untyped int` | `f64` | yes |
| `untyped float` | `int` | cannot use untyped float constant as int value |
| `Meters` | `f64` | cannot use value of type Meters as f64 value |
| `(int, string)` | `(int, string)` | yes |
| `string` | `int \| string` | yes |
| `*Point` | `?*Point` | yes |
| `Point` | `?Point` | cannot use value of type Point as Option<Point> value |
| `Point` | `*Point` | cannot use value of type Point as *Point value |

`total += area(s)` gives `area` a value of the type `Shape`, and `area` takes a `Shape`: the two are [identical](identical.md). In `fmt.println(...)` they are not. The parameter of `println` is an `any`, and a string is expected to fit. A value of one type that may stand where another is expected is called **assignable** to that type. The question comes up for each argument of a call, each `return`, each field of a new struct, each element of a list, and at `=`.

What comes in is two types, `v` of the value and `t` of the place. What goes out is `ok`, or the reason why not. Only types are compared here. Whether the constant 300 fits into a `u8` depends on the value, and [[2.9]] asks that afterwards.

## The rules, in their order

```pseudo | Whether a value of the type v may stand where t is expected: ok, or the reason why not.
assignable(v, t):
    -- 1
    if identical(v, t): return ok
    if untyped(v): return constant(v, t)
    -- 2
    vu <- under(v)
    tu <- under(t)
    -- 3
    if not (named(v) and named(t))
            and not param(v)
            and not param(t)
            and identical(vu, tu):
        return ok
    -- 4
    if param(v) and not named(t)
            and tu is not Interface
            and allUnder(v, tu):
        return ok
    if param(t) and not named(v)
            and allUnder(t, vu):
        return ok
    -- 5
    if tu is Interface and not param(t):
        return implements(v, t)
    -- 6
    if tu is Union and not param(t):
        if isMember(v, tu): return ok
        if vu is Union and not param(v)
                and (tu.hasNil
                    or not vu.hasNil)
                and all(isMember(m, tu)
                    for m in vu.members):
            return ok
    -- 7
    p <- optionPointer(t)
    if p /= none and not param(v)
            and assignable(v, p) = ok:
        return ok
    -- 8
    if vu is Chan and vu.dir = Both
            and tu is Chan
            and identical(vu.elem,
                tu.elem)
            and not (named(v)
                and named(t)):
        return ok
    return "cannot use value of type "
        + text(v) + " as " + text(t)
        + " value"
```

The numbers are for these remarks:

1. Identical types need no rule. A constant without a type has [its own rules](#constants).
2. `under` gives the [[underlying type]]: of `Meters` it is `f64`, and of a type that is not declared it is that type. For a type parameter it is that of its constraint. [[2.4]] has the procedure.
3. If one of the two types has no name, only the underlying types are compared. With `type Row = ...` nothing changes, for that is an alias. With `type Scores List<int>`, which is a type of its own, a `List<int>` fits and so does the way back. The name keeps two *declared* types apart. A basic type counts as one that has a name, so `f64` does not fit `Meters`.
4. In `fn f<S ~List<int>>(s: S)` the value `s` is of a type that the function does not know. But every type that `S` may be is a `List<int>` underneath, so `s` fits a `List<int>`. The other direction is the same rule. It needs a constraint that lists types: `members` gives them, and [the page on constraints](typesets.md#the-types-a-constraint-lists) has it.
5. An interface takes every type that has its methods. This is the rule of `any`, which asks for no method. The answer is [that of `implements`](implements.md), with its reason, and no later rule is tried. A type parameter is not meant here, though its constraint may be an interface: `T HasArea` is one unknown type that has the method, and not a place for all of them.
6. A union takes its members, and any union whose members it all has, in whatever order. `nil` has to be allowed on both sides or in `t`. A `T` with the constraint `int | string` is no union, though one is underneath: its value is an `int` or a `string`, without a tag that says which. So it does not fit an `int | string`, nor the other way round.
7. `?*T` takes a `*T`. A pointer is never `nil` in Gloss, so an `Option` of a pointer is stored as the pointer itself, and `None` as zero. No other `Option` takes the bare value: for a `?Point` the program has to write `Some(p)`.
8. A channel for both directions may be used for one of them.

The steps 3 to 8 have no order that shows in the answer, with one exception: the reason of step 5 is given where the last line would give another.

```pseudo | The questions of the steps. members(c) are the types that the constraint c lists.
named(t):
    return unalias(t)
        is Named, Basic or TypeParam

param(t):
    return unalias(t) is TypeParam

isMember(t, union):
    return any(identical(t, m)
        for m in union.members)

allUnder(p, u):
    ms <- members(unalias(p).constraint)
    return len(ms) > 0
        and all(identical(under(m), u)
            for m in ms)
```

```pseudo | The pointer type in ?*T, and none for all other types.
optionPointer(t):
    if not core(t, "Option"):
        return none
    n <- unalias(t)
    if n.targs = []: return none
    if under(n.targs[0]) is not Pointer:
        return none
    return n.targs[0]

core(t, name):
    n <- unalias(t)
    return n is Named and n.name = name
        and n.pkg /= none
        and n.pkg.path in
            ["gloss/prelude",
            "internal/core"]
```

`Option` is found by its name and its package. The type is declared in `internal/core`, and [[the prelude => P.1]] gives it to all other packages. Another type of the name `Option` has none of these rights.

`type Ref *Point` has a pointer underneath, so `?Ref` is stored as a pointer too, and takes a `*Point`.

```relations-steps assignable implements isMember | A pointer in place of an `Option`. The answer comes from the question about the pointer type inside.
*Point ; ?*Point
```

## Constants

The literal `1` fits an `int`, an `f64` and a `Meters`, and also an `any`, where it becomes an `int`. The sort of the constant decides, and the type that is expected:

```pseudo | A constant of the type v, where t is expected.
untyped(t):
    return t is Basic and t.kind in
        [UntypedBool, UntypedInt,
        UntypedRune, UntypedFloat,
        UntypedString, UntypedNil]

constant(v, t):
    tu <- under(t)
    no <- "cannot use " + v.name
        + " constant as " + text(t)
        + " value"
    ms <- []
    if param(t):
        ms <- members(
            unalias(t).constraint)
        if ms = [] and not legacy:
            return no + ": " + text(t)
                + " may be any type"
    if v.kind = UntypedNil and ms /= []:
        for m in ms:
            if assignable(v, m) /= ok:
                return "nil is not "
                    + "a value of "
                    + text(t)
                    + ", which may be "
                    + text(m)
        return ok
    if v.kind = UntypedNil:
        return nilTo(t)
    if tu is Basic:
        if fits(v.kind, tu.kind):
            return ok
        return no
    if len(ms) > 0:
        if all(assignable(v, m) = ok
                for m in ms):
            return ok
        return no
    if tu is Interface:
        return implements(default(v), t)
    if tu is Union
            and any(assignable(v, m) = ok
                for m in tu.members):
        return ok
    return no
```

```pseudo | Whether a basic type of the kind to takes constants of the kind from.
fits(from, to):
    if from = UntypedBool:
        return to = Bool
    if from = UntypedString:
        return to = String
    float <- to in [F32, F64,
        UntypedFloat,
        Complex64, Complex128]
    if from = UntypedFloat:
        return float
    return float or to in [Int, I8, I16,
        I32, I64, Uint, U8, U16, U32,
        U64, Uintptr,
        UntypedInt, UntypedRune]
```

{{check relations-answers assignable}}
| The constant | in a variable of | Answer |
| --- | --- | --- |
| `untyped int` | `Meters` | yes |
| `untyped rune` | `u8` | yes |
| `untyped bool` | `int` | cannot use untyped bool constant as int value |
| `untyped int` | `any` | yes |
| `untyped int` | `HasArea` | int does not implement HasArea: missing method area |
| `untyped float` | `int \| f64` | yes |
| `untyped int` | `T` | cannot use untyped int constant as T value: T may be any type |
| `untyped int` | `N` | yes |
| `untyped float` | `N` | cannot use untyped float constant as N value |
| `untyped string` | `U` | cannot use untyped string constant as U value |

{{code docs/internals/running/relations.gl ask}}

`T`, `N` and `U` are [[type parameters]] of this function, with the constraints `any`, `~int | ~f64` and `string | List<u8>`. Nothing is known of `T`, so no constant is one of its values. `N` may be either of two types, and a constant has to fit both: `1` does, and `1.5` does not. For `U` even a string will not do, since one of its types is a list.

For a union it is the other way round. A union is one type that holds any of its members, so one that takes the constant is enough. Which of them it becomes, if several do, is a question of the value and belongs to [[2.9]].

The `legacy` in the procedure is true while a package of the library or of the back end is checked, for much of their code came from Go: [the page on paths](../ref/path-rules.md) has `isLegacyPkg`, which decides it. There a pointer may be `nil`, and constants are given to type parameters that may be any type. In a program it is false.

```pseudo | nil, where t is expected.
nilTo(t):
    tu <- under(t)
    if tu is Slice, MapType, Signature,
            Interface or Chan:
        return ok
    if tu is Union and tu.hasNil:
        return ok
    if tu is Basic
            and tu.kind = UnsafePointer:
        return ok
    if core(t, "Option"): return ok
    if tu is not Pointer:
        return "nil is not a value of "
            + text(t)
    if legacy: return ok
    return "nil is not a value of "
        + text(t) + ": pointers are "
        + "never nil; an absent one is ?"
        + text(t)
```

{{check relations-answers assignable}}
| The constant | in a variable of | Answer |
| --- | --- | --- |
| `untyped nil` | `?Shape` | yes |
| `untyped nil` | `List<int>` | yes |
| `untyped nil` | `int \| nil` | yes |
| `untyped nil` | `int \| string` | nil is not a value of int \| string |
| `untyped nil` | `*Point` | nil is not a value of `*Point`: pointers are never nil; an absent one is `?*Point` |
| `untyped nil` | `U` | nil is not a value of U, which may be string |
| `untyped nil` | `N` | nil is not a value of N, which may be int |

A `nil` is the empty list, the empty map, the interface with nothing in it, the function that is not there. It is `None` for an `Option`. For a type parameter each type that its constraint lists is asked, as for the other constants. To ask the underlying type of the constraint would be wrong: `~int | ~f64` is a record of the kind `Interface`, and `nil` would be a value of `N`, which is an `int` or an `f64`.

## What happens before and after

The checker does not call `assignable` at once. These cases come first, and [[2.10]] has them:

| Case | What is done |
| --- | --- |
| one of the types is `Invalid` | nothing. The error that made it so has been reported |
| the value is a generic function, and `t` a function type | the type arguments are found first, and the instance is compared |
| a constant like `2.0`, and `t` is a whole number type | it is allowed if the value is whole. `assignable` alone would refuse it |
| a `List<T>`, and `t` is `Iterator<T>` | allowed, with a conversion |
| `t` is an [[opaque type => 2.10]] of another package, and `v` is another type | refused |

So your procedure has to give the right answer for `Invalid`, but nobody will see it. It is identical to itself, assignable to `any`, and to nothing else.

If the answer is no, the message begins with what stands in the program: "cannot use p (variable of type `*Vector`) as `*Point` value in return statement". The reason follows after a colon, if it is more than that the types differ. The program that follows gets both sorts:

{{check diagnostics}}
| The program | What the checker says |
| --- | --- |
| `struct P { x: int } fn f(p: P) *P { return p; }` | `cannot use p (variable of type sample.P) as *sample.P value in return statement` |
| `struct P { x: int } fn f(p: P) error { return p; }` | `sample.P does not implement error: missing method error` |

If the answer is yes and the types are not identical, the value often has to change. An interface needs the number of the type beside the value, and a union its [[tag => 3.2]]. The checker notes each such place in a table, and [[2.18]] lists the kinds of conversions. The relation itself changes nothing.

## Why a name keeps types apart, and nothing else does

The rules could be simpler in two ways. If only identical types were assignable, a list could be given to nothing that is declared as `type Scores List<int>`, and each such call would need a conversion that says nothing. If the underlying types decided alone, `Meters` could be given where `Feet` are expected, and there would be no use in declaring them. The rule between the two asks for a name on both sides: whoever has given two names has said that there are two things.

The relation is not transitive. A `Meters` cannot be assigned to an `f64`, though both can be assigned to `any`. A `List<int>` fits `Scores`, and `Scores` fits `List<int>`, yet two declared types with this underlying type do not fit each other. So a chain of assignments may be allowed where the direct one is not, and an implementation may never answer the question by way of a third type.

## What can wait

A first version needs the steps 1, 2, 3, 5 and 7, and of the constants everything but the type parameters. Step 4 is for generic code over kinds of lists, `S ~List<E>`, which the prelude has. Step 6 is needed as soon as a program has unions. Step 8 is for the runtime.

## How to test your own

For a list of types, ask for all pairs, constants among them, and compare the reasons too. A wrong reason is often the only sign that a rule was reached that should not have been. `fn try(x: V) T { return x; }` is the program that asks the compiler. For a constant write it in place of the `x`: `1`, `'a'`, `1.5`, `"a"`, `true`, `nil`.

Two rules are easily tested too little. For step 6 take unions with the same members in another order, with one more, and with `nil` on one side only. For type parameters take a constraint that lists nothing, one type, and two types of which only one fits.
