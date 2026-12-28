//go:build !arm64 && !amd64

package p1

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "unsafe"
)
//go:linkname Fn286 github.com/mpyw/gophper-wasm/php/p116.Fn286
func Fn286(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn289 github.com/mpyw/gophper-wasm/php/p172.Fn289
func Fn289(*base.Module, int32, int32, int32)
//go:linkname Fn290 github.com/mpyw/gophper-wasm/php/p172.Fn290
func Fn290(*base.Module, int32, int32, int32)
//go:linkname Fn291 github.com/mpyw/gophper-wasm/php/p150.Fn291
func Fn291(*base.Module, int32, int32, int32) int64
//go:linkname Fn292 github.com/mpyw/gophper-wasm/php/p192.Fn292
func Fn292(*base.Module, int32) int32
//go:linkname Fn293 github.com/mpyw/gophper-wasm/php/p161.Fn293
func Fn293(*base.Module, int32, int32) int64
//go:linkname Fn294 github.com/mpyw/gophper-wasm/php/p160.Fn294
func Fn294(*base.Module, int32, int32, int32) int64
//go:linkname Fn295 github.com/mpyw/gophper-wasm/php/p169.Fn295
func Fn295(*base.Module, int32) int32
//go:linkname Fn296 github.com/mpyw/gophper-wasm/php/p172.Fn296
func Fn296(*base.Module, int32) int64
//go:linkname Fn298 github.com/mpyw/gophper-wasm/php/p167.Fn298
func Fn298(*base.Module, int32, int32) int64
//go:linkname Fn300 github.com/mpyw/gophper-wasm/php/p129.Fn300
func Fn300(*base.Module, int32, int64, int32, int32, int32)
//go:linkname Fn302 github.com/mpyw/gophper-wasm/php/p178.Fn302
func Fn302(*base.Module, int32) int32
//go:linkname Fn319 github.com/mpyw/gophper-wasm/php/p195.Fn319
func Fn319(*base.Module) int32
//go:linkname Fn329 github.com/mpyw/gophper-wasm/php/p185.Fn329
func Fn329(*base.Module, int32)
//go:linkname Fn334 github.com/mpyw/gophper-wasm/php/p183.Fn334
func Fn334(*base.Module, int32, int32) int32
//go:linkname Fn9438 github.com/mpyw/gophper-wasm/php/p161.Fn9438
func Fn9438(*base.Module, int32)
//go:linkname Fn9458 github.com/mpyw/gophper-wasm/php/p178.Fn9458
func Fn9458(*base.Module) int32
//go:linkname Fn9485 github.com/mpyw/gophper-wasm/php/p164.Fn9485
func Fn9485(*base.Module, int32) int32
//go:linkname Fn9493 github.com/mpyw/gophper-wasm/php/p186.Fn9493
func Fn9493(*base.Module, int32, int32) int32
//go:linkname Fn27848 github.com/mpyw/gophper-wasm/php/p96.Fn27848
func Fn27848(*base.Module, float64, float64) float64
//go:linkname Fn27938 github.com/mpyw/gophper-wasm/php/p191.Fn27938
func Fn27938(*base.Module, int32) int64
//go:linkname Fn27941 github.com/mpyw/gophper-wasm/php/p81.Fn27941
func Fn27941(*base.Module, int32, int32, int32) int32
//go:linkname Fn27955 github.com/mpyw/gophper-wasm/php/p177.Fn27955
func Fn27955(*base.Module, int32) int32
