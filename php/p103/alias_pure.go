//go:build !arm64 && !amd64

package p103
import(base"github.com/mpyw/gophper-wasm/php/base"
_"unsafe"
)
//go:linkname Fn1031 github.com/mpyw/gophper-wasm/php/p191.Fn1031
func Fn1031(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn1044 github.com/mpyw/gophper-wasm/php/p248.Fn1044
func Fn1044(*base.Module,int32,int32)int32
//go:linkname Fn1045 github.com/mpyw/gophper-wasm/php/p270.Fn1045
func Fn1045(*base.Module,int32)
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
//go:linkname Fn2739 github.com/mpyw/gophper-wasm/php/p150.Fn2739
func Fn2739(*base.Module,int32)int32
//go:linkname Fn2746 github.com/mpyw/gophper-wasm/php/p202.Fn2746
func Fn2746(*base.Module,int32)int32
//go:linkname Fn4933 github.com/mpyw/gophper-wasm/php/p132.Fn4933
func Fn4933(*base.Module,int32,int32,int32)int32
//go:linkname Fn5171 github.com/mpyw/gophper-wasm/php/p227.Fn5171
func Fn5171(*base.Module,int32,int32)int32
//go:linkname Fn5173 github.com/mpyw/gophper-wasm/php/p228.Fn5173
func Fn5173(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn5182 github.com/mpyw/gophper-wasm/php/p88.Fn5182
func Fn5182(*base.Module,int32,int32,int32,int32)
//go:linkname Fn7814 github.com/mpyw/gophper-wasm/php/p266.Fn7814
func Fn7814(*base.Module,int32)
//go:linkname Fn7846 github.com/mpyw/gophper-wasm/php/p238.Fn7846
func Fn7846(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn10898 github.com/mpyw/gophper-wasm/php/p70.Fn10898
func Fn10898(*base.Module,int32,int32,int32,int32)
//go:linkname Fn11413 github.com/mpyw/gophper-wasm/php/p147.Fn11413
func Fn11413(*base.Module,int32)int32
//go:linkname Fn11415 github.com/mpyw/gophper-wasm/php/p226.Fn11415
func Fn11415(*base.Module,int32)
//go:linkname Fn11439 github.com/mpyw/gophper-wasm/php/p249.Fn11439
func Fn11439(*base.Module)int32
//go:linkname Fn11440 github.com/mpyw/gophper-wasm/php/p249.Fn11440
func Fn11440(*base.Module)int32
//go:linkname Fn11459 github.com/mpyw/gophper-wasm/php/p251.Fn11459
func Fn11459(*base.Module,int32)
//go:linkname Fn11462 github.com/mpyw/gophper-wasm/php/p29.Fn11462
func Fn11462(*base.Module,int32)int32
//go:linkname Fn11465 github.com/mpyw/gophper-wasm/php/p23.Fn11465
func Fn11465(*base.Module,int32,int32,int32)int32
//go:linkname Fn11470 github.com/mpyw/gophper-wasm/php/p261.Fn11470
func Fn11470(*base.Module,int32,int32)int32
//go:linkname Fn11471 github.com/mpyw/gophper-wasm/php/p243.Fn11471
func Fn11471(*base.Module,int32)int32
//go:linkname Fn11472 github.com/mpyw/gophper-wasm/php/p106.Fn11472
func Fn11472(*base.Module,int32,int32)int32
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
//go:linkname Fn11526 github.com/mpyw/gophper-wasm/php/p269.Fn11526
func Fn11526(*base.Module,int32,int32,int32)int32
//go:linkname Fn11529 github.com/mpyw/gophper-wasm/php/p266.Fn11529
func Fn11529(*base.Module,int32,int32)float64
//go:linkname Fn11538 github.com/mpyw/gophper-wasm/php/p270.Fn11538
func Fn11538(*base.Module,int32,int32,int32)int32
//go:linkname Fn11547 github.com/mpyw/gophper-wasm/php/p165.Fn11547
func Fn11547(*base.Module,int32,int32)int32
//go:linkname Fn11550 github.com/mpyw/gophper-wasm/php/p258.Fn11550
func Fn11550(*base.Module,int32,int32,int32,int64)
//go:linkname Fn11555 github.com/mpyw/gophper-wasm/php/p246.Fn11555
func Fn11555(*base.Module,int32,int32,int32,int32)
//go:linkname Fn11630 github.com/mpyw/gophper-wasm/php/p265.Fn11630
func Fn11630(*base.Module,int32,int32,int32,int32)
//go:linkname Fn11631 github.com/mpyw/gophper-wasm/php/p250.Fn11631
func Fn11631(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn11836 github.com/mpyw/gophper-wasm/php/p257.Fn11836
func Fn11836(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn11837 github.com/mpyw/gophper-wasm/php/p237.Fn11837
func Fn11837(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn12021 github.com/mpyw/gophper-wasm/php/p82.Fn12021
func Fn12021(*base.Module,int32,int32)int32
//go:linkname Fn12028 github.com/mpyw/gophper-wasm/php/p19.Fn12028
func Fn12028(*base.Module,int32)int32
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
//go:linkname Fn13309 github.com/mpyw/gophper-wasm/php/p179.Fn13309
func Fn13309(*base.Module,int32,int32)int32
//go:linkname Fn13312 github.com/mpyw/gophper-wasm/php/p161.Fn13312
func Fn13312(*base.Module,int32,int64)int32
//go:linkname Fn13313 github.com/mpyw/gophper-wasm/php/p143.Fn13313
func Fn13313(*base.Module,int32)
//go:linkname Fn13410 github.com/mpyw/gophper-wasm/php/p259.Fn13410
func Fn13410(*base.Module,int32,int32)
//go:linkname Fn13516 github.com/mpyw/gophper-wasm/php/p262.Fn13516
func Fn13516(*base.Module,int32,int32)
//go:linkname Fn13518 github.com/mpyw/gophper-wasm/php/p261.Fn13518
func Fn13518(*base.Module,int32)
//go:linkname Fn13558 github.com/mpyw/gophper-wasm/php/p97.Fn13558
func Fn13558(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn13655 github.com/mpyw/gophper-wasm/php/p178.Fn13655
func Fn13655(*base.Module,int32)int32
//go:linkname Fn13751 github.com/mpyw/gophper-wasm/php/p136.Fn13751
func Fn13751(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn13772 github.com/mpyw/gophper-wasm/php/p271.Fn13772
func Fn13772(*base.Module,int32)int64
//go:linkname Fn13803 github.com/mpyw/gophper-wasm/php/p257.Fn13803
func Fn13803(*base.Module,int32)
//go:linkname Fn13870 github.com/mpyw/gophper-wasm/php/p268.Fn13870
func Fn13870(*base.Module,int32,int32,int32)
//go:linkname Fn13872 github.com/mpyw/gophper-wasm/php/p269.Fn13872
func Fn13872(*base.Module,int32,int32,int32)
//go:linkname Fn14029 github.com/mpyw/gophper-wasm/php/p223.Fn14029
func Fn14029(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn14044 github.com/mpyw/gophper-wasm/php/p140.Fn14044
func Fn14044(*base.Module,int32,int32,int32)int32
//go:linkname Fn14059 github.com/mpyw/gophper-wasm/php/p271.Fn14059
func Fn14059(*base.Module,int32)int32
//go:linkname Fn14060 github.com/mpyw/gophper-wasm/php/p161.Fn14060
func Fn14060(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn15074 github.com/mpyw/gophper-wasm/php/p266.Fn15074
func Fn15074(*base.Module,int32,int32)int32
//go:linkname Fn15086 github.com/mpyw/gophper-wasm/php/p269.Fn15086
func Fn15086(*base.Module,int32,int32,int32)
//go:linkname Fn15273 github.com/mpyw/gophper-wasm/php/p258.Fn15273
func Fn15273(*base.Module,int32)
//go:linkname Fn15275 github.com/mpyw/gophper-wasm/php/p269.Fn15275
func Fn15275(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn15278 github.com/mpyw/gophper-wasm/php/p255.Fn15278
func Fn15278(*base.Module,int32,int32,int32)
//go:linkname Fn15280 github.com/mpyw/gophper-wasm/php/p238.Fn15280
func Fn15280(*base.Module,int32)int32
//go:linkname Fn15283 github.com/mpyw/gophper-wasm/php/p201.Fn15283
func Fn15283(*base.Module,int32)
//go:linkname Fn15284 github.com/mpyw/gophper-wasm/php/p200.Fn15284
func Fn15284(*base.Module,int32,int32)int32
//go:linkname Fn15578 github.com/mpyw/gophper-wasm/php/p261.Fn15578
func Fn15578(*base.Module,int32)int32
//go:linkname Fn15592 github.com/mpyw/gophper-wasm/php/p236.Fn15592
func Fn15592(*base.Module,int32,int32)int32
//go:linkname Fn16058 github.com/mpyw/gophper-wasm/php/p252.Fn16058
func Fn16058(*base.Module,int32)
//go:linkname Fn16060 github.com/mpyw/gophper-wasm/php/p255.Fn16060
func Fn16060(*base.Module,int32)int32
//go:linkname Fn16061 github.com/mpyw/gophper-wasm/php/p206.Fn16061
func Fn16061(*base.Module,int32)int32
//go:linkname Fn16074 github.com/mpyw/gophper-wasm/php/p130.Fn16074
func Fn16074(*base.Module,int32,float64)int32
//go:linkname Fn17643 github.com/mpyw/gophper-wasm/php/p205.Fn17643
func Fn17643(*base.Module,int32,int32,int32)int32
//go:linkname Fn17756 github.com/mpyw/gophper-wasm/php/p267.Fn17756
func Fn17756(*base.Module,int32)
//go:linkname Fn17757 github.com/mpyw/gophper-wasm/php/p268.Fn17757
func Fn17757(*base.Module,int32)
//go:linkname Fn17759 github.com/mpyw/gophper-wasm/php/p248.Fn17759
func Fn17759(*base.Module,int32)int32
//go:linkname Fn17760 github.com/mpyw/gophper-wasm/php/p250.Fn17760
func Fn17760(*base.Module,int32,int32)int32
//go:linkname Fn17772 github.com/mpyw/gophper-wasm/php/p245.Fn17772
func Fn17772(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn17773 github.com/mpyw/gophper-wasm/php/p256.Fn17773
func Fn17773(*base.Module,int32,int32)int32
//go:linkname Fn17778 github.com/mpyw/gophper-wasm/php/p239.Fn17778
func Fn17778(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn17779 github.com/mpyw/gophper-wasm/php/p250.Fn17779
func Fn17779(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn17780 github.com/mpyw/gophper-wasm/php/p256.Fn17780
func Fn17780(*base.Module,int32,int32,int32)int32
//go:linkname Fn17790 github.com/mpyw/gophper-wasm/php/p134.Fn17790
func Fn17790(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn17928 github.com/mpyw/gophper-wasm/php/p74.Fn17928
func Fn17928(*base.Module)
//go:linkname Fn17929 github.com/mpyw/gophper-wasm/php/p74.Fn17929
func Fn17929(*base.Module,int32,int32,int32)
//go:linkname Fn17930 github.com/mpyw/gophper-wasm/php/p74.Fn17930
func Fn17930(*base.Module,int32,int32,int32,int32)
//go:linkname Fn18720 github.com/mpyw/gophper-wasm/php/p266.Fn18720
func Fn18720(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn18826 github.com/mpyw/gophper-wasm/php/p74.Fn18826
func Fn18826(*base.Module,int32,int32,int32)int32
//go:linkname Fn18829 github.com/mpyw/gophper-wasm/php/p267.Fn18829
func Fn18829(*base.Module,int32,int32,int32)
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
//go:linkname Fn22866 github.com/mpyw/gophper-wasm/php/p25.Fn22866
func Fn22866(*base.Module,int32,int32)int32
//go:linkname Fn22877 github.com/mpyw/gophper-wasm/php/p253.Fn22877
func Fn22877(*base.Module,int32,int32)int32
//go:linkname Fn22900 github.com/mpyw/gophper-wasm/php/p192.Fn22900
func Fn22900(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn22901 github.com/mpyw/gophper-wasm/php/p78.Fn22901
func Fn22901(*base.Module,int32)int32
//go:linkname Fn22906 github.com/mpyw/gophper-wasm/php/p230.Fn22906
func Fn22906(*base.Module,int32)
//go:linkname Fn22907 github.com/mpyw/gophper-wasm/php/p252.Fn22907
func Fn22907(*base.Module,int32)int32
//go:linkname Fn22912 github.com/mpyw/gophper-wasm/php/p260.Fn22912
func Fn22912(*base.Module,int32,int32)int32
//go:linkname Fn22916 github.com/mpyw/gophper-wasm/php/p271.Fn22916
func Fn22916(*base.Module,int32,int64)
//go:linkname Fn22921 github.com/mpyw/gophper-wasm/php/p259.Fn22921
func Fn22921(*base.Module,int32,int32)
//go:linkname Fn22942 github.com/mpyw/gophper-wasm/php/p153.Fn22942
func Fn22942(*base.Module,int32)int32
//go:linkname Fn22943 github.com/mpyw/gophper-wasm/php/p165.Fn22943
func Fn22943(*base.Module,int32)int32
//go:linkname Fn22944 github.com/mpyw/gophper-wasm/php/p129.Fn22944
func Fn22944(*base.Module,int32)int32
//go:linkname Fn22952 github.com/mpyw/gophper-wasm/php/p264.Fn22952
func Fn22952(*base.Module,int32)int32
//go:linkname Fn22991 github.com/mpyw/gophper-wasm/php/p230.Fn22991
func Fn22991(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn23002 github.com/mpyw/gophper-wasm/php/p240.Fn23002
func Fn23002(*base.Module,int32,int32)
//go:linkname Fn23037 github.com/mpyw/gophper-wasm/php/p187.Fn23037
func Fn23037(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn23050 github.com/mpyw/gophper-wasm/php/p105.Fn23050
func Fn23050(*base.Module,int32,int32,int32)int32
//go:linkname Fn23212 github.com/mpyw/gophper-wasm/php/p266.Fn23212
func Fn23212(*base.Module,int32)
//go:linkname Fn23218 github.com/mpyw/gophper-wasm/php/p212.Fn23218
func Fn23218(*base.Module,int32,int32)
//go:linkname Fn23219 github.com/mpyw/gophper-wasm/php/p235.Fn23219
func Fn23219(*base.Module,int32)int32
//go:linkname Fn23220 github.com/mpyw/gophper-wasm/php/p203.Fn23220
func Fn23220(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn23221 github.com/mpyw/gophper-wasm/php/p195.Fn23221
func Fn23221(*base.Module,int32)int32
//go:linkname Fn23462 github.com/mpyw/gophper-wasm/php/p132.Fn23462
func Fn23462(*base.Module,int32,int32)int32
//go:linkname Fn23505 github.com/mpyw/gophper-wasm/php/p132.Fn23505
func Fn23505(*base.Module,int32,int32)int32
//go:linkname Fn23517 github.com/mpyw/gophper-wasm/php/p242.Fn23517
func Fn23517(*base.Module,int32,int32,int32)
//go:linkname Fn23522 github.com/mpyw/gophper-wasm/php/p132.Fn23522
func Fn23522(*base.Module,int32,int32)int32
//go:linkname Fn23854 github.com/mpyw/gophper-wasm/php/p161.Fn23854
func Fn23854(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn23857 github.com/mpyw/gophper-wasm/php/p127.Fn23857
func Fn23857(*base.Module,int32)int32
//go:linkname Fn23858 github.com/mpyw/gophper-wasm/php/p205.Fn23858
func Fn23858(*base.Module,int32,int32)
//go:linkname Fn23859 github.com/mpyw/gophper-wasm/php/p140.Fn23859
func Fn23859(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn23860 github.com/mpyw/gophper-wasm/php/p209.Fn23860
func Fn23860(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn23861 github.com/mpyw/gophper-wasm/php/p193.Fn23861
func Fn23861(*base.Module,int32)
//go:linkname Fn23987 github.com/mpyw/gophper-wasm/php/p222.Fn23987
func Fn23987(*base.Module,int32)int32
//go:linkname Fn23989 github.com/mpyw/gophper-wasm/php/p151.Fn23989
func Fn23989(*base.Module,int32)
//go:linkname Fn23991 github.com/mpyw/gophper-wasm/php/p253.Fn23991
func Fn23991(*base.Module,int32,int32)int32
//go:linkname Fn23994 github.com/mpyw/gophper-wasm/php/p251.Fn23994
func Fn23994(*base.Module,int32,int32,int32)int32
//go:linkname Fn23996 github.com/mpyw/gophper-wasm/php/p242.Fn23996
func Fn23996(*base.Module,int32,int32,int32)int32
//go:linkname Fn24000 github.com/mpyw/gophper-wasm/php/p162.Fn24000
func Fn24000(*base.Module,int32)int32
//go:linkname Fn24001 github.com/mpyw/gophper-wasm/php/p219.Fn24001
func Fn24001(*base.Module,int32)
//go:linkname Fn24006 github.com/mpyw/gophper-wasm/php/p169.Fn24006
func Fn24006(*base.Module,int32,int64,int32,int32,int32)int32
//go:linkname Fn24007 github.com/mpyw/gophper-wasm/php/p179.Fn24007
func Fn24007(*base.Module,int32,int32)int32
//go:linkname Fn24008 github.com/mpyw/gophper-wasm/php/p185.Fn24008
func Fn24008(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn24059 github.com/mpyw/gophper-wasm/php/p184.Fn24059
func Fn24059(*base.Module,int32)
//go:linkname Fn24076 github.com/mpyw/gophper-wasm/php/p201.Fn24076
func Fn24076(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn30728 github.com/mpyw/gophper-wasm/php/p262.Fn30728
func Fn30728(*base.Module,int32,int32,int32)int32
//go:linkname Fn30730 github.com/mpyw/gophper-wasm/php/p270.Fn30730
func Fn30730(*base.Module,int32,int32)
//go:linkname Fn30732 github.com/mpyw/gophper-wasm/php/p239.Fn30732
func Fn30732(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn30786 github.com/mpyw/gophper-wasm/php/p248.Fn30786
func Fn30786(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn30840 github.com/mpyw/gophper-wasm/php/p256.Fn30840
func Fn30840(*base.Module,int32,int32,int32)int32
//go:linkname Fn33034 github.com/mpyw/gophper-wasm/php/p267.Fn33034
func Fn33034(*base.Module,int32)int32
//go:linkname Fn33043 github.com/mpyw/gophper-wasm/php/p240.Fn33043
func Fn33043(*base.Module,int32,int32,int32)int32
//go:linkname Fn33165 github.com/mpyw/gophper-wasm/php/p72.Fn33165
func Fn33165(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn33360 github.com/mpyw/gophper-wasm/php/p119.Fn33360
func Fn33360(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn33388 github.com/mpyw/gophper-wasm/php/p188.Fn33388
func Fn33388(*base.Module,int32,int32,int32)int32
//go:linkname Fn33949 github.com/mpyw/gophper-wasm/php/p271.Fn33949
func Fn33949(*base.Module,int32)int32
//go:linkname Fn34278 github.com/mpyw/gophper-wasm/php/p208.Fn34278
func Fn34278(*base.Module,int32)int32
//go:linkname Fn34280 github.com/mpyw/gophper-wasm/php/p266.Fn34280
func Fn34280(*base.Module,int32)
//go:linkname Fn34904 github.com/mpyw/gophper-wasm/php/p156.Fn34904
func Fn34904(*base.Module,int32,int32)
//go:linkname Fn35256 github.com/mpyw/gophper-wasm/php/p266.Fn35256
func Fn35256(*base.Module,int32,int32,int32,int32)
//go:linkname Fn35263 github.com/mpyw/gophper-wasm/php/p229.Fn35263
func Fn35263(*base.Module,int32,int32)int32
//go:linkname Fn35403 github.com/mpyw/gophper-wasm/php/p264.Fn35403
func Fn35403(*base.Module,int32,int32,int32)int32
//go:linkname Fn35408 github.com/mpyw/gophper-wasm/php/p149.Fn35408
func Fn35408(*base.Module,int32,int32)int32
//go:linkname Fn35410 github.com/mpyw/gophper-wasm/php/p272.Fn35410
func Fn35410(*base.Module,int32,int32)
//go:linkname Fn35414 github.com/mpyw/gophper-wasm/php/p241.Fn35414
func Fn35414(*base.Module,int32)int32
//go:linkname Fn35440 github.com/mpyw/gophper-wasm/php/p253.Fn35440
func Fn35440(*base.Module,int32,int32)
//go:linkname Fn35442 github.com/mpyw/gophper-wasm/php/p168.Fn35442
func Fn35442(*base.Module,int32,int32,int32,int32)
//go:linkname Fn35480 github.com/mpyw/gophper-wasm/php/p261.Fn35480
func Fn35480(*base.Module,int32,int32)int32
//go:linkname Fn35518 github.com/mpyw/gophper-wasm/php/p152.Fn35518
func Fn35518(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn35521 github.com/mpyw/gophper-wasm/php/p267.Fn35521
func Fn35521(*base.Module,int32)int32
//go:linkname Fn35527 github.com/mpyw/gophper-wasm/php/p268.Fn35527
func Fn35527(*base.Module,int32,int32)int32
//go:linkname Fn35532 github.com/mpyw/gophper-wasm/php/p263.Fn35532
func Fn35532(*base.Module,int32,int32)int32
//go:linkname Fn35575 github.com/mpyw/gophper-wasm/php/p272.Fn35575
func Fn35575(*base.Module,int32)int32
//go:linkname Fn35875 github.com/mpyw/gophper-wasm/php/p260.Fn35875
func Fn35875(*base.Module,int32)
//go:linkname Fn35886 github.com/mpyw/gophper-wasm/php/p226.Fn35886
func Fn35886(*base.Module,int32,int32)int32
//go:linkname Fn36625 github.com/mpyw/gophper-wasm/php/p228.Fn36625
func Fn36625(*base.Module,int32,int32)int32
//go:linkname Fn36626 github.com/mpyw/gophper-wasm/php/p228.Fn36626
func Fn36626(*base.Module,int32,int32,int32)int32
//go:linkname Fn36628 github.com/mpyw/gophper-wasm/php/p245.Fn36628
func Fn36628(*base.Module,int32)
//go:linkname Fn36632 github.com/mpyw/gophper-wasm/php/p270.Fn36632
func Fn36632(*base.Module,int32)
//go:linkname Fn36713 github.com/mpyw/gophper-wasm/php/p265.Fn36713
func Fn36713(*base.Module,int32,int32,int32)
//go:linkname Fn36717 github.com/mpyw/gophper-wasm/php/p272.Fn36717
func Fn36717(*base.Module,int32,int32)int32
//go:linkname Fn36742 github.com/mpyw/gophper-wasm/php/p263.Fn36742
func Fn36742(*base.Module,int32)
//go:linkname Fn36743 github.com/mpyw/gophper-wasm/php/p245.Fn36743
func Fn36743(*base.Module,int32,int32)int32
//go:linkname Fn36745 github.com/mpyw/gophper-wasm/php/p265.Fn36745
func Fn36745(*base.Module,int32,int32,int32)
//go:linkname Fn36747 github.com/mpyw/gophper-wasm/php/p268.Fn36747
func Fn36747(*base.Module,int32,int32,int32)
//go:linkname Fn36803 github.com/mpyw/gophper-wasm/php/p272.Fn36803
func Fn36803(*base.Module,int32,int32)int32
//go:linkname Fn36843 github.com/mpyw/gophper-wasm/php/p269.Fn36843
func Fn36843(*base.Module,int32,int32)int32
//go:linkname Fn37789 github.com/mpyw/gophper-wasm/php/p267.Fn37789
func Fn37789(*base.Module,int32)int32
//go:linkname Fn37838 github.com/mpyw/gophper-wasm/php/p272.Fn37838
func Fn37838(*base.Module,int32)int32
//go:linkname Fn37863 github.com/mpyw/gophper-wasm/php/p256.Fn37863
func Fn37863(*base.Module,float64,float64)float64
//go:linkname Fn37864 github.com/mpyw/gophper-wasm/php/p82.Fn37864
func Fn37864(*base.Module,float64,int32)int32
//go:linkname Fn37865 github.com/mpyw/gophper-wasm/php/p255.Fn37865
func Fn37865(*base.Module,float64,float64,int32)float64
//go:linkname Fn37866 github.com/mpyw/gophper-wasm/php/p248.Fn37866
func Fn37866(*base.Module,float64)float64
//go:linkname Fn37892 github.com/mpyw/gophper-wasm/php/p248.Fn37892
func Fn37892(*base.Module,float64)float64
//go:linkname Fn37958 github.com/mpyw/gophper-wasm/php/p270.Fn37958
func Fn37958(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn37972 github.com/mpyw/gophper-wasm/php/p173.Fn37972
func Fn37972(*base.Module,int32,int32,int32,int32)
//go:linkname Fn37983 github.com/mpyw/gophper-wasm/php/p267.Fn37983
func Fn37983(*base.Module,int32,int32,int32)int32
//go:linkname Fn37985 github.com/mpyw/gophper-wasm/php/p223.Fn37985
func Fn37985(*base.Module,int32,int32)int32
//go:linkname Fn37989 github.com/mpyw/gophper-wasm/php/p225.Fn37989
func Fn37989(*base.Module,int32,int32)int32
//go:linkname Fn37990 github.com/mpyw/gophper-wasm/php/p265.Fn37990
func Fn37990(*base.Module,int32,int32)int32
//go:linkname Fn37991 github.com/mpyw/gophper-wasm/php/p272.Fn37991
func Fn37991(*base.Module,int32,int32)int32
//go:linkname Fn37996 github.com/mpyw/gophper-wasm/php/p209.Fn37996
func Fn37996(*base.Module,int32,int32,int32)int32
//go:linkname Fn37997 github.com/mpyw/gophper-wasm/php/p172.Fn37997
func Fn37997(*base.Module,int32)int32
//go:linkname Fn38006 github.com/mpyw/gophper-wasm/php/p139.Fn38006
func Fn38006(*base.Module,int32,int32)int32
//go:linkname Fn38022 github.com/mpyw/gophper-wasm/php/p67.Fn38022
func Fn38022(*base.Module,int32)int32
//go:linkname Fn38023 github.com/mpyw/gophper-wasm/php/p130.Fn38023
func Fn38023(*base.Module,int32)
