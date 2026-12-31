title: What is said about a wrong declaration
tab: Messages of declarations
chapter: R.5
place: 4
need: Required, as reference. The wording is yours to choose, unless you compare your messages with the compiler's.
search: The table of the messages that the Gloss checker gives for a wrong import, a wrong type or a wrong declaration. Each has a short name, which the steps of the pages on declarations use, its wording, and a file that brings it.

The steps of [chapter 2.7](../resolve/order.md) and [chapter 2.8](../resolve/circles.md) say things such as "say `notGeneric` at the last name". The word stands for a row of these tables, and the wording is here. What stands in capitals is filled in. A file is a sample: the compiler says just this about it, and nothing else that these two chapters have.

[The list of all messages](diagnostics.md) has them too, with those of every other step. Where a message stands is told by the steps, and [the page on declarations](../resolve/heads.md) says what "at a method" means.

## What is filled in

| In a message | Which text it is |
| --- | --- |
| a type | [[the text of a type => 2.1]]. In the samples the package has the name `kit`, so its type `A` is `kit.A` |
| `TYPE` in `fieldCase`, `twoMethods`, `methodCase`, `memberCase`, `twoStatics` and `methodAndStatic` | the bare name, `A`: the type is one of this package, as it is declared |
| `TYPE` in `cannotExtend` | the bare name, `I`, for an interface of this package. In every other case the type's text: `any`, `text.Reader` |
| `TYPE` in `constantType`, `TYPE` and `OTHER` in `argumentOther` | the type as it is written, perhaps the name of an alias, `kit.Size` |
| `TYPE` in `argumentKind` | `int` or `bool`, also if an alias is written |
| `NAME` in the messages about a type's name | the last word as the program has it, `box` for a struct `Box`, and `now` for `time.now` |
| `NAME` and `OTHER` of two declarations | the new one, and the one that was there |
| `TEXT`, and `TYPE`, `KEY`, `VALUE` and `LENGTH` in `lengthOfList` and the older forms | the source, as it is written: `Array<Missing, _>` also where there is no `Missing` |
| `PLACE` | the file's name without its directory, the line and the column of the older declaration |

## Imports

{{check resolvepage-messages}}
| Name | Message | A file that brings it |
| --- | --- | --- |
| `noPackage` | `could not import PATH: REASON` | `import std.nope;` |
| `libraryOnly` | `package PATH is internal to the standard library: use std.text` | `import std.strings;` |
| `boundTwice` | `NAME imported twice: PATH has the last segment of another import; give one of them as name` | `import std.math as x; import std.text as x;` |
| `nameTaken` | `NAME imported twice` | `import std.math.{max}; import std.text as max;` |
| `listedTwice` | `NAME imported twice: leave it out here, and write PACKAGE.NAME` | `import std.math.{max}; import std.slices.{max};` |
| `noSuch` | `PATH has no NAME` | `import std.math.{Nope};` |
| `privateName` | `NAME is not pub in PATH` | `import std.json.{Parser};` |
| `toolchainName` | `NAME is not for programs: a name that starts with Gloss_ is the toolchain's own` | `import std.prelude.{Gloss_str};` |
| `spelled` | `write PACKAGE.NAME, not PACKAGE.WRITTEN` | `import std.math.{pi};` |
| `hidesOwn` | `NAME is the name of a declaration of this package, which the import hides: write import PATH as another name` | `import std.math; fn math() {}` |
| `hidesOwnName` | `NAME is the name of a declaration of this package, which the import hides: leave it out here, and write PACKAGE.NAME` | `import std.math.{max}; fn max() {}` |
| `ofTwo` | `NAME is exported by both FIRST and SECOND: import it by name, as in import a.b.{NAME}` | `import std.json.*; import std.toml.*; fn f(x: Value) {}` |

