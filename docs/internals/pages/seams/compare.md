title: Finding the first difference
tab: The first difference
chapter: T.1
place: 3
need: Required. The program that makes a source file smaller can be replaced by patience.
search: How two versions of a tool of the Gloss toolchain are compared over every package of a build with a small script, how the first difference is followed down to a symbol, and how the source that shows it is made smaller by a program until no line can be left out.

```graph right | One command of a build. The script runs the real tool, so that the build goes on, and then yours on the same input.
build -> script
script -> real
script -> yours
real -> cmp
yours -> cmp
build : gloss build
*script : both.sh
real : the real glossc / makes a.a
yours : your glossc / makes b.a
cmp : the same? / a line for each package
```

The commands of [the first page](stages.md) test a stage with one program. The running program has 22 lines. The toolchain, with the library and the runtime, has a hundred packages and more, and in them stands nearly everything that the language allows. Each of them is a test, if somebody compares.

## A tool in place of the installed one

The build command can be told to give each command to another program instead of running it itself: `-toolexec PROGRAM`. The program gets the tool's path and its words. Whatever it does, it has to leave the output where the command asked for it, and to end with the tool's status. So this script stands between the build and its tools:

```file seams/both.sh | Compares the tools in the directory $YOURS with the real ones, and writes a line for each command to $LOG.
#!/bin/sh
# -toolexec both.sh: runs the real tool, then yours
real=$1
shift
"$real" "$@" || exit $?
yours=$YOURS/$(basename "$real")
[ -x "$yours" ] || exit 0
# find the output and the package among the words
out= pkg= last=
for w in "$@"; do
	case $last in
	-o) out=$w ;;
	-p) pkg=$w ;;
	esac
	last=$w
	[ "$w" != -V=full ] || exit 0
done
[ -n "$out" ] || exit 0
mv "$out" "$out.real"
"$yours" "$@" >"$out.said" 2>&1
status=$?
if [ $status != 0 ]; then
	echo "status $status $pkg: $(head -n 1 "$out.said")" >>"$LOG"
elif cmp -s "$out.real" "$out"; then
	echo "same $pkg" >>"$LOG"
else
	echo "DIFFERENT $pkg" >>"$LOG"
fi
mv "$out.real" "$out"
exit 0
```

Three details matter. The build asks each tool who it is, with `-V=full`, and makes the answer a part of the names in its [[cache => B.2]]: this question has to reach the real tool alone. The build goes on with the *real* output, so each package is compared by itself, and one wrong package does not spoil those above it. And yours gets exactly the words of the real one, `-o` included, since a name in them may get into the output.

Here "your" compiler is the real one, called with a flag that [turns inlining off](../ref/flags.md). It stands for a compiler that has no inlining yet:

```run | Only packages that are not in the cache are compiled. The last line of the file changes with each run, so the program is.
mkdir yours
printf '#!/bin/sh\nexec "%s/glossc" -l "$@"\n' "$T" >yours/glossc
chmod +x yours/glossc seams/both.sh
echo "// $$ $(date)" >>main.gl
YOURS=$PWD/yours LOG=$PWD/log gloss build -trimpath \
	-toolexec "$PWD/seams/both.sh" -o prog main.gl
cat log
```

```output
DIFFERENT main
```

For the whole toolchain the line is `gloss build -a -toolexec ... -o /dev/null cmd/glossc`, with an absolute path to the script. `-a` compiles everything, whether it is in the cache or not. Take a cache of your own for this, with `GLOSS_CACHE`, if other builds run on the same machine.

This is worth doing long before your compiler is complete. Count the lines with `same`. The number goes up from week to week, and if it goes down, the last change was wrong.

