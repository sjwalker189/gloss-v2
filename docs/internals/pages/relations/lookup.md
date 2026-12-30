title: What a name after a dot means
tab: Fields and methods
chapter: 2.5
place: 1
need: Required. The parts on other spellings and on embedded fields are needed only for the packages that were translated from Go, the runtime and the back end among them.
search: How the Gloss checker finds the field or the method that x.name means, through one pointer, with fields and methods of one name, the methods of interfaces and type parameters, embedded fields and their limit, and the second search by other spellings that code translated from Go needs.

{{check relations-answers lookup}}
| The type of `x` | The name | Answer |
| --- | --- | --- |
| `Point` | `x` | field x: f64 |
| `*Point` | `x` | field x: f64, through a pointer |
| `**Point` | `x` | none |
| `Point` | `scale` | method mut scale: fn(by: f64) |
| `*Point` | `area` | method area: fn() f64, through a pointer |
| `Pair<int, Shape>` | `second` | field second: Shape |
| `Pair<int, Shape>` | `swap` | method swap: fn() Pair<Shape, int> |
| `HasArea` | `area` | method area: fn() f64 |
| `Drawn` | `name` | method name: fn() string |
| `P` | `y` | field y: f64, through a pointer |
| `Point` | `z` | none |

{{relations-declared HasArea HasName Drawn Scaled Number Key | The interfaces of `running/relations.gl`.}}

{{code docs/internals/running/relations.gl Point.name}}

{{code docs/internals/running/relations.gl Point.scale}}

`Shape` has a method `area` that gives an `f64`, and so has `Point`. The one of `Vector` gives an `int`, which is a mistake that [the next page](implements.md) needs.

After the dot in `p.scale(2.0)` stands a name, and there is no declaration that the scopes could find for it. What it means depends on the type of `p`. It may be a field of the struct, a method that was declared for the type, a method of an interface, or one of a constraint. The name after a dot is a [[selector]], and finding what it means is called **lookup**.

What comes in is a type and a name. What goes out is a field or a method, and whether the way to it led through a pointer. In the table a method is written with its marks, `mut` for `&self`, and its type.

## The records

A method is a record of its own, called `Func` in the source:

{{check relations-kinds}}
| Kind | Example | Fields |
| --- | --- | --- |
| `Func` | `scale` of `Point` | `name`, `sig`, `pkg`, `pub`, `mut`, `goName` |

Lookup gives one of two records that the pseudocode makes for itself, or `none`:

| Record | Fields |
| --- | --- |
| `Field` | `field`: the record of the field; `pointer`: whether a pointer was taken off |
| `Method` | `method`: the `Func`; `pointer`: the same |

