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
| a generic `struct`, `enum`, `interface` or `type` | one, in that of the file | its type parameters |
| `impl` | one, in that of the file | the type parameters that the type after `impl` names, and `Self` |
| a function or a method | one, in that of the file or of the `impl` | first its type parameters, then `self`, the parameters and the named results, and then what the body declares |
| an arrow function | one | its parameters, and what the body declares, if it is a block |
| a block in braces that is not the body of a function: in `unsafe`, `defer`, a loop, an arm, or alone | one | what it declares |
| `if` | up to four, see below | the names of `P` in `if val P = v` |
| `for` | one for the head, and in it one for the block | the names before `in`, or those of the first part of `for var i = 0; ...` |
| an arm of a `match` | one | the names of its pattern. The guard and the body are inside |

```pseudo | The scopes of an if in the scope outer.
if(outer):
    H <- a new scope in outer
    T <- H
    if it has the form "if val P = v":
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

**The names of `if val P = v` are not known after `else`.** Where the value does not fit the pattern, they stand for nothing.

**The default value of a parameter does not see the parameters.** It is looked at in the scope of the function when there are only type parameters in it.

{{check types-finds}}
| Program | Name | What the last use of the name is |
| --- | --- | --- |
| `fn f(x: int) { val x = "a"; _ = x; }` | `x` | `untyped string` |
| `fn f(x: int) { { val x = "a"; _ = x; } _ = x; }` | `x` | `int` |
| `fn f(x: ?string, y: int) { if val Some(y) = x { _ = y; } else { _ = y; } }` | `y` | `int` |
| `fn f(a: int, b: int = a) {}` | `a` | refused: `undefined: a` |
| `fn f(x: int) { for x in ["a"] { _ = x; } _ = x; }` | `x` | `int` |
| `fn f(x: int) { val g = (x: string) => { val x = true; _ = x; }; g("a"); _ = x; }` | `x` | `int` |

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

Four sorts of names in a function are entered with `insert`, which keeps what is there: type parameters, `self` with the parameters and results, the parameters of an arrow function, and local types. For parameters two of one name are an error, "duplicate parameter". Nobody looks at the answer of `insert` in the other cases, and there the compiler is silent where it should speak:

{{check types-finds}}
| Program | Name | What the last use of the name is |
| --- | --- | --- |
| `fn f() { val x = 1; _ = x; val x = "a"; _ = x; }` | `x` | `untyped string` |
| `fn f(x: int) { val x = [x]; _ = x; }` | `x` | `List<int>` |
| `fn f() { struct T { a: int } struct T { b: int } _ = T(b: 1); }` | `T` | refused: `T has no field b` |
| `fn f(T: int) { struct T { a: string } _ = T; }` | `T` | `int` |
| `fn f<T any>(T: int) { _ = T; }` | `T` | refused: `T is a type, not a value` |

The third program declares two types with one name in one scope, and the second does not exist for the rest of the function. A rebuild should report it, as it is reported in a package.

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

In `match n { Limit => 1, other => 2 }` the word `Limit` is compared if it is a constant, and `other` is a new variable. The parser cannot tell. The checker asks, in this order:

1. If the value is of a union, and the name is that of a type, the arm is for this type.
2. If the value is of an enum with a variant of this name that has no fields, it is that variant.
3. If the name is found in the scopes and is a constant, it is compared.
4. Otherwise a variable is declared, with **set**, in the scope of the arm.

The chapter on [[patterns => 2.15]] has the rest.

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
2. If the package has the name with its first letter in the other case, the program is wrong, "write area, not Area". The checker goes on with this object, so that there is one message and not three.
3. If two imports with `.*` both have the name, the message says so and names both packages.
4. The message is "undefined: " and the name. The expression has the type `Invalid`.

For a type the first step is left out.

The names of an import are in its table in both cases, `some` beside `Some`, because of [the spelling in the export data](../ref/carriers.md#how-a-name-is-spelled). So the prelude's `some` is found by the lookup itself. The checker compares the name in the object with the written one, and reports the difference.

## The universe

The outermost scope is filled when the compiler starts. [The table of predeclared names](../ref/predeclared.md#the-names) has all types and values in it, and [the table of functions](../ref/predeclared.md#the-functions) the functions. Everything there is `pub` and has no package. It is made of these objects:

- a `TypeName` for each basic type that a program can write, whose `typ` is the [basic type](model.md#the-basic-types). `byte`, `rune` and `float` are three more names whose `typ` is the record of `u8`, `i32` and `f64`. That is all that makes them other names,
- `any`, an `Interface` without anything, and `comparable`, one with only its mark set,
- `void`, a `Struct` without fields,
- `error`, a `Named` without a package, made from an interface with the one method `error() string`,
- `List`, `Map` and `Array`, each a `TypeName` of an `Alias` with type parameters: `List<T>` for a `Slice` of `T`, `Map<K, V>` for a `MapType`, and `Array<T>`, whose length the alias cannot say. So the checker does not use these aliases when it meets the names, but [makes the record itself](model.md#from-the-text-to-the-records),
- `true` and `false`, each a `Const` of the type `untyped bool`, and `nil`, a `Var` of the type `untyped nil`,
- a `Builtin` for each function.

Some of the names are there for packages below the prelude only: `uintptr`, `complex64`, `complex128`, `complex`, `real`, `imag` and `new`. When a program's name leads to one of them **in the universe**, the checker refuses it, "Gloss has no complex numbers". A program that declares its own `new` never gets this far. `uintptr` is allowed in all files of a package if one of them imports `std.unsafe`.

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
| `pub struct int { a: string } fn f(x: int) { val y = x.a; _ = y; }` | `y` | `string` |
| `fn List() {} fn f(x: List<int>) { _ = x; }` | `x` | `List<int>` |

So if `lookupParent` returns the package's scope, one more question follows:

```pseudo | Whether the name of an object o, found in the package's scope, means the universe's u instead.
universeWins(name, o):
    u <- the universe's object, if any
    if u is nothing or a value:
        return false
    if o is not pub: return false
    if the name stands where a type is
            expected, and u is no type:
        return false
    if name is inspect, echo, matches
            or todo: return false
    if name is close, and the package is
            not std.sync: return false
    if name is one of those that a program
            does not have, see above:
        return false
    if o is a type, and u is a type:
        return the package is std.c
    return o is a function, an overloaded
        name or a type
