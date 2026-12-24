# std: the standard library

The packages a Gloss program imports as `std.<name>`: `std.fmt`,
`std.json`, `std.http`, `std.crypto.sha256`. They are written in Gloss,
on the prelude, on `sys` for what the operating system does, and on the
runtime's packages (`std.runtime.sync` is the `sync` that `std.sync` is
built on). [The reference](../docs/reference) is generated from them.

- `lib/` is the library. `lib/fmt` is the package `gloss/std/fmt`, which
  programs import as `std.fmt`. The directories named `internal`
  (`lib/internal`, `lib/crypto/internal`) are for the standard library
  and the toolchain only.
- There is no `bin/`.

The project is named `gloss/std`, but its packages do not take their
paths from that name as another project's would: the toolchain knows
where the standard library is (`compiler/lib/internal/importpath`), and
no project lists it in `[dependencies]`.

```sh
cd std
gloss test                  # every package
gloss test ./lib/json       # one
gloss test gloss/std/json   # the same, by its path, from anywhere
```

It may import the prelude (implicitly, as every package does), `std.sys`
and `std.runtime`. It imports nothing of `ui`, `compiler` or `tools`.
Compatibility is promised for what `lib/` exports
([docs/compatibility.md](../docs/compatibility.md)).

## Conformance cases and fuzzing

The parsers and protocols are held to their specifications by cases
written in this tree, from the text of each specification. Nothing was
downloaded: where a well-known suite exists, its categories were
followed and none of its files copied, so the cases are fewer than the
suite's and each says what it is for. Each file's first comment says
the same of itself.

| Cases | Specification | In the manner of |
| --- | --- | --- |
| `lib/json/conformance_gloss_test.gl` | RFC 8259 | JSONTestSuite's accept, reject and implementation-defined categories |
| `lib/toml/conformance_gloss_test.gl` | TOML 1.0.0 | toml-test's valid and invalid documents |
| `lib/regex/conformance_gloss_test.gl` | RE2's syntax | RE2's search tests; patterns that take a backtracking engine exponential time |
| `lib/url/conformance_gloss_test.gl` | RFC 3986 | the WHATWG URL standard's cases where readers disagree |
| `lib/image/png/conformance_gloss_test.gl` | PNG (ISO/IEC 15948) | PngSuite's categories; the images are made by an encoder in the test |
| `lib/time/zone_gloss_test.gl` | RFC 8536 (TZif), POSIX `TZ` | the zone files are made by a writer in the test |
| `lib/http/framing_gloss_test.gl`, `safety_gloss_test.gl` | RFC 9112, RFC 9110, RFC 6455 | the request-smuggling and response-splitting shapes |
| `lib/crypto/tls/matrix_gloss_test.gl` | RFC 8446, RFC 5246 | each version, suite, group and key kind against itself, and records tampered with |
| `lib/crypto/tls/resume_gloss_test.gl` | RFC 8446 sections 4.2.9 to 4.2.11 and 4.6.1 | what is resumed, and the offers, tickets and sessions that must not be |
| `lib/crypto/x509/pathval_gloss_test.gl` | RFC 5280 section 6 | the kinds of path NIST's PKITS has; the chains are made by `lib/internal/testcert` |

The Wycheproof vectors under `lib/crypto/internal/wycheproof` are the
one corpus that is someone else's; its package comment says where it is from.

Every `pub fn fuzzName(f: *testing.F)` of a test file is a fuzz target.
`gloss test` runs a target's seeds, which are the conformance cases
where there are any (the targets add them in code: there is no second
copy on disk to fall behind), and the inputs under the package's
`testdata/fuzz`, each of which once failed. `scripts/check-fuzz.sh`
generates new inputs, for every target, a few seconds each; with
`FUZZTIME=10m` it is a night's work. An input it finds is written to
`testdata/fuzz` and is to be committed with its fix.
