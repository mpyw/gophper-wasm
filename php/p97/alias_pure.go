//go:build !arm64 && !amd64

package p97
import(base"github.com/mpyw/gophper-wasm/php/base"
_"unsafe"
)
//go:linkname Fn675 github.com/mpyw/gophper-wasm/php/p3.Fn675
func Fn675(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn694 github.com/mpyw/gophper-wasm/php/p270.Fn694
func Fn694(*base.Module,int32,int32)int32
//go:linkname Fn695 github.com/mpyw/gophper-wasm/php/p261.Fn695
func Fn695(*base.Module,int32,int32)int32
//go:linkname Fn696 github.com/mpyw/gophper-wasm/php/p271.Fn696
func Fn696(*base.Module,int32)
//go:linkname Fn2601 github.com/mpyw/gophper-wasm/php/p178.Fn2601
func Fn2601(*base.Module,int32,int32,int32)int32
//go:linkname Fn2602 github.com/mpyw/gophper-wasm/php/p85.Fn2602
func Fn2602(*base.Module,int32,float64,float64,int32,int32)int32
//go:linkname Fn2712 github.com/mpyw/gophper-wasm/php/p223.Fn2712
func Fn2712(*base.Module,int32,int32)int32
//go:linkname Fn2713 github.com/mpyw/gophper-wasm/php/p249.Fn2713
func Fn2713(*base.Module,int32)
//go:linkname Fn2721 github.com/mpyw/gophper-wasm/php/p106.Fn2721
func Fn2721(*base.Module,int32,int32,int32,int32)
//go:linkname Fn2746 github.com/mpyw/gophper-wasm/php/p202.Fn2746
func Fn2746(*base.Module,int32)int32
//go:linkname Fn7728 github.com/mpyw/gophper-wasm/php/p251.Fn7728
func Fn7728(*base.Module,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn7880 github.com/mpyw/gophper-wasm/php/p251.Fn7880
func Fn7880(*base.Module,int32)
//go:linkname Fn9274 github.com/mpyw/gophper-wasm/php/p215.Fn9274
func Fn9274(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn9948 github.com/mpyw/gophper-wasm/php/p271.Fn9948
func Fn9948(*base.Module,int32,int32,int32)
//go:linkname Fn9962 github.com/mpyw/gophper-wasm/php/p228.Fn9962
func Fn9962(*base.Module,int32,int32)int32
//go:linkname Fn9968 github.com/mpyw/gophper-wasm/php/p246.Fn9968
func Fn9968(*base.Module,int32,int32)int32
//go:linkname Fn9969 github.com/mpyw/gophper-wasm/php/p239.Fn9969
func Fn9969(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn9971 github.com/mpyw/gophper-wasm/php/p239.Fn9971
func Fn9971(*base.Module,int32,int32,int32)
//go:linkname Fn9972 github.com/mpyw/gophper-wasm/php/p227.Fn9972
func Fn9972(*base.Module,int32,int32,int32)int32
//go:linkname Fn10479 github.com/mpyw/gophper-wasm/php/p211.Fn10479
func Fn10479(*base.Module,int32,int32,int32,int64,int64,int64,int32)int32
//go:linkname Fn10881 github.com/mpyw/gophper-wasm/php/p273.Fn10881
func Fn10881(*base.Module,int32)int32
//go:linkname Fn10898 github.com/mpyw/gophper-wasm/php/p70.Fn10898
func Fn10898(*base.Module,int32,int32,int32,int32)
//go:linkname Fn11016 github.com/mpyw/gophper-wasm/php/p193.Fn11016
func Fn11016(*base.Module,int32,int32,int32)int32
//go:linkname Fn11020 github.com/mpyw/gophper-wasm/php/p174.Fn11020
func Fn11020(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11088 github.com/mpyw/gophper-wasm/php/p270.Fn11088
func Fn11088(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11250 github.com/mpyw/gophper-wasm/php/p223.Fn11250
func Fn11250(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11415 github.com/mpyw/gophper-wasm/php/p226.Fn11415
func Fn11415(*base.Module,int32)
//go:linkname Fn11437 github.com/mpyw/gophper-wasm/php/p249.Fn11437
func Fn11437(*base.Module)int32
//go:linkname Fn11440 github.com/mpyw/gophper-wasm/php/p249.Fn11440
func Fn11440(*base.Module)int32
//go:linkname Fn11462 github.com/mpyw/gophper-wasm/php/p29.Fn11462
func Fn11462(*base.Module,int32)int32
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
//go:linkname Fn11516 github.com/mpyw/gophper-wasm/php/p272.Fn11516
func Fn11516(*base.Module,int32)
//go:linkname Fn11538 github.com/mpyw/gophper-wasm/php/p270.Fn11538
func Fn11538(*base.Module,int32,int32,int32)int32
//go:linkname Fn11547 github.com/mpyw/gophper-wasm/php/p165.Fn11547
func Fn11547(*base.Module,int32,int32)int32
//go:linkname Fn11550 github.com/mpyw/gophper-wasm/php/p258.Fn11550
func Fn11550(*base.Module,int32,int32,int32,int64)
//go:linkname Fn11551 github.com/mpyw/gophper-wasm/php/p259.Fn11551
func Fn11551(*base.Module,int32,int32,int32)
//go:linkname Fn11552 github.com/mpyw/gophper-wasm/php/p258.Fn11552
func Fn11552(*base.Module,int32,int32,int32,int32)
//go:linkname Fn11555 github.com/mpyw/gophper-wasm/php/p246.Fn11555
func Fn11555(*base.Module,int32,int32,int32,int32)
//go:linkname Fn11556 github.com/mpyw/gophper-wasm/php/p247.Fn11556
func Fn11556(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn11557 github.com/mpyw/gophper-wasm/php/p261.Fn11557
func Fn11557(*base.Module,int32,int32,int32,int32)
//go:linkname Fn11571 github.com/mpyw/gophper-wasm/php/p260.Fn11571
func Fn11571(*base.Module,int32,int32)
//go:linkname Fn11572 github.com/mpyw/gophper-wasm/php/p261.Fn11572
func Fn11572(*base.Module,int32,int32,int32)
//go:linkname Fn11622 github.com/mpyw/gophper-wasm/php/p265.Fn11622
func Fn11622(*base.Module,int32,int32)int32
//go:linkname Fn11832 github.com/mpyw/gophper-wasm/php/p101.Fn11832
func Fn11832(*base.Module,int32,int32)int32
//go:linkname Fn11837 github.com/mpyw/gophper-wasm/php/p237.Fn11837
func Fn11837(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11888 github.com/mpyw/gophper-wasm/php/p150.Fn11888
func Fn11888(*base.Module,int32,int32)
//go:linkname Fn11889 github.com/mpyw/gophper-wasm/php/p210.Fn11889
func Fn11889(*base.Module,int32,int32)
//go:linkname Fn11970 github.com/mpyw/gophper-wasm/php/p254.Fn11970
func Fn11970(*base.Module,int32,int32,int64)int32
//go:linkname Fn11991 github.com/mpyw/gophper-wasm/php/p263.Fn11991
func Fn11991(*base.Module,int32,int64,int32,int32)int32
//go:linkname Fn12017 github.com/mpyw/gophper-wasm/php/p267.Fn12017
func Fn12017(*base.Module)int32
//go:linkname Fn12023 github.com/mpyw/gophper-wasm/php/p243.Fn12023
func Fn12023(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn12052 github.com/mpyw/gophper-wasm/php/p268.Fn12052
func Fn12052(*base.Module,int32)
//go:linkname Fn12056 github.com/mpyw/gophper-wasm/php/p248.Fn12056
func Fn12056(*base.Module,int32,int32)
//go:linkname Fn12057 github.com/mpyw/gophper-wasm/php/p256.Fn12057
func Fn12057(*base.Module,int32,int32,int32)int32
//go:linkname Fn12084 github.com/mpyw/gophper-wasm/php/p272.Fn12084
func Fn12084(*base.Module,int32)
//go:linkname Fn12092 github.com/mpyw/gophper-wasm/php/p229.Fn12092
func Fn12092(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn12104 github.com/mpyw/gophper-wasm/php/p184.Fn12104
func Fn12104(*base.Module,int32,int32,int32)int32
//go:linkname Fn12109 github.com/mpyw/gophper-wasm/php/p176.Fn12109
func Fn12109(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn13207 github.com/mpyw/gophper-wasm/php/p178.Fn13207
func Fn13207(*base.Module,int32)
//go:linkname Fn13251 github.com/mpyw/gophper-wasm/php/p214.Fn13251
func Fn13251(*base.Module,int32,int32,int32)int32
//go:linkname Fn13254 github.com/mpyw/gophper-wasm/php/p193.Fn13254
func Fn13254(*base.Module)int32
//go:linkname Fn13257 github.com/mpyw/gophper-wasm/php/p252.Fn13257
func Fn13257(*base.Module,int32)int32
//go:linkname Fn13279 github.com/mpyw/gophper-wasm/php/p55.Fn13279
func Fn13279(*base.Module,int32)int32
//go:linkname Fn13285 github.com/mpyw/gophper-wasm/php/p242.Fn13285
func Fn13285(*base.Module,int32,int32,int32)int32
//go:linkname Fn13315 github.com/mpyw/gophper-wasm/php/p177.Fn13315
func Fn13315(*base.Module,int32)
//go:linkname Fn13325 github.com/mpyw/gophper-wasm/php/p252.Fn13325
func Fn13325(*base.Module,int32,int32)int32
//go:linkname Fn13327 github.com/mpyw/gophper-wasm/php/p260.Fn13327
func Fn13327(*base.Module,int32,int64)int32
//go:linkname Fn13460 github.com/mpyw/gophper-wasm/php/p271.Fn13460
func Fn13460(*base.Module,int32)
//go:linkname Fn13491 github.com/mpyw/gophper-wasm/php/p270.Fn13491
func Fn13491(*base.Module,int32)int32
//go:linkname Fn13494 github.com/mpyw/gophper-wasm/php/p107.Fn13494
func Fn13494(*base.Module,int32)int32
//go:linkname Fn13540 github.com/mpyw/gophper-wasm/php/p270.Fn13540
func Fn13540(*base.Module,int32)int32
//go:linkname Fn13545 github.com/mpyw/gophper-wasm/php/p272.Fn13545
func Fn13545(*base.Module)
//go:linkname Fn13547 github.com/mpyw/gophper-wasm/php/p265.Fn13547
func Fn13547(*base.Module,int32,int32)int32
//go:linkname Fn13548 github.com/mpyw/gophper-wasm/php/p267.Fn13548
func Fn13548(*base.Module,int32,int32,int32)
//go:linkname Fn13551 github.com/mpyw/gophper-wasm/php/p206.Fn13551
func Fn13551(*base.Module,int32,int32)int32
//go:linkname Fn13557 github.com/mpyw/gophper-wasm/php/p237.Fn13557
func Fn13557(*base.Module,int32,int32)
//go:linkname Fn13561 github.com/mpyw/gophper-wasm/php/p269.Fn13561
func Fn13561(*base.Module,int32,int32)
//go:linkname Fn13562 github.com/mpyw/gophper-wasm/php/p255.Fn13562
func Fn13562(*base.Module,int32,int32)int32
//go:linkname Fn13596 github.com/mpyw/gophper-wasm/php/p232.Fn13596
func Fn13596(*base.Module,int32)
//go:linkname Fn13604 github.com/mpyw/gophper-wasm/php/p156.Fn13604
func Fn13604(*base.Module,int32,int32)
//go:linkname Fn13638 github.com/mpyw/gophper-wasm/php/p271.Fn13638
func Fn13638(*base.Module,int32,int32)int64
//go:linkname Fn13641 github.com/mpyw/gophper-wasm/php/p182.Fn13641
func Fn13641(*base.Module,int32,int32)int64
//go:linkname Fn13654 github.com/mpyw/gophper-wasm/php/p233.Fn13654
func Fn13654(*base.Module,int32)float64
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
//go:linkname Fn13860 github.com/mpyw/gophper-wasm/php/p263.Fn13860
func Fn13860(*base.Module)
//go:linkname Fn13870 github.com/mpyw/gophper-wasm/php/p268.Fn13870
func Fn13870(*base.Module,int32,int32,int32)
//go:linkname Fn13872 github.com/mpyw/gophper-wasm/php/p269.Fn13872
func Fn13872(*base.Module,int32,int32,int32)
//go:linkname Fn13876 github.com/mpyw/gophper-wasm/php/p249.Fn13876
func Fn13876(*base.Module,int32,int32,int32)
//go:linkname Fn13878 github.com/mpyw/gophper-wasm/php/p261.Fn13878
func Fn13878(*base.Module,int32,int32)
//go:linkname Fn13880 github.com/mpyw/gophper-wasm/php/p261.Fn13880
func Fn13880(*base.Module,int32,int32)
//go:linkname Fn14042 github.com/mpyw/gophper-wasm/php/p200.Fn14042
func Fn14042(*base.Module,int32)int32
//go:linkname Fn14053 github.com/mpyw/gophper-wasm/php/p142.Fn14053
func Fn14053(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn14072 github.com/mpyw/gophper-wasm/php/p241.Fn14072
func Fn14072(*base.Module,int32)int32
//go:linkname Fn14097 github.com/mpyw/gophper-wasm/php/p134.Fn14097
func Fn14097(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn14104 github.com/mpyw/gophper-wasm/php/p262.Fn14104
func Fn14104(*base.Module,int32,int32)int32
//go:linkname Fn14105 github.com/mpyw/gophper-wasm/php/p261.Fn14105
func Fn14105(*base.Module,int32,int32)int32
//go:linkname Fn14365 github.com/mpyw/gophper-wasm/php/p271.Fn14365
func Fn14365(*base.Module,int32,int32)
//go:linkname Fn14437 github.com/mpyw/gophper-wasm/php/p261.Fn14437
func Fn14437(*base.Module,int32,int32)int32
//go:linkname Fn14450 github.com/mpyw/gophper-wasm/php/p269.Fn14450
func Fn14450(*base.Module,int32,int32,int32,int32)
//go:linkname Fn14676 github.com/mpyw/gophper-wasm/php/p263.Fn14676
func Fn14676(*base.Module,int32,int32,int32)
//go:linkname Fn14701 github.com/mpyw/gophper-wasm/php/p245.Fn14701
func Fn14701(*base.Module,int32,int32,int32)int32
//go:linkname Fn14702 github.com/mpyw/gophper-wasm/php/p211.Fn14702
func Fn14702(*base.Module,int32,int32,int32)
//go:linkname Fn14703 github.com/mpyw/gophper-wasm/php/p206.Fn14703
func Fn14703(*base.Module,int32,int32,int32)
//go:linkname Fn14716 github.com/mpyw/gophper-wasm/php/p231.Fn14716
func Fn14716(*base.Module,int32,int32)
//go:linkname Fn14721 github.com/mpyw/gophper-wasm/php/p265.Fn14721
func Fn14721(*base.Module,int32,int32)
//go:linkname Fn14722 github.com/mpyw/gophper-wasm/php/p250.Fn14722
func Fn14722(*base.Module,int32,int32,int32)
//go:linkname Fn14848 github.com/mpyw/gophper-wasm/php/p32.Fn14848
func Fn14848(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn15043 github.com/mpyw/gophper-wasm/php/p195.Fn15043
func Fn15043(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn15578 github.com/mpyw/gophper-wasm/php/p261.Fn15578
func Fn15578(*base.Module,int32)int32
//go:linkname Fn15684 github.com/mpyw/gophper-wasm/php/p261.Fn15684
func Fn15684(*base.Module,int32,int32,int32)
//go:linkname Fn15743 github.com/mpyw/gophper-wasm/php/p199.Fn15743
func Fn15743(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn15744 github.com/mpyw/gophper-wasm/php/p225.Fn15744
func Fn15744(*base.Module,int32)
//go:linkname Fn17928 github.com/mpyw/gophper-wasm/php/p74.Fn17928
func Fn17928(*base.Module)
//go:linkname Fn17929 github.com/mpyw/gophper-wasm/php/p74.Fn17929
func Fn17929(*base.Module,int32,int32,int32)
//go:linkname Fn17930 github.com/mpyw/gophper-wasm/php/p74.Fn17930
func Fn17930(*base.Module,int32,int32,int32,int32)
//go:linkname Fn18829 github.com/mpyw/gophper-wasm/php/p267.Fn18829
func Fn18829(*base.Module,int32,int32,int32)
//go:linkname Fn18841 github.com/mpyw/gophper-wasm/php/p261.Fn18841
func Fn18841(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn19684 github.com/mpyw/gophper-wasm/php/p144.Fn19684
func Fn19684(*base.Module,int32,int32,int32)int32
//go:linkname Fn19981 github.com/mpyw/gophper-wasm/php/p272.Fn19981
func Fn19981(*base.Module,int32,int32)int32
//go:linkname Fn22847 github.com/mpyw/gophper-wasm/php/p25.Fn22847
func Fn22847(*base.Module,int32,int32,int32)
//go:linkname Fn22906 github.com/mpyw/gophper-wasm/php/p230.Fn22906
func Fn22906(*base.Module,int32)
//go:linkname Fn22936 github.com/mpyw/gophper-wasm/php/p234.Fn22936
func Fn22936(*base.Module,int32,int32)int32
//go:linkname Fn22938 github.com/mpyw/gophper-wasm/php/p193.Fn22938
func Fn22938(*base.Module,int32)int32
//go:linkname Fn22952 github.com/mpyw/gophper-wasm/php/p264.Fn22952
func Fn22952(*base.Module,int32)int32
//go:linkname Fn22970 github.com/mpyw/gophper-wasm/php/p251.Fn22970
func Fn22970(*base.Module,int32)
//go:linkname Fn23112 github.com/mpyw/gophper-wasm/php/p147.Fn23112
func Fn23112(*base.Module,int32,int32,int32)int32
//go:linkname Fn23166 github.com/mpyw/gophper-wasm/php/p111.Fn23166
func Fn23166(*base.Module,int32)int32
//go:linkname Fn23167 github.com/mpyw/gophper-wasm/php/p270.Fn23167
func Fn23167(*base.Module,int32)
//go:linkname Fn23176 github.com/mpyw/gophper-wasm/php/p173.Fn23176
func Fn23176(*base.Module,int32)int32
//go:linkname Fn24373 github.com/mpyw/gophper-wasm/php/p271.Fn24373
func Fn24373(*base.Module,int32)
//go:linkname Fn24375 github.com/mpyw/gophper-wasm/php/p225.Fn24375
func Fn24375(*base.Module,int32,int32,int32)int32
//go:linkname Fn24486 github.com/mpyw/gophper-wasm/php/p257.Fn24486
func Fn24486(*base.Module,int32,int32,int32)
//go:linkname Fn24489 github.com/mpyw/gophper-wasm/php/p265.Fn24489
func Fn24489(*base.Module,int32,int32,int32)
//go:linkname Fn24497 github.com/mpyw/gophper-wasm/php/p261.Fn24497
func Fn24497(*base.Module,int32,int32,int32)
//go:linkname Fn24524 github.com/mpyw/gophper-wasm/php/p272.Fn24524
func Fn24524(*base.Module,int32,int32)int32
//go:linkname Fn24527 github.com/mpyw/gophper-wasm/php/p213.Fn24527
func Fn24527(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn24697 github.com/mpyw/gophper-wasm/php/p266.Fn24697
func Fn24697(*base.Module,int32,int32)int32
//go:linkname Fn24705 github.com/mpyw/gophper-wasm/php/p265.Fn24705
func Fn24705(*base.Module,int32,int32,int32)int32
//go:linkname Fn24707 github.com/mpyw/gophper-wasm/php/p148.Fn24707
func Fn24707(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn24710 github.com/mpyw/gophper-wasm/php/p218.Fn24710
func Fn24710(*base.Module,int32,int32)int32
//go:linkname Fn24725 github.com/mpyw/gophper-wasm/php/p76.Fn24725
func Fn24725(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn24797 github.com/mpyw/gophper-wasm/php/p264.Fn24797
func Fn24797(*base.Module,int32,int32)
//go:linkname Fn24830 github.com/mpyw/gophper-wasm/php/p232.Fn24830
func Fn24830(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn24896 github.com/mpyw/gophper-wasm/php/p249.Fn24896
func Fn24896(*base.Module,int32,int32)int32
//go:linkname Fn24897 github.com/mpyw/gophper-wasm/php/p252.Fn24897
func Fn24897(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn24898 github.com/mpyw/gophper-wasm/php/p236.Fn24898
func Fn24898(*base.Module,int32,int32,int32)int32
//go:linkname Fn25032 github.com/mpyw/gophper-wasm/php/p189.Fn25032
func Fn25032(*base.Module,int32,int64)int32
//go:linkname Fn25038 github.com/mpyw/gophper-wasm/php/p271.Fn25038
func Fn25038(*base.Module,int32)int64
//go:linkname Fn25110 github.com/mpyw/gophper-wasm/php/p252.Fn25110
func Fn25110(*base.Module,int32,int32,int32)int32
//go:linkname Fn25138 github.com/mpyw/gophper-wasm/php/p272.Fn25138
func Fn25138(*base.Module,int32)
//go:linkname Fn25153 github.com/mpyw/gophper-wasm/php/p268.Fn25153
func Fn25153(*base.Module,int32)
//go:linkname Fn25192 github.com/mpyw/gophper-wasm/php/p272.Fn25192
func Fn25192(*base.Module,int32,int32)int32
//go:linkname Fn25201 github.com/mpyw/gophper-wasm/php/p112.Fn25201
func Fn25201(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn25244 github.com/mpyw/gophper-wasm/php/p156.Fn25244
func Fn25244(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn25245 github.com/mpyw/gophper-wasm/php/p251.Fn25245
func Fn25245(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn25247 github.com/mpyw/gophper-wasm/php/p206.Fn25247
func Fn25247(*base.Module,int32,int32)int32
//go:linkname Fn25248 github.com/mpyw/gophper-wasm/php/p192.Fn25248
func Fn25248(*base.Module,int32,int32,int32)
//go:linkname Fn25249 github.com/mpyw/gophper-wasm/php/p252.Fn25249
func Fn25249(*base.Module,int32,int32)
//go:linkname Fn25252 github.com/mpyw/gophper-wasm/php/p64.Fn25252
func Fn25252(*base.Module,int32,int32)
//go:linkname Fn25253 github.com/mpyw/gophper-wasm/php/p105.Fn25253
func Fn25253(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn25260 github.com/mpyw/gophper-wasm/php/p64.Fn25260
func Fn25260(*base.Module,int32,int32)
//go:linkname Fn25266 github.com/mpyw/gophper-wasm/php/p241.Fn25266
func Fn25266(*base.Module,int32)int32
//go:linkname Fn25395 github.com/mpyw/gophper-wasm/php/p236.Fn25395
func Fn25395(*base.Module,int32,int32)int32
//go:linkname Fn25401 github.com/mpyw/gophper-wasm/php/p112.Fn25401
func Fn25401(*base.Module,int32,int32,int32)int32
//go:linkname Fn25425 github.com/mpyw/gophper-wasm/php/p265.Fn25425
func Fn25425(*base.Module,int32)
//go:linkname Fn26063 github.com/mpyw/gophper-wasm/php/p264.Fn26063
func Fn26063(*base.Module,int32,int32,int32)
//go:linkname Fn26064 github.com/mpyw/gophper-wasm/php/p242.Fn26064
func Fn26064(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn31671 github.com/mpyw/gophper-wasm/php/p135.Fn31671
func Fn31671(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn31856 github.com/mpyw/gophper-wasm/php/p75.Fn31856
func Fn31856(*base.Module,int32,int32)int32
//go:linkname Fn31859 github.com/mpyw/gophper-wasm/php/p75.Fn31859
func Fn31859(*base.Module,int32,int32)int32
//go:linkname Fn31987 github.com/mpyw/gophper-wasm/php/p253.Fn31987
func Fn31987(*base.Module,int32,int32)
//go:linkname Fn31997 github.com/mpyw/gophper-wasm/php/p206.Fn31997
func Fn31997(*base.Module,int32,int32)
//go:linkname Fn32060 github.com/mpyw/gophper-wasm/php/p270.Fn32060
func Fn32060(*base.Module,int32)int32
//go:linkname Fn32067 github.com/mpyw/gophper-wasm/php/p265.Fn32067
func Fn32067(*base.Module,int32,int32,int32)
//go:linkname Fn32298 github.com/mpyw/gophper-wasm/php/p168.Fn32298
func Fn32298(*base.Module,int32)int32
//go:linkname Fn32321 github.com/mpyw/gophper-wasm/php/p252.Fn32321
func Fn32321(*base.Module,int32,int32,int32,int32)
//go:linkname Fn32341 github.com/mpyw/gophper-wasm/php/p182.Fn32341
func Fn32341(*base.Module,int32,int32)int32
//go:linkname Fn32445 github.com/mpyw/gophper-wasm/php/p146.Fn32445
func Fn32445(*base.Module,int32,int32)
//go:linkname Fn32448 github.com/mpyw/gophper-wasm/php/p244.Fn32448
func Fn32448(*base.Module,int32)
//go:linkname Fn32449 github.com/mpyw/gophper-wasm/php/p218.Fn32449
func Fn32449(*base.Module,int32,int32,int32)
//go:linkname Fn32607 github.com/mpyw/gophper-wasm/php/p271.Fn32607
func Fn32607(*base.Module,int32)
//go:linkname Fn32707 github.com/mpyw/gophper-wasm/php/p49.Fn32707
func Fn32707(*base.Module,int32,int32,int32)
//go:linkname Fn32717 github.com/mpyw/gophper-wasm/php/p267.Fn32717
func Fn32717(*base.Module,int32)
//go:linkname Fn32724 github.com/mpyw/gophper-wasm/php/p272.Fn32724
func Fn32724(*base.Module,int32)
//go:linkname Fn32780 github.com/mpyw/gophper-wasm/php/p20.Fn32780
func Fn32780(*base.Module,int32,int32,int32)int32
//go:linkname Fn32781 github.com/mpyw/gophper-wasm/php/p267.Fn32781
func Fn32781(*base.Module,int32,int32)int32
//go:linkname Fn33275 github.com/mpyw/gophper-wasm/php/p20.Fn33275
func Fn33275(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn33492 github.com/mpyw/gophper-wasm/php/p218.Fn33492
func Fn33492(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn33742 github.com/mpyw/gophper-wasm/php/p272.Fn33742
func Fn33742(*base.Module,int32)
//go:linkname Fn34278 github.com/mpyw/gophper-wasm/php/p208.Fn34278
func Fn34278(*base.Module,int32)int32
//go:linkname Fn34279 github.com/mpyw/gophper-wasm/php/p22.Fn34279
func Fn34279(*base.Module,int32,int32)int32
//go:linkname Fn34397 github.com/mpyw/gophper-wasm/php/p272.Fn34397
func Fn34397(*base.Module,int32)int32
//go:linkname Fn34399 github.com/mpyw/gophper-wasm/php/p6.Fn34399
func Fn34399(*base.Module,int32)int32
//go:linkname Fn34402 github.com/mpyw/gophper-wasm/php/p262.Fn34402
func Fn34402(*base.Module,int32,int32)int32
//go:linkname Fn34404 github.com/mpyw/gophper-wasm/php/p263.Fn34404
func Fn34404(*base.Module,int32,int32)
//go:linkname Fn34473 github.com/mpyw/gophper-wasm/php/p49.Fn34473
func Fn34473(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn34825 github.com/mpyw/gophper-wasm/php/p265.Fn34825
func Fn34825(*base.Module,int32)
//go:linkname Fn34875 github.com/mpyw/gophper-wasm/php/p250.Fn34875
func Fn34875(*base.Module,int32,int32,int32)
//go:linkname Fn35245 github.com/mpyw/gophper-wasm/php/p238.Fn35245
func Fn35245(*base.Module,int32)
//go:linkname Fn35256 github.com/mpyw/gophper-wasm/php/p266.Fn35256
func Fn35256(*base.Module,int32,int32,int32,int32)
//go:linkname Fn35260 github.com/mpyw/gophper-wasm/php/p248.Fn35260
func Fn35260(*base.Module,int32)
//go:linkname Fn35390 github.com/mpyw/gophper-wasm/php/p205.Fn35390
func Fn35390(*base.Module,int32)int32
//go:linkname Fn35510 github.com/mpyw/gophper-wasm/php/p248.Fn35510
func Fn35510(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn35514 github.com/mpyw/gophper-wasm/php/p271.Fn35514
func Fn35514(*base.Module,int32,int32)int32
//go:linkname Fn35521 github.com/mpyw/gophper-wasm/php/p267.Fn35521
func Fn35521(*base.Module,int32)int32
//go:linkname Fn35527 github.com/mpyw/gophper-wasm/php/p268.Fn35527
func Fn35527(*base.Module,int32,int32)int32
//go:linkname Fn35529 github.com/mpyw/gophper-wasm/php/p252.Fn35529
func Fn35529(*base.Module,int32,int32)int32
//go:linkname Fn35554 github.com/mpyw/gophper-wasm/php/p247.Fn35554
func Fn35554(*base.Module,int32)int32
//go:linkname Fn35918 github.com/mpyw/gophper-wasm/php/p263.Fn35918
func Fn35918(*base.Module,int32)
//go:linkname Fn35945 github.com/mpyw/gophper-wasm/php/p273.Fn35945
func Fn35945(*base.Module,int32)
//go:linkname Fn36057 github.com/mpyw/gophper-wasm/php/p270.Fn36057
func Fn36057(*base.Module,int32,int32)int32
//go:linkname Fn36058 github.com/mpyw/gophper-wasm/php/p264.Fn36058
func Fn36058(*base.Module,int32,int32)int32
//go:linkname Fn36059 github.com/mpyw/gophper-wasm/php/p230.Fn36059
func Fn36059(*base.Module,int32,int32)int32
//go:linkname Fn36061 github.com/mpyw/gophper-wasm/php/p250.Fn36061
func Fn36061(*base.Module,int32,int32,int32)int32
//go:linkname Fn36062 github.com/mpyw/gophper-wasm/php/p255.Fn36062
func Fn36062(*base.Module,int32,int32,int32)int32
//go:linkname Fn36063 github.com/mpyw/gophper-wasm/php/p43.Fn36063
func Fn36063(*base.Module,int32,int32,int32)int32
//go:linkname Fn36070 github.com/mpyw/gophper-wasm/php/p263.Fn36070
func Fn36070(*base.Module,int32,int32)
//go:linkname Fn36074 github.com/mpyw/gophper-wasm/php/p220.Fn36074
func Fn36074(*base.Module,int32)int32
//go:linkname Fn36970 github.com/mpyw/gophper-wasm/php/p140.Fn36970
func Fn36970(*base.Module,int32,int32,int32)
//go:linkname Fn36971 github.com/mpyw/gophper-wasm/php/p128.Fn36971
func Fn36971(*base.Module,int32,int32,int32)
//go:linkname Fn36975 github.com/mpyw/gophper-wasm/php/p173.Fn36975
func Fn36975(*base.Module,int32,int32)
//go:linkname Fn36978 github.com/mpyw/gophper-wasm/php/p109.Fn36978
func Fn36978(*base.Module,int32,int32)
//go:linkname Fn36980 github.com/mpyw/gophper-wasm/php/p167.Fn36980
func Fn36980(*base.Module,int32,int32,int32)
//go:linkname Fn36989 github.com/mpyw/gophper-wasm/php/p133.Fn36989
func Fn36989(*base.Module,int32,int32)int32
//go:linkname Fn36991 github.com/mpyw/gophper-wasm/php/p104.Fn36991
func Fn36991(*base.Module,int32,int32)
//go:linkname Fn37381 github.com/mpyw/gophper-wasm/php/p254.Fn37381
func Fn37381(*base.Module,int32)int32
//go:linkname Fn37398 github.com/mpyw/gophper-wasm/php/p272.Fn37398
func Fn37398(*base.Module,int32,int32,int32)
//go:linkname Fn37757 github.com/mpyw/gophper-wasm/php/p237.Fn37757
func Fn37757(*base.Module,int32,int32,int32)int32
//go:linkname Fn37790 github.com/mpyw/gophper-wasm/php/p269.Fn37790
func Fn37790(*base.Module,int32,int32,int32,int32)
//go:linkname Fn37960 github.com/mpyw/gophper-wasm/php/p265.Fn37960
func Fn37960(*base.Module,int32,int32,int32)int32
//go:linkname Fn37982 github.com/mpyw/gophper-wasm/php/p223.Fn37982
func Fn37982(*base.Module,int32,int32,int32)int32
//go:linkname Fn37983 github.com/mpyw/gophper-wasm/php/p267.Fn37983
func Fn37983(*base.Module,int32,int32,int32)int32
//go:linkname Fn37989 github.com/mpyw/gophper-wasm/php/p225.Fn37989
func Fn37989(*base.Module,int32,int32)int32
//go:linkname Fn37990 github.com/mpyw/gophper-wasm/php/p265.Fn37990
func Fn37990(*base.Module,int32,int32)int32
//go:linkname Fn37992 github.com/mpyw/gophper-wasm/php/p249.Fn37992
func Fn37992(*base.Module,int32,int32)int32
//go:linkname Fn37997 github.com/mpyw/gophper-wasm/php/p172.Fn37997
func Fn37997(*base.Module,int32)int32
//go:linkname Fn38022 github.com/mpyw/gophper-wasm/php/p67.Fn38022
func Fn38022(*base.Module,int32)int32
//go:linkname Fn38023 github.com/mpyw/gophper-wasm/php/p130.Fn38023
func Fn38023(*base.Module,int32)
//go:linkname Fn38025 github.com/mpyw/gophper-wasm/php/p155.Fn38025
func Fn38025(*base.Module,int32,int32)int32
