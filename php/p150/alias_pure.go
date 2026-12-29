//go:build !arm64 && !amd64

package p150
import(base"github.com/mpyw/gophper-wasm/php/base"
_"unsafe"
)
//go:linkname Fn166 github.com/mpyw/gophper-wasm/php/p250.Fn166
func Fn166(*base.Module)int32
//go:linkname Fn323 github.com/mpyw/gophper-wasm/php/p155.Fn323
func Fn323(*base.Module,int32,float64,float64,float64,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn359 github.com/mpyw/gophper-wasm/php/p242.Fn359
func Fn359(*base.Module,int64,int32)int32
//go:linkname Fn368 github.com/mpyw/gophper-wasm/php/p273.Fn368
func Fn368(*base.Module)int32
//go:linkname Fn369 github.com/mpyw/gophper-wasm/php/p271.Fn369
func Fn369(*base.Module,int32)
//go:linkname Fn376 github.com/mpyw/gophper-wasm/php/p273.Fn376
func Fn376(*base.Module)int32
//go:linkname Fn377 github.com/mpyw/gophper-wasm/php/p271.Fn377
func Fn377(*base.Module,int32)
//go:linkname Fn391 github.com/mpyw/gophper-wasm/php/p181.Fn391
func Fn391(*base.Module,int32,int64)
//go:linkname Fn1044 github.com/mpyw/gophper-wasm/php/p248.Fn1044
func Fn1044(*base.Module,int32,int32)int32
//go:linkname Fn2686 github.com/mpyw/gophper-wasm/php/p268.Fn2686
func Fn2686(*base.Module,int32,int32)int32
//go:linkname Fn2711 github.com/mpyw/gophper-wasm/php/p212.Fn2711
func Fn2711(*base.Module,int32,int32)int32
//go:linkname Fn2712 github.com/mpyw/gophper-wasm/php/p223.Fn2712
func Fn2712(*base.Module,int32,int32)int32
//go:linkname Fn2785 github.com/mpyw/gophper-wasm/php/p241.Fn2785
func Fn2785(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn3096 github.com/mpyw/gophper-wasm/php/p266.Fn3096
func Fn3096(*base.Module,int32)
//go:linkname Fn3101 github.com/mpyw/gophper-wasm/php/p272.Fn3101
func Fn3101(*base.Module,int32,int32)
//go:linkname Fn3150 github.com/mpyw/gophper-wasm/php/p259.Fn3150
func Fn3150(*base.Module,int32,int32)
//go:linkname Fn4864 github.com/mpyw/gophper-wasm/php/p171.Fn4864
func Fn4864(*base.Module,int32,int32)int32
//go:linkname Fn5833 github.com/mpyw/gophper-wasm/php/p273.Fn5833
func Fn5833(*base.Module,int32,int32)int32
//go:linkname Fn5851 github.com/mpyw/gophper-wasm/php/p272.Fn5851
func Fn5851(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn5868 github.com/mpyw/gophper-wasm/php/p175.Fn5868
func Fn5868(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn5892 github.com/mpyw/gophper-wasm/php/p137.Fn5892
func Fn5892(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn5894 github.com/mpyw/gophper-wasm/php/p138.Fn5894
func Fn5894(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn6055 github.com/mpyw/gophper-wasm/php/p230.Fn6055
func Fn6055(*base.Module,int32)
//go:linkname Fn6358 github.com/mpyw/gophper-wasm/php/p240.Fn6358
func Fn6358(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn6361 github.com/mpyw/gophper-wasm/php/p253.Fn6361
func Fn6361(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn6454 github.com/mpyw/gophper-wasm/php/p253.Fn6454
func Fn6454(*base.Module,int32,int32)int64
//go:linkname Fn6483 github.com/mpyw/gophper-wasm/php/p164.Fn6483
func Fn6483(*base.Module,int32,int32,int32,int32)
//go:linkname Fn6484 github.com/mpyw/gophper-wasm/php/p198.Fn6484
func Fn6484(*base.Module,int32,int32,int32)
//go:linkname Fn6489 github.com/mpyw/gophper-wasm/php/p268.Fn6489
func Fn6489(*base.Module,int32,int32,int32)int32
//go:linkname Fn6497 github.com/mpyw/gophper-wasm/php/p235.Fn6497
func Fn6497(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn6501 github.com/mpyw/gophper-wasm/php/p217.Fn6501
func Fn6501(*base.Module,int32,int32)int32
//go:linkname Fn6503 github.com/mpyw/gophper-wasm/php/p272.Fn6503
func Fn6503(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn6521 github.com/mpyw/gophper-wasm/php/p250.Fn6521
func Fn6521(*base.Module,int32,int64)
//go:linkname Fn6525 github.com/mpyw/gophper-wasm/php/p258.Fn6525
func Fn6525(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn6535 github.com/mpyw/gophper-wasm/php/p260.Fn6535
func Fn6535(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn6590 github.com/mpyw/gophper-wasm/php/p263.Fn6590
func Fn6590(*base.Module,int32)int32
//go:linkname Fn6595 github.com/mpyw/gophper-wasm/php/p260.Fn6595
func Fn6595(*base.Module,int32)int32
//go:linkname Fn9400 github.com/mpyw/gophper-wasm/php/p227.Fn9400
func Fn9400(*base.Module,int32)
//go:linkname Fn10898 github.com/mpyw/gophper-wasm/php/p70.Fn10898
func Fn10898(*base.Module,int32,int32,int32,int32)
//go:linkname Fn11088 github.com/mpyw/gophper-wasm/php/p270.Fn11088
func Fn11088(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11193 github.com/mpyw/gophper-wasm/php/p264.Fn11193
func Fn11193(*base.Module,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn11194 github.com/mpyw/gophper-wasm/php/p224.Fn11194
func Fn11194(*base.Module,int32,int32,int32,int32,int32,int32)
//go:linkname Fn11207 github.com/mpyw/gophper-wasm/php/p153.Fn11207
func Fn11207(*base.Module,int32,int32)int32
//go:linkname Fn11223 github.com/mpyw/gophper-wasm/php/p202.Fn11223
func Fn11223(*base.Module,int32)int32
//go:linkname Fn11413 github.com/mpyw/gophper-wasm/php/p147.Fn11413
func Fn11413(*base.Module,int32)int32
//go:linkname Fn11415 github.com/mpyw/gophper-wasm/php/p226.Fn11415
func Fn11415(*base.Module,int32)
//go:linkname Fn11435 github.com/mpyw/gophper-wasm/php/p249.Fn11435
func Fn11435(*base.Module)int32
//go:linkname Fn11436 github.com/mpyw/gophper-wasm/php/p249.Fn11436
func Fn11436(*base.Module)int32
//go:linkname Fn11458 github.com/mpyw/gophper-wasm/php/p251.Fn11458
func Fn11458(*base.Module,int32)
//go:linkname Fn11462 github.com/mpyw/gophper-wasm/php/p29.Fn11462
func Fn11462(*base.Module,int32)int32
//go:linkname Fn11467 github.com/mpyw/gophper-wasm/php/p247.Fn11467
func Fn11467(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11470 github.com/mpyw/gophper-wasm/php/p261.Fn11470
func Fn11470(*base.Module,int32,int32)int32
//go:linkname Fn11471 github.com/mpyw/gophper-wasm/php/p243.Fn11471
func Fn11471(*base.Module,int32)int32
//go:linkname Fn11474 github.com/mpyw/gophper-wasm/php/p269.Fn11474
func Fn11474(*base.Module,int32)int32
//go:linkname Fn11492 github.com/mpyw/gophper-wasm/php/p258.Fn11492
func Fn11492(*base.Module,int32,int32)int32
//go:linkname Fn11495 github.com/mpyw/gophper-wasm/php/p267.Fn11495
func Fn11495(*base.Module)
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
//go:linkname Fn11529 github.com/mpyw/gophper-wasm/php/p266.Fn11529
func Fn11529(*base.Module,int32,int32)float64
//go:linkname Fn11538 github.com/mpyw/gophper-wasm/php/p270.Fn11538
func Fn11538(*base.Module,int32,int32,int32)int32
//go:linkname Fn11550 github.com/mpyw/gophper-wasm/php/p258.Fn11550
func Fn11550(*base.Module,int32,int32,int32,int64)
//go:linkname Fn11551 github.com/mpyw/gophper-wasm/php/p259.Fn11551
func Fn11551(*base.Module,int32,int32,int32)
//go:linkname Fn11552 github.com/mpyw/gophper-wasm/php/p258.Fn11552
func Fn11552(*base.Module,int32,int32,int32,int32)
//go:linkname Fn11554 github.com/mpyw/gophper-wasm/php/p256.Fn11554
func Fn11554(*base.Module,int32,int32,int32,int32)
//go:linkname Fn11556 github.com/mpyw/gophper-wasm/php/p247.Fn11556
func Fn11556(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn11603 github.com/mpyw/gophper-wasm/php/p264.Fn11603
func Fn11603(*base.Module,int32)
//go:linkname Fn11622 github.com/mpyw/gophper-wasm/php/p265.Fn11622
func Fn11622(*base.Module,int32,int32)int32
//go:linkname Fn11816 github.com/mpyw/gophper-wasm/php/p217.Fn11816
func Fn11816(*base.Module,int32,int32)
//go:linkname Fn11865 github.com/mpyw/gophper-wasm/php/p193.Fn11865
func Fn11865(*base.Module,int32,int32)int32
//go:linkname Fn11970 github.com/mpyw/gophper-wasm/php/p254.Fn11970
func Fn11970(*base.Module,int32,int32,int64)int32
//go:linkname Fn12064 github.com/mpyw/gophper-wasm/php/p153.Fn12064
func Fn12064(*base.Module,int32)
//go:linkname Fn12066 github.com/mpyw/gophper-wasm/php/p256.Fn12066
func Fn12066(*base.Module)
//go:linkname Fn12079 github.com/mpyw/gophper-wasm/php/p272.Fn12079
func Fn12079(*base.Module)
//go:linkname Fn12083 github.com/mpyw/gophper-wasm/php/p183.Fn12083
func Fn12083(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn12086 github.com/mpyw/gophper-wasm/php/p272.Fn12086
func Fn12086(*base.Module,int32)
//go:linkname Fn12087 github.com/mpyw/gophper-wasm/php/p236.Fn12087
func Fn12087(*base.Module,int32)int32
//go:linkname Fn12090 github.com/mpyw/gophper-wasm/php/p267.Fn12090
func Fn12090(*base.Module,int32,int32)
//go:linkname Fn12099 github.com/mpyw/gophper-wasm/php/p268.Fn12099
func Fn12099(*base.Module,int32)
//go:linkname Fn12279 github.com/mpyw/gophper-wasm/php/p272.Fn12279
func Fn12279(*base.Module)
//go:linkname Fn12288 github.com/mpyw/gophper-wasm/php/p272.Fn12288
func Fn12288(*base.Module)
//go:linkname Fn13168 github.com/mpyw/gophper-wasm/php/p231.Fn13168
func Fn13168(*base.Module,int32,int32,int32)int64
//go:linkname Fn13207 github.com/mpyw/gophper-wasm/php/p178.Fn13207
func Fn13207(*base.Module,int32)
//go:linkname Fn13251 github.com/mpyw/gophper-wasm/php/p214.Fn13251
func Fn13251(*base.Module,int32,int32,int32)int32
//go:linkname Fn13252 github.com/mpyw/gophper-wasm/php/p241.Fn13252
func Fn13252(*base.Module,int32,int32)int32
//go:linkname Fn13254 github.com/mpyw/gophper-wasm/php/p193.Fn13254
func Fn13254(*base.Module)int32
//go:linkname Fn13279 github.com/mpyw/gophper-wasm/php/p55.Fn13279
func Fn13279(*base.Module,int32)int32
//go:linkname Fn13286 github.com/mpyw/gophper-wasm/php/p206.Fn13286
func Fn13286(*base.Module,int32,int32,int32)int32
//go:linkname Fn13290 github.com/mpyw/gophper-wasm/php/p222.Fn13290
func Fn13290(*base.Module,int32,int32)int32
//go:linkname Fn13293 github.com/mpyw/gophper-wasm/php/p203.Fn13293
func Fn13293(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn13301 github.com/mpyw/gophper-wasm/php/p166.Fn13301
func Fn13301(*base.Module,int32,int32)int32
//go:linkname Fn13303 github.com/mpyw/gophper-wasm/php/p163.Fn13303
func Fn13303(*base.Module,int32,int64,int32)int32
//go:linkname Fn13305 github.com/mpyw/gophper-wasm/php/p171.Fn13305
func Fn13305(*base.Module,int32,int64)int32
//go:linkname Fn13311 github.com/mpyw/gophper-wasm/php/p161.Fn13311
func Fn13311(*base.Module,int32,int32,int32)int32
//go:linkname Fn13315 github.com/mpyw/gophper-wasm/php/p177.Fn13315
func Fn13315(*base.Module,int32)
//go:linkname Fn13404 github.com/mpyw/gophper-wasm/php/p272.Fn13404
func Fn13404(*base.Module)
//go:linkname Fn13596 github.com/mpyw/gophper-wasm/php/p232.Fn13596
func Fn13596(*base.Module,int32)
//go:linkname Fn13598 github.com/mpyw/gophper-wasm/php/p265.Fn13598
func Fn13598(*base.Module,int32,int32)
//go:linkname Fn13600 github.com/mpyw/gophper-wasm/php/p209.Fn13600
func Fn13600(*base.Module,int32)
//go:linkname Fn13641 github.com/mpyw/gophper-wasm/php/p182.Fn13641
func Fn13641(*base.Module,int32,int32)int64
//go:linkname Fn13649 github.com/mpyw/gophper-wasm/php/p178.Fn13649
func Fn13649(*base.Module,int32)int32
//go:linkname Fn13655 github.com/mpyw/gophper-wasm/php/p178.Fn13655
func Fn13655(*base.Module,int32)int32
//go:linkname Fn13678 github.com/mpyw/gophper-wasm/php/p262.Fn13678
func Fn13678(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn13712 github.com/mpyw/gophper-wasm/php/p214.Fn13712
func Fn13712(*base.Module,int32,int32)int32
//go:linkname Fn13748 github.com/mpyw/gophper-wasm/php/p253.Fn13748
func Fn13748(*base.Module,int32,int32)
//go:linkname Fn13772 github.com/mpyw/gophper-wasm/php/p271.Fn13772
func Fn13772(*base.Module,int32)int64
//go:linkname Fn13787 github.com/mpyw/gophper-wasm/php/p59.Fn13787
func Fn13787(*base.Module,int32,int32)float64
//go:linkname Fn13802 github.com/mpyw/gophper-wasm/php/p269.Fn13802
func Fn13802(*base.Module,int32)
//go:linkname Fn13804 github.com/mpyw/gophper-wasm/php/p256.Fn13804
func Fn13804(*base.Module,int32)
//go:linkname Fn13850 github.com/mpyw/gophper-wasm/php/p252.Fn13850
func Fn13850(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn13870 github.com/mpyw/gophper-wasm/php/p268.Fn13870
func Fn13870(*base.Module,int32,int32,int32)
//go:linkname Fn13872 github.com/mpyw/gophper-wasm/php/p269.Fn13872
func Fn13872(*base.Module,int32,int32,int32)
//go:linkname Fn13876 github.com/mpyw/gophper-wasm/php/p249.Fn13876
func Fn13876(*base.Module,int32,int32,int32)
//go:linkname Fn13886 github.com/mpyw/gophper-wasm/php/p223.Fn13886
func Fn13886(*base.Module,int32)
//go:linkname Fn14000 github.com/mpyw/gophper-wasm/php/p18.Fn14000
func Fn14000(*base.Module)int32
//go:linkname Fn14031 github.com/mpyw/gophper-wasm/php/p220.Fn14031
func Fn14031(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn14043 github.com/mpyw/gophper-wasm/php/p192.Fn14043
func Fn14043(*base.Module,int32,int32,int32)int32
//go:linkname Fn14059 github.com/mpyw/gophper-wasm/php/p271.Fn14059
func Fn14059(*base.Module,int32)int32
//go:linkname Fn14085 github.com/mpyw/gophper-wasm/php/p267.Fn14085
func Fn14085(*base.Module)int32
//go:linkname Fn14104 github.com/mpyw/gophper-wasm/php/p262.Fn14104
func Fn14104(*base.Module,int32,int32)int32
//go:linkname Fn14105 github.com/mpyw/gophper-wasm/php/p261.Fn14105
func Fn14105(*base.Module,int32,int32)int32
//go:linkname Fn14149 github.com/mpyw/gophper-wasm/php/p271.Fn14149
func Fn14149(*base.Module,int32)
//go:linkname Fn14151 github.com/mpyw/gophper-wasm/php/p273.Fn14151
func Fn14151(*base.Module)
//go:linkname Fn14153 github.com/mpyw/gophper-wasm/php/p267.Fn14153
func Fn14153(*base.Module,int32,int32)
//go:linkname Fn14154 github.com/mpyw/gophper-wasm/php/p152.Fn14154
func Fn14154(*base.Module,int32,int32,int32,int32)
//go:linkname Fn14156 github.com/mpyw/gophper-wasm/php/p261.Fn14156
func Fn14156(*base.Module,int32,int32,int32)
//go:linkname Fn14160 github.com/mpyw/gophper-wasm/php/p271.Fn14160
func Fn14160(*base.Module,int32)
//go:linkname Fn14208 github.com/mpyw/gophper-wasm/php/p192.Fn14208
func Fn14208(*base.Module,int32,int64)
//go:linkname Fn14210 github.com/mpyw/gophper-wasm/php/p228.Fn14210
func Fn14210(*base.Module,int32,int32,int64)
//go:linkname Fn14439 github.com/mpyw/gophper-wasm/php/p262.Fn14439
func Fn14439(*base.Module,int32,int32,int32)int32
//go:linkname Fn14450 github.com/mpyw/gophper-wasm/php/p269.Fn14450
func Fn14450(*base.Module,int32,int32,int32,int32)
//go:linkname Fn14467 github.com/mpyw/gophper-wasm/php/p158.Fn14467
func Fn14467(*base.Module,int32)int32
//go:linkname Fn14469 github.com/mpyw/gophper-wasm/php/p246.Fn14469
func Fn14469(*base.Module,int32,int32)
//go:linkname Fn14472 github.com/mpyw/gophper-wasm/php/p270.Fn14472
func Fn14472(*base.Module,int32)int32
//go:linkname Fn14611 github.com/mpyw/gophper-wasm/php/p271.Fn14611
func Fn14611(*base.Module,int32,int32,int32,int32)
//go:linkname Fn14717 github.com/mpyw/gophper-wasm/php/p228.Fn14717
func Fn14717(*base.Module,int32,int32)
//go:linkname Fn14774 github.com/mpyw/gophper-wasm/php/p273.Fn14774
func Fn14774(*base.Module,int32)int32
//go:linkname Fn14781 github.com/mpyw/gophper-wasm/php/p266.Fn14781
func Fn14781(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn15075 github.com/mpyw/gophper-wasm/php/p269.Fn15075
func Fn15075(*base.Module,int32,int32)int32
//go:linkname Fn15102 github.com/mpyw/gophper-wasm/php/p271.Fn15102
func Fn15102(*base.Module,int32,int32,int32)int32
//go:linkname Fn15147 github.com/mpyw/gophper-wasm/php/p200.Fn15147
func Fn15147(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn15408 github.com/mpyw/gophper-wasm/php/p251.Fn15408
func Fn15408(*base.Module,int32)int32
//go:linkname Fn15439 github.com/mpyw/gophper-wasm/php/p267.Fn15439
func Fn15439(*base.Module,int32,int32)int32
//go:linkname Fn15577 github.com/mpyw/gophper-wasm/php/p263.Fn15577
func Fn15577(*base.Module,int32,int32)int32
//go:linkname Fn15578 github.com/mpyw/gophper-wasm/php/p261.Fn15578
func Fn15578(*base.Module,int32)int32
//go:linkname Fn15914 github.com/mpyw/gophper-wasm/php/p164.Fn15914
func Fn15914(*base.Module,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn15995 github.com/mpyw/gophper-wasm/php/p213.Fn15995
func Fn15995(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn16054 github.com/mpyw/gophper-wasm/php/p190.Fn16054
func Fn16054(*base.Module,int32)int32
//go:linkname Fn17197 github.com/mpyw/gophper-wasm/php/p247.Fn17197
func Fn17197(*base.Module,int32)int32
//go:linkname Fn17198 github.com/mpyw/gophper-wasm/php/p246.Fn17198
func Fn17198(*base.Module,int32)int32
//go:linkname Fn17205 github.com/mpyw/gophper-wasm/php/p233.Fn17205
func Fn17205(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn17210 github.com/mpyw/gophper-wasm/php/p268.Fn17210
func Fn17210(*base.Module,int32,int32,int32)int32
//go:linkname Fn17239 github.com/mpyw/gophper-wasm/php/p270.Fn17239
func Fn17239(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn17312 github.com/mpyw/gophper-wasm/php/p261.Fn17312
func Fn17312(*base.Module,int32,int32)int32
//go:linkname Fn17313 github.com/mpyw/gophper-wasm/php/p272.Fn17313
func Fn17313(*base.Module,int32,int32)int32
//go:linkname Fn17352 github.com/mpyw/gophper-wasm/php/p260.Fn17352
func Fn17352(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn17400 github.com/mpyw/gophper-wasm/php/p272.Fn17400
func Fn17400(*base.Module)int32
//go:linkname Fn17401 github.com/mpyw/gophper-wasm/php/p265.Fn17401
func Fn17401(*base.Module,int32)
//go:linkname Fn17402 github.com/mpyw/gophper-wasm/php/p233.Fn17402
func Fn17402(*base.Module,int32,int32)int32
//go:linkname Fn17914 github.com/mpyw/gophper-wasm/php/p244.Fn17914
func Fn17914(*base.Module)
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
//go:linkname Fn18082 github.com/mpyw/gophper-wasm/php/p270.Fn18082
func Fn18082(*base.Module,int32)int32
//go:linkname Fn18300 github.com/mpyw/gophper-wasm/php/p188.Fn18300
func Fn18300(*base.Module,int32,int32,int32)
//go:linkname Fn18301 github.com/mpyw/gophper-wasm/php/p152.Fn18301
func Fn18301(*base.Module,int32,int32,int32)
//go:linkname Fn18302 github.com/mpyw/gophper-wasm/php/p144.Fn18302
func Fn18302(*base.Module,int32,int32,int32)
//go:linkname Fn18303 github.com/mpyw/gophper-wasm/php/p122.Fn18303
func Fn18303(*base.Module,int32,int32)
//go:linkname Fn18313 github.com/mpyw/gophper-wasm/php/p133.Fn18313
func Fn18313(*base.Module,int32,int32,int32)
//go:linkname Fn18314 github.com/mpyw/gophper-wasm/php/p182.Fn18314
func Fn18314(*base.Module,int32,int32,int32)
//go:linkname Fn18315 github.com/mpyw/gophper-wasm/php/p121.Fn18315
func Fn18315(*base.Module,int32,int32)
//go:linkname Fn18317 github.com/mpyw/gophper-wasm/php/p154.Fn18317
func Fn18317(*base.Module,int32)
//go:linkname Fn18323 github.com/mpyw/gophper-wasm/php/p99.Fn18323
func Fn18323(*base.Module,int32,int32)int64
//go:linkname Fn18459 github.com/mpyw/gophper-wasm/php/p266.Fn18459
func Fn18459(*base.Module,int32)
//go:linkname Fn18460 github.com/mpyw/gophper-wasm/php/p248.Fn18460
func Fn18460(*base.Module,int32)int32
//go:linkname Fn18461 github.com/mpyw/gophper-wasm/php/p255.Fn18461
func Fn18461(*base.Module,int32)int32
//go:linkname Fn18462 github.com/mpyw/gophper-wasm/php/p263.Fn18462
func Fn18462(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn18463 github.com/mpyw/gophper-wasm/php/p269.Fn18463
func Fn18463(*base.Module,int32,int32,int32)int32
//go:linkname Fn18464 github.com/mpyw/gophper-wasm/php/p213.Fn18464
func Fn18464(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn18465 github.com/mpyw/gophper-wasm/php/p268.Fn18465
func Fn18465(*base.Module,int32,int32)int32
//go:linkname Fn18466 github.com/mpyw/gophper-wasm/php/p271.Fn18466
func Fn18466(*base.Module,int32,int32)int32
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
//go:linkname Fn19030 github.com/mpyw/gophper-wasm/php/p273.Fn19030
func Fn19030(*base.Module,int32)int32
//go:linkname Fn19065 github.com/mpyw/gophper-wasm/php/p239.Fn19065
func Fn19065(*base.Module,int32)int32
//go:linkname Fn19110 github.com/mpyw/gophper-wasm/php/p271.Fn19110
func Fn19110(*base.Module,int32,int32)int32
//go:linkname Fn19127 github.com/mpyw/gophper-wasm/php/p256.Fn19127
func Fn19127(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn19141 github.com/mpyw/gophper-wasm/php/p271.Fn19141
func Fn19141(*base.Module,int32,int32)int32
//go:linkname Fn19174 github.com/mpyw/gophper-wasm/php/p263.Fn19174
func Fn19174(*base.Module,int32,int32)int32
//go:linkname Fn19175 github.com/mpyw/gophper-wasm/php/p271.Fn19175
func Fn19175(*base.Module,int32)
//go:linkname Fn19446 github.com/mpyw/gophper-wasm/php/p273.Fn19446
func Fn19446(*base.Module,int32,int32)int32
//go:linkname Fn19448 github.com/mpyw/gophper-wasm/php/p74.Fn19448
func Fn19448(*base.Module,int32,int32)int32
//go:linkname Fn19455 github.com/mpyw/gophper-wasm/php/p268.Fn19455
func Fn19455(*base.Module,int32)
//go:linkname Fn19509 github.com/mpyw/gophper-wasm/php/p187.Fn19509
func Fn19509(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn19510 github.com/mpyw/gophper-wasm/php/p209.Fn19510
func Fn19510(*base.Module,int32,int32,int32)int32
//go:linkname Fn19820 github.com/mpyw/gophper-wasm/php/p260.Fn19820
func Fn19820(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn19856 github.com/mpyw/gophper-wasm/php/p256.Fn19856
func Fn19856(*base.Module,int32,int32)int32
//go:linkname Fn21467 github.com/mpyw/gophper-wasm/php/p194.Fn21467
func Fn21467(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn21642 github.com/mpyw/gophper-wasm/php/p149.Fn21642
func Fn21642(*base.Module,int32,int32)int32
//go:linkname Fn21643 github.com/mpyw/gophper-wasm/php/p218.Fn21643
func Fn21643(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn22821 github.com/mpyw/gophper-wasm/php/p254.Fn22821
func Fn22821(*base.Module,int32,int32,int32)int32
//go:linkname Fn22857 github.com/mpyw/gophper-wasm/php/p25.Fn22857
func Fn22857(*base.Module)int32
//go:linkname Fn22859 github.com/mpyw/gophper-wasm/php/p226.Fn22859
func Fn22859(*base.Module,int64)int32
//go:linkname Fn22861 github.com/mpyw/gophper-wasm/php/p217.Fn22861
func Fn22861(*base.Module,int32,int64)int32
//go:linkname Fn22863 github.com/mpyw/gophper-wasm/php/p25.Fn22863
func Fn22863(*base.Module,int32,int32,int32)
//go:linkname Fn23080 github.com/mpyw/gophper-wasm/php/p257.Fn23080
func Fn23080(*base.Module,int32,int32)int32
//go:linkname Fn23087 github.com/mpyw/gophper-wasm/php/p273.Fn23087
func Fn23087(*base.Module,int32)
//go:linkname Fn23090 github.com/mpyw/gophper-wasm/php/p269.Fn23090
func Fn23090(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn23107 github.com/mpyw/gophper-wasm/php/p270.Fn23107
func Fn23107(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn23572 github.com/mpyw/gophper-wasm/php/p232.Fn23572
func Fn23572(*base.Module,int32)int32
//go:linkname Fn23652 github.com/mpyw/gophper-wasm/php/p130.Fn23652
func Fn23652(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn24057 github.com/mpyw/gophper-wasm/php/p244.Fn24057
func Fn24057(*base.Module,int32,int32,int64)
//go:linkname Fn24129 github.com/mpyw/gophper-wasm/php/p187.Fn24129
func Fn24129(*base.Module,int32,int32)
//go:linkname Fn24133 github.com/mpyw/gophper-wasm/php/p194.Fn24133
func Fn24133(*base.Module,int32,int32)
//go:linkname Fn24323 github.com/mpyw/gophper-wasm/php/p268.Fn24323
func Fn24323(*base.Module,int32)int32
//go:linkname Fn24486 github.com/mpyw/gophper-wasm/php/p257.Fn24486
func Fn24486(*base.Module,int32,int32,int32)
//go:linkname Fn24489 github.com/mpyw/gophper-wasm/php/p265.Fn24489
func Fn24489(*base.Module,int32,int32,int32)
//go:linkname Fn24492 github.com/mpyw/gophper-wasm/php/p257.Fn24492
func Fn24492(*base.Module,int32,int32,int32,int32)
//go:linkname Fn24494 github.com/mpyw/gophper-wasm/php/p254.Fn24494
func Fn24494(*base.Module,int32,int32,int32)
//go:linkname Fn24496 github.com/mpyw/gophper-wasm/php/p261.Fn24496
func Fn24496(*base.Module,int32,int32,int32)
//go:linkname Fn24812 github.com/mpyw/gophper-wasm/php/p268.Fn24812
func Fn24812(*base.Module,int32,int32)
//go:linkname Fn24962 github.com/mpyw/gophper-wasm/php/p232.Fn24962
func Fn24962(*base.Module,int32,int32)
//go:linkname Fn25177 github.com/mpyw/gophper-wasm/php/p254.Fn25177
func Fn25177(*base.Module,int32,int32)
//go:linkname Fn25425 github.com/mpyw/gophper-wasm/php/p265.Fn25425
func Fn25425(*base.Module,int32)
//go:linkname Fn25427 github.com/mpyw/gophper-wasm/php/p265.Fn25427
func Fn25427(*base.Module,int32,int32)int64
//go:linkname Fn29353 github.com/mpyw/gophper-wasm/php/p270.Fn29353
func Fn29353(*base.Module,int32,int32)int32
//go:linkname Fn29358 github.com/mpyw/gophper-wasm/php/p267.Fn29358
func Fn29358(*base.Module,int32)int32
//go:linkname Fn29370 github.com/mpyw/gophper-wasm/php/p156.Fn29370
func Fn29370(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn29394 github.com/mpyw/gophper-wasm/php/p266.Fn29394
func Fn29394(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn31597 github.com/mpyw/gophper-wasm/php/p265.Fn31597
func Fn31597(*base.Module,int32)
//go:linkname Fn31601 github.com/mpyw/gophper-wasm/php/p250.Fn31601
func Fn31601(*base.Module,int32,int32)int32
//go:linkname Fn33583 github.com/mpyw/gophper-wasm/php/p228.Fn33583
func Fn33583(*base.Module,int32,int32,int32)int32
//go:linkname Fn33584 github.com/mpyw/gophper-wasm/php/p261.Fn33584
func Fn33584(*base.Module,int32)int32
//go:linkname Fn33793 github.com/mpyw/gophper-wasm/php/p270.Fn33793
func Fn33793(*base.Module,int32,int32)
//go:linkname Fn34278 github.com/mpyw/gophper-wasm/php/p208.Fn34278
func Fn34278(*base.Module,int32)int32
//go:linkname Fn34280 github.com/mpyw/gophper-wasm/php/p266.Fn34280
func Fn34280(*base.Module,int32)
//go:linkname Fn34397 github.com/mpyw/gophper-wasm/php/p272.Fn34397
func Fn34397(*base.Module,int32)int32
//go:linkname Fn34412 github.com/mpyw/gophper-wasm/php/p6.Fn34412
func Fn34412(*base.Module,int32,int32)
//go:linkname Fn34446 github.com/mpyw/gophper-wasm/php/p86.Fn34446
func Fn34446(*base.Module,int32,int32,int32,int32)
//go:linkname Fn34559 github.com/mpyw/gophper-wasm/php/p240.Fn34559
func Fn34559(*base.Module,int32,int32,int32,int32)
//go:linkname Fn35190 github.com/mpyw/gophper-wasm/php/p252.Fn35190
func Fn35190(*base.Module,int32,int32)int32
//go:linkname Fn35233 github.com/mpyw/gophper-wasm/php/p265.Fn35233
func Fn35233(*base.Module,int32)
//go:linkname Fn35240 github.com/mpyw/gophper-wasm/php/p272.Fn35240
func Fn35240(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn35250 github.com/mpyw/gophper-wasm/php/p229.Fn35250
func Fn35250(*base.Module,int32,int32)int32
//go:linkname Fn35252 github.com/mpyw/gophper-wasm/php/p34.Fn35252
func Fn35252(*base.Module,int32,int32,int32,int32)
//go:linkname Fn35272 github.com/mpyw/gophper-wasm/php/p242.Fn35272
func Fn35272(*base.Module,int32,int32,int32)
//go:linkname Fn35288 github.com/mpyw/gophper-wasm/php/p254.Fn35288
func Fn35288(*base.Module,int32,int32,int32,int32)
//go:linkname Fn35289 github.com/mpyw/gophper-wasm/php/p268.Fn35289
func Fn35289(*base.Module,int32)
//go:linkname Fn35368 github.com/mpyw/gophper-wasm/php/p250.Fn35368
func Fn35368(*base.Module,int32)
//go:linkname Fn35370 github.com/mpyw/gophper-wasm/php/p252.Fn35370
func Fn35370(*base.Module,int32)int32
//go:linkname Fn35371 github.com/mpyw/gophper-wasm/php/p270.Fn35371
func Fn35371(*base.Module,int32)
//go:linkname Fn35521 github.com/mpyw/gophper-wasm/php/p267.Fn35521
func Fn35521(*base.Module,int32)int32
//go:linkname Fn35532 github.com/mpyw/gophper-wasm/php/p263.Fn35532
func Fn35532(*base.Module,int32,int32)int32
//go:linkname Fn35641 github.com/mpyw/gophper-wasm/php/p256.Fn35641
func Fn35641(*base.Module,int32)
//go:linkname Fn35653 github.com/mpyw/gophper-wasm/php/p237.Fn35653
func Fn35653(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn35656 github.com/mpyw/gophper-wasm/php/p239.Fn35656
func Fn35656(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn35666 github.com/mpyw/gophper-wasm/php/p6.Fn35666
func Fn35666(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn35668 github.com/mpyw/gophper-wasm/php/p6.Fn35668
func Fn35668(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn35679 github.com/mpyw/gophper-wasm/php/p6.Fn35679
func Fn35679(*base.Module,int32,int32,int32)int32
//go:linkname Fn35776 github.com/mpyw/gophper-wasm/php/p271.Fn35776
func Fn35776(*base.Module,int32,int32,int32)
//go:linkname Fn35780 github.com/mpyw/gophper-wasm/php/p265.Fn35780
func Fn35780(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn35781 github.com/mpyw/gophper-wasm/php/p266.Fn35781
func Fn35781(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn35917 github.com/mpyw/gophper-wasm/php/p213.Fn35917
func Fn35917(*base.Module,int32,int32,int32)int32
//go:linkname Fn35964 github.com/mpyw/gophper-wasm/php/p271.Fn35964
func Fn35964(*base.Module,int32)int32
//go:linkname Fn35991 github.com/mpyw/gophper-wasm/php/p271.Fn35991
func Fn35991(*base.Module,int32)
//go:linkname Fn36001 github.com/mpyw/gophper-wasm/php/p249.Fn36001
func Fn36001(*base.Module,int32,int32,int32)
//go:linkname Fn36053 github.com/mpyw/gophper-wasm/php/p261.Fn36053
func Fn36053(*base.Module,int32,int32)int32
//go:linkname Fn36067 github.com/mpyw/gophper-wasm/php/p95.Fn36067
func Fn36067(*base.Module,int32,int32,int32)int32
//go:linkname Fn36070 github.com/mpyw/gophper-wasm/php/p263.Fn36070
func Fn36070(*base.Module,int32,int32)
//go:linkname Fn36071 github.com/mpyw/gophper-wasm/php/p180.Fn36071
func Fn36071(*base.Module,int32,int32,int32)int32
//go:linkname Fn36083 github.com/mpyw/gophper-wasm/php/p262.Fn36083
func Fn36083(*base.Module,int32,int32)
//go:linkname Fn36084 github.com/mpyw/gophper-wasm/php/p244.Fn36084
func Fn36084(*base.Module,int32,int32)
//go:linkname Fn36098 github.com/mpyw/gophper-wasm/php/p253.Fn36098
func Fn36098(*base.Module,int32)
//go:linkname Fn36100 github.com/mpyw/gophper-wasm/php/p260.Fn36100
func Fn36100(*base.Module,int32)
//go:linkname Fn36101 github.com/mpyw/gophper-wasm/php/p202.Fn36101
func Fn36101(*base.Module,int32,int32,int32)int32
//go:linkname Fn36443 github.com/mpyw/gophper-wasm/php/p148.Fn36443
func Fn36443(*base.Module,int32,int32,int64)int32
//go:linkname Fn36468 github.com/mpyw/gophper-wasm/php/p272.Fn36468
func Fn36468(*base.Module,int32)
//go:linkname Fn36484 github.com/mpyw/gophper-wasm/php/p231.Fn36484
func Fn36484(*base.Module,int32,int32)int32
//go:linkname Fn36507 github.com/mpyw/gophper-wasm/php/p199.Fn36507
func Fn36507(*base.Module,int32)int32
//go:linkname Fn36509 github.com/mpyw/gophper-wasm/php/p272.Fn36509
func Fn36509(*base.Module,int32)
//go:linkname Fn36546 github.com/mpyw/gophper-wasm/php/p203.Fn36546
func Fn36546(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn36548 github.com/mpyw/gophper-wasm/php/p255.Fn36548
func Fn36548(*base.Module,int32)
//go:linkname Fn37732 github.com/mpyw/gophper-wasm/php/p264.Fn37732
func Fn37732(*base.Module,int32)int32
//go:linkname Fn37733 github.com/mpyw/gophper-wasm/php/p12.Fn37733
func Fn37733(*base.Module,int32,int32)int32
//go:linkname Fn37745 github.com/mpyw/gophper-wasm/php/p272.Fn37745
func Fn37745(*base.Module,int32,int64,int32)int32
//go:linkname Fn37753 github.com/mpyw/gophper-wasm/php/p26.Fn37753
func Fn37753(*base.Module,int32)
//go:linkname Fn37789 github.com/mpyw/gophper-wasm/php/p267.Fn37789
func Fn37789(*base.Module,int32)int32
//go:linkname Fn37808 github.com/mpyw/gophper-wasm/php/p235.Fn37808
func Fn37808(*base.Module,int32)
//go:linkname Fn37948 github.com/mpyw/gophper-wasm/php/p272.Fn37948
func Fn37948(*base.Module,int32,int32,int32)int32
//go:linkname Fn37980 github.com/mpyw/gophper-wasm/php/p263.Fn37980
func Fn37980(*base.Module,int32,int32,int32)int32
//go:linkname Fn37982 github.com/mpyw/gophper-wasm/php/p223.Fn37982
func Fn37982(*base.Module,int32,int32,int32)int32
//go:linkname Fn37983 github.com/mpyw/gophper-wasm/php/p267.Fn37983
func Fn37983(*base.Module,int32,int32,int32)int32
//go:linkname Fn37989 github.com/mpyw/gophper-wasm/php/p225.Fn37989
func Fn37989(*base.Module,int32,int32)int32
//go:linkname Fn37997 github.com/mpyw/gophper-wasm/php/p172.Fn37997
func Fn37997(*base.Module,int32)int32
//go:linkname Fn38006 github.com/mpyw/gophper-wasm/php/p139.Fn38006
func Fn38006(*base.Module,int32,int32)int32
//go:linkname Fn38022 github.com/mpyw/gophper-wasm/php/p67.Fn38022
func Fn38022(*base.Module,int32)int32
//go:linkname Fn38023 github.com/mpyw/gophper-wasm/php/p130.Fn38023
func Fn38023(*base.Module,int32)
