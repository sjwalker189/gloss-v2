// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package runtime

import "unsafe"

// The Gloss implicit context of a goroutine is stored in its g. It is a
// *gloss/core.Context, which is never modified once set: changing the
// context sets a new one (see gloss/core).

// glossContext returns the Gloss implicit context of the calling
// goroutine, or nil.
//
//go:linkname glossContext gloss/core.runtimeContext
//go:nosplit
func glossContext() unsafe.Pointer {
	return getg().glossctx
}

// glossSetContext sets the Gloss implicit context of the calling
// goroutine.
//
//go:linkname glossSetContext gloss/core.runtimeSetContext
func glossSetContext(p unsafe.Pointer) {
	getg().glossctx = p
}
