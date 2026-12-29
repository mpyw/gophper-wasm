//go:build !arm64 && !amd64

package p243
import(base"github.com/mpyw/gophper-wasm/php/base"
_"unsafe"
)
//go:linkname Fn132 github.com/mpyw/gophper-wasm/php/p253.Fn132
func Fn132(*base.Module,int32)int32
//go:linkname Fn195 github.com/mpyw/gophper-wasm/php/p251.Fn195
func Fn195(*base.Module,int32)
//go:linkname Fn247 github.com/mpyw/gophper-wasm/php/p216.Fn247
func Fn247(*base.Module,int32,int32,int32)int32
//go:linkname Fn371 github.com/mpyw/gophper-wasm/php/p268.Fn371
func Fn371(*base.Module,int32)int32
//go:linkname Fn374 github.com/mpyw/gophper-wasm/php/p271.Fn374
func Fn374(*base.Module,int32)int32
//go:linkname Fn414 github.com/mpyw/gophper-wasm/php/p253.Fn414
func Fn414(*base.Module,int32,int32)
//go:linkname Fn422 github.com/mpyw/gophper-wasm/php/p265.Fn422
func Fn422(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn492 github.com/mpyw/gophper-wasm/php/p262.Fn492
func Fn492(*base.Module)
//go:linkname Fn1093 github.com/mpyw/gophper-wasm/php/p233.Fn1093
func Fn1093(*base.Module,int32,int32)
//go:linkname Fn1428 github.com/mpyw/gophper-wasm/php/p268.Fn1428
func Fn1428(*base.Module,int32,int32)
//go:linkname Fn1491 github.com/mpyw/gophper-wasm/php/p257.Fn1491
func Fn1491(*base.Module,int32,int32,int32)
//go:linkname Fn1571 github.com/mpyw/gophper-wasm/php/p242.Fn1571
func Fn1571(*base.Module,int32,int32,int32)int32
//go:linkname Fn1575 github.com/mpyw/gophper-wasm/php/p244.Fn1575
func Fn1575(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn1681 github.com/mpyw/gophper-wasm/php/p248.Fn1681
func Fn1681(*base.Module,int32,int32,int32,int64)
//go:linkname Fn1682 github.com/mpyw/gophper-wasm/php/p241.Fn1682
func Fn1682(*base.Module,int32,int32,int64,int32)
//go:linkname Fn1735 github.com/mpyw/gophper-wasm/php/p187.Fn1735
func Fn1735(*base.Module,int32,int32,int32)
//go:linkname Fn1939 github.com/mpyw/gophper-wasm/php/p212.Fn1939
func Fn1939(*base.Module,int32)int32
//go:linkname Fn1954 github.com/mpyw/gophper-wasm/php/p234.Fn1954
func Fn1954(*base.Module,int32,int32,int32)int32
//go:linkname Fn2408 github.com/mpyw/gophper-wasm/php/p227.Fn2408
func Fn2408(*base.Module,int32)int32
//go:linkname Fn2415 github.com/mpyw/gophper-wasm/php/p249.Fn2415
func Fn2415(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn2418 github.com/mpyw/gophper-wasm/php/p170.Fn2418
func Fn2418(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn2419 github.com/mpyw/gophper-wasm/php/p236.Fn2419
func Fn2419(*base.Module,int32,int32)int32
//go:linkname Fn3096 github.com/mpyw/gophper-wasm/php/p266.Fn3096
func Fn3096(*base.Module,int32)
//go:linkname Fn3101 github.com/mpyw/gophper-wasm/php/p272.Fn3101
func Fn3101(*base.Module,int32,int32)
//go:linkname Fn3102 github.com/mpyw/gophper-wasm/php/p269.Fn3102
func Fn3102(*base.Module,int32,int32,int32)
//go:linkname Fn3115 github.com/mpyw/gophper-wasm/php/p258.Fn3115
func Fn3115(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn3164 github.com/mpyw/gophper-wasm/php/p220.Fn3164
func Fn3164(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn3282 github.com/mpyw/gophper-wasm/php/p269.Fn3282
func Fn3282(*base.Module,int32,int32,int32)
//go:linkname Fn3317 github.com/mpyw/gophper-wasm/php/p268.Fn3317
func Fn3317(*base.Module,int32,int32)
//go:linkname Fn3572 github.com/mpyw/gophper-wasm/php/p247.Fn3572
func Fn3572(*base.Module,int32,int32)int32
//go:linkname Fn3809 github.com/mpyw/gophper-wasm/php/p259.Fn3809
func Fn3809(*base.Module,int32,int32)int32
//go:linkname Fn3852 github.com/mpyw/gophper-wasm/php/p235.Fn3852
func Fn3852(*base.Module,int32,int32)int32
//go:linkname Fn3854 github.com/mpyw/gophper-wasm/php/p240.Fn3854
func Fn3854(*base.Module,int32,int32)int32
//go:linkname Fn3855 github.com/mpyw/gophper-wasm/php/p238.Fn3855
func Fn3855(*base.Module,int32,int32)int32
//go:linkname Fn3856 github.com/mpyw/gophper-wasm/php/p213.Fn3856
func Fn3856(*base.Module,int32,int32,int32)int32
//go:linkname Fn3864 github.com/mpyw/gophper-wasm/php/p265.Fn3864
func Fn3864(*base.Module,int32)int32
//go:linkname Fn3865 github.com/mpyw/gophper-wasm/php/p272.Fn3865
func Fn3865(*base.Module,int32)
//go:linkname Fn4265 github.com/mpyw/gophper-wasm/php/p272.Fn4265
func Fn4265(*base.Module,int32,int32,int32)
//go:linkname Fn4266 github.com/mpyw/gophper-wasm/php/p253.Fn4266
func Fn4266(*base.Module,int32)int32
//go:linkname Fn4301 github.com/mpyw/gophper-wasm/php/p204.Fn4301
func Fn4301(*base.Module,int32,int32)int32
//go:linkname Fn4932 github.com/mpyw/gophper-wasm/php/p211.Fn4932
func Fn4932(*base.Module,int32,int32)
//go:linkname Fn4934 github.com/mpyw/gophper-wasm/php/p103.Fn4934
func Fn4934(*base.Module,int32,int32,int32)int32
//go:linkname Fn4956 github.com/mpyw/gophper-wasm/php/p230.Fn4956
func Fn4956(*base.Module,int32,int32)
//go:linkname Fn5171 github.com/mpyw/gophper-wasm/php/p227.Fn5171
func Fn5171(*base.Module,int32,int32)int32
//go:linkname Fn5173 github.com/mpyw/gophper-wasm/php/p228.Fn5173
func Fn5173(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn5182 github.com/mpyw/gophper-wasm/php/p88.Fn5182
func Fn5182(*base.Module,int32,int32,int32,int32)
//go:linkname Fn5186 github.com/mpyw/gophper-wasm/php/p244.Fn5186
func Fn5186(*base.Module,int32,int32,int32,int32)
//go:linkname Fn5371 github.com/mpyw/gophper-wasm/php/p212.Fn5371
func Fn5371(*base.Module,int32,int32)
//go:linkname Fn5987 github.com/mpyw/gophper-wasm/php/p270.Fn5987
func Fn5987(*base.Module)int32
//go:linkname Fn6484 github.com/mpyw/gophper-wasm/php/p198.Fn6484
func Fn6484(*base.Module,int32,int32,int32)
//go:linkname Fn6486 github.com/mpyw/gophper-wasm/php/p38.Fn6486
func Fn6486(*base.Module,int32,int32,int32)int32
//go:linkname Fn6499 github.com/mpyw/gophper-wasm/php/p236.Fn6499
func Fn6499(*base.Module,int32,int32)int32
//go:linkname Fn6501 github.com/mpyw/gophper-wasm/php/p217.Fn6501
func Fn6501(*base.Module,int32,int32)int32
//go:linkname Fn6521 github.com/mpyw/gophper-wasm/php/p250.Fn6521
func Fn6521(*base.Module,int32,int64)
//go:linkname Fn6526 github.com/mpyw/gophper-wasm/php/p256.Fn6526
func Fn6526(*base.Module,int32,int32,int32,int32)
//go:linkname Fn6553 github.com/mpyw/gophper-wasm/php/p215.Fn6553
func Fn6553(*base.Module,int32,int32,int64,int32)int32
//go:linkname Fn7101 github.com/mpyw/gophper-wasm/php/p238.Fn7101
func Fn7101(*base.Module,int32,int32,int32)
//go:linkname Fn7152 github.com/mpyw/gophper-wasm/php/p196.Fn7152
func Fn7152(*base.Module,int32,int32)
//go:linkname Fn7365 github.com/mpyw/gophper-wasm/php/p263.Fn7365
func Fn7365(*base.Module,int32)
//go:linkname Fn7367 github.com/mpyw/gophper-wasm/php/p257.Fn7367
func Fn7367(*base.Module,int32,int32)
//go:linkname Fn7527 github.com/mpyw/gophper-wasm/php/p235.Fn7527
func Fn7527(*base.Module,int32)int32
//go:linkname Fn7529 github.com/mpyw/gophper-wasm/php/p164.Fn7529
func Fn7529(*base.Module,int32,int32,int32)int32
//go:linkname Fn7635 github.com/mpyw/gophper-wasm/php/p244.Fn7635
func Fn7635(*base.Module,int32,int32,int32)int32
//go:linkname Fn7834 github.com/mpyw/gophper-wasm/php/p270.Fn7834
func Fn7834(*base.Module,int32,int32,int32)
//go:linkname Fn7863 github.com/mpyw/gophper-wasm/php/p203.Fn7863
func Fn7863(*base.Module,int32,int32,int32)int32
//go:linkname Fn7864 github.com/mpyw/gophper-wasm/php/p242.Fn7864
func Fn7864(*base.Module,int32,int32,int32)int32
//go:linkname Fn7866 github.com/mpyw/gophper-wasm/php/p189.Fn7866
func Fn7866(*base.Module,int32,int32)int32
//go:linkname Fn7880 github.com/mpyw/gophper-wasm/php/p251.Fn7880
func Fn7880(*base.Module,int32)
//go:linkname Fn8039 github.com/mpyw/gophper-wasm/php/p235.Fn8039
func Fn8039(*base.Module,int32)int32
//go:linkname Fn8050 github.com/mpyw/gophper-wasm/php/p204.Fn8050
func Fn8050(*base.Module,int32,int32)
//go:linkname Fn8125 github.com/mpyw/gophper-wasm/php/p212.Fn8125
func Fn8125(*base.Module,int32)int32
//go:linkname Fn8172 github.com/mpyw/gophper-wasm/php/p245.Fn8172
func Fn8172(*base.Module,int32,int32)int32
//go:linkname Fn8268 github.com/mpyw/gophper-wasm/php/p225.Fn8268
func Fn8268(*base.Module,int32)int64
//go:linkname Fn8595 github.com/mpyw/gophper-wasm/php/p158.Fn8595
func Fn8595(*base.Module,int32,int32)
//go:linkname Fn9005 github.com/mpyw/gophper-wasm/php/p271.Fn9005
func Fn9005(*base.Module)
//go:linkname Fn9007 github.com/mpyw/gophper-wasm/php/p226.Fn9007
func Fn9007(*base.Module,int32,int32)
//go:linkname Fn9008 github.com/mpyw/gophper-wasm/php/p271.Fn9008
func Fn9008(*base.Module)
//go:linkname Fn9009 github.com/mpyw/gophper-wasm/php/p217.Fn9009
func Fn9009(*base.Module,int32)int32
//go:linkname Fn9169 github.com/mpyw/gophper-wasm/php/p242.Fn9169
func Fn9169(*base.Module,int32,int32)int32
//go:linkname Fn9274 github.com/mpyw/gophper-wasm/php/p215.Fn9274
func Fn9274(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn9452 github.com/mpyw/gophper-wasm/php/p270.Fn9452
func Fn9452(*base.Module,int32,int32,int32)
//go:linkname Fn9457 github.com/mpyw/gophper-wasm/php/p261.Fn9457
func Fn9457(*base.Module)int32
//go:linkname Fn9459 github.com/mpyw/gophper-wasm/php/p268.Fn9459
func Fn9459(*base.Module,int32)
//go:linkname Fn9678 github.com/mpyw/gophper-wasm/php/p254.Fn9678
func Fn9678(*base.Module,int32,int32)int32
//go:linkname Fn9741 github.com/mpyw/gophper-wasm/php/p256.Fn9741
func Fn9741(*base.Module,int32,int32,int32)int32
//go:linkname Fn9771 github.com/mpyw/gophper-wasm/php/p259.Fn9771
func Fn9771(*base.Module,int32,int32)int32
//go:linkname Fn9863 github.com/mpyw/gophper-wasm/php/p144.Fn9863
func Fn9863(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn9881 github.com/mpyw/gophper-wasm/php/p252.Fn9881
func Fn9881(*base.Module,int32,int32,int32)
//go:linkname Fn9882 github.com/mpyw/gophper-wasm/php/p264.Fn9882
func Fn9882(*base.Module,int32)
//go:linkname Fn9927 github.com/mpyw/gophper-wasm/php/p158.Fn9927
func Fn9927(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn9948 github.com/mpyw/gophper-wasm/php/p271.Fn9948
func Fn9948(*base.Module,int32,int32,int32)
//go:linkname Fn9949 github.com/mpyw/gophper-wasm/php/p268.Fn9949
func Fn9949(*base.Module,int32,int32)int32
//go:linkname Fn9978 github.com/mpyw/gophper-wasm/php/p264.Fn9978
func Fn9978(*base.Module,int32,int32,int32)int32
//go:linkname Fn10164 github.com/mpyw/gophper-wasm/php/p187.Fn10164
func Fn10164(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn10206 github.com/mpyw/gophper-wasm/php/p258.Fn10206
func Fn10206(*base.Module,int32,int32)
//go:linkname Fn10761 github.com/mpyw/gophper-wasm/php/p264.Fn10761
func Fn10761(*base.Module,int32)int32
//go:linkname Fn10846 github.com/mpyw/gophper-wasm/php/p210.Fn10846
func Fn10846(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn10898 github.com/mpyw/gophper-wasm/php/p70.Fn10898
func Fn10898(*base.Module,int32,int32,int32,int32)
//go:linkname Fn10962 github.com/mpyw/gophper-wasm/php/p265.Fn10962
func Fn10962(*base.Module,int32,int32)int32
//go:linkname Fn10967 github.com/mpyw/gophper-wasm/php/p193.Fn10967
func Fn10967(*base.Module,int32)int32
//go:linkname Fn11015 github.com/mpyw/gophper-wasm/php/p267.Fn11015
func Fn11015(*base.Module,int32,int32)int32
//go:linkname Fn11025 github.com/mpyw/gophper-wasm/php/p175.Fn11025
func Fn11025(*base.Module,int32)
//go:linkname Fn11086 github.com/mpyw/gophper-wasm/php/p268.Fn11086
func Fn11086(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11105 github.com/mpyw/gophper-wasm/php/p269.Fn11105
func Fn11105(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11211 github.com/mpyw/gophper-wasm/php/p186.Fn11211
func Fn11211(*base.Module,int32,int32,int32)int32
//go:linkname Fn11213 github.com/mpyw/gophper-wasm/php/p259.Fn11213
func Fn11213(*base.Module,int32)int32
//go:linkname Fn11218 github.com/mpyw/gophper-wasm/php/p269.Fn11218
func Fn11218(*base.Module,int32)int32
//go:linkname Fn11221 github.com/mpyw/gophper-wasm/php/p220.Fn11221
func Fn11221(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11225 github.com/mpyw/gophper-wasm/php/p137.Fn11225
func Fn11225(*base.Module,int32,int64,int32)int32
//go:linkname Fn11240 github.com/mpyw/gophper-wasm/php/p272.Fn11240
func Fn11240(*base.Module,int32,int32)int32
//go:linkname Fn11410 github.com/mpyw/gophper-wasm/php/p267.Fn11410
func Fn11410(*base.Module,int32,int32,int32)
//go:linkname Fn11413 github.com/mpyw/gophper-wasm/php/p147.Fn11413
func Fn11413(*base.Module,int32)int32
//go:linkname Fn11415 github.com/mpyw/gophper-wasm/php/p226.Fn11415
func Fn11415(*base.Module,int32)
//go:linkname Fn11437 github.com/mpyw/gophper-wasm/php/p249.Fn11437
func Fn11437(*base.Module)int32
//go:linkname Fn11440 github.com/mpyw/gophper-wasm/php/p249.Fn11440
func Fn11440(*base.Module)int32
//go:linkname Fn11442 github.com/mpyw/gophper-wasm/php/p248.Fn11442
func Fn11442(*base.Module)int32
//go:linkname Fn11443 github.com/mpyw/gophper-wasm/php/p248.Fn11443
func Fn11443(*base.Module)int32
//go:linkname Fn11452 github.com/mpyw/gophper-wasm/php/p248.Fn11452
func Fn11452(*base.Module)int32
//go:linkname Fn11459 github.com/mpyw/gophper-wasm/php/p251.Fn11459
func Fn11459(*base.Module,int32)
//go:linkname Fn11462 github.com/mpyw/gophper-wasm/php/p29.Fn11462
func Fn11462(*base.Module,int32)int32
//go:linkname Fn11463 github.com/mpyw/gophper-wasm/php/p120.Fn11463
func Fn11463(*base.Module,int32,int32)int32
//go:linkname Fn11469 github.com/mpyw/gophper-wasm/php/p271.Fn11469
func Fn11469(*base.Module,int32,int32)int32
//go:linkname Fn11470 github.com/mpyw/gophper-wasm/php/p261.Fn11470
func Fn11470(*base.Module,int32,int32)int32
//go:linkname Fn11472 github.com/mpyw/gophper-wasm/php/p106.Fn11472
func Fn11472(*base.Module,int32,int32)int32
//go:linkname Fn11501 github.com/mpyw/gophper-wasm/php/p260.Fn11501
func Fn11501(*base.Module)
//go:linkname Fn11502 github.com/mpyw/gophper-wasm/php/p250.Fn11502
func Fn11502(*base.Module,int32,int32)
//go:linkname Fn11503 github.com/mpyw/gophper-wasm/php/p223.Fn11503
func Fn11503(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn11511 github.com/mpyw/gophper-wasm/php/p266.Fn11511
func Fn11511(*base.Module,int32,int32,int32)
//go:linkname Fn11514 github.com/mpyw/gophper-wasm/php/p267.Fn11514
func Fn11514(*base.Module,int32,int32,int32,int32)
//go:linkname Fn11516 github.com/mpyw/gophper-wasm/php/p272.Fn11516
func Fn11516(*base.Module,int32)
//go:linkname Fn11520 github.com/mpyw/gophper-wasm/php/p269.Fn11520
func Fn11520(*base.Module,int32,int32)int32
//go:linkname Fn11526 github.com/mpyw/gophper-wasm/php/p269.Fn11526
func Fn11526(*base.Module,int32,int32,int32)int32
//go:linkname Fn11538 github.com/mpyw/gophper-wasm/php/p270.Fn11538
func Fn11538(*base.Module,int32,int32,int32)int32
//go:linkname Fn11539 github.com/mpyw/gophper-wasm/php/p244.Fn11539
func Fn11539(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11547 github.com/mpyw/gophper-wasm/php/p165.Fn11547
func Fn11547(*base.Module,int32,int32)int32
//go:linkname Fn11549 github.com/mpyw/gophper-wasm/php/p271.Fn11549
func Fn11549(*base.Module,int32)
//go:linkname Fn11550 github.com/mpyw/gophper-wasm/php/p258.Fn11550
func Fn11550(*base.Module,int32,int32,int32,int64)
//go:linkname Fn11551 github.com/mpyw/gophper-wasm/php/p259.Fn11551
func Fn11551(*base.Module,int32,int32,int32)
//go:linkname Fn11553 github.com/mpyw/gophper-wasm/php/p258.Fn11553
func Fn11553(*base.Module,int32,int32,int32,float64)
//go:linkname Fn11554 github.com/mpyw/gophper-wasm/php/p256.Fn11554
func Fn11554(*base.Module,int32,int32,int32,int32)
//go:linkname Fn11555 github.com/mpyw/gophper-wasm/php/p246.Fn11555
func Fn11555(*base.Module,int32,int32,int32,int32)
//go:linkname Fn11567 github.com/mpyw/gophper-wasm/php/p270.Fn11567
func Fn11567(*base.Module,int32,int32)
//go:linkname Fn11569 github.com/mpyw/gophper-wasm/php/p270.Fn11569
func Fn11569(*base.Module,int32,float64)
//go:linkname Fn11571 github.com/mpyw/gophper-wasm/php/p260.Fn11571
func Fn11571(*base.Module,int32,int32)
//go:linkname Fn11572 github.com/mpyw/gophper-wasm/php/p261.Fn11572
func Fn11572(*base.Module,int32,int32,int32)
//go:linkname Fn11597 github.com/mpyw/gophper-wasm/php/p271.Fn11597
func Fn11597(*base.Module,int32,int32,int32)int32
//go:linkname Fn11797 github.com/mpyw/gophper-wasm/php/p222.Fn11797
func Fn11797(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn11945 github.com/mpyw/gophper-wasm/php/p177.Fn11945
func Fn11945(*base.Module,int32,int32,int32)int32
//go:linkname Fn11970 github.com/mpyw/gophper-wasm/php/p254.Fn11970
func Fn11970(*base.Module,int32,int32,int64)int32
//go:linkname Fn11991 github.com/mpyw/gophper-wasm/php/p263.Fn11991
func Fn11991(*base.Module,int32,int64,int32,int32)int32
//go:linkname Fn12019 github.com/mpyw/gophper-wasm/php/p270.Fn12019
func Fn12019(*base.Module,int32,int32)int32
//go:linkname Fn12021 github.com/mpyw/gophper-wasm/php/p82.Fn12021
func Fn12021(*base.Module,int32,int32)int32
//go:linkname Fn12028 github.com/mpyw/gophper-wasm/php/p19.Fn12028
func Fn12028(*base.Module,int32)int32
//go:linkname Fn12090 github.com/mpyw/gophper-wasm/php/p267.Fn12090
func Fn12090(*base.Module,int32,int32)
//go:linkname Fn12109 github.com/mpyw/gophper-wasm/php/p176.Fn12109
func Fn12109(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn12112 github.com/mpyw/gophper-wasm/php/p244.Fn12112
func Fn12112(*base.Module,int32,int32)int32
//go:linkname Fn12382 github.com/mpyw/gophper-wasm/php/p170.Fn12382
func Fn12382(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn13207 github.com/mpyw/gophper-wasm/php/p178.Fn13207
func Fn13207(*base.Module,int32)
//go:linkname Fn13251 github.com/mpyw/gophper-wasm/php/p214.Fn13251
func Fn13251(*base.Module,int32,int32,int32)int32
//go:linkname Fn13254 github.com/mpyw/gophper-wasm/php/p193.Fn13254
func Fn13254(*base.Module)int32
//go:linkname Fn13257 github.com/mpyw/gophper-wasm/php/p252.Fn13257
func Fn13257(*base.Module,int32)int32
//go:linkname Fn13263 github.com/mpyw/gophper-wasm/php/p264.Fn13263
func Fn13263(*base.Module,int32)
//go:linkname Fn13279 github.com/mpyw/gophper-wasm/php/p55.Fn13279
func Fn13279(*base.Module,int32)int32
//go:linkname Fn13284 github.com/mpyw/gophper-wasm/php/p219.Fn13284
func Fn13284(*base.Module,int32,int32,int32)int32
//go:linkname Fn13291 github.com/mpyw/gophper-wasm/php/p191.Fn13291
func Fn13291(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn13301 github.com/mpyw/gophper-wasm/php/p166.Fn13301
func Fn13301(*base.Module,int32,int32)int32
//go:linkname Fn13302 github.com/mpyw/gophper-wasm/php/p181.Fn13302
func Fn13302(*base.Module,int32,int32)int32
//go:linkname Fn13303 github.com/mpyw/gophper-wasm/php/p163.Fn13303
func Fn13303(*base.Module,int32,int64,int32)int32
//go:linkname Fn13311 github.com/mpyw/gophper-wasm/php/p161.Fn13311
func Fn13311(*base.Module,int32,int32,int32)int32
//go:linkname Fn13313 github.com/mpyw/gophper-wasm/php/p143.Fn13313
func Fn13313(*base.Module,int32)
//go:linkname Fn13418 github.com/mpyw/gophper-wasm/php/p273.Fn13418
func Fn13418(*base.Module,int32,int32)int64
//go:linkname Fn13433 github.com/mpyw/gophper-wasm/php/p240.Fn13433
func Fn13433(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn13502 github.com/mpyw/gophper-wasm/php/p256.Fn13502
func Fn13502(*base.Module,int32,int32)int32
//go:linkname Fn13504 github.com/mpyw/gophper-wasm/php/p261.Fn13504
func Fn13504(*base.Module,int32,int32,int32)int32
//go:linkname Fn13554 github.com/mpyw/gophper-wasm/php/p96.Fn13554
func Fn13554(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn13598 github.com/mpyw/gophper-wasm/php/p265.Fn13598
func Fn13598(*base.Module,int32,int32)
//go:linkname Fn13600 github.com/mpyw/gophper-wasm/php/p209.Fn13600
func Fn13600(*base.Module,int32)
//go:linkname Fn13604 github.com/mpyw/gophper-wasm/php/p156.Fn13604
func Fn13604(*base.Module,int32,int32)
//go:linkname Fn13619 github.com/mpyw/gophper-wasm/php/p156.Fn13619
func Fn13619(*base.Module,int32)
//go:linkname Fn13620 github.com/mpyw/gophper-wasm/php/p235.Fn13620
func Fn13620(*base.Module,int32,int32)
//go:linkname Fn13637 github.com/mpyw/gophper-wasm/php/p163.Fn13637
func Fn13637(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn13641 github.com/mpyw/gophper-wasm/php/p182.Fn13641
func Fn13641(*base.Module,int32,int32)int64
//go:linkname Fn13655 github.com/mpyw/gophper-wasm/php/p178.Fn13655
func Fn13655(*base.Module,int32)int32
//go:linkname Fn13691 github.com/mpyw/gophper-wasm/php/p248.Fn13691
func Fn13691(*base.Module,int32,int32)int32
//go:linkname Fn13757 github.com/mpyw/gophper-wasm/php/p271.Fn13757
func Fn13757(*base.Module,int32)
//go:linkname Fn13772 github.com/mpyw/gophper-wasm/php/p271.Fn13772
func Fn13772(*base.Module,int32)int64
//go:linkname Fn13802 github.com/mpyw/gophper-wasm/php/p269.Fn13802
func Fn13802(*base.Module,int32)
//go:linkname Fn13803 github.com/mpyw/gophper-wasm/php/p257.Fn13803
func Fn13803(*base.Module,int32)
//go:linkname Fn13807 github.com/mpyw/gophper-wasm/php/p253.Fn13807
func Fn13807(*base.Module,int32)
//go:linkname Fn13814 github.com/mpyw/gophper-wasm/php/p240.Fn13814
func Fn13814(*base.Module,int32,int32)int32
//go:linkname Fn13850 github.com/mpyw/gophper-wasm/php/p252.Fn13850
func Fn13850(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn13870 github.com/mpyw/gophper-wasm/php/p268.Fn13870
func Fn13870(*base.Module,int32,int32,int32)
//go:linkname Fn13872 github.com/mpyw/gophper-wasm/php/p269.Fn13872
func Fn13872(*base.Module,int32,int32,int32)
//go:linkname Fn13876 github.com/mpyw/gophper-wasm/php/p249.Fn13876
func Fn13876(*base.Module,int32,int32,int32)
//go:linkname Fn13880 github.com/mpyw/gophper-wasm/php/p261.Fn13880
func Fn13880(*base.Module,int32,int32)
//go:linkname Fn14009 github.com/mpyw/gophper-wasm/php/p272.Fn14009
func Fn14009(*base.Module,int32,int32)
//go:linkname Fn14042 github.com/mpyw/gophper-wasm/php/p200.Fn14042
func Fn14042(*base.Module,int32)int32
//go:linkname Fn14097 github.com/mpyw/gophper-wasm/php/p134.Fn14097
func Fn14097(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn14117 github.com/mpyw/gophper-wasm/php/p150.Fn14117
func Fn14117(*base.Module)int32
//go:linkname Fn14212 github.com/mpyw/gophper-wasm/php/p6.Fn14212
func Fn14212(*base.Module,int32,int32)int32
//go:linkname Fn14217 github.com/mpyw/gophper-wasm/php/p265.Fn14217
func Fn14217(*base.Module,int32,int32)int32
//go:linkname Fn14256 github.com/mpyw/gophper-wasm/php/p234.Fn14256
func Fn14256(*base.Module)
//go:linkname Fn14257 github.com/mpyw/gophper-wasm/php/p224.Fn14257
func Fn14257(*base.Module,int32,int32)
//go:linkname Fn14437 github.com/mpyw/gophper-wasm/php/p261.Fn14437
func Fn14437(*base.Module,int32,int32)int32
//go:linkname Fn14713 github.com/mpyw/gophper-wasm/php/p271.Fn14713
func Fn14713(*base.Module,int32)int32
//go:linkname Fn14716 github.com/mpyw/gophper-wasm/php/p231.Fn14716
func Fn14716(*base.Module,int32,int32)
//go:linkname Fn14993 github.com/mpyw/gophper-wasm/php/p272.Fn14993
func Fn14993(*base.Module,int32,int32)int32
//go:linkname Fn14994 github.com/mpyw/gophper-wasm/php/p187.Fn14994
func Fn14994(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn14995 github.com/mpyw/gophper-wasm/php/p225.Fn14995
func Fn14995(*base.Module,int32)int32
//go:linkname Fn14998 github.com/mpyw/gophper-wasm/php/p62.Fn14998
func Fn14998(*base.Module,int32,int32)int32
//go:linkname Fn15026 github.com/mpyw/gophper-wasm/php/p167.Fn15026
func Fn15026(*base.Module,int32,int32)int32
//go:linkname Fn15027 github.com/mpyw/gophper-wasm/php/p246.Fn15027
func Fn15027(*base.Module,int32,int32,int32)
//go:linkname Fn15102 github.com/mpyw/gophper-wasm/php/p271.Fn15102
func Fn15102(*base.Module,int32,int32,int32)int32
//go:linkname Fn15147 github.com/mpyw/gophper-wasm/php/p200.Fn15147
func Fn15147(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn15158 github.com/mpyw/gophper-wasm/php/p268.Fn15158
func Fn15158(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn15170 github.com/mpyw/gophper-wasm/php/p233.Fn15170
func Fn15170(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn15181 github.com/mpyw/gophper-wasm/php/p232.Fn15181
func Fn15181(*base.Module,int32,int32,int32)
//go:linkname Fn15273 github.com/mpyw/gophper-wasm/php/p258.Fn15273
func Fn15273(*base.Module,int32)
//go:linkname Fn15353 github.com/mpyw/gophper-wasm/php/p231.Fn15353
func Fn15353(*base.Module,int32,int32,int32)int32
//go:linkname Fn15359 github.com/mpyw/gophper-wasm/php/p98.Fn15359
func Fn15359(*base.Module,int32)
//go:linkname Fn15377 github.com/mpyw/gophper-wasm/php/p240.Fn15377
func Fn15377(*base.Module,int32,int32,int32)int32
//go:linkname Fn15399 github.com/mpyw/gophper-wasm/php/p214.Fn15399
func Fn15399(*base.Module,int32,int32)int32
//go:linkname Fn15420 github.com/mpyw/gophper-wasm/php/p217.Fn15420
func Fn15420(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn15433 github.com/mpyw/gophper-wasm/php/p270.Fn15433
func Fn15433(*base.Module,int32,int32)int32
//go:linkname Fn15434 github.com/mpyw/gophper-wasm/php/p270.Fn15434
func Fn15434(*base.Module,int32,int32)int32
//go:linkname Fn15479 github.com/mpyw/gophper-wasm/php/p265.Fn15479
func Fn15479(*base.Module,int32)
//go:linkname Fn15539 github.com/mpyw/gophper-wasm/php/p219.Fn15539
func Fn15539(*base.Module,int32,int32,int32)int32
//go:linkname Fn15573 github.com/mpyw/gophper-wasm/php/p269.Fn15573
func Fn15573(*base.Module,int32,int32)int32
//go:linkname Fn15578 github.com/mpyw/gophper-wasm/php/p261.Fn15578
func Fn15578(*base.Module,int32)int32
//go:linkname Fn15592 github.com/mpyw/gophper-wasm/php/p236.Fn15592
func Fn15592(*base.Module,int32,int32)int32
//go:linkname Fn15788 github.com/mpyw/gophper-wasm/php/p199.Fn15788
func Fn15788(*base.Module,int32)int32
//go:linkname Fn15894 github.com/mpyw/gophper-wasm/php/p188.Fn15894
func Fn15894(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn15903 github.com/mpyw/gophper-wasm/php/p164.Fn15903
func Fn15903(*base.Module,int32,int32,int32)
//go:linkname Fn15919 github.com/mpyw/gophper-wasm/php/p250.Fn15919
func Fn15919(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn16092 github.com/mpyw/gophper-wasm/php/p241.Fn16092
func Fn16092(*base.Module,int32)int32
//go:linkname Fn16094 github.com/mpyw/gophper-wasm/php/p261.Fn16094
func Fn16094(*base.Module,int32)int32
//go:linkname Fn16095 github.com/mpyw/gophper-wasm/php/p261.Fn16095
func Fn16095(*base.Module,int32)int32
//go:linkname Fn16096 github.com/mpyw/gophper-wasm/php/p255.Fn16096
func Fn16096(*base.Module,int32)int32
//go:linkname Fn17011 github.com/mpyw/gophper-wasm/php/p238.Fn17011
func Fn17011(*base.Module,int32,int32)int32
//go:linkname Fn17014 github.com/mpyw/gophper-wasm/php/p259.Fn17014
func Fn17014(*base.Module,int32)
//go:linkname Fn17015 github.com/mpyw/gophper-wasm/php/p271.Fn17015
func Fn17015(*base.Module)int32
//go:linkname Fn17052 github.com/mpyw/gophper-wasm/php/p267.Fn17052
func Fn17052(*base.Module,int32)
//go:linkname Fn17054 github.com/mpyw/gophper-wasm/php/p271.Fn17054
func Fn17054(*base.Module,int32)int32
//go:linkname Fn17071 github.com/mpyw/gophper-wasm/php/p272.Fn17071
func Fn17071(*base.Module,int32)
//go:linkname Fn17086 github.com/mpyw/gophper-wasm/php/p272.Fn17086
func Fn17086(*base.Module,int32,int32,int32)int32
//go:linkname Fn17089 github.com/mpyw/gophper-wasm/php/p272.Fn17089
func Fn17089(*base.Module,int32,int32,int32)int32
//go:linkname Fn17093 github.com/mpyw/gophper-wasm/php/p143.Fn17093
func Fn17093(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn17197 github.com/mpyw/gophper-wasm/php/p247.Fn17197
func Fn17197(*base.Module,int32)int32
//go:linkname Fn17198 github.com/mpyw/gophper-wasm/php/p246.Fn17198
func Fn17198(*base.Module,int32)int32
//go:linkname Fn17205 github.com/mpyw/gophper-wasm/php/p233.Fn17205
func Fn17205(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn17210 github.com/mpyw/gophper-wasm/php/p268.Fn17210
func Fn17210(*base.Module,int32,int32,int32)int32
//go:linkname Fn17237 github.com/mpyw/gophper-wasm/php/p270.Fn17237
func Fn17237(*base.Module,int32,int32,int32)int32
//go:linkname Fn17307 github.com/mpyw/gophper-wasm/php/p263.Fn17307
func Fn17307(*base.Module,int32)
//go:linkname Fn17308 github.com/mpyw/gophper-wasm/php/p271.Fn17308
func Fn17308(*base.Module)int32
//go:linkname Fn17316 github.com/mpyw/gophper-wasm/php/p268.Fn17316
func Fn17316(*base.Module,int32,int32)int32
//go:linkname Fn17402 github.com/mpyw/gophper-wasm/php/p233.Fn17402
func Fn17402(*base.Module,int32,int32)int32
//go:linkname Fn17525 github.com/mpyw/gophper-wasm/php/p244.Fn17525
func Fn17525(*base.Module,int32)int32
//go:linkname Fn17527 github.com/mpyw/gophper-wasm/php/p123.Fn17527
func Fn17527(*base.Module,int32,int32)int32
//go:linkname Fn17528 github.com/mpyw/gophper-wasm/php/p99.Fn17528
func Fn17528(*base.Module,int32,int32,int32)int32
//go:linkname Fn17704 github.com/mpyw/gophper-wasm/php/p272.Fn17704
func Fn17704(*base.Module)int32
//go:linkname Fn17705 github.com/mpyw/gophper-wasm/php/p271.Fn17705
func Fn17705(*base.Module,int32)
//go:linkname Fn17706 github.com/mpyw/gophper-wasm/php/p247.Fn17706
func Fn17706(*base.Module,int32,int32,int32)int32
//go:linkname Fn17707 github.com/mpyw/gophper-wasm/php/p189.Fn17707
func Fn17707(*base.Module,int32,int32)int32
//go:linkname Fn17726 github.com/mpyw/gophper-wasm/php/p249.Fn17726
func Fn17726(*base.Module,int32)
//go:linkname Fn17777 github.com/mpyw/gophper-wasm/php/p252.Fn17777
func Fn17777(*base.Module,int32,int32)int32
//go:linkname Fn17881 github.com/mpyw/gophper-wasm/php/p266.Fn17881
func Fn17881(*base.Module,int32)
//go:linkname Fn17883 github.com/mpyw/gophper-wasm/php/p270.Fn17883
func Fn17883(*base.Module,int32)int32
//go:linkname Fn17914 github.com/mpyw/gophper-wasm/php/p244.Fn17914
func Fn17914(*base.Module)
//go:linkname Fn17928 github.com/mpyw/gophper-wasm/php/p74.Fn17928
func Fn17928(*base.Module)
//go:linkname Fn17929 github.com/mpyw/gophper-wasm/php/p74.Fn17929
func Fn17929(*base.Module,int32,int32,int32)
//go:linkname Fn17930 github.com/mpyw/gophper-wasm/php/p74.Fn17930
func Fn17930(*base.Module,int32,int32,int32,int32)
//go:linkname Fn17989 github.com/mpyw/gophper-wasm/php/p271.Fn17989
func Fn17989(*base.Module,int32)int32
//go:linkname Fn18027 github.com/mpyw/gophper-wasm/php/p249.Fn18027
func Fn18027(*base.Module,int32)int32
//go:linkname Fn18383 github.com/mpyw/gophper-wasm/php/p257.Fn18383
func Fn18383(*base.Module,int32)int32
//go:linkname Fn18398 github.com/mpyw/gophper-wasm/php/p161.Fn18398
func Fn18398(*base.Module,int32)int32
//go:linkname Fn18399 github.com/mpyw/gophper-wasm/php/p210.Fn18399
func Fn18399(*base.Module,int32,int32)int32
//go:linkname Fn18400 github.com/mpyw/gophper-wasm/php/p245.Fn18400
func Fn18400(*base.Module,int32,int32,int32)int32
//go:linkname Fn18495 github.com/mpyw/gophper-wasm/php/p92.Fn18495
func Fn18495(*base.Module,int32,int32,int32)int32
//go:linkname Fn18496 github.com/mpyw/gophper-wasm/php/p241.Fn18496
func Fn18496(*base.Module,int32,int32)int32
//go:linkname Fn18570 github.com/mpyw/gophper-wasm/php/p265.Fn18570
func Fn18570(*base.Module,int32)
//go:linkname Fn18595 github.com/mpyw/gophper-wasm/php/p234.Fn18595
func Fn18595(*base.Module,int32,int32,int32)int32
//go:linkname Fn18609 github.com/mpyw/gophper-wasm/php/p273.Fn18609
func Fn18609(*base.Module,int32)int32
//go:linkname Fn18611 github.com/mpyw/gophper-wasm/php/p273.Fn18611
func Fn18611(*base.Module,int32)int32
//go:linkname Fn18612 github.com/mpyw/gophper-wasm/php/p169.Fn18612
func Fn18612(*base.Module,int32,int32)int32
//go:linkname Fn18614 github.com/mpyw/gophper-wasm/php/p269.Fn18614
func Fn18614(*base.Module,int32,int32)int32
//go:linkname Fn18620 github.com/mpyw/gophper-wasm/php/p272.Fn18620
func Fn18620(*base.Module,int32,int32,int32)int32
//go:linkname Fn18622 github.com/mpyw/gophper-wasm/php/p261.Fn18622
func Fn18622(*base.Module,int32)
//go:linkname Fn18625 github.com/mpyw/gophper-wasm/php/p272.Fn18625
func Fn18625(*base.Module,int32)int32
//go:linkname Fn18629 github.com/mpyw/gophper-wasm/php/p102.Fn18629
func Fn18629(*base.Module,int32,int32)int32
//go:linkname Fn18714 github.com/mpyw/gophper-wasm/php/p190.Fn18714
func Fn18714(*base.Module,int32,int32)int32
//go:linkname Fn18716 github.com/mpyw/gophper-wasm/php/p241.Fn18716
func Fn18716(*base.Module,int32,int32)int32
//go:linkname Fn18739 github.com/mpyw/gophper-wasm/php/p229.Fn18739
func Fn18739(*base.Module,int32,int32)int32
//go:linkname Fn18778 github.com/mpyw/gophper-wasm/php/p272.Fn18778
func Fn18778(*base.Module,int32)int32
//go:linkname Fn18786 github.com/mpyw/gophper-wasm/php/p272.Fn18786
func Fn18786(*base.Module,int32,int32,int32)int32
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
//go:linkname Fn18840 github.com/mpyw/gophper-wasm/php/p269.Fn18840
func Fn18840(*base.Module,int32,int32,int32)int32
//go:linkname Fn18843 github.com/mpyw/gophper-wasm/php/p269.Fn18843
func Fn18843(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn18862 github.com/mpyw/gophper-wasm/php/p262.Fn18862
func Fn18862(*base.Module,int32,int32,int32)int32
//go:linkname Fn18868 github.com/mpyw/gophper-wasm/php/p268.Fn18868
func Fn18868(*base.Module,int32)int32
//go:linkname Fn18870 github.com/mpyw/gophper-wasm/php/p228.Fn18870
func Fn18870(*base.Module,int32,int64,int32)int32
//go:linkname Fn18872 github.com/mpyw/gophper-wasm/php/p262.Fn18872
func Fn18872(*base.Module,int32,int32,int32)int32
//go:linkname Fn18876 github.com/mpyw/gophper-wasm/php/p269.Fn18876
func Fn18876(*base.Module,int32)
//go:linkname Fn18888 github.com/mpyw/gophper-wasm/php/p270.Fn18888
func Fn18888(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn18889 github.com/mpyw/gophper-wasm/php/p270.Fn18889
func Fn18889(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn18942 github.com/mpyw/gophper-wasm/php/p116.Fn18942
func Fn18942(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn18979 github.com/mpyw/gophper-wasm/php/p271.Fn18979
func Fn18979(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn19031 github.com/mpyw/gophper-wasm/php/p271.Fn19031
func Fn19031(*base.Module,int32)
//go:linkname Fn19055 github.com/mpyw/gophper-wasm/php/p238.Fn19055
func Fn19055(*base.Module,int32)int32
//go:linkname Fn19057 github.com/mpyw/gophper-wasm/php/p272.Fn19057
func Fn19057(*base.Module,int32)int32
//go:linkname Fn19065 github.com/mpyw/gophper-wasm/php/p239.Fn19065
func Fn19065(*base.Module,int32)int32
//go:linkname Fn19074 github.com/mpyw/gophper-wasm/php/p272.Fn19074
func Fn19074(*base.Module,int32,int32,int32)int32
//go:linkname Fn19140 github.com/mpyw/gophper-wasm/php/p272.Fn19140
func Fn19140(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn19166 github.com/mpyw/gophper-wasm/php/p229.Fn19166
func Fn19166(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn19266 github.com/mpyw/gophper-wasm/php/p219.Fn19266
func Fn19266(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn19274 github.com/mpyw/gophper-wasm/php/p256.Fn19274
func Fn19274(*base.Module)int32
//go:linkname Fn19279 github.com/mpyw/gophper-wasm/php/p261.Fn19279
func Fn19279(*base.Module,int32,int32)int32
//go:linkname Fn19283 github.com/mpyw/gophper-wasm/php/p261.Fn19283
func Fn19283(*base.Module,int32,int32)int32
//go:linkname Fn19297 github.com/mpyw/gophper-wasm/php/p238.Fn19297
func Fn19297(*base.Module,int32,int32)int32
//go:linkname Fn19448 github.com/mpyw/gophper-wasm/php/p74.Fn19448
func Fn19448(*base.Module,int32,int32)int32
//go:linkname Fn19451 github.com/mpyw/gophper-wasm/php/p255.Fn19451
func Fn19451(*base.Module,int32,int32)
//go:linkname Fn19526 github.com/mpyw/gophper-wasm/php/p230.Fn19526
func Fn19526(*base.Module,int32,int32,int32)int32
//go:linkname Fn19809 github.com/mpyw/gophper-wasm/php/p246.Fn19809
func Fn19809(*base.Module,int32,int32)int32
//go:linkname Fn19812 github.com/mpyw/gophper-wasm/php/p264.Fn19812
func Fn19812(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn19982 github.com/mpyw/gophper-wasm/php/p272.Fn19982
func Fn19982(*base.Module,int32)
//go:linkname Fn19983 github.com/mpyw/gophper-wasm/php/p272.Fn19983
func Fn19983(*base.Module,int32)int32
//go:linkname Fn20024 github.com/mpyw/gophper-wasm/php/p272.Fn20024
func Fn20024(*base.Module,int32)
//go:linkname Fn20054 github.com/mpyw/gophper-wasm/php/p259.Fn20054
func Fn20054(*base.Module)int32
//go:linkname Fn20067 github.com/mpyw/gophper-wasm/php/p272.Fn20067
func Fn20067(*base.Module,int32)
//go:linkname Fn20074 github.com/mpyw/gophper-wasm/php/p269.Fn20074
func Fn20074(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn20229 github.com/mpyw/gophper-wasm/php/p172.Fn20229
func Fn20229(*base.Module,int32,int32)int32
//go:linkname Fn20307 github.com/mpyw/gophper-wasm/php/p241.Fn20307
func Fn20307(*base.Module,int32,int32)int32
//go:linkname Fn20536 github.com/mpyw/gophper-wasm/php/p195.Fn20536
func Fn20536(*base.Module,int32,int32)int32
//go:linkname Fn20546 github.com/mpyw/gophper-wasm/php/p262.Fn20546
func Fn20546(*base.Module,int32,int32,int32)int32
//go:linkname Fn21387 github.com/mpyw/gophper-wasm/php/p255.Fn21387
func Fn21387(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn22760 github.com/mpyw/gophper-wasm/php/p202.Fn22760
func Fn22760(*base.Module,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn22815 github.com/mpyw/gophper-wasm/php/p272.Fn22815
func Fn22815(*base.Module)int32
//go:linkname Fn22816 github.com/mpyw/gophper-wasm/php/p272.Fn22816
func Fn22816(*base.Module,int32)
//go:linkname Fn22847 github.com/mpyw/gophper-wasm/php/p25.Fn22847
func Fn22847(*base.Module,int32,int32,int32)
//go:linkname Fn22852 github.com/mpyw/gophper-wasm/php/p261.Fn22852
func Fn22852(*base.Module,int32,int32)
//go:linkname Fn22853 github.com/mpyw/gophper-wasm/php/p61.Fn22853
func Fn22853(*base.Module,int32,int32)
//go:linkname Fn22857 github.com/mpyw/gophper-wasm/php/p25.Fn22857
func Fn22857(*base.Module)int32
//go:linkname Fn22859 github.com/mpyw/gophper-wasm/php/p226.Fn22859
func Fn22859(*base.Module,int64)int32
//go:linkname Fn22861 github.com/mpyw/gophper-wasm/php/p217.Fn22861
func Fn22861(*base.Module,int32,int64)int32
//go:linkname Fn22877 github.com/mpyw/gophper-wasm/php/p253.Fn22877
func Fn22877(*base.Module,int32,int32)int32
//go:linkname Fn22879 github.com/mpyw/gophper-wasm/php/p136.Fn22879
func Fn22879(*base.Module,int32,int32)
//go:linkname Fn22907 github.com/mpyw/gophper-wasm/php/p252.Fn22907
func Fn22907(*base.Module,int32)int32
//go:linkname Fn22917 github.com/mpyw/gophper-wasm/php/p153.Fn22917
func Fn22917(*base.Module,int32,int32,int64,int32,int32)int32
//go:linkname Fn22976 github.com/mpyw/gophper-wasm/php/p240.Fn22976
func Fn22976(*base.Module,int32)
//go:linkname Fn22991 github.com/mpyw/gophper-wasm/php/p230.Fn22991
func Fn22991(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn22993 github.com/mpyw/gophper-wasm/php/p248.Fn22993
func Fn22993(*base.Module,int32)
//go:linkname Fn23008 github.com/mpyw/gophper-wasm/php/p265.Fn23008
func Fn23008(*base.Module,int32)
//go:linkname Fn23019 github.com/mpyw/gophper-wasm/php/p258.Fn23019
func Fn23019(*base.Module,int32,int32)int32
//go:linkname Fn23037 github.com/mpyw/gophper-wasm/php/p187.Fn23037
func Fn23037(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn23043 github.com/mpyw/gophper-wasm/php/p239.Fn23043
func Fn23043(*base.Module,int32)int32
//go:linkname Fn23059 github.com/mpyw/gophper-wasm/php/p134.Fn23059
func Fn23059(*base.Module,int32,int32,int32)
//go:linkname Fn23065 github.com/mpyw/gophper-wasm/php/p125.Fn23065
func Fn23065(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn23080 github.com/mpyw/gophper-wasm/php/p257.Fn23080
func Fn23080(*base.Module,int32,int32)int32
//go:linkname Fn23082 github.com/mpyw/gophper-wasm/php/p140.Fn23082
func Fn23082(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn23092 github.com/mpyw/gophper-wasm/php/p187.Fn23092
func Fn23092(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn23093 github.com/mpyw/gophper-wasm/php/p138.Fn23093
func Fn23093(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn23239 github.com/mpyw/gophper-wasm/php/p237.Fn23239
func Fn23239(*base.Module,int32,int32,int64)int32
//go:linkname Fn23324 github.com/mpyw/gophper-wasm/php/p61.Fn23324
func Fn23324(*base.Module,int32,int32)
//go:linkname Fn23415 github.com/mpyw/gophper-wasm/php/p178.Fn23415
func Fn23415(*base.Module,int32,int32)int32
//go:linkname Fn23443 github.com/mpyw/gophper-wasm/php/p267.Fn23443
func Fn23443(*base.Module,int32,int32)int32
//go:linkname Fn23478 github.com/mpyw/gophper-wasm/php/p237.Fn23478
func Fn23478(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn23509 github.com/mpyw/gophper-wasm/php/p250.Fn23509
func Fn23509(*base.Module,int32,int32,int32)int32
//go:linkname Fn23770 github.com/mpyw/gophper-wasm/php/p107.Fn23770
func Fn23770(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn23955 github.com/mpyw/gophper-wasm/php/p230.Fn23955
func Fn23955(*base.Module,int32)
//go:linkname Fn24204 github.com/mpyw/gophper-wasm/php/p199.Fn24204
func Fn24204(*base.Module,int32)
//go:linkname Fn24276 github.com/mpyw/gophper-wasm/php/p263.Fn24276
func Fn24276(*base.Module,int32)
//go:linkname Fn24334 github.com/mpyw/gophper-wasm/php/p266.Fn24334
func Fn24334(*base.Module,int32,int32)int32
//go:linkname Fn24396 github.com/mpyw/gophper-wasm/php/p239.Fn24396
func Fn24396(*base.Module,int32,int32)int64
//go:linkname Fn24485 github.com/mpyw/gophper-wasm/php/p176.Fn24485
func Fn24485(*base.Module,int32,int32,int32,int32)
//go:linkname Fn24486 github.com/mpyw/gophper-wasm/php/p257.Fn24486
func Fn24486(*base.Module,int32,int32,int32)
//go:linkname Fn24491 github.com/mpyw/gophper-wasm/php/p260.Fn24491
func Fn24491(*base.Module,int32,int32,int32,int32)
//go:linkname Fn24728 github.com/mpyw/gophper-wasm/php/p259.Fn24728
func Fn24728(*base.Module,int32,int32)int32
//go:linkname Fn24764 github.com/mpyw/gophper-wasm/php/p203.Fn24764
func Fn24764(*base.Module,int32,int32,int64,int32)
//go:linkname Fn24796 github.com/mpyw/gophper-wasm/php/p268.Fn24796
func Fn24796(*base.Module,int32)
//go:linkname Fn24802 github.com/mpyw/gophper-wasm/php/p272.Fn24802
func Fn24802(*base.Module,int32)int32
//go:linkname Fn24804 github.com/mpyw/gophper-wasm/php/p154.Fn24804
func Fn24804(*base.Module,int32,int32)int32
//go:linkname Fn24960 github.com/mpyw/gophper-wasm/php/p273.Fn24960
func Fn24960(*base.Module,int32)int32
//go:linkname Fn24986 github.com/mpyw/gophper-wasm/php/p244.Fn24986
func Fn24986(*base.Module,int32,int32,int64)int32
//go:linkname Fn24996 github.com/mpyw/gophper-wasm/php/p184.Fn24996
func Fn24996(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn25070 github.com/mpyw/gophper-wasm/php/p265.Fn25070
func Fn25070(*base.Module,int32)
//go:linkname Fn25145 github.com/mpyw/gophper-wasm/php/p266.Fn25145
func Fn25145(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn25349 github.com/mpyw/gophper-wasm/php/p265.Fn25349
func Fn25349(*base.Module,int32)
//go:linkname Fn25474 github.com/mpyw/gophper-wasm/php/p238.Fn25474
func Fn25474(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn25953 github.com/mpyw/gophper-wasm/php/p272.Fn25953
func Fn25953(*base.Module,int32)int32
//go:linkname Fn25954 github.com/mpyw/gophper-wasm/php/p262.Fn25954
func Fn25954(*base.Module,int32,int32)int32
//go:linkname Fn26112 github.com/mpyw/gophper-wasm/php/p273.Fn26112
func Fn26112(*base.Module,int32)int32
//go:linkname Fn26914 github.com/mpyw/gophper-wasm/php/p269.Fn26914
func Fn26914(*base.Module,int32,int32)int32
//go:linkname Fn27038 github.com/mpyw/gophper-wasm/php/p268.Fn27038
func Fn27038(*base.Module,int32,int32,int32)
//go:linkname Fn27065 github.com/mpyw/gophper-wasm/php/p271.Fn27065
func Fn27065(*base.Module,int32,int32)int32
//go:linkname Fn27066 github.com/mpyw/gophper-wasm/php/p273.Fn27066
func Fn27066(*base.Module,int32)int32
//go:linkname Fn27485 github.com/mpyw/gophper-wasm/php/p270.Fn27485
func Fn27485(*base.Module,int32,int32,int32)int32
//go:linkname Fn27629 github.com/mpyw/gophper-wasm/php/p248.Fn27629
func Fn27629(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn31822 github.com/mpyw/gophper-wasm/php/p263.Fn31822
func Fn31822(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn31830 github.com/mpyw/gophper-wasm/php/p263.Fn31830
func Fn31830(*base.Module,int32)int32
//go:linkname Fn32037 github.com/mpyw/gophper-wasm/php/p268.Fn32037
func Fn32037(*base.Module,int32)int32
//go:linkname Fn32044 github.com/mpyw/gophper-wasm/php/p213.Fn32044
func Fn32044(*base.Module,int32)int32
//go:linkname Fn32234 github.com/mpyw/gophper-wasm/php/p272.Fn32234
func Fn32234(*base.Module,int32)int32
//go:linkname Fn32290 github.com/mpyw/gophper-wasm/php/p235.Fn32290
func Fn32290(*base.Module,int32,int32)int32
//go:linkname Fn32416 github.com/mpyw/gophper-wasm/php/p57.Fn32416
func Fn32416(*base.Module,int32)float64
//go:linkname Fn32434 github.com/mpyw/gophper-wasm/php/p272.Fn32434
func Fn32434(*base.Module,int32)
//go:linkname Fn32439 github.com/mpyw/gophper-wasm/php/p236.Fn32439
func Fn32439(*base.Module,int32)
//go:linkname Fn32725 github.com/mpyw/gophper-wasm/php/p239.Fn32725
func Fn32725(*base.Module,int32,int32,int32,int32)
//go:linkname Fn32794 github.com/mpyw/gophper-wasm/php/p270.Fn32794
func Fn32794(*base.Module,int32)
//go:linkname Fn33066 github.com/mpyw/gophper-wasm/php/p267.Fn33066
func Fn33066(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn33070 github.com/mpyw/gophper-wasm/php/p261.Fn33070
func Fn33070(*base.Module,int32)int32
//go:linkname Fn33155 github.com/mpyw/gophper-wasm/php/p242.Fn33155
func Fn33155(*base.Module,int32,int32)int32
//go:linkname Fn33166 github.com/mpyw/gophper-wasm/php/p83.Fn33166
func Fn33166(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn33171 github.com/mpyw/gophper-wasm/php/p269.Fn33171
func Fn33171(*base.Module,int32,int32,int32)int32
//go:linkname Fn33567 github.com/mpyw/gophper-wasm/php/p266.Fn33567
func Fn33567(*base.Module,int32)int32
//go:linkname Fn33742 github.com/mpyw/gophper-wasm/php/p272.Fn33742
func Fn33742(*base.Module,int32)
//go:linkname Fn33793 github.com/mpyw/gophper-wasm/php/p270.Fn33793
func Fn33793(*base.Module,int32,int32)
//go:linkname Fn33809 github.com/mpyw/gophper-wasm/php/p267.Fn33809
func Fn33809(*base.Module,int32,int32)int32
//go:linkname Fn33853 github.com/mpyw/gophper-wasm/php/p121.Fn33853
func Fn33853(*base.Module,int32,int32,float64,int32,int32)
//go:linkname Fn34265 github.com/mpyw/gophper-wasm/php/p258.Fn34265
func Fn34265(*base.Module,int32,int32)
//go:linkname Fn34270 github.com/mpyw/gophper-wasm/php/p223.Fn34270
func Fn34270(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn34278 github.com/mpyw/gophper-wasm/php/p208.Fn34278
func Fn34278(*base.Module,int32)int32
//go:linkname Fn34280 github.com/mpyw/gophper-wasm/php/p266.Fn34280
func Fn34280(*base.Module,int32)
//go:linkname Fn34333 github.com/mpyw/gophper-wasm/php/p220.Fn34333
func Fn34333(*base.Module,int32,int32)
//go:linkname Fn34335 github.com/mpyw/gophper-wasm/php/p261.Fn34335
func Fn34335(*base.Module,int32)int32
//go:linkname Fn34341 github.com/mpyw/gophper-wasm/php/p261.Fn34341
func Fn34341(*base.Module,int32)int32
//go:linkname Fn34415 github.com/mpyw/gophper-wasm/php/p272.Fn34415
func Fn34415(*base.Module)int32
//go:linkname Fn34468 github.com/mpyw/gophper-wasm/php/p273.Fn34468
func Fn34468(*base.Module,int32)
//go:linkname Fn34495 github.com/mpyw/gophper-wasm/php/p242.Fn34495
func Fn34495(*base.Module,int32)int32
//go:linkname Fn34496 github.com/mpyw/gophper-wasm/php/p259.Fn34496
func Fn34496(*base.Module,int32)int32
//go:linkname Fn34497 github.com/mpyw/gophper-wasm/php/p259.Fn34497
func Fn34497(*base.Module,int32)int32
//go:linkname Fn34729 github.com/mpyw/gophper-wasm/php/p188.Fn34729
func Fn34729(*base.Module,int32,int32,int32)
//go:linkname Fn34999 github.com/mpyw/gophper-wasm/php/p265.Fn34999
func Fn34999(*base.Module,int32,int32)
//go:linkname Fn35190 github.com/mpyw/gophper-wasm/php/p252.Fn35190
func Fn35190(*base.Module,int32,int32)int32
//go:linkname Fn35210 github.com/mpyw/gophper-wasm/php/p219.Fn35210
func Fn35210(*base.Module,int32)int32
//go:linkname Fn35224 github.com/mpyw/gophper-wasm/php/p267.Fn35224
func Fn35224(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn35245 github.com/mpyw/gophper-wasm/php/p238.Fn35245
func Fn35245(*base.Module,int32)
//go:linkname Fn35370 github.com/mpyw/gophper-wasm/php/p252.Fn35370
func Fn35370(*base.Module,int32)int32
//go:linkname Fn35371 github.com/mpyw/gophper-wasm/php/p270.Fn35371
func Fn35371(*base.Module,int32)
//go:linkname Fn35502 github.com/mpyw/gophper-wasm/php/p167.Fn35502
func Fn35502(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn35514 github.com/mpyw/gophper-wasm/php/p271.Fn35514
func Fn35514(*base.Module,int32,int32)int32
//go:linkname Fn35521 github.com/mpyw/gophper-wasm/php/p267.Fn35521
func Fn35521(*base.Module,int32)int32
//go:linkname Fn35529 github.com/mpyw/gophper-wasm/php/p252.Fn35529
func Fn35529(*base.Module,int32,int32)int32
//go:linkname Fn35560 github.com/mpyw/gophper-wasm/php/p264.Fn35560
func Fn35560(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn35641 github.com/mpyw/gophper-wasm/php/p256.Fn35641
func Fn35641(*base.Module,int32)
//go:linkname Fn35766 github.com/mpyw/gophper-wasm/php/p271.Fn35766
func Fn35766(*base.Module,int32)int32
//go:linkname Fn36001 github.com/mpyw/gophper-wasm/php/p249.Fn36001
func Fn36001(*base.Module,int32,int32,int32)
//go:linkname Fn36063 github.com/mpyw/gophper-wasm/php/p43.Fn36063
func Fn36063(*base.Module,int32,int32,int32)int32
//go:linkname Fn36086 github.com/mpyw/gophper-wasm/php/p271.Fn36086
func Fn36086(*base.Module,int32)int32
//go:linkname Fn36870 github.com/mpyw/gophper-wasm/php/p247.Fn36870
func Fn36870(*base.Module,int32,int32,int32)int32
//go:linkname Fn36904 github.com/mpyw/gophper-wasm/php/p177.Fn36904
func Fn36904(*base.Module,int32,int32,int32,int64,int32,int32)int32
//go:linkname Fn36945 github.com/mpyw/gophper-wasm/php/p185.Fn36945
func Fn36945(*base.Module,int32,int32,int64)
//go:linkname Fn36951 github.com/mpyw/gophper-wasm/php/p188.Fn36951
func Fn36951(*base.Module,int32,int32,int64)
//go:linkname Fn36997 github.com/mpyw/gophper-wasm/php/p270.Fn36997
func Fn36997(*base.Module,int32,int32)int32
//go:linkname Fn37028 github.com/mpyw/gophper-wasm/php/p268.Fn37028
func Fn37028(*base.Module,int32,int32)
//go:linkname Fn37037 github.com/mpyw/gophper-wasm/php/p254.Fn37037
func Fn37037(*base.Module,int32,int32)
//go:linkname Fn37099 github.com/mpyw/gophper-wasm/php/p235.Fn37099
func Fn37099(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn37137 github.com/mpyw/gophper-wasm/php/p63.Fn37137
func Fn37137(*base.Module,int32,int32,int32)int32
//go:linkname Fn37138 github.com/mpyw/gophper-wasm/php/p182.Fn37138
func Fn37138(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn37163 github.com/mpyw/gophper-wasm/php/p223.Fn37163
func Fn37163(*base.Module,int32,int32)int32
//go:linkname Fn37417 github.com/mpyw/gophper-wasm/php/p253.Fn37417
func Fn37417(*base.Module,int32,int64,int32)int32
//go:linkname Fn37423 github.com/mpyw/gophper-wasm/php/p272.Fn37423
func Fn37423(*base.Module,int32,int64,int32)int32
//go:linkname Fn37455 github.com/mpyw/gophper-wasm/php/p233.Fn37455
func Fn37455(*base.Module,int32,int32,int64,int32)int64
//go:linkname Fn37456 github.com/mpyw/gophper-wasm/php/p259.Fn37456
func Fn37456(*base.Module,int32)int32
//go:linkname Fn37471 github.com/mpyw/gophper-wasm/php/p273.Fn37471
func Fn37471(*base.Module,int32)int32
//go:linkname Fn37509 github.com/mpyw/gophper-wasm/php/p271.Fn37509
func Fn37509(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn37510 github.com/mpyw/gophper-wasm/php/p181.Fn37510
func Fn37510(*base.Module,int32,int64,int32,int32)int32
//go:linkname Fn37541 github.com/mpyw/gophper-wasm/php/p265.Fn37541
func Fn37541(*base.Module,int32,int32)int32
//go:linkname Fn37545 github.com/mpyw/gophper-wasm/php/p254.Fn37545
func Fn37545(*base.Module,int32,int32)
//go:linkname Fn37734 github.com/mpyw/gophper-wasm/php/p225.Fn37734
func Fn37734(*base.Module,int32,int64,int32)
//go:linkname Fn37752 github.com/mpyw/gophper-wasm/php/p272.Fn37752
func Fn37752(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn37760 github.com/mpyw/gophper-wasm/php/p271.Fn37760
func Fn37760(*base.Module,int32,int32)int32
//go:linkname Fn37790 github.com/mpyw/gophper-wasm/php/p269.Fn37790
func Fn37790(*base.Module,int32,int32,int32,int32)
//go:linkname Fn37793 github.com/mpyw/gophper-wasm/php/p272.Fn37793
func Fn37793(*base.Module,int32)
//go:linkname Fn37797 github.com/mpyw/gophper-wasm/php/p230.Fn37797
func Fn37797(*base.Module)
//go:linkname Fn37838 github.com/mpyw/gophper-wasm/php/p272.Fn37838
func Fn37838(*base.Module,int32)int32
//go:linkname Fn37851 github.com/mpyw/gophper-wasm/php/p184.Fn37851
func Fn37851(*base.Module,int32,int32)int32
//go:linkname Fn37853 github.com/mpyw/gophper-wasm/php/p184.Fn37853
func Fn37853(*base.Module,int32,int32)int32
//go:linkname Fn37920 github.com/mpyw/gophper-wasm/php/p226.Fn37920
func Fn37920(*base.Module,int32)int32
//go:linkname Fn37921 github.com/mpyw/gophper-wasm/php/p270.Fn37921
func Fn37921(*base.Module,int32)
//go:linkname Fn37923 github.com/mpyw/gophper-wasm/php/p24.Fn37923
func Fn37923(*base.Module,int32)int32
//go:linkname Fn37926 github.com/mpyw/gophper-wasm/php/p228.Fn37926
func Fn37926(*base.Module,int32)int32
//go:linkname Fn37939 github.com/mpyw/gophper-wasm/php/p187.Fn37939
func Fn37939(*base.Module,int32,int32,int32)int32
//go:linkname Fn37942 github.com/mpyw/gophper-wasm/php/p268.Fn37942
func Fn37942(*base.Module,int32,int32)int32
//go:linkname Fn37951 github.com/mpyw/gophper-wasm/php/p231.Fn37951
func Fn37951(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn37958 github.com/mpyw/gophper-wasm/php/p270.Fn37958
func Fn37958(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn37967 github.com/mpyw/gophper-wasm/php/p273.Fn37967
func Fn37967(*base.Module,int32)float64
//go:linkname Fn37979 github.com/mpyw/gophper-wasm/php/p263.Fn37979
func Fn37979(*base.Module,int32,int32,int32)int64
//go:linkname Fn37980 github.com/mpyw/gophper-wasm/php/p263.Fn37980
func Fn37980(*base.Module,int32,int32,int32)int32
//go:linkname Fn37981 github.com/mpyw/gophper-wasm/php/p263.Fn37981
func Fn37981(*base.Module,int32,int32,int32)int32
//go:linkname Fn37983 github.com/mpyw/gophper-wasm/php/p267.Fn37983
func Fn37983(*base.Module,int32,int32,int32)int32
//go:linkname Fn37985 github.com/mpyw/gophper-wasm/php/p223.Fn37985
func Fn37985(*base.Module,int32,int32)int32
//go:linkname Fn37989 github.com/mpyw/gophper-wasm/php/p225.Fn37989
func Fn37989(*base.Module,int32,int32)int32
//go:linkname Fn37990 github.com/mpyw/gophper-wasm/php/p265.Fn37990
func Fn37990(*base.Module,int32,int32)int32
//go:linkname Fn37992 github.com/mpyw/gophper-wasm/php/p249.Fn37992
func Fn37992(*base.Module,int32,int32)int32
//go:linkname Fn37997 github.com/mpyw/gophper-wasm/php/p172.Fn37997
func Fn37997(*base.Module,int32)int32
//go:linkname Fn38005 github.com/mpyw/gophper-wasm/php/p247.Fn38005
func Fn38005(*base.Module,int32,int32)int32
//go:linkname Fn38010 github.com/mpyw/gophper-wasm/php/p268.Fn38010
func Fn38010(*base.Module,int32,int32,int32)int32
//go:linkname Fn38022 github.com/mpyw/gophper-wasm/php/p67.Fn38022
func Fn38022(*base.Module,int32)int32
//go:linkname Fn38023 github.com/mpyw/gophper-wasm/php/p130.Fn38023
func Fn38023(*base.Module,int32)
//go:linkname Fn38025 github.com/mpyw/gophper-wasm/php/p155.Fn38025
func Fn38025(*base.Module,int32,int32)int32
