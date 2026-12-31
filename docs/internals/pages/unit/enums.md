title: How an enum is laid out
tab: Enums as structs
search: How the Gloss compiler lays out an enum in memory: a struct with slots that the variants share and a tag byte behind them. The page gives the rule by which a payload finds its slots, the notes on the fields, boxed variants and the field that forbids comparing, exact enough to get the same struct for every enum.
need: Required. The rule may be another one, as long as all who read an enum's memory know it. To work together with Gloss's own back end and runtime it has to be this one.
chapter: 3.2
place: 1

{{dump unitsite laid Shape | _tag | The struct that takes the place of `Shape`: its fields, their types, and the notes on them.}}

`Shape` is either a `Circle` with one number or a `Rect` with two. No machine has such a type, and the [[back end]] of the compiler has none either. It knows structs, arrays, pointers and numbers. So before the checked program is handed on, each enum is replaced by a struct that can hold any of its variants.

The simplest such struct has a field for every value of every variant, and a number that says which variant is meant. A `Shape` would then have three `f64` and the number, though never more than two of them are used at a time. An enum with thirty variants would be mostly empty. Languages such as C let the variants lie on top of each other instead, and the same eight bytes are once a number and once an address. Gloss cannot do that: its [[garbage collector]] has to know from the type alone which words of memory are addresses, whatever variant is there.

So variants share memory, but only where the kind of value is the same. A shared place is a **[[slot]]**. The number that says which variant it is, the **[[tag]]**, is behind the slots. It is one byte, unless there are more than 256 variants.

```layout 24 | A `Shape` in memory. A `Circle` uses the first slot only.
8 _0 : `r` of a `Circle`, `w` of a `Rect`
8 _1 : `h` of a `Rect`
1 _tag : 0 for `Circle`, 1 for `Rect`
7 - : empty, so that the size is a multiple of 8
```

The order of the fields is part of the agreement. The tag of an enum is its *last* field, where a tag of one byte costs the least. The sizes and offsets follow from the [rules for structs](../backtypes/types.md), and this chapter says nothing about them.

## What comes in

The [[checker => 2.18]] has left a record for each type. For an enum it is this:

| Record | Fields |
| --- | --- |
| `Enum` | `variants`, in the order of the declaration |
| `Variant` | `name`; `kind`: `Unit` without values, `TupleVariant` for `Num(i64)`, `StructVariant` for `Circle(r: f64)`; `fields`; `boxed` |
| `Var`, a field | `name`, `typ`, `pub`, `pkg`, `pos`, `embedded`, and `tag`, a text that goes with the field |

`boxed` was decided by [[2.8]]: a variant that contains its own enum by value, such as `Add(a: Expr, b: Expr)`, would be infinitely large. Its values are stored apart, and the enum has their address.

What comes out is a list of fields. The text of a field, here `gloss:"variant,1,2"`, is its **note**. It is stored like any note that a program puts behind a field. By these notes the back end, reflection and the debugger see that the struct is an enum, and find the values again.

## How to read the pseudocode

The pseudocode of chapters 3.2 to 3.4 is one program, and the site's check runs it beside the compiler. It is written like [that of chapter 2.10](../operands/modes.md#how-to-read-the-pseudocode), with these additions:

| Written | Meaning |
| --- | --- |
| `Var(name: n, typ: t)` | a new record of the kind `Var`. A field that is not given is read as `none`, `""`, false or an empty list, whatever fits |
| `TypeBasic`, `Unit`, `F64` | a word with a capital letter stands for itself: a kind, a code, a section of the file |
| `a, b <- f(x)` | `f` returns two values |
| `l[2:]`, `s[:4]` | a part of a list or of a text, from the place 2 or up to the place 4; a place behind the end means the end |
| `x in l`, `k in m` | whether the list has it; whether the map has the key. `m[k]` is `none` if it has not. A record is the same key only as itself: another record with the same contents is not found |
| `'gloss:"enum"'` | a text in which `"` is a character like others |
| `next`, `stop "why"` | goes to the next turn of the loop; gives up with a message |
| `-1 + 1` | numbers without limits |

