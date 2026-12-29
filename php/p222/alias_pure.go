//go:build !arm64 && !amd64

package p222
import(base"github.com/mpyw/gophper-wasm/php/base"
_"unsafe"
)
//go:linkname Fn167 github.com/mpyw/gophper-wasm/php/p79.Fn167
func Fn167(*base.Module,int32,int32)int32
//go:linkname Fn187 github.com/mpyw/gophper-wasm/php/p174.Fn187
func Fn187(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn743 github.com/mpyw/gophper-wasm/php/p261.Fn743
func Fn743(*base.Module,int32,int32,int32,int32)
//go:linkname Fn914 github.com/mpyw/gophper-wasm/php/p238.Fn914
func Fn914(*base.Module,int32,int32,int64)int32
//go:linkname Fn934 github.com/mpyw/gophper-wasm/php/p268.Fn934
func Fn934(*base.Module)int64
//go:linkname Fn1136 github.com/mpyw/gophper-wasm/php/p201.Fn1136
func Fn1136(*base.Module,int32,int32)
//go:linkname Fn1191 github.com/mpyw/gophper-wasm/php/p236.Fn1191
func Fn1191(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn1428 github.com/mpyw/gophper-wasm/php/p268.Fn1428
func Fn1428(*base.Module,int32,int32)
//go:linkname Fn1707 github.com/mpyw/gophper-wasm/php/p209.Fn1707
func Fn1707(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn1708 github.com/mpyw/gophper-wasm/php/p131.Fn1708
func Fn1708(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn1735 github.com/mpyw/gophper-wasm/php/p187.Fn1735
func Fn1735(*base.Module,int32,int32,int32)
//go:linkname Fn1890 github.com/mpyw/gophper-wasm/php/p271.Fn1890
func Fn1890(*base.Module,int32)
//go:linkname Fn1892 github.com/mpyw/gophper-wasm/php/p240.Fn1892
func Fn1892(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn3096 github.com/mpyw/gophper-wasm/php/p266.Fn3096
func Fn3096(*base.Module,int32)
//go:linkname Fn3104 github.com/mpyw/gophper-wasm/php/p272.Fn3104
func Fn3104(*base.Module,int32,int32)
//go:linkname Fn3747 github.com/mpyw/gophper-wasm/php/p273.Fn3747
func Fn3747(*base.Module)int32
//go:linkname Fn3767 github.com/mpyw/gophper-wasm/php/p273.Fn3767
func Fn3767(*base.Module)int32
//go:linkname Fn3768 github.com/mpyw/gophper-wasm/php/p261.Fn3768
func Fn3768(*base.Module,int32,int32)int32
//go:linkname Fn3770 github.com/mpyw/gophper-wasm/php/p267.Fn3770
func Fn3770(*base.Module,int32)int32
//go:linkname Fn3776 github.com/mpyw/gophper-wasm/php/p261.Fn3776
func Fn3776(*base.Module,int32,int32)int32
//go:linkname Fn3778 github.com/mpyw/gophper-wasm/php/p267.Fn3778
func Fn3778(*base.Module,int32,int32)int32
//go:linkname Fn3807 github.com/mpyw/gophper-wasm/php/p241.Fn3807
func Fn3807(*base.Module,int32)
//go:linkname Fn3831 github.com/mpyw/gophper-wasm/php/p272.Fn3831
func Fn3831(*base.Module,int32)
//go:linkname Fn5089 github.com/mpyw/gophper-wasm/php/p270.Fn5089
func Fn5089(*base.Module,int32,int32,int32)
//go:linkname Fn5134 github.com/mpyw/gophper-wasm/php/p271.Fn5134
func Fn5134(*base.Module,int32,int32,int32)
//go:linkname Fn5136 github.com/mpyw/gophper-wasm/php/p271.Fn5136
func Fn5136(*base.Module,int32,int32,int32)
//go:linkname Fn5171 github.com/mpyw/gophper-wasm/php/p227.Fn5171
func Fn5171(*base.Module,int32,int32)int32
//go:linkname Fn5182 github.com/mpyw/gophper-wasm/php/p88.Fn5182
func Fn5182(*base.Module,int32,int32,int32,int32)
//go:linkname Fn5203 github.com/mpyw/gophper-wasm/php/p270.Fn5203
func Fn5203(*base.Module)
//go:linkname Fn6483 github.com/mpyw/gophper-wasm/php/p164.Fn6483
func Fn6483(*base.Module,int32,int32,int32,int32)
//go:linkname Fn6484 github.com/mpyw/gophper-wasm/php/p198.Fn6484
func Fn6484(*base.Module,int32,int32,int32)
//go:linkname Fn6487 github.com/mpyw/gophper-wasm/php/p38.Fn6487
func Fn6487(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn6501 github.com/mpyw/gophper-wasm/php/p217.Fn6501
func Fn6501(*base.Module,int32,int32)int32
//go:linkname Fn6521 github.com/mpyw/gophper-wasm/php/p250.Fn6521
func Fn6521(*base.Module,int32,int64)
//go:linkname Fn6523 github.com/mpyw/gophper-wasm/php/p255.Fn6523
func Fn6523(*base.Module,int32,int32,int32)
//go:linkname Fn6524 github.com/mpyw/gophper-wasm/php/p272.Fn6524
func Fn6524(*base.Module,int32,int32)
//go:linkname Fn6526 github.com/mpyw/gophper-wasm/php/p256.Fn6526
func Fn6526(*base.Module,int32,int32,int32,int32)
//go:linkname Fn6554 github.com/mpyw/gophper-wasm/php/p215.Fn6554
func Fn6554(*base.Module,int32,int64,int32,int32)int32
//go:linkname Fn6675 github.com/mpyw/gophper-wasm/php/p246.Fn6675
func Fn6675(*base.Module,int32,int64)
//go:linkname Fn7798 github.com/mpyw/gophper-wasm/php/p230.Fn7798
func Fn7798(*base.Module,int32,int32)int32
//go:linkname Fn7834 github.com/mpyw/gophper-wasm/php/p270.Fn7834
func Fn7834(*base.Module,int32,int32,int32)
//go:linkname Fn7880 github.com/mpyw/gophper-wasm/php/p251.Fn7880
func Fn7880(*base.Module,int32)
//go:linkname Fn8125 github.com/mpyw/gophper-wasm/php/p212.Fn8125
func Fn8125(*base.Module,int32)int32
//go:linkname Fn8864 github.com/mpyw/gophper-wasm/php/p89.Fn8864
func Fn8864(*base.Module,int32,int32,int32)
//go:linkname Fn9069 github.com/mpyw/gophper-wasm/php/p173.Fn9069
func Fn9069(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn9432 github.com/mpyw/gophper-wasm/php/p254.Fn9432
func Fn9432(*base.Module)int32
//go:linkname Fn9433 github.com/mpyw/gophper-wasm/php/p170.Fn9433
func Fn9433(*base.Module,int32)
//go:linkname Fn9439 github.com/mpyw/gophper-wasm/php/p255.Fn9439
func Fn9439(*base.Module,int32)int32
//go:linkname Fn9440 github.com/mpyw/gophper-wasm/php/p253.Fn9440
func Fn9440(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn9591 github.com/mpyw/gophper-wasm/php/p264.Fn9591
func Fn9591(*base.Module,int32,int32)int32
//go:linkname Fn9701 github.com/mpyw/gophper-wasm/php/p200.Fn9701
func Fn9701(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn10898 github.com/mpyw/gophper-wasm/php/p70.Fn10898
func Fn10898(*base.Module,int32,int32,int32,int32)
//go:linkname Fn10965 github.com/mpyw/gophper-wasm/php/p133.Fn10965
func Fn10965(*base.Module,int32,int32)int32
//go:linkname Fn11161 github.com/mpyw/gophper-wasm/php/p229.Fn11161
func Fn11161(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11192 github.com/mpyw/gophper-wasm/php/p266.Fn11192
func Fn11192(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn11207 github.com/mpyw/gophper-wasm/php/p153.Fn11207
func Fn11207(*base.Module,int32,int32)int32
//go:linkname Fn11274 github.com/mpyw/gophper-wasm/php/p230.Fn11274
func Fn11274(*base.Module,int32,int32,int32)
//go:linkname Fn11413 github.com/mpyw/gophper-wasm/php/p147.Fn11413
func Fn11413(*base.Module,int32)int32
//go:linkname Fn11415 github.com/mpyw/gophper-wasm/php/p226.Fn11415
func Fn11415(*base.Module,int32)
//go:linkname Fn11437 github.com/mpyw/gophper-wasm/php/p249.Fn11437
func Fn11437(*base.Module)int32
//go:linkname Fn11440 github.com/mpyw/gophper-wasm/php/p249.Fn11440
func Fn11440(*base.Module)int32
//go:linkname Fn11442 github.com/mpyw/gophper-wasm/php/p248.Fn11442
func Fn11442(*base.Module)int32
//go:linkname Fn11446 github.com/mpyw/gophper-wasm/php/p248.Fn11446
func Fn11446(*base.Module)int32
//go:linkname Fn11454 github.com/mpyw/gophper-wasm/php/p259.Fn11454
func Fn11454(*base.Module,int32)int32
//go:linkname Fn11458 github.com/mpyw/gophper-wasm/php/p251.Fn11458
func Fn11458(*base.Module,int32)
//go:linkname Fn11462 github.com/mpyw/gophper-wasm/php/p29.Fn11462
func Fn11462(*base.Module,int32)int32
//go:linkname Fn11470 github.com/mpyw/gophper-wasm/php/p261.Fn11470
func Fn11470(*base.Module,int32,int32)int32
//go:linkname Fn11491 github.com/mpyw/gophper-wasm/php/p185.Fn11491
func Fn11491(*base.Module)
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
//go:linkname Fn11523 github.com/mpyw/gophper-wasm/php/p263.Fn11523
func Fn11523(*base.Module,int32,int32)int32
//go:linkname Fn11526 github.com/mpyw/gophper-wasm/php/p269.Fn11526
func Fn11526(*base.Module,int32,int32,int32)int32
//go:linkname Fn11538 github.com/mpyw/gophper-wasm/php/p270.Fn11538
func Fn11538(*base.Module,int32,int32,int32)int32
//go:linkname Fn11539 github.com/mpyw/gophper-wasm/php/p244.Fn11539
func Fn11539(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11547 github.com/mpyw/gophper-wasm/php/p165.Fn11547
func Fn11547(*base.Module,int32,int32)int32
//go:linkname Fn11551 github.com/mpyw/gophper-wasm/php/p259.Fn11551
func Fn11551(*base.Module,int32,int32,int32)
//go:linkname Fn11565 github.com/mpyw/gophper-wasm/php/p270.Fn11565
func Fn11565(*base.Module,int32,int64)
//go:linkname Fn11570 github.com/mpyw/gophper-wasm/php/p269.Fn11570
func Fn11570(*base.Module,int32,int32)
//go:linkname Fn11571 github.com/mpyw/gophper-wasm/php/p260.Fn11571
func Fn11571(*base.Module,int32,int32)
//go:linkname Fn11603 github.com/mpyw/gophper-wasm/php/p264.Fn11603
func Fn11603(*base.Module,int32)
//go:linkname Fn11608 github.com/mpyw/gophper-wasm/php/p256.Fn11608
func Fn11608(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11613 github.com/mpyw/gophper-wasm/php/p269.Fn11613
func Fn11613(*base.Module,int32,int32)
//go:linkname Fn11616 github.com/mpyw/gophper-wasm/php/p265.Fn11616
func Fn11616(*base.Module,int32,int64)
//go:linkname Fn11631 github.com/mpyw/gophper-wasm/php/p250.Fn11631
func Fn11631(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn11636 github.com/mpyw/gophper-wasm/php/p246.Fn11636
func Fn11636(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn11637 github.com/mpyw/gophper-wasm/php/p236.Fn11637
func Fn11637(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn11793 github.com/mpyw/gophper-wasm/php/p216.Fn11793
func Fn11793(*base.Module,int32,int32,int32)int32
//go:linkname Fn11794 github.com/mpyw/gophper-wasm/php/p170.Fn11794
func Fn11794(*base.Module,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn11970 github.com/mpyw/gophper-wasm/php/p254.Fn11970
func Fn11970(*base.Module,int32,int32,int64)int32
//go:linkname Fn11991 github.com/mpyw/gophper-wasm/php/p263.Fn11991
func Fn11991(*base.Module,int32,int64,int32,int32)int32
//go:linkname Fn11994 github.com/mpyw/gophper-wasm/php/p251.Fn11994
func Fn11994(*base.Module,int32)
//go:linkname Fn12017 github.com/mpyw/gophper-wasm/php/p267.Fn12017
func Fn12017(*base.Module)int32
//go:linkname Fn12021 github.com/mpyw/gophper-wasm/php/p82.Fn12021
func Fn12021(*base.Module,int32,int32)int32
//go:linkname Fn12023 github.com/mpyw/gophper-wasm/php/p243.Fn12023
func Fn12023(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn12025 github.com/mpyw/gophper-wasm/php/p221.Fn12025
func Fn12025(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn12027 github.com/mpyw/gophper-wasm/php/p156.Fn12027
func Fn12027(*base.Module,int32,int32,int32)int32
//go:linkname Fn12028 github.com/mpyw/gophper-wasm/php/p19.Fn12028
func Fn12028(*base.Module,int32)int32
//go:linkname Fn12036 github.com/mpyw/gophper-wasm/php/p262.Fn12036
func Fn12036(*base.Module,int32,int32,int32)
//go:linkname Fn12037 github.com/mpyw/gophper-wasm/php/p263.Fn12037
func Fn12037(*base.Module,int32,int32)
//go:linkname Fn12056 github.com/mpyw/gophper-wasm/php/p248.Fn12056
func Fn12056(*base.Module,int32,int32)
//go:linkname Fn12088 github.com/mpyw/gophper-wasm/php/p180.Fn12088
func Fn12088(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn13207 github.com/mpyw/gophper-wasm/php/p178.Fn13207
func Fn13207(*base.Module,int32)
//go:linkname Fn13251 github.com/mpyw/gophper-wasm/php/p214.Fn13251
func Fn13251(*base.Module,int32,int32,int32)int32
//go:linkname Fn13253 github.com/mpyw/gophper-wasm/php/p252.Fn13253
func Fn13253(*base.Module,int32,int32,int32,int32)
//go:linkname Fn13254 github.com/mpyw/gophper-wasm/php/p193.Fn13254
func Fn13254(*base.Module)int32
//go:linkname Fn13257 github.com/mpyw/gophper-wasm/php/p252.Fn13257
func Fn13257(*base.Module,int32)int32
//go:linkname Fn13266 github.com/mpyw/gophper-wasm/php/p240.Fn13266
func Fn13266(*base.Module,int32,int32)int32
//go:linkname Fn13267 github.com/mpyw/gophper-wasm/php/p214.Fn13267
func Fn13267(*base.Module,int32,int32)int32
//go:linkname Fn13285 github.com/mpyw/gophper-wasm/php/p242.Fn13285
func Fn13285(*base.Module,int32,int32,int32)int32
//go:linkname Fn13286 github.com/mpyw/gophper-wasm/php/p206.Fn13286
func Fn13286(*base.Module,int32,int32,int32)int32
//go:linkname Fn13288 github.com/mpyw/gophper-wasm/php/p235.Fn13288
func Fn13288(*base.Module,int32,int32)int32
//go:linkname Fn13301 github.com/mpyw/gophper-wasm/php/p166.Fn13301
func Fn13301(*base.Module,int32,int32)int32
//go:linkname Fn13303 github.com/mpyw/gophper-wasm/php/p163.Fn13303
func Fn13303(*base.Module,int32,int64,int32)int32
//go:linkname Fn13313 github.com/mpyw/gophper-wasm/php/p143.Fn13313
func Fn13313(*base.Module,int32)
//go:linkname Fn13315 github.com/mpyw/gophper-wasm/php/p177.Fn13315
func Fn13315(*base.Module,int32)
//go:linkname Fn13316 github.com/mpyw/gophper-wasm/php/p144.Fn13316
func Fn13316(*base.Module,int32)
//go:linkname Fn13322 github.com/mpyw/gophper-wasm/php/p233.Fn13322
func Fn13322(*base.Module,int32,int32,int32)
//go:linkname Fn13386 github.com/mpyw/gophper-wasm/php/p91.Fn13386
func Fn13386(*base.Module,int32,int32)int32
//go:linkname Fn13390 github.com/mpyw/gophper-wasm/php/p234.Fn13390
func Fn13390(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn13411 github.com/mpyw/gophper-wasm/php/p269.Fn13411
func Fn13411(*base.Module,int32,int32)int64
//go:linkname Fn13540 github.com/mpyw/gophper-wasm/php/p270.Fn13540
func Fn13540(*base.Module,int32)int32
//go:linkname Fn13547 github.com/mpyw/gophper-wasm/php/p265.Fn13547
func Fn13547(*base.Module,int32,int32)int32
//go:linkname Fn13588 github.com/mpyw/gophper-wasm/php/p116.Fn13588
func Fn13588(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn13596 github.com/mpyw/gophper-wasm/php/p232.Fn13596
func Fn13596(*base.Module,int32)
//go:linkname Fn13598 github.com/mpyw/gophper-wasm/php/p265.Fn13598
func Fn13598(*base.Module,int32,int32)
//go:linkname Fn13637 github.com/mpyw/gophper-wasm/php/p163.Fn13637
func Fn13637(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn13641 github.com/mpyw/gophper-wasm/php/p182.Fn13641
func Fn13641(*base.Module,int32,int32)int64
//go:linkname Fn13646 github.com/mpyw/gophper-wasm/php/p162.Fn13646
func Fn13646(*base.Module,int32)
//go:linkname Fn13649 github.com/mpyw/gophper-wasm/php/p178.Fn13649
func Fn13649(*base.Module,int32)int32
//go:linkname Fn13652 github.com/mpyw/gophper-wasm/php/p270.Fn13652
func Fn13652(*base.Module,float64)
//go:linkname Fn13653 github.com/mpyw/gophper-wasm/php/p270.Fn13653
func Fn13653(*base.Module,float64)
//go:linkname Fn13655 github.com/mpyw/gophper-wasm/php/p178.Fn13655
func Fn13655(*base.Module,int32)int32
//go:linkname Fn13668 github.com/mpyw/gophper-wasm/php/p246.Fn13668
func Fn13668(*base.Module,int32)int32
//go:linkname Fn13678 github.com/mpyw/gophper-wasm/php/p262.Fn13678
func Fn13678(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn13703 github.com/mpyw/gophper-wasm/php/p270.Fn13703
func Fn13703(*base.Module,int32,int32,int32)int32
//go:linkname Fn13712 github.com/mpyw/gophper-wasm/php/p214.Fn13712
func Fn13712(*base.Module,int32,int32)int32
//go:linkname Fn13713 github.com/mpyw/gophper-wasm/php/p216.Fn13713
func Fn13713(*base.Module,int32)int32
//go:linkname Fn13760 github.com/mpyw/gophper-wasm/php/p258.Fn13760
func Fn13760(*base.Module,int32,int32,int32)
//go:linkname Fn13768 github.com/mpyw/gophper-wasm/php/p271.Fn13768
func Fn13768(*base.Module,int32)
//go:linkname Fn13772 github.com/mpyw/gophper-wasm/php/p271.Fn13772
func Fn13772(*base.Module,int32)int64
//go:linkname Fn13773 github.com/mpyw/gophper-wasm/php/p189.Fn13773
func Fn13773(*base.Module,int32,int32)int64
//go:linkname Fn13786 github.com/mpyw/gophper-wasm/php/p241.Fn13786
func Fn13786(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn13802 github.com/mpyw/gophper-wasm/php/p269.Fn13802
func Fn13802(*base.Module,int32)
//go:linkname Fn13803 github.com/mpyw/gophper-wasm/php/p257.Fn13803
func Fn13803(*base.Module,int32)
//go:linkname Fn13804 github.com/mpyw/gophper-wasm/php/p256.Fn13804
func Fn13804(*base.Module,int32)
//go:linkname Fn13852 github.com/mpyw/gophper-wasm/php/p67.Fn13852
func Fn13852(*base.Module,int32,int32,int32)int32
//go:linkname Fn13867 github.com/mpyw/gophper-wasm/php/p268.Fn13867
func Fn13867(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn13870 github.com/mpyw/gophper-wasm/php/p268.Fn13870
func Fn13870(*base.Module,int32,int32,int32)
//go:linkname Fn13876 github.com/mpyw/gophper-wasm/php/p249.Fn13876
func Fn13876(*base.Module,int32,int32,int32)
//go:linkname Fn13878 github.com/mpyw/gophper-wasm/php/p261.Fn13878
func Fn13878(*base.Module,int32,int32)
//go:linkname Fn13880 github.com/mpyw/gophper-wasm/php/p261.Fn13880
func Fn13880(*base.Module,int32,int32)
//go:linkname Fn14042 github.com/mpyw/gophper-wasm/php/p200.Fn14042
func Fn14042(*base.Module,int32)int32
//go:linkname Fn14043 github.com/mpyw/gophper-wasm/php/p192.Fn14043
func Fn14043(*base.Module,int32,int32,int32)int32
//go:linkname Fn14066 github.com/mpyw/gophper-wasm/php/p180.Fn14066
func Fn14066(*base.Module,int32,int32)int32
//go:linkname Fn14149 github.com/mpyw/gophper-wasm/php/p271.Fn14149
func Fn14149(*base.Module,int32)
//go:linkname Fn14151 github.com/mpyw/gophper-wasm/php/p273.Fn14151
func Fn14151(*base.Module)
//go:linkname Fn14160 github.com/mpyw/gophper-wasm/php/p271.Fn14160
func Fn14160(*base.Module,int32)
//go:linkname Fn14173 github.com/mpyw/gophper-wasm/php/p153.Fn14173
func Fn14173(*base.Module,int32,int32,int32)int32
//go:linkname Fn14202 github.com/mpyw/gophper-wasm/php/p249.Fn14202
func Fn14202(*base.Module,int32,int32,int64)
//go:linkname Fn14256 github.com/mpyw/gophper-wasm/php/p234.Fn14256
func Fn14256(*base.Module)
//go:linkname Fn14530 github.com/mpyw/gophper-wasm/php/p260.Fn14530
func Fn14530(*base.Module,int32,int32)int32
//go:linkname Fn14713 github.com/mpyw/gophper-wasm/php/p271.Fn14713
func Fn14713(*base.Module,int32)int32
//go:linkname Fn14717 github.com/mpyw/gophper-wasm/php/p228.Fn14717
func Fn14717(*base.Module,int32,int32)
//go:linkname Fn14991 github.com/mpyw/gophper-wasm/php/p122.Fn14991
func Fn14991(*base.Module,int32,int32,int32)int32
//go:linkname Fn15008 github.com/mpyw/gophper-wasm/php/p43.Fn15008
func Fn15008(*base.Module,int32,int32)int32
//go:linkname Fn15043 github.com/mpyw/gophper-wasm/php/p195.Fn15043
func Fn15043(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn15073 github.com/mpyw/gophper-wasm/php/p266.Fn15073
func Fn15073(*base.Module,int32)
//go:linkname Fn15129 github.com/mpyw/gophper-wasm/php/p262.Fn15129
func Fn15129(*base.Module,int32)
//go:linkname Fn15147 github.com/mpyw/gophper-wasm/php/p200.Fn15147
func Fn15147(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn15273 github.com/mpyw/gophper-wasm/php/p258.Fn15273
func Fn15273(*base.Module,int32)
//go:linkname Fn15275 github.com/mpyw/gophper-wasm/php/p269.Fn15275
func Fn15275(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn15278 github.com/mpyw/gophper-wasm/php/p255.Fn15278
func Fn15278(*base.Module,int32,int32,int32)
//go:linkname Fn15283 github.com/mpyw/gophper-wasm/php/p201.Fn15283
func Fn15283(*base.Module,int32)
//go:linkname Fn15296 github.com/mpyw/gophper-wasm/php/p239.Fn15296
func Fn15296(*base.Module,int32,int32)int32
//go:linkname Fn15344 github.com/mpyw/gophper-wasm/php/p176.Fn15344
func Fn15344(*base.Module)
//go:linkname Fn15359 github.com/mpyw/gophper-wasm/php/p98.Fn15359
func Fn15359(*base.Module,int32)
//go:linkname Fn15368 github.com/mpyw/gophper-wasm/php/p248.Fn15368
func Fn15368(*base.Module,int32,int32)int32
//go:linkname Fn15390 github.com/mpyw/gophper-wasm/php/p233.Fn15390
func Fn15390(*base.Module,int32,int32)int32
//go:linkname Fn15394 github.com/mpyw/gophper-wasm/php/p265.Fn15394
func Fn15394(*base.Module,int32,int32)int32
//go:linkname Fn15426 github.com/mpyw/gophper-wasm/php/p270.Fn15426
func Fn15426(*base.Module,int32,int32)int32
//go:linkname Fn15427 github.com/mpyw/gophper-wasm/php/p273.Fn15427
func Fn15427(*base.Module,int32,int32)
//go:linkname Fn15430 github.com/mpyw/gophper-wasm/php/p272.Fn15430
func Fn15430(*base.Module,int32,int32)int32
//go:linkname Fn15458 github.com/mpyw/gophper-wasm/php/p214.Fn15458
func Fn15458(*base.Module,int32,int32)int32
//go:linkname Fn15542 github.com/mpyw/gophper-wasm/php/p236.Fn15542
func Fn15542(*base.Module,int32,int32,int32)int32
//go:linkname Fn15547 github.com/mpyw/gophper-wasm/php/p233.Fn15547
func Fn15547(*base.Module,int32)int32
//go:linkname Fn15553 github.com/mpyw/gophper-wasm/php/p245.Fn15553
func Fn15553(*base.Module,int32,int32,int32)int32
//go:linkname Fn15577 github.com/mpyw/gophper-wasm/php/p263.Fn15577
func Fn15577(*base.Module,int32,int32)int32
//go:linkname Fn15578 github.com/mpyw/gophper-wasm/php/p261.Fn15578
func Fn15578(*base.Module,int32)int32
//go:linkname Fn15591 github.com/mpyw/gophper-wasm/php/p234.Fn15591
func Fn15591(*base.Module,int32,int32,int32)int32
//go:linkname Fn15598 github.com/mpyw/gophper-wasm/php/p249.Fn15598
func Fn15598(*base.Module,int32,int32)int32
//go:linkname Fn15601 github.com/mpyw/gophper-wasm/php/p232.Fn15601
func Fn15601(*base.Module,int32,int32,int32)int32
//go:linkname Fn15637 github.com/mpyw/gophper-wasm/php/p184.Fn15637
func Fn15637(*base.Module,int32,int32,int32)
//go:linkname Fn15640 github.com/mpyw/gophper-wasm/php/p229.Fn15640
func Fn15640(*base.Module,int32)
//go:linkname Fn15643 github.com/mpyw/gophper-wasm/php/p115.Fn15643
func Fn15643(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn15747 github.com/mpyw/gophper-wasm/php/p233.Fn15747
func Fn15747(*base.Module,int32)int32
//go:linkname Fn15751 github.com/mpyw/gophper-wasm/php/p228.Fn15751
func Fn15751(*base.Module,int32)
//go:linkname Fn15760 github.com/mpyw/gophper-wasm/php/p168.Fn15760
func Fn15760(*base.Module,int32)int32
//go:linkname Fn16122 github.com/mpyw/gophper-wasm/php/p247.Fn16122
func Fn16122(*base.Module,int32,int32)
//go:linkname Fn16139 github.com/mpyw/gophper-wasm/php/p269.Fn16139
func Fn16139(*base.Module,int32,int32)
//go:linkname Fn16140 github.com/mpyw/gophper-wasm/php/p224.Fn16140
func Fn16140(*base.Module,int32,int32,int32,int32)
//go:linkname Fn16145 github.com/mpyw/gophper-wasm/php/p226.Fn16145
func Fn16145(*base.Module,int32,int32)
//go:linkname Fn16146 github.com/mpyw/gophper-wasm/php/p169.Fn16146
func Fn16146(*base.Module,int32,int32)
//go:linkname Fn16244 github.com/mpyw/gophper-wasm/php/p270.Fn16244
func Fn16244(*base.Module,int32,int32)int32
//go:linkname Fn16450 github.com/mpyw/gophper-wasm/php/p144.Fn16450
func Fn16450(*base.Module,int32,int32,int32)int32
//go:linkname Fn16541 github.com/mpyw/gophper-wasm/php/p250.Fn16541
func Fn16541(*base.Module,int32,int32,int32)int32
//go:linkname Fn16555 github.com/mpyw/gophper-wasm/php/p255.Fn16555
func Fn16555(*base.Module)int32
//go:linkname Fn16556 github.com/mpyw/gophper-wasm/php/p242.Fn16556
func Fn16556(*base.Module,int32)
//go:linkname Fn16559 github.com/mpyw/gophper-wasm/php/p202.Fn16559
func Fn16559(*base.Module,int32,int32)int32
//go:linkname Fn16604 github.com/mpyw/gophper-wasm/php/p193.Fn16604
func Fn16604(*base.Module,int32,int32,int32)int32
//go:linkname Fn16899 github.com/mpyw/gophper-wasm/php/p256.Fn16899
func Fn16899(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn16903 github.com/mpyw/gophper-wasm/php/p231.Fn16903
func Fn16903(*base.Module,int32,int32)int32
//go:linkname Fn17002 github.com/mpyw/gophper-wasm/php/p242.Fn17002
func Fn17002(*base.Module,int32,int32)int32
//go:linkname Fn17026 github.com/mpyw/gophper-wasm/php/p272.Fn17026
func Fn17026(*base.Module,int32,int32,int32)int32
//go:linkname Fn17051 github.com/mpyw/gophper-wasm/php/p271.Fn17051
func Fn17051(*base.Module)int32
//go:linkname Fn17052 github.com/mpyw/gophper-wasm/php/p267.Fn17052
func Fn17052(*base.Module,int32)
//go:linkname Fn17055 github.com/mpyw/gophper-wasm/php/p263.Fn17055
func Fn17055(*base.Module,int32)
//go:linkname Fn17069 github.com/mpyw/gophper-wasm/php/p272.Fn17069
func Fn17069(*base.Module,int32,int32)int32
//go:linkname Fn17070 github.com/mpyw/gophper-wasm/php/p272.Fn17070
func Fn17070(*base.Module,int32,int32)int32
//go:linkname Fn17071 github.com/mpyw/gophper-wasm/php/p272.Fn17071
func Fn17071(*base.Module,int32)
//go:linkname Fn17072 github.com/mpyw/gophper-wasm/php/p268.Fn17072
func Fn17072(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn17080 github.com/mpyw/gophper-wasm/php/p272.Fn17080
func Fn17080(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn17094 github.com/mpyw/gophper-wasm/php/p271.Fn17094
func Fn17094(*base.Module,int32,int32)
//go:linkname Fn17099 github.com/mpyw/gophper-wasm/php/p268.Fn17099
func Fn17099(*base.Module,int32)int32
//go:linkname Fn17111 github.com/mpyw/gophper-wasm/php/p272.Fn17111
func Fn17111(*base.Module,int32,int32)int32
//go:linkname Fn17176 github.com/mpyw/gophper-wasm/php/p270.Fn17176
func Fn17176(*base.Module)int32
//go:linkname Fn17197 github.com/mpyw/gophper-wasm/php/p247.Fn17197
func Fn17197(*base.Module,int32)int32
//go:linkname Fn17198 github.com/mpyw/gophper-wasm/php/p246.Fn17198
func Fn17198(*base.Module,int32)int32
//go:linkname Fn17205 github.com/mpyw/gophper-wasm/php/p233.Fn17205
func Fn17205(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn17207 github.com/mpyw/gophper-wasm/php/p263.Fn17207
func Fn17207(*base.Module,int32,int32,int32)int32
//go:linkname Fn17210 github.com/mpyw/gophper-wasm/php/p268.Fn17210
func Fn17210(*base.Module,int32,int32,int32)int32
//go:linkname Fn17239 github.com/mpyw/gophper-wasm/php/p270.Fn17239
func Fn17239(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn17250 github.com/mpyw/gophper-wasm/php/p233.Fn17250
func Fn17250(*base.Module,int32,int32)int32
//go:linkname Fn17281 github.com/mpyw/gophper-wasm/php/p269.Fn17281
func Fn17281(*base.Module,int32)int32
//go:linkname Fn17285 github.com/mpyw/gophper-wasm/php/p220.Fn17285
func Fn17285(*base.Module,int32)
//go:linkname Fn17286 github.com/mpyw/gophper-wasm/php/p240.Fn17286
func Fn17286(*base.Module,int32)
//go:linkname Fn17307 github.com/mpyw/gophper-wasm/php/p263.Fn17307
func Fn17307(*base.Module,int32)
//go:linkname Fn17308 github.com/mpyw/gophper-wasm/php/p271.Fn17308
func Fn17308(*base.Module)int32
//go:linkname Fn17310 github.com/mpyw/gophper-wasm/php/p235.Fn17310
func Fn17310(*base.Module,int32,int32)int32
//go:linkname Fn17311 github.com/mpyw/gophper-wasm/php/p238.Fn17311
func Fn17311(*base.Module,int32)int32
//go:linkname Fn17313 github.com/mpyw/gophper-wasm/php/p272.Fn17313
func Fn17313(*base.Module,int32,int32)int32
//go:linkname Fn17397 github.com/mpyw/gophper-wasm/php/p194.Fn17397
func Fn17397(*base.Module,int32,int32)int32
//go:linkname Fn17398 github.com/mpyw/gophper-wasm/php/p194.Fn17398
func Fn17398(*base.Module,int32,int32)int32
//go:linkname Fn17399 github.com/mpyw/gophper-wasm/php/p262.Fn17399
func Fn17399(*base.Module,int32,int32)int32
//go:linkname Fn17401 github.com/mpyw/gophper-wasm/php/p265.Fn17401
func Fn17401(*base.Module,int32)
//go:linkname Fn17468 github.com/mpyw/gophper-wasm/php/p166.Fn17468
func Fn17468(*base.Module,int32)int32
//go:linkname Fn17633 github.com/mpyw/gophper-wasm/php/p214.Fn17633
func Fn17633(*base.Module,int32,int32)int32
//go:linkname Fn17717 github.com/mpyw/gophper-wasm/php/p161.Fn17717
func Fn17717(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn17735 github.com/mpyw/gophper-wasm/php/p229.Fn17735
func Fn17735(*base.Module,int32,int32)int32
//go:linkname Fn17736 github.com/mpyw/gophper-wasm/php/p248.Fn17736
func Fn17736(*base.Module,int32,int32)int32
//go:linkname Fn17738 github.com/mpyw/gophper-wasm/php/p246.Fn17738
func Fn17738(*base.Module,int32,int32)int32
//go:linkname Fn17763 github.com/mpyw/gophper-wasm/php/p270.Fn17763
func Fn17763(*base.Module,int32)int32
//go:linkname Fn17795 github.com/mpyw/gophper-wasm/php/p263.Fn17795
func Fn17795(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn17920 github.com/mpyw/gophper-wasm/php/p272.Fn17920
func Fn17920(*base.Module)int32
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
//go:linkname Fn17981 github.com/mpyw/gophper-wasm/php/p266.Fn17981
func Fn17981(*base.Module,int32)
//go:linkname Fn17984 github.com/mpyw/gophper-wasm/php/p272.Fn17984
func Fn17984(*base.Module)int32
//go:linkname Fn17985 github.com/mpyw/gophper-wasm/php/p268.Fn17985
func Fn17985(*base.Module,int32)
//go:linkname Fn17991 github.com/mpyw/gophper-wasm/php/p273.Fn17991
func Fn17991(*base.Module,int32,int32)int32
//go:linkname Fn17992 github.com/mpyw/gophper-wasm/php/p155.Fn17992
func Fn17992(*base.Module,int32,int32,int32)int32
//go:linkname Fn17993 github.com/mpyw/gophper-wasm/php/p268.Fn17993
func Fn17993(*base.Module,int32,int32,int32)int32
//go:linkname Fn18084 github.com/mpyw/gophper-wasm/php/p227.Fn18084
func Fn18084(*base.Module,int32)int32
//go:linkname Fn18100 github.com/mpyw/gophper-wasm/php/p236.Fn18100
func Fn18100(*base.Module,int32,int32,int32)int32
//go:linkname Fn18110 github.com/mpyw/gophper-wasm/php/p268.Fn18110
func Fn18110(*base.Module,int32)
//go:linkname Fn18118 github.com/mpyw/gophper-wasm/php/p134.Fn18118
func Fn18118(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn18147 github.com/mpyw/gophper-wasm/php/p255.Fn18147
func Fn18147(*base.Module,int32)
//go:linkname Fn18175 github.com/mpyw/gophper-wasm/php/p272.Fn18175
func Fn18175(*base.Module,int32,int32)int32
//go:linkname Fn18177 github.com/mpyw/gophper-wasm/php/p243.Fn18177
func Fn18177(*base.Module,int32,int32)int32
//go:linkname Fn18452 github.com/mpyw/gophper-wasm/php/p155.Fn18452
func Fn18452(*base.Module,int32,int32,int32)int32
//go:linkname Fn18454 github.com/mpyw/gophper-wasm/php/p208.Fn18454
func Fn18454(*base.Module,int32,int32,int32)int32
//go:linkname Fn18570 github.com/mpyw/gophper-wasm/php/p265.Fn18570
func Fn18570(*base.Module,int32)
//go:linkname Fn18576 github.com/mpyw/gophper-wasm/php/p272.Fn18576
func Fn18576(*base.Module,int32,int32,int32)int32
//go:linkname Fn18588 github.com/mpyw/gophper-wasm/php/p270.Fn18588
func Fn18588(*base.Module,int32,int32)int32
//go:linkname Fn18592 github.com/mpyw/gophper-wasm/php/p248.Fn18592
func Fn18592(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn18720 github.com/mpyw/gophper-wasm/php/p266.Fn18720
func Fn18720(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn18721 github.com/mpyw/gophper-wasm/php/p74.Fn18721
func Fn18721(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn18740 github.com/mpyw/gophper-wasm/php/p262.Fn18740
func Fn18740(*base.Module,int32)int32
//go:linkname Fn18752 github.com/mpyw/gophper-wasm/php/p207.Fn18752
func Fn18752(*base.Module,int32)int32
//go:linkname Fn18755 github.com/mpyw/gophper-wasm/php/p207.Fn18755
func Fn18755(*base.Module,int32)
//go:linkname Fn18785 github.com/mpyw/gophper-wasm/php/p270.Fn18785
func Fn18785(*base.Module,int32,int32)int32
//go:linkname Fn18786 github.com/mpyw/gophper-wasm/php/p272.Fn18786
func Fn18786(*base.Module,int32,int32,int32)int32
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
//go:linkname Fn18840 github.com/mpyw/gophper-wasm/php/p269.Fn18840
func Fn18840(*base.Module,int32,int32,int32)int32
//go:linkname Fn18843 github.com/mpyw/gophper-wasm/php/p269.Fn18843
func Fn18843(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn18877 github.com/mpyw/gophper-wasm/php/p268.Fn18877
func Fn18877(*base.Module)int32
//go:linkname Fn18878 github.com/mpyw/gophper-wasm/php/p266.Fn18878
func Fn18878(*base.Module,int32)
//go:linkname Fn18879 github.com/mpyw/gophper-wasm/php/p264.Fn18879
func Fn18879(*base.Module,int32,int32,int32)int32
//go:linkname Fn18884 github.com/mpyw/gophper-wasm/php/p263.Fn18884
func Fn18884(*base.Module,int32,int32,int32)int32
//go:linkname Fn18886 github.com/mpyw/gophper-wasm/php/p247.Fn18886
func Fn18886(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn18887 github.com/mpyw/gophper-wasm/php/p176.Fn18887
func Fn18887(*base.Module,int32)int32
//go:linkname Fn18902 github.com/mpyw/gophper-wasm/php/p211.Fn18902
func Fn18902(*base.Module,int32,int32)int32
//go:linkname Fn18914 github.com/mpyw/gophper-wasm/php/p270.Fn18914
func Fn18914(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn18935 github.com/mpyw/gophper-wasm/php/p264.Fn18935
func Fn18935(*base.Module,int32)
//go:linkname Fn19029 github.com/mpyw/gophper-wasm/php/p271.Fn19029
func Fn19029(*base.Module)int32
//go:linkname Fn19031 github.com/mpyw/gophper-wasm/php/p271.Fn19031
func Fn19031(*base.Module,int32)
//go:linkname Fn19055 github.com/mpyw/gophper-wasm/php/p238.Fn19055
func Fn19055(*base.Module,int32)int32
//go:linkname Fn19065 github.com/mpyw/gophper-wasm/php/p239.Fn19065
func Fn19065(*base.Module,int32)int32
//go:linkname Fn19066 github.com/mpyw/gophper-wasm/php/p271.Fn19066
func Fn19066(*base.Module,int32)int32
//go:linkname Fn19136 github.com/mpyw/gophper-wasm/php/p272.Fn19136
func Fn19136(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn19137 github.com/mpyw/gophper-wasm/php/p272.Fn19137
func Fn19137(*base.Module,int32,int32,int32)int32
//go:linkname Fn19255 github.com/mpyw/gophper-wasm/php/p273.Fn19255
func Fn19255(*base.Module,int32,int32)int32
//go:linkname Fn19435 github.com/mpyw/gophper-wasm/php/p271.Fn19435
func Fn19435(*base.Module)int32
//go:linkname Fn19438 github.com/mpyw/gophper-wasm/php/p271.Fn19438
func Fn19438(*base.Module,int32)int32
//go:linkname Fn19439 github.com/mpyw/gophper-wasm/php/p271.Fn19439
func Fn19439(*base.Module,int32)
//go:linkname Fn19446 github.com/mpyw/gophper-wasm/php/p273.Fn19446
func Fn19446(*base.Module,int32,int32)int32
//go:linkname Fn19448 github.com/mpyw/gophper-wasm/php/p74.Fn19448
func Fn19448(*base.Module,int32,int32)int32
//go:linkname Fn19451 github.com/mpyw/gophper-wasm/php/p255.Fn19451
func Fn19451(*base.Module,int32,int32)
//go:linkname Fn19454 github.com/mpyw/gophper-wasm/php/p252.Fn19454
func Fn19454(*base.Module,int32,int32,int32)int32
//go:linkname Fn19455 github.com/mpyw/gophper-wasm/php/p268.Fn19455
func Fn19455(*base.Module,int32)
//go:linkname Fn19828 github.com/mpyw/gophper-wasm/php/p272.Fn19828
func Fn19828(*base.Module,int32)int32
//go:linkname Fn19935 github.com/mpyw/gophper-wasm/php/p270.Fn19935
func Fn19935(*base.Module)int32
//go:linkname Fn19936 github.com/mpyw/gophper-wasm/php/p255.Fn19936
func Fn19936(*base.Module,int32)
//go:linkname Fn19959 github.com/mpyw/gophper-wasm/php/p265.Fn19959
func Fn19959(*base.Module,int32,int32,int32)int32
//go:linkname Fn20026 github.com/mpyw/gophper-wasm/php/p265.Fn20026
func Fn20026(*base.Module,int32,int32,int32)int32
//go:linkname Fn20599 github.com/mpyw/gophper-wasm/php/p73.Fn20599
func Fn20599(*base.Module,int32,int32,int32)
//go:linkname Fn20673 github.com/mpyw/gophper-wasm/php/p172.Fn20673
func Fn20673(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn21958 github.com/mpyw/gophper-wasm/php/p234.Fn21958
func Fn21958(*base.Module,int32,int32)int32
//go:linkname Fn22847 github.com/mpyw/gophper-wasm/php/p25.Fn22847
func Fn22847(*base.Module,int32,int32,int32)
//go:linkname Fn22852 github.com/mpyw/gophper-wasm/php/p261.Fn22852
func Fn22852(*base.Module,int32,int32)
//go:linkname Fn22866 github.com/mpyw/gophper-wasm/php/p25.Fn22866
func Fn22866(*base.Module,int32,int32)int32
//go:linkname Fn22872 github.com/mpyw/gophper-wasm/php/p25.Fn22872
func Fn22872(*base.Module,int32,int64)int32
//go:linkname Fn22902 github.com/mpyw/gophper-wasm/php/p240.Fn22902
func Fn22902(*base.Module,int32,int32)int64
//go:linkname Fn22906 github.com/mpyw/gophper-wasm/php/p230.Fn22906
func Fn22906(*base.Module,int32)
//go:linkname Fn22912 github.com/mpyw/gophper-wasm/php/p260.Fn22912
func Fn22912(*base.Module,int32,int32)int32
//go:linkname Fn22913 github.com/mpyw/gophper-wasm/php/p25.Fn22913
func Fn22913(*base.Module,int32,int32,int32)
//go:linkname Fn22923 github.com/mpyw/gophper-wasm/php/p251.Fn22923
func Fn22923(*base.Module,int32,int32)int32
//go:linkname Fn22926 github.com/mpyw/gophper-wasm/php/p245.Fn22926
func Fn22926(*base.Module,int32,int32,int32,int32)
//go:linkname Fn23016 github.com/mpyw/gophper-wasm/php/p259.Fn23016
func Fn23016(*base.Module,int32,int32)int32
//go:linkname Fn23017 github.com/mpyw/gophper-wasm/php/p246.Fn23017
func Fn23017(*base.Module,int32,int32)int32
//go:linkname Fn23018 github.com/mpyw/gophper-wasm/php/p250.Fn23018
func Fn23018(*base.Module,int32,int32)float64
//go:linkname Fn23019 github.com/mpyw/gophper-wasm/php/p258.Fn23019
func Fn23019(*base.Module,int32,int32)int32
//go:linkname Fn23048 github.com/mpyw/gophper-wasm/php/p209.Fn23048
func Fn23048(*base.Module,int32,int64,int32)int32
//go:linkname Fn23059 github.com/mpyw/gophper-wasm/php/p134.Fn23059
func Fn23059(*base.Module,int32,int32,int32)
//go:linkname Fn23098 github.com/mpyw/gophper-wasm/php/p253.Fn23098
func Fn23098(*base.Module,int32)int32
//go:linkname Fn23136 github.com/mpyw/gophper-wasm/php/p265.Fn23136
func Fn23136(*base.Module,int32,int32,int32,int32)
//go:linkname Fn23297 github.com/mpyw/gophper-wasm/php/p232.Fn23297
func Fn23297(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn23462 github.com/mpyw/gophper-wasm/php/p132.Fn23462
func Fn23462(*base.Module,int32,int32)int32
//go:linkname Fn23652 github.com/mpyw/gophper-wasm/php/p130.Fn23652
func Fn23652(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn24058 github.com/mpyw/gophper-wasm/php/p216.Fn24058
func Fn24058(*base.Module,int32)int64
//go:linkname Fn24276 github.com/mpyw/gophper-wasm/php/p263.Fn24276
func Fn24276(*base.Module,int32)
//go:linkname Fn24299 github.com/mpyw/gophper-wasm/php/p263.Fn24299
func Fn24299(*base.Module,int32,int32)
//go:linkname Fn24301 github.com/mpyw/gophper-wasm/php/p204.Fn24301
func Fn24301(*base.Module,int32,int32,int32)int32
//go:linkname Fn24308 github.com/mpyw/gophper-wasm/php/p265.Fn24308
func Fn24308(*base.Module,int32,int32,int32)int32
//go:linkname Fn24397 github.com/mpyw/gophper-wasm/php/p246.Fn24397
func Fn24397(*base.Module,int32,int32)
//go:linkname Fn24491 github.com/mpyw/gophper-wasm/php/p260.Fn24491
func Fn24491(*base.Module,int32,int32,int32,int32)
//go:linkname Fn24495 github.com/mpyw/gophper-wasm/php/p261.Fn24495
func Fn24495(*base.Module,int32,int32,int32)
//go:linkname Fn24498 github.com/mpyw/gophper-wasm/php/p261.Fn24498
func Fn24498(*base.Module,int32,int32,int32)
//go:linkname Fn24524 github.com/mpyw/gophper-wasm/php/p272.Fn24524
func Fn24524(*base.Module,int32,int32)int32
//go:linkname Fn24759 github.com/mpyw/gophper-wasm/php/p14.Fn24759
func Fn24759(*base.Module,int32,int32)int32
//go:linkname Fn24812 github.com/mpyw/gophper-wasm/php/p268.Fn24812
func Fn24812(*base.Module,int32,int32)
//go:linkname Fn24830 github.com/mpyw/gophper-wasm/php/p232.Fn24830
func Fn24830(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn25138 github.com/mpyw/gophper-wasm/php/p272.Fn25138
func Fn25138(*base.Module,int32)
//go:linkname Fn25153 github.com/mpyw/gophper-wasm/php/p268.Fn25153
func Fn25153(*base.Module,int32)
//go:linkname Fn25192 github.com/mpyw/gophper-wasm/php/p272.Fn25192
func Fn25192(*base.Module,int32,int32)int32
//go:linkname Fn25273 github.com/mpyw/gophper-wasm/php/p119.Fn25273
func Fn25273(*base.Module,int32,int32,int32)int32
//go:linkname Fn25312 github.com/mpyw/gophper-wasm/php/p114.Fn25312
func Fn25312(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn25480 github.com/mpyw/gophper-wasm/php/p208.Fn25480
func Fn25480(*base.Module,int32)
//go:linkname Fn25618 github.com/mpyw/gophper-wasm/php/p185.Fn25618
func Fn25618(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn25619 github.com/mpyw/gophper-wasm/php/p212.Fn25619
func Fn25619(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn25714 github.com/mpyw/gophper-wasm/php/p259.Fn25714
func Fn25714(*base.Module,int32,int32,int32)int32
//go:linkname Fn25726 github.com/mpyw/gophper-wasm/php/p267.Fn25726
func Fn25726(*base.Module,int32,int32)
//go:linkname Fn25739 github.com/mpyw/gophper-wasm/php/p171.Fn25739
func Fn25739(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn25816 github.com/mpyw/gophper-wasm/php/p264.Fn25816
func Fn25816(*base.Module,int32,int32)
//go:linkname Fn25836 github.com/mpyw/gophper-wasm/php/p267.Fn25836
func Fn25836(*base.Module,int32,int32,int32)
//go:linkname Fn25846 github.com/mpyw/gophper-wasm/php/p229.Fn25846
func Fn25846(*base.Module,int32,int32,int32)int32
//go:linkname Fn25952 github.com/mpyw/gophper-wasm/php/p268.Fn25952
func Fn25952(*base.Module,int32,int32,int32)
//go:linkname Fn25953 github.com/mpyw/gophper-wasm/php/p272.Fn25953
func Fn25953(*base.Module,int32)int32
//go:linkname Fn29104 github.com/mpyw/gophper-wasm/php/p267.Fn29104
func Fn29104(*base.Module,int32,int32)int32
//go:linkname Fn29264 github.com/mpyw/gophper-wasm/php/p268.Fn29264
func Fn29264(*base.Module,int32,int32,int32)int32
//go:linkname Fn29291 github.com/mpyw/gophper-wasm/php/p174.Fn29291
func Fn29291(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn30401 github.com/mpyw/gophper-wasm/php/p219.Fn30401
func Fn30401(*base.Module,int32)int32
//go:linkname Fn30730 github.com/mpyw/gophper-wasm/php/p270.Fn30730
func Fn30730(*base.Module,int32,int32)
//go:linkname Fn30775 github.com/mpyw/gophper-wasm/php/p266.Fn30775
func Fn30775(*base.Module,int32,int32,int32)int32
//go:linkname Fn30786 github.com/mpyw/gophper-wasm/php/p248.Fn30786
func Fn30786(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn30803 github.com/mpyw/gophper-wasm/php/p265.Fn30803
func Fn30803(*base.Module,int32,int32)int32
//go:linkname Fn30819 github.com/mpyw/gophper-wasm/php/p229.Fn30819
func Fn30819(*base.Module,int32,int32)int32
//go:linkname Fn30821 github.com/mpyw/gophper-wasm/php/p265.Fn30821
func Fn30821(*base.Module,int32)
//go:linkname Fn31597 github.com/mpyw/gophper-wasm/php/p265.Fn31597
func Fn31597(*base.Module,int32)
//go:linkname Fn31601 github.com/mpyw/gophper-wasm/php/p250.Fn31601
func Fn31601(*base.Module,int32,int32)int32
//go:linkname Fn31607 github.com/mpyw/gophper-wasm/php/p250.Fn31607
func Fn31607(*base.Module,int32,int32)int32
//go:linkname Fn31610 github.com/mpyw/gophper-wasm/php/p267.Fn31610
func Fn31610(*base.Module,int32,int32)int32
//go:linkname Fn31618 github.com/mpyw/gophper-wasm/php/p78.Fn31618
func Fn31618(*base.Module,int32,int32,int32)int32
//go:linkname Fn31622 github.com/mpyw/gophper-wasm/php/p100.Fn31622
func Fn31622(*base.Module,int32,int32)int32
//go:linkname Fn31624 github.com/mpyw/gophper-wasm/php/p269.Fn31624
func Fn31624(*base.Module,int32)
//go:linkname Fn31636 github.com/mpyw/gophper-wasm/php/p152.Fn31636
func Fn31636(*base.Module,int32,int32,int32)int32
//go:linkname Fn31639 github.com/mpyw/gophper-wasm/php/p191.Fn31639
func Fn31639(*base.Module,int32,int32,int32)int32
//go:linkname Fn32061 github.com/mpyw/gophper-wasm/php/p271.Fn32061
func Fn32061(*base.Module,int32)int32
//go:linkname Fn33144 github.com/mpyw/gophper-wasm/php/p254.Fn33144
func Fn33144(*base.Module,int32,int32)int32
//go:linkname Fn33162 github.com/mpyw/gophper-wasm/php/p202.Fn33162
func Fn33162(*base.Module,int32,int32,int32)int32
//go:linkname Fn33436 github.com/mpyw/gophper-wasm/php/p128.Fn33436
func Fn33436(*base.Module,int32,int32)
//go:linkname Fn33477 github.com/mpyw/gophper-wasm/php/p265.Fn33477
func Fn33477(*base.Module,int32)
//go:linkname Fn33478 github.com/mpyw/gophper-wasm/php/p159.Fn33478
func Fn33478(*base.Module,int32,int32,int32,int32)
//go:linkname Fn33742 github.com/mpyw/gophper-wasm/php/p272.Fn33742
func Fn33742(*base.Module,int32)
//go:linkname Fn33788 github.com/mpyw/gophper-wasm/php/p267.Fn33788
func Fn33788(*base.Module,int32,int32)
//go:linkname Fn33789 github.com/mpyw/gophper-wasm/php/p267.Fn33789
func Fn33789(*base.Module,int32,int32)
//go:linkname Fn34214 github.com/mpyw/gophper-wasm/php/p268.Fn34214
func Fn34214(*base.Module,int32,int32)int32
//go:linkname Fn34278 github.com/mpyw/gophper-wasm/php/p208.Fn34278
func Fn34278(*base.Module,int32)int32
//go:linkname Fn34280 github.com/mpyw/gophper-wasm/php/p266.Fn34280
func Fn34280(*base.Module,int32)
//go:linkname Fn34397 github.com/mpyw/gophper-wasm/php/p272.Fn34397
func Fn34397(*base.Module,int32)int32
//go:linkname Fn34825 github.com/mpyw/gophper-wasm/php/p265.Fn34825
func Fn34825(*base.Module,int32)
//go:linkname Fn35251 github.com/mpyw/gophper-wasm/php/p227.Fn35251
func Fn35251(*base.Module,int32,int32,int32)int32
//go:linkname Fn35368 github.com/mpyw/gophper-wasm/php/p250.Fn35368
func Fn35368(*base.Module,int32)
//go:linkname Fn35414 github.com/mpyw/gophper-wasm/php/p241.Fn35414
func Fn35414(*base.Module,int32)int32
//go:linkname Fn35502 github.com/mpyw/gophper-wasm/php/p167.Fn35502
func Fn35502(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn35505 github.com/mpyw/gophper-wasm/php/p202.Fn35505
func Fn35505(*base.Module,int32,int32,int32)int32
//go:linkname Fn35514 github.com/mpyw/gophper-wasm/php/p271.Fn35514
func Fn35514(*base.Module,int32,int32)int32
//go:linkname Fn35518 github.com/mpyw/gophper-wasm/php/p152.Fn35518
func Fn35518(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn35521 github.com/mpyw/gophper-wasm/php/p267.Fn35521
func Fn35521(*base.Module,int32)int32
//go:linkname Fn35527 github.com/mpyw/gophper-wasm/php/p268.Fn35527
func Fn35527(*base.Module,int32,int32)int32
//go:linkname Fn35532 github.com/mpyw/gophper-wasm/php/p263.Fn35532
func Fn35532(*base.Module,int32,int32)int32
//go:linkname Fn35533 github.com/mpyw/gophper-wasm/php/p238.Fn35533
func Fn35533(*base.Module,int32,int32,int32)int32
//go:linkname Fn35554 github.com/mpyw/gophper-wasm/php/p247.Fn35554
func Fn35554(*base.Module,int32)int32
//go:linkname Fn35558 github.com/mpyw/gophper-wasm/php/p264.Fn35558
func Fn35558(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn35766 github.com/mpyw/gophper-wasm/php/p271.Fn35766
func Fn35766(*base.Module,int32)int32
//go:linkname Fn35789 github.com/mpyw/gophper-wasm/php/p248.Fn35789
func Fn35789(*base.Module,int32)int32
//go:linkname Fn35792 github.com/mpyw/gophper-wasm/php/p270.Fn35792
func Fn35792(*base.Module,int32)int64
//go:linkname Fn35793 github.com/mpyw/gophper-wasm/php/p246.Fn35793
func Fn35793(*base.Module,int32,int64)
//go:linkname Fn35799 github.com/mpyw/gophper-wasm/php/p262.Fn35799
func Fn35799(*base.Module,int32,int32,int32)int32
//go:linkname Fn35801 github.com/mpyw/gophper-wasm/php/p255.Fn35801
func Fn35801(*base.Module,int32)
//go:linkname Fn35802 github.com/mpyw/gophper-wasm/php/p252.Fn35802
func Fn35802(*base.Module,int32,int32,int64,int32)int32
//go:linkname Fn35833 github.com/mpyw/gophper-wasm/php/p238.Fn35833
func Fn35833(*base.Module,int32,int32,int32,int32)
//go:linkname Fn35836 github.com/mpyw/gophper-wasm/php/p221.Fn35836
func Fn35836(*base.Module,int32,int32)
//go:linkname Fn35902 github.com/mpyw/gophper-wasm/php/p248.Fn35902
func Fn35902(*base.Module,int32,int32,int32)int32
//go:linkname Fn36628 github.com/mpyw/gophper-wasm/php/p245.Fn36628
func Fn36628(*base.Module,int32)
//go:linkname Fn36637 github.com/mpyw/gophper-wasm/php/p246.Fn36637
func Fn36637(*base.Module,int32,int32)int32
//go:linkname Fn36643 github.com/mpyw/gophper-wasm/php/p242.Fn36643
func Fn36643(*base.Module,int32)
//go:linkname Fn36662 github.com/mpyw/gophper-wasm/php/p149.Fn36662
func Fn36662(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn36688 github.com/mpyw/gophper-wasm/php/p167.Fn36688
func Fn36688(*base.Module,int32)int32
//go:linkname Fn36699 github.com/mpyw/gophper-wasm/php/p248.Fn36699
func Fn36699(*base.Module,int32,int32)int32
//go:linkname Fn36709 github.com/mpyw/gophper-wasm/php/p145.Fn36709
func Fn36709(*base.Module,int32)int32
//go:linkname Fn36713 github.com/mpyw/gophper-wasm/php/p265.Fn36713
func Fn36713(*base.Module,int32,int32,int32)
//go:linkname Fn36714 github.com/mpyw/gophper-wasm/php/p269.Fn36714
func Fn36714(*base.Module,int32)int32
//go:linkname Fn36873 github.com/mpyw/gophper-wasm/php/p140.Fn36873
func Fn36873(*base.Module,int32,int32,int32)
//go:linkname Fn36874 github.com/mpyw/gophper-wasm/php/p118.Fn36874
func Fn36874(*base.Module,int32,int32)
//go:linkname Fn36875 github.com/mpyw/gophper-wasm/php/p158.Fn36875
func Fn36875(*base.Module,int32,int32)
//go:linkname Fn36876 github.com/mpyw/gophper-wasm/php/p136.Fn36876
func Fn36876(*base.Module,int32,int32,int32)
//go:linkname Fn36877 github.com/mpyw/gophper-wasm/php/p123.Fn36877
func Fn36877(*base.Module,int32,int32,int64,int64,int32)
//go:linkname Fn36998 github.com/mpyw/gophper-wasm/php/p219.Fn36998
func Fn36998(*base.Module,int32,int32,int32,int64,int32,int32)int32
//go:linkname Fn36999 github.com/mpyw/gophper-wasm/php/p221.Fn36999
func Fn36999(*base.Module,int32,int32,int32,int64,int32,int32)int32
//go:linkname Fn37028 github.com/mpyw/gophper-wasm/php/p268.Fn37028
func Fn37028(*base.Module,int32,int32)
//go:linkname Fn37029 github.com/mpyw/gophper-wasm/php/p254.Fn37029
func Fn37029(*base.Module,int32,int32,int32,int32)
//go:linkname Fn37033 github.com/mpyw/gophper-wasm/php/p154.Fn37033
func Fn37033(*base.Module,int32,int32,int32)int32
//go:linkname Fn37036 github.com/mpyw/gophper-wasm/php/p268.Fn37036
func Fn37036(*base.Module)
//go:linkname Fn37382 github.com/mpyw/gophper-wasm/php/p248.Fn37382
func Fn37382(*base.Module,int32)
//go:linkname Fn37398 github.com/mpyw/gophper-wasm/php/p272.Fn37398
func Fn37398(*base.Module,int32,int32,int32)
//go:linkname Fn37525 github.com/mpyw/gophper-wasm/php/p218.Fn37525
func Fn37525(*base.Module,int32,int32)int32
//go:linkname Fn37763 github.com/mpyw/gophper-wasm/php/p272.Fn37763
func Fn37763(*base.Module)
//go:linkname Fn37790 github.com/mpyw/gophper-wasm/php/p269.Fn37790
func Fn37790(*base.Module,int32,int32,int32,int32)
//go:linkname Fn37808 github.com/mpyw/gophper-wasm/php/p235.Fn37808
func Fn37808(*base.Module,int32)
//go:linkname Fn37838 github.com/mpyw/gophper-wasm/php/p272.Fn37838
func Fn37838(*base.Module,int32)int32
//go:linkname Fn37851 github.com/mpyw/gophper-wasm/php/p184.Fn37851
func Fn37851(*base.Module,int32,int32)int32
//go:linkname Fn37923 github.com/mpyw/gophper-wasm/php/p24.Fn37923
func Fn37923(*base.Module,int32)int32
//go:linkname Fn37934 github.com/mpyw/gophper-wasm/php/p253.Fn37934
func Fn37934(*base.Module,int32,int32)int32
//go:linkname Fn37939 github.com/mpyw/gophper-wasm/php/p187.Fn37939
func Fn37939(*base.Module,int32,int32,int32)int32
//go:linkname Fn37942 github.com/mpyw/gophper-wasm/php/p268.Fn37942
func Fn37942(*base.Module,int32,int32)int32
//go:linkname Fn37943 github.com/mpyw/gophper-wasm/php/p232.Fn37943
func Fn37943(*base.Module,int32,int32)int32
//go:linkname Fn37951 github.com/mpyw/gophper-wasm/php/p231.Fn37951
func Fn37951(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn37968 github.com/mpyw/gophper-wasm/php/p253.Fn37968
func Fn37968(*base.Module,int32)int32
//go:linkname Fn37980 github.com/mpyw/gophper-wasm/php/p263.Fn37980
func Fn37980(*base.Module,int32,int32,int32)int32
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
//go:linkname Fn37998 github.com/mpyw/gophper-wasm/php/p252.Fn37998
func Fn37998(*base.Module,int32,int32,int32)int32
//go:linkname Fn38000 github.com/mpyw/gophper-wasm/php/p96.Fn38000
func Fn38000(*base.Module,int32,int32,int32)int32
//go:linkname Fn38022 github.com/mpyw/gophper-wasm/php/p67.Fn38022
func Fn38022(*base.Module,int32)int32
//go:linkname Fn38023 github.com/mpyw/gophper-wasm/php/p130.Fn38023
func Fn38023(*base.Module,int32)
//go:linkname Fn38025 github.com/mpyw/gophper-wasm/php/p155.Fn38025
func Fn38025(*base.Module,int32,int32)int32
