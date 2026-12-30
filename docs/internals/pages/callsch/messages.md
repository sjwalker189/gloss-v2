{{check callsch-messages}}
| Name | Text |
| --- | --- |
| opaque called | `‹1›, so it can't be called here: a for loop runs it` |
| not a function | `cannot call ‹1›: not a function` |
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
| tuple to an added one | `a tuple isn't spread into the call of a method added to a type by an impl elsewhere: take the tuple apart first (val a, b = t)` |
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
| cannot infer, piped | `cannot infer ‹1›: nothing here says what it is; write the call out with its type arguments` |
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
| missing, opaque | `missing field ‹1›: ‹2›, so it has no zero value here` |
| too many values given | `too many values in ‹1›(...): it has ‹2› fields` |
| too few values given | `‹1›(...) needs all ‹2› fields in order, or labels` |
| open, in order | `‹1› is @open, and may gain fields: name the ones given, ‹1›(‹2›: ...)` |
| no zero, union | `‹1› has no zero value (a union without nil): convert a value of one of its types` |
| no zero, struct | `‹1› has no zero value (it holds a pointer): construct it with its fields' values` |
| no zero | `‹1› has no zero value: a pointer points to something, &x` |
| type arguments of | `cannot infer the type arguments of ‹1›: write them, ‹1›<...>(...)` |
| conversion of a name | `a conversion takes one value, without a name: write ‹1›(‹2›)` |
| conversion with a name | `a conversion takes one value, without a name: take out ‹1›:` |
| conversion of a spread | `...‹1› in a conversion to ‹2›, which takes one value: take out the ...` |
| no wrapping | `write ‹2›, not ‹1›(‹2›): every ‹3› has ‹1›'s methods` |
| opaque converted | `‹1›, so it can't be converted to ‹2› here` |
| into opaque | `‹1›, so nothing converts to it here` |
| cannot convert | `cannot convert ‹1› to ‹2›` |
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
| elements of nothing | `‹1›: ‹2› has no zero value; make it empty (make(‹3›, 0, n)) and append` |
| nothing to make | `make takes the type of a list or a map, and ‹1› is not one` |
| no length | `‹1›: a list is made with its length: make(‹2›, n)` |
| no capacity | `too many arguments in call to make: only a list has a capacity (make(List<T>, n, capacity))` |
| no field to find | `unsafe.offsetof takes a field of a struct value, x.f, and ‹1› is not one` |
| piped, builtin | `cannot pipe into ‹1›, which is no function value: write ‹1›(...) out` |
| piped, no function | `cannot pipe into ‹1›: not a function` |
| piped, in order | `a pipeline's other arguments are written in order, without labels or spreads: write the call out, f(x, ...)` |
| piped, arity | `‹1› arguments in pipeline into ‹2›: have ‹3› with the value piped, want ‹4›` |
| piped into a type | `a pipeline into a type converts the value piped, and takes no other: write ‹1›(...) out` |
| piped, type arguments | `cannot infer the type arguments of ‹1› from the value piped: write them, ‹1›<...>` |
| no pipe to it | `drop \|> ‹1›: every ‹2› has ‹1›'s methods` |
| no pipe to an array | `drop \|> Array: Array needs type arguments: Array<T, N>` |
| piped, cannot convert | `cannot convert ‹1› (‹2›) to ‹3› in pipeline` |
