// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// This file implements type checking of Gloss pattern switches:
//
//	switch shape {
//	case .Circle{r}:             // r is bound to the payload's field r
//	case .Rect{w, h} if w == h:  // a guard
//	case .Rect{w: 0}, .Empty:    // several patterns; 0 is compared
//	case .Rect{w, h}:
//	}
//
// A switch on a value of an enum or tuple type is a pattern switch. Its
// cases are patterns:
//
//	_            matches anything
//	x            matches anything and binds x (in sub-patterns), unless
//	             x denotes a constant, which is compared
//	V, .V, T.V   matches variant V of the enum type (with any payload)
//	.V(p, ...)   matches tuple variant V whose elements match p, ...
//	.V{f: p, g}  matches struct variant V whose field f matches p; g is
//	             short for g: g
//	(p, ...)     matches a tuple whose elements match p, ...
//	expr         matches values equal to expr
//
// A pattern switch without a default clause must be exhaustive: every
// value of the switched type must be matched by a clause without a guard.
// Pattern switches are lowered to ordinary Go code by gloss_lower.go.

package types2

import (
	"cmd/compile/internal/syntax"
	"go/constant"
	"strings"

	. "internal/types/errors"
)

type patKind int

const (
	patWild    patKind = iota // _
	patBind                   // x
	patVariant                // V, V(...), V{...}
	patTuple                  // (p, ...)
	patValue                  // expr
	patUnion                  // T (a member type of a union), binding v if not nil
	patDeref                  // a pattern matching the value of a Ref (elems[0])
)

// A pattern is a checked pattern.
type pattern struct {
	kind  patKind
	typ   Type           // type of the values matched
	v     *Var           // patBind
	index int            // patVariant: variant index
	elems []patElem      // patVariant: payload field patterns; patTuple: element patterns
	value syntax.Expr    // patValue: the (checked) expression compared to
	val   constant.Value // patValue: constant value, or nil
	expr  syntax.Expr    // the pattern's syntax
}

// A patElem is the pattern for field field of a variant's payload or of
// a tuple.
type patElem struct {
	field int
	pat   *pattern
}

// isPatternSubject reports whether a switch on values of type t is a
// pattern switch.
func isPatternSubject(t Type) bool {
	if base := refBase(t); base != nil {
		t = base // patterns match the value of a Ref
	}
	return AsEnumType(t) != nil || AsTupleType(t) != nil || AsUnionType(t) != nil
}

// refBase returns T if t is a Ref[T] (a pointer type), or nil.
func refBase(t Type) Type {
	if p, _ := Unalias(t).(*Pointer); p != nil {
		return p.base
	}
	return nil
}

// isDerefPattern reports whether e, a pattern for values of type Ref[T],
// matches the value of the Ref: whether it is a variant, tuple or
// literal pattern rather than a wildcard or a binding.
func isDerefPattern(e syntax.Expr, typ Type) bool {
	base := refBase(typ)
	if base == nil || AsEnumType(base) == nil && AsTupleType(base) == nil && AsUnionType(base) == nil {
		return false
	}
	switch e := syntax.Unparen(e).(type) {
	case *syntax.ImplicitSelector, *syntax.SelectorExpr, *syntax.CallExpr, *syntax.CompositeLit, *syntax.TupleExpr:
		return true
	case *syntax.Name:
		// A variant of the enum written without a dot, such as Leaf.
		if es := AsEnumType(base); es != nil {
			return enumVariantIndex(es, e.Value) >= 0
		}
	}
	return false
}

// A patternClause is a clause of a pattern switch.
type patternClause struct {
	clause *syntax.CaseClause
	pats   []*pattern // nil for the default clause
	binds  []*Var
}

// A patternSwitch is a checked pattern switch statement or expression.
type patternSwitch struct {
	subject Type
	clauses []*patternClause
}

