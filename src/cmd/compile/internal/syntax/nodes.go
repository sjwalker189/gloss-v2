// Copyright 2016 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package syntax

import (
	"fmt"
	"internal/gloss"
	"strings"
)

// ----------------------------------------------------------------------------
// Nodes

type Node interface {
	// Pos() returns the position associated with the node as follows:
	// 1) The position of a node representing a terminal syntax production
	//    (Name, BasicLit, etc.) is the position of the respective production
	//    in the source.
	// 2) The position of a node representing a non-terminal production
	//    (IndexExpr, IfStmt, etc.) is the position of a token uniquely
	//    associated with that production; usually the left-most one
	//    ('[' for IndexExpr, 'if' for IfStmt, etc.)
	Pos() Pos
	SetPos(Pos)
	aNode()
}

type node struct {
	// commented out for now since not yet used
	// doc  *Comment // nil means no comment(s) attached
	pos Pos
}

func (n *node) Pos() Pos       { return n.pos }
func (n *node) SetPos(pos Pos) { n.pos = pos }
func (*node) aNode()           {}

// ----------------------------------------------------------------------------
// Files

// package PkgName; DeclList[0], DeclList[1], ...
type File struct {
	Pragma    Pragma
	PkgName   *Name
	DeclList  []Decl
	EOF       Pos
	GoVersion string
	Gloss     bool // file was parsed in GlossMode

	// Gloss: the file has no package clause; PkgName is filled in
	// with the package's name (see GlossPackageName).
	PkgImplicit bool
	node
}

func (f *File) String() string {
	return fmt.Sprintf("File{PkgName:%v, DeclList:%v}", f.PkgName, f.DeclList)
}

// ----------------------------------------------------------------------------
// Declarations

type (
	Decl interface {
		Node
		aDecl()
	}

	//              Path
	// LocalPkgName Path
	ImportDecl struct {
		Group        *Group // nil means not part of a group
		Pragma       Pragma
		LocalPkgName *Name     // including "."; nil means no rename present
		Path         *BasicLit // Path.Bad || Path.Kind == StringLit; nil means no path
		Names        []*Name   // Gloss: import "fmt" as { printf, println }; nil means none
		All          bool      // Gloss: import "fmt" as * (LocalPkgName is ".")
		decl
	}

	// NameList
	// NameList      = Values
	// NameList Type = Values
	ConstDecl struct {
		Group    *Group // nil means not part of a group
		Pragma   Pragma
		NameList []*Name
		Type     Expr // nil means no type
		Values   Expr // nil means no values
		Odin     bool // Gloss: NameList : Type : Values
		decl
	}

	// Name Type
	TypeDecl struct {
		Group      *Group // nil means not part of a group
		Pragma     Pragma
		Name       *Name
		TParamList []*Field // nil means no type parameters
		Alias      bool
		Type       Expr
		Methods    []*FuncDecl // Gloss: the methods declared in the type's braces
		Keyword    bool        // Gloss: declared struct T {...}, enum T {...} or interface T {...}
		decl
	}

	// NameList Type
	// NameList Type = Values
	// NameList      = Values
	VarDecl struct {
		Group    *Group // nil means not part of a group
		Pragma   Pragma
		NameList []*Name
		Type     Expr // nil means no type
		Values   Expr // nil means no values
		decl
	}

	// func          Name Type { Body }
	// func          Name Type
	// func Receiver Name Type { Body }
	// func Receiver Name Type
	FuncDecl struct {
		Pragma     Pragma
		Recv       *Field // nil means regular function
		Name       *Name
		TParamList []*Field // nil means no type parameters
		Type       *FuncType
		Body       *BlockStmt // nil means no body (forward declaration)
		Method     bool       // Gloss: declared in the braces of its receiver's type (self)
		Mut        bool       // Gloss: declared mut fn (a pointer receiver)
		decl
	}
)

