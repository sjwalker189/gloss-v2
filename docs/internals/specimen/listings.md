title: Code to copy
tab: Specimen: code
search: Code in pieces over a page, commands that are run, tables from the source and links, for the people who write the site.

## Code of the tree

A constant whose list spans lines is quoted to its end.

{{code docs/internals/gen/measure.gl sized}}

## A file in pieces

```file small/main.gl | It has the types.
import std.fmt;

struct Pair {
	a: int,
	b: int,
}
```

```file small/main.gl
fn sum(p: Pair) int {
	p.a + p.b
}
```

```file small/main.gl
fn main() {
	fmt.println(sum(Pair(1, 2)));
}
```

```run | The file as it is now is compiled and run.
gloss run small/main.gl
```

```output
3
```

```file small/main.gl replace fn sum | This version adds twice as much.
fn sum(p: Pair) int {
	2 * (p.a + p.b)
}
```

```run
gloss run small/main.gl
```

```output
6
```

{{file small/main.gl | This is what a reader has at the end.}}

```run fails | A command that has to fail.
"$T/glossc" -p main nothing.gl
```

```output
nothing.gl: not found
```

```run on=darwin/arm64 needs=otool | Only on one kind of machine.
gloss build -o prog main.gl
otool -h prog >/dev/null
```

```run | A setting that the build cache's key does not have: a cache of its own is used.
GLOSS_SSAFUNC=area GLOSS_SSADIR=$PWD gloss build -a -o /dev/null main.gl >/dev/null 2>&1
ls *.html
```

```output
main.area,1.html
```

```file small/Makefile | The licence's notice stands above each file that is made, and the commands run on the file with it.
all:
	@echo made
```

```file small/start.sh
#!/bin/sh
echo started
```

```run
sh small/start.sh
head -n 1 small/start.sh
```

```output
started
#!/bin/sh
```

```run needs=make | A command that not every machine has.
make -s -C small
```

```output
made
```

## Links

A term is [[SSA]], or [[in the plural => span]]; a chapter [[has a number => 4.20]], or stands with its title: [[4.6]]. A row of a table is [[passes:lower]], or [[with words => size-classes:112]], and a file is [[the program => code:small/main.gl]].
