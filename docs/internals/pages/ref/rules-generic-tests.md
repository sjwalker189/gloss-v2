title: General rules: comparisons and conditions
tab: General rules: conditions
chapter: R.15
place: 4
need: Reference, made from the text of the rules.
search: The machine-independent rewrite rules of the Gloss compiler for comparisons, booleans, bounds checks, conditional selection, comparisons of pointers, branches and phis.

A comparison that is known becomes `true` or `false`, and then the branch that hangs on it goes away. The others are brought into few forms. A comparison with 0 is preferred, since both machines have it for less. There is no `Greater`: the front end turns `x > y` into `Less y x`. [General rules](rules-generic.md) says how to read the rules. Those further up are tried first.

## Equal and not equal

A value is equal to itself. Comparisons of bools with a constant are the bool or its opposite.

{{rules generic | Eq(8|16|32|64|B) Neq(8|16|32|64|B) :: (Eq8 (CvtBoolToUint8 x) (CvtBoolToUint8 y)) :: (NeqB (Not x) y)}}

What was done to one side with a constant is undone on the other: `x + 3 == 5` is `x == 2`. This is right for any operation that gives no result twice, even if it overflows, and multiplying by an odd number is one. The condition asks that nothing else needs the sum, as otherwise both would have to be computed.

{{rules generic | Eq(8|16|32|64|B) Neq(8|16|32|64|B) :: (Eq(64|32|16|8) (Const(64|32|16|8) <t> [c]) o:(Add(64|32|16|8) :: ((Eq|Neq)8 (Const8 <t> [c]) o:(Mul8}}

A test for divisibility is done with 32 bits on a machine without rotations of 8 and 16 bits. A test of a single bit against itself becomes one against 0. A bool that was made a number and is compared with 0 or 1 is that bool again.

{{rules generic | Eq(8|16|32|64|B) Neq(8|16|32|64|B) :: (Eq(64|32|16|8) (Const(64|32|16|8) [c]) (Const(64|32|16|8) [d])) :: $}}

## Less, with a sign

Next to the smallest and the largest number, and next to 0 for a number that is not negative, only one value is left on one side. `Less` and `Leq` are then an `Eq`, or known.

{{rules generic | Less(8|16|32|64) Leq(8|16|32|64)}}

## Less, without a sign

The same with 0 as the smallest number and `[-1]`, which has all bits set, as the largest.

{{rules generic | Less(8|16|32|64)U Leq(8|16|32|64)U}}

## Comparisons of floating point

Only of constants. `x == x` stays: it is false for a NaN.

{{rules generic | Eq(32|64)F Neq(32|64)F Less(32|64)F Leq(32|64)F}}

## Not

The opposite of a comparison of whole numbers is another comparison. That of a `Less` of floating point is none, because both are false if one side is a NaN.

{{rules generic | Not}}

## And, and or, of two conditions

`2 <= x && x < 10` is one comparison without a sign: `x - 2`, taken as a number without a sign, is less than 8, since anything below 2 becomes a very large number. The other half has the outside of a range. Two tests that differ in one bit are one test after that bit is set. A test for a NaN beside a comparison is that comparison the other way round, with `Not`.

{{rules generic | AndB OrB}}

## Bounds

`IsInBounds i n` is `0 <= i && i < n`, and `IsSliceInBounds` allows `i == n` as well. A check is known to hold if the index was cut to few bits by an extension, an `and`, a shift or a remainder, and the length is larger than that leaves room for.

{{rules generic | IsInBounds IsSliceInBounds}}

`Slicemask n` has every bit set for `n > 0` and none for 0. It keeps the pointer of an empty list from leaving its object.

{{rules generic | Slicemask}}

## Conditional selection

`CondSelect x y c` is `x` if `c` holds and otherwise `y`, without a branch. [[passes:branchelim]] makes them. One that adds, sets or flips a constant, or shifts by 1, becomes arithmetic with the condition as a number: `if c { x += 8 }` is `x + 8*c`. `rewriteCondSelectIntoMath` says for which constants this is quicker on the machine.

{{rules generic | CondSelect}}

## Pointers

Two different variables have different addresses, and two places in one variable are compared by their offsets. No variable, on the stack or global, has the address `nil`.

{{rules generic | EqPtr NeqPtr IsNonNil}}

Lists and interfaces can be compared only with `nil` here, so the first word decides. Comparing two interfaces by what they hold is a call.

{{rules generic | EqInter NeqInter EqSlice NeqSlice}}

## Branches and phis

A branch with a known condition goes one way: `First` is a block that always leaves by its first exit. A phi of one constant from two sides is that constant.

{{rules generic | If Phi}}
