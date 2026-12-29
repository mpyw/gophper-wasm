//go:build !arm64 && !amd64

package p235
import(base"github.com/mpyw/gophper-wasm/php/base"
_"unsafe"
)
//go:linkname Fn132 github.com/mpyw/gophper-wasm/php/p253.Fn132
func Fn132(*base.Module,int32)int32
//go:linkname Fn195 github.com/mpyw/gophper-wasm/php/p251.Fn195
func Fn195(*base.Module,int32)
//go:linkname Fn369 github.com/mpyw/gophper-wasm/php/p271.Fn369
func Fn369(*base.Module,int32)
//go:linkname Fn401 github.com/mpyw/gophper-wasm/php/p248.Fn401
func Fn401(*base.Module,int32,int32)int32
//go:linkname Fn402 github.com/mpyw/gophper-wasm/php/p210.Fn402
func Fn402(*base.Module,int32,int32)int32
//go:linkname Fn743 github.com/mpyw/gophper-wasm/php/p261.Fn743
func Fn743(*base.Module,int32,int32,int32,int32)
//go:linkname Fn874 github.com/mpyw/gophper-wasm/php/p268.Fn874
func Fn874(*base.Module,int32)int32
//go:linkname Fn915 github.com/mpyw/gophper-wasm/php/p227.Fn915
func Fn915(*base.Module,int32,int32,int32,int32,int32,int64)int32
//go:linkname Fn1428 github.com/mpyw/gophper-wasm/php/p268.Fn1428
func Fn1428(*base.Module,int32,int32)
//go:linkname Fn1446 github.com/mpyw/gophper-wasm/php/p238.Fn1446
func Fn1446(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn1487 github.com/mpyw/gophper-wasm/php/p252.Fn1487
func Fn1487(*base.Module,int32,int32,int32,int32)
//go:linkname Fn1735 github.com/mpyw/gophper-wasm/php/p187.Fn1735
func Fn1735(*base.Module,int32,int32,int32)
//go:linkname Fn1783 github.com/mpyw/gophper-wasm/php/p261.Fn1783
func Fn1783(*base.Module,int32,int32,int32,int32)
//go:linkname Fn1786 github.com/mpyw/gophper-wasm/php/p205.Fn1786
func Fn1786(*base.Module,int32,int32,int32)
//go:linkname Fn1894 github.com/mpyw/gophper-wasm/php/p66.Fn1894
func Fn1894(*base.Module,int32,int32,int32)int32
//go:linkname Fn1910 github.com/mpyw/gophper-wasm/php/p273.Fn1910
func Fn1910(*base.Module,int64)int32
//go:linkname Fn2675 github.com/mpyw/gophper-wasm/php/p272.Fn2675
func Fn2675(*base.Module,int32)int32
//go:linkname Fn2785 github.com/mpyw/gophper-wasm/php/p241.Fn2785
func Fn2785(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn3096 github.com/mpyw/gophper-wasm/php/p266.Fn3096
func Fn3096(*base.Module,int32)
//go:linkname Fn3102 github.com/mpyw/gophper-wasm/php/p269.Fn3102
func Fn3102(*base.Module,int32,int32,int32)
//go:linkname Fn3104 github.com/mpyw/gophper-wasm/php/p272.Fn3104
func Fn3104(*base.Module,int32,int32)
//go:linkname Fn3761 github.com/mpyw/gophper-wasm/php/p226.Fn3761
func Fn3761(*base.Module,int32)int32
//go:linkname Fn3788 github.com/mpyw/gophper-wasm/php/p269.Fn3788
func Fn3788(*base.Module,int32,int32,int32)int32
//go:linkname Fn3799 github.com/mpyw/gophper-wasm/php/p265.Fn3799
func Fn3799(*base.Module,int32,int32,int32)int32
//go:linkname Fn3806 github.com/mpyw/gophper-wasm/php/p269.Fn3806
func Fn3806(*base.Module,int32,int32)int32
//go:linkname Fn3826 github.com/mpyw/gophper-wasm/php/p271.Fn3826
func Fn3826(*base.Module,int32)int32
//go:linkname Fn3865 github.com/mpyw/gophper-wasm/php/p272.Fn3865
func Fn3865(*base.Module,int32)
//go:linkname Fn3909 github.com/mpyw/gophper-wasm/php/p260.Fn3909
func Fn3909(*base.Module,int32,int32,int32)int32
//go:linkname Fn4327 github.com/mpyw/gophper-wasm/php/p270.Fn4327
func Fn4327(*base.Module,int32)int32
//go:linkname Fn4328 github.com/mpyw/gophper-wasm/php/p270.Fn4328
func Fn4328(*base.Module,int32,int32)int32
//go:linkname Fn4330 github.com/mpyw/gophper-wasm/php/p270.Fn4330
func Fn4330(*base.Module,int32)int32
//go:linkname Fn4331 github.com/mpyw/gophper-wasm/php/p159.Fn4331
func Fn4331(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn4853 github.com/mpyw/gophper-wasm/php/p146.Fn4853
func Fn4853(*base.Module,int32,int32,int32)int32
//go:linkname Fn4943 github.com/mpyw/gophper-wasm/php/p203.Fn4943
func Fn4943(*base.Module,int32,int32,int32)
//go:linkname Fn5218 github.com/mpyw/gophper-wasm/php/p266.Fn5218
func Fn5218(*base.Module,int32,int32)int32
//go:linkname Fn5233 github.com/mpyw/gophper-wasm/php/p206.Fn5233
func Fn5233(*base.Module,int32)int32
//go:linkname Fn5440 github.com/mpyw/gophper-wasm/php/p190.Fn5440
func Fn5440(*base.Module,int32,int32,int32,int32)
//go:linkname Fn5827 github.com/mpyw/gophper-wasm/php/p258.Fn5827
func Fn5827(*base.Module,int32)
//go:linkname Fn5833 github.com/mpyw/gophper-wasm/php/p273.Fn5833
func Fn5833(*base.Module,int32,int32)int32
//go:linkname Fn6351 github.com/mpyw/gophper-wasm/php/p186.Fn6351
func Fn6351(*base.Module,int32,int32,int32)int32
//go:linkname Fn6499 github.com/mpyw/gophper-wasm/php/p236.Fn6499
func Fn6499(*base.Module,int32,int32)int32
//go:linkname Fn6501 github.com/mpyw/gophper-wasm/php/p217.Fn6501
func Fn6501(*base.Module,int32,int32)int32
//go:linkname Fn6502 github.com/mpyw/gophper-wasm/php/p198.Fn6502
func Fn6502(*base.Module,int32,int32,int32,int32)
//go:linkname Fn6569 github.com/mpyw/gophper-wasm/php/p180.Fn6569
func Fn6569(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn6673 github.com/mpyw/gophper-wasm/php/p134.Fn6673
func Fn6673(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn6884 github.com/mpyw/gophper-wasm/php/p211.Fn6884
func Fn6884(*base.Module,int32,int32)int32
//go:linkname Fn6956 github.com/mpyw/gophper-wasm/php/p246.Fn6956
func Fn6956(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn7000 github.com/mpyw/gophper-wasm/php/p273.Fn7000
func Fn7000(*base.Module,int32,int32,int32,int32)
//go:linkname Fn7596 github.com/mpyw/gophper-wasm/php/p28.Fn7596
func Fn7596(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn7834 github.com/mpyw/gophper-wasm/php/p270.Fn7834
func Fn7834(*base.Module,int32,int32,int32)
//go:linkname Fn9274 github.com/mpyw/gophper-wasm/php/p215.Fn9274
func Fn9274(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn9452 github.com/mpyw/gophper-wasm/php/p270.Fn9452
func Fn9452(*base.Module,int32,int32,int32)
//go:linkname Fn9457 github.com/mpyw/gophper-wasm/php/p261.Fn9457
func Fn9457(*base.Module)int32
//go:linkname Fn9459 github.com/mpyw/gophper-wasm/php/p268.Fn9459
func Fn9459(*base.Module,int32)
//go:linkname Fn9864 github.com/mpyw/gophper-wasm/php/p159.Fn9864
func Fn9864(*base.Module,int32,int32,int32)int32
//go:linkname Fn9880 github.com/mpyw/gophper-wasm/php/p243.Fn9880
func Fn9880(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn9928 github.com/mpyw/gophper-wasm/php/p223.Fn9928
func Fn9928(*base.Module,int32,int32,int32)
//go:linkname Fn9949 github.com/mpyw/gophper-wasm/php/p268.Fn9949
func Fn9949(*base.Module,int32,int32)int32
//go:linkname Fn10268 github.com/mpyw/gophper-wasm/php/p268.Fn10268
func Fn10268(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn10898 github.com/mpyw/gophper-wasm/php/p70.Fn10898
func Fn10898(*base.Module,int32,int32,int32,int32)
//go:linkname Fn11022 github.com/mpyw/gophper-wasm/php/p249.Fn11022
func Fn11022(*base.Module)int32
//go:linkname Fn11024 github.com/mpyw/gophper-wasm/php/p202.Fn11024
func Fn11024(*base.Module,int32,int32,int32)int32
//go:linkname Fn11115 github.com/mpyw/gophper-wasm/php/p150.Fn11115
func Fn11115(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11185 github.com/mpyw/gophper-wasm/php/p244.Fn11185
func Fn11185(*base.Module)
//go:linkname Fn11186 github.com/mpyw/gophper-wasm/php/p152.Fn11186
func Fn11186(*base.Module,int32)
//go:linkname Fn11188 github.com/mpyw/gophper-wasm/php/p253.Fn11188
func Fn11188(*base.Module,int32)
//go:linkname Fn11189 github.com/mpyw/gophper-wasm/php/p269.Fn11189
func Fn11189(*base.Module,int32,int32,int32,int32,int32,int32)
//go:linkname Fn11191 github.com/mpyw/gophper-wasm/php/p248.Fn11191
func Fn11191(*base.Module,int32,int32,int32,int32,int32,int32)
//go:linkname Fn11192 github.com/mpyw/gophper-wasm/php/p266.Fn11192
func Fn11192(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn11205 github.com/mpyw/gophper-wasm/php/p244.Fn11205
func Fn11205(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11207 github.com/mpyw/gophper-wasm/php/p153.Fn11207
func Fn11207(*base.Module,int32,int32)int32
//go:linkname Fn11234 github.com/mpyw/gophper-wasm/php/p248.Fn11234
func Fn11234(*base.Module,int32,int32)int32
//go:linkname Fn11235 github.com/mpyw/gophper-wasm/php/p266.Fn11235
func Fn11235(*base.Module,int32)int32
//go:linkname Fn11363 github.com/mpyw/gophper-wasm/php/p54.Fn11363
func Fn11363(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn11410 github.com/mpyw/gophper-wasm/php/p267.Fn11410
func Fn11410(*base.Module,int32,int32,int32)
//go:linkname Fn11413 github.com/mpyw/gophper-wasm/php/p147.Fn11413
func Fn11413(*base.Module,int32)int32
//go:linkname Fn11415 github.com/mpyw/gophper-wasm/php/p226.Fn11415
func Fn11415(*base.Module,int32)
//go:linkname Fn11437 github.com/mpyw/gophper-wasm/php/p249.Fn11437
func Fn11437(*base.Module)int32
//go:linkname Fn11438 github.com/mpyw/gophper-wasm/php/p249.Fn11438
func Fn11438(*base.Module)int32
//go:linkname Fn11440 github.com/mpyw/gophper-wasm/php/p249.Fn11440
func Fn11440(*base.Module)int32
//go:linkname Fn11442 github.com/mpyw/gophper-wasm/php/p248.Fn11442
func Fn11442(*base.Module)int32
//go:linkname Fn11447 github.com/mpyw/gophper-wasm/php/p248.Fn11447
func Fn11447(*base.Module)int32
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
//go:linkname Fn11474 github.com/mpyw/gophper-wasm/php/p269.Fn11474
func Fn11474(*base.Module,int32)int32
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
//go:linkname Fn11514 github.com/mpyw/gophper-wasm/php/p267.Fn11514
func Fn11514(*base.Module,int32,int32,int32,int32)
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
//go:linkname Fn11553 github.com/mpyw/gophper-wasm/php/p258.Fn11553
func Fn11553(*base.Module,int32,int32,int32,float64)
//go:linkname Fn11554 github.com/mpyw/gophper-wasm/php/p256.Fn11554
func Fn11554(*base.Module,int32,int32,int32,int32)
//go:linkname Fn11555 github.com/mpyw/gophper-wasm/php/p246.Fn11555
func Fn11555(*base.Module,int32,int32,int32,int32)
//go:linkname Fn11565 github.com/mpyw/gophper-wasm/php/p270.Fn11565
func Fn11565(*base.Module,int32,int64)
//go:linkname Fn11566 github.com/mpyw/gophper-wasm/php/p271.Fn11566
func Fn11566(*base.Module,int32)
//go:linkname Fn11567 github.com/mpyw/gophper-wasm/php/p270.Fn11567
func Fn11567(*base.Module,int32,int32)
//go:linkname Fn11572 github.com/mpyw/gophper-wasm/php/p261.Fn11572
func Fn11572(*base.Module,int32,int32,int32)
//go:linkname Fn11970 github.com/mpyw/gophper-wasm/php/p254.Fn11970
func Fn11970(*base.Module,int32,int32,int64)int32
//go:linkname Fn11991 github.com/mpyw/gophper-wasm/php/p263.Fn11991
func Fn11991(*base.Module,int32,int64,int32,int32)int32
//go:linkname Fn12084 github.com/mpyw/gophper-wasm/php/p272.Fn12084
func Fn12084(*base.Module,int32)
//go:linkname Fn12090 github.com/mpyw/gophper-wasm/php/p267.Fn12090
func Fn12090(*base.Module,int32,int32)
//go:linkname Fn12093 github.com/mpyw/gophper-wasm/php/p264.Fn12093
func Fn12093(*base.Module,int32,int32,int32,int32)
//go:linkname Fn12109 github.com/mpyw/gophper-wasm/php/p176.Fn12109
func Fn12109(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn12112 github.com/mpyw/gophper-wasm/php/p244.Fn12112
func Fn12112(*base.Module,int32,int32)int32
//go:linkname Fn12307 github.com/mpyw/gophper-wasm/php/p245.Fn12307
func Fn12307(*base.Module,int32,int32,int32,int32)
//go:linkname Fn12421 github.com/mpyw/gophper-wasm/php/p224.Fn12421
func Fn12421(*base.Module,int32,int32,int32,int32)
//go:linkname Fn12794 github.com/mpyw/gophper-wasm/php/p263.Fn12794
func Fn12794(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn12855 github.com/mpyw/gophper-wasm/php/p217.Fn12855
func Fn12855(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn12917 github.com/mpyw/gophper-wasm/php/p252.Fn12917
func Fn12917(*base.Module,int32,int32)int32
//go:linkname Fn13005 github.com/mpyw/gophper-wasm/php/p198.Fn13005
func Fn13005(*base.Module,int32,int32,int32)int32
//go:linkname Fn13006 github.com/mpyw/gophper-wasm/php/p266.Fn13006
func Fn13006(*base.Module,int32,int32,int32)
//go:linkname Fn13207 github.com/mpyw/gophper-wasm/php/p178.Fn13207
func Fn13207(*base.Module,int32)
//go:linkname Fn13227 github.com/mpyw/gophper-wasm/php/p91.Fn13227
func Fn13227(*base.Module,int32)int32
//go:linkname Fn13228 github.com/mpyw/gophper-wasm/php/p91.Fn13228
func Fn13228(*base.Module,int32)
//go:linkname Fn13251 github.com/mpyw/gophper-wasm/php/p214.Fn13251
func Fn13251(*base.Module,int32,int32,int32)int32
//go:linkname Fn13253 github.com/mpyw/gophper-wasm/php/p252.Fn13253
func Fn13253(*base.Module,int32,int32,int32,int32)
//go:linkname Fn13254 github.com/mpyw/gophper-wasm/php/p193.Fn13254
func Fn13254(*base.Module)int32
//go:linkname Fn13257 github.com/mpyw/gophper-wasm/php/p252.Fn13257
func Fn13257(*base.Module,int32)int32
//go:linkname Fn13279 github.com/mpyw/gophper-wasm/php/p55.Fn13279
func Fn13279(*base.Module,int32)int32
//go:linkname Fn13284 github.com/mpyw/gophper-wasm/php/p219.Fn13284
func Fn13284(*base.Module,int32,int32,int32)int32
//go:linkname Fn13285 github.com/mpyw/gophper-wasm/php/p242.Fn13285
func Fn13285(*base.Module,int32,int32,int32)int32
//go:linkname Fn13300 github.com/mpyw/gophper-wasm/php/p175.Fn13300
func Fn13300(*base.Module,int32,int64,int32)int32
//go:linkname Fn13301 github.com/mpyw/gophper-wasm/php/p166.Fn13301
func Fn13301(*base.Module,int32,int32)int32
//go:linkname Fn13302 github.com/mpyw/gophper-wasm/php/p181.Fn13302
func Fn13302(*base.Module,int32,int32)int32
//go:linkname Fn13313 github.com/mpyw/gophper-wasm/php/p143.Fn13313
func Fn13313(*base.Module,int32)
//go:linkname Fn13342 github.com/mpyw/gophper-wasm/php/p159.Fn13342
func Fn13342(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn13494 github.com/mpyw/gophper-wasm/php/p107.Fn13494
func Fn13494(*base.Module,int32)int32
//go:linkname Fn13497 github.com/mpyw/gophper-wasm/php/p266.Fn13497
func Fn13497(*base.Module,int32)int32
//go:linkname Fn13504 github.com/mpyw/gophper-wasm/php/p261.Fn13504
func Fn13504(*base.Module,int32,int32,int32)int32
//go:linkname Fn13506 github.com/mpyw/gophper-wasm/php/p232.Fn13506
func Fn13506(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn13516 github.com/mpyw/gophper-wasm/php/p262.Fn13516
func Fn13516(*base.Module,int32,int32)
//go:linkname Fn13518 github.com/mpyw/gophper-wasm/php/p261.Fn13518
func Fn13518(*base.Module,int32)
//go:linkname Fn13538 github.com/mpyw/gophper-wasm/php/p152.Fn13538
func Fn13538(*base.Module,int32)int32
//go:linkname Fn13567 github.com/mpyw/gophper-wasm/php/p174.Fn13567
func Fn13567(*base.Module,int32,int32,int32)int32
//go:linkname Fn13598 github.com/mpyw/gophper-wasm/php/p265.Fn13598
func Fn13598(*base.Module,int32,int32)
//go:linkname Fn13621 github.com/mpyw/gophper-wasm/php/p246.Fn13621
func Fn13621(*base.Module,int32,int32)
//go:linkname Fn13644 github.com/mpyw/gophper-wasm/php/p270.Fn13644
func Fn13644(*base.Module,int32)
//go:linkname Fn13649 github.com/mpyw/gophper-wasm/php/p178.Fn13649
func Fn13649(*base.Module,int32)int32
//go:linkname Fn13655 github.com/mpyw/gophper-wasm/php/p178.Fn13655
func Fn13655(*base.Module,int32)int32
//go:linkname Fn13668 github.com/mpyw/gophper-wasm/php/p246.Fn13668
func Fn13668(*base.Module,int32)int32
//go:linkname Fn13669 github.com/mpyw/gophper-wasm/php/p263.Fn13669
func Fn13669(*base.Module,int32)int32
//go:linkname Fn13691 github.com/mpyw/gophper-wasm/php/p248.Fn13691
func Fn13691(*base.Module,int32,int32)int32
//go:linkname Fn13743 github.com/mpyw/gophper-wasm/php/p249.Fn13743
func Fn13743(*base.Module,int32,int32,int32)int32
//go:linkname Fn13772 github.com/mpyw/gophper-wasm/php/p271.Fn13772
func Fn13772(*base.Module,int32)int64
//go:linkname Fn13802 github.com/mpyw/gophper-wasm/php/p269.Fn13802
func Fn13802(*base.Module,int32)
//go:linkname Fn13803 github.com/mpyw/gophper-wasm/php/p257.Fn13803
func Fn13803(*base.Module,int32)
//go:linkname Fn13852 github.com/mpyw/gophper-wasm/php/p67.Fn13852
func Fn13852(*base.Module,int32,int32,int32)int32
//go:linkname Fn13870 github.com/mpyw/gophper-wasm/php/p268.Fn13870
func Fn13870(*base.Module,int32,int32,int32)
//go:linkname Fn13876 github.com/mpyw/gophper-wasm/php/p249.Fn13876
func Fn13876(*base.Module,int32,int32,int32)
//go:linkname Fn13880 github.com/mpyw/gophper-wasm/php/p261.Fn13880
func Fn13880(*base.Module,int32,int32)
//go:linkname Fn14000 github.com/mpyw/gophper-wasm/php/p18.Fn14000
func Fn14000(*base.Module)int32
//go:linkname Fn14026 github.com/mpyw/gophper-wasm/php/p272.Fn14026
func Fn14026(*base.Module,int32,int32,int32)int32
//go:linkname Fn14042 github.com/mpyw/gophper-wasm/php/p200.Fn14042
func Fn14042(*base.Module,int32)int32
//go:linkname Fn14060 github.com/mpyw/gophper-wasm/php/p161.Fn14060
func Fn14060(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn14064 github.com/mpyw/gophper-wasm/php/p111.Fn14064
func Fn14064(*base.Module,int32,int32,int32)int32
//go:linkname Fn14097 github.com/mpyw/gophper-wasm/php/p134.Fn14097
func Fn14097(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn14117 github.com/mpyw/gophper-wasm/php/p150.Fn14117
func Fn14117(*base.Module)int32
//go:linkname Fn14149 github.com/mpyw/gophper-wasm/php/p271.Fn14149
func Fn14149(*base.Module,int32)
//go:linkname Fn14151 github.com/mpyw/gophper-wasm/php/p273.Fn14151
func Fn14151(*base.Module)
//go:linkname Fn14156 github.com/mpyw/gophper-wasm/php/p261.Fn14156
func Fn14156(*base.Module,int32,int32,int32)
//go:linkname Fn14157 github.com/mpyw/gophper-wasm/php/p261.Fn14157
func Fn14157(*base.Module,int32,int32,int32)
//go:linkname Fn14160 github.com/mpyw/gophper-wasm/php/p271.Fn14160
func Fn14160(*base.Module,int32)
//go:linkname Fn14177 github.com/mpyw/gophper-wasm/php/p266.Fn14177
func Fn14177(*base.Module,int32,int32,int32)
//go:linkname Fn14180 github.com/mpyw/gophper-wasm/php/p197.Fn14180
func Fn14180(*base.Module,int32,int32,int32)
//go:linkname Fn14181 github.com/mpyw/gophper-wasm/php/p195.Fn14181
func Fn14181(*base.Module,int32,int32,int32)
//go:linkname Fn14182 github.com/mpyw/gophper-wasm/php/p197.Fn14182
func Fn14182(*base.Module,int32,int32,int32)
//go:linkname Fn14191 github.com/mpyw/gophper-wasm/php/p119.Fn14191
func Fn14191(*base.Module,int32,int32,int32,int32)
//go:linkname Fn14437 github.com/mpyw/gophper-wasm/php/p261.Fn14437
func Fn14437(*base.Module,int32,int32)int32
//go:linkname Fn14611 github.com/mpyw/gophper-wasm/php/p271.Fn14611
func Fn14611(*base.Module,int32,int32,int32,int32)
//go:linkname Fn14713 github.com/mpyw/gophper-wasm/php/p271.Fn14713
func Fn14713(*base.Module,int32)int32
//go:linkname Fn14765 github.com/mpyw/gophper-wasm/php/p272.Fn14765
func Fn14765(*base.Module,int32)int32
//go:linkname Fn14966 github.com/mpyw/gophper-wasm/php/p259.Fn14966
func Fn14966(*base.Module,int32)
//go:linkname Fn15053 github.com/mpyw/gophper-wasm/php/p268.Fn15053
func Fn15053(*base.Module,int32)int32
//go:linkname Fn15118 github.com/mpyw/gophper-wasm/php/p261.Fn15118
func Fn15118(*base.Module,int32,int32)int32
//go:linkname Fn15147 github.com/mpyw/gophper-wasm/php/p200.Fn15147
func Fn15147(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn15158 github.com/mpyw/gophper-wasm/php/p268.Fn15158
func Fn15158(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn15163 github.com/mpyw/gophper-wasm/php/p201.Fn15163
func Fn15163(*base.Module,int32)int32
//go:linkname Fn15172 github.com/mpyw/gophper-wasm/php/p271.Fn15172
func Fn15172(*base.Module,int32,int32,int32)int32
//go:linkname Fn15275 github.com/mpyw/gophper-wasm/php/p269.Fn15275
func Fn15275(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn15287 github.com/mpyw/gophper-wasm/php/p234.Fn15287
func Fn15287(*base.Module,int32,int32)int32
//go:linkname Fn15359 github.com/mpyw/gophper-wasm/php/p98.Fn15359
func Fn15359(*base.Module,int32)
//go:linkname Fn15377 github.com/mpyw/gophper-wasm/php/p240.Fn15377
func Fn15377(*base.Module,int32,int32,int32)int32
//go:linkname Fn15387 github.com/mpyw/gophper-wasm/php/p248.Fn15387
func Fn15387(*base.Module,int32)int32
//go:linkname Fn15399 github.com/mpyw/gophper-wasm/php/p214.Fn15399
func Fn15399(*base.Module,int32,int32)int32
//go:linkname Fn15401 github.com/mpyw/gophper-wasm/php/p245.Fn15401
func Fn15401(*base.Module,int32)
//go:linkname Fn15408 github.com/mpyw/gophper-wasm/php/p251.Fn15408
func Fn15408(*base.Module,int32)int32
//go:linkname Fn15430 github.com/mpyw/gophper-wasm/php/p272.Fn15430
func Fn15430(*base.Module,int32,int32)int32
//go:linkname Fn16577 github.com/mpyw/gophper-wasm/php/p271.Fn16577
func Fn16577(*base.Module,int32,int32)int32
//go:linkname Fn16899 github.com/mpyw/gophper-wasm/php/p256.Fn16899
func Fn16899(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn17029 github.com/mpyw/gophper-wasm/php/p256.Fn17029
func Fn17029(*base.Module,int32,int32)int32
//go:linkname Fn17050 github.com/mpyw/gophper-wasm/php/p257.Fn17050
func Fn17050(*base.Module,int32)int32
//go:linkname Fn17052 github.com/mpyw/gophper-wasm/php/p267.Fn17052
func Fn17052(*base.Module,int32)
//go:linkname Fn17060 github.com/mpyw/gophper-wasm/php/p245.Fn17060
func Fn17060(*base.Module,int32,int32,int32)int32
//go:linkname Fn17063 github.com/mpyw/gophper-wasm/php/p213.Fn17063
func Fn17063(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn17064 github.com/mpyw/gophper-wasm/php/p212.Fn17064
func Fn17064(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn17069 github.com/mpyw/gophper-wasm/php/p272.Fn17069
func Fn17069(*base.Module,int32,int32)int32
//go:linkname Fn17071 github.com/mpyw/gophper-wasm/php/p272.Fn17071
func Fn17071(*base.Module,int32)
//go:linkname Fn17072 github.com/mpyw/gophper-wasm/php/p268.Fn17072
func Fn17072(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn17080 github.com/mpyw/gophper-wasm/php/p272.Fn17080
func Fn17080(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn17099 github.com/mpyw/gophper-wasm/php/p268.Fn17099
func Fn17099(*base.Module,int32)int32
//go:linkname Fn17197 github.com/mpyw/gophper-wasm/php/p247.Fn17197
func Fn17197(*base.Module,int32)int32
//go:linkname Fn17198 github.com/mpyw/gophper-wasm/php/p246.Fn17198
func Fn17198(*base.Module,int32)int32
//go:linkname Fn17205 github.com/mpyw/gophper-wasm/php/p233.Fn17205
func Fn17205(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn17307 github.com/mpyw/gophper-wasm/php/p263.Fn17307
func Fn17307(*base.Module,int32)
//go:linkname Fn17313 github.com/mpyw/gophper-wasm/php/p272.Fn17313
func Fn17313(*base.Module,int32,int32)int32
//go:linkname Fn17326 github.com/mpyw/gophper-wasm/php/p248.Fn17326
func Fn17326(*base.Module,int32,int32)int32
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
//go:linkname Fn17948 github.com/mpyw/gophper-wasm/php/p273.Fn17948
func Fn17948(*base.Module,int32)int32
//go:linkname Fn17981 github.com/mpyw/gophper-wasm/php/p266.Fn17981
func Fn17981(*base.Module,int32)
//go:linkname Fn17984 github.com/mpyw/gophper-wasm/php/p272.Fn17984
func Fn17984(*base.Module)int32
//go:linkname Fn17985 github.com/mpyw/gophper-wasm/php/p268.Fn17985
func Fn17985(*base.Module,int32)
//go:linkname Fn17989 github.com/mpyw/gophper-wasm/php/p271.Fn17989
func Fn17989(*base.Module,int32)int32
//go:linkname Fn18003 github.com/mpyw/gophper-wasm/php/p271.Fn18003
func Fn18003(*base.Module,int32,int32,int32)int32
//go:linkname Fn18028 github.com/mpyw/gophper-wasm/php/p266.Fn18028
func Fn18028(*base.Module,int32)
//go:linkname Fn18041 github.com/mpyw/gophper-wasm/php/p272.Fn18041
func Fn18041(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn18049 github.com/mpyw/gophper-wasm/php/p271.Fn18049
func Fn18049(*base.Module,int32,int32,int32)int32
//go:linkname Fn18073 github.com/mpyw/gophper-wasm/php/p247.Fn18073
func Fn18073(*base.Module,int32)int32
//go:linkname Fn18076 github.com/mpyw/gophper-wasm/php/p272.Fn18076
func Fn18076(*base.Module,int32)int32
//go:linkname Fn18081 github.com/mpyw/gophper-wasm/php/p270.Fn18081
func Fn18081(*base.Module,int32)int32
//go:linkname Fn18082 github.com/mpyw/gophper-wasm/php/p270.Fn18082
func Fn18082(*base.Module,int32)int32
//go:linkname Fn18146 github.com/mpyw/gophper-wasm/php/p239.Fn18146
func Fn18146(*base.Module,int32)int32
//go:linkname Fn18147 github.com/mpyw/gophper-wasm/php/p255.Fn18147
func Fn18147(*base.Module,int32)
//go:linkname Fn18386 github.com/mpyw/gophper-wasm/php/p227.Fn18386
func Fn18386(*base.Module,int32,int32,int32)int32
//go:linkname Fn18398 github.com/mpyw/gophper-wasm/php/p161.Fn18398
func Fn18398(*base.Module,int32)int32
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
//go:linkname Fn18413 github.com/mpyw/gophper-wasm/php/p272.Fn18413
func Fn18413(*base.Module,int32,int32)int32
//go:linkname Fn18442 github.com/mpyw/gophper-wasm/php/p269.Fn18442
func Fn18442(*base.Module,int32,int32,int32)int32
//go:linkname Fn18449 github.com/mpyw/gophper-wasm/php/p272.Fn18449
func Fn18449(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn18455 github.com/mpyw/gophper-wasm/php/p222.Fn18455
func Fn18455(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn18462 github.com/mpyw/gophper-wasm/php/p263.Fn18462
func Fn18462(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn18463 github.com/mpyw/gophper-wasm/php/p269.Fn18463
func Fn18463(*base.Module,int32,int32,int32)int32
//go:linkname Fn18464 github.com/mpyw/gophper-wasm/php/p213.Fn18464
func Fn18464(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn18588 github.com/mpyw/gophper-wasm/php/p270.Fn18588
func Fn18588(*base.Module,int32,int32)int32
//go:linkname Fn18602 github.com/mpyw/gophper-wasm/php/p262.Fn18602
func Fn18602(*base.Module,int32,int32,int32)int32
//go:linkname Fn18622 github.com/mpyw/gophper-wasm/php/p261.Fn18622
func Fn18622(*base.Module,int32)
//go:linkname Fn18625 github.com/mpyw/gophper-wasm/php/p272.Fn18625
func Fn18625(*base.Module,int32)int32
//go:linkname Fn18669 github.com/mpyw/gophper-wasm/php/p263.Fn18669
func Fn18669(*base.Module,int32,int32,int32,int32)
//go:linkname Fn18671 github.com/mpyw/gophper-wasm/php/p272.Fn18671
func Fn18671(*base.Module,int32,int32)
//go:linkname Fn18675 github.com/mpyw/gophper-wasm/php/p262.Fn18675
func Fn18675(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn18701 github.com/mpyw/gophper-wasm/php/p258.Fn18701
func Fn18701(*base.Module,int32)int32
//go:linkname Fn18706 github.com/mpyw/gophper-wasm/php/p234.Fn18706
func Fn18706(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn18707 github.com/mpyw/gophper-wasm/php/p233.Fn18707
func Fn18707(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn18708 github.com/mpyw/gophper-wasm/php/p241.Fn18708
func Fn18708(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn18721 github.com/mpyw/gophper-wasm/php/p74.Fn18721
func Fn18721(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn18778 github.com/mpyw/gophper-wasm/php/p272.Fn18778
func Fn18778(*base.Module,int32)int32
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
//go:linkname Fn18840 github.com/mpyw/gophper-wasm/php/p269.Fn18840
func Fn18840(*base.Module,int32,int32,int32)int32
//go:linkname Fn18841 github.com/mpyw/gophper-wasm/php/p261.Fn18841
func Fn18841(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn18856 github.com/mpyw/gophper-wasm/php/p243.Fn18856
func Fn18856(*base.Module,int32,int32,int32)int32
//go:linkname Fn18858 github.com/mpyw/gophper-wasm/php/p179.Fn18858
func Fn18858(*base.Module,int32,int32,int32)int32
//go:linkname Fn18895 github.com/mpyw/gophper-wasm/php/p193.Fn18895
func Fn18895(*base.Module,int32,int32)int32
//go:linkname Fn18897 github.com/mpyw/gophper-wasm/php/p218.Fn18897
func Fn18897(*base.Module,int32,int32)int32
//go:linkname Fn18900 github.com/mpyw/gophper-wasm/php/p190.Fn18900
func Fn18900(*base.Module,int32,int32)int32
//go:linkname Fn18902 github.com/mpyw/gophper-wasm/php/p211.Fn18902
func Fn18902(*base.Module,int32,int32)int32
//go:linkname Fn18905 github.com/mpyw/gophper-wasm/php/p247.Fn18905
func Fn18905(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn18906 github.com/mpyw/gophper-wasm/php/p201.Fn18906
func Fn18906(*base.Module,int32,int32)int32
//go:linkname Fn19055 github.com/mpyw/gophper-wasm/php/p238.Fn19055
func Fn19055(*base.Module,int32)int32
//go:linkname Fn19065 github.com/mpyw/gophper-wasm/php/p239.Fn19065
func Fn19065(*base.Module,int32)int32
//go:linkname Fn19340 github.com/mpyw/gophper-wasm/php/p272.Fn19340
func Fn19340(*base.Module,int32,int32)int32
//go:linkname Fn19436 github.com/mpyw/gophper-wasm/php/p264.Fn19436
func Fn19436(*base.Module,int32)int32
//go:linkname Fn19438 github.com/mpyw/gophper-wasm/php/p271.Fn19438
func Fn19438(*base.Module,int32)int32
//go:linkname Fn19448 github.com/mpyw/gophper-wasm/php/p74.Fn19448
func Fn19448(*base.Module,int32,int32)int32
//go:linkname Fn19451 github.com/mpyw/gophper-wasm/php/p255.Fn19451
func Fn19451(*base.Module,int32,int32)
//go:linkname Fn19452 github.com/mpyw/gophper-wasm/php/p272.Fn19452
func Fn19452(*base.Module,int32)int32
//go:linkname Fn19453 github.com/mpyw/gophper-wasm/php/p270.Fn19453
func Fn19453(*base.Module,int32,int32)int32
//go:linkname Fn19549 github.com/mpyw/gophper-wasm/php/p273.Fn19549
func Fn19549(*base.Module,int32)
//go:linkname Fn19864 github.com/mpyw/gophper-wasm/php/p155.Fn19864
func Fn19864(*base.Module,int32,int32,int32)int32
//go:linkname Fn19948 github.com/mpyw/gophper-wasm/php/p263.Fn19948
func Fn19948(*base.Module,int32,int32,int32)int32
//go:linkname Fn20067 github.com/mpyw/gophper-wasm/php/p272.Fn20067
func Fn20067(*base.Module,int32)
//go:linkname Fn20070 github.com/mpyw/gophper-wasm/php/p264.Fn20070
func Fn20070(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn20071 github.com/mpyw/gophper-wasm/php/p272.Fn20071
func Fn20071(*base.Module,int32,int32)
//go:linkname Fn20074 github.com/mpyw/gophper-wasm/php/p269.Fn20074
func Fn20074(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn20646 github.com/mpyw/gophper-wasm/php/p208.Fn20646
func Fn20646(*base.Module,int32,int32,int32)int32
//go:linkname Fn20669 github.com/mpyw/gophper-wasm/php/p257.Fn20669
func Fn20669(*base.Module,int32,int32,int32)int32
//go:linkname Fn20671 github.com/mpyw/gophper-wasm/php/p270.Fn20671
func Fn20671(*base.Module,int32)
//go:linkname Fn20906 github.com/mpyw/gophper-wasm/php/p219.Fn20906
func Fn20906(*base.Module,int32,int32,int32)int32
//go:linkname Fn20907 github.com/mpyw/gophper-wasm/php/p268.Fn20907
func Fn20907(*base.Module,int32)
//go:linkname Fn20912 github.com/mpyw/gophper-wasm/php/p240.Fn20912
func Fn20912(*base.Module,int32,int32,int32)int32
//go:linkname Fn22142 github.com/mpyw/gophper-wasm/php/p199.Fn22142
func Fn22142(*base.Module,int32,int32)int32
//go:linkname Fn22143 github.com/mpyw/gophper-wasm/php/p270.Fn22143
func Fn22143(*base.Module,int32)int32
//go:linkname Fn22183 github.com/mpyw/gophper-wasm/php/p242.Fn22183
func Fn22183(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn22847 github.com/mpyw/gophper-wasm/php/p25.Fn22847
func Fn22847(*base.Module,int32,int32,int32)
//go:linkname Fn22861 github.com/mpyw/gophper-wasm/php/p217.Fn22861
func Fn22861(*base.Module,int32,int64)int32
//go:linkname Fn22906 github.com/mpyw/gophper-wasm/php/p230.Fn22906
func Fn22906(*base.Module,int32)
//go:linkname Fn22908 github.com/mpyw/gophper-wasm/php/p272.Fn22908
func Fn22908(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn22913 github.com/mpyw/gophper-wasm/php/p25.Fn22913
func Fn22913(*base.Module,int32,int32,int32)
//go:linkname Fn22924 github.com/mpyw/gophper-wasm/php/p222.Fn22924
func Fn22924(*base.Module,int32)int32
//go:linkname Fn22935 github.com/mpyw/gophper-wasm/php/p210.Fn22935
func Fn22935(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn23012 github.com/mpyw/gophper-wasm/php/p256.Fn23012
func Fn23012(*base.Module,int32,int32)int32
//go:linkname Fn23053 github.com/mpyw/gophper-wasm/php/p74.Fn23053
func Fn23053(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn23189 github.com/mpyw/gophper-wasm/php/p206.Fn23189
func Fn23189(*base.Module,int32,int32,int32)int32
//go:linkname Fn23220 github.com/mpyw/gophper-wasm/php/p203.Fn23220
func Fn23220(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn23221 github.com/mpyw/gophper-wasm/php/p195.Fn23221
func Fn23221(*base.Module,int32)int32
//go:linkname Fn23222 github.com/mpyw/gophper-wasm/php/p250.Fn23222
func Fn23222(*base.Module,int32,int32,int32,int32)
//go:linkname Fn23462 github.com/mpyw/gophper-wasm/php/p132.Fn23462
func Fn23462(*base.Module,int32,int32)int32
//go:linkname Fn23572 github.com/mpyw/gophper-wasm/php/p232.Fn23572
func Fn23572(*base.Module,int32)int32
//go:linkname Fn23733 github.com/mpyw/gophper-wasm/php/p243.Fn23733
func Fn23733(*base.Module,int32,int32,int32,int32)
//go:linkname Fn24021 github.com/mpyw/gophper-wasm/php/p229.Fn24021
func Fn24021(*base.Module,int32,int32)int32
//go:linkname Fn24365 github.com/mpyw/gophper-wasm/php/p250.Fn24365
func Fn24365(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn24486 github.com/mpyw/gophper-wasm/php/p257.Fn24486
func Fn24486(*base.Module,int32,int32,int32)
//go:linkname Fn24489 github.com/mpyw/gophper-wasm/php/p265.Fn24489
func Fn24489(*base.Module,int32,int32,int32)
//go:linkname Fn24501 github.com/mpyw/gophper-wasm/php/p261.Fn24501
func Fn24501(*base.Module,int32,int32,int32)
//go:linkname Fn24524 github.com/mpyw/gophper-wasm/php/p272.Fn24524
func Fn24524(*base.Module,int32,int32)int32
//go:linkname Fn24527 github.com/mpyw/gophper-wasm/php/p213.Fn24527
func Fn24527(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn24581 github.com/mpyw/gophper-wasm/php/p254.Fn24581
func Fn24581(*base.Module,int32,int32,int32)int32
//go:linkname Fn24663 github.com/mpyw/gophper-wasm/php/p201.Fn24663
func Fn24663(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn24828 github.com/mpyw/gophper-wasm/php/p262.Fn24828
func Fn24828(*base.Module,int32,int32,int32)int32
//go:linkname Fn25192 github.com/mpyw/gophper-wasm/php/p272.Fn25192
func Fn25192(*base.Module,int32,int32)int32
//go:linkname Fn25310 github.com/mpyw/gophper-wasm/php/p271.Fn25310
func Fn25310(*base.Module,int32,int32)int32
//go:linkname Fn25366 github.com/mpyw/gophper-wasm/php/p240.Fn25366
func Fn25366(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn25378 github.com/mpyw/gophper-wasm/php/p141.Fn25378
func Fn25378(*base.Module,int32,int32,int32)int32
//go:linkname Fn25384 github.com/mpyw/gophper-wasm/php/p249.Fn25384
func Fn25384(*base.Module,int32,int32,int32)
//go:linkname Fn25394 github.com/mpyw/gophper-wasm/php/p232.Fn25394
func Fn25394(*base.Module,int32,int32,int32)int32
//go:linkname Fn25405 github.com/mpyw/gophper-wasm/php/p267.Fn25405
func Fn25405(*base.Module,int32,int32)int32
//go:linkname Fn25406 github.com/mpyw/gophper-wasm/php/p269.Fn25406
func Fn25406(*base.Module,int32,int32)
//go:linkname Fn25408 github.com/mpyw/gophper-wasm/php/p249.Fn25408
func Fn25408(*base.Module,int32,int32,int32)int32
//go:linkname Fn25725 github.com/mpyw/gophper-wasm/php/p271.Fn25725
func Fn25725(*base.Module,int32,int32)int32
//go:linkname Fn25733 github.com/mpyw/gophper-wasm/php/p23.Fn25733
func Fn25733(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn25763 github.com/mpyw/gophper-wasm/php/p23.Fn25763
func Fn25763(*base.Module,int32)int32
//go:linkname Fn25955 github.com/mpyw/gophper-wasm/php/p272.Fn25955
func Fn25955(*base.Module,int32)
//go:linkname Fn26114 github.com/mpyw/gophper-wasm/php/p272.Fn26114
func Fn26114(*base.Module,int32)
//go:linkname Fn27012 github.com/mpyw/gophper-wasm/php/p272.Fn27012
func Fn27012(*base.Module,int32)
//go:linkname Fn27018 github.com/mpyw/gophper-wasm/php/p218.Fn27018
func Fn27018(*base.Module,int32)
//go:linkname Fn27022 github.com/mpyw/gophper-wasm/php/p270.Fn27022
func Fn27022(*base.Module,int32)
//go:linkname Fn27023 github.com/mpyw/gophper-wasm/php/p141.Fn27023
func Fn27023(*base.Module,int32)
//go:linkname Fn27024 github.com/mpyw/gophper-wasm/php/p272.Fn27024
func Fn27024(*base.Module,int32)
//go:linkname Fn27026 github.com/mpyw/gophper-wasm/php/p249.Fn27026
func Fn27026(*base.Module,int32)
//go:linkname Fn27231 github.com/mpyw/gophper-wasm/php/p271.Fn27231
func Fn27231(*base.Module,int32,int32)
//go:linkname Fn27446 github.com/mpyw/gophper-wasm/php/p264.Fn27446
func Fn27446(*base.Module,int32)
//go:linkname Fn27475 github.com/mpyw/gophper-wasm/php/p262.Fn27475
func Fn27475(*base.Module,int32,int32)
//go:linkname Fn29051 github.com/mpyw/gophper-wasm/php/p165.Fn29051
func Fn29051(*base.Module,int32)
//go:linkname Fn29270 github.com/mpyw/gophper-wasm/php/p238.Fn29270
func Fn29270(*base.Module,int32,int32)int32
//go:linkname Fn31508 github.com/mpyw/gophper-wasm/php/p166.Fn31508
func Fn31508(*base.Module,int32,int32,int32)int32
//go:linkname Fn31613 github.com/mpyw/gophper-wasm/php/p135.Fn31613
func Fn31613(*base.Module,int32,int32,int32)int32
//go:linkname Fn31849 github.com/mpyw/gophper-wasm/php/p258.Fn31849
func Fn31849(*base.Module,int32,int32)int32
//go:linkname Fn32076 github.com/mpyw/gophper-wasm/php/p182.Fn32076
func Fn32076(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn32291 github.com/mpyw/gophper-wasm/php/p236.Fn32291
func Fn32291(*base.Module,int32,int32,int32)
//go:linkname Fn32292 github.com/mpyw/gophper-wasm/php/p255.Fn32292
func Fn32292(*base.Module,int32,int32)
//go:linkname Fn32298 github.com/mpyw/gophper-wasm/php/p168.Fn32298
func Fn32298(*base.Module,int32)int32
//go:linkname Fn33290 github.com/mpyw/gophper-wasm/php/p238.Fn33290
func Fn33290(*base.Module,int32,int64,int32,int32,int32)
//go:linkname Fn33293 github.com/mpyw/gophper-wasm/php/p248.Fn33293
func Fn33293(*base.Module,int32,float64,int32,int32,int32)
//go:linkname Fn33742 github.com/mpyw/gophper-wasm/php/p272.Fn33742
func Fn33742(*base.Module,int32)
//go:linkname Fn34278 github.com/mpyw/gophper-wasm/php/p208.Fn34278
func Fn34278(*base.Module,int32)int32
//go:linkname Fn34279 github.com/mpyw/gophper-wasm/php/p22.Fn34279
func Fn34279(*base.Module,int32,int32)int32
//go:linkname Fn34280 github.com/mpyw/gophper-wasm/php/p266.Fn34280
func Fn34280(*base.Module,int32)
//go:linkname Fn34544 github.com/mpyw/gophper-wasm/php/p249.Fn34544
func Fn34544(*base.Module,int32,int32,int32)int32
//go:linkname Fn35056 github.com/mpyw/gophper-wasm/php/p263.Fn35056
func Fn35056(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn35356 github.com/mpyw/gophper-wasm/php/p174.Fn35356
func Fn35356(*base.Module,int32,int32)int32
//go:linkname Fn35406 github.com/mpyw/gophper-wasm/php/p161.Fn35406
func Fn35406(*base.Module,int32,int32,int32)
//go:linkname Fn35414 github.com/mpyw/gophper-wasm/php/p241.Fn35414
func Fn35414(*base.Module,int32)int32
//go:linkname Fn35435 github.com/mpyw/gophper-wasm/php/p220.Fn35435
func Fn35435(*base.Module,int32,int32)
//go:linkname Fn35502 github.com/mpyw/gophper-wasm/php/p167.Fn35502
func Fn35502(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn35503 github.com/mpyw/gophper-wasm/php/p267.Fn35503
func Fn35503(*base.Module,int32)
//go:linkname Fn35514 github.com/mpyw/gophper-wasm/php/p271.Fn35514
func Fn35514(*base.Module,int32,int32)int32
//go:linkname Fn35521 github.com/mpyw/gophper-wasm/php/p267.Fn35521
func Fn35521(*base.Module,int32)int32
//go:linkname Fn35529 github.com/mpyw/gophper-wasm/php/p252.Fn35529
func Fn35529(*base.Module,int32,int32)int32
//go:linkname Fn35560 github.com/mpyw/gophper-wasm/php/p264.Fn35560
func Fn35560(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn35561 github.com/mpyw/gophper-wasm/php/p261.Fn35561
func Fn35561(*base.Module,int32,int32)
//go:linkname Fn35764 github.com/mpyw/gophper-wasm/php/p155.Fn35764
func Fn35764(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn35766 github.com/mpyw/gophper-wasm/php/p271.Fn35766
func Fn35766(*base.Module,int32)int32
//go:linkname Fn35782 github.com/mpyw/gophper-wasm/php/p266.Fn35782
func Fn35782(*base.Module,int32,int32)int32
//go:linkname Fn35887 github.com/mpyw/gophper-wasm/php/p245.Fn35887
func Fn35887(*base.Module,int32,int32)int32
//go:linkname Fn35917 github.com/mpyw/gophper-wasm/php/p213.Fn35917
func Fn35917(*base.Module,int32,int32,int32)int32
//go:linkname Fn35957 github.com/mpyw/gophper-wasm/php/p261.Fn35957
func Fn35957(*base.Module,int32,int32)int32
//go:linkname Fn35964 github.com/mpyw/gophper-wasm/php/p271.Fn35964
func Fn35964(*base.Module,int32)int32
//go:linkname Fn36001 github.com/mpyw/gophper-wasm/php/p249.Fn36001
func Fn36001(*base.Module,int32,int32,int32)
//go:linkname Fn36067 github.com/mpyw/gophper-wasm/php/p95.Fn36067
func Fn36067(*base.Module,int32,int32,int32)int32
//go:linkname Fn36070 github.com/mpyw/gophper-wasm/php/p263.Fn36070
func Fn36070(*base.Module,int32,int32)
//go:linkname Fn36625 github.com/mpyw/gophper-wasm/php/p228.Fn36625
func Fn36625(*base.Module,int32,int32)int32
//go:linkname Fn36628 github.com/mpyw/gophper-wasm/php/p245.Fn36628
func Fn36628(*base.Module,int32)
//go:linkname Fn36704 github.com/mpyw/gophper-wasm/php/p246.Fn36704
func Fn36704(*base.Module,int32,int32,int32)int32
//go:linkname Fn36922 github.com/mpyw/gophper-wasm/php/p35.Fn36922
func Fn36922(*base.Module,int32)
//go:linkname Fn36925 github.com/mpyw/gophper-wasm/php/p60.Fn36925
func Fn36925(*base.Module,int32)
//go:linkname Fn37100 github.com/mpyw/gophper-wasm/php/p207.Fn37100
func Fn37100(*base.Module,int32,int32,int32)
//go:linkname Fn37191 github.com/mpyw/gophper-wasm/php/p63.Fn37191
func Fn37191(*base.Module,int32,int32,int32,int32)
//go:linkname Fn37242 github.com/mpyw/gophper-wasm/php/p185.Fn37242
func Fn37242(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn37243 github.com/mpyw/gophper-wasm/php/p63.Fn37243
func Fn37243(*base.Module,int32,int32,int32,int32)
//go:linkname Fn37246 github.com/mpyw/gophper-wasm/php/p196.Fn37246
func Fn37246(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn37249 github.com/mpyw/gophper-wasm/php/p242.Fn37249
func Fn37249(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn37250 github.com/mpyw/gophper-wasm/php/p243.Fn37250
func Fn37250(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn37425 github.com/mpyw/gophper-wasm/php/p265.Fn37425
func Fn37425(*base.Module,int32,int32,int64)int64
//go:linkname Fn37510 github.com/mpyw/gophper-wasm/php/p181.Fn37510
func Fn37510(*base.Module,int32,int64,int32,int32)int32
//go:linkname Fn37732 github.com/mpyw/gophper-wasm/php/p264.Fn37732
func Fn37732(*base.Module,int32)int32
//go:linkname Fn37733 github.com/mpyw/gophper-wasm/php/p12.Fn37733
func Fn37733(*base.Module,int32,int32)int32
//go:linkname Fn37745 github.com/mpyw/gophper-wasm/php/p272.Fn37745
func Fn37745(*base.Module,int32,int64,int32)int32
//go:linkname Fn37759 github.com/mpyw/gophper-wasm/php/p215.Fn37759
func Fn37759(*base.Module,int32,int32,int32)int32
//go:linkname Fn37767 github.com/mpyw/gophper-wasm/php/p265.Fn37767
func Fn37767(*base.Module,int32)int32
//go:linkname Fn37810 github.com/mpyw/gophper-wasm/php/p255.Fn37810
func Fn37810(*base.Module,int32,int32)int32
//go:linkname Fn37813 github.com/mpyw/gophper-wasm/php/p202.Fn37813
func Fn37813(*base.Module,int64,int32)int32
//go:linkname Fn37816 github.com/mpyw/gophper-wasm/php/p269.Fn37816
func Fn37816(*base.Module,int32,int32,int32,int32)
//go:linkname Fn37838 github.com/mpyw/gophper-wasm/php/p272.Fn37838
func Fn37838(*base.Module,int32)int32
//go:linkname Fn37851 github.com/mpyw/gophper-wasm/php/p184.Fn37851
func Fn37851(*base.Module,int32,int32)int32
//go:linkname Fn37939 github.com/mpyw/gophper-wasm/php/p187.Fn37939
func Fn37939(*base.Module,int32,int32,int32)int32
//go:linkname Fn37964 github.com/mpyw/gophper-wasm/php/p261.Fn37964
func Fn37964(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn37967 github.com/mpyw/gophper-wasm/php/p273.Fn37967
func Fn37967(*base.Module,int32)float64
//go:linkname Fn37972 github.com/mpyw/gophper-wasm/php/p173.Fn37972
func Fn37972(*base.Module,int32,int32,int32,int32)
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
//go:linkname Fn37997 github.com/mpyw/gophper-wasm/php/p172.Fn37997
func Fn37997(*base.Module,int32)int32
//go:linkname Fn38022 github.com/mpyw/gophper-wasm/php/p67.Fn38022
func Fn38022(*base.Module,int32)int32
//go:linkname Fn38023 github.com/mpyw/gophper-wasm/php/p130.Fn38023
func Fn38023(*base.Module,int32)
//go:linkname Fn38025 github.com/mpyw/gophper-wasm/php/p155.Fn38025
func Fn38025(*base.Module,int32,int32)int32
