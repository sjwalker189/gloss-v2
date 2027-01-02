title: Messages and words of statements
tab: Messages of statements
chapter: R.5
place: 7
need: Reference. A rebuild that is to give the compiler's messages needs the first table. The words are for looking up beside the pseudocode.
search: All messages of the Gloss checker on functions, statements, loops, return, arrow functions, blocks as values, definite assignment and the order of initialization, by the names that the pseudocode uses, and the words that its pages take from other chapters.

The pages on [statements](../stmts/functions.md), [values of blocks](../stmts/values.md) and [flow](../stmts/narrowing.md) name a message and do not write it out. The texts are here. What fills a hole ‹1› is told on [the page for expressions](../operands/messages.md), where the messages of `fit`, `valued` and `together` are too.

## The messages

{{check stmts-messages}}
| Name | Text |
| --- | --- |
| named result | `named result ‹1›: ‹2›` |
| missing return | `missing return` |
| unused | `declared and not used: ‹1›` |
| variadic default | `a variadic parameter can't have a default value` |
| default not constant | `‹1› (‹2›) is not constant: a generic function's default value is a constant or a type parameter's zero value, A()` |
| unsafe, no import | `an unsafe block is only allowed in a file that imports std.unsafe` |
| function inside | `a function is declared at package level or in an impl: inside a function, write val ‹1› = (x: T) => ...` |
| inspect alone | `‹1› returns ‹2› formatted as a string and prints nothing: print it with echo ‹2› or fmt.println(‹1›)` |
| not used | `‹1› is not used` |
| makes a value | `‹1› is not used: it makes a value, and runs nothing` |
| one echo | `echo prints one value: write an echo for each, or echo (a, b)` |
| one value | `assignment mismatch: ‹1› variables but ‹2› is one value` |
| other values | `assignment mismatch: ‹1› variables but ‹2› is ‹3› values` |
| count | `assignment mismatch: ‹1› variables but ‹2› values` |
| same name | `duplicate name ‹1› in a declaration: each variable needs a name of its own, or _` |
| nil to declare | `use of untyped nil in declaration: write the variable's type` |
| constant inside | `constants are declared at package level: write val in a function` |
| no type | `‹1› needs a type or a value` |
| no types | `‹1› need a type or values` |
| no zero value | `‹1›: give ‹2› a value` |
| opaque inside | `‹1› needs a value: ‹2›, so it has no zero value here` |
| one at a time | `‹1› changes one variable by one value: write a statement for each` |
| in assignment | `‹1› in assignment` |
| no change | `cannot change ‹1›: ‹2›` |
| no number | `‹1› is not a number` |
| no test | `if val P = v; cond declares P without testing it; to test the pattern and the condition, nest them: if val P = v { if cond { ... } }` |
| no condition | `this if has no condition: it has a statement where the value it tests goes (== compares)` |
| condition | `non-bool ‹1› (type ‹2›) used as condition` |
| loop condition | `non-bool ‹1› used as condition` |
| nothing to go over | `cannot range over ‹1›` |
| no iterator | `cannot range over ‹1›: a function is no iterator. A generator makes one, a function returning Iterator<T> whose body yields` |
| two names | `range over ‹1› permits at most two iteration variables, and this has ‹2›` |
| one name | `range over ‹1› permits only one iteration variable: the numbers from 0` |
| no pairs | `range over ‹1› permits only one iteration variable (two for an Iterator of pairs)` |
| break alone | `break without a value from a loop with one: break value` |
| break with a value | `break with a value is only allowed in a loop used as a value (val x = loop { ... })` |
| no loop | `‹1› is not in a loop` |
| no such label | `‹1› ‹2›: no statement labeled ‹2› is around it in this function` |
| jump in the head | `‹1› is in the loop's header, not its body` |
| no loop to go on | `continue ‹1›: ‹1› labels a statement that isn't a loop` |
| label twice | `label ‹1› is already defined in this function` |
| defer in it | `defer is not allowed in the body of a loop over an iterator, which is run as a function of its own: defer before the loop, or call a function that defers` |
| jump out of it | `‹1› ‹2› would leave a loop over an iterator for a statement around it: only the loop's own break and continue, and return, leave its body (set a variable and break)` |
| one to defer | `defer takes one call: write a defer for each, or defer { ... } for several statements` |
| no call to defer | `defer needs a call to run when the function returns, and ‹1› is not one: write defer f(x), or defer { ... }` |
| perhaps no call | `defer needs a call to run when the function returns, and ‹1› may call nothing: test the Option, and defer in the branch that has a value` |
| value to defer | `defer needs a call of a function, and ‹1› makes a value: nothing would run` |
| result to defer | `defer discards the result of ‹1›: nothing would run` |
| yield | `‹1›` |
| yield of what | `yield needs to know the iterator it gives values to: give the arrow function's type (val f: fn() Iterator<int> = () => { ... }), or declare a function` |
| no generator | `yield gives the next value of an iterator: it belongs to a generator, a function that returns an Iterator<T>` |
| yield all of what | `yield ... takes an Iterator or a List, not ‹1›` |
| yield all of others | `yield ...‹1› gives ‹2› values, and the generator's are ‹3›` |
| ends generator | `a generator's values are yielded: return ends it, and has no value` |
| too many results | `too many return values: want ‹1›` |
| too few results | `not enough return values: have ‹1›, want ‹2›` |
| no result | `not enough return values: want ‹1›` |
| one result | `cannot use ‹1› (value of type ‹2›) as ‹3› value in return statement: result ‹4›: ‹5›` |
| result after | `too many return values: a return before this one has none` |
| one result only | `too many return values: want 1 (a function of several results says so: fn(...) (A, B) { ... })` |
| value after | `too many return values: ‹1› ends the body without a ;, and a return before it has no value` |
| default in an arrow | `only the parameters of a declared function can have default values` |
| arrow parameter | `cannot infer the type of the arrow function's parameter: write it` |
| variadic not last | `only the last parameter takes any number of arguments: a parameter after a ...T has nothing left to take` |
| in arrow | `‹1› in arrow function result` |
| lack | `‹1›` |
| loop without a value | `this loop has no value: give it one with break value` |
| no value yet | `‹1› may be read before it is assigned: ‹2› declared without a value has no zero value to read; assign it on every path before this, or give it a value where it is declared` |
| sets itself | `initialization cycle: the value of ‹1› uses ‹1› itself, which is not set until it has its value` |
| sets itself, var | `initialization cycle: the value of ‹1› uses ‹1› itself, which is not set until it has its value: give it that value in fn init()` |
| in a circle | `initialization cycle: ‹1›` |
| read early | `initialization cycle: ‹1›, through a method of a value that becomes an interface's, and ‹2› is nothing until it is set: make it a ?‹3›, and set it in fn init()` |

