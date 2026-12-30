title: Whether a type has ==, and a zero value
tab: Comparable types
chapter: 2.3
place: 3
need: Required. A wrong answer about == leads to code that compares nothing, and one about the zero value to a pointer that points nowhere.
search: How the Gloss checker finds the part of a type that keeps its values from being compared, with recursive types and type parameters, and how it finds the types without a zero value, those that hold a pointer. With the pseudocode, the limits of both searches, and the cases that they miss.

{{check relations-answers withoutEq}}
| The type | Answer |
| --- | --- |
| `Shape` | none |
| `Point` | none |
| `List<Shape>` | List<Shape> |
| `(int, List<int>)` | List<int> |
| `fn(Shape) f64` | fn(Shape) f64 |
| `Map<string, int>` | Map<string, int> |
| `Node` | none |
| `any` | none |
| `T` | T |
| `K` | none |

Two questions are about a single type. May two of its values be compared with `==`? And may a variable of it start without a value? Both are answered by a search through the parts of the type, and both have to come to an end in types that contain themselves.

## What keeps values from being compared

A list has no `==` in Gloss. Two lists could be the same place in memory, or have the same elements, and the language does not choose. The same goes for maps and functions. A struct can be compared if all of its fields can be. So one list deep inside makes `==` impossible for all that is around it.

The procedure returns the first part without `==`, and not a yes or no. If that part is a type parameter, the message can say what to do about it: "operator == not defined on (int, T), as T may be any type: constrain it, T comparable". For any other part it names only the whole type. The keys of a map are asked in the same way, for a map compares them.

The table shows this answer for a few types. `K` is the parameter of `K comparable`, and `T` that of `T any`.

```pseudo | The two questions: the part that has no ==, and whether there may be a value that has it.
withoutEq(t):
    return part(t, [], true)

comparable(t):
    return part(t, [], false) = none
```

```pseudo | The first part of t without ==, or none. seen is the list of the types that the search has been in. strict is for type parameters.
part(t, seen, strict):
    p <- unalias(t)
    if p is TypeParam:
        if p in seen: return none
        append p to seen
        if strict:
            if hasEq(p.constraint, seen):
                return none
            return t
        return part(p.constraint, seen,
            strict)
    u <- under(t)
    if u is Pointer, Chan or Interface:
        return none
    if u is Basic:
        if u.kind = UntypedNil: return t
        return none
    if u is Slice, MapType, Signature
            or ConstArg:
        return t
    if u is Union:
        return firstPart(u.members, seen,
            strict)
    if len(seen) > 400 or t in seen:
        return none
    if u is Array:
        return part(u.elem, seen, strict)
    if u is Enum and any(identical(e, t)
            for e in seen):
        return none
    append t to seen
    if u is Tuple:
        return firstPart(u.elems, seen,
            strict)
    if u is Struct:
        return firstPart(
            typesOf(u.fields), seen,
            strict)
    for w in u.variants:
        q <- firstPart(typesOf(w.fields),
            seen, strict)
        if q /= none: return q
    return none

firstPart(ts, seen, strict):
    for t in ts:
        q <- part(t, seen, strict)
        if q /= none: return q
    return none
```

- **Pointers, channels and interfaces have `==`**, whatever they point to or hold. Two pointers are equal if they are one address. Whether the values in two interfaces can be compared is only known when the program runs. Then the runtime asks, and stops the program with "comparing uncomparable type" if they cannot.
- **A type of a constant has `==`**, but not that of `nil`, which can be compared with other things only.
- **A union has it if all of its members do**, and an enum if the fields of all variants do.

The order of the search is that in which the parts are written, and it goes into a part before it looks at the next one. It decides only which part is named.

### Types that contain themselves

`Node` holds a `?*Node`. That is the enum `Option` with a pointer in it, and there the search ends. But an enum may hold itself without a pointer in the source:

```gloss-part
enum Expr { Num(int), Add(Expr, Expr) }
```

The compiler [[stores such a variant behind a pointer => 2.8]], and here it is an enum with a field of its own type. `seen` ends the search: a type that the search is in already, or has been in, is left out. If it has a part without `==`, the search finds that part where it met the type first.

For structs and tuples it is enough to look for the same record. For an enum the question is whether an *identical* type is in `seen`. In `enum Tree<A> { Leaf(A), Two(Tree<A>) }`, each time the fields of `Tree<int>` are worked out, a new record of `Tree<int>` is made for the field.

The limit of 400 is for types that grow: `struct Grow<A> { next: ?Grow<List<A>> }` contains a larger one of its kind, and that a larger one still. This is an error, and [[2.8]] finds it. But the search can come here first, and has to end. The number is a guess. A sound type with more than 400 structs, tuples and enums in it is cut off there as well: every struct, array, tuple and enum that comes after them counts as comparable, whatever is in it. Other parts are still looked at, so a list that stands directly after them is found.

### Type parameters

`a == b` for two values of the type `T` in the body of a [[generic]] function has to be right for every type that `T` may be. That is the strict question, and `hasEq` answers it from the constraint:

```pseudo | Whether every type that satisfies the constraint c has ==.
hasEq(c, seen):
    if param(c): return false
    u <- under(c)
    if u is not Interface:
        return part(c, seen, true) = none
    if u.comparable
            or any(hasEq(e, copy(seen))
                for e in u.embeddeds):
        return true
    return len(u.terms) > 0
        and all(part(x.typ, seen, true)
                = none for x in u.terms)
```

