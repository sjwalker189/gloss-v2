title: Names that carry declarations
tab: Names as carriers
chapter: R.8
search: The table of all names that the Gloss compiler adds to a package to tell its importers what the export data has no field for, such as GlossDefault_, GlossPrivate_ and GlossExt_, with the value of each, who writes it and who reads it; and how a name is spelled in the export data.
need: Required, for a compiler that shares export data with Gloss's own. One that reads only what it has written itself may use fields of its own.

The [[export data]] of a package lists its objects: constants, variables, types and functions. Its format is Go's, and Go has no opaque types, no default values and no static functions. The compiler could have changed the format. Instead it adds objects whose names say what is missing, and the importer looks for these names.

For `pub fn listen(port: int = 80)` the package gets a second object, the constant `GlossDefault_Listen_port` with the value 80. When another package calls `listen()`, the front end finds the constant and writes the 80 into the call.

[[3.3]] describes the export data and [[3.4]] the importer. A program cannot use such a name by accident, since it would have to begin a name with `Gloss` itself.

## The names

After the prefix come one, two or three names with a `_` between them, or a `·`. The samples were given to the front end, and the table shows the name and the value that it made. *Named in* is the files under `compiler/lib` that have the prefix.

{{table carriers}}

### Where the parts end

A name may have a `_` in it, and then the parts could not be told apart: `A_b_c` would be the field `c` of `A_b` and the field `b_c` of `A`. So if one of the parts has a `_`, a `·` stands between all of them, which no name can have:

{{code compiler/lib/types/objects.gl joinNames}}

The importer takes `GlossDefault_` apart by the same rule. Two names are of a function and its parameter, and three of a type, a method and its parameter. If it begins with `GlossStatic_` or `GlossExt_`, all that is before the last `·` is the name of a function. In `GlossDeprecated_` a `·` always stands between a type and its method, because that prefix has whole names too, and `A_b` may be one. For the other prefixes the importer does not cut: it asks whether the name of the type and the member is there.

In `GlossExt_` the method's name is all that is before the last two `_`.

### Which packages write them

`GlossDefault_`, `GlossDefaultZero_`, `GlossFieldDefault_`, `GlossTypeDefault_`, `GlossStatic_`, `GlossExt_` and `GlossIfaceDefault_` are written for every package. They are also written for what is not `pub`, with the name that it has in the unit: `fn f(n: int = 1) {}` gives `GlossDefault_f_n`. No importer needs those.

The other twelve depend on the [path of the package](path-rules.md). The samples of the first table were given to the front end as packages with these paths:

{{check carriers-writes}}

| Package | Which of the twelve it writes |
| --- | --- |
| of the base layer, such as `internal/*` | none. A capital letter is what exports there |
| `cmd/glossc/backend/*` | `GlossPrivate_`, `GlossPub_`, `GlossOpen_`, `GlossOpaque_`, `GlossCore_`, `GlossDeprecated_` |
| `gloss/prelude` | `GlossPrivate_`, `GlossPub_`, `GlossPrivateMember_`, `GlossFixed_`, `GlossOpen_`, `GlossOpaque_`, `GlossDeprecated_`, and `GlossDeclared_` for its functions |
| any other of the tree, such as `gloss/std/*` | `GlossPrivate_`, `GlossPub_`, `GlossPrivateMember_`, `GlossFixed_`, `GlossDeclared_`, `GlossDeclaredMember_`, `GlossDeclaredField_`, `GlossOpen_`, `GlossOpaque_`, `GlossCore_`, `GlossDeprecated_` |
| of a project, such as `acme/kit` | all |

Only a package without `nil` pointers that is not of the runtime has a `GlossNeedsZero_`. In the others every type has a zero value, or they answer for what they make.

A function of a file `*_test.gl` gets no `GlossPrivate_` if its name begins with `Test`, `Benchmark`, `Fuzz` or `Example`, because `gloss test` calls it by that name.

### Defaults with a hard name

Two kinds of default are easily lost between packages: that of a field of a generic struct, and that of a parameter with a `_` in its name. This project has both:

```file defaults/gloss.toml | A project of a library and a program.
[package]
name = "acme/kit"
version = "0.1.0"
```

```file defaults/lib/kit.gl | The library.
package kit;

pub fn wide(max_width: int = 80) int { max_width }

pub struct Pair<T> { pub count: int = 2, pub value: T }

pub struct Plain { pub count: int = 2 }
```

```file defaults/bin/main.gl | The program leaves out both.
package main;

import kit;
import std.fmt;

fn main() {
	fmt.println(kit.Plain().count, kit.Pair(value: "a").count, kit.wide());
}
```

```run
cd defaults
gloss run ./bin
```

```output
2 2 80
```

A front end that does not find `GlossFieldDefault_Pair_count` must not stay silent: the field would be 0. And one that cuts `Wide_max_width` at its first `_` would look for a method `max` of a type `Wide`, and refuse a right call.

### Other values

{{check carriers-gives}}

