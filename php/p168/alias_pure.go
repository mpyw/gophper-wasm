//go:build !arm64 && !amd64

package p168
import(base"github.com/mpyw/gophper-wasm/php/base"
_"unsafe"
)
//go:linkname Fn577 github.com/mpyw/gophper-wasm/php/p129.Fn577
func Fn577(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn743 github.com/mpyw/gophper-wasm/php/p261.Fn743
func Fn743(*base.Module,int32,int32,int32,int32)
//go:linkname Fn758 github.com/mpyw/gophper-wasm/php/p222.Fn758
func Fn758(*base.Module,int32,int32,int32,int32)
//go:linkname Fn2582 github.com/mpyw/gophper-wasm/php/p151.Fn2582
func Fn2582(*base.Module,int32,int32,float32,float32)int32
//go:linkname Fn3088 github.com/mpyw/gophper-wasm/php/p238.Fn3088
func Fn3088(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn3090 github.com/mpyw/gophper-wasm/php/p250.Fn3090
func Fn3090(*base.Module,int32,int32,int32)int32
//go:linkname Fn3096 github.com/mpyw/gophper-wasm/php/p266.Fn3096
func Fn3096(*base.Module,int32)
//go:linkname Fn3097 github.com/mpyw/gophper-wasm/php/p231.Fn3097
func Fn3097(*base.Module,int32,int32)
//go:linkname Fn3104 github.com/mpyw/gophper-wasm/php/p272.Fn3104
func Fn3104(*base.Module,int32,int32)
//go:linkname Fn3575 github.com/mpyw/gophper-wasm/php/p214.Fn3575
func Fn3575(*base.Module,int32,int32,int64)int32
//go:linkname Fn3912 github.com/mpyw/gophper-wasm/php/p271.Fn3912
func Fn3912(*base.Module,int32,int32,int32)
//go:linkname Fn4163 github.com/mpyw/gophper-wasm/php/p252.Fn4163
func Fn4163(*base.Module,int32)
//go:linkname Fn4164 github.com/mpyw/gophper-wasm/php/p267.Fn4164
func Fn4164(*base.Module,int32)
//go:linkname Fn4265 github.com/mpyw/gophper-wasm/php/p272.Fn4265
func Fn4265(*base.Module,int32,int32,int32)
//go:linkname Fn4268 github.com/mpyw/gophper-wasm/php/p261.Fn4268
func Fn4268(*base.Module,int32,int32,int32)int32
//go:linkname Fn4272 github.com/mpyw/gophper-wasm/php/p260.Fn4272
func Fn4272(*base.Module,int32,int32)int32
//go:linkname Fn4274 github.com/mpyw/gophper-wasm/php/p256.Fn4274
func Fn4274(*base.Module,int32,int32,int32)int32
//go:linkname Fn4303 github.com/mpyw/gophper-wasm/php/p44.Fn4303
func Fn4303(*base.Module,int32,int32)int32
//go:linkname Fn4311 github.com/mpyw/gophper-wasm/php/p44.Fn4311
func Fn4311(*base.Module,int32,int32)int32
//go:linkname Fn4328 github.com/mpyw/gophper-wasm/php/p270.Fn4328
func Fn4328(*base.Module,int32,int32)int32
//go:linkname Fn4414 github.com/mpyw/gophper-wasm/php/p226.Fn4414
func Fn4414(*base.Module,int32,int32)int32
//go:linkname Fn4417 github.com/mpyw/gophper-wasm/php/p145.Fn4417
func Fn4417(*base.Module,int32,int32,int32,int64,int32)int32
//go:linkname Fn4420 github.com/mpyw/gophper-wasm/php/p257.Fn4420
func Fn4420(*base.Module,int32,int32,int32,int64,int32)int32
//go:linkname Fn4424 github.com/mpyw/gophper-wasm/php/p224.Fn4424
func Fn4424(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn5354 github.com/mpyw/gophper-wasm/php/p260.Fn5354
func Fn5354(*base.Module,int32,int32)int32
//go:linkname Fn5430 github.com/mpyw/gophper-wasm/php/p100.Fn5430
func Fn5430(*base.Module,int32,int32,int32)int32
//go:linkname Fn5537 github.com/mpyw/gophper-wasm/php/p262.Fn5537
func Fn5537(*base.Module,int32)int32
//go:linkname Fn5841 github.com/mpyw/gophper-wasm/php/p170.Fn5841
func Fn5841(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn5842 github.com/mpyw/gophper-wasm/php/p231.Fn5842
func Fn5842(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn5843 github.com/mpyw/gophper-wasm/php/p157.Fn5843
func Fn5843(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn5851 github.com/mpyw/gophper-wasm/php/p272.Fn5851
func Fn5851(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn5895 github.com/mpyw/gophper-wasm/php/p192.Fn5895
func Fn5895(*base.Module,int32)int32
//go:linkname Fn6499 github.com/mpyw/gophper-wasm/php/p236.Fn6499
func Fn6499(*base.Module,int32,int32)int32
//go:linkname Fn6501 github.com/mpyw/gophper-wasm/php/p217.Fn6501
func Fn6501(*base.Module,int32,int32)int32
//go:linkname Fn6502 github.com/mpyw/gophper-wasm/php/p198.Fn6502
func Fn6502(*base.Module,int32,int32,int32,int32)
//go:linkname Fn6538 github.com/mpyw/gophper-wasm/php/p243.Fn6538
func Fn6538(*base.Module,int32,int32)
//go:linkname Fn6551 github.com/mpyw/gophper-wasm/php/p202.Fn6551
func Fn6551(*base.Module,int32,int32)
//go:linkname Fn6554 github.com/mpyw/gophper-wasm/php/p215.Fn6554
func Fn6554(*base.Module,int32,int64,int32,int32)int32
//go:linkname Fn7531 github.com/mpyw/gophper-wasm/php/p107.Fn7531
func Fn7531(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn8856 github.com/mpyw/gophper-wasm/php/p215.Fn8856
func Fn8856(*base.Module,int32,int32,int32)
//go:linkname Fn9452 github.com/mpyw/gophper-wasm/php/p270.Fn9452
func Fn9452(*base.Module,int32,int32,int32)
//go:linkname Fn9457 github.com/mpyw/gophper-wasm/php/p261.Fn9457
func Fn9457(*base.Module)int32
//go:linkname Fn9459 github.com/mpyw/gophper-wasm/php/p268.Fn9459
func Fn9459(*base.Module,int32)
//go:linkname Fn10879 github.com/mpyw/gophper-wasm/php/p272.Fn10879
func Fn10879(*base.Module,int32,int32)int32
//go:linkname Fn10881 github.com/mpyw/gophper-wasm/php/p273.Fn10881
func Fn10881(*base.Module,int32)int32
//go:linkname Fn10898 github.com/mpyw/gophper-wasm/php/p70.Fn10898
func Fn10898(*base.Module,int32,int32,int32,int32)
//go:linkname Fn11161 github.com/mpyw/gophper-wasm/php/p229.Fn11161
func Fn11161(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11185 github.com/mpyw/gophper-wasm/php/p244.Fn11185
func Fn11185(*base.Module)
//go:linkname Fn11186 github.com/mpyw/gophper-wasm/php/p152.Fn11186
func Fn11186(*base.Module,int32)
//go:linkname Fn11194 github.com/mpyw/gophper-wasm/php/p224.Fn11194
func Fn11194(*base.Module,int32,int32,int32,int32,int32,int32)
//go:linkname Fn11203 github.com/mpyw/gophper-wasm/php/p245.Fn11203
func Fn11203(*base.Module,int32,int32)int32
//go:linkname Fn11205 github.com/mpyw/gophper-wasm/php/p244.Fn11205
func Fn11205(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11207 github.com/mpyw/gophper-wasm/php/p153.Fn11207
func Fn11207(*base.Module,int32,int32)int32
//go:linkname Fn11238 github.com/mpyw/gophper-wasm/php/p262.Fn11238
func Fn11238(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11243 github.com/mpyw/gophper-wasm/php/p269.Fn11243
func Fn11243(*base.Module)int32
//go:linkname Fn11253 github.com/mpyw/gophper-wasm/php/p91.Fn11253
func Fn11253(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn11413 github.com/mpyw/gophper-wasm/php/p147.Fn11413
func Fn11413(*base.Module,int32)int32
//go:linkname Fn11415 github.com/mpyw/gophper-wasm/php/p226.Fn11415
func Fn11415(*base.Module,int32)
//go:linkname Fn11437 github.com/mpyw/gophper-wasm/php/p249.Fn11437
func Fn11437(*base.Module)int32
//go:linkname Fn11445 github.com/mpyw/gophper-wasm/php/p248.Fn11445
func Fn11445(*base.Module)int32
//go:linkname Fn11446 github.com/mpyw/gophper-wasm/php/p248.Fn11446
func Fn11446(*base.Module)int32
//go:linkname Fn11447 github.com/mpyw/gophper-wasm/php/p248.Fn11447
func Fn11447(*base.Module)int32
//go:linkname Fn11458 github.com/mpyw/gophper-wasm/php/p251.Fn11458
func Fn11458(*base.Module,int32)
//go:linkname Fn11462 github.com/mpyw/gophper-wasm/php/p29.Fn11462
func Fn11462(*base.Module,int32)int32
//go:linkname Fn11465 github.com/mpyw/gophper-wasm/php/p23.Fn11465
func Fn11465(*base.Module,int32,int32,int32)int32
//go:linkname Fn11467 github.com/mpyw/gophper-wasm/php/p247.Fn11467
func Fn11467(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11470 github.com/mpyw/gophper-wasm/php/p261.Fn11470
func Fn11470(*base.Module,int32,int32)int32
//go:linkname Fn11472 github.com/mpyw/gophper-wasm/php/p106.Fn11472
func Fn11472(*base.Module,int32,int32)int32
//go:linkname Fn11492 github.com/mpyw/gophper-wasm/php/p258.Fn11492
func Fn11492(*base.Module,int32,int32)int32
//go:linkname Fn11502 github.com/mpyw/gophper-wasm/php/p250.Fn11502
func Fn11502(*base.Module,int32,int32)
//go:linkname Fn11503 github.com/mpyw/gophper-wasm/php/p223.Fn11503
func Fn11503(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn11508 github.com/mpyw/gophper-wasm/php/p252.Fn11508
func Fn11508(*base.Module,int32,int32,int32)
//go:linkname Fn11511 github.com/mpyw/gophper-wasm/php/p266.Fn11511
func Fn11511(*base.Module,int32,int32,int32)
//go:linkname Fn11520 github.com/mpyw/gophper-wasm/php/p269.Fn11520
func Fn11520(*base.Module,int32,int32)int32
//go:linkname Fn11523 github.com/mpyw/gophper-wasm/php/p263.Fn11523
func Fn11523(*base.Module,int32,int32)int32
//go:linkname Fn11526 github.com/mpyw/gophper-wasm/php/p269.Fn11526
func Fn11526(*base.Module,int32,int32,int32)int32
//go:linkname Fn11529 github.com/mpyw/gophper-wasm/php/p266.Fn11529
func Fn11529(*base.Module,int32,int32)float64
//go:linkname Fn11533 github.com/mpyw/gophper-wasm/php/p264.Fn11533
func Fn11533(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11538 github.com/mpyw/gophper-wasm/php/p270.Fn11538
func Fn11538(*base.Module,int32,int32,int32)int32
//go:linkname Fn11541 github.com/mpyw/gophper-wasm/php/p160.Fn11541
func Fn11541(*base.Module,int32)int32
//go:linkname Fn11542 github.com/mpyw/gophper-wasm/php/p206.Fn11542
func Fn11542(*base.Module,int32,int32,int32)int32
//go:linkname Fn11543 github.com/mpyw/gophper-wasm/php/p118.Fn11543
func Fn11543(*base.Module,int32)int32
//go:linkname Fn11565 github.com/mpyw/gophper-wasm/php/p270.Fn11565
func Fn11565(*base.Module,int32,int64)
//go:linkname Fn11567 github.com/mpyw/gophper-wasm/php/p270.Fn11567
func Fn11567(*base.Module,int32,int32)
//go:linkname Fn11570 github.com/mpyw/gophper-wasm/php/p269.Fn11570
func Fn11570(*base.Module,int32,int32)
//go:linkname Fn11603 github.com/mpyw/gophper-wasm/php/p264.Fn11603
func Fn11603(*base.Module,int32)
//go:linkname Fn11608 github.com/mpyw/gophper-wasm/php/p256.Fn11608
func Fn11608(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11616 github.com/mpyw/gophper-wasm/php/p265.Fn11616
func Fn11616(*base.Module,int32,int64)
//go:linkname Fn11618 github.com/mpyw/gophper-wasm/php/p265.Fn11618
func Fn11618(*base.Module,int32)
//go:linkname Fn11619 github.com/mpyw/gophper-wasm/php/p263.Fn11619
func Fn11619(*base.Module,int32,int32)
//go:linkname Fn11631 github.com/mpyw/gophper-wasm/php/p250.Fn11631
func Fn11631(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn11972 github.com/mpyw/gophper-wasm/php/p215.Fn11972
func Fn11972(*base.Module,int32,int32,int64,int32)int32
//go:linkname Fn11991 github.com/mpyw/gophper-wasm/php/p263.Fn11991
func Fn11991(*base.Module,int32,int64,int32,int32)int32
//go:linkname Fn12010 github.com/mpyw/gophper-wasm/php/p250.Fn12010
func Fn12010(*base.Module)int32
//go:linkname Fn12023 github.com/mpyw/gophper-wasm/php/p243.Fn12023
func Fn12023(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn12039 github.com/mpyw/gophper-wasm/php/p271.Fn12039
func Fn12039(*base.Module,int32,int32,int32)int32
//go:linkname Fn12055 github.com/mpyw/gophper-wasm/php/p271.Fn12055
func Fn12055(*base.Module,int32)
//go:linkname Fn12070 github.com/mpyw/gophper-wasm/php/p249.Fn12070
func Fn12070(*base.Module,int32,int32)
//go:linkname Fn12081 github.com/mpyw/gophper-wasm/php/p267.Fn12081
func Fn12081(*base.Module)
//go:linkname Fn12086 github.com/mpyw/gophper-wasm/php/p272.Fn12086
func Fn12086(*base.Module,int32)
//go:linkname Fn12087 github.com/mpyw/gophper-wasm/php/p236.Fn12087
func Fn12087(*base.Module,int32)int32
//go:linkname Fn12090 github.com/mpyw/gophper-wasm/php/p267.Fn12090
func Fn12090(*base.Module,int32,int32)
//go:linkname Fn12092 github.com/mpyw/gophper-wasm/php/p229.Fn12092
func Fn12092(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn12277 github.com/mpyw/gophper-wasm/php/p150.Fn12277
func Fn12277(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn12278 github.com/mpyw/gophper-wasm/php/p259.Fn12278
func Fn12278(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn12279 github.com/mpyw/gophper-wasm/php/p272.Fn12279
func Fn12279(*base.Module)
//go:linkname Fn12284 github.com/mpyw/gophper-wasm/php/p234.Fn12284
func Fn12284(*base.Module,int32,int32,int32)int32
//go:linkname Fn12339 github.com/mpyw/gophper-wasm/php/p257.Fn12339
func Fn12339(*base.Module,int32,int32,int32,int32)
//go:linkname Fn12346 github.com/mpyw/gophper-wasm/php/p207.Fn12346
func Fn12346(*base.Module,int32,int32,int32,int32)
//go:linkname Fn12347 github.com/mpyw/gophper-wasm/php/p270.Fn12347
func Fn12347(*base.Module,int32,int32,int32,int32)
//go:linkname Fn12350 github.com/mpyw/gophper-wasm/php/p229.Fn12350
func Fn12350(*base.Module,int32,int32,int32)int32
//go:linkname Fn13207 github.com/mpyw/gophper-wasm/php/p178.Fn13207
func Fn13207(*base.Module,int32)
//go:linkname Fn13225 github.com/mpyw/gophper-wasm/php/p242.Fn13225
func Fn13225(*base.Module,int32,int32)
//go:linkname Fn13227 github.com/mpyw/gophper-wasm/php/p91.Fn13227
func Fn13227(*base.Module,int32)int32
//go:linkname Fn13251 github.com/mpyw/gophper-wasm/php/p214.Fn13251
func Fn13251(*base.Module,int32,int32,int32)int32
//go:linkname Fn13254 github.com/mpyw/gophper-wasm/php/p193.Fn13254
func Fn13254(*base.Module)int32
//go:linkname Fn13257 github.com/mpyw/gophper-wasm/php/p252.Fn13257
func Fn13257(*base.Module,int32)int32
//go:linkname Fn13258 github.com/mpyw/gophper-wasm/php/p248.Fn13258
func Fn13258(*base.Module,int32)int32
//go:linkname Fn13262 github.com/mpyw/gophper-wasm/php/p220.Fn13262
func Fn13262(*base.Module,int32,int32,int32)int32
//go:linkname Fn13263 github.com/mpyw/gophper-wasm/php/p264.Fn13263
func Fn13263(*base.Module,int32)
//go:linkname Fn13279 github.com/mpyw/gophper-wasm/php/p55.Fn13279
func Fn13279(*base.Module,int32)int32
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
//go:linkname Fn13315 github.com/mpyw/gophper-wasm/php/p177.Fn13315
func Fn13315(*base.Module,int32)
//go:linkname Fn13340 github.com/mpyw/gophper-wasm/php/p154.Fn13340
func Fn13340(*base.Module,int32,int32,int32,int32)
//go:linkname Fn13341 github.com/mpyw/gophper-wasm/php/p261.Fn13341
func Fn13341(*base.Module,int32,int32,int32)
//go:linkname Fn13344 github.com/mpyw/gophper-wasm/php/p201.Fn13344
func Fn13344(*base.Module,int32)int32
//go:linkname Fn13345 github.com/mpyw/gophper-wasm/php/p183.Fn13345
func Fn13345(*base.Module,int32,int32)int32
//go:linkname Fn13505 github.com/mpyw/gophper-wasm/php/p236.Fn13505
func Fn13505(*base.Module,int32,int32,int32)int32
//go:linkname Fn13539 github.com/mpyw/gophper-wasm/php/p220.Fn13539
func Fn13539(*base.Module,int32)int32
//go:linkname Fn13571 github.com/mpyw/gophper-wasm/php/p267.Fn13571
func Fn13571(*base.Module,int32,int32)int32
//go:linkname Fn13592 github.com/mpyw/gophper-wasm/php/p267.Fn13592
func Fn13592(*base.Module,int32,int32)int32
//go:linkname Fn13596 github.com/mpyw/gophper-wasm/php/p232.Fn13596
func Fn13596(*base.Module,int32)
//go:linkname Fn13598 github.com/mpyw/gophper-wasm/php/p265.Fn13598
func Fn13598(*base.Module,int32,int32)
//go:linkname Fn13602 github.com/mpyw/gophper-wasm/php/p261.Fn13602
func Fn13602(*base.Module,int32)int32
//go:linkname Fn13637 github.com/mpyw/gophper-wasm/php/p163.Fn13637
func Fn13637(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn13641 github.com/mpyw/gophper-wasm/php/p182.Fn13641
func Fn13641(*base.Module,int32,int32)int64
//go:linkname Fn13644 github.com/mpyw/gophper-wasm/php/p270.Fn13644
func Fn13644(*base.Module,int32)
//go:linkname Fn13654 github.com/mpyw/gophper-wasm/php/p233.Fn13654
func Fn13654(*base.Module,int32)float64
//go:linkname Fn13655 github.com/mpyw/gophper-wasm/php/p178.Fn13655
func Fn13655(*base.Module,int32)int32
//go:linkname Fn13685 github.com/mpyw/gophper-wasm/php/p153.Fn13685
func Fn13685(*base.Module,int32,int32)int32
//go:linkname Fn13743 github.com/mpyw/gophper-wasm/php/p249.Fn13743
func Fn13743(*base.Module,int32,int32,int32)int32
//go:linkname Fn13772 github.com/mpyw/gophper-wasm/php/p271.Fn13772
func Fn13772(*base.Module,int32)int64
//go:linkname Fn13802 github.com/mpyw/gophper-wasm/php/p269.Fn13802
func Fn13802(*base.Module,int32)
//go:linkname Fn13803 github.com/mpyw/gophper-wasm/php/p257.Fn13803
func Fn13803(*base.Module,int32)
//go:linkname Fn13804 github.com/mpyw/gophper-wasm/php/p256.Fn13804
func Fn13804(*base.Module,int32)
//go:linkname Fn13807 github.com/mpyw/gophper-wasm/php/p253.Fn13807
func Fn13807(*base.Module,int32)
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
//go:linkname Fn14042 github.com/mpyw/gophper-wasm/php/p200.Fn14042
func Fn14042(*base.Module,int32)int32
//go:linkname Fn14064 github.com/mpyw/gophper-wasm/php/p111.Fn14064
func Fn14064(*base.Module,int32,int32,int32)int32
//go:linkname Fn14066 github.com/mpyw/gophper-wasm/php/p180.Fn14066
func Fn14066(*base.Module,int32,int32)int32
//go:linkname Fn14405 github.com/mpyw/gophper-wasm/php/p102.Fn14405
func Fn14405(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn14413 github.com/mpyw/gophper-wasm/php/p33.Fn14413
func Fn14413(*base.Module,int32)int32
//go:linkname Fn14528 github.com/mpyw/gophper-wasm/php/p254.Fn14528
func Fn14528(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn14607 github.com/mpyw/gophper-wasm/php/p271.Fn14607
func Fn14607(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn14611 github.com/mpyw/gophper-wasm/php/p271.Fn14611
func Fn14611(*base.Module,int32,int32,int32,int32)
//go:linkname Fn14676 github.com/mpyw/gophper-wasm/php/p263.Fn14676
func Fn14676(*base.Module,int32,int32,int32)
//go:linkname Fn15043 github.com/mpyw/gophper-wasm/php/p195.Fn15043
func Fn15043(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn15074 github.com/mpyw/gophper-wasm/php/p266.Fn15074
func Fn15074(*base.Module,int32,int32)int32
//go:linkname Fn15086 github.com/mpyw/gophper-wasm/php/p269.Fn15086
func Fn15086(*base.Module,int32,int32,int32)
//go:linkname Fn15198 github.com/mpyw/gophper-wasm/php/p16.Fn15198
func Fn15198(*base.Module,int32,int32)
//go:linkname Fn15201 github.com/mpyw/gophper-wasm/php/p165.Fn15201
func Fn15201(*base.Module,int32)
//go:linkname Fn15223 github.com/mpyw/gophper-wasm/php/p197.Fn15223
func Fn15223(*base.Module,int32)
//go:linkname Fn15226 github.com/mpyw/gophper-wasm/php/p16.Fn15226
func Fn15226(*base.Module,int32)
//go:linkname Fn15232 github.com/mpyw/gophper-wasm/php/p243.Fn15232
func Fn15232(*base.Module,int32)
//go:linkname Fn15233 github.com/mpyw/gophper-wasm/php/p16.Fn15233
func Fn15233(*base.Module,int32)
//go:linkname Fn15273 github.com/mpyw/gophper-wasm/php/p258.Fn15273
func Fn15273(*base.Module,int32)
//go:linkname Fn15278 github.com/mpyw/gophper-wasm/php/p255.Fn15278
func Fn15278(*base.Module,int32,int32,int32)
//go:linkname Fn15280 github.com/mpyw/gophper-wasm/php/p238.Fn15280
func Fn15280(*base.Module,int32)int32
//go:linkname Fn15281 github.com/mpyw/gophper-wasm/php/p227.Fn15281
func Fn15281(*base.Module,int32,int32)
//go:linkname Fn15290 github.com/mpyw/gophper-wasm/php/p151.Fn15290
func Fn15290(*base.Module,int32)
//go:linkname Fn15353 github.com/mpyw/gophper-wasm/php/p231.Fn15353
func Fn15353(*base.Module,int32,int32,int32)int32
//go:linkname Fn15361 github.com/mpyw/gophper-wasm/php/p205.Fn15361
func Fn15361(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn15365 github.com/mpyw/gophper-wasm/php/p251.Fn15365
func Fn15365(*base.Module,int32)int32
//go:linkname Fn15378 github.com/mpyw/gophper-wasm/php/p208.Fn15378
func Fn15378(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn15383 github.com/mpyw/gophper-wasm/php/p258.Fn15383
func Fn15383(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn15399 github.com/mpyw/gophper-wasm/php/p214.Fn15399
func Fn15399(*base.Module,int32,int32)int32
//go:linkname Fn15424 github.com/mpyw/gophper-wasm/php/p252.Fn15424
func Fn15424(*base.Module,int32,int32)
//go:linkname Fn15581 github.com/mpyw/gophper-wasm/php/p267.Fn15581
func Fn15581(*base.Module,int32,int32)int32
//go:linkname Fn15762 github.com/mpyw/gophper-wasm/php/p126.Fn15762
func Fn15762(*base.Module,int32,int32,int32)int32
//go:linkname Fn15763 github.com/mpyw/gophper-wasm/php/p224.Fn15763
func Fn15763(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn15764 github.com/mpyw/gophper-wasm/php/p256.Fn15764
func Fn15764(*base.Module,int32,int32)
//go:linkname Fn16135 github.com/mpyw/gophper-wasm/php/p184.Fn16135
func Fn16135(*base.Module,int32,int32)
//go:linkname Fn16139 github.com/mpyw/gophper-wasm/php/p269.Fn16139
func Fn16139(*base.Module,int32,int32)
//go:linkname Fn16141 github.com/mpyw/gophper-wasm/php/p228.Fn16141
func Fn16141(*base.Module,int32)
//go:linkname Fn16142 github.com/mpyw/gophper-wasm/php/p232.Fn16142
func Fn16142(*base.Module,int32)
//go:linkname Fn16145 github.com/mpyw/gophper-wasm/php/p226.Fn16145
func Fn16145(*base.Module,int32,int32)
//go:linkname Fn16150 github.com/mpyw/gophper-wasm/php/p240.Fn16150
func Fn16150(*base.Module,int32)int32
//go:linkname Fn16152 github.com/mpyw/gophper-wasm/php/p170.Fn16152
func Fn16152(*base.Module,float64)int32
//go:linkname Fn16153 github.com/mpyw/gophper-wasm/php/p241.Fn16153
func Fn16153(*base.Module,int32)int32
//go:linkname Fn16157 github.com/mpyw/gophper-wasm/php/p247.Fn16157
func Fn16157(*base.Module,int32)
//go:linkname Fn16160 github.com/mpyw/gophper-wasm/php/p205.Fn16160
func Fn16160(*base.Module,int32,int32)int32
//go:linkname Fn16161 github.com/mpyw/gophper-wasm/php/p213.Fn16161
func Fn16161(*base.Module,int32,int32)int32
//go:linkname Fn16163 github.com/mpyw/gophper-wasm/php/p262.Fn16163
func Fn16163(*base.Module,int32)int32
//go:linkname Fn16239 github.com/mpyw/gophper-wasm/php/p192.Fn16239
func Fn16239(*base.Module,int32,int32)int32
//go:linkname Fn16244 github.com/mpyw/gophper-wasm/php/p270.Fn16244
func Fn16244(*base.Module,int32,int32)int32
//go:linkname Fn16899 github.com/mpyw/gophper-wasm/php/p256.Fn16899
func Fn16899(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn17040 github.com/mpyw/gophper-wasm/php/p270.Fn17040
func Fn17040(*base.Module,int32,int32)int32
//go:linkname Fn17048 github.com/mpyw/gophper-wasm/php/p266.Fn17048
func Fn17048(*base.Module,int32,int32)int32
//go:linkname Fn17052 github.com/mpyw/gophper-wasm/php/p267.Fn17052
func Fn17052(*base.Module,int32)
//go:linkname Fn17054 github.com/mpyw/gophper-wasm/php/p271.Fn17054
func Fn17054(*base.Module,int32)int32
//go:linkname Fn17078 github.com/mpyw/gophper-wasm/php/p86.Fn17078
func Fn17078(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn17080 github.com/mpyw/gophper-wasm/php/p272.Fn17080
func Fn17080(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn17094 github.com/mpyw/gophper-wasm/php/p271.Fn17094
func Fn17094(*base.Module,int32,int32)
//go:linkname Fn17099 github.com/mpyw/gophper-wasm/php/p268.Fn17099
func Fn17099(*base.Module,int32)int32
//go:linkname Fn17123 github.com/mpyw/gophper-wasm/php/p272.Fn17123
func Fn17123(*base.Module,int32,int32)int32
//go:linkname Fn17140 github.com/mpyw/gophper-wasm/php/p272.Fn17140
func Fn17140(*base.Module,int32)
//go:linkname Fn17196 github.com/mpyw/gophper-wasm/php/p236.Fn17196
func Fn17196(*base.Module,int32,int32,int32,int32)
//go:linkname Fn17237 github.com/mpyw/gophper-wasm/php/p270.Fn17237
func Fn17237(*base.Module,int32,int32,int32)int32
//go:linkname Fn17239 github.com/mpyw/gophper-wasm/php/p270.Fn17239
func Fn17239(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn17486 github.com/mpyw/gophper-wasm/php/p265.Fn17486
func Fn17486(*base.Module,int32,int64,int32,int32)int32
//go:linkname Fn17487 github.com/mpyw/gophper-wasm/php/p271.Fn17487
func Fn17487(*base.Module,int32,int32)int32
//go:linkname Fn17490 github.com/mpyw/gophper-wasm/php/p144.Fn17490
func Fn17490(*base.Module,int32,int32)int32
//go:linkname Fn17866 github.com/mpyw/gophper-wasm/php/p260.Fn17866
func Fn17866(*base.Module,int32,int32,int32)int32
//go:linkname Fn17890 github.com/mpyw/gophper-wasm/php/p263.Fn17890
func Fn17890(*base.Module,int32)
//go:linkname Fn17903 github.com/mpyw/gophper-wasm/php/p108.Fn17903
func Fn17903(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn17917 github.com/mpyw/gophper-wasm/php/p272.Fn17917
func Fn17917(*base.Module)int32
//go:linkname Fn17928 github.com/mpyw/gophper-wasm/php/p74.Fn17928
func Fn17928(*base.Module)
//go:linkname Fn17929 github.com/mpyw/gophper-wasm/php/p74.Fn17929
func Fn17929(*base.Module,int32,int32,int32)
//go:linkname Fn17930 github.com/mpyw/gophper-wasm/php/p74.Fn17930
func Fn17930(*base.Module,int32,int32,int32,int32)
//go:linkname Fn17932 github.com/mpyw/gophper-wasm/php/p268.Fn17932
func Fn17932(*base.Module)int32
//go:linkname Fn17933 github.com/mpyw/gophper-wasm/php/p223.Fn17933
func Fn17933(*base.Module)int32
//go:linkname Fn17935 github.com/mpyw/gophper-wasm/php/p262.Fn17935
func Fn17935(*base.Module)int32
//go:linkname Fn18031 github.com/mpyw/gophper-wasm/php/p158.Fn18031
func Fn18031(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn18034 github.com/mpyw/gophper-wasm/php/p253.Fn18034
func Fn18034(*base.Module,int32,int32)int32
//go:linkname Fn18036 github.com/mpyw/gophper-wasm/php/p169.Fn18036
func Fn18036(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn18070 github.com/mpyw/gophper-wasm/php/p242.Fn18070
func Fn18070(*base.Module,int32)int32
//go:linkname Fn18080 github.com/mpyw/gophper-wasm/php/p271.Fn18080
func Fn18080(*base.Module,int32)int32
//go:linkname Fn18082 github.com/mpyw/gophper-wasm/php/p270.Fn18082
func Fn18082(*base.Module,int32)int32
//go:linkname Fn18566 github.com/mpyw/gophper-wasm/php/p256.Fn18566
func Fn18566(*base.Module)int32
//go:linkname Fn18567 github.com/mpyw/gophper-wasm/php/p272.Fn18567
func Fn18567(*base.Module,int32,int32)int32
//go:linkname Fn18570 github.com/mpyw/gophper-wasm/php/p265.Fn18570
func Fn18570(*base.Module,int32)
//go:linkname Fn18622 github.com/mpyw/gophper-wasm/php/p261.Fn18622
func Fn18622(*base.Module,int32)
//go:linkname Fn18625 github.com/mpyw/gophper-wasm/php/p272.Fn18625
func Fn18625(*base.Module,int32)int32
//go:linkname Fn18649 github.com/mpyw/gophper-wasm/php/p126.Fn18649
func Fn18649(*base.Module,int32,int32,int32)int32
//go:linkname Fn18653 github.com/mpyw/gophper-wasm/php/p222.Fn18653
func Fn18653(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn18829 github.com/mpyw/gophper-wasm/php/p267.Fn18829
func Fn18829(*base.Module,int32,int32,int32)
//go:linkname Fn18843 github.com/mpyw/gophper-wasm/php/p269.Fn18843
func Fn18843(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn18897 github.com/mpyw/gophper-wasm/php/p218.Fn18897
func Fn18897(*base.Module,int32,int32)int32
//go:linkname Fn18902 github.com/mpyw/gophper-wasm/php/p211.Fn18902
func Fn18902(*base.Module,int32,int32)int32
//go:linkname Fn18915 github.com/mpyw/gophper-wasm/php/p267.Fn18915
func Fn18915(*base.Module,int32,int32)int32
//go:linkname Fn18917 github.com/mpyw/gophper-wasm/php/p267.Fn18917
func Fn18917(*base.Module,int32,int32,int32)int32
//go:linkname Fn19058 github.com/mpyw/gophper-wasm/php/p272.Fn19058
func Fn19058(*base.Module,int32)int32
//go:linkname Fn19064 github.com/mpyw/gophper-wasm/php/p158.Fn19064
func Fn19064(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn19065 github.com/mpyw/gophper-wasm/php/p239.Fn19065
func Fn19065(*base.Module,int32)int32
//go:linkname Fn19091 github.com/mpyw/gophper-wasm/php/p273.Fn19091
func Fn19091(*base.Module,int32)
//go:linkname Fn19386 github.com/mpyw/gophper-wasm/php/p269.Fn19386
func Fn19386(*base.Module,int32,int32)int32
//go:linkname Fn19435 github.com/mpyw/gophper-wasm/php/p271.Fn19435
func Fn19435(*base.Module)int32
//go:linkname Fn19448 github.com/mpyw/gophper-wasm/php/p74.Fn19448
func Fn19448(*base.Module,int32,int32)int32
//go:linkname Fn19451 github.com/mpyw/gophper-wasm/php/p255.Fn19451
func Fn19451(*base.Module,int32,int32)
//go:linkname Fn20012 github.com/mpyw/gophper-wasm/php/p241.Fn20012
func Fn20012(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn20172 github.com/mpyw/gophper-wasm/php/p210.Fn20172
func Fn20172(*base.Module,int32,int32)
//go:linkname Fn20205 github.com/mpyw/gophper-wasm/php/p148.Fn20205
func Fn20205(*base.Module,int32,int32,int32,int32)
//go:linkname Fn21862 github.com/mpyw/gophper-wasm/php/p251.Fn21862
func Fn21862(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn22857 github.com/mpyw/gophper-wasm/php/p25.Fn22857
func Fn22857(*base.Module)int32
//go:linkname Fn22859 github.com/mpyw/gophper-wasm/php/p226.Fn22859
func Fn22859(*base.Module,int64)int32
//go:linkname Fn22872 github.com/mpyw/gophper-wasm/php/p25.Fn22872
func Fn22872(*base.Module,int32,int64)int32
//go:linkname Fn22901 github.com/mpyw/gophper-wasm/php/p78.Fn22901
func Fn22901(*base.Module,int32)int32
//go:linkname Fn22907 github.com/mpyw/gophper-wasm/php/p252.Fn22907
func Fn22907(*base.Module,int32)int32
//go:linkname Fn22922 github.com/mpyw/gophper-wasm/php/p241.Fn22922
func Fn22922(*base.Module,int32,int32)int32
//go:linkname Fn22924 github.com/mpyw/gophper-wasm/php/p222.Fn22924
func Fn22924(*base.Module,int32)int32
//go:linkname Fn22962 github.com/mpyw/gophper-wasm/php/p255.Fn22962
func Fn22962(*base.Module,int32)
//go:linkname Fn22992 github.com/mpyw/gophper-wasm/php/p179.Fn22992
func Fn22992(*base.Module,int32,int32,int64,int32)int32
//go:linkname Fn23003 github.com/mpyw/gophper-wasm/php/p256.Fn23003
func Fn23003(*base.Module,int32)
//go:linkname Fn23042 github.com/mpyw/gophper-wasm/php/p270.Fn23042
func Fn23042(*base.Module,int32,int32,int32)int32
//go:linkname Fn23073 github.com/mpyw/gophper-wasm/php/p113.Fn23073
func Fn23073(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn23098 github.com/mpyw/gophper-wasm/php/p253.Fn23098
func Fn23098(*base.Module,int32)int32
//go:linkname Fn23113 github.com/mpyw/gophper-wasm/php/p227.Fn23113
func Fn23113(*base.Module,int32,int32)
//go:linkname Fn23123 github.com/mpyw/gophper-wasm/php/p241.Fn23123
func Fn23123(*base.Module,int32)
//go:linkname Fn23186 github.com/mpyw/gophper-wasm/php/p222.Fn23186
func Fn23186(*base.Module,int32,int64)int32
//go:linkname Fn23310 github.com/mpyw/gophper-wasm/php/p225.Fn23310
func Fn23310(*base.Module,int32,int32,int32)
//go:linkname Fn23607 github.com/mpyw/gophper-wasm/php/p226.Fn23607
func Fn23607(*base.Module,int32,int32)
//go:linkname Fn23698 github.com/mpyw/gophper-wasm/php/p189.Fn23698
func Fn23698(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn25462 github.com/mpyw/gophper-wasm/php/p251.Fn25462
func Fn25462(*base.Module,int32,int32)
//go:linkname Fn25467 github.com/mpyw/gophper-wasm/php/p181.Fn25467
func Fn25467(*base.Module,int32,int32)
//go:linkname Fn25566 github.com/mpyw/gophper-wasm/php/p270.Fn25566
func Fn25566(*base.Module,int32,int32)
//go:linkname Fn26098 github.com/mpyw/gophper-wasm/php/p268.Fn26098
func Fn26098(*base.Module,int32,int32,int32,int32)
//go:linkname Fn26782 github.com/mpyw/gophper-wasm/php/p269.Fn26782
func Fn26782(*base.Module,int32)int32
//go:linkname Fn26783 github.com/mpyw/gophper-wasm/php/p206.Fn26783
func Fn26783(*base.Module,int32,int32,int32,int32,int32,int32)
//go:linkname Fn26788 github.com/mpyw/gophper-wasm/php/p102.Fn26788
func Fn26788(*base.Module,int32,int32,int32,int32,int32,int32)
//go:linkname Fn26793 github.com/mpyw/gophper-wasm/php/p237.Fn26793
func Fn26793(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn29653 github.com/mpyw/gophper-wasm/php/p261.Fn29653
func Fn29653(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn30746 github.com/mpyw/gophper-wasm/php/p272.Fn30746
func Fn30746(*base.Module,int32,int32)
//go:linkname Fn31947 github.com/mpyw/gophper-wasm/php/p266.Fn31947
func Fn31947(*base.Module,int32,int32)int32
//go:linkname Fn31949 github.com/mpyw/gophper-wasm/php/p266.Fn31949
func Fn31949(*base.Module,int32,int32)int32
//go:linkname Fn32044 github.com/mpyw/gophper-wasm/php/p213.Fn32044
func Fn32044(*base.Module,int32)int32
//go:linkname Fn32068 github.com/mpyw/gophper-wasm/php/p272.Fn32068
func Fn32068(*base.Module,int32)int32
//go:linkname Fn32081 github.com/mpyw/gophper-wasm/php/p248.Fn32081
func Fn32081(*base.Module,int32,int32)
//go:linkname Fn32253 github.com/mpyw/gophper-wasm/php/p266.Fn32253
func Fn32253(*base.Module,int32)int32
//go:linkname Fn32268 github.com/mpyw/gophper-wasm/php/p258.Fn32268
func Fn32268(*base.Module,int32,int32,int32)int32
//go:linkname Fn32269 github.com/mpyw/gophper-wasm/php/p152.Fn32269
func Fn32269(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn32375 github.com/mpyw/gophper-wasm/php/p179.Fn32375
func Fn32375(*base.Module,int32,int32)
//go:linkname Fn32451 github.com/mpyw/gophper-wasm/php/p159.Fn32451
func Fn32451(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn33742 github.com/mpyw/gophper-wasm/php/p272.Fn33742
func Fn33742(*base.Module,int32)
//go:linkname Fn34278 github.com/mpyw/gophper-wasm/php/p208.Fn34278
func Fn34278(*base.Module,int32)int32
//go:linkname Fn34280 github.com/mpyw/gophper-wasm/php/p266.Fn34280
func Fn34280(*base.Module,int32)
//go:linkname Fn35373 github.com/mpyw/gophper-wasm/php/p252.Fn35373
func Fn35373(*base.Module,int32)int32
//go:linkname Fn35382 github.com/mpyw/gophper-wasm/php/p157.Fn35382
func Fn35382(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn35384 github.com/mpyw/gophper-wasm/php/p155.Fn35384
func Fn35384(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn35439 github.com/mpyw/gophper-wasm/php/p246.Fn35439
func Fn35439(*base.Module,int32,int32)int32
//go:linkname Fn35502 github.com/mpyw/gophper-wasm/php/p167.Fn35502
func Fn35502(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn35503 github.com/mpyw/gophper-wasm/php/p267.Fn35503
func Fn35503(*base.Module,int32)
//go:linkname Fn35508 github.com/mpyw/gophper-wasm/php/p167.Fn35508
func Fn35508(*base.Module,int32,int32,int32)int32
//go:linkname Fn35521 github.com/mpyw/gophper-wasm/php/p267.Fn35521
func Fn35521(*base.Module,int32)int32
//go:linkname Fn35527 github.com/mpyw/gophper-wasm/php/p268.Fn35527
func Fn35527(*base.Module,int32,int32)int32
//go:linkname Fn35529 github.com/mpyw/gophper-wasm/php/p252.Fn35529
func Fn35529(*base.Module,int32,int32)int32
//go:linkname Fn35555 github.com/mpyw/gophper-wasm/php/p244.Fn35555
func Fn35555(*base.Module,int32,int32,int32)
//go:linkname Fn35560 github.com/mpyw/gophper-wasm/php/p264.Fn35560
func Fn35560(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn35561 github.com/mpyw/gophper-wasm/php/p261.Fn35561
func Fn35561(*base.Module,int32,int32)
//go:linkname Fn35776 github.com/mpyw/gophper-wasm/php/p271.Fn35776
func Fn35776(*base.Module,int32,int32,int32)
//go:linkname Fn35780 github.com/mpyw/gophper-wasm/php/p265.Fn35780
func Fn35780(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn37099 github.com/mpyw/gophper-wasm/php/p235.Fn37099
func Fn37099(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn37140 github.com/mpyw/gophper-wasm/php/p258.Fn37140
func Fn37140(*base.Module,int32)int32
//go:linkname Fn37790 github.com/mpyw/gophper-wasm/php/p269.Fn37790
func Fn37790(*base.Module,int32,int32,int32,int32)
//go:linkname Fn37874 github.com/mpyw/gophper-wasm/php/p273.Fn37874
func Fn37874(*base.Module,float32)float32
//go:linkname Fn37887 github.com/mpyw/gophper-wasm/php/p143.Fn37887
func Fn37887(*base.Module,float64,float64)float64
//go:linkname Fn37920 github.com/mpyw/gophper-wasm/php/p226.Fn37920
func Fn37920(*base.Module,int32)int32
//go:linkname Fn37921 github.com/mpyw/gophper-wasm/php/p270.Fn37921
func Fn37921(*base.Module,int32)
//go:linkname Fn37981 github.com/mpyw/gophper-wasm/php/p263.Fn37981
func Fn37981(*base.Module,int32,int32,int32)int32
//go:linkname Fn37982 github.com/mpyw/gophper-wasm/php/p223.Fn37982
func Fn37982(*base.Module,int32,int32,int32)int32
//go:linkname Fn37983 github.com/mpyw/gophper-wasm/php/p267.Fn37983
func Fn37983(*base.Module,int32,int32,int32)int32
//go:linkname Fn37985 github.com/mpyw/gophper-wasm/php/p223.Fn37985
func Fn37985(*base.Module,int32,int32)int32
//go:linkname Fn37988 github.com/mpyw/gophper-wasm/php/p182.Fn37988
func Fn37988(*base.Module,int32,int32)int32
//go:linkname Fn37990 github.com/mpyw/gophper-wasm/php/p265.Fn37990
func Fn37990(*base.Module,int32,int32)int32
//go:linkname Fn37992 github.com/mpyw/gophper-wasm/php/p249.Fn37992
func Fn37992(*base.Module,int32,int32)int32
//go:linkname Fn37997 github.com/mpyw/gophper-wasm/php/p172.Fn37997
func Fn37997(*base.Module,int32)int32
//go:linkname Fn38005 github.com/mpyw/gophper-wasm/php/p247.Fn38005
func Fn38005(*base.Module,int32,int32)int32
//go:linkname Fn38022 github.com/mpyw/gophper-wasm/php/p67.Fn38022
func Fn38022(*base.Module,int32)int32
//go:linkname Fn38023 github.com/mpyw/gophper-wasm/php/p130.Fn38023
func Fn38023(*base.Module,int32)
//go:linkname Fn38025 github.com/mpyw/gophper-wasm/php/p155.Fn38025
func Fn38025(*base.Module,int32,int32)int32
