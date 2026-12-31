title: Methods that a type gets from elsewhere
tab: Extension methods
chapter: 2.17
place: 2
need: Can be left out of a first compiler. No package of the library or of the toolchain declares an extension method, but programs do.
search: How the Gloss checker finds an extension method. Which packages it looks in, how the receiver of the declaration is matched with the type of the value and its type parameters are found, when the address is taken, why own methods win, and what is said if two fit or the method is not called.

{{check methods-calls}}
| Declared | Called | What is called |
| --- | --- | --- |
| `impl<T> List<T> { fn ends(self) {} }` | `[1, 2].ends()` | `glossExt_ends_0_1<int>` |
| `impl<T> List<T> { fn ends(self) {} } impl List<int> { fn sum(self) {} }` | `["a"].sum()` | `["a"].sum undefined (type List<string> has no field or method sum): sum is an extension method of List<int>` |
| `impl<K comparable, V any> Map<K, List<V>> { fn all(self) {} }` | `val m = {"a": [1.5]}; m.all()` | `glossExt_all_0_2<string, f64>` |
| `struct Box<T> { v: T } impl Box<int> { fn add(&self) {} }` | `var b = Box(v: 1); b.add()` | `glossExt_add_0_0<>, the address` |

In the last column the types in `<>` are those that the parameters of the `impl` block stand for in this call.

An `impl` for a type of another package, or for some instances of a type only, declares [functions with hidden names](hidden.md). In `xs.ends()` nothing says that the function `glossExt_ends_0_1` is meant. There is a value of some type, a name, and perhaps many functions for the methods `ends` of many types. The checker has to find the one whose receiver fits.

## Which methods are asked

An extension method is looked for when the type has no field and no method of the name, neither itself nor [[in the prelude => 2.10]]. **What the type has itself wins.** Otherwise a program could change the meaning of `s.trim()` in a file that does not mention it.

```pseudo | The extension methods n that the file f can call: each function with its k.
extensions(f, n):
    out <- []
    for each package p in [current, and
            each that f imports, once]:
        for each name N in p's scope that
                extensionParts can read:
            m, k <- extensionParts(N)
            if m = n and (p = current
                    or N begins with "G"):
                append (the function N, k)
                    to out
    return out
```