// Gloss: a variant of an enum type:
//
//	Name
//	Name(ElemList)
//	Name{FieldList}
type Variant struct {
	Name      *Name
	ElemList  []Expr   // tuple variant element types, if Tuple
	FieldList []*Field // struct variant fields, if Struct
	TagList   []*BasicLit
	Tuple     bool // Name(ElemList)
	Struct    bool // Name{FieldList}, or Name(FieldList) if Paren
	Paren     bool // Gloss: Name(f T, ...)
	node
}

// A LitForm is the written form of a Gloss composite literal.
type LitForm uint8

const (
	BraceLit LitForm = iota // T{...} or {...}
	ParenLit                // (k: v, ...v): a struct value whose type is inferred
	ListLit                 // [a, b, ...]
	MapLit                  // [k: v, ...] or [:]
	ObjLit                  // {k: v, ...} or {a, b}: a struct value or map whose type is inferred
)

// Gloss: func Name = { List }
// An explicit overload set: a call of Name calls the function in List
// whose parameters match the call's arguments.
type OverloadDecl struct {
	Pragma Pragma
	Name   *Name
	List   []Expr
	Rbrace Pos
	decl
}

func (d *FuncDecl) String() string {
	return fmt.Sprintf("FuncDecl{Name:%v}", d.Name)
}

func (d *TypeDecl) String() string {
	return fmt.Sprintf("TypeDecl{Name:%v}", d.Name)
}

func (d *VarDecl) String() string {
	return fmt.Sprintf("FuncDecl{NameList:%v}", d.NameList)
}

type decl struct {
	// Gloss: Pub reports that the declaration was marked pub. The type
	// checker declares the names of a pub declaration capitalized (see
	// ExportedName), so that Go exports them: pub fn words declares
	// Words, which Gloss code refers to as words.
	Pub bool
	node
}

func (*decl) aDecl() {}

// IsPub reports whether the declaration d was marked pub.
func IsPub(d Decl) bool {
	switch d := d.(type) {
	case *ConstDecl:
		return d.Pub
	case *TypeDecl:
		return d.Pub
	case *VarDecl:
		return d.Pub
	case *FuncDecl:
		return d.Pub
	}
	return false
}

// All declarations belonging to the same group point to the same Group node.
type Group struct {
	_ int // not empty so we are guaranteed different Group instances
}

// ----------------------------------------------------------------------------
// Expressions

func NewName(pos Pos, value string) *Name {
	n := new(Name)
	n.pos = pos
	n.Value = value
	return n
}