```

`std.c` declares the types of C, and its `int` has 32 bits. In its own files `int` is Gloss's.

A program with such a declaration gets a warning, since its author hardly expects this. The packages of the tree get none. If a call by such a name does not fit the function of the language, but would fit the package's own, the message says that the package cannot call it by this name.

One rule is for types only. A name with type arguments, `List<int>`, needs a generic type. If what the scopes give is not one, and the universe has a type of this name, that is meant. The runtime has a constant `Array` and an `Array<T, N>` side by side.

The packages that keep Go's names, [the base layer](../ref/path-rules.md#kinds-of-packages), have a rule of their own. They find a name of the package by either case of its first letter, and a function of the language goes before a `pub` one of the package.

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

For lists and maps it is alike. The prelude declares `List<T>` and `Map<K, V>` with their methods. These names never mean the prelude's types in a program: the checker takes `List` and `Map` for the language's, also in the prelude itself. It uses the prelude's types only to find a method: for a `Slice` of `int` it makes the instance `List<int>` of the prelude's type, and asks that. A pointer to a list or to a map has the methods too. An `Array` has none, and neither have the complex types and `rawptr`.

## What is written down

The checker makes two tables that later stages read. **uses** has for the token of each name that was looked up the object that was found, and **defs** for the token of each declaration the object that it made. The key is the file and the [number of the token](../tree/tree.md#walking). What a type's name means is not in `uses`: there the type of the node says it.

Some code is looked at twice, an arrow function for example, first to find its type and then again. Each time its scope and its objects are new. The later result replaces the earlier in both tables, so in the end they agree.

A test such as `if x is int` makes a new variable `x` in the scope of the block, whose type is `int`. It is another object for the same variable, and the chapter on [[narrowing => 2.16]] tells how later stages get back to the first.

## How to test your own

Ask for each name in a program where it is declared, and compare. The compiler has no command for it, but it will tell you: rename one declaration, and each use that meant it is reported as undefined, or as something else.

{{dump names main | use s 297, name s 232 | The names of `main`. `s` is entered in the scope of the loop's head after the list has been looked at.}}

The rules of this page are in the site's check as a program. It makes an outline like the ones above of each file of thirteen packages, among them the prelude, `std.http`, `std.c` and the checker itself, finds the declaration of each name by the steps given here, and compares it with the checker's tables. That is more than fifty thousand names.

Real programs avoid the hard cases, because their authors avoid confusion. So it makes programs too, by the hundred, with ten names for everything: a type, a function, a parameter and a variable are all called `a`, and one is inside the other. Most of these programs are wrong, because a type stands where a value should. That does no harm, for the names are looked up all the same. The steps of this page were changed in the check, one at a time, and it noticed each of them.
