title: Messages, faults, and how to test
tab: Messages on expressions
chapter: 2.10
place: 7
need: Required. The table of words is for looking up.
search: All messages of the Gloss checker on expressions, by the names that the pseudocode uses, how an operand is described in them, the words that the pages on expressions take from other chapters, what the compiler does wrongly, and how to test your own checker of expressions.

The pseudocode of this chapter names a message and does not write it out. The texts are here. ‹1› is the first thing that follows the name in `error` or `say`, ‹2› the second, and so on. Some texts have no hole for all that is given: "cannot use" gets a reason and leaves it out.

A hole is filled in by what is given:

| Given | What stands in the message |
| --- | --- |
| a node or a token | its text, as it is in the program, with the spaces and comments inside it |
| a type | [[the type as text => 2.1]] |
| `local(t)` | the same, but each `main.` in it is taken out, if `main` is the name of the package that is checked. `Map<string, main.Pen>` becomes `Map<string, Pen>` |
| a constant | [[its short form => 2.9]] |
| a reason | what `assignable` or `fits` has returned |
| a package | its name |

If a message has a line break in it after that, each run of white space in the whole message becomes one space, and at its ends nothing is left. Without a line break nothing is joined, and several spaces in the program are as many in the message.

`operand(x)` is a description, for "cannot use n (variable of type int)":

| The operand | Its description |
| --- | --- |
| has an untyped type | the type, and "constant": `untyped int constant`. It is so for what is no constant too: `1 << n` is an `untyped int constant`, `n == 1` an `untyped bool constant`, and `nil` an `untyped nil constant` |
| `Constant` with another type | `constant of type u8` |
| `Variable` | `variable of type int` |
| anything else | `value of type int` |

## The messages

