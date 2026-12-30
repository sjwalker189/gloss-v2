title: Constants: taking a type
tab: Constants take a type
chapter: 2.9
place: 4
need: Required.
search: How a constant without a type gets one in the Gloss checker. It has the range of each type, the test whether a value fits, conversions of constants, the check where a value of a given type is wanted, which member of a union a constant becomes, and the places that accept only constants.

```consts-steps | Three constants, and a type that each is asked to have. The second is too large for it.
u8(255)
f32(1e39)
string(65)
```

`300` is a good constant, and no `u8`. `2.0` is an untyped float, and a good `u8`. Whether a constant can have a type depends on its value, which is why the checker keeps the values at all. A program that has passed the checker has no constant that would change when it is stored, but for the rounding of fractions.

Types meet constants in four places: beside a typed operand, in a conversion `T(x)`, where a value of a certain type is wanted, and where nothing says a type. The [first](types.md#which-type-two-operands-get) is on the page before. All four ask the same question.

## Ranges

{{check consts-ranges}}
| Type | Least | Greatest |
|---|--:|--:|
| `i8` | -128 | 127 |
| `i16` | -32768 | 32767 |
| `i32` | -2147483648 | 2147483647 |
| `i64` `int` | -9223372036854775808 | 9223372036854775807 |
| `u8` | 0 | 255 |
| `u16` | 0 | 65535 |
| `u32` | 0 | 4294967295 |
| `u64` `uint` | 0 | 18446744073709551615 |

`T.Min` and `T.Max` are these numbers, as constants of the type `T`. `uintptr`, which only the toolchain's own packages have, is like `u64`. The floating-point types have two constants, both positive, and both of the form Fraction:

| Constant | Value | About |
|---|---|---|
| `f32.Max` | (2^24 - 1) * 2^104 | 3.4028235e38 |
| `f32.SmallestNonzero` | 2^-149 | 1.4e-45 |
| `f64.Max` | (2^53 - 1) * 2^971 | 1.7976931348623157e308 |
| `f64.SmallestNonzero` | 2^-1074 | 4.9e-324 |

```pseudo | Whether the value v can be a T, by the basic type u under T. It returns nothing if it can, and a reason if not. nearest is on the page on long numbers.
fits(v, u):
    if v is Truth: u has to be bool
    if v is Text: u has to be string
    if u is a type of whole numbers:
        w <- towhole(v)
        if none: return "truncated"
        if w < least or w > greatest:
            return "V overflows u"
    if u is f64:
        if nearest f64 of v is too large:
            return "V overflows f64"
    if u is f32:
        x <- nearest f64 of v
        if x is too large, or
           nearest f32 of x is too large:
            return "V overflows f32"
```

How `V` is written is said with [the messages](messages.md#how-a-value-is-written).

A value that is not exact in an `f64` fits it. `0.1` fits, and so does `1e-400`, which becomes 0. Only what is too large is refused.

**The f32 is asked by way of the f64.** The value is rounded twice, and that can go wrong. The limit is 2^128 - 2^103, half a step above `f32.Max`, and one less than it is still nearer to `f32.Max`. But the `f64` nearest to that number is the limit itself, and the limit is refused. So numbers in a small range just below it are refused too, though they could be rounded to `f32.Max`. The compiler does this, and whoever compares messages has to do it also. The number that a program gets is [rounded once](declared.md#where-the-rounding-happens).

{{check consts-gives}}
| Expression | Type | Value |
|---|---|---|
| `f32(340282356779733642748073463979561713663)` | f32 | `340282356779733642748073463979561713663` |
| `f32(340282356779733661637539395458142568447)` | refused | `cannot convert 340282356779733661637539395458142568447 to f32: overflows f32` |
| `f32(3.4028235e38)` | f32 | `340282350000000000000000000000000000000` |
| `f64(1e-400) == 0` | untyped bool | `false` |
| `u8(255.0)` | u8 | `255` |
| `i8(-128)` | i8 | `-128` |

`f64(1e-400)` is not 0 as a constant, and 0 in the program.

## Conversions

```pseudo | T(x) for a type T with a basic type under it. T in a message is the type itself, Small and not u8.
convert(T, x):
    x <- check(x, hint T)
    if x is invalid: return T, no value
    if both are of truth, or of text,
            or of numbers: go on
    else if x is of whole numbers
            and T is of text: go on
    else:
        message(at T, "cannot convert X
            to T"), X the type of x
        return T, no value
    if x has no value: return T, no value
    if T is of text and x is not:
        return T, letter(towhole(x))
    why <- fits(x's value, T)
    if why is "truncated":
        message(at T, "cannot convert V
                       to T: truncated")
        return T, no value
    if why is another reason:
        message(at T, "cannot convert V
                       to T: overflows T")
        return T, no value
    if T is of whole numbers:
        return T, towhole(x)
    return T, x's value

letter(w):
    if w is from 0 to 0x10ffff, and not
            from 0xd800 to 0xdfff:
        return w as a character in UTF-8
    return U+FFFD in UTF-8
```

A conversion always leaves the type `T`, also when it fails. So `u8("a") + 1` has one error and `u8("a") + 300` two.

`string(65)` is the text `"A"`, and not `"65"`. That comes from Go. For a constant fraction it does not exist: `string(65.0)` is refused, since an untyped float is not one of the whole numbers. The rules for values that are not constant are in [the table of conversions](../ref/conversions.md).

{{check consts-gives}}
| Expression | Type | Value |
|---|---|---|
| `f64(1) / 3` | f64 | `1/3` |
| `f64(f32(0.1))` | f64 | `1/10` |
| `rune(97)` | i32 | `97` |
| `string('a' + 1)` | string | `"b"` |
| `string(-1)` | string | `"\uFFFD"` |
| `string(0xd800)` | string | `"\uFFFD"` |
| `Small(255)` | Small | `255` |
| `Small(300)` | refused | `cannot convert 300 to Small: overflows Small` |
| `u8(-1)` | refused | `cannot convert -1 to u8: overflows u8` |
| `bool(1)` | refused | `cannot convert untyped int to bool` |

## A value where a type is wanted

In `var x: u8 = 300`, `f(300)`, `return 300` and `[300]` for a list of `u8`, the place has a type and the constant has none. How the checker finds the type of the place is told where these forms are: [[2.10]], [[2.11]] and [[2.13]]. Here is what it does with the constant.

```pseudo | Whether the operand x can be stored as a T that has a basic type under it. place says where that is, such as "declaration". The message stands where the text of x begins, with its parentheses, and x is not invalid.
give(x, T, place):
    if x is typed:
        if x's type is not T:
            message "cannot use CODE
                (WHAT) as T value in
                place"
        return
    whole <- x is an untyped float,
        T is one of whole numbers, and
        towhole(x) is not none
    if not whole and x's type
                cannot be a T:
        message "cannot use CODE (WHAT)
                 as T value in place"
        return
    if x's value does not fit T:
        message "cannot use CODE (WHY)
                 as T value in place"
```

`WHY` is what `fits` returned, so it names the type under `T`. `CODE` and `WHAT` are [the text and the kind of the operand](messages.md#how-an-operand-is-named).

{{check consts-takes}}
| Wanted | Constant | What happens |
|---|---|---|
| `u8` | `255` | taken |
| `u8` | `2.0` | taken |
| `f32` | `1` | taken |
| `u8` | `300` | `cannot use 300 (300 overflows u8) as u8 value in declaration` |
| `Small` | `300` | `cannot use 300 (300 overflows u8) as Small value in declaration` |
| `u8` | `2.5` | `cannot use 2.5 (untyped float constant) as u8 value in declaration` |
| `u8` | `256.0` | `cannot use 256.0 (256 overflows u8) as u8 value in declaration` |
| `string` | `65` | `cannot use 65 (untyped int constant) as string value in declaration` |
| `i16` | `u8(3)` | `cannot use u8(3) (constant of type u8) as i16 value in declaration` |

The place is named at the end: "declaration" for a variable of a function with a type, "variable declaration" for one of the package, "assignment", "return statement", "argument", and so on. [The list of messages](../ref/diagnostics.md) has them all.

A typed constant is not converted. `u8(3)` is no `i16`, though 3 fits. It is a value like any other `u8`.

### Where any type is wanted

If the place has an interface type, such as `any`, the constant gets its default type and then becomes a value of the interface. It has to fit the default type: for `any`, `1 << 70` is refused with `the constant has type int there`. The same holds for a type parameter's place, where [[inference => 2.12]] takes the default type if nothing else decides.

{{check consts-takes}}
| Wanted | Constant | What happens |
|---|---|---|
| `any` | `1` | taken |
| `any` | `1 << 70` | `cannot use 1 << 70 (1180591620717411303424 overflows int) as any value in declaration: the constant has type int there` |

## Which member of a union

`var x: f64 | string = 1` is allowed, and so is `int | f64`. In the second the 1 could be either, and the program can tell which it is. So there has to be a rule, and the back end's side of the compiler has to follow the same one, because [[the tag of the union => 3.2]] is written there.

```pseudo | The place of the member of a union that an untyped constant x becomes, or none.
member(x, members):
    own <- default of x's type
    for each member m, in order:
        if m is own and x's value fits it:
            return its place
    for each member m, in order:
        if x's type can be an m, and
                x's value fits m:
            return its place
    return none
```

"Can be" is [the table](types.md#which-type-two-operands-get) without its last case: an untyped float never becomes a whole member, even if its value is whole. A member that is a union itself is searched in the same way by the second loop, and is the result if something is found in it.

{{check consts-unions}}
| Union | Constant | Becomes |
|---|---|---|
| `int \| string` | `1` | `int` |
| `f64 \| string` | `1` | `f64` |
| `f64 \| int` | `1` | `int` |
| `int \| f64` | `1.0` | `f64` |
| `int \| f64` | `1 << 70` | `f64` |
| `u8 \| u16 \| i64` | `300` | `u16` |
| `int \| i32` | `'a'` | `i32` |
| `u8 \| i64` | `'a'` | `u8` |
| `bool \| int` | `true` | `bool` |

The first loop makes the common case what a reader expects: a 1 is an `int` wherever an `int` is possible, whatever the order of the members. The second takes the first that can hold the value, so there the order matters: with `i64 | u16` the 300 would be an `i64`.

If there is no member, the message is one of three, tried in this order:

{{check consts-takes}}
| Wanted | Constant | What happens |
|---|---|---|
| `int \| string` | `1.0` | `cannot use 1.0 (untyped float constant) as int \| string value in declaration` |
| `int \| string` | `1 << 70` | `cannot use 1 << 70 (1180591620717411303424 overflows int) as int \| string value in declaration: the constant has type int there` |
| `u8 \| string` | `300` | `cannot use 300 as u8 \| string value in declaration: none of its types can hold it` |

The first: no member could have the kind of the constant. The second: a member is the default type, and the value does not fit it. The third is for the rest.

A typed constant becomes the member that is its own type, and no other.

## Where nothing says a type

`val` keeps a constant [as it is](declared.md#val-in-a-function). But `var x = 1`, a list `[1, 2]` and the argument of a function that takes any type need a type now. The constant gets the default of [the table](types.md#types-without-a-size), if it fits:

{{check consts-takes}}
| Wanted | Constant | What happens |
|---|---|---|
| `default` | `1` | taken |
| `default` | `1 << 63 - 1` | taken |
| `default` | `1 << 63` | `constant 9223372036854775808 overflows int: nothing gives 1 << 63 another type here` |
| `default` | `1e400` | `constant 1e+400 overflows f64: nothing gives 1e400 another type here` |

The row "default" stands for a `var` without a type. In a list the elements first agree on one untyped type, by [the row int, rune, float](types.md#which-type-two-operands-get), so `[1, 2.5]` is a list of `f64`.

## Where only a constant will do

Four things are decided while the program is compiled, and need a value then:

| Place | What it takes |
|---|---|
| the length in `Array<T, N>` | a constant that is [whole](values.md#whether-a-number-is-whole), so `2.0` too, fits an `i64` and is not negative |
| the argument of a [[constant parameter => 2.12]], `N const int` | the same and not negative; for a `bool` parameter a constant bool |
| the literal or the name in a [[pattern => 2.15]] | a constant that fits the type of what is matched, as in `give`, with "pattern" as the place |
| a key in a list of [[indexed elements => 2.10]] | a constant that is whole and fits an `i64` |

An index is no such place. It has to be of a type of whole numbers, so `xs[1.0]` is refused, and if it is an untyped constant it is tested against `int`: `xs[1 << 70]` is refused too.
