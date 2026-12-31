title: Methods that an interface gives
tab: Default methods
chapter: 2.17
place: 3
need: Can be left out of a first compiler. No interface of the library or of the toolchain has a default method, but those of programs do.
search: How the Gloss checker handles a method of an interface that has a body. It becomes one generic function with the type parameter Self, and impl I for T gives T a small method that calls it. With the pseudocode, methods with &self, generic interfaces, interfaces inside others, and what is said when a method is missing.

{{check methods-gets}}
| Package | What the types get |
| --- | --- |
| `struct Point {} interface Drawn { fn name(self) string; fn label(self) string { self.name() } } impl Drawn for Point { fn name(self) string { "p" } }` | `Point.label calls GlossIfaceDefault_Drawn_label<Point>` |
| `struct Point {} interface Drawn { fn name(self) string; fn label(self) string { self.name() } } impl Drawn for Point {}` | `Point.label calls GlossIfaceDefault_Drawn_label<Point>`, `Point does not implement Drawn: missing method name` |
| `struct Point {} interface Drawn { fn name(self) string; fn label(self) string { self.name() } } impl Point { fn name(self) string { "p" } }` | |

The interface asks for two methods and has a body for one of them. `Point` says in its `impl Drawn for Point` that it wants to have the interface. It declares `name` and gets `label`. In the last row `Point` has a method `name` and says nothing, and so it gets nothing.

A type [[implements an interface => 2.5]] by having its methods, whether or not it says so. That stays true. `impl I for T` adds two things: the methods that `T` lacks are taken from `I` if it has bodies for them, and the question whether `T` now has all is asked at once.

## One function for all types

The body of `label` calls `self.name()`, and `name` is another function for every type. It could be copied into each type that wants it, and checked there. Then a mistake in the body would be reported for each type anew, in a package whose author did not write the body. The checker does it otherwise. It makes [one generic function](hidden.md) of the body:

```gloss-part
fn GlossIfaceDefault_Drawn_label<Self Drawn>(self: Self) string { `<${self.name()}>` }
```

`Self` is an ordinary [[type parameter]], and its [[constraint]] is the interface. So a value of `Self` has the methods of `Drawn` and nothing else, which is just what the author of an interface may use. The body is checked once, where the interface is declared, and it is right for all types.

```pseudo | After the interface I, declared by d, has been worked out. i is its record, and s the scope with its type parameters.
defaults(I, i, d, s):
    for each method m of d with a body,
            in order:
        f <- the first of i.methods with
            m's name
        t <- I, or the instance of I with
            its own parameters
        S <- TypeParam(name: "Self",
            constraint: t)
        self <- Var(name: "self", typ: S)
        h <- Func(
            name: defaultName(I, m),
            pub: true,
            sig: Signature(
                tparams: I.tparams + [S],
                params: [self]
                    + f.sig.params,
                results: f.sig.results,
                variadic: f.sig.variadic))
        put h into the package's scope
        defaultBodies[h] <- m, the file
        put m's body on the list, with
            the receiver self and scope s
```

An interface that has a type parameter, `Source<T>`, passes it on: the function has `<T, Self>`, and `Self` satisfies `Source<T>`. `Self` comes last, because the parameters of the interface have their numbers already.

The function belongs to the package of the interface, and is `pub` whether or not the interface is. Its parameters are the records of the interface's method.

A method named `_` is not in `i.methods`, and gets no function. Nor does any method of an `interface _ {}`. A body that such a method has is checked, with `S` and `self` as above.

An interface that declares two methods of one name is in error, "duplicate method a", and only the first is in `i.methods`. "The first" in `defaults` is for this case: a body of the second then gets the signature of the first.

## What impl I for T adds

```pseudo | The first of an impl I for T that this package may write. T is the declared type, and i the interface as it stands there, perhaps an instance.
conform(T, i, at):
    t <- T, or the instance of T with its
        own parameters
    ms <- allOf(under(i))
    ptr <- any(h /= none and h.mut
        for m in ms, h = declared(t, m))
    self <- t
    if ptr: self <- Pointer(elem: t)
    for m in ms:
        if declared(t, m) /= none:
            go on with the next
        d <- declaring(i, m.name, 0)
        if d = none: go on with the next
        h <- defaultOf(d, m)
        if h = none: go on with the next
        f <- Func(name: m.name,
            pkg: current, pub: m.pub,
            mut: ptr, sig: Signature(
                recv: self of type self,
                params: m.sig.params,
                results: m.sig.results,
                variadic: m.sig.variadic))
        append f to T's methods
        defaultStubs[f] <- h,
            d.targs + [self], at
    r <- implements(self, i)
    if r /= ok: say r at at

declared(t, m):
    r <- methodFor(t, m)
    if r = none
            or not sameName(r.method, m):
        return none
    return r.method
```

