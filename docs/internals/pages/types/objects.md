title: What a name stands for
tab: Objects and packages
chapter: 2.2
place: 1
need: Required. Which fields only serve messages is said in the text.
search: The records that the Gloss checker keeps for what a program declares, called objects. The page gives the seven kinds with all their fields, which declaration makes which, what is pub, how a position is counted, and the record of a package with its side tables.

{{dump scopes main | total, area, Shape | The names that `main` of the running program can use without a dot, from the inside outwards. (`s` is missing, for only the loop knows it.) Of the prelude and the universe a few are shown. Each line is a name and what it stands for.}}

In `total += area(s)` stand three names. `total` is a variable, `area` a function and `s` a variable again. In `s: Shape` the name is a type, and in `fmt.println` the first name is a package. Before the checker can say what `area(s)` is, it has to know which declaration the word `area` means, and what that declared.

What a name stands for is an **[[object]]**. This page is about the records for them. [The next one](scopes.md) is about the tables in which they are looked up, and [the one after it](finding.md) about which declaration a name means.

## The records

{{check types-records compiler/lib/types/objects.gl,compiler/lib/types/subst.gl objName}}
| Object | Its fields | What it is |
| --- | --- | --- |
| `Var` | `name: string`, `typ: Type`, `pkg: ?*Package`, `pos: Pos`, `pub_: bool`, `isField: bool`, `isVal: bool`, `copyOf: ?*Var`, `fixed: bool`, `embedded: bool`, `hasDefault: bool`, `zeroDefault: bool`, `defaultOf: string`, `defaultPkg: ?*Package`, `defaultValue: ?constant.Value`, `foundBy: ?*Var`, `tag: string` | a variable, a parameter, a result, a field of a struct or of a variant, and `self` |
| `Const` | `name: string`, `typ: Type`, `pkg: ?*Package`, `pos: Pos`, `value: constant.Value`, `pub_: bool` | a constant whose value the compiler knows |
| `Func` | `name: string`, `sig: *Signature`, `pkg: ?*Package`, `pos: Pos`, `pub_: bool`, `mut_: bool`, `goName: string` | a function or a method |
| `OverloadSet` | `name: string`, `funcs: List<*Func>`, `pkg: ?*Package`, `pos: Pos`, `pub_: bool` | several functions with one name, `fn area = { areaOfCircle, areaOfRect }` |
| `TypeName` | `name: string`, `typ: ?Type`, `pkg: ?*Package`, `pos: Pos`, `pub_: bool`, `defaultVariant: int` | the name of a type, of an alias or of a type parameter |
| `PkgName` | `name: string`, `imported: *Package`, `pos: Pos`, `used: bool` | the name that an import gives a package |
| `Builtin` | `name: string`, `pkg: ?*Package` | a [function of the language](../ref/predeclared.md#the-functions) such as `len` |

Every object answers five questions: its name, its type, its package, its position, and whether it is `pub`. For a `Func` the type is the signature. A `PkgName`, a `Builtin` and an `OverloadSet` have no type and answer `Invalid`, for none of them is a value. `Builtin` says that it is `pub`, and `PkgName` that it is not and that it has no package.

The fields that need a word:

| Field | Meaning |
| --- | --- |
| `pkg` | the package that declares the object. Nothing for what the language declares |
| `isVal` | declared with `val`, or by a pattern: it cannot be assigned to. A parameter cannot either, but has no mark. The checker keeps a set of them |
| `copyOf` | for the variable that stands for `x` where a test has shown which member `x` holds, as in `if x is int { … }`: the variable `x`. It is [a copy, and nothing may be written to it](../operands/changing.md#a-copy-that-a-test-has-made) |
| `fixed` | a constant of a package whose value is worked out when the program starts, such as `const NotFound = errors.new("not found")`. To the rest of the compiler it is a variable that nobody may change |
| `embedded` | a field without a name, which only packages translated from Go have. Its name is that of its type |
| `hasDefault` | a parameter or a field with a default value, so that a call or a construction may leave it out |
| `zeroDefault` | a parameter whose default is `T()`, the zero value of a type parameter, or a field of a variant, which is zero if it is left out: the type has to have a zero value then |
| `defaultOf`, `defaultPkg` | for a parameter with a default in a method of an interface, and in the method that a type got from there: [the name](../ref/carriers.md) under which the interface's package keeps the default, and that package. Otherwise empty |
| `foundBy` | for the `v` of `val v, ok = x.(T)`, if `T` has no zero value: the variable `ok`. `v` may be read only where that is known to be true |
| `defaultValue` | that value, if it is a constant |
| `tag` | the text after a field, for `std.reflect`, and in front of it sometimes [a word of the compiler's own](../ref/carriers.md#names-in-tags) |
| `mut_` | the method takes `&self` |
| `goName` | of a function from another package: the name that the [[export data]] has. It is empty for one that is declared here |
| `defaultVariant` | of an enum with a `@default` variant: the number of this variant, counted from 1. 0 if there is none |
| `used` | that the program uses the name. The checker does not mind an import without a use, but the editor shows it |

The object is known by its address. Two variables named `x` are two records, and whoever wants to know whether two names mean one variable compares the records. For this reason an object must not be copied. The fields of an instance are new records, though: `first` of `Pair<int, string>` is another `Var` than `first` of `Pair`, with another type. There the name and the place in the struct tell which field it is.

## Which declaration makes what

| Declaration | Objects |
| --- | --- |
| `struct`, `enum`, `interface`, `type` | a `TypeName`, whose `typ` is a [`Named` or an `Alias`](named.md) |
| `fn` | a `Func`. `fn init` makes one that gets no entry anywhere, so a package can have several |
| `fn area = { ... }` | an `OverloadSet` |
| a method in an `impl` block | a `Func` in the `methods` of the type |
| `const` in a package | a `Const`, or a `Var` with `fixed` and `isVal` if the value [[cannot be worked out by the compiler => 2.9]] |
| `var` in a package | a `Var` |
| `var` in a function | a `Var` |
| `val` in a function | a `Var` with `isVal`. If the value is a constant and the type a basic one or made from one, a `Const`, unless something takes the address of the name: `&n`, or a call of a method with `&self` |
| a name in a pattern | a `Var` with `isVal` |
| the names of a `for x in xs` | a `Var` without `isVal` |
| a parameter, a result with a name, `self` | a `Var` |
| a type parameter | a `TypeName`, whose `typ` is a `TypeParam` |
| an import | a `PkgName`, and for `.{A, B}` and `.*` besides it the objects of the other package themselves |

At first a package's objects are nearly empty. The checker enters all of them before it looks into any declaration, so that functions can call each other and types can mention each other in any order. A `Func` gets its signature later, and a variable without a written type has the type `Invalid` until its value has been looked at. The chapter on [[declarations => 2.7]] has the order.

`Invalid` has two meanings here, "not looked at yet" and "wrong", and they must be kept apart. If the checker meets a variable of the package that has the type `Invalid`, it works out its value first. A parameter of the type `Invalid` is wrong, and stays so, even if the package has a variable of the same name. So ask whether the `Var` is the one that stands in the package's scope under its name, and not only whether the package has such a name:

{{check diagnostics}}
| Program | What the compiler says |
| --- | --- |
| `fn f(b: Missing) { val s: string = b; _ = s; } var b = 1;` | `undefined: Missing` |

### What is pub

`pub` before a declaration sets `pub_`. Some objects have it from elsewhere. The fields of an enum's variants that have names are `pub` if the enum is. A method of a declared interface is `pub` if the interface is, and one of an interface without a name always. The names of the universe all are.

Nothing in these records forbids a use. The stage that finds `kit.area` asks `isPub` and compares the package of the object with its own.

### Hidden functions

A function in an `impl` block that has no `self`, such as `User.new`, is not a method. The checker declares a function of the package for it with a name that no program can write, `GlossStatic_User_new`. For a method that is added to a type of another package, and for the default method of an interface, it does the same. [Page R.8](../ref/carriers.md) has these names. They stand in the table of the package beside the names of the program, and whoever lists the names of a package has to leave them out.

## Positions

A `Pos` is the name of a file, a line and a column. The first line is 1, and the first column is 1. A line begins after each byte `\n`, and nothing else ends one: a `\r` counts as a byte of its line. A column counts bytes, not characters: after an `é` it is one higher than an editor may show. An object of the language and one that was read without a position have an empty file name.

The checker works with offsets into the text and turns one into a line only for a message or an object. It has a list of the offsets at which the lines of a file begin, and finds the last that is not greater than the offset, by halving. The column is the difference plus 1.

The parameters of a function, `self` and the results have no position in their records, although they have a place in the text. The table of [definitions](finding.md#what-is-written-down) has the token for those of declared functions. For those of an arrow function there is nothing.

## Packages

A package is no object, for the name in a program is the import's. Two files can import one package under two names. The first five fields are all that part 2 needs. The others are for the [[export data]], and can wait until [[the importer => 3.4]].

{{check fields compiler/lib/types/objects.gl Package}}
| Field | Meaning |
| --- | --- |
| `path` | the [[import path]], by which the compiler tells packages apart |
| `name` | the last part, by which messages call it |
| `scope` | the [table](scopes.md) of its objects |
| `imports` | the packages that it imports, each once, in the order in which they are met |
| `gloss` | whether its names are written in Gloss's way. It is not set for `unsafe`, nor for a package of the [[base layer]] that is read as an import |
| `private` | names that begin with a capital letter and are not `pub` |
| `shown` | names that are `pub` and begin with neither a small nor a capital letter of ASCII, such as `_id` |
| `small` | the objects read whose name in the export data has no capital letter. The scope has an object under its small form too, and `heap` could be the constant `Heap` there |
| `privateMembers` | names that begin with a capital letter and are not `pub`, of fields and methods |
| `fixedVars` | constants whose value is worked out at the start |
| `declaredFns` | how a `pub` function is written, where the export data does not say it |
| `declaredMembers` | the same for methods |
| `declaredFields` | the same for fields |
| `declaredFieldNames` | the names of those fields in the export data |
| `open` | the types marked `@open`, which may gain fields or variants in a later version |
| `opaque` | the opaque types, whose values only this package makes |
| `cores` | of a package that was read, the types that are declared from the prelude's `Option` or `Result`, with that name |
| `deprecated` | for each name marked `@deprecated` what to use in its place |

The name of a package that is checked from its source comes from the first of these that is there: the `package` clause of a file, in the order of the files; `main`, if a file declares a function `main`; the last part of the path, with `_` in place of `-`.

The fields from `private` on are side tables, and there are two sorts.

- `open`, `opaque`, `cores` and `deprecated` hold what a declaration says about itself and the records have no field for. They are filled when the package is checked, and when it is read as an import.
- The others exist because the [[export data]] marks what is `pub` by a capital letter and so spells many names in another way than the program. They are filled only for a package that is read as an import, and serve to undo that. The chapter on [[the importer => 3.4]] has the rules, and how the keys of these tables are written. If the format of your export data has a field for `pub`, you need none of them.

## What to leave out at first

`PkgName.used` is for the editor. `goName` and the tables of names are for the export data in its present form. `tag` and `deprecated` change nothing in a program that is right and does not use `std.reflect`. No package of the library or of the compiler declares an `OverloadSet`.
