title: One stage among real ones
tab: Seams and oracles
chapter: T.1
place: 1
need: Required. Without it the first test of anything is the whole compiler.
search: How each stage of a rebuilt Gloss compiler is tested before the next one exists, by putting it between the stages of the released toolchain. The page names the six places where one side can be replaced, shows how to get the real output at each, how to hand in your own, and what of it has to be equal to the byte.

```graph right | From the source to the running program. An arrow is a stage, and a box what it leaves for the next. At each box your work can take the place of the real one.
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

What gives the right answer to compare with is an **oracle**. Here it is the released toolchain. This page is about the seams. The next one [compares over many packages and finds the first difference](compare.md), and the third has [the tests that come with Gloss](suites.md). Someone who has no toolchain that runs on their machine has no oracle either, and begins at [the end of this page](#with-no-toolchain).

## The six seams

| Seam | What crosses it | Is it a file? | Its form |
| --- | --- | --- | --- |
| tokens | kinds, places and lengths, and what the lexer found wrong | no | [the token](../lexer.md#the-token) |
| tree | nodes with their kinds and children | no | [[flat lists => 1.4]], and [the kinds](../ref/node-kinds.md) |
| unit | the checked package | yes, for a moment | [the container](../pkgbits/container.md), with [these elements](../ref/unit-codes.md) |
| archive | what other packages need to know, code, data and relocations | yes | [the object file](../ref/object-file.md) |
| executable | the program | yes | [ELF](../ref/elf.md), [Mach-O](../ref/mach-o.md) |
| packages of the tree | the runtime's functions, and any other package | source or archive | [the calls that the compiler makes](../ref/runtime-calls.md) |

The assembler has the third and the fourth of these on its two sides: it reads text, and leaves an object that goes into the same archive.

The tree changes with each release, and so do its forms. Take the toolchain and the source of one release, and stay with it.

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

## Tokens and tree

Between the lexer, the parser and the checker nothing is written. The tokens are a list in memory, and the tree is a few more. So this seam has to be opened first, with a change of the compiler's source, which you have, and a form for the lists, which you may choose. The one here is plain text, a line for each thing:

```text
token KIND START LENGTH
node KIND START END CHILD...
error START MESSAGE
older
```

A child is `t` or `n` and the number of a token or a node. Both count from 0, in the order of the lines. The last node is the root. The tokens are those that the parser has at the end, for it [splits some](../lexer-parser.md#splitting-a-closing-angle). `older` stands there only if the file [ends its statements with line breaks](../lexer-after.md#files-of-older-gloss).

This program prints the real lists. It needs nothing but the released toolchain, whose own lexer and parser it imports:

```file seams/form.gl | Its word says what to print: tokens, tree, or bare. The source comes on standard input.
import std.cmd.glossc.cst;
import std.cmd.glossc.syntax;
import std.fmt;
import std.io;
import std.os;

fn main() {
	val src = string(io.readAll(io.stdin()).expect("standard input"));
	if os.args()[0] == "tokens" {
		val tokens, errors = syntax.scan(src);
		for t in tokens {
			fmt.println("token", name(t.kind), t.start, t.len);
		}
		for e in errors {
			fmt.println("error", e.start, e.message);
		}
		return;
	}
	val tree = cst.parse(src);
	var leaves: Map<int, cst.SyntaxToken> = {};
	var nodes: List<string> = [];
	for i in tree.nodeCount() {
		val n = tree.node(i);
		var line = fmt.sprint("node ", name(n.kind()), " ", n.start(), " ", n.end());
		for c in n.elements() {
			match c {
				ChildNode(m) => line += fmt.sprint(" n", m.id()),
				ChildToken(t) => {
					leaves[t.id()] = t;
					if os.args()[0] != "bare" || !syntax.isTrivia(t.kind()) {
						line += fmt.sprint(" t", t.id());
					}
				},
			}
		}
		nodes.push(line);
	}
	for i in len(leaves) {
		val t = leaves[i];
		fmt.println("token", name(t.kind()), t.start(), t.end() - t.start());
	}
	for l in nodes {
		fmt.println(l);
	}
	for e in tree.errors() {
		fmt.println("error", e.start, e.message);
	}
	if !tree.semis() {
		fmt.println("older");
	}
}

