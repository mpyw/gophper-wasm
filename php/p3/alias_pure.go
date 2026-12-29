//go:build !arm64 && !amd64

package p3

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "unsafe"
)
//go:linkname Fn630 github.com/mpyw/gophper-wasm/php/p164.Fn630
func Fn630(*base.Module, int32, int32, int32) int32
//go:linkname Fn631 github.com/mpyw/gophper-wasm/php/p99.Fn631
func Fn631(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn28008 github.com/mpyw/gophper-wasm/php/p158.Fn28008
func Fn28008(*base.Module, int32, int32, int32) int32
//go:linkname Fn28022 github.com/mpyw/gophper-wasm/php/p178.Fn28022
func Fn28022(*base.Module, int32) int32
