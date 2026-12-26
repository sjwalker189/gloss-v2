title: Where arguments and results are
tab: Calling convention
chapter: 4.1
place: 1
need: Required. Another assignment would also work, if the assembly of the runtime and the package reflect were changed with it.
search: How the Gloss compiler decides in which registers the arguments and results of a function are, on arm64 and amd64. It gives the registers in their order, how a type is taken apart, the rule that a value is in registers whole or not at all, the algorithm as pseudocode, and what every other register is kept for.

{{dump ssa area expand calls :: = ArgFloatReg :: = ArgIntReg | ArgFloatReg, ArgIntReg | The parameter `s` of `area` when the function begins, on arm64. Its two numbers are in the first two registers for floating-point numbers, F0 and F1, and its tag is in the first of the others, R0.}}

A function is compiled without a look at those who call it. They may be in another package, or call it through a variable. So both sides must know, from the types of the parameters and results alone, where each value is when the call happens. This agreement is the [[calling convention]].

The simplest one puts everything on the stack, and assembly still [uses it](calls.md#the-older-convention). Compiled code uses registers, which saves a store and a load for each argument. This convention has the name [[ABIInternal]], since nothing outside the toolchain may rely on it.

**In** come the types of the parameters and of the results, each with its size, its alignment and the offsets of its fields. [[The layout of types => 3.14]] gives those: a field stands at the next multiple of its alignment, and an enum or a tuple is [[laid out as a struct => 3.2]]. **Out** goes for each parameter and result a list of registers, or a place on the stack. This page has the rule for registers, and [the next](calls.md) what the stack looks like around it.

## The parts of a value

An argument is often more than a register holds. A `string` is an address and a length, and `area` takes a `Shape`. In memory a `Shape` is three slots: two numbers that its variants share, `_0` and `_1`, and `_tag`, a byte that says which variant it is.

A value is taken apart until each piece fits into one register. These pieces are its **parts**. A part is a whole number, a pointer or a bool, which goes into a register for integers and is called a *word* below, or a floating-point number, which goes into one of the other sort.

{{check ssaabi-parts}}
| Type | Its parts, by their offsets |
| --- | --- |
| `bool`, `u8`, `i16`, `u32`, `int`, `uintptr` | 0 word |
| `*int`, `?*int`, `Map<int, int>`, `fn(int)` | 0 word |
| `f32`, `f64` | 0 float |
| `string`, `any` | 0, 8 word |
| `List<int>` | 0, 8, 16 word |
| `Array<T, 0>` | none |
| `Array<T, 1>` | 0 float |
| `Array<T, 2>` | none, and nothing that it is in |

The row for an array of one is for `Array<f64, 1>`: it has the parts of its element. Any interface has the parts of `any`. A struct has the parts of its fields, in their order. By the time the back end works, an enum and a tuple are structs too, and an `Option` of a pointer is a pointer.

**An array of two or more elements has no parts, and neither has any value that contains one**, however small. `Array<u8, 2>` would fit into a register. But an array is indexed by numbers that are known only when the program runs, and a register has no address. The function would have to store the array first in any case. This is decided by the number of elements alone: an array of three empty structs counts too.

```pseudo | The parts of a type whose value begins at the offset `at`. NONE means that no registers will do.
partsOf(t, at):
    if t is a struct:
        list <- empty
        for each field f of t, in order:
            p <- partsOf(f.type,
                         at + f.offset)
            if p = NONE: return NONE
            add p to the end of list
        return list
    if t is an array:
        if it has 0 elements:
            return empty
        if it has 1 element:
            return partsOf(element, at)
        return NONE
    if t is a string or an interface:
        return 2 words of 8 bytes,
               at at and at + 8
    if t is a list:
        return 3 words of 8 bytes,
               at at, at + 8 and at + 16
    if t is f32 or f64:
        return 1 float of t's size, at at
    return 1 word of t's size, at at
```

A field without a size, such as an empty struct, has no parts and does no harm. Padding is nobody's part, so it is not passed.

(The back end knows two more sorts of types, which today's Gloss cannot write. A complex number, which some older code of the toolchain has, is two floats, each half its size. A vector, an experiment that is off, is one float of its whole size.)

## The registers

{{table ssaabi-registers}}

Words are counted by one column and floats by the other, each from number 0 on. On arm64 they are the first sixteen of each sort. On amd64 there are fewer registers, and some are left out on purpose: `DX` has [the closure](#every-other-register), and `R12` and `R13` are free for the code at a function's start, which runs before the arguments are safe. The order of the others could have been any.

## The assignment

```pseudo | Where parameters and results go. `ints` and `floats` are the numbers of registers: 16 and 16 on arm64, 9 and 15 on amd64. A receiver is the first parameter.
assign(params, results, ints, floats):
    stack <- 0      -- bytes on the stack
    spill <- 0      -- and for spills
    usedI <- 0      -- registers in use
    usedF <- 0
    for each p of params, in order:
        place(p, false)
    stack <- roundUp(stack, 8)
    usedI <- 0      -- results start again
    usedF <- 0
    for each r of results, in order:
        place(r, true)
    stack <- roundUp(stack, 8)
    spillArea <- stack
    spillSize <- roundUp(spill, 8)
    width <- spillArea + spillSize

place(p, isResult):
    parts <- partsOf(p.type, 0)
    i <- the number of words in parts
    f <- the number of floats in parts
    a <- p.type's alignment
    if p.type has size 0
    or parts = NONE
    or usedI + i > ints
    or usedF + f > floats:
        stack <- roundUp(stack, a)
        p.place <- stack   -- on the stack
        stack <- stack + p.type's size
        return      -- usedI, usedF stay
    for each part, in order:
        if it is a word:
            it gets word register usedI
            usedI <- usedI + 1
        else:
            it gets float register usedF
            usedF <- usedF + 1
    if not isResult:
        spill <- roundUp(spill, a)
        p.room <- spill    -- in the
                           -- spill area
        spill <- spill + p.type's size
```

`roundUp(n, a)` is the smallest multiple of `a` that is not below `n`. Alignments are 1, 2, 4 or 8. [The next page](calls.md) says what the places on the stack and the [[spill area]] are for.

Four things in it are easily missed.

**All or nothing.** If a value has more parts than registers are left, all of it is on the stack, and it takes no register. Half a value in registers would help little, and every piece of code that takes the address of a parameter would have to put the halves together.

**What does not fit ends nothing.** A later value that needs fewer registers still gets them. So the order of parameters matters, and the assignment is not a prefix of the list.

**Results begin again at the first register.** The arguments are used up when the function returns, so results take the same registers, counted from 0.

**A value without a size is on the stack**, even if it is alone. It takes no bytes there, but its alignment counts: an `Array<int, 0>` moves what follows it to a multiple of 8.

## Examples

`area` on both machines. The last column is an offset on the stack: [how to read it](calls.md#the-stack-of-the-caller) comes on the next page.

```ssaabi | `area(Shape.Circle(1.0))` is called with 1.0 in F0 or X0, nothing of interest in the next, and 0 in R0 or AX. The answer comes back in F0 or X0. A part is written as its offset, its sort (`f` for a float) and its size in bits.
struct Shape { _0: f64, _1: f64, _tag: u8 }
fn area(s: Shape) f64
```

The next one runs out of registers. `y` needs six and amd64 has one left, so all of `y` is on the stack. `n` needs one and gets it.

```ssaabi | A value that does not fit, and one after it that does. On arm64 all four fit.
struct Big { a: int, b: int, c: int, d: int, e: int, f: int }
fn mix(s: string, x: Big, y: Big, n: int) (Big, bool)
```

And the special cases:

```ssaabi | Values that are never in registers, and what they do to those after them. The part of `t` that has no size does no harm. `z` takes no bytes, but `b` would begin at a multiple of 8 if it were on the stack too.
struct Nothing {}
struct Tagged { n: i32, none: Nothing }
fn odd(e: Nothing, a: u8, t: Tagged, z: Array<int, 0>, p: Array<u8, 3>, q: Array<Tagged, 1>, b: u8) Nothing
```

## What stands in a register

A part of 8, 16 or 32 bits is in the lowest bits. **What is above it may be anything**, for arguments and for results. Who needs the whole register must extend the value first, by its sign or with zeros. In the figure at the top of the page that is not to be seen, but a later pass puts `MOVBUreg` behind the tag, which clears all but its 8 bits, before it is compared.

An `f32` is in the lowest 32 bits of its register, in its own format, not as an `f64`.

A `bool` is a byte that is 0 or 1.

## What counts as a parameter

- A receiver is the first parameter: `self` by itself for a pointer, and with all its parts for a value. A method that is called through an interface gets the interface's second word, and is [[compiled for that => 3.22]].
- A function that is compiled once for several types has one parameter more, the address of its [[dictionary => 3.21]]. It comes after the receiver, if there is one, and before all others.
- The variables that a closure has caught are no parameters. The caller has the closure's address in one register that is kept for it, and the closure loads them from there.
- A variadic parameter is the list that has been made of the arguments.
- A task or a deferred call is started with a closure that takes no arguments and gives no result. [[An earlier step => 3.18]] has put the arguments into it.

## Every other register

A call must be able to say what becomes of the other registers. The rule could not be simpler: **a call overwrites them all**. No function saves a register for its caller. What a caller needs after the call, it has stored before. Only registers with a fixed meaning are the same after the call.

{{check ssaabi-others ARM64}}
| arm64 | After a call | When a function begins |
| --- | --- | --- |
| `R16, R17` | overwritten | anything. The linker's code for far calls uses them on the way |
| `R18` | nobody's | macOS keeps it, so no code touches it on any system |
| `R19-R25` | overwritten | anything |
| `R26` | overwritten | the closure, if one is called; else anything |
| `R27` | overwritten by the assembler | anything: the assembler builds large constants and addresses in it |
| `g` | overwritten in the table of operations, and yet the same: every function leaves it alone | the record of the current [[task]], R28 |
| `R29` | as before | the frame pointer |
| `R30` | overwritten by the call itself | the address to return to |
| `ZERO` | as before | always 0 |
| `SP` | as before | the stack pointer |
| `F16-F31` | overwritten | anything |

{{check ssaabi-others AMD64}}
| amd64 | After a call | When a function begins |
| --- | --- | --- |
| `DX` | overwritten | the closure, if one is called; else anything |
| `SP` | as before | the stack pointer, which points at the address to return to |
| `BP` | overwritten in the table of operations, and yet the same: a function that uses it brings it back | the frame pointer |
| `R12, R13` | overwritten | anything: the code at a function's start may use them before the arguments are safe |
| `g` | overwritten in the table, and yet the same | the record of the current [[task]], R14 |
| `R15` | overwritten | anything |
| `X15` | as before | 0, all 128 bits: compiled code clears memory with it |
| `X16-X31` | overwritten | anything; a processor without AVX-512 does not have them |
| `K0` | as before | nothing: no code uses it |
| `K1-K7` | overwritten | anything; as X16 |

The first column is every register that the tables of [arm64](../ref/ops-arm64.md#registers) and [amd64](../ref/ops-amd64.md#registers) have and that is not given to arguments, and `R18` and `R27`, which the compiler does not know. The second is held to what the operation `CALLstatic` says that it overwrites.

A few functions of the runtime are called in places where nothing may be overwritten, such as in the middle of a store. They have [rules of their own](../ref/runtime-calls.md#functions-with-rules-of-their-own), and the operations that call them say which registers they change.

The other choice, some registers that every function must give back as they were, is what C does. There a function that keeps a value over a call saves nothing before it. But each function that uses such a register has to save it, and whoever looks at a stack from outside has to undo that function by function: the collector, which must find every pointer, a panic, and a stack that is copied. With this rule, at a call every value that is still needed is in the frame of its function, at a place that [[a table => 5.3]] names.