```pseudo | The declared interface whose own list has the method: t, or one inside it, depth first.
declaring(t, name, depth):
    if depth > 16: return none
    n <- unalias(t)
    if n is not Named: return none
    u <- under(n)
    if u is not Interface: return none
    if any(m.name = name
            for m in u.methods):
        j <- declaredAs(n)
        if j /= none:
            return declaring(j, name,
                depth + 1)
        return n
    for e in u.embeddeds:
        d <- declaring(e, name, depth + 1)
        if d /= none: return d
    return none

defaultOf(n, m):
    o <- n.origin ?? n
    return the function defaultName(o, m)
        in the scope of o.pkg, or none

declaredAs(n):
    o <- n.origin ?? n
    a <- the alias "GlossIfaceOf_" +
        o.name in the scope of o.pkg
    if a = none: return none
    return a.rhs with n.targs for
        a.tparams
```

`type J I;` makes a new interface with the methods of `I`, and the defaults are methods too. But their functions have `I` in their names, and `J` has only the record of the methods. So where `J` is declared, and `I` has a default for one of its methods, an alias `GlossIfaceOf_J = I` is put into the scope of the package, and goes [into the export data](../ref/carriers.md). `J` may be generic, `type J<T> I<T>`, and the alias is then as well.

`allOf`, `methodFor`, `sameName` and `implements` are those of [[the chapter on methods => 2.5]]. `conform` is called when [[all impl blocks have been read => 2.6]], for each interface after `impl`, in the order of the files. What it needs is known by then. The methods of `T` may stand in several blocks, and which of them `T` lacks can only be said after the last.

The new method has no body in the source. The table `defaultStubs` has from the `Func` the function that it calls, the types for its parameters, and the node of the interface in the `impl`, whose place it has in messages. When the methods of `T` are written for the back end, its body is made from this entry:

```gloss-part
fn label(self) string { return GlossIfaceDefault_Drawn_label<Point>(self); }
```

The source calls such a small method a stub. The call has all parameters of the method after `self`, and the last of a variadic one is passed on as the list that it is. The back end usually [[copies the function into it => 3.25]].

{{dump info defaultStubs in running/methods.gl | GlossIfaceDefault_Drawn_label | The entry for `Point`.}}

## When a method needs &self

{{check methods-gets}}
| Package | What the types get |
| --- | --- |
| `struct S { n: int } interface I { fn inc(&self); fn get(self) int; fn two(self) int { self.inc(); self.get() } } impl I for S { fn inc(&self) { self.n += 1; } fn get(self) int { self.n } }` | `*S.two calls GlossIfaceDefault_I_two<*S>` |
| `struct S { n: int } interface I { fn inc(&self); fn get(self) int; fn two(self) int { self.inc(); self.get() } } impl I for S { fn inc(self) {} fn get(self) int { self.n } }` | `S.two calls GlossIfaceDefault_I_two<S>` |

`two` is declared with `self`, and its body calls `inc`, which changes the value. If `Self` were `S`, the function would get a copy and `inc` would change that. So if one of `T`'s *own* methods for the interface takes `&self`, then `Self` is `*T`, and all the defaults that `T` gets from it are methods with `&self`. Whether the interface has written `&self` does not matter: in the second row nothing needs a pointer.

`ptr` is worked out once, before the first default is added. A `T` that gets a default by one interface as a method with `&self` has it for the next interface as any other method, and then `ptr` is true there if that interface asks for it.

In the same way `implements` is asked about `*T` if `ptr` is true. The declaration `impl I for S` is right, and `val i: I = s` is refused all the same, with "inc takes &self, so it is a method of *S". The value for the interface is `&s`.

## Interfaces inside interfaces

{{check methods-gets}}
| Package | What the types get |
| --- | --- |
| `struct S {} interface A { fn a(self) int { 1 } } interface B { A; fn b(self) int { self.a() } } impl B for S {}` | `S.b calls GlossIfaceDefault_B_b<S>`, `S.a calls GlossIfaceDefault_A_a<S>` |
| `struct S {} interface A { fn a(self) int { 1 } } interface B { A; fn a(self) int { 2 } } impl B for S {}` | `S.a calls GlossIfaceDefault_B_a<S>` |
| `struct S {} interface A { fn a(self) int { 1 } } interface B { A; fn a(self) int; } impl B for S {}` | `S does not implement B: missing method a` |
| `struct S {} interface A { fn a(self) int { 1 } } interface C { fn a(self) int { 3 } } interface B { A; C; } impl B for S {}` | `S.a calls GlossIfaceDefault_A_a<S>` |
| `struct S {} interface A { fn a(self) int { 1 } } interface C { fn a(self) int { 3 } } impl C for S {} impl A for S {}` | `S.a calls GlossIfaceDefault_C_a<S>` |
| `struct S {} interface Src<T> { fn n(self) T; fn two(self) (T, T) { (self.n(), self.n()) } } interface Wrap<V> { Src<List<V>>; } impl Wrap<int> for S { fn n(self) List<int> { [1] } }` | `S.two calls GlossIfaceDefault_Src_two<List<int>, S>` |
| `struct S<T> { v: T } interface Two<U> { fn one(self) U; fn both(self) (U, U) { (self.one(), self.one()) } } impl<T> Two<List<T>> for S<T> { fn one(self) List<T> { [self.v] } }` | `S<T>.both calls GlossIfaceDefault_Two_both<List<T>, S<T>>` |

