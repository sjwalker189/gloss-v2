title: When two types are one
tab: Type identity
need: Required: identity, the text for symbols and its hash. The order by which the passes sort can be any other.
chapter: 3.13
place: 2
search: How the Gloss back end decides that two type records are the same type, by the rules for names, fields and shapes and with cycles; the three texts of a type, for messages, for reflection and for symbols; the hash made from the last one; and the two orders in which types and names are sorted.

{{check btypes-pairs}}
| One type | Another | Identical | Strictly |
| --- | --- | --- | --- |
| `Array<Point, 3>` | `Array<Point, 3>` | yes | yes |
| `Point` | `{x: i32, y: i32}` | no | no |
| `Point` | `kit.Point` | no | no |
| `Meters` | `Feet` | no | no |
| `{x: i32, y: i32}` | `{y: i32, x: i32}` | no | no |
| `{x: i32}` | `{x: i32 "cm"}` | no | no |
| `byte` | `u8` | yes | yes |
| `any` | `interface {}` | yes | yes |
| `int` | `i64` | no | no |
| `fn(Point) f64` | `fn(Point) f64` | yes | yes |
| `Point` | `shape of Point` | yes | no |
| `{x: i32, y: i32}` | `shape of Point` | yes | no |
| `Meters` | `shape of f64` | yes | no |

The array of three points is a parameter of one function and a local variable of another. The back end has read it twice, and there are two records. The descriptor for it must be there once, a value of the one may be stored in a variable of the other, and `match` on a type has to find the same number for both. So the back end needs a rule for when two records are **identical**, and names for types that agree with that rule in every package.

## Identity

A type with a name is identical to itself only. There is one record for each symbol, so the addresses decide. Without a name the parts decide: two types are identical if they are of one kind and their parts are, one by one.

```pseudo | Are the types a and b identical? tags and strict are said below. assumed is a set of pairs that is shared by all the calls that one question leads to, and empty at first.
identical(a, b):
    if a and b are one record: return true
    if either is nothing,
            or a.kind /= b.kind:
        return false
    if a or b has a name:
        if strict, or neither has a shape:
            return special(a, b)
        if a.kind is not func, slice,
                array, struct, chan, map
                or interface:
            return true
    if (a, b) is in assumed: return true
    add (a, b) to assumed
    compare the parts, see the table
```

```pseudo | Types with a name that are identical to another record: nothing but these.
special(a, b):
    if both are of uint8 and byte:
        return true
    if both are of int32 and rune:
        return true
    if one is any, and the other is
            unnamed and an interface
            without methods:
        if strict, and the other
                has a shape:
            return false
        return true
    return false
```

