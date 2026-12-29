//go:build !arm64 && !amd64

package p2

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "unsafe"
)
//go:linkname Fn9441 github.com/mpyw/gophper-wasm/php/p195.Fn9441
func Fn9441(*base.Module, int32) int32
//go:linkname Fn9623 github.com/mpyw/gophper-wasm/php/p194.Fn9623
func Fn9623(*base.Module, int32, int32, int32) int32
//go:linkname Fn9624 github.com/mpyw/gophper-wasm/php/p189.Fn9624
func Fn9624(*base.Module, int32, int32, int32)
//go:linkname Fn9635 github.com/mpyw/gophper-wasm/php/p81.Fn9635
func Fn9635(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9648 github.com/mpyw/gophper-wasm/php/p130.Fn9648
func Fn9648(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9728 github.com/mpyw/gophper-wasm/php/p135.Fn9728
func Fn9728(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9955 github.com/mpyw/gophper-wasm/php/p190.Fn9955
func Fn9955(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn9958 github.com/mpyw/gophper-wasm/php/p187.Fn9958
func Fn9958(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn11258 github.com/mpyw/gophper-wasm/php/p152.Fn11258
func Fn11258(*base.Module, int32, int32, int32) int32
//go:linkname Fn11412 github.com/mpyw/gophper-wasm/php/p141.Fn11412
func Fn11412(*base.Module, int32, int32, int32)
//go:linkname Fn28045 github.com/mpyw/gophper-wasm/php/p87.Fn28045
func Fn28045(*base.Module, int32)
