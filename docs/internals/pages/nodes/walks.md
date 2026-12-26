title: Walking, copying and asking
tab: Walks over the tree
chapter: 3.15
place: 3
need: Required. Every step of part 3 is a walk of one of these kinds.
search: How the steps of the Gloss back end go through the tree of a function. It gives the order in which a walk visits the parts of a node, the four walks that all steps are made of, how a tree is changed and copied, and the questions about a place, a zero value and two equal expressions that many steps ask, each with its algorithm.

{{nodes-walk area before devirtualize-and-inline | The nodes of `area` in the order in which a walk comes to them. The third column is the field of the node above. A variable is one node, and a walk comes to it once for each use.}}

Nearly every step does something to all nodes of a function: it counts them, or looks for a certain one, or replaces some. The nodes are of 54 kinds, and each kind keeps its parts in other fields. If each step knew the fields of all kinds, a new field would mean to change every step, and one that is forgotten is not noticed: the step just never sees what is there.

So the fields are known in one place. Every struct has a function that goes through its own parts, and all walks are made of it.

## The order of the parts

`children(n, do)` calls `do` with each part of `n` that is there, one after another. It does not go deeper: the parts of the parts are not its business. If `do` answers yes, `children` stops at once and answers yes itself. If no call did, it answers no.

The parts come in this order:

