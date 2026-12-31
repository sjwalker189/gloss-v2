title: Messages and words of calls
tab: Messages of calls
chapter: R.5
place: 6
need: Reference. A rebuild that is to give the compiler's messages needs the first table. The words are for looking up beside the pseudocode.
search: All messages of the Gloss checker on calls, construction, conversions, builtins, type inference and pipelines, by the names that the pseudocode uses, and the words that its pages take from other chapters.

The pages on [calls](../callsch/calls.md) and on [inference](../callsch/inference.md) name a message and do not write it out. The texts are here. What fills a hole ‹1› is told on [the page for expressions](../operands/messages.md), where the messages of `fit`, `valued` and others are too.

## The messages

{{check callsch-messages}}
| Name | Text |
| --- | --- |
| opaque called | `‹1›, so it can't be called here: a for loop runs it` |
| package called | `‹1› is an imported package here, and not a function` |
| package called, hiding | `‹1› is an imported package here, and not a function: the import hides this package's own ‹1› in this file (give the package another name with as)` |
| not a function | `cannot call ‹1›: not a function` |
| perhaps none | `cannot call ‹1›: ‹2› may be None; take the function out first (if val Some(f) = ‹2› { ... })` |
| foreign, no import | `calling foreign function ‹1› needs import std.unsafe and an unsafe { } block` |
| outside of unsafe | `‹1› must be inside an unsafe { } block` |
| path to embed | `#embed takes a file's path, a string literal` |
| embed failed | `‹1›` |
| by name and in order | `cannot mix positional and labeled arguments: a call is all positional or all labeled` |
| too many arguments | `too many arguments in call: want ‹1›` |
| too many values | `too many arguments in call` |
| too few arguments | `not enough arguments in call to ‹1›: have ‹2›, want ‹3›` |
| too few values | `not enough arguments in call: have ‹1›, want ‹2›` |
| default and tuple | `not enough arguments in call: have ‹1›, want ‹2› (‹3›'s default isn't used with a spread tuple: give it a value)` |
| tuple and list | `a call spreads a tuple's elements or a list's, and this spreads both: take the tuple apart first (val a, b = t)` |
| union widened | `a ‹1› among several values doesn't become a ‹2›: take them apart first (val a, b = ...)` |
| dots nowhere | `‹1› is for a variadic parameter, whose values the list has: here it has no meaning` |
| elements have no names | `tuple variant of ‹1›: its elements have no labels` |
| given twice | `duplicate argument ‹1›` |
| no such parameter | `‹1› has no parameter named ‹2›` |
| variadic by name | `cannot label the variadic argument ‹1›` |
| missing argument | `missing argument ‹1› in call to ‹2›` |
| in a place | `‹1› in ‹2›` |
| spread too early | `cannot spread ‹1› here: a list spreads only into a variadic parameter's values` |
| cannot infer, arguments | `cannot infer ‹1› from the arguments: write the type arguments` |
| cannot infer | `cannot infer ‹1›: nothing here says what it is; write the type arguments` |
| cannot infer, type | `cannot infer ‹1› from ‹2›: write the type arguments` |
| cannot infer, left out | `cannot infer ‹1›: write it with the other type arguments` |
| nil says nothing | `nil doesn't say what ‹1› is: write the type arguments` |
| constraint | `‹1› (‹2›'s constraint)` |
| not generic | `‹1› is not generic` |
| not a generic type | `‹1› is not a generic type: it takes no type arguments` |
| too many type arguments | `‹1› type arguments for ‹2› type parameters` |
| other type arguments | `‹1› takes ‹2›, not ‹3›` |
| no type arguments | `‹1› gives no type arguments: write them, or leave out the <>` |
| no default variant | `‹1› has no default variant: construct one of its variants, or mark one @default` |
| enum as a call | `cannot construct enum ‹1›: construct one of its variants` |
| one size | `too many arguments in call: have ‹1›, want 1` |
| collection alone | `‹1› needs type arguments: ‹1›<‹2›>` |
| one value | `conversion to ‹1› takes one value` |
| field twice | `duplicate field ‹1›` |
| field unnamed | `‹1›'s fields are given all in order or all by name: write this one by name` |
| too many values given | `too many values in ‹1›(...): it has ‹2› fields` |
| too few values given | `‹1›(...) needs all ‹2› fields in order, or labels` |
| open, in order | `‹1› is @open, and may gain fields: name the ones given, ‹1›(‹2›: ...)` |
| no zero, union | `‹1› has no zero value (a union without nil): convert a value of one of its types` |
| no zero, struct | `‹1›: construct it with its fields' values` |
| no zero of a pointer | `‹1›: a pointer points to something, &x` |
| no zero of a type | `‹1›: make one of its values` |
| nothing left out | `the call leaves out ‹1›, for its zero value: ‹2›: give it one` |
| type arguments of | `cannot infer the type arguments of ‹1›: write them, ‹1›<...>(...)` |
| conversion of a name | `a conversion takes one value, without a name: write ‹1›(‹2›)` |
| conversion with a name | `a conversion takes one value, without a name: take out ‹1›:` |
| conversion of a spread | `...‹1› in a conversion to ‹2›, which takes one value: take out the ...` |
| no wrapping | `write ‹2›, not ‹1›(‹2›): every ‹3› has ‹1›'s methods` |
| opaque converted | `‹1›, so it can't be converted to ‹2› here` |
| into opaque | `‹1›, so nothing converts to it here` |
| cannot convert | `cannot convert ‹1› to ‹2›` |
| constant for a parameter | `cannot convert ‹1› to ‹2›: ‹2› may be ‹3›, and ‹1› ‹4›` |
| constant does not convert | `cannot convert ‹1› to ‹2›: ‹3›` |
| bits of a pointer | `transmute reads the bits of a value that holds no pointer, and ‹1› ‹2› one` |
| size not known | `transmute needs two types of one size, and the size of ‹1› is not known here` |
| two sizes | `transmute needs two types of one size: ‹1› has ‹2› bytes, and ‹3› ‹4›` |
| arity | `‹1› arguments in call to ‹2›: have ‹3›, want ‹4›` |
| no names here | `the arguments of ‹1› have no names: write them in order` |
| not taken | `‹1› takes ‹2›: ‹3› (‹4›) is not one` |
| typeof as a value | `typeof(x) is only the subject of a match: write match typeof(x) { T => ... }, or inspect(x) for text` |
| mismatched in a call | `mismatched types ‹1› and ‹2› in call to ‹3›` |
| nil appended | `nil is no list: there is nothing to append` |
| below zero | `‹1› is negative, and make takes a number of elements` |
| elements of nothing | `‹1›: ‹2›; make it empty (make(‹3›, 0, n)) and append` |
| cleared of nothing | `clear(‹1›) sets each element to its zero value, and ‹2›: write ‹1› = [] for an empty list` |
| nothing to make | `make takes the type of a list or a map, and ‹1› is not one` |
| no length | `‹1›: a list is made with its length: make(‹2›, n)` |
| no capacity | `too many arguments in call to make: only a list has a capacity (make(List<T>, n, capacity))` |
| no field to find | `unsafe.offsetof takes a field of a struct value, x.f, and ‹1› is not one` |
| piped, builtin | `cannot pipe into ‹1›, which is no function value: write ‹1›(...) out` |
| piped, no function | `cannot pipe into ‹1›: not a function` |
| piped, perhaps | `cannot pipe into ‹1›: ‹2› may be None; take the function out first (if val Some(f) = ‹2› { ... })` |
| piped, in order | `a pipeline's other arguments are written in order, without labels or spreads: write the call out, f(x, ...)` |
| piped, arity | `‹1› arguments in pipeline into ‹2›: have ‹3› with the value piped, want ‹4›` |
| piped into a type | `a pipeline into a type converts the value piped, and takes no other: write ‹1›(...) out` |
| piped, type arguments | `cannot infer the type arguments of ‹1› from the value piped: write them, ‹1›<...>` |
| no pipe to it | `drop \|> ‹1›: every ‹2› has ‹1›'s methods` |
| no pipe to an array | `drop \|> Array: Array needs type arguments: Array<T, N>` |
| piped, cannot convert | `cannot convert ‹1› (‹2›) to ‹3› in pipeline` |

