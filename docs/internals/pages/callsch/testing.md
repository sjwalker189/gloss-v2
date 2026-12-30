title: How to test your checker of calls
tab: Testing calls
chapter: 2.12
place: 4
need: Required for whoever compares a rebuild with the compiler.
search: How to test your own checker of Gloss calls, construction, conversions, builtins, inference and pipelines: what to compare with the compiler's record of types and instances, and which programs find most mistakes.

The compiler gives the same answers as the pseudocode of these two chapters: the site's check compares them on real packages and on calls made at random, and finds no difference. This page tells how to do the same with a checker of your own.

## How to test your own

Compare three things with [the record of the compiler](../operands/messages.md#how-to-test-your-own): the operand of each node, the conversions, and the table `Info.instances`, which has the type arguments by the node of the call. The types of all nodes for the running program:

{{dump types :: 129     match s :: 184     w * h +2 | r * r | The calls of `main` are in the same list. An instance shows in the type of a call.}}

Six sorts of input find most mistakes:

1. **Real packages.** Everything is right in them, and nearly every call of a method is generic. A wrong type argument shows at once, as the type of the call.
2. **Each function with each form of arguments**: in order, by name, with a spread tuple, a spread list, the results of a call, with one too many and one too few. A function with defaults, one with a variadic parameter and one with type parameters each need all of them.
3. **Two candidates for each type parameter**, in both orders: `most(1, w)` and `most(w, 1)`, a literal and an expected type, an arrow function before and after the argument that it needs. With one candidate the order cannot be wrong.
4. **Each builtin and each conversion with a value of every type**, a type parameter with two types among them, and constants at the end of each range.
5. **Calls inside calls**, with a mistake in the inner one. The outer one must not add a message about it, unless a type argument is missing for that reason.
6. **Each pipeline beside the call that it stands for**, with a value on the left that needs no expected type. Both are right or both are wrong, and the type is the same.

The site's check does this. It runs the pseudocode on eleven packages of the tree and on 24,000 calls that are made at random, half of them from arguments that fit, and compares operands, constants, conversions, type arguments and messages with the compiler's. It also gives 6,000 pipelines the type that the compiler gives the same calls written out. Not compared are the statements around the calls, and the bodies of arrow functions are looked at with the types that the pseudocode has found.

A second thing to test is what comes after the checker. A program that it takes and that the later stages cannot write is a mistake of one of them. Make calls at random, throw away those with messages, and compile the rest. Good places to look are what has no expression of its own, such as the results of `f(g())` or the elements of `...t`, for a conversion cannot be noted at them, and values that nobody uses.
