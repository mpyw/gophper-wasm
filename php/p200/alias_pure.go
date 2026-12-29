//go:build !arm64 && !amd64

package p200
import(base"github.com/mpyw/gophper-wasm/php/base"
_"unsafe"
)
//go:linkname Fn169 github.com/mpyw/gophper-wasm/php/p86.Fn169
func Fn169(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn422 github.com/mpyw/gophper-wasm/php/p265.Fn422
func Fn422(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn443 github.com/mpyw/gophper-wasm/php/p251.Fn443
func Fn443(*base.Module,int32,int32,int32)
//go:linkname Fn445 github.com/mpyw/gophper-wasm/php/p265.Fn445
func Fn445(*base.Module,int32,int32)
//go:linkname Fn2426 github.com/mpyw/gophper-wasm/php/p243.Fn2426
func Fn2426(*base.Module,int32,int32,int32)int64
//go:linkname Fn2429 github.com/mpyw/gophper-wasm/php/p192.Fn2429
func Fn2429(*base.Module,int32,int32,int32,int32,int32,int64)int32
//go:linkname Fn2721 github.com/mpyw/gophper-wasm/php/p106.Fn2721
func Fn2721(*base.Module,int32,int32,int32,int32)
//go:linkname Fn3096 github.com/mpyw/gophper-wasm/php/p266.Fn3096
func Fn3096(*base.Module,int32)
//go:linkname Fn3101 github.com/mpyw/gophper-wasm/php/p272.Fn3101
func Fn3101(*base.Module,int32,int32)
//go:linkname Fn3107 github.com/mpyw/gophper-wasm/php/p272.Fn3107
func Fn3107(*base.Module)int32
//go:linkname Fn3508 github.com/mpyw/gophper-wasm/php/p99.Fn3508
func Fn3508(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn3863 github.com/mpyw/gophper-wasm/php/p183.Fn3863
func Fn3863(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn3864 github.com/mpyw/gophper-wasm/php/p265.Fn3864
func Fn3864(*base.Module,int32)int32
//go:linkname Fn3865 github.com/mpyw/gophper-wasm/php/p272.Fn3865
func Fn3865(*base.Module,int32)
//go:linkname Fn5089 github.com/mpyw/gophper-wasm/php/p270.Fn5089
func Fn5089(*base.Module,int32,int32,int32)
//go:linkname Fn5683 github.com/mpyw/gophper-wasm/php/p60.Fn5683
func Fn5683(*base.Module,int32,int32,int32,int32,int64)int32
//go:linkname Fn5686 github.com/mpyw/gophper-wasm/php/p266.Fn5686
func Fn5686(*base.Module,int32)int32
//go:linkname Fn6483 github.com/mpyw/gophper-wasm/php/p164.Fn6483
func Fn6483(*base.Module,int32,int32,int32,int32)
//go:linkname Fn6521 github.com/mpyw/gophper-wasm/php/p250.Fn6521
func Fn6521(*base.Module,int32,int64)
//go:linkname Fn6523 github.com/mpyw/gophper-wasm/php/p255.Fn6523
func Fn6523(*base.Module,int32,int32,int32)
//go:linkname Fn6524 github.com/mpyw/gophper-wasm/php/p272.Fn6524
func Fn6524(*base.Module,int32,int32)
//go:linkname Fn6526 github.com/mpyw/gophper-wasm/php/p256.Fn6526
func Fn6526(*base.Module,int32,int32,int32,int32)
//go:linkname Fn6527 github.com/mpyw/gophper-wasm/php/p245.Fn6527
func Fn6527(*base.Module,int32,int32,int32,int32)
//go:linkname Fn7353 github.com/mpyw/gophper-wasm/php/p244.Fn7353
func Fn7353(*base.Module)int32
//go:linkname Fn7492 github.com/mpyw/gophper-wasm/php/p245.Fn7492
func Fn7492(*base.Module,int32)
//go:linkname Fn7527 github.com/mpyw/gophper-wasm/php/p235.Fn7527
func Fn7527(*base.Module,int32)int32
//go:linkname Fn7529 github.com/mpyw/gophper-wasm/php/p164.Fn7529
func Fn7529(*base.Module,int32,int32,int32)int32
//go:linkname Fn7689 github.com/mpyw/gophper-wasm/php/p262.Fn7689
func Fn7689(*base.Module,int32,int32,int32)int32
//go:linkname Fn7880 github.com/mpyw/gophper-wasm/php/p251.Fn7880
func Fn7880(*base.Module,int32)
//go:linkname Fn8039 github.com/mpyw/gophper-wasm/php/p235.Fn8039
func Fn8039(*base.Module,int32)int32
//go:linkname Fn8469 github.com/mpyw/gophper-wasm/php/p201.Fn8469
func Fn8469(*base.Module,int32,int32,int32)int32
//go:linkname Fn9927 github.com/mpyw/gophper-wasm/php/p158.Fn9927
func Fn9927(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn9948 github.com/mpyw/gophper-wasm/php/p271.Fn9948
func Fn9948(*base.Module,int32,int32,int32)
//go:linkname Fn9989 github.com/mpyw/gophper-wasm/php/p226.Fn9989
func Fn9989(*base.Module,int32,int32)
//go:linkname Fn10881 github.com/mpyw/gophper-wasm/php/p273.Fn10881
func Fn10881(*base.Module,int32)int32
//go:linkname Fn10898 github.com/mpyw/gophper-wasm/php/p70.Fn10898
func Fn10898(*base.Module,int32,int32,int32,int32)
//go:linkname Fn10949 github.com/mpyw/gophper-wasm/php/p264.Fn10949
func Fn10949(*base.Module,int32,int32,int32)int32
//go:linkname Fn11088 github.com/mpyw/gophper-wasm/php/p270.Fn11088
func Fn11088(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11171 github.com/mpyw/gophper-wasm/php/p233.Fn11171
func Fn11171(*base.Module,int32,int32)int32
//go:linkname Fn11207 github.com/mpyw/gophper-wasm/php/p153.Fn11207
func Fn11207(*base.Module,int32,int32)int32
//go:linkname Fn11225 github.com/mpyw/gophper-wasm/php/p137.Fn11225
func Fn11225(*base.Module,int32,int64,int32)int32
//go:linkname Fn11241 github.com/mpyw/gophper-wasm/php/p147.Fn11241
func Fn11241(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn11412 github.com/mpyw/gophper-wasm/php/p44.Fn11412
func Fn11412(*base.Module,int32)
//go:linkname Fn11413 github.com/mpyw/gophper-wasm/php/p147.Fn11413
func Fn11413(*base.Module,int32)int32
//go:linkname Fn11415 github.com/mpyw/gophper-wasm/php/p226.Fn11415
func Fn11415(*base.Module,int32)
//go:linkname Fn11424 github.com/mpyw/gophper-wasm/php/p201.Fn11424
func Fn11424(*base.Module,int32,int32)int32
//go:linkname Fn11436 github.com/mpyw/gophper-wasm/php/p249.Fn11436
func Fn11436(*base.Module)int32
//go:linkname Fn11437 github.com/mpyw/gophper-wasm/php/p249.Fn11437
func Fn11437(*base.Module)int32
//go:linkname Fn11439 github.com/mpyw/gophper-wasm/php/p249.Fn11439
func Fn11439(*base.Module)int32
//go:linkname Fn11458 github.com/mpyw/gophper-wasm/php/p251.Fn11458
func Fn11458(*base.Module,int32)
//go:linkname Fn11462 github.com/mpyw/gophper-wasm/php/p29.Fn11462
func Fn11462(*base.Module,int32)int32
//go:linkname Fn11465 github.com/mpyw/gophper-wasm/php/p23.Fn11465
func Fn11465(*base.Module,int32,int32,int32)int32
//go:linkname Fn11467 github.com/mpyw/gophper-wasm/php/p247.Fn11467
func Fn11467(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11476 github.com/mpyw/gophper-wasm/php/p259.Fn11476
func Fn11476(*base.Module,int32,int32,int32)int32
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
//go:linkname Fn11516 github.com/mpyw/gophper-wasm/php/p272.Fn11516
func Fn11516(*base.Module,int32)
//go:linkname Fn11520 github.com/mpyw/gophper-wasm/php/p269.Fn11520
func Fn11520(*base.Module,int32,int32)int32
//go:linkname Fn11523 github.com/mpyw/gophper-wasm/php/p263.Fn11523
func Fn11523(*base.Module,int32,int32)int32
//go:linkname Fn11526 github.com/mpyw/gophper-wasm/php/p269.Fn11526
func Fn11526(*base.Module,int32,int32,int32)int32
//go:linkname Fn11533 github.com/mpyw/gophper-wasm/php/p264.Fn11533
func Fn11533(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11534 github.com/mpyw/gophper-wasm/php/p270.Fn11534
func Fn11534(*base.Module,int32,int32,int32)int32
//go:linkname Fn11538 github.com/mpyw/gophper-wasm/php/p270.Fn11538
func Fn11538(*base.Module,int32,int32,int32)int32
//go:linkname Fn11539 github.com/mpyw/gophper-wasm/php/p244.Fn11539
func Fn11539(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11547 github.com/mpyw/gophper-wasm/php/p165.Fn11547
func Fn11547(*base.Module,int32,int32)int32
//go:linkname Fn11550 github.com/mpyw/gophper-wasm/php/p258.Fn11550
func Fn11550(*base.Module,int32,int32,int32,int64)
//go:linkname Fn11552 github.com/mpyw/gophper-wasm/php/p258.Fn11552
func Fn11552(*base.Module,int32,int32,int32,int32)
//go:linkname Fn11554 github.com/mpyw/gophper-wasm/php/p256.Fn11554
func Fn11554(*base.Module,int32,int32,int32,int32)
//go:linkname Fn11555 github.com/mpyw/gophper-wasm/php/p246.Fn11555
func Fn11555(*base.Module,int32,int32,int32,int32)
//go:linkname Fn11558 github.com/mpyw/gophper-wasm/php/p270.Fn11558
func Fn11558(*base.Module,int32,int64,int64)
//go:linkname Fn11563 github.com/mpyw/gophper-wasm/php/p260.Fn11563
func Fn11563(*base.Module,int32,int64,int32)
//go:linkname Fn11565 github.com/mpyw/gophper-wasm/php/p270.Fn11565
func Fn11565(*base.Module,int32,int64)
//go:linkname Fn11567 github.com/mpyw/gophper-wasm/php/p270.Fn11567
func Fn11567(*base.Module,int32,int32)
//go:linkname Fn11572 github.com/mpyw/gophper-wasm/php/p261.Fn11572
func Fn11572(*base.Module,int32,int32,int32)
//go:linkname Fn11630 github.com/mpyw/gophper-wasm/php/p265.Fn11630
func Fn11630(*base.Module,int32,int32,int32,int32)
//go:linkname Fn11631 github.com/mpyw/gophper-wasm/php/p250.Fn11631
func Fn11631(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn11634 github.com/mpyw/gophper-wasm/php/p248.Fn11634
func Fn11634(*base.Module,int32,int32,int32,int32,int64)
//go:linkname Fn11637 github.com/mpyw/gophper-wasm/php/p236.Fn11637
func Fn11637(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn11738 github.com/mpyw/gophper-wasm/php/p241.Fn11738
func Fn11738(*base.Module,int32)int32
//go:linkname Fn11739 github.com/mpyw/gophper-wasm/php/p232.Fn11739
func Fn11739(*base.Module,int32,int32)
//go:linkname Fn11836 github.com/mpyw/gophper-wasm/php/p257.Fn11836
func Fn11836(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn11837 github.com/mpyw/gophper-wasm/php/p237.Fn11837
func Fn11837(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11847 github.com/mpyw/gophper-wasm/php/p178.Fn11847
func Fn11847(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11863 github.com/mpyw/gophper-wasm/php/p268.Fn11863
func Fn11863(*base.Module)
//go:linkname Fn11891 github.com/mpyw/gophper-wasm/php/p35.Fn11891
func Fn11891(*base.Module,int32,int32)
//go:linkname Fn11892 github.com/mpyw/gophper-wasm/php/p210.Fn11892
func Fn11892(*base.Module,int32,int32,int32)
//go:linkname Fn11904 github.com/mpyw/gophper-wasm/php/p223.Fn11904
func Fn11904(*base.Module,int32)int32
//go:linkname Fn11908 github.com/mpyw/gophper-wasm/php/p188.Fn11908
func Fn11908(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn11909 github.com/mpyw/gophper-wasm/php/p179.Fn11909
func Fn11909(*base.Module,int32,int32,int32)
//go:linkname Fn11933 github.com/mpyw/gophper-wasm/php/p154.Fn11933
func Fn11933(*base.Module,int32)int32
//go:linkname Fn11959 github.com/mpyw/gophper-wasm/php/p261.Fn11959
func Fn11959(*base.Module,int32,int32)int32
//go:linkname Fn11962 github.com/mpyw/gophper-wasm/php/p182.Fn11962
func Fn11962(*base.Module,int32,int32)
//go:linkname Fn11968 github.com/mpyw/gophper-wasm/php/p263.Fn11968
func Fn11968(*base.Module)
//go:linkname Fn11970 github.com/mpyw/gophper-wasm/php/p254.Fn11970
func Fn11970(*base.Module,int32,int32,int64)int32
//go:linkname Fn11995 github.com/mpyw/gophper-wasm/php/p108.Fn11995
func Fn11995(*base.Module)
//go:linkname Fn11996 github.com/mpyw/gophper-wasm/php/p269.Fn11996
func Fn11996(*base.Module)
//go:linkname Fn12028 github.com/mpyw/gophper-wasm/php/p19.Fn12028
func Fn12028(*base.Module,int32)int32
//go:linkname Fn12064 github.com/mpyw/gophper-wasm/php/p153.Fn12064
func Fn12064(*base.Module,int32)
//go:linkname Fn12073 github.com/mpyw/gophper-wasm/php/p271.Fn12073
func Fn12073(*base.Module,int64)
//go:linkname Fn12075 github.com/mpyw/gophper-wasm/php/p271.Fn12075
func Fn12075(*base.Module,int32)
//go:linkname Fn12080 github.com/mpyw/gophper-wasm/php/p269.Fn12080
func Fn12080(*base.Module,int32)
//go:linkname Fn12082 github.com/mpyw/gophper-wasm/php/p190.Fn12082
func Fn12082(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn12088 github.com/mpyw/gophper-wasm/php/p180.Fn12088
func Fn12088(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn12090 github.com/mpyw/gophper-wasm/php/p267.Fn12090
func Fn12090(*base.Module,int32,int32)
//go:linkname Fn12092 github.com/mpyw/gophper-wasm/php/p229.Fn12092
func Fn12092(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn12099 github.com/mpyw/gophper-wasm/php/p268.Fn12099
func Fn12099(*base.Module,int32)
//go:linkname Fn12112 github.com/mpyw/gophper-wasm/php/p244.Fn12112
func Fn12112(*base.Module,int32,int32)int32
//go:linkname Fn12307 github.com/mpyw/gophper-wasm/php/p245.Fn12307
func Fn12307(*base.Module,int32,int32,int32,int32)
//go:linkname Fn12308 github.com/mpyw/gophper-wasm/php/p204.Fn12308
func Fn12308(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn12576 github.com/mpyw/gophper-wasm/php/p155.Fn12576
func Fn12576(*base.Module,int32,int32,int32,int32)
//go:linkname Fn13207 github.com/mpyw/gophper-wasm/php/p178.Fn13207
func Fn13207(*base.Module,int32)
//go:linkname Fn13252 github.com/mpyw/gophper-wasm/php/p241.Fn13252
func Fn13252(*base.Module,int32,int32)int32
//go:linkname Fn13254 github.com/mpyw/gophper-wasm/php/p193.Fn13254
func Fn13254(*base.Module)int32
//go:linkname Fn13284 github.com/mpyw/gophper-wasm/php/p219.Fn13284
func Fn13284(*base.Module,int32,int32,int32)int32
//go:linkname Fn13286 github.com/mpyw/gophper-wasm/php/p206.Fn13286
func Fn13286(*base.Module,int32,int32,int32)int32
//go:linkname Fn13287 github.com/mpyw/gophper-wasm/php/p208.Fn13287
func Fn13287(*base.Module,int32,int32,int32)int32
//go:linkname Fn13293 github.com/mpyw/gophper-wasm/php/p203.Fn13293
func Fn13293(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn13301 github.com/mpyw/gophper-wasm/php/p166.Fn13301
func Fn13301(*base.Module,int32,int32)int32
//go:linkname Fn13303 github.com/mpyw/gophper-wasm/php/p163.Fn13303
func Fn13303(*base.Module,int32,int64,int32)int32
//go:linkname Fn13315 github.com/mpyw/gophper-wasm/php/p177.Fn13315
func Fn13315(*base.Module,int32)
//go:linkname Fn13319 github.com/mpyw/gophper-wasm/php/p150.Fn13319
func Fn13319(*base.Module,int32,int32,int32)
//go:linkname Fn13409 github.com/mpyw/gophper-wasm/php/p202.Fn13409
func Fn13409(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn13504 github.com/mpyw/gophper-wasm/php/p261.Fn13504
func Fn13504(*base.Module,int32,int32,int32)int32
//go:linkname Fn13577 github.com/mpyw/gophper-wasm/php/p257.Fn13577
func Fn13577(*base.Module,int32,int32,int32)
//go:linkname Fn13644 github.com/mpyw/gophper-wasm/php/p270.Fn13644
func Fn13644(*base.Module,int32)
//go:linkname Fn13646 github.com/mpyw/gophper-wasm/php/p162.Fn13646
func Fn13646(*base.Module,int32)
//go:linkname Fn13647 github.com/mpyw/gophper-wasm/php/p235.Fn13647
func Fn13647(*base.Module,int64)int32
//go:linkname Fn13649 github.com/mpyw/gophper-wasm/php/p178.Fn13649
func Fn13649(*base.Module,int32)int32
//go:linkname Fn13652 github.com/mpyw/gophper-wasm/php/p270.Fn13652
func Fn13652(*base.Module,float64)
//go:linkname Fn13653 github.com/mpyw/gophper-wasm/php/p270.Fn13653
func Fn13653(*base.Module,float64)
//go:linkname Fn13691 github.com/mpyw/gophper-wasm/php/p248.Fn13691
func Fn13691(*base.Module,int32,int32)int32
//go:linkname Fn13772 github.com/mpyw/gophper-wasm/php/p271.Fn13772
func Fn13772(*base.Module,int32)int64
//go:linkname Fn13787 github.com/mpyw/gophper-wasm/php/p59.Fn13787
func Fn13787(*base.Module,int32,int32)float64
//go:linkname Fn13802 github.com/mpyw/gophper-wasm/php/p269.Fn13802
func Fn13802(*base.Module,int32)
//go:linkname Fn13803 github.com/mpyw/gophper-wasm/php/p257.Fn13803
func Fn13803(*base.Module,int32)
//go:linkname Fn13850 github.com/mpyw/gophper-wasm/php/p252.Fn13850
func Fn13850(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn13864 github.com/mpyw/gophper-wasm/php/p271.Fn13864
func Fn13864(*base.Module,int32)int32
//go:linkname Fn13870 github.com/mpyw/gophper-wasm/php/p268.Fn13870
func Fn13870(*base.Module,int32,int32,int32)
//go:linkname Fn13876 github.com/mpyw/gophper-wasm/php/p249.Fn13876
func Fn13876(*base.Module,int32,int32,int32)
//go:linkname Fn13877 github.com/mpyw/gophper-wasm/php/p248.Fn13877
func Fn13877(*base.Module,int32,int32,int32)
//go:linkname Fn13878 github.com/mpyw/gophper-wasm/php/p261.Fn13878
func Fn13878(*base.Module,int32,int32)
//go:linkname Fn14037 github.com/mpyw/gophper-wasm/php/p265.Fn14037
func Fn14037(*base.Module,int32,int32,int32)int32
//go:linkname Fn14043 github.com/mpyw/gophper-wasm/php/p192.Fn14043
func Fn14043(*base.Module,int32,int32,int32)int32
//go:linkname Fn14051 github.com/mpyw/gophper-wasm/php/p181.Fn14051
func Fn14051(*base.Module,int32)int32
//go:linkname Fn14069 github.com/mpyw/gophper-wasm/php/p254.Fn14069
func Fn14069(*base.Module,int32,int64)int32
//go:linkname Fn14078 github.com/mpyw/gophper-wasm/php/p257.Fn14078
func Fn14078(*base.Module,int32,int32,int32)int32
//go:linkname Fn14094 github.com/mpyw/gophper-wasm/php/p246.Fn14094
func Fn14094(*base.Module,int32,int32)int32
//go:linkname Fn14104 github.com/mpyw/gophper-wasm/php/p262.Fn14104
func Fn14104(*base.Module,int32,int32)int32
//go:linkname Fn14308 github.com/mpyw/gophper-wasm/php/p74.Fn14308
func Fn14308(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn14309 github.com/mpyw/gophper-wasm/php/p181.Fn14309
func Fn14309(*base.Module,int32,int32)
//go:linkname Fn14322 github.com/mpyw/gophper-wasm/php/p266.Fn14322
func Fn14322(*base.Module,int32,int32)int32
//go:linkname Fn14331 github.com/mpyw/gophper-wasm/php/p262.Fn14331
func Fn14331(*base.Module,int64,int32)
//go:linkname Fn14437 github.com/mpyw/gophper-wasm/php/p261.Fn14437
func Fn14437(*base.Module,int32,int32)int32
//go:linkname Fn14444 github.com/mpyw/gophper-wasm/php/p265.Fn14444
func Fn14444(*base.Module,int32,int32)int32
//go:linkname Fn14467 github.com/mpyw/gophper-wasm/php/p158.Fn14467
func Fn14467(*base.Module,int32)int32
//go:linkname Fn14596 github.com/mpyw/gophper-wasm/php/p244.Fn14596
func Fn14596(*base.Module,int32,int32,int32)
//go:linkname Fn14609 github.com/mpyw/gophper-wasm/php/p174.Fn14609
func Fn14609(*base.Module,int32)
//go:linkname Fn14611 github.com/mpyw/gophper-wasm/php/p271.Fn14611
func Fn14611(*base.Module,int32,int32,int32,int32)
//go:linkname Fn14612 github.com/mpyw/gophper-wasm/php/p270.Fn14612
func Fn14612(*base.Module,int32,int32)
//go:linkname Fn14648 github.com/mpyw/gophper-wasm/php/p149.Fn14648
func Fn14648(*base.Module,int32,int32,int32)
//go:linkname Fn14650 github.com/mpyw/gophper-wasm/php/p244.Fn14650
func Fn14650(*base.Module,int32,int32,int32)
//go:linkname Fn14651 github.com/mpyw/gophper-wasm/php/p249.Fn14651
func Fn14651(*base.Module,int32,int32,int32)
//go:linkname Fn14668 github.com/mpyw/gophper-wasm/php/p260.Fn14668
func Fn14668(*base.Module,int32,int32,int32)
//go:linkname Fn14713 github.com/mpyw/gophper-wasm/php/p271.Fn14713
func Fn14713(*base.Module,int32)int32
//go:linkname Fn14773 github.com/mpyw/gophper-wasm/php/p221.Fn14773
func Fn14773(*base.Module,int32,int32)int32
//go:linkname Fn14778 github.com/mpyw/gophper-wasm/php/p270.Fn14778
func Fn14778(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn14991 github.com/mpyw/gophper-wasm/php/p122.Fn14991
func Fn14991(*base.Module,int32,int32,int32)int32
//go:linkname Fn14998 github.com/mpyw/gophper-wasm/php/p62.Fn14998
func Fn14998(*base.Module,int32,int32)int32
//go:linkname Fn15027 github.com/mpyw/gophper-wasm/php/p246.Fn15027
func Fn15027(*base.Module,int32,int32,int32)
//go:linkname Fn15035 github.com/mpyw/gophper-wasm/php/p243.Fn15035
func Fn15035(*base.Module,int32)int32
//go:linkname Fn15057 github.com/mpyw/gophper-wasm/php/p203.Fn15057
func Fn15057(*base.Module,int32,int32,int32)int32
//go:linkname Fn15062 github.com/mpyw/gophper-wasm/php/p246.Fn15062
func Fn15062(*base.Module,int32,int32)int32
//go:linkname Fn15072 github.com/mpyw/gophper-wasm/php/p265.Fn15072
func Fn15072(*base.Module,int32)int32
//go:linkname Fn15110 github.com/mpyw/gophper-wasm/php/p174.Fn15110
func Fn15110(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn15119 github.com/mpyw/gophper-wasm/php/p181.Fn15119
func Fn15119(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn15266 github.com/mpyw/gophper-wasm/php/p213.Fn15266
func Fn15266(*base.Module,int32,int32)int32
//go:linkname Fn15267 github.com/mpyw/gophper-wasm/php/p247.Fn15267
func Fn15267(*base.Module,int32,int32,int32)int32
//go:linkname Fn15273 github.com/mpyw/gophper-wasm/php/p258.Fn15273
func Fn15273(*base.Module,int32)
//go:linkname Fn15274 github.com/mpyw/gophper-wasm/php/p257.Fn15274
func Fn15274(*base.Module,int32,int32)
//go:linkname Fn15275 github.com/mpyw/gophper-wasm/php/p269.Fn15275
func Fn15275(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn15278 github.com/mpyw/gophper-wasm/php/p255.Fn15278
func Fn15278(*base.Module,int32,int32,int32)
//go:linkname Fn15280 github.com/mpyw/gophper-wasm/php/p238.Fn15280
func Fn15280(*base.Module,int32)int32
//go:linkname Fn15344 github.com/mpyw/gophper-wasm/php/p176.Fn15344
func Fn15344(*base.Module)
//go:linkname Fn15380 github.com/mpyw/gophper-wasm/php/p241.Fn15380
func Fn15380(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn15399 github.com/mpyw/gophper-wasm/php/p214.Fn15399
func Fn15399(*base.Module,int32,int32)int32
//go:linkname Fn15467 github.com/mpyw/gophper-wasm/php/p107.Fn15467
func Fn15467(*base.Module,int32,int32,int32)int32
//go:linkname Fn15549 github.com/mpyw/gophper-wasm/php/p246.Fn15549
func Fn15549(*base.Module,int32)int32
//go:linkname Fn15550 github.com/mpyw/gophper-wasm/php/p246.Fn15550
func Fn15550(*base.Module,int32)int32
//go:linkname Fn15577 github.com/mpyw/gophper-wasm/php/p263.Fn15577
func Fn15577(*base.Module,int32,int32)int32
//go:linkname Fn15578 github.com/mpyw/gophper-wasm/php/p261.Fn15578
func Fn15578(*base.Module,int32)int32
//go:linkname Fn15695 github.com/mpyw/gophper-wasm/php/p201.Fn15695
func Fn15695(*base.Module,int32)int32
//go:linkname Fn15707 github.com/mpyw/gophper-wasm/php/p256.Fn15707
func Fn15707(*base.Module,int32,int32,int32)
//go:linkname Fn16139 github.com/mpyw/gophper-wasm/php/p269.Fn16139
func Fn16139(*base.Module,int32,int32)
//go:linkname Fn16145 github.com/mpyw/gophper-wasm/php/p226.Fn16145
func Fn16145(*base.Module,int32,int32)
//go:linkname Fn16150 github.com/mpyw/gophper-wasm/php/p240.Fn16150
func Fn16150(*base.Module,int32)int32
//go:linkname Fn16161 github.com/mpyw/gophper-wasm/php/p213.Fn16161
func Fn16161(*base.Module,int32,int32)int32
//go:linkname Fn16163 github.com/mpyw/gophper-wasm/php/p262.Fn16163
func Fn16163(*base.Module,int32)int32
//go:linkname Fn16316 github.com/mpyw/gophper-wasm/php/p255.Fn16316
func Fn16316(*base.Module,int32,int32,int32)int32
//go:linkname Fn16673 github.com/mpyw/gophper-wasm/php/p129.Fn16673
func Fn16673(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn16699 github.com/mpyw/gophper-wasm/php/p270.Fn16699
func Fn16699(*base.Module,int32,int32,int32)
//go:linkname Fn17237 github.com/mpyw/gophper-wasm/php/p270.Fn17237
func Fn17237(*base.Module,int32,int32,int32)int32
//go:linkname Fn17281 github.com/mpyw/gophper-wasm/php/p269.Fn17281
func Fn17281(*base.Module,int32)int32
//go:linkname Fn17285 github.com/mpyw/gophper-wasm/php/p220.Fn17285
func Fn17285(*base.Module,int32)
//go:linkname Fn17286 github.com/mpyw/gophper-wasm/php/p240.Fn17286
func Fn17286(*base.Module,int32)
//go:linkname Fn17288 github.com/mpyw/gophper-wasm/php/p171.Fn17288
func Fn17288(*base.Module,int32)int32
//go:linkname Fn17304 github.com/mpyw/gophper-wasm/php/p230.Fn17304
func Fn17304(*base.Module,int32)int32
//go:linkname Fn17307 github.com/mpyw/gophper-wasm/php/p263.Fn17307
func Fn17307(*base.Module,int32)
//go:linkname Fn17308 github.com/mpyw/gophper-wasm/php/p271.Fn17308
func Fn17308(*base.Module)int32
//go:linkname Fn17351 github.com/mpyw/gophper-wasm/php/p203.Fn17351
func Fn17351(*base.Module,int32,int32,int32)int32
//go:linkname Fn17364 github.com/mpyw/gophper-wasm/php/p256.Fn17364
func Fn17364(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn17381 github.com/mpyw/gophper-wasm/php/p272.Fn17381
func Fn17381(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn17402 github.com/mpyw/gophper-wasm/php/p233.Fn17402
func Fn17402(*base.Module,int32,int32)int32
//go:linkname Fn17705 github.com/mpyw/gophper-wasm/php/p271.Fn17705
func Fn17705(*base.Module,int32)
//go:linkname Fn17706 github.com/mpyw/gophper-wasm/php/p247.Fn17706
func Fn17706(*base.Module,int32,int32,int32)int32
//go:linkname Fn17928 github.com/mpyw/gophper-wasm/php/p74.Fn17928
func Fn17928(*base.Module)
//go:linkname Fn17929 github.com/mpyw/gophper-wasm/php/p74.Fn17929
func Fn17929(*base.Module,int32,int32,int32)
//go:linkname Fn17930 github.com/mpyw/gophper-wasm/php/p74.Fn17930
func Fn17930(*base.Module,int32,int32,int32,int32)
//go:linkname Fn18029 github.com/mpyw/gophper-wasm/php/p271.Fn18029
func Fn18029(*base.Module)int32
//go:linkname Fn18031 github.com/mpyw/gophper-wasm/php/p158.Fn18031
func Fn18031(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn18045 github.com/mpyw/gophper-wasm/php/p125.Fn18045
func Fn18045(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn18072 github.com/mpyw/gophper-wasm/php/p267.Fn18072
func Fn18072(*base.Module,int32,int32)int32
//go:linkname Fn18080 github.com/mpyw/gophper-wasm/php/p271.Fn18080
func Fn18080(*base.Module,int32)int32
//go:linkname Fn18104 github.com/mpyw/gophper-wasm/php/p229.Fn18104
func Fn18104(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn18458 github.com/mpyw/gophper-wasm/php/p253.Fn18458
func Fn18458(*base.Module,int32)int32
//go:linkname Fn18462 github.com/mpyw/gophper-wasm/php/p263.Fn18462
func Fn18462(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn18468 github.com/mpyw/gophper-wasm/php/p271.Fn18468
func Fn18468(*base.Module,int32,int32,int32)int32
//go:linkname Fn18470 github.com/mpyw/gophper-wasm/php/p267.Fn18470
func Fn18470(*base.Module,int32)
//go:linkname Fn18600 github.com/mpyw/gophper-wasm/php/p259.Fn18600
func Fn18600(*base.Module,int32)int32
//go:linkname Fn18622 github.com/mpyw/gophper-wasm/php/p261.Fn18622
func Fn18622(*base.Module,int32)
//go:linkname Fn18625 github.com/mpyw/gophper-wasm/php/p272.Fn18625
func Fn18625(*base.Module,int32)int32
//go:linkname Fn18648 github.com/mpyw/gophper-wasm/php/p273.Fn18648
func Fn18648(*base.Module,int32)int32
//go:linkname Fn18650 github.com/mpyw/gophper-wasm/php/p221.Fn18650
func Fn18650(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn18778 github.com/mpyw/gophper-wasm/php/p272.Fn18778
func Fn18778(*base.Module,int32)int32
//go:linkname Fn18826 github.com/mpyw/gophper-wasm/php/p74.Fn18826
func Fn18826(*base.Module,int32,int32,int32)int32
//go:linkname Fn18829 github.com/mpyw/gophper-wasm/php/p267.Fn18829
func Fn18829(*base.Module,int32,int32,int32)
//go:linkname Fn18831 github.com/mpyw/gophper-wasm/php/p265.Fn18831
func Fn18831(*base.Module,int32,int32,int32,int32)
//go:linkname Fn18855 github.com/mpyw/gophper-wasm/php/p270.Fn18855
func Fn18855(*base.Module,int32,int32,int32)int32
//go:linkname Fn18860 github.com/mpyw/gophper-wasm/php/p271.Fn18860
func Fn18860(*base.Module,int32)int32
//go:linkname Fn18868 github.com/mpyw/gophper-wasm/php/p268.Fn18868
func Fn18868(*base.Module,int32)int32
//go:linkname Fn18895 github.com/mpyw/gophper-wasm/php/p193.Fn18895
func Fn18895(*base.Module,int32,int32)int32
//go:linkname Fn18902 github.com/mpyw/gophper-wasm/php/p211.Fn18902
func Fn18902(*base.Module,int32,int32)int32
//go:linkname Fn18914 github.com/mpyw/gophper-wasm/php/p270.Fn18914
func Fn18914(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn18915 github.com/mpyw/gophper-wasm/php/p267.Fn18915
func Fn18915(*base.Module,int32,int32)int32
//go:linkname Fn18917 github.com/mpyw/gophper-wasm/php/p267.Fn18917
func Fn18917(*base.Module,int32,int32,int32)int32
//go:linkname Fn18927 github.com/mpyw/gophper-wasm/php/p250.Fn18927
func Fn18927(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn19018 github.com/mpyw/gophper-wasm/php/p74.Fn19018
func Fn19018(*base.Module,int32,int64,int32)int32
//go:linkname Fn19357 github.com/mpyw/gophper-wasm/php/p268.Fn19357
func Fn19357(*base.Module,int32)
//go:linkname Fn19358 github.com/mpyw/gophper-wasm/php/p179.Fn19358
func Fn19358(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn20070 github.com/mpyw/gophper-wasm/php/p264.Fn20070
func Fn20070(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn21663 github.com/mpyw/gophper-wasm/php/p256.Fn21663
func Fn21663(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn21666 github.com/mpyw/gophper-wasm/php/p241.Fn21666
func Fn21666(*base.Module,int32,int32,int32)int32
//go:linkname Fn21668 github.com/mpyw/gophper-wasm/php/p273.Fn21668
func Fn21668(*base.Module,int32)int32
//go:linkname Fn21669 github.com/mpyw/gophper-wasm/php/p263.Fn21669
func Fn21669(*base.Module,int32)int32
//go:linkname Fn22852 github.com/mpyw/gophper-wasm/php/p261.Fn22852
func Fn22852(*base.Module,int32,int32)
//go:linkname Fn22859 github.com/mpyw/gophper-wasm/php/p226.Fn22859
func Fn22859(*base.Module,int64)int32
//go:linkname Fn22872 github.com/mpyw/gophper-wasm/php/p25.Fn22872
func Fn22872(*base.Module,int32,int64)int32
//go:linkname Fn22873 github.com/mpyw/gophper-wasm/php/p25.Fn22873
func Fn22873(*base.Module,int32,int32,int64)int32
//go:linkname Fn23227 github.com/mpyw/gophper-wasm/php/p146.Fn23227
func Fn23227(*base.Module,int32,int32)
//go:linkname Fn23456 github.com/mpyw/gophper-wasm/php/p247.Fn23456
func Fn23456(*base.Module,int32,int32,int32)int32
//go:linkname Fn23462 github.com/mpyw/gophper-wasm/php/p132.Fn23462
func Fn23462(*base.Module,int32,int32)int32
//go:linkname Fn24486 github.com/mpyw/gophper-wasm/php/p257.Fn24486
func Fn24486(*base.Module,int32,int32,int32)
//go:linkname Fn24489 github.com/mpyw/gophper-wasm/php/p265.Fn24489
func Fn24489(*base.Module,int32,int32,int32)
//go:linkname Fn24618 github.com/mpyw/gophper-wasm/php/p159.Fn24618
func Fn24618(*base.Module,int32,int32,int32)int32
//go:linkname Fn24619 github.com/mpyw/gophper-wasm/php/p212.Fn24619
func Fn24619(*base.Module,int32,int32)int32
//go:linkname Fn24725 github.com/mpyw/gophper-wasm/php/p76.Fn24725
func Fn24725(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn24812 github.com/mpyw/gophper-wasm/php/p268.Fn24812
func Fn24812(*base.Module,int32,int32)
//go:linkname Fn24849 github.com/mpyw/gophper-wasm/php/p191.Fn24849
func Fn24849(*base.Module,int32,int32,int32)int32
//go:linkname Fn24986 github.com/mpyw/gophper-wasm/php/p244.Fn24986
func Fn24986(*base.Module,int32,int32,int64)int32
//go:linkname Fn25038 github.com/mpyw/gophper-wasm/php/p271.Fn25038
func Fn25038(*base.Module,int32)int64
//go:linkname Fn25400 github.com/mpyw/gophper-wasm/php/p132.Fn25400
func Fn25400(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn25468 github.com/mpyw/gophper-wasm/php/p273.Fn25468
func Fn25468(*base.Module,int32)int32
//go:linkname Fn25527 github.com/mpyw/gophper-wasm/php/p271.Fn25527
func Fn25527(*base.Module,int32,int32)int32
//go:linkname Fn25598 github.com/mpyw/gophper-wasm/php/p23.Fn25598
func Fn25598(*base.Module,int32,int32,int32)int32
//go:linkname Fn25714 github.com/mpyw/gophper-wasm/php/p259.Fn25714
func Fn25714(*base.Module,int32,int32,int32)int32
//go:linkname Fn25725 github.com/mpyw/gophper-wasm/php/p271.Fn25725
func Fn25725(*base.Module,int32,int32)int32
//go:linkname Fn25763 github.com/mpyw/gophper-wasm/php/p23.Fn25763
func Fn25763(*base.Module,int32)int32
//go:linkname Fn25816 github.com/mpyw/gophper-wasm/php/p264.Fn25816
func Fn25816(*base.Module,int32,int32)
//go:linkname Fn25824 github.com/mpyw/gophper-wasm/php/p267.Fn25824
func Fn25824(*base.Module,int32,int32)
//go:linkname Fn25827 github.com/mpyw/gophper-wasm/php/p267.Fn25827
func Fn25827(*base.Module,int32,int32)int32
//go:linkname Fn25836 github.com/mpyw/gophper-wasm/php/p267.Fn25836
func Fn25836(*base.Module,int32,int32,int32)
//go:linkname Fn25846 github.com/mpyw/gophper-wasm/php/p229.Fn25846
func Fn25846(*base.Module,int32,int32,int32)int32
//go:linkname Fn25873 github.com/mpyw/gophper-wasm/php/p214.Fn25873
func Fn25873(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn25890 github.com/mpyw/gophper-wasm/php/p182.Fn25890
func Fn25890(*base.Module,int32,int32,int32)int32
//go:linkname Fn26194 github.com/mpyw/gophper-wasm/php/p206.Fn26194
func Fn26194(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn27029 github.com/mpyw/gophper-wasm/php/p264.Fn27029
func Fn27029(*base.Module,int32,int32,int32)int32
//go:linkname Fn28608 github.com/mpyw/gophper-wasm/php/p270.Fn28608
func Fn28608(*base.Module,int32)int32
//go:linkname Fn29264 github.com/mpyw/gophper-wasm/php/p268.Fn29264
func Fn29264(*base.Module,int32,int32,int32)int32
//go:linkname Fn29492 github.com/mpyw/gophper-wasm/php/p124.Fn29492
func Fn29492(*base.Module,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn30018 github.com/mpyw/gophper-wasm/php/p182.Fn30018
func Fn30018(*base.Module,int32,int32)float64
//go:linkname Fn30262 github.com/mpyw/gophper-wasm/php/p181.Fn30262
func Fn30262(*base.Module,int32,int32)int32
//go:linkname Fn30746 github.com/mpyw/gophper-wasm/php/p272.Fn30746
func Fn30746(*base.Module,int32,int32)
//go:linkname Fn30802 github.com/mpyw/gophper-wasm/php/p251.Fn30802
func Fn30802(*base.Module,int32,int32)int32
//go:linkname Fn30803 github.com/mpyw/gophper-wasm/php/p265.Fn30803
func Fn30803(*base.Module,int32,int32)int32
//go:linkname Fn31500 github.com/mpyw/gophper-wasm/php/p255.Fn31500
func Fn31500(*base.Module,int32,int32)
//go:linkname Fn31502 github.com/mpyw/gophper-wasm/php/p232.Fn31502
func Fn31502(*base.Module,int32,int32)int32
//go:linkname Fn31503 github.com/mpyw/gophper-wasm/php/p229.Fn31503
func Fn31503(*base.Module,int32,int32)int32
//go:linkname Fn31504 github.com/mpyw/gophper-wasm/php/p248.Fn31504
func Fn31504(*base.Module,int32,int32)int32
//go:linkname Fn31515 github.com/mpyw/gophper-wasm/php/p121.Fn31515
func Fn31515(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn31583 github.com/mpyw/gophper-wasm/php/p239.Fn31583
func Fn31583(*base.Module,int32,int32)
//go:linkname Fn31597 github.com/mpyw/gophper-wasm/php/p265.Fn31597
func Fn31597(*base.Module,int32)
//go:linkname Fn31610 github.com/mpyw/gophper-wasm/php/p267.Fn31610
func Fn31610(*base.Module,int32,int32)int32
//go:linkname Fn31638 github.com/mpyw/gophper-wasm/php/p201.Fn31638
func Fn31638(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn32157 github.com/mpyw/gophper-wasm/php/p233.Fn32157
func Fn32157(*base.Module,int32,int32)int32
//go:linkname Fn33034 github.com/mpyw/gophper-wasm/php/p267.Fn33034
func Fn33034(*base.Module,int32)int32
//go:linkname Fn33062 github.com/mpyw/gophper-wasm/php/p162.Fn33062
func Fn33062(*base.Module,int32,int32)int64
//go:linkname Fn33358 github.com/mpyw/gophper-wasm/php/p50.Fn33358
func Fn33358(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn33382 github.com/mpyw/gophper-wasm/php/p198.Fn33382
func Fn33382(*base.Module,int32,int32,int32)
//go:linkname Fn33402 github.com/mpyw/gophper-wasm/php/p226.Fn33402
func Fn33402(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn33742 github.com/mpyw/gophper-wasm/php/p272.Fn33742
func Fn33742(*base.Module,int32)
//go:linkname Fn33929 github.com/mpyw/gophper-wasm/php/p271.Fn33929
func Fn33929(*base.Module,int32)int32
//go:linkname Fn34270 github.com/mpyw/gophper-wasm/php/p223.Fn34270
func Fn34270(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn34280 github.com/mpyw/gophper-wasm/php/p266.Fn34280
func Fn34280(*base.Module,int32)
//go:linkname Fn34399 github.com/mpyw/gophper-wasm/php/p6.Fn34399
func Fn34399(*base.Module,int32)int32
//go:linkname Fn34404 github.com/mpyw/gophper-wasm/php/p263.Fn34404
func Fn34404(*base.Module,int32,int32)
//go:linkname Fn34547 github.com/mpyw/gophper-wasm/php/p202.Fn34547
func Fn34547(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn34548 github.com/mpyw/gophper-wasm/php/p139.Fn34548
func Fn34548(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn34549 github.com/mpyw/gophper-wasm/php/p214.Fn34549
func Fn34549(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn34550 github.com/mpyw/gophper-wasm/php/p237.Fn34550
func Fn34550(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn35245 github.com/mpyw/gophper-wasm/php/p238.Fn35245
func Fn35245(*base.Module,int32)
//go:linkname Fn35508 github.com/mpyw/gophper-wasm/php/p167.Fn35508
func Fn35508(*base.Module,int32,int32,int32)int32
//go:linkname Fn35641 github.com/mpyw/gophper-wasm/php/p256.Fn35641
func Fn35641(*base.Module,int32)
//go:linkname Fn35658 github.com/mpyw/gophper-wasm/php/p6.Fn35658
func Fn35658(*base.Module,int32,int32,int32)int32
//go:linkname Fn35659 github.com/mpyw/gophper-wasm/php/p245.Fn35659
func Fn35659(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn36614 github.com/mpyw/gophper-wasm/php/p239.Fn36614
func Fn36614(*base.Module,int32)
//go:linkname Fn36628 github.com/mpyw/gophper-wasm/php/p245.Fn36628
func Fn36628(*base.Module,int32)
//go:linkname Fn36635 github.com/mpyw/gophper-wasm/php/p273.Fn36635
func Fn36635(*base.Module,int32,int32)int32
//go:linkname Fn36646 github.com/mpyw/gophper-wasm/php/p269.Fn36646
func Fn36646(*base.Module,int32)int32
//go:linkname Fn36648 github.com/mpyw/gophper-wasm/php/p148.Fn36648
func Fn36648(*base.Module,int32)int32
//go:linkname Fn36658 github.com/mpyw/gophper-wasm/php/p267.Fn36658
func Fn36658(*base.Module,int32)int32
//go:linkname Fn36676 github.com/mpyw/gophper-wasm/php/p265.Fn36676
func Fn36676(*base.Module,int32,int32)int32
//go:linkname Fn36678 github.com/mpyw/gophper-wasm/php/p271.Fn36678
func Fn36678(*base.Module,int32)int32
//go:linkname Fn37036 github.com/mpyw/gophper-wasm/php/p268.Fn37036
func Fn37036(*base.Module)
//go:linkname Fn37099 github.com/mpyw/gophper-wasm/php/p235.Fn37099
func Fn37099(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn37140 github.com/mpyw/gophper-wasm/php/p258.Fn37140
func Fn37140(*base.Module,int32)int32
//go:linkname Fn37735 github.com/mpyw/gophper-wasm/php/p236.Fn37735
func Fn37735(*base.Module,int32)int32
//go:linkname Fn37744 github.com/mpyw/gophper-wasm/php/p271.Fn37744
func Fn37744(*base.Module,int32)int32
//go:linkname Fn37763 github.com/mpyw/gophper-wasm/php/p272.Fn37763
func Fn37763(*base.Module)
//go:linkname Fn37794 github.com/mpyw/gophper-wasm/php/p146.Fn37794
func Fn37794(*base.Module,int32,int32)int32
//go:linkname Fn37828 github.com/mpyw/gophper-wasm/php/p273.Fn37828
func Fn37828(*base.Module,int32)int32
//go:linkname Fn37835 github.com/mpyw/gophper-wasm/php/p271.Fn37835
func Fn37835(*base.Module,int32)int32
//go:linkname Fn37836 github.com/mpyw/gophper-wasm/php/p269.Fn37836
func Fn37836(*base.Module,int32)int32
//go:linkname Fn37837 github.com/mpyw/gophper-wasm/php/p272.Fn37837
func Fn37837(*base.Module,int32)int32
//go:linkname Fn37838 github.com/mpyw/gophper-wasm/php/p272.Fn37838
func Fn37838(*base.Module,int32)int32
//go:linkname Fn37840 github.com/mpyw/gophper-wasm/php/p273.Fn37840
func Fn37840(*base.Module,int32)int32
//go:linkname Fn37842 github.com/mpyw/gophper-wasm/php/p273.Fn37842
func Fn37842(*base.Module,int32)int32
//go:linkname Fn37851 github.com/mpyw/gophper-wasm/php/p184.Fn37851
func Fn37851(*base.Module,int32,int32)int32
//go:linkname Fn37884 github.com/mpyw/gophper-wasm/php/p192.Fn37884
func Fn37884(*base.Module,float64)float64
//go:linkname Fn37907 github.com/mpyw/gophper-wasm/php/p266.Fn37907
func Fn37907(*base.Module,int32)int32
//go:linkname Fn37908 github.com/mpyw/gophper-wasm/php/p264.Fn37908
func Fn37908(*base.Module,int32)int32
//go:linkname Fn37915 github.com/mpyw/gophper-wasm/php/p231.Fn37915
func Fn37915(*base.Module,int32,int32)int32
//go:linkname Fn37920 github.com/mpyw/gophper-wasm/php/p226.Fn37920
func Fn37920(*base.Module,int32)int32
//go:linkname Fn37921 github.com/mpyw/gophper-wasm/php/p270.Fn37921
func Fn37921(*base.Module,int32)
//go:linkname Fn37923 github.com/mpyw/gophper-wasm/php/p24.Fn37923
func Fn37923(*base.Module,int32)int32
//go:linkname Fn37934 github.com/mpyw/gophper-wasm/php/p253.Fn37934
func Fn37934(*base.Module,int32,int32)int32
//go:linkname Fn37958 github.com/mpyw/gophper-wasm/php/p270.Fn37958
func Fn37958(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn37970 github.com/mpyw/gophper-wasm/php/p261.Fn37970
func Fn37970(*base.Module,int32,int32,int32,int32,int32)int32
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
//go:linkname Fn38000 github.com/mpyw/gophper-wasm/php/p96.Fn38000
func Fn38000(*base.Module,int32,int32,int32)int32
//go:linkname Fn38005 github.com/mpyw/gophper-wasm/php/p247.Fn38005
func Fn38005(*base.Module,int32,int32)int32
//go:linkname Fn38022 github.com/mpyw/gophper-wasm/php/p67.Fn38022
func Fn38022(*base.Module,int32)int32
//go:linkname Fn38023 github.com/mpyw/gophper-wasm/php/p130.Fn38023
func Fn38023(*base.Module,int32)
//go:linkname Fn38025 github.com/mpyw/gophper-wasm/php/p155.Fn38025
func Fn38025(*base.Module,int32,int32)int32
