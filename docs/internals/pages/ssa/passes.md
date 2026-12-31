title: The passes and their order
tab: Running the passes
chapter: 4.3
place: 2
need: Required. Of the passes themselves 26 are, and they are the ones to write first.
search: How the Gloss compiler runs its passes over a function in SSA. It has the loop that runs them with the checker in between, the 26 passes without which a program does not compile, what the others add on the running program, the rules of order, and why the checker mixes the values of each block before a pass.

{{ssatext-passes main | The passes that change `main` of the running program, and the function's size after each. ALL passes run, and SAME of them leave it as it is.}}

A pass does one thing, and takes a function in SSA form and leaves one. So the back end is a list: it holds the passes, and a loop runs them. [The reference page](../ref/passes.md) has the list, with what each does and the chapter that teaches it. This page has the loop, and says which passes to write first.

## The loop

```pseudo | Running all passes over one function. `optimize` is false with the flag -N.
compile(f):
    if a dump is wanted: write f
    if the checker is on:
        rnd <- random(seed xor
                      crc32(f.name))
        check(f)
    for each pass p of the list, in order:
        if p is off: go on
        if p is not required
        and not optimize: go on
        f.pass <- p
        if the checker is on
        and f is not scheduled:
            mixValues(f, rnd)
        run p on f
        if a dump is wanted: write f
        if the checker is on: check(f)

mixValues(f, rnd):
    for each block b of f.blocks:
        n <- the length of b.values
        for i <- 0 to n - 2:
            j <- i + below(rnd, n - i)
            exchange values i and j of b
```

If a pass panics, the loop says which pass it was and in which function, and gives the trace. If the checker refuses, the message has the function's name, and with `GLOSS_SSAFUNC` the function is written as it is at that point. Together with the name of the pass that ran last this is nearly always enough.

**Mixing the values.** The [values of a block](values.md#blocks) have no order until they are scheduled, and a pass must not take the order that it finds for a meaning. Such a mistake does not show, for the list is mostly in a sensible order, until another pass is changed. So the checker mixes the values of every block before each pass. The random numbers begin with the function's name and a number that you may give, `-d=ssa/check/seed=7`. So a compilation can be repeated exactly, one function does not change what happens to the next, and with another seed all is mixed in another way.

The code is not the same then: where two choices are as good, a pass takes the first it meets, and the first is another one. It must be as right. This is a test that costs nothing to write: compile the library with a few seeds and run its tests.

`crc32` is the usual one of 32 bits (polynomial `edb88320`), and the seed is 0 if none is given. Any generator will do that gives the same numbers for the same seed, since nothing depends on which these are. To mix as the real compiler does you need its own, which is called SplitMix64:

```pseudo | The random numbers. All numbers have 64 bits and no sign, and what does not fit is dropped. The constants are hexadecimal.
random(seed):
    return a generator whose state is seed

next(rnd):
    rnd.state <- rnd.state
                 + 9e3779b97f4a7c15
    z <- rnd.state
    z <- (z xor (z >> 30))
         * bf58476d1ce4e5b9
    z <- (z xor (z >> 27))
         * 94d049bb133111eb
    return z xor (z >> 31)

-- a number from 0 to n - 1
below(rnd, n):
    limit <- 2^63 - (2^63 mod n)
    repeat:
        v <- next(rnd) >> 1
    until v < limit
    return v mod n
```

These two blocks were tried when this page was written: for `area` and `main` of the running program, with the seeds 0 and 7, they give the order of values that the dump after `number lines` has.

## What must run

{{ssatext-passes main plain | The same function with -N, where only the required passes run. SAME of the ALL leave it as it is. (Nothing has been copied into `main` here, for `-l` was given too: so it begins with other values.)}}

A pass is **required** if some correct program would not compile without it, or would do something else. The 26 of them make a whole compiler: with `-N` the library, the runtime and the compiler itself come out right, only slower. That is the first pipeline to build.

{{check ssatext-required}}
| Passes | What for | Chapter |
| --- | --- | --- |
| `number lines` | where a debugger can stop. A first version can leave it empty | [[4.12]] |
| `decompose user`, `expand calls`, `decompose builtin`, `tighten tuple selectors` | no value of several words is left, for a register holds one | [[4.13]] |
| `zero arg cse`, `opt deadcode`, `gcse deadcode`, `generic deadcode`, `lowered deadcode` | one `SB` and one of each constant; nothing dead that a later pass would trip over | [[4.12]] |
| `opt`, `divisible`, `divmod`, `middle opt`, `late opt` | the general rules. Some operations exist only until a rule has replaced them | [[4.14]] |
| `softfloat` | does nothing on the machines of Gloss | [[4.13]] |
| `writebarrier` | the collector must see each pointer that is stored | [[4.15]] |
| `lower`, `late lower`, `checkLower` | operations of the machine only | [[4.16]] |
| `tighten`, `flagalloc` | a comparison stands before the branch that reads its flags | [[4.18]], [[4.19]] |
| `critical` | a block for the moves on an edge | [[4.12]] |
| `layout`, `schedule` | an order | [[4.19]] |
| `regalloc` | places | [[4.20]] |

Write them in the order of their chapters, and put each into the list when it is there. You can test each before the next exists: take the [dump](dump.md) of the real compiler from before a pass, read it, run your pass, check the result, and compare it with the real dump from after the pass. The numbers of new values may differ, and so may the order of the values. The operations, the types and the arguments may not.

The other 30 passes that run make a program faster or smaller, and each has its chapter. Three are in the list and off: `insert resched checks` would let a loop without calls be interrupted, which Gloss does [[by signals => 8.15]]; `cpufeatures` and `rewrite tern` serve the vector operations that [nothing makes](../ref/ops.md).

## Why some run often

`deadcode_`, `opt_`, `cse` and `copyelim_` are in the list up to eight times. A pass that finds something new leaves the old behind: a value that nobody uses, a copy, a condition that is now a constant. It could clean up by itself, but then each pass would have to know how. So it leaves that, and the next cleaning pass takes it all at once.

It also could go round: the general rules find something after `prove` has run, and `prove` finds more after that. The compiler does not repeat the list until nothing changes. It runs each pass a fixed number of times, at places that have proved to be worth it. That bounds the time, and leaves a little undone.

## Rules of order

Beside the list the source has 42 [rules of order](../ref/passes.md#the-rules-of-order), each with a reason: `critical` before `regalloc`, because the allocator needs a block on each edge. The compiler looks through them when it starts, and stops if the list breaks one:

```pseudo | The test of the list, once, before the first function.
for each rule (a, b):
    i <- the place of the pass a
    j <- the place of the pass b
    if one is not in the list: stop
    if i >= j: stop
```

They do not make the order, and they are not complete: a list that keeps all of them can still be wrong. A pass is named by its last place, if two had one name; no two have. They are there for whoever moves a pass in two years and does not know what it was put there for. Write such a rule at the moment when you find out that the order matters.

## Looking at one pass

A pass is named in a flag with `_` for each blank, `-d=ssa/late_opt/off`. [This table](../ref/flags.md) has what can be asked: to turn a pass off, to write a function after it, to measure its time. A required pass cannot be turned off, and the compiler says so.

Turning passes off is how a fault is found that the checker does not see. If a program is wrong with all passes and right with `-N`, turn off the optional ones, half of them at a time, until one is left. A regular expression can name several: `-d=ssa/~^late/off`.

## Testing your own

1. `gloss build -a -gcflags=all=-d=ssa/check/on` over all packages must say nothing. Then the same with a few seeds, and the tests of the library with what comes out.
2. The same with `-gcflags='all=-N -l -d=ssa/check/on'`, which needs only the required passes. Do this one first.
3. Leave the mixing out once and compile with it afterwards. If the checker finds something only then, a pass relies on an order.
