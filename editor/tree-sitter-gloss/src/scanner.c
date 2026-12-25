// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The external scanner of tree-sitter-gloss: the keywords val, unsafe and
// loop, |> at the start of a line, the line breaks before lines that
// continue an expression, and the text of a template. unsafe and loop are
// keywords only before {.
//
// val is contextual in Gloss, as in the compiler's parser: it declares
// only when a name follows it (val x = v, val Some(x) = v), a space and
// then . ( or [ (val .Circle(r) = s, val (a, b) = t), or a literal (if val
// 0 = n). Otherwise, as in
// val = 1, val.f(), val, ok = m[k] and for val in xs, it is a name.

#include "tree_sitter/parser.h"

#include <stdbool.h>

enum TokenType { VAL, PIPE_NEWLINE, UNSAFE, LINE_CONTINUE, LOOP, TEMPLATE_TEXT };

void *tree_sitter_gloss_external_scanner_create(void) { return NULL; }
void tree_sitter_gloss_external_scanner_destroy(void *payload) {}
unsigned tree_sitter_gloss_external_scanner_serialize(void *payload, char *buffer) { return 0; }
void tree_sitter_gloss_external_scanner_deserialize(void *payload, const char *buffer, unsigned length) {}

static bool is_ident(int32_t c, bool start) {
  return c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c >= 0x80 ||
         (!start && c >= '0' && c <= '9');
}

// scan_pipe_newline scans a |> that starts a line, with the newline
// before it and any blank or // comment lines between: a pipeline
// continued on the next lines, as the compiler's scanner reads it, where a
// newline would otherwise end the statement.
static bool scan_pipe_newline(TSLexer *lexer) {
  while (lexer->lookahead == ' ' || lexer->lookahead == '\t' || lexer->lookahead == '\r') {
    lexer->advance(lexer, true);
  }
  if (lexer->lookahead != '\n') {
    return false;
  }
  for (;;) {
    while (lexer->lookahead == ' ' || lexer->lookahead == '\t' || lexer->lookahead == '\r' || lexer->lookahead == '\n') {
      lexer->advance(lexer, false);
    }
    if (lexer->lookahead != '/') {
      break;
    }
    lexer->advance(lexer, false);
    if (lexer->lookahead != '/') {
      return false;
    }
    while (lexer->lookahead != '\n' && !lexer->eof(lexer)) {
      lexer->advance(lexer, false);
    }
  }
  if (lexer->lookahead != '|') {
    return false;
  }
  lexer->advance(lexer, false);
  if (lexer->lookahead != '>') {
    return false;
  }
  lexer->advance(lexer, false);
  lexer->mark_end(lexer);
  lexer->result_symbol = PIPE_NEWLINE;
  return true;
}

// scan_line_continue scans a line break (with the blank lines after it)
// before a line that starts with . (not .. or .5), &&, || or ??: the
// expression goes on, as a file of `;`s reads it, and the line break is
// white space. A |> that starts the line is a pipeline's (PIPE_NEWLINE).
static bool scan_line_continue(TSLexer *lexer, const bool *valid_symbols) {
  while (lexer->lookahead == ' ' || lexer->lookahead == '\t' || lexer->lookahead == '\r') {
    lexer->advance(lexer, true);
  }
  if (lexer->lookahead != '\n') {
    return false;
  }
  // The line break, and blank and // comment lines.
  for (;;) {
    while (lexer->lookahead == ' ' || lexer->lookahead == '\t' || lexer->lookahead == '\r' || lexer->lookahead == '\n') {
      lexer->advance(lexer, false);
    }
    if (lexer->lookahead != '/') {
      break;
    }
    lexer->mark_end(lexer);
    lexer->advance(lexer, false);
    if (lexer->lookahead != '/') {
      return false;
    }
    while (lexer->lookahead != '\n' && !lexer->eof(lexer)) {
      lexer->advance(lexer, false);
    }
  }
  lexer->mark_end(lexer);
  int32_t c = lexer->lookahead;
  if (c == '.') {
    lexer->advance(lexer, false);
    if (lexer->lookahead == '.' || (lexer->lookahead >= '0' && lexer->lookahead <= '9')) {
      return false;
    }
  } else if (c == '&' || c == '?') {
    lexer->advance(lexer, false);
    if (lexer->lookahead != c) {
      return false;
    }
  } else if (c == '|') {
    lexer->advance(lexer, false);
    if (lexer->lookahead == '>' && valid_symbols[PIPE_NEWLINE]) {
      lexer->advance(lexer, false);
      lexer->mark_end(lexer);
      lexer->result_symbol = PIPE_NEWLINE;
      return true;
    }
    if (lexer->lookahead != '|') {
      return false;
    }
  } else {
    return false;
  }
  lexer->result_symbol = LINE_CONTINUE;
  return true;
}

// scan_template_text scans the text of a template up to its ` or to a ${.
// As in the compiler, a \ escapes only a $.
static bool scan_template_text(TSLexer *lexer) {
  bool any = false;
  while (!lexer->eof(lexer) && lexer->lookahead != '`') {
    if (lexer->lookahead == '$') {
      lexer->mark_end(lexer);
      lexer->advance(lexer, false);
      if (lexer->lookahead == '{') {
        break;
      }
    } else if (lexer->lookahead == '\\') {
      lexer->advance(lexer, false);
      if (lexer->lookahead == '$') {
        lexer->advance(lexer, false);
      }
    } else {
      lexer->advance(lexer, false);
    }
    any = true;
    lexer->mark_end(lexer);
  }
  lexer->result_symbol = TEMPLATE_TEXT;
  return any;
}

