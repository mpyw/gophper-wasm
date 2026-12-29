//go:build !arm64 && !amd64

package p115
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p114"
"unsafe"
)
func Fn975(m*base.Module,l0 int32)int32{var a int32
switch l0{case 0:goto a
case 1:goto b
case 2,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66,67,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,90,91,92,93,94,95,96,97,98,99,100,101,102,103,104,105,106,107,108,109,110,111,112,113,114,115,116,117,118,119,120,121,122,123,124,125,126,127,149,150,151,152,153,154,155,156,157,158,159,160,161,162,163,164,165,166,167,168,169,170,171,172,173,174,175,176,177,178,179,180,181,182,183,184,185,186,187,188,189,190,191,192,193,194,195,196,197,198,199,200,201,202,203,204,205,206,207,208,209,210,211,212,213,214,215,216,217,218,219,220,221,222,223,224,225,226,227,228,229,230,231,232,233,234,235,236,237,238,239,240,241,242,243,244,245,246,247,248,249,250,251,252,253,254,259,260,262,265,288,289,290,291,292,293,294,295,296,297,298,299,300,301,302,303,304,305,306,307,308,309,310,311,312,313,314,315,316,317,318,319,320,321,322,323,324,325,326,327,328,329,330,331,332,333,334,335,336,337,338,339,340,341,342,343,344,345,346,347,348,349,350,351,352,353,354,355,356,357,358,359,360,361,362,363,364,365,366,367,368,369,370,371,372,373,374,375,376,377,378,379,380,381,382,383,384,385,386,387,388,389,390,391,392,393,394,395,396,397,398,399,400,401,402,403,404,405,406,407,408,409,410,411,412,413,414,415,416,417,418,419,420,421,422,423,424,425,426,427,428,429,430,431,432,433,434,435,436,437,438,439,440,441,442,443,444,445,446,447,448,449,450,451,452,453,454,455,456,457,458,459,460,461,462,463,464,465,466,467,468,469,470,471,472,473,474,475,476,477,478,479,480,481,482,483,484,485,486,487,488,489,490,491,492,493,494,495,496,497,498,499,500,501,502,503,504,505,506,507,510,511,522,523,524,525,530,531,550,551,552,553,554,555,556,557,558,559,560,561,562,563,564,565,566,567,568,569,570,571,572,573,574,575,576,577,578,579,580,581,582,583,584,585,586,587,588,589,590,591,592,593,594,595,596,597,598,599,600,601,602,603,604,605,606,607,608,609,610,611,612,613,614,615,616,617,618,619,620,621,622,623,624,625,626,627,628,629,630,631,632,633,634,635,636,637,638,639,640,641,642,643,644,645,646,647,648,649,650,651,652,653,654,655,656,657,658,659,660,661,662,663,664,665,666,667,668,669,670,671,672,673,674,675,676,677,678,679,680,681,682,683,684,685,686,687,688,689,690,691,692,693,694,695,696,697,698,699,700,701,702,703,704,705,706,707,708,709,710,711,712,713,714,715,716,717,718,719,720,721,722,723,724,725,726,727,728,729,730,731,732,733,734,735,736,737,738,739,740,741,742,743,744,745,746,747,748,749,750,751,752,753,754,755,756,757,758,759,760,761,762,763,764,765,766,767,777,778,779,780,781,782,783,784,785,786,787,788,789,790,791,792,793,794,795,796,797,798,799,800,801,802,803,804,805,806,807,808,809,810,811,812,813,814,815,816,817,818,819,820,821,822,823,824,825,826,827,828,829,830,831,832,833,834,835,836,837,838,839,840,841,842,843,844,845,846,847,848,849,850,851,852,853,854,855,856,857,858,859,860,861,862,863,864,865,866,867,868,869,870,871,872,873,874,875,876,877,878,879,880,881,882,883,884,885,886,887,888,889,890,891,892,893,894,895,896,897,898,899,900,901,902,903,904,905,906,907,908,909,910,911,912,913,914,915,916,917,918,919,920,921,922,923,924,925,926,927,928,929,930,931,932,933,934,935,936,937,938,939,940,941,942,943,944,945,946,947,948,949,950,951,952,953,954,955,956,957,958,959,960,961,962,963,964,965,966,967,968,969,970,971,972,973,974,975,976,977,978,979,980,981,982,983,984,985,986,987,988,989,990,991,992,993,994,995,996,997,998,999,1000,1001,1002,1003,1004,1005,1006,1007,1008,1009,1010,1011,1012,1013,1014,1015,1016,1017,1018,1019,1020,1021,1022,1023:goto c
case 3:goto d
case 68:goto e
case 69:goto f
case 70:goto g
case 71:goto h
case 72:goto i
case 73:goto j
case 128:a=9183039
goto k
case 129:goto l
case 130:goto m
case 131:goto n
case 132:goto o
case 133:goto p
case 134:goto q
case 135:goto r
case 136:goto s
case 137:goto t
case 138:goto u
case 139:goto v
case 140:goto w
case 141:goto x
case 142:goto y
case 143:goto z
case 144:goto A
case 145:goto B
case 146:goto C
case 147:goto D
case 148:goto E
case 255:goto F
case 256:goto G
case 257:goto H
case 258:goto I
case 261:goto J
case 263:goto K
case 264:goto L
case 266:goto M
case 267:goto N
case 268:goto O
case 269:goto P
case 270:goto Q
case 271:goto R
case 272:goto S
case 273:goto T
case 274:goto U
case 275:goto V
case 276:goto W
case 277:goto X
case 278:goto Y
case 279:goto Z
case 280:goto aa
case 281:goto ab
case 282:goto ac
case 283:goto ad
case 284:goto ae
case 285:goto af
case 286:goto ag
case 287:goto ah
case 508:goto ai
case 509:goto aj
case 512:goto ak
case 513:goto al
case 514:goto am
case 515:goto an
case 516:goto ao
case 517:goto ap
case 518:goto aq
case 519:goto ar
case 520:goto as
case 521:goto at
case 526:goto au
case 527:goto av
case 528:goto aw
case 529:goto ax
case 532:goto ay
case 533:goto az
case 534:goto aA
case 535:goto aB
case 536:goto aC
case 537:goto aD
case 538:goto aE
case 539:goto aF
case 540:goto aG
case 541:goto aH
case 542:goto aI
case 543:goto aJ
case 544:goto aK
case 545:goto aL
case 546:goto aM
case 547:goto aN
case 548:goto aO
case 549:goto aP
case 768:goto aQ
case 769:goto aR
case 770:goto aS
case 771:goto aT
case 772:goto aU
case 773:goto aV
case 774:goto aW
case 775:goto aX
case 776:goto aY
case 1024:goto aZ
case 1025:goto a0
case 1026:goto a1
case 1027:goto a2
default:}
switch l0-2048{case 0:goto a3
case 1:goto a4
case 2:goto a5
default:}
if l0==1536{goto a6
}
c:a=0
k:return a
a6:return 9255561
a1:return 9294266
a0:return 9277224
aZ:return 9228810
aV:return 9277095
aU:return 9167278
aT:return 9264808
aS:return 9262476
aR:return 9262400
aQ:return 9262358
aP:return 9277696
aO:return 9253598
aN:return 9276642
aM:return 9290908
aL:return 9293043
aK:return 9222586
aJ:return 9254695
aI:return 9308671
aH:return 9308134
aG:return 9308219
aF:return 9193666
aX:return 9254642
aW:return 9236923
a2:return 9254661
aE:return 9295852
aD:return 9294284
aC:return 9276537
aB:return 9254679
aA:return 9301993
az:return 9301979
ay:return 9321877
ax:return 9312517
aw:return 9284909
av:return 9177478
au:return 9254623
at:return 9237744
as:return 9237789
ar:return 9286216
aq:return 9249956
ap:return 9182540
ao:return 9262289
an:return 9237982
am:return 9237929
al:return 9237916
ak:return 9254140
aY:return 9236857
ah:return 9172501
V:return 9300355
ag:return 9289935
af:return 9269342
ae:return 9240799
ad:return 9177127
ac:return 9241570
ab:return 9232382
aa:return 9286083
Z:return 9263340
Y:return 9243301
X:return 9194508
W:return 9265990
U:return 9253826
T:return 9323074
S:return 9321523
R:return 9323105
Q:return 9321574
P:return 9237727
O:return 9263789
N:return 9187905
aj:return 9191881
ai:return 9298189
M:return 9322934
L:return 9194441
K:return 9166831
J:return 9184177
I:return 9269002
H:return 9182526
G:return 9235195
d:return 9185020
b:return 9296010
a:return 9182629
j:return 9267141
h:return 9208313
i:return 9321493
g:return 9311007
f:return 9294574
e:return 9263543
a5:return 9296595
a4:return 9235292
a3:return 9299651
E:return 9182958
D:return 9237032
C:return 9183056
B:return 9245712
A:return 9248567
z:return 9293031
y:return 9211761
x:return 9183079
w:return 9263481
v:return 9263462
u:return 9263506
t:return 9219906
s:return 9182981
r:return 9183020
q:return 9183000
p:return 9285487
o:return 9182797
n:return 9182872
m:return 9182841
l:return 9172968
F:return 9182764
}
func Fn5144(m*base.Module,l0 int32){a:=m.M
var K,L,N,b,O,i,P,j,Q,k,R,l,S,n,T,o int32
var U,V,p,W,X,q,Y,Z,aa,r,s,ab,ac,ad,ae,t int32
var u,af,ag,g,ah,ai,aj,ak,al,am,an,ao,v,ap,aq,ar int32
var as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE,aF,aG,aH int32
var aI,aJ,c,aK,aL,aM,aN,aO,aP,w,aQ,aR,aS,aT,aU,aV int32
var h,aW,aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba int32
var bb,bc,bd,be,bf,bg,bh,bi,bj,bk,bl,x,bm,bn,d,bo int32
var bp,y,bq,z,br,bs,A,bt,e,bu,bv,B,bw,C,bx,by int32
var bz,D,bA,f,bB,bC,E,bD,F,bE,bF,bG,bH int32
var bI,bJ,G,bK,H,bL,bM,bN,bO,bP,bQ,I,J int64
_,_,_,_,_,_,_,_,_,_,_,_,_=am,ar,ax,aC,aH,aN,aS,aX,a2,a7,bb,bf,bj
K=m.G0
L=m.G4
if K-L<65536{goto f
}
N=m.G0
b=N-688
m.G0=b
Fn9005(m)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(b)+640)=8855302
i=8852719
P=int32(*(*uint8)(unsafe.Add(a,_consts[0])))
if P&1!=0{goto g
}
j=9065922
h:Q=int32(*(*uint8)(unsafe.Add(a,_consts[1])))
if Q!=0{goto i
}
k=j
j: *_i32(a,uint32(b)+644)=k
Fn9007(m,2,b+640)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(b)+624)=8726024
bI= *(*int64)(unsafe.Add(a,_consts[2]))
if bI!=0{goto k
}
l=9065922
l:S=int32(*(*uint8)(unsafe.Add(a,_consts[3])))
if S&1!=0{goto m
}
n=9065922
n:T=int32(*(*uint8)(unsafe.Add(a,_consts[4])))
if T!=0{goto o
}
o=9065922
p: *_i32(a,uint32(b)+628)=o
Fn9007(m,2,b+624)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(b)+608)=8958768
V=int32(*(*uint8)(unsafe.Add(a,_consts[0])))
if V!=0{goto q
}
p=9067000
r: *_i32(a,uint32(b)+612)=p
Fn9007(m,2,b+608)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(b)+592)=8958757
X= *(*int32)(unsafe.Add(a,_consts[5]))
if X!=0{goto s
}
q=9065922
t: *_i32(a,uint32(b)+596)=q
Fn9007(m,2,b+592)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(b)+580)=8954513
*_i32(a,uint32(b)+576)=9193416
Fn9007(m,2,b+576)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa=int32(*(*uint8)(unsafe.Add(a,_consts[0])))
if aa==1{goto u
}
ae=int32(*(*uint8)(unsafe.Add(a,_consts[4])))
if ae!=1{goto b
}
t= *(*int32)(unsafe.Add(a,_consts[6]))
u=0
af=int32(*(*uint8)(unsafe.Add(a,_consts[3])))
if base.B2i32(t==u)&base.B2i32(af==1)==u{goto v
}
g=Fn11941(m,9423722,12)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(b)+548)=9267225
*_i32(a,uint32(b)+544)=8687090
Fn9007(m,2,b+544)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *(*int32)(unsafe.Add(a,_consts[7]))
*_i32(a,uint32(b)+532)=aj
*_i32(a,uint32(b)+528)=8799318
Fn9007(m,2,b+528)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al= *(*int32)(unsafe.Add(a,_consts[8]))
bJ= *_i64(a,uint32(al))
*_i64(a,uint32(b)+512)=bJ
am=Fn11088(m,b+656,32,8442292,b+512)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
*_i32(a,uint32(b)+496)=8540900
*_i32(a,uint32(b)+500)=b+656
Fn9007(m,2,b+496)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
v= *(*int32)(unsafe.Add(a,_consts[8]))
G= *_i64(a,uint32(v)+8)
ap= *(*int32)(unsafe.Add(a,_consts[9]))
aq=int32(*_u8(a,uint32(ap)+16))
if aq!=0{goto w
}
bK= *_i64(a,uint32(v)+16)
H=G-bK
x: *_i64(a,uint32(b)+480)=H
ar=Fn11088(m,b+656,32,8442292,b+480)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
*_i32(a,uint32(b)+464)=8586711
*_i32(a,uint32(b)+468)=b+656
Fn9007(m,2,b+464)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
bL= *(*int64)(unsafe.Add(a,_consts[10]))
au= *(*int32)(unsafe.Add(a,_consts[9]))
av= *_i32(a,uint32(au)+8)
aw= *(*int32)(unsafe.Add(a,_consts[9]))
bM=int64(*_u32(a,uint32(aw)+12))
*_i64(a,uint32(b)+448)=bL-(base.I64_extend_i32_u(av)+bM)
ax=Fn11088(m,b+656,32,9012999,b+448)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
*_i32(a,uint32(b)+432)=8402604
*_i32(a,uint32(b)+436)=b+656
Fn9007(m,2,b+432)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA= *(*int32)(unsafe.Add(a,_consts[9]))
aB= *_i32(a,uint32(aA)+8)
*_i32(a,uint32(b)+416)=aB
aC=Fn11088(m,b+656,32,8441389,b+416)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
*_i32(a,uint32(b)+400)=8402561
*_i32(a,uint32(b)+404)=b+656
Fn9007(m,2,b+400)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
aF= *(*int32)(unsafe.Add(a,_consts[9]))
aG= *_i32(a,uint32(aF)+12)
*_i32(a,uint32(b)+384)=aG
aH=Fn11088(m,b+656,32,8441389,b+384)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
*_i32(a,uint32(b)+368)=8402573
*_i32(a,uint32(b)+372)=b+656
Fn9007(m,2,b+368)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
c= *(*int32)(unsafe.Add(a,_consts[8]))
aK= *_i32(a,uint32(c)+152)
if aK==0{h=c
goto e
}
aL= *_i32(a,uint32(c)+160)
if aL==0{h=c
goto e
}
aM= *_i32(a,uint32(c)+156)
*_i32(a,uint32(b)+352)=aM-c-168
aN=Fn11088(m,b+656,32,8441389,b+352)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
*_i32(a,uint32(b)+336)=8402587
*_i32(a,uint32(b)+340)=b+656
Fn9007(m,2,b+336)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
w= *(*int32)(unsafe.Add(a,_consts[8]))
aQ= *_i32(a,uint32(w)+160)
aR= *_i32(a,uint32(w)+156)
*_i32(a,uint32(b)+320)=aQ-aR
aS=Fn11088(m,b+656,32,8441389,b+320)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
*_i32(a,uint32(b)+304)=8402544
*_i32(a,uint32(b)+308)=b+656
Fn9007(m,2,b+304)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
aV= *(*int32)(unsafe.Add(a,_consts[8]))
h=aV
e:aW= *_i32(a,uint32(h)+64)
*_i32(a,uint32(b)+288)=aW
aX=Fn11088(m,b+656,32,8447544,b+288)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
*_i32(a,uint32(b)+272)=8534512
*_i32(a,uint32(b)+276)=b+656
Fn9007(m,2,b+272)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
a0= *(*int32)(unsafe.Add(a,_consts[8]))
a1= *_i32(a,uint32(a0)+56)
*_i32(a,uint32(b)+256)=a1
a2=Fn11088(m,b+656,32,8447544,b+256)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
*_i32(a,uint32(b)+240)=8528385
*_i32(a,uint32(b)+244)=b+656
Fn9007(m,2,b+240)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
a5= *(*int32)(unsafe.Add(a,_consts[8]))
a6= *_i32(a,uint32(a5)+60)
*_i32(a,uint32(b)+224)=a6
a7=Fn11088(m,b+656,32,8447544,b+224)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
*_i32(a,uint32(b)+208)=8527962
*_i32(a,uint32(b)+212)=b+656
Fn9007(m,2,b+208)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ba= *(*int32)(unsafe.Add(a,_consts[8]))
bN= *_i64(a,uint32(ba)+24)
*_i64(a,uint32(b)+192)=bN
bb=Fn11088(m,b+656,32,8442292,b+192)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
*_i32(a,uint32(b)+176)=8534144
*_i32(a,uint32(b)+180)=b+656
Fn9007(m,2,b+176)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
be= *(*int32)(unsafe.Add(a,_consts[8]))
bO= *_i64(a,uint32(be)+32)
*_i64(a,uint32(b)+160)=bO
bf=Fn11088(m,b+656,32,8442292,b+160)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
*_i32(a,uint32(b)+144)=8534109
*_i32(a,uint32(b)+148)=b+656
Fn9007(m,2,b+144)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
bi= *(*int32)(unsafe.Add(a,_consts[8]))
bP= *_i64(a,uint32(bi)+40)
*_i64(a,uint32(b)+128)=bP
bj=Fn11088(m,b+656,32,8442292,b+128)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
*_i32(a,uint32(b)+112)=8534128
*_i32(a,uint32(b)+116)=b+656
Fn9007(m,2,b+112)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
x= *_i32(a,uint32(g))
bm= *_i32(a,uint32(x)+16)
bn= *(*int32)(unsafe.Add(a,_consts[8]))
bQ= *_i64(a,uint32(bn)+80)
d=Fn170(m,x+20,bm,bQ,1)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
*_i32(a,uint32(b)+96)=8930564
*_i32(a,uint32(b)+100)=d+20
Fn9007(m,2,b+96)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
y= *_i32(a,uint32(d)+4)
if y&64!=0{goto d
}
bq= *_i32(a,uint32(d))
z=bq-1
*_i32(a,uint32(d))=z
if z!=0{goto d
}
if y&128!=0{goto y
}
Fn11415(m,d)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
d:bs= *(*int32)(unsafe.Add(a,_consts[8]))
I= *_i64(a,uint32(bs)+88)
if I!=0{goto z
}
*_i32(a,uint32(b)+68)=8926596
*_i32(a,uint32(b)+64)=8930522
Fn9007(m,2,b- -64)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
c:bz= *(*int32)(unsafe.Add(a,_consts[8]))
J= *_i64(a,uint32(bz)+96)
if J!=0{goto A
}
*_i32(a,uint32(b)+36)=8926596
*_i32(a,uint32(b)+32)=8930540
Fn9007(m,2,b+32)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
b:Fn9008(m)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
Fn11006(m,l0)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
m.G0=b+688
return
f:base.Wasm_trap_unreachable()
for{}
a:return
g:j=i
goto h
i:k=i
goto j
k:l=9067000
goto l
m:n=l
goto n
o:o=n
goto p
q:p=9065922
goto r
s:q=9067000
goto t
u:r= *(*int32)(unsafe.Add(a,_consts[6]))
s=0
ab=int32(*(*uint8)(unsafe.Add(a,_consts[3])))
if base.B2i32(r==s)&base.B2i32(ab==1)==s{goto B
}
*_i32(a,uint32(b)+4)=9267225
*_i32(a,uint32(b))=8687090
Fn9007(m,2,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto b
B: *_i32(a,uint32(b)+20)=r
*_i32(a,uint32(b)+16)=9065252
Fn9007(m,2,b+16)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
v: *_i32(a,uint32(b)+564)=t
*_i32(a,uint32(b)+560)=9065252
Fn9007(m,2,b+560)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto b
w:H=G
goto x
y:Fn38023(m,d)
a=m.M
goto d
z:A= *_i32(a,uint32(g))
bt= *_i32(a,uint32(A)+16)
e=Fn170(m,A+20,bt,I,1)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
*_i32(a,uint32(b)+80)=8930522
*_i32(a,uint32(b)+84)=e+20
Fn9007(m,2,b+80)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
B= *_i32(a,uint32(e)+4)
if B&64!=0{goto c
}
bw= *_i32(a,uint32(e))
C=bw-1
*_i32(a,uint32(e))=C
if C!=0{goto c
}
if B&128!=0{goto C
}
Fn11415(m,e)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
goto c
C:Fn38023(m,e)
a=m.M
goto c
A:D= *_i32(a,uint32(g))
bA= *_i32(a,uint32(D)+16)
f=Fn170(m,D+20,bA,J,1)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
*_i32(a,uint32(b)+48)=8930540
*_i32(a,uint32(b)+52)=f+20
Fn9007(m,2,b+48)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
E= *_i32(a,uint32(f)+4)
if E&64!=0{goto b
}
bD= *_i32(a,uint32(f))
F=bD-1
*_i32(a,uint32(f))=F
if F!=0{goto b
}
if E&128!=0{goto D
}
Fn11415(m,f)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
goto b
D:Fn38023(m,f)
a=m.M
goto b
}
func Fn5241(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var o,ar,b,G,H,p,q,as,at,au,av,I,J,c,d,K int32
var aw,ax,ay,az,aA,aB,aC,aD,g,aE,aF,aG,aH,aI,j,L int32
var aJ,N,aK,aL,aM,aN,aO,e,aP,aQ,aR,r,s,t,u,aS int32
var O,P,aT,aU,aV,aW,v,w,x,aX,y,Q,R,aY,aZ,a0 int32
var a1,a2,a3,a4,a5,a6,S,T,U,V,W,a7,a8,a9,ba,bb int32
var bc,bd,be,bf,bg,bh,bi,bj,bk,bl,X,Y,Z,aa,ab,bm int32
var bn,bo,bp,bq,br,i,z,bs,bt,ac,bu,bv,bw,bx,by,bz int32
var k,ad,A,ae,af,B,h,bA,f,bB,C,bC,ag,n,bD,bE int32
var ah,bF,bG,bH,ai,bI,aj,bJ,bK,bL,l,bM,bN,bO,bP,bQ int32
var bR,bS,bT,bU,bV,ak,D,bW,bX,bY,bZ,b0,b1,b2,b3,b4 int32
var b5,b6,b7,al,am,E,an,ao,b8,F,b9,ca,cb,cc,cd,ap int32
var aq,ce int64
_,_,_,_,_,_=at,aw,ay,bG,bU,bX
o=0
ar=m.G0
b=ar-320
m.G0=b
G= -1
H=o
p=o
q=o
l:if G!=1{goto m
}
c=p
d=q
K=H
n:if K==0{goto o
}
*(*int32)(unsafe.Add(a,_consts[11]))=c
*(*int32)(unsafe.Add(a,_consts[12]))=d
*_i32(a,uint32(b)+312)=d
*_i32(a,uint32(b)+316)=c
Fn13874(m)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
*_i32(a,uint32(b)+316)=c
*_i32(a,uint32(b)+312)=d
Fn13875(m)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
*_i32(a,uint32(b)+316)=c
*_i32(a,uint32(b)+312)=d
Fn13860(m)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
f:m.G0=b+320
return ap
p:cc= *_i32(a,uint32(D)+132)
cd= *_i32(a,uint32(cc))
ap=cd
goto f
a:b7=int32(m.ExcTag)
ce=int64(m.ExcVals[0])
m.ExcPending=0
if b7==0{goto q
}
m.ExcPending=1
r:return 0
g: *_i32(a,uint32(b)+316)=c
*_i32(a,uint32(b)+312)=d
l=Fn5162(m)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
base.MemoryCopy(m,l+4,g,int32(156))
*_i32(a,uint32(b)+316)=c
*_i32(a,uint32(b)+312)=d
Fn11460(m,g)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
*_i32(a,uint32(l))=e
bO=int32(*(*uint8)(unsafe.Add(a,_consts[13])))
if bO==1{goto s
}
t:bR=int32(*(*uint8)(unsafe.Add(a,_consts[14])))
if bR==1{goto u
}
v: *_i32(a,uint32(b)+312)=d
*_i32(a,uint32(b)+316)=c
bS=Fn13206(m,0)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
*_i32(a,uint32(b)+312)=d
*_i32(a,uint32(b)+316)=c
bU=27990152
bV= *(*int32)(unsafe.Add(a,_consts[5]))
ak=0
*(*int32)(unsafe.Add(a,_consts[5]))=ak
D=Fn5242(m,l,ak,b+63)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[5]))=bV
*_i32(a,uint32(b)+312)=d
*_i32(a,uint32(b)+316)=c
bX=Fn13206(m,bS)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
bZ=int32(*(*uint8)(unsafe.Add(a,_consts[14])))
if bZ==1{goto w
}
x:b0=int32(*(*uint8)(unsafe.Add(a,_consts[13])))
if b0==1{goto y
}
*_i32(a,uint32(b)+316)=c
*_i32(a,uint32(b)+312)=d
Fn13874(m)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
z: *_i32(a,uint32(b)+316)=c
*_i32(a,uint32(b)+312)=d
Fn13875(m)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
goto p
b:br= *_i32(a,uint32(g)+128)
i= *_i32(a,uint32(br))
z= *_i32(a,uint32(i)+8)
bs=int32(*_u8(a,uint32(z)+4))
if bs&64==0{goto A
}
B:ac= *_i32(a,uint32(i)+84)
bu= *_i32(a,uint32(ac))
*_i32(a,uint32(ac))=bu+1
*_i32(a,uint32(b)+312)=d
*_i32(a,uint32(b)+316)=c
Fn13619(m,g)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
*_i32(a,uint32(b)+316)=c
*_i32(a,uint32(b)+312)=d
Fn11415(m,g)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
bx=int32(*_u8(a,uint32(l3)+6))
if bx&64==0{goto c
}
by=int32(*_u8(a,uint32(l3)))
if by!=2{goto c
}
bz= *_i32(a,uint32(l3)+84)
if bz==0{goto c
}
k= *(*int32)(unsafe.Add(a,_consts[15]))
ad= *_i32(a,uint32(k)+4)
A= *_i32(a,uint32(k))
if 160<=uint32(ad-A){goto C
}
*_i32(a,uint32(b)+316)=c
*_i32(a,uint32(b)+312)=d
ae=176
af=ad-k
if uint32(af)<=uint32(ae){goto D
}
B=af
E:h=Fn11462(m,B)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
*_i32(a,uint32(h)+8)=k
*(*int32)(unsafe.Add(a,_consts[15]))=h
*_i32(a,uint32(h)+4)=h+B
*_i32(a,uint32(h))=h+176
f=h+16
F:base.MemoryCopy(m,f,l3,int32(156))
*_i32(a,uint32(b)+316)=c
*_i32(a,uint32(b)+312)=d
bB=int32(*_u8(a,uint32(f)))
if bB==2{goto G
}
H:n= *_i32(a,uint32(f)+8)
if n==0{goto h
}
bD=int32(*_u8(a,uint32(n)+4))
if bD&64!=0{goto h
}
bE= *_i32(a,uint32(n))
*_i32(a,uint32(n))=bE+1
h: *_i32(a,uint32(b)+316)=c
*_i32(a,uint32(b)+312)=d
ah=Fn11465(m,1,4,0)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
*_i32(a,uint32(ah))=f
*_i32(a,uint32(i)+128)=ah
*_i32(a,uint32(i)+120)=1
c: *_i32(a,uint32(b)+240)=13
*_i32(a,uint32(b)+232)=i
*_i32(a,uint32(b)+312)=d
*_i32(a,uint32(b)+316)=c
bG=Fn13285(m,28090568,e,b+232)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
ai= *_i32(a,uint32(e)+4)
if ai&64!=0{goto d
}
bI= *_i32(a,uint32(e))
aj=bI-1
*_i32(a,uint32(e))=aj
if aj!=0{goto d
}
if ai&128!=0{goto I
}
*_i32(a,uint32(b)+316)=c
*_i32(a,uint32(b)+312)=d
Fn11415(m,e)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
d: *_i32(a,uint32(b)+316)=c
*_i32(a,uint32(b)+312)=d
Fn13874(m)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
*_i32(a,uint32(b)+316)=c
*_i32(a,uint32(b)+312)=d
Fn13875(m)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
ap=i
goto f
i:bi=int32(*(*uint8)(unsafe.Add(a,_consts[16])))
if bi!=0{goto g
}
aq=1
*_i64(a,uint32(b)+296)=aq
*_i64(a,uint32(b)+288)=aq
*_i32(a,uint32(b)+312)=d
*_i32(a,uint32(b)+316)=c
*_i32(a,uint32(b)+280)=0
bj= *(*int32)(unsafe.Add(a,_consts[17]))
*_i32(a,uint32(b)+32)=b+280
bk=Fn14043(m,bj,8,b+32)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
if bk!= -1{goto g
}
*_i32(a,uint32(b)+312)=d
*_i32(a,uint32(b)+316)=c
X= *(*int32)(unsafe.Add(a,_consts[18]))
Y= *(*int32)(unsafe.Add(a,_consts[19]))
if Y==0{goto J
}
aa=Y
K:if uint32(X)<=76{goto L
}
ab=0
M:bm=int32(*_u16(a,uint32(ab<<1)+uint32(_consts[20])))
bn= *_i32(a,uint32(aa)+20)
bo=Fn37851(m,bm+26781896,bn)
a=m.M
*_i32(a,uint32(b)+312)=d
*_i32(a,uint32(b)+316)=c
bp= *(*int32)(unsafe.Add(a,_consts[18]))
*_i32(a,uint32(b)+20)=bp
*_i32(a,uint32(b)+16)=bo
Fn5134(m,4,9537038,b+16)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
goto b
N:bf=int32(*_u16(a,uint32(b)+248))
if bf!=2{goto b
}
bg= *(*int32)(unsafe.Add(a,_consts[8]))
bh=0
*_u8(a,uint32(bg)+113)=uint8(bh)
goto i
m: *_i32(a,uint32(b)+316)=p
*_i32(a,uint32(b)+312)=q
*(*int32)(unsafe.Add(a,_consts[21]))=0
as=1
*(*uint8)(unsafe.Add(a,_consts[22]))=uint8(as)
at=28089328
au= *(*int32)(unsafe.Add(a,_consts[12]))
*(*int32)(unsafe.Add(a,_consts[12]))=b- -64
av= *(*int32)(unsafe.Add(a,_consts[11]))
I=b- -64
J=b+56
if J!=0{*_i32(a,uint32(I)+4)=1
*_i32(a,uint32(I))=J
c=av
d=au
K=0
goto n
}
base.Wasm_trap_unreachable()
for{}
o:aw=28088664
ax= *(*int32)(unsafe.Add(a,_consts[11]))
*(*int32)(unsafe.Add(a,_consts[11]))=ax|270436
*_i32(a,uint32(b)+312)=d
*_i32(a,uint32(b)+316)=c
*(*int32)(unsafe.Add(a,_consts[23]))=l0
ay=28088613
az=int32(*(*uint8)(unsafe.Add(a,_consts[24])))
aA=1
*(*uint8)(unsafe.Add(a,_consts[24]))=uint8(aA)
aB= *(*int32)(unsafe.Add(a,_consts[25]))
aC=int32(*_u8(a,uint32(l1)+4))
if aC&64==0{goto O
}
P: *(*int32)(unsafe.Add(a,_consts[25]))=l1
g=Fn13478(m,2)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
*(*uint8)(unsafe.Add(a,_consts[24]))=uint8(az)
Fn11821(m,aB)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[12]))=d
*(*int32)(unsafe.Add(a,_consts[11]))=c
*_i32(a,uint32(b)+312)=d
*_i32(a,uint32(b)+316)=c
Fn11670(m,l0)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH= *_i32(a,uint32(g)+128)
aI= *_i32(a,uint32(aH))
j= *_i32(a,uint32(aI)+8)
L= *_i32(a,uint32(j)+4)
if L&64!=0{goto e
}
aJ= *_i32(a,uint32(j))
N=aJ-1
*_i32(a,uint32(j))=N
if N!=0{goto e
}
if L&128!=0{goto Q
}
*_i32(a,uint32(b)+316)=c
*_i32(a,uint32(b)+312)=d
Fn11415(m,j)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
e:aL=int32(*_u8(a,uint32(l4)+4))
if aL&64==0{goto R
}
S:aN= *_i32(a,uint32(g)+128)
aO= *_i32(a,uint32(aN))
*_i32(a,uint32(aO)+8)=l4
*_i32(a,uint32(b)+312)=d
*_i32(a,uint32(b)+316)=c
e=Fn11439(m)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
aQ= *(*int32)(unsafe.Add(a,_consts[26]))
*_i32(a,uint32(e)+20)=aQ
aR=int32(*(*uint16)(unsafe.Add(a,_consts[27])))
*_u16(a,uint32(e)+24)=uint16(aR)
r=e+27
s=l2
t=28
T:u=1
aS=int32(*_u8(a,uint32(s&15)+uint32(_consts[28])))
*_u8(a,uint32(r-u))=uint8(aS)
O=r+u
P=int32(uint32(s)>>4)
if P!=0{r=O
s=P
t=t+u
goto T
}
aT=58
*_u8(a,uint32(O-1))=uint8(aT)
aU=int32(*_u8(a,uint32(l3)+6))
if aU&64==0{v=l3
goto j
}
aV=int32(*_u8(a,uint32(l3)))
if aV!=2{v=l3
goto j
}
aW= *_i32(a,uint32(l3)+68)
v=aW
j:w=v
x=t
U:aX=int32(*_u8(a,uint32(w&15)+uint32(_consts[28])))
*_u8(a,uint32(x+e))=uint8(aX)
y=x+1
Q=int32(uint32(w)>>4)
if Q!=0{w=Q
x=y
goto U
}
R=0
*_u8(a,uint32(y+e))=uint8(R)
*_i32(a,uint32(e)+16)=y-20
if l5==R{goto b
}
aY=int32(*(*uint8)(unsafe.Add(a,_consts[1])))
if aY&1==0{goto b
}
aZ=int32(*(*uint8)(unsafe.Add(a,_consts[0])))
if aZ&1!=0{goto b
}
a0=int32(*_u8(a,uint32(l3)))
if a0==2{goto V
}
W:a2= *(*int32)(unsafe.Add(a,_consts[8]))
a3=int32(*_u8(a,uint32(a2)+113))
if a3!=1{goto i
}
*_i64(a,uint32(b)+264)=1
*_i64(a,uint32(b)+256)=2
*_i32(a,uint32(b)+248)=1
*_i32(a,uint32(b)+312)=d
*_i32(a,uint32(b)+316)=c
a4= *(*int32)(unsafe.Add(a,_consts[17]))
*_i32(a,uint32(b)+48)=b+248
a5=Fn14043(m,a4,7,b+48)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if a5!= -1{goto N
}
*_i32(a,uint32(b)+312)=d
*_i32(a,uint32(b)+316)=c
S= *(*int32)(unsafe.Add(a,_consts[18]))
T= *(*int32)(unsafe.Add(a,_consts[19]))
if T==0{goto X
}
V=T
Y:if uint32(S)<=76{goto Z
}
W=0
aa:a7=int32(*_u16(a,uint32(W<<1)+uint32(_consts[20])))
a8= *_i32(a,uint32(V)+20)
a9=Fn37851(m,a7+26781896,a8)
a=m.M
*_i32(a,uint32(b)+312)=d
*_i32(a,uint32(b)+316)=c
ba= *(*int32)(unsafe.Add(a,_consts[18]))
*_i32(a,uint32(b)+4)=ba
*_i32(a,uint32(b))=a9
Fn5134(m,4,9536933,b)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
goto b
O:aD= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=aD+1
goto P
Q:Fn38023(m,j)
a=m.M
goto e
R:aM= *_i32(a,uint32(l4))
*_i32(a,uint32(l4))=aM+1
goto S
V:a1= *_i32(a,uint32(l3)+84)
if a1!=0{goto b
}
goto W
X:U=28255024
*(*int32)(unsafe.Add(a,_consts[19]))=U
V=U
goto Y
Z:W=S
goto aa
J:Z=28255024
*(*int32)(unsafe.Add(a,_consts[19]))=Z
aa=Z
goto K
L:ab=X
goto M
A:bt= *_i32(a,uint32(z))
*_i32(a,uint32(z))=bt+1
goto B
C: *_i32(a,uint32(k))=A+160
f=A
goto F
D:B=ae
goto E
G:C= *_i32(a,uint32(f)+84)
if C!=0{goto ab
}
ac:ag=0
*_i32(a,uint32(f)+72)=ag
*_i32(a,uint32(f)+36)=ag
goto H
ab:bC= *_i32(a,uint32(C))
*_i32(a,uint32(C))=bC+1
goto ac
I:Fn38023(m,e)
a=m.M
goto d
s:bP= *(*int32)(unsafe.Add(a,_consts[21]))
*_i32(a,uint32(l)+300)=bP
bQ= *(*int32)(unsafe.Add(a,_consts[29]))
*_i32(a,uint32(l)+308)=bQ
goto t
u: *_i32(a,uint32(b)+316)=c
*_i32(a,uint32(b)+312)=d
goto v
w: *_i32(a,uint32(b)+316)=c
*_i32(a,uint32(b)+312)=d
goto x
y:b1=0
*(*uint8)(unsafe.Add(a,_consts[22]))=uint8(b1)
*_i32(a,uint32(b)+312)=d
*_i32(a,uint32(b)+316)=c
b2= *_i32(a,uint32(D)+300)
b3= *_i32(a,uint32(D)+308)
Fn13866(m,b2,b3)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
goto z
q:al=int32(ce)
m.G0=b
am= *_i32(a,uint32(al+4))
E= *_i32(a,uint32(al))
an=b+56
ao= *_i32(a,uint32(E)+4)
if ao==0{goto k
}
if an==0{goto k
}
b8= *_i32(a,uint32(E))
if b8==an{goto ad
}
F=0
ae:if F!=0{goto af
}
Fn14365(m,E,am)
a=m.M
cb=m.ExcPending
if cb!=0{goto r
}
base.Wasm_trap_unreachable()
for{}
k:base.Wasm_trap_unreachable()
for{}
ad:F=ao
goto ae
af:b9= *_i32(a,uint32(b)+316)
ca= *_i32(a,uint32(b)+312)
G=F
H=am
p=b9
q=ca
goto l
}
func Fn7654(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var bn,bo,bp,c,d,bq,s,br,t,u,v,bs,w,x,y,bt int32
var z,A,B,bu,C,D,E,bv,F,G,H,bw,I,au,bx,by int32
var bz,bA,J,b,bB,f,av,aw,ax,ay,az,aA,aB,aC,aD,aE int32
var aF,aG,aH,aI,aJ,aK,aL,aM,K,o,aN,bC,L,N,bD,O int32
var p,aO,bE,P,Q,bF,bG,aP,bH,bI,bJ,bK,aQ,aR,bL,j int32
var aS,bM,aT,aU,q,aV,bN,R,S,bO,bP,bQ,bR,bS,bT,aW int32
var aX,bU,aY,bV,bW,bX,T,aZ,bY,h,a0,a1,bZ,b0,k,a2 int32
var b1,a3,U,b2,a4,b3,b4,b5,b6,b7,b8,b9,a5,ca,a6,cb int32
var cc,cd,V,a7,ce,a8,a9,i,cf,cg,l,ba,ch,g,e,ci int32
var W,cj,X,Y,Z,ck,aa,ab,ac,cl,ad,ae,af,cm,ag,ah int32
var ai,cn,aj,ak,al,co,am,bb,cp,cq,cr,cs,bc,ct,cu,cv int32
var bd,be,cw,n,bf,cx,an,bg,r,ao,cy,ap,aq,ar,cz,as int32
var at,cA,cB,cC,cD,bh,bi,bj,cE,cF,cG,cH,cI,bk,cJ,cK int32
var cL,cM int32
var cN,cO,cP,cQ,bl,cR,cS,cT,cU,cV,cW,cX,cY,cZ,c0,c1 int64
var c2,c3,c4,c5,c6,c7,c8,c9,bm int64
_,_,_,_,_,_,_,_,_=by,bS,b4,b6,b8,cq,cC,cF,cH
bn=m.G0
bo=m.G4
if bn-bo<65536{goto z
}
bp=m.G0
c=bp-32
m.G0=c
d=Fn38022(m,52)
a=m.M
bq= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(d)+48)=bq
cN= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(d)+40)=cN
cO= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(d)+32)=cO
cP= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(d)+24)=cP
cQ= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(d)+16)=cQ
bl= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(d)+8)=bl
cR= *_i64(a,uint32(l0))
*_i64(a,uint32(d))=cR
s=base.I32_wrap_i64(bl)
if s!=0{goto A
}
B:v= *_i32(a,uint32(d)+12)
if v!=0{goto C
}
D:y= *_i32(a,uint32(d)+36)
if y!=0{goto E
}
F:B= *_i32(a,uint32(d)+40)
if B!=0{goto G
}
H:E= *_i32(a,uint32(d)+44)
if E!=0{goto I
}
J:H= *_i32(a,uint32(d)+28)
if H==0{goto b
}
if 27823296<=uint32(H){goto K
}
L:I=d+28
au=Fn13251(m,l1,I,4)
a=m.M
if au!=0{goto M
}
*_i32(a,uint32(c)+24)=13
*_i32(a,uint32(c)+16)=I
by=Fn13301(m,l3,c+16)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
b:bA= *_i32(a,uint32(d)+24)
if bA==0{goto c
}
J=base.I32_wrap_i64(base.I64_extend_i32_u(int32(1))*base.I64_extend_i32_u(int32(48)))
b=Fn38022(m,J)
a=m.M
if b==0{goto d
}
bB=int32(*_u8(a,uint32(b-4)))
if bB&3==0{goto d
}
if J==0{goto d
}
base.MemoryFill(m,b,int32(0),J)
d: *_i32(a,uint32(d)+24)=b
f= *_i32(a,uint32(l0)+24)
cS= *_i64(a,uint32(f))
*_i64(a,uint32(b))=cS
cT= *_i64(a,uint32(f)+8)
*_i64(a,uint32(b)+8)=cT
cU= *_i64(a,uint32(f)+16)
*_i64(a,uint32(b)+16)=cU
cV= *_i64(a,uint32(f)+24)
*_i64(a,uint32(b)+24)=cV
cW= *_i64(a,uint32(f)+32)
*_i64(a,uint32(b)+32)=cW
cX= *_i64(a,uint32(f)+40)
*_i64(a,uint32(b)+40)=cX
av= *_i32(a,uint32(b)+4)
if av!=0{goto N
}
O:ax= *_i32(a,uint32(b)+12)
if ax!=0{goto P
}
Q:az= *_i32(a,uint32(b)+8)
if az!=0{goto R
}
S:aB= *_i32(a,uint32(b)+16)
if aB!=0{goto T
}
U:aD= *_i32(a,uint32(b)+20)
if aD!=0{goto V
}
W:aF= *_i32(a,uint32(b)+24)
if aF!=0{goto X
}
Y:aH= *_i32(a,uint32(b)+28)
if aH!=0{goto Z
}
aa:aJ= *_i32(a,uint32(b)+32)
if aJ!=0{goto ab
}
ac:aL= *_i32(a,uint32(b)+36)
if aL!=0{goto ad
}
ae:K= *_i32(a,uint32(b)+40)
if K!=0{goto af
}
ag:O= *_i32(a,uint32(b)+44)
if O!=0{goto ah
}
ai:bG= *_i32(a,uint32(f))
if bG==0{goto c
}
aP=Fn38022(m,56)
a=m.M
*_i32(a,uint32(b))=aP
bH= *_i32(a,uint32(f))
bI= *_i32(a,uint32(bH)+24)
Fn13253(m,aP,bI,5797,1)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
bK= *_i32(a,uint32(l0)+24)
aQ= *_i32(a,uint32(bK))
aR= *_i32(a,uint32(aQ)+20)
if aR==0{goto c
}
bL= *_i32(a,uint32(aQ)+16)
j=bL
aS=aR<<5
aj:bM=int32(*_u8(a,uint32(j+8)))
if bM!=0{goto ak
}
al:aW=32
aX=aS-aW
if aX!=0{j=j+aW
aS=aX
goto aj
}
c:bU= *_i32(a,uint32(d)+16)
if bU==0{goto f
}
aY=Fn38022(m,56)
a=m.M
*_i32(a,uint32(d)+16)=aY
bV= *_i32(a,uint32(l0)+16)
bW= *_i32(a,uint32(bV)+24)
Fn13253(m,aY,bW,5790,1)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
T= *_i32(a,uint32(l0)+16)
aZ= *_i32(a,uint32(T)+20)
if aZ==0{goto f
}
bY= *_i32(a,uint32(T)+16)
h=bY
a0=aZ
a1=0
am:bZ=int32(*_u8(a,uint32(T)+8))
if bZ&4!=0{goto an
}
b0= *_i32(a,uint32(h)+24)
k=b0
a2=h+32
ao:b1=int32(*_u8(a,uint32(h)+8))
if b1!=0{goto ap
}
aq:a5=a0-1
if a5!=0{h=a2
a0=a5
a1=k
goto am
}
f:ca= *_i32(a,uint32(d)+20)
if ca==0{goto g
}
a6=Fn38022(m,56)
a=m.M
*_i32(a,uint32(d)+20)=a6
cb= *_i32(a,uint32(l0)+20)
cc= *_i32(a,uint32(cb)+24)
Fn13253(m,a6,cc,5798,1)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
V= *_i32(a,uint32(l0)+20)
a7= *_i32(a,uint32(V)+20)
if a7==0{goto g
}
ce= *_i32(a,uint32(V)+16)
a8=0
a9=a7
i=ce
ar:cf=int32(*_u8(a,uint32(V)+8))
if cf&4!=0{goto as
}
cg= *_i32(a,uint32(i)+24)
l=cg
ba=i+32
at:ch=int32(*_u8(a,uint32(i)+8))
if ch==0{goto h
}
g= *_i32(a,uint32(i))
e=Fn38022(m,36)
a=m.M
ci= *_i32(a,uint32(g)+32)
*_i32(a,uint32(e)+32)=ci
c7= *_i64(a,uint32(g)+24)
*_i64(a,uint32(e)+24)=c7
c8= *_i64(a,uint32(g)+16)
*_i64(a,uint32(e)+16)=c8
c9= *_i64(a,uint32(g)+8)
*_i64(a,uint32(e)+8)=c9
bm= *_i64(a,uint32(g))
*_i64(a,uint32(e))=bm
W=base.I32_wrap_i64(bm)
if W!=0{goto au
}
av:Z= *_i32(a,uint32(e)+4)
if Z!=0{goto aw
}
ax:ac= *_i32(a,uint32(e)+8)
if ac!=0{goto ay
}
az:af= *_i32(a,uint32(e)+12)
if af!=0{goto aA
}
aB:ai= *_i32(a,uint32(e)+16)
if ai!=0{goto aC
}
aD:al= *_i32(a,uint32(e)+32)
if al==0{goto e
}
if 27823296<=uint32(al){goto aE
}
aF:am=e+32
bb=Fn13251(m,l1,am,4)
a=m.M
if bb!=0{goto aG
}
*_i32(a,uint32(c)+24)=13
*_i32(a,uint32(c)+16)=am
cq=Fn13301(m,l3,c+16)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
e:cs= *_i32(a,uint32(e)+28)
if cs==0{goto i
}
bc=Fn38022(m,56)
a=m.M
*_i32(a,uint32(e)+28)=bc
ct= *_i32(a,uint32(g)+28)
cu= *_i32(a,uint32(ct)+24)
Fn13253(m,bc,cu,5799,1)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
bd= *_i32(a,uint32(g)+28)
be= *_i32(a,uint32(bd)+20)
if be==0{goto i
}
cw= *_i32(a,uint32(bd)+16)
n=cw
bf=be<<5
aH:cx=int32(*_u8(a,uint32(n+8)))
if cx==0{goto j
}
an= *_i32(a,uint32(n+24))
if an==0{goto j
}
bg= *_i32(a,uint32(n))
r=Fn38022(m,8)
a=m.M
*_i64(a,uint32(r))=0
ao= *_i32(a,uint32(bg))
if ao!=0{goto aI
}
aJ:ar= *_i32(a,uint32(bg)+4)
if ar!=0{goto aK
}
aL:cA= *_i32(a,uint32(an)+16)
cB= *_i32(a,uint32(e)+28)
*_i32(a,uint32(c)+24)=13
*_i32(a,uint32(c)+16)=r
cC=Fn13291(m,cB,an+20,cA,c+16)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
j:bh=32
bi=bf-bh
if bi!=0{n=n+bh
bf=bi
goto aH
}
i:bj= *_i32(a,uint32(d)+20)
if l!=0{goto aM
}
*_i32(a,uint32(c)+24)=13
*_i32(a,uint32(c)+16)=e
cH=Fn13301(m,bj,c+16)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
h:bk=a9-1
if bk!=0{a8=l
a9=bk
i=ba
goto ar
}
g:cJ= *_i32(a,uint32(l0)+32)
if cJ!=0{goto aN
}
aO:m.G0=c+32
return d
z:base.Wasm_trap_unreachable()
for{}
A:br=Fn37997(m,s)
a=m.M
t=br+1
u=Fn38022(m,t)
a=m.M
if u==0{goto k
}
if t==0{goto k
}
base.MemoryCopy(m,u,s,t)
k: *_i32(a,uint32(d)+8)=u
goto B
C:bs=Fn37997(m,v)
a=m.M
w=bs+1
x=Fn38022(m,w)
a=m.M
if x==0{goto l
}
if w==0{goto l
}
base.MemoryCopy(m,x,v,w)
l: *_i32(a,uint32(d)+12)=x
goto D
E:bt=Fn37997(m,y)
a=m.M
z=bt+1
A=Fn38022(m,z)
a=m.M
if A==0{goto m
}
if z==0{goto m
}
base.MemoryCopy(m,A,y,z)
m: *_i32(a,uint32(d)+36)=A
goto F
G:bu=Fn37997(m,B)
a=m.M
C=bu+1
D=Fn38022(m,C)
a=m.M
if D==0{goto n
}
if C==0{goto n
}
base.MemoryCopy(m,D,B,C)
n: *_i32(a,uint32(d)+40)=D
goto H
I:bv=Fn37997(m,E)
a=m.M
F=bv+1
G=Fn38022(m,F)
a=m.M
if G==0{goto o
}
if F==0{goto o
}
base.MemoryCopy(m,G,E,F)
o: *_i32(a,uint32(d)+44)=G
goto J
K:bw= *(*int32)(unsafe.Add(a,_consts[30]))
if uint32(H)<uint32(bw<<5+27823296){goto b
}
goto L
M:bx= *_i32(a,uint32(au))
*_i32(a,uint32(I))=bx
goto b
a:return 0
N:aw=Fn38022(m,8)
a=m.M
cY= *_i64(a,uint32(av))
*_i32(a,uint32(b)+4)=aw
*_i64(a,uint32(aw))=cY
goto O
P:ay=Fn38022(m,8)
a=m.M
cZ= *_i64(a,uint32(ax))
*_i32(a,uint32(b)+12)=ay
*_i64(a,uint32(ay))=cZ
goto Q
R:aA=Fn38022(m,8)
a=m.M
c0= *_i64(a,uint32(az))
*_i32(a,uint32(b)+8)=aA
*_i64(a,uint32(aA))=c0
goto S
T:aC=Fn38022(m,8)
a=m.M
c1= *_i64(a,uint32(aB))
*_i32(a,uint32(b)+16)=aC
*_i64(a,uint32(aC))=c1
goto U
V:aE=Fn38022(m,8)
a=m.M
c2= *_i64(a,uint32(aD))
*_i32(a,uint32(b)+20)=aE
*_i64(a,uint32(aE))=c2
goto W
X:aG=Fn38022(m,8)
a=m.M
c3= *_i64(a,uint32(aF))
*_i32(a,uint32(b)+24)=aG
*_i64(a,uint32(aG))=c3
goto Y
Z:aI=Fn38022(m,8)
a=m.M
c4= *_i64(a,uint32(aH))
*_i32(a,uint32(b)+28)=aI
*_i64(a,uint32(aI))=c4
goto aa
ab:aK=Fn38022(m,8)
a=m.M
c5= *_i64(a,uint32(aJ))
*_i32(a,uint32(b)+32)=aK
*_i64(a,uint32(aK))=c5
goto ac
ad:aM=Fn38022(m,8)
a=m.M
c6= *_i64(a,uint32(aL))
*_i32(a,uint32(b)+36)=aM
*_i64(a,uint32(aM))=c6
goto ae
af:o=Fn38022(m,8)
a=m.M
*_i64(a,uint32(o))=0
aN= *_i32(a,uint32(K))
bC=Fn37997(m,aN)
a=m.M
L=bC+1
N=Fn38022(m,L)
a=m.M
if N==0{goto p
}
if L==0{goto p
}
base.MemoryCopy(m,N,aN,L)
p: *_i32(a,uint32(o))=N
*_i32(a,uint32(b)+40)=o
bD=int32(*_u8(a,uint32(K)+4))
*_u8(a,uint32(o)+4)=uint8(bD)
goto ag
ah:p=Fn38022(m,8)
a=m.M
*_i64(a,uint32(p))=0
aO= *_i32(a,uint32(O))
bE=Fn37997(m,aO)
a=m.M
P=bE+1
Q=Fn38022(m,P)
a=m.M
if Q==0{goto q
}
if P==0{goto q
}
base.MemoryCopy(m,Q,aO,P)
q: *_i32(a,uint32(p))=Q
*_i32(a,uint32(b)+44)=p
bF=int32(*_u8(a,uint32(O)+4))
*_u8(a,uint32(p)+4)=uint8(bF)
goto ai
ak:aT= *_i32(a,uint32(j+24))
aU= *_i32(a,uint32(j))
q=Fn38022(m,8)
a=m.M
*_i64(a,uint32(q))=0
aV= *_i32(a,uint32(aU))
bN=Fn37997(m,aV)
a=m.M
R=bN+1
S=Fn38022(m,R)
a=m.M
if S==0{goto r
}
if R==0{goto r
}
base.MemoryCopy(m,S,aV,R)
r: *_i32(a,uint32(q))=S
bO=int32(*_u8(a,uint32(aU)+4))
*_u8(a,uint32(q)+4)=uint8(bO)
bP= *_i32(a,uint32(aT)+16)
bQ= *_i32(a,uint32(d)+24)
bR= *_i32(a,uint32(bQ))
*_i32(a,uint32(c)+24)=13
*_i32(a,uint32(c)+16)=q
bS=Fn13291(m,bR,aT+20,bP,c+16)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
goto al
an:k=a1
a2=h+16
goto ao
ap:a3= *_i32(a,uint32(h))
*_i32(a,uint32(c)+12)=a3
U=Fn7654(m,a3,l1,l2,l3)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
a4= *_i32(a,uint32(d)+16)
if k!=0{goto aP
}
*_i32(a,uint32(c)+24)=13
*_i32(a,uint32(c)+16)=U
b6=Fn13301(m,a4,c+16)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
aQ: *_i32(a,uint32(c)+24)=13
*_i32(a,uint32(c)+16)=U
b8=Fn13291(m,l1,c+12,4,c+16)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
goto aq
aP:b3= *_i32(a,uint32(k)+16)
*_i32(a,uint32(c)+24)=13
*_i32(a,uint32(c)+16)=U
b4=Fn13291(m,a4,k+20,b3,c+16)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
goto aQ
as:l=a8
ba=i+16
goto at
au:cj=Fn37997(m,W)
a=m.M
X=cj+1
Y=Fn38022(m,X)
a=m.M
if Y==0{goto s
}
if X==0{goto s
}
base.MemoryCopy(m,Y,W,X)
s: *_i32(a,uint32(e))=Y
goto av
aw:ck=Fn37997(m,Z)
a=m.M
aa=ck+1
ab=Fn38022(m,aa)
a=m.M
if ab==0{goto t
}
if aa==0{goto t
}
base.MemoryCopy(m,ab,Z,aa)
t: *_i32(a,uint32(e)+4)=ab
goto ax
ay:cl=Fn37997(m,ac)
a=m.M
ad=cl+1
ae=Fn38022(m,ad)
a=m.M
if ae==0{goto u
}
if ad==0{goto u
}
base.MemoryCopy(m,ae,ac,ad)
u: *_i32(a,uint32(e)+8)=ae
goto az
aA:cm=Fn37997(m,af)
a=m.M
ag=cm+1
ah=Fn38022(m,ag)
a=m.M
if ah==0{goto v
}
if ag==0{goto v
}
base.MemoryCopy(m,ah,af,ag)
v: *_i32(a,uint32(e)+12)=ah
goto aB
aC:cn=Fn37997(m,ai)
a=m.M
aj=cn+1
ak=Fn38022(m,aj)
a=m.M
if ak==0{goto w
}
if aj==0{goto w
}
base.MemoryCopy(m,ak,ai,aj)
w: *_i32(a,uint32(e)+16)=ak
goto aD
aE:co= *(*int32)(unsafe.Add(a,_consts[30]))
if uint32(al)<uint32(co<<5+27823296){goto e
}
goto aF
aG:cp= *_i32(a,uint32(bb))
*_i32(a,uint32(am))=cp
goto e
aI:cy=Fn37997(m,ao)
a=m.M
ap=cy+1
aq=Fn38022(m,ap)
a=m.M
if aq==0{goto x
}
if ap==0{goto x
}
base.MemoryCopy(m,aq,ao,ap)
x: *_i32(a,uint32(r))=aq
goto aJ
aK:cz=Fn37997(m,ar)
a=m.M
as=cz+1
at=Fn38022(m,as)
a=m.M
if at==0{goto y
}
if as==0{goto y
}
base.MemoryCopy(m,at,ar,as)
y: *_i32(a,uint32(r)+4)=at
goto aL
aM:cE= *_i32(a,uint32(l)+16)
*_i32(a,uint32(c)+24)=13
*_i32(a,uint32(c)+16)=e
cF=Fn13291(m,bj,l+20,cE,c+16)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
goto h
aN:cK= *_i32(a,uint32(d)+32)
cL=Fn7678(m,cK,l1,l2)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
*_i32(a,uint32(d)+32)=cL
goto aO
}
func Fn8702(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,bU,b,aJ,ab,bV,ac,bW,bX,aK,aL,bY,ad,ae,af,bZ int32
var r,b0,b1,b2,s,ag,ah,b3,b4,b5,b6,b7,aM,b8,t,ai int32
var b9,aN,aj,aO,G,H,aP,ca,cb,aQ,ak,aR,al,h,aS,aT int32
var aU,cc,cd,u,am,ce,aV,an,aW,I,J,aX,cf,cg,aY,ao int32
var aZ,ap,i,a0,a1,a2,v,K,L,ch,w,j,ci,aq,a3,cj int32
var ck,x,N,a4,a5,a6,cl,cm,k,a7,cn,co,O,cp,cq,a8 int32
var cr,y,a9,z,P,ba,ar,bb,bc,bd,be,bf,bg,as,at,bh int32
var bi,bj,bk,f,Q,cs,au,av,l,aw,g,bl,bm,bn,bo,ct int32
var A,R,cu,bp,ax,cv,bq,ay,br,az,bs,cw,cx,c,B,bt int32
var bu,bv,cy,cz,n,bw,aA,cA,S,bx,cB,cC,by,cD,cE,bz int32
var cF,cG,cH,bA,T,cI,cJ,bB,cK,o,bC,bD,cL,U,e,cM int32
var cN,cO,aB,cP,cQ,cR,bE,p,aC,C,D,cS,bF,cT,bG,V int32
var bH,W,cU,cV,E,bI,cW,cX,bJ,cY,bK,cZ,bL,bM,X,c0 int32
var bN,aD,q,c1,c2,c3,c4,c5,c6,c7,c8,c9,Y,da,db,dc int32
var dd,de,df,dg,F,dh,di,dj,dk,Z,bO,dl,dm,dn,aE,bP int32
var bQ,do,bR,dp,aF,aG,aH,aI,dq int32
var bS,dr,bT,ds,aa,dt,du,dv,dw,dx int64
_,_,_,_=cc,c4,c7,dd
d=0
bU=m.G0
b=bU-48
m.G0=b
*_u16(a,uint32(b)+46)=uint16(d)
*_i32(a,uint32(b)+40)=d
aJ=1
*_i32(a,uint32(b)+36)=aJ
ab= *_i32(a,uint32(l0)+28)
if uint32(ab-4)<=4294967292{goto C
}
ac=l0+48
bW=int32(*_u8(a,uint32(l0)+56))
if bW==6{goto D
}
aK=1
aL=Fn11520(m,ac,aK)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
if aL!=0{ad=aL
goto m
}
aF=4
aG=9
aH=ac
aI=aK
n:Fn11503(m,aG,aI,0,aF,aH)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
c:m.G0=b+48
return
C:Fn11502(m,1,3)
a=m.M
bV=m.ExcPending
if bV==0{aF=d
aG=aJ
aH=d
aI=d
goto n
}
a:return
m:ae=1
if ab==ae{goto E
}
af=l0- -64
bZ=int32(*_u8(a,uint32(l0)+72))
if bZ!=7{goto F
}
if ab!=3{s=af
ag=ae
ah=d
goto o
}
r= *_i32(a,uint32(l0)+80)
b0= *_i32(a,uint32(r)+24)
if b0!=0{goto G
}
Fn13804(m,r+8)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
*_i32(a,uint32(r)+16)=4
*_i64(a,uint32(r)+8)=1
H:s=af
ag=0
ah=l0+80
o:b3=int32(*(*uint8)(unsafe.Add(a,_consts[31])))
if b3!=7{goto I
}
J:aM= *(*int32)(unsafe.Add(a,_consts[32]))
b8= *(*int32)(unsafe.Add(a,_consts[33]))
t= *_i32(a,uint32(b8)+200)
ai= *_i32(a,uint32(aM)+16)
b9= *_i32(a,uint32(aM)+12)
bS= *_i64(a,uint32(t)+8)
aN= *_i32(a,uint32(ai+(b9|base.I32_wrap_i64(bS))<<2))
if aN== -1{goto K
}
aj=aN+ai
aO= *_i32(a,uint32(aj)+24)
if aO==t{al=aj
goto p
}
G=aj
H=aO
L:dr= *_i64(a,uint32(G)+16)
if dr!=bS{goto g
}
if H==0{goto g
}
aP= *_i32(a,uint32(H)+16)
ca= *_i32(a,uint32(t)+16)
if aP!=ca{goto g
}
cb=Fn37983(m,H+20,t+20,aP)
a=m.M
if cb==0{al=G
goto p
}
g:aQ= *_i32(a,uint32(G)+12)
if aQ== -1{goto M
}
ak=aQ+ai
aR= *_i32(a,uint32(ak)+24)
if aR!=t{G=ak
H=aR
goto L
}
al=ak
p:h=al
q:if h!=0{goto N
}
O:cc=28089216
cd= *(*int32)(unsafe.Add(a,_consts[33]))
u= *_i32(a,uint32(cd)+200)
am= *(*int32)(unsafe.Add(a,_consts[34]))
ce= *(*int32)(unsafe.Add(a,_consts[35]))
bT= *_i64(a,uint32(u)+8)
aV= *_i32(a,uint32(am+(ce|base.I32_wrap_i64(bT))<<2))
if aV== -1{goto P
}
an=aV+am
aW= *_i32(a,uint32(an)+24)
if aW==u{ap=an
goto r
}
I=an
J=aW
Q:ds= *_i64(a,uint32(I)+16)
if ds!=bT{goto h
}
if J==0{goto h
}
aX= *_i32(a,uint32(J)+16)
cf= *_i32(a,uint32(u)+16)
if aX!=cf{goto h
}
cg=Fn37983(m,J+20,u+20,aX)
a=m.M
if cg==0{ap=I
goto r
}
h:aY= *_i32(a,uint32(I)+12)
if aY== -1{goto R
}
ao=aY+am
aZ= *_i32(a,uint32(ao)+24)
if aZ!=u{I=ao
J=aZ
goto Q
}
ap=ao
r:i=ap
s:if i==0{goto i
}
a0=int32(*_u8(a,uint32(i)+8))
if a0!=12{v=i
K=a0
goto j
}
a1= *_i32(a,uint32(i))
a2=int32(*_u8(a,uint32(a1)+8))
if a2==0{goto i
}
v=a1
K=a2
j:if K!=7{goto S
}
L=ad+20
ch= *_i32(a,uint32(v))
w= *_i32(a,uint32(ch)+24)
j=Fn11465(m,4,w+1,0)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
aq= *_i32(a,uint32(v))
a3= *_i32(a,uint32(aq)+20)
if a3!=0{goto T
}
U:z=0
*_i32(a,uint32(j+w<<2))=z
P=Fn37997(m,L)
a=m.M
if P==z{f=z
goto t
}
ba=0
if P!=1{goto V
}
bh=ba
bi=z
W:bj=int32(*_u8(a,uint32(bh+L)))
if uint32((bj-48)&255)<10{goto X
}
bk=base.B2i32(uint32((bj&223-65)&255)<26)
Y:f=bk+bi
t:Q=Fn11465(m,12,f,0)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
au=f*12
if au!=0{goto Z
}
aa:av=int32(*_u8(a,uint32(L)))
if 10<=uint32((av-48)&255){goto ab
}
ac:l=Q
aw=av
g=L
u: *_u8(a,uint32(l))=uint8(aw)
bl=int32(*_u8(a,uint32(g)+1))
*_i32(a,uint32(l+8))=0
bm=l+4
bn=58
*_i32(a,uint32(bm))=base.B2i32(bl==bn)
bo=l+12
if bl!=bn{A=g+1
goto v
}
ct=int32(*_u8(a,uint32(g)+2))
if ct!=58{A=g+2
goto v
}
*_i32(a,uint32(bm))=2
A=g+3
v:R=int32(*_u8(a,uint32(A)))
if uint32((R-48)&255)<10{l=bo
aw=R
g=A
goto u
}
if uint32((R&-33-65)&255)<26{l=bo
aw=R
g=A
goto u
}
ad:if s==0{goto ae
}
cu= *_i32(a,uint32(s))
bp= *_i32(a,uint32(cu)+24)
ax=Fn11467(m,Q,12,f+bp+1,0)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
bq=12
ay=ax+f*bq
br=bp*bq
if br!=0{goto af
}
ag:az= *_i32(a,uint32(s))
bs= *_i32(a,uint32(az)+20)
if bs==0{U=ay
e=ax
goto w
}
cw= *_i32(a,uint32(az)+8)
cx= *_i32(a,uint32(az)+16)
c=ay
B=cx
bt=bs
ah:bu=int32(*_u8(a,uint32(B+8)))
if bu!=6{goto ai
}
cz= *_i32(a,uint32(B))
n=0
bw=cz
aj: *_i32(a,uint32(c)+4)=0
aA=Fn11471(m,bw+20)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
*_i32(a,uint32(c)+8)=aA
S=Fn37997(m,aA)
a=m.M
if S==0{goto d
}
bx=aA+S-1
cB=int32(*_u8(a,uint32(bx)))
if cB!=58{goto d
}
cC= *_i32(a,uint32(c)+4)
by=1
*_i32(a,uint32(c)+4)=cC+by
cD=0
*_u8(a,uint32(bx))=uint8(cD)
if S==by{goto d
}
cE= *_i32(a,uint32(c)+8)
bz=cE+S-2
cF=int32(*_u8(a,uint32(bz)))
if cF!=58{goto d
}
cG= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=cG+1
cH=0
*_u8(a,uint32(bz))=uint8(cH)
d:bA=0
*_u8(a,uint32(c))=uint8(bA)
T=c+12
if n==bA{o=T
goto e
}
cI=int32(*_u8(a,uint32(n)+4))
if cI&64!=0{o=T
goto e
}
cJ= *_i32(a,uint32(n))
bB=cJ-1
*_i32(a,uint32(n))=bB
if bB!=0{o=T
goto e
}
Fn11415(m,n)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
o=T
e:bC=bt-1
if bC!=0{c=o
B=B+(32-cw<<2&16)
bt=bC
goto ah
}
U=o
e=ax
w: *_i64(a,uint32(U)+4)=0
cM=45
*_u8(a,uint32(U))=uint8(cM)
cN=Fn13254(m)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=cN
b:aB=Fn10888(m,w,j,e,b+40,b+36,0)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
switch aB+2{case 0:goto b
case 1:goto ak
case 2:goto al
default:}
if aB==1{goto am
}
bE=aB
an: *_u8(a,uint32(b)+46)=uint8(bE)
p=b+46
ao:aC= *_i32(a,uint32(b)+40)
if aC!=0{goto ap
}
bG=2
aq: *_i32(a,uint32(b)+24)=bG
V=Fn37997(m,p)
a=m.M
*_i64(a,uint32(b)+8)=0
bH=int32(*_i8(a,uint32(p)))
if base.B2i32(bH==48)&base.B2i32(1<uint32(V))!=0{goto k
}
if 57<base.I32_extend8_s(bH){goto k
}
W=0
cU=Fn13637(m,p,V,b+8,W,W,W,W)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
if cU!=4{goto k
}
E= *_i32(a,uint32(l1))
aa= *_i64(a,uint32(b)+8)
bI=0
cW=int32(*_u8(a,uint32(E)+8))
if cW&4!=0{goto ar
}
bK= *_i32(a,uint32(E)+16)
cZ= *_i32(a,uint32(E)+12)
bL= *_i32(a,uint32(bK+(cZ|base.I32_wrap_i64(aa))<<2))
if bL== -1{aD=bI
goto l
}
bM=bL
as:X=bM+bK
du= *_i64(a,uint32(X)+16)
if du!=aa{goto x
}
c0= *_i32(a,uint32(X)+24)
if c0!=0{goto x
}
q=X
y:if q!=0{goto at
}
c6= *_i32(a,uint32(l1))
dv= *_i64(a,uint32(b)+8)
c7=Fn13300(m,c6,dv,b+16)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
*_i32(a,uint32(b)+40)=0
goto b
D:bX= *_i32(a,uint32(ac))
ad=bX
goto m
E:s=0
ag=ae
ah=d
goto o
F:aF=6
aG=9
aH=af
aI=2
goto n
G:Fn11616(m,r,1)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
goto H
ae:bD=Fn11463(m,Q,au+12)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
U=bD+f*12
e=bD
goto w
i: *_i32(a,uint32(l1)+8)=2
goto c
I:b4= *(*int32)(unsafe.Add(a,_consts[33]))
b5= *_i32(a,uint32(b4)+292)
b6=Fn11840(m,b5)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
if b6==0{goto i
}
goto J
K:h=0
goto q
M:h=0
goto q
N:aS=int32(*_u8(a,uint32(h)+8))
if aS!=12{v=h
K=aS
goto j
}
aT= *_i32(a,uint32(h))
aU=int32(*_u8(a,uint32(aT)+8))
if aU!=0{v=aT
K=aU
goto j
}
goto O
P:i=0
goto s
R:i=0
goto s
S: *_i32(a,uint32(l1)+8)=2
goto c
T:cj= *_i32(a,uint32(aq)+8)
ck= *_i32(a,uint32(aq)+16)
x=ck
N=d
a4=a3
au:a5=int32(*_u8(a,uint32(x+8)))
if a5!=6{goto av
}
cm= *_i32(a,uint32(x))
k=0
a7=cm
aw:cn=Fn11471(m,a7+20)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
*_i32(a,uint32(j+N<<2))=cn
O=N+1
if k==0{y=O
goto f
}
cp=int32(*_u8(a,uint32(k)+4))
if cp&64!=0{y=O
goto f
}
cq= *_i32(a,uint32(k))
a8=cq-1
*_i32(a,uint32(k))=a8
if a8!=0{y=O
goto f
}
Fn11415(m,k)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
y=O
f:a9=a4-1
if a9!=0{x=x+(32-cj<<2&16)
N=y
a4=a9
goto au
}
goto U
av:if a5==0{y=N
goto f
}
a6=Fn13655(m,x)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
k=a6
a7=a6
goto aw
V:ar=ba
bb=z
ax:bc=ar+ad
bd=int32(*_u8(a,uint32(bc+20)))
if uint32((bd-48)&255)<10{goto ay
}
be=base.B2i32(uint32((bd&223-65)&255)<26)
az:bf=int32(*_u8(a,uint32(bc+21)))
if uint32((bf-48)&255)<10{goto aA
}
bg=base.B2i32(uint32((bf&223-65)&255)<26)
aB:as=be+bb+bg
at=ar+2
if P&-2!=at{ar=at
bb=as
goto ax
}
if P&1==0{f=as
goto t
}
bh=at
bi=as
goto W
ay:be=1
goto az
aA:bg=1
goto aB
X:bk=1
goto Y
Z:base.MemoryFill(m,Q,int32(0),au)
goto aa
ab:if 25<uint32((av&-33-65)&255){goto ad
}
goto ac
af:base.MemoryFill(m,ay,int32(0),br)
goto ag
ai:if bu==0{o=c
goto e
}
bv=Fn13655(m,B)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
n=bv
bw=bv
goto aj
ak:if ag!=0{goto z
}
F= *_i32(a,uint32(ah))
dh= *_i32(a,uint32(F)+24)
if dh!=0{goto aC
}
Fn13804(m,F+8)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
*_i32(a,uint32(F)+16)=4
dx=int64(*_i32(a,uint32(b)+36))
*_i64(a,uint32(F)+8)=dx
z:if e==0{goto A
}
dk=int32(*_u8(a,uint32(e)))
if dk==45{goto A
}
Z=e+12
aD:bO= *_i32(a,uint32(Z-4))
if bO!=0{goto aE
}
aF:dm=int32(*_u8(a,uint32(Z)))
if dm!=45{Z=Z+12
goto aD
}
A:Fn11415(m,e)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
if j==0{goto c
}
if 0<w{goto aG
}
aH:Fn11415(m,j)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
goto c
al:cQ= *(*int32)(unsafe.Add(a,_consts[36]))
cR= *_i32(a,uint32(e+cQ*12)+8)
p=cR
goto ao
am:bE=45
goto an
ap:C=Fn37997(m,aC)
a=m.M
D=Fn11462(m,(C+28)&-8)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
*_i32(a,uint32(D)+16)=C
*_i64(a,uint32(D)+8)=0
*_i64(a,uint32(D))=94489280513
bF=D+20
if C!=0{goto aI
}
aJ:cT=0
*_u8(a,uint32(C+bF))=uint8(cT)
*_i32(a,uint32(b)+16)=D
bG=262
goto aq
aI:base.MemoryCopy(m,bF,aC,C)
goto aJ
k:c9= *_i32(a,uint32(l1))
Y=Fn13251(m,c9,p,V)
a=m.M
if Y!=0{goto aK
}
df= *_i32(a,uint32(l1))
Fn13292(m,df,p,V,b+16)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
*_i32(a,uint32(b)+40)=0
goto b
l:q=aD
goto y
ar:dt=int64(*_u32(a,uint32(E)+20))
if uint64(aa)<uint64(dt){goto aL
}
aM:q=0
goto y
aL:cX= *_i32(a,uint32(E)+16)
bJ=cX+base.I32_wrap_i64(aa)<<4
cY=int32(*_u8(a,uint32(bJ)+8))
if cY!=0{aD=bJ
goto l
}
goto aM
aN:aD=bI
goto l
x:bN= *_i32(a,uint32(X)+12)
if bN!= -1{bM=bN
goto as
}
goto aN
at:c1=int32(*_u8(a,uint32(q)+8))
if c1!=7{goto aO
}
aP:c3= *_i32(a,uint32(q))
c4=Fn13302(m,c3,b+16)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
*_i32(a,uint32(b)+40)=0
goto b
aO:Fn13650(m,q)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
goto aP
aK:da=int32(*_u8(a,uint32(Y)+8))
if da!=7{goto aQ
}
aR:dc= *_i32(a,uint32(Y))
dd=Fn13302(m,dc,b+16)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
*_i32(a,uint32(b)+40)=0
goto b
aQ:Fn13650(m,Y)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
goto aR
aC:dw=int64(*_i32(a,uint32(b)+36))
Fn11616(m,F,dw)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
goto z
aE:Fn11415(m,bO)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
goto aF
aG:aE=j
bP=w
aS:bQ= *_i32(a,uint32(aE))
if bQ!=0{goto aT
}
B:bR=bP-1
if bR!=0{aE=aE+4
bP=bR
goto aS
}
goto aH
aT:Fn11415(m,bQ)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
goto B
goto B
}
func Fn9077(m*base.Module,l0 int32)int32{a:=m.M
var w,dQ,b,bf,dR,bg,p,x,bh,dS,dT,c,bi,bj,bk,dU int32
var s,t,dV,dW,bl,dX,dY,d,bm,y,bn,H,I,bo,dZ,bp int32
var d0,bq,J,br,K,d1,d2,d3,bs,L,N,bt,d4,bu,d5,bv int32
var O,bw,P,d6,d7,bx,by,d8,bz,bA,d9,ea,eb,bB,e,ec int32
var ed,Q,z,bC,R,S,bD,ee,bE,ef,bF,T,bG,U,eg,V int32
var A,bH,W,X,bI,eh,bJ,ei,bK,Y,bL,Z,ej,ek,el,em int32
var bM,aa,ab,bN,en,bO,eo,bP,ac,bQ,ad,ep,eq,bR,bS,er int32
var bT,bU,es,et,eu,bV,f,ev,ew,ex,bW,ae,af,bX,ey,bY int32
var ez,bZ,ag,b0,ah,eA,eB,b1,b2,eC,b3,b4,eD,eE,eF,b5 int32
var g,eG,eH,ai,B,b6,aj,ak,b7,eI,b8,eJ,b9,al,ca,am int32
var eK,an,r,cb,ao,ap,cc,eL,cd,eM,ce,aq,cf,ar,eN,eO int32
var eP,eQ,cg,as,at,ch,eR,ci,eS,cj,au,ck,av,eT,eU,cl int32
var cm,eV,cn,co,eW,eX,eY,cp,h,eZ,cq,cr,aw,ax,cs,e0 int32
var ct,e1,cu,ay,cv,az,e2,e3,e4,cw,aA,aB,cx,e5,cy,e6 int32
var cz,aC,cA,aD,e7,e8,cB,cC,e9,cD,cE,fa,fb,fc,cF,i int32
var fd,fe,C,D,cG,aE,aF,cH,ff,cI,fg,cJ,aG,cK,aH,fh int32
var fi,fj,cL,aI,aJ,cM,fk,cN,fl,cO,aK,cP,aL,fm,fn,cQ int32
var cR,fo,cS,cT,fp,fq,fr,cU,j,fs,ft,aM,q,cV,aN,aO int32
var cW,fu,cX,fv,cY,aP,cZ,aQ,fw,fx,fy,c0,aR,aS,c1,fz int32
var c2,fA,c3,aT,c4,aU,fB,fC,c5,c6,fD,c7,c8,fE,fF,fG int32
var c9,k,fH,da,db,aV,aW,dc,fI,dd,fJ,de,aX,df,aY,fK int32
var fL,fM,dg,aZ,a0,dh,fN,di,fO,dj,a1,dk,a2,fP,fQ,dl int32
var dm,fR,dn,do,fS,fT,fU,dp,l,fV,fW,E,F,dq,a3,a4 int32
var dr,fX,ds,fY,dt,a5,du,a6,fZ,dv,dw,dx,a7,a8,dy,f0 int32
var dz,f1,dA,a9,dB,ba,f2,f3,f4,f5,dC,bb,bc,dD,f6,dE int32
var f7,dF,bd,dG,be,f8,f9,dH,dI,ga,dJ,dK,gb,gc,gd,dL int32
var n,ge,gf,gg,u,v,gh,gi,dM,gj,dN,G,gk,dO,gl,gm int32
var o int32
var gn,dP int64
w=0
dQ=m.G0
b=dQ-304
m.G0=b
*_i64(a,uint32(b)+296)=0
bf= *_i32(a,uint32(l0)+20)
if bf==w{goto U
}
dR= *_i32(a,uint32(l0)+16)
bg=w
p=dR
x=w
bh=bf
V:dS=int32(*_u8(a,uint32(l0)+8))
if dS&4!=0{goto W
}
dT= *_i32(a,uint32(p)+24)
gn= *_i64(a,uint32(p)+16)
c=dT
bi=x
dP=gn
bj=p+32
X:bk=int32(*_u8(a,uint32(p)+8))
if bk==0{goto n
}
if c==0{goto Y
}
if bk==10{goto Z
}
d=p
aa:bm= *_i32(a,uint32(c)+16)
if bm==9{goto ab
}
Q=bm
ac:if Q==4{goto ad
}
V=Q
ae:if V!=6{ai=V
goto o
}
A=c+20
bH=8676714
if A==bH{goto af
}
W=A
X=bH
bI=6
ag:eh=int32(*_u8(a,uint32(W)))
bJ=int32(*_u8(a,uint32(eh)+uint32(_consts[37])))
ei=int32(*_u8(a,uint32(X)))
bK=int32(*_u8(a,uint32(ei)+uint32(_consts[37])))
if bJ==bK{goto ah
}
Z=bJ-bK
p:if Z!=0{goto ai
}
ej=int32(*_u8(a,uint32(d)+8))
switch ej-6{case 0:goto aj
case 1:goto ak
default:}
b1=int32(*_u8(a,uint32(d)+8))
if b1==10{goto al
}
b3=d
b4=b1
am:switch b4&255-2{case 0:goto an
case 1:goto ao
case 2:goto ap
case 3:goto aq
case 4:goto ar
case 5:goto as
case 6:goto at
case 7:goto au
case 8,9,13,15:goto av
case 10:goto aw
case 11:goto ax
case 12:goto ay
case 14:goto az
case 16:goto aA
case 17:goto aB
default:b5=8793884
}
aC:g=b5
c: *_i32(a,uint32(b)+84)=g
*_i32(a,uint32(b)+80)=c
Fn13878(m,8756187,b+80)
a=m.M
eG=m.ExcPending
if eG!=0{goto a
}
b:gg= *(*int32)(unsafe.Add(a,_consts[38]))
if gg==0{goto n
}
u=0
v= *_i32(a,uint32(b)+296)
if v==u{o=u
goto l
}
gh=int32(*_u8(a,uint32(v)+4))
if gh&64!=0{o=u
goto l
}
gi= *_i32(a,uint32(v))
dM=gi-1
*_i32(a,uint32(v))=dM
if dM!=0{o=u
goto l
}
Fn11415(m,v)
a=m.M
gj=m.ExcPending
if gj!=0{goto a
}
o=u
l:m.G0=b+304
return o
U:o=w
goto l
aD:G= *_i32(a,uint32(b)+296)
if G==0{goto aE
}
gk= *_i32(a,uint32(G)+16)
dO=gk-2
*_i32(a,uint32(G)+16)=dO
gl=0
*_u8(a,uint32(G+dO)+20)=uint8(gl)
gm= *_i32(a,uint32(b)+296)
o=gm
goto l
W:c=bg
bi=x+1
dP=base.I64_extend_i32_u(x)
bj=p+16
goto X
n:dN=bh-1
if dN!=0{bg=c
p=bj
x=bi
bh=dN
goto V
}
goto aD
Y: *_i64(a,uint32(b))=dP
Fn13878(m,8758315,b)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
s=0
t= *_i32(a,uint32(b)+296)
if t==s{o=s
goto l
}
dV=int32(*_u8(a,uint32(t)+4))
if dV&64!=0{o=s
goto l
}
dW= *_i32(a,uint32(t))
bl=dW-1
*_i32(a,uint32(t))=bl
if bl!=0{o=s
goto l
}
Fn11415(m,t)
a=m.M
dX=m.ExcPending
if dX==0{o=s
goto l
}
a:return 0
Z:dY= *_i32(a,uint32(p))
d=dY+8
goto aa
ab:y=c+20
bn=8896984
if y==bn{goto aF
}
H=y
I=bn
bo=9
aG:dZ=int32(*_u8(a,uint32(H)))
bp=int32(*_u8(a,uint32(dZ)+uint32(_consts[37])))
d0=int32(*_u8(a,uint32(I)))
bq=int32(*_u8(a,uint32(d0)+uint32(_consts[37])))
if bp==bq{goto aH
}
K=bp-bq
q:if K==0{goto aI
}
ed= *_i32(a,uint32(c)+16)
Q=ed
goto ac
aF:K=0
goto q
aJ:K=0
goto q
aH:J=1
br=bo-J
if br!=0{H=H+J
I=I+J
bo=br
goto aG
}
goto aJ
aI:d1=int32(*_u8(a,uint32(d)+8))
switch d1-6{case 0:goto aK
case 1:goto aL
default:}
bx=int32(*_u8(a,uint32(d)+8))
if bx==10{goto aM
}
bz=d
bA=bx
aN:switch bA&255-2{case 0:goto aO
case 1:goto aP
case 2:goto aQ
case 3:goto aR
case 4:goto aS
case 5:goto aT
case 6:goto aU
case 7:goto aV
case 8,9,13,15:goto aW
case 10:goto aX
case 11:goto aY
case 12:goto aZ
case 14:goto a0
case 16:goto a1
case 17:goto a2
default:bB=8793884
}
a3:e=bB
d: *_i32(a,uint32(b)+20)=e
*_i32(a,uint32(b)+16)=c
Fn13878(m,8756187,b+16)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
goto b
aL:d3= *_i32(a,uint32(c)+16)
if d3!=9{goto r
}
bs=8896984
if y==bs{goto a4
}
L=y
N=bs
bt=9
a5:d4=int32(*_u8(a,uint32(L)))
bu=int32(*_u8(a,uint32(d4)+uint32(_consts[37])))
d5=int32(*_u8(a,uint32(N)))
bv=int32(*_u8(a,uint32(d5)+uint32(_consts[37])))
if bu==bv{goto a6
}
P=bu-bv
s:if P!=0{goto r
}
*_i32(a,uint32(b)+32)=8896984
Fn13878(m,8751161,b+32)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
goto b
aK:Fn9078(m,b+296,c,d)
a=m.M
d2=m.ExcPending
if d2!=0{goto a
}
goto b
r:Fn9079(m,b+296,c,d)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
goto b
a4:P=0
goto s
a7:P=0
goto s
a6:O=1
bw=bt-O
if bw!=0{L=L+O
N=N+O
bt=bw
goto a5
}
goto a7
a1:bB=8787396
goto a3
aP:e=8879606
goto d
aO:e=8905609
goto d
aW:base.Wasm_trap_unreachable()
for{}
a2:e=8524527
goto d
a0:e=9023364
goto d
aZ:e=9017202
goto d
aT:e=8423666
goto d
aY:e=8952703
goto d
aX:e=8952984
goto d
aV:e=8987399
goto d
aS:e=8850815
goto d
aR:e=8524692
goto d
aQ:e=8482294
goto d
aU:d9= *_i32(a,uint32(bz))
ea= *_i32(a,uint32(d9)+16)
eb= *_i32(a,uint32(ea)+4)
e=eb+20
goto d
aM:by= *_i32(a,uint32(d))
d8=int32(*_u8(a,uint32(by)+16))
bz=by+8
bA=d8
goto aN
o:if ai==8{goto a8
}
an=ai
a9:if an!=2{C=an
goto m
}
r=c+20
cb=8697706
if r==cb{goto ba
}
ao=r
ap=cb
cc=2
bb:eL=int32(*_u8(a,uint32(ao)))
cd=int32(*_u8(a,uint32(eL)+uint32(_consts[37])))
eM=int32(*_u8(a,uint32(ap)))
ce=int32(*_u8(a,uint32(eM)+uint32(_consts[37])))
if cd==ce{goto bc
}
ar=cd-ce
t:if ar!=0{goto bd
}
Fn13880(m,8678716,0)
a=m.M
eN=m.ExcPending
if eN!=0{goto a
}
goto b
ai:eH= *_i32(a,uint32(c)+16)
ai=eH
goto o
ak:ex= *_i32(a,uint32(c)+16)
if ex!=6{goto u
}
bW=8676714
if A==bW{goto be
}
ae=A
af=bW
bX=6
bf:ey=int32(*_u8(a,uint32(ae)))
bY=int32(*_u8(a,uint32(ey)+uint32(_consts[37])))
ez=int32(*_u8(a,uint32(af)))
bZ=int32(*_u8(a,uint32(ez)+uint32(_consts[37])))
if bY==bZ{goto bg
}
ah=bY-bZ
v:if ah!=0{goto u
}
*_i32(a,uint32(b)+96)=8676714
Fn13878(m,8751161,b+96)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
goto b
aj:Fn9078(m,b+296,c,d)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
goto b
bh:ek=int32(*_u8(a,uint32(d)+8))
switch ek-6{case 0:goto bi
case 1:goto bj
default:}
bR=int32(*_u8(a,uint32(d)+8))
if bR==10{goto bk
}
bT=d
bU=bR
bl:switch bU&255-2{case 0:goto bm
case 1:goto bn
case 2:goto bo
case 3:goto bp
case 4:goto bq
case 5:goto br
case 6:goto bs
case 7:goto bt
case 8,9,13,15:goto bu
case 10:goto bv
case 11:goto bw
case 12:goto bx
case 14:goto by
case 16:goto bz
case 17:goto bA
default:bV=8793884
}
bB:f=bV
e: *_i32(a,uint32(b)+52)=f
*_i32(a,uint32(b)+48)=c
Fn13878(m,8756187,b+48)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
goto b
ad:z=c+20
bC=8773476
if z==bC{goto bC
}
R=z
S=bC
bD=4
bD:ee=int32(*_u8(a,uint32(R)))
bE=int32(*_u8(a,uint32(ee)+uint32(_consts[37])))
ef=int32(*_u8(a,uint32(S)))
bF=int32(*_u8(a,uint32(ef)+uint32(_consts[37])))
if bE==bF{goto bE
}
U=bE-bF
w:if U==0{goto bh
}
eg= *_i32(a,uint32(c)+16)
V=eg
goto ae
bC:U=0
goto w
bF:U=0
goto w
bE:T=1
bG=bD-T
if bG!=0{R=R+T
S=S+T
bD=bG
goto bD
}
goto bF
af:Z=0
goto p
bG:Z=0
goto p
ah:Y=1
bL=bI-Y
if bL!=0{W=W+Y
X=X+Y
bI=bL
goto ag
}
goto bG
bj:em= *_i32(a,uint32(c)+16)
if em!=4{goto x
}
bM=8773476
if z==bM{goto bH
}
aa=z
ab=bM
bN=4
bI:en=int32(*_u8(a,uint32(aa)))
bO=int32(*_u8(a,uint32(en)+uint32(_consts[37])))
eo=int32(*_u8(a,uint32(ab)))
bP=int32(*_u8(a,uint32(eo)+uint32(_consts[37])))
if bO==bP{goto bJ
}
ad=bO-bP
y:if ad!=0{goto x
}
*_i32(a,uint32(b)+64)=8773476
Fn13878(m,8751161,b- -64)
a=m.M
ep=m.ExcPending
if ep!=0{goto a
}
goto b
bi:Fn9078(m,b+296,c,d)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
goto b
x:Fn9079(m,b+296,c,d)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
goto b
bH:ad=0
goto y
bK:ad=0
goto y
bJ:ac=1
bQ=bN-ac
if bQ!=0{aa=aa+ac
ab=ab+ac
bN=bQ
goto bI
}
goto bK
bz:bV=8787396
goto bB
bn:f=8879606
goto e
bm:f=8905609
goto e
bu:base.Wasm_trap_unreachable()
for{}
bA:f=8524527
goto e
by:f=9023364
goto e
bx:f=9017202
goto e
br:f=8423666
goto e
bw:f=8952703
goto e
bv:f=8952984
goto e
bt:f=8987399
goto e
bq:f=8850815
goto e
bp:f=8524692
goto e
bo:f=8482294
goto e
bs:es= *_i32(a,uint32(bT))
et= *_i32(a,uint32(es)+16)
eu= *_i32(a,uint32(et)+4)
f=eu+20
goto e
bk:bS= *_i32(a,uint32(d))
er=int32(*_u8(a,uint32(bS)+16))
bT=bS+8
bU=er
goto bl
u:Fn9079(m,b+296,c,d)
a=m.M
eB=m.ExcPending
if eB!=0{goto a
}
goto b
be:ah=0
goto v
bL:ah=0
goto v
bg:ag=1
b0=bX-ag
if b0!=0{ae=ae+ag
af=af+ag
bX=b0
goto bf
}
goto bL
aA:b5=8787396
goto aC
ao:g=8879606
goto c
an:g=8905609
goto c
av:base.Wasm_trap_unreachable()
for{}
aB:g=8524527
goto c
az:g=9023364
goto c
ay:g=9017202
goto c
as:g=8423666
goto c
ax:g=8952703
goto c
aw:g=8952984
goto c
au:g=8987399
goto c
ar:g=8850815
goto c
aq:g=8524692
goto c
ap:g=8482294
goto c
at:eD= *_i32(a,uint32(b3))
eE= *_i32(a,uint32(eD)+16)
eF= *_i32(a,uint32(eE)+4)
g=eF+20
goto c
al:b2= *_i32(a,uint32(d))
eC=int32(*_u8(a,uint32(b2)+16))
b3=b2+8
b4=eC
goto am
m:if C==3{goto bM
}
aM=C
bN:if aM!=10{E=aM
goto z
}
q=c+20
cV=9021193
if q==cV{goto bO
}
aN=q
aO=cV
cW=10
bP:fu=int32(*_u8(a,uint32(aN)))
cX=int32(*_u8(a,uint32(fu)+uint32(_consts[37])))
fv=int32(*_u8(a,uint32(aO)))
cY=int32(*_u8(a,uint32(fv)+uint32(_consts[37])))
if cX==cY{goto bQ
}
aQ=cX-cY
A:if aQ==0{goto bR
}
da= *_i32(a,uint32(c)+16)
if da!=10{E=da
goto z
}
db=8598127
if q==db{goto bS
}
aV=q
aW=db
dc=10
bT:fI=int32(*_u8(a,uint32(aV)))
dd=int32(*_u8(a,uint32(fI)+uint32(_consts[37])))
fJ=int32(*_u8(a,uint32(aW)))
de=int32(*_u8(a,uint32(fJ)+uint32(_consts[37])))
if dd==de{goto bU
}
aY=dd-de
B:if aY==0{goto bV
}
fW= *_i32(a,uint32(c)+16)
E=fW
z:if E==11{goto bW
}
dv=E
bX:if dv!=7{goto C
}
dw=c+20
dx=8519893
if dw==dx{goto bY
}
a7=dw
a8=dx
dy=7
bZ:f0=int32(*_u8(a,uint32(a7)))
dz=int32(*_u8(a,uint32(f0)+uint32(_consts[37])))
f1=int32(*_u8(a,uint32(a8)))
dA=int32(*_u8(a,uint32(f1)+uint32(_consts[37])))
if dz==dA{goto b0
}
ba=dz-dA
D:if ba!=0{goto C
}
Fn13880(m,8678657,0)
a=m.M
f2=m.ExcPending
if f2!=0{goto a
}
goto b
bd:cq= *_i32(a,uint32(c)+16)
if cq!=2{C=cq
goto m
}
cr=9117138
if r==cr{goto b1
}
aw=r
ax=cr
cs=2
b2:e0=int32(*_u8(a,uint32(aw)))
ct=int32(*_u8(a,uint32(e0)+uint32(_consts[37])))
e1=int32(*_u8(a,uint32(ax)))
cu=int32(*_u8(a,uint32(e1)+uint32(_consts[37])))
if ct==cu{goto b3
}
az=ct-cu
E:if az==0{goto b4
}
fe= *_i32(a,uint32(c)+16)
C=fe
goto m
b5:eO=int32(*_u8(a,uint32(d)+8))
switch eO-6{case 0:goto b6
case 1:goto b7
default:}
cl=int32(*_u8(a,uint32(d)+8))
if cl==10{goto b8
}
cn=d
co=cl
b9:switch co&255-2{case 0:goto ca
case 1:goto cb
case 2:goto cc
case 3:goto cd
case 4:goto ce
case 5:goto cf
case 6:goto cg
case 7:goto ch
case 8,9,13,15:goto ci
case 10:goto cj
case 11:goto ck
case 12:goto cl
case 14:goto cm
case 16:goto cn
case 17:goto co
default:cp=8793884
}
cp:h=cp
f: *_i32(a,uint32(b)+116)=h
*_i32(a,uint32(b)+112)=c
Fn13878(m,8756187,b+112)
a=m.M
eZ=m.ExcPending
if eZ!=0{goto a
}
goto b
a8:B=c+20
b6=8697585
if B==b6{goto cq
}
aj=B
ak=b6
b7=8
cr:eI=int32(*_u8(a,uint32(aj)))
b8=int32(*_u8(a,uint32(eI)+uint32(_consts[37])))
eJ=int32(*_u8(a,uint32(ak)))
b9=int32(*_u8(a,uint32(eJ)+uint32(_consts[37])))
if b8==b9{goto cs
}
am=b8-b9
F:if am==0{goto b5
}
eK= *_i32(a,uint32(c)+16)
an=eK
goto a9
cq:am=0
goto F
ct:am=0
goto F
cs:al=1
ca=b7-al
if ca!=0{aj=aj+al
ak=ak+al
b7=ca
goto cr
}
goto ct
ba:ar=0
goto t
cu:ar=0
goto t
bc:aq=1
cf=cc-aq
if cf!=0{ao=ao+aq
ap=ap+aq
cc=cf
goto bb
}
goto cu
b7:eQ= *_i32(a,uint32(c)+16)
if eQ!=8{goto G
}
cg=8697585
if B==cg{goto cv
}
as=B
at=cg
ch=8
cw:eR=int32(*_u8(a,uint32(as)))
ci=int32(*_u8(a,uint32(eR)+uint32(_consts[37])))
eS=int32(*_u8(a,uint32(at)))
cj=int32(*_u8(a,uint32(eS)+uint32(_consts[37])))
if ci==cj{goto cx
}
av=ci-cj
H:if av!=0{goto G
}
*_i32(a,uint32(b)+128)=8697585
Fn13878(m,8751161,b+128)
a=m.M
eT=m.ExcPending
if eT!=0{goto a
}
goto b
b6:Fn9078(m,b+296,c,d)
a=m.M
eP=m.ExcPending
if eP!=0{goto a
}
goto b
G:Fn9079(m,b+296,c,d)
a=m.M
eU=m.ExcPending
if eU!=0{goto a
}
goto b
cv:av=0
goto H
cy:av=0
goto H
cx:au=1
ck=ch-au
if ck!=0{as=as+au
at=at+au
ch=ck
goto cw
}
goto cy
cn:cp=8787396
goto cp
cb:h=8879606
goto f
ca:h=8905609
goto f
ci:base.Wasm_trap_unreachable()
for{}
co:h=8524527
goto f
cm:h=9023364
goto f
cl:h=9017202
goto f
cf:h=8423666
goto f
ck:h=8952703
goto f
cj:h=8952984
goto f
ch:h=8987399
goto f
ce:h=8850815
goto f
cd:h=8524692
goto f
cc:h=8482294
goto f
cg:eW= *_i32(a,uint32(cn))
eX= *_i32(a,uint32(eW)+16)
eY= *_i32(a,uint32(eX)+4)
h=eY+20
goto f
b8:cm= *_i32(a,uint32(d))
eV=int32(*_u8(a,uint32(cm)+16))
cn=cm+8
co=eV
goto b9
b1:az=0
goto E
cz:az=0
goto E
b3:ay=1
cv=cs-ay
if cv!=0{aw=aw+ay
ax=ax+ay
cs=cv
goto b2
}
goto cz
b4:e2=int32(*_u8(a,uint32(d)+8))
switch e2-6{case 0:goto cA
case 1:goto cB
default:}
cB=int32(*_u8(a,uint32(d)+8))
if cB==10{goto cC
}
cD=d
cE=cB
cD:switch cE&255-2{case 0:goto cE
case 1:goto cF
case 2:goto cG
case 3:goto cH
case 4:goto cI
case 5:goto cJ
case 6:goto cK
case 7:goto cL
case 8,9,13,15:goto cM
case 10:goto cN
case 11:goto cO
case 12:goto cP
case 14:goto cQ
case 16:goto cR
case 17:goto cS
default:cF=8793884
}
cT:i=cF
g: *_i32(a,uint32(b)+148)=i
*_i32(a,uint32(b)+144)=c
Fn13878(m,8756187,b+144)
a=m.M
fd=m.ExcPending
if fd!=0{goto a
}
goto b
cB:e4= *_i32(a,uint32(c)+16)
if e4!=2{goto I
}
cw=9117138
if r==cw{goto cU
}
aA=r
aB=cw
cx=2
cV:e5=int32(*_u8(a,uint32(aA)))
cy=int32(*_u8(a,uint32(e5)+uint32(_consts[37])))
e6=int32(*_u8(a,uint32(aB)))
cz=int32(*_u8(a,uint32(e6)+uint32(_consts[37])))
if cy==cz{goto cW
}
aD=cy-cz
J:if aD!=0{goto I
}
*_i32(a,uint32(b)+160)=9117138
Fn13878(m,8751161,b+160)
a=m.M
e7=m.ExcPending
if e7!=0{goto a
}
goto b
cA:Fn9078(m,b+296,c,d)
a=m.M
e3=m.ExcPending
if e3!=0{goto a
}
goto b
I:Fn9079(m,b+296,c,d)
a=m.M
e8=m.ExcPending
if e8!=0{goto a
}
goto b
cU:aD=0
goto J
cX:aD=0
goto J
cW:aC=1
cA=cx-aC
if cA!=0{aA=aA+aC
aB=aB+aC
cx=cA
goto cV
}
goto cX
cR:cF=8787396
goto cT
cF:i=8879606
goto g
cE:i=8905609
goto g
cM:base.Wasm_trap_unreachable()
for{}
cS:i=8524527
goto g
cQ:i=9023364
goto g
cP:i=9017202
goto g
cJ:i=8423666
goto g
cO:i=8952703
goto g
cN:i=8952984
goto g
cL:i=8987399
goto g
cI:i=8850815
goto g
cH:i=8524692
goto g
cG:i=8482294
goto g
cK:fa= *_i32(a,uint32(cD))
fb= *_i32(a,uint32(fa)+16)
fc= *_i32(a,uint32(fb)+4)
i=fc+20
goto g
cC:cC= *_i32(a,uint32(d))
e9=int32(*_u8(a,uint32(cC)+16))
cD=cC+8
cE=e9
goto cD
bM:D=c+20
cG=9116912
if D==cG{goto cY
}
aE=D
aF=cG
cH=3
cZ:ff=int32(*_u8(a,uint32(aE)))
cI=int32(*_u8(a,uint32(ff)+uint32(_consts[37])))
fg=int32(*_u8(a,uint32(aF)))
cJ=int32(*_u8(a,uint32(fg)+uint32(_consts[37])))
if cI==cJ{goto c0
}
aH=cI-cJ
K:if aH==0{goto c1
}
ft= *_i32(a,uint32(c)+16)
aM=ft
goto bN
cY:aH=0
goto K
c2:aH=0
goto K
c0:aG=1
cK=cH-aG
if cK!=0{aE=aE+aG
aF=aF+aG
cH=cK
goto cZ
}
goto c2
c1:fh=int32(*_u8(a,uint32(d)+8))
switch fh-6{case 0:goto c3
case 1:goto c4
default:}
cQ=int32(*_u8(a,uint32(d)+8))
if cQ==10{goto c5
}
cS=d
cT=cQ
c6:switch cT&255-2{case 0:goto c7
case 1:goto c8
case 2:goto c9
case 3:goto da
case 4:goto db
case 5:goto dc
case 6:goto dd
case 7:goto de
case 8,9,13,15:goto df
case 10:goto dg
case 11:goto dh
case 12:goto di
case 14:goto dj
case 16:goto dk
case 17:goto dl
default:cU=8793884
}
dm:j=cU
h: *_i32(a,uint32(b)+180)=j
*_i32(a,uint32(b)+176)=c
Fn13878(m,8756187,b+176)
a=m.M
fs=m.ExcPending
if fs!=0{goto a
}
goto b
c4:fj= *_i32(a,uint32(c)+16)
if fj!=3{goto L
}
cL=9116912
if D==cL{goto dn
}
aI=D
aJ=cL
cM=3
do:fk=int32(*_u8(a,uint32(aI)))
cN=int32(*_u8(a,uint32(fk)+uint32(_consts[37])))
fl=int32(*_u8(a,uint32(aJ)))
cO=int32(*_u8(a,uint32(fl)+uint32(_consts[37])))
if cN==cO{goto dp
}
aL=cN-cO
M:if aL!=0{goto L
}
*_i32(a,uint32(b)+192)=9116912
Fn13878(m,8751161,b+192)
a=m.M
fm=m.ExcPending
if fm!=0{goto a
}
goto b
c3:Fn9078(m,b+296,c,d)
a=m.M
fi=m.ExcPending
if fi!=0{goto a
}
goto b
L:Fn9079(m,b+296,c,d)
a=m.M
fn=m.ExcPending
if fn!=0{goto a
}
goto b
dn:aL=0
goto M
dq:aL=0
goto M
dp:aK=1
cP=cM-aK
if cP!=0{aI=aI+aK
aJ=aJ+aK
cM=cP
goto do
}
goto dq
dk:cU=8787396
goto dm
c8:j=8879606
goto h
c7:j=8905609
goto h
df:base.Wasm_trap_unreachable()
for{}
dl:j=8524527
goto h
dj:j=9023364
goto h
di:j=9017202
goto h
dc:j=8423666
goto h
dh:j=8952703
goto h
dg:j=8952984
goto h
de:j=8987399
goto h
db:j=8850815
goto h
da:j=8524692
goto h
c9:j=8482294
goto h
dd:fp= *_i32(a,uint32(cS))
fq= *_i32(a,uint32(fp)+16)
fr= *_i32(a,uint32(fq)+4)
j=fr+20
goto h
c5:cR= *_i32(a,uint32(d))
fo=int32(*_u8(a,uint32(cR)+16))
cS=cR+8
cT=fo
goto c6
bO:aQ=0
goto A
dr:aQ=0
goto A
bQ:aP=1
cZ=cW-aP
if cZ!=0{aN=aN+aP
aO=aO+aP
cW=cZ
goto bP
}
goto dr
bR:fw=int32(*_u8(a,uint32(d)+8))
switch fw-6{case 0:goto ds
case 1:goto dt
default:}
c5=int32(*_u8(a,uint32(d)+8))
if c5==10{goto du
}
c7=d
c8=c5
dv:switch c8&255-2{case 0:goto dw
case 1:goto dx
case 2:goto dy
case 3:goto dz
case 4:goto dA
case 5:goto dB
case 6:goto dC
case 7:goto dD
case 8,9,13,15:goto dE
case 10:goto dF
case 11:goto dG
case 12:goto dH
case 14:goto dI
case 16:goto dJ
case 17:goto dK
default:c9=8793884
}
dL:k=c9
i: *_i32(a,uint32(b)+212)=k
*_i32(a,uint32(b)+208)=c
Fn13878(m,8756187,b+208)
a=m.M
fH=m.ExcPending
if fH!=0{goto a
}
goto b
dt:fy= *_i32(a,uint32(c)+16)
if fy!=10{goto N
}
c0=9021193
if q==c0{goto dM
}
aR=q
aS=c0
c1=10
dN:fz=int32(*_u8(a,uint32(aR)))
c2=int32(*_u8(a,uint32(fz)+uint32(_consts[37])))
fA=int32(*_u8(a,uint32(aS)))
c3=int32(*_u8(a,uint32(fA)+uint32(_consts[37])))
if c2==c3{goto dO
}
aU=c2-c3
O:if aU!=0{goto N
}
*_i32(a,uint32(b)+224)=9021193
Fn13878(m,8751161,b+224)
a=m.M
fB=m.ExcPending
if fB!=0{goto a
}
goto b
ds:Fn9078(m,b+296,c,d)
a=m.M
fx=m.ExcPending
if fx!=0{goto a
}
goto b
N:Fn9079(m,b+296,c,d)
a=m.M
fC=m.ExcPending
if fC!=0{goto a
}
goto b
dM:aU=0
goto O
dP:aU=0
goto O
dO:aT=1
c4=c1-aT
if c4!=0{aR=aR+aT
aS=aS+aT
c1=c4
goto dN
}
goto dP
dJ:c9=8787396
goto dL
dx:k=8879606
goto i
dw:k=8905609
goto i
dE:base.Wasm_trap_unreachable()
for{}
dK:k=8524527
goto i
dI:k=9023364
goto i
dH:k=9017202
goto i
dB:k=8423666
goto i
dG:k=8952703
goto i
dF:k=8952984
goto i
dD:k=8987399
goto i
dA:k=8850815
goto i
dz:k=8524692
goto i
dy:k=8482294
goto i
dC:fE= *_i32(a,uint32(c7))
fF= *_i32(a,uint32(fE)+16)
fG= *_i32(a,uint32(fF)+4)
k=fG+20
goto i
du:c6= *_i32(a,uint32(d))
fD=int32(*_u8(a,uint32(c6)+16))
c7=c6+8
c8=fD
goto dv
bS:aY=0
goto B
dQ:aY=0
goto B
bU:aX=1
df=dc-aX
if df!=0{aV=aV+aX
aW=aW+aX
dc=df
goto bT
}
goto dQ
bV:fK=int32(*_u8(a,uint32(d)+8))
switch fK-6{case 0:goto dR
case 1:goto dS
default:}
dl=int32(*_u8(a,uint32(d)+8))
if dl==10{goto dT
}
dn=d
do=dl
dU:switch do&255-2{case 0:goto dV
case 1:goto dW
case 2:goto dX
case 3:goto dY
case 4:goto dZ
case 5:goto d0
case 6:goto d1
case 7:goto d2
case 8,9,13,15:goto d3
case 10:goto d4
case 11:goto d5
case 12:goto d6
case 14:goto d7
case 16:goto d8
case 17:goto d9
default:dp=8793884
}
ea:l=dp
j: *_i32(a,uint32(b)+244)=l
*_i32(a,uint32(b)+240)=c
Fn13878(m,8756187,b+240)
a=m.M
fV=m.ExcPending
if fV!=0{goto a
}
goto b
dS:fM= *_i32(a,uint32(c)+16)
if fM!=10{goto P
}
dg=8598127
if q==dg{goto eb
}
aZ=q
a0=dg
dh=10
ec:fN=int32(*_u8(a,uint32(aZ)))
di=int32(*_u8(a,uint32(fN)+uint32(_consts[37])))
fO=int32(*_u8(a,uint32(a0)))
dj=int32(*_u8(a,uint32(fO)+uint32(_consts[37])))
if di==dj{goto ed
}
a2=di-dj
Q:if a2!=0{goto P
}
*_i32(a,uint32(b)+256)=8598127
Fn13878(m,8751161,b+256)
a=m.M
fP=m.ExcPending
if fP!=0{goto a
}
goto b
dR:Fn9078(m,b+296,c,d)
a=m.M
fL=m.ExcPending
if fL!=0{goto a
}
goto b
P:Fn9079(m,b+296,c,d)
a=m.M
fQ=m.ExcPending
if fQ!=0{goto a
}
goto b
eb:a2=0
goto Q
ee:a2=0
goto Q
ed:a1=1
dk=dh-a1
if dk!=0{aZ=aZ+a1
a0=a0+a1
dh=dk
goto ec
}
goto ee
d8:dp=8787396
goto ea
dW:l=8879606
goto j
dV:l=8905609
goto j
d3:base.Wasm_trap_unreachable()
for{}
d9:l=8524527
goto j
d7:l=9023364
goto j
d6:l=9017202
goto j
d0:l=8423666
goto j
d5:l=8952703
goto j
d4:l=8952984
goto j
d2:l=8987399
goto j
dZ:l=8850815
goto j
dY:l=8524692
goto j
dX:l=8482294
goto j
d1:fS= *_i32(a,uint32(dn))
fT= *_i32(a,uint32(fS)+16)
fU= *_i32(a,uint32(fT)+4)
l=fU+20
goto j
dT:dm= *_i32(a,uint32(d))
fR=int32(*_u8(a,uint32(dm)+16))
dn=dm+8
do=fR
goto dU
C:Fn9078(m,b+296,c,d)
a=m.M
gf=m.ExcPending
if gf!=0{goto a
}
goto b
ef:f3=int32(*_u8(a,uint32(d)+8))
switch f3-6{case 0:goto eg
case 1:goto eh
default:}
dH=int32(*_u8(a,uint32(d)+8))
if dH==10{goto ei
}
dJ=d
dK=dH
ej:switch dK&255-2{case 0:goto ek
case 1:goto el
case 2:goto em
case 3:goto en
case 4:goto eo
case 5:goto ep
case 6:goto eq
case 7:goto er
case 8,9,13,15:goto es
case 10:goto et
case 11:goto eu
case 12:goto ev
case 14:goto ew
case 16:goto ex
case 17:goto ey
default:dL=8793884
}
ez:n=dL
k: *_i32(a,uint32(b)+276)=n
*_i32(a,uint32(b)+272)=c
Fn13878(m,8756187,b+272)
a=m.M
ge=m.ExcPending
if ge!=0{goto a
}
goto b
bW:F=c+20
dq=8697582
if F==dq{goto eA
}
a3=F
a4=dq
dr=11
eB:fX=int32(*_u8(a,uint32(a3)))
ds=int32(*_u8(a,uint32(fX)+uint32(_consts[37])))
fY=int32(*_u8(a,uint32(a4)))
dt=int32(*_u8(a,uint32(fY)+uint32(_consts[37])))
if ds==dt{goto eC
}
a6=ds-dt
R:if a6==0{goto ef
}
fZ= *_i32(a,uint32(c)+16)
dv=fZ
goto bX
eA:a6=0
goto R
eD:a6=0
goto R
eC:a5=1
du=dr-a5
if du!=0{a3=a3+a5
a4=a4+a5
dr=du
goto eB
}
goto eD
bY:ba=0
goto D
eE:ba=0
goto D
b0:a9=1
dB=dy-a9
if dB!=0{a7=a7+a9
a8=a8+a9
dy=dB
goto bZ
}
goto eE
eh:f5= *_i32(a,uint32(c)+16)
if f5!=11{goto S
}
dC=8697582
if F==dC{goto eF
}
bb=F
bc=dC
dD=11
eG:f6=int32(*_u8(a,uint32(bb)))
dE=int32(*_u8(a,uint32(f6)+uint32(_consts[37])))
f7=int32(*_u8(a,uint32(bc)))
dF=int32(*_u8(a,uint32(f7)+uint32(_consts[37])))
if dE==dF{goto eH
}
be=dE-dF
T:if be!=0{goto S
}
*_i32(a,uint32(b)+288)=8697582
Fn13878(m,8751161,b+288)
a=m.M
f8=m.ExcPending
if f8!=0{goto a
}
goto b
eg:Fn9078(m,b+296,c,d)
a=m.M
f4=m.ExcPending
if f4!=0{goto a
}
goto b
S:Fn9079(m,b+296,c,d)
a=m.M
f9=m.ExcPending
if f9!=0{goto a
}
goto b
eF:be=0
goto T
eI:be=0
goto T
eH:bd=1
dG=dD-bd
if dG!=0{bb=bb+bd
bc=bc+bd
dD=dG
goto eG
}
goto eI
ex:dL=8787396
goto ez
el:n=8879606
goto k
ek:n=8905609
goto k
es:base.Wasm_trap_unreachable()
for{}
ey:n=8524527
goto k
ew:n=9023364
goto k
ev:n=9017202
goto k
ep:n=8423666
goto k
eu:n=8952703
goto k
et:n=8952984
goto k
er:n=8987399
goto k
eo:n=8850815
goto k
en:n=8524692
goto k
em:n=8482294
goto k
eq:gb= *_i32(a,uint32(dJ))
gc= *_i32(a,uint32(gb)+16)
gd= *_i32(a,uint32(gc)+4)
n=gd+20
goto k
ei:dI= *_i32(a,uint32(d))
ga=int32(*_u8(a,uint32(dI)+16))
dJ=dI+8
dK=ga
goto ej
aE:o=0
goto l
}
func Fn10230(m*base.Module,l0 int32,l1 int32){a:=m.M
var N,c,O,P,Q,R,b,S,T,u,v,l,U,V,w,W int32
var n,X,Y,x,Z,e,f,aa,y,ab,g,ac,z,A,ad,o int32
var ae,af,r,ag,ah,s,ai,aj,t,ak,al,B,am,C,an,ao int32
var ap,aq,ar,D,as,at,p,au,av,E,aw,h,i,ax,F,ay int32
var d,az,q,aA,j,aB,aC,aD,aE,aF,aG,aH,aI,aJ,aK,aL int32
var aM,aN,aO,aP,aQ,G,aR,aS,aT,aU,H,aV,I,J,K,k int32
var aW,aX,L,aY,aZ int32
var a0 int64
_=aN
N=m.G0
c=N-32
m.G0=c
if l0==0{goto c
}
O= *(*int32)(unsafe.Add(a,_consts[38]))
if O!=0{goto c
}
P= *(*int32)(unsafe.Add(a,_consts[39]))
if P!=0{goto c
}
Q=Fn37997(m,l1)
a=m.M
R= *_i32(a,uint32(l0)+4)
b=Fn10228(m,l1,Q,R)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T=int32(*_u8(a,uint32(l0)+280))
if T==1{goto m
}
n:W= *_i32(a,uint32(l0)+32)
if W==0{goto d
}
*_i32(a,uint32(c)+8)=776
*_i32(a,uint32(c))=l0+288
n= *_i32(a,uint32(l0)+252)
if n==0{goto o
}
x= *_i32(a,uint32(b)+16)
if uint32(x)<=uint32(n){goto p
}
e=x-n
f=Fn11462(m,(e+28)&-8)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(f)+16)=e
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
y=f+20
if e!=0{goto q
}
r:ab=0
*_u8(a,uint32(e+y))=uint8(ab)
g=f
e: *_i32(a,uint32(c)+16)=g
ac= *_i32(a,uint32(g)+4)
if ac&64!=0{goto s
}
z=262
t: *_i32(a,uint32(c)+24)=z
A= *_i32(a,uint32(l0)+32)
ad=int32(*_u8(a,uint32(A)+6))
if ad&4==0{s=A
goto h
}
o=Fn11446(m)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af= *_i32(a,uint32(l0)+32)
base.MemoryCopy(m,o,af,int32(156))
r= *_i32(a,uint32(o)+8)
ag=int32(*_u8(a,uint32(r)+4))
if ag&64!=0{s=o
goto h
}
ah= *_i32(a,uint32(r))
*_i32(a,uint32(r))=ah+1
s=o
h:ai= *_i32(a,uint32(l0)+44)
aj= *_i32(a,uint32(l0)+40)
t=0
Fn12023(m,s,ai,aj,t,2,c,t,t)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al=int32(*_u8(a,uint32(c)+25))
if al==0{goto d
}
B= *_i32(a,uint32(c)+16)
am= *_i32(a,uint32(B))
C=am-1
*_i32(a,uint32(B))=C
if C!=0{goto d
}
an= *_i32(a,uint32(c)+16)
Fn11415(m,an)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
d:ap=int32(*_u8(a,uint32(l0)+224))
if ap==0{goto i
}
aq= *(*int32)(unsafe.Add(a,_consts[38]))
if aq!=0{goto i
}
ar=int32(*_u8(a,uint32(l0)+276))
if ar==1{goto u
}
p= *_i32(a,uint32(l0)+252)
if p==0{goto v
}
E= *_i32(a,uint32(b)+16)
if uint32(E)<=uint32(p){goto w
}
h=E-p
i=Fn11462(m,(h+28)&-8)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
*_i32(a,uint32(i)+16)=h
*_i64(a,uint32(i)+8)=0
*_i64(a,uint32(i))=94489280513
F=i+20
if h!=0{goto x
}
y:ay=0
*_u8(a,uint32(h+F))=uint8(ay)
d=i
f:Fn10229(m,l0,d)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
q= *_i32(a,uint32(l0)+216)
aA=int32(*_u8(a,uint32(q)+16))
if aA==7{goto z
}
aP=int32(*_u8(a,uint32(d)+4))
if aP&64!=0{goto b
}
aQ= *_i32(a,uint32(d))
G=aQ-1
*_i32(a,uint32(d))=G
if G!=0{goto b
}
Fn11415(m,d)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
b:aS=0
*_u8(a,uint32(l0)+276)=uint8(aS)
i:aT=int32(*_u8(a,uint32(b)+4))
if aT&64!=0{goto j
}
aU= *_i32(a,uint32(b))
H=aU-1
*_i32(a,uint32(b))=H
if H!=0{goto j
}
Fn11415(m,b)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
j:I= *_i32(a,uint32(l0)+272)
if I==0{goto g
}
J= *_i32(a,uint32(l0)+248)
if 255<J{goto g
}
K=I+J<<2-4
k= *_i32(a,uint32(K))
if k==0{goto g
}
aW=int32(*_u8(a,uint32(k)+4))
if aW&64!=0{goto k
}
aX= *_i32(a,uint32(k))
L=aX-1
*_i32(a,uint32(k))=L
if L!=0{goto k
}
Fn11415(m,k)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
k: *_i32(a,uint32(K))=0
g:aZ= *_i32(a,uint32(l0)+248)
*_i32(a,uint32(l0)+248)=aZ-1
c:m.G0=c+32
return
a:return
m:u=b+20
v= *_i32(a,uint32(b)+16)
if v!=0{goto A
}
B:goto n
A:l=u
C:U=int32(*_u8(a,uint32(l)))
V=int32(*_u8(a,uint32(U)+uint32(_consts[40])))
*_u8(a,uint32(l))=uint8(V)
w=l+1
if uint32(w)<uint32(u+v){l=w
goto C
}
goto B
o:X=int32(*_u8(a,uint32(b)+4))
if X&64!=0{g=b
goto e
}
Y= *_i32(a,uint32(b))
*_i32(a,uint32(b))=Y+1
g=b
goto e
p:Z= *(*int32)(unsafe.Add(a,_consts[41]))
g=Z
goto e
q:base.MemoryCopy(m,y,b+n+20,e)
goto r
s:z=6
goto t
u:D=Fn10231(m,l0)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if D==0{goto b
}
Fn11555(m,D,8922776,4,8890426)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto b
v:au=int32(*_u8(a,uint32(b)+4))
if au&64!=0{d=b
goto f
}
av= *_i32(a,uint32(b))
*_i32(a,uint32(b))=av+1
d=b
goto f
w:aw= *(*int32)(unsafe.Add(a,_consts[41]))
d=aw
goto f
x:base.MemoryCopy(m,F,b+p+20,h)
goto y
z:j= *_i32(a,uint32(q)+8)
aB= *_i32(a,uint32(j))
if uint32(aB)<2{goto l
}
aC=Fn13279(m,j)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
*_i32(a,uint32(q)+16)=775
*_i32(a,uint32(q)+8)=aC
aE=int32(*_u8(a,uint32(j)+4))
if aE&64!=0{goto l
}
aF= *_i32(a,uint32(j))
*_i32(a,uint32(j))=aF-1
l:aG= *_i32(a,uint32(l0)+216)
aH=Fn13254(m)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=aH
Fn11554(m,c,8862253,3,d)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
Fn11555(m,c,8922776,4,8903133)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
a0=int64(*_i32(a,uint32(l0)+248))
Fn11550(m,c,8798479,5,a0)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM= *_i32(a,uint32(aG)+8)
aN=Fn13301(m,aM,c)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto b
goto b
}
func Fn12914(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var bD,bE,bF,t,L,N,u,p,b,bG,bH,O,bI,P,ae,Q int32
var v,w,af,ag,bJ,ah,ai,aj,ak,al,am,R,c,d,an,ao int32
var bK,ap,aq,bL,ar,as,bM,at,au,bN,av,aw,ax,x,bO,bP int32
var y,bQ,bR,bS,ay,bT,az,bU,f,aA,aB,aC,bV,S,bW,bX int32
var aD,bY,bZ,b0,b1,T,b2,b3,b4,g,b5,U,b6,b7,aE,b8 int32
var aF,j,b9,z,A,n,ca,cb,aG,cc,cd,aH,V,aI,ce,aJ int32
var aK,aL,aM,k,aN,aO,B,aP,aQ,aR,aS,W,aT,aU,aV,aW int32
var X,aX,aY,aZ,q,a0,a1,a2,cf,cg,C,a3,a4,Y,Z,a5 int32
var a6,a7,a8,a9,e,ba,i,bb,bc,aa,ch,ci,bd,D,cj,ab int32
var ck,E,cl,cm,be,cn,bf,co,bg,cp,cq,ac,cr,F,cs,ct int32
var bh,cu,bi,cv,bj,cw,cx,cy,G,cz,cA,o,ad,cB,H,cC int32
var cD,bk,cE,bl,cF,bm,cG,cH,bn,cI,bo,cJ,cK,cL,bp,cM int32
var cN,bq,r,br,cO,bs,cP,bt,cQ,cR,bu,cS,cT,cU,I,J int32
var bv,cV,s,cW,bw,cX,cY,cZ,c0,c1,h,bx,c2,by,bz,c3 int32
var c4,c5,bA,c6,c7,c8,c9,K,da,db,bB,bC,l int32
var dc,dd,de,df,dg,dh,di,dj,dk int64
_,_,_=c1,c3,c7
bD=m.G0
bE=m.G4
if bD-bE<65536{goto p
}
bF=m.G0
t=bF-16
m.G0=t
*_i32(a,uint32(l0))=l1
L= *_i32(a,uint32(l0)+24)
N= *_i32(a,uint32(l0)+8)
u= *_i32(a,uint32(l0)+12)
p= *_i32(a,uint32(l0)+28)
if p==0{goto q
}
b=Fn13257(m,p)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
Fn13263(m,b)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
O=l0+48
bI= *_i32(a,uint32(b)+16)
P= *_i32(a,uint32(b)+20)
ae=bI+P<<4
Q=p&3
if Q==0{goto r
}
v=ae
w=O
af=Q
s:dc= *_i64(a,uint32(w))
ag=8
bJ= *_i32(a,uint32(w+ag))
*_i32(a,uint32(v+ag))=bJ
*_i64(a,uint32(v))=dc
ah=16
ai=w+ah
aj=v+ah
ak=af-1
if ak!=0{v=aj
w=ai
af=ak
goto s
}
al=aj
am=ai
R=Q+P
t:if 3<=uint32((p-1)&268435455){goto u
}
x=R
v: *_i32(a,uint32(b)+32)=0
*_i64(a,uint32(b)+40)=base.I64_extend_i32_u(x)
bO= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=x
bP= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=bP+(x-bO)
y=b
w:bQ= *_i32(a,uint32(l0)+32)
*(*int32)(unsafe.Add(a,_consts[42]))=bQ
bR= *_i32(a,uint32(u)+12)
bS= *_i32(a,uint32(u)+4)
if bS&16!=0{goto x
}
ay=256
y:bT= *_i32(a,uint32(bR+ay))
*_i32(a,uint32(l0)+12)=bT
*_i32(a,uint32(l0)+28)=2
az= *_i32(a,uint32(u)+8)
*_i32(a,uint32(l0)+48)=az
bU= *_i32(a,uint32(az)+4)
if y!=0{goto z
}
f=23707240
A: *_i32(a,uint32(l0)+64)=f
if y!=0{goto B
}
aA=7
C: *_i32(a,uint32(l0)+72)=aA
if bU&64!=0{goto D
}
aB=262
E: *_i32(a,uint32(l0)+56)=aB
aC=L&134217728
if aC==0{goto h
}
bV= *_i32(a,uint32(f)+24)
if bV==0{goto F
}
bX= *_i32(a,uint32(f))
if uint32(bX)<2{goto G
}
aD=Fn13279(m,f)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
*_i32(a,uint32(l0)+72)=775
*_i32(a,uint32(l0)+64)=aD
bZ=int32(*_u8(a,uint32(f)+4))
if bZ&64!=0{T=aD
goto i
}
b0= *_i32(a,uint32(f))
*_i32(a,uint32(f))=b0-1
b1= *_i32(a,uint32(l0)+64)
T=b1
i:b2= *_i32(a,uint32(l0)+44)
Fn13322(m,T,b2,1836)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
h:Fn13573(m,u)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
g= *_i32(a,uint32(l0)+12)
b5=int32(*_u8(a,uint32(g)))
if b5==2{goto H
}
*(*int32)(unsafe.Add(a,_consts[42]))=l0
if N!=0{goto I
}
o=t
J: *_i32(a,uint32(o)+8)=1
ad= *_i32(a,uint32(l0)+12)
cB=int32(*_u16(a,uint32(ad)+6))
if cB&260!=0{goto d
}
H= *_i32(a,uint32(ad)+36)
if H==0{goto d
}
if H&1!=0{goto K
}
bk=H
L:cE=int32(*_u8(a,uint32(ad)))
if cE==1{goto M
}
bl=28094504
N:cF= *_i32(a,uint32(bl))
bm=bk+cF<<2
cG= *_i32(a,uint32(bm))
if cG==3{goto d
}
Fn13607(m,l0,bm)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
d:bn= *(*int32)(unsafe.Add(a,_consts[43]))
if bn!=0{goto O
}
cI= *_i32(a,uint32(g)+56)
bo=cI
P:m.T0[bo].(func(*base.Module,int32,int32))(m,l0,o)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
cK= *(*int32)(unsafe.Add(a,_consts[44]))
if cK==l0{goto Q
}
R:cN= *_i32(a,uint32(l0)+32)
*(*int32)(unsafe.Add(a,_consts[42]))=cN
bq= *_i32(a,uint32(l0)+28)
if bq!=0{goto S
}
T:if aC!=0{goto U
}
V:if o!=t{goto j
}
Fn13803(m,o)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
j:I=1
J= *(*int32)(unsafe.Add(a,_consts[42]))
if J==0{l=I
goto b
}
bv= *_i32(a,uint32(J)+12)
if bv==0{l=I
goto b
}
cV=int32(*_u8(a,uint32(bv)))
if cV==1{l=I
goto b
}
if L&131072!=0{l=I
goto b
}
if L&2097152==0{goto e
}
s= *_i32(a,uint32(l0)+16)
cW= *_i32(a,uint32(s))
bw=cW-1
*_i32(a,uint32(s))=bw
if bw==0{goto W
}
cY= *_i32(a,uint32(s)+4)
if cY&-1008!=0{goto e
}
Fn13207(m,s)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
e:c0=int32(*_u8(a,uint32(l0)+26))
if c0&4!=0{goto X
}
*(*int32)(unsafe.Add(a,_consts[45]))=l0
c:K= *_i32(a,uint32(J))
da= *(*int32)(unsafe.Add(a,_consts[38]))
if da!=0{goto Y
}
l=K+28|1
b:m.G0=t+16
return l
p:base.Wasm_trap_unreachable()
for{}
q:y=0
goto w
a:return 0
r:al=ae
am=O
R=P
goto t
u:c=al
d=am
an=R
Z:dd= *_i64(a,uint32(d))
ao=8
bK= *_i32(a,uint32(d+ao))
*_i32(a,uint32(c+ao))=bK
*_i64(a,uint32(c))=dd
ap=16
de= *_i64(a,uint32(d+ap))
aq=24
bL= *_i32(a,uint32(d+aq))
*_i32(a,uint32(c+aq))=bL
*_i64(a,uint32(c+ap))=de
ar=32
df= *_i64(a,uint32(d+ar))
as=40
bM= *_i32(a,uint32(d+as))
*_i32(a,uint32(c+as))=bM
*_i64(a,uint32(c+ar))=df
at=48
dg= *_i64(a,uint32(d+at))
au=56
bN= *_i32(a,uint32(d+au))
*_i32(a,uint32(c+au))=bN
*_i64(a,uint32(c+at))=dg
av=an+4
aw= -64
ax=d-aw
if ax!=O+p<<4{c=c-aw
d=ax
an=av
goto Z
}
x=av
goto v
x:ay=260
goto y
z:f=y
goto A
B:aA=775
goto C
D:aB=6
goto E
F:S= *_i32(a,uint32(l0)+44)
bW= *_i32(a,uint32(S))
*_i32(a,uint32(S))=bW+1
*_i32(a,uint32(l0)+72)=775
*_i32(a,uint32(l0)+64)=S
goto h
G:T=f
goto i
H:U= *_i32(a,uint32(g)+36)
if U&1!=0{goto aa
}
aE=U
ab:if aE==0{goto ac
}
ad: *_i32(a,uint32(l0)+8)=N
*_i32(a,uint32(l0)+4)=0
aF= *_i32(a,uint32(g)+68)
*_i32(a,uint32(l0))=aF
j= *_i32(a,uint32(l0)+28)
b9= *_i32(a,uint32(g)+20)
if uint32(b9)<uint32(j){goto ae
}
cg=int32(*_u8(a,uint32(g)+5))
if cg&1!=0{goto k
}
*_i32(a,uint32(l0))=aF+j*28
k:C= *_i32(a,uint32(g)+60)
if uint32(C)<=uint32(j){goto l
}
a3=l0+j<<4+48
a4=C-j
Y=a4&7
if Y!=0{goto af
}
a8=a3
a9=a4
ag:if 4294967288<uint32(j-C){goto l
}
e=a8
ba=a9
ah:i=0
*_i32(a,uint32(e+120))=i
*_i32(a,uint32(e+104))=i
*_i32(a,uint32(e+88))=i
*_i32(a,uint32(e+72))=i
*_i32(a,uint32(e+56))=i
*_i32(a,uint32(e+40))=i
*_i32(a,uint32(e+24))=i
bb=8
*_i32(a,uint32(e+bb))=i
bc=ba-bb
if bc!=0{e=e+128
ba=bc
goto ah
}
l:aa= *_i32(a,uint32(g)+36)
if aa&1!=0{goto ai
}
bd=aa
aj: *(*int32)(unsafe.Add(a,_consts[42]))=l0
*_i32(a,uint32(l0)+40)=bd
D= *(*int32)(unsafe.Add(a,_consts[46]))
if D==8755{goto ak
}
ac= *_i32(a,uint32(l0)+12)
cr=int32(*_u16(a,uint32(ac)+6))
if cr&260!=0{G=D
goto f
}
F= *_i32(a,uint32(ac)+36)
if F==0{G=D
goto f
}
if F&1!=0{goto al
}
bh=F
am:cu=int32(*_u8(a,uint32(ac)))
if cu==1{goto an
}
bi=28094504
ao:cv= *_i32(a,uint32(bi))
bj=bh+cv<<2
cw= *_i32(a,uint32(bj))
if cw==3{G=D
goto f
}
Fn13607(m,l0,bj)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
cy= *(*int32)(unsafe.Add(a,_consts[46]))
G=cy
f:cz= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=cz|131072
m.T0[G].(func(*base.Module,int32))(m,l0)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
goto j
aa:b6= *(*int32)(unsafe.Add(a,_consts[47]))
b7= *_i32(a,uint32(b6+U))
aE=b7
goto ab
ac:Fn12102(m,g)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
goto ad
ae:z= *_i32(a,uint32(l0)+28)
A= *_i32(a,uint32(l0)+12)
n= *_i32(a,uint32(A)+20)
ca=int32(*_u8(a,uint32(A)+5))
if ca&1==0{goto ap
}
aq:aG=z<<4
cc= *_i32(a,uint32(A)+44)
cd= *_i32(a,uint32(A)+60)
aH=cc+cd
if n==aH{goto ar
}
aK=l0+aG
aL=(aH-n)<<4
if n+1==z{goto as
}
aM=z-n
k=aK
aN=0
aO=aM& -2
at:B=k+aL
aP=40
aQ=k+aP
aR= *_i32(a,uint32(aQ))
*_i32(a,uint32(B+aP))=aR
aS=0
*_i32(a,uint32(aQ))=aS
W=32
dh= *_i64(a,uint32(k+W))
*_i64(a,uint32(B+W))=dh
aT=24
aU=k+aT
aV= *_i32(a,uint32(aU))
*_i32(a,uint32(B+aT))=aV
aW=16
di= *_i64(a,uint32(k+aW))
*_i64(a,uint32(B+aW))=di
*_i32(a,uint32(aU))=aS
X=aV|(aN|aR)
aX=k-W
aY=aO-2
if aY!=0{k=aX
aN=X
aO=aY
goto at
}
if aM&1==0{a2=X
goto au
}
aZ=X
q=aX+32
av:a0=aL+q
a1= *_i32(a,uint32(q)+8)
*_i32(a,uint32(a0)+8)=a1
dj= *_i64(a,uint32(q))
*_i64(a,uint32(a0))=dj
*_i32(a,uint32(q)+8)=0
a2=aZ|a1
au:if a2&65280==0{goto m
}
aw:cf= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=cf|524288
m:goto k
ap:cb= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=cb+n*28
goto aq
ar:V=l0+aG+41
aI=n-z
ax:ce=int32(*_u8(a,uint32(V)))
if ce!=0{goto aw
}
aJ=aI+1
if aJ!=0{V=V-16
aI=aJ
goto ax
}
goto m
as:aZ=0
q=aK+32
goto av
af:Z=a3
a5=Y
ay: *_i32(a,uint32(Z+8))=0
a6=Z+16
a7=a5-1
if a7!=0{Z=a6
a5=a7
goto ay
}
a8=a6
a9=C-j-Y
goto ag
ai:ch= *(*int32)(unsafe.Add(a,_consts[47]))
ci= *_i32(a,uint32(ch+aa))
bd=ci
goto aj
ak:cj= *_i32(a,uint32(l0))
ab= *_i32(a,uint32(l0)+12)
ck=int32(*_u16(a,uint32(ab)+6))
if ck&260!=0{goto g
}
E= *_i32(a,uint32(ab)+36)
if E==0{goto g
}
if E&1!=0{goto az
}
be=E
aA:cn=int32(*_u8(a,uint32(ab)))
if cn==1{goto aB
}
bf=28094504
aC:co= *_i32(a,uint32(bf))
bg=be+co<<2
cp= *_i32(a,uint32(bg))
if cp==3{goto g
}
Fn13607(m,l0,bg)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
g:l=cj|1
goto b
az:cl= *(*int32)(unsafe.Add(a,_consts[47]))
cm= *_i32(a,uint32(cl+E))
be=cm
goto aA
aB:bf=28094508
goto aC
al:cs= *(*int32)(unsafe.Add(a,_consts[47]))
ct= *_i32(a,uint32(cs+F))
bh=ct
goto am
an:bi=28094508
goto ao
I:o=N
goto J
K:cC= *(*int32)(unsafe.Add(a,_consts[47]))
cD= *_i32(a,uint32(cC+H))
bk=cD
goto L
M:bl=28094508
goto N
O:bo=bn
goto P
Q:cL= *(*int32)(unsafe.Add(a,_consts[38]))
if cL!=0{goto aD
}
bp=o
aE:Fn13609(m,l0,bp)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
goto R
aD:bp=0
goto aE
S:r=l0+48
br=bq
aF:cO=int32(*_u8(a,uint32(r+9)))
if cO==0{goto n
}
bs= *_i32(a,uint32(r))
cP= *_i32(a,uint32(bs))
bt=cP-1
*_i32(a,uint32(bs))=bt
if bt!=0{goto n
}
cQ= *_i32(a,uint32(r))
Fn13802(m,cQ)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
n:bu=br-1
if bu!=0{r=r+16
br=bu
goto aF
}
goto T
U:cS= *_i32(a,uint32(l0)+44)
Fn12107(m,cS)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
goto V
W:Fn13596(m,s)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
goto e
X:c1=28089384
h= *(*int32)(unsafe.Add(a,_consts[48]))
bx= *_i32(a,uint32(h)+8)
*(*int32)(unsafe.Add(a,_consts[48]))=bx
dk= *_i64(a,uint32(bx))
*(*int64)(unsafe.Add(a,_consts[45]))=dk
c2= *_i32(a,uint32(h)+4)
by=c2-h
if by==16384{goto aG
}
bA= *(*int32)(unsafe.Add(a,_consts[49]))
if 31<uint32(bA){goto o
}
c6= *(*int32)(unsafe.Add(a,_consts[50]))
if by!=c6{goto o
}
c7=28090640
c8= *(*int32)(unsafe.Add(a,_consts[51]))
*_i32(a,uint32(h)+8)=c8
*(*int32)(unsafe.Add(a,_consts[49]))=bA+1
*(*int32)(unsafe.Add(a,_consts[51]))=h
goto c
aG:bz= *(*int32)(unsafe.Add(a,_consts[52]))
if uint32(bz)<=31{goto aH
}
Fn11415(m,h)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
goto c
aH:c3=28090648
c4= *(*int32)(unsafe.Add(a,_consts[53]))
*_i32(a,uint32(h)+8)=c4
*(*int32)(unsafe.Add(a,_consts[52]))=bz+1
*(*int32)(unsafe.Add(a,_consts[53]))=h
goto c
o:Fn11415(m,h)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
goto c
Y:db=int32(*_u8(a,uint32(K)+24))
if db!=149{goto aI
}
bC=K
aJ:l=bC|1
goto b
aI: *(*int32)(unsafe.Add(a,_consts[54]))=K
bB=28089832
*_i32(a,uint32(J))=bB
bC=bB
goto aJ
}
func Fn13367(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var a0,b,f,a1,a2,q,Q,F,R,S,G,h,a3,C,n,a4 int32
var T,U,a5,a6,a7,V,W,X,a8,Y,a9,ba,D,Z,aa,ab int32
var ac,bb,bc,ad,ae,af,bd,ag,be,ah,bf,ai,bg,aj,bh,bi int32
var ak,al,am,bj,an,bk,ao,bl,ap,bm,aq,ar,bn,bo,bp,as int32
var at,au,bq,av,br,aw,bs,ax,bt,bu,bv,r,ay,H,az,aA int32
var I,i,bw,s,bx,aB,J,aC,d,e,aD,t,by,j,bz,bA int32
var bB,u,aE,K,aF,aG,L,k,bC,E,v,o,g,c,aH,aI int32
var bD,bE,bF,aJ,aK,aL,aM,bG,aN,bH,aO,bI,aP,aQ,aR,aS int32
var aT,bJ,N,bK,bL,w,bM,bN,p,bO,aU,aV,bP,aW,bQ,bR int32
var bS,bT,x,bU,bV,y,aX,O,aY,aZ,P,l,bW,z,bX,A int32
var B int32
_=bR
a0=m.G0
b=a0-96
m.G0=b
f= *_i32(a,uint32(l2)+4)
if f&2097220==4{goto m
}
T=l6&4
if T==0{goto h
}
if f&32==0{goto h
}
if l6&2!=0{goto b
}
U=0
a5=int32(*_u8(a,uint32(l0)))
if a5==2{goto n
}
V=U
W=U
o:X= *_i32(a,uint32(l2)+12)
if X!=0{goto p
}
Y=9844351
q:a9= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(b)+84)=a9
*_i32(a,uint32(b)+80)=Y
Fn13871(m,V,W,9557250,b+80)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:m.G0=b+96
return
m:if l6&16==0{goto b
}
if l1==l4{goto r
}
if l6&1==0{goto s
}
a1=int32(*_u8(a,uint32(l1)+16))
if a1&2!=0{goto t
}
a2=int32(*_u8(a,uint32(l0)))
if a2!=2{goto u
}
q= *(*int32)(unsafe.Add(a,_consts[15]))
Q= *_i32(a,uint32(q)+4)
F= *_i32(a,uint32(q))
if 160<=uint32(Q-F){goto v
}
R=176
S=Q-q
if uint32(S)<=uint32(R){goto w
}
G=S
x:h=Fn11462(m,G)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
*_i32(a,uint32(h)+8)=q
*(*int32)(unsafe.Add(a,_consts[15]))=h
*_i32(a,uint32(h)+4)=h+G
*_i32(a,uint32(h))=h+176
C=h+16
y:base.MemoryCopy(m,C,l0,int32(156))
*_i32(a,uint32(l5))=C
n=C
c:a4= *_i32(a,uint32(n)+4)
*_i32(a,uint32(n)+4)=a4|8
goto b
r:n=l0
goto c
s:n=l0
goto c
t:n=l0
goto c
u:n=l0
goto c
v: *_i32(a,uint32(q))=F+160
C=F
goto y
w:G=R
goto x
a:return
h:D= *_i32(a,uint32(l0)+4)
if T==0{goto i
}
Z=16
aa=D&Z
if aa!=f&Z{goto z
}
aq=64
if uint32(D&aq)<=uint32(f&aq){goto i
}
if l6&2!=0{goto b
}
ar=0
bn=int32(*_u8(a,uint32(l0)))
if bn==2{goto A
}
as=ar
at=ar
B:au= *_i32(a,uint32(l2)+12)
if au!=0{goto C
}
av=9844351
D:br= *_i32(a,uint32(l0)+8)
aw= *_i32(a,uint32(l0)+12)
if aw!=0{goto E
}
ax=9844351
F: *_i32(a,uint32(b)+40)=ax
*_i32(a,uint32(b)+36)=br
*_i32(a,uint32(b)+32)=av
Fn13871(m,as,at,8611716,b+32)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
n:a6= *_i32(a,uint32(l0)+108)
a7= *_i32(a,uint32(l0)+104)
V=a7
W=a6
goto o
p:a8= *_i32(a,uint32(X)+4)
Y=a8+20
goto q
i:if l6&16==0{goto G
}
if f&12==0{goto H
}
if l1==l4{goto d
}
if l6&1==0{goto d
}
bu=int32(*_u8(a,uint32(l1)+16))
if bu&2!=0{goto d
}
bv=int32(*_u8(a,uint32(l0)))
if bv!=2{goto d
}
r= *(*int32)(unsafe.Add(a,_consts[15]))
ay= *_i32(a,uint32(r)+4)
H= *_i32(a,uint32(r))
if 160<=uint32(ay-H){goto I
}
az=176
aA=ay-r
if uint32(aA)<=uint32(az){goto J
}
I=aA
K:i=Fn11462(m,I)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
*_i32(a,uint32(i)+8)=r
*(*int32)(unsafe.Add(a,_consts[15]))=i
*_i32(a,uint32(i)+4)=i+I
*_i32(a,uint32(i))=i+176
s=i+16
L:base.MemoryCopy(m,s,l0,int32(156))
*_i32(a,uint32(l5))=s
bx= *_i32(a,uint32(s)+4)
aB=l6&126
J=s
aC=bx
M: *_i32(a,uint32(J)+4)=aC|8
d=aB
e=J
j:aD= *_i32(a,uint32(l2)+16)
if aD!=0{goto N
}
t=l2
O:if f&2097152!=0{goto P
}
j=l2
Q:if d&32==0{goto R
}
bz= *_i32(a,uint32(e)+16)
if t==bz{goto S
}
if l1==l4{goto T
}
if d&1==0{goto U
}
bA=int32(*_u8(a,uint32(l1)+16))
if bA&2!=0{goto V
}
bB=int32(*_u8(a,uint32(e)))
if bB!=2{goto W
}
u= *(*int32)(unsafe.Add(a,_consts[15]))
aE= *_i32(a,uint32(u)+4)
K= *_i32(a,uint32(u))
if 160<=uint32(aE-K){goto X
}
aF=176
aG=aE-u
if uint32(aG)<=uint32(aF){goto Y
}
L=aG
Z:k=Fn11462(m,L)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
*_i32(a,uint32(k)+8)=u
*(*int32)(unsafe.Add(a,_consts[15]))=k
*_i32(a,uint32(k)+4)=k+L
*_i32(a,uint32(k))=k+176
E=k+16
aa:base.MemoryCopy(m,E,e,int32(156))
*_i32(a,uint32(l5))=E
v=d& -2
o=E
e: *_i32(a,uint32(o)+16)=t
g=v
c=o
k:if g&8==0{goto l
}
aH=7
if uint32(D&aH)<=uint32(f&aH){goto l
}
if g&2!=0{goto b
}
aI=0
bD=int32(*_u8(a,uint32(c)))
if bD==2{goto ab
}
aJ=aI
aK=aI
ac:aL=9844351
aM= *_i32(a,uint32(c)+12)
if aM!=0{goto ad
}
aN=aL
ae:bH= *_i32(a,uint32(c)+8)
aO= *_i32(a,uint32(j)+12)
if aO!=0{goto af
}
aP=aL
ag:aQ=f&1
if aQ!=0{goto ah
}
aR=8664871
ai: *_i32(a,uint32(b+16))=aR
*_i32(a,uint32(b)+12)=aP
*_i32(a,uint32(b)+4)=bH
*_i32(a,uint32(b))=aN
if f&4!=0{goto aj
}
aS=9037322
ak:if aQ!=0{goto al
}
aT=aS
am: *_i32(a,uint32(b)+8)=aT
Fn13871(m,aK,aJ,8610339,b)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
z:if l6&2!=0{goto b
}
ab=int32(*_u8(a,uint32(l0)))
if aa!=0{goto an
}
aj=0
if ab&255==2{goto ao
}
ak=aj
al=aj
ap:am= *_i32(a,uint32(l2)+12)
if am!=0{goto aq
}
an=9844351
ar:bk= *_i32(a,uint32(l0)+8)
ao= *_i32(a,uint32(l0)+12)
if ao!=0{goto as
}
ap=9844351
at: *_i32(a,uint32(b)+56)=ap
*_i32(a,uint32(b)+52)=bk
*_i32(a,uint32(b)+48)=an
Fn13871(m,al,ak,8611779,b+48)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
an:ac=0
if ab&255==2{goto au
}
ad=ac
ae=ac
av:af= *_i32(a,uint32(l2)+12)
if af!=0{goto aw
}
ag=9844351
ax:be= *_i32(a,uint32(l0)+8)
ah= *_i32(a,uint32(l0)+12)
if ah!=0{goto ay
}
ai=9844351
az: *_i32(a,uint32(b)+72)=ai
*_i32(a,uint32(b)+68)=be
*_i32(a,uint32(b)+64)=ag
Fn13871(m,ae,ad,8611838,b- -64)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
au:bb= *_i32(a,uint32(l0)+104)
bc= *_i32(a,uint32(l0)+108)
ad=bc
ae=bb
goto av
aw:bd= *_i32(a,uint32(af)+4)
ag=bd+20
goto ax
ay:bf= *_i32(a,uint32(ah)+4)
ai=bf+20
goto az
ao:bh= *_i32(a,uint32(l0)+104)
bi= *_i32(a,uint32(l0)+108)
ak=bi
al=bh
goto ap
aq:bj= *_i32(a,uint32(am)+4)
an=bj+20
goto ar
as:bl= *_i32(a,uint32(ao)+4)
ap=bl+20
goto at
A:bo= *_i32(a,uint32(l0)+108)
bp= *_i32(a,uint32(l0)+104)
as=bp
at=bo
goto B
C:bq= *_i32(a,uint32(au)+4)
av=bq+20
goto D
E:bs= *_i32(a,uint32(aw)+4)
ax=bs+20
goto F
G:d=l6
e=l0
goto j
H:d=l6
e=l0
goto j
d:aB=l6
J=l0
aC=D
goto M
I: *_i32(a,uint32(r))=H+160
s=H
goto L
J:I=az
goto K
N:t=aD
goto O
P:by=int32(*_u8(a,uint32(t)+4))
if by&64==0{goto b
}
j=t
goto Q
R:g=d
c=e
goto k
S:g=d
c=e
goto k
T:v=d
o=e
goto e
U:v=d
o=e
goto e
V:v=d
o=e
goto e
W:v=d
o=e
goto e
X: *_i32(a,uint32(u))=K+160
E=K
goto aa
Y:L=aF
goto Z
l:if g&4==0{goto g
}
N=Fn13382(m,c,l1,j,l3)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if g&2!=0{goto b
}
if N==2{goto g
}
if N== -1{goto aA
}
Fn13383(m,c,l1,j,l3,N)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
g:if g&64==0{goto b
}
x= *_i32(a,uint32(c)+4)
if x&268435456==0{goto b
}
if l1==l4{goto aB
}
if g&1==0{goto aC
}
bU=int32(*_u8(a,uint32(l1)+16))
if bU&2!=0{goto aD
}
bV=int32(*_u8(a,uint32(c)))
if bV!=2{goto aE
}
y= *(*int32)(unsafe.Add(a,_consts[15]))
aX= *_i32(a,uint32(y)+4)
O= *_i32(a,uint32(y))
if 160<=uint32(aX-O){goto aF
}
aY=176
aZ=aX-y
if uint32(aZ)<=uint32(aY){goto aG
}
P=aZ
aH:l=Fn11462(m,P)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
*_i32(a,uint32(l)+8)=y
*(*int32)(unsafe.Add(a,_consts[15]))=l
*_i32(a,uint32(l)+4)=l+P
*_i32(a,uint32(l))=l+176
z=l+16
aI:base.MemoryCopy(m,z,c,int32(156))
*_i32(a,uint32(l5))=z
bX= *_i32(a,uint32(z)+4)
A=bX
B=z
f: *_i32(a,uint32(B)+4)=A& -268435457
goto b
ab:bE= *_i32(a,uint32(c)+104)
bF= *_i32(a,uint32(c)+108)
aJ=bF
aK=bE
goto ac
ad:bG= *_i32(a,uint32(aM)+4)
aN=bG+20
goto ae
af:bI= *_i32(a,uint32(aO)+4)
aP=bI+20
goto ag
ah:aR=9844351
goto ai
aj:aS=8891405
goto ak
al:aT=9114399
goto am
aA:bL=m.G0
w=bL-16
m.G0=w
bM=Fn13372(m,l4)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
p=Fn11451(m)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
aU=1
*_i32(a,uint32(p))=aU
aV=p+160
bP=int32(*_u8(a,uint32(c)))
if bP==aU{goto aJ
}
base.MemoryCopy(m,aV,c,int32(156))
aK:aW=p+4
bQ=int32(*_u8(a,uint32(j)))
if bQ==1{goto aL
}
base.MemoryCopy(m,aW,j,int32(156))
aM: *_i32(a,uint32(p)+320)=l3
*_i32(a,uint32(p)+316)=l1
*_i32(a,uint32(w)+8)=13
*_i32(a,uint32(w))=p
bR=Fn13301(m,bM,w)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
m.G0=w+16
goto g
aJ:base.MemoryCopy(m,aV,c,int32(92))
goto aK
aL:base.MemoryCopy(m,aW,j,int32(92))
goto aM
aB:A=x
B=c
goto f
aC:A=x
B=c
goto f
aD:A=x
B=c
goto f
aE:A=x
B=c
goto f
aF: *_i32(a,uint32(y))=O+160
z=O
goto aI
aG:P=aY
goto aH
}
func Fn14278(m*base.Module,l0 int32){a:=m.M
var bj,bk,bl,j,af,g,k,G,bm,ag,ah,ai,bn,aj,f,bo int32
var H,v,ak,al,c,n,am,an,bp,ao,bq,br,bs,bt,bu,b int32
var bv,ap,d,bw,h,aq,I,o,bx,ar,as,by,bz,bA,bB,bC int32
var at,bD,bE,bF,bG,au,bH,av,w,J,aw,K,bI,bJ,ax,p int32
var ay,bK,bL,az,e,q,L,aA,x,aB,aC,y,aD,aE,aF,bM int32
var z,N,aG,O,P,Q,aH,R,aI,S,A,B,T,U,aJ,aK int32
var bN,bO,bP,V,r,bQ,aL,W,X,aM,aN,aO,C,bR,aP,D int32
var bS,E,s,bT,bU,t,bV,bW,bX,bY,aQ,bZ,aR,b0,b1,aS int32
var Y,b2,l,b3,b4,b5,b6,b7,b8,F,b9,ca,cb,aT,i,aU int32
var cc,cd,ce,cf,cg,ch,ci,cj,ck,cl,cm,cn,co,aV,aW,cp int32
var aX,aY,cq,cr,Z,cs,aZ,a0,a1,ct,cu,aa,a2,a3,cv,u int32
var cw,a4,a5,cx,cy,cz,cA,cB,a6,cC,cD,cE,cF,a7,a8,ab int32
var a9,ba,bb,ac,cG,cH,bc,bd,cI,cJ,ad,cK,be,bf,cL,bg int32
var ae,bh,bi int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=bz,bB,bD,bF,bO,ce,ch,ck,cn,cq,cs,cy,cA,cC,cE,cI
_=cK
bj=m.G0
bk=m.G4
if bj-bk<65536{goto r
}
bl=m.G0
j=bl-16
m.G0=j
af= *(*int32)(unsafe.Add(a,_consts[55]))
g= *(*int32)(unsafe.Add(a,_consts[56]))
if g<=0{f=g
goto e
}
k=g
s:G=int32(*_i8(a,uint32(k+(af-1))))
bm=Fn37982(m,23790160,G,18)
a=m.M
if bm!=0{goto t
}
ag=1
if ag<k{k=k-ag
goto s
}
f=0
e:bo= *(*int32)(unsafe.Add(a,_consts[57]))
H=1
v=g-f
ak=v+H
if uint32(ak)<=uint32(H){goto u
}
al=ak
v:c=Fn38022(m,al)
a=m.M
if c!=0{goto w
}
cd= *(*int32)(unsafe.Add(a,_consts[58]))
ce=Fn37951(m,9722571,24,1,cd)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
r:base.Wasm_trap_unreachable()
for{}
t:ah= *(*int32)(unsafe.Add(a,_consts[59]))
if ah==0{f=k
goto e
}
ai=Fn37989(m,ah,G)
a=m.M
bn=int32(*_u8(a,uint32(ai)))
if bn==G&255{goto x
}
aj=0
y:f=k-base.B2i32(aj!=0)
goto e
x:aj=ai
goto y
b:m.G0=j+16
return
g:Fn14256(m)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
cH= *(*int32)(unsafe.Add(a,_consts[60]))
bc=cH-d+1
if bc!=0{goto z
}
A: *(*int32)(unsafe.Add(a,_consts[56]))=h
cI=28158652
cJ= *(*int32)(unsafe.Add(a,_consts[60]))
ad=cJ+(h-d)
*(*int32)(unsafe.Add(a,_consts[60]))=ad
cK=28158656
be= *(*int32)(unsafe.Add(a,_consts[61]))
if be<ad{goto B
}
bf=ad
C: *(*int32)(unsafe.Add(a,_consts[61]))=bf
Fn14257(m,ac,bb)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
Fn38023(m,ac)
a=m.M
bg= *_i32(a,uint32(b))
if bg!=0{goto D
}
h:Fn38023(m,b)
a=m.M
Fn38023(m,c)
a=m.M
goto b
c:Fn38023(m,c)
a=m.M
if 0<e{goto E
}
F:if u!=0{goto G
}
a7=4
H: *(*int32)(unsafe.Add(a,_consts[62]))=a7
a8= *_i32(a,uint32(b))
if a8!=0{goto I
}
J:Fn38023(m,b)
a=m.M
goto b
i:Fn14257(m,j+14,1)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
u=a3
goto c
j:if a2&255==0{u=aa
goto c
}
a3=aa
goto i
k:aW=1
cp= *(*int32)(unsafe.Add(a,_consts[60]))
aX=cp-d+aW
if aX!=0{goto K
}
L: *(*int32)(unsafe.Add(a,_consts[56]))=h
cq=28158652
cr= *(*int32)(unsafe.Add(a,_consts[60]))
Z=cr+(h-d)
*(*int32)(unsafe.Add(a,_consts[60]))=Z
cs=28158656
aZ= *(*int32)(unsafe.Add(a,_consts[61]))
if aZ<Z{goto M
}
a0=Z
N: *(*int32)(unsafe.Add(a,_consts[61]))=a0
a1= *_i32(a,uint32(b))
ct=Fn37997(m,a1)
a=m.M
Fn14257(m,a1,ct)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
aa=aW
a2=aV
goto j
O:u=0
goto c
P:cm= *(*int32)(unsafe.Add(a,_consts[58]))
cn=Fn37951(m,9722571,24,1,cm)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
Q:cj= *(*int32)(unsafe.Add(a,_consts[58]))
ck=Fn37951(m,9722571,24,1,cj)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
R:cg= *(*int32)(unsafe.Add(a,_consts[58]))
ch=Fn37951(m,9722571,24,1,cg)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
u:al=H
goto v
w:if v!=0{goto S
}
T:n=0
*_u8(a,uint32(v+c))=uint8(n)
*(*int32)(unsafe.Add(a,_consts[63]))=32
*(*int32)(unsafe.Add(a,_consts[64]))=n
*(*int32)(unsafe.Add(a,_consts[65]))=n
*(*uint8)(unsafe.Add(a,_consts[66]))=uint8(n)
am= *(*int32)(unsafe.Add(a,_consts[67]))
if am==n{goto l
}
an=m.T0[am].(func(*base.Module,int32,int32,int32)int32)(m,c,f,g)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
if an!=0{b=an
goto m
}
ao=0
bq= *(*int32)(unsafe.Add(a,_consts[67]))
if bq==ao{goto l
}
br= *(*int32)(unsafe.Add(a,_consts[64]))
if br!=0{b=ao
goto m
}
l:bs=1
*(*uint8)(unsafe.Add(a,_consts[66]))=uint8(bs)
bt=Fn14236(m,c,10094)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
b=bt
m:Fn14239(m)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
ap= *(*int32)(unsafe.Add(a,_consts[60]))
if g<ap{goto U
}
d=ap
V: *(*int32)(unsafe.Add(a,_consts[56]))=d
if b==0{goto n
}
bw= *_i32(a,uint32(b))
if bw==0{goto n
}
if f<d{goto W
}
h=d
X:aq= -1
I=b+4
Y:o=aq+1
bx= *_i32(a,uint32(I))
if bx!=0{aq=o
I=I+4
goto Y
}
if o!=0{goto Z
}
e=0
o:if l0!=42{goto aa
}
z=0
N=base.B2i32(e!=z)
if e<N{bb=z
ac=z
goto g
}
aG=0
O=aG
P=z
Q=b+N<<2
aH=e-N+1
R=aG
ab:aI= *_i32(a,uint32(Q))
S=Fn37997(m,aI)
a=m.M
A=R+S
B=A+1
if uint32(B)<=uint32(O){V=O
r=P
goto p
}
T=1
U=B<<(uint(T)%32)
if uint32(U)<=uint32(T){goto ac
}
aJ=U
ad:aK=Fn38025(m,P,aJ)
a=m.M
if aK!=0{V=U
r=aK
goto p
}
bN= *(*int32)(unsafe.Add(a,_consts[58]))
bO=Fn37951(m,9722571,24,1,bN)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
S:base.MemoryCopy(m,c,f+af,v)
goto T
a:return
U:d=g
goto V
Z:au=4
Fn37972(m,b+au,o,au,10095)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if o!=1{goto ae
}
*_i32(a,uint32(b+8))=0
af:bK= *_i32(a,uint32(b))
Fn38023(m,bK)
a=m.M
bL= *_i32(a,uint32(b)+4)
az=0
*_i32(a,uint32(b)+4)=az
*_i32(a,uint32(b))=bL
e=az
goto o
n:Fn38023(m,b)
a=m.M
Fn38023(m,c)
a=m.M
ar= *(*int32)(unsafe.Add(a,_consts[68]))
as= *(*int32)(unsafe.Add(a,_consts[69]))
if as!=0{goto ag
}
ah:bB=Fn37926(m,ar)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
at= *(*int32)(unsafe.Add(a,_consts[58]))
bD=Fn37942(m,7,at)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
bF=Fn37926(m,at)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
goto b
W:h=f
goto X
ag:by= *(*int32)(unsafe.Add(a,_consts[70]))
bz=Fn37951(m,by,1,as,ar)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[69]))=0
goto ah
ae:av=1
w=av
J=b+8
aw=o-av
ai:K= *_i32(a,uint32(J))
bI= *_i32(a,uint32(b+w<<2))
bJ=Fn37990(m,K,bI)
a=m.M
if bJ==0{goto aj
}
ax=w+1
*_i32(a,uint32(b+ax<<2))=K
p=ax
ak:ay=aw-1
if ay!=0{w=p
J=J+4
aw=ay
goto ai
}
*_i32(a,uint32(b+p<<2+4))=0
if p==1{goto af
}
e=p
goto o
aj:Fn38023(m,K)
a=m.M
p=w
goto ak
al:D= *_i32(a,uint32(b))
bS=int32(*_u8(a,uint32(D)))
if bS==0{goto O
}
E=Fn37990(m,D,c)
a=m.M
s=0
*_u16(a,uint32(j)+14)=uint16(s)
if e!=0{i=s
goto d
}
bT=int32(*(*uint8)(unsafe.Add(a,_consts[66])))
if bT!=1{goto q
}
bU=m.G0
t=bU-144
m.G0=t
if E!=0{goto am
}
bX=Fn14104(m,D,t)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
aQ=bX
an:bZ= *_i32(a,uint32(t)+24)
m.G0=t+144
if base.B2i32(aQ==0)&base.B2i32(bZ&61440==16384)!=0{goto ao
}
b1=int32(*(*uint8)(unsafe.Add(a,_consts[66])))
if b1!=1{goto q
}
aS= *_i32(a,uint32(b))
Y=0
b2=m.G0
l=b2-144
m.G0=l
b3=Fn14105(m,aS,l)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
if b3!=0{F=Y
goto f
}
b5= *_i32(a,uint32(l)+24)
if b5&61440!=40960{F=Y
goto f
}
b6=Fn14104(m,aS,l)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
if b6!=0{F=Y
goto f
}
b8= *_i32(a,uint32(l)+24)
F=base.B2i32(b8&61440==16384)
f:m.G0=l+144
if F!=0{i=s
goto d
}
q:b9= *(*int32)(unsafe.Add(a,_consts[56]))
ca= *(*int32)(unsafe.Add(a,_consts[60]))
if b9!=ca{i=s
goto d
}
cb= *(*int32)(unsafe.Add(a,_consts[65]))
if cb!=0{i=s
goto d
}
aT= *(*int32)(unsafe.Add(a,_consts[63]))
*_u8(a,uint32(j)+14)=uint8(aT)
i=aT
d:if E==0{goto ap
}
aq:Fn14256(m)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
if E!=0{aV=i
goto k
}
aa=0
a2=i
goto j
aa:if l0!=63{goto al
}
if e==0{goto ar
}
aE=e
aF=b
as:Fn14284(m,aF,aE)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
Fn38023(m,c)
a=m.M
goto b
ar:q=Fn38025(m,b,12)
a=m.M
if q==0{goto R
}
L=1
aA= *_i32(a,uint32(q))
x=Fn37997(m,aA)
a=m.M
aB=x+L
if uint32(aB)<=uint32(L){goto at
}
aC=aB
au:y=Fn38022(m,aC)
a=m.M
if y==0{goto Q
}
if x!=0{goto av
}
aw:aD=0
*_i32(a,uint32(q)+8)=aD
*_i32(a,uint32(q)+4)=y
*_u8(a,uint32(y+x))=uint8(aD)
aE=1
aF=q
goto as
at:aC=L
goto au
av:base.MemoryCopy(m,y,aA,x)
goto aw
ax:bb=B
ac=C
goto g
p:if S!=0{goto ay
}
az:bQ=0
*_u8(a,uint32(r+A))=uint8(bQ)
aL=A+2
if uint32(V)<uint32(aL){goto aA
}
aO=V
C=r
aB:bR=32
*_u16(a,uint32(C+A))=uint16(bR)
aP=aH-1
if aP!=0{O=aO
P=C
Q=Q+4
aH=aP
R=B
goto ab
}
goto ax
ac:aJ=T
goto ad
ay:base.MemoryCopy(m,r+R,aI,S)
goto az
aA:W=1
X=aL<<(uint(W)%32)
if uint32(X)<=uint32(W){goto aC
}
aM=X
aD:aN=Fn38025(m,r,aM)
a=m.M
if aN==0{goto P
}
aO=X
C=aN
goto aB
aC:aM=W
goto aD
am:bV=Fn14105(m,D,t)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
aQ=bV
goto an
ao:aR=47
*_u8(a,uint32(j)+14)=uint8(aR)
Fn14256(m)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
if E==0{a3=0
goto i
}
aV=aR
goto k
ap:aU=0
if i&255==aU{u=aU
goto c
}
goto aq
K:aY= *(*int32)(unsafe.Add(a,_consts[55]))
base.MemoryCopy(m,aY+h,aY+d,aX)
goto L
M:a0=aZ
goto N
E:if u|(base.B2i32(l0!=9)|base.B2i32(bo!=4))==0{goto aE
}
a4= *(*int32)(unsafe.Add(a,_consts[68]))
a5= *(*int32)(unsafe.Add(a,_consts[69]))
if a5!=0{goto aF
}
aG:cA=Fn37926(m,a4)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
a6= *(*int32)(unsafe.Add(a,_consts[58]))
cC=Fn37942(m,7,a6)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
cE=Fn37926(m,a6)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
goto F
aE:Fn14284(m,b,e)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
goto b
aF:cx= *(*int32)(unsafe.Add(a,_consts[70]))
cy=Fn37951(m,cx,1,a5,a4)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[69]))=0
goto aG
G:a7=0
goto H
I:ab=b+4
a9=a8
aH:Fn38023(m,a9)
a=m.M
ba= *_i32(a,uint32(ab))
if ba!=0{ab=ab+4
a9=ba
goto aH
}
goto J
z:bd= *(*int32)(unsafe.Add(a,_consts[55]))
base.MemoryCopy(m,bd+h,bd+d,bc)
goto A
B:bf=be
goto C
D:ae=b+4
bh=bg
aI:Fn38023(m,bh)
a=m.M
bi= *_i32(a,uint32(ae))
if bi!=0{ae=ae+4
bh=bi
goto aI
}
goto h
goto h
}
func Fn14889(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var dh,T,c,b,di,a4,av,a5,dj,U,V,B,dk,a6,a7,aw int32
var W,X,dl,Y,C,Z,a8,a9,ba,bb,bc,ax,bd,dm,be,bf int32
var ay,bg,bh,dn,do,az,aA,i,bi,bj,bk,bl,bm,bn,aB,dp int32
var aa,bo,bp,bq,ab,aC,aD,dq,dr,D,br,bs,bt,bu,aE,bv int32
var ds,bw,bx,aF,by,bz,bA,dt,E,bB,bC,bD,d,bE,du,bF int32
var bG,ac,aG,aH,bH,dv,bI,ad,bJ,bK,dw,bL,bM,bN,F,ae int32
var bO,bP,bQ,af,G,H,ag,bR,bS,bT,aI,bU,bV,bW,bX,bY int32
var j,aJ,aK,aL,bZ,dx,dy,b0,b1,ah,b2,aM,b3,b4,b5,k int32
var I,dz,dA,b6,l,aN,dB,dC,b7,n,ai,b8,aj,J,aO,b9 int32
var dD,ca,cb,dE,ak,e,aP,aQ,K,aR,cc,aS,aT,dF,dG,L int32
var cd,al,ce,cf,cg,o,ch,ci,cj,ck,cl,N,p,dH,dI,cm int32
var aU,q,dJ,dK,cn,g,am,co,cp,cq,cr,cs,r,ct,cu,cv int32
var cw,cx,O,s,dL,dM,cy,aV,t,dN,dO,cz,aW,cA,an,ao int32
var cB,aX,cC,cD,cE,u,cF,cG,cH,cI,cJ,f,dP,aY,cK,ap int32
var cL,aZ,dQ,P,cM,aq,cN,cO,cP,v,cQ,cR,cS,cT,cU,Q int32
var w,dR,dS,cV,a0,x,dT,dU,cW,h,ar,cX,cY,cZ,c0,c1 int32
var y,c2,c3,c4,c5,c6,R,z,dV,dW,c7,a1,A,dX,dY,c8 int32
var a2,c9,as,at,da,S,db,dc int32
var dZ,dd,de,d0,d1,d2,d3,d4,d5,d6,d7,d8,d9,ea,df,a3 int64
var au,dg int64
dh=m.G0
T=dh-256
m.G0=T
c= *_i32(a,uint32(l0)+4)
b=l1-c
di= *_i32(a,uint32(l0)+184)
a4=int32(1)<<(uint(di)%32)
av= *_i32(a,uint32(l0)+16)
if uint32(a4)<uint32(b-av){goto u
}
a5=av
v:dj= *_i32(a,uint32(l0)+24)
U= *_i32(a,uint32(l0)+196)
V=6
dZ= *_i64(a,uint32(l1))
dd=dZ* -3523014627271114752
B= *_i32(a,uint32(l0)+180)
dk= *_i32(a,uint32(B)+192)
a6= *_i32(a,uint32(l0)+12)
if uint32(V)<=uint32(U){goto w
}
a7=U
x:de= *_i64(a,uint32(l0)+80)
aw= *_i32(a,uint32(l0)+36)
W= *_i32(a,uint32(l0)+40)
X= *_i32(a,uint32(l0)+92)
dl= *_i32(a,uint32(l0)+220)
if dl==0{goto y
}
*_i32(a,uint32(l0)+28)=b
E=base.I32_wrap_i64(int64(uint64(dd^de)>>(uint(base.I64_extend_i32_u(56-aw))%64)))
z:if dj!=0{goto A
}
bB=a5
B:if uint32(V)<uint32(U){goto C
}
bC=0
D:bD=2
d=c+a6
bE=int32(1)<<(uint(a7)%32)
du= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(l0)+88)=du+E
bF=E&255*16843009
bG=int32(uint32(E)>>(uint(bD)%32))&1073741760
ac=W+bG
aG=int32(*_u8(a,uint32(ac)))
aH=72
df=0
E:bH=aH+ac
dv= *_i32(a,uint32(bH-12))
bI=dv^bF
ad= -2139062144
bJ=16843009
bK=2113665
dw= *_i32(a,uint32(bH-16))
bL=dw^bF
a3=base.I64_extend_i32_u(int32(uint32((bI|ad-bJ|bI)&ad*bK)>>24)&240)|df<<8|base.I64_extend_i32_u(int32(uint32((bL|ad-bJ|bL)&ad*bK)>>28))
bM=aH-8
if 11<bM{aH=bM
df=a3
goto E
}
bN=X+bG<<2
if a3== -1{goto F
}
F=0
au=base.I64_rotr(a3^-1,base.I64_extend_i32_u(aG))
ae=bE
G:bO=(base.I32_wrap_i64(base.I64_ctz(au))+aG)&63
if bO!=0{goto H
}
af=F
G=ae
I:dg=(au-1)&au
if dg==0{H=af
ag=G
goto b
}
if G!=0{F=af
au=dg
ae=G
goto G
}
H=af
ag=G
b:bR=63
bS=(aG-1)&bR
if bS!=0{goto J
}
bT=bR
K:aI=bT+bS
*_u8(a,uint32(ac))=uint8(aI)
*_u8(a,uint32(aI+ac))=uint8(E)
bU= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=bU+1
*_i32(a,uint32(bN+aI<<2))=bU
bV=3
if H==0{aj=bV
goto e
}
bW=4
bX=3
bY=l2-bX
j=bV
aJ=0
L:aK= *_i32(a,uint32(T+aJ<<2))
aL=c+aK
bZ=3
dx= *_i32(a,uint32(aL+j-bZ))
dy= *_i32(a,uint32(l1+j-bZ))
if dx!=dy{ai=j
goto f
}
if uint32(bY)<=uint32(l1){goto M
}
b0= *_i32(a,uint32(aL))
b1= *_i32(a,uint32(l1))
if b0==b1{goto N
}
n=int32(uint32(base.I32_ctz(b0^b1))>>3)
g:if uint32(n)<=uint32(j){ai=j
goto f
}
*_i32(a,uint32(l3))=b+bX-aK
if l1+n==l2{aj=n
goto e
}
ai=n
f:b8=aJ+1
if b8!=H{j=ai
aJ=b8
goto L
}
aj=ai
e:J= *_i32(a,uint32(B))
aO= *_i32(a,uint32(B)+4)
b9=J-(a6+aO)
dD= *_i32(a,uint32(B)+92)
ca=dD+base.I32_wrap_i64(int64(uint64(dd)>>(uint(base.I64_extend_i32_u(66-dk))%64)))<<(uint(bD)%32)<<2
cb= *_i32(a,uint32(ca)+12)
dE= *_i32(a,uint32(B)+100)
ak=ag+bC
if ak==0{goto O
}
e=l1+4
aP=3
if uint32(aP)<=uint32(ak){goto P
}
aQ=ak
Q:K=aj
aR=ca
cc=aQ
R:aS= *_i32(a,uint32(aR))
if aS==0{goto S
}
aT=aS+aO
dF= *_i32(a,uint32(aT))
dG= *_i32(a,uint32(l1))
if dF!=dG{ao=K
goto h
}
L=aT+4
cd=e+(J-L)
if uint32(cd)<uint32(l2){goto T
}
al=l2
U:ce=al-3
if uint32(e)<uint32(ce){goto V
}
N=L
p=e
W:if uint32(al-1)<=uint32(p){aU=N
q=p
goto i
}
dH=int32(*_u16(a,uint32(N)))
dI=int32(*_u16(a,uint32(p)))
if dH!=dI{aU=N
q=p
goto i
}
cm=2
aU=N+cm
q=p+cm
i:if uint32(q)<uint32(al){goto X
}
cn=q
Y:g=cn-e
j:if J==g+L{goto Z
}
cA=g
aa:an=cA+4
if uint32(an)<=uint32(K){ao=K
goto h
}
*_i32(a,uint32(l3))=b+b9+aP-aS
if an+l1==l2{S=an
goto a
}
ao=an
h:cB=cc-1
if cB!=0{K=ao
aR=aR+4
cc=cB
goto R
}
aX=ao
cC=aQ
ab:cD=ak-cC
cE=cb&255
if uint32(cD)<uint32(cE){goto ac
}
u=cE
ad:if u==0{S=aX
goto a
}
cF=u&3
if 4<=uint32(u){goto ae
}
af:cI=cF
ag:cJ=cI-1
if cJ!=0{cI=cJ
goto ag
}
ah:f=l1+4
dP= *_i32(a,uint32(l1))
aY=dE+int32(uint32(cb)>>8)<<2
cK=u
ap=aX
ai:cL= *_i32(a,uint32(aY))
aZ=aO+cL
dQ= *_i32(a,uint32(aZ))
if dQ!=dP{at=ap
goto k
}
P=aZ+4
cM=f+(J-P)
if uint32(cM)<uint32(l2){goto aj
}
aq=l2
ak:cN=aq-3
if uint32(f)<uint32(cN){goto al
}
Q=P
w=f
am:if uint32(aq-1)<=uint32(w){a0=Q
x=w
goto l
}
dR=int32(*_u16(a,uint32(Q)))
dS=int32(*_u16(a,uint32(w)))
if dR!=dS{a0=Q
x=w
goto l
}
cV=2
a0=Q+cV
x=w+cV
l:if uint32(x)<uint32(aq){goto an
}
cW=x
ao:h=cW-f
m:if J==h+P{goto ap
}
c9=h
aq:as=c9+4
if uint32(as)<=uint32(ap){at=ap
goto k
}
*_i32(a,uint32(l3))=b+b9+3-cL
if l1+as==l2{S=as
goto a
}
at=as
k:da=cK-1
if da!=0{aY=aY+4
cK=da
ap=at
goto ai
}
S=at
a:m.G0=T+256
return S
u:a5=b-a4
goto v
w:a7=V
goto x
y:Y=l0+44
C= *_i32(a,uint32(l0)+28)
if uint32(b-C)<385{goto ar
}
if uint32(C)<=4294967199{goto as
}
az=X
aA=W
at:i=b-32
bi=8
bj=1
bk=l1+bj
bl=i+c
bm=bk-bl+bj
if uint32(bi)<=uint32(bm){goto au
}
bn=bm
av:if uint32(bl)<=uint32(bk){goto aw
}
aB=0
ax:if uint32(i+aB)<=uint32(i){ab=i
aC=az
aD=aA
goto n
}
dp= *_i32(a,uint32(l0)+36)
d3= *_i64(a,uint32(l0)+80)
aa=i
bo=aB
ay:d4= *_i64(a,uint32(aa+c))
d5=int64(uint64(d4*-3523014627271114752^d3)>>(uint(base.I64_extend_i32_u(56-dp))%64))
*_u32(a,uint32(Y+aa&7<<2))=uint32(d5)
bp=1
bq=bo-bp
if bq!=0{aa=aa+bp
bo=bq
goto ay
}
ab=i
aC=az
aD=aA
n:if uint32(ab)<uint32(b){goto az
}
aA: *_i32(a,uint32(l0)+28)=b
bA=Y+b&7<<2
dt= *_i32(a,uint32(bA))
d9= *_i64(a,uint32(b+c)+8)
ea=int64(uint64(d9*-3523014627271114752^de)>>(uint(base.I64_extend_i32_u(56-aw))%64))
*_u32(a,uint32(bA))=uint32(ea)
E=dt
goto z
ar:ab=C
aC=X
aD=W
goto n
as:Z=0
aB:a8=C+Z
a9=2
ba=Y+a8&7<<(uint(a9)%32)
bb= *_i32(a,uint32(ba))
d0= *_i64(a,uint32(l0)+80)
d1= *_i64(a,uint32(Z+(C+c+8)))
d2=int64(uint64(d0^d1*-3523014627271114752)>>(uint(base.I64_extend_i32_u(56-aw))%64))
*_u32(a,uint32(ba))=uint32(d2)
bc=int32(uint32(bb)>>(uint(a9)%32))&1073741760
ax=W+bc
bd=63
dm=int32(*_u8(a,uint32(ax)))
be=(dm-1)&bd
if be!=0{goto aC
}
bf=bd
aD:ay=bf+be
*_u8(a,uint32(ax))=uint8(ay)
*_u8(a,uint32(ax+ay))=uint8(bb)
bg=2
*_i32(a,uint32(X+bc<<(uint(bg)%32)+ay<<(uint(bg)%32)))=a8
bh=Z+1
if bh!=96{Z=bh
goto aB
}
dn= *_i32(a,uint32(l0)+40)
do= *_i32(a,uint32(l0)+92)
az=do
aA=dn
goto at
aC:bf=0
goto aD
au:bn=bi
goto av
aw:aB=bn
goto ax
az:dq= *_i32(a,uint32(l0)+4)
dr= *_i32(a,uint32(l0)+36)
D=ab
aE:br=2
bs=Y+D&7<<(uint(br)%32)
bt= *_i32(a,uint32(bs))
d6= *_i64(a,uint32(l0)+80)
d7= *_i64(a,uint32(D+(dq+8)))
d8=int64(uint64(d6^d7*-3523014627271114752)>>(uint(base.I64_extend_i32_u(56-dr))%64))
*_u32(a,uint32(bs))=uint32(d8)
bu=int32(uint32(bt)>>(uint(br)%32))&1073741760
aE=aD+bu
bv=63
ds=int32(*_u8(a,uint32(aE)))
bw=(ds-1)&bv
if bw!=0{goto aF
}
bx=bv
aG:aF=bx+bw
*_u8(a,uint32(aE))=uint8(aF)
*_u8(a,uint32(aE+aF))=uint8(bt)
by=2
*_i32(a,uint32(aC+bu<<(uint(by)%32)+aF<<(uint(by)%32)))=D
bz=D+1
if uint32(bz)<uint32(b){D=bz
goto aE
}
goto aA
aF:bx=0
goto aG
A:bB=av
goto B
C:bC=int32(1)<<(uint(U-V)%32)
goto D
F:H=0
ag=bE
goto b
H:bP= *_i32(a,uint32(bN+bO<<2))
if uint32(bP)<uint32(bB){H=F
ag=ae
goto b
}
*_i32(a,uint32(T+F<<2))=bP
bQ=1
af=F+bQ
G=ae-bQ
goto I
J:bT=0
goto K
o:if uint32(l2-1)<=uint32(k){l=k
aN=I
goto p
}
dz=int32(*_u16(a,uint32(I)))
dA=int32(*_u16(a,uint32(k)))
if dz!=dA{l=k
aN=I
goto p
}
b6=2
l=k+b6
aN=I+b6
p:if uint32(l)<uint32(l2){goto aH
}
b7=l
aI:n=b7-l1
goto g
M:k=l1
I=aL
goto o
N:ah=0
aJ:b2=ah+(aK+(c+bW))
aM=ah+(l1+bW)
if uint32(bY)<=uint32(aM){k=aM
I=b2
goto o
}
b3=ah+4
b4= *_i32(a,uint32(b2))
b5= *_i32(a,uint32(aM))
if b4==b5{ah=b3
goto aJ
}
n=int32(uint32(base.I32_ctz(b5^b4))>>3)+b3
goto g
aH:dB=int32(*_u8(a,uint32(aN)))
dC=int32(*_u8(a,uint32(l)))
b7=l+base.B2i32(dB==dC)
goto aI
O:aX=aj
cC=0
goto ab
P:aQ=aP
goto Q
S:S=K
goto a
aK:g=int32(uint32(base.I32_ctz(cf^cg))>>3)
goto j
T:al=cd
goto U
V:cf= *_i32(a,uint32(L))
cg= *_i32(a,uint32(e))
if cf!=cg{goto aK
}
db=8
o=0
aL:ch=o+(l1+db)
if uint32(ce)<=uint32(ch){goto aM
}
ci=o+4
cj= *_i32(a,uint32(o+(aT+db)))
ck= *_i32(a,uint32(ch))
if cj==ck{o=ci
goto aL
}
g=int32(uint32(base.I32_ctz(ck^cj))>>3)+ci
goto j
aM:cl=4
N=L+o+cl
p=e+o+cl
goto W
X:dJ=int32(*_u8(a,uint32(aU)))
dK=int32(*_u8(a,uint32(q)))
cn=q+base.B2i32(dJ==dK)
goto Y
Z:am=e+g
co=l2-3
if uint32(co)<=uint32(am){goto aN
}
cp= *_i32(a,uint32(d))
cq= *_i32(a,uint32(am))
if cp!=cq{goto aO
}
cr=4
cs=e+g
r=0
aP:ct=cs+cr+r
if uint32(co)<=uint32(ct){goto aQ
}
cu=r+4
cv= *_i32(a,uint32(r+(d+cr)))
cw= *_i32(a,uint32(ct))
if cv==cw{r=cu
goto aP
}
aW=int32(uint32(base.I32_ctz(cv^cw))>>3)+cu
q:cA=aW+g
goto aa
aO:aW=int32(uint32(base.I32_ctz(cp^cq))>>3)
goto q
c:if uint32(t)<uint32(l2){goto aR
}
cz=t
aS:aW=cz-am
goto q
r:if uint32(l2-1)<=uint32(s){aV=O
t=s
goto c
}
dL=int32(*_u16(a,uint32(O)))
dM=int32(*_u16(a,uint32(s)))
if dL!=dM{aV=O
t=s
goto c
}
cy=2
aV=O+cy
t=s+cy
goto c
aN:O=d
s=am
goto r
aQ:cx=4
O=d+r+cx
s=cs+r+cx
goto r
aR:dN=int32(*_u8(a,uint32(aV)))
dO=int32(*_u8(a,uint32(t)))
cz=t+base.B2i32(dN==dO)
goto aS
ac:u=cD
goto ad
ae:cG=0
aT:cH=cG+4
if u&252!=cH{cG=cH
goto aT
}
if cF==0{goto ah
}
goto af
aU:h=int32(uint32(base.I32_ctz(cO^cP))>>3)
goto m
aj:aq=cM
goto ak
al:cO= *_i32(a,uint32(P))
cP= *_i32(a,uint32(f))
if cO!=cP{goto aU
}
dc=8
v=0
aV:cQ=v+(l1+dc)
if uint32(cN)<=uint32(cQ){goto aW
}
cR=v+4
cS= *_i32(a,uint32(v+(aZ+dc)))
cT= *_i32(a,uint32(cQ))
if cS==cT{v=cR
goto aV
}
h=int32(uint32(base.I32_ctz(cT^cS))>>3)+cR
goto m
aW:cU=4
Q=P+v+cU
w=f+v+cU
goto am
an:dT=int32(*_u8(a,uint32(a0)))
dU=int32(*_u8(a,uint32(x)))
cW=x+base.B2i32(dT==dU)
goto ao
ap:ar=f+h
cX=l2-3
if uint32(cX)<=uint32(ar){goto aX
}
cY= *_i32(a,uint32(d))
cZ= *_i32(a,uint32(ar))
if cY!=cZ{goto aY
}
c0=4
c1=f+h
y=0
aZ:c2=c1+c0+y
if uint32(cX)<=uint32(c2){goto a0
}
c3=y+4
c4= *_i32(a,uint32(y+(d+c0)))
c5= *_i32(a,uint32(c2))
if c4==c5{y=c3
goto aZ
}
a2=int32(uint32(base.I32_ctz(c4^c5))>>3)+c3
s:c9=a2+h
goto aq
aY:a2=int32(uint32(base.I32_ctz(cY^cZ))>>3)
goto s
d:if uint32(A)<uint32(l2){goto a1
}
c8=A
a2:a2=c8-ar
goto s
t:if uint32(l2-1)<=uint32(z){a1=R
A=z
goto d
}
dV=int32(*_u16(a,uint32(R)))
dW=int32(*_u16(a,uint32(z)))
if dV!=dW{a1=R
A=z
goto d
}
c7=2
a1=R+c7
A=z+c7
goto d
aX:R=d
z=ar
goto t
a0:c6=4
R=d+y+c6
z=c1+y+c6
goto t
a1:dX=int32(*_u8(a,uint32(a1)))
dY=int32(*_u8(a,uint32(A)))
c8=A+base.B2i32(dX==dY)
goto a2
}
func Fn14892(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var dh,T,c,b,di,a4,av,a5,dj,U,V,B,dk,a6,a7,aw int32
var W,X,dl,Y,C,Z,a8,a9,ba,bb,bc,ax,bd,dm,be,bf int32
var ay,bg,bh,dn,do,az,aA,i,bi,bj,bk,bl,bm,bn,aB,dp int32
var aa,bo,bp,bq,ab,aC,aD,dq,dr,D,br,bs,bt,bu,aE,bv int32
var ds,bw,bx,aF,by,bz,bA,dt,E,bB,bC,bD,d,bE,du,bF int32
var bG,ac,aG,aH,bH,dv,bI,ad,bJ,bK,dw,bL,bM,bN,F,ae int32
var bO,bP,bQ,af,G,H,ag,bR,bS,bT,aI,bU,bV,bW,bX,bY int32
var j,aJ,aK,aL,bZ,dx,dy,b0,b1,ah,b2,aM,b3,b4,b5,k int32
var I,dz,dA,b6,l,aN,dB,dC,b7,n,ai,b8,aj,J,aO,b9 int32
var dD,ca,cb,dE,ak,e,aP,aQ,K,aR,cc,aS,aT,dF,dG,L int32
var cd,al,ce,cf,cg,o,ch,ci,cj,ck,cl,N,p,dH,dI,cm int32
var aU,q,dJ,dK,cn,g,am,co,cp,cq,cr,cs,r,ct,cu,cv int32
var cw,cx,O,s,dL,dM,cy,aV,t,dN,dO,cz,aW,cA,an,ao int32
var cB,aX,cC,cD,cE,u,cF,cG,cH,cI,cJ,f,dP,aY,cK,ap int32
var cL,aZ,dQ,P,cM,aq,cN,cO,cP,v,cQ,cR,cS,cT,cU,Q int32
var w,dR,dS,cV,a0,x,dT,dU,cW,h,ar,cX,cY,cZ,c0,c1 int32
var y,c2,c3,c4,c5,c6,R,z,dV,dW,c7,a1,A,dX,dY,c8 int32
var a2,c9,as,at,da,S,db,dc int32
var dZ,dd,de,d0,d1,d2,d3,d4,d5,d6,d7,d8,d9,ea,df,a3 int64
var au,dg int64
dh=m.G0
T=dh-256
m.G0=T
c= *_i32(a,uint32(l0)+4)
b=l1-c
di= *_i32(a,uint32(l0)+184)
a4=int32(1)<<(uint(di)%32)
av= *_i32(a,uint32(l0)+16)
if uint32(a4)<uint32(b-av){goto u
}
a5=av
v:dj= *_i32(a,uint32(l0)+24)
U= *_i32(a,uint32(l0)+196)
V=6
dZ= *_i64(a,uint32(l1))
dd=dZ* -3523014627193847808
B= *_i32(a,uint32(l0)+180)
dk= *_i32(a,uint32(B)+192)
a6= *_i32(a,uint32(l0)+12)
if uint32(V)<=uint32(U){goto w
}
a7=U
x:de= *_i64(a,uint32(l0)+80)
aw= *_i32(a,uint32(l0)+36)
W= *_i32(a,uint32(l0)+40)
X= *_i32(a,uint32(l0)+92)
dl= *_i32(a,uint32(l0)+220)
if dl==0{goto y
}
*_i32(a,uint32(l0)+28)=b
E=base.I32_wrap_i64(int64(uint64(dd^de)>>(uint(base.I64_extend_i32_u(56-aw))%64)))
z:if dj!=0{goto A
}
bB=a5
B:if uint32(V)<uint32(U){goto C
}
bC=0
D:bD=2
d=c+a6
bE=int32(1)<<(uint(a7)%32)
du= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(l0)+88)=du+E
bF=E&255*16843009
bG=int32(uint32(E)>>(uint(bD)%32))&1073741760
ac=W+bG
aG=int32(*_u8(a,uint32(ac)))
aH=72
df=0
E:bH=aH+ac
dv= *_i32(a,uint32(bH-12))
bI=dv^bF
ad= -2139062144
bJ=16843009
bK=2113665
dw= *_i32(a,uint32(bH-16))
bL=dw^bF
a3=base.I64_extend_i32_u(int32(uint32((bI|ad-bJ|bI)&ad*bK)>>24)&240)|df<<8|base.I64_extend_i32_u(int32(uint32((bL|ad-bJ|bL)&ad*bK)>>28))
bM=aH-8
if 11<bM{aH=bM
df=a3
goto E
}
bN=X+bG<<2
if a3== -1{goto F
}
F=0
au=base.I64_rotr(a3^-1,base.I64_extend_i32_u(aG))
ae=bE
G:bO=(base.I32_wrap_i64(base.I64_ctz(au))+aG)&63
if bO!=0{goto H
}
af=F
G=ae
I:dg=(au-1)&au
if dg==0{H=af
ag=G
goto b
}
if G!=0{F=af
au=dg
ae=G
goto G
}
H=af
ag=G
b:bR=63
bS=(aG-1)&bR
if bS!=0{goto J
}
bT=bR
K:aI=bT+bS
*_u8(a,uint32(ac))=uint8(aI)
*_u8(a,uint32(aI+ac))=uint8(E)
bU= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=bU+1
*_i32(a,uint32(bN+aI<<2))=bU
bV=3
if H==0{aj=bV
goto e
}
bW=4
bX=3
bY=l2-bX
j=bV
aJ=0
L:aK= *_i32(a,uint32(T+aJ<<2))
aL=c+aK
bZ=3
dx= *_i32(a,uint32(aL+j-bZ))
dy= *_i32(a,uint32(l1+j-bZ))
if dx!=dy{ai=j
goto f
}
if uint32(bY)<=uint32(l1){goto M
}
b0= *_i32(a,uint32(aL))
b1= *_i32(a,uint32(l1))
if b0==b1{goto N
}
n=int32(uint32(base.I32_ctz(b0^b1))>>3)
g:if uint32(n)<=uint32(j){ai=j
goto f
}
*_i32(a,uint32(l3))=b+bX-aK
if l1+n==l2{aj=n
goto e
}
ai=n
f:b8=aJ+1
if b8!=H{j=ai
aJ=b8
goto L
}
aj=ai
e:J= *_i32(a,uint32(B))
aO= *_i32(a,uint32(B)+4)
b9=J-(a6+aO)
dD= *_i32(a,uint32(B)+92)
ca=dD+base.I32_wrap_i64(int64(uint64(dd)>>(uint(base.I64_extend_i32_u(66-dk))%64)))<<(uint(bD)%32)<<2
cb= *_i32(a,uint32(ca)+12)
dE= *_i32(a,uint32(B)+100)
ak=ag+bC
if ak==0{goto O
}
e=l1+4
aP=3
if uint32(aP)<=uint32(ak){goto P
}
aQ=ak
Q:K=aj
aR=ca
cc=aQ
R:aS= *_i32(a,uint32(aR))
if aS==0{goto S
}
aT=aS+aO
dF= *_i32(a,uint32(aT))
dG= *_i32(a,uint32(l1))
if dF!=dG{ao=K
goto h
}
L=aT+4
cd=e+(J-L)
if uint32(cd)<uint32(l2){goto T
}
al=l2
U:ce=al-3
if uint32(e)<uint32(ce){goto V
}
N=L
p=e
W:if uint32(al-1)<=uint32(p){aU=N
q=p
goto i
}
dH=int32(*_u16(a,uint32(N)))
dI=int32(*_u16(a,uint32(p)))
if dH!=dI{aU=N
q=p
goto i
}
cm=2
aU=N+cm
q=p+cm
i:if uint32(q)<uint32(al){goto X
}
cn=q
Y:g=cn-e
j:if J==g+L{goto Z
}
cA=g
aa:an=cA+4
if uint32(an)<=uint32(K){ao=K
goto h
}
*_i32(a,uint32(l3))=b+b9+aP-aS
if an+l1==l2{S=an
goto a
}
ao=an
h:cB=cc-1
if cB!=0{K=ao
aR=aR+4
cc=cB
goto R
}
aX=ao
cC=aQ
ab:cD=ak-cC
cE=cb&255
if uint32(cD)<uint32(cE){goto ac
}
u=cE
ad:if u==0{S=aX
goto a
}
cF=u&3
if 4<=uint32(u){goto ae
}
af:cI=cF
ag:cJ=cI-1
if cJ!=0{cI=cJ
goto ag
}
ah:f=l1+4
dP= *_i32(a,uint32(l1))
aY=dE+int32(uint32(cb)>>8)<<2
cK=u
ap=aX
ai:cL= *_i32(a,uint32(aY))
aZ=aO+cL
dQ= *_i32(a,uint32(aZ))
if dQ!=dP{at=ap
goto k
}
P=aZ+4
cM=f+(J-P)
if uint32(cM)<uint32(l2){goto aj
}
aq=l2
ak:cN=aq-3
if uint32(f)<uint32(cN){goto al
}
Q=P
w=f
am:if uint32(aq-1)<=uint32(w){a0=Q
x=w
goto l
}
dR=int32(*_u16(a,uint32(Q)))
dS=int32(*_u16(a,uint32(w)))
if dR!=dS{a0=Q
x=w
goto l
}
cV=2
a0=Q+cV
x=w+cV
l:if uint32(x)<uint32(aq){goto an
}
cW=x
ao:h=cW-f
m:if J==h+P{goto ap
}
c9=h
aq:as=c9+4
if uint32(as)<=uint32(ap){at=ap
goto k
}
*_i32(a,uint32(l3))=b+b9+3-cL
if l1+as==l2{S=as
goto a
}
at=as
k:da=cK-1
if da!=0{aY=aY+4
cK=da
ap=at
goto ai
}
S=at
a:m.G0=T+256
return S
u:a5=b-a4
goto v
w:a7=V
goto x
y:Y=l0+44
C= *_i32(a,uint32(l0)+28)
if uint32(b-C)<385{goto ar
}
if uint32(C)<=4294967199{goto as
}
az=X
aA=W
at:i=b-32
bi=8
bj=1
bk=l1+bj
bl=i+c
bm=bk-bl+bj
if uint32(bi)<=uint32(bm){goto au
}
bn=bm
av:if uint32(bl)<=uint32(bk){goto aw
}
aB=0
ax:if uint32(i+aB)<=uint32(i){ab=i
aC=az
aD=aA
goto n
}
dp= *_i32(a,uint32(l0)+36)
d3= *_i64(a,uint32(l0)+80)
aa=i
bo=aB
ay:d4= *_i64(a,uint32(aa+c))
d5=int64(uint64(d4*-3523014627193847808^d3)>>(uint(base.I64_extend_i32_u(56-dp))%64))
*_u32(a,uint32(Y+aa&7<<2))=uint32(d5)
bp=1
bq=bo-bp
if bq!=0{aa=aa+bp
bo=bq
goto ay
}
ab=i
aC=az
aD=aA
n:if uint32(ab)<uint32(b){goto az
}
aA: *_i32(a,uint32(l0)+28)=b
bA=Y+b&7<<2
dt= *_i32(a,uint32(bA))
d9= *_i64(a,uint32(b+c)+8)
ea=int64(uint64(d9*-3523014627193847808^de)>>(uint(base.I64_extend_i32_u(56-aw))%64))
*_u32(a,uint32(bA))=uint32(ea)
E=dt
goto z
ar:ab=C
aC=X
aD=W
goto n
as:Z=0
aB:a8=C+Z
a9=2
ba=Y+a8&7<<(uint(a9)%32)
bb= *_i32(a,uint32(ba))
d0= *_i64(a,uint32(l0)+80)
d1= *_i64(a,uint32(Z+(C+c+8)))
d2=int64(uint64(d0^d1*-3523014627193847808)>>(uint(base.I64_extend_i32_u(56-aw))%64))
*_u32(a,uint32(ba))=uint32(d2)
bc=int32(uint32(bb)>>(uint(a9)%32))&1073741760
ax=W+bc
bd=63
dm=int32(*_u8(a,uint32(ax)))
be=(dm-1)&bd
if be!=0{goto aC
}
bf=bd
aD:ay=bf+be
*_u8(a,uint32(ax))=uint8(ay)
*_u8(a,uint32(ax+ay))=uint8(bb)
bg=2
*_i32(a,uint32(X+bc<<(uint(bg)%32)+ay<<(uint(bg)%32)))=a8
bh=Z+1
if bh!=96{Z=bh
goto aB
}
dn= *_i32(a,uint32(l0)+40)
do= *_i32(a,uint32(l0)+92)
az=do
aA=dn
goto at
aC:bf=0
goto aD
au:bn=bi
goto av
aw:aB=bn
goto ax
az:dq= *_i32(a,uint32(l0)+4)
dr= *_i32(a,uint32(l0)+36)
D=ab
aE:br=2
bs=Y+D&7<<(uint(br)%32)
bt= *_i32(a,uint32(bs))
d6= *_i64(a,uint32(l0)+80)
d7= *_i64(a,uint32(D+(dq+8)))
d8=int64(uint64(d6^d7*-3523014627193847808)>>(uint(base.I64_extend_i32_u(56-dr))%64))
*_u32(a,uint32(bs))=uint32(d8)
bu=int32(uint32(bt)>>(uint(br)%32))&1073741760
aE=aD+bu
bv=63
ds=int32(*_u8(a,uint32(aE)))
bw=(ds-1)&bv
if bw!=0{goto aF
}
bx=bv
aG:aF=bx+bw
*_u8(a,uint32(aE))=uint8(aF)
*_u8(a,uint32(aE+aF))=uint8(bt)
by=2
*_i32(a,uint32(aC+bu<<(uint(by)%32)+aF<<(uint(by)%32)))=D
bz=D+1
if uint32(bz)<uint32(b){D=bz
goto aE
}
goto aA
aF:bx=0
goto aG
A:bB=av
goto B
C:bC=int32(1)<<(uint(U-V)%32)
goto D
F:H=0
ag=bE
goto b
H:bP= *_i32(a,uint32(bN+bO<<2))
if uint32(bP)<uint32(bB){H=F
ag=ae
goto b
}
*_i32(a,uint32(T+F<<2))=bP
bQ=1
af=F+bQ
G=ae-bQ
goto I
J:bT=0
goto K
o:if uint32(l2-1)<=uint32(k){l=k
aN=I
goto p
}
dz=int32(*_u16(a,uint32(I)))
dA=int32(*_u16(a,uint32(k)))
if dz!=dA{l=k
aN=I
goto p
}
b6=2
l=k+b6
aN=I+b6
p:if uint32(l)<uint32(l2){goto aH
}
b7=l
aI:n=b7-l1
goto g
M:k=l1
I=aL
goto o
N:ah=0
aJ:b2=ah+(aK+(c+bW))
aM=ah+(l1+bW)
if uint32(bY)<=uint32(aM){k=aM
I=b2
goto o
}
b3=ah+4
b4= *_i32(a,uint32(b2))
b5= *_i32(a,uint32(aM))
if b4==b5{ah=b3
goto aJ
}
n=int32(uint32(base.I32_ctz(b5^b4))>>3)+b3
goto g
aH:dB=int32(*_u8(a,uint32(aN)))
dC=int32(*_u8(a,uint32(l)))
b7=l+base.B2i32(dB==dC)
goto aI
O:aX=aj
cC=0
goto ab
P:aQ=aP
goto Q
S:S=K
goto a
aK:g=int32(uint32(base.I32_ctz(cf^cg))>>3)
goto j
T:al=cd
goto U
V:cf= *_i32(a,uint32(L))
cg= *_i32(a,uint32(e))
if cf!=cg{goto aK
}
db=8
o=0
aL:ch=o+(l1+db)
if uint32(ce)<=uint32(ch){goto aM
}
ci=o+4
cj= *_i32(a,uint32(o+(aT+db)))
ck= *_i32(a,uint32(ch))
if cj==ck{o=ci
goto aL
}
g=int32(uint32(base.I32_ctz(ck^cj))>>3)+ci
goto j
aM:cl=4
N=L+o+cl
p=e+o+cl
goto W
X:dJ=int32(*_u8(a,uint32(aU)))
dK=int32(*_u8(a,uint32(q)))
cn=q+base.B2i32(dJ==dK)
goto Y
Z:am=e+g
co=l2-3
if uint32(co)<=uint32(am){goto aN
}
cp= *_i32(a,uint32(d))
cq= *_i32(a,uint32(am))
if cp!=cq{goto aO
}
cr=4
cs=e+g
r=0
aP:ct=cs+cr+r
if uint32(co)<=uint32(ct){goto aQ
}
cu=r+4
cv= *_i32(a,uint32(r+(d+cr)))
cw= *_i32(a,uint32(ct))
if cv==cw{r=cu
goto aP
}
aW=int32(uint32(base.I32_ctz(cv^cw))>>3)+cu
q:cA=aW+g
goto aa
aO:aW=int32(uint32(base.I32_ctz(cp^cq))>>3)
goto q
c:if uint32(t)<uint32(l2){goto aR
}
cz=t
aS:aW=cz-am
goto q
r:if uint32(l2-1)<=uint32(s){aV=O
t=s
goto c
}
dL=int32(*_u16(a,uint32(O)))
dM=int32(*_u16(a,uint32(s)))
if dL!=dM{aV=O
t=s
goto c
}
cy=2
aV=O+cy
t=s+cy
goto c
aN:O=d
s=am
goto r
aQ:cx=4
O=d+r+cx
s=cs+r+cx
goto r
aR:dN=int32(*_u8(a,uint32(aV)))
dO=int32(*_u8(a,uint32(t)))
cz=t+base.B2i32(dN==dO)
goto aS
ac:u=cD
goto ad
ae:cG=0
aT:cH=cG+4
if u&252!=cH{cG=cH
goto aT
}
if cF==0{goto ah
}
goto af
aU:h=int32(uint32(base.I32_ctz(cO^cP))>>3)
goto m
aj:aq=cM
goto ak
al:cO= *_i32(a,uint32(P))
cP= *_i32(a,uint32(f))
if cO!=cP{goto aU
}
dc=8
v=0
aV:cQ=v+(l1+dc)
if uint32(cN)<=uint32(cQ){goto aW
}
cR=v+4
cS= *_i32(a,uint32(v+(aZ+dc)))
cT= *_i32(a,uint32(cQ))
if cS==cT{v=cR
goto aV
}
h=int32(uint32(base.I32_ctz(cT^cS))>>3)+cR
goto m
aW:cU=4
Q=P+v+cU
w=f+v+cU
goto am
an:dT=int32(*_u8(a,uint32(a0)))
dU=int32(*_u8(a,uint32(x)))
cW=x+base.B2i32(dT==dU)
goto ao
ap:ar=f+h
cX=l2-3
if uint32(cX)<=uint32(ar){goto aX
}
cY= *_i32(a,uint32(d))
cZ= *_i32(a,uint32(ar))
if cY!=cZ{goto aY
}
c0=4
c1=f+h
y=0
aZ:c2=c1+c0+y
if uint32(cX)<=uint32(c2){goto a0
}
c3=y+4
c4= *_i32(a,uint32(y+(d+c0)))
c5= *_i32(a,uint32(c2))
if c4==c5{y=c3
goto aZ
}
a2=int32(uint32(base.I32_ctz(c4^c5))>>3)+c3
s:c9=a2+h
goto aq
aY:a2=int32(uint32(base.I32_ctz(cY^cZ))>>3)
goto s
d:if uint32(A)<uint32(l2){goto a1
}
c8=A
a2:a2=c8-ar
goto s
t:if uint32(l2-1)<=uint32(z){a1=R
A=z
goto d
}
dV=int32(*_u16(a,uint32(R)))
dW=int32(*_u16(a,uint32(z)))
if dV!=dW{a1=R
A=z
goto d
}
c7=2
a1=R+c7
A=z+c7
goto d
aX:R=d
z=ar
goto t
a0:c6=4
R=d+y+c6
z=c1+y+c6
goto t
a1:dX=int32(*_u8(a,uint32(a1)))
dY=int32(*_u8(a,uint32(A)))
c8=A+base.B2i32(dX==dY)
goto a2
}
func Fn14969(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d4,z,ax,ay,bz,O,bA,bB,x,bC,A,bD,bE,az,p,P int32
var aA,aB,bF,bG,d5,aC,aD,bH,bI,aE,aF,q,d6,bJ,d7,bK int32
var d8,bL,d9,aG,bM,bN,bO,aH,Y,bP,ea,bQ,bR,Z,bS,aa int32
var aI,bT,Q,bU,eb,aJ,bV,bW,aK,ec,bX,bY,ed,aL,aM,ee int32
var bZ,b0,r,aN,aO,b1,aP,B,aQ,ef,b2,b3,b4,eg,b5,aR int32
var b6,b7,ab,b8,y,aS,aT,b9,aU,aV,aW,ac,aX,ad,eh,ca int32
var ei,cb,ej,ae,ek,cc,cd,ce,cf,aY,aZ,el,cg,ch,ci,cj int32
var R,a0,ck,a1,a2,af,S,cl,a3,a4,cm,a5,s,cn,a6,a7 int32
var co,ag,cp,ah,a8,cq,ai,a9,ba,cr,bb,g,bc,cs,ct,cu int32
var cv,cw,cx,h,cy,cz,cA,cB,bd,aj,cC,be,T,em,n,en int32
var b,eo,i,C,cD,bf,ep,cE,cF,t,ak,eq,cG,er,cH,bg int32
var es,cI,cJ,D,al,cK,et,eu,cL,U,cM,am,bh,cN,ev,cO int32
var cP,cQ,cR,cS,cT,cU,u,E,ew,cV,ex,cW,cX,ey,cY,ez int32
var cZ,c0,V,c1,bi,bj,c2,eA,c3,c4,c5,c6,c7,c8,F,G int32
var eB,eC,c9,eD,eE,da,db,dc,dd,bk,bl,de,eF,H,df,dg int32
var dh,bm,j,bn,bo,di,dj,dk,eG,o,c,k,dl,bp,eH,dm int32
var dn,v,an,eI,eJ,do,bq,eK,dp,dq,I,ao,eL,eM,dr,W int32
var ds,ap,br,dt,eN,du,dv,dw,dx,dy,dz,dA,w,J,eO,dB int32
var eP,dC,eQ,dD,eR,dE,dF,X,dG,bs,bt,dH,eS,dI,dJ,dK int32
var dL,dM,dN,K,L,eT,eU,eV,eW,dO,dP,dQ,dR,bu,bv,dS int32
var eX,N,dT,dU,dV,bw,l,bx,by,dW,dX,aq int32
var d,ar,as,at,dY,dZ,d0,e,au,av,aw,d1,d2,d3,f int64
d4=m.G0
z=d4-16
m.G0=z
if uint32(l4)<2124{aq= -1
goto d
}
ax= *_i32(a,uint32(l0))
ay=l3+624
base.MemoryFill(m,ay,int32(0),int32(112))
bz= -44
O=ax&255
if 12<uint32(O){aq=bz
goto d
}
bA=l3+992
bB=Fn14795(m,bA,ay,z+8,z+12,l1,l2,l3+1248)
a=m.M
if uint32(bB)<=4294967176{goto i
}
j:aq=bB
d:m.G0=z+16
return aq
i:x= *_i32(a,uint32(z)+12)
if uint32(O)<uint32(x){aq=bz
goto d
}
bC=l0+4
A=l3+680
bD=l3+676
bE=52
az=x+1
p=x
P=0
aA=l3+bE
aB=bE
k:bF=52
bG=1
d5= *_i32(a,uint32(ay+p<<2))
if d5==0{p=p-bG
P=P-bG
aA=aA+bF
aB=aB+bF
goto k
}
aC=0
aD=p+1
if uint32(aD)<2{Z=aC
goto e
}
bH=3
bI=p&bH
if uint32(bH)<=uint32(x+P-1){goto l
}
bN=aC
bO=1
m:aH=bN
Y=bO<<2+l3+680
bP=bI
n: *_i32(a,uint32(Y))=aH
ea= *_i32(a,uint32(Y-56))
bQ=ea+aH
bR=bP-1
if bR!=0{aH=bQ
Y=Y+4
bP=bR
goto n
}
Z=bQ
e:if ax&255==12{goto o
}
bS=O
p: *_i32(a,uint32(A))=Z
*_i32(a,uint32(A+aD<<2))=Z
aa= *_i32(a,uint32(z)+8)
if aa==0{goto f
}
aI=l3+736
bT=0
if aa!=1{goto q
}
aM=bT
r:ee=int32(*_u8(a,uint32(aM+bA)))
bZ=A+ee<<2
b0= *_i32(a,uint32(bZ))
*_u8(a,uint32(aI+b0))=uint8(aM)
*_i32(a,uint32(bZ))=b0+1
f:if uint32(x)<12{goto s
}
r=O
t:aN=0
*_i32(a,uint32(A))=aN
if uint32(aD)<2{goto g
}
aO=1
b1=x+P-aO
if b1!=0{goto u
}
b6=aN
b7=aO
v: *_i32(a,uint32(l3+b7<<2))=b6
w:ab=az-p
if uint32(ab)<uint32(r-ab+1){goto x
}
y:if p<=0{goto g
}
R=l3+736
a0=1
ck=x<<(uint(a0)%32)
a1=ck
a2=x*52
af=ck-r+a0
S=a0
z:cl=2
a3=S<<(uint(cl)%32)
a4= *_i32(a,uint32(bD+a3))
cm=S+1
a5= *_i32(a,uint32(bD+cm<<(uint(cl)%32)))
s=az-S
cn=r-s
if uint32(ab)<=uint32(cn){goto A
}
eG= *_i32(a,uint32(l3+a3))
o=bC+eG<<2
c=R+a4
k=R+a5
dl=(r-s)&31
switch dl{case 0:goto B
case 1:goto C
case 2:goto D
case 3:goto E
default:}
if c==k{goto a
}
dP=int32(4)<<(uint(dl)%32)
dQ=dP-32
dR=(int32(uint32(dQ)>>5)+1)&3
bu=o
bv=c
dS=o
F:eX=int32(*_u8(a,uint32(bv)))
f=base.I64_extend_i32_u(eX|(16777216+s<<16))*4294967297
if dR!=0{goto G
}
bw=dS
H:if base.B2i32(uint32(dQ)<96)==0{goto I
}
by=bw
J:dW=bv+1
if dW!=k{bu=by
bv=dW
dS=by
goto F
}
a:dX=1
if p!=S{a1=a1-dX
a2=a2-52
af=af-dX
S=cm
goto z
}
g: *_i32(a,uint32(l0))=r<<16|ax&-16777216|O|256
goto j
l:aE=0
aF=aC
q=l3
K: *_i32(a,uint32(q+684))=aF
d6= *_i32(a,uint32(q+628))
bJ=d6+aF
*_i32(a,uint32(q+688))=bJ
d7= *_i32(a,uint32(q+632))
bK=d7+bJ
*_i32(a,uint32(q+692))=bK
d8= *_i32(a,uint32(q+636))
bL=d8+bK
*_i32(a,uint32(q+696))=bL
d9= *_i32(a,uint32(q+640))
aG=d9+bL
bM=aE+4
if p&-4!=bM{aE=bM
aF=aG
q=q+16
goto K
}
if bI==0{Z=aG
goto e
}
bN=aG
bO=aE+5
goto m
o:bS=11
goto p
q:Q=bT
L:bU=l3+Q
eb=int32(*_u8(a,uint32(bU+992)))
aJ=2
bV=A+eb<<(uint(aJ)%32)
bW= *_i32(a,uint32(bV))
*_u8(a,uint32(aI+bW))=uint8(Q)
aK=1
*_i32(a,uint32(bV))=bW+aK
ec=int32(*_u8(a,uint32(bU+993)))
bX=A+ec<<(uint(aJ)%32)
bY= *_i32(a,uint32(bX))
ed=Q+aK
*_u8(a,uint32(aI+bY))=uint8(ed)
*_i32(a,uint32(bX))=bY+aK
aL=Q+aJ
if aa&-2!=aL{Q=aL
goto L
}
if aa&1==0{goto f
}
aM=aL
goto r
s:r=bS
goto t
u:aP=aN
B=l3+628
aQ=aO
M: *_i32(a,uint32(B-624))=aP
ef= *_i32(a,uint32(B))
b2=aQ+(r-x)
b3=1
b4=int32(int64(ef<<(uint(b2-b3)%32))+int64(aP))
*_i32(a,uint32(B-620))=b4
eg= *_i32(a,uint32(B+4))
b5=int32(int64(eg<<(uint(b2)%32))+int64(b4))
aR=aQ+2
if 0-p&-2+aR!=b3{aP=b5
B=B+8
aQ=aR
goto M
}
if p&1==0{goto w
}
b6=b5
b7=aR
goto v
x:b8=p&3
y=ab
aS=aA
aT=aB
N:if 3<=uint32(b1){goto O
}
cd=1
P:ce=cd<<2
cf=b8
aY=l3+ce
aZ=ce+aS
Q:el= *_i32(a,uint32(aY))
*_i32(a,uint32(aZ))=int32(uint32(el)>>(uint(y)%32))
cg=4
ch=cf-1
if ch!=0{cf=ch
aY=aY+cg
aZ=aZ+cg
goto Q
}
R:ci=52
cj=y+1
if r+P!=cj{y=cj
aS=aS+ci
aT=aT+ci
goto N
}
goto y
O:b9=0
aU=b9
aV=aT
aW=b9
S:ac=l3+aV
aX=4
ad=aU+l3
eh= *_i32(a,uint32(ad+aX))
*_i32(a,uint32(ac+aX))=int32(uint32(eh)>>(uint(y)%32))
ca=8
ei= *_i32(a,uint32(ad+ca))
*_i32(a,uint32(ac+ca))=int32(uint32(ei)>>(uint(y)%32))
cb=12
ej= *_i32(a,uint32(ad+cb))
*_i32(a,uint32(ac+cb))=int32(uint32(ej)>>(uint(y)%32))
ae=16
ek= *_i32(a,uint32(ad+ae))
*_i32(a,uint32(ac+ae))=int32(uint32(ek)>>(uint(y)%32))
cc=aW+aX
if p&-4!=cc{aU=aU+ae
aV=aV+ae
aW=cc
goto S
}
if b8==0{goto R
}
cd=aW+5
goto P
A:if a4==a5{goto a
}
a6=1
if af<=a6{goto T
}
a7=af
U:co=1
ag=s+(az-r)
if ag<=co{goto V
}
cp=ag
W:ah=2
a8=int32(1)<<(uint(cn)%32)
cq= *_i32(a,uint32(l3+a3))
ai=l0+cq<<(uint(ah)%32)
a9=a4
ba=cq
X:cr=2
bb=bC+ba<<(uint(cr)%32)
g=int32(*_u8(a,uint32(R+a9)))
if ag<cr{goto c
}
d=base.I64_extend_i32_u(g|(s<<16+16777216))*4294967297
switch a8-ah{case 0:goto h
default:case 2:goto Y
}
bc= *_i32(a,uint32(l3+s*52+cp<<(uint(ah)%32)))
if bc<=0{goto c
}
cs=1
ct=3
cu=int32(uint32(bc-cs)>>(uint(ct)%32))+cs
cv=cu&ct
cw=0
if 25<=uint32(bc){goto Z
}
cB=cw
aa:bd=cw
ab:aj=bd+(ai+cB<<2)
*_i64(a,uint32(aj+28))=d
*_i64(a,uint32(aj+20))=d
*_i64(a,uint32(aj+12))=d
*_i64(a,uint32(aj+4))=d
cC=bd+32
if cv<<5!=cC{bd=cC
goto ab
}
c:if ag<=p{goto ac
}
ad:dk=a9+1
if dk!=a5{ai=ai+a8<<(uint(ah)%32)
a9=dk
ba=int32(int64(ba)+int64(a8))
goto X
}
goto a
T:a7=a6
goto U
V:cp=co
goto W
h: *_i64(a,uint32(bb))=d
goto c
Y: *_i64(a,uint32(bb)+8)=d
goto h
Z:cx=cu&1073741820
h=ai
cy=cx
ae: *_i64(a,uint32(h+124))=d
*_i64(a,uint32(h+116))=d
*_i64(a,uint32(h+108))=d
*_i64(a,uint32(h+100))=d
*_i64(a,uint32(h+92))=d
*_i64(a,uint32(h+84))=d
*_i64(a,uint32(h+76))=d
*_i64(a,uint32(h+68))=d
*_i64(a,uint32(h+60))=d
*_i64(a,uint32(h+52))=d
*_i64(a,uint32(h+44))=d
*_i64(a,uint32(h+36))=d
*_i64(a,uint32(h+28))=d
*_i64(a,uint32(h+20))=d
*_i64(a,uint32(h+12))=d
cz=4
*_i64(a,uint32(h+cz))=d
cA=cy-cz
if cA!=0{h=h+128
cy=cA
goto ae
}
if cv==0{goto c
}
cB=cx<<3
goto aa
ac:be=a6-a7
T=l3+a7<<2
af:em= *_i32(a,uint32(T+a2))
n=bb+em<<2
en= *_i32(a,uint32(T+676))
b=R+en
eo= *_i32(a,uint32(T+680))
i=R+eo
C=be+a1
cD=(r-C)&31
switch cD{case 0:goto ag
case 1:goto ah
case 2:goto ai
case 3:goto aj
default:}
if b==i{goto b
}
db=int32(4)<<(uint(cD)%32)
dc=db-32
dd=(int32(uint32(dc)>>5)+1)&3
bk=n
bl=b
de=n
ak:eF=int32(*_u8(a,uint32(bl)))
e=base.I64_extend_i32_u(eF<<8|g|(33554432+C<<16))*4294967297
if dd!=0{goto al
}
bm=de
am:if base.B2i32(uint32(dc)<96)==0{goto an
}
bo=bm
ao:di=bl+1
if di!=i{bk=bo
bl=di
de=bo
goto ak
}
b:dj=be-1
if p+dj!=0{be=dj
T=T+4
goto af
}
goto ad
ag:if b==i{goto b
}
V=33554432+C<<16
c1=(i-b)&3
if c1==0{goto ap
}
bi=n
bj=b
c2=c1
aq:eA=int32(*_u8(a,uint32(bj)))
*_i32(a,uint32(bi))=eA<<8|g|V
c3=1
c4=bj+c3
c5=bi+4
c6=c2-c3
if c6!=0{bi=c5
bj=c4
c2=c6
goto aq
}
c7=c5
c8=c4
ar:if 4294967292<uint32(b-i){goto b
}
F=c7
G=c8
as:eB=int32(*_u8(a,uint32(G)))
*_i32(a,uint32(F))=eB<<8|g|V
eC=int32(*_u8(a,uint32(G+1)))
*_i32(a,uint32(F+4))=eC<<8|g|V
c9=8
eD=int32(*_u8(a,uint32(G+2)))
*_i32(a,uint32(F+c9))=eD<<(uint(c9)%32)|g|V
eE=int32(*_u8(a,uint32(G+3)))
*_i32(a,uint32(F+12))=eE<<8|g|V
da=G+4
if da!=i{F=F+16
G=da
goto as
}
goto b
ah:if b==i{goto b
}
U=33554432+C<<16
cM=(i-b)&3
if cM==0{goto at
}
am=n
bh=b
cN=cM
au:ev=int32(*_u8(a,uint32(bh)))
cO=ev<<8|g|U
*_i32(a,uint32(am+4))=cO
*_i32(a,uint32(am))=cO
cP=1
cQ=bh+cP
cR=am+8
cS=cN-cP
if cS!=0{am=cR
bh=cQ
cN=cS
goto au
}
cT=cR
cU=cQ
av:if 4294967292<uint32(b-i){goto b
}
u=cT
E=cU
aw:ew=int32(*_u8(a,uint32(E)))
cV=ew<<8|g|U
*_i32(a,uint32(u+4))=cV
*_i32(a,uint32(u))=cV
ex=int32(*_u8(a,uint32(E+1)))
cW=ex<<8|g|U
*_i32(a,uint32(u+12))=cW
cX=8
*_i32(a,uint32(u+cX))=cW
ey=int32(*_u8(a,uint32(E+2)))
cY=ey<<(uint(cX)%32)|g|U
*_i32(a,uint32(u+20))=cY
*_i32(a,uint32(u+16))=cY
ez=int32(*_u8(a,uint32(E+3)))
cZ=ez<<8|g|U
*_i32(a,uint32(u+28))=cZ
*_i32(a,uint32(u+24))=cZ
c0=E+4
if c0!=i{u=u+32
E=c0
goto aw
}
goto b
ai:if b==i{goto b
}
bg=33554432+C<<16
if(i-b)&1!=0{goto ax
}
cI=n
cJ=b
ay:if i-1==b{goto b
}
D=cI
al=cJ
az:cK=8
et=int32(*_u8(a,uint32(al)))
dZ=base.I64_extend_i32_u(et<<(uint(cK)%32)|g|bg)*4294967297
*_i64(a,uint32(D+cK))=dZ
*_i64(a,uint32(D))=dZ
eu=int32(*_u8(a,uint32(al+1)))
d0=base.I64_extend_i32_u(eu<<8|g|bg)*4294967297
*_i64(a,uint32(D+24))=d0
*_i64(a,uint32(D+16))=d0
cL=al+2
if cL!=i{D=D+32
al=cL
goto az
}
goto b
aj:if b==i{goto b
}
bf=33554432+C<<16
if(i-b)&1!=0{goto aA
}
cE=n
cF=b
aB:if i-1==b{goto b
}
t=cE
ak=cF
aC:eq=int32(*_u8(a,uint32(ak)))
as=base.I64_extend_i32_u(eq<<8|g|bf)*4294967297
*_i64(a,uint32(t+24))=as
*_i64(a,uint32(t+16))=as
cG=8
*_i64(a,uint32(t+cG))=as
*_i64(a,uint32(t))=as
er=int32(*_u8(a,uint32(ak+1)))
at=base.I64_extend_i32_u(er<<(uint(cG)%32)|g|bf)*4294967297
*_i64(a,uint32(t+56))=at
*_i64(a,uint32(t+48))=at
*_i64(a,uint32(t+40))=at
*_i64(a,uint32(t+32))=at
cH=ak+2
if cH!=i{t=t- -64
ak=cH
goto aC
}
goto b
aA:ep=int32(*_u8(a,uint32(b)))
ar=base.I64_extend_i32_u(ep<<8|g|bf)*4294967297
*_i64(a,uint32(n)+24)=ar
*_i64(a,uint32(n)+16)=ar
*_i64(a,uint32(n)+8)=ar
*_i64(a,uint32(n))=ar
cE=n+32
cF=b+1
goto aB
ax:es=int32(*_u8(a,uint32(b)))
dY=base.I64_extend_i32_u(es<<8|g|bg)*4294967297
*_i64(a,uint32(n)+8)=dY
*_i64(a,uint32(n))=dY
cI=n+16
cJ=b+1
goto ay
at:cT=n
cU=b
goto av
ap:c7=n
c8=b
goto ar
al:H=bk
df=dd
aD: *_i64(a,uint32(H))=e
*_i64(a,uint32(H+24))=e
*_i64(a,uint32(H+16))=e
*_i64(a,uint32(H+8))=e
dg=H+32
dh=df-1
if dh!=0{H=dg
df=dh
goto aD
}
bm=dg
goto am
an:j=bm
aE: *_i64(a,uint32(j))=e
*_i64(a,uint32(j+120))=e
*_i64(a,uint32(j+112))=e
*_i64(a,uint32(j+104))=e
*_i64(a,uint32(j+96))=e
*_i64(a,uint32(j+88))=e
*_i64(a,uint32(j+80))=e
*_i64(a,uint32(j+72))=e
*_i64(a,uint32(j- -64))=e
*_i64(a,uint32(j+56))=e
*_i64(a,uint32(j+48))=e
*_i64(a,uint32(j+40))=e
*_i64(a,uint32(j+32))=e
*_i64(a,uint32(j+24))=e
*_i64(a,uint32(j+16))=e
*_i64(a,uint32(j+8))=e
bn=j+128
if bn!=int32(int64(bk)+int64(db)){j=bn
goto aE
}
bo=bn
goto ao
B:if c==k{goto a
}
X=16777216+s<<16
dG=(k-c)&3
if dG==0{goto aF
}
bs=o
bt=c
dH=dG
aG:eS=int32(*_u8(a,uint32(bt)))
*_i32(a,uint32(bs))=eS|X
dI=1
dJ=bt+dI
dK=bs+4
dL=dH-dI
if dL!=0{bs=dK
bt=dJ
dH=dL
goto aG
}
dM=dK
dN=dJ
aH:if 4294967292<uint32(c-k){goto a
}
K=dM
L=dN
aI:eT=int32(*_u8(a,uint32(L)))
*_i32(a,uint32(K))=eT|X
eU=int32(*_u8(a,uint32(L+1)))
*_i32(a,uint32(K+4))=eU|X
eV=int32(*_u8(a,uint32(L+2)))
*_i32(a,uint32(K+8))=eV|X
eW=int32(*_u8(a,uint32(L+3)))
*_i32(a,uint32(K+12))=eW|X
dO=L+4
if dO!=k{K=K+16
L=dO
goto aI
}
goto a
C:if c==k{goto a
}
W=16777216+s<<16
ds=(k-c)&3
if ds==0{goto aJ
}
ap=o
br=c
dt=ds
aK:eN=int32(*_u8(a,uint32(br)))
du=eN|W
*_i32(a,uint32(ap+4))=du
*_i32(a,uint32(ap))=du
dv=1
dw=br+dv
dx=ap+8
dy=dt-dv
if dy!=0{ap=dx
br=dw
dt=dy
goto aK
}
dz=dx
dA=dw
aL:if 4294967292<uint32(c-k){goto a
}
w=dz
J=dA
aM:eO=int32(*_u8(a,uint32(J)))
dB=eO|W
*_i32(a,uint32(w+4))=dB
*_i32(a,uint32(w))=dB
eP=int32(*_u8(a,uint32(J+1)))
dC=eP|W
*_i32(a,uint32(w+12))=dC
*_i32(a,uint32(w+8))=dC
eQ=int32(*_u8(a,uint32(J+2)))
dD=eQ|W
*_i32(a,uint32(w+20))=dD
*_i32(a,uint32(w+16))=dD
eR=int32(*_u8(a,uint32(J+3)))
dE=eR|W
*_i32(a,uint32(w+28))=dE
*_i32(a,uint32(w+24))=dE
dF=J+4
if dF!=k{w=w+32
J=dF
goto aM
}
goto a
D:if c==k{goto a
}
bq=16777216+s<<16
if(k-c)&1!=0{goto aN
}
dp=o
dq=c
aO:if k-1==c{goto a
}
I=dp
ao=dq
aP:eL=int32(*_u8(a,uint32(ao)))
d2=base.I64_extend_i32_u(eL|bq)*4294967297
*_i64(a,uint32(I+8))=d2
*_i64(a,uint32(I))=d2
eM=int32(*_u8(a,uint32(ao+1)))
d3=base.I64_extend_i32_u(eM|bq)*4294967297
*_i64(a,uint32(I+24))=d3
*_i64(a,uint32(I+16))=d3
dr=ao+2
if dr!=k{I=I+32
ao=dr
goto aP
}
goto a
E:if c==k{goto a
}
bp=16777216+s<<16
if(k-c)&1!=0{goto aQ
}
dm=o
dn=c
aR:if k-1==c{goto a
}
v=dm
an=dn
aS:eI=int32(*_u8(a,uint32(an)))
av=base.I64_extend_i32_u(eI|bp)*4294967297
*_i64(a,uint32(v+24))=av
*_i64(a,uint32(v+16))=av
*_i64(a,uint32(v+8))=av
*_i64(a,uint32(v))=av
eJ=int32(*_u8(a,uint32(an+1)))
aw=base.I64_extend_i32_u(eJ|bp)*4294967297
*_i64(a,uint32(v+56))=aw
*_i64(a,uint32(v+48))=aw
*_i64(a,uint32(v+40))=aw
*_i64(a,uint32(v+32))=aw
do=an+2
if do!=k{v=v- -64
an=do
goto aS
}
goto a
aQ:eH=int32(*_u8(a,uint32(c)))
au=base.I64_extend_i32_u(eH|bp)*4294967297
*_i64(a,uint32(o)+24)=au
*_i64(a,uint32(o)+16)=au
*_i64(a,uint32(o)+8)=au
*_i64(a,uint32(o))=au
dm=o+32
dn=c+1
goto aR
aN:eK=int32(*_u8(a,uint32(c)))
d1=base.I64_extend_i32_u(eK|bq)*4294967297
*_i64(a,uint32(o)+8)=d1
*_i64(a,uint32(o))=d1
dp=o+16
dq=c+1
goto aO
aJ:dz=o
dA=c
goto aL
aF:dM=o
dN=c
goto aH
G:N=bu
dT=dR
aT: *_i64(a,uint32(N))=f
*_i64(a,uint32(N+24))=f
*_i64(a,uint32(N+16))=f
*_i64(a,uint32(N+8))=f
dU=N+32
dV=dT-1
if dV!=0{N=dU
dT=dV
goto aT
}
bw=dU
goto H
I:l=bw
aU: *_i64(a,uint32(l))=f
*_i64(a,uint32(l+120))=f
*_i64(a,uint32(l+112))=f
*_i64(a,uint32(l+104))=f
*_i64(a,uint32(l+96))=f
*_i64(a,uint32(l+88))=f
*_i64(a,uint32(l+80))=f
*_i64(a,uint32(l+72))=f
*_i64(a,uint32(l- -64))=f
*_i64(a,uint32(l+56))=f
*_i64(a,uint32(l+48))=f
*_i64(a,uint32(l+40))=f
*_i64(a,uint32(l+32))=f
*_i64(a,uint32(l+24))=f
*_i64(a,uint32(l+16))=f
*_i64(a,uint32(l+8))=f
bx=l+128
if bx!=int32(int64(bu)+int64(dP)){l=bx
goto aU
}
by=bx
goto J
}
func Fn15643(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var ay,cp,b,i,cq,ba,cr,cs,bb,ct,cu,az,aA,bc,bd,cv int32
var v,H,be,I,bf,bg,Q,cw,aB,R,S,f,T,h,g,aC int32
var ac,d,ad,cx,cy,aD,bh,cz,bi,c,j,A,ae,J,e,w int32
var cA,U,bj,cB,bk,bl,cC,bm,bn,bo,bp,bq,br,bs,K,L int32
var cD,bt,bu,bv,bw,aE,bx,cE,by,aF,aG,bz,bA,cF,cG,aH int32
var cH,cI,cJ,cK,cL,cM,cN,cO,bB,cP,bC,bD,bE,bF,k,l int32
var s,n,o,p,q,bG,cQ,aI,aJ,aK,aL,aM,aN,bH,bI,bJ int32
var bK,bL,bM,bN,bO,af,ag,ah,ai,aj,ak,al,am,an,bP,aO int32
var B,x,r,C,t,y,u,D,z,E,cR,cS,aP,N,F,cT int32
var bQ,bR,bS,G,V,cU,bT,bU,bV,bW,bX,bY,bZ,ao,W,ap int32
var b0,aQ,aq,ar,cV,cW,cX,cY,b1,b2,b3,aR,aS,b4,cZ,b5 int32
var b6,as,aT,b7,b8,X,Y,aU,Z,c0,b9,ca,c1,cb,c2,aa int32
var aV,cc,c3,at,cd,c4,aW,au,c5,ce,c6,c7,O,aX,c8,c9 int32
var av,da,aY,cf,cg,ch,ci,db,dc,cj,aZ,a0,a1,a2,a3,ck int32
var dd,P,ab,a4,aw,a5,de,ax,df,dg,cl,cm,dh,a6,a7,a8 int32
var a9,cn,co int32
_,_=cx,cT
ay=0
cp=m.G0
b=cp-32
m.G0=b
i= *_i32(a,uint32(l0)+36)
cq= *_i32(a,uint32(i)+52)
ba= *_i32(a,uint32(l0)+244)
if ba!=0{goto u
}
cs= *(*int32)(unsafe.Add(a,_consts[71]))
bb=m.T0[cs].(func(*base.Module,int32)int32)(m,501)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
if bb!=0{az=bb
aA=500
goto i
}
Fn15273(m,l0)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
cn=ay
co=b
v:m.G0=co+32
return cn
i:bc= *_i32(a,uint32(i)+32)
bd= *_i32(a,uint32(i)+28)
cv= *_i32(a,uint32(l0)+212)
if 1<cv{goto w
}
v=ay
H=az
be=bc
I=aA
bf=bd
bg=cq&64
x:Q=0
*_i32(a,uint32(b)+24)=Q
*_i32(a,uint32(b)+20)=Q
cw= *_i32(a,uint32(i)+20)
aB= *_i32(a,uint32(i)+16)
R=aB
S=cw-aB
f=Q
T=Q
h=9844351
g=Q
aC=be
ac=aB
d=bf
ad=bg
y:if ad!=0{goto z
}
if 64<uint32(S){goto A
}
*_i32(a,uint32(i)+16)=R
cx=Fn15280(m,l0)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
aD= *_i32(a,uint32(i)+16)
bh=ac-R+aD
*_i32(a,uint32(i)+16)=bh
cz= *_i32(a,uint32(i)+20)
bi=cz-aD
c=aD
j=bi
A=bh
ae=base.B2i32(S==bi)
j:J=1
if j==0{bP=aC
goto k
}
e=aC+1
w=int32(*_u8(a,uint32(c)))
if 63<uint32(w){goto d
}
cA= *_i32(a,uint32(l1+int32(uint32(w)>>3)&28))
if int32(uint32(cA)>>(uint(w)%32))&1==0{goto d
}
if l2==0{bP=e
goto k
}
U=0
if j==1{goto B
}
cB=int32(*_u8(a,uint32(c)+1))
if cB!=45{goto d
}
if uint32(j)<3{goto C
}
bk=int32(*_u8(a,uint32(c)+2))
if bk!=33{goto D
}
bl=3
if j==bl{B=U
x=c
r=f
C=h
t=g
y=bl
u=e
D=J
z=d
E=1
goto c
}
cC=int32(*_u8(a,uint32(c)+3))
if cC!=62{goto d
}
B=U
x=c
r=f
C=h
t=g
y=4
u=e
D=J
z=d
E=1
c:if t<=0{goto E
}
*_i32(a,uint32(b)+20)=t
if r&-32==128{goto F
}
aP=65533
if r<=0{F=aP
goto g
}
if 1114111<uint32(r){F=aP
goto g
}
if r&2147481600==55296{F=aP
goto g
}
N=r
G:if N<128{goto H
}
if uint32(N)<2048{goto I
}
F=N
g:cT=base.B2i32(uint32(F)<65536)
if uint32(F)<65536{goto J
}
bQ=240
K:if uint32(F)<65536{goto L
}
bR=18
M:bS=bQ
G=F
V=bR
N:cU=int32(uint32(G)>>(uint(V)%32))|bS
*_u8(a,uint32(b)+28)=uint8(cU)
bT=2
bU=V-bT
bV=base.I32_div_u_s(bU&255,int32(6))
bW=bV+bT
bX=1
bY=bV+bX
bZ=bY&3
if 18<=uint32(bU){goto O
}
b2=bX
b3=V
P:aR=b+28+b2
aS=b3-6
b4=bZ
Q:cZ=int32(uint32(G)>>(uint(aS)%32))&63|128
*_u8(a,uint32(aR))=uint8(cZ)
b5=1
b6=b4-b5
if b6!=0{aR=aR+b5
aS=aS-6
b4=b6
goto Q
}
as=bW
l: *_i32(a,uint32(b)+24)=as
aT=x-t
b7=b+28
b8=t
X=as
R:Y=aT-A
aU=Y+X
if uint32(l4-v)<uint32(aU){goto S
}
if uint32(aU)<=uint32(I-v){goto T
}
b9=1
ca=(aU+v)<<(uint(b9)%32)
c1= *(*int32)(unsafe.Add(a,_consts[72]))
cb=m.T0[c1].(func(*base.Module,int32,int32)int32)(m,H,ca|b9)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
if cb==0{cl=H
cm=I
goto m
}
aa=cb
aV=ca
U:cc= *_i32(a,uint32(i)+16)
if aT!=A{goto V
}
at=v
cd=cc
W: *_i32(a,uint32(i)+16)=cd+b8
if 0<X{goto X
}
aW=at
Y:au= *_i32(a,uint32(l0)+36)
c5=int32(*_u8(a,uint32(au)+52))
if c5&64!=0{goto e
}
ce= *_i32(a,uint32(au)+16)
c6= *_i32(a,uint32(au)+12)
if ce-c6<501{goto e
}
c7= *_i32(a,uint32(au)+20)
if 499<c7-ce{goto e
}
O= *_i32(a,uint32(l0)+36)
aX= *_i32(a,uint32(O))
if aX==0{goto e
}
c8= *_i32(a,uint32(O)+16)
c9= *_i32(a,uint32(O)+12)
av=c8-c9
if uint32(av)<81{goto e
}
da= *_i32(a,uint32(aX)+16)
aY=Fn15074(m,da,av-80)
a=m.M
if aY!=0{goto Z
}
ci=av
aa:db= *_i32(a,uint32(aX)+16)
Fn15086(m,db,O,ci)
a=m.M
e:if D==0{goto ab
}
if E!=0{goto ac
}
cj=u
ad:P=aW
ab=aa
a4=cj
aw=aV
a5=z
n: *_i32(a,uint32(i)+32)=a4
*_i32(a,uint32(i)+28)=a5
de= *(*int32)(unsafe.Add(a,_consts[71]))
ax=m.T0[de].(func(*base.Module,int32)int32)(m,P+1)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
if ax==0{cl=ab
cm=aw
goto m
}
if P!=0{goto ae
}
af:dg=0
*_u8(a,uint32(ax+P))=uint8(dg)
a6=ax
a7=b
a8=ab
a9=aw
o: *_i32(a,uint32(l0)+240)=a9
*_i32(a,uint32(l0)+244)=a8
cn=a6
co=a7
goto v
u:cr= *_i32(a,uint32(l0)+240)
az=ba
aA=cr
goto i
a:return 0
m:Fn15273(m,l0)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
a6=0
a7=b
a8=cl
a9=cm
goto o
w:P=ay
ab=az
a4=bc
aw=aA
a5=bd
goto n
ag:P=aZ
ab=a0
a4=a1
aw=a2
a5=a3
goto n
p:dd= *_i32(a,uint32(l0)+212)
if dd<2{v=aZ
H=a0
be=a1
I=a2
bf=a3
bg=ck
goto x
}
goto ag
k:aO=0
B=aO
x=c
r=f
C=h
t=g
y=aO
u=bP
D=J
z=d
E=aO
goto c
f:B=af
x=ag
r=ah
C=ai
t=aj
y=ak
u=al
D=am
z=an
E=0
goto c
q:af=bH
ag=bI
ah=bJ
ai=bK
aj=bL
ak=bO
al=bM
am=0
an=bN
goto f
ah:bH=0
bI=aI
bJ=aJ
bK=aK
bL=aL
bM=aM
bN=aN
bO= -1
goto q
z:c=R
j=S
A=ac
ae=ad
goto j
A:c=R
j=S
A=ac
ae=ad
goto j
d:if T!=0{goto ai
}
switch w{case 0:goto aj
default:case 10:goto ak
case 13:goto al
case 38:goto am
}
if 0<=base.I32_extend8_s(w){goto an
}
cG=int32(*_u8(a,uint32(i)+52))
if cG&1==0{goto ao
}
bB=Fn15650(m,l0,c,j)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
if 0<bB{k=bB
l=f
s=0
n=h
o=g
p=e
q=d
goto b
}
aj: *_i32(a,uint32(b)+24)=3
bC=1
*_i32(a,uint32(b)+20)=bC
af=bC
ag=c
ah=f
ai=8388691
aj=g
ak= -1
al=e
am=0
an=d
goto f
B:bj=1
B=U
x=c
r=f
C=h
t=g
y=bj
u=e
D=J
z=d
E=bj
goto c
C:B=U
x=c
r=f
C=h
t=g
y=2
u=e
D=J
z=d
E=1
goto c
D:if bk!=62{goto d
}
B=U
x=c
r=f
C=h
t=g
y=3
u=e
D=J
z=d
E=1
goto c
h:goto ah
b:bG=k+c
cQ= *_i32(a,uint32(l0)+212)
if cQ<2{R=bG
S=j-k
f=l
T=s
h=n
g=o
aC=p
ac=A
d=q
ad=ae
goto y
}
aI=bG
aJ=l
aK=n
aL=o
aM=p
aN=q
goto h
ai:bm=w-48
if 9<uint32(bm&255){goto ap
}
bo=bm
aq:bp=bo+f*T
if 1114112<=bp{goto ar
}
bq=bp
as:br=1
k=br
l=bq
s=T
n=h
o=g+br
p=e
q=d
goto b
r:bs=base.B2i32(w==59)
aI=c+bs
aJ=f
aK=h
aL=g+bs
aM=e
aN=d
goto h
ap:if T!=16{goto r
}
bn=w|32
if 5<uint32(bn-97){goto r
}
bo=bn-87
goto aq
ar:bq=1114112
goto as
s:k=bE
l=f
s=0
n=bF
o=g
p=e
q=d
goto b
at:bD=0
*_i32(a,uint32(b)+20)=bD
bE=K
bF=bD
goto s
al:aG=1
*_i32(a,uint32(b)+20)=aG
bz= -1
bA=0
cF=int32(*_u8(a,uint32(c)+1))
if cF==10{af=aG
ag=c
ah=f
ai=h
aj=g
ak=bz
al=e
am=bA
an=d
goto f
}
*_i32(a,uint32(b)+24)=1
af=aG
ag=c
ah=f
ai=9843598
aj=g
ak=bz
al=e
am=bA
an=d
goto f
ak:aF=1
k=aF
l=f
s=0
n=h
o=g
p=aF
q=d+aF
goto b
am:K=1
L=0
if l3==L{k=K
l=f
s=L
n=h
o=g
p=e
q=d
goto b
}
if j==1{goto t
}
cD=int32(*_u8(a,uint32(c)+1))
if cD!=35{goto t
}
if uint32(j)<3{k=K
l=f
s=L
n=h
o=g
p=e
q=d
goto b
}
bt=int32(*_u8(a,uint32(c)+2))
if bt&223==88{goto au
}
if 9<uint32((bt-48)&255){k=K
l=f
s=L
n=h
o=g
p=e
q=d
goto b
}
bw=2
k=bw
l=0
s=10
n=h
o=bw
p=e
q=d
goto b
t:aE=1
bx=Fn15651(m,c+aE,j-aE,aE,b+20,b+24)
a=m.M
if bx==0{goto at
}
cE= *_i32(a,uint32(b)+20)
by=cE+1
*_i32(a,uint32(b)+20)=by
bH=by
bI=c
bJ=f
bK=bx
bL=g
bM=e
bN=d
bO= -1
goto q
au:if j==3{k=K
l=f
s=L
n=h
o=g
p=e
q=d
goto b
}
bu=int32(*_u8(a,uint32(c)+3))
if 10<=uint32((bu-48)&255){goto av
}
aw:bv=3
k=bv
l=0
s=16
n=h
o=bv
p=e
q=d
goto b
av:if 5<uint32((bu|32-97)&255){k=K
l=f
s=L
n=h
o=g
p=e
q=d
goto b
}
goto aw
an:bE=1
bF=h
goto s
ao:if uint32(A)<uint32(c){aI=c
aJ=f
aK=h
aL=g
aM=e
aN=d
goto h
}
aH=Fn15652(m,l0)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
if aH==0{goto ax
}
Fn15289(m,l0,aH)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
cK= *(*int32)(unsafe.Add(a,_consts[73]))
m.T0[cK].(func(*base.Module,int32))(m,aH)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
ay:cM= *_i32(a,uint32(i)+52)
*_i32(a,uint32(i)+52)=cM|1
cN= *_i32(a,uint32(l0)+36)
cO= *_i32(a,uint32(cN)+52)
aZ=v
a0=H
a1=e
a2=I
a3=d
ck=cO&64
goto p
ax:Fn15286(m,l0,31)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
goto ay
E:cR= *_i32(a,uint32(b)+24)
aT=x
b7=C
b8=B
X=cR
goto R
I:bS=192
G=N
V=6
goto N
H: *_u8(a,uint32(b)+28)=uint8(N)
as=1
goto l
F:cS=int32(*_i16(a,uint32(r<<1)+uint32(_consts[74])))
N=cS
goto G
J:bQ=224
goto K
L:bR=12
goto M
O:ao=0
W=V
az:ap=b+28+ao
b0=4
aQ=W-24
aq=63
ar=128
cV=int32(uint32(G)>>(uint(aQ)%32))&aq|ar
*_u8(a,uint32(ap+b0))=uint8(cV)
cW=int32(uint32(G)>>(uint(W-18)%32))&aq|ar
*_u8(a,uint32(ap+3))=uint8(cW)
cX=int32(uint32(G)>>(uint(W-12)%32))&aq|ar
*_u8(a,uint32(ap+2))=uint8(cX)
cY=int32(uint32(G)>>(uint(W-6)%32))&aq|ar
*_u8(a,uint32(ap+1))=uint8(cY)
b1=ao+b0
if bY&124!=b1{ao=b1
W=aQ
goto az
}
if bZ==0{as=bW
goto l
}
b2=ao+5
b3=aQ
goto P
S: *_i64(a,uint32(b))=0
Z=0
Fn15275(m,l0,5,114,2,Z,Z,Z,Z,9755816,b)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
a6=Z
a7=b
a8=H
a9=I
goto o
T:aa=H
aV=I
goto U
V: *_i32(a,uint32(i)+16)=Y+cc
if Y!=0{goto aA
}
aB:c3= *_i32(a,uint32(i)+16)
at=Y+v
cd=c3
goto W
aA:base.MemoryCopy(m,aa+v,A,Y)
goto aB
X:if X!=0{goto aC
}
aD:c4= *_i32(a,uint32(b)+24)
aW=c4+at
goto Y
aC:base.MemoryCopy(m,aa+at,b7,X)
goto aD
Z:cf= *_i32(a,uint32(O)+36)
cg=cf+aY
if uint32(cg)<uint32(cf){goto aE
}
ch=cg
aF: *_i32(a,uint32(O)+36)=ch
ci=av-aY
goto aa
aE:ch= -1
goto aF
ab:aZ=aW
a0=aa
a1=u
a2=aV
a3=z
ck=ae
goto p
ac:dc= *_i32(a,uint32(i)+16)
*_i32(a,uint32(i)+16)=dc+y
cj=y+u
goto ad
ae:base.MemoryCopy(m,ax,ab,P)
goto af
}
func Fn15748(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,y,z,d,j,A,B,C,k,D,l,n,b,E,F,e int32
var G,H,I,g,o,J,K,L,N,O,h,P,p,q,Q,R int32
var S,r,T,U,V,s,W,t,u,c,X,Y,f,Z,aa,ab int32
var i,v,ac,ad,ae,af,ag,w,ah,ai int32
x=m.G0
y=m.G4
if x-y<65536{goto g
}
z=m.G0
d=z-32
m.G0=d
*_i32(a,uint32(l0)+32)=0
j= *_i32(a,uint32(l0)+28)
A=Fn15780(m,l0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A!=0{goto h
}
if l1==0{goto i
}
p=l1
j:q= -1
Fn15753(m,l0,j,0,p,q,q)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
b:m.G0=d+32
return
g:base.Wasm_trap_unreachable()
for{}
k: *_i32(a,uint32(l0)+32)=0
R= *_i32(a,uint32(l0)+12)
if R!=0{goto b
}
S= *_i32(a,uint32(l0)+28)
r=S
l: *_i32(a,uint32(l0)+32)=0
T=Fn15780(m,l0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T==0{goto b
}
V= *_i32(a,uint32(l0)+32)
if V!=0{goto c
}
s=1450
*_i32(a,uint32(l0)+12)=s
W= *_i32(a,uint32(l0)+4)
t= *_i32(a,uint32(l0))
u=9039546
*_i32(a,uint32(d))=u
c=0
X=Fn15158(m,c,c,c,c,c,14,s,3,c,u,t,c,W-t,9740734,d)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if 0<=X{goto c
}
*_i32(a,uint32(l0)+12)=2
f=0
Fn15147(m,f,f,f,14,f)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
c:Fn15781(m,l0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *_i32(a,uint32(l0)+4)
i=int32(*_u8(a,uint32(ab)))
if i==0{goto d
}
if i==124{goto d
}
if i!=41{v=0
goto m
}
d:v=l1
m:ac= *_i32(a,uint32(l0)+32)
ad=Fn15770(m,l0,r,v,ac)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad<0{goto n
}
w=0
*_i32(a,uint32(l0)+32)=w
ah= *_i32(a,uint32(l0)+28)
ai= *_i32(a,uint32(l0)+12)
if ai==w{r=ah
goto l
}
goto b
a:return
h:C= *_i32(a,uint32(l0)+32)
if C!=0{goto e
}
k=1450
*_i32(a,uint32(l0)+12)=k
D= *_i32(a,uint32(l0)+4)
l= *_i32(a,uint32(l0))
n=9039546
*_i32(a,uint32(d)+16)=n
b=0
E=Fn15158(m,b,b,b,b,b,14,k,3,b,n,l,b,D-l,9740734,d+16)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if 0<=E{goto e
}
*_i32(a,uint32(l0)+12)=2
e=0
Fn15147(m,e,e,e,14,e)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
e:Fn15781(m,l0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(l0)+4)
g=int32(*_u8(a,uint32(I)))
if g==0{goto f
}
if g==124{goto f
}
if g!=41{o=0
goto o
}
f:o=l1
o:J= *_i32(a,uint32(l0)+32)
K=Fn15770(m,l0,j,o,J)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if 0<=K{goto k
}
N= *_i32(a,uint32(l0)+32)
Fn15757(m,N)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(l0)+32)=0
goto b
i:h=Fn15747(m,l0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if h==0{goto b
}
*_i32(a,uint32(l0)+28)=h
p=h
goto j
n:af= *_i32(a,uint32(l0)+32)
Fn15757(m,af)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(l0)+32)=0
goto b
}
func Fn15780(m*base.Module,l0 int32)int32{a:=m.M
var aH,b,g,i,u,y,z,aI,aJ,aK,Z,aL,L,aM,aa,aN int32
var aO,ab,aP,ac,aQ,N,j,ad,aR,ae,af,p,aS,aT,A,aU int32
var ag,O,ah,aV,e,aW,B,aX,ai,aj,h,k,v,C,D,aY int32
var aZ,a0,ak,a1,P,a2,al,a3,a4,am,a5,an,a6,Q,w,ao int32
var a7,ap,aq,q,a8,a9,E,ba,bb,bc,bd,ar,be,as,at,au int32
var av,r,bf,bg,F,bh,bi,R,bj,aw,bk,ax,S,bl,ay,bm int32
var T,bn,bo,az,bp,U,V,bq,W,br,bs,X,bt,aA,G,bu int32
var bv,aB,aC,aD,s,bw,bx,H,by,bz,c,bA,I,bB,bC,x int32
var bD,f,bE,J,bF,bG,Y,bH,aE,aF,aG,t,bI,bJ,K,bK int32
var bL,d int32
var l,n,o int64
aH=m.G0
b=aH-80
m.G0=b
*_i32(a,uint32(b)+76)=4
g= *_i32(a,uint32(l0)+4)
i=b+76
if g==0{goto k
}
if i==0{goto k
}
u=int32(*_i8(a,uint32(g)))
y=u&255
z= *_i32(a,uint32(i))
if 0<=u{goto r
}
if z<2{goto b
}
aI=int32(*_i8(a,uint32(g)+1))
if-65<aI{goto b
}
if uint32(u)<=4294967263{goto s
}
if z==2{goto b
}
aK=int32(*_i8(a,uint32(g)+2))
if-65<aK{goto b
}
if uint32(u)<=4294967279{goto t
}
if uint32(z)<4{goto b
}
aN=int32(*_i8(a,uint32(g)+3))
if-65<aN{goto b
}
*_i32(a,uint32(i))=4
aO=int32(*_u8(a,uint32(g)+1))
ab=y<<18&1835008|aO&63<<12
if uint32(ab-1114112)<4293918720{goto b
}
aP=int32(*_u8(a,uint32(g)+3))
ac=63
aQ=int32(*_u8(a,uint32(g)+2))
j=aP&ac|aQ&ac<<6|ab
f:if j<0{goto u
}
if j&2147483644==40{goto e
}
switch j-46{case 0,17,45,46,47:goto e
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44:goto l
default:}
if j==124{goto e
}
if j!=0{goto l
}
e:ag=0
O= *_i32(a,uint32(l0)+4)
ah=int32(*_u8(a,uint32(O)))
switch ah-40{case 0:goto v
case 1,2,3,4,5:d=ag
goto c
case 6:goto m
default:}
switch ah-91{case 0:goto w
case 1:goto m
default:d=ag
}
c:m.G0=b+80
return d
g:d=1
goto c
m:Fn15783(m,l0)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
goto g
w:x=1
*_i32(a,uint32(l0)+4)=O+x
bD= *(*int32)(unsafe.Add(a,_consts[71]))
f=m.T0[bD].(func(*base.Module,int32)int32)(m,64)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
if f==0{goto x
}
o=0
*_i64(a,uint32(f)+8)=o
*_i64(a,uint32(f))=o
*_i64(a,uint32(f)+56)=o
*_i64(a,uint32(f)+48)=o
*_i64(a,uint32(f)+40)=o
*_i64(a,uint32(f)+32)=o
*_i64(a,uint32(f)+24)=o
*_i64(a,uint32(f)+16)=o
*_i32(a,uint32(f)+8)=2
*_i32(a,uint32(f)+4)=3
*_i32(a,uint32(l0)+32)=f
Fn15782(m,l0)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
Y= *_i32(a,uint32(l0)+4)
bH=int32(*_u8(a,uint32(Y)))
if bH==93{goto y
}
aE=1450
*_i32(a,uint32(l0)+12)=aE
aF= *_i32(a,uint32(l0))
aG=9038643
*_i32(a,uint32(b)+32)=aG
t=0
bI=Fn15158(m,t,t,t,t,t,14,aE,3,t,aG,aF,t,Y-aF,9740734,b+32)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
if 0<=bI{d=x
goto c
}
*_i32(a,uint32(l0)+12)=2
K=0
Fn15147(m,K,K,K,14,K)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
d=x
goto c
v:ar=O+1
*_i32(a,uint32(l0)+4)=ar
be= *_i32(a,uint32(l0)+84)
if 50<=be{goto z
}
bi= *_i32(a,uint32(l0)+28)
R=Fn15747(m,l0)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if R!=0{goto A
}
B:ax= *_i32(a,uint32(l0)+28)
S=Fn15747(m,l0)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
if S!=0{goto C
}
D:T=0
*_i32(a,uint32(l0)+32)=T
bn= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=T
bo= *_i32(a,uint32(l0)+84)
*_i32(a,uint32(l0)+84)=bo+1
az= *_i32(a,uint32(l0)+28)
Fn15748(m,l0,T)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
U= *_i32(a,uint32(l0)+28)
V= *_i32(a,uint32(l0)+4)
bq=int32(*_u8(a,uint32(V)))
if bq==124{goto E
}
G=V
F: *_i32(a,uint32(l0)+24)=U
bu= *_i32(a,uint32(l0)+84)
*_i32(a,uint32(l0)+84)=bu-1
bv=int32(*_u8(a,uint32(G)))
if bv==41{goto G
}
aB=1450
*_i32(a,uint32(l0)+12)=aB
aC= *_i32(a,uint32(l0))
aD=9580778
*_i32(a,uint32(b)+16)=aD
s=0
bw=Fn15158(m,s,s,s,s,s,14,aB,3,s,aD,aC,s,G-aC,9740734,b+16)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
if 0<=bw{goto n
}
*_i32(a,uint32(l0)+12)=2
H=0
Fn15147(m,H,H,H,14,H)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
n:bz= *(*int32)(unsafe.Add(a,_consts[71]))
c=m.T0[bz].(func(*base.Module,int32)int32)(m,64)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
if c==0{goto H
}
n=0
*_i64(a,uint32(c)+8)=n
*_i64(a,uint32(c))=n
*_i64(a,uint32(c)+56)=n
*_i64(a,uint32(c)+48)=n
*_i64(a,uint32(c)+40)=n
*_i64(a,uint32(c)+32)=n
*_i64(a,uint32(c)+24)=n
*_i64(a,uint32(c)+16)=n
*_i32(a,uint32(c)+8)=2
*_i32(a,uint32(c)+4)=4
*_i32(a,uint32(l0)+32)=c
*_i32(a,uint32(c)+40)=ax
*_i32(a,uint32(c)+36)=az
*_i32(a,uint32(l0)+24)=bn
bC= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c)+44)=bC
goto g
l:aV= *(*int32)(unsafe.Add(a,_consts[71]))
e=m.T0[aV].(func(*base.Module,int32)int32)(m,64)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if e==0{goto I
}
l=0
*_i64(a,uint32(e)+8)=l
*_i64(a,uint32(e))=l
*_i64(a,uint32(e)+56)=l
*_i64(a,uint32(e)+48)=l
*_i64(a,uint32(e)+40)=l
*_i64(a,uint32(e)+32)=l
*_i64(a,uint32(e)+24)=l
*_i64(a,uint32(e)+16)=l
ai=2
*_i32(a,uint32(e)+8)=ai
*_i32(a,uint32(e)+4)=ai
*_i32(a,uint32(l0)+32)=e
*_i32(a,uint32(b)+76)=4
aj= -1
h= *_i32(a,uint32(l0)+4)
k=b+76
if h==0{goto o
}
if k==0{goto o
}
v=int32(*_i8(a,uint32(h)))
C=v&255
D= *_i32(a,uint32(k))
if 0<=v{goto J
}
if D<2{goto d
}
aY=int32(*_i8(a,uint32(h)+1))
if-65<aY{goto d
}
if uint32(v)<=4294967263{goto K
}
if D==2{goto d
}
a0=int32(*_i8(a,uint32(h)+2))
if-65<a0{goto d
}
if uint32(v)<=4294967279{goto L
}
if uint32(D)<4{goto d
}
a3=int32(*_i8(a,uint32(h)+3))
if-65<a3{goto d
}
*_i32(a,uint32(k))=4
a4=int32(*_u8(a,uint32(h)+1))
am=C<<18&1835008|a4&63<<12
if uint32(am-1114112)<4293918720{goto d
}
a5=int32(*_u8(a,uint32(h)+3))
an=63
a6=int32(*_u8(a,uint32(h)+2))
w=a5&an|a6&an<<6|am
h:if w<0{goto M
}
bb= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(bb)+32)=w
bc= *_i32(a,uint32(l0)+4)
bd= *_i32(a,uint32(b)+76)
*_i32(a,uint32(l0)+4)=bc+bd
goto g
i:j=N
goto f
p:N= -1
goto i
b: *_i32(a,uint32(i))=0
goto p
k:if i==0{goto p
}
goto b
r:if z<=0{goto b
}
*_i32(a,uint32(i))=1
j=y
goto f
s:if uint32(u)<4294967234{goto b
}
*_i32(a,uint32(i))=2
aJ=int32(*_u8(a,uint32(g)+1))
j=y<<6&1984|aJ&63
goto f
t: *_i32(a,uint32(i))=3
Z=y<<12&61440
aL=int32(*_u8(a,uint32(g)+1))
L=Z|aL&63<<6
if uint32(L)<2048{goto b
}
aM=int32(*_u8(a,uint32(g)+2))
aa=L|aM&63
if uint32(L)<55296{N=aa
goto i
}
if uint32(Z)<57344{goto b
}
N=aa
goto i
u:ad=1450
*_i32(a,uint32(l0)+12)=ad
aR= *_i32(a,uint32(l0)+4)
ae= *_i32(a,uint32(l0))
af=9370856
*_i32(a,uint32(b)+48)=af
p=0
aS=Fn15158(m,p,p,p,p,p,14,ad,3,p,af,ae,p,aR-ae,9740734,b+48)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if 0<=aS{goto e
}
*_i32(a,uint32(l0)+12)=2
A=0
Fn15147(m,A,A,A,14,A)
a=m.M
aU=m.ExcPending
if aU==0{goto e
}
a:return 0
I: *_i32(a,uint32(l0)+12)=2
B=0
Fn15147(m,B,B,B,14,B)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
*_i32(a,uint32(l0)+32)=0
d= -1
goto c
j:w=Q
goto h
q:Q= -1
goto j
d: *_i32(a,uint32(k))=0
goto q
o:if k==0{goto q
}
goto d
J:if D<=0{goto d
}
*_i32(a,uint32(k))=1
w=C
goto h
K:if uint32(v)<4294967234{goto d
}
*_i32(a,uint32(k))=2
aZ=int32(*_u8(a,uint32(h)+1))
w=C<<6&1984|aZ&63
goto h
L: *_i32(a,uint32(k))=3
ak=C<<12&61440
a1=int32(*_u8(a,uint32(h)+1))
P=ak|a1&63<<6
if uint32(P)<2048{goto d
}
a2=int32(*_u8(a,uint32(h)+2))
al=P|a2&63
if uint32(P)<55296{Q=al
goto j
}
if uint32(ak)<57344{goto d
}
Q=al
goto j
M:ao=1450
*_i32(a,uint32(l0)+12)=ao
a7= *_i32(a,uint32(l0)+4)
ap= *_i32(a,uint32(l0))
aq=9370856
*_i32(a,uint32(b)+64)=aq
q=0
a8=Fn15158(m,q,q,q,q,q,14,ao,3,q,aq,ap,q,a7-ap,9740734,b- -64)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if 0<=a8{d=aj
goto c
}
*_i32(a,uint32(l0)+12)=2
E=0
Fn15147(m,E,E,E,14,E)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
d=aj
goto c
z:as=1450
*_i32(a,uint32(l0)+12)=as
at= *_i32(a,uint32(l0))
au=9075213
*_i32(a,uint32(b))=au
av= -1
r=0
bf=Fn15158(m,r,r,r,r,r,14,as,3,r,au,at,r,ar-at,9740734,b)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if 0<=bf{d=av
goto c
}
*_i32(a,uint32(l0)+12)=2
F=0
Fn15147(m,F,F,F,14,F)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
d=av
goto c
A: *_i32(a,uint32(l0)+28)=R
aw= -1
Fn15753(m,l0,bi,0,R,aw,aw)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
goto B
C: *_i32(a,uint32(l0)+28)=S
ay= -1
Fn15753(m,l0,ax,0,S,ay,ay)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
goto D
E:W=V
N:br= *_i32(a,uint32(l0)+12)
if br==0{goto O
}
aA=W
P: *_i32(a,uint32(l0)+28)=U
G=aA
goto F
O: *_i32(a,uint32(l0)+28)=az
*_i32(a,uint32(l0)+24)=0
*_i32(a,uint32(l0)+4)=W+1
Fn15748(m,l0,U)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
X= *_i32(a,uint32(l0)+4)
bt=int32(*_u8(a,uint32(X)))
if bt==124{W=X
goto N
}
aA=X
goto P
G: *_i32(a,uint32(l0)+4)=G+1
goto n
H: *_i32(a,uint32(l0)+12)=2
I=0
Fn15147(m,I,I,I,14,I)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
*_i32(a,uint32(l0)+32)=0
d= -1
goto c
x: *_i32(a,uint32(l0)+12)=2
J=0
Fn15147(m,J,J,J,14,J)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
*_i32(a,uint32(l0)+32)=0
d=x
goto c
y: *_i32(a,uint32(l0)+4)=Y+1
d=x
goto c
}
func Fn16400(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var ai,aG,bC,n,aH,j,t,aI,k,h,u,v,w,I,J,K int32
var L,N,o,g,O,aj,P,aJ,aK,bD,bE,aL,bF,aM,Q,aN int32
var bG,aO,R,aP,bH,bI,bJ,bK,aQ,ak,bL,aR,al,aS,am,bM int32
var bN,aT,aU,S,aV,bO,bP,bQ,bR,aW,an,bS,aX,ao,aY,aZ int32
var bT,bU,a0,a1,i,ap,a2,x,aq,a3,y,ar,a4,z,as,a5 int32
var A,at,a6,a7,p,bV,bW,T,U,q,B,a8,a9,V,C,D int32
var ba,au,av,bb,bc,bd,be,c,b,d,bf,l,bX,bY,bZ,b0 int32
var b1,b2,b3,b4,b5,W,aw,bg,b6,X,ax,bh,b7,Y,ay,bi int32
var bj,b8,Z,az,bk,E,b9,bl,ca,bm,aA,e,f,aa,ab,cb int32
var aB,ac,bn,cc,cd,ce,cf,bo,aC,cg,bp,aD,bq,ad,br,ch int32
var ci,cj,ck,bs,aE,cl,bt,aF,ae,cm,cn,bu,co,cp,cq,af int32
var F,ag,bv,bw,bx,by,G,ah,bz,bA,H,r,s,bB int32
ai=l0
aG=1
y:bC=int32(*_u8(a,uint32(ai)))
n=ai
aH=bC
j=aG
z:t=0
switch aH&255{case 0:bB=j
goto k
default:k=n
h=1
u=t
case 32,44,58,59:goto A
case 33:goto B
case 43:goto C
case 45:goto D
case 64:goto E
}
e:v=0
w=v
I=t
J=v
K=v
L=v
N=v
o=k
F:g=0
G:O=g+o
aj=int32(*_u8(a,uint32(O)))
if uint32((aj&223-65)&255)<26{goto f
}
if uint32((aj-48)&255)<10{goto f
}
P=aj&255
aJ=P-45
if int32(1)<<(uint(aJ)%32)&65539!=0{goto H
}
aK=0
I:if aK!=0{goto f
}
if P==95{goto f
}
if g!=0{goto J
}
Fn17928(m)
a=m.M
bD=m.ExcPending
if bD!=0{goto c
}
Fn17929(m,9129340,991,8635864)
a=m.M
bE=m.ExcPending
if bE!=0{goto c
}
aL=0
Fn17930(m,20,280,aL,aL)
a=m.M
bF=m.ExcPending
if bF!=0{goto c
}
return 0
K:return bB
k:goto K
d:if r&255!=0{n=H
aH=r
j=s
goto z
}
bB=s
goto k
b:bx=g+o
if P==43{goto L
}
by=bx
M:G=by
N:ah=int32(*_u8(a,uint32(G)))
bz=ah-32
if int32(1)<<(uint(bz)%32)&201330689!=0{goto O
}
bA=0
P:if bA!=0{H=G
r=ah
s=j
goto d
}
if ah==0{H=G
r=ah
s=j
goto d
}
G=G+1
goto N
g:F=g+o
Q:ag=int32(*_u8(a,uint32(F)))
bv=ag-32
if int32(1)<<(uint(bv)%32)&201330689!=0{goto R
}
bw=0
S:if bw!=0{H=F
r=ag
s=af
goto d
}
if ag==0{H=F
r=ag
s=af
goto d
}
F=F+1
goto Q
l:af=0
goto g
T:cp=Fn16399(m,l1,l2)
a=m.M
cq=m.ExcPending
if cq!=0{goto c
}
if cp!=0{af=j
goto g
}
goto l
A:ai=n+1
aG=j
goto y
E:aI=1
k=n+aI
h=5
u=aI
goto e
B:k=n+1
h=2
u=t
goto e
C:k=n+1
h=4
u=t
goto e
D:k=n+1
h=3
u=t
goto e
U:aB=1154
switch g-8{case 0:goto V
default:ae=aB
case 2:goto W
}
h:Fn17928(m)
a=m.M
cm=m.ExcPending
if cm!=0{goto c
}
Fn17929(m,9129340,ae,8635864)
a=m.M
cn=m.ExcPending
if cn!=0{goto c
}
bu=0
Fn17930(m,20,280,bu,bu)
a=m.M
co=m.ExcPending
if co!=0{goto c
}
goto l
X:C= *_i32(a,uint32(l2))
D= *_i32(a,uint32(l1))
ba=base.B2i32(h!=3)&base.B2i32(h!=6)
if ba!=0{goto Y
}
au=D
Z:if au==0{goto aa
}
if ba!=0{goto ab
}
av=C
ac:if av==0{goto ad
}
bb=16
if h==3{goto ae
}
bc=12
af:if h==6{goto ag
}
bd=bc
ah:be=V&31
c=D
b=av
d=C
ai:bf= *_i32(a,uint32(b+bd))
l= *_i32(a,uint32(b))
if B==0{goto m
}
bX= *_i32(a,uint32(l)+12)
if B==bX{goto m
}
e=c
f=d
a:if b==au{aa=e
ab=f
goto i
}
if bf!=0{c=e
b=bf
d=f
goto ai
}
aa=e
ab=f
i: *_i32(a,uint32(l1))=aa
*_i32(a,uint32(l2))=ab
cb=int32(*_u8(a,uint32(O)))
H=O
r=cb
s=j
goto d
J:if u!=0{goto U
}
aM= *_i32(a,uint32(l3))
if aM==0{goto b
}
Q=l3
aN=aM
aj:bG= *_i32(a,uint32(aN)+4)
aO=0
if g==aO{goto ak
}
R=aO
al:aP=o+R
bH=int32(*_i8(a,uint32(aP)))
bI=Fn18778(m,bH)
a=m.M
bJ=int32(*_i8(a,uint32(bG+R)))
bK=Fn18778(m,bJ)
a=m.M
aQ=bI-bK
if aQ!=0{al=aQ
goto n
}
ak=0
bL=int32(*_u8(a,uint32(aP)))
if bL==ak{al=ak
goto n
}
aR=R+1
if uint32(aR)<uint32(g){R=aR
goto al
}
al=ak
n:aS=al
am:am= *_i32(a,uint32(Q))
if aS==0{goto an
}
ao:aT= *_i32(a,uint32(am)+8)
if aT==0{goto o
}
aU=0
if g==aU{goto ap
}
S=aU
aq:aV=o+S
bO=int32(*_i8(a,uint32(aV)))
bP=Fn18778(m,bO)
a=m.M
bQ=int32(*_i8(a,uint32(aT+S)))
bR=Fn18778(m,bQ)
a=m.M
aW=bP-bR
if aW!=0{ao=aW
goto p
}
an=0
bS=int32(*_u8(a,uint32(aV)))
if bS==an{ao=an
goto p
}
aX=S+1
if uint32(aX)<uint32(g){S=aX
goto aq
}
ao=an
p:aY=ao
ar:if aY!=0{goto o
}
aZ= *_i32(a,uint32(Q))
bT= *_i32(a,uint32(aZ)+8)
bU=int32(*_u8(a,uint32(bT+g)))
if bU==0{i=aZ
goto q
}
o:a0=Q+4
a1= *_i32(a,uint32(a0))
if a1!=0{Q=a0
aN=a1
goto aj
}
goto b
f:g=g+1
goto G
H:aK=base.B2i32(uint32(aJ)<=16)
goto I
c:return 0
as:ap= *_i32(a,uint32(i)+16)
if ap==0{x=I
goto r
}
if I==0{goto at
}
a2=ap&I
if a2==0{goto b
}
x=a2
r:aq= *_i32(a,uint32(i)+20)
if aq==0{y=K
goto s
}
if K==0{goto au
}
a3=aq&K
if a3==0{goto b
}
y=a3
s:ar= *_i32(a,uint32(i)+24)
if ar==0{z=L
goto t
}
if L==0{goto av
}
a4=ar&L
if a4==0{goto b
}
z=a4
t:as= *_i32(a,uint32(i)+28)
if as==0{A=N
goto u
}
if N==0{goto aw
}
a5=as&N
if a5==0{goto b
}
A=a5
u:at= *_i32(a,uint32(i)+48)
a6=at&31
if a6==0{goto ax
}
if J&31==0{p=a6
goto v
}
a7=(at| -32)&J
if a7&31==0{goto b
}
p=a7
v:bV= *_i32(a,uint32(i))
if bV!=0{goto ay
}
T=0
U= *_i32(a,uint32(i)+32)
if U==T{q=w
B=T
goto j
}
if w==0{goto az
}
if w!=U{goto b
}
q=U
B=T
j:a8=32
if p&a8!=0{goto aA
}
a9=p|a8
aB:if int32(uint32(at&32)>>5)!=0{goto aC
}
V=p
aD:if P==43{w=q
I=x
J=V
K=y
L=z
N=A
o=O+1
goto F
}
goto X
q:goto as
ak:aS=0
goto am
an:bM= *_i32(a,uint32(am)+4)
bN=int32(*_u8(a,uint32(bM+g)))
if bN==0{i=am
goto q
}
goto ao
ap:aY=0
goto ar
at:x=ap
goto r
au:y=aq
goto s
av:z=ar
goto t
aw:A=as
goto u
ax:p=J
goto v
ay:bW= *_i32(a,uint32(i)+12)
q=w
B=bW
goto j
az:q=U
B=T
goto j
aA:a9=p
goto aB
aC:V=a9
goto aD
Y:au=C
goto Z
aa:aa=D
ab=C
goto i
ab:av=D
goto ac
ad:aa=D
ab=C
goto i
ae:bc=bb
goto af
ag:bd=bb
goto ah
m:if x==0{goto aE
}
bY= *_i32(a,uint32(l)+16)
if bY&x==0{e=c
f=d
goto a
}
aE:if y==0{goto aF
}
bZ= *_i32(a,uint32(l)+20)
if bZ&y==0{e=c
f=d
goto a
}
aF:if z==0{goto aG
}
b0= *_i32(a,uint32(l)+24)
if b0&z==0{e=c
f=d
goto a
}
aG:if A==0{goto aH
}
b1= *_i32(a,uint32(l)+28)
if b1&A==0{e=c
f=d
goto a
}
aH:if q==0{goto aI
}
b2= *_i32(a,uint32(l)+32)
if q!=b2{e=c
f=d
goto a
}
aI:if be==0{goto aJ
}
b3= *_i32(a,uint32(l)+48)
if b3&be==0{e=c
f=d
goto a
}
aJ:if uint32(V)<32{goto aK
}
b4=int32(*_u8(a,uint32(l)+48))
if b4&32==0{e=c
f=d
goto a
}
aK:switch h-1{case 0:goto aL
default:case 3:goto aM
}
if h==3{goto aN
}
if h==6{goto aO
}
if h!=2{goto aP
}
E= *_i32(a,uint32(b)+12)
if c!=b{goto aQ
}
bl=E
aR:if b==d{goto aS
}
bm=d
aT: *_i32(a,uint32(b)+4)=0
aA= *_i32(a,uint32(b)+16)
if E!=0{goto aU
}
aV:if aA!=0{goto aW
}
aX: *_i64(a,uint32(b)+12)=0
e=bl
f=bm
goto a
aM:b6= *_i32(a,uint32(b)+4)
if b6==0{goto aY
}
if b==d{goto aZ
}
X= *_i32(a,uint32(b)+12)
ax= *_i32(a,uint32(b)+16)
if ax!=0{goto a0
}
a1:if X!=0{goto a2
}
a3:if c==b{goto a4
}
bh=c
a5: *_i32(a,uint32(d)+12)=b
*_i32(a,uint32(b)+16)=d
*_i32(a,uint32(b)+12)=0
e=bh
f=b
goto a
aL:b5= *_i32(a,uint32(b)+4)
if b5!=0{goto a6
}
if b==d{goto a7
}
W= *_i32(a,uint32(b)+12)
aw= *_i32(a,uint32(b)+16)
if aw!=0{goto a8
}
a9:if W!=0{goto ba
}
bb:if c==b{goto bc
}
bg=c
bd: *_i32(a,uint32(d)+12)=b
*_i32(a,uint32(b)+16)=d
*_i32(a,uint32(b)+12)=0
*_i32(a,uint32(b)+4)=1
e=bg
f=b
goto a
a6:e=c
f=d
goto a
a7: *_i32(a,uint32(b)+4)=1
e=c
f=d
goto a
a8: *_i32(a,uint32(aw)+12)=W
goto a9
ba: *_i32(a,uint32(W)+16)=aw
goto bb
bc:bg=W
goto bd
aY:e=c
f=d
goto a
aZ:e=c
f=d
goto a
a0: *_i32(a,uint32(ax)+12)=X
goto a1
a2: *_i32(a,uint32(X)+16)=ax
goto a3
a4:bh=X
goto a5
aN:b7= *_i32(a,uint32(b)+4)
if b7==0{goto be
}
if c==b{goto bf
}
Y= *_i32(a,uint32(b)+16)
ay= *_i32(a,uint32(b)+12)
if ay!=0{goto bg
}
bh:if Y!=0{goto bi
}
bj:if b==d{goto bk
}
bi=d
bl: *_i32(a,uint32(c)+16)=b
*_i32(a,uint32(b)+12)=c
bj=0
*_i32(a,uint32(b)+16)=bj
*_i32(a,uint32(b)+4)=bj
e=b
f=bi
goto a
be:e=c
f=d
goto a
bf: *_i32(a,uint32(b)+4)=0
e=c
f=d
goto a
bg: *_i32(a,uint32(ay)+16)=Y
goto bh
bi: *_i32(a,uint32(Y)+12)=ay
goto bj
bk:bi=Y
goto bl
aO:b8= *_i32(a,uint32(b)+4)
if b8==0{goto bm
}
if c==b{goto bn
}
Z= *_i32(a,uint32(b)+16)
az= *_i32(a,uint32(b)+12)
if az!=0{goto bo
}
bp:if Z!=0{goto bq
}
br:if b==d{goto bs
}
bk=d
bt: *_i32(a,uint32(c)+16)=b
*_i32(a,uint32(b)+12)=c
*_i32(a,uint32(b)+16)=0
e=b
f=bk
goto a
bm:e=c
f=d
goto a
bn:e=c
f=d
goto a
bo: *_i32(a,uint32(az)+16)=Z
goto bp
bq: *_i32(a,uint32(Z)+12)=az
goto br
bs:bk=Z
goto bt
aP:e=c
f=d
goto a
aQ:b9= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b9)+12)=E
bl=c
goto aR
aS:ca= *_i32(a,uint32(b)+16)
bm=ca
goto aT
aU: *_i32(a,uint32(E)+16)=aA
goto aV
aW: *_i32(a,uint32(aA)+12)=E
goto aX
V:ad=0
bu:br=k+ad
ch=int32(*_i8(a,uint32(br)))
ci=Fn18778(m,ch)
a=m.M
cj=int32(*_i8(a,uint32(ad)+uint32(_consts[75])))
ck=Fn18778(m,cj)
a=m.M
bs=ci-ck
if bs!=0{aF=bs
goto w
}
aE=0
cl=int32(*_u8(a,uint32(br)))
if cl==aE{aF=aE
goto w
}
bt=ad+1
if uint32(bt)<8{ad=bt
goto bu
}
aF=aE
w:if aF==0{goto T
}
ae=aB
goto h
W:ac=0
bv:bn=k+ac
cc=int32(*_i8(a,uint32(bn)))
cd=Fn18778(m,cc)
a=m.M
ce=int32(*_i8(a,uint32(ac)+uint32(_consts[76])))
cf=Fn18778(m,ce)
a=m.M
bo=cd-cf
if bo!=0{aD=bo
goto x
}
aC=0
cg=int32(*_u8(a,uint32(bn)))
if cg==aC{aD=aC
goto x
}
bp=ac+1
if uint32(bp)<9{ac=bp
goto bv
}
aD=aC
x:if aD!=0{ae=aB
goto h
}
bq=int32(*_u8(a,uint32(k)+9))
if uint32((bq-54)&255)<250{ae=1148
goto h
}
*_i32(a,uint32(l4)+80)=bq-48
af=j
goto g
R:bw=base.B2i32(uint32(bv)<=27)
goto S
L:by=bx+1
goto M
O:bA=base.B2i32(uint32(bz)<=27)
goto P
}
func Fn16680(m*base.Module,l0 int32)int32{a:=m.M
var bU,bV,bW,e,bX,bY,bZ,b,C,aJ,b0,aK,b1,b2,b3,b4 int32
var aL,b5,b6,g,b7,b8,aM,D,aN,aO,b9,ca,cb,cc,cd,aP int32
var ce,cf,cg,ch,ao,ci,cj,E,aQ,ap,ck,cl,v,aR,aS,cm int32
var cn,co,cp,cq,cr,aT,aU,aV,i,aW,w,aX,aq,cs,F,aY int32
var aZ,a0,a1,a2,a3,d,ct,c,cu,a4,cv,cw,cx,cy,cz,a5 int32
var cA,a6,cB,cC,cD,cE,cF,cG,cH,G,a7,H,a8,I,a9,ar int32
var ba,x,cI,cJ,cK,cL,cM,bb,cN,cO,cP,as,at,cQ,au,bc int32
var cR,cS,cT,cU,f,cV,cW,cX,cY,cZ,c0,c1,bd,c2,c3,c4 int32
var c5,c6,be,bf,y,J,bg,bh,c7,bi,c8,bj,c9,da,av,aw int32
var ax,bk,db,dc,bl,bm,j,dd,de,df,dg,dh,di,dj,dk,bn int32
var dl,bo,dm,dn,do,dp,bp,dq,bq,dr,ds,dt,du,ay,br,z int32
var K,bs,bt,dv,bu,dw,bv,dx,dy,az,aA,aB,bw,dz,dA,bx int32
var by,bz,bA,dB,aC,dC,dD,dE,dF,bB,aD,dG,bC,dH,dI,dJ int32
var bD,dK,dL,bE,bF,dM,bG,dN,dO,dP,dQ,bH,u,aE,bI,dR int32
var dS,dT,dU,dV,dW,h,dX,dY,dZ,d0,d1,bJ,d2,d3,d4,bK int32
var k int32
var l,L,N,O,P,Q,R,S,aF,n,aG,A,bL,bM,d5,d6 int64
var d7,d8,d9,ea,eb,o,T,U,V,W,X,Y,Z,bN,p,bO int64
var q,aa,ab,ac,ad,ae,af,ag,bP,r,bQ,s,ah,ai,aj,ak int64
var al,am,an,aH,t,aI,B,bR,bS,ec,bT,ed,ee int64
_,_,_=dd,dj,dm
bU=m.G0
bV=m.G4
if bU-bV<65536{goto x
}
bW=m.G0
e=bW-80
m.G0=e
*_i32(a,uint32(l0)+2436)=0
*_i64(a,uint32(l0)+2428)=0
bX= *_i32(a,uint32(l0)+992)
if bX!=0{goto m
}
bY=Fn16701(m,l0)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
if bY!=0{goto m
}
k= -2
d:m.G0=e+80
return k
x:base.Wasm_trap_unreachable()
for{}
m:b=l0+1020
C=l0+2452
aJ=l0+2454
n:b0= *_i32(a,uint32(l0)+2440)
if b0!=241{goto o
}
aK= *_i32(a,uint32(l0)+2448)
if uint32(aK)<13{goto o
}
b1= *_i32(a,uint32(l0)+1028)
v=b1
aR=aK
y:if uint32(v)<=uint32(aR-13){goto p
}
aS=1
cm= *_i32(a,uint32(l0)+2684)
cn= *_i32(a,uint32(cm)+16)
co=m.T0[cn].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l0,v,v,aS,aS,e+4)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
if 0<co{goto z
}
A:cr= *_i32(a,uint32(l0)+2460)
if cr== -1{goto b
}
k= -2
goto d
a:return 0
g: *_i32(a,uint32(l0)+2448)=0
goto n
b: *_i32(a,uint32(l0)+1028)=0
goto g
o:b2= *_i32(a,uint32(l0)+1000)
b3= *_i32(a,uint32(l0)+2684)
b4= *_i32(a,uint32(b3)+16)
aL=m.T0[b4].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l0,13,b2,0,1,e+4)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
if aL<=0{k=aL
goto d
}
b6= *_i32(a,uint32(l0)+2448)
if b6!=13{goto g
}
*_i32(a,uint32(l0)+2440)=241
g= *_i32(a,uint32(l0)+2444)
b7=int32(*_u8(a,uint32(g)))
*_i32(a,uint32(l0)+1024)=b7
b8=int32(*_u8(a,uint32(g)+2))
aM=int32(*_u8(a,uint32(g)+1))
D=8
aN=b8|aM<<(uint(D)%32)
*_i32(a,uint32(l0)+1020)=aN
aO=int32(*_u16(a,uint32(g)+3))
b9=aO<<(uint(D)%32)|int32(uint32(aO)>>(uint(D)%32))
*_u16(a,uint32(l0)+1052)=uint16(b9)
ca=int32(*_u16(a,uint32(g)+9))
*_u16(a,uint32(aJ)+4)=uint16(ca)
cb= *_i32(a,uint32(g)+5)
*_i32(a,uint32(aJ))=cb
cc=int32(*_u8(a,uint32(g)+12))
cd=int32(*_u8(a,uint32(g)+11))
*_i32(a,uint32(l0)+1028)=cc|cd<<(uint(D)%32)
aP= *_i32(a,uint32(l0)+2668)
if aP!=0{goto B
}
C:cg= *_i32(a,uint32(l0)+2608)
if cg!=0{goto D
}
ao= *_i32(a,uint32(l0)+12)
ci= *_i32(a,uint32(l0)+1024)
if ci==21{E=ao
goto q
}
cj= *_i32(a,uint32(b))
if cj!=ao{goto b
}
E=ao
q:if E==131071{goto E
}
aQ=E>>8
F:if aQ!=aM{goto b
}
ap= *_i32(a,uint32(l0)+1028)
if 17728<uint32(ap){goto b
}
ck= *_i32(a,uint32(l0)+2500)
if uint32(ck+320)<uint32(ap){goto b
}
cl= *_i32(a,uint32(l0)+2448)
v=ap
aR=cl
goto y
B:ce= *_i32(a,uint32(l0)+2660)
m.T0[aP].(func(*base.Module,int32,int32,int32,int32,int32,int32))(m,0,aN,256,g,13,ce)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
goto C
D:ch= *_i32(a,uint32(l0)+12)
E=ch
goto q
E:aQ=254
goto F
p: *_i32(a,uint32(l0)+2440)=240
aT=int32(*_u16(a,uint32(l0)+1052))
aU=int32(*_u16(a,uint32(l0)+32))
aV=base.B2i32(aT==aU)
if aV==0{goto G
}
i=l0+2624
H:aW=i+8
l= *_i64(a,uint32(C))
L=56
N=65280
O=40
P=16711680
Q=24
R=4278190080
S=8
aF=l<<(uint(L)%64)|l&N<<(uint(O)%64)|(l&P<<(uint(Q)%64)|l&R<<(uint(S)%64))|(int64(uint64(l)>>(uint(S)%64))&R|int64(uint64(l)>>(uint(Q)%64))&P|(int64(uint64(l)>>(uint(O)%64))&N|int64(uint64(l)>>(uint(L)%64))))
n= *_i64(a,uint32(aW))
aG=n<<(uint(L)%64)|n&N<<(uint(O)%64)|(n&P<<(uint(Q)%64)|n&R<<(uint(S)%64))|(int64(uint64(n)>>(uint(S)%64))&R|int64(uint64(n)>>(uint(Q)%64))&P|(int64(uint64(n)>>(uint(O)%64))&N|int64(uint64(n)>>(uint(L)%64))))
A=aF-aG
if base.B2i32(A<0)&base.B2i32(uint64(aG)<uint64(aF))!=0{w=128
goto h
}
if uint64(aF)<uint64(aG){goto I
}
J:if 128<A{w=128
goto h
}
bL= -128
if A<=bL{goto K
}
bM=A
L:w=base.I32_wrap_i64(bM)
h:if w<=0{goto M
}
N:d6= *_i64(a,uint32(C))
*_i64(a,uint32(b)+34)=d6
aq= *_i32(a,uint32(l0)+1028)
if aq==0{goto n
}
if aV==0{goto O
}
cM= *_i32(a,uint32(l0)+2444)
bb=cM+13
*_i32(a,uint32(l0)+1044)=bb
*_i64(a,uint32(e)+8)=0
if 17729<=uint32(aq){goto P
}
*_i32(a,uint32(l0)+1032)=aq
*_i32(a,uint32(l0)+1040)=bb
as=0
at= *_i32(a,uint32(l0)+2488)
if at==as{f=as
goto i
}
if at==0{goto Q
}
cQ= *_i32(a,uint32(at))
au=cQ
R:if au==0{f=as
goto i
}
bc=Fn18082(m,au)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
if uint32(bc-1)<64{f=bc
goto i
}
Fn17928(m)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
Fn17929(m,9128932,155,8999302)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
Fn16699(m,l0,80,524294)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
e:d0= *_i32(a,uint32(l0)+2460)
if d0== -1{goto b
}
k= -2
goto d
z:cq= *_i32(a,uint32(e)+4)
if cq==v{goto p
}
goto A
G:if aU+1!=aT{goto b
}
i=l0+2640
goto H
I:if 0<A{w= -128
goto h
}
goto J
K:bM=bL
goto L
M:aX=0-w
if 63<uint32(aX){goto b
}
d5= *_i64(a,uint32(i))
if base.I32_wrap_i64(int64(uint64(d5)>>(uint(base.I64_extend_i32_u(aX))%64)))&1!=0{goto b
}
goto N
O:cs= *_i32(a,uint32(l0)+2656)
if cs==0{goto b
}
F= *_i32(a,uint32(l0)+2616)
aY= *_i32(a,uint32(F))
if aY==0{goto S
}
aZ=0
a0=aY
T:a1=aZ+1
a2= *_i32(a,uint32(a0)+12)
if a2!=0{aZ=a1
a0=a2
goto T
}
a3=a1
U:if 15<uint32(a3){goto b
}
d=Fn18826(m,52,9128932,293)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
c=Fn16304(m,l0+1054,d)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
if c!=0{goto V
}
a4=0
W:if a4==0{goto X
}
a5= *_i32(a,uint32(l0)+2448)
*_i32(a,uint32(d)+4)=a5
cA= *_i32(a,uint32(l0)+2444)
a6=Fn18843(m,cA,a5,9128932,308)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
*_i32(a,uint32(d))=a6
if a6==0{goto Y
}
cH= *_i32(a,uint32(b)+40)
*_i32(a,uint32(d)+48)=cH
d7= *_i64(a,uint32(b)+32)
*_i64(a,uint32(d)+40)=d7
d8= *_i64(a,uint32(b)+24)
*_i64(a,uint32(d)+32)=d8
d9= *_i64(a,uint32(b)+16)
*_i64(a,uint32(d)+24)=d9
ea= *_i64(a,uint32(b)+8)
*_i64(a,uint32(d)+16)=ea
eb= *_i64(a,uint32(b))
*_i64(a,uint32(d)+8)=eb
*_i32(a,uint32(c)+8)=d
G= *_i32(a,uint32(F))
if G!=0{goto Z
}
*_i32(a,uint32(F))=c
x=c
f:if x!=0{goto b
}
cI= *_i32(a,uint32(d))
Fn18829(m,cI,9128932,321)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
Fn18829(m,d,9128932,322)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
Fn16305(m,c)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
goto b
S:a3=0
goto U
V:a4=d
goto W
X:Fn18829(m,d,9128932,296)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
Fn16305(m,c)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
Fn17928(m)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
Fn17929(m,9128932,298,8999341)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
Fn16699(m,l0,80,786691)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
k= -2
goto d
Y:Fn18829(m,d,9128932,310)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
Fn16305(m,c)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
Fn17928(m)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
Fn17929(m,9128932,312,8999341)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
Fn16699(m,l0,80,524303)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
k= -2
goto d
aa: *_i32(a,uint32(c)+12)=0
*_i32(a,uint32(H)+12)=c
x=c
goto f
r: *_i32(a,uint32(c)+12)=ba
if ar==0{goto ab
}
*_i32(a,uint32(ar)+12)=c
x=c
goto f
ac:H=G
a8=a7
ad:if a8==0{goto ae
}
I= *_i32(a,uint32(H)+12)
if I==0{goto aa
}
q= *_i64(a,uint32(I))
aa=56
ab=65280
ac=40
ad=16711680
ae=24
af=4278190080
ag=8
bP=q<<(uint(aa)%64)|q&ab<<(uint(ac)%64)|(q&ad<<(uint(ae)%64)|q&af<<(uint(ag)%64))|(int64(uint64(q)>>(uint(ag)%64))&af|int64(uint64(q)>>(uint(ae)%64))&ad|(int64(uint64(q)>>(uint(ac)%64))&ab|int64(uint64(q)>>(uint(aa)%64))))
r= *_i64(a,uint32(c))
bQ=r<<(uint(aa)%64)|r&ab<<(uint(ac)%64)|(r&ad<<(uint(ae)%64)|r&af<<(uint(ag)%64))|(int64(uint64(r)>>(uint(ag)%64))&af|int64(uint64(r)>>(uint(ae)%64))&ad|(int64(uint64(r)>>(uint(ac)%64))&ab|int64(uint64(r)>>(uint(aa)%64))))
a9=base.B2i32(uint64(bQ)<uint64(bP))-base.B2i32(uint64(bP)<uint64(bQ))
if a9<=0{H=I
a8=a9
goto ad
}
ar=H
ba=I
goto r
Z:o= *_i64(a,uint32(G))
T=56
U=65280
V=40
W=16711680
X=24
Y=4278190080
Z=8
bN=o<<(uint(T)%64)|o&U<<(uint(V)%64)|(o&W<<(uint(X)%64)|o&Y<<(uint(Z)%64))|(int64(uint64(o)>>(uint(Z)%64))&Y|int64(uint64(o)>>(uint(X)%64))&W|(int64(uint64(o)>>(uint(V)%64))&U|int64(uint64(o)>>(uint(T)%64))))
p= *_i64(a,uint32(c))
bO=p<<(uint(T)%64)|p&U<<(uint(V)%64)|(p&W<<(uint(X)%64)|p&Y<<(uint(Z)%64))|(int64(uint64(p)>>(uint(Z)%64))&Y|int64(uint64(p)>>(uint(X)%64))&W|(int64(uint64(p)>>(uint(V)%64))&U|int64(uint64(p)>>(uint(T)%64))))
a7=base.B2i32(uint64(bO)<uint64(bN))-base.B2i32(uint64(bN)<uint64(bO))
if a7<=0{goto ac
}
ar=0
ba=G
goto r
ae:x=0
goto f
ab: *_i32(a,uint32(F))=c
x=c
goto f
af:d1= *_i32(a,uint32(l0)+2684)
bJ= *_i32(a,uint32(d1)+28)
if bJ==0{goto s
}
d2=m.T0[bJ].(func(*base.Module,int32,int32)int32)(m,l0,b)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
if d2!=0{goto s
}
k= -2
goto d
P:Fn17928(m)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
Fn17929(m,9128932,141,8999302)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
Fn16699(m,l0,22,150)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
goto e
i:cV= *_i32(a,uint32(l0)+2584)
if cV==0{j=f
goto t
}
cW= *_i32(a,uint32(l0)+2488)
if cW==0{j=f
goto t
}
cX= *_i32(a,uint32(l0)+1032)
if uint32(cX)<uint32(f){goto ag
}
c1= *_i32(a,uint32(l0)+1028)
bd=c1-f
*_i32(a,uint32(l0)+1028)=bd
c2= *_i32(a,uint32(l0)+1040)
c3= *_i32(a,uint32(l0)+2684)
c4= *_i32(a,uint32(c3)+8)
c5=m.T0[c4].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,b,e+16,0)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
if c5==0{goto u
}
be=e+16
bf=bd+c2
y=0
if f==y{goto ah
}
if f!=1{goto ai
}
ax=y
bk=y
aj:db=int32(*_u8(a,uint32(be+ax)))
dc=int32(*_u8(a,uint32(bf+ax)))
bl=bk|(db^dc)
ak:bm=bl
al:if bm!=0{goto u
}
j=0
t:dd=Fn17932(m)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
df= *_i32(a,uint32(l0)+2684)
dg= *_i32(a,uint32(df)+4)
dh=m.T0[dg].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l0,b,1,0,e+8,j)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
if dh==0{goto am
}
dm=Fn17935(m)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
do= *_i32(a,uint32(l0)+2584)
if do!=0{goto j
}
dp= *_i32(a,uint32(l0)+2476)
if dp==0{goto j
}
bp= *_i32(a,uint32(l0)+2488)
if bp==0{goto an
}
dq= *_i32(a,uint32(bp))
bq=dq
ao:if bq==0{goto j
}
dr= *_i32(a,uint32(l0)+2684)
ds= *_i32(a,uint32(dr)+8)
dt=m.T0[ds].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,b,e+16,0)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
if dt==0{goto k
}
ay= *_i32(a,uint32(e)+8)
if ay==0{goto k
}
br=e+16
z=0
if j==z{goto ap
}
if j!=1{goto aq
}
aB=z
bw=z
ar:dz=int32(*_u8(a,uint32(br+aB)))
dA=int32(*_u8(a,uint32(ay+aB)))
bx=bw|(dz^dA)
as:by=bx
at:if by!=0{goto k
}
bz= *_i32(a,uint32(l0)+1028)
if uint32(bz)<=uint32(j+17408){aC=bz
goto v
}
k:bA=0
*_i32(a,uint32(l0)+2448)=bA
*_i32(a,uint32(l0)+1028)=bA
h=1
c:dX= *_i32(a,uint32(e)+12)
if dX!=0{goto au
}
av:if h==0{goto af
}
goto e
Q:au=0
goto R
aw:Fn17928(m)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
Fn17929(m,9128932,246,8999302)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
Fn16699(m,l0,30,107)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
h=1
goto c
u:Fn17928(m)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
Fn17929(m,9128932,174,8999302)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
Fn16699(m,l0,20,281)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
goto e
ag:Fn17928(m)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
Fn17929(m,9128932,166,8999302)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
Fn16699(m,l0,50,160)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
goto e
ah:bm=0
goto al
ai:J=y
bg=y
ax:bh=be+J
c7=int32(*_u8(a,uint32(bh)))
bi=bf+J
c8=int32(*_u8(a,uint32(bi)))
bj=1
c9=int32(*_u8(a,uint32(bh+bj)))
da=int32(*_u8(a,uint32(bi+bj)))
av=bg|(c7^c8)|(c9^da)
aw=J+2
if f&-2!=aw{J=aw
bg=av
goto ax
}
if f&1==0{bl=av
goto ak
}
ax=aw
bk=av
goto aj
am:dj=Fn17933(m)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
bn=1
dl= *_i32(a,uint32(l0)+2460)
if dl!= -1{h=bn
goto c
}
bo=0
*_i32(a,uint32(l0)+2448)=bo
*_i32(a,uint32(l0)+1028)=bo
h=bn
goto c
v:dC= *_i32(a,uint32(l0)+2492)
if dC!=0{goto ay
}
bG=aC
az:dN= *_i32(a,uint32(l0)+2500)
if uint32(dN)<uint32(bG){goto aA
}
bH=0
*_i32(a,uint32(l0)+2448)=bH
*_i32(a,uint32(l0)+1036)=bH
s= *_i64(a,uint32(C))
ah=56
ai=65280
aj=40
ak=16711680
al=24
am=4278190080
an=8
aH=s<<(uint(ah)%64)|s&ai<<(uint(aj)%64)|(s&ak<<(uint(al)%64)|s&am<<(uint(an)%64))|(int64(uint64(s)>>(uint(an)%64))&am|int64(uint64(s)>>(uint(al)%64))&ak|(int64(uint64(s)>>(uint(aj)%64))&ai|int64(uint64(s)>>(uint(ah)%64))))
t= *_i64(a,uint32(aW))
aI=t<<(uint(ah)%64)|t&ai<<(uint(aj)%64)|(t&ak<<(uint(al)%64)|t&am<<(uint(an)%64))|(int64(uint64(t)>>(uint(an)%64))&am|int64(uint64(t)>>(uint(al)%64))&ak|(int64(uint64(t)>>(uint(aj)%64))&ai|int64(uint64(t)>>(uint(ah)%64))))
B=aH-aI
if base.B2i32(B<0)&base.B2i32(uint64(aI)<uint64(aH))!=0{u=128
goto l
}
if uint64(aH)<uint64(aI){goto aB
}
aC:if 128<B{u=128
goto l
}
bR= -128
if B<=bR{goto aD
}
bS=B
aE:u=base.I32_wrap_i64(bS)
l:if 0<u{goto aF
}
aE=0
bI=aE-u
if 63<uint32(bI){h=aE
goto c
}
ee= *_i64(a,uint32(i))
*_i64(a,uint32(i))=ee|int64(1)<<(uint(base.I64_extend_i32_u(bI))%64)
h=aE
goto c
j:dB= *_i32(a,uint32(l0)+1028)
aC=dB
goto v
an:bq=0
goto ao
ap:by=0
goto at
aq:K=z
bs=z
aG:bt=br+K
dv=int32(*_u8(a,uint32(bt)))
bu=ay+K
dw=int32(*_u8(a,uint32(bu)))
bv=1
dx=int32(*_u8(a,uint32(bt+bv)))
dy=int32(*_u8(a,uint32(bu+bv)))
az=bs|(dv^dw)|(dx^dy)
aA=K+2
if j&-2!=aA{K=aA
bs=az
goto aG
}
if j&1==0{bx=az
goto as
}
aB=aA
bw=az
goto ar
ay:if 17409<=uint32(aC){goto aH
}
bB= *_i32(a,uint32(b)+28)
if bB!=0{bC=bB
goto w
}
aD=Fn18826(m,17728,9125522,995)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
*_i32(a,uint32(b)+28)=aD
if aD!=0{bC=aD
goto w
}
bF=0
aI:if bF==0{goto aw
}
dM= *_i32(a,uint32(l0)+1028)
bG=dM
goto az
aH:Fn17928(m)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
Fn17929(m,9128932,242,8999302)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
Fn16699(m,l0,22,140)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
h=1
goto c
w:dH= *_i32(a,uint32(l0)+2492)
dI= *_i32(a,uint32(b)+20)
dJ= *_i32(a,uint32(b)+8)
bD=Fn17567(m,dH,bC,dI,dJ)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
if 0<=bD{goto aJ
}
bE=0
aK:bF=bE
goto aI
aJ: *_i32(a,uint32(b)+8)=bD
dL= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+20)=dL
bE=1
goto aK
aA:Fn17928(m)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
Fn17929(m,9128932,256,8999302)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
Fn16699(m,l0,22,146)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
h=1
goto c
aB:if 0<B{u= -128
goto l
}
goto aC
aD:bS=bR
goto aE
aF:if uint32(u)<=63{goto aL
}
bT=1
aM: *_i64(a,uint32(i))=bT
ed= *_i64(a,uint32(C))
*_i64(a,uint32(i)+8)=ed
h=0
goto c
aL:ec= *_i64(a,uint32(i))
bT=ec<<(uint(base.I64_extend_i32_u(u))%64)|1
goto aM
au:dY= *_i32(a,uint32(e)+8)
Fn18829(m,dY,9128932,279)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
goto av
s:d4= *_i32(a,uint32(l0)+1028)
if d4==0{goto g
}
bK=1
*_i32(a,uint32(l0)+2428)=bK
k=bK
goto d
}
func Fn20926(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var dd,b,de,P,df,dg,dh,di,dj,dk,dl,dm,dn,do,dp,dq int32
var dr,ds,y,d,z,c,aZ,a0,r,e,Q,R,S,T,s,g int32
var t,A,U,h,a1,a2,dt,du,V,B,W,X,Y,Z,aa,dv int32
var a3,a4,dw,a5,dx,a6,dy,a7,a8,C,ab,ac,a9,ba,dz,ad int32
var ae,bb,bc,bd,dA,be,bf,af,bg,bh,bi,bj,ag,bk,bl,dB int32
var bm,ah,bn,bo,dC,bp,ai,bq,br,bs,dD,bt,bu,aj,ak,al int32
var u,i,v,D,am,j,bv,bw,dE,dF,an,E,ao,ap,aq,bx int32
var by,ar,as,dG,bz,bA,dH,bB,dI,bC,dJ,bD,bE,bF,n,at int32
var bG,au,bH,bI,bJ,bK,bL,bM,bN,bO,av,bP,bQ,dK,dL,bR int32
var bS,aw,bT,bU,bV,bW,ax,bX,bY,dM,ay,az,aA,aB,o,aC int32
var bZ,b0,dN,b1,b2,b3,b4,b5,b6,b7,b8,b9,aD,ca,cb,dO int32
var cc,dP,dQ,cd,ce,aE,cf,cg,ch,ci,aF,cj,ck,dR,w,cl int32
var cm,x,aG,aH,cn,dS,F,co,cp,cq,cr,cs,ct,cu,aI,cv int32
var cw,dT,cx,aJ,cy,cz,dU,aK,cA,G,cB,dV,cC,cD,aL,cE int32
var cF,dW,H,aM,dX,cG,dY,cH,aN,cI,cJ,dZ,cK,cL,d0,d1 int32
var cM,aO,cN,cO,d2,cP,aP,cQ,cR,cS,cT,I,cU,d3,cV,aQ int32
var aR,f,d4,aS,cW,d5,d6,cX,d7,d8,cY,d9,ea,eb,ec,cZ int32
var ed,ee,ef,eg,eh,ei,ej,ek,el,em,en,eo,ep,eq,er,p int32
var J,K,c0,c1,es,c2,et,c3,eu,ev,aT,aU,aV,c4,ew,ex int32
var c5,c6,q,L,N,O,c7,ey,ez,c8,eA,c9,eB,eC,eD,da int32
var aW,eE int32
var db,eF,k,aX,dc,eG,l,aY,eH,eI,eJ,eK int64
dd=m.G0
b=dd-1168
m.G0=b
de= *_i32(a,uint32(l5)+44)
P= *_i32(a,uint32(l5))
df= *_i32(a,uint32(P)+20)
dg= *_i32(a,uint32(l5)+12)
dh=Fn17991(m,l4,dg)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
if dh==0{goto c
}
dj=Fn17992(m,l4,de,32)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
if dj==0{goto c
}
dl=Fn17992(m,l4,l1,df)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
if dl==0{goto c
}
dn=Fn17995(m,l4,b+16,32)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
if dn!=0{goto i
}
c:Fn17928(m)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
Fn17929(m,9126479,1549,8695958)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
dr= *_i32(a,uint32(P))
*_i32(a,uint32(b))=dr
Fn17930(m,15,786691,8732503,b)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
aW=0
d:Fn18832(m,b+16,128)
a=m.M
eE=m.ExcPending
if eE!=0{goto a
}
m.G0=b+1168
return aW
i:y= *_i32(a,uint32(l5))
d= *_i32(a,uint32(y)+48)
z= *_i32(a,uint32(y)+40)
if 0<z{goto j
}
k:bs=b+112
dD= *_i32(a,uint32(y)+28)
bt= -1
bu=bt<<(uint(d)%32)
aj=int32(int64(bu)^int64(bt))
ak=0
al=ak
u=ak
i=d
v=aj
D=l1+dD
dc=0
am=ak
l:if al==0{goto m
}
j=al
bv=D
l=dc
n:bw=b+656+u
if i!=d{goto e
}
if j<d{goto e
}
dE=v&base.I32_wrap_i64(l)
*_u16(a,uint32(bw))=uint16(dE)
an=j-d
E=u+2
ao=d
ap=v
aY=int64(uint64(l)>>(uint(base.I64_extend_i32_u(d))%64))
aq=am
f:if E<512{al=an
u=E
i=ao
v=ap
D=bv
dc=aY
am=aq
goto l
}
bx=d-1
by=int32(int64(bu)^int64(int32(-1)))
ar=0
o:as=b+656+ar
dG=int32(*_u16(a,uint32(as)))
bz=3329
bA=dG*bz
dH=int32(uint32(bA&by)>>(uint(bx)%32))+int32(uint32(bA)>>(uint(d)%32))
*_u16(a,uint32(as))=uint16(dH)
bB=as+2
dI=int32(*_u16(a,uint32(bB)))
bC=dI*bz
dJ=int32(uint32(bC&by)>>(uint(bx)%32))+int32(uint32(bC)>>(uint(d)%32))
*_u16(a,uint32(bB))=uint16(dJ)
bD=ar+4
if bD!=512{ar=bD
goto o
}
bE=b+144
bF= *_i32(a,uint32(l5)+40)
n=0
at=24445840
p:bG=bE+n
au=2
bH=l3+n
bI=int32(*_u16(a,uint32(bH+au)))
bJ=bF+n
bK=int32(*_u16(a,uint32(bJ)))
bL=int32(*_u16(a,uint32(bJ+au)))
bM=int32(*_u16(a,uint32(bH)))
bN=bI*bK+bL*bM
bO=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(bN)*5039)>>24))*62207+bN
av=base.I32_extend16_s(bO-3329)
bP=0
if bP<av{goto q
}
bQ=bP
r:dK=int32(uint32(av)>>15)&bO|bQ
*_u16(a,uint32(bG+au))=uint16(dK)
dL=int32(*_u16(a,uint32(at)))
bR=bI*bL
bS=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(bR)*5039)>>24))*62207+bR
aw=base.I32_extend16_s(bS-3329)
bT=0
if bT<aw{goto s
}
bU=bT
t:bV=dL*((int32(uint32(aw)>>15)&bS|bU)&65535)+bK*bM
bW=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(bV)*5039)>>24))*62207+bV
ax=base.I32_extend16_s(bW-3329)
bX=0
if bX<ax{goto u
}
bY=bX
v:dM=int32(uint32(ax)>>15)&bW|bY
*_u16(a,uint32(bG))=uint16(dM)
if uint32(n)<508{n=n+4
at=at+2
goto p
}
if 2<=z{goto w
}
x:w=b+144
cl=24446096
cm=2
y:x=cm<<1
aG=cl
aH=0
z:cn=aG+2
dS=int32(*_u16(a,uint32(aG)+2))
F=aH
A:co=F+(w+x)
cp=w+F
cq=int32(*_u16(a,uint32(cp)))
cr=int32(*_u16(a,uint32(co)))
cs=3329
ct=(cq-cr+cs)*dS
cu=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(ct)*5039)>>24))*62207+ct
aI=base.I32_extend16_s(cu-cs)
cv=0
if cv<aI{goto B
}
cw=cv
C:dT=int32(uint32(aI)>>15)&cu|cw
*_u16(a,uint32(co))=uint16(dT)
cx=cq+cr
aJ=base.I32_extend16_s(cx-3329)
cy=0
if cy<aJ{goto D
}
cz=cy
E:dU=int32(uint32(aJ)>>15)&cx|cz
*_u16(a,uint32(cp))=uint16(dU)
aK=F+2
if uint32(w+aK)<uint32(w+(aH+x)){F=aK
goto A
}
cA=aK+x
if cA-2<510{aG=cn
aH=cA
goto z
}
if x<256{cl=cn
cm=x
goto y
}
G=0
F:cB=w+G
dV=int32(*_u16(a,uint32(cB)))
cC=dV*3303
cD=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(cC)*5039)>>24))*62207+cC
aL=base.I32_extend16_s(cD-3329)
cE=0
if cE<aL{goto G
}
cF=cE
H:dW=int32(uint32(aL)>>15)&cD|cF
*_u16(a,uint32(cB))=uint16(dW)
if uint32(G)<510{G=G+2
goto F
}
H=0
I:aM=b+656+H
dX=int32(*_u16(a,uint32(aM)))
cG=b+144+H
dY=int32(*_u16(a,uint32(cG)))
cH=dX-dY
aN=base.I32_extend16_s(cH)
cI=0
if cI<aN{goto J
}
cJ=cI
K:dZ=int32(uint32(aN)>>15)&(cH+3329)|cJ
*_u16(a,uint32(aM))=uint16(dZ)
cK=2
cL=aM+cK
d0=int32(*_u16(a,uint32(cL)))
d1=int32(*_u16(a,uint32(cG+cK)))
cM=d0-d1
aO=base.I32_extend16_s(cM)
cN=0
if cN<aO{goto L
}
cO=cN
M:d2=int32(uint32(aO)>>15)&(cM+3329)|cO
*_u16(a,uint32(cL))=uint16(d2)
cP=H+4
if cP!=512{H=cP
goto I
}
aP=0
N:cQ=b+656+aP
cR=int32(*_u16(a,uint32(cQ)))
cS=int32(uint32(cR*10078)>>24)
cT=1
I=cS*-3329+cR<<(uint(cT)%32)
cU=31
d3=(int32(uint32(1664-I|I)>>(uint(cU)%32))+cS+int32(uint32(4993-I|I)>>(uint(cU)%32)))&cT
*_u16(a,uint32(cQ))=uint16(d3)
cV=aP+2
if cV!=512{aP=cV
goto N
}
aQ=b+112
aR= -512
O:f=b+656+aR
d4=int32(*_u8(a,uint32(f+514)))
aS=1
cW=2
d5=int32(*_u8(a,uint32(f+512)))
d6=int32(*_u8(a,uint32(f+516)))
cX=4
d7=int32(*_u8(a,uint32(f+518)))
d8=int32(*_u8(a,uint32(f+520)))
cY=16
d9=int32(*_u8(a,uint32(f+522)))
ea=int32(*_u8(a,uint32(f+524)))
eb=int32(*_u8(a,uint32(f+526)))
ec=d4<<(uint(aS)%32)&cW|d5&aS|d6<<(uint(cW)%32)&cX|d7<<3&8|d8<<(uint(cX)%32)&cY|d9<<5&32|ea<<6&64|eb<<7
*_u8(a,uint32(aQ))=uint8(ec)
cZ=aR+cY
if cZ!=0{aQ=aQ+aS
aR=cZ
goto O
}
Fn18832(m,b+656,512)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
Fn18832(m,b+144,512)
a=m.M
ee=m.ExcPending
if ee!=0{goto a
}
ef= *_i32(a,uint32(l5)+20)
eg=Fn17991(m,l4,ef)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
if eg==0{goto b
}
ei=Fn17992(m,l4,bs,32)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
if ei==0{goto b
}
ek= *_i32(a,uint32(l5)+28)
el=Fn17992(m,l4,ek,32)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
if el==0{goto b
}
en=Fn17994(m,l4,b+48,b+656)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
if en==0{goto b
}
ep= *_i32(a,uint32(b)+656)
if ep!=64{goto b
}
eq=Fn20923(m,l2,bs,b+80,l3,l4,l5)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
if eq!=0{goto P
}
b:eH= *_i64(a,uint32(b)+40)
*_i64(a,uint32(l0)+24)=eH
eI= *_i64(a,uint32(b)+32)
*_i64(a,uint32(l0)+16)=eI
eJ= *_i64(a,uint32(b)+24)
*_i64(a,uint32(l0)+8)=eJ
eK= *_i64(a,uint32(b)+16)
*_i64(a,uint32(l0))=eK
aW=1
goto d
a:return 0
j:c= *_i32(a,uint32(y)+44)
aZ=c-1
a0= -1
r=int32(int64(a0<<(uint(c)%32))^int64(a0))
e=l3
Q=z
R=l1
Q:S=0
T=S
s=S
g=c
t=r
db=0
A=R
U=S
R:if T==0{goto S
}
h=T
k=db
a1=A
T:a2=s+e
if g!=c{goto g
}
if h<c{goto g
}
dt=t&base.I32_wrap_i64(k)
*_u16(a,uint32(a2))=uint16(dt)
V=h-c
B=s+2
W=c
X=t
aX=int64(uint64(k)>>(uint(base.I64_extend_i32_u(c))%64))
Y=U
h:if B<512{T=V
s=B
g=W
t=X
db=aX
A=a1
U=Y
goto R
}
Z=0
U:aa=Z+e
dv=int32(*_u16(a,uint32(aa)))
a3=3329
a4=dv*a3
dw=int32(uint32(a4&r)>>(uint(aZ)%32))+int32(uint32(a4)>>(uint(c)%32))
*_u16(a,uint32(aa))=uint16(dw)
a5=aa+2
dx=int32(*_u16(a,uint32(a5)))
a6=dx*a3
dy=int32(uint32(a6&r)>>(uint(aZ)%32))+int32(uint32(a6)>>(uint(c)%32))
*_u16(a,uint32(a5))=uint16(dy)
a7=Z+4
if a7!=512{Z=a7
goto U
}
a8=24445584
C=128
V:ab=0
ac=a8
W:a9=ac+2
ba=ab+C<<1
dz=int32(*_u16(a,uint32(ac)+2))
ad=ba
ae=ab
X:bb=ad+e
bc=ae+e
bd=int32(*_u16(a,uint32(bc)))
dA=int32(*_u16(a,uint32(bb)))
be=dA*dz
bf=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(be)*5039)>>24))*62207+be
af=base.I32_extend16_s(bf-3329)
bg=0
if bg<af{goto Y
}
bh=bg
Z:bi=af>>15&bf|bh
bj=bd-bi
ag=base.I32_extend16_s(bj)
bk=0
if bk<ag{goto aa
}
bl=bk
ab:dB=int32(uint32(ag)>>15)&(bj+3329)|bl
*_u16(a,uint32(bb))=uint16(dB)
bm=bd+bi
ah=base.I32_extend16_s(bm-3329)
bn=0
if bn<ah{goto ac
}
bo=bn
ad:dC=int32(uint32(ah)>>15)&bm|bo
*_u16(a,uint32(bc))=uint16(dC)
bp=2
ai=ad+bp
bq=ae+bp
if uint32(e+bq)<uint32(e+ba){ad=ai
ae=bq
goto X
}
if ai-2<510{ab=ai
ac=a9
goto W
}
if 3<uint32(C){a8=a9
C=int32(uint32(C)>>1)
goto V
}
br=1
if br<Q{e=e+512
Q=Q-br
R=R+c<<5
goto Q
}
goto k
S:eF= *_i64(a,uint32(A))
h=64
k=eF
a1=A+8
goto T
g:if!(g<=h){V=0
B=s
W=g-h
X=int32(uint32(r&65535)>>(uint(h)%32))
aX=k
Y=t&base.I32_wrap_i64(k)
goto h
}
du=int32(int64(U)|int64(base.I32_wrap_i64(k)&t<<(uint(c-g)%32)))
*_u16(a,uint32(a2))=uint16(du)
V=h-g
B=s+2
W=c
X=r
aX=int64(uint64(k)>>(uint(base.I64_extend_i32_u(g))%64))
Y=0
goto h
Y:bh=af
goto Z
aa:bl=ag
goto ab
ac:bo=ah
goto ad
m:eG= *_i64(a,uint32(D))
j=64
bv=D+8
l=eG
goto n
e:if!(i<=j){an=0
E=u
ao=i-j
ap=int32(uint32(aj&65535)>>(uint(j)%32))
aY=l
aq=v&base.I32_wrap_i64(l)
goto f
}
dF=int32(int64(am)|int64(base.I32_wrap_i64(l)&v<<(uint(d-i)%32)))
*_u16(a,uint32(bw))=uint16(dF)
an=j-i
E=u+2
ao=d
ap=aj
aY=int64(uint64(l)>>(uint(base.I64_extend_i32_u(i))%64))
aq=0
goto f
q:bQ=av
goto r
s:bU=aw
goto t
u:bY=ax
goto v
w:ay=bF
az=l3
aA=z
ae:aB=512
o=aB
aC=24445840
af:bZ=bE+o
b0=bZ-510
dN=int32(*_u16(a,uint32(b0)))
b1=az+o
b2=2
b3=int32(*_u16(a,uint32(b1+b2)))
b4=ay+o
b5=int32(*_u16(a,uint32(b4)))
b6=int32(*_u16(a,uint32(b4+b2)))
b7=int32(*_u16(a,uint32(b1)))
b8=dN+(b3*b5+b6*b7)
b9=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(b8)*5039)>>24))*62207+b8
aD=base.I32_extend16_s(b9-3329)
ca=0
if ca<aD{goto ag
}
cb=ca
ah:dO=int32(uint32(aD)>>15)&b9|cb
*_u16(a,uint32(b0))=uint16(dO)
cc=bZ-512
dP=int32(*_u16(a,uint32(cc)))
dQ=int32(*_u16(a,uint32(aC)))
cd=b3*b6
ce=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(cd)*5039)>>24))*62207+cd
aE=base.I32_extend16_s(ce-3329)
cf=0
if cf<aE{goto ai
}
cg=cf
aj:ch=dP+b7*b5+dQ*((int32(uint32(aE)>>15)&ce|cg)&65535)
ci=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(ch)*5039)>>24))*62207+ch
aF=base.I32_extend16_s(ci-3329)
cj=0
if cj<aF{goto ak
}
ck=cj
al:dR=int32(uint32(aF)>>15)&ci|ck
*_u16(a,uint32(cc))=uint16(dR)
if uint32(o-512)<508{o=o+4
aC=aC+2
goto af
}
if 2<aA{ay=ay+aB
az=az+aB
aA=aA-1
goto ae
}
goto x
ag:cb=aD
goto ah
ai:cg=aE
goto aj
ak:ck=aF
goto al
B:cw=aI
goto C
D:cz=aJ
goto E
G:cF=aL
goto H
J:cJ=aN
goto K
L:cO=aO
goto M
P:p=0
J= *_i32(a,uint32(P)+20)
if J==p{goto am
}
if J!=1{goto an
}
aV=p
c4=p
ao:ew=int32(*_u8(a,uint32(l1+aV)))
ex=int32(*_u8(a,uint32(l2+aV)))
c5=c4|(ew^ex)
ap:c6=c5
aq:if c6!=0{goto ar
}
q=255
as:L=q^ -1
N= -32
at:O=b+16+N
c7=32
ey=int32(*_u8(a,uint32(O+c7)))
ez=int32(*_u8(a,uint32(O- -64)))
*_i32(a,uint32(b)+656)=q
*_i32(a,uint32(b)+656)=L
c8=l0+N
eA=ey&L|ez&q
*_u8(a,uint32(c8+c7))=uint8(eA)
c9=33
eB=int32(*_u8(a,uint32(O+c9)))
eC=int32(*_u8(a,uint32(O+65)))
*_i32(a,uint32(b)+656)=q
*_i32(a,uint32(b)+656)=L
eD=eB&L|eC&q
*_u8(a,uint32(c8+c9))=uint8(eD)
da=N+2
if da!=0{N=da
goto at
}
aW=1
goto d
am:c6=0
goto aq
an:K=p
c0=p
au:c1=l1+K
es=int32(*_u8(a,uint32(c1)))
c2=l2+K
et=int32(*_u8(a,uint32(c2)))
c3=1
eu=int32(*_u8(a,uint32(c1+c3)))
ev=int32(*_u8(a,uint32(c2+c3)))
aT=c0|(es^et)|(eu^ev)
aU=K+2
if J&-2!=aU{K=aU
c0=aT
goto au
}
if J&1==0{c5=aT
goto ap
}
aV=aU
c4=aT
goto ao
ar:q=p
goto as
}
func Fn23172(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var r,a1,a2,n,c,ab,ac,ad,a3,a4,ae,a5,a6,a7,L,a8 int32
var b,a9,ba,bb,t,bc,N,O,p,P,bd,Q,af,ag,z,ah int32
var u,A,ai,be,bf,aj,v,ak,bg,al,R,am,bh,bi,an,B int32
var bj,C,ao,D,E,d,ap,bk,bl,i,bm,aq,ar,bn,as,bo int32
var bp,at,au,bq,br,av,bs,aw,F,bt,bu,l,k,bv,S,o int32
var bw,ax,bx,by,bz,bA,ay,bB,bC,bD,bE,bF,bG,bH,bI,bJ int32
var bK,bL,bM,bN,bO,j,bP,az,bQ,aA,bR,bS,bT,bU,aB,bV int32
var w,bW,x,bX,bY,bZ,aC,b0,b1,aD,aE,b2,y,s,aF,b3 int32
var b4,b5,T,b6,b7,b8,aG,b9,aH,ca,aI,cb,cc,cd,U,aJ int32
var ce,cf,cg,ch,ci,cj,ck,cl,cm,cn,co,V,cp,aK,aL,aM int32
var cq,cr,cs,aN,aO,ct,cu,aP,q,cv,cw,cx,cy,cz,cA,cB int32
var cC,cD,cE,G,aQ,cF,cG,cH,cI,cJ,cK,cL,cM,cN,cO,cP int32
var cQ,cR,H,I,J,cS,g,e,f,h,cT,cU,aR,cV,cW,cX int32
var cY,cZ,c0,c1,c2,c3,c4,aS,c5,aT,c6,c7,c8,c9,aU,da int32
var aV,W,db,aW,aX,K int32
var dc,dd,de,df,dg,dh,X,Y,di,dj,dk,dl,Z,dm,dn,aY int64
var do,aZ,a0,dp,dq,aa int64
_,_,_,_,_,_,_,_,_,_,_=cc,cj,cl,cr,cz,cB,cG,cM,cO,cZ,c1
r=0
a1=m.G0
a2=m.G4
if a1-a2<65536{goto r
}
n=m.G0
c=n+ -64
m.G0=c
ab= *_i32(a,uint32(l0))
ac=0
*_i32(a,uint32(c)+32)=ac
*_i32(a,uint32(c)+28)=1
*_i32(a,uint32(c)+24)=ac
dc= *_i64(a,uint32(l0)+168)
*_u32(a,uint32(c)+20)=uint32(dc)
ad= *_i32(a,uint32(l0)+68)
a3= *_i32(a,uint32(ad))
a4= *_i32(a,uint32(a3)+24)
ae=m.T0[a4].(func(*base.Module,int32,int32)int32)(m,ad,n+-24)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if ae!=0{H=ae
I=r
J=r
goto d
}
a6= *_i32(a,uint32(l0)+68)
a7= *_i32(a,uint32(l0))
dd=int64(*_i32(a,uint32(a7)+8))
L=Fn23177(m,a6,dd+1,n+-40)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
b= *_i32(a,uint32(c)+24)
if L!=0{t=L
goto k
}
if b==0{t=L
goto k
}
a9= *_i32(a,uint32(ab)+32)
ba=m.T0[a9].(func(*base.Module,int32,int32,int32,int32)int32)(m,ab,b,0,n+-36)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
t=ba
k:if t!=0{D=t
E=r
goto f
}
bc= *_i32(a,uint32(c)+28)
if bc==0{D=t
E=r
goto f
}
*_i64(a,uint32(l0)+80)=0
N=l0+80
O=base.B2i32(l1==0)
p=r
g:de= *_i64(a,uint32(c)+40)
P=Fn23178(m,l0,l1,de,n+-28,n+-32)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if P!=0{goto s
}
Q= *_i32(a,uint32(l0)+156)
af= *_i32(a,uint32(c)+36)
if af== -1{goto t
}
z=af
u:X= *_i64(a,uint32(N))
if l1|z!=0{goto v
}
Y=base.I64_extend_i32_u(Q)
di= *_i64(a,uint32(l0)+88)
if Y+di!=X{u=z
Z=Y
goto l
}
dj= *_i64(a,uint32(c)+40)
dk= *_i64(a,uint32(l0)+168)
dl=base.I64_div_s(dj-X,dk+8)
ah=base.I32_wrap_i64(dl)
*_i32(a,uint32(c)+36)=ah
u=ah
Z=Y
l:if X!=Z{goto m
}
A= *_i32(a,uint32(c)+32)
ai=Fn22958(m,l0,A)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if ai!=0{H=ai
I=b
J=p
goto d
}
*_i32(a,uint32(l0)+28)=A
bf= *_i32(a,uint32(l0)+160)
if uint32(A)<=uint32(bf){goto m
}
*_i32(a,uint32(l0)+160)=A
m:if u==0{goto g
}
aj=O
v=p
ak=0
w:if aj&1==0{goto x
}
y:an=0
B=Fn23179(m,l0,N,an,1,an)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if B!=0{goto z
}
C=1
ao=ak+C
if ao!=u{aj=C
v=v+C
ak=ao
goto w
}
O=C
p=u+p
goto g
r:base.Wasm_trap_unreachable()
for{}
b:if l1==0{goto n
}
if f==0{goto n
}
cT= *_i32(a,uint32(l0)+188)
*_i32(a,uint32(c)+4)=cT
*_i32(a,uint32(c))=f
Fn22847(m,539,8616253,c)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
n:if e!=0{goto A
}
B:aS=512
c5=int32(*_u8(a,uint32(h)))
if c5!=0{K=aS
goto h
}
aT= *_i32(a,uint32(l0)+64)
c6= *_i32(a,uint32(aT))
c7= *_i32(a,uint32(c6)+48)
c8=m.T0[c7].(func(*base.Module,int32)int32)(m,aT)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
if c8&4096!=0{K=aS
goto h
}
aU= *_i32(a,uint32(l0)+64)
da= *_i32(a,uint32(aU))
aV= *_i32(a,uint32(da)+44)
if aV==0{K=4096
goto h
}
W=m.T0[aV].(func(*base.Module,int32)int32)(m,aU)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
if 65536<=uint32(W){goto C
}
aW=W
D:if W<32{goto E
}
aX=aW
F:K=aX
h: *_i32(a,uint32(l0)+156)=K
m.G0=c- -64
return g
d:cS=int32(*_u8(a,uint32(l0)+12))
*_u8(a,uint32(l0)+19)=uint8(cS)
g=H
e=I
f=J
h=l0+12
goto b
a:return 0
i:ap=Fn23112(m,l0,n+-44,-1)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
bl=int32(*_u8(a,uint32(l0)+12))
*_u8(a,uint32(l0)+19)=uint8(bl)
i=l0+12
if ap!=0{g=ap
e=b
f=d
h=i
goto b
}
bm=int32(*_u8(a,uint32(l0)+17))
if 252<uint32((bm-4)&255){goto e
}
aq= *_i32(a,uint32(l0)+64)
ar= *_i32(a,uint32(aq))
if ar==0{goto o
}
bn= *_i32(a,uint32(ar)+40)
as=m.T0[bn].(func(*base.Module,int32,int32,int32)int32)(m,aq,21,0)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
switch as{case 0,12:goto o
default:g=as
e=b
f=d
h=i
goto b
}
f:if D!=0{H=D
I=b
J=E
goto d
}
d=E
goto i
s:if P==101{d=p
goto i
}
H=P
I=b
J=p
goto d
t:df= *_i64(a,uint32(c)+40)
dg= *_i64(a,uint32(l0)+168)
dh=base.I64_div_s(df-base.I64_extend_i32_u(Q),dg+8)
ag=base.I32_wrap_i64(dh)
*_i32(a,uint32(c)+36)=ag
z=ag
goto u
v:u=z
Z=base.I64_extend_i32_u(Q)
goto l
G:dm= *_i64(a,uint32(c)+40)
*_i64(a,uint32(N))=dm
O=1
p=v
goto g
x:bg= *_i32(a,uint32(l0)+108)
*_i32(a,uint32(l0)+108)=bg+1
al= *_i32(a,uint32(l0)+96)
if al!=0{goto H
}
I:bh= *_i32(a,uint32(l0)+228)
Fn23113(m,bh,0)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
goto y
H:R=al
J: *_i32(a,uint32(R)+20)=1
am= *_i32(a,uint32(R)+48)
if am!=0{R=am
goto J
}
goto I
z:if B==101{goto G
}
if B==522{d=v
goto i
}
D=B
E=v
goto f
e:aw=0
F=Fn22959(m,l0,base.B2i32(b!=aw),aw)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if b==0{g=F
e=b
f=d
h=i
goto b
}
if F!=0{g=F
e=b
f=d
h=i
goto b
}
bu= *_i32(a,uint32(c)+28)
if bu==0{g=F
e=b
f=d
h=i
goto b
}
l= *_i32(a,uint32(l0))
k=0
bv=Fn37997(m,b)
a=m.M
S=bv&1073741823
if uint32(S)<4{g=k
e=b
f=d
h=i
goto b
}
o=S+b
bw=int32(*_u8(a,uint32(o-3)))
if bw!=57{g=k
e=b
f=d
h=i
goto b
}
if uint32(S)<12{g=k
e=b
f=d
h=i
goto b
}
ax=o-12
bx=int32(*_u16(a,uint32(ax)))
by=int32(*_u8(a,uint32(ax+2)))
if bx^27949|(by^106)!=0{g=k
e=b
f=d
h=i
goto b
}
bz=int32(*_u8(a,uint32(o-9)))
bA=int32(*_u8(a,uint32(bz)+uint32(_consts[77])))
if bA&8==0{g=k
e=b
f=d
h=i
goto b
}
ay=8
bB=int32(*_u8(a,uint32(o-ay)))
bC=int32(*_u8(a,uint32(bB)+uint32(_consts[77])))
if bC&ay==0{g=k
e=b
f=d
h=i
goto b
}
bD=int32(*_u8(a,uint32(o-7)))
bE=int32(*_u8(a,uint32(bD)+uint32(_consts[77])))
if bE&8==0{g=k
e=b
f=d
h=i
goto b
}
bF=int32(*_u8(a,uint32(o-6)))
bG=int32(*_u8(a,uint32(bF)+uint32(_consts[77])))
if bG&8==0{g=k
e=b
f=d
h=i
goto b
}
bH=int32(*_u8(a,uint32(o-5)))
bI=int32(*_u8(a,uint32(bH)+uint32(_consts[77])))
if bI&8==0{g=k
e=b
f=d
h=i
goto b
}
bJ=int32(*_u8(a,uint32(o-4)))
bK=int32(*_u8(a,uint32(bJ)+uint32(_consts[77])))
if bK&8==0{g=k
e=b
f=d
h=i
goto b
}
bL=int32(*_u8(a,uint32(o-2)))
bM=int32(*_u8(a,uint32(bL)+uint32(_consts[77])))
if bM&8==0{g=k
e=b
f=d
h=i
goto b
}
bN=int32(*_u8(a,uint32(o-1)))
bO=int32(*_u8(a,uint32(bN)+uint32(_consts[77])))
if bO&8==0{g=k
e=b
f=d
h=i
goto b
}
dn=int64(*_i32(a,uint32(l)+4))
aY=dn<<1
j=Fn22859(m,aY)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
if j==0{goto K
}
az=base.I32_wrap_i64(aY)
if az!=0{goto L
}
M:bQ= *_i32(a,uint32(l)+24)
aA=m.T0[bQ].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l,b,j,16385,0)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
if aA!=0{G=aA
goto j
}
bS= *_i32(a,uint32(l)+4)
bT= *_i32(a,uint32(j))
bU= *_i32(a,uint32(bT)+24)
aB=m.T0[bU].(func(*base.Module,int32,int32)int32)(m,j,n+-8)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
if aB!=0{G=aB
goto j
}
do= *_i64(a,uint32(c)+56)
w=Fn22859(m,do+6)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
if w==0{goto N
}
*_i32(a,uint32(w))=0
x=w+4
bX= *_i32(a,uint32(c)+56)
bY= *_i32(a,uint32(j))
bZ= *_i32(a,uint32(bY)+8)
aC=m.T0[bZ].(func(*base.Module,int32,int32,int32,int64)int32)(m,j,x,bX,0)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
if aC!=0{q=aC
goto c
}
b1= *_i32(a,uint32(c)+56)
aD=0
*_u8(a,uint32(x+b1))=uint8(aD)
aE=1
b2= *_i32(a,uint32(c)+56)
*_u8(a,uint32(x+b2+aE))=uint8(aD)
aZ= *_i64(a,uint32(c)+56)
if 0<aZ{goto O
}
aL=aE
P:aM= *_i32(a,uint32(j))
if aM!=0{goto Q
}
R:aN=0
if aL!=0{q=aN
goto c
}
aO= *_i32(a,uint32(l)+28)
if aO==0{q=aN
goto c
}
ct=m.T0[aO].(func(*base.Module,int32,int32,int32)int32)(m,l,b,0)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
q=ct
c:cv= *(*int32)(unsafe.Add(a,_consts[78]))
if cv!=0{goto S
}
T:cD= *(*int32)(unsafe.Add(a,_consts[79]))
m.T0[cD].(func(*base.Module,int32))(m,w)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
G=q
j:aQ= *_i32(a,uint32(j))
if aQ!=0{goto U
}
V:cI= *(*int32)(unsafe.Add(a,_consts[78]))
if cI!=0{goto W
}
X:cQ= *(*int32)(unsafe.Add(a,_consts[79]))
m.T0[cQ].(func(*base.Module,int32))(m,j)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
g=G
e=b
f=d
h=i
goto b
o:bp=int32(*_u8(a,uint32(l0)+7))
if bp!=0{goto e
}
at=int32(*_u8(a,uint32(l0)+10))
if at==0{goto e
}
au= *_i32(a,uint32(l0)+64)
bq= *_i32(a,uint32(au))
br= *_i32(a,uint32(bq)+20)
av=m.T0[br].(func(*base.Module,int32,int32)int32)(m,au,at)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
if av!=0{g=av
e=b
f=d
h=i
goto b
}
goto e
K:g=7
e=b
f=d
h=i
goto b
L:base.MemoryFill(m,j,int32(0),az)
goto M
N:G=7
goto j
p:q=aP
goto c
O:y=j+bS
s=x
a0=aZ
aF=r
Y:b3= *_i32(a,uint32(l0)+188)
b4=Fn37990(m,s,b3)
a=m.M
if b4!=0{goto Z
}
V=1
aa=a0
aa:cp=Fn37997(m,s)
a=m.M
aK=s+cp&1073741823+1
if base.I64_extend_i32_s(aK-x)<aa{s=aK
a0=aa
aF=V
goto Y
}
aL=base.B2i32(V==0)
goto P
Z:b5= *_i32(a,uint32(l)+32)
T=m.T0[b5].(func(*base.Module,int32,int32,int32,int32)int32)(m,l,s,0,n+-12)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
if T!=0{q=T
goto c
}
b7= *_i32(a,uint32(c)+52)
if b7==0{goto q
}
b8= *_i32(a,uint32(l)+24)
aG=m.T0[b8].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l,s,y,16385,0)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
if aG!=0{aP=aG
goto p
}
dp=int64(*_i32(a,uint32(l)+8))
aH=Fn23177(m,y,dp+1,n+-16)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
aI= *_i32(a,uint32(y))
if aI!=0{goto ab
}
ac:if aH!=0{aP=aH
goto p
}
U= *_i32(a,uint32(c)+48)
if U==0{goto q
}
aJ=U-4
ce=Fn37990(m,U,b)
a=m.M
cf= *(*int32)(unsafe.Add(a,_consts[78]))
if cf!=0{goto ad
}
ae:cn= *(*int32)(unsafe.Add(a,_consts[79]))
m.T0[cn].(func(*base.Module,int32))(m,aJ)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
if ce==0{q=T
goto c
}
q:dq= *_i64(a,uint32(c)+56)
V=aF
aa=dq
goto aa
ab:cb= *_i32(a,uint32(aI)+4)
cc=m.T0[cb].(func(*base.Module,int32)int32)(m,y)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
*_i32(a,uint32(y))=0
goto ac
ad:cg= *(*int32)(unsafe.Add(a,_consts[80]))
ch=m.T0[cg].(func(*base.Module,int32)int32)(m,aJ)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
cj=28166848
ck= *(*int32)(unsafe.Add(a,_consts[81]))
*(*int32)(unsafe.Add(a,_consts[81]))=ck-ch
cl=28166884
cm= *(*int32)(unsafe.Add(a,_consts[82]))
*(*int32)(unsafe.Add(a,_consts[82]))=cm-1
goto ae
Q:cq= *_i32(a,uint32(aM)+4)
cr=m.T0[cq].(func(*base.Module,int32)int32)(m,j)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
*_i32(a,uint32(j))=0
goto R
S:cw= *(*int32)(unsafe.Add(a,_consts[80]))
cx=m.T0[cw].(func(*base.Module,int32)int32)(m,w)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
cz=28166848
cA= *(*int32)(unsafe.Add(a,_consts[81]))
*(*int32)(unsafe.Add(a,_consts[81]))=cA-cx
cB=28166884
cC= *(*int32)(unsafe.Add(a,_consts[82]))
*(*int32)(unsafe.Add(a,_consts[82]))=cC-1
goto T
U:cF= *_i32(a,uint32(aQ)+4)
cG=m.T0[cF].(func(*base.Module,int32)int32)(m,j)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
*_i32(a,uint32(j))=0
goto V
W:cJ= *(*int32)(unsafe.Add(a,_consts[80]))
cK=m.T0[cJ].(func(*base.Module,int32)int32)(m,j)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
cM=28166848
cN= *(*int32)(unsafe.Add(a,_consts[81]))
*(*int32)(unsafe.Add(a,_consts[81]))=cN-cK
cO=28166884
cP= *(*int32)(unsafe.Add(a,_consts[82]))
*(*int32)(unsafe.Add(a,_consts[82]))=cP-1
goto X
A:aR=e-4
cV= *(*int32)(unsafe.Add(a,_consts[78]))
if cV!=0{goto af
}
ag:c3= *(*int32)(unsafe.Add(a,_consts[79]))
m.T0[c3].(func(*base.Module,int32))(m,aR)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
goto B
af:cW= *(*int32)(unsafe.Add(a,_consts[80]))
cX=m.T0[cW].(func(*base.Module,int32)int32)(m,aR)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
cZ=28166848
c0= *(*int32)(unsafe.Add(a,_consts[81]))
*(*int32)(unsafe.Add(a,_consts[81]))=c0-cX
c1=28166884
c2= *(*int32)(unsafe.Add(a,_consts[82]))
*(*int32)(unsafe.Add(a,_consts[82]))=c2-1
goto ag
C:aW=65536
goto D
E:aX=512
goto F
}
func Fn23583(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32){a:=m.M
var o,ap,d,bA,p,b,L,bB,bC,bD,bE,e,bF,bG,bH,bI int32
var u,N,aq,ar,as,O,at,au,P,av,bJ,bK,aw,ax,ay,az int32
var aA,aB,aC,v,bL,bM,Q,R,S,aD,bN,bO,aE,aF,T,bP int32
var bQ,aG,aH,bR,f,q,bS,bT,bU,aI,aJ,aK,r,bV,bW,aL int32
var aM,bX,bY,aN,bZ,k,aO,U,b0,b1,aP,g,b2,V,b3,b4 int32
var b5,b6,s,aQ,aR,aS,W,c,X,w,b7,Y,x,l,aT,aU int32
var b8,y,z,A,b9,ca,cb,Z,aa,aV,aW,ab,aX,aY,cc,aZ int32
var a0,a1,B,cd,ce,C,cf,cg,D,a2,a3,ch,h,ci,cj,ck int32
var cl,cm,cn,a4,E,co,cp,cq,cr,i,cs,ct,ac,ad,cu,n int32
var F,cv,cw,ae,cx,cy,cz,cA,t,a5,cB,a6,G,af,a7,cC int32
var cD,cE,cF,cG,cH,a8,cI,a9,cJ,cK,ag,cL,ba,cM,cN,cO int32
var H,bb,cP,bc,bd,cQ,cR,I,ah,be,bf,ai,bg,bh,bi,aj int32
var bj,cS,cT,bk,bl,bm,bn,bo,bp,bq,J,cU,cV,ak,al,am int32
var br,cW,cX,bs,bt,an,bu,ao,bv,cY,cZ,bw,j,c0,c1,c2 int32
var c3,c4,c5,bx,by,bz,K,c6,c7,c8,c9,da int32
var db int64
_,_,_,_,_=bC,b4,cp,cy,cM
o=0
ap= *_i32(a,uint32(l0)+64)
d=ap-1
*_i32(a,uint32(l0)+64)=d
bA=int32(*_u8(a,uint32(l1)+28))
if bA&128!=0{goto y
}
p=31
z:b= *_i32(a,uint32(l0)+8)
if l9!=0{goto m
}
L= *_i32(a,uint32(b)+108)
bB= *_i32(a,uint32(b)+112)
if bB<=L{goto A
}
*_i32(a,uint32(b)+108)=L+1
bE= *_i32(a,uint32(b)+104)
e=bE+L*20
*_i32(a,uint32(e)+16)=l6
*_i32(a,uint32(e)+12)=l5
*_i32(a,uint32(e)+8)=d
*_i32(a,uint32(e)+4)=l3
bF=0
*_u16(a,uint32(e)+2)=uint16(bF)
*_u8(a,uint32(e))=uint8(p)
bG=253
*_u8(a,uint32(e)+1)=uint8(bG)
m:bH= *_i32(a,uint32(l0))
db= *_i64(a,uint32(bH)+32)
if db&16384==0{goto f
}
bI=int32(*_u8(a,uint32(l1)+43))
if bI!=0{goto f
}
u= *_i32(a,uint32(l1)+60)
N= *_i32(a,uint32(l1))
aq=int32(*_u8(a,uint32(N)))
if aq==0{goto B
}
ar=aq
as=0
O=N+1
C:at=(as+ar&223)* -1640531535
au=int32(*_u8(a,uint32(O)))
if au!=0{ar=au
as=at
O=O+1
goto C
}
P=at
D:av= *_i32(a,uint32(u)+68)
if av!=0{goto E
}
ax=u+60
ay=u- -64
F:az=28167332
aA= *_i32(a,uint32(ax))
if aA==0{T=az
goto g
}
aB=ay
aC=aA
G:v= *_i32(a,uint32(aB))
bL= *_i32(a,uint32(v)+16)
if P!=bL{goto n
}
bM= *_i32(a,uint32(v)+12)
Q=bM
R=N
H:S=int32(*_u8(a,uint32(Q)))
aD=int32(*_u8(a,uint32(R)))
if S==aD{goto I
}
bN=int32(*_u8(a,uint32(S)+uint32(_consts[83])))
bO=int32(*_u8(a,uint32(aD)+uint32(_consts[83])))
if bN!=bO{goto n
}
J:aE=1
Q=Q+aE
R=R+aE
goto H
y:p=28
goto z
A:bC=Fn23044(m,b,p,l3,d,l5,l6)
a=m.M
bD=m.ExcPending
if bD==0{goto m
}
a:return
o:if l2|aH!=0{goto K
}
n=l10
F=o
L:cv=int32(*_u8(a,uint32(l1)+43))
if cv==2{goto h
}
Fn23596(m,l0,l1,l3,l4,0,n)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
ae= *_i32(a,uint32(b)+108)
cx= *_i32(a,uint32(b)+112)
if cx<=ae{goto M
}
*_i32(a,uint32(b)+108)=ae+1
cA= *_i32(a,uint32(b)+104)
t=cA+ae*20
a5=0
*_i32(a,uint32(t)+16)=a5
*_i32(a,uint32(t)+12)=a5
*_i32(a,uint32(t)+8)=l7
*_i32(a,uint32(t)+4)=l3
*_i32(a,uint32(t))=132
N:cB=int32(*_u8(a,uint32(l0)+18))
if cB==0{goto p
}
a6= *_i32(a,uint32(l1))
if a6==0{goto b
}
G=0
O:af=int32(*_u8(a,uint32(G+a6)))
a7=int32(*_u8(a,uint32(G)+uint32(_consts[84])))
if af==a7{goto P
}
cC=int32(*_u8(a,uint32(af)+uint32(_consts[83])))
cD=int32(*_u8(a,uint32(a7)+uint32(_consts[83])))
if cC!=cD{goto b
}
Q:G=G+1
goto O
q:aH=aG
goto o
f:aG=0
goto q
R:if bQ!=0{aG=1
goto q
}
goto f
B:P=0
goto D
E:bJ= *_i32(a,uint32(u)+56)
bK=base.I32_rem_u_s(P,bJ)
aw=av+bK<<3
ax=aw
ay=aw+4
goto F
g:bP= *_i32(a,uint32(T)+8)
if bP!=0{goto S
}
bQ= *_i32(a,uint32(l1)+48)
goto R
T:T=az
goto g
n:aF=aC-1
if aF!=0{aB=v
aC=aF
goto G
}
goto T
I:if S!=0{goto J
}
T=v
goto g
S:aH=1
goto o
K:bR=int32(*_u8(a,uint32(l1)+43))
if bR==2{goto U
}
if l2==0{U=o
goto r
}
f=l2
q=o
V:bS=int32(*_u8(a,uint32(f)+8))
if bS!=129{k=q
goto c
}
bT=int32(*_u8(a,uint32(f)+9))
if bT&3==0{k=q
goto c
}
bU=int32(*_u8(a,uint32(f)+10))
if bU!=0{k= -1
goto c
}
aI= *_i32(a,uint32(l0)+120)
if aI!=0{goto W
}
aJ=l0
X:aK= *_i32(a,uint32(aJ)+128)
if aK!=0{goto Y
}
Z:aM=Fn23770(m,l0,f,l1,l8)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
bY= *_i32(a,uint32(l0))
*_i32(a,uint32(bY)+68)= -1
if aM!=0{aN=aM
goto s
}
k=q
c:aO= *_i32(a,uint32(f)+32)
if aO!=0{f=aO
q=k
goto V
}
U=k
r:b0=Fn23590(m,l0,l1)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
aP= *_i32(a,uint32(l0)+48)
g=aP+1
b2=int32(*_i16(a,uint32(l1)+34))
*_i32(a,uint32(l0)+48)=g+b2
V= *_i32(a,uint32(b)+108)
b3= *_i32(a,uint32(b)+112)
if b3<=V{goto aa
}
*_i32(a,uint32(b)+108)=V+1
b6= *_i32(a,uint32(b)+104)
s=b6+V*20
aQ=0
*_i32(a,uint32(s)+16)=aQ
*_i32(a,uint32(s)+12)=aQ
*_i32(a,uint32(s)+8)=g
*_i32(a,uint32(s)+4)=l5
*_i32(a,uint32(s))=82
ab:aR=int32(*_i16(a,uint32(l1)+34))
if 0<aR{goto ac
}
ad:if l2==0{ac=l10
goto t
}
ch= *_i32(a,uint32(b)+108)
h=l2
ae:ci=int32(*_u8(a,uint32(h)+8))
if ci!=129{goto d
}
cj=int32(*_u8(a,uint32(h)+9))
if cj!=1{goto d
}
ck=int32(*_u8(a,uint32(h)+10))
if ck==0{goto af
}
cm= *_i32(a,uint32(l0)+120)
if cm!=0{goto d
}
Fn23772(m,l0,h,l1,g)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
d:a4= *_i32(a,uint32(h)+32)
if a4!=0{h=a4
goto ae
}
E= *_i32(a,uint32(b)+108)
if E<=ch{ac=l10
goto t
}
co= *_i32(a,uint32(b)+112)
if co<=E{goto ag
}
*_i32(a,uint32(b)+108)=E+1
cr= *_i32(a,uint32(b)+104)
i=cr+E*20
*_i32(a,uint32(i)+16)=l6
*_i32(a,uint32(i)+12)=l5
*_i32(a,uint32(i)+8)=d
*_i32(a,uint32(i)+4)=l3
cs=0
*_u16(a,uint32(i)+2)=uint16(cs)
*_u8(a,uint32(i))=uint8(p)
ct=253
*_u8(a,uint32(i)+1)=uint8(ct)
ah:ac= -1
t:ad=0
Fn23595(m,l0,l1,g,ad,ad,ad)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
n=ac
F=g
goto L
U:U= -1
goto r
s:bZ= *_i32(a,uint32(aN)+16)
k=bZ|q
goto c
W:aJ=aI
goto X
Y:r=aK
ai:bV= *_i32(a,uint32(r))
if f==bV{goto aj
}
ak:aL= *_i32(a,uint32(r)+4)
if aL!=0{r=aL
goto ai
}
goto Z
aj:bW= *_i32(a,uint32(r)+12)
if bW==l8{aN=r
goto s
}
goto ak
aa:b4=Fn23055(m,b,82,l5,g,0)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
goto ab
ac:aS=b0|U
W=aR
c=o
X=o
al:if aS!= -1{goto am
}
an:w=base.I32_extend16_s(c)
if w<0{C=w
goto i
}
b7= *_i32(a,uint32(l1)+28)
if b7&32==0{C=w
goto i
}
Y= *_i32(a,uint32(l1)+4)
if c&65535==0{goto ao
}
x=0
if 3<=uint32(c-1){goto ap
}
aV=x
aW=x
aq:ab=Y+aW*12+10
aX=aV
aY=X&3
ar:cc=int32(*_u16(a,uint32(ab)))
aZ=1
a0=int32(uint32(cc^-1)>>5)&aZ+aX
a1=aY-aZ
if a1!=0{ab=ab+12
aX=a0
aY=a1
goto ar
}
B=a0
u:cd=int32(*_u8(a,uint32(Y+w*12)+10))
if cd&32==0{goto as
}
ce=int32(*_u16(a,uint32(l1)+36))
C=ce+(c-B)
i:Fn23579(m,b,l1,l3,c,aP+2+base.I32_extend16_s(C))
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
cg=int32(*_u16(a,uint32(l1)+34))
D=cg
v:a2=1
a3=c+a2
if a3<base.I32_extend16_s(D){W=D
c=a3
X=X+a2
goto al
}
goto ad
am:if 31<uint32(c){D=W
goto v
}
if int32(uint32(aS)>>(uint(c)%32))&1==0{D=W
goto v
}
goto an
ao:B=0
goto u
ap:l=Y+46
aT=x
aU=x
at:b8=int32(*_u16(a,uint32(l-36)))
y= -1
z=5
A=1
b9=int32(*_u16(a,uint32(l-24)))
ca=int32(*_u16(a,uint32(l-12)))
cb=int32(*_u16(a,uint32(l)))
Z=int32(uint32(b8^y)>>(uint(z)%32))&A+aT+int32(uint32(b9^y)>>(uint(z)%32))&A+int32(uint32(ca^y)>>(uint(z)%32))&A+int32(uint32(cb^y)>>(uint(z)%32))&A
aa=aU+4
if c&2147450876!=aa{l=l+48
aT=Z
aU=aa
goto at
}
if c&3==0{B=Z
goto u
}
aV=Z
aW=aa
goto aq
as:C=B
goto i
af:Fn23771(m,l0,h,l1,g,l8,d)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
goto d
ag:cp=Fn23044(m,b,p,l3,d,l5,l6)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
goto ah
h:cQ= *_i32(a,uint32(l0))
cR=int32(*_u8(a,uint32(cQ)+33))
if cR&64==0{goto j
}
I= *_i32(a,uint32(l1)+60)
ah= *_i32(a,uint32(l1))
be=int32(*_u8(a,uint32(ah)))
if be==0{goto au
}
bf=be
ai=ah+1
bg=0
av:bh=(bg+bf&223)* -1640531535
bi=int32(*_u8(a,uint32(ai)))
if bi!=0{bf=bi
ai=ai+1
bg=bh
goto av
}
aj=bh
aw:bj= *_i32(a,uint32(I)+68)
if bj!=0{goto ax
}
bl=I+60
bm=I- -64
ay:bn=28167332
bo= *_i32(a,uint32(bl))
if bo==0{an=bn
goto k
}
bp=bm
bq=bo
az:J= *_i32(a,uint32(bp))
cU= *_i32(a,uint32(J)+16)
if aj!=cU{goto w
}
cV= *_i32(a,uint32(J)+12)
ak=cV
al=ah
aA:am=int32(*_u8(a,uint32(ak)))
br=int32(*_u8(a,uint32(al)))
if am==br{goto aB
}
cW=int32(*_u8(a,uint32(am)+uint32(_consts[83])))
cX=int32(*_u8(a,uint32(br)+uint32(_consts[83])))
if cW!=cX{goto w
}
aC:bs=1
ak=ak+bs
al=al+bs
goto aA
M:cy=Fn23055(m,b,132,l3,l7,0)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
goto N
b:if l9==0{goto x
}
a9= *_i32(a,uint32(b)+108)
if a9<=0{goto x
}
cJ= *_i32(a,uint32(b)+104)
cK=4
*_u16(a,uint32(cJ+a9*20-18))=uint16(cK)
x:if n<0{goto l
}
if l3==n{goto l
}
ag= *_i32(a,uint32(b)+108)
cL= *_i32(a,uint32(b)+112)
if cL<=ag{goto aD
}
*_i32(a,uint32(b)+108)=ag+1
cO= *_i32(a,uint32(b)+104)
H=cO+ag*20
*_i32(a,uint32(H)+16)=0
*_i64(a,uint32(H)+8)=0
*_i32(a,uint32(H)+4)=n
*_i32(a,uint32(H))=132
l:bb= *_i32(a,uint32(b)+108)
if bb<=0{goto h
}
cP= *_i32(a,uint32(b)+104)
bc=2
if l9==bc{goto aE
}
bd=0
aF: *_u16(a,uint32(cP+bb*20-18))=uint16(bd)
goto h
p:cE= *_i32(a,uint32(b))
cF=int32(*_u8(a,uint32(cE)+87))
if cF!=0{goto b
}
cG= *_i32(a,uint32(b)+104)
cH= *_i32(a,uint32(b)+108)
a8=cG+cH*20
*_i32(a,uint32(a8-4))=l1
cI=251
*_u8(a,uint32(a8-19))=uint8(cI)
goto b
P:if af!=0{goto Q
}
goto p
aD:ba=0
cM=Fn23055(m,b,132,n,ba,ba)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
goto l
aE:bd=bc
goto aF
j:if l2!=0{goto aG
}
aH:by=0
bz=by-ap
K= *_i32(a,uint32(b)+12)
c6= *_i32(a,uint32(K)+64)
c7= *_i32(a,uint32(K)+68)
if c6+c7<by{goto aI
}
c9= *_i32(a,uint32(K)+72)
da= *_i32(a,uint32(b)+108)
*_i32(a,uint32(c9+bz<<2))=da
return
au:aj=0
goto aw
ax:cS= *_i32(a,uint32(I)+56)
cT=base.I32_rem_u_s(aj,cS)
bk=bj+cT<<3
bl=bk
bm=bk+4
goto ay
k:bu= *_i32(a,uint32(an)+8)
if bu==0{goto j
}
ao=bu
aJ:bv=Fn23773(m,l0,l1,ao,0)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
if bv!=0{goto aK
}
aL:bw= *_i32(a,uint32(ao)+12)
if bw!=0{ao=bw
goto aJ
}
goto j
aM:an=bn
goto k
w:bt=bq-1
if bt!=0{bp=J
bq=bt
goto az
}
goto aM
aB:if am!=0{goto aC
}
an=J
goto k
aK:Fn23771(m,l0,bv,l1,F,2,0)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
goto aL
aG:j=l2
aN:c0=int32(*_u8(a,uint32(j)+8))
if c0!=129{goto e
}
c1=int32(*_u8(a,uint32(j)+9))
if c1!=2{goto e
}
c2=int32(*_u8(a,uint32(j)+10))
if c2==0{goto aO
}
c4= *_i32(a,uint32(l0)+120)
if c4!=0{goto e
}
Fn23772(m,l0,j,l1,F)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
e:bx= *_i32(a,uint32(j)+32)
if bx!=0{j=bx
goto aN
}
goto aH
aO:Fn23771(m,l0,j,l1,F,l8,d)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
goto e
aI:Fn23618(m,K,b,bz)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
return
}
func Fn24178(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var e,E,aw,bN,bO,k,ax,bP,n,ay,bQ,o,az,bR int64
var bS,d5,d6,d7,d8,W,bT,bU,aA,aB,bV,X,F,d9,bW,ea int32
var bX,eb,bY,ec,aC,bZ,b0,b1,b2,b3,aD,aE,b4,ed,b5,b6 int32
var b7,Y,aF,aG,G,aH,aI,b8,l,ee,ef,aJ,aK,aL,b9,ca int32
var cb,aM,cc,aN,cd,eg,ce,eh,ei,aO,Z,ej,aP,cf,aQ,cg int32
var v,ek,w,ch,ci,cj,aR,aS,aa,el,ab,ck,em,cl,en,cm int32
var eo,aT,aU,cn,co,aV,aW,cp,ep,cq,cr,cs,aX,eq,ct,er int32
var cu,es,et,eu,ev,ew,ex,ey,ez,eA,eB,cv,cw,aY,aZ,cx int32
var ac,H,eC,cy,eD,cz,eE,cA,eF,a0,cB,cC,cD,cE,cF,a1 int32
var a2,cG,eG,cH,cI,cJ,ad,eH,cK,cL,eI,eJ,cM,cN,a3,c int32
var eK,cO,eL,eM,cP,eN,cQ,eO,f,cR,eP,eQ,eR,I,J,a4 int32
var ae,eS,a5,a6,eT,eU,cS,cT,z,a7,af,cU,eV,cV,cW,eW int32
var eX,eY,cX,ag,cY,cZ,a8,a9,c0,eZ,ba,c1,bb,q,e0,e1 int32
var e2,e3,e4,e5,e6,e7,c2,bc,e8,ah,c3,c4,c5,c6,c7,c8 int32
var e9,fa,c9,K,fb,fc,bd,da,fd,b,be,bf,L,x,fe,ff int32
var db,dc,fg,fh,fi,N,r,dd,bg,de,fj,fk,df,fl,dg,fm int32
var fn,dh,O,di,fo,g,dj,fp,fq,fr,P,Q,bh,ai,fs,bi int32
var bj,ft,fu,dk,dl,A,bk,aj,dm,fv,dn,do,fw,fx,fy,dp int32
var ak,dq,dr,bl,bm,ds,fz,bn,dt,bo,s,fA,fB,fC,fD,fE int32
var fF,fG,fH,du,bp,fI,al,dv,dw,dx,dy,dz,dA,dB,dC,bq int32
var dD,br,R,h,am,an,d,p,ao,dE,fJ,fK,bs,fL,i,fM int32
var fN,fO,S,T,bt,ap,fP,bu,bv,fQ,fR,dF,dG,B,bw,aq int32
var dH,fS,dI,dJ,fT,fU,fV,dK,ar,dL,dM,bx,by,dN,fW,bz int32
var dO,bA,t,fX,fY,fZ,f0,f1,f2,f3,f4,dP,bB,f5,dQ,bC int32
var f6,bD,dR,j,f7,C,f8,f9,ga,U,V,bE,as,gb,bF,bG int32
var gc,gd,dS,dT,D,bH,at,dU,ge,dV,dW,gf,gg,gh,dX,au int32
var dY,dZ,bI,bJ,d0,gi,bK,d1,bL,u,gj,gk,gl,gm,gn,gp int32
var gq,gr,d2,bM,gs,d3,av,d4,gt,y,gu int32
_,_,_=ew,ey,fk
e=l1
bS=l4
d5=m.G0
d6=m.G4
if d5-d6<65536{goto p
}
d7=m.G0
m.G0=d7-32
d8= *_i32(a,uint32(l0))
W= *_i32(a,uint32(l0)+12)
if l6<=0{goto q
}
bT=l6&3
bU=13
if 4<=uint32(l6){goto r
}
b2=bU
b3=l6
s:aD=b2
aE=l5+b3-1
b4=bT
t:ed=int32(*_u8(a,uint32(aE)))
b5=ed^aD<<3^aD
b6=1
b7=b4-b6
if b7!=0{aD=b5
aE=aE-b6
b4=b7
goto t
}
Y=b5
f:aF=base.B2i32(d8!=0)
aG=l6+1
G= *_i32(a,uint32(l0)+20)
aH=bS&255
aI=base.I32_rem_u_s(aH^Y<<3^Y,W)
b8= *_i32(a,uint32(G+aI<<2))
if b8!=0{goto u
}
v:eg= *_i32(a,uint32(l0)+8)
if W<=eg<<1{goto w
}
cK=aI
x:cL=7
eI=Fn22857(m)
a=m.M
eJ=m.ExcPending
if eJ!=0{goto a
}
if eI!=0{y=cL
goto b
}
cM=128
cN=l6+106
if uint32(cN)<=uint32(cM){goto y
}
a3=cN
z:c=Fn22859(m,base.I64_extend_i32_u(a3))
a=m.M
eK=m.ExcPending
if eK!=0{goto a
}
if c==0{y=cL
goto b
}
cO=l6+41
E=0
*_i64(a,uint32(c)+8)=E
*_i64(a,uint32(c)+32)=E
*_i64(a,uint32(c)+24)=E
*_i64(a,uint32(c)+16)=E
*_i64(a,uint32(c))=E
*_u8(a,uint32(c)+40)=uint8(bS)
*_i32(a,uint32(c)+8)=a3
if l6!=0{goto A
}
B: *_i32(a,uint32(c)+20)=aG
eL=0
*_u8(a,uint32(c+40+aG))=uint8(eL)
eM= *_i32(a,uint32(l0)+20)
cP=eM+cK<<2
eN= *_i32(a,uint32(cP))
*_i32(a,uint32(c))=eN
*_i32(a,uint32(c)+16)=cO
cQ=1
eO= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=eO+cQ
*_i32(a,uint32(cP))=c
f=cO+c
if uint64(e)<=127{goto C
}
if uint64(e)<=16383{goto D
}
if uint64(e)<=72057594037927935{goto E
}
*_u8(a,uint32(f)+8)=uint8(e)
bb=base.I32_wrap_i64(e)
q=128
e0=int32(uint32(bb)>>8)|q
*_u8(a,uint32(f)+7)=uint8(e0)
e1=int32(uint32(bb)>>15)|q
*_u8(a,uint32(f)+6)=uint8(e1)
e2=int32(uint32(bb)>>22)|q
*_u8(a,uint32(f)+5)=uint8(e2)
e3=base.I32_wrap_i64(int64(uint64(e)>>29))|q
*_u8(a,uint32(f)+4)=uint8(e3)
e4=base.I32_wrap_i64(int64(uint64(e)>>36))|q
*_u8(a,uint32(f)+3)=uint8(e4)
e5=base.I32_wrap_i64(int64(uint64(e)>>43))|q
*_u8(a,uint32(f)+2)=uint8(e5)
e6=base.I32_wrap_i64(int64(uint64(e)>>50))|q
*_u8(a,uint32(f)+1)=uint8(e6)
e7=base.I32_wrap_i64(int64(uint64(e)>>57))|q
*_u8(a,uint32(f))=uint8(e7)
c2=9
F:bc=c2
g: *_i64(a,uint32(c)+32)=e
e8= *_i32(a,uint32(c)+16)
ah=e8+bc
*_i32(a,uint32(c)+16)=ah
*_i32(a,uint32(c)+12)=ah
c3=0
c4= *_i32(a,uint32(l0))
if c4==1{R=l0
h=l2
am=l3
an=c3
d=c
p=ah
ao=aF
goto d
}
if c4!=0{goto G
}
c5=0
H: *_u16(a,uint32(c)+26)=uint16(c5)
dz=l0
dA=l2
dB=l3
dC=c3
bq=c
dD=aF
br=ah+1
I: *_i32(a,uint32(bq)+16)=br
R=dz
h=dA
am=dB
an=dC
d=bq
p=br
ao=dD
d:if 0<=h{goto J
}
f6=1
*_u8(a,uint32(d)+24)=uint8(f6)
av=p
e:d4= *_i32(a,uint32(R)+4)
gt= *_i32(a,uint32(d4))
*_i32(a,uint32(d4))=gt+(an+av)
y=0
b:gu=m.G0
m.G0=gu+32
return y
p:base.Wasm_trap_unreachable()
for{}
q:Y=13
goto f
r:aA=bU
aB=l6
bV=l6&2147483644
K:X=aB+(l5-4)
F=3
d9=int32(*_u8(a,uint32(X+F)))
bW=d9^aA<<(uint(F)%32)^aA
ea=int32(*_u8(a,uint32(X+2)))
bX=bW<<(uint(F)%32)^ea^bW
eb=int32(*_u8(a,uint32(X+1)))
bY=bX<<(uint(F)%32)^eb^bX
ec=int32(*_u8(a,uint32(X)))
aC=bY<<(uint(F)%32)^ec^bY
bZ=4
b0=aB-bZ
b1=bV-bZ
if b1!=0{aA=aC
aB=b0
bV=b1
goto K
}
if bT==0{Y=aC
goto f
}
b2=aC
b3=b0
goto s
L:c6= *_i32(a,uint32(l)+8)
c7= *_i32(a,uint32(l)+16)
if 21<c6-c7{goto M
}
c8=7
e9=Fn22857(m)
a=m.M
fa=m.ExcPending
if fa!=0{goto a
}
if e9!=0{y=c8
goto b
}
c9=c6<<1
K=Fn22861(m,l,base.I64_extend_i32_s(c9))
a=m.M
fb=m.ExcPending
if fb!=0{goto a
}
if K==0{y=c8
goto b
}
*_i32(a,uint32(K)+8)=c9
fc= *_i32(a,uint32(l0)+20)
bd=fc+aI<<2
N:da= *_i32(a,uint32(bd))
if da!=l{bd=da
goto N
}
*_i32(a,uint32(bd))=K
fd= *_i32(a,uint32(K)+16)
b=K
be=fd
O:bf=0-be
bO= *_i64(a,uint32(b)+32)
if e==bO{R=l0
h=l2
am=l3
an=bf
d=b
p=be
ao=aF
goto d
}
L= *_i32(a,uint32(b)+12)
if L==0{goto P
}
x= *_i32(a,uint32(b)+16)
fe= *_i32(a,uint32(l0))
if fe==1{goto Q
}
fi=int32(*_u8(a,uint32(b)+24))
N=x+(L^ -1)
r=fi+N<<1
if r<=127{goto R
}
if 16384<=uint32(r){goto S
}
if N!=0{goto T
}
U:fl= *_i32(a,uint32(b)+12)
dg=b+fl
fm=r&127
*_u8(a,uint32(dg)+1)=uint8(fm)
fn=int32(uint32(r)>>7)|128
*_u8(a,uint32(dg))=uint8(fn)
dh=2
V:O=x+dh-1
c:di=0
*_u16(a,uint32(b)+24)=uint16(di)
*_i32(a,uint32(b)+12)=di
*_i32(a,uint32(b)+16)=O
P:fo= *_i32(a,uint32(b)+16)
g=b+fo
k=e-bO
if uint64(k)<=127{goto W
}
if uint64(k)<=16383{goto X
}
if uint64(k)<=72057594037927935{goto Y
}
*_u8(a,uint32(g)+8)=uint8(k)
bo=base.I32_wrap_i64(k)
s=128
fA=int32(uint32(bo)>>8)|s
*_u8(a,uint32(g)+7)=uint8(fA)
fB=int32(uint32(bo)>>15)|s
*_u8(a,uint32(g)+6)=uint8(fB)
fC=int32(uint32(bo)>>22)|s
*_u8(a,uint32(g)+5)=uint8(fC)
fD=base.I32_wrap_i64(int64(uint64(k)>>29))|s
*_u8(a,uint32(g)+4)=uint8(fD)
fE=base.I32_wrap_i64(int64(uint64(k)>>36))|s
*_u8(a,uint32(g)+3)=uint8(fE)
fF=base.I32_wrap_i64(int64(uint64(k)>>43))|s
*_u8(a,uint32(g)+2)=uint8(fF)
fG=base.I32_wrap_i64(int64(uint64(k)>>50))|s
*_u8(a,uint32(g)+1)=uint8(fG)
fH=base.I32_wrap_i64(int64(uint64(k)>>57))|s
*_u8(a,uint32(g))=uint8(fH)
du=9
Z:bp=du
h: *_i64(a,uint32(b)+32)=e
fI= *_i32(a,uint32(b)+16)
al=fI+bp
*_i32(a,uint32(b)+16)=al
*_i32(a,uint32(b)+12)=al
dv=0
dw= *_i32(a,uint32(l0))
if dw==1{R=l0
h=l2
am=l3
an=bf
d=b
p=al
ao=dv
goto d
}
dx=0
*_i32(a,uint32(b)+28)=dx
if dw!=0{goto aa
}
dy=dx
ab: *_u16(a,uint32(b)+26)=uint16(dy)
dz=l0
dA=l2
dB=l3
dC=bf
bq=b
dD=dv
br=al+1
goto I
u:l=b8
ac:ee=int32(*_u8(a,uint32(l)+40))
if ee!=aH{goto i
}
ef= *_i32(a,uint32(l)+20)
if ef!=aG{goto i
}
aJ=0
if l6==aJ{aN=aJ
goto j
}
aK=l+41
aL=l5
b9=l6
ad:ca=int32(*_u8(a,uint32(aK)))
cb=int32(*_u8(a,uint32(aL)))
if ca==cb{goto ae
}
aN=ca-cb
j:if aN==0{goto L
}
i:cd= *_i32(a,uint32(l))
if cd!=0{l=cd
goto ac
}
goto v
ae:aM=1
cc=b9-aM
if cc!=0{aK=aK+aM
aL=aL+aM
b9=cc
goto ad
}
aN=aJ
goto j
w:ce=7
eh=Fn22857(m)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
if eh!=0{y=ce
goto b
}
aO=W<<3
Z=Fn22859(m,base.I64_extend_i32_u(aO))
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
if Z==0{y=ce
goto b
}
if aO!=0{goto af
}
ag:aP=W<<1
cf= *_i32(a,uint32(l0)+12)
if 0<cf{goto ah
}
if G==0{goto ai
}
aj:es= *(*int32)(unsafe.Add(a,_consts[78]))
if es!=0{goto ak
}
al:eA= *(*int32)(unsafe.Add(a,_consts[79]))
m.T0[eA].(func(*base.Module,int32))(m,G)
a=m.M
eB=m.ExcPending
if eB!=0{goto a
}
ai: *_i32(a,uint32(l0)+20)=Z
*_i32(a,uint32(l0)+12)=aP
if l6<=0{goto am
}
cv=l6&3
cw=13
if 4<=uint32(l6){goto an
}
cE=cw
cF=l6
ao:a1=cE
a2=l5+cF-1
cG=cv
ap:eG=int32(*_u8(a,uint32(a2)))
cH=eG^a1<<3^a1
cI=1
cJ=cG-cI
if cJ!=0{a1=cH
a2=a2-cI
cG=cJ
goto ap
}
ad=cH
k:eH=base.I32_rem_u_s(ad<<3^aH^ad,aP)
cK=eH
goto x
a:return 0
af:base.MemoryFill(m,Z,int32(0),aO)
goto ag
ah:aQ=0
aq:cg=G+aQ<<2
ar:v= *_i32(a,uint32(cg))
if v!=0{goto as
}
cu=aQ+1
if cu!=cf{aQ=cu
goto aq
}
goto aj
as:ek= *_i32(a,uint32(v))
*_i32(a,uint32(cg))=ek
w= *_i32(a,uint32(v)+20)
if w<=0{goto at
}
ch=w&3
ci=13
if 4<=uint32(w){goto au
}
cn=ci
co=w
av:aV=cn
aW=co+v+39
cp=ch
aw:ep=int32(*_u8(a,uint32(aW)))
cq=ep^aV<<3^aV
cr=1
cs=cp-cr
if cs!=0{aV=cq
aW=aW-cr
cp=cs
goto aw
}
aX=cq
l:eq=base.I32_rem_u_s(aX,aP)
ct=Z+eq<<2
er= *_i32(a,uint32(ct))
*_i32(a,uint32(v))=er
*_i32(a,uint32(ct))=v
goto ar
at:aX=13
goto l
au:cj=0
aR=ci
aS=cj
ax:aa=aS+(v+w)
el=int32(*_u8(a,uint32(aa+39)))
ab=3
ck=el^aR<<(uint(ab)%32)^aR
em=int32(*_u8(a,uint32(aa+38)))
cl=ck<<(uint(ab)%32)^em^ck
en=int32(*_u8(a,uint32(aa+37)))
cm=cl<<(uint(ab)%32)^en^cl
eo=int32(*_u8(a,uint32(aa+36)))
aT=cm<<(uint(ab)%32)^eo^cm
aU=aS-4
if cj-w&2147483644!=aU{aR=aT
aS=aU
goto ax
}
if ch==0{aX=aT
goto l
}
cn=aT
co=aU+w
goto av
ak:et= *(*int32)(unsafe.Add(a,_consts[80]))
eu=m.T0[et].(func(*base.Module,int32)int32)(m,G)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
ew=28166848
ex= *(*int32)(unsafe.Add(a,_consts[81]))
*(*int32)(unsafe.Add(a,_consts[81]))=ex-eu
ey=28166884
ez= *(*int32)(unsafe.Add(a,_consts[82]))
*(*int32)(unsafe.Add(a,_consts[82]))=ez-1
goto al
am:ad=13
goto k
an:aY=cw
aZ=l6
cx=l6&2147483644
ay:ac=aZ+(l5-4)
H=3
eC=int32(*_u8(a,uint32(ac+H)))
cy=eC^aY<<(uint(H)%32)^aY
eD=int32(*_u8(a,uint32(ac+2)))
cz=cy<<(uint(H)%32)^eD^cy
eE=int32(*_u8(a,uint32(ac+1)))
cA=cz<<(uint(H)%32)^eE^cz
eF=int32(*_u8(a,uint32(ac)))
a0=cA<<(uint(H)%32)^eF^cA
cB=4
cC=aZ-cB
cD=cx-cB
if cD!=0{aY=a0
aZ=cC
cx=cD
goto ay
}
if cv==0{ad=a0
goto k
}
cE=a0
cF=cC
goto ao
y:a3=cM
goto z
A:base.MemoryCopy(m,c+41,l5,l6)
goto B
C: *_u8(a,uint32(f))=uint8(e)
bc=cQ
goto g
D:cR=base.I32_wrap_i64(e)
eP=cR&127
*_u8(a,uint32(f)+1)=uint8(eP)
eQ=int32(uint32(cR)>>7)|128
*_u8(a,uint32(f))=uint8(eQ)
bc=2
goto g
E:eR=m.G0
I=eR-16
aw=e
J=1
a4=I+3
ae=0
az:eS=base.I32_wrap_i64(aw)|128
*_u8(a,uint32(ae+(I+6)))=uint8(eS)
a5=1
a6=ae+a5
bN=int64(uint64(aw)>>7)
if bN!=0{aw=bN
J=J+a5
a4=a4+a5
ae=a6
goto az
}
eT=int32(*_u8(a,uint32(I)+6))
eU=eT&127
*_u8(a,uint32(I)+6)=uint8(eU)
cS=J&3
cT=0
if 4<=uint32(J){goto aA
}
cY=ae
cZ=cT
aB:a8=f+cZ
a9=I+6+cY
c0=cS
aC:eZ=int32(*_u8(a,uint32(a9)))
*_u8(a,uint32(a8))=uint8(eZ)
ba=1
c1=c0-ba
if c1!=0{a8=a8+ba
a9=a9-ba
c0=c1
goto aC
}
aD:c2=a6
goto F
aA:z=a4
a7=cT
aE:af=f+a7
cU=3
eV=int32(*_u8(a,uint32(z+cU)))
*_u8(a,uint32(af))=uint8(eV)
cV=1
cW=2
eW=int32(*_u8(a,uint32(z+cW)))
*_u8(a,uint32(af+cV))=uint8(eW)
eX=int32(*_u8(a,uint32(z+cV)))
*_u8(a,uint32(af+cW))=uint8(eX)
eY=int32(*_u8(a,uint32(z)))
*_u8(a,uint32(af+cU))=uint8(eY)
cX=4
ag=a7+cX
if J&-4!=ag{z=z-cX
a7=ag
goto aE
}
if cS==0{goto aD
}
cY=ag^ -1+a6
cZ=ag
goto aB
G:c5= -1
goto H
M:b=l
be=c7
goto O
Q:ff=int32(*_u8(a,uint32(b)+24))
if ff==0{O=x
goto c
}
db=0
*_u8(a,uint32(x+b))=uint8(db)
dc=x+1
fg=int32(*_u8(a,uint32(b)+25))
if fg!=db{fh=0
*_u8(a,uint32(dc+b))=uint8(fh)
O=x+2
goto c
}
O=dc
goto c
R: *_u8(a,uint32(L+b))=uint8(r)
O=x
goto c
S:if uint32(r)<268435456{goto aF
}
dd=5
aG:if uint32(r)<2097152{goto aH
}
bg=dd
aI:if N!=0{goto aJ
}
aK:fj= *_i32(a,uint32(b)+12)
fk=Fn23282(m,b+fj,base.I64_extend_i32_u(r))
a=m.M
dh=bg
goto V
aF:dd=4
goto aG
aH:bg=3
goto aI
aJ:de=L+b
base.MemoryCopy(m,de+bg,de+1,N)
goto aK
T:df=L+b
base.MemoryCopy(m,df+2,df+1,N)
goto U
W: *_u8(a,uint32(g))=uint8(k)
bp=1
goto h
X:dj=base.I32_wrap_i64(k)
fp=dj&127
*_u8(a,uint32(g)+1)=uint8(fp)
fq=int32(uint32(dj)>>7)|128
*_u8(a,uint32(g))=uint8(fq)
bp=2
goto h
Y:fr=m.G0
P=fr-16
ax=k
Q=1
bh=P+3
ai=0
aL:fs=base.I32_wrap_i64(ax)|128
*_u8(a,uint32(ai+(P+6)))=uint8(fs)
bi=1
bj=ai+bi
bP=int64(uint64(ax)>>7)
if bP!=0{ax=bP
Q=Q+bi
bh=bh+bi
ai=bj
goto aL
}
ft=int32(*_u8(a,uint32(P)+6))
fu=ft&127
*_u8(a,uint32(P)+6)=uint8(fu)
dk=Q&3
dl=0
if 4<=uint32(Q){goto aM
}
dq=ai
dr=dl
aN:bl=g+dr
bm=P+6+dq
ds=dk
aO:fz=int32(*_u8(a,uint32(bm)))
*_u8(a,uint32(bl))=uint8(fz)
bn=1
dt=ds-bn
if dt!=0{bl=bl+bn
bm=bm-bn
ds=dt
goto aO
}
aP:du=bj
goto Z
aM:A=bh
bk=dl
aQ:aj=g+bk
dm=3
fv=int32(*_u8(a,uint32(A+dm)))
*_u8(a,uint32(aj))=uint8(fv)
dn=1
do=2
fw=int32(*_u8(a,uint32(A+do)))
*_u8(a,uint32(aj+dn))=uint8(fw)
fx=int32(*_u8(a,uint32(A+dn)))
*_u8(a,uint32(aj+do))=uint8(fx)
fy=int32(*_u8(a,uint32(A)))
*_u8(a,uint32(aj+dm))=uint8(fy)
dp=4
ak=bk+dp
if Q&-4!=ak{A=A-dp
bk=ak
goto aQ
}
if dk==0{goto aP
}
dq=ak^ -1+bj
dr=ak
goto aN
aa:dy= -1
goto ab
m:j=d+dR
f7= *_i32(a,uint32(d)+28)
C=bD-f7+2
if uint32(C)<=127{goto aR
}
if uint32(C)<=16383{goto aS
}
o=base.I64_extend_i32_s(C)
if uint64(o)<=72057594037927935{goto aT
}
*_u8(a,uint32(j)+8)=uint8(o)
bL=base.I32_wrap_i64(o)
u=128
gj=int32(uint32(bL)>>8)|u
*_u8(a,uint32(j)+7)=uint8(gj)
gk=int32(uint32(bL)>>15)|u
*_u8(a,uint32(j)+6)=uint8(gk)
gl=int32(uint32(bL)>>22)|u
*_u8(a,uint32(j)+5)=uint8(gl)
gm=base.I32_wrap_i64(int64(uint64(o)>>29))|u
*_u8(a,uint32(j)+4)=uint8(gm)
gn=base.I32_wrap_i64(int64(uint64(o)>>36))|u
*_u8(a,uint32(j)+3)=uint8(gn)
gp=base.I32_wrap_i64(int64(uint64(o)>>43))|u
*_u8(a,uint32(j)+2)=uint8(gp)
gq=base.I32_wrap_i64(int64(uint64(o)>>50))|u
*_u8(a,uint32(j)+1)=uint8(gq)
gr=base.I32_wrap_i64(int64(uint64(o)>>57))|u
*_u8(a,uint32(j))=uint8(gr)
d2=9
aU:bM=d2
n: *_i32(a,uint32(d)+28)=bD
gs= *_i32(a,uint32(d)+16)
d3=gs+bM
*_i32(a,uint32(d)+16)=d3
av=d3
goto e
aV: *_u16(a,uint32(d)+26)=uint16(h)
bD=h
dR=p
goto m
J:dE= *_i32(a,uint32(R))
if dE==1{goto aW
}
fK=int32(*_i16(a,uint32(d)+26))
if fK!=h{goto aX
}
bC=p
aY:if ao!=0{av=bC
goto e
}
bD=am
dR=bC
goto m
aW:fJ=1
*_u8(a,uint32(d)+25)=uint8(fJ)
av=p
goto e
aX:if dE!=0{goto aV
}
bs=1
*_i32(a,uint32(d)+16)=p+bs
*_u8(a,uint32(d+p))=uint8(bs)
fL= *_i32(a,uint32(d)+16)
i=d+fL
if uint32(h)<=127{goto aZ
}
if uint32(h)<=16383{goto a0
}
n=base.I64_extend_i32_u(h)
if uint64(n)<=72057594037927935{goto a1
}
*_u8(a,uint32(i)+8)=uint8(n)
bA=base.I32_wrap_i64(n)
t=128
fX=int32(uint32(bA)>>8)|t
*_u8(a,uint32(i)+7)=uint8(fX)
fY=int32(uint32(bA)>>15)|t
*_u8(a,uint32(i)+6)=uint8(fY)
fZ=int32(uint32(bA)>>22)|t
*_u8(a,uint32(i)+5)=uint8(fZ)
f0=base.I32_wrap_i64(int64(uint64(n)>>29))|t
*_u8(a,uint32(i)+4)=uint8(f0)
f1=base.I32_wrap_i64(int64(uint64(n)>>36))|t
*_u8(a,uint32(i)+3)=uint8(f1)
f2=base.I32_wrap_i64(int64(uint64(n)>>43))|t
*_u8(a,uint32(i)+2)=uint8(f2)
f3=base.I32_wrap_i64(int64(uint64(n)>>50))|t
*_u8(a,uint32(i)+1)=uint8(f3)
f4=base.I32_wrap_i64(int64(uint64(n)>>57))|t
*_u8(a,uint32(i))=uint8(f4)
dP=9
a2:bB=dP
o: *_i32(a,uint32(d)+28)=0
*_u16(a,uint32(d)+26)=uint16(h)
f5= *_i32(a,uint32(d)+16)
dQ=f5+bB
*_i32(a,uint32(d)+16)=dQ
bC=dQ
goto aY
aZ: *_u8(a,uint32(i))=uint8(h)
bB=bs
goto o
a0:fM=h&127
*_u8(a,uint32(i)+1)=uint8(fM)
fN=int32(uint32(h)>>7)|128
*_u8(a,uint32(i))=uint8(fN)
bB=2
goto o
a1:fO=m.G0
S=fO-16
ay=n
T=1
bt=S+3
ap=0
a3:fP=base.I32_wrap_i64(ay)|128
*_u8(a,uint32(ap+(S+6)))=uint8(fP)
bu=1
bv=ap+bu
bQ=int64(uint64(ay)>>7)
if bQ!=0{ay=bQ
T=T+bu
bt=bt+bu
ap=bv
goto a3
}
fQ=int32(*_u8(a,uint32(S)+6))
fR=fQ&127
*_u8(a,uint32(S)+6)=uint8(fR)
dF=T&3
dG=0
if 4<=uint32(T){goto a4
}
dL=ap
dM=dG
a5:bx=i+dM
by=S+6+dL
dN=dF
a6:fW=int32(*_u8(a,uint32(by)))
*_u8(a,uint32(bx))=uint8(fW)
bz=1
dO=dN-bz
if dO!=0{bx=bx+bz
by=by-bz
dN=dO
goto a6
}
a7:dP=bv
goto a2
a4:B=bt
bw=dG
a8:aq=i+bw
dH=3
fS=int32(*_u8(a,uint32(B+dH)))
*_u8(a,uint32(aq))=uint8(fS)
dI=1
dJ=2
fT=int32(*_u8(a,uint32(B+dJ)))
*_u8(a,uint32(aq+dI))=uint8(fT)
fU=int32(*_u8(a,uint32(B+dI)))
*_u8(a,uint32(aq+dJ))=uint8(fU)
fV=int32(*_u8(a,uint32(B)))
*_u8(a,uint32(aq+dH))=uint8(fV)
dK=4
ar=bw+dK
if T&-4!=ar{B=B-dK
bw=ar
goto a8
}
if dF==0{goto a7
}
dL=ar^ -1+bv
dM=ar
goto a5
aR: *_u8(a,uint32(j))=uint8(C)
bM=1
goto n
aS:f8=C&127
*_u8(a,uint32(j)+1)=uint8(f8)
f9=int32(uint32(C)>>7)|128
*_u8(a,uint32(j))=uint8(f9)
bM=2
goto n
aT:ga=m.G0
U=ga-16
az=o
V=1
bE=U+3
as=0
a9:gb=base.I32_wrap_i64(az)|128
*_u8(a,uint32(as+(U+6)))=uint8(gb)
bF=1
bG=as+bF
bR=int64(uint64(az)>>7)
if bR!=0{az=bR
V=V+bF
bE=bE+bF
as=bG
goto a9
}
gc=int32(*_u8(a,uint32(U)+6))
gd=gc&127
*_u8(a,uint32(U)+6)=uint8(gd)
dS=V&3
dT=0
if 4<=uint32(V){goto ba
}
dY=as
dZ=dT
bb:bI=j+dZ
bJ=U+6+dY
d0=dS
bc:gi=int32(*_u8(a,uint32(bJ)))
*_u8(a,uint32(bI))=uint8(gi)
bK=1
d1=d0-bK
if d1!=0{bI=bI+bK
bJ=bJ-bK
d0=d1
goto bc
}
bd:d2=bG
goto aU
ba:D=bE
bH=dT
be:at=j+bH
dU=3
ge=int32(*_u8(a,uint32(D+dU)))
*_u8(a,uint32(at))=uint8(ge)
dV=1
dW=2
gf=int32(*_u8(a,uint32(D+dW)))
*_u8(a,uint32(at+dV))=uint8(gf)
gg=int32(*_u8(a,uint32(D+dV)))
*_u8(a,uint32(at+dW))=uint8(gg)
gh=int32(*_u8(a,uint32(D)))
*_u8(a,uint32(at+dU))=uint8(gh)
dX=4
au=bH+dX
if V&-4!=au{D=D-dX
bH=au
goto be
}
if dS==0{goto bd
}
dY=au^ -1+bG
dZ=au
goto bb
}
func Fn24607(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var a5,b,a6,a7,V,W,a8,X,a9,ba,bb,j,Y,bc,bd,Z int32
var aa,ab,be,bf,bg,bh,bi,bj,bk,bl,bm,bn,bo,bp,bq,ac int32
var ad,G,ae,br,H,bs,bt,bu,bv,bw,bx,af,by,ag,bz,bA int32
var bB,ah,ai,bC,bD,aj,ak,bE,w,x,al,bF,bG,am,o,y int32
var bH,an,bI,bJ,ao,bK,I,bL,f,p,bM,g,bN,bO,bP,ap int32
var aq,bQ,J,K,ar,as,at,bR,au,bS,L,z,av,bT,bU,bV int32
var aw,bW,bX,ax,bY,q,bZ,k,N,b0,b1,b2,b3,b4,b5,b6 int32
var ay,b7,az,b8,b9,ca,cb,O,cc,cd,aA,r,ce,cf,cg,ch int32
var ci,cj,ck,h,cl,aB,aC,aD,cm,aE,cn,aF,A,co,cp,aG int32
var aH,aI,cq,s,cr,cs,ct,aJ,c,cu,t,l,P,cv,cw,cx int32
var aK,B,aL,aM,aN,n,cy,cz,cA,aO,C,cB,aP,cC,cD,cE int32
var cF,aQ,cG,cH,cI,cJ,cK,cL,aR,Q,cM,cN,cO,D,cP,aS int32
var d,cQ,aT,cR,u,cS,E,cT,aU,e,cU,cV,aV,cW,cX,cY int32
var cZ,aW,c0,i,aX,R,c1,aY,aZ,c2,c3,v,c4,a0,c5,c6 int32
var c7,c8,c9,da,F int32
var db,dc,S,a1,dd,a2,T,a3,a4,de,U int64
_=bH
a5=m.G0
b=a5-224
m.G0=b
a6=int32(*_u8(a,uint32(l0)+17))
if a6&1!=0{goto w
}
V= *_i32(a,uint32(l0)+8)
W= *_i32(a,uint32(l0)+4)
a8=int32(*_u8(a,uint32(W)+17))
if a8&1==0{goto x
}
j=V
y:Y=0
*_u8(a,uint32(l2))=uint8(Y)
bc= *_i32(a,uint32(j)+4)
*_i32(a,uint32(j)+4)=l1
bd= *_i32(a,uint32(V))
if bd==Y{goto z
}
aT=Fn24618(m,l0,l1,0)
a=m.M
cR=m.ExcPending
if cR!=0{goto d
}
if aT!=0{v=aT
goto j
}
A:R=Fn24619(m,l0,l1)
a=m.M
c1=m.ExcPending
if c1!=0{goto d
}
if R!=0{goto B
}
aY=0
C:if aY!=0{v=R
goto j
}
aZ=1
*_u8(a,uint32(l2))=uint8(aZ)
c2=int32(*_u8(a,uint32(l0)+17))
c3=c2|aZ
*_u8(a,uint32(l0)+17)=uint8(c3)
v=0
j:if l1==0{goto i
}
c4=int32(*_u8(a,uint32(l1)+1075))
if c4&64==0{goto i
}
a0= *_i32(a,uint32(l1)+2064)
if a0!=0{goto D
}
p:c6= *_i32(a,uint32(l0))
c7= *_i32(a,uint32(c6)+8)
if c7<=0{goto i
}
c8=int32(*_u8(a,uint32(l2)))
*_i32(a,uint32(b)+4)=c8
*_i32(a,uint32(b))=v
Fn24491(m,l1,l0,9716694,b)
a=m.M
c9=m.ExcPending
if c9!=0{goto d
}
i:da= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(da)+4)=bc
F=v
k:m.G0=b+224
return F
w:a7=1
*_u8(a,uint32(l2))=uint8(a7)
F=0
goto k
x:X=Fn24311(m,W,l1,l2)
a=m.M
a9=m.ExcPending
if a9!=0{goto d
}
if X!=0{F=X
goto k
}
ba=int32(*_u8(a,uint32(l2)))
if ba!=1{F=0
goto k
}
bb= *_i32(a,uint32(l0)+8)
j=bb
goto y
d:return 0
e:aX= *_i32(a,uint32(b)+188)
if aX!=0{goto E
}
F:if i!=0{v=i
goto j
}
goto A
g:u=0
cS= *_i32(a,uint32(j))
E=Fn25529(m,cS,u,1048576000)
a=m.M
cT=m.ExcPending
if cT!=0{goto d
}
if E!=0{goto G
}
cV=int32(*_u8(a,uint32(l1)+1075))
if cV&64==0{i=u
goto e
}
aV= *_i32(a,uint32(l1)+2064)
if aV!=0{goto H
}
I:cX= *_i32(a,uint32(l0))
cY= *_i32(a,uint32(cX)+8)
if cY<=0{i=u
goto e
}
cZ=int32(*_u8(a,uint32(j)+144))
if cZ&2!=0{goto J
}
aW=9844351
K: *_i32(a,uint32(b)+16)=aW
Fn24491(m,l1,l0,8606826,b+16)
a=m.M
c0=m.ExcPending
if c0!=0{goto d
}
i=u
goto e
z:Z=0
*_i32(a,uint32(b)+188)=Z
aa=Fn38024(m,1,116)
a=m.M
*_i32(a,uint32(b+188))=aa
if aa!=0{goto L
}
ab= -901
M:if ab!=0{goto N
}
bf= *_i32(a,uint32(b)+188)
*_i32(a,uint32(bf))=16230
bg= *_i32(a,uint32(b)+188)
*_i32(a,uint32(bg)+16)=16231
bh= *_i32(a,uint32(b)+188)
*_i32(a,uint32(bh)+20)=16232
bi= *_i32(a,uint32(b)+188)
*_i32(a,uint32(bi)+32)=16233
bj= *_i32(a,uint32(b)+188)
*_i32(a,uint32(bj)+24)=16234
bk= *_i32(a,uint32(b)+188)
*_i32(a,uint32(bk)+40)=16235
bl= *_i32(a,uint32(b)+188)
*_i32(a,uint32(bl)+44)=16236
bm= *_i32(a,uint32(b)+188)
*_i32(a,uint32(bm)+48)=16237
bn= *_i32(a,uint32(b)+188)
*_i32(a,uint32(bn)+104)=16238
bo= *_i32(a,uint32(l0)+8)
bp= *_i32(a,uint32(b)+188)
bq= *(*int32)(unsafe.Add(a,_consts[85]))
*_i32(a,uint32(b)+112)=bq
db= *(*int64)(unsafe.Add(a,_consts[86]))
*_i64(a,uint32(b)+104)=db
dc= *(*int64)(unsafe.Add(a,_consts[87]))
*_i64(a,uint32(b)+96)=dc
ac=Fn38024(m,1,136)
a=m.M
*_i32(a,uint32(b+192))=ac
if ac!=0{goto O
}
ad= -901
P:if ad==0{goto Q
}
R:Fn24486(m,l1,9403777,0)
a=m.M
bx=m.ExcPending
if bx!=0{goto d
}
i=27
goto e
L:ab=Z
goto M
N:Fn24486(m,l1,8573288,0)
a=m.M
be=m.ExcPending
if be!=0{goto d
}
i=27
goto e
S:af= *_i32(a,uint32(l1)+20)
if af!=0{goto T
}
ag=100
U: *_i32(a,uint32(j)+128)=ag
bz=int32(*_u8(a,uint32(j)+144))
if bz&2!=0{goto V
}
*_i32(a,uint32(b)+96)=3
cK= *_i32(a,uint32(l1)+20)
cL= *_i32(a,uint32(cK)+12)
*_i32(a,uint32(b)+104)=4
*_i32(a,uint32(b)+100)=cL
U= *_i64(a,uint32(l1+1256)+16)
if uint64(U)<=8192{goto W
}
aR=base.I32_wrap_i64(U)
X:if 65535<=uint64(U-1){goto Y
}
Q=aR
Z: *_i32(a,uint32(j)+124)=Q
*_i32(a,uint32(b)+112)=2
*_i32(a,uint32(b)+108)=Q
cM= *_i32(a,uint32(l1)+20)
cN= *_i32(a,uint32(cM)+156)
*_i32(a,uint32(b)+116)=base.B2i32(cN!=0)
cO= *_i32(a,uint32(j))
D=Fn25528(m,cO,b+96,3)
a=m.M
cP=m.ExcPending
if cP!=0{goto d
}
if D==0{goto g
}
switch D+905{case 0:goto aa
case 1:goto ab
case 2:goto ac
case 3:goto ad
case 4:goto ae
case 5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,90,91,92,93,94,95,96,97,98,99,100,101,102,103,104,105,106,107,108,109,110,111,112,113,114,115,116,117,118,119,120,121,122,123,124,125,126,127,128,129,130,131,132,133,134,135,136,137,138,139,140,141,142,143,144,145,146,147,148,149,150,151,152,153,154,155,156,157,158,159,160,161,162,163,164,165,166,167,168,169,170,171,172,173,174,175,176,177,178,179,180,181,182,183,184,185,186,187,188,189,190,191,192,193,194,195,196,197,198,199,200,201,202,203,204,205,206,207,208,209,210,211,212,213,214,215,216,217,218,219,220,221,222,223,224,225,226,227,228,229,230,231,232,233,234,235,236,237,238,239,240,241,242,243,244,245,246,247,248,249,250,251,252,253,254,255,256,257,258,259,260,261,262,263,264,265,266,267,268,269,270,271,272,273,274,275,276,277,278,279,280,281,282,283,284,285,286,287,288,289,290,291,292,293,294,295,296,297,298,299,300,301,302,303,304,305,306,307,308,309,310,311,312,313,314,315,316,317,318,319,320,321,322,323,324,325,326,327,328,329,330,331,332,333,334,335,336,337,338,339,340,341,342,343,344,345,346,347,348,349,350,351,352,353,354,355,356,357,358,359,360,361,362,363,364,365,366,367,385:goto af
case 368:goto ag
case 369:goto ah
case 370:goto ai
case 371:goto aj
case 372:goto ak
case 373:goto al
case 374:goto am
case 375:goto an
case 376:goto ao
case 377:goto ap
case 378:goto aq
case 379:goto ar
case 380:goto as
case 381:goto at
case 382:goto au
case 383:goto av
case 384:goto aw
case 386:goto ax
case 387:goto ay
case 388:goto az
case 389:goto aA
case 390:goto aB
case 391:goto aC
case 392:goto aD
case 393:goto aE
case 394:goto aF
case 395:goto aG
case 396:goto aH
case 397:goto aI
case 398:goto aJ
case 399:goto aK
case 400:goto aL
case 401:goto aM
case 402:goto aN
case 403:goto aO
case 404:goto aP
default:}
if D==0{aS=8546698
goto aQ
}
af:aS=8984268
aQ:d=aS
a: *_i32(a,uint32(b)+52)=D
*_i32(a,uint32(b)+48)=d
Fn24486(m,l1,9534936,b+48)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto d
}
i=16
goto e
O:ad=0
goto P
Q:G= *_i32(a,uint32(b)+192)
ae=1
*_i32(a,uint32(G)+72)=ae
br= *_i32(a,uint32(G)+56)
*_i32(a,uint32(G)+56)=br|ae
H= *_i32(a,uint32(b)+192)
*_i32(a,uint32(H)+96)=1
bs= *_i32(a,uint32(H)+56)
*_i32(a,uint32(H)+56)=bs|16384
bt= *_i32(a,uint32(b)+192)
bu=Fn25477(m,bo,bp,l0,bt,b+96)
a=m.M
bv=m.ExcPending
if bv!=0{goto d
}
bw= *_i32(a,uint32(b)+192)
Fn38023(m,bw)
a=m.M
if bu==0{goto S
}
goto R
T:by= *_i32(a,uint32(af)+12)
ag=by
goto U
V: *_i32(a,uint32(b)+192)=3
bA= *_i32(a,uint32(l1)+20)
bB= *_i32(a,uint32(bA)+12)
*_i32(a,uint32(b)+200)=4
*_i32(a,uint32(b)+196)=bB
S= *_i64(a,uint32(l1+1256)+16)
*_i32(a,uint32(b)+208)=2
if uint64(S)<=8192{goto aR
}
ah=base.I32_wrap_i64(S)
aS:if 65535<=uint64(S-1){goto aT
}
ai=ah
aU: *_i32(a,uint32(b)+204)=ai
bC= *_i32(a,uint32(l1)+20)
bD= *_i32(a,uint32(bC)+156)
aj=0
*_i32(a,uint32(b)+212)=base.B2i32(bD!=aj)
ak=b+192
bE=Fn25458(m,ak,3)
a=m.M
if bE==aj{goto aV
}
w=b+96
x=ak
al=3
aW:bF=int32(*_u16(a,uint32(x)))
Fn25533(m,w,bF)
a=m.M
bG= *_i32(a,uint32(x+4))
Fn25534(m,w+2,bG)
a=m.M
am=al-1
if am!=0{w=w+6
x=x+8
al=am
goto aW
}
o=18
aX:y=0
bH=base.B2i32(y<=o)
if y<=o{goto aY
}
an=y
aZ: *_i32(a,uint32(b+92))=an
if y<=o{goto a0
}
a1:Fn24486(m,l1,9077277,0)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto d
}
i=2
goto e
aR:ah=8192
goto aS
aT:ai=65536
goto aU
a2:ao=Fn24617(m,l0,l1,b+192)
a=m.M
bK=m.ExcPending
if bK!=0{goto d
}
if ao!=0{i=ao
goto e
}
I= *_i32(a,uint32(b)+192)
*_i32(a,uint32(I)+140)=1
bL=int32(*_u8(a,uint32(l1)+2163))
f= *_i32(a,uint32(j))
p= *_i32(a,uint32(b)+92)
bM=m.G0
g=bM-48
m.G0=g
bN=int32(*_u8(a,uint32(f)+1623))
if bN==0{goto a3
}
bP= *_i32(a,uint32(f)+1496)
if bP<=0{goto q
}
h= -505
f:m.G0=g+48
if h!=0{goto r
}
a1=1
cl= *_i32(a,uint32(f)+24)
if cl==0{goto s
}
aB= *_i32(a,uint32(f)+4)
dd= *_i64(a,uint32(f)+16)
a2=dd^a1
T=33
a3=(int64(uint64(a2)>>(uint(T)%64))^a2)* -49064778989728563
a4=(int64(uint64(a3)>>(uint(T)%64))^a3)* -4265267296055464877
aC= *_i32(a,uint32(f)+28)
aD=base.I32_wrap_i64(int64(uint64(int64(uint64(a4)>>(uint(T)%64))^a4)>>(uint(base.I64_extend_i32_u(64-aC))%64)))
cm= *_i32(a,uint32(aB+aD<<2))
if cm==0{goto s
}
aE= -1
cn= *_i32(a,uint32(f))
aF=1
A=aD
a4:de= *_i64(a,uint32(cn+A<<3))
if a1==de{goto a5
}
aG=1
aH=aF+aG
aI=(A+aG)&int32(int64(aE<<(uint(aC)%32))^int64(aE))
cq= *_i32(a,uint32(aB+aI<<2))
if uint32(aH)<=uint32(cq){aF=aH
A=aI
goto a4
}
s:s=0
a6:if s==0{goto t
}
cr=int32(*_u8(a,uint32(s)+92))
if cr&2!=0{goto t
}
if base.B2i32(bL==5)==0{goto r
}
cs= *_i32(a,uint32(s)+88)
*_i32(a,uint32(s)+88)=cs|256
r:if h!=0{goto a7
}
t= *_i32(a,uint32(j))
l= *_i32(a,uint32(I)+140)
P=Fn25435(m,t,base.I64_extend_i32_s(l))
a=m.M
if P==0{goto u
}
cv=int32(*_u8(a,uint32(P)+92))
if cv&2!=0{goto u
}
*_i32(a,uint32(P)+44)=l1
C=0
l:if C==0{goto m
}
cB=int32(*_u8(a,uint32(l1)+1075))
if cB&64==0{goto m
}
aP= *_i32(a,uint32(l1)+2064)
if aP!=0{goto a8
}
a9:cD= *_i32(a,uint32(I)+140)
*_i32(a,uint32(b)+64)=cD
Fn24489(m,l1,9099665,b- -64)
a=m.M
cE=m.ExcPending
if cE!=0{goto d
}
m:cF=int32(*_u8(a,uint32(l1)+1075))
if cF&64==0{goto g
}
aQ= *_i32(a,uint32(l1)+2064)
if aQ!=0{goto ba
}
bb:cH= *_i32(a,uint32(l0))
cI= *_i32(a,uint32(cH)+8)
if cI<=0{goto g
}
Fn24491(m,l1,l0,8986620,0)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto d
}
goto g
aV:o= -501
goto aX
aY:an=o
goto aZ
a0:bI= *_i32(a,uint32(b)+92)
if bI!=0{goto a2
}
goto a1
q:ap=6
aq=base.I32_div_u_s(p,ap)
if aq*ap!=p{goto bc
}
bQ= *_i32(a,uint32(f)+1472)
if uint32(bQ)<uint32(aq){goto bd
}
J=g+4
K=f+1332
ar=base.I32_div_u_s(p,int32(6))
*_i32(a,uint32(g))=ar
if uint32(p)<=5{goto be
}
at=Fn25565(m,K,ar<<3)
a=m.M
bR=m.ExcPending
if bR!=0{goto d
}
*_i32(a,uint32(J))=at
if at==0{q= -901
goto n
}
au=0
bS= *_i32(a,uint32(g))
if bS==au{q=au
goto n
}
L=4
z=b+96
av=0
bf:bT= *_i32(a,uint32(J))
bU=int32(*_u16(a,uint32(z)))
bV=Fn2321(m,bU)
a=m.M
aw=L+bT
bW= *_i32(a,uint32(z+2))
bX=Fn2322(m,bW)
a=m.M
*_i32(a,uint32(aw))=bX
*_i32(a,uint32(aw-4))=bV
ax=av+1
bY= *_i32(a,uint32(g))
if uint32(ax)<uint32(bY){L=L+8
z=z+6
av=ax
goto bf
}
q=0
n:if q!=0{h=q
goto f
}
bZ=int32(*_u8(a,uint32(f)+1623))
if bZ!=0{goto bg
}
b5= *_i32(a,uint32(g)+4)
b6= *_i32(a,uint32(g))
ay=Fn25528(m,f,b5,b6)
a=m.M
b7=m.ExcPending
if b7!=0{goto d
}
az= *_i32(a,uint32(g)+4)
if ay!=0{goto bh
}
b9= *_i32(a,uint32(g))
ca=Fn25502(m,f,az,b9)
a=m.M
cb=m.ExcPending
if cb!=0{goto d
}
O=ca
bi:cc= *_i32(a,uint32(g)+4)
Fn25566(m,K,cc)
a=m.M
cd=m.ExcPending
if cd!=0{goto d
}
if O!=0{h=O
goto f
}
aA=1
r=Fn25484(m,f,aA,aA,0)
a=m.M
ce=m.ExcPending
if ce!=0{goto d
}
if r==0{goto bj
}
cf=int32(*_u8(a,uint32(f)+1623))
if cf!=0{goto bk
}
ci=int32(*_u8(a,uint32(r)+93))
cj=ci|2
*_u8(a,uint32(r)+93)=uint8(cj)
*_i32(a,uint32(f)+1492)=1
ck= *_i32(a,uint32(f)+1488)
*_i32(a,uint32(f)+1488)=ck+2
bl:h=0
goto f
a3:bO= *_i32(a,uint32(f)+1488)
if bO==1{goto q
}
h= -505
goto f
bc:h= -501
goto f
bd:h= -537
goto f
be:as=0
*_i32(a,uint32(J))=as
q=as
goto n
bg:k=g+8
N=0
*_u16(a,uint32(k)+10)=uint16(N)
*_u8(a,uint32(k)+9)=uint8(N)
b0=4
*_u8(a,uint32(k)+8)=uint8(b0)
*_i32(a,uint32(k)+4)=N
*_i32(a,uint32(k))=p
b1= *_i32(a,uint32(g)+4)
*_i32(a,uint32(g)+24)=b1
b2= *_i32(a,uint32(g))
*_i32(a,uint32(g)+20)=b2
b3=Fn25504(m,f,k,1)
a=m.M
b4=m.ExcPending
if b4!=0{goto d
}
O=b3
goto bi
bh:Fn25566(m,K,az)
a=m.M
b8=m.ExcPending
if b8!=0{goto d
}
h=ay
goto f
bj:h= -901
goto f
bk:cg=int32(*_u8(a,uint32(r)+93))
ch=cg|1
*_u8(a,uint32(r)+93)=uint8(ch)
*_i64(a,uint32(f)+1496)=4294967297
goto bl
t:Fn37790(m,8783558,9125777,8265,9404367)
a=m.M
ct=m.ExcPending
if ct!=0{goto d
}
base.Wasm_trap_unreachable()
for{}
a5:co= *_i32(a,uint32(f)+8)
cp= *_i32(a,uint32(co+A<<2))
s=cp
goto a6
a7:switch h+905{case 0:goto bm
case 1:goto bn
case 2:goto bo
case 3:goto bp
case 4:goto bq
case 5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,90,91,92,93,94,95,96,97,98,99,100,101,102,103,104,105,106,107,108,109,110,111,112,113,114,115,116,117,118,119,120,121,122,123,124,125,126,127,128,129,130,131,132,133,134,135,136,137,138,139,140,141,142,143,144,145,146,147,148,149,150,151,152,153,154,155,156,157,158,159,160,161,162,163,164,165,166,167,168,169,170,171,172,173,174,175,176,177,178,179,180,181,182,183,184,185,186,187,188,189,190,191,192,193,194,195,196,197,198,199,200,201,202,203,204,205,206,207,208,209,210,211,212,213,214,215,216,217,218,219,220,221,222,223,224,225,226,227,228,229,230,231,232,233,234,235,236,237,238,239,240,241,242,243,244,245,246,247,248,249,250,251,252,253,254,255,256,257,258,259,260,261,262,263,264,265,266,267,268,269,270,271,272,273,274,275,276,277,278,279,280,281,282,283,284,285,286,287,288,289,290,291,292,293,294,295,296,297,298,299,300,301,302,303,304,305,306,307,308,309,310,311,312,313,314,315,316,317,318,319,320,321,322,323,324,325,326,327,328,329,330,331,332,333,334,335,336,337,338,339,340,341,342,343,344,345,346,347,348,349,350,351,352,353,354,355,356,357,358,359,360,361,362,363,364,365,366,367,385:goto br
case 368:goto bs
case 369:goto bt
case 370:goto bu
case 371:goto bv
case 372:goto bw
case 373:goto bx
case 374:goto by
case 375:goto bz
case 376:goto bA
case 377:goto bB
case 378:goto bC
case 379:goto bD
case 380:goto bE
case 381:goto bF
case 382:goto bG
case 383:goto bH
case 384:goto bI
case 386:goto bJ
case 387:goto bK
case 388:goto bL
case 389:goto bM
case 390:goto bN
case 391:goto bO
case 392:goto bP
case 393:goto bQ
case 394:goto bR
case 395:goto bS
case 396:goto bT
case 397:goto bU
case 398:goto bV
case 399:goto bW
case 400:goto bX
case 401:goto bY
case 402:goto bZ
case 403:goto b0
case 404:goto b1
default:}
if h==0{aJ=8546698
goto b2
}
br:aJ=8984268
b2:c=aJ
b: *_i32(a,uint32(b)+84)=h
*_i32(a,uint32(b)+80)=c
Fn24486(m,l1,9535163,b+80)
a=m.M
cu=m.ExcPending
if cu!=0{goto d
}
i=16
goto e
bm:c=8933204
goto b
bs:c=8595096
goto b
bn:c=9049275
goto b
bo:c=8849130
goto b
bp:c=9060292
goto b
bq:c=8402354
goto b
bt:c=8932834
goto b
bu:c=8799831
goto b
bv:c=8647445
goto b
bw:c=9045665
goto b
bx:c=8941492
goto b
by:c=9026714
goto b
bz:c=8846342
goto b
bA:c=8782736
goto b
bB:c=8671278
goto b
bC:c=9215392
goto b
bD:c=8735527
goto b
bE:c=8720935
goto b
bF:c=8646998
goto b
bG:c=8646745
goto b
bH:c=9018200
goto b
bI:c=8647198
goto b
bJ:c=8892496
goto b
bK:c=8809508
goto b
bL:c=8484807
goto b
bM:c=9024240
goto b
bN:c=9049827
goto b
bO:c=8892233
goto b
bP:c=9018330
goto b
bQ:c=8782116
goto b
bR:c=8846373
goto b
bS:c=9018546
goto b
bT:c=8954436
goto b
bU:c=9049804
goto b
bV:c=9285035
goto b
bW:c=8541680
goto b
bX:c=8647063
goto b
bY:c=8809529
goto b
bZ:c=8742246
goto b
b0:c=8994827
goto b
b1:c=8487519
goto b
u:if l&1==0{goto h
}
cw=int32(*_u8(a,uint32(t)+1623))
if cw!=0{goto h
}
cx= *_i32(a,uint32(t)+1488)
if uint32(cx)<=uint32(l){goto h
}
aK= *_i32(a,uint32(t)+56)
if aK==0{goto v
}
B=aK
b3:aL= *_i32(a,uint32(B)+4)
if l<=aL{goto b4
}
aM= *_i32(a,uint32(B)+88)
if aM!=0{B=aM
goto b3
}
v:aN= *_i32(a,uint32(t)+44)
if aN==0{goto h
}
n=aN
b5:cy=int32(*_u8(a,uint32(n)+8))
if cy!=1{goto o
}
cz= *_i32(a,uint32(n)+36)
if cz!=0{goto o
}
cA= *_i32(a,uint32(n)+4)
if cA!=l{goto o
}
*_i32(a,uint32(n)+68)=l1
C=0
goto l
h:C= -501
goto l
b4:if l<aL{goto v
}
*_i32(a,uint32(B)+68)=l1
C=0
goto l
o:aO= *_i32(a,uint32(n)+88)
if aO!=0{n=aO
goto b5
}
goto h
a8:cC= *_i32(a,uint32(aP)+4)
if cC<=0{goto m
}
goto a9
ba:cG= *_i32(a,uint32(aQ)+4)
if cG<=0{goto g
}
goto bb
W:aR=8192
goto X
Y:Q=65536
goto Z
aa:d=8933204
goto a
ag:d=8595096
goto a
ab:d=9049275
goto a
ac:d=8849130
goto a
ad:d=9060292
goto a
ae:d=8402354
goto a
ah:d=8932834
goto a
ai:d=8799831
goto a
aj:d=8647445
goto a
ak:d=9045665
goto a
al:d=8941492
goto a
am:d=9026714
goto a
an:d=8846342
goto a
ao:d=8782736
goto a
ap:d=8671278
goto a
aq:d=9215392
goto a
ar:d=8735527
goto a
as:d=8720935
goto a
at:d=8646998
goto a
au:d=8646745
goto a
av:d=9018200
goto a
aw:d=8647198
goto a
ax:d=8892496
goto a
ay:d=8809508
goto a
az:d=8484807
goto a
aA:d=9024240
goto a
aB:d=9049827
goto a
aC:d=8892233
goto a
aD:d=9018330
goto a
aE:d=8782116
goto a
aF:d=8846373
goto a
aG:d=9018546
goto a
aH:d=8954436
goto a
aI:d=9049804
goto a
aJ:d=9285035
goto a
aK:d=8541680
goto a
aL:d=8647063
goto a
aM:d=8809529
goto a
aN:d=8742246
goto a
aO:d=8994827
goto a
aP:d=8487519
goto a
G:switch E+905{case 0:goto b6
case 1:goto b7
case 2:goto b8
case 3:goto b9
case 4:goto ca
case 5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,90,91,92,93,94,95,96,97,98,99,100,101,102,103,104,105,106,107,108,109,110,111,112,113,114,115,116,117,118,119,120,121,122,123,124,125,126,127,128,129,130,131,132,133,134,135,136,137,138,139,140,141,142,143,144,145,146,147,148,149,150,151,152,153,154,155,156,157,158,159,160,161,162,163,164,165,166,167,168,169,170,171,172,173,174,175,176,177,178,179,180,181,182,183,184,185,186,187,188,189,190,191,192,193,194,195,196,197,198,199,200,201,202,203,204,205,206,207,208,209,210,211,212,213,214,215,216,217,218,219,220,221,222,223,224,225,226,227,228,229,230,231,232,233,234,235,236,237,238,239,240,241,242,243,244,245,246,247,248,249,250,251,252,253,254,255,256,257,258,259,260,261,262,263,264,265,266,267,268,269,270,271,272,273,274,275,276,277,278,279,280,281,282,283,284,285,286,287,288,289,290,291,292,293,294,295,296,297,298,299,300,301,302,303,304,305,306,307,308,309,310,311,312,313,314,315,316,317,318,319,320,321,322,323,324,325,326,327,328,329,330,331,332,333,334,335,336,337,338,339,340,341,342,343,344,345,346,347,348,349,350,351,352,353,354,355,356,357,358,359,360,361,362,363,364,365,366,367,385:goto cb
case 368:goto cc
case 369:goto cd
case 370:goto ce
case 371:goto cf
case 372:goto cg
case 373:goto ch
case 374:goto ci
case 375:goto cj
case 376:goto ck
case 377:goto cl
case 378:goto cm
case 379:goto cn
case 380:goto co
case 381:goto cp
case 382:goto cq
case 383:goto cr
case 384:goto cs
case 386:goto ct
case 387:goto cu
case 388:goto cv
case 389:goto cw
case 390:goto cx
case 391:goto cy
case 392:goto cz
case 393:goto cA
case 394:goto cB
case 395:goto cC
case 396:goto cD
case 397:goto cE
case 398:goto cF
case 399:goto cG
case 400:goto cH
case 401:goto cI
case 402:goto cJ
case 403:goto cK
case 404:goto cL
default:}
if E==0{aU=8546698
goto cM
}
cb:aU=8984268
cM:e=aU
c: *_i32(a,uint32(b)+36)=E
*_i32(a,uint32(b)+32)=e
Fn24486(m,l1,9535019,b+32)
a=m.M
cU=m.ExcPending
if cU!=0{goto d
}
i=16
goto e
b6:e=8933204
goto c
cc:e=8595096
goto c
b7:e=9049275
goto c
b8:e=8849130
goto c
b9:e=9060292
goto c
ca:e=8402354
goto c
cd:e=8932834
goto c
ce:e=8799831
goto c
cf:e=8647445
goto c
cg:e=9045665
goto c
ch:e=8941492
goto c
ci:e=9026714
goto c
cj:e=8846342
goto c
ck:e=8782736
goto c
cl:e=8671278
goto c
cm:e=9215392
goto c
cn:e=8735527
goto c
co:e=8720935
goto c
cp:e=8646998
goto c
cq:e=8646745
goto c
cr:e=9018200
goto c
cs:e=8647198
goto c
ct:e=8892496
goto c
cu:e=8809508
goto c
cv:e=8484807
goto c
cw:e=9024240
goto c
cx:e=9049827
goto c
cy:e=8892233
goto c
cz:e=9018330
goto c
cA:e=8782116
goto c
cB:e=8846373
goto c
cC:e=9018546
goto c
cD:e=8954436
goto c
cE:e=9049804
goto c
cF:e=9285035
goto c
cG:e=8541680
goto c
cH:e=8647063
goto c
cI:e=8809529
goto c
cJ:e=8742246
goto c
cK:e=8994827
goto c
cL:e=8487519
goto c
H:cW= *_i32(a,uint32(aV)+4)
if cW<=0{i=u
goto e
}
goto I
J:aW=9530595
goto K
E:Fn38023(m,aX)
a=m.M
goto F
B:aY=base.B2i32(R!=81)
goto C
D:c5= *_i32(a,uint32(a0)+4)
if c5<=0{goto i
}
goto p
goto p
}
func Fn25477(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var a1,a2,a3,aj,A,a4,n,b,o,p,a5,a6,h,a7,a8,a9 int32
var B,ba,C,d,c,k,bb,bc,bd,be,bf,bg,bh,bi,bj,i int32
var bk,bl,bm,ak,bn,bo,bp,bq,Z,br,bs,al,bt,bu,D,bv int32
var bw,E,F,bx,by,G,H,bz,I,bA,bB,J,am,bC,K,q int32
var an,g,ao,bD,L,ap,aa,ab,e,bE,aq,bF,ac,r,s,t int32
var u,N,ad,ar,j,bG,as,at,bH,ae,f,bI,v,af,w,bJ int32
var au,av,aw,ax,ag,bK,ah,ay,az,bL,bM,aA,l,bN,O,bO int32
var aB,aC,aD,bP,x,bQ,y,z,bR,bS,bT,bU,aE,bV,bW,aF int32
var bX,P,bY,bZ,b0,b1,aG,Q,b2,R,b3,S,b4,T,b5,U int32
var b6,V,b7,W,b8,X,b9,ca,aH,cb,cc,aI,cd,ce,Y,aJ int32
var cf,cg,aK,aL,aM,aN,aO,aP,ch,ci,cj,ck,aQ,cl,aR,cm int64
var aS,cn,aT,aU,aV,co,aW,cp,aX,aY,cq,cr,ai,aZ,a0 int64
_,_=bQ,bZ
a1=m.G0
a2=m.G4
if a1-a2<65536{goto k
}
a3=m.G0
aj=16
A=a3-aj
m.G0=A
a4=m.G0
n=a4-aj
m.G0=n
b=A+12
if l4!=0{goto l
}
o=27921824
m:p=Fn25567(m,o,1,1664)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
*_i32(a,uint32(b))=p
if p==0{goto n
}
a6= *_i32(a,uint32(o)+16)
*_i32(a,uint32(p)+1348)=a6
cf= *_i64(a,uint32(o)+8)
*_i64(a,uint32(p)+1340)=cf
cg= *_i64(a,uint32(o))
*_i64(a,uint32(p)+1332)=cg
h= *_i32(a,uint32(b))
a7=0
*_u8(a,uint32(h)+1624)=uint8(a7)
*_i32(a,uint32(h)+1532)=65535
aK=0
*_i64(a,uint32(h)+1524)=aK
*_i64(a,uint32(h)+1516)=65535
a8=255
*_u8(a,uint32(h)+1622)=uint8(a8)
a9=1
*_u8(a,uint32(h)+1620)=uint8(a9)
*_i64(a,uint32(h)+1508)=9223372034707292159
*_i64(a,uint32(h)+1608)= -1
B=h+1360
aL=1000
*_i64(a,uint32(B)+24)=aK
*_i64(a,uint32(B)+16)=aL
*_i64(a,uint32(B)+8)=33
*_i64(a,uint32(B))=aL
ba= *_i32(a,uint32(b))
C=ba+1392
aM=10000
*_i64(a,uint32(C)+24)=0
*_i64(a,uint32(C)+16)=aM
*_i64(a,uint32(C)+8)=330
*_i64(a,uint32(C))=aM
d=h+1332
c= *_i32(a,uint32(b))
aN= -4294967296
*_i64(a,uint32(c)+1596)=aN
aO= -4294950912
*_i64(a,uint32(c)+1588)=aO
*_i64(a,uint32(c)+1580)=281474976710655
aP=4294971392
*_i64(a,uint32(c)+1572)=aP
*_i64(a,uint32(c)+1564)=aN
*_i64(a,uint32(c)+1556)=aO
*_i64(a,uint32(c)+1540)=aP
*_i64(a,uint32(c)+1548)=281470681743460
*_i32(a,uint32(c)+1448)=200
*_i32(a,uint32(c)+1484)=5000
*_i64(a,uint32(c)+1472)=34359738400
*_i64(a,uint32(c)+1464)=281474976711656
if l3==0{goto o
}
k= *_i32(a,uint32(l3)+56)
if k&1==0{goto b
}
bb= *_i32(a,uint32(l3)+72)
if bb==0{goto b
}
bc= *_i32(a,uint32(c)+1604)
*_i32(a,uint32(c)+1604)=bc|1
b:if k&2!=0{goto p
}
q:if k&16!=0{goto r
}
s:if k&4==0{goto c
}
bf= *_i32(a,uint32(l3)+76)
if bf==0{goto c
}
bg= *_i32(a,uint32(c)+1604)
*_i32(a,uint32(c)+1604)=bg|2
c:if k&8==0{goto d
}
bh= *_i32(a,uint32(l3)+80)
if bh==0{goto d
}
bi= *_i32(a,uint32(c)+1604)
*_i32(a,uint32(c)+1604)=bi|4
d:if k&32!=0{goto t
}
i=k
u:if i&128!=0{goto v
}
w:if i&64==0{goto e
}
bm= *_i32(a,uint32(l3)+84)
if bm==0{goto e
}
ak= *_i32(a,uint32(b))
bn= *_i32(a,uint32(ak)+1604)
*_i32(a,uint32(ak)+1604)=bn|8
e:if i&256!=0{goto x
}
y:if i&512!=0{goto z
}
Z=4096
A:if i&2048!=0{goto B
}
C:if i&4096==0{goto f
}
al= *_i32(a,uint32(l3)+44)
if al==0{goto f
}
bt= *_i32(a,uint32(b))
*_i32(a,uint32(bt)+1472)=al
f:if i&16384==0{goto D
}
D= *_i32(a,uint32(b))
bv= *_i32(a,uint32(l3)+96)
if bv==0{E=D
goto g
}
bw= *_i32(a,uint32(D)+1604)
*_i32(a,uint32(D)+1604)=bw|64
E=D
g:if i&32768!=0{goto E
}
G=E
H=i
F:if H&65536!=0{goto G
}
H:if H&131072!=0{goto I
}
J=G
am=H
J:if am&262144==0{K=J
q=Z
goto h
}
bC= *_i32(a,uint32(l3)+52)
*_i32(a,uint32(J)+1484)=bC
K=J
q=Z
h:an=0
g=K+528
*_u8(a,uint32(g)+32)=uint8(an)
*_i32(a,uint32(g)+16)=d
*_i32(a,uint32(g)+24)=4096
ao=Fn25565(m,d,512)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
*_i32(a,uint32(g))=ao
if ao==0{aa= -901
goto K
}
L=0
*_i32(a,uint32(g)+28)=L
*_i32(a,uint32(g)+20)=L
*_i32(a,uint32(g)+12)=L
*_i64(a,uint32(g)+4)=127
base.MemoryFill(m,K+564,L,int32(512))
if uint32(q)<=4095{goto L
}
ap=an
M: *_i32(a,uint32(g)+552)= -1
*_i32(a,uint32(g)+548)=q
*_u8(a,uint32(g)+556)=uint8(ap)
aa=0
K:if aa==0{goto N
}
aI=aa
O:cd= *_i32(a,uint32(b))
Fn25566(m,d,cd)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
Y=aI
i:m.G0=n+16
if Y==0{goto P
}
Q:m.G0=A+16
return Y
k:base.Wasm_trap_unreachable()
for{}
l:o=l4
goto m
a:return 0
n:Y= -901
goto i
o:K=c
q=4096
goto h
p:bd= *_i32(a,uint32(l3)+60)
*_i32(a,uint32(c)+1548)=bd
goto q
r:be= *_i32(a,uint32(l3)+64)
*_i32(a,uint32(c)+1448)=be
goto s
t:ch= *_i64(a,uint32(l3)+124)
*_i64(a,uint32(c)+1650)=ch
ci= *_i64(a,uint32(l3)+116)
*_i64(a,uint32(c)+1642)=ci
cj= *_i64(a,uint32(l3)+108)
*_i64(a,uint32(c)+1634)=cj
ck= *_i64(a,uint32(l3)+100)
*_i64(a,uint32(c)+1626)=ck
bj= *_i32(a,uint32(l3)+56)
i=bj
goto u
v:bk= *_i32(a,uint32(b))
bl= *_i32(a,uint32(l3)+68)
*_i32(a,uint32(bk)+1616)=bl
goto w
x:bo= *_i32(a,uint32(b))
bp= *_i32(a,uint32(l3)+32)
*_i32(a,uint32(bo)+1468)=bp
goto y
z:bq= *_i32(a,uint32(l3)+36)
Z=bq
goto A
B:br= *_i32(a,uint32(b))
bs= *_i32(a,uint32(l3)+40)
*_i32(a,uint32(br)+1464)=bs
goto C
D:bu= *_i32(a,uint32(b))
E=bu
goto g
E:F=E+1360
aQ= *_i64(a,uint32(l3))
cl= *_i64(a,uint32(l3)+8)
*_i64(a,uint32(F)+24)=0
*_i64(a,uint32(F)+16)=aQ
*_i64(a,uint32(F)+8)=cl
*_i64(a,uint32(F))=aQ
bx= *_i32(a,uint32(l3)+56)
by= *_i32(a,uint32(b))
G=by
H=bx
goto F
G:bz= *_i32(a,uint32(l3)+48)
*_i32(a,uint32(G)+1476)=bz
goto H
I:I=G+1392
aR= *_i64(a,uint32(l3)+16)
cm= *_i64(a,uint32(l3)+24)
*_i64(a,uint32(I)+24)=0
*_i64(a,uint32(I)+16)=aR
*_i64(a,uint32(I)+8)=cm
*_i64(a,uint32(I))=aR
bA= *_i32(a,uint32(l3)+56)
bB= *_i32(a,uint32(b))
J=bB
am=bA
goto J
L: *_i32(a,uint32(g)+24)=q
ap=1
goto M
N:ab= *_i32(a,uint32(b))
e=ab+1088
bE=0
*_u8(a,uint32(e)+32)=uint8(bE)
*_i32(a,uint32(e)+16)=d
*_i32(a,uint32(e)+24)=4096
aq=Fn25565(m,d,512)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
*_i32(a,uint32(e))=aq
if aq==0{ad= -901
goto R
}
*_i64(a,uint32(e)+104)= -4294963200
ac=0
*_i32(a,uint32(e)+28)=ac
*_i32(a,uint32(e)+20)=ac
*_i32(a,uint32(e)+12)=ac
*_i64(a,uint32(e)+4)=127
*_i64(a,uint32(e)+116)=4294967296
*_i64(a,uint32(e)+88)=0
r=ab+1128
s=24610599
*_i32(a,uint32(r)+16)=s
*_i32(a,uint32(r)+12)=s
*_i32(a,uint32(r)+8)=s
*_i32(a,uint32(r)+4)=s
*_i32(a,uint32(r))=s
t=ab+1148
u=24610599
*_i32(a,uint32(t)+16)=u
*_i32(a,uint32(t)+12)=u
*_i32(a,uint32(t)+8)=u
*_i32(a,uint32(t)+4)=u
*_i32(a,uint32(t))=u
N=0
*_u8(a,uint32(e)+124)=uint8(N)
aS=0
*_i64(a,uint32(e)+80)=aS
*_u16(a,uint32(e)+125)=uint16(N)
*_i32(a,uint32(e)+112)=N
*_i64(a,uint32(e)+96)=aS
ad=N
R:if ad==0{goto S
}
aH=ad
T:cb= *_i32(a,uint32(b))
Fn25545(m,cb+528)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
aI=aH
goto O
S:ar= *_i32(a,uint32(b))
j=ar+332
bG= *_i32(a,uint32(ar)+1468)
as=bG+16393
at=16394
bH=base.I32_div_u_s(as,at)
if uint32(as)<uint32(at){goto U
}
ae=bH
V:if ae==0{ag= -501
goto j
}
f=Fn25565(m,d,24)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
if f==0{ag= -901
goto j
}
v=24610599
*_i32(a,uint32(f)+20)=v
*_i32(a,uint32(f)+16)=v
*_i32(a,uint32(f)+12)=v
*_i32(a,uint32(f)+8)=v
*_i32(a,uint32(f)+4)=v
af=0
*_i32(a,uint32(f))=af
w=Fn25568(m,d,af,16394)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
if w==0{goto W
}
*_i32(a,uint32(f)+20)=w
*_i32(a,uint32(f)+4)=w
au=16394
*_i32(a,uint32(f)+8)=w+au
av=10
*_i32(a,uint32(j)+28)=av
*_i32(a,uint32(j)+8)=d
*_i32(a,uint32(j)+4)=f
*_i32(a,uint32(j))=f
aw=1
*_i32(a,uint32(j)+20)=aw
*_i32(a,uint32(j)+12)=au
*_i32(a,uint32(j)+24)=aw
*_i32(a,uint32(j)+16)=ae
ax=w+av
*_i32(a,uint32(f)+16)=ax
*_i32(a,uint32(f)+12)=ax
ag=af
j:ah=ag
X:if ah==0{goto Y
}
b9= *_i32(a,uint32(b))
Fn25546(m,b9+1088)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
aH=ah
goto T
W:Fn25566(m,d,f)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
ah= -901
goto X
U:ae=1
goto V
Y:ay= *_i32(a,uint32(l1)+112)
if ay!=0{goto Z
}
bM=m.G0
aA=16
l=bM-aA
m.G0=l
bN=m.G0
O=bN-aA
m.G0=O
bO= *(*int32)(unsafe.Add(a,_consts[88]))
aB=Fn37745(m,bO,1,O+8)
a=m.M
if aB!=0{goto aa
}
aC=0
*_i32(a,uint32(l)+12)=aC
aT= *_i64(a,uint32(O)+8)
aU=1000000000
aV=base.I64_div_u_s(aT,aU)
*_i64(a,uint32(l))=aV
co=aT-aV*aU
*_u32(a,uint32(l)+8)=uint32(co)
aD=aC
ab:m.G0=O+16
if aD== -1{goto ac
}
cq=int64(*_i32(a,uint32(l)+8))
cr= *_i64(a,uint32(l))
ai=cq+cr*1000000000
ad:m.G0=l+16
*_i64(a,uint32(n)+8)=ai
aZ=ai
ae:y= *_i32(a,uint32(b))
a0=0
*_i64(a,uint32(y)+24)=a0
*_i64(a,uint32(y)+16)=aZ
*_i32(a,uint32(y)+12)=d
*_i32(a,uint32(y)+8)=0
*_i64(a,uint32(y))=a0
z= *_i32(a,uint32(b))
bR= *_i32(a,uint32(z)+328)
Fn25462(m,bR,d)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
bT= *_i32(a,uint32(z)+328)
Fn25566(m,d,bT)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
aE=0
*_i32(a,uint32(z)+328)=aE
Fn25443(m,z+332)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
*_i32(a,uint32(z)+364)=0
bW= *_i32(a,uint32(b))
base.MemoryCopy(m,bW+1216,l1,int32(116))
aF= *_i32(a,uint32(b))
*_i32(a,uint32(aF)+1352)=l2
Fn25478(m,aF)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
P= *_i32(a,uint32(b))
bY= *(*int32)(unsafe.Add(a,_consts[89]))
if bY!=0{goto af
}
aG=P
ag:Q=aG+72
*_i32(a,uint32(Q)+16)=16558
*_i64(a,uint32(Q)+8)=0
*_i32(a,uint32(Q)+4)=d
*_i32(a,uint32(Q))=0
b2= *_i32(a,uint32(b))
R=b2+104
*_i32(a,uint32(R)+16)=16558
*_i64(a,uint32(R)+8)=0
*_i32(a,uint32(R)+4)=d
*_i32(a,uint32(R))=0
b3= *_i32(a,uint32(b))
S=b3+136
*_i32(a,uint32(S)+16)=16558
*_i64(a,uint32(S)+8)=0
*_i32(a,uint32(S)+4)=d
*_i32(a,uint32(S))=0
b4= *_i32(a,uint32(b))
T=b4+168
*_i32(a,uint32(T)+16)=16558
*_i64(a,uint32(T)+8)=0
*_i32(a,uint32(T)+4)=d
*_i32(a,uint32(T))=0
b5= *_i32(a,uint32(b))
U=b5+200
*_i32(a,uint32(U)+16)=16558
*_i64(a,uint32(U)+8)=0
*_i32(a,uint32(U)+4)=d
*_i32(a,uint32(U))=0
b6= *_i32(a,uint32(b))
V=b6+232
*_i32(a,uint32(V)+16)=16558
*_i64(a,uint32(V)+8)=0
*_i32(a,uint32(V)+4)=d
*_i32(a,uint32(V))=0
b7= *_i32(a,uint32(b))
W=b7+264
*_i32(a,uint32(W)+16)=16558
*_i64(a,uint32(W)+8)=0
*_i32(a,uint32(W)+4)=d
*_i32(a,uint32(W))=0
b8= *_i32(a,uint32(b))
X=b8+296
*_i32(a,uint32(X)+16)=16558
*_i64(a,uint32(X)+8)=0
*_i32(a,uint32(X)+4)=d
*_i32(a,uint32(X))=0
Y=aE
goto i
Z:az=8
m.T0[ay].(func(*base.Module,int32,int32))(m,n+az,az)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
cn= *_i64(a,uint32(n)+8)
aZ=cn
goto ae
aa: *(*int32)(unsafe.Add(a,_consts[18]))=aB
aD= -1
goto ab
ac:bP=m.G0
x=bP-16
m.G0=x
*_i64(a,uint32(x)+8)=0
aW=1000000000
bQ=Fn37745(m,0,aW,x+8)
a=m.M
cp= *_i64(a,uint32(x)+8)
aX=base.I64_div_u_s(cp,aW)
m.G0=x+16
if aX!= -1{goto ah
}
aY=0
ai:ai=aY
goto ad
ah:aY=aX*1000000000
goto ai
af: *_i32(a,uint32(P)+364)=3
*_i32(a,uint32(P)+492)=1
bZ=Fn25440(m,P+332,9836263,24)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
b1= *_i32(a,uint32(b))
aG=b1
goto ag
P:aJ= *_i32(a,uint32(A)+12)
*_i32(a,uint32(aJ)+1488)=1
*_i32(a,uint32(l0))=aJ
goto Q
}
func Fn25504(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,am,an,ao,e,ap,s,aq,ar,as,at,au,t,u,av,aw int32
var ax,ay,az,v,aA,aB,aC,aD,aE,w,aF,aG,aH,f,x,aI int32
var aJ,aK,aL,aM,y,z,aN,aO,aP,aQ,aR,h,aS,aT,A,aU int32
var aV,aW,aX,aY,B,aZ,a0,a1,a2,a3,a4,j,C,a5,c,a6 int32
var a7,k,a8,D,a9,ba,bb,bc,bd,E,F,be,bf,bg,bh,l int32
var G,bi,bj,bk,bl,bm,H,I,bn,bo,bp,bq,J,br,bs,bt int32
var bu,bv,K,L,bw,bx,by,bz,N,O,bA,bB,bC,bD,bE,P int32
var bF,bG,bH,bI,n,bJ,Q,bK,bL,bM,bN,bO,R,S,bP,bQ int32
var bR,bS,T,U,bT,bU,bV,bW,bX,V,W,bY,bZ,b0,b1,o int32
var X,b2,b3,b4,b5,b6,Y,Z,b7,b8,b9,ca,cb,cc,cd,p int32
var aa,ce,cf,cg,ch,ci,ab,ac,cj,ck,cl,ad,ae,cm,cn,co int32
var cp,cq,af,ag,cr,cs,ct,ah,cu,cv,ai,cw,cx,cy,cz,q int32
var cA,cB,cC,cD,i,cE,cF,cG,cH,cI,cJ,cK,cL,cM,cN,cO int32
var cP,aj,cQ,cR,cS,d,ak,r,cT,cU,cV,al,cW,cX,cY,b int32
g=0
am=m.G0
an=m.G4
if am-an<65536{goto o
}
ao=m.G0
e=ao-16
m.G0=e
ap= *_i32(a,uint32(l1)+4)
if ap!=0{goto p
}
ay=int32(*_u8(a,uint32(l1)+9))
if ay&1!=0{goto q
}
a2=int32(*_u8(a,uint32(l0)+1536))
if a2==0{goto r
}
s:a4= *_i32(a,uint32(l1)+12)
if a4!=0{goto t
}
u:cv= *_i32(a,uint32(l0)+1568)
if cv== -1{goto v
}
w:if l2!=0{goto h
}
ai=int32(*_u8(a,uint32(l0)+1624))
if ai&1!=0{goto h
}
cw= *_i32(a,uint32(l0)+492)
if cw==15{goto h
}
if ai&2!=0{goto i
}
cx= *_i32(a,uint32(l0)+24)
cy= *_i32(a,uint32(l0)+1452)
if cx!=cy{goto j
}
cz=int32(*_u8(a,uint32(l0)+1623))
q=int32(*_u8(a,uint32(l0)+1624))
if cz|q&8!=0{goto l
}
cA= *_i32(a,uint32(l0)+56)
if cA==0{goto l
}
cB= *_i32(a,uint32(l0)+1548)
cC= *_i32(a,uint32(l0)+1432)
if uint32(cC)<uint32(cB){goto j
}
if q&4!=0{goto i
}
j:ak=0
r=Fn25506(m,l0,1,ak,ak)
a=m.M
cT=m.ExcPending
if cT!=0{goto b
}
if r==0{goto h
}
if uint32(r)<4294966396{b=r
goto a
}
cU=Fn25500(m,l0,l1,-534,0)
a=m.M
cV=m.ExcPending
if cV!=0{goto b
}
b=cU
a:m.G0=e+16
return b
o:base.Wasm_trap_unreachable()
for{}
e:b=0
goto a
c:b= -902
goto a
p:s= *_i32(a,uint32(l0)+1236)
if s!=0{goto x
}
y:at=int32(*_u8(a,uint32(l0)+1624))
if at&1!=0{b=g
goto a
}
*_i32(a,uint32(l0)+492)=15
au= *_i32(a,uint32(l0)+1500)
t=1
u=Fn25474(m,l0,au,t,9436620,24,t)
a=m.M
av=m.ExcPending
if av!=0{goto b
}
if u!=0{b=u
goto a
}
aw=int32(*_u8(a,uint32(l0)+1624))
ax=aw|1
*_u8(a,uint32(l0)+1624)=uint8(ax)
b=0
goto a
x:aq= *_i32(a,uint32(l0)+1352)
ar=m.T0[s].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,-505,aq)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
if ar!=0{goto c
}
goto y
b:return 0
q:az= *_i32(a,uint32(l1)+12)
if az!=0{goto z
}
f= *_i32(a,uint32(l0)+1356)
if f==0{goto A
}
aQ= *_i32(a,uint32(f)+4)
aR= *_i32(a,uint32(f)+8)
h=Fn25502(m,l0,aQ,aR)
a=m.M
aS=m.ExcPending
if aS!=0{goto b
}
aT= *_i32(a,uint32(f))
*_i32(a,uint32(l0)+1356)=aT
A=l0+1332
aU= *_i32(a,uint32(f)+4)
Fn25566(m,A,aU)
a=m.M
aV=m.ExcPending
if aV!=0{goto b
}
Fn25566(m,A,f)
a=m.M
aW=m.ExcPending
if aW!=0{goto b
}
if h!=0{goto B
}
B= *_i32(a,uint32(l0)+1232)
if B==0{goto e
}
aZ= *_i32(a,uint32(l0)+1352)
a0=m.T0[B].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,aZ)
a=m.M
a1=m.ExcPending
if a1!=0{goto b
}
if a0==0{goto e
}
goto c
z:v= *_i32(a,uint32(l0)+1236)
if v!=0{goto C
}
D:aD=int32(*_u8(a,uint32(l0)+1624))
if aD&1!=0{b=g
goto a
}
*_i32(a,uint32(l0)+492)=15
aE= *_i32(a,uint32(l0)+1500)
w=Fn25474(m,l0,aE,6,9436666,30,1)
a=m.M
aF=m.ExcPending
if aF!=0{goto b
}
if w!=0{b=w
goto a
}
aG=int32(*_u8(a,uint32(l0)+1624))
aH=aG|1
*_u8(a,uint32(l0)+1624)=uint8(aH)
b=0
goto a
C:aA= *_i32(a,uint32(l0)+1352)
aB=m.T0[v].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,-522,aA)
a=m.M
aC=m.ExcPending
if aC!=0{goto b
}
if aB!=0{goto c
}
goto D
A:x= *_i32(a,uint32(l0)+1236)
if x!=0{goto E
}
F:aL=int32(*_u8(a,uint32(l0)+1624))
if aL&1!=0{b=g
goto a
}
*_i32(a,uint32(l0)+492)=15
aM= *_i32(a,uint32(l0)+1500)
y=1
z=Fn25474(m,l0,aM,y,9269182,24,y)
a=m.M
aN=m.ExcPending
if aN!=0{goto b
}
if z!=0{b=z
goto a
}
aO=int32(*_u8(a,uint32(l0)+1624))
aP=aO|1
*_u8(a,uint32(l0)+1624)=uint8(aP)
b=0
goto a
E:aI= *_i32(a,uint32(l0)+1352)
aJ=m.T0[x].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,-505,aI)
a=m.M
aK=m.ExcPending
if aK!=0{goto b
}
if aJ!=0{goto c
}
goto F
B:if h< -900{b=h
goto a
}
aX=Fn25500(m,l0,l1,h,0)
a=m.M
aY=m.ExcPending
if aY!=0{goto b
}
b=aX
goto a
r:a3=1
*_u8(a,uint32(l0)+1536)=uint8(a3)
*_i32(a,uint32(l0)+1548)= -1
goto s
t:j=4
C=g
G:a5= *_i32(a,uint32(l1)+16)
c=a5+j
a6= *_i32(a,uint32(c-4))
switch a6-1{case 0:goto H
case 1:goto I
case 2:goto J
case 3:goto K
case 4:goto L
case 5:goto M
default:case 7:goto N
case 8:goto O
}
d:ah=C+1
cu= *_i32(a,uint32(l1)+12)
if uint32(ah)<uint32(cu){j=j+8
C=ah
goto G
}
goto u
O:p= *_i32(a,uint32(c))
if 2<=uint32(p){goto P
}
ad= *_i32(a,uint32(l0)+1568)
if ad== -1{goto m
}
if ad==p{goto m
}
ae= *_i32(a,uint32(l0)+1236)
if ae!=0{goto Q
}
R:cp=int32(*_u8(a,uint32(l0)+1624))
if cp&1!=0{b=0
goto a
}
*_i32(a,uint32(l0)+492)=15
cq= *_i32(a,uint32(l0)+1500)
af=1
ag=Fn25474(m,l0,cq,af,9071857,58,af)
a=m.M
cr=m.ExcPending
if cr!=0{goto b
}
if ag!=0{b=ag
goto a
}
cs=int32(*_u8(a,uint32(l0)+1624))
ct=cs|1
*_u8(a,uint32(l0)+1624)=uint8(ct)
goto e
N:o= *_i32(a,uint32(c))
if 2<=uint32(o){goto S
}
ca=int32(*_u8(a,uint32(l0)+1623))
if ca!=0{goto k
}
if o!=0{goto k
}
cb= *_i32(a,uint32(l0)+1564)
if cb==0{goto k
}
cc=Fn25500(m,l0,l1,-505,9257732)
a=m.M
cd=m.ExcPending
if cd!=0{goto b
}
b=cc
goto a
M:b1= *_i32(a,uint32(c))
*_i32(a,uint32(l0)+1560)=b1
goto d
L:T= *_i32(a,uint32(c))
if uint32(T-16777216)<=4278206463{goto T
}
*_i32(a,uint32(l0)+1556)=T
goto d
K:N= *_i32(a,uint32(c))
if N<0{goto U
}
*_i32(a,uint32(e)+8)=N
*_i32(a,uint32(e)+4)=l0
bI= *_i32(a,uint32(l0)+1552)
*_i32(a,uint32(e)+12)=bI
n=Fn25434(m,l0,16562,e+4)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto b
}
if n< -900{b=n
goto a
}
if n!=0{goto V
}
bS= *_i32(a,uint32(c))
*_i32(a,uint32(l0)+1552)=bS
goto d
J:bz= *_i32(a,uint32(c))
*_i32(a,uint32(l0)+1548)=bz
goto d
I:l= *_i32(a,uint32(c))
if 2<=uint32(l){goto W
}
if l==0{goto n
}
bq=int32(*_u8(a,uint32(l0)+1623))
if bq!=0{goto n
}
J= *_i32(a,uint32(l0)+1236)
if J!=0{goto X
}
Y:bu=int32(*_u8(a,uint32(l0)+1624))
if bu&1!=0{b=0
goto a
}
*_i32(a,uint32(l0)+492)=15
bv= *_i32(a,uint32(l0)+1500)
K=1
L=Fn25474(m,l0,bv,K,8828477,41,K)
a=m.M
bw=m.ExcPending
if bw!=0{goto b
}
if L!=0{b=L
goto a
}
bx=int32(*_u8(a,uint32(l0)+1624))
by=bx|1
*_u8(a,uint32(l0)+1624)=uint8(by)
b=0
goto a
H:a7= *_i32(a,uint32(c))
k=Fn25547(m,l0+528,a7)
a=m.M
a8=m.ExcPending
if a8!=0{goto b
}
if k==0{bh= *_i32(a,uint32(c))
*_i32(a,uint32(l0)+1540)=bh
goto d
}
if k< -900{b=k
goto a
}
D= *_i32(a,uint32(l0)+1236)
if D!=0{goto Z
}
aa:bc=int32(*_u8(a,uint32(l0)+1624))
if bc&1!=0{goto e
}
*_i32(a,uint32(l0)+492)=15
bd= *_i32(a,uint32(l0)+1500)
E=0
F=Fn25474(m,l0,bd,9,E,E,1)
a=m.M
be=m.ExcPending
if be!=0{goto b
}
if F!=0{b=F
goto a
}
bf=int32(*_u8(a,uint32(l0)+1624))
bg=bf|1
*_u8(a,uint32(l0)+1624)=uint8(bg)
b=0
goto a
Z:a9= *_i32(a,uint32(l0)+1352)
ba=m.T0[D].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,-523,a9)
a=m.M
bb=m.ExcPending
if bb!=0{goto b
}
if ba!=0{goto c
}
goto aa
W:G= *_i32(a,uint32(l0)+1236)
if G!=0{goto ab
}
ac:bl=int32(*_u8(a,uint32(l0)+1624))
if bl&1!=0{b=0
goto a
}
*_i32(a,uint32(l0)+492)=15
bm= *_i32(a,uint32(l0)+1500)
H=1
I=Fn25474(m,l0,bm,H,9274340,37,H)
a=m.M
bn=m.ExcPending
if bn!=0{goto b
}
if I!=0{b=I
goto a
}
bo=int32(*_u8(a,uint32(l0)+1624))
bp=bo|1
*_u8(a,uint32(l0)+1624)=uint8(bp)
b=0
goto a
ab:bi= *_i32(a,uint32(l0)+1352)
bj=m.T0[G].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,-505,bi)
a=m.M
bk=m.ExcPending
if bk!=0{goto b
}
if bj!=0{goto c
}
goto ac
n: *_i32(a,uint32(l0)+1544)=l
goto d
X:br= *_i32(a,uint32(l0)+1352)
bs=m.T0[J].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,-505,br)
a=m.M
bt=m.ExcPending
if bt!=0{goto b
}
if bs!=0{goto c
}
goto Y
U:O= *_i32(a,uint32(l0)+1236)
if O!=0{goto ad
}
ae:bD=int32(*_u8(a,uint32(l0)+1624))
if bD&1!=0{b=0
goto a
}
*_i32(a,uint32(l0)+492)=15
bE= *_i32(a,uint32(l0)+1500)
P=Fn25474(m,l0,bE,3,9287169,48,1)
a=m.M
bF=m.ExcPending
if bF!=0{goto b
}
if P!=0{b=P
goto a
}
bG=int32(*_u8(a,uint32(l0)+1624))
bH=bG|1
*_u8(a,uint32(l0)+1624)=uint8(bH)
b=0
goto a
ad:bA= *_i32(a,uint32(l0)+1352)
bB=m.T0[O].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,-524,bA)
a=m.M
bC=m.ExcPending
if bC!=0{goto b
}
if bB!=0{goto c
}
goto ae
V:Q= *_i32(a,uint32(l0)+1236)
if Q!=0{goto af
}
ag:bN=int32(*_u8(a,uint32(l0)+1624))
if bN&1!=0{goto e
}
*_i32(a,uint32(l0)+492)=15
bO= *_i32(a,uint32(l0)+1500)
R=0
S=Fn25474(m,l0,bO,3,R,R,1)
a=m.M
bP=m.ExcPending
if bP!=0{goto b
}
if S!=0{b=S
goto a
}
bQ=int32(*_u8(a,uint32(l0)+1624))
bR=bQ|1
*_u8(a,uint32(l0)+1624)=uint8(bR)
b=0
goto a
af:bK= *_i32(a,uint32(l0)+1352)
bL=m.T0[Q].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,-524,bK)
a=m.M
bM=m.ExcPending
if bM!=0{goto b
}
if bL!=0{goto c
}
goto ag
T:U= *_i32(a,uint32(l0)+1236)
if U!=0{goto ah
}
ai:bW=int32(*_u8(a,uint32(l0)+1624))
if bW&1!=0{b=0
goto a
}
*_i32(a,uint32(l0)+492)=15
bX= *_i32(a,uint32(l0)+1500)
V=1
W=Fn25474(m,l0,bX,V,9287629,41,V)
a=m.M
bY=m.ExcPending
if bY!=0{goto b
}
if W!=0{b=W
goto a
}
bZ=int32(*_u8(a,uint32(l0)+1624))
b0=bZ|1
*_u8(a,uint32(l0)+1624)=uint8(b0)
b=0
goto a
ah:bT= *_i32(a,uint32(l0)+1352)
bU=m.T0[U].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,-505,bT)
a=m.M
bV=m.ExcPending
if bV!=0{goto b
}
if bU!=0{goto c
}
goto ai
S:X= *_i32(a,uint32(l0)+1236)
if X!=0{goto aj
}
ak:b5=int32(*_u8(a,uint32(l0)+1624))
if b5&1!=0{b=0
goto a
}
*_i32(a,uint32(l0)+492)=15
b6= *_i32(a,uint32(l0)+1500)
Y=1
Z=Fn25474(m,l0,b6,Y,9257803,50,Y)
a=m.M
b7=m.ExcPending
if b7!=0{goto b
}
if Z!=0{b=Z
goto a
}
b8=int32(*_u8(a,uint32(l0)+1624))
b9=b8|1
*_u8(a,uint32(l0)+1624)=uint8(b9)
b=0
goto a
aj:b2= *_i32(a,uint32(l0)+1352)
b3=m.T0[X].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,-505,b2)
a=m.M
b4=m.ExcPending
if b4!=0{goto b
}
if b3!=0{goto c
}
goto ak
k: *_i32(a,uint32(l0)+1564)=o
goto d
P:aa= *_i32(a,uint32(l0)+1236)
if aa!=0{goto al
}
am:ch=int32(*_u8(a,uint32(l0)+1624))
if ch&1!=0{b=0
goto a
}
*_i32(a,uint32(l0)+492)=15
ci= *_i32(a,uint32(l0)+1500)
ab=1
ac=Fn25474(m,l0,ci,ab,9220781,48,ab)
a=m.M
cj=m.ExcPending
if cj!=0{goto b
}
if ac!=0{b=ac
goto a
}
ck=int32(*_u8(a,uint32(l0)+1624))
cl=ck|1
*_u8(a,uint32(l0)+1624)=uint8(cl)
b=0
goto a
al:ce= *_i32(a,uint32(l0)+1352)
cf=m.T0[aa].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,-505,ce)
a=m.M
cg=m.ExcPending
if cg!=0{goto b
}
if cf!=0{goto c
}
goto am
m: *_i32(a,uint32(l0)+1568)=p
goto d
Q:cm= *_i32(a,uint32(l0)+1352)
cn=m.T0[ae].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,-505,cm)
a=m.M
co=m.ExcPending
if co!=0{goto b
}
if cn!=0{goto c
}
goto R
v: *_i32(a,uint32(l0)+1568)=0
goto w
h:al= *_i32(a,uint32(l0)+1232)
if al==0{goto e
}
cW= *_i32(a,uint32(l0)+1352)
cX=m.T0[al].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,cW)
a=m.M
cY=m.ExcPending
if cY!=0{goto b
}
if cX==0{goto e
}
goto c
i:cD=int32(*_u8(a,uint32(l0)+1624))
if cD&2!=0{d=0
goto g
}
i=1
cE= *_i32(a,uint32(l0)+328)
if cE!=0{d=i
goto g
}
cF= *_i32(a,uint32(l0)+32)
if cF!=0{d=i
goto g
}
cG= *_i32(a,uint32(l0)+44)
if cG!=0{d=i
goto g
}
cH=Fn25468(m,l0+72)
a=m.M
if cH==0{goto f
}
cI=Fn25468(m,l0+104)
a=m.M
if cI==0{goto f
}
cJ=Fn25468(m,l0+136)
a=m.M
if cJ==0{goto f
}
cK=Fn25468(m,l0+168)
a=m.M
if cK==0{goto f
}
cL=Fn25468(m,l0+200)
a=m.M
if cL==0{goto f
}
cM=Fn25468(m,l0+232)
a=m.M
if cM==0{goto f
}
cN=Fn25468(m,l0+264)
a=m.M
if cN==0{goto f
}
cO=Fn25468(m,l0+296)
a=m.M
if cO!=0{goto an
}
f:cP= *_i32(a,uint32(l0)+1516)
if 0<cP{d=i
goto g
}
an:aj=0
cQ= *_i32(a,uint32(l0)+56)
if cQ==aj{d=aj
goto g
}
cR= *_i32(a,uint32(l0)+1548)
cS= *_i32(a,uint32(l0)+1432)
d=base.B2i32(uint32(cS)<uint32(cR))
g:if d==0{goto h
}
goto j
l:if q&12==0{goto j
}
goto i
goto i
}
func Fn25745(m*base.Module,l0 int32)int32{a:=m.M
var aY,g,aZ,h,a0,a1,y,a2,a3,b,z,a4,d,c,a5,e int32
var A,B,a6,l,a7,C,a8,a9,ba,i,j,bb,D,bc,E,bd int32
var F,be,k,bf,bg,G,bh,H,bi,u,v,bj,I,bk,bl,n int32
var J,w,bm,K,bn,bo,L,bp,bq,N,br,bs,O,bt,o,bu int32
var bv,bw,bx,by,bz,p,q,bA,bB,bC,bD,r,P,Q,bE,bF int32
var R,S,bG,bH,T,U,bI,bJ,V,W,bK,bL,X,Y,bM,bN int32
var Z,aa,bO,bP,ab,ac,bQ,bR,ad,ae,bS,bT,af,bU,bV,ag int32
var bW,bX,ah,bY,bZ,ai,b0,b1,aj,b2,b3,ak,b4,b5,al,b6 int32
var b7,am,b8,b9,an,ca,cb,ao,cc,cd,ap,ce,cf,aq,cg,ch int32
var ar,ci,cj,as,ck,cl,at,cm,cn,au,co,cp,av,cq,cr,aw int32
var cs,ct,ax,cu,cv,ay,cw,cx,az,cy,cz,aA,cA,cB,aB,cC int32
var cD,aC,cE,cF,aD,cG,cH,aE,cI,cJ,aF,cK,cL,aG,cM,cN int32
var aH,cO,cP,aI,cQ,cR,aJ,cS,cT,aK,cU,cV,aL,cW,cX,aM int32
var cY,cZ,aN,c0,c1,aO,c2,c3,aP,c4,c5,aQ,c6,c7,aR,c8 int32
var c9,aS,da,db,dc,dd,de,df,f,s,t,dg,dh,di,dj,dk int32
var dl,dm,dn,aT,do,dp,dq,dr,aU,ds,dt,aV,du,dv,dw,dx int32
var dy,dz,aW,dA,x int32
var aX,dB,dC int64
_,_,_,_,_,_,_,_,_,_,_,_=a0,a8,bn,bp,bG,bI,bK,bM,bO,bQ,bS,dq
aY=m.G0
g=aY-32
m.G0=g
aZ=m.G0
h=aZ-16
m.G0=h
*_i64(a,uint32(h)+8)=0
aX=1000000000
a0=Fn37745(m,0,aX,h+8)
a=m.M
dB= *_i64(a,uint32(h)+8)
dC=base.I64_div_u_s(dB,aX)
m.G0=h+16
r:a1= *_i32(a,uint32(l0)+uint32(_consts[90]))
switch a1{case 0:goto s
default:case 2:goto b
case 3:goto c
}
t:P= *_i32(a,uint32(l0)+80)
if P==0{goto e
}
Q= *_i32(a,uint32(P)+8)
if Q==0{goto e
}
m.T0[Q].(func(*base.Module,int32,int32))(m,l0,l0+78728)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
e:bF=int32(*_u8(a,uint32(l0)+64))
if bF&4==0{goto f
}
R= *_i32(a,uint32(l0)+104)
if R==0{goto g
}
S= *_i32(a,uint32(R)+32)
if S==0{goto g
}
bG=m.T0[S].(func(*base.Module,int32,int32)int32)(m,l0,l0+108)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
g:T= *_i32(a,uint32(l0)+280)
if T==0{goto h
}
U= *_i32(a,uint32(T)+40)
if U==0{goto h
}
bI=m.T0[U].(func(*base.Module,int32,int32)int32)(m,l0,l0+284)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
h:V= *_i32(a,uint32(l0)+300)
if V==0{goto i
}
W= *_i32(a,uint32(V)+24)
if W==0{goto i
}
bK=m.T0[W].(func(*base.Module,int32,int32,int32)int32)(m,l0,1,l0+304)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
i:X= *_i32(a,uint32(l0)+288)
if X==0{goto j
}
Y= *_i32(a,uint32(X)+20)
if Y==0{goto j
}
bM=m.T0[Y].(func(*base.Module,int32,int32)int32)(m,l0,l0+296)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
j:Z= *_i32(a,uint32(l0)+224)
if Z==0{goto k
}
aa= *_i32(a,uint32(Z)+40)
if aa==0{goto k
}
bO=m.T0[aa].(func(*base.Module,int32,int32)int32)(m,l0,l0+228)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
k:ab= *_i32(a,uint32(l0)+244)
if ab==0{goto l
}
ac= *_i32(a,uint32(ab)+24)
if ac==0{goto l
}
bQ=m.T0[ac].(func(*base.Module,int32,int32,int32)int32)(m,l0,0,l0+248)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
l:ad= *_i32(a,uint32(l0)+232)
if ad==0{goto m
}
ae= *_i32(a,uint32(ad)+20)
if ae==0{goto m
}
bS=m.T0[ae].(func(*base.Module,int32,int32)int32)(m,l0,l0+240)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
m:af= *_i32(a,uint32(l0)+88)
if af==0{goto f
}
bU= *_i32(a,uint32(l0)+12)
m.T0[bU].(func(*base.Module,int32,int32))(m,af,l0)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
f:ag= *_i32(a,uint32(l0)+212)
if ag!=0{goto u
}
v:ah= *_i32(a,uint32(l0)+268)
if ah!=0{goto w
}
x:ai= *_i32(a,uint32(l0)+56)
if ai!=0{goto y
}
z:aj= *_i32(a,uint32(l0)+60)
if aj!=0{goto A
}
B:ak= *_i32(a,uint32(l0)+272)
if ak!=0{goto C
}
D:al= *_i32(a,uint32(l0)+308)
if al!=0{goto E
}
F:am= *_i32(a,uint32(l0)+312)
if am!=0{goto G
}
H:an= *_i32(a,uint32(l0)+316)
if an!=0{goto I
}
J:ao= *_i32(a,uint32(l0)+320)
if ao!=0{goto K
}
L:ap= *_i32(a,uint32(l0)+216)
if ap!=0{goto M
}
N:aq= *_i32(a,uint32(l0)+252)
if aq!=0{goto O
}
P:ar= *_i32(a,uint32(l0)+256)
if ar!=0{goto Q
}
R:as= *_i32(a,uint32(l0)+260)
if as!=0{goto S
}
T:at= *_i32(a,uint32(l0)+264)
if at!=0{goto U
}
V:au= *_i32(a,uint32(l0)+200)
if au!=0{goto W
}
X:av= *_i32(a,uint32(l0)+204)
if av!=0{goto Y
}
Z:aw= *_i32(a,uint32(l0)+uint32(_consts[91]))
if aw!=0{goto aa
}
ab:ax= *_i32(a,uint32(l0)+uint32(_consts[92]))
if ax!=0{goto ac
}
ad:ay= *_i32(a,uint32(l0)+uint32(_consts[93]))
if ay!=0{goto ae
}
af:az= *_i32(a,uint32(l0)+uint32(_consts[94]))
if az!=0{goto ag
}
ah:aA= *_i32(a,uint32(l0)+uint32(_consts[95]))
if aA!=0{goto ai
}
aj:aB= *_i32(a,uint32(l0)+uint32(_consts[96]))
if aB!=0{goto ak
}
al:aC= *_i32(a,uint32(l0)+uint32(_consts[97]))
if aC!=0{goto am
}
an:aD= *_i32(a,uint32(l0)+uint32(_consts[98]))
if aD!=0{goto ao
}
ap:aE= *_i32(a,uint32(l0)+uint32(_consts[99]))
if aE!=0{goto aq
}
ar:aF= *_i32(a,uint32(l0)+uint32(_consts[100]))
if aF!=0{goto as
}
at:aG= *_i32(a,uint32(l0)+uint32(_consts[101]))
if aG!=0{goto au
}
av:aH= *_i32(a,uint32(l0)+uint32(_consts[102]))
if aH!=0{goto aw
}
ax:aI= *_i32(a,uint32(l0)+uint32(_consts[103]))
if aI!=0{goto ay
}
az:aJ= *_i32(a,uint32(l0)+uint32(_consts[104]))
if aJ!=0{goto aA
}
aB:aK= *_i32(a,uint32(l0)+uint32(_consts[105]))
if aK!=0{goto aC
}
aD:aL= *_i32(a,uint32(l0)+uint32(_consts[106]))
if aL!=0{goto aE
}
aF:aM= *_i32(a,uint32(l0)+uint32(_consts[107]))
if aM!=0{goto aG
}
aH:aN= *_i32(a,uint32(l0)+uint32(_consts[108]))
if aN!=0{goto aI
}
aJ:aO= *_i32(a,uint32(l0)+uint32(_consts[109]))
if aO!=0{goto aK
}
aL:aP= *_i32(a,uint32(l0)+uint32(_consts[110]))
if aP!=0{goto aM
}
aN:aQ= *_i32(a,uint32(l0)+uint32(_consts[111]))
if aQ!=0{goto aO
}
aP:aR= *_i32(a,uint32(l0)+uint32(_consts[112]))
if aR!=0{goto aQ
}
aR:aS= *_i32(a,uint32(l0)+uint32(_consts[113]))
if aS!=0{goto aS
}
aT:dc= *_i32(a,uint32(l0)+uint32(_consts[114]))
if dc!=0{goto aU
}
n:f= *_i32(a,uint32(l0+324)+4)
if f!=0{goto aV
}
dn= *_i32(a,uint32(l0)+364)
if dn!=0{goto aW
}
aX:aU= *_i32(a,uint32(l0)+112)
if aU!=0{goto aY
}
aZ:aV= *_i32(a,uint32(l0)+368)
if aV==0{goto o
}
du=int32(*_u8(a,uint32(l0)+376))
if du&1==0{goto o
}
dv= *_i32(a,uint32(l0)+12)
m.T0[dv].(func(*base.Module,int32,int32))(m,aV,l0)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
o:dx= *_i32(a,uint32(l0)+12)
m.T0[dx].(func(*base.Module,int32,int32))(m,l0,l0)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
x=0
p:m.G0=g+32
return x
q:dz= *_i32(a,uint32(l0)+96)
if dz==0{goto a0
}
aW=Fn25744(m,l0,dC)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
if aW==0{goto r
}
x=aW
goto p
c:b= *_i32(a,uint32(l0+344)+4)
if b!=0{goto a1
}
*_i32(a,uint32(l0)+uint32(_consts[90]))=4
goto t
b:y= *_i32(a,uint32(l0+332)+4)
if y!=0{goto a2
}
*_i32(a,uint32(l0)+uint32(_consts[90]))=3
goto c
s: *_i32(a,uint32(l0)+uint32(_consts[90]))=2
goto b
a2:a2=Fn25596(m,y)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if a2!= -37{goto b
}
goto q
a:return 0
a1:z=0
a4=m.G0
d=a4-16
m.G0=d
c= *_i32(a,uint32(b)+12)
a5= *_i32(a,uint32(b)+16)
e=Fn37997(m,a5)
a=m.M
A=e+34
B= *_i32(a,uint32(b)+40)
if B==z{goto a3
}
if B!=2{O=z
goto a4
}
bl= *_i32(a,uint32(b)+44)
n=bl
a5:J=0
w=Fn25764(m,c,n,A,J,J)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if w!=0{goto a6
}
N=w
a7:br= *_i32(a,uint32(c)+12)
m.T0[br].(func(*base.Module,int32,int32))(m,n,c)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
*_i32(a,uint32(b)+40)=3
O=N
a4:bt= *_i32(a,uint32(b+24)+4)
o=bt
a8:if o!=0{goto a9
}
bx= *_i32(a,uint32(b)+16)
by= *_i32(a,uint32(c)+12)
m.T0[by].(func(*base.Module,int32,int32))(m,bx,c)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
p= *_i32(a,uint32(b))
q= *_i32(a,uint32(b)+4)
if q!=0{goto ba
}
bA= *_i32(a,uint32(b)+8)
*_i32(a,uint32(bA)+4)=p
bb:if p!=0{goto bc
}
bB= *_i32(a,uint32(b)+8)
*_i32(a,uint32(bB))=q
bd:bC= *_i32(a,uint32(c)+12)
m.T0[bC].(func(*base.Module,int32,int32))(m,b,c)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
r=O
d:m.G0=d+16
if r!= -37{goto c
}
goto q
a3:a6= *_i32(a,uint32(c)+4)
l=m.T0[a6].(func(*base.Module,int32,int32)int32)(m,A,c)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if l==0{goto be
}
*_i32(a,uint32(d)+12)=l+1
ba=80
*_u8(a,uint32(l))=uint8(ba)
i=d+12
j=20
bb= *_i32(a,uint32(i))
D=8
*_i32(a,uint32(bb))=int32(uint32((j^base.I32_rotr(j,int32(16)))&-16711936)>>(uint(D)%32))^base.I32_rotr(j,D)
bc= *_i32(a,uint32(i))
E=bc+4
*_i32(a,uint32(i))=E
base.MemoryCopy(m,E,int32(8999692),j)
bd= *_i32(a,uint32(i))
*_i32(a,uint32(i))=bd+j
F= *_i32(a,uint32(d)+12)
*_i32(a,uint32(d)+12)=F+1
be=0
*_u8(a,uint32(F))=uint8(be)
k=d+12
bf= *_i32(a,uint32(b)+16)
bg= *_i32(a,uint32(k))
G=8
*_i32(a,uint32(bg))=int32(uint32((e^base.I32_rotr(e,int32(16)))&-16711936)>>(uint(G)%32))^base.I32_rotr(e,G)
bh= *_i32(a,uint32(k))
H=bh+4
*_i32(a,uint32(k))=H
if e!=0{goto bf
}
bg:u=d+12
v= *_i32(a,uint32(b)+20)
bj= *_i32(a,uint32(u))
I=8
*_i32(a,uint32(bj))=int32(uint32((v^base.I32_rotr(v,int32(16)))&-16711936)>>(uint(I)%32))^base.I32_rotr(v,I)
bk= *_i32(a,uint32(u))
*_i32(a,uint32(u))=bk+4
*_i32(a,uint32(b)+40)=2
n=l
goto a5
be:C= -6
a8=Fn25714(m,c,C,8513561)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
r=C
goto d
bf:if e!=0{goto bh
}
bi:bi= *_i32(a,uint32(k))
*_i32(a,uint32(k))=bi+e
goto bg
bh:base.MemoryCopy(m,H,bf,e)
goto bi
a6:K= -37
if w==K{goto bj
}
L= -7
bp=Fn25714(m,c,L,8462663)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
*_i32(a,uint32(b)+40)=3
N=L
goto a7
bj:bn=Fn25714(m,c,-37,8463492)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
*_i32(a,uint32(b)+44)=n
r=K
goto d
a9:bu= *_i32(a,uint32(o))
bv=Fn25596(m,o)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
if bv!= -37{o=bu
goto a8
}
r= -37
goto d
ba: *_i32(a,uint32(q))=p
goto bb
bc: *_i32(a,uint32(p)+4)=q
goto bd
u:bW= *_i32(a,uint32(l0)+12)
m.T0[bW].(func(*base.Module,int32,int32))(m,ag,l0)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
goto v
w:bY= *_i32(a,uint32(l0)+12)
m.T0[bY].(func(*base.Module,int32,int32))(m,ah,l0)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
goto x
y:b0= *_i32(a,uint32(l0)+12)
m.T0[b0].(func(*base.Module,int32,int32))(m,ai,l0)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
goto z
A:b2= *_i32(a,uint32(l0)+12)
m.T0[b2].(func(*base.Module,int32,int32))(m,aj,l0)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
goto B
C:b4= *_i32(a,uint32(l0)+12)
m.T0[b4].(func(*base.Module,int32,int32))(m,ak,l0)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
goto D
E:b6= *_i32(a,uint32(l0)+12)
m.T0[b6].(func(*base.Module,int32,int32))(m,al,l0)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
goto F
G:b8= *_i32(a,uint32(l0)+12)
m.T0[b8].(func(*base.Module,int32,int32))(m,am,l0)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
goto H
I:ca= *_i32(a,uint32(l0)+12)
m.T0[ca].(func(*base.Module,int32,int32))(m,an,l0)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
goto J
K:cc= *_i32(a,uint32(l0)+12)
m.T0[cc].(func(*base.Module,int32,int32))(m,ao,l0)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
goto L
M:ce= *_i32(a,uint32(l0)+12)
m.T0[ce].(func(*base.Module,int32,int32))(m,ap,l0)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
goto N
O:cg= *_i32(a,uint32(l0)+12)
m.T0[cg].(func(*base.Module,int32,int32))(m,aq,l0)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
goto P
Q:ci= *_i32(a,uint32(l0)+12)
m.T0[ci].(func(*base.Module,int32,int32))(m,ar,l0)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
goto R
S:ck= *_i32(a,uint32(l0)+12)
m.T0[ck].(func(*base.Module,int32,int32))(m,as,l0)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
goto T
U:cm= *_i32(a,uint32(l0)+12)
m.T0[cm].(func(*base.Module,int32,int32))(m,at,l0)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
goto V
W:co= *_i32(a,uint32(l0)+12)
m.T0[co].(func(*base.Module,int32,int32))(m,au,l0)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
goto X
Y:cq= *_i32(a,uint32(l0)+12)
m.T0[cq].(func(*base.Module,int32,int32))(m,av,l0)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
goto Z
aa:cs= *_i32(a,uint32(l0)+12)
m.T0[cs].(func(*base.Module,int32,int32))(m,aw,l0)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
goto ab
ac:cu= *_i32(a,uint32(l0)+12)
m.T0[cu].(func(*base.Module,int32,int32))(m,ax,l0)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
goto ad
ae:cw= *_i32(a,uint32(l0)+12)
m.T0[cw].(func(*base.Module,int32,int32))(m,ay,l0)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
goto af
ag:cy= *_i32(a,uint32(l0)+12)
m.T0[cy].(func(*base.Module,int32,int32))(m,az,l0)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
goto ah
ai:cA= *_i32(a,uint32(l0)+12)
m.T0[cA].(func(*base.Module,int32,int32))(m,aA,l0)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
goto aj
ak:cC= *_i32(a,uint32(l0)+12)
m.T0[cC].(func(*base.Module,int32,int32))(m,aB,l0)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
goto al
am:cE= *_i32(a,uint32(l0)+12)
m.T0[cE].(func(*base.Module,int32,int32))(m,aC,l0)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
goto an
ao:cG= *_i32(a,uint32(l0)+12)
m.T0[cG].(func(*base.Module,int32,int32))(m,aD,l0)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
goto ap
aq:cI= *_i32(a,uint32(l0)+12)
m.T0[cI].(func(*base.Module,int32,int32))(m,aE,l0)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
goto ar
as:cK= *_i32(a,uint32(l0)+12)
m.T0[cK].(func(*base.Module,int32,int32))(m,aF,l0)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
goto at
au:cM= *_i32(a,uint32(l0)+12)
m.T0[cM].(func(*base.Module,int32,int32))(m,aG,l0)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
goto av
aw:cO= *_i32(a,uint32(l0)+12)
m.T0[cO].(func(*base.Module,int32,int32))(m,aH,l0)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
goto ax
ay:cQ= *_i32(a,uint32(l0)+12)
m.T0[cQ].(func(*base.Module,int32,int32))(m,aI,l0)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
goto az
aA:cS= *_i32(a,uint32(l0)+12)
m.T0[cS].(func(*base.Module,int32,int32))(m,aJ,l0)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
goto aB
aC:cU= *_i32(a,uint32(l0)+12)
m.T0[cU].(func(*base.Module,int32,int32))(m,aK,l0)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
goto aD
aE:cW= *_i32(a,uint32(l0)+12)
m.T0[cW].(func(*base.Module,int32,int32))(m,aL,l0)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
goto aF
aG:cY= *_i32(a,uint32(l0)+12)
m.T0[cY].(func(*base.Module,int32,int32))(m,aM,l0)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
goto aH
aI:c0= *_i32(a,uint32(l0)+12)
m.T0[c0].(func(*base.Module,int32,int32))(m,aN,l0)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
goto aJ
aK:c2= *_i32(a,uint32(l0)+12)
m.T0[c2].(func(*base.Module,int32,int32))(m,aO,l0)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
goto aL
aM:c4= *_i32(a,uint32(l0)+12)
m.T0[c4].(func(*base.Module,int32,int32))(m,aP,l0)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
goto aN
aO:c6= *_i32(a,uint32(l0)+12)
m.T0[c6].(func(*base.Module,int32,int32))(m,aQ,l0)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
goto aP
aQ:c8= *_i32(a,uint32(l0)+12)
m.T0[c8].(func(*base.Module,int32,int32))(m,aR,l0)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
goto aR
aS:da= *_i32(a,uint32(l0)+12)
m.T0[da].(func(*base.Module,int32,int32))(m,aS,l0)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
goto aT
aU:dd= *_i32(a,uint32(l0)+uint32(_consts[115]))
de= *_i32(a,uint32(l0)+12)
m.T0[de].(func(*base.Module,int32,int32))(m,dd,l0)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
goto n
aV:s= *_i32(a,uint32(f))
t= *_i32(a,uint32(f)+4)
if t!=0{goto bk
}
dg= *_i32(a,uint32(f)+8)
*_i32(a,uint32(dg)+4)=s
bl:if s!=0{goto bm
}
dh= *_i32(a,uint32(f)+8)
*_i32(a,uint32(dh))=t
bn:di= *_i32(a,uint32(f)+12)
dj= *_i32(a,uint32(l0)+12)
m.T0[dj].(func(*base.Module,int32,int32))(m,di,l0)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
dl= *_i32(a,uint32(l0)+12)
m.T0[dl].(func(*base.Module,int32,int32))(m,f,l0)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
goto n
bk: *_i32(a,uint32(t))=s
goto bl
bm: *_i32(a,uint32(s)+4)=t
goto bn
aW:aT= *_i32(a,uint32(l0)+352)
*_i32(a,uint32(g)+16)=0
do=Fn14043(m,aT,3,g+16)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
*_i32(a,uint32(g))=do& -5
dq=Fn14043(m,aT,4,g)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
goto aX
aY:ds= *_i32(a,uint32(l0)+12)
m.T0[ds].(func(*base.Module,int32,int32))(m,aU,l0)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
goto aZ
a0:x= -37
goto p
}
func Fn28618(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var Z,a6,a7,a8,a9,ba,bb,aa,ab,bc,bd,ac,be,bf,G,bg int32
var bh,bi,z,bj,bk,g,h,bl,t,bm,ad,A,bn,ae,af,ag int32
var ah,bo,bp,ai,p,aj,bq,br,ak,bs,u,al,am,an,j,bt int32
var v,H,bu,bv,f,i,bw,bx,w,by,ao,bz,bA,bB,ap,aq int32
var ar,as,at,au,av,bC,bD,aw,bE,ax,ay,bF,az,I,aA,aB int32
var J,bG,bH,aC,aD,K,L,aE,aF,aG,aH,aI,c,aJ,aK,aL int32
var aM,b,bI,bJ,bK,bL,bM,bN,aN,bO,N,aO,O,aP,bP,bQ int32
var bR,bS,bT,bU,bV,d,aQ,B,P,Q,R,aR,S,T,bW,bX int32
var aS,bY,aT,bZ,b0,U,b1,C,V,b2,aU,D,W,X,aV,E int32
var b3,aW,aX,b4,b5 int32
var b6,b7,e,Y,b8,aY,x,b9,ca,aZ,a0,cb,cc,a1,cd,ce int64
var q,a2,a3,a4,a5 int64
var cf float32
var k,F,l,n,o,y,r,s float64
_,_,_=bT,bU,bV
Z=int32(*_u8(a,uint32(l1)+1076))
a6=int32(*_u8(a,uint32(l0)+uint32(_consts[116])))
if Z!=a6{goto y
}
z:b6= *_i64(a,uint32(l1)+908)
*_i64(a,uint32(l0)+uint32(_consts[117]))=b6
b7= *_i64(a,uint32(l1)+924)
*_i64(a,uint32(l0)+uint32(_consts[118]))=b7
a7= *_i32(a,uint32(l1)+284)
*_i32(a,uint32(l0)+uint32(_consts[119]))=a7
a8= *_i32(a,uint32(l1)+904)
*_i32(a,uint32(l0)+uint32(_consts[120]))=a8
a9=int32(*_u8(a,uint32(l1)+304))
*_u8(a,uint32(l0)+uint32(_consts[121]))=uint8(a9)
ba= *_i32(a,uint32(l1)+916)
*_i32(a,uint32(l0)+uint32(_consts[122]))=ba
bb= *_i32(a,uint32(l1)+920)
*_i32(a,uint32(l0)+uint32(_consts[123]))=bb
aa=int32(*_u8(a,uint32(l1)+946))
*_i32(a,uint32(l0)+uint32(_consts[124]))=aa
ab= *_i32(a,uint32(l1)+932)
*_i32(a,uint32(l0)+uint32(_consts[125]))=ab
bc= *_i32(a,uint32(l1)+936)
*_i32(a,uint32(l0)+uint32(_consts[126]))=bc
bd=int32(*_u8(a,uint32(l1)+945))
*_u8(a,uint32(l0)+uint32(_consts[127]))=uint8(bd)
ac=int32(*_u8(a,uint32(l1)+944))
*_u8(a,uint32(l0)+uint32(_consts[128]))=uint8(ac)
if ac==1{goto A
}
if aa==0{goto q
}
if ab==0{goto q
}
*_i32(a,uint32(l0)+uint32(_consts[129]))=8
*_i64(a,uint32(l0)+uint32(_consts[130]))=4294967296
*_i64(a,uint32(l0)+uint32(_consts[131]))=85899345990000
*_i32(a,uint32(l0)+uint32(_consts[132]))=0
r:G=1
bg= *_i32(a,uint32(l1)+896)
if bg!=0{z=G
goto k
}
bh= *_i32(a,uint32(l1)+884)
if bh!=0{z=G
goto k
}
bi= *_i32(a,uint32(l1)+892)
if bi==2{z=G
goto k
}
cf= *_f32(a,uint32(l1)+1012)
z=base.F32_gt(cf,float32(0))
k: *_u8(a,uint32(l0)+uint32(_consts[133]))=uint8(z)
bj= *_i32(a,uint32(l0)+240)
if bj!=0{goto s
}
bk=int32(*_u8(a,uint32(l0)+uint32(_consts[134])))
g= *_i32(a,uint32(l1)+24)
h= *_i32(a,uint32(l1)+28)
bl= *_i32(a,uint32(l0)+uint32(_consts[135]))
t=12
bm= *_i32(a,uint32(l1)+288)
switch bm{case 0:f=t
goto a
case 1:goto B
default:}
ad=int32(*_u8(a,uint32(l1)+241))
A=int32(*_u8(a,uint32(l1)+1096))
if A==2{goto C
}
D:if 1<bl{f=t
goto a
}
if ad&255==6{f=t
goto a
}
bn=int32(*_u8(a,uint32(l1)+252))
if bn!=0{goto E
}
if A==1{goto F
}
j=15
bt= *_i32(a,uint32(l1)+268)
if bt!=0{f=j
goto a
}
if g<h{goto G
}
v=h
H:H= *_i32(a,uint32(l1)+1036)
if base.B2i32(v<=480)&base.B2i32(0<H)!=0{goto l
}
if base.B2i32(v<481)==base.B2i32(v<1081){goto t
}
if A!=0{goto t
}
bu=int32(*_u8(a,uint32(l1)+1097))
if bu!=1{f=j
goto a
}
if H<5{f=j
goto a
}
bv= *_i32(a,uint32(l1)+1032)
if 1<bv{goto l
}
f=j
a:i=f
c: *_u8(a,uint32(l0)+uint32(_consts[134]))=uint8(i)
bw=int32(*_u8(a,uint32(i)+uint32(_consts[136])))
*_i32(a,uint32(l0)+uint32(_consts[137]))=bw
bx=int32(*_u8(a,uint32(i)+uint32(_consts[138])))
*_i32(a,uint32(l0)+uint32(_consts[139]))=bx
w=0
I:if w!=32{goto J
}
if l2==0{goto u
}
if bk&255==i{goto u
}
bA=1
*_u8(a,uint32(l2))=uint8(bA)
u:bB= *_i32(a,uint32(l0)+240)
if bB!=0{goto s
}
ap=0
aq= *_i32(a,uint32(l0)+uint32(_consts[140]))
ar= *_i32(a,uint32(l0)+uint32(_consts[135]))
as=1
at=aq*ar-as
if uint32(as)<uint32(aq){goto K
}
au=ap
L:if 1<uint32(ar){goto M
}
av=au
N: *_i32(a,uint32(l0)+uint32(_consts[141]))=av
bC= *_i32(a,uint32(l0)+uint32(_consts[142]))
if bC==0{goto O
}
aw=ap
P:bE=int32(*_u8(a,uint32(l1)+301))
if bE==0{goto Q
}
az=0
*_u8(a,uint32(l0)+uint32(_consts[143]))=uint8(az)
I=az
v:aA=2
*_u8(a,uint32(l0)+uint32(_consts[144]))=uint8(aA)
*_u8(a,uint32(l0)+uint32(_consts[145]))=uint8(aA)
aB=I&1
*_u8(a,uint32(l0)+uint32(_consts[146]))=uint8(aB)
J=int32(*_u8(a,uint32(l1)+307))
*_i32(a,uint32(l0)+uint32(_consts[147]))=J
if aB==0{goto R
}
K=0
*_i32(a,uint32(l0)+uint32(_consts[147]))=K
*_u8(a,uint32(l0)+uint32(_consts[148]))=uint8(K)
L=K
aE= -1
S: *_i32(a,uint32(l0)+uint32(_consts[149]))=aE
aF= *_i32(a,uint32(l1)+32)
if aF==0{goto T
}
c=aF
U: *_i32(a,uint32(l0)+uint32(_consts[150]))=c
aJ= *_i32(a,uint32(l1)+36)
if aJ==0{goto V
}
b=aJ
W: *_i64(a,uint32(l0)+uint32(_consts[151]))=60129542159
*_i32(a,uint32(l0)+uint32(_consts[152]))=b
bI=int32(*_u8(a,uint32(l1)+306))
*_u8(a,uint32(l0)+uint32(_consts[153]))=uint8(bI)
bJ=int32(*_u8(a,uint32(l1)+272))
*_u8(a,uint32(l0)+uint32(_consts[154]))=uint8(bJ)
bK=int32(*_u8(a,uint32(l1)+300))
*_u8(a,uint32(l0)+uint32(_consts[155]))=uint8(bK)
bL=int32(*_u8(a,uint32(l1)+964))
*_u8(a,uint32(l0)+uint32(_consts[156]))=uint8(bL)
bM=int32(*_u8(a,uint32(l1)+984))
*_i32(a,uint32(l0)+uint32(_consts[157]))=L&bM
bN=int32(*_u8(a,uint32(l1)+308))
*_i32(a,uint32(l0)+uint32(_consts[158]))=L&bN
aN=0
bO= *_i32(a,uint32(l1)+296)
*_u8(a,uint32(l0)+uint32(_consts[159]))=uint8(base.B2i32(bO!=aN))
N=1
if b<=N{goto X
}
aO=32-base.I32_clz(b-N)
Y: *_i32(a,uint32(l0)+uint32(_consts[160]))=aO
O=1
if c<=O{goto Z
}
aP=32-base.I32_clz(c-O)
aa: *_i32(a,uint32(l0)+uint32(_consts[161]))=aP
bP=int32(*_u8(a,uint32(l1)+310))
*_u8(a,uint32(l0)+uint32(_consts[162]))=uint8(bP)
bQ=int32(*_u8(a,uint32(l1)+985))
*_u8(a,uint32(l0)+uint32(_consts[163]))=uint8(bQ)
bR=int32(*_u8(a,uint32(l1)+967))
*_u8(a,uint32(l0)+uint32(_consts[164]))=uint8(bR)
bS=int32(*_u8(a,uint32(l1)+968))
*_u8(a,uint32(l0)+uint32(_consts[165]))=uint8(bS)
k= *_f64(a,uint32(l1))
e=base.I64_extend_i32_s(b)*base.I64_extend_i32_s(c)
if e<=147456{goto ab
}
if 278784<uint64(e){goto ac
}
l=base.F64_mul(k,base.F64_convert_i64_u(e))
m:if 1584<b{n=l
goto d
}
if 2816<c{n=l
goto d
}
if base.F64_le(l,float64(8.36352e+06))==0{n=l
goto d
}
d=1
b:aQ=0
B=aQ
P=aQ
ad:if B!=32{goto ae
}
U=0
b1= *_i32(a,uint32(l0)+uint32(_consts[141]))
if b1!=0{goto af
}
*_i32(a,uint32(l0)+uint32(_consts[166]))=0
aX=U
ag: *_u8(a,uint32(l0)+uint32(_consts[167]))=uint8(aX)
s:b4= *_i32(a,uint32(l0)+uint32(_consts[124]))
b5=int32(*_u8(a,uint32(l0)+uint32(_consts[146])))
*_i32(a,uint32(l0)+uint32(_consts[124]))=b4&base.B2i32(b5==0)
Fn28619(m,l0)
a=m.M
x= *_i64(a,uint32(l1)+144)
b9= *_i64(a,uint32(l1)+120)
ca=base.I64_div_s(x*b9,int64(1000))
*_i64(a,uint32(l0)+uint32(_consts[168]))=ca
aZ= *_i64(a,uint32(l1)+136)
a0= *_i64(a,uint32(l1)+128)
if a0==0{goto ah
}
cc=base.I64_div_s(x*a0,int64(1000))
a1=cc
ai: *_i64(a,uint32(l0)+uint32(_consts[169]))=a1
if aZ==0{goto aj
}
ce=base.I64_div_s(x*aZ,int64(1000))
q=ce
ak: *_i64(a,uint32(l0)+uint32(_consts[170]))=q
a2= *_i64(a,uint32(l0)+uint32(_consts[171]))
if a2<q{goto al
}
a3=q
am: *_i64(a,uint32(l0)+uint32(_consts[171]))=a3
a4= *_i64(a,uint32(l0)+uint32(_consts[172]))
if a4<q{goto an
}
a5=q
ao: *_i64(a,uint32(l0)+uint32(_consts[172]))=a5
return
y: *_u8(a,uint32(l0)+uint32(_consts[116]))=uint8(Z)
goto z
A:be=1
*_u8(a,uint32(l0)+uint32(_consts[173]))=uint8(be)
bf= *_i32(a,uint32(l1)+940)
*_i32(a,uint32(l0)+uint32(_consts[174]))=bf
*_i32(a,uint32(l0)+uint32(_consts[175]))=10
*_i64(a,uint32(l0)+uint32(_consts[176]))=42949672976
*_i32(a,uint32(l0)+uint32(_consts[129]))=8
*_i64(a,uint32(l0)+uint32(_consts[130]))=4294967296
*_i64(a,uint32(l0)+uint32(_consts[131]))=193273528365000
*_i32(a,uint32(l0)+uint32(_consts[132]))=1
goto r
q: *_i32(a,uint32(l0)+uint32(_consts[129]))=10
goto r
B:i=15
goto c
C:if uint32((ad-3)&255)<2{f=t
goto a
}
goto D
E:ae= *_i32(a,uint32(l1)+24)
af= *_i32(a,uint32(l1)+28)
if ae<af{goto ap
}
ag=af
aq:if 720<ag{goto ar
}
ah=12
as:i=ah
goto c
ap:ag=ae
goto aq
ar:ah=15
goto as
F:bo= *_i32(a,uint32(l1)+892)
if bo==1{goto at
}
if g<h{goto au
}
am=h
av:if 720<am{goto aw
}
an=12
ax:i=an
goto c
at:bp=int32(*_u8(a,uint32(l1)+1097))
if bp==0{goto ay
}
if g<h{goto az
}
p=h
aA:if p<720{u=p
goto e
}
aj= *_i32(a,uint32(l1)+1032)
if aj<4{u=p
goto e
}
bq= *_i32(a,uint32(l1)+348)
br= *_i32(a,uint32(l1)+352)
ak=int32(1)<<(uint(bq)%32)<<(uint(br)%32)
if aj<ak{u=p
goto e
}
bs=base.I32_div_s(g*h,ak<<14)
if bs<40{f=t
goto a
}
u=p
e:if 719<u{goto aB
}
al=12
aC:i=al
goto c
ay:if g<h{goto aD
}
ai=h
aE:u=ai
goto e
aD:ai=g
goto aE
az:p=g
goto aA
aB:al=15
goto aC
au:am=g
goto av
aw:an=15
goto ax
l:f=12
goto a
G:v=g
goto H
t:if A!=2{f=j
goto a
}
if 2159<v{f=j
goto a
}
if H<9{f=j
goto a
}
goto l
J:by= *_i32(a,uint32(l1)+1024)
ao=1
bz=int32(uint32(by)>>(uint(w)%32))&ao
*_u8(a,uint32(l0+w)+uint32(_consts[177]))=uint8(bz)
w=w+ao
goto I
K:au=at
goto L
M:av=at
goto N
O:bD= *_i32(a,uint32(l0)+uint32(_consts[178]))
aw=base.B2i32(bD==0)
goto P
Q:ax= *_i32(a,uint32(l1)+12)
ay=1
*_u8(a,uint32(l0)+uint32(_consts[143]))=uint8(base.B2i32(ax==ay))
if ax!=ay{I=0
goto v
}
bF=int32(*_u8(a,uint32(l1)+305))
I=bF^1
goto v
R:bG=int32(*_u8(a,uint32(l1)+876))
if bG!=0{goto aF
}
bH=int32(*_u8(a,uint32(l1)+302))
aC=aw&bH
aG: *_u8(a,uint32(l0)+uint32(_consts[148]))=uint8(aC)
if J!=0{goto aH
}
aD= -1
aI:L=J
aE=aD
goto S
aF:aC=0
goto aG
aH:aD=6
goto aI
T:aG= *_i32(a,uint32(l0)+uint32(_consts[150]))
aH= *_i32(a,uint32(l1)+24)
if aH<aG{goto aJ
}
aI=aH
aK:c=aI
goto U
aJ:aI=aG
goto aK
V:aK= *_i32(a,uint32(l0)+uint32(_consts[152]))
aL= *_i32(a,uint32(l1)+28)
if aL<aK{goto aL
}
aM=aL
aM:b=aM
goto W
aL:aM=aK
goto aM
X:aO=N
goto Y
Z:aP=O
goto aa
f:d=31
goto b
g:bV=base.B2i32(8704<b)
if 8704<b{goto n
}
if 16384<c{goto n
}
if base.F64_le(s,float64(1.06954752e+09))==0{goto n
}
d=16
goto b
aN:if 35651584<uint64(e){goto f
}
s=base.F64_mul(k,base.F64_convert_i64_u(e))
goto g
h:r=base.F64_mul(k,base.F64_convert_i64_s(e))
bU=base.B2i32(4352<b)
if 4352<b{goto o
}
if 8192<c{goto o
}
if base.F64_le(r,float64(2.6738688e+08))==0{goto o
}
d=12
goto b
aO:if 8912896<uint64(e){goto aN
}
goto h
i:bT=base.B2i32(3456<b)
if 3456<b{goto p
}
if 6144<c{goto p
}
if base.F64_le(y,float64(7.077888e+07))==0{goto p
}
d=8
goto b
aP:if 2359296<uint64(e){goto aO
}
y=base.F64_mul(k,base.F64_convert_i64_u(e))
goto i
j:if 3096<b{y=o
goto i
}
if 5504<c{y=o
goto i
}
if base.F64_le(o,float64(3.195072e+07))==0{y=o
goto i
}
d=5
goto b
aQ:if 1065024<uint64(e){goto aP
}
o=base.F64_mul(k,base.F64_convert_i64_u(e))
goto j
d:if 2448<b{o=n
goto j
}
if 4352<c{o=n
goto j
}
if base.F64_le(n,float64(1.997568e+07))==0{o=n
goto j
}
d=4
goto b
ac:if 665856<uint64(e){goto aQ
}
n=base.F64_mul(k,base.F64_convert_i64_u(e))
goto d
ab:F=base.F64_mul(k,base.F64_convert_i64_s(e))
if 1152<b{l=F
goto m
}
if 2048<c{l=F
goto m
}
if base.F64_le(F,float64(4.42368e+06))==0{l=F
goto m
}
d=aN
goto b
p:if 3456<b{goto h
}
if 6144<c{goto h
}
if base.F64_le(y,float64(1.4155776e+08))==0{goto h
}
d=9
goto b
o:if 4352<b{goto w
}
if 8192<c{goto w
}
if base.F64_le(r,float64(5.3477376e+08))!=0{d=13
goto b
}
w:if 4352<b{s=r
goto g
}
if 8192<c{s=r
goto g
}
if base.F64_le(r,float64(1.06954752e+09))==0{s=r
goto g
}
d=14
goto b
n:if 8704<b{goto x
}
if 16384<c{goto x
}
if base.F64_le(s,float64(2.13909504e+09))!=0{d=17
goto b
}
x:if 8704<b{goto f
}
if 16384<c{goto f
}
if base.F64_le(s,float64(4.27819008e+09))==0{goto f
}
d=18
goto b
ae:Q=l0+B
R=int32(*_u8(a,uint32(Q)+uint32(_consts[179])))
if uint32(d)<uint32(R){goto aR
}
aR=d
aS:if uint32(R)<28{goto aT
}
S=d
aU: *_u8(a,uint32(Q)+uint32(_consts[180]))=uint8(S)
T=l0+P
bW=int32(*_i8(a,uint32(l0)+uint32(_consts[116])))
bX=int32(*_u8(a,uint32(Q)+uint32(_consts[177])))
aS=2
bY= *_i32(a,uint32(bW<<(uint(aS)%32))+uint32(_consts[181]))
if bX!=0{goto aV
}
aT=25341808
aW:bZ= *_i32(a,uint32(S&255<<(uint(aS)%32)+aT))
Y=base.I64_extend_i32_s(bY*bZ)*1000
*_i64(a,uint32(T)+uint32(_consts[182]))=Y
if Y==0{goto aX
}
aY=Y
aY: *_i64(a,uint32(T)+uint32(_consts[183]))=aY
B=B+1
P=P+48
goto ad
aR:aR=R
goto aS
aT:S=aR
goto aU
aV:aT=25341648
goto aW
aX:Fn26098(m,l0+51768,5,9454891,0)
a=m.M
b0=m.ExcPending
if b0==0{b8= *_i64(a,uint32(T)+uint32(_consts[182]))
aY=b8
goto aY
}
return
af:C=U
V=U
aZ:b2= *_i32(a,uint32(l0)+uint32(_consts[135]))
if uint32(b2)<=uint32(C){aX=1
goto ag
}
aU=0
D=aU
W=l0+49924+V<<2
X=aU
a0:aV= *_i32(a,uint32(l0)+uint32(_consts[140]))
if!(uint32(aV)<=uint32(X)){E= -1
b3= *_i32(a,uint32(l0)+uint32(_consts[135]))
*_i32(a,uint32(W))=int32(int64(E<<(uint(D+aV)%32))^int64(E))|int32(int64(E<<(uint(b3-C)%32))^int64(E))<<8
aW=1
D=D-aW
W=W+4
X=X+aW
goto a0
}
C=C+1
V=V-D
goto aZ
ah:cb=base.I64_div_s(x,int64(8))
a1=cb
goto ai
aj:cd=base.I64_div_s(x,int64(8))
q=cd
goto ak
al:a3=a2
goto am
an:a5=a4
goto ao
}
func Fn30640(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var bS,bT,bU,bV,A,f,n,p,bW,q,b,c,bX,bY,B,bZ int32
var b0,C,h,D,i,E,b1,r,b2,s,F,b3,b4,G,b5,b6 int32
var H,I,j,J,k,K,L,g,N,b7,b8,O,b9,ca,P,Q int32
var R,cb,cc,S,cd,ce,T,cf,cg,U,V,W,X,Y,Z,aa int32
var ab,ch,ci,ac,cj,ck,ad,ae,af,cl,cm,ag,cn,co,ah,cp int32
var cq,ai,aj,ak,al,am,an,cr,cs,ao,ct,cu,ap,aq,ar,cv int32
var cw,as,cx,cy,at,cz,cA,au,av,aw,ax,ay,az,aA,cB,cC int32
var aB,cD,cE,aC,aD,aE,cF,cG,aF,cH,cI,aG,aH,cJ,cK,aI int32
var aJ,aK,aL,t,u,aM,aN,aO,aP,d,e,cL,cM,l,aQ,aR int32
var cN,cO,o,cP,cQ,v,aS,aT,aU,aV,aW,aX,aY,aZ,a0,a1 int32
var a2,a3,a4,a5,a6,a7,a8,a9,ba,bb,bc,cR,cS,bd,be,cT int32
var cU,cV,cW,w,z,bf,bg,bh,bi,bj,bk,bl,bm,bn,bo,bp int32
var cX,cY,bq,br,cZ,c0,c1,c2,x,bs,bt,bu,bv,bw,bx,by int32
var bz,bA,bB,bC,c3,c4,bD,bE,c5,c6,c7,c8,y,bF,bG,bH int32
var bI,bJ,bK,bL,bM,bN,bO,bP,c9,da,bQ,bR,db,dc,dd int32
bS= *_i32(a,uint32(l0)+324)
bT= *_i32(a,uint32(l0)+420)
bU= *_i32(a,uint32(bT)+124)
if bU==8{bV= *_i32(a,uint32(l0)+212)
if bV==12{A=16
}else{A=1
}
f=A
}else{f=1
}
n=1
p=l4<<(uint(n)%32)
bW= *_i32(a,uint32(l3))
q=p+bW
b=bS+4096
c= *_i32(a,uint32(l1)+80)
bX= *_i32(a,uint32(c)+108)
bY=int32(*_i16(a,uint32(l2)+54))
B=bX*(f*bY)
bZ= *_i32(a,uint32(c)+44)
b0=int32(*_i16(a,uint32(l2)+22))
C=bZ*(f*b0)
h=6810
D=(B+C)*h
i=4209
E=D+C*i
b1= *_i32(a,uint32(c)+12)
r=f<<13
b2=int32(*_i16(a,uint32(l2)+6))
s=2048
F=b1*(r*b2)|s
b3= *_i32(a,uint32(c)+76)
b4=int32(*_i16(a,uint32(l2)+38))
G=b3*(f*b4)
b5= *_i32(a,uint32(c)+140)
b6=int32(*_i16(a,uint32(l2)+70))
H=b5*(f*b6)
I=G-H
j=2896
J=F+I*j
k=6476
K=(G+H)*k
L=J+K
g=12
N=(E+L)>>(uint(g)%32)
b7= *_i32(a,uint32(c)+100)
b8=int32(*_i16(a,uint32(l2)+50))
O=b7*(f*b8)
b9= *_i32(a,uint32(c)+36)
ca=int32(*_i16(a,uint32(l2)+18))
P=b9*(f*ca)
Q=(O+P)*h
R=Q+P*i
cb= *_i32(a,uint32(c)+4)
cc=int32(*_i16(a,uint32(l2)+2))
S=cb*(r*cc)|s
cd= *_i32(a,uint32(c)+68)
ce=int32(*_i16(a,uint32(l2)+34))
T=cd*(f*ce)
cf= *_i32(a,uint32(c)+132)
cg=int32(*_i16(a,uint32(l2)+66))
U=cf*(f*cg)
V=T-U
W=S+V*j
X=(T+U)*k
Y=W+X
Z=(R+Y)>>(uint(g)%32)
aa=(N+Z)*h
ab=aa+Z*i
ch= *_i32(a,uint32(c)+104)
ci=int32(*_i16(a,uint32(l2)+52))
ac=ch*(f*ci)
cj= *_i32(a,uint32(c)+40)
ck=int32(*_i16(a,uint32(l2)+20))
ad=cj*(f*ck)
ae=(ac+ad)*h
af=ae+ad*i
cl= *_i32(a,uint32(c)+8)
cm=int32(*_i16(a,uint32(l2)+4))
ag=cl*(r*cm)|s
cn= *_i32(a,uint32(c)+72)
co=int32(*_i16(a,uint32(l2)+36))
ah=cn*(f*co)
cp= *_i32(a,uint32(c)+136)
cq=int32(*_i16(a,uint32(l2)+68))
ai=cp*(f*cq)
aj=ah-ai
ak=ag+aj*j
al=(ah+ai)*k
am=ak+al
an=(af+am)>>(uint(g)%32)
cr= *_i32(a,uint32(c)+112)
cs=int32(*_i16(a,uint32(l2)+56))
ao=cr*(f*cs)
ct= *_i32(a,uint32(c)+48)
cu=int32(*_i16(a,uint32(l2)+24))
ap=ct*(f*cu)
aq=(ao+ap)*h
ar=aq+ap*i
cv= *_i32(a,uint32(c)+16)
cw=int32(*_i16(a,uint32(l2)+8))
as=cv*(r*cw)|s
cx= *_i32(a,uint32(c)+80)
cy=int32(*_i16(a,uint32(l2)+40))
at=cx*(f*cy)
cz= *_i32(a,uint32(c)+144)
cA=int32(*_i16(a,uint32(l2)+72))
au=cz*(f*cA)
av=at-au
aw=as+av*j
ax=(at+au)*k
ay=aw+ax
az=(ar+ay)>>(uint(g)%32)
aA=an-az
cB= *_i32(a,uint32(c)+96)
cC=int32(*_i16(a,uint32(l2)+48))
aB=cB*(f*cC)
cD= *_i32(a,uint32(c)+32)
cE=int32(*_i16(a,uint32(l2)+16))
aC=cD*(f*cE)
aD=(aB+aC)*h
aE=aD+aC*i
cF= *_i32(a,uint32(c)+64)
cG=int32(*_i16(a,uint32(l2)+32))
aF=cF*(f*cG)
cH= *_i32(a,uint32(c)+128)
cI=int32(*_i16(a,uint32(l2)+64))
aG=cH*(f*cI)
aH=aF-aG
cJ= *_i32(a,uint32(c))
cK=int32(*_i16(a,uint32(l2)))
aI=cJ*(r*cK)|s
aJ=aH*j+aI
aK=(aG+aF)*k
aL=aJ+aK
t= -8192
u=65536
aM=(aE+aL)<<(uint(n)%32)&t+u
aN=aA*j+aM
aO=(an+az)*k
aP=aN+aO
d=16
e=32766
cL=int32(*_u16(a,uint32(b+int32(uint32(ab+aP)>>(uint(d)%32))&e)))
*_u16(a,uint32(q))=uint16(cL)
cM=int32(*_u16(a,uint32(b+int32(uint32(aP-ab)>>(uint(d)%32))&e)))
*_u16(a,uint32(q)+8)=uint16(cM)
l= -17828
aQ=aa+N*l
aR=aN-aO
cN=int32(*_u16(a,uint32(b+int32(uint32(aQ+aR)>>(uint(d)%32))&e)))
*_u16(a,uint32(q)+2)=uint16(cN)
cO=int32(*_u16(a,uint32(b+int32(uint32(aR-aQ)>>(uint(d)%32))&e)))
*_u16(a,uint32(q)+6)=uint16(cO)
o=2147472064
cP=int32(*_u16(a,uint32(b+int32(uint32(aA*o+aM)>>(uint(d)%32))&e)))
*_u16(a,uint32(q)+4)=uint16(cP)
cQ= *_i32(a,uint32(l3)+4)
v=cQ+p
aS=D+B*l
aT=J-K
aU=(aS+aT)>>(uint(g)%32)
aV=Q+O*l
aW=W-X
aX=(aV+aW)>>(uint(g)%32)
aY=(aU+aX)*h
aZ=aY+aX*i
a0=ae+ac*l
a1=ak-al
a2=(a0+a1)>>(uint(g)%32)
a3=aq+ao*l
a4=aw-ax
a5=(a3+a4)>>(uint(g)%32)
a6=a2-a5
a7=aD+aB*l
a8=aJ-aK
a9=(a7+a8)<<(uint(n)%32)&t+u
ba=a6*j+a9
bb=(a2+a5)*k
bc=ba+bb
cR=int32(*_u16(a,uint32(b+int32(uint32(aZ+bc)>>(uint(d)%32))&e)))
*_u16(a,uint32(v))=uint16(cR)
cS=int32(*_u16(a,uint32(b+int32(uint32(bc-aZ)>>(uint(d)%32))&e)))
*_u16(a,uint32(v)+8)=uint16(cS)
bd=aY+aU*l
be=ba-bb
cT=int32(*_u16(a,uint32(b+int32(uint32(bd+be)>>(uint(d)%32))&e)))
*_u16(a,uint32(v)+2)=uint16(cT)
cU=int32(*_u16(a,uint32(b+int32(uint32(be-bd)>>(uint(d)%32))&e)))
*_u16(a,uint32(v)+6)=uint16(cU)
cV=int32(*_u16(a,uint32(b+int32(uint32(a6*o+a9)>>(uint(d)%32))&e)))
*_u16(a,uint32(v)+4)=uint16(cV)
cW= *_i32(a,uint32(l3)+8)
w=cW+p
z= -11584
bf=(I*z+F)>>(uint(g)%32)
bg=(V*z+S)>>(uint(g)%32)
bh=(bf+bg)*h
bi=bh+bg*i
bj=(aH*o+aI)<<(uint(n)%32)&t+u
bk=(aj*z+ag)>>(uint(g)%32)
bl=(av*z+as)>>(uint(g)%32)
bm=bk-bl
bn=bj+bm*j
bo=(bl+bk)*k
bp=bn+bo
cX=int32(*_u16(a,uint32(b+int32(uint32(bi+bp)>>(uint(d)%32))&e)))
*_u16(a,uint32(w))=uint16(cX)
cY=int32(*_u16(a,uint32(b+int32(uint32(bp-bi)>>(uint(d)%32))&e)))
*_u16(a,uint32(w)+8)=uint16(cY)
bq=bh+bf*l
br=bn-bo
cZ=int32(*_u16(a,uint32(b+int32(uint32(bq+br)>>(uint(d)%32))&e)))
*_u16(a,uint32(w)+2)=uint16(cZ)
c0=int32(*_u16(a,uint32(b+int32(uint32(br-bq)>>(uint(d)%32))&e)))
*_u16(a,uint32(w)+6)=uint16(c0)
c1=int32(*_u16(a,uint32(b+int32(uint32(bm*o+bj)>>(uint(d)%32))&e)))
*_u16(a,uint32(w)+4)=uint16(c1)
c2= *_i32(a,uint32(l3)+12)
x=c2+p
bs=(aT-aS)>>(uint(g)%32)
bt=(aW-aV)>>(uint(g)%32)
bu=(bs+bt)*h
bv=bu+bt*i
bw=(a8-a7)<<(uint(n)%32)&t+u
bx=(a1-a0)>>(uint(g)%32)
by=(a4-a3)>>(uint(g)%32)
bz=bx-by
bA=bw+bz*j
bB=(by+bx)*k
bC=bA+bB
c3=int32(*_u16(a,uint32(b+int32(uint32(bv+bC)>>(uint(d)%32))&e)))
*_u16(a,uint32(x))=uint16(c3)
c4=int32(*_u16(a,uint32(b+int32(uint32(bC-bv)>>(uint(d)%32))&e)))
*_u16(a,uint32(x)+8)=uint16(c4)
bD=bu+bs*l
bE=bA-bB
c5=int32(*_u16(a,uint32(b+int32(uint32(bD+bE)>>(uint(d)%32))&e)))
*_u16(a,uint32(x)+2)=uint16(c5)
c6=int32(*_u16(a,uint32(b+int32(uint32(bE-bD)>>(uint(d)%32))&e)))
*_u16(a,uint32(x)+6)=uint16(c6)
c7=int32(*_u16(a,uint32(b+int32(uint32(bz*o+bw)>>(uint(d)%32))&e)))
*_u16(a,uint32(x)+4)=uint16(c7)
c8= *_i32(a,uint32(l3)+16)
y=c8+p
bF=(L-E)>>(uint(g)%32)
bG=(Y-R)>>(uint(g)%32)
bH=(bF+bG)*h
bI=bH+bG*i
bJ=(aL-aE)<<(uint(n)%32)&t+u
bK=(am-af)>>(uint(g)%32)
bL=(ay-ar)>>(uint(g)%32)
bM=bK-bL
bN=bJ+bM*j
bO=(bL+bK)*k
bP=bN+bO
c9=int32(*_u16(a,uint32(b+int32(uint32(bI+bP)>>(uint(d)%32))&e)))
*_u16(a,uint32(y))=uint16(c9)
da=int32(*_u16(a,uint32(b+int32(uint32(bP-bI)>>(uint(d)%32))&e)))
*_u16(a,uint32(y)+8)=uint16(da)
bQ=bH+bF*l
bR=bN-bO
db=int32(*_u16(a,uint32(b+int32(uint32(bQ+bR)>>(uint(d)%32))&e)))
*_u16(a,uint32(y)+2)=uint16(db)
dc=int32(*_u16(a,uint32(b+int32(uint32(bR-bQ)>>(uint(d)%32))&e)))
*_u16(a,uint32(y)+6)=uint16(dc)
dd=int32(*_u16(a,uint32(b+int32(uint32(bM*o+bJ)>>(uint(d)%32))&e)))
*_u16(a,uint32(y)+4)=uint16(dd)
return
}
func Fn30991(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var N,e,O,aq,s,ar,t,as,P,at,u,au,f,v,av,w int32
var aw,ax,ay,Q,az,g,aA,aB,o,p,aC,aD,aE,x,aF,aG int32
var aH,aI,R,aJ,h,y,aK,S,T,aL,aM,aN,z,U,aO,q int32
var r,aP,aQ,V,aR,W,aS,X,aT,aU,Y,aV,A,aW,B,aX int32
var C,aY,Z,aZ,a0,aa,a1,ab,a2,a3,ac,a4,ad,a5,a6,ae int32
var a7,af,a8,a9,ag,ba,ah,bb,bc,ai,bd,aj,be,ak,bf,al int32
var bg,D,bh,E,bi,F,bj,am,bk,an,bl,ao,bm,ap,bn,G int32
var bo,i,H,bp,j,I,bq,k,J,br,l,K,bs,n,L,bt int32
var d,c,b int32
N=0
if N<l4{goto e
}
e=N
f:switch l1{case 0:goto g
case 1:goto h
case 2:goto i
case 3:goto j
case 4:goto k
case 5:goto l
case 6:goto m
case 7:goto n
case 8:goto o
case 9:goto p
case 10:goto q
case 11:goto r
case 12:goto s
case 13:goto t
case 14:goto u
case 15:goto v
case 16:goto w
case 17:goto x
case 18:goto y
case 19:goto z
case 20:goto A
case 21:goto B
case 22:goto C
case 23:goto D
case 24:goto E
case 25:goto F
case 26:goto G
case 27:goto H
case 28:goto I
case 29:goto J
case 30:goto K
case 31:goto L
case 32:goto M
case 33:goto N
case 34:goto O
case 35:goto P
case 36:goto Q
case 37:goto R
case 38:goto S
case 39:goto T
case 40:goto U
case 41:goto V
case 42:goto W
case 43:goto X
case 44:goto Y
case 45:goto Z
default:}
c:return-1
e:e=l4
goto f
a:return b
b:if c!=0{b=c
goto a
}
goto c
d:b=d
goto a
Z:L=4
if l3==0{b=L
goto a
}
if l4<4{b=L
goto a
}
bt= *_i32(a,uint32(l0)+152)
*_i32(a,uint32(l3))=bt
d=L
goto d
U:K= *_i32(a,uint32(l0)+148)
if K==0{goto c
}
bs=Fn37997(m,K)
a=m.M
n=bs+1
if l3==0{c=n
goto b
}
if uint32(e)<uint32(n){c=n
goto b
}
if n==0{c=n
goto b
}
base.MemoryCopy(m,l3,K,n)
c=n
goto b
T:J= *_i32(a,uint32(l0)+144)
if J==0{goto c
}
br=Fn37997(m,J)
a=m.M
l=br+1
if l3==0{c=l
goto b
}
if uint32(e)<uint32(l){c=l
goto b
}
if l==0{c=l
goto b
}
base.MemoryCopy(m,l3,J,l)
c=l
goto b
S:I= *_i32(a,uint32(l0)+140)
if I==0{goto c
}
bq=Fn37997(m,I)
a=m.M
k=bq+1
if l3==0{c=k
goto b
}
if uint32(e)<uint32(k){c=k
goto b
}
if k==0{c=k
goto b
}
base.MemoryCopy(m,l3,I,k)
c=k
goto b
R:H= *_i32(a,uint32(l0)+136)
if H==0{goto c
}
bp=Fn37997(m,H)
a=m.M
j=bp+1
if l3==0{c=j
goto b
}
if uint32(e)<uint32(j){c=j
goto b
}
if j==0{c=j
goto b
}
base.MemoryCopy(m,l3,H,j)
c=j
goto b
Q:G= *_i32(a,uint32(l0)+132)
if G==0{goto c
}
bo=Fn37997(m,G)
a=m.M
i=bo+1
if l3==0{c=i
goto b
}
if uint32(e)<uint32(i){c=i
goto b
}
if i==0{c=i
goto b
}
base.MemoryCopy(m,l3,G,i)
c=i
goto b
Y:ap=2
if l3==0{b=ap
goto a
}
if l4<2{b=ap
goto a
}
bn=int32(*_u16(a,uint32(l0)+164))
*_u16(a,uint32(l3))=uint16(bn)
return 2
X:ao=2
if l3==0{b=ao
goto a
}
if l4<2{b=ao
goto a
}
bm=int32(*_u16(a,uint32(l0)+160))
*_u16(a,uint32(l3))=uint16(bm)
return 2
W:an=2
if l3==0{b=an
goto a
}
if l4<2{b=an
goto a
}
bl=int32(*_u16(a,uint32(l0)+158))
*_u16(a,uint32(l3))=uint16(bl)
return 2
V:am=1
if l3==0{b=am
goto a
}
if l4<=0{b=am
goto a
}
bk=int32(*_u8(a,uint32(l0)+156))
*_u8(a,uint32(l3))=uint8(bk)
return 1
P:F=4
if l3==0{b=F
goto a
}
if l4<4{b=F
goto a
}
bj= *_i32(a,uint32(l0)+352)
*_i32(a,uint32(l3))=bj
d=F
goto d
O:E=4
if l3==0{b=E
goto a
}
if l4<4{b=E
goto a
}
bi= *_i32(a,uint32(l0)+356)
*_i32(a,uint32(l3))=bi
d=E
goto d
N:D=4
if l3==0{b=D
goto a
}
if l4<4{b=D
goto a
}
bh= *_i32(a,uint32(l0)+172)
*_i32(a,uint32(l3))=bh
d=D
goto d
M:if 1<uint32(l2){goto c
}
al=2
if l3==0{b=al
goto a
}
if l4<2{b=al
goto a
}
bg=int32(*_u16(a,uint32(l0+l2<<1)+360))
*_u16(a,uint32(l3))=uint16(bg)
return 2
K:ak=1
if l3==0{b=ak
goto a
}
if l4<=0{b=ak
goto a
}
bf=int32(*_u8(a,uint32(l0)+294))
*_u8(a,uint32(l3))=uint8(bf)
return 1
L:aj=1
if l3==0{b=aj
goto a
}
if l4<=0{b=aj
goto a
}
be=int32(*_u8(a,uint32(l0)+295))
*_u8(a,uint32(l3))=uint8(be)
return 1
J:bc=int32(*_u8(a,uint32(l0)+293))
if uint32(bc)<=uint32(l2){goto c
}
ai=2
if l3==0{b=ai
goto a
}
if l4<2{b=ai
goto a
}
bd=int32(*_u16(a,uint32(l0+l2<<1)+322))
*_u16(a,uint32(l3))=uint16(bd)
return 2
I:ah=1
if l3==0{b=ah
goto a
}
if l4<=0{b=ah
goto a
}
bb=int32(*_u8(a,uint32(l0)+293))
*_u8(a,uint32(l3))=uint8(bb)
return 1
H:a9=int32(*_u8(a,uint32(l0)+292))
if uint32(a9)<=uint32(l2){goto c
}
ag=2
if l3==0{b=ag
goto a
}
if l4<2{b=ag
goto a
}
ba=int32(*_u16(a,uint32(l0+l2<<1)+296))
*_u16(a,uint32(l3))=uint16(ba)
return 2
G:af=1
if l3==0{b=af
goto a
}
if l4<=0{b=af
goto a
}
a8=int32(*_u8(a,uint32(l0)+292))
*_u8(a,uint32(l3))=uint8(a8)
return 1
D:a6=int32(*_u8(a,uint32(l0)+179))
if uint32(a6)<=uint32(l2){goto c
}
ae=2
if l3==0{b=ae
goto a
}
if l4<2{b=ae
goto a
}
a7=int32(*_u16(a,uint32(l0+l2<<1)+256))
*_u16(a,uint32(l3))=uint16(a7)
return 2
C:ad=1
if l3==0{b=ad
goto a
}
if l4<=0{b=ad
goto a
}
a5=int32(*_u8(a,uint32(l0)+179))
*_u8(a,uint32(l3))=uint8(a5)
return 1
B:a3=int32(*_u8(a,uint32(l0)+178))
if uint32(a3)<=uint32(l2){goto c
}
ac=2
if l3==0{b=ac
goto a
}
if l4<2{b=ac
goto a
}
a4=int32(*_u16(a,uint32(l0+l2<<1)+228))
*_u16(a,uint32(l3))=uint16(a4)
return 2
A:ab=1
if l3==0{b=ab
goto a
}
if l4<=0{b=ab
goto a
}
a2=int32(*_u8(a,uint32(l0)+178))
*_u8(a,uint32(l3))=uint8(a2)
return 1
z:a0=int32(*_u8(a,uint32(l0)+177))
if uint32(a0)<=uint32(l2){goto c
}
aa=2
if l3==0{b=aa
goto a
}
if l4<2{b=aa
goto a
}
a1=int32(*_u16(a,uint32(l0+l2<<1)+208))
*_u16(a,uint32(l3))=uint16(a1)
return 2
y:Z=1
if l3==0{b=Z
goto a
}
if l4<=0{b=Z
goto a
}
aZ=int32(*_u8(a,uint32(l0)+177))
*_u8(a,uint32(l3))=uint8(aZ)
return 1
F:C=4
if l3==0{b=C
goto a
}
if l4<4{b=C
goto a
}
aY= *_i32(a,uint32(l0)+280)
*_i32(a,uint32(l3))=aY
d=C
goto d
x:B=4
if l3==0{b=B
goto a
}
if l4<4{b=B
goto a
}
aX= *_i32(a,uint32(l0)+284)
*_i32(a,uint32(l3))=aX
d=B
goto d
E:A=4
if l3==0{b=A
goto a
}
if l4<4{b=A
goto a
}
aW= *_i32(a,uint32(l0)+276)
*_i32(a,uint32(l3))=aW
d=A
goto d
w:aU=int32(*_u8(a,uint32(l0)+176))
if uint32(aU)<=uint32(l2){goto c
}
Y=2
if l3==0{b=Y
goto a
}
if l4<2{b=Y
goto a
}
aV=int32(*_u16(a,uint32(l0+l2<<1)+180))
*_u16(a,uint32(l3))=uint16(aV)
return 2
v:X=1
if l3==0{b=X
goto a
}
if l4<=0{b=X
goto a
}
aT=int32(*_u8(a,uint32(l0)+176))
*_u8(a,uint32(l3))=uint8(aT)
return 1
u:W=2
if l3==0{b=W
goto a
}
if l4<2{b=W
goto a
}
aS=int32(*_u16(a,uint32(l0)+290))
*_u16(a,uint32(l3))=uint16(aS)
return 2
t:V=2
if l3==0{b=V
goto a
}
if l4<2{b=V
goto a
}
aR=int32(*_u16(a,uint32(l0)+288))
*_u16(a,uint32(l3))=uint16(aR)
return 2
s:S= *_i32(a,uint32(l0)+416)
if S!=0{goto aa
}
aN= *_i32(a,uint32(l0)+404)
if uint32(aN)<=uint32(l2){goto c
}
z=l2
ab:U= *_i32(a,uint32(l0)+408)
if U==0{goto c
}
aO= *_i32(a,uint32(l0)+412)
q= *_i32(a,uint32(aO+z<<2))
r=q+1
if l3==0{c=r
goto b
}
if uint32(e)<uint32(r){c=r
goto b
}
if q!=0{goto ac
}
ad:aQ=0
*_u8(a,uint32(l3+q))=uint8(aQ)
c=r
goto b
r:y=4
if l3==0{b=y
goto a
}
if l4<4{b=y
goto a
}
aK= *_i32(a,uint32(l0)+404)
*_i32(a,uint32(l3))=aK
d=y
goto d
q:aG= *_i32(a,uint32(l0)+368)
if aG!=1{goto c
}
aH= *_i32(a,uint32(l0)+372)
if uint32(aH)<=uint32(l2){goto c
}
aI= *_i32(a,uint32(l0)+388)
R= *_i32(a,uint32(aI+l2<<2))
aJ=Fn37997(m,R)
a=m.M
h=aJ+1
if l3==0{c=h
goto b
}
if uint32(e)<uint32(h){c=h
goto b
}
if h==0{c=h
goto b
}
base.MemoryCopy(m,l3,R,h)
c=h
goto b
p:x=4
if l3==0{b=x
goto a
}
if l4<4{b=x
goto a
}
aF= *_i32(a,uint32(l0)+368)
*_i32(a,uint32(l3))=aF
d=x
goto d
o:aA= *_i32(a,uint32(l0)+420)
if uint32(aA)<=uint32(l2){goto c
}
aB= *_i32(a,uint32(l0)+432)
o= *_i32(a,uint32(aB+l2<<2))
p=o+1
if l3==0{c=p
goto b
}
if uint32(e)<uint32(p){c=p
goto b
}
if o!=0{goto ae
}
af:aE=0
*_u8(a,uint32(l3+o))=uint8(aE)
c=p
goto b
n:ax= *_i32(a,uint32(l0)+420)
if uint32(ax)<=uint32(l2){goto c
}
ay= *_i32(a,uint32(l0)+424)
Q= *_i32(a,uint32(ay+l2<<2))
az=Fn37997(m,Q)
a=m.M
g=az+1
if l3==0{c=g
goto b
}
if uint32(e)<uint32(g){c=g
goto b
}
if g==0{c=g
goto b
}
base.MemoryCopy(m,l3,Q,g)
c=g
goto b
m:w=4
if l3==0{b=w
goto a
}
if l4<4{b=w
goto a
}
aw= *_i32(a,uint32(l0)+420)
*_i32(a,uint32(l3))=aw
d=w
goto d
l:v=4
if l3==0{b=v
goto a
}
if l4<4{b=v
goto a
}
av= *_i32(a,uint32(l0)+168)
*_i32(a,uint32(l3))=av
d=v
goto d
k:u= *_i32(a,uint32(l0)+364)
if u==0{goto c
}
au=Fn37997(m,u)
a=m.M
f=au+1
if l3==0{c=f
goto b
}
if uint32(e)<uint32(f){c=f
goto b
}
if f==0{c=f
goto b
}
base.MemoryCopy(m,l3,u,f)
c=f
goto b
j:P=1
if l3==0{b=P
goto a
}
if l4<=0{b=P
goto a
}
at=int32(*_u8(a,uint32(l0)+436))
*_u8(a,uint32(l3))=uint8(at)
return 1
i:if 3<uint32(l2){goto c
}
t=4
if l3==0{b=t
goto a
}
if l4<4{b=t
goto a
}
as= *_i32(a,uint32(l0+l2<<2)+464)
*_i32(a,uint32(l3))=as
d=t
goto d
h:if 3<uint32(l2){goto c
}
s=4
if l3==0{b=s
goto a
}
if l4<4{b=s
goto a
}
ar= *_i32(a,uint32(l0+l2<<2)+440)
*_i32(a,uint32(l3))=ar
d=s
goto d
g:O=1
if l3==0{b=O
goto a
}
if l4<=0{b=O
goto a
}
aq=int32(*_u8(a,uint32(l0)+437))
*_u8(a,uint32(l3))=uint8(aq)
return 1
ae:aC= *_i32(a,uint32(l0)+428)
aD= *_i32(a,uint32(aC+l2<<2))
base.MemoryCopy(m,l3,aD,o)
goto af
aa:T=Fn30744(m,l2,S)
a=m.M
aL=m.ExcPending
if aL!=0{goto ag
}
if T==0{goto c
}
aM= *_i32(a,uint32(T))
z=aM
goto ab
ag:return 0
ac:aP= *_i32(a,uint32(U+z<<2))
base.MemoryCopy(m,l3,aP,q)
goto ad
}
func Fn32837(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var k,ck,c,L,cl,aZ,ac,a0,a1,b,ad,cm,a2,a3,cn,co int32
var cp,cq,ae,a4,a5,af,f,i,o,e,j,g,l,N,E,cr int32
var ag,a6,cs,a7,ah,ct,cu,O,a8,d,cv,a9,cw,cx,cy,P int32
var cz,ba,cA,cB,bb,cC,cD,cE,Q,bc,bd,be,F,bf,ai,bg int32
var cF,bh,aj,ak,R,cG,al,bi,cH,cI,am,cJ,bj,bk,bl,cK int32
var cL,S,bm,an,bn,cM,bo,bp,cN,cO,cP,cQ,cR,bq,T,br int32
var cS,cT,cU,bs,cV,cW,ao,bt,cX,bu,bv,cY,cZ,U,A,bw int32
var c0,bx,c1,c2,by,c3,ap,bz,bA,bB,aq,c4,c5,c6,c7,bC int32
var c8,c9,ar,da,bD,bE,db,dc,G,V,dd,de,df,dg,dh,di int32
var bF,bG,bH,dj,dk,dl,dm,B,w,h,dn,do,dp,dq,dr,ds int32
var dt,du,bI,bJ,bK,dv,dw,dx,dy,W,dz,as,bL,dA,dB,X int32
var dC,Y,at,au,bM,dD,dE,dF,bN,bO,dG,bP,bQ,dH,dI,bR int32
var bS,dJ,bT,av,bU,aw,ax,ay,az,aA,aB,dK,dL,p,x,q int32
var r,s,t,u,v,bV,z,H,C,n,aC,I,aD,aE,bW,dM int32
var dN,dO,Z,dP,bX,aF,bY,bZ,aG,dQ,aH,dR,dS,dT,dU,dV int32
var dW,dX,dY,aI,aa,aJ,dZ,b0,aK,d0,b1,d1,aL,b2,aM,aN int32
var aO,d2,d3,b3,b4,d4,aP,d5,y,b5,d6,d7,d8,aQ,b6,b7 int32
var d9,aR,ea,eb,ec,ed,ee,ef,eg,eh,ei,ej,ek,b8,el,em int32
var aS,ab,b9,en,D,aT,aU,eo,J,ep,ca,cb,eq,aV,er,es int32
var et,eu,ev,ew,ex,ey,aW,ez,eA,eB,eC,eD,eE,eF,eG,eH int32
var eI,cc,eJ,eK,eL,eM,eN,eO,cd int32
var K,eP,ce,cf,cg,ch,ci,cj,aX,aY int64
_,_,_,_,_,_,_,_,_,_,_,_=cY,db,dj,dl,dv,dx,dY,eh,eC,eJ,eL,eN
k=0
ck=m.G0
c=ck-256
m.G0=c
L=1
cl=int32(*_u8(a,uint32(l2)+4))
if cl!=L{ac=L
goto n
}
aZ= *_i32(a,uint32(l2)+68)
if aZ&64!=0{ac=L
goto n
}
ac=int32(uint32(aZ&128)>>7)
n:if ac!=0{goto I
}
a0=L
J:if a0!=0{goto K
}
cd=k
L:m.G0=c+256
return cd&1
I:a0=l3
goto J
K:a1= *_i32(a,uint32(l1)+4)
b=c+192
K=0
*_i64(a,uint32(b)+8)=K
ad=0
*_u8(a,uint32(b)+4)=uint8(ad)
*_u16(a,uint32(b)+16)=uint16(ad)
*_i64(a,uint32(b)+24)=K
*_i64(a,uint32(b)+32)=K
*_i64(a,uint32(b)+40)=K
*_i64(a,uint32(b)+48)=K
*_u16(a,uint32(b)+56)=uint16(ad)
*_i32(a,uint32(b))=25855028
cm=1
*_u8(a,uint32(b)+4)=uint8(cm)
a2=2
*_u16(a,uint32(c)+132)=uint16(a2)
a3=26254004
*_i32(a,uint32(c)+128)=a3
*_u16(a,uint32(c)+68)=uint16(a2)
*_i32(a,uint32(c)+64)=a3
Fn35503(m,c+128)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
Fn35503(m,c- -64)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
cp= *_i32(a,uint32(l1)+8)
cq= *_i32(a,uint32(l1)+4)
if cp-cq<=0{goto M
}
a4=l0+12
a5=l0+76
af= -1
f=af
i=af
o=af
e=k
j=k
g=k
l=k
N:N= *_i32(a,uint32(l1)+4)
E= *_i32(a,uint32(l1))
cr= *_i32(a,uint32(E)+8)
ag=int32(*_i16(a,uint32(E)+4))
if ag<0{goto O
}
a6=ag>>5
P:if uint32(a6)<=uint32(N){O=65535
goto i
}
cs= *_i32(a,uint32(E)+16)
if ag&2!=0{goto Q
}
a7=cs
R:ah=int32(*_u16(a,uint32(N<<1+a7)))
if ah&64512!=55296{O=ah
goto i
}
ct= *_i32(a,uint32(l1)+8)
if ct<=N+1{O=ah
goto i
}
cu=Fn35538(m,E,N)
a=m.M
d=cu
S:if uint32(d)<=55295{goto T
}
if uint32(d)<=65535{goto U
}
if 1114111<uint32(d){P=4756
goto j
}
cx=int32(*_u16(a,uint32(int32(uint32(d)>>10)&4194302)+uint32(_consts[184])))
cy=int32(*_u16(a,uint32(int32(uint32(d)>>4)&126+cx<<1)+uint32(_consts[185])))
P=d&31+cy<<2
j:cz=int32(*_u16(a,uint32(P<<1)+uint32(_consts[185])))
if cz&31==9{goto V
}
W:cF= *_i32(a,uint32(l0)+168)
if cF==0{goto X
}
bh=0
aj=bh
ak=8
R=bh
Y:cG= *_i32(a,uint32(l0)+168)
al=cG+ak
bi=al-4
cH=int32(*_u16(a,uint32(bi)))
if uint32(cH)<32{S=R
goto o
}
cI=int32(*_u8(a,uint32(l1)+12))
am=Fn33551(m,l1,al-8,cI)
a=m.M
cJ= *_i32(a,uint32(al))
bj=int32(*_i16(a,uint32(bi)))
if bj<0{goto Z
}
bk=bj>>5
aa:if am==bk{goto ab
}
bl=1
if R&bl!=0{S=bl
goto o
}
cK= *_i32(a,uint32(l1)+8)
cL= *_i32(a,uint32(l1)+4)
S=base.B2i32(cK-cL==am)
o:bm=aj+1
if bm!=10{aj=bm
ak=ak- -64
R=S
goto Y
}
T=S
p:br=0
cS=int32(*_u8(a,uint32(c)+68))
if cS&1==br{goto q
}
cT=int32(*_u16(a,uint32(l0)+80))
if uint32(cT)<32{goto q
}
cU=int32(*_u8(a,uint32(l1)+12))
bs=Fn33551(m,l1,a5,cU)
a=m.M
if T&1==0{goto ac
}
ao=1
ad:bt=0
cX= *_i32(a,uint32(l0)+84)
bu=int32(*_i16(a,uint32(l0)+80))
if bu<bt{goto ae
}
bv=bu>>5
af:if bs!=bv{U=ao
A=bt
goto r
}
cY=Fn35527(m,c- -64,a5)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
U=ao
A=1
r:bw=int32(*_u16(a,uint32(c)+132))
if bw&1!=0{goto ag
}
c0=int32(*_u8(a,uint32(l1)+12))
bx=Fn33551(m,l1,c+128,c0)
a=m.M
if U&1==0{goto ah
}
by=1
ai:c3= *_i32(a,uint32(c)+136)
ap=int32(*_i16(a,uint32(c)+132))
if ap<0{goto aj
}
bz=ap>>5
ak:bA=ap
bB=base.B2i32(bx==bz)
aq=by
al:c4=int32(*_u8(a,uint32(l0)+5))
if c4!=0{goto d
}
if bA&1==0{goto d
}
c5=int32(*_u8(a,uint32(c)+68))
if c5&1==0{goto d
}
c6=int32(*_u16(a,uint32(l0)+16))
if uint32(c6)<32{goto d
}
c7=int32(*_u8(a,uint32(l1)+12))
bC=Fn33551(m,l1,a4,c7)
a=m.M
if aq&1==0{goto am
}
ar=1
an:da= *_i32(a,uint32(l0)+20)
bD=int32(*_i16(a,uint32(l0)+16))
if bD<0{goto ao
}
bE=bD>>5
ap:if bC!=bE{G=ar
goto s
}
db=Fn35527(m,c+128,a4)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
B=1
w=A
h=ar
e:dn=int32(*_u8(a,uint32(l0)+5))
if dn!=0{goto f
}
do=int32(*_u8(a,uint32(c)+132))
if do&1==0{goto f
}
dp=int32(*_u8(a,uint32(c)+68))
if dp&1==0{goto f
}
dq= *_i32(a,uint32(l0)+140)
dr=Fn35425(m,dq,d)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
if dr==0{goto f
}
dt=2
*_u16(a,uint32(c)+4)=uint16(dt)
*_i32(a,uint32(c))=26254004
if uint32(d)<=65535{goto aq
}
if 1114111<uint32(d){goto ar
}
du=int32(uint32(d)>>10)-10304
*_u16(a,uint32(c)+6)=uint16(du)
bI=d&1023| -9216
bJ=8
bK=66
as: *_u16(a,uint32(c+bJ))=uint16(bI)
*_u16(a,uint32(c)+4)=uint16(bK)
ar:dv=Fn35529(m,c+128,c)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
dx=Fn35521(m,c)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
W=1
at:if w!=0{goto au
}
av:if W&base.B2i32(g==2)!=0{goto aw
}
as=int32(*_u8(a,uint32(l0)+4))
if as==1{goto ax
}
Y=1
at=base.B2i32(f!=Y)|base.B2i32(i!=Y)
au=base.B2i32(e!=Y)|base.B2i32(g!=Y)
t:if au|(w^1)!=0{goto ay
}
bM=0
az:if bM==0{goto aA
}
if as==0{goto k
}
if e!=0{goto k
}
if g!=1{goto k
}
p=f
x=h
q=i
r=o
s=0
t=j
u=1
v=l
b:if u==2{goto u
}
if s!=0{goto u
}
*_i32(a,uint32(l1)+4)=t
bV=1
z=bV
H=0
C=p
n=bV
aC= -1
I=q
aD=r
aE=v
v:bW=1
dM=int32(*_u8(a,uint32(l0)+4))
if dM==bW{goto aB
}
bY=1
if base.B2i32(z==bY)&base.B2i32(H==bY)==0{goto aC
}
*_i32(a,uint32(l1)+4)=aC
if C== -1{y=n
goto c
}
bZ=n
aG=C^ -1
aD:dQ=m.G0
aH=dQ-16
m.G0=aH
dR= *_i32(a,uint32(b)+12)
if dR==0{goto w
}
dS= *_i32(a,uint32(b)+8)
dT=Fn34595(m,dS,aG,c+200)
a=m.M
dU= *_i32(a,uint32(b)+32)
dV=Fn34595(m,dU,aG,c+224)
a=m.M
if(dT|dV)&255!=0{goto w
}
dW= *_i32(a,uint32(b)+8)
dX= *_i32(a,uint32(b)+12)
dY=Fn34595(m,dW,dX,aH+12)
a=m.M
w:m.G0=aH+16
aI=0
aa= *_i32(a,uint32(b)+8)
if aa<aI{goto aE
}
aF:y=bZ
c:b5=1
d6=int32(*_u8(a,uint32(b)+4))
if d6!=b5{goto aG
}
if y&1!=0{aQ=b5
goto x
}
aH:d7= *_i32(a,uint32(l1)+8)
d8= *_i32(a,uint32(l1)+4)
aQ=base.B2i32(d7-d8==0)
x: *_i32(a,uint32(l1)+4)=a1
cc=aQ
aI:eJ=Fn35521(m,c- -64)
a=m.M
eK=m.ExcPending
if eK!=0{goto a
}
eL=Fn35521(m,c+128)
a=m.M
eM=m.ExcPending
if eM!=0{goto a
}
eN=Fn32393(m,b)
a=m.M
eO=m.ExcPending
if eO==0{cd=cc
goto L
}
a:return 0
M:ae= -1
p=ae
x=k
q=ae
r=ae
s=k
t=k
u=k
v=k
goto b
aJ:p=av
x=bU
q=aw
r=ax
s=aB
t=ay
u=az
v=aA
goto b
y:dK= *_i32(a,uint32(l1)+8)
dL= *_i32(a,uint32(l1)+4)
if 0<dK-dL{f=av
i=aw
o=ax
e=aB
j=ay
g=az
l=aA
goto N
}
goto aJ
z:cN=int32(*_u8(a,uint32(b)+4))
if cN==1{goto aK
}
aL:Fn32435(m,b,base.I32_extend8_s(bo),0,1)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
cR=int32(*_u16(a,uint32(c)+68))
bq=1
av=f
bU=bp
aw=i
ax=o
ay=j
az=g
aA=l+(cR^-1)&bq
aB=e+bq
goto y
ab:cM= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=cM+am
bo=aj
bp=R
goto z
aM:an=0
bn=base.I32_extend8_s(ai)
if bn<an{T=an
goto p
}
bo=bn
bp=an
goto z
i:if O&63488==55296{goto aN
}
a8=O
aO:d=a8
goto S
O:a6=cr
goto P
Q:a7=E+6
goto R
aN:a8= -1
goto aO
T:cv=int32(*_u16(a,uint32(int32(uint32(d)>>4)&268435454)+uint32(_consts[185])))
P=d&31+cv<<2
goto j
U:if uint32(d)<56320{goto aP
}
a9=0
aQ:cw=int32(*_u16(a,uint32(int32(uint32(d)>>4)&268435454+a9)+uint32(_consts[185])))
P=d&31+cw<<2
goto j
aP:a9=640
goto aQ
V:if uint32(d)<65536{goto aR
}
ba=2
aS:cA= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=cA+ba
if uint32(d)<=55295{goto aT
}
if uint32(d)<=65535{goto aU
}
if 1114111<uint32(d){Q=4756
goto l
}
cD=int32(*_u16(a,uint32(int32(uint32(d)>>10)&4194302)+uint32(_consts[184])))
cE=int32(*_u16(a,uint32(int32(uint32(d)>>4)&126+cD<<1)+uint32(_consts[185])))
Q=d&31+cE<<2
l:bc=int32(*_u16(a,uint32(Q<<1)+uint32(_consts[185])))
if 703<uint32(bc){goto A
}
bd=int32(uint32(bc)>>6)
if bd==0{goto A
}
F=bd-1
g:bf=base.I32_extend8_s(F)
if 10<=bf{goto aV
}
ai=bf
aW:bg=255
if ai&bg!=bg{goto aM
}
goto W
aR:ba=1
goto aS
A:if uint32(d-97)<=25{F=d-87
goto g
}
if uint32(d-65)<=25{F=d-55
goto g
}
if uint32(d-65345)<=25{F=d-55
goto g
}
if 26<=uint32(d-65313){goto aX
}
be=d-23
aY:F=be
goto g
aT:cB=int32(*_u16(a,uint32(int32(uint32(d)>>4)&268435454)+uint32(_consts[185])))
Q=d&31+cB<<2
goto l
aU:if uint32(d)<56320{goto aZ
}
bb=0
a0:cC=int32(*_u16(a,uint32(int32(uint32(d)>>4)&268435454+bb)+uint32(_consts[185])))
Q=d&31+cC<<2
goto l
aZ:bb=640
goto a0
aX:be= -1
goto aY
aV:ai= -1
goto aW
X:T=0
goto p
Z:bk=cJ
goto aa
aK:cO=0
*_u8(a,uint32(b)+4)=uint8(cO)
Fn32397(m,b)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
goto aL
q:U=T
A=0
goto r
ac:cV= *_i32(a,uint32(l1)+8)
cW= *_i32(a,uint32(l1)+4)
ao=base.B2i32(cV-cW==bs)
goto ad
ae:bv=cX
goto af
ag:bA=bw
bB=br
aq=U
goto al
ah:c1= *_i32(a,uint32(l1)+8)
c2= *_i32(a,uint32(l1)+4)
by=base.B2i32(c1-c2==bx)
goto ai
aj:bz=c3
goto ak
s:if bB!=0{B=1
w=A
h=G
goto e
}
V=0
dd=int32(*_u8(a,uint32(c)+68))
if dd&1==V{B=V
w=A
h=G
goto e
}
de= *_i32(a,uint32(l0)+144)
df=Fn35425(m,de,d)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
if df==0{B=V
w=A
h=G
goto e
}
dh=2
*_u16(a,uint32(c)+4)=uint16(dh)
*_i32(a,uint32(c))=26254004
if uint32(d)<=65535{goto a1
}
if 1114111<uint32(d){goto a2
}
di=int32(uint32(d)>>10)-10304
*_u16(a,uint32(c)+6)=uint16(di)
bF=d&1023| -9216
bG=8
bH=66
a3: *_u16(a,uint32(c+bG))=uint16(bF)
*_u16(a,uint32(c)+4)=uint16(bH)
a2:dj=Fn35529(m,c- -64,c)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
dl=Fn35521(m,c)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
B=V
w=1
h=G
goto e
d:G=aq
goto s
am:c8= *_i32(a,uint32(l1)+8)
c9= *_i32(a,uint32(l1)+4)
ar=base.B2i32(c8-c9==bC)
goto an
ao:bE=da
goto ap
a1:bF=d
bG=6
bH=34
goto a3
f:if B|w!=1{p=f
x=h
q=i
r=o
s=e
t=j
u=g
v=l
goto b
}
W=B
goto at
aq:bI=d
bJ=6
bK=34
goto as
au:dz=int32(*_u8(a,uint32(l0)+6))
if dz!=0{p=f
x=h
q=i
r=o
s=e
t=j
u=g
v=l
goto b
}
goto av
aw:z=f
H=i
C=e
n=h
aC=o
I=2
aD=j
aE=l
goto v
ax:bL=1
switch i{case 0:goto a4
case 1:goto a5
default:X=bL
}
B:if g!=1{at=X
au=bL
goto t
}
dC=int32(*_i16(a,uint32(l0)+8))
at=X
au=base.B2i32(e==dC)
goto t
a5:dB=int32(*_i16(a,uint32(l0)+10))
X=base.B2i32(f==dB)
goto B
a4:dA=int32(*_i16(a,uint32(l0)+10))
X=base.B2i32(f!=0)&base.B2i32(f<=dA)
goto B
ay:bM=at
goto az
aA:if W&base.B2i32(e==0)!=0{p=f
x=h
q=i
r=o
s=e
t=j
u=g
v=l
goto b
}
if as==0{p=f
x=h
q=i
r=o
s=e
t=j
u=g
v=l
goto b
}
Fn32397(m,b)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
dE=1
*_u8(a,uint32(b)+4)=uint8(dE)
p=f
x=h
q=i
r=o
s=e
t=j
u=g
v=l
goto b
k:if e!=0{goto a6
}
bN=j
a7:if w!=0{goto a8
}
bO=g
a9:if W!=0{goto ba
}
dI= *_i32(a,uint32(c)+72)
bR=int32(*_i16(a,uint32(c)+68))
if bR<0{goto bb
}
bS=bR>>5
bc:dJ= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=dJ+bS
bT=2
bd:av=e
bU=h
aw=bO
ax=j
ay=bN
az=bT
aA=l
aB=0
goto y
a6:dF= *_i32(a,uint32(l1)+4)
bN=dF
goto a7
a8:bO= -1
goto a9
ba:dG= *_i32(a,uint32(c)+136)
bP=int32(*_i16(a,uint32(c)+132))
if bP<0{goto be
}
bQ=bP>>5
bf:dH= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=dH+bQ
bT=1
goto bd
be:bQ=dG
goto bf
bb:bS=dI
goto bc
u:z=p
H=q
C=s
n=x
aC=r
I=u
aD=t
aE=v
goto v
aG:b6=0
b7=b6-aE
d9=m.G0
aR=d9-16
m.G0=aR
ea= *_i32(a,uint32(b)+12)
if ea==b6{goto C
}
eb= *_i32(a,uint32(b)+8)
ec=Fn34595(m,eb,b7,c+200)
a=m.M
ed= *_i32(a,uint32(b)+32)
ee=Fn34595(m,ed,b7,c+224)
a=m.M
if(ec|ee)&255!=0{goto C
}
ef= *_i32(a,uint32(b)+8)
eg= *_i32(a,uint32(b)+12)
eh=Fn34595(m,ef,eg,aR+12)
a=m.M
C:m.G0=aR+16
if l3==0{goto D
}
ei= *_i32(a,uint32(l1)+4)
if a1==ei{goto D
}
ej=Fn32432(m,b,0)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
if ej==0{goto E
}
ce=0
b8= *_i32(a,uint32(b)+12)
el= *_i32(a,uint32(b)+8)
em= *_i32(a,uint32(b)+44)
aS=el+em
ab=b8+aS-1
if 0<=ab{goto bg
}
aX=ce
bh:ep=int32(*_u8(a,uint32(b)+16))
if ep&1!=0{goto bi
}
aY=aX
bj:if 2147483647<aY{goto E
}
ca=base.I32_wrap_i64(aY)*l3
cb=0
eq=m.G0
aV=eq-16
m.G0=aV
er= *_i32(a,uint32(l2)+12)
if er==cb{goto bk
}
es= *_i32(a,uint32(l2)+8)
et=Fn34595(m,es,ca,l2+8)
a=m.M
eu= *_i32(a,uint32(l2)+32)
ev=Fn34595(m,eu,ca,l2+32)
a=m.M
if(et|ev)&255!=0{aW=1
goto F
}
ew= *_i32(a,uint32(l2)+8)
ex= *_i32(a,uint32(l2)+12)
ey=Fn34595(m,ew,ex,aV+12)
a=m.M
aW=base.B2i32(ey!=0)
F:m.G0=aV+16
if aW==0{goto m
}
E:if l3== -1{goto bl
}
eA=1
*_u8(a,uint32(l2)+4)=uint8(eA)
eB= *_i32(a,uint32(l2)+68)
*_i32(a,uint32(l2)+68)=eB|128
m:eE=int32(*_u8(a,uint32(c)+68))
if eE&1==0{goto bm
}
bn:eG= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l2)+64)=eG
eH= *_i32(a,uint32(l1)+8)
eI= *_i32(a,uint32(l1)+4)
cc=base.B2i32(eH-eI==0)|y
goto aI
aB:switch H{case 0:goto bo
case 1:goto bp
default:Z=bW
}
G:if I==1{goto bq
}
bX=Z
br:if I==2{y=n
goto c
}
if bX!=0{y=n
goto c
}
aF=1
*_u8(a,uint32(b)+4)=uint8(aF)
if n&aF==0{goto aH
}
aQ=aF
goto x
bp:dO=int32(*_i16(a,uint32(l0)+10))
Z=base.B2i32(z==dO)
goto G
bo:dN=int32(*_i16(a,uint32(l0)+10))
Z=base.B2i32(z!=0)&base.B2i32(z<=dN)
goto G
bq:dP=int32(*_i16(a,uint32(l0)+8))
bX=Z&base.B2i32(C==dP)
goto br
aC:if z|H==0{y=n
goto c
}
if C!=1{y=n
goto c
}
if I!=1{y=n
goto c
}
*_i32(a,uint32(l1)+4)=aD
bZ=1
aG= -1
goto aD
aE:aJ=0-aa
dZ=int32(*_u8(a,uint32(b)+56))
if dZ==1{goto bs
}
eP= *_i64(a,uint32(b)+48)
*_i64(a,uint32(b)+48)=int64(uint64(eP)>>(uint(base.I64_extend_i32_u(aJ<<2))%64))
d4= *_i32(a,uint32(b)+12)
aP=d4
H: *_i32(a,uint32(b)+8)=0
*_i32(a,uint32(b)+12)=aP+aa
Fn32402(m,b)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
goto aF
bs:b0= *_i32(a,uint32(b)+12)
if aJ<b0{goto bt
}
aM=b0
aN=aI
bu:if aM<=aN{aP=aM
goto H
}
aO=aN
bv:d2= *_i32(a,uint32(b)+48)
d3=0
*_u8(a,uint32(d2+aO))=uint8(d3)
b3=aO+1
b4= *_i32(a,uint32(b)+12)
if b3<b4{aO=b3
goto bv
}
aP=b4
goto H
bt:aK=aI
bw:d0= *_i32(a,uint32(b)+48)
b1=d0+aK
d1=int32(*_u8(a,uint32(b1+aJ)))
*_u8(a,uint32(b1))=uint8(d1)
aL=aK+1
b2= *_i32(a,uint32(b)+12)
if aL<b2+aa{aK=aL
goto bw
}
aM=b2
aN=aL
goto bu
D:eC=Fn32396(m,l2,b)
a=m.M
eD=m.ExcPending
if eD!=0{goto a
}
goto m
bg:b9=2
cf= *_i64(a,uint32(b)+48)
en=int32(*_u8(a,uint32(b)+56))
D=ab-aS
cg=ce
aT=ab<<(uint(b9)%32)-aS<<(uint(b9)%32)
ch=base.I64_extend_i32_u(ab)+1
bx:if en&1!=0{goto by
}
if 15<uint32(D){J=0
goto h
}
J=base.I32_wrap_i64(int64(uint64(cf)>>(uint(base.I64_extend_i32_u(aT))%64)))&15
h:ci=base.I64_extend8_s(base.I64_extend_i32_u(J))+cg*10
cj=ch-1
if 0<cj{D=D-1
cg=ci
aT=aT-4
ch=cj
goto bx
}
aX=ci
goto bh
by:aU=0
if D<aU{J=aU
goto h
}
if b8<=D{J=aU
goto h
}
eo=int32(*_u8(a,uint32(D+base.I32_wrap_i64(cf))))
J=eo
goto h
bi:aY=0-aX
goto bj
bk:aW=cb
goto F
bl:Fn32397(m,l2)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
goto m
bm:eF= *_i32(a,uint32(l2)+68)
*_i32(a,uint32(l2)+68)=eF|32
goto bn
}
func Fn33406(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var n,aB,b,aC,aD,L,aE,aF,N,O,P,o,aG,Q,p,aH int32
var aI,aJ,q,R,aK,aL,aM,aN,S,aO,aP,aQ,aR,i,aS,aT int32
var aU,T,U,V,aV,aW,aX,aY,aZ,a0,a1,a2,a3,e,a4,a5 int32
var a6,W,a7,a8,a9,ba,bb,bc,bd,be,bf,f,bg,bh,bi,X int32
var bj,bk,bl,bm,bn,bo,bp,bq,br,r,bs,bt,bu,Y,bv,bw int32
var bx,by,bz,bA,bB,bC,bD,s,bE,bF,bG,bH,bI,bJ,bK,Z int32
var t,u,aa,bL,bM,ab,ac,c,j,ad,bN,bO,v,ae,bP,bQ int32
var bR,bS,bT,bU,bV,bW,bX,bY,bZ,b0,b1,af,b2,b3,b4,b5 int32
var b6,b7,ag,w,x,ah,b8,b9,ai,aj,ca,k,cb,cc,cd,ce int32
var cf,cg,ch,ci,cj,ck,cl,cm,ak,y,cn,co,cp,cq,cr,cs int32
var al,z,A,am,ct,cu,an,ao,ap,cv,cw,cx,cy,cz,cA,cB int32
var cC,cD,cE,cF,cG,aq,B,cH,cI,cJ,cK,cL,cM,ar,C,D int32
var as,cN,cO,at,au,E,F,cP,cQ,cR,cS,cT,cU,av,G,H int32
var aw,cV,cW,ax,ay,cX,I,az,g,cY,cZ,c0,d,aA,c1,l int32
var c2,J,K,c3,c4,c5,c6,c7,c8,c9,da,db,dc,dd,de,df int32
var dg,dh,di,dj,dk,h int32
var dl,dm int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=aM,aP,aW,aY,a1,a8,ba,bd,bk,bm,bp,bw,by,bB,bH,bJ
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=bL,bQ,bS,bU,bW,bY,b0,b4,b6,b8,cf,ch,ck,cp,cr,ct
_,_,_,_,_,_,_,_,_=cz,cB,cE,cJ,cL,cN,cR,cT,cV
n=0
aB=m.G0
b=aB-528
m.G0=b
aC= *_i32(a,uint32(l4))
if n<aC{h=n
goto b
}
if l2==0{goto u
}
if 0<=l3{goto h
}
v: *_i32(a,uint32(l4))=1
h=n
b:m.G0=b+528
return h
h:if l1!=0{p=l1
goto e
}
aD=int32(*_u8(a,uint32(l0)+24))
if aD==0{goto w
}
L=l0+20
aE=int32(*_u8(a,uint32(L)+4))
switch aE{case 0:P=9844351
goto i
case 1:goto x
case 2:goto y
default:}
base.Wasm_trap_unreachable()
for{}
u:if l3!=0{goto v
}
goto h
e:aH=Fn35682(m,b+368,157,8794451,25888104,8733193,p,1,l4)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ= *_i32(a,uint32(l4))
if 0<aJ{h=0
goto b
}
q=0
*_u8(a,uint32(b+368+aH))=uint8(q)
*_i32(a,uint32(b)+364)=q
*_i32(a,uint32(b)+316)=40
*_i32(a,uint32(b)+312)=b+321
*_u16(a,uint32(b)+320)=uint16(q)
R= *_i32(a,uint32(l0)+56)
if R&2!=0{goto z
}
i=R
A:if i&4==0{e=i
goto j
}
aS= *_i32(a,uint32(l4))
if 0<aS{e=i
goto j
}
aT= *_i32(a,uint32(l0)+8)
aU= *_i32(a,uint32(aT)+16)
T=aU&768
if T==512{goto B
}
U=25
C:if T!=0{goto D
}
V=16
E:aV= *_i32(a,uint32(b)+364)
if aV!=0{goto F
}
G:aY=Fn34273(m,b+312,67,l4)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
a0=int32(*_i8(a,uint32(V)+uint32(_consts[186])))
a1=Fn34273(m,b+312,a0,l4)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
a3= *_i32(a,uint32(l0)+56)
e=a3
j:if e&128==0{f=e
goto k
}
a4= *_i32(a,uint32(l4))
if 0<a4{f=e
goto k
}
a5= *_i32(a,uint32(l0)+8)
a6=int32(*_u8(a,uint32(a5)+16))
if a6&2!=0{goto H
}
W=16
I:a7= *_i32(a,uint32(b)+364)
if a7!=0{goto J
}
K:ba=Fn34273(m,b+312,68,l4)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
bc=int32(*_i8(a,uint32(W)+uint32(_consts[186])))
bd=Fn34273(m,b+312,bc,l4)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
bf= *_i32(a,uint32(l0)+56)
f=bf
k:if f&8==0{r=f
goto l
}
bg= *_i32(a,uint32(l4))
if 0<bg{r=f
goto l
}
bh= *_i32(a,uint32(l0)+8)
bi=int32(*_u8(a,uint32(bh)+17))
if bi&4!=0{goto L
}
X=16
M:bj= *_i32(a,uint32(b)+364)
if bj!=0{goto N
}
O:bm=Fn34273(m,b+312,69,l4)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
bo=int32(*_i8(a,uint32(X)+uint32(_consts[186])))
bp=Fn34273(m,b+312,bo,l4)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
br= *_i32(a,uint32(l0)+56)
r=br
l:if r&1==0{goto m
}
bs= *_i32(a,uint32(l4))
if 0<bs{goto m
}
bt= *_i32(a,uint32(l0)+8)
bu=int32(*_u8(a,uint32(bt)+17))
if bu&8!=0{goto P
}
Y=16
Q:bv= *_i32(a,uint32(b)+364)
if bv!=0{goto R
}
S:by=Fn34273(m,b+312,70,l4)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
bA=int32(*_i8(a,uint32(Y)+uint32(_consts[186])))
bB=Fn34273(m,b+312,bA,l4)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
m: *_i32(a,uint32(b)+252)=9
*_i32(a,uint32(b)+248)=8733193
dl= *_i64(a,uint32(b)+248)
*_i64(a,uint32(b)+8)=dl
Fn35300(m,b+256,b+368,b+8,l4)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
s= *_i32(a,uint32(b)+308)
if s==0{goto f
}
bE= *_i32(a,uint32(l4))
if 0<bE{goto f
}
bF= *_i32(a,uint32(b)+256)
bG= *_i32(a,uint32(b)+364)
if bG!=0{goto T
}
U:bJ=Fn34273(m,b+312,75,l4)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if s<=0{goto f
}
Z=s
t=bF
V:u=int32(*_i8(a,uint32(t)))
if uint32((u-97)&255)<26{goto W
}
aa=u
X:bL=Fn34273(m,b+312,base.I32_extend8_s(aa),l4)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
ab=1
ac=Z-ab
if ac!=0{Z=ac
t=t+ab
goto V
}
f:c=0
*_i32(a,uint32(b)+244)=c
j=40
*_i32(a,uint32(b)+196)=j
*_u16(a,uint32(b)+200)=uint16(c)
*_i32(a,uint32(b)+192)=b+201
*_i32(a,uint32(b)+188)=c
*_i32(a,uint32(b)+140)=j
*_i32(a,uint32(b)+136)=b+145
*_u16(a,uint32(b)+144)=uint16(c)
*_i32(a,uint32(b)+132)=c
*_i32(a,uint32(b)+84)=j
*_i32(a,uint32(b)+80)=b+89
*_u16(a,uint32(b)+88)=uint16(c)
*_i32(a,uint32(b)+76)=c
*_i32(a,uint32(b)+28)=j
*_i32(a,uint32(b)+24)=b+33
*_u16(a,uint32(b)+32)=uint16(c)
ad=b+368
*_i32(a,uint32(b)+16)=ad
bN=Fn37997(m,ad)
a=m.M
*_i32(a,uint32(b)+20)=bN
dm= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b))=dm
Fn35307(m,b,b+192,b+136,b+80,b+24,c,l4)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
v= *_i32(a,uint32(b)+244)
if v==0{goto Y
}
af= *_i32(a,uint32(l4))
if 0<af{k=af
goto n
}
b2= *_i32(a,uint32(b)+192)
b3= *_i32(a,uint32(b)+364)
if b3!=0{goto Z
}
aa:b6=Fn34273(m,b+312,76,l4)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
if v<=0{goto o
}
ag=v
w=b2
ab:x=int32(*_i8(a,uint32(w)))
if uint32((x-97)&255)<26{goto ac
}
ah=x
ad:b8=Fn34273(m,b+312,base.I32_extend8_s(ah),l4)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
ai=1
aj=ag-ai
if aj!=0{ag=aj
w=w+ai
goto ab
}
o:ca= *_i32(a,uint32(l4))
k=ca
n:cb=int32(*_u8(a,uint32(l0)+56))
if cb&16!=0{goto ae
}
ak=k
af:y= *_i32(a,uint32(b)+132)
if y==0{goto c
}
if 0<ak{goto c
}
cn= *_i32(a,uint32(b)+80)
co= *_i32(a,uint32(b)+364)
if co!=0{goto ag
}
ah:cr=Fn34273(m,b+312,82,l4)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
if y<=0{goto c
}
al=y
z=cn
ai:A=int32(*_i8(a,uint32(z)))
if uint32((A-97)&255)<26{goto aj
}
am=A
ak:ct=Fn34273(m,b+312,base.I32_extend8_s(am),l4)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
an=1
ao=al-an
if ao!=0{al=ao
z=z+an
goto ai
}
c:ap= *_i32(a,uint32(l4))
cv=int32(*_u8(a,uint32(l0)+56))
if cv&32!=0{goto al
}
aq=ap
am:B= *_i32(a,uint32(b)+76)
if B==0{goto d
}
if 0<aq{goto d
}
cH= *_i32(a,uint32(b)+24)
cI= *_i32(a,uint32(b)+364)
if cI!=0{goto an
}
ao:cL=Fn34273(m,b+312,86,l4)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
if B<=0{goto d
}
ar=B
C=cH
ap:D=int32(*_i8(a,uint32(C)))
if uint32((D-97)&255)<26{goto aq
}
as=D
ar:cN=Fn34273(m,b+312,base.I32_extend8_s(as),l4)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
at=1
au=ar-at
if au!=0{ar=au
C=C+at
goto ap
}
d:E= *_i32(a,uint32(l4))
F= *_i32(a,uint32(b)+188)
if F==0{I=E
goto p
}
if 0<E{I=E
goto p
}
cP= *_i32(a,uint32(b)+136)
cQ= *_i32(a,uint32(b)+364)
if cQ!=0{goto as
}
at:cT=Fn34273(m,b+312,90,l4)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
if 0<F{goto au
}
av:cX= *_i32(a,uint32(l4))
I=cX
p:az=0
if I<=az{goto aw
}
K=az
ax:c3=int32(*_u8(a,uint32(b)+32))
if c3!=0{goto ay
}
az:c6=int32(*_u8(a,uint32(b)+88))
if c6!=0{goto aA
}
aB:c9=int32(*_u8(a,uint32(b)+144))
if c9!=0{goto aC
}
aD:dc=int32(*_u8(a,uint32(b)+200))
if dc!=0{goto aE
}
aF:df=int32(*_u8(a,uint32(b)+264))
if df!=0{goto aG
}
q:di=int32(*_u8(a,uint32(b)+320))
if di==0{h=K
goto b
}
dj= *_i32(a,uint32(b)+312)
Fn34280(m,dj)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
h=K
goto b
w:p=0
goto e
r:aG=int32(*_u8(a,uint32(o)))
if aG!=0{goto aH
}
Q=8476035
aI:p=Q
goto e
i:o=P
goto r
x:P=l0+39
goto i
y:aF= *_i32(a,uint32(L)+28)
N= *_i32(a,uint32(aF)+4)
if N!=0{goto aJ
}
O=9844351
aK:o=O
goto r
aJ:O=N
goto aK
aH:Q=o
goto aI
a:return 0
z:aK= *_i32(a,uint32(l0)+8)
aL= *_i32(a,uint32(aK)+16)
aM=Fn34273(m,b+312,65,l4)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if aL&12!=0{goto aL
}
S=21
aM:aO=int32(*_i8(a,uint32(S)+uint32(_consts[186])))
aP=Fn34273(m,b+312,aO,l4)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
aR= *_i32(a,uint32(l0)+56)
i=aR
goto A
aL:S=20
goto aM
B:U=24
goto C
D:V=U
goto E
F:aW=Fn34273(m,b+312,95,l4)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
goto G
H:W=17
goto I
J:a8=Fn34273(m,b+312,95,l4)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
goto K
L:X=17
goto M
N:bk=Fn34273(m,b+312,95,l4)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
goto O
P:Y=17
goto Q
R:bw=Fn34273(m,b+312,95,l4)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
goto S
T:bH=Fn34273(m,b+312,95,l4)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
goto U
W:aa=u-32
goto X
Y:ae= *_i32(a,uint32(l4))
if 0<ae{k=ae
goto n
}
bP= *_i32(a,uint32(b)+364)
if bP!=0{goto aN
}
aO:bS=Fn34273(m,b+312,76,l4)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
bU=Fn34273(m,b+312,base.I32_extend8_s(int32(82)),l4)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
bW=Fn34273(m,b+312,base.I32_extend8_s(int32(79)),l4)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
bY=Fn34273(m,b+312,base.I32_extend8_s(int32(79)),l4)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
b0=Fn34273(m,b+312,base.I32_extend8_s(int32(84)),l4)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
goto o
aN:bQ=Fn34273(m,b+312,95,l4)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
goto aO
Z:b4=Fn34273(m,b+312,95,l4)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
goto aa
ac:ah=x-32
goto ad
ae:if 0<k{goto c
}
cc= *_i32(a,uint32(l0)+8)
cd= *_i32(a,uint32(cc)+16)
ce= *_i32(a,uint32(b)+364)
if ce!=0{goto aP
}
aQ:ch=Fn34273(m,b+312,78,l4)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
cj=int32(*_i8(a,uint32(cd&1)+uint32(_consts[187])))
ck=Fn34273(m,b+312,cj,l4)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
cm= *_i32(a,uint32(l4))
ak=cm
goto af
aP:cf=Fn34273(m,b+312,95,l4)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
goto aQ
ag:cp=Fn34273(m,b+312,95,l4)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
goto ah
aj:am=A-32
goto ak
al:if 0<ap{goto d
}
cw= *_i32(a,uint32(l0)+8)
cx= *_i32(a,uint32(cw)+16)
cy= *_i32(a,uint32(b)+364)
if cy!=0{goto aR
}
aS:cB=Fn34273(m,b+312,83,l4)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
cD=int32(*_i8(a,uint32(cx>>12)+uint32(_consts[186])))
cE=Fn34273(m,b+312,cD,l4)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
cG= *_i32(a,uint32(l4))
aq=cG
goto am
aR:cz=Fn34273(m,b+312,95,l4)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
goto aS
an:cJ=Fn34273(m,b+312,95,l4)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
goto ao
aq:as=D-32
goto ar
as:cR=Fn34273(m,b+312,95,l4)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
goto at
au:av=F
G=cP
aT:H=int32(*_i8(a,uint32(G)))
if uint32((H-97)&255)<26{goto aU
}
aw=H
aV:cV=Fn34273(m,b+312,base.I32_extend8_s(aw),l4)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
ax=1
ay=av-ax
if ay!=0{av=ay
G=G+ax
goto aT
}
goto av
aU:aw=H-32
goto aV
aw:g=b+312
cY= *_i32(a,uint32(l4))
if 0<cY{goto aW
}
if 0<=l3{goto aX
}
aY: *_i32(a,uint32(l4))=1
c0= *_i32(a,uint32(g)+52)
J=c0
s:K=J
goto ax
aW:cZ= *_i32(a,uint32(g)+52)
J=cZ
goto s
t:d= *_i32(a,uint32(g)+52)
aA= *_i32(a,uint32(g))
if aA==l2{l=d
goto g
}
if d<=0{l=d
goto g
}
if l3<d{l=d
goto g
}
if d!=0{goto aZ
}
a0:c1= *_i32(a,uint32(g)+52)
l=c1
g:c2=Fn35781(m,l2,l3,l,l4)
a=m.M
J=c2
goto s
aX:if l2!=0{goto t
}
if l3==0{goto t
}
goto aY
aZ:base.MemoryCopy(m,l2,aA,d)
goto a0
ay:c4= *_i32(a,uint32(b)+24)
Fn34280(m,c4)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
goto az
aA:c7= *_i32(a,uint32(b)+80)
Fn34280(m,c7)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
goto aB
aC:da= *_i32(a,uint32(b)+136)
Fn34280(m,da)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
goto aD
aE:dd= *_i32(a,uint32(b)+192)
Fn34280(m,dd)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
goto aF
aG:dg= *_i32(a,uint32(b)+256)
Fn34280(m,dg)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
goto q
goto q
}
func Fn34696(m*base.Module,l0 int32,l1 int32){a:=m.M
var be,e,bf,A,bg,c,aq,ar,as,bh,b,bi,at,bj,bk,au int32
var i,U,av,bl,aw,ax,bm,ay,bn,bo,f,bp,B,V,bq,C int32
var az,br,aA,bs,D,W,aB,aC,bt,j,bu,aD,E,bv,bw,bx int32
var by,bz,bA,bB,bC,X,bD,bE,Y,q,F,g,G,bF,bG,bH int32
var aE,aF,bI,bJ,aG,r,bK,bL,bM,bN,aH,bO,bP,k,aI,aJ int32
var H,bQ,Z,aa,bR,bS,bT,bU,I,aK,bV,bW,ab,ac,aL,ad int32
var l,n,J,K,ae,bX,aM,af,bY,aN,bZ,aO,aP,ag,aQ,aR int32
var ah,d,L,N,b0,b1,b2,aS,aT,b3,b4,aU,s,b5,b6,b7 int32
var b8,aV,b9,ca,cb,O,aW,cc,cd,o,t,P,ce,cf,cg,aX int32
var aY,ch,ci,aZ,u,cj,ck,cl,cm,a0,cn,co,h,p,v,a1 int32
var ai,cp,a2,a3,a4,aj,cq,cr,Q,ak,R,a5,w,cs,ct,cu int32
var x,al,S,a6,am,cv,a7,a8,a9,an,cw,cx,T,ao,ap,y int32
var cy,ba,bb,cz,bc,bd,z,cA int32
var cB int64
be=m.G0
e=be-16
m.G0=e
bf= *_i32(a,uint32(l1))
if 0<bf{goto b
}
A=l0+24
bg= *_i32(a,uint32(l0)+8)
c= *_i32(a,uint32(A+bg<<2))
if c==0{goto b
}
aq=0
*_i32(a,uint32(e)+12)=aq
*_i32(a,uint32(e)+8)=aq
ar=e+12
as=e+8
bh= *_i32(a,uint32(l0)+4)
b= *_i32(a,uint32(bh)+244)
bi= *_i32(a,uint32(b)+28)
if bi<c{goto o
}
p: *_i32(a,uint32(b)+24)= -1
D=0
d:if D==0{goto q
}
cz= *_i32(a,uint32(e)+8)
bc= *_i32(a,uint32(e)+12)
bd= *_i32(a,uint32(l0)+8)
z=(bd-1)&127
cA= *_i32(a,uint32(l0)+12)
if z==cA{goto r
}
s: *_i32(a,uint32(l0)+20)=z
*_i32(a,uint32(l0)+8)=z
*_i32(a,uint32(l0)+16)=bc
*_u16(a,uint32(l0+z<<1)+536)=uint16(cz)
*_i32(a,uint32(A+z<<2))=bc
b:m.G0=e+16
return
t:if at!=c{goto u
}
bk= *_i32(a,uint32(b)+8)
au=bk-1
*_i32(a,uint32(b)+24)=au
i=au
v:if 0<i{goto w
}
if i==0{goto x
}
bo= *_i32(a,uint32(b)+8)
f=bo
e: *_i32(a,uint32(b)+24)=f-1
if f<=0{goto f
}
bp= *_i32(a,uint32(b)+20)
B=f
V=bp+f<<2-4
y:if B<=f{goto z
}
C=0
A:if c<=C{goto B
}
*_i32(a,uint32(ar))=C
br= *_i32(a,uint32(b)+28)
if C==br{goto C
}
aA=40
D:bs= *_i32(a,uint32(b+aA))
*_i32(a,uint32(as))=bs
D=1
goto d
o:at= *_i32(a,uint32(b)+32)
if c<=at{goto t
}
goto p
u:bj= *_i32(a,uint32(b)+24)
i=bj
goto v
x: *_i32(a,uint32(b)+24)= -1
D=0
goto d
w:U= *_i32(a,uint32(b)+8)
if U<=i{f=U
goto e
}
av= *_i32(a,uint32(b)+20)
bl= *_i32(a,uint32(av+i<<2))
if bl!=c{f=U
goto e
}
aw=i-1
*_i32(a,uint32(b)+24)=aw
ax= *_i32(a,uint32(av+aw<<2))
*_i32(a,uint32(ar))=ax
bm= *_i32(a,uint32(b)+28)
if ax==bm{goto E
}
ay=40
F:bn= *_i32(a,uint32(b+ay))
*_i32(a,uint32(as))=bn
D=1
goto d
E:ay=36
goto F
f:base.Wasm_trap_unreachable()
for{}
z:bq= *_i32(a,uint32(V))
C=bq
goto A
B: *_i32(a,uint32(b)+24)=B-2
az=B-1
if az<=0{goto f
}
B=az
V=V-4
goto y
C:aA=36
goto D
q:W=c
G:aB=0
if W<31{goto H
}
bt= *_i32(a,uint32(l0)+4)
j=Fn34679(m,bt,W-30)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
if uint32(j+1)<2{Y=j
q=aB
F=0
goto g
}
aD= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(aD)+232)=j
E=Fn34678(m,aD)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
if j+4<E{X=E
goto h
}
bw= *_i32(a,uint32(l0)+4)
Fn35793(m,bw+112,base.I64_extend_i32_s(E))
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
by= *_i32(a,uint32(l0)+4)
cB=Fn35794(m,by+112)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
if cB!=base.I64_extend_i32_s(j){X=E
goto h
}
bA= *_i32(a,uint32(l0)+4)
bB=Fn34678(m,bA)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
X=bB
h:bD= *_i32(a,uint32(l0)+4)
bE= *_i32(a,uint32(bD)+236)
Y=j
q=X
F=bE
g:if c<=q{W=Y
goto G
}
g=l0+792
*_i32(a,uint32(g)+4)=0
G= *_i32(a,uint32(l0)+796)
if-1<=G{goto I
}
J:bG=Fn35902(m,g,G+1,l1)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
aE= *_i32(a,uint32(l0)+796)
if bG==0{r=aE
goto K
}
aF=aE
L:bI= *_i32(a,uint32(l0)+808)
*_i32(a,uint32(bI+aF<<2))=q
bJ= *_i32(a,uint32(l0)+796)
aG=bJ+1
*_i32(a,uint32(l0)+796)=aG
r=aG
K:if-1<=r{goto M
}
N:bL=Fn35902(m,g,r+1,l1)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
if bL==0{goto O
}
bN= *_i32(a,uint32(l0)+796)
aH=bN
P:bO= *_i32(a,uint32(l0)+808)
*_i32(a,uint32(bO+aH<<2))=F
bP= *_i32(a,uint32(l0)+796)
*_i32(a,uint32(l0)+796)=bP+1
O:k=q
aI=F
Q:aJ= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(aJ)+232)=k
H=Fn34678(m,aJ)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
if H== -1{goto R
}
Z= *_i32(a,uint32(l0)+4)
aa= *_i32(a,uint32(Z)+236)
bR= *_i32(a,uint32(Z)+256)
if bR!=0{goto S
}
T:o=H
t=aa
U:if c<=o{h=o
p=t
goto c
}
P= *_i32(a,uint32(l0)+796)
if-1<=P{goto V
}
W:cf=Fn35902(m,g,P+1,l1)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
aX= *_i32(a,uint32(l0)+796)
if cf==0{u=aX
goto X
}
aY=aX
Y:ch= *_i32(a,uint32(l0)+808)
*_i32(a,uint32(ch+aY<<2))=o
ci= *_i32(a,uint32(l0)+796)
aZ=ci+1
*_i32(a,uint32(l0)+796)=aZ
u=aZ
X:if-1<=u{goto Z
}
aa:ck=Fn35902(m,g,u+1,l1)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
if ck==0{h=o
p=t
goto c
}
cm= *_i32(a,uint32(l0)+796)
a0=cm
ab:cn= *_i32(a,uint32(l0)+808)
*_i32(a,uint32(cn+a0<<2))=t
co= *_i32(a,uint32(l0)+796)
*_i32(a,uint32(l0)+796)=co+1
h=o
p=t
c:if h<c{k=h
aI=p
goto Q
}
R:v= *_i32(a,uint32(l0)+796)
if v==0{goto b
}
if v<=0{goto ac
}
ai=v-1
*_i32(a,uint32(l0)+796)=ai
cp= *_i32(a,uint32(l0)+808)
a2= *_i32(a,uint32(cp+ai<<2))
if ai==0{goto ad
}
a4=2
aj=v-a4
*_i32(a,uint32(l0)+796)=aj
cq= *_i32(a,uint32(l0)+808)
cr= *_i32(a,uint32(cq+aj<<(uint(a4)%32)))
Q=aj
ak=a2
R=cr
i:a5= *_i32(a,uint32(l0)+8)
w=(a5-1)&127
cs= *_i32(a,uint32(l0)+12)
if w==cs{goto ae
}
af: *_i32(a,uint32(l0)+20)=w
*_i32(a,uint32(l0)+8)=w
*_i32(a,uint32(l0)+16)=R
*_u16(a,uint32(l0+w<<1)+536)=uint16(ak)
*_i32(a,uint32(A+w<<2))=R
if Q==0{goto b
}
ct= *_i32(a,uint32(l0)+12)
cu= *_i32(a,uint32(l0)+8)
x=Q
al=cu
S=ct
ag:if x<=0{goto ah
}
am=x-1
*_i32(a,uint32(l0)+796)=am
cv= *_i32(a,uint32(l0)+808)
a7= *_i32(a,uint32(cv+am<<2))
if am==0{goto ai
}
a9=2
an=x-a9
*_i32(a,uint32(l0)+796)=an
cw= *_i32(a,uint32(l0)+808)
cx= *_i32(a,uint32(cw+an<<(uint(a9)%32)))
T=an
ao=a7
ap=cx
j:y=(al-1)&127
if S==y{goto aj
}
bb=S
ak: *_i32(a,uint32(l0)+8)=y
*_u16(a,uint32(l0+536+y<<1))=uint16(ao)
*_i32(a,uint32(A+y<<2))=ap
if T!=0{x=T
al=y
S=bb
goto ag
}
goto b
H:aC=0
Y=aC
q=aB
F=aC
goto g
a:return
I:bF= *_i32(a,uint32(l0)+800)
if G<bF{aF=G
goto L
}
goto J
M:bK= *_i32(a,uint32(l0)+800)
if r<bK{aH=r
goto P
}
goto N
k:base.Wasm_trap_unreachable()
for{}
S:bS= *_i32(a,uint32(Z)+244)
Fn34688(m,bS,k,H,aI,aa)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
bU= *_i32(a,uint32(l0)+4)
I= *_i32(a,uint32(bU)+244)
aK=I+24
bV= *_i32(a,uint32(I)+32)
if bV<=k{goto l
}
bW= *_i32(a,uint32(I)+28)
if k<bW{goto l
}
ab=H
ac=aa
aL=1
ad=k
l=I
n=aK
al:J= *_i32(a,uint32(l)+8)
K= *_i32(a,uint32(l)+24)
if K<0{goto m
}
if J<=K{goto m
}
ae= *_i32(a,uint32(l)+20)
bX= *_i32(a,uint32(ae+K<<2))
if ad!=bX{goto am
}
af=K+1
*_i32(a,uint32(n))=af
if uint32(J)<=uint32(af){goto an
}
bY= *_i32(a,uint32(ae+af<<2))
d=bY
ao:L= *_i32(a,uint32(l)+40)
if c<=d{h=d
p=L
goto c
}
N= *_i32(a,uint32(l0)+796)
if-1<=N{goto ap
}
aq:b1=Fn35902(m,g,N+1,l1)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
aS= *_i32(a,uint32(l0)+796)
if b1==0{s=aS
goto ar
}
aT=aS
as:b3= *_i32(a,uint32(l0)+808)
*_i32(a,uint32(b3+aT<<2))=d
b4= *_i32(a,uint32(l0)+796)
aU=b4+1
*_i32(a,uint32(l0)+796)=aU
s=aU
ar:if-1<=s{goto at
}
au:b6=Fn35902(m,g,s+1,l1)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
if b6==0{goto av
}
b8= *_i32(a,uint32(l0)+796)
aV=b8
aw:b9= *_i32(a,uint32(l0)+808)
*_i32(a,uint32(b9+aV<<2))=L
ca= *_i32(a,uint32(l0)+796)
*_i32(a,uint32(l0)+796)=ca+1
av:cb= *_i32(a,uint32(l0)+4)
O= *_i32(a,uint32(cb)+244)
aW=O+24
cc= *_i32(a,uint32(O)+32)
if d<cc{goto ax
}
ay: *_i32(a,uint32(aW))= -1
h=d
p=L
goto c
l: *_i32(a,uint32(aK))= -1
goto T
an: *_i32(a,uint32(n))= -1
if aL!=0{o=ab
t=ac
goto U
}
h=ab
p=ac
goto c
n:ag=aO
aQ=aP
az:aR= *_i32(a,uint32(ag))
if ad<aR{d=aR
goto ao
}
ah=aQ+1
*_i32(a,uint32(n))=ah
if J!=ah{ag=ag+4
aQ=ah
goto az
}
goto k
m:aN=0
*_i32(a,uint32(n))=aN
if J<=aN{goto k
}
bZ= *_i32(a,uint32(l)+20)
aO=bZ
aP=0
goto n
am:aM=0
*_i32(a,uint32(n))=aM
aO=ae
aP=aM
goto n
ap:b0= *_i32(a,uint32(l0)+800)
if N<b0{aT=N
goto as
}
goto aq
at:b5= *_i32(a,uint32(l0)+800)
if s<b5{aV=s
goto aw
}
goto au
ax:cd= *_i32(a,uint32(O)+28)
if cd<=d{ab=d
ac=L
aL=0
ad=d
l=O
n=aW
goto al
}
goto ay
V:ce= *_i32(a,uint32(l0)+800)
if P<ce{aY=P
goto Y
}
goto W
Z:cj= *_i32(a,uint32(l0)+800)
if u<cj{a0=u
goto ab
}
goto aa
ac:a1=0
Q=v
ak=a1
R=a1
goto i
ad:a3=0
Q=a3
ak=a2
R=a3
goto i
ae: *_i32(a,uint32(l0)+12)=(a5+126)&127
goto af
ah:a6=0
T=x
ao=a6
ap=a6
goto j
ai:a8=0
T=a8
ao=a7
ap=a8
goto j
aj:cy= *_i32(a,uint32(l0)+20)
if S==cy{goto b
}
ba=(al+126)&127
*_i32(a,uint32(l0)+12)=ba
bb=ba
goto ak
r: *_i32(a,uint32(l0)+12)=(bd+126)&127
goto s
}
func Fn36878(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var bA,bw,c,v,bB,w,x,bC,bD,q,bE,bF,r,bG,bH,y int32
var bI,bJ,s,p,bK,f,cc,b,bL,bx,bM,bN,bO,bP,z,cd int32
var A,ce,cf,cg,B,ch,C,ci,cj,ck,D,bQ,E,cl,F,cm int32
var G,bR,bS,cn,co,bT,H,bU,I,cp,J,cq,K,bV,cr,cs int32
var ct,cu,cv,cw,cx,bW,bX,cy,cz,cA,cB,cC,cD,cE,cF,cG int32
var cH,cI,L,N,O,cJ,P,Q,g,cK,R,S,cL,T,U,cM int32
var V,W,X,cN,cO,cP,cQ,cR,cS,cT,cU,cV,cW,cX,cY,cZ int32
var c0,c1,c2,Y,Z,aa,c3,ab,ac,h,c4,ad,ae,c5,af,ag int32
var c6,ah,ai,aj,c7,c8,c9,da,db,dc,dd,de,df,dg,dh,di int32
var dj,dk,dl,dm,t,u,ak,al,am,dn,an,ao,i,do,ap,aq int32
var dp,ar,as,dq,at,au,av,dr,ds,dt,du,dv,dw,dx,dy,dz int32
var dA,dB,dC,dD,dE,dF,dG,aw,ax,ay,dH,az,aA,j,dI,aB int32
var aC,dJ,aD,aE,dK,aF,aG,aH,dL,dM,dN,dO,dP,dQ,dR,dS int32
var dT,dU,dV,dW,dX,dY,dZ,d0,aI,aJ,aK,d1,aL,aM,k,d2 int32
var aN,aO,d3,aP,aQ,d4,aR,aS,aT,d5,d6,d7,d8,d9,ea,eb int32
var ec,ed,ee,ef,eg,eh,ei,ej,ek,aU,aV,aW,el,aX,aY,l int32
var em,aZ,a0,en,a1,a2,eo,a3,a4,a5,ep,eq,er,es,et,eu int32
var ev,ew,ex,ey,ez,eA,eB,eC,eD,eE,a6,a7,a8,eF,a9,ba int32
var n,eG,bb,bc,eH,bd,be,eI,bf,bg,bh,eJ,eK,eL,eM,eN int32
var eO,eP,eQ,eR,eS,eT,eU,eV,eW,eX,eY,bi,bj,eZ,bk,bl int32
var o,e0,bm,bn,e1,bo,bp,e2,bq,br,bs,e3,e4,e5,e6,e7 int32
var e8,e9,fa,fb,fc,fd,fe,ff,fg,fh,fi,fj,fk,fl,fm,fn int32
var bY,fo,fp,bZ,fq,b0,fr,d,bt,fs,ft,b1,fu,fv,b2,fw int32
var fx,fy,b3,fz,fA,fB,b4,fC,fD,b5,fE,fF,fG,fH,fI,b6 int32
var fJ,e,bu,fK,fL,b7,fM,fN,b8,fO,fP,fQ,b9,fR,fS,fT int32
var ca,fU,fV,cb,fW,fX,fY,fZ,f0,by,bv,bz int32
var f1,f2,f3,f4,f5,f6,f7,f8,f9,ga,gb,gc,gd,ge,gf,gg int64
var gh,gi,gj,gk,gl,gm,gn,gp,gq,gr,gs,gt,gu,gv,gw,gx int64
var gy,gz,gA,gB,gC,gD,gE,gF,gG,gH,gI,gJ,gK,gL,gM,gN int64
var gO,gP int64
bA=0
bw=m.G0
c=(bw-224)& -32
m.G0=c
Fn36873(m,l8,l7,c+96)
a=m.M
if 64<=uint32(l6){goto d
}
w=bA
e:if uint32(w|32)<=uint32(l6){goto f
}
bD=w
g:q=l6&31
if q!=0{goto h
}
i:if l0!=0{goto j
}
bH=0
if uint32(l2)<32{s=bH
goto a
}
y=bH
k:bI=32
Fn36879(m,c+bI,l1+y,c+96)
a=m.M
bJ=y+bI
if uint32(y- -64)<=uint32(l2){y=bJ
goto k
}
s=bJ
a:p=l2&31
if p!=0{goto l
}
m:Fn36877(m,c,l4,base.I64_extend_i32_u(l6),base.I64_extend_i32_u(l2),c+96)
a=m.M
switch l4-16{case 0:goto n
default:bv= -1
case 16:goto o
}
p:if l0==0{bz=bv
goto b
}
if l2==0{bz=bv
goto b
}
base.MemoryFill(m,l0,int32(0),l2)
m.G0=bw
return bv
d:v=bA
q:Fn36874(m,l5+v,c+96)
a=m.M
bB=v- -64
if uint32(v+128)<=uint32(l6){v=bB
goto q
}
w=bB
goto e
f:x=w
r:Fn36875(m,l5+x,c+96)
a=m.M
bC=x+32
if uint32(x- -64)<=uint32(l6){x=bC
goto r
}
bD=bC
goto g
h:bE=32-q
if bE!=0{goto s
}
t:if q!=0{goto u
}
v:Fn36875(m,c- -64,c+96)
a=m.M
goto i
s:base.MemoryFill(m,c- -64|q,int32(0),bE)
goto t
u:base.MemoryCopy(m,c- -64,l5+bD,q)
goto v
j:bF=0
if uint32(l2)<32{s=bF
goto a
}
r=bF
w:Fn36879(m,l0+r,l1+r,c+96)
a=m.M
bG=r+32
if uint32(r- -64)<=uint32(l2){r=bG
goto w
}
s=bG
goto a
l:if l0!=0{goto x
}
bK=c+32
y:f=c+96
cc=m.G0
b=cc-320
m.G0=b
bL=b+256+p
bx=32-p
bM=0
bN=base.B2i32(bx==bM)
if bN==bM{goto z
}
A:bO=0
bP=base.B2i32(p==bO)
if bP==bO{goto B
}
C:z=c+112
cd= *_i32(a,uint32(z))
A=c+144
ce= *_i32(a,uint32(A))
cf= *_i32(a,uint32(c+116))
cg= *_i32(a,uint32(c+148))
B=c+120
ch= *_i32(a,uint32(B))
C=c+152
ci= *_i32(a,uint32(C))
cj= *_i32(a,uint32(c+124))
ck= *_i32(a,uint32(c+156))
D=c+128
bQ= *_i32(a,uint32(D))
E=c+176
cl= *_i32(a,uint32(E))
F=c+208
cm= *_i32(a,uint32(F))
G=c+192
bR= *_i32(a,uint32(G))
bS= *_i32(a,uint32(c+132))
cn= *_i32(a,uint32(c+180))
co= *_i32(a,uint32(c+212))
bT= *_i32(a,uint32(c+196))
H=c+136
bU= *_i32(a,uint32(H))
I=c+184
cp= *_i32(a,uint32(I))
J=c+216
cq= *_i32(a,uint32(J))
K=c+200
bV= *_i32(a,uint32(K))
cr= *_i32(a,uint32(b)+256)
cs= *_i32(a,uint32(b)+260)
ct= *_i32(a,uint32(b)+264)
cu= *_i32(a,uint32(b)+268)
cv= *_i32(a,uint32(b)+272)
cw= *_i32(a,uint32(b)+276)
cx= *_i32(a,uint32(b)+280)
bW= *_i32(a,uint32(c+140))
bX= *_i32(a,uint32(c+204))
cy= *_i32(a,uint32(c+220))
cz= *_i32(a,uint32(c+188))
cA= *_i32(a,uint32(b)+284)
*_i32(a,uint32(b)+284)=bW^(bX&cy^(cz^cA))
*_i32(a,uint32(b)+280)=bU^(bV&cq^(cp^cx))
*_i32(a,uint32(b)+276)=bS^(bT&co^(cn^cw))
*_i32(a,uint32(b)+272)=bQ^(bR&cm^(cl^cv))
*_i32(a,uint32(b)+268)=bX^(ck&bW^(cj^cu))
*_i32(a,uint32(b)+264)=bV^(bU&ci^(ch^ct))
*_i32(a,uint32(b)+260)=bT^(bS&cg^(cf^cs))
*_i32(a,uint32(b)+256)=bR^(bQ&ce^(cd^cr))
if bN==0{goto D
}
E:if bP==0{goto F
}
G:cB= *_i32(a,uint32(b)+284)
cC= *_i32(a,uint32(b)+280)
cD= *_i32(a,uint32(b)+276)
cE= *_i32(a,uint32(b)+272)
cF= *_i32(a,uint32(b)+256)
cG= *_i32(a,uint32(b)+260)
cH= *_i32(a,uint32(b)+264)
cI= *_i32(a,uint32(b)+268)
f1= *_i64(a,uint32(J))
*_i64(a,uint32(b)+312)=f1
f2= *_i64(a,uint32(F))
*_i64(a,uint32(b)+304)=f2
f3= *_i64(a,uint32(G))
*_i64(a,uint32(b)+240)=f3
f4= *_i64(a,uint32(K))
*_i64(a,uint32(b)+248)=f4
f5= *_i64(a,uint32(F))
*_i64(a,uint32(b)+224)=f5
f6= *_i64(a,uint32(J))
*_i64(a,uint32(b)+232)=f6
L=b+288
N=b+240
O=b+224
cJ= *_i32(a,uint32(O))
P= *_i32(a,uint32(N)+12)
Q=22
g=1020
cK= *_i32(a,uint32(int32(uint32(P)>>(uint(Q)%32))&g)+uint32(_consts[188]))
R= *_i32(a,uint32(N)+8)
S=14
cL= *_i32(a,uint32(int32(uint32(R)>>(uint(S)%32))&g)+uint32(_consts[189]))
T= *_i32(a,uint32(N)+4)
U=6
cM= *_i32(a,uint32(int32(uint32(T)>>(uint(U)%32))&g)+uint32(_consts[190]))
V= *_i32(a,uint32(N))
W=255
X=2
cN= *_i32(a,uint32(V&W<<(uint(X)%32))+uint32(_consts[191]))
*_i32(a,uint32(L))=cJ^(cK^(cL^(cM^cN)))
cO= *_i32(a,uint32(O)+4)
cP= *_i32(a,uint32(int32(uint32(V)>>(uint(Q)%32))&g)+uint32(_consts[188]))
cQ= *_i32(a,uint32(int32(uint32(P)>>(uint(S)%32))&g)+uint32(_consts[189]))
cR= *_i32(a,uint32(int32(uint32(R)>>(uint(U)%32))&g)+uint32(_consts[190]))
cS= *_i32(a,uint32(T&W<<(uint(X)%32))+uint32(_consts[191]))
*_i32(a,uint32(L)+4)=cO^(cP^(cQ^(cR^cS)))
cT= *_i32(a,uint32(O)+8)
cU= *_i32(a,uint32(int32(uint32(T)>>(uint(Q)%32))&g)+uint32(_consts[188]))
cV= *_i32(a,uint32(int32(uint32(V)>>(uint(S)%32))&g)+uint32(_consts[189]))
cW= *_i32(a,uint32(int32(uint32(P)>>(uint(U)%32))&g)+uint32(_consts[190]))
cX= *_i32(a,uint32(R&W<<(uint(X)%32))+uint32(_consts[191]))
*_i32(a,uint32(L)+8)=cT^(cU^(cV^(cW^cX)))
cY= *_i32(a,uint32(O)+12)
cZ= *_i32(a,uint32(int32(uint32(R)>>(uint(Q)%32))&g)+uint32(_consts[188]))
c0= *_i32(a,uint32(int32(uint32(T)>>(uint(S)%32))&g)+uint32(_consts[189]))
c1= *_i32(a,uint32(int32(uint32(V)>>(uint(U)%32))&g)+uint32(_consts[190]))
c2= *_i32(a,uint32(P&W<<(uint(X)%32))+uint32(_consts[191]))
*_i32(a,uint32(L)+12)=cY^(cZ^(c0^(c1^c2)))
f7= *_i64(a,uint32(b)+296)
*_i64(a,uint32(J))=f7
f8= *_i64(a,uint32(b)+288)
*_i64(a,uint32(F))=f8
f9= *_i64(a,uint32(E))
*_i64(a,uint32(b)+208)=f9
ga= *_i64(a,uint32(I))
*_i64(a,uint32(b)+216)=ga
gb= *_i64(a,uint32(G))
*_i64(a,uint32(b)+192)=gb
gc= *_i64(a,uint32(K))
*_i64(a,uint32(b)+200)=gc
Y=b+288
Z=b+208
aa=b+192
c3= *_i32(a,uint32(aa))
ab= *_i32(a,uint32(Z)+12)
ac=22
h=1020
c4= *_i32(a,uint32(int32(uint32(ab)>>(uint(ac)%32))&h)+uint32(_consts[188]))
ad= *_i32(a,uint32(Z)+8)
ae=14
c5= *_i32(a,uint32(int32(uint32(ad)>>(uint(ae)%32))&h)+uint32(_consts[189]))
af= *_i32(a,uint32(Z)+4)
ag=6
c6= *_i32(a,uint32(int32(uint32(af)>>(uint(ag)%32))&h)+uint32(_consts[190]))
ah= *_i32(a,uint32(Z))
ai=255
aj=2
c7= *_i32(a,uint32(ah&ai<<(uint(aj)%32))+uint32(_consts[191]))
*_i32(a,uint32(Y))=c3^(c4^(c5^(c6^c7)))
c8= *_i32(a,uint32(aa)+4)
c9= *_i32(a,uint32(int32(uint32(ah)>>(uint(ac)%32))&h)+uint32(_consts[188]))
da= *_i32(a,uint32(int32(uint32(ab)>>(uint(ae)%32))&h)+uint32(_consts[189]))
db= *_i32(a,uint32(int32(uint32(ad)>>(uint(ag)%32))&h)+uint32(_consts[190]))
dc= *_i32(a,uint32(af&ai<<(uint(aj)%32))+uint32(_consts[191]))
*_i32(a,uint32(Y)+4)=c8^(c9^(da^(db^dc)))
dd= *_i32(a,uint32(aa)+8)
de= *_i32(a,uint32(int32(uint32(af)>>(uint(ac)%32))&h)+uint32(_consts[188]))
df= *_i32(a,uint32(int32(uint32(ah)>>(uint(ae)%32))&h)+uint32(_consts[189]))
dg= *_i32(a,uint32(int32(uint32(ab)>>(uint(ag)%32))&h)+uint32(_consts[190]))
dh= *_i32(a,uint32(ad&ai<<(uint(aj)%32))+uint32(_consts[191]))
*_i32(a,uint32(Y)+8)=dd^(de^(df^(dg^dh)))
di= *_i32(a,uint32(aa)+12)
dj= *_i32(a,uint32(int32(uint32(ad)>>(uint(ac)%32))&h)+uint32(_consts[188]))
dk= *_i32(a,uint32(int32(uint32(af)>>(uint(ae)%32))&h)+uint32(_consts[189]))
dl= *_i32(a,uint32(int32(uint32(ah)>>(uint(ag)%32))&h)+uint32(_consts[190]))
dm= *_i32(a,uint32(ab&ai<<(uint(aj)%32))+uint32(_consts[191]))
*_i32(a,uint32(Y)+12)=di^(dj^(dk^(dl^dm)))
gd= *_i64(a,uint32(b)+296)
*_i64(a,uint32(K))=gd
ge= *_i64(a,uint32(b)+288)
*_i64(a,uint32(G))=ge
t=f- -64
gf= *_i64(a,uint32(t))
*_i64(a,uint32(b)+176)=gf
u=c+168
gg= *_i64(a,uint32(u))
*_i64(a,uint32(b)+184)=gg
gh= *_i64(a,uint32(E))
*_i64(a,uint32(b)+160)=gh
gi= *_i64(a,uint32(I))
*_i64(a,uint32(b)+168)=gi
ak=b+288
al=b+176
am=b+160
dn= *_i32(a,uint32(am))
an= *_i32(a,uint32(al)+12)
ao=22
i=1020
do= *_i32(a,uint32(int32(uint32(an)>>(uint(ao)%32))&i)+uint32(_consts[188]))
ap= *_i32(a,uint32(al)+8)
aq=14
dp= *_i32(a,uint32(int32(uint32(ap)>>(uint(aq)%32))&i)+uint32(_consts[189]))
ar= *_i32(a,uint32(al)+4)
as=6
dq= *_i32(a,uint32(int32(uint32(ar)>>(uint(as)%32))&i)+uint32(_consts[190]))
at= *_i32(a,uint32(al))
au=255
av=2
dr= *_i32(a,uint32(at&au<<(uint(av)%32))+uint32(_consts[191]))
*_i32(a,uint32(ak))=dn^(do^(dp^(dq^dr)))
ds= *_i32(a,uint32(am)+4)
dt= *_i32(a,uint32(int32(uint32(at)>>(uint(ao)%32))&i)+uint32(_consts[188]))
du= *_i32(a,uint32(int32(uint32(an)>>(uint(aq)%32))&i)+uint32(_consts[189]))
dv= *_i32(a,uint32(int32(uint32(ap)>>(uint(as)%32))&i)+uint32(_consts[190]))
dw= *_i32(a,uint32(ar&au<<(uint(av)%32))+uint32(_consts[191]))
*_i32(a,uint32(ak)+4)=ds^(dt^(du^(dv^dw)))
dx= *_i32(a,uint32(am)+8)
dy= *_i32(a,uint32(int32(uint32(ar)>>(uint(ao)%32))&i)+uint32(_consts[188]))
dz= *_i32(a,uint32(int32(uint32(at)>>(uint(aq)%32))&i)+uint32(_consts[189]))
dA= *_i32(a,uint32(int32(uint32(an)>>(uint(as)%32))&i)+uint32(_consts[190]))
dB= *_i32(a,uint32(ap&au<<(uint(av)%32))+uint32(_consts[191]))
*_i32(a,uint32(ak)+8)=dx^(dy^(dz^(dA^dB)))
dC= *_i32(a,uint32(am)+12)
dD= *_i32(a,uint32(int32(uint32(ap)>>(uint(ao)%32))&i)+uint32(_consts[188]))
dE= *_i32(a,uint32(int32(uint32(ar)>>(uint(aq)%32))&i)+uint32(_consts[189]))
dF= *_i32(a,uint32(int32(uint32(at)>>(uint(as)%32))&i)+uint32(_consts[190]))
dG= *_i32(a,uint32(an&au<<(uint(av)%32))+uint32(_consts[191]))
*_i32(a,uint32(ak)+12)=dC^(dD^(dE^(dF^dG)))
gj= *_i64(a,uint32(b)+296)
*_i64(a,uint32(I))=gj
gk= *_i64(a,uint32(b)+288)
*_i64(a,uint32(E))=gk
gl= *_i64(a,uint32(A))
*_i64(a,uint32(b)+144)=gl
gm= *_i64(a,uint32(C))
*_i64(a,uint32(b)+152)=gm
gn= *_i64(a,uint32(t))
*_i64(a,uint32(b)+128)=gn
gp= *_i64(a,uint32(u))
*_i64(a,uint32(b)+136)=gp
aw=b+288
ax=b+144
ay=b+128
dH= *_i32(a,uint32(ay))
az= *_i32(a,uint32(ax)+12)
aA=22
j=1020
dI= *_i32(a,uint32(int32(uint32(az)>>(uint(aA)%32))&j)+uint32(_consts[188]))
aB= *_i32(a,uint32(ax)+8)
aC=14
dJ= *_i32(a,uint32(int32(uint32(aB)>>(uint(aC)%32))&j)+uint32(_consts[189]))
aD= *_i32(a,uint32(ax)+4)
aE=6
dK= *_i32(a,uint32(int32(uint32(aD)>>(uint(aE)%32))&j)+uint32(_consts[190]))
aF= *_i32(a,uint32(ax))
aG=255
aH=2
dL= *_i32(a,uint32(aF&aG<<(uint(aH)%32))+uint32(_consts[191]))
*_i32(a,uint32(aw))=dH^(dI^(dJ^(dK^dL)))
dM= *_i32(a,uint32(ay)+4)
dN= *_i32(a,uint32(int32(uint32(aF)>>(uint(aA)%32))&j)+uint32(_consts[188]))
dO= *_i32(a,uint32(int32(uint32(az)>>(uint(aC)%32))&j)+uint32(_consts[189]))
dP= *_i32(a,uint32(int32(uint32(aB)>>(uint(aE)%32))&j)+uint32(_consts[190]))
dQ= *_i32(a,uint32(aD&aG<<(uint(aH)%32))+uint32(_consts[191]))
*_i32(a,uint32(aw)+4)=dM^(dN^(dO^(dP^dQ)))
dR= *_i32(a,uint32(ay)+8)
dS= *_i32(a,uint32(int32(uint32(aD)>>(uint(aA)%32))&j)+uint32(_consts[188]))
dT= *_i32(a,uint32(int32(uint32(aF)>>(uint(aC)%32))&j)+uint32(_consts[189]))
dU= *_i32(a,uint32(int32(uint32(az)>>(uint(aE)%32))&j)+uint32(_consts[190]))
dV= *_i32(a,uint32(aB&aG<<(uint(aH)%32))+uint32(_consts[191]))
*_i32(a,uint32(aw)+8)=dR^(dS^(dT^(dU^dV)))
dW= *_i32(a,uint32(ay)+12)
dX= *_i32(a,uint32(int32(uint32(aB)>>(uint(aA)%32))&j)+uint32(_consts[188]))
dY= *_i32(a,uint32(int32(uint32(aD)>>(uint(aC)%32))&j)+uint32(_consts[189]))
dZ= *_i32(a,uint32(int32(uint32(aF)>>(uint(aE)%32))&j)+uint32(_consts[190]))
d0= *_i32(a,uint32(az&aG<<(uint(aH)%32))+uint32(_consts[191]))
*_i32(a,uint32(aw)+12)=dW^(dX^(dY^(dZ^d0)))
gq= *_i64(a,uint32(b)+296)
*_i64(a,uint32(u))=gq
gr= *_i64(a,uint32(b)+288)
*_i64(a,uint32(t))=gr
gs= *_i64(a,uint32(D))
*_i64(a,uint32(b)+112)=gs
gt= *_i64(a,uint32(H))
*_i64(a,uint32(b)+120)=gt
gu= *_i64(a,uint32(A))
*_i64(a,uint32(b)+96)=gu
gv= *_i64(a,uint32(C))
*_i64(a,uint32(b)+104)=gv
aI=b+288
aJ=b+112
aK=b+96
d1= *_i32(a,uint32(aK))
aL= *_i32(a,uint32(aJ)+12)
aM=22
k=1020
d2= *_i32(a,uint32(int32(uint32(aL)>>(uint(aM)%32))&k)+uint32(_consts[188]))
aN= *_i32(a,uint32(aJ)+8)
aO=14
d3= *_i32(a,uint32(int32(uint32(aN)>>(uint(aO)%32))&k)+uint32(_consts[189]))
aP= *_i32(a,uint32(aJ)+4)
aQ=6
d4= *_i32(a,uint32(int32(uint32(aP)>>(uint(aQ)%32))&k)+uint32(_consts[190]))
aR= *_i32(a,uint32(aJ))
aS=255
aT=2
d5= *_i32(a,uint32(aR&aS<<(uint(aT)%32))+uint32(_consts[191]))
*_i32(a,uint32(aI))=d1^(d2^(d3^(d4^d5)))
d6= *_i32(a,uint32(aK)+4)
d7= *_i32(a,uint32(int32(uint32(aR)>>(uint(aM)%32))&k)+uint32(_consts[188]))
d8= *_i32(a,uint32(int32(uint32(aL)>>(uint(aO)%32))&k)+uint32(_consts[189]))
d9= *_i32(a,uint32(int32(uint32(aN)>>(uint(aQ)%32))&k)+uint32(_consts[190]))
ea= *_i32(a,uint32(aP&aS<<(uint(aT)%32))+uint32(_consts[191]))
*_i32(a,uint32(aI)+4)=d6^(d7^(d8^(d9^ea)))
eb= *_i32(a,uint32(aK)+8)
ec= *_i32(a,uint32(int32(uint32(aP)>>(uint(aM)%32))&k)+uint32(_consts[188]))
ed= *_i32(a,uint32(int32(uint32(aR)>>(uint(aO)%32))&k)+uint32(_consts[189]))
ee= *_i32(a,uint32(int32(uint32(aL)>>(uint(aQ)%32))&k)+uint32(_consts[190]))
ef= *_i32(a,uint32(aN&aS<<(uint(aT)%32))+uint32(_consts[191]))
*_i32(a,uint32(aI)+8)=eb^(ec^(ed^(ee^ef)))
eg= *_i32(a,uint32(aK)+12)
eh= *_i32(a,uint32(int32(uint32(aN)>>(uint(aM)%32))&k)+uint32(_consts[188]))
ei= *_i32(a,uint32(int32(uint32(aP)>>(uint(aO)%32))&k)+uint32(_consts[189]))
ej= *_i32(a,uint32(int32(uint32(aR)>>(uint(aQ)%32))&k)+uint32(_consts[190]))
ek= *_i32(a,uint32(aL&aS<<(uint(aT)%32))+uint32(_consts[191]))
*_i32(a,uint32(aI)+12)=eg^(eh^(ei^(ej^ek)))
gw= *_i64(a,uint32(b)+296)
*_i64(a,uint32(C))=gw
gx= *_i64(a,uint32(b)+288)
*_i64(a,uint32(A))=gx
gy= *_i64(a,uint32(z))
*_i64(a,uint32(b)+80)=gy
gz= *_i64(a,uint32(B))
*_i64(a,uint32(b)+88)=gz
gA= *_i64(a,uint32(D))
*_i64(a,uint32(b)+64)=gA
gB= *_i64(a,uint32(H))
*_i64(a,uint32(b)+72)=gB
aU=b+288
aV=b+80
aW=b- -64
el= *_i32(a,uint32(aW))
aX= *_i32(a,uint32(aV)+12)
aY=22
l=1020
em= *_i32(a,uint32(int32(uint32(aX)>>(uint(aY)%32))&l)+uint32(_consts[188]))
aZ= *_i32(a,uint32(aV)+8)
a0=14
en= *_i32(a,uint32(int32(uint32(aZ)>>(uint(a0)%32))&l)+uint32(_consts[189]))
a1= *_i32(a,uint32(aV)+4)
a2=6
eo= *_i32(a,uint32(int32(uint32(a1)>>(uint(a2)%32))&l)+uint32(_consts[190]))
a3= *_i32(a,uint32(aV))
a4=255
a5=2
ep= *_i32(a,uint32(a3&a4<<(uint(a5)%32))+uint32(_consts[191]))
*_i32(a,uint32(aU))=el^(em^(en^(eo^ep)))
eq= *_i32(a,uint32(aW)+4)
er= *_i32(a,uint32(int32(uint32(a3)>>(uint(aY)%32))&l)+uint32(_consts[188]))
es= *_i32(a,uint32(int32(uint32(aX)>>(uint(a0)%32))&l)+uint32(_consts[189]))
et= *_i32(a,uint32(int32(uint32(aZ)>>(uint(a2)%32))&l)+uint32(_consts[190]))
eu= *_i32(a,uint32(a1&a4<<(uint(a5)%32))+uint32(_consts[191]))
*_i32(a,uint32(aU)+4)=eq^(er^(es^(et^eu)))
ev= *_i32(a,uint32(aW)+8)
ew= *_i32(a,uint32(int32(uint32(a1)>>(uint(aY)%32))&l)+uint32(_consts[188]))
ex= *_i32(a,uint32(int32(uint32(a3)>>(uint(a0)%32))&l)+uint32(_consts[189]))
ey= *_i32(a,uint32(int32(uint32(aX)>>(uint(a2)%32))&l)+uint32(_consts[190]))
ez= *_i32(a,uint32(aZ&a4<<(uint(a5)%32))+uint32(_consts[191]))
*_i32(a,uint32(aU)+8)=ev^(ew^(ex^(ey^ez)))
eA= *_i32(a,uint32(aW)+12)
eB= *_i32(a,uint32(int32(uint32(aZ)>>(uint(aY)%32))&l)+uint32(_consts[188]))
eC= *_i32(a,uint32(int32(uint32(a1)>>(uint(a0)%32))&l)+uint32(_consts[189]))
eD= *_i32(a,uint32(int32(uint32(a3)>>(uint(a2)%32))&l)+uint32(_consts[190]))
eE= *_i32(a,uint32(aX&a4<<(uint(a5)%32))+uint32(_consts[191]))
*_i32(a,uint32(aU)+12)=eA^(eB^(eC^(eD^eE)))
gC= *_i64(a,uint32(b)+296)
*_i64(a,uint32(H))=gC
gD= *_i64(a,uint32(b)+288)
*_i64(a,uint32(D))=gD
gE= *_i64(a,uint32(f))
*_i64(a,uint32(b)+48)=gE
gF= *_i64(a,uint32(f)+8)
*_i64(a,uint32(b)+56)=gF
gG= *_i64(a,uint32(z))
*_i64(a,uint32(b)+32)=gG
gH= *_i64(a,uint32(B))
*_i64(a,uint32(b)+40)=gH
a6=b+288
a7=b+48
a8=b+32
eF= *_i32(a,uint32(a8))
a9= *_i32(a,uint32(a7)+12)
ba=22
n=1020
eG= *_i32(a,uint32(int32(uint32(a9)>>(uint(ba)%32))&n)+uint32(_consts[188]))
bb= *_i32(a,uint32(a7)+8)
bc=14
eH= *_i32(a,uint32(int32(uint32(bb)>>(uint(bc)%32))&n)+uint32(_consts[189]))
bd= *_i32(a,uint32(a7)+4)
be=6
eI= *_i32(a,uint32(int32(uint32(bd)>>(uint(be)%32))&n)+uint32(_consts[190]))
bf= *_i32(a,uint32(a7))
bg=255
bh=2
eJ= *_i32(a,uint32(bf&bg<<(uint(bh)%32))+uint32(_consts[191]))
*_i32(a,uint32(a6))=eF^(eG^(eH^(eI^eJ)))
eK= *_i32(a,uint32(a8)+4)
eL= *_i32(a,uint32(int32(uint32(bf)>>(uint(ba)%32))&n)+uint32(_consts[188]))
eM= *_i32(a,uint32(int32(uint32(a9)>>(uint(bc)%32))&n)+uint32(_consts[189]))
eN= *_i32(a,uint32(int32(uint32(bb)>>(uint(be)%32))&n)+uint32(_consts[190]))
eO= *_i32(a,uint32(bd&bg<<(uint(bh)%32))+uint32(_consts[191]))
*_i32(a,uint32(a6)+4)=eK^(eL^(eM^(eN^eO)))
eP= *_i32(a,uint32(a8)+8)
eQ= *_i32(a,uint32(int32(uint32(bd)>>(uint(ba)%32))&n)+uint32(_consts[188]))
eR= *_i32(a,uint32(int32(uint32(bf)>>(uint(bc)%32))&n)+uint32(_consts[189]))
eS= *_i32(a,uint32(int32(uint32(a9)>>(uint(be)%32))&n)+uint32(_consts[190]))
eT= *_i32(a,uint32(bb&bg<<(uint(bh)%32))+uint32(_consts[191]))
*_i32(a,uint32(a6)+8)=eP^(eQ^(eR^(eS^eT)))
eU= *_i32(a,uint32(a8)+12)
eV= *_i32(a,uint32(int32(uint32(bb)>>(uint(ba)%32))&n)+uint32(_consts[188]))
eW= *_i32(a,uint32(int32(uint32(bd)>>(uint(bc)%32))&n)+uint32(_consts[189]))
eX= *_i32(a,uint32(int32(uint32(bf)>>(uint(be)%32))&n)+uint32(_consts[190]))
eY= *_i32(a,uint32(a9&bg<<(uint(bh)%32))+uint32(_consts[191]))
*_i32(a,uint32(a6)+12)=eU^(eV^(eW^(eX^eY)))
gI= *_i64(a,uint32(b)+296)
*_i64(a,uint32(B))=gI
gJ= *_i64(a,uint32(b)+288)
*_i64(a,uint32(z))=gJ
gK= *_i64(a,uint32(b)+304)
*_i64(a,uint32(b)+16)=gK
gL= *_i64(a,uint32(b)+312)
*_i64(a,uint32(b)+24)=gL
gM= *_i64(a,uint32(f))
*_i64(a,uint32(b))=gM
gN= *_i64(a,uint32(f)+8)
*_i64(a,uint32(b)+8)=gN
bi=b+288
bj=b+16
eZ= *_i32(a,uint32(b))
bk= *_i32(a,uint32(bj)+12)
bl=22
o=1020
e0= *_i32(a,uint32(int32(uint32(bk)>>(uint(bl)%32))&o)+uint32(_consts[188]))
bm= *_i32(a,uint32(bj)+8)
bn=14
e1= *_i32(a,uint32(int32(uint32(bm)>>(uint(bn)%32))&o)+uint32(_consts[189]))
bo= *_i32(a,uint32(bj)+4)
bp=6
e2= *_i32(a,uint32(int32(uint32(bo)>>(uint(bp)%32))&o)+uint32(_consts[190]))
bq= *_i32(a,uint32(bj))
br=255
bs=2
e3= *_i32(a,uint32(bq&br<<(uint(bs)%32))+uint32(_consts[191]))
*_i32(a,uint32(bi))=eZ^(e0^(e1^(e2^e3)))
e4= *_i32(a,uint32(b)+4)
e5= *_i32(a,uint32(int32(uint32(bq)>>(uint(bl)%32))&o)+uint32(_consts[188]))
e6= *_i32(a,uint32(int32(uint32(bk)>>(uint(bn)%32))&o)+uint32(_consts[189]))
e7= *_i32(a,uint32(int32(uint32(bm)>>(uint(bp)%32))&o)+uint32(_consts[190]))
e8= *_i32(a,uint32(bo&br<<(uint(bs)%32))+uint32(_consts[191]))
*_i32(a,uint32(bi)+4)=e4^(e5^(e6^(e7^e8)))
e9= *_i32(a,uint32(b)+8)
fa= *_i32(a,uint32(int32(uint32(bo)>>(uint(bl)%32))&o)+uint32(_consts[188]))
fb= *_i32(a,uint32(int32(uint32(bq)>>(uint(bn)%32))&o)+uint32(_consts[189]))
fc= *_i32(a,uint32(int32(uint32(bk)>>(uint(bp)%32))&o)+uint32(_consts[190]))
fd= *_i32(a,uint32(bm&br<<(uint(bs)%32))+uint32(_consts[191]))
*_i32(a,uint32(bi)+8)=e9^(fa^(fb^(fc^fd)))
fe= *_i32(a,uint32(b)+12)
ff= *_i32(a,uint32(int32(uint32(bm)>>(uint(bl)%32))&o)+uint32(_consts[188]))
fg= *_i32(a,uint32(int32(uint32(bo)>>(uint(bn)%32))&o)+uint32(_consts[189]))
fh= *_i32(a,uint32(int32(uint32(bq)>>(uint(bp)%32))&o)+uint32(_consts[190]))
fi= *_i32(a,uint32(bk&br<<(uint(bs)%32))+uint32(_consts[191]))
*_i32(a,uint32(bi)+12)=fe^(ff^(fg^(fh^fi)))
gO= *_i64(a,uint32(b)+296)
*_i64(a,uint32(f)+8)=gO
gP= *_i64(a,uint32(b)+288)
*_i64(a,uint32(f))=gP
fj= *_i32(a,uint32(f)+12)
*_i32(a,uint32(f)+12)=cI^fj
fk= *_i32(a,uint32(f)+8)
*_i32(a,uint32(f)+8)=cH^fk
fl= *_i32(a,uint32(f)+4)
*_i32(a,uint32(f)+4)=cG^fl
fm= *_i32(a,uint32(f))
*_i32(a,uint32(f))=cF^fm
fn= *_i32(a,uint32(t))
*_i32(a,uint32(t))=cE^fn
bY=c+164
fo= *_i32(a,uint32(bY))
*_i32(a,uint32(bY))=cD^fo
fp= *_i32(a,uint32(u))
*_i32(a,uint32(u))=cC^fp
bZ=c+172
fq= *_i32(a,uint32(bZ))
*_i32(a,uint32(bZ))=cB^fq
m.G0=b+320
goto m
x:bK=l0+s
goto y
z:base.MemoryFill(m,bL,int32(0),bx)
goto A
B:base.MemoryCopy(m,b+256,l1+s,p)
goto C
D:base.MemoryFill(m,bL,int32(0),bx)
goto E
F:base.MemoryCopy(m,bK,b+256,p)
goto G
b:m.G0=bw
return bz
H:bz=0
goto b
c:if by==0{goto H
}
bv=by
goto p
o:b6=0
fJ=m.G0
e=fJ-16
*_i32(a,uint32(e)+12)=c
*_i32(a,uint32(e)+8)=l3
*_u16(a,uint32(e)+6)=uint16(b6)
bu=b6
I:fK=int32(*_u16(a,uint32(e)+6))
fL= *_i32(a,uint32(e)+12)
b7=fL+bu
fM=int32(*_u8(a,uint32(b7)))
fN= *_i32(a,uint32(e)+8)
b8=fN+bu
fO=int32(*_u8(a,uint32(b8)))
fP=fK|(fM^fO)
*_u16(a,uint32(e)+6)=uint16(fP)
fQ=int32(*_u16(a,uint32(e)+6))
b9=1
fR=int32(*_u8(a,uint32(b7+b9)))
fS=int32(*_u8(a,uint32(b8+b9)))
fT=fQ|(fR^fS)
*_u16(a,uint32(e)+6)=uint16(fT)
ca=bu+2
if ca!=32{bu=ca
goto I
}
fU=int32(*_u16(a,uint32(e)+6))
*_u16(a,uint32(e)+6)=uint16(fU)
fV=int32(*_u16(a,uint32(e)+6))
cb=1
fW=fV-cb
*_u16(a,uint32(e)+6)=uint16(fW)
fX=int32(*(*uint16)(unsafe.Add(a,_consts[192])))
fY=int32(*_u16(a,uint32(e)+6))
fZ=int32(uint32(fX)>>2)^int32(uint32(fY)>>15)
*_u16(a,uint32(e)+6)=uint16(fZ)
f0=int32(*_u16(a,uint32(e)+6))
by=f0-cb
goto c
n:b0=0
fr=m.G0
d=fr-16
*_i32(a,uint32(d)+12)=c
*_i32(a,uint32(d)+8)=l3
*_u16(a,uint32(d)+6)=uint16(b0)
bt=b0
J:fs=int32(*_u16(a,uint32(d)+6))
ft= *_i32(a,uint32(d)+12)
b1=ft+bt
fu=int32(*_u8(a,uint32(b1)))
fv= *_i32(a,uint32(d)+8)
b2=fv+bt
fw=int32(*_u8(a,uint32(b2)))
fx=fs|(fu^fw)
*_u16(a,uint32(d)+6)=uint16(fx)
fy=int32(*_u16(a,uint32(d)+6))
b3=1
fz=int32(*_u8(a,uint32(b1+b3)))
fA=int32(*_u8(a,uint32(b2+b3)))
fB=fy|(fz^fA)
*_u16(a,uint32(d)+6)=uint16(fB)
b4=bt+2
if b4!=16{bt=b4
goto J
}
fC=int32(*_u16(a,uint32(d)+6))
*_u16(a,uint32(d)+6)=uint16(fC)
fD=int32(*_u16(a,uint32(d)+6))
b5=1
fE=fD-b5
*_u16(a,uint32(d)+6)=uint16(fE)
fF=int32(*(*uint16)(unsafe.Add(a,_consts[192])))
fG=int32(*_u16(a,uint32(d)+6))
fH=int32(uint32(fF)>>2)^int32(uint32(fG)>>15)
*_u16(a,uint32(d)+6)=uint16(fH)
fI=int32(*_u16(a,uint32(d)+6))
by=fI-b5
goto c
}
func _f32(a unsafe.Pointer,x uint32)*float32{return(*float32)(unsafe.Add(a,x))}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
