title: One stage among real ones
tab: Seams and oracles
chapter: T.1
place: 1
need: Required. Without it the first test of anything is the whole compiler.
search: How each stage of a rebuilt Gloss compiler is tested before the next one exists, by putting it between the stages of the released toolchain. The page names the six places where one side can be replaced, shows how to get the real output at each, how to hand in your own, and what of it has to be equal to the byte.

```graph | From the source to the running program. An arrow is a stage, and a box what it leaves for the next. At each box your work can take the place of the real one.
src -> tok : lexer
tok -> tree : parser
tree -> unit : checker, writer
unit -> arc : back end
arc -> exe : linker
exe -> out : the system
src : main.gl
tok : tokens
tree : tree
*unit : unit
arc : archive
exe : executable
out : total 15.14
```

A compiler prints nothing that is right until its last stage is there. Suppose you have written a lexer, a parser and half of a checker. Are they right? You could look at their output and think about it, for a hundred thousand lines. Or you could go on, and learn a year later that a program crashes because of a token.

There is a better way, as long as there is a compiler that works. Between any two of its stages lies something that one writes and the next reads: a list of tokens, a file, a table. Such a place is a **seam**. At a seam you can do two things. You can look at what the real stage has left there, and compare. And you can take away one side and put your own in its place, while everything before it and after it stays real. Then a lexer of yours is part of a compiler that makes running programs, on the day it is finished.