{{check operands-messages}}
| Name | Text |
| --- | --- |
| type as value | `‹1› is a type, not a value` |
| type before a brace | `‹1› is a type, not a value (the { after it starts the block: a ‹2› is made with parentheses, ‹2›(...))` |
| package as value | `use of package ‹1› without a selector` |
| not called | `‹1› must be called` |
| no value | `‹1› has no value` |
| generic value | `‹1› is a generic function, and nothing here says what ‹2› is: write its type arguments (‹1›<...>)` |
| blank | `cannot use _ as a value` |
| undefined | `undefined: ‹1›` |
| beyond default | `constant ‹1›: nothing gives ‹2› another type here` |
| nil of no type | `nothing here says what type this nil is of: write the type` |
| mismatched | `mismatched types ‹1› and ‹2›` |
| mismatch, why | `mismatched types ‹1› and ‹2›: ‹3›` |
| mismatch, no type | `mismatched types ‹1› and ‹2›: none of its types can hold ‹3›` |
| clears bits | `mismatched types ‹1› and ‹2›: ‹3› (to clear bits, write &^ ‹4›)` |
| not defined | `operator ‹1› not defined on ‹2›` |
| T without == | `operator ‹1› not defined on ‹2›, which may be ‹3›: constrain it, ‹4› comparable` |
| part without == | `operator ‹1› not defined on ‹2›, as ‹3› may be ‹4›: constrain it, ‹3› comparable` |
| division by zero | `division by zero` |
| result overflows | `constant ‹1› overflows ‹2›` |
| nil pointer | `nil is not a pointer: a pointer that may be absent is Option<‹1›>` |
| nil and nil | `operator ‹1› not defined on nil: neither side says what type it is of` |
| needs bools | `operator ‹1› needs bool operands, not ‹2› and ‹3›` |
| needs a bool | `operator ‹1› needs a bool, not ‹2›` |
| needs a number | `operator ‹1› needs a number, not ‹2›` |
| needs an integer | `operator ‹1› needs an integer, not ‹2›` |
| shift | `shift of ‹1› by ‹2›: both must be integers` |
| negative shift | `cannot shift by ‹1›: a shift's count is not negative` |
| too long a shift | `cannot shift a constant left by ‹1›: that is more bits than the compiler keeps` |
| shifted fraction | `‹1› can't have the type ‹2›: only whole numbers are shifted‹3›` |
| unfit in a shift | `cannot use ‹1› as ‹2›, the type it takes in this shift: ‹3›` |
| shift beyond u64 | `cannot shift by ‹1›: it overflows u64` |
| not a pointer | `cannot dereference ‹1›: not a pointer` |
| not yet a pointer | `cannot dereference ‹1›: ‹2› may be None; test it first (if ‹2› != None { ... }), or unwrap it` |
| arrow of a channel | `Gloss receives with a method: write ch.receive() (ch a sync.Channel), an Option, not <-ch` |
| not a channel | `cannot receive from ‹1›: not a channel` |
| is without a union | `is tests which type a union holds, and ‹1› has type ‹2›: for an interface value, write match typeof(v) { T => ... }` |
| no nil in it | `nil is not one of the union's types` |
| not in it | `‹1› is not one of the union's types` |
| no Option for ?. | `cannot use ?. on ‹1› (‹2›): not an Option‹3›` |
| no element | `‹1› has no element ‹2›` |
| private field | `‹1› is a private field of ‹2›` |
| private method | `‹1› is a private method of ‹2›` |
| no member | `‹1› undefined (type ‹2› has no field or method ‹3›)` |
| no member yet | `‹1› undefined (type ‹2› has no field or method ‹3›): ‹4› may be None; test it first (if ‹4› != None { ... }), or unwrap it` |
| not in package | `undefined: ‹1›.‹2›` |
| not pub | `‹1› is not pub in package ‹2›` |
| no limit | `‹1› has no constant or static function ‹2›` |
| no limit, whole | `‹1› has no constant or static function ‹2›: it has Min and Max` |
| no limit, float | `‹1› has no constant or static function ‹2›: it has Max and SmallestNonzero` |
| receiver is a pointer | `cannot use &self method ‹1› as ‹2›.‹1›: its receiver is a pointer; write (*‹2›).‹1›` |
| no variant | `‹1› has no variant ‹2›` |
| nothing of a type | `‹1› has no variant, method or static function ‹2›` |
| no enum expected | `.‹1›: no enum type is expected here` |
| expected is no enum | `.‹1›: ‹2› is not an enum` |
| no arguments | `‹1› needs type arguments: ‹1›<‹2›>` |
| enum of what | `nothing here says what ‹1› is: write the type arguments, ‹2›<...>.‹3›` |
| variant as function | `‹1› is a variant with values, not a function: write ‹1›(...), or x => ‹1›(x) for a function that makes one` |
| element after ?. | `?. reaches a field or a method, and ‹1› is an element of a tuple: write .map(v => v.‹1›)` |
| added method after ?. | `?. reaches a field, or a method ‹1› declares, and ‹2› is a method added to it: write .map(v => v.‹2›(...))` |
| method after ?. | `?. calls a method or reads a field, and ‹1› is a method that isn't called: write ?.‹1›(...), or .map(v => v.‹1›)` |
| nothing to try | `? needs an Option, a Result, an error or a tuple ending in an error, not ‹1›‹2›` |
| try without a result | `? returns the failure from the function, and this function returns nothing: match on the value, or give it a default with ??` |
| try an Option | `? of an Option returns None from the function, which returns ‹1›, not an Option: match on the value, or give it a default with ??` |
| try a Result | `? returns the ‹1› from the function, which returns ‹2›: it must return a Result or an error` |
| another failure | `? would return this ‹1› from the function, which returns ‹2›: its failure is a ‹3›` |
| no Option for ?? | `cannot use ?? on ‹1› (‹2›): not an Option‹3›` |
| no default | `cannot use ‹1› (‹2›) as the default of ‹3› (‹4›): want ‹5› or ‹6›` |
| type in brackets | `Gloss writes type arguments in <>` |
| no value for a key | `‹1›: ‹2›, so a missing key has no value; use ‹3›.get(‹4›), an Option` |
| no elements | `cannot index ‹1›` |
| position | `index must be an integer, not ‹1›` |
| position too large | `index ‹1›` |
| slice without an end | `‹1› does not say where the slice ends: write x[lo:hi:max]` |
| capacity of a text | `a string has no capacity to slice to: x[lo:hi:max] slices a list or an array` |
| slice of a value | `invalid operation ‹1›[...] (slice of unaddressable value)` |
| slice of a constant | `cannot slice ‹1›: ‹2› is a constant, and the slice, which shares the array's elements, could change it: slice a variable that has its value (var v = ‹1›; then v[:])` |
| no slice | `cannot slice ‹1›` |
| asks a union | `‹1› is of type ‹2›, and .(T) finds out only what an interface holds; ask a union with match typeof(‹1›)` |
| asks no interface | `‹1› is of type ‹2›, and .(T) finds out only what an interface holds` |
| holds no such | `‹1› holds no ‹2›: ‹3›` |
| too many elements | `the list has ‹1›, and ‹2› has room for ‹3›` |
| list as another | `cannot use list literal as ‹1› value` |
| empty list | `cannot infer type of empty list` |
| spread in an array | `cannot spread ‹1› in an array literal (‹2›): its length is fixed` |
| spread of no list | `cannot spread ‹1› (‹2›) in a list literal: it isn't a list` |
| spread of others | `cannot spread ‹1› (‹2›) in a list of ‹3›: its elements are ‹4›` |
| spread, named | `...‹1› has no name: it gives a call its last arguments, and a struct value its fields` |
| spread of children | `write {‹1›}: a list among an element's children gives them all` |
| spread of an attribute | `write {‹1›}: an attribute has one value` |
| spread nowhere | `...‹1› is for the arguments of a call, a list, a struct value or a yield: here it has no meaning` |
| spread in no struct | `‹1› in a value of type ‹2›: only a struct value takes a spread here` |
| map as another | `cannot use map literal as ‹1› value` |
| struct as another | `cannot use struct value as ‹1› value` |
| no field | `‹1› has no field ‹2›` |
| too few elements | `the literal of ‹1› gives ‹2›, and what it leaves out has no value: ‹3›: write a list of all ‹4›` |
| elements left out | `the literal of ‹1› leaves out elements, which have no value: ‹2›: give each index from 0 on, or write a list` |
| missing field | `missing field ‹1›: ‹2›` |
| no zero | `‹1› has no zero value` |
| no zero in a union | `‹1› has no zero value (a union without nil)` |
| no zero first | `‹1› has no zero value (its first variant, ‹2›, holds ‹3›)` |
| no zero inside | `‹1› has no zero value (it holds ‹2›)` |
| no zero elsewhere | `‹1›, so it has no zero value here` |
| missing closed field | `missing field ‹1›: ‹2›, so it has no zero value here` |
| field without a name | `‹1› names no field: a struct value's fields are all named (name: value) or all in the struct's order` |
| too few fields | `a struct value without names gives all fields in order: ‹1› has ‹2›, and this gives ‹3›; name the ones given, {‹4›: ...}` |
| too many fields | `too many values in struct value: ‹1› has ‹2›` |
| field not ours | `‹1› is a private field of ‹2›: only package ‹3› can set it` |
| spread no struct | `cannot spread ‹1› (‹2›) in ‹3›: it isn't a struct` |
| spread, wrong type | `field ‹1› has type ‹2›, want ‹3› (set it after the spread: ‹1›: ...)` |
| spread over it | `field ‹1› has type ‹2›, want ‹3›: the spread sets it after ‹1›: (set it after the spread)` |
| no key given | `‹1› has no key: an entry of a map is written key: value` |
| no key | `‹1› cannot be a map's key: a key is compared with ==, which ‹1› does not have` |
| T as a key | `a map's key is compared with ==, which is not defined on ‹1›, which may be ‹2›: constrain it, ‹3› comparable` |
| part as a key | `a map's key is compared with ==, which is not defined on ‹1›, as ‹2› may be ‹3›: constrain it, ‹2› comparable` |
| empty map | `cannot infer type of empty map` |
| map of no type | `cannot infer type of map literal` |
| struct of no type | `cannot infer type of struct value` |
| cannot use | `cannot use ‹1› (‹2›) as ‹3› value in ‹4›` |
| cannot use, why | `cannot use ‹1› (‹2›) as ‹3› value in ‹4›: ‹5›` |
| nil as a pointer | `nil is not a pointer: a pointer that may be absent is Option<‹3›>` |
| no type for it | `cannot use ‹1› as ‹2› value in ‹3›: none of its types can hold it` |
| own type | `cannot use ‹1› (‹2›) as ‹3› value in ‹4›: the constant has type ‹5› there` |
| generic as another | `‹1› is a generic function, and ‹2› doesn't say what ‹3› is: write its type arguments (‹1›<...>)` |
| constant as opaque | `‹1›, so the constant ‹2› can't become one here` |
| becoming opaque | `‹1›, so a ‹2› can't become one in ‹3›` |
| used as another | `‹1›, so it can't be used as ‹2› in ‹3›` |
| constructed | `‹1›, so it can't be constructed here` |
| opaque variant | `‹1›, so its variant ‹2› can't be named here` |
| no target | `cannot assign to ‹1›` |
| no assignment | `cannot assign to ‹1›: ‹2›` |
| address of a type | `& of a type` |
| address of a function | `cannot take the address of ‹1›: it is a function, not a variable` |
| no address | `cannot take the address of ‹1›: ‹2›` |
| shared | `cannot take the address of ‹1›: tasks and callers share the context, and a function's change of it is undone when it returns: change it by assigning to it` |
| into a constant | `cannot take the address of ‹1›: ‹2› is a constant, and a pointer to it could change it` |
| constant has none | `cannot take the address of ‹1›: ‹2› is a constant: point to a variable that has its value (var v = ‹2›; then &v)` |
| method in a map | `cannot call &self method ‹1› on ‹2›: ‹3›` |
| slice in a map | `cannot slice ‹1›, for the slice shares the array's elements: ‹2›` |
| method of a value | `cannot call &self method ‹1› on ‹2›: it isn't a variable` |
| method of the prelude | `cannot call &self method ‹1› on ‹2›: ‹3›` |
| method that changes | `cannot call ‹1› (an &self method) on ‹2›: ‹3›` |

