title: Conversions
tab: The conversion matrix
chapter: R.4
place: 2
search: The matrix of which type converts to which in Gloss, where a conversion has to be written and where it needs an unsafe block, the rules behind it, what happens to constants, and what a conversion of numbers and strings gives when the program runs.
need: Required. Each cell is what the compiler's checker says, and what the values become is the output of a program.

`T(x)` makes a value of the type `T` out of `x`. Some values need no `T(x)`, because a variable of type `T` takes them as they are. [[2.3]] explains that relation, *assignable*, and [[2.11]] the conversion. This page has the results.

## From one type to another

A row is the type of the value, and a column the type that it becomes. *Always* means that a variable of the column's type takes the value as it is. *T(x)* means that the conversion has to be written, and *unsafe* that it has to be in an `unsafe` block too. In an empty cell it is refused. Out of an `any`, an `error` or a union a value comes by a `match` or by `x.(T)`, which is no conversion.

The checker was asked about each cell. `int` stands for all whole numbers and `f64` for both kinds of floating-point numbers. They behave alike, but that `int | string` takes an `int` and no other number. Between two different number types a conversion must always be written. `Meters` is declared as `type Meters f64`, and `Oops` is a struct with the method `error() string`.

{{table conversions}}

## The rules

The checker goes through these in order, and the first that fits says yes:

{{code compiler/lib/check/call.gl convertible}}

What this function calls is short to say. `setMembers` is the list of types that a constraint allows. `coreType` is the type underneath, and for a type parameter with one type in its constraint, what is underneath that one. `isNumeric`, `isInteger` and `isString` ask about the type underneath, and of a type parameter about all types that it may be. `isBytesOrRunes` says whether it is a list of `u8` or `i32`, `isUnsafePointer` whether it is `rawptr`, and `isUintptr` whether it is `uintptr`. `sameVariants` compares the types in the variants of two instances of one enum, in order.

Three things are checked around it:

- **Opaque types.** Outside its package, every conversion to or from an [[opaque type => 2.10]] is refused, even one to itself or to `any`. A variable of the type `any` takes its values all the same.
- **`unsafe`.** From a `rawptr` to a pointer or to a `?*T`, and from a `uintptr` to a `rawptr`, the conversion has to be in an `unsafe` block. The other direction is safe.
- **Constants**, which have to fit.

## Constants

A constant is converted when the program is compiled, and has to fit. For a whole number type the value has to be whole and within the type's limits. For a floating-point type it is not rounded here. With a variable, the same conversions would cut the value off.

{{check predeclared-gives}}

| Expression | Its type, or the error |
| --- | --- |
| `i8(100)` | i8, the constant 100 |
| `i8(300)` | refused: `cannot convert 300 to i8: overflows i8` |
| `u8(-1)` | refused: `overflows u8` |
| `int(2.0)` | int, the constant 2 |
| `int(2.5)` | refused: `cannot convert 2.5 to int: truncated` |
| `f32(0.1)` | f32, the constant 0.1 |
| `string(65)` | string, the constant "A" |
| `List<u8>("a")` | List<u8> |
| `int(f)` | int |

A constant keeps its exact value until it is used, so `f32(0.1)` is still 0.1 to the checker, and `f64(f32(0.1))` prints as 0.1. With a variable `x` of the type `f32` in place of the constant it is 0.10000000149011612. [[2.9]] has the arithmetic.

The checker does not refuse a constant that is too large for an `f32`. The back end then stops with an internal error, `infinity is not a valid constant`. A rebuild should say `overflows f32`, as for whole numbers.

{{check predeclared-gives}}

| Expression | Its type, or the error |
| --- | --- |
| `f32(1e100)` | f32, the constant 1e+100 |

## What the value becomes

This program converts variables, which the compiler does not know. Its output is the same on all three machines.

