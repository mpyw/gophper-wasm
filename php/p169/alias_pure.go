//go:build !arm64 && !amd64

package p169
import(base"github.com/mpyw/gophper-wasm/php/base"
_"unsafe"
)
//go:linkname Fn492 github.com/mpyw/gophper-wasm/php/p262.Fn492
func Fn492(*base.Module)
//go:linkname Fn577 github.com/mpyw/gophper-wasm/php/p129.Fn577
func Fn577(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn591 github.com/mpyw/gophper-wasm/php/p266.Fn591
func Fn591(*base.Module,int64)int32
//go:linkname Fn592 github.com/mpyw/gophper-wasm/php/p272.Fn592
func Fn592(*base.Module,int32)
//go:linkname Fn909 github.com/mpyw/gophper-wasm/php/p273.Fn909
func Fn909(*base.Module,int32)
//go:linkname Fn2785 github.com/mpyw/gophper-wasm/php/p241.Fn2785
func Fn2785(*base.Module,int32,int32,int32,int32)int32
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
//go:linkname Fn3116 github.com/mpyw/gophper-wasm/php/p215.Fn3116
func Fn3116(*base.Module,int32,int32)int32
//go:linkname Fn3635 github.com/mpyw/gophper-wasm/php/p64.Fn3635
func Fn3635(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn3749 github.com/mpyw/gophper-wasm/php/p260.Fn3749
func Fn3749(*base.Module,int32,int32)int32
//go:linkname Fn4148 github.com/mpyw/gophper-wasm/php/p269.Fn4148
func Fn4148(*base.Module,int32,int32,int32)int32
//go:linkname Fn4265 github.com/mpyw/gophper-wasm/php/p272.Fn4265
func Fn4265(*base.Module,int32,int32,int32)
//go:linkname Fn4268 github.com/mpyw/gophper-wasm/php/p261.Fn4268
func Fn4268(*base.Module,int32,int32,int32)int32
//go:linkname Fn4315 github.com/mpyw/gophper-wasm/php/p117.Fn4315
func Fn4315(*base.Module,int32,int32)int32
//go:linkname Fn5482 github.com/mpyw/gophper-wasm/php/p209.Fn5482
func Fn5482(*base.Module,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn5492 github.com/mpyw/gophper-wasm/php/p230.Fn5492
func Fn5492(*base.Module,int32)
//go:linkname Fn5583 github.com/mpyw/gophper-wasm/php/p247.Fn5583
func Fn5583(*base.Module,int32)int32
//go:linkname Fn5825 github.com/mpyw/gophper-wasm/php/p234.Fn5825
func Fn5825(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn6699 github.com/mpyw/gophper-wasm/php/p261.Fn6699
func Fn6699(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn6700 github.com/mpyw/gophper-wasm/php/p225.Fn6700
func Fn6700(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn6963 github.com/mpyw/gophper-wasm/php/p272.Fn6963
func Fn6963(*base.Module,int32)
//go:linkname Fn6964 github.com/mpyw/gophper-wasm/php/p271.Fn6964
func Fn6964(*base.Module,int32,int32,int32)
//go:linkname Fn7371 github.com/mpyw/gophper-wasm/php/p193.Fn7371
func Fn7371(*base.Module)int32
//go:linkname Fn8376 github.com/mpyw/gophper-wasm/php/p244.Fn8376
func Fn8376(*base.Module,int32)
//go:linkname Fn8856 github.com/mpyw/gophper-wasm/php/p215.Fn8856
func Fn8856(*base.Module,int32,int32,int32)
//go:linkname Fn9322 github.com/mpyw/gophper-wasm/php/p199.Fn9322
func Fn9322(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn9337 github.com/mpyw/gophper-wasm/php/p118.Fn9337
func Fn9337(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn9577 github.com/mpyw/gophper-wasm/php/p190.Fn9577
func Fn9577(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn10881 github.com/mpyw/gophper-wasm/php/p273.Fn10881
func Fn10881(*base.Module,int32)int32
//go:linkname Fn10898 github.com/mpyw/gophper-wasm/php/p70.Fn10898
func Fn10898(*base.Module,int32,int32,int32,int32)
//go:linkname Fn10945 github.com/mpyw/gophper-wasm/php/p229.Fn10945
func Fn10945(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn10949 github.com/mpyw/gophper-wasm/php/p264.Fn10949
func Fn10949(*base.Module,int32,int32,int32)int32
//go:linkname Fn10951 github.com/mpyw/gophper-wasm/php/p268.Fn10951
func Fn10951(*base.Module,int32,int32)int32
//go:linkname Fn11207 github.com/mpyw/gophper-wasm/php/p153.Fn11207
func Fn11207(*base.Module,int32,int32)int32
//go:linkname Fn11236 github.com/mpyw/gophper-wasm/php/p173.Fn11236
func Fn11236(*base.Module,int32,int32,int32)int32
//go:linkname Fn11241 github.com/mpyw/gophper-wasm/php/p147.Fn11241
func Fn11241(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn11413 github.com/mpyw/gophper-wasm/php/p147.Fn11413
func Fn11413(*base.Module,int32)int32
//go:linkname Fn11415 github.com/mpyw/gophper-wasm/php/p226.Fn11415
func Fn11415(*base.Module,int32)
//go:linkname Fn11437 github.com/mpyw/gophper-wasm/php/p249.Fn11437
func Fn11437(*base.Module)int32
//go:linkname Fn11440 github.com/mpyw/gophper-wasm/php/p249.Fn11440
func Fn11440(*base.Module)int32
//go:linkname Fn11454 github.com/mpyw/gophper-wasm/php/p259.Fn11454
func Fn11454(*base.Module,int32)int32
//go:linkname Fn11458 github.com/mpyw/gophper-wasm/php/p251.Fn11458
func Fn11458(*base.Module,int32)
//go:linkname Fn11459 github.com/mpyw/gophper-wasm/php/p251.Fn11459
func Fn11459(*base.Module,int32)
//go:linkname Fn11462 github.com/mpyw/gophper-wasm/php/p29.Fn11462
func Fn11462(*base.Module,int32)int32
//go:linkname Fn11467 github.com/mpyw/gophper-wasm/php/p247.Fn11467
func Fn11467(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11470 github.com/mpyw/gophper-wasm/php/p261.Fn11470
func Fn11470(*base.Module,int32,int32)int32
//go:linkname Fn11471 github.com/mpyw/gophper-wasm/php/p243.Fn11471
func Fn11471(*base.Module,int32)int32
//go:linkname Fn11476 github.com/mpyw/gophper-wasm/php/p259.Fn11476
func Fn11476(*base.Module,int32,int32,int32)int32
//go:linkname Fn11479 github.com/mpyw/gophper-wasm/php/p258.Fn11479
func Fn11479(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11492 github.com/mpyw/gophper-wasm/php/p258.Fn11492
func Fn11492(*base.Module,int32,int32)int32
//go:linkname Fn11502 github.com/mpyw/gophper-wasm/php/p250.Fn11502
func Fn11502(*base.Module,int32,int32)
//go:linkname Fn11503 github.com/mpyw/gophper-wasm/php/p223.Fn11503
func Fn11503(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn11510 github.com/mpyw/gophper-wasm/php/p266.Fn11510
func Fn11510(*base.Module,int32,int32,int32)
//go:linkname Fn11511 github.com/mpyw/gophper-wasm/php/p266.Fn11511
func Fn11511(*base.Module,int32,int32,int32)
//go:linkname Fn11515 github.com/mpyw/gophper-wasm/php/p270.Fn11515
func Fn11515(*base.Module,int32,int32,int32,int32)
//go:linkname Fn11516 github.com/mpyw/gophper-wasm/php/p272.Fn11516
func Fn11516(*base.Module,int32)
//go:linkname Fn11520 github.com/mpyw/gophper-wasm/php/p269.Fn11520
func Fn11520(*base.Module,int32,int32)int32
//go:linkname Fn11526 github.com/mpyw/gophper-wasm/php/p269.Fn11526
func Fn11526(*base.Module,int32,int32,int32)int32
//go:linkname Fn11538 github.com/mpyw/gophper-wasm/php/p270.Fn11538
func Fn11538(*base.Module,int32,int32,int32)int32
//go:linkname Fn11547 github.com/mpyw/gophper-wasm/php/p165.Fn11547
func Fn11547(*base.Module,int32,int32)int32
//go:linkname Fn11548 github.com/mpyw/gophper-wasm/php/p168.Fn11548
func Fn11548(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn11573 github.com/mpyw/gophper-wasm/php/p205.Fn11573
func Fn11573(*base.Module,int32,int32,int32)int32
//go:linkname Fn11603 github.com/mpyw/gophper-wasm/php/p264.Fn11603
func Fn11603(*base.Module,int32)
//go:linkname Fn11607 github.com/mpyw/gophper-wasm/php/p264.Fn11607
func Fn11607(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn11608 github.com/mpyw/gophper-wasm/php/p256.Fn11608
func Fn11608(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11615 github.com/mpyw/gophper-wasm/php/p265.Fn11615
func Fn11615(*base.Module,int32,int32)
//go:linkname Fn11670 github.com/mpyw/gophper-wasm/php/p194.Fn11670
func Fn11670(*base.Module,int32)
//go:linkname Fn11835 github.com/mpyw/gophper-wasm/php/p270.Fn11835
func Fn11835(*base.Module,int32)int32
//go:linkname Fn11968 github.com/mpyw/gophper-wasm/php/p263.Fn11968
func Fn11968(*base.Module)
//go:linkname Fn11970 github.com/mpyw/gophper-wasm/php/p254.Fn11970
func Fn11970(*base.Module,int32,int32,int64)int32
//go:linkname Fn12019 github.com/mpyw/gophper-wasm/php/p270.Fn12019
func Fn12019(*base.Module,int32,int32)int32
//go:linkname Fn12021 github.com/mpyw/gophper-wasm/php/p82.Fn12021
func Fn12021(*base.Module,int32,int32)int32
//go:linkname Fn12023 github.com/mpyw/gophper-wasm/php/p243.Fn12023
func Fn12023(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn12027 github.com/mpyw/gophper-wasm/php/p156.Fn12027
func Fn12027(*base.Module,int32,int32,int32)int32
//go:linkname Fn12035 github.com/mpyw/gophper-wasm/php/p222.Fn12035
func Fn12035(*base.Module,int32,int32)int32
//go:linkname Fn12039 github.com/mpyw/gophper-wasm/php/p271.Fn12039
func Fn12039(*base.Module,int32,int32,int32)int32
//go:linkname Fn12045 github.com/mpyw/gophper-wasm/php/p240.Fn12045
func Fn12045(*base.Module,int32)int32
//go:linkname Fn12049 github.com/mpyw/gophper-wasm/php/p267.Fn12049
func Fn12049(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn12061 github.com/mpyw/gophper-wasm/php/p253.Fn12061
func Fn12061(*base.Module,int32,int32)int32
//go:linkname Fn12063 github.com/mpyw/gophper-wasm/php/p252.Fn12063
func Fn12063(*base.Module,int32,int32)
//go:linkname Fn12076 github.com/mpyw/gophper-wasm/php/p269.Fn12076
func Fn12076(*base.Module,int32,int32)
//go:linkname Fn12077 github.com/mpyw/gophper-wasm/php/p268.Fn12077
func Fn12077(*base.Module,int32)
//go:linkname Fn12079 github.com/mpyw/gophper-wasm/php/p272.Fn12079
func Fn12079(*base.Module)
//go:linkname Fn12084 github.com/mpyw/gophper-wasm/php/p272.Fn12084
func Fn12084(*base.Module,int32)
//go:linkname Fn12087 github.com/mpyw/gophper-wasm/php/p236.Fn12087
func Fn12087(*base.Module,int32)int32
//go:linkname Fn12092 github.com/mpyw/gophper-wasm/php/p229.Fn12092
func Fn12092(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn12100 github.com/mpyw/gophper-wasm/php/p233.Fn12100
func Fn12100(*base.Module,int32)int32
//go:linkname Fn12102 github.com/mpyw/gophper-wasm/php/p250.Fn12102
func Fn12102(*base.Module,int32)
//go:linkname Fn12277 github.com/mpyw/gophper-wasm/php/p150.Fn12277
func Fn12277(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn12278 github.com/mpyw/gophper-wasm/php/p259.Fn12278
func Fn12278(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn12279 github.com/mpyw/gophper-wasm/php/p272.Fn12279
func Fn12279(*base.Module)
//go:linkname Fn12284 github.com/mpyw/gophper-wasm/php/p234.Fn12284
func Fn12284(*base.Module,int32,int32,int32)int32
//go:linkname Fn12288 github.com/mpyw/gophper-wasm/php/p272.Fn12288
func Fn12288(*base.Module)
//go:linkname Fn12545 github.com/mpyw/gophper-wasm/php/p272.Fn12545
func Fn12545(*base.Module,int32)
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
//go:linkname Fn13285 github.com/mpyw/gophper-wasm/php/p242.Fn13285
func Fn13285(*base.Module,int32,int32,int32)int32
//go:linkname Fn13300 github.com/mpyw/gophper-wasm/php/p175.Fn13300
func Fn13300(*base.Module,int32,int64,int32)int32
//go:linkname Fn13301 github.com/mpyw/gophper-wasm/php/p166.Fn13301
func Fn13301(*base.Module,int32,int32)int32
//go:linkname Fn13303 github.com/mpyw/gophper-wasm/php/p163.Fn13303
func Fn13303(*base.Module,int32,int64,int32)int32
//go:linkname Fn13309 github.com/mpyw/gophper-wasm/php/p179.Fn13309
func Fn13309(*base.Module,int32,int32)int32
//go:linkname Fn13312 github.com/mpyw/gophper-wasm/php/p161.Fn13312
func Fn13312(*base.Module,int32,int64)int32
//go:linkname Fn13313 github.com/mpyw/gophper-wasm/php/p143.Fn13313
func Fn13313(*base.Module,int32)
//go:linkname Fn13315 github.com/mpyw/gophper-wasm/php/p177.Fn13315
func Fn13315(*base.Module,int32)
//go:linkname Fn13317 github.com/mpyw/gophper-wasm/php/p146.Fn13317
func Fn13317(*base.Module,int32)
//go:linkname Fn13433 github.com/mpyw/gophper-wasm/php/p240.Fn13433
func Fn13433(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn13464 github.com/mpyw/gophper-wasm/php/p24.Fn13464
func Fn13464(*base.Module)int32
//go:linkname Fn13469 github.com/mpyw/gophper-wasm/php/p219.Fn13469
func Fn13469(*base.Module,int32)
//go:linkname Fn13480 github.com/mpyw/gophper-wasm/php/p192.Fn13480
func Fn13480(*base.Module,int32,int32)
//go:linkname Fn13483 github.com/mpyw/gophper-wasm/php/p4.Fn13483
func Fn13483(*base.Module,int32,int32)int32
//go:linkname Fn13504 github.com/mpyw/gophper-wasm/php/p261.Fn13504
func Fn13504(*base.Module,int32,int32,int32)int32
//go:linkname Fn13509 github.com/mpyw/gophper-wasm/php/p271.Fn13509
func Fn13509(*base.Module)
//go:linkname Fn13573 github.com/mpyw/gophper-wasm/php/p271.Fn13573
func Fn13573(*base.Module,int32)
//go:linkname Fn13574 github.com/mpyw/gophper-wasm/php/p250.Fn13574
func Fn13574(*base.Module,int32,int32,int32)int32
//go:linkname Fn13580 github.com/mpyw/gophper-wasm/php/p191.Fn13580
func Fn13580(*base.Module,int32,int32,int32)int32
//go:linkname Fn13593 github.com/mpyw/gophper-wasm/php/p252.Fn13593
func Fn13593(*base.Module,int32)
//go:linkname Fn13596 github.com/mpyw/gophper-wasm/php/p232.Fn13596
func Fn13596(*base.Module,int32)
//go:linkname Fn13598 github.com/mpyw/gophper-wasm/php/p265.Fn13598
func Fn13598(*base.Module,int32,int32)
//go:linkname Fn13639 github.com/mpyw/gophper-wasm/php/p166.Fn13639
func Fn13639(*base.Module,int32,int32)int64
//go:linkname Fn13641 github.com/mpyw/gophper-wasm/php/p182.Fn13641
func Fn13641(*base.Module,int32,int32)int64
//go:linkname Fn13652 github.com/mpyw/gophper-wasm/php/p270.Fn13652
func Fn13652(*base.Module,float64)
//go:linkname Fn13653 github.com/mpyw/gophper-wasm/php/p270.Fn13653
func Fn13653(*base.Module,float64)
//go:linkname Fn13655 github.com/mpyw/gophper-wasm/php/p178.Fn13655
func Fn13655(*base.Module,int32)int32
//go:linkname Fn13659 github.com/mpyw/gophper-wasm/php/p267.Fn13659
func Fn13659(*base.Module,int32,int32,int32)
//go:linkname Fn13668 github.com/mpyw/gophper-wasm/php/p246.Fn13668
func Fn13668(*base.Module,int32)int32
//go:linkname Fn13740 github.com/mpyw/gophper-wasm/php/p271.Fn13740
func Fn13740(*base.Module)
//go:linkname Fn13743 github.com/mpyw/gophper-wasm/php/p249.Fn13743
func Fn13743(*base.Module,int32,int32,int32)int32
//go:linkname Fn13747 github.com/mpyw/gophper-wasm/php/p270.Fn13747
func Fn13747(*base.Module,int32,int32,int32)
//go:linkname Fn13749 github.com/mpyw/gophper-wasm/php/p145.Fn13749
func Fn13749(*base.Module,int32,int32,int32)int32
//go:linkname Fn13752 github.com/mpyw/gophper-wasm/php/p272.Fn13752
func Fn13752(*base.Module,int32,int32)
//go:linkname Fn13772 github.com/mpyw/gophper-wasm/php/p271.Fn13772
func Fn13772(*base.Module,int32)int64
//go:linkname Fn13785 github.com/mpyw/gophper-wasm/php/p263.Fn13785
func Fn13785(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn13802 github.com/mpyw/gophper-wasm/php/p269.Fn13802
func Fn13802(*base.Module,int32)
//go:linkname Fn13803 github.com/mpyw/gophper-wasm/php/p257.Fn13803
func Fn13803(*base.Module,int32)
//go:linkname Fn13804 github.com/mpyw/gophper-wasm/php/p256.Fn13804
func Fn13804(*base.Module,int32)
//go:linkname Fn13807 github.com/mpyw/gophper-wasm/php/p253.Fn13807
func Fn13807(*base.Module,int32)
//go:linkname Fn13870 github.com/mpyw/gophper-wasm/php/p268.Fn13870
func Fn13870(*base.Module,int32,int32,int32)
//go:linkname Fn13876 github.com/mpyw/gophper-wasm/php/p249.Fn13876
func Fn13876(*base.Module,int32,int32,int32)
//go:linkname Fn13927 github.com/mpyw/gophper-wasm/php/p265.Fn13927
func Fn13927(*base.Module,int32,int32,int32)
//go:linkname Fn14022 github.com/mpyw/gophper-wasm/php/p251.Fn14022
func Fn14022(*base.Module,int32,int32,int32)int32
//go:linkname Fn14042 github.com/mpyw/gophper-wasm/php/p200.Fn14042
func Fn14042(*base.Module,int32)int32
//go:linkname Fn14101 github.com/mpyw/gophper-wasm/php/p226.Fn14101
func Fn14101(*base.Module,int32,int32)int32
//go:linkname Fn14106 github.com/mpyw/gophper-wasm/php/p246.Fn14106
func Fn14106(*base.Module,int32,int32)int32
//go:linkname Fn14112 github.com/mpyw/gophper-wasm/php/p270.Fn14112
func Fn14112(*base.Module,int32,int32,int32)int32
//go:linkname Fn14149 github.com/mpyw/gophper-wasm/php/p271.Fn14149
func Fn14149(*base.Module,int32)
//go:linkname Fn14151 github.com/mpyw/gophper-wasm/php/p273.Fn14151
func Fn14151(*base.Module)
//go:linkname Fn14153 github.com/mpyw/gophper-wasm/php/p267.Fn14153
func Fn14153(*base.Module,int32,int32)
//go:linkname Fn14154 github.com/mpyw/gophper-wasm/php/p152.Fn14154
func Fn14154(*base.Module,int32,int32,int32,int32)
//go:linkname Fn14160 github.com/mpyw/gophper-wasm/php/p271.Fn14160
func Fn14160(*base.Module,int32)
//go:linkname Fn14172 github.com/mpyw/gophper-wasm/php/p253.Fn14172
func Fn14172(*base.Module,int32,int32)int32
//go:linkname Fn14205 github.com/mpyw/gophper-wasm/php/p162.Fn14205
func Fn14205(*base.Module,int32,int32,int32)
//go:linkname Fn14339 github.com/mpyw/gophper-wasm/php/p236.Fn14339
func Fn14339(*base.Module)
//go:linkname Fn14365 github.com/mpyw/gophper-wasm/php/p271.Fn14365
func Fn14365(*base.Module,int32,int32)
//go:linkname Fn14367 github.com/mpyw/gophper-wasm/php/p272.Fn14367
func Fn14367(*base.Module,int32)int32
//go:linkname Fn14370 github.com/mpyw/gophper-wasm/php/p259.Fn14370
func Fn14370(*base.Module,int32,int32,int32)int32
//go:linkname Fn14413 github.com/mpyw/gophper-wasm/php/p33.Fn14413
func Fn14413(*base.Module,int32)int32
//go:linkname Fn14453 github.com/mpyw/gophper-wasm/php/p266.Fn14453
func Fn14453(*base.Module,int32,int32)int32
//go:linkname Fn14786 github.com/mpyw/gophper-wasm/php/p161.Fn14786
func Fn14786(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn14788 github.com/mpyw/gophper-wasm/php/p142.Fn14788
func Fn14788(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn14789 github.com/mpyw/gophper-wasm/php/p178.Fn14789
func Fn14789(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn14790 github.com/mpyw/gophper-wasm/php/p266.Fn14790
func Fn14790(*base.Module,int32,int32,int32)int32
//go:linkname Fn14791 github.com/mpyw/gophper-wasm/php/p143.Fn14791
func Fn14791(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn14838 github.com/mpyw/gophper-wasm/php/p174.Fn14838
func Fn14838(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn15062 github.com/mpyw/gophper-wasm/php/p246.Fn15062
func Fn15062(*base.Module,int32,int32)int32
//go:linkname Fn15064 github.com/mpyw/gophper-wasm/php/p28.Fn15064
func Fn15064(*base.Module,int32)int32
//go:linkname Fn15065 github.com/mpyw/gophper-wasm/php/p252.Fn15065
func Fn15065(*base.Module,int32)int32
//go:linkname Fn15071 github.com/mpyw/gophper-wasm/php/p247.Fn15071
func Fn15071(*base.Module,int32,int32,int32)int32
//go:linkname Fn15102 github.com/mpyw/gophper-wasm/php/p271.Fn15102
func Fn15102(*base.Module,int32,int32,int32)int32
//go:linkname Fn15124 github.com/mpyw/gophper-wasm/php/p266.Fn15124
func Fn15124(*base.Module,int32)int32
//go:linkname Fn15129 github.com/mpyw/gophper-wasm/php/p262.Fn15129
func Fn15129(*base.Module,int32)
//go:linkname Fn15204 github.com/mpyw/gophper-wasm/php/p236.Fn15204
func Fn15204(*base.Module,int32,int32,int32)int32
//go:linkname Fn15359 github.com/mpyw/gophper-wasm/php/p98.Fn15359
func Fn15359(*base.Module,int32)
//go:linkname Fn15378 github.com/mpyw/gophper-wasm/php/p208.Fn15378
func Fn15378(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn15379 github.com/mpyw/gophper-wasm/php/p246.Fn15379
func Fn15379(*base.Module,int32,int32,int32)int32
//go:linkname Fn15399 github.com/mpyw/gophper-wasm/php/p214.Fn15399
func Fn15399(*base.Module,int32,int32)int32
//go:linkname Fn15433 github.com/mpyw/gophper-wasm/php/p270.Fn15433
func Fn15433(*base.Module,int32,int32)int32
//go:linkname Fn15470 github.com/mpyw/gophper-wasm/php/p271.Fn15470
func Fn15470(*base.Module,int32)int32
//go:linkname Fn15548 github.com/mpyw/gophper-wasm/php/p259.Fn15548
func Fn15548(*base.Module,int32)
//go:linkname Fn15577 github.com/mpyw/gophper-wasm/php/p263.Fn15577
func Fn15577(*base.Module,int32,int32)int32
//go:linkname Fn15578 github.com/mpyw/gophper-wasm/php/p261.Fn15578
func Fn15578(*base.Module,int32)int32
//go:linkname Fn15590 github.com/mpyw/gophper-wasm/php/p238.Fn15590
func Fn15590(*base.Module,int32,int32,int32)int32
//go:linkname Fn15591 github.com/mpyw/gophper-wasm/php/p234.Fn15591
func Fn15591(*base.Module,int32,int32,int32)int32
//go:linkname Fn15592 github.com/mpyw/gophper-wasm/php/p236.Fn15592
func Fn15592(*base.Module,int32,int32)int32
//go:linkname Fn15708 github.com/mpyw/gophper-wasm/php/p194.Fn15708
func Fn15708(*base.Module,int32,int32)int32
//go:linkname Fn15716 github.com/mpyw/gophper-wasm/php/p161.Fn15716
func Fn15716(*base.Module,int32)
//go:linkname Fn15737 github.com/mpyw/gophper-wasm/php/p183.Fn15737
func Fn15737(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn15790 github.com/mpyw/gophper-wasm/php/p234.Fn15790
func Fn15790(*base.Module,int32)
//go:linkname Fn15894 github.com/mpyw/gophper-wasm/php/p188.Fn15894
func Fn15894(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn15903 github.com/mpyw/gophper-wasm/php/p164.Fn15903
func Fn15903(*base.Module,int32,int32,int32)
//go:linkname Fn16142 github.com/mpyw/gophper-wasm/php/p232.Fn16142
func Fn16142(*base.Module,int32)
//go:linkname Fn16650 github.com/mpyw/gophper-wasm/php/p269.Fn16650
func Fn16650(*base.Module,int32)int32
//go:linkname Fn16670 github.com/mpyw/gophper-wasm/php/p270.Fn16670
func Fn16670(*base.Module,int32)int32
//go:linkname Fn16699 github.com/mpyw/gophper-wasm/php/p270.Fn16699
func Fn16699(*base.Module,int32,int32,int32)
//go:linkname Fn16899 github.com/mpyw/gophper-wasm/php/p256.Fn16899
func Fn16899(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn16925 github.com/mpyw/gophper-wasm/php/p93.Fn16925
func Fn16925(*base.Module,int32)int32
//go:linkname Fn16951 github.com/mpyw/gophper-wasm/php/p254.Fn16951
func Fn16951(*base.Module,int32)int32
//go:linkname Fn17049 github.com/mpyw/gophper-wasm/php/p250.Fn17049
func Fn17049(*base.Module,int32,int32,int32)int32
//go:linkname Fn17099 github.com/mpyw/gophper-wasm/php/p268.Fn17099
func Fn17099(*base.Module,int32)int32
//go:linkname Fn17172 github.com/mpyw/gophper-wasm/php/p272.Fn17172
func Fn17172(*base.Module,int32,int32)int32
//go:linkname Fn17173 github.com/mpyw/gophper-wasm/php/p272.Fn17173
func Fn17173(*base.Module,int32)
//go:linkname Fn17210 github.com/mpyw/gophper-wasm/php/p268.Fn17210
func Fn17210(*base.Module,int32,int32,int32)int32
//go:linkname Fn17281 github.com/mpyw/gophper-wasm/php/p269.Fn17281
func Fn17281(*base.Module,int32)int32
//go:linkname Fn17285 github.com/mpyw/gophper-wasm/php/p220.Fn17285
func Fn17285(*base.Module,int32)
//go:linkname Fn17286 github.com/mpyw/gophper-wasm/php/p240.Fn17286
func Fn17286(*base.Module,int32)
//go:linkname Fn17288 github.com/mpyw/gophper-wasm/php/p171.Fn17288
func Fn17288(*base.Module,int32)int32
//go:linkname Fn17317 github.com/mpyw/gophper-wasm/php/p272.Fn17317
func Fn17317(*base.Module,int32,int32,int32)int32
//go:linkname Fn17320 github.com/mpyw/gophper-wasm/php/p209.Fn17320
func Fn17320(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn17376 github.com/mpyw/gophper-wasm/php/p233.Fn17376
func Fn17376(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn17549 github.com/mpyw/gophper-wasm/php/p262.Fn17549
func Fn17549(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32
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
//go:linkname Fn17934 github.com/mpyw/gophper-wasm/php/p265.Fn17934
func Fn17934(*base.Module)int32
//go:linkname Fn17935 github.com/mpyw/gophper-wasm/php/p262.Fn17935
func Fn17935(*base.Module)int32
//go:linkname Fn18383 github.com/mpyw/gophper-wasm/php/p257.Fn18383
func Fn18383(*base.Module,int32)int32
//go:linkname Fn18418 github.com/mpyw/gophper-wasm/php/p228.Fn18418
func Fn18418(*base.Module,int32)
//go:linkname Fn18439 github.com/mpyw/gophper-wasm/php/p270.Fn18439
func Fn18439(*base.Module,int32,int32)
//go:linkname Fn18474 github.com/mpyw/gophper-wasm/php/p273.Fn18474
func Fn18474(*base.Module,int32)int32
//go:linkname Fn18562 github.com/mpyw/gophper-wasm/php/p258.Fn18562
func Fn18562(*base.Module,int32,int32)int32
//go:linkname Fn18564 github.com/mpyw/gophper-wasm/php/p182.Fn18564
func Fn18564(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn18566 github.com/mpyw/gophper-wasm/php/p256.Fn18566
func Fn18566(*base.Module)int32
//go:linkname Fn18570 github.com/mpyw/gophper-wasm/php/p265.Fn18570
func Fn18570(*base.Module,int32)
//go:linkname Fn18720 github.com/mpyw/gophper-wasm/php/p266.Fn18720
func Fn18720(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn18722 github.com/mpyw/gophper-wasm/php/p237.Fn18722
func Fn18722(*base.Module,int32,int32)int32
//go:linkname Fn18759 github.com/mpyw/gophper-wasm/php/p271.Fn18759
func Fn18759(*base.Module,int32)
//go:linkname Fn18826 github.com/mpyw/gophper-wasm/php/p74.Fn18826
func Fn18826(*base.Module,int32,int32,int32)int32
//go:linkname Fn18827 github.com/mpyw/gophper-wasm/php/p74.Fn18827
func Fn18827(*base.Module,int32,int32,int32)int32
//go:linkname Fn18829 github.com/mpyw/gophper-wasm/php/p267.Fn18829
func Fn18829(*base.Module,int32,int32,int32)
//go:linkname Fn18831 github.com/mpyw/gophper-wasm/php/p265.Fn18831
func Fn18831(*base.Module,int32,int32,int32,int32)
//go:linkname Fn18914 github.com/mpyw/gophper-wasm/php/p270.Fn18914
func Fn18914(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn18929 github.com/mpyw/gophper-wasm/php/p272.Fn18929
func Fn18929(*base.Module,int32,int32)int32
//go:linkname Fn19026 github.com/mpyw/gophper-wasm/php/p272.Fn19026
func Fn19026(*base.Module)int32
//go:linkname Fn19282 github.com/mpyw/gophper-wasm/php/p243.Fn19282
func Fn19282(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn19396 github.com/mpyw/gophper-wasm/php/p166.Fn19396
func Fn19396(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn19399 github.com/mpyw/gophper-wasm/php/p263.Fn19399
func Fn19399(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn20000 github.com/mpyw/gophper-wasm/php/p201.Fn20000
func Fn20000(*base.Module,int32,int32)int32
//go:linkname Fn20070 github.com/mpyw/gophper-wasm/php/p264.Fn20070
func Fn20070(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn22847 github.com/mpyw/gophper-wasm/php/p25.Fn22847
func Fn22847(*base.Module,int32,int32,int32)
//go:linkname Fn22857 github.com/mpyw/gophper-wasm/php/p25.Fn22857
func Fn22857(*base.Module)int32
//go:linkname Fn22859 github.com/mpyw/gophper-wasm/php/p226.Fn22859
func Fn22859(*base.Module,int64)int32
//go:linkname Fn22861 github.com/mpyw/gophper-wasm/php/p217.Fn22861
func Fn22861(*base.Module,int32,int64)int32
//go:linkname Fn22866 github.com/mpyw/gophper-wasm/php/p25.Fn22866
func Fn22866(*base.Module,int32,int32)int32
//go:linkname Fn22870 github.com/mpyw/gophper-wasm/php/p213.Fn22870
func Fn22870(*base.Module,int32,int32)int64
//go:linkname Fn22878 github.com/mpyw/gophper-wasm/php/p264.Fn22878
func Fn22878(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn22906 github.com/mpyw/gophper-wasm/php/p230.Fn22906
func Fn22906(*base.Module,int32)
//go:linkname Fn22907 github.com/mpyw/gophper-wasm/php/p252.Fn22907
func Fn22907(*base.Module,int32)int32
//go:linkname Fn22913 github.com/mpyw/gophper-wasm/php/p25.Fn22913
func Fn22913(*base.Module,int32,int32,int32)
//go:linkname Fn22952 github.com/mpyw/gophper-wasm/php/p264.Fn22952
func Fn22952(*base.Module,int32)int32
//go:linkname Fn22983 github.com/mpyw/gophper-wasm/php/p272.Fn22983
func Fn22983(*base.Module,int32,int32)int32
//go:linkname Fn23054 github.com/mpyw/gophper-wasm/php/p25.Fn23054
func Fn23054(*base.Module,int32,int64)int32
//go:linkname Fn23061 github.com/mpyw/gophper-wasm/php/p61.Fn23061
func Fn23061(*base.Module,int32,int32)
//go:linkname Fn23095 github.com/mpyw/gophper-wasm/php/p126.Fn23095
func Fn23095(*base.Module,int32,int32,int32)int32
//go:linkname Fn23198 github.com/mpyw/gophper-wasm/php/p217.Fn23198
func Fn23198(*base.Module,int32,int32)int32
//go:linkname Fn23266 github.com/mpyw/gophper-wasm/php/p134.Fn23266
func Fn23266(*base.Module,int32,int32,int32)int32
//go:linkname Fn23282 github.com/mpyw/gophper-wasm/php/p215.Fn23282
func Fn23282(*base.Module,int32,int64)int32
//go:linkname Fn23297 github.com/mpyw/gophper-wasm/php/p232.Fn23297
func Fn23297(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn23302 github.com/mpyw/gophper-wasm/php/p186.Fn23302
func Fn23302(*base.Module,int32,int32,int32)int32
//go:linkname Fn23400 github.com/mpyw/gophper-wasm/php/p201.Fn23400
func Fn23400(*base.Module,int32,int32)int32
//go:linkname Fn23516 github.com/mpyw/gophper-wasm/php/p196.Fn23516
func Fn23516(*base.Module,int32,int32,int32)int32
//go:linkname Fn24032 github.com/mpyw/gophper-wasm/php/p234.Fn24032
func Fn24032(*base.Module,int32,int32,int32)
//go:linkname Fn24085 github.com/mpyw/gophper-wasm/php/p187.Fn24085
func Fn24085(*base.Module,int32,int32)
//go:linkname Fn24092 github.com/mpyw/gophper-wasm/php/p186.Fn24092
func Fn24092(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn24099 github.com/mpyw/gophper-wasm/php/p61.Fn24099
func Fn24099(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn24204 github.com/mpyw/gophper-wasm/php/p199.Fn24204
func Fn24204(*base.Module,int32)
//go:linkname Fn24206 github.com/mpyw/gophper-wasm/php/p232.Fn24206
func Fn24206(*base.Module,int32)int32
//go:linkname Fn24207 github.com/mpyw/gophper-wasm/php/p118.Fn24207
func Fn24207(*base.Module,int32)int32
//go:linkname Fn24281 github.com/mpyw/gophper-wasm/php/p251.Fn24281
func Fn24281(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn24283 github.com/mpyw/gophper-wasm/php/p252.Fn24283
func Fn24283(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn24486 github.com/mpyw/gophper-wasm/php/p257.Fn24486
func Fn24486(*base.Module,int32,int32,int32)
//go:linkname Fn24489 github.com/mpyw/gophper-wasm/php/p265.Fn24489
func Fn24489(*base.Module,int32,int32,int32)
//go:linkname Fn24495 github.com/mpyw/gophper-wasm/php/p261.Fn24495
func Fn24495(*base.Module,int32,int32,int32)
//go:linkname Fn24498 github.com/mpyw/gophper-wasm/php/p261.Fn24498
func Fn24498(*base.Module,int32,int32,int32)
//go:linkname Fn24499 github.com/mpyw/gophper-wasm/php/p261.Fn24499
func Fn24499(*base.Module,int32,int32,int32)
//go:linkname Fn24502 github.com/mpyw/gophper-wasm/php/p261.Fn24502
func Fn24502(*base.Module,int32,int32,int32)
//go:linkname Fn24833 github.com/mpyw/gophper-wasm/php/p270.Fn24833
func Fn24833(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn25027 github.com/mpyw/gophper-wasm/php/p266.Fn25027
func Fn25027(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn25138 github.com/mpyw/gophper-wasm/php/p272.Fn25138
func Fn25138(*base.Module,int32)
//go:linkname Fn25149 github.com/mpyw/gophper-wasm/php/p240.Fn25149
func Fn25149(*base.Module,int32,int32)int32
//go:linkname Fn25192 github.com/mpyw/gophper-wasm/php/p272.Fn25192
func Fn25192(*base.Module,int32,int32)int32
//go:linkname Fn25211 github.com/mpyw/gophper-wasm/php/p211.Fn25211
func Fn25211(*base.Module,int32,int32)int32
//go:linkname Fn25212 github.com/mpyw/gophper-wasm/php/p156.Fn25212
func Fn25212(*base.Module,int32,int32,int32,int64,int32)int32
//go:linkname Fn25213 github.com/mpyw/gophper-wasm/php/p245.Fn25213
func Fn25213(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn25714 github.com/mpyw/gophper-wasm/php/p259.Fn25714
func Fn25714(*base.Module,int32,int32,int32)int32
//go:linkname Fn25721 github.com/mpyw/gophper-wasm/php/p217.Fn25721
func Fn25721(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn25722 github.com/mpyw/gophper-wasm/php/p219.Fn25722
func Fn25722(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn25725 github.com/mpyw/gophper-wasm/php/p271.Fn25725
func Fn25725(*base.Module,int32,int32)int32
//go:linkname Fn26098 github.com/mpyw/gophper-wasm/php/p268.Fn26098
func Fn26098(*base.Module,int32,int32,int32,int32)
//go:linkname Fn30786 github.com/mpyw/gophper-wasm/php/p248.Fn30786
func Fn30786(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn31597 github.com/mpyw/gophper-wasm/php/p265.Fn31597
func Fn31597(*base.Module,int32)
//go:linkname Fn31598 github.com/mpyw/gophper-wasm/php/p269.Fn31598
func Fn31598(*base.Module,int32,int32)int32
//go:linkname Fn31599 github.com/mpyw/gophper-wasm/php/p259.Fn31599
func Fn31599(*base.Module,int32,int32)int32
//go:linkname Fn31601 github.com/mpyw/gophper-wasm/php/p250.Fn31601
func Fn31601(*base.Module,int32,int32)int32
//go:linkname Fn31995 github.com/mpyw/gophper-wasm/php/p153.Fn31995
func Fn31995(*base.Module,int32,int32,int32,int32)
//go:linkname Fn32234 github.com/mpyw/gophper-wasm/php/p272.Fn32234
func Fn32234(*base.Module,int32)int32
//go:linkname Fn32795 github.com/mpyw/gophper-wasm/php/p270.Fn32795
func Fn32795(*base.Module,int32,int32,int32)
//go:linkname Fn34231 github.com/mpyw/gophper-wasm/php/p178.Fn34231
func Fn34231(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn35272 github.com/mpyw/gophper-wasm/php/p242.Fn35272
func Fn35272(*base.Module,int32,int32,int32)
//go:linkname Fn35502 github.com/mpyw/gophper-wasm/php/p167.Fn35502
func Fn35502(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn35518 github.com/mpyw/gophper-wasm/php/p152.Fn35518
func Fn35518(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn35521 github.com/mpyw/gophper-wasm/php/p267.Fn35521
func Fn35521(*base.Module,int32)int32
//go:linkname Fn35527 github.com/mpyw/gophper-wasm/php/p268.Fn35527
func Fn35527(*base.Module,int32,int32)int32
//go:linkname Fn35531 github.com/mpyw/gophper-wasm/php/p271.Fn35531
func Fn35531(*base.Module,int32,int32)int32
//go:linkname Fn35558 github.com/mpyw/gophper-wasm/php/p264.Fn35558
func Fn35558(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn35641 github.com/mpyw/gophper-wasm/php/p256.Fn35641
func Fn35641(*base.Module,int32)
//go:linkname Fn35666 github.com/mpyw/gophper-wasm/php/p6.Fn35666
func Fn35666(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn35668 github.com/mpyw/gophper-wasm/php/p6.Fn35668
func Fn35668(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn35679 github.com/mpyw/gophper-wasm/php/p6.Fn35679
func Fn35679(*base.Module,int32,int32,int32)int32
//go:linkname Fn35781 github.com/mpyw/gophper-wasm/php/p266.Fn35781
func Fn35781(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn35789 github.com/mpyw/gophper-wasm/php/p248.Fn35789
func Fn35789(*base.Module,int32)int32
//go:linkname Fn35792 github.com/mpyw/gophper-wasm/php/p270.Fn35792
func Fn35792(*base.Module,int32)int64
//go:linkname Fn35809 github.com/mpyw/gophper-wasm/php/p107.Fn35809
func Fn35809(*base.Module,int32,int64,int32)int32
//go:linkname Fn36594 github.com/mpyw/gophper-wasm/php/p227.Fn36594
func Fn36594(*base.Module,int32,int32)
//go:linkname Fn36602 github.com/mpyw/gophper-wasm/php/p271.Fn36602
func Fn36602(*base.Module,int32)int32
//go:linkname Fn36614 github.com/mpyw/gophper-wasm/php/p239.Fn36614
func Fn36614(*base.Module,int32)
//go:linkname Fn36628 github.com/mpyw/gophper-wasm/php/p245.Fn36628
func Fn36628(*base.Module,int32)
//go:linkname Fn36648 github.com/mpyw/gophper-wasm/php/p148.Fn36648
func Fn36648(*base.Module,int32)int32
//go:linkname Fn36653 github.com/mpyw/gophper-wasm/php/p263.Fn36653
func Fn36653(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn36676 github.com/mpyw/gophper-wasm/php/p265.Fn36676
func Fn36676(*base.Module,int32,int32)int32
//go:linkname Fn36712 github.com/mpyw/gophper-wasm/php/p227.Fn36712
func Fn36712(*base.Module,int32,int32,int32,int64)int32
//go:linkname Fn36713 github.com/mpyw/gophper-wasm/php/p265.Fn36713
func Fn36713(*base.Module,int32,int32,int32)
//go:linkname Fn36728 github.com/mpyw/gophper-wasm/php/p214.Fn36728
func Fn36728(*base.Module,int32,int32,int32)int32
//go:linkname Fn36730 github.com/mpyw/gophper-wasm/php/p267.Fn36730
func Fn36730(*base.Module,int32)int32
//go:linkname Fn36746 github.com/mpyw/gophper-wasm/php/p267.Fn36746
func Fn36746(*base.Module,int32,int32)
//go:linkname Fn37099 github.com/mpyw/gophper-wasm/php/p235.Fn37099
func Fn37099(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn37104 github.com/mpyw/gophper-wasm/php/p261.Fn37104
func Fn37104(*base.Module,int32,int32,int32)int32
//go:linkname Fn37138 github.com/mpyw/gophper-wasm/php/p182.Fn37138
func Fn37138(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn37183 github.com/mpyw/gophper-wasm/php/p172.Fn37183
func Fn37183(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn37191 github.com/mpyw/gophper-wasm/php/p63.Fn37191
func Fn37191(*base.Module,int32,int32,int32,int32)
//go:linkname Fn37243 github.com/mpyw/gophper-wasm/php/p63.Fn37243
func Fn37243(*base.Module,int32,int32,int32,int32)
//go:linkname Fn37838 github.com/mpyw/gophper-wasm/php/p272.Fn37838
func Fn37838(*base.Module,int32)int32
//go:linkname Fn37851 github.com/mpyw/gophper-wasm/php/p184.Fn37851
func Fn37851(*base.Module,int32,int32)int32
//go:linkname Fn37923 github.com/mpyw/gophper-wasm/php/p24.Fn37923
func Fn37923(*base.Module,int32)int32
//go:linkname Fn37934 github.com/mpyw/gophper-wasm/php/p253.Fn37934
func Fn37934(*base.Module,int32,int32)int32
//go:linkname Fn37972 github.com/mpyw/gophper-wasm/php/p173.Fn37972
func Fn37972(*base.Module,int32,int32,int32,int32)
//go:linkname Fn37982 github.com/mpyw/gophper-wasm/php/p223.Fn37982
func Fn37982(*base.Module,int32,int32,int32)int32
//go:linkname Fn37983 github.com/mpyw/gophper-wasm/php/p267.Fn37983
func Fn37983(*base.Module,int32,int32,int32)int32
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
//go:linkname Fn38005 github.com/mpyw/gophper-wasm/php/p247.Fn38005
func Fn38005(*base.Module,int32,int32)int32
//go:linkname Fn38006 github.com/mpyw/gophper-wasm/php/p139.Fn38006
func Fn38006(*base.Module,int32,int32)int32
//go:linkname Fn38022 github.com/mpyw/gophper-wasm/php/p67.Fn38022
func Fn38022(*base.Module,int32)int32
//go:linkname Fn38023 github.com/mpyw/gophper-wasm/php/p130.Fn38023
func Fn38023(*base.Module,int32)
//go:linkname Fn38025 github.com/mpyw/gophper-wasm/php/p155.Fn38025
func Fn38025(*base.Module,int32,int32)int32
