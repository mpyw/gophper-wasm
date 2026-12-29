//go:build !arm64 && !amd64

package p252
import(base"github.com/mpyw/gophper-wasm/php/base"
_"unsafe"
)
//go:linkname Fn219 github.com/mpyw/gophper-wasm/php/p159.Fn219
func Fn219(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn443 github.com/mpyw/gophper-wasm/php/p251.Fn443
func Fn443(*base.Module,int32,int32,int32)
//go:linkname Fn448 github.com/mpyw/gophper-wasm/php/p258.Fn448
func Fn448(*base.Module,int32)
//go:linkname Fn464 github.com/mpyw/gophper-wasm/php/p267.Fn464
func Fn464(*base.Module,int32)int32
//go:linkname Fn636 github.com/mpyw/gophper-wasm/php/p224.Fn636
func Fn636(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn637 github.com/mpyw/gophper-wasm/php/p256.Fn637
func Fn637(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn917 github.com/mpyw/gophper-wasm/php/p139.Fn917
func Fn917(*base.Module,int32,int32,int32)int32
//go:linkname Fn960 github.com/mpyw/gophper-wasm/php/p186.Fn960
func Fn960(*base.Module)int32
//go:linkname Fn1051 github.com/mpyw/gophper-wasm/php/p237.Fn1051
func Fn1051(*base.Module,int32,int32)int32
//go:linkname Fn1293 github.com/mpyw/gophper-wasm/php/p270.Fn1293
func Fn1293(*base.Module,int32)
//go:linkname Fn1296 github.com/mpyw/gophper-wasm/php/p265.Fn1296
func Fn1296(*base.Module,int32,int32)
//go:linkname Fn1299 github.com/mpyw/gophper-wasm/php/p175.Fn1299
func Fn1299(*base.Module,int32,int32)int32
//go:linkname Fn1301 github.com/mpyw/gophper-wasm/php/p128.Fn1301
func Fn1301(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn1428 github.com/mpyw/gophper-wasm/php/p268.Fn1428
func Fn1428(*base.Module,int32,int32)
//go:linkname Fn1446 github.com/mpyw/gophper-wasm/php/p238.Fn1446
func Fn1446(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn1450 github.com/mpyw/gophper-wasm/php/p205.Fn1450
func Fn1450(*base.Module,int32,int32,int32)int32
//go:linkname Fn1488 github.com/mpyw/gophper-wasm/php/p246.Fn1488
func Fn1488(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn1518 github.com/mpyw/gophper-wasm/php/p237.Fn1518
func Fn1518(*base.Module,int32,int32,int32)
//go:linkname Fn1668 github.com/mpyw/gophper-wasm/php/p222.Fn1668
func Fn1668(*base.Module,int32,int32)
//go:linkname Fn1673 github.com/mpyw/gophper-wasm/php/p271.Fn1673
func Fn1673(*base.Module,int32,int64,int32)
//go:linkname Fn1735 github.com/mpyw/gophper-wasm/php/p187.Fn1735
func Fn1735(*base.Module,int32,int32,int32)
//go:linkname Fn1769 github.com/mpyw/gophper-wasm/php/p270.Fn1769
func Fn1769(*base.Module,int32,int32,int32)int32
//go:linkname Fn1784 github.com/mpyw/gophper-wasm/php/p271.Fn1784
func Fn1784(*base.Module,int32)
//go:linkname Fn1792 github.com/mpyw/gophper-wasm/php/p271.Fn1792
func Fn1792(*base.Module)int32
//go:linkname Fn1795 github.com/mpyw/gophper-wasm/php/p269.Fn1795
func Fn1795(*base.Module)int32
//go:linkname Fn1813 github.com/mpyw/gophper-wasm/php/p234.Fn1813
func Fn1813(*base.Module,int32)
//go:linkname Fn1846 github.com/mpyw/gophper-wasm/php/p192.Fn1846
func Fn1846(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn1850 github.com/mpyw/gophper-wasm/php/p229.Fn1850
func Fn1850(*base.Module,int32,int32,int32)int32
//go:linkname Fn1860 github.com/mpyw/gophper-wasm/php/p151.Fn1860
func Fn1860(*base.Module,int32,int32,int32)int32
//go:linkname Fn1920 github.com/mpyw/gophper-wasm/php/p265.Fn1920
func Fn1920(*base.Module,int32,int32,int32)
//go:linkname Fn1955 github.com/mpyw/gophper-wasm/php/p257.Fn1955
func Fn1955(*base.Module,int32,int32,int32)
//go:linkname Fn1984 github.com/mpyw/gophper-wasm/php/p246.Fn1984
func Fn1984(*base.Module,int32)
//go:linkname Fn1987 github.com/mpyw/gophper-wasm/php/p236.Fn1987
func Fn1987(*base.Module,int32,int32,int32)
//go:linkname Fn2297 github.com/mpyw/gophper-wasm/php/p264.Fn2297
func Fn2297(*base.Module,int32,int32)
//go:linkname Fn3096 github.com/mpyw/gophper-wasm/php/p266.Fn3096
func Fn3096(*base.Module,int32)
//go:linkname Fn3787 github.com/mpyw/gophper-wasm/php/p259.Fn3787
func Fn3787(*base.Module,int32,int32,int32)int32
//go:linkname Fn3912 github.com/mpyw/gophper-wasm/php/p271.Fn3912
func Fn3912(*base.Module,int32,int32,int32)
//go:linkname Fn4149 github.com/mpyw/gophper-wasm/php/p273.Fn4149
func Fn4149(*base.Module,int32,int32)
//go:linkname Fn4328 github.com/mpyw/gophper-wasm/php/p270.Fn4328
func Fn4328(*base.Module,int32,int32)int32
//go:linkname Fn5223 github.com/mpyw/gophper-wasm/php/p260.Fn5223
func Fn5223(*base.Module)
//go:linkname Fn5224 github.com/mpyw/gophper-wasm/php/p257.Fn5224
func Fn5224(*base.Module)
//go:linkname Fn5232 github.com/mpyw/gophper-wasm/php/p248.Fn5232
func Fn5232(*base.Module,int32)
//go:linkname Fn5354 github.com/mpyw/gophper-wasm/php/p260.Fn5354
func Fn5354(*base.Module,int32,int32)int32
//go:linkname Fn5373 github.com/mpyw/gophper-wasm/php/p222.Fn5373
func Fn5373(*base.Module,int32)int32
//go:linkname Fn6483 github.com/mpyw/gophper-wasm/php/p164.Fn6483
func Fn6483(*base.Module,int32,int32,int32,int32)
//go:linkname Fn6484 github.com/mpyw/gophper-wasm/php/p198.Fn6484
func Fn6484(*base.Module,int32,int32,int32)
//go:linkname Fn6486 github.com/mpyw/gophper-wasm/php/p38.Fn6486
func Fn6486(*base.Module,int32,int32,int32)int32
//go:linkname Fn6496 github.com/mpyw/gophper-wasm/php/p250.Fn6496
func Fn6496(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn6498 github.com/mpyw/gophper-wasm/php/p247.Fn6498
func Fn6498(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn6501 github.com/mpyw/gophper-wasm/php/p217.Fn6501
func Fn6501(*base.Module,int32,int32)int32
//go:linkname Fn6502 github.com/mpyw/gophper-wasm/php/p198.Fn6502
func Fn6502(*base.Module,int32,int32,int32,int32)
//go:linkname Fn6514 github.com/mpyw/gophper-wasm/php/p152.Fn6514
func Fn6514(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn6521 github.com/mpyw/gophper-wasm/php/p250.Fn6521
func Fn6521(*base.Module,int32,int64)
//go:linkname Fn6522 github.com/mpyw/gophper-wasm/php/p269.Fn6522
func Fn6522(*base.Module,int32,int64)
//go:linkname Fn6587 github.com/mpyw/gophper-wasm/php/p122.Fn6587
func Fn6587(*base.Module,int32,int32)int32
//go:linkname Fn6589 github.com/mpyw/gophper-wasm/php/p233.Fn6589
func Fn6589(*base.Module,int32,int32,int32,float64,float64,int32,int32,int64)int32
//go:linkname Fn7621 github.com/mpyw/gophper-wasm/php/p245.Fn7621
func Fn7621(*base.Module,int32,int32,int32)int32
//go:linkname Fn7832 github.com/mpyw/gophper-wasm/php/p236.Fn7832
func Fn7832(*base.Module,int32,int32,int32,int32)
//go:linkname Fn7834 github.com/mpyw/gophper-wasm/php/p270.Fn7834
func Fn7834(*base.Module,int32,int32,int32)
//go:linkname Fn7880 github.com/mpyw/gophper-wasm/php/p251.Fn7880
func Fn7880(*base.Module,int32)
//go:linkname Fn8125 github.com/mpyw/gophper-wasm/php/p212.Fn8125
func Fn8125(*base.Module,int32)int32
//go:linkname Fn8128 github.com/mpyw/gophper-wasm/php/p149.Fn8128
func Fn8128(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn8268 github.com/mpyw/gophper-wasm/php/p225.Fn8268
func Fn8268(*base.Module,int32)int64
//go:linkname Fn8297 github.com/mpyw/gophper-wasm/php/p191.Fn8297
func Fn8297(*base.Module,int32,int32,int32)int32
//go:linkname Fn8303 github.com/mpyw/gophper-wasm/php/p240.Fn8303
func Fn8303(*base.Module,int32,int32,int32)
//go:linkname Fn8446 github.com/mpyw/gophper-wasm/php/p245.Fn8446
func Fn8446(*base.Module,int32,int32,int32)int32
//go:linkname Fn8766 github.com/mpyw/gophper-wasm/php/p90.Fn8766
func Fn8766(*base.Module,int32)
//go:linkname Fn9005 github.com/mpyw/gophper-wasm/php/p271.Fn9005
func Fn9005(*base.Module)
//go:linkname Fn9007 github.com/mpyw/gophper-wasm/php/p226.Fn9007
func Fn9007(*base.Module,int32,int32)
//go:linkname Fn9008 github.com/mpyw/gophper-wasm/php/p271.Fn9008
func Fn9008(*base.Module)
//go:linkname Fn9360 github.com/mpyw/gophper-wasm/php/p160.Fn9360
func Fn9360(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn9754 github.com/mpyw/gophper-wasm/php/p244.Fn9754
func Fn9754(*base.Module,int32,int32,int32)int32
//go:linkname Fn9795 github.com/mpyw/gophper-wasm/php/p189.Fn9795
func Fn9795(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn9848 github.com/mpyw/gophper-wasm/php/p100.Fn9848
func Fn9848(*base.Module,int32)
//go:linkname Fn9849 github.com/mpyw/gophper-wasm/php/p190.Fn9849
func Fn9849(*base.Module,int32,int32)
//go:linkname Fn9884 github.com/mpyw/gophper-wasm/php/p265.Fn9884
func Fn9884(*base.Module,int32,int32)int32
//go:linkname Fn9887 github.com/mpyw/gophper-wasm/php/p215.Fn9887
func Fn9887(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn9927 github.com/mpyw/gophper-wasm/php/p158.Fn9927
func Fn9927(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn9934 github.com/mpyw/gophper-wasm/php/p269.Fn9934
func Fn9934(*base.Module,int32)int32
//go:linkname Fn9947 github.com/mpyw/gophper-wasm/php/p226.Fn9947
func Fn9947(*base.Module,int32,int32,int32)
//go:linkname Fn9952 github.com/mpyw/gophper-wasm/php/p266.Fn9952
func Fn9952(*base.Module,int32,int32)int32
//go:linkname Fn10018 github.com/mpyw/gophper-wasm/php/p240.Fn10018
func Fn10018(*base.Module,int32,int32)int32
//go:linkname Fn10541 github.com/mpyw/gophper-wasm/php/p99.Fn10541
func Fn10541(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int64,int32,int32)int32
//go:linkname Fn10547 github.com/mpyw/gophper-wasm/php/p259.Fn10547
func Fn10547(*base.Module,int32)int32
//go:linkname Fn10898 github.com/mpyw/gophper-wasm/php/p70.Fn10898
func Fn10898(*base.Module,int32,int32,int32,int32)
//go:linkname Fn10920 github.com/mpyw/gophper-wasm/php/p271.Fn10920
func Fn10920(*base.Module)
//go:linkname Fn10962 github.com/mpyw/gophper-wasm/php/p265.Fn10962
func Fn10962(*base.Module,int32,int32)int32
//go:linkname Fn11006 github.com/mpyw/gophper-wasm/php/p225.Fn11006
func Fn11006(*base.Module,int32)
//go:linkname Fn11035 github.com/mpyw/gophper-wasm/php/p108.Fn11035
func Fn11035(*base.Module,int32,int32,int32)
//go:linkname Fn11079 github.com/mpyw/gophper-wasm/php/p268.Fn11079
func Fn11079(*base.Module)int32
//go:linkname Fn11088 github.com/mpyw/gophper-wasm/php/p270.Fn11088
func Fn11088(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11185 github.com/mpyw/gophper-wasm/php/p244.Fn11185
func Fn11185(*base.Module)
//go:linkname Fn11188 github.com/mpyw/gophper-wasm/php/p253.Fn11188
func Fn11188(*base.Module,int32)
//go:linkname Fn11193 github.com/mpyw/gophper-wasm/php/p264.Fn11193
func Fn11193(*base.Module,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn11211 github.com/mpyw/gophper-wasm/php/p186.Fn11211
func Fn11211(*base.Module,int32,int32,int32)int32
//go:linkname Fn11213 github.com/mpyw/gophper-wasm/php/p259.Fn11213
func Fn11213(*base.Module,int32)int32
//go:linkname Fn11218 github.com/mpyw/gophper-wasm/php/p269.Fn11218
func Fn11218(*base.Module,int32)int32
//go:linkname Fn11225 github.com/mpyw/gophper-wasm/php/p137.Fn11225
func Fn11225(*base.Module,int32,int64,int32)int32
//go:linkname Fn11241 github.com/mpyw/gophper-wasm/php/p147.Fn11241
func Fn11241(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn11401 github.com/mpyw/gophper-wasm/php/p232.Fn11401
func Fn11401(*base.Module,int32,int32,int32)
//go:linkname Fn11410 github.com/mpyw/gophper-wasm/php/p267.Fn11410
func Fn11410(*base.Module,int32,int32,int32)
//go:linkname Fn11415 github.com/mpyw/gophper-wasm/php/p226.Fn11415
func Fn11415(*base.Module,int32)
//go:linkname Fn11434 github.com/mpyw/gophper-wasm/php/p249.Fn11434
func Fn11434(*base.Module)int32
//go:linkname Fn11438 github.com/mpyw/gophper-wasm/php/p249.Fn11438
func Fn11438(*base.Module)int32
//go:linkname Fn11440 github.com/mpyw/gophper-wasm/php/p249.Fn11440
func Fn11440(*base.Module)int32
//go:linkname Fn11454 github.com/mpyw/gophper-wasm/php/p259.Fn11454
func Fn11454(*base.Module,int32)int32
//go:linkname Fn11458 github.com/mpyw/gophper-wasm/php/p251.Fn11458
func Fn11458(*base.Module,int32)
//go:linkname Fn11462 github.com/mpyw/gophper-wasm/php/p29.Fn11462
func Fn11462(*base.Module,int32)int32
//go:linkname Fn11465 github.com/mpyw/gophper-wasm/php/p23.Fn11465
func Fn11465(*base.Module,int32,int32,int32)int32
//go:linkname Fn11469 github.com/mpyw/gophper-wasm/php/p271.Fn11469
func Fn11469(*base.Module,int32,int32)int32
//go:linkname Fn11471 github.com/mpyw/gophper-wasm/php/p243.Fn11471
func Fn11471(*base.Module,int32)int32
//go:linkname Fn11472 github.com/mpyw/gophper-wasm/php/p106.Fn11472
func Fn11472(*base.Module,int32,int32)int32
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
//go:linkname Fn11514 github.com/mpyw/gophper-wasm/php/p267.Fn11514
func Fn11514(*base.Module,int32,int32,int32,int32)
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
//go:linkname Fn11567 github.com/mpyw/gophper-wasm/php/p270.Fn11567
func Fn11567(*base.Module,int32,int32)
//go:linkname Fn11574 github.com/mpyw/gophper-wasm/php/p254.Fn11574
func Fn11574(*base.Module,int32,int32,int32,int64)
//go:linkname Fn11576 github.com/mpyw/gophper-wasm/php/p251.Fn11576
func Fn11576(*base.Module,int32,int32,int32,int32)
//go:linkname Fn11577 github.com/mpyw/gophper-wasm/php/p241.Fn11577
func Fn11577(*base.Module,int32,int32,int32,int32)
//go:linkname Fn11639 github.com/mpyw/gophper-wasm/php/p221.Fn11639
func Fn11639(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn11970 github.com/mpyw/gophper-wasm/php/p254.Fn11970
func Fn11970(*base.Module,int32,int32,int64)int32
//go:linkname Fn11985 github.com/mpyw/gophper-wasm/php/p100.Fn11985
func Fn11985(*base.Module,int32,int32)int32
//go:linkname Fn11991 github.com/mpyw/gophper-wasm/php/p263.Fn11991
func Fn11991(*base.Module,int32,int64,int32,int32)int32
//go:linkname Fn12023 github.com/mpyw/gophper-wasm/php/p243.Fn12023
func Fn12023(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn12025 github.com/mpyw/gophper-wasm/php/p221.Fn12025
func Fn12025(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn12048 github.com/mpyw/gophper-wasm/php/p258.Fn12048
func Fn12048(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn12079 github.com/mpyw/gophper-wasm/php/p272.Fn12079
func Fn12079(*base.Module)
//go:linkname Fn12794 github.com/mpyw/gophper-wasm/php/p263.Fn12794
func Fn12794(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn13207 github.com/mpyw/gophper-wasm/php/p178.Fn13207
func Fn13207(*base.Module,int32)
//go:linkname Fn13227 github.com/mpyw/gophper-wasm/php/p91.Fn13227
func Fn13227(*base.Module,int32)int32
//go:linkname Fn13228 github.com/mpyw/gophper-wasm/php/p91.Fn13228
func Fn13228(*base.Module,int32)
//go:linkname Fn13251 github.com/mpyw/gophper-wasm/php/p214.Fn13251
func Fn13251(*base.Module,int32,int32,int32)int32
//go:linkname Fn13254 github.com/mpyw/gophper-wasm/php/p193.Fn13254
func Fn13254(*base.Module)int32
//go:linkname Fn13265 github.com/mpyw/gophper-wasm/php/p248.Fn13265
func Fn13265(*base.Module,int32)
//go:linkname Fn13279 github.com/mpyw/gophper-wasm/php/p55.Fn13279
func Fn13279(*base.Module,int32)int32
//go:linkname Fn13286 github.com/mpyw/gophper-wasm/php/p206.Fn13286
func Fn13286(*base.Module,int32,int32,int32)int32
//go:linkname Fn13291 github.com/mpyw/gophper-wasm/php/p191.Fn13291
func Fn13291(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn13293 github.com/mpyw/gophper-wasm/php/p203.Fn13293
func Fn13293(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn13301 github.com/mpyw/gophper-wasm/php/p166.Fn13301
func Fn13301(*base.Module,int32,int32)int32
//go:linkname Fn13302 github.com/mpyw/gophper-wasm/php/p181.Fn13302
func Fn13302(*base.Module,int32,int32)int32
//go:linkname Fn13311 github.com/mpyw/gophper-wasm/php/p161.Fn13311
func Fn13311(*base.Module,int32,int32,int32)int32
//go:linkname Fn13313 github.com/mpyw/gophper-wasm/php/p143.Fn13313
func Fn13313(*base.Module,int32)
//go:linkname Fn13318 github.com/mpyw/gophper-wasm/php/p150.Fn13318
func Fn13318(*base.Module,int32,int32)
//go:linkname Fn13327 github.com/mpyw/gophper-wasm/php/p260.Fn13327
func Fn13327(*base.Module,int32,int64)int32
//go:linkname Fn13345 github.com/mpyw/gophper-wasm/php/p183.Fn13345
func Fn13345(*base.Module,int32,int32)int32
//go:linkname Fn13433 github.com/mpyw/gophper-wasm/php/p240.Fn13433
func Fn13433(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn13513 github.com/mpyw/gophper-wasm/php/p271.Fn13513
func Fn13513(*base.Module,int32)int32
//go:linkname Fn13540 github.com/mpyw/gophper-wasm/php/p270.Fn13540
func Fn13540(*base.Module,int32)int32
//go:linkname Fn13541 github.com/mpyw/gophper-wasm/php/p264.Fn13541
func Fn13541(*base.Module,int32)int32
//go:linkname Fn13596 github.com/mpyw/gophper-wasm/php/p232.Fn13596
func Fn13596(*base.Module,int32)
//go:linkname Fn13600 github.com/mpyw/gophper-wasm/php/p209.Fn13600
func Fn13600(*base.Module,int32)
//go:linkname Fn13619 github.com/mpyw/gophper-wasm/php/p156.Fn13619
func Fn13619(*base.Module,int32)
//go:linkname Fn13624 github.com/mpyw/gophper-wasm/php/p265.Fn13624
func Fn13624(*base.Module,int32)
//go:linkname Fn13640 github.com/mpyw/gophper-wasm/php/p182.Fn13640
func Fn13640(*base.Module,int32)
//go:linkname Fn13655 github.com/mpyw/gophper-wasm/php/p178.Fn13655
func Fn13655(*base.Module,int32)int32
//go:linkname Fn13668 github.com/mpyw/gophper-wasm/php/p246.Fn13668
func Fn13668(*base.Module,int32)int32
//go:linkname Fn13678 github.com/mpyw/gophper-wasm/php/p262.Fn13678
func Fn13678(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn13685 github.com/mpyw/gophper-wasm/php/p153.Fn13685
func Fn13685(*base.Module,int32,int32)int32
//go:linkname Fn13700 github.com/mpyw/gophper-wasm/php/p262.Fn13700
func Fn13700(*base.Module,int32,int32)int32
//go:linkname Fn13772 github.com/mpyw/gophper-wasm/php/p271.Fn13772
func Fn13772(*base.Module,int32)int64
//go:linkname Fn13773 github.com/mpyw/gophper-wasm/php/p189.Fn13773
func Fn13773(*base.Module,int32,int32)int64
//go:linkname Fn13802 github.com/mpyw/gophper-wasm/php/p269.Fn13802
func Fn13802(*base.Module,int32)
//go:linkname Fn13803 github.com/mpyw/gophper-wasm/php/p257.Fn13803
func Fn13803(*base.Module,int32)
//go:linkname Fn13870 github.com/mpyw/gophper-wasm/php/p268.Fn13870
func Fn13870(*base.Module,int32,int32,int32)
//go:linkname Fn13872 github.com/mpyw/gophper-wasm/php/p269.Fn13872
func Fn13872(*base.Module,int32,int32,int32)
//go:linkname Fn13876 github.com/mpyw/gophper-wasm/php/p249.Fn13876
func Fn13876(*base.Module,int32,int32,int32)
//go:linkname Fn13877 github.com/mpyw/gophper-wasm/php/p248.Fn13877
func Fn13877(*base.Module,int32,int32,int32)
//go:linkname Fn13878 github.com/mpyw/gophper-wasm/php/p261.Fn13878
func Fn13878(*base.Module,int32,int32)
//go:linkname Fn14019 github.com/mpyw/gophper-wasm/php/p198.Fn14019
func Fn14019(*base.Module,int32,int32,int32)int32
//go:linkname Fn14035 github.com/mpyw/gophper-wasm/php/p226.Fn14035
func Fn14035(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn14047 github.com/mpyw/gophper-wasm/php/p215.Fn14047
func Fn14047(*base.Module,int32,int32,int32)int32
//go:linkname Fn14085 github.com/mpyw/gophper-wasm/php/p267.Fn14085
func Fn14085(*base.Module)int32
//go:linkname Fn14086 github.com/mpyw/gophper-wasm/php/p267.Fn14086
func Fn14086(*base.Module)int32
//go:linkname Fn14117 github.com/mpyw/gophper-wasm/php/p150.Fn14117
func Fn14117(*base.Module)int32
//go:linkname Fn14139 github.com/mpyw/gophper-wasm/php/p271.Fn14139
func Fn14139(*base.Module,int32,int32,int32)
//go:linkname Fn14149 github.com/mpyw/gophper-wasm/php/p271.Fn14149
func Fn14149(*base.Module,int32)
//go:linkname Fn14151 github.com/mpyw/gophper-wasm/php/p273.Fn14151
func Fn14151(*base.Module)
//go:linkname Fn14222 github.com/mpyw/gophper-wasm/php/p243.Fn14222
func Fn14222(*base.Module,int32,int32)int32
//go:linkname Fn14242 github.com/mpyw/gophper-wasm/php/p250.Fn14242
func Fn14242(*base.Module,int32)
//go:linkname Fn14317 github.com/mpyw/gophper-wasm/php/p265.Fn14317
func Fn14317(*base.Module,int32,int64)
//go:linkname Fn14319 github.com/mpyw/gophper-wasm/php/p233.Fn14319
func Fn14319(*base.Module,int32,int32,int32)int32
//go:linkname Fn14347 github.com/mpyw/gophper-wasm/php/p237.Fn14347
func Fn14347(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn14365 github.com/mpyw/gophper-wasm/php/p271.Fn14365
func Fn14365(*base.Module,int32,int32)
//go:linkname Fn14443 github.com/mpyw/gophper-wasm/php/p264.Fn14443
func Fn14443(*base.Module,int32,int32)int32
//go:linkname Fn14611 github.com/mpyw/gophper-wasm/php/p271.Fn14611
func Fn14611(*base.Module,int32,int32,int32,int32)
//go:linkname Fn14626 github.com/mpyw/gophper-wasm/php/p269.Fn14626
func Fn14626(*base.Module,int32,int32)int32
//go:linkname Fn14639 github.com/mpyw/gophper-wasm/php/p241.Fn14639
func Fn14639(*base.Module,int32,int32,int32)
//go:linkname Fn14706 github.com/mpyw/gophper-wasm/php/p271.Fn14706
func Fn14706(*base.Module,int32)int32
//go:linkname Fn14713 github.com/mpyw/gophper-wasm/php/p271.Fn14713
func Fn14713(*base.Module,int32)int32
//go:linkname Fn14991 github.com/mpyw/gophper-wasm/php/p122.Fn14991
func Fn14991(*base.Module,int32,int32,int32)int32
//go:linkname Fn15033 github.com/mpyw/gophper-wasm/php/p265.Fn15033
func Fn15033(*base.Module,int32,int32,int32)int32
//go:linkname Fn15070 github.com/mpyw/gophper-wasm/php/p256.Fn15070
func Fn15070(*base.Module,int32)int32
//go:linkname Fn15083 github.com/mpyw/gophper-wasm/php/p259.Fn15083
func Fn15083(*base.Module,int32,int32,int32)int32
//go:linkname Fn15097 github.com/mpyw/gophper-wasm/php/p255.Fn15097
func Fn15097(*base.Module,int32)
//go:linkname Fn15102 github.com/mpyw/gophper-wasm/php/p271.Fn15102
func Fn15102(*base.Module,int32,int32,int32)int32
//go:linkname Fn15123 github.com/mpyw/gophper-wasm/php/p272.Fn15123
func Fn15123(*base.Module,int32,int32,int32)int32
//go:linkname Fn15126 github.com/mpyw/gophper-wasm/php/p192.Fn15126
func Fn15126(*base.Module,int32,int32,int32)int32
//go:linkname Fn15127 github.com/mpyw/gophper-wasm/php/p150.Fn15127
func Fn15127(*base.Module,int32,int32)int32
//go:linkname Fn15129 github.com/mpyw/gophper-wasm/php/p262.Fn15129
func Fn15129(*base.Module,int32)
//go:linkname Fn15147 github.com/mpyw/gophper-wasm/php/p200.Fn15147
func Fn15147(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn15165 github.com/mpyw/gophper-wasm/php/p239.Fn15165
func Fn15165(*base.Module,int32,int32)
//go:linkname Fn15204 github.com/mpyw/gophper-wasm/php/p236.Fn15204
func Fn15204(*base.Module,int32,int32,int32)int32
//go:linkname Fn15344 github.com/mpyw/gophper-wasm/php/p176.Fn15344
func Fn15344(*base.Module)
//go:linkname Fn15359 github.com/mpyw/gophper-wasm/php/p98.Fn15359
func Fn15359(*base.Module,int32)
//go:linkname Fn15366 github.com/mpyw/gophper-wasm/php/p98.Fn15366
func Fn15366(*base.Module,int32)
//go:linkname Fn15372 github.com/mpyw/gophper-wasm/php/p272.Fn15372
func Fn15372(*base.Module,int32,int32,int32)int32
//go:linkname Fn15386 github.com/mpyw/gophper-wasm/php/p247.Fn15386
func Fn15386(*base.Module,int32,int32,int32)int32
//go:linkname Fn15399 github.com/mpyw/gophper-wasm/php/p214.Fn15399
func Fn15399(*base.Module,int32,int32)int32
//go:linkname Fn15428 github.com/mpyw/gophper-wasm/php/p242.Fn15428
func Fn15428(*base.Module,int32,int32,int32)
//go:linkname Fn15509 github.com/mpyw/gophper-wasm/php/p270.Fn15509
func Fn15509(*base.Module,int32,int32)
//go:linkname Fn15539 github.com/mpyw/gophper-wasm/php/p219.Fn15539
func Fn15539(*base.Module,int32,int32,int32)int32
//go:linkname Fn15573 github.com/mpyw/gophper-wasm/php/p269.Fn15573
func Fn15573(*base.Module,int32,int32)int32
//go:linkname Fn15574 github.com/mpyw/gophper-wasm/php/p236.Fn15574
func Fn15574(*base.Module,int32,int32)
//go:linkname Fn15578 github.com/mpyw/gophper-wasm/php/p261.Fn15578
func Fn15578(*base.Module,int32)int32
//go:linkname Fn15604 github.com/mpyw/gophper-wasm/php/p263.Fn15604
func Fn15604(*base.Module,int32,int32,int32,int32,int32,int32)
//go:linkname Fn15665 github.com/mpyw/gophper-wasm/php/p235.Fn15665
func Fn15665(*base.Module,int32,int32,int32)
//go:linkname Fn15793 github.com/mpyw/gophper-wasm/php/p215.Fn15793
func Fn15793(*base.Module,int32)
//go:linkname Fn15803 github.com/mpyw/gophper-wasm/php/p230.Fn15803
func Fn15803(*base.Module,int32,int32)int32
//go:linkname Fn16021 github.com/mpyw/gophper-wasm/php/p38.Fn16021
func Fn16021(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn16100 github.com/mpyw/gophper-wasm/php/p163.Fn16100
func Fn16100(*base.Module,int32,int32,int32)int32
//go:linkname Fn16427 github.com/mpyw/gophper-wasm/php/p140.Fn16427
func Fn16427(*base.Module,int32)
//go:linkname Fn16442 github.com/mpyw/gophper-wasm/php/p268.Fn16442
func Fn16442(*base.Module,int32)int32
//go:linkname Fn16470 github.com/mpyw/gophper-wasm/php/p67.Fn16470
func Fn16470(*base.Module,int32)int32
//go:linkname Fn16545 github.com/mpyw/gophper-wasm/php/p222.Fn16545
func Fn16545(*base.Module,int32,int32,int32)int32
//go:linkname Fn16546 github.com/mpyw/gophper-wasm/php/p273.Fn16546
func Fn16546(*base.Module,int32,int32)int32
//go:linkname Fn16669 github.com/mpyw/gophper-wasm/php/p272.Fn16669
func Fn16669(*base.Module,int32)int32
//go:linkname Fn16699 github.com/mpyw/gophper-wasm/php/p270.Fn16699
func Fn16699(*base.Module,int32,int32,int32)
//go:linkname Fn16748 github.com/mpyw/gophper-wasm/php/p259.Fn16748
func Fn16748(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn16897 github.com/mpyw/gophper-wasm/php/p265.Fn16897
func Fn16897(*base.Module,int32)
//go:linkname Fn17193 github.com/mpyw/gophper-wasm/php/p272.Fn17193
func Fn17193(*base.Module,int32)
//go:linkname Fn17205 github.com/mpyw/gophper-wasm/php/p233.Fn17205
func Fn17205(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn17213 github.com/mpyw/gophper-wasm/php/p204.Fn17213
func Fn17213(*base.Module,int32,int32)int32
//go:linkname Fn17237 github.com/mpyw/gophper-wasm/php/p270.Fn17237
func Fn17237(*base.Module,int32,int32,int32)int32
//go:linkname Fn17281 github.com/mpyw/gophper-wasm/php/p269.Fn17281
func Fn17281(*base.Module,int32)int32
//go:linkname Fn17283 github.com/mpyw/gophper-wasm/php/p268.Fn17283
func Fn17283(*base.Module,int32)int32
//go:linkname Fn17285 github.com/mpyw/gophper-wasm/php/p220.Fn17285
func Fn17285(*base.Module,int32)
//go:linkname Fn17286 github.com/mpyw/gophper-wasm/php/p240.Fn17286
func Fn17286(*base.Module,int32)
//go:linkname Fn17288 github.com/mpyw/gophper-wasm/php/p171.Fn17288
func Fn17288(*base.Module,int32)int32
//go:linkname Fn17299 github.com/mpyw/gophper-wasm/php/p88.Fn17299
func Fn17299(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn17305 github.com/mpyw/gophper-wasm/php/p260.Fn17305
func Fn17305(*base.Module,int32)
//go:linkname Fn17309 github.com/mpyw/gophper-wasm/php/p271.Fn17309
func Fn17309(*base.Module)int32
//go:linkname Fn17316 github.com/mpyw/gophper-wasm/php/p268.Fn17316
func Fn17316(*base.Module,int32,int32)int32
//go:linkname Fn17317 github.com/mpyw/gophper-wasm/php/p272.Fn17317
func Fn17317(*base.Module,int32,int32,int32)int32
//go:linkname Fn17351 github.com/mpyw/gophper-wasm/php/p203.Fn17351
func Fn17351(*base.Module,int32,int32,int32)int32
//go:linkname Fn17391 github.com/mpyw/gophper-wasm/php/p272.Fn17391
func Fn17391(*base.Module,int32,int32,int32)int32
//go:linkname Fn17710 github.com/mpyw/gophper-wasm/php/p265.Fn17710
func Fn17710(*base.Module,int32)int32
//go:linkname Fn17808 github.com/mpyw/gophper-wasm/php/p267.Fn17808
func Fn17808(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn17917 github.com/mpyw/gophper-wasm/php/p272.Fn17917
func Fn17917(*base.Module)int32
//go:linkname Fn17923 github.com/mpyw/gophper-wasm/php/p249.Fn17923
func Fn17923(*base.Module,int32)int32
//go:linkname Fn17928 github.com/mpyw/gophper-wasm/php/p74.Fn17928
func Fn17928(*base.Module)
//go:linkname Fn17929 github.com/mpyw/gophper-wasm/php/p74.Fn17929
func Fn17929(*base.Module,int32,int32,int32)
//go:linkname Fn17930 github.com/mpyw/gophper-wasm/php/p74.Fn17930
func Fn17930(*base.Module,int32,int32,int32,int32)
//go:linkname Fn17955 github.com/mpyw/gophper-wasm/php/p230.Fn17955
func Fn17955(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn17981 github.com/mpyw/gophper-wasm/php/p266.Fn17981
func Fn17981(*base.Module,int32)
//go:linkname Fn17984 github.com/mpyw/gophper-wasm/php/p272.Fn17984
func Fn17984(*base.Module)int32
//go:linkname Fn17985 github.com/mpyw/gophper-wasm/php/p268.Fn17985
func Fn17985(*base.Module,int32)
//go:linkname Fn17987 github.com/mpyw/gophper-wasm/php/p185.Fn17987
func Fn17987(*base.Module,int32,int32,int32)int32
//go:linkname Fn17992 github.com/mpyw/gophper-wasm/php/p155.Fn17992
func Fn17992(*base.Module,int32,int32,int32)int32
//go:linkname Fn17994 github.com/mpyw/gophper-wasm/php/p237.Fn17994
func Fn17994(*base.Module,int32,int32,int32)int32
//go:linkname Fn18072 github.com/mpyw/gophper-wasm/php/p267.Fn18072
func Fn18072(*base.Module,int32,int32)int32
//go:linkname Fn18082 github.com/mpyw/gophper-wasm/php/p270.Fn18082
func Fn18082(*base.Module,int32)int32
//go:linkname Fn18182 github.com/mpyw/gophper-wasm/php/p264.Fn18182
func Fn18182(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn18183 github.com/mpyw/gophper-wasm/php/p259.Fn18183
func Fn18183(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn18459 github.com/mpyw/gophper-wasm/php/p266.Fn18459
func Fn18459(*base.Module,int32)
//go:linkname Fn18470 github.com/mpyw/gophper-wasm/php/p267.Fn18470
func Fn18470(*base.Module,int32)
//go:linkname Fn18716 github.com/mpyw/gophper-wasm/php/p241.Fn18716
func Fn18716(*base.Module,int32,int32)int32
//go:linkname Fn18785 github.com/mpyw/gophper-wasm/php/p270.Fn18785
func Fn18785(*base.Module,int32,int32)int32
//go:linkname Fn18826 github.com/mpyw/gophper-wasm/php/p74.Fn18826
func Fn18826(*base.Module,int32,int32,int32)int32
//go:linkname Fn18827 github.com/mpyw/gophper-wasm/php/p74.Fn18827
func Fn18827(*base.Module,int32,int32,int32)int32
//go:linkname Fn18829 github.com/mpyw/gophper-wasm/php/p267.Fn18829
func Fn18829(*base.Module,int32,int32,int32)
//go:linkname Fn18831 github.com/mpyw/gophper-wasm/php/p265.Fn18831
func Fn18831(*base.Module,int32,int32,int32,int32)
//go:linkname Fn18836 github.com/mpyw/gophper-wasm/php/p271.Fn18836
func Fn18836(*base.Module,int32,int32,int32,int32)
//go:linkname Fn18855 github.com/mpyw/gophper-wasm/php/p270.Fn18855
func Fn18855(*base.Module,int32,int32,int32)int32
//go:linkname Fn18856 github.com/mpyw/gophper-wasm/php/p243.Fn18856
func Fn18856(*base.Module,int32,int32,int32)int32
//go:linkname Fn18860 github.com/mpyw/gophper-wasm/php/p271.Fn18860
func Fn18860(*base.Module,int32)int32
//go:linkname Fn18862 github.com/mpyw/gophper-wasm/php/p262.Fn18862
func Fn18862(*base.Module,int32,int32,int32)int32
//go:linkname Fn18865 github.com/mpyw/gophper-wasm/php/p267.Fn18865
func Fn18865(*base.Module,int32)int32
//go:linkname Fn18868 github.com/mpyw/gophper-wasm/php/p268.Fn18868
func Fn18868(*base.Module,int32)int32
//go:linkname Fn18869 github.com/mpyw/gophper-wasm/php/p267.Fn18869
func Fn18869(*base.Module,int32)int32
//go:linkname Fn18870 github.com/mpyw/gophper-wasm/php/p228.Fn18870
func Fn18870(*base.Module,int32,int64,int32)int32
//go:linkname Fn18872 github.com/mpyw/gophper-wasm/php/p262.Fn18872
func Fn18872(*base.Module,int32,int32,int32)int32
//go:linkname Fn18876 github.com/mpyw/gophper-wasm/php/p269.Fn18876
func Fn18876(*base.Module,int32)
//go:linkname Fn18877 github.com/mpyw/gophper-wasm/php/p268.Fn18877
func Fn18877(*base.Module)int32
//go:linkname Fn18878 github.com/mpyw/gophper-wasm/php/p266.Fn18878
func Fn18878(*base.Module,int32)
//go:linkname Fn18887 github.com/mpyw/gophper-wasm/php/p176.Fn18887
func Fn18887(*base.Module,int32)int32
//go:linkname Fn18902 github.com/mpyw/gophper-wasm/php/p211.Fn18902
func Fn18902(*base.Module,int32,int32)int32
//go:linkname Fn18936 github.com/mpyw/gophper-wasm/php/p261.Fn18936
func Fn18936(*base.Module,int32)
//go:linkname Fn19031 github.com/mpyw/gophper-wasm/php/p271.Fn19031
func Fn19031(*base.Module,int32)
//go:linkname Fn19065 github.com/mpyw/gophper-wasm/php/p239.Fn19065
func Fn19065(*base.Module,int32)int32
//go:linkname Fn19369 github.com/mpyw/gophper-wasm/php/p241.Fn19369
func Fn19369(*base.Module,int32)
//go:linkname Fn19435 github.com/mpyw/gophper-wasm/php/p271.Fn19435
func Fn19435(*base.Module)int32
//go:linkname Fn19446 github.com/mpyw/gophper-wasm/php/p273.Fn19446
func Fn19446(*base.Module,int32,int32)int32
//go:linkname Fn19715 github.com/mpyw/gophper-wasm/php/p99.Fn19715
func Fn19715(*base.Module,int32)int32
//go:linkname Fn19745 github.com/mpyw/gophper-wasm/php/p183.Fn19745
func Fn19745(*base.Module,int32,int32)int32
//go:linkname Fn19824 github.com/mpyw/gophper-wasm/php/p244.Fn19824
func Fn19824(*base.Module,int32,int32,int32)int32
//go:linkname Fn19981 github.com/mpyw/gophper-wasm/php/p272.Fn19981
func Fn19981(*base.Module,int32,int32)int32
//go:linkname Fn20067 github.com/mpyw/gophper-wasm/php/p272.Fn20067
func Fn20067(*base.Module,int32)
//go:linkname Fn20075 github.com/mpyw/gophper-wasm/php/p249.Fn20075
func Fn20075(*base.Module,int32,int32,int32)int32
//go:linkname Fn20470 github.com/mpyw/gophper-wasm/php/p259.Fn20470
func Fn20470(*base.Module,int32)
//go:linkname Fn20471 github.com/mpyw/gophper-wasm/php/p198.Fn20471
func Fn20471(*base.Module,int32,int32)
//go:linkname Fn20497 github.com/mpyw/gophper-wasm/php/p76.Fn20497
func Fn20497(*base.Module,int32,int32,int32)
//go:linkname Fn21734 github.com/mpyw/gophper-wasm/php/p243.Fn21734
func Fn21734(*base.Module,int32,int32)int32
//go:linkname Fn22128 github.com/mpyw/gophper-wasm/php/p180.Fn22128
func Fn22128(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn22302 github.com/mpyw/gophper-wasm/php/p219.Fn22302
func Fn22302(*base.Module,int32,int32)int32
//go:linkname Fn22303 github.com/mpyw/gophper-wasm/php/p258.Fn22303
func Fn22303(*base.Module,int32)int32
//go:linkname Fn22563 github.com/mpyw/gophper-wasm/php/p159.Fn22563
func Fn22563(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn22573 github.com/mpyw/gophper-wasm/php/p146.Fn22573
func Fn22573(*base.Module,int32)int32
//go:linkname Fn22798 github.com/mpyw/gophper-wasm/php/p213.Fn22798
func Fn22798(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn22847 github.com/mpyw/gophper-wasm/php/p25.Fn22847
func Fn22847(*base.Module,int32,int32,int32)
//go:linkname Fn22850 github.com/mpyw/gophper-wasm/php/p142.Fn22850
func Fn22850(*base.Module,int32)
//go:linkname Fn22852 github.com/mpyw/gophper-wasm/php/p261.Fn22852
func Fn22852(*base.Module,int32,int32)
//go:linkname Fn22862 github.com/mpyw/gophper-wasm/php/p25.Fn22862
func Fn22862(*base.Module,int32,int32,int32)
//go:linkname Fn22910 github.com/mpyw/gophper-wasm/php/p236.Fn22910
func Fn22910(*base.Module,int32,int32)
//go:linkname Fn22911 github.com/mpyw/gophper-wasm/php/p228.Fn22911
func Fn22911(*base.Module,int32)int32
//go:linkname Fn22912 github.com/mpyw/gophper-wasm/php/p260.Fn22912
func Fn22912(*base.Module,int32,int32)int32
//go:linkname Fn22913 github.com/mpyw/gophper-wasm/php/p25.Fn22913
func Fn22913(*base.Module,int32,int32,int32)
//go:linkname Fn22916 github.com/mpyw/gophper-wasm/php/p271.Fn22916
func Fn22916(*base.Module,int32,int64)
//go:linkname Fn22918 github.com/mpyw/gophper-wasm/php/p264.Fn22918
func Fn22918(*base.Module,int32)
//go:linkname Fn22925 github.com/mpyw/gophper-wasm/php/p114.Fn22925
func Fn22925(*base.Module,int32)
//go:linkname Fn22938 github.com/mpyw/gophper-wasm/php/p193.Fn22938
func Fn22938(*base.Module,int32)int32
//go:linkname Fn22964 github.com/mpyw/gophper-wasm/php/p254.Fn22964
func Fn22964(*base.Module,int32,int32,int32)int32
//go:linkname Fn23012 github.com/mpyw/gophper-wasm/php/p256.Fn23012
func Fn23012(*base.Module,int32,int32)int32
//go:linkname Fn23191 github.com/mpyw/gophper-wasm/php/p124.Fn23191
func Fn23191(*base.Module,int32,int32,int32)int32
//go:linkname Fn23400 github.com/mpyw/gophper-wasm/php/p201.Fn23400
func Fn23400(*base.Module,int32,int32)int32
//go:linkname Fn23436 github.com/mpyw/gophper-wasm/php/p240.Fn23436
func Fn23436(*base.Module,int32,int32,int32)
//go:linkname Fn23443 github.com/mpyw/gophper-wasm/php/p267.Fn23443
func Fn23443(*base.Module,int32,int32)int32
//go:linkname Fn23509 github.com/mpyw/gophper-wasm/php/p250.Fn23509
func Fn23509(*base.Module,int32,int32,int32)int32
//go:linkname Fn23898 github.com/mpyw/gophper-wasm/php/p61.Fn23898
func Fn23898(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn23989 github.com/mpyw/gophper-wasm/php/p151.Fn23989
func Fn23989(*base.Module,int32)
//go:linkname Fn24007 github.com/mpyw/gophper-wasm/php/p179.Fn24007
func Fn24007(*base.Module,int32,int32)int32
//go:linkname Fn24008 github.com/mpyw/gophper-wasm/php/p185.Fn24008
func Fn24008(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn24023 github.com/mpyw/gophper-wasm/php/p216.Fn24023
func Fn24023(*base.Module,int32)int32
//go:linkname Fn24078 github.com/mpyw/gophper-wasm/php/p145.Fn24078
func Fn24078(*base.Module,int32,int32,int32,int64)
//go:linkname Fn24083 github.com/mpyw/gophper-wasm/php/p139.Fn24083
func Fn24083(*base.Module,int32)
//go:linkname Fn24232 github.com/mpyw/gophper-wasm/php/p236.Fn24232
func Fn24232(*base.Module,int32,int32)int32
//go:linkname Fn24256 github.com/mpyw/gophper-wasm/php/p238.Fn24256
func Fn24256(*base.Module,int32,int64,int64)int32
//go:linkname Fn24257 github.com/mpyw/gophper-wasm/php/p238.Fn24257
func Fn24257(*base.Module,int32,int64,int64)int32
//go:linkname Fn24284 github.com/mpyw/gophper-wasm/php/p237.Fn24284
func Fn24284(*base.Module,int32)
//go:linkname Fn24299 github.com/mpyw/gophper-wasm/php/p263.Fn24299
func Fn24299(*base.Module,int32,int32)
//go:linkname Fn24309 github.com/mpyw/gophper-wasm/php/p261.Fn24309
func Fn24309(*base.Module,int32,int32,int32,int32)
//go:linkname Fn24311 github.com/mpyw/gophper-wasm/php/p269.Fn24311
func Fn24311(*base.Module,int32,int32,int32)int32
//go:linkname Fn24332 github.com/mpyw/gophper-wasm/php/p241.Fn24332
func Fn24332(*base.Module,int32,int32,int32)int32
//go:linkname Fn24341 github.com/mpyw/gophper-wasm/php/p266.Fn24341
func Fn24341(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn24373 github.com/mpyw/gophper-wasm/php/p271.Fn24373
func Fn24373(*base.Module,int32)
//go:linkname Fn24447 github.com/mpyw/gophper-wasm/php/p268.Fn24447
func Fn24447(*base.Module,int32,int32)
//go:linkname Fn24449 github.com/mpyw/gophper-wasm/php/p269.Fn24449
func Fn24449(*base.Module,int32,int32)
//go:linkname Fn24485 github.com/mpyw/gophper-wasm/php/p176.Fn24485
func Fn24485(*base.Module,int32,int32,int32,int32)
//go:linkname Fn24489 github.com/mpyw/gophper-wasm/php/p265.Fn24489
func Fn24489(*base.Module,int32,int32,int32)
//go:linkname Fn24491 github.com/mpyw/gophper-wasm/php/p260.Fn24491
func Fn24491(*base.Module,int32,int32,int32,int32)
//go:linkname Fn24524 github.com/mpyw/gophper-wasm/php/p272.Fn24524
func Fn24524(*base.Module,int32,int32)int32
//go:linkname Fn24637 github.com/mpyw/gophper-wasm/php/p244.Fn24637
func Fn24637(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn24684 github.com/mpyw/gophper-wasm/php/p246.Fn24684
func Fn24684(*base.Module,int32,int32,int32)int32
//go:linkname Fn24696 github.com/mpyw/gophper-wasm/php/p263.Fn24696
func Fn24696(*base.Module,int32)int32
//go:linkname Fn24699 github.com/mpyw/gophper-wasm/php/p267.Fn24699
func Fn24699(*base.Module,int32,int32)int32
//go:linkname Fn24725 github.com/mpyw/gophper-wasm/php/p76.Fn24725
func Fn24725(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn24753 github.com/mpyw/gophper-wasm/php/p260.Fn24753
func Fn24753(*base.Module,int32,int32,int32)
//go:linkname Fn24803 github.com/mpyw/gophper-wasm/php/p267.Fn24803
func Fn24803(*base.Module,int32)int32
//go:linkname Fn24832 github.com/mpyw/gophper-wasm/php/p237.Fn24832
func Fn24832(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn24896 github.com/mpyw/gophper-wasm/php/p249.Fn24896
func Fn24896(*base.Module,int32,int32)int32
//go:linkname Fn24989 github.com/mpyw/gophper-wasm/php/p273.Fn24989
func Fn24989(*base.Module,int32)
//go:linkname Fn24990 github.com/mpyw/gophper-wasm/php/p270.Fn24990
func Fn24990(*base.Module,int32)
//go:linkname Fn24991 github.com/mpyw/gophper-wasm/php/p221.Fn24991
func Fn24991(*base.Module,int32,int32)int32
//go:linkname Fn24995 github.com/mpyw/gophper-wasm/php/p253.Fn24995
func Fn24995(*base.Module,int32)
//go:linkname Fn25145 github.com/mpyw/gophper-wasm/php/p266.Fn25145
func Fn25145(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn25192 github.com/mpyw/gophper-wasm/php/p272.Fn25192
func Fn25192(*base.Module,int32,int32)int32
//go:linkname Fn25312 github.com/mpyw/gophper-wasm/php/p114.Fn25312
func Fn25312(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn25324 github.com/mpyw/gophper-wasm/php/p224.Fn25324
func Fn25324(*base.Module,int32,int32,int32)int32
//go:linkname Fn25366 github.com/mpyw/gophper-wasm/php/p240.Fn25366
func Fn25366(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn25384 github.com/mpyw/gophper-wasm/php/p249.Fn25384
func Fn25384(*base.Module,int32,int32,int32)
//go:linkname Fn25394 github.com/mpyw/gophper-wasm/php/p232.Fn25394
func Fn25394(*base.Module,int32,int32,int32)int32
//go:linkname Fn25396 github.com/mpyw/gophper-wasm/php/p269.Fn25396
func Fn25396(*base.Module,int32,int32,int32)int32
//go:linkname Fn25407 github.com/mpyw/gophper-wasm/php/p271.Fn25407
func Fn25407(*base.Module,int32)
//go:linkname Fn25425 github.com/mpyw/gophper-wasm/php/p265.Fn25425
func Fn25425(*base.Module,int32)
//go:linkname Fn25605 github.com/mpyw/gophper-wasm/php/p249.Fn25605
func Fn25605(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn25606 github.com/mpyw/gophper-wasm/php/p272.Fn25606
func Fn25606(*base.Module,int32,int32,int32)int32
//go:linkname Fn25607 github.com/mpyw/gophper-wasm/php/p272.Fn25607
func Fn25607(*base.Module,int32,int32,int32)int32
//go:linkname Fn25608 github.com/mpyw/gophper-wasm/php/p272.Fn25608
func Fn25608(*base.Module,int32,int32)int32
//go:linkname Fn25609 github.com/mpyw/gophper-wasm/php/p273.Fn25609
func Fn25609(*base.Module,int32)
//go:linkname Fn25808 github.com/mpyw/gophper-wasm/php/p267.Fn25808
func Fn25808(*base.Module,int32,int32)
//go:linkname Fn25816 github.com/mpyw/gophper-wasm/php/p264.Fn25816
func Fn25816(*base.Module,int32,int32)
//go:linkname Fn25836 github.com/mpyw/gophper-wasm/php/p267.Fn25836
func Fn25836(*base.Module,int32,int32,int32)
//go:linkname Fn25846 github.com/mpyw/gophper-wasm/php/p229.Fn25846
func Fn25846(*base.Module,int32,int32,int32)int32
//go:linkname Fn26098 github.com/mpyw/gophper-wasm/php/p268.Fn26098
func Fn26098(*base.Module,int32,int32,int32,int32)
//go:linkname Fn26111 github.com/mpyw/gophper-wasm/php/p267.Fn26111
func Fn26111(*base.Module,int32,int32)int32
//go:linkname Fn26114 github.com/mpyw/gophper-wasm/php/p272.Fn26114
func Fn26114(*base.Module,int32)
//go:linkname Fn26793 github.com/mpyw/gophper-wasm/php/p237.Fn26793
func Fn26793(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn26806 github.com/mpyw/gophper-wasm/php/p257.Fn26806
func Fn26806(*base.Module,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn26807 github.com/mpyw/gophper-wasm/php/p173.Fn26807
func Fn26807(*base.Module,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn26811 github.com/mpyw/gophper-wasm/php/p223.Fn26811
func Fn26811(*base.Module,int32,int32,int32,int32,int32,int32)
//go:linkname Fn27082 github.com/mpyw/gophper-wasm/php/p266.Fn27082
func Fn27082(*base.Module,int32,int32,int32,int32)
//go:linkname Fn27083 github.com/mpyw/gophper-wasm/php/p199.Fn27083
func Fn27083(*base.Module,int32,int32,int32,int32)
//go:linkname Fn27084 github.com/mpyw/gophper-wasm/php/p271.Fn27084
func Fn27084(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn27085 github.com/mpyw/gophper-wasm/php/p271.Fn27085
func Fn27085(*base.Module,int32,int32)
//go:linkname Fn27086 github.com/mpyw/gophper-wasm/php/p250.Fn27086
func Fn27086(*base.Module,int32)
//go:linkname Fn27134 github.com/mpyw/gophper-wasm/php/p153.Fn27134
func Fn27134(*base.Module,int32,int32,int32,int32)
//go:linkname Fn27146 github.com/mpyw/gophper-wasm/php/p188.Fn27146
func Fn27146(*base.Module,int32,int32,int32)int32
//go:linkname Fn27170 github.com/mpyw/gophper-wasm/php/p271.Fn27170
func Fn27170(*base.Module,int32,int32)int32
//go:linkname Fn29323 github.com/mpyw/gophper-wasm/php/p258.Fn29323
func Fn29323(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn29335 github.com/mpyw/gophper-wasm/php/p270.Fn29335
func Fn29335(*base.Module,int32,int32)int32
//go:linkname Fn29546 github.com/mpyw/gophper-wasm/php/p219.Fn29546
func Fn29546(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn29697 github.com/mpyw/gophper-wasm/php/p270.Fn29697
func Fn29697(*base.Module,int32,int32,int32)int32
//go:linkname Fn29721 github.com/mpyw/gophper-wasm/php/p144.Fn29721
func Fn29721(*base.Module,int32,int32,int32,int64,int32,int32)int64
//go:linkname Fn29743 github.com/mpyw/gophper-wasm/php/p208.Fn29743
func Fn29743(*base.Module,int32,int32,int32,int32,int64)int32
//go:linkname Fn30401 github.com/mpyw/gophper-wasm/php/p219.Fn30401
func Fn30401(*base.Module,int32)int32
//go:linkname Fn30730 github.com/mpyw/gophper-wasm/php/p270.Fn30730
func Fn30730(*base.Module,int32,int32)
//go:linkname Fn30732 github.com/mpyw/gophper-wasm/php/p239.Fn30732
func Fn30732(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn30786 github.com/mpyw/gophper-wasm/php/p248.Fn30786
func Fn30786(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn30802 github.com/mpyw/gophper-wasm/php/p251.Fn30802
func Fn30802(*base.Module,int32,int32)int32
//go:linkname Fn30820 github.com/mpyw/gophper-wasm/php/p266.Fn30820
func Fn30820(*base.Module,int32,int32)
//go:linkname Fn30827 github.com/mpyw/gophper-wasm/php/p255.Fn30827
func Fn30827(*base.Module,int32,int32)int32
//go:linkname Fn31601 github.com/mpyw/gophper-wasm/php/p250.Fn31601
func Fn31601(*base.Module,int32,int32)int32
//go:linkname Fn31667 github.com/mpyw/gophper-wasm/php/p265.Fn31667
func Fn31667(*base.Module,int32)int32
//go:linkname Fn31681 github.com/mpyw/gophper-wasm/php/p258.Fn31681
func Fn31681(*base.Module,int32,int32)float64
//go:linkname Fn31686 github.com/mpyw/gophper-wasm/php/p244.Fn31686
func Fn31686(*base.Module,int32,int32,int32)int32
//go:linkname Fn31703 github.com/mpyw/gophper-wasm/php/p119.Fn31703
func Fn31703(*base.Module,int32,int32,int32,int32)
//go:linkname Fn31804 github.com/mpyw/gophper-wasm/php/p271.Fn31804
func Fn31804(*base.Module,int32,int32,int32)int32
//go:linkname Fn32044 github.com/mpyw/gophper-wasm/php/p213.Fn32044
func Fn32044(*base.Module,int32)int32
//go:linkname Fn32060 github.com/mpyw/gophper-wasm/php/p270.Fn32060
func Fn32060(*base.Module,int32)int32
//go:linkname Fn32061 github.com/mpyw/gophper-wasm/php/p271.Fn32061
func Fn32061(*base.Module,int32)int32
//go:linkname Fn32078 github.com/mpyw/gophper-wasm/php/p227.Fn32078
func Fn32078(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn32079 github.com/mpyw/gophper-wasm/php/p203.Fn32079
func Fn32079(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn32112 github.com/mpyw/gophper-wasm/php/p266.Fn32112
func Fn32112(*base.Module,int32,int32,int32)int32
//go:linkname Fn32173 github.com/mpyw/gophper-wasm/php/p271.Fn32173
func Fn32173(*base.Module,int32,int32,int32)
//go:linkname Fn32187 github.com/mpyw/gophper-wasm/php/p271.Fn32187
func Fn32187(*base.Module,int32,int32,int32)
//go:linkname Fn32350 github.com/mpyw/gophper-wasm/php/p267.Fn32350
func Fn32350(*base.Module,int32)int32
//go:linkname Fn32393 github.com/mpyw/gophper-wasm/php/p33.Fn32393
func Fn32393(*base.Module,int32)int32
//go:linkname Fn32395 github.com/mpyw/gophper-wasm/php/p270.Fn32395
func Fn32395(*base.Module,int32,int32)int32
//go:linkname Fn32424 github.com/mpyw/gophper-wasm/php/p268.Fn32424
func Fn32424(*base.Module,int32)int32
//go:linkname Fn32464 github.com/mpyw/gophper-wasm/php/p236.Fn32464
func Fn32464(*base.Module,int32,int32,int32)int32
//go:linkname Fn32696 github.com/mpyw/gophper-wasm/php/p155.Fn32696
func Fn32696(*base.Module,int32,int32,int32)
//go:linkname Fn32794 github.com/mpyw/gophper-wasm/php/p270.Fn32794
func Fn32794(*base.Module,int32)
//go:linkname Fn32918 github.com/mpyw/gophper-wasm/php/p271.Fn32918
func Fn32918(*base.Module,int32,int32)int32
//go:linkname Fn32965 github.com/mpyw/gophper-wasm/php/p241.Fn32965
func Fn32965(*base.Module,int32,int32,int32)
//go:linkname Fn32981 github.com/mpyw/gophper-wasm/php/p241.Fn32981
func Fn32981(*base.Module,int32,int32)
//go:linkname Fn33070 github.com/mpyw/gophper-wasm/php/p261.Fn33070
func Fn33070(*base.Module,int32)int32
//go:linkname Fn33091 github.com/mpyw/gophper-wasm/php/p174.Fn33091
func Fn33091(*base.Module,int32,int32,float64,int32,int32,int32)int32
//go:linkname Fn33117 github.com/mpyw/gophper-wasm/php/p266.Fn33117
func Fn33117(*base.Module,int32,int32,int32)
//go:linkname Fn33309 github.com/mpyw/gophper-wasm/php/p246.Fn33309
func Fn33309(*base.Module,int32)int32
//go:linkname Fn33310 github.com/mpyw/gophper-wasm/php/p127.Fn33310
func Fn33310(*base.Module,int32,int32)
//go:linkname Fn33420 github.com/mpyw/gophper-wasm/php/p262.Fn33420
func Fn33420(*base.Module,int32,int32,int32)int32
//go:linkname Fn33517 github.com/mpyw/gophper-wasm/php/p220.Fn33517
func Fn33517(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn33534 github.com/mpyw/gophper-wasm/php/p202.Fn33534
func Fn33534(*base.Module,int32)int32
//go:linkname Fn33535 github.com/mpyw/gophper-wasm/php/p270.Fn33535
func Fn33535(*base.Module,int32,int32)int32
//go:linkname Fn33570 github.com/mpyw/gophper-wasm/php/p178.Fn33570
func Fn33570(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn33571 github.com/mpyw/gophper-wasm/php/p209.Fn33571
func Fn33571(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn33742 github.com/mpyw/gophper-wasm/php/p272.Fn33742
func Fn33742(*base.Module,int32)
//go:linkname Fn33872 github.com/mpyw/gophper-wasm/php/p271.Fn33872
func Fn33872(*base.Module,int32)int32
//go:linkname Fn33874 github.com/mpyw/gophper-wasm/php/p272.Fn33874
func Fn33874(*base.Module,int32)
//go:linkname Fn34270 github.com/mpyw/gophper-wasm/php/p223.Fn34270
func Fn34270(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn34278 github.com/mpyw/gophper-wasm/php/p208.Fn34278
func Fn34278(*base.Module,int32)int32
//go:linkname Fn34280 github.com/mpyw/gophper-wasm/php/p266.Fn34280
func Fn34280(*base.Module,int32)
//go:linkname Fn34395 github.com/mpyw/gophper-wasm/php/p270.Fn34395
func Fn34395(*base.Module,int32)
//go:linkname Fn34397 github.com/mpyw/gophper-wasm/php/p272.Fn34397
func Fn34397(*base.Module,int32)int32
//go:linkname Fn34401 github.com/mpyw/gophper-wasm/php/p6.Fn34401
func Fn34401(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn34476 github.com/mpyw/gophper-wasm/php/p265.Fn34476
func Fn34476(*base.Module,int32)int32
//go:linkname Fn34592 github.com/mpyw/gophper-wasm/php/p271.Fn34592
func Fn34592(*base.Module,float64)int32
//go:linkname Fn34694 github.com/mpyw/gophper-wasm/php/p167.Fn34694
func Fn34694(*base.Module,int32)int32
//go:linkname Fn34827 github.com/mpyw/gophper-wasm/php/p272.Fn34827
func Fn34827(*base.Module,int32)int32
//go:linkname Fn34958 github.com/mpyw/gophper-wasm/php/p251.Fn34958
func Fn34958(*base.Module,int32,int32,int32)int32
//go:linkname Fn34966 github.com/mpyw/gophper-wasm/php/p260.Fn34966
func Fn34966(*base.Module,int32,int32,int32)int32
//go:linkname Fn34967 github.com/mpyw/gophper-wasm/php/p268.Fn34967
func Fn34967(*base.Module,int32)
//go:linkname Fn34968 github.com/mpyw/gophper-wasm/php/p163.Fn34968
func Fn34968(*base.Module,int32,int32)int32
//go:linkname Fn34999 github.com/mpyw/gophper-wasm/php/p265.Fn34999
func Fn34999(*base.Module,int32,int32)
//go:linkname Fn35210 github.com/mpyw/gophper-wasm/php/p219.Fn35210
func Fn35210(*base.Module,int32)int32
//go:linkname Fn35224 github.com/mpyw/gophper-wasm/php/p267.Fn35224
func Fn35224(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn35240 github.com/mpyw/gophper-wasm/php/p272.Fn35240
func Fn35240(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn35243 github.com/mpyw/gophper-wasm/php/p248.Fn35243
func Fn35243(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn35245 github.com/mpyw/gophper-wasm/php/p238.Fn35245
func Fn35245(*base.Module,int32)
//go:linkname Fn35255 github.com/mpyw/gophper-wasm/php/p266.Fn35255
func Fn35255(*base.Module,int32,int32,int32,int32)
//go:linkname Fn35272 github.com/mpyw/gophper-wasm/php/p242.Fn35272
func Fn35272(*base.Module,int32,int32,int32)
//go:linkname Fn35360 github.com/mpyw/gophper-wasm/php/p254.Fn35360
func Fn35360(*base.Module,int32)
//go:linkname Fn35363 github.com/mpyw/gophper-wasm/php/p269.Fn35363
func Fn35363(*base.Module,int32,int32)
//go:linkname Fn35364 github.com/mpyw/gophper-wasm/php/p16.Fn35364
func Fn35364(*base.Module,int32)
//go:linkname Fn35368 github.com/mpyw/gophper-wasm/php/p250.Fn35368
func Fn35368(*base.Module,int32)
//go:linkname Fn35371 github.com/mpyw/gophper-wasm/php/p270.Fn35371
func Fn35371(*base.Module,int32)
//go:linkname Fn35440 github.com/mpyw/gophper-wasm/php/p253.Fn35440
func Fn35440(*base.Module,int32,int32)
//go:linkname Fn35502 github.com/mpyw/gophper-wasm/php/p167.Fn35502
func Fn35502(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn35503 github.com/mpyw/gophper-wasm/php/p267.Fn35503
func Fn35503(*base.Module,int32)
//go:linkname Fn35510 github.com/mpyw/gophper-wasm/php/p248.Fn35510
func Fn35510(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn35514 github.com/mpyw/gophper-wasm/php/p271.Fn35514
func Fn35514(*base.Module,int32,int32)int32
//go:linkname Fn35518 github.com/mpyw/gophper-wasm/php/p152.Fn35518
func Fn35518(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn35521 github.com/mpyw/gophper-wasm/php/p267.Fn35521
func Fn35521(*base.Module,int32)int32
//go:linkname Fn35532 github.com/mpyw/gophper-wasm/php/p263.Fn35532
func Fn35532(*base.Module,int32,int32)int32
//go:linkname Fn35560 github.com/mpyw/gophper-wasm/php/p264.Fn35560
func Fn35560(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn35561 github.com/mpyw/gophper-wasm/php/p261.Fn35561
func Fn35561(*base.Module,int32,int32)
//go:linkname Fn35764 github.com/mpyw/gophper-wasm/php/p155.Fn35764
func Fn35764(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn35766 github.com/mpyw/gophper-wasm/php/p271.Fn35766
func Fn35766(*base.Module,int32)int32
//go:linkname Fn35776 github.com/mpyw/gophper-wasm/php/p271.Fn35776
func Fn35776(*base.Module,int32,int32,int32)
//go:linkname Fn35780 github.com/mpyw/gophper-wasm/php/p265.Fn35780
func Fn35780(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn35781 github.com/mpyw/gophper-wasm/php/p266.Fn35781
func Fn35781(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn35799 github.com/mpyw/gophper-wasm/php/p262.Fn35799
func Fn35799(*base.Module,int32,int32,int32)int32
//go:linkname Fn35800 github.com/mpyw/gophper-wasm/php/p217.Fn35800
func Fn35800(*base.Module,int32,int32,int32)int32
//go:linkname Fn35840 github.com/mpyw/gophper-wasm/php/p159.Fn35840
func Fn35840(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn35884 github.com/mpyw/gophper-wasm/php/p258.Fn35884
func Fn35884(*base.Module,int32,int32)
//go:linkname Fn36084 github.com/mpyw/gophper-wasm/php/p244.Fn36084
func Fn36084(*base.Module,int32,int32)
//go:linkname Fn36085 github.com/mpyw/gophper-wasm/php/p263.Fn36085
func Fn36085(*base.Module,int32,int32)int32
//go:linkname Fn36095 github.com/mpyw/gophper-wasm/php/p266.Fn36095
func Fn36095(*base.Module,int32)int32
//go:linkname Fn36144 github.com/mpyw/gophper-wasm/php/p159.Fn36144
func Fn36144(*base.Module,int32,int32,int32)int32
//go:linkname Fn36491 github.com/mpyw/gophper-wasm/php/p264.Fn36491
func Fn36491(*base.Module,int32)
//go:linkname Fn36549 github.com/mpyw/gophper-wasm/php/p253.Fn36549
func Fn36549(*base.Module,int32,int32)
//go:linkname Fn36628 github.com/mpyw/gophper-wasm/php/p245.Fn36628
func Fn36628(*base.Module,int32)
//go:linkname Fn36630 github.com/mpyw/gophper-wasm/php/p204.Fn36630
func Fn36630(*base.Module,int32,int32,int32)
//go:linkname Fn36648 github.com/mpyw/gophper-wasm/php/p148.Fn36648
func Fn36648(*base.Module,int32)int32
//go:linkname Fn36649 github.com/mpyw/gophper-wasm/php/p264.Fn36649
func Fn36649(*base.Module,int32,int32)int32
//go:linkname Fn36676 github.com/mpyw/gophper-wasm/php/p265.Fn36676
func Fn36676(*base.Module,int32,int32)int32
//go:linkname Fn36699 github.com/mpyw/gophper-wasm/php/p248.Fn36699
func Fn36699(*base.Module,int32,int32)int32
//go:linkname Fn36709 github.com/mpyw/gophper-wasm/php/p145.Fn36709
func Fn36709(*base.Module,int32)int32
//go:linkname Fn36713 github.com/mpyw/gophper-wasm/php/p265.Fn36713
func Fn36713(*base.Module,int32,int32,int32)
//go:linkname Fn36714 github.com/mpyw/gophper-wasm/php/p269.Fn36714
func Fn36714(*base.Module,int32)int32
//go:linkname Fn36719 github.com/mpyw/gophper-wasm/php/p74.Fn36719
func Fn36719(*base.Module,int32)
//go:linkname Fn36746 github.com/mpyw/gophper-wasm/php/p267.Fn36746
func Fn36746(*base.Module,int32,int32)
//go:linkname Fn36966 github.com/mpyw/gophper-wasm/php/p176.Fn36966
func Fn36966(*base.Module,int32,int32)
//go:linkname Fn36970 github.com/mpyw/gophper-wasm/php/p140.Fn36970
func Fn36970(*base.Module,int32,int32,int32)
//go:linkname Fn36971 github.com/mpyw/gophper-wasm/php/p128.Fn36971
func Fn36971(*base.Module,int32,int32,int32)
//go:linkname Fn36975 github.com/mpyw/gophper-wasm/php/p173.Fn36975
func Fn36975(*base.Module,int32,int32)
//go:linkname Fn36991 github.com/mpyw/gophper-wasm/php/p104.Fn36991
func Fn36991(*base.Module,int32,int32)
//go:linkname Fn36993 github.com/mpyw/gophper-wasm/php/p112.Fn36993
func Fn36993(*base.Module,int32,int32)
//go:linkname Fn37033 github.com/mpyw/gophper-wasm/php/p154.Fn37033
func Fn37033(*base.Module,int32,int32,int32)int32
//go:linkname Fn37157 github.com/mpyw/gophper-wasm/php/p140.Fn37157
func Fn37157(*base.Module,int32,int32,int32)
//go:linkname Fn37732 github.com/mpyw/gophper-wasm/php/p264.Fn37732
func Fn37732(*base.Module,int32)int32
//go:linkname Fn37735 github.com/mpyw/gophper-wasm/php/p236.Fn37735
func Fn37735(*base.Module,int32)int32
//go:linkname Fn37763 github.com/mpyw/gophper-wasm/php/p272.Fn37763
func Fn37763(*base.Module)
//go:linkname Fn37790 github.com/mpyw/gophper-wasm/php/p269.Fn37790
func Fn37790(*base.Module,int32,int32,int32,int32)
//go:linkname Fn37797 github.com/mpyw/gophper-wasm/php/p230.Fn37797
func Fn37797(*base.Module)
//go:linkname Fn37808 github.com/mpyw/gophper-wasm/php/p235.Fn37808
func Fn37808(*base.Module,int32)
//go:linkname Fn37813 github.com/mpyw/gophper-wasm/php/p202.Fn37813
func Fn37813(*base.Module,int64,int32)int32
//go:linkname Fn37816 github.com/mpyw/gophper-wasm/php/p269.Fn37816
func Fn37816(*base.Module,int32,int32,int32,int32)
//go:linkname Fn37889 github.com/mpyw/gophper-wasm/php/p254.Fn37889
func Fn37889(*base.Module,float64)float64
//go:linkname Fn37926 github.com/mpyw/gophper-wasm/php/p228.Fn37926
func Fn37926(*base.Module,int32)int32
//go:linkname Fn37951 github.com/mpyw/gophper-wasm/php/p231.Fn37951
func Fn37951(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn37958 github.com/mpyw/gophper-wasm/php/p270.Fn37958
func Fn37958(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn37969 github.com/mpyw/gophper-wasm/php/p253.Fn37969
func Fn37969(*base.Module,int32)int64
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
//go:linkname Fn37992 github.com/mpyw/gophper-wasm/php/p249.Fn37992
func Fn37992(*base.Module,int32,int32)int32
//go:linkname Fn37993 github.com/mpyw/gophper-wasm/php/p270.Fn37993
func Fn37993(*base.Module,int32)int32
//go:linkname Fn37997 github.com/mpyw/gophper-wasm/php/p172.Fn37997
func Fn37997(*base.Module,int32)int32
//go:linkname Fn38000 github.com/mpyw/gophper-wasm/php/p96.Fn38000
func Fn38000(*base.Module,int32,int32,int32)int32
//go:linkname Fn38005 github.com/mpyw/gophper-wasm/php/p247.Fn38005
func Fn38005(*base.Module,int32,int32)int32
//go:linkname Fn38011 github.com/mpyw/gophper-wasm/php/p221.Fn38011
func Fn38011(*base.Module,int32,int32,int32)int32
//go:linkname Fn38022 github.com/mpyw/gophper-wasm/php/p67.Fn38022
func Fn38022(*base.Module,int32)int32
//go:linkname Fn38023 github.com/mpyw/gophper-wasm/php/p130.Fn38023
func Fn38023(*base.Module,int32)
//go:linkname Fn38025 github.com/mpyw/gophper-wasm/php/p155.Fn38025
func Fn38025(*base.Module,int32,int32)int32
