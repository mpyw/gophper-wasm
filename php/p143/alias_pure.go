//go:build !arm64 && !amd64

package p143
import(base"github.com/mpyw/gophper-wasm/php/base"
_"unsafe"
)
//go:linkname Fn1031 github.com/mpyw/gophper-wasm/php/p191.Fn1031
func Fn1031(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn1042 github.com/mpyw/gophper-wasm/php/p233.Fn1042
func Fn1042(*base.Module,int64)int32
//go:linkname Fn1045 github.com/mpyw/gophper-wasm/php/p270.Fn1045
func Fn1045(*base.Module,int32)
//go:linkname Fn1060 github.com/mpyw/gophper-wasm/php/p182.Fn1060
func Fn1060(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn3876 github.com/mpyw/gophper-wasm/php/p223.Fn3876
func Fn3876(*base.Module,int32,int32)int32
//go:linkname Fn3881 github.com/mpyw/gophper-wasm/php/p127.Fn3881
func Fn3881(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn3912 github.com/mpyw/gophper-wasm/php/p271.Fn3912
func Fn3912(*base.Module,int32,int32,int32)
//go:linkname Fn4163 github.com/mpyw/gophper-wasm/php/p252.Fn4163
func Fn4163(*base.Module,int32)
//go:linkname Fn4164 github.com/mpyw/gophper-wasm/php/p267.Fn4164
func Fn4164(*base.Module,int32)
//go:linkname Fn4328 github.com/mpyw/gophper-wasm/php/p270.Fn4328
func Fn4328(*base.Module,int32,int32)int32
//go:linkname Fn4757 github.com/mpyw/gophper-wasm/php/p219.Fn4757
func Fn4757(*base.Module,int32,int32,int32)
//go:linkname Fn6513 github.com/mpyw/gophper-wasm/php/p160.Fn6513
func Fn6513(*base.Module,int32,int32,int32)
//go:linkname Fn7663 github.com/mpyw/gophper-wasm/php/p254.Fn7663
func Fn7663(*base.Module,int32)int32
//go:linkname Fn7674 github.com/mpyw/gophper-wasm/php/p142.Fn7674
func Fn7674(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn7686 github.com/mpyw/gophper-wasm/php/p265.Fn7686
func Fn7686(*base.Module,int32,int32,int32)int32
//go:linkname Fn8603 github.com/mpyw/gophper-wasm/php/p166.Fn8603
func Fn8603(*base.Module,int32,int32)int32
//go:linkname Fn9324 github.com/mpyw/gophper-wasm/php/p174.Fn9324
func Fn9324(*base.Module,int32)int32
//go:linkname Fn9887 github.com/mpyw/gophper-wasm/php/p215.Fn9887
func Fn9887(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn9893 github.com/mpyw/gophper-wasm/php/p267.Fn9893
func Fn9893(*base.Module,int32)
//go:linkname Fn9926 github.com/mpyw/gophper-wasm/php/p253.Fn9926
func Fn9926(*base.Module,int32,int32)
//go:linkname Fn9934 github.com/mpyw/gophper-wasm/php/p269.Fn9934
func Fn9934(*base.Module,int32)int32
//go:linkname Fn9936 github.com/mpyw/gophper-wasm/php/p252.Fn9936
func Fn9936(*base.Module,int32,int32)
//go:linkname Fn9959 github.com/mpyw/gophper-wasm/php/p247.Fn9959
func Fn9959(*base.Module)int64
//go:linkname Fn9960 github.com/mpyw/gophper-wasm/php/p262.Fn9960
func Fn9960(*base.Module,int64)int32
//go:linkname Fn10024 github.com/mpyw/gophper-wasm/php/p113.Fn10024
func Fn10024(*base.Module,int32)
//go:linkname Fn10059 github.com/mpyw/gophper-wasm/php/p228.Fn10059
func Fn10059(*base.Module,int32,int32)
//go:linkname Fn10175 github.com/mpyw/gophper-wasm/php/p272.Fn10175
func Fn10175(*base.Module)
//go:linkname Fn10705 github.com/mpyw/gophper-wasm/php/p166.Fn10705
func Fn10705(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn10898 github.com/mpyw/gophper-wasm/php/p70.Fn10898
func Fn10898(*base.Module,int32,int32,int32,int32)
//go:linkname Fn11088 github.com/mpyw/gophper-wasm/php/p270.Fn11088
func Fn11088(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11121 github.com/mpyw/gophper-wasm/php/p257.Fn11121
func Fn11121(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn11124 github.com/mpyw/gophper-wasm/php/p265.Fn11124
func Fn11124(*base.Module,int32)
//go:linkname Fn11185 github.com/mpyw/gophper-wasm/php/p244.Fn11185
func Fn11185(*base.Module)
//go:linkname Fn11186 github.com/mpyw/gophper-wasm/php/p152.Fn11186
func Fn11186(*base.Module,int32)
//go:linkname Fn11204 github.com/mpyw/gophper-wasm/php/p228.Fn11204
func Fn11204(*base.Module,int32,int32)int32
//go:linkname Fn11211 github.com/mpyw/gophper-wasm/php/p186.Fn11211
func Fn11211(*base.Module,int32,int32,int32)int32
//go:linkname Fn11243 github.com/mpyw/gophper-wasm/php/p269.Fn11243
func Fn11243(*base.Module)int32
//go:linkname Fn11253 github.com/mpyw/gophper-wasm/php/p91.Fn11253
func Fn11253(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn11413 github.com/mpyw/gophper-wasm/php/p147.Fn11413
func Fn11413(*base.Module,int32)int32
//go:linkname Fn11415 github.com/mpyw/gophper-wasm/php/p226.Fn11415
func Fn11415(*base.Module,int32)
//go:linkname Fn11435 github.com/mpyw/gophper-wasm/php/p249.Fn11435
func Fn11435(*base.Module)int32
//go:linkname Fn11437 github.com/mpyw/gophper-wasm/php/p249.Fn11437
func Fn11437(*base.Module)int32
//go:linkname Fn11440 github.com/mpyw/gophper-wasm/php/p249.Fn11440
func Fn11440(*base.Module)int32
//go:linkname Fn11462 github.com/mpyw/gophper-wasm/php/p29.Fn11462
func Fn11462(*base.Module,int32)int32
//go:linkname Fn11465 github.com/mpyw/gophper-wasm/php/p23.Fn11465
func Fn11465(*base.Module,int32,int32,int32)int32
//go:linkname Fn11467 github.com/mpyw/gophper-wasm/php/p247.Fn11467
func Fn11467(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11469 github.com/mpyw/gophper-wasm/php/p271.Fn11469
func Fn11469(*base.Module,int32,int32)int32
//go:linkname Fn11471 github.com/mpyw/gophper-wasm/php/p243.Fn11471
func Fn11471(*base.Module,int32)int32
//go:linkname Fn11472 github.com/mpyw/gophper-wasm/php/p106.Fn11472
func Fn11472(*base.Module,int32,int32)int32
//go:linkname Fn11473 github.com/mpyw/gophper-wasm/php/p260.Fn11473
func Fn11473(*base.Module,int32,int32)int32
//go:linkname Fn11474 github.com/mpyw/gophper-wasm/php/p269.Fn11474
func Fn11474(*base.Module,int32)int32
//go:linkname Fn11477 github.com/mpyw/gophper-wasm/php/p269.Fn11477
func Fn11477(*base.Module,int32,int32)int32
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
//go:linkname Fn11520 github.com/mpyw/gophper-wasm/php/p269.Fn11520
func Fn11520(*base.Module,int32,int32)int32
//go:linkname Fn11526 github.com/mpyw/gophper-wasm/php/p269.Fn11526
func Fn11526(*base.Module,int32,int32,int32)int32
//go:linkname Fn11529 github.com/mpyw/gophper-wasm/php/p266.Fn11529
func Fn11529(*base.Module,int32,int32)float64
//go:linkname Fn11533 github.com/mpyw/gophper-wasm/php/p264.Fn11533
func Fn11533(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11616 github.com/mpyw/gophper-wasm/php/p265.Fn11616
func Fn11616(*base.Module,int32,int64)
//go:linkname Fn11618 github.com/mpyw/gophper-wasm/php/p265.Fn11618
func Fn11618(*base.Module,int32)
//go:linkname Fn11619 github.com/mpyw/gophper-wasm/php/p263.Fn11619
func Fn11619(*base.Module,int32,int32)
//go:linkname Fn13251 github.com/mpyw/gophper-wasm/php/p214.Fn13251
func Fn13251(*base.Module,int32,int32,int32)int32
//go:linkname Fn13253 github.com/mpyw/gophper-wasm/php/p252.Fn13253
func Fn13253(*base.Module,int32,int32,int32,int32)
//go:linkname Fn13257 github.com/mpyw/gophper-wasm/php/p252.Fn13257
func Fn13257(*base.Module,int32)int32
//go:linkname Fn13263 github.com/mpyw/gophper-wasm/php/p264.Fn13263
func Fn13263(*base.Module,int32)
//go:linkname Fn13265 github.com/mpyw/gophper-wasm/php/p248.Fn13265
func Fn13265(*base.Module,int32)
//go:linkname Fn13284 github.com/mpyw/gophper-wasm/php/p219.Fn13284
func Fn13284(*base.Module,int32,int32,int32)int32
//go:linkname Fn13293 github.com/mpyw/gophper-wasm/php/p203.Fn13293
func Fn13293(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn13301 github.com/mpyw/gophper-wasm/php/p166.Fn13301
func Fn13301(*base.Module,int32,int32)int32
//go:linkname Fn13302 github.com/mpyw/gophper-wasm/php/p181.Fn13302
func Fn13302(*base.Module,int32,int32)int32
//go:linkname Fn13505 github.com/mpyw/gophper-wasm/php/p236.Fn13505
func Fn13505(*base.Module,int32,int32,int32)int32
//go:linkname Fn13514 github.com/mpyw/gophper-wasm/php/p248.Fn13514
func Fn13514(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn13743 github.com/mpyw/gophper-wasm/php/p249.Fn13743
func Fn13743(*base.Module,int32,int32,int32)int32
//go:linkname Fn13772 github.com/mpyw/gophper-wasm/php/p271.Fn13772
func Fn13772(*base.Module,int32)int64
//go:linkname Fn13773 github.com/mpyw/gophper-wasm/php/p189.Fn13773
func Fn13773(*base.Module,int32,int32)int64
//go:linkname Fn13787 github.com/mpyw/gophper-wasm/php/p59.Fn13787
func Fn13787(*base.Module,int32,int32)float64
//go:linkname Fn13803 github.com/mpyw/gophper-wasm/php/p257.Fn13803
func Fn13803(*base.Module,int32)
//go:linkname Fn13804 github.com/mpyw/gophper-wasm/php/p256.Fn13804
func Fn13804(*base.Module,int32)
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
//go:linkname Fn14000 github.com/mpyw/gophper-wasm/php/p18.Fn14000
func Fn14000(*base.Module)int32
//go:linkname Fn14042 github.com/mpyw/gophper-wasm/php/p200.Fn14042
func Fn14042(*base.Module,int32)int32
//go:linkname Fn14365 github.com/mpyw/gophper-wasm/php/p271.Fn14365
func Fn14365(*base.Module,int32,int32)
//go:linkname Fn14939 github.com/mpyw/gophper-wasm/php/p158.Fn14939
func Fn14939(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn15169 github.com/mpyw/gophper-wasm/php/p222.Fn15169
func Fn15169(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn15170 github.com/mpyw/gophper-wasm/php/p233.Fn15170
func Fn15170(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn15185 github.com/mpyw/gophper-wasm/php/p272.Fn15185
func Fn15185(*base.Module,int32,int32,int32)int32
//go:linkname Fn15204 github.com/mpyw/gophper-wasm/php/p236.Fn15204
func Fn15204(*base.Module,int32,int32,int32)int32
//go:linkname Fn15346 github.com/mpyw/gophper-wasm/php/p251.Fn15346
func Fn15346(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn15483 github.com/mpyw/gophper-wasm/php/p269.Fn15483
func Fn15483(*base.Module,int32)
//go:linkname Fn15486 github.com/mpyw/gophper-wasm/php/p246.Fn15486
func Fn15486(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn15505 github.com/mpyw/gophper-wasm/php/p250.Fn15505
func Fn15505(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn15511 github.com/mpyw/gophper-wasm/php/p196.Fn15511
func Fn15511(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn15522 github.com/mpyw/gophper-wasm/php/p176.Fn15522
func Fn15522(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn15686 github.com/mpyw/gophper-wasm/php/p230.Fn15686
func Fn15686(*base.Module,int32)
//go:linkname Fn15766 github.com/mpyw/gophper-wasm/php/p212.Fn15766
func Fn15766(*base.Module,int32)
//go:linkname Fn15879 github.com/mpyw/gophper-wasm/php/p223.Fn15879
func Fn15879(*base.Module,int32)
//go:linkname Fn16058 github.com/mpyw/gophper-wasm/php/p252.Fn16058
func Fn16058(*base.Module,int32)
//go:linkname Fn16750 github.com/mpyw/gophper-wasm/php/p126.Fn16750
func Fn16750(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn16752 github.com/mpyw/gophper-wasm/php/p255.Fn16752
func Fn16752(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn16899 github.com/mpyw/gophper-wasm/php/p256.Fn16899
func Fn16899(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn17052 github.com/mpyw/gophper-wasm/php/p267.Fn17052
func Fn17052(*base.Module,int32)
//go:linkname Fn17054 github.com/mpyw/gophper-wasm/php/p271.Fn17054
func Fn17054(*base.Module,int32)int32
//go:linkname Fn17063 github.com/mpyw/gophper-wasm/php/p213.Fn17063
func Fn17063(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn17064 github.com/mpyw/gophper-wasm/php/p212.Fn17064
func Fn17064(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn17099 github.com/mpyw/gophper-wasm/php/p268.Fn17099
func Fn17099(*base.Module,int32)int32
//go:linkname Fn17140 github.com/mpyw/gophper-wasm/php/p272.Fn17140
func Fn17140(*base.Module,int32)
//go:linkname Fn17151 github.com/mpyw/gophper-wasm/php/p272.Fn17151
func Fn17151(*base.Module)int32
//go:linkname Fn17152 github.com/mpyw/gophper-wasm/php/p259.Fn17152
func Fn17152(*base.Module,int32)
//go:linkname Fn17178 github.com/mpyw/gophper-wasm/php/p230.Fn17178
func Fn17178(*base.Module,int32,int32,int32)int32
//go:linkname Fn17205 github.com/mpyw/gophper-wasm/php/p233.Fn17205
func Fn17205(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn17210 github.com/mpyw/gophper-wasm/php/p268.Fn17210
func Fn17210(*base.Module,int32,int32,int32)int32
//go:linkname Fn17218 github.com/mpyw/gophper-wasm/php/p270.Fn17218
func Fn17218(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn17921 github.com/mpyw/gophper-wasm/php/p272.Fn17921
func Fn17921(*base.Module)int32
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
//go:linkname Fn17935 github.com/mpyw/gophper-wasm/php/p262.Fn17935
func Fn17935(*base.Module)int32
//go:linkname Fn17984 github.com/mpyw/gophper-wasm/php/p272.Fn17984
func Fn17984(*base.Module)int32
//go:linkname Fn17985 github.com/mpyw/gophper-wasm/php/p268.Fn17985
func Fn17985(*base.Module,int32)
//go:linkname Fn17991 github.com/mpyw/gophper-wasm/php/p273.Fn17991
func Fn17991(*base.Module,int32,int32)int32
//go:linkname Fn17992 github.com/mpyw/gophper-wasm/php/p155.Fn17992
func Fn17992(*base.Module,int32,int32,int32)int32
//go:linkname Fn17994 github.com/mpyw/gophper-wasm/php/p237.Fn17994
func Fn17994(*base.Module,int32,int32,int32)int32
//go:linkname Fn18051 github.com/mpyw/gophper-wasm/php/p266.Fn18051
func Fn18051(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn18053 github.com/mpyw/gophper-wasm/php/p265.Fn18053
func Fn18053(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn18080 github.com/mpyw/gophper-wasm/php/p271.Fn18080
func Fn18080(*base.Module,int32)int32
//go:linkname Fn18081 github.com/mpyw/gophper-wasm/php/p270.Fn18081
func Fn18081(*base.Module,int32)int32
//go:linkname Fn18082 github.com/mpyw/gophper-wasm/php/p270.Fn18082
func Fn18082(*base.Module,int32)int32
//go:linkname Fn18412 github.com/mpyw/gophper-wasm/php/p267.Fn18412
func Fn18412(*base.Module,int32)
//go:linkname Fn18429 github.com/mpyw/gophper-wasm/php/p270.Fn18429
func Fn18429(*base.Module,int32,int32)int32
//go:linkname Fn18430 github.com/mpyw/gophper-wasm/php/p271.Fn18430
func Fn18430(*base.Module,int32,int32,int32)int32
//go:linkname Fn18433 github.com/mpyw/gophper-wasm/php/p267.Fn18433
func Fn18433(*base.Module,int32)
//go:linkname Fn18564 github.com/mpyw/gophper-wasm/php/p182.Fn18564
func Fn18564(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn18569 github.com/mpyw/gophper-wasm/php/p268.Fn18569
func Fn18569(*base.Module,int32)int32
//go:linkname Fn18570 github.com/mpyw/gophper-wasm/php/p265.Fn18570
func Fn18570(*base.Module,int32)
//go:linkname Fn18586 github.com/mpyw/gophper-wasm/php/p231.Fn18586
func Fn18586(*base.Module,int32)int32
//go:linkname Fn18624 github.com/mpyw/gophper-wasm/php/p226.Fn18624
func Fn18624(*base.Module,int32)
//go:linkname Fn18826 github.com/mpyw/gophper-wasm/php/p74.Fn18826
func Fn18826(*base.Module,int32,int32,int32)int32
//go:linkname Fn18827 github.com/mpyw/gophper-wasm/php/p74.Fn18827
func Fn18827(*base.Module,int32,int32,int32)int32
//go:linkname Fn18829 github.com/mpyw/gophper-wasm/php/p267.Fn18829
func Fn18829(*base.Module,int32,int32,int32)
//go:linkname Fn18915 github.com/mpyw/gophper-wasm/php/p267.Fn18915
func Fn18915(*base.Module,int32,int32)int32
//go:linkname Fn18963 github.com/mpyw/gophper-wasm/php/p216.Fn18963
func Fn18963(*base.Module,int32)
//go:linkname Fn19118 github.com/mpyw/gophper-wasm/php/p169.Fn19118
func Fn19118(*base.Module,int32,int32)int32
//go:linkname Fn19119 github.com/mpyw/gophper-wasm/php/p223.Fn19119
func Fn19119(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn19123 github.com/mpyw/gophper-wasm/php/p272.Fn19123
func Fn19123(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn19435 github.com/mpyw/gophper-wasm/php/p271.Fn19435
func Fn19435(*base.Module)int32
//go:linkname Fn19439 github.com/mpyw/gophper-wasm/php/p271.Fn19439
func Fn19439(*base.Module,int32)
//go:linkname Fn19448 github.com/mpyw/gophper-wasm/php/p74.Fn19448
func Fn19448(*base.Module,int32,int32)int32
//go:linkname Fn20004 github.com/mpyw/gophper-wasm/php/p272.Fn20004
func Fn20004(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn20027 github.com/mpyw/gophper-wasm/php/p263.Fn20027
func Fn20027(*base.Module,int32,int32)int32
//go:linkname Fn20424 github.com/mpyw/gophper-wasm/php/p202.Fn20424
func Fn20424(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn21596 github.com/mpyw/gophper-wasm/php/p163.Fn21596
func Fn21596(*base.Module,int32,int32)int32
//go:linkname Fn22140 github.com/mpyw/gophper-wasm/php/p230.Fn22140
func Fn22140(*base.Module,int32,int32)int32
//go:linkname Fn22141 github.com/mpyw/gophper-wasm/php/p265.Fn22141
func Fn22141(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn26098 github.com/mpyw/gophper-wasm/php/p268.Fn26098
func Fn26098(*base.Module,int32,int32,int32,int32)
//go:linkname Fn26113 github.com/mpyw/gophper-wasm/php/p269.Fn26113
func Fn26113(*base.Module,int32,int32)int32
//go:linkname Fn26150 github.com/mpyw/gophper-wasm/php/p271.Fn26150
func Fn26150(*base.Module,int32,int32)int32
//go:linkname Fn26151 github.com/mpyw/gophper-wasm/php/p271.Fn26151
func Fn26151(*base.Module,int32,int32)int32
//go:linkname Fn27037 github.com/mpyw/gophper-wasm/php/p268.Fn27037
func Fn27037(*base.Module,int32)int32
//go:linkname Fn27039 github.com/mpyw/gophper-wasm/php/p255.Fn27039
func Fn27039(*base.Module,int32,int32,int32)int32
//go:linkname Fn27066 github.com/mpyw/gophper-wasm/php/p273.Fn27066
func Fn27066(*base.Module,int32)int32
//go:linkname Fn27549 github.com/mpyw/gophper-wasm/php/p174.Fn27549
func Fn27549(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn27564 github.com/mpyw/gophper-wasm/php/p55.Fn27564
func Fn27564(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn29143 github.com/mpyw/gophper-wasm/php/p267.Fn29143
func Fn29143(*base.Module,int32,int32,int32)int32
//go:linkname Fn30157 github.com/mpyw/gophper-wasm/php/p223.Fn30157
func Fn30157(*base.Module,int32)
//go:linkname Fn30164 github.com/mpyw/gophper-wasm/php/p270.Fn30164
func Fn30164(*base.Module,int32)
//go:linkname Fn31595 github.com/mpyw/gophper-wasm/php/p265.Fn31595
func Fn31595(*base.Module,int32,int32,int32)int32
//go:linkname Fn31597 github.com/mpyw/gophper-wasm/php/p265.Fn31597
func Fn31597(*base.Module,int32)
//go:linkname Fn31599 github.com/mpyw/gophper-wasm/php/p259.Fn31599
func Fn31599(*base.Module,int32,int32)int32
//go:linkname Fn31607 github.com/mpyw/gophper-wasm/php/p250.Fn31607
func Fn31607(*base.Module,int32,int32)int32
//go:linkname Fn31610 github.com/mpyw/gophper-wasm/php/p267.Fn31610
func Fn31610(*base.Module,int32,int32)int32
//go:linkname Fn31612 github.com/mpyw/gophper-wasm/php/p270.Fn31612
func Fn31612(*base.Module,int32,int32)int32
//go:linkname Fn31614 github.com/mpyw/gophper-wasm/php/p253.Fn31614
func Fn31614(*base.Module,int32,int32)int32
//go:linkname Fn31617 github.com/mpyw/gophper-wasm/php/p254.Fn31617
func Fn31617(*base.Module,int32,int32,int32)int32
//go:linkname Fn31618 github.com/mpyw/gophper-wasm/php/p78.Fn31618
func Fn31618(*base.Module,int32,int32,int32)int32
//go:linkname Fn31623 github.com/mpyw/gophper-wasm/php/p265.Fn31623
func Fn31623(*base.Module,int32,int32,int32)int32
//go:linkname Fn31624 github.com/mpyw/gophper-wasm/php/p269.Fn31624
func Fn31624(*base.Module,int32)
//go:linkname Fn31637 github.com/mpyw/gophper-wasm/php/p200.Fn31637
func Fn31637(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn31639 github.com/mpyw/gophper-wasm/php/p191.Fn31639
func Fn31639(*base.Module,int32,int32,int32)int32
//go:linkname Fn32386 github.com/mpyw/gophper-wasm/php/p59.Fn32386
func Fn32386(*base.Module,int32,int32,int32,int32)float64
//go:linkname Fn33578 github.com/mpyw/gophper-wasm/php/p142.Fn33578
func Fn33578(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn33703 github.com/mpyw/gophper-wasm/php/p184.Fn33703
func Fn33703(*base.Module,int32,int32,int32)int32
//go:linkname Fn33704 github.com/mpyw/gophper-wasm/php/p173.Fn33704
func Fn33704(*base.Module,int32,int32,int32)int32
//go:linkname Fn33705 github.com/mpyw/gophper-wasm/php/p232.Fn33705
func Fn33705(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn33742 github.com/mpyw/gophper-wasm/php/p272.Fn33742
func Fn33742(*base.Module,int32)
//go:linkname Fn34203 github.com/mpyw/gophper-wasm/php/p267.Fn34203
func Fn34203(*base.Module,int32)int32
//go:linkname Fn34276 github.com/mpyw/gophper-wasm/php/p253.Fn34276
func Fn34276(*base.Module,int32,int32,int32)int32
//go:linkname Fn34278 github.com/mpyw/gophper-wasm/php/p208.Fn34278
func Fn34278(*base.Module,int32)int32
//go:linkname Fn34280 github.com/mpyw/gophper-wasm/php/p266.Fn34280
func Fn34280(*base.Module,int32)
//go:linkname Fn34283 github.com/mpyw/gophper-wasm/php/p272.Fn34283
func Fn34283(*base.Module,int32)int32
//go:linkname Fn34393 github.com/mpyw/gophper-wasm/php/p267.Fn34393
func Fn34393(*base.Module)int32
//go:linkname Fn34397 github.com/mpyw/gophper-wasm/php/p272.Fn34397
func Fn34397(*base.Module,int32)int32
//go:linkname Fn34401 github.com/mpyw/gophper-wasm/php/p6.Fn34401
func Fn34401(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn34463 github.com/mpyw/gophper-wasm/php/p264.Fn34463
func Fn34463(*base.Module,int32,int32)int32
//go:linkname Fn34559 github.com/mpyw/gophper-wasm/php/p240.Fn34559
func Fn34559(*base.Module,int32,int32,int32,int32)
//go:linkname Fn34737 github.com/mpyw/gophper-wasm/php/p265.Fn34737
func Fn34737(*base.Module,int32)int32
//go:linkname Fn34739 github.com/mpyw/gophper-wasm/php/p264.Fn34739
func Fn34739(*base.Module,int32,int32,int32,int32)
//go:linkname Fn35190 github.com/mpyw/gophper-wasm/php/p252.Fn35190
func Fn35190(*base.Module,int32,int32)int32
//go:linkname Fn35240 github.com/mpyw/gophper-wasm/php/p272.Fn35240
func Fn35240(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn35245 github.com/mpyw/gophper-wasm/php/p238.Fn35245
func Fn35245(*base.Module,int32)
//go:linkname Fn35250 github.com/mpyw/gophper-wasm/php/p229.Fn35250
func Fn35250(*base.Module,int32,int32)int32
//go:linkname Fn35252 github.com/mpyw/gophper-wasm/php/p34.Fn35252
func Fn35252(*base.Module,int32,int32,int32,int32)
//go:linkname Fn35276 github.com/mpyw/gophper-wasm/php/p260.Fn35276
func Fn35276(*base.Module,int32)int32
//go:linkname Fn35277 github.com/mpyw/gophper-wasm/php/p260.Fn35277
func Fn35277(*base.Module,int32)int32
//go:linkname Fn35368 github.com/mpyw/gophper-wasm/php/p250.Fn35368
func Fn35368(*base.Module,int32)
//go:linkname Fn35502 github.com/mpyw/gophper-wasm/php/p167.Fn35502
func Fn35502(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn35512 github.com/mpyw/gophper-wasm/php/p246.Fn35512
func Fn35512(*base.Module,int32,int32,int32)int32
//go:linkname Fn35514 github.com/mpyw/gophper-wasm/php/p271.Fn35514
func Fn35514(*base.Module,int32,int32)int32
//go:linkname Fn35521 github.com/mpyw/gophper-wasm/php/p267.Fn35521
func Fn35521(*base.Module,int32)int32
//go:linkname Fn35527 github.com/mpyw/gophper-wasm/php/p268.Fn35527
func Fn35527(*base.Module,int32,int32)int32
//go:linkname Fn35529 github.com/mpyw/gophper-wasm/php/p252.Fn35529
func Fn35529(*base.Module,int32,int32)int32
//go:linkname Fn35532 github.com/mpyw/gophper-wasm/php/p263.Fn35532
func Fn35532(*base.Module,int32,int32)int32
//go:linkname Fn35554 github.com/mpyw/gophper-wasm/php/p247.Fn35554
func Fn35554(*base.Module,int32)int32
//go:linkname Fn35556 github.com/mpyw/gophper-wasm/php/p262.Fn35556
func Fn35556(*base.Module,int32,int32,int32)
//go:linkname Fn35560 github.com/mpyw/gophper-wasm/php/p264.Fn35560
func Fn35560(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn35564 github.com/mpyw/gophper-wasm/php/p223.Fn35564
func Fn35564(*base.Module,int32,int32)
//go:linkname Fn35579 github.com/mpyw/gophper-wasm/php/p271.Fn35579
func Fn35579(*base.Module,int32,int32)int32
//go:linkname Fn35656 github.com/mpyw/gophper-wasm/php/p239.Fn35656
func Fn35656(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn35664 github.com/mpyw/gophper-wasm/php/p257.Fn35664
func Fn35664(*base.Module,int32,int32,int32,int32)
//go:linkname Fn35668 github.com/mpyw/gophper-wasm/php/p6.Fn35668
func Fn35668(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn35766 github.com/mpyw/gophper-wasm/php/p271.Fn35766
func Fn35766(*base.Module,int32)int32
//go:linkname Fn36673 github.com/mpyw/gophper-wasm/php/p253.Fn36673
func Fn36673(*base.Module,int32,int32,int32)int32
//go:linkname Fn36674 github.com/mpyw/gophper-wasm/php/p252.Fn36674
func Fn36674(*base.Module,int32,int32,int32)int32
//go:linkname Fn36675 github.com/mpyw/gophper-wasm/php/p252.Fn36675
func Fn36675(*base.Module,int32,int32,int32)int32
//go:linkname Fn37808 github.com/mpyw/gophper-wasm/php/p235.Fn37808
func Fn37808(*base.Module,int32)
//go:linkname Fn37869 github.com/mpyw/gophper-wasm/php/p272.Fn37869
func Fn37869(*base.Module,int32,float64)float64
//go:linkname Fn37923 github.com/mpyw/gophper-wasm/php/p24.Fn37923
func Fn37923(*base.Module,int32)int32
//go:linkname Fn37926 github.com/mpyw/gophper-wasm/php/p228.Fn37926
func Fn37926(*base.Module,int32)int32
//go:linkname Fn37939 github.com/mpyw/gophper-wasm/php/p187.Fn37939
func Fn37939(*base.Module,int32,int32,int32)int32
//go:linkname Fn37978 github.com/mpyw/gophper-wasm/php/p264.Fn37978
func Fn37978(*base.Module,int32,int32,int32)int64
//go:linkname Fn37983 github.com/mpyw/gophper-wasm/php/p267.Fn37983
func Fn37983(*base.Module,int32,int32,int32)int32
//go:linkname Fn37989 github.com/mpyw/gophper-wasm/php/p225.Fn37989
func Fn37989(*base.Module,int32,int32)int32
//go:linkname Fn37990 github.com/mpyw/gophper-wasm/php/p265.Fn37990
func Fn37990(*base.Module,int32,int32)int32
//go:linkname Fn37993 github.com/mpyw/gophper-wasm/php/p270.Fn37993
func Fn37993(*base.Module,int32)int32
//go:linkname Fn37997 github.com/mpyw/gophper-wasm/php/p172.Fn37997
func Fn37997(*base.Module,int32)int32
//go:linkname Fn38006 github.com/mpyw/gophper-wasm/php/p139.Fn38006
func Fn38006(*base.Module,int32,int32)int32
//go:linkname Fn38022 github.com/mpyw/gophper-wasm/php/p67.Fn38022
func Fn38022(*base.Module,int32)int32
//go:linkname Fn38023 github.com/mpyw/gophper-wasm/php/p130.Fn38023
func Fn38023(*base.Module,int32)
//go:linkname Fn38025 github.com/mpyw/gophper-wasm/php/p155.Fn38025
func Fn38025(*base.Module,int32,int32)int32
