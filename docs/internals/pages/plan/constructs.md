title: The constructs, one by one
tab: The constructs
search: The table of all 165 constructs of Gloss, each with an example, a pattern that finds it in a syntax tree, and whether the first or the second subset has it, and the table of the names that the compiler knows. It gives the notation of the patterns and the steps to find the constructs of a file.
chapter: L.2
place: 4
need: Required, as reference: to see what a file asks of your compiler.

{{dump tree area :: MatchArm :: VariantPat +6 | VariantPat | The first arm of `area`. The pattern of `pattern-variant` is `VariantPat`, a node of this kind. That of `pattern-name` is `BindPat`.}}

Is this file in the subset? A reader sees an enum and a match, and overlooks that the match has a condition, or that a number is an `f64` only because of what stands beside it. So the constructs are defined by the tree and not by eye. Each has a **pattern**, and a program goes through the tree of a file and says which patterns fit. All that these pages say of the subsets was found in this way.

## The patterns

A pattern asks for a node of [a kind](../ref/node-kinds.md), and may ask for its children. White space and comments are never counted as children.

{{check planforms-notation}}
| Written | It fits | Fits, for example | Does not |
| --- | --- | --- | --- |
| `IfStmt` | a node of this kind | `if a {}` | `for {}` |
| `Param("=")` | a `Param` with a child `=`, a token with exactly this text | `fn f(a: int = 1) {}` | `fn f(a: int) {}` |
| `Literal(INT)` | a `Literal` with a child of this kind of token. Kinds of tokens are in capitals | `a = 1;` | `a = 1.5;` |
| `ExtendDecl(GenericParamList)` | a node with a child node of this kind | `impl<T any> P<T> {}` | `impl P<int> {}` |
| `StructDecl(!GenericParamList)` | a node without such a child | `struct P {}` | `struct P<T any> {}` |
| `AssignStmt("=" !",")` | all that is asked, in whatever order the children stand | `a = 1;` | `a, b = 1, 2;` |
| `Arg(^":")` | the first child is this | `f(:a);` | `f(a: 1);` |
| `Block(ExprStmt."}")` | a child `ExprStmt`, and the one directly after it is a `}` | `fn f() int { 1 }` | `fn f() { g(); }` |
| `SliceExpr(2:":")` | at least two such children | `a = b[1:2:3];` | `a = b[1:2];` |
| `BreakStmt(*)` | any node as a child, but not a token | `loop { break 1; }` | `loop { break; }` |
| `*("pub")` | a node of any kind, with this child | `pub fn f() {}` | `fn f() {}` |
| `CallExpr(^NameExpr(TYPEIDENT))` | the child is asked for its children in turn | `a = P(1);` | `a = p(1);` |
| `Block > Block` | a `Block` whose parent is a `Block` | `{ f(); }` | `if a { f(); }` |
| `!ExprStmt > MatchExpr` | a `MatchExpr` whose parent is anything else | `a = match b { _ => 1 };` | `match b { _ => {} }` |
| `FieldExpr(^NameExpr(IMPORTED))` | `IMPORTED` is an `Ident` or a `TypeIdent` whose text is the name of a package here, see below | `fmt.b;` | `a.b;` |
| `ConstDecl \| VarDecl` | one of the two fits | `const A = 1;` | `fn f() {}` |

The name of a package in a file is the last part of the path in its `import`, or the name after `as`. An import that ends in `.{` and names, or in `.*`, gives none.

```pseudo | Which constructs a file has. The children of a node are its nodes and tokens in order, without white space and comments.
has <- an empty set
for each node n of the tree:
    for each construct c:
        if one of the patterns of c,
                which | separates, fits n:
            put c into has

a pattern [ [!]P > ] S fits n:
    without P: S fits n
    with P: the parent of n has the kind
        P, and S fits n
    with !P: the parent has another kind,
        or n is the root; and S fits n

K( q1 q2 ... ) fits n:
    n has the kind K, or K is *;
    and each q holds:
        x     some child is x
        2:x   at least two children are x
        ^x    there is a first child, and
              it is x
        x.y   some child is x, and the
              next one is there and is y
        !q    q does not hold

a child is x:
    x in quotes: a token with this text
    x in capitals: a token of this kind
    else: a node, and x fits it
```

There is one pass over the nodes, in any order. A construct counts once, however often it occurs. Take the patterns as they are and do not mend them by what they seem to mean: `last-value` fits every block that ends in an expression without a `;`, and so fits the body of a `main` whose last statement is a `match`, though nobody uses the value.

