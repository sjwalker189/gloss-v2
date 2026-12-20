# Your first hour with Gloss

This takes you from nothing installed to a small program with a package
of its own, tests, and a binary for another machine. Every file and
command here was run as written, on the release of 19 December 2026.

## Install

Gloss runs on macOS on Apple silicon and on Linux on arm64 or amd64. It
needs nothing else installed: no C compiler, no Go.

Download the release for your machine, check it, and unpack it:

```sh
base=https://github.com/sjwalker189/gloss-v2/releases/latest/download
case "$(uname -s)-$(uname -m)" in
	Darwin-arm64) target=darwin-arm64 ;;
	Linux-x86_64) target=linux-amd64 ;;
	Linux-aarch64 | Linux-arm64) target=linux-arm64 ;;
esac
curl -fsSLO $base/SHA256SUMS
file=$(awk '{print $2}' SHA256SUMS | grep -E "^gloss-[0-9v].*-$target\.tar\.gz$")
curl -fsSLO "$base/$file"
grep " $file$" SHA256SUMS | shasum -a 256 -c -   # on Linux without shasum: sha256sum -c -
tar -xzf "$file"
```

That leaves a directory `gloss`. Put its `bin` on your PATH (add the
line to your shell's startup file to keep it):

```sh
export PATH=$PWD/gloss/bin:$PATH
gloss version
```

To build Gloss from its source instead, see the [README](../../README.md).

## Hello

A program is a directory with a `main` function in it. Source files end
in `.gl`.

```sh
mkdir hello && cd hello
```

`main.gl`:

```gloss
import "fmt";

fn main() {
	fmt.println("hello, gloss");
}
```

```sh
gloss run .              # compile and run
gloss build -o hello .   # or build the program, then run it
./hello
gloss watch .            # run it, and again whenever its source changes
```

Statements end with `;`. A line break is only white space.

## A program with a package of its own

A package is a directory of `.gl` files, named after the directory. A
program imports its own packages by relative path and the standard
library's by name. This one counts the words in a file:

```
wordcount/
	main.gl
	count/
		count.gl
		count_test.gl
```

`count/count.gl`. Only `pub` declarations are visible to importers:

```gloss
import "text";

// words returns the words of s in lower case, without punctuation.
pub fn words(s: string) List<string> {
	return text.splitOn(text.toLower(s), r => !(r >= 'a' && r <= 'z' || r == '\''))
		.filter(w => w != "")
		.collect();
}

// tally counts how often each word of s appears.
pub fn tally(s: string) Map<string, int> {
	return words(s).iter().countBy(w => w);
}

// top returns the n most frequent words of s, most frequent first, and
// alphabetically among equals.
pub fn top(s: string, n: int) List<(string, int)> {
	var pairs = tally(s).entries().collect();
	pairs.sortBy((a, b) => {
		if a.1 != b.1 {
			return b.1 - a.1;
		}
		return text.compare(a.0, b.0);
	});
	return pairs.take(n).collect();
}
```

`main.gl`. Reading a file gives a `Result`, and `match` must handle
both of its cases:

```gloss
import "fmt";
import "fs";
import "os";
import "./count";

fn main() {
	val args = os.args();
	if len(args) < 1 {
		fmt.println("usage: wordcount <file>");
		os.exit(2);
	}
	match fs.readText(args[0]) {
		Ok(text) => {
			for entry in count.top(text, 5) {
				val word, n = entry;
				fmt.println(n, word);
			}
		},
		Err(e) => {
			fmt.println("wordcount:", e);
			os.exit(1);
		},
	}
}
```

```sh
cd wordcount
printf 'the cat and the hat and the bat\n' > sample.txt
gloss run . sample.txt
```

```
3 the
2 and
1 bat
1 cat
1 hat
```

`gloss run . missing.txt` prints `wordcount: missing.txt: not found` and
exits with status 1.

## Tests

Tests live beside the code in files ending `_test.gl`, as `pub`
functions whose names start with `test`.

`count/count_test.gl`:

```gloss
import "testing";

pub fn testWords(t: *testing.T) {
	val got = words("Don't panic. DON'T!");
	if len(got) != 3 || got[0] != "don't" || got[1] != "panic" {
		t.error(`words = ${got}`);
	}
}

pub fn testTop(t: *testing.T) {
	val got = top("b a b c a b", 2);
	if len(got) != 2 || got[0] != ("b", 3) || got[1] != ("a", 2) {
		t.error(`top = ${got}`);
	}
}
```

```sh
gloss test ./...         # every package under this directory
gloss test -v ./count    # one package, naming each test
```

```
=== RUN   TestWords
--- PASS: TestWords (0.00s)
=== RUN   TestTop
--- PASS: TestTop (0.00s)
PASS
ok  	./count	0.319s
```

## Using other projects

`gloss new acme/hello` makes a project: a directory with a `gloss.toml`
naming it, a library in `lib/` with a test, and a program in `bin/`. A project lists the other
projects it uses, from git or from a directory, and imports their
packages by name:

```toml
[dependencies]
"acme/ui" = { git = "https://example.com/acme/ui.git", tag = "v1.2.0" }
```

```gloss
import "acme/ui";
```

`gloss build` fetches what is missing, and `gloss.lock` records the
exact commits. [Projects and packages](packages.md) has the details.

## Formatting, and a binary for another machine

```sh
gloss fmt .       # formats in place, and names the files it changed
GLOSSOS=linux GLOSSARCH=amd64 gloss build -o wordcount-linux .
```

The second builds a Linux program from any machine. It links nothing
from the system, so the file runs as it is.

## Your editor

`gloss lsp` is the language server. Point your editor at it for `*.gl`
files. In Neovim 0.11 or later:

```lua
vim.filetype.add({ extension = { gl = 'gloss' } })
vim.lsp.config('gloss', { cmd = { 'gloss', 'lsp' }, filetypes = { 'gloss' }, root_markers = { 'gloss.toml', '.git' } })
vim.lsp.enable('gloss')
```

Syntax highlighting comes from the tree-sitter grammar in
[editor/tree-sitter-gloss](../../editor/tree-sitter-gloss).

[editor](../../editor) has a package for Neovim, Visual Studio Code and
Zed that sets both up, and the settings for Helix.

## Where next

- [Gloss by Example](../byexample): the language a feature at a time,
  each a program you can run.
- [The standard library reference](../reference).
- `gloss help` and `gloss help <command>`.
- [Migrating from 0.x](migrating.md), if you have older Gloss code.
