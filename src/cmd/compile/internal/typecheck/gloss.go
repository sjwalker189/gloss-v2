// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package typecheck

import (
	"cmd/compile/internal/ir"
	"cmd/compile/internal/types"
	"cmd/internal/src"
)

// GlossNicheTag returns the tag of the value x of a Gloss enum stored as
// a bare pointer (types.IsGlossNicheEnum), whose struct is t (x's type,
// or the type x points to): uint8(x._0 != nil).
func GlossNicheTag(pos src.XPos, x ir.Node, t *types.Type) ir.Node {
	slot := XDotField(pos, x, t.Field(1).Sym)
	isSome := DefaultLit(Expr(ir.NewBinaryExpr(pos, ir.ONE, slot, NodNil())), types.Types[types.TBOOL])
	// A conversion from bool to uint8, which only the compiler writes.
	conv := ir.NewConvExpr(pos, ir.OCONV, types.Types[types.TUINT8], isSome)
	conv.SetTypecheck(1)
	return conv
}
