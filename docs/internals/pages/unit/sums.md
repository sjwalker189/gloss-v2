title: Generic enums, unions and tuples
tab: Unions and tuples
search: How generic enums, Option of a pointer, unions and tuples are laid out by the Gloss compiler, how a value of a variant is made and tested, what else in the toolchain relies on the layout, what the layout costs, and how to test your own.
need: Required, like the page before. Unions and tuples may wait until you compile programs that have them; Option and Result are enums, and nothing works without them.
chapter: 3.2
place: 2

The [page before](enums.md) lays out one enum that is known to the last field. This one has what is left: enums with type parameters, unions, tuples, and what is done with the struct afterwards.

## A generic enum is laid out once

`Option<T>` is declared once, in the [[prelude]], and used with hundreds of types. Its layout is made for the declaration, with `T` still open, and every instance has the same slots with its own type put in:

{{check unitsite-slots}}
| Declared | Slots | Notes of the variants |
| --- | --- | --- |
| `enum Maybe<T> { No, Yes(x: T) }` | `T` | `variant` `variant,1` |
| `enum Both<T> { A(x: T), B(y: T, n: int) }` | `T` `u64` | `variant,1` `variant,1,2` |
| `enum Two<A, B> { Fst(a: A), Snd(b: B) }` | `A` `B` | `variant,1` `variant,2` |
| `enum Ref<T> { Here(p: *T), Name(s: string, n: int) }` | `rawptr` `string` `u64` | `variant,1` `variant,2,3` |

A type parameter that may be several types asks for a slot of its own type, and is equal only to itself. So a `Two<int, int>` has two slots of a word, though `enum Num { Fst(a: int), Snd(b: int) }` has one. It looks like waste, and it has to be so. The code of a generic function is [[compiled once for several instances => 3.21]] or once in general form and then filled in. In both cases a `match` on `Two<A, B>` was translated when `A` and `B` were not known, with the slots 1 and 2. If the instances were laid out anew, a function that knows it has a `Two<int, int>` would look elsewhere than the generic one that built it.

If the constraint is one type, there is nothing open. `under(T)` is what this type stands for, and `slotTypes` goes on with that. The value can share a slot, and a string can be taken apart:

{{check unitsite-slots}}
| Declared | Slots | Notes of the variants |
| --- | --- | --- |
| `enum E<T *int> { A(p: T), B(q: *int) }` | `rawptr` | `variant,1` `variant,1` |
| `struct P { x: i32 } enum E<T P> { A(p: T), B(q: P) }` | `{x: i32}` | `variant,1` `variant,1` |
| `enum E<T string> { A(p: T), B(q: *int, n: int) }` | `rawptr` `u64` | `variant,1+2` `variant,1,2` |
| `enum E<T ~string> { A(p: T), B(q: *int, n: int) }` | `T` `rawptr` `u64` | `variant,1` `variant,2,3` |

With a `~` the constraint is an interface with a list of types, and the parameter has its own slot again.

`Result<T, E>` has no constraints: `Ok` in slot 1 and `Err` in slot 2, even for a `Result<string, string>`.

**For the writer it means:** ask for the layout of the declaration, never for that of the instance, and replace the types of the slots. If your compiler has the variants of `Two<int, int>` at hand as an enum of its own, it is easy to call `layOut` on that by mistake. All tests with one type parameter still pass.

## When an enum is one pointer

