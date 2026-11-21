// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package syntax

import (
	"bytes"
	"strings"
)

// FormatGloss formats the Gloss source src. It reports an error if src
// cannot be parsed.
//
// The formatter keeps all tokens, comments and line breaks; it only
// normalizes white space: each line is indented with tabs by its bracket
// nesting (one level per line that leaves brackets open, like gofmt;
// case and default clauses at the level of their switch), trailing white
// space is removed, runs of blank lines are collapsed to one, and the file
// ends with a single newline. Lines inside multi-line raw strings and
// comments are kept as they are.
func FormatGloss(src []byte) ([]byte, error) {
	// Refuse to format what does not parse.
	var first error
	Parse(NewFileBase(""), bytes.NewReader(src), func(err error) {
		if first == nil {
			first = err
		}
	}, nil, GlossMode)
	if first != nil {
		return nil, first
	}

	lines := strings.Split(string(src), "\n")
	n := len(lines)
	verbatim := make([]bool, n+2) // lines inside multi-line tokens (1-based)
	indent := make([]int, n+2)    // indentation of each line (1-based)
	firstTok := make([]token, n+2)
	seen := make([]bool, n+2)

	type open struct {
		tok  token
		line uint
	}
	var stack []open
	// levels returns the number of distinct lines among the open brackets.
	levels := func() int {
		k := 0
		var last uint
		for i, o := range stack {
			if i == 0 || o.line != last {
				k++
			}
			last = o.line
		}
		return k
	}

	markVerbatim := func(line uint, text string) {
		for i := uint(1); i <= uint(strings.Count(text, "\n")); i++ {
			if int(line+i) < len(verbatim) {
				verbatim[line+i] = true
			}
		}
	}

	var tmplStart []uint // first lines of the template literals being scanned
	leading := false     // the current line starts with closing brackets
	var leadLine uint
	var s scanner
	s.init(bytes.NewReader(src), func(line, col uint, msg string) {
		if strings.HasPrefix(msg, "/*") {
			markVerbatim(line, msg)
		}
	}, comments|glossTokens)
	for {
		s.next()
		if s.tok == _EOF {
			break
		}
		line := s.line
		if line != leadLine {
			leadLine = line
			leading = false
		}
		if s.tok == _Literal && s.kind == StringLit && strings.HasPrefix(s.lit, "`") {
			markVerbatim(line, s.lit)
		}
		// A template literal is kept as written from its second line
		// to its end, including its ${ } expressions.
		if s.tok == _Literal && s.kind == TemplateHeadLit {
			tmplStart = append(tmplStart, line)
		}
		if s.tok == _Literal && s.kind == TemplateTailLit && len(tmplStart) > 0 {
			start := tmplStart[len(tmplStart)-1]
			tmplStart = tmplStart[:len(tmplStart)-1]
			end := line + uint(strings.Count(s.lit, "\n"))
			for l := start + 1; l <= end && int(l) < len(verbatim); l++ {
				verbatim[l] = true
			}
		}
		closer := s.tok == _Rparen || s.tok == _Rbrack || s.tok == _Rbrace
		if int(line) < len(seen) && !seen[line] && s.tok != _Semi {
			seen[line] = true
			firstTok[line] = s.tok
			leading = closer
			indent[line] = levels()
		}
		if leading && line == leadLine && closer {
			// The closing brackets starting a line are indented like
			// the line that opened them.
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
			indent[line] = levels()
			continue
		}
		if line != leadLine || !closer {
			leading = false
		}
		switch s.tok {
		case _Lparen, _Lbrack, _Lbrace:
			stack = append(stack, open{s.tok, line})
		case _Rparen, _Rbrack, _Rbrace:
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
		}
	}

	var out bytes.Buffer
	blank := 0
	for i, l := range lines {
		line := i + 1
		if verbatim[line] {
			out.WriteString(l)
			out.WriteByte('\n')
			blank = 0
			continue
		}
		text := strings.TrimRight(strings.TrimLeft(l, " \t"), " \t\r")
		if text == "" {
			blank++
			continue
		}
		if blank > 0 && out.Len() > 0 {
			out.WriteByte('\n')
		}
		blank = 0
		level := indent[line]
		if seen[line] && (firstTok[line] == _Case || firstTok[line] == _Default || isLabelLine(text)) && level > 0 {
			level--
		}
		if !seen[line] {
			// a comment-only line: indent like the next code line
			for j := line + 1; j < len(seen); j++ {
				if seen[j] {
					level = indent[j]
					if firstTok[j] == _Case || firstTok[j] == _Default {
						level--
					}
					break
				}
			}
		}
		out.WriteString(strings.Repeat("\t", max(level, 0)))
		out.WriteString(text)
		out.WriteByte('\n')
	}
	return out.Bytes(), nil
}

// isLabelLine reports whether text (a trimmed line) is a statement label,
// alone or labeling a for, switch or select statement. Like gofmt, the
// formatter outdents labels by one level.
func isLabelLine(text string) bool {
	i := 0
	for i < len(text) && (text[i] == '_' || 'a' <= text[i] && text[i] <= 'z' || 'A' <= text[i] && text[i] <= 'Z' || i > 0 && '0' <= text[i] && text[i] <= '9') {
		i++
	}
	if i == 0 || i >= len(text) || text[i] != ':' || strings.HasPrefix(text[i:], ":=") {
		return false
	}
	rest := strings.TrimSpace(text[i+1:])
	switch {
	case rest == "", strings.HasPrefix(rest, "//"):
		return true
	case strings.HasPrefix(rest, "for "), strings.HasPrefix(rest, "for{"), rest == "for",
		strings.HasPrefix(rest, "switch "), strings.HasPrefix(rest, "switch{"),
		strings.HasPrefix(rest, "select "), strings.HasPrefix(rest, "select{"):
		return true
	}
	return false
}
