title: Testing and debugging SSA
tab: Testing the passes
chapter: T.3
need: Required. You will need all of it as soon as a program that was right comes out wrong.
search: How to find a fault in the passes over SSA of the Gloss compiler. Two faults are put into a pass, and found - by the checker, by mixing the values, by compiling without passes, by leaving out one pass after another, and by choosing functions by a hash. It has the scripts for this, a page of HTML for the dumps, and tests of small functions.

```file ssatests/shapes.gl | The program that comes out wrong.
import std.fmt;

enum Shape {
	Circle(r: f64),
	Rect(w: f64, h: f64),
}

@noinline
fn area(s: Shape) f64 {
	return match s {
		Circle(r) => 3.14 * r * r,
		Rect(w, h) => w * h,
	};
}

@noinline
fn large(s: Shape) bool {
	var yes = false;
	if area(s) > 10 {
		yes = true;
	}
	return yes;
}

@noinline
fn between(x: f64, low: f64, high: f64) bool {
	return x > low && x < high;
}

@noinline
fn largest(l: List<Shape>) f64 {
	var most = 0.0;
	for s in l {
		most = max(most, area(s));
	}
	return most;
}

fn main() {
	val l = [Shape.Circle(1), Shape.Rect(3, 4), Shape.Rect(9, 1)];
	for s in l {
		fmt.println(area(s), large(s), between(area(s), 5, 10));
	}
	fmt.println(largest(l));
}
```

A pass is wrong, and a program of 40 lines prints `false` where it should print `true`. Or a program of 100,000 lines prints one wrong number in a week. The way back is the same: first find the pass, then the function, then the line. Each step cuts away what is not at fault, and a script does most of it. This page goes that way once, with every command.

## Two faults to find

For this we need a compiler that is wrong. So we take the real one and change a line in one pass, `phiopt`. It looks for a variable that becomes `true` on one way and `false` on the other, and uses the condition itself in place of the [[phi]].

```file ssatests/broken.sh
#!/bin/sh
# broken.sh EDIT: makes ./glossc, a compiler whose pass phiopt has been
# changed by the sed command EDIT
set -eu
ssa=$ROOT/compiler/lib/backend/ssa
sed "$1" "$ssa/phiopt.gl" >phiopt.gl
! cmp -s "$ssa/phiopt.gl" phiopt.gl
gloss list -deps -export -f \
	'{{if .Export}}packagefile {{.ImportPath}}={{.Export}}{{end}}' \
	cmd/glossc >all
others=$(gloss list -f '{{.GoFiles}}' cmd/glossc/backend/ssa |
	tr -d '[]' | tr ' ' '\n' | grep -v '^phiopt.gl$' |
	sed "s|^|$ssa/|")
"$T/glossc" -p cmd/glossc/backend/ssa -std -importcfg all \
	-pack -o ssa.a phiopt.gl $others
sed 's|^\(packagefile cmd/glossc/backend/ssa\)=.*|\1=ssa.a|' \
	all >broken
"$T/glosslink" -importcfg broken -o glossc \
	"$(sed -n 's/^packagefile cmd\/glossc=//p' all)"
```

This is also the quickest way to try a change in a pass: one package is compiled and one program linked, in some ten seconds. It works as long as the [[export data]] of the package stays the same. Else all that import it have to be compiled again, and the linker says so.

The second script compiles the program with the compiler under test, runs it, and says whether it is right. For the whole library you would run its tests here. Everything below asks only this script:

```file ssatests/try.sh
#!/bin/sh
# try.sh FLAG...: compiles the program with ./glossc and these flags, and
# runs it. Status 0 if it prints what is in the file "right"
./glossc -p main -importcfg importcfg -pack -o try.a "$@" \
	ssatests/shapes.gl >said 2>&1 &&
	"$T/glosslink" -importcfg importcfg -o try try.a &&
	./try >got 2>&1 && cmp -s got right
```

