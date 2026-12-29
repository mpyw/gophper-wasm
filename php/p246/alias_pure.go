//go:build !arm64 && !amd64

package p246
import(base"github.com/mpyw/gophper-wasm/php/base"
_"unsafe"
)
//go:linkname Fn132 github.com/mpyw/gophper-wasm/php/p253.Fn132
func Fn132(*base.Module,int32)int32
//go:linkname Fn195 github.com/mpyw/gophper-wasm/php/p251.Fn195
func Fn195(*base.Module,int32)
//go:linkname Fn205 github.com/mpyw/gophper-wasm/php/p200.Fn205
func Fn205(*base.Module,int32,int32)
//go:linkname Fn225 github.com/mpyw/gophper-wasm/php/p165.Fn225
func Fn225(*base.Module,int32,int32,int32)
//go:linkname Fn230 github.com/mpyw/gophper-wasm/php/p244.Fn230
func Fn230(*base.Module,int32,int32)
//go:linkname Fn247 github.com/mpyw/gophper-wasm/php/p216.Fn247
func Fn247(*base.Module,int32,int32,int32)int32
//go:linkname Fn263 github.com/mpyw/gophper-wasm/php/p205.Fn263
func Fn263(*base.Module,int32,int32)
//go:linkname Fn290 github.com/mpyw/gophper-wasm/php/p220.Fn290
func Fn290(*base.Module,int32,int32)
//go:linkname Fn371 github.com/mpyw/gophper-wasm/php/p268.Fn371
func Fn371(*base.Module,int32)int32
//go:linkname Fn387 github.com/mpyw/gophper-wasm/php/p130.Fn387
func Fn387(*base.Module,int32,int32)
//go:linkname Fn390 github.com/mpyw/gophper-wasm/php/p159.Fn390
func Fn390(*base.Module,int32)
//go:linkname Fn464 github.com/mpyw/gophper-wasm/php/p267.Fn464
func Fn464(*base.Module,int32)int32
//go:linkname Fn636 github.com/mpyw/gophper-wasm/php/p224.Fn636
func Fn636(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn1043 github.com/mpyw/gophper-wasm/php/p245.Fn1043
func Fn1043(*base.Module,int32,int32)int32
//go:linkname Fn1045 github.com/mpyw/gophper-wasm/php/p270.Fn1045
func Fn1045(*base.Module,int32)
//go:linkname Fn1136 github.com/mpyw/gophper-wasm/php/p201.Fn1136
func Fn1136(*base.Module,int32,int32)
//go:linkname Fn1191 github.com/mpyw/gophper-wasm/php/p236.Fn1191
func Fn1191(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn1374 github.com/mpyw/gophper-wasm/php/p111.Fn1374
func Fn1374(*base.Module,int32,int32,int32)int32
//go:linkname Fn1428 github.com/mpyw/gophper-wasm/php/p268.Fn1428
func Fn1428(*base.Module,int32,int32)
//go:linkname Fn1557 github.com/mpyw/gophper-wasm/php/p167.Fn1557
func Fn1557(*base.Module,int32,int32)int32
//go:linkname Fn1717 github.com/mpyw/gophper-wasm/php/p260.Fn1717
func Fn1717(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn1910 github.com/mpyw/gophper-wasm/php/p273.Fn1910
func Fn1910(*base.Module,int64)int32
//go:linkname Fn1920 github.com/mpyw/gophper-wasm/php/p265.Fn1920
func Fn1920(*base.Module,int32,int32,int32)
//go:linkname Fn2003 github.com/mpyw/gophper-wasm/php/p262.Fn2003
func Fn2003(*base.Module,int32,int32)int32
//go:linkname Fn2708 github.com/mpyw/gophper-wasm/php/p268.Fn2708
func Fn2708(*base.Module,int32,int32)
//go:linkname Fn3096 github.com/mpyw/gophper-wasm/php/p266.Fn3096
func Fn3096(*base.Module,int32)
//go:linkname Fn3102 github.com/mpyw/gophper-wasm/php/p269.Fn3102
func Fn3102(*base.Module,int32,int32,int32)
//go:linkname Fn3104 github.com/mpyw/gophper-wasm/php/p272.Fn3104
func Fn3104(*base.Module,int32,int32)
//go:linkname Fn3105 github.com/mpyw/gophper-wasm/php/p257.Fn3105
func Fn3105(*base.Module,int32)
//go:linkname Fn3175 github.com/mpyw/gophper-wasm/php/p217.Fn3175
func Fn3175(*base.Module,int32,int32,int64,int32)
//go:linkname Fn3176 github.com/mpyw/gophper-wasm/php/p268.Fn3176
func Fn3176(*base.Module,int32,int32,int32,int32)
//go:linkname Fn3282 github.com/mpyw/gophper-wasm/php/p269.Fn3282
func Fn3282(*base.Module,int32,int32,int32)
//go:linkname Fn3449 github.com/mpyw/gophper-wasm/php/p234.Fn3449
func Fn3449(*base.Module,int32,int32,int32)
//go:linkname Fn3907 github.com/mpyw/gophper-wasm/php/p272.Fn3907
func Fn3907(*base.Module,int32)int32
//go:linkname Fn3908 github.com/mpyw/gophper-wasm/php/p265.Fn3908
func Fn3908(*base.Module,int32)
//go:linkname Fn3912 github.com/mpyw/gophper-wasm/php/p271.Fn3912
func Fn3912(*base.Module,int32,int32,int32)
//go:linkname Fn4328 github.com/mpyw/gophper-wasm/php/p270.Fn4328
func Fn4328(*base.Module,int32,int32)int32
//go:linkname Fn4614 github.com/mpyw/gophper-wasm/php/p147.Fn4614
func Fn4614(*base.Module,int32,int32)int32
//go:linkname Fn5342 github.com/mpyw/gophper-wasm/php/p222.Fn5342
func Fn5342(*base.Module,int32,int32,int32,int32)
//go:linkname Fn5343 github.com/mpyw/gophper-wasm/php/p191.Fn5343
func Fn5343(*base.Module,int32,int32)
//go:linkname Fn5373 github.com/mpyw/gophper-wasm/php/p222.Fn5373
func Fn5373(*base.Module,int32)int32
//go:linkname Fn5377 github.com/mpyw/gophper-wasm/php/p231.Fn5377
func Fn5377(*base.Module,int32,int32)int32
//go:linkname Fn5384 github.com/mpyw/gophper-wasm/php/p184.Fn5384
func Fn5384(*base.Module,int32,int32,int32,int32)
//go:linkname Fn5403 github.com/mpyw/gophper-wasm/php/p252.Fn5403
func Fn5403(*base.Module,int32)int32
//go:linkname Fn5529 github.com/mpyw/gophper-wasm/php/p217.Fn5529
func Fn5529(*base.Module,int32,int32,int32,int32)
//go:linkname Fn6514 github.com/mpyw/gophper-wasm/php/p152.Fn6514
func Fn6514(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn6957 github.com/mpyw/gophper-wasm/php/p245.Fn6957
func Fn6957(*base.Module,int32,int32,int32)int32
//go:linkname Fn6958 github.com/mpyw/gophper-wasm/php/p204.Fn6958
func Fn6958(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn6959 github.com/mpyw/gophper-wasm/php/p159.Fn6959
func Fn6959(*base.Module,int32,int32)int32
//go:linkname Fn7351 github.com/mpyw/gophper-wasm/php/p206.Fn7351
func Fn7351(*base.Module)
//go:linkname Fn7385 github.com/mpyw/gophper-wasm/php/p272.Fn7385
func Fn7385(*base.Module)
//go:linkname Fn8039 github.com/mpyw/gophper-wasm/php/p235.Fn8039
func Fn8039(*base.Module,int32)int32
//go:linkname Fn8050 github.com/mpyw/gophper-wasm/php/p204.Fn8050
func Fn8050(*base.Module,int32,int32)
//go:linkname Fn9005 github.com/mpyw/gophper-wasm/php/p271.Fn9005
func Fn9005(*base.Module)
//go:linkname Fn9007 github.com/mpyw/gophper-wasm/php/p226.Fn9007
func Fn9007(*base.Module,int32,int32)
//go:linkname Fn9008 github.com/mpyw/gophper-wasm/php/p271.Fn9008
func Fn9008(*base.Module)
//go:linkname Fn9887 github.com/mpyw/gophper-wasm/php/p215.Fn9887
func Fn9887(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn9949 github.com/mpyw/gophper-wasm/php/p268.Fn9949
func Fn9949(*base.Module,int32,int32)int32
//go:linkname Fn10158 github.com/mpyw/gophper-wasm/php/p194.Fn10158
func Fn10158(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn10694 github.com/mpyw/gophper-wasm/php/p257.Fn10694
func Fn10694(*base.Module,int32)
//go:linkname Fn10802 github.com/mpyw/gophper-wasm/php/p268.Fn10802
func Fn10802(*base.Module,int32,int32)
//go:linkname Fn10895 github.com/mpyw/gophper-wasm/php/p268.Fn10895
func Fn10895(*base.Module,int32,int32)int32
//go:linkname Fn10898 github.com/mpyw/gophper-wasm/php/p70.Fn10898
func Fn10898(*base.Module,int32,int32,int32,int32)
//go:linkname Fn10920 github.com/mpyw/gophper-wasm/php/p271.Fn10920
func Fn10920(*base.Module)
//go:linkname Fn10962 github.com/mpyw/gophper-wasm/php/p265.Fn10962
func Fn10962(*base.Module,int32,int32)int32
//go:linkname Fn11006 github.com/mpyw/gophper-wasm/php/p225.Fn11006
func Fn11006(*base.Module,int32)
//go:linkname Fn11185 github.com/mpyw/gophper-wasm/php/p244.Fn11185
func Fn11185(*base.Module)
//go:linkname Fn11188 github.com/mpyw/gophper-wasm/php/p253.Fn11188
func Fn11188(*base.Module,int32)
//go:linkname Fn11214 github.com/mpyw/gophper-wasm/php/p252.Fn11214
func Fn11214(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11218 github.com/mpyw/gophper-wasm/php/p269.Fn11218
func Fn11218(*base.Module,int32)int32
//go:linkname Fn11413 github.com/mpyw/gophper-wasm/php/p147.Fn11413
func Fn11413(*base.Module,int32)int32
//go:linkname Fn11415 github.com/mpyw/gophper-wasm/php/p226.Fn11415
func Fn11415(*base.Module,int32)
//go:linkname Fn11434 github.com/mpyw/gophper-wasm/php/p249.Fn11434
func Fn11434(*base.Module)int32
//go:linkname Fn11436 github.com/mpyw/gophper-wasm/php/p249.Fn11436
func Fn11436(*base.Module)int32
//go:linkname Fn11437 github.com/mpyw/gophper-wasm/php/p249.Fn11437
func Fn11437(*base.Module)int32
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
//go:linkname Fn11471 github.com/mpyw/gophper-wasm/php/p243.Fn11471
func Fn11471(*base.Module,int32)int32
//go:linkname Fn11472 github.com/mpyw/gophper-wasm/php/p106.Fn11472
func Fn11472(*base.Module,int32,int32)int32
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
//go:linkname Fn11551 github.com/mpyw/gophper-wasm/php/p259.Fn11551
func Fn11551(*base.Module,int32,int32,int32)
//go:linkname Fn11557 github.com/mpyw/gophper-wasm/php/p261.Fn11557
func Fn11557(*base.Module,int32,int32,int32,int32)
//go:linkname Fn11571 github.com/mpyw/gophper-wasm/php/p260.Fn11571
func Fn11571(*base.Module,int32,int32)
//go:linkname Fn11648 github.com/mpyw/gophper-wasm/php/p225.Fn11648
func Fn11648(*base.Module,int32)int32
//go:linkname Fn11649 github.com/mpyw/gophper-wasm/php/p252.Fn11649
func Fn11649(*base.Module,int32)int32
//go:linkname Fn11653 github.com/mpyw/gophper-wasm/php/p241.Fn11653
func Fn11653(*base.Module,int32,int32,int32)int32
//go:linkname Fn11660 github.com/mpyw/gophper-wasm/php/p256.Fn11660
func Fn11660(*base.Module,int32)int32
//go:linkname Fn11664 github.com/mpyw/gophper-wasm/php/p245.Fn11664
func Fn11664(*base.Module,int32,int32)int32
//go:linkname Fn11672 github.com/mpyw/gophper-wasm/php/p234.Fn11672
func Fn11672(*base.Module,int32,int32,int32)
//go:linkname Fn11674 github.com/mpyw/gophper-wasm/php/p25.Fn11674
func Fn11674(*base.Module,int32,int32,int32,int32)
//go:linkname Fn11835 github.com/mpyw/gophper-wasm/php/p270.Fn11835
func Fn11835(*base.Module,int32)int32
//go:linkname Fn11966 github.com/mpyw/gophper-wasm/php/p118.Fn11966
func Fn11966(*base.Module,int32,int32)int32
//go:linkname Fn11970 github.com/mpyw/gophper-wasm/php/p254.Fn11970
func Fn11970(*base.Module,int32,int32,int64)int32
//go:linkname Fn11991 github.com/mpyw/gophper-wasm/php/p263.Fn11991
func Fn11991(*base.Module,int32,int64,int32,int32)int32
//go:linkname Fn12020 github.com/mpyw/gophper-wasm/php/p262.Fn12020
func Fn12020(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn12023 github.com/mpyw/gophper-wasm/php/p243.Fn12023
func Fn12023(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn12068 github.com/mpyw/gophper-wasm/php/p231.Fn12068
func Fn12068(*base.Module,int32,int32,int32)int32
//go:linkname Fn12083 github.com/mpyw/gophper-wasm/php/p183.Fn12083
func Fn12083(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn12112 github.com/mpyw/gophper-wasm/php/p244.Fn12112
func Fn12112(*base.Module,int32,int32)int32
//go:linkname Fn13187 github.com/mpyw/gophper-wasm/php/p185.Fn13187
func Fn13187(*base.Module,int32)
//go:linkname Fn13250 github.com/mpyw/gophper-wasm/php/p220.Fn13250
func Fn13250(*base.Module,int32,int32,int32)int32
//go:linkname Fn13252 github.com/mpyw/gophper-wasm/php/p241.Fn13252
func Fn13252(*base.Module,int32,int32)int32
//go:linkname Fn13253 github.com/mpyw/gophper-wasm/php/p252.Fn13253
func Fn13253(*base.Module,int32,int32,int32,int32)
//go:linkname Fn13254 github.com/mpyw/gophper-wasm/php/p193.Fn13254
func Fn13254(*base.Module)int32
//go:linkname Fn13263 github.com/mpyw/gophper-wasm/php/p264.Fn13263
func Fn13263(*base.Module,int32)
//go:linkname Fn13279 github.com/mpyw/gophper-wasm/php/p55.Fn13279
func Fn13279(*base.Module,int32)int32
//go:linkname Fn13284 github.com/mpyw/gophper-wasm/php/p219.Fn13284
func Fn13284(*base.Module,int32,int32,int32)int32
//go:linkname Fn13290 github.com/mpyw/gophper-wasm/php/p222.Fn13290
func Fn13290(*base.Module,int32,int32)int32
//go:linkname Fn13291 github.com/mpyw/gophper-wasm/php/p191.Fn13291
func Fn13291(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn13293 github.com/mpyw/gophper-wasm/php/p203.Fn13293
func Fn13293(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn13303 github.com/mpyw/gophper-wasm/php/p163.Fn13303
func Fn13303(*base.Module,int32,int64,int32)int32
//go:linkname Fn13305 github.com/mpyw/gophper-wasm/php/p171.Fn13305
func Fn13305(*base.Module,int32,int64)int32
//go:linkname Fn13325 github.com/mpyw/gophper-wasm/php/p252.Fn13325
func Fn13325(*base.Module,int32,int32)int32
//go:linkname Fn13406 github.com/mpyw/gophper-wasm/php/p200.Fn13406
func Fn13406(*base.Module,int32,int32,int32)
//go:linkname Fn13497 github.com/mpyw/gophper-wasm/php/p266.Fn13497
func Fn13497(*base.Module,int32)int32
//go:linkname Fn13538 github.com/mpyw/gophper-wasm/php/p152.Fn13538
func Fn13538(*base.Module,int32)int32
//go:linkname Fn13540 github.com/mpyw/gophper-wasm/php/p270.Fn13540
func Fn13540(*base.Module,int32)int32
//go:linkname Fn13563 github.com/mpyw/gophper-wasm/php/p181.Fn13563
func Fn13563(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn13598 github.com/mpyw/gophper-wasm/php/p265.Fn13598
func Fn13598(*base.Module,int32,int32)
//go:linkname Fn13604 github.com/mpyw/gophper-wasm/php/p156.Fn13604
func Fn13604(*base.Module,int32,int32)
//go:linkname Fn13615 github.com/mpyw/gophper-wasm/php/p271.Fn13615
func Fn13615(*base.Module,int32)
//go:linkname Fn13619 github.com/mpyw/gophper-wasm/php/p156.Fn13619
func Fn13619(*base.Module,int32)
//go:linkname Fn13641 github.com/mpyw/gophper-wasm/php/p182.Fn13641
func Fn13641(*base.Module,int32,int32)int64
//go:linkname Fn13644 github.com/mpyw/gophper-wasm/php/p270.Fn13644
func Fn13644(*base.Module,int32)
//go:linkname Fn13649 github.com/mpyw/gophper-wasm/php/p178.Fn13649
func Fn13649(*base.Module,int32)int32
//go:linkname Fn13669 github.com/mpyw/gophper-wasm/php/p263.Fn13669
func Fn13669(*base.Module,int32)int32
//go:linkname Fn13712 github.com/mpyw/gophper-wasm/php/p214.Fn13712
func Fn13712(*base.Module,int32,int32)int32
//go:linkname Fn13743 github.com/mpyw/gophper-wasm/php/p249.Fn13743
func Fn13743(*base.Module,int32,int32,int32)int32
//go:linkname Fn13802 github.com/mpyw/gophper-wasm/php/p269.Fn13802
func Fn13802(*base.Module,int32)
//go:linkname Fn13803 github.com/mpyw/gophper-wasm/php/p257.Fn13803
func Fn13803(*base.Module,int32)
//go:linkname Fn13849 github.com/mpyw/gophper-wasm/php/p257.Fn13849
func Fn13849(*base.Module,int32,int32,int32)int32
//go:linkname Fn13850 github.com/mpyw/gophper-wasm/php/p252.Fn13850
func Fn13850(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn13852 github.com/mpyw/gophper-wasm/php/p67.Fn13852
func Fn13852(*base.Module,int32,int32,int32)int32
//go:linkname Fn13860 github.com/mpyw/gophper-wasm/php/p263.Fn13860
func Fn13860(*base.Module)
//go:linkname Fn13870 github.com/mpyw/gophper-wasm/php/p268.Fn13870
func Fn13870(*base.Module,int32,int32,int32)
//go:linkname Fn13876 github.com/mpyw/gophper-wasm/php/p249.Fn13876
func Fn13876(*base.Module,int32,int32,int32)
//go:linkname Fn13880 github.com/mpyw/gophper-wasm/php/p261.Fn13880
func Fn13880(*base.Module,int32,int32)
//go:linkname Fn14030 github.com/mpyw/gophper-wasm/php/p186.Fn14030
func Fn14030(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn14047 github.com/mpyw/gophper-wasm/php/p215.Fn14047
func Fn14047(*base.Module,int32,int32,int32)int32
//go:linkname Fn14082 github.com/mpyw/gophper-wasm/php/p198.Fn14082
func Fn14082(*base.Module,int32,int32)int32
//go:linkname Fn14097 github.com/mpyw/gophper-wasm/php/p134.Fn14097
func Fn14097(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn14117 github.com/mpyw/gophper-wasm/php/p150.Fn14117
func Fn14117(*base.Module)int32
//go:linkname Fn14133 github.com/mpyw/gophper-wasm/php/p273.Fn14133
func Fn14133(*base.Module,int32)
//go:linkname Fn14149 github.com/mpyw/gophper-wasm/php/p271.Fn14149
func Fn14149(*base.Module,int32)
//go:linkname Fn14151 github.com/mpyw/gophper-wasm/php/p273.Fn14151
func Fn14151(*base.Module)
//go:linkname Fn14316 github.com/mpyw/gophper-wasm/php/p265.Fn14316
func Fn14316(*base.Module,int32,int32)
//go:linkname Fn14317 github.com/mpyw/gophper-wasm/php/p265.Fn14317
func Fn14317(*base.Module,int32,int64)
//go:linkname Fn14347 github.com/mpyw/gophper-wasm/php/p237.Fn14347
func Fn14347(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn14365 github.com/mpyw/gophper-wasm/php/p271.Fn14365
func Fn14365(*base.Module,int32,int32)
//go:linkname Fn14611 github.com/mpyw/gophper-wasm/php/p271.Fn14611
func Fn14611(*base.Module,int32,int32,int32,int32)
//go:linkname Fn14713 github.com/mpyw/gophper-wasm/php/p271.Fn14713
func Fn14713(*base.Module,int32)int32
//go:linkname Fn14991 github.com/mpyw/gophper-wasm/php/p122.Fn14991
func Fn14991(*base.Module,int32,int32,int32)int32
//go:linkname Fn15043 github.com/mpyw/gophper-wasm/php/p195.Fn15043
func Fn15043(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn15058 github.com/mpyw/gophper-wasm/php/p229.Fn15058
func Fn15058(*base.Module,int32,int32)int32
//go:linkname Fn15064 github.com/mpyw/gophper-wasm/php/p28.Fn15064
func Fn15064(*base.Module,int32)int32
//go:linkname Fn15070 github.com/mpyw/gophper-wasm/php/p256.Fn15070
func Fn15070(*base.Module,int32)int32
//go:linkname Fn15073 github.com/mpyw/gophper-wasm/php/p266.Fn15073
func Fn15073(*base.Module,int32)
//go:linkname Fn15102 github.com/mpyw/gophper-wasm/php/p271.Fn15102
func Fn15102(*base.Module,int32,int32,int32)int32
//go:linkname Fn15127 github.com/mpyw/gophper-wasm/php/p150.Fn15127
func Fn15127(*base.Module,int32,int32)int32
//go:linkname Fn15129 github.com/mpyw/gophper-wasm/php/p262.Fn15129
func Fn15129(*base.Module,int32)
//go:linkname Fn15147 github.com/mpyw/gophper-wasm/php/p200.Fn15147
func Fn15147(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn15150 github.com/mpyw/gophper-wasm/php/p98.Fn15150
func Fn15150(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn15158 github.com/mpyw/gophper-wasm/php/p268.Fn15158
func Fn15158(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn15163 github.com/mpyw/gophper-wasm/php/p201.Fn15163
func Fn15163(*base.Module,int32)int32
//go:linkname Fn15165 github.com/mpyw/gophper-wasm/php/p239.Fn15165
func Fn15165(*base.Module,int32,int32)
//go:linkname Fn15168 github.com/mpyw/gophper-wasm/php/p148.Fn15168
func Fn15168(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn15172 github.com/mpyw/gophper-wasm/php/p271.Fn15172
func Fn15172(*base.Module,int32,int32,int32)int32
//go:linkname Fn15185 github.com/mpyw/gophper-wasm/php/p272.Fn15185
func Fn15185(*base.Module,int32,int32,int32)int32
//go:linkname Fn15199 github.com/mpyw/gophper-wasm/php/p177.Fn15199
func Fn15199(*base.Module,int32)int32
//go:linkname Fn15273 github.com/mpyw/gophper-wasm/php/p258.Fn15273
func Fn15273(*base.Module,int32)
//go:linkname Fn15276 github.com/mpyw/gophper-wasm/php/p179.Fn15276
func Fn15276(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn15280 github.com/mpyw/gophper-wasm/php/p238.Fn15280
func Fn15280(*base.Module,int32)int32
//go:linkname Fn15361 github.com/mpyw/gophper-wasm/php/p205.Fn15361
func Fn15361(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn15405 github.com/mpyw/gophper-wasm/php/p226.Fn15405
func Fn15405(*base.Module,int32,int32,int32)int32
//go:linkname Fn15420 github.com/mpyw/gophper-wasm/php/p217.Fn15420
func Fn15420(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn15479 github.com/mpyw/gophper-wasm/php/p265.Fn15479
func Fn15479(*base.Module,int32)
//go:linkname Fn15551 github.com/mpyw/gophper-wasm/php/p225.Fn15551
func Fn15551(*base.Module,int32)int32
//go:linkname Fn15573 github.com/mpyw/gophper-wasm/php/p269.Fn15573
func Fn15573(*base.Module,int32,int32)int32
//go:linkname Fn15577 github.com/mpyw/gophper-wasm/php/p263.Fn15577
func Fn15577(*base.Module,int32,int32)int32
//go:linkname Fn15578 github.com/mpyw/gophper-wasm/php/p261.Fn15578
func Fn15578(*base.Module,int32)int32
//go:linkname Fn15618 github.com/mpyw/gophper-wasm/php/p271.Fn15618
func Fn15618(*base.Module,int32,int32)
//go:linkname Fn16247 github.com/mpyw/gophper-wasm/php/p273.Fn16247
func Fn16247(*base.Module,int32,int32)int32
//go:linkname Fn16428 github.com/mpyw/gophper-wasm/php/p272.Fn16428
func Fn16428(*base.Module,int32)int32
//go:linkname Fn16618 github.com/mpyw/gophper-wasm/php/p271.Fn16618
func Fn16618(*base.Module,int32)int32
//go:linkname Fn16662 github.com/mpyw/gophper-wasm/php/p240.Fn16662
func Fn16662(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn16749 github.com/mpyw/gophper-wasm/php/p252.Fn16749
func Fn16749(*base.Module,int32,int32)int32
//go:linkname Fn16899 github.com/mpyw/gophper-wasm/php/p256.Fn16899
func Fn16899(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn17014 github.com/mpyw/gophper-wasm/php/p259.Fn17014
func Fn17014(*base.Module,int32)
//go:linkname Fn17052 github.com/mpyw/gophper-wasm/php/p267.Fn17052
func Fn17052(*base.Module,int32)
//go:linkname Fn17080 github.com/mpyw/gophper-wasm/php/p272.Fn17080
func Fn17080(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn17136 github.com/mpyw/gophper-wasm/php/p204.Fn17136
func Fn17136(*base.Module,int32,int32)int32
//go:linkname Fn17141 github.com/mpyw/gophper-wasm/php/p260.Fn17141
func Fn17141(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn17205 github.com/mpyw/gophper-wasm/php/p233.Fn17205
func Fn17205(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn17258 github.com/mpyw/gophper-wasm/php/p254.Fn17258
func Fn17258(*base.Module,int32,int32)int32
//go:linkname Fn17305 github.com/mpyw/gophper-wasm/php/p260.Fn17305
func Fn17305(*base.Module,int32)
//go:linkname Fn17318 github.com/mpyw/gophper-wasm/php/p174.Fn17318
func Fn17318(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn17320 github.com/mpyw/gophper-wasm/php/p209.Fn17320
func Fn17320(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn17322 github.com/mpyw/gophper-wasm/php/p272.Fn17322
func Fn17322(*base.Module,int32,int32,int32)int32
//go:linkname Fn17726 github.com/mpyw/gophper-wasm/php/p249.Fn17726
func Fn17726(*base.Module,int32)
//go:linkname Fn17729 github.com/mpyw/gophper-wasm/php/p258.Fn17729
func Fn17729(*base.Module,int32)int32
//go:linkname Fn17742 github.com/mpyw/gophper-wasm/php/p256.Fn17742
func Fn17742(*base.Module,int32,int32)int32
//go:linkname Fn17752 github.com/mpyw/gophper-wasm/php/p243.Fn17752
func Fn17752(*base.Module,int32,int32)int32
//go:linkname Fn17756 github.com/mpyw/gophper-wasm/php/p267.Fn17756
func Fn17756(*base.Module,int32)
//go:linkname Fn17759 github.com/mpyw/gophper-wasm/php/p248.Fn17759
func Fn17759(*base.Module,int32)int32
//go:linkname Fn17772 github.com/mpyw/gophper-wasm/php/p245.Fn17772
func Fn17772(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn17781 github.com/mpyw/gophper-wasm/php/p224.Fn17781
func Fn17781(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn17917 github.com/mpyw/gophper-wasm/php/p272.Fn17917
func Fn17917(*base.Module)int32
//go:linkname Fn17928 github.com/mpyw/gophper-wasm/php/p74.Fn17928
func Fn17928(*base.Module)
//go:linkname Fn17929 github.com/mpyw/gophper-wasm/php/p74.Fn17929
func Fn17929(*base.Module,int32,int32,int32)
//go:linkname Fn17930 github.com/mpyw/gophper-wasm/php/p74.Fn17930
func Fn17930(*base.Module,int32,int32,int32,int32)
//go:linkname Fn17989 github.com/mpyw/gophper-wasm/php/p271.Fn17989
func Fn17989(*base.Module,int32)int32
//go:linkname Fn18028 github.com/mpyw/gophper-wasm/php/p266.Fn18028
func Fn18028(*base.Module,int32)
//go:linkname Fn18033 github.com/mpyw/gophper-wasm/php/p271.Fn18033
func Fn18033(*base.Module,int32)int32
//go:linkname Fn18385 github.com/mpyw/gophper-wasm/php/p267.Fn18385
func Fn18385(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn18392 github.com/mpyw/gophper-wasm/php/p272.Fn18392
func Fn18392(*base.Module,int32)int32
//go:linkname Fn18426 github.com/mpyw/gophper-wasm/php/p268.Fn18426
func Fn18426(*base.Module,int32,int32)int32
//go:linkname Fn18477 github.com/mpyw/gophper-wasm/php/p273.Fn18477
func Fn18477(*base.Module,int32)int32
//go:linkname Fn18495 github.com/mpyw/gophper-wasm/php/p92.Fn18495
func Fn18495(*base.Module,int32,int32,int32)int32
//go:linkname Fn18496 github.com/mpyw/gophper-wasm/php/p241.Fn18496
func Fn18496(*base.Module,int32,int32)int32
//go:linkname Fn18563 github.com/mpyw/gophper-wasm/php/p185.Fn18563
func Fn18563(*base.Module,int32,int32,int32)int32
//go:linkname Fn18570 github.com/mpyw/gophper-wasm/php/p265.Fn18570
func Fn18570(*base.Module,int32)
//go:linkname Fn18588 github.com/mpyw/gophper-wasm/php/p270.Fn18588
func Fn18588(*base.Module,int32,int32)int32
//go:linkname Fn18591 github.com/mpyw/gophper-wasm/php/p260.Fn18591
func Fn18591(*base.Module,int32,int32,int32)int32
//go:linkname Fn18733 github.com/mpyw/gophper-wasm/php/p185.Fn18733
func Fn18733(*base.Module,int32)
//go:linkname Fn18739 github.com/mpyw/gophper-wasm/php/p229.Fn18739
func Fn18739(*base.Module,int32,int32)int32
//go:linkname Fn18781 github.com/mpyw/gophper-wasm/php/p265.Fn18781
func Fn18781(*base.Module,int32)
//go:linkname Fn18785 github.com/mpyw/gophper-wasm/php/p270.Fn18785
func Fn18785(*base.Module,int32,int32)int32
//go:linkname Fn18789 github.com/mpyw/gophper-wasm/php/p213.Fn18789
func Fn18789(*base.Module,int32,int32,int32)
//go:linkname Fn18824 github.com/mpyw/gophper-wasm/php/p271.Fn18824
func Fn18824(*base.Module,int32)
//go:linkname Fn18827 github.com/mpyw/gophper-wasm/php/p74.Fn18827
func Fn18827(*base.Module,int32,int32,int32)int32
//go:linkname Fn18829 github.com/mpyw/gophper-wasm/php/p267.Fn18829
func Fn18829(*base.Module,int32,int32,int32)
//go:linkname Fn18831 github.com/mpyw/gophper-wasm/php/p265.Fn18831
func Fn18831(*base.Module,int32,int32,int32,int32)
//go:linkname Fn18832 github.com/mpyw/gophper-wasm/php/p270.Fn18832
func Fn18832(*base.Module,int32,int32)
//go:linkname Fn18852 github.com/mpyw/gophper-wasm/php/p267.Fn18852
func Fn18852(*base.Module,int32,int32)int32
//go:linkname Fn18855 github.com/mpyw/gophper-wasm/php/p270.Fn18855
func Fn18855(*base.Module,int32,int32,int32)int32
//go:linkname Fn18859 github.com/mpyw/gophper-wasm/php/p252.Fn18859
func Fn18859(*base.Module,int32,int32)int32
//go:linkname Fn18860 github.com/mpyw/gophper-wasm/php/p271.Fn18860
func Fn18860(*base.Module,int32)int32
//go:linkname Fn18862 github.com/mpyw/gophper-wasm/php/p262.Fn18862
func Fn18862(*base.Module,int32,int32,int32)int32
//go:linkname Fn18868 github.com/mpyw/gophper-wasm/php/p268.Fn18868
func Fn18868(*base.Module,int32)int32
//go:linkname Fn18869 github.com/mpyw/gophper-wasm/php/p267.Fn18869
func Fn18869(*base.Module,int32)int32
//go:linkname Fn18870 github.com/mpyw/gophper-wasm/php/p228.Fn18870
func Fn18870(*base.Module,int32,int64,int32)int32
//go:linkname Fn18872 github.com/mpyw/gophper-wasm/php/p262.Fn18872
func Fn18872(*base.Module,int32,int32,int32)int32
//go:linkname Fn18873 github.com/mpyw/gophper-wasm/php/p235.Fn18873
func Fn18873(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn18876 github.com/mpyw/gophper-wasm/php/p269.Fn18876
func Fn18876(*base.Module,int32)
//go:linkname Fn18900 github.com/mpyw/gophper-wasm/php/p190.Fn18900
func Fn18900(*base.Module,int32,int32)int32
//go:linkname Fn18902 github.com/mpyw/gophper-wasm/php/p211.Fn18902
func Fn18902(*base.Module,int32,int32)int32
//go:linkname Fn18917 github.com/mpyw/gophper-wasm/php/p267.Fn18917
func Fn18917(*base.Module,int32,int32,int32)int32
//go:linkname Fn18926 github.com/mpyw/gophper-wasm/php/p254.Fn18926
func Fn18926(*base.Module,int32,int32,int32)int32
//go:linkname Fn18927 github.com/mpyw/gophper-wasm/php/p250.Fn18927
func Fn18927(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn18963 github.com/mpyw/gophper-wasm/php/p216.Fn18963
func Fn18963(*base.Module,int32)
//go:linkname Fn18965 github.com/mpyw/gophper-wasm/php/p232.Fn18965
func Fn18965(*base.Module,int32,int32,int32)int32
//go:linkname Fn18967 github.com/mpyw/gophper-wasm/php/p201.Fn18967
func Fn18967(*base.Module,int32,int32,int32)int32
//go:linkname Fn18971 github.com/mpyw/gophper-wasm/php/p205.Fn18971
func Fn18971(*base.Module,int32,int32)int32
//go:linkname Fn18972 github.com/mpyw/gophper-wasm/php/p270.Fn18972
func Fn18972(*base.Module,int32,int32)int32
//go:linkname Fn18973 github.com/mpyw/gophper-wasm/php/p238.Fn18973
func Fn18973(*base.Module,int32,int32,int32)int32
//go:linkname Fn19029 github.com/mpyw/gophper-wasm/php/p271.Fn19029
func Fn19029(*base.Module)int32
//go:linkname Fn19031 github.com/mpyw/gophper-wasm/php/p271.Fn19031
func Fn19031(*base.Module,int32)
//go:linkname Fn19032 github.com/mpyw/gophper-wasm/php/p269.Fn19032
func Fn19032(*base.Module,int32,int32)int32
//go:linkname Fn19055 github.com/mpyw/gophper-wasm/php/p238.Fn19055
func Fn19055(*base.Module,int32)int32
//go:linkname Fn19057 github.com/mpyw/gophper-wasm/php/p272.Fn19057
func Fn19057(*base.Module,int32)int32
//go:linkname Fn19058 github.com/mpyw/gophper-wasm/php/p272.Fn19058
func Fn19058(*base.Module,int32)int32
//go:linkname Fn19065 github.com/mpyw/gophper-wasm/php/p239.Fn19065
func Fn19065(*base.Module,int32)int32
//go:linkname Fn19066 github.com/mpyw/gophper-wasm/php/p271.Fn19066
func Fn19066(*base.Module,int32)int32
//go:linkname Fn19074 github.com/mpyw/gophper-wasm/php/p272.Fn19074
func Fn19074(*base.Module,int32,int32,int32)int32
//go:linkname Fn19077 github.com/mpyw/gophper-wasm/php/p237.Fn19077
func Fn19077(*base.Module,int32,int32,int32)int32
//go:linkname Fn19121 github.com/mpyw/gophper-wasm/php/p271.Fn19121
func Fn19121(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn19137 github.com/mpyw/gophper-wasm/php/p272.Fn19137
func Fn19137(*base.Module,int32,int32,int32)int32
//go:linkname Fn19157 github.com/mpyw/gophper-wasm/php/p181.Fn19157
func Fn19157(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn19267 github.com/mpyw/gophper-wasm/php/p257.Fn19267
func Fn19267(*base.Module,int32,int32,int32)int32
//go:linkname Fn19274 github.com/mpyw/gophper-wasm/php/p256.Fn19274
func Fn19274(*base.Module)int32
//go:linkname Fn19275 github.com/mpyw/gophper-wasm/php/p191.Fn19275
func Fn19275(*base.Module,int32,int32)int32
//go:linkname Fn19292 github.com/mpyw/gophper-wasm/php/p254.Fn19292
func Fn19292(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn19293 github.com/mpyw/gophper-wasm/php/p265.Fn19293
func Fn19293(*base.Module,int32)
//go:linkname Fn19386 github.com/mpyw/gophper-wasm/php/p269.Fn19386
func Fn19386(*base.Module,int32,int32)int32
//go:linkname Fn19435 github.com/mpyw/gophper-wasm/php/p271.Fn19435
func Fn19435(*base.Module)int32
//go:linkname Fn19439 github.com/mpyw/gophper-wasm/php/p271.Fn19439
func Fn19439(*base.Module,int32)
//go:linkname Fn19448 github.com/mpyw/gophper-wasm/php/p74.Fn19448
func Fn19448(*base.Module,int32,int32)int32
//go:linkname Fn19840 github.com/mpyw/gophper-wasm/php/p272.Fn19840
func Fn19840(*base.Module,int32,int32,int32)int32
//go:linkname Fn19877 github.com/mpyw/gophper-wasm/php/p269.Fn19877
func Fn19877(*base.Module,int32,int32)int32
//go:linkname Fn19956 github.com/mpyw/gophper-wasm/php/p262.Fn19956
func Fn19956(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn19961 github.com/mpyw/gophper-wasm/php/p272.Fn19961
func Fn19961(*base.Module,int32)
//go:linkname Fn19998 github.com/mpyw/gophper-wasm/php/p273.Fn19998
func Fn19998(*base.Module,int32)
//go:linkname Fn20024 github.com/mpyw/gophper-wasm/php/p272.Fn20024
func Fn20024(*base.Module,int32)
//go:linkname Fn20030 github.com/mpyw/gophper-wasm/php/p273.Fn20030
func Fn20030(*base.Module,int32)int32
//go:linkname Fn20064 github.com/mpyw/gophper-wasm/php/p272.Fn20064
func Fn20064(*base.Module,int32)
//go:linkname Fn20067 github.com/mpyw/gophper-wasm/php/p272.Fn20067
func Fn20067(*base.Module,int32)
//go:linkname Fn20070 github.com/mpyw/gophper-wasm/php/p264.Fn20070
func Fn20070(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn20074 github.com/mpyw/gophper-wasm/php/p269.Fn20074
func Fn20074(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn20649 github.com/mpyw/gophper-wasm/php/p119.Fn20649
func Fn20649(*base.Module,int32,int32,int32)int32
//go:linkname Fn20671 github.com/mpyw/gophper-wasm/php/p270.Fn20671
func Fn20671(*base.Module,int32)
//go:linkname Fn20674 github.com/mpyw/gophper-wasm/php/p106.Fn20674
func Fn20674(*base.Module,int32)int32
//go:linkname Fn21388 github.com/mpyw/gophper-wasm/php/p255.Fn21388
func Fn21388(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn21540 github.com/mpyw/gophper-wasm/php/p221.Fn21540
func Fn21540(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn21796 github.com/mpyw/gophper-wasm/php/p213.Fn21796
func Fn21796(*base.Module,int32)int32
//go:linkname Fn22225 github.com/mpyw/gophper-wasm/php/p174.Fn22225
func Fn22225(*base.Module,int32)int32
//go:linkname Fn22852 github.com/mpyw/gophper-wasm/php/p261.Fn22852
func Fn22852(*base.Module,int32,int32)
//go:linkname Fn22857 github.com/mpyw/gophper-wasm/php/p25.Fn22857
func Fn22857(*base.Module)int32
//go:linkname Fn22859 github.com/mpyw/gophper-wasm/php/p226.Fn22859
func Fn22859(*base.Module,int64)int32
//go:linkname Fn22861 github.com/mpyw/gophper-wasm/php/p217.Fn22861
func Fn22861(*base.Module,int32,int64)int32
//go:linkname Fn22866 github.com/mpyw/gophper-wasm/php/p25.Fn22866
func Fn22866(*base.Module,int32,int32)int32
//go:linkname Fn22877 github.com/mpyw/gophper-wasm/php/p253.Fn22877
func Fn22877(*base.Module,int32,int32)int32
//go:linkname Fn22900 github.com/mpyw/gophper-wasm/php/p192.Fn22900
func Fn22900(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn22901 github.com/mpyw/gophper-wasm/php/p78.Fn22901
func Fn22901(*base.Module,int32)int32
//go:linkname Fn22902 github.com/mpyw/gophper-wasm/php/p240.Fn22902
func Fn22902(*base.Module,int32,int32)int64
//go:linkname Fn22906 github.com/mpyw/gophper-wasm/php/p230.Fn22906
func Fn22906(*base.Module,int32)
//go:linkname Fn22907 github.com/mpyw/gophper-wasm/php/p252.Fn22907
func Fn22907(*base.Module,int32)int32
//go:linkname Fn22908 github.com/mpyw/gophper-wasm/php/p272.Fn22908
func Fn22908(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn22912 github.com/mpyw/gophper-wasm/php/p260.Fn22912
func Fn22912(*base.Module,int32,int32)int32
//go:linkname Fn22913 github.com/mpyw/gophper-wasm/php/p25.Fn22913
func Fn22913(*base.Module,int32,int32,int32)
//go:linkname Fn22914 github.com/mpyw/gophper-wasm/php/p25.Fn22914
func Fn22914(*base.Module,int32,int32,int32)int32
//go:linkname Fn22920 github.com/mpyw/gophper-wasm/php/p186.Fn22920
func Fn22920(*base.Module,int32)int32
//go:linkname Fn22921 github.com/mpyw/gophper-wasm/php/p259.Fn22921
func Fn22921(*base.Module,int32,int32)
//go:linkname Fn22983 github.com/mpyw/gophper-wasm/php/p272.Fn22983
func Fn22983(*base.Module,int32,int32)int32
//go:linkname Fn22991 github.com/mpyw/gophper-wasm/php/p230.Fn22991
func Fn22991(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn22993 github.com/mpyw/gophper-wasm/php/p248.Fn22993
func Fn22993(*base.Module,int32)
//go:linkname Fn23002 github.com/mpyw/gophper-wasm/php/p240.Fn23002
func Fn23002(*base.Module,int32,int32)
//go:linkname Fn23046 github.com/mpyw/gophper-wasm/php/p222.Fn23046
func Fn23046(*base.Module,int32,int32,int32,int32)
//go:linkname Fn23055 github.com/mpyw/gophper-wasm/php/p263.Fn23055
func Fn23055(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn23340 github.com/mpyw/gophper-wasm/php/p211.Fn23340
func Fn23340(*base.Module,int32,int32,int32)int32
//go:linkname Fn23402 github.com/mpyw/gophper-wasm/php/p89.Fn23402
func Fn23402(*base.Module,int32,int32,int32)int32
//go:linkname Fn23403 github.com/mpyw/gophper-wasm/php/p184.Fn23403
func Fn23403(*base.Module,int32,int32,int32)
//go:linkname Fn23415 github.com/mpyw/gophper-wasm/php/p178.Fn23415
func Fn23415(*base.Module,int32,int32)int32
//go:linkname Fn23499 github.com/mpyw/gophper-wasm/php/p81.Fn23499
func Fn23499(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn23516 github.com/mpyw/gophper-wasm/php/p196.Fn23516
func Fn23516(*base.Module,int32,int32,int32)int32
//go:linkname Fn24494 github.com/mpyw/gophper-wasm/php/p254.Fn24494
func Fn24494(*base.Module,int32,int32,int32)
//go:linkname Fn24498 github.com/mpyw/gophper-wasm/php/p261.Fn24498
func Fn24498(*base.Module,int32,int32,int32)
//go:linkname Fn24501 github.com/mpyw/gophper-wasm/php/p261.Fn24501
func Fn24501(*base.Module,int32,int32,int32)
//go:linkname Fn24513 github.com/mpyw/gophper-wasm/php/p265.Fn24513
func Fn24513(*base.Module,int32,int32,int32,int32)
//go:linkname Fn24729 github.com/mpyw/gophper-wasm/php/p271.Fn24729
func Fn24729(*base.Module,int32,int32)int32
//go:linkname Fn24764 github.com/mpyw/gophper-wasm/php/p203.Fn24764
func Fn24764(*base.Module,int32,int32,int64,int32)
//go:linkname Fn24786 github.com/mpyw/gophper-wasm/php/p270.Fn24786
func Fn24786(*base.Module,int32)int32
//go:linkname Fn24833 github.com/mpyw/gophper-wasm/php/p270.Fn24833
func Fn24833(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn24838 github.com/mpyw/gophper-wasm/php/p271.Fn24838
func Fn24838(*base.Module,int32)
//go:linkname Fn24996 github.com/mpyw/gophper-wasm/php/p184.Fn24996
func Fn24996(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn25033 github.com/mpyw/gophper-wasm/php/p189.Fn25033
func Fn25033(*base.Module,int32)int32
//go:linkname Fn25192 github.com/mpyw/gophper-wasm/php/p272.Fn25192
func Fn25192(*base.Module,int32,int32)int32
//go:linkname Fn25405 github.com/mpyw/gophper-wasm/php/p267.Fn25405
func Fn25405(*base.Module,int32,int32)int32
//go:linkname Fn25425 github.com/mpyw/gophper-wasm/php/p265.Fn25425
func Fn25425(*base.Module,int32)
//go:linkname Fn25429 github.com/mpyw/gophper-wasm/php/p253.Fn25429
func Fn25429(*base.Module,int64)int32
//go:linkname Fn25617 github.com/mpyw/gophper-wasm/php/p114.Fn25617
func Fn25617(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn25714 github.com/mpyw/gophper-wasm/php/p259.Fn25714
func Fn25714(*base.Module,int32,int32,int32)int32
//go:linkname Fn25816 github.com/mpyw/gophper-wasm/php/p264.Fn25816
func Fn25816(*base.Module,int32,int32)
//go:linkname Fn25824 github.com/mpyw/gophper-wasm/php/p267.Fn25824
func Fn25824(*base.Module,int32,int32)
//go:linkname Fn25829 github.com/mpyw/gophper-wasm/php/p264.Fn25829
func Fn25829(*base.Module,int32,int32)int32
//go:linkname Fn25836 github.com/mpyw/gophper-wasm/php/p267.Fn25836
func Fn25836(*base.Module,int32,int32,int32)
//go:linkname Fn25846 github.com/mpyw/gophper-wasm/php/p229.Fn25846
func Fn25846(*base.Module,int32,int32,int32)int32
//go:linkname Fn25953 github.com/mpyw/gophper-wasm/php/p272.Fn25953
func Fn25953(*base.Module,int32)int32
//go:linkname Fn26004 github.com/mpyw/gophper-wasm/php/p258.Fn26004
func Fn26004(*base.Module,int32,int32)int32
//go:linkname Fn26005 github.com/mpyw/gophper-wasm/php/p257.Fn26005
func Fn26005(*base.Module,int32,int32)int32
//go:linkname Fn26013 github.com/mpyw/gophper-wasm/php/p244.Fn26013
func Fn26013(*base.Module,int32,int32)int32
//go:linkname Fn26112 github.com/mpyw/gophper-wasm/php/p273.Fn26112
func Fn26112(*base.Module,int32)int32
//go:linkname Fn26218 github.com/mpyw/gophper-wasm/php/p268.Fn26218
func Fn26218(*base.Module,int32)
//go:linkname Fn26811 github.com/mpyw/gophper-wasm/php/p223.Fn26811
func Fn26811(*base.Module,int32,int32,int32,int32,int32,int32)
//go:linkname Fn26836 github.com/mpyw/gophper-wasm/php/p238.Fn26836
func Fn26836(*base.Module,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn27066 github.com/mpyw/gophper-wasm/php/p273.Fn27066
func Fn27066(*base.Module,int32)int32
//go:linkname Fn29358 github.com/mpyw/gophper-wasm/php/p267.Fn29358
func Fn29358(*base.Module,int32)int32
//go:linkname Fn29409 github.com/mpyw/gophper-wasm/php/p262.Fn29409
func Fn29409(*base.Module,int32,int32)int32
//go:linkname Fn29485 github.com/mpyw/gophper-wasm/php/p264.Fn29485
func Fn29485(*base.Module,int32,int32)float64
//go:linkname Fn29499 github.com/mpyw/gophper-wasm/php/p259.Fn29499
func Fn29499(*base.Module,int32,int32,int32,float64)int32
//go:linkname Fn30730 github.com/mpyw/gophper-wasm/php/p270.Fn30730
func Fn30730(*base.Module,int32,int32)
//go:linkname Fn30733 github.com/mpyw/gophper-wasm/php/p124.Fn30733
func Fn30733(*base.Module,int32,int32,int32)int32
//go:linkname Fn30773 github.com/mpyw/gophper-wasm/php/p187.Fn30773
func Fn30773(*base.Module,int32,int32,int32)
//go:linkname Fn31566 github.com/mpyw/gophper-wasm/php/p240.Fn31566
func Fn31566(*base.Module,int32,int32,int32)int32
//go:linkname Fn31607 github.com/mpyw/gophper-wasm/php/p250.Fn31607
func Fn31607(*base.Module,int32,int32)int32
//go:linkname Fn31681 github.com/mpyw/gophper-wasm/php/p258.Fn31681
func Fn31681(*base.Module,int32,int32)float64
//go:linkname Fn31851 github.com/mpyw/gophper-wasm/php/p245.Fn31851
func Fn31851(*base.Module,int32,float64,int32,int32)
//go:linkname Fn32057 github.com/mpyw/gophper-wasm/php/p264.Fn32057
func Fn32057(*base.Module,int32,int32,int32)
//go:linkname Fn32068 github.com/mpyw/gophper-wasm/php/p272.Fn32068
func Fn32068(*base.Module,int32)int32
//go:linkname Fn32083 github.com/mpyw/gophper-wasm/php/p266.Fn32083
func Fn32083(*base.Module,int32,int32)
//go:linkname Fn32095 github.com/mpyw/gophper-wasm/php/p264.Fn32095
func Fn32095(*base.Module,int32,int32)
//go:linkname Fn32104 github.com/mpyw/gophper-wasm/php/p264.Fn32104
func Fn32104(*base.Module,int32,int32,int32)int32
//go:linkname Fn32105 github.com/mpyw/gophper-wasm/php/p229.Fn32105
func Fn32105(*base.Module,int32)int32
//go:linkname Fn32402 github.com/mpyw/gophper-wasm/php/p172.Fn32402
func Fn32402(*base.Module,int32)
//go:linkname Fn32450 github.com/mpyw/gophper-wasm/php/p132.Fn32450
func Fn32450(*base.Module,int32,int32,int32)
//go:linkname Fn32623 github.com/mpyw/gophper-wasm/php/p271.Fn32623
func Fn32623(*base.Module,int32)int32
//go:linkname Fn33062 github.com/mpyw/gophper-wasm/php/p162.Fn33062
func Fn33062(*base.Module,int32,int32)int64
//go:linkname Fn33588 github.com/mpyw/gophper-wasm/php/p245.Fn33588
func Fn33588(*base.Module,int32)int32
//go:linkname Fn33742 github.com/mpyw/gophper-wasm/php/p272.Fn33742
func Fn33742(*base.Module,int32)
//go:linkname Fn33852 github.com/mpyw/gophper-wasm/php/p100.Fn33852
func Fn33852(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn33994 github.com/mpyw/gophper-wasm/php/p253.Fn33994
func Fn33994(*base.Module,int32)int32
//go:linkname Fn34166 github.com/mpyw/gophper-wasm/php/p251.Fn34166
func Fn34166(*base.Module,int32,int32,int32)int32
//go:linkname Fn34273 github.com/mpyw/gophper-wasm/php/p267.Fn34273
func Fn34273(*base.Module,int32,int32,int32)int32
//go:linkname Fn34277 github.com/mpyw/gophper-wasm/php/p263.Fn34277
func Fn34277(*base.Module,int32,int32,int32,int32)
//go:linkname Fn34278 github.com/mpyw/gophper-wasm/php/p208.Fn34278
func Fn34278(*base.Module,int32)int32
//go:linkname Fn34280 github.com/mpyw/gophper-wasm/php/p266.Fn34280
func Fn34280(*base.Module,int32)
//go:linkname Fn34693 github.com/mpyw/gophper-wasm/php/p166.Fn34693
func Fn34693(*base.Module,int32,int32,int32)int32
//go:linkname Fn34868 github.com/mpyw/gophper-wasm/php/p218.Fn34868
func Fn34868(*base.Module,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn35008 github.com/mpyw/gophper-wasm/php/p264.Fn35008
func Fn35008(*base.Module,int32,int32)int32
//go:linkname Fn35245 github.com/mpyw/gophper-wasm/php/p238.Fn35245
func Fn35245(*base.Module,int32)
//go:linkname Fn35250 github.com/mpyw/gophper-wasm/php/p229.Fn35250
func Fn35250(*base.Module,int32,int32)int32
//go:linkname Fn35256 github.com/mpyw/gophper-wasm/php/p266.Fn35256
func Fn35256(*base.Module,int32,int32,int32,int32)
//go:linkname Fn35414 github.com/mpyw/gophper-wasm/php/p241.Fn35414
func Fn35414(*base.Module,int32)int32
//go:linkname Fn35502 github.com/mpyw/gophper-wasm/php/p167.Fn35502
func Fn35502(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn35509 github.com/mpyw/gophper-wasm/php/p163.Fn35509
func Fn35509(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn35518 github.com/mpyw/gophper-wasm/php/p152.Fn35518
func Fn35518(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn35521 github.com/mpyw/gophper-wasm/php/p267.Fn35521
func Fn35521(*base.Module,int32)int32
//go:linkname Fn35527 github.com/mpyw/gophper-wasm/php/p268.Fn35527
func Fn35527(*base.Module,int32,int32)int32
//go:linkname Fn35555 github.com/mpyw/gophper-wasm/php/p244.Fn35555
func Fn35555(*base.Module,int32,int32,int32)
//go:linkname Fn35560 github.com/mpyw/gophper-wasm/php/p264.Fn35560
func Fn35560(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn35776 github.com/mpyw/gophper-wasm/php/p271.Fn35776
func Fn35776(*base.Module,int32,int32,int32)
//go:linkname Fn35780 github.com/mpyw/gophper-wasm/php/p265.Fn35780
func Fn35780(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn35784 github.com/mpyw/gophper-wasm/php/p114.Fn35784
func Fn35784(*base.Module,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn35792 github.com/mpyw/gophper-wasm/php/p270.Fn35792
func Fn35792(*base.Module,int32)int64
//go:linkname Fn35796 github.com/mpyw/gophper-wasm/php/p256.Fn35796
func Fn35796(*base.Module,int32,int64)int32
//go:linkname Fn35871 github.com/mpyw/gophper-wasm/php/p262.Fn35871
func Fn35871(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn35874 github.com/mpyw/gophper-wasm/php/p256.Fn35874
func Fn35874(*base.Module,int32)int32
//go:linkname Fn35875 github.com/mpyw/gophper-wasm/php/p260.Fn35875
func Fn35875(*base.Module,int32)
//go:linkname Fn35879 github.com/mpyw/gophper-wasm/php/p245.Fn35879
func Fn35879(*base.Module,int32,int32,int32)
//go:linkname Fn35913 github.com/mpyw/gophper-wasm/php/p158.Fn35913
func Fn35913(*base.Module,int32)int32
//go:linkname Fn35998 github.com/mpyw/gophper-wasm/php/p75.Fn35998
func Fn35998(*base.Module,int32,int32,int32)int32
//go:linkname Fn36001 github.com/mpyw/gophper-wasm/php/p249.Fn36001
func Fn36001(*base.Module,int32,int32,int32)
//go:linkname Fn36056 github.com/mpyw/gophper-wasm/php/p192.Fn36056
func Fn36056(*base.Module,int32,int32)int32
//go:linkname Fn36070 github.com/mpyw/gophper-wasm/php/p263.Fn36070
func Fn36070(*base.Module,int32,int32)
//go:linkname Fn36083 github.com/mpyw/gophper-wasm/php/p262.Fn36083
func Fn36083(*base.Module,int32,int32)
//go:linkname Fn36085 github.com/mpyw/gophper-wasm/php/p263.Fn36085
func Fn36085(*base.Module,int32,int32)int32
//go:linkname Fn36534 github.com/mpyw/gophper-wasm/php/p271.Fn36534
func Fn36534(*base.Module,int32,int32)int32
//go:linkname Fn36614 github.com/mpyw/gophper-wasm/php/p239.Fn36614
func Fn36614(*base.Module,int32)
//go:linkname Fn36628 github.com/mpyw/gophper-wasm/php/p245.Fn36628
func Fn36628(*base.Module,int32)
//go:linkname Fn36630 github.com/mpyw/gophper-wasm/php/p204.Fn36630
func Fn36630(*base.Module,int32,int32,int32)
//go:linkname Fn36713 github.com/mpyw/gophper-wasm/php/p265.Fn36713
func Fn36713(*base.Module,int32,int32,int32)
//go:linkname Fn36746 github.com/mpyw/gophper-wasm/php/p267.Fn36746
func Fn36746(*base.Module,int32,int32)
//go:linkname Fn36868 github.com/mpyw/gophper-wasm/php/p76.Fn36868
func Fn36868(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn36870 github.com/mpyw/gophper-wasm/php/p247.Fn36870
func Fn36870(*base.Module,int32,int32,int32)int32
//go:linkname Fn36945 github.com/mpyw/gophper-wasm/php/p185.Fn36945
func Fn36945(*base.Module,int32,int32,int64)
//go:linkname Fn36951 github.com/mpyw/gophper-wasm/php/p188.Fn36951
func Fn36951(*base.Module,int32,int32,int64)
//go:linkname Fn37037 github.com/mpyw/gophper-wasm/php/p254.Fn37037
func Fn37037(*base.Module,int32,int32)
//go:linkname Fn37099 github.com/mpyw/gophper-wasm/php/p235.Fn37099
func Fn37099(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn37243 github.com/mpyw/gophper-wasm/php/p63.Fn37243
func Fn37243(*base.Module,int32,int32,int32,int32)
//go:linkname Fn37245 github.com/mpyw/gophper-wasm/php/p237.Fn37245
func Fn37245(*base.Module,int32,int32)
//go:linkname Fn37745 github.com/mpyw/gophper-wasm/php/p272.Fn37745
func Fn37745(*base.Module,int32,int64,int32)int32
//go:linkname Fn37746 github.com/mpyw/gophper-wasm/php/p272.Fn37746
func Fn37746(*base.Module,int32,int32)int32
//go:linkname Fn37751 github.com/mpyw/gophper-wasm/php/p272.Fn37751
func Fn37751(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn37763 github.com/mpyw/gophper-wasm/php/p272.Fn37763
func Fn37763(*base.Module)
//go:linkname Fn37790 github.com/mpyw/gophper-wasm/php/p269.Fn37790
func Fn37790(*base.Module,int32,int32,int32,int32)
//go:linkname Fn37813 github.com/mpyw/gophper-wasm/php/p202.Fn37813
func Fn37813(*base.Module,int64,int32)int32
//go:linkname Fn37816 github.com/mpyw/gophper-wasm/php/p269.Fn37816
func Fn37816(*base.Module,int32,int32,int32,int32)
//go:linkname Fn37822 github.com/mpyw/gophper-wasm/php/p270.Fn37822
func Fn37822(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn37874 github.com/mpyw/gophper-wasm/php/p273.Fn37874
func Fn37874(*base.Module,float32)float32
//go:linkname Fn37920 github.com/mpyw/gophper-wasm/php/p226.Fn37920
func Fn37920(*base.Module,int32)int32
//go:linkname Fn37921 github.com/mpyw/gophper-wasm/php/p270.Fn37921
func Fn37921(*base.Module,int32)
//go:linkname Fn37929 github.com/mpyw/gophper-wasm/php/p266.Fn37929
func Fn37929(*base.Module,int32)int32
//go:linkname Fn37951 github.com/mpyw/gophper-wasm/php/p231.Fn37951
func Fn37951(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn37958 github.com/mpyw/gophper-wasm/php/p270.Fn37958
func Fn37958(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn37979 github.com/mpyw/gophper-wasm/php/p263.Fn37979
func Fn37979(*base.Module,int32,int32,int32)int64
//go:linkname Fn37982 github.com/mpyw/gophper-wasm/php/p223.Fn37982
func Fn37982(*base.Module,int32,int32,int32)int32
//go:linkname Fn37989 github.com/mpyw/gophper-wasm/php/p225.Fn37989
func Fn37989(*base.Module,int32,int32)int32
//go:linkname Fn37990 github.com/mpyw/gophper-wasm/php/p265.Fn37990
func Fn37990(*base.Module,int32,int32)int32
//go:linkname Fn37991 github.com/mpyw/gophper-wasm/php/p272.Fn37991
func Fn37991(*base.Module,int32,int32)int32
//go:linkname Fn37993 github.com/mpyw/gophper-wasm/php/p270.Fn37993
func Fn37993(*base.Module,int32)int32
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
