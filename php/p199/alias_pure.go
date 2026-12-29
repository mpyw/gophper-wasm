//go:build !arm64 && !amd64

package p199
import(base"github.com/mpyw/gophper-wasm/php/base"
_"unsafe"
)
//go:linkname Fn812 github.com/mpyw/gophper-wasm/php/p254.Fn812
func Fn812(*base.Module)int32
//go:linkname Fn815 github.com/mpyw/gophper-wasm/php/p198.Fn815
func Fn815(*base.Module,int32,int32)int32
//go:linkname Fn1427 github.com/mpyw/gophper-wasm/php/p271.Fn1427
func Fn1427(*base.Module,int32,int32,int32)
//go:linkname Fn1428 github.com/mpyw/gophper-wasm/php/p268.Fn1428
func Fn1428(*base.Module,int32,int32)
//go:linkname Fn1535 github.com/mpyw/gophper-wasm/php/p176.Fn1535
func Fn1535(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn1575 github.com/mpyw/gophper-wasm/php/p244.Fn1575
func Fn1575(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn1716 github.com/mpyw/gophper-wasm/php/p189.Fn1716
func Fn1716(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn2239 github.com/mpyw/gophper-wasm/php/p254.Fn2239
func Fn2239(*base.Module,int32,int32,int32)int32
//go:linkname Fn2244 github.com/mpyw/gophper-wasm/php/p248.Fn2244
func Fn2244(*base.Module,int32)int32
//go:linkname Fn2287 github.com/mpyw/gophper-wasm/php/p269.Fn2287
func Fn2287(*base.Module,int32)
//go:linkname Fn2288 github.com/mpyw/gophper-wasm/php/p212.Fn2288
func Fn2288(*base.Module,int32,int32)int32
//go:linkname Fn2289 github.com/mpyw/gophper-wasm/php/p232.Fn2289
func Fn2289(*base.Module,int32,int32)int32
//go:linkname Fn3096 github.com/mpyw/gophper-wasm/php/p266.Fn3096
func Fn3096(*base.Module,int32)
//go:linkname Fn3102 github.com/mpyw/gophper-wasm/php/p269.Fn3102
func Fn3102(*base.Module,int32,int32,int32)
//go:linkname Fn3104 github.com/mpyw/gophper-wasm/php/p272.Fn3104
func Fn3104(*base.Module,int32,int32)
//go:linkname Fn3165 github.com/mpyw/gophper-wasm/php/p218.Fn3165
func Fn3165(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn3205 github.com/mpyw/gophper-wasm/php/p171.Fn3205
func Fn3205(*base.Module,int32,int32,int32)
//go:linkname Fn3558 github.com/mpyw/gophper-wasm/php/p190.Fn3558
func Fn3558(*base.Module,int32,int32)
//go:linkname Fn3575 github.com/mpyw/gophper-wasm/php/p214.Fn3575
func Fn3575(*base.Module,int32,int32,int64)int32
//go:linkname Fn3762 github.com/mpyw/gophper-wasm/php/p271.Fn3762
func Fn3762(*base.Module,int32,int32)
//go:linkname Fn4884 github.com/mpyw/gophper-wasm/php/p98.Fn4884
func Fn4884(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn4899 github.com/mpyw/gophper-wasm/php/p249.Fn4899
func Fn4899(*base.Module,int32,int32)
//go:linkname Fn5089 github.com/mpyw/gophper-wasm/php/p270.Fn5089
func Fn5089(*base.Module,int32,int32,int32)
//go:linkname Fn5090 github.com/mpyw/gophper-wasm/php/p266.Fn5090
func Fn5090(*base.Module,int32,int32)
//go:linkname Fn5188 github.com/mpyw/gophper-wasm/php/p69.Fn5188
func Fn5188(*base.Module,int32,int32,int32)
//go:linkname Fn5192 github.com/mpyw/gophper-wasm/php/p225.Fn5192
func Fn5192(*base.Module,int32,int32,int32)
//go:linkname Fn5217 github.com/mpyw/gophper-wasm/php/p187.Fn5217
func Fn5217(*base.Module,int32)int32
//go:linkname Fn5231 github.com/mpyw/gophper-wasm/php/p270.Fn5231
func Fn5231(*base.Module,int32)
//go:linkname Fn5233 github.com/mpyw/gophper-wasm/php/p206.Fn5233
func Fn5233(*base.Module,int32)int32
//go:linkname Fn6483 github.com/mpyw/gophper-wasm/php/p164.Fn6483
func Fn6483(*base.Module,int32,int32,int32,int32)
//go:linkname Fn6521 github.com/mpyw/gophper-wasm/php/p250.Fn6521
func Fn6521(*base.Module,int32,int64)
//go:linkname Fn6524 github.com/mpyw/gophper-wasm/php/p272.Fn6524
func Fn6524(*base.Module,int32,int32)
//go:linkname Fn6526 github.com/mpyw/gophper-wasm/php/p256.Fn6526
func Fn6526(*base.Module,int32,int32,int32,int32)
//go:linkname Fn7352 github.com/mpyw/gophper-wasm/php/p259.Fn7352
func Fn7352(*base.Module,int32,int32)int32
//go:linkname Fn7368 github.com/mpyw/gophper-wasm/php/p125.Fn7368
func Fn7368(*base.Module)int32
//go:linkname Fn7371 github.com/mpyw/gophper-wasm/php/p193.Fn7371
func Fn7371(*base.Module)int32
//go:linkname Fn9251 github.com/mpyw/gophper-wasm/php/p235.Fn9251
func Fn9251(*base.Module,int32,int32,int32)
//go:linkname Fn9771 github.com/mpyw/gophper-wasm/php/p259.Fn9771
func Fn9771(*base.Module,int32,int32)int32
//go:linkname Fn9780 github.com/mpyw/gophper-wasm/php/p212.Fn9780
func Fn9780(*base.Module,int32,int32)
//go:linkname Fn9781 github.com/mpyw/gophper-wasm/php/p126.Fn9781
func Fn9781(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn9791 github.com/mpyw/gophper-wasm/php/p163.Fn9791
func Fn9791(*base.Module,int32,int32,int32)int32
//go:linkname Fn10898 github.com/mpyw/gophper-wasm/php/p70.Fn10898
func Fn10898(*base.Module,int32,int32,int32,int32)
//go:linkname Fn11072 github.com/mpyw/gophper-wasm/php/p268.Fn11072
func Fn11072(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11088 github.com/mpyw/gophper-wasm/php/p270.Fn11088
func Fn11088(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11121 github.com/mpyw/gophper-wasm/php/p257.Fn11121
func Fn11121(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn11122 github.com/mpyw/gophper-wasm/php/p226.Fn11122
func Fn11122(*base.Module,int32)int32
//go:linkname Fn11124 github.com/mpyw/gophper-wasm/php/p265.Fn11124
func Fn11124(*base.Module,int32)
//go:linkname Fn11207 github.com/mpyw/gophper-wasm/php/p153.Fn11207
func Fn11207(*base.Module,int32,int32)int32
//go:linkname Fn11211 github.com/mpyw/gophper-wasm/php/p186.Fn11211
func Fn11211(*base.Module,int32,int32,int32)int32
//go:linkname Fn11225 github.com/mpyw/gophper-wasm/php/p137.Fn11225
func Fn11225(*base.Module,int32,int64,int32)int32
//go:linkname Fn11241 github.com/mpyw/gophper-wasm/php/p147.Fn11241
func Fn11241(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn11243 github.com/mpyw/gophper-wasm/php/p269.Fn11243
func Fn11243(*base.Module)int32
//go:linkname Fn11328 github.com/mpyw/gophper-wasm/php/p259.Fn11328
func Fn11328(*base.Module,int32,int32)int32
//go:linkname Fn11329 github.com/mpyw/gophper-wasm/php/p263.Fn11329
func Fn11329(*base.Module,int32,int32)int32
//go:linkname Fn11330 github.com/mpyw/gophper-wasm/php/p235.Fn11330
func Fn11330(*base.Module,int32,int32,int32)
//go:linkname Fn11413 github.com/mpyw/gophper-wasm/php/p147.Fn11413
func Fn11413(*base.Module,int32)int32
//go:linkname Fn11415 github.com/mpyw/gophper-wasm/php/p226.Fn11415
func Fn11415(*base.Module,int32)
//go:linkname Fn11436 github.com/mpyw/gophper-wasm/php/p249.Fn11436
func Fn11436(*base.Module)int32
//go:linkname Fn11437 github.com/mpyw/gophper-wasm/php/p249.Fn11437
func Fn11437(*base.Module)int32
//go:linkname Fn11446 github.com/mpyw/gophper-wasm/php/p248.Fn11446
func Fn11446(*base.Module)int32
//go:linkname Fn11458 github.com/mpyw/gophper-wasm/php/p251.Fn11458
func Fn11458(*base.Module,int32)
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
//go:linkname Fn11472 github.com/mpyw/gophper-wasm/php/p106.Fn11472
func Fn11472(*base.Module,int32,int32)int32
//go:linkname Fn11491 github.com/mpyw/gophper-wasm/php/p185.Fn11491
func Fn11491(*base.Module)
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
//go:linkname Fn11527 github.com/mpyw/gophper-wasm/php/p269.Fn11527
func Fn11527(*base.Module,int32,int32,int32)int32
//go:linkname Fn11532 github.com/mpyw/gophper-wasm/php/p269.Fn11532
func Fn11532(*base.Module,int32,int32)int32
//go:linkname Fn11533 github.com/mpyw/gophper-wasm/php/p264.Fn11533
func Fn11533(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11537 github.com/mpyw/gophper-wasm/php/p74.Fn11537
func Fn11537(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn11538 github.com/mpyw/gophper-wasm/php/p270.Fn11538
func Fn11538(*base.Module,int32,int32,int32)int32
//go:linkname Fn11539 github.com/mpyw/gophper-wasm/php/p244.Fn11539
func Fn11539(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11557 github.com/mpyw/gophper-wasm/php/p261.Fn11557
func Fn11557(*base.Module,int32,int32,int32,int32)
//go:linkname Fn11572 github.com/mpyw/gophper-wasm/php/p261.Fn11572
func Fn11572(*base.Module,int32,int32,int32)
//go:linkname Fn11597 github.com/mpyw/gophper-wasm/php/p271.Fn11597
func Fn11597(*base.Module,int32,int32,int32)int32
//go:linkname Fn11598 github.com/mpyw/gophper-wasm/php/p264.Fn11598
func Fn11598(*base.Module,int32,int32,int32)
//go:linkname Fn11611 github.com/mpyw/gophper-wasm/php/p119.Fn11611
func Fn11611(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn11835 github.com/mpyw/gophper-wasm/php/p270.Fn11835
func Fn11835(*base.Module,int32)int32
//go:linkname Fn11850 github.com/mpyw/gophper-wasm/php/p239.Fn11850
func Fn11850(*base.Module,int32)int32
//go:linkname Fn11970 github.com/mpyw/gophper-wasm/php/p254.Fn11970
func Fn11970(*base.Module,int32,int32,int64)int32
//go:linkname Fn12010 github.com/mpyw/gophper-wasm/php/p250.Fn12010
func Fn12010(*base.Module)int32
//go:linkname Fn12020 github.com/mpyw/gophper-wasm/php/p262.Fn12020
func Fn12020(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn12021 github.com/mpyw/gophper-wasm/php/p82.Fn12021
func Fn12021(*base.Module,int32,int32)int32
//go:linkname Fn12023 github.com/mpyw/gophper-wasm/php/p243.Fn12023
func Fn12023(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn12045 github.com/mpyw/gophper-wasm/php/p240.Fn12045
func Fn12045(*base.Module,int32)int32
//go:linkname Fn12060 github.com/mpyw/gophper-wasm/php/p186.Fn12060
func Fn12060(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn12073 github.com/mpyw/gophper-wasm/php/p271.Fn12073
func Fn12073(*base.Module,int64)
//go:linkname Fn12075 github.com/mpyw/gophper-wasm/php/p271.Fn12075
func Fn12075(*base.Module,int32)
//go:linkname Fn12076 github.com/mpyw/gophper-wasm/php/p269.Fn12076
func Fn12076(*base.Module,int32,int32)
//go:linkname Fn12077 github.com/mpyw/gophper-wasm/php/p268.Fn12077
func Fn12077(*base.Module,int32)
//go:linkname Fn12080 github.com/mpyw/gophper-wasm/php/p269.Fn12080
func Fn12080(*base.Module,int32)
//go:linkname Fn12082 github.com/mpyw/gophper-wasm/php/p190.Fn12082
func Fn12082(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn12086 github.com/mpyw/gophper-wasm/php/p272.Fn12086
func Fn12086(*base.Module,int32)
//go:linkname Fn12090 github.com/mpyw/gophper-wasm/php/p267.Fn12090
func Fn12090(*base.Module,int32,int32)
//go:linkname Fn12094 github.com/mpyw/gophper-wasm/php/p159.Fn12094
func Fn12094(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn12102 github.com/mpyw/gophper-wasm/php/p250.Fn12102
func Fn12102(*base.Module,int32)
//go:linkname Fn12112 github.com/mpyw/gophper-wasm/php/p244.Fn12112
func Fn12112(*base.Module,int32,int32)int32
//go:linkname Fn12307 github.com/mpyw/gophper-wasm/php/p245.Fn12307
func Fn12307(*base.Module,int32,int32,int32,int32)
//go:linkname Fn12576 github.com/mpyw/gophper-wasm/php/p155.Fn12576
func Fn12576(*base.Module,int32,int32,int32,int32)
//go:linkname Fn13251 github.com/mpyw/gophper-wasm/php/p214.Fn13251
func Fn13251(*base.Module,int32,int32,int32)int32
//go:linkname Fn13252 github.com/mpyw/gophper-wasm/php/p241.Fn13252
func Fn13252(*base.Module,int32,int32)int32
//go:linkname Fn13253 github.com/mpyw/gophper-wasm/php/p252.Fn13253
func Fn13253(*base.Module,int32,int32,int32,int32)
//go:linkname Fn13254 github.com/mpyw/gophper-wasm/php/p193.Fn13254
func Fn13254(*base.Module)int32
//go:linkname Fn13265 github.com/mpyw/gophper-wasm/php/p248.Fn13265
func Fn13265(*base.Module,int32)
//go:linkname Fn13279 github.com/mpyw/gophper-wasm/php/p55.Fn13279
func Fn13279(*base.Module,int32)int32
//go:linkname Fn13285 github.com/mpyw/gophper-wasm/php/p242.Fn13285
func Fn13285(*base.Module,int32,int32,int32)int32
//go:linkname Fn13286 github.com/mpyw/gophper-wasm/php/p206.Fn13286
func Fn13286(*base.Module,int32,int32,int32)int32
//go:linkname Fn13291 github.com/mpyw/gophper-wasm/php/p191.Fn13291
func Fn13291(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn13295 github.com/mpyw/gophper-wasm/php/p216.Fn13295
func Fn13295(*base.Module,int32,int32,int32)int32
//go:linkname Fn13313 github.com/mpyw/gophper-wasm/php/p143.Fn13313
func Fn13313(*base.Module,int32)
//go:linkname Fn13406 github.com/mpyw/gophper-wasm/php/p200.Fn13406
func Fn13406(*base.Module,int32,int32,int32)
//go:linkname Fn13506 github.com/mpyw/gophper-wasm/php/p232.Fn13506
func Fn13506(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn13574 github.com/mpyw/gophper-wasm/php/p250.Fn13574
func Fn13574(*base.Module,int32,int32,int32)int32
//go:linkname Fn13580 github.com/mpyw/gophper-wasm/php/p191.Fn13580
func Fn13580(*base.Module,int32,int32,int32)int32
//go:linkname Fn13600 github.com/mpyw/gophper-wasm/php/p209.Fn13600
func Fn13600(*base.Module,int32)
//go:linkname Fn13637 github.com/mpyw/gophper-wasm/php/p163.Fn13637
func Fn13637(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn13641 github.com/mpyw/gophper-wasm/php/p182.Fn13641
func Fn13641(*base.Module,int32,int32)int64
//go:linkname Fn13644 github.com/mpyw/gophper-wasm/php/p270.Fn13644
func Fn13644(*base.Module,int32)
//go:linkname Fn13647 github.com/mpyw/gophper-wasm/php/p235.Fn13647
func Fn13647(*base.Module,int64)int32
//go:linkname Fn13649 github.com/mpyw/gophper-wasm/php/p178.Fn13649
func Fn13649(*base.Module,int32)int32
//go:linkname Fn13652 github.com/mpyw/gophper-wasm/php/p270.Fn13652
func Fn13652(*base.Module,float64)
//go:linkname Fn13653 github.com/mpyw/gophper-wasm/php/p270.Fn13653
func Fn13653(*base.Module,float64)
//go:linkname Fn13654 github.com/mpyw/gophper-wasm/php/p233.Fn13654
func Fn13654(*base.Module,int32)float64
//go:linkname Fn13655 github.com/mpyw/gophper-wasm/php/p178.Fn13655
func Fn13655(*base.Module,int32)int32
//go:linkname Fn13669 github.com/mpyw/gophper-wasm/php/p263.Fn13669
func Fn13669(*base.Module,int32)int32
//go:linkname Fn13705 github.com/mpyw/gophper-wasm/php/p228.Fn13705
func Fn13705(*base.Module)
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
//go:linkname Fn13876 github.com/mpyw/gophper-wasm/php/p249.Fn13876
func Fn13876(*base.Module,int32,int32,int32)
//go:linkname Fn13878 github.com/mpyw/gophper-wasm/php/p261.Fn13878
func Fn13878(*base.Module,int32,int32)
//go:linkname Fn13880 github.com/mpyw/gophper-wasm/php/p261.Fn13880
func Fn13880(*base.Module,int32,int32)
//go:linkname Fn14016 github.com/mpyw/gophper-wasm/php/p212.Fn14016
func Fn14016(*base.Module,int32,int32,int32)int32
//go:linkname Fn14018 github.com/mpyw/gophper-wasm/php/p251.Fn14018
func Fn14018(*base.Module,int32,int32,int32)int32
//go:linkname Fn14030 github.com/mpyw/gophper-wasm/php/p186.Fn14030
func Fn14030(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn14031 github.com/mpyw/gophper-wasm/php/p220.Fn14031
func Fn14031(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn14035 github.com/mpyw/gophper-wasm/php/p226.Fn14035
func Fn14035(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn14042 github.com/mpyw/gophper-wasm/php/p200.Fn14042
func Fn14042(*base.Module,int32)int32
//go:linkname Fn14066 github.com/mpyw/gophper-wasm/php/p180.Fn14066
func Fn14066(*base.Module,int32,int32)int32
//go:linkname Fn14118 github.com/mpyw/gophper-wasm/php/p150.Fn14118
func Fn14118(*base.Module)
//go:linkname Fn14212 github.com/mpyw/gophper-wasm/php/p6.Fn14212
func Fn14212(*base.Module,int32,int32)int32
//go:linkname Fn14224 github.com/mpyw/gophper-wasm/php/p65.Fn14224
func Fn14224(*base.Module,int32,int32,int32,int64,int32)int32
//go:linkname Fn14255 github.com/mpyw/gophper-wasm/php/p213.Fn14255
func Fn14255(*base.Module,int32,int32,int32,int32)
//go:linkname Fn14261 github.com/mpyw/gophper-wasm/php/p242.Fn14261
func Fn14261(*base.Module,int32,int32)
//go:linkname Fn14290 github.com/mpyw/gophper-wasm/php/p250.Fn14290
func Fn14290(*base.Module,int32,int32)
//go:linkname Fn14365 github.com/mpyw/gophper-wasm/php/p271.Fn14365
func Fn14365(*base.Module,int32,int32)
//go:linkname Fn14451 github.com/mpyw/gophper-wasm/php/p145.Fn14451
func Fn14451(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn14613 github.com/mpyw/gophper-wasm/php/p270.Fn14613
func Fn14613(*base.Module,int32,int32,int32,int32)
//go:linkname Fn14995 github.com/mpyw/gophper-wasm/php/p225.Fn14995
func Fn14995(*base.Module,int32)int32
//go:linkname Fn15008 github.com/mpyw/gophper-wasm/php/p43.Fn15008
func Fn15008(*base.Module,int32,int32)int32
//go:linkname Fn15010 github.com/mpyw/gophper-wasm/php/p254.Fn15010
func Fn15010(*base.Module,int32)int32
//go:linkname Fn15147 github.com/mpyw/gophper-wasm/php/p200.Fn15147
func Fn15147(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn15158 github.com/mpyw/gophper-wasm/php/p268.Fn15158
func Fn15158(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn15180 github.com/mpyw/gophper-wasm/php/p229.Fn15180
func Fn15180(*base.Module,int32,int32,int32)
//go:linkname Fn15354 github.com/mpyw/gophper-wasm/php/p268.Fn15354
func Fn15354(*base.Module,int32)
//go:linkname Fn15356 github.com/mpyw/gophper-wasm/php/p265.Fn15356
func Fn15356(*base.Module,int32)
//go:linkname Fn15358 github.com/mpyw/gophper-wasm/php/p98.Fn15358
func Fn15358(*base.Module,int32)
//go:linkname Fn15359 github.com/mpyw/gophper-wasm/php/p98.Fn15359
func Fn15359(*base.Module,int32)
//go:linkname Fn15381 github.com/mpyw/gophper-wasm/php/p255.Fn15381
func Fn15381(*base.Module,int32)int32
//go:linkname Fn15386 github.com/mpyw/gophper-wasm/php/p247.Fn15386
func Fn15386(*base.Module,int32,int32,int32)int32
//go:linkname Fn15401 github.com/mpyw/gophper-wasm/php/p245.Fn15401
func Fn15401(*base.Module,int32)
//go:linkname Fn15479 github.com/mpyw/gophper-wasm/php/p265.Fn15479
func Fn15479(*base.Module,int32)
//go:linkname Fn15551 github.com/mpyw/gophper-wasm/php/p225.Fn15551
func Fn15551(*base.Module,int32)int32
//go:linkname Fn15573 github.com/mpyw/gophper-wasm/php/p269.Fn15573
func Fn15573(*base.Module,int32,int32)int32
//go:linkname Fn15578 github.com/mpyw/gophper-wasm/php/p261.Fn15578
func Fn15578(*base.Module,int32)int32
//go:linkname Fn15592 github.com/mpyw/gophper-wasm/php/p236.Fn15592
func Fn15592(*base.Module,int32,int32)int32
//go:linkname Fn15703 github.com/mpyw/gophper-wasm/php/p163.Fn15703
func Fn15703(*base.Module,int32,int32)
//go:linkname Fn15704 github.com/mpyw/gophper-wasm/php/p163.Fn15704
func Fn15704(*base.Module,int32,int32)
//go:linkname Fn15884 github.com/mpyw/gophper-wasm/php/p253.Fn15884
func Fn15884(*base.Module,int32)int32
//go:linkname Fn15894 github.com/mpyw/gophper-wasm/php/p188.Fn15894
func Fn15894(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn15905 github.com/mpyw/gophper-wasm/php/p240.Fn15905
func Fn15905(*base.Module,int32)int32
//go:linkname Fn16089 github.com/mpyw/gophper-wasm/php/p205.Fn16089
func Fn16089(*base.Module,int32)int32
//go:linkname Fn16090 github.com/mpyw/gophper-wasm/php/p259.Fn16090
func Fn16090(*base.Module,int32)int32
//go:linkname Fn16091 github.com/mpyw/gophper-wasm/php/p243.Fn16091
func Fn16091(*base.Module,int32)int32
//go:linkname Fn16092 github.com/mpyw/gophper-wasm/php/p241.Fn16092
func Fn16092(*base.Module,int32)int32
//go:linkname Fn16140 github.com/mpyw/gophper-wasm/php/p224.Fn16140
func Fn16140(*base.Module,int32,int32,int32,int32)
//go:linkname Fn16145 github.com/mpyw/gophper-wasm/php/p226.Fn16145
func Fn16145(*base.Module,int32,int32)
//go:linkname Fn16146 github.com/mpyw/gophper-wasm/php/p169.Fn16146
func Fn16146(*base.Module,int32,int32)
//go:linkname Fn16215 github.com/mpyw/gophper-wasm/php/p175.Fn16215
func Fn16215(*base.Module,int32,int32)
//go:linkname Fn16350 github.com/mpyw/gophper-wasm/php/p160.Fn16350
func Fn16350(*base.Module,int32,int32)int32
//go:linkname Fn16497 github.com/mpyw/gophper-wasm/php/p245.Fn16497
func Fn16497(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn16577 github.com/mpyw/gophper-wasm/php/p271.Fn16577
func Fn16577(*base.Module,int32,int32)int32
//go:linkname Fn16899 github.com/mpyw/gophper-wasm/php/p256.Fn16899
func Fn16899(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn17049 github.com/mpyw/gophper-wasm/php/p250.Fn17049
func Fn17049(*base.Module,int32,int32,int32)int32
//go:linkname Fn17054 github.com/mpyw/gophper-wasm/php/p271.Fn17054
func Fn17054(*base.Module,int32)int32
//go:linkname Fn17056 github.com/mpyw/gophper-wasm/php/p268.Fn17056
func Fn17056(*base.Module,int32,int32)int32
//go:linkname Fn17094 github.com/mpyw/gophper-wasm/php/p271.Fn17094
func Fn17094(*base.Module,int32,int32)
//go:linkname Fn17099 github.com/mpyw/gophper-wasm/php/p268.Fn17099
func Fn17099(*base.Module,int32)int32
//go:linkname Fn17197 github.com/mpyw/gophper-wasm/php/p247.Fn17197
func Fn17197(*base.Module,int32)int32
//go:linkname Fn17198 github.com/mpyw/gophper-wasm/php/p246.Fn17198
func Fn17198(*base.Module,int32)int32
//go:linkname Fn17205 github.com/mpyw/gophper-wasm/php/p233.Fn17205
func Fn17205(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn17213 github.com/mpyw/gophper-wasm/php/p204.Fn17213
func Fn17213(*base.Module,int32,int32)int32
//go:linkname Fn17237 github.com/mpyw/gophper-wasm/php/p270.Fn17237
func Fn17237(*base.Module,int32,int32,int32)int32
//go:linkname Fn17305 github.com/mpyw/gophper-wasm/php/p260.Fn17305
func Fn17305(*base.Module,int32)
//go:linkname Fn17317 github.com/mpyw/gophper-wasm/php/p272.Fn17317
func Fn17317(*base.Module,int32,int32,int32)int32
//go:linkname Fn17481 github.com/mpyw/gophper-wasm/php/p221.Fn17481
func Fn17481(*base.Module,int32,int32)int32
//go:linkname Fn17483 github.com/mpyw/gophper-wasm/php/p272.Fn17483
func Fn17483(*base.Module,int32,int32)int32
//go:linkname Fn17490 github.com/mpyw/gophper-wasm/php/p144.Fn17490
func Fn17490(*base.Module,int32,int32)int32
//go:linkname Fn17928 github.com/mpyw/gophper-wasm/php/p74.Fn17928
func Fn17928(*base.Module)
//go:linkname Fn17929 github.com/mpyw/gophper-wasm/php/p74.Fn17929
func Fn17929(*base.Module,int32,int32,int32)
//go:linkname Fn17930 github.com/mpyw/gophper-wasm/php/p74.Fn17930
func Fn17930(*base.Module,int32,int32,int32,int32)
//go:linkname Fn18345 github.com/mpyw/gophper-wasm/php/p54.Fn18345
func Fn18345(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn18402 github.com/mpyw/gophper-wasm/php/p266.Fn18402
func Fn18402(*base.Module,int32)
//go:linkname Fn18706 github.com/mpyw/gophper-wasm/php/p234.Fn18706
func Fn18706(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn18707 github.com/mpyw/gophper-wasm/php/p233.Fn18707
func Fn18707(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn18708 github.com/mpyw/gophper-wasm/php/p241.Fn18708
func Fn18708(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn18714 github.com/mpyw/gophper-wasm/php/p190.Fn18714
func Fn18714(*base.Module,int32,int32)int32
//go:linkname Fn18715 github.com/mpyw/gophper-wasm/php/p202.Fn18715
func Fn18715(*base.Module,int32,int32)int32
//go:linkname Fn18720 github.com/mpyw/gophper-wasm/php/p266.Fn18720
func Fn18720(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn18739 github.com/mpyw/gophper-wasm/php/p229.Fn18739
func Fn18739(*base.Module,int32,int32)int32
//go:linkname Fn18740 github.com/mpyw/gophper-wasm/php/p262.Fn18740
func Fn18740(*base.Module,int32)int32
//go:linkname Fn18788 github.com/mpyw/gophper-wasm/php/p251.Fn18788
func Fn18788(*base.Module,int32,int32,int32)int32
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
//go:linkname Fn18839 github.com/mpyw/gophper-wasm/php/p272.Fn18839
func Fn18839(*base.Module,int32,int32)int32
//go:linkname Fn18843 github.com/mpyw/gophper-wasm/php/p269.Fn18843
func Fn18843(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn18896 github.com/mpyw/gophper-wasm/php/p204.Fn18896
func Fn18896(*base.Module,int32,int32,int32)int32
//go:linkname Fn18897 github.com/mpyw/gophper-wasm/php/p218.Fn18897
func Fn18897(*base.Module,int32,int32)int32
//go:linkname Fn18900 github.com/mpyw/gophper-wasm/php/p190.Fn18900
func Fn18900(*base.Module,int32,int32)int32
//go:linkname Fn18902 github.com/mpyw/gophper-wasm/php/p211.Fn18902
func Fn18902(*base.Module,int32,int32)int32
//go:linkname Fn19016 github.com/mpyw/gophper-wasm/php/p244.Fn19016
func Fn19016(*base.Module,int32,int32,int32)
//go:linkname Fn19238 github.com/mpyw/gophper-wasm/php/p221.Fn19238
func Fn19238(*base.Module,int32,int32,int32)int32
//go:linkname Fn19239 github.com/mpyw/gophper-wasm/php/p125.Fn19239
func Fn19239(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn19240 github.com/mpyw/gophper-wasm/php/p222.Fn19240
func Fn19240(*base.Module,int32,int32)int32
//go:linkname Fn19267 github.com/mpyw/gophper-wasm/php/p257.Fn19267
func Fn19267(*base.Module,int32,int32,int32)int32
//go:linkname Fn19274 github.com/mpyw/gophper-wasm/php/p256.Fn19274
func Fn19274(*base.Module)int32
//go:linkname Fn19275 github.com/mpyw/gophper-wasm/php/p191.Fn19275
func Fn19275(*base.Module,int32,int32)int32
//go:linkname Fn19277 github.com/mpyw/gophper-wasm/php/p260.Fn19277
func Fn19277(*base.Module)int32
//go:linkname Fn19278 github.com/mpyw/gophper-wasm/php/p243.Fn19278
func Fn19278(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn19282 github.com/mpyw/gophper-wasm/php/p243.Fn19282
func Fn19282(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn19374 github.com/mpyw/gophper-wasm/php/p257.Fn19374
func Fn19374(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn19394 github.com/mpyw/gophper-wasm/php/p253.Fn19394
func Fn19394(*base.Module,int32)int32
//go:linkname Fn19436 github.com/mpyw/gophper-wasm/php/p264.Fn19436
func Fn19436(*base.Module,int32)int32
//go:linkname Fn19438 github.com/mpyw/gophper-wasm/php/p271.Fn19438
func Fn19438(*base.Module,int32)int32
//go:linkname Fn19448 github.com/mpyw/gophper-wasm/php/p74.Fn19448
func Fn19448(*base.Module,int32,int32)int32
//go:linkname Fn19451 github.com/mpyw/gophper-wasm/php/p255.Fn19451
func Fn19451(*base.Module,int32,int32)
//go:linkname Fn19483 github.com/mpyw/gophper-wasm/php/p232.Fn19483
func Fn19483(*base.Module,int32,int32)
//go:linkname Fn19603 github.com/mpyw/gophper-wasm/php/p251.Fn19603
func Fn19603(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn19745 github.com/mpyw/gophper-wasm/php/p183.Fn19745
func Fn19745(*base.Module,int32,int32)int32
//go:linkname Fn19801 github.com/mpyw/gophper-wasm/php/p234.Fn19801
func Fn19801(*base.Module,int32,int32)int32
//go:linkname Fn19817 github.com/mpyw/gophper-wasm/php/p252.Fn19817
func Fn19817(*base.Module,int32,int32)int32
//go:linkname Fn19910 github.com/mpyw/gophper-wasm/php/p228.Fn19910
func Fn19910(*base.Module,int32,int32,int32)int32
//go:linkname Fn19914 github.com/mpyw/gophper-wasm/php/p257.Fn19914
func Fn19914(*base.Module,int32,int32,int32)int32
//go:linkname Fn19933 github.com/mpyw/gophper-wasm/php/p129.Fn19933
func Fn19933(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn19968 github.com/mpyw/gophper-wasm/php/p272.Fn19968
func Fn19968(*base.Module,int32)
//go:linkname Fn20066 github.com/mpyw/gophper-wasm/php/p264.Fn20066
func Fn20066(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn22847 github.com/mpyw/gophper-wasm/php/p25.Fn22847
func Fn22847(*base.Module,int32,int32,int32)
//go:linkname Fn22852 github.com/mpyw/gophper-wasm/php/p261.Fn22852
func Fn22852(*base.Module,int32,int32)
//go:linkname Fn22853 github.com/mpyw/gophper-wasm/php/p61.Fn22853
func Fn22853(*base.Module,int32,int32)
//go:linkname Fn22854 github.com/mpyw/gophper-wasm/php/p212.Fn22854
func Fn22854(*base.Module,int32,int32)
//go:linkname Fn22857 github.com/mpyw/gophper-wasm/php/p25.Fn22857
func Fn22857(*base.Module)int32
//go:linkname Fn22861 github.com/mpyw/gophper-wasm/php/p217.Fn22861
func Fn22861(*base.Module,int32,int64)int32
//go:linkname Fn22872 github.com/mpyw/gophper-wasm/php/p25.Fn22872
func Fn22872(*base.Module,int32,int64)int32
//go:linkname Fn22913 github.com/mpyw/gophper-wasm/php/p25.Fn22913
func Fn22913(*base.Module,int32,int32,int32)
//go:linkname Fn22926 github.com/mpyw/gophper-wasm/php/p245.Fn22926
func Fn22926(*base.Module,int32,int32,int32,int32)
//go:linkname Fn22974 github.com/mpyw/gophper-wasm/php/p240.Fn22974
func Fn22974(*base.Module,int32,int32)
//go:linkname Fn23043 github.com/mpyw/gophper-wasm/php/p239.Fn23043
func Fn23043(*base.Module,int32)int32
//go:linkname Fn23062 github.com/mpyw/gophper-wasm/php/p239.Fn23062
func Fn23062(*base.Module,int32)int32
//go:linkname Fn23093 github.com/mpyw/gophper-wasm/php/p138.Fn23093
func Fn23093(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn23322 github.com/mpyw/gophper-wasm/php/p61.Fn23322
func Fn23322(*base.Module,int32,int32,int32)
//go:linkname Fn23439 github.com/mpyw/gophper-wasm/php/p178.Fn23439
func Fn23439(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn23440 github.com/mpyw/gophper-wasm/php/p219.Fn23440
func Fn23440(*base.Module,int32,int32,int32)
//go:linkname Fn23462 github.com/mpyw/gophper-wasm/php/p132.Fn23462
func Fn23462(*base.Module,int32,int32)int32
//go:linkname Fn23478 github.com/mpyw/gophper-wasm/php/p237.Fn23478
func Fn23478(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn23505 github.com/mpyw/gophper-wasm/php/p132.Fn23505
func Fn23505(*base.Module,int32,int32)int32
//go:linkname Fn23516 github.com/mpyw/gophper-wasm/php/p196.Fn23516
func Fn23516(*base.Module,int32,int32,int32)int32
//go:linkname Fn23517 github.com/mpyw/gophper-wasm/php/p242.Fn23517
func Fn23517(*base.Module,int32,int32,int32)
//go:linkname Fn23527 github.com/mpyw/gophper-wasm/php/p224.Fn23527
func Fn23527(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn23669 github.com/mpyw/gophper-wasm/php/p81.Fn23669
func Fn23669(*base.Module,int32,int32)int32
//go:linkname Fn23770 github.com/mpyw/gophper-wasm/php/p107.Fn23770
func Fn23770(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn23772 github.com/mpyw/gophper-wasm/php/p124.Fn23772
func Fn23772(*base.Module,int32,int32,int32,int32)
//go:linkname Fn23952 github.com/mpyw/gophper-wasm/php/p231.Fn23952
func Fn23952(*base.Module,int32)
//go:linkname Fn23955 github.com/mpyw/gophper-wasm/php/p230.Fn23955
func Fn23955(*base.Module,int32)
//go:linkname Fn24056 github.com/mpyw/gophper-wasm/php/p195.Fn24056
func Fn24056(*base.Module,int32,int64,int32,int32)
//go:linkname Fn24060 github.com/mpyw/gophper-wasm/php/p216.Fn24060
func Fn24060(*base.Module,int32)
//go:linkname Fn24061 github.com/mpyw/gophper-wasm/php/p151.Fn24061
func Fn24061(*base.Module,int32)
//go:linkname Fn24323 github.com/mpyw/gophper-wasm/php/p268.Fn24323
func Fn24323(*base.Module,int32)int32
//go:linkname Fn24435 github.com/mpyw/gophper-wasm/php/p267.Fn24435
func Fn24435(*base.Module)int32
//go:linkname Fn24439 github.com/mpyw/gophper-wasm/php/p271.Fn24439
func Fn24439(*base.Module,int32)
//go:linkname Fn24494 github.com/mpyw/gophper-wasm/php/p254.Fn24494
func Fn24494(*base.Module,int32,int32,int32)
//go:linkname Fn24499 github.com/mpyw/gophper-wasm/php/p261.Fn24499
func Fn24499(*base.Module,int32,int32,int32)
//go:linkname Fn24524 github.com/mpyw/gophper-wasm/php/p272.Fn24524
func Fn24524(*base.Module,int32,int32)int32
//go:linkname Fn24531 github.com/mpyw/gophper-wasm/php/p270.Fn24531
func Fn24531(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn24542 github.com/mpyw/gophper-wasm/php/p271.Fn24542
func Fn24542(*base.Module)int32
//go:linkname Fn24543 github.com/mpyw/gophper-wasm/php/p264.Fn24543
func Fn24543(*base.Module,int32)
//go:linkname Fn24830 github.com/mpyw/gophper-wasm/php/p232.Fn24830
func Fn24830(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn25192 github.com/mpyw/gophper-wasm/php/p272.Fn25192
func Fn25192(*base.Module,int32,int32)int32
//go:linkname Fn25350 github.com/mpyw/gophper-wasm/php/p249.Fn25350
func Fn25350(*base.Module,int32,int32)int32
//go:linkname Fn25351 github.com/mpyw/gophper-wasm/php/p233.Fn25351
func Fn25351(*base.Module,int32)
//go:linkname Fn25714 github.com/mpyw/gophper-wasm/php/p259.Fn25714
func Fn25714(*base.Module,int32,int32,int32)int32
//go:linkname Fn25735 github.com/mpyw/gophper-wasm/php/p235.Fn25735
func Fn25735(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn25764 github.com/mpyw/gophper-wasm/php/p23.Fn25764
func Fn25764(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn25952 github.com/mpyw/gophper-wasm/php/p268.Fn25952
func Fn25952(*base.Module,int32,int32,int32)
//go:linkname Fn26098 github.com/mpyw/gophper-wasm/php/p268.Fn26098
func Fn26098(*base.Module,int32,int32,int32,int32)
//go:linkname Fn26112 github.com/mpyw/gophper-wasm/php/p273.Fn26112
func Fn26112(*base.Module,int32)int32
//go:linkname Fn26220 github.com/mpyw/gophper-wasm/php/p246.Fn26220
func Fn26220(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn27488 github.com/mpyw/gophper-wasm/php/p254.Fn27488
func Fn27488(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn29940 github.com/mpyw/gophper-wasm/php/p120.Fn29940
func Fn29940(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn30746 github.com/mpyw/gophper-wasm/php/p272.Fn30746
func Fn30746(*base.Module,int32,int32)
//go:linkname Fn31681 github.com/mpyw/gophper-wasm/php/p258.Fn31681
func Fn31681(*base.Module,int32,int32)float64
//go:linkname Fn33060 github.com/mpyw/gophper-wasm/php/p262.Fn33060
func Fn33060(*base.Module,int32)int32
//go:linkname Fn33879 github.com/mpyw/gophper-wasm/php/p217.Fn33879
func Fn33879(*base.Module,int32,int32,int32)
//go:linkname Fn33885 github.com/mpyw/gophper-wasm/php/p99.Fn33885
func Fn33885(*base.Module,int32,int32)
//go:linkname Fn34085 github.com/mpyw/gophper-wasm/php/p255.Fn34085
func Fn34085(*base.Module,int32)
//go:linkname Fn34276 github.com/mpyw/gophper-wasm/php/p253.Fn34276
func Fn34276(*base.Module,int32,int32,int32)int32
//go:linkname Fn34278 github.com/mpyw/gophper-wasm/php/p208.Fn34278
func Fn34278(*base.Module,int32)int32
//go:linkname Fn34280 github.com/mpyw/gophper-wasm/php/p266.Fn34280
func Fn34280(*base.Module,int32)
//go:linkname Fn34397 github.com/mpyw/gophper-wasm/php/p272.Fn34397
func Fn34397(*base.Module,int32)int32
//go:linkname Fn34401 github.com/mpyw/gophper-wasm/php/p6.Fn34401
func Fn34401(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn34462 github.com/mpyw/gophper-wasm/php/p224.Fn34462
func Fn34462(*base.Module,int32,int32)int32
//go:linkname Fn34463 github.com/mpyw/gophper-wasm/php/p264.Fn34463
func Fn34463(*base.Module,int32,int32)int32
//go:linkname Fn34585 github.com/mpyw/gophper-wasm/php/p200.Fn34585
func Fn34585(*base.Module,int32,int32,int32)int32
//go:linkname Fn34736 github.com/mpyw/gophper-wasm/php/p271.Fn34736
func Fn34736(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn35240 github.com/mpyw/gophper-wasm/php/p272.Fn35240
func Fn35240(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn35255 github.com/mpyw/gophper-wasm/php/p266.Fn35255
func Fn35255(*base.Module,int32,int32,int32,int32)
//go:linkname Fn35257 github.com/mpyw/gophper-wasm/php/p266.Fn35257
func Fn35257(*base.Module,int32,int32,int32,int32)
//go:linkname Fn35512 github.com/mpyw/gophper-wasm/php/p246.Fn35512
func Fn35512(*base.Module,int32,int32,int32)int32
//go:linkname Fn35514 github.com/mpyw/gophper-wasm/php/p271.Fn35514
func Fn35514(*base.Module,int32,int32)int32
//go:linkname Fn35521 github.com/mpyw/gophper-wasm/php/p267.Fn35521
func Fn35521(*base.Module,int32)int32
//go:linkname Fn35527 github.com/mpyw/gophper-wasm/php/p268.Fn35527
func Fn35527(*base.Module,int32,int32)int32
//go:linkname Fn35529 github.com/mpyw/gophper-wasm/php/p252.Fn35529
func Fn35529(*base.Module,int32,int32)int32
//go:linkname Fn35653 github.com/mpyw/gophper-wasm/php/p237.Fn35653
func Fn35653(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn35666 github.com/mpyw/gophper-wasm/php/p6.Fn35666
func Fn35666(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn35718 github.com/mpyw/gophper-wasm/php/p215.Fn35718
func Fn35718(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn35766 github.com/mpyw/gophper-wasm/php/p271.Fn35766
func Fn35766(*base.Module,int32)int32
//go:linkname Fn36508 github.com/mpyw/gophper-wasm/php/p241.Fn36508
func Fn36508(*base.Module,int32,int32)
//go:linkname Fn36536 github.com/mpyw/gophper-wasm/php/p249.Fn36536
func Fn36536(*base.Module,int32,int32)int32
//go:linkname Fn36713 github.com/mpyw/gophper-wasm/php/p265.Fn36713
func Fn36713(*base.Module,int32,int32,int32)
//go:linkname Fn36842 github.com/mpyw/gophper-wasm/php/p262.Fn36842
func Fn36842(*base.Module,int32,int32,int32)int32
//go:linkname Fn36851 github.com/mpyw/gophper-wasm/php/p268.Fn36851
func Fn36851(*base.Module,int32)int32
//go:linkname Fn36852 github.com/mpyw/gophper-wasm/php/p247.Fn36852
func Fn36852(*base.Module,int32,int32,int32)int32
//go:linkname Fn36853 github.com/mpyw/gophper-wasm/php/p266.Fn36853
func Fn36853(*base.Module,int32,int32,int32)int32
//go:linkname Fn36854 github.com/mpyw/gophper-wasm/php/p249.Fn36854
func Fn36854(*base.Module,int32,int32,int32)int32
//go:linkname Fn36855 github.com/mpyw/gophper-wasm/php/p271.Fn36855
func Fn36855(*base.Module,int32)
//go:linkname Fn37737 github.com/mpyw/gophper-wasm/php/p267.Fn37737
func Fn37737(*base.Module,int32)int64
//go:linkname Fn37745 github.com/mpyw/gophper-wasm/php/p272.Fn37745
func Fn37745(*base.Module,int32,int64,int32)int32
//go:linkname Fn37797 github.com/mpyw/gophper-wasm/php/p230.Fn37797
func Fn37797(*base.Module)
//go:linkname Fn37806 github.com/mpyw/gophper-wasm/php/p203.Fn37806
func Fn37806(*base.Module,int32)int32
//go:linkname Fn37920 github.com/mpyw/gophper-wasm/php/p226.Fn37920
func Fn37920(*base.Module,int32)int32
//go:linkname Fn37921 github.com/mpyw/gophper-wasm/php/p270.Fn37921
func Fn37921(*base.Module,int32)
//go:linkname Fn37923 github.com/mpyw/gophper-wasm/php/p24.Fn37923
func Fn37923(*base.Module,int32)int32
//go:linkname Fn37944 github.com/mpyw/gophper-wasm/php/p240.Fn37944
func Fn37944(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn37958 github.com/mpyw/gophper-wasm/php/p270.Fn37958
func Fn37958(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn37978 github.com/mpyw/gophper-wasm/php/p264.Fn37978
func Fn37978(*base.Module,int32,int32,int32)int64
//go:linkname Fn37982 github.com/mpyw/gophper-wasm/php/p223.Fn37982
func Fn37982(*base.Module,int32,int32,int32)int32
//go:linkname Fn37983 github.com/mpyw/gophper-wasm/php/p267.Fn37983
func Fn37983(*base.Module,int32,int32,int32)int32
//go:linkname Fn37990 github.com/mpyw/gophper-wasm/php/p265.Fn37990
func Fn37990(*base.Module,int32,int32)int32
//go:linkname Fn37997 github.com/mpyw/gophper-wasm/php/p172.Fn37997
func Fn37997(*base.Module,int32)int32
//go:linkname Fn38022 github.com/mpyw/gophper-wasm/php/p67.Fn38022
func Fn38022(*base.Module,int32)int32
//go:linkname Fn38023 github.com/mpyw/gophper-wasm/php/p130.Fn38023
func Fn38023(*base.Module,int32)
