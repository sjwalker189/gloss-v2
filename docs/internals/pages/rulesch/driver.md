title: Applying rules to a function
tab: Applying rules
chapter: 4.6
place: 2
need: Required. The marks for a debugger can wait.
search: How the Gloss compiler applies rewrite rules to a function in SSA form. It gives how the result of a rule is built, how blocks are rewritten, the rounds over the function until nothing changes, what is removed on the way, and how a circle of rules is noticed.

{{rulesch-trace area lower | `area` on arm64, every rule that is applied in it, in the order of time. The first round makes instructions of the operations, the others make better instructions of those.}}

One rule changes one value. This page is how the result of a rule is put into the function, and in which order values are tried until no rule fits any more. A rule fits because of what another one has made, as the figure shows: `Equal` had to be there before the branch could look through it. So the order is a part of the result.

## Which rule

For a value the rules with its operation on the outside are tried, in the order of the file, and the first one that [fits](language.md#matching) is applied. No other rule is looked at. If a machine has two files, one for its vectors, the second counts as the continuation of the first. It can be left out: no ordinary program has a value that its rules fit.

That order carries meaning. `(EqB (ConstBool [c]) (ConstBool [d]))` and `(EqB (ConstBool [false]) x)` both fit two constants. The first stands before the other and gives the answer at once, where the second would make a `Not`. A special rule stands before a general one, or it is never reached.

## The result

Let v be the value that a rule fits, with the names that were found. If the result is a name or other code, it gives a value x, and v becomes a [[copy]] of it:

```pseudo | v becomes a copy of x.
if x is v: stop
v's operation <- Copy
v's arguments <- [x]
v's number and reference <- 0 and none
v's type <- x's type
```

Everyone who uses v goes on using it, and [the rounds](#the-rounds) lead them past the copy.

If the result is an operation, v itself becomes that. Its number, its block, its place among the values and whoever uses it stay as they are.

```pseudo | v becomes the result t. `pos` is the position for new values, see below.
made <- empty
if the result says @code:
    home <- the block that the code gives
    x <- declare(t)
    v becomes a copy of x
    fill(x, t)
else:
    home <- v's block
    v's operation <- t's
    v's arguments <- none
    v's number and reference <- 0 and none
    if t says a type: v's type <- it
    fill(v, t)

declare(t):
    typ <- the type that t says, or else
            that of its operation
    x <- a new value at the end of home,
            with t's operation, typ, pos
    if t has a name: it is x from now on
    return x

fill(x, t):
    x's number <- what t says in [ ], or 0
    x's reference <- what t says in { },
            or none
    for each argument a of t that is an
            operation, from the first:
        y[a] <- argument(a)
    x's arguments <- in order, y[a] for an
            operation, and for a name or
            code the value that it gives

argument(a):
    text <- a as written, but without the
            name before its colon
    if made has a value under text:
        return that
    x <- declare(a)
    fill(x, a)
    put x into made under text
    return x
```

Some of this is easy to get wrong, and seen late:

- **The type of v stays** unless the result says another. A new value has to have one: from `< >`, or [from its operation](table.md#what-the-table-does-not-say).
- **Two terms with one text are one value.** `(MULQ (ADDQ x y) (ADDQ x y))` makes one sum and uses it twice.
- **The operations among the arguments are made before the names are read.** In `(XORL <t> y (SARLconst <t> [31] (ANDL <t> y:(CVTTSS2SL <t> x) ...)))` the first argument is named inside the second.
- **A new value is made before its arguments are**, and all that belong to the first argument before the second. This gives the numbers of the values. They [can decide a later rule](helpers.md#what-is-known-of-a-value).
- **Uses are counted at once.** Each argument of v counts one use less when v loses it, and each argument that is added one more. Conditions such as `x.uses == 1` need the right number at every moment.
- Code in the result is worked out after v was emptied. `v.args` is no longer what it was. That is why results speak of names.

**The number of a new value.** The function keeps the numbers of values that were removed, and gives those out first, the last one removed first. When it has none, it takes the next number that was never used.

**The position.** A new value gets a line of the source, for a debugger and for tracebacks. It is that of v. But if the left side has an operation that [faults](../ref/ops.md#the-flags-of-an-operation) when an address is nil, it is that of the value it matched, for the instruction that is made will fault in its place. If there are several, the last one in reading order counts.

## Rules for blocks

A [[block]] of the kind `If` goes to its first successor if its [[control => 4.2]] is true. Lowering replaces it by a kind that a branch instruction has, and rules make that better:

```text
(If (Not cond) yes no) => (If cond no yes)
(If (ConstBool [c]) yes no) && c => (First yes no)
(TBNZ [0] (Equal cc) yes no) => (EQ cc yes no)
```

The first word is a kind of block. The [table of kinds](../ref/ops-general.md#kinds-of-blocks) says how many controls it has: 0, 1 or 2. So many of the arguments are matched with the controls, as arguments of a value are. The rest are names for the successors, and may be left out. `[0]` is the number of the block.

To apply such a rule:

1. Make the controls of the result, with `argument` from above. Their block is b. The position for the i-th one is that of the last operation with faults in the i-th control of the left side, or that of the control itself.
2. b's kind becomes that of the result, its controls the new ones, its number and reference what the result says, or 0 and none.
3. If the result names the two successors the other way round, exchange them: the ways out, and in each successor the note which way out of b leads there. If b was marked as likely to go one way, it is now likely to go the other.

No rule can add or remove an edge. `First` is a kind that always goes to its first successor, and the edge to the second stays until [[dead code => 4.12]] is removed. So nothing that is known of the graph has to be thrown away while rules are applied.

## The rounds

```pseudo | Apply the rules of a pass to a function.
repeat:
    changed <- false
    died <- false
    for each block b, in their order:
        while a control of b is a Copy:
            that control <- the argument
                    of the Copy
        if a rule fits b:
            apply it
            changed <- true
        for each value v that b has now,
                in their order:
            visit(v)
until neither changed nor died
take all Invalid values out of the blocks

visit(v):
    if v has no uses and may be removed:
        if v is not Invalid:
            make v Invalid
            died <- true
        return
    if v is a Phi, and each argument is
            v itself or one value x:
        v's operation <- Copy
        v's arguments <- [x]
        changed <- true
    for each argument a of v that is a
            Copy, from the first:
        that argument <- source(a)
        changed <- true
        while a has no uses:
            next <- a's argument
            make a Invalid
            a <- next
    if a rule fits v:
        apply it
        changed <- true
```

To **make a value Invalid** is to give it the operation `Invalid` and to take its arguments, number and reference away, with one use less for each argument. It stays in its block until the end. Rules never fit it, as no rule has this operation.

**May be removed** are all values but these: those whose type is `void`, those whose type is memory or that have memory as their last result, and those whose operation has `nilCheck` or `hasSideEffects`. Removing the others early is not for tidiness. A value that nothing uses still counts as a use of its arguments, and would keep `x.uses == 1` from being true. Values that use each other in a circle are not found here, and need the [[pass for dead code => 4.12]].

**source(a)** goes from copy to copy to the first value that is none, x. All copies on the way get x as their argument, so the next one who asks has one step. In code that is never reached copies can stand in a circle; then the one where the walk meets itself becomes a value `Unknown`. One uses two pointers for that, one at half the speed.

**The values that b has now**: values that are added at the end of b while this loop runs are left for the next round. Those that a rule for the block has just made are among them already, and those that are added to a later block by `@` are met when that block's turn comes.

So one round tries one rule for each value. A value may fit another one directly after, and has to wait. Going on with the same value would give other results in some functions: its arguments have not all been tried yet.

{{rulesch-trace moved opt in running/rulesch.gl | `(n + 3) + (by + 4)` becomes `7 + (n + by)` in three rounds. In the second the value that the first has made is met for the first time. Constants move outwards until two of them meet.}}

## When it ends

Every rule must bring the function nearer to some form, or the rounds go on for ever. Constants move outwards and never back. `x - 3` becomes `-3 + x`, and no rule turns that back. Nobody proves this for all rules together. The compiler counts the rounds instead. After 20, or after as many as there are numbers of blocks if that is more, it writes the function down after each round in which something changed, and keeps a hash of the text. When one comes a second time, the rules go round in a circle. The compiler then prints every step of one more turn, and stops.

Values that died alone do not count for this, since a round that only removes ends by itself.

## The marks for a debugger

One value of each statement carries a mark: the debugger stops there. Rules replace and remove values, so the mark has to move. A first version can leave this section out. It changes no instruction.

A position has a file, a line, and one of three marks: *is* a stop, *is none*, or *not said*. The operations `Copy`, `Phi`, `VarDef`, `VarLive`, `Unknown`, `FwdRef`, `Arg`, `ArgIntReg` and `ArgFloatReg` never get a stop: a new value of one of them has *none*. "The same line" means the same number of the line here, and "a place for the mark" a value or a block whose mark is not *none*.

1. **When a copy a is passed by** and has a stop, with x the source and v the value that used it: if x is in a's block, has a's line, and is a place for the mark, x gets the stop. Else, if the same is true of v, v gets it. Else a's block is noted under a's file and line. In each case a has *none* afterwards.
2. **After a rule was applied to v**, if v has a stop and is now one of the operations that are likely to vanish or are no instruction (`Addr`, `LocalAddr`, `OffPtr`, `StructSelect`, `Phi`, `ITab`, `IData`, `IMake`, `StringMake`, `SliceMake`, `StructMake`, `SB`, `SP`, `ArgIntReg`, `ArgFloatReg` and the constants of `bool`, whole and floating-point numbers): look at the values behind v in the block. Pass over those with *none*. The first other one ends the search if it is of another file or line. If it is of v's line and not one of these operations, the stop goes there, and v gets *none*. If it is one of them, look on.
3. **At the end**, go through the blocks and their values in order. For an Invalid value with a stop, note its block under its file and line. A value that stays, is a place for the mark, has none of the nine operations above, and whose file and line has a note with its own block, gets a stop, and the note goes. After the values, a note of the block's own line with this block gives the block's position a stop, whatever mark it had.

A note holds one block, and a second one under the same line replaces it.

## Which passes

[The table of files](../ref/rules-generic.md#the-files) says which pass applies which rules, and [the list of passes](../ref/passes.md) when. The general rules are applied three times, by `opt`, `middle opt` and `late opt`, because the passes between them make new things to simplify. A rule can ask for the name of the pass. `(Mul64 <t> x (Const64 [c]))` becomes a shift in the later two only, for [[prove => 4.24]] knows a remainder by its product.

The rules for lowering and those after it are applied by this driver too. Two callers do without it: `addressing modes` and `flagalloc` give single values to the rules of `AMD64splitload`, once, and look at nothing else.

## Cost

| Compiling seven packages of std | `opt` | `lower` for arm64 |
| --- | --: | --: |
| functions | {{m rulesch.opt.functions}} | {{m rulesch.lower.functions}} |
| rounds, in the middle of all functions | {{m rulesch.opt.middle}} | {{m rulesch.lower.middle}} |
| the most rounds | {{m rulesch.opt.most}} | {{m rulesch.lower.most}} |

Measured on {{m rulesch.date}} at `{{m rulesch.commit}}`; the last round of each function changes nothing and is counted. A function of many rounds has a long chain in which each link waits for the one before.

## Testing your own

Compare with the compiler, function by function:

```text
gloss build -a -o /dev/null -gcflags=-d=ssa/opt/debug=2 main.gl
```

It prints each round, each value when its turn comes, and each change, for every function. The first lines `consider` give the order of the values in each block, which the ordinary dumps do not show: those print a value after its arguments. The function before and after a pass is written by `GLOSS_SSAFUNC`, or for many functions at once by `-d=ssa/opt/dump=area,ssa/pre-opt_deadcode/dump=area`.

With `debug=2` the compiler looks for a circle from the first round on. A round that changes nothing but values that the printed form leaves out looks like one, and it stops with `rewrite cycle detected` on a function that is right. `cutLast` of `std.text` is such a function. Leave its package out.

Then rename your new values to the compiler's: start from the values that both have, and follow the arguments. Everything else has to be equal, down to the order of arguments. The check of this site has a second engine, which does the steps of these pages. It does this for the figures and for some hundreds of small functions on both machines. On 26 December 2026 the same engine was given all 14,581 functions of std and the runtime for arm64 and all 14,597 for amd64, written out by a changed compiler with every type and symbol. It made what the compiler makes in each of the seven passes that apply rules, down to the numbers of new values and the marks. So it did for 9,500 functions made at random, with the longest searches and chains that a limit allows, and longer ones.

Then break it. Try one order only, take the last rule that fits, stop after one round, make equal terms twice: each has to show as a difference. Two things on this page do not: which type a Copy gets, for everyone is led past it, and that the name does not count when two terms have one text, for no rule that was met has such a pair.
