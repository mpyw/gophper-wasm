//go:build !arm64 && !amd64

package p251
import(base"github.com/mpyw/gophper-wasm/php/base"
_"unsafe"
)
//go:linkname Fn247 github.com/mpyw/gophper-wasm/php/p216.Fn247
func Fn247(*base.Module,int32,int32,int32)int32
//go:linkname Fn368 github.com/mpyw/gophper-wasm/php/p273.Fn368
func Fn368(*base.Module)int32
//go:linkname Fn387 github.com/mpyw/gophper-wasm/php/p130.Fn387
func Fn387(*base.Module,int32,int32)
//go:linkname Fn446 github.com/mpyw/gophper-wasm/php/p271.Fn446
func Fn446(*base.Module,int32)int32
//go:linkname Fn743 github.com/mpyw/gophper-wasm/php/p261.Fn743
func Fn743(*base.Module,int32,int32,int32,int32)
//go:linkname Fn863 github.com/mpyw/gophper-wasm/php/p135.Fn863
func Fn863(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn1428 github.com/mpyw/gophper-wasm/php/p268.Fn1428
func Fn1428(*base.Module,int32,int32)
//go:linkname Fn1571 github.com/mpyw/gophper-wasm/php/p242.Fn1571
func Fn1571(*base.Module,int32,int32,int32)int32
//go:linkname Fn1589 github.com/mpyw/gophper-wasm/php/p232.Fn1589
func Fn1589(*base.Module,int32,int32)int32
//go:linkname Fn1674 github.com/mpyw/gophper-wasm/php/p267.Fn1674
func Fn1674(*base.Module,int32,int32,int32,int32)
//go:linkname Fn1766 github.com/mpyw/gophper-wasm/php/p240.Fn1766
func Fn1766(*base.Module,int32,int32)int32
//go:linkname Fn1910 github.com/mpyw/gophper-wasm/php/p273.Fn1910
func Fn1910(*base.Module,int64)int32
//go:linkname Fn1912 github.com/mpyw/gophper-wasm/php/p257.Fn1912
func Fn1912(*base.Module,int32,int64,int64,int64)int32
//go:linkname Fn1920 github.com/mpyw/gophper-wasm/php/p265.Fn1920
func Fn1920(*base.Module,int32,int32,int32)
//go:linkname Fn1922 github.com/mpyw/gophper-wasm/php/p238.Fn1922
func Fn1922(*base.Module,int32)
//go:linkname Fn1939 github.com/mpyw/gophper-wasm/php/p212.Fn1939
func Fn1939(*base.Module,int32)int32
//go:linkname Fn1942 github.com/mpyw/gophper-wasm/php/p189.Fn1942
func Fn1942(*base.Module,int32)int32
//go:linkname Fn1943 github.com/mpyw/gophper-wasm/php/p243.Fn1943
func Fn1943(*base.Module,int32,int32,int32)int32
//go:linkname Fn1980 github.com/mpyw/gophper-wasm/php/p242.Fn1980
func Fn1980(*base.Module,int32,int32)
//go:linkname Fn1984 github.com/mpyw/gophper-wasm/php/p246.Fn1984
func Fn1984(*base.Module,int32)
//go:linkname Fn1997 github.com/mpyw/gophper-wasm/php/p265.Fn1997
func Fn1997(*base.Module,int32)int32
//go:linkname Fn2746 github.com/mpyw/gophper-wasm/php/p202.Fn2746
func Fn2746(*base.Module,int32)int32
//go:linkname Fn3060 github.com/mpyw/gophper-wasm/php/p153.Fn3060
func Fn3060(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn3066 github.com/mpyw/gophper-wasm/php/p187.Fn3066
func Fn3066(*base.Module,int32,int32,int32)int32
//go:linkname Fn3096 github.com/mpyw/gophper-wasm/php/p266.Fn3096
func Fn3096(*base.Module,int32)
//go:linkname Fn3104 github.com/mpyw/gophper-wasm/php/p272.Fn3104
func Fn3104(*base.Module,int32,int32)
//go:linkname Fn3411 github.com/mpyw/gophper-wasm/php/p168.Fn3411
func Fn3411(*base.Module,int32,int32,int32,int32)
//go:linkname Fn3655 github.com/mpyw/gophper-wasm/php/p232.Fn3655
func Fn3655(*base.Module,int32,int32,int32,int64,int64)int32
//go:linkname Fn3844 github.com/mpyw/gophper-wasm/php/p221.Fn3844
func Fn3844(*base.Module,int32,int32)int32
//go:linkname Fn3864 github.com/mpyw/gophper-wasm/php/p265.Fn3864
func Fn3864(*base.Module,int32)int32
//go:linkname Fn3865 github.com/mpyw/gophper-wasm/php/p272.Fn3865
func Fn3865(*base.Module,int32)
//go:linkname Fn3885 github.com/mpyw/gophper-wasm/php/p143.Fn3885
func Fn3885(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn3912 github.com/mpyw/gophper-wasm/php/p271.Fn3912
func Fn3912(*base.Module,int32,int32,int32)
//go:linkname Fn3920 github.com/mpyw/gophper-wasm/php/p268.Fn3920
func Fn3920(*base.Module,int32)int32
//go:linkname Fn3922 github.com/mpyw/gophper-wasm/php/p256.Fn3922
func Fn3922(*base.Module,int32)
//go:linkname Fn4151 github.com/mpyw/gophper-wasm/php/p265.Fn4151
func Fn4151(*base.Module,int32,int32,int32)
//go:linkname Fn4330 github.com/mpyw/gophper-wasm/php/p270.Fn4330
func Fn4330(*base.Module,int32)int32
//go:linkname Fn4338 github.com/mpyw/gophper-wasm/php/p100.Fn4338
func Fn4338(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn4380 github.com/mpyw/gophper-wasm/php/p238.Fn4380
func Fn4380(*base.Module,int32,int32)int32
//go:linkname Fn4886 github.com/mpyw/gophper-wasm/php/p214.Fn4886
func Fn4886(*base.Module,int32,int32,int32)int32
//go:linkname Fn5374 github.com/mpyw/gophper-wasm/php/p257.Fn5374
func Fn5374(*base.Module,int32,int32)
//go:linkname Fn5384 github.com/mpyw/gophper-wasm/php/p184.Fn5384
func Fn5384(*base.Module,int32,int32,int32,int32)
//go:linkname Fn5418 github.com/mpyw/gophper-wasm/php/p233.Fn5418
func Fn5418(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn5440 github.com/mpyw/gophper-wasm/php/p190.Fn5440
func Fn5440(*base.Module,int32,int32,int32,int32)
//go:linkname Fn5497 github.com/mpyw/gophper-wasm/php/p267.Fn5497
func Fn5497(*base.Module,int32,int32)int32
//go:linkname Fn6487 github.com/mpyw/gophper-wasm/php/p38.Fn6487
func Fn6487(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn6488 github.com/mpyw/gophper-wasm/php/p253.Fn6488
func Fn6488(*base.Module,int32,int32,int32)
//go:linkname Fn6501 github.com/mpyw/gophper-wasm/php/p217.Fn6501
func Fn6501(*base.Module,int32,int32)int32
//go:linkname Fn6502 github.com/mpyw/gophper-wasm/php/p198.Fn6502
func Fn6502(*base.Module,int32,int32,int32,int32)
//go:linkname Fn6532 github.com/mpyw/gophper-wasm/php/p272.Fn6532
func Fn6532(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn6956 github.com/mpyw/gophper-wasm/php/p246.Fn6956
func Fn6956(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn7595 github.com/mpyw/gophper-wasm/php/p185.Fn7595
func Fn7595(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn7710 github.com/mpyw/gophper-wasm/php/p105.Fn7710
func Fn7710(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn7818 github.com/mpyw/gophper-wasm/php/p270.Fn7818
func Fn7818(*base.Module,int32,int32,int32)
//go:linkname Fn7863 github.com/mpyw/gophper-wasm/php/p203.Fn7863
func Fn7863(*base.Module,int32,int32,int32)int32
//go:linkname Fn8042 github.com/mpyw/gophper-wasm/php/p200.Fn8042
func Fn8042(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn8044 github.com/mpyw/gophper-wasm/php/p219.Fn8044
func Fn8044(*base.Module,int32,int32,int32,int32)
//go:linkname Fn8054 github.com/mpyw/gophper-wasm/php/p183.Fn8054
func Fn8054(*base.Module,int32,int32,int32,int64,int32)
//go:linkname Fn8125 github.com/mpyw/gophper-wasm/php/p212.Fn8125
func Fn8125(*base.Module,int32)int32
//go:linkname Fn8800 github.com/mpyw/gophper-wasm/php/p175.Fn8800
func Fn8800(*base.Module,int32)int32
//go:linkname Fn9360 github.com/mpyw/gophper-wasm/php/p160.Fn9360
func Fn9360(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn9432 github.com/mpyw/gophper-wasm/php/p254.Fn9432
func Fn9432(*base.Module)int32
//go:linkname Fn9433 github.com/mpyw/gophper-wasm/php/p170.Fn9433
func Fn9433(*base.Module,int32)
//go:linkname Fn9440 github.com/mpyw/gophper-wasm/php/p253.Fn9440
func Fn9440(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn9461 github.com/mpyw/gophper-wasm/php/p142.Fn9461
func Fn9461(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn9675 github.com/mpyw/gophper-wasm/php/p254.Fn9675
func Fn9675(*base.Module,int32,int32,int32,int32)
//go:linkname Fn9718 github.com/mpyw/gophper-wasm/php/p262.Fn9718
func Fn9718(*base.Module,int32,int32,int32)int32
//go:linkname Fn9786 github.com/mpyw/gophper-wasm/php/p254.Fn9786
func Fn9786(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn9881 github.com/mpyw/gophper-wasm/php/p252.Fn9881
func Fn9881(*base.Module,int32,int32,int32)
//go:linkname Fn9882 github.com/mpyw/gophper-wasm/php/p264.Fn9882
func Fn9882(*base.Module,int32)
//go:linkname Fn9905 github.com/mpyw/gophper-wasm/php/p174.Fn9905
func Fn9905(*base.Module,int32,int32)int32
//go:linkname Fn9927 github.com/mpyw/gophper-wasm/php/p158.Fn9927
func Fn9927(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn9952 github.com/mpyw/gophper-wasm/php/p266.Fn9952
func Fn9952(*base.Module,int32,int32)int32
//go:linkname Fn9959 github.com/mpyw/gophper-wasm/php/p247.Fn9959
func Fn9959(*base.Module)int64
//go:linkname Fn9960 github.com/mpyw/gophper-wasm/php/p262.Fn9960
func Fn9960(*base.Module,int64)int32
//go:linkname Fn10278 github.com/mpyw/gophper-wasm/php/p233.Fn10278
func Fn10278(*base.Module,int32,int32,int32)int32
//go:linkname Fn10898 github.com/mpyw/gophper-wasm/php/p70.Fn10898
func Fn10898(*base.Module,int32,int32,int32,int32)
//go:linkname Fn11088 github.com/mpyw/gophper-wasm/php/p270.Fn11088
func Fn11088(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11115 github.com/mpyw/gophper-wasm/php/p150.Fn11115
func Fn11115(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11124 github.com/mpyw/gophper-wasm/php/p265.Fn11124
func Fn11124(*base.Module,int32)
//go:linkname Fn11185 github.com/mpyw/gophper-wasm/php/p244.Fn11185
func Fn11185(*base.Module)
//go:linkname Fn11188 github.com/mpyw/gophper-wasm/php/p253.Fn11188
func Fn11188(*base.Module,int32)
//go:linkname Fn11207 github.com/mpyw/gophper-wasm/php/p153.Fn11207
func Fn11207(*base.Module,int32,int32)int32
//go:linkname Fn11214 github.com/mpyw/gophper-wasm/php/p252.Fn11214
func Fn11214(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11223 github.com/mpyw/gophper-wasm/php/p202.Fn11223
func Fn11223(*base.Module,int32)int32
//go:linkname Fn11228 github.com/mpyw/gophper-wasm/php/p196.Fn11228
func Fn11228(*base.Module,int32)int32
//go:linkname Fn11243 github.com/mpyw/gophper-wasm/php/p269.Fn11243
func Fn11243(*base.Module)int32
//go:linkname Fn11393 github.com/mpyw/gophper-wasm/php/p19.Fn11393
func Fn11393(*base.Module,int32,int32)
//go:linkname Fn11412 github.com/mpyw/gophper-wasm/php/p44.Fn11412
func Fn11412(*base.Module,int32)
//go:linkname Fn11415 github.com/mpyw/gophper-wasm/php/p226.Fn11415
func Fn11415(*base.Module,int32)
//go:linkname Fn11435 github.com/mpyw/gophper-wasm/php/p249.Fn11435
func Fn11435(*base.Module)int32
//go:linkname Fn11437 github.com/mpyw/gophper-wasm/php/p249.Fn11437
func Fn11437(*base.Module)int32
//go:linkname Fn11438 github.com/mpyw/gophper-wasm/php/p249.Fn11438
func Fn11438(*base.Module)int32
//go:linkname Fn11440 github.com/mpyw/gophper-wasm/php/p249.Fn11440
func Fn11440(*base.Module)int32
//go:linkname Fn11462 github.com/mpyw/gophper-wasm/php/p29.Fn11462
func Fn11462(*base.Module,int32)int32
//go:linkname Fn11463 github.com/mpyw/gophper-wasm/php/p120.Fn11463
func Fn11463(*base.Module,int32,int32)int32
//go:linkname Fn11470 github.com/mpyw/gophper-wasm/php/p261.Fn11470
func Fn11470(*base.Module,int32,int32)int32
//go:linkname Fn11471 github.com/mpyw/gophper-wasm/php/p243.Fn11471
func Fn11471(*base.Module,int32)int32
//go:linkname Fn11474 github.com/mpyw/gophper-wasm/php/p269.Fn11474
func Fn11474(*base.Module,int32)int32
//go:linkname Fn11492 github.com/mpyw/gophper-wasm/php/p258.Fn11492
func Fn11492(*base.Module,int32,int32)int32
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
//go:linkname Fn11550 github.com/mpyw/gophper-wasm/php/p258.Fn11550
func Fn11550(*base.Module,int32,int32,int32,int64)
//go:linkname Fn11567 github.com/mpyw/gophper-wasm/php/p270.Fn11567
func Fn11567(*base.Module,int32,int32)
//go:linkname Fn11570 github.com/mpyw/gophper-wasm/php/p269.Fn11570
func Fn11570(*base.Module,int32,int32)
//go:linkname Fn11571 github.com/mpyw/gophper-wasm/php/p260.Fn11571
func Fn11571(*base.Module,int32,int32)
//go:linkname Fn11603 github.com/mpyw/gophper-wasm/php/p264.Fn11603
func Fn11603(*base.Module,int32)
//go:linkname Fn11608 github.com/mpyw/gophper-wasm/php/p256.Fn11608
func Fn11608(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11631 github.com/mpyw/gophper-wasm/php/p250.Fn11631
func Fn11631(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn11639 github.com/mpyw/gophper-wasm/php/p221.Fn11639
func Fn11639(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn11640 github.com/mpyw/gophper-wasm/php/p248.Fn11640
func Fn11640(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn11835 github.com/mpyw/gophper-wasm/php/p270.Fn11835
func Fn11835(*base.Module,int32)int32
//go:linkname Fn11837 github.com/mpyw/gophper-wasm/php/p237.Fn11837
func Fn11837(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11850 github.com/mpyw/gophper-wasm/php/p239.Fn11850
func Fn11850(*base.Module,int32)int32
//go:linkname Fn11965 github.com/mpyw/gophper-wasm/php/p217.Fn11965
func Fn11965(*base.Module,int32)
//go:linkname Fn12025 github.com/mpyw/gophper-wasm/php/p221.Fn12025
func Fn12025(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn12084 github.com/mpyw/gophper-wasm/php/p272.Fn12084
func Fn12084(*base.Module,int32)
//go:linkname Fn12086 github.com/mpyw/gophper-wasm/php/p272.Fn12086
func Fn12086(*base.Module,int32)
//go:linkname Fn12112 github.com/mpyw/gophper-wasm/php/p244.Fn12112
func Fn12112(*base.Module,int32,int32)int32
//go:linkname Fn12379 github.com/mpyw/gophper-wasm/php/p152.Fn12379
func Fn12379(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn13163 github.com/mpyw/gophper-wasm/php/p259.Fn13163
func Fn13163(*base.Module,int32)
//go:linkname Fn13218 github.com/mpyw/gophper-wasm/php/p267.Fn13218
func Fn13218(*base.Module,int32)
//go:linkname Fn13251 github.com/mpyw/gophper-wasm/php/p214.Fn13251
func Fn13251(*base.Module,int32,int32,int32)int32
//go:linkname Fn13253 github.com/mpyw/gophper-wasm/php/p252.Fn13253
func Fn13253(*base.Module,int32,int32,int32,int32)
//go:linkname Fn13254 github.com/mpyw/gophper-wasm/php/p193.Fn13254
func Fn13254(*base.Module)int32
//go:linkname Fn13263 github.com/mpyw/gophper-wasm/php/p264.Fn13263
func Fn13263(*base.Module,int32)
//go:linkname Fn13293 github.com/mpyw/gophper-wasm/php/p203.Fn13293
func Fn13293(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn13301 github.com/mpyw/gophper-wasm/php/p166.Fn13301
func Fn13301(*base.Module,int32,int32)int32
//go:linkname Fn13305 github.com/mpyw/gophper-wasm/php/p171.Fn13305
func Fn13305(*base.Module,int32,int64)int32
//go:linkname Fn13322 github.com/mpyw/gophper-wasm/php/p233.Fn13322
func Fn13322(*base.Module,int32,int32,int32)
//go:linkname Fn13327 github.com/mpyw/gophper-wasm/php/p260.Fn13327
func Fn13327(*base.Module,int32,int64)int32
//go:linkname Fn13499 github.com/mpyw/gophper-wasm/php/p270.Fn13499
func Fn13499(*base.Module,int32)
//go:linkname Fn13501 github.com/mpyw/gophper-wasm/php/p256.Fn13501
func Fn13501(*base.Module,int32)
//go:linkname Fn13505 github.com/mpyw/gophper-wasm/php/p236.Fn13505
func Fn13505(*base.Module,int32,int32,int32)int32
//go:linkname Fn13506 github.com/mpyw/gophper-wasm/php/p232.Fn13506
func Fn13506(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn13516 github.com/mpyw/gophper-wasm/php/p262.Fn13516
func Fn13516(*base.Module,int32,int32)
//go:linkname Fn13517 github.com/mpyw/gophper-wasm/php/p255.Fn13517
func Fn13517(*base.Module,int32,int32,int32)
//go:linkname Fn13523 github.com/mpyw/gophper-wasm/php/p180.Fn13523
func Fn13523(*base.Module,int32,int32,int32)
//go:linkname Fn13554 github.com/mpyw/gophper-wasm/php/p96.Fn13554
func Fn13554(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn13569 github.com/mpyw/gophper-wasm/php/p137.Fn13569
func Fn13569(*base.Module,int32,int32,int32)
//go:linkname Fn13586 github.com/mpyw/gophper-wasm/php/p165.Fn13586
func Fn13586(*base.Module,int32,int32)int32
//go:linkname Fn13598 github.com/mpyw/gophper-wasm/php/p265.Fn13598
func Fn13598(*base.Module,int32,int32)
//go:linkname Fn13625 github.com/mpyw/gophper-wasm/php/p271.Fn13625
func Fn13625(*base.Module,int32,int32)
//go:linkname Fn13649 github.com/mpyw/gophper-wasm/php/p178.Fn13649
func Fn13649(*base.Module,int32)int32
//go:linkname Fn13655 github.com/mpyw/gophper-wasm/php/p178.Fn13655
func Fn13655(*base.Module,int32)int32
//go:linkname Fn13656 github.com/mpyw/gophper-wasm/php/p151.Fn13656
func Fn13656(*base.Module,int32,int32,int32)int32
//go:linkname Fn13660 github.com/mpyw/gophper-wasm/php/p155.Fn13660
func Fn13660(*base.Module,int32,int32,int32)int32
//go:linkname Fn13661 github.com/mpyw/gophper-wasm/php/p152.Fn13661
func Fn13661(*base.Module,int32,int32,int32)int32
//go:linkname Fn13666 github.com/mpyw/gophper-wasm/php/p204.Fn13666
func Fn13666(*base.Module,int32,int32,int32)int32
//go:linkname Fn13668 github.com/mpyw/gophper-wasm/php/p246.Fn13668
func Fn13668(*base.Module,int32)int32
//go:linkname Fn13672 github.com/mpyw/gophper-wasm/php/p169.Fn13672
func Fn13672(*base.Module,int32,int32,int32)int32
//go:linkname Fn13673 github.com/mpyw/gophper-wasm/php/p172.Fn13673
func Fn13673(*base.Module,int32,int32,int32)int32
//go:linkname Fn13674 github.com/mpyw/gophper-wasm/php/p172.Fn13674
func Fn13674(*base.Module,int32,int32,int32)int32
//go:linkname Fn13675 github.com/mpyw/gophper-wasm/php/p202.Fn13675
func Fn13675(*base.Module,int32,int32,int32)int32
//go:linkname Fn13676 github.com/mpyw/gophper-wasm/php/p202.Fn13676
func Fn13676(*base.Module,int32,int32,int32)int32
//go:linkname Fn13700 github.com/mpyw/gophper-wasm/php/p262.Fn13700
func Fn13700(*base.Module,int32,int32)int32
//go:linkname Fn13743 github.com/mpyw/gophper-wasm/php/p249.Fn13743
func Fn13743(*base.Module,int32,int32,int32)int32
//go:linkname Fn13772 github.com/mpyw/gophper-wasm/php/p271.Fn13772
func Fn13772(*base.Module,int32)int64
//go:linkname Fn13773 github.com/mpyw/gophper-wasm/php/p189.Fn13773
func Fn13773(*base.Module,int32,int32)int64
//go:linkname Fn13787 github.com/mpyw/gophper-wasm/php/p59.Fn13787
func Fn13787(*base.Module,int32,int32)float64
//go:linkname Fn13800 github.com/mpyw/gophper-wasm/php/p151.Fn13800
func Fn13800(*base.Module,float64,int32,int32,int32,int32)int32
//go:linkname Fn13802 github.com/mpyw/gophper-wasm/php/p269.Fn13802
func Fn13802(*base.Module,int32)
//go:linkname Fn13803 github.com/mpyw/gophper-wasm/php/p257.Fn13803
func Fn13803(*base.Module,int32)
//go:linkname Fn13850 github.com/mpyw/gophper-wasm/php/p252.Fn13850
func Fn13850(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn13870 github.com/mpyw/gophper-wasm/php/p268.Fn13870
func Fn13870(*base.Module,int32,int32,int32)
//go:linkname Fn13872 github.com/mpyw/gophper-wasm/php/p269.Fn13872
func Fn13872(*base.Module,int32,int32,int32)
//go:linkname Fn13876 github.com/mpyw/gophper-wasm/php/p249.Fn13876
func Fn13876(*base.Module,int32,int32,int32)
//go:linkname Fn13878 github.com/mpyw/gophper-wasm/php/p261.Fn13878
func Fn13878(*base.Module,int32,int32)
//go:linkname Fn13880 github.com/mpyw/gophper-wasm/php/p261.Fn13880
func Fn13880(*base.Module,int32,int32)
//go:linkname Fn13884 github.com/mpyw/gophper-wasm/php/p241.Fn13884
func Fn13884(*base.Module)int32
//go:linkname Fn14016 github.com/mpyw/gophper-wasm/php/p212.Fn14016
func Fn14016(*base.Module,int32,int32,int32)int32
//go:linkname Fn14019 github.com/mpyw/gophper-wasm/php/p198.Fn14019
func Fn14019(*base.Module,int32,int32,int32)int32
//go:linkname Fn14023 github.com/mpyw/gophper-wasm/php/p187.Fn14023
func Fn14023(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn14031 github.com/mpyw/gophper-wasm/php/p220.Fn14031
func Fn14031(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn14037 github.com/mpyw/gophper-wasm/php/p265.Fn14037
func Fn14037(*base.Module,int32,int32,int32)int32
//go:linkname Fn14042 github.com/mpyw/gophper-wasm/php/p200.Fn14042
func Fn14042(*base.Module,int32)int32
//go:linkname Fn14064 github.com/mpyw/gophper-wasm/php/p111.Fn14064
func Fn14064(*base.Module,int32,int32,int32)int32
//go:linkname Fn14085 github.com/mpyw/gophper-wasm/php/p267.Fn14085
func Fn14085(*base.Module)int32
//go:linkname Fn14086 github.com/mpyw/gophper-wasm/php/p267.Fn14086
func Fn14086(*base.Module)int32
//go:linkname Fn14117 github.com/mpyw/gophper-wasm/php/p150.Fn14117
func Fn14117(*base.Module)int32
//go:linkname Fn14149 github.com/mpyw/gophper-wasm/php/p271.Fn14149
func Fn14149(*base.Module,int32)
//go:linkname Fn14151 github.com/mpyw/gophper-wasm/php/p273.Fn14151
func Fn14151(*base.Module)
//go:linkname Fn14153 github.com/mpyw/gophper-wasm/php/p267.Fn14153
func Fn14153(*base.Module,int32,int32)
//go:linkname Fn14159 github.com/mpyw/gophper-wasm/php/p257.Fn14159
func Fn14159(*base.Module,int32,int32,int32)
//go:linkname Fn14183 github.com/mpyw/gophper-wasm/php/p206.Fn14183
func Fn14183(*base.Module,int32,int64,int32)
//go:linkname Fn14184 github.com/mpyw/gophper-wasm/php/p273.Fn14184
func Fn14184(*base.Module,int32,int64)
//go:linkname Fn14191 github.com/mpyw/gophper-wasm/php/p119.Fn14191
func Fn14191(*base.Module,int32,int32,int32,int32)
//go:linkname Fn14317 github.com/mpyw/gophper-wasm/php/p265.Fn14317
func Fn14317(*base.Module,int32,int64)
//go:linkname Fn14333 github.com/mpyw/gophper-wasm/php/p191.Fn14333
func Fn14333(*base.Module,int32)int64
//go:linkname Fn14334 github.com/mpyw/gophper-wasm/php/p254.Fn14334
func Fn14334(*base.Module,int32,int32)
//go:linkname Fn14453 github.com/mpyw/gophper-wasm/php/p266.Fn14453
func Fn14453(*base.Module,int32,int32)int32
//go:linkname Fn14611 github.com/mpyw/gophper-wasm/php/p271.Fn14611
func Fn14611(*base.Module,int32,int32,int32,int32)
//go:linkname Fn14636 github.com/mpyw/gophper-wasm/php/p236.Fn14636
func Fn14636(*base.Module,int32,int32,int32)
//go:linkname Fn14657 github.com/mpyw/gophper-wasm/php/p233.Fn14657
func Fn14657(*base.Module,int32,int32)int32
//go:linkname Fn14658 github.com/mpyw/gophper-wasm/php/p231.Fn14658
func Fn14658(*base.Module,int32,int32,int32)
//go:linkname Fn14711 github.com/mpyw/gophper-wasm/php/p108.Fn14711
func Fn14711(*base.Module,int32)int32
//go:linkname Fn14716 github.com/mpyw/gophper-wasm/php/p231.Fn14716
func Fn14716(*base.Module,int32,int32)
//go:linkname Fn15070 github.com/mpyw/gophper-wasm/php/p256.Fn15070
func Fn15070(*base.Module,int32)int32
//go:linkname Fn15072 github.com/mpyw/gophper-wasm/php/p265.Fn15072
func Fn15072(*base.Module,int32)int32
//go:linkname Fn15073 github.com/mpyw/gophper-wasm/php/p266.Fn15073
func Fn15073(*base.Module,int32)
//go:linkname Fn15147 github.com/mpyw/gophper-wasm/php/p200.Fn15147
func Fn15147(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn15163 github.com/mpyw/gophper-wasm/php/p201.Fn15163
func Fn15163(*base.Module,int32)int32
//go:linkname Fn15169 github.com/mpyw/gophper-wasm/php/p222.Fn15169
func Fn15169(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn15170 github.com/mpyw/gophper-wasm/php/p233.Fn15170
func Fn15170(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn15172 github.com/mpyw/gophper-wasm/php/p271.Fn15172
func Fn15172(*base.Module,int32,int32,int32)int32
//go:linkname Fn15199 github.com/mpyw/gophper-wasm/php/p177.Fn15199
func Fn15199(*base.Module,int32)int32
//go:linkname Fn15275 github.com/mpyw/gophper-wasm/php/p269.Fn15275
func Fn15275(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn15278 github.com/mpyw/gophper-wasm/php/p255.Fn15278
func Fn15278(*base.Module,int32,int32,int32)
//go:linkname Fn15280 github.com/mpyw/gophper-wasm/php/p238.Fn15280
func Fn15280(*base.Module,int32)int32
//go:linkname Fn15283 github.com/mpyw/gophper-wasm/php/p201.Fn15283
func Fn15283(*base.Module,int32)
//go:linkname Fn15295 github.com/mpyw/gophper-wasm/php/p16.Fn15295
func Fn15295(*base.Module,int32,int32,int32)int32
//go:linkname Fn15299 github.com/mpyw/gophper-wasm/php/p222.Fn15299
func Fn15299(*base.Module,int32,int32)int32
//go:linkname Fn15304 github.com/mpyw/gophper-wasm/php/p165.Fn15304
func Fn15304(*base.Module,int32)
//go:linkname Fn15361 github.com/mpyw/gophper-wasm/php/p205.Fn15361
func Fn15361(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn15366 github.com/mpyw/gophper-wasm/php/p98.Fn15366
func Fn15366(*base.Module,int32)
//go:linkname Fn15369 github.com/mpyw/gophper-wasm/php/p249.Fn15369
func Fn15369(*base.Module,int32,int32)
//go:linkname Fn15476 github.com/mpyw/gophper-wasm/php/p260.Fn15476
func Fn15476(*base.Module,int32)
//go:linkname Fn15550 github.com/mpyw/gophper-wasm/php/p246.Fn15550
func Fn15550(*base.Module,int32)int32
//go:linkname Fn15578 github.com/mpyw/gophper-wasm/php/p261.Fn15578
func Fn15578(*base.Module,int32)int32
//go:linkname Fn15592 github.com/mpyw/gophper-wasm/php/p236.Fn15592
func Fn15592(*base.Module,int32,int32)int32
//go:linkname Fn15635 github.com/mpyw/gophper-wasm/php/p246.Fn15635
func Fn15635(*base.Module,int32,int32)int32
//go:linkname Fn15695 github.com/mpyw/gophper-wasm/php/p201.Fn15695
func Fn15695(*base.Module,int32)int32
//go:linkname Fn15894 github.com/mpyw/gophper-wasm/php/p188.Fn15894
func Fn15894(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn15902 github.com/mpyw/gophper-wasm/php/p118.Fn15902
func Fn15902(*base.Module,int32,int32,int32)int32
//go:linkname Fn15903 github.com/mpyw/gophper-wasm/php/p164.Fn15903
func Fn15903(*base.Module,int32,int32,int32)
//go:linkname Fn15932 github.com/mpyw/gophper-wasm/php/p239.Fn15932
func Fn15932(*base.Module,int32,int32,int32)int32
//go:linkname Fn16171 github.com/mpyw/gophper-wasm/php/p247.Fn16171
func Fn16171(*base.Module,int32,int32,int32)int32
//go:linkname Fn16179 github.com/mpyw/gophper-wasm/php/p265.Fn16179
func Fn16179(*base.Module,int32)int32
//go:linkname Fn16398 github.com/mpyw/gophper-wasm/php/p79.Fn16398
func Fn16398(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn16699 github.com/mpyw/gophper-wasm/php/p270.Fn16699
func Fn16699(*base.Module,int32,int32,int32)
//go:linkname Fn16899 github.com/mpyw/gophper-wasm/php/p256.Fn16899
func Fn16899(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn16974 github.com/mpyw/gophper-wasm/php/p202.Fn16974
func Fn16974(*base.Module,int32,int32)int32
//go:linkname Fn16989 github.com/mpyw/gophper-wasm/php/p248.Fn16989
func Fn16989(*base.Module,int32,int32,int32)int32
//go:linkname Fn17014 github.com/mpyw/gophper-wasm/php/p259.Fn17014
func Fn17014(*base.Module,int32)
//go:linkname Fn17025 github.com/mpyw/gophper-wasm/php/p152.Fn17025
func Fn17025(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn17049 github.com/mpyw/gophper-wasm/php/p250.Fn17049
func Fn17049(*base.Module,int32,int32,int32)int32
//go:linkname Fn17052 github.com/mpyw/gophper-wasm/php/p267.Fn17052
func Fn17052(*base.Module,int32)
//go:linkname Fn17054 github.com/mpyw/gophper-wasm/php/p271.Fn17054
func Fn17054(*base.Module,int32)int32
//go:linkname Fn17060 github.com/mpyw/gophper-wasm/php/p245.Fn17060
func Fn17060(*base.Module,int32,int32,int32)int32
//go:linkname Fn17094 github.com/mpyw/gophper-wasm/php/p271.Fn17094
func Fn17094(*base.Module,int32,int32)
//go:linkname Fn17097 github.com/mpyw/gophper-wasm/php/p226.Fn17097
func Fn17097(*base.Module,int32,int32,int32)
//go:linkname Fn17099 github.com/mpyw/gophper-wasm/php/p268.Fn17099
func Fn17099(*base.Module,int32)int32
//go:linkname Fn17198 github.com/mpyw/gophper-wasm/php/p246.Fn17198
func Fn17198(*base.Module,int32)int32
//go:linkname Fn17205 github.com/mpyw/gophper-wasm/php/p233.Fn17205
func Fn17205(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn17213 github.com/mpyw/gophper-wasm/php/p204.Fn17213
func Fn17213(*base.Module,int32,int32)int32
//go:linkname Fn17222 github.com/mpyw/gophper-wasm/php/p261.Fn17222
func Fn17222(*base.Module,int32,int32)int32
//go:linkname Fn17237 github.com/mpyw/gophper-wasm/php/p270.Fn17237
func Fn17237(*base.Module,int32,int32,int32)int32
//go:linkname Fn17258 github.com/mpyw/gophper-wasm/php/p254.Fn17258
func Fn17258(*base.Module,int32,int32)int32
//go:linkname Fn17281 github.com/mpyw/gophper-wasm/php/p269.Fn17281
func Fn17281(*base.Module,int32)int32
//go:linkname Fn17285 github.com/mpyw/gophper-wasm/php/p220.Fn17285
func Fn17285(*base.Module,int32)
//go:linkname Fn17286 github.com/mpyw/gophper-wasm/php/p240.Fn17286
func Fn17286(*base.Module,int32)
//go:linkname Fn17288 github.com/mpyw/gophper-wasm/php/p171.Fn17288
func Fn17288(*base.Module,int32)int32
//go:linkname Fn17312 github.com/mpyw/gophper-wasm/php/p261.Fn17312
func Fn17312(*base.Module,int32,int32)int32
//go:linkname Fn17313 github.com/mpyw/gophper-wasm/php/p272.Fn17313
func Fn17313(*base.Module,int32,int32)int32
//go:linkname Fn17316 github.com/mpyw/gophper-wasm/php/p268.Fn17316
func Fn17316(*base.Module,int32,int32)int32
//go:linkname Fn17381 github.com/mpyw/gophper-wasm/php/p272.Fn17381
func Fn17381(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn17398 github.com/mpyw/gophper-wasm/php/p194.Fn17398
func Fn17398(*base.Module,int32,int32)int32
//go:linkname Fn17632 github.com/mpyw/gophper-wasm/php/p256.Fn17632
func Fn17632(*base.Module,int32,int32,int32)int32
//go:linkname Fn17752 github.com/mpyw/gophper-wasm/php/p243.Fn17752
func Fn17752(*base.Module,int32,int32)int32
//go:linkname Fn17774 github.com/mpyw/gophper-wasm/php/p247.Fn17774
func Fn17774(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn17776 github.com/mpyw/gophper-wasm/php/p243.Fn17776
func Fn17776(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn17777 github.com/mpyw/gophper-wasm/php/p252.Fn17777
func Fn17777(*base.Module,int32,int32)int32
//go:linkname Fn17917 github.com/mpyw/gophper-wasm/php/p272.Fn17917
func Fn17917(*base.Module)int32
//go:linkname Fn17928 github.com/mpyw/gophper-wasm/php/p74.Fn17928
func Fn17928(*base.Module)
//go:linkname Fn17929 github.com/mpyw/gophper-wasm/php/p74.Fn17929
func Fn17929(*base.Module,int32,int32,int32)
//go:linkname Fn17930 github.com/mpyw/gophper-wasm/php/p74.Fn17930
func Fn17930(*base.Module,int32,int32,int32,int32)
//go:linkname Fn17982 github.com/mpyw/gophper-wasm/php/p269.Fn17982
func Fn17982(*base.Module,int32)int32
//go:linkname Fn17984 github.com/mpyw/gophper-wasm/php/p272.Fn17984
func Fn17984(*base.Module)int32
//go:linkname Fn17985 github.com/mpyw/gophper-wasm/php/p268.Fn17985
func Fn17985(*base.Module,int32)
//go:linkname Fn17987 github.com/mpyw/gophper-wasm/php/p185.Fn17987
func Fn17987(*base.Module,int32,int32,int32)int32
//go:linkname Fn17991 github.com/mpyw/gophper-wasm/php/p273.Fn17991
func Fn17991(*base.Module,int32,int32)int32
//go:linkname Fn17992 github.com/mpyw/gophper-wasm/php/p155.Fn17992
func Fn17992(*base.Module,int32,int32,int32)int32
//go:linkname Fn17999 github.com/mpyw/gophper-wasm/php/p171.Fn17999
func Fn17999(*base.Module,int32,int32)int32
//go:linkname Fn18072 github.com/mpyw/gophper-wasm/php/p267.Fn18072
func Fn18072(*base.Module,int32,int32)int32
//go:linkname Fn18079 github.com/mpyw/gophper-wasm/php/p271.Fn18079
func Fn18079(*base.Module,int32)int32
//go:linkname Fn18126 github.com/mpyw/gophper-wasm/php/p272.Fn18126
func Fn18126(*base.Module,int32)int32
//go:linkname Fn18433 github.com/mpyw/gophper-wasm/php/p267.Fn18433
func Fn18433(*base.Module,int32)
//go:linkname Fn18462 github.com/mpyw/gophper-wasm/php/p263.Fn18462
func Fn18462(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn18495 github.com/mpyw/gophper-wasm/php/p92.Fn18495
func Fn18495(*base.Module,int32,int32,int32)int32
//go:linkname Fn18496 github.com/mpyw/gophper-wasm/php/p241.Fn18496
func Fn18496(*base.Module,int32,int32)int32
//go:linkname Fn18570 github.com/mpyw/gophper-wasm/php/p265.Fn18570
func Fn18570(*base.Module,int32)
//go:linkname Fn18585 github.com/mpyw/gophper-wasm/php/p273.Fn18585
func Fn18585(*base.Module,int32)int32
//go:linkname Fn18732 github.com/mpyw/gophper-wasm/php/p263.Fn18732
func Fn18732(*base.Module,int32)int32
//go:linkname Fn18739 github.com/mpyw/gophper-wasm/php/p229.Fn18739
func Fn18739(*base.Module,int32,int32)int32
//go:linkname Fn18763 github.com/mpyw/gophper-wasm/php/p238.Fn18763
func Fn18763(*base.Module,int32,int32)int32
//go:linkname Fn18764 github.com/mpyw/gophper-wasm/php/p159.Fn18764
func Fn18764(*base.Module,int32)int32
//go:linkname Fn18769 github.com/mpyw/gophper-wasm/php/p239.Fn18769
func Fn18769(*base.Module,int32,int32,int32)int32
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
//go:linkname Fn18832 github.com/mpyw/gophper-wasm/php/p270.Fn18832
func Fn18832(*base.Module,int32,int32)
//go:linkname Fn18843 github.com/mpyw/gophper-wasm/php/p269.Fn18843
func Fn18843(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn18859 github.com/mpyw/gophper-wasm/php/p252.Fn18859
func Fn18859(*base.Module,int32,int32)int32
//go:linkname Fn18860 github.com/mpyw/gophper-wasm/php/p271.Fn18860
func Fn18860(*base.Module,int32)int32
//go:linkname Fn18870 github.com/mpyw/gophper-wasm/php/p228.Fn18870
func Fn18870(*base.Module,int32,int64,int32)int32
//go:linkname Fn18872 github.com/mpyw/gophper-wasm/php/p262.Fn18872
func Fn18872(*base.Module,int32,int32,int32)int32
//go:linkname Fn18873 github.com/mpyw/gophper-wasm/php/p235.Fn18873
func Fn18873(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn18877 github.com/mpyw/gophper-wasm/php/p268.Fn18877
func Fn18877(*base.Module)int32
//go:linkname Fn18878 github.com/mpyw/gophper-wasm/php/p266.Fn18878
func Fn18878(*base.Module,int32)
//go:linkname Fn18887 github.com/mpyw/gophper-wasm/php/p176.Fn18887
func Fn18887(*base.Module,int32)int32
//go:linkname Fn18890 github.com/mpyw/gophper-wasm/php/p270.Fn18890
func Fn18890(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn18895 github.com/mpyw/gophper-wasm/php/p193.Fn18895
func Fn18895(*base.Module,int32,int32)int32
//go:linkname Fn18897 github.com/mpyw/gophper-wasm/php/p218.Fn18897
func Fn18897(*base.Module,int32,int32)int32
//go:linkname Fn18902 github.com/mpyw/gophper-wasm/php/p211.Fn18902
func Fn18902(*base.Module,int32,int32)int32
//go:linkname Fn18922 github.com/mpyw/gophper-wasm/php/p272.Fn18922
func Fn18922(*base.Module,int32,int32,int32)int32
//go:linkname Fn18936 github.com/mpyw/gophper-wasm/php/p261.Fn18936
func Fn18936(*base.Module,int32)
//go:linkname Fn19059 github.com/mpyw/gophper-wasm/php/p241.Fn19059
func Fn19059(*base.Module,int32,int32)int32
//go:linkname Fn19064 github.com/mpyw/gophper-wasm/php/p158.Fn19064
func Fn19064(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn19065 github.com/mpyw/gophper-wasm/php/p239.Fn19065
func Fn19065(*base.Module,int32)int32
//go:linkname Fn19072 github.com/mpyw/gophper-wasm/php/p243.Fn19072
func Fn19072(*base.Module,int32)int32
//go:linkname Fn19137 github.com/mpyw/gophper-wasm/php/p272.Fn19137
func Fn19137(*base.Module,int32,int32,int32)int32
//go:linkname Fn19229 github.com/mpyw/gophper-wasm/php/p188.Fn19229
func Fn19229(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn19278 github.com/mpyw/gophper-wasm/php/p243.Fn19278
func Fn19278(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn19348 github.com/mpyw/gophper-wasm/php/p234.Fn19348
func Fn19348(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn19349 github.com/mpyw/gophper-wasm/php/p242.Fn19349
func Fn19349(*base.Module,int32,int32,int32)int32
//go:linkname Fn19391 github.com/mpyw/gophper-wasm/php/p269.Fn19391
func Fn19391(*base.Module,int32,int32)int32
//go:linkname Fn19434 github.com/mpyw/gophper-wasm/php/p273.Fn19434
func Fn19434(*base.Module,int32)int32
//go:linkname Fn19435 github.com/mpyw/gophper-wasm/php/p271.Fn19435
func Fn19435(*base.Module)int32
//go:linkname Fn19439 github.com/mpyw/gophper-wasm/php/p271.Fn19439
func Fn19439(*base.Module,int32)
//go:linkname Fn19446 github.com/mpyw/gophper-wasm/php/p273.Fn19446
func Fn19446(*base.Module,int32,int32)int32
//go:linkname Fn19448 github.com/mpyw/gophper-wasm/php/p74.Fn19448
func Fn19448(*base.Module,int32,int32)int32
//go:linkname Fn19454 github.com/mpyw/gophper-wasm/php/p252.Fn19454
func Fn19454(*base.Module,int32,int32,int32)int32
//go:linkname Fn19455 github.com/mpyw/gophper-wasm/php/p268.Fn19455
func Fn19455(*base.Module,int32)
//go:linkname Fn19803 github.com/mpyw/gophper-wasm/php/p252.Fn19803
func Fn19803(*base.Module,int32,int32,int32)int32
//go:linkname Fn19881 github.com/mpyw/gophper-wasm/php/p237.Fn19881
func Fn19881(*base.Module,int32,int32,int32)int32
//go:linkname Fn19949 github.com/mpyw/gophper-wasm/php/p237.Fn19949
func Fn19949(*base.Module,int32,int32,int32)int32
//go:linkname Fn19950 github.com/mpyw/gophper-wasm/php/p240.Fn19950
func Fn19950(*base.Module,int32,int32,int32)int32
//go:linkname Fn19978 github.com/mpyw/gophper-wasm/php/p272.Fn19978
func Fn19978(*base.Module,int32)
//go:linkname Fn20072 github.com/mpyw/gophper-wasm/php/p157.Fn20072
func Fn20072(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn20556 github.com/mpyw/gophper-wasm/php/p183.Fn20556
func Fn20556(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn20679 github.com/mpyw/gophper-wasm/php/p81.Fn20679
func Fn20679(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn21771 github.com/mpyw/gophper-wasm/php/p145.Fn21771
func Fn21771(*base.Module,int32,int32)int32
//go:linkname Fn21866 github.com/mpyw/gophper-wasm/php/p264.Fn21866
func Fn21866(*base.Module,int32)
//go:linkname Fn22435 github.com/mpyw/gophper-wasm/php/p182.Fn22435
func Fn22435(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn22457 github.com/mpyw/gophper-wasm/php/p202.Fn22457
func Fn22457(*base.Module,int32,int32,int32)int32
//go:linkname Fn22675 github.com/mpyw/gophper-wasm/php/p171.Fn22675
func Fn22675(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn22852 github.com/mpyw/gophper-wasm/php/p261.Fn22852
func Fn22852(*base.Module,int32,int32)
//go:linkname Fn22853 github.com/mpyw/gophper-wasm/php/p61.Fn22853
func Fn22853(*base.Module,int32,int32)
//go:linkname Fn22857 github.com/mpyw/gophper-wasm/php/p25.Fn22857
func Fn22857(*base.Module)int32
//go:linkname Fn22860 github.com/mpyw/gophper-wasm/php/p261.Fn22860
func Fn22860(*base.Module,int32)
//go:linkname Fn22862 github.com/mpyw/gophper-wasm/php/p25.Fn22862
func Fn22862(*base.Module,int32,int32,int32)
//go:linkname Fn22866 github.com/mpyw/gophper-wasm/php/p25.Fn22866
func Fn22866(*base.Module,int32,int32)int32
//go:linkname Fn22872 github.com/mpyw/gophper-wasm/php/p25.Fn22872
func Fn22872(*base.Module,int32,int64)int32
//go:linkname Fn22875 github.com/mpyw/gophper-wasm/php/p25.Fn22875
func Fn22875(*base.Module,int32)int32
//go:linkname Fn22904 github.com/mpyw/gophper-wasm/php/p129.Fn22904
func Fn22904(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn22907 github.com/mpyw/gophper-wasm/php/p252.Fn22907
func Fn22907(*base.Module,int32)int32
//go:linkname Fn22912 github.com/mpyw/gophper-wasm/php/p260.Fn22912
func Fn22912(*base.Module,int32,int32)int32
//go:linkname Fn22913 github.com/mpyw/gophper-wasm/php/p25.Fn22913
func Fn22913(*base.Module,int32,int32,int32)
//go:linkname Fn22921 github.com/mpyw/gophper-wasm/php/p259.Fn22921
func Fn22921(*base.Module,int32,int32)
//go:linkname Fn22924 github.com/mpyw/gophper-wasm/php/p222.Fn22924
func Fn22924(*base.Module,int32)int32
//go:linkname Fn22959 github.com/mpyw/gophper-wasm/php/p127.Fn22959
func Fn22959(*base.Module,int32,int32,int32)int32
//go:linkname Fn22964 github.com/mpyw/gophper-wasm/php/p254.Fn22964
func Fn22964(*base.Module,int32,int32,int32)int32
//go:linkname Fn22966 github.com/mpyw/gophper-wasm/php/p247.Fn22966
func Fn22966(*base.Module,int32)
//go:linkname Fn23061 github.com/mpyw/gophper-wasm/php/p61.Fn23061
func Fn23061(*base.Module,int32,int32)
//go:linkname Fn23062 github.com/mpyw/gophper-wasm/php/p239.Fn23062
func Fn23062(*base.Module,int32)int32
//go:linkname Fn23172 github.com/mpyw/gophper-wasm/php/p115.Fn23172
func Fn23172(*base.Module,int32,int32)int32
//go:linkname Fn23174 github.com/mpyw/gophper-wasm/php/p168.Fn23174
func Fn23174(*base.Module,int32)
//go:linkname Fn23274 github.com/mpyw/gophper-wasm/php/p176.Fn23274
func Fn23274(*base.Module,int32)int32
//go:linkname Fn23290 github.com/mpyw/gophper-wasm/php/p222.Fn23290
func Fn23290(*base.Module,int32,int32)int32
//go:linkname Fn23292 github.com/mpyw/gophper-wasm/php/p169.Fn23292
func Fn23292(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn23452 github.com/mpyw/gophper-wasm/php/p231.Fn23452
func Fn23452(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn23459 github.com/mpyw/gophper-wasm/php/p209.Fn23459
func Fn23459(*base.Module,int32,int32)
//go:linkname Fn23462 github.com/mpyw/gophper-wasm/php/p132.Fn23462
func Fn23462(*base.Module,int32,int32)int32
//go:linkname Fn23480 github.com/mpyw/gophper-wasm/php/p241.Fn23480
func Fn23480(*base.Module,int32,int32,int32)
//go:linkname Fn23499 github.com/mpyw/gophper-wasm/php/p81.Fn23499
func Fn23499(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn23647 github.com/mpyw/gophper-wasm/php/p191.Fn23647
func Fn23647(*base.Module,int32,int32,int32)int32
//go:linkname Fn24226 github.com/mpyw/gophper-wasm/php/p191.Fn24226
func Fn24226(*base.Module,int32)
//go:linkname Fn24282 github.com/mpyw/gophper-wasm/php/p221.Fn24282
func Fn24282(*base.Module,int32)int32
//go:linkname Fn24486 github.com/mpyw/gophper-wasm/php/p257.Fn24486
func Fn24486(*base.Module,int32,int32,int32)
//go:linkname Fn24491 github.com/mpyw/gophper-wasm/php/p260.Fn24491
func Fn24491(*base.Module,int32,int32,int32,int32)
//go:linkname Fn24507 github.com/mpyw/gophper-wasm/php/p220.Fn24507
func Fn24507(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn24719 github.com/mpyw/gophper-wasm/php/p262.Fn24719
func Fn24719(*base.Module,int32)
//go:linkname Fn24989 github.com/mpyw/gophper-wasm/php/p273.Fn24989
func Fn24989(*base.Module,int32)
//go:linkname Fn25192 github.com/mpyw/gophper-wasm/php/p272.Fn25192
func Fn25192(*base.Module,int32,int32)int32
//go:linkname Fn25246 github.com/mpyw/gophper-wasm/php/p155.Fn25246
func Fn25246(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn25425 github.com/mpyw/gophper-wasm/php/p265.Fn25425
func Fn25425(*base.Module,int32)
//go:linkname Fn25447 github.com/mpyw/gophper-wasm/php/p273.Fn25447
func Fn25447(*base.Module,int32,int32)
//go:linkname Fn25449 github.com/mpyw/gophper-wasm/php/p273.Fn25449
func Fn25449(*base.Module,int32,int32)
//go:linkname Fn25450 github.com/mpyw/gophper-wasm/php/p273.Fn25450
func Fn25450(*base.Module,int32,int32)
//go:linkname Fn25453 github.com/mpyw/gophper-wasm/php/p272.Fn25453
func Fn25453(*base.Module,int32,int32)
//go:linkname Fn25454 github.com/mpyw/gophper-wasm/php/p272.Fn25454
func Fn25454(*base.Module,int32,int32)
//go:linkname Fn25485 github.com/mpyw/gophper-wasm/php/p208.Fn25485
func Fn25485(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn25566 github.com/mpyw/gophper-wasm/php/p270.Fn25566
func Fn25566(*base.Module,int32,int32)
//go:linkname Fn25601 github.com/mpyw/gophper-wasm/php/p210.Fn25601
func Fn25601(*base.Module,int32,int32,int32)int32
//go:linkname Fn25605 github.com/mpyw/gophper-wasm/php/p249.Fn25605
func Fn25605(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn25607 github.com/mpyw/gophper-wasm/php/p272.Fn25607
func Fn25607(*base.Module,int32,int32,int32)int32
//go:linkname Fn25608 github.com/mpyw/gophper-wasm/php/p272.Fn25608
func Fn25608(*base.Module,int32,int32)int32
//go:linkname Fn25609 github.com/mpyw/gophper-wasm/php/p273.Fn25609
func Fn25609(*base.Module,int32)
//go:linkname Fn25617 github.com/mpyw/gophper-wasm/php/p114.Fn25617
func Fn25617(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn25714 github.com/mpyw/gophper-wasm/php/p259.Fn25714
func Fn25714(*base.Module,int32,int32,int32)int32
//go:linkname Fn25744 github.com/mpyw/gophper-wasm/php/p23.Fn25744
func Fn25744(*base.Module,int32,int64)int32
//go:linkname Fn25806 github.com/mpyw/gophper-wasm/php/p255.Fn25806
func Fn25806(*base.Module,int32,int32)
//go:linkname Fn25809 github.com/mpyw/gophper-wasm/php/p269.Fn25809
func Fn25809(*base.Module,int32)
//go:linkname Fn25812 github.com/mpyw/gophper-wasm/php/p270.Fn25812
func Fn25812(*base.Module,int32,int32)
//go:linkname Fn26096 github.com/mpyw/gophper-wasm/php/p271.Fn26096
func Fn26096(*base.Module,int32,int32,int32)
//go:linkname Fn26111 github.com/mpyw/gophper-wasm/php/p267.Fn26111
func Fn26111(*base.Module,int32,int32)int32
//go:linkname Fn26132 github.com/mpyw/gophper-wasm/php/p224.Fn26132
func Fn26132(*base.Module,int32,int32)
//go:linkname Fn26837 github.com/mpyw/gophper-wasm/php/p264.Fn26837
func Fn26837(*base.Module,int32,int32)int32
//go:linkname Fn27471 github.com/mpyw/gophper-wasm/php/p270.Fn27471
func Fn27471(*base.Module,int32,int32)
//go:linkname Fn29617 github.com/mpyw/gophper-wasm/php/p269.Fn29617
func Fn29617(*base.Module,int32,int32)int32
//go:linkname Fn30367 github.com/mpyw/gophper-wasm/php/p228.Fn30367
func Fn30367(*base.Module,int32,int32)
//go:linkname Fn30368 github.com/mpyw/gophper-wasm/php/p220.Fn30368
func Fn30368(*base.Module,int32,int32,int32)
//go:linkname Fn30757 github.com/mpyw/gophper-wasm/php/p223.Fn30757
func Fn30757(*base.Module,int32)
//go:linkname Fn31597 github.com/mpyw/gophper-wasm/php/p265.Fn31597
func Fn31597(*base.Module,int32)
//go:linkname Fn31610 github.com/mpyw/gophper-wasm/php/p267.Fn31610
func Fn31610(*base.Module,int32,int32)int32
//go:linkname Fn31666 github.com/mpyw/gophper-wasm/php/p240.Fn31666
func Fn31666(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn31667 github.com/mpyw/gophper-wasm/php/p265.Fn31667
func Fn31667(*base.Module,int32)int32
//go:linkname Fn31681 github.com/mpyw/gophper-wasm/php/p258.Fn31681
func Fn31681(*base.Module,int32,int32)float64
//go:linkname Fn31686 github.com/mpyw/gophper-wasm/php/p244.Fn31686
func Fn31686(*base.Module,int32,int32,int32)int32
//go:linkname Fn31703 github.com/mpyw/gophper-wasm/php/p119.Fn31703
func Fn31703(*base.Module,int32,int32,int32,int32)
//go:linkname Fn31763 github.com/mpyw/gophper-wasm/php/p271.Fn31763
func Fn31763(*base.Module,int32,int32,int32)int32
//go:linkname Fn31908 github.com/mpyw/gophper-wasm/php/p20.Fn31908
func Fn31908(*base.Module,int32,int32)
//go:linkname Fn32064 github.com/mpyw/gophper-wasm/php/p264.Fn32064
func Fn32064(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn32112 github.com/mpyw/gophper-wasm/php/p266.Fn32112
func Fn32112(*base.Module,int32,int32,int32)int32
//go:linkname Fn32139 github.com/mpyw/gophper-wasm/php/p271.Fn32139
func Fn32139(*base.Module,int32,int32)int32
//go:linkname Fn32140 github.com/mpyw/gophper-wasm/php/p271.Fn32140
func Fn32140(*base.Module,int64,int64)int64
//go:linkname Fn32142 github.com/mpyw/gophper-wasm/php/p271.Fn32142
func Fn32142(*base.Module,float64,int32,int32)float64
//go:linkname Fn32293 github.com/mpyw/gophper-wasm/php/p270.Fn32293
func Fn32293(*base.Module,int32,int32)
//go:linkname Fn32294 github.com/mpyw/gophper-wasm/php/p237.Fn32294
func Fn32294(*base.Module,int32,int32)
//go:linkname Fn32446 github.com/mpyw/gophper-wasm/php/p217.Fn32446
func Fn32446(*base.Module,int32)int32
//go:linkname Fn32458 github.com/mpyw/gophper-wasm/php/p142.Fn32458
func Fn32458(*base.Module,int32,int32)
//go:linkname Fn32463 github.com/mpyw/gophper-wasm/php/p220.Fn32463
func Fn32463(*base.Module,int32,int32,int32)int32
//go:linkname Fn32485 github.com/mpyw/gophper-wasm/php/p245.Fn32485
func Fn32485(*base.Module,int32)int32
//go:linkname Fn32605 github.com/mpyw/gophper-wasm/php/p271.Fn32605
func Fn32605(*base.Module,int32,int32)
//go:linkname Fn32722 github.com/mpyw/gophper-wasm/php/p271.Fn32722
func Fn32722(*base.Module,int32,int32)
//go:linkname Fn32948 github.com/mpyw/gophper-wasm/php/p254.Fn32948
func Fn32948(*base.Module)int32
//go:linkname Fn32967 github.com/mpyw/gophper-wasm/php/p226.Fn32967
func Fn32967(*base.Module,int32,int64)int32
//go:linkname Fn32968 github.com/mpyw/gophper-wasm/php/p185.Fn32968
func Fn32968(*base.Module,int32,float64)int32
//go:linkname Fn33573 github.com/mpyw/gophper-wasm/php/p248.Fn33573
func Fn33573(*base.Module,int32)int32
//go:linkname Fn33585 github.com/mpyw/gophper-wasm/php/p261.Fn33585
func Fn33585(*base.Module,int32,int32)int32
//go:linkname Fn33742 github.com/mpyw/gophper-wasm/php/p272.Fn33742
func Fn33742(*base.Module,int32)
//go:linkname Fn34270 github.com/mpyw/gophper-wasm/php/p223.Fn34270
func Fn34270(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn34277 github.com/mpyw/gophper-wasm/php/p263.Fn34277
func Fn34277(*base.Module,int32,int32,int32,int32)
//go:linkname Fn34278 github.com/mpyw/gophper-wasm/php/p208.Fn34278
func Fn34278(*base.Module,int32)int32
//go:linkname Fn34280 github.com/mpyw/gophper-wasm/php/p266.Fn34280
func Fn34280(*base.Module,int32)
//go:linkname Fn34397 github.com/mpyw/gophper-wasm/php/p272.Fn34397
func Fn34397(*base.Module,int32)int32
//go:linkname Fn34401 github.com/mpyw/gophper-wasm/php/p6.Fn34401
func Fn34401(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn34403 github.com/mpyw/gophper-wasm/php/p254.Fn34403
func Fn34403(*base.Module,int32,int32)
//go:linkname Fn34455 github.com/mpyw/gophper-wasm/php/p6.Fn34455
func Fn34455(*base.Module,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn34495 github.com/mpyw/gophper-wasm/php/p242.Fn34495
func Fn34495(*base.Module,int32)int32
//go:linkname Fn34592 github.com/mpyw/gophper-wasm/php/p271.Fn34592
func Fn34592(*base.Module,float64)int32
//go:linkname Fn34827 github.com/mpyw/gophper-wasm/php/p272.Fn34827
func Fn34827(*base.Module,int32)int32
//go:linkname Fn34999 github.com/mpyw/gophper-wasm/php/p265.Fn34999
func Fn34999(*base.Module,int32,int32)
//go:linkname Fn35370 github.com/mpyw/gophper-wasm/php/p252.Fn35370
func Fn35370(*base.Module,int32)int32
//go:linkname Fn35371 github.com/mpyw/gophper-wasm/php/p270.Fn35371
func Fn35371(*base.Module,int32)
//go:linkname Fn35405 github.com/mpyw/gophper-wasm/php/p242.Fn35405
func Fn35405(*base.Module,int32,int32)int32
//go:linkname Fn35425 github.com/mpyw/gophper-wasm/php/p243.Fn35425
func Fn35425(*base.Module,int32,int32)int32
//go:linkname Fn35478 github.com/mpyw/gophper-wasm/php/p267.Fn35478
func Fn35478(*base.Module,int32,int32)
//go:linkname Fn35484 github.com/mpyw/gophper-wasm/php/p49.Fn35484
func Fn35484(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn35502 github.com/mpyw/gophper-wasm/php/p167.Fn35502
func Fn35502(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn35514 github.com/mpyw/gophper-wasm/php/p271.Fn35514
func Fn35514(*base.Module,int32,int32)int32
//go:linkname Fn35521 github.com/mpyw/gophper-wasm/php/p267.Fn35521
func Fn35521(*base.Module,int32)int32
//go:linkname Fn35527 github.com/mpyw/gophper-wasm/php/p268.Fn35527
func Fn35527(*base.Module,int32,int32)int32
//go:linkname Fn35533 github.com/mpyw/gophper-wasm/php/p238.Fn35533
func Fn35533(*base.Module,int32,int32,int32)int32
//go:linkname Fn35582 github.com/mpyw/gophper-wasm/php/p213.Fn35582
func Fn35582(*base.Module,int32,int32,int32,int32)
//go:linkname Fn35766 github.com/mpyw/gophper-wasm/php/p271.Fn35766
func Fn35766(*base.Module,int32)int32
//go:linkname Fn35789 github.com/mpyw/gophper-wasm/php/p248.Fn35789
func Fn35789(*base.Module,int32)int32
//go:linkname Fn35790 github.com/mpyw/gophper-wasm/php/p249.Fn35790
func Fn35790(*base.Module,int32)int32
//go:linkname Fn35800 github.com/mpyw/gophper-wasm/php/p217.Fn35800
func Fn35800(*base.Module,int32,int32,int32)int32
//go:linkname Fn35805 github.com/mpyw/gophper-wasm/php/p255.Fn35805
func Fn35805(*base.Module,int32,int32,int32)int32
//go:linkname Fn35958 github.com/mpyw/gophper-wasm/php/p263.Fn35958
func Fn35958(*base.Module,int32,int32)int32
//go:linkname Fn36628 github.com/mpyw/gophper-wasm/php/p245.Fn36628
func Fn36628(*base.Module,int32)
//go:linkname Fn36648 github.com/mpyw/gophper-wasm/php/p148.Fn36648
func Fn36648(*base.Module,int32)int32
//go:linkname Fn36651 github.com/mpyw/gophper-wasm/php/p248.Fn36651
func Fn36651(*base.Module,int32,int32)int32
//go:linkname Fn36713 github.com/mpyw/gophper-wasm/php/p265.Fn36713
func Fn36713(*base.Module,int32,int32,int32)
//go:linkname Fn36870 github.com/mpyw/gophper-wasm/php/p247.Fn36870
func Fn36870(*base.Module,int32,int32,int32)int32
//go:linkname Fn36871 github.com/mpyw/gophper-wasm/php/p76.Fn36871
func Fn36871(*base.Module,int32,int32,int32)int32
//go:linkname Fn36922 github.com/mpyw/gophper-wasm/php/p35.Fn36922
func Fn36922(*base.Module,int32)
//go:linkname Fn36923 github.com/mpyw/gophper-wasm/php/p245.Fn36923
func Fn36923(*base.Module,int32,int32,int32,int32)
//go:linkname Fn36924 github.com/mpyw/gophper-wasm/php/p272.Fn36924
func Fn36924(*base.Module,int32,int32,int32,int32)
//go:linkname Fn37099 github.com/mpyw/gophper-wasm/php/p235.Fn37099
func Fn37099(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn37439 github.com/mpyw/gophper-wasm/php/p272.Fn37439
func Fn37439(*base.Module,int32,int32,int32)int64
//go:linkname Fn37732 github.com/mpyw/gophper-wasm/php/p264.Fn37732
func Fn37732(*base.Module,int32)int32
//go:linkname Fn37745 github.com/mpyw/gophper-wasm/php/p272.Fn37745
func Fn37745(*base.Module,int32,int64,int32)int32
//go:linkname Fn37755 github.com/mpyw/gophper-wasm/php/p272.Fn37755
func Fn37755(*base.Module,int32,int32,int32)int32
//go:linkname Fn37763 github.com/mpyw/gophper-wasm/php/p272.Fn37763
func Fn37763(*base.Module)
//go:linkname Fn37790 github.com/mpyw/gophper-wasm/php/p269.Fn37790
func Fn37790(*base.Module,int32,int32,int32,int32)
//go:linkname Fn37813 github.com/mpyw/gophper-wasm/php/p202.Fn37813
func Fn37813(*base.Module,int64,int32)int32
//go:linkname Fn37816 github.com/mpyw/gophper-wasm/php/p269.Fn37816
func Fn37816(*base.Module,int32,int32,int32,int32)
//go:linkname Fn37818 github.com/mpyw/gophper-wasm/php/p203.Fn37818
func Fn37818(*base.Module,int32)int64
//go:linkname Fn37939 github.com/mpyw/gophper-wasm/php/p187.Fn37939
func Fn37939(*base.Module,int32,int32,int32)int32
//go:linkname Fn37958 github.com/mpyw/gophper-wasm/php/p270.Fn37958
func Fn37958(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn37982 github.com/mpyw/gophper-wasm/php/p223.Fn37982
func Fn37982(*base.Module,int32,int32,int32)int32
//go:linkname Fn37983 github.com/mpyw/gophper-wasm/php/p267.Fn37983
func Fn37983(*base.Module,int32,int32,int32)int32
//go:linkname Fn37986 github.com/mpyw/gophper-wasm/php/p261.Fn37986
func Fn37986(*base.Module,int32,int32)int32
//go:linkname Fn37989 github.com/mpyw/gophper-wasm/php/p225.Fn37989
func Fn37989(*base.Module,int32,int32)int32
//go:linkname Fn37990 github.com/mpyw/gophper-wasm/php/p265.Fn37990
func Fn37990(*base.Module,int32,int32)int32
//go:linkname Fn37997 github.com/mpyw/gophper-wasm/php/p172.Fn37997
func Fn37997(*base.Module,int32)int32
//go:linkname Fn38000 github.com/mpyw/gophper-wasm/php/p96.Fn38000
func Fn38000(*base.Module,int32,int32,int32)int32
//go:linkname Fn38022 github.com/mpyw/gophper-wasm/php/p67.Fn38022
func Fn38022(*base.Module,int32)int32
//go:linkname Fn38023 github.com/mpyw/gophper-wasm/php/p130.Fn38023
func Fn38023(*base.Module,int32)
//go:linkname Fn38025 github.com/mpyw/gophper-wasm/php/p155.Fn38025
func Fn38025(*base.Module,int32,int32)int32
