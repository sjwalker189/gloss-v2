# The rewrite rules and their compiler

The compiler improves a function in SSA form, and turns it into the
operations of a machine, by rewrite rules: 8,395 of them, and 1,640
renames. In the compiler they are 191,000 lines of code,
`compiler/lib/backend/ssa/rewrite*.gl`. Here they are as someone would
write them, one short line for most, with the program that makes that code
of them. Chapter 4.6 of the site teaches the program; the reference pages
show the rules.

- `text/*.rules` are the rules.
- `ops/*.ops` are the operations and the kinds of blocks the rules name.
- `compile/` is the rule compiler: `gloss run ./compile DIR`, from this
  directory, writes the ten files into `DIR`, which must exist.
- `check/` holds all this to the compiler: `gloss run ./rules/check`, from
  `docs/internals`. `scripts/check-internals.sh` runs it too.

**The compiler does not use these files.** Its `rewrite*.gl` are edited by
hand (`docs/generated.md`). After such an edit, change the rule here; the
check says where. The other way round works as well: change a rule, run the
rule compiler, and copy the function it makes into the compiler's file. Do
not copy the file: its first line, "Code generated ... DO NOT EDIT", would
be false there, and `scripts/check-generated.sh` refuses it. Then run
`gloss fmt` on the compiler's file.

## The rules

| File | Rules as written | Written out | Renames | Applied by the pass |
| --- | --- | --- | --- | --- |
| `generic` | 1,015 | 1,656 | 0 | "opt", "middle opt" and "late opt", for every machine; some of the rules never apply (below) |
| `dec` | 47 | 47 | 0 | "decompose builtin": strings, lists, interfaces |
| `dec64` | 118 | 129 | 1 | machines with registers of 32 bits: none in Gloss, so never |
| `divisible` | 20 | 32 | 0 | "divisible": `x % c == 0` |
| `divmod` | 29 | 29 | 0 | "divmod": division by a constant; 9 of the rules never apply (below) |
| `ARM64`, `simdARM64` | 1,222 and 436 | 1,417 | 508 | "lower" for arm64 |
| `ARM64latelower` | 69 | 82 | 0 | "late lower" for arm64 |
| `AMD64`, `simdAMD64` | 1,004 and 3,769 | 4,961 | 1,131 | "lower" for amd64 |
| `AMD64latelower` | 6 | 9 | 0 | "late lower" for amd64 |
| `AMD64splitload` | 21 | 33 | 0 | "addressing modes" and "flagalloc", for one value at a time, to split a load from a comparison |

The files with `simd` are the rules for vector operations. They serve an
experiment that is off, and no library in the tree makes such operations.
They are read after the file of their machine, which has the few that must
stand between other rules of the same operation.

Counted on 26 December 2026; the check prints the sums.

**Rules that never apply.** Both machines of Gloss have registers and
pointers of 8 bytes, so these are only for a machine that Gloss does not
have:

- all of `dec64`;
- the 8 rules of `divmod` with `config.regSize == 4`;
- the 20 rules of `generic` with `config.ptrSize == 4`.

One more rule of `generic` waits for a call of `unique.Make`, and the tree
has no package `unique`. This list was made by searching the conditions for
the size of registers and pointers and for the names of functions.

The site's pages with the rules mark these and what `gen/rules.gl` finds
besides: two rules of `generic` for the race detector, one for `Mul32uhilo`,
which only the rules of `dec64` make, those for `VPTEST` in `AMD64`, and 55
rules, written out, that an earlier rule for the same operation keeps from
ever being reached. There may be more.