1. the nodes of `init`, from first to last, if the struct has that field;
2. the fields that have a number in [the table of the fields](../ref/tree-operations.md#the-structs), in the order of the numbers. A field that is a list gives its nodes from first to last.

The numbers follow the order in which the fields stand in the struct. That is mostly the order in which things happen, but not always. An `OFOR` gives its condition, then the statement after each round, and then the body, which runs before that. An `OSWITCH` gives the value, then the cases. A step that needs the order of evaluation has to know the operation, and cannot get it from `children`.

Three things are passed over:

- **What is nil**, in a field or in a list.
- **What a name knows.** A `Name` has no parts for this purpose. It has fields that point to nodes: the assignment that gives it its value, the function that declares it. Following them would lead back up the tree, and without end. For the same reason a walk does not visit an `init` of a name, which is empty anyway.
- **What is inside another function.** An `OCLOSURE` has the field `Func`, and the walk does not follow it. The body belongs to another function, which has its own turn. A step that has to look into it says so itself, as below.

The function itself, `Func`, gives the statements of its `body`. Its parameters and variables are in lists of names beside it, and are not visited.

**Hidden fields.** Some fields hold an expression that is no part of the program. `rType` of an `x[i]` on a map is the address of the type's descriptor, which the runtime's function will want. The program has not written it, and counting it, or asking whether it escapes, would be wrong. The table marks these fields as hidden, and `children` leaves them out. There is a second function, `childrenWithHidden`, which visits them as well, at the place that the table gives. Only [[the step order => 3.33]] and [[the search for descriptors that a type switch needs => 3.35]] have a use for it.

## Four walks

```pseudo | visit: do something to a node and all below it. Each node comes before its parts.
visit(n, act):
    if n is nil: return
    act(n)
    children(n, c -> visit(c, act), no)
```

The function given to `children` always answers no, so the walk never stops.

```pseudo | any: is there a node of which something is true? It stops at the first.
any(n, is):
    if n is nil: return no
    if is(n): return yes
    return children(n, c -> any(c, is))
```

The two differ only in the answer. In `any` a yes goes up through all levels, and each `children` on the way stops. Many steps use `any` although they look for nothing: `is` does the work, and answers yes when there is nothing more to learn.

Sometimes the parts have to come before the node, or not at all for some nodes. Then a step writes its own function around `children`:

```pseudo | A walk that decides for itself: a step counts what runs, and leaves out what a panic says.
count(n):
    if n.op is PANIC: return no
    children(n, count)
    total = total + 1
    return no
```

```pseudo | visitWithClosures: the statements of f, and those of the functions written inside it.
visitWithClosures(f, act):
    for each n of f.body:
        visit(n, both)

both(m):
    act(m)
    if m.op is CLOSURE:
        visitWithClosures(m.Func, act)
```

This goes into the inner function at the moment its `OCLOSURE` is met. What comes after it in the outer function comes after all of the inner one.

**The variable in the middle.** A walk that comes to an `ONAME` twenty times acts on it twenty times. If that matters, the step keeps a set of the names that it has seen.

## Changing a tree

A step that replaces nodes needs to write into the fields. `editChildren(n, edit)` puts `edit(c)` in the place of each part `c`, in the same order as `children`, with `init` first, and without the hidden fields. Again there is a second function, `editChildrenWithHidden`, which edits those too, in the order of `childrenWithHidden`.

```pseudo | A step that turns x + 0 into x, wherever it stands.
simplify(n):
    editChildren(n, simplify)
    if n.op is ADD, and n.y a LITERAL
            that is a number equal to 0:
        return n.x
    return n
```

The result has to be put where the node was. That is easy for the parts, for `editChildren` does it. It is easily forgotten for the one at the top, which has no parent here: whoever calls `simplify` has to write the result back itself.

- `edit` may not give nil for a part that was there. A field that is a list of cases can take only a case back, and one that is a name only a name. Another node there stops the compiler.
- A list is changed in place, and keeps its length. To add or remove statements, a step makes a new list and puts it into the field.
- Changing a node that stands in several places changes it for all. [Which these are](tree.md#nodes-that-stand-in-several-places) is a matter of four operations.
- In the example the `init` of the sum is lost. A real step gives it to what it returns, with [`initExpr`](tree.md#statements-that-run-first).

## Copying a tree

`copy(n)` makes a new record with the same fields. Lists are copied too, those of `init` and those that `children` visits, so that a change of the new list does not show in the old one. The nodes in the fields and in the lists are the same as before. A function and a name cannot be copied: there is one of each.

A copy of a whole tree is made of the two:

```pseudo | deepCopy: a tree of its own. If place is known, all new nodes get it.
deepCopy(place, n):
    if n.op is NAME, NONAME, LITERAL,
            NIL or TYPE:
        return n
    m = copy(n)
    if place is known: m.pos = place
    editChildren(m,
        c -> deepCopy(place, c))
    return m
```

Two things stay common to both trees, and a rebuilder should know it. The names are the same, so an assignment in the copy sets the variable of the original. This is right for a condition that is needed twice, and wrong for a body that shall run on its own variables, which is why [[inlining => 3.25]] reads the body from the unit again and does not copy it. And the *hidden* fields point to the same nodes, since `editChildren` leaves them out. These are descriptors, which nobody changes.

A place that is given has no mark of [[a statement's start => 3.12]], whatever the old one had. `copy` of an `OCLOSURE` gives a second node for the same function.

## The variable behind a place

`p.a[2].x = 1` writes to a part of something. Of what? If `p` is a variable and `a` an array, the answer is `p`: its memory changes. If `a` is a list, it is not `p`, for the elements are somewhere else.

The question is asked by whatever needs to know if a variable changes, or whether its address is taken.

```pseudo | outerValue: the place that a write to n changes a part of.
outerValue(n):
    repeat:
        if n.op is DOT, PAREN or CONVNOP:
            n = n.x
        else if n.op is INDEX, and
                the type of n.x an array:
            n = n.x
        else if n.op is XDOT, or INDEX and
                n.x has no type:
            stop the compiler
        else:
            return n
```

It goes on through a field of a struct, an element of an array, parentheses, and a conversion that changes nothing. It stops at everything else, so at `ODOTPTR`, `ODEREF` and the element of a list, whose memory is behind a pointer. If the result is an `ONAME`, the write changes that variable. The last case is a mistake of whoever asks: before typing nobody knows whether the way goes through a pointer.

## What has an address

`isAddressable(n)` says whether `&n` means anything, that is, whether `n` is a place in memory and not only a value.

{{check nodes-addressable}}
| The operation | It has an address |
| --- | --- |
| `ONAME` | yes, but not a function, of the class `PFUNC` |
| `ODEREF`, `ODOTPTR`, `OLINKSYMOFFSET` | yes |
| `ODOT` | if `x` has one |
| `OINDEX` | of an array: if `x` has one. Of a string: no. Of anything else, a list or a pointer, or if `x` has no type yet: yes |
| any other | no |

So `f().x` has none, and `f()[i]` has one if `f` gives a list. The conversion `OCONVNOP` has none, though it is looked through by the question above: `outerValue` asks what changes, and this one asks what may be written after `&`.

## Whether it is the zero value

`isZero(n)` is asked so that nothing is written where memory is zero already.

- `ONIL` is.
- An `OLITERAL` is if its value is the empty string, false, or a number equal to 0. A complex number is if both parts are 0.
- An `OARRAYLIT` is if all its elements are, and for an `OKEY` among them its `value` is asked. An `OSTRUCTLIT` is if the `value` of each of its fields is. Without elements both are. The value of a key is never missing in a finished tree. If your trees can lack one, say no.
- Nothing else is. An `OSLICELIT` without elements is a list, and not the nil list. A variable that holds 0 is no zero value here, since its value is not known from the node.

## Whether two expressions are one

In `x.list = append(x.list, v)` it would be good to know that both sides are the same place: then the list grows where it is, and only what has changed is written back. `sameSafeExpr(l, r)` says that `r` may be replaced by the value of `l`. For this they have to be written alike, and computing them once in place of twice must make no difference. The two are assumed to stand in one statement, so nothing changes a variable between them.

1. As long as `l` is an `OCONVNOP`, take its `x`. The same for `r`.
2. If the operations differ, or the types are not [[identical => 3.13]], the answer is no. Two nodes that both have no type yet go on, and one with a type and one without do not.
3. Otherwise the operation decides:

{{check nodes-same}}
| Operation | They are one if |
| --- | --- |
| `ONAME` | it is the same node |
| `ODOT`, `ODOTPTR` | both have a symbol in `sel`, it is the same one, and both `x` are one |
| `ODEREF`, `ONOT`, `OBITNOT`, `OPLUS`, `ONEG` | both `x` are one |
| `OCONV` | the type is a number or `bool`, and both `x` are one |
| `OINDEX`, `OINDEXMAP` | both `x` are one, and both `index` |
| `OADD`, `OSUB`, `OOR`, `OXOR`, `OMUL`, `OLSH`, `ORSH`, `OAND`, `OANDNOT`, `ODIV`, `OMOD` | both `x` are one, and both `y`, on the same side |
| `OLITERAL` | the values are equal |
| `ONIL` | always |
| any other | never |

If your trees can lack a part, the answer is no.

*Never* stands for much that is equal in truth. `a < b` is not in the list, nor is `len(x)`, and `a + b` and `b + a` are two. The answer no is always safe. A call is no because it may change something, and `[]byte(s)` because each must give a list of its own.

An index that is out of range panics, and it is in the list all the same: the program panics either way.

Two more questions, whether a variable is ever set again and what its value was, need a walk over the whole function. They are [[the subject of a later chapter => 3.23]].

## Cost

A walk over a function costs one call for each part of each node, so it grows with the size of the function. The danger is in a walk inside a walk. "Is this variable set again?" is a walk over the function, and a step that asks it at each variable takes a time that grows with the square of the size. For a function of ten thousand nodes, as generators write them, that is a hundred million steps. This is why [[3.23]] answers it for all variables in one walk.

Recursion uses the stack: one frame, or two, for each level. A long chain such as `a + b + c + ...` with ten thousand parts is ten thousand levels deep on the left. A task's stack grows, so this is no problem in Gloss. If you write your compiler in a language with a stack of a fixed size, give the thread a large one.

## What can be left out

A first version needs `visit`, `any` and `editChildren`, and `deepCopy` for [[loops over two kinds of values => 3.36]]. The hidden fields can be ordinary ones if nothing counts nodes. `isZero` may always answer no, and so may `sameSafeExpr`: the first costs some writes, the second makes `append` slower.

## How to test your own

The order of the walk is seen in no dump and in no program that comes out right. It is seen in what depends on it: the numbers of temporaries, and which of two equal things a message names. So test it by itself.

1. Make a node of each struct, with a name of its own in each field, and compare the order in which they come with [the table](../ref/tree-operations.md#the-structs), once without the hidden fields and once with them.
2. Walk `area` and `main` of the running program and compare with the figure above.
3. For `any`, count the calls: after the first yes there may be none.
4. For `deepCopy`, walk both trees side by side. The nodes at each step have the same operation, and are the same node for the five operations above and never for another.
5. Put a name, a constant and nil into the questions, and the forms in the tables that say no.

This site's check does the second with a walk of its own, over the text that the compiler prints. The walks, the copy and the answers of the four questions were compared with the compiler's own for 59,311 trees of the library and the runtime, with 4,433,223 nodes, and for 2,766 trees made at random. That was done once, on 26 December 2026, and is no part of the check.
