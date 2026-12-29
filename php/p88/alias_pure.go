//go:build !arm64 && !amd64

package p88
import(base"github.com/mpyw/gophper-wasm/php/base"
_"unsafe"
)
//go:linkname Fn3066 github.com/mpyw/gophper-wasm/php/p187.Fn3066
func Fn3066(*base.Module,int32,int32,int32)int32
//go:linkname Fn3073 github.com/mpyw/gophper-wasm/php/p26.Fn3073
func Fn3073(*base.Module,int32,int32)int32
//go:linkname Fn3082 github.com/mpyw/gophper-wasm/php/p271.Fn3082
func Fn3082(*base.Module,int32)
//go:linkname Fn3083 github.com/mpyw/gophper-wasm/php/p259.Fn3083
func Fn3083(*base.Module,int32)
//go:linkname Fn3084 github.com/mpyw/gophper-wasm/php/p217.Fn3084
func Fn3084(*base.Module,int32,int32,int32,int32)
//go:linkname Fn3085 github.com/mpyw/gophper-wasm/php/p269.Fn3085
func Fn3085(*base.Module,int32)
//go:linkname Fn3086 github.com/mpyw/gophper-wasm/php/p273.Fn3086
func Fn3086(*base.Module,int32)
//go:linkname Fn3087 github.com/mpyw/gophper-wasm/php/p224.Fn3087
func Fn3087(*base.Module,int32,int32,int32)int32
//go:linkname Fn3655 github.com/mpyw/gophper-wasm/php/p232.Fn3655
func Fn3655(*base.Module,int32,int32,int32,int64,int64)int32
//go:linkname Fn4886 github.com/mpyw/gophper-wasm/php/p214.Fn4886
func Fn4886(*base.Module,int32,int32,int32)int32
//go:linkname Fn5171 github.com/mpyw/gophper-wasm/php/p227.Fn5171
func Fn5171(*base.Module,int32,int32)int32
//go:linkname Fn5173 github.com/mpyw/gophper-wasm/php/p228.Fn5173
func Fn5173(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn5186 github.com/mpyw/gophper-wasm/php/p244.Fn5186
func Fn5186(*base.Module,int32,int32,int32,int32)
//go:linkname Fn5226 github.com/mpyw/gophper-wasm/php/p270.Fn5226
func Fn5226(*base.Module,int32,int32)
//go:linkname Fn7880 github.com/mpyw/gophper-wasm/php/p251.Fn7880
func Fn7880(*base.Module,int32)
//go:linkname Fn9432 github.com/mpyw/gophper-wasm/php/p254.Fn9432
func Fn9432(*base.Module)int32
//go:linkname Fn9433 github.com/mpyw/gophper-wasm/php/p170.Fn9433
func Fn9433(*base.Module,int32)
//go:linkname Fn9440 github.com/mpyw/gophper-wasm/php/p253.Fn9440
func Fn9440(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn10898 github.com/mpyw/gophper-wasm/php/p70.Fn10898
func Fn10898(*base.Module,int32,int32,int32,int32)
//go:linkname Fn11335 github.com/mpyw/gophper-wasm/php/p156.Fn11335
func Fn11335(*base.Module,int32,int32,int32)
//go:linkname Fn11413 github.com/mpyw/gophper-wasm/php/p147.Fn11413
func Fn11413(*base.Module,int32)int32
//go:linkname Fn11415 github.com/mpyw/gophper-wasm/php/p226.Fn11415
func Fn11415(*base.Module,int32)
//go:linkname Fn11437 github.com/mpyw/gophper-wasm/php/p249.Fn11437
func Fn11437(*base.Module)int32
//go:linkname Fn11440 github.com/mpyw/gophper-wasm/php/p249.Fn11440
func Fn11440(*base.Module)int32
//go:linkname Fn11450 github.com/mpyw/gophper-wasm/php/p248.Fn11450
func Fn11450(*base.Module)int32
//go:linkname Fn11462 github.com/mpyw/gophper-wasm/php/p29.Fn11462
func Fn11462(*base.Module,int32)int32
//go:linkname Fn11463 github.com/mpyw/gophper-wasm/php/p120.Fn11463
func Fn11463(*base.Module,int32,int32)int32
//go:linkname Fn11514 github.com/mpyw/gophper-wasm/php/p267.Fn11514
func Fn11514(*base.Module,int32,int32,int32,int32)
//go:linkname Fn11538 github.com/mpyw/gophper-wasm/php/p270.Fn11538
func Fn11538(*base.Module,int32,int32,int32)int32
//go:linkname Fn11970 github.com/mpyw/gophper-wasm/php/p254.Fn11970
func Fn11970(*base.Module,int32,int32,int64)int32
//go:linkname Fn13253 github.com/mpyw/gophper-wasm/php/p252.Fn13253
func Fn13253(*base.Module,int32,int32,int32,int32)
//go:linkname Fn13297 github.com/mpyw/gophper-wasm/php/p167.Fn13297
func Fn13297(*base.Module,int32,int64,int32)int32
//go:linkname Fn13327 github.com/mpyw/gophper-wasm/php/p260.Fn13327
func Fn13327(*base.Module,int32,int64)int32
//go:linkname Fn13772 github.com/mpyw/gophper-wasm/php/p271.Fn13772
func Fn13772(*base.Module,int32)int64
//go:linkname Fn13787 github.com/mpyw/gophper-wasm/php/p59.Fn13787
func Fn13787(*base.Module,int32,int32)float64
//go:linkname Fn13803 github.com/mpyw/gophper-wasm/php/p257.Fn13803
func Fn13803(*base.Module,int32)
//go:linkname Fn13852 github.com/mpyw/gophper-wasm/php/p67.Fn13852
func Fn13852(*base.Module,int32,int32,int32)int32
//go:linkname Fn13870 github.com/mpyw/gophper-wasm/php/p268.Fn13870
func Fn13870(*base.Module,int32,int32,int32)
//go:linkname Fn13872 github.com/mpyw/gophper-wasm/php/p269.Fn13872
func Fn13872(*base.Module,int32,int32,int32)
//go:linkname Fn15024 github.com/mpyw/gophper-wasm/php/p225.Fn15024
func Fn15024(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn15087 github.com/mpyw/gophper-wasm/php/p259.Fn15087
func Fn15087(*base.Module)int32
//go:linkname Fn15091 github.com/mpyw/gophper-wasm/php/p258.Fn15091
func Fn15091(*base.Module,int32,int32,int32)int32
//go:linkname Fn15092 github.com/mpyw/gophper-wasm/php/p266.Fn15092
func Fn15092(*base.Module,int32)
//go:linkname Fn15433 github.com/mpyw/gophper-wasm/php/p270.Fn15433
func Fn15433(*base.Module,int32,int32)int32
//go:linkname Fn15578 github.com/mpyw/gophper-wasm/php/p261.Fn15578
func Fn15578(*base.Module,int32)int32
//go:linkname Fn15583 github.com/mpyw/gophper-wasm/php/p263.Fn15583
func Fn15583(*base.Module,int32,int32,int32)int32
//go:linkname Fn15592 github.com/mpyw/gophper-wasm/php/p236.Fn15592
func Fn15592(*base.Module,int32,int32)int32
//go:linkname Fn15597 github.com/mpyw/gophper-wasm/php/p258.Fn15597
func Fn15597(*base.Module,int32,int32)int32
//go:linkname Fn16139 github.com/mpyw/gophper-wasm/php/p269.Fn16139
func Fn16139(*base.Module,int32,int32)
//go:linkname Fn16142 github.com/mpyw/gophper-wasm/php/p232.Fn16142
func Fn16142(*base.Module,int32)
//go:linkname Fn16145 github.com/mpyw/gophper-wasm/php/p226.Fn16145
func Fn16145(*base.Module,int32,int32)
//go:linkname Fn16175 github.com/mpyw/gophper-wasm/php/p257.Fn16175
func Fn16175(*base.Module,int32)int32
//go:linkname Fn16188 github.com/mpyw/gophper-wasm/php/p163.Fn16188
func Fn16188(*base.Module,int32,int32)
//go:linkname Fn16215 github.com/mpyw/gophper-wasm/php/p175.Fn16215
func Fn16215(*base.Module,int32,int32)
//go:linkname Fn17281 github.com/mpyw/gophper-wasm/php/p269.Fn17281
func Fn17281(*base.Module,int32)int32
//go:linkname Fn17285 github.com/mpyw/gophper-wasm/php/p220.Fn17285
func Fn17285(*base.Module,int32)
//go:linkname Fn17286 github.com/mpyw/gophper-wasm/php/p240.Fn17286
func Fn17286(*base.Module,int32)
//go:linkname Fn17288 github.com/mpyw/gophper-wasm/php/p171.Fn17288
func Fn17288(*base.Module,int32)int32
//go:linkname Fn17298 github.com/mpyw/gophper-wasm/php/p121.Fn17298
func Fn17298(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn17302 github.com/mpyw/gophper-wasm/php/p192.Fn17302
func Fn17302(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn17305 github.com/mpyw/gophper-wasm/php/p260.Fn17305
func Fn17305(*base.Module,int32)
//go:linkname Fn17307 github.com/mpyw/gophper-wasm/php/p263.Fn17307
func Fn17307(*base.Module,int32)
//go:linkname Fn17308 github.com/mpyw/gophper-wasm/php/p271.Fn17308
func Fn17308(*base.Module)int32
//go:linkname Fn17309 github.com/mpyw/gophper-wasm/php/p271.Fn17309
func Fn17309(*base.Module)int32
//go:linkname Fn17311 github.com/mpyw/gophper-wasm/php/p238.Fn17311
func Fn17311(*base.Module,int32)int32
//go:linkname Fn17312 github.com/mpyw/gophper-wasm/php/p261.Fn17312
func Fn17312(*base.Module,int32,int32)int32
//go:linkname Fn17313 github.com/mpyw/gophper-wasm/php/p272.Fn17313
func Fn17313(*base.Module,int32,int32)int32
//go:linkname Fn17314 github.com/mpyw/gophper-wasm/php/p270.Fn17314
func Fn17314(*base.Module,int32)
//go:linkname Fn17316 github.com/mpyw/gophper-wasm/php/p268.Fn17316
func Fn17316(*base.Module,int32,int32)int32
//go:linkname Fn17317 github.com/mpyw/gophper-wasm/php/p272.Fn17317
func Fn17317(*base.Module,int32,int32,int32)int32
//go:linkname Fn17320 github.com/mpyw/gophper-wasm/php/p209.Fn17320
func Fn17320(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn17326 github.com/mpyw/gophper-wasm/php/p248.Fn17326
func Fn17326(*base.Module,int32,int32)int32
//go:linkname Fn17340 github.com/mpyw/gophper-wasm/php/p271.Fn17340
func Fn17340(*base.Module,int32)int32
//go:linkname Fn17344 github.com/mpyw/gophper-wasm/php/p272.Fn17344
func Fn17344(*base.Module)int32
//go:linkname Fn17345 github.com/mpyw/gophper-wasm/php/p272.Fn17345
func Fn17345(*base.Module,int32)
//go:linkname Fn17351 github.com/mpyw/gophper-wasm/php/p203.Fn17351
func Fn17351(*base.Module,int32,int32,int32)int32
//go:linkname Fn17352 github.com/mpyw/gophper-wasm/php/p260.Fn17352
func Fn17352(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn17364 github.com/mpyw/gophper-wasm/php/p256.Fn17364
func Fn17364(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn17367 github.com/mpyw/gophper-wasm/php/p262.Fn17367
func Fn17367(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn17369 github.com/mpyw/gophper-wasm/php/p268.Fn17369
func Fn17369(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn17370 github.com/mpyw/gophper-wasm/php/p269.Fn17370
func Fn17370(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn17371 github.com/mpyw/gophper-wasm/php/p272.Fn17371
func Fn17371(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn17372 github.com/mpyw/gophper-wasm/php/p268.Fn17372
func Fn17372(*base.Module)int32
//go:linkname Fn17373 github.com/mpyw/gophper-wasm/php/p269.Fn17373
func Fn17373(*base.Module,int32)
//go:linkname Fn17374 github.com/mpyw/gophper-wasm/php/p208.Fn17374
func Fn17374(*base.Module,int32,int32,int32)int32
//go:linkname Fn17376 github.com/mpyw/gophper-wasm/php/p233.Fn17376
func Fn17376(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn17381 github.com/mpyw/gophper-wasm/php/p272.Fn17381
func Fn17381(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn17389 github.com/mpyw/gophper-wasm/php/p268.Fn17389
func Fn17389(*base.Module,int32,int32,int32)int32
//go:linkname Fn17921 github.com/mpyw/gophper-wasm/php/p272.Fn17921
func Fn17921(*base.Module)int32
//go:linkname Fn17927 github.com/mpyw/gophper-wasm/php/p264.Fn17927
func Fn17927(*base.Module,int32)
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
//go:linkname Fn17981 github.com/mpyw/gophper-wasm/php/p266.Fn17981
func Fn17981(*base.Module,int32)
//go:linkname Fn18001 github.com/mpyw/gophper-wasm/php/p258.Fn18001
func Fn18001(*base.Module,int32,int32,int32,int32,int32)int32
//go:linkname Fn18003 github.com/mpyw/gophper-wasm/php/p271.Fn18003
func Fn18003(*base.Module,int32,int32,int32)int32
//go:linkname Fn18127 github.com/mpyw/gophper-wasm/php/p261.Fn18127
func Fn18127(*base.Module,int32,int32,int32)int32
//go:linkname Fn18128 github.com/mpyw/gophper-wasm/php/p139.Fn18128
func Fn18128(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn18689 github.com/mpyw/gophper-wasm/php/p191.Fn18689
func Fn18689(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn18690 github.com/mpyw/gophper-wasm/php/p271.Fn18690
func Fn18690(*base.Module,int32,int32,int32)int32
//go:linkname Fn18691 github.com/mpyw/gophper-wasm/php/p261.Fn18691
func Fn18691(*base.Module,int32,int32,int32)int32
//go:linkname Fn18693 github.com/mpyw/gophper-wasm/php/p237.Fn18693
func Fn18693(*base.Module)int32
//go:linkname Fn18694 github.com/mpyw/gophper-wasm/php/p265.Fn18694
func Fn18694(*base.Module,int32)
//go:linkname Fn18739 github.com/mpyw/gophper-wasm/php/p229.Fn18739
func Fn18739(*base.Module,int32,int32)int32
//go:linkname Fn18826 github.com/mpyw/gophper-wasm/php/p74.Fn18826
func Fn18826(*base.Module,int32,int32,int32)int32
//go:linkname Fn18827 github.com/mpyw/gophper-wasm/php/p74.Fn18827
func Fn18827(*base.Module,int32,int32,int32)int32
//go:linkname Fn18829 github.com/mpyw/gophper-wasm/php/p267.Fn18829
func Fn18829(*base.Module,int32,int32,int32)
//go:linkname Fn18831 github.com/mpyw/gophper-wasm/php/p265.Fn18831
func Fn18831(*base.Module,int32,int32,int32,int32)
//go:linkname Fn18832 github.com/mpyw/gophper-wasm/php/p270.Fn18832
func Fn18832(*base.Module,int32,int32)
//go:linkname Fn19065 github.com/mpyw/gophper-wasm/php/p239.Fn19065
func Fn19065(*base.Module,int32)int32
//go:linkname Fn19279 github.com/mpyw/gophper-wasm/php/p261.Fn19279
func Fn19279(*base.Module,int32,int32)int32
//go:linkname Fn19359 github.com/mpyw/gophper-wasm/php/p216.Fn19359
func Fn19359(*base.Module,int32,int32,int32)int32
//go:linkname Fn19367 github.com/mpyw/gophper-wasm/php/p141.Fn19367
func Fn19367(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn19368 github.com/mpyw/gophper-wasm/php/p237.Fn19368
func Fn19368(*base.Module,int32)int32
//go:linkname Fn19369 github.com/mpyw/gophper-wasm/php/p241.Fn19369
func Fn19369(*base.Module,int32)
//go:linkname Fn19398 github.com/mpyw/gophper-wasm/php/p129.Fn19398
func Fn19398(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn19404 github.com/mpyw/gophper-wasm/php/p200.Fn19404
func Fn19404(*base.Module,int32,int32)int32
//go:linkname Fn19405 github.com/mpyw/gophper-wasm/php/p196.Fn19405
func Fn19405(*base.Module,int32,int32,int32)int32
//go:linkname Fn19410 github.com/mpyw/gophper-wasm/php/p176.Fn19410
func Fn19410(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn19424 github.com/mpyw/gophper-wasm/php/p149.Fn19424
func Fn19424(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn19427 github.com/mpyw/gophper-wasm/php/p266.Fn19427
func Fn19427(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn19428 github.com/mpyw/gophper-wasm/php/p183.Fn19428
func Fn19428(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn19435 github.com/mpyw/gophper-wasm/php/p271.Fn19435
func Fn19435(*base.Module)int32
//go:linkname Fn19436 github.com/mpyw/gophper-wasm/php/p264.Fn19436
func Fn19436(*base.Module,int32)int32
//go:linkname Fn19439 github.com/mpyw/gophper-wasm/php/p271.Fn19439
func Fn19439(*base.Module,int32)
//go:linkname Fn19443 github.com/mpyw/gophper-wasm/php/p74.Fn19443
func Fn19443(*base.Module,int32,int32,int32)int32
//go:linkname Fn19448 github.com/mpyw/gophper-wasm/php/p74.Fn19448
func Fn19448(*base.Module,int32,int32)int32
//go:linkname Fn19451 github.com/mpyw/gophper-wasm/php/p255.Fn19451
func Fn19451(*base.Module,int32,int32)
//go:linkname Fn19452 github.com/mpyw/gophper-wasm/php/p272.Fn19452
func Fn19452(*base.Module,int32)int32
//go:linkname Fn19453 github.com/mpyw/gophper-wasm/php/p270.Fn19453
func Fn19453(*base.Module,int32,int32)int32
//go:linkname Fn19551 github.com/mpyw/gophper-wasm/php/p272.Fn19551
func Fn19551(*base.Module,int32)
//go:linkname Fn19797 github.com/mpyw/gophper-wasm/php/p235.Fn19797
func Fn19797(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn19842 github.com/mpyw/gophper-wasm/php/p272.Fn19842
func Fn19842(*base.Module,int32,int32,int32)int32
//go:linkname Fn19948 github.com/mpyw/gophper-wasm/php/p263.Fn19948
func Fn19948(*base.Module,int32,int32,int32)int32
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
//go:linkname Fn22863 github.com/mpyw/gophper-wasm/php/p25.Fn22863
func Fn22863(*base.Module,int32,int32,int32)
//go:linkname Fn22866 github.com/mpyw/gophper-wasm/php/p25.Fn22866
func Fn22866(*base.Module,int32,int32)int32
//go:linkname Fn22867 github.com/mpyw/gophper-wasm/php/p25.Fn22867
func Fn22867(*base.Module,int32,int64)int32
//go:linkname Fn22868 github.com/mpyw/gophper-wasm/php/p25.Fn22868
func Fn22868(*base.Module,int32,int32,int32)
//go:linkname Fn22877 github.com/mpyw/gophper-wasm/php/p253.Fn22877
func Fn22877(*base.Module,int32,int32)int32
//go:linkname Fn22879 github.com/mpyw/gophper-wasm/php/p136.Fn22879
func Fn22879(*base.Module,int32,int32)
//go:linkname Fn22917 github.com/mpyw/gophper-wasm/php/p153.Fn22917
func Fn22917(*base.Module,int32,int32,int64,int32,int32)int32
//go:linkname Fn22991 github.com/mpyw/gophper-wasm/php/p230.Fn22991
func Fn22991(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn23037 github.com/mpyw/gophper-wasm/php/p187.Fn23037
func Fn23037(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn23190 github.com/mpyw/gophper-wasm/php/p185.Fn23190
func Fn23190(*base.Module,int32,int32,int32)int32
//go:linkname Fn23193 github.com/mpyw/gophper-wasm/php/p100.Fn23193
func Fn23193(*base.Module,int32,int32)int32
//go:linkname Fn23207 github.com/mpyw/gophper-wasm/php/p215.Fn23207
func Fn23207(*base.Module,int32,int32)
//go:linkname Fn23282 github.com/mpyw/gophper-wasm/php/p215.Fn23282
func Fn23282(*base.Module,int32,int64)int32
//go:linkname Fn23791 github.com/mpyw/gophper-wasm/php/p250.Fn23791
func Fn23791(*base.Module,int32,int32)
//go:linkname Fn23898 github.com/mpyw/gophper-wasm/php/p61.Fn23898
func Fn23898(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn23899 github.com/mpyw/gophper-wasm/php/p220.Fn23899
func Fn23899(*base.Module,int32)
//go:linkname Fn24015 github.com/mpyw/gophper-wasm/php/p96.Fn24015
func Fn24015(*base.Module,int32)int32
//go:linkname Fn24017 github.com/mpyw/gophper-wasm/php/p179.Fn24017
func Fn24017(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn24018 github.com/mpyw/gophper-wasm/php/p106.Fn24018
func Fn24018(*base.Module,int32,int32)
//go:linkname Fn24019 github.com/mpyw/gophper-wasm/php/p74.Fn24019
func Fn24019(*base.Module,int32,int32,int32,int32)
//go:linkname Fn24116 github.com/mpyw/gophper-wasm/php/p157.Fn24116
func Fn24116(*base.Module,int32,int32,int32)int32
//go:linkname Fn24125 github.com/mpyw/gophper-wasm/php/p187.Fn24125
func Fn24125(*base.Module,int32,int32,int32)
//go:linkname Fn24126 github.com/mpyw/gophper-wasm/php/p150.Fn24126
func Fn24126(*base.Module,int32,int32,int32,int32)
//go:linkname Fn24127 github.com/mpyw/gophper-wasm/php/p71.Fn24127
func Fn24127(*base.Module,int32,int32,int32,int32,int64)int32
//go:linkname Fn24128 github.com/mpyw/gophper-wasm/php/p181.Fn24128
func Fn24128(*base.Module,int32,int32,int64)
//go:linkname Fn24129 github.com/mpyw/gophper-wasm/php/p187.Fn24129
func Fn24129(*base.Module,int32,int32)
//go:linkname Fn24130 github.com/mpyw/gophper-wasm/php/p179.Fn24130
func Fn24130(*base.Module,int32,int32,int32)
//go:linkname Fn24131 github.com/mpyw/gophper-wasm/php/p170.Fn24131
func Fn24131(*base.Module,int32,int32)
//go:linkname Fn24132 github.com/mpyw/gophper-wasm/php/p174.Fn24132
func Fn24132(*base.Module,int32,int32,int32)
//go:linkname Fn24181 github.com/mpyw/gophper-wasm/php/p238.Fn24181
func Fn24181(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn26984 github.com/mpyw/gophper-wasm/php/p166.Fn26984
func Fn26984(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32
//go:linkname Fn26988 github.com/mpyw/gophper-wasm/php/p267.Fn26988
func Fn26988(*base.Module,int32,int32)int32
//go:linkname Fn26989 github.com/mpyw/gophper-wasm/php/p259.Fn26989
func Fn26989(*base.Module,int32)
//go:linkname Fn27000 github.com/mpyw/gophper-wasm/php/p268.Fn27000
func Fn27000(*base.Module,int32,int32,int32,int32)int32
//go:linkname Fn27004 github.com/mpyw/gophper-wasm/php/p179.Fn27004
func Fn27004(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)
//go:linkname Fn36475 github.com/mpyw/gophper-wasm/php/p201.Fn36475
func Fn36475(*base.Module,int32,int32,int32)int32
//go:linkname Fn36532 github.com/mpyw/gophper-wasm/php/p263.Fn36532
func Fn36532(*base.Module,int32)
//go:linkname Fn36536 github.com/mpyw/gophper-wasm/php/p249.Fn36536
func Fn36536(*base.Module,int32,int32)int32
//go:linkname Fn36538 github.com/mpyw/gophper-wasm/php/p264.Fn36538
func Fn36538(*base.Module,int32)
//go:linkname Fn36558 github.com/mpyw/gophper-wasm/php/p273.Fn36558
func Fn36558(*base.Module,int32)int32
//go:linkname Fn36968 github.com/mpyw/gophper-wasm/php/p160.Fn36968
func Fn36968(*base.Module,int32,int32)
//go:linkname Fn36970 github.com/mpyw/gophper-wasm/php/p140.Fn36970
func Fn36970(*base.Module,int32,int32,int32)
//go:linkname Fn36971 github.com/mpyw/gophper-wasm/php/p128.Fn36971
func Fn36971(*base.Module,int32,int32,int32)
//go:linkname Fn36973 github.com/mpyw/gophper-wasm/php/p161.Fn36973
func Fn36973(*base.Module,int32,int32)int32
//go:linkname Fn36975 github.com/mpyw/gophper-wasm/php/p173.Fn36975
func Fn36975(*base.Module,int32,int32)
//go:linkname Fn36977 github.com/mpyw/gophper-wasm/php/p128.Fn36977
func Fn36977(*base.Module,int32,int32,int32)
//go:linkname Fn36978 github.com/mpyw/gophper-wasm/php/p109.Fn36978
func Fn36978(*base.Module,int32,int32)
//go:linkname Fn37099 github.com/mpyw/gophper-wasm/php/p235.Fn37099
func Fn37099(*base.Module,int32,int32,int32,int32,int32)
//go:linkname Fn37104 github.com/mpyw/gophper-wasm/php/p261.Fn37104
func Fn37104(*base.Module,int32,int32,int32)int32
//go:linkname Fn37205 github.com/mpyw/gophper-wasm/php/p177.Fn37205
func Fn37205(*base.Module,int32,float64,int32,int32,int32,int32,int32)
//go:linkname Fn37887 github.com/mpyw/gophper-wasm/php/p143.Fn37887
func Fn37887(*base.Module,float64,float64)float64
//go:linkname Fn37979 github.com/mpyw/gophper-wasm/php/p263.Fn37979
func Fn37979(*base.Module,int32,int32,int32)int64
//go:linkname Fn37983 github.com/mpyw/gophper-wasm/php/p267.Fn37983
func Fn37983(*base.Module,int32,int32,int32)int32
//go:linkname Fn37997 github.com/mpyw/gophper-wasm/php/p172.Fn37997
func Fn37997(*base.Module,int32)int32
//go:linkname Fn38022 github.com/mpyw/gophper-wasm/php/p67.Fn38022
func Fn38022(*base.Module,int32)int32
//go:linkname Fn38023 github.com/mpyw/gophper-wasm/php/p130.Fn38023
func Fn38023(*base.Module,int32)