It calls `glossc` itself, and not `gloss build`. The build command keeps what a compilation has printed. It does not know that `GLOSS_SSAFUNC` changes that, so a dump made in a build comes back in later ones, long after you have stopped asking. If you do use it, name the function with its package, `main.large+`, or a function of the runtime with the same name fills your screen. Take a cache of your own, by `GLOSS_CACHE`.

**Fault A.** `phiopt` makes `x = a && b` of `if a { x = b } else { x = false }`. It may do so only if `b` is computed on both ways. The fault is that it does not ask:

```run slow | The program is right all the same.
chmod +x ssatests/*.sh
./ssatests/broken.sh \
  's/tmp = v.args\[reverse\]; sdom.*{/tmp = v.args[reverse]; true {/'
gloss list -deps -export -f \
	'{{if .Export}}packagefile {{.ImportPath}}={{.Export}}{{end}}' \
	ssatests/shapes.gl | grep -v command-line-arguments >importcfg
./glossc -p main -importcfg importcfg -pack -o try.a \
	ssatests/shapes.gl
"$T/glosslink" -importcfg importcfg -o try try.a
./try | tee right
```

```output
3.14 false false
12 true false
9 false true
12
```

## Ask the checker

This is always the first step, for it costs one word. [The checker](../ssa/checker.md) looks at the function after each pass:

```run slow
./ssatests/try.sh -d=ssa/check/on || cat said
```

```output
ssatests/shapes.gl:31:9: internal compiler error: 'between': arg 1 of value v16 = AndB <bool> v12 v15 does not dominate, arg=v15 = Less64F <bool> v8 v10 (please report)
```

`x < high` was computed only if `x > low`, and now it is used on both ways. The program is right by luck: many passes later `tighten` moves the comparison to its only use, and there it is computed on both ways. With a load through a pointer in its place the program could crash. So a program that runs is no proof, and the checker should be on in every test of a pass.

The message names the function, the value and what is wrong with it. To see which pass ran last, take the dump: it ends where the checker stopped.

```run slow | The function has the name that it has in the message.
GLOSS_SSAFUNC=main.between+ ./glossc -p main \
	-importcfg importcfg -o /dev/null \
	-d=ssa/check/on ssatests/shapes.gl 2>&1 |
	sed -n 's/^  pass \(.*\) begin$/\1/p' | tail -n 1
```

```output
phiopt
```

## Mix the values

