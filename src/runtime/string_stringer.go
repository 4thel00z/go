// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package runtime

import _ "unsafe"

// Provide the call targets for the synthetic builtin method:
//
//	func (s string) String() string
//
// The compiler models this as methods with linker symbols:
//   - go:builtin.string.String        (direct calls / reflect "Tfn")
//   - go:builtin.(*string).String     (itab entry "Ifn" for non-direct interface types)
//
//go:linkname builtinStringString go:builtin.string.String
func builtinStringString(s string) string {
	return s
}

//go:linkname builtinPtrStringString go:builtin.(*string).String
func builtinPtrStringString(ps *string) string {
	return *ps
}
