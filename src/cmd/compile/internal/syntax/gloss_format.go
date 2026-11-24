// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package syntax

import (
	"bytes"
	"slices"
	"strings"
	"unicode/utf8"
)

// FormatGloss formats the Gloss source src. It reports an error if src
// cannot be parsed.
//
// The formatter keeps all tokens, comments and line breaks; it only
// normalizes white space and aligns struct fields like gofmt: each line is indented with tabs by its bracket
// nesting (one level per line that leaves brackets open, like gofmt;
// case and default clauses at the level of their switch), trailing white
// space is removed, runs of blank lines are collapsed to one, and the file
// ends with a single newline. A binary operator has one space on each
// side (x * 2, xs[i + 1]), wherever it is. Lines inside multi-line raw strings and
// comments are kept as they are.
func FormatGloss(src []byte) ([]byte, error) {
	// Refuse to format what does not parse.
	var first error
	file, _ := Parse(NewFileBase(""), bytes.NewReader(src), func(err error) {
		if first == nil {
			first = err
		}
	}, nil, GlossMode)
	if first != nil {
		return nil, first
	}

	lines := strings.Split(string(src), "\n")
	n := len(lines)
	spaceOperators(file, lines)
	if spaced := strings.Join(lines, "\n"); spaced != string(src) {
		// Positions for aligning fields, in the spaced text.
		file, _ = Parse(NewFileBase(""), strings.NewReader(spaced), func(error) {}, nil, GlossMode)
	}
	if file != nil {
		alignFields(file, lines)
	}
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
	prev := "" // the last line written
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
					switch firstTok[j] {
					case _Case, _Default:
						level--
					case _Rbrace, _Rparen, _Rbrack:
						level++ // the last lines of a block
					}
					break
				}
			}
		}
		if seen[line] && continues(prev) {
			level++ // the line continues an expression the last one broke
		}
		prev = text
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

// spaceOperators puts one space on each side of the binary operators of
// file in lines, its source (a binary operator that ends a line gets no
// space after it).
func spaceOperators(file *File, lines []string) {
	type op struct{ col, len int }
	ops := make(map[int][]op) // by 0-based line
	Inspect(file, func(n Node) bool {
		if o, ok := n.(*Operation); ok && o.Y != nil {
			pos := o.Pos()
			l := int(pos.Line()) - 1
			if l >= 0 && l < len(lines) {
				ops[l] = append(ops[l], op{int(pos.Col()) - 1, len(o.Op.String())})
			}
		}
		return true
	})
	for l, list := range ops {
		// Right to left, so that the columns before an edit stay put.
		slices.SortFunc(list, func(a, b op) int { return b.col - a.col })
		line := lines[l]
		for _, o := range list {
			end := o.col + o.len
			if o.col < 1 || end > len(line) {
				continue
			}
			before := strings.TrimRight(line[:o.col], " \t")
			after := strings.TrimLeft(line[end:], " \t")
			if strings.TrimSpace(before) == "" {
				continue // an operator that starts a line keeps its indentation
			}
			sep := " "
			if after == "" {
				sep = ""
			}
			line = before + " " + line[o.col:end] + sep + after
		}
		lines[l] = line
	}
}

// continues reports whether the line text ends with a binary operator,
// so that the next line continues its expression.
func continues(text string) bool {
	if i := strings.Index(text, "//"); i >= 0 {
		text = strings.TrimSpace(text[:i]) // (a // in a string is rare)
	}
	if strings.HasSuffix(text, "++") || strings.HasSuffix(text, "--") {
		return false
	}
	for _, op := range []string{"||", "&&", "|>", "==", "!=", "<=", ">=", "<", ">", "+", "-", "*", "/", "%", "|", "&", "^", "<<", ">>", "&^"} {
		if strings.HasSuffix(text, " "+op) {
			return true
		}
	}
	return false
}

