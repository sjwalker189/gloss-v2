title: Types as data
tab: The checker's types
chapter: 2.1
place: 1
need: Required.
search: The records that the Gloss checker keeps for types. The page gives all sixteen kinds with their fields, the basic types, how each way to write a type becomes a record, how the members of a union are put together, what is true of every type, and which types are the same record.

{{dump typedata Shape | Shape, Circle, Rect | The enum `Shape` of the running program, as the checker has it. The first word of a line is a number, and other lines refer to it. The second says what kind of type it is.}}

`area(s)` is right if `s` is a `Shape`, and `w * h` is right if both are numbers of one type. The [tree](../tree/tree.md) cannot answer such questions. It has the word `Shape` in two places, and does not know that they mean one thing, nor that this thing has two [[variants => 2.15]].

So the [[checker]], the stage after the parser, makes a second description. It has one record for each type: what kind of type it is, and which other types it is made of. The records point to each other. That is the **type model**, and this page has all of its records. [The next page](named.md) is about the types that have a name, and [the one after it](text.md) about the text of a type in messages.

The model knows Gloss as the programmer does. An enum is an enum here, and a union is a union. Later, when the program goes to the back end, [[both become structs => 3.2]], and the back end has [other records](../backtypes/types.md).

## The records

There are sixteen kinds. `List`, `Map` and `Array` have kinds of their own, because the language gives them forms that no declared type has, such as `xs[1:3]`.