// name is the name of a kind: Ident for TokenKind.Ident.
fn name(kind: any) string {
	return fmt.sprint(kind).cut(".").unwrap(("", "")).1;
}
```

```run | The tokens and the nodes of the smallest program.
gloss build -o form seams/form.gl
printf 'fn main() {}' | ./form tree
```

```output
token Fn 0 2
token Whitespace 2 1
token Ident 3 4
token LParen 7 1
token RParen 8 1
token Whitespace 9 1
token LBrace 10 1
token RBrace 11 1
node ParamList 7 9 t3 t4
node Block 10 12 t6 t7
node FnDecl 0 12 t0 t1 t2 n0 t5 n1
node SourceFile 0 12 n2
```

The list has an [empty token](../lexer.md#the-rules-a-list-of-tokens-obeys) of the kind `EOF` at its end, which is in no node, so this program does not see it in a tree. Give it all the same if yours has it: the reader below does not mind.

Now the other direction. The parser calls [`scan`](../lexer-after.md#the-word-opaque) for its tokens, and everything that wants a tree calls `parse`. Two new files give these names to functions that ask a program, if a variable names one, and call the old ones if not:

```file seams/scan.gl | It becomes a file of the package syntax.
package syntax;

import std.fmt;
import std.os;
import std.process;
import std.unsafe;

// scan asks the program of SEAM_LEXER for the tokens, if there is one.
pub fn scan(src: string) (List<Token>, List<LexError>) {
	val out = match seam("SEAM_LEXER", src) {
		Some(s) => s,
		None => return ownScan(src),
	};
	return readTokens(out), readErrors(out);
}

// seam gives src to the program that a variable names. The program must
// not see the variables: it may have been built from this very tree.
pub fn seam(name: string, src: string) ?string {
	val words = os.env(name).map(v => v.words().collect()).unwrap([]);
	if len(words) == 0 {
		return None;
	}
	return Some(process.command(words[0], ...words[1:]).unsetEnv("SEAM_LEXER", "SEAM_PARSER").input(src).run().expect(name).stdout);
}

pub fn readTokens(form: string) List<Token> {
	var kinds: Map<string, TokenKind> = {};
	for i in 256 {
		val k = kindAt(u8(i));
		kinds[fmt.sprint(k).trimPrefix("TokenKind.")] = k;
		if k == TokenKind.EOF {
			break;
		}
	}
	var out: List<Token> = [];
	for l in form.lines().filter(l => l.startsWith("token ")) {
		val w = l.words().collect();
		out.push(Token(kind: kinds.get(w[1]).expect(l), start: number(w[2]), len: number(w[3])));
	}
	return out;
}

pub fn readErrors(form: string) List<LexError> {
	var out: List<LexError> = [];
	for l in form.lines() {
		if val Some(rest) = l.cutPrefix("error ") {
			val at, message = rest.cut(" ").expect(l);
			out.push(LexError(message: message, start: number(at)));
		}
	}
	return out;
}

pub fn number(s: string) u32 { return u32(int.parse(s).expect(s)); }

// kindAt is the kind with a number: a kind is one byte.
fn kindAt(n: u8) TokenKind { unsafe {
	return *(*TokenKind)(unsafe.Pointer(&n));
}}
```

```file seams/parse.gl | It becomes a file of the package cst.
package cst;

import std.fmt;
import std.unsafe;

import compiler.syntax;

// parse asks the program of SEAM_PARSER for the tree, if there is one.
pub fn parse(src: string) *Tree {
	val out = match syntax.seam("SEAM_PARSER", src) {
		Some(s) => s,
		None => return ownParse(src),
	};
	var kinds: Map<string, NodeKind> = {};
	for i in 256 {
		val k = kindAt(u8(i));
		kinds[fmt.sprint(k).trimPrefix("NodeKind.")] = k;
		if k == NodeKind.TypePat { // the last one
			break;
		}
	}
	val t = &Tree(src: src, tokens: syntax.readTokens(out), errors: syntax.readErrors(out).map(e => SyntaxError(message: e.message, start: e.start)).collect(), semis: !out.endsWith("\nolder\n"));
	for l in out.lines().filter(l => l.startsWith("node ")) {
		val w = l.words().collect();
		val first = len(t.children);
		for c in w[4:] {
			t.children.push(Child(isNode: c.startsWith("n"), index: int(syntax.number(c[1:]))));
		}
		t.nodes.push(NodeData(kind: kinds.get(w[1]).expect(l), parent: -1, first: first, count: len(w) - 4, start: syntax.number(w[2]), end: syntax.number(w[3])));
	}
	for i, n in t.nodes {
		for c in t.children[n.first:n.first + n.count] {
			if c.isNode {
				t.nodes[c.index].parent = i;
			}
		}
	}
	t.rootIndex = len(t.nodes) - 1;
	return t;
}

