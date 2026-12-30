title: All tables of the running program
tab: Tables of a program
chapter: 2.18
place: 2
need: For comparison. It has no rule that is not on the pages before.
search: The complete tables that the Gloss checker leaves for the running program, 35 types, 13 uses, 9 definitions, 4 variants, 1 conversion and 2 scopes, with notes on what is surprising in them. A second program shows the tables that are empty for the first: type arguments, narrowed names and the variables that a test makes.

A line is an entry: the line and the column, the kind of the node or `token`, its text, and after the arrow what the table has. The entries are sorted by the offset where the node begins. Of two that begin at one place the longer is first. A text of more than 40 bytes is cut.

{{program The running program, for the numbers of the lines.}}

## types

{{dump info types in running/main.gl | Constant untyped float, PkgMode invalid type, NoValue invalid type | All 35 entries.}}

- **Lines 4 to 9** have the types as they are written. That `Circle` has a field `r` is not in a table. It is in the type `Shape`.
- **`3.14` is `untyped float`** although it is multiplied by an `f64`, and so are the arguments `1.0` and `3.0`. None of them has a conversion, for each comes to a place with the type `f64`. `0.0` is shown as `0`: the entry has the value and not the text.
- **`match` has the type `f64`** and the mode `Value`, for it is the result of `area`. Its arms have no entry.
- **`Shape.Circle` is a function** from its fields to `Shape`, and `Shape` before the dot a type. The call has the type `Shape`.
- **The list** is a `List<Shape>`. The loop has no entry, and neither has the `s` that it declares.
- **`fmt.println(...)` has the mode `NoValue`** and therefore no type, and `fmt` no type either.
- The statement `total += area(s)` has no entry, for it is no expression. Its two sides have one.

## uses and defs

{{dump info uses in running/main.gl | fn println: fn(a: ...any) of gloss/std/fmt | All 13 entries. The place after `at` is that of the declaration.}}

{{dump info defs in running/main.gl | var s: Shape at 18:6 | All 9 entries.}}

`s` is declared twice, on line 9 and on line 18, and both are of the type `Shape`. Only the object says which one is meant on line 19. The parameter has no `at`: the record of a parameter has no place. What is a `var` and what a `val` is on record too, and `r`, `w` and `h` from the patterns are vals. The variable of a loop is a `var`.

The fields `r`, `w` and `h` on lines 4 and 5 and the variants `Circle` and `Rect` have no entry in `defs`, and `Circle` in `Shape.Circle` has none in `uses`.

## variants, implicit and scopes

{{dump info variants in running/main.gl | Shape 0 | The two patterns, and the two calls that make a shape.}}

{{dump info implicit in running/main.gl | ToInterface string to any | The one conversion. `println` takes values of the type `any`.}}

The `${total}` in the template is an `f64` that becomes a text. That is no conversion to a type of a place, and so there is no entry. The stage that writes the template [[looks at the type => 3.5]].

{{dump info scopes in running/main.gl | total | The names in the scopes of the two bodies. Those of arms and loops have scopes of their own, which are not kept.}}

The other seven tables are empty: `instances`, `implicits`, `narrowed`, `extSels`, `defaultBodies`, `defaultStubs` and `predeclared`.

## A program for four other tables

{{code docs/internals/running/methodsinfo.gl text}}

{{code docs/internals/running/methodsinfo.gl after}}

{{code docs/internals/running/methodsinfo.gl first}}

{{code docs/internals/running/methodsinfo.gl main}}

{{dump info instances in running/methodsinfo.gl | first<string> -> string | The type arguments. `pick([], "none")` is no call of a generic function, since `pick` is a value whose type is known.}}

{{dump info implicit in running/methodsinfo.gl | FromUntyped, ToCollection | The conversions. The 2 becomes a value of the union, and `[5, 6]` is used as the prelude's list, for its method `map`.}}

In `text(2)` there are two conversions, one inside the other: that of the 2, at the literal, and that of the result, at the call. In the line `ToCollection` both types are printed alike. The first is the kind `Slice`, and the second the prelude's type `List<T>` with `int` for `T`.

{{dump info implicits in running/methodsinfo.gl | val v: string | The variable that `if v is string` makes for its block.}}

{{dump info uses in running/methodsinfo.gl :: 6:5 :: 6:26 | val v: string | The `v` before `is` is the parameter, and the one in the block is the new variable.}}

{{dump info narrowed in running/methodsinfo.gl | n.next | In the block after the test `n.next` is a pointer.}}

{{dump info types in running/methodsinfo.gl :: 11:5 FieldExpr :: 11:22 FieldExpr n.next -> | Option<*Node>, Variable *Node | The same path before the test, and after it.}}

For the tables of static functions, extension methods and defaults see [the page on hidden names](hidden.md), [the one on extension methods](extension.md#traced) and [the one on defaults](defaults.md#what-impl-i-for-t-adds).
