//go:build !arm64 && !amd64

package p158
import(base"github.com/mpyw/gophper-wasm/php/base"
_"unsafe"
)
//go:linkname Fn166 github.com/mpyw/gophper-wasm/php/p250.Fn166
func Fn166(*base.Module)int32
//go:linkname Fn358 github.com/mpyw/gophper-wasm/php/p231.Fn358
func Fn358(*base.Module,int32,int64,int32)int32
//go:linkname Fn359 github.com/mpyw/gophper-wasm/php/p242.Fn359
func Fn359(*base.Module,int64,int32)int32
//go:linkname Fn368 github.com/mpyw/gophper-wasm/php/p273.Fn368
func Fn368(*base.Module)int32
//go:linkname Fn369 github.com/mpyw/gophper-wasm/php/p271.Fn369
func Fn369(*base.Module,int32)
//go:linkname Fn370 github.com/mpyw/gophper-wasm/php/p267.Fn370
func Fn370(*base.Module,int32,int32)int32
//go:linkname Fn372 github.com/mpyw/gophper-wasm/php/p273.Fn372
func Fn372(*base.Module)int32
//go:linkname Fn377 github.com/mpyw/gophper-wasm/php/p271.Fn377
func Fn377(*base.Module,int32)
//go:linkname Fn380 github.com/mpyw/gophper-wasm/php/p264.Fn380
func Fn380(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn386 github.com/mpyw/gophper-wasm/php/p262.Fn386
func Fn386(*base.Module,int32)int64
//go:linkname Fn391 github.com/mpyw/gophper-wasm/php/p181.Fn391
func Fn391(*base.Module,int32,int64)
//go:linkname Fn641 github.com/mpyw/gophper-wasm/php/p261.Fn641
func Fn641(*base.Module,int32)
//go:linkname Fn3090 github.com/mpyw/gophper-wasm/php/p250.Fn3090
func Fn3090(*base.Module,int32,int32,int32)int32
//go:linkname Fn3096 github.com/mpyw/gophper-wasm/php/p266.Fn3096
func Fn3096(*base.Module,int32)
//go:linkname Fn3097 github.com/mpyw/gophper-wasm/php/p231.Fn3097
func Fn3097(*base.Module,int32,int32)
//go:linkname Fn3101 github.com/mpyw/gophper-wasm/php/p272.Fn3101
func Fn3101(*base.Module,int32,int32)
//go:linkname Fn3115 github.com/mpyw/gophper-wasm/php/p258.Fn3115
func Fn3115(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn3523 github.com/mpyw/gophper-wasm/php/p228.Fn3523
func Fn3523(*base.Module,int32,int32,int32)int32
//go:linkname Fn3524 github.com/mpyw/gophper-wasm/php/p161.Fn3524
func Fn3524(*base.Module,int32,int32,int32)int32
//go:linkname Fn4407 github.com/mpyw/gophper-wasm/php/p211.Fn4407
func Fn4407(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn4408 github.com/mpyw/gophper-wasm/php/p188.Fn4408
func Fn4408(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn4434 github.com/mpyw/gophper-wasm/php/p114.Fn4434
func Fn4434(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn4757 github.com/mpyw/gophper-wasm/php/p219.Fn4757
func Fn4757(*base.Module,int32,int32,int32)
//go:linkname Fn5482 github.com/mpyw/gophper-wasm/php/p209.Fn5482
func Fn5482(*base.Module,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn6055 github.com/mpyw/gophper-wasm/php/p230.Fn6055
func Fn6055(*base.Module,int32)
//go:linkname Fn6483 github.com/mpyw/gophper-wasm/php/p164.Fn6483
func Fn6483(*base.Module,int32,int32,int32,int32)
//go:linkname Fn6484 github.com/mpyw/gophper-wasm/php/p198.Fn6484
func Fn6484(*base.Module,int32,int32,int32)
//go:linkname Fn6489 github.com/mpyw/gophper-wasm/php/p268.Fn6489
func Fn6489(*base.Module,int32,int32,int32)int32
//go:linkname Fn6501 github.com/mpyw/gophper-wasm/php/p217.Fn6501
func Fn6501(*base.Module,int32,int32)int32
//go:linkname Fn6508 github.com/mpyw/gophper-wasm/php/p272.Fn6508
func Fn6508(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn6521 github.com/mpyw/gophper-wasm/php/p250.Fn6521
func Fn6521(*base.Module,int32,int64)
//go:linkname Fn6523 github.com/mpyw/gophper-wasm/php/p255.Fn6523
func Fn6523(*base.Module,int32,int32,int32)
//go:linkname Fn6524 github.com/mpyw/gophper-wasm/php/p272.Fn6524
func Fn6524(*base.Module,int32,int32)
//go:linkname Fn6526 github.com/mpyw/gophper-wasm/php/p256.Fn6526
func Fn6526(*base.Module,int32,int32,int32,int32)
//go:linkname Fn6590 github.com/mpyw/gophper-wasm/php/p263.Fn6590
func Fn6590(*base.Module,int32)int32
//go:linkname Fn6595 github.com/mpyw/gophper-wasm/php/p260.Fn6595
func Fn6595(*base.Module,int32)int32
//go:linkname Fn9452 github.com/mpyw/gophper-wasm/php/p270.Fn9452
func Fn9452(*base.Module,int32,int32,int32)
//go:linkname Fn9457 github.com/mpyw/gophper-wasm/php/p261.Fn9457
func Fn9457(*base.Module)int32
//go:linkname Fn9459 github.com/mpyw/gophper-wasm/php/p268.Fn9459
func Fn9459(*base.Module,int32)
//go:linkname Fn9916 github.com/mpyw/gophper-wasm/php/p265.Fn9916
func Fn9916(*base.Module,int32,int32)int32
//go:linkname Fn9947 github.com/mpyw/gophper-wasm/php/p226.Fn9947
func Fn9947(*base.Module,int32,int32,int32)
//go:linkname Fn9949 github.com/mpyw/gophper-wasm/php/p268.Fn9949
func Fn9949(*base.Module,int32,int32)int32
//go:linkname Fn10216 github.com/mpyw/gophper-wasm/php/p124.Fn10216
func Fn10216(*base.Module,int32,int32)int32
//go:linkname Fn10881 github.com/mpyw/gophper-wasm/php/p273.Fn10881
func Fn10881(*base.Module,int32)int32
//go:linkname Fn10894 github.com/mpyw/gophper-wasm/php/p219.Fn10894
func Fn10894(*base.Module,int32,int32)
//go:linkname Fn10898 github.com/mpyw/gophper-wasm/php/p70.Fn10898
func Fn10898(*base.Module,int32,int32,int32,int32)
//go:linkname Fn11147 github.com/mpyw/gophper-wasm/php/p263.Fn11147
func Fn11147(*base.Module,int32)int32
//go:linkname Fn11205 github.com/mpyw/gophper-wasm/php/p244.Fn11205
func Fn11205(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11229 github.com/mpyw/gophper-wasm/php/p143.Fn11229
func Fn11229(*base.Module,int32,int32)int32
//go:linkname Fn11415 github.com/mpyw/gophper-wasm/php/p226.Fn11415
func Fn11415(*base.Module,int32)
//go:linkname Fn11436 github.com/mpyw/gophper-wasm/php/p249.Fn11436
func Fn11436(*base.Module)int32
//go:linkname Fn11450 github.com/mpyw/gophper-wasm/php/p248.Fn11450
func Fn11450(*base.Module)int32
//go:linkname Fn11462 github.com/mpyw/gophper-wasm/php/p29.Fn11462
func Fn11462(*base.Module,int32)int32
//go:linkname Fn11463 github.com/mpyw/gophper-wasm/php/p120.Fn11463
func Fn11463(*base.Module,int32,int32)int32
//go:linkname Fn11465 github.com/mpyw/gophper-wasm/php/p23.Fn11465
func Fn11465(*base.Module,int32,int32,int32)int32
//go:linkname Fn11467 github.com/mpyw/gophper-wasm/php/p247.Fn11467
func Fn11467(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11470 github.com/mpyw/gophper-wasm/php/p261.Fn11470
func Fn11470(*base.Module,int32,int32)int32
//go:linkname Fn11474 github.com/mpyw/gophper-wasm/php/p269.Fn11474
func Fn11474(*base.Module,int32)int32
//go:linkname Fn11479 github.com/mpyw/gophper-wasm/php/p258.Fn11479
func Fn11479(*base.Module,int32,int32,int32,int32)int32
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
//go:linkname Fn11520 github.com/mpyw/gophper-wasm/php/p269.Fn11520
func Fn11520(*base.Module,int32,int32)int32
//go:linkname Fn11523 github.com/mpyw/gophper-wasm/php/p263.Fn11523
func Fn11523(*base.Module,int32,int32)int32
//go:linkname Fn11524 github.com/mpyw/gophper-wasm/php/p263.Fn11524
func Fn11524(*base.Module,int32,int32)int32
//go:linkname Fn11526 github.com/mpyw/gophper-wasm/php/p269.Fn11526
func Fn11526(*base.Module,int32,int32,int32)int32
//go:linkname Fn11538 github.com/mpyw/gophper-wasm/php/p270.Fn11538
func Fn11538(*base.Module,int32,int32,int32)int32
//go:linkname Fn11639 github.com/mpyw/gophper-wasm/php/p221.Fn11639
func Fn11639(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn11646 github.com/mpyw/gophper-wasm/php/p173.Fn11646
func Fn11646(*base.Module,int32,int32)int32
//go:linkname Fn11837 github.com/mpyw/gophper-wasm/php/p237.Fn11837
func Fn11837(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11847 github.com/mpyw/gophper-wasm/php/p178.Fn11847
func Fn11847(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11863 github.com/mpyw/gophper-wasm/php/p268.Fn11863
func Fn11863(*base.Module)
//go:linkname Fn11891 github.com/mpyw/gophper-wasm/php/p35.Fn11891
func Fn11891(*base.Module,int32,int32)
//go:linkname Fn11892 github.com/mpyw/gophper-wasm/php/p210.Fn11892
func Fn11892(*base.Module,int32,int32,int32)
//go:linkname Fn11970 github.com/mpyw/gophper-wasm/php/p254.Fn11970
func Fn11970(*base.Module,int32,int32,int64)int32
//go:linkname Fn12065 github.com/mpyw/gophper-wasm/php/p270.Fn12065
func Fn12065(*base.Module,int32,int32,int32)int32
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
//go:linkname Fn12280 github.com/mpyw/gophper-wasm/php/p246.Fn12280
func Fn12280(*base.Module,int32,int32,int32)int32
//go:linkname Fn12307 github.com/mpyw/gophper-wasm/php/p245.Fn12307
func Fn12307(*base.Module,int32,int32,int32,int32)
//go:linkname Fn12308 github.com/mpyw/gophper-wasm/php/p204.Fn12308
func Fn12308(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn13207 github.com/mpyw/gophper-wasm/php/p178.Fn13207
func Fn13207(*base.Module,int32)
//go:linkname Fn13251 github.com/mpyw/gophper-wasm/php/p214.Fn13251
func Fn13251(*base.Module,int32,int32,int32)int32
//go:linkname Fn13254 github.com/mpyw/gophper-wasm/php/p193.Fn13254
func Fn13254(*base.Module)int32
//go:linkname Fn13257 github.com/mpyw/gophper-wasm/php/p252.Fn13257
func Fn13257(*base.Module,int32)int32
//go:linkname Fn13269 github.com/mpyw/gophper-wasm/php/p216.Fn13269
func Fn13269(*base.Module,int32)
//go:linkname Fn13279 github.com/mpyw/gophper-wasm/php/p55.Fn13279
func Fn13279(*base.Module,int32)int32
//go:linkname Fn13285 github.com/mpyw/gophper-wasm/php/p242.Fn13285
func Fn13285(*base.Module,int32,int32,int32)int32
//go:linkname Fn13286 github.com/mpyw/gophper-wasm/php/p206.Fn13286
func Fn13286(*base.Module,int32,int32,int32)int32
//go:linkname Fn13292 github.com/mpyw/gophper-wasm/php/p231.Fn13292
func Fn13292(*base.Module,int32,int32,int32,int32)
//go:linkname Fn13293 github.com/mpyw/gophper-wasm/php/p203.Fn13293
func Fn13293(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn13297 github.com/mpyw/gophper-wasm/php/p167.Fn13297
func Fn13297(*base.Module,int32,int64,int32)int32
//go:linkname Fn13300 github.com/mpyw/gophper-wasm/php/p175.Fn13300
func Fn13300(*base.Module,int32,int64,int32)int32
//go:linkname Fn13308 github.com/mpyw/gophper-wasm/php/p192.Fn13308
func Fn13308(*base.Module,int32,int32)
//go:linkname Fn13315 github.com/mpyw/gophper-wasm/php/p177.Fn13315
func Fn13315(*base.Module,int32)
//go:linkname Fn13345 github.com/mpyw/gophper-wasm/php/p183.Fn13345
func Fn13345(*base.Module,int32,int32)int32
//go:linkname Fn13355 github.com/mpyw/gophper-wasm/php/p230.Fn13355
func Fn13355(*base.Module,int32,int32,int32)int32
//go:linkname Fn13356 github.com/mpyw/gophper-wasm/php/p234.Fn13356
func Fn13356(*base.Module,int32,int32)int32
//go:linkname Fn13385 github.com/mpyw/gophper-wasm/php/p232.Fn13385
func Fn13385(*base.Module,int32,int32)
//go:linkname Fn13408 github.com/mpyw/gophper-wasm/php/p267.Fn13408
func Fn13408(*base.Module,int32,int32)
//go:linkname Fn13494 github.com/mpyw/gophper-wasm/php/p107.Fn13494
func Fn13494(*base.Module,int32)int32
//go:linkname Fn13506 github.com/mpyw/gophper-wasm/php/p232.Fn13506
func Fn13506(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn13538 github.com/mpyw/gophper-wasm/php/p152.Fn13538
func Fn13538(*base.Module,int32)int32
//go:linkname Fn13540 github.com/mpyw/gophper-wasm/php/p270.Fn13540
func Fn13540(*base.Module,int32)int32
//go:linkname Fn13549 github.com/mpyw/gophper-wasm/php/p230.Fn13549
func Fn13549(*base.Module,int32,int32,int32)int32
//go:linkname Fn13592 github.com/mpyw/gophper-wasm/php/p267.Fn13592
func Fn13592(*base.Module,int32,int32)int32
//go:linkname Fn13596 github.com/mpyw/gophper-wasm/php/p232.Fn13596
func Fn13596(*base.Module,int32)
//go:linkname Fn13637 github.com/mpyw/gophper-wasm/php/p163.Fn13637
func Fn13637(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn13641 github.com/mpyw/gophper-wasm/php/p182.Fn13641
func Fn13641(*base.Module,int32,int32)int64
//go:linkname Fn13646 github.com/mpyw/gophper-wasm/php/p162.Fn13646
func Fn13646(*base.Module,int32)
//go:linkname Fn13649 github.com/mpyw/gophper-wasm/php/p178.Fn13649
func Fn13649(*base.Module,int32)int32
//go:linkname Fn13655 github.com/mpyw/gophper-wasm/php/p178.Fn13655
func Fn13655(*base.Module,int32)int32
//go:linkname Fn13668 github.com/mpyw/gophper-wasm/php/p246.Fn13668
func Fn13668(*base.Module,int32)int32
//go:linkname Fn13685 github.com/mpyw/gophper-wasm/php/p153.Fn13685
func Fn13685(*base.Module,int32,int32)int32
//go:linkname Fn13691 github.com/mpyw/gophper-wasm/php/p248.Fn13691
func Fn13691(*base.Module,int32,int32)int32
//go:linkname Fn13716 github.com/mpyw/gophper-wasm/php/p222.Fn13716
func Fn13716(*base.Module,int32,int32)int32
//go:linkname Fn13743 github.com/mpyw/gophper-wasm/php/p249.Fn13743
func Fn13743(*base.Module,int32,int32,int32)int32
//go:linkname Fn13748 github.com/mpyw/gophper-wasm/php/p253.Fn13748
func Fn13748(*base.Module,int32,int32)
//go:linkname Fn13772 github.com/mpyw/gophper-wasm/php/p271.Fn13772
func Fn13772(*base.Module,int32)int64
//go:linkname Fn13786 github.com/mpyw/gophper-wasm/php/p241.Fn13786
func Fn13786(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn13787 github.com/mpyw/gophper-wasm/php/p59.Fn13787
func Fn13787(*base.Module,int32,int32)float64
//go:linkname Fn13802 github.com/mpyw/gophper-wasm/php/p269.Fn13802
func Fn13802(*base.Module,int32)
//go:linkname Fn13803 github.com/mpyw/gophper-wasm/php/p257.Fn13803
func Fn13803(*base.Module,int32)
//go:linkname Fn13852 github.com/mpyw/gophper-wasm/php/p67.Fn13852
func Fn13852(*base.Module,int32,int32,int32)int32
//go:linkname Fn13870 github.com/mpyw/gophper-wasm/php/p268.Fn13870
func Fn13870(*base.Module,int32,int32,int32)
//go:linkname Fn14000 github.com/mpyw/gophper-wasm/php/p18.Fn14000
func Fn14000(*base.Module)int32
//go:linkname Fn14444 github.com/mpyw/gophper-wasm/php/p265.Fn14444
func Fn14444(*base.Module,int32,int32)int32
//go:linkname Fn14468 github.com/mpyw/gophper-wasm/php/p199.Fn14468
func Fn14468(*base.Module,int32)int32
//go:linkname Fn14469 github.com/mpyw/gophper-wasm/php/p246.Fn14469
func Fn14469(*base.Module,int32,int32)
//go:linkname Fn14613 github.com/mpyw/gophper-wasm/php/p270.Fn14613
func Fn14613(*base.Module,int32,int32,int32,int32)
//go:linkname Fn14747 github.com/mpyw/gophper-wasm/php/p112.Fn14747
func Fn14747(*base.Module,int32,int32)int32
//go:linkname Fn14752 github.com/mpyw/gophper-wasm/php/p233.Fn14752
func Fn14752(*base.Module,int32,int32,int32)int32
//go:linkname Fn14753 github.com/mpyw/gophper-wasm/php/p271.Fn14753
func Fn14753(*base.Module,int32,int32,int32)int32
//go:linkname Fn14754 github.com/mpyw/gophper-wasm/php/p272.Fn14754
func Fn14754(*base.Module,int32,int32,int32)int32
//go:linkname Fn15057 github.com/mpyw/gophper-wasm/php/p203.Fn15057
func Fn15057(*base.Module,int32,int32,int32)int32
//go:linkname Fn15059 github.com/mpyw/gophper-wasm/php/p16.Fn15059
func Fn15059(*base.Module,int32)int32
//go:linkname Fn15177 github.com/mpyw/gophper-wasm/php/p220.Fn15177
func Fn15177(*base.Module,int32,int32)int32
//go:linkname Fn15275 github.com/mpyw/gophper-wasm/php/p269.Fn15275
func Fn15275(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn15278 github.com/mpyw/gophper-wasm/php/p255.Fn15278
func Fn15278(*base.Module,int32,int32,int32)
//go:linkname Fn15280 github.com/mpyw/gophper-wasm/php/p238.Fn15280
func Fn15280(*base.Module,int32)int32
//go:linkname Fn15283 github.com/mpyw/gophper-wasm/php/p201.Fn15283
func Fn15283(*base.Module,int32)
//go:linkname Fn15347 github.com/mpyw/gophper-wasm/php/p254.Fn15347
func Fn15347(*base.Module,int32,int32)int32
//go:linkname Fn15578 github.com/mpyw/gophper-wasm/php/p261.Fn15578
func Fn15578(*base.Module,int32)int32
//go:linkname Fn15581 github.com/mpyw/gophper-wasm/php/p267.Fn15581
func Fn15581(*base.Module,int32,int32)int32
//go:linkname Fn16142 github.com/mpyw/gophper-wasm/php/p232.Fn16142
func Fn16142(*base.Module,int32)
//go:linkname Fn16145 github.com/mpyw/gophper-wasm/php/p226.Fn16145
func Fn16145(*base.Module,int32,int32)
//go:linkname Fn16162 github.com/mpyw/gophper-wasm/php/p174.Fn16162
func Fn16162(*base.Module,int32,int32)int32
//go:linkname Fn16163 github.com/mpyw/gophper-wasm/php/p262.Fn16163
func Fn16163(*base.Module,int32)int32
//go:linkname Fn16165 github.com/mpyw/gophper-wasm/php/p235.Fn16165
func Fn16165(*base.Module,int32)int32
//go:linkname Fn16170 github.com/mpyw/gophper-wasm/php/p241.Fn16170
func Fn16170(*base.Module,int32)int32
//go:linkname Fn16215 github.com/mpyw/gophper-wasm/php/p175.Fn16215
func Fn16215(*base.Module,int32,int32)
//go:linkname Fn17239 github.com/mpyw/gophper-wasm/php/p270.Fn17239
func Fn17239(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn17278 github.com/mpyw/gophper-wasm/php/p213.Fn17278
func Fn17278(*base.Module,int32)int32
//go:linkname Fn17304 github.com/mpyw/gophper-wasm/php/p230.Fn17304
func Fn17304(*base.Module,int32)int32
//go:linkname Fn17307 github.com/mpyw/gophper-wasm/php/p263.Fn17307
func Fn17307(*base.Module,int32)
//go:linkname Fn17308 github.com/mpyw/gophper-wasm/php/p271.Fn17308
func Fn17308(*base.Module)int32
//go:linkname Fn17316 github.com/mpyw/gophper-wasm/php/p268.Fn17316
func Fn17316(*base.Module,int32,int32)int32
//go:linkname Fn17387 github.com/mpyw/gophper-wasm/php/p268.Fn17387
func Fn17387(*base.Module,int32,int32,int32)int32
//go:linkname Fn17397 github.com/mpyw/gophper-wasm/php/p194.Fn17397
func Fn17397(*base.Module,int32,int32)int32
//go:linkname Fn17398 github.com/mpyw/gophper-wasm/php/p194.Fn17398
func Fn17398(*base.Module,int32,int32)int32
//go:linkname Fn17928 github.com/mpyw/gophper-wasm/php/p74.Fn17928
func Fn17928(*base.Module)
//go:linkname Fn17929 github.com/mpyw/gophper-wasm/php/p74.Fn17929
func Fn17929(*base.Module,int32,int32,int32)
//go:linkname Fn17930 github.com/mpyw/gophper-wasm/php/p74.Fn17930
func Fn17930(*base.Module,int32,int32,int32,int32)
//go:linkname Fn18027 github.com/mpyw/gophper-wasm/php/p249.Fn18027
func Fn18027(*base.Module,int32)int32
//go:linkname Fn18051 github.com/mpyw/gophper-wasm/php/p266.Fn18051
func Fn18051(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn18070 github.com/mpyw/gophper-wasm/php/p242.Fn18070
func Fn18070(*base.Module,int32)int32
//go:linkname Fn18078 github.com/mpyw/gophper-wasm/php/p255.Fn18078
func Fn18078(*base.Module,int32)int32
//go:linkname Fn18394 github.com/mpyw/gophper-wasm/php/p262.Fn18394
func Fn18394(*base.Module,int32,int32,int32)int32
//go:linkname Fn18826 github.com/mpyw/gophper-wasm/php/p74.Fn18826
func Fn18826(*base.Module,int32,int32,int32)int32
//go:linkname Fn18829 github.com/mpyw/gophper-wasm/php/p267.Fn18829
func Fn18829(*base.Module,int32,int32,int32)
//go:linkname Fn18831 github.com/mpyw/gophper-wasm/php/p265.Fn18831
func Fn18831(*base.Module,int32,int32,int32,int32)
//go:linkname Fn18832 github.com/mpyw/gophper-wasm/php/p270.Fn18832
func Fn18832(*base.Module,int32,int32)
//go:linkname Fn18900 github.com/mpyw/gophper-wasm/php/p190.Fn18900
func Fn18900(*base.Module,int32,int32)int32
//go:linkname Fn18963 github.com/mpyw/gophper-wasm/php/p216.Fn18963
func Fn18963(*base.Module,int32)
//go:linkname Fn19055 github.com/mpyw/gophper-wasm/php/p238.Fn19055
func Fn19055(*base.Module,int32)int32
//go:linkname Fn19057 github.com/mpyw/gophper-wasm/php/p272.Fn19057
func Fn19057(*base.Module,int32)int32
//go:linkname Fn19065 github.com/mpyw/gophper-wasm/php/p239.Fn19065
func Fn19065(*base.Module,int32)int32
//go:linkname Fn19282 github.com/mpyw/gophper-wasm/php/p243.Fn19282
func Fn19282(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn19365 github.com/mpyw/gophper-wasm/php/p269.Fn19365
func Fn19365(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn22429 github.com/mpyw/gophper-wasm/php/p203.Fn22429
func Fn22429(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn22857 github.com/mpyw/gophper-wasm/php/p25.Fn22857
func Fn22857(*base.Module)int32
//go:linkname Fn22861 github.com/mpyw/gophper-wasm/php/p217.Fn22861
func Fn22861(*base.Module,int32,int64)int32
//go:linkname Fn22866 github.com/mpyw/gophper-wasm/php/p25.Fn22866
func Fn22866(*base.Module,int32,int32)int32
//go:linkname Fn22877 github.com/mpyw/gophper-wasm/php/p253.Fn22877
func Fn22877(*base.Module,int32,int32)int32
//go:linkname Fn22913 github.com/mpyw/gophper-wasm/php/p25.Fn22913
func Fn22913(*base.Module,int32,int32,int32)
//go:linkname Fn22917 github.com/mpyw/gophper-wasm/php/p153.Fn22917
func Fn22917(*base.Module,int32,int32,int64,int32,int32)int32
//go:linkname Fn22991 github.com/mpyw/gophper-wasm/php/p230.Fn22991
func Fn22991(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn23037 github.com/mpyw/gophper-wasm/php/p187.Fn23037
func Fn23037(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn23282 github.com/mpyw/gophper-wasm/php/p215.Fn23282
func Fn23282(*base.Module,int32,int64)int32
//go:linkname Fn23462 github.com/mpyw/gophper-wasm/php/p132.Fn23462
func Fn23462(*base.Module,int32,int32)int32
//go:linkname Fn23494 github.com/mpyw/gophper-wasm/php/p171.Fn23494
func Fn23494(*base.Module,int32,int32,int32)
//go:linkname Fn23639 github.com/mpyw/gophper-wasm/php/p198.Fn23639
func Fn23639(*base.Module,int32,int32,int32,int32)
//go:linkname Fn24085 github.com/mpyw/gophper-wasm/php/p187.Fn24085
func Fn24085(*base.Module,int32,int32)
//go:linkname Fn24086 github.com/mpyw/gophper-wasm/php/p204.Fn24086
func Fn24086(*base.Module,int32,int32)int32
//go:linkname Fn24104 github.com/mpyw/gophper-wasm/php/p169.Fn24104
func Fn24104(*base.Module,int32,int32,int32)
//go:linkname Fn24181 github.com/mpyw/gophper-wasm/php/p238.Fn24181
func Fn24181(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn24323 github.com/mpyw/gophper-wasm/php/p268.Fn24323
func Fn24323(*base.Module,int32)int32
//go:linkname Fn24486 github.com/mpyw/gophper-wasm/php/p257.Fn24486
func Fn24486(*base.Module,int32,int32,int32)
//go:linkname Fn24489 github.com/mpyw/gophper-wasm/php/p265.Fn24489
func Fn24489(*base.Module,int32,int32,int32)
//go:linkname Fn24573 github.com/mpyw/gophper-wasm/php/p207.Fn24573
func Fn24573(*base.Module,int32,int32)
//go:linkname Fn25812 github.com/mpyw/gophper-wasm/php/p270.Fn25812
func Fn25812(*base.Module,int32,int32)
//go:linkname Fn25816 github.com/mpyw/gophper-wasm/php/p264.Fn25816
func Fn25816(*base.Module,int32,int32)
//go:linkname Fn25846 github.com/mpyw/gophper-wasm/php/p229.Fn25846
func Fn25846(*base.Module,int32,int32,int32)int32
//go:linkname Fn25847 github.com/mpyw/gophper-wasm/php/p174.Fn25847
func Fn25847(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn26112 github.com/mpyw/gophper-wasm/php/p273.Fn26112
func Fn26112(*base.Module,int32)int32
//go:linkname Fn26162 github.com/mpyw/gophper-wasm/php/p168.Fn26162
func Fn26162(*base.Module,int32,int32,int32,int32)
//go:linkname Fn26780 github.com/mpyw/gophper-wasm/php/p77.Fn26780
func Fn26780(*base.Module)
//go:linkname Fn27229 github.com/mpyw/gophper-wasm/php/p83.Fn27229
func Fn27229(*base.Module,int32,int32,int32)
//go:linkname Fn27230 github.com/mpyw/gophper-wasm/php/p260.Fn27230
func Fn27230(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn29050 github.com/mpyw/gophper-wasm/php/p69.Fn29050
func Fn29050(*base.Module,int32,int32,int32)int32
//go:linkname Fn29312 github.com/mpyw/gophper-wasm/php/p159.Fn29312
func Fn29312(*base.Module,int32,int32,int32,int32)
//go:linkname Fn29485 github.com/mpyw/gophper-wasm/php/p264.Fn29485
func Fn29485(*base.Module,int32,int32)float64
//go:linkname Fn29518 github.com/mpyw/gophper-wasm/php/p268.Fn29518
func Fn29518(*base.Module,float64,float64,float64,float64,int32)int32
//go:linkname Fn30498 github.com/mpyw/gophper-wasm/php/p223.Fn30498
func Fn30498(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn30499 github.com/mpyw/gophper-wasm/php/p238.Fn30499
func Fn30499(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn30744 github.com/mpyw/gophper-wasm/php/p255.Fn30744
func Fn30744(*base.Module,int32,int32)int32
//go:linkname Fn31104 github.com/mpyw/gophper-wasm/php/p154.Fn31104
func Fn31104(*base.Module,int32,int32)int32
//go:linkname Fn32940 github.com/mpyw/gophper-wasm/php/p91.Fn32940
func Fn32940(*base.Module,int32,int32)
//go:linkname Fn33589 github.com/mpyw/gophper-wasm/php/p237.Fn33589
func Fn33589(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn33742 github.com/mpyw/gophper-wasm/php/p272.Fn33742
func Fn33742(*base.Module,int32)
//go:linkname Fn33748 github.com/mpyw/gophper-wasm/php/p272.Fn33748
func Fn33748(*base.Module,int32,int32)
//go:linkname Fn33787 github.com/mpyw/gophper-wasm/php/p256.Fn33787
func Fn33787(*base.Module,int32,int32)
//go:linkname Fn33790 github.com/mpyw/gophper-wasm/php/p271.Fn33790
func Fn33790(*base.Module,int32,int32)
//go:linkname Fn33791 github.com/mpyw/gophper-wasm/php/p271.Fn33791
func Fn33791(*base.Module,int32,int32)
//go:linkname Fn34278 github.com/mpyw/gophper-wasm/php/p208.Fn34278
func Fn34278(*base.Module,int32)int32
//go:linkname Fn34280 github.com/mpyw/gophper-wasm/php/p266.Fn34280
func Fn34280(*base.Module,int32)
//go:linkname Fn34576 github.com/mpyw/gophper-wasm/php/p241.Fn34576
func Fn34576(*base.Module,int32,int32,int32,int32)
//go:linkname Fn35194 github.com/mpyw/gophper-wasm/php/p250.Fn35194
func Fn35194(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn35352 github.com/mpyw/gophper-wasm/php/p240.Fn35352
func Fn35352(*base.Module,int32)int32
//go:linkname Fn35353 github.com/mpyw/gophper-wasm/php/p271.Fn35353
func Fn35353(*base.Module,int32)
//go:linkname Fn35355 github.com/mpyw/gophper-wasm/php/p235.Fn35355
func Fn35355(*base.Module,int32,int32,int32,int32)
//go:linkname Fn35357 github.com/mpyw/gophper-wasm/php/p44.Fn35357
func Fn35357(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn35370 github.com/mpyw/gophper-wasm/php/p252.Fn35370
func Fn35370(*base.Module,int32)int32
//go:linkname Fn35371 github.com/mpyw/gophper-wasm/php/p270.Fn35371
func Fn35371(*base.Module,int32)
//go:linkname Fn35512 github.com/mpyw/gophper-wasm/php/p246.Fn35512
func Fn35512(*base.Module,int32,int32,int32)int32
//go:linkname Fn35521 github.com/mpyw/gophper-wasm/php/p267.Fn35521
func Fn35521(*base.Module,int32)int32
//go:linkname Fn35529 github.com/mpyw/gophper-wasm/php/p252.Fn35529
func Fn35529(*base.Module,int32,int32)int32
//go:linkname Fn35641 github.com/mpyw/gophper-wasm/php/p256.Fn35641
func Fn35641(*base.Module,int32)
//go:linkname Fn35654 github.com/mpyw/gophper-wasm/php/p6.Fn35654
func Fn35654(*base.Module,int32,int32,int32)int32
//go:linkname Fn35666 github.com/mpyw/gophper-wasm/php/p6.Fn35666
func Fn35666(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn35679 github.com/mpyw/gophper-wasm/php/p6.Fn35679
func Fn35679(*base.Module,int32,int32,int32)int32
//go:linkname Fn35694 github.com/mpyw/gophper-wasm/php/p240.Fn35694
func Fn35694(*base.Module,int32,int32,int32)int32
//go:linkname Fn35766 github.com/mpyw/gophper-wasm/php/p271.Fn35766
func Fn35766(*base.Module,int32)int32
//go:linkname Fn35873 github.com/mpyw/gophper-wasm/php/p265.Fn35873
func Fn35873(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn35874 github.com/mpyw/gophper-wasm/php/p256.Fn35874
func Fn35874(*base.Module,int32)int32
//go:linkname Fn36001 github.com/mpyw/gophper-wasm/php/p249.Fn36001
func Fn36001(*base.Module,int32,int32,int32)
//go:linkname Fn36673 github.com/mpyw/gophper-wasm/php/p253.Fn36673
func Fn36673(*base.Module,int32,int32,int32)int32
//go:linkname Fn36674 github.com/mpyw/gophper-wasm/php/p252.Fn36674
func Fn36674(*base.Module,int32,int32,int32)int32
//go:linkname Fn36675 github.com/mpyw/gophper-wasm/php/p252.Fn36675
func Fn36675(*base.Module,int32,int32,int32)int32
//go:linkname Fn36687 github.com/mpyw/gophper-wasm/php/p259.Fn36687
func Fn36687(*base.Module,int32,int32,int32)int32
//go:linkname Fn36780 github.com/mpyw/gophper-wasm/php/p78.Fn36780
func Fn36780(*base.Module,int32)int32
//go:linkname Fn36783 github.com/mpyw/gophper-wasm/php/p240.Fn36783
func Fn36783(*base.Module,int32,int32)int32
//go:linkname Fn37099 github.com/mpyw/gophper-wasm/php/p235.Fn37099
func Fn37099(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn37155 github.com/mpyw/gophper-wasm/php/p249.Fn37155
func Fn37155(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn37195 github.com/mpyw/gophper-wasm/php/p253.Fn37195
func Fn37195(*base.Module,int32,int32)int32
//go:linkname Fn37541 github.com/mpyw/gophper-wasm/php/p265.Fn37541
func Fn37541(*base.Module,int32,int32)int32
//go:linkname Fn37542 github.com/mpyw/gophper-wasm/php/p267.Fn37542
func Fn37542(*base.Module,int32,int32)
//go:linkname Fn37545 github.com/mpyw/gophper-wasm/php/p254.Fn37545
func Fn37545(*base.Module,int32,int32)
//go:linkname Fn37588 github.com/mpyw/gophper-wasm/php/p271.Fn37588
func Fn37588(*base.Module,int32,int32)
//go:linkname Fn37658 github.com/mpyw/gophper-wasm/php/p177.Fn37658
func Fn37658(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn37745 github.com/mpyw/gophper-wasm/php/p272.Fn37745
func Fn37745(*base.Module,int32,int64,int32)int32
//go:linkname Fn37763 github.com/mpyw/gophper-wasm/php/p272.Fn37763
func Fn37763(*base.Module)
//go:linkname Fn37822 github.com/mpyw/gophper-wasm/php/p270.Fn37822
func Fn37822(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn37926 github.com/mpyw/gophper-wasm/php/p228.Fn37926
func Fn37926(*base.Module,int32)int32
//go:linkname Fn37939 github.com/mpyw/gophper-wasm/php/p187.Fn37939
func Fn37939(*base.Module,int32,int32,int32)int32
//go:linkname Fn37980 github.com/mpyw/gophper-wasm/php/p263.Fn37980
func Fn37980(*base.Module,int32,int32,int32)int32
//go:linkname Fn37982 github.com/mpyw/gophper-wasm/php/p223.Fn37982
func Fn37982(*base.Module,int32,int32,int32)int32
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
//go:linkname Fn38000 github.com/mpyw/gophper-wasm/php/p96.Fn38000
func Fn38000(*base.Module,int32,int32,int32)int32
//go:linkname Fn38022 github.com/mpyw/gophper-wasm/php/p67.Fn38022
func Fn38022(*base.Module,int32)int32
//go:linkname Fn38023 github.com/mpyw/gophper-wasm/php/p130.Fn38023
func Fn38023(*base.Module,int32)
//go:linkname Fn38025 github.com/mpyw/gophper-wasm/php/p155.Fn38025
func Fn38025(*base.Module,int32,int32)int32
