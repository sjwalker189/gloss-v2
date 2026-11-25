// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// This file implements (error and trace) message formatting support.

package types2

import (
	"bytes"
	"cmd/compile/internal/syntax"
	"fmt"
	"strconv"
	"strings"
)

func sprintf(qf Qualifier, tpSubscripts bool, format string, args ...any) string {
	for i, arg := range args {
		switch a := arg.(type) {
		case nil:
			arg = "<nil>"
		case operand:
			panic("got operand instead of *operand")
		case *operand:
			arg = operandString(a, qf)
		case []*operand:
			var buf strings.Builder
			buf.WriteByte('[')
			for i, x := range a {
				if i > 0 {
					buf.WriteString(", ")
				}
				buf.WriteString(operandString(x, qf))
			}
			buf.WriteByte(']')
			arg = buf.String()
		case syntax.Pos:
			arg = a.String()
		case syntax.Expr:
			arg = ExprString(a)
		case []syntax.Expr:
			var buf strings.Builder
			buf.WriteByte('[')
			for i, x := range a {
				if i > 0 {
					buf.WriteString(", ")
				}
				buf.WriteString(ExprString(x))
			}
			buf.WriteByte(']')
			arg = buf.String()
		case Object:
			arg = ObjectString(a, qf)
		case Type:
			var buf bytes.Buffer
			w := newTypeWriter(&buf, qf)
			w.tpSubscripts = tpSubscripts
			w.typ(a)
			arg = buf.String()
		case []Type:
			var buf bytes.Buffer
			w := newTypeWriter(&buf, qf)
			w.tpSubscripts = tpSubscripts
			buf.WriteByte('[')
			for i, x := range a {
				if i > 0 {
					buf.WriteString(", ")
				}
				w.typ(x)
			}
			buf.WriteByte(']')
			arg = buf.String()
		case []*TypeParam:
			var buf bytes.Buffer
			w := newTypeWriter(&buf, qf)
			w.tpSubscripts = tpSubscripts
			buf.WriteByte('[')
			for i, x := range a {
				if i > 0 {
					buf.WriteString(", ")
				}
				w.typ(x)
			}
			buf.WriteByte(']')
			arg = buf.String()
		}
		args[i] = arg
	}
	return fmt.Sprintf(format, args...)
}

// check may be nil.
func (check *Checker) sprintf(format string, args ...any) string {
	var qf Qualifier
	if check != nil {
		qf = check.qualifier
		if len(check.written) > 0 || len(check.chainVars) > 0 {
			defer check.showWritten(args)()
		}
	}
	return sprintf(qf, false, format, args...)
}

// showWritten gives the names in the expressions among args that the
// checker capitalized to find Go's functions and methods (fmt.println is
// fmt.Println) their written values, for a message, and returns a
// function restoring them.
func (check *Checker) showWritten(args []any) func() {
	type swap struct {
		n    *syntax.Name
		orig string
	}
	var swaps []swap
	var visit func(e syntax.Expr)
	visit = func(e syntax.Expr) {
		if e == nil {
			return
		}
		syntax.Inspect(e, func(n syntax.Node) bool {
			if name, ok := n.(*syntax.Name); ok {
				if w, ok := check.written[name]; ok && w != name.Value {
					swaps = append(swaps, swap{name, name.Value})
					name.Value = w
				}
				if c, ok := check.chainVars[name]; ok && name.Value == "?" {
					// The value of x in x?.f stands for x?, so that
					// ?.f is shown as x?.f.
					visit(c.X)
					swaps = append(swaps, swap{name, name.Value})
					name.Value = ExprString(c.X) + "?"
				}
			}
			return true
		})
	}
	for _, a := range args {
		switch a := a.(type) {
		case syntax.Expr:
			visit(a)
		case []syntax.Expr:
			for _, e := range a {
				visit(e)
			}
		case *operand:
			if a != nil {
				visit(a.expr)
			}
		case []*operand:
			for _, x := range a {
				if x != nil {
					visit(x.expr)
				}
			}
		}
	}
	return func() {
		for _, s := range swaps {
			s.n.Value = s.orig
		}
	}
}

// rename gives the Gloss name n, as written, the name value (fmt.println
// is fmt.Println), remembering the written one for messages.
func (check *Checker) rename(n *syntax.Name, value string) {
	if n.Value == value {
		return
	}
	if check.written == nil {
		check.written = make(map[*syntax.Name]string)
	}
	if _, ok := check.written[n]; !ok {
		check.written[n] = n.Value
	}
	n.Value = value
}

func (check *Checker) trace(pos syntax.Pos, format string, args ...any) {
	// Use the width of line and pos values to align the ":" by adding padding before it.
	// Cap padding at 5: 3 digits for the line, 2 digits for the column number, which is
	// ok for most cases.
	w := ndigits(pos.Line()) + ndigits(pos.Col())
	pad := "     "[:max(5-w, 0)]
	fmt.Printf("%s%s:  %s%s\n",
		pos,
		pad,
		strings.Repeat(".  ", check.indent),
		sprintf(check.qualifier, true, format, args...),
	)
}

// ndigits returns the number of decimal digits in x.
// For x > 100, the result is always 3.
func ndigits(x uint) int {
	switch {
	case x < 10:
		return 1
	case x < 100:
		return 2
	default:
		return 3
	}
}

// dump is only needed for debugging
func (check *Checker) dump(format string, args ...any) {
	fmt.Println(sprintf(check.qualifier, true, format, args...))
}

func (check *Checker) qualifier(pkg *Package) string {
	// Qualify the package unless it's the package being type-checked.
	// Gloss: or the prelude, whose names are visible everywhere.
	if pkg != check.pkg && (check.prelude == nil || pkg != check.prelude) {
		if check.pkgPathMap == nil {
			check.pkgPathMap = make(map[string]map[string]bool)
			check.seenPkgMap = make(map[*Package]bool)
			check.markImports(check.pkg)
		}
		// If the same package name was used by multiple packages, display the full path.
		if len(check.pkgPathMap[pkg.name]) > 1 {
			if check.gloss() {
				// Gloss: a standard package P is gloss/std/P, which
				// shadows Go's P, imported as golang/P.
				if strings.HasPrefix(pkg.path, "gloss/std/") {
					return pkg.name
				}
				if check.pkgPathMap[pkg.name]["gloss/std/"+pkg.path] {
					return "golang/" + pkg.path
				}
			}
			return strconv.Quote(pkg.path)
		}
		return pkg.name
	}
	return ""
}

// markImports recursively walks pkg and its imports, to record unique import
// paths in pkgPathMap.
func (check *Checker) markImports(pkg *Package) {
	if check.seenPkgMap[pkg] {
		return
	}
	check.seenPkgMap[pkg] = true

	forName, ok := check.pkgPathMap[pkg.name]
	if !ok {
		forName = make(map[string]bool)
		check.pkgPathMap[pkg.name] = forName
	}
	forName[pkg.path] = true

	for _, imp := range pkg.imports {
		check.markImports(imp)
	}
}

// stripAnnotations removes internal (type) annotations from s.
func stripAnnotations(s string) string {
	var buf strings.Builder
	for _, r := range s {
		// strip #'s and subscript digits
		if r < '₀' || '₀'+10 <= r { // '₀' == U+2080
			buf.WriteRune(r)
		}
	}
	if buf.Len() < len(s) {
		return buf.String()
	}
	return s
}