| Package | Name | Which is |
| --- | --- | --- |
| `pub fn f(xs: List<int> = []) {}` | `GlossDefault_F_xs` | a function, fn() List<int> |
| `pub struct Box {} impl Box { pub fn put(self, n: int = 2) {} }` | `GlossDefault_Box_Put_n` | a constant, int, 2 |
| `fn f(n: int = 1) {}` | `GlossDefault_f_n` | a constant, int, 1 |
| `impl int { pub fn up(self, n: int = 1) {} }` | `GlossDefault_GlossExt_up_0_0·n` | a constant, int, 1 |
| `pub struct Lexer {} pub fn lexer(n: int = 1) {}` | `GlossDefault_Lexer_·n` | a constant, int, 1 |
| `pub struct Box {} impl Box { pub fn new(n: int = 2) Self { Self() } }` | `GlossDefault_GlossStatic_Box_new·n` | a constant, int, 2 |
| `pub fn f(x: f64 = 2) {}` | `GlossDefault_F_x` | a constant, f64, 2 |
| `pub fn wide(max_width: int = 80) {}` | `GlossDefault_Wide·max_width` | a constant, int, 80 |
| `pub struct S { pub xs: List<int> = [1] }` | `GlossFieldDefault_S_xs` | a function, fn() List<int> |
| `pub struct Pair<T> { pub count: int = 2, pub value: T }` | `GlossFieldDefault_Pair_count` | a constant, int, 2 |
| `pub struct Pair<T> { pub name: string \| T = "a", pub value: T }` | `GlossFieldDefault_Pair_name` | a constant, string, "a" |
| `@default(5) pub type Level int;` | `GlossTypeDefault_Level` | a constant, shapes.Level, 5 |
| `pub struct Box {} impl Box { @deprecated("use b") pub fn a(self) {} }` | `GlossDeprecated_Box·a` | a constant, string, "use b" |
| `pub enum Shape { Circle(Radius: f64) }` | `GlossDeclaredField_Shape_Circle_Radius` | a constant, string, "Radius" |

A default is a constant if its type is a basic one, or made of one, and its value is a constant. Every other default is a function, which is called each time.

## How a name is spelled

Export data marks what is `pub` by a capital letter, as Go does. So the name in it is often not the one that the program has:

{{check carriers-names}}

| Package | Declared | In the unit |
| --- | --- | --- |
| `pub fn div() {}` | `div` | `Div` |
| `fn div() {}` | `div` | `div` |
| `pub struct Lexer {} pub fn lexer() {}` | `lexer` | `Lexer_` |
| `pub struct Box { pub size: int }` | `size` | `Size` |
| `pub struct Box {} impl Box { pub fn get(self) {} }` | `get` | `Get` |
| `pub struct Box {} impl Box { pub fn Get(self) {} }` | `Get` | `Get~` |
| `pub struct Ring<N const int> {}` | `N` | `N$int` |
| `fn f() { struct Pair {} val p = Pair(); _ = p; }` | `Pair` | `Pair·1` |

- A `pub` name that begins with a small ASCII letter gets a capital one. `main` and `init` do not, and neither do types.
- If a type of the package has that name already, a `_` follows.
- A method declared with a capital letter gets a `~`, so that `Get` and `get` are two methods.
- A constant parameter has its type after a `$`.
- A type declared in a function has a `·` and a number after its name. The first such type that is written into the unit has 1, whichever function it is in.

{{code compiler/lib/unified/export.gl goName}}

{{code compiler/lib/unified/export.gl exportName}}

The importer goes the other way. It makes the capital letters at the start of a function's, a method's or a field's name small, but keeps the last one if a small letter follows it. So `Div` is `div` and `URLPath` is `urlPath`:

{{code compiler/lib/importer/importer.gl glossName}}

If this does not give back the declared name, the package has a `GlossDeclared_`, `GlossDeclaredMember_` or `GlossDeclaredField_` that does.

### Names in tags

The descriptors that a running program has of its types hold the exported names too. A field whose declared name cannot be told from that has a word more in its tag, before what the program wrote there:

{{check carriers-names}}

| Package | In the field's tag |
| --- | --- |
| `pub struct Link { pub URL: string }` | `gloss:"cap"` |
| `pub struct Link { Raw: string }` | `gloss:"private"` |
| `pub struct Link { pub été: string }` | `gloss:"pub"` |

`cap` is for a `pub` field declared with a capital letter, `private` for one with a capital letter that is not `pub`, and `pub` for a `pub` one that begins with neither. [[8.31]] reads them. The tags `gloss:"tuple"`, `gloss:"union"`, `gloss:"variant"`, `gloss:"variants"` and `gloss:"enum"` mark a struct that stands for another type: [[3.2]].

## Names that an exported function gets

An `export fn area` of a file with foreign code gets three variables beside it, `Gloss_slot_area`, `Gloss_cptr_area` and `Gloss_export_area`. The step that takes the foreign code out writes them into the text of the file: [[1.11]]. The linker is told of the first two in a line `gloss_export`, and fills them.

## How to test your own

Give your front end the packages of the tables, and compare the names, the kinds and the values with those of Gloss's. Then compile each package with one compiler, and a program that uses the default, the deprecated name or the extension method with the other.
