title: Types that are made of themselves
tab: Recursive types
chapter: 2.8
place: 1
need: Required. The later stages follow what a type contains, and do not come back if it contains itself.
search: How the Gloss checker finds types without an end. The page has aliases that are made of themselves, types that are defined as each other, the depth-first walk over what a type holds by value, which variants of an enum are stored behind a pointer and why the first one cannot be, interfaces that embed themselves, instances of generic types, and which mistakes the compiler makes.

```resolvepage-walk | Below are the questions that the walk of this page asks about these types, in their order. *Yes* means that the part holds a type that is open at this moment. A line that stands deeper is asked for the line before it.
enum Expr { Num(int), Neg(Expr), Sum(Both<Expr>) }
struct Both<T> { left: T, right: T }
struct Sheet { cells: List<Sheet>, total: Expr }
```

`struct A { a: A }` cannot exist. An `A` would have an `A` in it, which has an `A` in it, and no number is large enough for its size. `struct Sheet { cells: List<Sheet> }` can: a list is a small record with an address, and the sheets are elsewhere.

`Neg(Expr)` stands between the two. In the program an expression contains an expression, by value. A compiler could refuse it and ask for a pointer. Gloss does not. It puts the payload of such a variant somewhere else by itself and keeps its address. The variant is a [[boxed variant]]. Somebody has to find out which variants these are, and that is done here, together with the search for what is wrong.