The reason after `noPackage` is the importer's, such as `can't find export data for "gloss/std/nope"`. For a path without `std` it is: `NAME is not the project's own name, the owner of one of its dependencies, or a directory of the project (a standard package is std.NAME)`. A user of `gloss build` sees neither, because [the build has refused the import](../resolve/paths.md#what-is-refused) before.

## Names of a package

{{check resolvepage-messages}}
| Name | Message | A file that brings it |
| --- | --- | --- |
| `declaredTwice` | `NAME redeclared in this package (other declaration at PLACE)` | `struct A {} fn A() {}` |
| `initVariable` | `init is what the functions are named that run when the program starts, and no variable: give this another name` | `var init = 1;` |
| `twoCases` | `NAME and OTHER differ only in the case of the first letter, and SMALL is pub: name one of them otherwise (other declaration at PLACE)` | `pub fn div() {} fn Div() {}` |
| `oneSymbol` | `OTHER and NAME would be linked under one name, TYPE_: beside the type TYPE, pub fn NAME has that one (declared at PLACE): name one of them otherwise` | `struct Size {} pub fn size() {} pub fn size_() {}` |
| `capitalize` | `name the pub WHAT BETTER: constants and package variables start with a capital letter` | `pub const max = 1;` |
| `reserved` | `WORD is a reserved word, and names a function only after a dot, in another package: make the function pub, or give it another name` | `fn if() {}` |
| `notOfPackage` | `NAME is not a function of this package` | `fn f() {} fn g = { f, h };` |

## Types

{{check resolvepage-messages}}
| Name | Message | A file that brings it |
| --- | --- | --- |
| `undefined` | `undefined: NAME` | `fn f(a: b.C) {}` |
| `otherCase` | `write NAME, not WRITTEN: a name is written as it is declared` | `struct Shape {} fn f(s: shape) {}` |
| `notPubIn` | `NAME is not pub in package PACKAGE` | `import std.json; fn f(a: json.Parser) {}` |
| `notType` | `TEXT is not a type` | `fn f(a: f) {}` |
| `needsUnsafe` | `rawptr needs import std.unsafe in its file` | `fn f(a: rawptr) {}` |
| `withheldName` | `Gloss has no WHAT` | `fn f(a: uintptr) {}` |
| `notGeneric` | `NAME is not a generic type: it takes no type arguments` | `fn f(a: int<string>) {}` |
| `constraintUsed` | `TEXT is a constraint, and no value's type: it says what a type parameter may stand for, <T TEXT>` | `fn f(a: ~int) {}` |
| `needsArguments` | `NAME needs type arguments: FORM` | `struct Box<T> { x: T } fn f(a: Box) {}` |
| `wrongCount` | `NAME takes COUNT type arguments, not GIVEN` | `struct Box<A, B> {} fn f(a: Box<int>) {}` |
| `wrongCount`, for one | `NAME takes 1 type argument, not GIVEN` | `struct Box<T> { x: T } fn f(a: Box<int, int>) {}` |
| `collectionCount` | `NAME takes COUNT arguments, not GIVEN: FORM` | `fn f(a: Map<int>) {}` |
| `isConstant` | `NAME is a constant parameter, not a type` | `struct Vec<N const int> { x: N }` |
| `aliasOfItself` | `NAME is an alias, and a constraint of its own parameters can't name it: declare a type, type NAME<...> T, without the =` | `interface I<T> {} type A<T I<A<T>>> = T;` |
| `lengthNumber` | `array length TEXT is not a constant integer` | `fn f(a: Array<int, 1.5>) {}` |
| `lengthNegative` | `array length TEXT is negative` | `fn f(a: Array<int, -1>) {}` |
| `lengthBool` | `array length NAME is a bool: a length is an int` | `struct A<B const bool> { x: Array<int, B> }` |
| `lengthOfList` | `Array<TYPE, _> takes its length from the list it converts, Array<TYPE, _>([...]): a type written anywhere else says its length` | `fn f(a: Array<int, _>) {}` |
| `argumentKind` | `TEXT is not a constant TYPE, which NAME is` | `struct A<N const int> {} fn f(a: A<true>) {}` |
| `argumentNegative` | `TEXT is negative: a constant int parameter is 0 or more` | `struct A<N const int> {} const K = -1; fn f(a: A<K>) {}` |
| `argumentOther` | `NAME is TYPE, and PARAMETER is OTHER` | `struct A<N const int> {} struct C<B const bool> { a: A<B> }` |
| `nilConstraint` | `a constraint with ~ lists types, and nil is none: take out nil` | `fn f<T ~int \| nil>(a: T) {}` |
| `onlyNil` | `a union of nil alone holds nothing: name a type` | `type A = nil \| nil;` |
| `noDefault` | `only the parameters of a declared function can have default values` | `fn f(g: fn(a: int = 1)) {}` |
| `noBody` | `only a declared interface's methods can have default bodies` | `fn f(a: interface { g() {} }) {}` |
| `noChannel` | `Gloss has no channel types: use sync.Channel<T>` | `fn f(a: chan int) {}` |