// patternClauses type-checks the clauses of a pattern switch on values of
// type subject. body checks the body or value of a clause, in the scope
// of the clause. It reports a non-exhaustive switch at pos.
func (check *Checker) patternClauses(pos poser, subject Type, clauses []*syntax.CaseClause, body func(c *syntax.CaseClause)) *patternSwitch {
	check.multipleSwitchDefaults(clauses)
	ps := &patternSwitch{subject: subject}
	hasDefault := false
	var rows [][]*pattern
	for _, clause := range clauses {
		pc := &patternClause{clause: clause}
		ps.clauses = append(ps.clauses, pc)
		check.openScope(clause, "case")
		if clause.Cases == nil {
			hasDefault = true
			if clause.Guard != nil {
				check.error(clause.Guard, InvalidExprSwitch, "default clause cannot have a guard")
			}
		} else {
			cases := syntax.UnpackListExpr(clause.Cases)
			scopePos := syntax.EndPos(clause.Cases)
			for _, c := range cases {
				pc.pats = append(pc.pats, check.pattern(c, subject, true, &pc.binds))
			}
			if len(cases) > 1 && len(pc.binds) > 0 {
				check.error(pc.binds[0], InvalidExprSwitch, "cannot bind variables in a case with several patterns")
			}
			seen := make(map[string]bool)
			for _, v := range pc.binds {
				if seen[v.name] {
					check.errorf(v, DuplicateDecl, "%s bound more than once in pattern", v.name)
					continue
				}
				seen[v.name] = true
				check.declare(check.scope, nil, v, scopePos)
				check.usedVars[v] = true // like _, unused bindings are fine
			}
			if clause.Guard != nil {
				var g operand
				check.expr(nil, &g, clause.Guard)
				if g.isValid() && !allBoolean(g.typ()) {
					check.errorf(clause.Guard, InvalidCond, "non-boolean guard %s", &g)
				}
			} else {
				for _, p := range pc.pats {
					if p != nil {
						rows = append(rows, []*pattern{p})
					}
				}
			}
		}
		body(clause)
		check.closeScope()
	}
	if !hasDefault {
		if w := check.uncovered(rows, []Type{subject}); w != nil {
			check.errorf(pos, InvalidExprSwitch, "%s on %s is not exhaustive: missing case %s", switchWord(pos), subject, w[0])
		}
	}
	return ps
}