bool tree_sitter_gloss_external_scanner_scan(void *payload, TSLexer *lexer, const bool *valid_symbols) {
  // (All valid: error recovery.)
  bool recovering = valid_symbols[VAL] && valid_symbols[UNSAFE] && valid_symbols[PIPE_NEWLINE] && valid_symbols[LINE_CONTINUE];
  if (valid_symbols[TEMPLATE_TEXT] && !recovering) {
    return scan_template_text(lexer);
  }
  // (Where an expression may start, a line break is white space as it
  // is: loop, a keyword only there and before {, is looked for instead.)
  if (valid_symbols[LINE_CONTINUE] && !valid_symbols[VAL] && !valid_symbols[UNSAFE] && !valid_symbols[LOOP] && !recovering) {
    return scan_line_continue(lexer, valid_symbols);
  }
  if (valid_symbols[PIPE_NEWLINE] && !valid_symbols[VAL] && scan_pipe_newline(lexer)) {
    return true;
  }
  if (!valid_symbols[VAL] && !valid_symbols[UNSAFE] && !valid_symbols[LOOP]) {
    return false;
  }
  while (lexer->lookahead == ' ' || lexer->lookahead == '\t' || lexer->lookahead == '\r' || lexer->lookahead == '\n') {
    lexer->advance(lexer, true);
  }
  if ((valid_symbols[UNSAFE] && lexer->lookahead == 'u') || (valid_symbols[LOOP] && lexer->lookahead == 'l')) {
    const bool loop = lexer->lookahead == 'l';
    const char *uk = loop ? "loop" : "unsafe";
    for (int i = 0; uk[i]; i++) {
      if (lexer->lookahead != uk[i]) {
        return false;
      }
      lexer->advance(lexer, false);
    }
    if (is_ident(lexer->lookahead, false)) {
      return false;
    }
    lexer->mark_end(lexer);
    while (lexer->lookahead == ' ' || lexer->lookahead == '\t') {
      lexer->advance(lexer, false);
    }
    if (lexer->lookahead != '{') {
      return false;
    }
    lexer->result_symbol = loop ? LOOP : UNSAFE;
    return true;
  }
  if (!valid_symbols[VAL]) {
    return false;
  }
  const char *kw = "val";
  for (int i = 0; kw[i]; i++) {
    if (lexer->lookahead != kw[i]) {
      return false;
    }
    lexer->advance(lexer, false);
  }
  if (is_ident(lexer->lookahead, false)) {
    return false; // a longer name: value, vals
  }
  lexer->mark_end(lexer);
  bool space = false;
  while (lexer->lookahead == ' ' || lexer->lookahead == '\t') {
    lexer->advance(lexer, false);
    space = true;
  }
  int32_t c = lexer->lookahead;
  if (is_ident(c, true)) {
    // The name after val; in is the loop of for val in xs.
    char word[3] = {0};
    int n = 0;
    while (is_ident(lexer->lookahead, false)) {
      if (n < 3) {
        word[n] = (char)lexer->lookahead;
      }
      n++;
      lexer->advance(lexer, false);
    }
    if (n == 2 && word[0] == 'i' && word[1] == 'n') {
      // for val in xs, unless in is declared: val in = v, val in, x = t
      while (lexer->lookahead == ' ' || lexer->lookahead == '\t') {
        lexer->advance(lexer, false);
      }
      if (lexer->lookahead == ',') {
        lexer->result_symbol = VAL;
        return true;
      }
      if (lexer->lookahead != '=') {
        return false;
      }
      lexer->advance(lexer, false);
      if (lexer->lookahead == '=') {
        return false; // val in == x
      }
    }
    lexer->result_symbol = VAL;
    return true;
  }
  if (space && (c == '.' || c == '(' || c == '[')) {
    lexer->result_symbol = VAL;
    return true;
  }
  // A pattern that is a literal: if val 0 | 1 = n, if val "a" = s.
  if ((c >= '0' && c <= '9') || c == '"' || c == '\'' || c == '`') {
    lexer->result_symbol = VAL;
    return true;
  }
  if (c == '-') {
    // if val -1 = n; val - 1 is a subtraction.
    lexer->advance(lexer, false);
    while (lexer->lookahead == ' ' || lexer->lookahead == '\t') {
      lexer->advance(lexer, false);
    }
    if (lexer->lookahead < '0' || lexer->lookahead > '9') {
      return false;
    }
    while (is_ident(lexer->lookahead, false) || lexer->lookahead == '.') {
      lexer->advance(lexer, false);
    }
    while (lexer->lookahead == ' ' || lexer->lookahead == '\t') {
      lexer->advance(lexer, false);
    }
    if (lexer->lookahead != '=') {
      return false;
    }
    lexer->advance(lexer, false);
    if (lexer->lookahead == '=') {
      return false; // val - 1 == x
    }
    lexer->result_symbol = VAL;
    return true;
  }
  return false;
}