What stands at the margin with `<-` is a variable for the whole run. Words that the three chapters do not define are in a table on the page that needs them first. These are the ones for the layout:

{{check unitsite-words}}
| Word | What it gives | Where |
| --- | --- | --- |
| `size(l)`, `upTo(n)`, `larger(a, b)` | how many; the numbers from 0 to `n - 1`; the larger number | |
| `basic(K)` | the one record of a basic type: `basic(U8)` is the same each time | [[2.1]] |
| `void()` | the one record of the type `void`, a struct without fields. A `Struct()` made in the pseudocode is another record | [[2.1]] |
| `under(t)` | the type under `t`: what a declared type stands for, and what an alias does. For a type parameter it is that of its constraint | [named types](../types/named.md) |
| `identical(a, b)`, `isComparable(t)` | whether two types are one; whether `t` has `==` | [[2.3]] |

## What a value needs

A slot is typed. To let more variants share it, some types are first replaced by a common one. So a value asks for one slot of a certain type, or for two if it is a string that is taken apart:

```pseudo | The slots that a value of the type t asks for. split says that a string may be taken apart.
slotTypes(t, split):
    u <- under(t)
    k <- if u is Basic: u.kind else: ""
    if u is Pointer or k = UnsafePointer:
        return [basic(UnsafePointer)]
    if k in [Int, Uint, I64, U64,
            Uintptr]:
        return [basic(U64)]
    if k = String and split:
        return [basic(UnsafePointer),
                basic(U64)]
    if u is Struct or Array:
        return [u]
    return [t]
```

- **All pointers ask for a `rawptr`.** To the collector an address is an address, whatever it leads to. A function, a map and an interface are not taken for pointers here, though the first two are one address too. They have slots of their own type.
- **Whole numbers of a word ask for a `u64`.** The bits of an `int` are kept as they are. Smaller numbers, `bool` and `f64` are not changed: a slot for `i32` is shared by `i32` only.
- **A named struct or array becomes what it stands for.** If `Point` and `Size` are both `{x: f64, y: f64}`, they share a slot.
- **A string is an address and a length**, so it can be one `rawptr` and one `u64`, if such slots are there.

## Finding the slots

The last point needs care. If a string is always taken apart, an enum with nothing but strings gets twice as many fields for nothing. So a string is taken apart only if other variants need the two slots anyway. This is known after counting how many addresses and how many words the most demanding variant has. Strings are not counted.

```pseudo | How many addresses and words a variant needs, strings not counted.
count(v):
    if v.boxed:
        return 1, 0
    pointers <- 0
    words <- 0
    for f in v.fields:
        a <- slotTypes(f.typ, false)[0]
        if a = basic(UnsafePointer):
            pointers <- pointers + 1
        else if a = basic(U64):
            words <- words + 1
    return pointers, words
```

```pseudo | The slots of an enum, and the places of each variant's values.
layOut(t):
    mostP <- 0
    mostW <- 0
    for v in t.variants:
        p, w <- count(v)
        mostP <- larger(mostP, p)
        mostW <- larger(mostW, w)
    slots <- []
    places <- []
    for v in t.variants:
        append place(v, slots, mostP,
                mostW) to places
    apart <- any(v.boxed for v
            in t.variants)
    return Layout(slots: slots,
            places: places,
            noeq: apart
                and not isComparable(t))
```

The variants are placed in the order of their declaration. Each begins with all slots unused, and each value takes the *first* unused slot of its type. If there is none, a new slot is made at the end, and all later variants can use it.