These texts are parts of others, which `say` puts into a hole:

{{check operands-messages}}
| Name | Text |
| --- | --- |
| only its package | `‹1› is opaque: only package ‹2› can make one` |
| only a generator | `‹1› is opaque: a generator makes one (a function returning ‹1› whose body yields)` |
| a constant | `‹1› is a constant` |
| self as it is | `receiver self is immutable: take &self to change it` |
| self, a pointer | `receiver self is a pointer, and stays one to the same value: assign to *self to change that` |
| a parameter | `parameter ‹1› is immutable` |
| a val | `it is declared with val` |
| no reason | `it can't change` |
| a copy | `‹1› is a copy here, the ‹2› that the test has found in it, and the change would be lost: change a variable of your own (var own = ‹1›;), and assign to ‹1› behind the block` |
| a copy of a val | `‹1› is a copy here, the ‹2› that the test has found in it, and the change would be lost: change a variable of your own (var own = ‹1›;)` |
| write the shift | `: write ‹1›(int(‹2›) ‹3› ‹4›)` |
| after ?. | `?. gives a value, not a field to change` |
| a byte of a text | `a string's bytes don't change` |
| in a map | `‹1› is a map's value, not a variable: change a copy of it, and store that in the map` |
| in a union | `‹1› is what a union holds, not a variable: change a copy of it, and store that in ‹1›` |
| a value | `‹1› is a value, not a variable` |

