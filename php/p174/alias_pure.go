//go:build !arm64 && !amd64

package p174
import(base"github.com/mpyw/gophper-wasm/php/base"
_"unsafe"
)
//go:linkname Fn166 github.com/mpyw/gophper-wasm/php/p250.Fn166
func Fn166(*base.Module)int32
//go:linkname Fn195 github.com/mpyw/gophper-wasm/php/p251.Fn195
func Fn195(*base.Module,int32)
//go:linkname Fn270 github.com/mpyw/gophper-wasm/php/p191.Fn270
func Fn270(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn271 github.com/mpyw/gophper-wasm/php/p231.Fn271
func Fn271(*base.Module,int32,int64,int64)
//go:linkname Fn307 github.com/mpyw/gophper-wasm/php/p256.Fn307
func Fn307(*base.Module,int32)
//go:linkname Fn337 github.com/mpyw/gophper-wasm/php/p1.Fn337
func Fn337(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn352 github.com/mpyw/gophper-wasm/php/p55.Fn352
func Fn352(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn355 github.com/mpyw/gophper-wasm/php/p160.Fn355
func Fn355(*base.Module,int32,int32,int32)
//go:linkname Fn368 github.com/mpyw/gophper-wasm/php/p273.Fn368
func Fn368(*base.Module)int32
//go:linkname Fn369 github.com/mpyw/gophper-wasm/php/p271.Fn369
func Fn369(*base.Module,int32)
//go:linkname Fn371 github.com/mpyw/gophper-wasm/php/p268.Fn371
func Fn371(*base.Module,int32)int32
//go:linkname Fn373 github.com/mpyw/gophper-wasm/php/p273.Fn373
func Fn373(*base.Module,int32)
//go:linkname Fn374 github.com/mpyw/gophper-wasm/php/p271.Fn374
func Fn374(*base.Module,int32)int32
//go:linkname Fn378 github.com/mpyw/gophper-wasm/php/p258.Fn378
func Fn378(*base.Module,int32)
//go:linkname Fn387 github.com/mpyw/gophper-wasm/php/p130.Fn387
func Fn387(*base.Module,int32,int32)
//go:linkname Fn390 github.com/mpyw/gophper-wasm/php/p159.Fn390
func Fn390(*base.Module,int32)
//go:linkname Fn391 github.com/mpyw/gophper-wasm/php/p181.Fn391
func Fn391(*base.Module,int32,int64)
//go:linkname Fn954 github.com/mpyw/gophper-wasm/php/p197.Fn954
func Fn954(*base.Module,int32,int32,int32)int32
//go:linkname Fn1045 github.com/mpyw/gophper-wasm/php/p270.Fn1045
func Fn1045(*base.Module,int32)
//go:linkname Fn1051 github.com/mpyw/gophper-wasm/php/p237.Fn1051
func Fn1051(*base.Module,int32,int32)int32
//go:linkname Fn1053 github.com/mpyw/gophper-wasm/php/p216.Fn1053
func Fn1053(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn1060 github.com/mpyw/gophper-wasm/php/p182.Fn1060
func Fn1060(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn1381 github.com/mpyw/gophper-wasm/php/p256.Fn1381
func Fn1381(*base.Module,int32,int32)int32
//go:linkname Fn1382 github.com/mpyw/gophper-wasm/php/p203.Fn1382
func Fn1382(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn1427 github.com/mpyw/gophper-wasm/php/p271.Fn1427
func Fn1427(*base.Module,int32,int32,int32)
//go:linkname Fn1428 github.com/mpyw/gophper-wasm/php/p268.Fn1428
func Fn1428(*base.Module,int32,int32)
//go:linkname Fn1578 github.com/mpyw/gophper-wasm/php/p215.Fn1578
func Fn1578(*base.Module,int32,int32)
//go:linkname Fn1769 github.com/mpyw/gophper-wasm/php/p270.Fn1769
func Fn1769(*base.Module,int32,int32,int32)int32
//go:linkname Fn1795 github.com/mpyw/gophper-wasm/php/p269.Fn1795
func Fn1795(*base.Module)int32
//go:linkname Fn2427 github.com/mpyw/gophper-wasm/php/p173.Fn2427
func Fn2427(*base.Module,int32,int32,int32,int32,int32,int64)int32
//go:linkname Fn2571 github.com/mpyw/gophper-wasm/php/p13.Fn2571
func Fn2571(*base.Module,int32)int32
//go:linkname Fn2577 github.com/mpyw/gophper-wasm/php/p62.Fn2577
func Fn2577(*base.Module,int32)int32
//go:linkname Fn2589 github.com/mpyw/gophper-wasm/php/p144.Fn2589
func Fn2589(*base.Module,int32)int32
//go:linkname Fn2596 github.com/mpyw/gophper-wasm/php/p149.Fn2596
func Fn2596(*base.Module,int32)int32
//go:linkname Fn2629 github.com/mpyw/gophper-wasm/php/p251.Fn2629
func Fn2629(*base.Module,int32,int32,int32)int32
//go:linkname Fn2669 github.com/mpyw/gophper-wasm/php/p273.Fn2669
func Fn2669(*base.Module,int32)int32
//go:linkname Fn2678 github.com/mpyw/gophper-wasm/php/p69.Fn2678
func Fn2678(*base.Module,int32)int32
//go:linkname Fn2700 github.com/mpyw/gophper-wasm/php/p161.Fn2700
func Fn2700(*base.Module,int32)int32
//go:linkname Fn2704 github.com/mpyw/gophper-wasm/php/p166.Fn2704
func Fn2704(*base.Module,int32)int32
//go:linkname Fn3088 github.com/mpyw/gophper-wasm/php/p238.Fn3088
func Fn3088(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn3096 github.com/mpyw/gophper-wasm/php/p266.Fn3096
func Fn3096(*base.Module,int32)
//go:linkname Fn3104 github.com/mpyw/gophper-wasm/php/p272.Fn3104
func Fn3104(*base.Module,int32,int32)
//go:linkname Fn3674 github.com/mpyw/gophper-wasm/php/p72.Fn3674
func Fn3674(*base.Module,int32,int32,int32)int32
//go:linkname Fn6374 github.com/mpyw/gophper-wasm/php/p229.Fn6374
func Fn6374(*base.Module,int32,int32)int32
//go:linkname Fn6483 github.com/mpyw/gophper-wasm/php/p164.Fn6483
func Fn6483(*base.Module,int32,int32,int32,int32)
//go:linkname Fn6484 github.com/mpyw/gophper-wasm/php/p198.Fn6484
func Fn6484(*base.Module,int32,int32,int32)
//go:linkname Fn6523 github.com/mpyw/gophper-wasm/php/p255.Fn6523
func Fn6523(*base.Module,int32,int32,int32)
//go:linkname Fn6524 github.com/mpyw/gophper-wasm/php/p272.Fn6524
func Fn6524(*base.Module,int32,int32)
//go:linkname Fn6526 github.com/mpyw/gophper-wasm/php/p256.Fn6526
func Fn6526(*base.Module,int32,int32,int32,int32)
//go:linkname Fn9068 github.com/mpyw/gophper-wasm/php/p222.Fn9068
func Fn9068(*base.Module,int32)int32
//go:linkname Fn9135 github.com/mpyw/gophper-wasm/php/p110.Fn9135
func Fn9135(*base.Module,int32,int32,int32)int32
//go:linkname Fn10551 github.com/mpyw/gophper-wasm/php/p263.Fn10551
func Fn10551(*base.Module,int32)
//go:linkname Fn10879 github.com/mpyw/gophper-wasm/php/p272.Fn10879
func Fn10879(*base.Module,int32,int32)int32
//go:linkname Fn10881 github.com/mpyw/gophper-wasm/php/p273.Fn10881
func Fn10881(*base.Module,int32)int32
//go:linkname Fn10898 github.com/mpyw/gophper-wasm/php/p70.Fn10898
func Fn10898(*base.Module,int32,int32,int32,int32)
//go:linkname Fn11115 github.com/mpyw/gophper-wasm/php/p150.Fn11115
func Fn11115(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11147 github.com/mpyw/gophper-wasm/php/p263.Fn11147
func Fn11147(*base.Module,int32)int32
//go:linkname Fn11185 github.com/mpyw/gophper-wasm/php/p244.Fn11185
func Fn11185(*base.Module)
//go:linkname Fn11188 github.com/mpyw/gophper-wasm/php/p253.Fn11188
func Fn11188(*base.Module,int32)
//go:linkname Fn11207 github.com/mpyw/gophper-wasm/php/p153.Fn11207
func Fn11207(*base.Module,int32,int32)int32
//go:linkname Fn11211 github.com/mpyw/gophper-wasm/php/p186.Fn11211
func Fn11211(*base.Module,int32,int32,int32)int32
//go:linkname Fn11213 github.com/mpyw/gophper-wasm/php/p259.Fn11213
func Fn11213(*base.Module,int32)int32
//go:linkname Fn11221 github.com/mpyw/gophper-wasm/php/p220.Fn11221
func Fn11221(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11225 github.com/mpyw/gophper-wasm/php/p137.Fn11225
func Fn11225(*base.Module,int32,int64,int32)int32
//go:linkname Fn11241 github.com/mpyw/gophper-wasm/php/p147.Fn11241
func Fn11241(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn11250 github.com/mpyw/gophper-wasm/php/p223.Fn11250
func Fn11250(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11413 github.com/mpyw/gophper-wasm/php/p147.Fn11413
func Fn11413(*base.Module,int32)int32
//go:linkname Fn11415 github.com/mpyw/gophper-wasm/php/p226.Fn11415
func Fn11415(*base.Module,int32)
//go:linkname Fn11438 github.com/mpyw/gophper-wasm/php/p249.Fn11438
func Fn11438(*base.Module)int32
//go:linkname Fn11440 github.com/mpyw/gophper-wasm/php/p249.Fn11440
func Fn11440(*base.Module)int32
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
//go:linkname Fn11471 github.com/mpyw/gophper-wasm/php/p243.Fn11471
func Fn11471(*base.Module,int32)int32
//go:linkname Fn11476 github.com/mpyw/gophper-wasm/php/p259.Fn11476
func Fn11476(*base.Module,int32,int32,int32)int32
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
//go:linkname Fn11533 github.com/mpyw/gophper-wasm/php/p264.Fn11533
func Fn11533(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11534 github.com/mpyw/gophper-wasm/php/p270.Fn11534
func Fn11534(*base.Module,int32,int32,int32)int32
//go:linkname Fn11538 github.com/mpyw/gophper-wasm/php/p270.Fn11538
func Fn11538(*base.Module,int32,int32,int32)int32
//go:linkname Fn11539 github.com/mpyw/gophper-wasm/php/p244.Fn11539
func Fn11539(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11547 github.com/mpyw/gophper-wasm/php/p165.Fn11547
func Fn11547(*base.Module,int32,int32)int32
//go:linkname Fn11548 github.com/mpyw/gophper-wasm/php/p168.Fn11548
func Fn11548(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn11550 github.com/mpyw/gophper-wasm/php/p258.Fn11550
func Fn11550(*base.Module,int32,int32,int32,int64)
//go:linkname Fn11639 github.com/mpyw/gophper-wasm/php/p221.Fn11639
func Fn11639(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn11835 github.com/mpyw/gophper-wasm/php/p270.Fn11835
func Fn11835(*base.Module,int32)int32
//go:linkname Fn11948 github.com/mpyw/gophper-wasm/php/p221.Fn11948
func Fn11948(*base.Module,int32,int32,int64,int32,int32)int32
//go:linkname Fn11968 github.com/mpyw/gophper-wasm/php/p263.Fn11968
func Fn11968(*base.Module)
//go:linkname Fn11970 github.com/mpyw/gophper-wasm/php/p254.Fn11970
func Fn11970(*base.Module,int32,int32,int64)int32
//go:linkname Fn11991 github.com/mpyw/gophper-wasm/php/p263.Fn11991
func Fn11991(*base.Module,int32,int64,int32,int32)int32
//go:linkname Fn12023 github.com/mpyw/gophper-wasm/php/p243.Fn12023
func Fn12023(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn12060 github.com/mpyw/gophper-wasm/php/p186.Fn12060
func Fn12060(*base.Module,int32,int32,int32,int32)int32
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
//go:linkname Fn13270 github.com/mpyw/gophper-wasm/php/p193.Fn13270
func Fn13270(*base.Module,int32,int32,int32)
//go:linkname Fn13285 github.com/mpyw/gophper-wasm/php/p242.Fn13285
func Fn13285(*base.Module,int32,int32,int32)int32
//go:linkname Fn13286 github.com/mpyw/gophper-wasm/php/p206.Fn13286
func Fn13286(*base.Module,int32,int32,int32)int32
//go:linkname Fn13361 github.com/mpyw/gophper-wasm/php/p128.Fn13361
func Fn13361(*base.Module,int32,int32,int32)
//go:linkname Fn13362 github.com/mpyw/gophper-wasm/php/p188.Fn13362
func Fn13362(*base.Module,int32,int32,int32)int32
//go:linkname Fn13363 github.com/mpyw/gophper-wasm/php/p217.Fn13363
func Fn13363(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn13364 github.com/mpyw/gophper-wasm/php/p218.Fn13364
func Fn13364(*base.Module,int32,int32)
//go:linkname Fn13505 github.com/mpyw/gophper-wasm/php/p236.Fn13505
func Fn13505(*base.Module,int32,int32,int32)int32
//go:linkname Fn13565 github.com/mpyw/gophper-wasm/php/p270.Fn13565
func Fn13565(*base.Module,int32)
//go:linkname Fn13596 github.com/mpyw/gophper-wasm/php/p232.Fn13596
func Fn13596(*base.Module,int32)
//go:linkname Fn13644 github.com/mpyw/gophper-wasm/php/p270.Fn13644
func Fn13644(*base.Module,int32)
//go:linkname Fn13647 github.com/mpyw/gophper-wasm/php/p235.Fn13647
func Fn13647(*base.Module,int64)int32
//go:linkname Fn13655 github.com/mpyw/gophper-wasm/php/p178.Fn13655
func Fn13655(*base.Module,int32)int32
//go:linkname Fn13669 github.com/mpyw/gophper-wasm/php/p263.Fn13669
func Fn13669(*base.Module,int32)int32
//go:linkname Fn13677 github.com/mpyw/gophper-wasm/php/p124.Fn13677
func Fn13677(*base.Module,int32,int32,int32)int32
//go:linkname Fn13743 github.com/mpyw/gophper-wasm/php/p249.Fn13743
func Fn13743(*base.Module,int32,int32,int32)int32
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
//go:linkname Fn13878 github.com/mpyw/gophper-wasm/php/p261.Fn13878
func Fn13878(*base.Module,int32,int32)
//go:linkname Fn13879 github.com/mpyw/gophper-wasm/php/p267.Fn13879
func Fn13879(*base.Module,int32,int32)
//go:linkname Fn14034 github.com/mpyw/gophper-wasm/php/p262.Fn14034
func Fn14034(*base.Module,int32,int32,int32)int32
//go:linkname Fn14042 github.com/mpyw/gophper-wasm/php/p200.Fn14042
func Fn14042(*base.Module,int32)int32
//go:linkname Fn14064 github.com/mpyw/gophper-wasm/php/p111.Fn14064
func Fn14064(*base.Module,int32,int32,int32)int32
//go:linkname Fn14066 github.com/mpyw/gophper-wasm/php/p180.Fn14066
func Fn14066(*base.Module,int32,int32)int32
//go:linkname Fn14134 github.com/mpyw/gophper-wasm/php/p270.Fn14134
func Fn14134(*base.Module,int32,int64,int32)int32
//go:linkname Fn14135 github.com/mpyw/gophper-wasm/php/p252.Fn14135
func Fn14135(*base.Module,int32,int32)int32
//go:linkname Fn14136 github.com/mpyw/gophper-wasm/php/p265.Fn14136
func Fn14136(*base.Module,int32)
//go:linkname Fn14137 github.com/mpyw/gophper-wasm/php/p234.Fn14137
func Fn14137(*base.Module,int32,int32,int32)int32
//go:linkname Fn14139 github.com/mpyw/gophper-wasm/php/p271.Fn14139
func Fn14139(*base.Module,int32,int32,int32)
//go:linkname Fn14140 github.com/mpyw/gophper-wasm/php/p271.Fn14140
func Fn14140(*base.Module,int32,int32,int32)
//go:linkname Fn14141 github.com/mpyw/gophper-wasm/php/p272.Fn14141
func Fn14141(*base.Module,int32)
//go:linkname Fn14142 github.com/mpyw/gophper-wasm/php/p272.Fn14142
func Fn14142(*base.Module,int32)
//go:linkname Fn14143 github.com/mpyw/gophper-wasm/php/p265.Fn14143
func Fn14143(*base.Module,int32,int32,int32)int32
//go:linkname Fn14144 github.com/mpyw/gophper-wasm/php/p214.Fn14144
func Fn14144(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn14294 github.com/mpyw/gophper-wasm/php/p262.Fn14294
func Fn14294(*base.Module,int32,int32,int32)
//go:linkname Fn14306 github.com/mpyw/gophper-wasm/php/p224.Fn14306
func Fn14306(*base.Module,int32,int32,int32)int32
//go:linkname Fn14365 github.com/mpyw/gophper-wasm/php/p271.Fn14365
func Fn14365(*base.Module,int32,int32)
//go:linkname Fn14471 github.com/mpyw/gophper-wasm/php/p135.Fn14471
func Fn14471(*base.Module,int32,int32)
//go:linkname Fn15043 github.com/mpyw/gophper-wasm/php/p195.Fn15043
func Fn15043(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn15094 github.com/mpyw/gophper-wasm/php/p261.Fn15094
func Fn15094(*base.Module,int32,int32)
//go:linkname Fn15102 github.com/mpyw/gophper-wasm/php/p271.Fn15102
func Fn15102(*base.Module,int32,int32,int32)int32
//go:linkname Fn15109 github.com/mpyw/gophper-wasm/php/p98.Fn15109
func Fn15109(*base.Module,int32)
//go:linkname Fn15124 github.com/mpyw/gophper-wasm/php/p266.Fn15124
func Fn15124(*base.Module,int32)int32
//go:linkname Fn15129 github.com/mpyw/gophper-wasm/php/p262.Fn15129
func Fn15129(*base.Module,int32)
//go:linkname Fn15147 github.com/mpyw/gophper-wasm/php/p200.Fn15147
func Fn15147(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn15164 github.com/mpyw/gophper-wasm/php/p271.Fn15164
func Fn15164(*base.Module,int32,int32)int32
//go:linkname Fn15167 github.com/mpyw/gophper-wasm/php/p272.Fn15167
func Fn15167(*base.Module,int32,int32,int32)int32
//go:linkname Fn15436 github.com/mpyw/gophper-wasm/php/p257.Fn15436
func Fn15436(*base.Module,int32,int32)int32
//go:linkname Fn15548 github.com/mpyw/gophper-wasm/php/p259.Fn15548
func Fn15548(*base.Module,int32)
//go:linkname Fn15551 github.com/mpyw/gophper-wasm/php/p225.Fn15551
func Fn15551(*base.Module,int32)int32
//go:linkname Fn15552 github.com/mpyw/gophper-wasm/php/p222.Fn15552
func Fn15552(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn15577 github.com/mpyw/gophper-wasm/php/p263.Fn15577
func Fn15577(*base.Module,int32,int32)int32
//go:linkname Fn15578 github.com/mpyw/gophper-wasm/php/p261.Fn15578
func Fn15578(*base.Module,int32)int32
//go:linkname Fn15581 github.com/mpyw/gophper-wasm/php/p267.Fn15581
func Fn15581(*base.Module,int32,int32)int32
//go:linkname Fn15592 github.com/mpyw/gophper-wasm/php/p236.Fn15592
func Fn15592(*base.Module,int32,int32)int32
//go:linkname Fn15604 github.com/mpyw/gophper-wasm/php/p263.Fn15604
func Fn15604(*base.Module,int32,int32,int32,int32,int32,int32)
//go:linkname Fn15605 github.com/mpyw/gophper-wasm/php/p73.Fn15605
func Fn15605(*base.Module,int32,int32)int32
//go:linkname Fn15606 github.com/mpyw/gophper-wasm/php/p255.Fn15606
func Fn15606(*base.Module,int32)
//go:linkname Fn15708 github.com/mpyw/gophper-wasm/php/p194.Fn15708
func Fn15708(*base.Module,int32,int32)int32
//go:linkname Fn15715 github.com/mpyw/gophper-wasm/php/p266.Fn15715
func Fn15715(*base.Module,int32,int32,int32)
//go:linkname Fn15716 github.com/mpyw/gophper-wasm/php/p161.Fn15716
func Fn15716(*base.Module,int32)
//go:linkname Fn15737 github.com/mpyw/gophper-wasm/php/p183.Fn15737
func Fn15737(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn15790 github.com/mpyw/gophper-wasm/php/p234.Fn15790
func Fn15790(*base.Module,int32)
//go:linkname Fn16134 github.com/mpyw/gophper-wasm/php/p144.Fn16134
func Fn16134(*base.Module,int32,int32)int32
//go:linkname Fn16137 github.com/mpyw/gophper-wasm/php/p193.Fn16137
func Fn16137(*base.Module,int32,int32,int32,int32)
//go:linkname Fn16460 github.com/mpyw/gophper-wasm/php/p258.Fn16460
func Fn16460(*base.Module,int32,int32,int32)int32
//go:linkname Fn17001 github.com/mpyw/gophper-wasm/php/p266.Fn17001
func Fn17001(*base.Module,int32)int32
//go:linkname Fn17002 github.com/mpyw/gophper-wasm/php/p242.Fn17002
func Fn17002(*base.Module,int32,int32)int32
//go:linkname Fn17003 github.com/mpyw/gophper-wasm/php/p273.Fn17003
func Fn17003(*base.Module,int32,int32)int32
//go:linkname Fn17040 github.com/mpyw/gophper-wasm/php/p270.Fn17040
func Fn17040(*base.Module,int32,int32)int32
//go:linkname Fn17052 github.com/mpyw/gophper-wasm/php/p267.Fn17052
func Fn17052(*base.Module,int32)
//go:linkname Fn17056 github.com/mpyw/gophper-wasm/php/p268.Fn17056
func Fn17056(*base.Module,int32,int32)int32
//go:linkname Fn17094 github.com/mpyw/gophper-wasm/php/p271.Fn17094
func Fn17094(*base.Module,int32,int32)
//go:linkname Fn17203 github.com/mpyw/gophper-wasm/php/p273.Fn17203
func Fn17203(*base.Module,int32,int32)int32
//go:linkname Fn17307 github.com/mpyw/gophper-wasm/php/p263.Fn17307
func Fn17307(*base.Module,int32)
//go:linkname Fn17308 github.com/mpyw/gophper-wasm/php/p271.Fn17308
func Fn17308(*base.Module)int32
//go:linkname Fn17310 github.com/mpyw/gophper-wasm/php/p235.Fn17310
func Fn17310(*base.Module,int32,int32)int32
//go:linkname Fn17397 github.com/mpyw/gophper-wasm/php/p194.Fn17397
func Fn17397(*base.Module,int32,int32)int32
//go:linkname Fn17613 github.com/mpyw/gophper-wasm/php/p238.Fn17613
func Fn17613(*base.Module,int32,int32,int32,int32,int32)int32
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
//go:linkname Fn18031 github.com/mpyw/gophper-wasm/php/p158.Fn18031
func Fn18031(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn18080 github.com/mpyw/gophper-wasm/php/p271.Fn18080
func Fn18080(*base.Module,int32)int32
//go:linkname Fn18082 github.com/mpyw/gophper-wasm/php/p270.Fn18082
func Fn18082(*base.Module,int32)int32
//go:linkname Fn18324 github.com/mpyw/gophper-wasm/php/p155.Fn18324
func Fn18324(*base.Module,int32,int32,int32)
//go:linkname Fn18325 github.com/mpyw/gophper-wasm/php/p213.Fn18325
func Fn18325(*base.Module,int32,int32,int32,int32)
//go:linkname Fn18401 github.com/mpyw/gophper-wasm/php/p247.Fn18401
func Fn18401(*base.Module,int32)int32
//go:linkname Fn18402 github.com/mpyw/gophper-wasm/php/p266.Fn18402
func Fn18402(*base.Module,int32)
//go:linkname Fn18403 github.com/mpyw/gophper-wasm/php/p268.Fn18403
func Fn18403(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn18405 github.com/mpyw/gophper-wasm/php/p271.Fn18405
func Fn18405(*base.Module,int32,int32,int32)int32
//go:linkname Fn18407 github.com/mpyw/gophper-wasm/php/p267.Fn18407
func Fn18407(*base.Module,int32)
//go:linkname Fn18480 github.com/mpyw/gophper-wasm/php/p273.Fn18480
func Fn18480(*base.Module,int32)
//go:linkname Fn18616 github.com/mpyw/gophper-wasm/php/p265.Fn18616
func Fn18616(*base.Module,int32)int32
//go:linkname Fn18617 github.com/mpyw/gophper-wasm/php/p234.Fn18617
func Fn18617(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn18622 github.com/mpyw/gophper-wasm/php/p261.Fn18622
func Fn18622(*base.Module,int32)
//go:linkname Fn18626 github.com/mpyw/gophper-wasm/php/p272.Fn18626
func Fn18626(*base.Module,int32)int32
//go:linkname Fn18720 github.com/mpyw/gophper-wasm/php/p266.Fn18720
func Fn18720(*base.Module,int32,int32,int32,int32)int32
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
//go:linkname Fn18836 github.com/mpyw/gophper-wasm/php/p271.Fn18836
func Fn18836(*base.Module,int32,int32,int32,int32)
//go:linkname Fn18855 github.com/mpyw/gophper-wasm/php/p270.Fn18855
func Fn18855(*base.Module,int32,int32,int32)int32
//go:linkname Fn19296 github.com/mpyw/gophper-wasm/php/p245.Fn19296
func Fn19296(*base.Module,int32)int32
//go:linkname Fn19299 github.com/mpyw/gophper-wasm/php/p258.Fn19299
func Fn19299(*base.Module,int32,int32)int32
//go:linkname Fn19300 github.com/mpyw/gophper-wasm/php/p265.Fn19300
func Fn19300(*base.Module,int32,int32,int32)
//go:linkname Fn19455 github.com/mpyw/gophper-wasm/php/p268.Fn19455
func Fn19455(*base.Module,int32)
//go:linkname Fn19622 github.com/mpyw/gophper-wasm/php/p203.Fn19622
func Fn19622(*base.Module,int32)int32
//go:linkname Fn22852 github.com/mpyw/gophper-wasm/php/p261.Fn22852
func Fn22852(*base.Module,int32,int32)
//go:linkname Fn22857 github.com/mpyw/gophper-wasm/php/p25.Fn22857
func Fn22857(*base.Module)int32
//go:linkname Fn22861 github.com/mpyw/gophper-wasm/php/p217.Fn22861
func Fn22861(*base.Module,int32,int64)int32
//go:linkname Fn22866 github.com/mpyw/gophper-wasm/php/p25.Fn22866
func Fn22866(*base.Module,int32,int32)int32
//go:linkname Fn22872 github.com/mpyw/gophper-wasm/php/p25.Fn22872
func Fn22872(*base.Module,int32,int64)int32
//go:linkname Fn22913 github.com/mpyw/gophper-wasm/php/p25.Fn22913
func Fn22913(*base.Module,int32,int32,int32)
//go:linkname Fn22916 github.com/mpyw/gophper-wasm/php/p271.Fn22916
func Fn22916(*base.Module,int32,int64)
//go:linkname Fn22924 github.com/mpyw/gophper-wasm/php/p222.Fn22924
func Fn22924(*base.Module,int32)int32
//go:linkname Fn23042 github.com/mpyw/gophper-wasm/php/p270.Fn23042
func Fn23042(*base.Module,int32,int32,int32)int32
//go:linkname Fn23084 github.com/mpyw/gophper-wasm/php/p273.Fn23084
func Fn23084(*base.Module,int32)int32
//go:linkname Fn23099 github.com/mpyw/gophper-wasm/php/p74.Fn23099
func Fn23099(*base.Module,int32,int32,int32)int32
//go:linkname Fn23414 github.com/mpyw/gophper-wasm/php/p134.Fn23414
func Fn23414(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn23496 github.com/mpyw/gophper-wasm/php/p220.Fn23496
func Fn23496(*base.Module,int32,int32,int32)
//go:linkname Fn23630 github.com/mpyw/gophper-wasm/php/p253.Fn23630
func Fn23630(*base.Module,int32,int32,int32)
//go:linkname Fn23633 github.com/mpyw/gophper-wasm/php/p205.Fn23633
func Fn23633(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn23634 github.com/mpyw/gophper-wasm/php/p184.Fn23634
func Fn23634(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn23870 github.com/mpyw/gophper-wasm/php/p219.Fn23870
func Fn23870(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn25806 github.com/mpyw/gophper-wasm/php/p255.Fn25806
func Fn25806(*base.Module,int32,int32)
//go:linkname Fn25812 github.com/mpyw/gophper-wasm/php/p270.Fn25812
func Fn25812(*base.Module,int32,int32)
//go:linkname Fn25813 github.com/mpyw/gophper-wasm/php/p265.Fn25813
func Fn25813(*base.Module,int32,int32)
//go:linkname Fn25814 github.com/mpyw/gophper-wasm/php/p269.Fn25814
func Fn25814(*base.Module,int32,int32)
//go:linkname Fn25816 github.com/mpyw/gophper-wasm/php/p264.Fn25816
func Fn25816(*base.Module,int32,int32)
//go:linkname Fn25817 github.com/mpyw/gophper-wasm/php/p257.Fn25817
func Fn25817(*base.Module,int32,int32)
//go:linkname Fn25824 github.com/mpyw/gophper-wasm/php/p267.Fn25824
func Fn25824(*base.Module,int32,int32)
//go:linkname Fn25827 github.com/mpyw/gophper-wasm/php/p267.Fn25827
func Fn25827(*base.Module,int32,int32)int32
//go:linkname Fn25828 github.com/mpyw/gophper-wasm/php/p245.Fn25828
func Fn25828(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn25846 github.com/mpyw/gophper-wasm/php/p229.Fn25846
func Fn25846(*base.Module,int32,int32,int32)int32
//go:linkname Fn25848 github.com/mpyw/gophper-wasm/php/p246.Fn25848
func Fn25848(*base.Module,int32,int32)int32
//go:linkname Fn26098 github.com/mpyw/gophper-wasm/php/p268.Fn26098
func Fn26098(*base.Module,int32,int32,int32,int32)
//go:linkname Fn26112 github.com/mpyw/gophper-wasm/php/p273.Fn26112
func Fn26112(*base.Module,int32)int32
//go:linkname Fn26114 github.com/mpyw/gophper-wasm/php/p272.Fn26114
func Fn26114(*base.Module,int32)
//go:linkname Fn26119 github.com/mpyw/gophper-wasm/php/p271.Fn26119
func Fn26119(*base.Module,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn26121 github.com/mpyw/gophper-wasm/php/p271.Fn26121
func Fn26121(*base.Module,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn26124 github.com/mpyw/gophper-wasm/php/p270.Fn26124
func Fn26124(*base.Module,int32,int32,int32,int32,int32,int32)
//go:linkname Fn26125 github.com/mpyw/gophper-wasm/php/p237.Fn26125
func Fn26125(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn26127 github.com/mpyw/gophper-wasm/php/p237.Fn26127
func Fn26127(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn26128 github.com/mpyw/gophper-wasm/php/p266.Fn26128
func Fn26128(*base.Module,int32,int32,int32,int32,int32,int32)
//go:linkname Fn27108 github.com/mpyw/gophper-wasm/php/p231.Fn27108
func Fn27108(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn29663 github.com/mpyw/gophper-wasm/php/p237.Fn29663
func Fn29663(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn29665 github.com/mpyw/gophper-wasm/php/p271.Fn29665
func Fn29665(*base.Module,int32)int32
//go:linkname Fn30705 github.com/mpyw/gophper-wasm/php/p272.Fn30705
func Fn30705(*base.Module,int32,int32)
//go:linkname Fn31681 github.com/mpyw/gophper-wasm/php/p258.Fn31681
func Fn31681(*base.Module,int32,int32)float64
//go:linkname Fn31688 github.com/mpyw/gophper-wasm/php/p222.Fn31688
func Fn31688(*base.Module,int32,int32,int32)
//go:linkname Fn31689 github.com/mpyw/gophper-wasm/php/p166.Fn31689
func Fn31689(*base.Module,int32,int32,int32,int32)
//go:linkname Fn31690 github.com/mpyw/gophper-wasm/php/p136.Fn31690
func Fn31690(*base.Module,int32,int32,int32,int32,int32,int32)
//go:linkname Fn31691 github.com/mpyw/gophper-wasm/php/p125.Fn31691
func Fn31691(*base.Module,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn32038 github.com/mpyw/gophper-wasm/php/p267.Fn32038
func Fn32038(*base.Module,int32,float64)int32
//go:linkname Fn32044 github.com/mpyw/gophper-wasm/php/p213.Fn32044
func Fn32044(*base.Module,int32)int32
//go:linkname Fn32057 github.com/mpyw/gophper-wasm/php/p264.Fn32057
func Fn32057(*base.Module,int32,int32,int32)
//go:linkname Fn32064 github.com/mpyw/gophper-wasm/php/p264.Fn32064
func Fn32064(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn32068 github.com/mpyw/gophper-wasm/php/p272.Fn32068
func Fn32068(*base.Module,int32)int32
//go:linkname Fn32082 github.com/mpyw/gophper-wasm/php/p271.Fn32082
func Fn32082(*base.Module,int32,int32)
//go:linkname Fn32429 github.com/mpyw/gophper-wasm/php/p210.Fn32429
func Fn32429(*base.Module,int32,float64)
//go:linkname Fn32450 github.com/mpyw/gophper-wasm/php/p132.Fn32450
func Fn32450(*base.Module,int32,int32,int32)
//go:linkname Fn32623 github.com/mpyw/gophper-wasm/php/p271.Fn32623
func Fn32623(*base.Module,int32)int32
//go:linkname Fn33092 github.com/mpyw/gophper-wasm/php/p167.Fn33092
func Fn33092(*base.Module,int32,int32,int32,int32,float64,int32)int32
//go:linkname Fn33792 github.com/mpyw/gophper-wasm/php/p271.Fn33792
func Fn33792(*base.Module,int32,int32)float64
//go:linkname Fn33815 github.com/mpyw/gophper-wasm/php/p251.Fn33815
func Fn33815(*base.Module,int32,int32,int32,int32,int32,int32)
//go:linkname Fn33817 github.com/mpyw/gophper-wasm/php/p272.Fn33817
func Fn33817(*base.Module,int32)int32
//go:linkname Fn34278 github.com/mpyw/gophper-wasm/php/p208.Fn34278
func Fn34278(*base.Module,int32)int32
//go:linkname Fn34280 github.com/mpyw/gophper-wasm/php/p266.Fn34280
func Fn34280(*base.Module,int32)
//go:linkname Fn34489 github.com/mpyw/gophper-wasm/php/p246.Fn34489
func Fn34489(*base.Module,int32,int32,int32,int32)
//go:linkname Fn35250 github.com/mpyw/gophper-wasm/php/p229.Fn35250
func Fn35250(*base.Module,int32,int32)int32
//go:linkname Fn35252 github.com/mpyw/gophper-wasm/php/p34.Fn35252
func Fn35252(*base.Module,int32,int32,int32,int32)
//go:linkname Fn35512 github.com/mpyw/gophper-wasm/php/p246.Fn35512
func Fn35512(*base.Module,int32,int32,int32)int32
//go:linkname Fn35521 github.com/mpyw/gophper-wasm/php/p267.Fn35521
func Fn35521(*base.Module,int32)int32
//go:linkname Fn35529 github.com/mpyw/gophper-wasm/php/p252.Fn35529
func Fn35529(*base.Module,int32,int32)int32
//go:linkname Fn35554 github.com/mpyw/gophper-wasm/php/p247.Fn35554
func Fn35554(*base.Module,int32)int32
//go:linkname Fn35556 github.com/mpyw/gophper-wasm/php/p262.Fn35556
func Fn35556(*base.Module,int32,int32,int32)
//go:linkname Fn35560 github.com/mpyw/gophper-wasm/php/p264.Fn35560
func Fn35560(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn35766 github.com/mpyw/gophper-wasm/php/p271.Fn35766
func Fn35766(*base.Module,int32)int32
//go:linkname Fn35785 github.com/mpyw/gophper-wasm/php/p272.Fn35785
func Fn35785(*base.Module,int32,int32,int32,int32,int32,int32)
//go:linkname Fn35787 github.com/mpyw/gophper-wasm/php/p272.Fn35787
func Fn35787(*base.Module,int32,int32,int32,int32,int32,int32)
//go:linkname Fn35910 github.com/mpyw/gophper-wasm/php/p29.Fn35910
func Fn35910(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn35914 github.com/mpyw/gophper-wasm/php/p269.Fn35914
func Fn35914(*base.Module,int32,int32,int32)int32
//go:linkname Fn35919 github.com/mpyw/gophper-wasm/php/p269.Fn35919
func Fn35919(*base.Module,int32)
//go:linkname Fn35922 github.com/mpyw/gophper-wasm/php/p257.Fn35922
func Fn35922(*base.Module,int32)int32
//go:linkname Fn35929 github.com/mpyw/gophper-wasm/php/p235.Fn35929
func Fn35929(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn35965 github.com/mpyw/gophper-wasm/php/p29.Fn35965
func Fn35965(*base.Module,int32,int32,int32)int32
//go:linkname Fn36001 github.com/mpyw/gophper-wasm/php/p249.Fn36001
func Fn36001(*base.Module,int32,int32,int32)
//go:linkname Fn36711 github.com/mpyw/gophper-wasm/php/p169.Fn36711
func Fn36711(*base.Module,int32)int32
//go:linkname Fn36712 github.com/mpyw/gophper-wasm/php/p227.Fn36712
func Fn36712(*base.Module,int32,int32,int32,int64)int32
//go:linkname Fn36713 github.com/mpyw/gophper-wasm/php/p265.Fn36713
func Fn36713(*base.Module,int32,int32,int32)
//go:linkname Fn36731 github.com/mpyw/gophper-wasm/php/p189.Fn36731
func Fn36731(*base.Module,int32,int32,int32)int32
//go:linkname Fn36743 github.com/mpyw/gophper-wasm/php/p245.Fn36743
func Fn36743(*base.Module,int32,int32)int32
//go:linkname Fn36752 github.com/mpyw/gophper-wasm/php/p248.Fn36752
func Fn36752(*base.Module,int32)int32
//go:linkname Fn36871 github.com/mpyw/gophper-wasm/php/p76.Fn36871
func Fn36871(*base.Module,int32,int32,int32)int32
//go:linkname Fn37205 github.com/mpyw/gophper-wasm/php/p177.Fn37205
func Fn37205(*base.Module,int32,float64,int32,int32,int32,int32,int32)
//go:linkname Fn37650 github.com/mpyw/gophper-wasm/php/p175.Fn37650
func Fn37650(*base.Module,int32,int32,int32,int32)
//go:linkname Fn37651 github.com/mpyw/gophper-wasm/php/p198.Fn37651
func Fn37651(*base.Module,int32,int32)
//go:linkname Fn37740 github.com/mpyw/gophper-wasm/php/p256.Fn37740
func Fn37740(*base.Module,int32,int32,int32,int64)int32
//go:linkname Fn37745 github.com/mpyw/gophper-wasm/php/p272.Fn37745
func Fn37745(*base.Module,int32,int64,int32)int32
//go:linkname Fn37754 github.com/mpyw/gophper-wasm/php/p272.Fn37754
func Fn37754(*base.Module,int32,int32)int32
//go:linkname Fn37763 github.com/mpyw/gophper-wasm/php/p272.Fn37763
func Fn37763(*base.Module)
//go:linkname Fn37838 github.com/mpyw/gophper-wasm/php/p272.Fn37838
func Fn37838(*base.Module,int32)int32
//go:linkname Fn37851 github.com/mpyw/gophper-wasm/php/p184.Fn37851
func Fn37851(*base.Module,int32,int32)int32
//go:linkname Fn37860 github.com/mpyw/gophper-wasm/php/p206.Fn37860
func Fn37860(*base.Module,float64)float64
//go:linkname Fn37863 github.com/mpyw/gophper-wasm/php/p256.Fn37863
func Fn37863(*base.Module,float64,float64)float64
//go:linkname Fn37864 github.com/mpyw/gophper-wasm/php/p82.Fn37864
func Fn37864(*base.Module,float64,int32)int32
//go:linkname Fn37865 github.com/mpyw/gophper-wasm/php/p255.Fn37865
func Fn37865(*base.Module,float64,float64,int32)float64
//go:linkname Fn37866 github.com/mpyw/gophper-wasm/php/p248.Fn37866
func Fn37866(*base.Module,float64)float64
//go:linkname Fn37887 github.com/mpyw/gophper-wasm/php/p143.Fn37887
func Fn37887(*base.Module,float64,float64)float64
//go:linkname Fn37892 github.com/mpyw/gophper-wasm/php/p248.Fn37892
func Fn37892(*base.Module,float64)float64
//go:linkname Fn37894 github.com/mpyw/gophper-wasm/php/p217.Fn37894
func Fn37894(*base.Module,float64,float64,int32)float64
//go:linkname Fn37895 github.com/mpyw/gophper-wasm/php/p259.Fn37895
func Fn37895(*base.Module,float64)float64
//go:linkname Fn37926 github.com/mpyw/gophper-wasm/php/p228.Fn37926
func Fn37926(*base.Module,int32)int32
//go:linkname Fn37989 github.com/mpyw/gophper-wasm/php/p225.Fn37989
func Fn37989(*base.Module,int32,int32)int32
//go:linkname Fn37990 github.com/mpyw/gophper-wasm/php/p265.Fn37990
func Fn37990(*base.Module,int32,int32)int32
//go:linkname Fn37997 github.com/mpyw/gophper-wasm/php/p172.Fn37997
func Fn37997(*base.Module,int32)int32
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
