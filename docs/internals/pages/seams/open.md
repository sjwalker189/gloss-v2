title: Opening a seam inside the compiler
tab: Opening a seam
chapter: T.1
place: 2
need: Required to put a lexer or a parser of your own into the real compiler. Without it their output can only be compared as text.
search: How a rebuilt lexer or parser takes the place of the real one inside the Gloss compiler. The page gives tokens and tree a form as text, prints the real ones, changes two functions of the compiler so that they ask another program, and shows how any package of the source tree is replaced and tested in the same way.

```graph right | The compiler with a seam opened. The function `scan` asks the program that the variable names, and the parser works on what it prints.
src -> scan
scan -> yours
yours -> scan2
scan2 -> parser
src : main.gl
scan : scan / SEAM_LEXER is set
*yours : your lexer / prints lines
scan2 : scan / reads the lines
parser : the real parser
```

Between some stages stands a file, and [the page before](stages.md) puts yours in its place. Others hand over a list in memory, or are only functions that other packages call. There is nothing to replace, unless you change the source. This page opens two such places.

## Tokens and tree

Between the lexer, the parser and the checker nothing is written. The tokens are a list in memory, and the tree is a few more. To open this seam takes a change of the compiler's source, which you have, and a form for the lists, which you may choose. The one here is plain text, a line for each thing:

```text
token KIND START LENGTH
node KIND START END CHILD...
error START "MESSAGE"
older
```

A child is `t` or `n` and the number of a token or a node. Both count from 0, in the order of the lines. The last node is the root. The tokens are those that the parser has at the end, for it [splits some](../lexer-parser.md#splitting-a-closing-angle). A message stands between quotes and [with escapes](numbers.md#a-text-between-quotes), for it may quote a string of the source that goes over several lines. `older` is the last line, and is there only if the file [ends its statements with line breaks](../lexer-after.md#files-of-older-gloss).

This program prints the real lists. It needs nothing but the released toolchain, whose own lexer and parser it imports:

```file seams/form.gl | Its word says what to print: tokens, tree, or bare. The source comes on standard input.
import std.cmd.glossc.cst;
import std.cmd.glossc.syntax;
import std.fmt;
import std.io;
import std.os;
import std.text;

fn main() {
	val src = string(io.readAll(io.stdin()).expect("standard input"));
	if os.args()[0] == "tokens" {
		val tokens, errors = syntax.scan(src);
		for t in tokens {
			fmt.println("token", name(t.kind), t.start, t.len);
		}
		for e in errors {
			fmt.println("error", e.start, text.quote(e.message));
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
		fmt.println("error", e.start, text.quote(e.message));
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
import std.text;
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
			out.push(LexError(message: text.unquote(message).expect(l), start: number(at)));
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

```run slow | The compiler with open seams gets the tokens and the trees of the program form in place of its own. The importcfg and real.a are made as on the page before.
sh -eu seams/open.sh
gloss list -deps -export -f \
	'{{if .Export}}packagefile {{.ImportPath}}={{.Export}}{{end}}' \
	main.gl | grep -v command-line-arguments >importcfg
"$T/glossc" -p main -importcfg importcfg -pack -o real.a main.gl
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
# and what is wrong with a file
printf 'fn main() {\n\tval s = "a\nb\\q";\n\tval = 1;\n}\n' >wrong.gl
printf 'fn main() {\n\tval s = 1\n}\n' >lines.gl
for f in wrong.gl lines.gl; do
	"$T/glossc" -p main -importcfg importcfg -o x.a $f 2>real.txt || echo "status $?"
	./glossc-open -p main -importcfg importcfg -o x.a $f 2>open.txt || echo "status $?"
	cmp real.txt open.txt && echo the same messages
done
```

```output
the same archive
the same archive
the same archive
status 2
status 2
the same messages
status 2
status 2
the same messages
```

With `bare` the nodes have no spaces and comments among their children, and the archive is the same. So the compiler does not look for them there.

Your lexer or parser goes into the place of `form`. It is a program in any language that reads a source file and prints lines. It is started for each file, and a second time for some, so a large package takes a few seconds. If a compiler like this meets a wrong list, it may do anything: a token that is missing is a syntax error, but a wrong offset is a name with a letter too few, or a crash. So compare the lists as text first, and use the seam for what the lists do not show.

## A package of the tree

Every package of the tree is a seam too. What crosses it are the names that other packages use of it. The runtime is the largest of them, and [[the smallest runtime => 7.10]] is a replacement of all of it. The [heap and the sort](order.md) are two small ones. It works in the same way: copy the tree, change files of the package in the copy, and let the build command work on the copy.

- If the package is a part of a *program*, such as the runtime, build a program with it: `GLOSS_ROOT=$PWD/tree gloss build -o prog main.gl`. The build command finds by the contents of the files that they are others, and compiles everything again that depends on them.
- If it is a part of the *compiler*, build the compiler, as `open.sh` does, and compile something with it. Then you have two compilers to [compare](compare.md).

Keep the names, types and results of all `pub` declarations of the package, and in the runtime the [functions that are called by name](../ref/runtime-calls.md). The rest may change.

A compiler or a linker with a broken runtime in it does not start, or never ends. Then nothing can be built with it, the next runtime included. That is one more reason to work on a copy. Try a small program first, under a time limit.