These texts are parts of others, which `say` puts into a hole:

{{check stmts-messages}}
| Name | Text |
| --- | --- |
| no return | `missing return` |
| block without | `this block has no value: the ‹1›'s value is the last expression of each of its blocks, without a ;` |
| if without else | `an if without an else has no value: add an else` |
| gives nothing | `‹1› (no value) used as the ‹2›'s value` |
| ends in nothing | `‹1› (no value) used as the function's result: it ends its body without a ;` |
| spread alone | `yield ...xs gives each value of xs, and is written alone: write a yield for each of the others` |
| one value a time | `yield gives one value at a time, and this gives ‹1›: write a yield for each, or yield (a, b) for a tuple` |
| so many values | `yield gives ‹1› values here, and this gives ‹2›` |

Where a message stands is in the pseudocode, by the first argument of `error`: at the beginning of a node or a token. "missing return" and "block without" stand at the `}` of the block. A message about a variable of a package stands at its name.

## Words from elsewhere

The pseudocode uses these words, and no page of its chapters defines them. The words of [the pages on expressions](../operands/messages.md#words-from-elsewhere) are used as well. The first table has those that read the tree and the scopes:

{{check stmts-words}}
| Word | What it gives |
| --- | --- |
| `tailOf(b)` | [the statement that gives a block its value](../tree/answers.md#the-tail), or `none` |
| `closing(b)` | the token `}` of a block |
| `clause(s, 0)` | what stands before the first `;` in the head of a `for` or an `if`, if it is an expression and no statement |
| `isForVal(s)` | whether a loop is a `for val P = e { }` |
| `isStatement(n)` | whether the kind of the node is one of [the statements](node-kinds.md), a declaration in a function included. A `Block` is one |
| `unparen(e)`, `blockOf(e)` | `e` without parentheses around it; the block of the statement that `e` is |
| `joined(ns)`, `min(a, b)`, `placeOf(x, l)` | names with ", " between them; the smaller number; the place of `x` in the list `l`, from 0 |
| `enter()`, `leave()` | makes a new innermost scope; drops it |
| `bring(v)`, `makeName(t, u, c, w)`, `smaller(n, t)` | puts a variable into the innermost scope; makes a variable with the name `t` and the type `u`, a constant if `c`, one that can be assigned to if `w`, and puts it there; does so for a name that [a test has made smaller](../stmts/narrowing.md#a-member-of-a-union) |
| `declaredBy(s)` | the objects that a declaration has made |
| `used(o)`, `inFunction(o)`, `declaredIn(o, n)` | whether the object is read anywhere, which is more than being the whole left side of a plain `=`; whether it is declared in a function; whether its declaration stands in the node `n` |
| `parameter(e, i, t)`, `unnamed1(v)`, `signature(e, ps, rs, w)`, `headOf(e)` | the parts of [the type of an arrow function](../stmts/arrows.md#the-type-of-an-arrow-function) |

The second has those that other chapters teach:

{{check stmts-words}}
| Word | What it gives | Where |
| --- | --- | --- |
| `unpack(d, tested)`, `testsName(n)`, `mayFail(p)` | binds the names of a pattern, and looks at the value; whether a name alone is a pattern, a variant or a constant; whether a value can fail to fit the pattern | [[2.15]] |
| `onlyType(a)` | the type that the arm `a` names, if it names one and no other; or `none` | [[2.15]] |
| `subject(e)`, `inArm(e, a, t)` | the type of the value behind `match`, which is looked at; binds the names of an arm, and looks at its guard | [[2.15]] |
| `isVariant(e)`, `isZeroOf(e)`, `isVoid(t)` | whether the node was noted as a variant; whether it is `T()` for a type parameter `T`; whether the type is a struct without fields and without a name | [[2.10]], [[2.11]], [[2.1]] |
| `defaultRuns(t, f)` | whether the field `f` of the struct `t` has a default value, and one that is no constant: a call in it runs when a `t` is made. For a struct of another package [[the export data => 3.3]] has a constant or a function | [[2.10]] |
| `selectCase(c)` | looks at the channel of a case of a `select`, and at the statements | [the page on paths](path-rules.md) |
| `mayBeUnsafe()` | whether the file imports `std.unsafe` | [[2.7]] |
| `refused(s)` | looks at a statement that only the packages that make tasks may have, and reports the older forms | [the page on paths](path-rules.md) |
| `namesIn(n)`, `givenIn(n)`, `textsOf(o)` | the objects of the names in a node, in the order of the text; the methods of a value in it that becomes an interface's, and of what it holds, in the order of the text and then of their names; [what belongs to an object](../stmts/order.md#what-a-value-needs) | [[2.18]], [[2.17]] |
