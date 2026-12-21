# The Gloss standard library, v2

The design is the proposal "A standard library shaped by Gloss"
(https://claude.ai/artifact/Qf22DFY2fvsQ3emAYxziwb): Results with
package error enums, Options for absence, lazy Seqs and Streams, one
call for the common case, ambient values from the context, codecs driven
by types, and safe defaults.

## Decisions (2026-11-27)

- **Names.** The new packages take the plain names (`import "os"`). Where
  one replaces a Go-shaped `gloss/std` package (`os`, `io`, `time`,
  `sync`, `log`, `net`), Gloss-native importers (gloss/ui, test/gloss,
  doc/byexample, misc) move to the new API, and the translated compiler
  in `src/cmd/glossc` imports the Go-shaped base layer explicitly
  (`import "golang/os"`) until its idiomatic rewrite.
- **Foundation.** APIs and library logic are written in Gloss. Heavy
  protocol and runtime code (sockets, TLS, HTTP's wire format, the
  regexp engine, crypto primitives, time zones, big integers) is reused
  from the translated base layer through `golang/P` imports, behind the
  Gloss API, to be replaced natively later.
- **Library only.** No compiler changes in this effort. The proposal's
  language features have stand-ins until they are scheduled:

  | Feature | Stand-in |
  |---|---|
  | `extend string` in the prelude | functions in `text`: `text.trim(s)`, `s \|> text.split(",")` |
  | `Template` values | a string plus explicit arguments: `log.info("saved", "id", id)`, `db.query<T>("... $1", id)` |
  | `derive` and attributes | reflection, with struct tags: `` pub name string `json:"display_name"` `` |
  | field defaults | the tag `default:"8080"` (cli, config) |
  | `?` widening into unions | `.mapErr(...)`, or `Err(e)` constructed where the union is expected |

## Status

| Package | State |
|---|---|
| prelude: Option/Result helpers, Seq steps, Set, Stream, Bytes | done (test/gloss/prelude2.gl) |
| text | done |
| fs | done, with the Fs interface (host, memory, fromGo for embed.FS) and polling watch |
| os | done (files in fs, commands in process) |
| io | done (Reader returns Result<Option<int>, Error>; fmt's fprint/fscan and strings.Reader use it; the Go bridge is gone) |
| time | done |
| sync | done: Guarded, Atomic, AtomicInt, Lazy, Limit, scope, mapAll, race, withTimeout; Mutex and WaitGroup gone (golang/sync has them) |
| math, random | done: math.roundTo, clamp, mean, BigInt, Decimal (divWith/roundWith take a Rounding; native, over gloss/std/internal/bignum, which also has modPow, modInverse, gcd and bytes for crypto); random secure by default, seeded via random.withSource |
| process | done |
| log | done: log.info("msg", "name", value, ...); sinks text, json, memory; with/withSink/withLevel |
| test | done: eq, eqOk, eqErr, eqSome, ok, err, some, none, isTrue, contains, panics, snapshot, tempDir, setEnv (functions taking t) |
| regex | done (captures<T> fills a struct from named groups) |
| codec, json, toml, csv | done (reflection; struct tags for names, default:"..." for defaults) |
| url, net, http | done: Router (:name, *rest), typed params/query/json/form, middleware (logRequests, recover, cors, rateLimit, compress, requestIdHeader), static files, SSE, WebSocket (native RFC 6455), Client with retries; testServer |
| cli, config | done: cli clap-style (struct flags, enum subcommands, tags short/env/positional/hidden, help, did-you-mean); config layers defaults, file, env, flags with the source in errors |
| sql | done over the base layer's database/sql (drivers registered by the program; none bundled); typed rows, stream, transaction with retry, migrate |
| crypto, id | done: hashPassword (PBKDF2-SHA256, versioned), seal/open (AES-256-GCM), sign/verify (Ed25519), checksum, mac, token; uuid, uuidV7, ulid, short |

Gates (2026-11-27): `gloss test gloss/...` passes; test/gloss 85 of 85;
doc/byexample check passes; glossc's checker (`-run Std ./check`) 57 of
57 gloss packages; the M2 unit path (misc/gloss/frontend-test.sh) builds
12 of the std packages, the rest failing only on default arguments
across packages (below).

## Where the code differs from the proposal

- Names the language made us change: a package's pub function hides a
  prelude type or a builtin of the same name inside that package
  (`list` hides `List`, `bytes` hides `Bytes`, `int` and `error` are
  builtins), and an enum variant can't share its Go name with a
  function. So: fs's `Op` variants are `Reading`, `Writing`, ...,
  `Kind` is `RegularFile`/`Directory`; `random.bytesOf`; `http.binary`;
  `json.render` and `toml.render` (not `print`); the prelude's `sliding`
  and `streamError` (not `windows` and `failed`, which hid
  `os.System.Windows` and `process.Error.Failed`).
- No functions on types: `time.parseZoned(...)`, not
  `ZonedDateTime.parse`; `crypto.hashPassword`, not
  `crypto.password.hash`.
- Defaults must be constants, so an enum can't be a default:
  `Decimal.divWith`/`roundWith` take a `Rounding`, and `div`/`round` round
  halves to even; `cli.style(s, color)` takes its color.
- Context values are scoped to the function that sets them, so the
  context's clock, random source and logger are set around a function:
  `time.withClock(c, f)`, `random.withSource(s, f)`, `log.withSink(s, f)`,
  `sync.withTimeout(d, f)`. Their `f` returns a value
  (`return void()` for none).
- `sync.Guarded.change(f)` is `with` for an `f` without a result (a
  generic result can't be inferred from a block that returns nothing).
- `Stream.flatMap` takes a slice, like `Seq.flatMap`: `.flatMap(l =>
  text.words(l).collect().slice())`.
- `ParseError` is in the prelude (math can't import text without an
  import cycle in strconv's tests).
- `test` asserts with functions taking `t` (`test.eq(t, got, want)`),
  since methods can't be added to `testing.T`; `test.eqOk`, `eqErr` and
  `eqSome` exist because `Ok(42)` alone can't infer its error type.
- `http.html` takes the page as text (ui/html's renderToString makes it),
  so http doesn't depend on ui.
- `crypto` uses PBKDF2-SHA256 (600,000 rounds) and AES-256-GCM, which the
  base layer has, rather than argon2id and XChaCha20-Poly1305.
- `sql` has no drivers: the tree has neither cgo nor a pure driver.

## Compiler issues found, and fixed (2026-11-27)

1. `val _ = f()` didn't call `f`: the noder took a val of only blanks for a
   constant declaration (noder/writer.gl declaresConsts).
2. glossc's front end didn't declare the `GlossDefault_` constants of the
   packages it compiled, so their default arguments were lost to other
   packages (unified/unit.gl declareDefaults; check records each default's
   value).
3. Default arguments were ignored on a pub function named like a type
   (`client` beside `Client`, Go's `Client_`): types2's lookup now also
   tries the name without the `_`, as the parser named the constants.
4. `(k, vs.map(f))` failed to parse: peek scanned tokens after the first
   with the current token as the previous one, so `map` after `.` stayed a
   keyword (syntax/parser.gl peek).
5. A `return` in a range-over-func loop in an arrow function with an
   inferred result type crashed the compiler: the rewrite assigned to
   result fields the arrow's syntax doesn't have (rangefunc/rewrite.gl
   gives them fields from its signature).
6. glossc: `None` in `case Ok(None):` is the variant, not a name; a type
   switch's `case error:` in a package with `pub fn error` is the type
   (as in v1); a `(v, err)` call switched or matched on is a Result
   (check, unified/pattern.gl).
7. glossc wrote an imported Go method or function by a name rebuilt from
   its Gloss name (`utc` as `Utc`, not `UTC`); imported functions keep
   their Go names now.

test/gloss/frontfixes.gl and arrowrangefunc.gl cover them, under v1 and
glossc's unit path. M2's std gate (misc/gloss/frontend-test.sh) builds 19
of the packages; the rest need glossc features not written yet (an
explicitly instantiated generic method, v.captures<Version>(s), first).

## Not done

- The language features themselves (Template values, derive and
  attributes, `extend` on built-ins, field defaults, `?` widening).
- Moving the translated compiler (src/cmd/glossc) from `golang/os`,
  `golang/io`, ... to the new packages, as part of its idiomatic rewrite.
  (Since done another way: its copy of Go's library is gone, for
  packages of its own in `cmd/glossc/internal`; see base-removal.md,
  stage 8.)
- Native replacements for what the packages take from the base layer
  (TLS, HTTP/1.1 and 2, regexp, crypto primitives, time zones, big
  integers, database/sql).