type (
	Expr interface {
		Node
		typeInfo
		aExpr()
	}

	// Placeholder for an expression that failed to parse
	// correctly and where we can't provide a better node.
	BadExpr struct {
		expr
	}

	// Value
	Name struct {
		Value string
		expr
	}

	// Value
	BasicLit struct {
		Value string
		Kind  LitKind
		Bad   bool // true means the literal Value has syntax errors
		expr
	}

	// Type { ElemList[0], ElemList[1], ... }
	CompositeLit struct {
		Type     Expr // nil means no literal type
		ElemList []Expr
		NKeys    int // number of elements with keys
		Rbrace   Pos
		Form     LitForm // Gloss: the literal's written form
		expr
	}

	// Key: Value
	KeyValueExpr struct {
		Key, Value Expr
		Short      bool // Gloss: written :Key, short for Key: Key
		expr
	}

	// func Type { Body }
	FuncLit struct {
		Type *FuncType
		Body *BlockStmt
		// Gloss: Arrow reports whether the literal was written as an arrow
		// function, (params) => body. The parameters of an arrow function
		// may have no type (Field.Type == nil) and its result types are
		// never written: both are inferred by the type checker.
		Arrow bool
		// Gloss: ArrowExpr reports whether the arrow function's body was
		// an expression, x => expr. The parser represents that body as a
		// block holding the single statement "return expr"; the type
		// checker turns it into the expression statement "expr" if the
		// function has no results.
		ArrowExpr bool
		// Gloss: Block reports that the literal is the block of go { ... },
		// defer { ... } or a generator body.
		Block bool
		expr
	}

	// Gloss: enum { VariantList }
	EnumType struct {
		VariantList []*Variant
		Rbrace      Pos
		expr
	}

	// Gloss: T1 | T2 | ...
	// A union type. A member may be nil.
	UnionType struct {
		ElemList []Expr
		expr
	}

	// Gloss: X is Type
	// Whether the value of X, of a union type, has the member type Type.
	IsExpr struct {
		X    Expr
		Type Expr
		expr
	}

	// Gloss: .Sel
	// A variant of the enum type expected by the context.
	ImplicitSelector struct {
		Sel *Name
		expr
	}

	// Gloss: X?
	// X is a Result or Option: X? is its Ok or Some value; for an Err
	// or None, the enclosing function returns it.
	TryExpr struct {
		X Expr
		expr
	}

	// Gloss: X?.Sel..., optional chaining. X is an Option. Body is
	// the rest of the chain (.Sel and the selectors, indexes and calls
	// after it), applied to Var, which stands for X's Some value. If X
	// is None, so is the chain; otherwise the chain is Body's value,
	// wrapped in Some unless it is an Option itself.
	ChainExpr struct {
		X    Expr
		Var  *Name // named "?"
		Body Expr
		expr
	}

	// Gloss: ?Elem, short for Option<Elem>.
	OptionType struct {
		Elem Expr
		expr
	}

	// Gloss: `text${x}text...`
	// A template literal: Parts are the texts between the
	// expressions (len(Parts) == len(Exprs)+1), with \${ replaced by ${.
	TemplateLit struct {
		Parts  []string
		Exprs  []Expr
		Rquote Pos // position of the last part
		expr
	}

	// Gloss: todo or todo(Message)
	// Not yet implemented code: it has any type and panics.
	TodoExpr struct {
		Message Expr // or nil
		expr
	}

	// Gloss: echo X
	// Prints X with its position to standard error and evaluates to X.
	EchoExpr struct {
		X Expr
		expr
	}

	// Gloss: switch Init; Tag { Body }
	// A switch expression. Each clause has a Value instead of a Body.
	SwitchExpr struct {
		Init   SimpleStmt
		Tag    Expr // incl. *TypeSwitchGuard
		Body   []*CaseClause
		Rbrace Pos
		Match  bool // Gloss: written match Tag { pattern => value, ... }
		expr
	}

	// Gloss: (X, Y, ...), (X,), ()
	// A tuple value.
	TupleExpr struct {
		ElemList []Expr
		Rparen   Pos
		expr
	}

	// Gloss: (T, U, ...), (T,), ()
	// A tuple type.
	TupleType struct {
		ElemList []Expr
		Rparen   Pos
		expr
	}

	// Gloss: ...X
	// A spread element in a composite literal, or a tuple spread into
	// the arguments of a call.
	SpreadExpr struct {
		X Expr
		expr
	}

	// Gloss: auto_cast X
	// X converted to the type expected by the context.
	AutoCastExpr struct {
		X Expr
		expr
	}

	// Gloss: transmute(Type) X
	// The bits of X reinterpreted as a value of Type.
	TransmuteExpr struct {
		Type Expr
		X    Expr
		expr
	}

	// (X)
	ParenExpr struct {
		X Expr
		expr
	}

	// X.Sel
	SelectorExpr struct {
		X   Expr
		Sel *Name
		expr
	}

	// X[Index]
	// X[T1, T2, ...] (with Ti = Index.(*ListExpr).ElemList[i])
	IndexExpr struct {
		X     Expr
		Index Expr
		Angle bool // Gloss: X<Index>, type arguments (or made by the parser or checker)
		expr
	}

	// X[Index[0] : Index[1] : Index[2]]
	SliceExpr struct {
		X     Expr
		Index [3]Expr
		// Full indicates whether this is a simple or full slice expression.
		// In a valid AST, this is equivalent to Index[2] != nil.
		// TODO(mdempsky): This is only needed to report the "3-index
		// slice of string" error when Index[2] is missing.
		Full bool
		expr
	}

	// X.(Type)
	AssertExpr struct {
		X    Expr
		Type Expr
		expr
	}

	// X.(type)
	// Lhs := X.(type)
	TypeSwitchGuard struct {
		Lhs *Name // nil means no Lhs :=
		X   Expr  // X.(type)
		expr
	}

	Operation struct {
		Op     Operator
		X, Y   Expr // Y == nil means unary expression
		Method bool // Gloss: <-X made from the channel method X.receive()
		expr
	}

	// Fun(ArgList[0], ArgList[1], ...)
	CallExpr struct {
		Fun       Expr
		ArgList   []Expr // nil means no arguments
		HasDots   bool   // last argument is followed by ...
		Pipe      int    // Gloss: if > 0, ArgList[Pipe-1] |> Fun(other args)
		Bare      bool   // Gloss: x |> Fun, written without an argument list
		PipeRecv  bool   // Gloss: x |> _.m(args); Fun is the selector x.m
		Prefix    bool   // Gloss: clone x, written without parentheses
		StrHeader bool   // Gloss: unsafe.String(data, len) of an enum's split string, made without checks
		Cast      bool   // Gloss: cast(Fun) x
		Spawn     bool   // Gloss: spawn f(args), as Fun(f, args): the checker picks Fun (a Gloss_spawn function)
		expr
	}

	// ElemList[0], ElemList[1], ...
	ListExpr struct {
		ElemList []Expr
		expr
	}

	// [Len]Elem
	ArrayType struct {
		// TODO(gri) consider using Name{"..."} instead of nil (permits attaching of comments)
		Len  Expr // nil means Len is ...
		Elem Expr
		expr
	}

	// []Elem
	SliceType struct {
		Elem Expr
		expr
	}

	// ...Elem
	DotsType struct {
		Elem Expr
		expr
	}

	// struct { FieldList[0] TagList[0]; FieldList[1] TagList[1]; ... }
	StructType struct {
		FieldList []*Field
		TagList   []*BasicLit // i >= len(TagList) || TagList[i] == nil means no tag for field i
		expr
	}

	// Name Type
	//      Type
	Field struct {
		Name    *Name // nil means anonymous field/parameter (structs/parameters), or embedded element (interfaces)
		Type    Expr  // field names declared in a list share the same Type (identical pointers)
		Pub     bool  // Gloss: a struct field marked pub (pub name T)
		Default Expr  // Gloss: the default value of a parameter (name T = v), or nil
		node
	}

	// interface { MethodList[0]; MethodList[1]; ... }
	InterfaceType struct {
		MethodList []*Field
		expr
	}

	FuncType struct {
		ParamList  []*Field
		ResultList []*Field
		expr
	}

	// map[Key]Value
	MapType struct {
		Key, Value Expr
		expr
	}

	//   chan Elem
	// <-chan Elem
	// chan<- Elem
	ChanType struct {
		Dir  ChanDir // 0 means no direction
		Elem Expr
		expr
	}
)