Three things are enough: the word `comparable` in the constraint, or in an interface inside it, or a list of types that all have `==`. Of a list that stands in an embedded interface, that interface has to answer. Each of the embedded gets a copy of `seen`. If they shared one list, a type that the first of them had found to be without `==` would count as seen for the second, and so as good.

A constraint that is a type, such as the `*Point` of `P *Point`, is asked like any type.

`Invalid` is a `Basic` like others, and has `==`, so no second message follows from the first.

The other question, `comparable(t)`, takes a type parameter for good if *some* type allows it. The compiler asks it in one place, when it lays out an enum with variants behind pointers: [[3.2]].

{{check relations-answers hasEq}}
| The constraint | Answer |
| --- | --- |
| `comparable` | yes |
| `Key` | yes |
| `any` | no |
| `~int \| ~f64` | yes |
| `int \| List<int>` | no |
| `HasArea` | no |
| `Point` | yes |

## Types without a zero value

`var total: f64;` is 0 at the start, a list is empty, an `Option` is `None`, and an enum is its first variant. All bits are zero in each case. For a pointer all bits zero would be the address 0, where nothing is, and a pointer in Gloss always points to something. So a pointer has **no zero value**, and neither has a type that holds one directly.

{{check relations-answers noZero}}
| The type | Answer |
| --- | --- |
| `*Point` | yes |
| `Segment` | yes |
| `Path` | yes |
| `Array<*Point, 2>` | yes |
| `Array<*Point, 0>` | no |
| `?*Point` | no |
| `List<*Point>` | no |
| `Node` | no |
| `P` | yes |
| `T` | no |

`Segment` is a struct with two pointers, and `Path` a struct with a tuple with a `Segment` in it:

{{relations-declared Segment Path}}

`P` is the parameter of `P *Point`, whose [[underlying type]] is that pointer. An answer yes means that there is no zero value, and the checker asks wherever one would come into being: `var p: Path;`, `Path(name: "a")` without the other field, `make(List<Path>, 3)`, a function that has the result `Path` and a name for it, but no value.

```pseudo | Whether t has no zero value.
noZero(t):
    return noZeroIn(t, 0)

noZeroIn(t, depth):
    if depth > 10 or legacy:
        return false
    n <- unalias(t)
    if n is Named and n.pkg /= none
            and (legacyPath(n.pkg.path)
                or not n.pkg.gloss):
        return false
    u <- under(t)
    if u is Pointer: return true
    if u is Struct:
        return any(noZeroIn(f.typ,
            depth + 1) for f in u.fields)
    if u is Array:
        return u.len > 0
            and noZeroIn(u.elem,
                depth + 1)
    if u is Tuple:
        return any(noZeroIn(e, depth + 1)
            for e in u.elems)
    return false
```

`legacy` and `legacyPath` are about [the packages where a pointer may be `nil`](../ref/path-rules.md): the library, the base layer without the runtime, the back end. While one of them is checked, every type has its zero value, and types that such a package declares have it everywhere. `gloss` of a package is false if it was read from its [[export data]] and belongs to the [[base layer]]. That adds the packages of the runtime to those that `legacyPath` knows.

For a union and a `Result` the answer is no: all bits zero is a value of the first member, or of the first variant. The checker does not want a program to come by it unseen, so a local variable of a union without `nil`, or of a `Result`, has to be assigned before it is read. That is a rule about the paths through a function, and [[2.16]] has it.

Interfaces, functions, lists and maps are not entered. They have a zero value of their own, `nil`, whatever they may hold later.

### What the search misses

{{check relations-misses}}
| The program | What comes of it |
| --- | --- |
| `enum E { A(p: *int), B } fn main() { var e: E; match e { A(p) => println(*p), B => {} } }` | runtime error: invalid memory address or nil pointer dereference |
| `struct A { p: *int } struct B { a: A } struct C { b: B } struct D { c: C } struct E { d: D } struct F { e: E } struct G { f: F } struct H { g: G } struct I { h: H } struct J { i: I } struct K { j: J } fn main() { var k: K; println(*k.j.i.h.g.f.e.d.c.b.a.p); }` | runtime error: invalid memory address or nil pointer dereference |

Both programs are accepted, and both should be refused. The first is an enum whose first variant holds a pointer: its zero value is that variant with an address 0 in it. The second has a pointer inside of eleven structs. The depth 10 is there to end the search in a struct that contains itself, which is an error that may not be reported yet. An implementation that keeps a list of the types it is in, as the search for `==` does, needs no such number. For an enum it should look into the first variant. The mark `@default` changes nothing here: it names the variant that `E()` makes, and `var e: E;` is the first variant all the same.

## What it costs, and what can wait

`seen` makes sure that each struct, tuple and enum is entered once for a question. Without it `((T, T), (T, T))` of a `T` that is made in the same way would be entered 2, 4, 8 times. The list is searched from its beginning each time, which is the square of a small number. `noZero` has no list. It ends at the first pointer it finds.

A first version can do without `strict` until it has generic functions. It cannot do without the search for the zero value, unless it lets pointers be `nil`.

## How to test your own

For `withoutEq` a program with `a == b` for two parameters of the type shows the part in the message, and a program with `var x: T;` in a function decides about the zero value. Test types that contain themselves by way of a pointer, of an enum, of a generic enum, and a tuple of more than 400 different structs with one at the end that holds a list.