With the checker on, the values of each block are [put in another order](../ssa/passes.md#the-loop) before each pass, until they are scheduled. A pass that relies on an order shows itself, but not with every order. So give it several:

```run slow | `phiopt` is off here, since the checker would stop at it.
for seed in 1 2 3 4 5; do
	./ssatests/try.sh -d=ssa/phiopt/off,ssa/check/seed=$seed &&
		echo "right with $seed"
done
```

```output
right with 1
right with 2
right with 3
right with 4
right with 5
```

The number is all you need to have the same order again. If one of them goes wrong, look for a loop over the values of a block that stops at the first that fits, or that needs an argument to come before its use.

## Without the passes

**Fault B.** `phiopt` takes the condition itself if the way of *yes* gives `true`, and its opposite if it gives `false`. Now it does it the other way round. A second change makes the pass ask whether it shall do anything in this function. We will need it [below](#which-function).

```run slow
./ssatests/broken.sh '
/Array<Op, 2>/s/opNot, opCopy/opCopy, opNot/
/^fn phiopt(/a\
	if !f.debugHashMatch() { return; }
'
./ssatests/try.sh -d=ssa/check/on || diff right got || true
```

```output
1,3c1,3
< 3.14 false false
< 12 true false
< 9 false true
---
> 3.14 true false
> 12 false false
> 9 true true
```

The checker says nothing. The function is well formed, and means something else. Now the first question is whether an optimization is at fault at all. With `-N` only the [required passes](../ssa/passes.md#what-must-run) run:

```run slow
./ssatests/try.sh -N && echo right with -N
```

```output
right with -N
```

There are three answers:

- **Right with `-N`**, as here: an optional pass is at fault, or a rule that asks for the optimization. Go on below.
- **Wrong with `-N`, too**: the builder, a required pass, or something behind the SSA. If you have the real compiler, compare the dumps [pass by pass](../seams/compare.md#which-difference-to-look-at). If not, make the program smaller and read. Try the other machine as well: a fault on one only is in its rules or behind them.
- **Right with the optimizations and wrong without**: a required pass has relied on an optional one.

This test needs no expected output: compile every program that you have twice, and compare what the two print. Whoever writes a compiler for a new language has no other judge.

## Which pass

One pass can be turned off by its name, and several by a regular expression. So the optional passes are cut into halves. If the program is right without the first half, the fault is in there. If it is one pass, at most eleven tries find it among the thirty:

```file ssatests/which.sh
#!/bin/sh
# which.sh FUNC: the passes that have to be off to make the program
# right. FUNC is any function of the program
passes() {
	GLOSS_SSAFUNC=$1+ ./glossc -p main -importcfg importcfg \
		-o all.o $2 ssatests/shapes.gl |
		sed -n 's/^  pass \(.*\) begin$/\1/p' | tr ' ' _
}
good() { # with these passes off
	./ssatests/try.sh "-d=ssa/~^($(echo $* | tr ' ' '|'))\$/off"
}
search() ( # among those of $1, while those of $2 are off as well
	off=$2
	set -- $1
	if [ $# = 1 ]; then
		echo "$1"
		exit
	fi
	n=$(($# / 2)) one= two=
	for p; do
		if [ $n -gt 0 ]; then one="$one $p"; else two="$two $p"; fi
		n=$((n - 1))
	done
	if good $one $off; then
		search "$one" "$off"
	elif good $two $off; then
		search "$two" "$off"
	else
		found=$(search "$one" "$two $off")
		echo "$found"
		search "$two" "$found $off"
	fi
)
passes "$1" -N >required
optional=$(passes "$1" | grep -vxFf required)
good $optional || { echo "it is wrong without them all, too"; exit 1; }
search "$optional" ""
```

```run slow
sh ssatests/which.sh large
```

```output
phiopt
```

The names of the passes come from a dump, once with `-N` and once without. What only the second has can be turned off. `~` begins a regular expression, and in it `_` stands for a blank.

The pass that is found is the one *without which* the program is right. It need not be the one with the fault. It may only bring about a form that a later pass cannot deal with. The dumps will tell.

If neither half is enough, two passes can each do the wrong thing. This happens easily, for some passes are in the list twice: `generic cse` and `lowered cse` are the same steps. Then `search` keeps one half off and looks through the other, and after that the other way round. It prints all that have to be off together.

## Which function

Now the pass is known, but in a large program it changes thousands of functions. Let it work on half of them, then on half of that half. The functions are chosen by [the last bits of a hash](../backend/search.md) of their names. For this the pass has to ask, in its first line:

```gloss-part
if !f.debugHashMatch() { return; }
```

That is the second change made above. The question is answered by the setting `gossahash`. `n` is for no function, `y` for all, and `011` for those whose hash ends so. With a `v` in front the names are printed. Put the line in when you search, and take it out again. If the pass does several things, put it around one of them, and you know that too.

```file ssatests/search.sh
#!/bin/sh
# search.sh: finds a function in which the pass goes wrong, by its hash
good() { ./ssatests/try.sh "-d=gossahash=v$1"; }
good n || { echo "it is wrong without the pass, too"; exit 1; }
! good y || { echo "it is right with the pass"; exit 1; }
end=
while [ "$(grep triggered said | sort -u | wc -l)" -gt 1 ]; do
	if ! good "0$end"; then
		end=0$end
	elif ! good "1$end"; then
		end=1$end
	else
		echo "it takes two functions, with $end"
		exit 1
	fi
done
grep triggered said | sort -u
```

```run slow
sh ssatests/search.sh
```

```output
gossahash triggered main.large 000101001000010101010111
```

A million functions need some twenty tries. Every package whose functions are to be searched has to be compiled with the setting. In a build of many that is `gloss build -gcflags=all=-d=gossahash=v01`, with `-toolexec` and [a script](../seams/compare.md#a-tool-in-place-of-the-installed-one) that starts your compiler.

If your pass changes much in one function, choose places and not functions: `base.debugHashMatchPos` asks for the position of a value.

## What the pass did

The function is known, and the pass. So write the function to a file after this pass and after the one before it:

```run slow | The two files are named after the function, their number and the pass.
GLOSS_SSADIR=$PWD ./glossc -p main -importcfg importcfg \
	-d=ssa/generic_cse/dump=large,ssa/phiopt/dump=large \
	-o /dev/null ssatests/shapes.gl
ls large_*
diff large_01__generic_cse.dump large_02__phiopt.dump || true
```

```output
large_01__generic_cse.dump
large_02__phiopt.dump
5d4
<     (?) v7 = ConstBool <bool> [false] (yes[bool])
11d9
<     (?) v13 = ConstBool <bool> [true] (yes[bool])
14c12
<     (26) v14 = Phi <bool> v7 v13 (yes[bool])
---
>     (26) v14 = Not <bool> v12 (yes[bool])
```

`v12` is the condition of the `if`. If it is true, the phi gets `v13`, which is `true`. So `v14` has to be `v12` itself and not its opposite. That is the fault.

[A dump](../ssa/dump.md) can be had in several ways:

| What you say | What you get |
| --- | --- |
| `GLOSS_SSAFUNC=NAME+` | the tree and the function after each pass, on the standard output |
| `GLOSS_SSAFUNC=NAME` | a page of HTML, [see below](#all-passes-side-by-side) |
| `-d=ssa/PASS/dump=NAME` | a file `NAME_01__PASS.dump`, numbered in the order in which they are written |
| `-d=ssa/all/dump=NAME` | such a file for each pass, for `build` before the first, and for the instructions after the last |
| `-d=ssa/PASS/debug=1` | what the pass has to say. Many say nothing, some print a line for each place that they change. `phiopt` does |
| `-S` | the instructions |

`NAME` is the function as the source has it. For `GLOSS_SSAFUNC` the package may stand before it, `main.large`. The files go to the directory `GLOSS_SSADIR`, or to the one you are in. In a build there may be many functions of one name, so they do overwrite each other.

To see where something first goes wrong, compare the files of `ssa/all/dump` in a row, each with the next. Look at the *last* place that is still right and the first that is wrong, not at everything in between.

## All passes side by side

`GLOSS_SSAFUNC=large` without the `+` writes `ssa.html`. It has a column for the source, one for the tree, and one for each pass that has changed something; the names of passes that did nothing stand together above it. Click on a value, and it is marked in all columns. So you see at a glance where a value comes from, how it is changed, and where it goes. Dead values are pale. The columns can be closed and opened. With `GLOSS_SSAFUNC=large:layout` the blocks after `layout` are drawn too, if the program `dot` is there: `lower-layout` is for a row of passes, `lower,layout` for two, and `*` for all.

It is the tool that is used most, and yours can be small. The numbers of values are unique in a function and [stay the same](../ssa/values.md) from pass to pass, so the number is all that a click needs:

```file ssatests/page.sh
#!/bin/sh
# page.sh DUMP...: a page of HTML with the dumps side by side
cat <<'END'
<!doctype html><meta charset="utf-8"><title>SSA</title>
<style>td { vertical-align: top } i { font-style: normal }
.on { background: gold }</style>
<table><tr>
END
for f in "$@"; do
	echo "<td><h2>$f</h2><pre>"
	sed -e 's/&/\&amp;/g' -e 's/</\&lt;/g' \
		-e 's/\([^a-zA-Z0-9_]\)\([vb][0-9][0-9]*\)/\1<i class="\2">\2<\/i>/g' "$f"
	echo '</pre></td>'
done
cat <<'END'
</tr></table><script>
onclick = e => {
	const name = e.target.className.split(' ')[0];
	if (!/^[vb]\d+$/.test(name)) return;
	for (const x of document.getElementsByClassName(name))
		x.classList.toggle('on');
};
</script>
END
```

```run slow
sh ssatests/page.sh large_*.dump >mine.html
grep -c 'class="v14"' mine.html
```

```output
6
```

A number that became free is used again, so now and then a mark is on something that has nothing to do with what you clicked.

## A test that stays

Once the fault is found, it gets two tests, before it is mended, so that you see them fail.

**A program**, as small as [it can be made](../seams/compare.md#a-smaller-source), among [the language tests](../seams/suites.md#the-language-tests). It says what has to come out, and stays right however the passes are changed.

**A function in SSA**, for the one pass. The program may stop testing anything as soon as an earlier pass is improved and `phiopt` never sees such a phi again. A test of the pass itself makes the function by hand, runs the pass on it and looks at the result:

{{code compiler/lib/backend/ssa/deadcode_test.gl testDeadLoop}}

`fun`, `bloc` and `valu` make the function from names. A `valu` has a name, the operation, the type, `auxInt`, `aux` and the names of its arguments. A block ends in one of `Goto`, `If`, `exit` and `ret`. The names may be used before they are made, as a phi needs it: so all blocks and values are made first, and the edges and arguments are put in after that. `checkFunc` is the checker, called by hand. `fun.values["deadval"]` finds a value again.

```run slow
gloss test -v -run '^TestDeadLoop$' cmd/glossc/backend/ssa |
	grep -o -- '--- PASS: TestDeadLoop'
```

```output
--- PASS: TestDeadLoop
```

In place of code that makes the function you can take text, if you have [a reader for dumps](../ssa/dump.md): a file with the function before, and one with what you expect. Two functions are compared like this. The numbers may differ, and nothing else:

```pseudo | Whether two functions are the same but for their numbers. `partner` is empty at first, and has blocks and values.
same(f, g):
    return sameBlock(f.entry, g.entry)

-- whether a and b belong together;
-- "new" if neither has a partner yet
pair(a, b):
    if a and b have no partner:
        partner[a] <- b
        partner[b] <- a
        return new
    return partner[a] is b
        and partner[b] is a

sameBlock(a, b):
    p <- pair(a, b)
    if p is not new: return p
    return a and b have the same kind,
        as many values, ways out
        and ways in,
        and for each i:
            sameValue(value i of a,
                      value i of b),
            sameBlock(way out i of a,
                      way out i of b),
            sameBlock(way in i of a,
                      way in i of b)

sameValue(v, w):
    p <- pair(v, w)
    if p is not new: return p
    return v and w have the same op, type,
        auxInt, aux and number of
        arguments, and for each i:
            sameValue(argument i of v,
                      argument i of w)
```

The partners are noted *before* the arguments are looked at. Without this a loop would never end. The controls of the blocks have to be compared too, with `sameValue`. The tree's own function for this, `equiv`, forgets them, and takes two functions for equal whose branches ask different things.

Good functions for such tests are small and at the edge: an empty block, a phi with one argument, a phi with twice the same, a block that leads to itself, a value that is used twice by one user, a branch whose two ways lead to one block, and a value that nobody uses.

## In which order

1. Write the text form and the checker, before the first pass.
2. Then `-N`: the whole library, with the checker and three seeds.
3. For each optional pass a few small functions; then the library with the checker; then every program twice, with the pass and without.
4. Write `try.sh`, `which.sh` and `search.sh` when you do not need them. Then put a fault into a pass and see whether they find it. A tool that is first tried on a real fault has faults of its own.
