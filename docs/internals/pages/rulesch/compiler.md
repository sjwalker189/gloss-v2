title: Making code of rules
tab: The rule compiler
chapter: 4.6
place: 3
need: Optional. An engine that reads the rules while it runs, as on the last two pages, does the same work, more slowly. This page adds nothing to what a rule means.
search: The rule compiler of the Gloss compiler's rewrite rules, given in full. It turns each rule into a list of steps, leaves out what no step needs, and writes a function for each operation. The code it makes is that of the compiler, token for token.

{{code compiler/lib/backend/ssa/rewriteARM64.gl rewriteValueARM64_OpARM64FADDD :: fn rewriteValueARM64 :: 	// match: (FADDD a (FNMULD}}

This is the rule `(FADDD a (FMULD x y)) && a.block.Func.useFMA(v) => (FMADDD a x y)` as the compiler has it. No name is looked up and no list of terms is made: what [the search for a match](language.md#matching) decides at each step is decided here once, when the code is made. In the compiler all rules together are about 190,000 lines of such code, one function for each operation.

The program that makes them has five files, 1,000 lines in all, and what they do stands on this page. Left out is only the function `main`, which calls `compile` for each file of rules and writes down what it returns. It is `gloss run ./compile DIR` in `docs/internals/rules`. The compiler itself [does not use it](../ref/rules-generic.md): its files are edited by hand since they were made. But a check runs this program over the rules of the reference and compares what comes out with the compiler's files, token by token.

If you write your compiler in another language, the code in the conditions and results has to become code of that language. There are about a hundred functions, [[4.7]], and [simple expressions](language.md#code).

## The shape of the code

Each rule is a loop that runs once. Where the rule does not fit, `break` leaves the loop, and the next rule stands behind it. Where it fits, the function ends with `return true`.

A commutative operation is a second loop, which runs twice, and exchanges its two variables at the end of each turn. In it, `continue` takes the other order. After the second turn the variables stand as at the start, which matters to the rules behind. If there are several such operations, the loops stand inside each other, the outermost operation of the rule outside. That is the order of attempts that `fit` has.

## Steps

A rule becomes a list of steps before it becomes text. So a step can be changed, or left out, when those after it are known.

{{code docs/internals/rules/compile/steps.gl Step}}

The left side gives `Let` for a name, `Unless` for a test, and `BothOrders`. The result gives `Do`. For the rule above:

```text
BothOrders(v)
Let(a, v_0)
Unless(v_1.op != opARM64FMULD)
Let(y, v_1.args[1])
Let(x, v_1.args[0])
Unless(!(a.block.Func.useFMA(v)))
Do(v.reset(opARM64FMADDD))
Do(v.addArg3(a, x, y))
```

Many steps give a name to a part that nobody asks for, because it is simpler to name everything. They are left out at the end, from the last step to the first: a `Let` whose name no later step uses goes, and with it the names that it would have used.

{{code docs/internals/rules/compile/steps.gl prune}}

{{code docs/internals/rules/compile/steps.gl nameInCode}}

{{code docs/internals/rules/compile/steps.gl namesIn}}

`used` goes on from one rule of an operation to the next, for the variables that all rules share. This keeps now and then a variable of the shared ones that only a dropped step has used, and no harm is done.

## The left side

A `Maker` collects the steps of one rule.

{{code docs/internals/rules/compile/make.gl Maker}}

{{code docs/internals/rules/compile/make.gl newMaker}}

{{code docs/internals/rules/compile/make.gl Maker.let}}

{{code docs/internals/rules/compile/make.gl Maker.unless}}

{{code docs/internals/rules/compile/make.gl Maker.do}}

{{code docs/internals/rules/compile/make.gl Maker.isNew}}

{{code docs/internals/rules/compile/make.gl reserved}}

{{code docs/internals/rules/compile/rules.gl isName}}

`matchValue` is `fit` for one value. It is called for the outermost operation, and calls itself for each argument that is an operation. It adds the tests in an order in which none reads what is not there: the operation is known before the arguments are read.

{{code docs/internals/rules/compile/make.gl Maker.matchValue}}

Some things in it only make the code shorter or quicker:

- Exchanging is left out where it cannot matter: both arguments have the same text, or each is a name that stands nowhere else in the left side and in the condition.
- The last argument that matters is read first. Then the processor's check of the index is needed once, and `_ = v.args[1]` is there only to make that check.
- Two tests with nothing between them become one, with `||`.

What it returns is the [position of the result](driver.md#the-result): the text for that of the last operation with `faults`.

{{code docs/internals/rules/compile/make.gl Maker.field}}

{{code docs/internals/rules/compile/make.gl Maker.aux}}

{{code docs/internals/rules/compile/make.gl auxTypes}}

{{code docs/internals/rules/compile/ops.gl readAux}}

{{code docs/internals/rules/compile/ops.gl writeAux}}

`auxIntToInt32` and its like are functions of one line that [cut and extend a number](helpers.md#the-number-of-an-operation).

## The result

{{code docs/internals/rules/compile/make.gl Maker.replace}}

{{code docs/internals/rules/compile/make.gl Maker.declare}}

{{code docs/internals/rules/compile/make.gl Maker.fill}}

{{code docs/internals/rules/compile/make.gl Maker.argument}}

{{code docs/internals/rules/compile/make.gl Maker.setAux}}

{{code docs/internals/rules/compile/ops.gl typeCode}}

`argument` returns the name of a variable, and `fill` uses all names in one statement at the end. So a name in the result may be given by an argument further to the right, as [the page before](driver.md#the-result) says.

A rule for a value and one for a block put these together:

{{code docs/internals/rules/compile/make.gl valueRule}}

{{code docs/internals/rules/compile/make.gl countUses}}

{{code docs/internals/rules/compile/make.gl blockRule}}

The operations of the controls are tested in the head of the loop. That is why a rule for a block is `for b.controls[0].op == opNot {`.

## The text

{{code docs/internals/rules/compile/steps.gl writeRule}}

{{code docs/internals/rules/compile/steps.gl canFail}}

{{code docs/internals/rules/compile/steps.gl exchanged}}

{{code docs/internals/rules/compile/steps.gl letCode}}

A rule that cannot fail ends the function: what stood behind it would never run. If it is not the last one of its operation, the rules are wrong, and the program says so.

{{code docs/internals/rules/compile/main.gl writeValueFunction}}

{{code docs/internals/rules/compile/main.gl writeShared}}

{{code docs/internals/rules/compile/main.gl writeBlockFunction}}

{{code docs/internals/rules/compile/main.gl compile}}

{{code docs/internals/rules/compile/main.gl rename}}

## Reading

This is [the language](language.md#reading-a-file) again, as a program.

{{code docs/internals/rules/compile/rules.gl Rule}}

{{code docs/internals/rules/compile/rules.gl Term}}

{{code docs/internals/rules/compile/rules.gl readRules}}

{{code docs/internals/rules/compile/rules.gl oneSpace}}

{{code docs/internals/rules/compile/rules.gl start}}

{{code docs/internals/rules/compile/rules.gl expand}}

{{code docs/internals/rules/compile/rules.gl Alternatives}}

{{code docs/internals/rules/compile/rules.gl choiceList}}

{{code docs/internals/rules/compile/rules.gl alternatives}}

{{code docs/internals/rules/compile/rules.gl choose}}

{{code docs/internals/rules/compile/rules.gl parseTerm}}

{{code docs/internals/rules/compile/rules.gl pieces}}

{{code docs/internals/rules/compile/rules.gl Term.isRename}}

The tables of operations are read from [lines such as](table.md#writing-your-own) `Add64 2 - - commutative`: the name, the number of arguments, the type of the result, the kind of number and reference, and the flags.

{{code docs/internals/rules/compile/ops.gl Op}}

{{code docs/internals/rules/compile/ops.gl Kind}}

{{code docs/internals/rules/compile/ops.gl Tables}}

{{code docs/internals/rules/compile/ops.gl readTables}}

{{code docs/internals/rules/compile/ops.gl Tables.op}}

{{code docs/internals/rules/compile/ops.gl Tables.kind}}

{{code docs/internals/rules/compile/ops.gl Op.constant}}

What an operation keeps has the types of [this table](language.md#names):

{{code docs/internals/rules/compile/ops.gl auxKinds}}

What is left is which files make which. An `Output` is one file of code: the machine whose operations its rules may name, the end of the names of its functions, and the files of rules, in order.

{{code docs/internals/rules/compile/main.gl Output}}

{{code docs/internals/rules/compile/main.gl outputs}}

## Testing your own

```text
gloss run ./compile /tmp/rules       # in docs/internals/rules
gloss run ./rules/check              # in docs/internals
```

The first writes ten files. If your rule compiler makes Gloss, compare with them, or with `rewrite*.gl` of the compiler, function by function and without white space. If it makes another language, let the functions it makes run in the place of the [engine that reads the rules](driver.md#testing-your-own), and compare what the two do to the same functions.

Interpreting the rules costs time and no more. An engine that keeps the rules by their operation and tries only those is quick enough to compile with. The code is what makes those lines worth their place: a value that no rule fits is passed by in a few comparisons.