- The outer interface comes before those inside it, and of these the first that has the method, to the bottom of it.
- An interface that declares a method again *without* a body takes the default away. `declaring` finds the outer interface, and there is no function for it.
- The first `impl` that gives a method wins. For the second the type has the method already.
- For an instance `d.targs` are the arguments of the interface where it stands inside, after substitution. In the row with `Wrap`, `declaring` finds `Src<List<V>>` in the declaration, and `under` of `Wrap<int>` has put the `int` in.

The limit of 16 ends the search in an interface that contains itself, which [[is an error => 2.8]] that has been reported. A default in an interface that lies inside 17 others is not found.

A type's own method is its own if it has the name, and nothing else is asked. If its type is wrong, no default takes its place, and `implements` says what is wrong with it:

{{check methods-gets}}
| Package | What the types get |
| --- | --- |
| `struct S {} interface I { fn a(self) int { 1 } } impl I for S { fn a(self) string { "" } }` | `S does not implement I: method a has type fn() string, not fn() int` |
| `struct S {} interface I { fn a(self) int { 1 } } impl I for S { fn A(self) int { 2 } }` | `S.a calls GlossIfaceDefault_I_a<S>` |
| `struct S { a: int } interface I { fn a(self) int { 1 } } impl I for S {}` | `S.a calls GlossIfaceDefault_I_a<S>` |
| `struct S {} interface I { fn a(self) int { 1 } } impl I for S { fn a() int { 2 } }` | `S.a calls GlossIfaceDefault_I_a<S>` |
| `struct S {} interface I { fn a(self) int { 1 } } type J = I; impl J for S {}` | `S.a calls GlossIfaceDefault_I_a<S>` |
| `struct S {} interface I<V> { fn n(self) V; fn a(self) V { self.n() } } type J<T> I<T>; impl J<int> for S { fn n(self) int { 1 } }` | `S.a calls GlossIfaceDefault_I_a<int, S>` |
| `interface I { fn a(self) int { 1 } } impl I for int {}` | `only extend of a type of this package, as it is declared, can declare the interfaces it implements` |

`A`, a field `a` and a static function `a` are none of them the method `a`.

## With default values

A parameter of an interface's method may have a default value, whether the method has a body or not:

```gloss-part
interface Log {
	fn line(self, text: string, level: int = 1);
	fn blank(self, n: int = 3) { ... }
}
```

The caller evaluates it, as for a function, and the type that it sees decides. A call `l.line("a")` of an `l: Log` uses the 1 of `Log`, also if the type of the value in `l` has a method `line` with another default, or with none. The same call on that type uses what is written there. For a type parameter `T Log` the method is the interface's, and so is the default. The stub that a type gets for `blank` has the parameters of the interface's method and their defaults with them.

So a parameter has to know where its default is kept. In the package of the interface that is its expression, which is written into each call. For other packages the interface's package has [a `GlossDefault_Log_line_level`](../ref/carriers.md), and the package of a type with a stub has one for the stub, a `GlossDefault_Point_blank_n`, which is the same value or calls the interface's.

In a generic interface a default value is a constant or `T()`, for the reason that holds for [[a generic function => 2.11]]: the name that carries it has no type parameters.

## Why it must be declared

`Point` in the third row of this page has a method `name`, and with a default it would have all of `Drawn`. It gets nothing, since nobody has asked. If a type got the methods of every interface that it nearly implements, then each new interface with a default would add methods to types all over the program, and to those of other packages. So a type has to ask for them, and only its own package may do so. The table of a type's methods [[is made with the type => 3.39]], once.

The checks of `impl I for T` are useful without any default, too. A misspelt method is reported in the package of the type, and not where somebody passes a value for the interface.

## What to leave out at first

All of it. The library has no `impl I for T` at all. If you keep only the last two lines of `conform`, programs that write one without needing a default are compiled, and are told what is missing.

## How to test your own

Print for each type the methods that it got, in order, with the function and the types for its parameters. The site's check makes four interfaces for each of 1,500 packages, one inside the other and some with a type parameter, declares methods with a few names at random, and lets types implement them. It gets some 4,000 stubs, and in two of three cases a message that something is missing, and compares both.

The program that is compiled tests it whole: call the default through the value, through a pointer and through the interface. `compiler/tests/conform.gl` and `conform_err.gl` do.