`?*Node`, an `Option` of a pointer, needs no tag: an address is never 0, so 0 can be `None`. This is not decided here. The struct that is written has the slot and the tag like all others, and the [back end removes the tag](../backtypes/pointers.md#an-enum-that-is-one-pointer) when it reads a struct of this form: two variants, the first without a value, the second with one slot, and this slot an address. For `Option<T>` that can only be known when `T` is.

## Unions

An `i64 | string` is one of its members, too. But the union is laid out differently: the tag comes first, and each member has a field of its own.

```pseudo | The fields of a union. Its members are in the order in which the checker keeps them.
unionFields(t):
    n <- size(t.members)
    if t.hasNil:
        n <- n + 1
    out <- [Var(name: "_tag",
            typ: tagType(n), pkg: builtin,
            tag: 'gloss:"union"')]
    mark <- 'gloss:"variant'
    if t.hasNil:
        append Var(name: "Nil",
                typ: void(), pkg: builtin,
                tag: mark) to out
    for i from 1 to size(t.members):
        append Var(name: "V" + i,
                typ: t.members[i - 1],
                pkg: builtin,
                tag: mark) to out
    return out
```

{{check unitsite-fields}}
| Type | Fields |
| --- | --- |
| `i64 \| string` | `_tag: u8` `V1: i64` `V2: string` |
| `int \| i64 \| *int` | `_tag: u8` `V1: int` `V2: i64` `V3: *int` |

If `nil` is written among the members, `int | nil`, its field comes first, whatever its place in the source, and the tag 0 means it.

The tag is the number of the field, counted from 0 after the tag. It has the [size of an enum's](enums.md), one byte up to 256 fields. If the value is a string, the tag of the first union in the table is 1, and `V1` holds zeros. Nothing is shared, so an `i64 | string` has 32 bytes where the enum would have 32 as well, but one with ten members has the sum of ten. This is the older of the two layouts, and unions are short. If you design your own, one layout for both is less work.

The names are the same in every package, and so are the fields' packages: they belong to `builtin`. The note of a member is `gloss:"variant` *without the closing quote*. The compiler writes it so, and all readers look only at how it begins.

Two packages that each write `i64 | string` mean one type, and a struct type is identical to another only if the names that are not exported come from the same package.

The members keep the order in which they were written, and that is why `string | i64` and `i64 | string` are [two types](../relations/identical.md). The checker lets a value of one be assigned to the other, and the back end then gets a conversion that tests the tag and builds the value anew.

## Tuples

```pseudo | The fields of a tuple.
tupleFields(t):
    return [Var(name: "F" + i,
            typ: t.elems[i],
            tag: 'gloss:"tuple"')
            for i in upTo(size(t.elems))]
```

{{check unitsite-fields}}
| Type | Fields |
| --- | --- |
| `(int, string)` | `F0: int` `F1: string` |
| `(u8, (f64, f64))` | `F0: u8` `F1: (f64, f64)` |

There is nothing to decide. The note is on *every* field, so that a struct that a program declares with the fields `F0` and `F1` is not taken for a tuple. `()` is no tuple of nothing but another way to write `void`, the empty struct. Nothing in the file could tell them apart, and so the checker does not either.

The functions with several results of the back end are not tuples. `fn f() (int, string)` returns one value, and it is this struct.

## Making a value

An expression such as `Shape.Rect(w: 1, h: 2)` becomes a composite value of the struct. The [[chapter on bodies => 3.5]] has the codes. What it says is this:

1. The field `_tag` gets the number of the variant, from 0 in the order of the declaration. Its number among the fields is that of the slots, plus one, plus one more if there is a `_noeq`.
2. For each value of the variant, in the order of the *variant's* fields: the field of its slot gets the value. If the type of the slot is not that of the value, it is converted. No conversion of this kind changes a bit.
3. A string in two slots is computed once and kept. One slot gets its address, the other its length.
4. For a boxed variant, the values are built as a struct in the heap, and the slot gets the address. A variant that is boxed always has a value.
5. All other slots stay zero.

The fifth step is not for beauty. A slot of the type `rawptr` with an old number in it would be followed by the collector.

If the values have effects, they have to happen in the order of the call, which can differ from that of the fields: `Rect(h: f(), w: g())` calls `f` first. The writer of bodies [[hoists them => 3.6]] before.

For a union, `_tag` gets the member's number and one field gets the value.

A `match` compares `_tag` with a constant for each arm, and then reads the slots, with the same conversions backwards. [[3.7]] does this. `x is T` for a union is one comparison.

## Who relies on the layout

A change of the layout has to be made in all of these at once:

{{check unitsite-relies}}
| File | What it does with the struct |
| --- | --- |
| `compiler/lib/unified/enum.gl` | makes it, as on these pages |
| `compiler/lib/unified/export.gl` | makes the fields of unions and tuples, and writes all of them |
| `compiler/lib/importer/importer.gl` | turns it back into an enum, a union or a tuple |
| `compiler/lib/backend/types/gloss.gl` | takes away the tag of an enum that is one pointer, and names the types |
| `compiler/lib/backend/reflectdata/gloss_deep.gl` | makes the functions that compare and hash boxed values |
| `compiler/lib/backend/ssa/value.gl` | keeps a small enum or tuple in registers |
| `compiler/lib/backend/inline/inl.gl` | allows a larger body for functions that return one |
| `compiler/lib/backend/link/ld/dwarf.gl` | tells the debugger about variants |
| `runtime/lib/typetext.gl` | writes the name of the type |
| `std/lib/fmt/gloss.gl` | prints the value as it is written in a program |

There are also places that no search for `gloss:"` finds, because they have the numbers in them: the runtime makes an `Option` and a `Result` by hand [where it must](../contract/records.md), and assembly functions return some.

## What it costs

| Type | Bytes | Instead of |
| --- | --: | --- |
| `Shape` | 24 | 32 with a field for each value |
| `?int` | 16 | |
| `?*Shape` | 8 | 16 with a tag |
| `Result<string, string>` | 40 | 24 if the instance were laid out |

Placing a variant's values takes a step for each pair of a value and a slot. The largest enum of the library and the compiler has {{m unitsite.variants}} variants, and none has more than {{m unitsite.slots}} slots, so nothing better is needed. But the layout is asked for at every constructor and every `match`, so keep it with the enum's record.

A first version can do without strings in two slots (`split` always false), without the sharing of `Struct` and `Array`, and without `_noeq`, if it forbids comparing enums with boxed variants. Each is a rule that only a second program can notice: if you want to use Gloss's back end, runtime or library in binary form, you need all of them.

## Testing your own

1. **The tables.** `gloss build -a -o prog -gcflags=-S main.gl` shows the descriptor of a type, but the notes are easier to see in the [export data](export.md): the struct is there with all names and texts. `glossc -p main -importcfg c -o x.a x.gl` writes it.
2. **Every enum there is.** Lay out each enum of the library from its source, and compare with the struct in the package's export data. There are {{m unitsite.enums}} at the top of the {{m unitsite.packages}} packages that make up the library and the compiler. Not one of them has a string in two slots, so this is not enough.
3. **Enums made at random.** Take variants of one to four values out of `string`, `*int`, `int`, `u64`, `u8` and a list, and leave everything else simple. Mistakes in the counting, such as using `<=` for `<`, show only with several strings beside pointers and words.
4. **A program.** Build every variant, match it, print it, put it into an `any` and take it out, compare it, and use it as the key of a map. Do it for a generic enum once through a generic function and once directly.