**Two rules that are not Go's.** `(KORB (VCMPPD512 ...` and `(KORW
(VCMPPS512 ...` of `simdAMD64` turn "x is a NaN or y is a NaN" into one
comparison. Go has them for `KANDB` and `KANDW`, where the results would be
wrong: they would make "and" into "x is a NaN", or into "or". No operation of
the tree meets them.

## The notation

A rule says what a value looks like, what must be true besides, and what
the value becomes:

```text
(Add64 (Const64 [c]) (Const64 [d])) => (Const64 [c+d])
(ArrayMake1 x) && x.Type.isPtrShaped() => x
```

A rule goes on over lines until its parentheses are closed. `//` starts a
comment. A line `import std.math;` names a package that the code in the
rules uses.

**An expression** is `(Op <type> [auxInt] {aux} arguments)`. The operation
comes first and all else may be left out, except the arguments: their
number must be the operation's.

| Written | On the left | On the right |
| --- | --- | --- |
| `x` | a new name for this argument; if `x` has a value already, both must be the same value | that value |
| `x:(Op ...)` | the argument is an `Op`, and is named `x` | the new value is named `x` |
| `_` | any argument | |
| `___`, last | any more arguments, for an operation that takes any number | |
| `<t>` | a name for the type of the value, or what it must be | the type; needed for an operation inside the result, unless `ops/` has one for it |
| `[c]` | a name for the number the operation has, or what it must be | the number |
| `{s}` | the same for its symbol, type or call | the same |

In `< >`, `[ ]`, `{ }` and in a condition stands Gloss code. It can use the
names of the rule and these: `v`, the value that is rewritten; `b`, its
block, or the block that is rewritten; `config`, what is known of the
machine; `typ`, the common types; `fe`, the front end's functions.

**The condition** is everything from the first `&&` to the `=>`.

**The result** is an expression, or a name or other code that gives a
value: `v` becomes a copy of that. `{ }` may stand around the code.
`@x.block (Op ...)` makes the result in the block of `x`.

**Alternatives.** `(8|16|32)` stands for one of these in turn.
`(Add(8|16) x x) => (Mul(8|16) ...)` is a rule for each, and all lists of a
rule have the same length and go together. In `[ ]` and in a condition `|`
is Gloss's operator.

**Renames.** `(Add64 ...) => (ADDQ ...)` only changes the operation and keeps
all else. It must be the only rule for its operation.

**Blocks** are written the same way, with the kind of the block, its
controls, and names for the blocks that follow it. The result keeps those
or exchanges two:

```text
(If (Not cond) yes no) => (If cond no yes)
```

**Which rule is applied:** the first in the file whose left side and
condition hold. `simd` files count as the end of the file before them.
Matching a commutative operation tries its first two arguments in both
orders; the condition is tried for each. After a rule was applied, the
driver (`applyRewrite` in `compiler/lib/backend/ssa/rewrite.gl`) goes
through the function again, until nothing changes.

## The tables of operations

A line of `ops/*.ops` is an operation:

```text
MULLU 2 (uInt32,flags) - commutative
```

| Column | Meaning |
| --- | --- |
| name | `opMULLU` in the compiler, or `opAMD64MULLU` for one of a machine |
| arguments | their number, `*` if any number |
| type | of the result: a field of `Types` in `config.gl`, or `mem`, `flags`, `void`, `int128`, or a pair in parentheses; `-` if a rule must say it |
| aux | what the number and the reference are, one of `auxKinds` in `compile/ops.gl` (or `NameOffsetInt8`, which no rule can use); `-` for nothing |
| flags | `commutative`, for the first two arguments; `faults`, if the operation faults when an address is nil. The result of a rule takes the source position of the value on the left that faults |

`block If 1` is a kind of block with the number of its controls.

## What is checked

The check runs the rule compiler and compares each file with the
compiler's. It says which function differs, and where:

- The code: the same functions, with the same tokens in the same order,
  names of temporaries included. White space does not count, nor does a
  second pair of parentheses directly around a pair. (71 conditions are
  written in parentheses.)
- The comments in front of each rule, `match:`, `cond:` and `result:`,
  against the rule. They are in Go's spelling, `x.Type.IsPtrShaped()` and
  `int64(c)`, and the rules in Gloss's, `x.Type.isPtrShaped()` and `i64(c)`.
  The table `words` of the check has the words that differ. It also takes
  capitals and small letters for the same, which cannot hide a wrong
  operation, as the code is compared as it is. A rule without its comments
  is an error. 3,160 rules differ from their comments in spelling, and
  `gloss run ./rules/check -spelling` lists them.
- The names, arguments, aux and flags of `ops/`, against `opGen.gl`.

Not checked here: the column of types where no rule needs it, and the
number of a block's controls where no rule has the block. The compiler no
longer has them; they are from Go's tables.

That the code is the same was also tried once by building the compiler
from the generated files, on 26 December 2026: it was the same, byte for
byte, as the compiler built from the tree.

## Where the rules are from

The compiler was translated from Go's, which has such rules and a rule
compiler, written in Go. The last commit of Gloss's history with them is
9c9aef0f85:

```text
git ls-tree --name-only 9c9aef0f85:src/cmd/compile/internal/ssa/_gen
```

The rules and the tables here are those, under Go's licence, with the code in them in
Gloss's spelling, comments that were about Go's sources corrected, and the
vector rules moved to files of their own. No rule was added or left
out, and two were changed, those named above. The rule compiler is written anew in Gloss, and follows
Go's `rulegen.go` in what it makes of a rule; so it has the same notice.