If the way leads through embedded fields, `pointer` is about the last of them alone. [The search for methods](implements.md#finding-the-method) on the next page gives the same record, and there it is about the whole way.

Of a `Func`, `sig` is its type, without the receiver. `mut` says that it was declared with `&self`. `pkg` is the package that it was declared in. `goName` is a text only for a method that was read from the [[export data]] of another package: the name that it has there. In export data `pub fn next` is called `Next`, a private `next` is `next`, and a method that was declared as `Next` is `Next~`. [The next page](implements.md#which-names-are-the-same) comes back to that.

Lookup does not ask whether the name may be used. A private field of another package is found, and [[the caller => 2.10]] refuses it with a message that says so. It would be a poor message that there is no such field.

## Through one pointer

`p.x` is written the same way for a `Point` and for a `*Point`. So the first step takes one pointer off:

```pseudo | The search, and the type to look into, with whether a pointer was taken off. respelled is only for code from Go: see below.
lookup(t, name):
    return exact(t, name, 0)
        ?? respelled(t, name, 0)

base(t):
    b <- unalias(t)
    u <- under(b)
    if u is Pointer and b is not Named:
        return unalias(u.elem), true
    return b, false
```

Only one is taken off: `**Point` has no field `x`. And only a pointer *without a name* is. In `type Ref *Point` the program has made a new type, with methods of its own or none, and `Ref` has no `x`. A type parameter that stands for a pointer has one taken off as well, for its underlying type is the pointer.

Methods with `self` and those with `&self` are found alike, whether `x` is a pointer or not. If `x` is a `Point` and the method needs `&self`, the compiler takes the address of `x`. What happens if `x` is no variable is for the caller to decide too. For a method without a result it says "cannot call &self method set on S(a: 1): it isn't a variable", for such a call would do nothing. One with a result is called, on a copy.

## The search

```pseudo | What a name written exactly so means for a value of the type t. The result is a Field, a Method or none.
exact(t, name, depth):
    if depth > 8: return none
    b, via <- base(t)
    if b is Named:
        s <- exactOf(b, name, via)
        if s /= none: return s
    if b is TypeParam:
        return exact(b.constraint, name,
            depth + 1)
    u <- under(b)
    if u is Interface:
        m <- first(m for m in allOf(u)
            if m.name = name)
        if m = none: return none
        return Method(method: m,
            pointer: via)
    if u is not Struct: return none
    f <- first(f for f in u.fields
        if f.name = name)
    if f /= none:
        return Field(field: f,
            pointer: via)
    for f in u.fields:
        if f.embedded:
            s <- exact(f.typ, name,
                depth + 1)
            if s /= none: return s
    return none
```

In short:

1. The methods of a declared type come first, then the fields of its struct.
2. A type parameter has what its constraint has. For `T HasArea` these are the methods of the interface, and for `P *Point` the fields and methods of `Point`.
3. An interface has its own methods and those of the interfaces inside it.
4. The last loop is for embedded fields. A program has none.

The depth counts the steps through constraints and embedded fields. What needs more than 8 of them is not found. The number ends the search in a type that embeds itself by way of a pointer, `struct Node { *Node }`, and no real type comes near it.

```pseudo | All methods of an interface: its own first, then those of each embedded one, in order. Of two with one name the first counts.
allOf(i):
    out <- copy(i.methods)
    for e in i.embeddeds:
        u <- under(e)
        if u is Interface:
            for m in allOf(u):
                if not any(x.name = m.name
                        for x in out):
                    append m to out
    return out
```

### A field and a method of one name

A struct may have a private field `count` and a `pub` method `count`, and many do:

```gloss-part
struct Counter { count: int }

impl Counter {
	pub fn count(&self) int { self.count += 1; self.count }
}
```

Inside the method `self.count` has to be the field, and `c.count()` outside the method. Lookup prefers the private field to a `pub` method, and any other method to a field:

```pseudo | A method of the declared type n with this name, or the field that hides it. via says whether a pointer was taken off.
exactOf(n, name, via):
    ms <- [m for m in methods(n)
        if m.name = name]
    if ms = []: return none
    m <- first(m for m in ms if m.pub)
    if m /= none:
        f <- privateField(under(n), name,
            0)
        if f /= none:
            return Field(field: f,
                pointer: via)
    if m = none:
        m <- ms[0]
        if m.pkg /= current
                and m.pkg /= none
                and basePath(m.pkg.path):
            f <- pubField(under(n), name,
                0)
            if f /= none:
                return Field(field: f,
                    pointer: via)
    return Method(method: m, pointer: via)
```

```pseudo | The private field with a name, in a struct or its embedded fields.
privateField(t, name, depth):
    if depth > 8: return none
    u <- under(t)
    if u is Pointer: u <- under(u.elem)
    if u is not Struct: return none
    f <- first(f for f in u.fields
        if f.name = name and not f.pub)
    if f /= none: return f
    for e in u.fields:
        if e.embedded:
            f <- privateField(e.typ, name,
                depth + 1)
            if f /= none: return f
    return none
```

{{check relations-answers lookup}}
| The type of `x` | The name | Answer |
| --- | --- | --- |
| `Counter` | `count` | field count: int |

This answer is not yet the last word. The caller knows more: whether the name is called. In `x.count()` it asks once more, for a method alone, with [`findMethod`](implements.md#finding-the-method), and takes it if the method is `pub` and the field is not, or if the field is no function. Without a call it prefers the field, whatever lookup said. So a program sees one simple rule: **`x.count` is the field, and `x.count()` the method**, also if the field is a function. [[2.10]] has the lines.

With the field and the method both private, or both `pub`, there is a clash that only the back end finds. It says "ambiguous selector self.count", and names no line of the program. A front end should refuse the declaration.

The part of the procedure about `basePath` is for packages that keep Go's names. `current` is the package being checked. If a method that is private to one of those is found from outside, a `pub` field with the same name in another spelling is meant. [`pubField`](#other-spellings) finds it.

### The methods of lists, numbers and texts

`xs.map(f)` for a `List<Shape>` finds nothing here: a list has the kind `Slice` and no methods. The caller then looks in a type of [[the prelude => P.1]] that stands for all lists, `List<T>`, with `T` replaced by `Shape`. For maps, numbers and texts there are such types too, and [[2.2]] has their names. Methods that an `extend` adds are looked for last, by [[2.17]].

## Other spellings

The code that was translated from Go is one half in Go's spelling and the other half in Gloss's. A struct has a field `Name` that a package written later calls `name`. So if no name fits exactly, the search is made again, for a name that is *like* the one that is written:

- `fold` allows the first letter to be a capital or not: `Next` for `next`. It compares the first *byte*, and that is a fault: `é` and `ĩ` have two bytes each, and differ in the first only. Neither of these bytes is a character, `lower` makes U+FFFD of both, and so the one name is found for the other. A program sees that in a message, "write é, not ĩ". In your own program let `A` to `Z` be like `a` to `z`, and compare all other bytes as they are.
- [`norm`](identical.md#fields-and-methods) allows more: `URLPath` for `urlPath`, `pub_` for `pub`.

```pseudo | The second search. It has the same steps, and other preferences.
fold(a, b):
    return len(a) = len(b) and len(a) > 0
        and lower(a[:1]) = lower(b[:1])
        and a[1:] = b[1:]

respelled(t, name, depth):
    if depth > 8: return none
    b, via <- base(t)
    if b is TypeParam:
        return respelled(b.constraint,
            name, depth + 1)
    ms <- []
    if b is Named: ms <- methods(b)
    ps <- [m for m in ms
        if m.pub and fold(m.name, name)]
    if b is Named and ps = []:
        f <- pubField(under(b), name, 0)
        if f /= none:
            return Field(field: f,
                pointer: via)
    m <- first(m for m in ps + ms
        if fold(m.name, name))
    if m /= none:
        return Method(method: m,
            pointer: via)
    u <- under(b)
    if u is Struct:
        f <- anySpelling(u.fields, name)
        if f /= none:
            return Field(field: f,
                pointer: via)
        for f in u.fields:
            if f.embedded:
                s <- respelled(f.typ,
                    name, depth + 1)
                if s /= none: return s
    if u is Interface:
        m <- first(m for m in allOf(u)
            if fold(m.name, name) or
            norm(m.name) = norm(name))
    m <- m ?? first(m for m in ms if
        norm(m.name) = norm(name))
    if m = none: return none
    return Method(method: m, pointer: via)

anySpelling(fs, name):
    return first(f for f in fs
            if f.name = name)
        ?? first(f for f in fs
            if fold(f.name, name))
        ?? first(f for f in fs if
            norm(f.name) = norm(name))
```

```pseudo | The pub field that is meant by another spelling.
pubField(t, name, depth):
    if depth > 8: return none
    u <- under(t)
    if u is Pointer: u <- under(u.elem)
    if u is not Struct: return none
    fs <- [f for f in u.fields if f.pub]
    f <- first(f for f in fs
            if fold(f.name, name))
        ?? first(f for f in fs if
            norm(f.name) = norm(name))
    if f /= none: return f
    for e in u.fields:
        if e.embedded:
            f <- pubField(e.typ, name,
                depth + 1)
            if f /= none: return f
    return none
```

The order in which things are preferred differs from the first search. A `pub` method comes first, then a `pub` field, then any method, and then the fields of the struct in three passes: exactly, by the first letter, by the normal form. A method that is only like the name by its normal form comes last of all. Each of these preferences is there because of a type in which two members differ only in their spelling, such as the field `ResolveMissingImports` beside a method `resolveMissingImports`. No principle is behind them.

In a program the caller does not accept the result of the second search as it is. If the name found is not the one written, it reports that:

{{check diagnostics}}
| The program | What the checker says |
| --- | --- |
| `struct C { x: int } impl C { fn area(self) int { 7 } } fn f(c: C) int { return c.Area(); }` | `write area, not Area: a method is called by the name it is declared with` |
| `struct C { x: int } fn f(c: C) int { return c.X; }` | `write x, not X: a field is written as it is declared` |
| `struct C { é: int } fn f(c: C) int { return c.ĩ; }` | `write é, not ĩ: a field is written as it is declared` |

The second search makes these messages possible. A first version can report that there is no such field, and leave out this section.

## What it costs

A lookup goes over the methods and then the fields, comparing texts. A name that does not exist costs both searches. The lists are short, and nothing is kept between two lookups. The largest part of the work is that [`methods`](instances.md#instances) works out every method of an instance to find one.

## How to test your own

For each type ask for every name that one of its fields or methods has, for names that differ in the first letter, and for one that is not there. Do the same for a pointer to it, for a pointer to a pointer, and for a type parameter with the type as its constraint. Compare what is found, its type after substitution, and whether there was a pointer. In a program `val f: WANTED = x.name;` asks for the type of a field.

For the second search you need types that the language of programs does not allow, with embedded fields and two members of nearly one name. The types of the back end have them: `compiler/lib/backend` is translated code. The site's check makes some at random and takes others from there.
