title: One body for many types
tab: Shapes and bodies
chapter: 3.21
place: 1
need: Required: some way to make instances. That several of them share a body can wait.
search: How the Gloss back end compiles generic functions. A body for each shape of the type arguments, a dictionary that is passed to it, the small function that stands for the instance itself, and which types have the same shape, with the exact rule for its name.

{{dump ir boxed[go.shape.float64] before devirtualize-and-inline in running/shapes.gl | .dict, go.shape.float64 | The body of `boxed` that `boxed(1.5)` and `boxed(Length(2))` both use. It has a parameter that nobody wrote, `.dict`, and gets the descriptor of the type from there.}}

A generic function is a pattern. `fn boxed<T>(x: T) any { return x; }` has no size for `x`, so there is no machine code for it. Code exists only for an [[instance]], a function with its type arguments. The question of this chapter is how many bodies to compile when a program has many instances.

- **One for each instance** is the simplest answer, and what it makes is fast. A program with `List` of a hundred types has a hundred copies of every method that it calls.
- **One for all** needs one form for all values. Then a `List<int>` would be a list of pointers to numbers.
- **One for each shape** is between them, and is what `glossc` does. Two types whose values look the same to the machine share a body. What differs beyond that is passed at run time.

`Length` is declared as `f64`. Copying, comparing and adding are the same instructions for both. What differs is their [descriptor](../ref/descriptors.md): in `boxed` the result is an `any`, and that has a word that says which type it holds. So the shared body takes one argument more, the address of a table with the descriptors that it needs. The table is the [[dictionary]] of the instance, and the type that stands for all of its group is the [[shape]].

The program of this chapter is about points and measures:

```gloss-part
struct Point { x: f64, y: f64 }
struct Size { x: f64, y: f64 }
type Length f64;
interface Measured { fn area(self) f64; }

fn boxed<T>(x: T) any { return x; }
fn both<T>(x: T) List<any> { return [boxed(x), boxed([x])]; }
fn measured<T Measured>(x: T) Measured { return x; }
```

## What is made

For `boxed(p)`, where `p` is a `Point`, there are three symbols:

| Symbol | What it is |
| --- | --- |
| `main.boxed[go.shape.struct { main.x float64; main.y float64 }]` | the **shared instance**: the body, compiled once for the shape. Its first parameter is `.dict` |
| `main..dict.boxed[main.Point]` | the **dictionary** of the instance `boxed<Point>`: read-only data |
| `main.boxed[main.Point]` | the **door**: a function with the parameters that the program wrote. It adds the address of the dictionary and calls the first |

```graph right | Two instances with one body. The way through the door is for those who have only a pointer to a function.
p -> shared : with its dictionary
s -> shared : with its dictionary
door -> shared
p : boxed(p) / + .dict.boxed[Point]
s : boxed(s) / + .dict.boxed[Size]
door : boxed[main.Point] / the door
*shared : boxed[go.shape. / struct {...}]
```

The compiler knows the dictionary at a call, and so it calls the body at once. The door is for a call that passes no dictionary: through `val f = boxed<Point>;`, or through the table of an interface. A type has a shared instance too, `Best[go.shape.struct {...}]`. It has fields and methods, and no value of the program ever has it as its type: it serves to compile the methods.

There are instances that share nothing. They are the subject of [a page of their own](single.md), and the rest of this one is about the others.

## Which types have the same shape

```pseudo | The shape of the type argument t. plain is true if the constraint of the parameter has nothing but methods, or nothing at all.
shapeOf(t, plain):
    u <- under(t)
    if t.isInstance and hasShape(t):
        if u = t or t is Interface:
            return t
    must(not unfinished(t))
    if plain and t is Pointer and
            not outside(t.elem):
        u <- Pointer(elem: basic("uint8"))
    s <- symbol("go.shape",
        shortened(linkText(u)))
    if s.def = none:
        n <- TYPE(pos: none, sym: s,
            class: PEXTERN, tc: 1)
        s.def <- n
        n.typ <- Named(node: n)
        n.typ.under <- u
    return s.def.typ
```

