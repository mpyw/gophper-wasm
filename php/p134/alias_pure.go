//go:build !arm64 && !amd64

package p134
import(base"github.com/mpyw/gophper-wasm/php/base"
_"unsafe"
)
//go:linkname Fn601 github.com/mpyw/gophper-wasm/php/p263.Fn601
func Fn601(*base.Module,int32)int32
//go:linkname Fn672 github.com/mpyw/gophper-wasm/php/p267.Fn672
func Fn672(*base.Module,int32,int32)int32
//go:linkname Fn673 github.com/mpyw/gophper-wasm/php/p262.Fn673
func Fn673(*base.Module,int32)
//go:linkname Fn675 github.com/mpyw/gophper-wasm/php/p3.Fn675
func Fn675(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn699 github.com/mpyw/gophper-wasm/php/p172.Fn699
func Fn699(*base.Module,int32,int32,int32,int32,int32,int64)
//go:linkname Fn2997 github.com/mpyw/gophper-wasm/php/p273.Fn2997
func Fn2997(*base.Module,int32)int32
//go:linkname Fn3912 github.com/mpyw/gophper-wasm/php/p271.Fn3912
func Fn3912(*base.Module,int32,int32,int32)
//go:linkname Fn4163 github.com/mpyw/gophper-wasm/php/p252.Fn4163
func Fn4163(*base.Module,int32)
//go:linkname Fn4164 github.com/mpyw/gophper-wasm/php/p267.Fn4164
func Fn4164(*base.Module,int32)
//go:linkname Fn4328 github.com/mpyw/gophper-wasm/php/p270.Fn4328
func Fn4328(*base.Module,int32,int32)int32
//go:linkname Fn4379 github.com/mpyw/gophper-wasm/php/p251.Fn4379
func Fn4379(*base.Module,int32,int32,int32)int32
//go:linkname Fn4381 github.com/mpyw/gophper-wasm/php/p179.Fn4381
func Fn4381(*base.Module,int32,int32)int32
//go:linkname Fn5342 github.com/mpyw/gophper-wasm/php/p222.Fn5342
func Fn5342(*base.Module,int32,int32,int32,int32)
//go:linkname Fn5343 github.com/mpyw/gophper-wasm/php/p191.Fn5343
func Fn5343(*base.Module,int32,int32)
//go:linkname Fn5482 github.com/mpyw/gophper-wasm/php/p209.Fn5482
func Fn5482(*base.Module,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn5488 github.com/mpyw/gophper-wasm/php/p245.Fn5488
func Fn5488(*base.Module,int32,int32)int32
//go:linkname Fn5509 github.com/mpyw/gophper-wasm/php/p214.Fn5509
func Fn5509(*base.Module,int32,int32)
//go:linkname Fn6483 github.com/mpyw/gophper-wasm/php/p164.Fn6483
func Fn6483(*base.Module,int32,int32,int32,int32)
//go:linkname Fn6484 github.com/mpyw/gophper-wasm/php/p198.Fn6484
func Fn6484(*base.Module,int32,int32,int32)
//go:linkname Fn6519 github.com/mpyw/gophper-wasm/php/p265.Fn6519
func Fn6519(*base.Module,int32,float64)
//go:linkname Fn6521 github.com/mpyw/gophper-wasm/php/p250.Fn6521
func Fn6521(*base.Module,int32,int64)
//go:linkname Fn6525 github.com/mpyw/gophper-wasm/php/p258.Fn6525
func Fn6525(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn7528 github.com/mpyw/gophper-wasm/php/p271.Fn7528
func Fn7528(*base.Module,int32)int32
//go:linkname Fn7636 github.com/mpyw/gophper-wasm/php/p143.Fn7636
func Fn7636(*base.Module,int32,int32,int32)int32
//go:linkname Fn9718 github.com/mpyw/gophper-wasm/php/p262.Fn9718
func Fn9718(*base.Module,int32,int32,int32)int32
//go:linkname Fn10898 github.com/mpyw/gophper-wasm/php/p70.Fn10898
func Fn10898(*base.Module,int32,int32,int32,int32)
//go:linkname Fn11086 github.com/mpyw/gophper-wasm/php/p268.Fn11086
func Fn11086(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11193 github.com/mpyw/gophper-wasm/php/p264.Fn11193
func Fn11193(*base.Module,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn11207 github.com/mpyw/gophper-wasm/php/p153.Fn11207
func Fn11207(*base.Module,int32,int32)int32
//go:linkname Fn11221 github.com/mpyw/gophper-wasm/php/p220.Fn11221
func Fn11221(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11241 github.com/mpyw/gophper-wasm/php/p147.Fn11241
func Fn11241(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn11412 github.com/mpyw/gophper-wasm/php/p44.Fn11412
func Fn11412(*base.Module,int32)
//go:linkname Fn11415 github.com/mpyw/gophper-wasm/php/p226.Fn11415
func Fn11415(*base.Module,int32)
//go:linkname Fn11416 github.com/mpyw/gophper-wasm/php/p123.Fn11416
func Fn11416(*base.Module,int32)int32
//go:linkname Fn11419 github.com/mpyw/gophper-wasm/php/p264.Fn11419
func Fn11419(*base.Module,int32)
//go:linkname Fn11421 github.com/mpyw/gophper-wasm/php/p98.Fn11421
func Fn11421(*base.Module,int32,int32)
//go:linkname Fn11422 github.com/mpyw/gophper-wasm/php/p272.Fn11422
func Fn11422(*base.Module)
//go:linkname Fn11437 github.com/mpyw/gophper-wasm/php/p249.Fn11437
func Fn11437(*base.Module)int32
//go:linkname Fn11440 github.com/mpyw/gophper-wasm/php/p249.Fn11440
func Fn11440(*base.Module)int32
//go:linkname Fn11446 github.com/mpyw/gophper-wasm/php/p248.Fn11446
func Fn11446(*base.Module)int32
//go:linkname Fn11456 github.com/mpyw/gophper-wasm/php/p257.Fn11456
func Fn11456(*base.Module,int32,int32)int32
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
//go:linkname Fn11471 github.com/mpyw/gophper-wasm/php/p243.Fn11471
func Fn11471(*base.Module,int32)int32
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
//go:linkname Fn11603 github.com/mpyw/gophper-wasm/php/p264.Fn11603
func Fn11603(*base.Module,int32)
//go:linkname Fn11607 github.com/mpyw/gophper-wasm/php/p264.Fn11607
func Fn11607(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn12017 github.com/mpyw/gophper-wasm/php/p267.Fn12017
func Fn12017(*base.Module)int32
//go:linkname Fn12020 github.com/mpyw/gophper-wasm/php/p262.Fn12020
func Fn12020(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn12023 github.com/mpyw/gophper-wasm/php/p243.Fn12023
func Fn12023(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn12028 github.com/mpyw/gophper-wasm/php/p19.Fn12028
func Fn12028(*base.Module,int32)int32
//go:linkname Fn12107 github.com/mpyw/gophper-wasm/php/p270.Fn12107
func Fn12107(*base.Module,int32)
//go:linkname Fn13207 github.com/mpyw/gophper-wasm/php/p178.Fn13207
func Fn13207(*base.Module,int32)
//go:linkname Fn13251 github.com/mpyw/gophper-wasm/php/p214.Fn13251
func Fn13251(*base.Module,int32,int32,int32)int32
//go:linkname Fn13253 github.com/mpyw/gophper-wasm/php/p252.Fn13253
func Fn13253(*base.Module,int32,int32,int32,int32)
//go:linkname Fn13254 github.com/mpyw/gophper-wasm/php/p193.Fn13254
func Fn13254(*base.Module)int32
//go:linkname Fn13279 github.com/mpyw/gophper-wasm/php/p55.Fn13279
func Fn13279(*base.Module,int32)int32
//go:linkname Fn13284 github.com/mpyw/gophper-wasm/php/p219.Fn13284
func Fn13284(*base.Module,int32,int32,int32)int32
//go:linkname Fn13286 github.com/mpyw/gophper-wasm/php/p206.Fn13286
func Fn13286(*base.Module,int32,int32,int32)int32
//go:linkname Fn13299 github.com/mpyw/gophper-wasm/php/p271.Fn13299
func Fn13299(*base.Module,int32,int32,int32)
//go:linkname Fn13302 github.com/mpyw/gophper-wasm/php/p181.Fn13302
func Fn13302(*base.Module,int32,int32)int32
//go:linkname Fn13313 github.com/mpyw/gophper-wasm/php/p143.Fn13313
func Fn13313(*base.Module,int32)
//go:linkname Fn13316 github.com/mpyw/gophper-wasm/php/p144.Fn13316
func Fn13316(*base.Module,int32)
//go:linkname Fn13325 github.com/mpyw/gophper-wasm/php/p252.Fn13325
func Fn13325(*base.Module,int32,int32)int32
//go:linkname Fn13460 github.com/mpyw/gophper-wasm/php/p271.Fn13460
func Fn13460(*base.Module,int32)
//go:linkname Fn13491 github.com/mpyw/gophper-wasm/php/p270.Fn13491
func Fn13491(*base.Module,int32)int32
//go:linkname Fn13494 github.com/mpyw/gophper-wasm/php/p107.Fn13494
func Fn13494(*base.Module,int32)int32
//go:linkname Fn13501 github.com/mpyw/gophper-wasm/php/p256.Fn13501
func Fn13501(*base.Module,int32)
//go:linkname Fn13516 github.com/mpyw/gophper-wasm/php/p262.Fn13516
func Fn13516(*base.Module,int32,int32)
//go:linkname Fn13523 github.com/mpyw/gophper-wasm/php/p180.Fn13523
func Fn13523(*base.Module,int32,int32,int32)
//go:linkname Fn13538 github.com/mpyw/gophper-wasm/php/p152.Fn13538
func Fn13538(*base.Module,int32)int32
//go:linkname Fn13545 github.com/mpyw/gophper-wasm/php/p272.Fn13545
func Fn13545(*base.Module)
//go:linkname Fn13547 github.com/mpyw/gophper-wasm/php/p265.Fn13547
func Fn13547(*base.Module,int32,int32)int32
//go:linkname Fn13548 github.com/mpyw/gophper-wasm/php/p267.Fn13548
func Fn13548(*base.Module,int32,int32,int32)
//go:linkname Fn13551 github.com/mpyw/gophper-wasm/php/p206.Fn13551
func Fn13551(*base.Module,int32,int32)int32
//go:linkname Fn13561 github.com/mpyw/gophper-wasm/php/p269.Fn13561
func Fn13561(*base.Module,int32,int32)
//go:linkname Fn13562 github.com/mpyw/gophper-wasm/php/p255.Fn13562
func Fn13562(*base.Module,int32,int32)int32
//go:linkname Fn13596 github.com/mpyw/gophper-wasm/php/p232.Fn13596
func Fn13596(*base.Module,int32)
//go:linkname Fn13641 github.com/mpyw/gophper-wasm/php/p182.Fn13641
func Fn13641(*base.Module,int32,int32)int64
//go:linkname Fn13648 github.com/mpyw/gophper-wasm/php/p270.Fn13648
func Fn13648(*base.Module,int32)int32
//go:linkname Fn13654 github.com/mpyw/gophper-wasm/php/p233.Fn13654
func Fn13654(*base.Module,int32)float64
//go:linkname Fn13668 github.com/mpyw/gophper-wasm/php/p246.Fn13668
func Fn13668(*base.Module,int32)int32
//go:linkname Fn13699 github.com/mpyw/gophper-wasm/php/p266.Fn13699
func Fn13699(*base.Module,int32,int32)int32
//go:linkname Fn13703 github.com/mpyw/gophper-wasm/php/p270.Fn13703
func Fn13703(*base.Module,int32,int32,int32)int32
//go:linkname Fn13743 github.com/mpyw/gophper-wasm/php/p249.Fn13743
func Fn13743(*base.Module,int32,int32,int32)int32
//go:linkname Fn13772 github.com/mpyw/gophper-wasm/php/p271.Fn13772
func Fn13772(*base.Module,int32)int64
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
//go:linkname Fn14412 github.com/mpyw/gophper-wasm/php/p108.Fn14412
func Fn14412(*base.Module,int32,int32)int32
//go:linkname Fn15147 github.com/mpyw/gophper-wasm/php/p200.Fn15147
func Fn15147(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn15158 github.com/mpyw/gophper-wasm/php/p268.Fn15158
func Fn15158(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn15577 github.com/mpyw/gophper-wasm/php/p263.Fn15577
func Fn15577(*base.Module,int32,int32)int32
//go:linkname Fn15752 github.com/mpyw/gophper-wasm/php/p261.Fn15752
func Fn15752(*base.Module,int32,int32)
//go:linkname Fn15783 github.com/mpyw/gophper-wasm/php/p127.Fn15783
func Fn15783(*base.Module,int32)
//go:linkname Fn15785 github.com/mpyw/gophper-wasm/php/p202.Fn15785
func Fn15785(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn15787 github.com/mpyw/gophper-wasm/php/p243.Fn15787
func Fn15787(*base.Module,int32)int32
//go:linkname Fn16368 github.com/mpyw/gophper-wasm/php/p272.Fn16368
func Fn16368(*base.Module,int32,int32)
//go:linkname Fn16488 github.com/mpyw/gophper-wasm/php/p257.Fn16488
func Fn16488(*base.Module,int32)int32
//go:linkname Fn16489 github.com/mpyw/gophper-wasm/php/p267.Fn16489
func Fn16489(*base.Module,int32,int32,int32)int32
//go:linkname Fn17011 github.com/mpyw/gophper-wasm/php/p238.Fn17011
func Fn17011(*base.Module,int32,int32)int32
//go:linkname Fn17025 github.com/mpyw/gophper-wasm/php/p152.Fn17025
func Fn17025(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn17197 github.com/mpyw/gophper-wasm/php/p247.Fn17197
func Fn17197(*base.Module,int32)int32
//go:linkname Fn17198 github.com/mpyw/gophper-wasm/php/p246.Fn17198
func Fn17198(*base.Module,int32)int32
//go:linkname Fn17205 github.com/mpyw/gophper-wasm/php/p233.Fn17205
func Fn17205(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn17210 github.com/mpyw/gophper-wasm/php/p268.Fn17210
func Fn17210(*base.Module,int32,int32,int32)int32
//go:linkname Fn17213 github.com/mpyw/gophper-wasm/php/p204.Fn17213
func Fn17213(*base.Module,int32,int32)int32
//go:linkname Fn17237 github.com/mpyw/gophper-wasm/php/p270.Fn17237
func Fn17237(*base.Module,int32,int32,int32)int32
//go:linkname Fn17286 github.com/mpyw/gophper-wasm/php/p240.Fn17286
func Fn17286(*base.Module,int32)
//go:linkname Fn17288 github.com/mpyw/gophper-wasm/php/p171.Fn17288
func Fn17288(*base.Module,int32)int32
//go:linkname Fn17312 github.com/mpyw/gophper-wasm/php/p261.Fn17312
func Fn17312(*base.Module,int32,int32)int32
//go:linkname Fn17313 github.com/mpyw/gophper-wasm/php/p272.Fn17313
func Fn17313(*base.Module,int32,int32)int32
//go:linkname Fn17348 github.com/mpyw/gophper-wasm/php/p203.Fn17348
func Fn17348(*base.Module,int32,int32,int32)int32
//go:linkname Fn17352 github.com/mpyw/gophper-wasm/php/p260.Fn17352
func Fn17352(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn17381 github.com/mpyw/gophper-wasm/php/p272.Fn17381
func Fn17381(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn17645 github.com/mpyw/gophper-wasm/php/p235.Fn17645
func Fn17645(*base.Module,int32,int32)int32
//go:linkname Fn17756 github.com/mpyw/gophper-wasm/php/p267.Fn17756
func Fn17756(*base.Module,int32)
//go:linkname Fn17757 github.com/mpyw/gophper-wasm/php/p268.Fn17757
func Fn17757(*base.Module,int32)
//go:linkname Fn17759 github.com/mpyw/gophper-wasm/php/p248.Fn17759
func Fn17759(*base.Module,int32)int32
//go:linkname Fn17760 github.com/mpyw/gophper-wasm/php/p250.Fn17760
func Fn17760(*base.Module,int32,int32)int32
//go:linkname Fn17773 github.com/mpyw/gophper-wasm/php/p256.Fn17773
func Fn17773(*base.Module,int32,int32)int32
//go:linkname Fn17777 github.com/mpyw/gophper-wasm/php/p252.Fn17777
func Fn17777(*base.Module,int32,int32)int32
//go:linkname Fn17778 github.com/mpyw/gophper-wasm/php/p239.Fn17778
func Fn17778(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn17779 github.com/mpyw/gophper-wasm/php/p250.Fn17779
func Fn17779(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn17914 github.com/mpyw/gophper-wasm/php/p244.Fn17914
func Fn17914(*base.Module)
//go:linkname Fn17928 github.com/mpyw/gophper-wasm/php/p74.Fn17928
func Fn17928(*base.Module)
//go:linkname Fn17929 github.com/mpyw/gophper-wasm/php/p74.Fn17929
func Fn17929(*base.Module,int32,int32,int32)
//go:linkname Fn17930 github.com/mpyw/gophper-wasm/php/p74.Fn17930
func Fn17930(*base.Module,int32,int32,int32,int32)
//go:linkname Fn18102 github.com/mpyw/gophper-wasm/php/p264.Fn18102
func Fn18102(*base.Module,int32,int32)int32
//go:linkname Fn18108 github.com/mpyw/gophper-wasm/php/p194.Fn18108
func Fn18108(*base.Module,int32,int32)
//go:linkname Fn18109 github.com/mpyw/gophper-wasm/php/p255.Fn18109
func Fn18109(*base.Module,int32,int32)int32
//go:linkname Fn18110 github.com/mpyw/gophper-wasm/php/p268.Fn18110
func Fn18110(*base.Module,int32)
//go:linkname Fn18437 github.com/mpyw/gophper-wasm/php/p271.Fn18437
func Fn18437(*base.Module,int32,int32,int32)int32
//go:linkname Fn18589 github.com/mpyw/gophper-wasm/php/p224.Fn18589
func Fn18589(*base.Module,int32,int32)int32
//go:linkname Fn18710 github.com/mpyw/gophper-wasm/php/p257.Fn18710
func Fn18710(*base.Module,int32,int32)int32
//go:linkname Fn18712 github.com/mpyw/gophper-wasm/php/p255.Fn18712
func Fn18712(*base.Module,int32)
//go:linkname Fn18714 github.com/mpyw/gophper-wasm/php/p190.Fn18714
func Fn18714(*base.Module,int32,int32)int32
//go:linkname Fn18716 github.com/mpyw/gophper-wasm/php/p241.Fn18716
func Fn18716(*base.Module,int32,int32)int32
//go:linkname Fn18720 github.com/mpyw/gophper-wasm/php/p266.Fn18720
func Fn18720(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn18737 github.com/mpyw/gophper-wasm/php/p259.Fn18737
func Fn18737(*base.Module,int32)int32
//go:linkname Fn18763 github.com/mpyw/gophper-wasm/php/p238.Fn18763
func Fn18763(*base.Module,int32,int32)int32
//go:linkname Fn18764 github.com/mpyw/gophper-wasm/php/p159.Fn18764
func Fn18764(*base.Module,int32)int32
//go:linkname Fn18827 github.com/mpyw/gophper-wasm/php/p74.Fn18827
func Fn18827(*base.Module,int32,int32,int32)int32
//go:linkname Fn18829 github.com/mpyw/gophper-wasm/php/p267.Fn18829
func Fn18829(*base.Module,int32,int32,int32)
//go:linkname Fn18863 github.com/mpyw/gophper-wasm/php/p265.Fn18863
func Fn18863(*base.Module,int32,int32,int32)int32
//go:linkname Fn18868 github.com/mpyw/gophper-wasm/php/p268.Fn18868
func Fn18868(*base.Module,int32)int32
//go:linkname Fn18876 github.com/mpyw/gophper-wasm/php/p269.Fn18876
func Fn18876(*base.Module,int32)
//go:linkname Fn18897 github.com/mpyw/gophper-wasm/php/p218.Fn18897
func Fn18897(*base.Module,int32,int32)int32
//go:linkname Fn18902 github.com/mpyw/gophper-wasm/php/p211.Fn18902
func Fn18902(*base.Module,int32,int32)int32
//go:linkname Fn18917 github.com/mpyw/gophper-wasm/php/p267.Fn18917
func Fn18917(*base.Module,int32,int32,int32)int32
//go:linkname Fn19065 github.com/mpyw/gophper-wasm/php/p239.Fn19065
func Fn19065(*base.Module,int32)int32
//go:linkname Fn19140 github.com/mpyw/gophper-wasm/php/p272.Fn19140
func Fn19140(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn19435 github.com/mpyw/gophper-wasm/php/p271.Fn19435
func Fn19435(*base.Module)int32
//go:linkname Fn19439 github.com/mpyw/gophper-wasm/php/p271.Fn19439
func Fn19439(*base.Module,int32)
//go:linkname Fn19448 github.com/mpyw/gophper-wasm/php/p74.Fn19448
func Fn19448(*base.Module,int32,int32)int32
//go:linkname Fn19451 github.com/mpyw/gophper-wasm/php/p255.Fn19451
func Fn19451(*base.Module,int32,int32)
//go:linkname Fn19452 github.com/mpyw/gophper-wasm/php/p272.Fn19452
func Fn19452(*base.Module,int32)int32
//go:linkname Fn19484 github.com/mpyw/gophper-wasm/php/p273.Fn19484
func Fn19484(*base.Module,int32)
//go:linkname Fn19520 github.com/mpyw/gophper-wasm/php/p247.Fn19520
func Fn19520(*base.Module,int32,int32)int32
//go:linkname Fn19525 github.com/mpyw/gophper-wasm/php/p243.Fn19525
func Fn19525(*base.Module,int32,int32,int32)int32
//go:linkname Fn19713 github.com/mpyw/gophper-wasm/php/p172.Fn19713
func Fn19713(*base.Module,int32,int32,int32)int32
//go:linkname Fn19808 github.com/mpyw/gophper-wasm/php/p262.Fn19808
func Fn19808(*base.Module,int32,int32)int32
//go:linkname Fn19815 github.com/mpyw/gophper-wasm/php/p270.Fn19815
func Fn19815(*base.Module,int32)int32
//go:linkname Fn19816 github.com/mpyw/gophper-wasm/php/p269.Fn19816
func Fn19816(*base.Module,int32,int32)int32
//go:linkname Fn19857 github.com/mpyw/gophper-wasm/php/p263.Fn19857
func Fn19857(*base.Module,int32,int32)int32
//go:linkname Fn19866 github.com/mpyw/gophper-wasm/php/p253.Fn19866
func Fn19866(*base.Module,int32,int32)int32
//go:linkname Fn19869 github.com/mpyw/gophper-wasm/php/p273.Fn19869
func Fn19869(*base.Module,int32)int32
//go:linkname Fn19982 github.com/mpyw/gophper-wasm/php/p272.Fn19982
func Fn19982(*base.Module,int32)
//go:linkname Fn19983 github.com/mpyw/gophper-wasm/php/p272.Fn19983
func Fn19983(*base.Module,int32)int32
//go:linkname Fn20001 github.com/mpyw/gophper-wasm/php/p264.Fn20001
func Fn20001(*base.Module,int32)int32
//go:linkname Fn20024 github.com/mpyw/gophper-wasm/php/p272.Fn20024
func Fn20024(*base.Module,int32)
//go:linkname Fn20027 github.com/mpyw/gophper-wasm/php/p263.Fn20027
func Fn20027(*base.Module,int32,int32)int32
//go:linkname Fn21663 github.com/mpyw/gophper-wasm/php/p256.Fn21663
func Fn21663(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn21668 github.com/mpyw/gophper-wasm/php/p273.Fn21668
func Fn21668(*base.Module,int32)int32
//go:linkname Fn21669 github.com/mpyw/gophper-wasm/php/p263.Fn21669
func Fn21669(*base.Module,int32)int32
//go:linkname Fn22847 github.com/mpyw/gophper-wasm/php/p25.Fn22847
func Fn22847(*base.Module,int32,int32,int32)
//go:linkname Fn22849 github.com/mpyw/gophper-wasm/php/p61.Fn22849
func Fn22849(*base.Module,int32,int32)
//go:linkname Fn22852 github.com/mpyw/gophper-wasm/php/p261.Fn22852
func Fn22852(*base.Module,int32,int32)
//go:linkname Fn22866 github.com/mpyw/gophper-wasm/php/p25.Fn22866
func Fn22866(*base.Module,int32,int32)int32
//go:linkname Fn22872 github.com/mpyw/gophper-wasm/php/p25.Fn22872
func Fn22872(*base.Module,int32,int64)int32
//go:linkname Fn22901 github.com/mpyw/gophper-wasm/php/p78.Fn22901
func Fn22901(*base.Module,int32)int32
//go:linkname Fn22906 github.com/mpyw/gophper-wasm/php/p230.Fn22906
func Fn22906(*base.Module,int32)
//go:linkname Fn22910 github.com/mpyw/gophper-wasm/php/p236.Fn22910
func Fn22910(*base.Module,int32,int32)
//go:linkname Fn22911 github.com/mpyw/gophper-wasm/php/p228.Fn22911
func Fn22911(*base.Module,int32)int32
//go:linkname Fn22912 github.com/mpyw/gophper-wasm/php/p260.Fn22912
func Fn22912(*base.Module,int32,int32)int32
//go:linkname Fn22913 github.com/mpyw/gophper-wasm/php/p25.Fn22913
func Fn22913(*base.Module,int32,int32,int32)
//go:linkname Fn22917 github.com/mpyw/gophper-wasm/php/p153.Fn22917
func Fn22917(*base.Module,int32,int32,int64,int32,int32)int32
//go:linkname Fn22921 github.com/mpyw/gophper-wasm/php/p259.Fn22921
func Fn22921(*base.Module,int32,int32)
//go:linkname Fn22942 github.com/mpyw/gophper-wasm/php/p153.Fn22942
func Fn22942(*base.Module,int32)int32
//go:linkname Fn22943 github.com/mpyw/gophper-wasm/php/p165.Fn22943
func Fn22943(*base.Module,int32)int32
//go:linkname Fn22944 github.com/mpyw/gophper-wasm/php/p129.Fn22944
func Fn22944(*base.Module,int32)int32
//go:linkname Fn22950 github.com/mpyw/gophper-wasm/php/p236.Fn22950
func Fn22950(*base.Module,int32)
//go:linkname Fn22952 github.com/mpyw/gophper-wasm/php/p264.Fn22952
func Fn22952(*base.Module,int32)int32
//go:linkname Fn22976 github.com/mpyw/gophper-wasm/php/p240.Fn22976
func Fn22976(*base.Module,int32)
//go:linkname Fn22978 github.com/mpyw/gophper-wasm/php/p237.Fn22978
func Fn22978(*base.Module,int32)
//go:linkname Fn22979 github.com/mpyw/gophper-wasm/php/p246.Fn22979
func Fn22979(*base.Module,int32)int32
//go:linkname Fn22983 github.com/mpyw/gophper-wasm/php/p272.Fn22983
func Fn22983(*base.Module,int32,int32)int32
//go:linkname Fn23021 github.com/mpyw/gophper-wasm/php/p217.Fn23021
func Fn23021(*base.Module,int32,int32)int32
//go:linkname Fn23022 github.com/mpyw/gophper-wasm/php/p236.Fn23022
func Fn23022(*base.Module,int32,int32,int32,int64,int32,int32)int32
//go:linkname Fn23026 github.com/mpyw/gophper-wasm/php/p203.Fn23026
func Fn23026(*base.Module,int32,int32,int32)int32
//go:linkname Fn23037 github.com/mpyw/gophper-wasm/php/p187.Fn23037
func Fn23037(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn23114 github.com/mpyw/gophper-wasm/php/p231.Fn23114
func Fn23114(*base.Module,int32)int32
//go:linkname Fn23115 github.com/mpyw/gophper-wasm/php/p173.Fn23115
func Fn23115(*base.Module,int32,int32)int32
//go:linkname Fn23175 github.com/mpyw/gophper-wasm/php/p259.Fn23175
func Fn23175(*base.Module,int32,int32,int32)int32
//go:linkname Fn23220 github.com/mpyw/gophper-wasm/php/p203.Fn23220
func Fn23220(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn23225 github.com/mpyw/gophper-wasm/php/p222.Fn23225
func Fn23225(*base.Module,int32,int32)
//go:linkname Fn23991 github.com/mpyw/gophper-wasm/php/p253.Fn23991
func Fn23991(*base.Module,int32,int32)int32
//go:linkname Fn23999 github.com/mpyw/gophper-wasm/php/p141.Fn23999
func Fn23999(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn24281 github.com/mpyw/gophper-wasm/php/p251.Fn24281
func Fn24281(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn24283 github.com/mpyw/gophper-wasm/php/p252.Fn24283
func Fn24283(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn24486 github.com/mpyw/gophper-wasm/php/p257.Fn24486
func Fn24486(*base.Module,int32,int32,int32)
//go:linkname Fn24495 github.com/mpyw/gophper-wasm/php/p261.Fn24495
func Fn24495(*base.Module,int32,int32,int32)
//go:linkname Fn24703 github.com/mpyw/gophper-wasm/php/p122.Fn24703
func Fn24703(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn25149 github.com/mpyw/gophper-wasm/php/p240.Fn25149
func Fn25149(*base.Module,int32,int32)int32
//go:linkname Fn26098 github.com/mpyw/gophper-wasm/php/p268.Fn26098
func Fn26098(*base.Module,int32,int32,int32,int32)
//go:linkname Fn26099 github.com/mpyw/gophper-wasm/php/p266.Fn26099
func Fn26099(*base.Module,int32,int32)
//go:linkname Fn26111 github.com/mpyw/gophper-wasm/php/p267.Fn26111
func Fn26111(*base.Module,int32,int32)int32
//go:linkname Fn26112 github.com/mpyw/gophper-wasm/php/p273.Fn26112
func Fn26112(*base.Module,int32)int32
//go:linkname Fn26114 github.com/mpyw/gophper-wasm/php/p272.Fn26114
func Fn26114(*base.Module,int32)
//go:linkname Fn26132 github.com/mpyw/gophper-wasm/php/p224.Fn26132
func Fn26132(*base.Module,int32,int32)
//go:linkname Fn26163 github.com/mpyw/gophper-wasm/php/p193.Fn26163
func Fn26163(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn26164 github.com/mpyw/gophper-wasm/php/p183.Fn26164
func Fn26164(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn26177 github.com/mpyw/gophper-wasm/php/p271.Fn26177
func Fn26177(*base.Module,int32)
//go:linkname Fn26180 github.com/mpyw/gophper-wasm/php/p273.Fn26180
func Fn26180(*base.Module,int32)
//go:linkname Fn26182 github.com/mpyw/gophper-wasm/php/p271.Fn26182
func Fn26182(*base.Module,int32)
//go:linkname Fn26183 github.com/mpyw/gophper-wasm/php/p145.Fn26183
func Fn26183(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn26184 github.com/mpyw/gophper-wasm/php/p270.Fn26184
func Fn26184(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn26194 github.com/mpyw/gophper-wasm/php/p206.Fn26194
func Fn26194(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn26793 github.com/mpyw/gophper-wasm/php/p237.Fn26793
func Fn26793(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn27037 github.com/mpyw/gophper-wasm/php/p268.Fn27037
func Fn27037(*base.Module,int32)int32
//go:linkname Fn27038 github.com/mpyw/gophper-wasm/php/p268.Fn27038
func Fn27038(*base.Module,int32,int32,int32)
//go:linkname Fn27568 github.com/mpyw/gophper-wasm/php/p270.Fn27568
func Fn27568(*base.Module,int32)int32
//go:linkname Fn33034 github.com/mpyw/gophper-wasm/php/p267.Fn33034
func Fn33034(*base.Module,int32)int32
//go:linkname Fn33043 github.com/mpyw/gophper-wasm/php/p240.Fn33043
func Fn33043(*base.Module,int32,int32,int32)int32
//go:linkname Fn33360 github.com/mpyw/gophper-wasm/php/p119.Fn33360
func Fn33360(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn33388 github.com/mpyw/gophper-wasm/php/p188.Fn33388
func Fn33388(*base.Module,int32,int32,int32)int32
//go:linkname Fn33831 github.com/mpyw/gophper-wasm/php/p271.Fn33831
func Fn33831(*base.Module,int32)int32
//go:linkname Fn34834 github.com/mpyw/gophper-wasm/php/p152.Fn34834
func Fn34834(*base.Module,int32)int32
//go:linkname Fn35159 github.com/mpyw/gophper-wasm/php/p64.Fn35159
func Fn35159(*base.Module,int32,int32)
//go:linkname Fn35162 github.com/mpyw/gophper-wasm/php/p200.Fn35162
func Fn35162(*base.Module,int32,int32,int32)int32
//go:linkname Fn35427 github.com/mpyw/gophper-wasm/php/p32.Fn35427
func Fn35427(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn35456 github.com/mpyw/gophper-wasm/php/p32.Fn35456
func Fn35456(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn35513 github.com/mpyw/gophper-wasm/php/p228.Fn35513
func Fn35513(*base.Module,int32,int32,int32,int32)
//go:linkname Fn35518 github.com/mpyw/gophper-wasm/php/p152.Fn35518
func Fn35518(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn36628 github.com/mpyw/gophper-wasm/php/p245.Fn36628
func Fn36628(*base.Module,int32)
//go:linkname Fn36635 github.com/mpyw/gophper-wasm/php/p273.Fn36635
func Fn36635(*base.Module,int32,int32)int32
//go:linkname Fn36640 github.com/mpyw/gophper-wasm/php/p261.Fn36640
func Fn36640(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn36644 github.com/mpyw/gophper-wasm/php/p262.Fn36644
func Fn36644(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn36648 github.com/mpyw/gophper-wasm/php/p148.Fn36648
func Fn36648(*base.Module,int32)int32
//go:linkname Fn36649 github.com/mpyw/gophper-wasm/php/p264.Fn36649
func Fn36649(*base.Module,int32,int32)int32
//go:linkname Fn36651 github.com/mpyw/gophper-wasm/php/p248.Fn36651
func Fn36651(*base.Module,int32,int32)int32
//go:linkname Fn36652 github.com/mpyw/gophper-wasm/php/p249.Fn36652
func Fn36652(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn36653 github.com/mpyw/gophper-wasm/php/p263.Fn36653
func Fn36653(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn36654 github.com/mpyw/gophper-wasm/php/p250.Fn36654
func Fn36654(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn36656 github.com/mpyw/gophper-wasm/php/p264.Fn36656
func Fn36656(*base.Module,int32,int32)int32
//go:linkname Fn36657 github.com/mpyw/gophper-wasm/php/p264.Fn36657
func Fn36657(*base.Module,int32,int32)int32
//go:linkname Fn36671 github.com/mpyw/gophper-wasm/php/p261.Fn36671
func Fn36671(*base.Module,int32)int32
//go:linkname Fn36672 github.com/mpyw/gophper-wasm/php/p224.Fn36672
func Fn36672(*base.Module,int32)int32
//go:linkname Fn37780 github.com/mpyw/gophper-wasm/php/p213.Fn37780
func Fn37780(*base.Module)
//go:linkname Fn37826 github.com/mpyw/gophper-wasm/php/p272.Fn37826
func Fn37826(*base.Module,int32)int32
//go:linkname Fn37838 github.com/mpyw/gophper-wasm/php/p272.Fn37838
func Fn37838(*base.Module,int32)int32
//go:linkname Fn37851 github.com/mpyw/gophper-wasm/php/p184.Fn37851
func Fn37851(*base.Module,int32,int32)int32
//go:linkname Fn37939 github.com/mpyw/gophper-wasm/php/p187.Fn37939
func Fn37939(*base.Module,int32,int32,int32)int32
//go:linkname Fn37983 github.com/mpyw/gophper-wasm/php/p267.Fn37983
func Fn37983(*base.Module,int32,int32,int32)int32
//go:linkname Fn37985 github.com/mpyw/gophper-wasm/php/p223.Fn37985
func Fn37985(*base.Module,int32,int32)int32
//go:linkname Fn37989 github.com/mpyw/gophper-wasm/php/p225.Fn37989
func Fn37989(*base.Module,int32,int32)int32
//go:linkname Fn37990 github.com/mpyw/gophper-wasm/php/p265.Fn37990
func Fn37990(*base.Module,int32,int32)int32
//go:linkname Fn37997 github.com/mpyw/gophper-wasm/php/p172.Fn37997
func Fn37997(*base.Module,int32)int32
//go:linkname Fn38022 github.com/mpyw/gophper-wasm/php/p67.Fn38022
func Fn38022(*base.Module,int32)int32
//go:linkname Fn38023 github.com/mpyw/gophper-wasm/php/p130.Fn38023
func Fn38023(*base.Module,int32)
//go:linkname Fn38025 github.com/mpyw/gophper-wasm/php/p155.Fn38025
func Fn38025(*base.Module,int32,int32)int32
//go:linkname Fn38027 github.com/mpyw/gophper-wasm/php/p216.Fn38027
func Fn38027(*base.Module,int32,int32)int32
