//go:build !arm64 && !amd64

package p214
import(base"github.com/mpyw/gophper-wasm/php/base"
_"unsafe"
)
//go:linkname Fn337 github.com/mpyw/gophper-wasm/php/p1.Fn337
func Fn337(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn369 github.com/mpyw/gophper-wasm/php/p271.Fn369
func Fn369(*base.Module,int32)
//go:linkname Fn374 github.com/mpyw/gophper-wasm/php/p271.Fn374
func Fn374(*base.Module,int32)int32
//go:linkname Fn378 github.com/mpyw/gophper-wasm/php/p258.Fn378
func Fn378(*base.Module,int32)
//go:linkname Fn442 github.com/mpyw/gophper-wasm/php/p266.Fn442
func Fn442(*base.Module,int32)int32
//go:linkname Fn443 github.com/mpyw/gophper-wasm/php/p251.Fn443
func Fn443(*base.Module,int32,int32,int32)
//go:linkname Fn445 github.com/mpyw/gophper-wasm/php/p265.Fn445
func Fn445(*base.Module,int32,int32)
//go:linkname Fn713 github.com/mpyw/gophper-wasm/php/p218.Fn713
func Fn713(*base.Module,int32,int32,int32,int32,int32,int32,int32,int64)int32
//go:linkname Fn1136 github.com/mpyw/gophper-wasm/php/p201.Fn1136
func Fn1136(*base.Module,int32,int32)
//go:linkname Fn1191 github.com/mpyw/gophper-wasm/php/p236.Fn1191
func Fn1191(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn1589 github.com/mpyw/gophper-wasm/php/p232.Fn1589
func Fn1589(*base.Module,int32,int32)int32
//go:linkname Fn1845 github.com/mpyw/gophper-wasm/php/p255.Fn1845
func Fn1845(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn1920 github.com/mpyw/gophper-wasm/php/p265.Fn1920
func Fn1920(*base.Module,int32,int32,int32)
//go:linkname Fn1954 github.com/mpyw/gophper-wasm/php/p234.Fn1954
func Fn1954(*base.Module,int32,int32,int32)int32
//go:linkname Fn1958 github.com/mpyw/gophper-wasm/php/p271.Fn1958
func Fn1958(*base.Module)int32
//go:linkname Fn1972 github.com/mpyw/gophper-wasm/php/p272.Fn1972
func Fn1972(*base.Module,int32)
//go:linkname Fn2332 github.com/mpyw/gophper-wasm/php/p189.Fn2332
func Fn2332(*base.Module,int32,int64,int32,int64,int32)
//go:linkname Fn2648 github.com/mpyw/gophper-wasm/php/p270.Fn2648
func Fn2648(*base.Module,int32)int32
//go:linkname Fn2650 github.com/mpyw/gophper-wasm/php/p267.Fn2650
func Fn2650(*base.Module,int32,int32)int32
//go:linkname Fn2652 github.com/mpyw/gophper-wasm/php/p262.Fn2652
func Fn2652(*base.Module,int32,int32)int32
//go:linkname Fn2686 github.com/mpyw/gophper-wasm/php/p268.Fn2686
func Fn2686(*base.Module,int32,int32)int32
//go:linkname Fn2789 github.com/mpyw/gophper-wasm/php/p220.Fn2789
func Fn2789(*base.Module,int32,int32,int64,int32)int32
//go:linkname Fn3097 github.com/mpyw/gophper-wasm/php/p231.Fn3097
func Fn3097(*base.Module,int32,int32)
//go:linkname Fn3761 github.com/mpyw/gophper-wasm/php/p226.Fn3761
func Fn3761(*base.Module,int32)int32
//go:linkname Fn3779 github.com/mpyw/gophper-wasm/php/p192.Fn3779
func Fn3779(*base.Module,int32,int32)int32
//go:linkname Fn4414 github.com/mpyw/gophper-wasm/php/p226.Fn4414
func Fn4414(*base.Module,int32,int32)int32
//go:linkname Fn4884 github.com/mpyw/gophper-wasm/php/p98.Fn4884
func Fn4884(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn4899 github.com/mpyw/gophper-wasm/php/p249.Fn4899
func Fn4899(*base.Module,int32,int32)
//go:linkname Fn5827 github.com/mpyw/gophper-wasm/php/p258.Fn5827
func Fn5827(*base.Module,int32)
//go:linkname Fn5833 github.com/mpyw/gophper-wasm/php/p273.Fn5833
func Fn5833(*base.Module,int32,int32)int32
//go:linkname Fn5885 github.com/mpyw/gophper-wasm/php/p203.Fn5885
func Fn5885(*base.Module,int32)int32
//go:linkname Fn5886 github.com/mpyw/gophper-wasm/php/p216.Fn5886
func Fn5886(*base.Module,int32,int32)int32
//go:linkname Fn5888 github.com/mpyw/gophper-wasm/php/p231.Fn5888
func Fn5888(*base.Module,int32,int32,int32)int32
//go:linkname Fn5895 github.com/mpyw/gophper-wasm/php/p192.Fn5895
func Fn5895(*base.Module,int32)int32
//go:linkname Fn5897 github.com/mpyw/gophper-wasm/php/p133.Fn5897
func Fn5897(*base.Module,int32,int32,int32)int32
//go:linkname Fn7365 github.com/mpyw/gophper-wasm/php/p263.Fn7365
func Fn7365(*base.Module,int32)
//go:linkname Fn7367 github.com/mpyw/gophper-wasm/php/p257.Fn7367
func Fn7367(*base.Module,int32,int32)
//go:linkname Fn7534 github.com/mpyw/gophper-wasm/php/p172.Fn7534
func Fn7534(*base.Module,int32,int32)int32
//go:linkname Fn7537 github.com/mpyw/gophper-wasm/php/p223.Fn7537
func Fn7537(*base.Module,int32,int32,int32,int32)
//go:linkname Fn8376 github.com/mpyw/gophper-wasm/php/p244.Fn8376
func Fn8376(*base.Module,int32)
//go:linkname Fn8685 github.com/mpyw/gophper-wasm/php/p221.Fn8685
func Fn8685(*base.Module,int32,int32)int32
//go:linkname Fn8856 github.com/mpyw/gophper-wasm/php/p215.Fn8856
func Fn8856(*base.Module,int32,int32,int32)
//go:linkname Fn9432 github.com/mpyw/gophper-wasm/php/p254.Fn9432
func Fn9432(*base.Module)int32
//go:linkname Fn9433 github.com/mpyw/gophper-wasm/php/p170.Fn9433
func Fn9433(*base.Module,int32)
//go:linkname Fn9438 github.com/mpyw/gophper-wasm/php/p245.Fn9438
func Fn9438(*base.Module,int32,int32)
//go:linkname Fn9439 github.com/mpyw/gophper-wasm/php/p255.Fn9439
func Fn9439(*base.Module,int32)int32
//go:linkname Fn9440 github.com/mpyw/gophper-wasm/php/p253.Fn9440
func Fn9440(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn9861 github.com/mpyw/gophper-wasm/php/p173.Fn9861
func Fn9861(*base.Module,int32,int32)int32
//go:linkname Fn9870 github.com/mpyw/gophper-wasm/php/p200.Fn9870
func Fn9870(*base.Module,int32,int32,int32,int32)
//go:linkname Fn9890 github.com/mpyw/gophper-wasm/php/p261.Fn9890
func Fn9890(*base.Module,int32,int32,int32)
//go:linkname Fn9927 github.com/mpyw/gophper-wasm/php/p158.Fn9927
func Fn9927(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn9941 github.com/mpyw/gophper-wasm/php/p251.Fn9941
func Fn9941(*base.Module,int32,int32,int32)
//go:linkname Fn9949 github.com/mpyw/gophper-wasm/php/p268.Fn9949
func Fn9949(*base.Module,int32,int32)int32
//go:linkname Fn9951 github.com/mpyw/gophper-wasm/php/p271.Fn9951
func Fn9951(*base.Module)int32
//go:linkname Fn9952 github.com/mpyw/gophper-wasm/php/p266.Fn9952
func Fn9952(*base.Module,int32,int32)int32
//go:linkname Fn9984 github.com/mpyw/gophper-wasm/php/p77.Fn9984
func Fn9984(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn9997 github.com/mpyw/gophper-wasm/php/p257.Fn9997
func Fn9997(*base.Module,int32)
//go:linkname Fn9998 github.com/mpyw/gophper-wasm/php/p266.Fn9998
func Fn9998(*base.Module,int32)
//go:linkname Fn10000 github.com/mpyw/gophper-wasm/php/p255.Fn10000
func Fn10000(*base.Module,int32,int32)int32
//go:linkname Fn10001 github.com/mpyw/gophper-wasm/php/p83.Fn10001
func Fn10001(*base.Module,int32,int32)int32
//go:linkname Fn10053 github.com/mpyw/gophper-wasm/php/p260.Fn10053
func Fn10053(*base.Module,int32,int32)int32
//go:linkname Fn10068 github.com/mpyw/gophper-wasm/php/p200.Fn10068
func Fn10068(*base.Module,int32,int32)
//go:linkname Fn10881 github.com/mpyw/gophper-wasm/php/p273.Fn10881
func Fn10881(*base.Module,int32)int32
//go:linkname Fn10898 github.com/mpyw/gophper-wasm/php/p70.Fn10898
func Fn10898(*base.Module,int32,int32,int32,int32)
//go:linkname Fn10962 github.com/mpyw/gophper-wasm/php/p265.Fn10962
func Fn10962(*base.Module,int32,int32)int32
//go:linkname Fn11088 github.com/mpyw/gophper-wasm/php/p270.Fn11088
func Fn11088(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11160 github.com/mpyw/gophper-wasm/php/p235.Fn11160
func Fn11160(*base.Module,int32)int32
//go:linkname Fn11185 github.com/mpyw/gophper-wasm/php/p244.Fn11185
func Fn11185(*base.Module)
//go:linkname Fn11186 github.com/mpyw/gophper-wasm/php/p152.Fn11186
func Fn11186(*base.Module,int32)
//go:linkname Fn11188 github.com/mpyw/gophper-wasm/php/p253.Fn11188
func Fn11188(*base.Module,int32)
//go:linkname Fn11207 github.com/mpyw/gophper-wasm/php/p153.Fn11207
func Fn11207(*base.Module,int32,int32)int32
//go:linkname Fn11210 github.com/mpyw/gophper-wasm/php/p270.Fn11210
func Fn11210(*base.Module,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn11213 github.com/mpyw/gophper-wasm/php/p259.Fn11213
func Fn11213(*base.Module,int32)int32
//go:linkname Fn11214 github.com/mpyw/gophper-wasm/php/p252.Fn11214
func Fn11214(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11230 github.com/mpyw/gophper-wasm/php/p186.Fn11230
func Fn11230(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11236 github.com/mpyw/gophper-wasm/php/p173.Fn11236
func Fn11236(*base.Module,int32,int32,int32)int32
//go:linkname Fn11243 github.com/mpyw/gophper-wasm/php/p269.Fn11243
func Fn11243(*base.Module)int32
//go:linkname Fn11391 github.com/mpyw/gophper-wasm/php/p264.Fn11391
func Fn11391(*base.Module,int32,int32,int32)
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
//go:linkname Fn11438 github.com/mpyw/gophper-wasm/php/p249.Fn11438
func Fn11438(*base.Module)int32
//go:linkname Fn11440 github.com/mpyw/gophper-wasm/php/p249.Fn11440
func Fn11440(*base.Module)int32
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
//go:linkname Fn11474 github.com/mpyw/gophper-wasm/php/p269.Fn11474
func Fn11474(*base.Module,int32)int32
//go:linkname Fn11475 github.com/mpyw/gophper-wasm/php/p253.Fn11475
func Fn11475(*base.Module,int32,int32)int32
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
//go:linkname Fn11519 github.com/mpyw/gophper-wasm/php/p240.Fn11519
func Fn11519(*base.Module,int32,int32,int32,int32)int32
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
//go:linkname Fn11546 github.com/mpyw/gophper-wasm/php/p136.Fn11546
func Fn11546(*base.Module,int32,int32)
//go:linkname Fn11547 github.com/mpyw/gophper-wasm/php/p165.Fn11547
func Fn11547(*base.Module,int32,int32)int32
//go:linkname Fn11550 github.com/mpyw/gophper-wasm/php/p258.Fn11550
func Fn11550(*base.Module,int32,int32,int32,int64)
//go:linkname Fn11552 github.com/mpyw/gophper-wasm/php/p258.Fn11552
func Fn11552(*base.Module,int32,int32,int32,int32)
//go:linkname Fn11555 github.com/mpyw/gophper-wasm/php/p246.Fn11555
func Fn11555(*base.Module,int32,int32,int32,int32)
//go:linkname Fn11557 github.com/mpyw/gophper-wasm/php/p261.Fn11557
func Fn11557(*base.Module,int32,int32,int32,int32)
//go:linkname Fn11563 github.com/mpyw/gophper-wasm/php/p260.Fn11563
func Fn11563(*base.Module,int32,int64,int32)
//go:linkname Fn11564 github.com/mpyw/gophper-wasm/php/p261.Fn11564
func Fn11564(*base.Module,int32,int64,int32,int32)
//go:linkname Fn11646 github.com/mpyw/gophper-wasm/php/p173.Fn11646
func Fn11646(*base.Module,int32,int32)int32
//go:linkname Fn11685 github.com/mpyw/gophper-wasm/php/p223.Fn11685
func Fn11685(*base.Module,int32,int32,int32)
//go:linkname Fn11847 github.com/mpyw/gophper-wasm/php/p178.Fn11847
func Fn11847(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11943 github.com/mpyw/gophper-wasm/php/p266.Fn11943
func Fn11943(*base.Module,int32)int32
//go:linkname Fn11970 github.com/mpyw/gophper-wasm/php/p254.Fn11970
func Fn11970(*base.Module,int32,int32,int64)int32
//go:linkname Fn11991 github.com/mpyw/gophper-wasm/php/p263.Fn11991
func Fn11991(*base.Module,int32,int64,int32,int32)int32
//go:linkname Fn12010 github.com/mpyw/gophper-wasm/php/p250.Fn12010
func Fn12010(*base.Module)int32
//go:linkname Fn12027 github.com/mpyw/gophper-wasm/php/p156.Fn12027
func Fn12027(*base.Module,int32,int32,int32)int32
//go:linkname Fn12028 github.com/mpyw/gophper-wasm/php/p19.Fn12028
func Fn12028(*base.Module,int32)int32
//go:linkname Fn12084 github.com/mpyw/gophper-wasm/php/p272.Fn12084
func Fn12084(*base.Module,int32)
//go:linkname Fn12089 github.com/mpyw/gophper-wasm/php/p212.Fn12089
func Fn12089(*base.Module,int32,int32,int32,int32)
//go:linkname Fn12090 github.com/mpyw/gophper-wasm/php/p267.Fn12090
func Fn12090(*base.Module,int32,int32)
//go:linkname Fn12112 github.com/mpyw/gophper-wasm/php/p244.Fn12112
func Fn12112(*base.Module,int32,int32)int32
//go:linkname Fn12307 github.com/mpyw/gophper-wasm/php/p245.Fn12307
func Fn12307(*base.Module,int32,int32,int32,int32)
//go:linkname Fn12419 github.com/mpyw/gophper-wasm/php/p230.Fn12419
func Fn12419(*base.Module,int32,int32,int32,int32)
//go:linkname Fn12845 github.com/mpyw/gophper-wasm/php/p213.Fn12845
func Fn12845(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn12917 github.com/mpyw/gophper-wasm/php/p252.Fn12917
func Fn12917(*base.Module,int32,int32)int32
//go:linkname Fn13218 github.com/mpyw/gophper-wasm/php/p267.Fn13218
func Fn13218(*base.Module,int32)
//go:linkname Fn13223 github.com/mpyw/gophper-wasm/php/p209.Fn13223
func Fn13223(*base.Module,int32,int32)int32
//go:linkname Fn13253 github.com/mpyw/gophper-wasm/php/p252.Fn13253
func Fn13253(*base.Module,int32,int32,int32,int32)
//go:linkname Fn13254 github.com/mpyw/gophper-wasm/php/p193.Fn13254
func Fn13254(*base.Module)int32
//go:linkname Fn13257 github.com/mpyw/gophper-wasm/php/p252.Fn13257
func Fn13257(*base.Module,int32)int32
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
//go:linkname Fn13293 github.com/mpyw/gophper-wasm/php/p203.Fn13293
func Fn13293(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn13300 github.com/mpyw/gophper-wasm/php/p175.Fn13300
func Fn13300(*base.Module,int32,int64,int32)int32
//go:linkname Fn13301 github.com/mpyw/gophper-wasm/php/p166.Fn13301
func Fn13301(*base.Module,int32,int32)int32
//go:linkname Fn13303 github.com/mpyw/gophper-wasm/php/p163.Fn13303
func Fn13303(*base.Module,int32,int64,int32)int32
//go:linkname Fn13311 github.com/mpyw/gophper-wasm/php/p161.Fn13311
func Fn13311(*base.Module,int32,int32,int32)int32
//go:linkname Fn13322 github.com/mpyw/gophper-wasm/php/p233.Fn13322
func Fn13322(*base.Module,int32,int32,int32)
//go:linkname Fn13340 github.com/mpyw/gophper-wasm/php/p154.Fn13340
func Fn13340(*base.Module,int32,int32,int32,int32)
//go:linkname Fn13341 github.com/mpyw/gophper-wasm/php/p261.Fn13341
func Fn13341(*base.Module,int32,int32,int32)
//go:linkname Fn13409 github.com/mpyw/gophper-wasm/php/p202.Fn13409
func Fn13409(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn13505 github.com/mpyw/gophper-wasm/php/p236.Fn13505
func Fn13505(*base.Module,int32,int32,int32)int32
//go:linkname Fn13573 github.com/mpyw/gophper-wasm/php/p271.Fn13573
func Fn13573(*base.Module,int32)
//go:linkname Fn13598 github.com/mpyw/gophper-wasm/php/p265.Fn13598
func Fn13598(*base.Module,int32,int32)
//go:linkname Fn13600 github.com/mpyw/gophper-wasm/php/p209.Fn13600
func Fn13600(*base.Module,int32)
//go:linkname Fn13641 github.com/mpyw/gophper-wasm/php/p182.Fn13641
func Fn13641(*base.Module,int32,int32)int64
//go:linkname Fn13644 github.com/mpyw/gophper-wasm/php/p270.Fn13644
func Fn13644(*base.Module,int32)
//go:linkname Fn13647 github.com/mpyw/gophper-wasm/php/p235.Fn13647
func Fn13647(*base.Module,int64)int32
//go:linkname Fn13649 github.com/mpyw/gophper-wasm/php/p178.Fn13649
func Fn13649(*base.Module,int32)int32
//go:linkname Fn13655 github.com/mpyw/gophper-wasm/php/p178.Fn13655
func Fn13655(*base.Module,int32)int32
//go:linkname Fn13669 github.com/mpyw/gophper-wasm/php/p263.Fn13669
func Fn13669(*base.Module,int32)int32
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
//go:linkname Fn13880 github.com/mpyw/gophper-wasm/php/p261.Fn13880
func Fn13880(*base.Module,int32,int32)
//go:linkname Fn14031 github.com/mpyw/gophper-wasm/php/p220.Fn14031
func Fn14031(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn14041 github.com/mpyw/gophper-wasm/php/p251.Fn14041
func Fn14041(*base.Module,int32,int32)int32
//go:linkname Fn14042 github.com/mpyw/gophper-wasm/php/p200.Fn14042
func Fn14042(*base.Module,int32)int32
//go:linkname Fn14047 github.com/mpyw/gophper-wasm/php/p215.Fn14047
func Fn14047(*base.Module,int32,int32,int32)int32
//go:linkname Fn14059 github.com/mpyw/gophper-wasm/php/p271.Fn14059
func Fn14059(*base.Module,int32)int32
//go:linkname Fn14097 github.com/mpyw/gophper-wasm/php/p134.Fn14097
func Fn14097(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn14104 github.com/mpyw/gophper-wasm/php/p262.Fn14104
func Fn14104(*base.Module,int32,int32)int32
//go:linkname Fn14106 github.com/mpyw/gophper-wasm/php/p246.Fn14106
func Fn14106(*base.Module,int32,int32)int32
//go:linkname Fn14107 github.com/mpyw/gophper-wasm/php/p252.Fn14107
func Fn14107(*base.Module,int32,int32)int32
//go:linkname Fn14160 github.com/mpyw/gophper-wasm/php/p271.Fn14160
func Fn14160(*base.Module,int32)
//go:linkname Fn14161 github.com/mpyw/gophper-wasm/php/p252.Fn14161
func Fn14161(*base.Module,int32,int64)
//go:linkname Fn14365 github.com/mpyw/gophper-wasm/php/p271.Fn14365
func Fn14365(*base.Module,int32,int32)
//go:linkname Fn14424 github.com/mpyw/gophper-wasm/php/p175.Fn14424
func Fn14424(*base.Module,int32)int32
//go:linkname Fn15124 github.com/mpyw/gophper-wasm/php/p266.Fn15124
func Fn15124(*base.Module,int32)int32
//go:linkname Fn15129 github.com/mpyw/gophper-wasm/php/p262.Fn15129
func Fn15129(*base.Module,int32)
//go:linkname Fn15359 github.com/mpyw/gophper-wasm/php/p98.Fn15359
func Fn15359(*base.Module,int32)
//go:linkname Fn15366 github.com/mpyw/gophper-wasm/php/p98.Fn15366
func Fn15366(*base.Module,int32)
//go:linkname Fn15378 github.com/mpyw/gophper-wasm/php/p208.Fn15378
func Fn15378(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn15385 github.com/mpyw/gophper-wasm/php/p248.Fn15385
func Fn15385(*base.Module,int32,int32)int32
//go:linkname Fn15395 github.com/mpyw/gophper-wasm/php/p159.Fn15395
func Fn15395(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn15420 github.com/mpyw/gophper-wasm/php/p217.Fn15420
func Fn15420(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn15427 github.com/mpyw/gophper-wasm/php/p273.Fn15427
func Fn15427(*base.Module,int32,int32)
//go:linkname Fn15428 github.com/mpyw/gophper-wasm/php/p242.Fn15428
func Fn15428(*base.Module,int32,int32,int32)
//go:linkname Fn15550 github.com/mpyw/gophper-wasm/php/p246.Fn15550
func Fn15550(*base.Module,int32)int32
//go:linkname Fn15551 github.com/mpyw/gophper-wasm/php/p225.Fn15551
func Fn15551(*base.Module,int32)int32
//go:linkname Fn15561 github.com/mpyw/gophper-wasm/php/p270.Fn15561
func Fn15561(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn15591 github.com/mpyw/gophper-wasm/php/p234.Fn15591
func Fn15591(*base.Module,int32,int32,int32)int32
//go:linkname Fn15666 github.com/mpyw/gophper-wasm/php/p210.Fn15666
func Fn15666(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn15681 github.com/mpyw/gophper-wasm/php/p261.Fn15681
func Fn15681(*base.Module,int32)int32
//go:linkname Fn16180 github.com/mpyw/gophper-wasm/php/p229.Fn16180
func Fn16180(*base.Module,int32)
//go:linkname Fn16383 github.com/mpyw/gophper-wasm/php/p268.Fn16383
func Fn16383(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn16386 github.com/mpyw/gophper-wasm/php/p269.Fn16386
func Fn16386(*base.Module,int32,int32)int32
//go:linkname Fn16457 github.com/mpyw/gophper-wasm/php/p258.Fn16457
func Fn16457(*base.Module,int32,int32,int32)int32
//go:linkname Fn16614 github.com/mpyw/gophper-wasm/php/p252.Fn16614
func Fn16614(*base.Module,int32,int32)int32
//go:linkname Fn16617 github.com/mpyw/gophper-wasm/php/p248.Fn16617
func Fn16617(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn16899 github.com/mpyw/gophper-wasm/php/p256.Fn16899
func Fn16899(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn17000 github.com/mpyw/gophper-wasm/php/p256.Fn17000
func Fn17000(*base.Module,int32,int32)int32
//go:linkname Fn17040 github.com/mpyw/gophper-wasm/php/p270.Fn17040
func Fn17040(*base.Module,int32,int32)int32
//go:linkname Fn17052 github.com/mpyw/gophper-wasm/php/p267.Fn17052
func Fn17052(*base.Module,int32)
//go:linkname Fn17054 github.com/mpyw/gophper-wasm/php/p271.Fn17054
func Fn17054(*base.Module,int32)int32
//go:linkname Fn17067 github.com/mpyw/gophper-wasm/php/p233.Fn17067
func Fn17067(*base.Module,int32,int32)int32
//go:linkname Fn17094 github.com/mpyw/gophper-wasm/php/p271.Fn17094
func Fn17094(*base.Module,int32,int32)
//go:linkname Fn17203 github.com/mpyw/gophper-wasm/php/p273.Fn17203
func Fn17203(*base.Module,int32,int32)int32
//go:linkname Fn17213 github.com/mpyw/gophper-wasm/php/p204.Fn17213
func Fn17213(*base.Module,int32,int32)int32
//go:linkname Fn17237 github.com/mpyw/gophper-wasm/php/p270.Fn17237
func Fn17237(*base.Module,int32,int32,int32)int32
//go:linkname Fn17282 github.com/mpyw/gophper-wasm/php/p269.Fn17282
func Fn17282(*base.Module)int32
//go:linkname Fn17285 github.com/mpyw/gophper-wasm/php/p220.Fn17285
func Fn17285(*base.Module,int32)
//go:linkname Fn17286 github.com/mpyw/gophper-wasm/php/p240.Fn17286
func Fn17286(*base.Module,int32)
//go:linkname Fn17288 github.com/mpyw/gophper-wasm/php/p171.Fn17288
func Fn17288(*base.Module,int32)int32
//go:linkname Fn17304 github.com/mpyw/gophper-wasm/php/p230.Fn17304
func Fn17304(*base.Module,int32)int32
//go:linkname Fn17307 github.com/mpyw/gophper-wasm/php/p263.Fn17307
func Fn17307(*base.Module,int32)
//go:linkname Fn17308 github.com/mpyw/gophper-wasm/php/p271.Fn17308
func Fn17308(*base.Module)int32
//go:linkname Fn17312 github.com/mpyw/gophper-wasm/php/p261.Fn17312
func Fn17312(*base.Module,int32,int32)int32
//go:linkname Fn17313 github.com/mpyw/gophper-wasm/php/p272.Fn17313
func Fn17313(*base.Module,int32,int32)int32
//go:linkname Fn17317 github.com/mpyw/gophper-wasm/php/p272.Fn17317
func Fn17317(*base.Module,int32,int32,int32)int32
//go:linkname Fn17398 github.com/mpyw/gophper-wasm/php/p194.Fn17398
func Fn17398(*base.Module,int32,int32)int32
//go:linkname Fn17726 github.com/mpyw/gophper-wasm/php/p249.Fn17726
func Fn17726(*base.Module,int32)
//go:linkname Fn17742 github.com/mpyw/gophper-wasm/php/p256.Fn17742
func Fn17742(*base.Module,int32,int32)int32
//go:linkname Fn17747 github.com/mpyw/gophper-wasm/php/p260.Fn17747
func Fn17747(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn17752 github.com/mpyw/gophper-wasm/php/p243.Fn17752
func Fn17752(*base.Module,int32,int32)int32
//go:linkname Fn17756 github.com/mpyw/gophper-wasm/php/p267.Fn17756
func Fn17756(*base.Module,int32)
//go:linkname Fn17759 github.com/mpyw/gophper-wasm/php/p248.Fn17759
func Fn17759(*base.Module,int32)int32
//go:linkname Fn17772 github.com/mpyw/gophper-wasm/php/p245.Fn17772
func Fn17772(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn17775 github.com/mpyw/gophper-wasm/php/p252.Fn17775
func Fn17775(*base.Module,int32,int32,int32)int32
//go:linkname Fn17777 github.com/mpyw/gophper-wasm/php/p252.Fn17777
func Fn17777(*base.Module,int32,int32)int32
//go:linkname Fn17781 github.com/mpyw/gophper-wasm/php/p224.Fn17781
func Fn17781(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn17793 github.com/mpyw/gophper-wasm/php/p130.Fn17793
func Fn17793(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn17914 github.com/mpyw/gophper-wasm/php/p244.Fn17914
func Fn17914(*base.Module)
//go:linkname Fn17917 github.com/mpyw/gophper-wasm/php/p272.Fn17917
func Fn17917(*base.Module)int32
//go:linkname Fn17926 github.com/mpyw/gophper-wasm/php/p201.Fn17926
func Fn17926(*base.Module,int32,int32)
//go:linkname Fn17928 github.com/mpyw/gophper-wasm/php/p74.Fn17928
func Fn17928(*base.Module)
//go:linkname Fn17929 github.com/mpyw/gophper-wasm/php/p74.Fn17929
func Fn17929(*base.Module,int32,int32,int32)
//go:linkname Fn17930 github.com/mpyw/gophper-wasm/php/p74.Fn17930
func Fn17930(*base.Module,int32,int32,int32,int32)
//go:linkname Fn17933 github.com/mpyw/gophper-wasm/php/p223.Fn17933
func Fn17933(*base.Module)int32
//go:linkname Fn17935 github.com/mpyw/gophper-wasm/php/p262.Fn17935
func Fn17935(*base.Module)int32
//go:linkname Fn17984 github.com/mpyw/gophper-wasm/php/p272.Fn17984
func Fn17984(*base.Module)int32
//go:linkname Fn17985 github.com/mpyw/gophper-wasm/php/p268.Fn17985
func Fn17985(*base.Module,int32)
//go:linkname Fn17991 github.com/mpyw/gophper-wasm/php/p273.Fn17991
func Fn17991(*base.Module,int32,int32)int32
//go:linkname Fn17994 github.com/mpyw/gophper-wasm/php/p237.Fn17994
func Fn17994(*base.Module,int32,int32,int32)int32
//go:linkname Fn18028 github.com/mpyw/gophper-wasm/php/p266.Fn18028
func Fn18028(*base.Module,int32)
//go:linkname Fn18031 github.com/mpyw/gophper-wasm/php/p158.Fn18031
func Fn18031(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn18049 github.com/mpyw/gophper-wasm/php/p271.Fn18049
func Fn18049(*base.Module,int32,int32,int32)int32
//go:linkname Fn18068 github.com/mpyw/gophper-wasm/php/p273.Fn18068
func Fn18068(*base.Module,int32,int32)int32
//go:linkname Fn18075 github.com/mpyw/gophper-wasm/php/p246.Fn18075
func Fn18075(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn18082 github.com/mpyw/gophper-wasm/php/p270.Fn18082
func Fn18082(*base.Module,int32)int32
//go:linkname Fn18095 github.com/mpyw/gophper-wasm/php/p253.Fn18095
func Fn18095(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn18778 github.com/mpyw/gophper-wasm/php/p272.Fn18778
func Fn18778(*base.Module,int32)int32
//go:linkname Fn18826 github.com/mpyw/gophper-wasm/php/p74.Fn18826
func Fn18826(*base.Module,int32,int32,int32)int32
//go:linkname Fn18831 github.com/mpyw/gophper-wasm/php/p265.Fn18831
func Fn18831(*base.Module,int32,int32,int32,int32)
//go:linkname Fn18832 github.com/mpyw/gophper-wasm/php/p270.Fn18832
func Fn18832(*base.Module,int32,int32)
//go:linkname Fn19064 github.com/mpyw/gophper-wasm/php/p158.Fn19064
func Fn19064(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn19065 github.com/mpyw/gophper-wasm/php/p239.Fn19065
func Fn19065(*base.Module,int32)int32
//go:linkname Fn19364 github.com/mpyw/gophper-wasm/php/p269.Fn19364
func Fn19364(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn19435 github.com/mpyw/gophper-wasm/php/p271.Fn19435
func Fn19435(*base.Module)int32
//go:linkname Fn19436 github.com/mpyw/gophper-wasm/php/p264.Fn19436
func Fn19436(*base.Module,int32)int32
//go:linkname Fn19439 github.com/mpyw/gophper-wasm/php/p271.Fn19439
func Fn19439(*base.Module,int32)
//go:linkname Fn19440 github.com/mpyw/gophper-wasm/php/p268.Fn19440
func Fn19440(*base.Module,int32,int32)int32
//go:linkname Fn19448 github.com/mpyw/gophper-wasm/php/p74.Fn19448
func Fn19448(*base.Module,int32,int32)int32
//go:linkname Fn19451 github.com/mpyw/gophper-wasm/php/p255.Fn19451
func Fn19451(*base.Module,int32,int32)
//go:linkname Fn19576 github.com/mpyw/gophper-wasm/php/p251.Fn19576
func Fn19576(*base.Module,int32,int32,int32)
//go:linkname Fn19577 github.com/mpyw/gophper-wasm/php/p244.Fn19577
func Fn19577(*base.Module,int32,int32,int32,int32)
//go:linkname Fn19628 github.com/mpyw/gophper-wasm/php/p244.Fn19628
func Fn19628(*base.Module,int32,int32)int32
//go:linkname Fn19682 github.com/mpyw/gophper-wasm/php/p260.Fn19682
func Fn19682(*base.Module,int32)int32
//go:linkname Fn19743 github.com/mpyw/gophper-wasm/php/p140.Fn19743
func Fn19743(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn19803 github.com/mpyw/gophper-wasm/php/p252.Fn19803
func Fn19803(*base.Module,int32,int32,int32)int32
//go:linkname Fn19840 github.com/mpyw/gophper-wasm/php/p272.Fn19840
func Fn19840(*base.Module,int32,int32,int32)int32
//go:linkname Fn19877 github.com/mpyw/gophper-wasm/php/p269.Fn19877
func Fn19877(*base.Module,int32,int32)int32
//go:linkname Fn20497 github.com/mpyw/gophper-wasm/php/p76.Fn20497
func Fn20497(*base.Module,int32,int32,int32)
//go:linkname Fn20921 github.com/mpyw/gophper-wasm/php/p245.Fn20921
func Fn20921(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn20924 github.com/mpyw/gophper-wasm/php/p266.Fn20924
func Fn20924(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn20925 github.com/mpyw/gophper-wasm/php/p239.Fn20925
func Fn20925(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn21539 github.com/mpyw/gophper-wasm/php/p263.Fn21539
func Fn21539(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn21552 github.com/mpyw/gophper-wasm/php/p164.Fn21552
func Fn21552(*base.Module,int32,int32)int32
//go:linkname Fn21553 github.com/mpyw/gophper-wasm/php/p246.Fn21553
func Fn21553(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn21686 github.com/mpyw/gophper-wasm/php/p196.Fn21686
func Fn21686(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn22847 github.com/mpyw/gophper-wasm/php/p25.Fn22847
func Fn22847(*base.Module,int32,int32,int32)
//go:linkname Fn22849 github.com/mpyw/gophper-wasm/php/p61.Fn22849
func Fn22849(*base.Module,int32,int32)
//go:linkname Fn22859 github.com/mpyw/gophper-wasm/php/p226.Fn22859
func Fn22859(*base.Module,int64)int32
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
//go:linkname Fn22916 github.com/mpyw/gophper-wasm/php/p271.Fn22916
func Fn22916(*base.Module,int32,int64)
//go:linkname Fn22917 github.com/mpyw/gophper-wasm/php/p153.Fn22917
func Fn22917(*base.Module,int32,int32,int64,int32,int32)int32
//go:linkname Fn22921 github.com/mpyw/gophper-wasm/php/p259.Fn22921
func Fn22921(*base.Module,int32,int32)
//go:linkname Fn23021 github.com/mpyw/gophper-wasm/php/p217.Fn23021
func Fn23021(*base.Module,int32,int32)int32
//go:linkname Fn23040 github.com/mpyw/gophper-wasm/php/p94.Fn23040
func Fn23040(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn23080 github.com/mpyw/gophper-wasm/php/p257.Fn23080
func Fn23080(*base.Module,int32,int32)int32
//go:linkname Fn23188 github.com/mpyw/gophper-wasm/php/p235.Fn23188
func Fn23188(*base.Module,int32)int32
//go:linkname Fn23304 github.com/mpyw/gophper-wasm/php/p213.Fn23304
func Fn23304(*base.Module,int32,int32,int32)int32
//go:linkname Fn23462 github.com/mpyw/gophper-wasm/php/p132.Fn23462
func Fn23462(*base.Module,int32,int32)int32
//go:linkname Fn23499 github.com/mpyw/gophper-wasm/php/p81.Fn23499
func Fn23499(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn23516 github.com/mpyw/gophper-wasm/php/p196.Fn23516
func Fn23516(*base.Module,int32,int32,int32)int32
//go:linkname Fn25407 github.com/mpyw/gophper-wasm/php/p271.Fn25407
func Fn25407(*base.Module,int32)
//go:linkname Fn25791 github.com/mpyw/gophper-wasm/php/p145.Fn25791
func Fn25791(*base.Module,int32,int32,int32,int32)
//go:linkname Fn25808 github.com/mpyw/gophper-wasm/php/p267.Fn25808
func Fn25808(*base.Module,int32,int32)
//go:linkname Fn25816 github.com/mpyw/gophper-wasm/php/p264.Fn25816
func Fn25816(*base.Module,int32,int32)
//go:linkname Fn25824 github.com/mpyw/gophper-wasm/php/p267.Fn25824
func Fn25824(*base.Module,int32,int32)
//go:linkname Fn25826 github.com/mpyw/gophper-wasm/php/p264.Fn25826
func Fn25826(*base.Module,int32,int32)int32
//go:linkname Fn25827 github.com/mpyw/gophper-wasm/php/p267.Fn25827
func Fn25827(*base.Module,int32,int32)int32
//go:linkname Fn25859 github.com/mpyw/gophper-wasm/php/p244.Fn25859
func Fn25859(*base.Module,int32,int32)int32
//go:linkname Fn25886 github.com/mpyw/gophper-wasm/php/p215.Fn25886
func Fn25886(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn26098 github.com/mpyw/gophper-wasm/php/p268.Fn26098
func Fn26098(*base.Module,int32,int32,int32,int32)
//go:linkname Fn26111 github.com/mpyw/gophper-wasm/php/p267.Fn26111
func Fn26111(*base.Module,int32,int32)int32
//go:linkname Fn26130 github.com/mpyw/gophper-wasm/php/p218.Fn26130
func Fn26130(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn26131 github.com/mpyw/gophper-wasm/php/p240.Fn26131
func Fn26131(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn26888 github.com/mpyw/gophper-wasm/php/p126.Fn26888
func Fn26888(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn29970 github.com/mpyw/gophper-wasm/php/p250.Fn29970
func Fn29970(*base.Module,int32)
//go:linkname Fn30187 github.com/mpyw/gophper-wasm/php/p238.Fn30187
func Fn30187(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn30728 github.com/mpyw/gophper-wasm/php/p262.Fn30728
func Fn30728(*base.Module,int32,int32,int32)int32
//go:linkname Fn30730 github.com/mpyw/gophper-wasm/php/p270.Fn30730
func Fn30730(*base.Module,int32,int32)
//go:linkname Fn30775 github.com/mpyw/gophper-wasm/php/p266.Fn30775
func Fn30775(*base.Module,int32,int32,int32)int32
//go:linkname Fn31671 github.com/mpyw/gophper-wasm/php/p135.Fn31671
func Fn31671(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn32393 github.com/mpyw/gophper-wasm/php/p33.Fn32393
func Fn32393(*base.Module,int32)int32
//go:linkname Fn32395 github.com/mpyw/gophper-wasm/php/p270.Fn32395
func Fn32395(*base.Module,int32,int32)int32
//go:linkname Fn32396 github.com/mpyw/gophper-wasm/php/p238.Fn32396
func Fn32396(*base.Module,int32,int32)int32
//go:linkname Fn32543 github.com/mpyw/gophper-wasm/php/p258.Fn32543
func Fn32543(*base.Module,int32,int32,int32)
//go:linkname Fn32544 github.com/mpyw/gophper-wasm/php/p270.Fn32544
func Fn32544(*base.Module,int32,int32)
//go:linkname Fn32846 github.com/mpyw/gophper-wasm/php/p45.Fn32846
func Fn32846(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn32850 github.com/mpyw/gophper-wasm/php/p237.Fn32850
func Fn32850(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn32853 github.com/mpyw/gophper-wasm/php/p265.Fn32853
func Fn32853(*base.Module,int32)int32
//go:linkname Fn32857 github.com/mpyw/gophper-wasm/php/p255.Fn32857
func Fn32857(*base.Module,int32,int32,int32)
//go:linkname Fn33802 github.com/mpyw/gophper-wasm/php/p190.Fn33802
func Fn33802(*base.Module,int32,int32)int32
//go:linkname Fn33803 github.com/mpyw/gophper-wasm/php/p167.Fn33803
func Fn33803(*base.Module,int32,int32)int32
//go:linkname Fn33804 github.com/mpyw/gophper-wasm/php/p178.Fn33804
func Fn33804(*base.Module,int32,int32)int32
//go:linkname Fn34266 github.com/mpyw/gophper-wasm/php/p267.Fn34266
func Fn34266(*base.Module,int32,int32)int32
//go:linkname Fn34270 github.com/mpyw/gophper-wasm/php/p223.Fn34270
func Fn34270(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn34273 github.com/mpyw/gophper-wasm/php/p267.Fn34273
func Fn34273(*base.Module,int32,int32,int32)int32
//go:linkname Fn34278 github.com/mpyw/gophper-wasm/php/p208.Fn34278
func Fn34278(*base.Module,int32)int32
//go:linkname Fn34280 github.com/mpyw/gophper-wasm/php/p266.Fn34280
func Fn34280(*base.Module,int32)
//go:linkname Fn34397 github.com/mpyw/gophper-wasm/php/p272.Fn34397
func Fn34397(*base.Module,int32)int32
//go:linkname Fn34401 github.com/mpyw/gophper-wasm/php/p6.Fn34401
func Fn34401(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn34402 github.com/mpyw/gophper-wasm/php/p262.Fn34402
func Fn34402(*base.Module,int32,int32)int32
//go:linkname Fn34404 github.com/mpyw/gophper-wasm/php/p263.Fn34404
func Fn34404(*base.Module,int32,int32)
//go:linkname Fn34405 github.com/mpyw/gophper-wasm/php/p252.Fn34405
func Fn34405(*base.Module,int32,int32)int32
//go:linkname Fn34422 github.com/mpyw/gophper-wasm/php/p92.Fn34422
func Fn34422(*base.Module,int32,int32,int32,int32)
//go:linkname Fn35190 github.com/mpyw/gophper-wasm/php/p252.Fn35190
func Fn35190(*base.Module,int32,int32)int32
//go:linkname Fn35199 github.com/mpyw/gophper-wasm/php/p182.Fn35199
func Fn35199(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn35368 github.com/mpyw/gophper-wasm/php/p250.Fn35368
func Fn35368(*base.Module,int32)
//go:linkname Fn35502 github.com/mpyw/gophper-wasm/php/p167.Fn35502
func Fn35502(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn35508 github.com/mpyw/gophper-wasm/php/p167.Fn35508
func Fn35508(*base.Module,int32,int32,int32)int32
//go:linkname Fn35510 github.com/mpyw/gophper-wasm/php/p248.Fn35510
func Fn35510(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn35514 github.com/mpyw/gophper-wasm/php/p271.Fn35514
func Fn35514(*base.Module,int32,int32)int32
//go:linkname Fn35520 github.com/mpyw/gophper-wasm/php/p265.Fn35520
func Fn35520(*base.Module,int32)int32
//go:linkname Fn35521 github.com/mpyw/gophper-wasm/php/p267.Fn35521
func Fn35521(*base.Module,int32)int32
//go:linkname Fn35525 github.com/mpyw/gophper-wasm/php/p267.Fn35525
func Fn35525(*base.Module,int32,int32)int32
//go:linkname Fn35527 github.com/mpyw/gophper-wasm/php/p268.Fn35527
func Fn35527(*base.Module,int32,int32)int32
//go:linkname Fn35528 github.com/mpyw/gophper-wasm/php/p257.Fn35528
func Fn35528(*base.Module,int32,int32)int32
//go:linkname Fn35560 github.com/mpyw/gophper-wasm/php/p264.Fn35560
func Fn35560(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn35678 github.com/mpyw/gophper-wasm/php/p272.Fn35678
func Fn35678(*base.Module,int32,int32,int32)int32
//go:linkname Fn35766 github.com/mpyw/gophper-wasm/php/p271.Fn35766
func Fn35766(*base.Module,int32)int32
//go:linkname Fn35870 github.com/mpyw/gophper-wasm/php/p266.Fn35870
func Fn35870(*base.Module,int32,int32)int32
//go:linkname Fn35879 github.com/mpyw/gophper-wasm/php/p245.Fn35879
func Fn35879(*base.Module,int32,int32,int32)
//go:linkname Fn35898 github.com/mpyw/gophper-wasm/php/p249.Fn35898
func Fn35898(*base.Module,int32,int32)
//go:linkname Fn35902 github.com/mpyw/gophper-wasm/php/p248.Fn35902
func Fn35902(*base.Module,int32,int32,int32)int32
//go:linkname Fn35945 github.com/mpyw/gophper-wasm/php/p273.Fn35945
func Fn35945(*base.Module,int32)
//go:linkname Fn35959 github.com/mpyw/gophper-wasm/php/p197.Fn35959
func Fn35959(*base.Module,int32,int32,int32)int32
//go:linkname Fn35960 github.com/mpyw/gophper-wasm/php/p243.Fn35960
func Fn35960(*base.Module,int32,int32,int32)int32
//go:linkname Fn35961 github.com/mpyw/gophper-wasm/php/p211.Fn35961
func Fn35961(*base.Module,int32,int32,int32)int32
//go:linkname Fn36070 github.com/mpyw/gophper-wasm/php/p263.Fn36070
func Fn36070(*base.Module,int32,int32)
//go:linkname Fn36216 github.com/mpyw/gophper-wasm/php/p239.Fn36216
func Fn36216(*base.Module,int32)int32
//go:linkname Fn36588 github.com/mpyw/gophper-wasm/php/p221.Fn36588
func Fn36588(*base.Module,int32)int32
//go:linkname Fn36589 github.com/mpyw/gophper-wasm/php/p199.Fn36589
func Fn36589(*base.Module,int32,int32)int32
//go:linkname Fn36628 github.com/mpyw/gophper-wasm/php/p245.Fn36628
func Fn36628(*base.Module,int32)
//go:linkname Fn36648 github.com/mpyw/gophper-wasm/php/p148.Fn36648
func Fn36648(*base.Module,int32)int32
//go:linkname Fn36651 github.com/mpyw/gophper-wasm/php/p248.Fn36651
func Fn36651(*base.Module,int32,int32)int32
//go:linkname Fn36656 github.com/mpyw/gophper-wasm/php/p264.Fn36656
func Fn36656(*base.Module,int32,int32)int32
//go:linkname Fn36660 github.com/mpyw/gophper-wasm/php/p242.Fn36660
func Fn36660(*base.Module,int32,int32)int32
//go:linkname Fn36713 github.com/mpyw/gophper-wasm/php/p265.Fn36713
func Fn36713(*base.Module,int32,int32,int32)
//go:linkname Fn36729 github.com/mpyw/gophper-wasm/php/p251.Fn36729
func Fn36729(*base.Module,int32,int32,int32)int32
//go:linkname Fn36743 github.com/mpyw/gophper-wasm/php/p245.Fn36743
func Fn36743(*base.Module,int32,int32)int32
//go:linkname Fn36752 github.com/mpyw/gophper-wasm/php/p248.Fn36752
func Fn36752(*base.Module,int32)int32
//go:linkname Fn36871 github.com/mpyw/gophper-wasm/php/p76.Fn36871
func Fn36871(*base.Module,int32,int32,int32)int32
//go:linkname Fn37398 github.com/mpyw/gophper-wasm/php/p272.Fn37398
func Fn37398(*base.Module,int32,int32,int32)
//go:linkname Fn37487 github.com/mpyw/gophper-wasm/php/p256.Fn37487
func Fn37487(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn37525 github.com/mpyw/gophper-wasm/php/p218.Fn37525
func Fn37525(*base.Module,int32,int32)int32
//go:linkname Fn37760 github.com/mpyw/gophper-wasm/php/p271.Fn37760
func Fn37760(*base.Module,int32,int32)int32
//go:linkname Fn37789 github.com/mpyw/gophper-wasm/php/p267.Fn37789
func Fn37789(*base.Module,int32)int32
//go:linkname Fn37790 github.com/mpyw/gophper-wasm/php/p269.Fn37790
func Fn37790(*base.Module,int32,int32,int32,int32)
//go:linkname Fn37808 github.com/mpyw/gophper-wasm/php/p235.Fn37808
func Fn37808(*base.Module,int32)
//go:linkname Fn37838 github.com/mpyw/gophper-wasm/php/p272.Fn37838
func Fn37838(*base.Module,int32)int32
//go:linkname Fn37851 github.com/mpyw/gophper-wasm/php/p184.Fn37851
func Fn37851(*base.Module,int32,int32)int32
//go:linkname Fn37951 github.com/mpyw/gophper-wasm/php/p231.Fn37951
func Fn37951(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn37981 github.com/mpyw/gophper-wasm/php/p263.Fn37981
func Fn37981(*base.Module,int32,int32,int32)int32
//go:linkname Fn37983 github.com/mpyw/gophper-wasm/php/p267.Fn37983
func Fn37983(*base.Module,int32,int32,int32)int32
//go:linkname Fn37985 github.com/mpyw/gophper-wasm/php/p223.Fn37985
func Fn37985(*base.Module,int32,int32)int32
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
//go:linkname Fn38024 github.com/mpyw/gophper-wasm/php/p264.Fn38024
func Fn38024(*base.Module,int32,int32)int32