type expr struct {
	node
	typeAndValue // After typechecking, contains the results of typechecking this expression.
}

func (*expr) aExpr() {}

type ChanDir uint

const (
	_ ChanDir = iota
	SendOnly
	RecvOnly
)

// ----------------------------------------------------------------------------
// Statements

type (
	Stmt interface {
		Node
		aStmt()
	}

	SimpleStmt interface {
		Stmt
		aSimpleStmt()
	}

	EmptyStmt struct {
		simpleStmt
	}

	LabeledStmt struct {
		Label *Name
		Stmt  Stmt
		stmt
	}

	BlockStmt struct {
		List   []Stmt
		Rbrace Pos
		stmt
	}

	ExprStmt struct {
		X Expr
		simpleStmt
	}

	SendStmt struct {
		Chan, Value Expr // Chan <- Value
		Method      bool // Gloss: made from the channel method Chan.send(Value)
		simpleStmt
	}

	DeclStmt struct {
		DeclList []Decl
		stmt
	}

	AssignStmt struct {
		Op       Operator // 0 means no operation
		Lhs, Rhs Expr     // Rhs == nil means Lhs++ (Op == Add) or Lhs-- (Op == Sub)
		simpleStmt
	}

	BranchStmt struct {
		Tok   token // Break, Continue, Fallthrough, or Goto
		Label *Name
		// Target is the continuation of the control flow after executing
		// the branch; it is computed by the parser if CheckBranches is set.
		// Target is a *LabeledStmt for gotos, and a *SwitchStmt, *SelectStmt,
		// or *ForStmt for breaks and continues, depending on the context of
		// the branch. Target is not set for fallthroughs.
		Target Stmt
		stmt
	}

	CallStmt struct {
		Tok     token // Go or Defer
		Call    Expr
		DeferAt Expr // argument to runtime.deferprocat
		Spawn   bool // Gloss: spawn f(x), a go statement
		stmt
	}

	ReturnStmt struct {
		Results Expr // nil means no explicit return values
		stmt
	}

	// Gloss: yield Results, in a generator
	YieldStmt struct {
		Results Expr
		stmt
	}

	IfStmt struct {
		Init SimpleStmt
		Let  Expr // Gloss: if let Let = Cond: the pattern, or nil
		Cond Expr
		Then *BlockStmt
		Else Stmt // either nil, *IfStmt, or *BlockStmt
		stmt
	}

	ForStmt struct {
		Init SimpleStmt // incl. *RangeClause
		Cond Expr
		Post SimpleStmt
		Body *BlockStmt
		stmt
	}

	SwitchStmt struct {
		Init   SimpleStmt
		Tag    Expr // incl. *TypeSwitchGuard
		Body   []*CaseClause
		Rbrace Pos
		Match  bool // Gloss: written match Tag { pattern => body, ... }
		stmt
	}

	SelectStmt struct {
		Body   []*CommClause
		Rbrace Pos
		Gloss  bool // Gloss: made from a call of sync's select
		Fun    Expr // Gloss: the function of that call (select or sync.select)
		stmt
	}
)

