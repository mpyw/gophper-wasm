//go:build !arm64 && !amd64

package p2

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "unsafe"
)
//go:linkname Fn9436 github.com/mpyw/gophper-wasm/php/p194.Fn9436
func Fn9436(*base.Module, int32) int32
//go:linkname Fn9617 github.com/mpyw/gophper-wasm/php/p194.Fn9617
func Fn9617(*base.Module, int32, int32, int32) int32
//go:linkname Fn9618 github.com/mpyw/gophper-wasm/php/p189.Fn9618
func Fn9618(*base.Module, int32, int32, int32)
//go:linkname Fn9629 github.com/mpyw/gophper-wasm/php/p81.Fn9629
func Fn9629(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9642 github.com/mpyw/gophper-wasm/php/p129.Fn9642
func Fn9642(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9722 github.com/mpyw/gophper-wasm/php/p94.Fn9722
func Fn9722(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9949 github.com/mpyw/gophper-wasm/php/p190.Fn9949
func Fn9949(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn9952 github.com/mpyw/gophper-wasm/php/p186.Fn9952
func Fn9952(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn11250 github.com/mpyw/gophper-wasm/php/p151.Fn11250
func Fn11250(*base.Module, int32, int32, int32) int32
//go:linkname Fn11404 github.com/mpyw/gophper-wasm/php/p141.Fn11404
func Fn11404(*base.Module, int32, int32, int32)
//go:linkname Fn27978 github.com/mpyw/gophper-wasm/php/p87.Fn27978
func Fn27978(*base.Module, int32)