// pattern type-checks the pattern e matching values of type typ and
// collects the variables it binds in binds. top reports whether e is a
// case of the switch (rather than a sub-pattern). It returns nil if the
// pattern is invalid.
func (check *Checker) pattern(e syntax.Expr, typ Type, top bool, binds *[]*Var) *pattern {
	p := &pattern{typ: typ, expr: e}
	if check.gloss() && isDerefPattern(e, typ) {
		// Gloss: .Neg(.Num(n)) matches through the Ref of Neg.
		sub := check.pattern(e, refBase(typ), top, binds)
		if sub == nil {
			return nil
		}
		p.kind = patDeref
		p.elems = []patElem{{0, sub}}
		return p
	}
	if u := AsUnionType(typ); u != nil {
		// A member type of the union.
		index := check.unionMemberOf(e, u, typ)
		if index < 0 {
			return nil
		}
		p.kind = patUnion
		p.index = index
		if v := check.narrowVar; v != nil && unionMember(u, index) != nil {
			p.v = newVar(LocalVar, v.pos, check.pkg, v.name, unionMember(u, index))
			*binds = append(*binds, p.v)
			if check.narrowedFrom == nil {
				check.narrowedFrom = make(map[*Var]*Var)
			}
			check.narrowedFrom[p.v] = v // for the move check
		}
		return p
	}
	switch e := syntax.Unparen(e).(type) {
	case *syntax.Name:
		if e.Value == "_" {
			p.kind = patWild
			return p
		}
		if ref, ok := check.variantPattern(e, typ); ok {
			check.recordVariantPattern(e, ref)
			p.kind = patVariant
			p.index = ref.index
			return p
		}
		if s := AsEnumType(typ); s != nil && top {
			check.errorf(e, MissingFieldOrMethod, "enum %s has no variant %s", typ, e.Value)
			return nil
		}
		if _, isConst := check.lookup(e.Value).(*Const); !isConst && !top {
			// a binding
			v := newVar(LocalVar, e.Pos(), check.pkg, e.Value, typ)
			check.recordDef(e, v)
			*binds = append(*binds, v)
			p.kind = patBind
			p.v = v
			return p
		}

	case *syntax.ImplicitSelector, *syntax.SelectorExpr:
		if ref, ok := check.variantPattern(e, typ); ok {
			check.recordVariantPattern(e, ref)
			p.kind = patVariant
			p.index = ref.index
			return p
		} else if check.reported {
			return nil
		}
		if _, ok := e.(*syntax.ImplicitSelector); ok {
			check.errorf(e, MissingFieldOrMethod, "%s is not a variant of %s", syntax.String(e), typ)
			return nil
		}

	case *syntax.CallExpr:
		if ref, ok := check.variantPattern(e.Fun, typ); ok {
			check.recordVariantPattern(e.Fun, ref)
			p.kind = patVariant
			p.index = ref.index
			if ref.kind() == unitVariant {
				check.errorf(e, InvalidCall, "%s is a unit variant of %s: match it without (...)", ref.name(), typ)
				return nil
			}
			tup := ref.payload().Underlying().(*Struct)
			if hasLabels(e.ArgList) {
				// Gloss: .Rect(w: x, h: _) matches fields by name;
				// fields not named match anything.
				for _, arg := range e.ArgList {
					kv, _ := arg.(*syntax.KeyValueExpr)
					var key *syntax.Name
					if kv != nil {
						key, _ = kv.Key.(*syntax.Name)
					}
					if key == nil {
						check.errorf(arg, InvalidLit, "mixture of field: pattern and positional patterns for %s", ref.name())
						return nil
					}
					i := structFieldIndex(tup, check.pkg, key.Value)
					if i < 0 || ref.kind() == tupleVariant {
						check.errorf(key, MissingFieldOrMethod, "variant %s has no field %s", ref.name(), key.Value)
						return nil
					}
					check.recordUse(key, tup.fields[i])
					if sp := check.pattern(kv.Value, tup.fields[i].typ, false, binds); sp != nil {
						p.elems = append(p.elems, patElem{i, sp})
					}
				}
				return p
			}
			if len(e.ArgList) == 0 && len(tup.fields) == 1 && isVoid(tup.fields[0].typ) {
				return p // Gloss: Ok() matches Ok(void())
			}
			if len(e.ArgList) != len(tup.fields) {
				check.errorf(variantPos(e.Fun), WrongArgCount, "wrong number of elements in pattern for %s: have %d, want %d", ref.name(), len(e.ArgList), len(tup.fields))
				return nil
			}
			for i, arg := range e.ArgList {
				if sp := check.pattern(arg, tup.fields[i].typ, false, binds); sp != nil {
					p.elems = append(p.elems, patElem{i, sp})
				}
			}
			return p
		}

	case *syntax.CompositeLit:
		if e.Type != nil {
			if ref, ok := check.variantPattern(e.Type, typ); ok {
				check.recordVariantPattern(e.Type, ref)
				p.kind = patVariant
				p.index = ref.index
				if ref.kind() == tupleVariant {
					check.errorf(e, InvalidLit, "%s is a tuple variant of %s: use %s(...)", ref.name(), typ, ref.name())
					return nil
				}
				payload := ref.payload().Underlying().(*Struct)
				for _, el := range e.ElemList {
					var key *syntax.Name
					var sub syntax.Expr
					switch el := el.(type) {
					case *syntax.Name:
						if el.Value == "_" {
							continue // a placeholder
						}
						key, sub = el, el // f is short for f: f
					case *syntax.KeyValueExpr:
						key, _ = el.Key.(*syntax.Name)
						sub = el.Value
					}
					if key == nil {
						check.errorf(el, InvalidLit, "invalid element %s in pattern for %s: want field or field: pattern", syntax.String(el), ref.name())
						continue
					}
					i := structFieldIndex(payload, check.pkg, key.Value)
					if i < 0 {
						check.errorf(key, MissingFieldOrMethod, "variant %s has no field %s", ref.name(), key.Value)
						continue
					}
					if key != sub {
						check.recordUse(key, payload.fields[i])
					}
					if sp := check.pattern(sub, payload.fields[i].typ, false, binds); sp != nil {
						p.elems = append(p.elems, patElem{i, sp})
					}
				}
				return p
			}
		}

	case *syntax.TupleExpr:
		if tup := AsTupleType(typ); tup != nil {
			if len(e.ElemList) != len(tup.fields) {
				check.errorf(e, WrongArgCount, "wrong number of elements in tuple pattern: have %d, want %d", len(e.ElemList), len(tup.fields))
				return nil
			}
			p.kind = patTuple
			for i, el := range e.ElemList {
				if sp := check.pattern(el, tup.fields[i].typ, false, binds); sp != nil {
					p.elems = append(p.elems, patElem{i, sp})
				}
			}
			return p
		}
	}

	// a value
	var x operand
	check.exprExpected(nil, &x, e, typ)
	if !x.isValid() {
		return nil
	}
	check.assignment(&x, typ, "switch case")
	if !x.isValid() {
		return nil
	}
	if !Comparable(typ) {
		check.errorf(&x, InvalidExprSwitch, "cannot compare %s with values of type %s in pattern", &x, typ)
		return nil
	}
	p.kind = patValue
	p.value = e
	if x.mode() == constant_ {
		p.val = x.val
	}
	return p
}

