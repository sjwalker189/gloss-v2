title: Match and patterns
tab: Parsing match, patterns
chapter: 1.8
place: 2
need: Required.
search: How the Gloss parser reads a match: arms that are statements and arms that are values, the comma between them, the guard, and every form of pattern. With the tree of the running program's match, and how to test a parser of statements and patterns.

{{dump tree area :: MatchArm :: FatArrow +3 | VariantPat, BindPat | The first arm of `area`. `Circle(r)` looks like a call, and here it is a pattern: it takes the value apart and gives its part the name `r`.}}

`Circle(r) => 3.14 * r * r` has two halves that look like expressions. The right one is an expression. The left one is a **pattern**, which describes values and names their parts. The same characters stand for something else in each, so the [[parser]] needs two sets of procedures, and has to know where it is.

A `match` is a statement or a value. The words before it decide: at the start of a [statement](statements.md#which-statement-it-is) it is one, and where [an operand](operands.md#the-atoms) is expected it is the other. The patterns are the same in both. What follows the `=>` differs.

## The arms

```pseudo | A match. statements: whether its arms are statements.
matchExpr(statements):
    m <- mark()
    take
    with arm off, clause off:
        expr()
        need "{"
        arms(statements)
    take
    wrap(m, MatchExpr)

arms(statements):
    with args off, guard off, header off:
        while here is not "}":
            if here is ";":
                take
            else:
                matchArm(statements)
                comma()

comma():
    if here is ",":
        take
    else if here is not "}"
            and last is not "}":
        refuse

matchArm(statements):
    m <- mark()
    patterns()
    if here is "if":
        take
        with guard on: expr()
    need "=>"
    if statements and here is "{":
        block()
    else:
        with arm on:
            if statements or jumps():
                statement()
            else:
                simple(false, false)
    wrap(m, MatchArm)

jumps():
    return here is "if" or "for"
        or "return" or "break"
        or "continue" or "defer"
        or "yield" or "unsafe"
```

After an arm comes a comma. It may be left out before the `}`, and after an arm that ends with a `}`, by the same test of the last token that [statements](statements.md#blocks) use. A `;` between two arms is passed over. It does not stand for the comma: `1 => a; 2 => b` is refused at the `;`, unless the arm before it ended with a brace.

**In a statement** an arm is a block or one statement without its `;`. `1 => return, 2 => n += 1,` are two arms.

**In a value** an arm is an expression, or one of the statements in `jumps`. They leave the match, or are there for what they do: `None => return,` gives no value and needs none. An assignment is possible too, since `simple` reads it. An expression alone gets no `ExprStmt` here, and is a direct child of the arm.

The brace makes the greatest difference. `x => { a: b }` has a block in a statement, and a mistake in it. In a value it goes through `simple` to [the question](ahead.md#a-block-or-an-object) whether it is a block or an object, and is an object. So `_ => {}` gives an empty object in a value, and does nothing in a statement. `{ a }` is a block in both.

{{check exprs-arms}}
| Arm | In a statement | In a value |
|---|---|---|
| `_ => {}` | `Block` | `ObjectExpr` |
| `_ => { a }` | `Block` | `StmtExpr` |
| `_ => { f<int, string>(a) }` | `Block` | `StmtExpr` |
| `_ => { a, b }` | `refused` | `ObjectExpr` |
| `_ => { a; }` | `Block` | `StmtExpr` |
| `_ => a` | `ExprStmt` | `NameExpr` |
| `_ => f(a, b)` | `ExprStmt` | `CallExpr` |
| `_ => a = b` | `AssignStmt` | `AssignStmt` |
| `_ => return a` | `ReturnStmt` | `ReturnStmt` |
| `_ => if a { b }` | `IfStmt` | `IfStmt` |
| `_ => match a { _ => b }` | `ExprStmt` | `MatchExpr` |
| `_ => loop { a; }` | `ForStmt` | `StmtExpr` |

The arms of a match inside an arm are of the kind of the inner match. In the last line but one the inner `match` is a statement in the first column, and a value in the second, and so are its arms.

**The switches.** `arm` is on while the body is read, so that a comma ends it. A body like `f(a, b)` is no exception: `arguments` has a loop of its own for its commas, and never asks. A `match` turns `arm` off for its subject and its patterns, and each of its arms turns it on again. In its braces `args`, `guard` and `header` are off, as in [all brackets](ahead.md#six-switches). `guard` is on between `if` and `=>`. The guard has no parentheses, so nothing but the `=>` ends it, and `x if x > limit => 1` must not find an arrow function there.

## Patterns

```pseudo | A pattern, and several with a | between.
patterns():
    m <- mark()
    pattern()
    if here is "|":
        while here is "|":
            take
            pattern()
        wrap(m, OrPat)

pattern():
    m <- mark()
    if here is "." or TYPEIDENT:
        variant()
    else if here is IDENT
            and next is "." or "(":
        variant()
    else if here is '_':
        take
        wrap(m, WildcardPat)
    else if channel() or (here is IDENT
            and next is "<"):
        type()
        wrap(m, TypePat)
    else if here is IDENT:
        take
        wrap(m, BindPat)
    else if here in Value:
        take
        wrap(m, LiteralPat)
    else if here is "-":
        take
        need INT or FLOAT
        wrap(m, LiteralPat)
    else if here is "(":
        take
        patternList()
        need ")"
        wrap(m, TuplePat)
    else if here is "[":
        listPattern()
    else if here is "*" or "fn" or "?"
            or "interface" or "struct":
        type()
        wrap(m, TypePat)
    else:
        refuse
```

The first letter carries the main decision, and [the lexer](../lexer-names.md) has already made it. `Red` is a `TypeIdent`, and so a variant to compare with. `red` is an `Ident`, and gets a `BindPat`: a new name that fits every value, unless a constant is called so. In a language without this rule the parser cannot tell, and a variant that is spelled wrongly silently becomes a name that takes everything. Here `Rde` is an error, since no variant is called so.

That is a decision about the tree only. A `VariantPat` with one name may stand for a type, `Circle` in a match over `typeof(x)`, or for a constant. The [[checker]] knows which.

`_` is an `Ident` too, with a line of its own. The lexer has no kind for it.

A literal may have a minus before it, and nothing else: a pattern has no operators, and `1 + 2` is none. So `|` needs no level.

`TypePat` is for `match typeof(x)`. A type that begins with a small name and has arguments, `list<int>`, is seen by the `<`. One without, `int`, is a `BindPat` for the parser, and the checker finds out that it names a type. `type` reads a `|` as well. So `*int | string` is one `TypePat` with a union in it, while `string | *int` is an `OrPat` of two patterns. The arm takes the same values either way.

```pseudo | A variant with its fields, and the patterns between round brackets.
variant():
    m <- mark()
    if here is ".":
        take
        need Word
    else:
        take
    while here is "." and next in Word:
        take
        take
    if here is "<":
        typeArgs()
        if here is "." and next in Word:
            take
            take
    if here is "(":
        take
        patternList()
        need ")"
    wrap(m, VariantPat)

patternList():
    while here is not ")":
        m <- mark()
        if here in Word and next is ":":
            take
            take
            patterns()
            wrap(m, FieldPat)
        else:
            patterns()
        if here is not ",": break
        take
```

A variant may be written in several ways: `Circle(r)`, `.Circle(r)`, `Shape.Circle(r)`, `shapes.Shape.Circle(r)` and `Tree<int>.Leaf`. A `<` after a name is always type arguments here, with no question asked, because a pattern compares nothing. One more name may follow them, and no second. All of the path and the type arguments are in one node, as tokens and a `GenericArgList`. It has no node for its left part, as a `FieldExpr` has.

What stands between the parentheses is patterns again, so they nest: `Some(Rect(w, 0))`. `r: p` names the field that the pattern is for. In a tuple, `(a: 1, _)`, the parser takes this too, and the checker refuses it, for the parts of a tuple have no names.

```pseudo | A list pattern: [a, ...rest], [], [first, ..., last].
listPattern():
    m <- mark()
    take
    while here is not "]":
        r <- mark()
        if here is "...":
            take
            if here is IDENT: take
            wrap(r, RestPat)
        else:
            patterns()
        if here is not ",": break
        take
    need "]"
    wrap(m, ListPat)
```

`...` stands for any number of elements, and may give them a name. That there is only one in a list is a rule for the checker.

{{check exprs-patterns}}
| Pattern | Nodes, the outermost first |
|---|---|
| `Red` | `VariantPat` |
| `red` | `BindPat` |
| `_` | `WildcardPat` |
| `_.Red` | `VariantPat` |
| `-1` | `LiteralPat` |
| `1 \| 2` | `OrPat` `LiteralPat` `LiteralPat` |
| `Some(1 \| 2)` | `VariantPat` `OrPat` `LiteralPat` `LiteralPat` |
| `Click(x: 0, y)` | `VariantPat` `FieldPat` `LiteralPat` `BindPat` |
| `(a, _)` | `TuplePat` `BindPat` `WildcardPat` |
| `[a, ...rest]` | `ListPat` `BindPat` `RestPat` |
| `[...]` | `ListPat` `RestPat` |
| `list<int>` | `TypePat` `NameType` `GenericArgList` `NameType` |
| `Tree<int>.Leaf` | `VariantPat` `GenericArgList` `NameType` |
| `Tree<int>.a.Leaf` | refused |
| `chan int` | `TypePat` `ChanType` `NameType` |
| `<-chan int` | refused |
| `?int` | `TypePat` `OptionType` `NameType` |
| `*int \| string` | `TypePat` `UnionType` `PointerType` `NameType` `NameType` |
| `string \| *int` | `OrPat` `BindPat` `TypePat` `PointerType` `NameType` |
| `1 + 2` | refused |
| `-a` | refused |
| `...a` | refused |

## An example with everything

```exprs-tree | A match as a value, with a guard, two patterns in one arm, and a comma after the last. The guard is an expression between the pattern and the arrow.
match s { Circle(r) if r > 1.0 => r, Rect(w, 0.0) | Rect(0.0, w) => w, _ => 0.0, }
```

After `Circle(r)` the parser is at `if`. It turns `guard` on and calls `expr`. That reads `r > 1.0` and ends at the `=>`, which has no level. In the second arm `patterns` reads one pattern, finds a `|`, reads the other and wraps both. In the last, the comma after `0.0` is taken, and then the `}` ends the loop.

## What can be left out at first

The running program needs a `match` as the value of a function, whose arms are expressions, and `VariantPat` with `BindPat` in it. Guards, `|`, lists, tuples and `TypePat` can come later, each by itself. The arms of a `match` that is a statement should come soon after.

Of [the statements](statements.md) you need blocks, `return`, `if`, `for x in`, `val`, `var`, assignments and expressions. `yield`, `echo`, `defer`, `unsafe` and labels can wait, and so can everything of the base layer.

## Why it is made this way

**One procedure for both kinds of match.** The two share everything but the body of an arm, and have one node, `MatchExpr`. What follows the `=>` tells later stages which it was.

**The parser decides which kind it is, by the place.** So `{ a }` in an arm has one meaning, wherever the value goes later. The other way is to read arms in one manner and let the checker sort it out. Then `{}` would be an object or a block depending on types, and tools that only read the tree, such as the formatter, could not know.

**Statements that begin with an expression are read as one.** The parser could look ahead for a `=` first. That takes a search over the whole left side, for every call. To read first and wrap later costs nothing.

## Cost

Each token is taken once, and `take`, `mark` and `wrap` do a fixed amount of work for a piece. A node's children are moved once from the list of pieces into the node. So the time is in proportion to the tokens, but for [the questions that go to a closing bracket](ahead.md#what-a-look-costs). In the {{m exprs.bodies}} functions of the tree they look at {{m exprs.looked}} tokens for each 100 that are read.

The depth of the calls is that of the program's nesting: seven procedures for a pair of parentheses, `expr`, `climb`, `prefix`, `postfix`, `atom`, `parens` and `spreadable`. A parser that runs on a stack of fixed size needs a limit, and a message for it. The compiler's own runs on a stack that grows.

## How to test your own

The tests for [expressions](ahead.md#how-to-test-your-own) serve here too, with whole functions. Compare the tree of every function's block with `gloss run ./grammar -tree FILE`. The files in `compiler/tests` have most forms, and those in `docs/byexample` are short.

These are easily wrong, and files hardly show them:

- each kind of statement as an arm, with a comma after it, in a statement and in a value;
- a match in the arm of a match, and an arm after it: the outer switch must be on again;
- `break` with the name of a label, of an outer label, and of a variable, each with something after it;
- `val`, `in`, `loop`, `yield`, `echo` and `match` as names, at the start of a statement and after `for`;
- a `;` in every place where one may be left out, and two of them.

`-sentences` makes such texts from the grammar. With `-marks base` they have `select`, `go` and `goto` as well.

Then test what is refused. `$T/glossc parse FILE` prints an error with its place, or nothing. (`$T` is the directory of the tools, `pkg/tool/` and the name of the machine.) Some files with a missing `;` are taken for older Gloss, whose lines end statements. That is decided [before the parser](../lexer-after.md#files-of-older-gloss). Keep a file on one line, and it does not happen.
