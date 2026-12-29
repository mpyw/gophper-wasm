//go:build !arm64 && !amd64

package p106
import(base"github.com/mpyw/gophper-wasm/php/base"
_"unsafe"
)
//go:linkname Fn492 github.com/mpyw/gophper-wasm/php/p262.Fn492
func Fn492(*base.Module)
//go:linkname Fn493 github.com/mpyw/gophper-wasm/php/p219.Fn493
func Fn493(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn568 github.com/mpyw/gophper-wasm/php/p254.Fn568
func Fn568(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn577 github.com/mpyw/gophper-wasm/php/p129.Fn577
func Fn577(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn582 github.com/mpyw/gophper-wasm/php/p267.Fn582
func Fn582(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn590 github.com/mpyw/gophper-wasm/php/p270.Fn590
func Fn590(*base.Module,int32)int32
//go:linkname Fn594 github.com/mpyw/gophper-wasm/php/p268.Fn594
func Fn594(*base.Module,int64)int32
//go:linkname Fn600 github.com/mpyw/gophper-wasm/php/p272.Fn600
func Fn600(*base.Module)int32
//go:linkname Fn604 github.com/mpyw/gophper-wasm/php/p262.Fn604
func Fn604(*base.Module,int32)int32
//go:linkname Fn605 github.com/mpyw/gophper-wasm/php/p256.Fn605
func Fn605(*base.Module,int32)int32
//go:linkname Fn606 github.com/mpyw/gophper-wasm/php/p256.Fn606
func Fn606(*base.Module,int32,int32)int32
//go:linkname Fn672 github.com/mpyw/gophper-wasm/php/p267.Fn672
func Fn672(*base.Module,int32,int32)int32
//go:linkname Fn673 github.com/mpyw/gophper-wasm/php/p262.Fn673
func Fn673(*base.Module,int32)
//go:linkname Fn675 github.com/mpyw/gophper-wasm/php/p3.Fn675
func Fn675(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn2321 github.com/mpyw/gophper-wasm/php/p60.Fn2321
func Fn2321(*base.Module,int32)int32
//go:linkname Fn2485 github.com/mpyw/gophper-wasm/php/p238.Fn2485
func Fn2485(*base.Module,int32)int32
//go:linkname Fn2629 github.com/mpyw/gophper-wasm/php/p251.Fn2629
func Fn2629(*base.Module,int32,int32,int32)int32
//go:linkname Fn2654 github.com/mpyw/gophper-wasm/php/p270.Fn2654
func Fn2654(*base.Module,int32,int32,int32)int32
//go:linkname Fn2682 github.com/mpyw/gophper-wasm/php/p7.Fn2682
func Fn2682(*base.Module,int32,int32,int32)int32
//go:linkname Fn2708 github.com/mpyw/gophper-wasm/php/p268.Fn2708
func Fn2708(*base.Module,int32,int32)
//go:linkname Fn2939 github.com/mpyw/gophper-wasm/php/p189.Fn2939
func Fn2939(*base.Module,int32,int32)
//go:linkname Fn2940 github.com/mpyw/gophper-wasm/php/p176.Fn2940
func Fn2940(*base.Module,int32,int32)
//go:linkname Fn2945 github.com/mpyw/gophper-wasm/php/p189.Fn2945
func Fn2945(*base.Module,int32,int32)
//go:linkname Fn2950 github.com/mpyw/gophper-wasm/php/p180.Fn2950
func Fn2950(*base.Module,int32,int32)
//go:linkname Fn5683 github.com/mpyw/gophper-wasm/php/p60.Fn5683
func Fn5683(*base.Module,int32,int32,int32,int32,int64)int32
//go:linkname Fn5688 github.com/mpyw/gophper-wasm/php/p167.Fn5688
func Fn5688(*base.Module,int32,int32,int32)int32
//go:linkname Fn5689 github.com/mpyw/gophper-wasm/php/p258.Fn5689
func Fn5689(*base.Module,int32,int32,int64)int32
//go:linkname Fn9135 github.com/mpyw/gophper-wasm/php/p110.Fn9135
func Fn9135(*base.Module,int32,int32,int32)int32
//go:linkname Fn9191 github.com/mpyw/gophper-wasm/php/p83.Fn9191
func Fn9191(*base.Module,int32,int32)
//go:linkname Fn9192 github.com/mpyw/gophper-wasm/php/p188.Fn9192
func Fn9192(*base.Module,int32,int32)
//go:linkname Fn10895 github.com/mpyw/gophper-wasm/php/p268.Fn10895
func Fn10895(*base.Module,int32,int32)int32
//go:linkname Fn10898 github.com/mpyw/gophper-wasm/php/p70.Fn10898
func Fn10898(*base.Module,int32,int32,int32,int32)
//go:linkname Fn10962 github.com/mpyw/gophper-wasm/php/p265.Fn10962
func Fn10962(*base.Module,int32,int32)int32
//go:linkname Fn11207 github.com/mpyw/gophper-wasm/php/p153.Fn11207
func Fn11207(*base.Module,int32,int32)int32
//go:linkname Fn11211 github.com/mpyw/gophper-wasm/php/p186.Fn11211
func Fn11211(*base.Module,int32,int32,int32)int32
//go:linkname Fn11225 github.com/mpyw/gophper-wasm/php/p137.Fn11225
func Fn11225(*base.Module,int32,int64,int32)int32
//go:linkname Fn11229 github.com/mpyw/gophper-wasm/php/p143.Fn11229
func Fn11229(*base.Module,int32,int32)int32
//go:linkname Fn11238 github.com/mpyw/gophper-wasm/php/p262.Fn11238
func Fn11238(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11241 github.com/mpyw/gophper-wasm/php/p147.Fn11241
func Fn11241(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn11410 github.com/mpyw/gophper-wasm/php/p267.Fn11410
func Fn11410(*base.Module,int32,int32,int32)
//go:linkname Fn11415 github.com/mpyw/gophper-wasm/php/p226.Fn11415
func Fn11415(*base.Module,int32)
//go:linkname Fn11449 github.com/mpyw/gophper-wasm/php/p248.Fn11449
func Fn11449(*base.Module)int32
//go:linkname Fn11462 github.com/mpyw/gophper-wasm/php/p29.Fn11462
func Fn11462(*base.Module,int32)int32
//go:linkname Fn11463 github.com/mpyw/gophper-wasm/php/p120.Fn11463
func Fn11463(*base.Module,int32,int32)int32
//go:linkname Fn11465 github.com/mpyw/gophper-wasm/php/p23.Fn11465
func Fn11465(*base.Module,int32,int32,int32)int32
//go:linkname Fn11466 github.com/mpyw/gophper-wasm/php/p260.Fn11466
func Fn11466(*base.Module,int32,int32,int32)int32
//go:linkname Fn11467 github.com/mpyw/gophper-wasm/php/p247.Fn11467
func Fn11467(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11471 github.com/mpyw/gophper-wasm/php/p243.Fn11471
func Fn11471(*base.Module,int32)int32
//go:linkname Fn11474 github.com/mpyw/gophper-wasm/php/p269.Fn11474
func Fn11474(*base.Module,int32)int32
//go:linkname Fn11479 github.com/mpyw/gophper-wasm/php/p258.Fn11479
func Fn11479(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11492 github.com/mpyw/gophper-wasm/php/p258.Fn11492
func Fn11492(*base.Module,int32,int32)int32
//go:linkname Fn11502 github.com/mpyw/gophper-wasm/php/p250.Fn11502
func Fn11502(*base.Module,int32,int32)
//go:linkname Fn11503 github.com/mpyw/gophper-wasm/php/p223.Fn11503
func Fn11503(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn11511 github.com/mpyw/gophper-wasm/php/p266.Fn11511
func Fn11511(*base.Module,int32,int32,int32)
//go:linkname Fn11520 github.com/mpyw/gophper-wasm/php/p269.Fn11520
func Fn11520(*base.Module,int32,int32)int32
//go:linkname Fn11526 github.com/mpyw/gophper-wasm/php/p269.Fn11526
func Fn11526(*base.Module,int32,int32,int32)int32
//go:linkname Fn11538 github.com/mpyw/gophper-wasm/php/p270.Fn11538
func Fn11538(*base.Module,int32,int32,int32)int32
//go:linkname Fn11835 github.com/mpyw/gophper-wasm/php/p270.Fn11835
func Fn11835(*base.Module,int32)int32
//go:linkname Fn11837 github.com/mpyw/gophper-wasm/php/p237.Fn11837
func Fn11837(*base.Module,int32,int32,int32,int32)int32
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
//go:linkname Fn13261 github.com/mpyw/gophper-wasm/php/p273.Fn13261
func Fn13261(*base.Module,int32)
//go:linkname Fn13263 github.com/mpyw/gophper-wasm/php/p264.Fn13263
func Fn13263(*base.Module,int32)
//go:linkname Fn13273 github.com/mpyw/gophper-wasm/php/p250.Fn13273
func Fn13273(*base.Module,int32)int32
//go:linkname Fn13279 github.com/mpyw/gophper-wasm/php/p55.Fn13279
func Fn13279(*base.Module,int32)int32
//go:linkname Fn13285 github.com/mpyw/gophper-wasm/php/p242.Fn13285
func Fn13285(*base.Module,int32,int32,int32)int32
//go:linkname Fn13300 github.com/mpyw/gophper-wasm/php/p175.Fn13300
func Fn13300(*base.Module,int32,int64,int32)int32
//go:linkname Fn13302 github.com/mpyw/gophper-wasm/php/p181.Fn13302
func Fn13302(*base.Module,int32,int32)int32
//go:linkname Fn13307 github.com/mpyw/gophper-wasm/php/p215.Fn13307
func Fn13307(*base.Module,int32,int32)
//go:linkname Fn13308 github.com/mpyw/gophper-wasm/php/p192.Fn13308
func Fn13308(*base.Module,int32,int32)
//go:linkname Fn13313 github.com/mpyw/gophper-wasm/php/p143.Fn13313
func Fn13313(*base.Module,int32)
//go:linkname Fn13315 github.com/mpyw/gophper-wasm/php/p177.Fn13315
func Fn13315(*base.Module,int32)
//go:linkname Fn13327 github.com/mpyw/gophper-wasm/php/p260.Fn13327
func Fn13327(*base.Module,int32,int64)int32
//go:linkname Fn13592 github.com/mpyw/gophper-wasm/php/p267.Fn13592
func Fn13592(*base.Module,int32,int32)int32
//go:linkname Fn13597 github.com/mpyw/gophper-wasm/php/p239.Fn13597
func Fn13597(*base.Module,int32,int32)int32
//go:linkname Fn13650 github.com/mpyw/gophper-wasm/php/p194.Fn13650
func Fn13650(*base.Module,int32)
//go:linkname Fn13743 github.com/mpyw/gophper-wasm/php/p249.Fn13743
func Fn13743(*base.Module,int32,int32,int32)int32
//go:linkname Fn13746 github.com/mpyw/gophper-wasm/php/p242.Fn13746
func Fn13746(*base.Module,int32,float64,int32,int32)
//go:linkname Fn13802 github.com/mpyw/gophper-wasm/php/p269.Fn13802
func Fn13802(*base.Module,int32)
//go:linkname Fn13803 github.com/mpyw/gophper-wasm/php/p257.Fn13803
func Fn13803(*base.Module,int32)
//go:linkname Fn13850 github.com/mpyw/gophper-wasm/php/p252.Fn13850
func Fn13850(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn13872 github.com/mpyw/gophper-wasm/php/p269.Fn13872
func Fn13872(*base.Module,int32,int32,int32)
//go:linkname Fn13876 github.com/mpyw/gophper-wasm/php/p249.Fn13876
func Fn13876(*base.Module,int32,int32,int32)
//go:linkname Fn13878 github.com/mpyw/gophper-wasm/php/p261.Fn13878
func Fn13878(*base.Module,int32,int32)
//go:linkname Fn13880 github.com/mpyw/gophper-wasm/php/p261.Fn13880
func Fn13880(*base.Module,int32,int32)
//go:linkname Fn14794 github.com/mpyw/gophper-wasm/php/p177.Fn14794
func Fn14794(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn14795 github.com/mpyw/gophper-wasm/php/p74.Fn14795
func Fn14795(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn14827 github.com/mpyw/gophper-wasm/php/p94.Fn14827
func Fn14827(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn14939 github.com/mpyw/gophper-wasm/php/p158.Fn14939
func Fn14939(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn14991 github.com/mpyw/gophper-wasm/php/p122.Fn14991
func Fn14991(*base.Module,int32,int32,int32)int32
//go:linkname Fn15043 github.com/mpyw/gophper-wasm/php/p195.Fn15043
func Fn15043(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn17198 github.com/mpyw/gophper-wasm/php/p246.Fn17198
func Fn17198(*base.Module,int32)int32
//go:linkname Fn17214 github.com/mpyw/gophper-wasm/php/p201.Fn17214
func Fn17214(*base.Module,int32,int32,int32)int32
//go:linkname Fn17223 github.com/mpyw/gophper-wasm/php/p270.Fn17223
func Fn17223(*base.Module,int32)
//go:linkname Fn17250 github.com/mpyw/gophper-wasm/php/p233.Fn17250
func Fn17250(*base.Module,int32,int32)int32
//go:linkname Fn17258 github.com/mpyw/gophper-wasm/php/p254.Fn17258
func Fn17258(*base.Module,int32,int32)int32
//go:linkname Fn17500 github.com/mpyw/gophper-wasm/php/p259.Fn17500
func Fn17500(*base.Module,int32,int32)
//go:linkname Fn17505 github.com/mpyw/gophper-wasm/php/p265.Fn17505
func Fn17505(*base.Module,int32,int32)
//go:linkname Fn17507 github.com/mpyw/gophper-wasm/php/p232.Fn17507
func Fn17507(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn17510 github.com/mpyw/gophper-wasm/php/p62.Fn17510
func Fn17510(*base.Module,int32,int32)int32
//go:linkname Fn17511 github.com/mpyw/gophper-wasm/php/p260.Fn17511
func Fn17511(*base.Module,int32)int32
//go:linkname Fn17513 github.com/mpyw/gophper-wasm/php/p235.Fn17513
func Fn17513(*base.Module,int32)int32
//go:linkname Fn17515 github.com/mpyw/gophper-wasm/php/p268.Fn17515
func Fn17515(*base.Module,int32,int32)
//go:linkname Fn17516 github.com/mpyw/gophper-wasm/php/p124.Fn17516
func Fn17516(*base.Module,int32,int32)int32
//go:linkname Fn17520 github.com/mpyw/gophper-wasm/php/p272.Fn17520
func Fn17520(*base.Module,int32)
//go:linkname Fn17525 github.com/mpyw/gophper-wasm/php/p244.Fn17525
func Fn17525(*base.Module,int32)int32
//go:linkname Fn17527 github.com/mpyw/gophper-wasm/php/p123.Fn17527
func Fn17527(*base.Module,int32,int32)int32
//go:linkname Fn17536 github.com/mpyw/gophper-wasm/php/p270.Fn17536
func Fn17536(*base.Module,int32,int32)int32
//go:linkname Fn17537 github.com/mpyw/gophper-wasm/php/p271.Fn17537
func Fn17537(*base.Module,int32,int32)int32
//go:linkname Fn17555 github.com/mpyw/gophper-wasm/php/p269.Fn17555
func Fn17555(*base.Module,int32,int32)int32
//go:linkname Fn17565 github.com/mpyw/gophper-wasm/php/p204.Fn17565
func Fn17565(*base.Module,int32,int32,int32)int32
//go:linkname Fn17591 github.com/mpyw/gophper-wasm/php/p252.Fn17591
func Fn17591(*base.Module,int32,int32)int32
//go:linkname Fn17592 github.com/mpyw/gophper-wasm/php/p258.Fn17592
func Fn17592(*base.Module,int32,int32,int32)int32
//go:linkname Fn17593 github.com/mpyw/gophper-wasm/php/p239.Fn17593
func Fn17593(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn17597 github.com/mpyw/gophper-wasm/php/p268.Fn17597
func Fn17597(*base.Module,int32,int32)int32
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
//go:linkname Fn17984 github.com/mpyw/gophper-wasm/php/p272.Fn17984
func Fn17984(*base.Module)int32
//go:linkname Fn17985 github.com/mpyw/gophper-wasm/php/p268.Fn17985
func Fn17985(*base.Module,int32)
//go:linkname Fn17987 github.com/mpyw/gophper-wasm/php/p185.Fn17987
func Fn17987(*base.Module,int32,int32,int32)int32
//go:linkname Fn17990 github.com/mpyw/gophper-wasm/php/p268.Fn17990
func Fn17990(*base.Module,int32,int32)int32
//go:linkname Fn17992 github.com/mpyw/gophper-wasm/php/p155.Fn17992
func Fn17992(*base.Module,int32,int32,int32)int32
//go:linkname Fn17997 github.com/mpyw/gophper-wasm/php/p246.Fn17997
func Fn17997(*base.Module,int32,int32,int32)int32
//go:linkname Fn18570 github.com/mpyw/gophper-wasm/php/p265.Fn18570
func Fn18570(*base.Module,int32)
//go:linkname Fn18605 github.com/mpyw/gophper-wasm/php/p241.Fn18605
func Fn18605(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn18720 github.com/mpyw/gophper-wasm/php/p266.Fn18720
func Fn18720(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn18724 github.com/mpyw/gophper-wasm/php/p268.Fn18724
func Fn18724(*base.Module,int32)int32
//go:linkname Fn18826 github.com/mpyw/gophper-wasm/php/p74.Fn18826
func Fn18826(*base.Module,int32,int32,int32)int32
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
//go:linkname Fn18862 github.com/mpyw/gophper-wasm/php/p262.Fn18862
func Fn18862(*base.Module,int32,int32,int32)int32
//go:linkname Fn18868 github.com/mpyw/gophper-wasm/php/p268.Fn18868
func Fn18868(*base.Module,int32)int32
//go:linkname Fn18872 github.com/mpyw/gophper-wasm/php/p262.Fn18872
func Fn18872(*base.Module,int32,int32,int32)int32
//go:linkname Fn19060 github.com/mpyw/gophper-wasm/php/p241.Fn19060
func Fn19060(*base.Module,int32)int32
//go:linkname Fn19061 github.com/mpyw/gophper-wasm/php/p241.Fn19061
func Fn19061(*base.Module,int32)int32
//go:linkname Fn19065 github.com/mpyw/gophper-wasm/php/p239.Fn19065
func Fn19065(*base.Module,int32)int32
//go:linkname Fn19068 github.com/mpyw/gophper-wasm/php/p138.Fn19068
func Fn19068(*base.Module,int32,int32,int32)int32
//go:linkname Fn19135 github.com/mpyw/gophper-wasm/php/p272.Fn19135
func Fn19135(*base.Module,int32)int32
//go:linkname Fn19278 github.com/mpyw/gophper-wasm/php/p243.Fn19278
func Fn19278(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn19530 github.com/mpyw/gophper-wasm/php/p272.Fn19530
func Fn19530(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn20024 github.com/mpyw/gophper-wasm/php/p272.Fn20024
func Fn20024(*base.Module,int32)
//go:linkname Fn20645 github.com/mpyw/gophper-wasm/php/p207.Fn20645
func Fn20645(*base.Module,int32)int32
//go:linkname Fn20662 github.com/mpyw/gophper-wasm/php/p247.Fn20662
func Fn20662(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn20670 github.com/mpyw/gophper-wasm/php/p247.Fn20670
func Fn20670(*base.Module,int32)
//go:linkname Fn20673 github.com/mpyw/gophper-wasm/php/p172.Fn20673
func Fn20673(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn22847 github.com/mpyw/gophper-wasm/php/p25.Fn22847
func Fn22847(*base.Module,int32,int32,int32)
//go:linkname Fn22852 github.com/mpyw/gophper-wasm/php/p261.Fn22852
func Fn22852(*base.Module,int32,int32)
//go:linkname Fn22857 github.com/mpyw/gophper-wasm/php/p25.Fn22857
func Fn22857(*base.Module)int32
//go:linkname Fn22859 github.com/mpyw/gophper-wasm/php/p226.Fn22859
func Fn22859(*base.Module,int64)int32
//go:linkname Fn22861 github.com/mpyw/gophper-wasm/php/p217.Fn22861
func Fn22861(*base.Module,int32,int64)int32
//go:linkname Fn22872 github.com/mpyw/gophper-wasm/php/p25.Fn22872
func Fn22872(*base.Module,int32,int64)int32
//go:linkname Fn22906 github.com/mpyw/gophper-wasm/php/p230.Fn22906
func Fn22906(*base.Module,int32)
//go:linkname Fn22913 github.com/mpyw/gophper-wasm/php/p25.Fn22913
func Fn22913(*base.Module,int32,int32,int32)
//go:linkname Fn23008 github.com/mpyw/gophper-wasm/php/p265.Fn23008
func Fn23008(*base.Module,int32)
//go:linkname Fn23268 github.com/mpyw/gophper-wasm/php/p114.Fn23268
func Fn23268(*base.Module,int32,int32,int32)int32
//go:linkname Fn23274 github.com/mpyw/gophper-wasm/php/p176.Fn23274
func Fn23274(*base.Module,int32)int32
//go:linkname Fn23281 github.com/mpyw/gophper-wasm/php/p194.Fn23281
func Fn23281(*base.Module,int32,int32,int32)
//go:linkname Fn23290 github.com/mpyw/gophper-wasm/php/p222.Fn23290
func Fn23290(*base.Module,int32,int32)int32
//go:linkname Fn23462 github.com/mpyw/gophper-wasm/php/p132.Fn23462
func Fn23462(*base.Module,int32,int32)int32
//go:linkname Fn23741 github.com/mpyw/gophper-wasm/php/p234.Fn23741
func Fn23741(*base.Module,int32,int32,int32)int32
//go:linkname Fn23755 github.com/mpyw/gophper-wasm/php/p227.Fn23755
func Fn23755(*base.Module,int32,int32)
//go:linkname Fn23756 github.com/mpyw/gophper-wasm/php/p93.Fn23756
func Fn23756(*base.Module,int32,int64,int64,int32,int32,int32,int32,int32)int32
//go:linkname Fn24056 github.com/mpyw/gophper-wasm/php/p195.Fn24056
func Fn24056(*base.Module,int32,int64,int32,int32)
//go:linkname Fn30705 github.com/mpyw/gophper-wasm/php/p272.Fn30705
func Fn30705(*base.Module,int32,int32)
//go:linkname Fn32037 github.com/mpyw/gophper-wasm/php/p268.Fn32037
func Fn32037(*base.Module,int32)int32
//go:linkname Fn32044 github.com/mpyw/gophper-wasm/php/p213.Fn32044
func Fn32044(*base.Module,int32)int32
//go:linkname Fn32050 github.com/mpyw/gophper-wasm/php/p272.Fn32050
func Fn32050(*base.Module,int32,float64)
//go:linkname Fn32054 github.com/mpyw/gophper-wasm/php/p270.Fn32054
func Fn32054(*base.Module,int32,int32)
//go:linkname Fn32405 github.com/mpyw/gophper-wasm/php/p188.Fn32405
func Fn32405(*base.Module,int32,int32,int32)int32
//go:linkname Fn32411 github.com/mpyw/gophper-wasm/php/p256.Fn32411
func Fn32411(*base.Module,int32,int32,int32)
//go:linkname Fn32435 github.com/mpyw/gophper-wasm/php/p218.Fn32435
func Fn32435(*base.Module,int32,int32,int32,int32)
//go:linkname Fn32679 github.com/mpyw/gophper-wasm/php/p194.Fn32679
func Fn32679(*base.Module,int32,int32)
//go:linkname Fn32740 github.com/mpyw/gophper-wasm/php/p155.Fn32740
func Fn32740(*base.Module,int32,int32,int32,int32)
//go:linkname Fn33742 github.com/mpyw/gophper-wasm/php/p272.Fn33742
func Fn33742(*base.Module,int32)
//go:linkname Fn34278 github.com/mpyw/gophper-wasm/php/p208.Fn34278
func Fn34278(*base.Module,int32)int32
//go:linkname Fn34280 github.com/mpyw/gophper-wasm/php/p266.Fn34280
func Fn34280(*base.Module,int32)
//go:linkname Fn34927 github.com/mpyw/gophper-wasm/php/p252.Fn34927
func Fn34927(*base.Module,int32)int32
//go:linkname Fn35027 github.com/mpyw/gophper-wasm/php/p228.Fn35027
func Fn35027(*base.Module,int32,int32)int32
//go:linkname Fn35030 github.com/mpyw/gophper-wasm/php/p261.Fn35030
func Fn35030(*base.Module,int32)
//go:linkname Fn35167 github.com/mpyw/gophper-wasm/php/p205.Fn35167
func Fn35167(*base.Module,int32,int32,int32)
//go:linkname Fn35168 github.com/mpyw/gophper-wasm/php/p165.Fn35168
func Fn35168(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn35250 github.com/mpyw/gophper-wasm/php/p229.Fn35250
func Fn35250(*base.Module,int32,int32)int32
//go:linkname Fn35502 github.com/mpyw/gophper-wasm/php/p167.Fn35502
func Fn35502(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn35510 github.com/mpyw/gophper-wasm/php/p248.Fn35510
func Fn35510(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn35521 github.com/mpyw/gophper-wasm/php/p267.Fn35521
func Fn35521(*base.Module,int32)int32
//go:linkname Fn35538 github.com/mpyw/gophper-wasm/php/p249.Fn35538
func Fn35538(*base.Module,int32,int32)int32
//go:linkname Fn35541 github.com/mpyw/gophper-wasm/php/p226.Fn35541
func Fn35541(*base.Module,int32,int32,int32)int32
//go:linkname Fn35560 github.com/mpyw/gophper-wasm/php/p264.Fn35560
func Fn35560(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn35747 github.com/mpyw/gophper-wasm/php/p133.Fn35747
func Fn35747(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn35764 github.com/mpyw/gophper-wasm/php/p155.Fn35764
func Fn35764(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn35766 github.com/mpyw/gophper-wasm/php/p271.Fn35766
func Fn35766(*base.Module,int32)int32
//go:linkname Fn36221 github.com/mpyw/gophper-wasm/php/p252.Fn36221
func Fn36221(*base.Module,int32)
//go:linkname Fn36227 github.com/mpyw/gophper-wasm/php/p31.Fn36227
func Fn36227(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn36230 github.com/mpyw/gophper-wasm/php/p155.Fn36230
func Fn36230(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn36231 github.com/mpyw/gophper-wasm/php/p204.Fn36231
func Fn36231(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn36241 github.com/mpyw/gophper-wasm/php/p271.Fn36241
func Fn36241(*base.Module,int32,int32,int32)int32
//go:linkname Fn36242 github.com/mpyw/gophper-wasm/php/p271.Fn36242
func Fn36242(*base.Module,int32,int32,int32)int32
//go:linkname Fn36243 github.com/mpyw/gophper-wasm/php/p266.Fn36243
func Fn36243(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn36448 github.com/mpyw/gophper-wasm/php/p146.Fn36448
func Fn36448(*base.Module,int32,int32)int64
//go:linkname Fn36452 github.com/mpyw/gophper-wasm/php/p42.Fn36452
func Fn36452(*base.Module,int32)int32
//go:linkname Fn36456 github.com/mpyw/gophper-wasm/php/p259.Fn36456
func Fn36456(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn36461 github.com/mpyw/gophper-wasm/php/p220.Fn36461
func Fn36461(*base.Module,int32,int32,int32)int32
//go:linkname Fn36462 github.com/mpyw/gophper-wasm/php/p264.Fn36462
func Fn36462(*base.Module,int32,int32,int32)int32
//go:linkname Fn36476 github.com/mpyw/gophper-wasm/php/p262.Fn36476
func Fn36476(*base.Module,int32)int32
//go:linkname Fn36478 github.com/mpyw/gophper-wasm/php/p265.Fn36478
func Fn36478(*base.Module,int32,int32,int32)int32
//go:linkname Fn36487 github.com/mpyw/gophper-wasm/php/p266.Fn36487
func Fn36487(*base.Module,int32)int32
//go:linkname Fn36499 github.com/mpyw/gophper-wasm/php/p42.Fn36499
func Fn36499(*base.Module,int32)int32
//go:linkname Fn36501 github.com/mpyw/gophper-wasm/php/p253.Fn36501
func Fn36501(*base.Module,int32,int32,int32)int32
//go:linkname Fn36502 github.com/mpyw/gophper-wasm/php/p42.Fn36502
func Fn36502(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn36504 github.com/mpyw/gophper-wasm/php/p42.Fn36504
func Fn36504(*base.Module,int32)
//go:linkname Fn36506 github.com/mpyw/gophper-wasm/php/p245.Fn36506
func Fn36506(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn36535 github.com/mpyw/gophper-wasm/php/p42.Fn36535
func Fn36535(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn36679 github.com/mpyw/gophper-wasm/php/p265.Fn36679
func Fn36679(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn36683 github.com/mpyw/gophper-wasm/php/p272.Fn36683
func Fn36683(*base.Module,int32,int32,int32)int32
//go:linkname Fn37980 github.com/mpyw/gophper-wasm/php/p263.Fn37980
func Fn37980(*base.Module,int32,int32,int32)int32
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
//go:linkname Fn38025 github.com/mpyw/gophper-wasm/php/p155.Fn38025
func Fn38025(*base.Module,int32,int32)int32
