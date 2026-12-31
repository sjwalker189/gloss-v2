title: Foreign blocks and export fn
tab: Foreign code
chapter: 1.11
need: Optional. Without it a program in Gloss cannot call a C library, or be called by one, but through the packages that do so already.
search: How the Gloss compiler turns foreign imports, foreign blocks and export fn into plain Gloss before it parses a file. It gives the rewritten text to the byte, the order of the steps, the map that brings a column back to the file, what the checker asks of C's types, and what the rewrite gets wrong.

```errors-rewrite | Above, a file as it is written. Below, the same file as the parser reads it. What was put into the lines is marked. Everything else that changed has become blanks, and the declarations at the end are new.
import std.c;
import std.unsafe;

foreign import libc "system:c";

foreign libc {
	fn abs(n: c.int) c.int;
}

fn main() {
	unsafe { _ = abs(-3); }
}
```

A program calls a function of a C library as if it were one of its own. The function has a name and types, and no body: it is somewhere in the library, and is called [[in the way that C has => 8.29]]. All that the call needs can be said in Gloss, with the functions of the package `std.c`. Somebody has to write it, and that is what the compiler does here.

It does so before the parser starts, by changing the text of the file. `foreign` blocks are gone when the first rule of the grammar is asked. What comes out is a text in ordinary Gloss, which the lexer reads anew, and the parser, the checker and all after them treat as any other.

## The three forms

`foreign import NAME "SPEC";` gives a library a name in this file. `system:c` is the C library of the system, and anything without `system:` is the path of a file.

`foreign NAME { ... }` has functions of that library, each without a body. A parameter may have a name or only a type.

`export fn` before a function of the program makes it one that C can call, under its own name. This program has all three, and prints `12 5`:

{{errors-program errorsforeign | The program as it is written, and what the parser reads. `abs` had a parameter without a name, so its whole signature is written anew. The last three lines let C call `rect_area`.}}

The rewrite is the same for every machine that is compiled for. What differs is behind the functions of `std.c` that it calls.

A file has to import `std.c` for the last two, since the text that is put in calls it. And `std.unsafe`, which the checker asks for: nobody can check what C does.

## What comes in, and what goes out

In comes the text of a file. Out come the text for the parser, and four things that later stages need:

