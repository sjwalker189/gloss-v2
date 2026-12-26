title: The tests that come with Gloss
tab: The test suites
chapter: T.1
place: 4
need: Required.
search: The tests of the Gloss tree that a rebuilt compiler and runtime can be run against. The format of the language tests with their ERROR comments and the rules by which their output is judged, the tests of the library and the runtime with the settings that shake them, and the build in which the compiler compiles itself until nothing changes.

```gloss-part | A language test. The comment says which message has to be reported on this line.
// errorcheck

fn f() {
	val s: string = 1; // ERROR "cannot use 1"
}
```

An oracle says whether your stage does what the real one does. It does not say whether a program behaves as the language promises. For that the tree has tests that know the right answer themselves. They need a compiler that is complete enough to run them, and no other one beside it. There are three sets, and a last test that is the compiler itself.

## The language tests

They stand in `compiler/tests`: {{m seams.languageTests}} tests, small programs for one rule of the language each. The first line of a file says what is to be done with it:

{{check seams-kinds}}
| First line | How many | What is done |
| --- | --- | --- |
| `// run` | {{m seams.testsRun}} | the program is built and run. It has to end with status 0, and what it prints has to be in the file with the same name and the ending `.out` |
| `// rundir` | {{m seams.testsRundir}} | the same for the program in the directory with the ending `.dir`, which has packages of its own |
| `// errorcheck` | {{m seams.testsErrorcheck}} | the program is compiled, and has to be refused, or warned about, in the right places |
| `// errorcheckdir` | {{m seams.testsErrorcheckdir}} | the same for a program in a directory |
| `// skip` | {{m seams.testsSkip}} | nothing, but it is counted |

After `errorcheck` may stand flags for the compiler, such as `-m`, which asks what was inlined. `-0` among them says nothing and is passed over. After the other words nothing is read. A file without such a line is an error, so that no test is forgotten in silence.

**A program that runs** is built first, and its output is what it prints by itself, to standard output and standard error together, in the order in which it comes. It is compared byte by byte. If there is no `.out` file, it has to print nothing. The build and the run may take 120 seconds each. A program that takes longer is sent the signal `QUIT`, on which a Gloss program writes what each of its tasks is waiting for, and five seconds later it is killed. A test runner needs such a limit from the first day, since most mistakes of a new runtime are programs that do not end.

**A program with errors** is compiled with the flag `-e`, which asks for all errors and not only the first ten. Then each message has to be wanted, and each that is wanted has to be there. The status of the compiler is not looked at. In a directory each file is judged by itself, from one output.

```pseudo | What the compiler prints, read as a list of messages. FILE is the name of the test's file. LINE and COLUMN are decimal digits, and TEXT is all after the first blank.
for each line that the compiler prints:
    if it is FILE:LINE:COLUMN: TEXT,
            with or without ./ in front,
            and the column may be missing:
        a message TEXT at LINE and COLUMN
    else if it begins with a tab, and the
            line before is of a message:
        append a line feed and this line
            to that message, which stays
            the one of the line before
    else if it is empty, or begins with
            '# ', or is a message of
            another file:
        go on
    else:
        problem: unexpected output
```

```pseudo | The comparison. A pattern is a regular expression, and "matches" means that it is found somewhere in the text.
for each line of the source
        with '// ERROR ' in it:
    read the patterns after the first
            '// ERROR '
    if there is none:
        problem: bad comment; next line
    for each pattern:
        if it is no regular expression:
            problem; next pattern
        if no message of the line matches:
            problem: no error matches
        else if it has a column, and no
                message that matches
                has it:
            problem: at another column
    for each message of this line
            that no pattern matches:
        problem: unexpected error
for each message of any other line, and of
        a line with a bad comment:
    problem: unexpected error
the test passes if there is no problem
```

*A message of another file* has the same form with another name. The name ends in `.gl` and has no blank and no colon in it. So `other.gl:3: x` is passed over, and `other.s:3: x` is unexpected output. So is a line with a tab behind either of the two, since the line before it is not of a message that was kept.

