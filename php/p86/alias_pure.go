//go:build !arm64 && !amd64

package p86
import(base"github.com/mpyw/gophper-wasm/php/base"
_"unsafe"
)
//go:linkname Fn359 github.com/mpyw/gophper-wasm/php/p242.Fn359
func Fn359(*base.Module,int64,int32)int32
//go:linkname Fn376 github.com/mpyw/gophper-wasm/php/p273.Fn376
func Fn376(*base.Module)int32
//go:linkname Fn377 github.com/mpyw/gophper-wasm/php/p271.Fn377
func Fn377(*base.Module,int32)
//go:linkname Fn4448 github.com/mpyw/gophper-wasm/php/p224.Fn4448
func Fn4448(*base.Module,int32,int32,int32)int32
//go:linkname Fn4502 github.com/mpyw/gophper-wasm/php/p66.Fn4502
func Fn4502(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn5440 github.com/mpyw/gophper-wasm/php/p190.Fn5440
func Fn5440(*base.Module,int32,int32,int32,int32)
//go:linkname Fn7667 github.com/mpyw/gophper-wasm/php/p207.Fn7667
func Fn7667(*base.Module,int32,int32,int32)int32
//go:linkname Fn7805 github.com/mpyw/gophper-wasm/php/p183.Fn7805
func Fn7805(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn7806 github.com/mpyw/gophper-wasm/php/p244.Fn7806
func Fn7806(*base.Module,int32,int32)int32
//go:linkname Fn7814 github.com/mpyw/gophper-wasm/php/p266.Fn7814
func Fn7814(*base.Module,int32)
//go:linkname Fn7815 github.com/mpyw/gophper-wasm/php/p272.Fn7815
func Fn7815(*base.Module,int32)
//go:linkname Fn7845 github.com/mpyw/gophper-wasm/php/p235.Fn7845
func Fn7845(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn10648 github.com/mpyw/gophper-wasm/php/p230.Fn10648
func Fn10648(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn10649 github.com/mpyw/gophper-wasm/php/p269.Fn10649
func Fn10649(*base.Module,int32)int32
//go:linkname Fn10881 github.com/mpyw/gophper-wasm/php/p273.Fn10881
func Fn10881(*base.Module,int32)int32
//go:linkname Fn10898 github.com/mpyw/gophper-wasm/php/p70.Fn10898
func Fn10898(*base.Module,int32,int32,int32,int32)
//go:linkname Fn11086 github.com/mpyw/gophper-wasm/php/p268.Fn11086
func Fn11086(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11088 github.com/mpyw/gophper-wasm/php/p270.Fn11088
func Fn11088(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11415 github.com/mpyw/gophper-wasm/php/p226.Fn11415
func Fn11415(*base.Module,int32)
//go:linkname Fn11434 github.com/mpyw/gophper-wasm/php/p249.Fn11434
func Fn11434(*base.Module)int32
//go:linkname Fn11435 github.com/mpyw/gophper-wasm/php/p249.Fn11435
func Fn11435(*base.Module)int32
//go:linkname Fn11437 github.com/mpyw/gophper-wasm/php/p249.Fn11437
func Fn11437(*base.Module)int32
//go:linkname Fn11438 github.com/mpyw/gophper-wasm/php/p249.Fn11438
func Fn11438(*base.Module)int32
//go:linkname Fn11439 github.com/mpyw/gophper-wasm/php/p249.Fn11439
func Fn11439(*base.Module)int32
//go:linkname Fn11440 github.com/mpyw/gophper-wasm/php/p249.Fn11440
func Fn11440(*base.Module)int32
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
//go:linkname Fn11493 github.com/mpyw/gophper-wasm/php/p272.Fn11493
func Fn11493(*base.Module,int32)int32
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
//go:linkname Fn11538 github.com/mpyw/gophper-wasm/php/p270.Fn11538
func Fn11538(*base.Module,int32,int32,int32)int32
//go:linkname Fn11572 github.com/mpyw/gophper-wasm/php/p261.Fn11572
func Fn11572(*base.Module,int32,int32,int32)
//go:linkname Fn11816 github.com/mpyw/gophper-wasm/php/p217.Fn11816
func Fn11816(*base.Module,int32,int32)
//go:linkname Fn11832 github.com/mpyw/gophper-wasm/php/p101.Fn11832
func Fn11832(*base.Module,int32,int32)int32
//go:linkname Fn11842 github.com/mpyw/gophper-wasm/php/p231.Fn11842
func Fn11842(*base.Module,int32,int32)
//go:linkname Fn11865 github.com/mpyw/gophper-wasm/php/p193.Fn11865
func Fn11865(*base.Module,int32,int32)int32
//go:linkname Fn11869 github.com/mpyw/gophper-wasm/php/p29.Fn11869
func Fn11869(*base.Module,int32)
//go:linkname Fn11870 github.com/mpyw/gophper-wasm/php/p144.Fn11870
func Fn11870(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn11871 github.com/mpyw/gophper-wasm/php/p97.Fn11871
func Fn11871(*base.Module,int32,int32,int32,int32)
//go:linkname Fn11872 github.com/mpyw/gophper-wasm/php/p247.Fn11872
func Fn11872(*base.Module,int32)int32
//go:linkname Fn11954 github.com/mpyw/gophper-wasm/php/p245.Fn11954
func Fn11954(*base.Module,int32)
//go:linkname Fn12021 github.com/mpyw/gophper-wasm/php/p82.Fn12021
func Fn12021(*base.Module,int32,int32)int32
//go:linkname Fn12027 github.com/mpyw/gophper-wasm/php/p156.Fn12027
func Fn12027(*base.Module,int32,int32,int32)int32
//go:linkname Fn13207 github.com/mpyw/gophper-wasm/php/p178.Fn13207
func Fn13207(*base.Module,int32)
//go:linkname Fn13251 github.com/mpyw/gophper-wasm/php/p214.Fn13251
func Fn13251(*base.Module,int32,int32,int32)int32
//go:linkname Fn13252 github.com/mpyw/gophper-wasm/php/p241.Fn13252
func Fn13252(*base.Module,int32,int32)int32
//go:linkname Fn13253 github.com/mpyw/gophper-wasm/php/p252.Fn13253
func Fn13253(*base.Module,int32,int32,int32,int32)
//go:linkname Fn13254 github.com/mpyw/gophper-wasm/php/p193.Fn13254
func Fn13254(*base.Module)int32
//go:linkname Fn13284 github.com/mpyw/gophper-wasm/php/p219.Fn13284
func Fn13284(*base.Module,int32,int32,int32)int32
//go:linkname Fn13285 github.com/mpyw/gophper-wasm/php/p242.Fn13285
func Fn13285(*base.Module,int32,int32,int32)int32
//go:linkname Fn13291 github.com/mpyw/gophper-wasm/php/p191.Fn13291
func Fn13291(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn13301 github.com/mpyw/gophper-wasm/php/p166.Fn13301
func Fn13301(*base.Module,int32,int32)int32
//go:linkname Fn13313 github.com/mpyw/gophper-wasm/php/p143.Fn13313
func Fn13313(*base.Module,int32)
//go:linkname Fn13315 github.com/mpyw/gophper-wasm/php/p177.Fn13315
func Fn13315(*base.Module,int32)
//go:linkname Fn13350 github.com/mpyw/gophper-wasm/php/p212.Fn13350
func Fn13350(*base.Module,int32)
//go:linkname Fn13373 github.com/mpyw/gophper-wasm/php/p197.Fn13373
func Fn13373(*base.Module,int32)
//go:linkname Fn13378 github.com/mpyw/gophper-wasm/php/p136.Fn13378
func Fn13378(*base.Module,int32)
//go:linkname Fn13384 github.com/mpyw/gophper-wasm/php/p70.Fn13384
func Fn13384(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn13592 github.com/mpyw/gophper-wasm/php/p267.Fn13592
func Fn13592(*base.Module,int32,int32)int32
//go:linkname Fn13612 github.com/mpyw/gophper-wasm/php/p265.Fn13612
func Fn13612(*base.Module,int32,int32)
//go:linkname Fn13619 github.com/mpyw/gophper-wasm/php/p156.Fn13619
func Fn13619(*base.Module,int32)
//go:linkname Fn13620 github.com/mpyw/gophper-wasm/php/p235.Fn13620
func Fn13620(*base.Module,int32,int32)
//go:linkname Fn13621 github.com/mpyw/gophper-wasm/php/p246.Fn13621
func Fn13621(*base.Module,int32,int32)
//go:linkname Fn13640 github.com/mpyw/gophper-wasm/php/p182.Fn13640
func Fn13640(*base.Module,int32)
//go:linkname Fn13641 github.com/mpyw/gophper-wasm/php/p182.Fn13641
func Fn13641(*base.Module,int32,int32)int64
//go:linkname Fn13646 github.com/mpyw/gophper-wasm/php/p162.Fn13646
func Fn13646(*base.Module,int32)
//go:linkname Fn13649 github.com/mpyw/gophper-wasm/php/p178.Fn13649
func Fn13649(*base.Module,int32)int32
//go:linkname Fn13668 github.com/mpyw/gophper-wasm/php/p246.Fn13668
func Fn13668(*base.Module,int32)int32
//go:linkname Fn13678 github.com/mpyw/gophper-wasm/php/p262.Fn13678
func Fn13678(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn13712 github.com/mpyw/gophper-wasm/php/p214.Fn13712
func Fn13712(*base.Module,int32,int32)int32
//go:linkname Fn13743 github.com/mpyw/gophper-wasm/php/p249.Fn13743
func Fn13743(*base.Module,int32,int32,int32)int32
//go:linkname Fn13772 github.com/mpyw/gophper-wasm/php/p271.Fn13772
func Fn13772(*base.Module,int32)int64
//go:linkname Fn13786 github.com/mpyw/gophper-wasm/php/p241.Fn13786
func Fn13786(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn13802 github.com/mpyw/gophper-wasm/php/p269.Fn13802
func Fn13802(*base.Module,int32)
//go:linkname Fn13803 github.com/mpyw/gophper-wasm/php/p257.Fn13803
func Fn13803(*base.Module,int32)
//go:linkname Fn13852 github.com/mpyw/gophper-wasm/php/p67.Fn13852
func Fn13852(*base.Module,int32,int32,int32)int32
//go:linkname Fn13872 github.com/mpyw/gophper-wasm/php/p269.Fn13872
func Fn13872(*base.Module,int32,int32,int32)
//go:linkname Fn13880 github.com/mpyw/gophper-wasm/php/p261.Fn13880
func Fn13880(*base.Module,int32,int32)
//go:linkname Fn13883 github.com/mpyw/gophper-wasm/php/p259.Fn13883
func Fn13883(*base.Module,int32)int32
//go:linkname Fn13884 github.com/mpyw/gophper-wasm/php/p241.Fn13884
func Fn13884(*base.Module)int32
//go:linkname Fn13886 github.com/mpyw/gophper-wasm/php/p223.Fn13886
func Fn13886(*base.Module,int32)
//go:linkname Fn14030 github.com/mpyw/gophper-wasm/php/p186.Fn14030
func Fn14030(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn14044 github.com/mpyw/gophper-wasm/php/p140.Fn14044
func Fn14044(*base.Module,int32,int32,int32)int32
//go:linkname Fn14059 github.com/mpyw/gophper-wasm/php/p271.Fn14059
func Fn14059(*base.Module,int32)int32
//go:linkname Fn15147 github.com/mpyw/gophper-wasm/php/p200.Fn15147
func Fn15147(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn15578 github.com/mpyw/gophper-wasm/php/p261.Fn15578
func Fn15578(*base.Module,int32)int32
//go:linkname Fn15592 github.com/mpyw/gophper-wasm/php/p236.Fn15592
func Fn15592(*base.Module,int32,int32)int32
//go:linkname Fn15747 github.com/mpyw/gophper-wasm/php/p233.Fn15747
func Fn15747(*base.Module,int32)int32
//go:linkname Fn15753 github.com/mpyw/gophper-wasm/php/p176.Fn15753
func Fn15753(*base.Module,int32,int32,int32,int32,int32,int32)
//go:linkname Fn15757 github.com/mpyw/gophper-wasm/php/p235.Fn15757
func Fn15757(*base.Module,int32)
//go:linkname Fn15771 github.com/mpyw/gophper-wasm/php/p250.Fn15771
func Fn15771(*base.Module,int32)int32
//go:linkname Fn15772 github.com/mpyw/gophper-wasm/php/p230.Fn15772
func Fn15772(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn15773 github.com/mpyw/gophper-wasm/php/p216.Fn15773
func Fn15773(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn15774 github.com/mpyw/gophper-wasm/php/p272.Fn15774
func Fn15774(*base.Module,int32)int32
//go:linkname Fn15775 github.com/mpyw/gophper-wasm/php/p266.Fn15775
func Fn15775(*base.Module,int32,int32,int32)int32
//go:linkname Fn15776 github.com/mpyw/gophper-wasm/php/p268.Fn15776
func Fn15776(*base.Module,int32,int32,int32)int32
//go:linkname Fn15777 github.com/mpyw/gophper-wasm/php/p265.Fn15777
func Fn15777(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn15778 github.com/mpyw/gophper-wasm/php/p265.Fn15778
func Fn15778(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn15891 github.com/mpyw/gophper-wasm/php/p258.Fn15891
func Fn15891(*base.Module,int32,int32,int32)
//go:linkname Fn15894 github.com/mpyw/gophper-wasm/php/p188.Fn15894
func Fn15894(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn16033 github.com/mpyw/gophper-wasm/php/p181.Fn16033
func Fn16033(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn16343 github.com/mpyw/gophper-wasm/php/p261.Fn16343
func Fn16343(*base.Module,int32,int32)int32
//go:linkname Fn16347 github.com/mpyw/gophper-wasm/php/p190.Fn16347
func Fn16347(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn16504 github.com/mpyw/gophper-wasm/php/p191.Fn16504
func Fn16504(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn16899 github.com/mpyw/gophper-wasm/php/p256.Fn16899
func Fn16899(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn16927 github.com/mpyw/gophper-wasm/php/p256.Fn16927
func Fn16927(*base.Module,int32,int32)int32
//go:linkname Fn16945 github.com/mpyw/gophper-wasm/php/p270.Fn16945
func Fn16945(*base.Module,int32)int32
//go:linkname Fn17082 github.com/mpyw/gophper-wasm/php/p104.Fn17082
func Fn17082(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn17083 github.com/mpyw/gophper-wasm/php/p193.Fn17083
func Fn17083(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn17094 github.com/mpyw/gophper-wasm/php/p271.Fn17094
func Fn17094(*base.Module,int32,int32)
//go:linkname Fn17096 github.com/mpyw/gophper-wasm/php/p177.Fn17096
func Fn17096(*base.Module,int32,int32)
//go:linkname Fn17098 github.com/mpyw/gophper-wasm/php/p273.Fn17098
func Fn17098(*base.Module,int32,int32)
//go:linkname Fn17104 github.com/mpyw/gophper-wasm/php/p272.Fn17104
func Fn17104(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn17135 github.com/mpyw/gophper-wasm/php/p234.Fn17135
func Fn17135(*base.Module,int32,int32,int32)int32
//go:linkname Fn17304 github.com/mpyw/gophper-wasm/php/p230.Fn17304
func Fn17304(*base.Module,int32)int32
//go:linkname Fn17926 github.com/mpyw/gophper-wasm/php/p201.Fn17926
func Fn17926(*base.Module,int32,int32)
//go:linkname Fn17928 github.com/mpyw/gophper-wasm/php/p74.Fn17928
func Fn17928(*base.Module)
//go:linkname Fn17929 github.com/mpyw/gophper-wasm/php/p74.Fn17929
func Fn17929(*base.Module,int32,int32,int32)
//go:linkname Fn17930 github.com/mpyw/gophper-wasm/php/p74.Fn17930
func Fn17930(*base.Module,int32,int32,int32,int32)
//go:linkname Fn17948 github.com/mpyw/gophper-wasm/php/p273.Fn17948
func Fn17948(*base.Module,int32)int32
//go:linkname Fn17953 github.com/mpyw/gophper-wasm/php/p230.Fn17953
func Fn17953(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn17984 github.com/mpyw/gophper-wasm/php/p272.Fn17984
func Fn17984(*base.Module)int32
//go:linkname Fn17985 github.com/mpyw/gophper-wasm/php/p268.Fn17985
func Fn17985(*base.Module,int32)
//go:linkname Fn17990 github.com/mpyw/gophper-wasm/php/p268.Fn17990
func Fn17990(*base.Module,int32,int32)int32
//go:linkname Fn17992 github.com/mpyw/gophper-wasm/php/p155.Fn17992
func Fn17992(*base.Module,int32,int32,int32)int32
//go:linkname Fn17994 github.com/mpyw/gophper-wasm/php/p237.Fn17994
func Fn17994(*base.Module,int32,int32,int32)int32
//go:linkname Fn18477 github.com/mpyw/gophper-wasm/php/p273.Fn18477
func Fn18477(*base.Module,int32)int32
//go:linkname Fn18570 github.com/mpyw/gophper-wasm/php/p265.Fn18570
func Fn18570(*base.Module,int32)
//go:linkname Fn18588 github.com/mpyw/gophper-wasm/php/p270.Fn18588
func Fn18588(*base.Module,int32,int32)int32
//go:linkname Fn18596 github.com/mpyw/gophper-wasm/php/p203.Fn18596
func Fn18596(*base.Module,int32,int32)int32
//go:linkname Fn18600 github.com/mpyw/gophper-wasm/php/p259.Fn18600
func Fn18600(*base.Module,int32)int32
//go:linkname Fn18622 github.com/mpyw/gophper-wasm/php/p261.Fn18622
func Fn18622(*base.Module,int32)
//go:linkname Fn18623 github.com/mpyw/gophper-wasm/php/p272.Fn18623
func Fn18623(*base.Module,int32,int32,int32)int32
//go:linkname Fn18636 github.com/mpyw/gophper-wasm/php/p102.Fn18636
func Fn18636(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn18826 github.com/mpyw/gophper-wasm/php/p74.Fn18826
func Fn18826(*base.Module,int32,int32,int32)int32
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
//go:linkname Fn18855 github.com/mpyw/gophper-wasm/php/p270.Fn18855
func Fn18855(*base.Module,int32,int32,int32)int32
//go:linkname Fn18857 github.com/mpyw/gophper-wasm/php/p240.Fn18857
func Fn18857(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn18859 github.com/mpyw/gophper-wasm/php/p252.Fn18859
func Fn18859(*base.Module,int32,int32)int32
//go:linkname Fn18860 github.com/mpyw/gophper-wasm/php/p271.Fn18860
func Fn18860(*base.Module,int32)int32
//go:linkname Fn18870 github.com/mpyw/gophper-wasm/php/p228.Fn18870
func Fn18870(*base.Module,int32,int64,int32)int32
//go:linkname Fn18873 github.com/mpyw/gophper-wasm/php/p235.Fn18873
func Fn18873(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn19057 github.com/mpyw/gophper-wasm/php/p272.Fn19057
func Fn19057(*base.Module,int32)int32
//go:linkname Fn19282 github.com/mpyw/gophper-wasm/php/p243.Fn19282
func Fn19282(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn19435 github.com/mpyw/gophper-wasm/php/p271.Fn19435
func Fn19435(*base.Module)int32
//go:linkname Fn19448 github.com/mpyw/gophper-wasm/php/p74.Fn19448
func Fn19448(*base.Module,int32,int32)int32
//go:linkname Fn22852 github.com/mpyw/gophper-wasm/php/p261.Fn22852
func Fn22852(*base.Module,int32,int32)
//go:linkname Fn22853 github.com/mpyw/gophper-wasm/php/p61.Fn22853
func Fn22853(*base.Module,int32,int32)
//go:linkname Fn22859 github.com/mpyw/gophper-wasm/php/p226.Fn22859
func Fn22859(*base.Module,int64)int32
//go:linkname Fn22872 github.com/mpyw/gophper-wasm/php/p25.Fn22872
func Fn22872(*base.Module,int32,int64)int32
//go:linkname Fn22913 github.com/mpyw/gophper-wasm/php/p25.Fn22913
func Fn22913(*base.Module,int32,int32,int32)
//go:linkname Fn23061 github.com/mpyw/gophper-wasm/php/p61.Fn23061
func Fn23061(*base.Module,int32,int32)
//go:linkname Fn23291 github.com/mpyw/gophper-wasm/php/p61.Fn23291
func Fn23291(*base.Module,int32,int32)
//go:linkname Fn23322 github.com/mpyw/gophper-wasm/php/p61.Fn23322
func Fn23322(*base.Module,int32,int32,int32)
//go:linkname Fn23421 github.com/mpyw/gophper-wasm/php/p236.Fn23421
func Fn23421(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn23434 github.com/mpyw/gophper-wasm/php/p180.Fn23434
func Fn23434(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn23443 github.com/mpyw/gophper-wasm/php/p267.Fn23443
func Fn23443(*base.Module,int32,int32)int32
//go:linkname Fn23456 github.com/mpyw/gophper-wasm/php/p247.Fn23456
func Fn23456(*base.Module,int32,int32,int32)int32
//go:linkname Fn23499 github.com/mpyw/gophper-wasm/php/p81.Fn23499
func Fn23499(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn23509 github.com/mpyw/gophper-wasm/php/p250.Fn23509
func Fn23509(*base.Module,int32,int32,int32)int32
//go:linkname Fn23513 github.com/mpyw/gophper-wasm/php/p81.Fn23513
func Fn23513(*base.Module,int32,int32,int32)int32
//go:linkname Fn23514 github.com/mpyw/gophper-wasm/php/p81.Fn23514
func Fn23514(*base.Module,int32,int32,int32)int32
//go:linkname Fn23621 github.com/mpyw/gophper-wasm/php/p149.Fn23621
func Fn23621(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn26978 github.com/mpyw/gophper-wasm/php/p88.Fn26978
func Fn26978(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn27028 github.com/mpyw/gophper-wasm/php/p264.Fn27028
func Fn27028(*base.Module,int32,int32,int32)int32
//go:linkname Fn27029 github.com/mpyw/gophper-wasm/php/p264.Fn27029
func Fn27029(*base.Module,int32,int32,int32)int32
//go:linkname Fn27444 github.com/mpyw/gophper-wasm/php/p230.Fn27444
func Fn27444(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn27445 github.com/mpyw/gophper-wasm/php/p200.Fn27445
func Fn27445(*base.Module,int32,int32)int32
//go:linkname Fn27462 github.com/mpyw/gophper-wasm/php/p155.Fn27462
func Fn27462(*base.Module,int32,int32,int32,int32)
//go:linkname Fn27585 github.com/mpyw/gophper-wasm/php/p177.Fn27585
func Fn27585(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn29337 github.com/mpyw/gophper-wasm/php/p269.Fn29337
func Fn29337(*base.Module,int32,int32)
//go:linkname Fn29348 github.com/mpyw/gophper-wasm/php/p134.Fn29348
func Fn29348(*base.Module,int32,int32,int32,int32,int32,int32)
//go:linkname Fn29418 github.com/mpyw/gophper-wasm/php/p258.Fn29418
func Fn29418(*base.Module,int32,int32)
//go:linkname Fn29486 github.com/mpyw/gophper-wasm/php/p211.Fn29486
func Fn29486(*base.Module,int32,int32,int32,float64,int32)int32
//go:linkname Fn29492 github.com/mpyw/gophper-wasm/php/p124.Fn29492
func Fn29492(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn29497 github.com/mpyw/gophper-wasm/php/p196.Fn29497
func Fn29497(*base.Module,int32,int32,int32,int32,int32,int32)
//go:linkname Fn29498 github.com/mpyw/gophper-wasm/php/p198.Fn29498
func Fn29498(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn29508 github.com/mpyw/gophper-wasm/php/p268.Fn29508
func Fn29508(*base.Module,float64,int32,int32,int32)int32
//go:linkname Fn29519 github.com/mpyw/gophper-wasm/php/p265.Fn29519
func Fn29519(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn29522 github.com/mpyw/gophper-wasm/php/p232.Fn29522
func Fn29522(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn30730 github.com/mpyw/gophper-wasm/php/p270.Fn30730
func Fn30730(*base.Module,int32,int32)
//go:linkname Fn30786 github.com/mpyw/gophper-wasm/php/p248.Fn30786
func Fn30786(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn30787 github.com/mpyw/gophper-wasm/php/p215.Fn30787
func Fn30787(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn30802 github.com/mpyw/gophper-wasm/php/p251.Fn30802
func Fn30802(*base.Module,int32,int32)int32
//go:linkname Fn30803 github.com/mpyw/gophper-wasm/php/p265.Fn30803
func Fn30803(*base.Module,int32,int32)int32
//go:linkname Fn30804 github.com/mpyw/gophper-wasm/php/p262.Fn30804
func Fn30804(*base.Module,int32,int32)int32
//go:linkname Fn30819 github.com/mpyw/gophper-wasm/php/p229.Fn30819
func Fn30819(*base.Module,int32,int32)int32
//go:linkname Fn30821 github.com/mpyw/gophper-wasm/php/p265.Fn30821
func Fn30821(*base.Module,int32)
//go:linkname Fn30829 github.com/mpyw/gophper-wasm/php/p253.Fn30829
func Fn30829(*base.Module,int32,int32)int32
//go:linkname Fn30831 github.com/mpyw/gophper-wasm/php/p190.Fn30831
func Fn30831(*base.Module,int32,int32,int32)int32
//go:linkname Fn31123 github.com/mpyw/gophper-wasm/php/p248.Fn31123
func Fn31123(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn34265 github.com/mpyw/gophper-wasm/php/p258.Fn34265
func Fn34265(*base.Module,int32,int32)
//go:linkname Fn34280 github.com/mpyw/gophper-wasm/php/p266.Fn34280
func Fn34280(*base.Module,int32)
//go:linkname Fn34392 github.com/mpyw/gophper-wasm/php/p6.Fn34392
func Fn34392(*base.Module)int32
//go:linkname Fn34443 github.com/mpyw/gophper-wasm/php/p6.Fn34443
func Fn34443(*base.Module,int32,int32,int32)
//go:linkname Fn34447 github.com/mpyw/gophper-wasm/php/p226.Fn34447
func Fn34447(*base.Module,int32,int32,int32,int32)
//go:linkname Fn35305 github.com/mpyw/gophper-wasm/php/p261.Fn35305
func Fn35305(*base.Module,int32,int32,int32)
//go:linkname Fn35513 github.com/mpyw/gophper-wasm/php/p228.Fn35513
func Fn35513(*base.Module,int32,int32,int32,int32)
//go:linkname Fn35518 github.com/mpyw/gophper-wasm/php/p152.Fn35518
func Fn35518(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn35521 github.com/mpyw/gophper-wasm/php/p267.Fn35521
func Fn35521(*base.Module,int32)int32
//go:linkname Fn35525 github.com/mpyw/gophper-wasm/php/p267.Fn35525
func Fn35525(*base.Module,int32,int32)int32
//go:linkname Fn35558 github.com/mpyw/gophper-wasm/php/p264.Fn35558
func Fn35558(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn35766 github.com/mpyw/gophper-wasm/php/p271.Fn35766
func Fn35766(*base.Module,int32)int32
//go:linkname Fn35777 github.com/mpyw/gophper-wasm/php/p268.Fn35777
func Fn35777(*base.Module,int32,int32,int32)int32
//go:linkname Fn35853 github.com/mpyw/gophper-wasm/php/p141.Fn35853
func Fn35853(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn35854 github.com/mpyw/gophper-wasm/php/p148.Fn35854
func Fn35854(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn35867 github.com/mpyw/gophper-wasm/php/p222.Fn35867
func Fn35867(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn36124 github.com/mpyw/gophper-wasm/php/p265.Fn36124
func Fn36124(*base.Module,int32,int32)
//go:linkname Fn36128 github.com/mpyw/gophper-wasm/php/p241.Fn36128
func Fn36128(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn36221 github.com/mpyw/gophper-wasm/php/p252.Fn36221
func Fn36221(*base.Module,int32)
//go:linkname Fn36232 github.com/mpyw/gophper-wasm/php/p106.Fn36232
func Fn36232(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn36266 github.com/mpyw/gophper-wasm/php/p180.Fn36266
func Fn36266(*base.Module,int32,int32,int32)
//go:linkname Fn37789 github.com/mpyw/gophper-wasm/php/p267.Fn37789
func Fn37789(*base.Module,int32)int32
//go:linkname Fn37870 github.com/mpyw/gophper-wasm/php/p272.Fn37870
func Fn37870(*base.Module,int32)float64
//go:linkname Fn37871 github.com/mpyw/gophper-wasm/php/p272.Fn37871
func Fn37871(*base.Module,int32)float64
//go:linkname Fn37880 github.com/mpyw/gophper-wasm/php/p196.Fn37880
func Fn37880(*base.Module,float64)float64
//go:linkname Fn37980 github.com/mpyw/gophper-wasm/php/p263.Fn37980
func Fn37980(*base.Module,int32,int32,int32)int32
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