type (
	RangeClause struct {
		Lhs Expr // nil means no Lhs = or Lhs :=
		Def bool // means :=
		X   Expr // range X
		simpleStmt
	}

	CaseClause struct {
		Cases Expr // nil means default clause
		Guard Expr // Gloss: case Cases if Guard; or nil
		Body  []Stmt
		Value Expr // Gloss: the value of the clause of a switch expression
		Colon Pos
		node
	}

	CommClause struct {
		Comm  SimpleStmt // send or receive stmt; nil means default clause
		Body  []Stmt
		Colon Pos
		node
	}
)

type stmt struct{ node }

func (stmt) aStmt() {}

type simpleStmt struct {
	stmt
}

func (simpleStmt) aSimpleStmt() {}

// ----------------------------------------------------------------------------
// Comments

// TODO(gri) Consider renaming to CommentPos, CommentPlacement, etc.
// Kind = Above doesn't make much sense.
type CommentKind uint

const (
	Above CommentKind = iota
	Below
	Left
	Right
)

type Comment struct {
	Kind CommentKind
	Text string
	Next *Comment
}

// GlossPackageName fills in the package name of the Gloss files that
// have no package clause (see File.PkgImplicit): the name the other files
// give, or else main if one of them declares fn main, or else the last
// element of path, the package's import path, as an identifier.
func GlossPackageName(files []*File, path string) {
	name := ""
	hasMain := false
	for _, f := range files {
		if f == nil {
			continue
		}
		if !f.PkgImplicit && name == "" && !strings.HasSuffix(f.PkgName.Value, "_test") {
			name = f.PkgName.Value
		}
		for _, d := range f.DeclList {
			if fd, ok := d.(*FuncDecl); ok && fd.Recv == nil && fd.Name != nil && fd.Name.Value == "main" {
				hasMain = true
			}
		}
	}
	if name == "" {
		name = gloss.PackageName(path, hasMain)
	}
	for _, f := range files {
		if f != nil && f.PkgImplicit {
			f.PkgName.Value = name
		}
	}
}
