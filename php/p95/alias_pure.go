//go:build !arm64 && !amd64

package p95
import(base"github.com/mpyw/gophper-wasm/php/base"
_"unsafe"
)
//go:linkname Fn568 github.com/mpyw/gophper-wasm/php/p254.Fn568
func Fn568(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn577 github.com/mpyw/gophper-wasm/php/p129.Fn577
func Fn577(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn582 github.com/mpyw/gophper-wasm/php/p267.Fn582
func Fn582(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn641 github.com/mpyw/gophper-wasm/php/p261.Fn641
func Fn641(*base.Module,int32)
//go:linkname Fn645 github.com/mpyw/gophper-wasm/php/p27.Fn645
func Fn645(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn10898 github.com/mpyw/gophper-wasm/php/p70.Fn10898
func Fn10898(*base.Module,int32,int32,int32,int32)
//go:linkname Fn11342 github.com/mpyw/gophper-wasm/php/p21.Fn11342
func Fn11342(*base.Module,int32,int32,int32,int32,int32,int32)
//go:linkname Fn11343 github.com/mpyw/gophper-wasm/php/p109.Fn11343
func Fn11343(*base.Module,int32,int32,int32,int32)
//go:linkname Fn11344 github.com/mpyw/gophper-wasm/php/p241.Fn11344
func Fn11344(*base.Module,int32)
//go:linkname Fn11346 github.com/mpyw/gophper-wasm/php/p93.Fn11346
func Fn11346(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn11348 github.com/mpyw/gophper-wasm/php/p152.Fn11348
func Fn11348(*base.Module,int32,int32,int32)
//go:linkname Fn11413 github.com/mpyw/gophper-wasm/php/p147.Fn11413
func Fn11413(*base.Module,int32)int32
//go:linkname Fn11415 github.com/mpyw/gophper-wasm/php/p226.Fn11415
func Fn11415(*base.Module,int32)
//go:linkname Fn11437 github.com/mpyw/gophper-wasm/php/p249.Fn11437
func Fn11437(*base.Module)int32
//go:linkname Fn11472 github.com/mpyw/gophper-wasm/php/p106.Fn11472
func Fn11472(*base.Module,int32,int32)int32
//go:linkname Fn11492 github.com/mpyw/gophper-wasm/php/p258.Fn11492
func Fn11492(*base.Module,int32,int32)int32
//go:linkname Fn11502 github.com/mpyw/gophper-wasm/php/p250.Fn11502
func Fn11502(*base.Module,int32,int32)
//go:linkname Fn11503 github.com/mpyw/gophper-wasm/php/p223.Fn11503
func Fn11503(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn11520 github.com/mpyw/gophper-wasm/php/p269.Fn11520
func Fn11520(*base.Module,int32,int32)int32
//go:linkname Fn11538 github.com/mpyw/gophper-wasm/php/p270.Fn11538
func Fn11538(*base.Module,int32,int32,int32)int32
//go:linkname Fn11550 github.com/mpyw/gophper-wasm/php/p258.Fn11550
func Fn11550(*base.Module,int32,int32,int32,int64)
//go:linkname Fn11563 github.com/mpyw/gophper-wasm/php/p260.Fn11563
func Fn11563(*base.Module,int32,int64,int32)
//go:linkname Fn13254 github.com/mpyw/gophper-wasm/php/p193.Fn13254
func Fn13254(*base.Module)int32
//go:linkname Fn13285 github.com/mpyw/gophper-wasm/php/p242.Fn13285
func Fn13285(*base.Module,int32,int32,int32)int32
//go:linkname Fn13295 github.com/mpyw/gophper-wasm/php/p216.Fn13295
func Fn13295(*base.Module,int32,int32,int32)int32
//go:linkname Fn13311 github.com/mpyw/gophper-wasm/php/p161.Fn13311
func Fn13311(*base.Module,int32,int32,int32)int32
//go:linkname Fn13319 github.com/mpyw/gophper-wasm/php/p150.Fn13319
func Fn13319(*base.Module,int32,int32,int32)
//go:linkname Fn13772 github.com/mpyw/gophper-wasm/php/p271.Fn13772
func Fn13772(*base.Module,int32)int64
//go:linkname Fn13785 github.com/mpyw/gophper-wasm/php/p263.Fn13785
func Fn13785(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn14000 github.com/mpyw/gophper-wasm/php/p18.Fn14000
func Fn14000(*base.Module)int32
//go:linkname Fn15432 github.com/mpyw/gophper-wasm/php/p271.Fn15432
func Fn15432(*base.Module,int32)int32
//go:linkname Fn15577 github.com/mpyw/gophper-wasm/php/p263.Fn15577
func Fn15577(*base.Module,int32,int32)int32
//go:linkname Fn15578 github.com/mpyw/gophper-wasm/php/p261.Fn15578
func Fn15578(*base.Module,int32)int32
//go:linkname Fn15581 github.com/mpyw/gophper-wasm/php/p267.Fn15581
func Fn15581(*base.Module,int32,int32)int32
//go:linkname Fn15592 github.com/mpyw/gophper-wasm/php/p236.Fn15592
func Fn15592(*base.Module,int32,int32)int32
//go:linkname Fn16129 github.com/mpyw/gophper-wasm/php/p215.Fn16129
func Fn16129(*base.Module,int32,int32,int32)
//go:linkname Fn16130 github.com/mpyw/gophper-wasm/php/p234.Fn16130
func Fn16130(*base.Module,int32,int32)
//go:linkname Fn17056 github.com/mpyw/gophper-wasm/php/p268.Fn17056
func Fn17056(*base.Module,int32,int32)int32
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
//go:linkname Fn17220 github.com/mpyw/gophper-wasm/php/p268.Fn17220
func Fn17220(*base.Module,int32,int32)int32
//go:linkname Fn17223 github.com/mpyw/gophper-wasm/php/p270.Fn17223
func Fn17223(*base.Module,int32)
//go:linkname Fn17258 github.com/mpyw/gophper-wasm/php/p254.Fn17258
func Fn17258(*base.Module,int32,int32)int32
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
//go:linkname Fn17981 github.com/mpyw/gophper-wasm/php/p266.Fn17981
func Fn17981(*base.Module,int32)
//go:linkname Fn18003 github.com/mpyw/gophper-wasm/php/p271.Fn18003
func Fn18003(*base.Module,int32,int32,int32)int32
//go:linkname Fn18028 github.com/mpyw/gophper-wasm/php/p266.Fn18028
func Fn18028(*base.Module,int32)
//go:linkname Fn18031 github.com/mpyw/gophper-wasm/php/p158.Fn18031
func Fn18031(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn18043 github.com/mpyw/gophper-wasm/php/p232.Fn18043
func Fn18043(*base.Module,int32,int32)int32
//go:linkname Fn18047 github.com/mpyw/gophper-wasm/php/p267.Fn18047
func Fn18047(*base.Module,int32,int32)int32
//go:linkname Fn18049 github.com/mpyw/gophper-wasm/php/p271.Fn18049
func Fn18049(*base.Module,int32,int32,int32)int32
//go:linkname Fn18068 github.com/mpyw/gophper-wasm/php/p273.Fn18068
func Fn18068(*base.Module,int32,int32)int32
//go:linkname Fn18078 github.com/mpyw/gophper-wasm/php/p255.Fn18078
func Fn18078(*base.Module,int32)int32
//go:linkname Fn18570 github.com/mpyw/gophper-wasm/php/p265.Fn18570
func Fn18570(*base.Module,int32)
//go:linkname Fn18826 github.com/mpyw/gophper-wasm/php/p74.Fn18826
func Fn18826(*base.Module,int32,int32,int32)int32
//go:linkname Fn18829 github.com/mpyw/gophper-wasm/php/p267.Fn18829
func Fn18829(*base.Module,int32,int32,int32)
//go:linkname Fn18831 github.com/mpyw/gophper-wasm/php/p265.Fn18831
func Fn18831(*base.Module,int32,int32,int32,int32)
//go:linkname Fn19064 github.com/mpyw/gophper-wasm/php/p158.Fn19064
func Fn19064(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn19065 github.com/mpyw/gophper-wasm/php/p239.Fn19065
func Fn19065(*base.Module,int32)int32
//go:linkname Fn19175 github.com/mpyw/gophper-wasm/php/p271.Fn19175
func Fn19175(*base.Module,int32)
//go:linkname Fn19193 github.com/mpyw/gophper-wasm/php/p247.Fn19193
func Fn19193(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn19198 github.com/mpyw/gophper-wasm/php/p231.Fn19198
func Fn19198(*base.Module,int32,int32,int32)int32
//go:linkname Fn19206 github.com/mpyw/gophper-wasm/php/p271.Fn19206
func Fn19206(*base.Module,int32,int32)int32
//go:linkname Fn19817 github.com/mpyw/gophper-wasm/php/p252.Fn19817
func Fn19817(*base.Module,int32,int32)int32
//go:linkname Fn19830 github.com/mpyw/gophper-wasm/php/p240.Fn19830
func Fn19830(*base.Module,int32,int32)int32
//go:linkname Fn20024 github.com/mpyw/gophper-wasm/php/p272.Fn20024
func Fn20024(*base.Module,int32)
//go:linkname Fn22847 github.com/mpyw/gophper-wasm/php/p25.Fn22847
func Fn22847(*base.Module,int32,int32,int32)
//go:linkname Fn22850 github.com/mpyw/gophper-wasm/php/p142.Fn22850
func Fn22850(*base.Module,int32)
//go:linkname Fn22852 github.com/mpyw/gophper-wasm/php/p261.Fn22852
func Fn22852(*base.Module,int32,int32)
//go:linkname Fn22853 github.com/mpyw/gophper-wasm/php/p61.Fn22853
func Fn22853(*base.Module,int32,int32)
//go:linkname Fn22857 github.com/mpyw/gophper-wasm/php/p25.Fn22857
func Fn22857(*base.Module)int32
//go:linkname Fn22859 github.com/mpyw/gophper-wasm/php/p226.Fn22859
func Fn22859(*base.Module,int64)int32
//go:linkname Fn22872 github.com/mpyw/gophper-wasm/php/p25.Fn22872
func Fn22872(*base.Module,int32,int64)int32
//go:linkname Fn22878 github.com/mpyw/gophper-wasm/php/p264.Fn22878
func Fn22878(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn22883 github.com/mpyw/gophper-wasm/php/p234.Fn22883
func Fn22883(*base.Module,int32,int32)int32
//go:linkname Fn22885 github.com/mpyw/gophper-wasm/php/p230.Fn22885
func Fn22885(*base.Module,int32,int32,int32)int32
//go:linkname Fn22887 github.com/mpyw/gophper-wasm/php/p243.Fn22887
func Fn22887(*base.Module,int32)
//go:linkname Fn22911 github.com/mpyw/gophper-wasm/php/p228.Fn22911
func Fn22911(*base.Module,int32)int32
//go:linkname Fn22912 github.com/mpyw/gophper-wasm/php/p260.Fn22912
func Fn22912(*base.Module,int32,int32)int32
//go:linkname Fn22913 github.com/mpyw/gophper-wasm/php/p25.Fn22913
func Fn22913(*base.Module,int32,int32,int32)
//go:linkname Fn22926 github.com/mpyw/gophper-wasm/php/p245.Fn22926
func Fn22926(*base.Module,int32,int32,int32,int32)
//go:linkname Fn22931 github.com/mpyw/gophper-wasm/php/p235.Fn22931
func Fn22931(*base.Module,int32)int32
//go:linkname Fn22932 github.com/mpyw/gophper-wasm/php/p180.Fn22932
func Fn22932(*base.Module,int32)
//go:linkname Fn23034 github.com/mpyw/gophper-wasm/php/p158.Fn23034
func Fn23034(*base.Module,int32,int32)int32
//go:linkname Fn23040 github.com/mpyw/gophper-wasm/php/p94.Fn23040
func Fn23040(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn23042 github.com/mpyw/gophper-wasm/php/p270.Fn23042
func Fn23042(*base.Module,int32,int32,int32)int32
//go:linkname Fn23043 github.com/mpyw/gophper-wasm/php/p239.Fn23043
func Fn23043(*base.Module,int32)int32
//go:linkname Fn23044 github.com/mpyw/gophper-wasm/php/p256.Fn23044
func Fn23044(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn23045 github.com/mpyw/gophper-wasm/php/p213.Fn23045
func Fn23045(*base.Module,int32)int32
//go:linkname Fn23046 github.com/mpyw/gophper-wasm/php/p222.Fn23046
func Fn23046(*base.Module,int32,int32,int32,int32)
//go:linkname Fn23047 github.com/mpyw/gophper-wasm/php/p140.Fn23047
func Fn23047(*base.Module,int32,int32)
//go:linkname Fn23048 github.com/mpyw/gophper-wasm/php/p209.Fn23048
func Fn23048(*base.Module,int32,int64,int32)int32
//go:linkname Fn23055 github.com/mpyw/gophper-wasm/php/p263.Fn23055
func Fn23055(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn23061 github.com/mpyw/gophper-wasm/php/p61.Fn23061
func Fn23061(*base.Module,int32,int32)
//go:linkname Fn23080 github.com/mpyw/gophper-wasm/php/p257.Fn23080
func Fn23080(*base.Module,int32,int32)int32
//go:linkname Fn23081 github.com/mpyw/gophper-wasm/php/p174.Fn23081
func Fn23081(*base.Module,int32,int32)int32
//go:linkname Fn23443 github.com/mpyw/gophper-wasm/php/p267.Fn23443
func Fn23443(*base.Module,int32,int32)int32
//go:linkname Fn23462 github.com/mpyw/gophper-wasm/php/p132.Fn23462
func Fn23462(*base.Module,int32,int32)int32
//go:linkname Fn23499 github.com/mpyw/gophper-wasm/php/p81.Fn23499
func Fn23499(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn23509 github.com/mpyw/gophper-wasm/php/p250.Fn23509
func Fn23509(*base.Module,int32,int32,int32)int32
//go:linkname Fn23601 github.com/mpyw/gophper-wasm/php/p46.Fn23601
func Fn23601(*base.Module,int32,int32,int32)int32
//go:linkname Fn23652 github.com/mpyw/gophper-wasm/php/p130.Fn23652
func Fn23652(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn23658 github.com/mpyw/gophper-wasm/php/p100.Fn23658
func Fn23658(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn23709 github.com/mpyw/gophper-wasm/php/p150.Fn23709
func Fn23709(*base.Module,int32)int32
//go:linkname Fn23738 github.com/mpyw/gophper-wasm/php/p92.Fn23738
func Fn23738(*base.Module,int32,int32)int64
//go:linkname Fn26098 github.com/mpyw/gophper-wasm/php/p268.Fn26098
func Fn26098(*base.Module,int32,int32,int32,int32)
//go:linkname Fn26112 github.com/mpyw/gophper-wasm/php/p273.Fn26112
func Fn26112(*base.Module,int32)int32
//go:linkname Fn26190 github.com/mpyw/gophper-wasm/php/p130.Fn26190
func Fn26190(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn29135 github.com/mpyw/gophper-wasm/php/p265.Fn29135
func Fn29135(*base.Module,int32,int32)
//go:linkname Fn29136 github.com/mpyw/gophper-wasm/php/p248.Fn29136
func Fn29136(*base.Module,int32,int32,int32)
//go:linkname Fn29419 github.com/mpyw/gophper-wasm/php/p170.Fn29419
func Fn29419(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn29483 github.com/mpyw/gophper-wasm/php/p138.Fn29483
func Fn29483(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)int64
//go:linkname Fn29485 github.com/mpyw/gophper-wasm/php/p264.Fn29485
func Fn29485(*base.Module,int32,int32)float64
//go:linkname Fn29686 github.com/mpyw/gophper-wasm/php/p62.Fn29686
func Fn29686(*base.Module,int32,int32,int32)
//go:linkname Fn29816 github.com/mpyw/gophper-wasm/php/p172.Fn29816
func Fn29816(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn29820 github.com/mpyw/gophper-wasm/php/p99.Fn29820
func Fn29820(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn30193 github.com/mpyw/gophper-wasm/php/p268.Fn30193
func Fn30193(*base.Module,int64,int32)int32
//go:linkname Fn30194 github.com/mpyw/gophper-wasm/php/p268.Fn30194
func Fn30194(*base.Module,int64,int32)int32
//go:linkname Fn31038 github.com/mpyw/gophper-wasm/php/p261.Fn31038
func Fn31038(*base.Module,int32,int32,int32)
//go:linkname Fn31039 github.com/mpyw/gophper-wasm/php/p180.Fn31039
func Fn31039(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn35946 github.com/mpyw/gophper-wasm/php/p273.Fn35946
func Fn35946(*base.Module,int32)
//go:linkname Fn35948 github.com/mpyw/gophper-wasm/php/p50.Fn35948
func Fn35948(*base.Module,int32,int32)int32
//go:linkname Fn35949 github.com/mpyw/gophper-wasm/php/p259.Fn35949
func Fn35949(*base.Module,int32)
//go:linkname Fn35950 github.com/mpyw/gophper-wasm/php/p201.Fn35950
func Fn35950(*base.Module,int32,int32,int32)int32
//go:linkname Fn35952 github.com/mpyw/gophper-wasm/php/p215.Fn35952
func Fn35952(*base.Module,int32,int32,int32)int32
//go:linkname Fn35953 github.com/mpyw/gophper-wasm/php/p222.Fn35953
func Fn35953(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn35955 github.com/mpyw/gophper-wasm/php/p225.Fn35955
func Fn35955(*base.Module,int32,int32,int32,int32)
//go:linkname Fn36001 github.com/mpyw/gophper-wasm/php/p249.Fn36001
func Fn36001(*base.Module,int32,int32,int32)
//go:linkname Fn36065 github.com/mpyw/gophper-wasm/php/p219.Fn36065
func Fn36065(*base.Module,int32,int32,int32)int32
//go:linkname Fn36066 github.com/mpyw/gophper-wasm/php/p233.Fn36066
func Fn36066(*base.Module,int32,int32,int32)int32
//go:linkname Fn36068 github.com/mpyw/gophper-wasm/php/p245.Fn36068
func Fn36068(*base.Module,int32,int32,int32)int32
//go:linkname Fn36069 github.com/mpyw/gophper-wasm/php/p240.Fn36069
func Fn36069(*base.Module,int32,int32)int32
//go:linkname Fn36079 github.com/mpyw/gophper-wasm/php/p262.Fn36079
func Fn36079(*base.Module,int32,int32,int32,int32)
//go:linkname Fn36083 github.com/mpyw/gophper-wasm/php/p262.Fn36083
func Fn36083(*base.Module,int32,int32)
//go:linkname Fn36084 github.com/mpyw/gophper-wasm/php/p244.Fn36084
func Fn36084(*base.Module,int32,int32)
//go:linkname Fn36085 github.com/mpyw/gophper-wasm/php/p263.Fn36085
func Fn36085(*base.Module,int32,int32)int32
//go:linkname Fn36095 github.com/mpyw/gophper-wasm/php/p266.Fn36095
func Fn36095(*base.Module,int32)int32
//go:linkname Fn36214 github.com/mpyw/gophper-wasm/php/p184.Fn36214
func Fn36214(*base.Module,int32,int32)int32
//go:linkname Fn36217 github.com/mpyw/gophper-wasm/php/p148.Fn36217
func Fn36217(*base.Module,int32,int32,int32)
//go:linkname Fn36218 github.com/mpyw/gophper-wasm/php/p209.Fn36218
func Fn36218(*base.Module,int32,int32,int32)
//go:linkname Fn36219 github.com/mpyw/gophper-wasm/php/p184.Fn36219
func Fn36219(*base.Module,int32,int32)int32
//go:linkname Fn37099 github.com/mpyw/gophper-wasm/php/p235.Fn37099
func Fn37099(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn37119 github.com/mpyw/gophper-wasm/php/p238.Fn37119
func Fn37119(*base.Module,int32)
//go:linkname Fn37127 github.com/mpyw/gophper-wasm/php/p209.Fn37127
func Fn37127(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn37128 github.com/mpyw/gophper-wasm/php/p208.Fn37128
func Fn37128(*base.Module,int32)int32
//go:linkname Fn37129 github.com/mpyw/gophper-wasm/php/p119.Fn37129
func Fn37129(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn37134 github.com/mpyw/gophper-wasm/php/p124.Fn37134
func Fn37134(*base.Module,int32,int32,int32)
//go:linkname Fn37790 github.com/mpyw/gophper-wasm/php/p269.Fn37790
func Fn37790(*base.Module,int32,int32,int32,int32)
//go:linkname Fn37826 github.com/mpyw/gophper-wasm/php/p272.Fn37826
func Fn37826(*base.Module,int32)int32
//go:linkname Fn37851 github.com/mpyw/gophper-wasm/php/p184.Fn37851
func Fn37851(*base.Module,int32,int32)int32
//go:linkname Fn37887 github.com/mpyw/gophper-wasm/php/p143.Fn37887
func Fn37887(*base.Module,float64,float64)float64
//go:linkname Fn37939 github.com/mpyw/gophper-wasm/php/p187.Fn37939
func Fn37939(*base.Module,int32,int32,int32)int32
//go:linkname Fn37942 github.com/mpyw/gophper-wasm/php/p268.Fn37942
func Fn37942(*base.Module,int32,int32)int32
//go:linkname Fn37943 github.com/mpyw/gophper-wasm/php/p232.Fn37943
func Fn37943(*base.Module,int32,int32)int32
//go:linkname Fn37951 github.com/mpyw/gophper-wasm/php/p231.Fn37951
func Fn37951(*base.Module,int32,int32,int32,int32)int32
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
//go:linkname Fn38024 github.com/mpyw/gophper-wasm/php/p264.Fn38024
func Fn38024(*base.Module,int32,int32)int32