A pattern stands between two `"` or two `` ` ``. There are no escapes in it: `"a \(b\)"` is the expression `a \(b\)`, and it goes up to the next quote of the same kind. A quote that has no second one begins no pattern. A number and a colon before it, `9:"text"`, are the column at which the message has to be; `0:` asks for none. Whatever else stands in the comment is passed over. In the text of a message `command-line-arguments.`, the name that the build command gives a program without one, is read as `p.`.

The expressions are those of the library's package `regex`, which has the syntax of RE2. The tests need little of it, and this is all that occurs in them:

{{check seams-patterns}}
| In a pattern | Means |
| --- | --- |
| `.` | any character but a line feed |
| `.*` | any number of them |
| `^`, `$` | the beginning and the end of the whole message, not of a line in it |
| `a\|b` | one or the other, each as long as it can be |
| `\(` and other signs | this character. So is a `{` that no number follows, and a `}` |
| `\x22` | the character with this number, here a `"` |

{{check seams-judged}}
| Comment | The messages on its line | Judged |
| --- | --- | --- |
| `// ERROR "undefined"` | `5: undefined: x` | right |
| `// ERROR "undefined" "not used"` | `5: undefined: x` | one is missing |
| `// ERROR "undefined"` | `5: undefined: x`, `9: undefined: y` | right: one pattern is enough for both |
| `// ERROR "undefined"` | `5: undefined: x`, `7: missing return` | the second was not wanted |
| `// ERROR 5:"undefined"` | `5: undefined: x` | right |
| `// ERROR 9:"undefined"` | `5: undefined: x`, `9: missing return` | wrong: the message that matches has another column |
| `// ERROR undefined` | `5: undefined: x` | wrong: there is no pattern, and so the message is not wanted either |
| `// ERROR "(undefined"` | `5: undefined: x` | wrong twice as well: it is no regular expression |
| `// ERROR "f\(\) is \[ab\]"` | `1: f() is [ab]` | right |

`gloss run ./tools/bin/testgloss`, in the tree, runs all of them with the build command that is first on the `PATH`, and `-run 'enum'` those whose names have the word in them. So put your own build command there, or the real one with [your tools behind it](compare.md#a-tool-in-place-of-the-installed-one).

As long as you have only a checker, there is a second way to use the files. A test of the package `check`, `testErrorCheck`, holds the checker alone to the same comments. The programs that run are a test for your checker as well: it must not find anything wrong with them.

## The library and the runtime

The packages of the library, the prelude and the runtime have tests of their own, in files that end in `_test.gl`. A test is a function `testName(t: *testing.T)`, and fails if it says so. `gloss test ./std/lib/text` builds a program of the package with all its tests and runs it, and `gloss test gloss/...` does it for every package of the library. {{m seams.libraryTests}} such functions are in `std`, and {{m seams.compilerTests}} in the compiler. The second number is of use only for a rebuild in Gloss that keeps the packages as they are.

The tests of the library are the ones that find what is wrong with a new *runtime* or a new *back end*, for they do ordinary things in great number. Start with packages that need little: `text`, `math`, `slices`. Those with tasks, clocks and sockets come last.

`gloss/std/internal/runtimetest` tests the runtime itself: tasks, channels, timers, stacks that grow, the collector, signals, and how a program ends that fails. It is run more than once, each time with another setting, because a runtime that works on one run has shown little:

{{check seams-shaken}}
| Setting | What it changes |
| --- | --- |
| `GLOSS_MAXPROCS=1` | one task at a time: what waits for another that is never started |
| `GLOSS_MAXPROCS=2` | two at a time: orders that do not occur with many |
| `GLOSS_GC=1` | a collection whenever the heap has grown by one part in a hundred |
| `GLOSS_DEBUG=gccheckmark=1` | after each marking a second one, with the program stopped, and a comparison |
| `GLOSS_MAXPROCS=2 GLOSS_DEBUG=clobberfree=1,gcstoptheworld=1` | freed memory is filled with a pattern, so that whoever still uses it is found |
| `GLOSS_DEBUG=cpu.all=off` | only the instructions that every machine has |

`scripts/check-runtime.sh` does this. With `GLOSS_GC=1` the language tests are worth running again, too: `testgloss` has a flag for it, `-env`, that sets variables for the programs and not for the compiler. [[The page on testing a runtime => T.5]] has the order in which to bring one up.

## The fixed point

The largest program that there is for a new compiler is the compiler. It has a property that no other test has. Compile the compiler's source with the real compiler: that is stage 1. Compile the same source with stage 1: that is stage 2. The two were made by different programs. But if stage 1 is right, it does what the source says, just as the real compiler does what the source says, and so **both have to write the same bytes**.

```pseudo | The test. tools is the compiler, the assembler, the linker, the build command and the program for formatting. R is the installed toolchain, which was built from the same source.
build the tools with R: stage 1
build the tools with stage 1: stage 2
for each tool:
    stage 1 and stage 2 have to be
            the same file
build a small program with R
        and with stage 1:
    the two have to be the same file
```

`scripts/selfhost.bash` does it, with everything compiled again and with the directory's names left out (`-a`, `-trimpath`). Three things have to be kept out of the files, since they are made from the tool that wrote them and would never be equal: the build ID, the identity of the linker that each tool carries, and for macOS the UUID. Without the UUID macOS does not start a program. So stage 1 is built twice: once with it, to be run, and once without it, to be compared.

If *your* compiler has the same source as the real one, that is all there is to it. If you have written it anew, in Gloss, there is one round more. The first compiler of yours was built by a stranger, the real one, whose code is different. The second was built by yours. The third is the first that was built by a compiler that was built by yours:

1. Build your compiler with the real one: *A*.
2. Build it with *A*: *B*. *A* and *B* do the same, but are different files if your compiler makes different code.
3. Build it with *B*: *C*. Now *B* and *C* have to be the same, byte for byte.

If they are not, one of two things is so. Either *A* and *B* do not do the same: your compiler translates itself wrongly somewhere. Or your compiler does not always write the same for the same input, because of [a map's order](order.md#maps), a time, an address or a name of a directory. Find out which, first: run *A* twice.

What the test does not show: a mistake that is in the source is in both, and the bytes are the same. A compiler that refuses a correct program will pass if its own source has no such thing in it. And [instructions that the compiler never uses in itself](../ref/arm64.md) are not tested at all. So it comes last, after the others and not in their place.

## Which first

| You have | Run |
| --- | --- |
| a lexer, a parser | the [comparison of the lists](open.md#tokens-and-tree) for every file of the tree |
| a checker | `testErrorCheck`; no message for any package of the library |
| a front end | the [archives that the real back end makes](stages.md#the-unit) of your units |
| a back end | [`both.sh`](compare.md#a-tool-in-place-of-the-installed-one) over the toolchain, and then the language tests that run |
| a linker | the running program, and then the build command itself, linked by yours |
| a runtime | [[the first boot => 7.10]], the language tests, `runtimetest` with the settings |
| all of it | the fixed point |

The tests do not come in the order of their size, but in that of what they need. Each finds in a minute what the next would show as a riddle.
