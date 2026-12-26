title: Messages in the order of the source
tab: The list of messages
chapter: 3.11
place: 2
need: Required, but short: a list, a sort, and the ways to stop.
search: How the back end of the Gloss compiler keeps its errors and warnings, sorts them by their place in the source, leaves out the ones that say the same, stops after ten, and reports a fault of its own, with the status that each way of ending has.

```run
gloss build -o /dev/null '-gcflags=-live -u' main.gl 2>&1
```

```output
# command-line-arguments
./main.gl:21:14: live at call to concatstring2: .autotmp_21
./main.gl:21:14: live at call to convTstring: .autotmp_21
./main.gl:21:2: stack object .autotmp_21 [1]any
```

```run
gloss build -o /dev/null -gcflags=-live main.gl 2>&1
```

```output
# command-line-arguments
./main.gl:21:2: stack object .autotmp_21 [1]any
./main.gl:21:14: live at call to concatstring2: .autotmp_21
./main.gl:21:14: live at call to convTstring: .autotmp_21
```

The first command has `-u`, which prints messages as they come. The compiler looks at a function from its last instruction to the first, compiles the longest function first, and finds each error where it happens to look. A reader wants the messages from the top of the file to the bottom. So they are kept, and sorted before they are printed.

The errors of a program are the front end's: [[it has its own list => 2.6]]. In the back end nearly all messages are answers to a flag, and are called **warnings** here, though nothing is wrong. Errors are rare. Both go into one list.

## The list

An entry is a position and a text. The text is complete when it is put on the list: `FILE:LINE:COLUMN: MESSAGE` and a line feed. Three rules make the front part.

- The position is that of the outermost call. If the code was copied into `main` by inlining, the message names the line of `main` and not that of the callee.
- The column is left out with `-C`, or if it is 0 or 255. A position has room for columns up to 255, and this number stands for all greater ones.
- If no position is known, the message stands alone, without a colon.

## A warning

It is put on the list. With `-m` the list is printed at once. This is why the lines of `-m` come in the order of the compiler's steps: first what can be inlined and what is, for the whole package, and then what escapes.

## An error

Many errors are the consequence of one. So not each is taken:

```pseudo | An error with a text at a position. `errors` counts them. The two positions and the text that are remembered are empty at the start: no file, and the line 0.
if text begins with "syntax error":
    if the last syntax error was on this
            line of this file:
        return
    remember the position
else:
    if the last other error was on this
            line of this file, with this
            text:
        return
    remember the position and the text
put it on the list
errors <- errors + 1
if errors is 10 or more, and -e is not
        given:
    flush
    print the position, as in a message,
            and ": too many errors"
    stop with the status 2
```

An error without a position counts as one on the line 0, and so does the start: a first syntax error without a position is lost. The back end of Gloss reports no syntax errors, since it never sees a file that has one. The rule is left from the compiler that it was made from.

Only the last error is compared, and not all. Two equal ones with another between them are both counted, but only one of them is printed, because they stand side by side after the sorting.

If the position is not known, "as in a message" is `<unknown line number>`.

## Printing the list

```pseudo | flush.
if -u is not given:
    sort the list by position; entries
            with the same one stay in
            their order
for each entry:
    if its text is not that of the one
            before it:
        print it
empty the list
```

The text of the one before is that of the entry, printed or not: of three equal texts in a row, one is printed.

**Which position is less.** A position has a number for its file, and a line and a column. They are compared in this order. The files are numbered as the compiler meets them, so the messages of two files are not in the order of the names. An unknown position is less than all others.

One detail can be seen from outside. A function that is copied into another by inlining counts as a file of its own, met later. Its positions are sorted by the place in the callee, and printed with the place of the call. So messages on inlined code stand behind all others of the file, and may seem out of order:

{{dump live stack object in running/backend.gl | backend.gl:18:3 | The messages of one kind for the program that the page on [the queue](queue.md) shows. The lines 18 to 20 and 26 come after 27, 29 and 30. They are about `fmt.Println` and `counter`, copied there.}}

The list is flushed

- at the end of the compiler;
- at each point where it asks whether there are errors, if there are. This ends the compiler. If there are none, the warnings stay on the list, and are sorted together with those to come;
- after ten errors;
- after each warning, with `-m`;
- in every way to stop [below](#the-ways-to-stop), but one.

Before printing, the compiler writes out what is still in the buffer of `-S`, so that the two do not mix.

## The ways to stop

| Way | Prints | Status | The output file |
| --- | --- | --- | --- |
| at the end, if there are no errors, however many warnings | the list | 0 | stays |
| at the end, or after reading the unit, if there are errors | the list | 2 | is removed |
| after ten errors | the list and "too many errors" | 2 | is removed |
| the first error, with `-h` | the list and a traceback | 2 | is removed |
| a fault of the compiler | the list, and a line about the fault | 3 | is removed |
| [a command line that makes no sense](flags.md#the-arguments), a file that cannot be read | `compile: ` and one line, without the list | 1 | is not touched |

The output file is removed because the build command could otherwise find a broken archive, and link it. No other file is: what `-asmhdr` wrote stays.

### When the compiler itself is wrong

A step that finds something impossible, such as an operation that it does not know, calls `fatalf` with a position and a text. So does the end of a panic: `gc.Main` and each worker catch theirs, and report it as "panic: " or "panic while compiling F: " and what the panic said.

```pseudo | A fault.
flush
if errors is 0, or -d=panic is given:
    print position, ": internal compiler
            error: ", text, and
            " (please report)"
    remove the output file
    stop with the status 3
stop with the status 2
```

If there were errors before, the fault is most likely their consequence. Then only the errors are printed, and the reader can do something about them.

With `-d=panic`, or if `GLOSS_ICE_TRACE` is set, a traceback stands in place of "(please report)". A worker does not catch a panic then. The status 3 is for the build command: it tells a wrong compiler from a wrong program, which is 2.

`-h` stops with a panic at the first error or fault, after its message, to see who reports it. This panic is not caught.

## Why it is so

The position is kept beside the text, though the text has it too. A sort by text would put the line 10 before the line 9.

Ten errors are a habit, and another number would do as well. The source gives no reason for it.

## How to test your own

Take the output of a flag with `-u` for the list as it comes, and without it for what has to come out. The check of the site does so with `-live` and `-d=nil` for three programs, with `-l`, so that nothing is inlined, for the numbers of copied files cannot be seen in the messages. `-m` with `-u` and without it has to be the same.

A fault is made with a unit that is cut off in the middle, or by the variable `GLOSS_ICE_TEST=worker`, with which each worker panics:

```run fails
GLOSS_ICE_TEST=worker gloss build -o /dev/null -gcflags=-gendwarfinl=1 main.gl 2>&1 | grep internal | head -1
exit 1
```