{{check types-records compiler/lib/types/types.gl string}}
| Record | Its fields | The type |
| --- | --- | --- |
| `Basic` | `kind: BasicKind`, `name: string` | a number, a string, a bool: [see below](#the-basic-types) |
| `Pointer` | `elem: Type` | `*T` |
| `Slice` | `elem: Type` | `List<T>`. The record has the old name |
| `Array` | `len: i64`, `elem: Type`, `lenOf: ?*TypeParam` | `Array<T, 3>`. In generic code the length can be a parameter, `Array<T, N>`: then `lenOf` is that parameter and `len` is 0. A `len` of -1 is the `_` of `Array<int, _>([1, 2])`, until the list is counted |
| `MapType` | `key: Type`, `elem: Type` | `Map<K, V>` |
| `Chan` | `dir: ChanDir`, `elem: Type` | a channel. Only [the runtime and `std.sync`](../ref/path-rules.md) can write one. `dir` is `Both`, `SendOnly` or `RecvOnly` |
| `Signature` | `tparams: List<*TypeParam>`, `params: List<*Var>`, `results: List<*Var>`, `variadic: bool`, `recv: ?*Var`, `given: ?*Subst` | a function or a method |
| `Tuple` | `elems: List<Type>` | `(int, string)` |
| `Struct` | `fields: List<*Var>` | the fields of a struct, in order |
| `Enum` | `variants: List<*Variant>`, `decl: ?*Enum` | the variants of an enum, in order. `decl` is there in what an instance of a generic enum is made of, and leads to the enum [as it was declared](../relations/identical.md#the-rule) |
| `Union` | `members: List<Type>`, `hasNil: bool`, `pkg: ?*Package` | `int` or `string` or `nil`. `nil` is no member. `pkg` is the package that wrote the union, which is needed when [[unions become structs => 3.2]] |
| `Interface` | `methods: List<*Func>`, `embeddeds: List<Type>`, `terms: List<Term>`, `comparable: bool` | an interface: its own methods, the interfaces written in it, the types that it lists as a [[constraint]], and whether it asks for `==` |
| `Named` | `obj: *TypeName`, `under: ?Type`, `methods: List<*Func>`, `tparams: List<*TypeParam>`, `targs: List<Type>`, `origin: ?*Named` | [a type with a name](named.md) |
| `TypeParam` | `obj: *TypeName`, `index: int`, `constraint: Type`, `constOf: ?Type`, `needsZero: bool` | [the `T` of a generic declaration](named.md#type-parameters) |
| `ConstArg` | `value: i64`, `typ: Type` | [the 3 of `Vec<3>`](named.md#type-parameters). It stands where a type can stand, and no value has it |
| `Alias` | `obj: *TypeName`, `rhs: Type`, `tparams: List<*TypeParam>` | [a second name](named.md#aliases) |

Three small records are not types, but parts of them.

- A **`Var`** is a field, a parameter or a result. For a type two of its fields matter, `name` and `typ`. A parameter of a function type may have no name, and then the name is the empty text. The [whole record](objects.md#the-records) comes with the variables of a program, for which it serves too.
- A **`Variant`** has a `name`, a `kind`, a list of `fields`, each a `Var`, and a mark, `boxed`, that is set for a variant which [[holds its own enum => 2.8]]. The kind is `Unit` for `Empty`, `TupleVariant` for `Pair(int, int)`, whose fields have no names, and `StructVariant` for `Circle(r: f64)`.
- A **`Term`** is a type that a constraint lists, with a mark `tilde` for the form `~int`, which means `int` and every named type that is made from it.

A `Func` is a method: a name with a `Signature`. A `TypeName` is the declaration of a name, with the package that it stands in. Both are records of [the next chapter](objects.md). A signature keeps in `recv` what a method is called on, and in `given` a note for [[substitution => 2.4]].

Every type answers two questions, and the rest of the checker asks them all the time: which type is it [made from](named.md#what-a-name-stands-for), `underlying`, and [how is it written](text.md), `string`. To find out what kind a type is, the checker looks at which record it has.

## The basic types

A **basic type** is made of no others. This list is complete.

{{check types-basics}}
| Text | Kind | Whole number | Number | Untyped |
| --- | --- | --- | --- | --- |
| `bool` | `Bool` | | | |
| `int` | `Int` | yes | yes | |
| `i8` | `I8` | yes | yes | |
| `i16` | `I16` | yes | yes | |
| `i32` | `I32` | yes | yes | |
| `i64` | `I64` | yes | yes | |
| `uint` | `Uint` | yes | yes | |
| `u8` | `U8` | yes | yes | |
| `u16` | `U16` | yes | yes | |
| `u32` | `U32` | yes | yes | |
| `u64` | `U64` | yes | yes | |
| `uintptr` | `Uintptr` | yes | yes | |
| `f32` | `F32` | | yes | |
| `f64` | `F64` | | yes | |
| `complex64` | `Complex64` | | yes | |
| `complex128` | `Complex128` | | yes | |
| `string` | `String` | | | |
| `rawptr` `unsafe.Pointer` | `UnsafePointer` | | | |
| `untyped bool` | `UntypedBool` | | | yes |
| `untyped int` | `UntypedInt` | yes | yes | yes |
| `untyped rune` | `UntypedRune` | yes | yes | yes |
| `untyped float` | `UntypedFloat` | | yes | yes |
| `untyped string` | `UntypedString` | | | yes |
| `untyped nil` | `UntypedNil` | | | yes |
| `invalid type` | `Invalid` | | | |

Each line is one record, but for `rawptr`, which has two: a program writes the first name, and packages translated from Go the second. They are of one kind, and [[so they are one type => 2.3]].

An **untyped** type is that of a constant that nothing has given a type yet. In `total += 1` the `1` is an `untyped int`, and becomes an `f64` because `total` is one. They are taught with [[constants => 2.9]].

`Invalid`, the **invalid type**, is the type of whatever is wrong. When `Shap` is not declared, the checker says so once, and the type of `s` is `Invalid`. Every later stage that meets it is silent, since the mistake has been reported. Without such a type each use of `s` would bring another message.

`byte`, `rune` and `float` are no types. They are [other names](finding.md#the-universe) of `u8`, `i32` and `f64`, and lead to the same records.

## From the text to the records

The checker reads a type from the tree and makes the record for it, with the parts first. How a name is looked up, and everything that can be wrong, belongs to [[declarations => 2.7]]. This is what comes out when nothing is wrong:

| Written | Record |
| --- | --- |
| `*T`, `List<T>`, `Map<K, V>`, `Array<T, 3>` | `Pointer`, `Slice`, `MapType`, `Array` |
| `?T` | the [instance](named.md#generic-types-and-instances) of the prelude's enum `Option` with the argument `T` |
| `(T)` | the record of `T`. The parentheses only group |
| `(T, U)`, `(T,)`, `()` | a `Tuple` of two, of one and of none |
| `fn(T, n: U) R` | a `Signature`, whose first parameter has an empty name |
| `fn(T, ...U)` | the same with `variadic`, and the last parameter has the type `List<U>` |
| `fn(T)` | a `Signature` without results |
| `fn(T) (R, S)` | one with two results. A list in parentheses after the parameters is a list of results, and not a tuple |
| `struct { a: T }` | a `Struct`. A declaration `struct P { a: T }` makes the same, and a `Named` in front of it |
| `T \| U`, `T \| nil` | a `Union`, [see below](#unions) |
| `~T`, `~T \| U` | an `Interface` without methods, whose `terms` are these |
| a name | the record that the declaration made |

### Unions

A `|` or a `~` makes a union. A type that stands alone is itself, and `nil` alone is refused, "nil is not a type". So `union` is called for two members or more, or for one with a `~`.

`type Num = int | f64` gives a union a second name. In `Num | string` that name is an alias, and an alias is only another way to write its type. So this union has three members and not two. A union that was declared without the `=`, `type Num int | f64`, is a type of its own, and is one member.

```pseudo | The union that a list of written members gives. unalias takes an alias away, see the next page; identical asks whether two types are the same, which is chapter 2.3.
union(written members):
    -- two or more, or one that is ~T
    u <- a Union without members
    terms <- an empty list
    for each member m, in order:
        if m is written ~T:
            append (tilde, T) to terms
        else if m is written nil:
            u.hasNil <- true
        else:
            t <- the type m
            if unalias(t) is a Union a:
                add each member of a
                u.hasNil <- u.hasNil
                            or a.hasNil
            else:
                add t
    if terms is longer than u.members:
        if u.hasNil: error
        return an Interface with terms
    if u.members is empty: error
    if u has one member, and no nil:
        return this member
    return u

add t:
    if a member of u is identical to t:
        do nothing
    else:
        append t to u.members
        append (no tilde, t) to terms
```

The members stay in the order in which they are written, and it matters: it is the order of the tags in a value of the union. Where `nil` stands does not matter.

An `Interface` has no place for `nil`. A list with a `~` is a [[constraint]], which says what a type parameter may be, and `nil` is no type. So `~int | nil` is refused. A union that would have one member is this member: `int | int` is an `int`, and so is `A | int` if `A` is an alias of `int`. One that would have none, `nil | nil`, is refused too:

{{check diagnostics}}
| Program | What the compiler says |
| --- | --- |
| `fn f<T ~int \| nil>(x: T) {}` | `a constraint with ~ lists types, and nil is none: take out nil` |
| `type B = nil \| nil;` | `a union of nil alone holds nothing: name a type` |

If a member that is written has the type `Invalid`, it is added each time, even if there is one already. The members that come out of an inner union are compared like all others, `Invalid` too: `(Missing | int) | (Gone | string)` is `Invalid | int | string`.

[`replace`](named.md#generic-types-and-instances) does not come here. With `int` for `T` it makes a union of `T | int` that has the member `int` twice, and with an alias of `int | string` for `T` one that has a union inside. That is what a value of such a type is made of, for the generic function was compiled for a union of two, and its values have two [[tags => 3.2]].

## What is true of every type

The later chapters count on these. The site's check asks them of each type that the packages of std declare or mention.

1. Whoever goes from a type to its parts and comes back to it has passed a `Named` or a `TypeParam`. The other records are made after their parts, and cannot be among them. (A circle of aliases can be written. The checker [[refuses it => 2.8]].)
2. The type that a `Named` is made from is never a `Named`, an `Alias` or a `TypeParam`. One step leads to the bottom.
3. An instance has an `origin`, which is no instance, and as many `targs` as the origin has `tparams`. It has no `tparams` and no `methods` of its own.
4. The last parameter of a `variadic` signature is a `Slice`.
5. In a union as a program writes it, no member is an alias for a union, and no two members are the same type. After [`replace`](named.md#generic-types-and-instances) neither holds.
6. A variant of the kind `Unit` has no fields, those of a `TupleVariant` have no names, and those of a `StructVariant` all have one.

The fifth fails because `replace` puts a type in the place of a member and does no more. The compiler does not repair it, and its messages show it:

{{check diagnostics}}
| Program | What the compiler says |
| --- | --- |
| `type Id = int \| string; struct B<T> { x: T \| bool } fn f(b: B<Id>) int { b.x }` | `(variable of type Id \| bool)` |
| `struct B<T> { x: T \| int } fn f(b: B<int>) int { b.x }` | `(variable of type int \| int)` |

In the first program a `match` on `b.x` has to have an arm for `Id`, and refuses one for `int`. In the second nothing takes the `int` out of the union. Both are mistakes. A rebuild should make the union again by the steps above whenever `replace` has changed a member.

In a program with errors, `Invalid` can stand in any place where a type can.

## The same type, and the same record

Two mentions of `List<Point>` make two records. The checker keeps no table of the types it has made, so that `==` between two pointers to types says little: they may differ and mean one type. Whether two types are the same is [[a question of its own => 2.3]], which goes through the parts.

A pointer is enough where there is only one record: for a declared type that is not generic, for a type parameter, and for the types of the [[universe]], such as `Invalid`, `int` and `any`. Even there a comparison by the parts gives the right answer, and is the one to use when in doubt.

[The back end](../backtypes/types.md#making-a-type) does have such a table for pointers and lists. The checker makes few types for a package, and needs none.

## Cost, and what to leave out

Making a type costs one small allocation for each record. All types that std declares, with everything they are made of, are about sixteen thousand records.

A first version can do without `Chan`, `ConstArg` and `lenOf` as long as it does not compile the runtime and no program has a parameter such as `N const int`. `complex64` and `complex128` are used only below the prelude.

How to test your model is on the page on [the text of a type](text.md#how-to-test-your-own), since the text is what you can compare.