```file conversions/main.gl | Every rule for numbers and strings, once.
import std.fmt;

fn main() {
	var big, part, minus = 1e10, 2.9, -2.9;
	fmt.println("2.9 to int:", int(part), "and -2.9:", int(minus));
	fmt.println("1e10 to i8:", i8(big), "and -1e10:", i8(-big));
	fmt.println("1e10 to u32:", u32(big), "and -2.9 to u8:", u8(minus));
	var zero = 0.0;
	fmt.println("not a number to int:", int(zero / zero));
	fmt.println("infinity to i64:", i64(1 / zero));

	var n, m = 300, -1;
	fmt.println("300 to u8:", u8(n), "and to i8:", i8(n));
	fmt.println("-1 to u8:", u8(m), "and to u64:", u64(m));
	var tenth: f32 = 0.1;
	fmt.println("0.1 as f32 to f64:", f64(tenth), "and the constant:", f64(f32(0.1)));
	var large = 9007199254740993;
	fmt.println("9007199254740993 to f64 and back:", int(f64(large)));

	var euro: rune = 0x20ac;
	fmt.println("0x20ac to string:", string(euro));
	fmt.println("-1 to string:", string(m) == "\uFFFD");
	fmt.println("é to List<u8>:", List<u8>("é"));
	fmt.println("a bad byte to List<rune>:", List<rune>("a\xff"));
	fmt.println("half a surrogate pair to string:", List<u8>(string(rune(0xd800))));
	var xs: List<u8> = [1, 2, 3, 4];
	val a = Array<u8, 4>(xs);
	val p = (*Array<u8, 4>)(xs);
	xs[0] = 9;
	fmt.println("a list to an array:", a[0], "and to a pointer to one:", p[0]);

	var minusZero = -zero;
	fmt.println("the least of 0.0 and -0.0:", 1 / min(zero, minusZero));
	fmt.println("the greatest:", 1 / max(zero, minusZero));
}
```

```run
gloss run conversions/main.gl
```

```output
2.9 to int: 2 and -2.9: -2
1e10 to i8: 127 and -1e10: -128
1e10 to u32: 4294967295 and -2.9 to u8: 0
not a number to int: 0
infinity to i64: 9223372036854775807
300 to u8: 44 and to i8: 44
-1 to u8: 255 and to u64: 18446744073709551615
0.1 as f32 to f64: 0.10000000149011612 and the constant: 0.1
9007199254740993 to f64 and back: 9007199254740992
0x20ac to string: €
-1 to string: true
é to List<u8>: [195 169]
a bad byte to List<rune>: [97 65533]
half a surrogate pair to string: [239 191 189]
a list to an array: 1 and to a pointer to one: 9
the least of 0.0 and -0.0: -Inf
the greatest: +Inf
```

In words:

- **A whole number to a narrower one** keeps its low bits. To a wider one it keeps its value: the new bits are copies of the sign, or zero for a type without a sign.
- **A floating-point number to a whole one** loses its fraction, towards zero. If it is then too large or too small, it becomes the greatest or the least value of the type, and what is not a number becomes 0. The machine's own instruction does this on arm64 for 32 and 64 bits. On amd64 the compiler adds comparisons, which [[4.9]] shows.
- **To a floating-point number** the nearest one is taken, and of two that are as near the even one.
- **A whole number to a string** gives the UTF-8 of the character with that number. A number that is no character gives U+FFFD, three bytes.
- **Bytes to a string and back** are copied. **A string to a list of characters** decodes it, and each byte that is no UTF-8 gives a U+FFFD of its own.
- **A list to an array** copies the elements, and **to a pointer to one** gives a pointer to the same memory. If the list is shorter than the array the program panics: `cannot convert slice with length 1 to array or pointer to array with length 4`.
- **To an interface, a union or an `Option`** the value is stored with its type, its tag or nothing more: [[3.35]].

## How to test your own

Write a function for each pair of types, as `fn f(x: From) { _ = To(x); }`, and compare which of them your checker refuses. Then compile the program above.