// variantPattern resolves e as a variant of the enum type typ. If it
// reports an error, it sets check.reported.
func (check *Checker) variantPattern(e syntax.Expr, typ Type) (variantRef, bool) {
	check.reported = false
	if AsEnumType(typ) == nil {
		return variantRef{}, false
	}
	switch e := e.(type) {
	case *syntax.Name:
		// In a pattern, a name that is a variant of the matched enum type
		// denotes the variant even if the name is declared.
		s := AsEnumType(typ)
		if i := enumVariantIndex(s, e.Value); i >= 0 {
			return variantRef{typ, s, i}, true
		}
		return variantRef{}, false
	}
	ref, handled, ok := check.variantOf(e, typ)
	if !handled || !ok {
		check.reported = handled
		return variantRef{}, false
	}
	if g := ref.generic(); g != nil {
		if !check.instantiateVariant(&ref, typ) {
			check.errorf(e, MismatchedTypes, "%s is not a variant of %s", syntax.String(e), typ)
			return variantRef{}, false
		}
	}
	if !Identical(ref.enum, typ) {
		check.errorf(e, MismatchedTypes, "%s is a variant of %s, not of %s", syntax.String(e), ref.enum, typ)
		return variantRef{}, false
	}
	return ref, true
}

// recordVariantPattern records the variant pattern e.
func (check *Checker) recordVariantPattern(e syntax.Expr, ref variantRef) {
	check.recordTypeAndValue(e, value, ref.enum, nil)
}

// ----------------------------------------------------------------------------
// Exhaustiveness
//
// uncovered implements the usefulness algorithm of Luc Maranget,
// "Warnings for pattern matching" (JFP 2007): a set of rows of patterns
// is exhaustive if a row of wildcards is not useful with respect to it.

// A ctor identifies a constructor of values: a variant (by index), the
// single constructor of a tuple type, or a constant value.
type ctor struct {
	variant int    // variant index, or -1
	value   string // constant value, or ""
	unique  *pattern
}

var tupleCtor = ctor{variant: 0}

// ctorOf returns the constructor matched by the pattern p, which is
// neither a wildcard nor a binding.
func ctorOf(p *pattern) ctor {
	switch p.kind {
	case patVariant, patUnion:
		return ctor{variant: p.index}
	case patTuple, patDeref:
		return tupleCtor
	}
	if p.val != nil {
		return ctor{variant: -1, value: p.val.ExactString()}
	}
	return ctor{variant: -1, unique: p} // matches nothing else
}

func isWild(p *pattern) bool { return p.kind == patWild || p.kind == patBind }

// arity returns the types of the sub-values of constructor c of type t.
func arity(t Type, c ctor) []Type {
	if base := refBase(t); base != nil && c.variant == 0 {
		return []Type{base} // a Ref's value
	}
	if c.variant < 0 || AsUnionType(t) != nil {
		return nil
	}
	var s *Struct
	if e := AsEnumType(t); e != nil {
		s, _ = enumVariantField(e, c.variant).typ.Underlying().(*Struct)
	} else {
		s = AsTupleType(t)
	}
	if s == nil {
		return nil
	}
	types := make([]Type, len(s.fields))
	for i, f := range s.fields {
		types[i] = f.typ
	}
	return types
}

// allCtors returns all constructors of type t, if t has finitely many.
func allCtors(t Type) ([]ctor, bool) {
	if u := AsUnionType(t); u != nil {
		ctors := make([]ctor, len(u.fields)-1)
		for i := range ctors {
			ctors[i] = ctor{variant: i}
		}
		return ctors, true
	}
	if e := AsEnumType(t); e != nil {
		ctors := make([]ctor, NumEnumVariants(e))
		for i := range ctors {
			ctors[i] = ctor{variant: i}
		}
		return ctors, true
	}
	if AsTupleType(t) != nil || refBase(t) != nil {
		return []ctor{tupleCtor}, true
	}
	if b, _ := t.Underlying().(*Basic); b != nil && b.info&IsBoolean != 0 {
		return []ctor{{variant: -1, value: "false"}, {variant: -1, value: "true"}}, true
	}
	return nil, false
}

// specialize returns the rows matching constructor c of type t in their
// first column, with the first column replaced by c's sub-patterns.
func specialize(rows [][]*pattern, t Type, c ctor) [][]*pattern {
	n := len(arity(t, c))
	var out [][]*pattern
	for _, row := range rows {
		p := row[0]
		var sub []*pattern
		switch {
		case isWild(p):
			sub = wilds(n)
		case ctorOf(p) == c:
			sub = wilds(n)
			for _, el := range p.elems {
				sub[el.field] = el.pat
			}
		default:
			continue
		}
		out = append(out, append(sub, row[1:]...))
	}
	return out
}

// defaultRows returns the rows whose first column is a wildcard, without
// that column.
func defaultRows(rows [][]*pattern) [][]*pattern {
	var out [][]*pattern
	for _, row := range rows {
		if isWild(row[0]) {
			out = append(out, row[1:])
		}
	}
	return out
}