[The page with every diagnostic](../ref/diagnostics.md) has a sample for each, and those of the other chapters.

## Words from elsewhere

The pseudocode uses these words, and no page of the chapter defines them. The first table has those that read the program and what your checker has written down:

{{check operands-words}}
| Word | What it gives |
| --- | --- |
| `code(e)` | the text of a node or a token, without white space around it |
| `text(n)`, `len(l)` | a number as text; how many are in a list |
| `startsWith(s, t)`, `contains(s, t)`, `digits(s)` | whether `s` begins with `t`; whether `t` is in it; the number that `s` is, if it has only the digits 0 to 9 and at least one, or `none` |
| `hasToken(e, s)` | whether one of the tokens directly under the node has the text `s` |
| `braceAfter(e)` | whether the next byte behind the node that is no white space is a `{` |
| `path(e)` | the text of a name, or of names with dots: `p.next` for `(p).next`, and `none` for all else |
| `note(e, x)`, `typed(e)`, `modeOf(e)` | writes the operand of a node down; reads its type and its mode again. All three are the same table. The last two are only asked for a node that has an entry |
| `convert(e, K, from, to)`, `chosenVariant(e, t, v)` | writes [a conversion](fitting.md#the-conversions) down, and the [variant](parts.md#variants) that a node means |
| `stored(e)` | whether the node is the left side of the assignment that is looked at, or the `x` of `x++` |
| `results` | the types of the results of the function around, or `none` |
| `error(at, m, ...)`, `say(m, ...)`, `operand(x)`, `local(t)` | above, and [on the first page](modes.md#how-to-read-the-pseudocode) |

The second has those that other chapters teach:

{{check operands-words}}
| Word | What it gives | Where |
| --- | --- | --- |
| `basic(K)` | the one record of the basic type of the kind `K`. `basic(Invalid)` is the type of what is wrong | [[2.1]] |
| `under(t)`, `unalias(t)`, `param(t)` | the type under `t`; `t` without aliases; whether it is a type parameter | [[2.4]] |
| `untyped(t)`, `default(t)` | whether `t` is the type of an untyped constant or of `nil`; the type that it becomes | [[2.3]] |
| `identical(a, b)`, `assignable(v, t)` | whether the types are one; `ok` or the reason why not | [[2.3]] |
| `place(n)` | the constant number that the key or the label of an entry `n` is, or `none` | [[2.9]] |
| `withoutEq(t)`, `noZero(t)`, `zeroPart(t)` | the part of `t` that has no `==`, or `none`; whether it has no zero value; the first part of it that has none, where the search of `noZero` ends with yes | [[2.3]] |
| `members(c)`, `isMember(t, u)` | the types that a constraint lists; whether `t` is one of the union `u` | [[2.5]], [[2.3]] |
| `lookup(t, n)`, `findMethod(t, n)` | a `Field` with `field` and `pointer`, a `Method` with `method` and `pointer`, or `none` | [[2.5]] |
| `fieldNamed(s, n)` | the field `n` of the struct `s`, or `none`; in another spelling if there is none with this one | [[2.5]] |
| `isOption(t)`, `isResult(t)`, `iterated(t)` | whether `t` is the prelude's `Option`, its `Result`; the `T` of its `Iterator<T>`, or `none` | [[2.3]] |
| `preludeKind(t)` | `"Option"` or `"Result"` for these two and for a type that is declared from one, `type Found ?int`, or `none` | [[2.4]] |
| `optionOf(t)`, `optionPointer(t)` | `Option<t>`; the `*T` of a `?*T`, or `none` | [[2.4]], [[2.3]] |
| `carrier(t)` | the prelude's type with the methods of `t`, for a pointer to a list or a map a pointer to it, or `none`. A package of the [[base layer]] has a smaller prelude, with `Option` and `Result` only, so there it is always `none` | [[2.2]] |
| `void`, `errorType` | the type without a value; the interface `error` | [[2.1]] |
| `empty(t)` | whether a value of the type has no bytes: a struct whose fields are all empty, an array of length 0 or of an empty type | [[2.4]] |
| `opaqueIn(t)`, `current` | the package of an opaque type, if it is another one than the one that is checked, or `none`; the one that is checked | [the page on fitting](fitting.md#opaque-types) |
| `instance(sig, args)` | the signature with these arguments for its first type parameters, which are taken away | [[2.4]] |
| `hasDefault(t, f)` | whether the field `f` of the struct type `t` is declared with a value, `f: T = v` | [[2.7]] |
| `withReceiver(t, m)`, `byPointer(t, m)` | the signature of the method with a first parameter of the type `t`; whether the method is reached through a pointer | [the page on fields](parts.md#after-a-type) |
| `constructor(t, v)`, `ofParams(t)` | the signature of a variant; a generic type with its own parameters as arguments | [the page on fields](parts.md#variants) |
| `static(t, n)`, `added(e, x, called)`, `addedChanges(t, n)` | the static function `n` of `t`; the operand of an added method; whether one of the name takes `&self` | [[2.17]] |
| `valueOf(e)`, `formOf(v)`, `whole(v)`, `zero(v)`, `negative(v)`, `count(v)` | a literal's value; its form; whether it is a whole number, is 0, is below 0; the whole number, up to 2^64 - 1 | [[2.9]] |
| `calc(op, a, b, w)`, `turned(op, v, t)`, `inverted(v)` | the value of an operator; of one before its operand; of `^v` | [[2.9]] |
| `fits(v, t)`, `member(u, t, v)`, `limit(t, n)` | `ok` or the reason; the place of the type in the union `u` that a constant of the type `t` becomes; `Min` and `Max` | [[2.9]] |
| `find(e, called)`, `findName(n)`, `exported(p, n)`, `universe(n)` | the object of a name here, or `none`; the same for a token; the object of a package; the object of the universe | [[2.2]] |
| `piped(e)`, `elsewhere(e, hint, called)` | the value that `_` stands for behind a `\|>`, or `none`; the operand of a node of another chapter | [[2.11]], [the first page](modes.md#down-and-up) |
| `typeOf(e)` | the type that is written at the node | [[2.7]] |
| `firstGives(e, t, whole)` | `whole` if the first value that the `if`, block, `loop` or `match` gives is an Option like it, and `t` if not | [[2.14]] |
| `narrowed(e)`, `armType(e)` | the `*T` that a test has made of a `?*T`, or the type that a path of a union has in an arm of `match typeof(...)`; the same for a path of an interface or a type parameter's value; or `none` | [[2.16]] |
| `open(t)`, `ofGeneric(x, t, at, place)` | whether `t` has a type parameter that is still to be found; the instance of a generic function | [[2.12]] |
| `isParam(o)`, `isLocal(o)`, `constParam(o)` | whether `o` is a parameter or `self`; whether it is the `val` of a function; the type of a constant parameter, or `none` | [[2.2]] |
| `legacy`, `shrunk`, `tasks`, `corePath(p)`, `basePath(p)`, `goNamedPath(p)`, `runtimePath(p)` | what holds for the package that is checked, or for the path `p` | [the page on paths](../ref/path-rules.md) |

In the page on paths `legacy` is the column "`nil` pointers", `shrunk` the opposite of "Go's features", `tasks` is "Tasks", `goNamedPath` "Go's names", `basePath` "Base layer" and `runtimePath` "Runtime layer".

## What the compiler does wrongly

The pseudocode does what is right, and the comparison finds no place where the compiler does something else. It found sixteen when the pages were written, and each is easily made again. The site keeps them as programs, with the messages that are right:

{{check operands-says}}
| The program | What the checker says |
| --- | --- |
| `struct P { at: *int, n: int } fn f() P { val p: P = {n: 1}; p }` | `missing field at: *int has no zero value` |
| `var base = 1; struct P { at: *int = &base, n: int } fn f() P { val p: P = {n: 1}; p }` | accepted |
| `fn f<T ~u16 \| ~u8>() T { 300 }` | `cannot use 300 (300 overflows u8) as T value in return statement` |
| `fn f<T ~f64 \| ~int>() T { 2.0 }` | accepted |
| `fn f<T ~int \| ~string>() T { 2.0 }` | `cannot use 2.0 (untyped float constant) as T value in return statement` |
| `fn f<T ~int \| ~f64>(x: T) T { ^x }` | `operator ^ needs an integer, not T` |
| `struct B { items: List<fn() int> } impl B { pub fn items(self) int { 3 } } fn f(b: B) int { b.items[0]() }` | accepted |
| `import std.time; fn f() { val t: time.Instant = (1, 2); _ = t; }` | `wall is a private field of time.Instant: only package time can set it` `mono is a private field of time.Instant: only package time can set it` |
| `import std.crypto.tls; fn f() { val s: tls.SessionStore = {}; _ = s; }` | `tls.SessionStore is opaque: only package tls can make one, so it can't be constructed here` |
| `fn save() {} fn f() { _ = save().x; }` | `save() has no value` |
| `fn save() {} fn f() { _ = save()[1]; }` | `save() has no value` |
| `fn f(u: u8 \| u16) bool { u == 70000 }` | `mismatched types untyped int and u8 \| u16: none of its types can hold 70000` |
| `enum E<T> { A, B(T) } fn f() { _ = E.A; }` | `nothing here says what T is: write the type arguments, E<...>.A` |
| `struct P<K, V> { k: K, v: V } type Q<T> = P<T, int>; fn f() { _ = Q.of(1); }` | `Q needs type arguments: Q<T>` |

## How to test your own

The best test is the compiler's own record. Take a file, and let your checker print for each node its place, mode, type and constant. This is the same list for the running program:

{{dump types :: 129     match s :: 184     w * h +2 | r * r, w * h | The expressions of `area` as the compiler has them on record.}}

The site's generator makes it with `check.checkPackage`, as [the plan of tests](../plan/order.md) describes, and `gen/dumps.gl` can print it for any program. The conversions are in the table `Info.implicit`.

Four sorts of input find most mistakes:

1. **Real files.** They have no errors, and test that you accept what is right, with the right types. Give your checker the types of all calls and of all names, and it needs no other chapter.
2. **One statement for each pair of types.** For every operator, two operands of all types that you have. Most are wrong, and the message says which rule has refused them.
3. **The same expression with an expected type and without.** A hint that is dropped or handed on wrongly shows only so.
4. **Left sides.** Paths of three steps from a variable, a parameter, a `val` and a constant, over fields, elements, pointers and calls. Each of them once before `=`, after `&`, and before a method with `&self`.

If two messages differ only in their place, the operand was right and the node was not: an error in an operator stands at the operator, one in a value at the value's first byte.

The pages of this chapter are tested in the same way. The check of the site runs their pseudocode on eleven packages of the tree, some 88,000 expressions, and on 12,000 statements that are made at random, most of them wrong, and compares operands, constants, conversions, variants and messages with the compiler's. For this the pseudocode is changed at the place where the compiler has a fault. Unchanged it finds nothing wrong in the eleven packages either. What the check leaves out are the arguments of generic calls, whose expected types belong to [[2.12]].
