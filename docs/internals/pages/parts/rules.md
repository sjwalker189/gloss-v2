title: The machine-independent rules
tab: The general rules
chapter: 4.14
place: 1
need: Ten rules are required, for a few operations have no form in any machine. All others make the code better.
search: The 1,656 general rewrite rules and 61 division rules of the Gloss compiler by topic, with the idea behind each group. Which ten a compiler cannot do without, which are applied most often, the forms that they bring values into, what waits for a later pass, how a division becomes a product, and what to write first.

{{rulesch-trace sums opt in running/partsmade.gl | `(a + 3) + (b + 4) - (a * 5 - a * 3)` in the pass `opt`. The constants move outwards until they meet, and two products of `a` become one.}}

The rules are read and applied by [the engine of chapter 4.6](../rulesch/language.md), their conditions are [functions of chapter 4.7](../rulesch/helpers.md), and [the reference](../ref/rules-generic.md) has all of them. What is missing is the view from above: what do 1,656 rules want? Which of them can you leave out? This page answers these two questions, and has no algorithm of its own.

One warning first. Programs use few of the rules. An engine that gets each function of a library right may have most of them wrong, and [the last section](#testing-your-own) says what to do about it.

A **general rule** knows nothing of a machine. It says that one row of operations gives the same as another, and that the other is better. It is applied by three passes, [[passes:opt]], [[passes:middle opt]] and [[passes:late opt]], which differ in what came before them.

## The rules that you need

[[Lowering => 4.16]] has a rule for nearly each general operation. For these it has none, on neither machine: `ConstString`, `ConstSlice`, `ConstInterface`, `PtrIndex`, and the comparisons of an interface or a list with nil. And after [the aggregates are apart](aggregates.md) nobody can load a struct. So the general rules must have replaced them:

{{check parts-needed}}
| Rules that begin with | What they do |
| --- | --- |
| `(ConstString {str})` | a constant string is the address of its bytes, in the data of the program, and its length. For the empty one the address is nil |
| `(ConstSlice)` | the nil list is nil, 0 and 0 |
| `(ConstInterface)` | the nil interface is two words 0 |
| `(PtrIndex <t> ptr idx)` | the address of an element is `ptr` + `idx` * size |
| `(EqInter x y)` | an interface is only compared with nil here, and then its first word decides |
| `(NeqInter x y)` | the same, for unequal |
| `(EqSlice x y)` | a list is nil if its pointer is |
| `(NeqSlice x y)` | the same, for unequal |
| `(Load <t> _ _) && t.isStruct()` | a load of a struct is a load of each field, and a `StructMake` |
| `(Load <t> ptr mem) && t.isArray()` | a load of an array of one is a load of the element, and an `ArrayMake1` |

With these ten and [the file `dec`](../ref/rules-parts.md) every function of the check of this site comes through the lowering: the running programs, `std.json`, and functions at the limits. Without any one of the ten some function does not. That check takes the steps of [the pages before](aggregates.md), with only these rules, and looks at what the lowering leaves.

The table is not a proof for every program. Rules for a `Store` of a struct, for a `StructSelect` of a `StructMake`, for values of no size and for a [store of a load](#loads-and-stores) stand in the file as well. No function of the check stops without them: `dec` has the first two as well, and of the others nothing is left that somebody needs. Put them in all the same. They are five lines, and your builder may make what this one does not.

## All rules by topic

*Written out* counts each alternative of a rule as one. *Never* are those that [cannot apply in Gloss](../ref/rules-generic.md#rules-that-never-apply). *Applied* was counted on {{m parts.date}} at `{{m parts.commit}}`: `std.json`, `std.regex`, `std.time`, `std.text` and `std.http` for arm64, {{m parts.functions}} functions, in the three passes together.

{{check parts-topics}}
| Topic | Operations | Written out | Never | Applied |
| --- | --- | --: | --: | --: |
| [Sums, products and bits](../ref/rules-generic-arithmetic.md) | `Add(8\|16\|32\|64) Sub(8\|16\|32\|64) Mul(8\|16\|32\|64) Neg(8\|16\|32\|64) Com(8\|16\|32\|64) And(8\|16\|32\|64) Or(8\|16\|32\|64) Xor(8\|16\|32\|64) Mul(32\|64)uhilo Mul(32\|64)uover Add64carry Div128u Select(0\|1) BitLen* PopCount* Ctz*` | 473 | 17 | 3,861 |
| [Division and remainder](../ref/rules-generic-arithmetic.md#division) | `Div(8\|16\|32\|64) Div(8\|16\|32\|64)u Mod*` | 50 | 0 | 66 |
| [Floating point](../ref/rules-generic-arithmetic.md#floating-point) | `Add(32\|64)F Sub(32\|64)F Mul(32\|64)F Div(32\|64)F Neg(32\|64)F Floor Ceil Trunc RoundToEven Sqrt` | 23 | 0 | 1 |
| [Shifts and rotations](../ref/rules-generic-shifts.md) | `Lsh* Rsh* RotateLeft*` | 316 | 40 | 632 |
| [Widths and conversions](../ref/rules-generic-shifts.md#making-a-number-narrower) | `Trunc16to8 Trunc32to(8\|16) Trunc64to(8\|16\|32) ZeroExt* SignExt* Cvt* Round32F Round64F` | 74 | 0 | 7 |
| [Comparisons](../ref/rules-generic-tests.md) | `Eq(8\|16\|32\|64\|B) Neq(8\|16\|32\|64\|B) Eq(32\|64)F Neq(32\|64)F Less* Leq*` | 248 | 4 | 320 |
| [Conditions, bounds and branches](../ref/rules-generic-tests.md#not) | `Not AndB OrB CondSelect IsInBounds IsSliceInBounds Slicemask If Phi` | 233 | 0 | 1,349 |
| [Pointers and nil checks](../ref/rules-generic-memory.md#pointer-arithmetic) | `EqPtr NeqPtr IsNonNil NilCheck OffPtr PtrIndex AddPtr Convert` | 65 | 1 | 13,681 |
| [Loads and stores](../ref/rules-generic-memory.md) | `Load Store Move Zero` | 87 | 0 | 5,813 |
| [Aggregates](../ref/rules-generic-memory.md#structs-arrays-and-interfaces) | `StructSelect ArraySelect IMake Const(Interface\|String\|Slice) String(Ptr\|Len) Slice(Ptr\|Len\|Cap\|Make) (Eq\|Neq)(Inter\|Slice)` | 35 | 3 | 4,792 |
| [Calls](../ref/rules-generic-memory.md#results-of-calls) | `SelectN StaticLECall StaticCall MemEq InterLECall` | 52 | 3 | 101 |

The number of rules says nothing about their worth. 190 lines of the file were applied at all, 30,623 times, and ten of these lines make two thirds of that:

{{check parts-often}}
| Applied | Rules that begin with | What they do |
| --: | --- | --- |
| 7,145 | `(OffPtr (OffPtr p [y]) [x])` | two offsets become one |
| 3,280 | `(AddPtr <t> x (Const64 [c]))` | a pointer and a constant are an offset |
| 2,985 | `(StructSelect [i] x:(StructMake ___))` | a field of a struct that was just made |
| 2,417 | `(Load <t1> op:(OffPtr [o1] p1) move_:(Move [n] p2 src mem))` | a load from a copy is a load from the original |
| 1,203 | `(PtrIndex <t> ptr idx)` | required |
| 1,155 | `(NilCheck` | a pointer that cannot be nil |
| 972 | `(Sub64 x (Const64 <t> [c]))` | a difference with a constant is a sum |
| 851 | `(ConstString {str})` | required |
| 728 | `(Mul64 (Const64 [c]) (Const64 [d]))` | a product of constants |
| 479 | `(Add(64\|32\|16\|8) (Const(64\|32\|16\|8) [0]) x)` | adding 0 |

## The ideas

### Constants are computed, and wander outwards

An operation whose arguments are constants is a constant. This has to give **the same bits as the machine**: numbers wrap around at the width of the operation, `Div` leaves out the divisor 0, a shift by more than the width gives 0 or the sign, and a sum of floating-point numbers that is NaN is not folded, for the machine may make another NaN of it.

Then the forms. `x - 3` becomes `x + -3`, so that all other rules need to know sums only. `(x + 3) + y` becomes `3 + (x + y)`: the constant goes to the outside, where it meets the next one. To keep this from going round in a circle, the rules ask that the other two are not constants. The figure at the top shows it.

### One form for one meaning

If two values mean the same but look different, [[no later pass => 4.22]] finds them equal, and each rule has to be written twice. So the rules choose a form, not because it is faster:

| Instead of | The rules make |
| --- | --- |
| `x - c` | `x + -c` |
| `!(x < y)` | `y <= x` |
| `x < 1`, `1 <= x` | `x <= 0`, `0 < x` |
| `x - y == 0` | `x == y`, if the difference has no other use |
| `0 < x` where x is not negative | `x != 0` |
| `c <= x && x <= d` | one comparison without a sign, `x - c <= d - c` |
| `if !c` | `if c` with the ways exchanged |
| `x % c` | `x - x / c * c`, for a constant c. Without a sign and for a power of 2 it is `x & (c - 1)` |

An operation whose first two arguments can be exchanged needs no form for their order. The engine tries both.

### Shifts say when they are bounded

In Gloss a shift by 64 or more gives 0, or the sign for a shift to the right of a number with a sign. The machines take the lowest 6 bits of the count. So a shift costs a comparison more, unless somebody knows that the count is small. The number of a shift operation is this knowledge: `[true]` means that the count is below the width. A rule sets it for constants, [[prove => 4.24]] for others, and the lowering reads it. **It is a promise and not a question**: with a wrong `[true]` the program computes nonsense.

### Loads and stores

A load that follows a store to the same address is the stored value. The memory argument makes it easy: the store that a load sees is its last argument. The rules look past a few stores, never more than four, and at each they must know that it does not touch the place, by `disjoint` on two addresses and two sizes. The same is done for a `Zero`, whose bytes are 0, and for a `Move`, where the load goes to the original.

For stores there are the opposite: a store of what is there already, and a store of 0 into memory that is 0, are nothing.

A load can also be done now, if the address is one of [read-only data](../rulesch/memory.md): a word of a type's description, a function in a table of methods. In this way a call through an interface whose type is known becomes a plain call.

`(Store dst (Load src mem) mem)` of something that is no value must become a `Move`. No register could hold it.

### Checks that cannot fail

A bounds check with two constants, or of `x & 7` against 8, is decided. A nil check of the address of a variable, or of the result of an allocation, goes. What needs more thought than the shape of a value is the work of [[prove => 4.24]].

### Calls that the compiler knows

A copy of 8 bytes by `memmove` is a load and a store, if it is known where to. A comparison of memory with a constant length of 1, 2, 4 or 8 is one comparison. The result of an allocation is not nil, and storing 0 in it does nothing. These rules look for functions of the runtime by their names.

## What has to wait

A rule makes something easier for the machine and harder for the next pass. So some rules ask which pass is running, and some have a file and a pass of their own.

- **A product by a power of 2** becomes a shift in `middle opt` and `late opt`, but not in `opt`: `prove` knows a remainder as `x - x / c * c`, by its product.
- **Division** waits for [[passes:divisible]] and [[passes:divmod]], right after `prove`. It knows that `x / 10` is at most a tenth, and does not know this of a product and a shift.
- **Loads of read-only data**, and the names of functions in calls, are there from the start. They open new ways for everything else.
- **Strings and lists** stay whole [until calls are expanded](aggregates.md#a-phi-of-an-aggregate).

`middle opt` cleans up after `divmod`, and `late opt` after the aggregates are gone. Each of the three has the same rules, but for the products.

## Division

[Chapter 4.7](../rulesch/magic.md) has the arithmetic: which factor and which shift belong to a divisor, and why. These are the rules, in the order in which they are tried. n is the width.

1. `divisible` first, for `x % c == 0`. By then this has the form `x == x / c * c`. For a power of 2 it is `x & (c - 1) == 0`, with a sign too. For all others it is a product with the inverse of c, a rotation and one comparison. It is done only if the quotient has **no other use**. If it has, `x / c` is worked out anyway, and the product costs less than the second way.
2. With a sign, by a power of 2: a shift rounds down, and a quotient is rounded to 0. So c - 1 is added first if x is negative, and that is made without a branch, from the sign: `x >> (n - 1)` is all ones or all zeros, and a shift without a sign leaves the lowest bits of it.
3. With a sign, any other divisor: the high half of a product with the factor, shifted, and minus `x >> (n - 1)`, which adds 1 for a negative x. In up to 32 bits the product fits into 64, and there is no need for a high half. In 64 bits there are two forms, for an even factor and an odd one.
4. Without a sign, where x is known not to be negative: the form of 3 without the correction.
5. Without a sign otherwise: the factor has n + 1 bits. In 8 and 16 bits it fits. Else, if it is even, take half. If c is even, halve x and c first. If neither helps, the average of x and the high half is computed by an operation of its own, `Avg64u`, which cannot overflow.

{{dump ssa seventh divmod in running/partsmade.gl :: v7 = Hmul64 :: v13 = Sub64 | v7 = Hmul64, v11 = Rsh64x64, v4 = Rsh64x64 | `n / 7` for an `int`, among the values of two other quotients: a high half, a shift by 1, and the sign taken away.}}

The division by a power of 2 without a sign is a shift, and the remainder a mask. That is simple enough for `prove`, and so the general rules have it.

## What goes wrong otherwise

- **Two rules that undo each other.** The rounds do not end. [The driver](../rulesch/driver.md#when-it-ends) notices it after a while and stops the compiler. Make a list of your forms, as above, before you write rules.
- **A rule that uses a value again** without asking for `x.uses == 1`. It is right, but now both the old operation and the new one are computed.
- **A load moved into the wrong block.** The result of a rule stands where the root stood. A load has to stand where the old load was, `@x.block`, for only there its memory is the present one.
- **A constant with the wrong high bits.** The number of an `Add32` is kept with its sign in 64 bits. A rule that adds two and does not cut the sum makes a constant that is not equal to the same constant made elsewhere.
- **Floating point treated as numbers.** `x + 0` is not `x` if x is -0, and `x * 0` is not 0 for a NaN. `x == x` is no constant.

## Cost, and what to leave out

The three passes take 23% of the time of all passes in `std.http`: `opt` 10.6%, `late opt` 8.6%, `middle opt` 3.8%. No other work but the registers takes as much. In the functions of the check, `opt` leaves 6% fewer values than it finds, and `late opt` 19%.

Write them in this order:

1. The ten that are required, `dec`, and a selection of a make operation. Everything runs.
2. `OffPtr`, `AddPtr`, constants in sums and products, `x + 0`, `x * 1`, `If` of a constant and of `Not`. These are nearly half of all applications.
3. Loads after stores and moves. They make structs disappear that were only written to be read.
4. Nil checks and comparisons.
5. Division. Without it each quotient is an instruction of ten steps or more, and still right. Do not leave out the check of the divisor 0, and that the smallest number by -1 gives itself.
6. The rest when a program that you care about needs it.

## Testing your own

Compare each pass with the compiler, as [chapter 4.6 says](../rulesch/driver.md#testing-your-own), in [the text form](form.md), which has the types and the read-only symbols that conditions ask for.

**Functions from programs say little about single rules.** Those of three packages and hundreds of small programs use 208 of the 1,717. So `docs/internals/running/parts-rules.txt` has a function for each written rule that one could be found for, most of them three to six values long: constants at the limits of each width, the same value twice, a shift by the width and by one less, an address at two offsets. The check compares what comes out with the compiler, and then leaves out each rule once. Some function has to show it. A second sort has a rule that must **not** apply: the value has another use, a number is one too large. If you have no compiler to ask, these are still the functions to try.

A rule of your own is tested against arithmetic. Write its left and right side as two functions that [[may not be inlined => 3.25]] and whose arguments are not constant, and compare them for 0, 1, -1, the smallest and the largest number and those next to them, in every width. For 8 bits take all 65,536 pairs. Turn the rule off, and the same test has to pass: otherwise it is the test that is wrong.

`-d=ssa/opt/debug=2` prints every rewrite. If a program is wrong, turn passes off [until one is left](../ssa/passes.md), and then look at the rewrites of that pass in the function that differs.
