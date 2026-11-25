// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package types

// Gloss enums are structs: a zero-size field describing the variants,
// the payload slots, and the tag (see types2/gloss_enum.go). An enum with
// two variants, the first without a payload and the second with a single
// pointer (Option<*T>), is stored as the bare pointer: its tag field has
// type [0]uint8, and the tag is 1 when the pointer isn't nil and 0 when it
// is (see typecheck.GlossEnumTag).

const (
	glossEnumNote     = `gloss:"enum"`
	glossVariantsNote = `gloss:"variants"`
)

// GlossNicheEligible reports whether the fields of an enum struct
// describe an enum stored as a bare pointer (types2.IsNicheEnum).
func GlossNicheEligible(fields []*Field) bool {
	if len(fields) != 3 || fields[0].Note != glossVariantsNote || fields[2].Note != glossEnumNote || !fields[0].Type.IsArray() {
		return false
	}
	vs := fields[0].Type.Elem()
	if !vs.IsStruct() || vs.NumFields() != 2 || vs.Field(0).Note != `gloss:"variant"` || vs.Field(1).Note != `gloss:"variant,1"` {
		return false
	}
	t := fields[1].Type
	return t.IsPtr() || t.IsUnsafePtr()
}

// NewGlossNicheTag returns the type of the tag field of an enum stored as
// a bare pointer.
func NewGlossNicheTag() *Type { return NewArray(Types[TUINT8], 0) }

// IsGlossNicheEnum reports whether t is the struct of a Gloss enum stored
// as a bare pointer, whose tag is not stored.
func IsGlossNicheEnum(t *Type) bool {
	if t == nil || !t.IsStruct() || t.NumFields() != 3 {
		return false
	}
	tag := t.Field(2)
	return tag.Note == glossEnumNote && tag.Type.IsArray()
}
