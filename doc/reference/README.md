# Gloss standard library reference

The API reference for `gloss/std` (`src/gloss/std`), the packages the
Gloss 1.0 compatibility promise covers: a companion to
[Gloss by Example](../byexample). The generated static site is in
`site/` (open `site/index.html`).

- `gen/` is the generator, written in Gloss. It runs
  `gloss tool glosstool doc -json` over `src/gloss/std/...` of the tree
  ($GLOSSROOT, $GOROOT, or `gloss env GLOSSROOT`) and renders an index of
  the packages, grouped by area, and a page per package. Packages under
  an `internal` directory are left out.
- A package page has the package's doc comment, an index of its `pub`
  declarations, then each declaration as written in the source (default
  arguments, generics, Result and Option types as they are; structs,
  enums and interfaces with only their pub members) and its doc comment.
  Methods follow their type.
- Doc comments are rendered as paragraphs; lines indented with a tab are
  code, lines starting with `- ` a list, `` `x` `` is code, and `[name]`,
  `[Type.method]` or `[pkg.Name]` links to that declaration.
- Names without a doc comment are marked "no doc"; the index's footer and
  each page count them.
- `site/site.css` is Gloss by Example's stylesheet
  (`../byexample/site/site.css`, read when the site is generated) and
  what the reference adds, so the two sites look alike.

With the Gloss toolchain on your `PATH`:

```sh
cd doc/reference
gloss run ./gen                           # regenerate site/
gloss run ./gen -check                    # report names, undocumented names
                                          # and [links] that name nothing
gloss run ./gen -byexample URL            # link to Gloss by Example at URL
```

The two sites are published separately and each is self-contained, with
relative links between its own pages. They link to each other at
`../byexample/index.html` and `../reference/index.html`, which works in a
checkout; `-byexample` here and `-reference` in `doc/byexample/gen` set
where the other one is published.

`glosstool doc` (`src/cmd/glossc/glosstool/doc`) is the data source; run
`gloss tool glosstool doc dir...` for a text listing of a package, or
with `-json` for what the generator reads.