`WHAT` after `Gloss has no` is `uintptr`; `complex numbers` for `complex`, `complex64`, `complex128`, `real` and `imag`; and for `new` it is `new: use &T(...) for a pointer to a new value`. `FORM` is the name with its parameters: `Box<T>` for a declared type, and `List<T>`, `Map<K, V>` or `Array<T, N>`. Only `wrongCount` has a form for one: `collectionCount` says `List takes 1 arguments`.

## Declarations

`WHAT` in `needsType` is `parameter`, `result` or, in a variant, `field`.

{{check resolvepage-messages}}
| Name | Message | A file that brings it |
| --- | --- | --- |
| `needsType` | `WHAT NAME needs a type: NAME: T` | `fn f(a: int, b) {}` |
| `needsDefault` | `parameter NAME needs a default value: it follows a parameter with one` | `fn f(a: int = 1, b: int) {}` |
| `sameTypeParameter` | `duplicate type parameter NAME` | `fn f<T, T>(a: T) {}` |
| `listsItself` | `NAME's constraint lists NAME: a constraint says which types a parameter may be, and a parameter is none yet` | `fn f<T int \| T>(a: T) {}` |
| `parameterOfType` | `parameter NAME has the name of a type parameter of the function: give one of them another` | `fn f<T>(T: int) {}` |
| `sameResult` | `result NAME has the name of a parameter: give one of them another` | `fn f(a: int) (a: int) { 1 }` |
| `sameResult`, for two results | `result NAME has the name of another result: give one of them another` | `fn f() (a: int, a: int) { panic("") }` |
| `sameParameter` | `duplicate parameter NAME` | `fn f(a: int, a: int) {}` |
| `afterRest` | `only the last parameter takes any number of arguments: a parameter after a ...T has nothing left to take` | `fn f(a: ...int, b: int) {}` |
| `constraintParameter` | `NAME is a type parameter, and can't be a constraint: write the constraint it has` | `fn f<T U, U any>(a: T) {}` |
| `constantType` | `a constant parameter is an int or a bool, not TYPE` | `struct A<N const string> {}` |
| `sameField` | `duplicate field NAME` | `struct A { x: int, x: int }` |
| `sameField`, in a variant | `duplicate field NAME` | `enum E { A(x: int, x: int) }` |
| `fieldCase` | `TYPE's fields NAME and OTHER differ only in the case of the first letter, and SMALL is pub: name one of them otherwise` | `struct A { X: int, pub x: int }` |
| `sameVariant` | `duplicate variant NAME` | `enum E { A, A }` |
| `defaultPayload` | `the default variant NAME has a payload: @default goes on a variant without one` | `enum E { @default A(int) }` |
| `twoDefaults` | `NAME and OTHER are both @default: an enum has one default variant` | `enum E { @default A, @default B }` |
| `sameMethod` | `duplicate method NAME` | `interface I { f(); f(); }` |
| `methodGeneric` | `an interface's method has no type parameters of its own: give them to the interface (interface NAME<PARAMETER>), or write METHOD as a function` | `interface I { fn f<T any>(self, x: T); }` |
| `fieldAndMethod` | `TYPE has a field and a method named NAME: name one of them otherwise` | `struct A { f: int } impl A { fn f(self) {} }` |
| `twoMethods` | `TYPE has two methods named NAME` | `struct A {} impl A { fn f(self) {} fn f(self) {} }` |
| `methodCase` | `TYPE's methods NAME and OTHER differ only in the case of the first letter, and SMALL is pub: name one of them otherwise` | `struct A {} impl A { pub fn f(self) {} fn F(self) {} }` |
| `memberCase` | `TYPE's field FIELD and method NAME differ only in the case of the first letter, and SMALL is pub: name one of them otherwise` | `struct A { pub f: int } impl A { fn F(self) {} }` |
| `twoStatics` | `TYPE has two static functions named NAME` | `struct A {} impl A { fn f() {} fn f() {} }` |
| `methodAndStatic` | `TYPE has a method and a static function named NAME` | `struct A {} impl A { fn f(self) {} fn f() {} }` |
| `cannotExtend` | `cannot extend TYPE: an interface's methods are declared in it` | `interface I {} impl I { fn f(self) {} }` |
| `needsSelf` | `NAME needs a self or &self parameter: only a type of this package, as it is declared, can have static functions` | `impl int { fn f() {} }` |
| `notInterface` | `TYPE is not an interface` | `struct A {} impl int for A {}` |
| `notOurs` | `only extend of a type of this package, as it is declared, can declare the interfaces it implements` | `interface I {} impl I for int {}` |

