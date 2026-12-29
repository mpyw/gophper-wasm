//go:build !arm64 && !amd64

package p98
import(base"github.com/mpyw/gophper-wasm/php/base"
_"unsafe"
)
//go:linkname Fn1381 github.com/mpyw/gophper-wasm/php/p256.Fn1381
func Fn1381(*base.Module,int32,int32)int32
//go:linkname Fn1586 github.com/mpyw/gophper-wasm/php/p264.Fn1586
func Fn1586(*base.Module,int32,int32)
//go:linkname Fn1588 github.com/mpyw/gophper-wasm/php/p245.Fn1588
func Fn1588(*base.Module,int32)
//go:linkname Fn2249 github.com/mpyw/gophper-wasm/php/p237.Fn2249
func Fn2249(*base.Module,int32,int32,int32)
//go:linkname Fn2261 github.com/mpyw/gophper-wasm/php/p170.Fn2261
func Fn2261(*base.Module,int32,int64)
//go:linkname Fn2282 github.com/mpyw/gophper-wasm/php/p245.Fn2282
func Fn2282(*base.Module,int32,int32,int32)
//go:linkname Fn2283 github.com/mpyw/gophper-wasm/php/p242.Fn2283
func Fn2283(*base.Module,int32,int32,int32)
//go:linkname Fn2295 github.com/mpyw/gophper-wasm/php/p262.Fn2295
func Fn2295(*base.Module,int32,int32,int32)int32
//go:linkname Fn4414 github.com/mpyw/gophper-wasm/php/p226.Fn4414
func Fn4414(*base.Module,int32,int32)int32
//go:linkname Fn4749 github.com/mpyw/gophper-wasm/php/p205.Fn4749
func Fn4749(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn4750 github.com/mpyw/gophper-wasm/php/p271.Fn4750
func Fn4750(*base.Module,int32)
//go:linkname Fn4751 github.com/mpyw/gophper-wasm/php/p263.Fn4751
func Fn4751(*base.Module,int32,int32)
//go:linkname Fn4900 github.com/mpyw/gophper-wasm/php/p253.Fn4900
func Fn4900(*base.Module,int32,int32,int32)int32
//go:linkname Fn4901 github.com/mpyw/gophper-wasm/php/p222.Fn4901
func Fn4901(*base.Module,int32,int64,int32)int32
//go:linkname Fn4902 github.com/mpyw/gophper-wasm/php/p253.Fn4902
func Fn4902(*base.Module,int32,int32,int32)int32
//go:linkname Fn4903 github.com/mpyw/gophper-wasm/php/p253.Fn4903
func Fn4903(*base.Module,int32,int64,int32)int32
//go:linkname Fn4904 github.com/mpyw/gophper-wasm/php/p253.Fn4904
func Fn4904(*base.Module,int32,float32,int32)int32
//go:linkname Fn4905 github.com/mpyw/gophper-wasm/php/p253.Fn4905
func Fn4905(*base.Module,int32,float64,int32)int32
//go:linkname Fn4906 github.com/mpyw/gophper-wasm/php/p254.Fn4906
func Fn4906(*base.Module,int32,int32)int32
//go:linkname Fn4907 github.com/mpyw/gophper-wasm/php/p254.Fn4907
func Fn4907(*base.Module,int32,int32)int32
//go:linkname Fn4908 github.com/mpyw/gophper-wasm/php/p254.Fn4908
func Fn4908(*base.Module,int32,int32)int32
//go:linkname Fn4909 github.com/mpyw/gophper-wasm/php/p233.Fn4909
func Fn4909(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn4910 github.com/mpyw/gophper-wasm/php/p248.Fn4910
func Fn4910(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn4911 github.com/mpyw/gophper-wasm/php/p244.Fn4911
func Fn4911(*base.Module,int32,int32,int32)int32
//go:linkname Fn4912 github.com/mpyw/gophper-wasm/php/p231.Fn4912
func Fn4912(*base.Module,int32,int32,int32)int32
//go:linkname Fn4914 github.com/mpyw/gophper-wasm/php/p236.Fn4914
func Fn4914(*base.Module,int32,int32,int32)int32
//go:linkname Fn4915 github.com/mpyw/gophper-wasm/php/p73.Fn4915
func Fn4915(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn7365 github.com/mpyw/gophper-wasm/php/p263.Fn7365
func Fn7365(*base.Module,int32)
//go:linkname Fn7367 github.com/mpyw/gophper-wasm/php/p257.Fn7367
func Fn7367(*base.Module,int32,int32)
//go:linkname Fn9780 github.com/mpyw/gophper-wasm/php/p212.Fn9780
func Fn9780(*base.Module,int32,int32)
//go:linkname Fn10417 github.com/mpyw/gophper-wasm/php/p54.Fn10417
func Fn10417(*base.Module,int32)int32
//go:linkname Fn10420 github.com/mpyw/gophper-wasm/php/p191.Fn10420
func Fn10420(*base.Module,int32,int32,int32)int32
//go:linkname Fn10898 github.com/mpyw/gophper-wasm/php/p70.Fn10898
func Fn10898(*base.Module,int32,int32,int32,int32)
//go:linkname Fn10976 github.com/mpyw/gophper-wasm/php/p268.Fn10976
func Fn10976(*base.Module,int32,int32)
//go:linkname Fn11042 github.com/mpyw/gophper-wasm/php/p183.Fn11042
func Fn11042(*base.Module,int32,int32)
//go:linkname Fn11069 github.com/mpyw/gophper-wasm/php/p221.Fn11069
func Fn11069(*base.Module)
//go:linkname Fn11072 github.com/mpyw/gophper-wasm/php/p268.Fn11072
func Fn11072(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11088 github.com/mpyw/gophper-wasm/php/p270.Fn11088
func Fn11088(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11415 github.com/mpyw/gophper-wasm/php/p226.Fn11415
func Fn11415(*base.Module,int32)
//go:linkname Fn11437 github.com/mpyw/gophper-wasm/php/p249.Fn11437
func Fn11437(*base.Module)int32
//go:linkname Fn11438 github.com/mpyw/gophper-wasm/php/p249.Fn11438
func Fn11438(*base.Module)int32
//go:linkname Fn11439 github.com/mpyw/gophper-wasm/php/p249.Fn11439
func Fn11439(*base.Module)int32
//go:linkname Fn11454 github.com/mpyw/gophper-wasm/php/p259.Fn11454
func Fn11454(*base.Module,int32)int32
//go:linkname Fn11462 github.com/mpyw/gophper-wasm/php/p29.Fn11462
func Fn11462(*base.Module,int32)int32
//go:linkname Fn11465 github.com/mpyw/gophper-wasm/php/p23.Fn11465
func Fn11465(*base.Module,int32,int32,int32)int32
//go:linkname Fn11467 github.com/mpyw/gophper-wasm/php/p247.Fn11467
func Fn11467(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11470 github.com/mpyw/gophper-wasm/php/p261.Fn11470
func Fn11470(*base.Module,int32,int32)int32
//go:linkname Fn11472 github.com/mpyw/gophper-wasm/php/p106.Fn11472
func Fn11472(*base.Module,int32,int32)int32
//go:linkname Fn11476 github.com/mpyw/gophper-wasm/php/p259.Fn11476
func Fn11476(*base.Module,int32,int32,int32)int32
//go:linkname Fn11479 github.com/mpyw/gophper-wasm/php/p258.Fn11479
func Fn11479(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11502 github.com/mpyw/gophper-wasm/php/p250.Fn11502
func Fn11502(*base.Module,int32,int32)
//go:linkname Fn11503 github.com/mpyw/gophper-wasm/php/p223.Fn11503
func Fn11503(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn11510 github.com/mpyw/gophper-wasm/php/p266.Fn11510
func Fn11510(*base.Module,int32,int32,int32)
//go:linkname Fn11511 github.com/mpyw/gophper-wasm/php/p266.Fn11511
func Fn11511(*base.Module,int32,int32,int32)
//go:linkname Fn11516 github.com/mpyw/gophper-wasm/php/p272.Fn11516
func Fn11516(*base.Module,int32)
//go:linkname Fn11520 github.com/mpyw/gophper-wasm/php/p269.Fn11520
func Fn11520(*base.Module,int32,int32)int32
//go:linkname Fn11523 github.com/mpyw/gophper-wasm/php/p263.Fn11523
func Fn11523(*base.Module,int32,int32)int32
//go:linkname Fn11526 github.com/mpyw/gophper-wasm/php/p269.Fn11526
func Fn11526(*base.Module,int32,int32,int32)int32
//go:linkname Fn11538 github.com/mpyw/gophper-wasm/php/p270.Fn11538
func Fn11538(*base.Module,int32,int32,int32)int32
//go:linkname Fn11557 github.com/mpyw/gophper-wasm/php/p261.Fn11557
func Fn11557(*base.Module,int32,int32,int32,int32)
//go:linkname Fn11562 github.com/mpyw/gophper-wasm/php/p269.Fn11562
func Fn11562(*base.Module,int32,int64,int32)
//go:linkname Fn11573 github.com/mpyw/gophper-wasm/php/p205.Fn11573
func Fn11573(*base.Module,int32,int32,int32)int32
//go:linkname Fn12031 github.com/mpyw/gophper-wasm/php/p144.Fn12031
func Fn12031(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn12033 github.com/mpyw/gophper-wasm/php/p270.Fn12033
func Fn12033(*base.Module,int64)
//go:linkname Fn13207 github.com/mpyw/gophper-wasm/php/p178.Fn13207
func Fn13207(*base.Module,int32)
//go:linkname Fn13253 github.com/mpyw/gophper-wasm/php/p252.Fn13253
func Fn13253(*base.Module,int32,int32,int32,int32)
//go:linkname Fn13254 github.com/mpyw/gophper-wasm/php/p193.Fn13254
func Fn13254(*base.Module)int32
//go:linkname Fn13269 github.com/mpyw/gophper-wasm/php/p216.Fn13269
func Fn13269(*base.Module,int32)
//go:linkname Fn13279 github.com/mpyw/gophper-wasm/php/p55.Fn13279
func Fn13279(*base.Module,int32)int32
//go:linkname Fn13286 github.com/mpyw/gophper-wasm/php/p206.Fn13286
func Fn13286(*base.Module,int32,int32,int32)int32
//go:linkname Fn13301 github.com/mpyw/gophper-wasm/php/p166.Fn13301
func Fn13301(*base.Module,int32,int32)int32
//go:linkname Fn13303 github.com/mpyw/gophper-wasm/php/p163.Fn13303
func Fn13303(*base.Module,int32,int64,int32)int32
//go:linkname Fn13313 github.com/mpyw/gophper-wasm/php/p143.Fn13313
func Fn13313(*base.Module,int32)
//go:linkname Fn13315 github.com/mpyw/gophper-wasm/php/p177.Fn13315
func Fn13315(*base.Module,int32)
//go:linkname Fn13324 github.com/mpyw/gophper-wasm/php/p139.Fn13324
func Fn13324(*base.Module,int32,int32,int32,int32)
//go:linkname Fn13409 github.com/mpyw/gophper-wasm/php/p202.Fn13409
func Fn13409(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn13509 github.com/mpyw/gophper-wasm/php/p271.Fn13509
func Fn13509(*base.Module)
//go:linkname Fn13515 github.com/mpyw/gophper-wasm/php/p271.Fn13515
func Fn13515(*base.Module,int32,int32,int32,int32)
//go:linkname Fn13521 github.com/mpyw/gophper-wasm/php/p271.Fn13521
func Fn13521(*base.Module,int32,int32)
//go:linkname Fn13641 github.com/mpyw/gophper-wasm/php/p182.Fn13641
func Fn13641(*base.Module,int32,int32)int64
//go:linkname Fn13647 github.com/mpyw/gophper-wasm/php/p235.Fn13647
func Fn13647(*base.Module,int64)int32
//go:linkname Fn13655 github.com/mpyw/gophper-wasm/php/p178.Fn13655
func Fn13655(*base.Module,int32)int32
//go:linkname Fn13668 github.com/mpyw/gophper-wasm/php/p246.Fn13668
func Fn13668(*base.Module,int32)int32
//go:linkname Fn13743 github.com/mpyw/gophper-wasm/php/p249.Fn13743
func Fn13743(*base.Module,int32,int32,int32)int32
//go:linkname Fn13751 github.com/mpyw/gophper-wasm/php/p136.Fn13751
func Fn13751(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn13772 github.com/mpyw/gophper-wasm/php/p271.Fn13772
func Fn13772(*base.Module,int32)int64
//go:linkname Fn13803 github.com/mpyw/gophper-wasm/php/p257.Fn13803
func Fn13803(*base.Module,int32)
//go:linkname Fn13870 github.com/mpyw/gophper-wasm/php/p268.Fn13870
func Fn13870(*base.Module,int32,int32,int32)
//go:linkname Fn13876 github.com/mpyw/gophper-wasm/php/p249.Fn13876
func Fn13876(*base.Module,int32,int32,int32)
//go:linkname Fn13880 github.com/mpyw/gophper-wasm/php/p261.Fn13880
func Fn13880(*base.Module,int32,int32)
//go:linkname Fn14365 github.com/mpyw/gophper-wasm/php/p271.Fn14365
func Fn14365(*base.Module,int32,int32)
//go:linkname Fn14874 github.com/mpyw/gophper-wasm/php/p113.Fn14874
func Fn14874(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn14875 github.com/mpyw/gophper-wasm/php/p105.Fn14875
func Fn14875(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn14876 github.com/mpyw/gophper-wasm/php/p117.Fn14876
func Fn14876(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn14877 github.com/mpyw/gophper-wasm/php/p112.Fn14877
func Fn14877(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn14878 github.com/mpyw/gophper-wasm/php/p104.Fn14878
func Fn14878(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn14879 github.com/mpyw/gophper-wasm/php/p116.Fn14879
func Fn14879(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn14880 github.com/mpyw/gophper-wasm/php/p112.Fn14880
func Fn14880(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn14881 github.com/mpyw/gophper-wasm/php/p104.Fn14881
func Fn14881(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn14882 github.com/mpyw/gophper-wasm/php/p116.Fn14882
func Fn14882(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn14884 github.com/mpyw/gophper-wasm/php/p114.Fn14884
func Fn14884(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn14885 github.com/mpyw/gophper-wasm/php/p109.Fn14885
func Fn14885(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn14886 github.com/mpyw/gophper-wasm/php/p116.Fn14886
func Fn14886(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn14887 github.com/mpyw/gophper-wasm/php/p113.Fn14887
func Fn14887(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn14888 github.com/mpyw/gophper-wasm/php/p108.Fn14888
func Fn14888(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn14889 github.com/mpyw/gophper-wasm/php/p115.Fn14889
func Fn14889(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn14890 github.com/mpyw/gophper-wasm/php/p113.Fn14890
func Fn14890(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn14891 github.com/mpyw/gophper-wasm/php/p108.Fn14891
func Fn14891(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn14892 github.com/mpyw/gophper-wasm/php/p115.Fn14892
func Fn14892(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn15095 github.com/mpyw/gophper-wasm/php/p252.Fn15095
func Fn15095(*base.Module)int32
//go:linkname Fn15097 github.com/mpyw/gophper-wasm/php/p255.Fn15097
func Fn15097(*base.Module,int32)
//go:linkname Fn15113 github.com/mpyw/gophper-wasm/php/p273.Fn15113
func Fn15113(*base.Module,int32)
//go:linkname Fn15147 github.com/mpyw/gophper-wasm/php/p200.Fn15147
func Fn15147(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn15151 github.com/mpyw/gophper-wasm/php/p185.Fn15151
func Fn15151(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn15152 github.com/mpyw/gophper-wasm/php/p268.Fn15152
func Fn15152(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn15165 github.com/mpyw/gophper-wasm/php/p239.Fn15165
func Fn15165(*base.Module,int32,int32)
//go:linkname Fn15249 github.com/mpyw/gophper-wasm/php/p16.Fn15249
func Fn15249(*base.Module,int32)int32
//go:linkname Fn15371 github.com/mpyw/gophper-wasm/php/p126.Fn15371
func Fn15371(*base.Module,int32,int32,int32)int32
//go:linkname Fn15417 github.com/mpyw/gophper-wasm/php/p187.Fn15417
func Fn15417(*base.Module,int32,int32)int32
//go:linkname Fn15506 github.com/mpyw/gophper-wasm/php/p273.Fn15506
func Fn15506(*base.Module,int32)
//go:linkname Fn15509 github.com/mpyw/gophper-wasm/php/p270.Fn15509
func Fn15509(*base.Module,int32,int32)
//go:linkname Fn15513 github.com/mpyw/gophper-wasm/php/p273.Fn15513
func Fn15513(*base.Module,int32)
//go:linkname Fn15578 github.com/mpyw/gophper-wasm/php/p261.Fn15578
func Fn15578(*base.Module,int32)int32
//go:linkname Fn15592 github.com/mpyw/gophper-wasm/php/p236.Fn15592
func Fn15592(*base.Module,int32,int32)int32
//go:linkname Fn15595 github.com/mpyw/gophper-wasm/php/p228.Fn15595
func Fn15595(*base.Module,int32,int32)int32
//go:linkname Fn15880 github.com/mpyw/gophper-wasm/php/p191.Fn15880
func Fn15880(*base.Module,int32)
//go:linkname Fn15884 github.com/mpyw/gophper-wasm/php/p253.Fn15884
func Fn15884(*base.Module,int32)int32
//go:linkname Fn15885 github.com/mpyw/gophper-wasm/php/p147.Fn15885
func Fn15885(*base.Module,int32)
//go:linkname Fn15886 github.com/mpyw/gophper-wasm/php/p147.Fn15886
func Fn15886(*base.Module,int32)
//go:linkname Fn15891 github.com/mpyw/gophper-wasm/php/p258.Fn15891
func Fn15891(*base.Module,int32,int32,int32)
//go:linkname Fn15894 github.com/mpyw/gophper-wasm/php/p188.Fn15894
func Fn15894(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn15903 github.com/mpyw/gophper-wasm/php/p164.Fn15903
func Fn15903(*base.Module,int32,int32,int32)
//go:linkname Fn15904 github.com/mpyw/gophper-wasm/php/p196.Fn15904
func Fn15904(*base.Module,int32)int32
//go:linkname Fn15952 github.com/mpyw/gophper-wasm/php/p254.Fn15952
func Fn15952(*base.Module,int32)int32
//go:linkname Fn15955 github.com/mpyw/gophper-wasm/php/p199.Fn15955
func Fn15955(*base.Module,int32)int32
//go:linkname Fn15956 github.com/mpyw/gophper-wasm/php/p188.Fn15956
func Fn15956(*base.Module,int32)int32
//go:linkname Fn15957 github.com/mpyw/gophper-wasm/php/p238.Fn15957
func Fn15957(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn15958 github.com/mpyw/gophper-wasm/php/p53.Fn15958
func Fn15958(*base.Module,int32)int32
//go:linkname Fn15959 github.com/mpyw/gophper-wasm/php/p169.Fn15959
func Fn15959(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn15960 github.com/mpyw/gophper-wasm/php/p66.Fn15960
func Fn15960(*base.Module,int32)int32
//go:linkname Fn15961 github.com/mpyw/gophper-wasm/php/p145.Fn15961
func Fn15961(*base.Module,int32)
//go:linkname Fn16565 github.com/mpyw/gophper-wasm/php/p230.Fn16565
func Fn16565(*base.Module,int32,int32)int32
//go:linkname Fn16665 github.com/mpyw/gophper-wasm/php/p240.Fn16665
func Fn16665(*base.Module,int32,int32,int32)int32
//go:linkname Fn16666 github.com/mpyw/gophper-wasm/php/p242.Fn16666
func Fn16666(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn16674 github.com/mpyw/gophper-wasm/php/p239.Fn16674
func Fn16674(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn16896 github.com/mpyw/gophper-wasm/php/p266.Fn16896
func Fn16896(*base.Module,int32,int32)
//go:linkname Fn16899 github.com/mpyw/gophper-wasm/php/p256.Fn16899
func Fn16899(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn17928 github.com/mpyw/gophper-wasm/php/p74.Fn17928
func Fn17928(*base.Module)
//go:linkname Fn17929 github.com/mpyw/gophper-wasm/php/p74.Fn17929
func Fn17929(*base.Module,int32,int32,int32)
//go:linkname Fn22852 github.com/mpyw/gophper-wasm/php/p261.Fn22852
func Fn22852(*base.Module,int32,int32)
//go:linkname Fn23044 github.com/mpyw/gophper-wasm/php/p256.Fn23044
func Fn23044(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn23046 github.com/mpyw/gophper-wasm/php/p222.Fn23046
func Fn23046(*base.Module,int32,int32,int32,int32)
//go:linkname Fn23055 github.com/mpyw/gophper-wasm/php/p263.Fn23055
func Fn23055(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn23081 github.com/mpyw/gophper-wasm/php/p174.Fn23081
func Fn23081(*base.Module,int32,int32)int32
//go:linkname Fn23550 github.com/mpyw/gophper-wasm/php/p188.Fn23550
func Fn23550(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn23568 github.com/mpyw/gophper-wasm/php/p217.Fn23568
func Fn23568(*base.Module,int32,int32,int32)int32
//go:linkname Fn29215 github.com/mpyw/gophper-wasm/php/p219.Fn29215
func Fn29215(*base.Module,int32,int32,int32)int32
//go:linkname Fn29534 github.com/mpyw/gophper-wasm/php/p262.Fn29534
func Fn29534(*base.Module,int32,float64)float64
//go:linkname Fn29536 github.com/mpyw/gophper-wasm/php/p268.Fn29536
func Fn29536(*base.Module,int32,int32,int32,int32)
//go:linkname Fn29554 github.com/mpyw/gophper-wasm/php/p240.Fn29554
func Fn29554(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn29725 github.com/mpyw/gophper-wasm/php/p129.Fn29725
func Fn29725(*base.Module,int32,int32,int32,int32,int32,int32)
//go:linkname Fn29732 github.com/mpyw/gophper-wasm/php/p196.Fn29732
func Fn29732(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn29735 github.com/mpyw/gophper-wasm/php/p101.Fn29735
func Fn29735(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int64,int64,int32,int32,int32)
//go:linkname Fn29736 github.com/mpyw/gophper-wasm/php/p162.Fn29736
func Fn29736(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int64,int32)
//go:linkname Fn29739 github.com/mpyw/gophper-wasm/php/p272.Fn29739
func Fn29739(*base.Module,int32)int32
//go:linkname Fn32402 github.com/mpyw/gophper-wasm/php/p172.Fn32402
func Fn32402(*base.Module,int32)
//go:linkname Fn32430 github.com/mpyw/gophper-wasm/php/p186.Fn32430
func Fn32430(*base.Module,int32)
//go:linkname Fn32433 github.com/mpyw/gophper-wasm/php/p258.Fn32433
func Fn32433(*base.Module,int32,int32)
//go:linkname Fn33742 github.com/mpyw/gophper-wasm/php/p272.Fn33742
func Fn33742(*base.Module,int32)
//go:linkname Fn34278 github.com/mpyw/gophper-wasm/php/p208.Fn34278
func Fn34278(*base.Module,int32)int32
//go:linkname Fn34280 github.com/mpyw/gophper-wasm/php/p266.Fn34280
func Fn34280(*base.Module,int32)
//go:linkname Fn34397 github.com/mpyw/gophper-wasm/php/p272.Fn34397
func Fn34397(*base.Module,int32)int32
//go:linkname Fn34404 github.com/mpyw/gophper-wasm/php/p263.Fn34404
func Fn34404(*base.Module,int32,int32)
//go:linkname Fn34415 github.com/mpyw/gophper-wasm/php/p272.Fn34415
func Fn34415(*base.Module)int32
//go:linkname Fn35521 github.com/mpyw/gophper-wasm/php/p267.Fn35521
func Fn35521(*base.Module,int32)int32
//go:linkname Fn36881 github.com/mpyw/gophper-wasm/php/p97.Fn36881
func Fn36881(*base.Module,int32,int32,int32)
//go:linkname Fn36882 github.com/mpyw/gophper-wasm/php/p141.Fn36882
func Fn36882(*base.Module,int32,int32)
//go:linkname Fn36884 github.com/mpyw/gophper-wasm/php/p139.Fn36884
func Fn36884(*base.Module,int32,int32,int64,int64,int32)
//go:linkname Fn36886 github.com/mpyw/gophper-wasm/php/p161.Fn36886
func Fn36886(*base.Module,int32,int32,int32)
//go:linkname Fn37745 github.com/mpyw/gophper-wasm/php/p272.Fn37745
func Fn37745(*base.Module,int32,int64,int32)int32
//go:linkname Fn37753 github.com/mpyw/gophper-wasm/php/p26.Fn37753
func Fn37753(*base.Module,int32)
//go:linkname Fn37763 github.com/mpyw/gophper-wasm/php/p272.Fn37763
func Fn37763(*base.Module)
//go:linkname Fn37793 github.com/mpyw/gophper-wasm/php/p272.Fn37793
func Fn37793(*base.Module,int32)
//go:linkname Fn37810 github.com/mpyw/gophper-wasm/php/p255.Fn37810
func Fn37810(*base.Module,int32,int32)int32
//go:linkname Fn37813 github.com/mpyw/gophper-wasm/php/p202.Fn37813
func Fn37813(*base.Module,int64,int32)int32
//go:linkname Fn37816 github.com/mpyw/gophper-wasm/php/p269.Fn37816
func Fn37816(*base.Module,int32,int32,int32,int32)
//go:linkname Fn37822 github.com/mpyw/gophper-wasm/php/p270.Fn37822
func Fn37822(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn37884 github.com/mpyw/gophper-wasm/php/p192.Fn37884
func Fn37884(*base.Module,float64)float64
//go:linkname Fn37939 github.com/mpyw/gophper-wasm/php/p187.Fn37939
func Fn37939(*base.Module,int32,int32,int32)int32
//go:linkname Fn37942 github.com/mpyw/gophper-wasm/php/p268.Fn37942
func Fn37942(*base.Module,int32,int32)int32
//go:linkname Fn37943 github.com/mpyw/gophper-wasm/php/p232.Fn37943
func Fn37943(*base.Module,int32,int32)int32
//go:linkname Fn37983 github.com/mpyw/gophper-wasm/php/p267.Fn37983
func Fn37983(*base.Module,int32,int32,int32)int32
//go:linkname Fn37989 github.com/mpyw/gophper-wasm/php/p225.Fn37989
func Fn37989(*base.Module,int32,int32)int32
//go:linkname Fn37990 github.com/mpyw/gophper-wasm/php/p265.Fn37990
func Fn37990(*base.Module,int32,int32)int32
//go:linkname Fn37997 github.com/mpyw/gophper-wasm/php/p172.Fn37997
func Fn37997(*base.Module,int32)int32
//go:linkname Fn38000 github.com/mpyw/gophper-wasm/php/p96.Fn38000
func Fn38000(*base.Module,int32,int32,int32)int32
//go:linkname Fn38023 github.com/mpyw/gophper-wasm/php/p130.Fn38023
func Fn38023(*base.Module,int32)
