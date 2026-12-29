//go:build !arm64 && !amd64

package p154
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p153"
"math"
"unsafe"
)
func Fn714(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,ai,b,p,aj,q,ak,r,u,P,al,Q,R,am,an,S int32
var l,i,v,ao,T,ap,aq,w,x,ar,U,as,at,y,z,A int32
var B,C,D,E,au,j,av,aw,F,ax,V,ay,W,e,d,c int32
var X,G,Y,az,aA,s,Z,aB,aC,n,aD,aE,aF,aG,aH,aI int32
var aJ,aK,aL,aM,aa,aN,aO,ab,aP,ac,aQ,aR,H,I,aS,J int32
var K,L,ad,t,N,o,aT,aU,aV,aW,aX,aY,ae,f,g,aZ int32
var a0,af,a1,ag,a2,ah,a3 int32
var a4,a5,h,a6,a7,a8,O int64
k=0
ai=m.G0
b=ai-112
m.G0=b
*_i64(a,uint32(b)+104)= -1
*_i64(a,uint32(b)+96)=0
p= *_i32(a,uint32(l0)+28)
if uint32(p-6)<=4294967291{goto l
}
q=9
ak=int32(*_u8(a,uint32(l0)+56))
if ak!=7{goto m
}
r=l0- -64
u= *_i32(a,uint32(l0)+48)
P=int32(*_u8(a,uint32(l0)+72))
if P!=6{goto n
}
an= *_i32(a,uint32(r))
S=an
o:l=S
i=0
p:if p==2{j=k
goto c
}
v=l0+80
ao=int32(*_u8(a,uint32(l0)+88))
if ao==4{goto q
}
T=3
ap=Fn11526(m,v,b+104,T)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if ap==0{y=v
z=q
A=T
goto f
}
r:if uint32(p)<4{j=k
goto c
}
w=l0+96
if p!=5{j=w
goto c
}
x=l0+112
ar=int32(*_u8(a,uint32(l0)+120))
if ar==4{goto s
}
U=5
as=Fn11526(m,x,b+96,U)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as!=0{j=w
goto c
}
y=x
z=q
A=U
f:B=y
C=z
D=A
E=0
g:Fn11503(m,C,D,0,E,B)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
b:m.G0=b+112
return
t:base.Wasm_trap_unreachable()
for{}
c:if i!=0{goto u
}
aw=int32(*_u8(a,uint32(l)+4))
if aw&64!=0{goto h
}
F=l
v:ax= *_i32(a,uint32(F))
*_i32(a,uint32(F))=ax+1
h:V= *_i32(a,uint32(u)+20)
if V!=0{goto w
}
t=i
N=l
O=0
x:if j==0{goto i
}
o= *_i32(a,uint32(j))
aT= *_i32(a,uint32(o)+24)
if aT!=0{goto y
}
Fn13804(m,o+8)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
*_i32(a,uint32(o)+16)=4
*_i64(a,uint32(o)+8)=O
i:if t!=0{goto z
}
*_i32(a,uint32(l1))=N
aY= *_i32(a,uint32(N)+4)
if aY&64!=0{goto A
}
ae=262
B: *_i32(a,uint32(l1)+8)=ae
goto b
l:Fn11502(m,2,5)
a=m.M
aj=m.ExcPending
if aj==0{y=k
z=1
A=k
goto f
}
a:return
m:B=l0+48
C=q
D=1
E=6
goto g
n:if P==7{goto C
}
Q=2
R=Fn11520(m,r,Q)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if R!=0{S=R
goto o
}
B=r
C=q
D=Q
E=26
goto g
C:al= *_i32(a,uint32(r))
l=k
i=al
goto p
q:a4= *_i64(a,uint32(v))
*_i64(a,uint32(b)+104)=a4
goto r
s:a5= *_i64(a,uint32(x))
*_i64(a,uint32(b)+96)=a5
j=w
goto c
u:av=int32(*_u8(a,uint32(i)+4))
if av&64==0{F=i
goto v
}
goto h
d:if f!=0{goto D
}
ag= *_i32(a,uint32(g)+4)
if ag&64!=0{goto b
}
a2= *_i32(a,uint32(g))
ah=a2-1
*_i32(a,uint32(g))=ah
if ah!=0{goto b
}
if ag&128!=0{goto E
}
Fn11415(m,g)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
goto b
F: *_i32(a,uint32(l1)+8)=1
f=d
g=c
goto d
w:ay= *_i32(a,uint32(u)+16)
W=0
e=ay
d=i
c=l
X=W
G=W
Y=V
G:az=int32(*_u8(a,uint32(u)+8))
if az&4!=0{goto H
}
aA= *_i32(a,uint32(e)+24)
s=aA
Z=e+32
I:aB=int32(*_u8(a,uint32(e)+8))
if aB!=0{goto J
}
J=d
K=c
L=G
K:ad=Y-1
if ad!=0{e=Z
d=J
c=K
X=s
G=L
Y=ad
goto G
}
t=J
N=K
O=base.I64_extend_i32_u(L)
goto x
H:s=X
Z=e+16
goto I
J:if s==0{goto L
}
n=0
*_i32(a,uint32(b)+88)=n
h=0
*_i64(a,uint32(b)+80)=h
*_i64(a,uint32(b)+72)=h
*_i64(a,uint32(b)+24)=h
*_i64(a,uint32(b)+64)=h
*_i64(a,uint32(b)+56)=h
*_i64(a,uint32(b)+48)=h
*_i64(a,uint32(b)+40)=h
*_i64(a,uint32(b)+32)=h
*_i32(a,uint32(b)+24)=48
a6= *_i64(a,uint32(e))
aD= *_i32(a,uint32(e)+8)
*_i32(a,uint32(b)+40)=aD
*_i64(a,uint32(b)+32)=a6
aE=Fn11607(m,e,n,n,n,b+72,n)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if aE==0{goto M
}
a7= *_i64(a,uint32(b)+104)
a8= *_i64(a,uint32(b)+96)
aH=Fn712(m,b+8,s,0,b+24,b+72,c,d,a7,a8)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
Fn11603(m,b+72)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aK=int32(*_u8(a,uint32(b)+16))
switch aK-2{case 0,1,2,3:goto t
case 4:goto N
case 5:goto O
default:goto F
}
L:Fn11510(m,1,8527971,0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
f=d
g=c
goto d
M:Fn11510(m,1,8573254,0)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
f=d
g=c
goto d
j:aS= *(*int32)(unsafe.Add(a,_consts[0]))
if aS!=0{f=H
g=I
goto d
}
J=H
K=I
L=aH+G
goto K
N:ab= *_i32(a,uint32(c)+4)
if ab&64!=0{goto e
}
aP= *_i32(a,uint32(c))
ac=aP-1
*_i32(a,uint32(c))=ac
if ac!=0{goto e
}
if ab&128!=0{goto P
}
Fn11415(m,c)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
e:aR= *_i32(a,uint32(b)+8)
H=d
I=aR
goto j
O:aL=int32(*_u8(a,uint32(d)+4))
if aL&64!=0{goto k
}
aM= *_i32(a,uint32(d))
aa=aM-1
*_i32(a,uint32(d))=aa
if aa!=0{goto k
}
Fn13315(m,d)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
k:aO= *_i32(a,uint32(b)+8)
H=aO
I=c
goto j
P:Fn38023(m,c)
a=m.M
goto e
y:Fn11616(m,o,O)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto i
z: *_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=t
aW=int32(*_u8(a,uint32(t)+4))
if aW&64==0{goto b
}
aX=0
*_u8(a,uint32(l1)+9)=uint8(aX)
goto b
A:ae=6
goto B
D:aZ=int32(*_u8(a,uint32(f)+4))
if aZ&64!=0{goto b
}
a0= *_i32(a,uint32(f))
af=a0-1
*_i32(a,uint32(f))=af
if af!=0{goto b
}
Fn13315(m,f)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
goto b
E:Fn38023(m,g)
a=m.M
goto b
}
func Fn967(m*base.Module,l0 int32,l1 int32){b:=m.M
var q,D,g,E,F,G,H,k,I,J,l,f,e,c,d,K int32
var L,N,h,r,a,i,j,O,s,P,n,Q,t,u,v,o int32
var R,w,S,x,T,y,z,U,V,W,A,B,X,p,Y int32
var C int64
_,_=L,V
q=0
D=m.G0
g=D-32
m.G0=g
E= *(*int32)(unsafe.Add(b,uint32(l0)+28))
F=Fn11538(m,E,9844351,q)
b=m.M
G=m.ExcPending
if G!=0{goto c
}
if F== -1{goto e
}
H=int32(*(*uint8)(unsafe.Add(b,_consts[1])))
if H!=0{goto f
}
k= *(*int32)(unsafe.Add(b,_consts[2]))
I=Fn13257(m,k)
b=m.M
J=m.ExcPending
if J!=0{goto c
}
*(*int32)(unsafe.Add(b,_consts[1]))=775
*(*int32)(unsafe.Add(b,_consts[3]))=I
if k==0{goto f
}
l=q
g:f=int32(*(*uint16)(unsafe.Add(b,uint32(l<<1)+uint32(_consts[4]))))
C=base.I64_extend_i32_u(f)
e=0
if f<=511{goto h
}
if f<=770{goto i
}
switch f-771{case 0:goto j
case 1,2,4:goto d
case 3:goto k
case 5:goto l
default:}
switch f-2048{case 0:c=10388112
d=e
goto b
case 1:goto m
default:}
if f==1536{goto n
}
d:c=0
d=1
b:K= *(*int32)(unsafe.Add(b,_consts[5]))
L=Fn11547(m,g+16,K)
b=m.M
N=m.ExcPending
if N!=0{goto c
}
h= *(*int32)(unsafe.Add(b,uint32(g)+16))
*(*int32)(unsafe.Add(b,uint32(h)+40))=4
*(*int64)(unsafe.Add(b,uint32(h)+32))=C
switch f{case 0:goto o
case 1:goto p
case 2,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66,67,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,90,91,92,93,94,95,96,97,98,99,100,101,102,103,104,105,106,107,108,109,110,111,112,113,114,115,116,117,118,119,120,121,122,123,124,125,126,127,149,150,151,152,153,154,155,156,157,158,159,160,161,162,163,164,165,166,167,168,169,170,171,172,173,174,175,176,177,178,179,180,181,182,183,184,185,186,187,188,189,190,191,192,193,194,195,196,197,198,199,200,201,202,203,204,205,206,207,208,209,210,211,212,213,214,215,216,217,218,219,220,221,222,223,224,225,226,227,228,229,230,231,232,233,234,235,236,237,238,239,240,241,242,243,244,245,246,247,248,249,250,251,252,253,254,259,260,262,265,288,289,290,291,292,293,294,295,296,297,298,299,300,301,302,303,304,305,306,307,308,309,310,311,312,313,314,315,316,317,318,319,320,321,322,323,324,325,326,327,328,329,330,331,332,333,334,335,336,337,338,339,340,341,342,343,344,345,346,347,348,349,350,351,352,353,354,355,356,357,358,359,360,361,362,363,364,365,366,367,368,369,370,371,372,373,374,375,376,377,378,379,380,381,382,383,384,385,386,387,388,389,390,391,392,393,394,395,396,397,398,399,400,401,402,403,404,405,406,407,408,409,410,411,412,413,414,415,416,417,418,419,420,421,422,423,424,425,426,427,428,429,430,431,432,433,434,435,436,437,438,439,440,441,442,443,444,445,446,447,448,449,450,451,452,453,454,455,456,457,458,459,460,461,462,463,464,465,466,467,468,469,470,471,472,473,474,475,476,477,478,479,480,481,482,483,484,485,486,487,488,489,490,491,492,493,494,495,496,497,498,499,500,501,502,503,504,505,506,507,510,511,522,523,524,525,530,531,550,551,552,553,554,555,556,557,558,559,560,561,562,563,564,565,566,567,568,569,570,571,572,573,574,575,576,577,578,579,580,581,582,583,584,585,586,587,588,589,590,591,592,593,594,595,596,597,598,599,600,601,602,603,604,605,606,607,608,609,610,611,612,613,614,615,616,617,618,619,620,621,622,623,624,625,626,627,628,629,630,631,632,633,634,635,636,637,638,639,640,641,642,643,644,645,646,647,648,649,650,651,652,653,654,655,656,657,658,659,660,661,662,663,664,665,666,667,668,669,670,671,672,673,674,675,676,677,678,679,680,681,682,683,684,685,686,687,688,689,690,691,692,693,694,695,696,697,698,699,700,701,702,703,704,705,706,707,708,709,710,711,712,713,714,715,716,717,718,719,720,721,722,723,724,725,726,727,728,729,730,731,732,733,734,735,736,737,738,739,740,741,742,743,744,745,746,747,748,749,750,751,752,753,754,755,756,757,758,759,760,761,762,763,764,765,766,767,777,778,779,780,781,782,783,784,785,786,787,788,789,790,791,792,793,794,795,796,797,798,799,800,801,802,803,804,805,806,807,808,809,810,811,812,813,814,815,816,817,818,819,820,821,822,823,824,825,826,827,828,829,830,831,832,833,834,835,836,837,838,839,840,841,842,843,844,845,846,847,848,849,850,851,852,853,854,855,856,857,858,859,860,861,862,863,864,865,866,867,868,869,870,871,872,873,874,875,876,877,878,879,880,881,882,883,884,885,886,887,888,889,890,891,892,893,894,895,896,897,898,899,900,901,902,903,904,905,906,907,908,909,910,911,912,913,914,915,916,917,918,919,920,921,922,923,924,925,926,927,928,929,930,931,932,933,934,935,936,937,938,939,940,941,942,943,944,945,946,947,948,949,950,951,952,953,954,955,956,957,958,959,960,961,962,963,964,965,966,967,968,969,970,971,972,973,974,975,976,977,978,979,980,981,982,983,984,985,986,987,988,989,990,991,992,993,994,995,996,997,998,999,1000,1001,1002,1003,1004,1005,1006,1007,1008,1009,1010,1011,1012,1013,1014,1015,1016,1017,1018,1019,1020,1021,1022,1023:goto q
case 3:goto r
case 68:goto s
case 69:goto t
case 70:goto u
case 71:goto v
case 72:goto w
case 73:goto x
case 128:r=9183039
goto y
case 129:goto z
case 130:goto A
case 131:goto B
case 132:goto C
case 133:goto D
case 134:goto E
case 135:goto F
case 136:goto G
case 137:goto H
case 138:goto I
case 139:goto J
case 140:goto K
case 141:goto L
case 142:goto M
case 143:goto N
case 144:goto O
case 145:goto P
case 146:goto Q
case 147:goto R
case 148:goto S
case 255:goto T
case 256:goto U
case 257:goto V
case 258:goto W
case 261:goto X
case 263:goto Y
case 264:goto Z
case 266:goto aa
case 267:goto ab
case 268:goto ac
case 269:goto ad
case 270:goto ae
case 271:goto af
case 272:goto ag
case 273:goto ah
case 274:goto ai
case 275:goto aj
case 276:goto ak
case 277:goto al
case 278:goto am
case 279:goto an
case 280:goto ao
case 281:goto ap
case 282:goto aq
case 283:goto ar
case 284:goto as
case 285:goto at
case 286:goto au
case 287:goto av
case 508:goto aw
case 509:goto ax
case 512:goto ay
case 513:goto az
case 514:goto aA
case 515:goto aB
case 516:goto aC
case 517:goto aD
case 518:goto aE
case 519:goto aF
case 520:goto aG
case 521:goto aH
case 526:goto aI
case 527:goto aJ
case 528:goto aK
case 529:goto aL
case 532:goto aM
case 533:goto aN
case 534:goto aO
case 535:goto aP
case 536:goto aQ
case 537:goto aR
case 538:goto aS
case 539:goto aT
case 540:goto aU
case 541:goto aV
case 542:goto aW
case 543:goto aX
case 544:goto aY
case 545:goto aZ
case 546:goto a0
case 547:goto a1
case 548:goto a2
case 549:goto a3
case 768:goto a4
case 769:goto a5
case 770:goto a6
case 771:goto a7
case 772:goto a8
case 773:goto a9
case 774:goto ba
case 775:goto bb
case 776:goto bc
case 1024:goto bd
case 1025:goto be
case 1026:goto bf
case 1027:goto bg
default:}
switch f-2048{case 0:goto bh
case 1:goto bi
case 2:goto bj
default:}
if f==1536{goto bk
}
q:r=0
y:a=r
a:i=Fn37997(m,a)
b=m.M
j=Fn11462(m,(i+28)&-8)
b=m.M
O=m.ExcPending
if O!=0{goto c
}
*(*int32)(unsafe.Add(b,uint32(j)+16))=i
*(*int64)(unsafe.Add(b,uint32(j)+8))=0
*(*int64)(unsafe.Add(b,uint32(j)))=94489280513
s=j+20
if i!=0{goto bl
}
bm:P=0
*(*uint8)(unsafe.Add(b,uint32(i+s)))=uint8(P)
*(*int32)(unsafe.Add(b,uint32(h)+56))=262
*(*int32)(unsafe.Add(b,uint32(h)+48))=j
n=Fn13254(m)
b=m.M
Q=m.ExcPending
if Q!=0{goto c
}
*(*int32)(unsafe.Add(b,uint32(g)+8))=775
*(*int32)(unsafe.Add(b,uint32(g)))=n
if d==0{goto bn
}
*(*int32)(unsafe.Add(b,uint32(h)+72))=775
*(*int32)(unsafe.Add(b,uint32(h)+64))=n
z=2
bo: *(*int32)(unsafe.Add(b,uint32(h)+88))=z
U= *(*int32)(unsafe.Add(b,_consts[3]))
V=Fn13303(m,U,C,g+16)
b=m.M
W=m.ExcPending
if W!=0{goto c
}
A=l+1
if A!=k{l=A
goto g
}
f:B= *(*int32)(unsafe.Add(b,_consts[1]))
*(*int32)(unsafe.Add(b,uint32(l1)+8))=B
X= *(*int32)(unsafe.Add(b,_consts[6]))
*(*int32)(unsafe.Add(b,uint32(l1)+4))=X
p= *(*int32)(unsafe.Add(b,_consts[3]))
*(*int32)(unsafe.Add(b,uint32(l1)))=p
if B&65280==0{goto e
}
Y= *(*int32)(unsafe.Add(b,uint32(p)))
*(*int32)(unsafe.Add(b,uint32(p)))=Y+1
e:m.G0=g+32
return
c:return
bp:c=10388336
d=e
goto b
j:c=10388328
d=e
goto b
bq:c=10388320
d=e
goto b
br:c=10388312
d=e
goto b
l:c=10388304
d=e
goto b
bs:c=10388296
d=e
goto b
k:c=10388288
d=e
goto b
bt:c=10388280
d=e
goto b
bu:c=10388272
d=e
goto b
bv:c=10388264
d=e
goto b
bw:c=10388256
d=e
goto b
bx:c=10388248
d=e
goto b
by:c=10388240
d=e
goto b
m:c=10388232
d=e
goto b
bz:c=10388224
d=e
goto b
bA:c=10388216
d=e
goto b
bB:c=10388208
d=e
goto b
bC:c=10388200
d=e
goto b
bD:c=10388192
d=e
goto b
bE:c=10388184
d=e
goto b
bF:c=10388176
d=e
goto b
bG:c=10388168
d=e
goto b
bH:c=10388160
d=e
goto b
bI:c=10388152
d=e
goto b
bJ:c=10388144
d=e
goto b
bK:c=10388136
d=e
goto b
n:c=10388128
d=e
goto b
bL:c=10388120
d=e
goto b
h:switch f{case 0:goto bF
case 1:goto bK
case 2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66,67:goto d
case 68:goto bx
case 69:goto bw
case 70:goto by
case 71:goto bL
case 72:goto bv
case 73:goto bu
default:}
switch f-129{case 0:goto bA
case 1,2,3,4,5,6,7,8,10,12,13:goto d
case 9:goto bt
case 11:goto bs
case 14:goto bE
default:}
switch f-256{case 0:goto bp
default:goto d
case 5:goto bJ
case 12:goto bB
case 13:goto bI
}
i:switch f-512{case 0:goto bq
default:goto d
case 8:goto bG
case 9:goto bH
case 14:goto bz
case 31:goto bC
case 32:goto br
case 33:goto bD
}
bk:a=9255561
goto a
bf:a=9294266
goto a
be:a=9277224
goto a
bd:a=9228810
goto a
a9:a=9277095
goto a
a8:a=9167278
goto a
a7:a=9264808
goto a
a6:a=9262476
goto a
a5:a=9262400
goto a
a4:a=9262358
goto a
a3:a=9277696
goto a
a2:a=9253598
goto a
a1:a=9276642
goto a
a0:a=9290908
goto a
aZ:a=9293043
goto a
aY:a=9222586
goto a
aX:a=9254695
goto a
aW:a=9308671
goto a
aV:a=9308134
goto a
aU:a=9308219
goto a
aT:a=9193666
goto a
bb:a=9254642
goto a
ba:a=9236923
goto a
bg:a=9254661
goto a
aS:a=9295852
goto a
aR:a=9294284
goto a
aQ:a=9276537
goto a
aP:a=9254679
goto a
aO:a=9301993
goto a
aN:a=9301979
goto a
aM:a=9321877
goto a
aL:a=9312517
goto a
aK:a=9284909
goto a
aJ:a=9177478
goto a
aI:a=9254623
goto a
aH:a=9237744
goto a
aG:a=9237789
goto a
aF:a=9286216
goto a
aE:a=9249956
goto a
aD:a=9182540
goto a
aC:a=9262289
goto a
aB:a=9237982
goto a
aA:a=9237929
goto a
az:a=9237916
goto a
ay:a=9254140
goto a
bc:a=9236857
goto a
av:a=9172501
goto a
aj:a=9300355
goto a
au:a=9289935
goto a
at:a=9269342
goto a
as:a=9240799
goto a
ar:a=9177127
goto a
aq:a=9241570
goto a
ap:a=9232382
goto a
ao:a=9286083
goto a
an:a=9263340
goto a
am:a=9243301
goto a
al:a=9194508
goto a
ak:a=9265990
goto a
ai:a=9253826
goto a
ah:a=9323074
goto a
ag:a=9321523
goto a
af:a=9323105
goto a
ae:a=9321574
goto a
ad:a=9237727
goto a
ac:a=9263789
goto a
ab:a=9187905
goto a
ax:a=9191881
goto a
aw:a=9298189
goto a
aa:a=9322934
goto a
Z:a=9194441
goto a
Y:a=9166831
goto a
X:a=9184177
goto a
W:a=9269002
goto a
V:a=9182526
goto a
U:a=9235195
goto a
r:a=9185020
goto a
p:a=9296010
goto a
o:a=9182629
goto a
x:a=9267141
goto a
v:a=9208313
goto a
w:a=9321493
goto a
u:a=9311007
goto a
t:a=9294574
goto a
s:a=9263543
goto a
bj:a=9296595
goto a
bi:a=9235292
goto a
bh:a=9299651
goto a
S:a=9182958
goto a
R:a=9237032
goto a
Q:a=9183056
goto a
P:a=9245712
goto a
O:a=9248567
goto a
N:a=9293031
goto a
M:a=9211761
goto a
L:a=9183079
goto a
K:a=9263481
goto a
J:a=9263462
goto a
I:a=9263506
goto a
H:a=9219906
goto a
G:a=9182981
goto a
F:a=9183020
goto a
E:a=9183000
goto a
D:a=9285487
goto a
C:a=9182797
goto a
B:a=9182872
goto a
A:a=9182841
goto a
z:a=9172968
goto a
T:a=9182764
goto a
bl:base.MemoryCopy(m,s,a,i)
goto bm
bn:t= *(*int32)(unsafe.Add(b,uint32(c)+4))
u= *(*int32)(unsafe.Add(b,uint32(t)))
if u!=0{goto bM
}
x=n
bN: *(*int32)(unsafe.Add(b,uint32(h)+72))=775
*(*int32)(unsafe.Add(b,uint32(h)+64))=x
T=int32(*(*uint8)(unsafe.Add(b,uint32(c)+2)))
if T!=0{goto bO
}
y=2
bP:z=y
goto bo
bM:v=u
o=t+4
bQ:Fn11571(m,g,v)
b=m.M
R=m.ExcPending
if R!=0{goto c
}
w= *(*int32)(unsafe.Add(b,uint32(o)))
if w!=0{v=w
o=o+4
goto bQ
}
S= *(*int32)(unsafe.Add(b,uint32(g)))
x=S
goto bN
bO:y=3
goto bP
}
func Fn1888(m*base.Module,l0 int32,l1 int32){a:=m.M
var ab,b,ac,ad,ae,C,h,af,e,ag,ah,v,ai,aj,ak,f int32
var al,am,w,an,ao,D,ap,aq,E,ar,F,as,at,G,H,au int32
var I,d,x,y,J,t,K,n,L,o,av,z,p,i,aw,ax int32
var ay,az,N,O,q,aA,aB,aC,P,aD,Q,R,S,u,aE,aF int32
var aG,aH,T,U,r,aI,aJ,aK,aL,V,aM,j,aN,aO,aP,W int32
var aQ,aR,A,B,aS,c,g,aT,aU,aV,s,aW,aX,k,aY,X int32
var Y,Z,aa,aZ,a0,a1,l int32
_,_,_,_,_,_=ap,av,ax,aB,aF,aJ
ab=m.G0
b=ab-32
m.G0=b
ac= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+24
*_i32(a,uint32(b))=b+28
ad=Fn11538(m,ac,8696614,b)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad== -1{goto b
}
C= *_i32(a,uint32(b)+28)
h= *_i32(a,uint32(b)+24)
af=Fn37982(m,C,39,h)
a=m.M
if af==0{goto e
}
ak=Fn37982(m,C,34,h)
a=m.M
if ak==0{goto f
}
*_i64(a,uint32(b)+16)=0
D=7
ap=Fn13743(m,b+16,D,0)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
E= *_i32(a,uint32(b)+16)
ar= *_i32(a,uint32(E)+16)
F=E+ar
as= *(*int32)(unsafe.Add(a,_consts[7]))
*_i32(a,uint32(F)+23)=as
at= *(*int32)(unsafe.Add(a,_consts[8]))
*_i32(a,uint32(F)+20)=at
G= *_i32(a,uint32(b)+16)
*_i32(a,uint32(G)+16)=7
H= *_i32(a,uint32(b)+28)
au= *_i32(a,uint32(b)+24)
I=H+au
d=H
x=D
y=G
g:if uint32(I)<=uint32(d){goto h
}
J=39
t=I-d
K=Fn37982(m,d,J,t)
a=m.M
if K!=0{goto i
}
n=t
j:L=Fn37982(m,d,34,t)
a=m.M
if L!=0{goto k
}
o=t
l:av=base.B2i32(uint32(o)<uint32(n))
if uint32(o)<uint32(n){goto m
}
z=34
n:if uint32(o)<uint32(n){goto o
}
p=o
p:i=x+1
aw= *_i32(a,uint32(b)+20)
if uint32(aw)<=uint32(i){goto q
}
N=y
r: *_u8(a,uint32(i+N+19))=uint8(z)
O= *_i32(a,uint32(b)+16)
*_i32(a,uint32(O)+16)=i
q=i+p
aA= *_i32(a,uint32(b)+20)
if uint32(aA)<=uint32(q){goto s
}
Q=i
R=O
t:if p!=0{goto u
}
v:S= *_i32(a,uint32(b)+16)
*_i32(a,uint32(S)+16)=q
u=q+1
aE= *_i32(a,uint32(b)+20)
if uint32(aE)<=uint32(u){goto w
}
T=S
x: *_u8(a,uint32(u+T+19))=uint8(z)
U= *_i32(a,uint32(b)+16)
*_i32(a,uint32(U)+16)=u
r=q+2
aI= *_i32(a,uint32(b)+20)
if uint32(aI)<=uint32(r){goto y
}
V=U
z:aM=44
*_u8(a,uint32(r+V+19))=uint8(aM)
j= *_i32(a,uint32(b)+16)
*_i32(a,uint32(j)+16)=r
aN= *(*int32)(unsafe.Add(a,_consts[9]))
if aN==0{d=d+p
x=r
y=j
goto g
}
aO=int32(*_u8(a,uint32(j)+4))
if aO&64!=0{goto b
}
aP= *_i32(a,uint32(j))
W=aP-1
*_i32(a,uint32(j))=W
if W!=0{goto b
}
Fn11415(m,j)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
b:m.G0=b+32
return
a:return
e:e=Fn11476(m,1,h,24)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if e==0{goto b
}
ah=39
*_u8(a,uint32(e)+20)=uint8(ah)
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
*_i32(a,uint32(e)+16)=h+2
v= *_i32(a,uint32(b)+24)
if v!=0{goto A
}
B: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=e
aj=39
*_u16(a,uint32(v+e+21))=uint16(aj)
goto b
A:ai= *_i32(a,uint32(b)+28)
base.MemoryCopy(m,e+21,ai,v)
goto B
f:f=Fn11476(m,1,h,24)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if f==0{goto b
}
am=34
*_u8(a,uint32(f)+20)=uint8(am)
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
*_i32(a,uint32(f)+16)=h+2
w= *_i32(a,uint32(b)+24)
if w!=0{goto C
}
D: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=f
ao=34
*_u16(a,uint32(w+f+21))=uint16(ao)
goto b
C:an= *_i32(a,uint32(b)+28)
base.MemoryCopy(m,f+21,an,w)
goto D
h:aR=41
*_u8(a,uint32(x+y+19))=uint8(aR)
A= *_i32(a,uint32(b)+16)
if A!=0{goto E
}
a1= *(*int32)(unsafe.Add(a,_consts[10]))
l=a1
c: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=l
goto b
i:n=K-d
goto j
k:o=L-d
goto l
m:z=J
goto n
o:p=n
goto p
q:ax=Fn13743(m,b+16,i,0)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az= *_i32(a,uint32(b)+16)
N=az
goto r
s:aB=Fn13743(m,b+16,q,0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
P= *_i32(a,uint32(b)+16)
aD= *_i32(a,uint32(P)+16)
Q=aD
R=P
goto t
u:base.MemoryCopy(m,Q+R+20,d,p)
goto v
w:aF=Fn13743(m,b+16,u,0)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH= *_i32(a,uint32(b)+16)
T=aH
goto x
y:aJ=Fn13743(m,b+16,r,0)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
aL= *_i32(a,uint32(b)+16)
V=aL
goto z
E:B=0
aS= *_i32(a,uint32(A)+16)
*_u8(a,uint32(A+aS)+20)=uint8(B)
c= *_i32(a,uint32(b)+16)
if c==B{l=B
goto c
}
g= *_i32(a,uint32(c)+16)
aT= *_i32(a,uint32(b)+20)
if uint32(aT)<=uint32(g){goto F
}
aU=int32(*_u8(a,uint32(c)+4))
if aU&64!=0{goto d
}
aV= *_i32(a,uint32(c))
if aV!=1{goto d
}
s=Fn11467(m,c,1,g,24)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
*_i64(a,uint32(s)+8)=0
*_i32(a,uint32(s)+16)=g
aX= *_i32(a,uint32(s)+4)
*_i32(a,uint32(s)+4)=aX& -513
l=s
goto c
F:l=c
goto c
d:k=Fn11462(m,(g+28)&-8)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
*_i32(a,uint32(k)+16)=g
*_i64(a,uint32(k))=94489280513
*_i64(a,uint32(k)+8)=0
X= *_i32(a,uint32(c)+16)
if uint32(g)<uint32(X){goto G
}
Y=X
H:Z=Y+1
if Z!=0{goto I
}
J:aZ=int32(*_u8(a,uint32(c)+4))
if aZ&64!=0{l=k
goto c
}
a0= *_i32(a,uint32(c))
*_i32(a,uint32(c))=a0-1
l=k
goto c
G:Y=g
goto H
I:aa=20
base.MemoryCopy(m,k+aa,c+aa,Z)
goto J
}
func Fn2216(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var A,h,ab,e,n,g,f,i,ac,ad,ae,B,o,C,af,ag int32
var p,D,d,ah,ai,aj,E,q,ak,al,am,an,F,G,r,ao int32
var ap,s,aq,H,ar,j,I,J,b,t,K,L,as,at,c,N int32
var O,au,P,av,u,Q,aw,v,R,S,k,w,ax,ay,T,U int32
var az,V,aA,x,W,aB,y,X,Y,l,z,aC,aD,Z,aE,aF int32
var aG,aH,aI int32
var aa int64
var aJ float32
var aK float64
A=l3
h=l4
ab=m.G0
e=ab-32
m.G0=e
n=l0+l1*12
g=n+180
f= *_i32(a,uint32(l0)+92)
i= *_i32(a,uint32(n)+180)
ac= *_i32(a,uint32(n)+184)
if i!=ac{goto g
}
ae= *_i32(a,uint32(g)+8)
B=1
if i!=0{goto h
}
o=B
i:C=Fn11467(m,ae,o,24,0)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
*_i32(a,uint32(g)+4)=o
*_i32(a,uint32(g)+8)=C
ag= *_i32(a,uint32(g))
p=ag
D=C
j: *_i32(a,uint32(g))=p+1
d=D+p*24
aa=0
*_i64(a,uint32(d)+16)=aa
*_i64(a,uint32(d)+8)=aa
*_i32(a,uint32(d)+4)=l5
*_u16(a,uint32(d)+2)=uint16(h)
*_u16(a,uint32(d))=uint16(A)
ah=Fn11471(m,l2)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
*_i32(a,uint32(d)+12)=ah
switch h-1{case 0,5:goto k
case 1:goto l
case 2,3,4,7,8,9,10,11:goto m
case 6:goto n
default:}
am=7
*_u16(a,uint32(d))=uint16(am)
k:if l5==0{goto c
}
n:if uint32(l7)<uint32(l5){goto o
}
if l6==0{goto d
}
if A==37500{goto p
}
r=l5
q:ao=Fn11472(m,l6,r)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
*_i32(a,uint32(d)+4)=r
*_i32(a,uint32(d)+16)=ao
c:aI= *_i32(a,uint32(l0)+176)
*_i32(a,uint32(l0)+176)=int32(int64(aI)|int64(int32(1)<<(uint(l1)%32)))
r:m.G0=e+32
return
g:ad= *_i32(a,uint32(g)+8)
p=i
D=ad
goto j
h:o=i<<(uint(B)%32)
goto i
b:return
e: *_i32(a,uint32(d)+4)=0
aG=Fn11471(m,9844351)
a=m.M
aH=m.ExcPending
if aH!=0{goto b
}
*_i32(a,uint32(d)+16)=aG
goto c
d: *_i32(a,uint32(d)+4)=0
aE=Fn11471(m,9844351)
a=m.M
aF=m.ExcPending
if aF!=0{goto b
}
*_i32(a,uint32(d)+16)=aE
goto c
m:if l5==0{goto c
}
s=d+16
aq=base.B2i32(l5==1)
if l5==1{goto f
}
H=Fn11476(m,l5,8,0)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
*_i32(a,uint32(s))=H
if H!=0{goto f
}
*_i32(a,uint32(d)+4)=0
goto r
l:if uint32(l7)<uint32(l5){goto s
}
if l6==0{goto e
}
E=Fn37982(m,l6,0,l5)
a=m.M
if E!=0{goto t
}
q=l5
u:ak=Fn11472(m,l6,q)
a=m.M
al=m.ExcPending
if al!=0{goto b
}
*_i32(a,uint32(d)+4)=q
*_i32(a,uint32(d)+16)=ak
goto c
s: *_i32(a,uint32(e)+20)=l7
*_i32(a,uint32(e)+16)=l5
Fn2213(m,8880767,l0,2,8440808,e+16)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
goto e
t:q=E-l6
goto u
o: *_i32(a,uint32(e)+4)=l7
*_i32(a,uint32(e))=l5
Fn2213(m,8880767,l0,2,8440808,e)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
goto d
p:F=Fn37982(m,l6,0,l5)
a=m.M
if F!=0{goto v
}
G=l5
w:r=G
goto q
v:G=F-l6
goto w
f:j= *_i32(a,uint32(h<<2)+uint32(_consts[11]))
I=s
J=l5
b=l6
t=0
K=j+l7
x:L=K-j
if L<j{goto y
}
if aq==0{goto z
}
c=I
A:switch h-3{case 0:goto B
case 1:goto C
case 2:goto D
default:case 5:goto E
case 6:goto F
case 7:goto G
case 8:goto H
case 9:goto I
}
a:Z=J-1
if Z!=0{I=c
J=Z
b=b+j
t=t+8
K=L
goto x
}
goto c
y:Fn2213(m,8880767,l0,2,8469321,0)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
goto c
z:at= *_i32(a,uint32(s))
c=at+t
goto A
I:aK= *_f64(a,uint32(b))
*_f64(a,uint32(c))=aK
goto a
H:aJ= *_f32(a,uint32(b))
*_f32(a,uint32(c))=aJ
goto a
G:if f!=0{goto J
}
aC= *_i32(a,uint32(b))
*_i32(a,uint32(c))=aC
aD= *_i32(a,uint32(b+4))
*_i32(a,uint32(c)+4)=aD
goto a
F:if f!=0{goto K
}
aB= *_i32(a,uint32(b))
*_i32(a,uint32(c))=aB
goto a
E:T=b+1
if f!=0{goto L
}
U=T
M:az=int32(*_u8(a,uint32(U)))
if f!=0{goto N
}
V=b
O:aA=int32(*_u8(a,uint32(V)))
*_i32(a,uint32(c))=base.I32_extend16_s(az<<8|aA)
goto a
D:if f!=0{goto P
}
ax= *_i32(a,uint32(b))
*_i32(a,uint32(c))=ax
ay= *_i32(a,uint32(b+4))
*_i32(a,uint32(c)+4)=ay
goto a
C:if f!=0{goto Q
}
aw= *_i32(a,uint32(b))
*_i32(a,uint32(c))=aw
goto a
B:N=b+1
if f!=0{goto R
}
O=N
S:au=int32(*_u8(a,uint32(O)))
if f!=0{goto T
}
P=b
U:av=int32(*_u8(a,uint32(P)))
*_i32(a,uint32(c))=au<<8|av
goto a
R:O=b
goto S
T:P=N
goto U
Q:u= *_i32(a,uint32(b))
Q=8
*_i32(a,uint32(c))=int32(uint32((u^base.I32_rotr(u,int32(16)))&-16711936)>>(uint(Q)%32))^base.I32_rotr(u,Q)
goto a
P:v= *_i32(a,uint32(b))
R=16
S= -16711936
k=8
*_i32(a,uint32(c))=int32(uint32((v^base.I32_rotr(v,R))&S)>>(uint(k)%32))^base.I32_rotr(v,k)
w= *_i32(a,uint32(b+4))
*_i32(a,uint32(c)+4)=int32(uint32((w^base.I32_rotr(w,R))&S)>>(uint(k)%32))^base.I32_rotr(w,k)
goto a
L:U=b
goto M
N:V=T
goto O
K:x= *_i32(a,uint32(b))
W=8
*_i32(a,uint32(c))=int32(uint32((x^base.I32_rotr(x,int32(16)))&-16711936)>>(uint(W)%32))^base.I32_rotr(x,W)
goto a
J:y= *_i32(a,uint32(b))
X=16
Y= -16711936
l=8
*_i32(a,uint32(c))=int32(uint32((y^base.I32_rotr(y,X))&Y)>>(uint(l)%32))^base.I32_rotr(y,l)
z= *_i32(a,uint32(b+4))
*_i32(a,uint32(c)+4)=int32(uint32((z^base.I32_rotr(z,X))&Y)>>(uint(l)%32))^base.I32_rotr(z,l)
goto a
}
func Fn2246(m*base.Module,l0 int32)int32{a:=m.M
var P,b,v,i,q,w,Q,f,x,R,S,y,T,U,z,V int32
var r,W,j,A,X,B,c,h,k,Y,C,l,s,Z,t,n int32
var D,aa,u,E,F,G,o,H,I,ab,J,ac,ad,ae,af,ag int32
var e,K,p,ah,ai,aj,ak,d,L,al,am,an,ao,ap,aq,ar int32
var as,at,g,au,N,O,av,aw,ax,ay int32
_,_,_,_=ad,ai,aq,aw
P=m.G0
b=P-80
m.G0=b
v=20
i=int32(*_u8(a,uint32(l0)+6))
switch i-1{case 0,1,3,5,6,7,8,9,10,11,13,14,15,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,41,42,43,48,49,50,51,52,53,54,55,56,57,58,59:goto k
case 2:goto l
case 4,12,60:goto m
case 16:goto n
case 17,18:goto o
case 19:goto p
case 40,44,45,46:e=v
goto b
case 47:goto q
default:}
*_i32(a,uint32(b))=i
ac= *(*int32)(unsafe.Add(a,_consts[13]))
ad=Fn37939(m,ac,9771705,b)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
Fn13872(m,1,8649177,0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
r: *_i32(a,uint32(b)+48)=i
av= *(*int32)(unsafe.Add(a,_consts[13]))
aw=Fn37939(m,av,9771603,b+48)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
Fn13872(m,1,8649177,0)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:L=int32(*_u8(a,uint32(l0)+11))
switch L{case 0:g=d
goto d
default:case 42:goto s
case 43:goto t
case 45:goto u
case 47:goto v
}
*_i32(a,uint32(b)+16)=L
ap= *(*int32)(unsafe.Add(a,_consts[13]))
aq=Fn37939(m,ap,9724228,b+16)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
Fn13872(m,1,8649177,0)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:K=0
p=int32(*_u8(a,uint32(l0)+4))
switch p-33{case 0:d=K
goto c
case 1,2,3,4,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26:goto w
case 5:goto f
case 27,29:goto x
case 28:goto y
default:}
if p==94{goto f
}
if p==120{d=K
goto c
}
w: *_i32(a,uint32(b)+64)=p
ah= *(*int32)(unsafe.Add(a,_consts[13]))
ai=Fn37939(m,ah,9773639,b- -64)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
Fn13872(m,1,8649177,0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
m:ag=int32(*_u8(a,uint32(l0)+5))
e=ag*10+20
goto b
q:e=30
goto b
n:c=l0+32
h=0
e:k=int32(*_u8(a,uint32(c)))
switch k-36{case 0,6,7,10,27,58:E=c
F=h
goto z
case 1,2,3,4,5,8,9,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,57,59,60,61,62,63,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86:u=c
goto g
case 55:goto A
case 56:goto B
case 87:goto C
default:}
if k==0{goto D
}
u=c
g:E=u
F=h+1
z:c=E+1
h=F
goto e
p:j=int32(*_u8(a,uint32(l0)+5))
if j==0{e=v
goto b
}
if uint32(j)<=5{goto E
}
B=j
F:e=B&255+20
goto b
o:W=int32(*_u8(a,uint32(l0)+5))
e=W*5+20
goto b
k:z=(i-1)&255
if uint32(z)<=59{goto G
}
r= -1
H:if r== -1{goto r
}
e=r*10+20
goto b
l:q=0
w=int32(*_u8(a,uint32(l0)+11))
if w==q{d=q
goto c
}
*_i32(a,uint32(b)+32)=w
Q=m.G0
f=Q-16
m.G0=f
x=b+32
*_i32(a,uint32(f)+8)=x
*_i32(a,uint32(f)+12)=0
R=Fn37963(m,f+12,9096906,x)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R<0{goto h
}
y= *_i32(a,uint32(f)+12)
if y==0{goto h
}
*_i32(a,uint32(f))=y
Fn10898(m,0,2,8635152,f)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(f)+12)
Fn38023(m,U)
a=m.M
h:m.G0=f+16
d=q
goto c
a:return 0
G:V= *_i32(a,uint32(z<<2)+uint32(_consts[12]))
r=V
goto H
E:A=10
X=base.I32_rem_u_s(A,j)
B=A-X
goto F
D:G=1
if uint32(h)<=uint32(G){goto I
}
o=h
J:if uint32(o)<=5{goto K
}
J=o
L:e=J+20
goto b
C:t=c
n=k
M:if n==0{goto i
}
if n==125{goto i
}
D=t+1
aa=int32(*_u8(a,uint32(D)))
t=D
n=aa
goto M
A:l=c+1
s=k
N:if s==0{goto j
}
if s==93{goto j
}
Z=int32(*_u8(a,uint32(l)))
l=l+1
s=Z
goto N
B:Y=int32(*_u8(a,uint32(c)+1))
if Y!=0{goto O
}
C=c
P:u=C
goto g
O:C=c+1
goto P
Q:c=l-1
goto e
j:goto Q
R:c=t-base.B2i32(n==0)+1
goto e
i:goto R
I:o=G
goto J
K:H=10
I=255
ab=base.I32_rem_u_s(H,o&I)
J=(H-ab)&I
goto L
y:d=e+10
goto c
f:d=e-10
goto c
x:d=e-20
goto c
d:au=int32(*_u8(a,uint32(l0)+160))
m.G0=b+80
N=1
if g<=N{goto S
}
O=g
T:return base.B2i32(au==0)+O
t:at=int32(*_u8(a,uint32(l0)+3))
g=d+at
goto d
v:an=int32(*_u8(a,uint32(l0)+3))
ao=base.I32_div_s(d,an)
g=ao
goto d
s:am=int32(*_u8(a,uint32(l0)+3))
g=d*am
goto d
u:al=int32(*_u8(a,uint32(l0)+3))
g=d-al
goto d
S:O=N
goto T
}
func Fn2269(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var Y,Z,aa,b,ab,x,d,ac,e,f,y,k,z,ad,ae,l int32
var n,A,o,B,p,q,g,r,s,C,D,t,E,af,ag,F int32
var G,H,ah,ai,h,u,I,J,v,K,L,N,aj,ak,O,w int32
var P,al,am,c,Q,an,ao,ap,i,aq,ar,R,S,T,as,at int32
var au,av,U,V,aw,ax,ay,az,aA,aB,aC,W,X,j int32
_,_,_,_,_=ad,af,ah,aj,al
Y=m.G0
Z=m.G4
if Y-Z<65536{goto h
}
aa=m.G0
b=aa-1088
m.G0=b
ab=int32(*_u8(a,uint32(l0)+44))
if ab&1!=0{j=0
goto c
}
x=48
d=b+x
ac=m.G0
e=ac-x
m.G0=e
f=l1
d:y=int32(*_u8(a,uint32(f)))
if y!=37{goto i
}
k=int32(*_u8(a,uint32(f)+1))
if k==37{goto j
}
if k==0{goto k
}
l=k
n=f+1
l:A=l&255
if 63<uint32(A){goto e
}
if int64(1)<<(uint(base.I64_extend_i32_u(l))%64)&396412596518913==0{goto e
}
o=n+1
B=int32(*_u8(a,uint32(o)))
if B!=0{l=B
n=o
goto l
}
p=o
m:q=0
g=p
r=p+1
n:s=int32(*_u8(a,uint32(g)))
C=(s-48)&255
if 9<uint32(C){goto o
}
D=1
t=q*10+C
if t<=1024{q=t
g=g+D
r=r+D
goto n
}
G=t
p:H= -1
if d==0{c=H
goto b
}
*_i32(a,uint32(e)+4)=G
*_i32(a,uint32(e))=8826803
ah=Fn11088(m,d,1024,9105612,e)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
c=H
b:m.G0=e+48
if c!=0{goto q
}
i=Fn13849(m,b+1084,l1,l2)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if 1025<=uint32(i){goto r
}
R= *_i32(a,uint32(l0)+20)
if uint32(R+i)<1048577{goto s
}
S=R
t:T= *_i32(a,uint32(b)+1084)
if T!=0{goto u
}
v:at= *_i32(a,uint32(l0)+16)
Fn11415(m,at)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
*_i64(a,uint32(l0)+16)=0
*_i32(a,uint32(b)+4)=S
*_i32(a,uint32(b))=i
Fn2270(m,l0,0,8439301,b)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
j= -1
c:m.G0=b+1088
return j
h:base.Wasm_trap_unreachable()
for{}
f:f=Q+1
goto d
w:c=0
goto b
i:if y==0{goto w
}
Q=f
goto f
j:f=f+2
goto d
k:z= -1
if d==0{c=z
goto b
}
ad=Fn11088(m,d,1024,8526395,0)
a=m.M
ae=m.ExcPending
if ae==0{c=z
goto b
}
a:return 0
x:if s!=46{O=g
w=s
goto g
}
h=r
u=0
y:I=int32(*_u8(a,uint32(h)))
J=(I-48)&255
if uint32(J)<=9{goto z
}
K=1024
if u<K{O=h
w=I
goto g
}
L=K
A:N= -1
if d==0{c=N
goto b
}
*_i32(a,uint32(e)+20)=L
*_i32(a,uint32(e)+16)=8745384
aj=Fn11088(m,d,1024,9105612,e+16)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
c=N
goto b
o:F=1024
if q<F{goto x
}
G=F
goto p
B:E= -1
if d==0{c=E
goto b
}
af=Fn11088(m,d,1024,8525487,0)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
c=E
goto b
C:if A==42{goto B
}
p=n
goto m
e:goto C
g:if uint32((w|32-97)&255)<26{Q=O
goto f
}
P= -1
if d==0{c=P
goto b
}
*_i32(a,uint32(e)+32)=base.I32_extend8_s(w)
al=Fn11088(m,d,1024,9136076,e+32)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
c=P
goto b
z:v=u*10+J
if v<=1024{h=h+1
u=v
goto y
}
L=v
goto A
q:an= *_i32(a,uint32(l0)+16)
Fn11415(m,an)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
*_i64(a,uint32(l0)+16)=0
*_i32(a,uint32(b)+32)=l1
*_i32(a,uint32(b)+36)=b+48
Fn2270(m,l0,0,9521967,b+32)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
j= -1
goto c
s:U= *_i32(a,uint32(b)+1084)
V= *_i32(a,uint32(l0)+16)
if V!=0{goto D
}
W=U
X=i
E: *_i32(a,uint32(l0)+20)=X
*_i32(a,uint32(l0)+16)=W
j=0
goto c
r:ar= *_i32(a,uint32(l0)+20)
S=ar
goto t
u:Fn11415(m,T)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto v
D: *_i32(a,uint32(b)+20)=U
*_i32(a,uint32(b)+16)=V
aw=Fn13850(m,b+1080,0,8606821,b+16)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay= *_i32(a,uint32(b)+1084)
Fn11415(m,ay)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA= *_i32(a,uint32(l0)+16)
Fn11415(m,aA)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC= *_i32(a,uint32(b)+1080)
W=aC
X=aw
goto E
}
func Fn2270(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var h,b,i,c,j,k,l,n,o,d,e,f,g,p,q,r int32
var s,t,u int32
_,_,_=k,n,s
h=m.G0
b=h-16
m.G0=b
*_i32(a,uint32(b)+12)=l3
i=int32(*_u8(a,uint32(l0)+44))
if i&1==0{goto c
}
d:m.G0=b+16
return
c:c= *_i32(a,uint32(l0)+16)
if c==0{goto b
}
j=int32(*_u8(a,uint32(c)))
if j==0{goto b
}
k=Fn2271(m,l0,9718121,0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
b:n=Fn2269(m,l0,l2,l3)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if 0<l1{goto e
}
f: *_i32(a,uint32(l0)+36)=l1
u= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(l0)+44)=u|1
goto d
a:return
e:d= *(*int32)(unsafe.Add(a,_consts[14]))
if d==0{goto g
}
f=d
h:if uint32(l1)<=76{goto i
}
g=0
j:p=int32(*_u16(a,uint32(g<<1)+uint32(_consts[15])))
q= *_i32(a,uint32(f)+20)
r=Fn37851(m,p+26781896,q)
a=m.M
*_i32(a,uint32(b))=r
s=Fn2271(m,l0,9522060,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto f
g:e=28255024
*(*int32)(unsafe.Add(a,_consts[14]))=e
f=e
goto h
i:g=l1
goto j
}
func Fn2271(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var c,a,d,e int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l2
d=Fn2269(m,l0,l1,l2)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
m.G0=a+16
return d
}
func Fn2307(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var az,c,w,K,aA,aB,aC,aD,L,aE,aF,f,aG,aH,aI,e int32
var x,aJ,aK,y,z,N,aL,O,P,Q,A,B,aM,C,R,n int32
var aN,aO,S,aP,aQ,T,U,aR,aS,aT,aU,aV,aW,aX,aY,aZ int32
var a0,V,a1,a2,a3,W,a4,i,X,g,Y,a5,Z,D,o,aa int32
var ab,ac,j,p,ad,k,E,ae,af,ag,ah,ai,aj,F,ak,al int32
var am,an,ao,G,ap,a6,aq,ar,as,at,l,q,r,au,av,a7 int32
var a8,H,aw,ax,a9,h,d,ba,ay,bb,bc,bd,be,b,s,t int32
var u,I,J int32
var v int64
_,_=aH,bc
az=m.G0
c=az-16
m.G0=c
w=1
K=int32(*_u8(a,uint32(l1)+6))
switch K-w{case 0:goto h
case 1,6,9,54,55,56,57,58,59:goto i
case 2,40,45,46,51:goto j
case 3,7,10,22:goto k
case 4,12,17,18,60:goto l
case 5,8,11,20:goto m
case 13,14,15,21:goto n
case 16:goto o
case 19:goto p
case 23,24,25:goto q
case 26,27,28:goto r
case 29,30,31:goto s
case 32,33,34:goto t
case 35,36,37:goto u
default:s=0
t=c
u=w
case 47:goto v
case 48,49,50:goto w
}
d: *_i32(a,uint32(l4))=s
I=u
J=t
f:m.G0=J+16
return I
a:if uint32(l2)<uint32(b){I= -1
J=c
goto f
}
s=b
t=c
u=w
goto d
w:be= *_i32(a,uint32(l0)+28)
b=be+16
goto a
v:i= *_i32(a,uint32(l0)+64)
if i==0{d= -1
goto b
}
X= *_i32(a,uint32(l0)+68)
if X!=0{goto x
}
g=l2
y:if g==0{d= -1
goto b
}
Y=1
a5=int32(*_u8(a,uint32(i)))
Z=31
if a5&Z==Z{goto z
}
j=Y
A:if uint32(g)<=uint32(j){d= -1
goto b
}
p=j+1
ad=int32(*_u8(a,uint32(j+i)))
k=ad&127
if uint32(g)<=uint32(p+k){h= -1
goto c
}
E=base.I32_extend8_s(ad)
if 0<=E{goto B
}
if k==0{goto C
}
ae=E&3
af=0
if 4<=uint32(k){goto D
}
am=af
an=p
E:ao=am
G=an+i
ap=af
F:a6=int32(*_u8(a,uint32(G)))
aq=a6|ao<<8
ar=1
as=ap+ar
if as&255!=ae{ao=aq
G=G+ar
ap=as
goto F
}
at=aq
G:l=at
q=j+(k-1)&255+2
H:r= -1
if l==r{h=r
goto c
}
if uint32(q^-1)<uint32(l){h=r
goto c
}
if uint32(g)<uint32(l+q){h=r
goto c
}
au=l
av=q
I:a7= *_i32(a,uint32(l1)+12)
a8= *_i32(a,uint32(l0)+28)
H=a7+(a8+av)
aw=int32(*_u8(a,uint32(l1)+2))
if aw==0{h=H
goto c
}
ax=au+H
if uint32(l2)<uint32(ax){d= -1
goto b
}
a9= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(a9+aw<<4-16))=ax
h=H
c:d=h
b:if base.B2i32(d!= -1)&base.B2i32(uint32(d)<=uint32(l2))!=0{b=d
goto a
}
ba=int32(*_u8(a,uint32(l0)+40))
if ba&1==0{goto J
}
*_i32(a,uint32(c)+4)=l2
*_i32(a,uint32(c))=d
bb= *(*int32)(unsafe.Add(a,_consts[13]))
bc=Fn37939(m,bb,8438895,c)
a=m.M
bd=m.ExcPending
if bd!=0{goto g
}
s=0
t=c
u=0
goto d
j:a4= *_i32(a,uint32(l0)+28)
b=a4
goto a
p:a1= *_i32(a,uint32(l0)+72)
a2=int32(*_u8(a,uint32(l1)+28))
if a2&16!=0{goto K
}
a3=int32(*_u8(a,uint32(l1)+5))
W=a3
L:b=a1+(W-l3)
goto a
o:aY= *_i32(a,uint32(l0)+72)
aZ=int32(*_u8(a,uint32(l1)+28))
if aZ&16!=0{goto M
}
a0= *_i32(a,uint32(l0)+76)
V=a0
N:b=aY+(V-l3)
goto a
u:aX= *_i32(a,uint32(l0)+28)
b=aX+8
goto a
t:aW= *_i32(a,uint32(l0)+28)
b=aW+4
goto a
s:aV= *_i32(a,uint32(l0)+28)
b=aV+8
goto a
r:aU= *_i32(a,uint32(l0)+28)
b=aU+8
goto a
n:aT= *_i32(a,uint32(l0)+28)
b=aT+4
goto a
m:aS= *_i32(a,uint32(l0)+28)
b=aS+4
goto a
l:L=int32(*_u8(a,uint32(l1)+4))
if base.B2i32(L!=61)&base.B2i32(L!=33)==0{goto O
}
f=l0+80
aG=int32(*_u8(a,uint32(l1)+32))
if aG==0{goto P
}
S=K
Q:aP=Fn37997(m,f)
a=m.M
aQ= *_i32(a,uint32(l0)+28)
T=aP+aQ
if S&255!=13{b=T
goto a
}
U=Fn2250(m,l0,l1)
a=m.M
aR=m.ExcPending
if aR!=0{goto g
}
if U== -1{I= -1
J=c
goto f
}
b=U+T
goto a
q:aD= *_i32(a,uint32(l0)+28)
b=aD+8
goto a
k:aC= *_i32(a,uint32(l0)+28)
b=aC+4
goto a
i:aB= *_i32(a,uint32(l0)+28)
b=aB+2
goto a
h:aA= *_i32(a,uint32(l0)+28)
b=aA+1
goto a
O:aE= *_i32(a,uint32(l0)+28)
aF=int32(*_u8(a,uint32(l1)+5))
b=aE+aF
goto a
P:aH=9836296
aI=m.G0
e=aI-32
m.G0=e
x=int32(*(*uint8)(unsafe.Add(a,_consts[16])))
if x!=0{goto R
}
S:aK=Fn37989(m,f,base.I32_extend8_s(x))
a=m.M
n=aK
e:m.G0=e+32
aN=0
*_u8(a,uint32(n-f+f))=uint8(aN)
aO=int32(*_u8(a,uint32(l1)+6))
S=aO
goto Q
T:v=0
*_i64(a,uint32(e)+24)=v
*_i64(a,uint32(e)+16)=v
*_i64(a,uint32(e)+8)=v
*_i64(a,uint32(e))=v
y=9836297
z=x
U:N=e+int32(uint32(z)>>3)&28
aL= *_i32(a,uint32(N))
O=1
*_i32(a,uint32(N))=int32(int64(aL)|int64(O<<(uint(z)%32)))
P=int32(*_u8(a,uint32(y)))
if P!=0{y=y+O
z=P
goto U
}
Q=int32(*_u8(a,uint32(f)))
if Q==0{n=f
goto e
}
A=f
B=Q
V:aM= *_i32(a,uint32(e+int32(uint32(B)>>3)&28))
if int32(uint32(aM)>>(uint(B)%32))&1!=0{n=A
goto e
}
C=A+1
R=int32(*_u8(a,uint32(C)))
if R!=0{A=C
B=R
goto V
}
n=C
goto e
R:aJ=int32(*(*uint8)(unsafe.Add(a,_consts[17])))
if aJ!=0{goto T
}
goto S
g:return 0
M:V=0
goto N
K:W=0
goto L
x:g=X
goto y
z:if uint32(g)<2{d= -1
goto b
}
D=31
o=Y
W:aa=int32(*_i8(a,uint32(o+i)))
if 0<=aa{goto X
}
ab=o+1
if g!=ab{D=aa&255+D<<7-128
o=ab
goto W
}
d= -1
goto b
X:ac= -1
if D==ac{h=ac
goto c
}
j=o
goto A
B:au=k
av=p
goto I
C:l=0
q=p
goto H
D:ag=E&124
ah=j+(ag-4)&252+5
ai=0
Y:aj=ai+4
if aj&255!=ag{ai=aj
goto Y
}
F= *_i32(a,uint32(ah+i-4))
ak=8
al=int32(uint32((F^base.I32_rotr(F,int32(16)))&-16711936)>>(uint(ak)%32))^base.I32_rotr(F,ak)
if ae==0{at=al
goto G
}
am=al
an=ah
goto E
J:ay=0
s=ay
t=c
u=ay
goto d
}
func Fn2325(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,as,b,I,J,at,au,av,K,L,aw,ax,ay,az,aA,aB int32
var j,p,w,aC,x,q,N,y,O,P,Q,z,aD,R,S,T int32
var aE,k,U,aF,aG,V,aH,W,aI,X,Y,s,aJ,Z,A,B int32
var aa,ab,aK,aL,aM,ac,ad,aN,aO,aP,aQ,ae,e,f,aR,l int32
var aS,af,ag,aT,aU,ah,C,h,D,E,aV,n,aW,ai,t,aX int32
var aY,aZ,o,a0,a1,a2,aj,a3,d,r,a4,a5,a6,ak,F,a7 int32
var a8,a9,ba,bb,al,bc,am,bd,be,bf,bg,an,ao,bh,i,bi int32
var g int32
var ap,G,aq,H,u,v,bj,bk,ar,bl int64
c=0
as=m.G0
b=as-32
m.G0=b
switch l0{case 0:goto n
case 1:goto o
case 2:goto p
case 3:goto q
case 4:goto r
case 5:goto s
default:C=1
h=c
D=c
E=c
}
h:if l3!=0{goto t
}
*_i32(a,uint32(b)+24)=6
aZ= *(*int32)(unsafe.Add(a,_consts[10]))
*_i32(a,uint32(b)+16)=aZ
o=c
i:if D!=0{goto u
}
v:if C!=0{goto w
}
a1=int32(*_u8(a,uint32(b)+24))
if a1==6{goto x
}
aj=Fn13655(m,b+16)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
d=aj
r=aj
y:if l4!=0{goto z
}
A:a5= *_i32(a,uint32(l2))
Fn11415(m,a5)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
ak= *_i32(a,uint32(r)+16)
if ak!=0{goto B
}
bd=Fn11471(m,9844351)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
*_i32(a,uint32(l2))=bd
j:if d==0{goto C
}
bf=int32(*_u8(a,uint32(d)+4))
if bf&64!=0{goto D
}
bg= *_i32(a,uint32(d))
an=bg-1
*_i32(a,uint32(d))=an
if an!=0{i=h
goto d
}
ao=h
E:Fn11415(m,d)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
i=ao
d:Fn13803(m,b+16)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
g=i
c:m.G0=b+32
return g
b:aR= *_i32(a,uint32(l2))
l=Fn11476(m,l3,1,24)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if l==0{goto F
}
*_i32(a,uint32(l)+16)=l3
*_i64(a,uint32(l)+8)=0
*_i64(a,uint32(l))=94489280513
af=l+20
if l3!=0{goto G
}
H:ag=0
*_u8(a,uint32(l3+af))=uint8(ag)
*_i32(a,uint32(b)+8)=262
*_i32(a,uint32(b))=l
Fn11035(m,l1,b,e)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aU= *(*int32)(unsafe.Add(a,_consts[9]))
if aU!=0{goto I
}
ah=1
C=ah
h=ag
D=ah
E=f
goto h
k:e=27975936
f=ae
goto b
f:aQ=Fn13251(m,j,l1,p)
a=m.M
if aQ!=0{goto J
}
ae=28086392
goto k
K:ae=28086392
goto k
q:C=0
h=1
D=c
E=c
goto h
r:ac=28086424
ad=27975952
aN=int32(*(*uint8)(unsafe.Add(a,_consts[18])))
if aN!=0{e=ad
f=ac
goto b
}
aO=Fn13254(m)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[18]))=775
*(*int32)(unsafe.Add(a,_consts[19]))=aO
e=ad
f=ac
goto b
s:aa=28086408
ab=27975968
aK=int32(*(*uint8)(unsafe.Add(a,_consts[20])))
if aK!=0{e=ab
f=aa
goto b
}
aL=Fn13254(m)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[20]))=775
*(*int32)(unsafe.Add(a,_consts[21]))=aL
e=ab
f=aa
goto b
p:az=int32(*(*uint8)(unsafe.Add(a,_consts[22])))
if az==0{goto L
}
M:j= *(*int32)(unsafe.Add(a,_consts[23]))
p=Fn37997(m,l1)
a=m.M
w=int32(*_i8(a,uint32(l1)))
if 57<w{goto f
}
if w<=47{goto N
}
O:x=b+16
q=0
N=int32(*_u8(a,uint32(l1)))
y=base.B2i32(N==45)
O=l1+y
ap=int64(*_i8(a,uint32(O)))
if base.B2i32(1<uint32(p))&base.B2i32(ap==48)!=0{k=q
goto e
}
if 19<p-y{k=q
goto e
}
G=ap-48
*_i64(a,uint32(x))=G
if N==45{goto P
}
P=1
Q:if p!=P{goto R
}
u=G
S:aE=int32(*_u8(a,uint32(l1)))
if aE==45{goto T
}
if u<0{k=q
goto e
}
U:k=1
e:if k==0{goto f
}
v= *_i64(a,uint32(b)+16)
U=0
aF=int32(*_u8(a,uint32(j)+8))
if aF&4!=0{goto V
}
W= *_i32(a,uint32(j)+16)
aI= *_i32(a,uint32(j)+12)
X= *_i32(a,uint32(W+(aI|base.I32_wrap_i64(v))<<2))
if X== -1{A=U
goto g
}
Y=X
W:s=Y+W
bk= *_i64(a,uint32(s)+16)
if bk!=v{goto l
}
aJ= *_i32(a,uint32(s)+24)
if aJ!=0{goto l
}
B=s
m:if B==0{goto K
}
g=c
goto c
o:K=28086376
L=27975920
aw=int32(*(*uint8)(unsafe.Add(a,_consts[24])))
if aw!=0{e=L
f=K
goto b
}
ax=Fn13254(m)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[24]))=775
*(*int32)(unsafe.Add(a,_consts[25]))=ax
e=L
f=K
goto b
n:I=28086360
J=27975904
at=int32(*(*uint8)(unsafe.Add(a,_consts[26])))
if at!=0{e=J
f=I
goto b
}
au=Fn13254(m)
a=m.M
av=m.ExcPending
if av==0{*(*int32)(unsafe.Add(a,_consts[26]))=775
*(*int32)(unsafe.Add(a,_consts[27]))=au
e=J
f=I
goto b
}
a:return 0
L:aA=Fn13254(m)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[22]))=775
*(*int32)(unsafe.Add(a,_consts[28]))=aA
goto M
N:if w!=45{goto f
}
aC=int32(*_u8(a,uint32(l1)+1))
if uint32((aC-58)&255)<246{goto f
}
goto O
P:P=2
goto Q
R:Q=y^ -1+p
aq=G
z=O+1
X:aD=int32(*_u8(a,uint32(z)))
R=aD-48
if 9<uint32(R&255){k=q
goto e
}
H=aq*10+base.I64_extend_i32_u(R)&255
*_i64(a,uint32(x))=H
S=1
T=Q-S
if T!=0{Q=T
aq=H
z=z+S
goto X
}
u=H
goto S
T:if u-1<0{k=q
goto e
}
*_i64(a,uint32(x))=0-u
goto U
g:B=A
goto m
V:bj=int64(*_u32(a,uint32(j)+20))
if uint64(v)<uint64(bj){goto Y
}
Z:B=0
goto m
Y:aG= *_i32(a,uint32(j)+16)
V=aG+base.I32_wrap_i64(v)<<4
aH=int32(*_u8(a,uint32(V)+8))
if aH!=0{A=V
goto g
}
goto Z
aa:A=U
goto g
l:Z= *_i32(a,uint32(s)+12)
if Z!= -1{Y=Z
goto W
}
goto aa
J:g=c
goto c
F:g=c
goto c
G:base.MemoryCopy(m,af,aR,l3)
goto H
I:g=c
goto c
t:aV= *_i32(a,uint32(l2))
n=Fn11476(m,l3,1,24)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if n==0{goto ab
}
*_i32(a,uint32(n)+16)=l3
*_i64(a,uint32(n)+8)=0
*_i64(a,uint32(n))=94489280513
ai=n+20
if l3!=0{goto ac
}
ad:t=0
*_u8(a,uint32(l3+ai))=uint8(t)
*_i32(a,uint32(b)+24)=262
*_i32(a,uint32(b)+16)=n
ar= *(*int64)(unsafe.Add(a,_consts[29]))
if ar==516{o=t
goto i
}
bl= *(*int64)(unsafe.Add(a,_consts[30]))
Fn2329(m,b+16,ar,bl,0)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
aY= *(*int32)(unsafe.Add(a,_consts[9]))
if aY==0{o=t
goto i
}
g=t
goto c
ab:g=0
goto c
ac:base.MemoryCopy(m,ai,aV,l3)
goto ad
u:Fn11035(m,l1,b+16,E)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
goto v
w:g=h
goto c
x:a2= *_i32(a,uint32(b)+16)
d=0
r=a2
goto y
z:a4= *_i32(a,uint32(r)+16)
*_i32(a,uint32(l4))=a4
goto A
B:F=Fn11474(m,ak+1)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
*_i32(a,uint32(l2))=F
if F==0{goto ae
}
bc= *_i32(a,uint32(r)+16)
am=bc+1
if am==0{goto j
}
base.MemoryCopy(m,F,r+20,am)
goto j
ae:a8=Fn11471(m,9844351)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
*_i32(a,uint32(l2))=a8
if l4!=0{goto af
}
ag:if d==0{i=o
goto d
}
ba=int32(*_u8(a,uint32(d)+4))
if ba&64!=0{i=o
goto d
}
bb= *_i32(a,uint32(d))
al=bb-1
*_i32(a,uint32(d))=al
if al==0{ao=o
goto E
}
i=o
goto d
af: *_i32(a,uint32(l4))=0
goto ag
C:i=h
goto d
D:i=h
goto d
}
func Fn2733(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32){a:=m.M
var t,ax,b,I,Y,Z,i,aa,ab,ac,J,ay,f,j,ad,ae int32
var af,az,x,aA,y,z,ag,A,d,u,K,aB,ah,aC,ai,aD int32
var g,aE,aF,h,aj,L,N,O,ak,P,Q,k,R,B,S,aG int32
var al,aH,am,aI,l,aJ,aK,e,C,an,ao,n,T,ap,aq,c int32
var o,p,q,r,U,D,E,V,F,W,G,ar,aL,aM,aN,as int32
var X,v,at,au,av,s,H,aO,aP,w,aw,aQ int32
var aR,aS,aT int64
_=aA
t=0
ax=m.G0
b=ax-2912
m.G0=b
I=360
Y=base.I32_rem_s(l5,I)
Z=base.I32_rem_s(l6,I)
if Y==Z{d=t
u=I
goto d
}
if 360<l5{goto i
}
i=l5
j:aa=int32(uint32(i)>>31)
ab=0
if ab<i{goto k
}
ac=ab
l:J=360
ay=base.I32_div_u_s(ac-(i+aa),J)
f=i+(aa+ay)*J
if J<l6{goto m
}
j=l6
n:if f<j{goto o
}
ad=f
p:ae=base.B2i32(j<f)
af=360
az=base.I32_div_u_s(ad-(j+ae),af)
x=j+(az+ae)*af
aA=base.B2i32(f==x)
if f==x{goto q
}
y=f
r:if f==x{goto s
}
z=x
t:if y<=z{d=y
u=z
goto d
}
ag=1
A= -1
c=ag
o=0
p=t
q=t
r=t
U=y
D=A
E=A
V=z
F=A
W=l8&ag
G=A
e:ar=l8&2
if W!=0{goto u
}
if ar!=0{goto v
}
if 359<V-U{w=c
goto c
}
aM= *_i32(a,uint32(b)+8)
if aM==F{s=c
goto f
}
aN= *_i32(a,uint32(b)+12)
if aN!=E{s=c
goto f
}
if c<2{goto g
}
if c&1==0{goto w
}
X=c
x:if c==2{goto g
}
v=X<<3+b|4
at=X+2
y:au=v-12
aS= *_i64(a,uint32(au))
*_i64(a,uint32(v-4))=aS
aT= *_i64(a,uint32(v-20))
*_i64(a,uint32(au))=aT
av=at-2
if 3<av{v=v-16
at=av
goto y
}
g: *_i32(a,uint32(b)+12)=E
*_i32(a,uint32(b)+8)=F
s=c+1
f:H=b+s<<3
aO= *_i32(a,uint32(H-8))
if aO==G{w=s
goto c
}
aP= *_i32(a,uint32(H-4))
if aP!=D{w=s
goto c
}
*_i32(a,uint32(H)+4)=D
*_i32(a,uint32(H))=G
w=s+1
c:aw=b+w<<3
*_i32(a,uint32(aw)+4)=l2
*_i32(a,uint32(aw))=l1
Fn2734(m,l0,b,w+1,l7)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto h
}
b:m.G0=b+2912
return
d:K=2
aB=base.I32_rem_u_s(d,int32(360))
ah=aB<<(uint(K)%32)
aC= *_i32(a,uint32(ah)+uint32(_consts[31]))
ai=2048
aD=base.I32_div_s(aC*l4,ai)
g=aD+l2
aE= *_i32(a,uint32(ah)+uint32(_consts[32]))
aF=base.I32_div_s(aE*l3,ai)
h=aF+l1
aj= -1
if l8&3==0{goto z
}
L=aj
N=aj
A:O=l8&1
if d==u{goto B
}
ak=2
P=d<<(uint(ak)%32)+4
Q=d+1
k=K
R=g
B=h
S=t
C:aG=base.I32_div_u_s(Q,int32(360))
al=P-aG*1440
aH= *_i32(a,uint32(al)+uint32(_consts[31]))
am=2048
aI=base.I32_div_s(aH*l4,am)
l=aI+l2
aJ= *_i32(a,uint32(al)+uint32(_consts[32]))
aK=base.I32_div_s(aJ*l3,am)
e=aK+l1
if O!=0{n=k
goto a
}
if l8&ak!=0{goto D
}
if l==R{goto E
}
ao=b+k<<3
*_i32(a,uint32(ao)+4)=l
*_i32(a,uint32(ao))=e
n=k
a:T=1
ap=n+T
aq=S+T
if d-u+aq!=0{P=P+4
Q=Q+T
k=ap
R=l
B=e
S=aq
goto C
}
c=ap
o=l
p=e
q=h
r=g
U=d
D=l
E=L
V=u
F=N
W=O
G=e
goto e
i:i=Y
goto j
k:ac=i
goto l
m:j=Z
goto n
o:ad=j
goto p
q:y=0
goto r
s:z=360
goto t
z: *_i32(a,uint32(b)+12)=g
*_i32(a,uint32(b)+8)=h
*_i32(a,uint32(b)+4)=l2
*_i32(a,uint32(b))=l1
L=g
N=h
goto A
B:c=K
o=g
p=h
q=h
r=g
U=d
D=g
E=L
V=u
F=N
W=O
G=h
goto e
D:Fn2726(m,l0,B,R,e,l,l7)
a=m.M
n=k
goto a
E:C=k-1
an=d+S
if base.B2i32(uint32(an-270)<=4294967114)&base.B2i32(B<e)==0{goto F
}
G: *_i32(a,uint32(b+C<<3))=e
n=C
goto a
F:if 178<uint32(an-90){n=C
goto a
}
if B<=e{n=C
goto a
}
goto G
u:if ar!=0{goto H
}
*_i32(a,uint32(b)+20)=l2
*_i32(a,uint32(b)+16)=l1
*_i32(a,uint32(b)+12)=o
*_i32(a,uint32(b)+8)=p
*_i32(a,uint32(b)+4)=r
*_i32(a,uint32(b))=q
Fn2734(m,l0,b,3,l7)
a=m.M
aL=m.ExcPending
if aL!=0{goto h
}
goto b
H:if l8&4!=0{goto I
}
J:Fn2726(m,l0,q,r,p,o,l7)
a=m.M
goto b
I:Fn2726(m,l0,l1,l2,p,o,l7)
a=m.M
Fn2726(m,l0,l1,l2,q,r,l7)
a=m.M
goto J
h:return
v:if l8&4==0{goto b
}
Fn2726(m,l0,l1,l2,p,o,l7)
a=m.M
Fn2726(m,l0,l1,l2,q,r,l7)
a=m.M
goto b
w:as=b+c<<3
aR= *_i64(a,uint32(as-8))
*_i64(a,uint32(as))=aR
X=c-1
goto x
}
func Fn3398(m*base.Module,l0 int32,l1 int32){a:=m.M
var Y,Z,aa,b,l,ab,ac,ad,ae,B,af,ag,ah,t,g,ai int32
var C,aj,D,ak,al,am,an,c,ao,ap,aq,ar,as,n,at,au int32
var av,E,aw,ax,ay,u,az,o,F,G,h,aA,H,aB,p,aC int32
var aD,aE,aF,I,aG,aH,f,aI,aJ,J,aK,aL,K,v,aM,q int32
var aN,w,d,L,aO,e,r,N,aP,aQ,i,O,P,Q,R,s int32
var aR,j,aS,aT,aU,aV,x,aW,S,aX,y,T,U,aY,V,aZ int32
var z,a0,a1,a2,a3,a4,k,a5,a6,a7,a8,W,X,a9,ba,bb int32
var bc,bd,be,bf,bg int32
var bh,bi,A,bj,bk int64
var bl float64
_,_,_=ao,a9,bf
Y=m.G0
Z=m.G4
if Y-Z<65536{goto j
}
aa=m.G0
b=aa-240
m.G0=b
l=0
*_i32(a,uint32(b)+220)=l
*_i32(a,uint32(b)+212)=l
*_i32(a,uint32(b)+208)=l
Fn3096(m,l)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *_i32(a,uint32(l0)+28)
ad=int32(*_u8(a,uint32(l0)+24))
ae= *(*int32)(unsafe.Add(a,_consts[33]))
*_i32(a,uint32(b)+36)=ae
*_i32(a,uint32(b+48))=b+216
*_i32(a,uint32(b+52))=b+212
*_i32(a,uint32(b)+32)=b+208
*_i32(a,uint32(b)+40)=b+228
*_i32(a,uint32(b)+44)=b+224
if ad==8{goto k
}
B=0
l:af=Fn11539(m,ac,B,9599227,b+32)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af== -1{goto f
}
ah= *_i32(a,uint32(b)+208)
t= *_i32(a,uint32(ah))
g=t-16
Fn3096(m,g)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
C=t-8
aj= *_i32(a,uint32(C))
if aj==0{goto m
}
al=2
*_u16(a,uint32(b)+148)=uint16(al)
*_i32(a,uint32(b)+144)=26254004
am= *_i32(a,uint32(b)+228)
an= *_i32(a,uint32(b)+224)
c=t-12
ao=Fn3115(m,b+144,am,an,c)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *_i32(a,uint32(c))
*(*int32)(unsafe.Add(a,_consts[34]))=aq
ar= *_i32(a,uint32(c))
if 0<ar{goto n
}
n= *_i32(a,uint32(b)+212)
if n==0{goto b
}
at=int32(*_u8(a,uint32(n)+8))
if at==4{goto o
}
bi=Fn13641(m,n,0)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
A=bi
p:if uint64(A-2147483648)<=18446744069414584319{goto q
}
*_u32(a,uint32(b)+220)=uint32(A)
ax= *_i32(a,uint32(b)+228)
ay= *_i32(a,uint32(b)+224)
u=b+220
az=m.G0
o=az-16
m.G0=o
F=1
G= *_i32(a,uint32(u))
if G<0{p=F
goto c
}
if uint32(ay)<uint32(G){p=F
goto c
}
h=0
*_i32(a,uint32(c))=h
aA= *_i32(a,uint32(u))
Fn35785(m,h,h,o+12,ax,aA,c)
a=m.M
H= *_i32(a,uint32(c))
if base.B2i32(H!=15)&base.B2i32(h<H)!=0{p=h
goto c
}
*_i32(a,uint32(c))=0
aB= *_i32(a,uint32(o)+12)
*_i32(a,uint32(u))=aB
p=1
c:m.G0=o+16
if p!=0{goto b
}
aC= *_i32(a,uint32(c))
*(*int32)(unsafe.Add(a,_consts[34]))=aC
aD= *_i32(a,uint32(c))
if aD<=0{goto b
}
Fn3104(m,g,8507228)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
d:bf=Fn35521(m,b+144)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
f:m.G0=b+240
return
j:base.Wasm_trap_unreachable()
for{}
a:return
k:B=l0+16
goto l
m:D=0
Fn13876(m,D,8656183,D)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto f
n:Fn3104(m,g,9063762)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto d
b: *_i32(a,uint32(b)+132)=25935596
*_i32(a,uint32(b)+140)= -1
aF= *_i32(a,uint32(b)+220)
*_i32(a,uint32(b)+136)=aF
I= *_i32(a,uint32(C))
aG= *_i32(a,uint32(I))
aH= *_i32(a,uint32(aG)+88)
f=m.T0[aH].(func(*base.Module,int32,int32,int32)int32)(m,I,b+144,b+132)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if f!=0{goto r
}
s:J=9
*_i32(a,uint32(c))=J
*(*int32)(unsafe.Add(a,_consts[34]))=J
aK= *_i32(a,uint32(c))
if 0<aK{goto t
}
u:aL= *_i32(a,uint32(b)+212)
if aL==0{goto g
}
K=int32(*_u16(a,uint32(b)+148))
v=base.I32_extend16_s(K)
if K&17!=0{q=0
goto h
}
if v&2!=0{q=b+150
goto h
}
aM= *_i32(a,uint32(b)+160)
q=aM
h:aN= *_i32(a,uint32(b)+152)
if v<0{goto v
}
w=v>>5
w:d= *_i32(a,uint32(b)+136)
L=0
aO=m.G0
e=aO-16
m.G0=e
*_i32(a,uint32(e)+8)=L
if d<L{s=d
goto i
}
if w<d{s=d
goto i
}
r=0
if d==r{i=r
goto e
}
if w<=d{i=d
goto e
}
N=q+d<<1
aP=int32(*_u16(a,uint32(N-2)))
if aP&64512!=55296{i=d
goto e
}
aQ=int32(*_u16(a,uint32(N)))
i=d-base.B2i32(aQ&64512==56320)
e:Fn35787(m,r,r,e+12,q,i,e+8)
a=m.M
O= *_i32(a,uint32(e)+12)
P= *_i32(a,uint32(e)+8)
if 0<P{goto x
}
Q=O
y:if P!=15{goto z
}
R=O
A:s=R
i:m.G0=e+16
*_i32(a,uint32(b)+220)=s
aR= *_i32(a,uint32(b)+212)
j= *_i32(a,uint32(aR))
aS= *_i32(a,uint32(j)+24)
if aS!=0{goto B
}
Fn13804(m,j+8)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
*_i32(a,uint32(j)+16)=4
bj=int64(*_i32(a,uint32(b)+220))
*_i64(a,uint32(j)+8)=bj
g:bl=Fn32048(m,f+8,c)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
x= *_i32(a,uint32(f)+104)
aW=2
*_u16(a,uint32(b)+72)=uint16(aW)
*_i32(a,uint32(b)+68)=26254004
S=0
aX=int32(*_u16(a,uint32(x)+12))
if aX!=0{goto C
}
V=S
D: *_i32(a,uint32(b)+236)=V
*_i32(a,uint32(b)+232)=x+12
bk= *_i64(a,uint32(b)+232)
*_i64(a,uint32(b)+8)=bk
Fn35561(m,b+68,b+8)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
z=Fn3116(m,b+68,c)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
a1= *_i32(a,uint32(c))
*(*int32)(unsafe.Add(a,_consts[34]))=a1
a2= *_i32(a,uint32(c))
if 0<a2{goto E
}
a4= *_i32(a,uint32(b)+216)
k= *_i32(a,uint32(a4))
a5= *_i32(a,uint32(k)+24)
if a5!=0{goto F
}
Fn13804(m,k+8)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
*_i32(a,uint32(k)+8)=z
a8= *_i32(a,uint32(z)+4)
if a8&64!=0{goto G
}
W=262
H: *_i32(a,uint32(k)+16)=W
I: *_f64(a,uint32(l1))=bl
X=5
J: *_i32(a,uint32(l1)+8)=X
a9=Fn35521(m,b+68)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
K:bc= *_i32(a,uint32(f))
bd= *_i32(a,uint32(bc)+4)
m.T0[bd].(func(*base.Module,int32))(m,f)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
L:goto d
o:bh= *_i64(a,uint32(n))
A=bh
goto p
q:av=int32(*_u8(a,uint32(l0)+24))
*_i64(a,uint32(b)+16)=9223372034707292160
if av==8{goto M
}
E=4
N:Fn11511(m,E,9101494,b+16)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto d
M:E=3
goto N
t:Fn3104(m,g,9062100)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
if f==0{goto L
}
goto K
r:aJ= *_i32(a,uint32(b)+140)
if aJ<0{goto u
}
goto s
v:w=aN
goto w
x:Q=i
goto y
z:R=Q
goto A
B:Fn11616(m,j,base.I64_extend_i32_s(s))
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
goto g
C:y=x+14
T=S
O:U=T+1
aY=int32(*_u16(a,uint32(y)))
if aY!=0{y=y+2
T=U
goto O
}
V=U
goto D
E:Fn3104(m,g,9063645)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
X=2
goto J
F:Fn11619(m,k,z)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
goto I
G:W=6
goto H
}
func Fn4348(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var f,j,E,F,o,k,p,h,g,q,G,b,H,I,J,r int32
var K,L,s,d,t,N,u,O,l,n,P,v,Q,w,R,x int32
var i,S,c,T,U,V,y,W,X,z,e,Y,Z,A,aa,B int32
var C,ab,D int32
var ac,ad int64
if uint32(l0)<uint32(l1){goto h
}
i:p=l0+8
if uint32(p)<uint32(l2){goto j
}
k:return
h:f=l1
l:j=f-8
E=int32(*_u8(a,uint32(f-4)))
F=int32(*_u8(a,uint32(f)+4))
if uint32(E)<=uint32(F){goto m
}
ac= *_i64(a,uint32(f))
ad= *_i64(a,uint32(j))
*_i64(a,uint32(f))=ad
*_i64(a,uint32(j))=ac
if uint32(f)<uint32(l1){goto n
}
o=j
o:k=o
p:if uint32(l0)<uint32(k){f=k
goto l
}
goto i
m:k=j
goto p
n:o=f+8
goto o
j:h=p
q:g= *_i32(a,uint32(h))
if g==2097151{goto e
}
q=int32(*_u8(a,uint32(h-4)))
if q!=0{goto r
}
s:b= *_i32(a,uint32(l0))
if 1114110<uint32(b){d=21712432
goto a
}
if uint32(b)<=210041{goto t
}
if uint32(b)<917505{goto c
}
if uint32(b)<=983040{goto u
}
if uint32(b)<1048573{goto c
}
s=21712656
if uint32(b)<1048577{d=s
goto a
}
if uint32(b)<1114109{goto c
}
if b!=1114110{d=s
goto a
}
c:d=21712432
a:t=0
N=int32(*_u16(a,uint32(d)))
u=3
O=int32(*_u16(a,uint32(N<<(uint(u)%32))+uint32(_consts[37])))
l=O<<(uint(u)%32)
n= *_i32(a,uint32(l)+uint32(_consts[38]))
if uint32(g)<uint32(n){i=t
goto f
}
P=int32(*_u8(a,uint32(l)+uint32(_consts[39])))
if uint32(n+P)<=uint32(g){i=t
goto f
}
v=3
Q=int32(*_u16(a,uint32(l)+uint32(_consts[40])))
w=(g-n)<<(uint(v)%32)+Q<<(uint(v)%32)
R= *_i32(a,uint32(w)+uint32(_consts[41]))
if R!=0{goto v
}
x=0
w:i=x
f:if i!=0{goto x
}
if 20<uint32(g-4449){goto g
}
if 18<uint32(b-4352){goto g
}
B=(g+b*21)*28-2639516
y: *_i32(a,uint32(l0))=B
C=0
z: *_u8(a,uint32(l0)+4)=uint8(C)
*_i32(a,uint32(h))=2097151
ab=0
*_u8(a,uint32(h+4))=uint8(ab)
e:D=h+8
if uint32(D)<uint32(l2){h=D
goto q
}
goto k
r:G=int32(*_u8(a,uint32(h+4)))
if uint32(G)<=uint32(q){goto e
}
goto s
t:if uint32(b)<=83526{goto A
}
if uint32(b)<90368{goto c
}
if uint32(b)<=101874{goto B
}
if uint32(b)<110576{goto c
}
r=2
K= *_i32(a,uint32(b<<(uint(r)%32))+uint32(_consts[42]))
d=K<<(uint(r)%32)+21712432
goto a
A:if uint32(b)<=57344{goto C
}
if uint32(b)<63743{goto c
}
I=int32(*_u16(a,uint32(b<<1)+uint32(_consts[36])))
d=I<<2+21712432
goto a
C:H=int32(*_u16(a,uint32(b<<1)+uint32(_consts[35])))
d=H<<2+21712432
goto a
B:J=int32(*_u16(a,uint32(b<<1)+uint32(_consts[43])))
d=J<<2+21712432
goto a
u:if uint32(b)<=917999{goto D
}
if b!=983040{goto c
}
d=21712656
goto a
D:L=int32(*_u16(a,uint32(b<<1)+uint32(_consts[44])))
d=L<<2+21712432
goto a
v:x=w+22423232
goto w
x:S=int32(*_u8(a,uint32(i)+4))
if S!=0{goto e
}
c= *_i32(a,uint32(i))
if 1114110<uint32(c){e=21712432
goto b
}
if uint32(c)<=210041{goto E
}
if uint32(c)<917505{goto d
}
if uint32(c)<=983040{goto F
}
if uint32(c)<1048573{goto d
}
z=21712656
if uint32(c)<1048577{e=z
goto b
}
if uint32(c)<1114109{goto d
}
if c!=1114110{e=z
goto b
}
d:e=21712432
b: *_i32(a,uint32(l0))=c
Y=int32(*_u16(a,uint32(e)))
Z=int32(*_u8(a,uint32(Y<<3)+uint32(_consts[45])))
C=Z
goto z
E:if uint32(c)<=83526{goto G
}
if uint32(c)<90368{goto d
}
if uint32(c)<=101874{goto H
}
if uint32(c)<110576{goto d
}
y=2
W= *_i32(a,uint32(c<<(uint(y)%32))+uint32(_consts[42]))
e=W<<(uint(y)%32)+21712432
goto b
G:if uint32(c)<=57344{goto I
}
if uint32(c)<63743{goto d
}
U=int32(*_u16(a,uint32(c<<1)+uint32(_consts[36])))
e=U<<2+21712432
goto b
I:T=int32(*_u16(a,uint32(c<<1)+uint32(_consts[35])))
e=T<<2+21712432
goto b
H:V=int32(*_u16(a,uint32(c<<1)+uint32(_consts[43])))
e=V<<2+21712432
goto b
F:if uint32(c)<=917999{goto J
}
if c!=983040{goto d
}
e=21712656
goto b
J:X=int32(*_u16(a,uint32(c<<1)+uint32(_consts[44])))
e=X<<2+21712432
goto b
g:A=b-44032
if 11171<uint32(A){goto e
}
aa=base.I32_rem_u_s(A&65535,int32(28))
if 26<uint32(g-4520){goto e
}
if aa!=0{goto e
}
B=g+b-4519
goto y
}
func Fn4543(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var r,w,i,q,b,c,f,n,s,P,Q,t,x,y,z,u int32
var R,o,p,A,B,C,D,g,E,F,G,H,I,J,K,L int32
var v,N,O,j,l,d,e,k,h int32
r= *_i32(a,uint32(l0))
w= *_i32(a,uint32(l1))
i=r+w
if w==0{goto i
}
q=l2+l3<<2
b=l2
c=r
j:f=c+1
n=int32(*_u8(a,uint32(c)))
switch n-14{case 0:goto k
case 1:goto l
default:case 13:goto m
}
o= *_i32(a,uint32(l4))
p=base.I32_extend8_s(n)
if p!=92{goto e
}
if o!=1{goto e
}
*_i32(a,uint32(b))=165
l=f
d:d=b+4
e=l
a:if uint32(i)<=uint32(e){k=d
h=e
goto b
}
if uint32(d)<uint32(q){b=d
c=e
goto j
}
k=d
h=e
b: *_i32(a,uint32(l0))=h
*_i32(a,uint32(l1))=i-h
return(k-l2)>>2
i:k=l2
h=r
goto b
f:d=b+8
e=c+2
goto a
g: *_i32(a,uint32(b))= -1
l=f
goto d
l: *_i32(a,uint32(l4))=0
d=b
e=f
goto a
k: *_i32(a,uint32(l4))=2
d=b
e=f
goto a
m:if i-f<=1{goto n
}
Q=int32(*_u8(a,uint32(c)+1))
switch Q-36{case 0:goto o
default:goto g
case 4:goto p
}
n: *_i32(a,uint32(b))= -1
s=b+4
if uint32(i)<=uint32(f){d=s
e=f
goto a
}
P=int32(*_u8(a,uint32(f)))
switch P-36{case 0,4:default:d=s
e=f
goto a
}
d=s
e=c+2
goto a
p:u=c+3
R=int32(*_u8(a,uint32(c)+2))
switch R-66{case 0,6:goto q
default:case 7:goto r
case 8:goto s
}
if q-b<5{goto t
}
*_i64(a,uint32(b))=176093659135
goto f
o:t=c+3
x=int32(*_u8(a,uint32(c)+2))
if x&253==64{goto u
}
if x==40{goto v
}
if q-b<5{goto w
}
*_i64(a,uint32(b))=158913789951
goto f
u: *_i32(a,uint32(l4))=3
d=b
e=t
goto a
v:if t==i{goto x
}
y=c+4
z=int32(*_u8(a,uint32(c)+3))
if z&253==64{goto y
}
if z==68{goto z
}
if q-b<9{goto A
}
*_i32(a,uint32(b)+8)=40
*_i64(a,uint32(b))=158913789951
d=b+12
e=t
goto a
x: *_i32(a,uint32(b))= -1
k=b+4
h=i
goto b
y: *_i32(a,uint32(l4))=3
d=b
e=y
goto a
z: *_i32(a,uint32(l4))=4
d=b
e=y
goto a
A:k=b
h=c
goto b
w:k=b
h=c
goto b
r: *_i32(a,uint32(l4))=2
d=b
e=u
goto a
s: *_i32(a,uint32(l4))=1
d=b
e=u
goto a
q: *_i32(a,uint32(l4))=0
d=b
e=u
goto a
t:k=b
h=c
goto b
e:if p!=126{goto B
}
if o==1{*_i32(a,uint32(b))=8254
l=f
goto d
}
B:A=(p-33)&255
if 62<uint32(A){goto C
}
if o==2{*_i32(a,uint32(b))=n+65344
l=f
goto d
}
C:if 118<uint32(A){goto h
}
if uint32(o)<3{goto h
}
if f==i{goto D
}
B=int32(*_u8(a,uint32(c)+1))
if 93<uint32((B-33)&255){j= -1
goto c
}
C=n*94+B
D=C-3135
g=C-3102
if o==3{goto E
}
if uint32(g)<=7243{goto F
}
G:j= -1
c: *_i32(a,uint32(b))=j
l=c+2
goto d
h:if 0<=p{goto H
}
if 62<uint32((p+95)&255){goto g
}
*_i32(a,uint32(b))=n+65216
l=f
goto d
D: *_i32(a,uint32(b))= -1
k=b+4
h=i
goto b
E:if uint32(g-1161)<=93{goto I
}
if uint32(g)<=7840{goto J
}
if uint32(g-8305)<=375{goto K
}
if uint32(g-10749)<=387{goto L
}
if uint32(g-8869)<1880{goto M
}
v=0
N:if v!=0{goto O
}
N= -1
P:j=N
goto c
I:E=int32(*_u16(a,uint32(g<<1)+uint32(_consts[46])))
if E!=0{goto Q
}
F= -1
R:j=F
goto c
Q:F=E
goto R
J:G=int32(*_u16(a,uint32(D<<1)+uint32(_consts[47])))
if G!=0{goto S
}
H= -1
T:j=H
goto c
S:H=G
goto T
K:I=int32(*_u16(a,uint32(g<<1)+uint32(_consts[48])))
if I!=0{goto U
}
J= -1
V:j=J
goto c
U:J=I
goto V
L:K=int32(*_u16(a,uint32(g<<1)+uint32(_consts[49])))
if K!=0{goto W
}
L= -1
X:j=L
goto c
W:L=K
goto X
M:v=g+48475
goto N
O:N=v
goto P
F:O=int32(*_u16(a,uint32(D<<1)+uint32(_consts[50])))
if O!=0{j=O
goto c
}
goto G
H: *_i32(a,uint32(b))=n
l=f
goto d
}
func Fn4706(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var aX,Y,Z,h,p,aa,P,ab,q,Q,ac,aY,aZ,ad,a0,a1 int32
var ae,af,ag,ah,u,ai,F,v,j,G,aj,ak,al,i,r,am int32
var R,an,w,S,ao,a2,a3,ap,a4,aq,ar,as,at,x,au,H int32
var y,k,I,av,J,s,f,T,aw,ax,z,ay,az,aA,U,aB int32
var A,V,aC,a5,a6,aD,a7,aE,aF,aG,aH,B,aI,K,C,l int32
var L,aJ,aK,g,n,aL,aM,aN,W,aO,t,X,aP,a8,a9,aQ int32
var ba,bb,aR,aS,aT,aU,D,aV,N,E,o,O,aW,b,c,d int32
var e int32
aX= *_i32(a,uint32(l4))
switch aX-1{case 0:goto g
case 1:goto h
default:}
J= *_i32(a,uint32(l0))
s= *_i32(a,uint32(l1))
if uint32(s)<4{goto f
}
f=J+4
T= *_i32(a,uint32(J))
aw=8
ax=int32(uint32((T^base.I32_rotr(T,int32(16)))&-16711936)>>(uint(aw)%32))^base.I32_rotr(T,aw)
if ax!=65279{goto i
}
*_i32(a,uint32(l0))=f
aK=s-4
*_i32(a,uint32(l1))=aK
g=f
n=aK
j: *_i32(a,uint32(l4))=1
aL=0
aM=base.B2i32(l3!=aL)
aN=n& -4
W=g+aN
if l3==aL{goto k
}
if aN==0{E=g
o=l2
O=aM
goto b
}
aO=l2+l3<<2
t=g
X=l2
l:aP= -1
a8=int32(*_u8(a,uint32(t+1)))
a9=int32(*_u8(a,uint32(t)))
aQ=a8<<16|a9<<24
ba=int32(*_u8(a,uint32(t+3)))
bb=int32(*_u8(a,uint32(t+2)))
aR=aQ|(ba|bb<<8)
if 4294965248<=uint32(aR-57344){goto m
}
aS=aR
n:if 1114112<=uint32(aQ){goto o
}
aT=aS
p: *_i32(a,uint32(X))=aT
aU=4
D=X+aU
aV=base.B2i32(uint32(D)<uint32(aO))
N=t+aU
if uint32(W)<=uint32(N){E=N
o=D
O=aV
goto b
}
if uint32(D)<uint32(aO){t=N
X=D
goto l
}
E=N
o=D
O=aV
b:if E!=W{b=E
c=o
d=g
e=n
goto a
}
aW=0
if O&base.B2i32(n&3!=aW)==aW{goto q
}
*_i32(a,uint32(o))= -1
b=g+n
c=o+4
d=g
e=n
a: *_i32(a,uint32(l0))=b
*_i32(a,uint32(l1))=d+e-b
return(c-l2)>>2
h:ak=0
al=base.B2i32(l3!=ak)
i= *_i32(a,uint32(l0))
r= *_i32(a,uint32(l1))
am=r& -4
R=i+am
if l3==ak{goto r
}
if am==0{y=i
k=l2
I=al
goto c
}
an=l2+l3<<2
w=i
S=l2
s:ao= -1
a2=int32(*_u8(a,uint32(w+3)))
a3=int32(*_u8(a,uint32(w+2)))
ap=a2<<24|a3<<16
a4=int32(*_u16(a,uint32(w)))
aq=ap|a4
if 4294965248<=uint32(aq-57344){goto t
}
ar=aq
u:if 1114112<=uint32(ap){goto v
}
as=ar
w: *_i32(a,uint32(S))=as
at=4
x=S+at
au=base.B2i32(uint32(x)<uint32(an))
H=w+at
if uint32(R)<=uint32(H){y=H
k=x
I=au
goto c
}
if uint32(x)<uint32(an){w=H
S=x
goto s
}
y=H
k=x
I=au
c:if y!=R{b=y
c=k
d=i
e=r
goto a
}
av=0
if I&base.B2i32(r&3!=av)==av{goto x
}
*_i32(a,uint32(k))= -1
b=i+r
c=k+4
d=i
e=r
goto a
g:Y=0
Z=base.B2i32(l3!=Y)
h= *_i32(a,uint32(l0))
p= *_i32(a,uint32(l1))
aa=p& -4
P=h+aa
if l3==Y{goto y
}
if aa==0{v=h
j=l2
G=Z
goto d
}
ab=l2+l3<<2
q=h
Q=l2
z:ac= -1
aY=int32(*_u8(a,uint32(q+1)))
aZ=int32(*_u8(a,uint32(q)))
ad=aY<<16|aZ<<24
a0=int32(*_u8(a,uint32(q+3)))
a1=int32(*_u8(a,uint32(q+2)))
ae=ad|(a0|a1<<8)
if 4294965248<=uint32(ae-57344){goto A
}
af=ae
B:if 1114112<=uint32(ad){goto C
}
ag=af
D: *_i32(a,uint32(Q))=ag
ah=4
u=Q+ah
ai=base.B2i32(uint32(u)<uint32(ab))
F=q+ah
if uint32(P)<=uint32(F){v=F
j=u
G=ai
goto d
}
if uint32(u)<uint32(ab){q=F
Q=u
goto z
}
v=F
j=u
G=ai
d:if v!=P{b=v
c=j
d=h
e=p
goto a
}
aj=0
if G&base.B2i32(p&3!=aj)==aj{goto E
}
*_i32(a,uint32(j))= -1
b=h+p
c=j+4
d=h
e=p
goto a
y:v=h
j=l2
G=Z
goto d
A:af=ac
goto B
C:ag=ac
goto D
E:b=P
c=j
d=h
e=p
goto a
r:y=i
k=l2
I=al
goto c
t:ar=ao
goto u
v:as=ao
goto w
x:b=R
c=k
d=i
e=r
goto a
f:g=J
n=s
goto j
i:if ax!= -131072{goto f
}
*_i32(a,uint32(l0))=f
*_i32(a,uint32(l4))=2
z=s-4
*_i32(a,uint32(l1))=z
ay=0
az=base.B2i32(l3!=ay)
aA=z& -4
U=f+aA
if l3==ay{goto F
}
if aA==0{C=f
l=l2
L=az
goto e
}
aB=l2+l3<<2
A=f
V=l2
G:aC= -1
a5=int32(*_u8(a,uint32(A+3)))
a6=int32(*_u8(a,uint32(A+2)))
aD=a5<<24|a6<<16
a7=int32(*_u16(a,uint32(A)))
aE=aD|a7
if 4294965248<=uint32(aE-57344){goto H
}
aF=aE
I:if 1114112<=uint32(aD){goto J
}
aG=aF
K: *_i32(a,uint32(V))=aG
aH=4
B=V+aH
aI=base.B2i32(uint32(B)<uint32(aB))
K=A+aH
if uint32(U)<=uint32(K){C=K
l=B
L=aI
goto e
}
if uint32(B)<uint32(aB){A=K
V=B
goto G
}
C=K
l=B
L=aI
e:if C!=U{b=C
c=l
d=f
e=z
goto a
}
aJ=0
if L&base.B2i32(s&3!=aJ)==aJ{goto L
}
*_i32(a,uint32(l))= -1
b=s+J
c=l+4
d=f
e=z
goto a
F:C=f
l=l2
L=az
goto e
H:aF=aC
goto I
J:aG=aC
goto K
L:b=U
c=l
d=f
e=z
goto a
k:E=g
o=l2
O=aM
goto b
m:aS=aP
goto n
o:aT=aP
goto p
q:b=W
c=o
d=g
e=n
goto a
}
func Fn4838(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,ak,c,al,G,am,v,H,w,an,I,J,j,x,ao,K int32
var ap,aq,n,o,p,q,ar,y,z,L,N,as,at,O,P,au int32
var av,aw,Q,ax,R,ay,e,az,S,T,aA,aB,d,f,aC,U int32
var b,A,V,aD,B,W,g,r,k,s,X,aE,Y,aF,Z,aG int32
var aH,aa,ab,C,D,ac,ad,aI,aJ,ae,t,h,aK,u,af,aL int32
var aM,aN,aO,l,ag,ah,E,ai,aP,F,aj,aQ,aR int32
var aS,aT int64
_,_=aL,aN
i=0
ak=m.G0
c=ak-16
m.G0=c
*_i64(a,uint32(c)+8)=0
al= *_i32(a,uint32(l0)+28)
if al!=3{goto m
}
v=l0+48
H=7
w=9
an=int32(*_u8(a,uint32(l0)+56))
if an!=H{goto n
}
I=l0- -64
J=int32(*_u8(a,uint32(l0)+72))
if J!=7{goto o
}
j=I
p:x=l0+80
ao=int32(*_u8(a,uint32(l0)+88))
if ao==4{goto q
}
K=3
ap=Fn11526(m,x,c+8,K)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if ap!=0{goto f
}
n=w
o=K
p=x
q=0
c:Fn11503(m,n,o,0,q,p)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
b:m.G0=c+16
return
f:y= *_i32(a,uint32(l0)+16)
z=y-16
L= *_i32(a,uint32(z))
if L==0{goto r
}
if L!=0{}
at= *_i32(a,uint32(v))
O= *_i32(a,uint32(at)+24)
if O==0{goto s
}
if j==0{goto g
}
av= *_i32(a,uint32(j))
aw= *_i32(a,uint32(av)+24)
if O==aw{goto g
}
Q=0
Fn10898(m,Q,2,8825118,Q)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
m:G=3
Fn11502(m,G,G)
a=m.M
am=m.ExcPending
if am==0{n=1
o=i
p=i
q=i
goto c
}
a:return
n:n=w
o=1
p=v
q=6
goto c
o:if J==1{j=0
goto p
}
n=w
o=2
p=I
q=H
goto c
q:aS= *_i64(a,uint32(x))
*_i64(a,uint32(c)+8)=aS
goto f
r:N=0
Fn13876(m,N,9058008,N)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto b
s:P=0
Fn10898(m,P,2,8394943,P)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
g:aT= *_i64(a,uint32(c)+8)
if aT<0{goto t
}
e=Fn4839(m,v,c+4)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if e==0{goto u
}
S=0
if j==S{d=S
goto h
}
T=Fn4839(m,j,c)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if T!=0{d=T
goto h
}
Fn11415(m,e)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
t:R=0
Fn10898(m,R,2,8698702,R)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
u: *_i32(a,uint32(l1)+8)=2
goto b
h:f= *_i32(a,uint32(c)+4)
aC= *_i32(a,uint32(c)+8)
U=38
b= *_i32(a,uint32(z))
if b==0{u=U
goto d
}
if e==0{u=U
goto d
}
A= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=6
V=Fn36481(m,b)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
switch V{case 0,15,21,22,23,24,25,32,42:goto v
default:u=V
}
d:l=u
i:ag=y-4
*_i32(a,uint32(ag))=0
*_i32(a,uint32(y-8))=l
if uint32(l)<33{goto w
}
x:ah= *_i32(a,uint32(z))
E=0
if ah==E{F=E
goto j
}
ai= *_i32(a,uint32(ah)+540)
if ai==0{F=E
goto j
}
aP= *_i32(a,uint32(ai)+24)
F=aP
j: *_i32(a,uint32(ag))=F
aj=2
y:Fn11415(m,e)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if d!=0{goto z
}
k: *_i32(a,uint32(l1)+8)=aj
goto b
l:if uint32(A)<=6{goto A
}
aN=Fn36456(m,b,38,9401321,8527193,39)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
l=h
goto i
v:B=38
if b==0{t=B
goto e
}
if e==0{t=B
goto e
}
if f==0{t=B
goto e
}
W= *_i32(a,uint32(b)+488)
if W!=0{goto B
}
C:g=Fn38022(m,f<<3+12)
a=m.M
if g==0{h=17
goto D
}
*_i32(a,uint32(g)+8)=aC
*_i32(a,uint32(g)+4)=f
*_i32(a,uint32(b)+488)=g
if f!=1{goto E
}
D=i
F:ac=g+12+D<<3
ad=D<<2
aI= *_i32(a,uint32(e+ad))
*_i32(a,uint32(ac))=aI
if d!=0{goto G
}
ae=0
H: *_i32(a,uint32(ac)+4)=ae
I:t=0
e:h=t
D:if 43<=uint32(h){goto l
}
if base.I32_wrap_i64(int64(base.Ui64(int64(4402406522881))>>(uint(base.I64_extend_i32_u(h))%64)))&1==0{goto l
}
aK=int32(*_u8(a,uint32(h)+uint32(_consts[51])))
u=aK
goto d
B:Fn38023(m,W)
a=m.M
*_i32(a,uint32(b)+488)=0
goto C
E:r=e
k=g
s=d
X=i
J:aE= *_i32(a,uint32(r))
*_i32(a,uint32(k+12))=aE
Y=k+16
if d!=0{goto K
}
Z=0
L: *_i32(a,uint32(Y))=Z
aG= *_i32(a,uint32(r+4))
*_i32(a,uint32(k+20))=aG
if d!=0{goto M
}
aa=0
N: *_i32(a,uint32(k+24))=aa
ab=8
C=X+2
if f&-2!=C{r=r+ab
k=Y
s=s+ab
X=C
goto J
}
if f&1==0{goto I
}
D=C
goto F
K:aF= *_i32(a,uint32(s))
Z=aF
goto L
M:aH= *_i32(a,uint32(s+4))
aa=aH
goto N
G:aJ= *_i32(a,uint32(d+ad))
ae=aJ
goto H
A:af=int32(1)<<(uint(A)%32)
if af&89==0{goto O
}
P: *_i32(a,uint32(b)+4)=A
aL=Fn36481(m,b)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
l=h
goto i
O: *_u8(a,uint32(b)+456)=uint8(base.B2i32(af&6==0))
goto P
w:if base.I32_wrap_i64(int64(base.Ui64(int64(4318068737))>>(uint(base.I64_extend_i32_u(l))%64)))&1!=0{aj=3
goto y
}
goto x
z:Fn11415(m,d)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
goto k
goto k
}
func Fn5263(m*base.Module,l0 int32){a:=m.M
var at,d,au,av,z,aw,q,ax,k,A,ay,b,B,C,D,E int32
var az,g,aA,F,aB,aC,aD,aE,G,H,aF,aG,I,aH,r,aI int32
var h,J,c,K,L,N,O,aJ,i,aK,aL,P,aM,aN,aO,aP int32
var Q,R,S,s,T,t,l,U,u,e,aQ,v,aR,w,V,W int32
var X,aS,aT,Y,aU,aV,Z,aa,aW,ab,ac,aX,aY,aZ,ad,a0 int32
var n,a1,ae,o,a2,p,af,ag,ah,a3,x,ai,aj,j,y,f int32
var ak,a4,a5,al,am,an,a6,ao,ap,aq int32
var ar,a7,as int64
_,_=aS,a4
at= *(*int32)(unsafe.Add(a,_consts[52]))
d= *_i32(a,uint32(at)+116)
au= *_i32(a,uint32(d)+184)
if au==0{goto c
}
av= *_i32(a,uint32(d)+176)
z= *(*int32)(unsafe.Add(a,_consts[60]))
aw= *_i32(a,uint32(z)+20)
q= *_i32(a,uint32(d)+180)
Fn13270(m,z,aw+q,0)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if q==0{goto c
}
k=av
A=q<<5
e:ay= *_i32(a,uint32(k))
b= *(*int32)(unsafe.Add(a,_consts[60]))
B= *_i32(a,uint32(b)+20)
C=1
*_i32(a,uint32(b)+20)=B+C
D= *_i32(a,uint32(k+24))
E=B<<5
az= *_i32(a,uint32(b)+16)
g=E+az
*_i32(a,uint32(g)+8)=13
*_i32(a,uint32(g))=ay
*_i32(a,uint32(g)+24)=D
ar= *_i64(a,uint32(D)+8)
*_i64(a,uint32(g)+16)=ar
aA= *_i32(a,uint32(b)+12)
F=(aA|base.I32_wrap_i64(ar))<<2
aB= *_i32(a,uint32(b)+16)
aC= *_i32(a,uint32(F+aB))
*_i32(a,uint32(g)+12)=aC
aD= *_i32(a,uint32(b)+16)
*_i32(a,uint32(aD+F))=E
aE= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=aE+C
G=32
H=A-G
if H!=0{k=k+G
A=H
goto e
}
c:aF= *_i32(a,uint32(d)+240)
if aF==0{goto d
}
aG= *_i32(a,uint32(d)+232)
I= *(*int32)(unsafe.Add(a,_consts[61]))
aH= *_i32(a,uint32(I)+20)
r= *_i32(a,uint32(d)+236)
Fn13270(m,I,aH+r,0)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if r==0{goto d
}
h=aG
J=r<<5
f:c= *(*int32)(unsafe.Add(a,_consts[61]))
K= *_i32(a,uint32(c)+20)
L=1
*_i32(a,uint32(c)+20)=K+L
N= *_i32(a,uint32(h+24))
a7= *_i64(a,uint32(h))
O=K<<5
aJ= *_i32(a,uint32(c)+16)
i=O+aJ
aK= *_i32(a,uint32(h+8))
*_i32(a,uint32(i)+8)=aK
*_i64(a,uint32(i))=a7
*_i32(a,uint32(i)+24)=N
as= *_i64(a,uint32(N)+8)
*_i64(a,uint32(i)+16)=as
aL= *_i32(a,uint32(c)+12)
P=(aL|base.I32_wrap_i64(as))<<2
aM= *_i32(a,uint32(c)+16)
aN= *_i32(a,uint32(P+aM))
*_i32(a,uint32(i)+12)=aN
aO= *_i32(a,uint32(c)+16)
*_i32(a,uint32(aO+P))=O
aP= *_i32(a,uint32(c)+24)
*_i32(a,uint32(c)+24)=aP+L
Q=32
R=J-Q
if R!=0{h=h+Q
J=R
goto f
}
d:S= *(*int32)(unsafe.Add(a,_consts[52]))
s= *_i32(a,uint32(S)+68)
T= *(*int32)(unsafe.Add(a,_consts[53]))
t= *_i32(a,uint32(S)+72)
l= *(*int32)(unsafe.Add(a,_consts[54]))
if base.B2i32(T==t)&base.B2i32(l==s)!=0{goto g
}
*(*int32)(unsafe.Add(a,_consts[54]))=s
*(*int32)(unsafe.Add(a,_consts[53]))=t
U= -4096
u=s&U+4096
*(*int32)(unsafe.Add(a,_consts[62]))=u
e=(t+4095)&U
aQ= *(*int32)(unsafe.Add(a,_consts[58]))
if e!=aQ{goto h
}
aS=28088924
aT= *(*int32)(unsafe.Add(a,_consts[59]))
Y=Fn11469(m,aT,(e+u)<<2)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[59]))=Y
aV= *(*int32)(unsafe.Add(a,_consts[58]))
Z=aV
aa=Y
i:aW= *(*int32)(unsafe.Add(a,_consts[54]))
ab=(aW-l)<<2
if ab!=0{goto j
}
k:aX= *(*int32)(unsafe.Add(a,_consts[59]))
aY= *(*int32)(unsafe.Add(a,_consts[58]))
*(*int32)(unsafe.Add(a,_consts[63]))=aX+aY<<2-1
aZ= *(*int32)(unsafe.Add(a,_consts[53]))
ad=aZ
l:if ad==l0{goto b
}
a0= *(*int32)(unsafe.Add(a,_consts[55]))
n=a0<<2
a1= *(*int32)(unsafe.Add(a,_consts[53]))
ae=n*(a1-l0)
*(*int32)(unsafe.Add(a,_consts[56]))=ae
o=Fn11413(m,ae)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[57]))=o
p= *(*int32)(unsafe.Add(a,_consts[53]))
if uint32(p)<=uint32(l0){goto b
}
af=1
ag=l0+af
ah= *(*int32)(unsafe.Add(a,_consts[58]))
if(p-l0)&af!=0{goto m
}
ai=l0
aj=o
n:if ag==p{goto b
}
j=ai
y=aj
o:f=2
ak=ah<<(uint(f)%32)
a4=28088924
a5= *(*int32)(unsafe.Add(a,_consts[59]))
al= -1
am=1073737728
an=4095
*_i32(a,uint32(ak+a5+(j^al)&am<<(uint(f)%32)+j&an<<(uint(f)%32)))=y
a6= *(*int32)(unsafe.Add(a,_consts[59]))
ao=j+1
ap=y+n
*_i32(a,uint32(a6+ak+(ao^al)&am<<(uint(f)%32)+ao&an<<(uint(f)%32)))=ap
aq=j+f
if p!=aq{j=aq
y=ap+n
goto o
}
b:return
a:return
g:ad=T
goto l
h:v=Fn11413(m,(e+u)<<2)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
w= *(*int32)(unsafe.Add(a,_consts[59]))
if w!=0{goto p
}
q: *(*int32)(unsafe.Add(a,_consts[58]))=e
*(*int32)(unsafe.Add(a,_consts[59]))=v
Z=e
aa=v
goto i
p:V= *(*int32)(unsafe.Add(a,_consts[58]))
W=(V+l)<<2
if W!=0{goto r
}
s:Fn38023(m,w)
a=m.M
goto q
r:X=2
base.MemoryCopy(m,v+e<<(uint(X)%32)-V<<(uint(X)%32),w,W)
goto s
j:ac=2
base.MemoryFill(m,aa+Z<<(uint(ac)%32)+l<<(uint(ac)%32),int32(0),ab)
goto k
m:a3= *(*int32)(unsafe.Add(a,_consts[59]))
x=2
*_i32(a,uint32(a3+ah<<(uint(x)%32)+(l0^-1)&1073737728<<(uint(x)%32)+l0&4095<<(uint(x)%32)))=o
ai=ag
aj=o+n
goto n
}
func Fn6366(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var p,aq,b,ar,as,C,at,D,E,d,q,F,r,s,au,G int32
var H,t,av,aw,I,J,ax,K,L,N,e,c,u,ay,az,O int32
var aA,P,Q,v,R,h,S,aB,T,aC,aD,w,i,aE,U,V int32
var aF,aG,x,f,g,aH,W,X,aI,y,aJ,Y,Z,aa,ab,ac int32
var aK,ad,ae,af,ag,ah,ai,aL,aj,z,ak,al,am,an,aM,aN int32
var aO,aP,aQ,aR,aS,ao,aT,aU,aV,A,aW,aX,aY,aZ,a0,a1 int32
var a2,a3,a4,a5,a6,a7,ap,a8,a9,j,k,l,n,ba,o int32
var B,bb,bc,bd,be,bf,bg int64
p=0
aq=m.G0
b=aq-80
m.G0=b
B=0
*_i64(a,uint32(b)+72)=B
*_i64(a,uint32(b)+64)=B
*_i32(a,uint32(b)+56)=p
*_i64(a,uint32(b)+48)=B
ar=Fn37997(m,l2)
a=m.M
switch ar-6{case 0:goto l
case 1,2,4,6,9:goto m
case 3:E=34
goto h
case 5:goto n
case 7,10:goto o
case 8:goto p
default:}
d=2
c:q=d&1
F=q|4
r= *_i32(a,uint32(l0)+28)
s=q+3
if base.B2i32(uint32(s)<=uint32(r))&base.B2i32(uint32(r)<=uint32(F))==0{goto q
}
if q==0{goto r
}
H=48
t=l0+H
av=int32(*_u8(a,uint32(l0)+56))
if av==6{goto s
}
I=1
J=Fn11520(m,t,I)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if J==0{P=t
Q=I
goto t
}
K=J
u:L=H
N=K
e=2
v:c=l0+L
u=c+16
ay=int32(*_u8(a,uint32(c)+24))
if ay==6{goto w
}
O=Fn11520(m,u,e)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if O!=0{v=O
goto i
}
P=u
Q=e
t:j=P
k=Q
l=4
n=9
d:Fn11503(m,n,k,0,l,j)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
o= -1
e:m.G0=b+80
return o
h:d=E
goto c
n:at=Fn37998(m,l2,9295373,11)
a=m.M
if at!=0{goto x
}
D=31
y:E=D
goto h
m:base.Wasm_trap_unreachable()
for{}
p:d=16
goto c
o:d=18
goto c
l:as=Fn37998(m,l2,9305456,6)
a=m.M
if as!=0{goto z
}
C=30
A:d=C
goto c
z:C=66
goto A
x:D=16
goto y
q:Fn11502(m,s,F)
a=m.M
au=m.ExcPending
if au==0{G=0
j=G
k=p
l=G
n=1
goto d
}
a:return 0
i:R=32
h=c+R
S=d&R
if S!=0{goto B
}
x=e+2
f=h
g=c+48
j:if uint32(r)<=uint32(x){goto C
}
aH=int32(*_u8(a,uint32(c)+72))
if aH!=1{goto D
}
W=0
E:X=W
F:Fn6365(m,b+16,X,d)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
y=int32(*_u8(a,uint32(b)+18))
if y!=1{goto f
}
aJ=int32(*_u8(a,uint32(f)+8))
if aJ!=6{goto b
}
Y= *_i32(a,uint32(f))
Z= *_i32(a,uint32(Y)+16)
if 1<uint32(Z){goto G
}
if Z!=1{goto b
}
aa=45
ab=43
H:ac=int32(*_u8(a,uint32(Y)+20))
if base.B2i32(ab!=ac)&base.B2i32(ac!=aa)!=0{goto b
}
aK=int32(*_u8(a,uint32(g)+8))
if aK!=6{goto b
}
ad= *_i32(a,uint32(g))
ae= *_i32(a,uint32(ad)+16)
if 1<uint32(ae){goto I
}
if ae!=1{goto b
}
af=45
ag=43
J:ah=int32(*_u8(a,uint32(ad)+20))
if ag==ah{goto f
}
if ah==af{goto f
}
b:ai=0
Fn10898(m,ai,2,9580306,ai)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
o= -1
goto e
r:L=32
N=p
e=1
goto v
s:aw= *_i32(a,uint32(t))
K=aw
goto u
w:az= *_i32(a,uint32(u))
v=az
goto i
k:w=c+48
i=e+2
aE=int32(*_u8(a,uint32(c)+56))
if aE==4{goto K
}
V=0
aF=Fn11526(m,w,b- -64,i)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if aF==0{goto L
}
x=i
f=V
g=0
goto j
B:aB=int32(*_u8(a,uint32(c)+40))
if aB==4{goto M
}
T=e+1
aC=Fn11526(m,h,b+72,T)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if aC!=0{goto k
}
j=h
k=T
l=0
n=9
goto d
M:bb= *_i64(a,uint32(h))
*_i64(a,uint32(b)+72)=bb
goto k
K:bc= *_i64(a,uint32(w))
*_i64(a,uint32(b)+64)=bc
U=0
x=i
f=U
g=U
goto j
L:j=w
k=i
l=V
n=9
goto d
C:X=0
goto F
D:W=c- -64
goto E
f:aj=0
z=int32(*_u8(a,uint32(b)+16))
ak=int32(*_u8(a,uint32(b)+17))
al=int32(*_u8(a,uint32(b)+19))
am=int32(*_u8(a,uint32(b)+24))
if am!=0{goto N
}
an=aj
O:aM=Fn37997(m,l2)
a=m.M
Fn6483(m,b+48,z+(ak+(y+s)+al)+an,l2,aM)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if d&1==0{goto P
}
Fn6526(m,b+48,N,l1,l5)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
Fn6526(m,b+48,v,l1,b+14)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if l5==0{A=aj
goto g
}
aR=int32(*_u16(a,uint32(l5)))
aS=int32(*_u16(a,uint32(b)+14))
if aR==aS{A=1
goto g
}
ao=0
Fn10898(m,ao,2,8476256,ao)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aU= *_i32(a,uint32(b)+48)
Fn11415(m,aU)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
o= -1
goto e
G:aa=40
ab=91
goto H
I:af=40
ag=91
goto J
N:an=3
goto O
g:if S!=0{goto Q
}
Fn6523(m,b+48,f,0)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
Fn6523(m,b+48,g,0)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
R:if ak!=0{goto S
}
T:if y!=0{goto U
}
V:if al!=0{goto W
}
X:if am!=0{goto Y
}
Z:if z!=0{goto aa
}
ab:if A!=0{goto ac
}
ad:if z!=0{goto ae
}
ap=0
af: *_i32(a,uint32(l6))=ap
a8= *_i32(a,uint32(b)+52)
*_i32(a,uint32(l4))=a8
a9= *_i32(a,uint32(b)+48)
*_i32(a,uint32(l3))=a9
o=0
goto e
P:Fn6526(m,b+48,v,l1,b+14)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
A=base.B2i32(l5!=0)
goto g
Q:bd= *_i64(a,uint32(b)+72)
Fn6521(m,b+48,bd)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
be= *_i64(a,uint32(b)+64)
Fn6521(m,b+48,be)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
goto R
S:Fn6484(m,b+48,9295684,7)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
goto T
U:Fn6484(m,b+48,9174705,5)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
goto V
W:Fn6484(m,b+48,9179105,3)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
goto X
Y:Fn6484(m,b+48,9193385,5)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
bf= *_i64(a,uint32(b)+32)
Fn6521(m,b+48,bf)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
bg= *_i64(a,uint32(b)+40)
Fn6521(m,b+48,bg)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
goto Z
aa:Fn6484(m,b+48,9220026,10)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
goto ab
ac:a7=int32(*_u16(a,uint32(b)+14))
*_u16(a,uint32(l5))=uint16(a7)
goto ad
ae:ap= -559038242
goto af
}
func Fn7464(m*base.Module,l0 int32,l1 int32){a:=m.M
var bo,bp,bq,b,br,bs,bt,g,W,X,u,Y,Z,H,bu,bv int32
var v,aa,ab,I,ac,bw,bx,by,ad,bz,bA,w,x,ae,bB,bC int32
var af,bD,ag,ah,s,bE,J,ai,aj,bF,ak,K,bG,l,bH,bI int32
var bJ,bK,al,y,bL,bM,t,bN,am,bO,bP,bQ,an,ao,ap,L int32
var aq,bR,n,bS,bT,bU,h,bV,bW,j,bX,ar,N,bY,as,z int32
var O,bZ,at,b0,b1,au,A,av,b2,o,p,aw,b3,P,ax,ay int32
var b4,az,b5,aA,aB,aC,B,aD,C,aE,aF,aG,aH,aI,aJ,c int32
var d,aK,aL,aM,aN,aO,aP,aQ,aR,aS,Q,b6,b7,b8,b9,aT int32
var ca,aU,cb,cc,i,cd,ce,k,cf,aV,R,cg,aW,D,S,ch int32
var aX,ci,cj,aY,E,aZ,ck,q,r,a0,cl,T,a1,a2,cm,a3 int32
var cn,a4,a5,a6,F,a7,G,a8,a9,ba,bb,bc,bd,e,f,be int32
var bf,bg,bh,bi,bj,bk,bl,bm,U,co,cp,cq,cr,cs,ct,cu int32
var V,bn,cv,cw,cx int32
var cy,cz,cA,cB,cC,cD,cE,cF,cG,cH,cI,cJ,cK,cL,cM,cN int64
var cO,cP,cQ,cR int64
_=cr
bo=m.G0
bp=m.G4
if bo-bp<65536{goto k
}
bq=m.G0
b=bq-48
m.G0=b
br= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+20)=b+24
*_i32(a,uint32(b)+16)=b+28
bs=Fn11538(m,br,8635180,b+16)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if bs== -1{goto b
}
g= *_i32(a,uint32(l0)+16)
W=g-44
X= *_i32(a,uint32(W))
if X==3{goto b
}
u=g-72
Y= *_i32(a,uint32(u))
if Y!=0{goto l
}
m:H=0
Fn13876(m,H,9022258,H)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
bv= *_i32(a,uint32(W))
v=bv
aa=H
n:if v!=0{goto o
}
w=aa
p:if w==0{goto b
}
x=g-60
ae= *_i32(a,uint32(x))
if ae==0{goto q
}
ag=ae
r: *_i32(a,uint32(ag)+4)=w
ah=g-68
s=Fn15432(m,w)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
if s==0{goto s
}
J=s
ai= -1
t:aj=ai+1
bF= *_i32(a,uint32(J))
if bF!=0{J=J+4
ai=aj
goto t
}
ak=aj
u:K= *_i32(a,uint32(x))
*_i32(a,uint32(K)+60)=ak
*_i32(a,uint32(K)+56)=s
bG= *_i32(a,uint32(b)+28)
l=Fn16251(m,bG,K)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if s!=0{goto v
}
w:if l==0{goto x
}
al= *_i32(a,uint32(l))
if al!=1{goto y
}
t= *_i32(a,uint32(l)+4)
if t!=0{goto z
}
*_i32(a,uint32(l1)+8)=7
*_i32(a,uint32(l1))=23707240
g:Fn16142(m,l)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
b:m.G0=b+48
return
k:base.Wasm_trap_unreachable()
for{}
a:return
l:Z= *_i32(a,uint32(Y))
if Z!=0{v=X
aa=Z
goto n
}
goto m
o:ab= *_i32(a,uint32(u))
if ab!=0{goto A
}
B:ac=0
Fn13876(m,ac,9022258,ac)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
goto b
C:if uint32(v)<=3{goto D
}
ad=I
E:bz=Fn7461(m,u,ad,0)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
w=bz
goto p
A:I= *_i32(a,uint32(ab))
if I!=0{goto C
}
goto B
D:bx=int32(*_u8(a,uint32(v)+uint32(_consts[64])))
by= *_i32(a,uint32(I+bx))
ad=by
goto E
q:bB= *_i32(a,uint32(g-68))
bC= *_i32(a,uint32(bB))
af=Fn16179(m,bC)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
*_i32(a,uint32(x))=af
ag=af
goto r
s:ak=0
goto u
v:bI= *(*int32)(unsafe.Add(a,_consts[65]))
m.T0[bI].(func(*base.Module,int32))(m,s)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
bK= *_i32(a,uint32(x))
*_i64(a,uint32(bK)+56)=0
goto w
x: *_i32(a,uint32(l1)+8)=2
goto b
y:switch al-2{case 0:y=8787396
goto c
case 1:goto F
case 2:goto G
default:}
y=9055252
c: *_i32(a,uint32(b))=y
Fn10898(m,0,2,9054551,b)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
Fn16142(m,l)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
G:y=8850815
goto c
F:y=8680183
goto c
h:Fn16142(m,l)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
Fn13803(m,l1)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
*_i32(a,uint32(l1)+8)=1
goto b
z:bN= *_i32(a,uint32(t))
am=Fn13257(m,bN)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=am
bP=Fn13264(m,am)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
if bP!=0{goto h
}
an= *_i32(a,uint32(t))
if an<=0{goto g
}
ao=g-8
ap=an
L=0
aq=0
H:bR= *_i32(a,uint32(t)+8)
n= *_i32(a,uint32(bR+L))
bS= *_i32(a,uint32(n)+4)
switch bS-1{case 0,6,7:goto I
case 1:goto J
case 2:goto K
default:V=ap
}
L:bn=aq+1
if bn<V{ap=V
L=L+4
aq=bn
goto H
}
goto g
d:cq= *_i32(a,uint32(l1))
cr=Fn13301(m,cq,b+32)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
ct= *(*int32)(unsafe.Add(a,_consts[9]))
if ct!=0{goto h
}
cu= *_i32(a,uint32(t))
V=cu
goto L
I:cc= *_i32(a,uint32(ao))
i= *_i32(a,uint32(g)+16)
cd= *_i32(a,uint32(i)+24)
ce= *_i32(a,uint32(i)+16)
k=Fn11462(m,(cd-int32(uint32(ce^-1)>>30)&1)<<4+120)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
aV=72
base.MemoryFill(m,k,int32(0),aV)
*_i32(a,uint32(k)+64)=cc
R=k+aV
Fn13598(m,R,i)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
aW=0
*_i32(a,uint32(R)+24)=aW
D= *_i32(a,uint32(i)+24)
if D==aW{goto e
}
S=k+104
ch=int32(*_u8(a,uint32(i)+19))
if ch&2==0{goto i
}
aX= *_i32(a,uint32(i)+216)
if aX==0{goto i
}
ci= *(*int32)(unsafe.Add(a,_consts[63]))
cj= *_i32(a,uint32(ci+aX))
aY=cj
M:E= *_i32(a,uint32(aY))
aZ=E+D<<4
ck=int32(*_u8(a,uint32(i)))
if ck!=1{goto N
}
a6=D&3
if a6!=0{goto O
}
bc=S
bd=E
P:if uint32((D-1)&268435455)<3{goto e
}
e=bc
f=bd
Q:cK= *_i64(a,uint32(f)+8)
*_i64(a,uint32(e)+8)=cK
cL= *_i64(a,uint32(f))
*_i64(a,uint32(e))=cL
be=24
cM= *_i64(a,uint32(f+be))
*_i64(a,uint32(e+be))=cM
bf=16
cN= *_i64(a,uint32(f+bf))
*_i64(a,uint32(e+bf))=cN
bg=40
cO= *_i64(a,uint32(f+bg))
*_i64(a,uint32(e+bg))=cO
bh=32
cP= *_i64(a,uint32(f+bh))
*_i64(a,uint32(e+bh))=cP
bi=48
cQ= *_i64(a,uint32(f+bi))
*_i64(a,uint32(e+bi))=cQ
bj=56
cR= *_i64(a,uint32(f+bj))
*_i64(a,uint32(e+bj))=cR
bk= -64
bl=f-bk
if bl!=aZ{e=e-bk
f=bl
goto Q
}
e:bm=0
*_i32(a,uint32(k)+28)=bm
U= *_i32(a,uint32(ah))
*_i32(a,uint32(k)+4)=U
co= *_i32(a,uint32(U)+20)
*_i32(a,uint32(U)+20)=co+1
Fn443(m,k,n,bm)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
*_i32(a,uint32(b)+40)=776
*_i32(a,uint32(b)+32)=R
goto d
J:b8= *_i32(a,uint32(n)+20)
b9= *_i32(a,uint32(n)+8)
aT= *_i32(a,uint32(n)+36)
if aT!=0{goto R
}
aU=0
S:Fn7465(m,u,b8,b+32,3,b9,aU,0)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
goto d
K:bT= *_i32(a,uint32(n)+20)
bU= *_i32(a,uint32(ao))
h= *_i32(a,uint32(g)+16)
bV= *_i32(a,uint32(h)+24)
bW= *_i32(a,uint32(h)+16)
j=Fn11462(m,(bV-int32(uint32(bW^-1)>>30)&1)<<4+120)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
ar=72
base.MemoryFill(m,j,int32(0),ar)
*_i32(a,uint32(j)+64)=bU
N=j+ar
Fn13598(m,N,h)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
as=0
*_i32(a,uint32(N)+24)=as
z= *_i32(a,uint32(h)+24)
if z==as{goto f
}
O=j+104
bZ=int32(*_u8(a,uint32(h)+19))
if bZ&2==0{goto j
}
at= *_i32(a,uint32(h)+216)
if at==0{goto j
}
b0= *(*int32)(unsafe.Add(a,_consts[63]))
b1= *_i32(a,uint32(b0+at))
au=b1
T:A= *_i32(a,uint32(au))
av=A+z<<4
b2=int32(*_u8(a,uint32(h)))
if b2!=1{goto U
}
aC=z&3
if aC!=0{goto V
}
aI=O
aJ=A
W:if uint32((z-1)&268435455)<3{goto f
}
c=aI
d=aJ
X:cA= *_i64(a,uint32(d)+8)
*_i64(a,uint32(c)+8)=cA
cB= *_i64(a,uint32(d))
*_i64(a,uint32(c))=cB
aK=24
cC= *_i64(a,uint32(d+aK))
*_i64(a,uint32(c+aK))=cC
aL=16
cD= *_i64(a,uint32(d+aL))
*_i64(a,uint32(c+aL))=cD
aM=40
cE= *_i64(a,uint32(d+aM))
*_i64(a,uint32(c+aM))=cE
aN=32
cF= *_i64(a,uint32(d+aN))
*_i64(a,uint32(c+aN))=cF
aO=48
cG= *_i64(a,uint32(d+aO))
*_i64(a,uint32(c+aO))=cG
aP=56
cH= *_i64(a,uint32(d+aP))
*_i64(a,uint32(c+aP))=cH
aQ= -64
aR=d-aQ
if aR!=av{c=c-aQ
d=aR
goto X
}
f:aS=0
*_i32(a,uint32(j)+28)=aS
Q= *_i32(a,uint32(ah))
*_i32(a,uint32(j)+4)=Q
b6= *_i32(a,uint32(Q)+20)
*_i32(a,uint32(Q)+20)=b6+1
Fn443(m,j,bT,aS)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
*_i32(a,uint32(b)+40)=776
*_i32(a,uint32(b)+32)=N
goto d
j:au=h+32
goto T
U:o=O
p=A
Y:aw=4
b3= *_i32(a,uint32(p+aw))
P= *_i32(a,uint32(p))
ax=8
ay= *_i32(a,uint32(p+ax))
*_i32(a,uint32(o+ax))=ay
*_i32(a,uint32(o+aw))=b3
*_i32(a,uint32(o))=P
if ay&65280!=0{goto Z
}
aa:az=12
b5= *_i32(a,uint32(p+az))
*_i32(a,uint32(o+az))=b5
aA=16
aB=p+aA
if aB!=av{o=o+aA
p=aB
goto Y
}
goto f
Z:b4= *_i32(a,uint32(P))
*_i32(a,uint32(P))=b4+1
goto aa
V:B=O
aD=aC
C=A
ab:cy= *_i64(a,uint32(C)+8)
*_i64(a,uint32(B)+8)=cy
cz= *_i64(a,uint32(C))
*_i64(a,uint32(B))=cz
aE=16
aF=B+aE
aG=C+aE
aH=aD-1
if aH!=0{B=aF
aD=aH
C=aG
goto ab
}
aI=aF
aJ=aG
goto W
R:ca= *_i32(a,uint32(aT)+8)
aU=ca
goto S
i:aY=i+32
goto M
N:q=S
r=E
ac:a0=4
cl= *_i32(a,uint32(r+a0))
T= *_i32(a,uint32(r))
a1=8
a2= *_i32(a,uint32(r+a1))
*_i32(a,uint32(q+a1))=a2
*_i32(a,uint32(q+a0))=cl
*_i32(a,uint32(q))=T
if a2&65280!=0{goto ad
}
ae:a3=12
cn= *_i32(a,uint32(r+a3))
*_i32(a,uint32(q+a3))=cn
a4=16
a5=r+a4
if a5!=aZ{q=q+a4
r=a5
goto ac
}
goto e
ad:cm= *_i32(a,uint32(T))
*_i32(a,uint32(T))=cm+1
goto ae
O:F=S
a7=a6
G=E
af:cI= *_i64(a,uint32(G)+8)
*_i64(a,uint32(F)+8)=cI
cJ= *_i64(a,uint32(G))
*_i64(a,uint32(F))=cJ
a8=16
a9=F+a8
ba=G+a8
bb=a7-1
if bb!=0{F=a9
a7=bb
G=ba
goto af
}
bc=a9
bd=ba
goto P
}
func Fn8844(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var V,g,aG,b,s,W,aH,aI,aJ,aK,h,X,x,Y,Z,aL int32
var aM,e,y,d,c,aN,aO,aP,aQ,aR,aS,aT,z,aU,A,aV int32
var B,aW,aX,aY,i,aa,C,j,k,t,ab,l,n,aZ,a0,a1 int32
var a2,ac,ad,a3,D,E,F,ae,af,ag,ah,f,a4,a5,a6,a7 int32
var ai,G,aj,ak,al,u,a8,a9,ba,bb,am,H,an,I,bc,J int32
var bd,be,ao,bf,K,ap,aq,o,ar,p,L,bg,bh,bi,as,bj int32
var at,au,bk,bl,bm,av,bn,q,aw,v,N,ax,O,bo,P,bp int32
var bq,ay,br,Q,az,aA,aB,R,bs,S,bt,T,bu,bv,bw,U int32
var aC,bx,w,aD,by,aE,bz,bA,bB,r,bC,bD,aF,bE int32
_,_,_,_,_,_,_,_=aW,a0,a5,a9,bd,bh,bp,bu
V=l2
g=l3
aG=m.G0
b=aG-16
m.G0=b
*_i64(a,uint32(b)+8)=0
s= *_i32(a,uint32(l1))
W= *_i32(a,uint32(s)+20)
if W!=0{goto i
}
j:if l5!=0{goto k
}
R= *_i32(a,uint32(b)+8)
if R==0{goto l
}
bs= *_i32(a,uint32(R)+16)
S=bs+1
bt= *_i32(a,uint32(b)+12)
if uint32(S)<uint32(bt){U=S
aC=R
goto m
}
T=S
n:bu=Fn13743(m,b+8,T,0)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
bw= *_i32(a,uint32(b)+8)
U=T
aC=bw
m:bx=10
*_u8(a,uint32(U+aC+19))=uint8(bx)
w=U
e:aD= *_i32(a,uint32(b)+8)
by=0
*_u8(a,uint32(aD+w)+20)=uint8(by)
*_i32(a,uint32(aD)+16)=w
aE= *_i32(a,uint32(b)+8)
bz= *_i32(a,uint32(aE)+16)
bA=Fn11217(m,l0,aE+20,bz)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
r= *_i32(a,uint32(b)+8)
if r==0{goto d
}
bC=int32(*_u8(a,uint32(r)+4))
if bC&64!=0{goto d
}
bD= *_i32(a,uint32(r))
aF=bD-1
*_i32(a,uint32(r))=aF
if aF!=0{goto d
}
Fn11415(m,r)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
d:m.G0=b+16
return bA
i:aH= *_i32(a,uint32(s)+8)
aI= *_i32(a,uint32(s)+24)
aJ= *_i32(a,uint32(s)+16)
aK=base.B2i32(l4== -1)
h=aJ
X=W
x=0
o:Y=int32(*_u8(a,uint32(h)+8))
if Y!=6{goto p
}
aM= *_i32(a,uint32(h))
e=0
y=aM
q:d=y+20
c= *_i32(a,uint32(y)+16)
aN=Fn37982(m,d,V,c)
a=m.M
if aN!=0{goto b
}
aO=Fn37982(m,d,g,c)
a=m.M
if aO!=0{goto b
}
if aK==0{goto r
}
s:aQ=Fn37982(m,d,10,c)
a=m.M
if aQ!=0{goto b
}
aR=Fn37982(m,d,13,c)
a=m.M
if aR!=0{goto b
}
aS=Fn37982(m,d,9,c)
a=m.M
if aS!=0{goto b
}
aT=Fn37982(m,d,32,c)
a=m.M
if aT==0{goto t
}
b:z= *_i32(a,uint32(b)+8)
if z==0{goto u
}
aU= *_i32(a,uint32(z)+16)
A=aU+1
aV= *_i32(a,uint32(b)+12)
if uint32(A)<uint32(aV){i=A
aa=z
goto v
}
B=A
w:aW=Fn13743(m,b+8,B,0)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
aY= *_i32(a,uint32(b)+8)
i=B
aa=aY
v: *_u8(a,uint32(i+aa+19))=uint8(g)
C= *_i32(a,uint32(b)+8)
*_i32(a,uint32(C)+16)=i
if c!=0{goto x
}
ak=i
al=C
y:u=ak+1
a8= *_i32(a,uint32(b)+12)
if uint32(a8)<=uint32(u){goto z
}
am=al
A: *_u8(a,uint32(u+am+19))=uint8(g)
o=u
f:ar= *_i32(a,uint32(b)+8)
*_i32(a,uint32(ar)+16)=o
p=x+1
if aI!=p{goto B
}
C:if e==0{q=p
goto c
}
bl=int32(*_u8(a,uint32(e)+4))
if bl&64!=0{q=p
goto c
}
bm= *_i32(a,uint32(e))
av=bm-1
*_i32(a,uint32(e))=av
if av!=0{q=p
goto c
}
Fn11415(m,e)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
q=p
c:aw=X-1
if aw!=0{h=h+(32-aH<<2&16)
X=aw
x=q
goto o
}
goto j
t:H= *_i32(a,uint32(b)+8)
if H!=0{goto D
}
J=c
E:bd=Fn13743(m,b+8,J,0)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
ao= *_i32(a,uint32(b)+8)
bf= *_i32(a,uint32(ao)+16)
K=J
ap=ao
aq=bf
F:if c==0{o=K
goto f
}
base.MemoryCopy(m,ap+aq+20,d,c)
o=K
goto f
p:if Y==0{q=x
goto c
}
Z=Fn13655(m,h)
a=m.M
aL=m.ExcPending
if aL==0{e=Z
y=Z
goto q
}
a:return 0
r:aP=Fn37982(m,d,l4,c)
a=m.M
if aP!=0{goto b
}
goto s
u:B=1
goto w
x:j=i
k=C
t=d
ab=0
G:l=int32(*_i8(a,uint32(t)))
if l4== -1{goto g
}
if l4!=l{goto g
}
ae=j
af=l
ag=k
ah=1
H:f=ae+1
a4= *_i32(a,uint32(b)+12)
if uint32(a4)<=uint32(f){goto I
}
ai=ag
J: *_u8(a,uint32(f+ai+19))=uint8(af)
G= *_i32(a,uint32(b)+8)
*_i32(a,uint32(G)+16)=f
aj=t+1
if uint32(aj)<uint32(c+d){j=f
k=G
t=aj
ab=ah
goto G
}
ak=f
al=G
goto y
g:if ab!=0{D=j
E=l
F=k
goto h
}
if g!=l{D=j
E=l
F=k
goto h
}
n=j+1
aZ= *_i32(a,uint32(b)+12)
if uint32(aZ)<=uint32(n){goto K
}
ac=k
L: *_u8(a,uint32(n+ac+19))=uint8(g)
ad= *_i32(a,uint32(b)+8)
*_i32(a,uint32(ad)+16)=n
a3=int32(*_u8(a,uint32(t)))
D=n
E=a3
F=ad
h:ae=D
af=E
ag=F
ah=0
goto H
K:a0=Fn13743(m,b+8,n,0)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
a2= *_i32(a,uint32(b)+8)
ac=a2
goto L
I:a5=Fn13743(m,b+8,f,0)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
a7= *_i32(a,uint32(b)+8)
ai=a7
goto J
z:a9=Fn13743(m,b+8,u,0)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
bb= *_i32(a,uint32(b)+8)
am=bb
goto A
D:an= *_i32(a,uint32(H)+16)
I=an+c
bc= *_i32(a,uint32(b)+12)
if uint32(I)<uint32(bc){K=I
ap=H
aq=an
goto F
}
J=I
goto E
B:L=o+1
bg= *_i32(a,uint32(b)+12)
if uint32(bg)<=uint32(L){goto M
}
at=ar
au=o
N: *_u8(a,uint32(au+at)+20)=uint8(V)
bk= *_i32(a,uint32(b)+8)
*_i32(a,uint32(bk)+16)=L
goto C
M:bh=Fn13743(m,b+8,L,0)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
as= *_i32(a,uint32(b)+8)
bj= *_i32(a,uint32(as)+16)
at=as
au=bj
goto N
k:v= *_i32(a,uint32(l5)+16)
N= *_i32(a,uint32(b)+8)
if N!=0{goto O
}
P=v
P:bp=Fn13743(m,b+8,P,0)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
ay= *_i32(a,uint32(b)+8)
br= *_i32(a,uint32(ay)+16)
Q=P
az=br
aA=ay
Q:if v==0{w=Q
goto e
}
aB=20
base.MemoryCopy(m,az+aA+aB,l5+aB,v)
w=Q
goto e
O:ax= *_i32(a,uint32(N)+16)
O=ax+v
bo= *_i32(a,uint32(b)+12)
if uint32(O)<uint32(bo){Q=O
az=ax
aA=N
goto Q
}
P=O
goto P
l:T=1
goto n
}
func Fn8892(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var ai,aj,ak,b,c,z,al,am,an,ao,q,R,A,f,d,S int32
var ap,aq,ar,B,T,C,D,as,U,at,g,au,r,V,av,aw int32
var ax,ay,E,az,aA,aB,aC,F,aD,aE,G,s,t,aF,H,W int32
var I,X,Y,aG,J,Z,K,h,e,L,aa,aH,ab,aI,aJ,aK int32
var aL,ac,N,o,aM,i,aN,u,ad,aO,aP,aQ,aR,O,aS,aT int32
var aU,aV,P,aW,aX,aY,Q,v,w,aZ,ae,j,k,a0,a1,x int32
var n,af,l,a2,y,ag,a3,a4,a5,p,a6,ah int32
ai=m.G0
aj=m.G4
if ai-aj<65536{goto l
}
ak=m.G0
b=ak-32
m.G0=b
*_i32(a,uint32(b)+28)=l3
if l3!=0{goto m
}
c=64
n: *_i32(a,uint32(b)+16)=c
if l3!=0{goto o
}
z=1
p: *_i32(a,uint32(b)+12)=z
if l6!=0{goto q
}
an=Fn11462(m,c)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
q=an
r: *_i32(a,uint32(b)+24)=q
R= *_i32(a,uint32(l0)+140)
if R==0{goto s
}
*_i32(a,uint32(b)+8)=R
A=l0+12
*_i32(a,uint32(b)+20)=A
f=c
d=q
t:S= *_i32(a,uint32(l0))
ap= *_i32(a,uint32(S))
aq=m.T0[ap].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,S,b+20,b+8,b+24,b+16)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
switch aq-1{case 0:j=8646001
k=d
goto b
case 1:goto u
case 2:ae=d
goto e
case 3:goto v
default:s=f
t=d
case 5:goto w
}
d:aF= *_i32(a,uint32(b)+8)
H=s
W=aF
I=t
x:if W!=0{f=H
d=I
goto t
}
X=H
Y=I
y: *_i32(a,uint32(l0)+140)=0
aG= *_i32(a,uint32(b)+12)
J=X
Z=aG
K=Y
z:if Z==0{x=J
n=K
goto f
}
h=J
e=K
A:L= *_i32(a,uint32(l0))
aa= *_i32(a,uint32(L))
aH= *_i32(a,uint32(b)+28)
if aH==0{goto B
}
aK=m.T0[aa].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,L,b+28,b+12,b+24,b+16)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
ac=aK
C:switch ac-1{case 0:goto D
case 1:goto E
case 2:ae=e
goto e
default:case 5:goto F
}
aY= *_i32(a,uint32(b)+28)
if aY==0{goto g
}
v=h
w=e
h:aZ= *_i32(a,uint32(b)+12)
if aZ!=0{h=v
e=w
goto A
}
x=v
n=w
f:af= *_i32(a,uint32(b)+16)
if uint32(af)<uint32(x){goto G
}
if l6!=0{goto H
}
Fn11415(m,n)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
i:a4= *_i32(a,uint32(l5))
a5= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l5))=a4+(l4-a5)
ah=0
I:m.G0=b+32
return ah
l:base.Wasm_trap_unreachable()
for{}
m:c=l4
goto n
o:z=l4
goto p
q:al=Fn11413(m,c)
a=m.M
am=m.ExcPending
if am==0{q=al
goto r
}
a:return 0
c:if l6!=0{goto J
}
Fn11415(m,p)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
K:ah= -1
goto I
g: *_i32(a,uint32(b)+12)=0
x=h
n=e
goto f
b:a0= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(b))=a0
Fn10898(m,0,2,j,b)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
p=k
goto c
e:j=8988803
k=ae
goto b
s:J=c
Z=z
K=q
goto z
j: *_i32(a,uint32(b)+24)=G
s=c
t=G
goto d
v:j=8782612
k=d
goto b
u:if f<0{goto L
}
E=f<<1
if l6!=0{goto M
}
aB=Fn11463(m,d,E)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
F=aB
N:aD= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=aD+f
aE= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=F+(aE-d)
s=E
t=F
goto d
w:B= *_i32(a,uint32(b)+28)
if B==0{s=f
t=d
goto d
}
T= *_i32(a,uint32(b)+12)
if T==0{*_i32(a,uint32(b)+8)=0
X=f
Y=d
goto y
}
C= *_i32(a,uint32(l0)+140)
if!(127<uint32(C)){D=1
*_i32(a,uint32(b)+28)=B+D
as=int32(*_u8(a,uint32(B)))
*_i32(a,uint32(l0)+140)=C+D
*_i32(a,uint32(b)+20)=A
*_u8(a,uint32(C+A))=uint8(as)
*_i32(a,uint32(b)+12)=T-D
U= *_i32(a,uint32(l0)+140)
*_i32(a,uint32(b)+8)=U
H=f
W=U
I=d
goto x
}
j=8670076
k=d
goto b
L:at= *_i32(a,uint32(b)+16)
g=Fn11121(m,l1,d,f-at,1,l6)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if g==0{p=d
goto c
}
r= *_i32(a,uint32(l2)+4)
if g!=r{goto O
}
P: *_i32(a,uint32(b)+16)=c
if l6!=0{goto Q
}
ax=Fn11462(m,c)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
G=ax
goto j
O: *_i32(a,uint32(g))=0
*_i32(a,uint32(g)+4)=r
if r!=0{goto R
}
V=l2
S: *_i32(a,uint32(V))=g
*_i32(a,uint32(g)+8)=l2
*_i32(a,uint32(l2)+4)=g
goto P
R:V=r
goto S
Q:av=Fn11413(m,c)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
G=av
goto j
M:az=Fn11469(m,d,E)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
F=az
goto N
k: *_i32(a,uint32(b)+24)=Q
v=c
w=Q
goto h
D:j=8646001
k=e
goto b
E:if h<0{goto T
}
O=h<<1
if l6!=0{goto U
}
aU=Fn11463(m,e,O)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
P=aU
V:aW= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=aW+h
aX= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=P+(aX-e)
v=O
w=P
goto h
F:N= *_i32(a,uint32(b)+28)
if N==0{goto W
}
o= *_i32(a,uint32(b)+12)
if 128<uint32(o){goto X
}
if o!=0{goto Y
}
Z: *_i32(a,uint32(l0)+140)=o
*_i32(a,uint32(b)+28)=o+N
goto g
B:ab=0
aI=m.T0[aa].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,L,ab,ab,b+24,b+16)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
ac=aI
goto C
W:j=8579917
k=e
goto b
X:j=8670076
k=e
goto b
Y:base.MemoryCopy(m,l0+12,N,o)
goto Z
T:aM= *_i32(a,uint32(b)+16)
i=Fn11121(m,l1,e,h-aM,1,l6)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if i==0{p=e
goto c
}
u= *_i32(a,uint32(l2)+4)
if i!=u{goto aa
}
ab: *_i32(a,uint32(b)+16)=c
if l6!=0{goto ac
}
aQ=Fn11462(m,c)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
Q=aQ
goto k
aa: *_i32(a,uint32(i))=0
*_i32(a,uint32(i)+4)=u
if u!=0{goto ad
}
ad=l2
ae: *_i32(a,uint32(ad))=i
*_i32(a,uint32(i)+8)=l2
*_i32(a,uint32(l2)+4)=i
goto ab
ad:ad=u
goto ae
ac:aO=Fn11413(m,c)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
Q=aO
goto k
U:aS=Fn11469(m,e,O)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
P=aS
goto V
G:l=Fn11121(m,l1,n,x-af,1,l6)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if l==0{p=n
goto c
}
y= *_i32(a,uint32(l2)+4)
if l!=y{goto af
}
ag:goto i
af: *_i32(a,uint32(l))=0
*_i32(a,uint32(l)+4)=y
if y!=0{goto ah
}
ag=l2
ai: *_i32(a,uint32(ag))=l
*_i32(a,uint32(l)+8)=l2
*_i32(a,uint32(l2)+4)=l
goto ag
ah:ag=y
goto ai
H:Fn38023(m,n)
a=m.M
goto i
J:Fn38023(m,p)
a=m.M
goto K
}
func Fn8935(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,F,b,c,G,h,i,H,j,I,J,K,L,N,O,P int32
var Q,R,S,T,d,U,V,W,X,v,k,Y,Z,w,aa,x int32
var ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,y,l,an,z int32
var ao,n,ap,aq,A,ar,as,at,au,av,aw,o,ax,s,g,ay int32
var az,aA,aB,B,aC,aD,aE,aF,aG,aH,C,aI,aJ,t,aK,u int32
var aL,p,D,f,aM,q,aN,aO,aP,aQ,aR,aS,aT,aU,E,aV int32
var r int32
_,_=aO,aS
e=0
F=m.G0
b=F-640
m.G0=b
*_i32(a,uint32(b)+636)=e
c=Fn8927(m,l0,l1,e,l4,e,b+636,e,e)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if c!=0{goto n
}
*_i32(a,uint32(b))=l1
Fn11192(m,l0,l4,l3,2,1,66,8614134,b)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
E= *_i32(a,uint32(b)+636)
if E==0{r=e
goto e
}
Fn9589(m,E)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
r=e
e:m.G0=b+640
return r
a:return 0
n:h= *_i32(a,uint32(b)+636)
i= *_i32(a,uint32(h)+24)
if i!=0{goto o
}
*_i32(a,uint32(b)+16)=l1
Fn11192(m,l0,l4,l3,2,1,19,8616039,b+16)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
Fn9589(m,h)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS=Fn11207(m,c,3)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
r=0
goto e
o:if l3&1==0{goto p
}
T= *_i32(a,uint32(i)+16)
d=Fn11472(m,i+20,T)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *_i32(a,uint32(h)+24)
W= *_i32(a,uint32(V)+16)
X=Fn37997(m,d)
a=m.M
v=Fn37984(m,d,47,X+1)
a=m.M
if v==0{l=d
goto j
}
k=v
q:Y=0
*_u8(a,uint32(k))=uint8(Y)
Z=int32(*_u8(a,uint32(d)))
if Z!=0{goto r
}
w=9440401
s: *_i32(a,uint32(b)+96)=w
Fn11224(m,c,9834760,b+96)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
x=0
*_u8(a,uint32(b)+112)=uint8(x)
ab=Fn11221(m,c,b+112,511,x)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if ab==0{goto k
}
t:ad=int32(*_u8(a,uint32(b)+112))
if 9<uint32((ad-48)&255){goto c
}
ae=int32(*_u8(a,uint32(b)+113))
if 9<uint32((ae-48)&255){goto c
}
af=int32(*_u8(a,uint32(b)+114))
if 9<uint32((af-48)&255){goto c
}
ag=int32(*_u8(a,uint32(b)+115))
if ag!=32{goto c
}
ah=Fn37981(m,b+112,0,10)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if uint32(ah-200)<100{goto u
}
k:am=Fn37997(m,d)
a=m.M
y=Fn37984(m,d,47,am+1)
a=m.M
if y!=0{k=y
goto q
}
l=d
j:an=int32(*_u8(a,uint32(d)))
if an!=0{goto v
}
z=9440401
w: *_i32(a,uint32(b)+80)=z
Fn11224(m,c,9834769,b+80)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
n=0
*_u8(a,uint32(b)+112)=uint8(n)
ap=Fn11221(m,c,b+112,511,n)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if ap==0{f=n
goto b
}
A=d+W
x:ar=int32(*_u8(a,uint32(b)+112))
if 9<uint32((ar-48)&255){goto f
}
as=int32(*_u8(a,uint32(b)+113))
if 9<uint32((as-48)&255){goto f
}
at=int32(*_u8(a,uint32(b)+114))
if 9<uint32((at-48)&255){goto f
}
au=int32(*_u8(a,uint32(b)+115))
if au==32{goto y
}
f:av=Fn11221(m,c,b+112,511,0)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if av!=0{goto x
}
f=n
b:Fn11415(m,d)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
q=f
g:Fn9589(m,h)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO=Fn11207(m,c,3)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
r=base.B2i32(uint32(q-200)<100)
goto e
p: *_i32(a,uint32(b)+32)=i
Fn11224(m,c,9835744,b+32)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
j=0
*_u8(a,uint32(b)+112)=uint8(j)
I=Fn11221(m,c,b+112,511,j)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I==0{q=j
goto g
}
z:K=int32(*_u8(a,uint32(b)+112))
if 9<uint32((K-48)&255){goto d
}
L=int32(*_u8(a,uint32(b)+113))
if 9<uint32((L-48)&255){goto d
}
N=int32(*_u8(a,uint32(b)+114))
if 9<uint32((N-48)&255){goto d
}
O=int32(*_u8(a,uint32(b)+115))
if O!=32{goto d
}
P=Fn37981(m,b+112,0,10)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
q=P
goto g
A:q=j
goto g
d:R=Fn11221(m,c,b+112,511,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R!=0{goto z
}
goto A
r:w=d
goto s
u:al=47
*_u8(a,uint32(k))=uint8(al)
l=k
goto j
c:aj=Fn11221(m,c,b+112,511,0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj!=0{goto t
}
goto k
v:z=d
goto w
y:o=Fn37981(m,b+112,0,10)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if uint32(o-300)<4294967196{f=o
goto b
}
if l==A{f=o
goto b
}
s=o
g=l
B:ay=int32(*_u8(a,uint32(g)))
if ay!=0{p=s
goto h
}
az=int32(*_u8(a,uint32(g)+1))
if az==0{p=s
goto h
}
aA=47
*_u8(a,uint32(g))=uint8(aA)
*_i32(a,uint32(b)+64)=d
Fn11224(m,c,9834769,b- -64)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
B=0
*_u8(a,uint32(b)+112)=uint8(B)
aC=Fn11221(m,c,b+112,511,B)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if aC==0{goto C
}
D:aE=int32(*_u8(a,uint32(b)+112))
if 9<uint32((aE-48)&255){goto i
}
aF=int32(*_u8(a,uint32(b)+113))
if 9<uint32((aF-48)&255){goto i
}
aG=int32(*_u8(a,uint32(b)+114))
if 9<uint32((aG-48)&255){goto i
}
aH=int32(*_u8(a,uint32(b)+115))
if aH==32{goto l
}
i:C=0
aI=Fn11221(m,c,b+112,511,C)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if aI!=0{goto D
}
u=C
m: *_i32(a,uint32(b)+48)=b+112
Fn11192(m,l0,l4,l3,2,1,26,8635152,b+48)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
f=u
goto b
E:f=p
goto b
h:D=g+1
if D!=A{s=p
g=D
goto B
}
goto E
C:u=0
goto m
l:t=Fn37981(m,b+112,0,10)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if 4294967195<uint32(t-300){p=t
goto h
}
u=t
goto m
goto l
}
func Fn8988(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var t,c,b,g,e,i,u,S,T,v,U,f,V,W,X,w int32
var Y,Z,aa,ab,ac,ad,x,ae,af,ag,ah,y,ai,aj,z,l int32
var A,ak,al,am,an,B,C,n,D,ao,ap,aq,ar,E,F,G int32
var H,h,j,as,o,p,q,at,k,au,I,av,aw,ax,J,ay int32
var az,K,aA,aB,aC,aD,aE,L,N,r,O,aF,aG,aH,aI,P int32
var Q,s,R,aJ,aK,aL,d int32
_,_,_,_=ao,av,aF,aJ
t=0
c=m.G0
b=c+ -64
m.G0=b
g=t
e=t
c:if g&1==0{goto d
}
i=0
f:u=Fn11218(m,l0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if u== -1{d=e
goto b
}
if u!=255{goto g
}
if i==0{goto d
}
*_i32(a,uint32(b)+16)=i
Fn10898(m,0,2,8664454,c+-48)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
d:v=Fn11218(m,l0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
switch v+1{case 0,218,219:d=e
goto b
default:case 193,194,195,196,198,199,200,202,203,204,206,207,208:goto h
case 225,226,227,228,229,230,231,232,233,234,235,236,237,238,239,240:goto i
case 256:goto d
}
aH=Fn11211(m,l0,c+-32,2)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
P=int32(*_u16(a,uint32(b)+32))
Q=8
if 2<=uint32(aH){goto j
}
s=0
k:if uint32(s&65535)<2{d=e
goto b
}
R=1
aJ=Fn11225(m,l0,base.I64_extend_i32_u(s)&65535-2,R)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
g=R
goto c
b:m.G0=b- -64
return d
l:Fn11415(m,j)
a=m.M
aL=m.ExcPending
if aL==0{d=e
goto b
}
a:return 0
g:i=i+1
goto f
i:if l1!=0{goto m
}
aD=Fn11211(m,l0,c+-32,2)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
L=int32(*_u16(a,uint32(b)+32))
N=8
if 2<=uint32(aD){goto n
}
r=0
o:if uint32(r&65535)<2{d=e
goto b
}
O=1
aF=Fn11225(m,l0,base.I64_extend_i32_u(r)&65535-2,O)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
g=O
goto c
h:if e==0{goto p
}
am=Fn11211(m,l0,c+-32,2)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
B=int32(*_u16(a,uint32(b)+32))
C=8
if 2<=uint32(am){goto q
}
n=0
r:if uint32(n&65535)<2{d=e
goto b
}
D=1
ao=Fn11225(m,l0,base.I64_extend_i32_u(n)&65535-2,D)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
g=D
goto c
p:f=Fn11470(m,1,24)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W=Fn11211(m,l0,c+-32,2)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
w=int32(*_u16(a,uint32(b)+32))
Y=Fn11218(m,l0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(f)+16)=Y
aa=Fn11211(m,l0,c+-32,2)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac=int32(*_u8(a,uint32(b)+33))
ad=int32(*_u8(a,uint32(b)+32))
if 2<=uint32(aa){goto s
}
x=0
t: *_i32(a,uint32(f)+4)=x
ae=Fn11211(m,l0,c+-32,2)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag=int32(*_u8(a,uint32(b)+33))
ah=int32(*_u8(a,uint32(b)+32))
if 2<=uint32(ae){goto u
}
y=0
v: *_i32(a,uint32(f))=y
ai=Fn11218(m,l0)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(f)+20)=ai
if l1==0{d=f
goto b
}
z=8
if 2<=uint32(W){goto w
}
l=0
x:if uint32(l&65535)<8{d=f
goto b
}
A=1
ak=Fn11225(m,l0,(base.I64_extend_i32_u(l)&65535+4294967288)&4294967295,A)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak==0{g=A
e=f
goto c
}
d=f
goto b
s:x=ac|ad<<8
goto t
u:y=ag|ah<<8
goto v
w:l=w<<(uint(z)%32)|int32(uint32(w)>>(uint(z)%32))
goto x
q:n=B<<(uint(C)%32)|int32(uint32(B)>>(uint(C)%32))
goto r
m:aq=Fn11211(m,l0,c+-2,2)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
E=int32(*_u16(a,uint32(b)+62))
F=8
if 2<=uint32(aq){goto y
}
G=0
z:H=G&65535
if uint32(H)<2{d=e
goto b
}
h=H-2
j=Fn11462(m,h)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
o=0
p=j
A:q=Fn11211(m,l0,p,h-o)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
k=q+o
au= *_i32(a,uint32(l0)+152)
if uint32(au)<=uint32(q){goto e
}
if k==h{goto e
}
I=0
B:if I!=h{goto l
}
*_i32(a,uint32(b))=v-224
av=Fn11088(m,c+-32,16,9091931,b)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax= *_i32(a,uint32(l1))
J=c+ -32
ay=Fn37997(m,J)
a=m.M
az=Fn13251(m,ax,J,ay)
a=m.M
if az==0{goto C
}
D:Fn11415(m,j)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
g=1
goto c
y:G=E<<(uint(F)%32)|int32(uint32(E)>>(uint(F)%32))
goto z
e:if uint32(k)<uint32(h){o=k
p=p+q
goto A
}
I=k
goto B
C:K=c+ -32
aA=Fn37997(m,K)
a=m.M
Fn11556(m,l1,K,aA,j,h)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto D
n:r=L<<(uint(N)%32)|int32(uint32(L)>>(uint(N)%32))
goto o
j:s=P<<(uint(Q)%32)|int32(uint32(P)>>(uint(Q)%32))
goto k
}
func Fn9296(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,bc,n,ad,bd,G,be,bf,ae,af,bg,f,H,bh,bi,ag int32
var ah,bj,t,I,bk,ai,bl,bm,bn,aj,bo,ak,al,bp,am,x int32
var y,bq,br,J,K,bs,bt,an,ao,b,bu,ap,bv,bw,aq,bx int32
var by,ar,as,bz,bA,at,bB,bC,L,au,av,g,c,h,bD,u int32
var d,bE,aw,N,z,bF,ax,O,P,Q,ay,az,aA,aB,bG,aC int32
var bH,aD,aE,R,A,bI,aF,i,bJ,S,T,U,aG,aH,aI,V int32
var aJ,W,B,bK,e,C,j,X,k,aK,aL,D,aM,bL,aN,Y int32
var aO,aP,aQ,aR,Z,o,aa,E,aS,bM,q,bN,aT,bO,bP,aU int32
var aV,p,v,bQ,bR,aW,bS,bT,aX,r,ab,ac,w,bU,bV,aY int32
var bW,bX,bY,aZ,bZ,a0,a1,a2,a3,a4,a5,a6,a7,a8,b0 int32
var b1,l,a9,ba,s,bb int64
F=0
bc=m.G0
n=bc-16
m.G0=n
*_i64(a,uint32(n)+8)=0
ad= *_i32(a,uint32(l0)+28)
if ad&-2!=2{goto q
}
G=l0+48
be=int32(*_u8(a,uint32(l0)+56))
if be==6{goto r
}
ae=1
af=Fn11520(m,G,ae)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if af==0{a0=G
a1=ae
goto h
}
f=af
s:H=l0- -64
bh=int32(*_u8(a,uint32(l0)+72))
if bh==6{goto t
}
ag=2
ah=Fn11520(m,H,ag)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if ah==0{a0=H
a1=ag
goto h
}
t=ah
u:if ad==2{goto e
}
I=l0+80
bk=int32(*_u8(a,uint32(l0)+88))
if bk==4{goto v
}
ai=3
bl=Fn11526(m,I,n+8,ai)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if bl!=0{goto e
}
a2=I
a3=ai
a4=0
w:a5=a2
a6=a4
a7=a3
a8=9
x:Fn11503(m,a8,a7,0,a6,a5)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
b:m.G0=n+16
return
q:Fn11502(m,2,3)
a=m.M
bd=m.ExcPending
if bd==0{a5=F
a6=F
a7=F
a8=1
goto x
}
a:return
h:a2=a0
a3=a1
a4=4
goto w
r:bf= *_i32(a,uint32(G))
f=bf
goto s
t:bi= *_i32(a,uint32(H))
t=bi
goto u
e:bn= *_i32(a,uint32(t)+16)
if bn==1{goto y
}
b=Fn13712(m,f,0)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
s= *_i64(a,uint32(n)+8)
if 0<=s{goto z
}
if s!=int64(-9223372036854775807-1){goto A
}
B:bz=int32(*_u8(a,uint32(b)+4))
if bz&64!=0{goto i
}
bA= *_i32(a,uint32(b))
at=bA-1
*_i32(a,uint32(b))=at
if at!=0{goto i
}
Fn11415(m,b)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
i:Fn11511(m,3,9526658,0)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
goto b
v:b1= *_i64(a,uint32(I))
*_i64(a,uint32(n)+8)=b1
goto e
y:l= *_i64(a,uint32(n)+8)
if 0<=l{goto C
}
if l!=int64(-9223372036854775807-1){goto D
}
E:Fn11511(m,3,9526658,0)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
goto b
j:if uint32(x)<=uint32(y){goto F
}
G: *_i32(a,uint32(l1)+8)=2
goto b
C:aj= *_i32(a,uint32(f)+16)
if!(uint64(base.I64_extend_i32_u(aj))<uint64(l)){ak=f+20
x=ak+base.I32_wrap_i64(l)
y=aj+ak-1
goto j
}
Fn11511(m,3,9526658,0)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
goto b
H:am=f+20
x=am
y=base.I32_wrap_i64(l)+(am+al)
goto j
D:al= *_i32(a,uint32(f)+16)
if uint64(0-l)<=uint64(base.I64_extend_i32_u(al)){goto H
}
goto E
F:bq=int32(*_u8(a,uint32(t)+20))
br=int32(*_i8(a,uint32(bq)+uint32(_consts[66])))
J=y
K=y-x
I:bs=int32(*_u8(a,uint32(J)))
bt=int32(*_u8(a,uint32(bs)+uint32(_consts[66])))
if br==bt{goto J
}
an=1
ao=J-an
if uint32(x)<=uint32(ao){J=ao
K=K-an
goto I
}
goto G
J: *_i32(a,uint32(l1)+8)=4
a9=0
if a9<l{goto K
}
ba=a9
L: *_i64(a,uint32(l1))=base.I64_extend_i32_s(K)+ba
goto b
K:ba=l
goto L
f:h=Fn13712(m,t,0)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
u=h+20
d= *_i32(a,uint32(h)+16)
switch d{case 0:ac=g
goto g
case 1:goto M
default:}
P=2
Q=g-c
ay=0
if ay<Q{goto N
}
az=ay
O:if uint32(az)<uint32(d){w=P
goto d
}
if base.B2i32(2<uint32(d))&base.B2i32(1024<=Q)==0{goto P
}
B=0
bK=m.G0
e=bK-1024
m.G0=e
C=d-1
if uint32(g-c)<=uint32(C){r=B
goto c
}
j=d+1
X= -1024
Q:k=X+e
*_i32(a,uint32(k+1052))=j
*_i32(a,uint32(k+1048))=j
*_i32(a,uint32(k+1044))=j
*_i32(a,uint32(k+1040))=j
*_i32(a,uint32(k+1036))=j
*_i32(a,uint32(k+1032))=j
*_i32(a,uint32(k+1028))=j
*_i32(a,uint32(k+1024))=j
aK=X+32
if aK!=0{X=aK
goto Q
}
if C<0{goto k
}
aL=d&3
if aL!=0{goto R
}
aP=d
aQ=C
S:if uint32(C)<3{goto k
}
Z=aP
aa=aQ-3
aR=Z
o=aa
T:E=u+o
aS=3
bM=int32(*_u8(a,uint32(E+aS)))
q=2
*_i32(a,uint32(e+bM<<(uint(q)%32)))=aR
bN=int32(*_u8(a,uint32(E+q)))
*_i32(a,uint32(e+bN<<(uint(q)%32)))=o+aS
aT=1
bO=int32(*_u8(a,uint32(E+aT)))
*_i32(a,uint32(e+bO<<(uint(q)%32)))=o+q
bP=int32(*_u8(a,uint32(E)))
*_i32(a,uint32(e+bP<<(uint(q)%32)))=o+aT
aU=o-4
if aU!= -4{Z=o
aa=aU
aR=Z
o=aa
goto T
}
k:aV=g-d
if uint32(aV)<uint32(c){r=B
goto c
}
p=aV
U:v=0
V:bQ=int32(*_u8(a,uint32(u+v)))
bR=int32(*_u8(a,uint32(v+p)))
if bQ!=bR{goto W
}
aW=v+1
if d!=aW{v=aW
goto V
}
r=p
c:m.G0=e+1024
ab=r
X:if ab!=0{ac=ab
goto g
}
w=2
d: *_i32(a,uint32(l1)+8)=w
bU=int32(*_u8(a,uint32(h)+4))
if bU&64!=0{goto l
}
bV= *_i32(a,uint32(h))
aY=bV-1
*_i32(a,uint32(h))=aY
if aY!=0{goto l
}
Fn11415(m,h)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
l:bX=int32(*_u8(a,uint32(b)+4))
if bX&64!=0{goto b
}
bY= *_i32(a,uint32(b))
aZ=bY-1
*_i32(a,uint32(b))=aZ
if aZ!=0{goto b
}
Fn11415(m,b)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
goto b
z:ap= *_i32(a,uint32(f)+16)
if!(uint64(base.I64_extend_i32_u(ap))<uint64(s)){ar=b+20
g=ar+ap
c=ar+base.I32_wrap_i64(s)
goto f
}
bv=int32(*_u8(a,uint32(b)+4))
if bv&64!=0{goto m
}
bw= *_i32(a,uint32(b))
aq=bw-1
*_i32(a,uint32(b))=aq
if aq!=0{goto m
}
Fn11415(m,b)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
m:Fn11511(m,3,9526658,0)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
goto b
Y:L=b+20
au=L+as
av= *_i32(a,uint32(t)+16)
if uint64(bb)<uint64(base.I64_extend_i32_u(av)){g=au
c=L
goto f
}
g=au+base.I32_wrap_i64(s)+av
c=L
goto f
A:bb=0-s
as= *_i32(a,uint32(f)+16)
if uint64(bb)<=uint64(base.I64_extend_i32_u(as)){goto Y
}
goto B
g: *_i64(a,uint32(l1))=base.I64_extend_i32_s(ac-b-20)
w=4
goto d
M:bE=int32(*_i8(a,uint32(u)))
aw=g-c
N=0
if aw==N{O=N
goto n
}
z=aw
Z:bF=int32(*_u8(a,uint32(z+(c-1))))
if bE&255!=bF{goto aa
}
O=c+z-1
n:ab=O
goto X
aa:ax=z-1
if ax!=0{z=ax
goto Z
}
O=N
goto n
N:az=Q
goto O
P:aA=1
aB=d-2
bG=int32(*_i8(a,uint32(h)+20))
aC=d-aA
bH=int32(*_u8(a,uint32(u+aC)))
aD=g-d
ab:aE=aD+(aA-c)
R=0
if aE==R{i=R
goto o
}
A=aE
ac:bI=int32(*_u8(a,uint32(A+(c-1))))
if bG&255!=bI{goto ad
}
i=c+A-1
o:if i==0{w=P
goto d
}
bJ=int32(*_u8(a,uint32(i+aC)))
if bJ==bH{goto ae
}
af:if uint32(c)<=uint32(i){aD=i-1
goto ab
}
w=P
goto d
ad:aF=A-1
if aF!=0{A=aF
goto ac
}
i=R
goto o
ae:S=0
if aB==S{W=S
goto p
}
T=h+21
U=i+1
aG=aB
ag:aH=int32(*_u8(a,uint32(T)))
aI=int32(*_u8(a,uint32(U)))
if aH==aI{goto ah
}
W=aH-aI
p:if W==0{ac=i
goto g
}
goto af
ah:V=1
aJ=aG-V
if aJ!=0{T=T+V
U=U+V
aG=aJ
goto ag
}
W=S
goto p
R:D=d
aM=aL
ai:bL=int32(*_u8(a,uint32(D+(u-1))))
*_i32(a,uint32(e+bL<<2))=D
aN=1
Y=D-aN
aO=aM-aN
if aO!=0{D=Y
aM=aO
goto ai
}
aP=Y
aQ=Y-1
goto S
aj:r=B
goto c
W:if d==v{goto ak
}
if c==p{r=B
goto c
}
bS=int32(*_u8(a,uint32(p-1)))
bT= *_i32(a,uint32(e+bS<<2))
aX=p-bT
if uint32(c)<=uint32(aX){p=aX
goto U
}
goto aj
ak:r=p
goto c
}
func Fn9477(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var aL,c,aa,ab,ac,aM,ad,ae,af,ag,ah,ai,aj,ak,d,p int32
var q,r,s,t,u,v,w,al,x,e,f,b,y,z,A,B int32
var C,D,E,F,G,H,I,J,K,L,N,O,i,aN,aO,P int32
var am,Q,an,j,R,n,S,k,T,ao,U,g,V,o,W,ap int32
var X,h,Y,l,Z,aP,aQ,aq,ar,as,at,au,av,aw,ax,ay int32
var az,aA,aB,aC,aD,aE,aF,aG,aH,aI,aJ,aK int32
aL=m.G0
c=aL-256
m.G0=c
aa= *_i32(a,uint32(l2)+32)
ab=aa+l1
*_i32(a,uint32(l2)+32)=ab
ac=int32(uint32(l1)>>2)
if uint32(ab)<uint32(aa){aM= *_i32(a,uint32(l2)+36)
*_i32(a,uint32(l2)+36)=aM+1
}else{}
ad= *_i32(a,uint32(l2)+28)
ae= *_i32(a,uint32(l2)+24)
af= *_i32(a,uint32(l2)+20)
ag= *_i32(a,uint32(l2)+16)
ah= *_i32(a,uint32(l2)+12)
ai= *_i32(a,uint32(l2)+8)
aj= *_i32(a,uint32(l2)+4)
ak= *_i32(a,uint32(l2))
if ac!=0{d=l0
p=ad
q=ae
r=af
s=ag
t=ah
u=ai
v=aj
w=ak
al=ac
for{x= *_i32(a,uint32(d))
e=16
f= -16711936
b=8
*_i32(a,uint32(c))=int32(uint32((x^base.I32_rotr(x,e))&f)>>(uint(b)%32))^base.I32_rotr(x,b)
y= *_i32(a,uint32(d)+4)
*_i32(a,uint32(c)+4)=int32(uint32((y^base.I32_rotr(y,e))&f)>>(uint(b)%32))^base.I32_rotr(y,b)
z= *_i32(a,uint32(d)+8)
*_i32(a,uint32(c)+8)=int32(uint32((z^base.I32_rotr(z,e))&f)>>(uint(b)%32))^base.I32_rotr(z,b)
A= *_i32(a,uint32(d)+12)
*_i32(a,uint32(c)+12)=int32(uint32((A^base.I32_rotr(A,e))&f)>>(uint(b)%32))^base.I32_rotr(A,b)
B= *_i32(a,uint32(d)+16)
*_i32(a,uint32(c)+16)=int32(uint32((B^base.I32_rotr(B,e))&f)>>(uint(b)%32))^base.I32_rotr(B,b)
C= *_i32(a,uint32(d)+20)
*_i32(a,uint32(c)+20)=int32(uint32((C^base.I32_rotr(C,e))&f)>>(uint(b)%32))^base.I32_rotr(C,b)
D= *_i32(a,uint32(d)+24)
*_i32(a,uint32(c)+24)=int32(uint32((D^base.I32_rotr(D,e))&f)>>(uint(b)%32))^base.I32_rotr(D,b)
E= *_i32(a,uint32(d)+28)
*_i32(a,uint32(c)+28)=int32(uint32((E^base.I32_rotr(E,e))&f)>>(uint(b)%32))^base.I32_rotr(E,b)
F= *_i32(a,uint32(d)+32)
*_i32(a,uint32(c)+32)=int32(uint32((F^base.I32_rotr(F,e))&f)>>(uint(b)%32))^base.I32_rotr(F,b)
G= *_i32(a,uint32(d)+36)
*_i32(a,uint32(c)+36)=int32(uint32((G^base.I32_rotr(G,e))&f)>>(uint(b)%32))^base.I32_rotr(G,b)
H= *_i32(a,uint32(d)+40)
*_i32(a,uint32(c)+40)=int32(uint32((H^base.I32_rotr(H,e))&f)>>(uint(b)%32))^base.I32_rotr(H,b)
I= *_i32(a,uint32(d)+44)
*_i32(a,uint32(c)+44)=int32(uint32((I^base.I32_rotr(I,e))&f)>>(uint(b)%32))^base.I32_rotr(I,b)
J= *_i32(a,uint32(d)+48)
*_i32(a,uint32(c)+48)=int32(uint32((J^base.I32_rotr(J,e))&f)>>(uint(b)%32))^base.I32_rotr(J,b)
K= *_i32(a,uint32(d)+52)
*_i32(a,uint32(c)+52)=int32(uint32((K^base.I32_rotr(K,e))&f)>>(uint(b)%32))^base.I32_rotr(K,b)
L= *_i32(a,uint32(d)+56)
*_i32(a,uint32(c)+56)=int32(uint32((L^base.I32_rotr(L,e))&f)>>(uint(b)%32))^base.I32_rotr(L,b)
N= *_i32(a,uint32(d)+60)
*_i32(a,uint32(c)+60)=int32(uint32((N^base.I32_rotr(N,e))&f)>>(uint(b)%32))^base.I32_rotr(N,b)
O=0
for{i=c+O
aN= *_i32(a,uint32(i))
aO= *_i32(a,uint32(i+36))
P= *_i32(a,uint32(i+56))
am=4
Q= *_i32(a,uint32(i+am))
*_i32(a,uint32(i- -64))=aN+(aO+(base.I32_rotl(P,int32(15))^base.I32_rotl(P,int32(13))^int32(uint32(P)>>10)))+(base.I32_rotl(Q,int32(25))^base.I32_rotl(Q,int32(14))^int32(uint32(Q)>>3))
an=O+am
if an!=192{O=an
continue
}
break
break
}
R=v
S=r
T=u
U=t
V=s
W=0
X=p
Y=w
Z=q
j=R
n=S
k=T
ao=U
g=V
o=W
ap=X
h=Y
l=Z
for{aP= *_i32(a,uint32(c+o))
aQ= *_i32(a,uint32(o)+uint32(_consts[67]))
aq=aP+(aQ+(ap+(l^(l^n)&g)+(base.I32_rotl(g,int32(26))^base.I32_rotl(g,int32(21))^base.I32_rotl(g,int32(7)))))
ar=aq+(base.I32_rotl(h,int32(30))^base.I32_rotl(h,int32(19))^base.I32_rotl(h,int32(10))+(h&(j^k)^j&k))
as=aq+ao
at=o+4
if at!=256{R=h
S=g
T=j
U=k
V=as
W=at
X=l
Y=ar
Z=n
j=R
n=S
k=T
ao=U
g=V
o=W
ap=X
h=Y
l=Z
continue
}
break
break
}
au=p+l
av=q+n
aw=g+r
ax=as+s
ay=k+t
az=j+u
aA=h+v
aB=w+ar
aC=al-16
if aC!=0{d=d- -64
p=au
q=av
r=aw
s=ax
t=ay
u=az
v=aA
w=aB
al=aC
continue
}
break
break
}
aD=au
aE=av
aF=aw
aG=ax
aH=ay
aI=az
aJ=aA
aK=aB
}else{aD=ad
aE=ae
aF=af
aG=ag
aH=ah
aI=ai
aJ=aj
aK=ak
}
*_i32(a,uint32(l2)+28)=aD
*_i32(a,uint32(l2)+24)=aE
*_i32(a,uint32(l2)+20)=aF
*_i32(a,uint32(l2)+16)=aG
*_i32(a,uint32(l2)+12)=aH
*_i32(a,uint32(l2)+8)=aI
*_i32(a,uint32(l2)+4)=aJ
*_i32(a,uint32(l2))=aK
m.G0=c+256
return
}
func Fn9479(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ay,ac,s,az,aA,t,aB,aC,aD,aE,aF,aG,aH,aI,aJ,aK int64
var aL,aM,aN,aO,aP,aQ,bu,aR,aS,aT,aU,aV,aW,aX,aY,ad int64
var ae,af,ag,ah,ai,aj,ak,u,b,c,d,e,f,g,h,v int64
var w,x,y,z,A,B,C,D,E,F,G,H,I,J,bv,bw int64
var al,am,V,an,Z,ao,W,ap,aZ,aq,T,ar,a0,as,U,at int64
var X,au,bx,by,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba,bb,bc int64
var bd,be,bf,bg,bh,bi,bj,K,k,l,n,o,p,q,r,L int64
var N,O,P,Q,R,S int64
var av,aa,bk,bl,bm,bn,bz,i,bo,j,bp,aw,Y,bq,br,ab int32
var ax,bs,bt int32
ay= *_i64(a,uint32(l0)+64)
ac= *_i64(a,uint32(l0)+80)
s=ay+ac
*_i64(a,uint32(l0)+64)=s
az= *_i64(a,uint32(l0)+72)
if uint64(s)<uint64(ay){aA=az+1
*_i64(a,uint32(l0)+72)=aA
t=aA
}else{t=az
}
av=l0+88
if 111<uint64(ac){aa=240
}else{aa=112
}
bk=base.I32_wrap_i64(ac)
bl=aa-bk
if bl!=0{base.MemoryCopy(m,av+bk,int32(23622912),bl)
}else{}
bm=av+aa
aB=37
aC=65280
aD=21
aE=16711680
aF=5
aG=4278190080
aH=11
aI=1095216660480
aJ=27
aK=280375465082880
aL=43
aM=71776119061217280
*_i64(a,uint32(bm+8))=int64(uint64(s)>>53)&255|(int64(uint64(s)>>(uint(aB)%64))&aC|(int64(uint64(s)>>(uint(aD)%64))&aE|(int64(uint64(s)>>(uint(aF)%64))&aG|(s<<(uint(aH)%64)&aI|(s<<(uint(aJ)%64)&aK|(s<<(uint(aL)%64)&aM|s<<59))))))
aN=t<<3
aO=56
*_i64(a,uint32(bm))=int64(uint64(t)>>(uint(aB)%64))&aC|(int64(uint64(t)>>(uint(aD)%64))&aE|(int64(uint64(t)>>(uint(aF)%64))&aG|(t<<(uint(aH)%64)&aI|(t<<(uint(aJ)%64)&aK|(t<<(uint(aL)%64)&aM|(aN|int64(uint64(s)>>61))<<(uint(aO)%64))))))|int64(uint64(aN)>>(uint(aO)%64))
bn=aa+16
bz=m.G0
i=bz-640
m.G0=i
aP= *_i64(a,uint32(l0)+64)
aQ=aP+base.I64_extend_i32_u(bn)
*_i64(a,uint32(l0)+64)=aQ
bo=int32(uint32(bn)>>3)
if uint64(aQ)<uint64(aP){bu= *_i64(a,uint32(l0)+72)
*_i64(a,uint32(l0)+72)=bu+1
}else{}
aR= *_i64(a,uint32(l0)+56)
aS= *_i64(a,uint32(l0)+48)
aT= *_i64(a,uint32(l0)+40)
aU= *_i64(a,uint32(l0)+32)
aV= *_i64(a,uint32(l0)+24)
aW= *_i64(a,uint32(l0)+16)
aX= *_i64(a,uint32(l0)+8)
aY= *_i64(a,uint32(l0))
if bo!=0{j=av
ad=aR
ae=aS
af=aT
ag=aU
ah=aV
ai=aW
aj=aX
ak=aY
bp=bo
for{u= *_i64(a,uint32(j))
b=56
c=65280
d=40
e=16711680
f=24
g=4278190080
h=8
*_i64(a,uint32(i))=u<<(uint(b)%64)|u&c<<(uint(d)%64)|(u&e<<(uint(f)%64)|u&g<<(uint(h)%64))|(int64(uint64(u)>>(uint(h)%64))&g|int64(uint64(u)>>(uint(f)%64))&e|(int64(uint64(u)>>(uint(d)%64))&c|int64(uint64(u)>>(uint(b)%64))))
v= *_i64(a,uint32(j)+8)
*_i64(a,uint32(i)+8)=v<<(uint(b)%64)|v&c<<(uint(d)%64)|(v&e<<(uint(f)%64)|v&g<<(uint(h)%64))|(int64(uint64(v)>>(uint(h)%64))&g|int64(uint64(v)>>(uint(f)%64))&e|(int64(uint64(v)>>(uint(d)%64))&c|int64(uint64(v)>>(uint(b)%64))))
w= *_i64(a,uint32(j)+16)
*_i64(a,uint32(i)+16)=w<<(uint(b)%64)|w&c<<(uint(d)%64)|(w&e<<(uint(f)%64)|w&g<<(uint(h)%64))|(int64(uint64(w)>>(uint(h)%64))&g|int64(uint64(w)>>(uint(f)%64))&e|(int64(uint64(w)>>(uint(d)%64))&c|int64(uint64(w)>>(uint(b)%64))))
x= *_i64(a,uint32(j)+24)
*_i64(a,uint32(i)+24)=x<<(uint(b)%64)|x&c<<(uint(d)%64)|(x&e<<(uint(f)%64)|x&g<<(uint(h)%64))|(int64(uint64(x)>>(uint(h)%64))&g|int64(uint64(x)>>(uint(f)%64))&e|(int64(uint64(x)>>(uint(d)%64))&c|int64(uint64(x)>>(uint(b)%64))))
y= *_i64(a,uint32(j)+32)
*_i64(a,uint32(i)+32)=y<<(uint(b)%64)|y&c<<(uint(d)%64)|(y&e<<(uint(f)%64)|y&g<<(uint(h)%64))|(int64(uint64(y)>>(uint(h)%64))&g|int64(uint64(y)>>(uint(f)%64))&e|(int64(uint64(y)>>(uint(d)%64))&c|int64(uint64(y)>>(uint(b)%64))))
z= *_i64(a,uint32(j)+40)
*_i64(a,uint32(i)+40)=z<<(uint(b)%64)|z&c<<(uint(d)%64)|(z&e<<(uint(f)%64)|z&g<<(uint(h)%64))|(int64(uint64(z)>>(uint(h)%64))&g|int64(uint64(z)>>(uint(f)%64))&e|(int64(uint64(z)>>(uint(d)%64))&c|int64(uint64(z)>>(uint(b)%64))))
A= *_i64(a,uint32(j)+48)
*_i64(a,uint32(i)+48)=A<<(uint(b)%64)|A&c<<(uint(d)%64)|(A&e<<(uint(f)%64)|A&g<<(uint(h)%64))|(int64(uint64(A)>>(uint(h)%64))&g|int64(uint64(A)>>(uint(f)%64))&e|(int64(uint64(A)>>(uint(d)%64))&c|int64(uint64(A)>>(uint(b)%64))))
B= *_i64(a,uint32(j)+56)
*_i64(a,uint32(i)+56)=B<<(uint(b)%64)|B&c<<(uint(d)%64)|(B&e<<(uint(f)%64)|B&g<<(uint(h)%64))|(int64(uint64(B)>>(uint(h)%64))&g|int64(uint64(B)>>(uint(f)%64))&e|(int64(uint64(B)>>(uint(d)%64))&c|int64(uint64(B)>>(uint(b)%64))))
C= *_i64(a,uint32(j)+64)
*_i64(a,uint32(i)+64)=C<<(uint(b)%64)|C&c<<(uint(d)%64)|(C&e<<(uint(f)%64)|C&g<<(uint(h)%64))|(int64(uint64(C)>>(uint(h)%64))&g|int64(uint64(C)>>(uint(f)%64))&e|(int64(uint64(C)>>(uint(d)%64))&c|int64(uint64(C)>>(uint(b)%64))))
D= *_i64(a,uint32(j)+72)
*_i64(a,uint32(i)+72)=D<<(uint(b)%64)|D&c<<(uint(d)%64)|(D&e<<(uint(f)%64)|D&g<<(uint(h)%64))|(int64(uint64(D)>>(uint(h)%64))&g|int64(uint64(D)>>(uint(f)%64))&e|(int64(uint64(D)>>(uint(d)%64))&c|int64(uint64(D)>>(uint(b)%64))))
E= *_i64(a,uint32(j)+80)
*_i64(a,uint32(i)+80)=E<<(uint(b)%64)|E&c<<(uint(d)%64)|(E&e<<(uint(f)%64)|E&g<<(uint(h)%64))|(int64(uint64(E)>>(uint(h)%64))&g|int64(uint64(E)>>(uint(f)%64))&e|(int64(uint64(E)>>(uint(d)%64))&c|int64(uint64(E)>>(uint(b)%64))))
F= *_i64(a,uint32(j)+88)
*_i64(a,uint32(i)+88)=F<<(uint(b)%64)|F&c<<(uint(d)%64)|(F&e<<(uint(f)%64)|F&g<<(uint(h)%64))|(int64(uint64(F)>>(uint(h)%64))&g|int64(uint64(F)>>(uint(f)%64))&e|(int64(uint64(F)>>(uint(d)%64))&c|int64(uint64(F)>>(uint(b)%64))))
G= *_i64(a,uint32(j)+96)
*_i64(a,uint32(i)+96)=G<<(uint(b)%64)|G&c<<(uint(d)%64)|(G&e<<(uint(f)%64)|G&g<<(uint(h)%64))|(int64(uint64(G)>>(uint(h)%64))&g|int64(uint64(G)>>(uint(f)%64))&e|(int64(uint64(G)>>(uint(d)%64))&c|int64(uint64(G)>>(uint(b)%64))))
H= *_i64(a,uint32(j)+104)
*_i64(a,uint32(i)+104)=H<<(uint(b)%64)|H&c<<(uint(d)%64)|(H&e<<(uint(f)%64)|H&g<<(uint(h)%64))|(int64(uint64(H)>>(uint(h)%64))&g|int64(uint64(H)>>(uint(f)%64))&e|(int64(uint64(H)>>(uint(d)%64))&c|int64(uint64(H)>>(uint(b)%64))))
I= *_i64(a,uint32(j)+112)
*_i64(a,uint32(i)+112)=I<<(uint(b)%64)|I&c<<(uint(d)%64)|(I&e<<(uint(f)%64)|I&g<<(uint(h)%64))|(int64(uint64(I)>>(uint(h)%64))&g|int64(uint64(I)>>(uint(f)%64))&e|(int64(uint64(I)>>(uint(d)%64))&c|int64(uint64(I)>>(uint(b)%64))))
J= *_i64(a,uint32(j)+120)
*_i64(a,uint32(i)+120)=J<<(uint(b)%64)|J&c<<(uint(d)%64)|(J&e<<(uint(f)%64)|J&g<<(uint(h)%64))|(int64(uint64(J)>>(uint(h)%64))&g|int64(uint64(J)>>(uint(f)%64))&e|(int64(uint64(J)>>(uint(d)%64))&c|int64(uint64(J)>>(uint(b)%64))))
aw=0
for{Y=i+aw
bv= *_i64(a,uint32(Y))
bw= *_i64(a,uint32(Y+72))
al= *_i64(a,uint32(Y+112))
bq=8
am= *_i64(a,uint32(Y+bq))
*_i64(a,uint32(Y+128))=bv+(bw+(base.I64_rotl(al,int64(45))^base.I64_rotl(al,int64(3))^int64(uint64(al)>>6)))+(base.I64_rotl(am,int64(63))^base.I64_rotl(am,int64(56))^int64(uint64(am)>>7))
br=aw+bq
if br!=512{aw=br
continue
}
break
break
}
ax=0
an=aj
ao=af
ap=ai
aq=ah
ar=ag
as=ad
at=ak
au=ae
ab=ax
V=an
Z=ao
W=ap
aZ=aq
T=ar
a0=as
U=at
X=au
for{bx= *_i64(a,uint32(ab+i))
by= *_i64(a,uint32(ab)+uint32(_consts[68]))
a1=bx+(by+(a0+(X^(X^Z)&T)+(base.I64_rotl(T,int64(50))^base.I64_rotl(T,int64(46))^base.I64_rotl(T,int64(23)))))
a2=a1+(base.I64_rotl(U,int64(36))^base.I64_rotl(U,int64(30))^base.I64_rotl(U,int64(25))+(U&(V^W)^V&W))
a3=a1+aZ
bs=ab+8
if bs!=640{ax=bs
an=U
ao=T
ap=V
aq=W
ar=a3
as=X
at=a2
au=Z
ab=ax
V=an
Z=ao
W=ap
aZ=aq
T=ar
a0=as
U=at
X=au
continue
}
break
break
}
a4=ad+X
a5=ae+Z
a6=T+af
a7=a3+ag
a8=W+ah
a9=V+ai
ba=U+aj
bb=ak+a2
bt=bp-16
if bt!=0{j=j+128
ad=a4
ae=a5
af=a6
ag=a7
ah=a8
ai=a9
aj=ba
ak=bb
bp=bt
continue
}
break
break
}
bc=a4
bd=a5
be=a6
bf=a7
bg=a8
bh=a9
bi=ba
bj=bb
}else{bc=aR
bd=aS
be=aT
bf=aU
bg=aV
bh=aW
bi=aX
bj=aY
}
*_i64(a,uint32(l0)+56)=bc
*_i64(a,uint32(l0)+48)=bd
*_i64(a,uint32(l0)+40)=be
*_i64(a,uint32(l0)+32)=bf
*_i64(a,uint32(l0)+24)=bg
*_i64(a,uint32(l0)+16)=bh
*_i64(a,uint32(l0)+8)=bi
*_i64(a,uint32(l0))=bj
m.G0=i+640
K= *_i64(a,uint32(l0))
k=56
l=65280
n=40
o=16711680
p=24
q=4278190080
r=8
*_i64(a,uint32(l1))=K<<(uint(k)%64)|K&l<<(uint(n)%64)|(K&o<<(uint(p)%64)|K&q<<(uint(r)%64))|(int64(uint64(K)>>(uint(r)%64))&q|int64(uint64(K)>>(uint(p)%64))&o|(int64(uint64(K)>>(uint(n)%64))&l|int64(uint64(K)>>(uint(k)%64))))
L= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(l1)+8)=L<<(uint(k)%64)|L&l<<(uint(n)%64)|(L&o<<(uint(p)%64)|L&q<<(uint(r)%64))|(int64(uint64(L)>>(uint(r)%64))&q|int64(uint64(L)>>(uint(p)%64))&o|(int64(uint64(L)>>(uint(n)%64))&l|int64(uint64(L)>>(uint(k)%64))))
N= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(l1)+16)=N<<(uint(k)%64)|N&l<<(uint(n)%64)|(N&o<<(uint(p)%64)|N&q<<(uint(r)%64))|(int64(uint64(N)>>(uint(r)%64))&q|int64(uint64(N)>>(uint(p)%64))&o|(int64(uint64(N)>>(uint(n)%64))&l|int64(uint64(N)>>(uint(k)%64))))
O= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(l1)+24)=O<<(uint(k)%64)|O&l<<(uint(n)%64)|(O&o<<(uint(p)%64)|O&q<<(uint(r)%64))|(int64(uint64(O)>>(uint(r)%64))&q|int64(uint64(O)>>(uint(p)%64))&o|(int64(uint64(O)>>(uint(n)%64))&l|int64(uint64(O)>>(uint(k)%64))))
P= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(l1)+32)=P<<(uint(k)%64)|P&l<<(uint(n)%64)|(P&o<<(uint(p)%64)|P&q<<(uint(r)%64))|(int64(uint64(P)>>(uint(r)%64))&q|int64(uint64(P)>>(uint(p)%64))&o|(int64(uint64(P)>>(uint(n)%64))&l|int64(uint64(P)>>(uint(k)%64))))
Q= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(l1)+40)=Q<<(uint(k)%64)|Q&l<<(uint(n)%64)|(Q&o<<(uint(p)%64)|Q&q<<(uint(r)%64))|(int64(uint64(Q)>>(uint(r)%64))&q|int64(uint64(Q)>>(uint(p)%64))&o|(int64(uint64(Q)>>(uint(n)%64))&l|int64(uint64(Q)>>(uint(k)%64))))
R= *_i64(a,uint32(l0)+48)
*_i64(a,uint32(l1)+48)=R<<(uint(k)%64)|R&l<<(uint(n)%64)|(R&o<<(uint(p)%64)|R&q<<(uint(r)%64))|(int64(uint64(R)>>(uint(r)%64))&q|int64(uint64(R)>>(uint(p)%64))&o|(int64(uint64(R)>>(uint(n)%64))&l|int64(uint64(R)>>(uint(k)%64))))
S= *_i64(a,uint32(l0)+56)
*_i64(a,uint32(l1)+56)=S<<(uint(k)%64)|S&l<<(uint(n)%64)|(S&o<<(uint(p)%64)|S&q<<(uint(r)%64))|(int64(uint64(S)>>(uint(r)%64))&q|int64(uint64(S)>>(uint(p)%64))&o|(int64(uint64(S)>>(uint(n)%64))&l|int64(uint64(S)>>(uint(k)%64))))
return l1
}
func Fn10067(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ca,c,aS,aT,aU,b,aV,h,cb,ae,aW,aX,i,cc,af,aY int32
var d,aZ,j,cd,ag,a0,a1,ce,ah,C,cf,D,T,cg,a2,ch int32
var ai,a3,e,a4,ci,aj,E,cj,F,U,ck,a5,cl,ak,a6,f int32
var a7,cm,al,G,cn,H,V,co,a8,cp,am,a9,g,ba,cq,an int32
var I,cr,J,W,cs,bb,ct,ao,bc,k,cu,cv,cw,cx,cy,cz int32
var ap,cA,cB,bd,l,cC,aq,be,cD,X,cE,bf,bg,bh,cF,ar int32
var K,cG,bi,n,cH,as,bj,bk,o,cI,at,bl,bm,cJ,bn,p int32
var cK,au,bo,bp,q,cL,av,bq,cM,aw,cN,cO,br,r,cP,ax int32
var bs,Y,Z,bt,ay,cQ,az,bu,aA,aB,cR,bv,cS,bw,L,aa int32
var cT,aC,N,cU,bx,s,cV,aD,by,aE,ab,cW,cX,aF,O,cY int32
var bz,t,cZ,aG,bA,c0,P,u,c1,c2,aH,Q,c3,bB,v,c4 int32
var aI,bC,c5,c6,aJ,w,c7,c8,aK,R,c9,bD,x,da,aL,bE int32
var bF,db,dc,dd,de,bG,bH,bI,df,dg,ac,dh,bJ,di,S,bK int32
var bL,y,bM,bN,aM,dj,bO,bP,bQ,z,bR,bS,aN,dk,bT,bU int32
var bV,A,bW,bX,aO,dl,bY,ad,bZ,b0,B,b1,b2,aP,dm,b3 int32
var b4,dn,do int32
var aQ,b5,b6,b7,b8,dp,dq,dr,b9,aR int64
_=cx
ca=m.G0
c=ca-32
m.G0=c
aS=1
switch l1-aS{case 0:goto x
case 1:aT=0
aU=aS
goto e
default:}
y:aQ=0
*(*int64)(unsafe.Add(a,_consts[69]))=aQ
b=Fn38022(m,24)
a=m.M
*_i64(a,uint32(b)+4)=aQ
*_i32(a,uint32(b))=8500119
*_i64(a,uint32(b)+12)=aQ
*_i32(a,uint32(b)+20)=0
aV=0
h=Fn38022(m,20)
a=m.M
*_i32(a,uint32(h)+4)=5
*_i32(a,uint32(h))=8565601
cb=Fn9952(m,9413470,24)
a=m.M
*_i32(a,uint32(h)+16)=aV
*_i32(a,uint32(h)+12)=aV
*_i32(a,uint32(h)+8)=cb
ae=b+8
z:aW= *_i32(a,uint32(ae))
if aW!=0{ae=aW+12
goto z
}
*_i32(a,uint32(ae))=h
aX=0
i=Fn38022(m,20)
a=m.M
*_i32(a,uint32(i)+4)=12
*_i32(a,uint32(i))=8835609
cc=Fn9952(m,8835622,30)
a=m.M
*_i32(a,uint32(i)+16)=aX
*_i32(a,uint32(i)+12)=aX
*_i32(a,uint32(i)+8)=cc
af=b+8
A:aY= *_i32(a,uint32(af))
if aY!=0{af=aY+12
goto A
}
*_i32(a,uint32(af))=i
d=Fn38022(m,24)
a=m.M
b5=0
*_i64(a,uint32(d)+4)=b5
*_i32(a,uint32(d))=8928659
*_i64(a,uint32(d)+12)=b5
*_i32(a,uint32(d)+20)=0
aZ=0
j=Fn38022(m,20)
a=m.M
*_i32(a,uint32(j)+4)=7
*_i32(a,uint32(j))=8742621
cd=Fn9952(m,8438485,15)
a=m.M
*_i32(a,uint32(j)+16)=aZ
*_i32(a,uint32(j)+12)=aZ
*_i32(a,uint32(j)+8)=cd
ag=d+8
B:a0= *_i32(a,uint32(ag))
if a0!=0{ag=a0+12
goto B
}
*_i32(a,uint32(ag))=j
a1=8835703
ce=Fn37997(m,a1)
a=m.M
ah=ce+1
C=Fn38022(m,ah)
a=m.M
if C==0{goto f
}
if ah==0{goto f
}
base.MemoryCopy(m,C,a1,ah)
f:cf=Fn37997(m,C)
a=m.M
D=Fn38022(m,16)
a=m.M
*_i64(a,uint32(D)+4)=1
T= *_i32(a,uint32(d)+4)
if T!=0{goto C
}
D: *_i32(a,uint32(D)+12)=cf
*_i32(a,uint32(D))=C
*_i32(a,uint32(d)+4)=D
ch=Fn38006(m,C,9357596)
a=m.M
if ch!=0{goto E
}
F:ai=b+12
G:a3= *_i32(a,uint32(ai))
if a3!=0{ai=a3+16
goto G
}
*_i32(a,uint32(ai))=d
e=Fn38022(m,24)
a=m.M
b6=0
*_i64(a,uint32(e)+4)=b6
*_i32(a,uint32(e))=8650973
*_i64(a,uint32(e)+12)=b6
*_i32(a,uint32(e)+20)=0
a4=8566095
ci=Fn37997(m,a4)
a=m.M
aj=ci+1
E=Fn38022(m,aj)
a=m.M
if E==0{goto g
}
if aj==0{goto g
}
base.MemoryCopy(m,E,a4,aj)
g:cj=Fn37997(m,E)
a=m.M
F=Fn38022(m,16)
a=m.M
*_i64(a,uint32(F)+4)=1
U= *_i32(a,uint32(e)+4)
if U!=0{goto H
}
I: *_i32(a,uint32(F)+12)=cj
*_i32(a,uint32(F))=E
*_i32(a,uint32(e)+4)=F
cl=Fn38006(m,E,9357596)
a=m.M
if cl!=0{goto J
}
K:ak=b+12
L:a6= *_i32(a,uint32(ak))
if a6!=0{ak=a6+16
goto L
}
*_i32(a,uint32(ak))=e
f=Fn38022(m,24)
a=m.M
b7=0
*_i64(a,uint32(f)+4)=b7
*_i32(a,uint32(f))=8785570
*_i64(a,uint32(f)+12)=b7
*_i32(a,uint32(f)+20)=0
a7=8836462
cm=Fn37997(m,a7)
a=m.M
al=cm+1
G=Fn38022(m,al)
a=m.M
if G==0{goto h
}
if al==0{goto h
}
base.MemoryCopy(m,G,a7,al)
h:cn=Fn37997(m,G)
a=m.M
H=Fn38022(m,16)
a=m.M
*_i64(a,uint32(H)+4)=1
V= *_i32(a,uint32(f)+4)
if V!=0{goto M
}
N: *_i32(a,uint32(H)+12)=cn
*_i32(a,uint32(H))=G
*_i32(a,uint32(f)+4)=H
cp=Fn38006(m,G,9357596)
a=m.M
if cp!=0{goto O
}
P:am=b+12
Q:a9= *_i32(a,uint32(am))
if a9!=0{am=a9+16
goto Q
}
*_i32(a,uint32(am))=f
g=Fn38022(m,24)
a=m.M
b8=0
*_i64(a,uint32(g)+4)=b8
*_i32(a,uint32(g))=8503833
*_i64(a,uint32(g)+12)=b8
*_i32(a,uint32(g)+20)=0
ba=8566068
cq=Fn37997(m,ba)
a=m.M
an=cq+1
I=Fn38022(m,an)
a=m.M
if I==0{goto i
}
if an==0{goto i
}
base.MemoryCopy(m,I,ba,an)
i:cr=Fn37997(m,I)
a=m.M
J=Fn38022(m,16)
a=m.M
*_i64(a,uint32(J)+4)=1
W= *_i32(a,uint32(g)+4)
if W!=0{goto R
}
S: *_i32(a,uint32(J)+12)=cr
*_i32(a,uint32(J))=I
*_i32(a,uint32(g)+4)=J
ct=Fn38006(m,I,9357596)
a=m.M
if ct!=0{goto T
}
U:ao=b+12
V:bc= *_i32(a,uint32(ao))
if bc!=0{ao=bc+16
goto V
}
*_i32(a,uint32(ao))=g
k= *_i32(a,uint32(l0)+20)
cu= *_i32(a,uint32(k)+16)
switch cu-1{case 0:goto W
default:case 16:goto X
}
j:cw=0
*_u8(a,uint32(c)+23)=uint8(cw)
cx=Fn10055(m,k,1,c+28,c+24,c+23)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
cz= *_i32(a,uint32(c)+28)
ap=Fn9862(m,cz)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
cB=Fn37997(m,ap)
a=m.M
bd=0
l=Fn38022(m,20)
a=m.M
*_i32(a,uint32(l)+4)=7
*_i32(a,uint32(l))=8814352
cC=Fn9952(m,ap,cB)
a=m.M
*_i32(a,uint32(l)+16)=bd
*_i32(a,uint32(l)+12)=bd
*_i32(a,uint32(l)+8)=cC
Fn38023(m,ap)
a=m.M
aq=b+8
Y:be= *_i32(a,uint32(aq))
if be!=0{aq=be+12
goto Y
}
*_i32(a,uint32(aq))=l
cD=int32(*_u8(a,uint32(c)+23))
if cD!=1{goto d
}
X= *_i32(a,uint32(c)+28)
cE= *_i32(a,uint32(X)+12)
bf=cE-1
*_i32(a,uint32(X)+12)=bf
if bf==0{goto Z
}
d:bk=0
o=Fn38022(m,20)
a=m.M
*_i32(a,uint32(o)+4)=8
*_i32(a,uint32(o))=8963489
cI=Fn9952(m,9240020,3)
a=m.M
*_i32(a,uint32(o)+16)=bk
*_i32(a,uint32(o)+12)=bk
*_i32(a,uint32(o)+8)=cI
at=b+8
aa:bl= *_i32(a,uint32(at))
if bl!=0{at=bl+12
goto aa
}
*_i32(a,uint32(at))=o
bm= *(*int32)(unsafe.Add(a,_consts[70]))
cJ=Fn37997(m,bm)
a=m.M
bn=0
p=Fn38022(m,20)
a=m.M
*_i32(a,uint32(p)+4)=23
*_i32(a,uint32(p))=8740672
cK=Fn9952(m,bm,cJ)
a=m.M
*_i32(a,uint32(p)+16)=bn
*_i32(a,uint32(p)+12)=bn
*_i32(a,uint32(p)+8)=cK
au=b+8
ab:bo= *_i32(a,uint32(au))
if bo!=0{au=bo+12
goto ab
}
*_i32(a,uint32(au))=p
bp=0
q=Fn38022(m,20)
a=m.M
*_i32(a,uint32(q)+4)=16
*_i32(a,uint32(q))=8740599
cL=Fn9952(m,9433393,3)
a=m.M
*_i32(a,uint32(q)+16)=bp
*_i32(a,uint32(q)+12)=bp
*_i32(a,uint32(q)+8)=cL
av=b+8
ac:bq= *_i32(a,uint32(av))
if bq!=0{av=bq+12
goto ac
}
*_i32(a,uint32(av))=q
cM=Fn14000(m)
a=m.M
*_i64(a,uint32(c))=base.I64_extend_i32_s(cM)
aw=Fn9949(m,8442292,c)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
cO=Fn37997(m,aw)
a=m.M
br=0
r=Fn38022(m,20)
a=m.M
*_i32(a,uint32(r)+4)=5
*_i32(a,uint32(r))=9017155
cP=Fn9952(m,aw,cO)
a=m.M
*_i32(a,uint32(r)+16)=br
*_i32(a,uint32(r)+12)=br
*_i32(a,uint32(r)+8)=cP
Fn38023(m,aw)
a=m.M
ax=b+8
ad:bs= *_i32(a,uint32(ax))
if bs!=0{ax=bs+12
goto ad
}
*_i32(a,uint32(ax))=r
Y=9304492
Z=0
Fn37763(m)
a=m.M
bt=Fn37989(m,Y,61)
a=m.M
if Y==bt{goto ae
}
ay=bt-Y
cQ=int32(*_u8(a,uint32(ay)+uint32(_consts[71])))
if cQ!=0{L=Z
goto c
}
az= *(*int32)(unsafe.Add(a,_consts[72]))
if az==0{L=Z
goto c
}
bu= *_i32(a,uint32(az))
if bu==0{L=Z
goto c
}
aA=bu
aB=az+4
af:cR=Fn38000(m,Y,aA,ay)
a=m.M
if cR==0{goto ag
}
ah:bw= *_i32(a,uint32(aB))
if bw!=0{aA=bw
aB=aB+4
goto af
}
L=Z
c:aa=L
ai:if aa!=0{goto aj
}
ak:aE= *(*int32)(unsafe.Add(a,_consts[73]))
if aE!=2{P=aE
goto k
}
ab= *(*int32)(unsafe.Add(a,_consts[74]))
if ab==0{P=aE
goto k
}
cW=int32(*_u8(a,uint32(ab)))
if cW==0{goto b
}
cX=Fn37997(m,ab)
a=m.M
aF=cX+1
O=Fn38022(m,aF)
a=m.M
if O==0{goto l
}
if aF==0{goto l
}
base.MemoryCopy(m,O,ab,aF)
l:cY=Fn37997(m,O)
a=m.M
bz=0
t=Fn38022(m,20)
a=m.M
*_i32(a,uint32(t)+4)=13
*_i32(a,uint32(t))=9017034
cZ=Fn9952(m,O,cY)
a=m.M
*_i32(a,uint32(t)+16)=bz
*_i32(a,uint32(t)+12)=bz
*_i32(a,uint32(t)+8)=cZ
Fn38023(m,O)
a=m.M
aG=b+8
al:bA= *_i32(a,uint32(aG))
if bA!=0{aG=bA+12
goto al
}
*_i32(a,uint32(aG))=t
c0= *(*int32)(unsafe.Add(a,_consts[73]))
P=c0
k:u= *(*int32)(unsafe.Add(a,_consts[75]))
if P!=3{aJ=P
w=u
goto m
}
if u==0{aJ=P
w=u
goto m
}
c1=int32(*_u8(a,uint32(u)))
if c1==0{goto b
}
c2=Fn37997(m,u)
a=m.M
aH=c2+1
Q=Fn38022(m,aH)
a=m.M
if Q==0{goto n
}
if aH==0{goto n
}
base.MemoryCopy(m,Q,u,aH)
n:c3=Fn37997(m,Q)
a=m.M
bB=0
v=Fn38022(m,20)
a=m.M
*_i32(a,uint32(v)+4)=13
*_i32(a,uint32(v))=9017034
c4=Fn9952(m,Q,c3)
a=m.M
*_i32(a,uint32(v)+16)=bB
*_i32(a,uint32(v)+12)=bB
*_i32(a,uint32(v)+8)=c4
Fn38023(m,Q)
a=m.M
aI=b+8
am:bC= *_i32(a,uint32(aI))
if bC!=0{aI=bC+12
goto am
}
*_i32(a,uint32(aI))=v
c5= *(*int32)(unsafe.Add(a,_consts[75]))
c6= *(*int32)(unsafe.Add(a,_consts[73]))
aJ=c6
w=c5
m:if aJ!=1{goto b
}
if w==0{goto b
}
c7=int32(*_u8(a,uint32(w)))
if c7==0{goto b
}
c8=Fn37997(m,w)
a=m.M
aK=c8+1
R=Fn38022(m,aK)
a=m.M
if R==0{goto o
}
if aK==0{goto o
}
base.MemoryCopy(m,R,w,aK)
o:c9=Fn37997(m,R)
a=m.M
bD=0
x=Fn38022(m,20)
a=m.M
*_i32(a,uint32(x)+4)=6
*_i32(a,uint32(x))=8412599
da=Fn9952(m,R,c9)
a=m.M
*_i32(a,uint32(x)+16)=bD
*_i32(a,uint32(x)+12)=bD
*_i32(a,uint32(x)+8)=da
Fn38023(m,R)
a=m.M
aL=b+8
an:bE= *_i32(a,uint32(aL))
if bE!=0{aL=bE+12
goto an
}
*_i32(a,uint32(aL))=x
b:bF=Fn38022(m,8)
a=m.M
*_i64(a,uint32(bF))=0
*_i32(a,uint32(l0)+16)=bF
Fn10068(m,l0,b)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
dc=m.G0
dd=m.G4
if dc-dd<65536{goto ao
}
de=m.G0
m.G0=de-32
bG= *_i32(a,uint32(b)+16)
if bG!=0{goto ap
}
aq:bH= *_i32(a,uint32(b)+12)
if bH!=0{goto ar
}
as:bI= *_i32(a,uint32(b)+8)
if bI!=0{goto at
}
au:df= *_i32(a,uint32(b)+20)
if df!=0{goto av
}
aw:ac= *_i32(a,uint32(b)+4)
if ac!=0{goto ax
}
ay:Fn38023(m,b)
a=m.M
di=m.G0
m.G0=di+32
S=Fn38022(m,36)
a=m.M
b9=0
*_i64(a,uint32(S)+16)=b9
*_i64(a,uint32(S)+8)=1
*_i64(a,uint32(S))=4398046511136
*_i32(a,uint32(l0)+8)=S
bK=Fn38022(m,32)
a=m.M
*_i64(a,uint32(bK))=b9
*_i32(a,uint32(S)+28)=bK
bL=64
y=Fn38022(m,20)
a=m.M
*_i32(a,uint32(y)+16)=0
*_i32(a,uint32(y)+4)=7704
*_i32(a,uint32(y)+12)=bL
bM=Fn38022(m,256)
a=m.M
*_i32(a,uint32(y))=bM
bN=bL
aM=bM
az:dj=Fn9921(m,7674)
a=m.M
*_i32(a,uint32(aM))=dj
bO=bN-1
if bO!=0{bN=bO
aM=aM+4
goto az
}
*_i32(a,uint32(y)+8)=7705
*_i32(a,uint32(l0)+24)=y
bP=64
bQ=0
z=Fn38022(m,20)
a=m.M
*_i32(a,uint32(z)+16)=bQ
*_i32(a,uint32(z)+8)=bQ
*_i32(a,uint32(z)+4)=7706
*_i32(a,uint32(z)+12)=bP
bR=Fn38022(m,256)
a=m.M
*_i32(a,uint32(z))=bR
bS=bP
aN=bR
aA:dk=Fn9921(m,7674)
a=m.M
*_i32(a,uint32(aN))=dk
bT=bS-1
if bT!=0{bS=bT
aN=aN+4
goto aA
}
*_i32(a,uint32(l0)+28)=z
bU=64
bV=0
A=Fn38022(m,20)
a=m.M
*_i32(a,uint32(A)+16)=bV
*_i32(a,uint32(A)+8)=bV
*_i32(a,uint32(A)+4)=7706
*_i32(a,uint32(A)+12)=bU
bW=Fn38022(m,256)
a=m.M
*_i32(a,uint32(A))=bW
bX=bU
aO=bW
aB:dl=Fn9921(m,7674)
a=m.M
*_i32(a,uint32(aO))=dl
bY=bX-1
if bY!=0{bX=bY
aO=aO+4
goto aB
}
*_i32(a,uint32(l0)+44)=A
ad=Fn38022(m,16)
a=m.M
*_i32(a,uint32(ad)+8)=7707
*_i32(a,uint32(ad)+12)=0
*_i64(a,uint32(ad))=0
*_i32(a,uint32(l0)+40)=ad
bZ=64
b0=0
B=Fn38022(m,20)
a=m.M
*_i32(a,uint32(B)+16)=b0
*_i32(a,uint32(B)+8)=b0
*_i32(a,uint32(B)+4)=7708
*_i32(a,uint32(B)+12)=bZ
b1=Fn38022(m,256)
a=m.M
*_i32(a,uint32(B))=b1
b2=bZ
aP=b1
aC:dm=Fn9921(m,7674)
a=m.M
*_i32(a,uint32(aP))=dm
b3=b2-1
if b3!=0{b2=b3
aP=aP+4
goto aC
}
aR=0
*_i64(a,uint32(l0)+100)=aR
*_i32(a,uint32(l0)+36)=0
*_i32(a,uint32(l0)+32)=B
*_i64(a,uint32(l0)+108)=aR
*_i64(a,uint32(l0)+116)=aR
b4=1
*(*uint8)(unsafe.Add(a,_consts[76]))=uint8(b4)
dn=Fn14000(m)
a=m.M
*(*int64)(unsafe.Add(a,_consts[77]))=base.I64_extend_i32_s(dn)
Fn10071(m,l0,b4)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
m.G0=c+32
return 1
e: *(*int32)(unsafe.Add(a,_consts[78]))=aT
*(*int32)(unsafe.Add(a,_consts[79]))=aU
goto y
x:aT=1
aU=5
goto e
C:cg= *_i32(a,uint32(T)+4)
if cg==0{goto p
}
a2= *_i32(a,uint32(T))
if a2==0{goto p
}
Fn38023(m,a2)
a=m.M
p:Fn38023(m,T)
a=m.M
goto D
E: *_i32(a,uint32(D)+8)=1
goto F
H:ck= *_i32(a,uint32(U)+4)
if ck==0{goto q
}
a5= *_i32(a,uint32(U))
if a5==0{goto q
}
Fn38023(m,a5)
a=m.M
q:Fn38023(m,U)
a=m.M
goto I
J: *_i32(a,uint32(F)+8)=1
goto K
M:co= *_i32(a,uint32(V)+4)
if co==0{goto r
}
a8= *_i32(a,uint32(V))
if a8==0{goto r
}
Fn38023(m,a8)
a=m.M
r:Fn38023(m,V)
a=m.M
goto N
O: *_i32(a,uint32(H)+8)=1
goto P
R:cs= *_i32(a,uint32(W)+4)
if cs==0{goto s
}
bb= *_i32(a,uint32(W))
if bb==0{goto s
}
Fn38023(m,bb)
a=m.M
s:Fn38023(m,W)
a=m.M
goto S
T: *_i32(a,uint32(J)+8)=1
goto U
t:bh=8748152
cF=Fn37997(m,bh)
a=m.M
ar=cF+1
K=Fn38022(m,ar)
a=m.M
if K==0{goto u
}
if ar==0{goto u
}
base.MemoryCopy(m,K,bh,ar)
u:cG=Fn37997(m,K)
a=m.M
bi=0
n=Fn38022(m,20)
a=m.M
*_i32(a,uint32(n)+4)=7
*_i32(a,uint32(n))=8814352
cH=Fn9952(m,K,cG)
a=m.M
*_i32(a,uint32(n)+16)=bi
*_i32(a,uint32(n)+12)=bi
*_i32(a,uint32(n)+8)=cH
Fn38023(m,K)
a=m.M
as=b+8
aD:bj= *_i32(a,uint32(as))
if bj!=0{as=bj+12
goto aD
}
*_i32(a,uint32(as))=n
goto d
W:cv=int32(*_u8(a,uint32(k)+20))
if cv==45{goto t
}
goto j
X:dp= *_i64(a,uint32(k)+20)
dq= *_i64(a,uint32(k+28))
dr=int64(*_u8(a,uint32(k+36)))
if dp^2334111871611531075|(dq^7237112116999514476)|(dr^101)!=0{goto j
}
goto t
a:return 0
Z:bg= *_i32(a,uint32(X)+8)
if bg!=0{goto aE
}
aF:Fn38023(m,X)
a=m.M
goto d
aE:Fn38023(m,bg)
a=m.M
goto aF
ae:aa=0
goto ai
aG:L=bv+1
goto c
ag:bv=aA+ay
cS=int32(*_u8(a,uint32(bv)))
if cS==61{goto aG
}
goto ah
aj:cT=Fn37997(m,aa)
a=m.M
aC=cT+1
N=Fn38022(m,aC)
a=m.M
if N==0{goto v
}
if aC==0{goto v
}
base.MemoryCopy(m,N,aa,aC)
v:cU=Fn37997(m,N)
a=m.M
bx=0
s=Fn38022(m,20)
a=m.M
*_i32(a,uint32(s)+4)=7
*_i32(a,uint32(s))=8737654
cV=Fn9952(m,N,cU)
a=m.M
*_i32(a,uint32(s)+16)=bx
*_i32(a,uint32(s)+12)=bx
*_i32(a,uint32(s)+8)=cV
Fn38023(m,N)
a=m.M
aD=b+8
aH:by= *_i32(a,uint32(aD))
if by!=0{aD=by+12
goto aH
}
*_i32(a,uint32(aD))=s
goto ak
ao:base.Wasm_trap_unreachable()
for{}
ap:Fn9997(m,bG)
a=m.M
goto aq
ar:Fn9997(m,bH)
a=m.M
goto as
at:Fn9998(m,bI)
a=m.M
goto au
av:dg= *_i32(a,uint32(b))
Fn38023(m,dg)
a=m.M
goto aw
ax:dh= *_i32(a,uint32(ac)+4)
if dh==0{goto w
}
bJ= *_i32(a,uint32(ac))
if bJ==0{goto w
}
Fn38023(m,bJ)
a=m.M
w:Fn38023(m,ac)
a=m.M
goto ay
}
func Fn11877(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var af,b,d,c,ag,g,ah,ai,h,aj,i,j,ak,y,k,l int32
var n,z,A,B,o,C,p,al,D,E,am,q,an,ao,r,ap int32
var aq,ar,as,at,au,av,aw,ax,ay,F,az,G,aA,H,aB,aC int32
var aD,aE,aF,aG,I,aH,J,aI,K,aJ,aK,aL,aM,aN,aO,aP int32
var aQ,aR,L,aS,N,aT,O,aU,aV,s,aW,aX,aY,P,t,u int32
var v,Q,f,R,aZ,a0,S,a1,T,U,w,x,V,W,a2,e int32
var X,Y,Z,aa,a3,a4,a5,a6,ab,a7,a8,a9,ba,bb,bc,bd int32
var ac,be,bf,bg,bh,bi,bj,bk,bl,ad,bm,bn,bo,bp,bq,br int32
var bs,bt,bu,bv,bw,bx,by,bz,bA,ae,bB,bC,bD,bE int32
_,_,_,_,_,_,_,_,_,_,_,_,_=at,aB,aE,aJ,aM,aU,a7,ba,be,bg,bs,by,bC
af=m.G0
b=af-48
m.G0=b
d= *_i32(a,uint32(l1)+12)
c= *_i32(a,uint32(l1)+8)
ag=int32(*_u16(a,uint32(c)))
if ag!=256{goto e
}
g= *_i32(a,uint32(c)+8)
ah=int32(*_u16(a,uint32(g)))
if ah!=64{goto e
}
ai=int32(*_u8(a,uint32(g)+16))
if ai!=6{goto e
}
h= *_i32(a,uint32(g)+8)
aj= *(*int32)(unsafe.Add(a,_consts[80]))
i= *_i32(a,uint32(aj)+88)
if h==i{goto g
}
j= *_i32(a,uint32(h)+16)
ak= *_i32(a,uint32(i)+16)
if j!=ak{goto e
}
y=20
k=0
if j==k{p=k
goto h
}
l=h+y
n=i+y
z=j
n:A=int32(*_u8(a,uint32(l)))
B=int32(*_u8(a,uint32(n)))
if A==B{goto o
}
p=A-B
h:if p==0{goto g
}
e:Fn11894(m,c)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
D=int32(*_u16(a,uint32(c)))
switch D-512{case 0:goto p
case 1,2:goto q
case 3:goto r
default:}
if D!=129{goto i
}
s=0
aW=m.G0
aX=m.G4
if aW-aX<65536{goto s
}
aY=m.G0
m.G0=aY-32
P= *_i32(a,uint32(c)+8)
if P==0{goto t
}
t=s
u=c+12
v=P
Q=s
u:f= *_i32(a,uint32(u))
if f!=0{goto v
}
w=t
x=v
w:V=Q+1
if uint32(V)<uint32(x){t=w
u=u+4
v=x
Q=V
goto u
}
W=w
x:a2=m.G0
m.G0=a2+32
e=int32(*_u16(a,uint32(d)))
if W!=0{goto y
}
if e==256{goto z
}
bi= *(*int32)(unsafe.Add(a,_consts[81]))
if uint32(b)<=uint32(bi){goto b
}
bj= *(*int32)(unsafe.Add(a,_consts[82]))
Fn11891(m,b,d)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
Fn11892(m,bj,b,d)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
f:if l2!=0{goto A
}
ad=l0
B:bm=int32(*_u16(a,uint32(c)+2))
Fn11903(m,ad,c,b,bm,l3)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if l2==0{goto c
}
bo=0
*_u8(a,uint32(l0))=uint8(bo)
c:m.G0=b+48
return
b:Fn11863(m)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
i:br= *(*int32)(unsafe.Add(a,_consts[83]))
bs=Fn11906(m,b+24,c,1,0)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
bu= *(*int32)(unsafe.Add(a,_consts[81]))
if uint32(b)<=uint32(bu){goto b
}
bv= *(*int32)(unsafe.Add(a,_consts[82]))
Fn11891(m,b,d)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
Fn11892(m,bv,b,d)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
by=Fn11897(m,br)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
bA=int32(*_u16(a,uint32(c)))
if bA&65534==64{goto C
}
ae=4
D:bB= *_i32(a,uint32(c+ae))
*(*int32)(unsafe.Add(a,_consts[84]))=bB
bC=Fn11887(m,l0,22,b+24,b)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
goto c
j:Fn13872(m,64,8884393,0)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
g:Fn13872(m,64,8574013,0)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
o:o=1
C=z-o
if C!=0{l=l+o
n=n+o
z=C
goto n
}
p=k
goto h
a:return
q:aL= *(*int32)(unsafe.Add(a,_consts[83]))
aM=Fn11898(m,l0,c,1)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO= *(*int32)(unsafe.Add(a,_consts[81]))
if uint32(b)<=uint32(aO){goto b
}
aP= *(*int32)(unsafe.Add(a,_consts[82]))
Fn11891(m,b,d)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
Fn11892(m,aP,b,d)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
L=Fn11897(m,aL)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
N=2
*_u8(a,uint32(L)+27)=uint8(N)
aT=24
*_u8(a,uint32(L)+24)=uint8(aT)
*_u8(a,uint32(l0))=uint8(N)
O=0
aU=Fn11847(m,O,137,b,O)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
goto c
d:aD= *(*int32)(unsafe.Add(a,_consts[83]))
aE=Fn11896(m,l0,c,1,0)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
Fn11907(m,b,d,c)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
I=Fn11897(m,aD)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
J=2
*_u8(a,uint32(I)+27)=uint8(J)
aI=23
*_u8(a,uint32(I)+24)=uint8(aI)
*_u8(a,uint32(l0))=uint8(J)
K=0
aJ=Fn11847(m,K,137,b,K)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto c
r:as= *(*int32)(unsafe.Add(a,_consts[83]))
at=Fn11906(m,l0,c,1,0)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av= *(*int32)(unsafe.Add(a,_consts[81]))
if uint32(b)<=uint32(av){goto b
}
aw= *(*int32)(unsafe.Add(a,_consts[82]))
Fn11891(m,b,d)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
Fn11892(m,aw,b,d)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
F=Fn11897(m,as)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
G=2
*_u8(a,uint32(F)+27)=uint8(G)
aA=25
*_u8(a,uint32(F)+24)=uint8(aA)
*_u8(a,uint32(l0))=uint8(G)
H=0
aB=Fn11847(m,H,137,b,H)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto c
p:E= *_i32(a,uint32(c)+8)
am=int32(*_u16(a,uint32(E)))
if am!=256{goto d
}
q= *_i32(a,uint32(E)+8)
an=int32(*_u16(a,uint32(q)))
if an!=64{goto d
}
ao=int32(*_u8(a,uint32(q)+16))
if ao!=6{goto d
}
r= *_i32(a,uint32(q)+8)
ap= *_i32(a,uint32(r)+16)
if ap!=7{goto d
}
aq= *_i32(a,uint32(r)+20)
ar= *_i32(a,uint32(r+23))
if aq^1112493127|(ar^1397506370)!=0{goto d
}
goto i
s:base.Wasm_trap_unreachable()
for{}
t:W=s
goto x
v:R= *_i32(a,uint32(f)+8)
aZ=int32(*_u16(a,uint32(R)))
if aZ!=129{goto E
}
S=Fn11902(m,R)
a=m.M
*_u16(a,uint32(f)+2)=uint16(S)
a1= *_i32(a,uint32(c)+8)
T=S
U=a1
F:w=base.B2i32((t|T)&65535!=0)
x=U
goto w
E:a0=int32(*_u16(a,uint32(f)+2))
T=a0
U=v
goto F
y:switch e-512{case 0,1,2,3,4,38:goto k
case 5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37:goto j
default:}
if 3<=uint32(e-768){goto G
}
k:X=e
Y=d
H:Z=X&65535
switch Z-512{case 0,1,3:goto l
case 2:goto m
default:}
switch Z-768{case 0,2:goto l
case 1:goto m
default:}
a5= *(*int32)(unsafe.Add(a,_consts[81]))
if uint32(b)<=uint32(a5){goto b
}
a6= *(*int32)(unsafe.Add(a,_consts[82]))
ab=1
a7=Fn11900(m,b,d,ab,ab)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
Fn11892(m,a6,b,d)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ba=Fn11847(m,b,140,b,0)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
goto f
G:if e!=256{goto j
}
goto k
I:Fn13872(m,64,8749734,0)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
m:goto I
l:aa= *_i32(a,uint32(Y)+8)
a3=int32(*_u16(a,uint32(aa)))
X=a3
Y=aa
goto H
z:bc=Fn11893(m,b+24,d,0)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if bc== -1{goto J
}
bg=Fn11887(m,b,31,b+24,0)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
goto f
J:ac=0
be=Fn11895(m,b,d,ac,ac)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
goto f
A:ad=0
goto B
C:ae=20
goto D
}
func Fn11933(m*base.Module,l0 int32)int32{a:=m.M
var aI,g,t,x,y,aJ,W,o,X,aK,aL,aM,aN,Y,h,u int32
var aO,aP,Z,v,aQ,aR,aa,aS,ab,aT,aU,ac,b,i,ad,z int32
var ae,A,B,aV,af,aW,e,aX,aY,C,D,j,aZ,ag,E,F int32
var G,ah,ai,aj,H,ak,I,a0,al,am,J,K,an,a1,ao,a2 int32
var ap,L,aq,N,a3,k,a4,ar,as,O,P,at,a5,au,a6,av int32
var Q,aw,R,a7,S,ax,ay,a8,a9,l,ba,T,c,U,p,bb int32
var bc,bd,be,bf,bg,bh,bi,q,bj,bk,bl,bm,bn,d,V,bo int32
var bp,bq,br,bs,bt,f,az,bu,bv,bw,bx,by,r,aA,bz,aB int32
var bA,n,aC,bB,aD,bC,w,bD,aE,bE,aF,bF,bG,s,aG,bH int32
var aH,bI int32
var bJ,bK,bL,bM,bN,bO,bP int64
aI=m.G0
g=aI-32
m.G0=g
t= *_i32(a,uint32(l0)+12)
x= *_i32(a,uint32(l0)+16)
y=x+20
aJ=Fn37997(m,y)
a=m.M
W=Fn37984(m,y,92,aJ+1)
a=m.M
if W==0{goto r
}
o= *_i32(a,uint32(x)+16)
X=(o+28)& -8
if t&1!=0{goto s
}
aM=Fn11462(m,X)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
Y=22
h=aM
t: *_i32(a,uint32(h)+16)=o
*_i64(a,uint32(h)+8)=0
*_i32(a,uint32(h)+4)=Y
*_i32(a,uint32(h))=1
u=h+20
if o!=0{goto u
}
v:aO=0
*_u8(a,uint32(o+u))=uint8(aO)
aP= *_i32(a,uint32(l0)+16)
Z=W-aP-20
if Z!=0{goto w
}
x:aS= *(*int32)(unsafe.Add(a,_consts[85]))
ab=m.T0[aS].(func(*base.Module,int32)int32)(m,h)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aU= *_i32(a,uint32(l0)+12)
ac=aU
b=ab
i=ab
y: *_i32(a,uint32(l0)+20)=0
if ac&-256!=2147483392{goto l
}
ad= *(*int32)(unsafe.Add(a,_consts[86]))
if ad!=0{e=ad
goto g
}
z=0
ae= *(*int32)(unsafe.Add(a,_consts[87]))
if ae==z{e=z
goto g
}
A=ae
z:B= *_i32(a,uint32(A)+12)
if B!=0{goto A
}
B:af= *_i32(a,uint32(A)+32)
if af!=0{A=af
goto z
}
e=z
g:if e==0{goto l
}
aX=int32(*_u8(a,uint32(e)+4))
if aX&64==0{goto C
}
D: *_i32(a,uint32(l0)+20)=e
l: *_i32(a,uint32(l0)+24)=0
C=9383838
D= *(*int32)(unsafe.Add(a,_consts[88]))
if b==D{l=C
goto c
}
j= *_i32(a,uint32(b)+16)
aZ= *_i32(a,uint32(D)+16)
if j==aZ{goto E
}
F:if uint32(j)<2{goto h
}
a0=int32(*_u16(a,uint32(j+b)+18))
if a0==24412{l=C
goto c
}
if j==3{goto G
}
k=j
H:if 4<=uint32(k){goto I
}
if k==2{goto J
}
S=k
K:if uint32(S)<3{goto h
}
ax=S
L:ay=ax+b
a8=int32(*_u16(a,uint32(ay)+17))
a9=int32(*_u8(a,uint32(ay+19)))
if a8^26972|(a9^115)!=0{goto h
}
M:l=9383790
c:Fn13870(m,8192,l,0)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
h:T= *_i32(a,uint32(b)+16)
if T==24{goto N
}
if T&-2!=4{goto i
}
if t&1!=0{goto i
}
c=b+20
U=int32(*_u8(a,uint32(c)))
if T==4{goto O
}
q=0
if U|32!=102{d=q
goto b
}
bj=int32(*_u8(a,uint32(c)+1))
if bj|32!=97{d=q
goto b
}
bk=int32(*_u8(a,uint32(c)+2))
if bk|32!=108{d=q
goto b
}
bl=int32(*_u8(a,uint32(c)+3))
if bl|32!=115{d=q
goto b
}
bm=int32(*_u8(a,uint32(c)+4))
if bm|32!=101{d=q
goto b
}
bn= *(*int32)(unsafe.Add(a,_consts[89]))
d=bn
b:V=d
m:if V!=0{goto d
}
i:bo= *(*int32)(unsafe.Add(a,_consts[90]))
bp=int32(*_u8(a,uint32(l0)+12))
if bp&1!=0{goto P
}
bs=Fn11437(m)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
f=bs
Q:bM= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(f)+24)=bM
bN= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(f)+16)=bN
bO= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(f)+8)=bO
bP= *_i64(a,uint32(l0))
*_i64(a,uint32(f))=bP
*_i32(a,uint32(g)+24)=13
*_i32(a,uint32(g)+16)=f
az=Fn13284(m,bo,b,g+16)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
if az==0{goto R
}
bw= *_i32(a,uint32(az))
s=bw
e:if i==0{goto f
}
aG= *_i32(a,uint32(i)+4)
if aG&64!=0{goto f
}
bH= *_i32(a,uint32(i))
aH=bH-1
*_i32(a,uint32(i))=aH
if aH!=0{goto f
}
if aG&128!=0{goto S
}
Fn11415(m,i)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
f:m.G0=g+32
return s
r:ac=t
b=x
i=0
goto y
s:aK=Fn11413(m,X)
a=m.M
aL=m.ExcPending
if aL==0{Y=150
h=aK
goto t
}
a:return 0
u:base.MemoryCopy(m,u,y,o)
goto v
w:v=u
T:aQ=int32(*_u8(a,uint32(v)))
aR=int32(*_u8(a,uint32(aQ)+uint32(_consts[66])))
*_u8(a,uint32(v))=uint8(aR)
aa=v+1
if uint32(aa)<uint32(u+Z){v=aa
goto T
}
goto x
U:aW= *_i32(a,uint32(B)+104)
e=aW
goto g
A:aV=int32(*_u8(a,uint32(B)))
if aV!=1{goto U
}
goto B
C:aY= *_i32(a,uint32(e))
*_i32(a,uint32(e))=aY+1
goto D
E:ag=20
E=0
if j==E{I=E
goto n
}
F=b+ag
G=D+ag
ah=j
V:ai=int32(*_u8(a,uint32(F)))
aj=int32(*_u8(a,uint32(G)))
if ai==aj{goto W
}
I=ai-aj
n:if I==0{l=C
goto c
}
goto F
W:H=1
ak=ah-H
if ak!=0{F=F+H
G=G+H
ah=ak
goto V
}
I=E
goto n
G:al=b+20
am=8511091
if al==am{goto X
}
J=al
K=am
an=3
Y:a1=int32(*_u8(a,uint32(J)))
ao=int32(*_u8(a,uint32(a1)+uint32(_consts[66])))
a2=int32(*_u8(a,uint32(K)))
ap=int32(*_u8(a,uint32(a2)+uint32(_consts[66])))
if ao==ap{goto Z
}
N=ao-ap
o:if N==0{goto aa
}
a3= *_i32(a,uint32(b)+16)
k=a3
goto H
X:N=0
goto o
ab:N=0
goto o
Z:L=1
aq=an-L
if aq!=0{J=J+L
K=K+L
an=aq
goto Y
}
goto ab
aa:l=9383741
goto c
I:a4= *_i32(a,uint32(k+b)+16)
if a4!=1952803932{ax=k
goto L
}
l=9383741
goto c
J:ar=b+20
as=8574602
if ar==as{goto ac
}
O=ar
P=as
at=2
ad:a5=int32(*_u8(a,uint32(O)))
au=int32(*_u8(a,uint32(a5)+uint32(_consts[66])))
a6=int32(*_u8(a,uint32(P)))
av=int32(*_u8(a,uint32(a6)+uint32(_consts[66])))
if au==av{goto ae
}
R=au-av
p:if R==0{goto M
}
a7= *_i32(a,uint32(b)+16)
S=a7
goto K
ac:R=0
goto p
af:R=0
goto p
ae:Q=1
aw=at-Q
if aw!=0{O=O+Q
P=P+Q
at=aw
goto ad
}
goto af
d: *_i32(a,uint32(g))=b
Fn13870(m,2,9365598,g)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
r= *_i32(a,uint32(l0)+16)
aA= *_i32(a,uint32(r)+4)
if aA&64!=0{goto j
}
bz= *_i32(a,uint32(r))
aB=bz-1
*_i32(a,uint32(r))=aB
if aB!=0{goto j
}
if aA&128!=0{goto ag
}
Fn11415(m,r)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
j:n= *_i32(a,uint32(l0)+20)
if n!=0{goto ah
}
ai:w=0
if t&1!=0{s=w
goto e
}
bD=int32(*_u8(a,uint32(l0)+9))
if bD==0{s=w
goto e
}
aE= *_i32(a,uint32(l0))
bE= *_i32(a,uint32(aE))
aF=bE-1
*_i32(a,uint32(aE))=aF
if aF!=0{s=w
goto e
}
bF= *_i32(a,uint32(l0))
Fn13802(m,bF)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
s=w
goto e
N:bJ= *_i64(a,uint32(b)+20)
bK= *_i64(a,uint32(b+28))
bL= *_i64(a,uint32(b+36))
if bJ^5497013113154920287|(bK^6869199174917640773)|(bL^6872304213117257295)!=0{goto i
}
goto d
O:p=0
switch U-78{case 0,32:goto aj
default:d=p
goto b
case 6,38:}
ak:bf=int32(*_u8(a,uint32(c)+1))
if bf|32!=114{d=p
goto b
}
bg=int32(*_u8(a,uint32(c)+2))
if bg|32!=117{d=p
goto b
}
bh=int32(*_u8(a,uint32(c)+3))
if bh|32!=101{d=p
goto b
}
bi= *(*int32)(unsafe.Add(a,_consts[91]))
V=bi
goto m
aj:bb=int32(*_u8(a,uint32(c)+1))
if bb|32!=117{goto q
}
bc=int32(*_u8(a,uint32(c)+2))
if bc|32!=108{goto q
}
bd=int32(*_u8(a,uint32(c)+3))
if bd|32==108{be= *(*int32)(unsafe.Add(a,_consts[92]))
V=be
goto m
}
q:if U!=84{d=p
goto b
}
goto ak
P:bq=Fn11413(m,32)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
f=bq
goto Q
al:Fn11415(m,f)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
goto d
R:bv=int32(*_u8(a,uint32(l0)+12))
if bv&1==0{goto al
}
Fn38023(m,f)
a=m.M
goto d
ag:Fn38023(m,r)
a=m.M
goto j
ah:aC= *_i32(a,uint32(n)+4)
if aC&64!=0{goto k
}
bB= *_i32(a,uint32(n))
aD=bB-1
*_i32(a,uint32(n))=aD
if aD!=0{goto k
}
if aC&128!=0{goto am
}
Fn11415(m,n)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
k: *_i32(a,uint32(l0)+20)=0
goto ai
am:Fn38023(m,n)
a=m.M
goto k
S:Fn38023(m,i)
a=m.M
goto f
}
func Fn12281(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ad,e,ae,o,B,C,af,j,l,D,E,F,G,b,p,H int32
var ag,ah,ai,aj,q,ak,I,al,J,am,an,f,ao,K,L,ap int32
var N,aq,ar,as,r,at,O,au,P,av,aw,ax,Q,ay,R,az int32
var aA,aB,aC,s,aD,S,aE,T,aF,aG,aH,aI,g,aJ,aK,aL int32
var aM,aN,U,aO,aP,c,h,aQ,V,aR,aS,aT,aU,t,aV,d int32
var aW,aX,u,aY,aZ,v,a0,a1,a2,a3,a4,W,a5,w,a6,k int32
var a7,n,a8,x,a9,ba,y,X,bb,i,bc,Y,bd,be,bf,bg int32
var z,bh,Z,bi,aa,bj,bk,bl,bm,bn,A,bo,ab,bp,ac,bq int32
var br,bs int32
var bt int64
ad=m.G0
e=ad-16
m.G0=e
*_i32(a,uint32(l0))=l1
*_i32(a,uint32(e)+12)=0
ae= *_i32(a,uint32(l1)+4)
o=l0+ae
B=int32(*_u8(a,uint32(o)+8))
if B==12{goto m
}
j=o
l=B
n:D=l&255
if D==7{goto o
}
if D==10{goto p
}
b=j
p=l
q:H=p&255
if H!=8{goto r
}
f= *_i32(a,uint32(b))
ao= *_i32(a,uint32(f))
K=1
*_i32(a,uint32(f))=ao+K
L= *_i32(a,uint32(l1)+8)
ap= *_i32(a,uint32(L)+12)
if ap==K{goto s
}
N=0
t:aq= *_i32(a,uint32(l1)+32)
Fn12278(m,f,L+N,l0+aq,l1,l0)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as= *_i32(a,uint32(l1)+32)
r=l0+as
at=int32(*_u8(a,uint32(r)+9))
if at==0{goto f
}
O= *_i32(a,uint32(r))
au= *_i32(a,uint32(O))
P=au-1
*_i32(a,uint32(O))=P
if P!=0{goto f
}
av= *_i32(a,uint32(r))
Fn13802(m,av)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
f:ax= *_i32(a,uint32(f))
Q=ax-1
*_i32(a,uint32(f))=Q
if Q!=0{goto b
}
Fn13596(m,f)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
b:bn= *_i32(a,uint32(l1)+4)
A=l0+bn
bo=int32(*_u8(a,uint32(A)+9))
if bo==0{goto g
}
ab= *_i32(a,uint32(A))
bp= *_i32(a,uint32(ab))
ac=bp-1
*_i32(a,uint32(ab))=ac
if ac!=0{goto g
}
bq= *_i32(a,uint32(A))
Fn13802(m,bq)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
g:bs= *_i32(a,uint32(l0))
m.G0=e+16
return bs+56
m:C= *_i32(a,uint32(o))
af=int32(*_u8(a,uint32(C)+8))
j=C
l=af
goto n
d:bg= *_i32(a,uint32(l1)+32)
z=l0+bg
bh=int32(*_u8(a,uint32(z)+9))
if bh==0{goto h
}
Z= *_i32(a,uint32(z))
bi= *_i32(a,uint32(Z))
aa=bi-1
*_i32(a,uint32(Z))=aa
if aa!=0{goto h
}
bj= *_i32(a,uint32(z))
Fn13802(m,bj)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
h:bl=int32(*_u8(a,uint32(l1)+27))
if bl==0{goto b
}
bm= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+bm)+8)=1
goto b
c:h= *_i32(a,uint32(c))
aQ= *_i32(a,uint32(h))
if uint32(aQ)<2{goto u
}
V=Fn13279(m,h)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=V
aS=int32(*_u8(a,uint32(h)+4))
if aS&64!=0{t=V
goto i
}
aT= *_i32(a,uint32(h))
*_i32(a,uint32(h))=aT-1
aU= *_i32(a,uint32(c))
t=aU
i:aV= *_i32(a,uint32(l1)+8)
d=Fn12280(m,t,aV,l0)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if d==0{goto d
}
aX= *_i32(a,uint32(l1)+32)
u=l0+aX
aY=int32(*_u8(a,uint32(d)+9))
if aY==0{k=d
goto j
}
aZ=int32(*_u8(a,uint32(d)+8))
if aZ==10{goto v
}
w=d
w:a6= *_i32(a,uint32(w))
*_i32(a,uint32(e)+12)=a6
k=w
j:bt= *_i64(a,uint32(u))
a7= *_i32(a,uint32(u)+8)
*_i32(a,uint32(k)+8)=a7
*_i64(a,uint32(k))=bt
n=k
x:a8=int32(*_u8(a,uint32(l1)+27))
if a8==0{goto k
}
x= *_i32(a,uint32(n))
a9= *_i32(a,uint32(n)+4)
ba= *_i32(a,uint32(l1)+12)
y=l0+ba
X= *_i32(a,uint32(n)+8)
*_i32(a,uint32(y)+8)=X
*_i32(a,uint32(y)+4)=a9
*_i32(a,uint32(y))=x
if X&65280==0{goto k
}
bb= *_i32(a,uint32(x))
*_i32(a,uint32(x))=bb+1
k:i= *_i32(a,uint32(e)+12)
if i==0{goto b
}
bc= *_i32(a,uint32(i))
Y=bc-1
*_i32(a,uint32(i))=Y
if Y==0{goto y
}
be= *_i32(a,uint32(i)+4)
if be&-1008!=0{goto b
}
Fn13207(m,i)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
goto b
o:c=j
goto c
p:E= *_i32(a,uint32(j))
F=E+8
G=int32(*_u8(a,uint32(E)+16))
if G==7{c=F
goto c
}
b=F
p=G
goto q
z:if uint32(p&255)<=2{goto A
}
Fn12279(m)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto d
r:if H!=6{goto z
}
ag= *_i32(a,uint32(l1)+8)
ah= *_i32(a,uint32(l1)+32)
Fn12277(m,b,ag,l0+ah,l1,l0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *_i32(a,uint32(l1)+32)
q=l0+aj
ak=int32(*_u8(a,uint32(q)+9))
if ak==0{goto b
}
I= *_i32(a,uint32(q))
al= *_i32(a,uint32(I))
J=al-1
*_i32(a,uint32(I))=J
if J!=0{goto b
}
am= *_i32(a,uint32(q))
Fn13802(m,am)
a=m.M
an=m.ExcPending
if an==0{goto b
}
a:return 0
s:N=16
goto t
A:if l&255!=10{goto e
}
R= *_i32(a,uint32(j))
az= *_i32(a,uint32(R)+24)
if az==0{goto e
}
aA=Fn12087(m,R)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if aA!=0{goto e
}
aC= *_i32(a,uint32(l1)+32)
s=l0+aC
aD=int32(*_u8(a,uint32(s)+9))
if aD==0{goto l
}
S= *_i32(a,uint32(s))
aE= *_i32(a,uint32(S))
T=aE-1
*_i32(a,uint32(S))=T
if T!=0{goto l
}
aF= *_i32(a,uint32(s))
Fn13802(m,aF)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
l:aH=int32(*_u8(a,uint32(l1)+27))
if aH&6==0{goto b
}
aI= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aI)+8)=0
goto b
e:g=Fn13254(m)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
*_i32(a,uint32(b))=g
aK=int32(*_u8(a,uint32(b)+8))
*_i32(a,uint32(b)+8)=775
if aK!=2{c=b
goto c
}
aL= *_i32(a,uint32(g))
*_i32(a,uint32(g))=aL+1
Fn13870(m,8192,9041323,0)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
aN= *_i32(a,uint32(g))
U=aN-1
*_i32(a,uint32(g))=U
if U!=0{c=b
goto c
}
Fn13315(m,g)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto d
u:t=h
goto i
v:v= *_i32(a,uint32(d))
a0= *_i32(a,uint32(v)+24)
if a0!=0{goto B
}
W=v+8
a5=int32(*_u8(a,uint32(v)+17))
if a5==0{k=W
goto j
}
w=W
goto w
B:a1= *_i32(a,uint32(l0)+12)
a2= *_i32(a,uint32(a1)+4)
a3=Fn12092(m,d,u,2,int32(uint32(a2)>>31),e+12)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
n=a3
goto x
y:Fn13802(m,i)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
goto b
goto b
}
func Fn12293(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aa,f,ab,q,B,C,ac,k,o,D,E,F,G,b,r,H int32
var ad,ae,af,g,ag,ah,I,ai,aj,J,K,s,ak,al,am,t int32
var an,ao,L,ap,N,aq,ar,as,O,at,au,av,aw,h,ax,ay int32
var az,aA,aB,P,aC,aD,Q,aE,aF,c,i,aG,R,aH,aI,aJ int32
var aK,u,aL,d,aM,S,T,aN,aO,l,aP,aQ,v,aR,aS,aT int32
var aU,aV,U,aW,w,aX,e,aY,aZ,p,x,a0,V,a1,n,a2 int32
var y,a3,a4,z,W,a5,j,a6,X,a7,a8,a9,ba,bb,bc,A int32
var bd,Y,be,Z,bf,bg,bh int32
aa=m.G0
f=aa-16
m.G0=f
*_i32(a,uint32(l0))=l1
*_i32(a,uint32(f)+12)=0
ab= *_i32(a,uint32(l1)+4)
q=l0+ab
B=int32(*_u8(a,uint32(q)+8))
if B==12{goto l
}
k=q
o=B
m:D=o&255
if D==7{goto n
}
if D==10{goto o
}
b=k
r=o
p:H=r&255
if H!=8{goto q
}
g= *_i32(a,uint32(b))
ag= *_i32(a,uint32(g))
*_i32(a,uint32(g))=ag+1
ah= *_i32(a,uint32(l1)+8)
I=l0+ah
ai=int32(*_u8(a,uint32(I)+8))
if ai==0{goto r
}
J=I
s:K= *_i32(a,uint32(l1)+32)
s=l0+K
ak=int32(*_u8(a,uint32(s)+8))
switch ak{case 0:goto t
default:t=s
case 10:goto u
}
f:Fn12278(m,g,J,t,l1,l0)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *_i32(a,uint32(g))
L=ao-1
*_i32(a,uint32(g))=L
if L!=0{goto b
}
Fn13596(m,g)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
b:bc= *_i32(a,uint32(l1)+4)
A=l0+bc
bd=int32(*_u8(a,uint32(A)+9))
if bd==0{goto g
}
Y= *_i32(a,uint32(A))
be= *_i32(a,uint32(Y))
Z=be-1
*_i32(a,uint32(Y))=Z
if Z!=0{goto g
}
bf= *_i32(a,uint32(A))
Fn13802(m,bf)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
g:bh= *_i32(a,uint32(l0))
m.G0=f+16
return bh+56
l:C= *_i32(a,uint32(q))
ac=int32(*_u8(a,uint32(C)+8))
k=C
o=ac
goto m
c:ba=int32(*_u8(a,uint32(l1)+27))
if ba==0{goto b
}
bb= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+bb)+8)=1
goto b
d:i= *_i32(a,uint32(c))
aG= *_i32(a,uint32(i))
if uint32(aG)<2{goto v
}
R=Fn13279(m,i)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=R
aI=int32(*_u8(a,uint32(i)+4))
if aI&64!=0{u=R
goto h
}
aJ= *_i32(a,uint32(i))
*_i32(a,uint32(i))=aJ-1
aK= *_i32(a,uint32(c))
u=aK
h:aL= *_i32(a,uint32(l1)+8)
d=Fn12284(m,u,l0+aL,l0)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if d==0{goto c
}
S= *_i32(a,uint32(l1)+32)
T=l0+S
aN=int32(*_u8(a,uint32(T)+8))
if aN==0{goto w
}
l=T
x:aP=int32(*_u8(a,uint32(d)+9))
if aP==0{e=d
goto i
}
aQ=int32(*_u8(a,uint32(d)+8))
if aQ==10{goto y
}
w=d
z:aX= *_i32(a,uint32(w))
*_i32(a,uint32(f)+12)=aX
e=w
i:aY=int32(*_u8(a,uint32(l)+8))
if aY==10{goto A
}
p=l
B:x= *_i32(a,uint32(p))
a0= *_i32(a,uint32(p)+4)
V= *_i32(a,uint32(p)+8)
*_i32(a,uint32(e)+8)=V
*_i32(a,uint32(e)+4)=a0
*_i32(a,uint32(e))=x
if V&65280==0{n=e
goto j
}
a1= *_i32(a,uint32(x))
*_i32(a,uint32(x))=a1+1
n=e
j:a2=int32(*_u8(a,uint32(l1)+27))
if a2==0{goto k
}
y= *_i32(a,uint32(n))
a3= *_i32(a,uint32(n)+4)
a4= *_i32(a,uint32(l1)+12)
z=l0+a4
W= *_i32(a,uint32(n)+8)
*_i32(a,uint32(z)+8)=W
*_i32(a,uint32(z)+4)=a3
*_i32(a,uint32(z))=y
if W&65280==0{goto k
}
a5= *_i32(a,uint32(y))
*_i32(a,uint32(y))=a5+1
k:j= *_i32(a,uint32(f)+12)
if j==0{goto b
}
a6= *_i32(a,uint32(j))
X=a6-1
*_i32(a,uint32(j))=X
if X==0{goto C
}
a8= *_i32(a,uint32(j)+4)
if a8&-1008!=0{goto b
}
Fn13207(m,j)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
goto b
n:c=k
goto d
o:E= *_i32(a,uint32(k))
F=E+8
G=int32(*_u8(a,uint32(E)+16))
if G==7{c=F
goto d
}
b=F
r=G
goto p
D:if uint32(r&255)<=2{goto E
}
Fn12279(m)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
Q= *_i32(a,uint32(l1)+8)
aE=int32(*_u8(a,uint32(l0+Q)+8))
if aE!=0{goto c
}
Fn12090(m,Q,l0)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto c
q:if H!=6{goto D
}
ad= *_i32(a,uint32(l1)+8)
ae= *_i32(a,uint32(l1)+32)
Fn12277(m,b,l0+ad,l0+ae,l1,l0)
a=m.M
af=m.ExcPending
if af==0{goto b
}
a:return 0
r:Fn12086(m,l0)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
J=28089048
goto s
u:am= *_i32(a,uint32(s))
t=am+8
goto f
t:Fn12090(m,K,l0)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
t=28089048
goto f
E:if o&255!=10{goto e
}
N= *_i32(a,uint32(k))
aq= *_i32(a,uint32(N)+24)
if aq==0{goto e
}
ar=Fn12087(m,N)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar!=0{goto e
}
O= *_i32(a,uint32(l1)+8)
at=int32(*_u8(a,uint32(l0+O)+8))
if at==0{goto F
}
G:av=int32(*_u8(a,uint32(l1)+27))
if av&6==0{goto b
}
aw= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aw)+8)=0
goto b
e:h=Fn13254(m)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
*_i32(a,uint32(b))=h
ay=int32(*_u8(a,uint32(b)+8))
*_i32(a,uint32(b)+8)=775
if ay!=2{c=b
goto d
}
az= *_i32(a,uint32(h))
*_i32(a,uint32(h))=az+1
Fn13870(m,8192,9041323,0)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB= *_i32(a,uint32(h))
P=aB-1
*_i32(a,uint32(h))=P
if P!=0{c=b
goto d
}
Fn13315(m,h)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto c
F:Fn12090(m,O,l0)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto G
v:u=i
goto h
w:Fn12090(m,S,l0)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
l=28089048
goto x
y:v= *_i32(a,uint32(d))
aR= *_i32(a,uint32(v)+24)
if aR!=0{goto H
}
U=v+8
aW=int32(*_u8(a,uint32(v)+17))
if aW==0{e=U
goto i
}
w=U
goto z
H:aS= *_i32(a,uint32(l0)+12)
aT= *_i32(a,uint32(aS)+4)
aU=Fn12092(m,d,l,8,int32(uint32(aT)>>31),f+12)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
n=aU
goto j
A:aZ= *_i32(a,uint32(l))
p=aZ+8
goto B
C:Fn13802(m,j)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
goto b
goto b
}
func Fn12319(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var au,av,aw,e,R,S,T,ax,ay,b,c,U,az,aA,p,aB int32
var q,aC,aD,h,aE,w,aF,aG,d,x,aH,aI,aJ,aK,i,V int32
var aL,W,aM,y,z,aN,X,A,Y,r,s,Z,aO,aP,aa,B int32
var ab,C,t,ac,aQ,aR,aS,ad,ae,aT,aU,D,af,aV,j,aW int32
var aX,aY,aZ,E,a0,a1,F,ag,a2,G,a3,ah,a4,a5,H,ai int32
var I,a6,a7,a8,f,a9,ba,J,bb,bc,bd,be,bf,aj,bg,K int32
var bh,g,bi,bj,u,L,bk,ak,bl,n,bm,N,bn,bo,O,al int32
var bp,k,bq,br,bs,bt,am,bu,bv,bw,bx,by,bz,P,bA,o int32
var an,ao,ap,bB,Q,aq,bC,v,bD,ar,bE,l,bF,as,bG,bH int32
var bI,bJ int32
var at,bK,bL int64
_,_=aJ,aX
au=m.G0
av=m.G4
if au-av<65536{goto n
}
aw=m.G0
e=aw-16
m.G0=e
*_i32(a,uint32(l0))=l1
R=0
*_i32(a,uint32(e)+12)=R
S= *_i32(a,uint32(l1)+32)
T=l0+S
ax=int32(*_u8(a,uint32(T)+8))
if ax==R{goto o
}
b=T
p:c= *_i32(a,uint32(l0)+16)
U= *_i32(a,uint32(c)+16)
az= *_i32(a,uint32(l0)+40)
aA= *_i32(a,uint32(l1)+16)
p=az+aA
aB= *_i32(a,uint32(p))
if U!=aB{k=c
goto c
}
q= *_i32(a,uint32(p)+4)
if 16<=q{goto q
}
if q<0{goto r
}
if q&4==0{k=c
goto c
}
G= *_i32(a,uint32(p)+8)
a3= *_i32(a,uint32(G)+28)
if a3&33554431!=0{goto s
}
ah=0
t:a4= *_i32(a,uint32(G))
H=ah
ai=a4
u:I=c+ai
a6=int32(*_u8(a,uint32(I)+8))
if a6==0{k=c
goto c
}
if H==0{f=I
goto f
}
a7=Fn12308(m,H,I,b,e+12,0,l0)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
P=a7
v:bA=int32(*_u8(a,uint32(l1)+27))
if bA==0{goto b
}
if P==0{goto b
}
o=P
w:an= *_i32(a,uint32(o)+8)
if an&65280==0{v=o
goto g
}
if an&255==10{goto x
}
Q=o
y:aq= *_i32(a,uint32(Q))
bC= *_i32(a,uint32(aq))
*_i32(a,uint32(aq))=bC+1
v=Q
g:bL= *_i64(a,uint32(v))
bD= *_i32(a,uint32(l1)+12)
ar=l0+bD
bE= *_i32(a,uint32(v)+8)
*_i32(a,uint32(ar)+8)=bE
*_i64(a,uint32(ar))=bL
b:l= *_i32(a,uint32(e)+12)
if l==0{goto d
}
bF= *_i32(a,uint32(l))
as=bF-1
*_i32(a,uint32(l))=as
if as==0{goto z
}
bH= *_i32(a,uint32(l)+4)
if bH&-1008!=0{goto d
}
Fn13207(m,l)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
d:bJ= *_i32(a,uint32(l0))
m.G0=e+16
return bJ+56
n:base.Wasm_trap_unreachable()
for{}
o:Fn12090(m,S,l0)
a=m.M
ay=m.ExcPending
if ay==0{b=28089048
goto p
}
a:return 0
c:bq= *_i32(a,uint32(l1)+8)
br= *_i32(a,uint32(bq))
bs=int32(*_u8(a,uint32(b)+8))
if bs==10{goto A
}
am=b
B:bu= *_i32(a,uint32(l0)+40)
bv= *_i32(a,uint32(l1)+16)
bw= *_i32(a,uint32(k)+20)
bx= *_i32(a,uint32(bw)+24)
by=m.T0[bx].(func(*base.Module,int32,int32,int32,int32)int32)(m,k,br,am,bu+bv)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
P=by
goto v
f:a9=int32(*_u8(a,uint32(f)+9))
if a9==0{g=f
goto h
}
ba=int32(*_u8(a,uint32(f)+8))
if ba==10{goto C
}
K=f
D:bh= *_i32(a,uint32(K))
*_i32(a,uint32(e)+12)=bh
g=K
h:bi=int32(*_u8(a,uint32(b)+8))
if bi==10{goto E
}
u=b
F:L= *_i32(a,uint32(u))
bk= *_i32(a,uint32(u)+4)
ak= *_i32(a,uint32(u)+8)
*_i32(a,uint32(g)+8)=ak
*_i32(a,uint32(g)+4)=bk
*_i32(a,uint32(g))=L
if ak&65280==0{n=g
goto i
}
bl= *_i32(a,uint32(L))
*_i32(a,uint32(L))=bl+1
n=g
i:bm=int32(*_u8(a,uint32(l1)+27))
if bm==0{goto b
}
N= *_i32(a,uint32(n))
bn= *_i32(a,uint32(n)+4)
bo= *_i32(a,uint32(l1)+12)
O=l0+bo
al= *_i32(a,uint32(n)+8)
*_i32(a,uint32(O)+8)=al
*_i32(a,uint32(O)+4)=bn
*_i32(a,uint32(O))=N
if al&65280==0{goto b
}
bp= *_i32(a,uint32(N))
*_i32(a,uint32(N))=bp+1
goto b
q:aC= *_i32(a,uint32(p)+8)
H=aC
ai=q
goto u
G:a5=int32(*_u8(a,uint32(l1)+27))
if a5==0{goto b
}
o=28089048
goto w
r:aD= *_i32(a,uint32(l1)+8)
h= *_i32(a,uint32(aD))
aE= *_i32(a,uint32(c)+12)
if 1073741824<=uint32(aE){goto H
}
d=c
x=U
I:aH= *_i32(a,uint32(x)+244)
if aH!=0{goto j
}
aI=int32(*_u8(a,uint32(x)+17))
if aI&128==0{goto j
}
aJ=Fn13538(m,d)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
j:i= *_i32(a,uint32(d)+24)
if i!=0{goto J
}
K:ac= *_i32(a,uint32(d)+16)
aQ= *_i32(a,uint32(ac)+244)
if aQ!=0{k=d
goto c
}
aR=int32(*_u8(a,uint32(ac)+17))
if aR&128==0{k=d
goto c
}
aS=int32(*_u8(a,uint32(b)+8))
if aS==10{goto L
}
aU=int32(*_u8(a,uint32(b)+9))
if aU==0{j=b
goto k
}
D=b
M:af= *_i32(a,uint32(D))
aV= *_i32(a,uint32(af))
*_i32(a,uint32(af))=aV+1
j=D
k:aW= *_i32(a,uint32(d)+24)
aX=Fn13285(m,aW,h,j)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
aZ=int32(*_u8(a,uint32(l1)+27))
if aZ==0{goto b
}
E= *_i32(a,uint32(j))
a0= *_i32(a,uint32(j)+4)
a1= *_i32(a,uint32(l1)+12)
F=l0+a1
ag= *_i32(a,uint32(j)+8)
*_i32(a,uint32(F)+8)=ag
*_i32(a,uint32(F)+4)=a0
*_i32(a,uint32(F))=E
if ag&65280==0{goto b
}
a2= *_i32(a,uint32(E))
*_i32(a,uint32(E))=a2+1
goto b
H:w=Fn13494(m,c)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if w==0{goto G
}
aG= *_i32(a,uint32(w)+16)
d=w
x=aG
goto I
J:V= *_i32(a,uint32(i))
if 2<=uint32(V){goto N
}
y=i
O:z= *_i32(a,uint32(y)+16)
aN= *_i32(a,uint32(y)+12)
at= *_i64(a,uint32(h)+8)
X= *_i32(a,uint32(z+(aN|base.I32_wrap_i64(at))<<2))
if X== -1{goto P
}
A=X+z
Y= *_i32(a,uint32(A)+24)
if Y==h{C=A
goto l
}
r=A
s=Y
Q:bK= *_i64(a,uint32(r)+16)
if bK!=at{goto e
}
if s==0{goto e
}
Z= *_i32(a,uint32(s)+16)
aO= *_i32(a,uint32(h)+16)
if Z!=aO{goto e
}
aP=Fn37983(m,s+20,h+20,Z)
a=m.M
if aP==0{C=r
goto l
}
e:aa= *_i32(a,uint32(r)+12)
if aa== -1{goto R
}
B=aa+z
ab= *_i32(a,uint32(B)+24)
if ab!=h{r=B
s=ab
goto Q
}
C=B
l:t=C
m:if t!=0{f=t
goto f
}
goto K
N:aL=int32(*_u8(a,uint32(i)+4))
if aL&64==0{goto S
}
T:W=Fn13279(m,i)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
*_i32(a,uint32(d)+24)=W
y=W
goto O
S: *_i32(a,uint32(i))=V-1
goto T
P:t=0
goto m
R:t=0
goto m
L:ad= *_i32(a,uint32(b))
ae=ad+8
aT=int32(*_u8(a,uint32(ad)+17))
if aT!=0{D=ae
goto M
}
j=ae
goto k
s:ah=G
goto t
C:J= *_i32(a,uint32(f))
bb= *_i32(a,uint32(J)+24)
if bb!=0{goto U
}
aj=J+8
bg=int32(*_u8(a,uint32(J)+17))
if bg==0{g=aj
goto h
}
K=aj
goto D
U:bc= *_i32(a,uint32(l0)+12)
bd= *_i32(a,uint32(bc)+4)
be=Fn12092(m,f,b,8,int32(uint32(bd)>>31),e+12)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
n=be
goto i
E:bj= *_i32(a,uint32(b))
u=bj+8
goto F
A:bt= *_i32(a,uint32(b))
am=bt+8
goto B
x:ao= *_i32(a,uint32(o))
ap=ao+8
bB=int32(*_u8(a,uint32(ao)+17))
if bB==0{v=ap
goto g
}
Q=ap
goto y
z:Fn13802(m,l)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
goto d
goto d
}
func Fn12947(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var U,V,W,h,d,X,t,Y,Z,j,aa,u,ab,v,ac,ad int32
var ae,af,ag,ah,e,ai,aj,ak,w,al,x,am,k,an,y,ao int32
var z,ap,aq,b,i,A,ar,as,at,l,au,B,av,C,aw,ax int32
var ay,D,az,aA,aB,aC,aD,aE,aF,E,aG,g,F,G,H,n int32
var aH,aI,aJ,o,I,aK,aL,aM,aN,aO,aP,p,aQ,aR,q,J int32
var aS,c,aT,aU,r,aV,K,aW,L,aX,aY,N,O,aZ,a0,a1 int32
var a2,a3,a4,P,a5,a6,a7,Q,a8,a9,ba,bb,bc,bd,R,be int32
var bf,s,bg,S,bh,T,bi,bj,bk,bl,bm,bn,bo,bp,f int32
var bq int64
U=m.G0
V=m.G4
if U-V<65536{goto l
}
W=m.G0
h=W-16
m.G0=h
*_i32(a,uint32(l0))=l1
d= *_i32(a,uint32(l0)+8)
X=int32(*_u8(a,uint32(d)+204))
if X&2!=0{goto m
}
ah= *_i32(a,uint32(l1)+4)
e=l0+ah
ai=int32(*_u8(a,uint32(e)+8))
switch ai-7{case 0:goto n
case 1:goto o
default:}
p:R=0
Fn13876(m,R,8592899,R)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
bf= *_i32(a,uint32(l1)+4)
s=l0+bf
bg=int32(*_u8(a,uint32(s)+9))
if bg==0{goto d
}
S= *_i32(a,uint32(s))
bh= *_i32(a,uint32(S))
T=bh-1
*_i32(a,uint32(S))=T
if T!=0{goto d
}
bi= *_i32(a,uint32(s))
Fn13802(m,bi)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
d:bk=int32(*_u8(a,uint32(l1)+27))
if bk&6!=0{goto q
}
r:bm= *_i32(a,uint32(l0))
f=bm
b:m.G0=h+16
return f
l:base.Wasm_trap_unreachable()
for{}
m:t=0
Fn13876(m,t,8642639,t)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z= *_i32(a,uint32(l1)+4)
j=l0+Z
aa=int32(*_u8(a,uint32(j)+9))
if aa==0{goto e
}
u= *_i32(a,uint32(j))
ab= *_i32(a,uint32(u))
v=ab-1
*_i32(a,uint32(u))=v
if v!=0{goto e
}
ac= *_i32(a,uint32(j))
Fn13802(m,ac)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
e:ae=int32(*_u8(a,uint32(l1)+27))
if ae&6!=0{goto s
}
t:ag= *_i32(a,uint32(l0))
f=ag
goto b
a:return 0
s:af= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+af)+8)=0
goto t
c:bo=int32(*_u8(a,uint32(l1)+27))
if bo!=0{goto u
}
v: *_i32(a,uint32(l0))=l1
*_i32(a,uint32(d)+104)=0
f=1
goto b
w:Fn13225(m,d,b)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
goto c
o:b= *_i32(a,uint32(e))
i= *_i32(a,uint32(b)+16)
A= *_i32(a,uint32(i)+296)
if A==0{goto p
}
ar= *(*int32)(unsafe.Add(a,_consts[93]))
if ar==i{goto x
}
c=m.T0[A].(func(*base.Module,int32,int32,int32)int32)(m,i,e,0)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aU= *_i32(a,uint32(l1)+4)
r=l0+aU
aV=int32(*_u8(a,uint32(r)+9))
if aV==0{goto f
}
K= *_i32(a,uint32(r))
aW= *_i32(a,uint32(K))
L=aW-1
*_i32(a,uint32(K))=L
if L!=0{goto f
}
aX= *_i32(a,uint32(r))
Fn13802(m,aX)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
f:N= *(*int32)(unsafe.Add(a,_consts[0]))
if N!=0{goto y
}
O=c
z:if O==0{goto A
}
*_i64(a,uint32(c)+72)=0
a4= *_i32(a,uint32(c)+64)
P= *_i32(a,uint32(a4)+20)
if P==0{goto g
}
m.T0[P].(func(*base.Module,int32))(m,c)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
a6= *(*int32)(unsafe.Add(a,_consts[0]))
if a6==0{goto g
}
a7= *_i32(a,uint32(c))
Q=a7-1
*_i32(a,uint32(c))=Q
if Q==0{goto B
}
a9= *_i32(a,uint32(c)+4)
if a9&-1008!=0{goto h
}
Fn13207(m,c)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
h:bb=int32(*_u8(a,uint32(l1)+27))
if bb&6!=0{goto C
}
D:bd= *_i32(a,uint32(l0))
f=bd
goto b
n:bq= *_i64(a,uint32(e))
aj= *_i32(a,uint32(e)+8)
*_i32(a,uint32(d)+128)=aj
*_i64(a,uint32(d)+120)=bq
ak=int32(*_u8(a,uint32(e)+9))
if ak!=0{goto E
}
F:x=0
*_i32(a,uint32(d)+132)=x
am= *_i32(a,uint32(l1)+4)
k=l0+am
an=int32(*_u8(a,uint32(k)+9))
if an==x{goto c
}
y= *_i32(a,uint32(k))
ao= *_i32(a,uint32(y))
z=ao-1
*_i32(a,uint32(y))=z
if z!=0{goto c
}
ap= *_i32(a,uint32(k))
Fn13802(m,ap)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto c
E:w= *_i32(a,uint32(e))
al= *_i32(a,uint32(w))
*_i32(a,uint32(w))=al+1
goto F
x:as= *_i32(a,uint32(b))
*_i32(a,uint32(b))=as+1
at= *_i32(a,uint32(l1)+4)
l=l0+at
au=int32(*_u8(a,uint32(l)+9))
if au==0{goto i
}
B= *_i32(a,uint32(l))
av= *_i32(a,uint32(B))
C=av-1
*_i32(a,uint32(B))=C
if C!=0{goto i
}
aw= *_i32(a,uint32(l))
Fn13802(m,aw)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
i:ay= *_i32(a,uint32(b)+48)
if ay==0{goto G
}
aE=int32(*_u8(a,uint32(b)+96))
if aE==0{goto H
}
aP=int32(*_u8(a,uint32(l1)+27))
if aP==0{goto j
}
p= *_i32(a,uint32(b)+88)
aQ= *_i32(a,uint32(b)+92)
aR= *_i32(a,uint32(l1)+12)
q=l0+aR
J= *_i32(a,uint32(b)+96)
*_i32(a,uint32(q)+8)=J
*_i32(a,uint32(q)+4)=aQ
*_i32(a,uint32(q))=p
if J&65280==0{goto j
}
aS= *_i32(a,uint32(p))
*_i32(a,uint32(p))=aS+1
j:f=l1+28
goto b
G:D=0
Fn13876(m,D,8879912,D)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
Fn13803(m,e)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB=int32(*_u8(a,uint32(l1)+27))
if aB&6!=0{goto I
}
J:aD= *_i32(a,uint32(l0))
f=aD
goto b
I:aC= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aC)+8)=0
goto J
H:aF= *_i32(a,uint32(b)+136)
if aF==0{o=b
goto k
}
E= *_i32(a,uint32(b)+148)
if E==0{goto K
}
n=E
L:aH= *_i32(a,uint32(n)+48)
if aH!=0{o=n
goto k
}
aI=Fn13227(m,b)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
o=aI
k:if d!=o{goto w
}
I=0
Fn13876(m,I,8708565,I)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
Fn13803(m,e)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM=int32(*_u8(a,uint32(l1)+27))
if aM&6!=0{goto M
}
N:aO= *_i32(a,uint32(l0))
f=aO
goto b
K:aG= *_i32(a,uint32(b)+136)
g=aG
O:F= *_i32(a,uint32(g)+136)
if F!=0{g=F
goto O
}
G= *_i32(a,uint32(g)+148)
if G!=0{goto P
}
Q: *_i32(a,uint32(g)+148)=b
*_i32(a,uint32(b)+148)=g
n=g
goto L
P:H=0
*_i32(a,uint32(G)+148)=H
*_i32(a,uint32(g)+148)=H
goto Q
M:aN= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aN)+8)=0
goto N
y:O=0
goto z
A:if N==0{goto R
}
S:a1=int32(*_u8(a,uint32(l1)+27))
if a1&6!=0{goto T
}
U:a3= *_i32(a,uint32(l0))
f=a3
goto b
R:aZ= *_i32(a,uint32(i)+4)
*_i32(a,uint32(h))=aZ
Fn13876(m,0,8642025,h)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
goto S
T:a2= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+a2)+8)=0
goto U
g: *_i32(a,uint32(d)+128)=776
*_i32(a,uint32(d)+120)=c
goto c
B:Fn13596(m,c)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
goto h
C:bc= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+bc)+8)=0
goto D
q:bl= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+bl)+8)=0
goto r
u:bp= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+bp)+8)=1
goto v
}
func Fn13241(m*base.Module,l0 int32){a:=m.M
var G,H,d,I,J,K,u,as,at,au,v,c,av,aw,ax,ay int32
var az,i,j,L,N,aA,w,O,aB,aC,k,P,aD,aE,aF,Q int32
var l,x,aG,aH,aI,aJ,aK,b,R,aL,e,aM,aN,S,T,aO int32
var aP,n,U,aQ,aR,V,aS,aT,aU,y,W,X,Y,aV,Z,aW int32
var aX,aY,aa,ab,o,aZ,a0,a1,a2,a3,g,ac,a4,h,z,A int32
var a5,a6,a7,B,ad,p,C,ae,D,a8,q,af,a9,ba,bb,bc int32
var ag,r,s,E,ah,bd,ai,t,F,be,bf,bg,bh,bi,aj,bj int32
var bk,ak,bl,al,am,bm,an,ao,ap,bn,bo,bp,f,bq,aq,br int32
var bs,bt,ar,bu int32
_=aM
G= *_i32(a,uint32(l0)+136)
if G==0{v=l0
goto g
}
H= *_i32(a,uint32(l0)+148)
if H==0{goto o
}
u=H
p:as= *_i32(a,uint32(u)+48)
if as!=0{v=u
goto g
}
at=Fn13227(m,l0)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
v=at
g:c= *_i32(a,uint32(l0)+48)
av=int32(*_u8(a,uint32(v)+204))
if av&16==0{goto h
}
aw=m.G0
ax=m.G4
if aw-ax<65536{goto q
}
ay=m.G0
m.G0=ay-32
az=int32(*_u8(a,uint32(l0)+204))
if az&16!=0{goto r
}
i=l0
s:j=0
L= *_i32(a,uint32(i)+140)
if L==j{l=j
goto d
}
if L==1{goto t
}
w= *_i32(a,uint32(i)+144)
O= *_i32(a,uint32(w)+20)
if O==0{l=j
goto d
}
aB= *_i32(a,uint32(w)+8)
aC= *_i32(a,uint32(w)+16)
k=aC
P=O
u:aD=int32(*_u8(a,uint32(k+8)))
if aD==0{goto i
}
aE= *_i32(a,uint32(k))
aF=Fn13244(m,aE)
a=m.M
if aF==0{goto i
}
x=1
j:aG=m.G0
m.G0=aG+32
if x==0{goto h
}
aH=int32(*_u8(a,uint32(l0)+204))
aI=aH|2
*_u8(a,uint32(l0)+204)=uint8(aI)
return
o:d=G
v:I= *_i32(a,uint32(d)+136)
if I!=0{d=I
goto v
}
J= *_i32(a,uint32(d)+148)
if J!=0{goto w
}
x: *_i32(a,uint32(d)+148)=l0
*_i32(a,uint32(l0)+148)=d
u=d
goto p
w:K=0
*_i32(a,uint32(J)+148)=K
*_i32(a,uint32(d)+148)=K
goto x
a:return
h:aJ=int32(*_u8(a,uint32(l0)+128))
if aJ!=0{goto y
}
z:b= *_i32(a,uint32(l0)+136)
if b!=0{goto A
}
aa= *_i32(a,uint32(l0)+148)
if aa==0{goto e
}
ab=0
*_i32(a,uint32(aa)+148)=ab
*_i32(a,uint32(l0)+148)=ab
e:if c==0{goto k
}
o= *_i32(a,uint32(c)+12)
aZ=int32(*_u8(a,uint32(o)+5))
if aZ&128==0{goto k
}
a0=int32(*(*uint8)(unsafe.Add(a,_consts[94])))
if a0!=1{goto B
}
k:Fn13221(m,l0,0)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
return
q:base.Wasm_trap_unreachable()
for{}
r:x=1
goto j
d:x=l
goto j
t:N= *_i32(a,uint32(i)+144)
aA=int32(*_u8(a,uint32(N)+204))
if aA&16==0{i=N
goto s
}
l=1
goto d
C:l=j
goto d
i:Q=P-1
if Q!=0{k=k+(32-aB<<2&16)
P=Q
goto u
}
goto C
y:Fn13803(m,l0+120)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
*_i32(a,uint32(l0)+128)=0
goto z
A:R=1
aL= *_i32(a,uint32(b)+140)
if aL==R{goto D
}
e= *_i32(a,uint32(b)+144)
aM=Fn13312(m,e,base.I64_extend_i32_u(l0))
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
S= *_i32(a,uint32(b)+140)
if S!=2{y=S
goto l
}
T= *_i32(a,uint32(e)+20)
if T==0{goto m
}
aO= *_i32(a,uint32(e)+8)
aP= *_i32(a,uint32(e)+16)
n=aP
U=T
E:aQ=int32(*_u8(a,uint32(n+8)))
if aQ!=0{goto F
}
V=U-1
if V!=0{n=n+(32-aO<<2&16)
U=V
goto E
}
m:Fn13313(m,e)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
Fn11415(m,e)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aU= *_i32(a,uint32(b)+140)
y=aU
l: *_i32(a,uint32(b)+140)=y-1
W= *_i32(a,uint32(l0)+148)
if W!=0{goto G
}
H:Y=0
*_i32(a,uint32(l0)+136)=Y
aV= *_i32(a,uint32(b))
Z=aV-1
*_i32(a,uint32(b))=Z
if Z==Y{goto I
}
aX= *_i32(a,uint32(b)+4)
if aX&-1008!=0{goto e
}
Fn13207(m,b)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
goto e
D: *_i32(a,uint32(b)+144)=0
y=R
goto l
F:aR= *_i32(a,uint32(n))
*_i32(a,uint32(b)+144)=aR
goto m
G:X=0
*_i32(a,uint32(W)+148)=X
*_i32(a,uint32(l0)+148)=X
goto H
I:Fn13596(m,b)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
goto e
B:a2= *_i32(a,uint32(c))
a3= *_i32(a,uint32(o)+68)
g=base.I32_div_s(a2-a3,int32(28))
ac= *_i32(a,uint32(o)+92)
if ac==0{goto b
}
a4= *_i32(a,uint32(o)+100)
h=a4
z=0
A= -1
J:a5= *_i32(a,uint32(h))
if uint32(a5)<=uint32(g){goto K
}
p=A
L:if p== -1{goto b
}
C=p<<4|8
ae=p+1
M:D= *_i32(a,uint32(c)+12)
a8= *_i32(a,uint32(D)+100)
q=a8+C
af= *_i32(a,uint32(q))
if uint32(g)<uint32(af){goto N
}
al= *_i32(a,uint32(q+4))
if uint32(al)<=uint32(g){goto c
}
am= *_i32(a,uint32(D)+68)
bm= *_i32(a,uint32(am+al*28)+4)
an=c+bm
ao= *_i32(a,uint32(an)+12)
if ao== -1{goto n
}
ap=am+ao*28
bn=int32(*_u8(a,uint32(ap)+26))
if bn&6==0{goto n
}
bo= *_i32(a,uint32(ap)+8)
Fn13803(m,c+bo)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
n:f= *_i32(a,uint32(an))
if f==0{goto c
}
bq= *_i32(a,uint32(f))
aq=bq-1
*_i32(a,uint32(f))=aq
if aq==0{goto O
}
bs= *_i32(a,uint32(f)+4)
if bs&-1008!=0{goto c
}
Fn13207(m,f)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
c:ar=ae-1
if ar!=0{C=C-16
ae=ar
goto M
}
b:Fn13221(m,l0,0)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
return
K:a6= *_i32(a,uint32(h+4))
if uint32(a6)<=uint32(g){goto P
}
Q:B=z
R:ad=z+1
if ac!=ad{h=h+16
z=ad
A=B
goto J
}
p=B
goto L
P:a7= *_i32(a,uint32(h+12))
if uint32(a7)<=uint32(g){B=A
goto R
}
goto Q
N:a9= *_i32(a,uint32(D)+68)
ba= *_i32(a,uint32(q+4))
bb= *_i32(a,uint32(a9+ba*28)+4)
Fn13222(m,l0,c,af)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
ag=bb+c
r=0
s= *(*int32)(unsafe.Add(a,_consts[0]))
if s!=0{goto S
}
F=r
T: *_i32(a,uint32(ag)+12)= -1
*_i32(a,uint32(ag))=0
be= *_i32(a,uint32(c)+12)
bf= *_i32(a,uint32(be)+68)
bg=int32(*_u8(a,uint32(l0)+204))
bh=bg|2
*_u8(a,uint32(l0)+204)=uint8(bh)
bi= *_i32(a,uint32(q))
aj=28
*_i32(a,uint32(c))=bf+bi*aj-aj
Fn13228(m,l0)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if s==0{goto b
}
if F!=0{goto U
}
V:ak= *(*int32)(unsafe.Add(a,_consts[0]))
if ak!=0{goto W
}
*(*int32)(unsafe.Add(a,_consts[0]))=s
goto b
S:E= *(*int32)(unsafe.Add(a,_consts[87]))
if E==0{t=r
goto f
}
ah= *_i32(a,uint32(E))
if ah==0{t=r
goto f
}
bd=int32(*_u8(a,uint32(ah)+24))
if bd!=149{t=r
goto f
}
ai= *(*int32)(unsafe.Add(a,_consts[95]))
*_i32(a,uint32(E))=ai
t=ai
f: *(*int32)(unsafe.Add(a,_consts[0]))=0
F=t
goto T
U: *(*int32)(unsafe.Add(a,_consts[95]))=F
bk= *(*int32)(unsafe.Add(a,_consts[87]))
*_i32(a,uint32(bk))=28089832
goto V
W:Fn11962(m,ak,s)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
goto b
O:Fn13596(m,f)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
goto c
goto c
}
func Fn13340(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var aa,ab,cH,cI,cJ,cK,cL,cM,ac,ad,aU,l,ae,af,aV,ag int32
var aW,cN,K,L,cO,aX,cP,ah,ai,aY,N,aj,ak,cQ,al,aZ int32
var am,O,cR,cS,a0,a1,cT,cU,an,a2,cV,ao,cW,ap,n,a3 int32
var cX,a4,cY,cZ,c0,a5,c1,aq,c2,c3,c4,c5,a6,c6,a7,c7 int32
var c8,c9,da,db,a8,ar,dc,P,a9,c,d,ba,bb,dd,bc,bd int32
var de,be,df,dg,bf,bg,bh,bi,bj,Q,R,bk,bl,dh,bm,bn int32
var di,dj,dk,bo,dl,as,dm,dn,bp,do,bq,br,dp,bs,dq,bt int32
var at,au,bu,bv,dr,bw,S,bx,ds,by,bz,bA,bB,e,dt,du int32
var dv,dw,bC,dx,bD,bE,dy,x,y,dz,bF,T,bG,bH,dA,dB int32
var bI,dC,dD,dE,bJ,dF,dG,U,bK,av,dH,dI,bL,dJ,dK,dL int32
var aw,ax,bM,dM,b,f,z,dN,bN,o,ay,bO,p,j,bP,dO int32
var dP,bQ,dQ,dR,dS,bR,dT,az,aA,bS,bT,bU,A,aB,bV,bW int32
var dU,dV,aC,bX,bY,bZ,b0,aD,q,B,dW,aE,b1,b2,C,dX int32
var aF,b3,b4,aG,b5,aH,b6,k,D,b7,E,g,r,b8,dY,dZ int32
var b9,d0,d1,d2,ca,d3,h,V,F,aI,cb,cc,aJ,d4,cd,G int32
var d5,d6,d7,W,s,d8,ce,d9,ea,cf,eb,cg,i,aK,ec,aL int32
var ch,ci,aM,X,H,t,ed,aN,cj,ck,I,ee,aO,cl,cm,aP int32
var cn,co,Y,u,cp,cq,cr,aQ,cs,aR,ct,J,Z,ef,cu,v int32
var aS,cv,cw,eg,eh,ei,cx,w,ej,cy,ek,el,cz,em,cA int32
var cB,en,eo,ep,eq,cC,aT,cD,cE,er,es,et,eu,ev,ew,cF int64
var ex,cG int64
_,_=cK,c8
aa=0
cB=0
ab= *_i32(a,uint32(l0)+24)
if 1<uint32(ab){goto c
}
if l3==0{goto d
}
if ab==0{goto d
}
if l1!=309{goto c
}
cH=int32(*_u8(a,uint32(l0)+8))
if cH&4==0{goto c
}
cI= *_i32(a,uint32(l0)+20)
if cI!=1{goto c
}
*_i64(a,uint32(l0)+40)=1
*_i32(a,uint32(l0)+32)=0
return
d:return
c:cJ=int32(*_u8(a,uint32(l0)+8))
if cJ&4!=0{goto v
}
ac=ab
w:ad= *_i32(a,uint32(l0)+20)
if ac!=ad{goto x
}
if ac==0{goto y
}
aj=aa
ak=12
z:cQ= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(cQ+ak))=aj
al=aj+1
aZ= *_i32(a,uint32(l0)+20)
if uint32(al)<uint32(aZ){aj=al
ak=ak+32
goto z
}
am=aZ
O=al
i:cR=int32(*_u8(a,uint32(l0)+8))
if cR&4==0{goto A
}
an=am
B:a2= *_i32(a,uint32(l0)+16)
if l3!=0{goto C
}
c5= *_i32(a,uint32(l0)+8)
if c5&4!=0{goto D
}
a6=6632
E:m.T0[l1].(func(*base.Module,int32,int32,int32,int32,int32))(m,a2,an,32,l2,a6)
a=m.M
c6=m.ExcPending
if c6!=0{goto b
}
a7=0
*_i32(a,uint32(l0)+32)=a7
c7=int32(*_u8(a,uint32(l0)+8))
if c7&4==a7{goto F
}
c8=Fn13267(m,l0,0)
a=m.M
c9=m.ExcPending
if c9!=0{goto b
}
return
v:cK=Fn13267(m,l0,0)
a=m.M
cL=m.ExcPending
if cL==0{cM= *_i32(a,uint32(l0)+24)
ac=cM
goto w
}
b:return
x:aU=0
if ad!=0{goto G
}
N=aU
H: *_i32(a,uint32(l0)+20)=N
am=N
O=N
goto i
G:l=aU
ae=8
af=aa
aV=ad
I:ag= *_i32(a,uint32(l0)+16)
aW=ag+ae
cN=int32(*_u8(a,uint32(aW)))
if cN!=0{goto J
}
ah=l
ai=aV
K:aY=af+1
if uint32(aY)<uint32(ai){l=ah
ae=ae+32
af=aY
aV=ai
goto I
}
N=ah
goto H
J:if l!=af{goto L
}
aX=ag
M: *_i32(a,uint32(aX+l<<5)+12)=l
cP= *_i32(a,uint32(l0)+20)
ah=l+1
ai=cP
goto K
L:K=ag+l<<5
L=aW-8
en= *_i64(a,uint32(L)+24)
*_i64(a,uint32(K)+24)=en
eo= *_i64(a,uint32(L)+16)
*_i64(a,uint32(K)+16)=eo
ep= *_i64(a,uint32(L)+8)
*_i64(a,uint32(K)+8)=ep
eq= *_i64(a,uint32(L))
*_i64(a,uint32(K))=eq
cO= *_i32(a,uint32(l0)+16)
aX=cO
goto M
y:am=0
O=aa
goto i
A:cS= *_i32(a,uint32(l0)+12)
a0=cS<<2
a1=0-a0
if a1!=0{goto N
}
O:cU= *_i32(a,uint32(l0)+20)
an=cU
goto B
N:cT= *_i32(a,uint32(l0)+16)
base.MemoryFill(m,cT+a0,int32(255),a1)
goto O
F:as=0
dm= *_i32(a,uint32(l0)+24)
if dm==as{goto P
}
dx= *_i32(a,uint32(l0)+12)
bD=dx<<2
bE=0-bD
if bE!=0{goto Q
}
R:x= *_i32(a,uint32(l0)+16)
y= *_i32(a,uint32(l0)+20)
dz= *_i32(a,uint32(l0)+24)
if y==dz{goto S
}
dG=int32(*_u8(a,uint32(x)+8))
if dG==0{goto T
}
U=0
bK=as
U:av=U+x
dH= *_i32(a,uint32(l0)+12)
dI= *_i32(a,uint32(av+16))
bL=(dH|dI)<<2
dJ= *_i32(a,uint32(l0)+16)
dK= *_i32(a,uint32(bL+dJ))
*_i32(a,uint32(av+12))=dK
dL= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(dL+bL))=U
aw=bK+1
ax= *_i32(a,uint32(l0)+20)
if uint32(ax)<=uint32(aw){goto V
}
bM=U+32
dM=int32(*_u8(a,uint32(av+40)))
if dM!=0{U=bM
bK=aw
goto U
}
b=ax
f=aw
z=bM+x
W:dN=int32(*_u8(a,uint32(l0)+10))
if dN==0{goto X
}
bU= *(*int32)(unsafe.Add(a,_consts[96]))
if bU==0{aH=b
goto j
}
A= *(*int32)(unsafe.Add(a,_consts[97]))
aB=12
bV=bU*aB
bW=bV-aB
dU=base.I32_div_u_s(bW,aB)
if dU&1==0{goto Y
}
b0=A
aD=b
Z:if uint32(bW)<12{aH=aD
goto j
}
q=b0
B=aD
aa:dW= *_i32(a,uint32(q))
if l0==dW{goto ab
}
C=B
ac:dX= *_i32(a,uint32(q+12))
if l0==dX{goto ad
}
aG=C
ae:b5=q+24
if b5!=A+bV{q=b5
B=aG
goto aa
}
aH=aG
j:b6=f+1
if uint32(b)<=uint32(b6){J=f
goto e
}
k=z
D=b6
b7=b
E=aH
g=f
r=z
af:b8= *_i32(a,uint32(r)+40)
if b8!=0{goto ag
}
cr=k
aQ=b7
cs=E
aR=g
ah:ct=D+1
if uint32(ct)<uint32(aQ){k=cr
D=ct
b7=aQ
E=cs
g=aR
r=r+32
goto af
}
J=aR
e: *_i32(a,uint32(l0)+20)=J
Z=J
ai:ef=int32(*_u8(a,uint32(l0)+10))
if ef==0{goto a
}
cu= *(*int32)(unsafe.Add(a,_consts[96]))
if cu==0{goto a
}
v= *(*int32)(unsafe.Add(a,_consts[97]))
aS=12
cv=cu*aS
cw=cv-aS
eg=base.I32_div_u_s(cw,aS)
if eg&1==0{goto aj
}
cx=v
ak:if uint32(cw)<12{goto a
}
w=cx
al:ej= *_i32(a,uint32(w))
if ej!=l0{goto k
}
cy=w+4
ek= *_i32(a,uint32(cy))
if ek!=y{goto k
}
*_i32(a,uint32(cy))=Z
k:el= *_i32(a,uint32(w+12))
if el!=l0{goto l
}
cz=w+16
em= *_i32(a,uint32(cz))
if em!=y{goto l
}
*_i32(a,uint32(cz))=Z
l:cA=w+24
if cA!=v+cv{w=cA
goto al
}
a:goto d
m: *_i32(a,uint32(l0)+12)= -2
ar=a8+8
*_i32(a,uint32(l0)+16)=ar
dc= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=dc|20
P= *_i32(a,uint32(l0)+28)
if P==0{goto n
}
a9=P&3
if uint32(P)<4{goto am
}
c=ar
d=aq
ba=P& -4
an:er= *_i64(a,uint32(d))
bb=8
dd= *_i32(a,uint32(d+bb))
*_i32(a,uint32(c+bb))=dd
*_i64(a,uint32(c))=er
bc=32
es= *_i64(a,uint32(d+bc))
bd=40
de= *_i32(a,uint32(d+bd))
*_i32(a,uint32(c+24))=de
*_i64(a,uint32(c+16))=es
be= -64
et= *_i64(a,uint32(d-be))
df= *_i32(a,uint32(d+72))
*_i32(a,uint32(c+bd))=df
*_i64(a,uint32(c+bc))=et
eu= *_i64(a,uint32(d+96))
dg= *_i32(a,uint32(d+104))
*_i32(a,uint32(c+56))=dg
*_i64(a,uint32(c+48))=eu
bf=d+128
bg=c-be
bh=ba-4
if bh!=0{c=bg
d=bf
ba=bh
goto an
}
if a9==0{goto n
}
bi=bg
bj=bf
ao:Q=bi
R=bj
bk=a9
ap:ev= *_i64(a,uint32(R))
bl=8
dh= *_i32(a,uint32(R+bl))
*_i32(a,uint32(Q+bl))=dh
*_i64(a,uint32(Q))=ev
bm=bk-1
if bm!=0{Q=Q+16
R=R+32
bk=bm
goto ap
}
n:bn=aq+c1<<2
di=int32(*_u8(a,uint32(l0)+4))
if di&128!=0{goto aq
}
Fn11415(m,bn)
a=m.M
dj=m.ExcPending
if dj!=0{goto b
}
ar:dk= *_i32(a,uint32(l0)+16)
bo= -1
*_i32(a,uint32(dk-8))=bo
dl= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(dl-4))=bo
return
as:da=Fn11462(m,a5)
a=m.M
db=m.ExcPending
if db!=0{goto b
}
a8=da
goto m
C:m.T0[l1].(func(*base.Module,int32,int32,int32,int32,int32))(m,a2,an,32,l2,9839)
a=m.M
cV=m.ExcPending
if cV!=0{goto b
}
*_i32(a,uint32(l0)+32)=0
if O!=0{goto at
}
cE=cB
au: *_i64(a,uint32(l0)+40)=cE
cZ=int32(*_u8(a,uint32(l0)+8))
if cZ&4!=0{goto d
}
c0= *_i32(a,uint32(l0)+28)
a5=c0<<4|8
c1= *_i32(a,uint32(l0)+12)
aq= *_i32(a,uint32(l0)+16)
c2=int32(*_u8(a,uint32(l0)+4))
if c2&128==0{goto as
}
c3=Fn11413(m,a5)
a=m.M
c4=m.ExcPending
if c4!=0{goto b
}
a8=c3
goto m
at:cC=base.I64_extend_i32_u(O)
ao=24
aT=cB
av:cW= *_i32(a,uint32(l0)+16)
ap=cW+ao
*_i64(a,uint32(ap-8))=aT
n= *_i32(a,uint32(ap))
if n!=0{goto aw
}
ax:cD=aT+1
if cC!=cD{ao=ao+32
aT=cD
goto av
}
cE=cC
goto au
aw:a3= *_i32(a,uint32(n)+4)
if a3&64!=0{goto f
}
cX= *_i32(a,uint32(n))
a4=cX-1
*_i32(a,uint32(n))=a4
if a4!=0{goto f
}
if a3&128!=0{goto ay
}
Fn11415(m,n)
a=m.M
cY=m.ExcPending
if cY!=0{goto b
}
f: *_i32(a,uint32(ap))=0
goto ax
ay:Fn38023(m,n)
a=m.M
goto f
D:a6=9840
goto E
am:bi=ar
bj=aq
goto ao
aq:Fn38023(m,bn)
a=m.M
goto ar
P:dn=int32(*_u8(a,uint32(l0)+8))
if dn&8!=0{goto a
}
bp=0
*_i32(a,uint32(l0)+20)=bp
do= *_i32(a,uint32(l0)+12)
bq=do<<2
br=bp-bq
if br!=0{goto az
}
aA:bs=0
*_i32(a,uint32(l0)+32)=bs
dq=int32(*_u8(a,uint32(l0)+10))
if dq==bs{goto a
}
bt= *(*int32)(unsafe.Add(a,_consts[96]))
if bt==0{goto a
}
at= *(*int32)(unsafe.Add(a,_consts[97]))
au=12
bu=bt*au
bv=bu-au
dr=base.I32_div_u_s(bv,au)
bw=(dr+1)&3
if bw!=0{goto aB
}
bB=at
aC:if uint32(bv)<36{goto a
}
e=bB
aD:dt= *_i32(a,uint32(e))
if l0==dt{goto aE
}
aF:du= *_i32(a,uint32(e+12))
if l0==du{goto aG
}
aH:dv= *_i32(a,uint32(e+24))
if l0==dv{goto aI
}
aJ:dw= *_i32(a,uint32(e+36))
if l0==dw{goto aK
}
aL:bC=e+48
if bC!=bu+at{e=bC
goto aD
}
goto a
az:dp= *_i32(a,uint32(l0)+16)
base.MemoryFill(m,dp+bq,int32(255),br)
goto aA
aB:S=at
bx=bw*12
aM:ds= *_i32(a,uint32(S))
if l0==ds{goto aN
}
aO:by=12
bz=S+by
bA=bx-by
if bA!=0{S=bz
bx=bA
goto aM
}
bB=bz
goto aC
aN: *_i32(a,uint32(S+4))=0
goto aO
aE: *_i32(a,uint32(e+4))=0
goto aF
aG: *_i32(a,uint32(e+16))=0
goto aH
aI: *_i32(a,uint32(e+28))=0
goto aJ
aK: *_i32(a,uint32(e+40))=0
goto aL
Q:dy= *_i32(a,uint32(l0)+16)
base.MemoryFill(m,dy+bD,int32(255),bE)
goto R
S:bF=0
T=bF
bG=bF
aP:bH=T+x
dA= *_i32(a,uint32(l0)+12)
dB= *_i32(a,uint32(bH+16))
bI=(dA|dB)<<2
dC= *_i32(a,uint32(l0)+16)
dD= *_i32(a,uint32(bI+dC))
*_i32(a,uint32(bH+12))=dD
dE= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(dE+bI))=T
bJ=bG+1
dF= *_i32(a,uint32(l0)+20)
if uint32(bJ)<uint32(dF){T=T+32
bG=bJ
goto aP
}
goto a
V:Z=ax
goto ai
T:b=y
f=as
z=x
goto W
X:bN=f+1
if uint32(b)<=uint32(bN){J=f
goto e
}
o=z+32
ay=bN
bO=b
p=f
j=z
aQ:bP= *_i32(a,uint32(o+8))
if bP!=0{goto aR
}
az=bO
aA=p
bS=j
aS:bT=ay+1
if uint32(bT)<uint32(az){o=o+32
ay=bT
bO=az
p=aA
j=bS
goto aQ
}
J=aA
goto e
aR:ew= *_i64(a,uint32(o))
*_i32(a,uint32(j)+8)=bP
*_i64(a,uint32(j))=ew
cF= *_i64(a,uint32(o+16))
*_i64(a,uint32(j)+16)=cF
dO= *_i32(a,uint32(o+24))
*_i32(a,uint32(j)+24)=dO
dP= *_i32(a,uint32(l0)+12)
bQ=(dP|base.I32_wrap_i64(cF))<<2
dQ= *_i32(a,uint32(l0)+16)
dR= *_i32(a,uint32(bQ+dQ))
*_i32(a,uint32(j)+12)=dR
dS= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(dS+bQ))=p<<5
bR= *_i32(a,uint32(l0)+32)
if uint32(bR)<=uint32(p){goto o
}
if uint32(ay)<uint32(bR){goto o
}
*_i32(a,uint32(l0)+32)=p
o:dT= *_i32(a,uint32(l0)+20)
az=dT
aA=p+1
bS=j+32
goto aS
Y:dV= *_i32(a,uint32(A))
if l0==dV{goto aT
}
bZ=b
aU:b0=A+12
aD=bZ
goto Z
aT:aC= *_i32(a,uint32(A)+4)
if uint32(aC)<uint32(b){goto aV
}
bX=b
aW:if uint32(f)<uint32(aC){goto aX
}
bY=b
aY:bZ=bY
goto aU
aV:bX=aC
goto aW
aX:bY=bX
goto aY
ab:aE= *_i32(a,uint32(q+4))
if uint32(aE)<uint32(B){goto aZ
}
b1=B
a0:if uint32(f)<uint32(aE){goto a1
}
b2=B
a2:C=b2
goto ac
aZ:b1=aE
goto a0
a1:b2=b1
goto a2
ad:aF= *_i32(a,uint32(q+16))
if uint32(aF)<uint32(C){goto a3
}
b3=C
a4:if uint32(f)<uint32(aF){goto a5
}
b4=C
a6:aG=b4
goto ae
a3:b3=aF
goto a4
a5:b4=b3
goto a6
ag:ex= *_i64(a,uint32(r)+32)
*_i32(a,uint32(k)+8)=b8
*_i64(a,uint32(k))=ex
cG= *_i64(a,uint32(r)+48)
*_i64(a,uint32(k)+16)=cG
dY= *_i32(a,uint32(r)+56)
*_i32(a,uint32(k)+24)=dY
dZ= *_i32(a,uint32(l0)+12)
b9=(dZ|base.I32_wrap_i64(cG))<<2
d0= *_i32(a,uint32(l0)+16)
d1= *_i32(a,uint32(b9+d0))
*_i32(a,uint32(k)+12)=d1
d2= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(d2+b9))=g<<5
ca= *_i32(a,uint32(l0)+32)
if uint32(ca)<=uint32(g){goto p
}
if uint32(D)<uint32(ca){goto p
}
*_i32(a,uint32(l0)+32)=g
p:if uint32(D)<uint32(E){goto a7
}
h= *(*int32)(unsafe.Add(a,_consts[97]))
V=12
F=h+V
aI= *(*int32)(unsafe.Add(a,_consts[96]))
cb=aI*V
cc=h+cb
aJ=cb-V
d4=base.I32_div_u_s(aJ,V)
cd=d4&1
G=E
a8:d5=int32(*_u8(a,uint32(l0)+10))
if d5==0{goto q
}
if aI==0{goto a9
}
if cd!=0{W=h
goto g
}
d6= *_i32(a,uint32(h))
if d6!=l0{W=F
goto g
}
d7= *_i32(a,uint32(h)+4)
if d7!=G{W=F
goto g
}
*_i32(a,uint32(h)+4)=g
W=F
g:if uint32(aJ)<12{goto q
}
s=W
ba:d8= *_i32(a,uint32(s))
if d8!=l0{goto r
}
ce=s+4
d9= *_i32(a,uint32(ce))
if d9!=G{goto r
}
*_i32(a,uint32(ce))=g
r:ea= *_i32(a,uint32(s+12))
if ea!=l0{goto s
}
cf=s+16
eb= *_i32(a,uint32(cf))
if eb!=G{goto s
}
*_i32(a,uint32(cf))=g
s:cg=s+24
if cg!=cc{s=cg
goto ba
}
q:i= *_i32(a,uint32(l0)+20)
if aI==0{goto bb
}
aK=G+1
if cd!=0{aM=h
X=i
goto t
}
ec= *_i32(a,uint32(h))
if ec!=l0{aM=F
X=i
goto t
}
aL= *_i32(a,uint32(h)+4)
if uint32(aL)<uint32(i){goto bc
}
ch=i
bd:if uint32(aL)<uint32(aK){goto be
}
ci=ch
bf:aM=F
X=ci
t:if uint32(aJ)<12{Y=i
u=X
goto h
}
H=X
t=aM
bg:ed= *_i32(a,uint32(t))
if l0==ed{goto bh
}
I=H
bi:ee= *_i32(a,uint32(t+12))
if l0==ee{goto bj
}
aP=I
bk:cn=t+24
if cn!=cc{H=aP
t=cn
goto bg
}
Y=i
u=aP
h:if uint32(u)<=uint32(D){G=u
goto a8
}
cp=Y
cq=u
bl:cr=k+32
aQ=cp
cs=cq
aR=g+1
goto ah
a7:d3= *_i32(a,uint32(l0)+20)
cp=d3
cq=E
goto bl
a9:co= *_i32(a,uint32(l0)+20)
Y=co
u=co
goto h
bb:Y=i
u=i
goto h
bc:ch=aL
goto bd
be:ci=i
goto bf
bh:aN= *_i32(a,uint32(t+4))
if uint32(aN)<uint32(H){goto bm
}
cj=H
bn:if uint32(aN)<uint32(aK){goto bo
}
ck=cj
bp:I=ck
goto bi
bm:cj=aN
goto bn
bo:ck=H
goto bp
bj:aO= *_i32(a,uint32(t+16))
if uint32(aO)<uint32(I){goto bq
}
cl=I
br:if uint32(aO)<uint32(aK){goto bs
}
cm=cl
bt:aP=cm
goto bk
bq:cl=aO
goto br
bs:cm=I
goto bt
aj:eh= *_i32(a,uint32(v))
if eh!=l0{goto u
}
ei= *_i32(a,uint32(v)+4)
if ei!=y{goto u
}
*_i32(a,uint32(v)+4)=Z
u:cx=v+12
goto ak
}
func Fn14577(m*base.Module,l0 int32){a:=m.M
var b,r,s,t,u,v,w,x,y,f,c,z,A,B,C,D int32
var E,F,G,h,d,H,I,J,K,L,N,O,P,g,Q,e int32
var R,S,T,U,V,W,X,Y,i,j,l,n,k,o,p,Z int32
var aa,ab,q int32
b=27832384
e:r= *_i32(a,uint32(b-96))
if r==1{goto f
}
s= *_i32(a,uint32(b+-64))
if s==1{goto g
}
t= *_i32(a,uint32(b-32))
if t==1{goto h
}
u= *_i32(a,uint32(b))
if u==1{f=b
goto a
}
v= *_i32(a,uint32(b+32))
if v==1{goto i
}
w= *_i32(a,uint32(b- -64))
if w==1{goto j
}
x= *_i32(a,uint32(b+96))
if x==1{goto k
}
y= *_i32(a,uint32(b+128))
if y!=1{goto l
}
f=b+128
a: *_i32(a,uint32(f)+16)=16
*_i32(a,uint32(f)+20)=10140
m:c=27832384
n:z= *_i32(a,uint32(c-96))
if z==19{goto o
}
A= *_i32(a,uint32(c+-64))
if A==19{goto p
}
B= *_i32(a,uint32(c-32))
if B==19{goto q
}
C= *_i32(a,uint32(c))
if C==19{h=c
goto b
}
D= *_i32(a,uint32(c+32))
if D==19{goto r
}
E= *_i32(a,uint32(c- -64))
if E==19{goto s
}
F= *_i32(a,uint32(c+96))
if F==19{goto t
}
G= *_i32(a,uint32(c+128))
if G!=19{goto u
}
h=c+128
b: *_i32(a,uint32(h)+20)=10140
v:d=27832384
w:H= *_i32(a,uint32(d-96))
if H==76{goto x
}
I= *_i32(a,uint32(d+-64))
if I==76{goto y
}
J= *_i32(a,uint32(d-32))
if J==76{goto z
}
K= *_i32(a,uint32(d))
if K==76{g=d
goto c
}
L= *_i32(a,uint32(d+32))
if L==76{goto A
}
N= *_i32(a,uint32(d- -64))
if N==76{goto B
}
O= *_i32(a,uint32(d+96))
if O==76{goto C
}
P= *_i32(a,uint32(d+128))
if P!=76{goto D
}
g=d+128
c:Q= *_i32(a,uint32(g)+16)
*_i32(a,uint32(g)+16)=Q|4
E:e=27832384
F:R= *_i32(a,uint32(e-96))
if R==18{goto G
}
S= *_i32(a,uint32(e+-64))
if S==18{goto H
}
T= *_i32(a,uint32(e-32))
if T==18{goto I
}
U= *_i32(a,uint32(e))
if U==18{i=e
goto d
}
V= *_i32(a,uint32(e+32))
if V==18{goto J
}
W= *_i32(a,uint32(e- -64))
if W==18{goto K
}
X= *_i32(a,uint32(e+96))
if X==18{goto L
}
Y= *_i32(a,uint32(e+128))
if Y!=18{goto M
}
i=e+128
d: *_i32(a,uint32(i)+20)=10139
N:j=0
O:l=l0+932+j<<2
n= *_i32(a,uint32(l))
if n!=0{goto P
}
Q: *_i32(a,uint32(l))=0
q=j+1
if q!=178{j=q
goto O
}
*_i32(a,uint32(l0)+uint32(_consts[98]))=0
return
f:f=b-96
goto a
g:f=b+ -64
goto a
h:f=b-32
goto a
i:f=b+32
goto a
j:f=b- -64
goto a
k:f=b+96
goto a
l:if uint32(b+160)<27837152{b=b+256
goto e
}
goto m
o:h=c-96
goto b
p:h=c+ -64
goto b
q:h=c-32
goto b
r:h=c+32
goto b
s:h=c- -64
goto b
t:h=c+96
goto b
u:if uint32(c+160)<27837152{c=c+256
goto n
}
goto v
x:g=d-96
goto c
y:g=d+ -64
goto c
z:g=d-32
goto c
A:g=d+32
goto c
B:g=d- -64
goto c
C:g=d+96
goto c
D:if uint32(d+160)<27837152{d=d+256
goto w
}
goto E
G:i=e-96
goto d
H:i=e+ -64
goto d
I:i=e-32
goto d
J:i=e+32
goto d
K:i=e- -64
goto d
L:i=e+96
goto d
M:if uint32(e+160)<27837152{e=e+256
goto F
}
goto N
P:k=n
R:o= *_i32(a,uint32(k)+4)
p= *_i32(a,uint32(l0)+uint32(_consts[99]))
Z= *_i32(a,uint32(p))
aa= *_i32(a,uint32(Z)+8)
m.T0[aa].(func(*base.Module,int32,int32))(m,p,k)
a=m.M
ab=m.ExcPending
if ab!=0{goto S
}
if o!=0{k=o
goto R
}
goto Q
S:return
}
func Fn17605(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ae,b,af,e,ag,ah,J,l,u,ai,aj,ak,n,B,C,K int32
var al,L,am,v,c,an,ao,N,O,P,Q,R,o,w,p,q int32
var x,ap,aq,ar,f,h,y,as,at,au,av,aw,ax,ay,az,aA int32
var aB,aC,S,aD,aE,aF,aG,aH,aI,i,j,k,T,aJ,U,aK int32
var D,r,s,E,aL,aM,V,aN,aO,z,aP,g,aQ,aR,d,aS int32
var aT,aU,aV,aW,aX,aY,W,aZ,a0,X,t,F,a1,a2,Y,a3 int32
var a4,Z,aa,a5,ab,a6,a7,G,a8,a9,ba,bb,bc,bd,ac,be int32
var ad,bf,H,bg,bh,bi,I,bj,A int32
var bk,bl int64
ae=m.G0
b=ae-32
m.G0=b
af= *_i32(a,uint32(l0)+12)
e=Fn17591(m,l1,af)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if e!=0{goto m
}
Fn17928(m)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
Fn17929(m,9127930,29,8499647)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
G=0
Fn17930(m,13,172,G,G)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
A=G
d:m.G0=b+32
return A
e:Fn19451(m,H,11122)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
Fn17928(m)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
Fn17929(m,9127930,35,8499647)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
I=0
Fn17930(m,13,219,I,I)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
A=I
goto d
b:Fn17928(m)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
Fn17929(m,9127930,102,8895069)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
ac= *_i32(a,uint32(f)+8)
be= *_i32(a,uint32(f)+4)
*_i32(a,uint32(b)+16)=be
if ac!=0{goto n
}
ad=B
o: *_i32(a,uint32(b)+20)=ad
Fn17930(m,13,218,8607781,b+16)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
H=c
goto e
i:Fn17928(m)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
Fn17929(m,9127930,107,8895069)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
*_i32(a,uint32(b)+4)=B
*_i32(a,uint32(b))=C
Fn17930(m,13,218,8607746,b)
a=m.M
bb=m.ExcPending
if bb==0{H=0
goto e
}
a:return 0
m:if e==0{goto p
}
ah= *_i32(a,uint32(e))
J=ah
q:if J<=0{A=1
goto d
}
l=0
r:u=0
if e==u{n=u
goto f
}
if l<0{n=u
goto f
}
ai= *_i32(a,uint32(e))
if ai<=l{n=u
goto f
}
aj= *_i32(a,uint32(e)+4)
ak= *_i32(a,uint32(aj+l<<2))
n=ak
f:B= *_i32(a,uint32(n)+8)
C= *_i32(a,uint32(n)+4)
*_i32(a,uint32(b)+24)=0
K=Fn19060(m,C)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if K==0{goto s
}
v=K
t:c=Fn19790(m,B)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if c==0{goto i
}
if c==0{goto u
}
ao= *_i32(a,uint32(c))
N=ao
v:if N<=0{goto w
}
Q= -1
R=0
o=R
w=R
p=Q
q=Q
x:x=0
if c==x{f=x
goto g
}
if o<0{f=x
goto g
}
ap= *_i32(a,uint32(c))
if ap<=o{f=x
goto g
}
aq= *_i32(a,uint32(c)+4)
ar= *_i32(a,uint32(aq+o<<2))
f=ar
g:h= *_i32(a,uint32(f)+8)
if h==0{goto b
}
y= *_i32(a,uint32(f)+4)
as=Fn37990(m,y,8747130)
a=m.M
if as==0{goto y
}
ax=Fn37990(m,y,8431825)
a=m.M
if ax==0{goto z
}
aC=Fn37990(m,y,8806087)
a=m.M
if aC==0{goto A
}
aG=Fn37990(m,y,8577833)
a=m.M
if aG!=0{goto b
}
aH=Fn37990(m,h,8805849)
a=m.M
if aH==0{goto B
}
aI=Fn37990(m,h,8926596)
a=m.M
if aI!=0{goto b
}
i=1
j=p
k=q
c:T=o+1
if c==0{goto C
}
aJ= *_i32(a,uint32(c))
U=aJ
D:if T<U{o=T
w=i
p=j
q=k
goto x
}
aK= *_i32(a,uint32(b)+24)
D=i
r=j
s=k
E=aK
E:if 0<v{goto F
}
G:Fn17928(m)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
Fn17929(m,9132646,199,9076691)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
V=0
Fn17930(m,13,524550,V,V)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
F=0
j:if F==0{goto H
}
Fn19451(m,c,11122)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
Z=1
aa=l+Z
if e==0{goto I
}
a5= *_i32(a,uint32(e))
ab=a5
J:if aa<ab{l=aa
goto r
}
A=Z
goto d
p:J= -1
goto q
s:L=Fn19061(m,C)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if L==0{goto i
}
v=L
goto t
u:N= -1
goto v
w:O= -1
P=0
D=P
r=O
s=O
E=P
goto E
y:at=Fn37980(m,h,b+28,0)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av= *_i32(a,uint32(b)+28)
aw=int32(*_u8(a,uint32(av)))
if aw!=0{goto b
}
i=w
j=at
k=q
goto c
z:ay=Fn37980(m,h,b+28,0)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA= *_i32(a,uint32(b)+28)
aB=int32(*_u8(a,uint32(aA)))
if aB!=0{goto b
}
i=w
j=p
k=ay
goto c
A:S=b+24
*_i32(a,uint32(S))=0
aD=Fn17613(m,h,124,1,11119,S)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD==0{goto b
}
aF= *_i32(a,uint32(b)+24)
if aF!=0{i=w
j=p
k=q
goto c
}
goto b
B:i=2
j=p
k=q
goto c
C:U= -1
goto D
k:aO= *(*int32)(unsafe.Add(a,_consts[100]))
if aO==0{goto K
}
L:g=Fn17032(m,v)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if g==0{goto l
}
aR=int32(*_u8(a,uint32(g)+16))
if aR&1==0{goto l
}
t=g
M:if 0<=r{goto N
}
O:if 0<=s{goto P
}
Q:if E!=0{goto R
}
S:if D!=0{goto T
}
U:F=1
goto j
F:if r<=s{goto k
}
if r|s<0{goto k
}
goto G
V:if g!=0{goto W
}
*_i64(a,uint32(d)+4)= -1
*_i32(a,uint32(d))=v
X=1
X: *_i32(a,uint32(d)+16)=X
t=d
goto M
h:Fn17928(m)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
Fn17929(m,9132646,205,9076691)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
W=0
Fn17930(m,13,524301,W,W)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
F=0
goto j
K:z=Fn19438(m,10927)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if z!=0{goto Y
}
Z: *(*int32)(unsafe.Add(a,_consts[100]))=z
if z==0{goto h
}
goto L
Y: *_i32(a,uint32(z)+20)=10928
goto Z
l:d=Fn18827(m,20,9132646,171)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if d==0{goto h
}
aT= *(*int32)(unsafe.Add(a,_consts[100]))
aU=Fn19448(m,aT,d)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if aU!=0{goto V
}
Fn18829(m,d,9132646,174)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
goto h
W:bk= *_i64(a,uint32(g))
*_i64(a,uint32(d))=bk
bl= *_i64(a,uint32(g)+8)
*_i64(a,uint32(d)+8)=bl
a0= *_i32(a,uint32(g)+16)
X=a0|1
goto X
N: *_i32(a,uint32(t)+4)=r
goto O
P: *_i32(a,uint32(t)+8)=s
goto Q
R: *_i32(a,uint32(t)+12)=E
goto S
T: *_i32(a,uint32(t)+16)=D|1
goto U
H:Fn17928(m)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
Fn17929(m,9127930,113,8895069)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
Y=0
Fn17930(m,13,524301,Y,Y)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
H=c
goto e
I:ab= -1
goto J
n:ad=ac
goto o
}
func Fn17806(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var r,bQ,ey,ez,bR,eA,aB,bS,bT,eB,aC,eC,eD,bU,eE,eF int32
var b,eG,eH,eI,bV,eJ,eK,l,eL,C,eM,N,eN,aD,eO,eP int32
var eQ,aE,eR,c,eS,eT,aF,eU,eV,eW,eX,eY,s,aG,eZ,d int32
var bW,bX,O,P,e0,e1,t,u,i,aH,bY,aI,bZ,D,E,b0 int32
var b1,aJ,b2,b3,aK,b4,b5,b6,b7,b8,Q,e2,b9,aL,ca,aM int32
var cb,aN,cc,cd,ce,cf,cg,R,ch,e3,S,ci,cj,aO,aP,T int32
var ck,cl,e4,U,cm,cn,e5,V,co,cp,cq,cr,F,cs,e6,W int32
var ct,aQ,aR,X,cu,cv,e7,Y,cw,cx,e8,Z,cy,cz,cA,n int32
var cB,e9,fa,fb,fc,v,aS,fd,e,cC,cD,aa,ab,fe,ff,w int32
var x,j,aT,cE,aU,cF,G,H,cG,cH,aV,cI,cJ,aW,cK,cL int32
var cM,cN,cO,ac,fg,cP,aX,cQ,aY,cR,aZ,cS,cT,cU,cV,cW int32
var ad,cX,fh,ae,cY,cZ,a0,a1,af,c0,c1,fi,ag,c2,c3,fj int32
var ah,c4,c5,c6,c7,I,c8,fk,ai,c9,a2,a3,aj,da,db,fl int32
var ak,dc,dd,fm,al,de,df,dg,o,dh,fn,fo,a4,fp,fq,fr int32
var fs,ft,fu,a5,fv,a6,a7,a8,fw,di,fx,a9,am,dj,dk,dl int32
var ba,dm,dn,bb,bc,do,dp,bd,be,dq,bf,bg,dr,bh,bi,ds int32
var dt,du,dv,dw,dx,dy,dz,fy,bj,dA,dB,bk,dC,bl,bm,dD int32
var bn,bo,dE,bp,bq,dF,dG,y,fz,br,fA,fB,fC,fD,bs,fE int32
var fF,fG,fH,fI,bt,fJ,fK,fL,fM,fN,bu,fO,fP,fQ,fR,fS int32
var fT,bv,fU,p,fV,fW,fX,bw,fY,fZ,f0,f1,f2,dH,f3,f4 int32
var f5,f6,f7,dI,f8,f9,ga,gb,gc,dJ,gd,z,bx,ge,f,dK int32
var dL,an,ao,gf,gg,A,B,k,by,dM,bz,dN,J,K,dO,dP int32
var bA,dQ,dR,bB,dS,dT,dU,dV,dW,ap,gh,dX,bC,dY,bD,dZ int32
var bE,d0,d1,d2,d3,d4,aq,d5,gi,ar,d6,d7,bF,bG,as,d8 int32
var d9,gj,at,ea,eb,gk,au,ec,ed,ee,ef,L,eg,gl,av,eh int32
var bH,bI,aw,ei,ej,gm,ax,ek,el,gn,ay,em,en,eo,q,ep int32
var g,h,eq,gp,er,bJ,gq,az,es,aA,bK,bL,et,eu,gr,gs int32
var bM,bN,bO,ev,gt,gu,bP,gv,gw,ew,ex,gx,gy int32
if l3==0{goto g
}
r= *_i32(a,uint32(l3)+8)
if r==0{goto g
}
bQ= *_i32(a,uint32(l3)+12)
if l2==0{goto g
}
if bQ!=0{goto q
}
g:Fn17928(m)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
Fn17929(m,9127215,455,8860381)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
bR=0
Fn17930(m,16,124,bR,bR)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
return-1
q:aB=0
bS= *_i32(a,uint32(l3)+8)
if bS==aB{aC=aB
goto h
}
bT= *_i32(a,uint32(bS))
if bT==0{aC=aB
goto h
}
eB= *_i32(a,uint32(bT))
aC=int32(uint32(eB^-1)>>2)&1
h:if aC==0{goto r
}
eF= *_i32(a,uint32(l3)+44)
b=Fn17281(m,eF)
a=m.M
eG=m.ExcPending
if eG!=0{goto a
}
if b==0{goto s
}
Fn17286(m,b)
a=m.M
eK=m.ExcPending
if eK!=0{goto a
}
l=Fn17288(m,b)
a=m.M
eL=m.ExcPending
if eL!=0{goto a
}
C=Fn17288(m,b)
a=m.M
eM=m.ExcPending
if eM!=0{goto a
}
N=Fn17288(m,b)
a=m.M
eN=m.ExcPending
if eN!=0{goto a
}
aD=Fn17288(m,b)
a=m.M
eO=m.ExcPending
if eO!=0{goto a
}
if aD==0{goto t
}
c= *_i32(a,uint32(r)+8)
if c==0{goto u
}
eV= *_i32(a,uint32(l2))
eW= *_i32(a,uint32(eV)+4)
if eW==0{goto f
}
eX= *_i32(a,uint32(l2))
eY= *_i32(a,uint32(eX)+12)
if eY!=0{goto f
}
s= *_i32(a,uint32(l2))
aG=0
eZ=m.G0
d=eZ-16
if c!=0{goto v
}
bW=aG
w:if bW==0{goto x
}
O= *_i32(a,uint32(c))
P= *_i32(a,uint32(s))
e0=int32(*_u8(a,uint32(s)+16))
if e0&4==0{goto y
}
z:t= *_i32(a,uint32(s)+4)
u= *_i32(a,uint32(c)+4)
if t<u{goto A
}
i=u
B:if i<=0{R=aG
goto C
}
aH=P
bY=aG
aI=O
bZ=i
D:D= *_i32(a,uint32(aH))
E= *_i32(a,uint32(aI))
b0=D^E
b1=31
aJ=(D-E^E|b0^D)>>(uint(b1)%32)
*_i32(a,uint32(d)+12)=aJ
b2= -1
b3=aJ^b2
*_i32(a,uint32(d)+12)=b3
aK=(E^(D^(E-D)|b0))>>(uint(b1)%32)
*_i32(a,uint32(d)+12)=aK
b4=aK^b2
*_i32(a,uint32(d)+12)=b4
b5=1
b6=b4&(aJ|bY&b3)|aK&b5
b7=4
b8=bZ-b5
if b8!=0{aH=aH+b7
bY=b6
aI=aI+b7
bZ=b8
goto D
}
R=b6
C:if t<=u{F=R
goto i
}
ch=t-i
if ch&1!=0{goto E
}
aO=R
aP=i
F:if ch==1{F=aO
goto i
}
T=P+aP<<2
ck=t-aP
cl=aO
G:e4= *_i32(a,uint32(T))
if e4!=0{goto H
}
U= -1
I: *_i32(a,uint32(d)+12)=U
cm= -1
cn=U^cm
*_i32(a,uint32(d)+12)=cn
e5= *_i32(a,uint32(T+4))
if e5!=0{goto J
}
V=cm
K: *_i32(a,uint32(d)+12)=V
co=V^ -1
*_i32(a,uint32(d)+12)=co
cp=1
cq=co&cp|V&(cn&cp|cl&U)
cr=ck-2
if cr!=0{T=T+8
ck=cr
cl=cq
goto G
}
F=cq
i:if u<=t{n=F
goto c
}
cs=u-i
if cs&1!=0{goto L
}
aQ=F
aR=i
M:if cs==1{n=aQ
goto c
}
X=O+aR<<2
cu=u-aR
cv=aQ
N:e7= *_i32(a,uint32(X))
if e7!=0{goto O
}
Y= -1
P: *_i32(a,uint32(d)+12)=Y
cw= -1
cx=Y^cw
*_i32(a,uint32(d)+12)=cx
e8= *_i32(a,uint32(X+4))
if e8!=0{goto Q
}
Z=cw
R: *_i32(a,uint32(d)+12)=Z
cy=Z^ -1
*_i32(a,uint32(d)+12)=cy
cz=cy|Z&(cx|cv&Y)
cA=cu-2
if cA!=0{X=X+8
cu=cA
cv=cz
goto N
}
n=cz
c:cB=n
S:if 0<=cB{goto f
}
e9= *_i32(a,uint32(l2)+4)
fa= *_i32(a,uint32(e9)+4)
if fa==0{goto f
}
fb= *_i32(a,uint32(l2)+4)
fc= *_i32(a,uint32(fb)+12)
if fc!=0{goto f
}
v= *_i32(a,uint32(l2)+4)
aS=0
fd=m.G0
e=fd-16
if c!=0{goto T
}
cC=aS
U:if cC==0{goto V
}
aa= *_i32(a,uint32(c))
ab= *_i32(a,uint32(v))
fe=int32(*_u8(a,uint32(v)+16))
if fe&4==0{goto W
}
X:w= *_i32(a,uint32(v)+4)
x= *_i32(a,uint32(c)+4)
if w<x{goto Y
}
j=x
Z:if j<=0{ad=aS
goto aa
}
aT=ab
cE=aS
aU=aa
cF=j
ab:G= *_i32(a,uint32(aT))
H= *_i32(a,uint32(aU))
cG=G^H
cH=31
aV=(G-H^H|cG^G)>>(uint(cH)%32)
*_i32(a,uint32(e)+12)=aV
cI= -1
cJ=aV^cI
*_i32(a,uint32(e)+12)=cJ
aW=(H^(G^(H-G)|cG))>>(uint(cH)%32)
*_i32(a,uint32(e)+12)=aW
cK=aW^cI
*_i32(a,uint32(e)+12)=cK
cL=1
cM=cK&(aV|cE&cJ)|aW&cL
cN=4
cO=cF-cL
if cO!=0{aT=aT+cN
cE=cM
aU=aU+cN
cF=cO
goto ab
}
ad=cM
aa:if w<=x{I=ad
goto j
}
cX=w-j
if cX&1!=0{goto ac
}
a0=ad
a1=j
ad:if cX==1{I=a0
goto j
}
af=ab+a1<<2
c0=w-a1
c1=a0
ae:fi= *_i32(a,uint32(af))
if fi!=0{goto af
}
ag= -1
ag: *_i32(a,uint32(e)+12)=ag
c2= -1
c3=ag^c2
*_i32(a,uint32(e)+12)=c3
fj= *_i32(a,uint32(af+4))
if fj!=0{goto ah
}
ah=c2
ai: *_i32(a,uint32(e)+12)=ah
c4=ah^ -1
*_i32(a,uint32(e)+12)=c4
c5=1
c6=c4&c5|ah&(c3&c5|c1&ag)
c7=c0-2
if c7!=0{af=af+8
c0=c7
c1=c6
goto ae
}
I=c6
j:if x<=w{o=I
goto d
}
c8=x-j
if c8&1!=0{goto aj
}
a2=I
a3=j
ak:if c8==1{o=a2
goto d
}
aj=aa+a3<<2
da=x-a3
db=a2
al:fl= *_i32(a,uint32(aj))
if fl!=0{goto am
}
ak= -1
an: *_i32(a,uint32(e)+12)=ak
dc= -1
dd=ak^dc
*_i32(a,uint32(e)+12)=dd
fm= *_i32(a,uint32(aj+4))
if fm!=0{goto ao
}
al=dc
ap: *_i32(a,uint32(e)+12)=al
de=al^ -1
*_i32(a,uint32(e)+12)=de
df=de|al&(dd|db&ak)
dg=da-2
if dg!=0{aj=aj+8
da=dg
db=df
goto al
}
o=df
d:dh=o
aq:if dh<0{goto ar
}
f:Fn17928(m)
a=m.M
fn=m.ExcPending
if fn!=0{goto a
}
Fn17929(m,9127215,486,8860381)
a=m.M
fo=m.ExcPending
if fo!=0{goto a
}
a4=0
Fn17930(m,16,156,a4,a4)
a=m.M
fp=m.ExcPending
if fp!=0{goto a
}
g=0
h=a4
b:if b!=0{goto as
}
k:Fn17285(m,b)
a=m.M
gx=m.ExcPending
if gx!=0{goto a
}
Fn17756(m,g)
a=m.M
gy=m.ExcPending
if gy==0{return h
}
a:return 0
r:Fn17928(m)
a=m.M
eC=m.ExcPending
if eC!=0{goto a
}
Fn17929(m,9127215,460,8860381)
a=m.M
eD=m.ExcPending
if eD!=0{goto a
}
bU=0
Fn17930(m,16,159,bU,bU)
a=m.M
eE=m.ExcPending
if eE!=0{goto a
}
return-1
s:Fn17928(m)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
Fn17929(m,9127215,466,8860381)
a=m.M
eI=m.ExcPending
if eI!=0{goto a
}
bV=0
Fn17930(m,16,524291,bV,bV)
a=m.M
eJ=m.ExcPending
if eJ!=0{goto a
}
return-1
t:Fn17928(m)
a=m.M
eP=m.ExcPending
if eP!=0{goto a
}
Fn17929(m,9127215,475,8860381)
a=m.M
eQ=m.ExcPending
if eQ!=0{goto a
}
aE=0
Fn17930(m,16,524291,aE,aE)
a=m.M
eR=m.ExcPending
if eR!=0{goto a
}
g=aE
h= -1
goto b
u:Fn17928(m)
a=m.M
eS=m.ExcPending
if eS!=0{goto a
}
Fn17929(m,9127215,481,8860381)
a=m.M
eT=m.ExcPending
if eT!=0{goto a
}
aF=0
Fn17930(m,16,524304,aF,aF)
a=m.M
eU=m.ExcPending
if eU!=0{goto a
}
g=aF
h= -1
goto b
ar:fq= *_i32(a,uint32(l2)+4)
fr=Fn17783(m,r,C,fq,b)
a=m.M
fs=m.ExcPending
if fs!=0{goto a
}
if fr==0{goto at
}
a6=0
a7= *_i32(a,uint32(c)+4)
a8=a7-1
fw=int32(*_u8(a,uint32(c)+16))
if fw&4!=0{goto au
}
if a7==0{goto av
}
fy= *_i32(a,uint32(c))
bj= *_i32(a,uint32(fy+a8<<2))
dA=0
dB=16
bk=int32(uint32(bj)>>(uint(dB)%32))
if bk!=0{goto aw
}
dC=dA
ax:if bk!=0{goto ay
}
bl=bj
az:bm=int32(uint32(bl)>>8)
if bm!=0{goto aA
}
dD=0
aB:if bm!=0{goto aC
}
bn=bl
aD:bo=int32(uint32(bn)>>4)
if bo!=0{goto aE
}
dE=0
aF:if bo!=0{goto aG
}
bp=bn
aH:bq=int32(uint32(bp)>>2)
if bq!=0{goto aI
}
dF=0
aJ:if bq!=0{goto aK
}
dG=bp
aL:y=a8<<5|base.B2i32(bj!=dA)|dC|dD|dE|dF+base.B2i32(1<uint32(dG))
l:if y<l1<<3{goto aM
}
br=l1
aN:fA=Fn17317(m,l0,br,N)
a=m.M
fB=m.ExcPending
if fB!=0{goto a
}
if fA==0{goto aO
}
if br<<3<=y{goto m
}
fF=Fn17389(m,N,N,8-y&7)
a=m.M
fG=m.ExcPending
if fG!=0{goto a
}
if fF!=0{goto m
}
Fn17928(m)
a=m.M
fH=m.ExcPending
if fH!=0{goto a
}
Fn17929(m,9127215,508,8860381)
a=m.M
fI=m.ExcPending
if fI!=0{goto a
}
bt=0
Fn17930(m,16,524291,bt,bt)
a=m.M
fJ=m.ExcPending
if fJ!=0{goto a
}
g=bt
h= -1
goto b
v:bW=s
goto w
x:bX=0
cB=base.B2i32(c==bX)-base.B2i32(s==bX)
goto S
aP:Q= *_i32(a,uint32(s)+4)
e2= *_i32(a,uint32(c)+4)
b9=Q-e2
if b9!=0{n=b9
goto c
}
aL=0
if Q<=aL{n=aL
goto c
}
ca=Q<<2-4
aM=ca+O
cb=Q+1
aN=P+ca
aQ:cc= *_i32(a,uint32(aN))
cd= *_i32(a,uint32(aM))
if cc==cd{goto aR
}
if uint32(cd)<uint32(cc){goto aS
}
cg= -1
aT:n=cg
goto c
y:e1=int32(*_u8(a,uint32(c)+16))
if e1&4==0{goto aP
}
goto z
A:i=t
goto B
aR:ce=4
cf=cb-1
if 2<=cf{aM=aM-ce
cb=cf
aN=aN-ce
goto aQ
}
n=aL
goto c
aS:cg=1
goto aT
E:e3= *_i32(a,uint32(P+i<<2))
if e3!=0{goto aU
}
S= -1
aV: *_i32(a,uint32(d)+12)=S
ci=S^ -1
*_i32(a,uint32(d)+12)=ci
cj=1
aO=ci&cj|S&R
aP=i+cj
goto F
aU:S=0
goto aV
H:U=0
goto I
J:V=0
goto K
L:e6= *_i32(a,uint32(O+i<<2))
if e6!=0{goto aW
}
W= -1
aX: *_i32(a,uint32(d)+12)=W
ct=W^ -1
*_i32(a,uint32(d)+12)=ct
aQ=ct|W&F
aR=i+1
goto M
aW:W=0
goto aX
O:Y=0
goto P
Q:Z=0
goto R
T:cC=v
goto U
V:cD=0
dh=base.B2i32(c==cD)-base.B2i32(v==cD)
goto aq
aY:ac= *_i32(a,uint32(v)+4)
fg= *_i32(a,uint32(c)+4)
cP=ac-fg
if cP!=0{o=cP
goto d
}
aX=0
if ac<=aX{o=aX
goto d
}
cQ=ac<<2-4
aY=cQ+aa
cR=ac+1
aZ=ab+cQ
aZ:cS= *_i32(a,uint32(aZ))
cT= *_i32(a,uint32(aY))
if cS==cT{goto a0
}
if uint32(cT)<uint32(cS){goto a1
}
cW= -1
a2:o=cW
goto d
W:ff=int32(*_u8(a,uint32(c)+16))
if ff&4==0{goto aY
}
goto X
Y:j=w
goto Z
a0:cU=4
cV=cR-1
if 2<=cV{aY=aY-cU
cR=cV
aZ=aZ-cU
goto aZ
}
o=aX
goto d
a1:cW=1
goto a2
ac:fh= *_i32(a,uint32(ab+j<<2))
if fh!=0{goto a3
}
ae= -1
a4: *_i32(a,uint32(e)+12)=ae
cY=ae^ -1
*_i32(a,uint32(e)+12)=cY
cZ=1
a0=cY&cZ|ae&ad
a1=j+cZ
goto ad
a3:ae=0
goto a4
af:ag=0
goto ag
ah:ah=0
goto ai
aj:fk= *_i32(a,uint32(aa+j<<2))
if fk!=0{goto a5
}
ai= -1
a6: *_i32(a,uint32(e)+12)=ai
c9=ai^ -1
*_i32(a,uint32(e)+12)=c9
a2=c9|ai&I
a3=j+1
goto ak
a5:ai=0
goto a6
am:ak=0
goto an
ao:al=0
goto ap
at:Fn17928(m)
a=m.M
ft=m.ExcPending
if ft!=0{goto a
}
Fn17929(m,9127215,492,8860381)
a=m.M
fu=m.ExcPending
if fu!=0{goto a
}
a5=0
Fn17930(m,16,524291,a5,a5)
a=m.M
fv=m.ExcPending
if fv!=0{goto a
}
g=a5
h= -1
goto b
au:di= *_i32(a,uint32(c)+8)
if 0<di{goto a7
}
dy=a6
a8:if a7!=0{goto a9
}
dz=0
ba:y=dz
goto l
a7:fx= *_i32(a,uint32(c))
a9=fx
am=a8
dj=a6
dk=di
dl=a6
bb:if am!=0{goto bc
}
ba= -1
bd:dm=0
dn=16
bb= *_i32(a,uint32(a9))
bc=int32(uint32(bb)>>(uint(dn)%32))
if bc!=0{goto be
}
do=dm
bf:dp=0
if bc!=0{goto bg
}
bd=bb
bh:be=int32(uint32(bd)>>8)
if be!=0{goto bi
}
dq=dp
bj:if be!=0{goto bk
}
bf=bd
bl:bg=int32(uint32(bf)>>4)
if bg!=0{goto bm
}
dr=0
bn:if bg!=0{goto bo
}
bh=bf
bp:bi=int32(uint32(bh)>>2)
if bi!=0{goto bq
}
ds=0
br:if bi!=0{goto bs
}
dt=bh
bt:if am!=0{goto bu
}
du=do|base.B2i32(bb!=dp)|dq|dr|ds+base.B2i32(1<uint32(dt))
bv:dv=(ba^-1)&32+dj+du
dw=1
dx=dk-dw
if dx!=0{a9=a9+4
am=am-dw
dj=dv
dk=dx
dl=ba
goto bb
}
dy=dv
goto a8
bc:ba=dl
goto bd
be:do=dn
goto bf
bg:bd=bc
goto bh
bi:dq=8
goto bj
bk:bf=be
goto bl
bm:dr=4
goto bn
bo:bh=bg
goto bp
bq:ds=2
goto br
bs:dt=bi
goto bt
bu:du=dm
goto bv
a9:dz=dy
goto ba
av:y=0
goto l
aw:dC=dB
goto ax
ay:bl=bk
goto az
aA:dD=8
goto aB
aC:bn=bm
goto aD
aE:dE=4
goto aF
aG:bp=bo
goto aH
aI:dF=2
goto aJ
aK:dG=bq
goto aL
aM:fz=base.I32_div_s(y+7,int32(8))
br=fz
goto aN
aO:Fn17928(m)
a=m.M
fC=m.ExcPending
if fC!=0{goto a
}
Fn17929(m,9127215,503,8860381)
a=m.M
fD=m.ExcPending
if fD!=0{goto a
}
bs=0
Fn17930(m,16,524291,bs,bs)
a=m.M
fE=m.ExcPending
if fE!=0{goto a
}
g=bs
h= -1
goto b
m:fK=Fn17359(m,l,N,C,c,b)
a=m.M
fL=m.ExcPending
if fL!=0{goto a
}
if fK==0{goto bw
}
fP= *_i32(a,uint32(l2))
fQ=Fn17359(m,C,fP,C,c,b)
a=m.M
fR=m.ExcPending
if fR!=0{goto a
}
if fQ==0{goto bx
}
p=Fn17759(m,r)
a=m.M
fV=m.ExcPending
if fV!=0{goto a
}
if p==0{goto by
}
fZ=Fn17781(m,r,p,l,bQ,C,b)
a=m.M
f0=m.ExcPending
if f0!=0{goto a
}
if fZ==0{goto bz
}
f4=Fn17776(m,r,p,aD,0,b)
a=m.M
f5=m.ExcPending
if f5!=0{goto a
}
if f4==0{goto bA
}
f9=Fn17352(m,l,aD,c,b)
a=m.M
ga=m.ExcPending
if ga!=0{goto a
}
if f9==0{goto bB
}
z= *_i32(a,uint32(l2))
bx=0
ge=m.G0
f=ge-16
if z!=0{goto bC
}
dK=bx
bD:if dK==0{goto bE
}
an= *_i32(a,uint32(z))
ao= *_i32(a,uint32(l))
gf=int32(*_u8(a,uint32(l)+16))
if gf&4==0{goto bF
}
bG:A= *_i32(a,uint32(l)+4)
B= *_i32(a,uint32(z)+4)
if A<B{goto bH
}
k=B
bI:if k<=0{aq=bx
goto bJ
}
by=ao
dM=bx
bz=an
dN=k
bK:J= *_i32(a,uint32(by))
K= *_i32(a,uint32(bz))
dO=J^K
dP=31
bA=(J-K^K|dO^J)>>(uint(dP)%32)
*_i32(a,uint32(f)+12)=bA
dQ= -1
dR=bA^dQ
*_i32(a,uint32(f)+12)=dR
bB=(K^(J^(K-J)|dO))>>(uint(dP)%32)
*_i32(a,uint32(f)+12)=bB
dS=bB^dQ
*_i32(a,uint32(f)+12)=dS
dT=1
dU=dS&(bA|dM&dR)|bB&dT
dV=4
dW=dN-dT
if dW!=0{by=by+dV
dM=dU
bz=bz+dV
dN=dW
goto bK
}
aq=dU
bJ:if A<=B{L=aq
goto n
}
d5=A-k
if d5&1!=0{goto bL
}
bF=aq
bG=k
bM:if d5==1{L=bF
goto n
}
as=ao+bG<<2
d8=A-bG
d9=bF
bN:gj= *_i32(a,uint32(as))
if gj!=0{goto bO
}
at= -1
bP: *_i32(a,uint32(f)+12)=at
ea= -1
eb=at^ea
*_i32(a,uint32(f)+12)=eb
gk= *_i32(a,uint32(as+4))
if gk!=0{goto bQ
}
au=ea
bR: *_i32(a,uint32(f)+12)=au
ec=au^ -1
*_i32(a,uint32(f)+12)=ec
ed=1
ee=ec&ed|au&(eb&ed|d9&at)
ef=d8-2
if ef!=0{as=as+8
d8=ef
d9=ee
goto bN
}
L=ee
n:if B<=A{q=L
goto e
}
eg=B-k
if eg&1!=0{goto bS
}
bH=L
bI=k
bT:if eg==1{q=bH
goto e
}
aw=an+bI<<2
ei=B-bI
ej=bH
bU:gm= *_i32(a,uint32(aw))
if gm!=0{goto bV
}
ax= -1
bW: *_i32(a,uint32(f)+12)=ax
ek= -1
el=ax^ek
*_i32(a,uint32(f)+12)=el
gn= *_i32(a,uint32(aw+4))
if gn!=0{goto bX
}
ay=ek
bY: *_i32(a,uint32(f)+12)=ay
em=ay^ -1
*_i32(a,uint32(f)+12)=em
en=em|ay&(el|ej&ax)
eo=ei-2
if eo!=0{aw=aw+8
ei=eo
ej=en
goto bU
}
q=en
e:ep=q
bZ:g=p
h=base.B2i32(ep==0)
goto b
bw:Fn17928(m)
a=m.M
fM=m.ExcPending
if fM!=0{goto a
}
Fn17929(m,9127215,513,8860381)
a=m.M
fN=m.ExcPending
if fN!=0{goto a
}
bu=0
Fn17930(m,16,524291,bu,bu)
a=m.M
fO=m.ExcPending
if fO!=0{goto a
}
g=bu
h= -1
goto b
bx:Fn17928(m)
a=m.M
fS=m.ExcPending
if fS!=0{goto a
}
Fn17929(m,9127215,518,8860381)
a=m.M
fT=m.ExcPending
if fT!=0{goto a
}
bv=0
Fn17930(m,16,524291,bv,bv)
a=m.M
fU=m.ExcPending
if fU!=0{goto a
}
g=bv
h= -1
goto b
by:Fn17928(m)
a=m.M
fW=m.ExcPending
if fW!=0{goto a
}
Fn17929(m,9127215,523,8860381)
a=m.M
fX=m.ExcPending
if fX!=0{goto a
}
bw=0
Fn17930(m,16,524304,bw,bw)
a=m.M
fY=m.ExcPending
if fY!=0{goto a
}
g=bw
h= -1
goto b
bz:Fn17928(m)
a=m.M
f1=m.ExcPending
if f1!=0{goto a
}
Fn17929(m,9127215,527,8860381)
a=m.M
f2=m.ExcPending
if f2!=0{goto a
}
dH=0
Fn17930(m,16,524304,dH,dH)
a=m.M
f3=m.ExcPending
if f3!=0{goto a
}
g=p
h= -1
goto b
bA:Fn17928(m)
a=m.M
f6=m.ExcPending
if f6!=0{goto a
}
Fn17929(m,9127215,532,8860381)
a=m.M
f7=m.ExcPending
if f7!=0{goto a
}
dI=0
Fn17930(m,16,524304,dI,dI)
a=m.M
f8=m.ExcPending
if f8!=0{goto a
}
g=p
h= -1
goto b
bB:Fn17928(m)
a=m.M
gb=m.ExcPending
if gb!=0{goto a
}
Fn17929(m,9127215,537,8860381)
a=m.M
gc=m.ExcPending
if gc!=0{goto a
}
dJ=0
Fn17930(m,16,524291,dJ,dJ)
a=m.M
gd=m.ExcPending
if gd!=0{goto a
}
g=p
h= -1
goto b
bC:dK=l
goto bD
bE:dL=0
ep=base.B2i32(z==dL)-base.B2i32(l==dL)
goto bZ
b0:ap= *_i32(a,uint32(l)+4)
gh= *_i32(a,uint32(z)+4)
dX=ap-gh
if dX!=0{q=dX
goto e
}
bC=0
if ap<=bC{q=bC
goto e
}
dY=ap<<2-4
bD=dY+an
dZ=ap+1
bE=ao+dY
b1:d0= *_i32(a,uint32(bE))
d1= *_i32(a,uint32(bD))
if d0==d1{goto b2
}
if uint32(d1)<uint32(d0){goto b3
}
d4= -1
b4:q=d4
goto e
bF:gg=int32(*_u8(a,uint32(z)+16))
if gg&4==0{goto b0
}
goto bG
bH:k=A
goto bI
b2:d2=4
d3=dZ-1
if 2<=d3{bD=bD-d2
dZ=d3
bE=bE-d2
goto b1
}
q=bC
goto e
b3:d4=1
goto b4
bL:gi= *_i32(a,uint32(ao+k<<2))
if gi!=0{goto b5
}
ar= -1
b6: *_i32(a,uint32(f)+12)=ar
d6=ar^ -1
*_i32(a,uint32(f)+12)=d6
d7=1
bF=d6&d7|ar&aq
bG=k+d7
goto bM
b5:ar=0
goto b6
bO:at=0
goto bP
bQ:au=0
goto bR
bS:gl= *_i32(a,uint32(an+k<<2))
if gl!=0{goto b7
}
av= -1
b8: *_i32(a,uint32(f)+12)=av
eh=av^ -1
*_i32(a,uint32(f)+12)=eh
bH=eh|av&L
bI=k+1
goto bT
b7:av=0
goto b8
bV:ax=0
goto bW
bX:ay=0
goto bY
as:eq= *_i32(a,uint32(b)+36)
if eq!=0{goto b9
}
gp= *_i32(a,uint32(b)+24)
er=gp-1
*_i32(a,uint32(b)+24)=er
bJ= *_i32(a,uint32(b)+32)
gq= *_i32(a,uint32(b)+20)
az= *_i32(a,uint32(gq+er<<2))
if uint32(bJ)<=uint32(az){goto o
}
es= *_i32(a,uint32(b)+12)
aA=bJ-az
*_i32(a,uint32(b)+12)=es-aA
bK=1
bL=(es-bK)&15
if aA&bK==0{bM=aA
bN=bL
goto p
}
et=1
eu=aA-et
if bL!=0{bM=eu
bN=bL-et
goto p
}
gr= *_i32(a,uint32(b)+4)
gs= *_i32(a,uint32(gr)+320)
*_i32(a,uint32(b)+4)=gs
bM=eu
bN=15
p:if bJ==az+bK{goto o
}
bO=bN
ev=bM
ca:if bO==0{goto cb
}
bP=bO-1
cc:if bP!=0{goto cd
}
gv= *_i32(a,uint32(b)+4)
gw= *_i32(a,uint32(gv)+320)
*_i32(a,uint32(b)+4)=gw
ew=15
ce:ex=ev-2
if ex!=0{bO=ew
ev=ex
goto ca
}
o: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=az
goto k
b9: *_i32(a,uint32(b)+36)=eq-1
goto k
cb:gt= *_i32(a,uint32(b)+4)
gu= *_i32(a,uint32(gt)+320)
*_i32(a,uint32(b)+4)=gu
bP=15
goto cc
cd:ew=bP-1
goto ce
}
func Fn18317(m*base.Module,l0 int32){c:=m.M
var K,b,L,N,a,O,g,P,e,Q,d,R,S,h,i,T int64
var U,V,j,k,W,X,Y,l,n,Z,aa,aw,ab,o,ac,p int64
var ad,ae,af,q,r,ag,ah,ai,s,t,aj,ak,u,v,w,f int64
var x,al,y,z,am,A,B,an,C,D,ao,E,F,ap,G,H int64
var aq,I,J int64
var ar,as,at,au,av int32
K= *(*int64)(unsafe.Add(c,uint32(l0)+56))
b=56
L=int64(uint64(K)>>(uint(b)%64))
N= *(*int64)(unsafe.Add(c,uint32(l0)))
a=72057594037927935
O=L+N&a
g=O-a
P=g&a
e=1
Q=base.I64_extend_i32_u(base.B2i32(uint64(g)<uint64(O)))-e
d=8
R=Q<<(uint(d)%64)|int64(uint64(g)>>(uint(b)%64))
ar=l0+8
S= *(*int64)(unsafe.Add(c,uint32(ar)))
h=R+(S&a+int64(uint64(N)>>(uint(b)%64)))
i=h-a
T=Q+base.I64_extend_i32_u(base.B2i32(uint64(h)<uint64(R)))+base.I64_extend_i32_u(base.B2i32(uint64(i)<uint64(h)))-e
U=T<<(uint(d)%64)|int64(uint64(i)>>(uint(b)%64))
as=l0+16
V= *(*int64)(unsafe.Add(c,uint32(as)))
j=U+(int64(uint64(S)>>(uint(b)%64))+V&a)
k=j-a
W=T>>(uint(b)%64)+base.I64_extend_i32_u(base.B2i32(uint64(j)<uint64(U)))+base.I64_extend_i32_u(base.B2i32(uint64(k)<uint64(j)))-e
X=W<<(uint(d)%64)|int64(uint64(k)>>(uint(b)%64))
at=l0+24
Y= *(*int64)(unsafe.Add(c,uint32(at)))
l=X+(Y&a+int64(uint64(V)>>(uint(b)%64)))
n=l-a
Z=W>>(uint(b)%64)+base.I64_extend_i32_u(base.B2i32(uint64(l)<uint64(X)))+base.I64_extend_i32_u(base.B2i32(uint64(n)<uint64(l)))-e
aa=Z<<(uint(d)%64)|int64(uint64(n)>>(uint(b)%64))
aw= *(*int64)(unsafe.Add(c,uint32(l0)+32))
ab=aw+L
o=aa+(int64(uint64(Y)>>(uint(b)%64))+ab&a)
ac=72057594037927934
p=o-ac
ad=Z>>(uint(b)%64)+base.I64_extend_i32_u(base.B2i32(uint64(o)<uint64(aa)))+base.I64_extend_i32_u(base.B2i32(uint64(p)<uint64(o)))-e
ae=ad<<(uint(d)%64)|int64(uint64(p)>>(uint(b)%64))
au=l0+40
af= *(*int64)(unsafe.Add(c,uint32(au)))
q=ae+(int64(uint64(ab)>>(uint(b)%64))+af&a)
r=q-a
ag=ad>>(uint(b)%64)+base.I64_extend_i32_u(base.B2i32(uint64(q)<uint64(ae)))+base.I64_extend_i32_u(base.B2i32(uint64(r)<uint64(q)))-e
ah=ag<<(uint(d)%64)|int64(uint64(r)>>(uint(b)%64))
av=l0+48
ai= *(*int64)(unsafe.Add(c,uint32(av)))
s=ah+(ai&a+int64(uint64(af)>>(uint(b)%64)))
t=s-a
aj=ag>>(uint(b)%64)+base.I64_extend_i32_u(base.B2i32(uint64(s)<uint64(ah)))+base.I64_extend_i32_u(base.B2i32(uint64(t)<uint64(s)))-e
ak=aj<<(uint(d)%64)|int64(uint64(t)>>(uint(b)%64))
u=ak+(K&a+int64(uint64(ai)>>(uint(b)%64)))
v=u-a
w=(aj>>(uint(b)%64)+base.I64_extend_i32_u(base.B2i32(uint64(u)<uint64(ak)))+base.I64_extend_i32_u(base.B2i32(uint64(v)<uint64(u))))<<(uint(d)%64)|int64(uint64(v)>>(uint(b)%64))-256
f=w&a
x=P+f
*(*int64)(unsafe.Add(c,uint32(l0)))=x&a
al=base.I64_extend_i32_u(base.B2i32(uint64(x)<uint64(P)))<<(uint(d)%64)|int64(uint64(x)>>(uint(b)%64))
y=al+i&a
z=y+f
*(*int64)(unsafe.Add(c,uint32(ar)))=z&a
am=(base.I64_extend_i32_u(base.B2i32(uint64(y)<uint64(al)))+base.I64_extend_i32_u(base.B2i32(uint64(z)<uint64(y))))<<(uint(d)%64)|int64(uint64(z)>>(uint(b)%64))
A=am+k&a
B=A+f
*(*int64)(unsafe.Add(c,uint32(as)))=B&a
an=(base.I64_extend_i32_u(base.B2i32(uint64(A)<uint64(am)))+base.I64_extend_i32_u(base.B2i32(uint64(B)<uint64(A))))<<(uint(d)%64)|int64(uint64(B)>>(uint(b)%64))
C=an+n&a
D=C+f
*(*int64)(unsafe.Add(c,uint32(at)))=D&a
ao=(base.I64_extend_i32_u(base.B2i32(uint64(C)<uint64(an)))+base.I64_extend_i32_u(base.B2i32(uint64(D)<uint64(C))))<<(uint(d)%64)|int64(uint64(D)>>(uint(b)%64))
E=ao+p&a
F=E+w&ac
*(*int64)(unsafe.Add(c,uint32(l0)+32))=F&a
ap=(base.I64_extend_i32_u(base.B2i32(uint64(E)<uint64(ao)))+base.I64_extend_i32_u(base.B2i32(uint64(F)<uint64(E))))<<(uint(d)%64)|int64(uint64(F)>>(uint(b)%64))
G=ap+r&a
H=G+f
*(*int64)(unsafe.Add(c,uint32(au)))=H&a
aq=(base.I64_extend_i32_u(base.B2i32(uint64(G)<uint64(ap)))+base.I64_extend_i32_u(base.B2i32(uint64(H)<uint64(G))))<<(uint(d)%64)|int64(uint64(H)>>(uint(b)%64))
I=aq+t&a
J=I+f
*(*int64)(unsafe.Add(c,uint32(av)))=J&a
*(*int64)(unsafe.Add(c,uint32(l0)+56))=((base.I64_extend_i32_u(base.B2i32(uint64(I)<uint64(aq)))+base.I64_extend_i32_u(base.B2i32(uint64(J)<uint64(I))))<<(uint(d)%64)|int64(uint64(J)>>(uint(b)%64))+v+w)&a
return
}
func Fn19219(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var p,ax,ay,az,b,aA,aB,aC,X,j,aD,aE,aF,aG,Y,Z int32
var aH,f,q,r,aI,B,aa,ab,C,s,aJ,d,ac,aK,ad,aL int32
var aM,aN,aO,aP,J,K,aQ,D,ae,aR,aS,aT,af,aU,aV,aW int32
var aX,t,e,aY,ag,aZ,L,ah,a0,u,v,a1,a2,a3,a4,a5 int32
var ai,a6,a7,a8,a9,aj,k,ba,ak,bb,N,al,bc,bd,be,bf int32
var w,bg,bh,E,bi,bj,x,y,bk,F,am,an,G,z,bl,l int32
var c,bm,H,bn,g,bo,bp,bq,br,n,O,ao,bs,ap,o,P int32
var I,bt,bu,bv,A,bw,bx,by,bz,Q,aq,bA,ar,R,as,bB int32
var at,bC,bD,bE,bF,bG,bH,S,bI,bJ,bK,bL,bM,bN,bO,bP int32
var bQ,au,bR,h,bS int32
var i,bT,av,T,U,bU,aw,V,W int64
_,_,_=aV,a4,bg
p=0
ax=m.G0
ay=m.G4
if ax-ay<65536{goto p
}
az=m.G0
m.G0=az-32
if l0==0{h=p
goto b
}
if l2<=0{h=p
goto b
}
if l4==0{h=p
goto b
}
if l1==0{h=p
goto b
}
b=Fn18826(m,20,9118368,392)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if b==0{h=p
goto b
}
*_i32(a,uint32(b)+16)=l6
*_i32(a,uint32(b)+12)=l5
*_i32(a,uint32(b)+8)=l4
aB=m.T0[l5].(func(*base.Module,int32)int32)(m,l4)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if aB!=0{goto q
}
au=399
r:Fn18829(m,b,9118368,au)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
h=0
b:bS=m.G0
m.G0=bS+32
return h
p:base.Wasm_trap_unreachable()
for{}
a:return 0
q: *_i32(a,uint32(b))=l1
X= *_i32(a,uint32(l0)+4)
if X!=0{goto s
}
Y=l6
Z=l4
t:m.T0[Y].(func(*base.Module,int32))(m,Z)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
m:au=224
goto r
u:if l3!=0{goto v
}
f=9844351
w:q= *_i32(a,uint32(j))
i=base.I64_extend_i32_u(l2)
r=0
if q==r{d=r
goto c
}
aI= *_i32(a,uint32(q)+16)
if aI==0{d=r
goto c
}
bT= *_i64(a,uint32(q)+8)
if uint64(bT)<uint64(i){d=r
goto c
}
B= *_i32(a,uint32(q)+20)
if B==0{s=B
goto f
}
aa= *_i32(a,uint32(q))
if aa<2{s=B
goto f
}
av=base.I64_extend_i32_u(aa)
ab=B
T=av
U=av<<2-4
x:C= *_i32(a,uint32(ab+base.I32_wrap_i64(int64(uint64(i)>>(uint(U)%64)))&15<<2))
if C==0{s=C
goto f
}
if 2<uint64(T){ab=C
T=T-1
U=U-4
goto x
}
s=C
f:if s==0{d=r
goto c
}
aJ= *_i32(a,uint32(s+base.I32_wrap_i64(i)&15<<2))
d=aJ
c:if d!=0{goto y
}
z:J= *_i32(a,uint32(l0))
K=0
aQ=m.G0
D=aQ-16
m.G0=D
ae=Fn18739(m,J,2)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if ae==0{t=K
goto g
}
aS=Fn18729(m,J)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if aS==0{t=K
goto g
}
*_i32(a,uint32(D)+4)=f
af=Fn18716(m,ae,D+4)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
aV=Fn18729(m,J)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if af==0{t=K
goto g
}
aX= *_i32(a,uint32(af)+4)
t=aX
g:m.G0=D+16
*_i32(a,uint32(b)+4)=t
e=b+4
if t!=0{goto n
}
aY= *_i32(a,uint32(l0))
ag=Fn19236(m,aY,f)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
*_i32(a,uint32(e))=ag
if ag==0{goto h
}
L= *_i32(a,uint32(l0))
ah=0
a0=m.G0
u=a0-16
m.G0=u
v=Fn18739(m,L,2)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if v==0{E=ah
goto i
}
if f==0{goto A
}
a2=Fn18729(m,L)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if a2==0{E=ah
goto i
}
*_i32(a,uint32(u)+4)=f
if e==0{goto B
}
ai=Fn18716(m,v,u+4)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if ai!=0{goto C
}
aj=Fn37997(m,f)
a=m.M
k=Fn18826(m,aj+12,9131945,120)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if k!=0{goto D
}
E:Fn18829(m,k,9131945,132)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
w=0
d:bg=Fn18729(m,L)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
E=w
i:m.G0=u+16
if E!=0{goto n
}
bi= *_i32(a,uint32(e))
Fn19245(m,bi)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
*_i32(a,uint32(e))=0
h:bO= *_i32(a,uint32(b)+8)
bP= *_i32(a,uint32(b)+16)
m.T0[bP].(func(*base.Module,int32))(m,bO)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
goto m
s:j=X+l2&3<<4
aD= *_i32(a,uint32(j)+4)
aE= *_i32(a,uint32(aD))
if aE==1{goto u
}
aF= *_i32(a,uint32(b)+16)
aG= *_i32(a,uint32(b)+8)
Y=aF
Z=aG
goto t
v:f=l3
goto w
y:ac= *_i32(a,uint32(d)+8)
if ac==0{goto F
}
aK= *_i32(a,uint32(ac)+52)
ad=aK
G:aL= *_i32(a,uint32(j)+8)
*_i32(a,uint32(j)+8)=aL-ad
aM= *_i32(a,uint32(d)+8)
Fn18717(m,aM,11825)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO= *_i32(a,uint32(d)+8)
Fn18713(m,aO)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto z
F:ad=0
goto G
n:x= *_i32(a,uint32(j))
y=0
if x==y{l=y
goto e
}
bk= *_i32(a,uint32(x)+16)
if bk==0{l=y
goto e
}
bU= *_i64(a,uint32(x)+8)
if uint64(bU)<uint64(i){l=y
goto e
}
F= *_i32(a,uint32(x)+20)
if F==0{z=F
goto j
}
am= *_i32(a,uint32(x))
if am<2{z=F
goto j
}
aw=base.I64_extend_i32_u(am)
an=F
V=aw
W=aw<<2-4
H:G= *_i32(a,uint32(an+base.I32_wrap_i64(int64(uint64(i)>>(uint(W)%64)))&15<<2))
if G==0{z=G
goto j
}
if 2<uint64(V){an=G
V=V-1
W=W-4
goto H
}
z=G
j:if z==0{l=y
goto e
}
bl= *_i32(a,uint32(z+base.I32_wrap_i64(i)&15<<2))
l=bl
e:if l==0{goto I
}
n=l
J:O=0
ao= *_i32(a,uint32(n)+4)
if ao==O{goto K
}
bs= *_i32(a,uint32(ao))
ap=bs
L:if ap<=0{R=O
goto o
}
o=O
M:P= *_i32(a,uint32(n)+4)
I=0
if P==I{A=I
goto k
}
if o<0{A=I
goto k
}
bt= *_i32(a,uint32(P))
if bt<=o{A=I
goto k
}
bu= *_i32(a,uint32(P)+4)
bv= *_i32(a,uint32(bu+o<<2))
A=bv
k:bw= *_i32(a,uint32(A))
bx= *_i32(a,uint32(b))
if bw==bx{goto N
}
O:Q=o+1
aq= *_i32(a,uint32(n)+4)
if aq==0{goto P
}
bA= *_i32(a,uint32(aq))
ar=bA
Q:if Q<ar{o=Q
goto M
}
R=Q
o:as= *_i32(a,uint32(n)+4)
if as==0{goto R
}
bB= *_i32(a,uint32(as))
at=bB
S:if at!=R{goto T
}
bC= *_i32(a,uint32(n)+4)
bD=Fn19448(m,bC,b)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
if bD!=0{h=1
goto b
}
T:bF= *_i32(a,uint32(b)+8)
bG= *_i32(a,uint32(b)+16)
m.T0[bG].(func(*base.Module,int32))(m,bF)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
goto m
A:E=1
goto i
B:a4=Fn18715(m,v,u+4)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
w=1
goto d
C:a7= *_i32(a,uint32(e))
Fn19245(m,a7)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
a9= *_i32(a,uint32(ai)+4)
*_i32(a,uint32(e))=a9
w=1
goto d
D:ak=k+8
*_i32(a,uint32(k))=ak
bb= *_i32(a,uint32(e))
*_i32(a,uint32(k)+4)=bb
N=1
al=aj+N
if al!=0{goto U
}
V:bc=Fn18714(m,v,k)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if bc!=0{w=N
goto d
}
be= *_i32(a,uint32(v)+56)
if be==0{w=N
goto d
}
goto E
U:base.MemoryCopy(m,ak,f,al)
goto V
l:S= *_i32(a,uint32(c)+4)
if S!=0{goto W
}
X:Fn19451(m,S,11824)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
bJ= *_i32(a,uint32(c)+8)
Fn18717(m,bJ,11825)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
bL= *_i32(a,uint32(c)+8)
Fn18712(m,bL)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
Fn18829(m,c,9118368,250)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
goto h
I:c=Fn18827(m,12,9118368,447)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if c==0{goto h
}
H=Fn19435(m)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if H!=0{goto Y
}
Z: *_i32(a,uint32(c)+4)=H
if H==0{goto l
}
g=Fn18710(m,11826,11827)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if g!=0{goto aa
}
ab: *_i32(a,uint32(c)+8)=g
if g==0{goto l
}
*_i32(a,uint32(c))=l2
bp= *_i32(a,uint32(j))
bq=Fn19018(m,bp,i,c)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if bq==0{goto l
}
n=c
goto J
Y: *_i32(a,uint32(H)+24)=11823
goto Z
aa: *_i32(a,uint32(g)+24)=11831
*_i32(a,uint32(g)+20)=11830
*_i32(a,uint32(g)+12)=11828
*_i32(a,uint32(g)+16)=11829
goto ab
K:ap= -1
goto L
N:by= *_i32(a,uint32(A)+4)
bz= *_i32(a,uint32(e))
if by==bz{R=o
goto o
}
goto O
P:ar= -1
goto Q
R:at= -1
goto S
W: *_i32(a,uint32(S)+24)=11823
goto X
}
func Fn19287(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aY,k,w,c,aZ,a0,g,a1,a2,a3,x,a4,a5,T,j,f int32
var l,a6,a7,a8,b,a9,n,y,ba,z,bb,U,V,bc,W,X int32
var Y,bd,be,o,A,bf,B,bg,Z,aa,bh,ab,ac,ad,bi,bj int32
var p,C,bk,D,bl,ae,af,bm,ag,ah,ai,bn,bo,q,E,bp int32
var F,bq,aj,ak,br,al,am,an,bs,bt,r,G,bu,H,bv,ao int32
var ap,bw,aq,ar,as,bx,by,s,I,bz,J,bA,at,au,bB,av int32
var aw,ax,bC,bD,t,K,bE,L,bF,ay,az,bG,aA,bH,i,bI int32
var h,bJ,bK,bL,bM,aB,aC,u,N,bN,O,bO,aD,aE,bP,aF int32
var bQ,aG,bR,aH,bS,P,aI,bT,bU,Q,bV,bW,bX,aJ,aK,v int32
var R,bY,S,bZ,aL,aM,b0,aN,b1,aO,b2,aP,b3,b4,b5,b6 int32
var aQ,b7,b8,aR,b9,ca,aS,cb,cc,aT,cd,ce,aU,cf,cg,aV int32
var ch,ci,e,aW,cj,aX,d int32
var ck int64
aY=m.G0
k=aY-16
m.G0=k
w= *_i32(a,uint32(l1)+24)
c=Fn18739(m,w,5)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
a0= *_i32(a,uint32(l0)+12)
g=Fn17591(m,l1,a0)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if g==0{goto l
}
if c==0{goto m
}
if g==0{goto n
}
a5= *_i32(a,uint32(g))
T=a5
o:if T<=0{d=1
goto b
}
j=0
f=1
p:l=0
if g==l{b=l
goto d
}
if j<0{b=l
goto d
}
a6= *_i32(a,uint32(g))
if a6<=j{b=l
goto d
}
a7= *_i32(a,uint32(g)+4)
a8= *_i32(a,uint32(a7+j<<2))
b=a8
d:a9= *_i32(a,uint32(b)+4)
n=a9
y=8773743
q:ba=int32(*_i8(a,uint32(n)))
z=Fn18778(m,ba)
a=m.M
bb=int32(*_i8(a,uint32(y)))
U=Fn18778(m,bb)
a=m.M
if z!=U{W=U
goto r
}
V=1
bc=int32(*_u8(a,uint32(n)))
if bc!=0{n=n+V
y=y+V
goto q
}
W=z
r:if z-W==0{goto s
}
be= *_i32(a,uint32(b)+4)
o=be
A=8667458
t:bf=int32(*_i8(a,uint32(o)))
B=Fn18778(m,bf)
a=m.M
bg=int32(*_i8(a,uint32(A)))
Z=Fn18778(m,bg)
a=m.M
if B!=Z{ab=Z
goto u
}
aa=1
bh=int32(*_u8(a,uint32(o)))
if bh!=0{o=o+aa
A=A+aa
goto t
}
ab=B
u:if B-ab==0{goto v
}
bj= *_i32(a,uint32(b)+4)
p=bj
C=8464842
w:bk=int32(*_i8(a,uint32(p)))
D=Fn18778(m,bk)
a=m.M
bl=int32(*_i8(a,uint32(C)))
ae=Fn18778(m,bl)
a=m.M
if D!=ae{ag=ae
goto x
}
af=1
bm=int32(*_u8(a,uint32(p)))
if bm!=0{p=p+af
C=C+af
goto w
}
ag=D
x:if D-ag==0{goto y
}
bo= *_i32(a,uint32(b)+4)
q=bo
E=8594220
z:bp=int32(*_i8(a,uint32(q)))
F=Fn18778(m,bp)
a=m.M
bq=int32(*_i8(a,uint32(E)))
aj=Fn18778(m,bq)
a=m.M
if F!=aj{al=aj
goto A
}
ak=1
br=int32(*_u8(a,uint32(q)))
if br!=0{q=q+ak
E=E+ak
goto z
}
al=F
A:if F-al==0{goto B
}
bt= *_i32(a,uint32(b)+4)
r=bt
G=9072615
C:bu=int32(*_i8(a,uint32(r)))
H=Fn18778(m,bu)
a=m.M
bv=int32(*_i8(a,uint32(G)))
ao=Fn18778(m,bv)
a=m.M
if H!=ao{aq=ao
goto D
}
ap=1
bw=int32(*_u8(a,uint32(r)))
if bw!=0{r=r+ap
G=G+ap
goto C
}
aq=H
D:if H-aq==0{goto E
}
by= *_i32(a,uint32(b)+4)
s=by
I=8593704
F:bz=int32(*_i8(a,uint32(s)))
J=Fn18778(m,bz)
a=m.M
bA=int32(*_i8(a,uint32(I)))
at=Fn18778(m,bA)
a=m.M
if J!=at{av=at
goto G
}
au=1
bB=int32(*_u8(a,uint32(s)))
if bB!=0{s=s+au
I=I+au
goto F
}
av=J
G:if J-av==0{goto H
}
bD= *_i32(a,uint32(b)+4)
t=bD
K=8676868
I:bE=int32(*_i8(a,uint32(t)))
L=Fn18778(m,bE)
a=m.M
bF=int32(*_i8(a,uint32(K)))
ay=Fn18778(m,bF)
a=m.M
if L!=ay{aA=ay
goto J
}
az=1
bG=int32(*_u8(a,uint32(t)))
if bG!=0{t=t+az
K=K+az
goto I
}
aA=L
J:if L-aA==0{goto K
}
Fn17928(m)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
Fn17929(m,9134113,1006,8499428)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
ck= *_i64(a,uint32(b)+4)
*_i64(a,uint32(k))=ck
Fn17930(m,15,120,8607746,k)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
e=0
c:aW=j+1
if g==0{goto L
}
cj= *_i32(a,uint32(g))
aX=cj
M:if aW<aX{j=aW
f=e
goto p
}
d=e
b:m.G0=k+16
return d
a:return 0
l:Fn17928(m)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
Fn17929(m,9134113,953,8499428)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
x=0
Fn17930(m,15,119,x,x)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
d=x
goto b
m:d=0
goto b
n:T= -1
goto o
e:ch= *_i32(a,uint32(c)+20)
Fn18829(m,ch,9134113,931)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
*_i32(a,uint32(c)+20)=aV
e=f
goto c
s:X= *_i32(a,uint32(b)+8)
if X==0{goto N
}
Y=Fn18840(m,X,9134113,927)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if Y!=0{aV=Y
goto e
}
d=0
goto b
N:aV=0
goto e
f:cf= *_i32(a,uint32(c)+24)
Fn18829(m,cf,9134113,931)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
*_i32(a,uint32(c)+24)=aU
e=f
goto c
v:ac= *_i32(a,uint32(b)+8)
if ac==0{goto O
}
ad=Fn18840(m,ac,9134113,927)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if ad!=0{aU=ad
goto f
}
d=0
goto b
O:aU=0
goto f
g:cd= *_i32(a,uint32(c)+28)
Fn18829(m,cd,9134113,931)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
*_i32(a,uint32(c)+28)=aT
e=f
goto c
y:ah= *_i32(a,uint32(b)+8)
if ah==0{goto P
}
ai=Fn18840(m,ah,9134113,927)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if ai!=0{aT=ai
goto g
}
d=0
goto b
P:aT=0
goto g
h:cb= *_i32(a,uint32(c)+32)
Fn18829(m,cb,9134113,931)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
*_i32(a,uint32(c)+32)=aS
e=f
goto c
B:am= *_i32(a,uint32(b)+8)
if am==0{goto Q
}
an=Fn18840(m,am,9134113,927)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
if an!=0{aS=an
goto h
}
d=0
goto b
Q:aS=0
goto h
i:b9= *_i32(a,uint32(c)+36)
Fn18829(m,b9,9134113,931)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
*_i32(a,uint32(c)+36)=aR
e=f
goto c
E:ar= *_i32(a,uint32(b)+8)
if ar==0{goto R
}
as=Fn18840(m,ar,9134113,927)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
if as!=0{aR=as
goto i
}
d=0
goto b
R:aR=0
goto i
j:b7= *_i32(a,uint32(c)+40)
Fn18829(m,b7,9134113,931)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
*_i32(a,uint32(c)+40)=aQ
e=f
goto c
H:aw= *_i32(a,uint32(b)+8)
if aw==0{goto S
}
ax=Fn18840(m,aw,9134113,927)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
if ax!=0{aQ=ax
goto j
}
d=0
goto b
S:aQ=0
goto j
K:bH= *_i32(a,uint32(b)+8)
i=Fn18965(m,w,bH,0)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
if i!=0{goto T
}
aJ= *_i32(a,uint32(b)+8)
aK= *_i32(a,uint32(c)+16)
if aK!=0{goto U
}
aO=0
V:Fn18829(m,aO,9134113,112)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
aP=Fn18840(m,aJ,9134113,113)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
*_i32(a,uint32(c)+16)=aP
if aP!=0{e=f
goto c
}
d=0
goto b
T:h=Fn18739(m,w,5)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
if h!=0{goto W
}
aI=0
X:if aI==0{goto Y
}
Fn18947(m,i)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
e=f
goto c
W:if i==0{goto Z
}
bM= *_i32(a,uint32(h)+12)
if bM==i{P=1
goto k
}
aB= *_i32(a,uint32(i)+20)
aC= *_i32(a,uint32(h)+16)
if aC!=0{goto aa
}
aG=0
ab:Fn18829(m,aG,9134113,112)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
aH=Fn18840(m,aB,9134113,113)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
*_i32(a,uint32(h)+16)=aH
if aH==0{P=0
goto k
}
ac: *_i32(a,uint32(h)+12)=i
ad:P=1
k:aI=P
goto X
Z:bK= *_i32(a,uint32(h)+16)
Fn18829(m,bK,9134113,1066)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
*_i64(a,uint32(h)+12)=0
goto ad
aa:u=aC
N=aB
ae:bN=int32(*_i8(a,uint32(u)))
O=Fn18778(m,bN)
a=m.M
bO=int32(*_i8(a,uint32(N)))
aD=Fn18778(m,bO)
a=m.M
if O!=aD{aF=aD
goto af
}
aE=1
bP=int32(*_u8(a,uint32(u)))
if bP!=0{u=u+aE
N=N+aE
goto ae
}
aF=O
af:if O-aF==0{goto ac
}
bQ= *_i32(a,uint32(h)+16)
aG=bQ
goto ab
Y:Fn17928(m)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
Fn17929(m,9134113,986,8499428)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
Q=0
Fn17930(m,15,786691,Q,Q)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
Fn18947(m,i)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
d=Q
goto b
U:v=aK
R=aJ
ag:bY=int32(*_i8(a,uint32(v)))
S=Fn18778(m,bY)
a=m.M
bZ=int32(*_i8(a,uint32(R)))
aL=Fn18778(m,bZ)
a=m.M
if S!=aL{aN=aL
goto ah
}
aM=1
b0=int32(*_u8(a,uint32(v)))
if b0!=0{v=v+aM
R=R+aM
goto ag
}
aN=S
ah:if S-aN==0{e=f
goto c
}
b1= *_i32(a,uint32(c)+16)
aO=b1
goto V
L:aX= -1
goto M
}
func Fn21900(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,ac,O,Q,d,b,n,o,p,q,r,s,t,u,v,w int32
var x,y,z,A,B,C,ad,ae,af,ag,ah,ai,aj,R,S,ak int32
var P,T,al,U,am,an,ao,ap,aq,ar,as,at,au,av,aw,V int32
var ax,W,N,ay,az,aA,D,E,F,G,H,I,J,K,e,f int32
var g,h,i,j,k,l,X,Y,aB,aC,aD,aE,aF,aG,aH,aI int32
var aJ,aK,aL,aM,aN,aO,aP,aQ,Z,aR,aS,aa,aT,aU,aV,aW int32
var ab,aX,aY,aZ,a0,a1,a2,L int32
c=0
ac=m.G0
O=ac-16
m.G0=O
if l0==c{L=c
goto d
}
if l1==0{goto f
}
Q= *_i32(a,uint32(l1))
if Q==0{goto f
}
d=l1
b=Q
n=c
o=c
p=c
q=c
r=c
s=c
t=c
u=c
v=c
w=c
x=c
y=c
z=c
A=c
B=c
C=c
l:ad=int32(*_u8(a,uint32(b)))
switch ad-98{case 0:goto m
default:D=n
E=o
F=p
G=q
H=r
I=s
J=t
K=u
e=v
f=w
g=x
h=y
i=z
j=A
k=B
l=C
case 11:goto n
case 14:goto o
case 17:goto p
}
b:X=d+20
Y= *_i32(a,uint32(X))
if Y!=0{d=X
b=Y
n=D
o=E
p=F
q=G
r=H
s=I
t=J
u=K
v=e
w=f
x=g
y=h
z=i
A=j
B=k
C=l
goto l
}
if e==0{goto g
}
aB= *_i32(a,uint32(l0)+4)
aC= *_i32(a,uint32(aB)+52)
aD=Fn18902(m,e,aC<<3)
a=m.M
aE=m.ExcPending
if aE!=0{goto c
}
if aD!=0{goto g
}
L=0
d:m.G0=O+16
return L
f:L=1
goto d
a:D=n
E=o
F=p
G=q
H=r
I=s
J=t
K=u
e=v
f=w
g=x
h=y
i=z
j=A
k=B
l=C
goto b
e:Fn17928(m)
a=m.M
ay=m.ExcPending
if ay!=0{goto c
}
Fn17929(m,9109877,N,8676274)
a=m.M
az=m.ExcPending
if az!=0{goto c
}
*_i32(a,uint32(O))=b
Fn17930(m,57,252,9040380,O)
a=m.M
aA=m.ExcPending
if aA!=0{goto c
}
L=0
goto d
p:am=int32(*_u8(a,uint32(b)+1))
if am!=101{goto a
}
an=int32(*_u8(a,uint32(b)+2))
switch an-99{case 0:goto q
default:D=n
E=o
F=p
G=q
H=r
I=s
J=t
K=u
e=v
f=w
g=x
h=y
i=z
j=A
k=B
l=C
goto b
case 2:goto r
}
o:aj=int32(*_u8(a,uint32(b)+1))
switch aj-114{case 0:goto s
default:D=n
E=o
F=p
G=q
H=r
I=s
J=t
K=u
e=v
f=w
g=x
h=y
i=z
j=A
k=B
l=C
goto b
case 3:goto t
}
n:af=int32(*_u8(a,uint32(b)+1))
if af!=97{goto a
}
ag=int32(*_u8(a,uint32(b)+2))
switch ag-110{case 0:goto u
default:D=n
E=o
F=p
G=q
H=r
I=s
J=t
K=u
e=v
f=w
g=x
h=y
i=z
j=A
k=B
l=C
goto b
case 10:goto v
}
m:ae=Fn37990(m,8541645,b+1)
a=m.M
if ae!=0{goto a
}
if n==0{D=d
E=o
F=p
G=q
H=r
I=s
J=t
K=u
e=d
f=w
g=x
h=y
i=z
j=A
k=B
l=C
goto b
}
N=129
goto e
v:ai=Fn37990(m,8870724,b+3)
a=m.M
if ai!=0{goto a
}
if s==0{D=n
E=o
F=p
G=q
H=r
I=d
J=t
K=u
e=v
f=w
g=d
h=y
i=z
j=A
k=B
l=C
goto b
}
N=159
goto e
u:ah=Fn37990(m,8464458,b+3)
a=m.M
if ah!=0{goto a
}
if t==0{D=n
E=o
F=p
G=q
H=r
I=s
J=d
K=u
e=v
f=d
g=x
h=y
i=z
j=A
k=B
l=C
goto b
}
N=148
goto e
t:T=int32(*_u8(a,uint32(b)+2))
if T!=98{goto w
}
al=int32(*_u8(a,uint32(b)+3))
U=al
x:if U!=0{goto a
}
if r==0{D=n
E=o
F=p
G=q
H=d
I=s
J=t
K=u
e=v
f=w
g=x
h=y
i=d
j=A
k=B
l=C
goto b
}
N=187
goto e
s:R=int32(*_u8(a,uint32(b)+2))
if R!=105{goto y
}
S=int32(*_u8(a,uint32(b)+3))
if S!=118{goto z
}
ak=int32(*_u8(a,uint32(b)+4))
P=ak
h:if P!=0{goto a
}
if u==0{D=n
E=o
F=p
G=q
H=r
I=s
J=t
K=d
e=v
f=w
g=x
h=d
i=z
j=A
k=B
l=C
goto b
}
N=176
goto e
y:P=105-R
goto h
z:P=118-S
goto h
w:U=98-T
goto x
r:V=int32(*_u8(a,uint32(b)+3))
if V!=100{goto A
}
ax=int32(*_u8(a,uint32(b)+4))
W=ax
B:if W!=0{goto a
}
if o==0{D=n
E=d
F=p
G=q
H=r
I=s
J=t
K=u
e=v
f=w
g=x
h=y
i=z
j=A
k=B
l=d
goto b
}
N=264
goto e
q:ao=int32(*_u8(a,uint32(b)+3))
if ao!=117{goto a
}
ap=int32(*_u8(a,uint32(b)+4))
if ap!=114{goto a
}
aq=int32(*_u8(a,uint32(b)+5))
if aq!=105{goto a
}
ar=int32(*_u8(a,uint32(b)+6))
if ar!=116{goto a
}
as=int32(*_u8(a,uint32(b)+7))
if as!=121{goto a
}
at=int32(*_u8(a,uint32(b)+8))
if at!=45{goto a
}
au=int32(*_u8(a,uint32(b)+9))
switch au-98{case 0:goto C
case 1:default:D=n
E=o
F=p
G=q
H=r
I=s
J=t
K=u
e=v
f=w
g=x
h=y
i=z
j=A
k=B
l=C
goto b
}
aw=Fn37990(m,8404101,b+10)
a=m.M
if aw!=0{goto a
}
if p==0{D=n
E=o
F=d
G=q
H=r
I=s
J=t
K=u
e=v
f=w
g=x
h=y
i=z
j=A
k=d
l=C
goto b
}
N=246
goto e
C:av=Fn37990(m,8541645,b+10)
a=m.M
if av!=0{goto a
}
if q==0{D=n
E=o
F=p
G=d
H=r
I=s
J=t
K=u
e=v
f=w
g=x
h=y
i=z
j=d
k=B
l=C
goto b
}
N=235
goto e
A:W=100-V
goto B
c:return 0
g:if j==0{goto D
}
aF= *_i32(a,uint32(l0)+4)
aG= *_i32(a,uint32(aF)+12)
aH=Fn18902(m,j,aG)
a=m.M
aI=m.ExcPending
if aI!=0{goto c
}
if aH==0{L=0
goto d
}
D:if g==0{goto E
}
aJ= *_i32(a,uint32(l0)+4)
aK= *_i32(a,uint32(aJ)+56)
aL=Fn18902(m,g,aK)
a=m.M
aM=m.ExcPending
if aM!=0{goto c
}
if aL==0{L=0
goto d
}
E:if k==0{goto F
}
aN= *_i32(a,uint32(l0)+4)
aO= *_i32(a,uint32(aN)+44)
aP=Fn18897(m,k,aO)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto c
}
if aP==0{L=0
goto d
}
F:if l==0{goto i
}
Z= *_i32(a,uint32(l0)+152)
if Z==0{goto i
}
aR=Fn18917(m,l,Z,32)
a=m.M
aS=m.ExcPending
if aS!=0{goto c
}
if aR==0{L=0
goto d
}
i:if h==0{goto j
}
aa= *_i32(a,uint32(l0)+148)
if aa==0{goto j
}
aT= *_i32(a,uint32(l0)+4)
aU= *_i32(a,uint32(aT)+48)
aV=Fn18917(m,h,aa,aU)
a=m.M
aW=m.ExcPending
if aW!=0{goto c
}
if aV==0{L=0
goto d
}
j:if i==0{goto k
}
ab= *_i32(a,uint32(l0)+144)
if ab==0{goto k
}
aX= *_i32(a,uint32(l0)+4)
aY= *_i32(a,uint32(aX)+52)
aZ=Fn18917(m,i,ab,aY)
a=m.M
a0=m.ExcPending
if a0!=0{goto c
}
if aZ==0{L=0
goto d
}
k:if f==0{goto f
}
a1=Fn18915(m,f,9844351)
a=m.M
a2=m.ExcPending
if a2!=0{goto c
}
if a1!=0{goto f
}
L=0
goto d
}
func Fn23358(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var T,U,V,b,u,W,X,v,Y,Z,w,aa,i,x,ab,ac int32
var j,ad,ae,af,k,y,l,z,A,ag,ah,B,ai,aj,ak,al int32
var n,f,o,C,D,am,an,E,ao,ap,F,p,G,H,aq,ar int32
var as,I,at,J,au,av,aw,ax,K,ay,g,q,az,aA,aB,aC int32
var L,aD,aE,aF,h,aG,aH,aI,aJ,aK,r,aL,aM,aN,s,aO int32
var aP,N,aQ,c,aR,aS,aT,aU,O,d,e int32
var aV,aW,aX,aY,aZ,P,Q,R,S,t int64
_,_=aw,aM
T=m.G0
U=m.G4
if T-U<65536{goto g
}
V=m.G0
b=V-288
m.G0=b
*_i64(a,uint32(b)+276)=0
*_i32(a,uint32(b)+272)=200
u=0
*_i32(a,uint32(b)+264)=u
*_u16(a,uint32(b)+284)=uint16(u)
*_i32(a,uint32(b)+280)=14
aV= *(*int64)(unsafe.Add(a,_consts[101]))
*_i64(a,uint32(b)+64)=aV
aW= *(*int64)(unsafe.Add(a,_consts[102]))
*_i64(a,uint32(b)+70)=aW
*_i32(a,uint32(b)+268)=b- -64
W=int32(*_u8(a,uint32(l1)+7))
if W!=0{goto h
}
ae= *_i32(a,uint32(l1))
*_i32(a,uint32(b)+16)=ae
Fn22868(m,b+264,9584681,b+16)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
k=1
e:y= *_i32(a,uint32(b)+272)
l= *_i32(a,uint32(b)+280)
z=int32(*_u8(a,uint32(l1)+5))
if z&32!=0{goto i
}
n=y
f=l
o=0
C=z
j:if 64<=uint32(C&255){goto k
}
F=n
p=f
G=o
l:H=p+1
if uint32(F)<=uint32(H){goto m
}
*_i32(a,uint32(b)+280)=H
ar= *_i32(a,uint32(b)+268)
as=41
*_u8(a,uint32(ar+p))=uint8(as)
n:I= *_i32(a,uint32(b)+268)
if I==0{goto c
}
at= *_i32(a,uint32(b)+280)
J=0
*_u8(a,uint32(I+at))=uint8(J)
au= *_i32(a,uint32(b)+276)
if au==J{goto c
}
av=int32(*_u8(a,uint32(b)+285))
if av&4!=0{goto c
}
aw=Fn22875(m,b+264)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
c:K=Fn23075(m,l0,b- -64)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if K==0{goto o
}
aR=Fn22924(m,l0)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
*_i32(a,uint32(b))=aR
aT=Fn22877(m,8635152,b)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
*_i32(a,uint32(l5))=aT
O=K
p:d=0
e=O
b: *_i32(a,uint32(l4))=d
m.G0=b+288
return e
g:base.Wasm_trap_unreachable()
for{}
h:X=int32(*_u8(a,uint32(l1)+6))
*_i32(a,uint32(b)+48)=40
v=X<<2
Y= *_i32(a,uint32(v)+uint32(_consts[103]))
*_i32(a,uint32(b)+52)=Y
Fn22868(m,b+264,9584504,b+48)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
w=1
aa=int32(*_u8(a,uint32(l1)+7))
if uint32(aa)<2{k=w
goto e
}
i=v+24566356
x=w
q: *_i32(a,uint32(b)+32)=44
ab= *_i32(a,uint32(i))
*_i32(a,uint32(b)+36)=ab
Fn22868(m,b+264,9584504,b+32)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
j=x+1
ad=int32(*_u8(a,uint32(l1)+7))
if uint32(j)<uint32(ad){i=i+4
x=j
goto q
}
k=j
goto e
a:return 0
i:A=l+11
if uint32(y)<=uint32(A){goto r
}
*_i32(a,uint32(b)+280)=A
ah= *_i32(a,uint32(b)+268)
B=ah+l
ai= *(*int32)(unsafe.Add(a,_consts[104]))
*_i32(a,uint32(B)+7)=ai
aX= *(*int64)(unsafe.Add(a,_consts[105]))
*_i64(a,uint32(B))=aX
s:aj= *_i32(a,uint32(b)+272)
ak= *_i32(a,uint32(b)+280)
al=int32(*_u8(a,uint32(l1)+5))
n=aj
f=ak
o=1
C=al
goto j
r:Fn22863(m,b+264,9250837,11)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto s
k:D=f+14
if uint32(n)<=uint32(D){goto t
}
*_i32(a,uint32(b)+280)=D
an= *_i32(a,uint32(b)+268)
E=an+f
aY= *(*int64)(unsafe.Add(a,_consts[106]))
*_i64(a,uint32(E)+6)=aY
aZ= *(*int64)(unsafe.Add(a,_consts[107]))
*_i64(a,uint32(E))=aZ
u:ao= *_i32(a,uint32(b)+280)
ap= *_i32(a,uint32(b)+272)
F=ap
p=ao
G=o+1
goto l
t:Fn22863(m,b+264,9250849,14)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto u
m:Fn22863(m,b+264,9560404,1)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto n
o:g=7
q=0
az=Fn22857(m)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if az!=0{d=q
e=g
goto b
}
aB= *(*int32)(unsafe.Add(a,_consts[108]))
if aB!=0{goto v
}
aP= *(*int32)(unsafe.Add(a,_consts[109]))
N=m.T0[aP].(func(*base.Module,int32)int32)(m,24)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if N==0{d=q
e=g
goto b
}
c=N
f:t=0
*_i64(a,uint32(c)+16)=t
*_i64(a,uint32(c)+8)=t
*_i64(a,uint32(c))=t
*_i32(a,uint32(c)+16)=l1
*_u8(a,uint32(c)+21)=uint8(k)
*_i32(a,uint32(c)+12)=l0
*_u8(a,uint32(c)+20)=uint8(G)
d=c
e=0
goto b
v:aC= *(*int32)(unsafe.Add(a,_consts[110]))
L=m.T0[aC].(func(*base.Module,int32)int32)(m,24)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aE= *(*int32)(unsafe.Add(a,_consts[111]))
if uint32(aE)<=23{goto w
}
x:P= *(*int64)(unsafe.Add(a,_consts[112]))
if P<=0{goto d
}
Q=base.I64_extend_i32_s(L)
R=int64(*(*uint32)(unsafe.Add(a,_consts[113])))
if P-Q<=R{goto y
}
*(*int32)(unsafe.Add(a,_consts[114]))=0
d:aF= *(*int32)(unsafe.Add(a,_consts[109]))
h=m.T0[aF].(func(*base.Module,int32)int32)(m,L)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if h==0{d=q
e=g
goto b
}
aH= *(*int32)(unsafe.Add(a,_consts[115]))
aI=m.T0[aH].(func(*base.Module,int32)int32)(m,h)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aK= *(*int32)(unsafe.Add(a,_consts[113]))
r=aI+aK
*(*int32)(unsafe.Add(a,_consts[113]))=r
aL= *(*int32)(unsafe.Add(a,_consts[116]))
if uint32(aL)<uint32(r){goto z
}
A:aM=28166884
aN= *(*int32)(unsafe.Add(a,_consts[117]))
s=aN+1
*(*int32)(unsafe.Add(a,_consts[117]))=s
aO= *(*int32)(unsafe.Add(a,_consts[118]))
if uint32(s)<=uint32(aO){c=h
goto f
}
*(*int32)(unsafe.Add(a,_consts[118]))=s
c=h
goto f
w: *(*int32)(unsafe.Add(a,_consts[111]))=24
goto x
y: *(*int32)(unsafe.Add(a,_consts[114]))=1
S= *(*int64)(unsafe.Add(a,_consts[119]))
if S==0{goto d
}
if R<S-Q{goto d
}
O=g
goto p
z: *(*int32)(unsafe.Add(a,_consts[116]))=r
goto A
}
func Fn24804(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var t,aq,b,ar,as,at,u,J,K,d,i,v,au,L,N,O int32
var P,av,aw,w,ax,Q,x,q,ay,az,aA,aB,aC,y,R,S int32
var e,j,z,aD,T,U,V,W,aE,aF,A,aG,X,B,r,aH int32
var aI,aJ,aK,Y,aL,aM,aN,aO,aP,Z,C,aQ,aR,aS,aa,ab int32
var ac,aT,aU,aV,k,aW,aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6 int32
var a7,a8,c int32
var D,a9,ba,bb,bc,bd,be,bf,bg,bh,ad,ae,E,af,ag,l int64
var F,ah,bi,bj,ai,bk,f,n,aj,o,G,ak,bl,bm,bn,g int64
var p,s,al,am,bo,bp,an,ao,ap,H,h,bq,br,bs,I,bt int64
var bu,bv,bw,bx int64
_=a7
t=0
D=0
aq=m.G0
b=aq-160
m.G0=b
ar=Fn24815(m,l0,l1)
a=m.M
as=int32(*_u8(a,uint32(l0)+1564))
if as&1!=0{c=t
goto b
}
at= *_i32(a,uint32(l0)+356)
if at!=0{goto k
}
aC= *_i32(a,uint32(l0)+352)
if aC==0{goto i
}
y=b+112
R=0
S=16394
*_u16(a,uint32(y)+4)=uint16(R)
if l0==0{goto c
}
e= *_i32(a,uint32(l0)+20)
if e==0{goto c
}
j=int32(*_u16(a,uint32(e)+84))
if j==0{goto l
}
z=j<<1
m:aD=int32(*_u16(a,uint32(z+(e+84))))
if S==aD{goto c
}
T=z-2
if T!=0{z=T
goto m
}
if 14<uint32(j){goto c
}
U=j
n:V=1
*_u16(a,uint32(e+U<<(uint(V)%32))+86)=uint16(S)
*_i32(a,uint32(y))=e
W=j+V
*_u16(a,uint32(e)+84)=uint16(W)
*_u16(a,uint32(y)+4)=uint16(W)
c:aE= *_i32(a,uint32(l0)+420)
bd= *_i64(a,uint32(l0)+1232)
be= *_i64(a,uint32(l0)+1240)
bf= *_i64(a,uint32(l0)+1128)
bg= *_i64(a,uint32(l0)+1136)
aF= *_i32(a,uint32(l0)+352)
A=m.T0[aF].(func(*base.Module,int32,float64,float64,float64,float64)int32)(m,aE,base.F64_convert_i64_s(bd),base.F64_convert_i64_s(be),base.F64_convert_i64_s(bf),base.F64_convert_i64_s(bg))
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
X=b+112
B=int32(*_u16(a,uint32(X)+4))
if B==0{goto d
}
r= *_i32(a,uint32(X))
if r==0{goto d
}
aH= *_i32(a,uint32(r))
if aH!=764702{goto d
}
aI=int32(*_u16(a,uint32(r)+84))
if uint32(aI)<uint32(B){goto d
}
aJ=B-1
*_u16(a,uint32(r)+84)=uint16(aJ)
d:if A==0{goto o
}
if A==268435457{goto i
}
Fn24486(m,l0,9033515,0)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
c=42
b:m.G0=b+160
return c
i:if ar==0{c=t
goto b
}
bh= *_i64(a,uint32(l0)+1400)
ad=base.I64_div_s(bh,int64(1000000))
Y=int32(*_u8(a,uint32(l0)+1564))
if Y&8==0{goto p
}
C=Y
q:E=0
if C&2==0{f=E
n=E
goto e
}
af=0
ag= *_i64(a,uint32(l0)+1144)
if ag<=af{f=E
n=af
goto e
}
l= *_i64(a,uint32(l0)+1128)
F=base.I64_div_s(l,ag)
ah= *_i64(a,uint32(l0)+1136)
if 10001<=l{goto r
}
ai=0
if l<=ai{f=F
n=ai
goto e
}
bk=base.I64_div_s(ah*100,l)
f=F
n=bk
e:if C&4==0{goto s
}
aj= *_i64(a,uint32(l0)+1248)
if aj<=0{goto t
}
o= *_i64(a,uint32(l0)+1232)
G=base.I64_div_s(o,aj)
ak= *_i64(a,uint32(l0)+1240)
if 10001<=o{goto u
}
if o<=0{g=G
p=D
goto f
}
bn=base.I64_div_s(ak*100,o)
g=G
p=bn
f:if g<f{goto v
}
s=g
w:al=0
if al<s{goto x
}
am=al
y:Fn24816(m,b+104,am)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
Fn24816(m,b+96,s)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
Fn24816(m,b+88,ad)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
bo= *_i64(a,uint32(l0)+1136)
bp= *_i64(a,uint32(l0)+1240)
an=bo+bp
aa=int32(*_u8(a,uint32(l0)+1564))
if aa&2!=0{goto z
}
ab=1136
A:ao= *_i64(a,uint32(l0+ab))
if aa&4!=0{goto B
}
ac=1240
C:ap= *_i64(a,uint32(l0+ac))
H=ao+ap
if base.B2i32(ap<0)^base.B2i32(H<ao)!=0{goto D
}
h=H
E:if 10001<=h{goto F
}
if h<=0{I=0
goto j
}
bs=base.I64_div_s(an*100,h)
I=bs
j:aT= *_i32(a,uint32(l0)+280)
aU=Fn24817(m,h,b+112|14)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
bt= *_i64(a,uint32(l0)+1240)
k=Fn24817(m,bt,b+112)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
bu= *_i64(a,uint32(l0)+1136)
aX=Fn24817(m,bu,k+7)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
bv= *_i64(a,uint32(l0)+1248)
aZ=Fn24817(m,bv,k+21)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
bw= *_i64(a,uint32(l0)+1144)
a1=Fn24817(m,bw,k+28)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
bx= *_i64(a,uint32(l0)+1344)
a3=Fn24817(m,bx,k+35)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
*_i32(a,uint32(b- -64))=a3
*_i32(a,uint32(b+48))=a1
*_i32(a,uint32(b+44))=aZ
*_i32(a,uint32(b+40))=aX
*_i64(a,uint32(b+32))=n
*_i32(a,uint32(b+24))=k
*_i64(a,uint32(b+16))=p
*_i32(a,uint32(b+60))=b+104
*_i32(a,uint32(b+56))=b+88
*_i32(a,uint32(b+52))=b+96
*_i32(a,uint32(b)+8)=aU
*_i64(a,uint32(b))=I
Fn24731(m,aT,8612364,b)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
a6= *_i32(a,uint32(l0)+280)
a7=Fn37926(m,a6)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
c=t
goto b
k:u=b+112
J=0
K=16399
*_u16(a,uint32(u)+4)=uint16(J)
if l0==0{goto g
}
d= *_i32(a,uint32(l0)+20)
if d==0{goto g
}
i=int32(*_u16(a,uint32(d)+84))
if i==0{goto G
}
v=i<<1
H:au=int32(*_u16(a,uint32(v+(d+84))))
if K==au{goto g
}
L=v-2
if L!=0{v=L
goto H
}
if 14<uint32(i){goto g
}
N=i
I:O=1
*_u16(a,uint32(d+N<<(uint(O)%32))+86)=uint16(K)
*_i32(a,uint32(u))=d
P=i+O
*_u16(a,uint32(d)+84)=uint16(P)
*_u16(a,uint32(u)+4)=uint16(P)
g:av= *_i32(a,uint32(l0)+420)
a9= *_i64(a,uint32(l0)+1232)
ba= *_i64(a,uint32(l0)+1240)
bb= *_i64(a,uint32(l0)+1128)
bc= *_i64(a,uint32(l0)+1136)
aw= *_i32(a,uint32(l0)+356)
w=m.T0[aw].(func(*base.Module,int32,int64,int64,int64,int64)int32)(m,av,a9,ba,bb,bc)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
Q=b+112
x=int32(*_u16(a,uint32(Q)+4))
if x==0{goto h
}
q= *_i32(a,uint32(Q))
if q==0{goto h
}
ay= *_i32(a,uint32(q))
if ay!=764702{goto h
}
az=int32(*_u16(a,uint32(q)+84))
if uint32(az)<uint32(x){goto h
}
aA=x-1
*_u16(a,uint32(q)+84)=uint16(aA)
h:if w==0{goto J
}
if w==268435457{goto i
}
Fn24486(m,l0,9033515,0)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
c=42
goto b
G:N=J
goto I
a:return 0
J:c=w
goto b
l:U=R
goto n
o:c=A
goto b
p:ae= *_i64(a,uint32(l0)+1920)
if ae!=0{goto K
}
L:aN= *_i32(a,uint32(l0)+280)
Fn24731(m,aN,9769203,0)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP=int32(*_u8(a,uint32(l0)+1564))
Z=aP|8
*_u8(a,uint32(l0)+1564)=uint8(Z)
C=Z
goto q
K:aL= *_i32(a,uint32(l0)+280)
*_i64(a,uint32(b)+80)=ae
Fn24731(m,aL,9763800,b+80)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto L
r:bi=base.I64_div_u_s(l,int64(100))
bj=base.I64_div_s(ah,bi)
f=F
n=bj
goto e
s:g=0
p=D
goto f
t:g=0
p=D
goto f
u:bl=base.I64_div_u_s(o,int64(100))
bm=base.I64_div_s(ak,bl)
g=G
p=bm
goto f
v:s=f
goto w
x:am=s-ad
goto y
z:ab=1128
goto A
B:ac=1232
goto C
D:h=H>>63^int64(-9223372036854775807-1)
goto E
F:bq=base.I64_div_u_s(h,int64(100))
br=base.I64_div_s(an,bq)
I=br
goto j
}
func Fn25371(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var az,aA,aB,aC,p,aD,T,b,aE,c,U,aF,q,aG,g,V int32
var f,W,aH,X,aI,B,w,C,Y,d,aJ,D,aK,e,aL,aM int32
var aN,E,F,G,aO,aP,Z,aa,aQ,r,H,I,aR,aS,J,s int32
var l,aT,aU,ab,aV,ac,K,aW,aX,L,t,aY,aZ,ad,a0,N int32
var ae,af,h,ag,a1,u,a2,ah,a3,ai,x,aj,i,O,a4,a5 int32
var y,a6,a7,a8,a9,ba,bb,bc,ak,P,al,am,bd,be,Q,o int32
var z,bf,bg,bh,bi,R,bj,A,S,bk,bl,bm,n,bn,bo,an int32
var bp,ao,bq,j,br,bs,ap,bt,v,bu int32
var aq,bv,bw,bx,by,k,ar,as,at,au,av,aw,ax,bz,bA,bB int64
var bC,ay int64
_=aG
az=m.G0
aA=m.G4
if az-aA<65536{goto g
}
aB=m.G0
m.G0=aB-32
aC= *_i32(a,uint32(l0)+16)
p=Fn25192(m,aC,8746260)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
T=0
*_i32(a,uint32(l5))=T
if p==T{goto h
}
b= *_i32(a,uint32(p)+64)
aE=m.G0
c=aE-16
m.G0=c
if b==0{goto i
}
U=16
aF=m.G0
q=aF-U
m.G0=q
*_i64(a,uint32(q)+8)=0
aq=1000000000
aG=Fn37745(m,0,aq,q+8)
a=m.M
bv= *_i64(a,uint32(q)+8)
bw=base.I64_div_u_s(bv,aq)
m.G0=q+16
j:g= *_i32(a,uint32(b)+12)
V= *_i32(a,uint32(g))
f= *_i32(a,uint32(V)+76)
W=0
*_i32(a,uint32(c)+12)=W
*_i32(a,uint32(c)+4)=W
aH= *_i32(a,uint32(g)+108)
if aH==3{goto e
}
X=0
*_i32(a,uint32(g)+40)=X
aI= *_i32(a,uint32(b)+uint32(_consts[120]))
bx= *_i64(a,uint32(b)+uint32(_consts[121]))
by= *_i64(a,uint32(b)+uint32(_consts[122]))
*_i32(a,uint32(g)+108)=X
B=aI+base.I32_wrap_i64(by-bx)
if uint32(B)<uint32(l3){goto k
}
l:af= *_i32(a,uint32(b)+uint32(_consts[123]))
if af==0{goto e
}
h=af
m:ag= *_i32(a,uint32(h)+32)
if ag!=0{goto n
}
o:ai= *_i32(a,uint32(h))
if ai!=0{h=ai
goto m
}
e:x=0
*_i32(a,uint32(g)+108)=x
aj= *_i32(a,uint32(b)+uint32(_consts[123]))
if aj==x{R=x
goto f
}
i=aj
O=x
p:a4= *_i32(a,uint32(i)+32)
if a4|O!=0{R=O
goto f
}
a5= *_i32(a,uint32(i)+36)
y=Fn25749(m,g,101,a5,c+4,c+12,9)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if y== -38{goto q
}
if y<0{goto r
}
ak= *_i32(a,uint32(c)+4)
P= *_i32(a,uint32(ak+5))
al=8
am=int32(uint32((P^base.I32_rotr(P,int32(16)))&-16711936)>>(uint(al)%32))^base.I32_rotr(P,al)
bd= *_i32(a,uint32(f)+12)
m.T0[bd].(func(*base.Module,int32,int32))(m,ak,f)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
*_i32(a,uint32(g)+40)=am
if am!=0{goto s
}
bA= *_i64(a,uint32(b)+uint32(_consts[121]))
Q= *_i32(a,uint32(i)+24)
*_i64(a,uint32(b)+uint32(_consts[121]))=bA+base.I64_extend_i32_u(Q)
o= *_i32(a,uint32(i))
z= *_i32(a,uint32(i)+4)
if z!=0{goto t
}
bf= *_i32(a,uint32(i)+8)
*_i32(a,uint32(bf)+4)=o
u:if o!=0{goto v
}
bg= *_i32(a,uint32(i)+8)
*_i32(a,uint32(bg))=z
w:bh= *_i32(a,uint32(f)+12)
m.T0[bh].(func(*base.Module,int32,int32))(m,i,f)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if o!=0{i=o
O=Q
goto p
}
R=Q
f:bj= *_i32(a,uint32(b)+uint32(_consts[120]))
A=bj+R
if A==0{goto x
}
if uint32(A)<uint32(l3){goto y
}
S=l3
z: *_i32(a,uint32(b)+uint32(_consts[120]))=A-S
n=S
b:if n!= -37{j=n
goto c
}
A:bn= *_i32(a,uint32(b)+12)
bo= *_i32(a,uint32(bn))
an= *_i32(a,uint32(bo)+76)
bp= *_i32(a,uint32(an)+96)
if bp==0{goto B
}
ao=Fn25744(m,an,bw)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if ao==0{goto j
}
j=ao
c:m.G0=c+16
if j== -37{goto C
}
ap=0
*_i32(a,uint32(p)+44)=ap
if j<ap{goto D
}
*_i32(a,uint32(l5))=j
v=0
d:bu=m.G0
m.G0=bu+32
return v
g:base.Wasm_trap_unreachable()
for{}
a:return 0
h:v=2
goto d
i:j= -39
goto c
k:w=l3-B
C=l2+B
E:Y=30000
if uint32(Y)<=uint32(w){goto F
}
d=w
G:aJ= *_i32(a,uint32(b)+uint32(_consts[124]))
D=d+aJ
aK= *_i32(a,uint32(f)+4)
e=m.T0[aK].(func(*base.Module,int32,int32)int32)(m,D+73,f)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if e==0{goto H
}
*_i32(a,uint32(e)+28)=0
*_i32(a,uint32(e)+24)=d
*_i32(a,uint32(e)+32)=D+25
*_i32(a,uint32(c)+8)=e+40
E=8
F=c+E
G=D+21
aO= *_i32(a,uint32(F))
*_i32(a,uint32(aO))=int32(uint32((G^base.I32_rotr(G,int32(16)))&-16711936)>>(uint(E)%32))^base.I32_rotr(G,E)
aP= *_i32(a,uint32(F))
*_i32(a,uint32(F))=aP+4
Z= *_i32(a,uint32(c)+8)
aa=1
*_i32(a,uint32(c)+8)=Z+aa
aQ=6
*_u8(a,uint32(Z))=uint8(aQ)
r= *_i32(a,uint32(g)+4)
*_i32(a,uint32(e)+36)=r
*_i32(a,uint32(g)+4)=r+aa
H=8
I=c+H
aR= *_i32(a,uint32(I))
*_i32(a,uint32(aR))=int32(uint32((r^base.I32_rotr(r,int32(16)))&-16711936)>>(uint(H)%32))^base.I32_rotr(r,H)
aS= *_i32(a,uint32(I))
*_i32(a,uint32(I))=aS+4
J=8
s=c+J
l= *_i32(a,uint32(b)+uint32(_consts[124]))
aT= *_i32(a,uint32(s))
*_i32(a,uint32(aT))=int32(uint32((l^base.I32_rotr(l,int32(16)))&-16711936)>>(uint(J)%32))^base.I32_rotr(l,J)
aU= *_i32(a,uint32(s))
ab=aU+4
*_i32(a,uint32(s))=ab
if l!=0{goto I
}
J:ac=8
K=c+ac
k= *_i64(a,uint32(b)+uint32(_consts[122]))
aW= *_i32(a,uint32(K))
ar=56
as=65280
at=40
au=16711680
av=24
aw=4278190080
ax=8
*_i64(a,uint32(aW))=k<<(uint(ar)%64)|k&as<<(uint(at)%64)|(k&au<<(uint(av)%64)|k&aw<<(uint(ax)%64))|(int64(uint64(k)>>(uint(ax)%64))&aw|int64(uint64(k)>>(uint(av)%64))&au|(int64(uint64(k)>>(uint(at)%64))&as|int64(uint64(k)>>(uint(ar)%64))))
aX= *_i32(a,uint32(K))
*_i32(a,uint32(K))=aX+ac
bz= *_i64(a,uint32(b)+uint32(_consts[122]))
*_i64(a,uint32(b)+uint32(_consts[122]))=bz+base.I64_extend_i32_u(d)
L=8
t=c+L
aY= *_i32(a,uint32(t))
*_i32(a,uint32(aY))=int32(uint32((d^base.I32_rotr(d,int32(16)))&-16711936)>>(uint(L)%32))^base.I32_rotr(d,L)
aZ= *_i32(a,uint32(t))
ad=aZ+4
*_i32(a,uint32(t))=ad
if d!=0{goto K
}
L: *_i32(a,uint32(e))=0
*_i32(a,uint32(e)+8)=b+4172
N= *_i32(a,uint32(b)+uint32(_consts[125]))
*_i32(a,uint32(b)+uint32(_consts[125]))=e
*_i32(a,uint32(e)+4)=N
if N!=0{goto M
}
*_i32(a,uint32(b)+uint32(_consts[123]))=e
N:ae=w-d
if ae!=0{w=ae
C=d+C
goto E
}
goto l
F:d=Y
goto G
H:aM=Fn25714(m,f,-6,9291531)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
n=aM
goto b
I:if l!=0{goto O
}
P:aV= *_i32(a,uint32(s))
*_i32(a,uint32(s))=aV+l
goto J
O:base.MemoryCopy(m,ab,b+U,l)
goto P
K:if d!=0{goto Q
}
R:a0= *_i32(a,uint32(t))
*_i32(a,uint32(t))=a0+d
goto L
Q:base.MemoryCopy(m,ad,C,d)
goto R
M: *_i32(a,uint32(N))=e
goto N
n:a1= *_i32(a,uint32(h)+28)
u=Fn25601(m,V,h+a1+40,ag)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if u<0{n=u
goto b
}
ah= *_i32(a,uint32(h)+32)
*_i32(a,uint32(h)+32)=ah-u
a3= *_i32(a,uint32(h)+28)
*_i32(a,uint32(h)+28)=a3+u
if u!=ah{goto e
}
goto o
s:Fn25754(m,b)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
bB=int64(*_u32(a,uint32(b)+uint32(_consts[120])))
*_i32(a,uint32(b)+uint32(_consts[120]))=0
bC= *_i64(a,uint32(b)+uint32(_consts[121]))
ay=bC-bB
*_i64(a,uint32(b)+uint32(_consts[122]))=ay
*_i64(a,uint32(b)+uint32(_consts[121]))=ay
bl=Fn25714(m,f,-31,9062550)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
n=bl
goto b
q:a7= *_i32(a,uint32(c)+12)
if a7!=0{goto S
}
T:bb=Fn25714(m,f,-31,8468941)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
n=bb
goto b
S:a8= *_i32(a,uint32(c)+4)
a9= *_i32(a,uint32(f)+12)
m.T0[a9].(func(*base.Module,int32,int32))(m,a8,f)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
goto T
r:if y!= -37{n=y
goto b
}
*_i32(a,uint32(g)+108)=3
goto A
t: *_i32(a,uint32(z))=o
goto u
v: *_i32(a,uint32(o)+4)=z
goto w
x:j=0
goto c
y:S=A
goto z
B:j= -37
goto c
C:br= *_i32(a,uint32(p)+52)
bs= *_i32(a,uint32(br)+360)
*_i32(a,uint32(p)+44)=bs&3
v=81
goto d
U:bt=int32(*_u8(a,uint32(j)+uint32(_consts[126])))
v=bt
goto d
D:if 4294967265<uint32(j){goto U
}
v=79
goto d
}
func Fn26104(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var U,V,W,X,Y,Z,B,aa,h,ab,j,ac,n,r,ad,C int32
var D,E,d,e,f,g,s,ae,af,ag,ah,k,i,l,o,p int32
var F,q,aI,b,G,ai,H,aj,ak,I,al,J,am,u,an,aJ int32
var ao,ap,aq,K,ar,L,as,N,at,O,aK,P,Q,v,aL,au int32
var aM,w,av,aw,ax,t,aN,ay,x,aO,az,R,aA,aB,aP,aC int32
var aQ,y,z,c,aD,aR,aS int32
var aE,aF,A,aG,S,aH,T int64
U=0
if l0!=0{goto o
}
p:V=l1-258
if int32(1)<<(uint(V)%32)&57!=0{goto q
}
W=0
r:if W!=0{goto d
}
X=l1-2306
if int32(1)<<(uint(X)%32)&25!=0{goto s
}
Y=0
t:if Y!=0{goto d
}
if l1==2817{goto d
}
if l1!=769{c=l0
goto a
}
d:if 134217728<uint32(l2){c=l0
goto a
}
if 134217728<uint32(l3){c=l0
goto a
}
Z=12
B=l1-258
switch B{case 0,5:h=Z
goto e
case 1,2,3:goto f
case 4:goto i
default:}
aa=16
switch l1-2306{case 0:goto i
case 1,2:goto f
case 3:ae=32
af=1
ag=U
ah=aa
goto u
case 4:C=48
D=U
E=aa
goto j
default:}
if l1==769{h=Z
goto e
}
if l1!=2817{goto f
}
i:h=24
e:ab=l1&2048
if ab!=0{goto v
}
j=8
w:ac=0
n=base.B2i32(ab==ac)
r=1
if r<<(uint(B)%32)&41!=0{goto x
}
ad=ac
y:if ad!=0{d=h
e=r
f=n
g=j
goto c
}
switch l1-2306{case 0,3:d=h
e=r
f=n
g=j
goto c
case 1,2:C=h
D=n
E=j
goto j
default:}
if l1==769{d=h
e=r
f=n
g=j
goto c
}
if l1==2817{d=h
e=r
f=n
g=j
goto c
}
C=h
D=n
E=j
j:d=C
e=0
f=D
g=E
c:s=1
if l1==258{k=d
i=e
l=s
o=f
p=g
goto b
}
if l1==263{k=d
i=e
l=s
o=f
p=g
goto b
}
if l1==769{k=d
i=e
l=s
o=f
p=g
goto b
}
if l1==2306{k=d
i=e
l=s
o=f
p=g
goto b
}
if l1==2817{k=d
i=e
l=s
o=f
p=g
goto b
}
ae=d
af=e
ag=f
ah=g
u:k=ae
i=af
l=0
o=ag
p=ah
b:if l0==0{goto z
}
b=l0
A: *_i32(a,uint32(b)+108)=0
G= -1
ai=G<<(uint(i)%32)
if ai==G{goto B
}
H=ai
C:aj=(l2+(H^ -1))&H
aE=base.I64_extend_i32_u(aj)
aF=base.I64_extend_i32_u(k)
if o!=0{goto D
}
A=4
E:ak=l1&256
if ak!=0{goto F
}
aG=int64(uint64(aE*aF)>>(uint(A)%64))
G:S=(int64(uint64(aG<<(uint(A)%64))>>3)+15)& -16
I= -1
al=I<<(uint(l)%32)
if al==I{goto H
}
J=al
I:am=(l3+(J^ -1))&J
aH=base.I64_extend_i32_u(am)
if ak!=0{goto J
}
T=aH*S
K:if 4294967295<uint64(T){c=b
goto a
}
u=base.I32_wrap_i64(T)
if l4!=0{goto L
}
ap=0
aq=19
if uint64(2147418112-base.I64_extend_i32_u(aq))<uint64(base.I64_extend_i32_u(u)){L=ap
goto k
}
K=Fn38022(m,u+aq)
a=m.M
if K==0{L=ap
goto k
}
ar=(K+19)& -16
*_i32(a,uint32(ar-4))=K
L=ar
k:as=1
N=L
M: *_i32(a,uint32(b)+112)=as
*_i32(a,uint32(b)+108)=N
*_i32(a,uint32(b)+88)=u
if N==0{c=b
goto a
}
*_i32(a,uint32(b)+36)=p
*_i32(a,uint32(b))=l1
*_i32(a,uint32(b)+92)=k
*_i32(a,uint32(b)+60)=l
*_i32(a,uint32(b)+56)=i
*_i32(a,uint32(b)+32)=am
*_i32(a,uint32(b)+28)=aj
at=base.I32_wrap_i64(S)
*_i32(a,uint32(b)+76)=at
O=int32(uint32(at)>>(uint(i)%32))
*_i32(a,uint32(b)+84)=O
*_i32(a,uint32(b)+80)=O
if l1==263{goto N
}
O: *_i32(a,uint32(b)+12)=2
*_i64(a,uint32(b)+4)=8589934594
aK= *_i32(a,uint32(b)+28)
if uint32(aK)<uint32(l2){goto l
}
P= *_i32(a,uint32(b)+32)
if uint32(P)<uint32(l3){goto l
}
*_i32(a,uint32(b)+44)=l3
*_i32(a,uint32(b)+40)=l2
Q= *_i32(a,uint32(b)+108)
v= *_i32(a,uint32(b))
if v&256==0{goto P
}
w=0
av=int32(uint32(v)>>11)&1
aw= *_i32(a,uint32(b)+76)
*_i32(a,uint32(b)+64)=int32(int64(Q)+int64(w<<(uint(av)%32)))+aw*w
ax= *_i32(a,uint32(b)+60)
t=int32(uint32(w)>>(uint(ax)%32))
aN= *_i32(a,uint32(b)+56)
ay=int32(uint32(w)>>(uint(aN)%32))
x=Q+P*aw
if v==263{goto Q
}
az=int32(uint32(P)>>(uint(ax)%32))
R=ay<<(uint(av)%32)
aA=int32(int64(x)+int64(R))
if v&512==0{goto R
}
aC= *_i32(a,uint32(b)+84)
*_i32(a,uint32(b)+72)=aA+aC*t
aQ= *_i32(a,uint32(b)+80)
y=int32(int64(x+aC*az)+int64(R))+aQ*t
z=68
g: *_i32(a,uint32(z+b))=y
l:return b
o:base.MemoryFill(m,l0,int32(0),int32(128))
goto p
a:if c==0{goto m
}
Fn26106(m,c)
a=m.M
aD= *_i32(a,uint32(c)+108)
if aD==0{goto n
}
aR= *_i32(a,uint32(c)+112)
if aR==0{goto n
}
Fn26114(m,aD)
a=m.M
n:aS= *_i32(a,uint32(c)+116)
if aS==0{goto m
}
Fn38023(m,c)
a=m.M
m:return 0
q:W=base.B2i32(uint32(V)<=5)
goto r
s:Y=base.B2i32(uint32(X)<=4)
goto t
f:h=16
goto e
v:j=16
goto w
x:ad=base.B2i32(uint32(B)<=5)
goto y
z:F=base.I32_wrap_i64(base.I64_extend_i32_u(int32(1))*base.I64_extend_i32_u(int32(128)))
q=Fn38022(m,F)
a=m.M
if q==0{goto h
}
aI=int32(*_u8(a,uint32(q-4)))
if aI&3==0{goto h
}
if F==0{goto h
}
base.MemoryFill(m,q,int32(0),F)
h:if q!=0{*_i32(a,uint32(q)+116)=1
b=q
goto A
}
c=0
goto a
B:H=G
goto C
D:A=3
goto E
F:aG=aE
goto G
H:J=I
goto I
J:T=int64(uint64(S*(aF*aH))>>(uint(A)%64))
goto K
L:an=m.T0[l4].(func(*base.Module,int32,int32)int32)(m,l5,u+15)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto S
}
if an!=0{goto T
}
ao=0
U:as=0
N=ao
goto M
S:return 0
T:ao=(an+15)& -16
goto U
N: *_i32(a,uint32(b)+84)=0
*_i32(a,uint32(b)+80)=O<<1
goto O
P:aL= *_i32(a,uint32(b)+92)
au=0
aM= *_i32(a,uint32(b)+76)
y=Q+int32(uint32(aL*au)>>3)+aM*au
z=64
goto g
Q:aO= *_i32(a,uint32(b)+80)
*_i32(a,uint32(b)+68)=x+ay<<1+aO*t
y=0
z=72
goto g
R:aB= *_i32(a,uint32(b)+80)
*_i32(a,uint32(b)+68)=aA+aB*t
aP= *_i32(a,uint32(b)+84)
y=int32(int64(x+aB*az)+int64(R))+aP*t
z=72
goto g
}
func Fn26869(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var s,aD,b,t,d,u,v,U,V,W,h,w,x,y,z,A int32
var B,X,aE,c,aF,Y,Z,C,aa,aG,aH,ab,aI,ac,aJ,ad int32
var aK,ae,aL,af,aM,f,ag,D,i,E,F,ah,ai,aj,ak,j int32
var g,G,H,I,al,am,an,ao,ap,aq,ar,as,at,au,av,J int32
var k,K,L,N,l,e,O,n,o,aN,aw,ax,ay,aO,p,P int32
var az,q,Q,R,S,aP,aA,aB,aC,T,aQ int32
var r int64
_=aN
s=0
aD=m.G0
b=aD-512
m.G0=b
r=0
*_i64(a,uint32(b)+504)=r
*_i64(a,uint32(b)+496)=r
*_i64(a,uint32(b)+488)=r
*_i64(a,uint32(b)+480)=r
base.MemoryFill(m,b,s,int32(480))
t=l0
d=s
u=268
v=s
for{if d!=8{U=d<<1& -4
V=d<<2
W=b+120+V
h=0
w=U+420
x=312-U
y=360
z=u
A=v
B=t
for{if h!=8{X=b+A
aE=int32(*_u16(a,uint32(B)))
c=int32(uint32(aE)>>(uint(l2)%32))-128
aF= *_i32(a,uint32(X))
*_i32(a,uint32(X))=c+aF
Y=1
Z=int32(uint32(h)>>(uint(Y)%32))
C=2
aa=V+(b+60)+Z<<(uint(C)%32)
aG= *_i32(a,uint32(aa))
*_i32(a,uint32(aa))=aG+c
aH= *_i32(a,uint32(W))
*_i32(a,uint32(W))=aH+c
ab=b+180+(d+3-Z)<<(uint(C)%32)
aI= *_i32(a,uint32(ab))
*_i32(a,uint32(ab))=aI+c
ac=b+z
aJ= *_i32(a,uint32(ac))
*_i32(a,uint32(ac))=aJ+c
ad=b+x
aK= *_i32(a,uint32(ad))
*_i32(a,uint32(ad))=aK+c
ae=b+y
aL= *_i32(a,uint32(ae))
*_i32(a,uint32(ae))=aL+c
af=b+w
aM= *_i32(a,uint32(af))
*_i32(a,uint32(af))=aM+c
f=4
h=h+Y
w=w+f
x=x+f
y=y+f
z=z-f
A=A+f
B=B+C
continue
}
break
break
}
ag=4
t=t+288
d=d+1
u=u+ag
v=v+ag
continue
}
break
break
}
D=0
i=D
E=D
F=D
for{if i!=32{ah=i+b
ai= *_i32(a,uint32(ah+360))
aj= *_i32(a,uint32(ah+120))
i=i+4
E=E+ai*ai
F=F+aj*aj
continue
}
break
break
}
ak=105
*_i32(a,uint32(b)+504)=E*ak
*_i32(a,uint32(b)+488)=F*ak
j=0
g=j
G=j
H=j
I=j
for{if g!=28{al=b+G
am= *_i32(a,uint32(al+296))
an=g+b
ao= *_i32(a,uint32(an+240))
ap= *_i32(a,uint32(g)+uint32(_consts[127]))
aq= *_i32(a,uint32(al+56))
ar= *_i32(a,uint32(an))
as=4
g=g+as
G=G-as
H=(am*am+ao*ao)*ap+H
I=(aq*aq+ar*ar)*ap+I
continue
}
break
break
}
at= *_i32(a,uint32(b)+28)
au=105
*_i32(a,uint32(b)+480)=at*at*au+I
av= *_i32(a,uint32(b)+268)
*_i32(a,uint32(b)+496)=av*av*au+H
J=b+72
k=1
K=b+100
L=b+60
for{if 8<=uint32(k){break
}
ay=b+480+k<<2
aO= *_i32(a,uint32(ay))
p=0
P=aO
for{if p!=20{az= *_i32(a,uint32(p+J))
p=p+4
P=P+az*az
continue
}
break
break
}
q=8
Q=K
R=L
S=P*105
for{if q!=32{aP= *_i32(a,uint32(q)+uint32(_consts[128]))
aA= *_i32(a,uint32(Q))
aB= *_i32(a,uint32(R))
aC=4
q=q+8
Q=Q-aC
R=R+aC
S=aP*(aA*aA+aB*aB)+S
continue
}
break
break
}
*_i32(a,uint32(ay))=S
T=120
J=J+T
k=k+2
K=K+T
L=L+T
continue
break
}
N=0
l=N
e=N
O=b+480
n=N
for{if l==8{break
}
o= *_i32(a,uint32(O))
aN=base.B2i32(e<o)
if e<o{aw=l
}else{aw=n
}
if e<o{ax=o
}else{ax=e
}
l=l+1
e=ax
O=O+4
n=aw
continue
break
}
aQ= *_i32(a,uint32(b+480+(n^4)<<2))
*_i32(a,uint32(l1))=(e-aQ)>>10
m.G0=b+512
return n
}
func Fn27103(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var B,aL,n,C,S,T,U,V,W,X,D,Y,Z,b,x,aa int32
var ab,aM,ac,aN,ad,y,ae,af,aO,aP,aQ,aR,ag,E,ah,F int32
var aS,aT,aU,ai,aj,ak,al,o,p,q,am,g,c,h,i,j int32
var aV,an,ao,aW,ap,k,aX,aq,ar,l,aY,G,H,aZ,as,at int32
var a0,au,r,s,t,u,av,a1,aw,a2,a3,a4,ax,d,a5,ay int32
var a6,a7,a8,az,v,f,a9,e,I,ba,bb,bc,bd,be,aA,aB int32
var bf,w,bg,bh,bi,bj,J,aC,aD,z,A,K,L,N,O,aE int32
var aF,aG,bk,bl,bm,bn,bo,bp,bq,br,bs,aH,aI,P,aJ,aK int32
var bt,Q,bu,R int32
var bv,bw,bx,by,bz,bA,bB,bC,bD,bE,bF,bG,bH int64
_=aY
B=0
aL=m.G0
n=aL-16
m.G0=n
C=l1+11232
S=l0+220
T=B
U= -1
V=B
W=B
h:if U!=1{goto i
}
Z=T
b=V
x=W
j:if Z!=0{goto k
}
*_i32(a,uint32(b)+uint32(_consts[129]))=17317
*_i32(a,uint32(b)+uint32(_consts[130]))=17318
ac=17319
*_i32(a,uint32(b)+uint32(_consts[131]))=ac
*_i32(a,uint32(b)+uint32(_consts[132]))=ac
*_i32(a,uint32(l0)+216)=1
*_i32(a,uint32(b)+uint32(_consts[133]))=17320
*_i32(a,uint32(b)+uint32(_consts[134]))=17321
aN= *_i32(a,uint32(x))
if aN!=0{goto l
}
*_i32(a,uint32(b)+uint32(_consts[129]))=17317
*_i32(a,uint32(b)+uint32(_consts[130]))=17318
y=17319
*_i32(a,uint32(b)+uint32(_consts[131]))=y
*_i32(a,uint32(b)+uint32(_consts[133]))=y
*_i32(a,uint32(b)+uint32(_consts[132]))=y
*_i32(a,uint32(b)+uint32(_consts[134]))=y
*_i32(a,uint32(b)+uint32(_consts[129]))=17322
*_i32(a,uint32(b)+uint32(_consts[130]))=17323
*_i32(a,uint32(b)+uint32(_consts[131]))=17324
*_i32(a,uint32(b)+uint32(_consts[132]))=17325
ae=b+4024
b:af= *_i32(a,uint32(l1)+uint32(_consts[135]))
aO= *_i32(a,uint32(l1)+uint32(_consts[136]))
if af==aO{goto e
}
aP= *_i32(a,uint32(l1)+uint32(_consts[137]))
if aP==1{goto e
}
aQ= *_i32(a,uint32(l1)+uint32(_consts[138]))
aR= *_i32(a,uint32(l1)+uint32(_consts[139]))
ag= *_i32(a,uint32(l1)+uint32(_consts[140]))
E= *_i32(a,uint32(l1)+uint32(_consts[141]))
ah= *_i32(a,uint32(l1)+uint32(_consts[142]))
F= *_i32(a,uint32(l1)+uint32(_consts[143]))
aS= *_i32(a,uint32(l1)+uint32(_consts[144]))
aT=int32(*_u8(a,uint32(aS)+28))
aU= *_i32(a,uint32(l1)+uint32(_consts[145]))
if aU==af{goto b
}
if ah<F{goto m
}
ai=ah
n:if ag<E{goto o
}
aj=ag
p:ak= -1
al=2147483647
o=F
p=ak
q=ak
am=0
q:if o==ai{goto r
}
g=E
c=al
h=p
i=q
j=am
s:if g!=aj{goto t
}
al=c
o=o+1
p=h
q=i
am=j
goto q
u:m.G0=n+16
return R
i:X=0
D= *_i32(a,uint32(l0))
*_i32(a,uint32(D)+uint32(_consts[146]))=X
Y=n+12
if Y!=0{*_i32(a,uint32(S)+4)=1
*_i32(a,uint32(S))=Y
Z=X
b=D
x=D+11152
goto j
}
base.Wasm_trap_unreachable()
for{}
c:goto u
v:bs=int32(m.ExcTag)
bH=int64(m.ExcVals[0])
m.ExcPending=0
if bs==0{goto w
}
m.ExcPending=1
x:return 0
k:aa=0
*_i32(a,uint32(l0)+216)=aa
ab=1
*_i32(a,uint32(l1)+uint32(_consts[137]))=ab
aM= *_i32(a,uint32(l0))
*_i32(a,uint32(aM)+uint32(_consts[146]))=ab
R=aa
goto c
l: *_i32(a,uint32(l1)+uint32(_consts[137]))=1
ad=0
*_i32(a,uint32(l0)+216)=ad
R=ad
goto c
r:if p== -1{goto b
}
if q== -1{goto b
}
aw=int32(*_u8(a,uint32(aT)+uint32(_consts[147])))
a2= *_i32(a,uint32(l1)+uint32(_consts[135]))
*_i32(a,uint32(l1)+uint32(_consts[135]))=aw+a2
a3= *_i32(a,uint32(l1)+uint32(_consts[148]))
a4= *_i32(a,uint32(l1)+uint32(_consts[149]))
ax=21344
d=a3+a4*p*ax+q*ax
a5= *_i32(a,uint32(d)+uint32(_consts[150]))
*_i32(a,uint32(d)+uint32(_consts[150]))=a5+1
ay= *_i32(a,uint32(d)+uint32(_consts[151]))
*_i32(a,uint32(d)+uint32(_consts[151]))=aw+ay
a6= *_i32(a,uint32(d))
Fn26144(m,ae,C,p)
a=m.M
Fn26145(m,ae,C,q)
a=m.M
a7= *_i32(a,uint32(l1)+uint32(_consts[144]))
a8=int32(*_u8(a,uint32(a7)+77))
if a8!=0{goto y
}
az=4008
z:v=0
A:if base.B2i32(v==az)==0{goto B
}
ba= *_i32(a,uint32(l1)+uint32(_consts[152]))
*_i32(a,uint32(b)+8)=ba
bb= *_i32(a,uint32(l1)+uint32(_consts[153]))
*_i32(a,uint32(b)+uint32(_consts[154]))=bb
bc= *_i32(a,uint32(l1)+uint32(_consts[144]))
Fn26230(m,b+6876,bc)
a=m.M
*_i32(a,uint32(b)+uint32(_consts[154]))=l0+8
bd= *_i32(a,uint32(l1)+uint32(_consts[144]))
be=int32(*_u8(a,uint32(bd)+77))
aA=a6+ay
if be!=0{goto C
}
aB=3
D:bf= *_i32(a,uint32(d)+8)
w=bf
E:bg= *_i32(a,uint32(d)+12)
if w<bg{goto F
}
br= *_i32(a,uint32(d)+uint32(_consts[150]))
*_i32(a,uint32(d)+uint32(_consts[150]))=br-1
goto b
e:av=0
*_i32(a,uint32(l0)+216)=av
a1= *_i32(a,uint32(x))
R=base.B2i32(a1==av)
goto c
m:ai=F
goto n
o:aj=E
goto p
a:g=g+1
c=r
h=s
i=t
j=u
goto s
d:r=H
s=h
t=i
u=G
goto a
t:aV= *_i32(a,uint32(l1)+uint32(_consts[149]))
an=aV*o
ao=an+g
if ao<aR{r=c
s=h
t=i
u=j
goto a
}
if aQ<ao{r=c
s=h
t=i
u=j
goto a
}
aW= *_i32(a,uint32(l1)+uint32(_consts[148]))
ap=21344
k=aW+an*ap+g*ap
aX= *_i32(a,uint32(k)+uint32(_consts[155]))
aq= *_i32(a,uint32(k)+uint32(_consts[151]))
ar= *_i32(a,uint32(k)+uint32(_consts[156]))
if(aX-aq)*ar<=0{r=c
s=h
t=i
u=j
goto a
}
l= *_i32(a,uint32(k)+uint32(_consts[150]))
aY=base.B2i32(l<c)
if l<c{goto G
}
G=j
H:if l<c{goto I
}
H=c
J:if c<l{goto d
}
aZ= *_i32(a,uint32(k)+uint32(_consts[157]))
as=(aZ-aq)*ar
if as<=G{goto d
}
at=1
a0=Fn26150(m,C,k)
a=m.M
if a0==at{goto K
}
au=2
L:if au<=l{goto d
}
r=H
s=o
t=g
u=as
goto a
G:G=0
goto H
I:H=l
goto J
K:au=at
goto L
y:az=1336
goto z
B:f=b+v
a9=int32(*_u8(a,uint32(f+16)))
if a9==0{goto M
}
e=f+96
if v==1336{goto N
}
bD= *_i64(a,uint32(l1)+uint32(_consts[158]))
*_i64(a,uint32(e)+24)=bD
bE= *_i64(a,uint32(l1)+uint32(_consts[159]))
*_i64(a,uint32(e)+16)=bE
bF= *_i64(a,uint32(l1)+uint32(_consts[160]))
*_i64(a,uint32(e)+8)=bF
bG= *_i64(a,uint32(l1)+uint32(_consts[161]))
*_i64(a,uint32(e))=bG
I=l1+20400
f:base.MemoryCopy(m,f+136,I,int32(608))
v=v+1336
goto A
M:bv= *_i64(a,uint32(l1)+uint32(_consts[162]))
*_i64(a,uint32(f+120))=bv
bw= *_i64(a,uint32(l1)+uint32(_consts[163]))
*_i64(a,uint32(f+112))=bw
bx= *_i64(a,uint32(l1)+uint32(_consts[164]))
*_i64(a,uint32(f+104))=bx
by= *_i64(a,uint32(l1)+uint32(_consts[165]))
*_i64(a,uint32(f+96))=by
I=l1+19184
goto f
N:bz= *_i64(a,uint32(l1)+uint32(_consts[166]))
*_i64(a,uint32(e)+24)=bz
bA= *_i64(a,uint32(l1)+uint32(_consts[167]))
*_i64(a,uint32(e)+16)=bA
bB= *_i64(a,uint32(l1)+uint32(_consts[168]))
*_i64(a,uint32(e)+8)=bB
bC= *_i64(a,uint32(l1)+uint32(_consts[169]))
*_i64(a,uint32(e))=bC
I=l1+19792
goto f
C:aB=1
goto D
F:bh= *_i32(a,uint32(l1)+uint32(_consts[170]))
bi= *_i32(a,uint32(l1)+uint32(_consts[171]))
bj= *_i32(a,uint32(l1)+uint32(_consts[144]))
J= *_i32(a,uint32(bj)+36)
aC=1
aD=241664
z=bh+(bi>>(uint(J)%32)+aC)*(aA>>(uint(J)%32))*aD+w>>(uint(J)%32)*aD
A=0
K=11164
L=z
N=z+196608
O=11184
O:if A==aB<<(uint(aC)%32){goto P
}
*_i32(a,uint32(b+O))=N
*_i32(a,uint32(b+K))=L
aE=A+b
aF=0
*_u16(a,uint32(aE)+uint32(_consts[172]))=uint16(aF)
*_u16(a,uint32(aE)+uint32(_consts[173]))=uint16(aF)
aG=4
A=A+2
K=K+aG
L=L+65536
N=N+4096
O=O+aG
goto O
Q:bk= *_i32(a,uint32(l1)+uint32(_consts[137]))
if bk==0{goto R
}
S:bp= *_i32(a,uint32(l1)+uint32(_consts[144]))
bq= *_i32(a,uint32(bp)+32)
w=bq+w
goto E
P: *_i32(a,uint32(b)+uint32(_consts[174]))=0
*_i32(a,uint32(b)+1464)=z+225280
*_i32(a,uint32(b)+128)=z+208896
goto Q
R:bl= *_i32(a,uint32(b)+uint32(_consts[175]))
bm= *_i32(a,uint32(l1)+uint32(_consts[144]))
bn=int32(*_u8(a,uint32(bm)+28))
Fn27107(m,l1,b,aA,w,bl,bn,2)
a=m.M
bo=m.ExcPending
if bo!=0{goto v
}
goto S
w:aH=int32(bH)
m.G0=n
aI= *_i32(a,uint32(aH+4))
P= *_i32(a,uint32(aH))
aJ=n+12
aK= *_i32(a,uint32(P)+4)
if aK==0{goto g
}
if aJ==0{goto g
}
bt= *_i32(a,uint32(P))
if bt==aJ{goto T
}
Q=0
U:if Q==0{goto V
}
T=aI
U=Q
V=b
W=x
goto h
g:base.Wasm_trap_unreachable()
for{}
T:Q=aK
goto U
V:Fn14365(m,P,aI)
a=m.M
bu=m.ExcPending
if bu!=0{goto x
}
base.Wasm_trap_unreachable()
for{}
}
func Fn29178(m*base.Module,l0 int32,l1 int32,l2 float64,l3 int32,l4 int64,l5 int32){a:=m.M
var j,aF,aG,k,u,S,aH,T,h,G,H,U,V,W,X,Y float64
var Z,aa,ab,ac,l,f,g,I,v,ad,ae,af,n,ag,ah,J float64
var ai,K,o,aj,w,x,y,L,z,ak,al,am,p,an,ao,N float64
var ap,O,q,aq,A,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,ar,aR float64
var aS,aT,aU,aV,aW,aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7 float64
var a8,a9,ba,bb,bc,bd,be,bf,bg,bh,bi,bj,bk,bl,bm,bn float64
var bo,bp,bq,br,bs,bt,bu,bv,bw,bx,by,bz,bA,bB,bC,bD float64
var bE,bF,bG,as,bH,bI,bJ,bK,bL,bM,bN,bO,bP,bQ,bR,bS float64
var bT,bU,bV,bW,bX,bY,bZ,b0,b1,b2,b3,b4,b5,b6,b7,b8 float64
var b9,ca,cb,cc,cd,ce,cf,cg,ch,ci,cj,ck,cl,cm,cn float64
var co,c,b,cp,e,cq,cr,at,au,cs,ct,cu,cv,cw,P,cx int32
var cy,cz,cA,cB,cC,cD,cE,B,C,av,cF,aw,cG,r,ax,ay int32
var cH,cI,cJ,az,cK,aA,cL,cM,cN,d,i,cO,D,cP,cQ,cR int32
var cS,cT,cU,cV,aB,E,cW,cX,Q,aC int32
var cY,F,cZ,c0,c1,c2,R,c3,c4,s,aD,t,aE int64
j=float64(0)
co=m.G0
c=co-240
m.G0=c
b= *_i32(a,uint32(l0))
cp= *_i32(a,uint32(b)+uint32(_consts[176]))
e= *_i32(a,uint32(cp)+4)
*_f64(a,uint32(c))=base.F64_convert_i32_s(l3)
*_i64(a,uint32(c)+184)=4607182418800017408
aF= *_f64(a,uint32(l1)+112)
aG= *_f64(a,uint32(l1)+120)
*_f64(a,uint32(c)+8)=base.F64_mul(aF,aG)
cq= *_i32(a,uint32(l1)+44)
cr=int32(*_u8(a,uint32(l0)+uint32(_consts[177])))
if cr!=0{goto l
}
at=244220
m:au= *_i32(a,uint32(l0+at))
cs=int32(*_u8(a,uint32(l5)+uint32(_consts[178])))
ct=int32(*_u8(a,uint32(l5)+uint32(_consts[179])))
k=base.F64_convert_i32_s(au<<(uint(4-(cs+ct))%32))
*_f64(a,uint32(c)+56)=base.F64_div(base.F64_convert_i32_s(cq),k)
cu= *_i32(a,uint32(l1)+48)
*_f64(a,uint32(c)+72)=base.F64_div(base.F64_convert_i32_s(cu),k)
u=base.F64_mul(base.F64_sqrt(k),float64(200))
cY= *_i64(a,uint32(l1)+16)
F=8
S=base.F64_add(u,base.F64_convert_i64_s(cY>>(uint(F)%64)))
*_f64(a,uint32(c)+32)=S
cZ= *_i64(a,uint32(l1)+8)
c0= *_i64(a,uint32(l1)+24)
c1= *_i64(a,uint32(l1)+32)
c2= *_i64(a,uint32(l1))
aH= *_f64(a,uint32(l1)+56)
*_f64(a,uint32(c)+80)=base.F64_div(aH,k)
*_f64(a,uint32(c)+192)=l2
R=0
*_i64(a,uint32(c)+104)=R
*_i64(a,uint32(c)+200)=R
*_i64(a,uint32(c)+208)=R
*_i64(a,uint32(c)+216)=4607182418800017408
cv= *_i32(a,uint32(l1)+68)
*_f64(a,uint32(c)+96)=base.F64_convert_i32_s(cv)
cw= *_i32(a,uint32(l1)+64)
*_f64(a,uint32(c)+88)=base.F64_div(base.F64_convert_i32_s(cw),k)
P= *_i32(a,uint32(l1)+40)
if P<=0{goto n
}
h=base.F64_convert_i32_u(P)
cx= *_i32(a,uint32(l1)+76)
cy= *_i32(a,uint32(l1)+92)
cz= *_i32(a,uint32(l1)+84)
G=base.F64_convert_i32_s(cz)
cA= *_i32(a,uint32(l1)+88)
cB= *_i32(a,uint32(l1)+80)
H=base.F64_convert_i32_s(cB)
c3= *_i64(a,uint32(l1)+104)
c4= *_i64(a,uint32(l1)+96)
cC= *_i32(a,uint32(l1)+72)
U=base.F64_div(base.F64_convert_i32_s(cx),base.F64_convert_i32_u(P<<1))
V=base.F64_div(base.F64_sub(base.F64_convert_i64_s(c4),base.F64_div(base.F64_mul(H,H),h)),h)
W=base.F64_div(h,k)
X=base.F64_div(base.F64_convert_i32_s(cy),h)
Y=base.F64_div(G,h)
Z=base.F64_div(base.F64_convert_i32_s(cA),h)
aa=base.F64_div(H,h)
ab=base.F64_div(base.F64_sub(base.F64_convert_i64_s(c3),base.F64_div(base.F64_mul(G,G),h)),h)
ac=base.F64_convert_i32_s(cC)
o: *_f64(a,uint32(c)+64)=W
*_f64(a,uint32(c)+160)=U
*_f64(a,uint32(c)+176)=base.F64_convert_i64_s(l4)
l=base.F64_convert_i32_s(au)
*_f64(a,uint32(c)+48)=base.F64_div(base.F64_add(u,base.F64_convert_i64_s(c1>>(uint(F)%64))),l)
*_f64(a,uint32(c)+40)=base.F64_div(base.F64_add(u,base.F64_convert_i64_s(c0>>(uint(F)%64))),l)
f=base.F64_div(S,l)
*_f64(a,uint32(c)+32)=f
*_f64(a,uint32(c)+24)=base.F64_div(base.F64_convert_i64_s(cZ),l)
g=base.F64_div(base.F64_add(u,base.F64_convert_i64_s(c2>>(uint(F)%64))),l)
*_f64(a,uint32(c)+16)=g
cD= *_i32(a,uint32(l0)+uint32(_consts[180]))
cE= *_i32(a,uint32(l0)+uint32(_consts[181]))
I=float64(0)
s=base.I64_reinterpret_f64(f)
if s<=4601133429810003967{goto p
}
if uint64(s)<=9218868437227405311{goto d
}
w=f
b: *_f64(a,uint32(c)+232)=w
*_f64(a,uint32(c)+168)=base.F64_div(ac,l)
x=base.F64_convert_i32_s(cE)
*_f64(a,uint32(c)+152)=base.F64_div(ab,base.F64_mul(x,x))
y=base.F64_convert_i32_s(cD)
*_f64(a,uint32(c)+144)=base.F64_div(V,base.F64_mul(y,y))
*_f64(a,uint32(c)+136)=base.F64_div(X,x)
*_f64(a,uint32(c)+128)=base.F64_div(Y,x)
*_f64(a,uint32(c)+120)=base.F64_div(Z,y)
*_f64(a,uint32(c)+112)=base.F64_div(aa,y)
L=float64(0)
t=base.I64_reinterpret_f64(g)
if t<=4601133429810003967{goto q
}
if uint64(t)<=9218868437227405311{goto e
}
A=g
c: *_f64(a,uint32(c)+224)=A
base.MemoryCopy(m,e,c,int32(240))
av= *_i32(a,uint32(l0))
cF= *_i32(a,uint32(av)+uint32(_consts[182]))
if cF==0{goto r
}
ax= *_i32(a,uint32(b)+uint32(_consts[183]))
ay= *_i32(a,uint32(b)+uint32(_consts[184]))
if ax<ay{goto s
}
f:cM= *_i32(a,uint32(l0))
cN= *_i32(a,uint32(cM)+uint32(_consts[176]))
d= *_i32(a,uint32(cN)+12)
if d!=0{goto t
}
u:i= *_i32(a,uint32(b)+uint32(_consts[176]))
cO= *_i32(a,uint32(i)+4)
D=cO+240
*_i32(a,uint32(i)+4)=D
cP= *_i32(a,uint32(l0)+uint32(_consts[185]))
if cP!=0{goto a
}
cQ= *_i32(a,uint32(l0)+uint32(_consts[186]))
if cQ!=1{goto g
}
cR= *_i32(a,uint32(i)+8)
if uint32(D)<uint32(cR){goto g
}
cS= *_i32(a,uint32(i))
*_i32(a,uint32(i)+4)=cS
a:m.G0=c+240
return
l:at=442860
goto m
n:T=float64(0)
U=T
V=j
W=j
X=j
Y=j
Z=j
aa=j
ab=j
ac=T
goto o
h:w=aj
goto b
i:J=base.F64_div(n,base.F64_add(n,float64(2)))
ai=base.F64_mul(n,base.F64_mul(n,float64(0.5)))
K=base.F64_mul(J,J)
o=base.F64_mul(K,K)
aj=base.F64_add(base.F64_mul(ag,float64(0.6931471803691238)),base.F64_add(n,base.F64_sub(base.F64_add(base.F64_mul(J,base.F64_add(ai,base.F64_add(base.F64_mul(o,base.F64_add(base.F64_mul(o,base.F64_add(base.F64_mul(o,float64(0.15313837699209373)),float64(0.22222198432149784))),float64(0.3999999999940942))),base.F64_mul(K,base.F64_add(base.F64_mul(o,base.F64_add(base.F64_mul(o,base.F64_add(base.F64_mul(o,float64(0.14798198605116586)),float64(0.1818357216161805))),float64(0.2857142874366239))),float64(0.6666666666666735)))))),ah),ai)))
goto h
d:v=base.F64_add(f,float64(1))
aD=base.I64_reinterpret_f64(v)
B=base.I32_wrap_i64(int64(uint64(aD)>>32))+614242
if uint32(B)<=1129316351{goto v
}
ae=I
w:af=base.F64_convert_i32_s(int32(uint32(B)>>20)-1023)
n=base.F64_add(base.F64_reinterpret_i64(aD&4294967295|base.I64_extend_i32_u(B&1048575+1072079006)<<32),float64(-1))
ag=af
ah=base.F64_add(base.F64_mul(af,float64(1.9082149292705877e-10)),ae)
goto i
p:if 13830554455654793216<=uint64(s){goto x
}
if uint32(base.I32_wrap_i64(int64(uint64(s)>>31)))<2034237440{goto y
}
if 13822319959671308288<=uint64(s){goto d
}
n=f
ag=I
ah=I
goto i
x:if base.F64_eq(f,float64(-1))!=0{aj=math.Float64frombits(uint64(0xfff0000000000000))
goto h
}
w=base.F64_div(base.F64_sub(f,f),float64(0))
goto b
y:w=f
goto b
v:if 1074790399<uint32(B){goto z
}
ad=base.F64_sub(f,base.F64_add(v,float64(-1)))
A:ae=base.F64_div(ad,v)
goto w
z:ad=base.F64_add(base.F64_sub(f,v),float64(1))
goto A
j:A=aq
goto c
k:N=base.F64_div(p,base.F64_add(p,float64(2)))
ap=base.F64_mul(p,base.F64_mul(p,float64(0.5)))
O=base.F64_mul(N,N)
q=base.F64_mul(O,O)
aq=base.F64_add(base.F64_mul(an,float64(0.6931471803691238)),base.F64_add(p,base.F64_sub(base.F64_add(base.F64_mul(N,base.F64_add(ap,base.F64_add(base.F64_mul(q,base.F64_add(base.F64_mul(q,base.F64_add(base.F64_mul(q,float64(0.15313837699209373)),float64(0.22222198432149784))),float64(0.3999999999940942))),base.F64_mul(O,base.F64_add(base.F64_mul(q,base.F64_add(base.F64_mul(q,base.F64_add(base.F64_mul(q,float64(0.14798198605116586)),float64(0.1818357216161805))),float64(0.2857142874366239))),float64(0.6666666666666735)))))),ao),ap)))
goto j
e:z=base.F64_add(g,float64(1))
aE=base.I64_reinterpret_f64(z)
C=base.I32_wrap_i64(int64(uint64(aE)>>32))+614242
if uint32(C)<=1129316351{goto B
}
al=L
C:am=base.F64_convert_i32_s(int32(uint32(C)>>20)-1023)
p=base.F64_add(base.F64_reinterpret_i64(aE&4294967295|base.I64_extend_i32_u(C&1048575+1072079006)<<32),float64(-1))
an=am
ao=base.F64_add(base.F64_mul(am,float64(1.9082149292705877e-10)),al)
goto k
q:if 13830554455654793216<=uint64(t){goto D
}
if uint32(base.I32_wrap_i64(int64(uint64(t)>>31)))<2034237440{goto E
}
if 13822319959671308288<=uint64(t){goto e
}
p=g
an=L
ao=L
goto k
D:if base.F64_eq(g,float64(-1))!=0{aq=math.Float64frombits(uint64(0xfff0000000000000))
goto j
}
A=base.F64_div(base.F64_sub(g,g),float64(0))
goto c
E:A=g
goto c
B:if 1074790399<uint32(C){goto F
}
ak=base.F64_sub(g,base.F64_add(z,float64(-1)))
G:al=base.F64_div(ak,z)
goto C
F:ak=base.F64_add(base.F64_sub(g,z),float64(1))
goto G
r:aw= *_i32(a,uint32(av)+244)
cG=m.G0
r=cG-176
m.G0=r
*_i32(a,uint32(r)+20)=240
*_i32(a,uint32(r)+16)=e
*_i32(a,uint32(r)+8)=1
if aw!=0{goto H
}
I:m.G0=r+176
goto f
H:Fn26103(m,aw,r+8)
a=m.M
goto I
s:cH= *_i32(a,uint32(b)+uint32(_consts[187]))
cI= *_i32(a,uint32(b)+uint32(_consts[188]))
cJ=base.I32_rem_s(cI+ax,ay)
az=240
base.MemoryCopy(m,cH+cJ*az,e,az)
cK= *_i32(a,uint32(b)+uint32(_consts[183]))
aA=1
*_i32(a,uint32(b)+uint32(_consts[183]))=cK+aA
cL= *_i32(a,uint32(b)+uint32(_consts[189]))
*_i32(a,uint32(b)+uint32(_consts[189]))=cL+aA
aI= *_f64(a,uint32(e)+16)
aJ= *_f64(a,uint32(b)+uint32(_consts[190]))
*_f64(a,uint32(b)+uint32(_consts[190]))=base.F64_add(aI,aJ)
aK= *_f64(a,uint32(e))
aL= *_f64(a,uint32(b)+uint32(_consts[191]))
*_f64(a,uint32(b)+uint32(_consts[191]))=base.F64_add(aK,aL)
aM= *_f64(a,uint32(e)+8)
aN= *_f64(a,uint32(b)+uint32(_consts[192]))
*_f64(a,uint32(b)+uint32(_consts[192]))=base.F64_add(aM,aN)
aO= *_f64(a,uint32(e)+16)
aP=Fn37882(m,aO)
a=m.M
aQ= *_f64(a,uint32(b)+uint32(_consts[193]))
*_f64(a,uint32(b)+uint32(_consts[193]))=base.F64_add(aP,aQ)
ar= *_f64(a,uint32(e)+32)
aR=Fn37882(m,ar)
a=m.M
aS= *_f64(a,uint32(b)+uint32(_consts[194]))
*_f64(a,uint32(b)+uint32(_consts[194]))=base.F64_add(aR,aS)
aT= *_f64(a,uint32(e)+24)
aU= *_f64(a,uint32(b)+uint32(_consts[195]))
*_f64(a,uint32(b)+uint32(_consts[195]))=base.F64_add(aT,aU)
aV= *_f64(a,uint32(b)+uint32(_consts[196]))
*_f64(a,uint32(b)+uint32(_consts[196]))=base.F64_add(ar,aV)
aW= *_f64(a,uint32(e)+40)
aX= *_f64(a,uint32(b)+uint32(_consts[197]))
*_f64(a,uint32(b)+uint32(_consts[197]))=base.F64_add(aW,aX)
aY= *_f64(a,uint32(e)+48)
aZ= *_f64(a,uint32(b)+uint32(_consts[198]))
*_f64(a,uint32(b)+uint32(_consts[198]))=base.F64_add(aY,aZ)
a0= *_f64(a,uint32(e)+56)
a1= *_f64(a,uint32(b)+uint32(_consts[199]))
*_f64(a,uint32(b)+uint32(_consts[199]))=base.F64_add(a0,a1)
a2= *_f64(a,uint32(e)+64)
a3= *_f64(a,uint32(b)+uint32(_consts[200]))
*_f64(a,uint32(b)+uint32(_consts[200]))=base.F64_add(a2,a3)
a4= *_f64(a,uint32(e)+72)
a5= *_f64(a,uint32(b)+uint32(_consts[201]))
*_f64(a,uint32(b)+uint32(_consts[201]))=base.F64_add(a4,a5)
a6= *_f64(a,uint32(e)+80)
a7= *_f64(a,uint32(b)+uint32(_consts[202]))
*_f64(a,uint32(b)+uint32(_consts[202]))=base.F64_add(a6,a7)
a8= *_f64(a,uint32(e)+88)
a9= *_f64(a,uint32(b)+uint32(_consts[203]))
*_f64(a,uint32(b)+uint32(_consts[203]))=base.F64_add(a8,a9)
ba= *_f64(a,uint32(e)+96)
bb= *_f64(a,uint32(b)+uint32(_consts[204]))
*_f64(a,uint32(b)+uint32(_consts[204]))=base.F64_add(ba,bb)
bc= *_f64(a,uint32(e)+104)
bd= *_f64(a,uint32(b)+uint32(_consts[205]))
*_f64(a,uint32(b)+uint32(_consts[205]))=base.F64_add(bc,bd)
be= *_f64(a,uint32(e)+112)
bf= *_f64(a,uint32(b)+uint32(_consts[206]))
*_f64(a,uint32(b)+uint32(_consts[206]))=base.F64_add(be,bf)
bg= *_f64(a,uint32(e)+120)
bh= *_f64(a,uint32(b)+uint32(_consts[207]))
*_f64(a,uint32(b)+uint32(_consts[207]))=base.F64_add(bg,bh)
bi= *_f64(a,uint32(e)+128)
bj= *_f64(a,uint32(b)+uint32(_consts[208]))
*_f64(a,uint32(b)+uint32(_consts[208]))=base.F64_add(bi,bj)
bk= *_f64(a,uint32(e)+136)
bl= *_f64(a,uint32(b)+uint32(_consts[209]))
*_f64(a,uint32(b)+uint32(_consts[209]))=base.F64_add(bk,bl)
bm= *_f64(a,uint32(e)+144)
bn= *_f64(a,uint32(b)+uint32(_consts[210]))
*_f64(a,uint32(b)+uint32(_consts[210]))=base.F64_add(bm,bn)
bo= *_f64(a,uint32(e)+152)
bp= *_f64(a,uint32(b)+uint32(_consts[211]))
*_f64(a,uint32(b)+uint32(_consts[211]))=base.F64_add(bo,bp)
bq= *_f64(a,uint32(e)+160)
br= *_f64(a,uint32(b)+uint32(_consts[212]))
*_f64(a,uint32(b)+uint32(_consts[212]))=base.F64_add(bq,br)
bs= *_f64(a,uint32(e)+168)
bt= *_f64(a,uint32(b)+uint32(_consts[213]))
*_f64(a,uint32(b)+uint32(_consts[213]))=base.F64_add(bs,bt)
bu= *_f64(a,uint32(e)+184)
bv= *_f64(a,uint32(b)+uint32(_consts[214]))
*_f64(a,uint32(b)+uint32(_consts[214]))=base.F64_add(bu,bv)
bw= *_f64(a,uint32(e)+176)
bx= *_f64(a,uint32(b)+uint32(_consts[215]))
*_f64(a,uint32(b)+uint32(_consts[215]))=base.F64_add(bw,bx)
goto f
t:by= *_f64(a,uint32(c)+16)
bz= *_f64(a,uint32(d)+16)
*_f64(a,uint32(d)+16)=base.F64_add(by,bz)
bA= *_f64(a,uint32(c))
bB= *_f64(a,uint32(d))
*_f64(a,uint32(d))=base.F64_add(bA,bB)
bC= *_f64(a,uint32(c)+8)
bD= *_f64(a,uint32(d)+8)
*_f64(a,uint32(d)+8)=base.F64_add(bC,bD)
bE= *_f64(a,uint32(c)+16)
bF=Fn37882(m,bE)
a=m.M
bG= *_f64(a,uint32(d)+224)
*_f64(a,uint32(d)+224)=base.F64_add(bF,bG)
as= *_f64(a,uint32(c)+32)
bH=Fn37882(m,as)
a=m.M
bI= *_f64(a,uint32(d)+232)
*_f64(a,uint32(d)+232)=base.F64_add(bH,bI)
bJ= *_f64(a,uint32(c)+24)
bK= *_f64(a,uint32(d)+24)
*_f64(a,uint32(d)+24)=base.F64_add(bJ,bK)
bL= *_f64(a,uint32(d)+32)
*_f64(a,uint32(d)+32)=base.F64_add(as,bL)
bM= *_f64(a,uint32(c)+40)
bN= *_f64(a,uint32(d)+40)
*_f64(a,uint32(d)+40)=base.F64_add(bM,bN)
bO= *_f64(a,uint32(c)+48)
bP= *_f64(a,uint32(d)+48)
*_f64(a,uint32(d)+48)=base.F64_add(bO,bP)
bQ= *_f64(a,uint32(c)+56)
bR= *_f64(a,uint32(d)+56)
*_f64(a,uint32(d)+56)=base.F64_add(bQ,bR)
bS= *_f64(a,uint32(c)+64)
bT= *_f64(a,uint32(d)+64)
*_f64(a,uint32(d)+64)=base.F64_add(bS,bT)
bU= *_f64(a,uint32(c)+72)
bV= *_f64(a,uint32(d)+72)
*_f64(a,uint32(d)+72)=base.F64_add(bU,bV)
bW= *_f64(a,uint32(c)+80)
bX= *_f64(a,uint32(d)+80)
*_f64(a,uint32(d)+80)=base.F64_add(bW,bX)
bY= *_f64(a,uint32(c)+88)
bZ= *_f64(a,uint32(d)+88)
*_f64(a,uint32(d)+88)=base.F64_add(bY,bZ)
b0= *_f64(a,uint32(c)+96)
b1= *_f64(a,uint32(d)+96)
*_f64(a,uint32(d)+96)=base.F64_add(b0,b1)
b2= *_f64(a,uint32(c)+104)
b3= *_f64(a,uint32(d)+104)
*_f64(a,uint32(d)+104)=base.F64_add(b2,b3)
b4= *_f64(a,uint32(c)+112)
b5= *_f64(a,uint32(d)+112)
*_f64(a,uint32(d)+112)=base.F64_add(b4,b5)
b6= *_f64(a,uint32(c)+120)
b7= *_f64(a,uint32(d)+120)
*_f64(a,uint32(d)+120)=base.F64_add(b6,b7)
b8= *_f64(a,uint32(c)+128)
b9= *_f64(a,uint32(d)+128)
*_f64(a,uint32(d)+128)=base.F64_add(b8,b9)
ca= *_f64(a,uint32(c)+136)
cb= *_f64(a,uint32(d)+136)
*_f64(a,uint32(d)+136)=base.F64_add(ca,cb)
cc= *_f64(a,uint32(c)+144)
cd= *_f64(a,uint32(d)+144)
*_f64(a,uint32(d)+144)=base.F64_add(cc,cd)
ce= *_f64(a,uint32(c)+152)
cf= *_f64(a,uint32(d)+152)
*_f64(a,uint32(d)+152)=base.F64_add(ce,cf)
cg= *_f64(a,uint32(c)+160)
ch= *_f64(a,uint32(d)+160)
*_f64(a,uint32(d)+160)=base.F64_add(cg,ch)
ci= *_f64(a,uint32(c)+168)
cj= *_f64(a,uint32(d)+168)
*_f64(a,uint32(d)+168)=base.F64_add(ci,cj)
ck= *_f64(a,uint32(c)+184)
cl= *_f64(a,uint32(d)+184)
*_f64(a,uint32(d)+184)=base.F64_add(ck,cl)
cm= *_f64(a,uint32(c)+176)
cn= *_f64(a,uint32(d)+176)
*_f64(a,uint32(d)+176)=base.F64_add(cm,cn)
goto u
g:cT= *_i32(a,uint32(l0))
cU= *_i32(a,uint32(cT)+uint32(_consts[182]))
if cU==0{goto a
}
cV= *_i32(a,uint32(i)+8)
if uint32(D)<uint32(cV){goto a
}
aB= *_i32(a,uint32(l0)+uint32(_consts[216]))
E=D-aB
if 0<E{goto J
}
Q=i
K:aC= *_i32(a,uint32(Q))
*_i32(a,uint32(l0)+uint32(_consts[216]))=aC
*_i32(a,uint32(Q)+4)=E+aC
goto a
J:if E!=0{goto L
}
M:cX= *_i32(a,uint32(b)+uint32(_consts[176]))
Q=cX
goto K
L:cW= *_i32(a,uint32(i))
base.MemoryCopy(m,cW,aB,E)
goto M
}
func Fn30665(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var aX,aY,aZ,a0,V,W,a1,a2,a3,a4,a5,B,X,b,Y,Z int32
var aa,a6,a7,r,x,a8,d,j,s,a9,e,ab,ba,C,ac,ad int32
var D,E,ae,af,ag,ah,ai,aj,F,G,k,ak,al,H,am,an int32
var ao,ap,aq,y,c,bb,t,f,l,u,bc,g,ar,bd,I,as int32
var at,J,K,au,av,aw,ax,ay,az,L,N,n,aA,aB,O,aC int32
var aD,aE,aF,aG,z,v,h,o,w,be,i,aH,bf,P,aI,aJ int32
var Q,R,aK,aL,aM,aN,aO,aP,S,T,p,aQ,aR,U,aS,aT int32
var aU,aV,aW,A,q,bg int32
_,_,_=a9,bc,be
aX=m.G0
aY=m.G4
if aX-aY<65536{goto f
}
aZ=m.G0
m.G0=aZ-32
a0= *_i32(a,uint32(l0)+16)
if a0!=0{goto g
}
V=56
h:W= *_i32(a,uint32(l0+V))
a1= *_i32(a,uint32(l0)+4)
if 1000000001<=uint32(l2){goto i
}
j:B=base.B2i32(8<W)
X=int32(base.Ui32(int32(16))>>(uint(B)%32))
b=(l2+X-1)&(0-X)
Y=b<<(uint(B)%32)
Z=base.I32_div_u_s(int32(999999988),Y)
if 999999989<=uint32(Y){goto k
}
l:if Z<l3{goto m
}
r=l3
n: *_i32(a,uint32(a1)+80)=r
if B==0{goto o
}
c=Fn30667(m,l0,l1,l3<<2)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if uint32(W)<=12{goto p
}
if l3==0{q=c
goto b
}
v=b<<1
h=0
o=r
q:w=l3-h
be=base.B2i32(uint32(o)<uint32(w))
if uint32(o)<uint32(w){goto r
}
i=w
s:aH=Fn30666(m,l0,l1,i*b<<1)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if i==0{A=h
goto c
}
P=i&3
if P==0{goto t
}
if uint32(o)<uint32(w){goto u
}
aI=w
v:aJ=h+P
Q=aH
R=c+h<<2
aK=P
w: *_i32(a,uint32(R))=Q
aL=Q+v
aM=aK-1
if aM!=0{Q=aL
R=R+4
aK=aM
goto w
}
aN=aL
aO=aJ
aP=aI& -4
S=aJ
x:if uint32(i)<4{A=aO
goto c
}
T=aN
p=c+S<<2
aQ=0-S
aR=aP
y: *_i32(a,uint32(p))=T
U=4
aS=T+v
*_i32(a,uint32(p+U))=aS
aT=aS+v
*_i32(a,uint32(p+8))=aT
aU=aT+v
*_i32(a,uint32(p+12))=aU
aV=aQ-U
aW=aR-U
if aW!=0{T=aU+v
p=p+16
aQ=aV
aR=aW
goto y
}
A=0-aV
c:if uint32(A)<uint32(l3){h=A
o=i
goto q
}
q=c
b:bg=m.G0
m.G0=bg+32
return q
f:base.Wasm_trap_unreachable()
for{}
g:V=212
goto h
i:a2= *_i32(a,uint32(l0))
*_i64(a,uint32(a2)+20)=38654705718
a3= *_i32(a,uint32(l0))
a4= *_i32(a,uint32(a3))
m.T0[a4].(func(*base.Module,int32))(m,l0)
a=m.M
a5=m.ExcPending
if a5==0{goto j
}
a:return 0
k:aa= *_i32(a,uint32(l0))
*_i32(a,uint32(aa)+20)=70
a6= *_i32(a,uint32(aa))
m.T0[a6].(func(*base.Module,int32))(m,l0)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
goto l
m:r=Z
goto n
o:x=Fn30667(m,l0,l1,l3<<2)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if l3==0{q=x
goto b
}
d=0
j=r
z:s=l3-d
a9=base.B2i32(uint32(j)<uint32(s))
if uint32(j)<uint32(s){goto A
}
e=s
B:ab=Fn30666(m,l0,l1,e*b)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if e==0{y=d
goto d
}
C=e&3
if C==0{goto C
}
if uint32(j)<uint32(s){goto D
}
ac=s
E:ad=d+C
D=ab
E=x+d<<2
ae=C
F: *_i32(a,uint32(E))=D
af=D+b
ag=ae-1
if ag!=0{D=af
E=E+4
ae=ag
goto F
}
ah=af
ai=ad
aj=ac& -4
F=ad
G:if uint32(e)<4{y=ai
goto d
}
G=ah
k=x+F<<2
ak=aj
al=0-F
H: *_i32(a,uint32(k))=G
H=4
am=G+b
*_i32(a,uint32(k+H))=am
an=am+b
*_i32(a,uint32(k+8))=an
ao=an+b
*_i32(a,uint32(k+12))=ao
ap=al-H
aq=ak-H
if aq!=0{G=ao+b
k=k+16
ak=aq
al=ap
goto H
}
y=0-ap
d:if uint32(y)<uint32(l3){d=y
j=e
goto z
}
q=x
goto b
A:e=j
goto B
C:ah=ab
ai=d
aj=e
F=d
goto G
D:ac=j
goto E
p:if l3==0{q=c
goto b
}
t=b<<1
f=0
l=r
I:u=l3-f
bc=base.B2i32(uint32(l)<uint32(u))
if uint32(l)<uint32(u){goto J
}
g=u
K:ar=Fn30666(m,l0,l1,g*b<<1)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if g==0{z=f
goto e
}
I=g&3
if I==0{goto L
}
if uint32(l)<uint32(u){goto M
}
as=u
N:at=f+I
J=ar
K=c+f<<2
au=I
O: *_i32(a,uint32(K))=J
av=J+t
aw=au-1
if aw!=0{J=av
K=K+4
au=aw
goto O
}
ax=av
ay=at
az=as& -4
L=at
P:if uint32(g)<4{z=ay
goto e
}
N=ax
n=c+L<<2
aA=0-L
aB=az
Q: *_i32(a,uint32(n))=N
O=4
aC=N+t
*_i32(a,uint32(n+O))=aC
aD=aC+t
*_i32(a,uint32(n+8))=aD
aE=aD+t
*_i32(a,uint32(n+12))=aE
aF=aA-O
aG=aB-O
if aG!=0{N=aE+t
n=n+16
aA=aF
aB=aG
goto Q
}
z=0-aF
e:if uint32(z)<uint32(l3){f=z
l=g
goto I
}
q=c
goto b
J:g=l
goto K
L:ax=ar
ay=f
az=g
L=f
goto P
M:as=l
goto N
r:i=o
goto s
t:aN=aH
aO=h
aP=i
S=h
goto x
u:aI=o
goto v
}
func Fn30873(m*base.Module,l0 int32)int32{a:=m.M
var aH,e,b,d,v,j,w,aI,aJ,aK,P,aL,Q,R,x,y int32
var S,T,U,V,W,X,Y,Z,aa,z,g,aM,aN,ab,aO,A int32
var aP,ac,ad,ae,af,B,C,aQ,f,ag,aR,aS,aT,ah,aU,aV int32
var ai,aj,ak,n,o,D,E,p,F,k,q,r,G,aW,aX,H int32
var al,I,h,J,am,K,an,ao,ap,aq,ar,as,s,L,at,au int32
var i,av,l,N,t,aw,ax,ay,az,aA,aB,O,u,aC,aD,aE int32
var aY,aZ,a0,aF,aG,a1,c int32
aH=m.G0
e=aH-16
m.G0=e
b= *_i32(a,uint32(l0)+12)
d= *_i32(a,uint32(l0)+180)
v= *_i32(a,uint32(l0)+176)
j=int32(*_u16(a,uint32(l0)+32))
w=base.I32_extend16_s(j)
if j==0{goto c
}
aI= *_i32(a,uint32(b)+8)
aJ=int32(*_u16(a,uint32(b)+56))
aK=int32(*_u16(a,uint32(b)+20))
if uint32(aJ+(aK+w))<=uint32(aI){goto c
}
P=Fn30733(m,b,0,w)
a=m.M
aL=m.ExcPending
if aL!=0{goto b
}
if P!=0{c=P
goto a
}
c:if 4094<uint32(j){goto i
}
Q=w<<1
if uint32(d)<uint32(v+Q+2){goto j
}
if j==0{goto k
}
R= *_i32(a,uint32(b)+68)
x=v
y=R
S=0
l:T=int32(*_u16(a,uint32(x)))
U=8
V=T<<(uint(U)%32)|int32(uint32(T)>>(uint(U)%32))
*_u16(a,uint32(y))=uint16(V)
W=V&65535
if uint32(W)<uint32(S){goto m
}
X=W+1
Y=2
Z=x+Y
aa=y+Y
if uint32(aa)<uint32(R+Q){x=Z
y=aa
S=X
goto l
}
z=Z
g=X
n:aM= *_i32(a,uint32(b)+4)
aN=int32(*_u16(a,uint32(b)+58))
ab=g+4
aO=int32(*_u16(a,uint32(b)+22))
if uint32(aN+(ab+aO))<=uint32(aM){goto o
}
A=Fn30733(m,b,ab,0)
a=m.M
aP=m.ExcPending
if aP!=0{goto b
}
*_i32(a,uint32(e)+12)=A
if A!=0{c=A
goto a
}
p:ac=z+2
ad=int32(*_u16(a,uint32(z)))
ae=8
af=ad<<(uint(ae)%32)|int32(uint32(ad)>>(uint(ae)%32))
B=af&65535
C=ac+B
if uint32(d)<uint32(C){c=22
goto a
}
aQ=int32(*_u8(a,uint32(l0)+16))
if aQ&2!=0{goto d
}
f= *_i32(a,uint32(l0)+140)
ag= *_i32(a,uint32(f)+8)
aR= *_i32(a,uint32(f)+352)
if aR!=0{goto q
}
r:ah=0
*_i32(a,uint32(f)+352)=ah
if af&65535==ah{goto d
}
aU=Fn30839(m,ag,ac,B,e+12)
a=m.M
aV=m.ExcPending
if aV!=0{goto b
}
*_i32(a,uint32(f)+356)=aU
ai= *_i32(a,uint32(e)+12)
if ai!=0{c=ai
goto a
}
*_i32(a,uint32(f)+352)=B
d:if g!=0{goto s
}
aG=C
t: *_u16(a,uint32(b)+56)=uint16(j)
*_u16(a,uint32(b)+58)=uint16(g)
*_i32(a,uint32(l0)+176)=aG
a1= *_i32(a,uint32(e)+12)
c=a1
a:m.G0=e+16
return c
b:return 0
i:c=20
goto a
j:c=20
goto a
k:z=v
g=0
goto n
m:c=20
goto a
o: *_i32(a,uint32(e)+12)=0
goto p
q:aS= *_i32(a,uint32(f)+356)
Fn30730(m,ag,aS)
a=m.M
aT=m.ExcPending
if aT!=0{goto b
}
*_i32(a,uint32(f)+356)=0
goto r
s:aj= *_i32(a,uint32(b)+64)
ak=aj+g
n=C
o=aj
u:D=n+1
if uint32(d)<uint32(D){goto v
}
E=int32(*_u8(a,uint32(n)))
*_u8(a,uint32(o))=uint8(E)
p=o+1
if E&8==0{goto w
}
F=n+2
if uint32(d)<uint32(F){goto x
}
k=int32(*_u8(a,uint32(D)))
if uint32(ak)<uint32(p+k){goto y
}
if k==0{q=F
r=p
goto e
}
if k!=0{goto z
}
A:q=F
r=o+(k-1)&255+2
e:if uint32(r)<uint32(ak){n=q
o=r
goto u
}
G= *_i32(a,uint32(b)+64)
aW=int32(*_u8(a,uint32(G)))
if aW&64!=0{goto B
}
C:H= *_i32(a,uint32(b)+60)
al=H+g<<3
I=H
h=q
J=G
am=0
D:K=int32(*_u8(a,uint32(J)))
if K&2!=0{goto E
}
if K&16!=0{s=h
L=0
goto f
}
aq=h+2
if uint32(d)<uint32(aq){goto F
}
ar=int32(*_u16(a,uint32(h)))
as=8
s=aq
L=base.I32_extend16_s(ar<<(uint(as)%32)|int32(uint32(ar)>>(uint(as)%32)))
f:at=L+am
*_i32(a,uint32(I))=at
au=I+8
if uint32(au)<uint32(al){I=au
h=s
J=J+1
am=at
goto D
}
i=s
av=0
l=G
N=H
G:t=int32(*_u8(a,uint32(l)))
if t&4!=0{goto H
}
if t&32!=0{O=0
u=i
goto g
}
az=i+2
if uint32(d)<uint32(az){goto I
}
aA=int32(*_u16(a,uint32(i)))
aB=8
O=base.I32_extend16_s(aA<<(uint(aB)%32)|int32(uint32(aA)>>(uint(aB)%32)))
u=az
g:aC=O+av
*_i32(a,uint32(N+4))=aC
aD=base.I32_extend8_s(t)
aE=aD&1
*_u8(a,uint32(l))=uint8(aE)
if 0<=aD{goto h
}
aY= *_i32(a,uint32(l0))
aZ=int32(*_u8(a,uint32(aY)+304))
if aZ==0{goto h
}
a0=aE|2
*_u8(a,uint32(l))=uint8(a0)
h:aF=N+8
if uint32(aF)<uint32(al){i=u
av=aC
l=l+1
N=aF
goto G
}
aG=u
goto t
v:c=20
goto a
w:q=D
r=p
goto e
x:c=20
goto a
y:c=20
goto a
z:base.MemoryFill(m,p,E,k)
goto A
B:aX= *_i32(a,uint32(b)+36)
*_i32(a,uint32(b)+36)=aX|64
goto C
E:an=h+1
if uint32(d)<uint32(an){goto J
}
ao=int32(*_u8(a,uint32(h)))
if K&16!=0{goto K
}
ap=0-ao
L:s=an
L=ap
goto f
J:c=20
goto a
K:ap=ao
goto L
F:c=20
goto a
H:aw=i+1
if uint32(d)<uint32(aw){goto M
}
ax=int32(*_u8(a,uint32(i)))
if t&32!=0{goto N
}
ay=0-ax
O:O=ay
u=aw
goto g
M:c=20
goto a
N:ay=ax
goto O
I:c=20
goto a
}
func Fn31104(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,ah,ai,aj,b,c,ak,i,v,al,f,am,an,ao,F,ap int32
var G,j,H,I,J,w,K,L,N,x,O,P,Q,R,S,y int32
var T,aq,U,V,W,n,ar,q,z,as,at,au,av,aw,ax,ay int32
var az,aA,X,aB,aC,Y,r,s,aD,aE,aF,Z,aG,t,aH,A int32
var g,o,aI,aJ,p,u,B,k,aK,aL,aM,aN,aO,aa,aP,aQ int32
var aR,aS,aT,ab,ac,aU,aV,C,aW,aX,aY,aZ,a0,ad,a1,D int32
var l,a2,a3,ae,af,ag,a4,a5,a6,a7,a8,a9,E,ba,bb,d int32
var e,bc,bd,be int32
var bf,bg,bh,bi int64
h=0
ah=m.G0
ai=m.G4
if ah-ai<65536{goto h
}
aj=m.G0
b=aj-1312
m.G0=b
c= *_i32(a,uint32(l0)+4)
ak= *_i32(a,uint32(c)+328)
*_i32(a,uint32(b)+1304)=0
i= *_i32(a,uint32(c)+136)
v= *_i32(a,uint32(c)+100)
al= *_i32(a,uint32(c)+128)
f= *_i32(a,uint32(al)+52)
if f!=0{goto i
}
X=Fn31112(m,c,l1,b+1308,b+648,b)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
*_i32(a,uint32(b)+1304)=X
if X!=0{t=h
goto c
}
aC= *_i32(a,uint32(b))
Y= *_i32(a,uint32(b)+648)
r=aC-Y
if r==0{t=h
goto c
}
s=Fn30775(m,v,r,b+1304)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aE= *_i32(a,uint32(b)+1304)
if aE!=0{t=s
goto c
}
aF= *_i32(a,uint32(c)+308)
Z=Fn30816(m,ak,aF+Y,s,r)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
*_i32(a,uint32(b)+1304)=Z
if Z==0{goto j
}
t=s
c:d=t
e=0
b:Fn30730(m,v,d)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
bd= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(bd)+161)=uint8(e)
be= *_i32(a,uint32(b)+1304)
m.G0=b+1312
return be
h:base.Wasm_trap_unreachable()
for{}
d: *_i64(a,uint32(l0)+1372)=0
aI= *_i32(a,uint32(c)+316)
bf= *_i64(a,uint32(aI+A<<3))
*_i64(a,uint32(l0)+1364)=bf
aJ= *_i32(a,uint32(c)+304)
p=aJ+A*252
bg= *_i64(a,uint32(p)+216)
*_i64(a,uint32(l0)+1380)=bg
bh= *_i64(a,uint32(p)+224)
*_i64(a,uint32(l0)+1388)=bh
bi= *_i64(a,uint32(p)+232)
*_i64(a,uint32(l0)+1396)=bi
u= *_i32(a,uint32(p)+4)
*_i32(a,uint32(l0)+1360)=u
B=0
if B<=u{goto k
}
k=B
l:if uint32(k)<=uint32(o){goto m
}
*_i32(a,uint32(b)+1304)=9
d=g
e=B
goto b
i:am= *_i32(a,uint32(f)+4)
an= *_i32(a,uint32(f))
ao= *_i32(a,uint32(an))
F=m.T0[ao].(func(*base.Module,int32,int32,int32)int32)(m,am,l1,b+648)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
*_i32(a,uint32(b)+1304)=F
if F!=0{d=h
e=h
goto b
}
G= *_i32(a,uint32(b)+652)
j= *_i32(a,uint32(c)+288)
if uint32(G)<uint32(j){d=h
e=h
goto b
}
if j==0{goto n
}
H=j&3
I= *_i32(a,uint32(b)+648)
if 4<=uint32(j){goto o
}
Q=0
R=I
p:S=Q
y=R
T=H
q:aq=int32(*_u8(a,uint32(y)))
U=aq|S<<8
V=1
W=T-V
if W!=0{S=U
y=y+V
T=W
goto q
}
n=U
e: *_i32(a,uint32(b)+1308)=n
ar= *_i32(a,uint32(c)+300)
if uint32(ar)<=uint32(n){goto r
}
q=G-j
z=Fn30775(m,v,q,b+1304)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at= *_i32(a,uint32(b)+1304)
if at!=0{goto f
}
if q==0{goto f
}
au= *_i32(a,uint32(b)+648)
av= *_i32(a,uint32(c)+288)
base.MemoryCopy(m,z,au+av,q)
f:aw= *_i32(a,uint32(f)+4)
ax= *_i32(a,uint32(f))
ay= *_i32(a,uint32(ax)+4)
m.T0[ay].(func(*base.Module,int32,int32))(m,aw,b+648)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA= *_i32(a,uint32(b)+1304)
if aA==0{A=n
g=z
o=q
goto d
}
d=z
e=h
goto b
a:return 0
n:n=0
goto e
o:J=j& -4
w=I-4
s:K=4
L=w+K
N=J-K
if N!=0{J=N
w=L
goto s
}
x= *_i32(a,uint32(L))
O=8
P=int32(uint32((x^base.I32_rotr(x,int32(16)))&-16711936)>>(uint(O)%32))^base.I32_rotr(x,O)
if H==0{n=P
goto e
}
Q=P
R=w+8
goto p
r: *_i32(a,uint32(b)+1304)=9
d=0
e=h
goto b
j:aH= *_i32(a,uint32(b)+1308)
A=aH
g=s
o=r
goto d
k:k=u
goto l
m:if 0<=u{goto t
}
u:aM=int32(*_u8(a,uint32(l0)+70))
if aM!=0{goto v
}
aQ= *_i32(a,uint32(i)+24)
m.T0[aQ].(func(*base.Module,int32,int32,int32))(m,b+648,l0,1)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS= *_i32(a,uint32(i)+28)
m.T0[aS].(func(*base.Module,int32,int32,int32))(m,c,p,b)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
*_i32(a,uint32(b)+1184)=b
ab=g+k
ac=o-k
aU= *_i32(a,uint32(i)+12)
aV= *_i32(a,uint32(aU)+12)
C=m.T0[aV].(func(*base.Module,int32,int32,int32)int32)(m,b+648,ab,ac)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
*_i32(a,uint32(b)+1304)=C
if C&255!=164{D=C
l=0
goto g
}
aX= *_i32(a,uint32(l0)+8)
aY=0
*_u8(a,uint32(aX)+160)=uint8(aY)
aZ= *_i32(a,uint32(i)+12)
a0= *_i32(a,uint32(aZ)+12)
ad=m.T0[a0].(func(*base.Module,int32,int32,int32)int32)(m,b+648,ab,ac)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
*_i32(a,uint32(b)+1304)=ad
D=ad
l=1
g:if f==0{d=g
e=l
goto b
}
if D!=0{d=g
e=l
goto b
}
a2= *_i32(a,uint32(f))
a3= *_i32(a,uint32(a2)+8)
if a3==0{d=g
e=l
goto b
}
ae= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(b)+652)=0
*_i32(a,uint32(b)+648)=(ae+ae>>31+32768)& -65536>>16
af= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(b)+656)=(af+af>>31+32768)& -65536>>16
ag= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(b)+660)=(ag+ag>>31+32768)& -65536>>16
a4= *_i32(a,uint32(f)+4)
a5= *_i32(a,uint32(f))
a6= *_i32(a,uint32(a5)+8)
a7=m.T0[a6].(func(*base.Module,int32,int32,int32,int32)int32)(m,a4,l1,0,b+648)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
a9= *_i32(a,uint32(b)+648)
E=16
*_i32(a,uint32(l0)+32)=a9<<(uint(E)%32)
ba= *_i32(a,uint32(b)+656)
*_i32(a,uint32(l0)+40)=ba<<(uint(E)%32)
bb= *_i32(a,uint32(b)+660)
*_i32(a,uint32(l0)+44)=bb<<(uint(E)%32)
*_i32(a,uint32(b)+1304)=a7
d=g
e=l
goto b
t:aK= *_i32(a,uint32(i)+16)
m.T0[aK].(func(*base.Module,int32,int32,int32))(m,g,o,4330)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto u
v:aN= *_i32(a,uint32(i)+12)
aO= *_i32(a,uint32(aN)+8)
aa=m.T0[aO].(func(*base.Module,int32,int32,int32)int32)(m,l0,g+k,o-k)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
*_i32(a,uint32(b)+1304)=aa
D=aa
l=0
goto g
}
func Fn31314(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,a9,b,n,l,X,ba,o,bb,bc,N,Y,s,Z,e,aa int32
var bd,be,bf,bg,bh,bi,bj,f,ab,ac,ad,j,ae,af,ag,ah int32
var ai,aj,ak,O,al,bk,am,P,Q,R,S,k,an,ao,bl,g int32
var t,ap,bm,bn,bo,bp,p,aq,ar,h,T,U,bq,br,bs,bt int32
var q,as,at,i,au,V,bu,bv,bw,bx,r,av,by,W,aw,bz int32
var bA,bB,bC,ax,d int32
var ay,az,u,v,w,aA,aB,aC,aD,aE,aF,bD,aG,x,y,z int64
var aH,bE,aI,bF,aJ,bG,aK,aL,bH,aM,A,B,C,aN,bI,aO int64
var bJ,aP,bK,aQ,aR,bL,aS,D,E,F,aT,bM,aU,bN,aV,bO int64
var aW,aX,bP,aY,G,H,I,aZ,bQ,a0,bR,a1,bS,a2,a3,bT int64
var a4,J,K,L,a5,bU,a6,bV,a7,bW,a8,bX,bY,bZ,b0 int64
c=0
a9=m.G0
b=a9-32
m.G0=b
n= *_i32(a,uint32(l0)+928)
if n==c{d=c
goto a
}
l= *_i32(a,uint32(n)+32)
if l==0{d=c
goto a
}
X= *_i32(a,uint32(n)+84)
ba= *_i32(a,uint32(n)+80)
o=X+ba
if uint32(o-5)<uint32(l){d=c
goto a
}
bb=int32(*_u8(a,uint32(l)))
if bb!=1{d=c
goto a
}
bc=base.I32_div_u_s(X,int32(7))
N= *_i32(a,uint32(l)+1)
Y=8
s=int32(uint32((N^base.I32_rotr(N,int32(16)))&-16711936)>>(uint(Y)%32))^base.I32_rotr(N,Y)
if uint32(bc)<uint32(s){d=c
goto a
}
Z=l+5
if uint32(o+s*-7)<uint32(Z){d=c
goto a
}
if s==0{d=c
goto a
}
e=Z
aa=s
g:bd=int32(*_u8(a,uint32(e+1)))
be=int32(*_u8(a,uint32(e)))
if uint32(l1)<uint32(bd|be<<8){goto b
}
bf=int32(*_u8(a,uint32(e+3)))
bg=int32(*_u8(a,uint32(e+2)))
if uint32(bf|bg<<8)<uint32(l1){goto b
}
bh=int32(*_u8(a,uint32(e+6)))
bi=int32(*_u8(a,uint32(e+4)))
bj=int32(*_u8(a,uint32(e+5)))
f=bh+(l+bi<<16+bj<<8)
if uint32(o-1)<uint32(f){d=c
goto a
}
ab=int32(*_u8(a,uint32(f)))
if 2<uint32(ab){d=c
goto a
}
if uint32(o-8)<uint32(f+1){d=c
goto a
}
ac= *_i32(a,uint32(l0)+88)
ay=int64(*_i32(a,uint32(ac)+20))
ad=int32(*_u16(a,uint32(f)+7))
j=8
az=ay*base.I64_extend16_s(base.I64_extend_i32_u(ad<<(uint(j)%32)|int32(uint32(ad)>>(uint(j)%32))))
u=63
v=32768
w=16
ae=base.I32_wrap_i64(int64(uint64(az+az>>(uint(u)%64)+v)>>(uint(w)%64)))
aA=int64(*_i32(a,uint32(ac)+16))
af=int32(*_u16(a,uint32(f)+5))
aB=aA*base.I64_extend16_s(base.I64_extend_i32_u(af<<(uint(j)%32)|int32(uint32(af)>>(uint(j)%32))))
ag=base.I32_wrap_i64(int64(uint64(aB+aB>>(uint(u)%64)+v)>>(uint(w)%64)))
ah=int32(*_u16(a,uint32(f)+3))
aC=base.I64_extend16_s(base.I64_extend_i32_u(ah<<(uint(j)%32)|int32(uint32(ah)>>(uint(j)%32))))*ay
ai=base.I32_wrap_i64(int64(uint64(aC+aC>>(uint(u)%64)+v)>>(uint(w)%64)))
aj=int32(*_u16(a,uint32(f)+1))
aD=aA*base.I64_extend16_s(base.I64_extend_i32_u(aj<<(uint(j)%32)|int32(uint32(aj)>>(uint(j)%32))))
ak=base.I32_wrap_i64(int64(uint64(aD+aD>>(uint(u)%64)+v)>>(uint(w)%64)))
if ab==2{goto h
}
P=ae
Q=ag
R=ai
S=ak
i: *_i32(a,uint32(b)+24)=Q
*_i32(a,uint32(b)+16)=Q
*_i32(a,uint32(b)+8)=S
*_i32(a,uint32(b))=S
*_i32(a,uint32(b)+28)=R
*_i32(a,uint32(b)+20)=P
*_i32(a,uint32(b)+12)=P
*_i32(a,uint32(b)+4)=R
k= *_i32(a,uint32(l0)+128)
an= *_i32(a,uint32(k)+24)
if an&1!=0{goto j
}
g=k
t=an
k:ap=t&2
if ap!=0{goto l
}
m:if t&1!=0{goto n
}
h=g
T=t
U=ap
o:if U!=0{goto p
}
q:if T&1!=0{goto r
}
i=h
au=T
V=U
s:if V!=0{goto t
}
u:if au&1!=0{goto v
}
W=i
aw=V
w:if aw!=0{goto x
}
y:bX= *_i64(a,uint32(b))
*_i64(a,uint32(l2))=bX
bY= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l2)+8)=bY
bZ= *_i64(a,uint32(b)+16)
*_i64(a,uint32(l2)+16)=bZ
b0= *_i64(a,uint32(b)+24)
*_i64(a,uint32(l2)+24)=b0
d=1
a:m.G0=b+32
return d
z:d=c
goto a
b:ax=aa-1
if ax!=0{e=e+7
aa=ax
goto g
}
goto z
h:aE=0
*_i64(a,uint32(b)+8)=aE
*_i64(a,uint32(b))=aE
if uint32(o-4)<uint32(f+9){d=c
goto a
}
O= *_i32(a,uint32(f)+9)
al=8
Fn31315(m,l0,n,int32(uint32((O^base.I32_rotr(O,int32(16)))&-16711936)>>(uint(al)%32))^base.I32_rotr(O,al),4,b)
a=m.M
bk=m.ExcPending
if bk==0{am= *_i32(a,uint32(l0)+88)
aF=int64(*_i32(a,uint32(am)+20))
bD=int64(*_i32(a,uint32(b)+12))
aG=aF*bD
x=63
y=32768
z=16
aH=int64(*_i32(a,uint32(am)+16))
bE=int64(*_i32(a,uint32(b)+8))
aI=aH*bE
bF=int64(*_i32(a,uint32(b)+4))
aJ=aF*bF
bG=int64(*_i32(a,uint32(b)))
aK=aH*bG
P=base.I32_wrap_i64(int64(uint64(aG+aG>>(uint(x)%64)+y)>>(uint(z)%64)))+ae
Q=base.I32_wrap_i64(int64(uint64(aI+aI>>(uint(x)%64)+y)>>(uint(z)%64)))+ag
R=base.I32_wrap_i64(int64(uint64(aJ+aJ>>(uint(x)%64)+y)>>(uint(z)%64)))+ai
S=base.I32_wrap_i64(int64(uint64(aK+aK>>(uint(x)%64)+y)>>(uint(z)%64)))+ak
goto i
}
return 0
j:if b==0{goto c
}
if k==0{goto c
}
aL=int64(*_i32(a,uint32(b)+4))
bH=int64(*_i32(a,uint32(k)+12))
aM=aL*bH
A=63
B=32768
C=16
aN=int64(*_i32(a,uint32(b)))
bI=int64(*_i32(a,uint32(k)+8))
aO=aN*bI
*_i32(a,uint32(b)+4)=base.I32_wrap_i64(int64(uint64(aM+aM>>(uint(A)%64)+B)>>(uint(C)%64)))+base.I32_wrap_i64(int64(uint64(aO+aO>>(uint(A)%64)+B)>>(uint(C)%64)))
bJ=int64(*_i32(a,uint32(k)+4))
aP=aL*bJ
bK=int64(*_i32(a,uint32(k)))
aQ=aN*bK
*_i32(a,uint32(b))=base.I32_wrap_i64(int64(uint64(aP+aP>>(uint(A)%64)+B)>>(uint(C)%64)))+base.I32_wrap_i64(int64(uint64(aQ+aQ>>(uint(A)%64)+B)>>(uint(C)%64)))
c:ao= *_i32(a,uint32(l0)+128)
bl= *_i32(a,uint32(ao)+24)
g=ao
t=bl
goto k
l:bm= *_i32(a,uint32(b))
bn= *_i32(a,uint32(g)+16)
*_i32(a,uint32(b))=bm+bn
bo= *_i32(a,uint32(b)+4)
bp= *_i32(a,uint32(g)+20)
*_i32(a,uint32(b)+4)=bo+bp
goto m
n:p=b|8
if p==0{goto d
}
if g==0{goto d
}
aR=int64(*_i32(a,uint32(p)+4))
bL=int64(*_i32(a,uint32(g)+12))
aS=aR*bL
D=63
E=32768
F=16
aT=int64(*_i32(a,uint32(p)))
bM=int64(*_i32(a,uint32(g)+8))
aU=aT*bM
*_i32(a,uint32(p)+4)=base.I32_wrap_i64(int64(uint64(aS+aS>>(uint(D)%64)+E)>>(uint(F)%64)))+base.I32_wrap_i64(int64(uint64(aU+aU>>(uint(D)%64)+E)>>(uint(F)%64)))
bN=int64(*_i32(a,uint32(g)+4))
aV=aR*bN
bO=int64(*_i32(a,uint32(g)))
aW=aT*bO
*_i32(a,uint32(p))=base.I32_wrap_i64(int64(uint64(aV+aV>>(uint(D)%64)+E)>>(uint(F)%64)))+base.I32_wrap_i64(int64(uint64(aW+aW>>(uint(D)%64)+E)>>(uint(F)%64)))
d:aq= *_i32(a,uint32(l0)+128)
ar= *_i32(a,uint32(aq)+24)
h=aq
T=ar
U=ar&2
goto o
p:bq= *_i32(a,uint32(b)+8)
br= *_i32(a,uint32(h)+16)
*_i32(a,uint32(b)+8)=bq+br
bs= *_i32(a,uint32(b)+12)
bt= *_i32(a,uint32(h)+20)
*_i32(a,uint32(b)+12)=bs+bt
goto q
r:q=b+16
if q==0{goto e
}
if h==0{goto e
}
aX=int64(*_i32(a,uint32(q)+4))
bP=int64(*_i32(a,uint32(h)+12))
aY=aX*bP
G=63
H=32768
I=16
aZ=int64(*_i32(a,uint32(q)))
bQ=int64(*_i32(a,uint32(h)+8))
a0=aZ*bQ
*_i32(a,uint32(q)+4)=base.I32_wrap_i64(int64(uint64(aY+aY>>(uint(G)%64)+H)>>(uint(I)%64)))+base.I32_wrap_i64(int64(uint64(a0+a0>>(uint(G)%64)+H)>>(uint(I)%64)))
bR=int64(*_i32(a,uint32(h)+4))
a1=aX*bR
bS=int64(*_i32(a,uint32(h)))
a2=aZ*bS
*_i32(a,uint32(q))=base.I32_wrap_i64(int64(uint64(a1+a1>>(uint(G)%64)+H)>>(uint(I)%64)))+base.I32_wrap_i64(int64(uint64(a2+a2>>(uint(G)%64)+H)>>(uint(I)%64)))
e:as= *_i32(a,uint32(l0)+128)
at= *_i32(a,uint32(as)+24)
i=as
au=at
V=at&2
goto s
t:bu= *_i32(a,uint32(b)+16)
bv= *_i32(a,uint32(i)+16)
*_i32(a,uint32(b)+16)=bu+bv
bw= *_i32(a,uint32(b)+20)
bx= *_i32(a,uint32(i)+20)
*_i32(a,uint32(b)+20)=bw+bx
goto u
v:r=b+24
if r==0{goto f
}
if i==0{goto f
}
a3=int64(*_i32(a,uint32(r)+4))
bT=int64(*_i32(a,uint32(i)+12))
a4=a3*bT
J=63
K=32768
L=16
a5=int64(*_i32(a,uint32(r)))
bU=int64(*_i32(a,uint32(i)+8))
a6=a5*bU
*_i32(a,uint32(r)+4)=base.I32_wrap_i64(int64(uint64(a4+a4>>(uint(J)%64)+K)>>(uint(L)%64)))+base.I32_wrap_i64(int64(uint64(a6+a6>>(uint(J)%64)+K)>>(uint(L)%64)))
bV=int64(*_i32(a,uint32(i)+4))
a7=a3*bV
bW=int64(*_i32(a,uint32(i)))
a8=a5*bW
*_i32(a,uint32(r))=base.I32_wrap_i64(int64(uint64(a7+a7>>(uint(J)%64)+K)>>(uint(L)%64)))+base.I32_wrap_i64(int64(uint64(a8+a8>>(uint(J)%64)+K)>>(uint(L)%64)))
f:av= *_i32(a,uint32(l0)+128)
by= *_i32(a,uint32(av)+24)
W=av
aw=by&2
goto w
x:bz= *_i32(a,uint32(b)+24)
bA= *_i32(a,uint32(W)+16)
*_i32(a,uint32(b)+24)=bz+bA
bB= *_i32(a,uint32(b)+28)
bC= *_i32(a,uint32(W)+20)
*_i32(a,uint32(b)+28)=bB+bC
goto y
}
func Fn31839(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var y,z,A,b,B,C,D,E,g,F,G,H,I,J,K,L int32
var N,d,O,P,Q,l,R,S,T,U,V,e,W,X,Y,n int32
var Z,aa,ab,ac,ad,f,ae,af,ag,o,ah,ai,aj,ak,al,p int32
var am,an,ao,ap,c,aq,ar,as,q,at,au,av,aw,ax,r,ay int32
var az,aA,s,t,u,v,aB,aC,aD,h,i,j,k,aE,aF,aG int32
var aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,w,aS int32
var aT,aU,aV,aW,aX,x int64
_,_,_,_,_,_,_,_,_=I,K,R,T,Z,ab,ah,aj,ar
y=m.G0
z=m.G4
if y-z<65536{goto k
}
A=m.G0
b=A-144
m.G0=b
B= *_i32(a,uint32(l2))
if 0<B{goto b
}
C= *(*int32)(unsafe.Add(a,_consts[218]))
if C==2{goto c
}
D=Fn35370(m,28247024)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D==0{goto c
}
*_i64(a,uint32(b)+128)= -4431330874815938560
*_i64(a,uint32(b)+120)= -4431395460543938560
*_i64(a,uint32(b)+112)= -4433057288139309056
g=Fn34278(m,76)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if g!=0{goto l
}
N= *_i32(a,uint32(l2))
if 0<N{goto d
}
*_i32(a,uint32(l2))=7
d:d=Fn34278(m,344)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if d!=0{goto m
}
V= *_i32(a,uint32(l2))
if 0<V{goto e
}
*_i32(a,uint32(l2))=7
e:e=Fn34278(m,344)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if e!=0{goto n
}
ad= *_i32(a,uint32(l2))
if 0<ad{goto f
}
*_i32(a,uint32(l2))=7
f:f=Fn34278(m,344)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if f!=0{goto o
}
al= *_i32(a,uint32(l2))
if 0<al{goto g
}
*_i32(a,uint32(l2))=7
g:p=Fn34278(m,88)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if p==0{goto p
}
*_i32(a,uint32(b)+140)=10
*_i32(a,uint32(b)+136)=25837478
ao=2
*_u16(a,uint32(b)+52)=uint16(ao)
*_i32(a,uint32(b)+48)=26254004
aX= *_i64(a,uint32(b)+136)
*_i64(a,uint32(b)+8)=aX
Fn35561(m,b+48,b+8)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
c=Fn32917(m,p,b+48)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
x=0
*_i64(a,uint32(c)+72)=x
*_i32(a,uint32(c)+68)=g
*_i32(a,uint32(c))=25880088
*_i64(a,uint32(c)+77)=x
ar=Fn35521(m,b+48)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
q=0
at= *_i32(a,uint32(l2))
if at<=q{goto q
}
t=d
u=e
v=f
r:aB= *_i32(a,uint32(c))
aC= *_i32(a,uint32(aB)+4)
m.T0[aC].(func(*base.Module,int32))(m,c)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
h=q
i=t
j=u
k=v
h:if k!=0{goto s
}
t:if j!=0{goto u
}
v:if i!=0{goto w
}
i:if h==0{goto j
}
aN= *_i32(a,uint32(h))
aO= *_i32(a,uint32(aN)+4)
m.T0[aO].(func(*base.Module,int32))(m,h)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
j:aQ= *_i32(a,uint32(l2))
*(*int32)(unsafe.Add(a,_consts[219]))=aQ
Fn35371(m,28247024)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
b:aS= *(*int32)(unsafe.Add(a,_consts[217]))
m.G0=b+144
*_i32(a,uint32(l0)+8)=28247016
*_i32(a,uint32(l0)+4)=28247012
*_i32(a,uint32(l0))=aS
return
k:base.Wasm_trap_unreachable()
for{}
c:w= *(*int32)(unsafe.Add(a,_consts[219]))
if w<=0{goto b
}
*_i32(a,uint32(l2))=w
goto b
a:return
l: *_i32(a,uint32(b)+140)=5
*_i32(a,uint32(b)+136)=25837382
G=2
*_u16(a,uint32(b)+52)=uint16(G)
*_i32(a,uint32(b)+48)=26254004
aT= *_i64(a,uint32(b)+136)
*_i64(a,uint32(b)+40)=aT
Fn35561(m,b+48,b+40)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I=Fn33751(m,g,b+48,28800000,0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K=Fn35521(m,b+48)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto d
m: *_i32(a,uint32(b)+140)=11
*_i32(a,uint32(b)+136)=25837394
P=2
*_u16(a,uint32(b)+52)=uint16(P)
*_i32(a,uint32(b)+48)=26254004
aU= *_i64(a,uint32(b)+136)
*_i64(a,uint32(b)+32)=aU
Fn35561(m,b+48,b+32)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
l=1
R=Fn33770(m,d,b+48,25200000,0,b+128,l,l)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T=Fn35521(m,b+48)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto e
n: *_i32(a,uint32(b)+140)=16
*_i32(a,uint32(b)+136)=25837418
X=2
*_u16(a,uint32(b)+52)=uint16(X)
*_i32(a,uint32(b)+48)=26254004
aV= *_i64(a,uint32(b)+136)
*_i64(a,uint32(b)+24)=aV
Fn35561(m,b+48,b+24)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
n=1
Z=Fn33770(m,e,b+48,28800000,0,b+120,n,n)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab=Fn35521(m,b+48)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto f
o: *_i32(a,uint32(b)+140)=12
*_i32(a,uint32(b)+136)=25837452
af=2
*_u16(a,uint32(b)+52)=uint16(af)
*_i32(a,uint32(b)+48)=26254004
aW= *_i64(a,uint32(b)+136)
*_i64(a,uint32(b)+16)=aW
Fn35561(m,b+48,b+16)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
o=1
ah=Fn33770(m,f,b+48,32400000,0,b+112,o,o)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj=Fn35521(m,b+48)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto g
p:an= *_i32(a,uint32(l2))
if 0<an{h=g
i=d
j=e
k=f
goto h
}
*_i32(a,uint32(l2))=7
h=g
i=d
j=e
k=f
goto h
q:Fn33315(m,c,d,l2)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
Fn33315(m,c,e,l2)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
Fn33315(m,c,f,l2)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
Fn33310(m,c,l2)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
r=0
ay= *_i32(a,uint32(l2))
if ay<=r{goto x
}
Fn33793(m,12,20564)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
s=0
t=s
u=s
v=r
goto r
x: *(*int32)(unsafe.Add(a,_consts[217]))=c
Fn33793(m,12,20564)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto j
s:aE= *_i32(a,uint32(k))
aF= *_i32(a,uint32(aE)+4)
m.T0[aF].(func(*base.Module,int32))(m,k)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto t
u:aH= *_i32(a,uint32(j))
aI= *_i32(a,uint32(aH)+4)
m.T0[aI].(func(*base.Module,int32))(m,j)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto v
w:aK= *_i32(a,uint32(i))
aL= *_i32(a,uint32(aK)+4)
m.T0[aL].(func(*base.Module,int32))(m,i)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto i
goto i
}
func Fn33348(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var s,bg,bh,bi,b,bj,ac,bk,bl,bm,ad,bn,bo,bp,F,e int32
var bq,br,bs,h,ae,bt,af,t,i,ag,bu,G,u,ah,ai,H int32
var aj,ak,al,g,bv,am,an,bw,j,bx,I,J,ao,ap,K,aq int32
var L,ar,as,at,au,av,k,aw,by,ax,l,bz,v,bA,ay,az int32
var bB,bC,N,bD,bE,bF,bG,bH,bI,bJ,bK,bL,bM,aA,bN,aB int32
var bO,bP,bQ,aC,bR,bS,bT,d,bU,w,aD,n,aE,aF,bV,aG int32
var x,O,aH,P,bW,aI,Q,aJ,aK,o,aL,R,y,z,aM,bX int32
var bY,S,bZ,A,aN,aO,T,aP,aQ,aR,aS,aT,aU,f,b0,U int32
var aV,V,b1,b2,b3,c,b4,b5,aW,p,b6,B,b7,aX,aY,b8 int32
var b9,W,ca,cb,cc,cd,ce,cf,cg,ch,aZ,ci,cj,ck,a0,cl int32
var cm,cn,co,cp,a1,a2,cq,a3,X,cr,cs,ct,cu,cv,cw,cx int32
var q,C,Y,cy,cz,cA,a4,cB,cC,cD,a5,cE,cF,cG,a6,a7 int32
var a8,cH,r,a9,Z,cI,cJ,cK,cL,cM,cN,cO,cP,cQ,cR,cS int32
var cT,cU,ba,cV,cW,cX,bb,cY int64
var D,bc,bd,aa,E,be,bf,ab float64
_,_,_,_,_,_,_,_,_=bz,b6,cn,cr,cw,cI,cK,cP,cR
s=0
bg=m.G0
bh=m.G4
if bg-bh<65536{goto k
}
bi=m.G0
b=bi-160
m.G0=b
bj=int32(*_u16(a,uint32(l0)+100))
if uint32(bj)<=31{goto l
}
F=l0+96
e= *_i32(a,uint32(l3)+4)
bq=int32(*_u16(a,uint32(l0)+164))
if 32<=uint32(bq){goto m
}
n:bs= *_i32(a,uint32(l0)+268)
if 0<bs{goto o
}
p:aB= *_i32(a,uint32(l0)+92)
bO= *_i32(a,uint32(aB))
bP= *_i32(a,uint32(bO)+128)
m.T0[bP].(func(*base.Module,int32,int32))(m,aB,F)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
aC= *_i32(a,uint32(l0)+92)
bR= *_i32(a,uint32(aC))
bS= *_i32(a,uint32(bR)+44)
m.T0[bS].(func(*base.Module,int32,int32,int32,int32))(m,aC,l1,l2,l3)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
b:m.G0=b+160
return
k:base.Wasm_trap_unreachable()
for{}
l:ac= *_i32(a,uint32(l0)+92)
bk= *_i32(a,uint32(ac))
bl= *_i32(a,uint32(bk)+128)
m.T0[bl].(func(*base.Module,int32,int32))(m,ac,l0+160)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
ad= *_i32(a,uint32(l0)+92)
bn= *_i32(a,uint32(ad))
bo= *_i32(a,uint32(bn)+44)
m.T0[bo].(func(*base.Module,int32,int32,int32,int32))(m,ad,l1,l2,l3)
a=m.M
bp=m.ExcPending
if bp==0{goto b
}
a:return
q:d=Fn35514(m,b+96,l1)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
w=0
*_i32(a,uint32(b)+92)=w
*_i64(a,uint32(b)+84)=4294967295
*_i32(a,uint32(b)+80)=25842244
*_i32(a,uint32(b)+76)=w
aD= *_i32(a,uint32(l0)+268)
if aD<=w{q=w
C=s
Y=s
goto g
}
n=4
aE=aD
aF=s
r:bV= *_i32(a,uint32(l0)+272)
aG=bV+n
x= *_i32(a,uint32(aG+4))
if x!=0{goto s
}
U=aE
t:aV=aF+1
if aV<U{n=n+12
aE=U
aF=aV
goto r
}
V=0
q=V
C=V
Y=V
g:cy=2
*_u16(a,uint32(b)+16)=uint16(cy)
*_i32(a,uint32(b)+12)=26254004
cz= *_i32(a,uint32(l0)+224)
Fn34831(m,cz,l0+160,F,b+12,b+76)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
a4= *_i32(a,uint32(l0)+92)
cB= *_i32(a,uint32(a4))
cC= *_i32(a,uint32(cB)+128)
m.T0[cC].(func(*base.Module,int32,int32))(m,a4,b+12)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
a5= *_i32(a,uint32(l0)+92)
cE= *_i32(a,uint32(a5))
cF= *_i32(a,uint32(cE)+44)
m.T0[cF].(func(*base.Module,int32,int32,int32,int32))(m,a5,d,l2,l3)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
a6= *_i32(a,uint32(l3)+8)
a7=0
a8=base.B2i32(a7<=a6)
if a8==a7{goto u
}
r=a6
v:if r<q{goto w
}
a9=q
x:if r<q+C{goto y
}
Z=Y-C+r
z:if a8==0{goto A
}
*_i32(a,uint32(l3)+8)=Z
B:cI=Fn35521(m,b+12)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
cK=Fn35521(m,d)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
goto b
m:br= *_i32(a,uint32(l0)+224)
if br!=0{goto q
}
goto n
o:h=4
ae=s
C:bt= *_i32(a,uint32(l0)+272)
af=bt+h
t= *_i32(a,uint32(af+4))
if t==0{goto h
}
i= *_i32(a,uint32(af))
ag=int32(*_u16(a,uint32(l1)+4))
if ag&1!=0{k=255
goto c
}
bu= *_i32(a,uint32(l1)+8)
G=base.I32_extend16_s(ag)
if G<0{goto D
}
u=G>>5
E:if e<u{goto F
}
ah=u
G:ai=0
if ai<=e{goto H
}
H=ai
I:aj=u-H
if i<aj{goto J
}
ak=aj
K:al=0
if al<=i{goto L
}
g=al
M:if t==0{goto N
}
bv= *_i32(a,uint32(l1)+16)
am=0
an=t+am
if i<am{goto O
}
j=i
P:bx=base.B2i32(g<j)
I=base.B2i32(j<g)-bx
if g<j{goto Q
}
J=j
R:if J<=0{k=I
goto c
}
if G&2!=0{goto S
}
ao=bv
T:ap=H<<1+ao
if ap==an{k=I
goto c
}
K=ap
aq=J+1
L=an
U:ar=int32(*_u16(a,uint32(K)))
as=int32(*_u16(a,uint32(L)))
if ar==as{goto V
}
k=int32(uint32(ar-as)>>15)|1
c:aw=base.I32_extend8_s(k)
W:if aw!=0{goto h
}
*_i32(a,uint32(b)+96)=0
by=m.G0
ax=16
l=by-ax
m.G0=l
bz=Fn37732(m,l)
a=m.M
cT= *_i64(a,uint32(l))
cU= *_i64(a,uint32(l)+8)
m.G0=l+ax
ba=1000
cV=base.I64_div_s(cU,ba)
D=base.F64_convert_i64_s(cT*ba+cV)
v=b+96
bA= *_i32(a,uint32(v))
if bA<=0{goto X
}
d:bF= *_i32(a,uint32(l0)+272)
bG= *_i32(a,uint32(bF+h-4))
bH= *_i32(a,uint32(l2))
bI= *_i32(a,uint32(bH)+28)
m.T0[bI].(func(*base.Module,int32,int32,int32,int32))(m,l2,5,bG,b+96)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
bK= *_i32(a,uint32(b)+96)
if 0<bK{goto Y
}
bL= *_i32(a,uint32(l0)+272)
bM= *_i32(a,uint32(bL+h))
*_i32(a,uint32(l3)+4)=bM+e
goto b
h:aA=ae+1
bN= *_i32(a,uint32(l0)+268)
if aA<bN{h=h+12
ae=aA
goto C
}
goto p
D:u=bu
goto E
F:ah=e
goto G
H:H=ah
goto I
J:ak=i
goto K
L:g=ak
goto M
N:aw=base.I32_extend8_s(base.B2i32(g!=0))
goto W
O:bw=Fn35766(m,t+0)
a=m.M
j=bw
goto P
Q:J=g
goto R
S:ao=l1+6
goto T
V:at=2
au=1
av=aq-au
if au<av{K=K+at
aq=av
L=L+at
goto U
}
k=I
goto c
Z: *_i32(a,uint32(v))=1
goto d
X:bc=float64(1.838821689216e+17)
if base.F64_gt(D,bc)!=0{goto aa
}
bd=float64(-1.84303902528e+17)
if base.F64_lt(D,bd)!=0{goto ab
}
bB=Fn34592(m,D)
a=m.M
if bB!=0{goto Z
}
bC=int32(*_u8(a,uint32(l2)+140))
aa=D
N=bC
i: *_f64(a,uint32(l2)+128)=aa
bD=N&240|9
*_u8(a,uint32(l2)+140)=uint8(bD)
base.MemoryFill(m,l2+4,int32(0),int32(120))
bE=2
*_u8(a,uint32(l2)+124)=uint8(bE)
goto d
aa:ay=int32(*_u8(a,uint32(l2)+140))
if ay&16!=0{aa=bc
N=ay
goto i
}
*_i32(a,uint32(v))=1
goto d
ab:az=int32(*_u8(a,uint32(l2)+140))
if az&16!=0{aa=bd
N=az
goto i
}
*_i32(a,uint32(v))=1
goto d
Y: *_i32(a,uint32(l3)+8)=e
goto b
ac: *_i32(a,uint32(l3)+8)=e
cM= *_i32(a,uint32(c))
cN= *_i32(a,uint32(cM)+4)
m.T0[cN].(func(*base.Module,int32))(m,c)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
cP=Fn35521(m,b+12)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
cR=Fn35521(m,d)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
goto b
ad:b1=2
*_u16(a,uint32(b)+16)=uint16(b1)
*_i32(a,uint32(b)+12)=26254004
b2= *_i32(a,uint32(l2))
b3= *_i32(a,uint32(b2)+12)
c=m.T0[b3].(func(*base.Module,int32)int32)(m,l2)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
b5=m.G0
aW=16
p=b5-aW
m.G0=p
b6=Fn37732(m,p)
a=m.M
cW= *_i64(a,uint32(p))
cX= *_i64(a,uint32(p)+8)
m.G0=p+aW
bb=1000
cY=base.I64_div_s(cX,bb)
E=base.F64_convert_i64_s(cW*bb+cY)
B=b+76
b7= *_i32(a,uint32(B))
if b7<=0{goto ae
}
e:cc= *_i32(a,uint32(l0)+272)
cd= *_i32(a,uint32(cc+n-4))
ce= *_i32(a,uint32(c))
cf= *_i32(a,uint32(ce)+28)
m.T0[cf].(func(*base.Module,int32,int32,int32,int32))(m,c,5,cd,b+76)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
ch= *_i32(a,uint32(b)+76)
if 0<ch{goto ac
}
aZ= *_i32(a,uint32(l0)+92)
ci= *_i32(a,uint32(aZ))
cj= *_i32(a,uint32(ci)+128)
m.T0[cj].(func(*base.Module,int32,int32))(m,aZ,F)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
a0= *_i32(a,uint32(l0)+92)
cl= *_i32(a,uint32(a0))
cm= *_i32(a,uint32(cl)+32)
cn=m.T0[cm].(func(*base.Module,int32,int32,int32,int32)int32)(m,a0,c,b+12,b+80)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
cp= *_i32(a,uint32(l0)+272)
a1= *_i32(a,uint32(cp+n))
a2=0
cq= *_i32(a,uint32(b)+20)
a3=int32(*_i16(a,uint32(b)+16))
if a3<a2{goto af
}
X=a3>>5
ag:cr=Fn35558(m,d,f,a1,b+12,a2,X)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
ct= *_i32(a,uint32(c))
cu= *_i32(a,uint32(ct)+4)
m.T0[cu].(func(*base.Module,int32))(m,c)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
cw=Fn35521(m,b+12)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
q=f
C=X
Y=a1
goto g
s:O=int32(*_i16(a,uint32(d)+4))
aH=O>>5
P= *_i32(a,uint32(aG))
if base.B2i32(0<=e)==0{goto ah
}
aI= *_i32(a,uint32(d)+8)
if O<0{goto ai
}
Q=aH
aj:if e<Q{goto ak
}
aJ=Q
al:aK=aI
o=aJ
am:if O<0{goto an
}
aL=aH
ao:R=aL-o
y= -1
if P==0{f=y
goto f
}
if x==0{f=y
goto f
}
z=int32(*_i16(a,uint32(d)+4))
if z&1!=0{f=y
goto f
}
if P<0{goto ap
}
aq:bY= *_i32(a,uint32(d)+16)
if z&2!=0{goto ar
}
S=bY
as:bZ= *_i32(a,uint32(d)+8)
if z<0{goto at
}
A=z>>5
au:if o<A{goto av
}
aN=A
aw:aO=0
if aO<=o{goto ax
}
T=aO
ay:aP=A-T
if R<aP{goto az
}
aQ=aP
aA:aR=0
if aR<=R{goto aB
}
aS=aR
aC:aT=Fn35764(m,S+T<<1,aS,x+0,P)
a=m.M
if aT!=0{goto aD
}
aU= -1
aE:f=aU
f:if e<=f{goto ad
}
b0= *_i32(a,uint32(l0)+268)
U=b0
goto t
ah:bW= *_i32(a,uint32(d)+8)
aK=bW
o=0
goto am
ai:Q=aI
goto aj
ak:aJ=e
goto al
an:aL=aK
goto ao
ap:aM=0
bX=int32(*_u16(a,uint32(x+aM)))
if bX==aM{f=y
goto f
}
goto aq
ar:S=d+6
goto as
at:A=bZ
goto au
av:aN=o
goto aw
ax:T=aN
goto ay
az:aQ=R
goto aA
aB:aS=aQ
goto aC
aD:aU=(aT-S)>>1
goto aE
aF: *_i32(a,uint32(B))=1
goto e
ae:be=float64(1.838821689216e+17)
if base.F64_gt(E,be)!=0{goto aG
}
bf=float64(-1.84303902528e+17)
if base.F64_lt(E,bf)!=0{goto aH
}
b8=Fn34592(m,E)
a=m.M
if b8!=0{goto aF
}
b9=int32(*_u8(a,uint32(c)+140))
ab=E
W=b9
j: *_f64(a,uint32(c)+128)=ab
ca=W&240|9
*_u8(a,uint32(c)+140)=uint8(ca)
base.MemoryFill(m,c+4,int32(0),int32(120))
cb=2
*_u8(a,uint32(c)+124)=uint8(cb)
goto e
aG:aX=int32(*_u8(a,uint32(c)+140))
if aX&16!=0{ab=be
W=aX
goto j
}
*_i32(a,uint32(B))=1
goto e
aH:aY=int32(*_u8(a,uint32(c)+140))
if aY&16!=0{ab=bf
W=aY
goto j
}
*_i32(a,uint32(B))=1
goto e
af:X=cq
goto ag
u:cH= *_i32(a,uint32(l3)+4)
r=cH
goto v
w:a9=r
goto x
y:Z=a9
goto z
A: *_i32(a,uint32(l3)+4)=Z
goto B
}
func Fn33689(m*base.Module,l0 int32,l1 int32){a:=m.M
var aE,c,q,aF,v,g,w,aG,aH,aI,x,T,y,z,aJ,aK int32
var aL,e,b,aM,A,aN,r,U,V,aO,W,d,X,h,aP,Y int32
var aQ,aR,aS,aT,aU,aV,Z,B,aW,C,aX,aa,aY,ab,D,aZ int32
var E,a0,ac,F,G,ad,ae,s,H,I,t,a1,af,ag,a2,i int32
var J,ah,K,L,ai,aj,N,O,ak,j,a3,al,am,an,k,a4 int32
var ao,a5,ap,a6,a7,aq,ar,as,l,at,au,av,a8,aw,ax,P int32
var Q,ay,f,n,a9,ba,az,bb,o,bc,p,bd,be,aA,bf,bg int32
var bh,bi,bj,bk,bl,bm,bn,u,bo,bp,bq,br,bs,bt,bu,aB int32
var R,bv,S,aC,bw,bx,by,aD int32
_,_,_=aU,br,bt
aE=m.G0
c=aE-80
m.G0=c
q= *_i32(a,uint32(l0)+20)
if q!=0{goto l
}
aD=c
m:m.G0=aD+80
return
l:aF= *_i32(a,uint32(q)+4)
if 0<aF{goto n
}
S=q
aC=c
o:bw= *_i32(a,uint32(S))
bx= *_i32(a,uint32(bw)+4)
m.T0[bx].(func(*base.Module,int32))(m,S)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
*_i32(a,uint32(l0)+20)=0
aD=aC
goto m
n:v=q
g=0
p:w=0
if g<w{x=w
goto d
}
aG= *_i32(a,uint32(v)+4)
if aG<=g{x=w
goto d
}
aH= *_i32(a,uint32(v)+12)
aI= *_i32(a,uint32(aH+g<<2))
x=aI
d:T= *_i32(a,uint32(l0)+20)
y=g+1
z=0
if y<z{e=z
goto e
}
aJ= *_i32(a,uint32(T)+4)
if aJ<=y{e=z
goto e
}
aK= *_i32(a,uint32(T)+12)
aL= *_i32(a,uint32(aK+y<<2))
e=aL
e: *_i32(a,uint32(c)+12)=x
b=c+16
aM=8
*_u16(a,uint32(b)+4)=uint16(aM)
*_i32(a,uint32(b))=26254004
A= *_i32(a,uint32(c+12))
if A==0{goto q
}
r=Fn35766(m,A)
a=m.M
U=int32(*_u16(a,uint32(b)+4))
if r<=1023{goto r
}
*_i32(a,uint32(b)+8)=r
V=U| -32
s: *_i32(a,uint32(b)+16)=A
*_u16(a,uint32(b)+4)=uint16(V)
*_i32(a,uint32(b)+12)=r+1
t:aO= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+8)=aO
W=m.G0
d=W+ -64
m.G0=d
X= *_i32(a,uint32(l0)+8)
if X==0{goto u
}
Y=X
v:aQ=2
*_u16(a,uint32(d)+4)=uint16(aQ)
*_i32(a,uint32(d))=26254004
aR=int32(*_u8(a,uint32(l0)+4))
if aR!=0{goto w
}
ab=int32(*_u16(a,uint32(b)+4))
D=base.I32_extend16_s(ab)
if ab&17!=0{E=0
goto f
}
if D&2!=0{E=c+22
goto f
}
aZ= *_i32(a,uint32(b)+16)
E=aZ
f:a0= *_i32(a,uint32(b)+8)
if D<0{goto x
}
ac=D>>5
y:F=ac
G=Y
ad=E
z:if 0<F{goto A
}
f=G
B:n= *_i32(a,uint32(l0)+28)
a9= *_i32(a,uint32(l1))
if 0<a9{goto C
}
az= *_i32(a,uint32(f))
if az==0{goto D
}
bb=int32(*_u8(a,uint32(f)+10))
if bb==0{goto E
}
u=az
F:bo= *_i32(a,uint32(u)+16)
if bo!=0{goto G
}
Fn35878(m,u,e,l1)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
b:br=Fn35521(m,d)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
H:m.G0=d- -64
bt=Fn35521(m,b)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
aB=g+2
R= *_i32(a,uint32(l0)+20)
bv= *_i32(a,uint32(R)+4)
if aB<bv{v=R
g=aB
goto p
}
S=R
aC=c
goto o
q:aN=2
*_u16(a,uint32(b)+4)=uint16(aN)
goto t
r:V=U&31|r<<5
goto s
u: *_i32(a,uint32(l0)+12)=512
h=Fn34278(m,6144)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
*_i32(a,uint32(l0)+8)=h
if h==0{goto I
}
*_i32(a,uint32(h)+8)=0
*_i64(a,uint32(h))=0
*_i32(a,uint32(l0)+16)=1
Y=h
goto v
a:return
I: *_i32(a,uint32(l1))=7
goto H
w:aS=Fn35528(m,d,b)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aU=Fn35575(m,aS)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
Z=int32(*_u16(a,uint32(d)+4))
B=base.I32_extend16_s(Z)
if Z&17!=0{C=0
goto g
}
if B&2!=0{C=W+ -58
goto g
}
aW= *_i32(a,uint32(d)+16)
C=aW
g:aX= *_i32(a,uint32(d)+8)
if B<0{goto J
}
aa=B>>5
K:aY= *_i32(a,uint32(l0)+8)
F=aa
G=aY
ad=C
goto z
J:aa=aX
goto K
x:ac=a0
goto y
A:ae=F
s=G
H=ad
L:I=int32(*_u16(a,uint32(H)))
t=0
a1= *_i32(a,uint32(l1))
if t<a1{P=t
goto c
}
af=0
ag=int32(*_u16(a,uint32(s)+6))
if ag==af{N=t
O=af
goto h
}
a2= *_i32(a,uint32(l0)+8)
J=ag
K=t
i=J
ah=K
M:L=a2+i&65535*12
ai=int32(*_u16(a,uint32(L)+4))
if ai==I{P=L
goto c
}
if uint32(I)<uint32(ai){N=ah
O=i
goto h
}
aj=int32(*_u16(a,uint32(L)+8))
if aj!=0{J=aj
K=i
i=J
ah=K
goto M
}
N=i
O=0
h:ak= *_i32(a,uint32(l0)+8)
j= *_i32(a,uint32(l0)+16)
a3= *_i32(a,uint32(l0)+12)
if j!=a3{goto N
}
if j!=65535{goto O
}
P: *_i32(a,uint32(l1))=7
Q=0
Q:ay=ae-1
if ay!=0{ae=ay
s=Q
H=H+2
goto L
}
f=Q
goto B
c:Q=P
goto Q
i:l=as+ar*12
at=0
*_i32(a,uint32(l)+8)=at
*_i64(a,uint32(l))=0
*_u16(a,uint32(l)+8)=uint16(O)
*_u16(a,uint32(l)+4)=uint16(I)
au=N&65535
if au==at{goto R
}
a8= *_i32(a,uint32(l0)+8)
aw= *_i32(a,uint32(l0)+16)
*_u16(a,uint32(a8+au*12)+8)=uint16(aw)
ax=aw
S: *_i32(a,uint32(l0)+16)=ax+1
P=l
goto c
N:aq=s
ar=j
as=ak
goto i
T:ao= *_i32(a,uint32(l0)+8)
a5= *_i32(a,uint32(l0)+16)
ap=a5*12
if ap!=0{goto U
}
V:Fn34280(m,ao)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
*_i32(a,uint32(l0)+12)=an
*_i32(a,uint32(l0)+8)=k
a7= *_i32(a,uint32(l0)+16)
aq=k+(s-ak)
ar=a7
as=k
goto i
O:al=64535
if al<=j{goto W
}
am=j
X:an=am+1000
k=Fn34278(m,an*12)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if k!=0{goto T
}
goto P
W:am=al
goto X
U:base.MemoryCopy(m,k,ao,ap)
goto V
R:av= *_i32(a,uint32(l0)+16)
*_u16(a,uint32(aq)+6)=uint16(av)
ax=av
goto S
C:if n==0{goto b
}
m.T0[n].(func(*base.Module,int32))(m,e)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
goto b
D: *_i32(a,uint32(f))=e
goto b
E:o=Fn34278(m,24)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if o!=0{goto Y
}
bh= *_i32(a,uint32(l1))
if 0<bh{goto j
}
*_i32(a,uint32(l1))=7
j:if n!=0{goto Z
}
aa:if o==0{goto b
}
bj= *_i32(a,uint32(o))
bk= *_i32(a,uint32(bj)+4)
m.T0[bk].(func(*base.Module,int32))(m,o)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
goto b
k:bn=1
*_u8(a,uint32(f)+10)=uint8(bn)
*_i32(a,uint32(f))=p
u=p
goto F
ab:Fn35878(m,p,aA,l1)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
goto k
Y:p=Fn35871(m,o,n,0,1,l1)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
be= *_i32(a,uint32(l1))
if 0<be{goto j
}
aA= *_i32(a,uint32(f))
bf= *_i32(a,uint32(p)+16)
if bf==0{goto ab
}
Fn35879(m,p,aA,l1)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
goto k
Z:m.T0[n].(func(*base.Module,int32))(m,e)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
goto aa
G:Fn35879(m,u,e,l1)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
goto b
goto b
}
func Fn34079(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var aa,ab,ac,ad,ae,af,ag,ah,B,ai,aj,ak,al,am,an,C int32
var g,ao,D,ap,aq,ar,as,at,h,i,au,j,E,av,c,k int32
var aw,b,ax,ay,l,F,az,aA,G,aB,n,H,aC,aD,aE,aF int32
var I,o,p,J,aG,aH,aI,aJ,K,q,r,L,aK,aL,aM,aN int32
var aO,e,N,O,aP,aQ,aR,aS,aT,aU,aV,aW,P,s,aX,aY int32
var Q,t,aZ,a0,a1,R,a2,a3,f,u,a4,a5,a6,a7,S,a8 int32
var a9,ba,bb,T,bc,bd,U,be,bf,bg,bh,bi,bj,bk,v,bl int32
var w,bm,bn,x,V,y,W,z,X,d,Y,bo,bp,bq,br,bs int32
var bt,Z,bu,A,bv,bw,bx,by,bz,bA int32
aa=m.G0
ab=m.G4
if aa-ab<65536{goto i
}
ac=m.G0
m.G0=ac-32
ad= *_i32(a,uint32(l2)+8)
ae= *_i32(a,uint32(l2)+12)
Fn35368(m,0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *(*int32)(unsafe.Add(a,_consts[220]))
ah= *(*int32)(unsafe.Add(a,_consts[221]))
Fn37808(m,ah)
a=m.M
B=base.B2i32(l1==ag)
if B==0{goto j
}
k:al= *_i32(a,uint32(l0)+76)
if al==0{goto c
}
am= *_i32(a,uint32(l2)+8)
an= *_i32(a,uint32(l2)+12)
if an<=am{goto c
}
C=ae-ad
g=1
l:ao= *_i32(a,uint32(l0)+76)
D=ao+4
ap= *_i32(a,uint32(l2)+8)
aq= *_i32(a,uint32(l1))
ar= *_i32(a,uint32(aq)+40)
as=m.T0[ar].(func(*base.Module,int32,int32)int32)(m,l1,ap)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
h=D+as&255<<2
i= *_i32(a,uint32(h)+12)
au= *_i32(a,uint32(h)+16)
if i<au{goto m
}
n:bp= *_i32(a,uint32(l2)+8)
bq= *_i32(a,uint32(l1))
br= *_i32(a,uint32(bq)+40)
bs=m.T0[br].(func(*base.Module,int32,int32)int32)(m,l1,bp)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if uint32(bs)<65536{goto o
}
Z=2
p:bu= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(l2)+8)=Z+bu
A=1
d:if A==0{goto c
}
bv= *_i32(a,uint32(l2)+8)
bw= *_i32(a,uint32(l2)+12)
if bw<=bv{goto c
}
if base.B2i32(uint32(C<<4)<uint32(g))&base.B2i32(uint32(C)<268435456)==0{g=g+1
goto l
}
c:if B==0{goto q
}
e:bA=m.G0
m.G0=bA+32
return
i:base.Wasm_trap_unreachable()
for{}
a:return
j:Fn35368(m,28249468)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
Fn35368(m,0)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[220]))=l1
ak= *(*int32)(unsafe.Add(a,_consts[221]))
Fn37808(m,ak)
a=m.M
goto k
r:A=0
goto d
s:A=1
goto d
m:j=i<<2
E=i
t:av= *_i32(a,uint32(D)+8)
c= *_i32(a,uint32(av+j))
k=0
aw=m.G0
b=aw-16
m.G0=b
ax= *_i32(a,uint32(c)+84)
if ax==k{goto f
}
ay= *_i32(a,uint32(c)+88)
if ay<=0{goto f
}
l=k
F=k
u:az= *_i32(a,uint32(c)+84)
aA= *_i32(a,uint32(az+l))
*_i64(a,uint32(aA)+84)= -1
G=F+1
aB= *_i32(a,uint32(c)+88)
if G<aB{l=l+4
F=G
goto u
}
f:n= *_i32(a,uint32(l2))
H=n-1
if 0<n{goto v
}
o=H
w:p= *_i32(a,uint32(l2)+8)
J=p-1
if 0<p{goto x
}
q=J
y: *_i32(a,uint32(b)+12)=q
r= *_i32(a,uint32(c)+4)
if r!=0{goto z
}
e=q
A:N=0
O=1
if e<N{s=O
goto g
}
aP= *_i32(a,uint32(l1))
aQ= *_i32(a,uint32(aP)+32)
aR=m.T0[aQ].(func(*base.Module,int32)int32)(m,l1)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if aR<=e{s=O
goto g
}
aT= *_i32(a,uint32(l1))
aU= *_i32(a,uint32(aT)+40)
aV=m.T0[aU].(func(*base.Module,int32,int32)int32)(m,l1,e)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if uint32(aV)<65536{goto B
}
P=2
C:s=P
g:aX=int32(*_u8(a,uint32(c)+100))
if aX&1!=0{goto D
}
E:Q= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(b)+12)=Q
t= *_i32(a,uint32(c)+8)
if t!=0{goto F
}
f=Q
G:u= *_i32(a,uint32(c)+12)
if u!=0{goto H
}
I:a9=int32(*_u8(a,uint32(c)+100))
if a9&2==0{goto h
}
ba= *_i32(a,uint32(b)+12)
bb= *_i32(a,uint32(l2)+4)
if ba!=bb{d=0
goto b
}
if l3==0{goto h
}
d=1
b:m.G0=b+16
switch d-1{case 0:goto r
case 1:goto s
default:}
Y=E+1
bo= *_i32(a,uint32(h+12)+4)
if Y<bo{j=j+4
E=Y
goto t
}
goto n
v:aC= *_i32(a,uint32(l1))
aD= *_i32(a,uint32(aC)+40)
aE=m.T0[aD].(func(*base.Module,int32,int32)int32)(m,l1,H)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if uint32(aE)<65536{goto J
}
I= -2
K:o=I+n
goto w
J:I= -1
goto K
x:aG= *_i32(a,uint32(l1))
aH= *_i32(a,uint32(aG)+40)
aI=m.T0[aH].(func(*base.Module,int32,int32)int32)(m,l1,J)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if uint32(aI)<65536{goto L
}
K= -2
M:q=K+p
goto y
L:K= -1
goto M
z:L=0
aK= *_i32(a,uint32(r))
aL= *_i32(a,uint32(aK)+28)
aM=m.T0[aL].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,r,l1,b+12,o,L)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if aM!=2{d=L
goto b
}
aO= *_i32(a,uint32(b)+12)
e=aO
goto A
B:P=1
goto C
D:aY= *_i32(a,uint32(b)+12)
if aY!=o{d=N
goto b
}
goto E
F:aZ= *_i32(a,uint32(l2)+12)
a0= *_i32(a,uint32(t))
a1= *_i32(a,uint32(a0)+28)
R=m.T0[a1].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,t,l1,b+12,aZ,l3)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if R!=2{d=R
goto b
}
a3= *_i32(a,uint32(b)+12)
f=a3
goto G
H:if l3==0{goto N
}
a4= *_i32(a,uint32(l2)+12)
if f==a4{d=1
goto b
}
N:a5= *_i32(a,uint32(l2)+4)
a6= *_i32(a,uint32(u))
a7= *_i32(a,uint32(a6)+28)
S=m.T0[a7].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,u,l1,b+12,a5,l3)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if S!=2{d=S
goto b
}
goto I
h:T= *_i32(a,uint32(c)+16)
bc= *_i32(a,uint32(T))
bd= *_i32(a,uint32(bc)+20)
U=m.T0[bd].(func(*base.Module,int32)int32)(m,T)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
bf= *_i32(a,uint32(l2)+8)
bg= *_i32(a,uint32(U))
bh= *_i32(a,uint32(bg)+8)
bi=m.T0[bh].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,U,l1,bf,f,b+8)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
bk= *_i32(a,uint32(l2)+8)
v=bi+(bk-f)
bl= *_i32(a,uint32(l2)+12)
w=v+bl
*_i32(a,uint32(l2)+12)=w
bm= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(l2)+4)=bm+v
bn= *_i32(a,uint32(b)+12)
x=v+bn
*_i32(a,uint32(b)+12)=x
V=e+s
if x<w{goto O
}
y=w
P:W= *_i32(a,uint32(b)+8)
if y<W{goto Q
}
z=W
R:if z<V{goto S
}
X=z
T: *_i32(a,uint32(l2)+8)=X
d=2
goto b
O:y=x
goto P
Q:z=y
goto R
S:X=V
goto T
o:Z=1
goto p
q:Fn35368(m,0)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[220]))=0
by= *(*int32)(unsafe.Add(a,_consts[221]))
Fn37808(m,by)
a=m.M
bz= *(*int32)(unsafe.Add(a,_consts[222]))
Fn37808(m,bz)
a=m.M
goto e
goto e
}
func Fn35047(m*base.Module,l0 int32,l1 int32){a:=m.M
var az,c,T,aA,B,d,C,U,V,v,W,b,f,q,X,D int32
var Y,r,Z,aB,E,w,n,aa,ab,aC,ac,aD,ad,aE,aF,aG int32
var ae,aH,af,F,ag,aI,G,ah,H,aJ,ai,aj,I,o,aK,J int32
var ak,s,aL,x,aM,K,al,aN,aO,L,am,aP,aQ,N,an,aR int32
var O,P,e,h,ao,t,p,ap,aq,ar,as,at,y,z,aS,au int32
var Q,av,aT,aU,u,R,S,aw,A,aV,ax,aW,ay,aX,aY,g int32
var i,j,k,l int32
az=m.G0
c=az-32
m.G0=c
T= *_i32(a,uint32(l0)+16)
aA= *_i32(a,uint32(l0)+4)
B= *_i32(a,uint32(aA)+8)
d= *_i32(a,uint32(l0)+12)
C= *_i32(a,uint32(l0)+8)
U=28
V=int32(*_u16(a,uint32(l0)))
if uint32(U)<=uint32(V){goto h
}
v=V
i:if v!=0{goto j
}
k: *_u16(a,uint32(c)+4)=uint16(v)
W= *_i32(a,uint32(B)+80)
if uint32(d)<=uint32(C){j=C
k=T
l=W
goto a
}
b=C
f=T
q=W
l:X= *_i32(a,uint32(l0)+20)
if uint32(f)<uint32(X){goto m
}
*_i32(a,uint32(l1))=15
j=b
k=f
l=q
a: *_i32(a,uint32(l0)+16)=k
*_i32(a,uint32(B)+80)=l
*_i32(a,uint32(l0)+8)=j
m.G0=c+32
return
h:v=U
goto i
j:base.MemoryCopy(m,c+4,l0,v)
goto k
n:j=g
k=i
l=h
goto a
d:if h==0{goto o
}
if uint32(d)<=uint32(e){g=e
i=f
goto b
}
y=d-e
if y<2{Q=y
goto e
}
z=1
p:aS=int32(*_u8(a,uint32(z+e)))
if aS==27{goto q
}
au=z+1
if y!=au{z=au
goto p
}
Q=y
e:av= *_i32(a,uint32(c)+8)
aT= *_i32(a,uint32(av)+24)
aU= *_i32(a,uint32(B+h<<2))
*_i32(a,uint32(av)+24)=aU
*_i32(a,uint32(c)+20)=f
*_i32(a,uint32(c)+12)=e
*_i32(a,uint32(c)+16)=Q+e
Fn35159(m,c+4,l1)
a=m.M
u= *_i32(a,uint32(c)+8)
*_i32(a,uint32(u)+24)=aT
R= *_i32(a,uint32(c)+20)
S= *_i32(a,uint32(c)+12)
aw= *_i32(a,uint32(l1))
if aw<=0{g=S
i=R
goto b
}
if aw!=15{j=S
k=R
l=h
goto a
}
A=int32(*_i8(a,uint32(u)+65))
if 0<A{goto r
}
ay=A
s:aX= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(aX)+65)=uint8(ay)
aY=0
*_u8(a,uint32(u)+65)=uint8(aY)
j=S
k=R
l=h
goto a
m:D= *_i32(a,uint32(l0)+4)
Y=D+37
r=int32(*_i8(a,uint32(D)+36))
if 0<r{goto t
}
Z=b
u:aB=int32(*_u8(a,uint32(Z)))
if aB!=27{e=b
h=q
goto d
}
E=26228401
w=0
v:n=0
aa=27
w:ab=aa&255
if n<r{goto x
}
ac=n+(b-r)
if uint32(d)<=uint32(ac){goto y
}
aD=int32(*_i8(a,uint32(ac)))
if aD!=ab{goto c
}
z:ad=int32(*_u8(a,uint32(n+E)))
if ad!=0{n=n+1
aa=ad
goto w
}
aE= *_i32(a,uint32(l1))
if aE==11{goto f
}
aF=Fn37997(m,w*5+26228400)
a=m.M
aG=0
*_u8(a,uint32(D)+36)=uint8(aG)
e=b+(aF-r)
h=w
goto d
t:Z=Y
goto u
f:if uint32(d)<=uint32(b){goto A
}
af=(d-b)&3
if af==0{goto B
}
F=b
ag=af
C:aI=int32(*_u8(a,uint32(F)))
G= *_i32(a,uint32(l0)+4)
ah=int32(*_i8(a,uint32(G)+36))
H=1
aJ=ah+H
*_u8(a,uint32(G)+36)=uint8(aJ)
*_u8(a,uint32(G+ah+37))=uint8(aI)
ai=F+H
aj=ag-H
if aj!=0{F=ai
ag=aj
goto C
}
I=ai
D:if 4294967292<uint32(b-d){P=I
goto g
}
o=I
E:aK=int32(*_u8(a,uint32(o)))
J= *_i32(a,uint32(l0)+4)
ak=int32(*_i8(a,uint32(J)+36))
s=1
aL=ak+s
*_u8(a,uint32(J)+36)=uint8(aL)
x=37
*_u8(a,uint32(J+ak+x))=uint8(aK)
aM=int32(*_u8(a,uint32(o+s)))
K= *_i32(a,uint32(l0)+4)
al=int32(*_i8(a,uint32(K)+36))
aN=al+s
*_u8(a,uint32(K)+36)=uint8(aN)
*_u8(a,uint32(K+al+x))=uint8(aM)
aO=int32(*_u8(a,uint32(o+2)))
L= *_i32(a,uint32(l0)+4)
am=int32(*_i8(a,uint32(L)+36))
aP=am+s
*_u8(a,uint32(L)+36)=uint8(aP)
*_u8(a,uint32(L+am+x))=uint8(aO)
aQ=int32(*_u8(a,uint32(o+3)))
N= *_i32(a,uint32(l0)+4)
an=int32(*_i8(a,uint32(N)+36))
aR=an+s
*_u8(a,uint32(N)+36)=uint8(aR)
*_u8(a,uint32(N+an+x))=uint8(aQ)
O=o+4
if O!=d{o=O
goto E
}
P=O
g: *_i32(a,uint32(l1))=0
j=P
k=f
l=q
goto a
F:aH= *_i32(a,uint32(l1))
if aH==11{goto f
}
*_i32(a,uint32(l1))=12
j=b+base.B2i32(r==0)
k=f
l=q
goto a
c:ae=w+1
if ae!=20{E=E+5
w=ae
goto v
}
goto F
x:aC=int32(*_u8(a,uint32(n+Y)))
if aC!=ab{goto c
}
goto z
y: *_i32(a,uint32(l1))=11
goto c
A:P=b
goto g
B:I=b
goto D
b:if uint32(g)<uint32(d){b=g
f=i
q=h
goto l
}
goto n
G: *_i32(a,uint32(l1))=15
g=t
i=p
goto b
o:if uint32(d)<=uint32(e){g=e
i=f
goto b
}
ao=d-e
t=e
p=f
H:ap=int32(*_u8(a,uint32(t)))
if ap==27{g=t
i=p
goto b
}
if uint32(X)<=uint32(p){goto G
}
*_u16(a,uint32(p))=uint16(ap)
aq=p+2
ar=1
as=t+ar
at=ao-ar
if at!=0{ao=at
t=as
p=aq
goto H
}
g=as
i=aq
goto b
q:Q=z
goto e
r:if A!=0{goto I
}
J:aW=int32(*_u8(a,uint32(u)+65))
ay=aW
goto s
I:aV= *_i32(a,uint32(l0)+4)
ax=116
base.MemoryCopy(m,aV+ax,u+ax,A)
goto J
}
func Fn35311(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var y,z,A,h,i,B,e,C,D,E,b,F,n,f,o,j int32
var k,p,c,g,q,r,s,t,l,u,v,d,w,x,G,H int32
var I int32
y=m.G0
z=m.G4
if y-z<65536{goto c
}
A=m.G0
h=A-16
m.G0=h
i=0
*_i32(a,uint32(l0)+52)=i
*_i32(a,uint32(l0)+4)=40
*_u16(a,uint32(l0)+8)=uint16(i)
*_i32(a,uint32(l0))=l0+9
B= *_i32(a,uint32(l2))
if B<=i{goto d
}
e:m.G0=h+16
return
c:base.Wasm_trap_unreachable()
for{}
d:e=h+8
*_i32(a,uint32(e)+4)=l0
*_i32(a,uint32(e))=25895284
C= *_i32(a,uint32(l2))
if 0<C{goto b
}
if l1==0{goto f
}
b=l1
g:F=Fn37997(m,b)
a=m.M
n=Fn37984(m,b,95,F+1)
a=m.M
if n!=0{goto h
}
f=0
i:if f<=0{goto b
}
o=0
if b==o{goto j
}
j=b
k=9155382
p=4
k:c=int32(*_u8(a,uint32(k)))
g=int32(*_u8(a,uint32(j)))
if g==0{goto l
}
if c&255==0{goto m
}
if uint32((g-65)&255)<26{goto n
}
r=g
o:if uint32((c-65)&255)<26{goto p
}
s=c
q:t=r-s&255
if t!=0{v=t
goto r
}
l=1
u=p-l
if u!=0{j=j+l
k=k+l
p=u
goto k
}
v=0
r:d=v
a:if d!=0{goto s
}
w=3
t:if d!=0{goto u
}
x=f-3
v:G= *_i32(a,uint32(e))
H= *_i32(a,uint32(G)+8)
m.T0[H].(func(*base.Module,int32,int32,int32))(m,e,b+w,x)
a=m.M
I=m.ExcPending
if I!=0{goto w
}
b:goto e
f:D=Fn34392(m)
a=m.M
E=m.ExcPending
if E==0{b=D
goto g
}
w:return
h:f=n-b
goto i
j:d= -1
goto a
l:if c&255!=0{goto x
}
q=0
y:d=q
goto a
x:q= -1
goto y
m:d=1
goto a
n:r=g|32
goto o
p:s=c|32
goto q
s:w=o
goto t
u:x=f
goto v
}
func Fn36723(m*base.Module,l0 int32)int32{a:=m.M
var aS,f,r,X,Y,s,Z,k,aT,aa,aU,D,t,ab,E,aV int32
var ac,ad,ae,af,u,ag,l,aW,ah,aX,F,d,b,aY,c,v int32
var G,ai,g,aZ,a0,aj,a1,a2,h,H,i,a3,a4,ak,a5,a6 int32
var a7,a8,n,w,al,a9,I,x,o,am,an,J,ao,ba,bb,K int32
var y,z,ap,bc,aq,ar,bd,A,be,L,N,j,as,O,bf,at int32
var bg,bh,bi,B,bj,bk,bl,bm,bn,bo,au,av,P,aw,bp,p int32
var bq,ax,br,bs,bt,ay,Q,bu,az,bv,bw,bx,aA,R,by,C int32
var q,S,aB,aC,aD,bz,aE,aF,aG,aH,aI,T,aJ,aK,aL,aM int32
var bA,aN,U,aO,e,aP,bB,bC,bD,V,W,aQ,aR int32
_,_,_=a3,a5,be
aS=m.G0
f=aS-16
m.G0=f
r= -1
X=l0+900
Y= *_i32(a,uint32(l0)+808)
s= *_i32(a,uint32(l0)+804)
if Y<=s{D=r
goto e
}
Z= *_i32(a,uint32(l0)+792)
k=0
n:aT=int32(*_u8(a,uint32(k+(Z+s))))
if aT!=0{goto o
}
Fn36742(m,X)
a=m.M
aU= *_i32(a,uint32(l0)+804)
Fn36747(m,X,Z+aU,k)
a=m.M
*_i32(a,uint32(l0)+804)=k+s+1
D=0
e:if D==0{goto p
}
aR=r
q:m.G0=f+16
return aR
o:aa=k+1
if Y-s!=aa{k=aa
goto n
}
D=r
goto e
p:t=f+4
ab=256
E=Fn38022(m,ab)
a=m.M
*_i32(a,uint32(t))=E
if E==0{goto r
}
aV=0
*_u8(a,uint32(E))=uint8(aV)
ac=ab
s: *_i32(a,uint32(t)+4)=0
*_i32(a,uint32(t)+8)=ac
ad=f+4
ae= -1
af= *_i32(a,uint32(l0)+808)
u= *_i32(a,uint32(l0)+804)
if af<=u{F=ae
goto f
}
ag= *_i32(a,uint32(l0)+792)
l=0
t:aW=int32(*_u8(a,uint32(l+(ag+u))))
if aW!=0{goto u
}
Fn36742(m,ad)
a=m.M
aX= *_i32(a,uint32(l0)+804)
Fn36747(m,ad,ag+aX,l)
a=m.M
*_i32(a,uint32(l0)+804)=l+u+1
F=0
f:if F!=0{V=r
goto g
}
d= *_i32(a,uint32(l0)+900)
b= *_i32(a,uint32(f)+4)
aY=m.G0
c=aY-32
m.G0=c
v=l0+740
G=0
ai=v
v:g= *_i32(a,uint32(ai))
if g==0{goto w
}
aZ= *_i32(a,uint32(g)+4)
a0=Fn37990(m,aZ,d)
a=m.M
if a0!=0{G=g
ai=g
goto v
}
aj= *_i32(a,uint32(g))
if G!=0{goto x
}
*_i32(a,uint32(v))=aj
y:Fn38023(m,g)
a=m.M
w:a1=Fn37997(m,d)
a=m.M
a2=Fn37997(m,b)
a=m.M
h=Fn38022(m,a1+a2+14)
a=m.M
if h==0{goto z
}
H=h+12
*_i32(a,uint32(h)+4)=H
i=1
a3=Fn37985(m,H,d)
a=m.M
a4=Fn37997(m,d)
a=m.M
ak=H+a4+1
*_i32(a,uint32(h)+8)=ak
a5=Fn37985(m,ak,b)
a=m.M
a6= *_i32(a,uint32(v))
*_i32(a,uint32(h))=a6
*_i32(a,uint32(v))=h
a7=Fn37990(m,d,8855756)
a=m.M
if a7==0{goto A
}
bf=Fn37990(m,d,8575831)
a=m.M
if bf==0{goto B
}
bj=Fn37990(m,d,8740420)
a=m.M
if bj==0{goto C
}
bq=Fn37990(m,d,8407604)
a=m.M
if bq==0{goto D
}
bu=Fn37990(m,d,8421144)
a=m.M
if bu==0{goto E
}
by=Fn37990(m,d,8563456)
a=m.M
if by!=0{e=i
goto a
}
C=b
h:q=C+1
S=int32(*_i8(a,uint32(C)))
aB=S&255
if aB==32{C=q
goto h
}
if 4294967290<uint32(S-14){C=q
goto h
}
aC=1
switch aB-43{case 0:aD=aC
goto i
default:case 2:goto F
}
aE=q-1
aF=S
aG=aC
G:aH=0
aI=aF-48
if uint32(aI)<=9{goto H
}
U=aH
I:if aG!=0{goto J
}
aO=U
K: *_i32(a,uint32(l0)+860)=aO
e=i
a:m.G0=c+32
if e!=0{goto L
}
aP=0
Fn36713(m,l0,8402340,aP)
a=m.M
bB=m.ExcPending
if bB!=0{goto b
}
Fn36633(m,l0)
a=m.M
bC=m.ExcPending
if bC!=0{goto b
}
*_i32(a,uint32(l0)+260)=2
Fn36594(m,l0,1)
a=m.M
bD=m.ExcPending
if bD!=0{goto b
}
*_i32(a,uint32(l0)+256)=1
V=aP
g:W=f+4
aQ= *_i32(a,uint32(W))
if aQ!=26626304{goto M
}
N: *_i64(a,uint32(W)+4)=0
*_i32(a,uint32(W))=26626304
aR=V
goto q
r: *_i32(a,uint32(t))=26626304
ac=0
goto s
u:ah=l+1
if af-u!=ah{l=ah
goto t
}
F=ae
goto f
x: *_i32(a,uint32(G))=aj
goto y
z:e=0
goto a
A:a8=m.G0
n=a8+ -64
m.G0=n
w= -1
if b==0{j=w
goto c
}
al=int32(*_u8(a,uint32(b)))
if al==0{j=w
goto c
}
a9=Fn37997(m,b)
a=m.M
if 63<uint32(a9){j=w
goto c
}
I=b+1
x=n
o=al
O:am=o&255
if base.B2i32(uint32(am-48)<10)|base.B2i32(uint32(am|32-97)<26)!=0{goto P
}
J=x
Q:ao=int32(*_u8(a,uint32(I)))
if ao!=0{I=I+1
x=J
o=ao
goto O
}
ba=0
*_u8(a,uint32(J))=uint8(ba)
bb=int32(*_i8(a,uint32(n)))
K=27960256
y=27959616
R:z=y+(K-y)>>4<<3
ap= *_i32(a,uint32(z))
bc=int32(*_i8(a,uint32(ap)))
aq=bb-bc
if aq!=0{A=aq
goto j
}
ar=Fn37990(m,n,ap)
a=m.M
if ar!=0{A=ar
goto j
}
bd= *_i32(a,uint32(z)+4)
j=bd
c:m.G0=n- -64
as=0
if as<j{goto S
}
O=as
T: *(*int32)(unsafe.Add(a,_consts[223]))=O
*_i32(a,uint32(l0)+744)=O
e=i
goto a
P:if uint32((o-65)&255)<26{goto U
}
an=o
V: *_u8(a,uint32(x))=uint8(an)
J=x+1
goto Q
U:an=o|32
goto V
W:j=w
goto c
j:be=base.B2i32(A<0)
if A<0{goto X
}
L=K
Y:if A<0{goto Z
}
N=z+8
aa:if uint32(N)<=uint32(L){K=L
y=N
goto R
}
goto W
X:L=z-8
goto Y
Z:N=y
goto aa
S:O=j
goto T
B:at=0
bg=int32(*_u8(a,uint32(b)))
if bg!=111{B=at
goto k
}
bh=int32(*_u8(a,uint32(b)+1))
if bh!=110{B=at
goto k
}
bi=int32(*_u8(a,uint32(b)+2))
B=base.B2i32(bi==0)
k: *_u8(a,uint32(l0)+748)=uint8(B)
*(*uint8)(unsafe.Add(a,_consts[224]))=uint8(B)
e=i
goto a
C: *_i32(a,uint32(c))=c+28
*_i32(a,uint32(c)+4)=c+24
*_i32(a,uint32(c)+8)=c+20
bk=Fn37960(m,b,9095149,c)
a=m.M
bl=m.ExcPending
if bl!=0{goto b
}
switch bk-1{case 0:goto ab
case 1:goto ac
case 2:goto ad
default:p=0
}
d: *_i32(a,uint32(l0)+628)=p
e=1
goto a
ab:bp= *_i32(a,uint32(c)+28)
p=bp*10000
goto d
ac:av= *_i32(a,uint32(c)+24)
P= *_i32(a,uint32(c)+28)
if 10<=P{goto ae
}
aw=100
p=(av+P*aw)*aw
goto d
ad:bm= *_i32(a,uint32(c)+20)
bn= *_i32(a,uint32(c)+24)
bo= *_i32(a,uint32(c)+28)
au=100
p=bm+(bn+bo*au)*au
goto d
b:return 0
ae:p=av+P*10000
goto d
D:ax=2
br=int32(*_u8(a,uint32(b)))
if br!=111{Q=ax
goto l
}
bs=int32(*_u8(a,uint32(b)+1))
if bs!=110{Q=ax
goto l
}
bt=int32(*_u8(a,uint32(b)+2))
if bt!=0{goto af
}
ay=1
ag:Q=ay
l: *_i32(a,uint32(l0)+752)=Q
e=i
goto a
af:ay=2
goto ag
E:az=2
bv=int32(*_u8(a,uint32(b)))
if bv!=111{R=az
goto m
}
bw=int32(*_u8(a,uint32(b)+1))
if bw!=110{R=az
goto m
}
bx=int32(*_u8(a,uint32(b)+2))
if bx!=0{goto ah
}
aA=1
ai:R=aA
m: *_i32(a,uint32(l0)+756)=R
e=i
goto a
ah:aA=2
goto ai
i:bz=int32(*_i8(a,uint32(q)))
aE=q
aF=bz
aG=aD
goto G
F:aD=0
goto i
H:T=aE+1
aJ=aI
aK=aH
aj:aL=10
aM=aK*aL-aJ
bA=int32(*_i8(a,uint32(T)))
aN=bA-48
if uint32(aN)<uint32(aL){T=T+1
aJ=aN
aK=aM
goto aj
}
U=aM
goto I
J:aO=0-U
goto K
L:V=0
goto g
M:Fn38023(m,aQ)
a=m.M
goto N
}
func Fn36982(m*base.Module,l0 int32,l1 int32){a:=m.M
var Z,b,k,q,l,D,r,aa,E,ab,F,ac,ad,G,H,I int32
var s,n,ae,J,t,K,u,af,L,ag,v,N,O,ah,P,ai int32
var Q,R,aj,S,T,e,U,V,ak,al,w,i,c,f,d,o int32
var x,W,am,y,g,j,z,A,X,p,B,Y,an,C int32
var h,ao,ap,aq,ar,as,at,au,av,aw,ax,ay,az,aA,aB,aC int64
Z=m.G0
b=Z-480
m.G0=b
k=l1
q= -64
for{l=b+288+q
D=int32(*_u8(a,uint32(k)))
r=4
aa=int32(uint32(D)>>(uint(r)%32))
*_u8(a,uint32(l+65))=uint8(aa)
E=15
ab=D&E
*_u8(a,uint32(l- -64))=uint8(ab)
F=int32(*_u8(a,uint32(k+1)))
ac=int32(uint32(F)>>(uint(r)%32))
*_u8(a,uint32(l+67))=uint8(ac)
ad=F&E
*_u8(a,uint32(l+66))=uint8(ad)
G=q+r
if G!=0{k=k+2
q=G
continue
}
break
break
}
H=0
I=H
s=H
for{n=b+288+s
ae=int32(*_u8(a,uint32(n)))
J=ae+I
t=8
K=J+t
u=240
af=J-K&u
*_u8(a,uint32(n))=uint8(af)
L=n+1
ag=int32(*_u8(a,uint32(L)))
v=4
N=ag+base.I32_extend8_s(K)>>(uint(v)%32)
O=N+t
ah=N-O&u
*_u8(a,uint32(L))=uint8(ah)
P=n+2
ai=int32(*_u8(a,uint32(P)))
Q=ai+base.I32_extend8_s(O)>>(uint(v)%32)
R=Q+t
aj=Q-R&u
*_u8(a,uint32(P))=uint8(aj)
S=base.I32_extend8_s(R)>>(uint(v)%32)
T=s+3
if T!=63{I=S
s=T
continue
}
break
break
}
h=0
*_i64(a,uint32(l0))=h
*_i64(a,uint32(l0)+8)=h
*_i64(a,uint32(l0)+16)=h
*_i64(a,uint32(l0)+24)=h
*_i64(a,uint32(l0)+32)=h
*_i64(a,uint32(l0+44))=h
e=l0+40
U=1
*_i32(a,uint32(e))=U
*_i64(a,uint32(l0+52))=h
*_i64(a,uint32(l0+60))=h
*_i64(a,uint32(l0+68))=h
V=76
*_i64(a,uint32(l0+V))=4294967296
ak=int32(*_u8(a,uint32(b)+351))
al=ak+S
*_u8(a,uint32(b)+351)=uint8(al)
base.MemoryFill(m,l0+84,int32(0),V)
w=l0+120
i=l0+80
c=b+208
f=b+168
d=b+248
o=U
x=0
for{W=b+8
am=int32(*_i8(a,uint32(b+288+o)))
Fn36983(m,W,x,am)
a=m.M
y=b+128
Fn36979(m,y,l0,W)
a=m.M
Fn36970(m,l0,y,d)
a=m.M
Fn36970(m,e,f,c)
a=m.M
Fn36970(m,i,c,d)
a=m.M
Fn36970(m,w,y,f)
a=m.M
if uint32(o)<62{o=o+2
x=x+1
continue
}
break
break
}
ao= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(b)+392)=ao
ap= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(b)+384)=ap
aq= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(b)+376)=aq
ar= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(b)+368)=ar
as= *_i64(a,uint32(l0))
*_i64(a,uint32(b)+360)=as
at= *_i64(a,uint32(e))
*_i64(a,uint32(b)+400)=at
au= *_i64(a,uint32(e)+8)
*_i64(a,uint32(b)+408)=au
av= *_i64(a,uint32(e)+16)
*_i64(a,uint32(b)+416)=av
aw= *_i64(a,uint32(e)+24)
*_i64(a,uint32(b)+424)=aw
ax= *_i64(a,uint32(e)+32)
*_i64(a,uint32(b)+432)=ax
ay= *_i64(a,uint32(i)+32)
*_i64(a,uint32(b)+472)=ay
az= *_i64(a,uint32(i)+24)
*_i64(a,uint32(b)+464)=az
aA= *_i64(a,uint32(i)+16)
*_i64(a,uint32(b)+456)=aA
aB= *_i64(a,uint32(i)+8)
*_i64(a,uint32(b)+448)=aB
aC= *_i64(a,uint32(i))
*_i64(a,uint32(b)+440)=aC
g=b+128
j=b+360
Fn36978(m,g,j)
a=m.M
Fn36970(m,j,g,d)
a=m.M
z=b+400
Fn36970(m,z,f,c)
a=m.M
A=b+440
Fn36970(m,A,c,d)
a=m.M
Fn36978(m,g,j)
a=m.M
Fn36970(m,j,g,d)
a=m.M
Fn36970(m,z,f,c)
a=m.M
Fn36970(m,A,c,d)
a=m.M
Fn36978(m,g,j)
a=m.M
Fn36970(m,j,g,d)
a=m.M
Fn36970(m,z,f,c)
a=m.M
Fn36970(m,A,c,d)
a=m.M
Fn36978(m,g,j)
a=m.M
Fn36970(m,l0,g,d)
a=m.M
Fn36970(m,e,f,c)
a=m.M
Fn36970(m,i,c,d)
a=m.M
Fn36970(m,w,g,f)
a=m.M
X=0
p=X
B=X
for{Y=b+8
an=int32(*_i8(a,uint32(b+288+p)))
Fn36983(m,Y,B,an)
a=m.M
C=b+128
Fn36979(m,C,l0,Y)
a=m.M
Fn36970(m,l0,C,d)
a=m.M
Fn36970(m,e,f,c)
a=m.M
Fn36970(m,i,c,d)
a=m.M
Fn36970(m,w,C,f)
a=m.M
if uint32(p)<62{p=p+2
B=B+1
continue
}
break
break
}
m.G0=b+480
return
}
func Fn37033(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var df,h,bz,bA,ad,dg,bB,bC,b,bD,ae,dh,aD,bE,aE,af int32
var bF,di,c,ag,dj,bG,dk,bH,bI,K,bJ,bK,N,bL,g,i int32
var O,bM,bN,bO,bP,ah,ai,bQ,bR,bS,bT,bU,bV,aF,L,aG int32
var bW,bX,bY,bZ,b0,b1,aH,aI,b2,b3,b4,b5,b6,b7,aJ,b8 int32
var b9,ca,U,V,cb,cc,dl,aK,cd,o,dm,ce,aj,cf,aL,aM int32
var dn,cg,ak,ch,aN,do,ci,aO,cj,aP,dp,al,aQ,aR,aS,ck int32
var cl,P,dq,W,cm,q,cn,dr,am,aT,co,ds,cp,aU,an,aV int32
var cq,dt,cr,aW,aX,cs,du,r,j,s,dv,X,ct,t,cu,dw int32
var ao,aY,cv,dx,cw,aZ,ap,a0,cx,dy,cy,a1,a2,cz,dz,k int32
var u,v,dA,a3,Y,cA,w,dB,aq,a4,cB,dC,cC,a5,ar,a6 int32
var cD,dD,cE,a7,a8,cF,dE,x,y,z,cG,d,Q,R,as,a9 int32
var cH,at,Z,ba,cI,cJ,dF,cK,p,dG,cL,au,cM,bb,bc,dH int32
var cN,av,cO,bd,dI,cP,be,cQ,bf,dJ,aw,bg,bh,bi,cR,cS int32
var S,dK,aa,cT,A,cU,dL,ax,bj,cV,dM,cW,bk,ay,bl,cX int32
var dN,cY,bm,bn,cZ,dO,B,l,C,dP,ab,c0,D,c1,dQ,az int32
var bo,c2,dR,c3,bp,aA,bq,c4,dS,c5,br,bs,c6,dT,n,E int32
var F,dU,bt,ac,c7,G,dV,aB,bu,c8,dW,c9,bv,aC,bw,da int32
var dX,db,bx,by,dc,dY,H,I,J,dd,e,T,dZ,f int32
var de,d0,d1 int64
df=m.G0
h=df-16
m.G0=h
bz=l1+l2
if uint32(bz)<=uint32(l1){b=l1
goto t
}
bA=l2
ad=l1
z:dg=int32(*_u8(a,uint32(ad)))
if dg==0{b=ad
goto t
}
bB=1
bC=bA-bB
if bC!=0{bA=bC
ad=ad+bB
goto z
}
b=bz
t:bD=b-l1
ae=Fn37982(m,l1,37,bD)
a=m.M
if ae==0{goto A
}
aD= -1
bE=ae+1
if uint32(b)<=uint32(bE){f=aD
goto c
}
aE=bE
B:af=int32(*_u8(a,uint32(aE)))
if uint32((af-48)&255)<10{goto o
}
if uint32((af&223-65)&255)<26{goto o
}
if uint32(af-45)<2{goto o
}
if af!=95{f=aD
goto c
}
o:bF=aE+1
if bF!=b{aE=bF
goto B
}
di=Fn37982(m,l1,58,ae-l1)
a=m.M
if di==0{f=aD
goto c
}
c=ae
C:de=0
*_i64(a,uint32(h)+8)=de
*_i64(a,uint32(h))=de
ag= -1
if uint32(c)<=uint32(l1){f=ag
goto c
}
dj=int32(*_u8(a,uint32(l1)))
if dj!=58{goto D
}
bG=l1+1
if uint32(c)<=uint32(bG){f=ag
goto c
}
dk=int32(*_u8(a,uint32(bG)))
if dk!=58{f=ag
goto c
}
bH=l1+2
bI=h
E:K=h+16
bJ=bH
bK=h
N=bI
bL=ag
F:g=bJ
i=bK
O=bL
G:if uint32(c)<=uint32(g){goto H
}
bM=int32(*_u8(a,uint32(g)))
switch bM-46{case 0:goto j
default:case 12:goto I
}
bN=base.I32_extend8_s(bM)
bO=bN-48
if 10<=uint32(bO){goto J
}
ah=bO
K:ai=c-g
if ai==1{U=ah
V=O
goto m
}
bQ=g+1
bR=int32(*_u8(a,uint32(bQ)))
switch bR-46{case 0:goto j
default:case 12:at=g
Z=ah
goto n
}
bS=base.I32_extend8_s(bR)
bT=bS-48
if 10<=uint32(bT){goto L
}
aF=bT
M:L= -1
if aF<0{f=L
goto c
}
aG=aF|ah<<4
if ai==2{U=aG
V=L
goto m
}
bW=g+2
bX=int32(*_u8(a,uint32(bW)))
switch bX-46{case 0:goto j
default:case 12:at=bQ
Z=aG
goto n
}
bY=base.I32_extend8_s(bX)
bZ=bY-48
if 10<=uint32(bZ){goto N
}
aH=bZ
O:if aH<0{f=L
goto c
}
aI=aH|aG<<4
if ai==3{U=aI
V=L
goto m
}
b2=g+3
b3=int32(*_u8(a,uint32(b2)))
switch b3-46{case 0:goto j
default:case 12:at=bW
Z=aI
goto n
}
b4=base.I32_extend8_s(b3)
b5=b4-48
if 10<=uint32(b5){goto P
}
aJ=b5
Q:if aJ<0{f=L
goto c
}
b8=4
b9=aJ|aI<<(uint(b8)%32)
if ai==b8{U=b9
V=L
goto m
}
ca=int32(*_u8(a,uint32(g+4)))
if ca==58{at=b2
Z=b9
goto n
}
if ca==46{goto j
}
f=L
c:m.G0=h+16
return f
u:f=0
goto c
R:p=0
if uint32(b)<=uint32(l1){e=p
goto a
}
if l1==0{e=p
goto a
}
if b==0{e=p
goto a
}
if h==0{e=p
goto a
}
dG=int32(*_u8(a,uint32(l1)))
cL=dG-48
au=cL&255
if 9<uint32(au){e=p
goto a
}
cM=1
bb=l1+cM
bc=b-l1
if bc==cM{bh=bb
bi=au
goto p
}
dH=int32(*_u8(a,uint32(bb)))
cN=(dH-48)&255
if 9<uint32(cN){aw=bb
bg=au
goto v
}
av=au*10+cN
if 255<uint32(av){e=p
goto a
}
cO=2
bd=l1+cO
if bc==cO{bh=bd
bi=av
goto p
}
dI=int32(*_u8(a,uint32(bd)))
cP=(dI-48)&255
if 9<uint32(cP){aw=bd
bg=av
goto v
}
be=av*10+cP
if 255<uint32(be){e=p
goto a
}
cQ=3
bf=l1+cQ
if bc==cQ{bh=bf
bi=be
goto p
}
dJ=int32(*_u8(a,uint32(bf)))
if uint32((dJ-48)&255)<10{e=p
goto a
}
aw=bf
bg=be
v:if uint32(cL&255)<=9{cR=aw
cS=bg
S=aw
goto w
}
e=p
a:T=e
k:if T==0{goto S
}
*_i64(a,uint32(l0))=0
*_i32(a,uint32(l0)+8)= -65536
dZ= *_i32(a,uint32(h))
*_i32(a,uint32(l0+12))=dZ
goto u
A:dh=Fn37982(m,l1,58,bD)
a=m.M
if dh==0{goto R
}
c=b
goto C
D:bH=l1
bI=0
goto E
T:f=ba
goto c
n:ba= -1
cI=i+2
if uint32(K)<uint32(cI){f=ba
goto c
}
cJ=8
dF=Z<<(uint(cJ)%32)|int32(uint32(Z&65280)>>(uint(cJ)%32))
*_u16(a,uint32(i))=uint16(dF)
cK=at+2
if uint32(cK)<uint32(c){g=cK
i=cI
O=ba
goto G
}
goto T
q:if N!=0{goto U
}
if R==K{goto r
}
f=as
goto c
H:R=i
as=O
goto q
j:aK= -1
cd=i+4
if uint32(K)<uint32(cd){f=aK
goto c
}
o=0
if uint32(c)<=uint32(g){d=o
goto b
}
if g==0{d=o
goto b
}
if c==0{d=o
goto b
}
if i==0{d=o
goto b
}
dm=int32(*_u8(a,uint32(g)))
ce=dm-48
aj=ce&255
if 9<uint32(aj){d=o
goto b
}
cf=1
aL=g+cf
aM=c-g
if aM==cf{aR=aL
aS=aj
goto s
}
dn=int32(*_u8(a,uint32(aL)))
cg=(dn-48)&255
if 9<uint32(cg){al=aL
aQ=aj
goto x
}
ak=aj*10+cg
if 255<uint32(ak){d=o
goto b
}
ch=2
aN=g+ch
if aM==ch{aR=aN
aS=ak
goto s
}
do=int32(*_u8(a,uint32(aN)))
ci=(do-48)&255
if 9<uint32(ci){al=aN
aQ=ak
goto x
}
aO=ak*10+ci
if 255<uint32(aO){d=o
goto b
}
cj=3
aP=g+cj
if aM==cj{aR=aP
aS=aO
goto s
}
dp=int32(*_u8(a,uint32(aP)))
if uint32((dp-48)&255)<10{d=o
goto b
}
al=aP
aQ=aO
x:if uint32(ce&255)<=9{ck=al
cl=aQ
P=al
goto y
}
d=o
b:Q=d
l:if Q==0{f=aK
goto c
}
R=cd
as=aK
goto q
V:f=O
goto c
m:cb=i+2
if uint32(K)<uint32(cb){goto W
}
cc=8
dl=U<<(uint(cc)%32)|int32(uint32(U&65280)>>(uint(cc)%32))
*_u16(a,uint32(i))=uint16(dl)
R=cb
as=V
goto q
I:if N==0{bJ=g+1
bK=i
N=i
bL=O
goto F
}
f=O
goto c
J:bP=bN|32
if uint32(bP-103)<4294967290{goto V
}
ah=bP-87
goto K
L:bU=bS|32
if 6<=uint32(bU-97){goto X
}
bV=bU-87
Y:aF=bV
goto M
X:bV= -1
goto Y
N:b0=bY|32
if 6<=uint32(b0-97){goto Z
}
b1=b0-87
aa:aH=b1
goto O
Z:b1= -1
goto aa
P:b6=b4|32
if 6<=uint32(b6-97){goto ab
}
b7=b6-87
ac:aJ=b7
goto Q
ab:b7= -1
goto ac
W:f=V
goto c
y: *_u8(a,uint32(i))=uint8(cl)
if uint32(c)<=uint32(ck){d=o
goto b
}
dq=int32(*_u8(a,uint32(P)))
if dq!=46{d=o
goto b
}
W=P+1
cm=c-W
if uint32(cm)<=uint32(c){goto ad
}
q=0
ae:if uint32(c)<=uint32(W){goto af
}
cn=0
dr=int32(*_u8(a,uint32(W)))
am=(dr-48)&255
if 10<=uint32(am){r=cn
j=W
s=cn
goto d
}
aT=P+2
co=1
if q==co{goto ag
}
ds=int32(*_u8(a,uint32(aT)))
cp=(ds-48)&255
if 9<uint32(cp){goto ah
}
aU=0
an=am*10+cp
if 255<uint32(an){d=aU
goto b
}
aV=P+3
cq=2
if q==cq{goto ai
}
dt=int32(*_u8(a,uint32(aV)))
cr=(dt-48)&255
if 9<uint32(cr){r=cq
j=aV
s=an
goto d
}
aW=an*10+cr
if 255<uint32(aW){d=aU
goto b
}
aX=P+4
cs=3
if q==cs{goto aj
}
du=int32(*_u8(a,uint32(aX)))
if uint32((du-48)&255)<10{d=aU
goto b
}
r=cs
j=aX
s=aW
d:if r==0{goto ak
}
*_u8(a,uint32(i+1))=uint8(s)
if uint32(c)<=uint32(j){goto al
}
dv=int32(*_u8(a,uint32(j)))
if dv!=46{d=0
goto b
}
X=j+1
ct=c-X
if uint32(ct)<=uint32(c){goto am
}
t=0
an:if uint32(c)<=uint32(X){goto ao
}
cu=0
dw=int32(*_u8(a,uint32(X)))
ao=(dw-48)&255
if 10<=uint32(ao){k=X
u=cu
v=cu
goto e
}
aY=j+2
cv=1
if t==cv{goto ap
}
dx=int32(*_u8(a,uint32(aY)))
cw=(dx-48)&255
if 9<uint32(cw){goto aq
}
aZ=0
ap=ao*10+cw
if 255<uint32(ap){d=aZ
goto b
}
a0=j+3
cx=2
if t==cx{goto ar
}
dy=int32(*_u8(a,uint32(a0)))
cy=(dy-48)&255
if 9<uint32(cy){k=a0
u=cx
v=ap
goto e
}
a1=ap*10+cy
if 255<uint32(a1){d=aZ
goto b
}
a2=j+4
cz=3
if t==cz{goto as
}
dz=int32(*_u8(a,uint32(a2)))
if uint32((dz-48)&255)<10{d=aZ
goto b
}
k=a2
u=cz
v=a1
e:if u==0{goto at
}
*_u8(a,uint32(i+2))=uint8(v)
if uint32(c)<=uint32(k){goto au
}
dA=int32(*_u8(a,uint32(k)))
if dA!=46{d=0
goto b
}
a3=0
Y=k+1
cA=c-Y
if uint32(cA)<=uint32(c){goto av
}
w=a3
aw:if uint32(c)<=uint32(Y){goto ax
}
dB=int32(*_u8(a,uint32(Y)))
aq=(dB-48)&255
if 10<=uint32(aq){x=0
y=Y
z=a3
goto f
}
a4=k+2
cB=1
if w==cB{goto ay
}
dC=int32(*_u8(a,uint32(a4)))
cC=(dC-48)&255
if 9<uint32(cC){goto az
}
a5=0
ar=aq*10+cC
if 255<uint32(ar){d=a5
goto b
}
a6=k+3
cD=2
if w==cD{goto aA
}
dD=int32(*_u8(a,uint32(a6)))
cE=(dD-48)&255
if 9<uint32(cE){x=cD
y=a6
z=ar
goto f
}
a7=ar*10+cE
if 255<uint32(a7){d=a5
goto b
}
a8=k+4
cF=3
if w==cF{goto aB
}
dE=int32(*_u8(a,uint32(a8)))
if uint32((dE-48)&255)<10{d=a5
goto b
}
x=cF
y=a8
z=a7
f:cG=0
if x==cG{d=cG
goto b
}
*_u8(a,uint32(i+3))=uint8(z)
Q=base.B2i32(c==y)
goto l
s:ck=aR
cl=aS
P=c
goto y
ad:q=cm
goto ae
af:r=q
j=W
s=0
goto d
ag:r=q
j=aT
s=am
goto d
ah:r=co
j=aT
s=am
goto d
ai:r=q
j=aV
s=an
goto d
aj:r=q
j=aX
s=aW
goto d
ak:Q=0
goto l
al:Q=0
goto l
am:t=ct
goto an
ao:k=X
u=t
v=0
goto e
ap:k=aY
u=t
v=ao
goto e
aq:k=aY
u=cv
v=ao
goto e
ar:k=a0
u=t
v=ap
goto e
as:k=a2
u=t
v=a1
goto e
at:Q=0
goto l
au:Q=0
goto l
av:w=cA
goto aw
ax:x=w
y=Y
z=a3
goto f
ay:x=w
y=a4
z=aq
goto f
az:x=cB
y=a4
z=aq
goto f
aA:x=w
y=a6
z=ar
goto f
aB:x=w
y=a8
z=a7
goto f
r:d0= *_i64(a,uint32(h)+8)
*_i64(a,uint32(l0)+8)=d0
d1= *_i64(a,uint32(h))
*_i64(a,uint32(l0))=d1
goto u
U:if R==K{goto aC
}
a9=R-N
if a9!=0{goto aD
}
aE:cH=K-R
if cH==0{goto r
}
base.MemoryFill(m,N,int32(0),cH)
goto r
aC:f=as
goto c
aD:base.MemoryCopy(m,K-a9,N,a9)
goto aE
w: *_u8(a,uint32(h))=uint8(cS)
if uint32(b)<=uint32(cR){e=p
goto a
}
dK=int32(*_u8(a,uint32(S)))
if dK!=46{e=p
goto a
}
aa=S+1
cT=b-aa
if uint32(cT)<=uint32(b){goto aF
}
A=0
aG:if uint32(b)<=uint32(aa){goto aH
}
cU=0
dL=int32(*_u8(a,uint32(aa)))
ax=(dL-48)&255
if 10<=uint32(ax){B=cU
l=aa
C=cU
goto g
}
bj=S+2
cV=1
if A==cV{goto aI
}
dM=int32(*_u8(a,uint32(bj)))
cW=(dM-48)&255
if 9<uint32(cW){goto aJ
}
bk=0
ay=ax*10+cW
if 255<uint32(ay){e=bk
goto a
}
bl=S+3
cX=2
if A==cX{goto aK
}
dN=int32(*_u8(a,uint32(bl)))
cY=(dN-48)&255
if 9<uint32(cY){B=cX
l=bl
C=ay
goto g
}
bm=ay*10+cY
if 255<uint32(bm){e=bk
goto a
}
bn=S+4
cZ=3
if A==cZ{goto aL
}
dO=int32(*_u8(a,uint32(bn)))
if uint32((dO-48)&255)<10{e=bk
goto a
}
B=cZ
l=bn
C=bm
g:if B==0{goto aM
}
*_u8(a,uint32(h+1))=uint8(C)
if uint32(b)<=uint32(l){goto aN
}
dP=int32(*_u8(a,uint32(l)))
if dP!=46{e=0
goto a
}
ab=l+1
c0=b-ab
if uint32(c0)<=uint32(b){goto aO
}
D=0
aP:if uint32(b)<=uint32(ab){goto aQ
}
c1=0
dQ=int32(*_u8(a,uint32(ab)))
az=(dQ-48)&255
if 10<=uint32(az){n=ab
E=c1
F=c1
goto h
}
bo=l+2
c2=1
if D==c2{goto aR
}
dR=int32(*_u8(a,uint32(bo)))
c3=(dR-48)&255
if 9<uint32(c3){goto aS
}
bp=0
aA=az*10+c3
if 255<uint32(aA){e=bp
goto a
}
bq=l+3
c4=2
if D==c4{goto aT
}
dS=int32(*_u8(a,uint32(bq)))
c5=(dS-48)&255
if 9<uint32(c5){n=bq
E=c4
F=aA
goto h
}
br=aA*10+c5
if 255<uint32(br){e=bp
goto a
}
bs=l+4
c6=3
if D==c6{goto aU
}
dT=int32(*_u8(a,uint32(bs)))
if uint32((dT-48)&255)<10{e=bp
goto a
}
n=bs
E=c6
F=br
h:if E==0{goto aV
}
*_u8(a,uint32(h+2))=uint8(F)
if uint32(b)<=uint32(n){goto aW
}
dU=int32(*_u8(a,uint32(n)))
if dU!=46{e=0
goto a
}
bt=0
ac=n+1
c7=b-ac
if uint32(c7)<=uint32(b){goto aX
}
G=bt
aY:if uint32(b)<=uint32(ac){goto aZ
}
dV=int32(*_u8(a,uint32(ac)))
aB=(dV-48)&255
if 10<=uint32(aB){H=0
I=ac
J=bt
goto i
}
bu=n+2
c8=1
if G==c8{goto a0
}
dW=int32(*_u8(a,uint32(bu)))
c9=(dW-48)&255
if 9<uint32(c9){goto a1
}
bv=0
aC=aB*10+c9
if 255<uint32(aC){e=bv
goto a
}
bw=n+3
da=2
if G==da{goto a2
}
dX=int32(*_u8(a,uint32(bw)))
db=(dX-48)&255
if 9<uint32(db){H=da
I=bw
J=aC
goto i
}
bx=aC*10+db
if 255<uint32(bx){e=bv
goto a
}
by=n+4
dc=3
if G==dc{goto a3
}
dY=int32(*_u8(a,uint32(by)))
if uint32((dY-48)&255)<10{e=bv
goto a
}
H=dc
I=by
J=bx
i:dd=0
if H==dd{e=dd
goto a
}
*_u8(a,uint32(h+3))=uint8(J)
T=base.B2i32(b==I)
goto k
p:cR=bh
cS=bi
S=b
goto w
aF:A=cT
goto aG
aH:B=A
l=aa
C=0
goto g
aI:B=A
l=bj
C=ax
goto g
aJ:B=cV
l=bj
C=ax
goto g
aK:B=A
l=bl
C=ay
goto g
aL:B=A
l=bn
C=bm
goto g
aM:T=0
goto k
aN:T=0
goto k
aO:D=c0
goto aP
aQ:n=ab
E=D
F=0
goto h
aR:n=bo
E=D
F=az
goto h
aS:n=bo
E=c2
F=az
goto h
aT:n=bq
E=D
F=aA
goto h
aU:n=bs
E=D
F=br
goto h
aV:T=0
goto k
aW:T=0
goto k
aX:G=c7
goto aY
aZ:H=G
I=ac
J=bt
goto i
a0:H=G
I=bu
J=aB
goto i
a1:H=c8
I=bu
J=aB
goto i
a2:H=G
I=bw
J=aC
goto i
a3:H=G
I=by
J=bx
goto i
S:f= -1
goto c
}
func Fn37602(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,I,q,i,c,j,ap,J,aq,ar,K,k,l,n,f,d int32
var L,w,as,at,au,N,av,aw,ax,O,P,Q,ay,R,S,T int32
var U,az,aA,aB,aC,V,r,x,s,W,aD,aE,aF,aG,aH,aI int32
var t,e,X,Y,y,Z,aJ,aK,aL,aM,z,A,aa,aN,aO,ab int32
var ac,ad,B,ae,af,ag,ah,aP,aQ,aR,C,ai,D,aj,g,aS int32
var aT,E,ak,F,al,h,aU,am,aV,u,G,o,p,aW,aX,H int32
var an,aY,aZ,ao,a0,a1,a2,v int32
b=0
I= *_i32(a,uint32(l3))
if uint32(l4)<=uint32(I){goto a
}
q=l0+8
i=l0+112
c=l0+116
j=l0+120
ap= *_i32(a,uint32(l0))
J=I
k:switch ap{case 0:goto l
case 1:goto m
case 2:goto n
case 3:goto o
case 4:goto p
default:}
K= *_i32(a,uint32(l3))
if uint32(K)<uint32(l4){J=K
goto k
}
v=b
e:return v
a:return 0
b:f=n
d=J
L=k
w=l
c:switch f{case 0:goto q
case 1:goto r
case 2:goto s
case 3:goto t
default:}
u= *_i32(a,uint32(l0)+112)
G=l4-d
o= *_i32(a,uint32(l0)+108)
if uint32(G)<uint32(o){goto u
}
p=o
v:if p!=0{goto w
}
x: *_i32(a,uint32(l0)+108)=o-p
*_i32(a,uint32(l3))=p+d
if uint32(G)<uint32(o){goto a
}
if u!=0{goto y
}
z:H=0
*_i32(a,uint32(l0))=H
an= *_i32(a,uint32(l3))
if uint32(an)<uint32(l4){goto A
}
v=H
goto e
B:k=b
l=2097152-aq
n=1
goto b
p:k=b
l=b
n=4
goto b
o:k=b
l=b
n=3
goto b
l:k=b
l=b
n=0
goto b
n:ar= *_i32(a,uint32(i))
k=ar
l=b
n=2
goto b
m:aq= *_i32(a,uint32(l0)+108)
goto B
C:f=3
goto c
D:f=2
L=ad
goto c
A:f=H
d=an
goto c
f: *_i32(a,uint32(l0))=3
a2= *_i32(a,uint32(l3))
if uint32(a2)<uint32(l4){goto C
}
goto a
y: *_i32(a,uint32(l0)+108)=u
*_i64(a,uint32(l0)+112)=0
aY=int32(*_u8(a,uint32(l0)+106))
aZ=0
*_u8(a,uint32(l0)+106)=uint8(aZ)
ao=u-1
*_u8(a,uint32(l0)+122)=uint8(ao)
a0=2-aY
*_u8(a,uint32(l0)+120)=uint8(a0)
a1=int32(uint32(ao)>>8)
*_u8(a,uint32(l0)+121)=uint8(a1)
goto f
t:E= *_i32(a,uint32(c))
ak=3-E
F= *_i32(a,uint32(l3))
al=l4-F
if uint32(ak)<uint32(al){goto E
}
h=al
F:if h==0{goto g
}
if h==0{goto g
}
base.MemoryCopy(m,F+l2,j+E,h)
g: *_i32(a,uint32(l3))=F+h
*_i32(a,uint32(c))=h+E
aU= *_i32(a,uint32(c))
if aU!=3{goto a
}
am=4
*_i32(a,uint32(l0))=am
aV= *_i32(a,uint32(l3))
f=am
d=aV
goto c
s:C= *_i32(a,uint32(c))
ai=L-C
D= *_i32(a,uint32(l3))
aj=l4-D
if uint32(ai)<uint32(aj){goto G
}
g=aj
H:if g==0{goto h
}
if g==0{goto h
}
base.MemoryCopy(m,D+l2,j+C,g)
h: *_i32(a,uint32(l3))=D+g
*_i32(a,uint32(c))=g+C
aS= *_i32(a,uint32(c))
aT= *_i32(a,uint32(i))
if aS!=aT{goto a
}
goto z
r:Q=0
ay= *_i32(a,uint32(l0)+4)
R= *_i32(a,uint32(l1)+20)
S= *_i32(a,uint32(l1)+76)
T= *_i32(a,uint32(l1)+24)
if uint32(S)<=uint32(w){goto I
}
U=Q
J:az=Fn37570(m,ay,l1,l0+126,i,65536,U)
a=m.M
aA=m.ExcPending
if aA!=0{goto K
}
aB= *_i32(a,uint32(l0)+108)
aC= *_i32(a,uint32(l1)+20)
V= *_i32(a,uint32(l1)+24)
r=aB+(T+aC-(R+V))
*_i32(a,uint32(l0)+108)=r
if az!=1{v=Q
goto e
}
x= *_i32(a,uint32(i))
if uint32(r)<=uint32(x){goto L
}
W=int32(*_u8(a,uint32(l0)+104))
if W==1{goto M
}
aG=int32(*_u8(a,uint32(l0)+105))
if aG==1{goto N
}
aI=128
*_u8(a,uint32(l0)+121)=uint8(aI)
O:t=1
i: *_i32(a,uint32(c))=t
e=t+j
X=1
Y=x-X
*_u8(a,uint32(e)+4)=uint8(Y)
y=r-X
*_u8(a,uint32(e)+2)=uint8(y)
Z=8
aJ=int32(uint32(Y)>>(uint(Z)%32))
*_u8(a,uint32(e)+3)=uint8(aJ)
aK=int32(uint32(y)>>(uint(Z)%32))
*_u8(a,uint32(e)+1)=uint8(aK)
aL=int32(*_u8(a,uint32(e)))
aM=aL+int32(uint32(y)>>16)
*_u8(a,uint32(e))=uint8(aM)
if W!=0{goto P
}
ab=x
Q:ac=0
*_u8(a,uint32(l0)+106)=uint8(ac)
*_u16(a,uint32(l0)+104)=uint16(ac)
*_i32(a,uint32(l0))=2
ad=ab+6
*_i32(a,uint32(l0)+112)=ad
goto D
q:as= *_i32(a,uint32(l1)+32)
at= *_i32(a,uint32(l1)+20)
au= *_i32(a,uint32(l1)+24)
if as-at==0-au{goto R
}
aw=int32(*_u8(a,uint32(l0)+105))
if aw==1{goto S
}
T:P=1
*_i32(a,uint32(l0))=P
*_i64(a,uint32(l0)+108)=0
f=P
w=2097152
goto c
R:N= *_i32(a,uint32(l1)+80)
if N==3{goto U
}
V:return base.B2i32(N!=0)
U:av=0
*_u8(a,uint32(l2+d))=uint8(av)
*_i32(a,uint32(l3))=d+1
goto V
S:ax= *_i32(a,uint32(l0)+4)
O=Fn37574(m,ax,q)
a=m.M
if O!=0{v=O
goto e
}
goto T
I:U=w+R-(S+T)
goto J
K:return 0
j: *_i32(a,uint32(l0)+112)=af
*_i32(a,uint32(l0)+116)=0
ag=1
ah=ae-ag
*_u8(a,uint32(l0)+122)=uint8(ah)
aP=int32(*_u8(a,uint32(l0)+106))
*_u16(a,uint32(l0)+105)=uint16(ag)
aQ=2-aP
*_u8(a,uint32(l0)+120)=uint8(aQ)
aR=int32(uint32(ah)>>8)
*_u8(a,uint32(l0)+121)=uint8(aR)
goto f
W:B=65536
*_i32(a,uint32(l0)+108)=B
ae=B
af=s-B
goto j
L: *_i32(a,uint32(l1)+24)=0
s=r+V
*_i32(a,uint32(l0)+108)=s
if 65537<=uint32(s){goto W
}
ae=s
af=0
goto j
M:aD=int32(*_u8(a,uint32(l0)+106))
if aD!=1{aF=192
*_u8(a,uint32(j))=uint8(aF)
t=0
goto i
}
aE=224
*_u8(a,uint32(j))=uint8(aE)
t=0
goto i
N:aH=160
*_u8(a,uint32(l0)+121)=uint8(aH)
goto O
P:z= *_i32(a,uint32(q)+12)
if 4<uint32(z){goto d
}
A= *_i32(a,uint32(q)+16)
if 4<uint32(A){goto d
}
if 4<uint32(z+A){goto d
}
aa= *_i32(a,uint32(q)+20)
if 4<uint32(aa){goto d
}
aN=(aa*5+A)*9+z
*_u8(a,uint32(e+5))=uint8(aN)
d:aO= *_i32(a,uint32(i))
ab=aO
goto Q
G:g=ai
goto H
E:h=ak
goto F
u:p=G
goto v
w:aW= *_i32(a,uint32(l1))
aX= *_i32(a,uint32(l1)+20)
base.MemoryCopy(m,l2+d,aW+aX-u-o,p)
goto x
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
