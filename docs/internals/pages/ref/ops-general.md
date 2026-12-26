title: General operations
tab: General SSA operations
chapter: R.12
place: 2
need: Reference. The table is made from the source each time the site is; what an operation computes is written by hand.
search: Every general SSA operation of the Gloss compiler, with its arguments, a formula for what it computes, the type of its result, its auxiliary value and its flags. A second table has the general kinds of blocks.

These are the operations that the builder of SSA makes of a program, and that the [[general rules => 4.14]] rewrite. [How the tables are read](ops.md) explains the columns and the formulas.

A number in a name is the size of the arguments in bits. `F` after it means floating point, `U` or `u` numbers from 0 on. A shift has the size of the shifted number and that of the count: `Rsh16Ux8` shifts 16 bits to the right by a count of 8.

{{dump ssa area start :: b6: :: Plain | Mul64F | The first arm of `area` as SSA is built, with `Mul64F` for a product of two `f64`.}}

What the table leaves out of single operations is this:

- The number of a shift is a promise: if it is `true`, the count is known to be smaller than the size, and a machine may leave out what it would do for larger ones.
- The number of a signed `Div` or `Mod` is a promise too: if it is `true`, the divisor is known not to be -1, or the other number not to be the lowest one. Only there the quotient does not fit.
- `Cvt64Fto32` and its like give for a number that does not fit, and for a NaN, what the machine's instruction gives. The builder of SSA adds what is missing for each machine, for Gloss wants the nearest number that fits, and 0 for a NaN.
- Operations with `LE` in the middle of their name are calls whose arguments and results are still whole. The pass "expand calls" puts them into registers and on the stack, and makes the calls without `LE` of them.
- The atomic operations that say `Variant` are for arm64 processors with the LSE extension. The builder makes both forms, with a test of the processor between them.
- Nothing in Gloss makes the operations for machines of 32 bits, for loong64, ppc64 and complex numbers. They are in the table because Go's compiler had them.

{{table ops-generic}}

## Kinds of blocks

A block ends by going to one of its successors. Its kind says how the block chooses, and its control is the value that it looks at, `a` in the formula.

{{table ops-generic-blocks}}