This comes [after the aliases, and again after all types](order.md#the-order). What goes out is the mark `boxed` on variants, messages, and types that have an end: where one is found that has none, a part of it is made `Invalid`. The rest of the compiler can follow any type without fear. The [[layout of enums => 3.2]] reads the mark, and it goes into the export data.

## Aliases

An alias is another way to write a type. `type A = List<A>` says that `A` can be written as `List<A>`, that as `List<List<A>>`, and so on. There is no type at the end of it. A list does not help here, because this is about writing and not about storing.

```pseudo | After all aliases have been worked out.
aliasCircles():
    for each alias A of the package,
            by names:
        if reaches(A.rhs, A, {}):
            say endlessAlias at A's name
            A.rhs <- Invalid

reaches(t, A, seen):
    if t is an Alias:
        if t is A: return true
        if t is in seen: return false
        put t in seen
        return reaches(t.rhs, A, seen)
    return whether reaches(p, A, seen)
        for one of the types p that are
        written in t
```

The types written in `t` are the element of a `Pointer`, `Slice`, `Array` or `Chan`, the key and the element of a `MapType`, the parts of a `Tuple`, the members of a `Union`, the parameters and results of a `Signature`, and the arguments of a `Named`. A declared type is written by its name, so nobody looks into it, and `struct S { a: A } type A = List<S>` is right.

`seen` is one table for the whole question. The first alias of a circle is reported and cut, and then the others have an end. Which is the first is a matter of the names.

{{check resolvepage-gives}}
| A package | What is said |
| --- | --- |
| `type A = A \| int;` | `invalid recursive type A: an alias can't be made of itself` |
| `type B = ?A; type A = fn(B) int;` | `invalid recursive type A: an alias can't be made of itself` |
| `type A = List<S>; struct S { a: A }` | accepted |
| `type A<T> = List<A<T>>;` | accepted |

The last one is a mistake of the compiler: [see below](#what-the-compiler-does-wrong).

While the aliases are being worked out none is cut yet, and a union that has such a member must not [[compare it with the others => 2.1]]. So `union` asks this first:

```pseudo | Whether writing t out would never end. open is empty at first.
endless(t, open):
    if t is an Alias:
        if t is in open: return open[t]
        open[t] <- true
        r <- endless(t.rhs, open)
        open[t] <- false, unless r
        return r
    return whether endless(p, open) for
        one of the types p written in t
```

## A type defined as itself

`type A B; type B A;` declares two types, each made of what the other is made of. That is nothing. [`need`](order.md#a-type-that-is-needed-early) has come to an end all the same, with `Invalid` for both.

```pseudo | After all types have been worked out.
definedCircles():
    for each type T of the package,
            by names:
        at <- T.definedAs
        repeat as often as there are
                types, while at is there:
            if at is T:
                T.under <- Invalid
                say endlessType at T
                stop
            at <- at.definedAs
```

Each type of the circle gets a message. A type that only leads into a circle, such as `type C A`, gets none, and that is why there is a limit to the steps.

{{check resolvepage-gives}}
| A package | What is said |
| --- | --- |
| `type A B; type B A; type C A;` | `invalid recursive type A` `invalid recursive type B` |
| `type A List<A>;` | accepted |

## What a type holds

Now to values. A struct holds its fields, an array its elements, a tuple its parts, and a union its members, for each member is stored in the union itself. They *hold* them: the bytes of the one are among the bytes of the other. A pointer, a list, a map, a function and an interface value have addresses, and hold nothing.

The question is whether somebody who goes from type to type along "holds" comes back. This is a walk in depth. It keeps the types on the way from the start to here, the **path**. Whoever meets a type of the path has found a circle.

```pseudo | The walk. path and done are empty at first. inside has the instances that are being asked, for the path as it is now. T is a declared type, the generic one and never an instance.
holdCircles():
    for each declared type T of the
            package, by names: from(T)

from(T):
    if T is in done or in path, or is of
            another package: return
    append T to path
    kept <- inside
    inside <- nothing
    u <- T.under
    if u is a Struct:
        for each field v of u:
            if holds(v's type):
                say endlessType at T
                v's type <- Invalid
    if u is an Array, a Tuple or a Union:
        if holds(p) for one part p of u:
            say endlessType at T
            u's parts <- for each part p
                Invalid if holds(p),
                or else p
    if u is an Enum:
        for each variant w of u:
            if holds(v's type) for one
                    field v of w:
                if w is the first of u:
                    say endlessFirst at T
                    such fields <- Invalid
                else: w.boxed <- true
    if u is an Interface:
        for each embedded type e of u:
            if holds(e):
                say endlessType at T
                take e out of u
    inside <- kept
    take T from the end of path
    put T in done

holds(t):
    if t is a Named:
        T <- its origin, or t itself
        if T is in path: return true
        from(T)
        if t has no arguments:
            return false
        if inside has the same type as t,
                or 100 types: return false
        put t in inside
        r <- holds(a) for one of its
            arguments a, and holdsIn(t)
        take t out of inside
        return r
    if t is an Array: holds(its element)
    if t is a Tuple or a Union:
        whether holds(p) for one part p
    if t is a Struct:
        whether holds(v's type) for one
            field v
    return false
```

`from` cuts, and `holds` only answers. "For one" stops at the first that says yes.

The walk goes into a type once. When it is left it is in `done`: what it holds is known to be free of circles, or has been cut. That such a type holds something of a *longer* path later cannot be: everything it holds was walked while it was open, and is in `done` too.

The type that is reported is the one whose part closes the circle, and not the one where the walk began. In `struct A { b: B } struct B { a: A }` the walk begins with `A`, goes into `B`, and finds `A` there. So `B` is reported, and its field `a` is cut. `A` is all right then.

### Boxed variants

If the circle goes through a variant of an enum, nothing is wrong. The payload is stored apart, and the variant holds an address.

Not so for the first variant. Every type has a zero value, and that of an enum is its first variant with a zero payload. `enum E { A(E), B }` would have the zero value `A(A(A(...)))`, and no address helps against that.

{{check resolvepage-gives}}
| A package | What comes of it |
| --- | --- |
| `enum E { Leaf, Node(E, E) }` | `variant E.Node boxed (E, E)` |
| `enum E { Leaf, Node(List<E>), Last(?*E) }` | `variant E.Node (List<E>)` |
| `enum E { Node(E), Leaf }` | `invalid recursive type E: its first variant, Node, holds a E, so its zero value would never end; put a variant without one first` `variant E.Node (invalid)` |
| `enum A { X, Y(B) } enum B { X, Y(A) }` | `variant A.Y (B)` `variant B.Y boxed (A)` |
| `enum E { Leaf, One(Two), Both((E, int)) } struct Two { x: ?E }` | `variant E.Both boxed ((E, int))` `invalid recursive type Two` `field Two.x invalid` |

In the fourth row one box is enough for two enums. The walk begins with `A`, and it is the variant of `B` that closes the circle. If the names were exchanged, the other one would be boxed. So the layout of a type can depend on names, and a package and its importers must agree on it. They do, because the mark is written into the export data and never worked out again.

The last row is [a mistake](#what-the-compiler-does-wrong).

### Instances

What does `Both<Expr>` hold? The struct `Both` has fields of the type `T`, and a type parameter holds nothing. An instance has to be asked again, with its arguments in place:

```pseudo | Whether the instance t holds a type of the path, as it stands with its arguments.
holdsIn(t):
    u <- underlying(t)
    g <- the underlying type of its origin
    if u is a Struct:
        whether holds(v's type) for one
            field v
    if u is an Array:
        holds(its element)
    if u is an Enum:
        whether holds(v's type) for one
            field v of a variant that is
            not boxed in g
    return false
```

Two things save work. If no argument holds a type of the path, neither does the instance, for the rest was seen in `from`. And a variant that is boxed in the generic enum is boxed in all instances, so its payload does not count.

`inside` is needed for a type such as this:

```gloss
struct Link<T> { to: ?*T }
struct Node<T> { next: Link<Node<T>>, value: T }
enum Graph { Empty, Start(Node<Graph>) }
```

`Node<Graph>` has the argument `Graph`, which is open, so the walk looks inside. There it finds `Link<Node<Graph>>`, whose argument is `Node<Graph>`. To know whether *that* holds a `Graph` is the question being asked. The answer is no for the time being: what else it holds is found by the question that is open. With arguments that grow no type is ever the same as one before. That is what the limit of a hundred is for: such a type is reported by [the search of the next page](growing.md).

{{check resolvepage-gives}}
| A package | What comes of it |
| --- | --- |
| `struct Box<T> { x: T } struct R { a: Box<R> }` | `invalid recursive type R` |
| `struct Ptr<T> { x: ?*T } struct R { a: Ptr<R> }` | accepted |
| `enum Tree<T> { Leaf, Node(T, Tree<T>) } struct R { a: Tree<R> }` | accepted |
| `enum E { Leaf, Some(?E) }` | `variant E.Some boxed (Option<E>)` |
| `struct R { a: ?R }` | `invalid recursive type R` |
| `enum C<T any> { X, Z(?C<int>), W } type A C<int>;` | `variant C.Z boxed (Option<C<int>>)` |

In the third row the only place for an `R` is the payload of `Node`, which is boxed. So an `R` is a tag and an address.

### Interfaces

`interface I { I; }` asks for the methods of `I` in order to say what the methods of `I` are. Embedding is no holding, but the same walk finds it, and only embedded types are followed. An interface that mentions itself in a method, `interface I { next() ?I; }`, is a common thing.

## What the compiler does wrong

**An alias hides a circle.** `holds` answers no for an `Alias`. With `type P = S;` a struct `S` with a field of the type `P` is not found, and neither is an enum's variant. The back end then finds a type without a size and gives up. A generic alias that is made of itself is not found either, because it has been replaced by `Invalid` while it was still being worked out. In a rebuild, `holds(t)` for an alias should be `holds` of what it stands for, and for `reaches` a generic alias should keep its record until the search is over.

{{check resolvepage-fails}}
| A package | What the compiler says |
| --- | --- |
| `type P = S; struct S { p: P }` | `internal compiler error: invalid recursive type S` |
| `enum E { A, B(P) } type P = (E, int);` | `internal compiler error: invalid recursive type` |
| `type A = struct { a: A }; fn f(a: A) {}` | `stack overflow` |
| `struct S { x: T } type T S;` | `internal compiler error` |

In the last row `T` begins with the name `T`, and `S` is worked out first. `T` has the record of `S`, and the walk marks `S` and not `T`.

**A name decides whether a program is right.** A struct in an enum in a struct is fine if the walk meets the enum last, and refused if it meets it first:

{{check resolvepage-gives}}
| A package | What is said |
| --- | --- |
| `struct S { e: Z } enum Z { Leaf, Node(S) }` | accepted |
| `struct S { e: E } enum E { Leaf, Node(S) }` | `invalid recursive type S` |

The walk from `S` finds that `Z.Node` closes the circle and boxes it. The walk from `E` goes into `S`, and there the field `e` closes the circle. The struct is reported, although boxing `E.Node` would have solved it. To be right, `from(T)` for a struct would have to look at the path: if between the type that was met and `T` there is a variant that is not a first one, that variant can be boxed. A rebuild that does so accepts more programs. For those that the compiler accepts it must box the same variants, or it cannot read the compiler's packages.

**`Node` with its fields exchanged** is the third. The compiler has no `inside`. The program above is right, and the compiler ends with a stack overflow. If `value` comes before `next`, "for one" stops at the first field, and all is well.

## Cost

Each declared type is walked once, and each part of it is asked once or twice. Only instances are asked again and again.

No package of the library, of the user interface or of the compiler has a boxed variant. The programs that test the compiler do, and so have the examples of the language's guide:

{{check resolvepage-boxed}}
| Program | Boxed variants |
| --- | --- |
| `enumrecursive.gl` | `Cond.Not` `Expr.Add` `Expr.Neg` `Prog.Seq` `Stmt.If` `Tree.Node` |
| `genericvariant.gl` | `Exp.Add` `Exp.Named` |
| `genericvariant_err.gl` | `Exp.Add` |
| `instances_err.gl` | `Twice.Both` `Twice.Opt` |
| `an-expression-evaluator.gl` | `Expr.Binary` `Expr.Neg` |
| `generic-enums.gl` | `Tree.Node` |
| `guards-and-nested-patterns.gl` | `Expr.Add` `Expr.Mul` `Expr.Neg` |

## What to leave out at first

A compiler that is only given right programs needs `boxed`, and so it needs `from` and `holds`. The messages can wait, but not the cuts: without them the first wrong program makes a later stage run for ever.

## How to test your own

The size of a value shows whether a variant is boxed. This program prints it for three enums:

```file boxed/main.gl | The sizes of enums with a boxed variant and without.
import std.fmt;
import std.unsafe;

enum Two { Leaf, Node(Two, Two) }
enum Three { Leaf, Node(Three, Three), Last(int) }
enum Apart { Leaf, Node(?*Apart, ?*Apart), Last(int) }

fn main() {
	val a: Two = Leaf;
	val b: Three = Leaf;
	val c: Apart = Leaf;
	fmt.println(unsafe.sizeof(a), unsafe.sizeof(b), unsafe.sizeof(c));
}
```

```run
gloss run boxed/main.gl
```

```output
8 24 32
```

`Three` needs one address for its `Node`, a number for its `Last` and a tag, and `Apart` needs two addresses. `Two` is one address and nothing more, by [[a rule for enums with one variant beside an empty one => 3.2]].

For the messages give the compiler the package and compare the lines. Then exchange the names of your types. The set of boxed variants may change, and the compiler's changes in the same way. The site's check does this with [packages made at random](heads.md#how-to-test-your-own), a quarter of which are made for circles: every type in them may mention every other. What the compiler does not come back from is left out there, and counted.
