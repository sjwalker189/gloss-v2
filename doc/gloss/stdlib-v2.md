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
| io | done (Reader returns Result<Option<int>, Error>; fromGoReader/toGoWriter bridge the base layer) |
| time | done |
| sync | done: Guarded, Atomic, AtomicInt, Lazy, Limit, scope, mapAll, race, withTimeout; Mutex and WaitGroup gone (golang/sync has them) |
| math, random | done: math.roundTo, clamp, mean, BigInt, Decimal (divWith/roundWith take a Rounding); random secure by default, seeded via random.withSource |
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
  so http doesn't depend on ui; `http.clientFor` and `http.newRequest`
  (default arguments are lost on a function named like a type, below).
- `crypto` uses PBKDF2-SHA256 (600,000 rounds) and AES-256-GCM, which the
  base layer has, rather than argon2id and XChaCha20-Poly1305.
- `sql` has no drivers: the tree has neither cgo nor a pure driver.

## Compiler issues found (not fixed: library-only scope)

1. `val _ = f()` doesn't call `f` (`_ = f()` does).
2. glossc's front end (M2 unit path) doesn't take default arguments of
   functions from other packages: `text.toInt(s)` from another package is
   "not enough arguments". This is what keeps most of std off the M2 gate.
3. Default arguments are ignored (the call needs every argument) on a
   pub function whose name equals a type's but for case (`client` beside
   `Client`, `request` beside `Request`, `event` beside `Event`).
4. A call of a qualified enum variant whose argument is a method call
   named `map`, such as `codec.Value.Array(vs.map(...))`, fails to parse
   ("unexpected keyword map"); a local variable avoids it.
5. A method of a generic struct with a parameter of type `fn(T) Seq<U>`
   (`Stream.flatMap`) crashes the compiler (writer.assignStmt, index out of
   range) when the prelude is built.
6. glossc's checker: `None` in a `case Ok(None):` pattern is read as a
   name, so `return None` in that case has the wrong type; a type switch
   `case error:` before a case listing several types doesn't narrow; and a
   `(v, err)` call from the base layer used as a Result in a `match` isn't
   converted.
7. A named map type's zero value is nil: `Map<K, V>()` and
   `gourl.Values()` are nil maps that panic on assignment (use `make`).
   Not a bug, but an easy trap.

## Not done

- The language features themselves (Template values, derive and
  attributes, `extend` on built-ins, field defaults, `?` widening).
- Moving the translated compiler (src/cmd/glossc) from `golang/os`,
  `golang/io`, ... to the new packages, as part of its idiomatic rewrite.
- Native replacements for what the packages take from the base layer
  (TLS, HTTP/1.1 and 2, regexp, crypto primitives, time zones, big
  integers, database/sql).
