title: Constants: declarations
tab: Declared constants
chapter: 2.9
place: 6
need: Required.
search: How the Gloss compiler treats const and val. It explains in which order package constants are worked out, how it tells a constant of the compiler from one that is computed when the program starts, when a val is a constant, how constants reach the back end and are rounded, what they cost, and how to test an evaluator of your own.

```file consts/main.gl | Constants of both kinds, and what rounding there is.
import std.fmt;

const Third = 1.0 / 3;
const Primes = [2, 3, 5];
const Total = sum(Primes);

fn sum(xs: List<int>) int {
	var n = 0;
	for x in xs { n += x; }
	return n;
}

fn main() {
	val k = 7; // a constant without a type
	var small: u8 = 1;
	small += k;
	fmt.println(small, k * 0.5, Total, Third * 3 == 1);

	var a, b = 0.1, 0.2;
	fmt.println(0.1 + 0.2 == 0.3, a + b == 0.3);
	var tenth: f32 = 0.1;
	fmt.println(f64(f32(0.1)), f64(tenth));
}
```

```run
gloss run consts/main.gl
```

```output
8 3.5 10 true
true false
0.1 0.10000000149011612
```

`Third` is a constant as the pages before describe them. `Primes` is a list, and `Total` the result of a function: no compiler can write them as a number into an instruction. Gloss has one word for both. The second kind is a variable that is set before `main` runs and that nothing may change afterwards. This page calls it a **computed constant**.

So the checker has to answer three questions: which of the two a `const` is, in which order the values are found, and what a `val` in a function is.

## Which kind a const is

The question comes early. When the names of a package are entered into [[its scope => 2.7]] each gets an object, and a constant's object is another than a variable's. At that moment no type is known, not even what a name in another declaration is. So the decision is made from the form of the value alone:

```pseudo | Whether the value e of a const has to be computed when the program starts. A type is a name of a type; a struct and an enum are types, and their calls make a value.
computed(e):
    a literal: no
    (x): computed(x)
    &x, *x: yes
    another operator: yes, if
        an operand is computed
    a name: computedName(name)
    a.b:
        if a is no imported package: yes
        if b is a variable or a function
            of the package, or a computed
            constant: yes
        no
    f(args):
        if f is a name:
            if this package declares it:
                yes, unless it is a type
                that is no struct or enum
            else if an import gives it:
                yes, unless it is a type
            else if it is predeclared:
                yes, unless it is a type,
                len, cap, min or max
            else: yes
        else if f is unsafe.sizeof,
                alignof or offsetof: no
        else if f is a.b and
                computed(a.b): yes
        else if f is no a.b: yes
        yes, if an argument is computed
    anything else: yes

computedName(name):
    if this package declares it:
        a const: as that const is
        a var or a function: yes
        a type: no
    if an import gives it:
        yes, if it is a variable, a
        function or a computed constant
    no, if it is true, false, nil or _
    yes
```

"Anything else" has the lists, the maps, templates with `${`, `if` and `match`, and a field of a value. The names `None` and those of variants are neither declared by a name alone nor predeclared, so they come to the last line: yes.

Three cases are easy to miss:

- A const that names itself, by way of others or not, is met again while it is being decided. The answer is no then, but only on this way round: in `const A = B; const B = A + f(1);` both are computed, because of `f`. So an answer that rests on such a no must not be kept, and every other one must: 40 constants that each name the next one twice ask 2^40 questions otherwise. The simplest right way needs no recursion: begin with "no" for every const, and go over all of them until nothing changes, making a "yes" of each that has a reason. A cycle with no other reason stays "no", and [the next step](#in-which-order) reports it. One of computed constants is reported with [[the order of variables => 2.16]].
- If a declaration has more names than values, or fewer, none of its constants is computed. A name without a value is an error later, and so is a value without a name, as in `const A = 1, 2`.
- `const A = u8.Max` is computed, by the line `a.b`: `u8` is no package. It works, but `A` can be no length of an array.

{{check consts-computed}}
| Declaration | Kind |
|---|---|
| `const A = 1 << 10;` | constant |
| `const A = B + 1; const B = len("four");` | constant |
| `const A = f(1); fn f(x: int) int { return x; }` | computed |
| `const A = B; const B = [1, 2];` | computed |
| `const A = u8(3); ` | constant |
| `const A = S(1); struct S { x: int }` | computed |
| `const A = T(1); type T int;` | constant |
| `const A = u8.Max;` | computed |
| `const A = max(1, 2);` | constant |
| `const A: ?int = None;` | computed |
| `const A = math.Pi;` | constant |
| `const A = math.sqrt(2);` | computed |

The decision can be wrong in one direction. A value whose form says "constant" and that turns out not to be one is refused: `const A = max(u8(3), 7)` gives `max(u8(3), 7) is not constant`. Nothing goes from the first kind to the second later, because uses may have been checked already.

A name can have only one of the kinds for a whole package, so no user of it has to know. An array's length takes only the first kind.

## In which order

Constants of a package may stand in any order and use each other. The checker follows the uses:

```pseudo | done and busy are sets of constants, empty when the package begins. The types that constants are declared with are known before the first call.
find(k):
    if k is of another package: return
    if k is in busy:
        take k out of busy
        message at the name in k's
            declaration: "constant k is
            defined by itself"
        return
    if k is in done: return
    add k to done and to busy
    if the const has a type T:
        k's type is T
    if its declaration has no value for k:
        message at the name: "constant k
                       needs a value"
        take k out of busy
        return
    x <- check(k's value, hint: T, if any)
    if x is valid and has no value:
        message where the value begins:
            "CODE is not constant"
    else if x is valid and there is a T:
        give(x, T, "constant declaration")
        if x can be a T by its kind:
            k's value is that of x, and
            towhole of it if T is a type
            of whole numbers and x whole
    else if x is valid:
        k's type and value are those of x
    take k out of busy
```

`find(k)` is called when the name of a constant is met in an expression, before its value is used. When the name is that of a computed constant or a package variable, only its type is needed. If it was declared with one, nothing happens. If not, its value is checked now, and the constants in it are found on the way. When all declarations are entered, [[the checker goes over the names => 2.6]] of the package, sorted by their bytes, and checks what each stands for: the body of a function, the value of a variable or of a computed constant, and for a constant `find`. So every constant is found in the end. The order decides nothing but which constant of a cycle is reported: the first that is met.

While `find` checks a value it works in the file and the scope of that declaration, and in no function, and goes back to its own place afterwards.

`const Big = 1 << 70` has no type, so `Big` is an untyped int wherever it is used: `f64(Big)` is allowed and `var x = Big` is not. `const Seven: u8 = 7` is a `u8` everywhere. What an expression gets for the name of a constant follows from what `find` left:

| Type | Value | The operand of the name |
|---|---|---|
| yes | yes | a constant |
| yes | no | a value of the type, not constant. It was declared with a type, and its value is an error or needs itself |
| no | no | invalid |

If `give` has an error because the value does not fit, the value stays all the same. After `const A: u8 = 300` the sum `A + 1` is one more error, `constant 301 overflows u8`.

{{check consts-values}}
| Declarations | What comes of `A` |
|---|---|
| `const A = B + 1; const B = 2;` | untyped int, `3` |
| `const A: f32 = 1;` | f32, `1` |
| `const A, B = 1, 2.5;` | untyped int, `1` |
| `const A = A + 1;` | `constant A is defined by itself` |
| `const A = B; const B = C; const C = A;` | `constant A is defined by itself` |
| `const A: u8 = B; const B = A;` | `constant A is defined by itself` |
| `const B, A = 1;` | `constant A needs a value` |
| `const A: u8 = 300;` | `cannot use 300 (300 overflows u8) as u8 value in constant declaration` |

Computed constants are variables from here on. They are set in the order of [[package variables => 2.16]], each after those that its value needs, and a cycle among them is found there. Their object has a mark, `fixed`, and the checks for assignments refuse to change anything that is reached from it without a pointer.

## val in a function

Inside a function there is no `const`. A `val` whose value is constant is one:

```pseudo | val name = e and val name: T = e. x is the operand of e.
if x has a value, name is not _, and
        nothing takes the address of name:
    if there is a T: give(x, T, ...)
        and if T has no basic type under
        it, name is a variable
    name is a constant with x's value, and
        the type T, or x's own
else:
    name is a variable that cannot be
        changed, of the type T or the
        default of x's type
```

Without a type the constant stays untyped, just as it is with `const`. So `val k = 1` can be added to a `u8` and to an `f64` in the next line. `var k = 1` could not.

A constant has no place in memory. If the function has `&k`, or calls a method that takes `&self` on it, in the block where `k` is declared or in one inside it, then `k` has to be a variable. The checker looks for these uses in the tree of the function before it decides. The names in `val a, b = 1, 2` are each decided alone. In `if val k = 1` the name is a pattern, and never a constant.

## Where the rounding happens

The value goes to [[the unit => 3.5]] with all its bits: the page on [the container](../pkgbits/writing.md) has the codes, and its bytes. A whole number that becomes an `f64` is written as a Fraction, and a fraction that becomes an `int` as a Whole. So the back end gets a third for `Third`, and the type `f64` beside it.

The back end reads a constant with its type, and rounds it at once to [the nearest](numbers.md#the-nearest-number-of-the-machine) `f64` or `f32`. This is the only rounding that a program sees. The front end does not do it, and so the same steps can give another result with variables. The last four numbers of the program above are examples: `0.1 + 0.2` is 0.3 as constants, and not with `a` and `b`. And `f64(f32(0.1))` prints 0.1, while the same through the variable `tenth` prints what is left of it in 32 bits.

In Go `float32(0.1)` rounds the constant, and `float64(float32(0.1))` is not 0.1. Gloss keeps what was written.

The back end folds too, much later, [[when values are in SSA form => 4.14]]: `x * 2` with an `x` that turns out to be 21. There the numbers have their machine types, and overflow and rounding are those of the machine. The two never mix. What the checker folds is what the language calls constant, and a program may depend on it. What the back end folds is an optimization, and nobody may. Both use one package for the arithmetic, `internal/go/constant`, so `&^` cannot mean two things. It takes the operators as numbers of `token.Token`, and there `/` is two: `QUO` gives a fraction, and `QUO_ASSIGN` a quotient that is cut off. Which numbers these are is seen in no file.

## What it costs

In {{m constsarea.packages}} packages of the toolchain and the library, {{m constsarea.all}} expressions are constants, and {{m constsarea.folded}} of these are made by an operator, a conversion or a call. {{m constsarea.wide}} do not fit an `i64` or are fractions, and none is Rounded. The compiler keeps small whole numbers in the value itself and calls the long arithmetic only when a sum has more than 63 bits or a factor more than 32. That test is worth having. Everything else can be as slow as it is on these pages.

Text is the exception. `"a" + "b" + ...` over a thousand lines makes a thousand strings, each longer than the last. The compiler keeps a sum of texts as a pair, and puts it together when somebody asks for the bytes.

## What a first version can leave out

- Rounded numbers, as [the first page](values.md#why-not-simply-f64) says.
- `min`, `max`, `len` as constants. {{m constsarea.calls}} constants of the tree are such calls.
- Computed constants, if you write `var` for them. The compiler and the library use them, so they are needed before you compile those.
- The wording of the messages.

## Testing your own

1. **The tables of these pages.** Each row with a value or a message was made with the compiler.
2. **Expressions made at random**, and the compiler as the judge. Put each in a function of its own, `fn t() { val k = E; _ = k; }`, and let `$T/glossc -p main -importcfg importcfg main.gl` report the errors of all functions at once. To see the values, print them from a program: `fmt.println(E)` for text, bools and whole numbers, and for fractions the bits of `f64(E)`. A comparison shows more than a printed number: `E * d == n` is true only if `E` is exactly `n/d`.
3. **Make the edges likely.** Random numbers of a uniform size find nothing. Take the least and the greatest of each type and their neighbours, powers of two up to 2^4096, exponents near 1233 and 646456993, numbers just beside the middle of two `f64`, and an operand of the wrong kind now and then.
4. **The long division**, against multiplication: `q * b + r` is `a`, and `r` is less than `b`. Take digits that are 0, 1, 2^31, 2^32 - 1 and 2^32 - 2 more often than others.
5. **The tree.** Every constant of the compiler's own packages, worked out from the values of its operands.

The site does all of it. `gen/consts.gl` and `gen/constsbig.gl` are an evaluator that follows these pages. On every check it gets {{m constsarea.made}} expressions made at random and all constants of {{m constsarea.packages}} packages. It has to give the type, the value, the member of a union and every message with its place just as the compiler's checker does. The bits of an `f64` or `f32` are held to a program that prints them, and not to the checker, which never rounds.
