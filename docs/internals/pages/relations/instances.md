title: Substitution and instances
tab: Instances of types
chapter: 2.4
place: 1
need: Required as soon as a program has a list, an Option or a type of its own with parameters.
search: How the Gloss checker makes Pair<int, Shape> out of Pair<A, B>: substitution over every kind of type, instances that are worked out only when somebody looks into them, generic aliases, constants as arguments, and what a method's constraints remember of the parameters that were replaced.

{{relations-declared Pair}}

{{check relations-answers under}}
| The type | Answer |
| --- | --- |
| `Pair<int, Shape>` | struct { first: int; second: Shape } |
| `Pair<T, List<T>>` | struct { first: T; second: List<T> } |
| `Buffer<int, 3>` | struct { items: Array<int, 3>; used: int } |
| `Pair<int, Pair<int, f64>>` | struct { first: int; second: Pair<int, f64> } |

`Pair` is declared once, with two types that are left open. The program uses it with two that are not. The checker needs the field `second` of a `Pair<int, Shape>`, and its type, `Shape`, stands nowhere in the declaration. It has to be worked out by putting `int` for `A` and `Shape` for `B` in the type of the field.

The `A` and `B` are [[type parameters]], `int` and `Shape` are [[type arguments]], and `Pair<int, Shape>` is an **instance** of the [[generic]] type `Pair`. Putting arguments in the place of parameters is called **substitution**. This page has both, for types. The body of a generic function is not worked on here. The checker checks it once, with the parameters as they stand, and [[3.21]] has what the back end makes of it.

## Substitution

What comes in is a type and a record `Subst` with two lists, `params` and `args`. The first argument belongs to the first parameter. What goes out is a type in which each of the parameters is replaced, and nothing else.

```pseudo | The type t with the arguments of s in the place of its parameters. The order of the ifs does not matter.
apply(s, t):
    if t is TypeParam:
        return argument(s, t) ?? t
    if t is Named:
        if t.targs = []: return t
        return instance(t.origin,
            applyAll(s, t.targs))
    if t is Pointer:
        return Pointer(
            elem: apply(s, t.elem))
    if t is Slice:
        return Slice(
            elem: apply(s, t.elem))
    if t is Array:
        return array(s, t)
    if t is MapType:
        return MapType(
            key: apply(s, t.key),
            elem: apply(s, t.elem))
    if t is Chan:
        return t with
            elem: apply(s, t.elem)
    if t is Tuple:
        return Tuple(
            elems: applyAll(s, t.elems))
    if t is Signature:
        return signature(s, t)
    if t is Struct:
        return Struct(
            fields: vars(s, t.fields))
    if t is Enum:
        return t with
            decl: t.decl ?? t,
            variants: [w with
                fields: vars(s, w.fields)
                for w in t.variants]
    if t is Union:
        return t with members: applyAll(
            s, t.members)
    if t is Interface:
        return t with
            methods: funcs(s, t.methods),
            embeddeds: applyAll(s,
                t.embeddeds),
            terms: [x with
                typ: apply(s, x.typ)
                for x in t.terms]
    return t
```

```pseudo | The argument for one parameter, and lists of types, of fields and of methods.
argument(s, p):
    n <- min(len(s.params), len(s.args))
    for i from 0 to n - 1:
        if s.params[i] = p:
            return s.args[i]
    return none

applyAll(s, ts):
    return [apply(s, t) for t in ts]

vars(s, vs):
    return [v with typ: apply(s, v.typ)
        for v in vs]

funcs(s, ms):
    return [m with
        sig: signature(s, m.sig)
        for m in ms]
```

Some of it is not obvious:

- **All is replaced at once.** An argument is not looked through again. In `Pair<B, A>` with `A := B` and `B := A` the two change places. Two passes, first for `A` and then for `B`, would give `Pair<A, A>`.
- **A parameter is found by its record**, not by its name. The `A` of `Pair` and the `A` of a function are two records. That is why nothing has to be renamed: a name inside can never be taken for one outside.
- **A declared type without arguments is returned as it is.** There can be no parameter in `Shape`. A type that is declared inside of a generic function can have one in it, and is returned unchanged all the same. The language gives it no way out of the function but by way of an interface, so no type that is substituted mentions it.
- **An instance gets new arguments and nothing more.** What `Pair<A, List<A>>` is made of is not touched. That is the subject of the next section.
- **An alias comes back unchanged.** One in whose type a parameter stands is local to a generic function as well.
- **Whatever has parts is made anew**, even if nothing in it was replaced. So `apply` may return another record for the same type. [`identical`](identical.md) does not mind, and a comparison of addresses would.
- **An interface comes back as another record**, `any` too. A substituted `any` allows as much as before, but it is no longer the one record of the predeclared `any`, and [`after`](#methods-with-parameters-of-their-own) sees the difference.
- **There may be fewer arguments than parameters**, while a call is being worked out. A parameter without an argument stays.

A field and a parameter keep their names, and whether they are `pub` or embedded. Of a parameter's default value only the fact is kept that there is one.

```relations-steps apply argument | An instance with a parameter in its arguments. What `Pair` is made of is not looked at. A call inside another stands deeper, and its result comes after the `=`.
Pair<T, List<T>> ; T := Shape
```

### Arrays and constants

`Buffer<T any, N const int>` has a number among its parameters:

{{relations-declared Buffer}}

In `Buffer<int, 3>` the second argument is a `ConstArg`, a record that stands where a type does and holds the value 3. It is the type of nothing. The only place in a type where such a parameter can stand is the length of an array, or an argument again:

```pseudo | An array, whose length may be a parameter.
array(s, t):
    e <- apply(s, t.elem)
    if t.lenOf = none:
        return Array(len: t.len, elem: e,
            lenOf: none)
    a <- argument(s, t.lenOf)
    if a is ConstArg:
        return Array(len: a.value,
            elem: e, lenOf: none)
    if a is not TypeParam:
        a <- t.lenOf
    return Array(len: 0, elem: e,
        lenOf: a)
```

`N` may be replaced by another constant parameter, as in a function `fn f<M const int>(b: Buffer<int, M>)`. So there are three cases, and the last is that of a parameter without an argument.

## Instances

An instance is made without looking at what the generic type consists of:

```pseudo | The instance of a generic type or alias. The number of the arguments has been checked by the caller.
instance(t, args):
    if t is Named:
        return Named(
            origin: t.origin ?? t,
            targs: args, under: none)
    if t is Alias:
        if t.tparams = []:
            return instance(t.rhs, args)
        return apply(Subst(
            params: t.tparams,
            args: args), t.rhs)
    return t
```

The new `Named` has the name, the package and the methods of its `origin`, and copies none of them. `under: none` says that nobody has asked yet. When somebody does, it is worked out, once:

```pseudo | The underlying type of t, and the methods of a declared type.
under(t):
    if t is Alias: return under(t.rhs)
    if t is TypeParam:
        return under(t.constraint)
    if t is not Named: return t
    if t.under /= none: return t.under
    o <- t.origin
    if o = none or o.under = none:
        return basic(Invalid)
    s <- Subst(params: o.tparams,
        args: t.targs)
    t.under <- apply(s, o.under)
    return t.under

methods(n):
    o <- n.origin
    if o = none: return n.methods
    s <- Subst(params: o.tparams,
        args: n.targs)
    return funcs(s, o.methods)
```

There are two reasons for the delay:

1. **The generic type may not be known yet.** `struct Node<T> { value: T, next: ?*Node<T> }` uses itself before its closing brace. When the field's type is read, `Node` has a name and a parameter, and no fields. The instance can be made all the same. `under` gives `Invalid` for it as long as the declaration is not complete, and does not store that answer.
2. **There may be no end.** The type of `next` is an instance, and it has a field `next` with an instance. Each is worked out when a program looks into it, and no program looks for ever.

An instance of a type may even need a larger one: `struct Grow<T> { next: ?*Grow<List<T>> }`. For the checker that is no difficulty. The back end needs a [[descriptor => 3.39]] for each type that is there, and would never finish, so [[2.8]] looks for such types and refuses them.

`methods` works out the signatures each time it is called. It could keep them, as `under` does. Two calls give two records for one method, so a method must not be recognized by its address.

`under` goes through a type parameter to its constraint. That is why a `P *Point` may be used like a pointer. It also means that the underlying type of `T any` is an interface, although `T` is no interface. Each rule that asks for the kind `Interface` has to think of that, and [`assignable`](assignable.md#constants) shows what happens if one does not.

An alias with parameters is different. `Grid<int>` is no type of its own, so there is nothing to be delayed: `List<List<T>>` is substituted at once, and no trace of `Grid` is left. It follows that an alias has to be complete before it is used with arguments. The checker reads its declaration first when it meets one, and [[2.7]] has the order. An alias without parameters of its own hands the arguments on to what it stands for. No program comes there: for `type Both = Pair` the checker says that `Pair` needs its arguments.

### Equal instances are not one record

The back end keeps a table of all instances by their names, so that each is there once. The checker has none. `Pair<int, f64>` written twice gives two records, and each works out its fields. That is the price for being able to make an instance of a type of which nothing is known. It costs memory, and it makes the comparison by [`origin` and `targs`](identical.md#the-rule) necessary.

## Methods with parameters of their own

A method of a generic type may have type parameters besides those of the type, with constraints that mention both:

```gloss-part
impl<T any> Box<T> {
	fn put<L List<T>>(&self, xs: L) { }
}
```

For a `Box<int>` the method is called with an `L` that has to be a `List<int>`. The signature is substituted, `T := int`, but its parameter `L` is the one record that belongs to the declaration, and its constraint `List<T>` still says `T`. It cannot be changed in place, for a `Box<string>` uses it too. To make a new `L` for each instance would mean to replace it everywhere in the signature, and an inferred argument could no longer be found by its record.

So the signature remembers what has been replaced around it, in the field `given`:

```pseudo | A function's type after a substitution, and what it remembers.
signature(s, g):
    return g with
        params: vars(s, g.params),
        results: vars(s, g.results),
        given: after(s, g)

after(s, g):
    n <- min(len(s.params), len(s.args))
    ps <- s.params[:n]
    as <- s.args[:n]
    if g.given /= none:
        return Subst(
            params: g.given.params + ps,
            args: applyAll(s,
                g.given.args) + as)
    if any(p.constraint /= any
            for p in g.tparams):
        return Subst(params: ps,
            args: as)
    return none
```

If the type is substituted a second time, `T := U` first and `U := int` later, the arguments that are remembered are substituted too, and the new pairs are put behind the old ones. Whoever checks the constraint of `L` applies `given` to it first, together with the arguments of the call. [[2.12]] does this. `any` in the procedure is the one record of the predeclared `any`. If all constraints are that, there is nothing to remember. An empty interface with another address is remembered, which costs a record and changes no answer.

The parameters of a signature, `tparams`, are kept as they are. If the substitution is one for these very parameters, as when a function is called with its arguments, the caller takes them off the result.

## Whether a type is open

Some questions are only asked about types in which no parameter is left. The writer of the unit notes for each type whether it depends on a parameter, and the search for instances without end follows only those that do:

```pseudo | Whether t is a type parameter, or is built from one.
mentions(t):
    if t is TypeParam: return true
    if t is Alias:
        return mentions(unalias(t))
    if t is Pointer, Slice or Chan:
        return mentions(t.elem)
    if t is Array:
        return t.lenOf /= none
            or mentions(t.elem)
    if t is MapType:
        return mentions(t.key)
            or mentions(t.elem)
    if t is Tuple:
        return anyMentions(t.elems)
    if t is Union:
        return anyMentions(t.members)
    if t is Signature:
        return
            anyMentions(typesOf(t.params))
            or anyMentions(
                typesOf(t.results))
    if t is Named:
        return anyMentions(t.targs)
    if t is Struct:
        return
            anyMentions(typesOf(t.fields))
    if t is Interface:
        return anyMentions(t.embeddeds)
            or any(mentions(m.sig)
                for m in t.methods)
            or any(mentions(x.typ)
                for x in t.terms)
    return false

anyMentions(ts):
    return any(mentions(t) for t in ts)
```

The structs and interfaces that come here are written in place, between braces, and have no name. They are easily forgotten, for nobody writes them often. But the search for instances without end relies on the answer, and without it the compiler itself has no end with this function:

```gloss-part
fn f<T>(x: T, n: int) {
	if n > 0 { f(struct { a: T }(a: x), n - 1); }
}
```

An enum always has a name, and never gets here.

{{check relations-answers mentions}}
| The type | Answer |
| --- | --- |
| `Pair<int, List<T>>` | yes |
| `Pair<int, Shape>` | no |
| `fn(T) int` | yes |
| `struct { a: T }` | yes |

## What it costs, and what can wait

`apply` goes through the whole of a type, to the arguments of its instances and no further. A signature is short. The cost is in the repetition: each call of a method of a `List<Shape>` works out the signatures of all methods of lists, to find one. An implementation can look for the name first and substitute that method alone.

A first version can leave out constants as arguments and `given`. It cannot leave out the delay, unless it finds another way to read a type that uses itself.

## How to test your own

Substitute in types that have each kind in them, and compare the result in full, with the names of the fields and the marks. These inputs find the usual mistakes:

- `A := B` together with `B := A`;
- a parameter that is not in the list, and a list with fewer arguments than parameters;
- `Buffer<T, N>` with `N := M`, then with `M := 3`;
- a method with parameters of its own, substituted twice.

For the instances take the types of [[the prelude => P.1]]. What `under` and `methods` give for `Option<int>`, `Map<string, List<f64>>` and `Result<Shape, error>` can be compared with a program: `val x: int = T_OF_THE_FIELD` is accepted for the right type only. The site's check compares `under`, `methods`, `apply` and `instance` with the compiler's functions for made types and for those of the library.