| Kind | What has to be the same |
| --- | --- |
| pointer, slice | the elements |
| array | the number, the elements |
| channel | the direction, the elements |
| map | the keys, the elements |
| function | how many parameters and how many results; whether the last parameter takes any number of values; each parameter and each result. **The receiver is not compared** |
| struct | how many fields; for each the symbol, whether it is embedded, the type, and, if `tags` is set, the note |
| interface | how many methods, embedded ones among them; for each the symbol and the type, in [the order of methods](#the-order-of-methods) |
| a constant without a type | nothing: they are all one |

"The same symbol" means the same address. By the rule for exported names, an `x` of another package is another field, and an `X` is not.

The names of the special cases are other words for one type, and [exist for the sake of messages](types.md#making-a-type).

Three questions use the same steps:

| Question | `tags` | `strict` | Asked for |
| --- | --- | --- | --- |
| identical | yes | no | nearly everything |
| identical but for notes | no | no | conversions between structs |
| strictly identical | yes | yes | whether a conversion must stay in the tree, and checks of the reader |

### Shapes

A shape stands for several types. In the body of a generic function that is compiled for the shape `go.shape.int`, a variable of the shape is assigned to one of the type `int`, and the back end has to allow this though both have a name. So, unless the question is strict, a type in which there is a shape is compared by what it is made of, and not by its name. If the kind has no parts, like `int`, or is a pointer, the kind alone decides.

### Cycles

`Node` contains `*Node`. Going into the parts still ends, since `Node` has a name, and two names are compared without going in. Only shapes open named types up. An instance `Tree[go.shape.int]` that contains a pointer to itself is compared with `Tree[int]` field by field, and arrives at the same pair again. That is what `assumed` is for: a pair that is being compared already counts as identical. If the two differ anywhere, some other part of the comparison finds it.

A pointer to a type with a shape does not get that far, by the rule before, if the pointer itself has a name. An unnamed pointer does.

## Three texts of a type

A type is written in three ways:

{{check btypes-texts}}
| Type | For symbols | For reflection | For messages |
| --- | --- | --- | --- |
| `Point` | `main.Point` | `main.Point` | `Point` |
| `kit.Point` | `acme/kit%2ev2.Point` | `kit.Point` | `kit.Point` |
| `other.Point` | `other/kit.Point` | `kit.Point` | `kit.Point` |
| `local Point` | `main.Point·1` | `main.Point` | `Point` |
| `{x: i32, Y: byte}` | `struct { main.x int32; Y uint8 }` | `struct { x int32; Y uint8 }` | `struct { x int32; Y byte }` |
| `{x: i32 "cm"}` | `struct { main.x int32 "cm" }` | `struct { x int32 "cm" }` | `struct { x int32 "cm" }` |
| `List<any>` | `[]interface {}` | `[]interface {}` | `[]any` |
| `Map<string, *Point>` | `map[string]*main.Point` | `map[string]*main.Point` | `map[string]*Point` |
| `Array<u8, 4>` | `[4]uint8` | `[4]uint8` | `[4]uint8` |
| `fn(Point, i32) (f64, bool)` | `func(main.Point, int32) (float64, bool)` | `func(main.Point, int32) (float64, bool)` | `func(Point, int32) (float64, bool)` |
| `interface {Area() f64; at(Point)}` | `interface { Area() float64; main.at(main.Point) }` | `interface { Area() float64; main.at(main.Point) }` | `interface { Area() float64; main.at(Point) }` |
| `chan error` | `chan error` | `chan error` | `chan error` |
| `comparable` | `go:builtin.comparable` | `comparable` | `comparable` |

The first is the **text for symbols**. The descriptor of a type is the symbol `type:` with this text after it. Two packages that use `List<Point>` each write the descriptor `type:[]main.Point`, and the linker keeps one of them. If they wrote it differently, the program would have two types where the language has one, and a `match` would miss. If two types had one text, one would take the place of the other.

So this text has to follow the rule of identity: **two types are strictly identical if and only if their texts for symbols are equal**. There are two exceptions among the types that a program can have, and the back end avoids both. The receiver of a method is written, though it is not compared: such a type is never asked for its descriptor. And an interface without methods in which a shape is embedded is written like `any`, though it is not strictly identical to it.

The second text is what the program itself shows, when `println` prints a type. It has the short name of each package, and so two types can have the same. The third is for the messages of the compiler.

```pseudo | Writing the type t. mode is symbols, reflection or messages. qualify(p) is below. An unknown kind stops the compiler.
text(t, mode):
    if mode is not messages:
        byte, rune, any: write as uint8,
            int32, interface {}
    if t is a type of the language, not
            comparable:
        write its name, nothing before it
        return
    if t has a name:
        name <- its name
        if mode is not symbols, and name
                ends in "·" and any number
                of digits, or none:
            cut "·" and those digits off
        write qualify(its package), name
        return
    by the kind of t:
    pointer:  "*", text(element)
    slice:    "[]", text(element)
    array:    "[", number, "]",
              text(element)
    map:      "map[", text(key), "]",
              text(element)
    channel:  "chan ", "chan<- " or
              "<-chan ", text(element)
    function: receiver(t), "func",
              signature(t)
    struct:   see below
    interface: see below

signature(t):
    list(parameters)
    one result:     " ", text(its type)
    several:        " ", list(results)

list(l):
    "(", the types of l with ", "
    between them, ")"
    the last parameter of a variadic
    function: "...", text(its element)
```

- `rawptr` is written `unsafe.Pointer` in all three. `comparable` is treated like any type with a name, but has no descriptor.
- **The array that stands for a constant argument** is written as the constant. It is an array whose element is an unnamed struct with one field. If the field is called `Const$int`, the text is the length in decimal digits, `3`. If it is called `Const$bool`, the text is `false` for the length 0 and `true` for any other.
- A channel that sends and receives, whose element is an unnamed channel that only receives, has the element in parentheses: `chan (<-chan int32)`.
- `receiver(t)` is nothing if the function has none, and otherwise `method`, the list with the receiver, and a space.

`qualify(p)` is the package with a dot after it:

| Text | `qualify(p)` |
| --- | --- |
| for symbols | the [prefix](types.md#names-and-packages) of `p`, and a dot |
| for reflection | the name of `p`, and a dot |
| for messages | nothing if `p` is the package that is being compiled; else the name of `p`, and a dot |

If `p` has an empty name, the last two write nothing, not even the dot.

```pseudo | The fields of a struct, and the methods of an interface in their order. No field: "struct {}". No method: "interface {}".
struct:
    "struct {"
    for each field f:
        ";" if it is not the first
        " ", name(f), text(f.type)
        if f has a note:
            " ", the note in quotes
    " }"

name(f):
    n <- f's name
    if n is not exported,
            and mode is not reflection:
        n <- qualify(f's package), n
    if f is not embedded: return n, " "
    if mode is not symbols: return ""
    e <- the type of f, or its element
         if it is a pointer
    if e has the name of f, and is of the
            same package or exported:
        return ""
    return n, " = "

interface:
    "interface {"
    for each method m:
        ";" if it is not the first
        " "
        if m's name is not exported:
            p <- the package of m's name
            if mode is reflection:
                write qualify(p)
            else:
                write prefix(p), "."
        m's name, signature(m)
    " }"
```

The two differ in messages: `x` of the package that is compiled is `x` in a struct and `main.x` in an interface. For reflection it is the other way round: a field has no package before it, and a method has.

An embedded field is written as its type alone. If the field has another name than the type, because the type was reached through another name, the text for symbols has both with ` = ` between them, `Int = int`. This form does not exist in the language, and that is why it is used: it can be taken for nothing else. A pointer that is embedded has no name of its own. The front end sees to it, and the back end stops if one has.

The quotes are those of a Gloss string literal. The first line that fits decides:

| Character | Written |
| --- | --- |
| `"` and `\` | with a `\` before it |
| a letter, mark, number, punctuation or symbol of Unicode (categories L, M, N, P, S), or the space 20 hex | as it is |
| 07 to 0d hex | `\a`, `\b`, `\t`, `\n`, `\v`, `\f`, `\r` |
| below 20 hex, and 7f hex | `\x` and two hexadecimal digits: `\x01` |
| a byte that is not a part of UTF-8 | the same: `\xff` |
| below 10000 hex | `\u` and four: `\u200b` |
| any other | `\U` and eight: `\U000e0001` |

A type that contains itself does not lead to endless text, because a name is written and not opened. One message writes a named type by what it stands for, "type ... larger than address space", and inside that text the type itself is written as `@` and the offset where its text begins.

## The hash

`match` on a type compares numbers first. Each descriptor has 32 bits made from its text for symbols, and so has each arm in the compiled code:

```pseudo | The hash of a type. sha256 is the usual function, on the bytes of the text.
h <- sha256(text(t, symbols))
h[0] <- h[0] xor ff hex
return h[0] | h[1] << 8 | h[2] << 16
       | h[3] << 24
```

{{check btypes-hashes}}
| Type | Text | Hash |
| --- | --- | --- |
| `Point` | `main.Point` | `6ed9712d` |
| `f64` | `float64` | `6ca6d294` |
| `*kit.Point` | `*acme/kit%2ev2.Point` | `573622ee` |

The first byte is changed so that the result is not a SHA-256 that another program might take for one of its own. The same changed hash, with all its 32 bytes, is the name of a shape whose text is too long.

Two types can have the same hash. After a hit the code compares the addresses of the descriptors, so this costs time and is not wrong.

A type with the flag `typeNoalg` in it has another descriptor, without a function to compare, so its symbol must be another: `noalg.` stands before the text.

## The order of methods

The methods of an interface are kept in one order, whatever the order in the source, and the [[interface table]] has the functions in that order. The methods of a named type are sorted by the same rule. The runtime goes through both lists at once when it looks whether a type has all methods of an interface, so the order is a part of the contract with it.

```pseudo | Whether the symbol a comes before b.
exported names come first
then by the name, byte by byte
then, for names that are not exported,
    by the path of the package,
    byte by byte
```

For an interface that embeds others:

```pseudo | All methods of the interface t, worked out with its size. P is the size of an address.
all <- the methods written in t
for each embedded type e, in order:
    skip it if it is no interface
    for each method m of all(e):
        if all has the symbol of m:
            the types must be identical,
            or it is an error
        else:
            append m to all
sort all
give the i-th, from 0, the offset i * P
```

Embedded types are first sorted by the symbols of their types, those without a name in front. This changes nothing in the result, only which of two errors comes first.

## The order of the passes

Some passes sort values by their type, to have equal ones side by side. For them a third function says "less", "equal" or "greater". Any order would do. This one is made to be quick, and it is given because it decides in which order values stand after a sort.

```pseudo | Comparing the types a and b. The first difference decides.
the same record: equal
the number of the kind
byte and uint8, rune and int32: equal
any and an interface without methods,
    with a name or without: equal
if one has a name, or both:
    a type without a name is less
    then by the names, and it is decided
by the parts, a smaller number is less:
    pointer, slice: the elements
    array:   the number, the elements
    channel: the direction, the elements
    map:     the keys, the elements
    function: the numbers of receivers,
             parameters and results; one
             that is not variadic is less;
             each receiver, parameter and
             result
    struct:  for each field: one that is
             not embedded is less; the
             note, byte by byte; the
             name; the type; and at last
             fewer fields are less
    interface: for each method the name,
             the type; and at last fewer
             methods are less
```

The rule for `any` is wider than that of `special`, where the other interface must not have a name. So this is no order in the strict sense: `any` is equal to each of two named interfaces without methods, and those two are not equal to each other. A sort may leave such types in any sequence. By the comment of the source, which asks for consistency, that is a mistake. No harm of it is known: all these types have one layout and one comparison class.

Two names are compared by the length of the text, then by the length of the packages' prefixes, then by the prefixes, and then by the text. Lengths come first because comparing them is one instruction.

A struct that is the [group of a map](../maps/groups.md) is greater than any other. The types of SSA are compared by the length of their names and then by the names, a tuple by its two parts, and a list of results first by its length.

## What it costs, and what can wait

`identical` is asked for every assignment, and nearly always the first line answers. The text of a type is made anew each time and then looked up in a table of texts, so that equal ones are one string. A name of an instance has the texts of all its arguments in it, so names of generic types grow quickly: that is what the limit of 500 bytes for shapes is about.

A first version needs `identical` without shapes, the text for symbols and the hash. It can use the text for symbols in messages too. If you have no shapes, you have no use for `assumed` and for the strict question.

## Testing your own

Make a few hundred types at random with few names, few packages and small numbers, so that equal ones are frequent, and ask for each pair whether the two are identical, and whether their texts are equal. The answers must agree. The site's check does this with a program written from these pages and with the back end's own functions, for 42 sets of more than 200 types, and compares all three texts and the hash. For the types of a program, the symbols that `gloss build -a -o prog -gcflags=-S main.gl` prints begin with `type:` and end in the text. The four bytes of the hash are at the offset 16 of each: they are the field `Hash` of [the descriptor](../ref/descriptors.md).
