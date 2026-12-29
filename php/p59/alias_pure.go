//go:build !arm64 && !amd64

package p59
import(base"github.com/mpyw/gophper-wasm/php/base"
_"unsafe"
)
//go:linkname Fn442 github.com/mpyw/gophper-wasm/php/p266.Fn442
func Fn442(*base.Module,int32)int32
//go:linkname Fn445 github.com/mpyw/gophper-wasm/php/p265.Fn445
func Fn445(*base.Module,int32,int32)
//go:linkname Fn446 github.com/mpyw/gophper-wasm/php/p271.Fn446
func Fn446(*base.Module,int32)int32
//go:linkname Fn1859 github.com/mpyw/gophper-wasm/php/p244.Fn1859
func Fn1859(*base.Module,int32,int32)
//go:linkname Fn5207 github.com/mpyw/gophper-wasm/php/p183.Fn5207
func Fn5207(*base.Module,int32)
//go:linkname Fn5211 github.com/mpyw/gophper-wasm/php/p203.Fn5211
func Fn5211(*base.Module,int32)
//go:linkname Fn5219 github.com/mpyw/gophper-wasm/php/p263.Fn5219
func Fn5219(*base.Module,int32,int32)int32
//go:linkname Fn5221 github.com/mpyw/gophper-wasm/php/p264.Fn5221
func Fn5221(*base.Module,int32,int32)int32
//go:linkname Fn5226 github.com/mpyw/gophper-wasm/php/p270.Fn5226
func Fn5226(*base.Module,int32,int32)
//go:linkname Fn10881 github.com/mpyw/gophper-wasm/php/p273.Fn10881
func Fn10881(*base.Module,int32)int32
//go:linkname Fn10898 github.com/mpyw/gophper-wasm/php/p70.Fn10898
func Fn10898(*base.Module,int32,int32,int32,int32)
//go:linkname Fn11415 github.com/mpyw/gophper-wasm/php/p226.Fn11415
func Fn11415(*base.Module,int32)
//go:linkname Fn11440 github.com/mpyw/gophper-wasm/php/p249.Fn11440
func Fn11440(*base.Module)int32
//go:linkname Fn11459 github.com/mpyw/gophper-wasm/php/p251.Fn11459
func Fn11459(*base.Module,int32)
//go:linkname Fn11510 github.com/mpyw/gophper-wasm/php/p266.Fn11510
func Fn11510(*base.Module,int32,int32,int32)
//go:linkname Fn11941 github.com/mpyw/gophper-wasm/php/p267.Fn11941
func Fn11941(*base.Module,int32,int32)int32
//go:linkname Fn12010 github.com/mpyw/gophper-wasm/php/p250.Fn12010
func Fn12010(*base.Module)int32
//go:linkname Fn13164 github.com/mpyw/gophper-wasm/php/p103.Fn13164
func Fn13164(*base.Module,int32,int32,int32,int32)
//go:linkname Fn13210 github.com/mpyw/gophper-wasm/php/p262.Fn13210
func Fn13210(*base.Module,int32,int32)
//go:linkname Fn13313 github.com/mpyw/gophper-wasm/php/p143.Fn13313
func Fn13313(*base.Module,int32)
//go:linkname Fn13327 github.com/mpyw/gophper-wasm/php/p260.Fn13327
func Fn13327(*base.Module,int32,int64)int32
//go:linkname Fn13523 github.com/mpyw/gophper-wasm/php/p180.Fn13523
func Fn13523(*base.Module,int32,int32,int32)
//go:linkname Fn13668 github.com/mpyw/gophper-wasm/php/p246.Fn13668
func Fn13668(*base.Module,int32)int32
//go:linkname Fn13773 github.com/mpyw/gophper-wasm/php/p189.Fn13773
func Fn13773(*base.Module,int32,int32)int64
//go:linkname Fn13788 github.com/mpyw/gophper-wasm/php/p205.Fn13788
func Fn13788(*base.Module,int32,int32,int32)int32
//go:linkname Fn13789 github.com/mpyw/gophper-wasm/php/p172.Fn13789
func Fn13789(*base.Module,int32,int32,int32)int32
//go:linkname Fn13790 github.com/mpyw/gophper-wasm/php/p230.Fn13790
func Fn13790(*base.Module,int32,int32)int32
//go:linkname Fn13791 github.com/mpyw/gophper-wasm/php/p209.Fn13791
func Fn13791(*base.Module,int32,int32)int32
//go:linkname Fn13792 github.com/mpyw/gophper-wasm/php/p216.Fn13792
func Fn13792(*base.Module,int32,int32)int32
//go:linkname Fn13793 github.com/mpyw/gophper-wasm/php/p193.Fn13793
func Fn13793(*base.Module,int32,int32)int32
//go:linkname Fn13872 github.com/mpyw/gophper-wasm/php/p269.Fn13872
func Fn13872(*base.Module,int32,int32,int32)
//go:linkname Fn13876 github.com/mpyw/gophper-wasm/php/p249.Fn13876
func Fn13876(*base.Module,int32,int32,int32)
//go:linkname Fn13884 github.com/mpyw/gophper-wasm/php/p241.Fn13884
func Fn13884(*base.Module)int32
//go:linkname Fn14434 github.com/mpyw/gophper-wasm/php/p265.Fn14434
func Fn14434(*base.Module,int32)
//go:linkname Fn14436 github.com/mpyw/gophper-wasm/php/p247.Fn14436
func Fn14436(*base.Module,int32,int32,int32)
//go:linkname Fn14437 github.com/mpyw/gophper-wasm/php/p261.Fn14437
func Fn14437(*base.Module,int32,int32)int32
//go:linkname Fn14443 github.com/mpyw/gophper-wasm/php/p264.Fn14443
func Fn14443(*base.Module,int32,int32)int32
//go:linkname Fn14444 github.com/mpyw/gophper-wasm/php/p265.Fn14444
func Fn14444(*base.Module,int32,int32)int32
//go:linkname Fn14447 github.com/mpyw/gophper-wasm/php/p239.Fn14447
func Fn14447(*base.Module,int32,int32)int32
//go:linkname Fn14450 github.com/mpyw/gophper-wasm/php/p269.Fn14450
func Fn14450(*base.Module,int32,int32,int32,int32)
//go:linkname Fn14527 github.com/mpyw/gophper-wasm/php/p249.Fn14527
func Fn14527(*base.Module,int32)int32
//go:linkname Fn14530 github.com/mpyw/gophper-wasm/php/p260.Fn14530
func Fn14530(*base.Module,int32,int32)int32
//go:linkname Fn14535 github.com/mpyw/gophper-wasm/php/p261.Fn14535
func Fn14535(*base.Module,int32,int32)
//go:linkname Fn14574 github.com/mpyw/gophper-wasm/php/p255.Fn14574
func Fn14574(*base.Module,int32,int32)
//go:linkname Fn14607 github.com/mpyw/gophper-wasm/php/p271.Fn14607
func Fn14607(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn14611 github.com/mpyw/gophper-wasm/php/p271.Fn14611
func Fn14611(*base.Module,int32,int32,int32,int32)
//go:linkname Fn14626 github.com/mpyw/gophper-wasm/php/p269.Fn14626
func Fn14626(*base.Module,int32,int32)int32
//go:linkname Fn14629 github.com/mpyw/gophper-wasm/php/p269.Fn14629
func Fn14629(*base.Module,int32,int32)int32
//go:linkname Fn14630 github.com/mpyw/gophper-wasm/php/p266.Fn14630
func Fn14630(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn14631 github.com/mpyw/gophper-wasm/php/p249.Fn14631
func Fn14631(*base.Module,int32,int32,int32,int32)
//go:linkname Fn14679 github.com/mpyw/gophper-wasm/php/p266.Fn14679
func Fn14679(*base.Module,int32,int32)int32
//go:linkname Fn14680 github.com/mpyw/gophper-wasm/php/p244.Fn14680
func Fn14680(*base.Module,int32,int32)
//go:linkname Fn14682 github.com/mpyw/gophper-wasm/php/p237.Fn14682
func Fn14682(*base.Module,int32,int32)
//go:linkname Fn14683 github.com/mpyw/gophper-wasm/php/p254.Fn14683
func Fn14683(*base.Module,int32,int32)
//go:linkname Fn14684 github.com/mpyw/gophper-wasm/php/p243.Fn14684
func Fn14684(*base.Module,int32,int32)
//go:linkname Fn14685 github.com/mpyw/gophper-wasm/php/p226.Fn14685
func Fn14685(*base.Module,int32,int32)
//go:linkname Fn14686 github.com/mpyw/gophper-wasm/php/p254.Fn14686
func Fn14686(*base.Module,int32,int32)
//go:linkname Fn14689 github.com/mpyw/gophper-wasm/php/p127.Fn14689
func Fn14689(*base.Module,int32,int32)
//go:linkname Fn14698 github.com/mpyw/gophper-wasm/php/p240.Fn14698
func Fn14698(*base.Module,int32,int32,int32,int32)
//go:linkname Fn14699 github.com/mpyw/gophper-wasm/php/p204.Fn14699
func Fn14699(*base.Module,int32,int32,int32,int32)
//go:linkname Fn14700 github.com/mpyw/gophper-wasm/php/p255.Fn14700
func Fn14700(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn14713 github.com/mpyw/gophper-wasm/php/p271.Fn14713
func Fn14713(*base.Module,int32)int32
//go:linkname Fn14717 github.com/mpyw/gophper-wasm/php/p228.Fn14717
func Fn14717(*base.Module,int32,int32)
//go:linkname Fn14718 github.com/mpyw/gophper-wasm/php/p266.Fn14718
func Fn14718(*base.Module,int32,int32)int32
//go:linkname Fn14722 github.com/mpyw/gophper-wasm/php/p250.Fn14722
func Fn14722(*base.Module,int32,int32,int32)
//go:linkname Fn14723 github.com/mpyw/gophper-wasm/php/p268.Fn14723
func Fn14723(*base.Module,int32)int32
//go:linkname Fn14725 github.com/mpyw/gophper-wasm/php/p243.Fn14725
func Fn14725(*base.Module,int32,int32)
//go:linkname Fn14727 github.com/mpyw/gophper-wasm/php/p268.Fn14727
func Fn14727(*base.Module,int32)int32
//go:linkname Fn14729 github.com/mpyw/gophper-wasm/php/p262.Fn14729
func Fn14729(*base.Module,int32)int32
//go:linkname Fn14731 github.com/mpyw/gophper-wasm/php/p261.Fn14731
func Fn14731(*base.Module,int32,int32)int32
//go:linkname Fn14733 github.com/mpyw/gophper-wasm/php/p249.Fn14733
func Fn14733(*base.Module,int32)
//go:linkname Fn14742 github.com/mpyw/gophper-wasm/php/p262.Fn14742
func Fn14742(*base.Module,int32,int32,int32)int32
//go:linkname Fn14759 github.com/mpyw/gophper-wasm/php/p168.Fn14759
func Fn14759(*base.Module,int32,int32)
//go:linkname Fn14760 github.com/mpyw/gophper-wasm/php/p162.Fn14760
func Fn14760(*base.Module,int32,int32)
//go:linkname Fn14772 github.com/mpyw/gophper-wasm/php/p203.Fn14772
func Fn14772(*base.Module,int32,int32)
//go:linkname Fn15097 github.com/mpyw/gophper-wasm/php/p255.Fn15097
func Fn15097(*base.Module,int32)
//go:linkname Fn15102 github.com/mpyw/gophper-wasm/php/p271.Fn15102
func Fn15102(*base.Module,int32,int32,int32)int32
//go:linkname Fn15106 github.com/mpyw/gophper-wasm/php/p271.Fn15106
func Fn15106(*base.Module,int32,int32,int32)int32
//go:linkname Fn15147 github.com/mpyw/gophper-wasm/php/p200.Fn15147
func Fn15147(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn15163 github.com/mpyw/gophper-wasm/php/p201.Fn15163
func Fn15163(*base.Module,int32)int32
//go:linkname Fn15170 github.com/mpyw/gophper-wasm/php/p233.Fn15170
func Fn15170(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn15173 github.com/mpyw/gophper-wasm/php/p271.Fn15173
func Fn15173(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn15358 github.com/mpyw/gophper-wasm/php/p98.Fn15358
func Fn15358(*base.Module,int32)
//go:linkname Fn15361 github.com/mpyw/gophper-wasm/php/p205.Fn15361
func Fn15361(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn15365 github.com/mpyw/gophper-wasm/php/p251.Fn15365
func Fn15365(*base.Module,int32)int32
//go:linkname Fn15366 github.com/mpyw/gophper-wasm/php/p98.Fn15366
func Fn15366(*base.Module,int32)
//go:linkname Fn15401 github.com/mpyw/gophper-wasm/php/p245.Fn15401
func Fn15401(*base.Module,int32)
//go:linkname Fn15408 github.com/mpyw/gophper-wasm/php/p251.Fn15408
func Fn15408(*base.Module,int32)int32
//go:linkname Fn15411 github.com/mpyw/gophper-wasm/php/p96.Fn15411
func Fn15411(*base.Module,int32,int32)int32
//go:linkname Fn15432 github.com/mpyw/gophper-wasm/php/p271.Fn15432
func Fn15432(*base.Module,int32)int32
//go:linkname Fn15577 github.com/mpyw/gophper-wasm/php/p263.Fn15577
func Fn15577(*base.Module,int32,int32)int32
//go:linkname Fn15578 github.com/mpyw/gophper-wasm/php/p261.Fn15578
func Fn15578(*base.Module,int32)int32
//go:linkname Fn15584 github.com/mpyw/gophper-wasm/php/p265.Fn15584
func Fn15584(*base.Module,int32,int32)int32
//go:linkname Fn15636 github.com/mpyw/gophper-wasm/php/p251.Fn15636
func Fn15636(*base.Module,int32,int32)int32
//go:linkname Fn15686 github.com/mpyw/gophper-wasm/php/p230.Fn15686
func Fn15686(*base.Module,int32)
//go:linkname Fn15690 github.com/mpyw/gophper-wasm/php/p248.Fn15690
func Fn15690(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn15691 github.com/mpyw/gophper-wasm/php/p142.Fn15691
func Fn15691(*base.Module,int32)
//go:linkname Fn15692 github.com/mpyw/gophper-wasm/php/p112.Fn15692
func Fn15692(*base.Module,int32)
//go:linkname Fn15902 github.com/mpyw/gophper-wasm/php/p118.Fn15902
func Fn15902(*base.Module,int32,int32,int32)int32
//go:linkname Fn15910 github.com/mpyw/gophper-wasm/php/p242.Fn15910
func Fn15910(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn15912 github.com/mpyw/gophper-wasm/php/p212.Fn15912
func Fn15912(*base.Module,int32,int32)int32
//go:linkname Fn15916 github.com/mpyw/gophper-wasm/php/p164.Fn15916
func Fn15916(*base.Module,int32,int32,int32)int32
//go:linkname Fn15917 github.com/mpyw/gophper-wasm/php/p242.Fn15917
func Fn15917(*base.Module,int32,int32)
//go:linkname Fn15919 github.com/mpyw/gophper-wasm/php/p250.Fn15919
func Fn15919(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn15999 github.com/mpyw/gophper-wasm/php/p201.Fn15999
func Fn15999(*base.Module,int32,int32)
//go:linkname Fn16142 github.com/mpyw/gophper-wasm/php/p232.Fn16142
func Fn16142(*base.Module,int32)
//go:linkname Fn16157 github.com/mpyw/gophper-wasm/php/p247.Fn16157
func Fn16157(*base.Module,int32)
//go:linkname Fn24486 github.com/mpyw/gophper-wasm/php/p257.Fn24486
func Fn24486(*base.Module,int32,int32,int32)
//go:linkname Fn24489 github.com/mpyw/gophper-wasm/php/p265.Fn24489
func Fn24489(*base.Module,int32,int32,int32)
//go:linkname Fn24494 github.com/mpyw/gophper-wasm/php/p254.Fn24494
func Fn24494(*base.Module,int32,int32,int32)
//go:linkname Fn24526 github.com/mpyw/gophper-wasm/php/p235.Fn24526
func Fn24526(*base.Module,int32,int32)int32
//go:linkname Fn24649 github.com/mpyw/gophper-wasm/php/p259.Fn24649
func Fn24649(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn24650 github.com/mpyw/gophper-wasm/php/p213.Fn24650
func Fn24650(*base.Module,int32,int32,int32)int32
//go:linkname Fn24666 github.com/mpyw/gophper-wasm/php/p262.Fn24666
func Fn24666(*base.Module,int32,int32)
//go:linkname Fn24725 github.com/mpyw/gophper-wasm/php/p76.Fn24725
func Fn24725(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn24729 github.com/mpyw/gophper-wasm/php/p271.Fn24729
func Fn24729(*base.Module,int32,int32)int32
//go:linkname Fn24797 github.com/mpyw/gophper-wasm/php/p264.Fn24797
func Fn24797(*base.Module,int32,int32)
//go:linkname Fn25063 github.com/mpyw/gophper-wasm/php/p267.Fn25063
func Fn25063(*base.Module,int32,int32,int32)int32
//go:linkname Fn25067 github.com/mpyw/gophper-wasm/php/p266.Fn25067
func Fn25067(*base.Module,int32,int32)int32
//go:linkname Fn25068 github.com/mpyw/gophper-wasm/php/p263.Fn25068
func Fn25068(*base.Module,int32,int32)int32
//go:linkname Fn25070 github.com/mpyw/gophper-wasm/php/p265.Fn25070
func Fn25070(*base.Module,int32)
//go:linkname Fn25108 github.com/mpyw/gophper-wasm/php/p265.Fn25108
func Fn25108(*base.Module,int32,int32)int32
//go:linkname Fn25109 github.com/mpyw/gophper-wasm/php/p264.Fn25109
func Fn25109(*base.Module,int32,int32)int32
//go:linkname Fn25110 github.com/mpyw/gophper-wasm/php/p252.Fn25110
func Fn25110(*base.Module,int32,int32,int32)int32
//go:linkname Fn25153 github.com/mpyw/gophper-wasm/php/p268.Fn25153
func Fn25153(*base.Module,int32)
//go:linkname Fn25226 github.com/mpyw/gophper-wasm/php/p253.Fn25226
func Fn25226(*base.Module,int32)
//go:linkname Fn25228 github.com/mpyw/gophper-wasm/php/p127.Fn25228
func Fn25228(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn25389 github.com/mpyw/gophper-wasm/php/p272.Fn25389
func Fn25389(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn25394 github.com/mpyw/gophper-wasm/php/p232.Fn25394
func Fn25394(*base.Module,int32,int32,int32)int32
//go:linkname Fn25395 github.com/mpyw/gophper-wasm/php/p236.Fn25395
func Fn25395(*base.Module,int32,int32)int32
//go:linkname Fn25396 github.com/mpyw/gophper-wasm/php/p269.Fn25396
func Fn25396(*base.Module,int32,int32,int32)int32
//go:linkname Fn26104 github.com/mpyw/gophper-wasm/php/p154.Fn26104
func Fn26104(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn26107 github.com/mpyw/gophper-wasm/php/p265.Fn26107
func Fn26107(*base.Module,int32)
//go:linkname Fn26111 github.com/mpyw/gophper-wasm/php/p267.Fn26111
func Fn26111(*base.Module,int32,int32)int32
//go:linkname Fn26112 github.com/mpyw/gophper-wasm/php/p273.Fn26112
func Fn26112(*base.Module,int32)int32
//go:linkname Fn27212 github.com/mpyw/gophper-wasm/php/p163.Fn27212
func Fn27212(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn32384 github.com/mpyw/gophper-wasm/php/p131.Fn32384
func Fn32384(*base.Module,int32,int32,int32)int32
//go:linkname Fn32385 github.com/mpyw/gophper-wasm/php/p166.Fn32385
func Fn32385(*base.Module,int32,int32,int32)int32
//go:linkname Fn32389 github.com/mpyw/gophper-wasm/php/p147.Fn32389
func Fn32389(*base.Module,int32,int32,int32,int32,int32,float64,int32)float64
//go:linkname Fn35164 github.com/mpyw/gophper-wasm/php/p143.Fn35164
func Fn35164(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn37099 github.com/mpyw/gophper-wasm/php/p235.Fn37099
func Fn37099(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn37131 github.com/mpyw/gophper-wasm/php/p163.Fn37131
func Fn37131(*base.Module,int32,int32,int32)int32
//go:linkname Fn37144 github.com/mpyw/gophper-wasm/php/p271.Fn37144
func Fn37144(*base.Module,int32)
//go:linkname Fn37145 github.com/mpyw/gophper-wasm/php/p216.Fn37145
func Fn37145(*base.Module,int32)
//go:linkname Fn37146 github.com/mpyw/gophper-wasm/php/p171.Fn37146
func Fn37146(*base.Module,int32,int32)int32
//go:linkname Fn37147 github.com/mpyw/gophper-wasm/php/p167.Fn37147
func Fn37147(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn37168 github.com/mpyw/gophper-wasm/php/p269.Fn37168
func Fn37168(*base.Module,int32)
//go:linkname Fn37180 github.com/mpyw/gophper-wasm/php/p271.Fn37180
func Fn37180(*base.Module)
//go:linkname Fn37220 github.com/mpyw/gophper-wasm/php/p129.Fn37220
func Fn37220(*base.Module,int32,int32)int32
//go:linkname Fn37221 github.com/mpyw/gophper-wasm/php/p175.Fn37221
func Fn37221(*base.Module,int32)
//go:linkname Fn37240 github.com/mpyw/gophper-wasm/php/p171.Fn37240
func Fn37240(*base.Module,int32,int32,int32)
//go:linkname Fn37241 github.com/mpyw/gophper-wasm/php/p121.Fn37241
func Fn37241(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn37245 github.com/mpyw/gophper-wasm/php/p237.Fn37245
func Fn37245(*base.Module,int32,int32)
//go:linkname Fn37253 github.com/mpyw/gophper-wasm/php/p212.Fn37253
func Fn37253(*base.Module,int32,int32)
//go:linkname Fn37745 github.com/mpyw/gophper-wasm/php/p272.Fn37745
func Fn37745(*base.Module,int32,int64,int32)int32
//go:linkname Fn37814 github.com/mpyw/gophper-wasm/php/p270.Fn37814
func Fn37814(*base.Module,int32,int32)int32
//go:linkname Fn37822 github.com/mpyw/gophper-wasm/php/p270.Fn37822
func Fn37822(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn37923 github.com/mpyw/gophper-wasm/php/p24.Fn37923
func Fn37923(*base.Module,int32)int32
//go:linkname Fn37934 github.com/mpyw/gophper-wasm/php/p253.Fn37934
func Fn37934(*base.Module,int32,int32)int32
//go:linkname Fn37939 github.com/mpyw/gophper-wasm/php/p187.Fn37939
func Fn37939(*base.Module,int32,int32,int32)int32
//go:linkname Fn37951 github.com/mpyw/gophper-wasm/php/p231.Fn37951
func Fn37951(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn37958 github.com/mpyw/gophper-wasm/php/p270.Fn37958
func Fn37958(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn37972 github.com/mpyw/gophper-wasm/php/p173.Fn37972
func Fn37972(*base.Module,int32,int32,int32,int32)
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