{{check fields compiler/lib/syntax/foreign.gl ForeignInfo}}
| Field | What it is | Who asks |
|---|---|---|
| `foreign` | the names of the functions in the blocks: a set, in which a name that is declared twice is once | the checker: they have C's types, and are called in `unsafe` |
| `exports` | the names of the functions after `export`: a list in the order of the file, in which such a name is twice | the checker, and [[the linker => 8.30]], which makes a C function for each |
| `errors` | what is wrong with the blocks themselves, each with an offset in the new text | the checker, which reports it |
| `inserted` | what was put into the lines: for each piece its offset in the new text and its length, in the order of the text | whoever reports a place, see [below](#back-to-the-column) |
| `end` | the length of the file as it is after the first step: the declarations behind it are new | the checker, since they may use [names that programs may not](../resolve/names.md) |

Two rules keep the places in the file what they were:

1. What is taken out becomes blanks, byte for byte. A line feed stays.
2. No line is added inside of the file. New declarations go behind its end.

So every line has the number that it had, and a column is off only behind a piece that was put into the same line.

The rewrite itself is the next section, up to [Putting it together](#putting-it-together). [Back to the column](#back-to-the-column) and what follows are for the stages that use its result.

## The steps

If the text has neither the letters `foreign` nor `export` in it, nothing is done. That is the case for nearly every file, and costs one search.

Else the lexer reads the text. White space and comments are dropped from the list, and `EOF` stays at its end. In the pseudocode `t[i]` is a token of this list. Past its end there is none, and a comparison with it says no. A word such as `foreign` or `fn` is meant as a token of its kind, and `export` and `std` as an `Ident`. Offsets count bytes.

```pseudo | The rewrite. `src` is the text of the file.
C <- the name of std.c, or "", see below
semi <- ";" if the file is of today's
        Gloss, "" if of the older
out <- a copy of the bytes of src
inserts, added, exports, errors
    <- empty lists
libs <- an empty map of names to specs
foreign <- an empty set of names
depth <- 0
i <- 0
while t[i] exists:
    if t[i] is '(', '[' or '{':
        depth += 1
    if t[i] is ')', ']' or '}':
        depth -= 1
    if depth != 0:
        i += 1
    else if t[i], t[i+1] are
            'foreign' 'import', and
            t[i+3] is a String:
        libs[text of t[i+2]] <-
            bare(text of t[i+3])
        blank(start of t[i],
              end of t[i+3])
        i += 4
    else if t[i] is 'foreign' and
            t[i+2] is '{':
        i <- block(i)
    else if t[i], t[i+1] are
            'export' 'fn', and t[i+3]
            is '(' or '<', and C is
            not "":
        if t[i+3] is '<', or wrapper(i):
            append text of t[i+2] to
                    exports
        blank(start of t[i], end of t[i])
        i += 1
    else:
        i += 1
return join()
```

`blank(a, b)` puts a space for each byte of `out` from `a` up to but not including `b` that is no line feed. `bare` takes off all quotes, `"` and backquotes, at both ends of a text. It does not read escapes.

The depth is counted so that only the top of the file is looked at. It is changed by the token `t[i]` before the token is judged, and the tokens that a step passes over do not count. A file with a `}` too many has a depth below 0 from there on, and nothing more is found in it.

After `export` only the word itself is taken away. The next turn begins at `fn`, and passes over the function like any other.

### The name of std.c

The program may have written `import std.c as clib;`, and then the new text has to say `clib`. So the import is looked for in the tokens.

```pseudo | The name of std.c in this file. The last import that fits counts.
C <- ""
for each i with t[i-1] = 'import', or
        between the '(' and the ')' of
        import ( ... ) with t[i-1] no '.':
    if t[i] is a String and its text
            is "c", with the quotes:
        after <- i + 1
    else if t[i] t[i+1] t[i+2] are
            std . c, and t[i+3] is
            no '.':
        after <- i + 3
    else: next i
    C <- "c"
    if t[after] is 'as', and t[after+1]
            is an Ident or TypeIdent:
        C <- the text of t[after+1]
```

The first case is for the imports of older Gloss, `import "c";`, and so is the group, `import ( std.c; std.fmt; )`, which the parser still reads.

### A block

```pseudo | block(i): t[i] is `foreign`, t[i+1] the name of the library, t[i+2] the brace. Returns the place after the block.
lib <- text of t[i+1]
spec <- libs[lib], or "" if not there
j <- i + 3
if spec = "" or C = "":
    if spec = "":
        append to errors, at t[i+1]:
            the first message below
    else:
        append to errors, at t[i]:
            the second message
    while t[j] exists and is no '}':
        j += 1
    blank(start of t[i], end of t[j],
          or of EOF if there is none)
    return j + 1
blank(start of t[i], end of t[i+2])
while t[j] exists and is no '}':
    if t[j] is 'fn' and t[j+2] is '(':
        j <- function(j, spec)
    else:
        j += 1
if t[j] exists:
    blank(start of t[j], end of t[j])
return j + 1
```

An error is noted with the offset of the token in `src`. The messages are

- `no foreign import LIB (foreign import LIB "system:..." names a library)`, with the text of `t[i+1]` for both LIB;
- `a foreign block needs import std.c (C's types, and what foreign calls use)`.

A block with such an error becomes blanks as a whole, so that the parser has nothing to say of it. What stands in a good block and is no function stays where it is, and the parser finds it at the top of the file. So a comment stays a comment, and a `const` in a block declares a constant.

### A function in a block

```pseudo | function(j, spec): t[j] is `fn`, t[j+2] the parenthesis. Returns the place after the function.
name <- text of t[j+1]
params, shut <- parameters(j + 3)
if shut = none:
    return j + 3
r <- shut + 1
while t[r] is not EOF, 'fn', '}' or ';'
        and starts on the line on which
        t[shut] ends:
    r += 1
if t[r] is ';':
    blank(start of t[r], end of t[r])
sigEnd <- the end of t[r-1]
R <- the text of src from t[shut+1] up
     to sigEnd, or "" if r = shut + 1
names, texts <- empty
for the parameters (from, to),
        numbered n = 0, 1, ...:
    if from = to: next one
    P <- the text of src from t[from]
         up to the end of t[to-1]
    if named(from, to) > 0:
        append text of t[from] to names
        append P to texts
    else:
        append "Gloss_p<n>" to names
        append "Gloss_p<n>: P" to texts
if any parameter had no name:
    sig <- "fn NAME(TEXTS)", and if R is
           not "", " R" behind it
    blank(start of t[j], sigEnd)
    append (start of t[j], sig + body)
        to inserts
else:
    append (sigEnd, body) to inserts
append to added:
    var Gloss_foreign_NAME = C.Gloss_sym
        ("SPEC", "NAME")
add NAME to the set foreign
return r + 1 if t[r] is ';', else r
```

TEXTS are the parameters with `, ` between them. `n` counts the parameters that are passed over too: `f(a: c.int, , c.int)` has a `Gloss_p2`. If no name is missing, the signature stays as it was written, and only the body is put behind it. If one is missing, all of the signature is written anew at the place of the `fn`, and what it was becomes blanks behind it.

Without a closing parenthesis the function stays as it is, and the parser reports it.

The result ends at the line, since in older Gloss nothing else ended it. A result on the line after the `)` is not seen.

This is the *body*, on one line. The pieces in brackets are there only if R is not empty, and the middle one is there once for each name:

```text | The body. It begins with a space and has no line break.
 { val Gloss_call = C.Gloss_newCall()
 [; C.Gloss_prepare<R>(Gloss_call)]
 ; C.Gloss_put(Gloss_call, PARAMETER)
 ; C.Gloss_do(Gloss_foreign_NAME, Gloss_call)
 [; return C.Gloss_result<R>(Gloss_call)]
 }
```

Put together without the line breaks of this figure: a `; ` stands between two statements, and `{ ` and ` }` around all. No `;` is behind the last one. `Gloss_newCall` makes a record of what goes into the registers and onto the stack. `Gloss_prepare` makes room for a large result, `Gloss_put` adds an argument, `Gloss_do` calls, and `Gloss_result` takes the result out. All five are generic functions of `std.c`, so that the types of the signature decide what is done. The [[chapter on calling C => 8.29]] writes them.

The variable at the end of the file holds the address of the C function. `Gloss_sym` finds it when the program starts, once for each function. Its arguments are the spec and the name as strings: a `\` or a `"` in them gets a `\` before it.

### The parameters

```pseudo | parameters(k): t[k] is the first token after the parenthesis. Gives pairs (from, to), t[to] being the token after the parameter, and the place of the closing parenthesis, or none.
list <- empty
from <- k
depth, angles <- 0, 0
while t[k] exists:
    if t[k] is '{', '}' or ';', or
            depth = 0 and t[k] is ']':
        return list, none
    if depth = 0 and t[k] is ')':
        if k > from:
            append (from, k) to list
        return list, k
    if t[k] is '(' or '[':
        depth += 1
    else if t[k] is ')' or ']':
        depth -= 1
    else if depth > 0:
        nothing
    else if t[k] is '<':
        angles += 1
    else if t[k] is '>' or '>>':
        angles <- angles - 1 or - 2, but
                not below 0
    else if angles = 0 and t[k] is ',':
        append (from, k) to list
        from <- k + 1
    k += 1
return list, none
```

A brace or a `;` is in no type of C, so if one comes, the `)` is missing.

```pseudo | named(from, to): how many tokens of a parameter are its name. A word is a token of the set Word.
if to - from >= 3, and t[from] is a
        word, and t[from+1] is ':':
    return 2
if to - from >= 2, and t[from] is an
        Ident, and t[from+1] is none of
        '.', '<' and ':':
    return 1        -- older Gloss
return 0
```

### A function that C calls

C knows nothing of Gloss's way to call a function. So C is given another one, which reads its arguments from where C put them, calls the function of the program, and puts the result where C looks for it. It is a value in a variable, made when the program starts.

```pseudo | wrapper(i): t[i] is `export`, t[i+3] the parenthesis. Returns whether it is a function with a body.
name <- text of t[i+2]
params, shut <- parameters(i + 4)
if shut = none: return no
b <- shut + 1
while t[b] exists and is no '{', '}' or
        ';':
    b += 1
if t[b] is no '{': return no
R <- the text of src from t[shut+1] up
     to the end of t[b-1], or "" if
     b = shut + 1
args <- empty
for the parameters (from, to):
    if from = to: next one
    from += named(from, to)
    T <- the text of src from t[from]
         up to the end of t[to-1]
    append "C.Gloss_param<T>(Gloss_fr)"
        to args
call <- "NAME(ARGS)"
if R is not "":
    call <- "C.Gloss_return<R>(Gloss_fr,
             CALL)"
append three declarations to added
return yes
```

These are the three. RET is R, or `int` if R is empty, and ARGS has `, ` between its parts.

```text | Each is one line, without the line breaks of the third.
var Gloss_slot_NAME = 0
var Gloss_cptr_NAME = 0
var Gloss_export_NAME = C.Gloss_export(NAME,
 (Gloss_f: *C.Gloss_CFrame) => {
 val Gloss_fr = C.Gloss_frame<RET>(Gloss_f);
 CALL }, &Gloss_slot_NAME, &Gloss_cptr_NAME)
```

`Gloss_frame` starts to read a call from C, `Gloss_param` takes the next argument, `Gloss_return` leaves the result. `Gloss_export` registers the function. The [[chapter on calls from C => 8.30]] says what the two numbers are for.

### Putting it together

```pseudo | join. `inserts` is in the order of the text, since the functions were met in it.
if nothing was made blank:
    the new text is src
    inserted is empty
    return
for each error, at offset o in src:
    o += the lengths of all pieces of
         inserts whose offset is <= o
shift <- 0;  from <- 0
for each (at, piece) of inserts:
    write out[from .. at]
    write piece
    append (at + shift, length of piece)
        to inserted
    shift += length of piece
    from <- at
write out[from .. end]
if added is not empty:
    write a line feed
    write the declarations of added, with
        semi and a line feed after each
```

`added` is in the order of the file too. A function of a block has one line in it, an exported one three.

## Back to the column

The checker says that something is wrong at an offset of the new text. The person has the old one. For the line there is nothing to do: count the line feeds before the offset. For the column the pieces before the offset have to be taken away.

{{code compiler/lib/syntax/foreign.gl ForeignInfo.origin}}

`origin` takes any offset of the new text and gives the one in the file. An offset inside of a piece is taken to where the piece was put. So an error about a `Gloss_p0` is reported at the `fn` of its function.

The column is one more than the difference of two origins:

```pseudo | The place of an offset `off` of the new text.
start <- the last offset <= off at which
         a line of the new text begins
line <- the number of that line, from 1
column <- origin(off) - origin(start) + 1
```

```errors-columns missing lost | In the first line the function `f` stands behind a block. The offsets are in the text for the parser, and the columns those of the file.
import std.c; foreign import libc "system:c";
foreign libc { fn abs(n: c.int) c.int; } fn f() { missing(); }
export fn g(a: c.int) c.int { a + lost }
```

The other way is needed too, by an editor that asks what is under the cursor. Add to the offset the length of each piece that begins at or before it, one after another, with each comparison made with the offset as it has become. In the compiler this is `offsetOf`.

{{code compiler/lib/check/check.gl File.offsetOf}}

## What the checker asks

The new text is checked like any other, so a type that does not exist is found in the ordinary way, at the place of the signature. A few questions are left that only C has, and the checker asks them of the names in `foreign` and `exports`, after everything else. A name that is no function of the package is passed over, since something has been said of it. For each function the questions come in the order of this table, up to the last row, and the errors are reported at the function's name.

{{check diagnostics}}
| A file with | What the compiler says |
|---|---|
| `import std.c; foreign import l "system:c"; foreign l { fn f(); }` | `foreign function f needs import std.unsafe in its file` |
| `import std.c; export fn f<T any>(a: c.int) { _ = a; }` | `export fn f can't have type parameters: C calls it` |
| `import std.c; import std.unsafe; foreign import l "system:c"; foreign l { fn f(s: string); }` | `foreign function f: s has type string, which isn't a C type (a number, bool, pointer, rawptr, extern struct or c.cstring)` |
| `import std.c; import std.unsafe; foreign import l "system:c"; foreign l { fn f() (c.int, c.int); }` | `a foreign function returns at most one value` |
| `import std.c; export fn f() (c.int, c.int) { return 1, 2; }` | `export fn f returns at most one value` |
| `import std.c; export fn f() c.cstring { c.cstring("a") }` | `export fn f can't return a c.cstring: C would keep Gloss's memory (return a rawptr from c.malloc)` |
| `import std.c; export fn f() string { "a" }` | `export fn f returns string, which isn't a C type (a number, bool, pointer, rawptr, extern struct or c.cstring)` |
| `import std.c; import std.unsafe; foreign import l "system:c"; foreign l { fn f(); } fn g() { f(); }` | `calling foreign function f must be inside an unsafe { } block` |

A **C type** is a number that is not complex, `bool`, a pointer, `rawptr`, `c.cstring`, or a struct with a name whose fields all are such. In a struct an array of these is one too, and `c.cstring` is none. An alias counts as what it stands for. The same is asked of the fields of an `extern struct`, and reported at the field.

A `c.cstring` may be a foreign function's result, but not an exported one's. The last row comes from the check of calls, which looks a function up in `foreign`.

## Where a token is not enough

The rewrite works on tokens, without a grammar. In these files somebody could expect something else, or make a mistake in a rebuild:

{{check errors-foreign}}
| File | In the text for the parser | Why |
|---|---|---|
| `import std.c; foreign import l "a"; foreign l { fn f(a: Array<c.int, 4>); }` | `fn f(a: Array<c.int, 4>) {` | the comma between angles ends no parameter |
| `import std.c; foreign import l "a"; foreign l { fn f(N: c.int, type: c.int); }` | `Gloss_put(Gloss_call, N)`, `Gloss_put(Gloss_call, type)` | before a `:` any word is a name |
| `import std.c; foreign l { fn f(); }` | `import std.c;` and blanks | the message is about the library, and the parser says nothing |
| `import std.c; export fn f<T>() {}` | `fn f<T>() {}` | no wrapper, and the checker says that C cannot call it |
| `foreign import l "a"; foreign l { fn f(); } const x = "c";` | `const x = "c";` and blanks before it | only an import names a package |
| `import ( std.fmt; std.c as d; ) foreign import l "a"; foreign l { fn f(); }` | `d.Gloss_newCall()` | an import in a group is one too |
| `import std.c; export fn f(a: c.int c.int { return 1; }` | `fn f(a: c.int c.int { return 1; }` | without a `)` there is no wrapper, and the parser says what is missing |
| `import std.c; foreign import l "a"; foreign l { fn f(a: c.int; fn g(); }` | `fn f(a: c.int; fn g() {` | the same in a block. The next function is read again |

## Why text, and why so early

The other way is to have nodes for foreign code in the tree, and to make the calls out of them later. Then every tool that reads trees has to know them: the checker, the writer of the unit, the formatter. Here one function of a few hundred lines knows them, and after it nobody does.

The price is the map of columns, and errors that speak of text nobody has written. The checker keeps the second small by asking its questions about C's types itself. The formatter pays most. It works on the rewritten tree, and has to put back what was there.

Making the text longer behind the end of the file, and not at the block, costs nothing, since the order of declarations means nothing in Gloss.

## What a first version can leave out

All of it, for programs that call no C. Of the rest, `export fn` can wait: only C's callbacks need it. Leave out the `import "c"` and the `semi` of older Gloss without loss.

## Testing your own

1. **The text.** Put a file through the compiler's rewrite with `DESUGAR=/abs/file.gl gloss test -v -run Desugar ./lib/check`, in the directory `compiler` of the tree. It prints the new text behind an empty line, with eight spaces before each line. Yours has to be the same.
2. **Compile yours.** The new text is Gloss, and has no `foreign` block in it. So give it to the compiler as an ordinary file. The example of this page prints the same in both ways:

```run on=darwin/arm64 | The file of this page, built and run.
cat >x.gl <<'END'
import std.c;
import std.fmt;
import std.unsafe;

foreign import libc "system:c";
foreign libc { fn abs(c.int) c.int; fn strlen(s: c.cstring) c.size_t; }

fn main() {
	unsafe { fmt.println(abs(-3), strlen(c.cstring("total"))); }
}
END
gloss run x.gl
```

```output
3 5
```

3. **The columns.** Put a name that is not declared behind a block on its line, as in the figure above. The compiler has to say the column that the editor shows. In your own test, take each offset of the new text, and compare what `origin` gives with a list made while the text was written.
4. **Broken files.** Take a file with all three forms, and leave out, add and change a token at each place. The rewrite must not crash, and must blank the same bytes.

The site's check has the steps of this page as a program. It compares the text, the errors, the names and the origin of every offset with the compiler's, for the files of the tree that have such code and some fourteen thousand changed ones.
