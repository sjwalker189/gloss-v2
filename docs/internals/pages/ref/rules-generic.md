title: General rules
tab: General rules
chapter: R.15
place: 1
need: Reference. The rules are taken from their text each time the site is, and the check gives what the pages show to the rule compiler: it has to make the compiler's own code.
search: How to read the reference pages with all rewrite rules of the Gloss compiler: the notation, which rule is applied, which rules never are, the files with their sizes and passes, and an index of the operations that the machine-independent rules are for.

A [[rewrite rule]] says what a [[value]] looks like and what it becomes. This page and those after it have every rule of the compiler, in the short text from which its code can be made. They stand in the order of topics, with a few words above each group on what it is for.

- The general rules, which hold for every machine: [arithmetic](rules-generic-arithmetic.md), [shifts, rotations and widths](rules-generic-shifts.md), [comparisons and conditions](rules-generic-tests.md), [memory, aggregates and calls](rules-generic-memory.md).
- The rules for [aggregates and division](rules-parts.md), and those for [halves of 64 bits](rules-dec64.md), which Gloss does not use.
- The rules of each machine: [arm64](rules-arm64.md) and [amd64](rules-amd64.md).

[[4.6]] defines the notation in full and gives the program that turns the text into code. [[4.14]], [[4.16]] and [[4.17]] explain the ideas behind the rules.

## How to read a rule

```text
(Add64 (Const64 [c]) (Const64 [d])) => (Const64 [c+d])
(Sub64 x (Const64 <t> [c])) && x.op != opConst64 => (Add64 (Const64 <t> [-c]) x)
(Eq(8|16|32|64) x x) => (ConstBool [true])
(AddPtr ...) => (ADDQ ...)
```

Before the `=>` stands the left side, an operation with its arguments. A small letter there is a name for whatever stands at that place, `_` is anything, and `___` any number of arguments more. The same name twice asks for the same value twice.

What follows the operation in brackets belongs to the operation itself: `<t>` is the type of the value, `[c]` its number and `{s}` its symbol, type or call. Left out on the left side, they may be anything. On the right, a number is 0 if it is left out, and the outermost operation keeps the type that the value had.

After the first `&&` comes a condition, in Gloss, with the names of the rule. `v` is the value that is rewritten, `b` its block, `config` what is known of the machine, `typ` the common types, and `fe` the front end's functions. [[4.7]] has the functions that conditions and results call. `x:(Op ...)` gives a value a name as well as a shape, and `@x.block (Op ...)` puts the result into another block than that of `v`. Code in `{ }` as the whole result is a function that builds it.

`(8|16|32|64)` is four rules in one line. All lists of a rule go together: the first of each, then the second of each. In `[ ]` and in conditions the bar is Gloss's operator.

A rule with `...` is a **rename**: only the operation changes, and arguments, type, number and symbol stay. It is the only rule for its operation.

Blocks have rules too. The kind of the [[block]] stands where the operation does, then the values it depends on, then `yes no` for the blocks that follow. `(If (Not cond) yes no) => (If cond no yes)` turns a branch round.

## Which rule is applied

Of the rules for one operation, the first in the file whose left side and condition hold is applied, and no other. So the order matters among the rules of one operation, the **root operation**, and among no others. The pages keep it: the rules of an operation are all on one page, and those further up come first. That is true across headings as well, where one operation has rules under several. (The vector rules of amd64 go over more than one page, in the order of the pages.)

For an operation whose first two arguments can be exchanged, both orders are tried, and the condition with each. That holds at every place of the left side, and the page of the operations says which ones those are, [[R.12 => R.12]].

One round goes through the blocks in their order. In each block, the rule for the block is tried first, and then one rule for each value from the first to the last. A value that nothing uses is skipped, unless it does something besides giving a result, and most passes remove it. Before a value or a block is tried, each argument that is a copy is replaced by what was copied, so no rule has to look through a `Copy`. Rounds follow each other until one changes nothing. A rule that undoes what another did would go on for ever, so each group of rules has a direction, such as constants outwards. The driver counts the rounds: beyond 20, or the number of blocks if that is more, it keeps a hash of the function after each. If one comes back, it prints the rewrites of one more turn of the cycle and stops the compiler.

## Rules that never apply

Some rules can never be applied in Gloss. They are here because the compiler has them. Those that a program can find are marked in grey, with the reason:

- The condition asks for registers or pointers of 4 bytes. Both machines of Gloss have 8.
- The condition asks for something that the tree does not have, or the left side has an operation that nothing makes: `VPTEST`, which is for vectors, and `Mul32uhilo`, which only the rules of `dec64` make.
- An earlier rule for the same operation fits every value that this one fits, and its condition asks for nothing more, or only for what holds on both machines, such as `config.regSize == 8`. For `(Less64U x (Const64 <t> [1]))` there are two rules, and the second is never reached. This is worked out by comparing the left sides, and finds only what follows from their shape.

A rebuild can leave the marked rules out. There may be more of them: that `IsInBounds` never compares numbers of 32 bits here follows from what makes it, and not from the rule.

The rules for vector operations are on pages of their own, for [arm64](rules-arm64-vectors.md) and [amd64](rules-amd64-vectors.md). They serve an experiment that is off, and no value has the operations.

## The files

*As written* counts the rules of the text, *written out* those after each alternative is made a rule of its own, without the renames. The numbers of rules in the chapters are the second. *Never apply* counts them written out as well, by the reasons above. The code in the rules of a file names the packages of the last column.

{{table rules-files}}

## The operations

Every operation that a general rule has as its root, with the number of its rules when they are written out, and the headings that they stand under.

{{table rules-generic}}