To *use* your tools, let the script run only yours. To install them, put them into `pkg/tool` in the place of the real ones, after you have made a copy of those. Remove the old file first, and do not write into it: [macOS kills a program](files.md#files-in-memory) whose file was written over.

## Which difference to look at

Take the first package in the order of the build. A package is compiled when all that it imports is there, so the first in the log imports nothing that is different. Among several take the one with the shortest source.

Then go into the file. Do not begin with the first byte that differs: in an object nearly all offsets come after the strings, and one more string moves them all.

1. **The members** of the archive. If `__.PKGDEF` differs, look at the export data, element by element. If only `_go_.o` does, at the object.
2. **The number of symbols, and their names** in order. A name that is missing, or a pair that is exchanged, explains everything behind it.
3. **Each symbol by itself**: its size, its data, its relocations. Compare them by the symbol's name, and say relocations by the *name* of what they lead to, never by number.
4. **The first function whose data differs.** Its instructions, [side by side](../ref/flags.md): `-S` of the real compiler prints them. If yours has the same flag, the two listings can be compared as text.
5. **The first pass that differs** for this function. The real compiler [writes out the function after each pass](../ref/passes.md). Go through them in order. The first that is different is where the mistake is, or the one before it, if it left something out that a dump does not show.

A small reader that prints the symbols of an object as text, one line for each, pays for itself within a day. The page on [the object file](../ref/object-file.md) has all it needs.

## A smaller source

Now you have a function of 300 lines, and somewhere in it is an expression that your compiler gets wrong. Leave out a line and see whether the difference is still there. If it is, the line had nothing to do with it. This is boring, so a program does it. It begins with large parts, and goes on with smaller ones when no large part can be left out:

```pseudo | bad says whether a list of lines still shows the mistake. "Rounded up" is for a length that n does not divide.
list <- the lines of the file, each with
        its line feed; what stands behind
        the last line feed is dropped
if not bad(list):
    stop, with status 1
n <- 2               -- in how many parts
while list has more than one line:
    size <- length of list div n,
            rounded up
    smaller <- no
    for each part of size lines, in order;
            the last may have fewer:
        rest <- list without this part
        if bad(rest):
            list <- rest
            n <- the larger of n - 1 and 2
            smaller <- yes
            leave the for loop
    if not smaller:
        if size = 1:
            stop
        n <- the smaller of 2*n
                and the length of list
ask bad(list) once more
```

To ask `bad` is to write the list to the file and to run a command on it. So the last question leaves the file with the lines that are left. When the program stops, no single line can be left out. Two together sometimes can. If `n` is larger than the list after a part has gone, `size` is 1. The number of tries is a few times the number of lines if the mistake is in one place, and grows with the square of that number at the worst.

Everything depends on `bad`. A program with a line less is usually no program at all, and both compilers refuse it. That is not the mistake you are looking for. So `bad` asks for two things: the real compiler takes the program, **and** the two outputs differ. For a compiler that crashes it is: the real one takes it, and yours ends with status 3. For a program that runs wrongly: it compiles, runs to its end within a second, and prints something else. If you leave out the first half, you end with a small file that is wrong in some quite different way.

```file seams/reduce.gl | usage: reduce FILE COMMAND: the command gets the name of a file, and ends with status 0 if it is bad.
import std.fmt;
import std.fs;
import std.os;
import std.process;
import std.text;

fn main() {
	val file, command = os.args()[0], os.args()[1];
	val bad = (list: List<string>) => {
		fs.write(file, text.join(list, "")).expect(file);
		return process.command(command, file).mergeOutput().allowFailure().run().expect(command).code == 0;
	};
	var list = fs.readText(file).expect(file).split("\n").map(l => l + "\n").collect();
	list = list[:len(list) - 1]; // what comes after the last line feed
	if !bad(list) {
		fmt.eprintln("the whole file is not bad");
		os.exit(1);
	}
	var n = 2;
	for len(list) > 1 {
		val size = (len(list) + n - 1) / n;
		var smaller = false;
		for var i = 0; i < len(list); i += size {
			val rest = list[:i].concat(list[min(i + size, len(list)):]);
			if bad(rest) {
				list = rest;
				n = max(n - 1, 2);
				smaller = true;
				break;
			}
		}
		if !smaller {
			if size == 1 {
				break;
			}
			n = min(2 * n, len(list));
		}
	}
	_ = bad(list); // leaves the file as it is at the end
}
```

```file seams/bad.sh | The two halves of the question.
#!/bin/sh
"$T/glossc" -p main -importcfg importcfg -pack -o 1.a "$1" >said 2>&1 &&
	yours/glossc -p main -importcfg importcfg -pack -o 2.a "$1" >said 2>&1 &&
	! cmp -s 1.a 2.a
```

```run | The running program is made smaller, with inlining as the thing that yours gets wrong.
gloss list -deps -export -f \
	'{{if .Export}}packagefile {{.ImportPath}}={{.Export}}{{end}}' \
	main.gl | grep -v command-line-arguments >importcfg
chmod +x seams/bad.sh
gloss build -o reduce seams/reduce.gl
./reduce main.gl ./seams/bad.sh
cat main.gl
```

```output
import std.fmt;
enum Shape {
	Circle(r: f64),
	Rect(w: f64, h: f64),
}
fn area(s: Shape) f64 {
	match s {
		Circle(r) => 3.14 * r * r,
		Rect(w, h) => w * h,
	}
}
fn main() {
	var total = 0.0;
	for s in [Shape.Circle(1.0), Shape.Rect(3.0, 4.0)] {
	}
	fmt.println(`total ${total}`);
}
```

Only the empty lines, the comment and the addition are gone. Yet nobody calls `area` any more. No single line of it can go, and the program never tried those six lines alone. So look at what is left, take out whole declarations and blocks by hand, ask the same question again, and start the program again on the rest:

```run
cat >small.gl <<'END'
import std.fmt;

fn main() {
	fmt.println(1);
}
END
./seams/bad.sh small.gl && echo still different
```

```output
still different
```

What is inlined here is `fmt.println`. A better program would try, before the parts, each group of lines from one that ends in `{` to its `}`. The rest would stay as it is.

Lines are a good piece to begin with, as long as the source is formatted: a line then is nearly always a statement or a part of a list. For what is left use your head. Rename nothing and simplify nothing before you have a copy that shows the mistake.

If the difference shows only when the program *runs*, and the program is large, there is another way in. Compile some of its functions with your stage and the others without it, and see whether it still fails. By halves you get to one function in ten or fifteen builds, however many there are. The functions are chosen by the last bits of a hash of their names, so that a choice can be written as a few digits. [[The page on testing SSA => T.3]] does this.

## A test that cannot fail

Before you trust a comparison, let it find a mistake that you know. Change one constant in your stage, and run everything. If nothing is reported, the comparison does not compare. That happens more easily than one thinks:

- The package came from the cache, and your tool was never run. The log is empty, or shorter than it was.
- Both files are missing, or both are empty, and equal.
- Yours was the real one: a path, a link or a variable leads to the wrong program.
- The script stops at the first mistake and says so to nobody.
- The comparison looks at a count, or at what your own reader reads of what your own writer wrote.

Count what was compared, too, and write the number down. The number of packages in a build of the toolchain is known. A run that has compared half of them has not succeeded.
