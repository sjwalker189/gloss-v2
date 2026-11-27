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
| fs | done |
| os | done (files in fs, commands in process) |
| io | done (Reader returns Result<Option<int>, Error>; fromGoReader/toGoWriter bridge the base layer) |
| time | done |
| sync | done: Guarded, Atomic, AtomicInt, Lazy, Limit, scope, mapAll, race, withTimeout; Mutex and WaitGroup gone (golang/sync has them) |
| math, random | done: math.roundTo, clamp, mean, BigInt, Decimal (divWith/roundWith take a Rounding); random secure by default, seeded via random.withSource |
| process | done |
| log | done: log.info("msg", "name", value, ...); sinks text, json, memory; with/withSink/withLevel |
| test | first version: eq, eqOk, eqErr, eqSome, ok, err, some, none, isTrue, contains, panics |
| regex | done (captures<T> fills a struct from named groups) |
| codec, json, toml, csv | done (reflection; struct tags for names, default:"..." for defaults) |
| url, net, http | done: Router (:name, *rest), typed params/query/json/form, middleware (logRequests, recover, cors, rateLimit, compress, requestIdHeader), static files, SSE, WebSocket (native RFC 6455), Client with retries; testServer |
| cli, config | done: cli clap-style (struct flags, enum subcommands, tags short/env/positional/hidden, help, did-you-mean); config layers defaults, file, env, flags with the source in errors |
| sql | done over the base layer's database/sql (drivers registered by the program; none bundled); typed rows, stream, transaction with retry, migrate |
| crypto, id | done: hashPassword (PBKDF2-SHA256, versioned), seal/open (AES-256-GCM), sign/verify (Ed25519), checksum, mac, token; uuid, uuidV7, ulid, short |
