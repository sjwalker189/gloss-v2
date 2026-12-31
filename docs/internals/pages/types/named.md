title: Types with names
tab: Named types
chapter: 2.1
place: 2
need: Required.
search: How the Gloss checker keeps declared types, generic types and their instances, type parameters, constant parameters and aliases. The page explains why a named type is made in two steps, how the type that a name stands for is found when it is first asked for, how an instance gets its fields and methods, and how a local type fits in.

{{types-graph Node in running/types.gl | `struct Node { at: Point, next: ?*Node }`. Each box is a record. A `Node` is made of an option of a pointer to a `Node`, so the arrows lead back to the start.}}

To make the record of the struct, the checker needs the types of its fields. For `next` it needs `*Node`, and for that the record of `Node`, which it is just making. The parts cannot all come first.

A type with a name solves this, for a name can be known before what it means. The record `Named` is made at once, empty but for the name, and is filled in later. Whoever needs `Node` in the meantime takes the address of the record and does not look inside.

## The record

| Field of `Named` | Meaning |
| --- | --- |
| `obj` | the declaration: name, package and place. It is a [`TypeName`](objects.md#the-records), and it points back |
| `under` | what the name was declared to be, once that is known: a `Struct` for `Node` |
| `methods` | the methods declared for the type, in the order of the `impl` blocks and in them |
| `tparams` | of a generic type: its parameters |
| `targs` | of an instance: the arguments |
| `origin` | of an instance: the generic type |
| `core` | `Option` or `Result` for a type that is declared from the prelude's, as `type Found ?int` is. It is empty for all others. A package that was read keeps it [with the package](objects.md) |

So there are three sorts of `Named`. `Node` has neither parameters nor an origin. `Pair` in `struct Pair<A, B>` has parameters. `Pair<int, string>` is an [[instance]]: it has arguments and an origin, and nothing else until somebody asks.

Two `Named` with different declarations are different types, even if both are structs of two numbers. That is the purpose of a name.

The types of a package are made in this order, which the chapter on [[declarations => 2.7]] gives in full:

1. For each declaration of a type, in all files, make the `TypeName` and an empty `Named`, and enter the name in the package.
2. For each of them, read what it is made of, and set `under`. The names that this meets are all there, some with an empty `under`.
3. Read the `impl` blocks, and append their methods to `methods`.

A type that is declared in a function is made in the same way, at its place, one at a time. So it can contain itself, but two of them cannot contain each other. Its package is that of the function, and nothing in the record says that it is local.

## What a name stands for

{{check types-under}}
| Type | Its underlying type |
| --- | --- |
| `Point` | `struct { x: f64; y: f64 }` |
| `List<Point>` | `List<Point>` |
| `Pair<int, string>` | `struct { first: int; second: string }` |
| `?*Node` | `enum { None; Some }` |
| `Id` | `int \| string` |
| `time.Duration` | `i64` |
| `error` | `interface { error() string }` |
| `T` | `any` |

`p.x` is right if `p` is a struct with a field `x`. For `p: Point` the checker has to look behind the name. The **[[underlying type]]** is what it finds there: for a type with a name what the name was declared to be, and for all others the type itself.

```pseudo | The underlying type of t, and the type without its alias. Both may be asked at any time.
underlying(t):
    if t is an Alias:
        return underlying(t.rhs)
    if t is a TypeParam:
        return underlying(t.constraint)
    if t is not a Named:
        return t
    if t.under is there:
        return t.under
    if t has an origin o,
            and o.under is there:
        t.under <- replace(o.under,
                      o.tparams, t.targs)
        return t.under
    return Invalid

unalias(t):
    while t is an Alias:
        t <- t.rhs
    return t
```

`type Distance Meters`, where `Meters` is an `f64` with a name, has `f64` as its underlying type and not `Meters`. That is why `under` is set to `underlying` of what is written, and not to what is written. The checker must have read `Meters` for this, so it goes and reads it first, wherever it is declared. If `type A B` and `type B A` name each other, one of them is asked too early, and the answer is `Invalid`. The checker looks for [[such circles => 2.8]] and reports them.

The answer `Invalid` can mean "not yet". So nothing may ask for the underlying type of a name while the types of the package are being read, unless it sees to it that the name is read before. Questions that come up in this time are put on a list and asked at the end. One is whether the key of a `Map` can be compared.

## Generic types and instances

`Pair<B, A>` in a program is the record of an instance: the address of `Pair` in `origin`, and the two arguments. To make it nothing is copied, and no field of `Pair` is looked at. `Pair` may be empty still, as it is for a generic type that mentions itself:

```gloss
struct Tree<T> { value: T, kids: List<Tree<T>> }
```

Here `Tree<T>` is an instance too, whose argument is the parameter of `Tree` itself. If making an instance filled in its fields, the first would ask for the second, and that for the next, without end. So the fields are worked out when somebody asks for them, once, as in the pseudocode above, and are then kept in `under`.

`replace(t, parameters, arguments)` returns `t` with the first argument in the place of the first parameter, and so on. From `struct { first: A, second: B }` it makes a new struct, with `int` and `string`. What it does depends on the record that it meets:

| `t` | What `replace` returns |
| --- | --- |
| a `TypeParam` | its argument, as it is: nothing is replaced in that. If `t` is not among the parameters, or there are fewer arguments, `t` itself |
| a `Named` without `targs` | `t` itself |
| an instance | a new instance of the same `origin`, with each of the `targs` replaced, and an empty `under` |
| `Basic`, `ConstArg`, `Alias` | `t` itself. The type behind an alias is not looked at |
| `Array` | a new one with `elem` replaced. Its `lenOf` has [rules of its own](#type-parameters) |
| `Signature` | a new one with the types of the parameters and results replaced. Its own `tparams` stay the same records, and their constraints are not touched |
| `Union` | a new one with each member replaced. [Nothing is taken apart or merged](model.md#what-is-true-of-every-type) |
| every other | a new record of the same kind with each part replaced. Names, order and marks stay |

The chapter on [[substitution => 2.4]] has the procedure itself, and what a signature notes in `given`.

The instance of an instance does not exist. `Tree<T>` with `int` for `T` has `Tree` as its origin, never `Tree<T>`.

The methods of an instance are found in the same way, by replacing in the signatures of the origin. They are not kept, but made again at each question:

```pseudo | The methods of a named type t.
methods(t):
    if t has no origin: return t.methods
    for each method m of t.origin:
        give a new method, like m, with
            the signature replace(m.sig,
                t.origin.tparams, t.targs)
```

An instance is not a new type for each mention: `Pair<int, string>` here and there are two records and one type. Two instances are the same type if they have one origin and their arguments are the same, one by one. So before instances are compared nobody has to ask what they are made from.

{{dump typedata Pair in running/types.gl | args=3,1, origin=0 | `Pair` with its method `swap`, whose result is an instance of `Pair` with the arguments exchanged. Its fields are known because the checker has asked for them.}}

## Type parameters

In the body of a generic function `T` is a type like others: a value can have it, and a `List<T>` can be made. Its record is a `TypeParam`.

| Field | Meaning |
| --- | --- |
| `obj` | the name, with its package and its place |
| `index` | which of the parameters it is, from 0. A method of a generic type counts its own from 0. In a [hidden function](objects.md#hidden-functions) they follow those of the `impl`, and the numbers go on |
| `constraint` | an interface, or a union, that says what can be done with a value |
| `constOf` | for a constant parameter the type of the constant, `int` or `bool`. Else nothing |

Two parameters are the same type only if they are one record. The `T` of one function and the `T` of another have nothing to do with each other.

In a list of parameters one constraint can serve several: a parameter without a constraint gets the one of the next parameter that has one, and `any` if there is none after it. So `<K, V any>` gives `any` to both. This holds for a constant parameter as well, and there it is a trap: `<T, N const int>` has two constant parameters. `<T any, N const int>` has one.

The underlying type of a parameter is that of its constraint. This is why a parameter cannot be the constraint of a parameter: with `<T U, U T>` the question would have no end. The parameters of a list are all entered before the first constraint is read, since a constraint may mention them, as in `<T Ordered<T>>`.

A **constant parameter** is written `N const int`. Where it is declared it is a name for a number and not for a type, but it stands among the type parameters, so it has the same record. The argument for it is a `ConstArg`, which holds the value, 0 or 1 for a `bool`. The length of an `Array<T, N>` is the one place where a type mentions it by itself: `lenOf`. When `replace` meets it, the argument decides. If it is a `ConstArg`, the result has its value as `len`, and no `lenOf`. If it is another parameter, `lenOf` becomes that one. If there is no argument, or it is anything else, as it can be in a program with errors, `lenOf` stays.

## Aliases

`type Id = int | string` declares no type. `Id` is a second name of the union, and an `int | string` can go wherever an `Id` can. The record `Alias` has the name in `obj` and the type in `rhs`.

One could do without the record and enter the union under the name. The record is kept so that messages can say `Id` where the program says `Id`. The price is that a type can now be hidden behind an alias, so everything that asks "is this a `Named`?" has to call `unalias` first. To forget this is an easy mistake, and it shows only in programs with aliases. The question `underlying` looks through aliases by itself.

A generic alias, `type Both<T> = (T, T)`, has parameters, and it is not kept in instances: `Both<int>` is at once the tuple `(int, int)`, made by `replace`. So the word `Both` appears in no message.

That a type mentions an alias before the alias is read must be possible too. The empty record is entered first, with `Invalid` in `rhs`, and filled in later. The aliases of a package are read before its other types.

A program can also say `type A = A`. Then `rhs` would lead back to the record itself, and `unalias` would never end. So as soon as the type behind an alias has been read, and before it is used, the checker asks whether it leads back to the alias. If it does, that is reported, `rhs` stays `Invalid`, and nobody meets the circle. To look for such circles only when all aliases have been read is too late:

```text
type A = A;
struct Box<T> { x: T }
type B = Box<A>;
```

Here the arguments of `Box` are looked at while `B` is read, and that would not come back. [[2.8]] has the search.

## What goes wrong otherwise

- **Fields filled in when the instance is made.** The checker does not come back from `struct Tree<T>` above.
- **The answer `Invalid` kept.** If `under` of an instance is set although the origin is not known yet, the instance has no fields for the rest of the program. Keep an answer only when there is one.
- **Methods copied into the instance.** An instance can be made before the `impl` blocks are read, and would lack the methods.
- **Names compared as texts.** Two packages can each have a `Point`, and two functions of one package can too. Only the record tells them apart.

## What to leave out at first

Constant parameters are used by few programs, and by none of the toolchain. Aliases without parameters are needed for the running program's own prelude, whose `Option` is an alias of the core's. Generic ones are needed for the same reason.
