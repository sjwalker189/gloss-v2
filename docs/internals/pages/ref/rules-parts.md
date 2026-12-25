title: Rules for aggregates and division
tab: Rules: aggregates, division
chapter: R.16
place: 1
need: Reference, made from the text of the rules.
search: The rewrite rules of the Gloss compiler that take strings, lists, interfaces and complex numbers apart, those for tests of divisibility, and those that turn a division by a constant into a multiplication and shifts.

Three small sets of rules are each applied by a pass of their own, at the point where they are needed and no earlier. [General rules](rules-generic.md) says how to read them. Those further up are tried first.

## The passes and their files

`divisible` and `divmod` come after [[passes:prove]], which knows a division and would not know the multiplication that replaces it. `dec` comes after calls have their registers. The files `dec` and `dec64` go with [[4.13]], the other two with [[4.14]] and [[4.7]].

An operation can have rules in several of these files. Only those of the pass at work are tried. The table includes the [rules of dec64](rules-dec64.md), which Gloss does not use.

{{table rules-parts}}

## Complex numbers

A complex number is two floating-point numbers, the real part at the lower address. A load becomes two loads, and a store two stores. The other half of each aggregate is the same: what selects a part of a load becomes a load of the part. The new load stands in the block of the old one (`@x.block`), as it needs the same state of memory.

{{rules dec | ComplexReal ComplexImag}}

## Strings and lists

The parts of what was just made, and the parts of what is loaded.

{{rules dec | StringPtr StringLen SlicePtr SliceLen SliceCap SlicePtrUnchecked}}

## Interfaces

The first word is the type or the table of methods, the second the data.

{{rules dec | ITab IData IMake}}

## Structs and arrays

These clean up what the rules above leave. Some are [general rules](rules-generic-memory.md#structs-arrays-and-interfaces) as well, but those are not applied by this pass. What has the shape of a single pointer is that pointer.

{{rules dec | StructSelect StructMake ArraySelect ArrayMake1}}

## Loads and stores of aggregates

A load of a whole aggregate makes it of its words. A store writes the words one after the other, the first word first: the innermost store is the earliest.

{{rules dec | Load Store}}

## Divisibility

`x % c == 0` needs no division. The pass `opt` has turned it into `x == (x/c)*c`. For a power of two, the low bits are tested. For another constant `c = d * 2^k` with `d` odd, `x` is multiplied by the inverse of `d`, which gives a small number exactly for the multiples of `d`. Rotating right by `k` bits puts the low bits, which must be 0, to the top, and one comparison without a sign tests both. With a sign, a number is added first that moves the range to start at 0. The functions `udivisible` and `sdivisible` work out the constants, [[4.7]]. For these other constants, a division whose quotient is needed elsewhere (`div.uses` is not 1) stays.

{{rules divisible | Eq* Neq*}}

## Division by a constant

By a power of two, `n / c` is a shift. For a negative `n` it would round down where the language rounds towards 0, so `c-1` is added first, made from the sign of `n`.

By another constant, `n / c` is a multiplication by a rounded `2^k / c`, of which the upper part is kept. The difficulty is only that this number can need one bit more than a register has. So there are eight cases, tried in this order for each width: a product of twice the width that fits a register, a factor that is even and can be halved, and so on. `umagic` and `smagic` give the factor `m` and the shift `s`, [[4.7]].

1. Signed, and the double width fits a register: multiply, shift, and take away the sign of `x`, which adds 1 for a negative one.
2. Signed, `m` even: the upper half of the product with `m/2`, and one shift less.
3. Signed, `m` odd: `m` does not fit as a number with a sign. The product is too small by `x`, which is added.
4. Unsigned, and `x` is known to have its highest bit 0: as with a sign, without the correction. `t.isSigned()` says so: [[passes:prove]] makes an unsigned division of a signed one whose numbers are not negative, and its type stays signed.
5. Unsigned, and twice the width and one bit more fit a register: multiply by the whole factor, `2^N + m`.
6. Unsigned, `m` even: half the factor fits.
7. Unsigned, `c` even: shift `x` right by one first, which leaves room for the factor.
8. Unsigned, anything else: the sum of `x` and the upper half has a carry, which `Avg64u`, the average of two numbers, keeps.

With registers of 64 bits, every division of 8 or 16 bits ends at case 1, 4 or 5, and a signed one of 32 bits at case 1. So cases 2 and 3 are for 64 bits, and 6, 7 and 8 for 32 and 64. The rules for machines of 32 bits are among them, and marked.

{{rules divmod | Div(8|16|32|64)}}

Without a sign:

{{rules divmod | Div(8|16|32|64)u}}
