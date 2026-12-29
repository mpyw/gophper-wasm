//go:build !arm64 && !amd64

package p248
import(base"github.com/mpyw/gophper-wasm/php/base"
_"unsafe"
)
//go:linkname Fn132 github.com/mpyw/gophper-wasm/php/p253.Fn132
func Fn132(*base.Module,int32)int32
//go:linkname Fn195 github.com/mpyw/gophper-wasm/php/p251.Fn195
func Fn195(*base.Module,int32)
//go:linkname Fn361 github.com/mpyw/gophper-wasm/php/p267.Fn361
func Fn361(*base.Module,int32)
//go:linkname Fn371 github.com/mpyw/gophper-wasm/php/p268.Fn371
func Fn371(*base.Module,int32)int32
//go:linkname Fn387 github.com/mpyw/gophper-wasm/php/p130.Fn387
func Fn387(*base.Module,int32,int32)
//go:linkname Fn390 github.com/mpyw/gophper-wasm/php/p159.Fn390
func Fn390(*base.Module,int32)
//go:linkname Fn391 github.com/mpyw/gophper-wasm/php/p181.Fn391
func Fn391(*base.Module,int32,int64)
//go:linkname Fn444 github.com/mpyw/gophper-wasm/php/p265.Fn444
func Fn444(*base.Module,int32)int32
//go:linkname Fn446 github.com/mpyw/gophper-wasm/php/p271.Fn446
func Fn446(*base.Module,int32)int32
//go:linkname Fn448 github.com/mpyw/gophper-wasm/php/p258.Fn448
func Fn448(*base.Module,int32)
//go:linkname Fn450 github.com/mpyw/gophper-wasm/php/p226.Fn450
func Fn450(*base.Module,int32,int32,int32)int32
//go:linkname Fn458 github.com/mpyw/gophper-wasm/php/p138.Fn458
func Fn458(*base.Module,int32)int32
//go:linkname Fn577 github.com/mpyw/gophper-wasm/php/p129.Fn577
func Fn577(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn675 github.com/mpyw/gophper-wasm/php/p3.Fn675
func Fn675(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn691 github.com/mpyw/gophper-wasm/php/p95.Fn691
func Fn691(*base.Module,int32,int32)int32
//go:linkname Fn695 github.com/mpyw/gophper-wasm/php/p261.Fn695
func Fn695(*base.Module,int32,int32)int32
//go:linkname Fn696 github.com/mpyw/gophper-wasm/php/p271.Fn696
func Fn696(*base.Module,int32)
//go:linkname Fn922 github.com/mpyw/gophper-wasm/php/p270.Fn922
func Fn922(*base.Module,int32)
//go:linkname Fn1392 github.com/mpyw/gophper-wasm/php/p203.Fn1392
func Fn1392(*base.Module,int32,int32,int64)int32
//go:linkname Fn1735 github.com/mpyw/gophper-wasm/php/p187.Fn1735
func Fn1735(*base.Module,int32,int32,int32)
//go:linkname Fn1920 github.com/mpyw/gophper-wasm/php/p265.Fn1920
func Fn1920(*base.Module,int32,int32,int32)
//go:linkname Fn1922 github.com/mpyw/gophper-wasm/php/p238.Fn1922
func Fn1922(*base.Module,int32)
//go:linkname Fn1927 github.com/mpyw/gophper-wasm/php/p250.Fn1927
func Fn1927(*base.Module,int32,int64,int32)
//go:linkname Fn1929 github.com/mpyw/gophper-wasm/php/p257.Fn1929
func Fn1929(*base.Module,int32,int32)
//go:linkname Fn2210 github.com/mpyw/gophper-wasm/php/p238.Fn2210
func Fn2210(*base.Module,int32)int32
//go:linkname Fn2343 github.com/mpyw/gophper-wasm/php/p244.Fn2343
func Fn2343(*base.Module,int32,int64)
//go:linkname Fn2344 github.com/mpyw/gophper-wasm/php/p162.Fn2344
func Fn2344(*base.Module,int32,int32)int32
//go:linkname Fn2408 github.com/mpyw/gophper-wasm/php/p227.Fn2408
func Fn2408(*base.Module,int32)int32
//go:linkname Fn2582 github.com/mpyw/gophper-wasm/php/p151.Fn2582
func Fn2582(*base.Module,int32,int32,float32,float32)int32
//go:linkname Fn2686 github.com/mpyw/gophper-wasm/php/p268.Fn2686
func Fn2686(*base.Module,int32,int32)int32
//go:linkname Fn2721 github.com/mpyw/gophper-wasm/php/p106.Fn2721
func Fn2721(*base.Module,int32,int32,int32,int32)
//go:linkname Fn3064 github.com/mpyw/gophper-wasm/php/p201.Fn3064
func Fn3064(*base.Module,int32,int32,int32)int32
//go:linkname Fn3090 github.com/mpyw/gophper-wasm/php/p250.Fn3090
func Fn3090(*base.Module,int32,int32,int32)int32
//go:linkname Fn3096 github.com/mpyw/gophper-wasm/php/p266.Fn3096
func Fn3096(*base.Module,int32)
//go:linkname Fn3283 github.com/mpyw/gophper-wasm/php/p218.Fn3283
func Fn3283(*base.Module,int32,int32,int32)int32
//go:linkname Fn4265 github.com/mpyw/gophper-wasm/php/p272.Fn4265
func Fn4265(*base.Module,int32,int32,int32)
//go:linkname Fn4268 github.com/mpyw/gophper-wasm/php/p261.Fn4268
func Fn4268(*base.Module,int32,int32,int32)int32
//go:linkname Fn4289 github.com/mpyw/gophper-wasm/php/p234.Fn4289
func Fn4289(*base.Module,int32)int32
//go:linkname Fn4786 github.com/mpyw/gophper-wasm/php/p256.Fn4786
func Fn4786(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn5134 github.com/mpyw/gophper-wasm/php/p271.Fn5134
func Fn5134(*base.Module,int32,int32,int32)
//go:linkname Fn5199 github.com/mpyw/gophper-wasm/php/p76.Fn5199
func Fn5199(*base.Module,int32)
//go:linkname Fn5226 github.com/mpyw/gophper-wasm/php/p270.Fn5226
func Fn5226(*base.Module,int32,int32)
//go:linkname Fn5400 github.com/mpyw/gophper-wasm/php/p140.Fn5400
func Fn5400(*base.Module,int32,int64,int32,int32,int32)int32
//go:linkname Fn5482 github.com/mpyw/gophper-wasm/php/p209.Fn5482
func Fn5482(*base.Module,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn5826 github.com/mpyw/gophper-wasm/php/p207.Fn5826
func Fn5826(*base.Module,int32)
//go:linkname Fn5941 github.com/mpyw/gophper-wasm/php/p243.Fn5941
func Fn5941(*base.Module,int32,int32)
//go:linkname Fn6499 github.com/mpyw/gophper-wasm/php/p236.Fn6499
func Fn6499(*base.Module,int32,int32)int32
//go:linkname Fn6501 github.com/mpyw/gophper-wasm/php/p217.Fn6501
func Fn6501(*base.Module,int32,int32)int32
//go:linkname Fn6502 github.com/mpyw/gophper-wasm/php/p198.Fn6502
func Fn6502(*base.Module,int32,int32,int32,int32)
//go:linkname Fn6514 github.com/mpyw/gophper-wasm/php/p152.Fn6514
func Fn6514(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn6565 github.com/mpyw/gophper-wasm/php/p237.Fn6565
func Fn6565(*base.Module,int32,int32,int32)int32
//go:linkname Fn6637 github.com/mpyw/gophper-wasm/php/p137.Fn6637
func Fn6637(*base.Module,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn7101 github.com/mpyw/gophper-wasm/php/p238.Fn7101
func Fn7101(*base.Module,int32,int32,int32)
//go:linkname Fn7865 github.com/mpyw/gophper-wasm/php/p243.Fn7865
func Fn7865(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn7880 github.com/mpyw/gophper-wasm/php/p251.Fn7880
func Fn7880(*base.Module,int32)
//go:linkname Fn8753 github.com/mpyw/gophper-wasm/php/p201.Fn8753
func Fn8753(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn8915 github.com/mpyw/gophper-wasm/php/p72.Fn8915
func Fn8915(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn9005 github.com/mpyw/gophper-wasm/php/p271.Fn9005
func Fn9005(*base.Module)
//go:linkname Fn9007 github.com/mpyw/gophper-wasm/php/p226.Fn9007
func Fn9007(*base.Module,int32,int32)
//go:linkname Fn9008 github.com/mpyw/gophper-wasm/php/p271.Fn9008
func Fn9008(*base.Module)
//go:linkname Fn9803 github.com/mpyw/gophper-wasm/php/p236.Fn9803
func Fn9803(*base.Module,int32,int32,int32)int32
//go:linkname Fn9952 github.com/mpyw/gophper-wasm/php/p266.Fn9952
func Fn9952(*base.Module,int32,int32)int32
//go:linkname Fn9973 github.com/mpyw/gophper-wasm/php/p180.Fn9973
func Fn9973(*base.Module,int32,int32)int32
//go:linkname Fn9976 github.com/mpyw/gophper-wasm/php/p236.Fn9976
func Fn9976(*base.Module,int32,int32)int32
//go:linkname Fn9979 github.com/mpyw/gophper-wasm/php/p245.Fn9979
func Fn9979(*base.Module,int32,int32,int32)int32
//go:linkname Fn10898 github.com/mpyw/gophper-wasm/php/p70.Fn10898
func Fn10898(*base.Module,int32,int32,int32,int32)
//go:linkname Fn10962 github.com/mpyw/gophper-wasm/php/p265.Fn10962
func Fn10962(*base.Module,int32,int32)int32
//go:linkname Fn11006 github.com/mpyw/gophper-wasm/php/p225.Fn11006
func Fn11006(*base.Module,int32)
//go:linkname Fn11160 github.com/mpyw/gophper-wasm/php/p235.Fn11160
func Fn11160(*base.Module,int32)int32
//go:linkname Fn11185 github.com/mpyw/gophper-wasm/php/p244.Fn11185
func Fn11185(*base.Module)
//go:linkname Fn11188 github.com/mpyw/gophper-wasm/php/p253.Fn11188
func Fn11188(*base.Module,int32)
//go:linkname Fn11192 github.com/mpyw/gophper-wasm/php/p266.Fn11192
func Fn11192(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn11205 github.com/mpyw/gophper-wasm/php/p244.Fn11205
func Fn11205(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11206 github.com/mpyw/gophper-wasm/php/p273.Fn11206
func Fn11206(*base.Module,int32,int32)int32
//go:linkname Fn11207 github.com/mpyw/gophper-wasm/php/p153.Fn11207
func Fn11207(*base.Module,int32,int32)int32
//go:linkname Fn11217 github.com/mpyw/gophper-wasm/php/p263.Fn11217
func Fn11217(*base.Module,int32,int32,int32)int32
//go:linkname Fn11225 github.com/mpyw/gophper-wasm/php/p137.Fn11225
func Fn11225(*base.Module,int32,int64,int32)int32
//go:linkname Fn11240 github.com/mpyw/gophper-wasm/php/p272.Fn11240
func Fn11240(*base.Module,int32,int32)int32
//go:linkname Fn11410 github.com/mpyw/gophper-wasm/php/p267.Fn11410
func Fn11410(*base.Module,int32,int32,int32)
//go:linkname Fn11412 github.com/mpyw/gophper-wasm/php/p44.Fn11412
func Fn11412(*base.Module,int32)
//go:linkname Fn11413 github.com/mpyw/gophper-wasm/php/p147.Fn11413
func Fn11413(*base.Module,int32)int32
//go:linkname Fn11415 github.com/mpyw/gophper-wasm/php/p226.Fn11415
func Fn11415(*base.Module,int32)
//go:linkname Fn11424 github.com/mpyw/gophper-wasm/php/p201.Fn11424
func Fn11424(*base.Module,int32,int32)int32
//go:linkname Fn11437 github.com/mpyw/gophper-wasm/php/p249.Fn11437
func Fn11437(*base.Module)int32
//go:linkname Fn11438 github.com/mpyw/gophper-wasm/php/p249.Fn11438
func Fn11438(*base.Module)int32
//go:linkname Fn11440 github.com/mpyw/gophper-wasm/php/p249.Fn11440
func Fn11440(*base.Module)int32
//go:linkname Fn11454 github.com/mpyw/gophper-wasm/php/p259.Fn11454
func Fn11454(*base.Module,int32)int32
//go:linkname Fn11462 github.com/mpyw/gophper-wasm/php/p29.Fn11462
func Fn11462(*base.Module,int32)int32
//go:linkname Fn11463 github.com/mpyw/gophper-wasm/php/p120.Fn11463
func Fn11463(*base.Module,int32,int32)int32
//go:linkname Fn11465 github.com/mpyw/gophper-wasm/php/p23.Fn11465
func Fn11465(*base.Module,int32,int32,int32)int32
//go:linkname Fn11470 github.com/mpyw/gophper-wasm/php/p261.Fn11470
func Fn11470(*base.Module,int32,int32)int32
//go:linkname Fn11471 github.com/mpyw/gophper-wasm/php/p243.Fn11471
func Fn11471(*base.Module,int32)int32
//go:linkname Fn11472 github.com/mpyw/gophper-wasm/php/p106.Fn11472
func Fn11472(*base.Module,int32,int32)int32
//go:linkname Fn11474 github.com/mpyw/gophper-wasm/php/p269.Fn11474
func Fn11474(*base.Module,int32)int32
//go:linkname Fn11476 github.com/mpyw/gophper-wasm/php/p259.Fn11476
func Fn11476(*base.Module,int32,int32,int32)int32
//go:linkname Fn11479 github.com/mpyw/gophper-wasm/php/p258.Fn11479
func Fn11479(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11491 github.com/mpyw/gophper-wasm/php/p185.Fn11491
func Fn11491(*base.Module)
//go:linkname Fn11495 github.com/mpyw/gophper-wasm/php/p267.Fn11495
func Fn11495(*base.Module)
//go:linkname Fn11501 github.com/mpyw/gophper-wasm/php/p260.Fn11501
func Fn11501(*base.Module)
//go:linkname Fn11502 github.com/mpyw/gophper-wasm/php/p250.Fn11502
func Fn11502(*base.Module,int32,int32)
//go:linkname Fn11503 github.com/mpyw/gophper-wasm/php/p223.Fn11503
func Fn11503(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn11508 github.com/mpyw/gophper-wasm/php/p252.Fn11508
func Fn11508(*base.Module,int32,int32,int32)
//go:linkname Fn11510 github.com/mpyw/gophper-wasm/php/p266.Fn11510
func Fn11510(*base.Module,int32,int32,int32)
//go:linkname Fn11511 github.com/mpyw/gophper-wasm/php/p266.Fn11511
func Fn11511(*base.Module,int32,int32,int32)
//go:linkname Fn11516 github.com/mpyw/gophper-wasm/php/p272.Fn11516
func Fn11516(*base.Module,int32)
//go:linkname Fn11520 github.com/mpyw/gophper-wasm/php/p269.Fn11520
func Fn11520(*base.Module,int32,int32)int32
//go:linkname Fn11526 github.com/mpyw/gophper-wasm/php/p269.Fn11526
func Fn11526(*base.Module,int32,int32,int32)int32
//go:linkname Fn11532 github.com/mpyw/gophper-wasm/php/p269.Fn11532
func Fn11532(*base.Module,int32,int32)int32
//go:linkname Fn11538 github.com/mpyw/gophper-wasm/php/p270.Fn11538
func Fn11538(*base.Module,int32,int32,int32)int32
//go:linkname Fn11539 github.com/mpyw/gophper-wasm/php/p244.Fn11539
func Fn11539(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11547 github.com/mpyw/gophper-wasm/php/p165.Fn11547
func Fn11547(*base.Module,int32,int32)int32
//go:linkname Fn11550 github.com/mpyw/gophper-wasm/php/p258.Fn11550
func Fn11550(*base.Module,int32,int32,int32,int64)
//go:linkname Fn11565 github.com/mpyw/gophper-wasm/php/p270.Fn11565
func Fn11565(*base.Module,int32,int64)
//go:linkname Fn11567 github.com/mpyw/gophper-wasm/php/p270.Fn11567
func Fn11567(*base.Module,int32,int32)
//go:linkname Fn11572 github.com/mpyw/gophper-wasm/php/p261.Fn11572
func Fn11572(*base.Module,int32,int32,int32)
//go:linkname Fn11631 github.com/mpyw/gophper-wasm/php/p250.Fn11631
func Fn11631(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn11970 github.com/mpyw/gophper-wasm/php/p254.Fn11970
func Fn11970(*base.Module,int32,int32,int64)int32
//go:linkname Fn11991 github.com/mpyw/gophper-wasm/php/p263.Fn11991
func Fn11991(*base.Module,int32,int64,int32,int32)int32
//go:linkname Fn11993 github.com/mpyw/gophper-wasm/php/p253.Fn11993
func Fn11993(*base.Module,int32,int32)
//go:linkname Fn12010 github.com/mpyw/gophper-wasm/php/p250.Fn12010
func Fn12010(*base.Module)int32
//go:linkname Fn12021 github.com/mpyw/gophper-wasm/php/p82.Fn12021
func Fn12021(*base.Module,int32,int32)int32
//go:linkname Fn12023 github.com/mpyw/gophper-wasm/php/p243.Fn12023
func Fn12023(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn12028 github.com/mpyw/gophper-wasm/php/p19.Fn12028
func Fn12028(*base.Module,int32)int32
//go:linkname Fn12041 github.com/mpyw/gophper-wasm/php/p211.Fn12041
func Fn12041(*base.Module)int32
//go:linkname Fn12084 github.com/mpyw/gophper-wasm/php/p272.Fn12084
func Fn12084(*base.Module,int32)
//go:linkname Fn12419 github.com/mpyw/gophper-wasm/php/p230.Fn12419
func Fn12419(*base.Module,int32,int32,int32,int32)
//go:linkname Fn12598 github.com/mpyw/gophper-wasm/php/p150.Fn12598
func Fn12598(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn12619 github.com/mpyw/gophper-wasm/php/p148.Fn12619
func Fn12619(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn12700 github.com/mpyw/gophper-wasm/php/p155.Fn12700
func Fn12700(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn12845 github.com/mpyw/gophper-wasm/php/p213.Fn12845
func Fn12845(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn13207 github.com/mpyw/gophper-wasm/php/p178.Fn13207
func Fn13207(*base.Module,int32)
//go:linkname Fn13218 github.com/mpyw/gophper-wasm/php/p267.Fn13218
func Fn13218(*base.Module,int32)
//go:linkname Fn13251 github.com/mpyw/gophper-wasm/php/p214.Fn13251
func Fn13251(*base.Module,int32,int32,int32)int32
//go:linkname Fn13253 github.com/mpyw/gophper-wasm/php/p252.Fn13253
func Fn13253(*base.Module,int32,int32,int32,int32)
//go:linkname Fn13254 github.com/mpyw/gophper-wasm/php/p193.Fn13254
func Fn13254(*base.Module)int32
//go:linkname Fn13284 github.com/mpyw/gophper-wasm/php/p219.Fn13284
func Fn13284(*base.Module,int32,int32,int32)int32
//go:linkname Fn13285 github.com/mpyw/gophper-wasm/php/p242.Fn13285
func Fn13285(*base.Module,int32,int32,int32)int32
//go:linkname Fn13286 github.com/mpyw/gophper-wasm/php/p206.Fn13286
func Fn13286(*base.Module,int32,int32,int32)int32
//go:linkname Fn13300 github.com/mpyw/gophper-wasm/php/p175.Fn13300
func Fn13300(*base.Module,int32,int64,int32)int32
//go:linkname Fn13301 github.com/mpyw/gophper-wasm/php/p166.Fn13301
func Fn13301(*base.Module,int32,int32)int32
//go:linkname Fn13302 github.com/mpyw/gophper-wasm/php/p181.Fn13302
func Fn13302(*base.Module,int32,int32)int32
//go:linkname Fn13303 github.com/mpyw/gophper-wasm/php/p163.Fn13303
func Fn13303(*base.Module,int32,int64,int32)int32
//go:linkname Fn13305 github.com/mpyw/gophper-wasm/php/p171.Fn13305
func Fn13305(*base.Module,int32,int64)int32
//go:linkname Fn13309 github.com/mpyw/gophper-wasm/php/p179.Fn13309
func Fn13309(*base.Module,int32,int32)int32
//go:linkname Fn13310 github.com/mpyw/gophper-wasm/php/p173.Fn13310
func Fn13310(*base.Module,int32,int32)
//go:linkname Fn13313 github.com/mpyw/gophper-wasm/php/p143.Fn13313
func Fn13313(*base.Module,int32)
//go:linkname Fn13322 github.com/mpyw/gophper-wasm/php/p233.Fn13322
func Fn13322(*base.Module,int32,int32,int32)
//go:linkname Fn13327 github.com/mpyw/gophper-wasm/php/p260.Fn13327
func Fn13327(*base.Module,int32,int64)int32
//go:linkname Fn13342 github.com/mpyw/gophper-wasm/php/p159.Fn13342
func Fn13342(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn13391 github.com/mpyw/gophper-wasm/php/p18.Fn13391
func Fn13391(*base.Module)int32
//go:linkname Fn13399 github.com/mpyw/gophper-wasm/php/p266.Fn13399
func Fn13399(*base.Module)
//go:linkname Fn13558 github.com/mpyw/gophper-wasm/php/p97.Fn13558
func Fn13558(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn13596 github.com/mpyw/gophper-wasm/php/p232.Fn13596
func Fn13596(*base.Module,int32)
//go:linkname Fn13600 github.com/mpyw/gophper-wasm/php/p209.Fn13600
func Fn13600(*base.Module,int32)
//go:linkname Fn13604 github.com/mpyw/gophper-wasm/php/p156.Fn13604
func Fn13604(*base.Module,int32,int32)
//go:linkname Fn13638 github.com/mpyw/gophper-wasm/php/p271.Fn13638
func Fn13638(*base.Module,int32,int32)int64
//go:linkname Fn13641 github.com/mpyw/gophper-wasm/php/p182.Fn13641
func Fn13641(*base.Module,int32,int32)int64
//go:linkname Fn13643 github.com/mpyw/gophper-wasm/php/p270.Fn13643
func Fn13643(*base.Module,int32)
//go:linkname Fn13647 github.com/mpyw/gophper-wasm/php/p235.Fn13647
func Fn13647(*base.Module,int64)int32
//go:linkname Fn13649 github.com/mpyw/gophper-wasm/php/p178.Fn13649
func Fn13649(*base.Module,int32)int32
//go:linkname Fn13668 github.com/mpyw/gophper-wasm/php/p246.Fn13668
func Fn13668(*base.Module,int32)int32
//go:linkname Fn13678 github.com/mpyw/gophper-wasm/php/p262.Fn13678
func Fn13678(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn13685 github.com/mpyw/gophper-wasm/php/p153.Fn13685
func Fn13685(*base.Module,int32,int32)int32
//go:linkname Fn13712 github.com/mpyw/gophper-wasm/php/p214.Fn13712
func Fn13712(*base.Module,int32,int32)int32
//go:linkname Fn13772 github.com/mpyw/gophper-wasm/php/p271.Fn13772
func Fn13772(*base.Module,int32)int64
//go:linkname Fn13802 github.com/mpyw/gophper-wasm/php/p269.Fn13802
func Fn13802(*base.Module,int32)
//go:linkname Fn13803 github.com/mpyw/gophper-wasm/php/p257.Fn13803
func Fn13803(*base.Module,int32)
//go:linkname Fn13850 github.com/mpyw/gophper-wasm/php/p252.Fn13850
func Fn13850(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn13852 github.com/mpyw/gophper-wasm/php/p67.Fn13852
func Fn13852(*base.Module,int32,int32,int32)int32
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
//go:linkname Fn14000 github.com/mpyw/gophper-wasm/php/p18.Fn14000
func Fn14000(*base.Module)int32
//go:linkname Fn14027 github.com/mpyw/gophper-wasm/php/p222.Fn14027
func Fn14027(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn14066 github.com/mpyw/gophper-wasm/php/p180.Fn14066
func Fn14066(*base.Module,int32,int32)int32
//go:linkname Fn14071 github.com/mpyw/gophper-wasm/php/p261.Fn14071
func Fn14071(*base.Module,int32)int32
//go:linkname Fn14081 github.com/mpyw/gophper-wasm/php/p264.Fn14081
func Fn14081(*base.Module,int32,int32)int32
//go:linkname Fn14091 github.com/mpyw/gophper-wasm/php/p268.Fn14091
func Fn14091(*base.Module,int32)int32
//go:linkname Fn14104 github.com/mpyw/gophper-wasm/php/p262.Fn14104
func Fn14104(*base.Module,int32,int32)int32
//go:linkname Fn14117 github.com/mpyw/gophper-wasm/php/p150.Fn14117
func Fn14117(*base.Module)int32
//go:linkname Fn14137 github.com/mpyw/gophper-wasm/php/p234.Fn14137
func Fn14137(*base.Module,int32,int32,int32)int32
//go:linkname Fn14153 github.com/mpyw/gophper-wasm/php/p267.Fn14153
func Fn14153(*base.Module,int32,int32)
//go:linkname Fn14156 github.com/mpyw/gophper-wasm/php/p261.Fn14156
func Fn14156(*base.Module,int32,int32,int32)
//go:linkname Fn14189 github.com/mpyw/gophper-wasm/php/p273.Fn14189
func Fn14189(*base.Module)
//go:linkname Fn14204 github.com/mpyw/gophper-wasm/php/p173.Fn14204
func Fn14204(*base.Module,int32,int32,int64)
//go:linkname Fn14357 github.com/mpyw/gophper-wasm/php/p55.Fn14357
func Fn14357(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn14437 github.com/mpyw/gophper-wasm/php/p261.Fn14437
func Fn14437(*base.Module,int32,int32)int32
//go:linkname Fn14573 github.com/mpyw/gophper-wasm/php/p209.Fn14573
func Fn14573(*base.Module,int32,int32,int32)int32
//go:linkname Fn14607 github.com/mpyw/gophper-wasm/php/p271.Fn14607
func Fn14607(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn14615 github.com/mpyw/gophper-wasm/php/p271.Fn14615
func Fn14615(*base.Module,int32,int32,int32)
//go:linkname Fn14639 github.com/mpyw/gophper-wasm/php/p241.Fn14639
func Fn14639(*base.Module,int32,int32,int32)
//go:linkname Fn14947 github.com/mpyw/gophper-wasm/php/p67.Fn14947
func Fn14947(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn15043 github.com/mpyw/gophper-wasm/php/p195.Fn15043
func Fn15043(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn15099 github.com/mpyw/gophper-wasm/php/p272.Fn15099
func Fn15099(*base.Module,int32,int32)
//go:linkname Fn15260 github.com/mpyw/gophper-wasm/php/p186.Fn15260
func Fn15260(*base.Module,int32)
//go:linkname Fn15264 github.com/mpyw/gophper-wasm/php/p213.Fn15264
func Fn15264(*base.Module,int32,int32)int32
//go:linkname Fn15297 github.com/mpyw/gophper-wasm/php/p208.Fn15297
func Fn15297(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn15359 github.com/mpyw/gophper-wasm/php/p98.Fn15359
func Fn15359(*base.Module,int32)
//go:linkname Fn15433 github.com/mpyw/gophper-wasm/php/p270.Fn15433
func Fn15433(*base.Module,int32,int32)int32
//go:linkname Fn15538 github.com/mpyw/gophper-wasm/php/p164.Fn15538
func Fn15538(*base.Module,int32,int32,int32,int32)
//go:linkname Fn15539 github.com/mpyw/gophper-wasm/php/p219.Fn15539
func Fn15539(*base.Module,int32,int32,int32)int32
//go:linkname Fn15567 github.com/mpyw/gophper-wasm/php/p270.Fn15567
func Fn15567(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn15573 github.com/mpyw/gophper-wasm/php/p269.Fn15573
func Fn15573(*base.Module,int32,int32)int32
//go:linkname Fn15577 github.com/mpyw/gophper-wasm/php/p263.Fn15577
func Fn15577(*base.Module,int32,int32)int32
//go:linkname Fn15578 github.com/mpyw/gophper-wasm/php/p261.Fn15578
func Fn15578(*base.Module,int32)int32
//go:linkname Fn15664 github.com/mpyw/gophper-wasm/php/p260.Fn15664
func Fn15664(*base.Module,int32,int32)
//go:linkname Fn15910 github.com/mpyw/gophper-wasm/php/p242.Fn15910
func Fn15910(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn15913 github.com/mpyw/gophper-wasm/php/p257.Fn15913
func Fn15913(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn16058 github.com/mpyw/gophper-wasm/php/p252.Fn16058
func Fn16058(*base.Module,int32)
//go:linkname Fn16059 github.com/mpyw/gophper-wasm/php/p270.Fn16059
func Fn16059(*base.Module,int32,int32)int32
//go:linkname Fn16062 github.com/mpyw/gophper-wasm/php/p272.Fn16062
func Fn16062(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn16072 github.com/mpyw/gophper-wasm/php/p265.Fn16072
func Fn16072(*base.Module,int32,int32)int32
//go:linkname Fn16354 github.com/mpyw/gophper-wasm/php/p270.Fn16354
func Fn16354(*base.Module)int32
//go:linkname Fn16376 github.com/mpyw/gophper-wasm/php/p243.Fn16376
func Fn16376(*base.Module,int32,int32,int32)int32
//go:linkname Fn16383 github.com/mpyw/gophper-wasm/php/p268.Fn16383
func Fn16383(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn16457 github.com/mpyw/gophper-wasm/php/p258.Fn16457
func Fn16457(*base.Module,int32,int32,int32)int32
//go:linkname Fn16460 github.com/mpyw/gophper-wasm/php/p258.Fn16460
func Fn16460(*base.Module,int32,int32,int32)int32
//go:linkname Fn16749 github.com/mpyw/gophper-wasm/php/p252.Fn16749
func Fn16749(*base.Module,int32,int32)int32
//go:linkname Fn16899 github.com/mpyw/gophper-wasm/php/p256.Fn16899
func Fn16899(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn17004 github.com/mpyw/gophper-wasm/php/p259.Fn17004
func Fn17004(*base.Module,int32,int32,int32)int32
//go:linkname Fn17006 github.com/mpyw/gophper-wasm/php/p262.Fn17006
func Fn17006(*base.Module,int32)int32
//go:linkname Fn17014 github.com/mpyw/gophper-wasm/php/p259.Fn17014
func Fn17014(*base.Module,int32)
//go:linkname Fn17203 github.com/mpyw/gophper-wasm/php/p273.Fn17203
func Fn17203(*base.Module,int32,int32)int32
//go:linkname Fn17205 github.com/mpyw/gophper-wasm/php/p233.Fn17205
func Fn17205(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn17305 github.com/mpyw/gophper-wasm/php/p260.Fn17305
func Fn17305(*base.Module,int32)
//go:linkname Fn17307 github.com/mpyw/gophper-wasm/php/p263.Fn17307
func Fn17307(*base.Module,int32)
//go:linkname Fn17308 github.com/mpyw/gophper-wasm/php/p271.Fn17308
func Fn17308(*base.Module)int32
//go:linkname Fn17312 github.com/mpyw/gophper-wasm/php/p261.Fn17312
func Fn17312(*base.Module,int32,int32)int32
//go:linkname Fn17351 github.com/mpyw/gophper-wasm/php/p203.Fn17351
func Fn17351(*base.Module,int32,int32,int32)int32
//go:linkname Fn17373 github.com/mpyw/gophper-wasm/php/p269.Fn17373
func Fn17373(*base.Module,int32)
//go:linkname Fn17385 github.com/mpyw/gophper-wasm/php/p249.Fn17385
func Fn17385(*base.Module,int32,int32)int32
//go:linkname Fn17387 github.com/mpyw/gophper-wasm/php/p268.Fn17387
func Fn17387(*base.Module,int32,int32,int32)int32
//go:linkname Fn17735 github.com/mpyw/gophper-wasm/php/p229.Fn17735
func Fn17735(*base.Module,int32,int32)int32
//go:linkname Fn17756 github.com/mpyw/gophper-wasm/php/p267.Fn17756
func Fn17756(*base.Module,int32)
//go:linkname Fn17777 github.com/mpyw/gophper-wasm/php/p252.Fn17777
func Fn17777(*base.Module,int32,int32)int32
//go:linkname Fn17781 github.com/mpyw/gophper-wasm/php/p224.Fn17781
func Fn17781(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn17789 github.com/mpyw/gophper-wasm/php/p261.Fn17789
func Fn17789(*base.Module,int32)
//go:linkname Fn17914 github.com/mpyw/gophper-wasm/php/p244.Fn17914
func Fn17914(*base.Module)
//go:linkname Fn17923 github.com/mpyw/gophper-wasm/php/p249.Fn17923
func Fn17923(*base.Module,int32)int32
//go:linkname Fn17928 github.com/mpyw/gophper-wasm/php/p74.Fn17928
func Fn17928(*base.Module)
//go:linkname Fn17929 github.com/mpyw/gophper-wasm/php/p74.Fn17929
func Fn17929(*base.Module,int32,int32,int32)
//go:linkname Fn17930 github.com/mpyw/gophper-wasm/php/p74.Fn17930
func Fn17930(*base.Module,int32,int32,int32,int32)
//go:linkname Fn17992 github.com/mpyw/gophper-wasm/php/p155.Fn17992
func Fn17992(*base.Module,int32,int32,int32)int32
//go:linkname Fn18080 github.com/mpyw/gophper-wasm/php/p271.Fn18080
func Fn18080(*base.Module,int32)int32
//go:linkname Fn18082 github.com/mpyw/gophper-wasm/php/p270.Fn18082
func Fn18082(*base.Module,int32)int32
//go:linkname Fn18217 github.com/mpyw/gophper-wasm/php/p242.Fn18217
func Fn18217(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn18342 github.com/mpyw/gophper-wasm/php/p256.Fn18342
func Fn18342(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn18343 github.com/mpyw/gophper-wasm/php/p265.Fn18343
func Fn18343(*base.Module,int32)
//go:linkname Fn18347 github.com/mpyw/gophper-wasm/php/p247.Fn18347
func Fn18347(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn18470 github.com/mpyw/gophper-wasm/php/p267.Fn18470
func Fn18470(*base.Module,int32)
//go:linkname Fn18559 github.com/mpyw/gophper-wasm/php/p172.Fn18559
func Fn18559(*base.Module,int32,int32)int32
//go:linkname Fn18569 github.com/mpyw/gophper-wasm/php/p268.Fn18569
func Fn18569(*base.Module,int32)int32
//go:linkname Fn18579 github.com/mpyw/gophper-wasm/php/p220.Fn18579
func Fn18579(*base.Module,int32,int32,int32)int32
//go:linkname Fn18588 github.com/mpyw/gophper-wasm/php/p270.Fn18588
func Fn18588(*base.Module,int32,int32)int32
//go:linkname Fn18593 github.com/mpyw/gophper-wasm/php/p264.Fn18593
func Fn18593(*base.Module,int32,int32)int32
//go:linkname Fn18710 github.com/mpyw/gophper-wasm/php/p257.Fn18710
func Fn18710(*base.Module,int32,int32)int32
//go:linkname Fn18712 github.com/mpyw/gophper-wasm/php/p255.Fn18712
func Fn18712(*base.Module,int32)
//go:linkname Fn18714 github.com/mpyw/gophper-wasm/php/p190.Fn18714
func Fn18714(*base.Module,int32,int32)int32
//go:linkname Fn18727 github.com/mpyw/gophper-wasm/php/p230.Fn18727
func Fn18727(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn18778 github.com/mpyw/gophper-wasm/php/p272.Fn18778
func Fn18778(*base.Module,int32)int32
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
//go:linkname Fn18840 github.com/mpyw/gophper-wasm/php/p269.Fn18840
func Fn18840(*base.Module,int32,int32,int32)int32
//go:linkname Fn18841 github.com/mpyw/gophper-wasm/php/p261.Fn18841
func Fn18841(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn18855 github.com/mpyw/gophper-wasm/php/p270.Fn18855
func Fn18855(*base.Module,int32,int32,int32)int32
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
//go:linkname Fn18882 github.com/mpyw/gophper-wasm/php/p260.Fn18882
func Fn18882(*base.Module,int32,int32,int32)int32
//go:linkname Fn18902 github.com/mpyw/gophper-wasm/php/p211.Fn18902
func Fn18902(*base.Module,int32,int32)int32
//go:linkname Fn18910 github.com/mpyw/gophper-wasm/php/p213.Fn18910
func Fn18910(*base.Module,int32,int32)int32
//go:linkname Fn18915 github.com/mpyw/gophper-wasm/php/p267.Fn18915
func Fn18915(*base.Module,int32,int32)int32
//go:linkname Fn18916 github.com/mpyw/gophper-wasm/php/p254.Fn18916
func Fn18916(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn19015 github.com/mpyw/gophper-wasm/php/p245.Fn19015
func Fn19015(*base.Module,int32)
//go:linkname Fn19066 github.com/mpyw/gophper-wasm/php/p271.Fn19066
func Fn19066(*base.Module,int32)int32
//go:linkname Fn19072 github.com/mpyw/gophper-wasm/php/p243.Fn19072
func Fn19072(*base.Module,int32)int32
//go:linkname Fn19087 github.com/mpyw/gophper-wasm/php/p272.Fn19087
func Fn19087(*base.Module,int32,int32)int32
//go:linkname Fn19292 github.com/mpyw/gophper-wasm/php/p254.Fn19292
func Fn19292(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn19293 github.com/mpyw/gophper-wasm/php/p265.Fn19293
func Fn19293(*base.Module,int32)
//go:linkname Fn19298 github.com/mpyw/gophper-wasm/php/p243.Fn19298
func Fn19298(*base.Module,int32,int32,int32)int32
//go:linkname Fn19435 github.com/mpyw/gophper-wasm/php/p271.Fn19435
func Fn19435(*base.Module)int32
//go:linkname Fn19448 github.com/mpyw/gophper-wasm/php/p74.Fn19448
func Fn19448(*base.Module,int32,int32)int32
//go:linkname Fn19451 github.com/mpyw/gophper-wasm/php/p255.Fn19451
func Fn19451(*base.Module,int32,int32)
//go:linkname Fn19452 github.com/mpyw/gophper-wasm/php/p272.Fn19452
func Fn19452(*base.Module,int32)int32
//go:linkname Fn19453 github.com/mpyw/gophper-wasm/php/p270.Fn19453
func Fn19453(*base.Module,int32,int32)int32
//go:linkname Fn19784 github.com/mpyw/gophper-wasm/php/p255.Fn19784
func Fn19784(*base.Module,int32)int32
//go:linkname Fn19828 github.com/mpyw/gophper-wasm/php/p272.Fn19828
func Fn19828(*base.Module,int32)int32
//go:linkname Fn20904 github.com/mpyw/gophper-wasm/php/p255.Fn20904
func Fn20904(*base.Module,int32)
//go:linkname Fn22235 github.com/mpyw/gophper-wasm/php/p217.Fn22235
func Fn22235(*base.Module,int32,int32)int32
//go:linkname Fn22236 github.com/mpyw/gophper-wasm/php/p254.Fn22236
func Fn22236(*base.Module,int32)int32
//go:linkname Fn22757 github.com/mpyw/gophper-wasm/php/p178.Fn22757
func Fn22757(*base.Module,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn22907 github.com/mpyw/gophper-wasm/php/p252.Fn22907
func Fn22907(*base.Module,int32)int32
//go:linkname Fn22913 github.com/mpyw/gophper-wasm/php/p25.Fn22913
func Fn22913(*base.Module,int32,int32,int32)
//go:linkname Fn22917 github.com/mpyw/gophper-wasm/php/p153.Fn22917
func Fn22917(*base.Module,int32,int32,int64,int32,int32)int32
//go:linkname Fn22918 github.com/mpyw/gophper-wasm/php/p264.Fn22918
func Fn22918(*base.Module,int32)
//go:linkname Fn22991 github.com/mpyw/gophper-wasm/php/p230.Fn22991
func Fn22991(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn23012 github.com/mpyw/gophper-wasm/php/p256.Fn23012
func Fn23012(*base.Module,int32,int32)int32
//go:linkname Fn23210 github.com/mpyw/gophper-wasm/php/p218.Fn23210
func Fn23210(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn23259 github.com/mpyw/gophper-wasm/php/p225.Fn23259
func Fn23259(*base.Module,int32,int32,int32)
//go:linkname Fn23490 github.com/mpyw/gophper-wasm/php/p238.Fn23490
func Fn23490(*base.Module,int32,int32)int32
//go:linkname Fn24299 github.com/mpyw/gophper-wasm/php/p263.Fn24299
func Fn24299(*base.Module,int32,int32)
//go:linkname Fn24331 github.com/mpyw/gophper-wasm/php/p256.Fn24331
func Fn24331(*base.Module,int32,int32,int32)int32
//go:linkname Fn24422 github.com/mpyw/gophper-wasm/php/p218.Fn24422
func Fn24422(*base.Module,int32,int32,int32,int32)
//go:linkname Fn24439 github.com/mpyw/gophper-wasm/php/p271.Fn24439
func Fn24439(*base.Module,int32)
//go:linkname Fn24486 github.com/mpyw/gophper-wasm/php/p257.Fn24486
func Fn24486(*base.Module,int32,int32,int32)
//go:linkname Fn24491 github.com/mpyw/gophper-wasm/php/p260.Fn24491
func Fn24491(*base.Module,int32,int32,int32,int32)
//go:linkname Fn24543 github.com/mpyw/gophper-wasm/php/p264.Fn24543
func Fn24543(*base.Module,int32)
//go:linkname Fn24604 github.com/mpyw/gophper-wasm/php/p185.Fn24604
func Fn24604(*base.Module,int32,int32)int32
//go:linkname Fn24753 github.com/mpyw/gophper-wasm/php/p260.Fn24753
func Fn24753(*base.Module,int32,int32,int32)
//go:linkname Fn24786 github.com/mpyw/gophper-wasm/php/p270.Fn24786
func Fn24786(*base.Module,int32)int32
//go:linkname Fn24793 github.com/mpyw/gophper-wasm/php/p244.Fn24793
func Fn24793(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn24796 github.com/mpyw/gophper-wasm/php/p268.Fn24796
func Fn24796(*base.Module,int32)
//go:linkname Fn25260 github.com/mpyw/gophper-wasm/php/p64.Fn25260
func Fn25260(*base.Module,int32,int32)
//go:linkname Fn25268 github.com/mpyw/gophper-wasm/php/p97.Fn25268
func Fn25268(*base.Module,int32,int32,int32,int32,int32,int64,int32,int32,int32)int32
//go:linkname Fn25425 github.com/mpyw/gophper-wasm/php/p265.Fn25425
func Fn25425(*base.Module,int32)
//go:linkname Fn25435 github.com/mpyw/gophper-wasm/php/p249.Fn25435
func Fn25435(*base.Module,int32,int64)int32
//go:linkname Fn25526 github.com/mpyw/gophper-wasm/php/p272.Fn25526
func Fn25526(*base.Module,int32,int32,int32)int32
//go:linkname Fn25566 github.com/mpyw/gophper-wasm/php/p270.Fn25566
func Fn25566(*base.Module,int32,int32)
//go:linkname Fn25577 github.com/mpyw/gophper-wasm/php/p261.Fn25577
func Fn25577(*base.Module,int32)
//go:linkname Fn26098 github.com/mpyw/gophper-wasm/php/p268.Fn26098
func Fn26098(*base.Module,int32,int32,int32,int32)
//go:linkname Fn26099 github.com/mpyw/gophper-wasm/php/p266.Fn26099
func Fn26099(*base.Module,int32,int32)
//go:linkname Fn26790 github.com/mpyw/gophper-wasm/php/p268.Fn26790
func Fn26790(*base.Module,int32,int32)int32
//go:linkname Fn26811 github.com/mpyw/gophper-wasm/php/p223.Fn26811
func Fn26811(*base.Module,int32,int32,int32,int32,int32,int32)
//go:linkname Fn27470 github.com/mpyw/gophper-wasm/php/p225.Fn27470
func Fn27470(*base.Module,int32,int64,int32)
//go:linkname Fn27480 github.com/mpyw/gophper-wasm/php/p269.Fn27480
func Fn27480(*base.Module,int32,int32)int32
//go:linkname Fn27487 github.com/mpyw/gophper-wasm/php/p269.Fn27487
func Fn27487(*base.Module,int32,int32)
//go:linkname Fn28198 github.com/mpyw/gophper-wasm/php/p206.Fn28198
func Fn28198(*base.Module,int32,int32,int32,int32)int64
//go:linkname Fn28199 github.com/mpyw/gophper-wasm/php/p201.Fn28199
func Fn28199(*base.Module,int32,int32,int32,int32)int64
//go:linkname Fn28574 github.com/mpyw/gophper-wasm/php/p261.Fn28574
func Fn28574(*base.Module,int32,int32,int32,int32,int32,int32)int64
//go:linkname Fn28575 github.com/mpyw/gophper-wasm/php/p255.Fn28575
func Fn28575(*base.Module,int32,int32,int32,int32,int32,int32)int64
//go:linkname Fn28580 github.com/mpyw/gophper-wasm/php/p240.Fn28580
func Fn28580(*base.Module,int32,int32,int32,int32,int32,int32)int64
//go:linkname Fn28588 github.com/mpyw/gophper-wasm/php/p240.Fn28588
func Fn28588(*base.Module,int32,int32,int32,int32,int32,int32)int64
//go:linkname Fn28589 github.com/mpyw/gophper-wasm/php/p254.Fn28589
func Fn28589(*base.Module,int32,int32,int32,int32,int32,int32)int64
//go:linkname Fn30730 github.com/mpyw/gophper-wasm/php/p270.Fn30730
func Fn30730(*base.Module,int32,int32)
//go:linkname Fn30747 github.com/mpyw/gophper-wasm/php/p212.Fn30747
func Fn30747(*base.Module,int32,int32,int32)int32
//go:linkname Fn30775 github.com/mpyw/gophper-wasm/php/p266.Fn30775
func Fn30775(*base.Module,int32,int32,int32)int32
//go:linkname Fn30782 github.com/mpyw/gophper-wasm/php/p261.Fn30782
func Fn30782(*base.Module,int32,int32)int32
//go:linkname Fn30846 github.com/mpyw/gophper-wasm/php/p163.Fn30846
func Fn30846(*base.Module,int32,int32,int32)int32
//go:linkname Fn30847 github.com/mpyw/gophper-wasm/php/p253.Fn30847
func Fn30847(*base.Module,int32,int32,int32)int32
//go:linkname Fn31597 github.com/mpyw/gophper-wasm/php/p265.Fn31597
func Fn31597(*base.Module,int32)
//go:linkname Fn32067 github.com/mpyw/gophper-wasm/php/p265.Fn32067
func Fn32067(*base.Module,int32,int32,int32)
//go:linkname Fn32076 github.com/mpyw/gophper-wasm/php/p182.Fn32076
func Fn32076(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn32393 github.com/mpyw/gophper-wasm/php/p33.Fn32393
func Fn32393(*base.Module,int32)int32
//go:linkname Fn32412 github.com/mpyw/gophper-wasm/php/p272.Fn32412
func Fn32412(*base.Module,int32,int32,int32,int32)
//go:linkname Fn32416 github.com/mpyw/gophper-wasm/php/p57.Fn32416
func Fn32416(*base.Module,int32)float64
//go:linkname Fn32429 github.com/mpyw/gophper-wasm/php/p210.Fn32429
func Fn32429(*base.Module,int32,float64)
//go:linkname Fn32748 github.com/mpyw/gophper-wasm/php/p242.Fn32748
func Fn32748(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn32781 github.com/mpyw/gophper-wasm/php/p267.Fn32781
func Fn32781(*base.Module,int32,int32)int32
//go:linkname Fn32918 github.com/mpyw/gophper-wasm/php/p271.Fn32918
func Fn32918(*base.Module,int32,int32)int32
//go:linkname Fn32969 github.com/mpyw/gophper-wasm/php/p270.Fn32969
func Fn32969(*base.Module,int32,float64,int32,int32,int32,int32)
//go:linkname Fn33122 github.com/mpyw/gophper-wasm/php/p175.Fn33122
func Fn33122(*base.Module,int32,int32)int32
//go:linkname Fn33291 github.com/mpyw/gophper-wasm/php/p251.Fn33291
func Fn33291(*base.Module,int32,int32,int32,int32)
//go:linkname Fn33420 github.com/mpyw/gophper-wasm/php/p262.Fn33420
func Fn33420(*base.Module,int32,int32,int32)int32
//go:linkname Fn33565 github.com/mpyw/gophper-wasm/php/p272.Fn33565
func Fn33565(*base.Module,int32,int32)
//go:linkname Fn33568 github.com/mpyw/gophper-wasm/php/p111.Fn33568
func Fn33568(*base.Module,int32,int32)int32
//go:linkname Fn33569 github.com/mpyw/gophper-wasm/php/p252.Fn33569
func Fn33569(*base.Module,int32)int32
//go:linkname Fn33572 github.com/mpyw/gophper-wasm/php/p164.Fn33572
func Fn33572(*base.Module)int32
//go:linkname Fn33581 github.com/mpyw/gophper-wasm/php/p175.Fn33581
func Fn33581(*base.Module,int32,int32)
//go:linkname Fn33793 github.com/mpyw/gophper-wasm/php/p270.Fn33793
func Fn33793(*base.Module,int32,int32)
//go:linkname Fn33843 github.com/mpyw/gophper-wasm/php/p269.Fn33843
func Fn33843(*base.Module,int32,int32)int32
//go:linkname Fn34265 github.com/mpyw/gophper-wasm/php/p258.Fn34265
func Fn34265(*base.Module,int32,int32)
//go:linkname Fn34277 github.com/mpyw/gophper-wasm/php/p263.Fn34277
func Fn34277(*base.Module,int32,int32,int32,int32)
//go:linkname Fn34278 github.com/mpyw/gophper-wasm/php/p208.Fn34278
func Fn34278(*base.Module,int32)int32
//go:linkname Fn34279 github.com/mpyw/gophper-wasm/php/p22.Fn34279
func Fn34279(*base.Module,int32,int32)int32
//go:linkname Fn34280 github.com/mpyw/gophper-wasm/php/p266.Fn34280
func Fn34280(*base.Module,int32)
//go:linkname Fn34404 github.com/mpyw/gophper-wasm/php/p263.Fn34404
func Fn34404(*base.Module,int32,int32)
//go:linkname Fn34420 github.com/mpyw/gophper-wasm/php/p265.Fn34420
func Fn34420(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn34581 github.com/mpyw/gophper-wasm/php/p259.Fn34581
func Fn34581(*base.Module,int32,int32)int32
//go:linkname Fn34696 github.com/mpyw/gophper-wasm/php/p115.Fn34696
func Fn34696(*base.Module,int32,int32)
//go:linkname Fn34849 github.com/mpyw/gophper-wasm/php/p144.Fn34849
func Fn34849(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn34850 github.com/mpyw/gophper-wasm/php/p103.Fn34850
func Fn34850(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn35002 github.com/mpyw/gophper-wasm/php/p228.Fn35002
func Fn35002(*base.Module,int32)
//go:linkname Fn35031 github.com/mpyw/gophper-wasm/php/p257.Fn35031
func Fn35031(*base.Module,int32)
//go:linkname Fn35242 github.com/mpyw/gophper-wasm/php/p182.Fn35242
func Fn35242(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn35245 github.com/mpyw/gophper-wasm/php/p238.Fn35245
func Fn35245(*base.Module,int32)
//go:linkname Fn35250 github.com/mpyw/gophper-wasm/php/p229.Fn35250
func Fn35250(*base.Module,int32,int32)int32
//go:linkname Fn35311 github.com/mpyw/gophper-wasm/php/p154.Fn35311
func Fn35311(*base.Module,int32,int32,int32)
//go:linkname Fn35370 github.com/mpyw/gophper-wasm/php/p252.Fn35370
func Fn35370(*base.Module,int32)int32
//go:linkname Fn35371 github.com/mpyw/gophper-wasm/php/p270.Fn35371
func Fn35371(*base.Module,int32)
//go:linkname Fn35465 github.com/mpyw/gophper-wasm/php/p205.Fn35465
func Fn35465(*base.Module,int32)int32
//go:linkname Fn35482 github.com/mpyw/gophper-wasm/php/p251.Fn35482
func Fn35482(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn35503 github.com/mpyw/gophper-wasm/php/p267.Fn35503
func Fn35503(*base.Module,int32)
//go:linkname Fn35512 github.com/mpyw/gophper-wasm/php/p246.Fn35512
func Fn35512(*base.Module,int32,int32,int32)int32
//go:linkname Fn35521 github.com/mpyw/gophper-wasm/php/p267.Fn35521
func Fn35521(*base.Module,int32)int32
//go:linkname Fn35528 github.com/mpyw/gophper-wasm/php/p257.Fn35528
func Fn35528(*base.Module,int32,int32)int32
//go:linkname Fn35560 github.com/mpyw/gophper-wasm/php/p264.Fn35560
func Fn35560(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn35561 github.com/mpyw/gophper-wasm/php/p261.Fn35561
func Fn35561(*base.Module,int32,int32)
//go:linkname Fn35641 github.com/mpyw/gophper-wasm/php/p256.Fn35641
func Fn35641(*base.Module,int32)
//go:linkname Fn35658 github.com/mpyw/gophper-wasm/php/p6.Fn35658
func Fn35658(*base.Module,int32,int32,int32)int32
//go:linkname Fn35666 github.com/mpyw/gophper-wasm/php/p6.Fn35666
func Fn35666(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn35766 github.com/mpyw/gophper-wasm/php/p271.Fn35766
func Fn35766(*base.Module,int32)int32
//go:linkname Fn35798 github.com/mpyw/gophper-wasm/php/p255.Fn35798
func Fn35798(*base.Module,int32,int32)int32
//go:linkname Fn36206 github.com/mpyw/gophper-wasm/php/p233.Fn36206
func Fn36206(*base.Module,int32)
//go:linkname Fn36462 github.com/mpyw/gophper-wasm/php/p264.Fn36462
func Fn36462(*base.Module,int32,int32,int32)int32
//go:linkname Fn36481 github.com/mpyw/gophper-wasm/php/p135.Fn36481
func Fn36481(*base.Module,int32)int32
//go:linkname Fn36490 github.com/mpyw/gophper-wasm/php/p201.Fn36490
func Fn36490(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn36646 github.com/mpyw/gophper-wasm/php/p269.Fn36646
func Fn36646(*base.Module,int32)int32
//go:linkname Fn36709 github.com/mpyw/gophper-wasm/php/p145.Fn36709
func Fn36709(*base.Module,int32)int32
//go:linkname Fn36713 github.com/mpyw/gophper-wasm/php/p265.Fn36713
func Fn36713(*base.Module,int32,int32,int32)
//go:linkname Fn36714 github.com/mpyw/gophper-wasm/php/p269.Fn36714
func Fn36714(*base.Module,int32)int32
//go:linkname Fn36743 github.com/mpyw/gophper-wasm/php/p245.Fn36743
func Fn36743(*base.Module,int32,int32)int32
//go:linkname Fn36868 github.com/mpyw/gophper-wasm/php/p76.Fn36868
func Fn36868(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn36871 github.com/mpyw/gophper-wasm/php/p76.Fn36871
func Fn36871(*base.Module,int32,int32,int32)int32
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
//go:linkname Fn37372 github.com/mpyw/gophper-wasm/php/p85.Fn37372
func Fn37372(*base.Module,int32)int32
//go:linkname Fn37376 github.com/mpyw/gophper-wasm/php/p258.Fn37376
func Fn37376(*base.Module,int32,int64)int32
//go:linkname Fn37391 github.com/mpyw/gophper-wasm/php/p210.Fn37391
func Fn37391(*base.Module,int32)
//go:linkname Fn37417 github.com/mpyw/gophper-wasm/php/p253.Fn37417
func Fn37417(*base.Module,int32,int64,int32)int32
//go:linkname Fn37509 github.com/mpyw/gophper-wasm/php/p271.Fn37509
func Fn37509(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn37513 github.com/mpyw/gophper-wasm/php/p273.Fn37513
func Fn37513(*base.Module,int32)int32
//go:linkname Fn37521 github.com/mpyw/gophper-wasm/php/p273.Fn37521
func Fn37521(*base.Module,int32,int64)int32
//go:linkname Fn37541 github.com/mpyw/gophper-wasm/php/p265.Fn37541
func Fn37541(*base.Module,int32,int32)int32
//go:linkname Fn37576 github.com/mpyw/gophper-wasm/php/p216.Fn37576
func Fn37576(*base.Module,int32,int32,int64,int32,int32)int32
//go:linkname Fn37745 github.com/mpyw/gophper-wasm/php/p272.Fn37745
func Fn37745(*base.Module,int32,int64,int32)int32
//go:linkname Fn37763 github.com/mpyw/gophper-wasm/php/p272.Fn37763
func Fn37763(*base.Module)
//go:linkname Fn37790 github.com/mpyw/gophper-wasm/php/p269.Fn37790
func Fn37790(*base.Module,int32,int32,int32,int32)
//go:linkname Fn37797 github.com/mpyw/gophper-wasm/php/p230.Fn37797
func Fn37797(*base.Module)
//go:linkname Fn37806 github.com/mpyw/gophper-wasm/php/p203.Fn37806
func Fn37806(*base.Module,int32)int32
//go:linkname Fn37838 github.com/mpyw/gophper-wasm/php/p272.Fn37838
func Fn37838(*base.Module,int32)int32
//go:linkname Fn37851 github.com/mpyw/gophper-wasm/php/p184.Fn37851
func Fn37851(*base.Module,int32,int32)int32
//go:linkname Fn37864 github.com/mpyw/gophper-wasm/php/p82.Fn37864
func Fn37864(*base.Module,float64,int32)int32
//go:linkname Fn37920 github.com/mpyw/gophper-wasm/php/p226.Fn37920
func Fn37920(*base.Module,int32)int32
//go:linkname Fn37921 github.com/mpyw/gophper-wasm/php/p270.Fn37921
func Fn37921(*base.Module,int32)
//go:linkname Fn37951 github.com/mpyw/gophper-wasm/php/p231.Fn37951
func Fn37951(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn37958 github.com/mpyw/gophper-wasm/php/p270.Fn37958
func Fn37958(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn37968 github.com/mpyw/gophper-wasm/php/p253.Fn37968
func Fn37968(*base.Module,int32)int32
//go:linkname Fn37970 github.com/mpyw/gophper-wasm/php/p261.Fn37970
func Fn37970(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn37982 github.com/mpyw/gophper-wasm/php/p223.Fn37982
func Fn37982(*base.Module,int32,int32,int32)int32
//go:linkname Fn37983 github.com/mpyw/gophper-wasm/php/p267.Fn37983
func Fn37983(*base.Module,int32,int32,int32)int32
//go:linkname Fn37984 github.com/mpyw/gophper-wasm/php/p267.Fn37984
func Fn37984(*base.Module,int32,int32,int32)int32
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
//go:linkname Fn37998 github.com/mpyw/gophper-wasm/php/p252.Fn37998
func Fn37998(*base.Module,int32,int32,int32)int32
//go:linkname Fn38000 github.com/mpyw/gophper-wasm/php/p96.Fn38000
func Fn38000(*base.Module,int32,int32,int32)int32
//go:linkname Fn38006 github.com/mpyw/gophper-wasm/php/p139.Fn38006
func Fn38006(*base.Module,int32,int32)int32
//go:linkname Fn38022 github.com/mpyw/gophper-wasm/php/p67.Fn38022
func Fn38022(*base.Module,int32)int32
//go:linkname Fn38023 github.com/mpyw/gophper-wasm/php/p130.Fn38023
func Fn38023(*base.Module,int32)
//go:linkname Fn38025 github.com/mpyw/gophper-wasm/php/p155.Fn38025
func Fn38025(*base.Module,int32,int32)int32
