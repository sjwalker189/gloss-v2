title: Statements and blocks
tab: Parsing statements
chapter: 1.8
place: 1
need: Required. The four forms of the base layer are needed only to compile the runtime as it is written.
search: How the Gloss parser reads statements: where a semicolon may be left out, how the first token chooses the form, how assignments and declarations are told from expressions, the heads of if and for, break with a label or a value, and the forms of the base layer. With pseudocode that the site's check runs.

{{dump tree main :: ForStmt :: Block +4 | RangeExpr, In | The loop of the running program, up to the first statement in it. The head is a `DeclareStmt`, as if it were `val s = ...`, with `in` in place of the `=`.}}

A block is a row of statements. For most of them the first token says what comes: `for`, `return`, `defer`. But `total += area(s)` starts with a name, like a call or a value does, and only the `+=` in the middle shows what it is. And the last expression of a block may be the block's value, which nothing marks at all.

[An expression](operators.md) is read by the procedures of the last three pages. This page has the statements and the blocks around them, and [the next](match.md) the arms and patterns of a `match`. [How to read the pseudocode](operators.md#how-to-read-the-pseudocode) is said there.

## Blocks

```pseudo | A block, and the statements in it.
block():
    m <- mark()
    need "{"
    with args off, guard off, header off:
        with arm off, clause off:
            statements()
    need "}"
    wrap(m, Block)

statements():
    while not ends():
        if here is ";":
            take
        else:
            if strayFn(): refuse
            statement()
            if here is not ";"
                    and not ends()
                    and last is not "}":
                refuse

ends():
    return here is "}" or EOF
        or nextClause()

strayFn():
    return body is on
        and here is "fn" or "pub"
        and atMargin(here)
```

The rule for the semicolon stands in the middle of `statements`. After a statement one of three things has to be true:

1. A `;` follows. The next turn of the loop takes it, into the block and not into the statement.
2. The block ends. The last statement may do without its `;`.
3. The last token read was a `}`.

The third looks at the token and not at the kind of the statement. So `if a { b(); } c();` is right, and so is `x = {a: 1} c();`, where the brace ends an object. The parser has forgotten by then what the brace belonged to, and it is not worth remembering: the mistake it lets through does no harm. A `;` alone is allowed anywhere, and makes no node.

**The value of a block.** If the last statement is an expression without a `;`, it is what the block is worth. `{ val a = f(); a + 1 }` has the value `a + 1`. With `{ f(); }` there is none. The parser makes no difference in the tree. Both have an `ExprStmt`, and in the second a `;` follows it. Whoever needs to know looks whether the last thing in the block before the `}` is a statement or a `;`.

`atMargin(i)` says that the token at i is the first in the file or stands directly after a line feed. No statement in a function starts in the first column, by the habits of all formatters. So a `fn` or `pub` there means that a `}` is missing above. Without this test the parser would read all functions that follow as parts of this one, and report the missing brace at the end of the file. The rule refuses a function literal that somebody writes in the first column. A formatter would have moved it.

The [[switch => parser switch]] `body` is on in the body of a function that has a name. A block in the value of a constant has no such function around it, and is not tested. This is [[rule 8 => look:8]].

`nextClause` belongs to [the base layer](#the-base-layer). Without that, let it say no.

## Which statement it is

```pseudo | One statement. The first line that fits decides.
statement():
    m <- mark()
    if here is "{": block()
    else if here is "if": ifStmt()
    else if here is "for": forStmt()
    else if here is 'loop'
            and next is "{":
        loopStmt()
    else if here is "return":
        returnStmt()
    else if here is "break": breakStmt()
    else if here is "continue":
        continueStmt()
    else if here is "defer": deferStmt()
    else if here is "match"
            and applies():
        matchExpr(true)
        wrap(m, ExprStmt)
    else if here is "yield" and yields():
        take
        exprs()
        wrap(m, YieldStmt)
    else if here is "echo" and echoes():
        take
        exprs()
        wrap(m, EchoStmt)
    else if here is "unsafe"
            and next is "{":
        take
        block()
        wrap(m, UnsafeStmt)
    else if here is "var"
            and not plainNames():
        declaration()
    else if declares()
            and next is not "["
            and not plainNames():
        take as Val
        valueSpec()
        wrap(m, VarDecl)
    else if here in StartsDecl
            or here is "const":
        declaration()
    else if here in Name and next is ":"
            and arm is off:
        labelStmt()
    else if here is 'go'
            and next is "{" or "fn"
            or Name:
        goStmt()
    else if here is 'goto'
            and next in Name:
        gotoStmt()
    else if here is 'select'
            and next is "{":
        selectStmt()
    else:
        simple(true, false)
```

Three lines need a word.

**A keyword at the start wins.** `if` starts a statement here, and not the value that [an atom](operands.md#the-atoms) would make of it. So `if a { 1 } else { 2 } + 3` is an `if` and then a `+3`, which is a statement of its own. If the value is wanted, parentheses help. A `{` is a block for the same reason, and never an object. An `if`, a block or a `loop` that is the last statement can still be the value of its block. Later stages see to that.

**`match`, `yield`, `echo` and `unsafe` may be names.** The question decides, and if the answer is no the last line reads a call or an assignment: `yield(x);` calls a function.

**A function has no functions declared inside it.** `fn` has no line here. `fn(a: int) { ... }(1);` is an expression, which the last line reads. `fn g() { ... }` comes there too, and `type()` refuses it, since a type has no name after its `fn`. The compiler's parser looks for this case first, to give a better message.

[[rule:StartsDecl]] is `pub`, `opaque`, `struct`, `enum`, `interface` and `type`. Such a declaration in a function is read by `declaration()`, as one outside of it is.

```pseudo | The questions that the statement asks. The third is [[rule 12 => look:12]], and the second [[rule 11 => look:11]].
plainNames():
    i <- next
    while i in Word:
        if i + 1 is "=": return true
        if i + 1 is not ",": return false
        i <- i + 2
    return false

yields():
    if next is "(": return spaced(next)
    return next in Yielded or Word

declares():
    if here is not 'val': return false
    if next is 'in' and third is not "="
            and third is not ",":
        return false
    if next is "." or "(" or "[":
        return spaced(next)
            and not broken(next)
    return next in Word
```

`plainNames` asks whether a `val` or a `var` is followed by names, separated by commas, and a `=`. `broken(i)` says whether a line feed stands before the token at i, in white space or in a comment. `declares` says whether `val` is the word that declares, and not a name; [a page on the lexer](../lexer-parser.md#contextual-words) has a table of its cases. The rules 12 and 14 of the grammar count `pub` and `mut` among the names here. No variable may be called so, and the pseudocode refuses them a token later.

`val` and `var` each have two forms, and they make two kinds of nodes:

| Written | Read by | Node |
|---|---|---|
| `val a = 1;` `var a, b = f();` | `simple` | `DeclareStmt` |
| `val [a, b] = xs;` | `simple` | `DeclareStmt`, with a `ListPat` |
| `val a: int = 1;` `var a: int;` | `valueSpec`, `declaration` | `VarDecl` |

The first stands in the heads of `if` and `for` as well. The second node is the same that a variable outside of a function has.

```pseudo | What stands behind val, var or const where the first form does not fit.
valueSpec():
    need Word
    while here is "," and next in Word:
        take
        take
    if here is ":":
        take
        type()
    if here is "=":
        take
        exprs()
```

After the names only a `:` or a `=` goes on. That is what refuses `val Some(x) = v;` in a statement: the `(` is neither. The rule [[rule:valueSpec]] of the grammar reads a type without a colon too, as older Gloss had it, and [[rule:ValDecl]] then has to ask for the `(` first.

## Simple statements

An assignment starts with an expression, as does a call. So the parser reads the expression first and then looks at what stands there. If it is `=`, what has been read was the left side all along. The mark from the beginning makes that easy.

```pseudo | One or more expressions with commas between, and a simple statement. alone: an expression by itself gets a node ExprStmt. tests: this is the head of an if or a for.
exprs():
    expr()
    while here is "," and arm is off:
        take
        expr()

simple(alone, tests):
    m <- mark()
    if here is "var" or declares()
            or (tests
            and literalPattern()):
        pattern <- tests
            and not namesFollow()
        if here is "var": take
        else: take as Val
        if pattern: patterns()
        else if here is "[": listPattern()
        else: exprs()
        need "="
        exprs()
        wrap(m, DeclareStmt)
        return
    expr()
    many <- false
    while here is "," and arm is off:
        take
        expr()
        many <- true
    if here is 'in' and entersLoop():
        take as In
        r <- mark()
        expr()
        wrap(r, RangeExpr)
        wrap(m, DeclareStmt)
    else if here in Assigned:
        take
        exprs()
        wrap(m, AssignStmt)
    else if many:
        refuse
    else if here is "++" or "--":
        take
        wrap(m, IncDecStmt)
    else if here is "<-":
        take
        expr()
        wrap(m, SendStmt)
    else if alone:
        wrap(m, ExprStmt)
```

The left side of an assignment is read as expressions, so the parser takes `f() = 1`. That only a place can be assigned to is a rule about meaning, and [[the checker => 2.12]] has it. The tree shows the checker what was written, so its message can say more than "unexpected `=`". The names after `val` and `var` are read by `exprs` as well, and each gets a `NameExpr`.

`Assigned` is `=` and all operators that end with it, such as `+=`. The operator stays as a token between the two sides.

`k, v in m` is read here wherever a simple statement may stand. The checker allows it in the head of a `for` alone. In the tree the value gets a node `RangeExpr` around it, and the whole is a `DeclareStmt`, since `k` and `v` are new names.

**The [[switch => parser switch]] `arm`** ends a list at its first comma. In the arm of a match, `1 => a = 2, 2 => b = 3`, the comma separates the arms.

A list of expressions with nothing after it, `a, b;`, is refused. So is `a, b++`: which of the two would be counted up?

```pseudo | More questions of a simple statement. The first is [[rule 13 => look:13]]; the other two make [[rule 14 => look:14]].
entersLoop():
    return spaced(next)
        or next not in AfterIn

literalPattern():
    if here is not 'val': return false
    if next in Value: return true
    return next is "-"
        and third is INT or FLOAT
        and fourth is "="

namesFollow():
    if here is "var": return true
    return next in Word
        and third is "=" or "," or ":"
```

`in` may be the name of a variable: `in[0] = 1;`. `AfterIn` has the tokens that then follow it, and `x in [1, 2]` with a space is a loop all the same. The other two are for the heads that come next.

## If and for

```pseudo | An if, with its else.
ifStmt():
    m <- mark()
    take
    with header on:
        simple(false, true)
        if here is ";":
            take
            expr()
    block()
    if here is "else":
        take
        if here is "if": ifStmt()
        else: block()
    wrap(m, IfStmt)
```

The head needs no parentheses. An expression never goes on with a `{`, as [an earlier page](ahead.md#six-switches) says, so the brace after a complete expression is the block. One word is an exception. `loop {` in a head could be a loop as a value, and is taken for a variable `loop` and the block. The switch `header` does that.

`else` belongs to the nearest `if` that is still open. Since every branch is a block with braces, there is never a doubt. A chain of `else if` is an `IfStmt` as the last child of another, and so on: a chain of a thousand is a thousand deep.

A head can do three things:

- `if a < b` has an expression. It is a direct child of the `IfStmt`, without an `ExprStmt`, as `simple` is told by `alone`.
- `if val n = find(); n > 0` declares first. A `;` and the condition follow.
- `if val Some(x) = find()` tests: the block runs if the value fits the pattern, and `x` is known in it. This is a [pattern](match.md#patterns), as in the arm of a match.

The last two start alike. `namesFollow` tells them apart by two tokens: a name and then `=`, `,` or `:` is a declaration, and all else a pattern. That holds for the first statement of a head only, which is what `tests` is for. In a statement by itself, `val Some(x) = find();` is refused, since nothing says what happens if it does not fit. A type has no place in a head: `if val n: int = find(); n > 0` is refused, whichever way it is read. `literalPattern` is for a pattern that is a value, `if val 0 = n`, which `declares` alone would not see.

```pseudo | The two loops.
forStmt():
    m <- mark()
    take
    with header on:
        if here is not "{": forHead()
    block()
    wrap(m, ForStmt)

forHead():
    if tupleIn(): refuse
    if here is not ";":
        simple(false, true)
    if here is ";":
        take
        if here is not ";": expr()
        need ";"
        if here is not "{":
            simple(true, false)

loopStmt():
    m <- mark()
    take as For
    block()
    wrap(m, ForStmt)

tupleIn():
    if here is not "(": return false
    if third is not ",": return false
    i <- next
    while i in Word:
        if i + 1 is ")":
            return i + 2 is 'in'
        if i + 1 is not ",": return false
        i <- i + 2
    return false
```

A `for` has nothing before its block, one thing, or three parts with two semicolons. One thing is a condition, a pattern to test, or `x in xs`. Of the three parts each may be empty: `for ;; {`. The last is a statement, and here it does get its `ExprStmt`.

`loop {` is a `for` without a head, and the tree says so: its word gets the kind `For`. `tupleIn` refuses `for (k, v) in m`, which Python and others write. The names stand without parentheses in Gloss. Without this line, the tuple would be read as an expression, and the checker would have to find it.

## Leaving a loop, a function or a statement

```pseudo | The statements that begin with a keyword of their own.
returnStmt():
    m <- mark()
    take
    if not ends() and here is not ";"
            and not armEnds():
        exprs()
    wrap(m, ReturnStmt)

armEnds():
    return here is "," and arm is on

breakStmt():
    m <- mark()
    take
    if here is ";" or "}" or ",":
        wrap(m, BreakStmt)
        return
    if label(here)
        and next is ";" or "}" or ",":
        take
    else:
        expr()
    wrap(m, BreakStmt)

continueStmt():
    m <- mark()
    take
    if here in Name: take
    wrap(m, ContinueStmt)

deferStmt():
    m <- mark()
    take
    if here is "{": block()
    else: exprs()
    wrap(m, DeferStmt)

labelStmt():
    m <- mark()
    with label here:
        take
        take
        statement()
    wrap(m, LabeledStmt)
```

`break n` is the hard one. It may leave the loop with the label `n`, or leave the innermost one with the value of a variable `n`. Both are a `BreakStmt` with a name in it. The parser keeps a stack of the labels around it. `with label here` puts the text of the present token on it, and takes it off at the end. `label(i)` says whether the text of the token at i is on the stack.

If it is, and nothing else follows, the name is a plain token in the node. If not, it is an expression, and gets a `NameExpr`. So the tree says which was meant, and a label that hides a variable wins. This stack is not emptied in a function literal inside the loop, so a label outside of it hides a variable there too.

`continue` has no value, and any name after it is a label. Whether there is such a loop is for the checker.

A label needs a statement: `rows: ;` is refused, since `statement` finds none at the `;`. Directly in the arm of a match there are no labels: `arm is off`, in `statement`, says so. In a block inside the arm there are.

## Edge cases

{{check grammar-parses}}
| Input | |
|---|---|
| `if a { b(); } c();` | taken |
| `x = {a: 1} c();` | taken |
| `if a { 1 } else { 2 } + 3;` | taken: two statements |
| `a() b();` | refused |
| `;; a();` | taken |
| `f() = 1;` | taken: the checker refuses it |
| `val a + b = 2;` | refused |
| `x in xs;` | taken: the checker refuses it |
| `a, b;` | refused |
| `a, b++;` | refused |
| `for (k, v) in m {}` | refused |
| `for ;; {}` | taken |
| `for a; {}` | refused |
| `val Some(x) = f();` | refused |
| `if val Some(x) = f() {}` | taken |
| `if val x = f() {}` | taken: a name fits every value, so the block always runs |
| `if val x: int = f(); a {}` | refused |
| `rows: ;` | refused |
| `match a { 1 => b; 2 => c }` | refused |
| `match a { 1 => {}; 2 => {} }` | taken |

## What the compiler reads and refuses

The compiler's parser takes some forms that no program may have. Most are from Go or from older Gloss. It reads them so that the checker can say what to write today, and so that tools can rewrite old files. A parser of your own needs none of them.

The table has the forms that the pseudocode reads otherwise. It refuses most. In two it finds something else, since `fallthrough` and `map` are names like others to it. `a, b` and `c` stand for anything of their kind. This list is complete: a text that has none of these forms, and none of those in the next two tables, is read in the same way by both, or refused by both. (The four procedures of the grammar count as they stand there, older forms included. You can leave out what is marked `%refused` in them.)

{{check exprs-older}}
| Form | The compiler's node | The pseudocode | The checker says |
|---|---|---|---|
| `switch a { case 1: b(); }` | `SwitchStmt` | refused | `Gloss has no switch` |
| `fallthrough;` | `FallthroughStmt` | a name | `Gloss has no fallthrough` |
| `_ = 1 matches 1;` | `MatchesExpr` | refused | `matches compares` |
| `_ = cast(int) 1.5;` | `CastExpr` | refused | `Gloss has no cast` |
| `_ = auto_cast 1;` | `CastExpr` | refused | `Gloss has no auto_cast` |
| `_ = []int([1]);` | `SliceType` | refused | `write List<int>, not []int` |
| `match a { []int => b() }` | `SliceType` | refused | `write List<int>, not []int` |
| `_ = map<string, int>();` | `NameType` | a call | `write Map<string, int>` |
| `var a int = 1;` | `VarDecl` | refused | `write a name's type after a colon` |
| `fn g() {}` | `FnDecl` | refused | `a function is declared at package level` |
| `mut fn g() {}` | `FnDecl` | refused | `Gloss has no mut` |
| `fn g = { a }` | `OverloadDecl` | refused | `cannot be declared inside a function` |
| `val mut = 1;` | `VarDecl` | refused | `mut is a reserved word` |
| `val f: fn(int) int = mut => 1; _ = f;` | `ArrowFn` | refused | `mut is a reserved word` |
| `_ = mut + 1;` | `NameExpr` | refused | `undefined: mut` |
| `_ = pub.List<int>();` | `TypeExpr` | refused | `undefined: pub.List` |
| `_ = a.(type);` | `AssertExpr` | refused | `was for a switch on a type` |
| `a, b <- c;` | `SendStmt` | refused | `Gloss sends with a method` |
| `_ = <P {a}/>;` | `EmbeddedExpr` | refused | `gives an attribute no name` |
| `val (a = 1; b = 2); _ = a + b;` | `DeclGroup` | refused | `a group of declarations is for package level` |

Other forms are read by both and refused by the checker, `const a = 1;` in a function or `a[0::1]`.

**A list that is taken for a type.** The compiler tests for the types `[]T` and `[4]T` before it reads a list, by [[rule 19 => look:19]]. If a token of the set [[rule:ElementType]] stands behind the list, the list is taken for the length of an array. A `*` is in the set, for a pointer's type begins with it. No right program is lost by that, since a list cannot be multiplied, and the message speaks of the type. Behind an index the smaller set [[rule:InnerElementType]] holds, which has no `*`: `[10, 20][i] * 2` is a product. The pseudocode has no such test.

{{check diagnostics}}
| Statement | The compiler says |
|---|---|
| `val a = [10, 20][1] + 2; _ = a;` | accepted |
| `val a = ([10, 20])[1] * 2; _ = a;` | accepted |
| `val a = [10, 20][1] * 2; _ = a;` | accepted |
| `val a = 1; _ = [a] * a;` | `is a type, not a value` |

**`map` and `chan`.** Both are words of older Gloss, and good names for a variable today. The compiler still reads the types for their messages, so `map` before a `<` asks [[rule 7 => look:7]], and `chan` starts a type only before a token that cannot go on with a variable, one of the set [[rule:ChanStart]].

{{check diagnostics}}
| Statement | The compiler says |
|---|---|
| `val map = 1; _ = map + 1;` | accepted |
| `val map = 1; _ = (map + 1);` | accepted |
| `val chan = 1; _ = (chan + 1) * chan;` | accepted |
| `val map = 1; _ = map < 2;` | accepted |
| `_ = map<string, int>();` | `write Map<string, int>, not map<string, int>` |
| `_ = (chan int)(nil);` | `Gloss has no channel types` |

## The base layer

The [[runtime]] and the packages below the standard library are written in a Gloss with four more statements, and the standard library's tasks are built on them. They are Go's: `go f(x)` starts a task, `c <- v` sends to a channel, `select` waits for several channels, and `goto` jumps. The [[checker]] refuses them in all other packages. You need them to compile the runtime of this tree. They can wait until then.

```pseudo | Go's statements. nextClause is [[rule 9 => look:9]].
goStmt():
    m <- mark()
    take
    if here is "{": block()
    else: exprs()
    wrap(m, GoStmt)

gotoStmt():
    m <- mark()
    take
    take
    wrap(m, GotoStmt)

selectStmt():
    m <- mark()
    take
    take
    while here is not "}":
        c <- mark()
        if here is "case":
            take
            simple(true, false)
        else:
            need "default"
        need ":"
        with clause on: statements()
        wrap(c, CaseClause)
    take
    wrap(m, SelectStmt)

nextClause():
    if here is not "case"
            and here is not "default":
        return false
    return clause is on
        or (next is not "("
        and next is not "<")
```

`go`, `goto` and `select` are names to the lexer, and the token after them decides. A send is read by `simple`: `c <- v` starts with an expression, like an assignment.

The statements of a clause have no braces. They end at the next `case` or `default`, which is why `ends` asks. Elsewhere `default(2);` may be the call of a function, so a `(` or a `<` behind the word makes it a name. In a clause it does not: there `case (x):` is a new clause, whatever it looks like. The switch `clause` says so, and a block inside the clause turns it off again.
