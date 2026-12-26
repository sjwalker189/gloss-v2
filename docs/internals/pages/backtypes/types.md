title: The back end's types
tab: Back-end types
need: Required. Shapes can wait until one body serves several instances of a generic function, and the types that only SSA has until there is SSA.
chapter: 3.13
place: 1
search: The record that the Gloss back end keeps for each type: its fields, the 37 kinds, struct fields and parameters, interned names and packages with their escaped paths, how types are made and shared, how a named type is made before what it stands for, shapes, and the types that only SSA uses.

{{dump backtype Shape Point in running/btypes.gl | Shape, Point | The enum `Shape` and the struct `Point` as the back end has them. The enum is a struct too. Each line under a type is a field: its offset, its name, its type and its note.}}

The front end knows what a program means by its types: that `Shape` has two variants, that a tuple is no struct, that a `u64` is not a pointer though both have eight bytes. The back end has other questions. How many bytes does a value take? Which of them are pointers? How are two values compared? Which name does the [[type descriptor]] get? It answers them for every node, for every SSA value and for every variable.

So it has types of its own, and they know less. There is no enum, no union and no tuple, and no visibility. [[3.2]] has turned all of these into structs on the way. The back end reads thirteen [codes of types](../ref/unit-codes.md#the-codes) from the [[unit]] and makes a record for each. This page is about that record and how it comes to be, [the next one](identity.md) about when two records are the same type, and [[3.14]] about sizes and pointers.

## The types that arrive

| In Gloss | In the back end |
| --- | --- |
| `i32`, `f64`, `u8`, `string`, `bool` | the types `int32`, `float64`, `uint8`, `string` and `bool`. The back end has the names of Go |
| `List<T>` | a **slice** of `T`: an address, a length and a capacity |
| `Array<T, 3>` | an array of three |
| `*T`, `Map<K, V>`, `fn(A) R`, an interface, a struct | the same |
| `rawptr` | `unsafe.Pointer` |
| `any` | an interface without methods |
| an enum, `Option<T>` among them | a struct with a field that describes the variants, one for each slot, and a tag. [Some are a bare pointer](pointers.md#an-enum-that-is-one-pointer) |
| a tuple | a struct with the fields `F0`, `F1` and so on, with the note `gloss:"tuple"` |
| the 3 of `Vec<3>` | an array of three structs whose one field is called `Const$int`, or `Const$bool` for a bool |
| a name with `type`, `struct` or `enum` | a named type, with the type that it stands for |

A program can write neither a channel nor an embedded field, for the front end refuses both. The library has a few, so the back end has rules for them, and so have these pages.

A **note** is a text at a field. The back end looks at the notes that the front end has made, which all begin with `gloss:`, and passes on the others. All of them go into the descriptor, where the printing functions find them.

## The record

```layout 96 of=compiler/lib/backend/types/type.gl:Type | The record of a type. Most of it has the same meaning for all kinds, and `extra` has the rest.
16 extra : what only this kind has
8 width
8 methods_
8 allMethods_
16 obj_
8 underlying_
16 cache : the pointer to this type and the slice of it, once they are made
1 kind_
1 align
1 intRegs
1 floatRegs
1 flags
1 alg
1 isSIMDTag
1 isSIMD_
8 ptrBytes
```

{{check fields compiler/lib/backend/types/type.gl Type}}
| Field | Meaning |
| --- | --- |
| `extra` | what only this kind has: see the table of kinds |
| `width` | the size in bytes. A negative number while it is not known |
| `methods_` | the methods that are declared on the type; for an interface those that are written in it, and the interfaces that it embeds |
| `allMethods_` | with those of embedded types |
| `obj_` | for a type with a name, the node that declares it. The name and the position come from there. A type without it is **unnamed** |
| `underlying_` | the type that a name stands for. For an unnamed type, the type itself |
| `kind_` | one of the kinds below |
| `align` | the alignment. 0 means that nothing of the size is known yet |
| `intRegs` | how many registers for whole numbers and addresses a parameter of the type takes, 255 for "it goes to memory" |
| `floatRegs` | the same for floating-point numbers |
| `flags` | bits, see below |
| `alg` | the [comparison class](sizes.md#the-comparison-class) |
| `isSIMDTag` | set for the field that marks a struct as a vector type. No such type can be declared in Gloss today |
| `isSIMD_` | set for the vector types of SSA |
| `ptrBytes` | [where the last pointer ends](pointers.md#how-far-the-pointers-reach) |

The size, the alignment, the registers, the class and the pointers are filled in together, by one function, `calcSize`.

The flags are these. A **not-in-heap** type is one of memory that the collector does not own, such as the runtime's own records.

| Bit | Name | Set if |
| --: | --- | --- |
| 1 | `typeNotInHeap` | the type is not in the heap, or a part of it is not |
| 2 | `typeNoalg` | there shall be no function that compares it: the compiler's own structs and arrays, such as the record of a closure. A pointer to one has it too |
| 4 | `typeDeferwidth` | it is on the [list of types that wait for their size](sizes.md#types-that-contain-themselves) |
| 8 | `typeRecur` | a search through embedded types is inside this one: it would go round in a circle otherwise |
| 16 | `typeIsShape` | it is a [shape](#shapes) |
| 32 | `typeHasShape` | a shape is somewhere in it |
| 64 | `typeIsFullyInstantiated` | it is an instance of a generic type |

## The kinds

The numbers are used for sorting, and nothing outside the compiler sees them.

{{check btypes-kinds}}
| No. | Kind | What `extra` holds, and what the kind is |
| --: | --- | --- |
| 0 | `txxx` | not a type |
| 1 | `TINT8` | nothing. So for all numbers |
| 2 | `TUINT8` | |
| 3 | `TINT16` | |
| 4 | `TUINT16` | |
| 5 | `TINT32` | |
| 6 | `TUINT32` | |
| 7 | `TINT64` | |
| 8 | `TUINT64` | |
| 9 | `TINT` | |
| 10 | `TUINT` | |
| 11 | `TUINTPTR` | |
| 12 | `TCOMPLEX64` | |
| 13 | `TCOMPLEX128` | |
| 14 | `TFLOAT32` | |
| 15 | `TFLOAT64` | |
| 16 | `TBOOL` | nothing |
| 17 | `TPTR` | the element: the type that it points to |
| 18 | `TFUNC` | the receiver, if there is one, the parameters and the results, in one list of fields with two indices that divide it; the results once more as a struct; the number of bytes of all of them |
| 19 | `TSLICE` | the element |
| 20 | `TARRAY` | the element, and how many |
| 21 | `TSTRUCT` | the fields; for a struct that stands for the results of a function, a mark; for the group of a map, the map |
| 22 | `TCHAN` | the element, and the direction: 1 receives, 2 sends, 3 both |
| 23 | `TMAP` | the key, the element, and the struct of a [group](../maps/groups.md) once it is made |
| 24 | `TINTER` | nothing. The methods are in `methods_` and `allMethods_` |
| 25 | `TFORW` | a named type whose meaning is not known yet: the types that wait for it |
| 26 | `TANY` | a place in the declarations of the runtime's functions where any type may stand |
| 27 | `TSTRING` | nothing |
| 28 | `TUNSAFEPTR` | nothing: an address without a type |
| 29 | `TIDEAL` | nothing: a constant number without a type |
| 30 | `TNIL` | nothing: `nil` |
| 31 | `TBLANK` | nothing: `_` |
| 32 | `TFUNCARGS` | a function, whose parameters still need offsets |
| 33 | `TCHANARGS` | a channel, whose element still needs a size |
| 34 | `TSSA` | a name |
| 35 | `TTUPLE` | two types |
| 36 | `TRESULTS` | a list of types |
| 37 | `NTYPE` | not a kind: the number of kinds |

`int`, `uint` and `uintptr` are kinds of their own, because they are types of their own: a value of `int` cannot be given to an `int64`. For their size they are looked up in a small table, `simType`, which gives `TINT64`, `TUINT64` and `TUINT64` on a machine with addresses of eight bytes.

Fields, parameters and methods have one record:

```layout 72 of=compiler/lib/backend/types/type.gl:Field | A field of a struct, a parameter or a result, or a method.
1 flags : 1: a parameter that takes any number of values; 2: a method that no interface may call
1 embedded : a field: 1 if it is written as a type alone. A method: 1 if it comes from an embedded type, 2 if there is a pointer on the way to it
2 -
8 pos
4 -
8 sym : the name. A parameter may have none, and an embedded interface has none
8 Type
16 note : a note, and for a parameter what [[escape analysis]] has found out
16 nname : for a parameter its variable, for a method its function
8 offset : in a struct; in an interface the number of the method times the size of an address
```

A parameter with `...T` has the type "slice of `T`", and the flag 1.

## Names and packages

A name in the back end is a **symbol**: a record with a package and a text. The same package and text always give the same record, so two names are compared by their addresses.

```layout 64 of=compiler/lib/backend/types/sym.gl:Sym | A name. The linker's symbols are other records: a name here is what one of those is made from.
16 linkname : the name for the linker, if `@linkname` gives another
8 pkg
16 name
16 def : the node that declares it, if it is a declaration of a package
1 flags
7 -
```

A package is found by its path in one map, and has a map of its own from texts to symbols. **An exported name of a field or a method belongs to the package that is being compiled**, whichever package declares it. A name is exported if its first character is a capital letter, which means the Unicode category Lu: `É` is one, while `ǅ` and `Ⅷ` are not. That is still so for the names in the back end: the front end gives a `pub` name a capital on the way, except where [two would become one](../ref/unit-codes.md#the-rules). So `X` of one package and `X` of another are one symbol, and `x` of one and `x` of another are two, as the language wants it for the methods of an interface.

```pseudo | The symbol of a field or a method.
selector(path, name):
    if name begins with a capital:
        path <- the path of this package
    return symbol(path, name)
```

The path of a package stands in names of the linker, where a dot and some other characters have a meaning. So a package keeps a second form of it, the **prefix**:

```pseudo | From a path to a prefix, byte by byte. The path go.shape is left as it is.
prefix(path):
    s <- the index of the last "/",
         or -1 if there is none
    for each byte c of path, at i:
        if c <= 20 hex, or c >= 7f hex,
                or c is '%' or '"',
                or c is '.' and i > s:
            write "%", and c as two
                hexadecimal digits, 0 to f
        else:
            write c
```

`acme/kit.v2` becomes `acme/kit%2ev2`, and `acme.org/kit` stays as it is, since only a dot in the last part is escaped.

Some packages exist in the back end only. Their prefixes are set by hand, whatever the pseudocode above would give. Every package also has a **name**, by which messages call it. The unit brings it for those of the program, and here it is set too. This list is complete:

{{check btypes-packages}}
| Path | Prefix | Name | What is in it |
| --- | --- | --- | --- |
| `go.builtin` | `go:builtin` | | the types of the language: `int32`, `error` |
| `unsafe` | `unsafe` | `unsafe` | `Pointer` |
| `go.runtime` | `runtime` | `runtime` | the declarations of the runtime's functions that the compiler calls |
| `go.internal/runtime/maps` | `internal/runtime/maps` | `internal/runtime/maps` | the types of the maps' tables |
| `go.itab` | `go:itab` | `go.itab` | the [[interface tables]] |
| `go` | `go` | | wrappers for methods of types without a name |
| `go.coverage` | `runtime/coverage` | `runtime/coverage` | the functions that count which lines have run |
| `go.shape` | `go.shape` | `go.shape` | [shapes](#shapes) |
| `type` | `type` | `type` | the names of type descriptors |

A `:` cannot come out of the pseudocode by itself, so no package of a program has the prefix `go:builtin` or `go:itab`. Two of the prefixes are those of real packages, on purpose: what the compiler declares there has to be the same symbol for the linker as the function or the type in the runtime.

## Making a type

There is a function for each kind that takes the parts and fills in a record. Three things in them matter.

1. **Pointers and slices are made once.** The pointer to `T` is kept in the `cache` of `T`, and whoever asks again gets it. So for these two the same element means the same address. The interface without methods and without a name is one record too. All others are made anew each time: two mentions of `Array<Point, 3>` can be two records, and [identity](identity.md) has to look inside. When the functions of a package are compiled in parallel, new pointers are no longer put into the cache, because two threads would write there. A pointer that is there already is still used.
2. **A pointer knows its size at once**: that of an address, whatever it points to. This is what lets a type contain a pointer to itself.
3. **Three flags go from the parts to the whole**, at the moment when it is made. No other flag does, and none goes anywhere else.

| Flag | Goes from | To |
| --- | --- | --- |
| `typeHasShape` | the element, the key, a field, a receiver, a parameter, a result, the type of a method, an embedded interface | every composite type |
| `typeNotInHeap` | the element of an array, a field | the array, the struct. Not to a pointer or a slice: *they* are in the heap |
| `typeNoalg` | what is pointed to | the pointer, whose class is then `NOALG` from the beginning |

A part can be a named type whose meaning is not known yet, as the next section shows, and its flags may come later. For `typeNotInHeap` this is made good: working out the size of an array or a struct sets the flag once more, from its parts as they are then.

The types of the language are made when the back end starts, and are never made again:

| Types | Package |
| --- | --- |
| the kinds 1 to 16 and `string`, by the names that Go has for them: `int8` to `uint64`, `int`, `uint`, `uintptr`, `complex64`, `complex128`, `float32`, `float64`, `bool`, `string` | `go.builtin` |
| `byte`, of the kind `TUINT8`, and `rune`, of the kind `TINT32`: records of their own beside `uint8` and `int32`, so that messages can use the word of the program | `go.builtin` |
| `any`, a name for an interface without methods | `go.builtin` |
| `error`, an interface with the method `Error() string`. The symbol of the method belongs to the package that is compiled, like that of every exported method | `go.builtin` |
| `comparable`, an interface without methods. It serves only to limit type parameters, so no value has this type | `go.builtin` |
| `Pointer`, of the kind `TUNSAFEPTR` | `unsafe` |

## Named types

```gloss
struct Node {
	at: Point,
	next: ?*Node,
	near: List<Node>,
}
```

To make the struct one needs its fields, for `next` one needs `*Node`, and for that `Node` itself, which is not there yet. So a named type is made in two steps, and is known by its name between them.

```pseudo | Reading the named type with the symbol s. hold and release put the working out of sizes off: see the next chapter.
readNamed(s):
    if s has a declaration:
        return its type
    t <- a record of the kind TFORW,
         with underlying = t
    if s is in go.shape:
        set typeIsShape and typeHasShape
    if s is an instance, and one of its
            arguments has a shape:
        set typeHasShape
    if s is "nih" of
            internal/runtime/sys:
        set typeNotInHeap
    make t the declaration of s
    hold()
    u <- read the type that s stands for
    setUnderlying(t, u)
    release()
    read the methods of t
    return t

setUnderlying(t, u):
    if u.kind = TFORW:
        append t to those waiting for u
        return
    waiting <- the types waiting for t
    copy from u to t: kind, extra, width,
        align, class, pointers, registers,
        underlying
    if u has typeNotInHeap: set it in t
    if u has typeHasShape: set it in t
    if t is an interface:
        copy both lists of methods
    for each w in waiting:
        setUnderlying(w, t)
```

The declaration is entered **before** the type that it stands for is read. When the reader meets `Node` again inside the fields, it finds the record, uses its address, and does not go in a second time. The record is filled later, in place, so all who hold the address see the kind change from `TFORW` to `TSTRUCT`.

The numbers are copied as they are. If `u` has no size yet, `t` has none after this either, and is worked out by itself when somebody asks. No type is read while a size is being worked out, so `u` is never in the middle of it. The other flags are not copied. For `typeNoalg` that makes no difference, since the compiler gives none of its own structs a name.

`t.extra` and `u.extra` are one address after this: the list of fields is shared by the name and the struct that it stands for. A named type does not get the methods of `u`, unless it is an interface. The waiting list is for a name that stands for another name which is itself being read.

A type that is declared in a function gets a `·` and a number after its name, `Point·1`, so that two functions may each have a `Point`. The instance of a generic type has its arguments in its name: `core.Option[*main.Node]` is one symbol, with these brackets. [[3.21]] says how the text is made.

{{dump backtype Node core.Option[int] in running/btypes.gl | near, core.Option[*main.Node] | `Node` after reading, and an instance of `Option`. The prelude's types belong to the package `core` in the back end.}}

## Shapes

One body of a generic function can serve several instances if their types look the same to the machine code. The type that stands for all of them is a **[[shape]]**: a named type in the package `go.shape`, which stands for the common [[underlying type]]. Its name is the [text for symbols](identity.md#three-texts-of-a-type) of that type, `go.shape.int` for example. If the text has more than 500 bytes, the name is 64 hexadecimal digits in its place: the hash of the text, which the next page has.

Two flags and an exception in the rules of identity are all that types know of shapes. Which types share one, and what is done with it, is the subject of [[3.21]].

## Types that only SSA has

An SSA value has a type too, and some values are no values of the language. For these there are records of the kinds from `TSSA` on. They never come from the unit, and they have no place in a struct.

| Name | Size | What it stands for |
| --- | --: | --- |
| `mem` | | the state of the memory. A store takes one and gives another, which keeps loads and stores in order |
| `flags` | | the result of a comparison in the processor's flags |
| `void` | | nothing |
| `invalid` | | a value that is not in use |
| `int128` | 16 | the product of two words |
| `vec128`, `vec256`, `vec512` | 16, 32, 64 | registers of vectors. Their alignment is 8 |
| `mask` | 8 | a register that selects parts of a vector |

A tuple, `TTUPLE`, is two types, for an operation with two results; if one of them is `mem`, it is the second. `TRESULTS` is the types of all results of a call, with `mem` as the last. The pass that puts results into registers asks these for their parts by number, as if they were structs. These records are compared by their address, and a tuple by its parts. [[4.1]] has the rest.

## Testing your own

Print each type that your reader makes with its fields, and compare with the figures on this page, which come from the released back end. Then take harder ones: two types that contain each other, a type declared in two functions, a struct with a field `x` from another package beside one with your own `x`, and a path with a dot in its last part. The names that you make are the names of symbols in the object file, so a program that prints values with `fmt.println` shows whether they are right:

```text
gloss build -a -o prog -gcflags=-S main.gl
```

prints a line for each symbol, and those that begin with `type:` are the descriptors.