{{check planforms-has}}
| File or statement | Constructs |
| --- | --- |
| `struct P { x: int }` | `struct` |
| `f(1);` | `whole-number` `call` |
| `fmt.println(1);` | `whole-number` `call` `member-of-package` |
| `val a = P.new(b);` | `val` `call` `member-of-type` |
| `val a: List<int> = [];` | `type-arguments` `val` `declare-with-type` `list` |
| `val a = List<int>();` | `type-arguments` `val` `call` `construct` `type-as-value` |
| `a.b = c;` | `assign` `member` |
| `a, b = b, a;` | `assign-several` |
| `match a { Some(1) => b, _ => c }` | `last-value` `match` `pattern-any` `pattern-literal` `pattern-variant` `pattern-inside` |
| `val a = match b { x if x > 0 => x, _ => return };` | `val` `return` `whole-number` `order` `match` `match-value` `arm-condition` `arm-statement` `pattern-any` `pattern-name` |
| `if val Some(x) = f() { g(x); }` | `if` `if-pattern` `call` `pattern-name` `pattern-variant` |
| `if a { f(); } else if b { g(); }` | `if` `else-if` `call` |
| `for i, x in xs { f(i); }` | `for-in-two` `call` |
| `for x in 3 {}` | `for-in` `whole-number` |
| `rows: for { break rows; }` | `for-ever` `break` `label` |
| `a = x => x + 1;` | `assign` `whole-number` `arithmetic` `arrow-function` |
| `impl P { fn new() P { P(x: 1) } fn f(&self) {} }` | `function` `impl` `method-by-pointer` `static-function` `last-value` `whole-number` `call` `construct` `argument-named` |

Of a statement the table leaves out `import` and `function`, which only the function around it has.

## The table

*First* says who needs the construct in [the first subset](first.md): the running program, the least library, or both. *Second* says which layers of [the toolchain's source](second.md) have it: T the toolchain itself, L the libraries, R the runtime and what it stands on. An empty field means that no file has it. *Files* is the number of files that have it, of {{m plansubset.files}}, counted on {{m plansubset.date}}; it is there to show what is common and what is rare.

{{table plan-constructs}}

These kinds of nodes are in no pattern:

{{check planforms-kinds}}
| Kinds | Why not |
| --- | --- |
| `ImportPath` `ArgList` `RangeExpr` | they are in the tree wherever an import, a call or a `for` over something is |
| `Attribute` `CloseTag` `EmbeddedExpr` | they stand only in an `Element` |
| `ImportGroup` `SwitchStmt` `SwitchExpr` `CaseClause` `FallthroughStmt` `MatchesExpr` `SliceType` | older forms, which the checker refuses in every package. Only a `select`, which has a construct of its own, may have a `CaseClause` |
| `Error` | the file is wrong, and nothing is said of it |

Foreign blocks and `export fn` are in no tree. They are [taken out of the text](../ref/grammar.md#what-can-be-left-out) before it is parsed, and no file of the toolchain has them. Nor is there a construct for the forms of the lexer, such as a hexadecimal number or an escape in a string: the lexer is small, and it is best to have the whole of it from the start, but for elements.

## The names

A file also uses names that nobody declares: `int`, `len`, `Some`. [Predeclared names](../ref/predeclared.md) explains each, and [attributes and # forms](../ref/attributes.md) the words that begin with `@` and `#`. A file has a name of this table in these cases:

1. **A type**: it is the first token of a `NameType`, or the text of a `NameExpr`, as in `int(x)`. In a package below the standard library `unsafe.Pointer` counts as `rawptr`, which is the same type.
2. **A value or a variant**: the same, or it is the first token of a `VariantPat`. `None` is in this list, although it is declared nowhere: the checker knows it by its text.
3. **A function**: it is the text of a `NameExpr` that is a child of a `CallExpr`. `unsafe.slice` and its like are a `FieldExpr`, and count with a capital letter after the dot too.
4. **An attribute**: it is the name in a `DeclAttribute`.
5. **A # form**: a comment token begins with it, or, for `#embed`, a call.

A name does not count in the cases 1 to 3 if the file declares it itself, anywhere: as a function, a type, a constant, a variable, a variant, a parameter, a type parameter or a name in a pattern. Nor does it if another file of the package declares it at its top. The names of methods and fields do not matter, since they stand after a dot.

{{table plan-names}}

## How to test your own

Let your program print the constructs of the examples in the table: each example has its own construct, and the site's check holds it to that. Then take the statements of the table above, whose lists are complete. For whole files compare with the counts: over the files of the toolchain your program must find the same layers for each row.