## Types made of themselves

These belong to [chapter 2.8](../resolve/circles.md).

{{check resolvepage-messages}}
| Name | Message | A file that brings it |
| --- | --- | --- |
| `endlessAlias` | `invalid recursive type NAME: an alias can't be made of itself (a struct or an enum can hold its own type behind a pointer, a list or an option)` | `type A = List<A>;` |
| `endlessType` | `invalid recursive type NAME` | `struct A { a: A }` |
| `endlessFirst` | `invalid recursive type NAME: its first variant, VARIANT, holds a NAME, so its zero value would never end; put a variant without one first` | `enum E { A(E), B }` |
| `growing` | `instances without end: NAME is TYPE here, which needs one for a larger type in turn, and so on` | `struct A<T> { next: ?*A<List<T>> }` |

## Older forms

A program that still has a form of older Gloss gets one of these. A first version can leave them out, and then says `undefined` or a syntax error.

{{check resolvepage-messages}}
| Name | Message | A file that brings it |
| --- | --- | --- |
| `oldMap` | `write Map<KEY, VALUE>, not map<KEY, VALUE>` | `fn f(a: map<int, int>) {}` |
| `oldList` | `write List<TYPE>, not []TYPE` | `fn f(a: []int) {}` |
| `oldArray` | `write Array<TYPE, LENGTH>, not [LENGTH]TYPE` | `fn f(a: [3]int) {}` |
| `oldArray`, without a length | `write Array<TYPE, _>, not [...]TYPE` | `fn f(a: [...]int) {}` |
| `noEmbedding` | `Gloss has no struct embedding: name the field` | `struct A { x: int } struct B { A }` |
| `oldPointer` | `Gloss writes unsafe.Pointer as rawptr` | `import std.unsafe; fn f(a: unsafe.Pointer) {}` |
| `oldSeq` | `undefined: NAME: the iterator type is the prelude's Iterator<T>` | `fn f(a: Seq<int>) {}` |

## Said by other steps

Of a head the compiler says a few things more, and they belong to other chapters: that `init` has parameters or a result and that a `...` parameter has a default value to [[the bodies => 2.13]], that a type is too large to [[layouts => 3.2]], that a key cannot be compared and that an argument does not satisfy its constraint to [[type sets => 2.5]], and that an extension method has the name of a method that the type has to [[2.17]].