1. The shape is made from the type **behind the name**. `Point` and `Size` are both `struct { x: f64, y: f64 }`.
2. A pointer is a pointer. If the constraint is `any` or a list of methods, the body can do nothing with a value of `T` that depends on what it points to: its methods are called through the dictionary. So all pointers become `*uint8`. If the constraint names types, `*Point | *Size`, or is `comparable`, the flag is not set, and the two stay two. For `comparable` that would not be necessary. `outside` holds for [types that lie outside of the heap](../backtypes/types.md): the collector does not follow a pointer to one, so it is not like the others.
3. The [text for symbols](../backtypes/identity.md#three-texts-of-a-type) of this type is the name, in a package `go.shape` that has no file. Equal texts are equal shapes.
4. The first use declares the shape, as a [type with a name](../backtypes/types.md#shapes) whose underlying type is `u`. Each type of this package has the flags `typeIsShape` and `typeHasShape` from its start.

The case at the top is for a type that is itself an instance of shapes, like `Best<go.shape.int>` inside the shared body of another generic. If it is still being read, `u = t`, there is nothing behind its name yet. It then stands for itself: a body is shared less often than it could be, and nothing is wrong. An interface of this kind always stands for itself, since a method in it may mention the interface. An unfinished type without a shape never comes here, for [the shared twins are read later](calls.md#an-instance-is-made).

`linkText` looks at names inside the type. `List<Length>` and `List<f64>` have the texts `[]main.Length` and `[]float64`, and so two shapes, though the same body would serve. The rule looks only behind the outermost name.

{{check shapes-shared}}
| Constraint of `T` | One argument | The other | One body? | The shape of the first |
| --- | --- | --- | --- | --- |
| `any` | `f64` | `Length` | yes | `go.shape.float64` |
| `any` | `Point` | `Size` | yes | `go.shape.struct { main.x float64; main.y float64 }` |
| `any` | `*Point` | `*Length` | yes | `go.shape.*uint8` |
| `Measured` | `*Point` | `*Size` | yes | `go.shape.*uint8` |
| `comparable` | `*Point` | `*Size` | no | `go.shape.*main.Point` |
| `any` | `int` | `i64` | no | `go.shape.int` |
| `any` | `u8` | `byte` | yes | `go.shape.uint8` |
| `any` | `List<f64>` | `List<Length>` | no | `go.shape.[]float64` |
| `any` | `Map<string, Point>` | `Map<string, Size>` | no | `go.shape.map[string]main.Point` |
| `any` | `any` | `Measured` | no | `go.shape.interface {}` |
| `any` | `fn(int) int` | `fn(int) bool` | no | `go.shape.func(int) int` |

A name has no limit: the text of a struct with many fields is long, and it stands in the symbol of every instance. A text of 500 bytes stays as it is. For a longer one `shortened` gives [its hash](../backtypes/identity.md#the-hash) in 64 hexadecimal digits: SHA-256, with all bits of the first byte turned over. The number can be changed with `-d=maxshapelen=N`, and 0 takes the limit away. It has to be the same for all packages of a program.

## What the body may know

The body is typed with the shape in the place of `T`. Everything the machine needs is there: the size, where the pointers are, which registers a value takes, how to add two of them. Three things are not, and come from [the dictionary](words.md): the descriptor of `T` or of a type made of it, a method of `T`, and the dictionaries of other generic functions that the body calls.

[Two types are identical](../backtypes/identity.md) if one is a shape and the other has the same type behind its name. So the tree may put a `Point` into a parameter of the type `go.shape.struct {...}` as it is. Where the two stand below other types, `List<Point>` and `List<go.shape.struct {...}>`, the reader puts a `CONVNOP` between them, which is no instruction.

The flag `typeHasShape` goes along to every type made of a shape. It says that this type exists only while the program is compiled. No descriptor with it may get into the program: a value of the type `go.shape.float64` in an `any` would be neither an `f64` nor a `Length`. That is why `boxed` above reads `.dict`, and the answer to nearly every question about this chapter is that somebody took a type from the body that belongs in the dictionary.

## What it costs

{{table shapes-cost}}

The columns count what the pseudocode of these pages makes for a package, before anything is inlined. An instance that shares its body still costs a dictionary, and a door if a package names it with its real arguments, but the bodies are what takes time: each goes through all the passes to machine code. Those that [an import has compiled](single.md#instances-of-an-imported-package) are read, and dropped early.

A call pays for sharing with one register for the address of the dictionary, and with a load for each descriptor that it uses. A call of a method of `T` pays more, since it goes through a pointer and cannot be inlined. [Single instances](single.md) are for that.

**For a first version** compile every instance for its own arguments. There is then no shape, no door and no `.dict`, and the program has no dictionaries. You need [the names](names.md), [the dictionary of the compiler](names.md#the-dictionary-of-the-compiler), and from [the page on calls](calls.md) the procedures with four changes. The site's check runs the pseudocode with them, too:

1. `dictionary` sets `mono` to true in every dictionary that it makes.
2. `instance` marks every function as single, without asking `wantsMono`.
3. `ObjType` puts nothing into `now.dicts`.
4. `instanceMethod` asks `objectAt` for the object itself, with `false` as the last argument, in place of the shared twin. It gives no dictionary: the answer is `none, f, none` if `recv` is `none`, and otherwise `f, f, none`.

Such a compiler is right as long as it comes to an end: a function that calls itself with `List<T>` for `T` has no end of instances, and [[the front end refuses it => 2.8]].