```pseudo | The places of a variant's values: for each value the number of its slot, or of its two slots. The slots count from 1, since the field 0 of the struct is another one. slots gets longer.
place(v, slots, mostP, mostW):
    used <- {}
    if v.boxed:
        return [[slotFor(slots, used,
                basic(UnsafePointer))]]
    p, w <- count(v)
    out <- []
    for f in v.fields:
        need <- slotTypes(f.typ, false)
        halves <- slotTypes(f.typ, true)
        if size(halves) = 2
                and p < mostP
                and w < mostW:
            need <- halves
            p <- p + 1
            w <- w + 1
        append [slotFor(slots, used, a)
                for a in need] to out
    return out

slotFor(slots, used, a):
    for i from 0 to size(slots) - 1:
        if i not in used
                and identical(slots[i],
                a):
            used[i] <- true
            return i + 1
    append a to slots
    used[size(slots) - 1] <- true
    return size(slots)
```

`p` and `w` begin with what the variant needs by itself. As long as it stays below what some other variant needs, there is a slot that would lie empty, and the next string is taken apart. The strings are tried from the left. Note that both have to be free: with an address slot alone, the string remains whole.

{{check unitsite-slots}}
| Declared | Slots | Notes of the variants |
| --- | --- | --- |
| `enum Shape { Circle(r: f64), Rect(w: f64, h: f64) }` | `f64` `f64` | `variant,1` `variant,1,2` |
| `enum Side { Left, Right }` | | `variant` `variant` |
| `enum E { A(n: int), B(x: u64), C(n: i32) }` | `u64` `i32` | `variant,1` `variant,1` `variant,2` |
| `enum E { A(s: string), B(n: int) }` | `string` `u64` | `variant,1` `variant,2` |
| `enum E { A(s: string), B(p: *int, n: int) }` | `rawptr` `u64` | `variant,1+2` `variant,1,2` |
| `enum E { A(s: string, t: string), B(n: int, p: *int) }` | `rawptr` `u64` `string` | `variant,1+2,3` `variant,2,1` |
| `enum E { A(p: *int, s: string), B(q: *int, n: int) }` | `rawptr` `string` `u64` | `variant,1,2` `variant,1,3` |
| `struct P { x: i32 } struct Q { x: i32 } enum E { A(p: P), B(q: Q) }` | `{x: i32}` | `variant,1` `variant,1` |
| `enum E { A(l: List<int>), B(l: List<string>) }` | `List<int>` `List<string>` | `variant,1` `variant,2` |
| `enum E { A(f: fn()), B(p: *int) }` | `fn()` `rawptr` | `variant,1` `variant,2` |

In the seventh row the string stays whole: `A` needs an address for `p`, and no variant needs two.

First fit is not always the smallest. In `enum E { A(a: u8, n: int), B(m: int, c: u8, d: u8) }` the slots are `u8`, `u64` and `u8`, and the byte in front costs eight. Sorting the slots by size would save that, and would be allowed: nothing but the notes and the numbers in them says which slot is whose. The compiler does not do it.

## Boxed variants

A boxed variant needs one slot, a `rawptr`, for the address of its values. The values themselves are a struct or a tuple in the heap. In the note the `*` tells that slot 1 is not the value but leads to it:

{{check unitsite-slots}}
| Declared | Slots | Notes of the variants |
| --- | --- | --- |
| `enum Expr { Num(n: i64), Add(a: Expr, b: Expr) }` | `u64` `rawptr` | `variant,1` `variant,*2` |
| `enum Path { End, Step(s: string, rest: Path) }` | `rawptr` | `variant` `variant,*1` |

A boxed variant counts as one address and no word. That is why `Num(s: string)` beside a boxed variant still stays whole.

**The field that forbids `==`.** A struct can be compared if all of its fields can. The `Tree` in the table below cannot be compared, because a `Leaf` has a list and lists have no `==`. The struct has a slot of the type `List<int>`, so here the back end would see it by itself. But if the list is in a boxed variant, the struct has only its address, and addresses can be compared. The struct would then pass for comparable, for example as the key of a map behind an `any`, and two equal trees would be different keys. So if an enum has a boxed variant and [no `==`](../relations/comparable.md), it gets a field `_noeq` in front of the tag. Its type is an array of no functions: it has no size, and functions cannot be compared.

