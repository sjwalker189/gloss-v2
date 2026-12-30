title: Which declaration a name means
tab: Finding declarations
chapter: 2.2
place: 3
need: Required. The rules for a package that has a name of the universe can wait, if you compile no such package. The library is full of them.
search: How the Gloss checker finds the declaration that a name in a program means. The page gives every construct that opens a scope, the moment at which a name begins to be known, the steps when a name is not found, the names of the universe and when they win over those of a package, the private types that hold the methods of numbers and strings, and how to test it.

{{dump names area | name w 175, use w 184 | The names in `area`, without everything else. A number is an offset in the file. A line with `use` is a name that is looked up, and at its end is what was found.}}

`w` is used at 184 and declared at 175, in the pattern of the same arm. The other arm has an `r` that this one cannot see. To get such answers the checker keeps one scope in its hand, the current one. It makes a new one where a stretch of the program begins, goes back to the old one where the stretch ends, and enters each name at the right moment.

## Which names are looked up

- a name that stands alone as an expression, `total`, and the first name of `fmt.println`,
- the name of a type, `Shape`, and the `time` of `time.Duration`,
- a name in a pattern, but [only to find out whether it is declared](#names-in-patterns) by the pattern or compared.

A name after a dot is no question for a scope. It is a field, a method or something of a package, and is looked for [[there => 2.5]]. A label in a call, the `r` of `Circle(r: 1.0)`, belongs to what is called. The name of a variant in a pattern, `Circle(r)`, belongs to the type of the value that is matched.

## What opens a scope

| Construct | Scopes | Which names are entered |
| --- | --- | --- |
| a generic `struct`, `enum`, `interface` or `type` | one, in that of the file, or of the function in which it is declared | its type parameters |
| `impl` | one, in that of the file | type parameters, and `Self`: [see below](#type-parameters-of-an-impl) |
| a function or a method | one, in that of the file, of the `impl` or of the interface | first its type parameters, then `self`, the parameters and the named results, and then what the body declares |
| an arrow function, or a function expression `fn(x: int) int { ... }` | one | its parameters, the named results of the second form, and what the body declares, if it is a block |
| a block in braces that is not the body of a function: in `unsafe`, `defer`, a loop, an arm, or alone | one | what it declares |
| `if` | up to four, see below | the names of `P` in `if val P = v` |
| `for` | one for the head, and in it one for the block | the names before `in`, or those of the first part of `for var i = 0; ...` |
| an arm of a `match` | one | the names of its pattern. The guard and the body are inside |

```pseudo | The scopes of an if in the scope outer.
if(outer):
    H <- a new scope in outer
    T <- H
    if it has the form
            "if val P = v; condition":
        in H: look at v, then enter the
            names of P
        in H: look at the condition
    else if it has the form
            "if val P = v":
        T <- a new scope in H
        in T: look at v, then enter the
            names of P
    else:
        in H: look at the condition
    look at the block after it, in a new
        scope in T
    look at what follows else, a block or
        an if, in a new scope in H
```

Three things about scopes are easily missed.

**The body of a function is no scope of its own.** Its variables are in one table with the parameters. So `val x = f(x)` in a function with a parameter `x` replaces the parameter. With a scope for the body what follows would see the same `x`. The difference shows only where a name is entered [with `insert`](#when-a-name-begins): a type declared in the body does not hide a parameter of its name.

**The names of `if val P = v` are not known after `else`.** Where the value does not fit the pattern, they stand for nothing. With a semicolon and a condition, `if val x = f(); x > 0`, nothing is tested by the pattern, and `x` is known in both blocks.

**The default value of a parameter does not see the parameters.** It is looked at in the scope of the function when there are only type parameters in it.

{{check types-finds}}
| Program | Name | What the last use of the name is |
| --- | --- | --- |
| `fn f(x: int) { val x = "a"; _ = x; }` | `x` | `untyped string` |
| `fn f(x: int) { { val x = "a"; _ = x; } _ = x; }` | `x` | `int` |
| `fn f(x: ?string, y: int) { if val Some(y) = x { _ = y; } else { _ = y; } }` | `y` | `int` |
| `fn f(x: int) { if val x = "a"; true { _ = x; } else { _ = x; } }` | `x` | `untyped string` |
| `fn f(a: int, b: int = a) {}` | `a` | refused: `undefined: a` |
| `fn f(x: int) { for x in ["a"] { _ = x; } _ = x; }` | `x` | `int` |
| `fn f(x: int) { val g = (x: string) => { val x = true; _ = x; }; g("a"); _ = x; }` | `x` | `int` |

### Type parameters of an `impl`

In `impl<T> Box<T>` the first `T` declares the second. In `impl Box<T>` nothing does, and then the argument of the type declares itself, if no declaration has this name:

```pseudo | The scope of impl<W> N<A> { ... }. W and A may be missing.
impl(W, N<A>, methods):
    I <- a new scope in that of the file
    if W is not A, name for name, or one
            of W has a constraint:
        insert W in I, then look at
            their constraints
    for each a in A that is only a name:
        if W is A, name for name, or
                lookupParent(I, a) finds
                nothing:
            insert a in I, as a type
                parameter
    look at N<A> in I
    insert Self in I: the type N<A>
    look at each method in I
```

Such an `a` is the parameter of `N` itself under a new name, if all of A are new names and the package declares `N`. Else it is a new `TypeParam` with the constraint that `N` has at this place. What the two sorts of `impl` are for is in the chapter on [[methods => 2.5]]. In an interface there is no `Self`.

If the package has a type `T`, then `impl Box<T>` gives methods to the `Box` of this one type. `impl<T> Box<T>` does not: there `T` is a new name, whatever the package declares.

{{check types-finds}}
| Program | Name | What the last use of the name is |
| --- | --- | --- |
| `struct Box<U> { x: U } impl<T> Box<T> { fn get(self) T { self.x } } fn f(b: Box<int>) { val x = b.get(); _ = x; }` | `x` | `int` |
| `struct T {} struct Box<U> { x: U } impl<T> Box<T> { fn get(self) T { self.x } } fn f(b: Box<int>) { val x = b.get(); _ = x; }` | `x` | `int` |
| `struct Box<U> { x: U } impl<T> Box<T> { fn me(self) Self { self } } fn f(b: Box<int>) { val x = b.me(); _ = x; }` | `x` | `Box<int>` |
| `interface I { fn me(self) Self; }` | `Self` | refused: `undefined: Self` |

## When a name begins

```pseudo | A declaration in a function, in the current scope s.
declare(names, value):
    look at the written type, if there
        is one, and at value
    for each name, from left to right,
            but not for "_":
        o <- a new object
        s.elems[name] <- o
```

The value comes first. In `val x = x + 1` the `x` on the right is an older one, from this scope or from one further out. The same holds for a pattern and for `for x in x`.

A second declaration of a name in one scope is allowed, and the new object takes the place of the old one. The old variable goes on existing, for an arrow function that was written before may use it. This is why the operation is [set, and not `insert`](scopes.md#the-operations).

Before its declaration a name is not known. The checker goes through the statements once, in their order, and what has not been entered is not found. If there is another of the same name further out, that is meant. In a package it is different: all names are entered before any body is looked at.

Three sorts of names in a function are entered with `insert`, which keeps what is there: type parameters, `self` with the parameters and results, and the parameters of an arrow function. Whoever calls `insert` has to look at its answer, for the second of two such names could not be used at all. A local type takes the place of what has its name, but this is an error too:

{{check types-finds}}
| Program | Name | What the last use of the name is |
| --- | --- | --- |
| `fn f() { val x = 1; _ = x; val x = "a"; _ = x; }` | `x` | `untyped string` |
| `fn f(x: int) { val x = [x]; _ = x; }` | `x` | `List<int>` |
| `fn f() { struct T { a: int } struct T { b: int } _ = T(b: 1); }` | `T` | refused: `T redeclared in this block (other declaration at 1:17)` |
| `fn f(T: int) { struct T { a: string } _ = T; }` | `T` | refused: `T redeclared in this block` |
| `fn f<T any>(T: int) { _ = T; }` | `T` | refused: `parameter T has the name of a type parameter of the function: give one of them another` |

The third program declares two types with one name in one scope. A variable may take the name of an older one, since that is how a value is worked on in several steps, `val x = x.trim();`. Nobody does so with a type.

A local type is entered before its fields are read, so that it can mention itself. It is the one declaration in a function whose name is known in its own value.

```pseudo | A function d in the scope outer.
function(d, outer):
    f <- a new scope with parent outer
    insert the type parameters in f
    in f: look at their constraints, at
        the types of the parameters and
        results, at the default values
    insert self, if d has it
    insert each parameter, then each
        result, if its name is there and
        is not "_"
    look at the statements in f, in order
```

For an arrow function the types of the parameters are looked at in the scope around it, and the rest is the same.

## Names in patterns

In `match n { limit => 1, other => 2 }` the word `limit` is compared if it is a constant, and `other` is a new variable. The parser cannot tell. For a name that does not begin with a capital letter the checker asks, in this order:

1. If the value is of a union, and the name is found in the scopes and is a type, the arm is for this type.
2. If the name is found in the scopes and is a constant, it is compared.
3. Otherwise a variable is declared, with **set**, in the scope of the arm.

A name with a capital letter is [a node of another kind](../exprs/match.md), `VariantPat`, and never declares anything. It is a type of the union, a variant of the enum, with fields or without, or a constant, asked in this order. If it is none of them, the pattern is refused.

A constant is a `Const` or a `Var` that is [`fixed`](objects.md#the-records), and it may be one of the function: after `val k = 3` the `k` in `match n { k => 1, _ => 0 }` is compared. A pattern is gone through from left to right, and each new name is entered at once. So `(a, a)` declares two variables, and the arm sees the second.

Where names alone stand after `val` or `var`, as in `val limit = v` and `val a, b = v`, or before `in`, nothing is compared: each is declared, except that `val None = v` does not declare a variant of the value's enum. In `if val limit = v` and `for val limit = v` a constant is compared.

The chapter on [[patterns => 2.15]] has the rest.

## The universe

The outermost scope is filled when the compiler starts. [The table of predeclared names](../ref/predeclared.md#the-names) has all types and values in it, and [the table of functions](../ref/predeclared.md#the-functions) the functions. Everything there is `pub` and has no package. This is all of it:

{{check typesunion-universe}}
| Names | Object | Its type | The text of the underlying type |
| --- | --- | --- | --- |
| `bool` `int` `i8` `i16` `i32` `i64` `uint` `u8` `u16` `u32` `u64` `f32` `f64` `string` `uintptr` `complex64` `complex128` | `TypeName` | the `Basic` of this name | its name |
| `byte` | `TypeName` | the same `Basic` as that of `u8` | `u8` |
| `rune` | `TypeName` | the same `Basic` as that of `i32` | `i32` |
| `float` | `TypeName` | the same `Basic` as that of `f64` | `f64` |
| `any` | `TypeName` | an `Interface` without anything | `any` |
| `comparable` | `TypeName` | an `Interface` with only its mark set | `comparable` |
| `void` | `TypeName` | a `Struct` without fields | `struct {}` |
| `error` | `TypeName` | a `Named` without a package, made from an interface with one method | `interface { error() string }` |
| `List` | `TypeName` | an `Alias` with the parameter `T`, for a `Slice` of `T` | `List<T>` |
| `Map` | `TypeName` | an `Alias` with the parameters `K` and `V`, for a `MapType` | `Map<K, V>` |
| `Array` | `TypeName` | an `Alias` with the parameter `T`, for an `Array` of `T` with the `len` -1 and no `lenOf` | `Array<T, _>` |
| `true` `false` | `Const` | the untyped one for truth values | `untyped bool` |
| `nil` | `Var` | the one that only this name has | `untyped nil` |
| `append` `cap` `clear` `copy` `delete` `len` `make` `max` `min` `panic` `print` `println` `recover` `inspect` `matches` `clone` `transmute` `typeof` `echo` `close` `complex` `real` `imag` `new` | `Builtin` | none | |

An alias cannot say that `Array` takes a length. So the checker does not use these three aliases when it meets the names, but [makes the record itself](model.md#from-the-text-to-the-records).

Seven of the names are there for packages below the prelude only: `uintptr`, `complex64`, `complex128`, `complex`, `real`, `imag` and `new`. In this chapter they are the **withheld** names. When a name leads to one of them in the universe, the checker refuses it, "Gloss has no complex numbers". There are two exceptions: the prelude, `gloss/sys` and the packages under them may use all, and `uintptr` is allowed in all files of a package if one of them imports `std.unsafe`.

### Names of the universe that a package has too

A package may declare what it likes. A private function `len` hides the `len` of the language in its package, as the chain of scopes has it. For `pub` ones there is another rule, which turns the chain around:

> `std.slices` has a `pub fn max`. Other packages call it `slices.max`. Inside `std.slices` the word `max` still means the function of the language.

{{check types-finds}}
| Program | Name | What the last use of the name is |
| --- | --- | --- |
| `fn max(a: int, b: int) string { "" } fn f() { val x = max(1, 2); _ = x; }` | `x` | `string` |
| `pub fn max(a: int, b: int) string { "" } fn f() { val x = max(1, 2); _ = x; }` | `x` | `untyped int` |
| `pub fn close() string { "" } fn f() { val x = close(); _ = x; }` | `x` | `string` |
| `pub fn new() string { "" } fn f() { val x = new(); _ = x; }` | `x` | `string` |
| `pub fn uintptr() string { "" } fn f() { val x = uintptr(); _ = x; }` | `x` | `string` |
| `import std.unsafe; pub fn uintptr() string { "" } fn f() { val x = uintptr(3); _ = x; }` | `x` | `uintptr` |
| `pub struct len { a: string } fn f(x: len) { val y = x.a; _ = y; }` | `y` | `string` |
| `pub struct int { a: string } fn f(x: int) { val y = x.a; _ = y; }` | `y` | `string` |

So one more question follows if `lookupParent` returns the package's scope:

```pseudo | Whether the name of an object o, found in the package's scope, means the universe's u instead. typ says that the name stands where a type is expected.
universeWins(name, o, typ):
    u <- the universe's object, if any
    if u is nothing or a value:
        return false
    if o is not pub: return false
    if typ, and u is no type:
        return false
    if name is inspect, echo, matches
            or todo: return false
    if name is close, and the package is
            not std.sync: return false
    if name is withheld from the
            package: return false
    if o is a type, and u is a type:
        return the package is std.c
    return o is a function, an overloaded
        name or a type
```

`std.c` declares the types of C, and its `int` has 32 bits. In its own files `int` is Gloss's.

A program with such a declaration gets a warning, since its author hardly expects this. The packages of the tree get none. The package's own function is then out of reach by its name. If the word stands where only a value can, as in `val g = max`, or if a call does not fit the function of the language but would fit the package's own, that is an error: the package cannot call it by this name. The checker goes on with the package's own.

## All rules in one procedure

`List`, `Map` and `Array` need two rules more. The prelude declares a `List<T>` and a `Map<K, V>`, only to [hold their methods](#where-the-methods-of-a-number-are). These names never mean the prelude's types, not even in the prelude. And the runtime has a constant `Array` beside an `Array<T, N>`, so what is no generic type does not hide these three where type arguments follow.

```pseudo | What the name in the scope s means. typ: a type is expected. args: type arguments follow. In an expression, enum is the enum that is expected, if one is.
find(s, name, typ, args, enum):
    at, o <- lookupParent(s, name)
    if nothing is found:
        return notFound(name, typ, enum)
    u <- the universe's object, if any
    if name is List, Map or Array:
        if args, and o is not a type
                with parameters: o <- u
        if o is the prelude's: o <- u
        if o = u, and enum has a variant
                of this name:
            return the variant
    if at is the package's scope,
            and universeWins(name, o,
                typ): o <- u
    if at is the universe, and the name
            is withheld:
        refuse it
    return o
```

`notFound` is the list of steps [under the next heading](#if-the-name-is-not-found). A variant goes behind every name that the scopes have, but not behind these three. So `std.json` can have a variant `Array`, while one with the name `Some` has to be written `J.Some`.

{{check types-finds}}
| Program | Name | What the last use of the name is |
| --- | --- | --- |
| `enum J { Array(int), Len } fn f() { val x: J = Array(1); _ = x; }` | `x` | `J` |
| `enum J { Some(int), Len } fn f() { val x: J = Some(1); _ = x; }` | `x` | refused: `cannot use Some(1) (value of type Option<int>) as J value` |
| `fn List() {} fn f(x: List<int>) { _ = x; }` | `x` | `List<int>` |
| `fn f<Map any>(x: Map<int, int>) { _ = x; }` | `x` | `Map<int, int>` |
| `struct List<T> { a: T } fn f(x: List<int>) { val y = x.a; _ = y; }` | `y` | `int` |

## If the name is not found

{{check types-finds}}
| Program | Name | What the last use of the name is |
| --- | --- | --- |
| `fn f() ?int { val x = None ?? 1; _ = x; None }` | `x` | refused: `undefined: None` |
| `fn area() {} fn f() { Area(); }` | `Area` | refused: `write area, not Area` |
| `fn f() { _ = some(1); }` | `some` | refused: `write Some, not some` |
| `fn f() { _ = y; val y = 1; _ = y; }` | `y` | refused: `undefined: y` |

`lookupParent` has gone through all scopes and has found nothing. For an expression the checker then tries these, in this order:

1. If an enum is expected here, and it has a variant of this name, the name is this variant. This is how `None` is found: no scope has it. In `None ?? 1` nothing says which type is expected.
2. If the package has the name with its first letter in the other case, the program is wrong, "write area, not Area". The checker goes on with this object, which is also what it [writes down](#what-is-written-down) for the name, so that there is one message and not three.
3. If two imports with `.*` both have the name, the message says so and names both packages.
4. The message is "undefined: " and the name. The expression has the type `Invalid`.

For a type the first step is left out.

Three names have a message of their own in place of "undefined": `map` with two type arguments, `Seq`, and `iota`. They are older forms.

The names of an import are in its table in both cases, `some` beside `Some`, because of [the spelling in the export data](../ref/carriers.md#how-a-name-is-spelled). So the prelude's `some` is found by the lookup itself. The checker compares the name in the object with the written one, and reports the difference.

### In the base layer

The packages that keep Go's names, [the base layer](../ref/path-rules.md#kinds-of-packages), have rules of their own in place of `universeWins`. They find a name of the package by either case of its first letter, and a function of the language goes before a `pub` one of the package. In the prelude and in `internal/core` the callee of a call, `Some(v)`, is the variant of an expected enum before it is the package's function `Some`, whose body it is.

## Where the methods of a number are

`n.string()` calls a method of an `int`. The basic type has no list of methods, and the universe declares none. The prelude has them. For each basic type it has a private type that is made from it, with an `impl` block:

{{check types-carriers}}
| Type | Its methods are those of |
| --- | --- |
| `string` and `untyped string` | `Text` |
| `bool` and `untyped bool` | `BoolType` |
| `int` and `untyped int` | `IntType` |
| `i8` | `I8Type` |
| `i16` | `I16Type` |
| `i32` and `untyped rune` | `I32Type` |
| `i64` | `I64Type` |
| `uint` | `UintType` |
| `u8` | `U8Type` |
| `u16` | `U16Type` |
| `u32` | `U32Type` |
| `u64` | `U64Type` |
| `uintptr` | `UintptrType` |
| `f32` | `F32Type` |
| `f64` and `untyped float` | `F64Type` |

The checker finds the underlying type of the value, takes the name from this table, and looks it up in the prelude's scope. What the type has is what the number has. The table is a part of the compiler, and the names are a part of the prelude, so the two must be changed together.

For lists and maps it is alike. The prelude declares `List<T>` and `Map<K, V>` with their methods, and the checker uses these types only to find a method: for a `Slice` of `int` it makes the instance `List<int>` of the prelude's type, and asks that. A pointer to a list or to a map has the methods too. An `Array` has none, and neither have the complex types and `rawptr`.

## What is written down

The checker makes two tables that later stages read. **uses** has for the token of each name that was looked up the object that was found, and **defs** for the token of each declaration the object that it made. The key is the file and the [number of the token](../tree/tree.md#walking). Where a type is written, the entry of the node in a third table says it, and most names in it are in neither. [A page of the last chapter](../methods/names.md) has the rule for every name.

Some code is looked at twice, an arrow function for example, first to find its type and then again. Each time its scope and its objects are new. The later result replaces the earlier in both tables, so in the end they agree.

A test such as `if x is int` makes another object for the variable `x`, with the type `int`, in the scope of the block. The chapter on [[narrowing => 2.16]] tells how later stages get back to the first.

## How to test your own

Ask for each name in a program where it is declared, and compare. The compiler has no command for it, but it will tell you: rename one declaration, and each use that meant it is reported as undefined, or as something else.

{{dump names main | use s 297, name s 232 | The names of `main`. `s` is entered in the scope of the loop's head after the list has been looked at.}}

The rules of this page are in the site's check as a program. It makes an outline like the ones above of each file of thirteen packages, among them the prelude, `std.http`, `std.c` and the checker itself, finds the declaration of each name by the steps given here, and compares it with the checker's tables. That is more than fifty thousand names.

Real programs avoid the hard cases, because their authors avoid confusion. So it makes programs too, by the hundred, with ten names for everything: a type, a function, a parameter and a variable are all called `a`, and one is inside the other. Most of these programs are wrong, because a type stands where a value should. That does no harm, for the names are looked up all the same. The steps of this page were changed in the check, one at a time, and it noticed each of them.