// kindAt is the kind with a number: a kind is one byte.
fn kindAt(n: u8) NodeKind { unsafe {
	return *(*NodeKind)(unsafe.Pointer(&n));
}}
```

The change is made in a copy of the tree, so that the toolchain you compare with stays what it was:

```file seams/open.sh | A copy of the tree with both seams open, and the compiler built from it. The variable GLOSS_ROOT says which tree the build command works on.
mkdir tree
(cd "$ROOT" && tar cf - gloss.toml compiler prelude runtime std sys) |
	(cd tree && tar xf -)
ln -s "$ROOT/pkg" tree/pkg
cd tree/compiler/lib
sed 's/^pub fn scan(/fn ownScan(/' "$ROOT/compiler/lib/syntax/syntax.gl" >syntax/syntax.gl
sed 's/^pub fn parse(/fn ownParse(/' "$ROOT/compiler/lib/cst/parser.gl" >cst/parser.gl
cp ../../../seams/scan.gl syntax/seam.gl
cp ../../../seams/parse.gl cst/seam.gl
cd ../bin/glossc
GLOSS_ROOT=$(cd ../../.. && pwd) gloss build -trimpath -o ../../../../glossc-open .
```

```run slow | The compiler with open seams gets the tokens and the trees of the program form in place of its own.
sh -eu seams/open.sh
compile() {
	./glossc-open -p main -importcfg importcfg -pack -o open.a main.gl
	cmp real.a open.a && echo the same archive
}
SEAM_LEXER="$PWD/form tokens"; export SEAM_LEXER
compile
unset SEAM_LEXER
SEAM_PARSER="$PWD/form tree"; export SEAM_PARSER
compile
SEAM_PARSER="$PWD/form bare"
compile
```

```output
the same archive
the same archive
the same archive
```

With `bare` the nodes have no spaces and comments among their children, and the archive is the same. So the compiler does not look for them there.

Your lexer or parser goes into the place of `form`. It is a program in any language that reads a source file and prints lines. It is started for each file, and a second time for some, so a large package takes a few seconds. If a compiler like this meets a wrong list, it may do anything: a token that is missing is a syntax error, but a wrong offset is a name with a letter too few, or a crash. So compare the lists as text first, and use the seam for what the lists do not show.

## A package of the tree

Every package of the tree is a seam too. What crosses it are the names that other packages use of it. The runtime is the largest of them, and [[the smallest runtime => 7.10]] is a replacement of all of it. The [heap and the sort](order.md) are two small ones. It works in the same way: copy the tree, change files of the package in the copy, and let the build command work on the copy.

- If the package is a part of a *program*, such as the runtime, build a program with it: `GLOSS_ROOT=$PWD/tree gloss build -a -o prog main.gl`. The build command finds by the contents of the files that they are others, and compiles everything again that depends on them. `-a` is only for those who do not trust it.
- If it is a part of the *compiler*, build the compiler, as above, and compile something with it. Then you have two compilers to [compare](compare.md).

Keep the names, types and results of all `pub` declarations of the package, and in the runtime the [functions that are called by name](../ref/runtime-calls.md). The rest may change.

A compiler or a linker with a broken runtime in it does not start, or never ends. Then nothing can be built with it, the next runtime included. That is one more reason to work on a copy. Try a small program first, under a time limit.

## What has to be equal

"The same" means different things at different seams. This is what may differ, and what then becomes of the output. For a unit the archive is compared that the real back end makes of it, for an archive the program that the real linker makes.

{{check seams-free}}
| In the | Changed | What the next stage makes of it |
| --- | --- | --- |
| unit | `strings in another order` | the same |
| unit | `types in another order` | the same |
| unit | `objects in another order` | the same |
| unit | `bodies in another order` | the same |
| unit | `an element that nothing refers to` | the same |
| unit | `another hash at the end` | the same: nobody looks at it |
| unit | `packages in another order` | another archive |
| archive | `strings elsewhere` | the same |
| archive | `no RefNames` | the same |
| archive | `another date` | the same |
| archive | `equal relocations in another order` | the same: those of a symbol with one offset |
| archive | `no fingerprints in Autolib` | the same, and the check of fingerprints is off |
| archive | `no export data` | the same: only the compiler reads it |
| archive | `relocations in another order` | another program, which prints the same |

The numbers of the elements in a unit are the front end's own affair. So do not try to give yours the real one's numbers. It is enough that your archive is right. This was tried on more than the running program: with each of the five orders turned round, the {{m seams.packages}} packages of the compiler and all that it needs gave the same archives, but for the order of the packages, which was seen in {{m seams.unitPackages}} of them. The same goes for the tree. The order of its nodes may be any, if the last is the root.

An archive is another matter. The order of the symbols in it decides where they lie in the program. Two archives with the symbols in two orders give two programs that do the same, at other addresses. Then you cannot compare the programs any more, and that is the reason to go for equal bytes here even though nothing needs them.

As a rule:

| Seam | Compare | Do not ask for |
| --- | --- | --- |
| tokens | every line | |
| tree | the nodes, from the root down: kind, start, end, children | the numbers of the nodes |
| unit | the archive that comes of it | the bytes of the unit |
| [[SSA after a pass => T.3]] | the dumps, value by value, with their numbers and their order | |
| archive | every byte | |
| executable | every byte, with the same `-buildid` | |

The fourth row is a seam inside the back end that has no file, but [a dump](../ref/passes.md) for each pass. There the order counts, and [it has been shown how much](order.md#the-random-numbers): the same values in another order end in other bytes.

Equal bytes are the stronger test, and an easy one. If your output is the same as the real one's for a thousand packages, you need no other test. But a difference is not yet a mistake. Whether to remove it is a question of what it costs. A difference that stays hides all later ones in the same file.

## What is refused

Some mistakes are found by the stage that reads. Most are not: the stages trust each other, and what is wrong comes out as a crash far away.

{{check seams-refused}}
| In the | Wrong | Status | Message |
| --- | --- | --- | --- |
| unit | `version 5` | `3` | `export data version 5 is greater than maximum supported version 4` |
| unit | `a byte is missing` | `3` | `assertion failed` |
| unit | `a type is a string` | `3` | |
| archive | `another version of the toolchain` | `2` | `linked object header mismatch` |
| archive | `another magic` | `2` | `cannot read object file` |
| archive | `the size of a member is wrong` | `2` | |
| archive | `made for another export data` | `2` | `fingerprint mismatch` |

In the first line of an object is the version of the toolchain, and the linker wants the same in every object of a program. So your archives have to say that they were made by the release you compare with.

## With no toolchain

On a machine for which there is no Gloss, or if you do not want to use it, there is nothing to put your stage between. Four things take the oracle's place:

1. **The dumps on these pages.** The running program is shown at every stage, for all three machines, with offsets and bytes. That is one example, but a complete one.
2. **What must be so whatever the input is.** The tokens cover the file. The tree gives the text back. Each value is defined before it is used. Each page that teaches a stage has such rules, and they are tests that need no answer.
3. **Your own stage read back.** A reader of the unit, the object or the instructions, written from the page and not from your writer, finds where the two of you understood the page differently.
4. **The program's output.** Every test of [compiler/tests](suites.md) says what it prints. As soon as you can run a program at all, you have several hundred.

A toolchain for *another* machine is still an oracle for most of it. It makes code for all three machines on each of them: `GLOSS_OS=linux GLOSS_ARCH=amd64` before the commands above. Everything up to the executable can be compared. Only running it needs the machine.

[[The first compiler => Z.1]] is written in this situation. Later, when your compiler can compile itself, it is its own oracle in one respect: [the third round must be the same as the second](suites.md#the-fixed-point).