{{check unitsite-slots}}
| Declared | Slots | Notes of the variants |
| --- | --- | --- |
| `enum Tree { Leaf(l: List<int>), Fork(a: Tree, b: Tree) }` | `List<int>` `rawptr` | `variant,1` `variant,*2` `_noeq` |

## The struct

```pseudo | The fields that an enum is replaced by.
enumFields(t):
    l <- layOut(t)
    all <- []
    for i from 0 to size(t.variants) - 1:
        v <- t.variants[i]
        p <- payload(v)
        if v.boxed:
            p <- Pointer(elem: p)
        append Var(name: v.name, typ: p,
                tag: tagOf(v,
                l.places[i])) to all
    all <- Array(len: 0,
            elem: Struct(fields: all))
    out <- [Var(name: "_", typ: all,
            tag: 'gloss:"variants"')]
    for i from 0 to size(l.slots) - 1:
        append Var(name: "_" + i,
                typ: l.slots[i]) to out
    if l.noeq:
        never <- Array(len: 0,
                elem: Signature())
        append Var(name: "_noeq",
                typ: never) to out
    append Var(name: "_tag", typ: tagType(
            size(t.variants)),
            tag: 'gloss:"enum"') to out
    return out

tagType(n):
    if n > 256:
        return basic(U32)
    return basic(U8)

payload(v):
    if v.kind = Unit:
        return void()
    if v.kind = TupleVariant:
        return Tuple(elems:
                [f.typ for f in v.fields])
    return Struct(fields: v.fields)

tagOf(v, places):
    s <- 'gloss:"variant'
    if v.boxed:
        return s + ",*" + places[0][0]
                + '"'
    for p in places:
        s <- s + "," + p[0]
        if size(p) = 2:
            s <- s + "+" + p[1]
    return s + '"'
```

**The first field takes no room.** Its type is an array of length 0, and the element of this array is a struct with a field for each variant: the name, the type of its values, and the note. The slots alone would not tell that slot 1 is once a `*Node` and once a `*Point`, or what the variants are called. `fmt` needs both to print `Rect(w: 1, h: 2)`, and so does a [[reader of export data => 3.4]] that has to restore the enum.

The type of a variant's values is the empty struct for `Unit`, a tuple for `TupleVariant`, and a struct with the names for `StructVariant`. The parts of a note are separated by commas: `variant`, then for each value the number of its slot, or two numbers with a `+`. For a boxed variant there is one part, `*` and the slot. In the source the whole note is `gloss:"variant,1,2"`, and the tables leave the frame out.

The names `_0` and `_tag` are not `pub`, and no program can write them: the checker sees the enum and not the struct.

## Why like this

- **Why not the smallest struct?** All who look into memory have to find the same slots: the code that builds a value, `match`, the functions that [[compare => 3.28]] and [[hash => 3.38]], reflection, the debugger, assembly that is called with an enum. A rule that is one pass over the variants is easily the same everywhere, and most of these places do not even apply it: they read the notes.
- **Why a tag of one byte?** Hardly any enum has more than 256 variants, and with a larger tag the structs around an enum would grow. But an enum with 257 has to be right too, or be *refused*: in one byte the number 256 is 0, and the last variant is taken for the first. Gloss gives such an enum a tag of four bytes. All who read a tag take its size from the type of the field, so nobody else needs to know the rule.
- **Why the tag last?** The slots then begin at offset 0, and an enum of one pointer can [become this pointer](sums.md#when-an-enum-is-one-pointer) by losing the tag, with nothing moved.

If two parts of a compiler disagree on a slot, the error is seldom a crash at the place. A `Rect` is printed with `h` as its width, or the collector follows a number.