## Words from elsewhere

The pseudocode of the two chapters uses these words besides [those of 2.10](../operands/messages.md#words-from-elsewhere). `t.name` is short for the name of a declared type, an alias or a type parameter, `t.obj.name` in [its record](../types/model.md). These read the program, or what your checker has written down:

{{check callsch-words}}
| Word | What it gives |
| --- | --- |
| `peek(e, hint)` | the type of an expression, or `none`, [and nothing is left behind](../callsch/inference.md#peeking) |
| `instanceAt(e, args)`, `instanceOf(e)` | writes the type arguments of a node down; reads them again, `[]` if there are none |
| `constAt(e)` | the constant that is noted for a node, or `none` |
| `standFor(n, x)` | from now on `piped(n)` is the operand `x` for this `_` |
| `isVariant(c)` | whether the node has a noted variant, not of the prelude's `Option` or `Result` |
| `valueless(e)` | true for an arrow function whose body is an expression that is right and gives no value |
| `givesSeveral(e)` | whether the function that `e` calls, a call or a pipeline, is declared with several results |
| `givesValue(e)` | false for an arrow function with a block that has no `return` with a value and does not end in an expression: [the page on calls](../callsch/calls.md#foreign-functions-and-spawn) |
| `inUnsafe(e)`, `importsUnsafe` | whether an `unsafe` block is around the node; whether the file imports `std.unsafe` |
| `measured(e)` | whether the node is inside the argument of `unsafe.sizeof`, `alignof` or `offsetof` |
| `argsAt(e)`, `functionAt(e)` | the types that are written between `<` and `>`; the generic function that a `TypeExpr` names |
| `lengthFor(e)` | how many elements a list literal has |
| `contents(p)` | the text of a file and `none`, or `none` and the reason |

And these other chapters teach:

{{check callsch-words}}
| Word | What it gives | Where |
| --- | --- | --- |
| `apply(s, t)` | the type `t` with the arguments of the substitution `s` for its parameters | [[2.4]] |
| `satisfies(t, c)` | `ok`, or why the constraint `c` does not allow `t` | [[2.5]] |
| `withoutDefaults(s)` | the signature with `hasDefault` false for each parameter | [the page on calls](../callsch/calls.md#a-function-in-a-variable) |
| `defaulted(e, t)` | whether the type that is called in `e` is declared with a default value or variant | [[2.7]] |
| `mayGrow(t)` | whether another package has marked the type `@open` | [[2.6]] |
| `respelled(n, f)` | gives the message for a field `f` that is written `n` in another spelling | [[2.5]] |
| `foreign(f)`, `isMethod(f)` | whether a function is foreign; whether it has a receiver | [[2.7]] |
| `sizeOf(t)`, `alignOf(t)`, `offsetOf(t, f)` | the bytes of a value, its alignment, the place of a field; `none` if the checker does not know it | [[3.14]] |
| `asConst(n)`, `textIn(v)`, `letter(v)`, `less(v, w)` | the constant of a whole number; the string that a constant is; the string of one character; whether `v` comes before `w` | [[2.9]] |

`instance(t, args)` is used for a declared generic type here as well, and is then its [[instance]].
