//go:build !arm64 && !amd64

package p3

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "unsafe"
)
//go:linkname Fn625 github.com/mpyw/gophper-wasm/php/p164.Fn625
func Fn625(*base.Module, int32, int32, int32) int32
//go:linkname Fn626 github.com/mpyw/gophper-wasm/php/p99.Fn626
func Fn626(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn27941 github.com/mpyw/gophper-wasm/php/p81.Fn27941
func Fn27941(*base.Module, int32, int32, int32) int32
//go:linkname Fn27955 github.com/mpyw/gophper-wasm/php/p177.Fn27955
func Fn27955(*base.Module, int32) int32
