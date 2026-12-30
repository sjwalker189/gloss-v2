title: Instances without end
tab: Growing instances
chapter: 2.8
place: 2
need: Required, or a limit in its place. A later stage makes every instance that a program needs, and must come to an end.
search: How the Gloss compiler refuses a generic type or function that needs ever larger instances of itself. The page explains the graph of type parameters, which edges grow, when an edge is noted, why a method with parameters of its own gets nodes of its own, and the search for a circle with a growing edge.

```resolvepage-given | The graph for one generic type. From `T` an edge leads to `T`: the parameter is given a type that is made of itself, and so it grows.
struct Nest<T> { value: T, inner: ?*Nest<List<T>> }
```

`Nest` has an end, as [the page before](circles.md) understands it: an `inner` is an address. But the code for `Nest<int>` has to know what is at that address, a `Nest<List<int>>`. For this one it has to know `Nest<List<List<int>>>`, and so on. Each [[instance]] is a type of its own, with a size and a table for the collector, and each instance of a function is [[compiled by itself => 3.21]]. The compiler would never be finished.

A function can do the same without any type:

```gloss
fn count<T any>(n: int, x: T) {
	if n > 0 {
		count(n - 1, [x]);
	}
}
```

When the program runs it stops, but the compiler does not know `n`. It would have to make a `count` for each depth.

A limit for the depth would help, say a hundred. It would also refuse a correct program now and then, and its message would show a type that is a hundred brackets deep. The checker can do better, because whether there is an end does not depend on the types that a program begins with. It depends only on what the declarations give to each other.

## The graph

Its nodes are the type parameters that the package declares: those of types and of functions. An edge from `P` to `Q` says: somewhere in the code that has `P`, a type that is made with `P` is given to `Q`.

| Field of an edge | What it is |
| --- | --- |
| `from` | the parameter `P` that stands in the argument |
| `to` | the parameter `Q` that gets it |
| `grows` | whether the argument is more than `P` itself, such as `List<P>` |
| `arg` | the argument, for the message |
| `file`, `at` | where it stands |

If `P` is given to `Q` as it is, an instance of the one needs an instance of the other, with the same type. That alone never makes a type larger. If all edges of a circle are of this kind, going round it leads to an instance that is there already. If one of them grows, each round ends with a larger type than it began with.

So there is no end if a circle has a growing edge in it, and if there is none, the number of instances is limited: along a way without circles a type can grow only so often.

```resolvepage-given | Two parameters that change places. The second edge grows, and it is on a circle: from `B` by way of `A` back to `B`.
struct Turn<A, B> { x: ?*Turn<B, ?A> }
```

```resolvepage-given | Edges that grow, but no circle. What `Pair` gets is larger, and `Pair` gives nothing back.
struct Pair<A, B> { a: A, b: B }
struct Outer<T> { x: Pair<List<T>, T> }
```

## Noting the edges

