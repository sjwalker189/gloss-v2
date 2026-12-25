title: Drawings
tab: Specimen: drawings
search: One of each drawing that a page of the site may hold, for the people who write them.

This page and the others of the specimen are not a part of the site. They show each directive and each block once, and the check makes them, so that what they use is known to work.

## Bits

```bits 32 1e610800 | `FMULD F1, F0, F0` on arm64, by the fields of the instruction.
31-24 = 00011110
23-22 ftype = 01 : the operands are `f64`
21 = 1
20-16 Rm : the second operand, F1
15-10 = 000010 : multiply
9-5 Rn : the first operand, F0
4-0 *Rd : the result, F0
```

```bits 8 | One byte, without the word it is from.
7-6 mod = 11 : the operand is a register
5-3 reg : a register, or more of the opcode
2-0 r/m
```

## Layouts

```layout 24 | A `Shape` in memory. Every variant uses the same slots.
8 _0 : `r` of `Circle`, `w` of `Rect`
8 _1 : `h` of `Rect`
1 *_tag : 0 for `Circle`, 1 for `Rect`
7 -
```

```layout 12 of=compiler/lib/syntax/token.gl:Token | A record held to a struct of the source: its names, their offsets and its size.
4 kind : one byte, and three of padding
4 start
4 len
```

```layout 24 of=docs/internals/running/main.gl:Shape | The same for an enum, by the names of the compiler's slots.
8 _0
8 _1
1 _tag
7 -
```

```layout 128 down from=-128 | A stack frame, with the highest address first.
8 frame pointer : of the caller
104 locals
8 arguments : of the functions it calls
8 *return address : where SP points
```

```layout | A record whose parts differ in length.
4 count
? names : each one its length, and its bytes
4 check
```

## Graphs

```graph | A loop with a test at its end, as blocks.
entry -> body
*body : v1 = Phi v0 v2 / v2 = Add64 v1 v3
body -> body : again
body -> exit : done
exit : Ret
```

```graph | A graph with a way round, and two ways to one place.
b1 -> b2 : yes
b1 -> b3 : no
b2 -> b4
b3 -> b5, b6
b5 -> b4
b6 -> b4
b4 -> b1 : again
b4 -> b7
b1 -> b7
```

```graph right | A string and a list, with what they point to.
s : ptr / len 5
xs : ptr / len 2 / cap 4
s.1 -> bytes
xs.1 -> array
bytes : h e l l o
array : xs[0] / xs[1] / unused / unused
xs.3 -> array : counts these
```

## A tree

```tree | A dominator tree.
b1 : the entry
  b2
  *b3 : decides both of the blocks below
    b4
    b5
  b6
```

## A timeline

```timeline | Two threads and one lock.
lanes M0 | M1 | the lock
1 | lock() | | *held by M0
2 | works | `lock()` | "
3 | " | spins | "
4 | unlock() | " | free
5 | | *works | held by M1
```