`extensionParts` is [on the page before](hidden.md#the-names). Four things follow from these lines:

- **The file decides**, not the package. If `a.gl` imports `kit` and `b.gl` does not, `"x".shout()` may be right in one and wrong in the other.
- **An import must be there**, in any form. `import kit;`, `import kit as k;` and `import kit.{Box};` all bring the methods in.
- **It does not pass on.** If `kit` imports `loud`, the methods of `loud` are not there for a file that imports only `kit`. Otherwise a new import deep inside a library could break programs that use it.
- **The prelude counts for nothing** here, as no file imports it. Extension methods in it could not be called. It has none.

The compiler keeps the list of an imported package after the first question, as a map from the name of the method. Its own package it asks anew.

## Does it fit?

The record of `ends` has the receiver `List<T>`, and the value is a `List<int>`. They fit if there is a type for `T` that makes the first the same as the second. The search for it goes through both types side by side:

```pseudo | What stands in a where p has a type parameter goes into m. m is a map from the parameter's record to a type.
pair(p, a, m):
    if p is TypeParam:
        if m has nothing for p: m[p] <- a
        return
    a <- unalias(a)
    if p is Named and a is Named, and the
            origin of both is the same:
        pairAll(p.targs, a.targs, m)
    if p and a are both Pointer or Slice:
        pair(p.elem, a.elem, m)
    if p and a are both MapType:
        pair(p.key, a.key, m)
        pair(p.elem, a.elem, m)
    if p and a are both Tuple:
        pairAll(p.elems, a.elems, m)
    if p and a are both Signature:
        pairAll(types of p.params,
            types of a.params, m)
        pairAll(types of p.results,
            types of a.results, m)
    if p and a are both Array:
        pair(p.elem, a.elem, m)
        n <- p.lenOf
        if n /= none and m has nothing
                for n:
            m[n] <- a.lenOf ?? ConstArg(
                value: a.len, typ: int)

pairAll(ps, as, m):
    for i from 0 while both have an i:
        pair(ps[i], as[i], m)
```

The origin of a type that is no instance is the type itself. If two different kinds meet, `pair` does nothing, and does not say so. It also does not look into unions, structs and interfaces. It need not be careful, because its answer is tried out:

```pseudo | The types for the parameters ps with which recv is v, or none.
solve(recv, v, ps):
    m <- an empty map
    pair(recv, v, m)
    if m has nothing for one of ps:
        return none
    A <- [m[p] for p in ps]
    s <- Subst(params: ps, args: A)
    if not identical(apply(s, recv), v):
        return none
    for i, p in ps:
        c <- apply(s, p.constraint)
        if satisfies(A[i], c) /= ok:
            return none
    return A
```

[[`apply` => 2.4]], [[`identical` => 2.3]] and [[`satisfies` => 2.5]] are the procedures of the chapters before. The two tests do what `pair` leaves out:

- With `Pair<X, X>` and a `Pair<int, string>` the first `X` is `int`, and the second time there is an entry already. `apply` gives `Pair<int, int>`, which is not the type of the value.
- With `T Number` and a list of texts, `T` is `string`, and `string` does not satisfy `Number`.
- `A <- [...]` is in the order of the parameters and not in that in which they were found. Constraints are asked with all parameters replaced, for one may name another.

This is a small part of [[inference => 2.12]], which has to find type arguments for calls. The compiler uses the large procedure of that chapter here. That one takes a list for an iterator and a pointer for an `Option`, and here `identical` undoes it.

### With an address, or without

```pseudo | How the method e, a function with its k, is called on a value of the type v: the types for its first k parameters, and what is done to the value. none if it does not fit.
match(e, v):
    recv <- type of e.fn's first parameter
    ps <- first k type parameters of e.fn
    A <- solve(recv, v, ps)
    if A /= none:
        return Sel(e.fn, A, "")
    r <- unalias(recv)
    if r is Pointer:
        A <- solve(r.elem, v, ps)
        if A = none: return none
        return Sel(e.fn, A, "address")
    w <- unalias(v)
    if w is Pointer:
        A <- solve(recv, w.elem, ps)
        if A = none: return none
        return Sel(e.fn, A, "pointee")
    return none
```

A method with `&self` has a pointer as its first parameter. Called on a variable it gets the variable's address, `"address"`. A method with `self` that is called through a pointer gets what the pointer leads to, `"pointee"`. Only one step is made, in one direction.

{{check methods-calls}}
| Declared | Called | What is called |
| --- | --- | --- |
| `impl int { fn inc(&self) {} }` | `var n = 1; n.inc()` | `glossExt_inc_0_0<>, the address` |
| `impl int { fn inc(&self) {} }` | `var n = 1; (&n).inc()` | `glossExt_inc_0_0<>` |
| `impl int { fn half(self) {} }` | `var n = 1; (&n).half()` | `glossExt_half_0_0<>, what it points to` |
| `impl<T> *T { fn at(self) {} }` | `var n = 1; n.at()` | `glossExt_at_0_1<int>, the address` |
| `impl<P, Q> (P, Q) { fn swap(self) {} }` | `(1, "a").swap()` | `glossExt_swap_0_2<int, string>` |
| `struct Two<A, B> { a: A, b: B } impl<P any, Q List<P>> Two<P, Q> { fn all(self) {} }` | `Two(a: 1, b: [2]).all()` | `glossExt_all_0_2<int, List<int>>` |
| `impl<P any, N const int> Array<P, N> { fn n(self) {} }` | `Array<bool, 3>().n()` | `glossExt_n_0_2<bool, 3>` |
| `type Ids List<int>; impl<T> List<T> { fn ends(self) {} }` | `Ids([1]).ends()` | `Ids([1]).ends undefined (type Ids has no field or method ends)` |
| `type Same = List<int>; impl Same { fn ends(self) {} }` | `[1].ends()` | `glossExt_ends_0_0<>` |
| `impl int { fn half(self) {} }` | `val b: u8 = 1; b.half()` | `b.half undefined (type u8 has no field or method half): half is an extension method of int` |

`Ids` is a type of its own, so an extension of `List<T>` is none of `Ids`. An alias is no type of its own. And no conversion is tried: a `u8` is no `int`, though a constant would become one.

The type before the dot of an `impl` cannot be written in every form. The parser wants a name directly after `impl`. After `impl<P, Q>` any type may follow, a tuple or a function type among them.

## The call

```pseudo | The operand of x.n, for a value x whose type has no n. e is the node of x.n. called says whether a call calls it.
added(e, x, called):
    n <- the name at e.field
    v <- default(x.type)
    found <- [match(g, v)
        for g in extensions(file, n)
        if match(g, v) /= none]
    if found = []: return none
    if len(found) > 1:
        return error(e.field,
            "ambiguous", n, the paths of
            the packages of found, v)
    s <- found[0]
    if not called:
        return error(e.field,
            "not called", n, x.type, e)
    if s.how = "address":
        if inConstant(e.base) /= none:
            error(e.field, "constant",
                n, e.base,
                reason(e.base, false))
        else if unnamed(e.base, x):
            error(e.field, "no place", n,
                e.base)
        else if ofCopy(e.base) /= none:
            error(e.field, "copy", n,
                e.base, ofCopy(e.base))
        else if x.inParam:
            error(e.field, "parameter",
                n, e.base)
        else if ofContext(e.base):
            error(e.field, "shared", n,
                e.base)
    extSels[e] <- s
    uses[the token of e.field] <- s.fn
    g <- s.fn.sig
    k <- len(s.types)
    r <- Subst(params: the first k of
        g.tparams, args: s.types)
    t <- g without its first k tparams and
        without its first parameter
    return a Value of the type
        signature(r, t)
```

`default` turns an untyped constant into its [[default type => 2.9]], so `1.half()` is about an `int`. `error` reports, and gives an invalid operand, which only the first two calls of it return. `inConstant`, `unnamed`, `ofCopy` and `ofContext` are [[of the chapter on expressions => 2.10]], which asks them of the type's own methods with `&self` too. There, `unnamed` is a mistake only if the method has no result. Here it always is one.

The operand is a function without the receiver, and whoever checks the call sees nothing special. It gives the method's own type parameters, the default values of parameters and the names of arguments their usual treatment. That the receiver is still to be put in front stands in the table [`extSels`](tables.md#the-tables), and the stage that writes the call reads it there.

The messages. The words in capitals are filled in with what `error` is given, in this order:

| Name | Message |
| --- | --- |
| "ambiguous" | `N is ambiguous: PATHS both extend T with N`. `T` is `v`, the *default* type of the value. `PATHS` has a path for each method that fits, sorted by its bytes, with ` and ` between them |
| "not called" | `N is an extension method of T: it can only be called, CODE(...)`. `T` is the type of the value *itself*, so `untyped int` for a 1 |
| "constant" | `cannot call &self method N on CODE: WHY` |
| "copy" | `cannot call &self method N on CODE: WHY` |
| "no place" | `cannot call &self method N on CODE: it isn't a variable` |
| "parameter" | `cannot call &self method N on CODE: a parameter can't change` |
| "shared" | `cannot call &self method N on CODE: tasks and callers share the context, and a function's change of it is undone when it returns: change it by assigning to it` |

`CODE` is the text of a node, as it stands in the source.

{{check methods-calls}}
| Declared | Called | The message |
| --- | --- | --- |
| `impl List<int> { fn a(self) {} } impl<T> List<T> { fn a(self) {} }` | `[1].a()` | `a is ambiguous: main and main both extend List<int> with a` |
| `impl int { fn a(self) {} }` | `val f = 1.a; _ = f` | `a is an extension method of untyped int: it can only be called, 1.a(...)` |
| `const K = 1; impl int { fn a(&self) {} }` | `K.a()` | `cannot call &self method a on K: K is a constant` |
| `impl int { fn a(&self) int { 1 } }` | `_ = 1.a()` | `cannot call &self method a on 1: it isn't a variable` |
| `impl int { fn a(&self) {} } fn f(p: int \| string) { var q = p; if q is int { q.a(); } }` | `f(1)` | `cannot call &self method a on q: q is a copy here, the int that the test has found in it, and the change would be lost: change a variable of your own (var own = q;), and assign to q behind the block` |
| `impl int { fn a(&self) {} } fn f(p: int) { p.a(); }` | `f(1)` | `cannot call &self method a on p: a parameter can't change` |
| `impl Mono { fn a(&self) {} }` | `context.deadline.a()` | `cannot call &self method a on context.deadline: tasks and callers share the context, and a function's change of it is undone when it returns: change it by assigning to it` |
| `impl int { fn a(self) {} }` | `_ = Some(1)?.a()` | `?. reaches a field, or a method int declares, and a is a method added to it: write .map(v => v.a(...))` |
| `impl int { fn a(self) {} } impl u8 { fn a(self) {} }` | `"x".a()` | `"x".a undefined (type untyped string has no field or method a): a is an extension method of int and u8` |

The sixth row is given before `added` is asked, by [the rule for `?.`](../operands/parts.md#what-may-be-absent). If nothing fits, `added` gives `none`, and the message is the usual one for a name that is not there, with the value's own type. If `extensions` has found anything, the message goes on with ": n is an extension method of", and the types of all their receivers with " and " between them. Those of its own package come first, by the number `n` in their names, and then the imported packages in the order of the imports, by `n` in each.

One more question comes from the chapter on [[constants => 2.10]]. `val k = 5;` is no constant if a method changes `k`:

```pseudo | Whether x.n, for a variable x of the type t, would take the address of x by an extension method.
addedChanges(t, n):
    return any(match(e, t).how = "address"
        for e in extensions(file, n))
```

## Traced

`xs.ends()` in the small program, where `xs` is a `List<int>`:

1. The [[lookup => 2.5]] finds nothing on `List<int>`, and nothing on the prelude's `List`.
2. `extensions` goes through the scope of `main` and of `fmt`. `glossExt_ends_0_1` has the method `ends`, and k is 1. `glossExt_dropFirst_1_1` has another name.
3. `solve(List<T>, List<int>, [T])`: `pair` meets two lists, and then `T` and `int`. `apply` gives `List<int>`, which is identical. `any` is satisfied.
4. One was found, and it is called. `ends` has `self`, so nothing is done to the value.
5. `(self: List<T>) (T, T)` becomes `fn() (int, int)`.

{{dump info extSels in running/methods.gl | address | What is noted for the two calls. The key is the node of `xs.ends`, without the `()`.}}

{{dump info uses in running/methods.gl :: dropFirst :: ends | glossExt_dropFirst_1_1, glossExt_ends_0_1 | What the names of the last two lines stand for.}}

## What is refused when it is declared

A method that nobody can ever reach is a mistake. After an extension method has been declared, the checker asks whether the type has a field or a method of this name, in the same way as for `x.n`:

{{check diagnostics}}
| The program | What the checker says |
| --- | --- |
| `struct S {} impl List<int> { fn first(self) {} }` | `List<int> has a field or method first of its own, which x.first would find first: give this extension method another name` |
| `struct S {} type R = S; impl S { fn a(self) {} } impl R { fn a(self) {} }` | `R has a field or method a of its own` |
| `struct S {} type R = S; impl R { fn a(self) {} } impl S { fn a(self) {} }` | `R has a field or method a of its own` |

The method is declared all the same, and its body is checked. If a new version of the prelude gives lists a method `ends`, this program is refused, and does not silently do something else.

Ask this question after all blocks have been read. The methods of a block that stands below are not known earlier.

## Two packages with one name

A program imports two packages that both extend `string`:

```file extending/gloss.toml | A project with two libraries.
[package]
name = "acme/extending"
version = "0.1.0"
```

```file extending/lib/loud/loud.gl | One library.
package loud;

impl string {
	pub fn shout(self) string { self + "!" }
	fn whisper(self) string { self }
}
```

```file extending/lib/quiet/quiet.gl | The other. It imports the first.
package quiet;

import extending.loud;

impl string {
	pub fn hush(self) string { "(" + self.shout() + ")" }
}
```

```file extending/bin/main.gl | A program that imports the second alone.
package main;

import extending.quiet;
import std.fmt;

fn main() { fmt.println("a".hush()); }
```

```run
cd extending
gloss run ./bin
sed 's/hush/shout/' bin/main.gl >x && mv x bin/main.gl
gloss run ./bin 2>&1 | grep -o '"a".*' || true
```

```output
(a!)
"a".shout undefined (type untyped string has no field or method shout)
```

`shout` is not there for the program, which has not imported `loud`. Nor would `whisper` be if it had, since it is private.

A file may import one package under two names, `import extending.loud; import extending.loud as l;`. The word "once" in `extensions` is for this case: without it each method of the package would be found twice, and every call would be ambiguous.

## Why it is made so

**One must fit, and no more.** `List<int>` is more special than `List<T>`, and the compiler could take the more special one. Then an `impl List<int>` in one package would change what a call means that was written for another's `impl<T> List<T>`. As it is, the program is refused and its author decides.

**Only calls.** For a type's own method, `val f = p.move` is a function that has `p` in it. The stage that writes units has no form for this with a hidden function. `x => x.ends()` says the same. After a type, as in `List<int>.ends`, no extension method is looked for either.

**No interfaces.** A type does not implement an interface by an extension method. The table by which a value in an interface finds its methods [[belongs to the type => 3.39]] and is made where the type is declared, and there nobody knows of the extension.

## Cost

A call of an extension method, and each name that does not exist, goes through all names in the scope of its own package and the lists of the imports. The compiler does this in a program without any extension method as well. Whoever keeps the methods of the package in a map by their names asks one entry.

## How to test your own

Make packages in which many calls fit none or two methods. Few names and few types will do: `a` to `e`, and `int`, `string`, `List`, `Map`, a tuple, a generic struct, each with parameters in it and without. Compare the function, its types, and whether the address was taken. A wrong answer of `pair` is mostly hidden by `identical`, so test receivers in which a parameter stands twice, at different depths. The site's check makes 1,500 such packages with some 30,000 calls that find a method. In addition the packages import three others.

`compiler/tests/extension.gl` prints what its calls give, and `extension_err.gl` has the mistakes.