What gives the right answer to compare with is an **oracle**. Here it is the released toolchain. This page is about the seams. The next one [opens a seam inside the compiler](open.md), for a lexer or a parser. The third [compares over many packages and finds the first difference](compare.md), and the fourth has [the tests that come with Gloss](suites.md). Someone who has no toolchain that runs on their machine has no oracle either, and begins at [the end of this page](#with-no-toolchain).

## The six seams

| Seam | What crosses it | Is it a file? | Its form |
| --- | --- | --- | --- |
| tokens | kinds, places and lengths, and what the lexer found wrong | no: [it has to be opened](open.md#tokens-and-tree) | [the token](../lexer.md#the-token) |
| tree | nodes with their kinds and children | no: [the same](open.md#tokens-and-tree) | [[flat lists => 1.4]], and [the kinds](../ref/node-kinds.md) |
| unit | the checked package | yes, for a moment | [the container](../pkgbits/container.md), with [these elements](../ref/unit-codes.md) |
| archive | what other packages need to know, code, data and relocations | yes | [the object file](../ref/object-file.md) |
| executable | the program | yes | [ELF](../ref/elf.md), [Mach-O](../ref/mach-o.md) |
| packages of the tree | the runtime's functions, and any other package | source, [in a copy of the tree](open.md#a-package-of-the-tree), or archive | [the calls that the compiler makes](../ref/runtime-calls.md) |

The assembler stands beside the compiler: it reads text, and leaves an object that goes into the same archive.

The source tree changes with each release, and these forms with it. Take the toolchain and the source of one release, and stay with it.

## The tools by hand

The build command hides the seams: it runs each tool and puts the results into its cache. So for testing you run the tools yourself. The front end and the back end are one program, `glossc`, and the linker is `glosslink`. `$T` is the directory with them, `pkg/tool/` and the name of the machine.

`glossc` does not know where the packages are that a program imports. A file tells it, the [[importcfg]], a line for each. The build command knows them:

```run | main.gl is the running program. The last command prints what every test of this section is about.
gloss list -deps -export -f \
	'{{if .Export}}packagefile {{.ImportPath}}={{.Export}}{{end}}' \
	main.gl | grep -v command-line-arguments >importcfg
"$T/glossc" -p main -importcfg importcfg -pack -o real.a main.gl
"$T/glosslink" -importcfg importcfg -o prog real.a
./prog
```

```output
total 15.14
```

`command-line-arguments` is what the build command calls the program itself, and it is not among its own imports. `-p main` is the package's path, `-pack` asks for an archive. More [flags](../ref/flags.md) are not needed here. The build command gives a few more, so its archive is not the same to the byte as this one. That does not matter, as long as both sides of a comparison get the same.

## The archive and the executable

These two are files, and nothing could be simpler. In place of `real.a` give the linker an archive that your back end has written. In place of `prog` start the program that your linker has written. In the next lines `cp` stands where your stage will stand:

```run | An archive of your own, linked by the real linker.
cp real.a mine.a      # your back end
"$T/glosslink" -importcfg importcfg -o prog2 mine.a
cmp prog prog2 && echo the same program
```

```output
the same program
```

The archive of a package that others import has a second reader, the compiler of those others. If yours differs in what it tells them, in its [[export data]], they have to be compiled again. Give them an importcfg in which the line of this package names your file. The linker notices if it was forgotten: each object has the [[fingerprint]] of the export data it was compiled with, and it says `fingerprint mismatch`.

An executable for macOS has a hash of each of its pages, and a signature over them. Change a byte, and the system ends the program with status 137 before it has done anything. `codesign -f -s - prog` signs it again. Linux looks at no such thing.

## The unit

The unit is a file as well, but only for a moment. The front end writes it, starts the back end on it in the same process, and the back end removes it as soon as it has been read. To get hold of it, tell the back end to read another. Its flag `-glossunit` names the file, and what stands on the command line counts for more than what the front end adds. Then the real unit is written and nobody takes it away:

```run | A unit is caught. The file none does not exist, so the back end stops, and the unit stays in the directory that TMPDIR names.
mkdir units
TMPDIR=$PWD/units "$T/glossc" -p main -importcfg importcfg \
	-glossunit none -o none.a main.gl || echo "status $?"
mv units/glossunit-* real.unit
```

```output
<unknown line number>: internal compiler error: -glossunit: open none: no such file or directory (please report)
status 3
```

The same flag hands in yours:

```run | A unit of your own, compiled by the real back end.
cp real.unit mine.unit     # your front end
TMPDIR=$PWD/units "$T/glossc" -p main -importcfg importcfg \
	-pack -glossunit mine.unit -o mine.a main.gl
cmp real.a mine.a && echo the same archive
ls mine.unit 2>/dev/null || echo the unit is gone
```

```output
the same archive
the unit is gone
```

The back end removes the file that it was given, too. Give it a copy.

The real front end still runs before the back end, on the file at the end of the line, and what it makes is thrown away. So it has to accept that file. When your front end is meant to take a program that the real one refuses, put any correct one there, `fn main() {}`: nothing of it gets into the archive.

## What has to be equal

"The same" means different things at different seams. As a rule:

| Seam | Compare | Do not ask for |
| --- | --- | --- |
| tokens | every line of [the list](open.md#tokens-and-tree) | |
| tree | the nodes, from the root down: kind, start, end, children | the numbers of the nodes |
| unit | the archive that the real back end makes of it | the bytes of the unit |
| [[SSA after a pass => T.3]] | the dumps, value by value, with their numbers and their order | |
| archive | every byte | |
| executable | every byte, with the same `-buildid` | |

The fourth row is a seam inside the back end that has no file, but [a dump](../ref/passes.md) for each pass. There the order counts, and [it has been shown how much](order.md#the-random-numbers): the same values in another order end in other bytes.

Equal bytes are the stronger test, and an easy one. If your output is the same as the real one's for a thousand packages, you need no other test. But a difference is not yet a mistake. Whether to remove it is a question of what it costs. A difference that stays hides all later ones in the same file.

### What a unit may have otherwise

The numbers of the elements in a unit are the front end's own affair. So do not try to give yours the real one's numbers. It is enough that your archive is right. In the table the real back end made an archive of the changed unit of `main`:

{{check seams-free}}
| Changed in the unit | The archive is |
| --- | --- |
| `strings in another order` | the same |
| `types in another order` | the same |
| `objects in another order` | the same |
| `bodies in another order` | the same |
| `an element that nothing refers to` | the same |
| `another hash at the end` | the same: nobody looks at it |
| `packages in another order` | another one |

This was tried on more than the running program. All {{m seams.packages}} packages of the compiler and of what it needs gave the same archives with strings, names of files, types, objects and bodies turned round, all at once. With the packages turned round, {{m seams.unitPackages}} of them gave another archive.

To turn sections round is also a good first test of your own reader and writer of units, long before there is a front end to feed them. To copy the bytes proves nothing. This proves that you know every place where a number stands:

1. Leave the section `Meta` as it is. Its elements 0 and 1 are the two [roots](../pkgbits/container.md#elements), and every reader begins there.
2. Turn round the elements of the other sections that you choose. `Name`, `Obj`, `ObjExt` and `ObjDict` go together or not at all, because an object has *one* number in the four.
3. In the [list of references](../pkgbits/container.md#references) of every element, those of `Meta` too, change each that leads into a section you have turned: the number *n* becomes *k* - 1 - *n*, where *k* is how many elements that section has. The order of the list stays.
4. Leave the fields behind the list alone. They have places in this list, and no numbers of elements.
5. Write the file. Each end of an element has to be added up again, since a changed reference may need another number of bytes, and the hash at the end is made anew.

### What an archive may have otherwise

An archive is another matter. The order of the symbols in it decides where they lie in the program. Two archives with the symbols in two orders give two programs that do the same, at other addresses. Then you cannot compare the programs any more, and that is the reason to go for equal bytes here even though nothing needs them.

In this table the real linker made a program with a changed archive, once in the place of `main`, and once in that of a package that others import, `gloss/std/fmt` and `runtime`:

{{check seams-moved}}
| Changed in the archive | Of `main`: the program is | Of an import: the program is |
| --- | --- | --- |
| `strings elsewhere` | the same | the same |
| `no RefNames` | the same | the same |
| `another date` | the same | the same |
| `no export data` | the same: only the compiler reads it | the same |
| `equal relocations in another order` | the same | another one. With `-w`, without debugging information, it is the same |
| `relocations in another order` | another one | another one, and it may crash |
| `no fingerprints in Autolib` | the same | refused: `fingerprint mismatch` |

The two columns differ in two rows, so one test with `main` is not enough.

*Equal* relocations are those of one symbol with one offset. Some only say that a type is used, and all of those have the offset 0. The linker describes types for the debugger in the order in which it meets them there. So the order is seen in the section `__debug_info`, or `.debug_info` on Linux, and in what is computed from its bytes, such as a hash. Of the {{m seams.linked}} packages that the running program has on Linux with arm64, {{m seams.equalRelocs}} have such relocations, and with {{m seams.equalRelocsSeen}} of them another order gave another program. This is one reason why the [sort of the relocations](order.md#where-equal-entries-can-be-seen) has to be the real one.

The relocations of a symbol as a whole may *not* be turned round. In a type descriptor three relocations of the kind [`R_METHODOFF`](../ref/relocations.md) stand one behind the other for each method: its type, and its two entries. They have rising offsets. The linker goes by their order, takes the first as the type, and leaves out methods that nobody can call. Turned round in `gloss/std/io`, they made a program that jumps to a function that is not there. With all other packages of the running program it printed the right total, so such a mistake can stay unseen for long. Write the relocations in the order of their offsets.

A *fingerprint* in `Autolib` is what an object expects of a package that it imports. The linker keeps one for each package, with zeros for "not known". When an object names a package that is not read yet, and was not named before, its fingerprint is kept. When the package is read, a kept zero is replaced by the package's own, and anything else has to be equal to that. After this every object that names the package has to have the same number, and zeros are not the same. `main` is read first, so its zeros are always replaced. With all other packages that import anything they are an error. An object of the assembler has no fingerprint of its own and names no packages, so it is not concerned.

Moving the strings is the test for a writer of objects that turning sections round is for one of units:

1. Put a few bytes, say seven, between the header of the object, which has 96 bytes, and the first string.
2. Add seven to each of the 19 offsets in the header.
3. Add seven to the offset in every `string` of [the records](../ref/object-file.md#the-records): in `Autolib`, `PkgIndex`, `Files`, the five blocks of symbols, and `RefNames`. An empty string has the length 0, and what its offset says is not read.
4. Change nothing else. All other numbers count entries, or bytes from the beginning of a block or a symbol.
5. Write the new size into the header of the member, and add a zero byte behind the member if the size has become odd.

Do this with a package that the program really contains. The linker reads only what `main` imports and what that imports in turn. With an archive that it never opens every test succeeds.

## What is refused

Some mistakes are found by the stage that reads. Most are not: the stages trust each other, and what is wrong comes out as a crash far away.

{{check seams-refused}}
| In | Wrong | Status | Message |
| --- | --- | --- | --- |
| a unit | `version 5` | `3` | `export data version 5 is greater than maximum supported version 4` |
| a unit | `a byte is missing` | `3` | `assertion failed` |
| a unit | `a type is a string` | `3` | `assertion failed` |
| an archive | `another version of the toolchain` | `2` | `linked object header mismatch` |
| an archive | `another magic` | `2` | `cannot read object file` |
| the archive of `main` | `the size of __.PKGDEF is 2 too large` | `2` | `not package main` |
| the archive of an import | `the size of __.PKGDEF is 2 too large` | `1` | `reference to nonexistent package` |
| the archive of `main` | `the size of _go_.o is 2 too large` | `0` | nothing is said, and the program is the same |
| an archive | `made for another export data` | `2` | `fingerprint mismatch` |

In the first line of an object is the version of the toolchain, and the linker wants the same in every object of a program. So your archives have to say that they were made by the release you compare with.

The sizes show how far a mistake can be from its message. If the size of the first member is wrong, the linker looks for the second header at the wrong place, and finds no object. It does not say so. It says that the package is not there. The size of the *last* member is hardly looked at, since the object says itself where its parts are. And a member in which the linker finds no Gloss object is taken for an object of C. Then it looks for `runtime/cgo`, or starts a C compiler. If you see `loadinternal: cannot find runtime/cgo` or a message of `clang` or `gcc`, look at the headers of your members first.

## With no toolchain

On a machine for which there is no Gloss, or if you do not want to use it, there is nothing to put your stage between. Four things take the oracle's place:

1. **The dumps on these pages.** The running program is shown at every stage, for all three machines, with offsets and bytes. That is one example, but a complete one.
2. **What must be so whatever the input is.** The tokens cover the file. The tree gives the text back. Each value is defined before it is used. Each page that teaches a stage has such rules, and they are tests that need no answer.
3. **Your own stage read back.** A reader of the unit, the object or the instructions, written from the page and not from your writer, finds where the two of you understood the page differently.
4. **The program's output.** Every test of [compiler/tests](suites.md) says what it prints. As soon as you can run a program at all, you have several hundred.

A toolchain for *another* machine is still an oracle for most of it. It makes code for all three machines on each of them: `GLOSS_OS=linux GLOSS_ARCH=amd64` before the commands above. Everything up to the executable can be compared. Only running it needs the machine.

[[The first compiler => Z.1]] is written in this situation. Later, when your compiler can compile itself, it is its own oracle in one respect: [the third round must be the same as the second](suites.md#the-fixed-point).
