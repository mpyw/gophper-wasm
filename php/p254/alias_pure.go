//go:build !arm64 && !amd64

package p254
import(base"github.com/mpyw/gophper-wasm/php/base"
_"unsafe"
)
//go:linkname Fn202 github.com/mpyw/gophper-wasm/php/p222.Fn202
func Fn202(*base.Module,int32,int32)int32
//go:linkname Fn207 github.com/mpyw/gophper-wasm/php/p245.Fn207
func Fn207(*base.Module,int32,int32)
//go:linkname Fn219 github.com/mpyw/gophper-wasm/php/p159.Fn219
func Fn219(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn225 github.com/mpyw/gophper-wasm/php/p165.Fn225
func Fn225(*base.Module,int32,int32,int32)
//go:linkname Fn230 github.com/mpyw/gophper-wasm/php/p244.Fn230
func Fn230(*base.Module,int32,int32)
//go:linkname Fn566 github.com/mpyw/gophper-wasm/php/p236.Fn566
func Fn566(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn593 github.com/mpyw/gophper-wasm/php/p270.Fn593
func Fn593(*base.Module,int32)int32
//go:linkname Fn595 github.com/mpyw/gophper-wasm/php/p272.Fn595
func Fn595(*base.Module,int32)
//go:linkname Fn857 github.com/mpyw/gophper-wasm/php/p250.Fn857
func Fn857(*base.Module,int32,int32,int32)
//go:linkname Fn1114 github.com/mpyw/gophper-wasm/php/p177.Fn1114
func Fn1114(*base.Module,int64,int64,int64)int64
//go:linkname Fn1428 github.com/mpyw/gophper-wasm/php/p268.Fn1428
func Fn1428(*base.Module,int32,int32)
//go:linkname Fn1674 github.com/mpyw/gophper-wasm/php/p267.Fn1674
func Fn1674(*base.Module,int32,int32,int32,int32)
//go:linkname Fn1681 github.com/mpyw/gophper-wasm/php/p248.Fn1681
func Fn1681(*base.Module,int32,int32,int32,int64)
//go:linkname Fn1682 github.com/mpyw/gophper-wasm/php/p241.Fn1682
func Fn1682(*base.Module,int32,int32,int64,int32)
//go:linkname Fn1735 github.com/mpyw/gophper-wasm/php/p187.Fn1735
func Fn1735(*base.Module,int32,int32,int32)
//go:linkname Fn1784 github.com/mpyw/gophper-wasm/php/p271.Fn1784
func Fn1784(*base.Module,int32)
//go:linkname Fn1813 github.com/mpyw/gophper-wasm/php/p234.Fn1813
func Fn1813(*base.Module,int32)
//go:linkname Fn1821 github.com/mpyw/gophper-wasm/php/p253.Fn1821
func Fn1821(*base.Module,int32,int32)int32
//go:linkname Fn1822 github.com/mpyw/gophper-wasm/php/p185.Fn1822
func Fn1822(*base.Module,int32)
//go:linkname Fn1922 github.com/mpyw/gophper-wasm/php/p238.Fn1922
func Fn1922(*base.Module,int32)
//go:linkname Fn1928 github.com/mpyw/gophper-wasm/php/p184.Fn1928
func Fn1928(*base.Module,int32,int64,int32)
//go:linkname Fn2261 github.com/mpyw/gophper-wasm/php/p170.Fn2261
func Fn2261(*base.Module,int32,int64)
//go:linkname Fn2270 github.com/mpyw/gophper-wasm/php/p154.Fn2270
func Fn2270(*base.Module,int32,int32,int32,int32)
//go:linkname Fn2289 github.com/mpyw/gophper-wasm/php/p232.Fn2289
func Fn2289(*base.Module,int32,int32)int32
//go:linkname Fn2322 github.com/mpyw/gophper-wasm/php/p271.Fn2322
func Fn2322(*base.Module,int32)int32
//go:linkname Fn2343 github.com/mpyw/gophper-wasm/php/p244.Fn2343
func Fn2343(*base.Module,int32,int64)
//go:linkname Fn2344 github.com/mpyw/gophper-wasm/php/p162.Fn2344
func Fn2344(*base.Module,int32,int32)int32
//go:linkname Fn2411 github.com/mpyw/gophper-wasm/php/p259.Fn2411
func Fn2411(*base.Module,int32)
//go:linkname Fn2412 github.com/mpyw/gophper-wasm/php/p230.Fn2412
func Fn2412(*base.Module,int32,int32)
//go:linkname Fn2426 github.com/mpyw/gophper-wasm/php/p243.Fn2426
func Fn2426(*base.Module,int32,int32,int32)int64
//go:linkname Fn3096 github.com/mpyw/gophper-wasm/php/p266.Fn3096
func Fn3096(*base.Module,int32)
//go:linkname Fn3761 github.com/mpyw/gophper-wasm/php/p226.Fn3761
func Fn3761(*base.Module,int32)int32
//go:linkname Fn3767 github.com/mpyw/gophper-wasm/php/p273.Fn3767
func Fn3767(*base.Module)int32
//go:linkname Fn3768 github.com/mpyw/gophper-wasm/php/p261.Fn3768
func Fn3768(*base.Module,int32,int32)int32
//go:linkname Fn4327 github.com/mpyw/gophper-wasm/php/p270.Fn4327
func Fn4327(*base.Module,int32)int32
//go:linkname Fn4329 github.com/mpyw/gophper-wasm/php/p270.Fn4329
func Fn4329(*base.Module,int32,int32)int32
//go:linkname Fn4330 github.com/mpyw/gophper-wasm/php/p270.Fn4330
func Fn4330(*base.Module,int32)int32
//go:linkname Fn4395 github.com/mpyw/gophper-wasm/php/p249.Fn4395
func Fn4395(*base.Module)
//go:linkname Fn4408 github.com/mpyw/gophper-wasm/php/p188.Fn4408
func Fn4408(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn5106 github.com/mpyw/gophper-wasm/php/p267.Fn5106
func Fn5106(*base.Module,int32)
//go:linkname Fn5825 github.com/mpyw/gophper-wasm/php/p234.Fn5825
func Fn5825(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn5844 github.com/mpyw/gophper-wasm/php/p230.Fn5844
func Fn5844(*base.Module)
//go:linkname Fn5854 github.com/mpyw/gophper-wasm/php/p230.Fn5854
func Fn5854(*base.Module,int32,int32,int32)int32
//go:linkname Fn5884 github.com/mpyw/gophper-wasm/php/p266.Fn5884
func Fn5884(*base.Module,int32)int32
//go:linkname Fn5938 github.com/mpyw/gophper-wasm/php/p246.Fn5938
func Fn5938(*base.Module,int32,int32)
//go:linkname Fn5941 github.com/mpyw/gophper-wasm/php/p243.Fn5941
func Fn5941(*base.Module,int32,int32)
//go:linkname Fn6490 github.com/mpyw/gophper-wasm/php/p233.Fn6490
func Fn6490(*base.Module,int32,int32,int32)int32
//go:linkname Fn6499 github.com/mpyw/gophper-wasm/php/p236.Fn6499
func Fn6499(*base.Module,int32,int32)int32
//go:linkname Fn6501 github.com/mpyw/gophper-wasm/php/p217.Fn6501
func Fn6501(*base.Module,int32,int32)int32
//go:linkname Fn6502 github.com/mpyw/gophper-wasm/php/p198.Fn6502
func Fn6502(*base.Module,int32,int32,int32,int32)
//go:linkname Fn6514 github.com/mpyw/gophper-wasm/php/p152.Fn6514
func Fn6514(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn6569 github.com/mpyw/gophper-wasm/php/p180.Fn6569
func Fn6569(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn6590 github.com/mpyw/gophper-wasm/php/p263.Fn6590
func Fn6590(*base.Module,int32)int32
//go:linkname Fn6614 github.com/mpyw/gophper-wasm/php/p238.Fn6614
func Fn6614(*base.Module,int32)
//go:linkname Fn6616 github.com/mpyw/gophper-wasm/php/p233.Fn6616
func Fn6616(*base.Module,int32,int32)
//go:linkname Fn7818 github.com/mpyw/gophper-wasm/php/p270.Fn7818
func Fn7818(*base.Module,int32,int32,int32)
//go:linkname Fn7826 github.com/mpyw/gophper-wasm/php/p245.Fn7826
func Fn7826(*base.Module,int32,int32,int32,int32)
//go:linkname Fn8172 github.com/mpyw/gophper-wasm/php/p245.Fn8172
func Fn8172(*base.Module,int32,int32)int32
//go:linkname Fn8268 github.com/mpyw/gophper-wasm/php/p225.Fn8268
func Fn8268(*base.Module,int32)int64
//go:linkname Fn8376 github.com/mpyw/gophper-wasm/php/p244.Fn8376
func Fn8376(*base.Module,int32)
//go:linkname Fn8440 github.com/mpyw/gophper-wasm/php/p244.Fn8440
func Fn8440(*base.Module,int32)
//go:linkname Fn9011 github.com/mpyw/gophper-wasm/php/p87.Fn9011
func Fn9011(*base.Module,int32)
//go:linkname Fn9214 github.com/mpyw/gophper-wasm/php/p265.Fn9214
func Fn9214(*base.Module,int32)int32
//go:linkname Fn9216 github.com/mpyw/gophper-wasm/php/p240.Fn9216
func Fn9216(*base.Module,int32,int32)int32
//go:linkname Fn9219 github.com/mpyw/gophper-wasm/php/p228.Fn9219
func Fn9219(*base.Module,int32,int32)int32
//go:linkname Fn9274 github.com/mpyw/gophper-wasm/php/p215.Fn9274
func Fn9274(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn9324 github.com/mpyw/gophper-wasm/php/p174.Fn9324
func Fn9324(*base.Module,int32)int32
//go:linkname Fn9785 github.com/mpyw/gophper-wasm/php/p250.Fn9785
func Fn9785(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn9808 github.com/mpyw/gophper-wasm/php/p243.Fn9808
func Fn9808(*base.Module,int32,int32,int32)int32
//go:linkname Fn9952 github.com/mpyw/gophper-wasm/php/p266.Fn9952
func Fn9952(*base.Module,int32,int32)int32
//go:linkname Fn9997 github.com/mpyw/gophper-wasm/php/p257.Fn9997
func Fn9997(*base.Module,int32)
//go:linkname Fn9998 github.com/mpyw/gophper-wasm/php/p266.Fn9998
func Fn9998(*base.Module,int32)
//go:linkname Fn10068 github.com/mpyw/gophper-wasm/php/p200.Fn10068
func Fn10068(*base.Module,int32,int32)
//go:linkname Fn10394 github.com/mpyw/gophper-wasm/php/p59.Fn10394
func Fn10394(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn10898 github.com/mpyw/gophper-wasm/php/p70.Fn10898
func Fn10898(*base.Module,int32,int32,int32,int32)
//go:linkname Fn10966 github.com/mpyw/gophper-wasm/php/p273.Fn10966
func Fn10966(*base.Module)
//go:linkname Fn10972 github.com/mpyw/gophper-wasm/php/p269.Fn10972
func Fn10972(*base.Module)int32
//go:linkname Fn11207 github.com/mpyw/gophper-wasm/php/p153.Fn11207
func Fn11207(*base.Module,int32,int32)int32
//go:linkname Fn11211 github.com/mpyw/gophper-wasm/php/p186.Fn11211
func Fn11211(*base.Module,int32,int32,int32)int32
//go:linkname Fn11219 github.com/mpyw/gophper-wasm/php/p262.Fn11219
func Fn11219(*base.Module,int32,int32)int32
//go:linkname Fn11225 github.com/mpyw/gophper-wasm/php/p137.Fn11225
func Fn11225(*base.Module,int32,int64,int32)int32
//go:linkname Fn11236 github.com/mpyw/gophper-wasm/php/p173.Fn11236
func Fn11236(*base.Module,int32,int32,int32)int32
//go:linkname Fn11241 github.com/mpyw/gophper-wasm/php/p147.Fn11241
func Fn11241(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn11355 github.com/mpyw/gophper-wasm/php/p246.Fn11355
func Fn11355(*base.Module,int32,int32,int32)int32
//go:linkname Fn11413 github.com/mpyw/gophper-wasm/php/p147.Fn11413
func Fn11413(*base.Module,int32)int32
//go:linkname Fn11415 github.com/mpyw/gophper-wasm/php/p226.Fn11415
func Fn11415(*base.Module,int32)
//go:linkname Fn11435 github.com/mpyw/gophper-wasm/php/p249.Fn11435
func Fn11435(*base.Module)int32
//go:linkname Fn11437 github.com/mpyw/gophper-wasm/php/p249.Fn11437
func Fn11437(*base.Module)int32
//go:linkname Fn11440 github.com/mpyw/gophper-wasm/php/p249.Fn11440
func Fn11440(*base.Module)int32
//go:linkname Fn11442 github.com/mpyw/gophper-wasm/php/p248.Fn11442
func Fn11442(*base.Module)int32
//go:linkname Fn11446 github.com/mpyw/gophper-wasm/php/p248.Fn11446
func Fn11446(*base.Module)int32
//go:linkname Fn11454 github.com/mpyw/gophper-wasm/php/p259.Fn11454
func Fn11454(*base.Module,int32)int32
//go:linkname Fn11462 github.com/mpyw/gophper-wasm/php/p29.Fn11462
func Fn11462(*base.Module,int32)int32
//go:linkname Fn11463 github.com/mpyw/gophper-wasm/php/p120.Fn11463
func Fn11463(*base.Module,int32,int32)int32
//go:linkname Fn11465 github.com/mpyw/gophper-wasm/php/p23.Fn11465
func Fn11465(*base.Module,int32,int32,int32)int32
//go:linkname Fn11491 github.com/mpyw/gophper-wasm/php/p185.Fn11491
func Fn11491(*base.Module)
//go:linkname Fn11501 github.com/mpyw/gophper-wasm/php/p260.Fn11501
func Fn11501(*base.Module)
//go:linkname Fn11502 github.com/mpyw/gophper-wasm/php/p250.Fn11502
func Fn11502(*base.Module,int32,int32)
//go:linkname Fn11503 github.com/mpyw/gophper-wasm/php/p223.Fn11503
func Fn11503(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn11510 github.com/mpyw/gophper-wasm/php/p266.Fn11510
func Fn11510(*base.Module,int32,int32,int32)
//go:linkname Fn11511 github.com/mpyw/gophper-wasm/php/p266.Fn11511
func Fn11511(*base.Module,int32,int32,int32)
//go:linkname Fn11516 github.com/mpyw/gophper-wasm/php/p272.Fn11516
func Fn11516(*base.Module,int32)
//go:linkname Fn11520 github.com/mpyw/gophper-wasm/php/p269.Fn11520
func Fn11520(*base.Module,int32,int32)int32
//go:linkname Fn11523 github.com/mpyw/gophper-wasm/php/p263.Fn11523
func Fn11523(*base.Module,int32,int32)int32
//go:linkname Fn11526 github.com/mpyw/gophper-wasm/php/p269.Fn11526
func Fn11526(*base.Module,int32,int32,int32)int32
//go:linkname Fn11538 github.com/mpyw/gophper-wasm/php/p270.Fn11538
func Fn11538(*base.Module,int32,int32,int32)int32
//go:linkname Fn11539 github.com/mpyw/gophper-wasm/php/p244.Fn11539
func Fn11539(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11547 github.com/mpyw/gophper-wasm/php/p165.Fn11547
func Fn11547(*base.Module,int32,int32)int32
//go:linkname Fn11550 github.com/mpyw/gophper-wasm/php/p258.Fn11550
func Fn11550(*base.Module,int32,int32,int32,int64)
//go:linkname Fn11562 github.com/mpyw/gophper-wasm/php/p269.Fn11562
func Fn11562(*base.Module,int32,int64,int32)
//go:linkname Fn11565 github.com/mpyw/gophper-wasm/php/p270.Fn11565
func Fn11565(*base.Module,int32,int64)
//go:linkname Fn11567 github.com/mpyw/gophper-wasm/php/p270.Fn11567
func Fn11567(*base.Module,int32,int32)
//go:linkname Fn11603 github.com/mpyw/gophper-wasm/php/p264.Fn11603
func Fn11603(*base.Module,int32)
//go:linkname Fn11607 github.com/mpyw/gophper-wasm/php/p264.Fn11607
func Fn11607(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn11612 github.com/mpyw/gophper-wasm/php/p257.Fn11612
func Fn11612(*base.Module,int32,int32,int32)int32
//go:linkname Fn11639 github.com/mpyw/gophper-wasm/php/p221.Fn11639
func Fn11639(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn11687 github.com/mpyw/gophper-wasm/php/p257.Fn11687
func Fn11687(*base.Module,int32,int32,int32,int32)
//go:linkname Fn11835 github.com/mpyw/gophper-wasm/php/p270.Fn11835
func Fn11835(*base.Module,int32)int32
//go:linkname Fn11840 github.com/mpyw/gophper-wasm/php/p265.Fn11840
func Fn11840(*base.Module,int32)int32
//go:linkname Fn11971 github.com/mpyw/gophper-wasm/php/p255.Fn11971
func Fn11971(*base.Module,int32,int32,int64)int32
//go:linkname Fn11991 github.com/mpyw/gophper-wasm/php/p263.Fn11991
func Fn11991(*base.Module,int32,int64,int32,int32)int32
//go:linkname Fn12020 github.com/mpyw/gophper-wasm/php/p262.Fn12020
func Fn12020(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn12021 github.com/mpyw/gophper-wasm/php/p82.Fn12021
func Fn12021(*base.Module,int32,int32)int32
//go:linkname Fn12023 github.com/mpyw/gophper-wasm/php/p243.Fn12023
func Fn12023(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn12035 github.com/mpyw/gophper-wasm/php/p222.Fn12035
func Fn12035(*base.Module,int32,int32)int32
//go:linkname Fn12053 github.com/mpyw/gophper-wasm/php/p270.Fn12053
func Fn12053(*base.Module,int32,int32)
//go:linkname Fn12084 github.com/mpyw/gophper-wasm/php/p272.Fn12084
func Fn12084(*base.Module,int32)
//go:linkname Fn12086 github.com/mpyw/gophper-wasm/php/p272.Fn12086
func Fn12086(*base.Module,int32)
//go:linkname Fn12090 github.com/mpyw/gophper-wasm/php/p267.Fn12090
func Fn12090(*base.Module,int32,int32)
//go:linkname Fn12092 github.com/mpyw/gophper-wasm/php/p229.Fn12092
func Fn12092(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn12109 github.com/mpyw/gophper-wasm/php/p176.Fn12109
func Fn12109(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn12382 github.com/mpyw/gophper-wasm/php/p170.Fn12382
func Fn12382(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn12390 github.com/mpyw/gophper-wasm/php/p175.Fn12390
func Fn12390(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn12476 github.com/mpyw/gophper-wasm/php/p112.Fn12476
func Fn12476(*base.Module,int32,int32)int32
//go:linkname Fn12748 github.com/mpyw/gophper-wasm/php/p246.Fn12748
func Fn12748(*base.Module,int32,int32)
//go:linkname Fn13207 github.com/mpyw/gophper-wasm/php/p178.Fn13207
func Fn13207(*base.Module,int32)
//go:linkname Fn13221 github.com/mpyw/gophper-wasm/php/p207.Fn13221
func Fn13221(*base.Module,int32,int32)
//go:linkname Fn13227 github.com/mpyw/gophper-wasm/php/p91.Fn13227
func Fn13227(*base.Module,int32)int32
//go:linkname Fn13228 github.com/mpyw/gophper-wasm/php/p91.Fn13228
func Fn13228(*base.Module,int32)
//go:linkname Fn13250 github.com/mpyw/gophper-wasm/php/p220.Fn13250
func Fn13250(*base.Module,int32,int32,int32)int32
//go:linkname Fn13251 github.com/mpyw/gophper-wasm/php/p214.Fn13251
func Fn13251(*base.Module,int32,int32,int32)int32
//go:linkname Fn13252 github.com/mpyw/gophper-wasm/php/p241.Fn13252
func Fn13252(*base.Module,int32,int32)int32
//go:linkname Fn13253 github.com/mpyw/gophper-wasm/php/p252.Fn13253
func Fn13253(*base.Module,int32,int32,int32,int32)
//go:linkname Fn13254 github.com/mpyw/gophper-wasm/php/p193.Fn13254
func Fn13254(*base.Module)int32
//go:linkname Fn13279 github.com/mpyw/gophper-wasm/php/p55.Fn13279
func Fn13279(*base.Module,int32)int32
//go:linkname Fn13284 github.com/mpyw/gophper-wasm/php/p219.Fn13284
func Fn13284(*base.Module,int32,int32,int32)int32
//go:linkname Fn13290 github.com/mpyw/gophper-wasm/php/p222.Fn13290
func Fn13290(*base.Module,int32,int32)int32
//go:linkname Fn13300 github.com/mpyw/gophper-wasm/php/p175.Fn13300
func Fn13300(*base.Module,int32,int64,int32)int32
//go:linkname Fn13302 github.com/mpyw/gophper-wasm/php/p181.Fn13302
func Fn13302(*base.Module,int32,int32)int32
//go:linkname Fn13516 github.com/mpyw/gophper-wasm/php/p262.Fn13516
func Fn13516(*base.Module,int32,int32)
//go:linkname Fn13518 github.com/mpyw/gophper-wasm/php/p261.Fn13518
func Fn13518(*base.Module,int32)
//go:linkname Fn13569 github.com/mpyw/gophper-wasm/php/p137.Fn13569
func Fn13569(*base.Module,int32,int32,int32)
//go:linkname Fn13586 github.com/mpyw/gophper-wasm/php/p165.Fn13586
func Fn13586(*base.Module,int32,int32)int32
//go:linkname Fn13596 github.com/mpyw/gophper-wasm/php/p232.Fn13596
func Fn13596(*base.Module,int32)
//go:linkname Fn13598 github.com/mpyw/gophper-wasm/php/p265.Fn13598
func Fn13598(*base.Module,int32,int32)
//go:linkname Fn13602 github.com/mpyw/gophper-wasm/php/p261.Fn13602
func Fn13602(*base.Module,int32)int32
//go:linkname Fn13604 github.com/mpyw/gophper-wasm/php/p156.Fn13604
func Fn13604(*base.Module,int32,int32)
//go:linkname Fn13641 github.com/mpyw/gophper-wasm/php/p182.Fn13641
func Fn13641(*base.Module,int32,int32)int64
//go:linkname Fn13646 github.com/mpyw/gophper-wasm/php/p162.Fn13646
func Fn13646(*base.Module,int32)
//go:linkname Fn13649 github.com/mpyw/gophper-wasm/php/p178.Fn13649
func Fn13649(*base.Module,int32)int32
//go:linkname Fn13668 github.com/mpyw/gophper-wasm/php/p246.Fn13668
func Fn13668(*base.Module,int32)int32
//go:linkname Fn13678 github.com/mpyw/gophper-wasm/php/p262.Fn13678
func Fn13678(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn13691 github.com/mpyw/gophper-wasm/php/p248.Fn13691
func Fn13691(*base.Module,int32,int32)int32
//go:linkname Fn13743 github.com/mpyw/gophper-wasm/php/p249.Fn13743
func Fn13743(*base.Module,int32,int32,int32)int32
//go:linkname Fn13772 github.com/mpyw/gophper-wasm/php/p271.Fn13772
func Fn13772(*base.Module,int32)int64
//go:linkname Fn13773 github.com/mpyw/gophper-wasm/php/p189.Fn13773
func Fn13773(*base.Module,int32,int32)int64
//go:linkname Fn13802 github.com/mpyw/gophper-wasm/php/p269.Fn13802
func Fn13802(*base.Module,int32)
//go:linkname Fn13803 github.com/mpyw/gophper-wasm/php/p257.Fn13803
func Fn13803(*base.Module,int32)
//go:linkname Fn13853 github.com/mpyw/gophper-wasm/php/p267.Fn13853
func Fn13853(*base.Module,int32)int32
//go:linkname Fn13856 github.com/mpyw/gophper-wasm/php/p261.Fn13856
func Fn13856(*base.Module,int32)
//go:linkname Fn13870 github.com/mpyw/gophper-wasm/php/p268.Fn13870
func Fn13870(*base.Module,int32,int32,int32)
//go:linkname Fn13876 github.com/mpyw/gophper-wasm/php/p249.Fn13876
func Fn13876(*base.Module,int32,int32,int32)
//go:linkname Fn13880 github.com/mpyw/gophper-wasm/php/p261.Fn13880
func Fn13880(*base.Module,int32,int32)
//go:linkname Fn14042 github.com/mpyw/gophper-wasm/php/p200.Fn14042
func Fn14042(*base.Module,int32)int32
//go:linkname Fn14064 github.com/mpyw/gophper-wasm/php/p111.Fn14064
func Fn14064(*base.Module,int32,int32,int32)int32
//go:linkname Fn14092 github.com/mpyw/gophper-wasm/php/p268.Fn14092
func Fn14092(*base.Module,int32)int32
//go:linkname Fn14093 github.com/mpyw/gophper-wasm/php/p270.Fn14093
func Fn14093(*base.Module,int32)int32
//go:linkname Fn14097 github.com/mpyw/gophper-wasm/php/p134.Fn14097
func Fn14097(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn14307 github.com/mpyw/gophper-wasm/php/p200.Fn14307
func Fn14307(*base.Module,int32,int32,int32)int32
//go:linkname Fn14317 github.com/mpyw/gophper-wasm/php/p265.Fn14317
func Fn14317(*base.Module,int32,int64)
//go:linkname Fn14319 github.com/mpyw/gophper-wasm/php/p233.Fn14319
func Fn14319(*base.Module,int32,int32,int32)int32
//go:linkname Fn14324 github.com/mpyw/gophper-wasm/php/p244.Fn14324
func Fn14324(*base.Module,int32,int64)int32
//go:linkname Fn14347 github.com/mpyw/gophper-wasm/php/p237.Fn14347
func Fn14347(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn14437 github.com/mpyw/gophper-wasm/php/p261.Fn14437
func Fn14437(*base.Module,int32,int32)int32
//go:linkname Fn14443 github.com/mpyw/gophper-wasm/php/p264.Fn14443
func Fn14443(*base.Module,int32,int32)int32
//go:linkname Fn14470 github.com/mpyw/gophper-wasm/php/p261.Fn14470
func Fn14470(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn14481 github.com/mpyw/gophper-wasm/php/p269.Fn14481
func Fn14481(*base.Module,int32)
//go:linkname Fn14484 github.com/mpyw/gophper-wasm/php/p71.Fn14484
func Fn14484(*base.Module,int32,int32,int32,int32)
//go:linkname Fn14503 github.com/mpyw/gophper-wasm/php/p183.Fn14503
func Fn14503(*base.Module,int32,int32,int32,int32)
//go:linkname Fn14530 github.com/mpyw/gophper-wasm/php/p260.Fn14530
func Fn14530(*base.Module,int32,int32)int32
//go:linkname Fn14607 github.com/mpyw/gophper-wasm/php/p271.Fn14607
func Fn14607(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn14687 github.com/mpyw/gophper-wasm/php/p222.Fn14687
func Fn14687(*base.Module,int32,int32)int32
//go:linkname Fn14713 github.com/mpyw/gophper-wasm/php/p271.Fn14713
func Fn14713(*base.Module,int32)int32
//go:linkname Fn14731 github.com/mpyw/gophper-wasm/php/p261.Fn14731
func Fn14731(*base.Module,int32,int32)int32
//go:linkname Fn14991 github.com/mpyw/gophper-wasm/php/p122.Fn14991
func Fn14991(*base.Module,int32,int32,int32)int32
//go:linkname Fn15028 github.com/mpyw/gophper-wasm/php/p179.Fn15028
func Fn15028(*base.Module,int32,int32,int32)int32
//go:linkname Fn15095 github.com/mpyw/gophper-wasm/php/p252.Fn15095
func Fn15095(*base.Module)int32
//go:linkname Fn15102 github.com/mpyw/gophper-wasm/php/p271.Fn15102
func Fn15102(*base.Module,int32,int32,int32)int32
//go:linkname Fn15112 github.com/mpyw/gophper-wasm/php/p264.Fn15112
func Fn15112(*base.Module,int32,int32)int32
//go:linkname Fn15147 github.com/mpyw/gophper-wasm/php/p200.Fn15147
func Fn15147(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn15161 github.com/mpyw/gophper-wasm/php/p272.Fn15161
func Fn15161(*base.Module,int32,int32)
//go:linkname Fn15205 github.com/mpyw/gophper-wasm/php/p204.Fn15205
func Fn15205(*base.Module,int32,int32)int32
//go:linkname Fn15206 github.com/mpyw/gophper-wasm/php/p220.Fn15206
func Fn15206(*base.Module,int32,int32)int32
//go:linkname Fn15273 github.com/mpyw/gophper-wasm/php/p258.Fn15273
func Fn15273(*base.Module,int32)
//go:linkname Fn15275 github.com/mpyw/gophper-wasm/php/p269.Fn15275
func Fn15275(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn15287 github.com/mpyw/gophper-wasm/php/p234.Fn15287
func Fn15287(*base.Module,int32,int32)int32
//go:linkname Fn15366 github.com/mpyw/gophper-wasm/php/p98.Fn15366
func Fn15366(*base.Module,int32)
//go:linkname Fn15386 github.com/mpyw/gophper-wasm/php/p247.Fn15386
func Fn15386(*base.Module,int32,int32,int32)int32
//go:linkname Fn15399 github.com/mpyw/gophper-wasm/php/p214.Fn15399
func Fn15399(*base.Module,int32,int32)int32
//go:linkname Fn15427 github.com/mpyw/gophper-wasm/php/p273.Fn15427
func Fn15427(*base.Module,int32,int32)
//go:linkname Fn15439 github.com/mpyw/gophper-wasm/php/p267.Fn15439
func Fn15439(*base.Module,int32,int32)int32
//go:linkname Fn15577 github.com/mpyw/gophper-wasm/php/p263.Fn15577
func Fn15577(*base.Module,int32,int32)int32
//go:linkname Fn15578 github.com/mpyw/gophper-wasm/php/p261.Fn15578
func Fn15578(*base.Module,int32)int32
//go:linkname Fn15595 github.com/mpyw/gophper-wasm/php/p228.Fn15595
func Fn15595(*base.Module,int32,int32)int32
//go:linkname Fn15724 github.com/mpyw/gophper-wasm/php/p166.Fn15724
func Fn15724(*base.Module,int32)int32
//go:linkname Fn15809 github.com/mpyw/gophper-wasm/php/p246.Fn15809
func Fn15809(*base.Module,int32,int32,int32,int32,int32,int32)
//go:linkname Fn15886 github.com/mpyw/gophper-wasm/php/p147.Fn15886
func Fn15886(*base.Module,int32)
//go:linkname Fn16099 github.com/mpyw/gophper-wasm/php/p163.Fn16099
func Fn16099(*base.Module,int32,int32)int32
//go:linkname Fn16139 github.com/mpyw/gophper-wasm/php/p269.Fn16139
func Fn16139(*base.Module,int32,int32)
//go:linkname Fn16140 github.com/mpyw/gophper-wasm/php/p224.Fn16140
func Fn16140(*base.Module,int32,int32,int32,int32)
//go:linkname Fn16142 github.com/mpyw/gophper-wasm/php/p232.Fn16142
func Fn16142(*base.Module,int32)
//go:linkname Fn16145 github.com/mpyw/gophper-wasm/php/p226.Fn16145
func Fn16145(*base.Module,int32,int32)
//go:linkname Fn16175 github.com/mpyw/gophper-wasm/php/p257.Fn16175
func Fn16175(*base.Module,int32)int32
//go:linkname Fn16317 github.com/mpyw/gophper-wasm/php/p230.Fn16317
func Fn16317(*base.Module,int32,int32)int32
//go:linkname Fn16556 github.com/mpyw/gophper-wasm/php/p242.Fn16556
func Fn16556(*base.Module,int32)
//go:linkname Fn16699 github.com/mpyw/gophper-wasm/php/p270.Fn16699
func Fn16699(*base.Module,int32,int32,int32)
//go:linkname Fn16749 github.com/mpyw/gophper-wasm/php/p252.Fn16749
func Fn16749(*base.Module,int32,int32)int32
//go:linkname Fn16899 github.com/mpyw/gophper-wasm/php/p256.Fn16899
func Fn16899(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn17013 github.com/mpyw/gophper-wasm/php/p188.Fn17013
func Fn17013(*base.Module,int32,int32,int32)int32
//go:linkname Fn17014 github.com/mpyw/gophper-wasm/php/p259.Fn17014
func Fn17014(*base.Module,int32)
//go:linkname Fn17036 github.com/mpyw/gophper-wasm/php/p263.Fn17036
func Fn17036(*base.Module,int32,int32,int32)
//go:linkname Fn17043 github.com/mpyw/gophper-wasm/php/p185.Fn17043
func Fn17043(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn17051 github.com/mpyw/gophper-wasm/php/p271.Fn17051
func Fn17051(*base.Module)int32
//go:linkname Fn17052 github.com/mpyw/gophper-wasm/php/p267.Fn17052
func Fn17052(*base.Module,int32)
//go:linkname Fn17094 github.com/mpyw/gophper-wasm/php/p271.Fn17094
func Fn17094(*base.Module,int32,int32)
//go:linkname Fn17099 github.com/mpyw/gophper-wasm/php/p268.Fn17099
func Fn17099(*base.Module,int32)int32
//go:linkname Fn17124 github.com/mpyw/gophper-wasm/php/p272.Fn17124
func Fn17124(*base.Module,int32)
//go:linkname Fn17197 github.com/mpyw/gophper-wasm/php/p247.Fn17197
func Fn17197(*base.Module,int32)int32
//go:linkname Fn17198 github.com/mpyw/gophper-wasm/php/p246.Fn17198
func Fn17198(*base.Module,int32)int32
//go:linkname Fn17205 github.com/mpyw/gophper-wasm/php/p233.Fn17205
func Fn17205(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn17207 github.com/mpyw/gophper-wasm/php/p263.Fn17207
func Fn17207(*base.Module,int32,int32,int32)int32
//go:linkname Fn17210 github.com/mpyw/gophper-wasm/php/p268.Fn17210
func Fn17210(*base.Module,int32,int32,int32)int32
//go:linkname Fn17216 github.com/mpyw/gophper-wasm/php/p271.Fn17216
func Fn17216(*base.Module,int32)int32
//go:linkname Fn17305 github.com/mpyw/gophper-wasm/php/p260.Fn17305
func Fn17305(*base.Module,int32)
//go:linkname Fn17307 github.com/mpyw/gophper-wasm/php/p263.Fn17307
func Fn17307(*base.Module,int32)
//go:linkname Fn17308 github.com/mpyw/gophper-wasm/php/p271.Fn17308
func Fn17308(*base.Module)int32
//go:linkname Fn17312 github.com/mpyw/gophper-wasm/php/p261.Fn17312
func Fn17312(*base.Module,int32,int32)int32
//go:linkname Fn17317 github.com/mpyw/gophper-wasm/php/p272.Fn17317
func Fn17317(*base.Module,int32,int32,int32)int32
//go:linkname Fn17326 github.com/mpyw/gophper-wasm/php/p248.Fn17326
func Fn17326(*base.Module,int32,int32)int32
//go:linkname Fn17400 github.com/mpyw/gophper-wasm/php/p272.Fn17400
func Fn17400(*base.Module)int32
//go:linkname Fn17446 github.com/mpyw/gophper-wasm/php/p156.Fn17446
func Fn17446(*base.Module,int32,int32)int32
//go:linkname Fn17699 github.com/mpyw/gophper-wasm/php/p186.Fn17699
func Fn17699(*base.Module,int32,int32,int32)int32
//go:linkname Fn17723 github.com/mpyw/gophper-wasm/php/p225.Fn17723
func Fn17723(*base.Module,int32,int32,int32)int32
//go:linkname Fn17726 github.com/mpyw/gophper-wasm/php/p249.Fn17726
func Fn17726(*base.Module,int32)
//go:linkname Fn17770 github.com/mpyw/gophper-wasm/php/p264.Fn17770
func Fn17770(*base.Module,int32)int32
//go:linkname Fn17777 github.com/mpyw/gophper-wasm/php/p252.Fn17777
func Fn17777(*base.Module,int32,int32)int32
//go:linkname Fn17919 github.com/mpyw/gophper-wasm/php/p272.Fn17919
func Fn17919(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn17920 github.com/mpyw/gophper-wasm/php/p272.Fn17920
func Fn17920(*base.Module)int32
//go:linkname Fn17924 github.com/mpyw/gophper-wasm/php/p272.Fn17924
func Fn17924(*base.Module,int32,int32,int32)
//go:linkname Fn17928 github.com/mpyw/gophper-wasm/php/p74.Fn17928
func Fn17928(*base.Module)
//go:linkname Fn17929 github.com/mpyw/gophper-wasm/php/p74.Fn17929
func Fn17929(*base.Module,int32,int32,int32)
//go:linkname Fn17930 github.com/mpyw/gophper-wasm/php/p74.Fn17930
func Fn17930(*base.Module,int32,int32,int32,int32)
//go:linkname Fn17981 github.com/mpyw/gophper-wasm/php/p266.Fn17981
func Fn17981(*base.Module,int32)
//go:linkname Fn17984 github.com/mpyw/gophper-wasm/php/p272.Fn17984
func Fn17984(*base.Module)int32
//go:linkname Fn17985 github.com/mpyw/gophper-wasm/php/p268.Fn17985
func Fn17985(*base.Module,int32)
//go:linkname Fn17989 github.com/mpyw/gophper-wasm/php/p271.Fn17989
func Fn17989(*base.Module,int32)int32
//go:linkname Fn17991 github.com/mpyw/gophper-wasm/php/p273.Fn17991
func Fn17991(*base.Module,int32,int32)int32
//go:linkname Fn17992 github.com/mpyw/gophper-wasm/php/p155.Fn17992
func Fn17992(*base.Module,int32,int32,int32)int32
//go:linkname Fn17994 github.com/mpyw/gophper-wasm/php/p237.Fn17994
func Fn17994(*base.Module,int32,int32,int32)int32
//go:linkname Fn17999 github.com/mpyw/gophper-wasm/php/p171.Fn17999
func Fn17999(*base.Module,int32,int32)int32
//go:linkname Fn18003 github.com/mpyw/gophper-wasm/php/p271.Fn18003
func Fn18003(*base.Module,int32,int32,int32)int32
//go:linkname Fn18079 github.com/mpyw/gophper-wasm/php/p271.Fn18079
func Fn18079(*base.Module,int32)int32
//go:linkname Fn18082 github.com/mpyw/gophper-wasm/php/p270.Fn18082
func Fn18082(*base.Module,int32)int32
//go:linkname Fn18175 github.com/mpyw/gophper-wasm/php/p272.Fn18175
func Fn18175(*base.Module,int32,int32)int32
//go:linkname Fn18177 github.com/mpyw/gophper-wasm/php/p243.Fn18177
func Fn18177(*base.Module,int32,int32)int32
//go:linkname Fn18217 github.com/mpyw/gophper-wasm/php/p242.Fn18217
func Fn18217(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn18225 github.com/mpyw/gophper-wasm/php/p238.Fn18225
func Fn18225(*base.Module,int32)int32
//go:linkname Fn18493 github.com/mpyw/gophper-wasm/php/p269.Fn18493
func Fn18493(*base.Module,int32)int32
//go:linkname Fn18495 github.com/mpyw/gophper-wasm/php/p92.Fn18495
func Fn18495(*base.Module,int32,int32,int32)int32
//go:linkname Fn18579 github.com/mpyw/gophper-wasm/php/p220.Fn18579
func Fn18579(*base.Module,int32,int32,int32)int32
//go:linkname Fn18585 github.com/mpyw/gophper-wasm/php/p273.Fn18585
func Fn18585(*base.Module,int32)int32
//go:linkname Fn18732 github.com/mpyw/gophper-wasm/php/p263.Fn18732
func Fn18732(*base.Module,int32)int32
//go:linkname Fn18826 github.com/mpyw/gophper-wasm/php/p74.Fn18826
func Fn18826(*base.Module,int32,int32,int32)int32
//go:linkname Fn18827 github.com/mpyw/gophper-wasm/php/p74.Fn18827
func Fn18827(*base.Module,int32,int32,int32)int32
//go:linkname Fn18828 github.com/mpyw/gophper-wasm/php/p74.Fn18828
func Fn18828(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn18829 github.com/mpyw/gophper-wasm/php/p267.Fn18829
func Fn18829(*base.Module,int32,int32,int32)
//go:linkname Fn18831 github.com/mpyw/gophper-wasm/php/p265.Fn18831
func Fn18831(*base.Module,int32,int32,int32,int32)
//go:linkname Fn18832 github.com/mpyw/gophper-wasm/php/p270.Fn18832
func Fn18832(*base.Module,int32,int32)
//go:linkname Fn18855 github.com/mpyw/gophper-wasm/php/p270.Fn18855
func Fn18855(*base.Module,int32,int32,int32)int32
//go:linkname Fn18856 github.com/mpyw/gophper-wasm/php/p243.Fn18856
func Fn18856(*base.Module,int32,int32,int32)int32
//go:linkname Fn18859 github.com/mpyw/gophper-wasm/php/p252.Fn18859
func Fn18859(*base.Module,int32,int32)int32
//go:linkname Fn18860 github.com/mpyw/gophper-wasm/php/p271.Fn18860
func Fn18860(*base.Module,int32)int32
//go:linkname Fn18870 github.com/mpyw/gophper-wasm/php/p228.Fn18870
func Fn18870(*base.Module,int32,int64,int32)int32
//go:linkname Fn18877 github.com/mpyw/gophper-wasm/php/p268.Fn18877
func Fn18877(*base.Module)int32
//go:linkname Fn18878 github.com/mpyw/gophper-wasm/php/p266.Fn18878
func Fn18878(*base.Module,int32)
//go:linkname Fn18886 github.com/mpyw/gophper-wasm/php/p247.Fn18886
func Fn18886(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn18887 github.com/mpyw/gophper-wasm/php/p176.Fn18887
func Fn18887(*base.Module,int32)int32
//go:linkname Fn18889 github.com/mpyw/gophper-wasm/php/p270.Fn18889
func Fn18889(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn18890 github.com/mpyw/gophper-wasm/php/p270.Fn18890
func Fn18890(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn18895 github.com/mpyw/gophper-wasm/php/p193.Fn18895
func Fn18895(*base.Module,int32,int32)int32
//go:linkname Fn18913 github.com/mpyw/gophper-wasm/php/p231.Fn18913
func Fn18913(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn18922 github.com/mpyw/gophper-wasm/php/p272.Fn18922
func Fn18922(*base.Module,int32,int32,int32)int32
//go:linkname Fn18935 github.com/mpyw/gophper-wasm/php/p264.Fn18935
func Fn18935(*base.Module,int32)
//go:linkname Fn18936 github.com/mpyw/gophper-wasm/php/p261.Fn18936
func Fn18936(*base.Module,int32)
//go:linkname Fn19014 github.com/mpyw/gophper-wasm/php/p246.Fn19014
func Fn19014(*base.Module,int32)
//go:linkname Fn19029 github.com/mpyw/gophper-wasm/php/p271.Fn19029
func Fn19029(*base.Module)int32
//go:linkname Fn19031 github.com/mpyw/gophper-wasm/php/p271.Fn19031
func Fn19031(*base.Module,int32)
//go:linkname Fn19032 github.com/mpyw/gophper-wasm/php/p269.Fn19032
func Fn19032(*base.Module,int32,int32)int32
//go:linkname Fn19055 github.com/mpyw/gophper-wasm/php/p238.Fn19055
func Fn19055(*base.Module,int32)int32
//go:linkname Fn19264 github.com/mpyw/gophper-wasm/php/p249.Fn19264
func Fn19264(*base.Module,int32)
//go:linkname Fn19278 github.com/mpyw/gophper-wasm/php/p243.Fn19278
func Fn19278(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn19341 github.com/mpyw/gophper-wasm/php/p272.Fn19341
func Fn19341(*base.Module,int32,int32,int32)int32
//go:linkname Fn19354 github.com/mpyw/gophper-wasm/php/p212.Fn19354
func Fn19354(*base.Module,int32,int32)int32
//go:linkname Fn19369 github.com/mpyw/gophper-wasm/php/p241.Fn19369
func Fn19369(*base.Module,int32)
//go:linkname Fn19435 github.com/mpyw/gophper-wasm/php/p271.Fn19435
func Fn19435(*base.Module)int32
//go:linkname Fn19439 github.com/mpyw/gophper-wasm/php/p271.Fn19439
func Fn19439(*base.Module,int32)
//go:linkname Fn19448 github.com/mpyw/gophper-wasm/php/p74.Fn19448
func Fn19448(*base.Module,int32,int32)int32
//go:linkname Fn19451 github.com/mpyw/gophper-wasm/php/p255.Fn19451
func Fn19451(*base.Module,int32,int32)
//go:linkname Fn19888 github.com/mpyw/gophper-wasm/php/p272.Fn19888
func Fn19888(*base.Module,int32)
//go:linkname Fn20024 github.com/mpyw/gophper-wasm/php/p272.Fn20024
func Fn20024(*base.Module,int32)
//go:linkname Fn20062 github.com/mpyw/gophper-wasm/php/p263.Fn20062
func Fn20062(*base.Module,int32,int32)int32
//go:linkname Fn20067 github.com/mpyw/gophper-wasm/php/p272.Fn20067
func Fn20067(*base.Module,int32)
//go:linkname Fn20074 github.com/mpyw/gophper-wasm/php/p269.Fn20074
func Fn20074(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn20155 github.com/mpyw/gophper-wasm/php/p178.Fn20155
func Fn20155(*base.Module,int32,int32,int32)int32
//go:linkname Fn20545 github.com/mpyw/gophper-wasm/php/p159.Fn20545
func Fn20545(*base.Module,int32,int32)int32
//go:linkname Fn21038 github.com/mpyw/gophper-wasm/php/p181.Fn21038
func Fn21038(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn22438 github.com/mpyw/gophper-wasm/php/p104.Fn22438
func Fn22438(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn22759 github.com/mpyw/gophper-wasm/php/p126.Fn22759
func Fn22759(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn22805 github.com/mpyw/gophper-wasm/php/p262.Fn22805
func Fn22805(*base.Module,int32)int32
//go:linkname Fn22877 github.com/mpyw/gophper-wasm/php/p253.Fn22877
func Fn22877(*base.Module,int32,int32)int32
//go:linkname Fn22917 github.com/mpyw/gophper-wasm/php/p153.Fn22917
func Fn22917(*base.Module,int32,int32,int64,int32,int32)int32
//go:linkname Fn22918 github.com/mpyw/gophper-wasm/php/p264.Fn22918
func Fn22918(*base.Module,int32)
//go:linkname Fn23012 github.com/mpyw/gophper-wasm/php/p256.Fn23012
func Fn23012(*base.Module,int32,int32)int32
//go:linkname Fn23037 github.com/mpyw/gophper-wasm/php/p187.Fn23037
func Fn23037(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn23214 github.com/mpyw/gophper-wasm/php/p243.Fn23214
func Fn23214(*base.Module,int32)int32
//go:linkname Fn23215 github.com/mpyw/gophper-wasm/php/p246.Fn23215
func Fn23215(*base.Module,int32)
//go:linkname Fn24023 github.com/mpyw/gophper-wasm/php/p216.Fn24023
func Fn24023(*base.Module,int32)int32
//go:linkname Fn24312 github.com/mpyw/gophper-wasm/php/p271.Fn24312
func Fn24312(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn24323 github.com/mpyw/gophper-wasm/php/p268.Fn24323
func Fn24323(*base.Module,int32)int32
//go:linkname Fn24340 github.com/mpyw/gophper-wasm/php/p262.Fn24340
func Fn24340(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn24485 github.com/mpyw/gophper-wasm/php/p176.Fn24485
func Fn24485(*base.Module,int32,int32,int32,int32)
//go:linkname Fn24486 github.com/mpyw/gophper-wasm/php/p257.Fn24486
func Fn24486(*base.Module,int32,int32,int32)
//go:linkname Fn24490 github.com/mpyw/gophper-wasm/php/p201.Fn24490
func Fn24490(*base.Module,int32,int32,int32,int32,int32,int32)
//go:linkname Fn24491 github.com/mpyw/gophper-wasm/php/p260.Fn24491
func Fn24491(*base.Module,int32,int32,int32,int32)
//go:linkname Fn24524 github.com/mpyw/gophper-wasm/php/p272.Fn24524
func Fn24524(*base.Module,int32,int32)int32
//go:linkname Fn24582 github.com/mpyw/gophper-wasm/php/p239.Fn24582
func Fn24582(*base.Module,int32,int32,int32)int32
//go:linkname Fn24677 github.com/mpyw/gophper-wasm/php/p248.Fn24677
func Fn24677(*base.Module,int32)
//go:linkname Fn24786 github.com/mpyw/gophper-wasm/php/p270.Fn24786
func Fn24786(*base.Module,int32)int32
//go:linkname Fn24967 github.com/mpyw/gophper-wasm/php/p271.Fn24967
func Fn24967(*base.Module,int32,int32)int32
//go:linkname Fn25192 github.com/mpyw/gophper-wasm/php/p272.Fn25192
func Fn25192(*base.Module,int32,int32)int32
//go:linkname Fn25364 github.com/mpyw/gophper-wasm/php/p13.Fn25364
func Fn25364(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn25468 github.com/mpyw/gophper-wasm/php/p273.Fn25468
func Fn25468(*base.Module,int32)int32
//go:linkname Fn25517 github.com/mpyw/gophper-wasm/php/p242.Fn25517
func Fn25517(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn25816 github.com/mpyw/gophper-wasm/php/p264.Fn25816
func Fn25816(*base.Module,int32,int32)
//go:linkname Fn25836 github.com/mpyw/gophper-wasm/php/p267.Fn25836
func Fn25836(*base.Module,int32,int32,int32)
//go:linkname Fn25846 github.com/mpyw/gophper-wasm/php/p229.Fn25846
func Fn25846(*base.Module,int32,int32,int32)int32
//go:linkname Fn25954 github.com/mpyw/gophper-wasm/php/p262.Fn25954
func Fn25954(*base.Module,int32,int32)int32
//go:linkname Fn26017 github.com/mpyw/gophper-wasm/php/p255.Fn26017
func Fn26017(*base.Module,int32,int32,int32)int32
//go:linkname Fn26018 github.com/mpyw/gophper-wasm/php/p230.Fn26018
func Fn26018(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn26369 github.com/mpyw/gophper-wasm/php/p237.Fn26369
func Fn26369(*base.Module,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn27470 github.com/mpyw/gophper-wasm/php/p225.Fn27470
func Fn27470(*base.Module,int32,int64,int32)
//go:linkname Fn27480 github.com/mpyw/gophper-wasm/php/p269.Fn27480
func Fn27480(*base.Module,int32,int32)int32
//go:linkname Fn28549 github.com/mpyw/gophper-wasm/php/p251.Fn28549
func Fn28549(*base.Module,int32,int32)int32
//go:linkname Fn30667 github.com/mpyw/gophper-wasm/php/p209.Fn30667
func Fn30667(*base.Module,int32,int32,int32)int32
//go:linkname Fn30705 github.com/mpyw/gophper-wasm/php/p272.Fn30705
func Fn30705(*base.Module,int32,int32)
//go:linkname Fn30730 github.com/mpyw/gophper-wasm/php/p270.Fn30730
func Fn30730(*base.Module,int32,int32)
//go:linkname Fn30731 github.com/mpyw/gophper-wasm/php/p236.Fn30731
func Fn30731(*base.Module,int32)
//go:linkname Fn30732 github.com/mpyw/gophper-wasm/php/p239.Fn30732
func Fn30732(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn30744 github.com/mpyw/gophper-wasm/php/p255.Fn30744
func Fn30744(*base.Module,int32,int32)int32
//go:linkname Fn30756 github.com/mpyw/gophper-wasm/php/p206.Fn30756
func Fn30756(*base.Module,int32,int32)int32
//go:linkname Fn30775 github.com/mpyw/gophper-wasm/php/p266.Fn30775
func Fn30775(*base.Module,int32,int32,int32)int32
//go:linkname Fn30802 github.com/mpyw/gophper-wasm/php/p251.Fn30802
func Fn30802(*base.Module,int32,int32)int32
//go:linkname Fn30803 github.com/mpyw/gophper-wasm/php/p265.Fn30803
func Fn30803(*base.Module,int32,int32)int32
//go:linkname Fn30819 github.com/mpyw/gophper-wasm/php/p229.Fn30819
func Fn30819(*base.Module,int32,int32)int32
//go:linkname Fn30820 github.com/mpyw/gophper-wasm/php/p266.Fn30820
func Fn30820(*base.Module,int32,int32)
//go:linkname Fn30821 github.com/mpyw/gophper-wasm/php/p265.Fn30821
func Fn30821(*base.Module,int32)
//go:linkname Fn30833 github.com/mpyw/gophper-wasm/php/p211.Fn30833
func Fn30833(*base.Module,int32)int32
//go:linkname Fn31039 github.com/mpyw/gophper-wasm/php/p180.Fn31039
func Fn31039(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn31601 github.com/mpyw/gophper-wasm/php/p250.Fn31601
func Fn31601(*base.Module,int32,int32)int32
//go:linkname Fn32358 github.com/mpyw/gophper-wasm/php/p217.Fn32358
func Fn32358(*base.Module,int32,int32,int32)int32
//go:linkname Fn32411 github.com/mpyw/gophper-wasm/php/p256.Fn32411
func Fn32411(*base.Module,int32,int32,int32)
//go:linkname Fn32448 github.com/mpyw/gophper-wasm/php/p244.Fn32448
func Fn32448(*base.Module,int32)
//go:linkname Fn32683 github.com/mpyw/gophper-wasm/php/p191.Fn32683
func Fn32683(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn32751 github.com/mpyw/gophper-wasm/php/p237.Fn32751
func Fn32751(*base.Module,int32,int32,int32)
//go:linkname Fn32794 github.com/mpyw/gophper-wasm/php/p270.Fn32794
func Fn32794(*base.Module,int32)
//go:linkname Fn33052 github.com/mpyw/gophper-wasm/php/p252.Fn33052
func Fn33052(*base.Module,int32,int32,int32)
//go:linkname Fn33145 github.com/mpyw/gophper-wasm/php/p227.Fn33145
func Fn33145(*base.Module,int32,int32,int32)
//go:linkname Fn33564 github.com/mpyw/gophper-wasm/php/p272.Fn33564
func Fn33564(*base.Module,int32)int32
//go:linkname Fn33583 github.com/mpyw/gophper-wasm/php/p228.Fn33583
func Fn33583(*base.Module,int32,int32,int32)int32
//go:linkname Fn33742 github.com/mpyw/gophper-wasm/php/p272.Fn33742
func Fn33742(*base.Module,int32)
//go:linkname Fn33793 github.com/mpyw/gophper-wasm/php/p270.Fn33793
func Fn33793(*base.Module,int32,int32)
//go:linkname Fn33816 github.com/mpyw/gophper-wasm/php/p270.Fn33816
func Fn33816(*base.Module,int32)int32
//go:linkname Fn33843 github.com/mpyw/gophper-wasm/php/p269.Fn33843
func Fn33843(*base.Module,int32,int32)int32
//go:linkname Fn33970 github.com/mpyw/gophper-wasm/php/p226.Fn33970
func Fn33970(*base.Module,int32,int32,int32,int32)
//go:linkname Fn34092 github.com/mpyw/gophper-wasm/php/p177.Fn34092
func Fn34092(*base.Module,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn34211 github.com/mpyw/gophper-wasm/php/p273.Fn34211
func Fn34211(*base.Module,int32,int32)int32
//go:linkname Fn34278 github.com/mpyw/gophper-wasm/php/p208.Fn34278
func Fn34278(*base.Module,int32)int32
//go:linkname Fn34280 github.com/mpyw/gophper-wasm/php/p266.Fn34280
func Fn34280(*base.Module,int32)
//go:linkname Fn34303 github.com/mpyw/gophper-wasm/php/p204.Fn34303
func Fn34303(*base.Module,int32,int32)int32
//go:linkname Fn34397 github.com/mpyw/gophper-wasm/php/p272.Fn34397
func Fn34397(*base.Module,int32)int32
//go:linkname Fn34401 github.com/mpyw/gophper-wasm/php/p6.Fn34401
func Fn34401(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn34894 github.com/mpyw/gophper-wasm/php/p266.Fn34894
func Fn34894(*base.Module,int32,int32,int32,int32)
//go:linkname Fn34897 github.com/mpyw/gophper-wasm/php/p270.Fn34897
func Fn34897(*base.Module,int32)int32
//go:linkname Fn34958 github.com/mpyw/gophper-wasm/php/p251.Fn34958
func Fn34958(*base.Module,int32,int32,int32)int32
//go:linkname Fn34999 github.com/mpyw/gophper-wasm/php/p265.Fn34999
func Fn34999(*base.Module,int32,int32)
//go:linkname Fn35240 github.com/mpyw/gophper-wasm/php/p272.Fn35240
func Fn35240(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn35245 github.com/mpyw/gophper-wasm/php/p238.Fn35245
func Fn35245(*base.Module,int32)
//go:linkname Fn35366 github.com/mpyw/gophper-wasm/php/p270.Fn35366
func Fn35366(*base.Module,int32)
//go:linkname Fn35370 github.com/mpyw/gophper-wasm/php/p252.Fn35370
func Fn35370(*base.Module,int32)int32
//go:linkname Fn35371 github.com/mpyw/gophper-wasm/php/p270.Fn35371
func Fn35371(*base.Module,int32)
//go:linkname Fn35407 github.com/mpyw/gophper-wasm/php/p196.Fn35407
func Fn35407(*base.Module,int32,int32)int32
//go:linkname Fn35414 github.com/mpyw/gophper-wasm/php/p241.Fn35414
func Fn35414(*base.Module,int32)int32
//go:linkname Fn35419 github.com/mpyw/gophper-wasm/php/p201.Fn35419
func Fn35419(*base.Module,int32)int32
//go:linkname Fn35440 github.com/mpyw/gophper-wasm/php/p253.Fn35440
func Fn35440(*base.Module,int32,int32)
//go:linkname Fn35455 github.com/mpyw/gophper-wasm/php/p32.Fn35455
func Fn35455(*base.Module,int32)int32
//go:linkname Fn35513 github.com/mpyw/gophper-wasm/php/p228.Fn35513
func Fn35513(*base.Module,int32,int32,int32,int32)
//go:linkname Fn35514 github.com/mpyw/gophper-wasm/php/p271.Fn35514
func Fn35514(*base.Module,int32,int32)int32
//go:linkname Fn35521 github.com/mpyw/gophper-wasm/php/p267.Fn35521
func Fn35521(*base.Module,int32)int32
//go:linkname Fn35523 github.com/mpyw/gophper-wasm/php/p268.Fn35523
func Fn35523(*base.Module,int32,int32)
//go:linkname Fn35525 github.com/mpyw/gophper-wasm/php/p267.Fn35525
func Fn35525(*base.Module,int32,int32)int32
//go:linkname Fn35527 github.com/mpyw/gophper-wasm/php/p268.Fn35527
func Fn35527(*base.Module,int32,int32)int32
//go:linkname Fn35532 github.com/mpyw/gophper-wasm/php/p263.Fn35532
func Fn35532(*base.Module,int32,int32)int32
//go:linkname Fn35547 github.com/mpyw/gophper-wasm/php/p223.Fn35547
func Fn35547(*base.Module,int32,int32)
//go:linkname Fn35564 github.com/mpyw/gophper-wasm/php/p223.Fn35564
func Fn35564(*base.Module,int32,int32)
//go:linkname Fn35641 github.com/mpyw/gophper-wasm/php/p256.Fn35641
func Fn35641(*base.Module,int32)
//go:linkname Fn35653 github.com/mpyw/gophper-wasm/php/p237.Fn35653
func Fn35653(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn35666 github.com/mpyw/gophper-wasm/php/p6.Fn35666
func Fn35666(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn35679 github.com/mpyw/gophper-wasm/php/p6.Fn35679
func Fn35679(*base.Module,int32,int32,int32)int32
//go:linkname Fn35786 github.com/mpyw/gophper-wasm/php/p104.Fn35786
func Fn35786(*base.Module,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn35792 github.com/mpyw/gophper-wasm/php/p270.Fn35792
func Fn35792(*base.Module,int32)int64
//go:linkname Fn35793 github.com/mpyw/gophper-wasm/php/p246.Fn35793
func Fn35793(*base.Module,int32,int64)
//go:linkname Fn35801 github.com/mpyw/gophper-wasm/php/p255.Fn35801
func Fn35801(*base.Module,int32)
//go:linkname Fn35804 github.com/mpyw/gophper-wasm/php/p251.Fn35804
func Fn35804(*base.Module,int32,int32,int64,int32)int32
//go:linkname Fn35994 github.com/mpyw/gophper-wasm/php/p70.Fn35994
func Fn35994(*base.Module,int32)
//go:linkname Fn36001 github.com/mpyw/gophper-wasm/php/p249.Fn36001
func Fn36001(*base.Module,int32,int32,int32)
//go:linkname Fn36136 github.com/mpyw/gophper-wasm/php/p224.Fn36136
func Fn36136(*base.Module,int32)
//go:linkname Fn36594 github.com/mpyw/gophper-wasm/php/p227.Fn36594
func Fn36594(*base.Module,int32,int32)
//go:linkname Fn36628 github.com/mpyw/gophper-wasm/php/p245.Fn36628
func Fn36628(*base.Module,int32)
//go:linkname Fn36632 github.com/mpyw/gophper-wasm/php/p270.Fn36632
func Fn36632(*base.Module,int32)
//go:linkname Fn36661 github.com/mpyw/gophper-wasm/php/p272.Fn36661
func Fn36661(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn36688 github.com/mpyw/gophper-wasm/php/p167.Fn36688
func Fn36688(*base.Module,int32)int32
//go:linkname Fn36699 github.com/mpyw/gophper-wasm/php/p248.Fn36699
func Fn36699(*base.Module,int32,int32)int32
//go:linkname Fn36709 github.com/mpyw/gophper-wasm/php/p145.Fn36709
func Fn36709(*base.Module,int32)int32
//go:linkname Fn36713 github.com/mpyw/gophper-wasm/php/p265.Fn36713
func Fn36713(*base.Module,int32,int32,int32)
//go:linkname Fn36714 github.com/mpyw/gophper-wasm/php/p269.Fn36714
func Fn36714(*base.Module,int32)int32
//go:linkname Fn36788 github.com/mpyw/gophper-wasm/php/p105.Fn36788
func Fn36788(*base.Module,int32,int32)int32
//go:linkname Fn36922 github.com/mpyw/gophper-wasm/php/p35.Fn36922
func Fn36922(*base.Module,int32)
//go:linkname Fn36923 github.com/mpyw/gophper-wasm/php/p245.Fn36923
func Fn36923(*base.Module,int32,int32,int32,int32)
//go:linkname Fn36924 github.com/mpyw/gophper-wasm/php/p272.Fn36924
func Fn36924(*base.Module,int32,int32,int32,int32)
//go:linkname Fn37036 github.com/mpyw/gophper-wasm/php/p268.Fn37036
func Fn37036(*base.Module)
//go:linkname Fn37110 github.com/mpyw/gophper-wasm/php/p257.Fn37110
func Fn37110(*base.Module,int32,int32,int32)int32
//go:linkname Fn37376 github.com/mpyw/gophper-wasm/php/p258.Fn37376
func Fn37376(*base.Module,int32,int64)int32
//go:linkname Fn37402 github.com/mpyw/gophper-wasm/php/p181.Fn37402
func Fn37402(*base.Module,int32)int32
//go:linkname Fn37425 github.com/mpyw/gophper-wasm/php/p265.Fn37425
func Fn37425(*base.Module,int32,int32,int64)int64
//go:linkname Fn37521 github.com/mpyw/gophper-wasm/php/p273.Fn37521
func Fn37521(*base.Module,int32,int64)int32
//go:linkname Fn37541 github.com/mpyw/gophper-wasm/php/p265.Fn37541
func Fn37541(*base.Module,int32,int32)int32
//go:linkname Fn37544 github.com/mpyw/gophper-wasm/php/p245.Fn37544
func Fn37544(*base.Module,int32,int32,int32)int32
//go:linkname Fn37744 github.com/mpyw/gophper-wasm/php/p271.Fn37744
func Fn37744(*base.Module,int32)int32
//go:linkname Fn37745 github.com/mpyw/gophper-wasm/php/p272.Fn37745
func Fn37745(*base.Module,int32,int64,int32)int32
//go:linkname Fn37753 github.com/mpyw/gophper-wasm/php/p26.Fn37753
func Fn37753(*base.Module,int32)
//go:linkname Fn37754 github.com/mpyw/gophper-wasm/php/p272.Fn37754
func Fn37754(*base.Module,int32,int32)int32
//go:linkname Fn37763 github.com/mpyw/gophper-wasm/php/p272.Fn37763
func Fn37763(*base.Module)
//go:linkname Fn37790 github.com/mpyw/gophper-wasm/php/p269.Fn37790
func Fn37790(*base.Module,int32,int32,int32,int32)
//go:linkname Fn37797 github.com/mpyw/gophper-wasm/php/p230.Fn37797
func Fn37797(*base.Module)
//go:linkname Fn37801 github.com/mpyw/gophper-wasm/php/p255.Fn37801
func Fn37801(*base.Module,int32,int32)
//go:linkname Fn37805 github.com/mpyw/gophper-wasm/php/p145.Fn37805
func Fn37805(*base.Module,int32,int32)int32
//go:linkname Fn37806 github.com/mpyw/gophper-wasm/php/p203.Fn37806
func Fn37806(*base.Module,int32)int32
//go:linkname Fn37810 github.com/mpyw/gophper-wasm/php/p255.Fn37810
func Fn37810(*base.Module,int32,int32)int32
//go:linkname Fn37813 github.com/mpyw/gophper-wasm/php/p202.Fn37813
func Fn37813(*base.Module,int64,int32)int32
//go:linkname Fn37816 github.com/mpyw/gophper-wasm/php/p269.Fn37816
func Fn37816(*base.Module,int32,int32,int32,int32)
//go:linkname Fn37838 github.com/mpyw/gophper-wasm/php/p272.Fn37838
func Fn37838(*base.Module,int32)int32
//go:linkname Fn37880 github.com/mpyw/gophper-wasm/php/p196.Fn37880
func Fn37880(*base.Module,float64)float64
//go:linkname Fn37887 github.com/mpyw/gophper-wasm/php/p143.Fn37887
func Fn37887(*base.Module,float64,float64)float64
//go:linkname Fn37939 github.com/mpyw/gophper-wasm/php/p187.Fn37939
func Fn37939(*base.Module,int32,int32,int32)int32
//go:linkname Fn37958 github.com/mpyw/gophper-wasm/php/p270.Fn37958
func Fn37958(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn37968 github.com/mpyw/gophper-wasm/php/p253.Fn37968
func Fn37968(*base.Module,int32)int32
//go:linkname Fn37983 github.com/mpyw/gophper-wasm/php/p267.Fn37983
func Fn37983(*base.Module,int32,int32,int32)int32
//go:linkname Fn37985 github.com/mpyw/gophper-wasm/php/p223.Fn37985
func Fn37985(*base.Module,int32,int32)int32
//go:linkname Fn37989 github.com/mpyw/gophper-wasm/php/p225.Fn37989
func Fn37989(*base.Module,int32,int32)int32
//go:linkname Fn37990 github.com/mpyw/gophper-wasm/php/p265.Fn37990
func Fn37990(*base.Module,int32,int32)int32
//go:linkname Fn37991 github.com/mpyw/gophper-wasm/php/p272.Fn37991
func Fn37991(*base.Module,int32,int32)int32
//go:linkname Fn37993 github.com/mpyw/gophper-wasm/php/p270.Fn37993
func Fn37993(*base.Module,int32)int32
//go:linkname Fn37997 github.com/mpyw/gophper-wasm/php/p172.Fn37997
func Fn37997(*base.Module,int32)int32
//go:linkname Fn38000 github.com/mpyw/gophper-wasm/php/p96.Fn38000
func Fn38000(*base.Module,int32,int32,int32)int32
//go:linkname Fn38006 github.com/mpyw/gophper-wasm/php/p139.Fn38006
func Fn38006(*base.Module,int32,int32)int32
//go:linkname Fn38010 github.com/mpyw/gophper-wasm/php/p268.Fn38010
func Fn38010(*base.Module,int32,int32,int32)int32
//go:linkname Fn38022 github.com/mpyw/gophper-wasm/php/p67.Fn38022
func Fn38022(*base.Module,int32)int32
//go:linkname Fn38023 github.com/mpyw/gophper-wasm/php/p130.Fn38023
func Fn38023(*base.Module,int32)
//go:linkname Fn38024 github.com/mpyw/gophper-wasm/php/p264.Fn38024
func Fn38024(*base.Module,int32,int32)int32
//go:linkname Fn38025 github.com/mpyw/gophper-wasm/php/p155.Fn38025
func Fn38025(*base.Module,int32,int32)int32