// alignFields aligns the fields of the struct types of file in lines,
// its source, like gofmt: in a run of consecutive lines that each declare
// fields on their own, the names, types, tags and trailing comments
// start in the same columns. A blank line, a comment line or anything
// else ends a run.
func alignFields(file *File, lines []string) {
	type fieldLine struct {
		prefix string   // the text before the names
		cells  []string // names, type, then a tag and a comment if present
	}
	rows := make(map[int]*fieldLine) // by 0-based line
	broken := make(map[int]bool)     // lines that hold fields but can't align
	Inspect(file, func(n Node) bool {
		st, ok := n.(*StructType)
		if !ok {
			return true
		}
		for i := 0; i < len(st.FieldList); {
			f := st.FieldList[i]
			// The fields sharing f's type: a, b int.
			j := i + 1
			for j < len(st.FieldList) && st.FieldList[j].Type == f.Type {
				j++
			}
			group := st.FieldList[i:j]
			var tag *BasicLit
			if j-1 < len(st.TagList) {
				tag = st.TagList[j-1]
			}
			i = j
			l := int(f.Pos().Line()) - 1
			if f.Name == nil || l < 0 || l >= len(lines) {
				continue
			}
			if rows[l] != nil || broken[l] {
				// more than one declaration on the line
				delete(rows, l)
				broken[l] = true
				continue
			}
			tpos := StartPos(f.Type)
			if int(tpos.Line())-1 != l || int(EndPos(f.Type).Line())-1 != l || tag != nil && int(tag.Pos().Line())-1 != l {
				broken[l] = true
				continue
			}
			for _, g := range group {
				if g.Name == nil || int(g.Name.Pos().Line())-1 != l {
					broken[l] = true
				}
			}
			if broken[l] {
				continue
			}
			line := lines[l]
			nameCol, typeCol := int(f.Name.Pos().Col())-1, int(tpos.Col())-1
			if nameCol < 0 || typeCol > len(line) || nameCol > typeCol {
				broken[l] = true
				continue
			}
			row := &fieldLine{prefix: line[:nameCol]}
			row.cells = append(row.cells, strings.TrimRight(line[nameCol:typeCol], " \t"))
			rest := line[typeCol:]
			if tag != nil {
				tagCol := int(tag.Pos().Col()) - 1
				if tagCol < typeCol || tagCol+len(tag.Value) > len(line) {
					broken[l] = true
					continue
				}
				row.cells = append(row.cells, strings.TrimRight(line[typeCol:tagCol], " \t"), tag.Value)
				rest = line[tagCol+len(tag.Value):]
			} else if k := commentStart(rest); k >= 0 {
				row.cells = append(row.cells, strings.TrimRight(rest[:k], " \t"))
				rest = rest[k:]
			} else {
				row.cells = append(row.cells, strings.TrimRight(rest, " \t"))
				rest = ""
			}
			rest = strings.TrimSpace(rest)
			if rest != "" {
				if !strings.HasPrefix(rest, "//") && !strings.HasPrefix(rest, "/*") {
					broken[l] = true
					continue
				}
				row.cells = append(row.cells, rest)
			}
			rows[l] = row
		}
		return true
	})

	// Align each column over the runs of consecutive lines in which a
	// cell follows it, as gofmt's tabwriter does.
	for l := range rows {
		if rows[l-1] != nil {
			continue // not the first line of a run
		}
		var run []*fieldLine
		for k := l; rows[k] != nil; k++ {
			run = append(run, rows[k])
		}
		widths := make([][]int, len(run)) // padded width of each cell
		for i, r := range run {
			widths[i] = make([]int, len(r.cells))
		}
		for c := 0; ; c++ {
			any := false
			for i := 0; i < len(run); {
				if len(run[i].cells) <= c+1 {
					i++
					continue
				}
				any = true
				j, w := i, 0
				for ; j < len(run) && len(run[j].cells) > c+1; j++ {
					w = max(w, utf8.RuneCountInString(run[j].cells[c]))
				}
				for k := i; k < j; k++ {
					widths[k][c] = w
				}
				i = j
			}
			if !any {
				break
			}
		}
		for i, r := range run {
			var b strings.Builder
			b.WriteString(r.prefix)
			for c, cell := range r.cells {
				b.WriteString(cell)
				if c < len(r.cells)-1 {
					b.WriteString(strings.Repeat(" ", widths[i][c]-utf8.RuneCountInString(cell)+1))
				}
			}
			lines[l+i] = b.String()
		}
	}
}

// commentStart returns the index of the comment ending the text of a
// field's type, or -1. (A type holds no strings: tags are separate.)
func commentStart(s string) int {
	i := strings.Index(s, "//")
	if j := strings.Index(s, "/*"); j >= 0 && (i < 0 || j < i) {
		i = j
	}
	return i
}

// GlossTokens returns the tokens of the Gloss source src, as text, with
// its comments: for tools that compare sources token by token, as a
// check of the formatter does. Semicolons inserted at line ends are
// left out.
func GlossTokens(src string) []string {
	var list []string
	var s scanner
	s.init(strings.NewReader(src), func(line, col uint, msg string) {
		if strings.HasPrefix(msg, "//") || strings.HasPrefix(msg, "/*") {
			list = append(list, msg)
		}
	}, comments|glossTokens)
	for {
		s.next()
		switch {
		case s.tok == _EOF:
			return list
		case s.tok == _Semi && s.lit != "semicolon":
			// an inserted semicolon
		case s.tok == _Name || s.tok == _Literal:
			list = append(list, s.lit)
		case s.tok == _Operator || s.tok == _AssignOp || s.tok == _IncOp:
			list = append(list, s.tok.String()+s.op.String())
		default:
			list = append(list, s.tok.String())
		}
	}
}
