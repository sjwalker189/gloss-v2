# Gloss by Example

A hands-on introduction to Gloss with annotated, runnable example
programs, in the style of [Go by Example](https://gobyexample.com).
The generated static site is in `site/` (open `site/index.html`).

- `examples.txt` lists the examples by section (`# Section`, then one
  title per line, optionally `Title | slug`).
- `examples/<slug>/<slug>.gl` is each example's program. Whole-line
  comments become the prose shown beside the code. Other `.gl` files in
  the directory (tests, a `bad/` package showing a compiler error,
  `testdata/`) are shown too.
- `examples/<slug>/run.sh`, if present, lists the commands whose output
  is shown: `$ cmd` must succeed, `! cmd` must fail. Without it, the
  example is run with `gloss run .`.
- `gen/` is the generator, written in Gloss.

With the Gloss toolchain on your `PATH`:

```sh
cd doc/byexample
gloss run ./gen                 # run every example and regenerate site/
gloss run ./gen -check          # only run the examples
gloss run ./gen -only enums     # rebuild some pages
```
