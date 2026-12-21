# Gloss for Visual Studio Code

Support for [Gloss](https://github.com/sjwalker189/gloss-v2) in `.gl`
files:

- **Highlighting**, from a TextMate grammar and, more exactly, from the
  language server's semantic tokens.
- **The language server**, `gloss lsp`: errors as you type, hover, go to
  definition, completion (import paths and packages not yet imported
  included), references, rename, signature help, inlay hints, symbols,
  code actions and formatting. A deprecated name is struck through.
- **Format on save** with `gloss fmt`'s formatting, on by default for
  Gloss files.

## Requirements

The `gloss` command on your `PATH` (see the repository's
doc/gloss/first-hour.md), or its path in the `gloss.path` setting.

## Settings

- `gloss.path`: the gloss command (default `gloss`).
- `gloss.root`: `GLOSS_ROOT` for the language server, if the command isn't
  in its own tree's `bin`.
- `gloss.trace.server`: trace the messages to and from the server.

The command **Gloss: Restart Language Server** starts the server again.

## Building the extension

```sh
npm install
npm run check      # the client's syntax, and the grammar against a sample
npm run package    # gloss-<version>.vsix
code --install-extension gloss-0.1.0.vsix
```
