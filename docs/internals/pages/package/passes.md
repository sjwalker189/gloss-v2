title: Checking a package, step by step
tab: The steps of checking
chapter: 2.6
place: 1
need: Required.
search: Draft.

x

{{check package-order}}
| Step | What is done | Goes through | A file that is wrong there | What is said |
| --- | --- | --- | --- | --- |
| 1 | errors of the parser | files | `fn f() { _ = 1 + ; }` | `expected an expression` |
| 1 | attributes | files | `@zed fn zed() {}` | `unknown attribute @zed` |
| 1 | # forms | files | `#zed` | `unknown #zed` |
| 1 | opaque | files | `opaque struct Zed {}` | `opaque goes on a pub type` |
| 1 | older forms | files | `struct Zed { fn zed = { a } }` | `fn zed = { ... } names a set of functions` |
| 3 | imports | files | `import std.fmt.{noZed};` | `std.fmt has no noZed` |
| 3 | names | files | `var zed = 1; var zed = 2;` | `zed redeclared in this package` |
| 5 | constants | files | `const zed = 1; const zed = 2;` | `zed redeclared in this package` |
| 6 | aliases | names | `type Zed = NoZed;` | `undefined: NoZed` |
| 7 | cycles of aliases | names | `type Zed = Zed \| f64;` | `invalid recursive type Zed: an alias` |
| 8 | types | names | `struct Zed { a: NoZed }` | `undefined: NoZed` |
| 9 | cycles | names | `struct Zed { a: Zed }` | `invalid recursive type Zed` |
| 10 | impl | files | `impl NoZed { fn f(self) {} }` | `undefined: NoZed` |
| 11 | conform | files | `struct Zed {} interface Zeds { fn f(self); } impl Zeds for Zed {}` | `sample.Zed does not implement sample.Zeds` |
| 12 | signatures | names | `fn zed(a: NoZed) {}` | `undefined: NoZed` |
| 13 | init | files | `fn init() { noZed; }` | `undefined: noZed` |
| 14 | blank | files | `var _ = noZed;` | `undefined: noZed` |
| 15 | defaults | names | `interface Zed { fn f(self) { noZed; } }` | `undefined: noZed` |
| 16 | static | files | `struct Zed {} impl Zed { fn new() Self { noZed } }` | `undefined: noZed` |
| 17 | methods | files | `struct Zed {} impl Zed { fn f(self) { noZed; } }` | `undefined: noZed` |
| 18 | bodies | names | `fn zed() { noZed; }` | `undefined: noZed` |
| 18 | values | names | `var zed = noZed;` | `undefined: noZed` |
| 18 | field defaults | names | `struct Zed { a: int = noZed }` | `undefined: noZed` |
| 19 | endless | found | `fn zed<T any>(x: T) { zed([x]); }` | `instances without end` |
| 20 | late | found | `struct Zed {} impl Zed { pub fn String(self) string { "" } }` | `String is not the method` |
| 21 | c | files | `import std.c; export fn zed() string { "" }` | `export fn zed returns string` |
| 22 | extern | files | `extern struct Zed { a: string }` | `extern struct Zed: field a` |
| 23 | linkname | files | `@linkname("zed") fn zed();` | `@linkname is for a file` |
