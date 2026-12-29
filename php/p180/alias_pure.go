//go:build !arm64 && !amd64

package p180

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "unsafe"
)
//go:linkname Fn123 github.com/mpyw/gophper-wasm/php/p52.Fn123
func Fn123(*base.Module, int32, int32) int32
//go:linkname Fn203 github.com/mpyw/gophper-wasm/php/p153.Fn203
func Fn203(*base.Module, int32, int32, int32) int32
//go:linkname Fn324 github.com/mpyw/gophper-wasm/php/p195.Fn324
func Fn324(*base.Module) int32
//go:linkname Fn338 github.com/mpyw/gophper-wasm/php/p186.Fn338
func Fn338(*base.Module, int32, int32) int32
//go:linkname Fn343 github.com/mpyw/gophper-wasm/php/p86.Fn343
func Fn343(*base.Module, int32, int32)
//go:linkname Fn400 github.com/mpyw/gophper-wasm/php/p194.Fn400
func Fn400(*base.Module, int32) int32
//go:linkname Fn697 github.com/mpyw/gophper-wasm/php/p187.Fn697
func Fn697(*base.Module, int32, int32, int32, int32)
//go:linkname Fn817 github.com/mpyw/gophper-wasm/php/p91.Fn817
func Fn817(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1206 github.com/mpyw/gophper-wasm/php/p192.Fn1206
func Fn1206(*base.Module, int32, int32)
//go:linkname Fn1223 github.com/mpyw/gophper-wasm/php/p170.Fn1223
func Fn1223(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1227 github.com/mpyw/gophper-wasm/php/p144.Fn1227
func Fn1227(*base.Module, int32, int32, int32) int32
//go:linkname Fn1348 github.com/mpyw/gophper-wasm/php/p173.Fn1348
func Fn1348(*base.Module, int32, int32, int32) int32
//go:linkname Fn1366 github.com/mpyw/gophper-wasm/php/p165.Fn1366
func Fn1366(*base.Module, int32, int32) int32
//go:linkname Fn1451 github.com/mpyw/gophper-wasm/php/p194.Fn1451
func Fn1451(*base.Module, int32, int32, int32, int32)
//go:linkname Fn1542 github.com/mpyw/gophper-wasm/php/p173.Fn1542
func Fn1542(*base.Module, int32, int32) int32
//go:linkname Fn1545 github.com/mpyw/gophper-wasm/php/p193.Fn1545
func Fn1545(*base.Module, int32, int32, int32) int32
//go:linkname Fn1568 github.com/mpyw/gophper-wasm/php/p195.Fn1568
func Fn1568(*base.Module) int32
//go:linkname Fn1571 github.com/mpyw/gophper-wasm/php/p193.Fn1571
func Fn1571(*base.Module) int32
//go:linkname Fn1626 github.com/mpyw/gophper-wasm/php/p163.Fn1626
func Fn1626(*base.Module, int32, int32, int32) int32
//go:linkname Fn1800 github.com/mpyw/gophper-wasm/php/p195.Fn1800
func Fn1800(*base.Module, int32) int32
//go:linkname Fn2144 github.com/mpyw/gophper-wasm/php/p142.Fn2144
func Fn2144(*base.Module, int32) int32
//go:linkname Fn2365 github.com/mpyw/gophper-wasm/php/p104.Fn2365
func Fn2365(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn2376 github.com/mpyw/gophper-wasm/php/p191.Fn2376
func Fn2376(*base.Module, int32)
//go:linkname Fn2377 github.com/mpyw/gophper-wasm/php/p165.Fn2377
func Fn2377(*base.Module, int32, int32)
//go:linkname Fn2382 github.com/mpyw/gophper-wasm/php/p193.Fn2382
func Fn2382(*base.Module, int32, int32, int32)
//go:linkname Fn2396 github.com/mpyw/gophper-wasm/php/p152.Fn2396
func Fn2396(*base.Module, int32, int32) int32
//go:linkname Fn2691 github.com/mpyw/gophper-wasm/php/p111.Fn2691
func Fn2691(*base.Module, int32, int32, int32, int32)
//go:linkname Fn2994 github.com/mpyw/gophper-wasm/php/p186.Fn2994
func Fn2994(*base.Module, int32, int32, int32) int32
//go:linkname Fn3051 github.com/mpyw/gophper-wasm/php/p157.Fn3051
func Fn3051(*base.Module, int32, int32) int32
//go:linkname Fn3071 github.com/mpyw/gophper-wasm/php/p190.Fn3071
func Fn3071(*base.Module, int32) int32
//go:linkname Fn3072 github.com/mpyw/gophper-wasm/php/p195.Fn3072
func Fn3072(*base.Module, int32)
//go:linkname Fn3092 github.com/mpyw/gophper-wasm/php/p96.Fn3092
func Fn3092(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3119 github.com/mpyw/gophper-wasm/php/p194.Fn3119
func Fn3119(*base.Module, int32, int32, int32)
//go:linkname Fn3358 github.com/mpyw/gophper-wasm/php/p190.Fn3358
func Fn3358(*base.Module, int32, int32, int32)
//go:linkname Fn3535 github.com/mpyw/gophper-wasm/php/p194.Fn3535
func Fn3535(*base.Module, int32, int32) int32
//go:linkname Fn3537 github.com/mpyw/gophper-wasm/php/p194.Fn3537
func Fn3537(*base.Module, int32) int32
//go:linkname Fn3545 github.com/mpyw/gophper-wasm/php/p65.Fn3545
func Fn3545(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3587 github.com/mpyw/gophper-wasm/php/p170.Fn3587
func Fn3587(*base.Module, int32, int32) int32
//go:linkname Fn4144 github.com/mpyw/gophper-wasm/php/p194.Fn4144
func Fn4144(*base.Module, int32, int32, int32)
//go:linkname Fn4233 github.com/mpyw/gophper-wasm/php/p186.Fn4233
func Fn4233(*base.Module)
//go:linkname Fn4234 github.com/mpyw/gophper-wasm/php/p185.Fn4234
func Fn4234(*base.Module)
//go:linkname Fn4363 github.com/mpyw/gophper-wasm/php/p184.Fn4363
func Fn4363(*base.Module, int32, int32)
//go:linkname Fn4373 github.com/mpyw/gophper-wasm/php/p128.Fn4373
func Fn4373(*base.Module, int32, int32, int32, int32)
//go:linkname Fn4406 github.com/mpyw/gophper-wasm/php/p166.Fn4406
func Fn4406(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn4428 github.com/mpyw/gophper-wasm/php/p132.Fn4428
func Fn4428(*base.Module, int32, int32, int32, int32)
//go:linkname Fn4485 github.com/mpyw/gophper-wasm/php/p191.Fn4485
func Fn4485(*base.Module, int32, int32) int32
//go:linkname Fn5446 github.com/mpyw/gophper-wasm/php/p139.Fn5446
func Fn5446(*base.Module, int32, int32, int32)
//go:linkname Fn5449 github.com/mpyw/gophper-wasm/php/p54.Fn5449
func Fn5449(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5450 github.com/mpyw/gophper-wasm/php/p181.Fn5450
func Fn5450(*base.Module, int32, int32, int32)
//go:linkname Fn5463 github.com/mpyw/gophper-wasm/php/p153.Fn5463
func Fn5463(*base.Module, int32, int32) int32
//go:linkname Fn5464 github.com/mpyw/gophper-wasm/php/p155.Fn5464
func Fn5464(*base.Module, int32, int32, int32, int32)
//go:linkname Fn5492 github.com/mpyw/gophper-wasm/php/p195.Fn5492
func Fn5492(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn5914 github.com/mpyw/gophper-wasm/php/p177.Fn5914
func Fn5914(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn6481 github.com/mpyw/gophper-wasm/php/p175.Fn6481
func Fn6481(*base.Module, int32)
//go:linkname Fn6643 github.com/mpyw/gophper-wasm/php/p140.Fn6643
func Fn6643(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6645 github.com/mpyw/gophper-wasm/php/p156.Fn6645
func Fn6645(*base.Module, int32, int32, int32, int32)
//go:linkname Fn6655 github.com/mpyw/gophper-wasm/php/p127.Fn6655
func Fn6655(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn6726 github.com/mpyw/gophper-wasm/php/p150.Fn6726
func Fn6726(*base.Module, int32) int32
//go:linkname Fn6729 github.com/mpyw/gophper-wasm/php/p100.Fn6729
func Fn6729(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn7945 github.com/mpyw/gophper-wasm/php/p109.Fn7945
func Fn7945(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn8044 github.com/mpyw/gophper-wasm/php/p95.Fn8044
func Fn8044(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8167 github.com/mpyw/gophper-wasm/php/p182.Fn8167
func Fn8167(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8210 github.com/mpyw/gophper-wasm/php/p188.Fn8210
func Fn8210(*base.Module, int32, int32, int32) int32
//go:linkname Fn8246 github.com/mpyw/gophper-wasm/php/p174.Fn8246
func Fn8246(*base.Module, int32, int32, int32) int32
//go:linkname Fn8278 github.com/mpyw/gophper-wasm/php/p182.Fn8278
func Fn8278(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8287 github.com/mpyw/gophper-wasm/php/p132.Fn8287
func Fn8287(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn8929 github.com/mpyw/gophper-wasm/php/p45.Fn8929
func Fn8929(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8990 github.com/mpyw/gophper-wasm/php/p190.Fn8990
func Fn8990(*base.Module, int32, int32) int32
//go:linkname Fn9116 github.com/mpyw/gophper-wasm/php/p194.Fn9116
func Fn9116(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9143 github.com/mpyw/gophper-wasm/php/p102.Fn9143
func Fn9143(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9152 github.com/mpyw/gophper-wasm/php/p190.Fn9152
func Fn9152(*base.Module, int32)
//go:linkname Fn9213 github.com/mpyw/gophper-wasm/php/p174.Fn9213
func Fn9213(*base.Module)
//go:linkname Fn9216 github.com/mpyw/gophper-wasm/php/p181.Fn9216
func Fn9216(*base.Module, int32)
//go:linkname Fn9235 github.com/mpyw/gophper-wasm/php/p104.Fn9235
func Fn9235(*base.Module, int32, int32) int32
//go:linkname Fn9242 github.com/mpyw/gophper-wasm/php/p186.Fn9242
func Fn9242(*base.Module, int32) int32
//go:linkname Fn9243 github.com/mpyw/gophper-wasm/php/p182.Fn9243
func Fn9243(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9251 github.com/mpyw/gophper-wasm/php/p188.Fn9251
func Fn9251(*base.Module, int32) int32
//go:linkname Fn9256 github.com/mpyw/gophper-wasm/php/p155.Fn9256
func Fn9256(*base.Module, int32) int32
//go:linkname Fn9271 github.com/mpyw/gophper-wasm/php/p193.Fn9271
func Fn9271(*base.Module) int32
//go:linkname Fn9443 github.com/mpyw/gophper-wasm/php/p89.Fn9443
func Fn9443(*base.Module, int32)
//go:linkname Fn9463 github.com/mpyw/gophper-wasm/php/p179.Fn9463
func Fn9463(*base.Module) int32
//go:linkname Fn9464 github.com/mpyw/gophper-wasm/php/p179.Fn9464
func Fn9464(*base.Module) int32
//go:linkname Fn9465 github.com/mpyw/gophper-wasm/php/p179.Fn9465
func Fn9465(*base.Module) int32
//go:linkname Fn9467 github.com/mpyw/gophper-wasm/php/p179.Fn9467
func Fn9467(*base.Module) int32
//go:linkname Fn9468 github.com/mpyw/gophper-wasm/php/p179.Fn9468
func Fn9468(*base.Module) int32
//go:linkname Fn9486 github.com/mpyw/gophper-wasm/php/p181.Fn9486
func Fn9486(*base.Module, int32)
//go:linkname Fn9490 github.com/mpyw/gophper-wasm/php/p164.Fn9490
func Fn9490(*base.Module, int32) int32
//go:linkname Fn9491 github.com/mpyw/gophper-wasm/php/p80.Fn9491
func Fn9491(*base.Module, int32, int32) int32
//go:linkname Fn9497 github.com/mpyw/gophper-wasm/php/p92.Fn9497
func Fn9497(*base.Module, int32, int32) int32
//go:linkname Fn9499 github.com/mpyw/gophper-wasm/php/p188.Fn9499
func Fn9499(*base.Module, int32) int32
//go:linkname Fn9500 github.com/mpyw/gophper-wasm/php/p188.Fn9500
func Fn9500(*base.Module, int32, int32) int32
//go:linkname Fn9502 github.com/mpyw/gophper-wasm/php/p193.Fn9502
func Fn9502(*base.Module, int32) int32
//go:linkname Fn9519 github.com/mpyw/gophper-wasm/php/p185.Fn9519
func Fn9519(*base.Module, int32, int32) int32
//go:linkname Fn9528 github.com/mpyw/gophper-wasm/php/p187.Fn9528
func Fn9528(*base.Module)
//go:linkname Fn9529 github.com/mpyw/gophper-wasm/php/p179.Fn9529
func Fn9529(*base.Module, int32, int32)
//go:linkname Fn9530 github.com/mpyw/gophper-wasm/php/p163.Fn9530
func Fn9530(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9537 github.com/mpyw/gophper-wasm/php/p191.Fn9537
func Fn9537(*base.Module, int32, int32, int32)
//go:linkname Fn9538 github.com/mpyw/gophper-wasm/php/p191.Fn9538
func Fn9538(*base.Module, int32, int32, int32)
//go:linkname Fn9541 github.com/mpyw/gophper-wasm/php/p191.Fn9541
func Fn9541(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9547 github.com/mpyw/gophper-wasm/php/p193.Fn9547
func Fn9547(*base.Module, int32, int32) int32
//go:linkname Fn9553 github.com/mpyw/gophper-wasm/php/p193.Fn9553
func Fn9553(*base.Module, int32, int32, int32) int32
//go:linkname Fn9565 github.com/mpyw/gophper-wasm/php/p194.Fn9565
func Fn9565(*base.Module, int32, int32, int32) int32
//go:linkname Fn9566 github.com/mpyw/gophper-wasm/php/p175.Fn9566
func Fn9566(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9574 github.com/mpyw/gophper-wasm/php/p129.Fn9574
func Fn9574(*base.Module, int32, int32) int32
//go:linkname Fn9585 github.com/mpyw/gophper-wasm/php/p193.Fn9585
func Fn9585(*base.Module, int32, int32, int32)
//go:linkname Fn9593 github.com/mpyw/gophper-wasm/php/p194.Fn9593
func Fn9593(*base.Module, int32, int32)
//go:linkname Fn9596 github.com/mpyw/gophper-wasm/php/p193.Fn9596
func Fn9596(*base.Module, int32, int32)
//go:linkname Fn9597 github.com/mpyw/gophper-wasm/php/p186.Fn9597
func Fn9597(*base.Module, int32, int32)
//go:linkname Fn9600 github.com/mpyw/gophper-wasm/php/p182.Fn9600
func Fn9600(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9603 github.com/mpyw/gophper-wasm/php/p172.Fn9603
func Fn9603(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9628 github.com/mpyw/gophper-wasm/php/p110.Fn9628
func Fn9628(*base.Module, int32)
//go:linkname Fn9633 github.com/mpyw/gophper-wasm/php/p184.Fn9633
func Fn9633(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9856 github.com/mpyw/gophper-wasm/php/p194.Fn9856
func Fn9856(*base.Module, int32) int32
//go:linkname Fn9858 github.com/mpyw/gophper-wasm/php/p169.Fn9858
func Fn9858(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9860 github.com/mpyw/gophper-wasm/php/p192.Fn9860
func Fn9860(*base.Module, int32) int32
//go:linkname Fn10008 github.com/mpyw/gophper-wasm/php/p189.Fn10008
func Fn10008(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn10039 github.com/mpyw/gophper-wasm/php/p174.Fn10039
func Fn10039(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn10041 github.com/mpyw/gophper-wasm/php/p156.Fn10041
func Fn10041(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn10063 github.com/mpyw/gophper-wasm/php/p185.Fn10063
func Fn10063(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn10099 github.com/mpyw/gophper-wasm/php/p195.Fn10099
func Fn10099(*base.Module, int32)
//go:linkname Fn10101 github.com/mpyw/gophper-wasm/php/p195.Fn10101
func Fn10101(*base.Module, int32)
//go:linkname Fn10127 github.com/mpyw/gophper-wasm/php/p175.Fn10127
func Fn10127(*base.Module, int32, int32) int32
//go:linkname Fn10394 github.com/mpyw/gophper-wasm/php/p103.Fn10394
func Fn10394(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11215 github.com/mpyw/gophper-wasm/php/p123.Fn11215
func Fn11215(*base.Module, int32)
//go:linkname Fn11225 github.com/mpyw/gophper-wasm/php/p191.Fn11225
func Fn11225(*base.Module, int32)
//go:linkname Fn11228 github.com/mpyw/gophper-wasm/php/p145.Fn11228
func Fn11228(*base.Module, int32, int32)
//go:linkname Fn11258 github.com/mpyw/gophper-wasm/php/p152.Fn11258
func Fn11258(*base.Module, int32, int32, int32) int32
//go:linkname Fn11260 github.com/mpyw/gophper-wasm/php/p181.Fn11260
func Fn11260(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11261 github.com/mpyw/gophper-wasm/php/p191.Fn11261
func Fn11261(*base.Module) int32
//go:linkname Fn11264 github.com/mpyw/gophper-wasm/php/p157.Fn11264
func Fn11264(*base.Module, int32) int32
//go:linkname Fn11270 github.com/mpyw/gophper-wasm/php/p189.Fn11270
func Fn11270(*base.Module, int32)
//go:linkname Fn11286 github.com/mpyw/gophper-wasm/php/p36.Fn11286
func Fn11286(*base.Module, int32) int32
//go:linkname Fn11291 github.com/mpyw/gophper-wasm/php/p155.Fn11291
func Fn11291(*base.Module, int32, int32, int32) int32
//go:linkname Fn11300 github.com/mpyw/gophper-wasm/php/p145.Fn11300
func Fn11300(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn11308 github.com/mpyw/gophper-wasm/php/p98.Fn11308
func Fn11308(*base.Module, int32, int32) int32
//go:linkname Fn11312 github.com/mpyw/gophper-wasm/php/p119.Fn11312
func Fn11312(*base.Module, int32, int32) int32
//go:linkname Fn11320 github.com/mpyw/gophper-wasm/php/p96.Fn11320
func Fn11320(*base.Module, int32)
//go:linkname Fn11322 github.com/mpyw/gophper-wasm/php/p122.Fn11322
func Fn11322(*base.Module, int32)
//go:linkname Fn11325 github.com/mpyw/gophper-wasm/php/p102.Fn11325
func Fn11325(*base.Module, int32, int32)
//go:linkname Fn11328 github.com/mpyw/gophper-wasm/php/p167.Fn11328
func Fn11328(*base.Module, int32, int32, int32)
//go:linkname Fn11333 github.com/mpyw/gophper-wasm/php/p186.Fn11333
func Fn11333(*base.Module, int32, int32) int32
//go:linkname Fn11440 github.com/mpyw/gophper-wasm/php/p171.Fn11440
func Fn11440(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn11505 github.com/mpyw/gophper-wasm/php/p194.Fn11505
func Fn11505(*base.Module, int32)
//go:linkname Fn11507 github.com/mpyw/gophper-wasm/php/p185.Fn11507
func Fn11507(*base.Module, int32)
//go:linkname Fn11511 github.com/mpyw/gophper-wasm/php/p168.Fn11511
func Fn11511(*base.Module, int32, int32, int32) int32
//go:linkname Fn11512 github.com/mpyw/gophper-wasm/php/p165.Fn11512
func Fn11512(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn11523 github.com/mpyw/gophper-wasm/php/p183.Fn11523
func Fn11523(*base.Module, int32, int32, int32)
//go:linkname Fn11528 github.com/mpyw/gophper-wasm/php/p192.Fn11528
func Fn11528(*base.Module, int32, int32, int32)
//go:linkname Fn11544 github.com/mpyw/gophper-wasm/php/p194.Fn11544
func Fn11544(*base.Module, int32) int32
//go:linkname Fn11583 github.com/mpyw/gophper-wasm/php/p132.Fn11583
func Fn11583(*base.Module, int32, int32, int32) int32
//go:linkname Fn11590 github.com/mpyw/gophper-wasm/php/p113.Fn11590
func Fn11590(*base.Module, int32, int32) int32
//go:linkname Fn11600 github.com/mpyw/gophper-wasm/php/p166.Fn11600
func Fn11600(*base.Module, int32)
//go:linkname Fn11604 github.com/mpyw/gophper-wasm/php/p148.Fn11604
func Fn11604(*base.Module, int32)
//go:linkname Fn11650 github.com/mpyw/gophper-wasm/php/p124.Fn11650
func Fn11650(*base.Module, int32) int32
//go:linkname Fn11655 github.com/mpyw/gophper-wasm/php/p124.Fn11655
func Fn11655(*base.Module, int32) int32
//go:linkname Fn11656 github.com/mpyw/gophper-wasm/php/p101.Fn11656
func Fn11656(*base.Module, int32, int32, int32) int32
//go:linkname Fn11660 github.com/mpyw/gophper-wasm/php/p106.Fn11660
func Fn11660(*base.Module, int32, int32, int32) int32
//go:linkname Fn11661 github.com/mpyw/gophper-wasm/php/p105.Fn11661
func Fn11661(*base.Module, int32, int32, int32) int32
//go:linkname Fn11666 github.com/mpyw/gophper-wasm/php/p145.Fn11666
func Fn11666(*base.Module, int32, int32, int32) int32
//go:linkname Fn11668 github.com/mpyw/gophper-wasm/php/p176.Fn11668
func Fn11668(*base.Module, int32) int32
//go:linkname Fn11672 github.com/mpyw/gophper-wasm/php/p117.Fn11672
func Fn11672(*base.Module, int32, int32, int32) int32
//go:linkname Fn11673 github.com/mpyw/gophper-wasm/php/p119.Fn11673
func Fn11673(*base.Module, int32, int32, int32) int32
//go:linkname Fn11674 github.com/mpyw/gophper-wasm/php/p119.Fn11674
func Fn11674(*base.Module, int32, int32, int32) int32
//go:linkname Fn11675 github.com/mpyw/gophper-wasm/php/p143.Fn11675
func Fn11675(*base.Module, int32, int32, int32) int32
//go:linkname Fn11676 github.com/mpyw/gophper-wasm/php/p143.Fn11676
func Fn11676(*base.Module, int32, int32, int32) int32
//go:linkname Fn11678 github.com/mpyw/gophper-wasm/php/p188.Fn11678
func Fn11678(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn11745 github.com/mpyw/gophper-wasm/php/p179.Fn11745
func Fn11745(*base.Module, int32, int32, int32) int32
//go:linkname Fn11774 github.com/mpyw/gophper-wasm/php/p195.Fn11774
func Fn11774(*base.Module, int32) int32
//go:linkname Fn11775 github.com/mpyw/gophper-wasm/php/p165.Fn11775
func Fn11775(*base.Module, int32, int32) int32
//go:linkname Fn11789 github.com/mpyw/gophper-wasm/php/p39.Fn11789
func Fn11789(*base.Module, int32, int32) float64
//go:linkname Fn11802 github.com/mpyw/gophper-wasm/php/p102.Fn11802
func Fn11802(*base.Module, float64, int32, int32, int32, int32) int32
//go:linkname Fn11804 github.com/mpyw/gophper-wasm/php/p193.Fn11804
func Fn11804(*base.Module, int32)
//go:linkname Fn11805 github.com/mpyw/gophper-wasm/php/p185.Fn11805
func Fn11805(*base.Module, int32)
//go:linkname Fn11872 github.com/mpyw/gophper-wasm/php/p192.Fn11872
func Fn11872(*base.Module, int32, int32, int32)
//go:linkname Fn11878 github.com/mpyw/gophper-wasm/php/p178.Fn11878
func Fn11878(*base.Module, int32, int32, int32)
//go:linkname Fn11880 github.com/mpyw/gophper-wasm/php/p187.Fn11880
func Fn11880(*base.Module, int32, int32)
//go:linkname Fn11882 github.com/mpyw/gophper-wasm/php/p187.Fn11882
func Fn11882(*base.Module, int32, int32)
//go:linkname Fn11886 github.com/mpyw/gophper-wasm/php/p181.Fn11886
func Fn11886(*base.Module) int32
//go:linkname Fn11959 github.com/mpyw/gophper-wasm/php/p195.Fn11959
func Fn11959(*base.Module) int32
//go:linkname Fn11970 github.com/mpyw/gophper-wasm/php/p192.Fn11970
func Fn11970(*base.Module, int32, int32, int32)
//go:linkname Fn12018 github.com/mpyw/gophper-wasm/php/p146.Fn12018
func Fn12018(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12024 github.com/mpyw/gophper-wasm/php/p165.Fn12024
func Fn12024(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12027 github.com/mpyw/gophper-wasm/php/p161.Fn12027
func Fn12027(*base.Module, int32, int32, int32) int32
//go:linkname Fn12030 github.com/mpyw/gophper-wasm/php/p147.Fn12030
func Fn12030(*base.Module, int32) int32
//go:linkname Fn12042 github.com/mpyw/gophper-wasm/php/p128.Fn12042
func Fn12042(*base.Module, int32, int32, int32) int32
//go:linkname Fn12062 github.com/mpyw/gophper-wasm/php/p166.Fn12062
func Fn12062(*base.Module, int32, int32) int32
//go:linkname Fn12123 github.com/mpyw/gophper-wasm/php/p190.Fn12123
func Fn12123(*base.Module, int32, int64)
//go:linkname Fn12139 github.com/mpyw/gophper-wasm/php/p133.Fn12139
func Fn12139(*base.Module, int32) int64
//go:linkname Fn12140 github.com/mpyw/gophper-wasm/php/p182.Fn12140
func Fn12140(*base.Module, int32, int32)
//go:linkname Fn12165 github.com/mpyw/gophper-wasm/php/p194.Fn12165
func Fn12165(*base.Module, int32, int32)
//go:linkname Fn12170 github.com/mpyw/gophper-wasm/php/p136.Fn12170
func Fn12170(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12199 github.com/mpyw/gophper-wasm/php/p184.Fn12199
func Fn12199(*base.Module, int32) int32
//go:linkname Fn12201 github.com/mpyw/gophper-wasm/php/p190.Fn12201
func Fn12201(*base.Module, int32) int32
//go:linkname Fn12202 github.com/mpyw/gophper-wasm/php/p191.Fn12202
func Fn12202(*base.Module, int32)
//go:linkname Fn12220 github.com/mpyw/gophper-wasm/php/p184.Fn12220
func Fn12220(*base.Module, int32)
//go:linkname Fn12269 github.com/mpyw/gophper-wasm/php/p141.Fn12269
func Fn12269(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn12287 github.com/mpyw/gophper-wasm/php/p171.Fn12287
func Fn12287(*base.Module, int32, int32)
//go:linkname Fn12291 github.com/mpyw/gophper-wasm/php/p157.Fn12291
func Fn12291(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn12292 github.com/mpyw/gophper-wasm/php/p166.Fn12292
func Fn12292(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn12300 github.com/mpyw/gophper-wasm/php/p163.Fn12300
func Fn12300(*base.Module, int32, int32, int32)
//go:linkname Fn12319 github.com/mpyw/gophper-wasm/php/p122.Fn12319
func Fn12319(*base.Module, int32) int32
//go:linkname Fn12393 github.com/mpyw/gophper-wasm/php/p193.Fn12393
func Fn12393(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12396 github.com/mpyw/gophper-wasm/php/p183.Fn12396
func Fn12396(*base.Module, int32, int32, int32)
//go:linkname Fn12398 github.com/mpyw/gophper-wasm/php/p170.Fn12398
func Fn12398(*base.Module, int32) int32
//go:linkname Fn12401 github.com/mpyw/gophper-wasm/php/p141.Fn12401
func Fn12401(*base.Module, int32)
//go:linkname Fn12422 github.com/mpyw/gophper-wasm/php/p115.Fn12422
func Fn12422(*base.Module, int32)
//go:linkname Fn12484 github.com/mpyw/gophper-wasm/php/p64.Fn12484
func Fn12484(*base.Module, int32)
//go:linkname Fn12487 github.com/mpyw/gophper-wasm/php/p178.Fn12487
func Fn12487(*base.Module, int32, int32)
//go:linkname Fn12539 github.com/mpyw/gophper-wasm/php/p194.Fn12539
func Fn12539(*base.Module, int32, int32) int32
//go:linkname Fn12589 github.com/mpyw/gophper-wasm/php/p186.Fn12589
func Fn12589(*base.Module, int32)
//go:linkname Fn12653 github.com/mpyw/gophper-wasm/php/p156.Fn12653
func Fn12653(*base.Module, int32, int32, int32) int32
//go:linkname Fn12663 github.com/mpyw/gophper-wasm/php/p177.Fn12663
func Fn12663(*base.Module, int32) int32
//go:linkname Fn12685 github.com/mpyw/gophper-wasm/php/p193.Fn12685
func Fn12685(*base.Module, int32, int32) int32
//go:linkname Fn12686 github.com/mpyw/gophper-wasm/php/p169.Fn12686
func Fn12686(*base.Module, int32, int32)
//go:linkname Fn12689 github.com/mpyw/gophper-wasm/php/p188.Fn12689
func Fn12689(*base.Module, int32) int32
//go:linkname Fn12703 github.com/mpyw/gophper-wasm/php/p169.Fn12703
func Fn12703(*base.Module, int32, int32) int32
//go:linkname Fn12711 github.com/mpyw/gophper-wasm/php/p189.Fn12711
func Fn12711(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12797 github.com/mpyw/gophper-wasm/php/p141.Fn12797
func Fn12797(*base.Module, int32) int32
//go:linkname Fn12997 github.com/mpyw/gophper-wasm/php/p131.Fn12997
func Fn12997(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn13005 github.com/mpyw/gophper-wasm/php/p78.Fn13005
func Fn13005(*base.Module, int32, int32, int32) int32
//go:linkname Fn13006 github.com/mpyw/gophper-wasm/php/p114.Fn13006
func Fn13006(*base.Module, int32, int32, int32)
//go:linkname Fn13035 github.com/mpyw/gophper-wasm/php/p175.Fn13035
func Fn13035(*base.Module, int32, int32, int32) int32
//go:linkname Fn13124 github.com/mpyw/gophper-wasm/php/p25.Fn13124
func Fn13124(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn13250 github.com/mpyw/gophper-wasm/php/p175.Fn13250
func Fn13250(*base.Module, int32, int32, int32) int32
//go:linkname Fn13253 github.com/mpyw/gophper-wasm/php/p190.Fn13253
func Fn13253(*base.Module, int32) int32
//go:linkname Fn13491 github.com/mpyw/gophper-wasm/php/p177.Fn13491
func Fn13491(*base.Module, int32, int32, int32) int32
//go:linkname Fn13760 github.com/mpyw/gophper-wasm/php/p192.Fn13760
func Fn13760(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn13848 github.com/mpyw/gophper-wasm/php/p181.Fn13848
func Fn13848(*base.Module, int32, int32) int32
//go:linkname Fn13998 github.com/mpyw/gophper-wasm/php/p185.Fn13998
func Fn13998(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn14021 github.com/mpyw/gophper-wasm/php/p125.Fn14021
func Fn14021(*base.Module, int32, int32, int32) int32
//go:linkname Fn14113 github.com/mpyw/gophper-wasm/php/p186.Fn14113
func Fn14113(*base.Module, int32)
//go:linkname Fn14135 github.com/mpyw/gophper-wasm/php/p189.Fn14135
func Fn14135(*base.Module, int32, int32, int32)
//go:linkname Fn14188 github.com/mpyw/gophper-wasm/php/p195.Fn14188
func Fn14188(*base.Module, int32, int32, int32) int32
//go:linkname Fn14193 github.com/mpyw/gophper-wasm/php/p194.Fn14193
func Fn14193(*base.Module, int32, int32)
//go:linkname Fn14198 github.com/mpyw/gophper-wasm/php/p192.Fn14198
func Fn14198(*base.Module, int32) int32
//go:linkname Fn14223 github.com/mpyw/gophper-wasm/php/p195.Fn14223
func Fn14223(*base.Module, int32)
//go:linkname Fn14304 github.com/mpyw/gophper-wasm/php/p167.Fn14304
func Fn14304(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn14309 github.com/mpyw/gophper-wasm/php/p192.Fn14309
func Fn14309(*base.Module, int32, int32, int32) int32
//go:linkname Fn14342 github.com/mpyw/gophper-wasm/php/p181.Fn14342
func Fn14342(*base.Module, int32) int32
//go:linkname Fn14382 github.com/mpyw/gophper-wasm/php/p193.Fn14382
func Fn14382(*base.Module) int32
//go:linkname Fn14383 github.com/mpyw/gophper-wasm/php/p158.Fn14383
func Fn14383(*base.Module, int32)
//go:linkname Fn14384 github.com/mpyw/gophper-wasm/php/p172.Fn14384
func Fn14384(*base.Module, int32)
//go:linkname Fn14386 github.com/mpyw/gophper-wasm/php/p125.Fn14386
func Fn14386(*base.Module, int32) int32
//go:linkname Fn14399 github.com/mpyw/gophper-wasm/php/p58.Fn14399
func Fn14399(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn14404 github.com/mpyw/gophper-wasm/php/p187.Fn14404
func Fn14404(*base.Module, int32)
//go:linkname Fn14406 github.com/mpyw/gophper-wasm/php/p189.Fn14406
func Fn14406(*base.Module, int32)
//go:linkname Fn14407 github.com/mpyw/gophper-wasm/php/p194.Fn14407
func Fn14407(*base.Module) int32
//go:linkname Fn14415 github.com/mpyw/gophper-wasm/php/p192.Fn14415
func Fn14415(*base.Module, int32, int32) int32
//go:linkname Fn14450 github.com/mpyw/gophper-wasm/php/p143.Fn14450
func Fn14450(*base.Module, int32, int32, int32) int32
//go:linkname Fn14486 github.com/mpyw/gophper-wasm/php/p192.Fn14486
func Fn14486(*base.Module, int32, int32, int32) int32
//go:linkname Fn14496 github.com/mpyw/gophper-wasm/php/p137.Fn14496
func Fn14496(*base.Module, int32, int32) int32
//go:linkname Fn14748 github.com/mpyw/gophper-wasm/php/p154.Fn14748
func Fn14748(*base.Module, int32, int32, int32) int32
//go:linkname Fn14853 github.com/mpyw/gophper-wasm/php/p179.Fn14853
func Fn14853(*base.Module, int32)
//go:linkname Fn14854 github.com/mpyw/gophper-wasm/php/p192.Fn14854
func Fn14854(*base.Module, int32)
//go:linkname Fn15013 github.com/mpyw/gophper-wasm/php/p175.Fn15013
func Fn15013(*base.Module)
//go:linkname Fn15016 github.com/mpyw/gophper-wasm/php/p195.Fn15016
func Fn15016(*base.Module) int32
//go:linkname Fn15021 github.com/mpyw/gophper-wasm/php/p179.Fn15021
func Fn15021(*base.Module, int32) int32
//go:linkname Fn15026 github.com/mpyw/gophper-wasm/php/p49.Fn15026
func Fn15026(*base.Module)
//go:linkname Fn15027 github.com/mpyw/gophper-wasm/php/p49.Fn15027
func Fn15027(*base.Module, int32, int32, int32)
//go:linkname Fn15028 github.com/mpyw/gophper-wasm/php/p49.Fn15028
func Fn15028(*base.Module, int32, int32, int32, int32)
//go:linkname Fn15089 github.com/mpyw/gophper-wasm/php/p195.Fn15089
func Fn15089(*base.Module, int32, int32) int32
//go:linkname Fn15090 github.com/mpyw/gophper-wasm/php/p109.Fn15090
func Fn15090(*base.Module, int32, int32, int32) int32
//go:linkname Fn15168 github.com/mpyw/gophper-wasm/php/p192.Fn15168
func Fn15168(*base.Module, int32, int32) int32
//go:linkname Fn15175 github.com/mpyw/gophper-wasm/php/p195.Fn15175
func Fn15175(*base.Module, int32) int32
//go:linkname Fn15185 github.com/mpyw/gophper-wasm/php/p185.Fn15185
func Fn15185(*base.Module, int32, int32) int32
//go:linkname Fn15325 github.com/mpyw/gophper-wasm/php/p193.Fn15325
func Fn15325(*base.Module, int32, int32, int32) int32
//go:linkname Fn15406 github.com/mpyw/gophper-wasm/php/p174.Fn15406
func Fn15406(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn15407 github.com/mpyw/gophper-wasm/php/p143.Fn15407
func Fn15407(*base.Module, int32, int32)
//go:linkname Fn15434 github.com/mpyw/gophper-wasm/php/p153.Fn15434
func Fn15434(*base.Module, int32, int32)
//go:linkname Fn15437 github.com/mpyw/gophper-wasm/php/p179.Fn15437
func Fn15437(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn15488 github.com/mpyw/gophper-wasm/php/p195.Fn15488
func Fn15488(*base.Module, int32) int32
//go:linkname Fn15528 github.com/mpyw/gophper-wasm/php/p192.Fn15528
func Fn15528(*base.Module, int32)
//go:linkname Fn15588 github.com/mpyw/gophper-wasm/php/p193.Fn15588
func Fn15588(*base.Module, int32) int32
//go:linkname Fn15590 github.com/mpyw/gophper-wasm/php/p61.Fn15590
func Fn15590(*base.Module, int32, int32, int32) int32
//go:linkname Fn15591 github.com/mpyw/gophper-wasm/php/p173.Fn15591
func Fn15591(*base.Module, int32, int32) int32
//go:linkname Fn15665 github.com/mpyw/gophper-wasm/php/p190.Fn15665
func Fn15665(*base.Module, int32)
//go:linkname Fn15671 github.com/mpyw/gophper-wasm/php/p168.Fn15671
func Fn15671(*base.Module, int32) int32
//go:linkname Fn15674 github.com/mpyw/gophper-wasm/php/p192.Fn15674
func Fn15674(*base.Module, int32) int32
//go:linkname Fn15676 github.com/mpyw/gophper-wasm/php/p195.Fn15676
func Fn15676(*base.Module, int32) int32
//go:linkname Fn15699 github.com/mpyw/gophper-wasm/php/p195.Fn15699
func Fn15699(*base.Module, int32) int32
//go:linkname Fn15704 github.com/mpyw/gophper-wasm/php/p193.Fn15704
func Fn15704(*base.Module, int32, int32) int32
//go:linkname Fn15710 github.com/mpyw/gophper-wasm/php/p195.Fn15710
func Fn15710(*base.Module, int32, int32, int32) int32
//go:linkname Fn15712 github.com/mpyw/gophper-wasm/php/p188.Fn15712
func Fn15712(*base.Module, int32)
//go:linkname Fn15802 github.com/mpyw/gophper-wasm/php/p186.Fn15802
func Fn15802(*base.Module, int32)
//go:linkname Fn15806 github.com/mpyw/gophper-wasm/php/p186.Fn15806
func Fn15806(*base.Module, int32, int32)
//go:linkname Fn15853 github.com/mpyw/gophper-wasm/php/p170.Fn15853
func Fn15853(*base.Module, int32, int32) int32
//go:linkname Fn15854 github.com/mpyw/gophper-wasm/php/p112.Fn15854
func Fn15854(*base.Module, int32) int32
//go:linkname Fn15868 github.com/mpyw/gophper-wasm/php/p195.Fn15868
func Fn15868(*base.Module, int32) int32
//go:linkname Fn15875 github.com/mpyw/gophper-wasm/php/p194.Fn15875
func Fn15875(*base.Module, int32, int32) int32
//go:linkname Fn15879 github.com/mpyw/gophper-wasm/php/p151.Fn15879
func Fn15879(*base.Module, int32, int32, int32)
//go:linkname Fn15905 github.com/mpyw/gophper-wasm/php/p49.Fn15905
func Fn15905(*base.Module, int32, int32, int32) int32
//go:linkname Fn15906 github.com/mpyw/gophper-wasm/php/p49.Fn15906
func Fn15906(*base.Module, int32, int32, int32) int32
//go:linkname Fn15907 github.com/mpyw/gophper-wasm/php/p49.Fn15907
func Fn15907(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn15908 github.com/mpyw/gophper-wasm/php/p192.Fn15908
func Fn15908(*base.Module, int32, int32, int32)
//go:linkname Fn15910 github.com/mpyw/gophper-wasm/php/p191.Fn15910
func Fn15910(*base.Module, int32, int32, int32, int32)
//go:linkname Fn15911 github.com/mpyw/gophper-wasm/php/p193.Fn15911
func Fn15911(*base.Module, int32, int32)
//go:linkname Fn15919 github.com/mpyw/gophper-wasm/php/p193.Fn15919
func Fn15919(*base.Module, int32, int32, int32) int32
//go:linkname Fn15922 github.com/mpyw/gophper-wasm/php/p193.Fn15922
func Fn15922(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn15938 github.com/mpyw/gophper-wasm/php/p181.Fn15938
func Fn15938(*base.Module, int32, int32) int32
//go:linkname Fn15939 github.com/mpyw/gophper-wasm/php/p194.Fn15939
func Fn15939(*base.Module, int32) int32
//go:linkname Fn15949 github.com/mpyw/gophper-wasm/php/p163.Fn15949
func Fn15949(*base.Module, int32, int64, int32) int32
//go:linkname Fn15952 github.com/mpyw/gophper-wasm/php/p168.Fn15952
func Fn15952(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn15956 github.com/mpyw/gophper-wasm/php/p192.Fn15956
func Fn15956(*base.Module) int32
//go:linkname Fn15957 github.com/mpyw/gophper-wasm/php/p191.Fn15957
func Fn15957(*base.Module, int32)
//go:linkname Fn15966 github.com/mpyw/gophper-wasm/php/p122.Fn15966
func Fn15966(*base.Module, int32) int32
//go:linkname Fn15969 github.com/mpyw/gophper-wasm/php/p194.Fn15969
func Fn15969(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn15974 github.com/mpyw/gophper-wasm/php/p139.Fn15974
func Fn15974(*base.Module, int32, int32) int32
//go:linkname Fn15976 github.com/mpyw/gophper-wasm/php/p155.Fn15976
func Fn15976(*base.Module, int32, int32) int32
//go:linkname Fn15981 github.com/mpyw/gophper-wasm/php/p150.Fn15981
func Fn15981(*base.Module, int32, int32) int32
//go:linkname Fn15988 github.com/mpyw/gophper-wasm/php/p177.Fn15988
func Fn15988(*base.Module, int32, int32) int32
//go:linkname Fn15999 github.com/mpyw/gophper-wasm/php/p195.Fn15999
func Fn15999(*base.Module, int32, int32) int32
//go:linkname Fn16007 github.com/mpyw/gophper-wasm/php/p181.Fn16007
func Fn16007(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn16008 github.com/mpyw/gophper-wasm/php/p195.Fn16008
func Fn16008(*base.Module, int32, int32) int32
//go:linkname Fn16015 github.com/mpyw/gophper-wasm/php/p187.Fn16015
func Fn16015(*base.Module, int32)
//go:linkname Fn16042 github.com/mpyw/gophper-wasm/php/p155.Fn16042
func Fn16042(*base.Module, int32)
//go:linkname Fn16108 github.com/mpyw/gophper-wasm/php/p194.Fn16108
func Fn16108(*base.Module) int32
//go:linkname Fn16134 github.com/mpyw/gophper-wasm/php/p172.Fn16134
func Fn16134(*base.Module, int32) int32
//go:linkname Fn16136 github.com/mpyw/gophper-wasm/php/p195.Fn16136
func Fn16136(*base.Module, int32) int32
//go:linkname Fn16138 github.com/mpyw/gophper-wasm/php/p174.Fn16138
func Fn16138(*base.Module, int32, int32) int32
//go:linkname Fn16139 github.com/mpyw/gophper-wasm/php/p173.Fn16139
func Fn16139(*base.Module, int32) int32
//go:linkname Fn16143 github.com/mpyw/gophper-wasm/php/p118.Fn16143
func Fn16143(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn16144 github.com/mpyw/gophper-wasm/php/p172.Fn16144
func Fn16144(*base.Module, int32) int32
//go:linkname Fn16348 github.com/mpyw/gophper-wasm/php/p190.Fn16348
func Fn16348(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn16356 github.com/mpyw/gophper-wasm/php/p176.Fn16356
func Fn16356(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn16364 github.com/mpyw/gophper-wasm/php/p193.Fn16364
func Fn16364(*base.Module, int32) int32
//go:linkname Fn16370 github.com/mpyw/gophper-wasm/php/p183.Fn16370
func Fn16370(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn16371 github.com/mpyw/gophper-wasm/php/p190.Fn16371
func Fn16371(*base.Module, int32)
//go:linkname Fn16379 github.com/mpyw/gophper-wasm/php/p172.Fn16379
func Fn16379(*base.Module, int32, int32, int32) int32
//go:linkname Fn16415 github.com/mpyw/gophper-wasm/php/p195.Fn16415
func Fn16415(*base.Module, int32, int32, int32) int32
//go:linkname Fn16430 github.com/mpyw/gophper-wasm/php/p151.Fn16430
func Fn16430(*base.Module, int32, int32) int32
//go:linkname Fn16445 github.com/mpyw/gophper-wasm/php/p174.Fn16445
func Fn16445(*base.Module, int32)
//go:linkname Fn16467 github.com/mpyw/gophper-wasm/php/p193.Fn16467
func Fn16467(*base.Module, int32, int32) int32
//go:linkname Fn16511 github.com/mpyw/gophper-wasm/php/p194.Fn16511
func Fn16511(*base.Module) int32
//go:linkname Fn16522 github.com/mpyw/gophper-wasm/php/p195.Fn16522
func Fn16522(*base.Module, int32, int32) int32
//go:linkname Fn16524 github.com/mpyw/gophper-wasm/php/p49.Fn16524
func Fn16524(*base.Module, int32, int32) int32
//go:linkname Fn16530 github.com/mpyw/gophper-wasm/php/p181.Fn16530
func Fn16530(*base.Module, int32, int32, int32) int32
//go:linkname Fn16531 github.com/mpyw/gophper-wasm/php/p192.Fn16531
func Fn16531(*base.Module, int32)
//go:linkname Fn16903 github.com/mpyw/gophper-wasm/php/p174.Fn16903
func Fn16903(*base.Module, int32, int32) int32
//go:linkname Fn16954 github.com/mpyw/gophper-wasm/php/p169.Fn16954
func Fn16954(*base.Module, int32, int32, int32) int32
//go:linkname Fn17053 github.com/mpyw/gophper-wasm/php/p195.Fn17053
func Fn17053(*base.Module, int32, int32) int32
//go:linkname Fn17074 github.com/mpyw/gophper-wasm/php/p159.Fn17074
func Fn17074(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn17263 github.com/mpyw/gophper-wasm/php/p129.Fn17263
func Fn17263(*base.Module, int32, int32) int32
//go:linkname Fn17627 github.com/mpyw/gophper-wasm/php/p127.Fn17627
func Fn17627(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn17750 github.com/mpyw/gophper-wasm/php/p53.Fn17750
func Fn17750(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn18714 github.com/mpyw/gophper-wasm/php/p156.Fn18714
func Fn18714(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn18720 github.com/mpyw/gophper-wasm/php/p128.Fn18720
func Fn18720(*base.Module, int32, int32) int32
//go:linkname Fn19296 github.com/mpyw/gophper-wasm/php/p121.Fn19296
func Fn19296(*base.Module, int32) int32
//go:linkname Fn19447 github.com/mpyw/gophper-wasm/php/p139.Fn19447
func Fn19447(*base.Module, int32, int32) int32
//go:linkname Fn19746 github.com/mpyw/gophper-wasm/php/p104.Fn19746
func Fn19746(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn19918 github.com/mpyw/gophper-wasm/php/p19.Fn19918
func Fn19918(*base.Module, int32, int32, int32)
//go:linkname Fn19921 github.com/mpyw/gophper-wasm/php/p97.Fn19921
func Fn19921(*base.Module, int32)
//go:linkname Fn19923 github.com/mpyw/gophper-wasm/php/p187.Fn19923
func Fn19923(*base.Module, int32, int32)
//go:linkname Fn19924 github.com/mpyw/gophper-wasm/php/p33.Fn19924
func Fn19924(*base.Module, int32, int32)
//go:linkname Fn19928 github.com/mpyw/gophper-wasm/php/p19.Fn19928
func Fn19928(*base.Module) int32
//go:linkname Fn19931 github.com/mpyw/gophper-wasm/php/p188.Fn19931
func Fn19931(*base.Module, int32)
//go:linkname Fn19933 github.com/mpyw/gophper-wasm/php/p19.Fn19933
func Fn19933(*base.Module, int32, int32, int32)
//go:linkname Fn19937 github.com/mpyw/gophper-wasm/php/p19.Fn19937
func Fn19937(*base.Module, int32, int32) int32
//go:linkname Fn19943 github.com/mpyw/gophper-wasm/php/p19.Fn19943
func Fn19943(*base.Module, int32, int64) int32
//go:linkname Fn19944 github.com/mpyw/gophper-wasm/php/p19.Fn19944
func Fn19944(*base.Module, int32, int32, int64) int32
//go:linkname Fn19946 github.com/mpyw/gophper-wasm/php/p19.Fn19946
func Fn19946(*base.Module, int32) int32
//go:linkname Fn19948 github.com/mpyw/gophper-wasm/php/p182.Fn19948
func Fn19948(*base.Module, int32, int32) int32
//go:linkname Fn19975 github.com/mpyw/gophper-wasm/php/p86.Fn19975
func Fn19975(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn19981 github.com/mpyw/gophper-wasm/php/p170.Fn19981
func Fn19981(*base.Module, int32, int32)
//go:linkname Fn19982 github.com/mpyw/gophper-wasm/php/p163.Fn19982
func Fn19982(*base.Module, int32) int32
//go:linkname Fn19983 github.com/mpyw/gophper-wasm/php/p187.Fn19983
func Fn19983(*base.Module, int32, int32) int32
//go:linkname Fn19984 github.com/mpyw/gophper-wasm/php/p19.Fn19984
func Fn19984(*base.Module, int32, int32, int32)
//go:linkname Fn19988 github.com/mpyw/gophper-wasm/php/p104.Fn19988
func Fn19988(*base.Module, int32, int32, int64, int32, int32) int32
//go:linkname Fn19989 github.com/mpyw/gophper-wasm/php/p190.Fn19989
func Fn19989(*base.Module, int32)
//go:linkname Fn19992 github.com/mpyw/gophper-wasm/php/p186.Fn19992
func Fn19992(*base.Module, int32, int32)
//go:linkname Fn19995 github.com/mpyw/gophper-wasm/php/p157.Fn19995
func Fn19995(*base.Module, int32) int32
//go:linkname Fn19996 github.com/mpyw/gophper-wasm/php/p76.Fn19996
func Fn19996(*base.Module, int32)
//go:linkname Fn20009 github.com/mpyw/gophper-wasm/php/p134.Fn20009
func Fn20009(*base.Module, int32) int32
//go:linkname Fn20030 github.com/mpyw/gophper-wasm/php/p85.Fn20030
func Fn20030(*base.Module, int32, int32, int32) int32
//go:linkname Fn20035 github.com/mpyw/gophper-wasm/php/p182.Fn20035
func Fn20035(*base.Module, int32, int32, int32) int32
//go:linkname Fn20037 github.com/mpyw/gophper-wasm/php/p177.Fn20037
func Fn20037(*base.Module, int32)
//go:linkname Fn20083 github.com/mpyw/gophper-wasm/php/p184.Fn20083
func Fn20083(*base.Module, int32, int32) int32
//go:linkname Fn20133 github.com/mpyw/gophper-wasm/php/p33.Fn20133
func Fn20133(*base.Module, int32, int32)
//go:linkname Fn20134 github.com/mpyw/gophper-wasm/php/p171.Fn20134
func Fn20134(*base.Module, int32) int32
//go:linkname Fn20237 github.com/mpyw/gophper-wasm/php/p76.Fn20237
func Fn20237(*base.Module, int32, int32) int32
//go:linkname Fn20239 github.com/mpyw/gophper-wasm/php/p117.Fn20239
func Fn20239(*base.Module, int32)
//go:linkname Fn20256 github.com/mpyw/gophper-wasm/php/p82.Fn20256
func Fn20256(*base.Module, int32, int32, int32) int32
//go:linkname Fn20339 github.com/mpyw/gophper-wasm/php/p121.Fn20339
func Fn20339(*base.Module, int32) int32
//go:linkname Fn20355 github.com/mpyw/gophper-wasm/php/p157.Fn20355
func Fn20355(*base.Module, int32, int32) int32
//go:linkname Fn20357 github.com/mpyw/gophper-wasm/php/p117.Fn20357
func Fn20357(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn20518 github.com/mpyw/gophper-wasm/php/p164.Fn20518
func Fn20518(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn20525 github.com/mpyw/gophper-wasm/php/p147.Fn20525
func Fn20525(*base.Module, int32, int32)
//go:linkname Fn20528 github.com/mpyw/gophper-wasm/php/p88.Fn20528
func Fn20528(*base.Module, int32, int32) int32
//go:linkname Fn20546 github.com/mpyw/gophper-wasm/php/p172.Fn20546
func Fn20546(*base.Module, int32, int32, int32)
//go:linkname Fn20565 github.com/mpyw/gophper-wasm/php/p54.Fn20565
func Fn20565(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn20713 github.com/mpyw/gophper-wasm/php/p132.Fn20713
func Fn20713(*base.Module, int32, int32, int32) int32
//go:linkname Fn20772 github.com/mpyw/gophper-wasm/php/p137.Fn20772
func Fn20772(*base.Module, int32, int32, int32) int32
//go:linkname Fn20986 github.com/mpyw/gophper-wasm/php/p80.Fn20986
func Fn20986(*base.Module, int32, int32, int32, int32)
//go:linkname Fn21292 github.com/mpyw/gophper-wasm/php/p135.Fn21292
func Fn21292(*base.Module, int32)
//go:linkname Fn21345 github.com/mpyw/gophper-wasm/php/p161.Fn21345
func Fn21345(*base.Module, int32) int32
//go:linkname Fn21347 github.com/mpyw/gophper-wasm/php/p173.Fn21347
func Fn21347(*base.Module, int32)
//go:linkname Fn21514 github.com/mpyw/gophper-wasm/php/p185.Fn21514
func Fn21514(*base.Module, int32, int32, int32)
//go:linkname Fn21519 github.com/mpyw/gophper-wasm/php/p186.Fn21519
func Fn21519(*base.Module, int32, int32, int32, int32)
//go:linkname Fn21524 github.com/mpyw/gophper-wasm/php/p187.Fn21524
func Fn21524(*base.Module, int32, int32, int32)
//go:linkname Fn21580 github.com/mpyw/gophper-wasm/php/p156.Fn21580
func Fn21580(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn21677 github.com/mpyw/gophper-wasm/php/p188.Fn21677
func Fn21677(*base.Module, int32)
//go:linkname Fn21887 github.com/mpyw/gophper-wasm/php/p158.Fn21887
func Fn21887(*base.Module, int32) int32
//go:linkname Fn22055 github.com/mpyw/gophper-wasm/php/p108.Fn22055
func Fn22055(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn22177 github.com/mpyw/gophper-wasm/php/p190.Fn22177
func Fn22177(*base.Module, int32) int32
//go:linkname Fn22200 github.com/mpyw/gophper-wasm/php/p190.Fn22200
func Fn22200(*base.Module, int32)
//go:linkname Fn22489 github.com/mpyw/gophper-wasm/php/p162.Fn22489
func Fn22489(*base.Module, int32, int32)
//go:linkname Fn22490 github.com/mpyw/gophper-wasm/php/p157.Fn22490
func Fn22490(*base.Module, int32, int32, int32)
//go:linkname Fn22861 github.com/mpyw/gophper-wasm/php/p106.Fn22861
func Fn22861(*base.Module, int32, int32, int32) int32
//go:linkname Fn22871 github.com/mpyw/gophper-wasm/php/p176.Fn22871
func Fn22871(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn22872 github.com/mpyw/gophper-wasm/php/p190.Fn22872
func Fn22872(*base.Module, int32) int32
//go:linkname Fn22885 github.com/mpyw/gophper-wasm/php/p188.Fn22885
func Fn22885(*base.Module, int32, int32) float64
//go:linkname Fn22890 github.com/mpyw/gophper-wasm/php/p175.Fn22890
func Fn22890(*base.Module, int32, int32, int32) int32
//go:linkname Fn22907 github.com/mpyw/gophper-wasm/php/p79.Fn22907
func Fn22907(*base.Module, int32, int32, int32, int32)
//go:linkname Fn22967 github.com/mpyw/gophper-wasm/php/p194.Fn22967
func Fn22967(*base.Module, int32, int32, int32) int32
//go:linkname Fn23113 github.com/mpyw/gophper-wasm/php/p48.Fn23113
func Fn23113(*base.Module, int32, int32)
//go:linkname Fn23248 github.com/mpyw/gophper-wasm/php/p151.Fn23248
func Fn23248(*base.Module, int32) int32
//go:linkname Fn23268 github.com/mpyw/gophper-wasm/php/p191.Fn23268
func Fn23268(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn23282 github.com/mpyw/gophper-wasm/php/p161.Fn23282
func Fn23282(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn23283 github.com/mpyw/gophper-wasm/php/p142.Fn23283
func Fn23283(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn23316 github.com/mpyw/gophper-wasm/php/p191.Fn23316
func Fn23316(*base.Module, int32, int32, int32) int32
//go:linkname Fn23377 github.com/mpyw/gophper-wasm/php/p195.Fn23377
func Fn23377(*base.Module, int32, int32, int32)
//go:linkname Fn23391 github.com/mpyw/gophper-wasm/php/p195.Fn23391
func Fn23391(*base.Module, int32, int32, int32)
//go:linkname Fn23497 github.com/mpyw/gophper-wasm/php/p193.Fn23497
func Fn23497(*base.Module, int32, int32)
//go:linkname Fn23498 github.com/mpyw/gophper-wasm/php/p170.Fn23498
func Fn23498(*base.Module, int32, int32)
//go:linkname Fn23597 github.com/mpyw/gophper-wasm/php/p194.Fn23597
func Fn23597(*base.Module, int32) int32
//go:linkname Fn23599 github.com/mpyw/gophper-wasm/php/p193.Fn23599
func Fn23599(*base.Module, int32, int32) int32
//go:linkname Fn23650 github.com/mpyw/gophper-wasm/php/p157.Fn23650
func Fn23650(*base.Module, int32) int32
//go:linkname Fn23662 github.com/mpyw/gophper-wasm/php/p95.Fn23662
func Fn23662(*base.Module, int32, int32)
//go:linkname Fn23667 github.com/mpyw/gophper-wasm/php/p156.Fn23667
func Fn23667(*base.Module, int32, int32, int32) int32
//go:linkname Fn23668 github.com/mpyw/gophper-wasm/php/p168.Fn23668
func Fn23668(*base.Module, int32, int32, int32) int32
//go:linkname Fn23809 github.com/mpyw/gophper-wasm/php/p194.Fn23809
func Fn23809(*base.Module, int32, int32)
//go:linkname Fn23900 github.com/mpyw/gophper-wasm/php/p105.Fn23900
func Fn23900(*base.Module, int32, int32, int32)
//go:linkname Fn23926 github.com/mpyw/gophper-wasm/php/p194.Fn23926
func Fn23926(*base.Module, int32, int32)
//go:linkname Fn24152 github.com/mpyw/gophper-wasm/php/p182.Fn24152
func Fn24152(*base.Module) int32
//go:linkname Fn24171 github.com/mpyw/gophper-wasm/php/p165.Fn24171
func Fn24171(*base.Module, int32, int64) int32
//go:linkname Fn24172 github.com/mpyw/gophper-wasm/php/p128.Fn24172
func Fn24172(*base.Module, int32, float64) int32
//go:linkname Fn24295 github.com/mpyw/gophper-wasm/php/p120.Fn24295
func Fn24295(*base.Module, int32, int32, float64, int32, int32, int32) int32
//go:linkname Fn24321 github.com/mpyw/gophper-wasm/php/p191.Fn24321
func Fn24321(*base.Module, int32, int32, int32)
//go:linkname Fn24731 github.com/mpyw/gophper-wasm/php/p141.Fn24731
func Fn24731(*base.Module, int32) int32
//go:linkname Fn24770 github.com/mpyw/gophper-wasm/php/p179.Fn24770
func Fn24770(*base.Module, int32) int32
//go:linkname Fn24782 github.com/mpyw/gophper-wasm/php/p187.Fn24782
func Fn24782(*base.Module, int32, int32) int32
//go:linkname Fn24785 github.com/mpyw/gophper-wasm/php/p175.Fn24785
func Fn24785(*base.Module, int32) int32
//go:linkname Fn24939 github.com/mpyw/gophper-wasm/php/p195.Fn24939
func Fn24939(*base.Module, int32)
//go:linkname Fn25472 github.com/mpyw/gophper-wasm/php/p191.Fn25472
func Fn25472(*base.Module, int32) int32
//go:linkname Fn25473 github.com/mpyw/gophper-wasm/php/p179.Fn25473
func Fn25473(*base.Module, int32, int32) int32
//go:linkname Fn25474 github.com/mpyw/gophper-wasm/php/p191.Fn25474
func Fn25474(*base.Module, int32)
//go:linkname Fn25481 github.com/mpyw/gophper-wasm/php/p181.Fn25481
func Fn25481(*base.Module, int32, int32) int32
//go:linkname Fn25590 github.com/mpyw/gophper-wasm/php/p195.Fn25590
func Fn25590(*base.Module, int32) int32
//go:linkname Fn25592 github.com/mpyw/gophper-wasm/php/p6.Fn25592
func Fn25592(*base.Module, int32) int32
//go:linkname Fn25594 github.com/mpyw/gophper-wasm/php/p6.Fn25594
func Fn25594(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn25596 github.com/mpyw/gophper-wasm/php/p182.Fn25596
func Fn25596(*base.Module, int32, int32)
//go:linkname Fn25613 github.com/mpyw/gophper-wasm/php/p190.Fn25613
func Fn25613(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn25648 github.com/mpyw/gophper-wasm/php/p6.Fn25648
func Fn25648(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn25692 github.com/mpyw/gophper-wasm/php/p185.Fn25692
func Fn25692(*base.Module, int32) int32
//go:linkname Fn25785 github.com/mpyw/gophper-wasm/php/p194.Fn25785
func Fn25785(*base.Module, float64) int32
//go:linkname Fn26020 github.com/mpyw/gophper-wasm/php/p195.Fn26020
func Fn26020(*base.Module, int32) int32
//go:linkname Fn26192 github.com/mpyw/gophper-wasm/php/p193.Fn26192
func Fn26192(*base.Module, int32, int32)
//go:linkname Fn26193 github.com/mpyw/gophper-wasm/php/p73.Fn26193
func Fn26193(*base.Module, int32, int32) int32
//go:linkname Fn26195 github.com/mpyw/gophper-wasm/php/p164.Fn26195
func Fn26195(*base.Module, int32)
//go:linkname Fn26229 github.com/mpyw/gophper-wasm/php/p158.Fn26229
func Fn26229(*base.Module, int32, int32) int32
//go:linkname Fn26403 github.com/mpyw/gophper-wasm/php/p193.Fn26403
func Fn26403(*base.Module, int32) int32
//go:linkname Fn26417 github.com/mpyw/gophper-wasm/php/p191.Fn26417
func Fn26417(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn26445 github.com/mpyw/gophper-wasm/php/p191.Fn26445
func Fn26445(*base.Module, int32, int32, int32, int32)
//go:linkname Fn26452 github.com/mpyw/gophper-wasm/php/p193.Fn26452
func Fn26452(*base.Module, int32, int32)
//go:linkname Fn26553 github.com/mpyw/gophper-wasm/php/p185.Fn26553
func Fn26553(*base.Module, int32)
//go:linkname Fn26556 github.com/mpyw/gophper-wasm/php/p193.Fn26556
func Fn26556(*base.Module, int32, int32)
//go:linkname Fn26557 github.com/mpyw/gophper-wasm/php/p195.Fn26557
func Fn26557(*base.Module, int32)
//go:linkname Fn26564 github.com/mpyw/gophper-wasm/php/p194.Fn26564
func Fn26564(*base.Module, int32)
//go:linkname Fn26598 github.com/mpyw/gophper-wasm/php/p173.Fn26598
func Fn26598(*base.Module, int32, int32) int32
//go:linkname Fn26618 github.com/mpyw/gophper-wasm/php/p174.Fn26618
func Fn26618(*base.Module, int32, int32) int32
//go:linkname Fn26671 github.com/mpyw/gophper-wasm/php/p192.Fn26671
func Fn26671(*base.Module, int32, int32)
//go:linkname Fn26677 github.com/mpyw/gophper-wasm/php/p46.Fn26677
func Fn26677(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn26695 github.com/mpyw/gophper-wasm/php/p115.Fn26695
func Fn26695(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn26696 github.com/mpyw/gophper-wasm/php/p191.Fn26696
func Fn26696(*base.Module, int32)
//go:linkname Fn26703 github.com/mpyw/gophper-wasm/php/p178.Fn26703
func Fn26703(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn26707 github.com/mpyw/gophper-wasm/php/p194.Fn26707
func Fn26707(*base.Module, int32, int32) int32
//go:linkname Fn26711 github.com/mpyw/gophper-wasm/php/p103.Fn26711
func Fn26711(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn26714 github.com/mpyw/gophper-wasm/php/p192.Fn26714
func Fn26714(*base.Module, int32) int32
//go:linkname Fn26720 github.com/mpyw/gophper-wasm/php/p195.Fn26720
func Fn26720(*base.Module, int32, int32) int32
//go:linkname Fn26725 github.com/mpyw/gophper-wasm/php/p189.Fn26725
func Fn26725(*base.Module, int32, int32) int32
//go:linkname Fn26726 github.com/mpyw/gophper-wasm/php/p194.Fn26726
func Fn26726(*base.Module, int32, int32, int32) int32
//go:linkname Fn26959 github.com/mpyw/gophper-wasm/php/p194.Fn26959
func Fn26959(*base.Module, int32) int32
//go:linkname Fn26993 github.com/mpyw/gophper-wasm/php/p154.Fn26993
func Fn26993(*base.Module, int32, int32, int32) int32
//go:linkname Fn27049 github.com/mpyw/gophper-wasm/php/p110.Fn27049
func Fn27049(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn27143 github.com/mpyw/gophper-wasm/php/p177.Fn27143
func Fn27143(*base.Module, int32)
//go:linkname Fn27145 github.com/mpyw/gophper-wasm/php/p144.Fn27145
func Fn27145(*base.Module, int32, int32, int32)
//go:linkname Fn27163 github.com/mpyw/gophper-wasm/php/p101.Fn27163
func Fn27163(*base.Module, int32) int32
//go:linkname Fn27166 github.com/mpyw/gophper-wasm/php/p177.Fn27166
func Fn27166(*base.Module, int32, int32) int32
//go:linkname Fn27214 github.com/mpyw/gophper-wasm/php/p178.Fn27214
func Fn27214(*base.Module, int32, int32) int32
//go:linkname Fn27224 github.com/mpyw/gophper-wasm/php/p83.Fn27224
func Fn27224(*base.Module, int32) int32
//go:linkname Fn27228 github.com/mpyw/gophper-wasm/php/p190.Fn27228
func Fn27228(*base.Module, int32, int32, int32)
//go:linkname Fn27229 github.com/mpyw/gophper-wasm/php/p193.Fn27229
func Fn27229(*base.Module, int32) int32
//go:linkname Fn27234 github.com/mpyw/gophper-wasm/php/p49.Fn27234
func Fn27234(*base.Module, int32)
//go:linkname Fn27260 github.com/mpyw/gophper-wasm/php/p191.Fn27260
func Fn27260(*base.Module, int32, int32)
//go:linkname Fn27383 github.com/mpyw/gophper-wasm/php/p177.Fn27383
func Fn27383(*base.Module, int32, int32, int32) int32
//go:linkname Fn27384 github.com/mpyw/gophper-wasm/php/p49.Fn27384
func Fn27384(*base.Module, int32, int32, int32) int32
//go:linkname Fn27435 github.com/mpyw/gophper-wasm/php/p26.Fn27435
func Fn27435(*base.Module, int32)
//go:linkname Fn27436 github.com/mpyw/gophper-wasm/php/p175.Fn27436
func Fn27436(*base.Module, int32, int32, int32, int32)
//go:linkname Fn27437 github.com/mpyw/gophper-wasm/php/p195.Fn27437
func Fn27437(*base.Module, int32, int32, int32, int32)
//go:linkname Fn27510 github.com/mpyw/gophper-wasm/php/p194.Fn27510
func Fn27510(*base.Module, int32, int32) int32
//go:linkname Fn27660 github.com/mpyw/gophper-wasm/php/p195.Fn27660
func Fn27660(*base.Module, int32, int32, int32) int64
//go:linkname Fn27771 github.com/mpyw/gophper-wasm/php/p189.Fn27771
func Fn27771(*base.Module, int32) int32
//go:linkname Fn27780 github.com/mpyw/gophper-wasm/php/p195.Fn27780
func Fn27780(*base.Module, int32, int64, int32) int32
//go:linkname Fn27781 github.com/mpyw/gophper-wasm/php/p195.Fn27781
func Fn27781(*base.Module, int32, int32) int32
//go:linkname Fn27785 github.com/mpyw/gophper-wasm/php/p195.Fn27785
func Fn27785(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn27789 github.com/mpyw/gophper-wasm/php/p195.Fn27789
func Fn27789(*base.Module, int32, int32, int32) int32
//go:linkname Fn27799 github.com/mpyw/gophper-wasm/php/p122.Fn27799
func Fn27799(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn27834 github.com/mpyw/gophper-wasm/php/p81.Fn27834
func Fn27834(*base.Module, int32, int32, int32) int32
//go:linkname Fn27835 github.com/mpyw/gophper-wasm/php/p184.Fn27835
func Fn27835(*base.Module)
//go:linkname Fn27849 github.com/mpyw/gophper-wasm/php/p141.Fn27849
func Fn27849(*base.Module, int64, int32) int32
//go:linkname Fn27852 github.com/mpyw/gophper-wasm/php/p193.Fn27852
func Fn27852(*base.Module, int32, int32, int32, int32)
//go:linkname Fn27854 github.com/mpyw/gophper-wasm/php/p142.Fn27854
func Fn27854(*base.Module, int32) int64
//go:linkname Fn27955 github.com/mpyw/gophper-wasm/php/p163.Fn27955
func Fn27955(*base.Module, int32) int32
//go:linkname Fn27984 github.com/mpyw/gophper-wasm/php/p159.Fn27984
func Fn27984(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn27994 github.com/mpyw/gophper-wasm/php/p181.Fn27994
func Fn27994(*base.Module, int32) int32
//go:linkname Fn28008 github.com/mpyw/gophper-wasm/php/p158.Fn28008
func Fn28008(*base.Module, int32, int32, int32) int32
//go:linkname Fn28009 github.com/mpyw/gophper-wasm/php/p135.Fn28009
func Fn28009(*base.Module, int32, int32, int32) int32
//go:linkname Fn28014 github.com/mpyw/gophper-wasm/php/p160.Fn28014
func Fn28014(*base.Module, int32, int32) int32
//go:linkname Fn28015 github.com/mpyw/gophper-wasm/php/p190.Fn28015
func Fn28015(*base.Module, int32, int32) int32
//go:linkname Fn28016 github.com/mpyw/gophper-wasm/php/p159.Fn28016
func Fn28016(*base.Module, int32, int32) int32
//go:linkname Fn28018 github.com/mpyw/gophper-wasm/php/p193.Fn28018
func Fn28018(*base.Module, int32) int32
//go:linkname Fn28022 github.com/mpyw/gophper-wasm/php/p178.Fn28022
func Fn28022(*base.Module, int32) int32
//go:linkname Fn28026 github.com/mpyw/gophper-wasm/php/p143.Fn28026
func Fn28026(*base.Module, int32, int32, int32) int32
//go:linkname Fn28028 github.com/mpyw/gophper-wasm/php/p33.Fn28028
func Fn28028(*base.Module, int32, int32) int32
//go:linkname Fn28033 github.com/mpyw/gophper-wasm/php/p192.Fn28033
func Fn28033(*base.Module, int32, int32, int32) int32
//go:linkname Fn28044 github.com/mpyw/gophper-wasm/php/p32.Fn28044
func Fn28044(*base.Module, int32) int32
//go:linkname Fn28045 github.com/mpyw/gophper-wasm/php/p87.Fn28045
func Fn28045(*base.Module, int32)
//go:linkname Fn28047 github.com/mpyw/gophper-wasm/php/p105.Fn28047
func Fn28047(*base.Module, int32, int32) int32