func wilds(n int) []*pattern {
	ps := make([]*pattern, n)
	for i := range ps {
		ps[i] = &pattern{kind: patWild}
	}
	return ps
}

// uncovered returns an example of values of the given types that rows
// does not match (as one pattern string per type), or nil if rows is
// exhaustive.
func (check *Checker) uncovered(rows [][]*pattern, types []Type) []string {
	if len(types) == 0 {
		if len(rows) == 0 {
			return []string{}
		}
		return nil
	}
	t := types[0]
	seen := make(map[ctor]bool)
	for _, row := range rows {
		if !isWild(row[0]) {
			seen[ctorOf(row[0])] = true
		}
	}

	all, finite := allCtors(t)
	complete := finite
	for _, c := range all {
		if !seen[c] {
			complete = false
		}
	}

	if complete {
		for _, c := range all {
			sub := arity(t, c)
			if w := check.uncovered(specialize(rows, t, c), append(sub, types[1:]...)); w != nil {
				return append([]string{check.showCtor(t, c, w[:len(sub)])}, w[len(sub):]...)
			}
		}
		return nil
	}

	w := check.uncovered(defaultRows(rows), types[1:])
	if w == nil {
		return nil
	}
	// Show a constructor that no row mentions, if possible.
	show := "_"
	for _, c := range all {
		if !seen[c] {
			show = check.showCtor(t, c, nil)
			break
		}
	}
	return append([]string{show}, w...)
}

// showCtor returns a pattern string for constructor c of type t with the
// given sub-pattern strings (or wildcards, if nil).
func (check *Checker) showCtor(t Type, c ctor, sub []string) string {
	if c.variant < 0 {
		return c.value
	}
	if u := AsUnionType(t); u != nil {
		if m := unionMember(u, c.variant); m != nil {
			return check.sprintf("%s", m)
		}
		return "nil"
	}
	if refBase(t) != nil {
		if sub == nil {
			return "_"
		}
		return sub[0] // a pattern for the Ref's value
	}
	types := arity(t, c)
	if sub == nil {
		sub = make([]string, len(types))
		for i := range sub {
			sub[i] = "_"
		}
	}
	if e := AsEnumType(t); e != nil {
		f := enumVariantField(e, c.variant)
		switch kindOfVariant(f.typ) {
		case unitVariant:
			return f.name
		case tupleVariant:
			return f.name + "(" + strings.Join(sub, ", ") + ")"
		}
		payload := f.typ.Underlying().(*Struct)
		var elems []string
		for i, s := range sub {
			if s != "_" {
				elems = append(elems, payload.fields[i].name+": "+s)
			}
		}
		if len(elems) == 0 {
			return f.name
		}
		return f.name + "(" + strings.Join(elems, ", ") + ")"
	}
	return "(" + strings.Join(sub, ", ") + ")"
}

// A patternSwitchStmt is a checked pattern switch statement.
type patternSwitchStmt struct {
	stmt *syntax.SwitchStmt
	*patternSwitch
}

// refGetSubject returns r if the subject e of a pattern switch is *r, for
// a pointer r, and every clause can match through the Ref instead of a
// copy of its value: its patterns are variant, tuple or literal patterns
// (or _), and it has no guard. The switch then matches *r in place, which
// saves copying the value. x, the subject's operand, becomes r's.
func (check *Checker) refGetSubject(e syntax.Expr, x *operand, clauses []*syntax.CaseClause) syntax.Expr {
	deref, ok := syntax.Unparen(e).(*syntax.Operation)
	if !ok || deref.Op != syntax.Mul || deref.Y != nil {
		return nil
	}
	rt := check.exprType(deref.X)
	if refBase(rt) == nil {
		return nil
	}
	for _, c := range clauses {
		if c.Guard != nil {
			return nil
		}
		for _, p := range syntax.UnpackListExpr(c.Cases) {
			if n, ok := syntax.Unparen(p).(*syntax.Name); ok && n.Value == "_" {
				continue
			}
			if !isDerefPattern(p, rt) {
				return nil
			}
		}
	}
	x.mode_ = variable
	x.typ_ = rt
	x.expr = deref.X
	return deref.X
}

// switchWord is the keyword of the switch statement or expression n:
// switch, or match.
func switchWord(n any) string {
	switch n := n.(type) {
	case *syntax.SwitchStmt:
		if n.Match {
			return "match"
		}
	case *syntax.SwitchExpr:
		if n.Match {
			return "match"
		}
	}
	return "switch"
}
