//go:build !arm64 && !amd64

package p64

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "unsafe"
)
//go:linkname Fn629 github.com/mpyw/gophper-wasm/php/p3.Fn629
func Fn629(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn648 github.com/mpyw/gophper-wasm/php/p193.Fn648
func Fn648(*base.Module, int32, int32) int32
//go:linkname Fn649 github.com/mpyw/gophper-wasm/php/p187.Fn649
func Fn649(*base.Module, int32, int32) int32
//go:linkname Fn650 github.com/mpyw/gophper-wasm/php/p194.Fn650
func Fn650(*base.Module, int32)
//go:linkname Fn1159 github.com/mpyw/gophper-wasm/php/p183.Fn1159
func Fn1159(*base.Module, int32, int32) int32
//go:linkname Fn1363 github.com/mpyw/gophper-wasm/php/p189.Fn1363
func Fn1363(*base.Module, int32, int32)
//go:linkname Fn1365 github.com/mpyw/gophper-wasm/php/p176.Fn1365
func Fn1365(*base.Module, int32)
//go:linkname Fn1727 github.com/mpyw/gophper-wasm/php/p169.Fn1727
func Fn1727(*base.Module, int32, int32, int32)
//go:linkname Fn1739 github.com/mpyw/gophper-wasm/php/p117.Fn1739
func Fn1739(*base.Module, int32, int64)
//go:linkname Fn1761 github.com/mpyw/gophper-wasm/php/p175.Fn1761
func Fn1761(*base.Module, int32, int32, int32)
//go:linkname Fn1762 github.com/mpyw/gophper-wasm/php/p173.Fn1762
func Fn1762(*base.Module, int32, int32, int32)
//go:linkname Fn1774 github.com/mpyw/gophper-wasm/php/p188.Fn1774
func Fn1774(*base.Module, int32, int32, int32) int32
//go:linkname Fn6481 github.com/mpyw/gophper-wasm/php/p175.Fn6481
func Fn6481(*base.Module, int32)
//go:linkname Fn7859 github.com/mpyw/gophper-wasm/php/p152.Fn7859
func Fn7859(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8272 github.com/mpyw/gophper-wasm/php/p150.Fn8272
func Fn8272(*base.Module, int32, int32)
//go:linkname Fn8508 github.com/mpyw/gophper-wasm/php/p148.Fn8508
func Fn8508(*base.Module, int32, int32, int32, int64, int64, int32, int32) int32
//go:linkname Fn8912 github.com/mpyw/gophper-wasm/php/p195.Fn8912
func Fn8912(*base.Module, int32) int32
//go:linkname Fn8929 github.com/mpyw/gophper-wasm/php/p45.Fn8929
func Fn8929(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9004 github.com/mpyw/gophper-wasm/php/p192.Fn9004
func Fn9004(*base.Module, int32, int32)
//go:linkname Fn9044 github.com/mpyw/gophper-wasm/php/p134.Fn9044
func Fn9044(*base.Module, int32, int32, int32) int32
//go:linkname Fn9070 github.com/mpyw/gophper-wasm/php/p126.Fn9070
func Fn9070(*base.Module, int32, int32)
//go:linkname Fn9097 github.com/mpyw/gophper-wasm/php/p149.Fn9097
func Fn9097(*base.Module)
//go:linkname Fn9100 github.com/mpyw/gophper-wasm/php/p192.Fn9100
func Fn9100(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9116 github.com/mpyw/gophper-wasm/php/p194.Fn9116
func Fn9116(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9278 github.com/mpyw/gophper-wasm/php/p158.Fn9278
func Fn9278(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9443 github.com/mpyw/gophper-wasm/php/p89.Fn9443
func Fn9443(*base.Module, int32)
//go:linkname Fn9465 github.com/mpyw/gophper-wasm/php/p179.Fn9465
func Fn9465(*base.Module) int32
//go:linkname Fn9468 github.com/mpyw/gophper-wasm/php/p179.Fn9468
func Fn9468(*base.Module) int32
//go:linkname Fn9482 github.com/mpyw/gophper-wasm/php/p185.Fn9482
func Fn9482(*base.Module, int32) int32
//go:linkname Fn9490 github.com/mpyw/gophper-wasm/php/p164.Fn9490
func Fn9490(*base.Module, int32) int32
//go:linkname Fn9493 github.com/mpyw/gophper-wasm/php/p188.Fn9493
func Fn9493(*base.Module, int32, int32, int32) int32
//go:linkname Fn9498 github.com/mpyw/gophper-wasm/php/p187.Fn9498
func Fn9498(*base.Module, int32, int32) int32
//go:linkname Fn9529 github.com/mpyw/gophper-wasm/php/p179.Fn9529
func Fn9529(*base.Module, int32, int32)
//go:linkname Fn9530 github.com/mpyw/gophper-wasm/php/p163.Fn9530
func Fn9530(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9537 github.com/mpyw/gophper-wasm/php/p191.Fn9537
func Fn9537(*base.Module, int32, int32, int32)
//go:linkname Fn9538 github.com/mpyw/gophper-wasm/php/p191.Fn9538
func Fn9538(*base.Module, int32, int32, int32)
//go:linkname Fn9541 github.com/mpyw/gophper-wasm/php/p191.Fn9541
func Fn9541(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9543 github.com/mpyw/gophper-wasm/php/p195.Fn9543
func Fn9543(*base.Module, int32)
//go:linkname Fn9547 github.com/mpyw/gophper-wasm/php/p193.Fn9547
func Fn9547(*base.Module, int32, int32) int32
//go:linkname Fn9553 github.com/mpyw/gophper-wasm/php/p193.Fn9553
func Fn9553(*base.Module, int32, int32, int32) int32
//go:linkname Fn9565 github.com/mpyw/gophper-wasm/php/p194.Fn9565
func Fn9565(*base.Module, int32, int32, int32) int32
//go:linkname Fn9597 github.com/mpyw/gophper-wasm/php/p186.Fn9597
func Fn9597(*base.Module, int32, int32)
//go:linkname Fn9858 github.com/mpyw/gophper-wasm/php/p169.Fn9858
func Fn9858(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9987 github.com/mpyw/gophper-wasm/php/p182.Fn9987
func Fn9987(*base.Module, int32, int32, int32) int32
//go:linkname Fn10008 github.com/mpyw/gophper-wasm/php/p189.Fn10008
func Fn10008(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn10033 github.com/mpyw/gophper-wasm/php/p191.Fn10033
func Fn10033(*base.Module) int32
//go:linkname Fn10039 github.com/mpyw/gophper-wasm/php/p174.Fn10039
func Fn10039(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn10049 github.com/mpyw/gophper-wasm/php/p194.Fn10049
func Fn10049(*base.Module, int32)
//go:linkname Fn10067 github.com/mpyw/gophper-wasm/php/p192.Fn10067
func Fn10067(*base.Module, int32)
//go:linkname Fn10071 github.com/mpyw/gophper-wasm/php/p177.Fn10071
func Fn10071(*base.Module, int32, int32)
//go:linkname Fn10072 github.com/mpyw/gophper-wasm/php/p184.Fn10072
func Fn10072(*base.Module, int32, int32, int32) int32
//go:linkname Fn10099 github.com/mpyw/gophper-wasm/php/p195.Fn10099
func Fn10099(*base.Module, int32)
//go:linkname Fn10107 github.com/mpyw/gophper-wasm/php/p163.Fn10107
func Fn10107(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn10119 github.com/mpyw/gophper-wasm/php/p108.Fn10119
func Fn10119(*base.Module, int32, int32, int32) int32
//go:linkname Fn10124 github.com/mpyw/gophper-wasm/php/p121.Fn10124
func Fn10124(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn11215 github.com/mpyw/gophper-wasm/php/p123.Fn11215
func Fn11215(*base.Module, int32)
//go:linkname Fn11258 github.com/mpyw/gophper-wasm/php/p152.Fn11258
func Fn11258(*base.Module, int32, int32, int32) int32
//go:linkname Fn11260 github.com/mpyw/gophper-wasm/php/p181.Fn11260
func Fn11260(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11261 github.com/mpyw/gophper-wasm/php/p191.Fn11261
func Fn11261(*base.Module) int32
//go:linkname Fn11264 github.com/mpyw/gophper-wasm/php/p157.Fn11264
func Fn11264(*base.Module, int32) int32
//go:linkname Fn11276 github.com/mpyw/gophper-wasm/php/p153.Fn11276
func Fn11276(*base.Module, int32)
//go:linkname Fn11286 github.com/mpyw/gophper-wasm/php/p36.Fn11286
func Fn11286(*base.Module, int32) int32
//go:linkname Fn11292 github.com/mpyw/gophper-wasm/php/p173.Fn11292
func Fn11292(*base.Module, int32, int32, int32) int32
//go:linkname Fn11293 github.com/mpyw/gophper-wasm/php/p133.Fn11293
func Fn11293(*base.Module, int32, int32, int32) int32
//go:linkname Fn11310 github.com/mpyw/gophper-wasm/php/p113.Fn11310
func Fn11310(*base.Module, int32, int32, int32) int32
//go:linkname Fn11320 github.com/mpyw/gophper-wasm/php/p96.Fn11320
func Fn11320(*base.Module, int32)
//go:linkname Fn11322 github.com/mpyw/gophper-wasm/php/p122.Fn11322
func Fn11322(*base.Module, int32)
//go:linkname Fn11331 github.com/mpyw/gophper-wasm/php/p180.Fn11331
func Fn11331(*base.Module, int32, int32) int32
//go:linkname Fn11333 github.com/mpyw/gophper-wasm/php/p186.Fn11333
func Fn11333(*base.Module, int32, int32) int32
//go:linkname Fn11467 github.com/mpyw/gophper-wasm/php/p194.Fn11467
func Fn11467(*base.Module, int32)
//go:linkname Fn11497 github.com/mpyw/gophper-wasm/php/p21.Fn11497
func Fn11497(*base.Module, int32) int32
//go:linkname Fn11500 github.com/mpyw/gophper-wasm/php/p70.Fn11500
func Fn11500(*base.Module, int32) int32
//go:linkname Fn11515 github.com/mpyw/gophper-wasm/php/p194.Fn11515
func Fn11515(*base.Module)
//go:linkname Fn11521 github.com/mpyw/gophper-wasm/php/p194.Fn11521
func Fn11521(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11526 github.com/mpyw/gophper-wasm/php/p192.Fn11526
func Fn11526(*base.Module, int32, int32)
//go:linkname Fn11544 github.com/mpyw/gophper-wasm/php/p194.Fn11544
func Fn11544(*base.Module, int32) int32
//go:linkname Fn11549 github.com/mpyw/gophper-wasm/php/p195.Fn11549
func Fn11549(*base.Module)
//go:linkname Fn11551 github.com/mpyw/gophper-wasm/php/p190.Fn11551
func Fn11551(*base.Module, int32, int32) int32
//go:linkname Fn11552 github.com/mpyw/gophper-wasm/php/p192.Fn11552
func Fn11552(*base.Module, int32, int32, int32)
//go:linkname Fn11555 github.com/mpyw/gophper-wasm/php/p145.Fn11555
func Fn11555(*base.Module, int32, int32) int32
//go:linkname Fn11561 github.com/mpyw/gophper-wasm/php/p169.Fn11561
func Fn11561(*base.Module, int32, int32)
//go:linkname Fn11565 github.com/mpyw/gophper-wasm/php/p193.Fn11565
func Fn11565(*base.Module, int32, int32)
//go:linkname Fn11566 github.com/mpyw/gophper-wasm/php/p183.Fn11566
func Fn11566(*base.Module, int32, int32) int32
//go:linkname Fn11600 github.com/mpyw/gophper-wasm/php/p166.Fn11600
func Fn11600(*base.Module, int32)
//go:linkname Fn11608 github.com/mpyw/gophper-wasm/php/p106.Fn11608
func Fn11608(*base.Module, int32, int32)
//go:linkname Fn11639 github.com/mpyw/gophper-wasm/php/p194.Fn11639
func Fn11639(*base.Module, int32, int32) int32
//go:linkname Fn11642 github.com/mpyw/gophper-wasm/php/p127.Fn11642
func Fn11642(*base.Module, int32, int32) int32
//go:linkname Fn11655 github.com/mpyw/gophper-wasm/php/p124.Fn11655
func Fn11655(*base.Module, int32) int32
//go:linkname Fn11753 github.com/mpyw/gophper-wasm/php/p92.Fn11753
func Fn11753(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11774 github.com/mpyw/gophper-wasm/php/p195.Fn11774
func Fn11774(*base.Module, int32) int32
//go:linkname Fn11787 github.com/mpyw/gophper-wasm/php/p189.Fn11787
func Fn11787(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn11804 github.com/mpyw/gophper-wasm/php/p193.Fn11804
func Fn11804(*base.Module, int32)
//go:linkname Fn11805 github.com/mpyw/gophper-wasm/php/p185.Fn11805
func Fn11805(*base.Module, int32)
//go:linkname Fn11852 github.com/mpyw/gophper-wasm/php/p182.Fn11852
func Fn11852(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn11872 github.com/mpyw/gophper-wasm/php/p192.Fn11872
func Fn11872(*base.Module, int32, int32, int32)
//go:linkname Fn11878 github.com/mpyw/gophper-wasm/php/p178.Fn11878
func Fn11878(*base.Module, int32, int32, int32)
//go:linkname Fn11880 github.com/mpyw/gophper-wasm/php/p187.Fn11880
func Fn11880(*base.Module, int32, int32)
//go:linkname Fn11882 github.com/mpyw/gophper-wasm/php/p187.Fn11882
func Fn11882(*base.Module, int32, int32)
//go:linkname Fn12073 github.com/mpyw/gophper-wasm/php/p188.Fn12073
func Fn12073(*base.Module, int32, int32) int32
//go:linkname Fn12165 github.com/mpyw/gophper-wasm/php/p194.Fn12165
func Fn12165(*base.Module, int32, int32)
//go:linkname Fn12218 github.com/mpyw/gophper-wasm/php/p184.Fn12218
func Fn12218(*base.Module) int32
//go:linkname Fn12220 github.com/mpyw/gophper-wasm/php/p184.Fn12220
func Fn12220(*base.Module, int32)
//go:linkname Fn12236 github.com/mpyw/gophper-wasm/php/p195.Fn12236
func Fn12236(*base.Module, int32)
//go:linkname Fn12269 github.com/mpyw/gophper-wasm/php/p141.Fn12269
func Fn12269(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn12273 github.com/mpyw/gophper-wasm/php/p128.Fn12273
func Fn12273(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn12274 github.com/mpyw/gophper-wasm/php/p192.Fn12274
func Fn12274(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn12287 github.com/mpyw/gophper-wasm/php/p171.Fn12287
func Fn12287(*base.Module, int32, int32)
//go:linkname Fn12369 github.com/mpyw/gophper-wasm/php/p13.Fn12369
func Fn12369(*base.Module, int32) int32
//go:linkname Fn12489 github.com/mpyw/gophper-wasm/php/p161.Fn12489
func Fn12489(*base.Module, int32, int32, int32) int32
//go:linkname Fn12532 github.com/mpyw/gophper-wasm/php/p130.Fn12532
func Fn12532(*base.Module, int32, int32) int32
//go:linkname Fn12620 github.com/mpyw/gophper-wasm/php/p195.Fn12620
func Fn12620(*base.Module, int32)
//go:linkname Fn12623 github.com/mpyw/gophper-wasm/php/p193.Fn12623
func Fn12623(*base.Module, int32, int32)
//go:linkname Fn12627 github.com/mpyw/gophper-wasm/php/p195.Fn12627
func Fn12627(*base.Module, int32)
//go:linkname Fn12689 github.com/mpyw/gophper-wasm/php/p188.Fn12689
func Fn12689(*base.Module, int32) int32
//go:linkname Fn12703 github.com/mpyw/gophper-wasm/php/p169.Fn12703
func Fn12703(*base.Module, int32, int32) int32
//go:linkname Fn12706 github.com/mpyw/gophper-wasm/php/p163.Fn12706
func Fn12706(*base.Module, int32, int32) int32
//go:linkname Fn12983 github.com/mpyw/gophper-wasm/php/p133.Fn12983
func Fn12983(*base.Module, int32)
//go:linkname Fn12987 github.com/mpyw/gophper-wasm/php/p181.Fn12987
func Fn12987(*base.Module, int32) int32
//go:linkname Fn12988 github.com/mpyw/gophper-wasm/php/p99.Fn12988
func Fn12988(*base.Module, int32)
//go:linkname Fn12989 github.com/mpyw/gophper-wasm/php/p99.Fn12989
func Fn12989(*base.Module, int32)
//go:linkname Fn12994 github.com/mpyw/gophper-wasm/php/p186.Fn12994
func Fn12994(*base.Module, int32, int32, int32)
//go:linkname Fn12997 github.com/mpyw/gophper-wasm/php/p131.Fn12997
func Fn12997(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn13006 github.com/mpyw/gophper-wasm/php/p114.Fn13006
func Fn13006(*base.Module, int32, int32, int32)
//go:linkname Fn13007 github.com/mpyw/gophper-wasm/php/p136.Fn13007
func Fn13007(*base.Module, int32) int32
//go:linkname Fn13055 github.com/mpyw/gophper-wasm/php/p182.Fn13055
func Fn13055(*base.Module, int32) int32
//go:linkname Fn13058 github.com/mpyw/gophper-wasm/php/p140.Fn13058
func Fn13058(*base.Module, int32) int32
//go:linkname Fn13059 github.com/mpyw/gophper-wasm/php/p130.Fn13059
func Fn13059(*base.Module, int32) int32
//go:linkname Fn13060 github.com/mpyw/gophper-wasm/php/p170.Fn13060
func Fn13060(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn13061 github.com/mpyw/gophper-wasm/php/p35.Fn13061
func Fn13061(*base.Module, int32) int32
//go:linkname Fn13062 github.com/mpyw/gophper-wasm/php/p116.Fn13062
func Fn13062(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn13063 github.com/mpyw/gophper-wasm/php/p43.Fn13063
func Fn13063(*base.Module, int32) int32
//go:linkname Fn13064 github.com/mpyw/gophper-wasm/php/p98.Fn13064
func Fn13064(*base.Module, int32)
//go:linkname Fn13452 github.com/mpyw/gophper-wasm/php/p188.Fn13452
func Fn13452(*base.Module, int32, int32) int32
//go:linkname Fn13453 github.com/mpyw/gophper-wasm/php/p162.Fn13453
func Fn13453(*base.Module, int32, int32) int32
//go:linkname Fn13489 github.com/mpyw/gophper-wasm/php/p192.Fn13489
func Fn13489(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn13497 github.com/mpyw/gophper-wasm/php/p194.Fn13497
func Fn13497(*base.Module, int32, int32) int32
//go:linkname Fn13698 github.com/mpyw/gophper-wasm/php/p110.Fn13698
func Fn13698(*base.Module, int32, int32, int32) int32
//go:linkname Fn13756 github.com/mpyw/gophper-wasm/php/p189.Fn13756
func Fn13756(*base.Module, int32) int32
//go:linkname Fn13998 github.com/mpyw/gophper-wasm/php/p185.Fn13998
func Fn13998(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn14069 github.com/mpyw/gophper-wasm/php/p180.Fn14069
func Fn14069(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn14403 github.com/mpyw/gophper-wasm/php/p164.Fn14403
func Fn14403(*base.Module, int32) int32
//go:linkname Fn14406 github.com/mpyw/gophper-wasm/php/p189.Fn14406
func Fn14406(*base.Module, int32)
//go:linkname Fn14410 github.com/mpyw/gophper-wasm/php/p171.Fn14410
func Fn14410(*base.Module, int32) int32
//go:linkname Fn14416 github.com/mpyw/gophper-wasm/php/p195.Fn14416
func Fn14416(*base.Module, int32, int32, int32) int32
//go:linkname Fn15026 github.com/mpyw/gophper-wasm/php/p49.Fn15026
func Fn15026(*base.Module)
//go:linkname Fn15027 github.com/mpyw/gophper-wasm/php/p49.Fn15027
func Fn15027(*base.Module, int32, int32, int32)
//go:linkname Fn15028 github.com/mpyw/gophper-wasm/php/p49.Fn15028
func Fn15028(*base.Module, int32, int32, int32, int32)
//go:linkname Fn15082 github.com/mpyw/gophper-wasm/php/p195.Fn15082
func Fn15082(*base.Module) int32
//go:linkname Fn15083 github.com/mpyw/gophper-wasm/php/p192.Fn15083
func Fn15083(*base.Module, int32)
//go:linkname Fn15176 github.com/mpyw/gophper-wasm/php/p194.Fn15176
func Fn15176(*base.Module, int32) int32
//go:linkname Fn15542 github.com/mpyw/gophper-wasm/php/p195.Fn15542
func Fn15542(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn15550 github.com/mpyw/gophper-wasm/php/p153.Fn15550
func Fn15550(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn15653 github.com/mpyw/gophper-wasm/php/p187.Fn15653
func Fn15653(*base.Module, int32) int32
//go:linkname Fn15665 github.com/mpyw/gophper-wasm/php/p190.Fn15665
func Fn15665(*base.Module, int32)
//go:linkname Fn15686 github.com/mpyw/gophper-wasm/php/p146.Fn15686
func Fn15686(*base.Module, int32, int32) int32
//go:linkname Fn15691 github.com/mpyw/gophper-wasm/php/p164.Fn15691
func Fn15691(*base.Module, int32, int32, int32) int32
//go:linkname Fn15706 github.com/mpyw/gophper-wasm/php/p191.Fn15706
func Fn15706(*base.Module, int32) int32
//go:linkname Fn15707 github.com/mpyw/gophper-wasm/php/p169.Fn15707
func Fn15707(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn15710 github.com/mpyw/gophper-wasm/php/p195.Fn15710
func Fn15710(*base.Module, int32, int32, int32) int32
//go:linkname Fn15712 github.com/mpyw/gophper-wasm/php/p188.Fn15712
func Fn15712(*base.Module, int32)
//go:linkname Fn15908 github.com/mpyw/gophper-wasm/php/p192.Fn15908
func Fn15908(*base.Module, int32, int32, int32)
//go:linkname Fn15920 github.com/mpyw/gophper-wasm/php/p187.Fn15920
func Fn15920(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn15934 github.com/mpyw/gophper-wasm/php/p193.Fn15934
func Fn15934(*base.Module, int32, int32, int32) int32
//go:linkname Fn15935 github.com/mpyw/gophper-wasm/php/p174.Fn15935
func Fn15935(*base.Module, int32, int32, int32) int32
//go:linkname Fn15936 github.com/mpyw/gophper-wasm/php/p172.Fn15936
func Fn15936(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn15938 github.com/mpyw/gophper-wasm/php/p181.Fn15938
func Fn15938(*base.Module, int32, int32) int32
//go:linkname Fn15939 github.com/mpyw/gophper-wasm/php/p194.Fn15939
func Fn15939(*base.Module, int32) int32
//go:linkname Fn15949 github.com/mpyw/gophper-wasm/php/p163.Fn15949
func Fn15949(*base.Module, int32, int64, int32) int32
//go:linkname Fn15952 github.com/mpyw/gophper-wasm/php/p168.Fn15952
func Fn15952(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn15956 github.com/mpyw/gophper-wasm/php/p192.Fn15956
func Fn15956(*base.Module) int32
//go:linkname Fn15957 github.com/mpyw/gophper-wasm/php/p191.Fn15957
func Fn15957(*base.Module, int32)
//go:linkname Fn15959 github.com/mpyw/gophper-wasm/php/p183.Fn15959
func Fn15959(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn15961 github.com/mpyw/gophper-wasm/php/p187.Fn15961
func Fn15961(*base.Module, int32, int32, int32) int32
//go:linkname Fn15966 github.com/mpyw/gophper-wasm/php/p122.Fn15966
func Fn15966(*base.Module, int32) int32
//go:linkname Fn16014 github.com/mpyw/gophper-wasm/php/p190.Fn16014
func Fn16014(*base.Module, int32)
//go:linkname Fn16462 github.com/mpyw/gophper-wasm/php/p193.Fn16462
func Fn16462(*base.Module, int32, int32) int32
//go:linkname Fn16467 github.com/mpyw/gophper-wasm/php/p193.Fn16467
func Fn16467(*base.Module, int32, int32) int32
//go:linkname Fn16757 github.com/mpyw/gophper-wasm/php/p97.Fn16757
func Fn16757(*base.Module, int32, int32, int32) int32
//go:linkname Fn17053 github.com/mpyw/gophper-wasm/php/p195.Fn17053
func Fn17053(*base.Module, int32, int32) int32
//go:linkname Fn19923 github.com/mpyw/gophper-wasm/php/p187.Fn19923
func Fn19923(*base.Module, int32, int32)
//go:linkname Fn19930 github.com/mpyw/gophper-wasm/php/p154.Fn19930
func Fn19930(*base.Module, int64) int32
//go:linkname Fn19943 github.com/mpyw/gophper-wasm/php/p19.Fn19943
func Fn19943(*base.Module, int32, int64) int32
//go:linkname Fn19944 github.com/mpyw/gophper-wasm/php/p19.Fn19944
func Fn19944(*base.Module, int32, int32, int64) int32
//go:linkname Fn19984 github.com/mpyw/gophper-wasm/php/p19.Fn19984
func Fn19984(*base.Module, int32, int32, int32)
//go:linkname Fn20116 github.com/mpyw/gophper-wasm/php/p184.Fn20116
func Fn20116(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn20118 github.com/mpyw/gophper-wasm/php/p157.Fn20118
func Fn20118(*base.Module, int32, int32, int32, int32)
//go:linkname Fn20127 github.com/mpyw/gophper-wasm/php/p189.Fn20127
func Fn20127(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn20153 github.com/mpyw/gophper-wasm/php/p120.Fn20153
func Fn20153(*base.Module, int32, int32) int32
//go:linkname Fn20481 github.com/mpyw/gophper-wasm/php/p123.Fn20481
func Fn20481(*base.Module, int32, int32) int32
//go:linkname Fn20506 github.com/mpyw/gophper-wasm/php/p158.Fn20506
func Fn20506(*base.Module, int32, int32, int32)
//go:linkname Fn20616 github.com/mpyw/gophper-wasm/php/p131.Fn20616
func Fn20616(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn20634 github.com/mpyw/gophper-wasm/php/p153.Fn20634
func Fn20634(*base.Module, int32, int32, int32) int32
//go:linkname Fn23192 github.com/mpyw/gophper-wasm/php/p182.Fn23192
func Fn23192(*base.Module, int32, int32)
//go:linkname Fn23606 github.com/mpyw/gophper-wasm/php/p118.Fn23606
func Fn23606(*base.Module, int32)
//go:linkname Fn23634 github.com/mpyw/gophper-wasm/php/p129.Fn23634
func Fn23634(*base.Module, int32)
//go:linkname Fn23637 github.com/mpyw/gophper-wasm/php/p185.Fn23637
func Fn23637(*base.Module, int32, int32)
//go:linkname Fn24939 github.com/mpyw/gophper-wasm/php/p195.Fn24939
func Fn24939(*base.Module, int32)
//go:linkname Fn25472 github.com/mpyw/gophper-wasm/php/p191.Fn25472
func Fn25472(*base.Module, int32) int32
//go:linkname Fn25474 github.com/mpyw/gophper-wasm/php/p191.Fn25474
func Fn25474(*base.Module, int32)
//go:linkname Fn25590 github.com/mpyw/gophper-wasm/php/p195.Fn25590
func Fn25590(*base.Module, int32) int32
//go:linkname Fn25592 github.com/mpyw/gophper-wasm/php/p6.Fn25592
func Fn25592(*base.Module, int32) int32
//go:linkname Fn25597 github.com/mpyw/gophper-wasm/php/p189.Fn25597
func Fn25597(*base.Module, int32, int32)
//go:linkname Fn25608 github.com/mpyw/gophper-wasm/php/p195.Fn25608
func Fn25608(*base.Module) int32
//go:linkname Fn26438 github.com/mpyw/gophper-wasm/php/p171.Fn26438
func Fn26438(*base.Module, int32)
//go:linkname Fn26449 github.com/mpyw/gophper-wasm/php/p191.Fn26449
func Fn26449(*base.Module, int32, int32, int32, int32)
//go:linkname Fn26707 github.com/mpyw/gophper-wasm/php/p194.Fn26707
func Fn26707(*base.Module, int32, int32) int32
//go:linkname Fn26714 github.com/mpyw/gophper-wasm/php/p192.Fn26714
func Fn26714(*base.Module, int32) int32
//go:linkname Fn26720 github.com/mpyw/gophper-wasm/php/p195.Fn26720
func Fn26720(*base.Module, int32, int32) int32
//go:linkname Fn26747 github.com/mpyw/gophper-wasm/php/p177.Fn26747
func Fn26747(*base.Module, int32) int32
//go:linkname Fn27394 github.com/mpyw/gophper-wasm/php/p63.Fn27394
func Fn27394(*base.Module, int32, int32, int32)
//go:linkname Fn27395 github.com/mpyw/gophper-wasm/php/p95.Fn27395
func Fn27395(*base.Module, int32, int32)
//go:linkname Fn27397 github.com/mpyw/gophper-wasm/php/p93.Fn27397
func Fn27397(*base.Module, int32, int32, int64, int64, int32)
//go:linkname Fn27399 github.com/mpyw/gophper-wasm/php/p110.Fn27399
func Fn27399(*base.Module, int32, int32, int32)
//go:linkname Fn27483 github.com/mpyw/gophper-wasm/php/p94.Fn27483
func Fn27483(*base.Module, int32, int32, int32)
//go:linkname Fn27484 github.com/mpyw/gophper-wasm/php/p85.Fn27484
func Fn27484(*base.Module, int32, int32, int32)
//go:linkname Fn27488 github.com/mpyw/gophper-wasm/php/p119.Fn27488
func Fn27488(*base.Module, int32, int32)
//go:linkname Fn27491 github.com/mpyw/gophper-wasm/php/p71.Fn27491
func Fn27491(*base.Module, int32, int32)
//go:linkname Fn27493 github.com/mpyw/gophper-wasm/php/p114.Fn27493
func Fn27493(*base.Module, int32, int32, int32)
//go:linkname Fn27502 github.com/mpyw/gophper-wasm/php/p89.Fn27502
func Fn27502(*base.Module, int32, int32) int32
//go:linkname Fn27504 github.com/mpyw/gophper-wasm/php/p68.Fn27504
func Fn27504(*base.Module, int32, int32)
//go:linkname Fn27602 github.com/mpyw/gophper-wasm/php/p182.Fn27602
func Fn27602(*base.Module, int32) int32
//go:linkname Fn27619 github.com/mpyw/gophper-wasm/php/p195.Fn27619
func Fn27619(*base.Module, int32, int32, int32)
//go:linkname Fn27780 github.com/mpyw/gophper-wasm/php/p195.Fn27780
func Fn27780(*base.Module, int32, int64, int32) int32
//go:linkname Fn27800 github.com/mpyw/gophper-wasm/php/p195.Fn27800
func Fn27800(*base.Module)
//go:linkname Fn27830 github.com/mpyw/gophper-wasm/php/p173.Fn27830
func Fn27830(*base.Module, int32)
//go:linkname Fn27848 github.com/mpyw/gophper-wasm/php/p183.Fn27848
func Fn27848(*base.Module, int32, int32) int32
//go:linkname Fn27849 github.com/mpyw/gophper-wasm/php/p141.Fn27849
func Fn27849(*base.Module, int64, int32) int32
//go:linkname Fn27852 github.com/mpyw/gophper-wasm/php/p193.Fn27852
func Fn27852(*base.Module, int32, int32, int32, int32)
//go:linkname Fn27858 github.com/mpyw/gophper-wasm/php/p193.Fn27858
func Fn27858(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn27967 github.com/mpyw/gophper-wasm/php/p15.Fn27967
func Fn27967(*base.Module, int32, int32, int32) int32
//go:linkname Fn27970 github.com/mpyw/gophper-wasm/php/p192.Fn27970
func Fn27970(*base.Module, int32, int32) int32
//go:linkname Fn27971 github.com/mpyw/gophper-wasm/php/p32.Fn27971
func Fn27971(*base.Module, int32, int32) int32
//go:linkname Fn27986 github.com/mpyw/gophper-wasm/php/p62.Fn27986
func Fn27986(*base.Module, int32, int32, int32) int32
//go:linkname Fn28008 github.com/mpyw/gophper-wasm/php/p158.Fn28008
func Fn28008(*base.Module, int32, int32, int32) int32
//go:linkname Fn28009 github.com/mpyw/gophper-wasm/php/p135.Fn28009
func Fn28009(*base.Module, int32, int32, int32) int32
//go:linkname Fn28011 github.com/mpyw/gophper-wasm/php/p187.Fn28011
func Fn28011(*base.Module, int32, int32) int32
//go:linkname Fn28014 github.com/mpyw/gophper-wasm/php/p160.Fn28014
func Fn28014(*base.Module, int32, int32) int32
//go:linkname Fn28017 github.com/mpyw/gophper-wasm/php/p179.Fn28017
func Fn28017(*base.Module, int32, int32) int32
//go:linkname Fn28022 github.com/mpyw/gophper-wasm/php/p178.Fn28022
func Fn28022(*base.Module, int32) int32
//go:linkname Fn28025 github.com/mpyw/gophper-wasm/php/p181.Fn28025
func Fn28025(*base.Module, int32, int32, int32) int32
//go:linkname Fn28045 github.com/mpyw/gophper-wasm/php/p87.Fn28045
func Fn28045(*base.Module, int32)
