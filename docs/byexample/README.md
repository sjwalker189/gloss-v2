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
  example is run with `gloss run`.
- `gen/` is the generator, written in Gloss.
- A prose paragraph starting with `Planned:` describes a designed change
  that isn't built yet, and is shown as a note.
- An example with a `future.txt` file shows a planned feature. It is not
  run: `future.txt` holds its expected output, and its `.gl` files start
  with `#build ignore` so today's toolchain skips them. The index
  tags these pages "Planned".

With the Gloss toolchain on your `PATH`:

```sh
cd docs/byexample
gloss run ./gen                 # run every example and regenerate site/
gloss run ./gen -check          # run the examples; fail if site/ is not what they give
gloss run ./gen -run            # only run the examples (off macOS: a page may show its system)
gloss run ./gen -only enums     # rebuild some pages
```

The index links to the standard library reference (`docs/reference`), at
`../reference/index.html` unless `-reference URL` says where it is
published.
