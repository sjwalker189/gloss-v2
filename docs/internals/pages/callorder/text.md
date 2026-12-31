title: Functions as text
tab: As text
chapter: 3.23
place: 2
need: Required for whoever wants to compare. The words are the fields that the steps ask for.
search: The text form in which the Gloss guide gives the functions of a package to the steps before the lowering, with every word that a line may have. Functions, variables, nodes, types and places, the parameter notes of other packages, and the results of single assignment, loop variables and escape analysis.

Three chapters change or ask the same tree. To compare a step, both sides must get the same input and write the result in one way. The compiler's own [dump](../nodes/dump.md) leaves out much that these steps read. `docs/internals/running/escape/tree.gl` writes the form of this page. It is added to the compiler, which then stops after escape analysis.

{{dump escape-tree escape area :: func :: tag DOT | n0, n3, defines [n3] | The first lines of `area` before escape analysis. `.t1` takes the result of the `match` and `.t2` the shape that it looks at.}}

A file has sections. Each begins with a line `=== ` and its name:

| Section | What it has |
| --- | --- |
| `order` | [the groups of the call graph](order.md), in their order, each on a line: `group f3 f1`, and ` recursive` behind it if it is |
| `loops` | the package before [the loop variables are copied](../turns/turns.md) |
| `turned` | after it, but only the functions whose text is another one now |
| `escape` | the package before escape analysis |
| `once` | [which variables are set once](once.md), asked of `escape`. [Its lines](#the-answers-of-once) are below |
| `says` | [the messages of `-m`](../escape/summary.md#the-messages), a line for each, in the order in which they are made |
| `after` | the package after escape analysis |

`end` stands last. The numbers of functions, names and types are the same in all sections.

A package is what stands between: its functions, then a line `outside` for each function that somebody else compiles, then the types and the places.

## What the tree has been through

These steps do not get the tree that the parser made. [[Generic functions => 3.21]] are there once for each shape. [[Wrappers => 3.22]] for methods are functions like others. Calls of small functions are gone, put in place of them [[by inlining => 3.25]]: `INLCALL` has the statements of the callee in `body`, ends its `return`s with `GOTO` and a `LABEL`, and gives the variables in `results`. The callee's variables are variables of the caller now, so `dcl` has names from several functions. `clone` and `matches` [[are functions made for the type => 3.28]]. Between `turned` and `escape`, variables that nobody reads [[are taken out => 3.30]], and functions for the start of the package may be added.

## A function

A line `func` has the function's number, its name, its type and its place, and then words:

{{check callorder-words}}
| Word | Field | Meaning |
| --- | --- | --- |
| `closure` | `f.closure` | it is a function literal |
| `in f1` | `f.parent` | the function that the literal stands in |
| `keepalive`, `uintptrescapes`, `noescape` | the same | [what its author promises of the parameters](../escape/calls.md#numbers-that-are-addresses) |
| `wrapper` | `f.wrapper` | the compiler has made it to call another function |
| `dupok` | `f.dupok` | other packages may make it too |
| `init` | `f.init` | it sets up the variables of the package |
| `nobody` | `f.nobody` | it has no body here: it is written in assembly |
| `declared` | | only its literal or its name stands here, and somebody else compiles it. It is no function of the package |

Then come its variables, a line `name` for each: the number, the name, the type, the class and the place. `param`, `result` and `auto` are variables of the function. `captive` is a closure's name for one from outside. The captives by their numbers are the list `captured`. Behind the place `of f1 n2` is the variable outside, for `n.of`. `of - t3` is one without a function around it, the receiver in [the function of a method value](../nodes/names.md#variables-of-a-closure).

{{check callorder-words}}
| Word | Field | Meaning |
| --- | --- | --- |
| `as "S"` | | `moved to heap: x` writes the name so. In the messages about parameters stands the name itself |
| `blank` | `n.blank` | it is `_` |
| `taken` | `n.taken` | somebody takes its address |
| `temp` | `n.temp` | the compiler has made it |
| `lost` | | it had a definition, which stands in no tree any more. `n.defn` is a node that is equal to no other |
| `byval` | `n.byval` | closures hold its value, not its address |
| `heap`, `stack`, `never` | `n.esc` | what escape analysis has said: it goes to the heap, to the frame, or is not to be asked |

`dcl` has the numbers of the function's variables in their order. The names of the parameters come first in it, so that [the name of a temporary](../turns/turns.md#temporaries) can be made from its length.

`param` and `result` stand for each parameter and result: the name, the type, the place, and words. The first of a method is its receiver. `unnamed` says that the source gives no name, and `blank` that the name is `_`. `variadic` is a last parameter with `...`. `note` is [the summary](../escape/summary.md).

## A node

Under `body` stands a node on each line, two spaces deeper than the node it belongs to. First comes the field that holds it, or `-` for an element of the list that is named above it. Then come the operation, the type, the place and words. A name is only a word and its number, `NAME n3`, or `NAME f1:n3` for a variable of another function than the one that is written, or `NAME f2` for a function, `NAME global "S"` with its type, or `NAME blank`.

{{check callorder-words}}
| Word | Of | Field and meaning |
| --- | --- | --- |
| `defines [n1 n2]` | a statement | `n.defn` of these variables is this statement |
| `def` | an assignment | `n.def`: it declares what stands on its left |
| `distinct` | `FOR`, `RANGE` | `n.distinct`: [each turn has variables of its own](../turns/turns.md) |
| `by OP` | `ASOP` | the operation of `x += y` |
| `label "S"`, `blank` | `LABEL`, `GOTO`, `BREAK`, `CONTINUE`, loops | `n.label`; a `LABEL` without a name |
| `sel "S"` | `DOT` and its like | `n.sel`: the field or method |
| `method f2` | `METHEXPR`, `METHVALUE` | `n.method`; `-` if nobody knows it |
| `gives N` | `METHVALUE` | `n.gives`: how many results the method has |
| `f2` | `CLOSURE` | `n.func` |
| `count N` | `SLICELIT` | `n.count`: the length of the list |
| `spread` | a call | `n.spread`: the last argument is `l...` |
| `alive [n1]` | a call | `n.alive`: these variables live until it returns |
| `gowrap` | `CLOSURE` | `n.gowrap`: the literal is what `go` calls |
| `transient` | an allocation | `n.transient`: [its place can be used again](../escape/summary.md#every-location) |

A constant is a `LITERAL` with its sort: `bool`, `string`, `float`, `complex`, or `int` with the number, which is `n.number`. `plain` is the constant alone, and `shown` how [a message](../nodes/source-form.md#constants) writes it. `n.sort` is the word.

An expression that a message can name has its text in `shown`. If a step may replace a part of it, the text has the number of that part between two bytes with the value 1, and the node that the part belongs to has `slot`, the number, and `text`: the part as it was. To print it, put in `text`, and if the part is a `LITERAL` by then, its own `shown`. For a literal that a step has made, that is `plain` if the type is `int`, `bool`, `string`, `float64` or `complex128`, and else the type with `plain` in brackets, `uint8(7)`. For a rune it is `int32(120)`. The part is `x` of a `CONVIFACE`, and `cap` or else `len` of a `MAKESLICE`.

## Writing it

A line has its words in this order:

- `func`: `closure`, `in`, `keepalive`, `uintptrescapes`, `noescape`, `wrapper`, `dupok`, `init`, `nobody`, `declared`
- `name`: `of`, `as`, `blank`, `taken`, `temp`, `lost`, `byval`, and `heap`, `stack` or `never`
- `param`, `result`: `unnamed`, `blank`, `variadic`, `note`
- a node: the sort and the number of a literal, `f2`, `method`, `gives`, `sel`, `count`, `by`, `spread`, `gowrap`, `alive`, `label`, `blank`, `def`, `distinct`, `plain`, `shown`, `slot`, `text`, then `heap`, `stack` or `never`, `transient` and `defines`

The fields of a node stand below it in the order of [`parts`](order.md#who-calls-whom): `init` first, then those with one node, then the lists. An empty list is left out.

A variable that a step has made gets the next number after the greatest of its function, the captives too, and several get theirs in the order of `dcl`. The lines `name` are sorted by number. `defines` has its names in the order of `dcl`. `t0` is always `int`, and `t1` is `bool`. `text` is written as the part is now: if it has become a `LITERAL`, that one's `shown`.

Every text stands in quotes. A byte that is a sign of ASCII is written as itself, with `\` before `"` and `\`. The bytes 7 to 13 are `\a`, `\b`, `\t`, `\n`, `\v`, `\f` and `\r`, and all others two hexadecimal digits, `\x01`.

## Types and places

{{dump escape-tree escape types :: outside f3 :: type t6 | notes, pointers | The end of the running program's text. `f4` is `fmt.fprintln`. The note says that its last parameter can leak what it points to.}}

A line `type` has a number, a kind, `size` and `align`, words, and the text of the type. A type is one record for each number.

{{check callorder-words}}
| Word | Field and meaning |
| --- | --- |
| `pointers` | `t.pointers`: the garbage collector finds a pointer in it |
| `direct` | `t.direct`: it is one pointer, [which an interface holds itself](../ref/descriptors.md) |
| `outside` | it points to memory that is not of the heap |
| `untyped` | the type of a constant that has none yet |
| `elem t2` | `t.elem`: of a list, an array, a pointer |
| `recv t2`, `params [..]`, `results [..]` | of a function |

`RESULTS` is the kind of what a call with several results gives. It has no size.

A place is `(K:line:column)`, and `(?)` is none. A line `place K "FILE"` has the file, and for what came by inlining `in "FILE:LINE:COLUMN"` with the outermost call. A message begins with that call, or with the place itself, `main.gl:7:14: `. A column of 0 or 255 is left out: 255 stands for every column from there on. A message whose place is `(?)` begins with its text.

`outside f4 "S" t5 path "P" notes [...]` is a function of another package. Before `notes` can stand `keepalive`, `uintptrescapes` and `noescape`. The notes are those of its parameters, the receiver first, `""` for none. They are all that is known of `f.params` here.

## The answers of `once`

For each variable in `dcl` there is a line, `var f0 n1 once is LITERAL(2:14:9)`:

- `once` if `defs` has something for it, and else `again`
- `is` and what `staticValue` gives, if that is not the variable itself
- `may` and a value, for each assignment in `calls`

A value is `n1`, or `f0:n1` for a variable of another function, `f3` for a function, `global` for a global variable. Any other node is its operation and its place.

The [outermost functions](once.md#when-to-ask) come in the order of the package. Behind each are the literals that stand in it, in the order of [`nodes`](order.md#who-calls-whom), and behind each literal those in it. All of them are asked of the one record of the outermost function.

## Testing your own

Read every section and write it again. It has to come out byte for byte, and then the reader has lost nothing. Then compare step by step. `after` differs from `escape` in the words `heap`, `stack`, `never`, `byval`, `taken`, `transient`, `gowrap`, `alive`, `text` and `note`, in `keepalive` for functions without a body, in the variables that escape analysis makes with the statements that set them, in lengths and values that have become a `LITERAL`, and in `STR2BYTESTMP`, which stands for a `STR2BYTES` that copies nothing.
