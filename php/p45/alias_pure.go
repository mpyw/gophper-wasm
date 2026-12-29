//go:build !arm64 && !amd64

package p45

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "unsafe"
)
//go:linkname Fn1000 github.com/mpyw/gophper-wasm/php/p79.Fn1000
func Fn1000(*base.Module, int32, int32) int32
//go:linkname Fn1007 github.com/mpyw/gophper-wasm/php/p167.Fn1007
func Fn1007(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1011 github.com/mpyw/gophper-wasm/php/p190.Fn1011
func Fn1011(*base.Module, int32, int32) int32
//go:linkname Fn1015 github.com/mpyw/gophper-wasm/php/p159.Fn1015
func Fn1015(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2301 github.com/mpyw/gophper-wasm/php/p91.Fn2301
func Fn2301(*base.Module, int32, int32, int32, int32, int64)
//go:linkname Fn2987 github.com/mpyw/gophper-wasm/php/p194.Fn2987
func Fn2987(*base.Module, int32, int32) int32
//go:linkname Fn2997 github.com/mpyw/gophper-wasm/php/p194.Fn2997
func Fn2997(*base.Module, int32, int32)
//go:linkname Fn3559 github.com/mpyw/gophper-wasm/php/p193.Fn3559
func Fn3559(*base.Module)
//go:linkname Fn3564 github.com/mpyw/gophper-wasm/php/p191.Fn3564
func Fn3564(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3574 github.com/mpyw/gophper-wasm/php/p195.Fn3574
func Fn3574(*base.Module, int32)
//go:linkname Fn3578 github.com/mpyw/gophper-wasm/php/p185.Fn3578
func Fn3578(*base.Module, int32, int32, int32) int32
//go:linkname Fn3579 github.com/mpyw/gophper-wasm/php/p187.Fn3579
func Fn3579(*base.Module, int32, int32, int32) int32
//go:linkname Fn3580 github.com/mpyw/gophper-wasm/php/p187.Fn3580
func Fn3580(*base.Module, int32, int32, int32) int32
//go:linkname Fn3581 github.com/mpyw/gophper-wasm/php/p158.Fn3581
func Fn3581(*base.Module, int32, int32, int32) int32
//go:linkname Fn3582 github.com/mpyw/gophper-wasm/php/p184.Fn3582
func Fn3582(*base.Module, int32, int32, int32) int32
//go:linkname Fn3583 github.com/mpyw/gophper-wasm/php/p179.Fn3583
func Fn3583(*base.Module, int32, int32, int32) int32
//go:linkname Fn3584 github.com/mpyw/gophper-wasm/php/p179.Fn3584
func Fn3584(*base.Module, int32, int32, int32) int32
//go:linkname Fn3589 github.com/mpyw/gophper-wasm/php/p144.Fn3589
func Fn3589(*base.Module, int32, int32) int32
//go:linkname Fn3697 github.com/mpyw/gophper-wasm/php/p161.Fn3697
func Fn3697(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4189 github.com/mpyw/gophper-wasm/php/p140.Fn4189
func Fn4189(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn4202 github.com/mpyw/gophper-wasm/php/p161.Fn4202
func Fn4202(*base.Module, int32, int32, int32)
//go:linkname Fn4227 github.com/mpyw/gophper-wasm/php/p130.Fn4227
func Fn4227(*base.Module, int32) int32
//go:linkname Fn4241 github.com/mpyw/gophper-wasm/php/p182.Fn4241
func Fn4241(*base.Module, int32)
//go:linkname Fn4243 github.com/mpyw/gophper-wasm/php/p145.Fn4243
func Fn4243(*base.Module, int32) int32
//go:linkname Fn5017 github.com/mpyw/gophper-wasm/php/p164.Fn5017
func Fn5017(*base.Module, int32)
//go:linkname Fn5445 github.com/mpyw/gophper-wasm/php/p112.Fn5445
func Fn5445(*base.Module, int32, int32, int32, int32)
//go:linkname Fn5446 github.com/mpyw/gophper-wasm/php/p139.Fn5446
func Fn5446(*base.Module, int32, int32, int32)
//go:linkname Fn5451 github.com/mpyw/gophper-wasm/php/p192.Fn5451
func Fn5451(*base.Module, int32, int32, int32) int32
//go:linkname Fn5463 github.com/mpyw/gophper-wasm/php/p153.Fn5463
func Fn5463(*base.Module, int32, int32) int32
//go:linkname Fn5481 github.com/mpyw/gophper-wasm/php/p180.Fn5481
func Fn5481(*base.Module, int32, int32)
//go:linkname Fn5518 github.com/mpyw/gophper-wasm/php/p122.Fn5518
func Fn5518(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn5550 github.com/mpyw/gophper-wasm/php/p189.Fn5550
func Fn5550(*base.Module, int32) int32
//go:linkname Fn5554 github.com/mpyw/gophper-wasm/php/p187.Fn5554
func Fn5554(*base.Module, int32) int32
//go:linkname Fn8164 github.com/mpyw/gophper-wasm/php/p187.Fn8164
func Fn8164(*base.Module, int32, int32) int32
//go:linkname Fn8193 github.com/mpyw/gophper-wasm/php/p140.Fn8193
func Fn8193(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8196 github.com/mpyw/gophper-wasm/php/p191.Fn8196
func Fn8196(*base.Module, int32)
//go:linkname Fn8197 github.com/mpyw/gophper-wasm/php/p158.Fn8197
func Fn8197(*base.Module, int32, int32)
//go:linkname Fn8198 github.com/mpyw/gophper-wasm/php/p172.Fn8198
func Fn8198(*base.Module, int32)
//go:linkname Fn8200 github.com/mpyw/gophper-wasm/php/p145.Fn8200
func Fn8200(*base.Module, int32, int32, int32) int32
//go:linkname Fn8912 github.com/mpyw/gophper-wasm/php/p195.Fn8912
func Fn8912(*base.Module, int32) int32
//go:linkname Fn9143 github.com/mpyw/gophper-wasm/php/p102.Fn9143
func Fn9143(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9443 github.com/mpyw/gophper-wasm/php/p89.Fn9443
func Fn9443(*base.Module, int32)
//go:linkname Fn9474 github.com/mpyw/gophper-wasm/php/p178.Fn9474
func Fn9474(*base.Module) int32
//go:linkname Fn9490 github.com/mpyw/gophper-wasm/php/p164.Fn9490
func Fn9490(*base.Module, int32) int32
//go:linkname Fn9493 github.com/mpyw/gophper-wasm/php/p188.Fn9493
func Fn9493(*base.Module, int32, int32, int32) int32
//go:linkname Fn9495 github.com/mpyw/gophper-wasm/php/p188.Fn9495
func Fn9495(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9499 github.com/mpyw/gophper-wasm/php/p188.Fn9499
func Fn9499(*base.Module, int32) int32
//go:linkname Fn9500 github.com/mpyw/gophper-wasm/php/p188.Fn9500
func Fn9500(*base.Module, int32, int32) int32
//go:linkname Fn9502 github.com/mpyw/gophper-wasm/php/p193.Fn9502
func Fn9502(*base.Module, int32) int32
//go:linkname Fn9504 github.com/mpyw/gophper-wasm/php/p185.Fn9504
func Fn9504(*base.Module, int32, int32, int32) int32
//go:linkname Fn9507 github.com/mpyw/gophper-wasm/php/p185.Fn9507
func Fn9507(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9529 github.com/mpyw/gophper-wasm/php/p179.Fn9529
func Fn9529(*base.Module, int32, int32)
//go:linkname Fn9530 github.com/mpyw/gophper-wasm/php/p163.Fn9530
func Fn9530(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9538 github.com/mpyw/gophper-wasm/php/p191.Fn9538
func Fn9538(*base.Module, int32, int32, int32)
//go:linkname Fn9547 github.com/mpyw/gophper-wasm/php/p193.Fn9547
func Fn9547(*base.Module, int32, int32) int32
//go:linkname Fn9565 github.com/mpyw/gophper-wasm/php/p194.Fn9565
func Fn9565(*base.Module, int32, int32, int32) int32
//go:linkname Fn9574 github.com/mpyw/gophper-wasm/php/p129.Fn9574
func Fn9574(*base.Module, int32, int32) int32
//go:linkname Fn9628 github.com/mpyw/gophper-wasm/php/p110.Fn9628
func Fn9628(*base.Module, int32)
//go:linkname Fn9650 github.com/mpyw/gophper-wasm/php/p191.Fn9650
func Fn9650(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9651 github.com/mpyw/gophper-wasm/php/p10.Fn9651
func Fn9651(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9654 github.com/mpyw/gophper-wasm/php/p180.Fn9654
func Fn9654(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9657 github.com/mpyw/gophper-wasm/php/p171.Fn9657
func Fn9657(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9806 github.com/mpyw/gophper-wasm/php/p41.Fn9806
func Fn9806(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9977 github.com/mpyw/gophper-wasm/php/p187.Fn9977
func Fn9977(*base.Module, int32, int32) int32
//go:linkname Fn9987 github.com/mpyw/gophper-wasm/php/p182.Fn9987
func Fn9987(*base.Module, int32, int32, int32) int32
//go:linkname Fn10000 github.com/mpyw/gophper-wasm/php/p144.Fn10000
func Fn10000(*base.Module, int32, int32)
//go:linkname Fn10001 github.com/mpyw/gophper-wasm/php/p117.Fn10001
func Fn10001(*base.Module, int32, int32)
//go:linkname Fn10008 github.com/mpyw/gophper-wasm/php/p189.Fn10008
func Fn10008(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn10023 github.com/mpyw/gophper-wasm/php/p195.Fn10023
func Fn10023(*base.Module) int32
//go:linkname Fn10031 github.com/mpyw/gophper-wasm/php/p190.Fn10031
func Fn10031(*base.Module) int32
//go:linkname Fn10032 github.com/mpyw/gophper-wasm/php/p183.Fn10032
func Fn10032(*base.Module) int32
//go:linkname Fn11215 github.com/mpyw/gophper-wasm/php/p123.Fn11215
func Fn11215(*base.Module, int32)
//go:linkname Fn11259 github.com/mpyw/gophper-wasm/php/p173.Fn11259
func Fn11259(*base.Module, int32, int32) int32
//go:linkname Fn11261 github.com/mpyw/gophper-wasm/php/p191.Fn11261
func Fn11261(*base.Module) int32
//go:linkname Fn11308 github.com/mpyw/gophper-wasm/php/p98.Fn11308
func Fn11308(*base.Module, int32, int32) int32
//go:linkname Fn11310 github.com/mpyw/gophper-wasm/php/p113.Fn11310
func Fn11310(*base.Module, int32, int32, int32) int32
//go:linkname Fn11512 github.com/mpyw/gophper-wasm/php/p165.Fn11512
func Fn11512(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn11600 github.com/mpyw/gophper-wasm/php/p166.Fn11600
func Fn11600(*base.Module, int32)
//go:linkname Fn11642 github.com/mpyw/gophper-wasm/php/p127.Fn11642
func Fn11642(*base.Module, int32, int32) int32
//go:linkname Fn11655 github.com/mpyw/gophper-wasm/php/p124.Fn11655
func Fn11655(*base.Module, int32) int32
//go:linkname Fn11668 github.com/mpyw/gophper-wasm/php/p176.Fn11668
func Fn11668(*base.Module, int32) int32
//go:linkname Fn11745 github.com/mpyw/gophper-wasm/php/p179.Fn11745
func Fn11745(*base.Module, int32, int32, int32) int32
//go:linkname Fn11750 github.com/mpyw/gophper-wasm/php/p181.Fn11750
func Fn11750(*base.Module, int32, int32)
//go:linkname Fn11805 github.com/mpyw/gophper-wasm/php/p185.Fn11805
func Fn11805(*base.Module, int32)
//go:linkname Fn11852 github.com/mpyw/gophper-wasm/php/p182.Fn11852
func Fn11852(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn11853 github.com/mpyw/gophper-wasm/php/p164.Fn11853
func Fn11853(*base.Module, int32, int32, int32) int32
//go:linkname Fn11854 github.com/mpyw/gophper-wasm/php/p194.Fn11854
func Fn11854(*base.Module, int32, int32, int32) int32
//go:linkname Fn11867 github.com/mpyw/gophper-wasm/php/p84.Fn11867
func Fn11867(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11874 github.com/mpyw/gophper-wasm/php/p11.Fn11874
func Fn11874(*base.Module, int32, int32, int32)
//go:linkname Fn11880 github.com/mpyw/gophper-wasm/php/p187.Fn11880
func Fn11880(*base.Module, int32, int32)
//go:linkname Fn11882 github.com/mpyw/gophper-wasm/php/p187.Fn11882
func Fn11882(*base.Module, int32, int32)
//go:linkname Fn11886 github.com/mpyw/gophper-wasm/php/p181.Fn11886
func Fn11886(*base.Module) int32
//go:linkname Fn12165 github.com/mpyw/gophper-wasm/php/p194.Fn12165
func Fn12165(*base.Module, int32, int32)
//go:linkname Fn12202 github.com/mpyw/gophper-wasm/php/p191.Fn12202
func Fn12202(*base.Module, int32)
//go:linkname Fn12251 github.com/mpyw/gophper-wasm/php/p188.Fn12251
func Fn12251(*base.Module, int32)
//go:linkname Fn12269 github.com/mpyw/gophper-wasm/php/p141.Fn12269
func Fn12269(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn12300 github.com/mpyw/gophper-wasm/php/p163.Fn12300
func Fn12300(*base.Module, int32, int32, int32)
//go:linkname Fn12462 github.com/mpyw/gophper-wasm/php/p53.Fn12462
func Fn12462(*base.Module)
//go:linkname Fn12536 github.com/mpyw/gophper-wasm/php/p188.Fn12536
func Fn12536(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12652 github.com/mpyw/gophper-wasm/php/p112.Fn12652
func Fn12652(*base.Module, int32, int32, int32, int32)
//go:linkname Fn12653 github.com/mpyw/gophper-wasm/php/p156.Fn12653
func Fn12653(*base.Module, int32, int32, int32) int32
//go:linkname Fn12664 github.com/mpyw/gophper-wasm/php/p160.Fn12664
func Fn12664(*base.Module, int32) int32
//go:linkname Fn12684 github.com/mpyw/gophper-wasm/php/p170.Fn12684
func Fn12684(*base.Module, int32, int32, int32)
//go:linkname Fn12685 github.com/mpyw/gophper-wasm/php/p193.Fn12685
func Fn12685(*base.Module, int32, int32) int32
//go:linkname Fn12686 github.com/mpyw/gophper-wasm/php/p169.Fn12686
func Fn12686(*base.Module, int32, int32)
//go:linkname Fn12692 github.com/mpyw/gophper-wasm/php/p191.Fn12692
func Fn12692(*base.Module, int32, int32) int32
//go:linkname Fn12765 github.com/mpyw/gophper-wasm/php/p78.Fn12765
func Fn12765(*base.Module, int32, int32, int32, int32)
//go:linkname Fn12768 github.com/mpyw/gophper-wasm/php/p178.Fn12768
func Fn12768(*base.Module, int32, int32, int32)
//go:linkname Fn12769 github.com/mpyw/gophper-wasm/php/p187.Fn12769
func Fn12769(*base.Module, int32, int32)
//go:linkname Fn12774 github.com/mpyw/gophper-wasm/php/p181.Fn12774
func Fn12774(*base.Module, int32, int32) int32
//go:linkname Fn12778 github.com/mpyw/gophper-wasm/php/p139.Fn12778
func Fn12778(*base.Module, int32, int32)
//go:linkname Fn12779 github.com/mpyw/gophper-wasm/php/p137.Fn12779
func Fn12779(*base.Module, int32, int32)
//go:linkname Fn12780 github.com/mpyw/gophper-wasm/php/p146.Fn12780
func Fn12780(*base.Module, int32, int32)
//go:linkname Fn12781 github.com/mpyw/gophper-wasm/php/p163.Fn12781
func Fn12781(*base.Module, int32, int32)
//go:linkname Fn12782 github.com/mpyw/gophper-wasm/php/p187.Fn12782
func Fn12782(*base.Module, int32, int32)
//go:linkname Fn12783 github.com/mpyw/gophper-wasm/php/p190.Fn12783
func Fn12783(*base.Module, int32)
//go:linkname Fn19923 github.com/mpyw/gophper-wasm/php/p187.Fn19923
func Fn19923(*base.Module, int32, int32)
//go:linkname Fn19928 github.com/mpyw/gophper-wasm/php/p19.Fn19928
func Fn19928(*base.Module) int32
//go:linkname Fn19937 github.com/mpyw/gophper-wasm/php/p19.Fn19937
func Fn19937(*base.Module, int32, int32) int32
//go:linkname Fn19943 github.com/mpyw/gophper-wasm/php/p19.Fn19943
func Fn19943(*base.Module, int32, int64) int32
//go:linkname Fn19944 github.com/mpyw/gophper-wasm/php/p19.Fn19944
func Fn19944(*base.Module, int32, int32, int64) int32
//go:linkname Fn19984 github.com/mpyw/gophper-wasm/php/p19.Fn19984
func Fn19984(*base.Module, int32, int32, int32)
//go:linkname Fn19988 github.com/mpyw/gophper-wasm/php/p104.Fn19988
func Fn19988(*base.Module, int32, int32, int64, int32, int32) int32
//go:linkname Fn20011 github.com/mpyw/gophper-wasm/php/p163.Fn20011
func Fn20011(*base.Module, int32)
//go:linkname Fn20044 github.com/mpyw/gophper-wasm/php/p125.Fn20044
func Fn20044(*base.Module, int32)
//go:linkname Fn20062 github.com/mpyw/gophper-wasm/php/p164.Fn20062
func Fn20062(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn20114 github.com/mpyw/gophper-wasm/php/p194.Fn20114
func Fn20114(*base.Module, int32, int32, int32) int32
//go:linkname Fn20121 github.com/mpyw/gophper-wasm/php/p76.Fn20121
func Fn20121(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn20125 github.com/mpyw/gophper-wasm/php/p48.Fn20125
func Fn20125(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn20176 github.com/mpyw/gophper-wasm/php/p80.Fn20176
func Fn20176(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn20177 github.com/mpyw/gophper-wasm/php/p115.Fn20177
func Fn20177(*base.Module, int32, int32) int32
//go:linkname Fn21541 github.com/mpyw/gophper-wasm/php/p192.Fn21541
func Fn21541(*base.Module, int32) int32
//go:linkname Fn21927 github.com/mpyw/gophper-wasm/php/p22.Fn21927
func Fn21927(*base.Module, int32, int32, int32) int32
//go:linkname Fn21934 github.com/mpyw/gophper-wasm/php/p188.Fn21934
func Fn21934(*base.Module, int32, int32) int32
//go:linkname Fn21936 github.com/mpyw/gophper-wasm/php/p192.Fn21936
func Fn21936(*base.Module, int32)
//go:linkname Fn23499 github.com/mpyw/gophper-wasm/php/p160.Fn23499
func Fn23499(*base.Module, int32, int32) int32
//go:linkname Fn23502 github.com/mpyw/gophper-wasm/php/p185.Fn23502
func Fn23502(*base.Module, int32) int32
//go:linkname Fn23662 github.com/mpyw/gophper-wasm/php/p95.Fn23662
func Fn23662(*base.Module, int32, int32)
//go:linkname Fn23672 github.com/mpyw/gophper-wasm/php/p180.Fn23672
func Fn23672(*base.Module, int32, int32, int32)
//go:linkname Fn23711 github.com/mpyw/gophper-wasm/php/p85.Fn23711
func Fn23711(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn23712 github.com/mpyw/gophper-wasm/php/p106.Fn23712
func Fn23712(*base.Module, int32, int32, int32, int32)
//go:linkname Fn23714 github.com/mpyw/gophper-wasm/php/p172.Fn23714
func Fn23714(*base.Module, int32, int32) int32
//go:linkname Fn23716 github.com/mpyw/gophper-wasm/php/p143.Fn23716
func Fn23716(*base.Module, int32, int32, int32, int32)
//go:linkname Fn23717 github.com/mpyw/gophper-wasm/php/p160.Fn23717
func Fn23717(*base.Module, int32, int32, int32, int32)
//go:linkname Fn23718 github.com/mpyw/gophper-wasm/php/p108.Fn23718
func Fn23718(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn23720 github.com/mpyw/gophper-wasm/php/p140.Fn23720
func Fn23720(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn23721 github.com/mpyw/gophper-wasm/php/p192.Fn23721
func Fn23721(*base.Module, int32, int32, int32, int32)
//go:linkname Fn23723 github.com/mpyw/gophper-wasm/php/p179.Fn23723
func Fn23723(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn23725 github.com/mpyw/gophper-wasm/php/p194.Fn23725
func Fn23725(*base.Module, int32)
//go:linkname Fn24732 github.com/mpyw/gophper-wasm/php/p193.Fn24732
func Fn24732(*base.Module, int32, int32) int32
//go:linkname Fn25464 github.com/mpyw/gophper-wasm/php/p160.Fn25464
func Fn25464(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn25467 github.com/mpyw/gophper-wasm/php/p192.Fn25467
func Fn25467(*base.Module, int32, int32, int32) int32
//go:linkname Fn25468 github.com/mpyw/gophper-wasm/php/p156.Fn25468
func Fn25468(*base.Module, int32, int64, int32)
//go:linkname Fn25474 github.com/mpyw/gophper-wasm/php/p191.Fn25474
func Fn25474(*base.Module, int32)
//go:linkname Fn25590 github.com/mpyw/gophper-wasm/php/p195.Fn25590
func Fn25590(*base.Module, int32) int32
//go:linkname Fn25595 github.com/mpyw/gophper-wasm/php/p189.Fn25595
func Fn25595(*base.Module, int32, int32) int32
//go:linkname Fn26020 github.com/mpyw/gophper-wasm/php/p195.Fn26020
func Fn26020(*base.Module, int32) int32
//go:linkname Fn26021 github.com/mpyw/gophper-wasm/php/p116.Fn26021
func Fn26021(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn26022 github.com/mpyw/gophper-wasm/php/p179.Fn26022
func Fn26022(*base.Module, int32, int32, int32, int32)
//go:linkname Fn26024 github.com/mpyw/gophper-wasm/php/p178.Fn26024
func Fn26024(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn26695 github.com/mpyw/gophper-wasm/php/p115.Fn26695
func Fn26695(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn26696 github.com/mpyw/gophper-wasm/php/p191.Fn26696
func Fn26696(*base.Module, int32)
//go:linkname Fn26707 github.com/mpyw/gophper-wasm/php/p194.Fn26707
func Fn26707(*base.Module, int32, int32) int32
//go:linkname Fn26714 github.com/mpyw/gophper-wasm/php/p192.Fn26714
func Fn26714(*base.Module, int32) int32
//go:linkname Fn26716 github.com/mpyw/gophper-wasm/php/p192.Fn26716
func Fn26716(*base.Module, int32, int32)
//go:linkname Fn26720 github.com/mpyw/gophper-wasm/php/p195.Fn26720
func Fn26720(*base.Module, int32, int32) int32
//go:linkname Fn26722 github.com/mpyw/gophper-wasm/php/p180.Fn26722
func Fn26722(*base.Module, int32, int32) int32
//go:linkname Fn26751 github.com/mpyw/gophper-wasm/php/p190.Fn26751
func Fn26751(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn26753 github.com/mpyw/gophper-wasm/php/p189.Fn26753
func Fn26753(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn26771 github.com/mpyw/gophper-wasm/php/p195.Fn26771
func Fn26771(*base.Module, int32, int32)
//go:linkname Fn26834 github.com/mpyw/gophper-wasm/php/p183.Fn26834
func Fn26834(*base.Module, int32)
//go:linkname Fn26851 github.com/mpyw/gophper-wasm/php/p195.Fn26851
func Fn26851(*base.Module, int32, int32, int32) int32
//go:linkname Fn26855 github.com/mpyw/gophper-wasm/php/p182.Fn26855
func Fn26855(*base.Module, int32, int32, int32, int32)
//go:linkname Fn26957 github.com/mpyw/gophper-wasm/php/p105.Fn26957
func Fn26957(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn26970 github.com/mpyw/gophper-wasm/php/p192.Fn26970
func Fn26970(*base.Module, int32, int32, int32) int32
//go:linkname Fn27873 github.com/mpyw/gophper-wasm/php/p134.Fn27873
func Fn27873(*base.Module, int32) int32
//go:linkname Fn28007 github.com/mpyw/gophper-wasm/php/p189.Fn28007
func Fn28007(*base.Module, int32, int32, int32) int32
//go:linkname Fn28008 github.com/mpyw/gophper-wasm/php/p158.Fn28008
func Fn28008(*base.Module, int32, int32, int32) int32
//go:linkname Fn28009 github.com/mpyw/gophper-wasm/php/p135.Fn28009
func Fn28009(*base.Module, int32, int32, int32) int32
//go:linkname Fn28010 github.com/mpyw/gophper-wasm/php/p192.Fn28010
func Fn28010(*base.Module, int32, int32, int32) int32
//go:linkname Fn28014 github.com/mpyw/gophper-wasm/php/p160.Fn28014
func Fn28014(*base.Module, int32, int32) int32
//go:linkname Fn28015 github.com/mpyw/gophper-wasm/php/p190.Fn28015
func Fn28015(*base.Module, int32, int32) int32
//go:linkname Fn28022 github.com/mpyw/gophper-wasm/php/p178.Fn28022
func Fn28022(*base.Module, int32) int32
//go:linkname Fn28025 github.com/mpyw/gophper-wasm/php/p181.Fn28025
func Fn28025(*base.Module, int32, int32, int32) int32
//go:linkname Fn28045 github.com/mpyw/gophper-wasm/php/p87.Fn28045
func Fn28045(*base.Module, int32)