[`nameType`](written.md#names) calls `gives` for each name of a type with arguments. The checks of expressions call it too, for [[each call of a generic function => 2.12]] and each value that is made of a generic struct, with the arguments that were written or found.

```pseudo | args are given to the parameters ps at a place.
gives(place, ps, args):
    for each argument a, with its
            number i:
        q <- ps[i], if there is one
        if there is none, or q is a
                constant parameter, or is
                of another package:
            go on with the next
        grows <- unalias(a) is no
            TypeParam
        for each type parameter p in a,
                each once, as one reads:
                              -- fault 14
            append to edges: from
                node(p) to q, grows,
                a, and the place
```

The parameters in `a` are found by going through all that is [written in it](circles.md#aliases), a struct in braces included, and through what an alias stands for. If there is none, as in `Nest<int>`, there is no edge: `Nest<int>` needs what `int` leads to, and that is seen where `Nest` is declared.

A constant parameter gets no edges. Its argument is a number, or the parameter of the code around it, and [nothing can be added to it](written.md#constants-among-the-arguments).

Another package cannot give a parameter back. It was checked before this one, and does not know of its types. So the edges to its parameters can be left out.

The place is that of the name with the arguments, `t` in `nameType`, and so the first byte of `text.Box<T>` and not that of `Box`. `node(p)` is `p` itself, but for one case.

### Methods with parameters of their own

An ordinary method belongs to its type. Whoever has a `Box<int>` may call each of its methods, by an interface for example, so all of them are made for `int`. What a method needs, its type needs too. The `T` in the method is the `T` of the type, and is the same node.

A method such as `map<U any>` is different. No interface can call it, and [[it is made only for the calls that are there => 3.21]]. A type does not need it. If it did, this would be an error, and it is not:

{{check resolvepage-gives}}
| A package | What is said |
| --- | --- |
| `struct Box<T> {} impl<T> Box<T> { fn wrap(self) ?Box<List<T>> { None } }` | `instances without end: T is List<T> here, which needs one for a larger type in turn, and so on` |
| `struct Box<T> {} impl<T> Box<T> { fn wrap<U any>(self, u: U) ?Box<List<T>> { None } }` | accepted |

So such a method has nodes of its own for the parameters of its type. An edge goes to them where the method is called, or taken as a value:

```pseudo | The nodes of a method m that has type parameters itself. T is its type.
node(p):
    if p is a parameter of T, and we are
            in the signature or the body
            of such a method m:
        return own(m, p)
    return p

own(m, p):
    return the node that stands for p in
        m. It is made at the first
        question, and kept

selects(place, x, m):
    -- the code has x.m, a method of the
    -- type of x
    if m has type parameters:
        t <- the type of x, or what it
            points to
        for each argument a of t, with
                the parameter p of its
                origin:
            gives(place, [own(m, p)],
                [a])
```

`node` is asked when the edge is noted. In a signature that is a little too early: whether `m` has parameters of its own is known when they have been read, but the types after them come next. The compiler notes the edges with `p`, and puts `own(m, p)` in their place when the signature is done.

A static function needs none of this. It has [copies of the parameters](heads.md#methods) as its own, and these are nodes like any others.

## The search

It comes after all bodies have been checked, for only then are all edges known.

```pseudo | After step 18 of the check of a package. An edge goes from e.from to e.to.
endless():
    if no edge grows: return
    next <- for each node the list of the
        nodes that its edges go to
    for each edge e that grows, in the
            order they were noted:
        if something was said of this
                place already:
            go on with the next
        if leads(e.to, e.from, {}):
            say growing at e's place, with
                the name of e.to and e.arg

leads(p, q, seen):
    if p is q: return true
    if p is in seen: return false
    put p in seen
    return whether leads(n, q, seen) for
        one n of next[p]
```

There is a circle through `e` if a way leads from its end back to its beginning. Edges that do not grow are never reported themselves, and one place gets one message, though two parameters may grow there. The edges are noted as [the types are worked out](order.md#a-type-that-is-needed-early). This decides which of two edges *at one place* is reported, and nothing else, for the messages are sorted.

{{check resolvepage-gives}}
| A package | What is said |
| --- | --- |
| `struct A<T> { b: ?*B<T> } struct B<T> { a: ?*A<(T, T)> }` | `instances without end: T is (T, T) here` |
| `struct A<T> { b: ?*B<T> } struct B<T> { a: ?*A<T> }` | accepted |
| `struct A<T> { b: ?*A<int> }` | accepted |
| `struct A<T> { b: ?*A<List<int>> }` | accepted |
| `struct Turn<A, B> { x: ?*Turn<B, ?A> }` | `instances without end: B is Option<A> here` |
| `type P<X> = ?*S<List<X>>; struct S<X> { a: P<X> }` | `instances without end: X is List<X> here`, and the field is lost by [fault 6](../ref/declaration-faults.md) |
| `interface I<T> { next() I<List<T>>; }` | `instances without end: T is List<T> here` |
| `struct A<T, N const int> { x: ?*A<T, N> }` | accepted |
| `struct A<T> { b: ?*A<fn(T) int> }` | `instances without end: T is fn(T) int here` |

In the sixth row the generic alias has a parameter, and is a node like a type. The edges are noted when the alias is read, and before it is replaced. That is why `gives` is called with the alias's own parameters.

In the body of a method with parameters of its own the nodes matter, and so do calls:

{{check diagnostics}}
| File | What the compiler says |
| --- | --- |
| `struct S<T> {} impl<T> S<T> { fn m<U any>(self, u: U) { S<List<T>>().m(u); } } fn main() {}` | `instances without end: T is List<T> here` |
| `struct S<T> {} impl<T> S<T> { fn m<U any>(self, u: U) { S<List<T>>().n(); } fn n(self) {} } fn main() {}` | accepted |
| `fn f<T any>(x: T) { g(x); } fn g<T any>(x: T) { f([x]); } fn main() {}` | `instances without end: T is List<T> here` |

In the second row `m` needs an `S<List<T>>`, but nobody needs an `m` for that.

## Cost

There are as many edges as there are arguments with a parameter in them, and the search begins only at those that grow. For each it visits every node once at most. Most growing edges lead to a parameter that gives nothing, and are done at once.

## What to leave out at first

All of it, if the stage that makes instances has a limit. It needs one number, the depth of a type, and a message when it is passed. The compiler has no such limit and relies on this page.

Without generic methods in your first version, `own` can be left out, and `node(p)` is `p`.

## How to test your own

The packages of the last table are the cases that matter, one for each rule. Then take the bodies: `fn f<T any>(x: T) { g(x); } fn g<T any>(x: T) { f([x]); }` is refused at the second call. Of correct programs, whole libraries must pass without a message. The site's check notes the edges of the declarations of each package that it works out, and searches them. Those of the bodies are [[2.12]]'s.
