title: What the checker says of expressions
tab: Messages on expressions
chapter: 2.10
place: 7
need: Required.
search: S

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
| beyond the default | `constant ‹1›: nothing gives ‹2› another type here` |
| nil of no type | `nothing here says what type this nil is of: write the type` |
| mismatched | `mismatched types ‹1› and ‹2›` |
| mismatched, why | `mismatched types ‹1› and ‹2›: ‹3›` |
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
| shift beyond u64 | `cannot shift by ‹1›: it overflows u64` |
| not a pointer | `cannot dereference ‹1›: not a pointer` |
| arrow of a channel | `Gloss receives with a method: write ch.receive() (ch a sync.Channel), an Option, not <-ch` |
| not a channel | `cannot receive from ‹1›: not a channel` |
| is without a union | `is tests which type a union holds, and ‹1› has type ‹2›: for an interface value, write match typeof(v) { T => ... }` |
| no nil in it | `nil is not one of the union's types` |
| not in it | `‹1› is not one of the union's types` |
| no Option before ?. | `cannot use ?. on ‹1› (‹2›): not an Option` |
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
| variant as function | `‹1› is a variant with values, not a function: write ‹1›(...), or x => ‹1›(x) for a function that makes one` |
| element after ?. | `?. reaches a field or a method, and ‹1› is an element of a tuple: write .map(v => v.‹1›)` |
| added method after ?. | `?. reaches a field, or a method ‹1› declares, and ‹2› is a method added to it: write .map(v => v.‹2›(...))` |
| method after ?. | `?. calls a method or reads a field, and ‹1› is a method that isn't called: write ?.‹1›(...), or .map(v => v.‹1›)` |
| nothing to try | `? needs an Option, a Result, an error or a tuple ending in an error, not ‹1›` |
| try without a result | `? returns the failure from the function, and this function returns nothing: match on the value, or give it a default with ??` |
| try an Option | `? of an Option returns None from the function, which returns ‹1›, not an Option: match on the value, or give it a default with ??` |
| try a Result | `? returns the ‹1› from the function, which returns ‹2›: it must return a Result or an error` |
| another failure | `? would return this ‹1› from the function, which returns ‹2›: its failure is a ‹3›` |
| no Option before ?? | `cannot use ?? on ‹1› (‹2›): not an Option` |
| no default | `cannot use ‹1› (‹2›) as the default of ‹3› (‹4›): want ‹5› or ‹6›` |
| type in brackets | `Gloss writes type arguments in <>` |
| no value for a key | `‹1›: ‹2› has no zero value, so a missing key has no value; use Map(‹3›).get(‹4›)` |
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
| no such field | `‹1› has no field ‹2›` |
| field without a name | `‹1› names no field: a struct value's fields are all named (name: value) or all in the struct's order` |
| too many fields | `too many values in struct value: ‹1› has ‹2›` |
| private to its package | `‹1› is a private field of ‹2›: only package ‹3› can set it` |
| spread no struct | `cannot spread ‹1› (‹2›) in ‹3›: it isn't a struct` |
| spread, wrong type | `field ‹1› has type ‹2›, want ‹3› (set it after the spread: ‹1›: ...)` |
| spread over it | `field ‹1› has type ‹2›, want ‹3›: the spread sets it after ‹1›: (set it after the spread)` |
| no key | `‹1› cannot be a map's key: a key is compared with ==, which ‹1› does not have` |
| T as a key | `a map's key is compared with ==, which is not defined on ‹1›, which may be ‹2›: constrain it, ‹3› comparable` |
| part as a key | `a map's key is compared with ==, which is not defined on ‹1›, as ‹2› may be ‹3›: constrain it, ‹2› comparable` |
| empty map | `cannot infer type of empty map` |
| map of no type | `cannot infer type of map literal` |
| struct of no type | `cannot infer type of struct value` |
| cannot use | `cannot use ‹1› (‹2›) as ‹3› value in ‹4›` |
| cannot use, why | `cannot use ‹1› (‹2›) as ‹3› value in ‹4›: ‹5›` |
| nil as a pointer | `nil is not a pointer: a pointer that may be absent is Option<‹3›>` |
| no member holds it | `cannot use ‹1› as ‹2› value in ‹3›: none of its types can hold it` |
| own type | `cannot use ‹1› (‹2›) as ‹3› value in ‹4›: the constant has type ‹5› there` |
| generic as another | `‹1› is a generic function, and ‹2› doesn't say what ‹3› is: write its type arguments (‹1›<...>)` |
| constant as opaque | `‹1›, so the constant ‹2› can't become one here` |
| becoming opaque | `‹1›, so a ‹2› can't become one in ‹3›` |
| used as another | `‹1›, so it can't be used as ‹2› in ‹3›` |
| opaque variant | `‹1›, so its variant ‹2› can't be named here` |
| no target | `cannot assign to ‹1›` |
| no assignment | `cannot assign to ‹1›: ‹2›` |
| address of a type | `& of a type` |
| address of a function | `cannot take the address of ‹1›: it is a function, not a variable` |
| no address | `cannot take the address of ‹1›: ‹2›` |
| address in a constant | `cannot take the address of ‹1›: ‹2› is a constant, and a pointer to it could change it` |
| address of a constant | `cannot take the address of ‹1›: ‹2› is a constant: point to a variable that has its value (var v = ‹2›; then &v)` |
| method of a value | `cannot call &self method ‹1› on ‹2›: it isn't a variable` |
| method of the prelude | `cannot call &self method ‹1› on ‹2›: ‹3›` |
| method that changes | `cannot call ‹1› (an &self method) on ‹2›: ‹3›` |

{{check operands-messages}}
| Name | Text |
| --- | --- |
| only its package | `‹1› is opaque: only package ‹2› can make one` |
| only a generator | `‹1› is opaque: a generator makes one (a function returning ‹1› whose body yields)` |
| a constant | `‹1› is a constant` |
| self as it is | `receiver self is immutable: take &self to change it` |
| a parameter | `parameter ‹1› is immutable` |
| a val | `it is declared with val` |
| no reason | `it can't change` |
| after ?. | `?. gives a value, not a field to change` |
| a byte of a text | `a string's bytes don't change` |
| in a map | `‹1› is a map's value, not a variable: change a copy of it, and store that in the map` |
| a value | `‹1› is a value, not a variable` |
