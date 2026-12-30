title: Messages and words on patterns
tab: Messages on patterns
chapter: 2.15
place: 6
need: Reference, for the pages on patterns.
search: The texts of all messages that the Gloss checker gives about a match and its patterns, by the names that the pseudocode uses, and the words that the pages on patterns take from other chapters.

The pseudocode of [the pages on patterns](../patterns/match.md) names a message and does not write it out. ‹1› is the first thing that follows the name in `error` or `say`. What is put into a hole is told [with the messages on expressions](../operands/messages.md). Six names stand there and not here: "cannot use", "cannot use, why", "undefined", "no variant", "no field" and "holds no such", with "not in package" and "not pub".

A type that is given as it is, `t`, is written with the name of its package, `main.Shape`, and `local(t)` without it. A program sees no difference in the package `main` that `gloss run` builds, for the command takes `main.` out of every message.

## Messages

{{check patterns-messages}}
| Name | Text |
| --- | --- |
| not exhaustive | `match on ‹1› is not exhaustive: missing case ‹2›` |
| open enum | `match on ‹1› needs a _ arm: ‹1› is @open, and may gain variants` |
| after all | `this arm is never reached: the arm ‹1› before it matches every value` |
| again | `this arm is never reached: an arm before it matches ‹1›` |
| no condition | `non-bool ‹1› (type ‹2›) used as an arm's guard` |
| guard of a type | `an arm of match typeof(x) has no guard when x is an interface or of a type parameter: test the condition in the arm` |
| any number | `match ‹1› needs a _ arm: ‹2› has any number of types` |
| type missing | `match ‹1› is not exhaustive: missing case ‹2›` |
| one type | `typeof(‹1›): ‹2› is not a union, interface or type parameter value` |
| no type | `‹1› is not a type` |
| not one of them | `‹1› is not one of the types of ‹2›` |
| needs arguments | `‹1› needs type arguments: ‹1›<‹2›>` |
| asks the value | `‹1› is a value, and a union is asked its type first: write if v == ‹1›` |
| names in an or | `the alternatives of \| bind no names, and these bind ‹1›: write an arm for each` |
| names in a tuple | `a tuple's elements have no names: write their patterns in order` |
| another length | `‹1› is a pattern for ‹2› elements, and the value, of type ‹3›, has ‹4›` |
| no tuple | `cannot match ‹1› with a tuple pattern` |
| no list | `cannot match ‹1› with a list pattern` |
| more than one rest | `a list pattern can have only one ...` |
| type within | `‹1› is a type, which only a whole arm tests for: name the value here, and match on it` |
| type for a value | `‹1› can't match a value of type ‹2›: ‹3› is a type, and a pattern tests the value: to match on its type, write match typeof(v) { ‹3› => ... }` |
| type for an interface | `‹1› is a type, and this matches the value: to match on its type, write match typeof(v) { ‹1› => ... }` |
| variable | `‹1› can't match a value of type ‹2›: ‹3› is a variable, and a pattern tests for a constant: write a condition, x if x == ‹3›` |
| nothing to test | `‹1› can't match a value of type ‹2›: a pattern tests for a literal, a constant or an enum's variant` |
| one part | `‹1›: Some matches ‹2› with one pattern` |
| variant of opaque | `‹1›, so its variant ‹2› can't be matched here` |
| variant of a tuple | `‹1› can't match ‹2›: it is a tuple, not an enum` |
| variant of a struct | `a pattern takes apart an enum, a tuple or a list, and this is a struct, ‹1›: name the value and read its fields` |
| too many parts | `‹1› holds ‹2›, and the pattern has ‹3›` |
| both ways | `a payload is matched all in order or all by name: write ‹1›'s other fields by name too` |
| no parts | `‹1› holds no value, and the pattern names ‹2›` |
| another case | `write ‹1›, not ‹2›: a field is written as it is declared` |
| arguments behind | `‹1› has no variant ‹2›‹3›: type arguments go after the enum's name` |
| a package | `‹1› can't match a value of type ‹2›: ‹3› is a package, not its type` |
| another enum | `‹1› can't match a value of type ‹2›: it names a variant of ‹3›` |
| takes no arguments | `‹1› is not a generic type: it takes no type arguments` |
| count of arguments | `‹1› type arguments for ‹2› type parameters` |
| dot in a union | `a match on ‹1› has type arms: write ‹2›, not .‹2›` |
| value of a union | `a match on ‹1› has type arms, and ‹2› is a value: match the type, and test the value in its arm` |
| name in a union | `a match on ‹1› has type arms, and ‹2› is no type: write _ for the others (the value keeps its name)` |
| variant with parts | `‹1› is a variant with values, which a part that is a union is not tested for: name the value here, and match on it` |
| another type | `‹1› has type ‹2›, and the value matched has type ‹3›` |
| has no == | `‹1› has type ‹2›, which == does not compare: a pattern cannot test for it` |

These are parts of others, for the hole ‹5› of "cannot use, why":

{{check patterns-messages}}
| Name | Text |
| --- | --- |
| any type | `‹1› may be any type` |
| one type, why | `‹1› may be ‹2›, and ‹3›` |
| only one type | `‹1› may be ‹2›` |

## Words from elsewhere
