//go:build !arm64 && !amd64

package p249
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p248"
"math"
"unsafe"
)
func Fn136(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,b,h,i,c,j,k,l,n,o,p,q,r,e,s,f int32
var t,u,v,w,x,y,d int32
var z int64
_,_=u,x
g=m.G0
b=g-16
m.G0=b
if uint32(l1-1)<4{goto c
}
if l1==0{goto d
}
o=Fn13591(m,l0,l1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
d=o
b:m.G0=b+16
return d
c:q=Fn13540(m,l0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
e=Fn13279(m,q)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
f=l0-24
t=int32(*_u8(a,uint32(f)))
if t!=1{d=e
goto b
}
*_i32(a,uint32(b)+8)=4
z=int64(*_i32(a,uint32(l0-20)))
*_i64(a,uint32(b))=z
u=Fn13293(m,e,8916319,13,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn252(m,f,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x=Fn13293(m,e,8926112,8,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
d=e
goto b
d:h= *_i32(a,uint32(l0)+16)
i= *_i32(a,uint32(h)+268)
if i==0{goto c
}
*_i32(a,uint32(b))=0
c=Fn13543(m,l0,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if c==0{d=c
goto b
}
k= *_i32(a,uint32(b))
if k!=0{d=c
goto b
}
l=int32(*_u8(a,uint32(c)+4))
if l&64!=0{d=c
goto b
}
n= *_i32(a,uint32(c))
*_i32(a,uint32(c))=n+1
d=c
goto b
a:return 0
}
func Fn217(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,b,i,j,k,d,l,n,o,e,c,p,q,r,s,t int32
var f,u,v,g int32
h=m.G0
b=h-32
m.G0=b
i= *_i32(a,uint32(l0)+28)
j=int32(*_u8(a,uint32(l0)+24))
k= *(*int32)(unsafe.Add(a,_consts[0]))
*_i32(a,uint32(b)+4)=k
*_i32(a,uint32(b))=b+28
*_i32(a,uint32(b)+8)=b+24
*_i32(a,uint32(b)+12)=b+20
if j==8{goto c
}
d=0
d:l=Fn11539(m,i,d,8603560,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l== -1{goto b
}
o= *_i32(a,uint32(b)+28)
e= *_i32(a,uint32(o))
c= *_i32(a,uint32(e-8))
if c==0{goto e
}
r= *_i32(a,uint32(b)+24)
s= *_i32(a,uint32(b)+20)
t= *_i32(a,uint32(c)+212)
f=Fn169(m,r,s,c,base.B2i32(t!=0))
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(l1))=f
v= *_i32(a,uint32(f)+4)
if v&64!=0{goto f
}
g=262
g: *_i32(a,uint32(l1)+8)=g
b:m.G0=b+32
return
c:d=l0+16
goto d
a:return
e:p= *_i32(a,uint32(e)+16)
Fn195(m,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
f:g=6
goto g
}
func Fn221(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,p,b,f,q,g,r,c,s,t,h,i,u,j,k,l int32
var n,v,d,w,x,o,y,z,A,B int32
e=0
p=m.G0
b=p-16
m.G0=b
f=1
q= *_i32(a,uint32(l0)+28)
if q!=f{goto d
}
c=l0+48
s=int32(*_u8(a,uint32(l0)+56))
if s==6{goto e
}
h=1
i=Fn11520(m,c,h)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if i!=0{d=i
goto c
}
j=9
k=c
l=h
n=4
f:Fn11503(m,j,l,0,n,k)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b:m.G0=b+16
return
c:w= *_i32(a,uint32(d)+16)
x= *_i32(a,uint32(l0)+16)
o=Fn132(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(b)+8)=776
*_i32(a,uint32(b))=o
z=Fn219(m,b,d+20,w,1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z==0{goto g
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=o
goto b
d:g=1
Fn11502(m,g,g)
a=m.M
r=m.ExcPending
if r==0{j=f
k=e
l=e
n=0
goto f
}
a:return
e:t= *_i32(a,uint32(c))
d=t
goto c
g:Fn13803(m,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
goto b
}
func Fn310(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,b,e,r,f,s,d,t,u,v,g,w,h,i,j,k int32
var l,x,y int32
var n,z,c,o,p int64
q=m.G0
b=q-16
m.G0=b
e=1
r= *_i32(a,uint32(l0)+28)
if r!=e{goto b
}
d=l0+48
t=int32(*_u8(a,uint32(l0)+56))
if t==4{goto c
}
u=Fn11526(m,d,b+8,1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u==0{h=9
goto d
}
z= *_i64(a,uint32(b)+8)
c=z
e:if 0<=c{goto f
}
g=1
Fn11511(m,g,9434711,0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
h=g
d:i=d
j=h
k=1
g:l=0
Fn11503(m,j,k,l,l,i)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
h:m.G0=b+16
return
f:o=1000000000
p=base.I64_div_u_s(c,o)
Fn309(m,l1,p,c-p*o)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto h
b:f=1
Fn11502(m,f,f)
a=m.M
s=m.ExcPending
if s==0{i=0
j=e
k=0
goto g
}
a:return
c:n= *_i64(a,uint32(d))
*_i64(a,uint32(b)+8)=n
c=n
goto e
}
func Fn311(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,b,e,r,f,s,d,t,u,v,g,w,h,i,j,k int32
var l,x,y int32
var n,z,c,o,p int64
q=m.G0
b=q-16
m.G0=b
e=1
r= *_i32(a,uint32(l0)+28)
if r!=e{goto b
}
d=l0+48
t=int32(*_u8(a,uint32(l0)+56))
if t==4{goto c
}
u=Fn11526(m,d,b+8,1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u==0{h=9
goto d
}
z= *_i64(a,uint32(b)+8)
c=z
e:if 0<=c{goto f
}
g=1
Fn11511(m,g,9434711,0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
h=g
d:i=d
j=h
k=1
g:l=0
Fn11503(m,j,k,l,l,i)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
h:m.G0=b+16
return
f:o=1000000
p=base.I64_div_u_s(c,o)
Fn309(m,l1,p,(c-p*o)*1000)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto h
b:f=1
Fn11502(m,f,f)
a=m.M
s=m.ExcPending
if s==0{i=0
j=e
k=0
goto g
}
a:return
c:n= *_i64(a,uint32(d))
*_i64(a,uint32(b)+8)=n
c=n
goto e
}
func Fn351(m*base.Module,l0 int32)int32{a:=m.M
var n,b,o,y,p,q,c,z,e,d,f,g,h,i,j,r int32
var A,s,B,t,k,u,l,v,w,x,C int32
n= *_i32(a,uint32(l0))
b=0
c:o=b+n
y=int32(*_u8(a,uint32(o)))
switch y{case 0,9,32,40,41,44,45,46,47,58,59:goto d
default:}
p=1
*_i32(a,uint32(l0))=o+p
b=b+p
goto c
d:q=1
c=Fn11470(m,q,b+q)
a=m.M
z=m.ExcPending
if z!=0{goto e
}
if b!=0{goto f
}
g:e=9873408
d=8570462
h:f=Fn37997(m,c)
a=m.M
g=Fn37997(m,d)
a=m.M
if c==d{goto i
}
if uint32(f)<uint32(g){goto j
}
h=g
k:if h==0{goto a
}
i=c
j=d
r=h
l:A=int32(*_u8(a,uint32(i)))
s=int32(*_u8(a,uint32(A)+uint32(_consts[1])))
B=int32(*_u8(a,uint32(j)))
t=int32(*_u8(a,uint32(B)+uint32(_consts[1])))
if s==t{goto m
}
l=s-t
b:if l==0{x=e
goto n
}
v=e+12
w= *_i32(a,uint32(v))
if w!=0{e=v
d=w
goto h
}
x=0
n:Fn11415(m,c)
a=m.M
C=m.ExcPending
if C==0{return x
}
e:return 0
f:base.MemoryCopy(m,c,n,b)
goto g
i:l=0
goto b
a:l=f-g
goto b
j:h=f
goto k
m:k=1
u=r-k
if u!=0{i=i+k
j=j+k
r=u
goto l
}
goto a
goto a
}
func Fn816(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,c,g,h,b,i,j,k,l int32
d= *_i32(a,uint32(l0)+28)
if d!=0{goto b
}
f= *(*int32)(unsafe.Add(a,_consts[2]))
switch f-15{case 0:goto c
default:case 16:goto d
}
*_i32(a,uint32(l1)+8)=2
return
b:Fn11501(m)
a=m.M
e=m.ExcPending
if e==0{return
}
a:return
c:b=Fn11437(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(b)+16)=7
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
j=0
*_u8(a,uint32(b)+27)=uint8(j)
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=b
k= *(*int32)(unsafe.Add(a,_consts[3]))
*_i32(a,uint32(b)+20)=k
l= *(*int32)(unsafe.Add(a,_consts[4]))
*_i32(a,uint32(b)+23)=l
return
d:c=Fn11437(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h=0
*_u8(a,uint32(c)+24)=uint8(h)
*_i64(a,uint32(c)+16)=8100139987602767876
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
return
}
func Fn965(m*base.Module,l0 int32,l1 int32){b:=m.M
var i,c,j,k,l,f,g,a,n,o,p,d,e,q,h,r int32
var s int64
_=o
i=m.G0
c=i-32
m.G0=c
j= *(*int32)(unsafe.Add(b,uint32(l0)+28))
*(*int32)(unsafe.Add(b,uint32(c)+16))=c+24
k=Fn11538(m,j,8805266,c+16)
b=m.M
l=m.ExcPending
if l!=0{goto b
}
if k== -1{goto c
}
f=int32(*(*uint16)(unsafe.Add(b,uint32(c)+24)))
switch f{case 0:goto d
case 1:goto e
case 2,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66,67,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,90,91,92,93,94,95,96,97,98,99,100,101,102,103,104,105,106,107,108,109,110,111,112,113,114,115,116,117,118,119,120,121,122,123,124,125,126,127,149,150,151,152,153,154,155,156,157,158,159,160,161,162,163,164,165,166,167,168,169,170,171,172,173,174,175,176,177,178,179,180,181,182,183,184,185,186,187,188,189,190,191,192,193,194,195,196,197,198,199,200,201,202,203,204,205,206,207,208,209,210,211,212,213,214,215,216,217,218,219,220,221,222,223,224,225,226,227,228,229,230,231,232,233,234,235,236,237,238,239,240,241,242,243,244,245,246,247,248,249,250,251,252,253,254,259,260,262,265,288,289,290,291,292,293,294,295,296,297,298,299,300,301,302,303,304,305,306,307,308,309,310,311,312,313,314,315,316,317,318,319,320,321,322,323,324,325,326,327,328,329,330,331,332,333,334,335,336,337,338,339,340,341,342,343,344,345,346,347,348,349,350,351,352,353,354,355,356,357,358,359,360,361,362,363,364,365,366,367,368,369,370,371,372,373,374,375,376,377,378,379,380,381,382,383,384,385,386,387,388,389,390,391,392,393,394,395,396,397,398,399,400,401,402,403,404,405,406,407,408,409,410,411,412,413,414,415,416,417,418,419,420,421,422,423,424,425,426,427,428,429,430,431,432,433,434,435,436,437,438,439,440,441,442,443,444,445,446,447,448,449,450,451,452,453,454,455,456,457,458,459,460,461,462,463,464,465,466,467,468,469,470,471,472,473,474,475,476,477,478,479,480,481,482,483,484,485,486,487,488,489,490,491,492,493,494,495,496,497,498,499,500,501,502,503,504,505,506,507,510,511,522,523,524,525,530,531,550,551,552,553,554,555,556,557,558,559,560,561,562,563,564,565,566,567,568,569,570,571,572,573,574,575,576,577,578,579,580,581,582,583,584,585,586,587,588,589,590,591,592,593,594,595,596,597,598,599,600,601,602,603,604,605,606,607,608,609,610,611,612,613,614,615,616,617,618,619,620,621,622,623,624,625,626,627,628,629,630,631,632,633,634,635,636,637,638,639,640,641,642,643,644,645,646,647,648,649,650,651,652,653,654,655,656,657,658,659,660,661,662,663,664,665,666,667,668,669,670,671,672,673,674,675,676,677,678,679,680,681,682,683,684,685,686,687,688,689,690,691,692,693,694,695,696,697,698,699,700,701,702,703,704,705,706,707,708,709,710,711,712,713,714,715,716,717,718,719,720,721,722,723,724,725,726,727,728,729,730,731,732,733,734,735,736,737,738,739,740,741,742,743,744,745,746,747,748,749,750,751,752,753,754,755,756,757,758,759,760,761,762,763,764,765,766,767,777,778,779,780,781,782,783,784,785,786,787,788,789,790,791,792,793,794,795,796,797,798,799,800,801,802,803,804,805,806,807,808,809,810,811,812,813,814,815,816,817,818,819,820,821,822,823,824,825,826,827,828,829,830,831,832,833,834,835,836,837,838,839,840,841,842,843,844,845,846,847,848,849,850,851,852,853,854,855,856,857,858,859,860,861,862,863,864,865,866,867,868,869,870,871,872,873,874,875,876,877,878,879,880,881,882,883,884,885,886,887,888,889,890,891,892,893,894,895,896,897,898,899,900,901,902,903,904,905,906,907,908,909,910,911,912,913,914,915,916,917,918,919,920,921,922,923,924,925,926,927,928,929,930,931,932,933,934,935,936,937,938,939,940,941,942,943,944,945,946,947,948,949,950,951,952,953,954,955,956,957,958,959,960,961,962,963,964,965,966,967,968,969,970,971,972,973,974,975,976,977,978,979,980,981,982,983,984,985,986,987,988,989,990,991,992,993,994,995,996,997,998,999,1000,1001,1002,1003,1004,1005,1006,1007,1008,1009,1010,1011,1012,1013,1014,1015,1016,1017,1018,1019,1020,1021,1022,1023:goto f
case 3:goto g
case 68:goto h
case 69:goto i
case 70:goto j
case 71:goto k
case 72:goto l
case 73:goto m
case 128:g=9183039
goto n
case 129:goto o
case 130:goto p
case 131:goto q
case 132:goto r
case 133:goto s
case 134:goto t
case 135:goto u
case 136:goto v
case 137:goto w
case 138:goto x
case 139:goto y
case 140:goto z
case 141:goto A
case 142:goto B
case 143:goto C
case 144:goto D
case 145:goto E
case 146:goto F
case 147:goto G
case 148:goto H
case 255:goto I
case 256:goto J
case 257:goto K
case 258:goto L
case 261:goto M
case 263:goto N
case 264:goto O
case 266:goto P
case 267:goto Q
case 268:goto R
case 269:goto S
case 270:goto T
case 271:goto U
case 272:goto V
case 273:goto W
case 274:goto X
case 275:goto Y
case 276:goto Z
case 277:goto aa
case 278:goto ab
case 279:goto ac
case 280:goto ad
case 281:goto ae
case 282:goto af
case 283:goto ag
case 284:goto ah
case 285:goto ai
case 286:goto aj
case 287:goto ak
case 508:goto al
case 509:goto am
case 512:goto an
case 513:goto ao
case 514:goto ap
case 515:goto aq
case 516:goto ar
case 517:goto as
case 518:goto at
case 519:goto au
case 520:goto av
case 521:goto aw
case 526:goto ax
case 527:goto ay
case 528:goto az
case 529:goto aA
case 532:goto aB
case 533:goto aC
case 534:goto aD
case 535:goto aE
case 536:goto aF
case 537:goto aG
case 538:goto aH
case 539:goto aI
case 540:goto aJ
case 541:goto aK
case 542:goto aL
case 543:goto aM
case 544:goto aN
case 545:goto aO
case 546:goto aP
case 547:goto aQ
case 548:goto aR
case 549:goto aS
case 768:goto aT
case 769:goto aU
case 770:goto aV
case 771:goto aW
case 772:goto aX
case 773:goto aY
case 774:goto aZ
case 775:goto a0
case 776:goto a1
case 1024:goto a2
case 1025:goto a3
case 1026:goto a4
case 1027:goto a5
default:}
switch f-2048{case 0:goto a6
case 1:goto a7
case 2:goto a8
default:}
if f==1536{goto a9
}
f:g=0
n:a=g
a:if a==0{goto ba
}
d=Fn37997(m,a)
b=m.M
e=Fn11462(m,(d+28)&-8)
b=m.M
q=m.ExcPending
if q!=0{goto b
}
*(*int32)(unsafe.Add(b,uint32(e)+16))=d
*(*int64)(unsafe.Add(b,uint32(e)+8))=0
*(*int64)(unsafe.Add(b,uint32(e)))=94489280513
h=e+20
if d!=0{goto bb
}
bc: *(*int32)(unsafe.Add(b,uint32(l1)+8))=262
*(*int32)(unsafe.Add(b,uint32(l1)))=e
r=0
*(*uint8)(unsafe.Add(b,uint32(d+h)))=uint8(r)
c:m.G0=c+32
return
b:return
a9:a=9255561
goto a
a4:a=9294266
goto a
a3:a=9277224
goto a
a2:a=9228810
goto a
aY:a=9277095
goto a
aX:a=9167278
goto a
aW:a=9264808
goto a
aV:a=9262476
goto a
aU:a=9262400
goto a
aT:a=9262358
goto a
aS:a=9277696
goto a
aR:a=9253598
goto a
aQ:a=9276642
goto a
aP:a=9290908
goto a
aO:a=9293043
goto a
aN:a=9222586
goto a
aM:a=9254695
goto a
aL:a=9308671
goto a
aK:a=9308134
goto a
aJ:a=9308219
goto a
aI:a=9193666
goto a
a0:a=9254642
goto a
aZ:a=9236923
goto a
a5:a=9254661
goto a
aH:a=9295852
goto a
aG:a=9294284
goto a
aF:a=9276537
goto a
aE:a=9254679
goto a
aD:a=9301993
goto a
aC:a=9301979
goto a
aB:a=9321877
goto a
aA:a=9312517
goto a
az:a=9284909
goto a
ay:a=9177478
goto a
ax:a=9254623
goto a
aw:a=9237744
goto a
av:a=9237789
goto a
au:a=9286216
goto a
at:a=9249956
goto a
as:a=9182540
goto a
ar:a=9262289
goto a
aq:a=9237982
goto a
ap:a=9237929
goto a
ao:a=9237916
goto a
an:a=9254140
goto a
a1:a=9236857
goto a
ak:a=9172501
goto a
Y:a=9300355
goto a
aj:a=9289935
goto a
ai:a=9269342
goto a
ah:a=9240799
goto a
ag:a=9177127
goto a
af:a=9241570
goto a
ae:a=9232382
goto a
ad:a=9286083
goto a
ac:a=9263340
goto a
ab:a=9243301
goto a
aa:a=9194508
goto a
Z:a=9265990
goto a
X:a=9253826
goto a
W:a=9323074
goto a
V:a=9321523
goto a
U:a=9323105
goto a
T:a=9321574
goto a
S:a=9237727
goto a
R:a=9263789
goto a
Q:a=9187905
goto a
am:a=9191881
goto a
al:a=9298189
goto a
P:a=9322934
goto a
O:a=9194441
goto a
N:a=9166831
goto a
M:a=9184177
goto a
L:a=9269002
goto a
K:a=9182526
goto a
J:a=9235195
goto a
g:a=9185020
goto a
e:a=9296010
goto a
d:a=9182629
goto a
m:a=9267141
goto a
k:a=9208313
goto a
l:a=9321493
goto a
j:a=9311007
goto a
i:a=9294574
goto a
h:a=9263543
goto a
a8:a=9296595
goto a
a7:a=9235292
goto a
a6:a=9299651
goto a
H:a=9182958
goto a
G:a=9237032
goto a
F:a=9183056
goto a
E:a=9245712
goto a
D:a=9248567
goto a
C:a=9293031
goto a
B:a=9211761
goto a
A:a=9183079
goto a
z:a=9263481
goto a
y:a=9263462
goto a
x:a=9263506
goto a
w:a=9219906
goto a
v:a=9182981
goto a
u:a=9183020
goto a
t:a=9183000
goto a
s:a=9285487
goto a
r:a=9182797
goto a
q:a=9182872
goto a
p:a=9182841
goto a
o:a=9172968
goto a
I:a=9182764
goto a
ba:s= *(*int64)(unsafe.Add(b,uint32(c)+24))
*(*int64)(unsafe.Add(b,uint32(c)))=s
n= *(*int32)(unsafe.Add(b,_consts[5]))
o=Fn11991(m,n,0,9012368,c)
b=m.M
p=m.ExcPending
if p!=0{goto b
}
goto c
bb:base.MemoryCopy(m,h,a,d)
goto bc
}
func Fn1250(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,b,f,j,k,l,e,n,o,c,d,p,h,q,r,g int32
var s int64
i=m.G0
b=i-16
m.G0=b
if l1==0{goto c
}
k= *_i32(a,uint32(l0))
Fn1296(m,b,l1+20)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
s= *_i64(a,uint32(b))
*_i64(a,uint32(b)+8)=s
e=Fn1298(m,k,b+8,l2)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(b))=e
Fn1293(m,b+8)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if e==0{goto d
}
c=Fn37997(m,e)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
h=d+20
if c!=0{goto e
}
f:q=0
*_u8(a,uint32(c+h))=uint8(q)
Fn1294(m,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
g=d
b:m.G0=b+16
return g
c:f=0
Fn10898(m,f,2,9068725,f)
a=m.M
j=m.ExcPending
if j==0{g=f
goto b
}
a:return 0
d:g=0
goto b
e:base.MemoryCopy(m,h,e,c)
goto f
}
func Fn1365(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,b,r,s,t,c,g,h,u,v,w,x,d,i,j,e int32
var y,f,k,l,n,o,z,A,B,p,C,D,E int32
q=m.G0
b=q-32
m.G0=b
r= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+20)=b+28
*_i32(a,uint32(b)+16)=b+24
s=Fn11538(m,r,8635180,b+16)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s== -1{goto b
}
c= *_i32(a,uint32(l0)+16)
g=c-16
h= *_i32(a,uint32(g))
if h==0{goto d
}
x= *_i32(a,uint32(h))
d= *_i32(a,uint32(b)+24)
if d==0{goto e
}
i=1
j=0
e=Fn15204(m,d,-1,j)
a=m.M
if e==j{f=i
goto c
}
if d==e{f=i
goto c
}
y=int32(*_u8(a,uint32(e)))
f=base.B2i32(y&255!=0)
c:k=f
f:if k!=0{goto g
}
B= *_i32(a,uint32(b)+24)
p=Fn15384(m,x,B)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if p==0{goto h
}
Fn1735(m,p,l1,g)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
b:m.G0=b+32
return
a:return
d:u= *_i32(a,uint32(c)+16)
v= *_i32(a,uint32(u)+4)
*_i32(a,uint32(b))=v
Fn13876(m,0,9202913,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
e:k= -1
goto f
g:l= *_i32(a,uint32(c-12))
if l!=0{goto i
}
j:o=10401464
k:z=int32(*_u8(a,uint32(o)+9))
Fn1428(m,5,z)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
i:n= *_i32(a,uint32(l)+4)
if n!=0{o=n
goto k
}
goto j
h:Fn1428(m,11,1)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
goto b
}
func Fn1385(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,f,b,g,k,v,d,l,n,o,p,w,x,q,r,y int32
var z,h,i,c,j,A,s,B,C,t,u int32
_=w
e=0
if l2==e{goto d
}
f= *_i32(a,uint32(l0))
b=f-16
g=0
if b==g{d=g
goto b
}
k= *_i32(a,uint32(b))
if k==0{d=g
goto b
}
v= *_i32(a,uint32(k))
d=v
b:if d==0{goto e
}
l=f-12
n= *_i32(a,uint32(l))
o= *_i32(a,uint32(n)+8)
p=int32(*_u8(a,uint32(n)+24))
w=Fn444(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
q= *_i32(a,uint32(l))
r= *_i32(a,uint32(q)+4)
*_i32(a,uint32(q)+4)=0
y=Fn446(m,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y==0{h=p
i=r
c=o
goto c
}
*_i32(a,uint32(d))=0
h=p
i=r
c=o
c:j=f-12
*_i32(a,uint32(j))=0
Fn445(m,b,l2)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
s= *_i32(a,uint32(j))
*_u8(a,uint32(s)+24)=uint8(h)
*_i32(a,uint32(s)+4)=i
Fn443(m,b,l2,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if c!=0{goto f
}
g: *_i32(a,uint32(l1)+8)=3
return
d: *_i32(a,uint32(l1)+8)=2
return
e:h=1
i=e
c=e
goto c
a:return
f:C= *_i32(a,uint32(j))
t=c+1
if t!=0{goto h
}
u=c
i: *_i32(a,uint32(C)+8)=u
goto g
h:u=t
goto i
}
func Fn1393(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,b,i,j,k,l,c,d,e,n,o,p,q,f,r,s int32
var g int64
h=m.G0
b=h-32
m.G0=b
*_i64(a,uint32(b)+24)=0
i= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+16)=b+24
j=Fn11538(m,i,8784403,b+16)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j== -1{goto b
}
g= *_i64(a,uint32(b)+24)
if uint64(g-2147483648)<=18446744069414584319{goto c
}
c= *_i32(a,uint32(l0)+16)
d=c-16
e= *_i32(a,uint32(d))
if e==0{goto d
}
q= *_i32(a,uint32(e))
f=Fn1392(m,q,d,g)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if f<0{goto e
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(f)
b:m.G0=b+32
return
a:return
c:Fn11511(m,1,8959646,0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto b
d:n= *_i32(a,uint32(c)+16)
o= *_i32(a,uint32(n)+4)
*_i32(a,uint32(b))=o
Fn13876(m,0,9202913,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
e:Fn1428(m,13,1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
goto b
}
func Fn1478(m*base.Module,l0 int32,l1 int32){a:=m.M
var w,d,x,y,i,c,z,A,B,C,j,f,k,D,b,E int32
var l,n,F,o,g,G,p,q,H,r,I,e,s,t,u,J int32
var K,h,L,v,N int32
w=m.G0
d=w-16
m.G0=d
x= *_i32(a,uint32(l0)+28)
if x!=0{goto g
}
i= *_i32(a,uint32(l0)+16)
c=i-16
z= *_i32(a,uint32(c))
if z==0{goto h
}
j=7
f=0
if c==f{b=f
goto d
}
k= *_i32(a,uint32(c))
if k==0{b=f
goto d
}
D= *_i32(a,uint32(k))
b=D
d:E= *_i32(a,uint32(b)+4)
l=E-5
if uint32(l)<=13{goto i
}
j:F= *_i32(a,uint32(b)+32)
o=base.B2i32(F==0)
k:if o!=0{e=j
goto a
}
g= *_i32(a,uint32(b)+20)
if g==0{goto l
}
G= *_i32(a,uint32(g)+4)
p=G-5
if uint32(p)<=13{goto m
}
n:H= *_i32(a,uint32(g)+32)
r=base.B2i32(H==0)
o:if r!=0{e=j
goto a
}
I= *_i32(a,uint32(b)+20)
if I!=0{goto p
}
e=8
a:s= *_i32(a,uint32(c)+4)
if s!=0{goto q
}
e:u=10401464
r:J=int32(*_u8(a,uint32(u)+9))
Fn1428(m,e,J)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
c:m.G0=d+16
return
g:Fn11501(m)
a=m.M
y=m.ExcPending
if y==0{goto c
}
b:return
h:A= *_i32(a,uint32(i)+16)
B= *_i32(a,uint32(A)+4)
*_i32(a,uint32(d))=B
Fn13876(m,0,9202913,d)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
goto c
p:h= *_i32(a,uint32(c)+4)
if h==0{goto f
}
L= *_i32(a,uint32(h)+8)
v=L+1
if v==0{goto f
}
*_i32(a,uint32(h)+8)=v
f:Fn15401(m,b)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
goto c
i:n=1
if int32(base.Ui32(int32(16035))>>(uint(l)%32))&n!=0{o=n
goto k
}
goto j
l:e=8
goto a
m:q=1
if int32(base.Ui32(int32(16035))>>(uint(p)%32))&q!=0{r=q
goto o
}
goto n
q:t= *_i32(a,uint32(s)+4)
if t!=0{u=t
goto r
}
goto e
goto e
}
func Fn1592(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,g,k,b,l,c,n,h,d,o,i,p,q,r,s,t int32
var u,v,w,x,y,f,z,j int32
_=u
e=0
if l0==e{b=e
goto d
}
g= *_i32(a,uint32(l0))
if g==0{b=e
goto d
}
k= *_i32(a,uint32(g))
b=k
d:if b==0{goto g
}
c= *_i32(a,uint32(b)+4)
if 8<uint32(c){goto b
}
n=int32(*_u8(a,uint32(l1)+8))
if n==1{goto h
}
h=l1
i:d= *_i32(a,uint32(h))
if int32(1)<<(uint(c)%32)&408==0{goto j
}
e:x= *_i32(a,uint32(d)+16)
Fn15428(m,b,d+20,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
b:f= *_i32(a,uint32(l0)+4)
if f==0{goto f
}
z= *_i32(a,uint32(f)+8)
j=z+1
if j==0{goto f
}
*_i32(a,uint32(f)+8)=j
f:return 0
g:Fn1428(m,11,1)
a=m.M
l=m.ExcPending
if l==0{return-1
}
a:return 0
h:h=28094516
goto i
j:if c==1{goto c
}
if c!=2{goto b
}
Fn1305(m,l0,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
i= *_i32(a,uint32(l0)+4)
if i==0{goto c
}
p=int32(*_u8(a,uint32(i)+24))
if p!=2{goto c
}
Fn1784(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(d)+16)
s=Fn15385(m,d+20,r)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u=Fn15399(m,b,s)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
c:Fn1784(m,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto e
goto e
}
func Fn1799(m*base.Module,l0 int32,l1 int32){a:=m.M
var w,x,y,j,z,k,b,A,c,l,B,C,n,D,o,E int32
var p,q,e,F,r,g,d,s,G,H,I,J,K,t,h,u int32
var i,v,L,N int32
var f,O,P int64
w=m.G0
x=m.G4
if w-x<65536{goto h
}
y=m.G0
m.G0=y-32
j= *_i32(a,uint32(l0)+72)
if j==0{goto a
}
z= *_i32(a,uint32(j)+24)
if z==0{goto a
}
k= *_i32(a,uint32(l1)+12)
if k==0{goto a
}
b=k
d:A= *_i32(a,uint32(b)+4)
if A!=1{goto e
}
c= *_i32(a,uint32(l0)+72)
if c!=0{goto i
}
j:t= *_i32(a,uint32(b)+12)
if t!=0{b=t
goto d
}
e:h=b
k:u= *_i32(a,uint32(h)+24)
if u!=0{b=u
goto d
}
i= *_i32(a,uint32(h)+20)
if i==l1{goto a
}
if i!=0{h=i
goto k
}
v=0
Fn13876(m,v,9479599,v)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
a:N=m.G0
m.G0=N+32
return
h:base.Wasm_trap_unreachable()
for{}
i:f=base.I64_rotl(base.I64_extend_i32_u(b),int64(60))
l=0
B=int32(*_u8(a,uint32(c)+8))
if B&4!=0{goto l
}
o= *_i32(a,uint32(c)+16)
E= *_i32(a,uint32(c)+12)
p= *_i32(a,uint32(o+(E|base.I32_wrap_i64(f))<<2))
if p== -1{g=l
goto c
}
q=p
m:e=q+o
P= *_i64(a,uint32(e)+16)
if P!=f{goto f
}
F= *_i32(a,uint32(e)+24)
if F!=0{goto f
}
d=e
g:if d!=0{goto n
}
o:K= *_i32(a,uint32(b)+4)
if K!=1{goto e
}
goto j
c:d=g
goto g
l:O=int64(*_u32(a,uint32(c)+20))
if uint64(f)<uint64(O){goto p
}
q:d=0
goto g
p:C= *_i32(a,uint32(c)+16)
n=C+base.I32_wrap_i64(f)<<4
D=int32(*_u8(a,uint32(n)+8))
if D!=0{g=n
goto c
}
goto q
r:g=l
goto c
f:r= *_i32(a,uint32(e)+12)
if r!= -1{q=r
goto m
}
goto r
n:s= *_i32(a,uint32(d))
G= *_i32(a,uint32(l0)+72)
Fn13308(m,G,d)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
Fn1799(m,l0,s)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
Fn15359(m,s)
a=m.M
J=m.ExcPending
if J==0{goto o
}
b:return
}
func Fn2160(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,b,k,l,n,e,d,o,p,q,f,g,h,c,r,s int32
var t,u,v,i,w,x int32
var y int64
j=m.G0
b=j-16
m.G0=b
k= *_i32(a,uint32(l0)+28)
if k!=0{goto c
}
n= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(n-8))
d=Fn1921(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(e))
y=int64(*_u32(a,uint32(p)+12))
Fn1924(m,d,y)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
f= *_i32(a,uint32(e))
g= *_i32(a,uint32(f)+8)
if g!=0{goto d
}
e:if d!=0{goto f
}
*_i32(a,uint32(l1)+8)=1
b:m.G0=b+16
return
c:Fn11501(m)
a=m.M
l=m.ExcPending
if l==0{goto b
}
a:return
d:h= *_i32(a,uint32(f))
c=h
g:r=int32(*_u8(a,uint32(c+8)))
if r!=0{goto h
}
i:i=c+32
if uint32(i)<uint32(h+g<<5){c=i
goto g
}
goto e
h:s=Fn2003(m,c,c+16)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(b)+8)=776
*_i32(a,uint32(b))=s
Fn1929(m,d,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn13803(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto i
f:w=Fn1992(m,d)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=w
goto b
}
func Fn2300(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,n,b,i,j,d,k,o,p,e,f,q,r,h,l,s int32
var g int32
c=0
n=m.G0
b=n-16
m.G0=b
*_i32(a,uint32(b)+12)=c
*_i32(a,uint32(b)+8)=c
*_i32(a,uint32(b)+4)=1
*_u16(a,uint32(b)+2)=uint16(c)
*_u16(a,uint32(b))=uint16(c)
i= *_i32(a,uint32(l0))
j= *_i32(a,uint32(i)+12)
if j==i{goto b
}
d=j
k=c
c:o= *_i32(a,uint32(d))
p= *_i32(a,uint32(d)+4)
e=0
f=Fn2301(m,l0,o,p,l1,e,l2,l3,e,b,b+2,b+12,b+8,b+4,e,e)
a=m.M
q=m.ExcPending
if q!=0{goto d
}
switch f+1{case 0:g=f
goto a
case 1:h=k
goto e
default:}
r=int32(*_u8(a,uint32(l0)+40))
if r&32==0{g=f
goto a
}
h=f
e:l= *_i32(a,uint32(d)+12)
s= *_i32(a,uint32(l0))
if l!=s{d=l
k=h
goto c
}
g=h
a:m.G0=b+16
return g
b:g=0
goto a
d:return 0
}
func Fn2415(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,k,b,l,f,n,g,o,p,h,q,i,r,s,t,u int32
var e,j,v,w,x,d int32
c=0
k=m.G0
b=k-4128
m.G0=b
l=Fn37992(m,l1,9836296)
a=m.M
f=l+l1
n=int32(*_u8(a,uint32(f)))
if n!=0{goto d
}
g=c
e:if g!=0{d=c
goto a
}
if l3==0{goto c
}
o=int32(*_u8(a,uint32(l3)))
if o==0{goto c
}
if uint32(l2+l4-4093)<4294963199{d=c
goto a
}
p=Fn37992(m,l3,9836296)
a=m.M
h=p+l3
q=int32(*_u8(a,uint32(h)))
if q!=0{goto f
}
i=0
g:if i!=0{d=c
goto a
}
*_i32(a,uint32(b)+20)=l3
*_i32(a,uint32(b)+16)=l1
r=Fn11086(m,b+32,4096,9834667,b+16)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
e=r
h:j=0
*_i32(a,uint32(l0)+uint32(_consts[6]))=j
*_u8(a,uint32(l0)+148)=uint8(j)
v= *_i32(a,uint32(l0))
w=Fn2414(m,l0,v,b+32,e)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
d=base.B2i32(w==e)
a:m.G0=b+4128
return d
d:g=f
goto e
c:if uint32(l2-4094)<4294963199{d=c
goto a
}
*_i32(a,uint32(b))=l1
t=Fn11086(m,b+32,4096,9834883,b)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
e=t
goto h
f:i=h
goto g
b:return 0
}
func Fn2713(m*base.Module,l0 int32){a:=m.M
var d,p,b,e,q,r,s,f,t,u,g,v,h,w,i,c int32
var j,x,y,z,k,A,B,l,C,n,D,o,E,F int32
d= *_i32(a,uint32(l0))
if d!=0{goto c
}
d:h= *_i32(a,uint32(l0)+uint32(_consts[7]))
if h!=0{goto e
}
f:n= *_i32(a,uint32(l0)+uint32(_consts[8]))
if n!=0{goto g
}
h:o= *_i32(a,uint32(l0)+uint32(_consts[9]))
if o!=0{goto i
}
b:Fn11415(m,l0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
return
c:p= *_i32(a,uint32(l0)+8)
if 0<p{goto j
}
g=d
k:Fn11415(m,g)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto d
j:b=0
e=0
l:q= *_i32(a,uint32(l0))
r= *_i32(a,uint32(q+b))
Fn11415(m,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
f=e+1
t= *_i32(a,uint32(l0)+8)
if f<t{b=b+4
e=f
goto l
}
u= *_i32(a,uint32(l0))
g=u
goto k
a:return
e:w= *_i32(a,uint32(l0)+8)
if 0<w{goto m
}
l=h
n:Fn11415(m,l)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto f
m:i=0
c=i
j=i
o:x= *_i32(a,uint32(l0)+uint32(_consts[7]))
y= *_i32(a,uint32(x+c))
Fn11415(m,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
k=j+1
A= *_i32(a,uint32(l0)+8)
if k<A{c=c+4
j=k
goto o
}
B= *_i32(a,uint32(l0)+uint32(_consts[7]))
l=B
goto n
g:Fn11415(m,n)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto h
i:Fn11415(m,o)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
goto b
}
func Fn2723(m*base.Module,l0 int32,l1 int32)int32{var b,l,f,c,d,g,a,e,h,i,n,o,j,p,q,k int32
b=int32(uint32(l1)>>24)&127
if b==0{k=l1
goto a
}
if b==127{goto b
}
l=127
f=int32(uint32(l0)>>24)&l
if f==l{k=l1
goto a
}
c=127
d=base.I32_div_u_s((f^c)*b,c)
g=16
a=255
e=b^c
h=65535
i=d+e
n=base.I32_div_u_s((d*(int32(uint32(l0)>>(uint(g)%32))&a)+e*(int32(uint32(l1)>>(uint(g)%32))&a))&h,i)
o=base.I32_div_u_s(b*f,c)
j=8
p=base.I32_div_u_s((int32(uint32(l0)>>(uint(j)%32))&a*d+e*(int32(uint32(l1)>>(uint(j)%32))&a))&h,i)
q=base.I32_div_u_s((l0&a*d+e*(l1&a))&h,i)
k=n<<(uint(g)%32)+o<<24+p<<(uint(j)%32)+q
a:return k
b:return l0
}
func Fn2944(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,g,n int64
var c,b,h,d,i,j,f,k,l int32
e= *_i64(a,uint32(l0)+64)
g=e+base.I64_extend_i32_u(l2)<<3
*_i64(a,uint32(l0)+64)=g
c=int32(uint32(base.I32_wrap_i64(e))>>3)&127
if uint64(g)<uint64(e){n= *_i64(a,uint32(l0)+72)
*_i64(a,uint32(l0)+72)=n+1
}else{}
b=128-c
if uint32(b)<=uint32(l2){h=l0+80
if b!=0{base.MemoryCopy(m,h+c,l1,b)
}else{}
Fn2945(m,l0,h)
a=m.M
if uint32(c^255)<uint32(l2){d=b
for{Fn2945(m,l0,l1+d)
a=m.M
i=d+128
if uint32(d+255)<uint32(l2){d=i
continue
}
break
break
}
j=i
}else{j=b
}
f=j
k=0
}else{f=0
k=c
}
l=l2-f
if l!=0{base.MemoryCopy(m,l0+k+80,l1+f,l)
}else{}
return
}
func Fn3125(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,b,i,j,d,k,e,l,n,o,p,f,q,c int32
var g,r int64
var s float64
h=m.G0
b=h-16
m.G0=b
g=0
*_i64(a,uint32(b)+8)=g
*_i64(a,uint32(b))=g
i=int32(*_u8(a,uint32(l0)+8))
if i!=6{goto c
}
e= *_i32(a,uint32(l0))
l= *_i32(a,uint32(e)+16)
n=Fn3134(m,e+20,int32(uint32(l)>>1),b+8,b)
a=m.M
o=m.ExcPending
if o!=0{goto d
}
switch n{case 0:goto e
default:c=l1
case 4:goto f
case 5:goto g
}
b:m.G0=b+16
return c
a:c=l0
goto b
c:j=int32(*_u8(a,uint32(l0)+9))
if j==0{goto a
}
d= *_i32(a,uint32(l0))
k= *_i32(a,uint32(d))
*_i32(a,uint32(d))=k+1
goto a
e:p=int32(*_u8(a,uint32(l0)+9))
if p==0{goto a
}
f= *_i32(a,uint32(l0))
q= *_i32(a,uint32(f))
*_i32(a,uint32(f))=q+1
goto a
g: *_i32(a,uint32(l1)+8)=5
s= *_f64(a,uint32(b))
*_f64(a,uint32(l1))=s
c=l1
goto b
f: *_i32(a,uint32(l1)+8)=4
r= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l1))=r
c=l1
goto b
d:return 0
}
func Fn3215(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,j,b,c,k,l,n,o,e,p,q,r,f,s,d int32
var g,t,u,v,w,x int32
h=m.G0
i=m.G4
if h-i<65536{goto c
}
j=m.G0
b=j-32
m.G0=b
c=0
*_u8(a,uint32(b)+31)=uint8(c)
*_i32(a,uint32(b)+24)=c
Fn3096(m,c)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(l0)+28)
n=int32(*_u8(a,uint32(l0)+24))
o= *(*int32)(unsafe.Add(a,_consts[10]))
*_i32(a,uint32(b)+4)=o
*_i32(a,uint32(b))=b+24
*_i32(a,uint32(b)+8)=b+31
if n==8{goto d
}
e=0
e:p=Fn11539(m,l,e,9140414,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p== -1{goto b
}
r= *_i32(a,uint32(b)+24)
f= *_i32(a,uint32(r))
Fn3096(m,f-32)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
d= *_i32(a,uint32(f-24))
if d==0{goto f
}
u=int32(*_i8(a,uint32(b)+31))
v= *_i32(a,uint32(d))
w= *_i32(a,uint32(v)+52)
m.T0[w].(func(*base.Module,int32,int32))(m,d,u)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b:m.G0=b+32
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:e=l0+16
goto e
f:g=0
Fn13876(m,g,8656298,g)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
goto b
}
func Fn3669(m*base.Module,l0 int32){a:=m.M
var h,i,j,d,b,k,e,l,n,o,p,c,q,f,r,s int32
var t,u int32
var g,v int64
_=u
h= *_i32(a,uint32(l0))
Fn35935(m,h)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(l0))=0
j= *_i32(a,uint32(l0)+4)
if j!=0{goto d
}
e:u=27983320
v= *(*int64)(unsafe.Add(a,_consts[11]))
*(*int64)(unsafe.Add(a,_consts[11]))=v-1
return
a:return
d:d=l0+4
b= *_i32(a,uint32(l0)+16)
if b==0{goto c
}
k= *_i32(a,uint32(b))
e=k-1
*_i32(a,uint32(b))=e
if e==0{goto f
}
n= *_i32(a,uint32(b)+4)
if n&-1008!=0{goto c
}
Fn13207(m,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
c:Fn11603(m,d)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
c= *_i32(a,uint32(l0)+20)
if c==0{goto b
}
q= *_i32(a,uint32(c))
f=q-1
*_i32(a,uint32(c))=f
if f==0{goto g
}
s= *_i32(a,uint32(c)+4)
if s&-1008!=0{goto b
}
Fn13207(m,c)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b: *_i32(a,uint32(d)+16)=0
g=0
*_i64(a,uint32(d)+8)=g
*_i64(a,uint32(d))=g
goto e
f:Fn13596(m,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto c
g:Fn13596(m,c)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
goto b
}
func Fn3753(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var n,b,o,p,d,g,h,c,i,j,e,k,f,l,q int32
n= *_i32(a,uint32(l0))
b=Fn3761(m,n)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
if b!=0{goto c
}
d:return
a:l= *_i32(a,uint32(f)+12)
if l!=0{goto e
}
f: *_i32(a,uint32(f)+12)=b
q= *_i32(a,uint32(f)+16)
*_i32(a,uint32(b)+16)=q
return
b:return
c: *_i32(a,uint32(b))=l3
*_i32(a,uint32(b)+20)=l2
p= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=p+1
d= *_i32(a,uint32(l1))
if d==0{*_i32(a,uint32(l1))=b
goto d
}
g= *_i32(a,uint32(d)+20)
if g==l2{goto g
}
h=g
c=d
h:if uint32(h)<uint32(l2){goto i
}
j= *_i32(a,uint32(c)+8)
if j==0{goto j
}
e=j
k:k= *_i32(a,uint32(e)+20)
if k!=l2{h=k
c=e
goto h
}
f=e
goto a
g:f=d
goto a
j: *_i32(a,uint32(b)+16)=c
*_i32(a,uint32(c)+8)=b
return
i:i= *_i32(a,uint32(c)+4)
if i!=0{e=i
goto k
}
*_i32(a,uint32(b)+16)=c
*_i32(a,uint32(c)+4)=b
return
e: *_i32(a,uint32(b)+12)=l
goto f
}
func Fn4095(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,f,c,d,g,n,h,o,i,j,k,l,e int32
b=l3
f=254
c= *_i32(a,uint32(l1))
if uint32(l2)<uint32(c+2){e=f
goto a
}
if uint32(b)<=65535{goto b
}
if uint32(l2)<uint32(c+4){e=f
goto a
}
d=1
*_i32(a,uint32(l1))=c+d
g=b-65536
n=int32(uint32(g)>>10)
*_u8(a,uint32(c))=uint8(n)
h= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=h+d
o=int32(uint32(g)>>18)|216
*_u8(a,uint32(h))=uint8(o)
i= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=i+d
*_u8(a,uint32(i))=uint8(b)
j=int32(uint32(b)>>8)&3|220
k=4
c:l= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=l+1
*_u8(a,uint32(l))=uint8(j)
e=k
a:return base.I32_extend8_s(e)
b: *_i32(a,uint32(l1))=c+1
*_u8(a,uint32(c))=uint8(b)
j=int32(uint32(b)>>8)
k=2
goto c
}
func Fn4395(m*base.Module){a:=m.M
var l,t,b,g,u,n,v,w,c,h,x,d,o,y,p,i int32
var j,z,q,k,r,e,f,s,A int32
l=0
t= *(*int32)(unsafe.Add(a,_consts[12]))
if t==l{goto c
}
b= *(*int32)(unsafe.Add(a,_consts[13]))
if b==0{goto c
}
g=Fn11465(m,b,4,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
n=b<<2
if n==0{e=b
f=g
goto b
}
v= *(*int32)(unsafe.Add(a,_consts[12]))
base.MemoryCopy(m,g,v,n)
e=b
f=g
b:s= *(*int32)(unsafe.Add(a,_consts[14]))
if s!=0{goto f
}
d: *(*int32)(unsafe.Add(a,_consts[15]))=e
*(*int32)(unsafe.Add(a,_consts[14]))=f
return
c:w= *(*int32)(unsafe.Add(a,_consts[16]))
c= *(*int32)(unsafe.Add(a,_consts[17]))
h=Fn11465(m,c,4,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if c==0{goto g
}
d=l
o=c
h:y= *_i32(a,uint32(d+w))
p= *(*int32)(unsafe.Add(a,_consts[18]))
if p==0{goto i
}
i=p
j=27819700
j:z= *_i32(a,uint32(i))
if z==y{goto k
}
q= *_i32(a,uint32(j))
if q!=0{i=q
j=j+4
goto j
}
k=0
e: *_i32(a,uint32(d+h))=k
r=o-1
if r!=0{d=d+4
o=r
goto h
}
e=c
f=h
goto b
a:return
g:e=0
f=h
goto b
i:k=0
goto e
k:k=i
goto e
f:Fn11415(m,s)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto d
goto d
}
func Fn4494(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,h,b,i,j,k,l,n,c,o,f,e,p,q,r,g int32
var s int32
var t int64
_=k
d=0
h=m.G0
b=h-32
m.G0=b
*(*int32)(unsafe.Add(a,_consts[19]))=d
*_i32(a,uint32(b)+24)=d
*_u8(a,uint32(b)+28)=uint8(d)
*_i32(a,uint32(b)+8)=9582293
i= *(*int32)(unsafe.Add(a,_consts[20]))
*_i32(a,uint32(b)+12)=i
t= *(*int64)(unsafe.Add(a,_consts[21]))
*_i64(a,uint32(b)+16)=t
j= *(*int32)(unsafe.Add(a,_consts[22]))
k=Fn11225(m,j,0,d)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *(*int32)(unsafe.Add(a,_consts[22]))
c=Fn11229(m,n,-1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if c!=0{goto c
}
f=0
d:e=Fn4493(m,b+8,l1,f)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if c==0{goto b
}
q=int32(*_u8(a,uint32(c)+4))
if q&64!=0{goto b
}
r= *_i32(a,uint32(c))
g=r-1
*_i32(a,uint32(c))=g
if g!=0{goto b
}
Fn11415(m,c)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b: *(*int32)(unsafe.Add(a,_consts[23]))=e
if e!=0{goto e
}
f:m.G0=b+32
return
a:return
c:f=c+20
goto d
e: *(*int32)(unsafe.Add(a,_consts[19]))=e
goto f
}
func Fn4519(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,b,k,l,n,c,f,o,g,p,q,r,h int32
var d,s,e,i int64
j=m.G0
b=j-16
m.G0=b
k= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+8
l=Fn11538(m,k,8805266,b)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
if l== -1{goto c
}
c= *(*int32)(unsafe.Add(a,_consts[24]))
f=int32(*_u8(a,uint32(c)+80))
d= *_i64(a,uint32(b)+8)
if d<0{goto e
}
if f&255==6{i=d
goto d
}
h=base.I32_wrap_i64(d)
f: *_i32(a,uint32(c)+92)=h
*_i32(a,uint32(l1)+8)=3
c:m.G0=b+16
return
b:return
a:Fn11511(m,1,8961243,0)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
goto c
d:g=base.I32_wrap_i64(i)
p= *_i32(a,uint32(c)+72)
q= *_i32(a,uint32(p)+16)
if uint32(g)<=uint32(q){h=g
goto f
}
goto a
e:if f&255!=6{goto a
}
o= *_i32(a,uint32(c)+72)
s=int64(*_u32(a,uint32(o)+16))
e=d+s
*_i64(a,uint32(b)+8)=e
if e<0{goto a
}
i=e
goto d
}
func Fn4691(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{c:=m.M
var o,p,d,j,q,k,r,l,n,t,e,s,g,a,b,h int32
var i,f int32
o=0
p=base.B2i32(l3!=o)
d= *(*int32)(unsafe.Add(c,uint32(l0)))
j= *(*int32)(unsafe.Add(c,uint32(l1)))
q=j& -2
k=d+q
if q==o{goto c
}
if l3==0{a=l2
b=d
h=p
goto a
}
r=l2+l3<<2
l=l2
n=d
d:t=int32(*(*uint16)(unsafe.Add(c,uint32(n))))
*(*int32)(unsafe.Add(c,uint32(l)))=t
e=l+4
s=base.B2i32(uint32(e)<uint32(r))
g=n+2
if uint32(k)<=uint32(g){a=e
b=g
h=s
goto a
}
if uint32(e)<uint32(r){l=e
n=g
goto d
}
a=e
b=g
h=s
a:if b!=k{i=a
f=b
goto b
}
if j&1==0{i=a
f=b
goto b
}
if h==0{i=a
f=b
goto b
}
*(*int32)(unsafe.Add(c,uint32(a)))= -1
i=a+4
f=k+1
b: *(*int32)(unsafe.Add(c,uint32(l0)))=f
*(*int32)(unsafe.Add(c,uint32(l1)))=d+j-f
return(i-l2)>>2
c:a=l2
b=d
h=p
goto a
}
func Fn4698(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var aV,aa,A,W,ab,I,ac,j,b,ad,aW,ae,af,ag,aX,ah int32
var ai,k,w,aj,l,f,J,B,K,ak,C,X,al,L,am,n int32
var c,an,aY,ao,ap,aq,aZ,ar,as,o,x,at,p,g,N,D int32
var O,Y,au,av,aw,ax,ay,az,aA,E,Z,aB,P,aC,q,d int32
var aD,a0,aE,aF,aG,a1,aH,aI,r,y,aJ,s,h,Q,F,R int32
var aK,S,aL,G,aM,T,aN,t,e,aO,a2,aP,aQ,aR,a3,aS int32
var aT,u,z,aU,v,i,U,H,V int32
aV= *_i32(a,uint32(l4))
switch aV-1{case 0:goto r
case 1:goto s
default:}
Y= *_i32(a,uint32(l1))
if uint32(Y)<2{goto m
}
au= *_i32(a,uint32(l0))
av=au+2
aw=int32(*_u16(a,uint32(au)))
ax=8
ay=(aw<<(uint(ax)%32)|int32(uint32(aw)>>(uint(ax)%32)))&65535
if ay==65534{goto t
}
if ay!=65279{goto m
}
*_i32(a,uint32(l0))=av
*_i32(a,uint32(l1))=Y-2
m:az=1
*_i32(a,uint32(l4))=az
aA=base.B2i32(uint32(az)<uint32(l3))
E= *_i32(a,uint32(l0))
Z= *_i32(a,uint32(l1))
aB=Z& -2
P=E+aB
if aB==0{goto u
}
if uint32(l3)<2{s=E
h=l2
Q=aA
goto a
}
aC=l2+l3<<2-4
q=E
d=l2
v:aD=q+2
a0=int32(*_u8(a,uint32(q)+1))
aE=int32(*_u8(a,uint32(q)))
aF=a0|aE<<8
switch aE&252-216{case 0:goto w
default:case 4:goto b
}
*_i32(a,uint32(d))=aF
x:r=d+4
y=aD
n:aJ=base.B2i32(uint32(r)<uint32(aC))
if uint32(P)<=uint32(y){s=y
h=r
Q=aJ
goto a
}
if uint32(r)<uint32(aC){q=y
d=r
goto v
}
s=y
h=r
Q=aJ
a:if s!=P{F=s
R=h
goto c
}
if Z&1==0{F=s
R=h
goto c
}
if Q==0{F=s
R=h
goto c
}
*_i32(a,uint32(h))= -1
F=P+1
R=h+4
c: *_i32(a,uint32(l0))=F
*_i32(a,uint32(l1))=E+Z-F
return(R-l2)>>2
s:ak=base.B2i32(1<uint32(l3))
C= *_i32(a,uint32(l0))
X= *_i32(a,uint32(l1))
al=X& -2
L=C+al
if al==0{goto y
}
if uint32(l3)<2{p=C
g=l2
N=ak
goto d
}
am=l2+l3<<2-4
n=C
c=l2
z:an=n+2
aY=int32(*_u8(a,uint32(n)))
ao=int32(*_u8(a,uint32(n)+1))
ap=aY|ao<<8
switch ao&252-216{case 0:goto A
default:case 4:goto e
}
*_i32(a,uint32(c))=ap
B:o=c+4
x=an
o:at=base.B2i32(uint32(o)<uint32(am))
if uint32(L)<=uint32(x){p=x
g=o
N=at
goto d
}
if uint32(o)<uint32(am){n=x
c=o
goto z
}
p=x
g=o
N=at
d:if p!=L{D=p
O=g
goto f
}
if X&1==0{D=p
O=g
goto f
}
if N==0{D=p
O=g
goto f
}
*_i32(a,uint32(g))= -1
D=L+1
O=g+4
f: *_i32(a,uint32(l0))=D
*_i32(a,uint32(l1))=C+X-D
return(O-l2)>>2
r:aa=base.B2i32(1<uint32(l3))
A= *_i32(a,uint32(l0))
W= *_i32(a,uint32(l1))
ab=W& -2
I=A+ab
if ab==0{goto C
}
if uint32(l3)<2{l=A
f=l2
J=aa
goto g
}
ac=l2+l3<<2-4
j=A
b=l2
D:ad=j+2
aW=int32(*_u8(a,uint32(j)+1))
ae=int32(*_u8(a,uint32(j)))
af=aW|ae<<8
switch ae&252-216{case 0:goto E
default:case 4:goto h
}
*_i32(a,uint32(b))=af
F:k=b+4
w=ad
p:aj=base.B2i32(uint32(k)<uint32(ac))
if uint32(I)<=uint32(w){l=w
f=k
J=aj
goto g
}
if uint32(k)<uint32(ac){j=w
b=k
goto D
}
l=w
f=k
J=aj
g:if l!=I{B=l
K=f
goto i
}
if W&1==0{B=l
K=f
goto i
}
if J==0{B=l
K=f
goto i
}
*_i32(a,uint32(f))= -1
B=I+1
K=f+4
i: *_i32(a,uint32(l0))=B
*_i32(a,uint32(l1))=A+W-B
return(K-l2)>>2
C:l=A
f=l2
J=aa
goto g
h: *_i32(a,uint32(b))= -1
goto F
E:if uint32(I)<=uint32(ad){goto h
}
ag=j+4
aX=int32(*_u8(a,uint32(j)+3))
ah=int32(*_u8(a,uint32(j)+2))
ai=aX|ah<<8
switch ah&252-216{case 0:goto h
default:case 4:goto G
}
*_i32(a,uint32(b)+4)=ai
*_i32(a,uint32(b))= -1
k=b+8
w=ag
goto p
G: *_i32(a,uint32(b))=af<<10&1047552|ai&1023+65536
k=b+4
w=ag
goto p
y:p=C
g=l2
N=ak
goto d
e: *_i32(a,uint32(c))= -1
goto B
A:if uint32(L)<=uint32(an){goto e
}
aq=n+4
aZ=int32(*_u8(a,uint32(n)+2))
ar=int32(*_u8(a,uint32(n)+3))
as=aZ|ar<<8
switch ar&252-216{case 0:goto e
default:case 4:goto H
}
*_i32(a,uint32(c)+4)=as
*_i32(a,uint32(c))= -1
o=c+8
x=aq
goto o
H: *_i32(a,uint32(c))=ap<<10&1047552|as&1023+65536
o=c+4
x=aq
goto o
t: *_i32(a,uint32(l0))=av
aK=2
*_i32(a,uint32(l4))=aK
S=Y-aK
*_i32(a,uint32(l1))=S
aL=base.B2i32(1<uint32(l3))
G= *_i32(a,uint32(l0))
aM=S& -2
T=G+aM
if aM==0{goto I
}
if uint32(l3)<2{v=G
i=l2
U=aL
goto j
}
aN=l2+l3<<2-4
t=G
e=l2
J:aO=t+2
a2=int32(*_u8(a,uint32(t)))
aP=int32(*_u8(a,uint32(t)+1))
aQ=a2|aP<<8
switch aP&252-216{case 0:goto K
default:case 4:goto k
}
*_i32(a,uint32(e))=aQ
L:u=e+4
z=aO
q:aU=base.B2i32(uint32(u)<uint32(aN))
if uint32(T)<=uint32(z){v=z
i=u
U=aU
goto j
}
if uint32(u)<uint32(aN){t=z
e=u
goto J
}
v=z
i=u
U=aU
j:if v!=T{H=v
V=i
goto l
}
if S&1==0{H=v
V=i
goto l
}
if U==0{H=v
V=i
goto l
}
*_i32(a,uint32(i))= -1
H=T+1
V=i+4
l: *_i32(a,uint32(l0))=H
*_i32(a,uint32(l1))=G+S-H
return(V-l2)>>2
u:s=E
h=l2
Q=aA
goto a
b: *_i32(a,uint32(d))= -1
goto x
w:if uint32(P)<=uint32(aD){goto b
}
aG=q+4
a1=int32(*_u8(a,uint32(q)+3))
aH=int32(*_u8(a,uint32(q)+2))
aI=a1|aH<<8
switch aH&252-216{case 0:goto b
default:case 4:goto M
}
*_i32(a,uint32(d)+4)=aI
*_i32(a,uint32(d))= -1
r=d+8
y=aG
goto n
M: *_i32(a,uint32(d))=aF<<10&1047552|aI&1023+65536
r=d+4
y=aG
goto n
I:v=G
i=l2
U=aL
goto j
k: *_i32(a,uint32(e))= -1
goto L
K:if uint32(T)<=uint32(aO){goto k
}
aR=t+4
a3=int32(*_u8(a,uint32(t)+2))
aS=int32(*_u8(a,uint32(t)+3))
aT=a3|aS<<8
switch aS&252-216{case 0:goto k
default:case 4:goto N
}
*_i32(a,uint32(e)+4)=aT
*_i32(a,uint32(e))= -1
u=e+8
z=aR
goto q
N: *_i32(a,uint32(e))=aQ<<10&1047552|aT&1023+65536
u=e+4
z=aR
goto q
}
func Fn4899(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,b,d,s,i,t,j,c,e,u,k,v int32
var f,l,n,o,g,p,q,r int64
h= *_i32(a,uint32(l0))
if h!=0{goto d
}
e:j= *_i32(a,uint32(l0)+8)
if j!=0{goto f
}
g:return
d:b=h
h:if l1==0{goto b
}
f= *_i64(a,uint32(b))
if f<=0{goto b
}
d=b+base.I32_wrap_i64(f)<<4
l=f+1
i:Fn13803(m,d)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
n=1
o=l-n
if uint64(n)<uint64(o){d=d-16
l=o
goto i
}
b:i= *_i32(a,uint32(b)+8)
Fn11415(m,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if i!=0{b=i
goto h
}
goto e
a:return
f:c=j
j:g= *_i64(a,uint32(c))
if 0<g{goto k
}
c:k= *_i32(a,uint32(c)+8)
Fn11415(m,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if k!=0{c=k
goto j
}
goto g
k:e=c+base.I32_wrap_i64(g)<<4
p=g+1
l:Fn13803(m,e)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
q=1
r=p-q
if uint64(q)<uint64(r){e=e-16
p=r
goto l
}
goto c
goto c
}
func Fn4929(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,b,i,s,t,u,e,c,d,f,j,g,v,h,w,x int32
var k,y,l,n,o,p,z,q int32
_=w
r=m.G0
b=r-16
m.G0=b
i= *_i32(a,uint32(l0)+16)
s= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
t=Fn11538(m,s,9223099,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t!= -1{goto b
}
c:m.G0=b+16
return
a:return
b:e= *_i32(a,uint32(b)+12)
if e!=0{goto d
}
q=2
e: *_i32(a,uint32(l1)+8)=q
goto c
d:c= *_i32(a,uint32(e)+16)
d=i-24688
f= *_i32(a,uint32(d))
if f!=0{goto f
}
h=c
g:w=Fn13743(m,d,h,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
k= *_i32(a,uint32(d))
y= *_i32(a,uint32(k)+16)
l=h
n=k
o=y
h:if c!=0{goto i
}
j:z= *_i32(a,uint32(d))
*_i32(a,uint32(z)+16)=l
q=3
goto e
f:j= *_i32(a,uint32(f)+16)
g=j+c
v= *_i32(a,uint32(i-24684))
if uint32(g)<uint32(v){l=g
n=f
o=j
goto h
}
h=g
goto g
i:p=20
base.MemoryCopy(m,n+o+p,e+p,c)
goto j
}
func Fn5036(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,j,e,k,b,l,d,f,n,o,p,c,g,q,r,s int32
var t,u,h,v int32
var w int64
_=q
i= *_i32(a,uint32(l0)+28)
if i!=0{goto c
}
e= *(*int32)(unsafe.Add(a,_consts[25]))
k=m.G0
b=k-48
m.G0=b
if e==0{goto d
}
l= *_i32(a,uint32(e))
d=e
f=l
e:n=Fn13257(m,f)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=n
p= *_i32(a,uint32(d))
if p!=0{goto f
}
b:m.G0=b+48
return
c:Fn11501(m)
a=m.M
j=m.ExcPending
if j==0{return
}
a:return
d: *_i64(a,uint32(b)+8)=0
d=b+8
f=0
goto e
f:c=0
g=0
g:w= *_i64(a,uint32(c+d+8))
*_i64(a,uint32(b))=w
q=Fn11088(m,b+16,25,8442292,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(c)+uint32(_consts[26]))
t= *_i32(a,uint32(c)+uint32(_consts[27]))
Fn11555(m,l1,s,t,b+16)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
h=g+1
v= *_i32(a,uint32(d))
if uint32(h)<uint32(v){c=c+8
g=h
goto g
}
goto b
goto b
}
func Fn5056(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,c,e,k,f,g,l,n,o,h,p,q,r,i,s,t int32
var b int32
var d int64
j=m.G0
c=j-16
m.G0=c
e= *_i32(a,uint32(l0))
if e!=0{goto c
}
d:f= -1
if l2!=0{b=f
goto a
}
g=0
Fn13876(m,g,8505515,g)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
b=f
a:m.G0=c+16
return b
e:n= *_i32(a,uint32(e))
o= *_i32(a,uint32(n))
h= *_i32(a,uint32(o))
p= *_i32(a,uint32(h)+864)
q= *_i32(a,uint32(p)+124)
d=m.T0[q].(func(*base.Module,int32)int64)(m,h)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if d== -1{goto f
}
if uint64(d)<=9223372036854775806{goto g
}
*_i64(a,uint32(c))=d
i=0
s=Fn13852(m,i,8442292,c)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=s
b=i
goto a
c:k= *_i32(a,uint32(e)+8)
if 1<uint32(k){goto e
}
goto d
b:return 0
f: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))= -1
b=0
goto a
g: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=d
b=0
goto a
}
func Fn5075(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,n,o,c,p,f,q,b,r,g,s,t,h,u,v,w int32
var d,x,i,j,y int32
var e,z,k int64
l=m.G0
n=m.G4
if l-n<65536{goto d
}
o=m.G0
m.G0=o-32
c= *_i32(a,uint32(l0))
if c!=0{goto e
}
f:if l2!=0{i= -1
goto b
}
f=0
Fn13876(m,f,8505515,f)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
j= -1
g:y=m.G0
m.G0=y+32
return j
d:base.Wasm_trap_unreachable()
for{}
b:j=i
goto g
h:b= *_i32(a,uint32(c))
r= *_i32(a,uint32(b)+60)
g=m.T0[r].(func(*base.Module,int32)int32)(m,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if g!=0{goto i
}
c: *_i32(a,uint32(l1)+8)=1
j:i=0
goto b
e:p= *_i32(a,uint32(c)+8)
if 1<uint32(p){goto h
}
goto f
a:return 0
k:v=Fn13254(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=v
d=h
e=0
l:z=int64(*_u32(a,uint32(d)))
Fn11558(m,l1,e,z)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
k=e+1
if base.I64_extend_i32_u(g)!=k{d=d+4
e=k
goto l
}
goto j
i:t= *_i32(a,uint32(b)+96)
h=m.T0[t].(func(*base.Module,int32)int32)(m,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if h!=0{goto k
}
goto c
goto c
}
func Fn5076(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,b,d,f,l,n,o,p,g,h,q,i,r,s,j,t int32
var u,c int32
var e int64
k=m.G0
b=k-32
m.G0=b
d= *_i32(a,uint32(l0))
if d==0{goto c
}
p= *_i32(a,uint32(d)+8)
if uint32(p)<=1{goto d
}
i= *_i32(a,uint32(d))
r= *_i32(a,uint32(i)+56)
e=m.T0[r].(func(*base.Module,int32)int64)(m,i)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
if uint64(e)<=9223372036854775806{goto e
}
*_i64(a,uint32(b)+16)=e
j=0
t=Fn13852(m,j,8442292,b+16)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=t
c=j
a:m.G0=b+32
return c
c:f= -1
if l2!=0{c=f
goto a
}
l= *_i32(a,uint32(l0)+24)
n= *_i32(a,uint32(l)+4)
*_i32(a,uint32(b))=n
Fn13876(m,0,9048228,b)
a=m.M
o=m.ExcPending
if o==0{c=f
goto a
}
b:return 0
d:g= -1
if l2!=0{c=g
goto a
}
h=0
Fn13876(m,h,8505515,h)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
c=g
goto a
e: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=e
c=0
goto a
}
func Fn5078(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,c,e,k,f,g,l,n,h,o,p,q,i,r,s,b int32
var d int64
j=m.G0
c=j-16
m.G0=c
e= *_i32(a,uint32(l0))
if e!=0{goto c
}
d:f= -1
if l2!=0{b=f
goto a
}
g=0
Fn13876(m,g,8505515,g)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
b=f
a:m.G0=c+16
return b
e:n= *_i32(a,uint32(e))
h= *_i32(a,uint32(n))
o= *_i32(a,uint32(h)+4)
p= *_i32(a,uint32(o)+88)
d=m.T0[p].(func(*base.Module,int32)int64)(m,h)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
if d== -1{goto f
}
if uint64(d)<=9223372036854775806{goto g
}
*_i64(a,uint32(c))=d
i=0
r=Fn13852(m,i,8442292,c)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=r
b=i
goto a
c:k= *_i32(a,uint32(e)+8)
if 1<uint32(k){goto e
}
goto d
b:return 0
f: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))= -1
b=0
goto a
g: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=d
b=0
goto a
}
func Fn5158(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var e,b,f,g,h,i,j,k,l,n,o,c int32
var d int64
e=m.G0
b=e-32
m.G0=b
if l5==1{goto c
}
f=int32(*(*uint8)(unsafe.Add(a,_consts[28])))
if f&1==0{goto c
}
g= *(*int32)(unsafe.Add(a,_consts[29]))
h=Fn37990(m,g,8817738)
a=m.M
if h==0{goto d
}
Fn5134(m,2,9802469,0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
c= -1
b:m.G0=b+32
return c
c:k= *_i32(a,uint32(l0))
d=Fn13420(m,l1,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if d<0{goto e
}
if 4096<=uint64(d){goto f
}
*_i64(a,uint32(l2+l3))=d
c=0
goto b
d:Fn5134(m,2,9777297,0)
a=m.M
i=m.ExcPending
if i==0{c= -1
goto b
}
a:return 0
e: *_i64(a,uint32(b))=d
Fn5134(m,2,9806188,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
c= -1
goto b
f: *_i64(a,uint32(b)+24)=d
*_i64(a,uint32(b)+16)=4095
Fn5134(m,2,9806107,b+16)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
c= -1
goto b
}
func Fn5303(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,f,c,g,d,e,h,i int32
var j,k,l,n,o,p int64
b= *(*int32)(unsafe.Add(a,_consts[30]))
if b==0{goto a
}
f= *_i32(a,uint32(b))
*(*int32)(unsafe.Add(a,_consts[30]))=f
*_i64(a,uint32(b)+8)=base.I64_extend_i32_s(l0)
c=0
*_i32(a,uint32(b))=c
j= *_i64(a,uint32(l1)+40)
*_i64(a,uint32(b)+56)=j
k= *_i64(a,uint32(l1)+32)
*_i64(a,uint32(b)+48)=k
l= *_i64(a,uint32(l1)+24)
*_i64(a,uint32(b)+40)=l
n= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(b)+32)=n
o= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(b)+24)=o
p= *_i64(a,uint32(l1))
*_i64(a,uint32(b)+16)=p
g= *(*int32)(unsafe.Add(a,_consts[31]))
if g==c{goto b
}
d= *(*int32)(unsafe.Add(a,_consts[32]))
if d==0{goto b
}
*_i32(a,uint32(d))=b
c:e=1
*(*uint8)(unsafe.Add(a,_consts[33]))=uint8(e)
*(*int32)(unsafe.Add(a,_consts[32]))=b
h=int32(*(*uint8)(unsafe.Add(a,_consts[34])))
if h!=e{goto a
}
i=1
*(*uint8)(unsafe.Add(a,_consts[35]))=uint8(i)
a:return
b: *(*int32)(unsafe.Add(a,_consts[31]))=b
goto c
}
func Fn5394(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,d,i,j,e,k,l,n,o,f,p,b,c,q,g,r int32
h=m.G0
d=h-16
m.G0=d
i= *_i32(a,uint32(l0)+28)
if i!=0{goto c
}
e= *_i32(a,uint32(l0)+16)
k= *_i32(a,uint32(e-32))
if k==0{goto d
}
f=e-88
p=int32(*_u8(a,uint32(f)))
if p==0{goto e
}
b=Fn37997(m,f)
a=m.M
c=Fn11462(m,(b+28)&-8)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
g=c+20
if b!=0{goto f
}
g: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
r=0
*_u8(a,uint32(b+g))=uint8(r)
a:m.G0=d+16
return
c:Fn11501(m)
a=m.M
j=m.ExcPending
if j==0{goto a
}
b:return
d:l= *_i32(a,uint32(e)+16)
n= *_i32(a,uint32(l)+4)
*_i32(a,uint32(d))=n+20
Fn13876(m,0,9022203,d)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
goto a
e: *_i32(a,uint32(l1)+8)=1
goto a
f:base.MemoryCopy(m,g,f,b)
goto g
}
func Fn5506(m*base.Module,l0 int32){a:=m.M
var o,p,q,b,r,d,f,s,c,g,t,u,v,w,x,y int32
var h,i,z,j,A,B,e,C,D,k,l,E,n,F,G,H int32
var I,J int32
o=m.G0
p=m.G4
if o-p<65536{goto c
}
q=m.G0
m.G0=q-32
b= *_i32(a,uint32(l0)+4)
r= *_i32(a,uint32(b))
if r!=0{goto d
}
e:Fn5483(m,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J=m.G0
m.G0=J+32
return
c:base.Wasm_trap_unreachable()
for{}
d:d= *_i32(a,uint32(b)+40)
f= *_i32(a,uint32(d)+20)
if f!=0{goto f
}
j=d
g:Fn13316(m,j)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(b))
e=Fn36649(m,B,9221278)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if e==0{goto h
}
D= *_i32(a,uint32(e)+28)
k=D
i:if k==1{goto b
}
l= *_i32(a,uint32(b))
if l==0{goto j
}
E= *_i32(a,uint32(l)+256)
n=E
k:if n!=0{goto b
}
F= *_i32(a,uint32(b))
Fn36614(m,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
b:Fn36628(m,e)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto e
f:s= *_i32(a,uint32(d)+16)
c=s+24
g=f<<5
l:t=int32(*_u8(a,uint32(c-16)))
if t!=0{goto m
}
n:h=32
i=g-h
if i!=0{c=c+h
g=i
goto l
}
z= *_i32(a,uint32(b)+40)
j=z
goto g
m:u= *_i32(a,uint32(b))
v= *_i32(a,uint32(c))
w=Fn36656(m,u,v+20)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn36628(m,w)
a=m.M
y=m.ExcPending
if y==0{goto n
}
a:return
h:k=7
goto i
j:n=1
goto k
}
func Fn5556(m*base.Module,l0 int32)int32{a:=m.M
var b,h,i,j,k,l,n,o,p,q,r,s,t,c,d,u int32
var v,e,w,f,x,g,y,z,A,B,C,D,E,F,G,H int32
var I,J,K int32
var L int64
_,_,_=k,C,H
b= *_i32(a,uint32(l0)+4)
h=int32(*_u8(a,uint32(l0)+14))
if h&1==0{goto b
}
i=int32(*_u8(a,uint32(b)+8))
if i&2!=0{goto b
}
j= *_i32(a,uint32(b)+4)
k=Fn22903(m,j)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
b:n=int32(*_u8(a,uint32(b)+8))
o=n&253
*_u8(a,uint32(b)+8)=uint8(o)
p= *_i32(a,uint32(b)+4)
q=Fn22901(m,p)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
switch q-100{case 0:goto d
case 1:goto e
default:}
G= *_i32(a,uint32(b)+4)
H=Fn22903(m,G)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(l0)+64)
Fn5529(m,J,l0,9121568,72)
a=m.M
K=m.ExcPending
if K==0{return 0
}
a:return 0
e:f= *_i32(a,uint32(b)+4)
if f==0{goto f
}
x=int32(*_u16(a,uint32(f)+144))
g=x
g:Fn5374(m,l0,g)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(b))
A= *_i32(a,uint32(z))
L=int64(*_i32(a,uint32(A)+104))
*_i64(a,uint32(l0)+72)=L
B= *_i32(a,uint32(b)+4)
C=Fn22903(m,B)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E=int32(*_u8(a,uint32(b)+8))
F=E|2
*_u8(a,uint32(b)+8)=uint8(F)
return 1
d:s=int32(*_u8(a,uint32(b)+8))
t=s|1
*_u8(a,uint32(b)+8)=uint8(t)
c= *_i32(a,uint32(b)+4)
d=0
if c==d{e=d
goto c
}
u= *_i32(a,uint32(c)+120)
if u==0{e=d
goto c
}
v=int32(*_u16(a,uint32(c)+144))
e=v
c:Fn5374(m,l0,e)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
return 1
f:g=0
goto g
}
func Fn5579(m*base.Module,l0 int32){a:=m.M
var i,c,j,d,k,l,e,n,o,p,q,r,s,t,u,v int32
var w,b,f,x,g,y,h,z,A,B int32
var C int64
_,_=t,v
i= *_i32(a,uint32(l0))
c=Fn36648(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if c!=0{goto c
}
d:o=int32(*_u8(a,uint32(l0)+12))
if o==0{goto e
}
f:t=27991736
C= *(*int64)(unsafe.Add(a,_consts[36]))
*(*int64)(unsafe.Add(a,_consts[36]))=C-1
u= *_i32(a,uint32(l0)+4)
v=Fn13309(m,27991944,u)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l0))=0
b= *_i32(a,uint32(l0)+4)
f= *_i32(a,uint32(b)+4)
if f&64!=0{goto b
}
x= *_i32(a,uint32(b))
g=x-1
*_i32(a,uint32(b))=g
if g!=0{goto b
}
if f&128!=0{goto g
}
Fn11415(m,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
b:h= *_i32(a,uint32(l0)+8)
if h!=0{goto h
}
i:return
a:return
c:d=c
j:Fn36628(m,d)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(l0))
e=Fn36648(m,l)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if e!=0{d=e
goto j
}
goto d
e:p= *_i32(a,uint32(l0))
Fn36733(m,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(l0))
Fn36601(m,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto f
g:Fn38023(m,b)
a=m.M
goto b
h:Fn13313(m,h)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(l0)+8)
Fn11459(m,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(l0)+8)=0
goto i
}
func Fn5684(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,d,g,h,i,j,k,b,t,l,n,e,u,v,w,o int32
var x,p,y,z,A,q,r,s,B,c int32
f= *_i32(a,uint32(l0)+16)
if f!=0{goto c
}
d:b=Fn693(m,l1)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if b==0{c= -1
goto b
}
l=0
n= *_i32(a,uint32(b))
e=Fn695(m,l,n)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if e!=0{goto e
}
s=9146125
f:Fn10898(m,l,2,s,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
g:c= -1
b:return c
c:d=l0+20
g=f
h:h=int32(*_u8(a,uint32(d)))
if int32(1)<<(uint(h)%32)&9217!=0{goto i
}
i=0
j:if i!=0{goto g
}
j=1
k=g-j
if k!=0{d=d+j
g=k
goto h
}
goto d
i:i=base.B2i32(uint32(h)<=13)
goto j
a:return 0
e:v= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=v+1
w= *_i32(a,uint32(l0)+16)
o=0
x= *(*int32)(unsafe.Add(a,_consts[37]))
p=Fn675(m,n,l0+20,w,o,o,e,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn696(m,e)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=A-1
q= -1
if p==q{c=q
goto b
}
r=0
if r<=p{c=r
goto b
}
s=8428294
goto f
}
func Fn5927(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d,e,f,g,h,i,j,k,l,n,o,p int32
c=m.G0
b=c-1536
m.G0=b
d= *_i32(a,uint32(l0)+28)
if d!=0{goto c
}
f=Fn14096(m,b)
a=m.M
if f<0{goto d
}
h=Fn13254(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=h
Fn11555(m,l1,8933780,7,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn11555(m,l1,8935071,8,b+256)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn11555(m,l1,8906407,7,b+512)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn11555(m,l1,8742621,7,b+768)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn11555(m,l1,8928543,7,b+1024)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn11555(m,l1,8934133,10,b+1280)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b:m.G0=b+1536
return
c:Fn11501(m)
a=m.M
e=m.ExcPending
if e==0{goto b
}
a:return
d: *_i32(a,uint32(l1)+8)=2
g= *(*int32)(unsafe.Add(a,_consts[38]))
*(*int32)(unsafe.Add(a,_consts[39]))=g
goto b
}
func Fn5976(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,b,c,n,o,d,p,q,e,f,r,s,g,t,u,h int32
var v,w,i,x,y,j,z,A,k,B,C int32
_,_,_,_=p,t,x,B
l=m.G0
b=l-16
m.G0=b
c=Fn5988(m,l0,8)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(b))=c
o= *_i32(a,uint32(c)+4)
if o&64!=0{goto b
}
d=262
c: *_i32(a,uint32(b)+8)=d
p=Fn13301(m,l1,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
e=8
f=Fn5988(m,l0+e,e)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(b))=f
s= *_i32(a,uint32(f)+4)
if s&64!=0{goto d
}
g=262
e: *_i32(a,uint32(b)+8)=g
t=Fn13301(m,l1,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
h=Fn5988(m,l0+16,8)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(b))=h
w= *_i32(a,uint32(h)+4)
if w&64!=0{goto f
}
i=262
g: *_i32(a,uint32(b)+8)=i
x=Fn13301(m,l1,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
j=Fn5988(m,l0+24,8)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(b))=j
A= *_i32(a,uint32(j)+4)
if A&64!=0{goto h
}
k=262
i: *_i32(a,uint32(b)+8)=k
B=Fn13301(m,l1,b)
a=m.M
C=m.ExcPending
if C==0{m.G0=b+16
return 1
}
a:return 0
b:d=6
goto c
d:g=6
goto e
f:i=6
goto g
h:k=6
goto i
}
func Fn6026(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,b,h,i,j,k,e,l,c,d,n,f,o int32
g=m.G0
b=g-16
m.G0=b
*_i32(a,uint32(b)+12)=0
h= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+8
*_i32(a,uint32(b))=b+12
i=Fn11538(m,h,9599903,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i== -1{goto b
}
k= *_i32(a,uint32(b)+12)
e=Fn14246(m,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if e==0{goto c
}
c=Fn37997(m,e)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
f=d+20
if c!=0{goto d
}
e: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
o=0
*_u8(a,uint32(c+f))=uint8(o)
Fn38023(m,e)
a=m.M
b:m.G0=b+16
return
a:return
c: *_i32(a,uint32(l1)+8)=2
goto b
d:base.MemoryCopy(m,f,e,c)
goto e
}
func Fn6473(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var g,b,h,i,j,k,l,n,o,c,d,p,e,f,q,r int32
g=m.G0
b=g-16
m.G0=b
h= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
i=Fn11538(m,h,8391991,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i== -1{goto c
}
k= *_i32(a,uint32(b)+12)
l=Fn6517(m,l2,k,b+8,b+4)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(b)+8)
c= *_i32(a,uint32(b)+4)
d=Fn11462(m,(c+28)&-8)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
e=d+20
if c!=0{goto d
}
e: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
f=0
*_u8(a,uint32(c+e))=uint8(f)
if l==f{goto b
}
q= *_i32(a,uint32(b)+8)
Fn11415(m,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b:m.G0=b+16
return
a:return
c: *_i32(a,uint32(l1)+8)=2
goto b
d:base.MemoryCopy(m,e,o,c)
goto e
}
func Fn6477(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var g,b,h,i,j,k,l,n,o,c,d,p,e,f,q,r int32
g=m.G0
b=g-16
m.G0=b
h= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+4
i=Fn11538(m,h,8391991,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i== -1{goto c
}
k= *_i32(a,uint32(b)+4)
l=Fn6515(m,l2,k,b+8,b+12)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(b)+8)
c= *_i32(a,uint32(b)+12)
d=Fn11462(m,(c+28)&-8)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
e=d+20
if c!=0{goto d
}
e: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
f=0
*_u8(a,uint32(c+e))=uint8(f)
if l==f{goto b
}
q= *_i32(a,uint32(b)+8)
Fn11415(m,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b:m.G0=b+16
return
a:return
c: *_i32(a,uint32(l1)+8)=2
goto b
d:base.MemoryCopy(m,e,o,c)
goto e
}
func Fn6579(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,b,g,h,i,j,k,l,n,o,p,q,r,s,t,d int32
var u,e,v,w,x,y,c int32
var z int64
_=r
f=m.G0
b=f-32
m.G0=b
g=Fn6499(m,l2,b+12)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g!=0{goto b
}
i=Fn13254(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(b)+24)=775
*_i32(a,uint32(b)+16)=i
k= *_i32(a,uint32(b)+12)
l=Fn6571(m,l2,b+16,k)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l==0{goto d
}
t=int32(*_u8(a,uint32(b)+25))
if t==0{goto b
}
d= *_i32(a,uint32(b)+16)
u= *_i32(a,uint32(d))
e=u-1
*_i32(a,uint32(d))=e
if e!=0{goto b
}
v= *_i32(a,uint32(b)+16)
Fn13802(m,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
b:x=int32(*_u16(a,uint32(l2)+148))
if x==0{goto e
}
Fn11567(m,l3,0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
f:c= -1
c:m.G0=b+32
return c
a:return 0
d:o=int32(*_u16(a,uint32(l2)+148))
if o==0{goto g
}
q= *_i32(a,uint32(l3))
r=Fn13302(m,q,b+16)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
c=0
goto c
g:p= *_i32(a,uint32(b)+24)
*_i32(a,uint32(l1)+8)=p
z= *_i64(a,uint32(b)+16)
*_i64(a,uint32(l1))=z
c=0
goto c
e: *_i32(a,uint32(l1)+8)=2
goto f
}
func Fn7036(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,t,g,h,i,j,k,l,n,o,u,v,b,w int32
var p,q,c,x,y,z,A,r,B int32
var s float64
d= *_i32(a,uint32(l0)+28)
if 2<=uint32(d){goto c
}
g=0
if d==g{b=g
goto a
}
h=l0+48
i=7
j=int32(*_u8(a,uint32(l0)+56))
if j==i{goto d
}
if j==1{b=0
goto a
}
k=9
l=h
n=i
o=1
e:Fn11503(m,k,o,0,n,l)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
return
a:w= *_i32(a,uint32(l0)+16)
p=w-8
s=float64(0)
q=0
c=Fn6589(m,9425603,9,26379,s,s,q,q,0)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
*_i32(a,uint32(p))=c
if b!=0{goto f
}
r=c
g:B=1
*_u8(a,uint32(r)+188)=uint8(B)
h:return
d:v= *_i32(a,uint32(h))
b=v
goto a
c:e=1
f=0
Fn11502(m,f,e)
a=m.M
t=m.ExcPending
if t==0{k=e
l=f
n=0
o=0
goto e
}
b:return
f:y=Fn6587(m,c,b)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
if y!=0{goto h
}
A= *_i32(a,uint32(p))
r=A
goto g
}
func Fn7293(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,j,k,e,f,l,n,g,o,d,b,c,p,h,q,r int32
i= *_i32(a,uint32(l0)+28)
if i!=0{goto b
}
k= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(k-16))
if e==0{goto c
}
d= *_i32(a,uint32(e)+4)
if d!=0{goto d
}
*_i32(a,uint32(l1)+8)=6
r= *(*int32)(unsafe.Add(a,_consts[42]))
*_i32(a,uint32(l1))=r
e:return
b:Fn11501(m)
a=m.M
j=m.ExcPending
if j==0{return
}
a:return
c:f= *(*int32)(unsafe.Add(a,_consts[40]))
if f!=0{goto f
}
g:g=0
Fn13876(m,g,8521472,g)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return
f:l= *_i32(a,uint32(f)+16)
n= *(*int32)(unsafe.Add(a,_consts[41]))
if l==n{goto e
}
goto g
d:b=Fn37997(m,d)
a=m.M
c=Fn11462(m,(b+28)&-8)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
h=c+20
if b!=0{goto h
}
i: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
q=0
*_u8(a,uint32(b+h))=uint8(q)
return
h:base.MemoryCopy(m,h,d,b)
goto i
}
func Fn7294(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,j,k,e,f,l,n,g,o,d,b,c,p,h,q,r int32
i= *_i32(a,uint32(l0)+28)
if i!=0{goto b
}
k= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(k-16))
if e==0{goto c
}
d= *_i32(a,uint32(e)+8)
if d!=0{goto d
}
*_i32(a,uint32(l1)+8)=6
r= *(*int32)(unsafe.Add(a,_consts[42]))
*_i32(a,uint32(l1))=r
e:return
b:Fn11501(m)
a=m.M
j=m.ExcPending
if j==0{return
}
a:return
c:f= *(*int32)(unsafe.Add(a,_consts[40]))
if f!=0{goto f
}
g:g=0
Fn13876(m,g,8521472,g)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return
f:l= *_i32(a,uint32(f)+16)
n= *(*int32)(unsafe.Add(a,_consts[41]))
if l==n{goto e
}
goto g
d:b=Fn37997(m,d)
a=m.M
c=Fn11462(m,(b+28)&-8)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
h=c+20
if b!=0{goto h
}
i: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
q=0
*_u8(a,uint32(b+h))=uint8(q)
return
h:base.MemoryCopy(m,h,d,b)
goto i
}
func Fn7295(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,j,k,e,f,l,n,g,o,d,b,c,p,h,q,r int32
i= *_i32(a,uint32(l0)+28)
if i!=0{goto b
}
k= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(k-16))
if e==0{goto c
}
d= *_i32(a,uint32(e)+12)
if d!=0{goto d
}
*_i32(a,uint32(l1)+8)=6
r= *(*int32)(unsafe.Add(a,_consts[42]))
*_i32(a,uint32(l1))=r
e:return
b:Fn11501(m)
a=m.M
j=m.ExcPending
if j==0{return
}
a:return
c:f= *(*int32)(unsafe.Add(a,_consts[40]))
if f!=0{goto f
}
g:g=0
Fn13876(m,g,8521472,g)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return
f:l= *_i32(a,uint32(f)+16)
n= *(*int32)(unsafe.Add(a,_consts[41]))
if l==n{goto e
}
goto g
d:b=Fn37997(m,d)
a=m.M
c=Fn11462(m,(b+28)&-8)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
h=c+20
if b!=0{goto h
}
i: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
q=0
*_u8(a,uint32(b+h))=uint8(q)
return
h:base.MemoryCopy(m,h,d,b)
goto i
}
func Fn7296(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,j,k,e,f,l,n,g,o,d,b,c,p,h,q,r int32
i= *_i32(a,uint32(l0)+28)
if i!=0{goto b
}
k= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(k-16))
if e==0{goto c
}
d= *_i32(a,uint32(e)+16)
if d!=0{goto d
}
*_i32(a,uint32(l1)+8)=6
r= *(*int32)(unsafe.Add(a,_consts[42]))
*_i32(a,uint32(l1))=r
e:return
b:Fn11501(m)
a=m.M
j=m.ExcPending
if j==0{return
}
a:return
c:f= *(*int32)(unsafe.Add(a,_consts[40]))
if f!=0{goto f
}
g:g=0
Fn13876(m,g,8521472,g)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return
f:l= *_i32(a,uint32(f)+16)
n= *(*int32)(unsafe.Add(a,_consts[41]))
if l==n{goto e
}
goto g
d:b=Fn37997(m,d)
a=m.M
c=Fn11462(m,(b+28)&-8)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
h=c+20
if b!=0{goto h
}
i: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
q=0
*_u8(a,uint32(b+h))=uint8(q)
return
h:base.MemoryCopy(m,h,d,b)
goto i
}
func Fn7345(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,b,i,j,k,l,c,n,d,e,o,p,f,q,r,s int32
var t,u,v,g int32
var w int64
h=m.G0
b=h-16
m.G0=b
i= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+8
*_i32(a,uint32(b))=b+12
j=Fn11538(m,i,9208792,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j== -1{goto b
}
l= *(*int32)(unsafe.Add(a,_consts[43]))
if l!=2{goto c
}
d= *(*int32)(unsafe.Add(a,_consts[44]))
if d==0{goto d
}
p=int32(*(*uint8)(unsafe.Add(a,_consts[45])))
if p==0{goto e
}
r= *_i32(a,uint32(b)+12)
s= *_i32(a,uint32(b)+8)
w= *(*int64)(unsafe.Add(a,_consts[46]))
t= *_i32(a,uint32(d)+16)
u=m.T0[t].(func(*base.Module,int32,int32,int32,int64)int32)(m,27996956,r,s,w)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u!=0{goto f
}
g=3
g: *_i32(a,uint32(l1)+8)=g
b:m.G0=b+16
return
a:return
c:c=0
Fn13876(m,c,8875370,c)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
d:e=0
Fn13876(m,e,8664051,e)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
e:f=0
Fn10898(m,f,2,8761821,f)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
f:g=2
goto g
}
func Fn7369(m*base.Module){a:=m.M
var b,e,f,g,h,i,j,k,c,l,n,o,p,q,r,d int32
var s int32
_=o
b=Fn11437(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f=0
*_u8(a,uint32(b)+28)=uint8(f)
*_i64(a,uint32(b)+20)=5642809480346686303
*_i32(a,uint32(b)+16)=8
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
Fn12040(m,b)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h=int32(*(*uint8)(unsafe.Add(a,_consts[47])))
if h!=0{goto d
}
b:j=Fn13254(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
c=Fn11437(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(c)+24)=0
*_i32(a,uint32(c)+16)=775
*_i32(a,uint32(c)+8)=j
*(*int32)(unsafe.Add(a,_consts[47]))=778
n=27997200
*(*int32)(unsafe.Add(a,_consts[48]))=c
*_i64(a,uint32(c))=111669149698
o=Fn13287(m,28089216,b,n)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q=int32(*_u8(a,uint32(b)+4))
if q&64!=0{goto c
}
r= *_i32(a,uint32(b))
d=r-1
*_i32(a,uint32(b))=d
if d!=0{goto c
}
Fn11415(m,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
c:return
a:return
d:Fn13803(m,27997200)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
goto b
goto b
}
func Fn7403(m*base.Module,l0 int32){a:=m.M
var b int32
var c int64
b=0
*_i32(a,uint32(l0)+52)=b
*_i32(a,uint32(l0)+8)=b
c=0
*_i64(a,uint32(l0))=c
*_u8(a,uint32(l0)+375)=uint8(b)
*_u8(a,uint32(l0)+368)=uint8(b)
*_i32(a,uint32(l0)+64)=1
*_u8(a,uint32(l0)+372)=uint8(b)
*_u16(a,uint32(l0)+370)=uint16(b)
*_i64(a,uint32(l0)+56)=c
*_i64(a,uint32(l0)+296)=c
*_i32(a,uint32(l0)+312)=b
*_i32(a,uint32(l0)+288)=b
*_i32(a,uint32(l0)+272)=b
*_i32(a,uint32(l0)+256)=b
*_i32(a,uint32(l0)+240)=b
*_i32(a,uint32(l0)+224)=b
*_i32(a,uint32(l0)+208)=b
*_i32(a,uint32(l0)+192)=b
*_i32(a,uint32(l0)+176)=b
*_i32(a,uint32(l0)+160)=b
*_u8(a,uint32(l0)+79)=uint8(b)
*_i64(a,uint32(l0)+71)=c
*_i32(a,uint32(l0)+112)=23313140
*_i32(a,uint32(l0)+116)=l0+96
*_u8(a,uint32(l0)+374)=uint8(b)
return
}
func Fn7440(m*base.Module,l0 int32)int32{a:=m.M
var A,e,g,B,C,h,i,D,j,k,E,F,G,l,b,H int32
var n,I,o,p,J,q,r,K,L,N,s,c,O,P,t,u int32
var Q,v,w,R,S,T,x,d,U,f int32
var V,y,z int64
A=m.G0
e=A-48
m.G0=e
g= -1
B=int32(*_u8(a,uint32(l0)+8))
switch B{case 0,2:f=g
goto d
default:case 3:goto f
case 4:goto g
}
h:P= *(*int32)(unsafe.Add(a,_consts[40]))
if P!=0{f=g
goto d
}
t=int32(*_u8(a,uint32(l0)+8))
if t==10{goto i
}
v=l0
w=t
j:switch w&255-2{case 0:goto k
case 1:goto l
case 2:goto m
case 3:goto n
case 4:goto o
case 5:goto p
case 6:goto q
case 7:goto r
case 8,9,13,15:goto s
case 10:goto t
case 11:goto u
case 12:goto v
case 14:goto w
case 16:goto x
case 17:goto y
default:x=8793884
}
z:d=x
a: *_i32(a,uint32(e))=d
Fn13878(m,9054645,e)
a=m.M
U=m.ExcPending
if U!=0{goto e
}
f=g
d:m.G0=e+48
return f
f:f=0
goto d
g:V= *_i64(a,uint32(l0))
y=1
z=V+y
if uint64(y)<uint64(z){goto h
}
if base.I32_wrap_i64(z)!=1{goto A
}
n=0
I= *(*int32)(unsafe.Add(a,_consts[40]))
if I!=0{f=n
goto d
}
o=int32(*_u8(a,uint32(l0)+8))
if o==10{goto B
}
q=l0
r=o
C:switch r&255-2{case 0:goto D
case 1:goto E
case 2:goto F
case 3:goto G
case 4:goto H
case 5:goto I
case 6:goto J
case 7:goto K
case 8,9,13,15:goto L
case 10:goto M
case 11:goto N
case 12:goto O
case 14:goto P
case 16:goto Q
case 17:goto R
default:s=8793884
}
S:c=s
b: *_i32(a,uint32(e)+32)=c
Fn10898(m,0,8192,9054645,e+32)
a=m.M
O=m.ExcPending
if O!=0{goto e
}
f=n
goto d
A:C= *(*int32)(unsafe.Add(a,_consts[40]))
if C!=0{f=g
goto d
}
h=int32(*_u8(a,uint32(l0)+8))
if h==10{goto T
}
j=l0
k=h
U:switch k&255-2{case 0:goto V
case 1:goto W
case 2:goto X
case 3:goto Y
case 4:goto Z
case 5:goto aa
case 6:goto ab
case 7:goto ac
case 8,9,13,15:goto ad
case 10:goto ae
case 11:goto af
case 12:goto ag
case 14:goto ah
case 16:goto ai
case 17:goto aj
default:l=8793884
}
ak:b=l
c: *_i32(a,uint32(e)+16)=b
Fn10898(m,0,8192,9054645,e+16)
a=m.M
H=m.ExcPending
if H!=0{goto e
}
f=g
goto d
ai:l=8787396
goto ak
W:b=8879606
goto c
V:b=8905609
goto c
ad:base.Wasm_trap_unreachable()
for{}
aj:b=8524527
goto c
ah:b=9023364
goto c
ag:b=9017202
goto c
aa:b=8423666
goto c
af:b=8952703
goto c
ae:b=8952984
goto c
ac:b=8987399
goto c
Z:b=8850815
goto c
Y:b=8524692
goto c
X:b=8482294
goto c
ab:E= *_i32(a,uint32(j))
F= *_i32(a,uint32(E)+16)
G= *_i32(a,uint32(F)+4)
b=G+20
goto c
T:i= *_i32(a,uint32(l0))
D=int32(*_u8(a,uint32(i)+16))
j=i+8
k=D
goto U
e:return 0
Q:s=8787396
goto S
E:c=8879606
goto b
D:c=8905609
goto b
L:base.Wasm_trap_unreachable()
for{}
R:c=8524527
goto b
P:c=9023364
goto b
O:c=9017202
goto b
I:c=8423666
goto b
N:c=8952703
goto b
M:c=8952984
goto b
K:c=8987399
goto b
H:c=8850815
goto b
G:c=8524692
goto b
F:c=8482294
goto b
J:K= *_i32(a,uint32(q))
L= *_i32(a,uint32(K)+16)
N= *_i32(a,uint32(L)+4)
c=N+20
goto b
B:p= *_i32(a,uint32(l0))
J=int32(*_u8(a,uint32(p)+16))
q=p+8
r=J
goto C
x:x=8787396
goto z
l:d=8879606
goto a
k:d=8905609
goto a
s:base.Wasm_trap_unreachable()
for{}
y:d=8524527
goto a
w:d=9023364
goto a
v:d=9017202
goto a
p:d=8423666
goto a
u:d=8952703
goto a
t:d=8952984
goto a
r:d=8987399
goto a
o:d=8850815
goto a
n:d=8524692
goto a
m:d=8482294
goto a
q:R= *_i32(a,uint32(v))
S= *_i32(a,uint32(R)+16)
T= *_i32(a,uint32(S)+4)
d=T+20
goto a
i:u= *_i32(a,uint32(l0))
Q=int32(*_u8(a,uint32(u)+16))
v=u+8
w=Q
goto j
}
func Fn7545(m*base.Module,l0 int32)int32{c:=m.M
var o,d,a,f,p,g,h,q,i,r,s,j,e,k,l,w int32
var b,n,t,u,v int32
o=int32(*(*uint8)(unsafe.Add(c,uint32(l0))))
if o!=0{goto c
}
q=l0
i=0
d:r=q+i
s=int32(*(*uint8)(unsafe.Add(c,uint32(r))))
if s==0{goto e
}
j=s
e=i
k=0
l=r+1
f:if uint32((j-48)&255)<=9{goto g
}
if j&255!=42{goto h
}
Fn13870(m,1,8460232,0)
c=m.M
w=m.ExcPending
if w!=0{goto i
}
b=e
n=k
a:t=int32(*(*uint8)(unsafe.Add(c,uint32(l))))
if t!=0{j=t
e=b
k=n
l=l+1
goto f
}
u=1
if uint32(b)<=uint32(u){goto j
}
v=b
k:return v
c:d=l0
a=o
l:if a&255==42{g=d
h=a
goto b
}
if uint32((a-48)&255)<10{g=d
h=a
goto b
}
f=d+1
p=int32(*(*uint8)(unsafe.Add(c,uint32(f))))
if p!=0{d=f
a=p
goto l
}
g=f
h=0
b:q=g
i=base.B2i32(h&255==42)
goto d
e:return 1
g:b=e+base.B2i32(k==0)
n=1
goto a
h:b=e
n=0
goto a
i:return 0
j:v=u
goto k
}
func Fn7920(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,g,h,i,j,c,k,l,n,o,d,p,q,r int32
var s int32
e=m.G0
b=e-32
m.G0=b
f= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+12)=b+16
*_i32(a,uint32(b)+8)=b+24
*_i32(a,uint32(b)+4)=b+20
*_i32(a,uint32(b))=b+28
g=Fn11538(m,f,8549570,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g== -1{goto c
}
c= *_i32(a,uint32(b)+16)
switch c+1{case 0:goto d
case 1:goto e
default:d=c
}
f:p= *_i32(a,uint32(b)+28)
q= *_i32(a,uint32(b)+24)
r=Fn36964(m,p,q,base.I64_extend_i32_u(d))
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r==0{goto g
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+32
return
a:return
c:i= *(*int32)(unsafe.Add(a,_consts[40]))
Fn7880(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto b
e:Fn13870(m,2,8998563,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(b)+16)
d=o
goto f
d:k= *(*int32)(unsafe.Add(a,_consts[49]))
Fn11514(m,k,2,8841766,0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto b
g: *_i32(a,uint32(l1)+8)=3
goto b
}
func Fn8171(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,c,d,e,h,i,j,k,l,n,o,b,p,q,f,r int32
var s,t,u,v,w int32
_,_=n,v
g=m.G0
c=g-16
m.G0=c
d= *_i32(a,uint32(l1)+40)
if d==0{goto d
}
i=Fn11225(m,d,0,0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i== -1{goto e
}
b= *_i32(a,uint32(l1)+72)
if b!=0{goto f
}
g:s=int32(*_u8(a,uint32(l1)+64))
if s!=0{goto h
}
i: *_i64(a,uint32(l1)+80)=0
u=int32(*_u8(a,uint32(l1)+24))
if u&2==0{goto b
}
v=Fn8172(m,l0,l1)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
b:m.G0=c+16
return
d:e=0
Fn13876(m,e,9022530,e)
a=m.M
h=m.ExcPending
if h==0{goto b
}
a:return
e:k= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(c))=k
l= *(*int32)(unsafe.Add(a,_consts[50]))
n=Fn11991(m,l,0,9204256,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
f:p=int32(*_u8(a,uint32(b)+4))
if p&64!=0{goto c
}
q= *_i32(a,uint32(b))
f=q-1
*_i32(a,uint32(b))=f
if f!=0{goto c
}
Fn11415(m,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
c: *_i32(a,uint32(l1)+72)=0
goto g
h:Fn13803(m,l1+56)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(l1)+64)=0
goto i
}
func Fn8197(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,i,b,c,j,k,l,n,f,o,d,g,p,q,r,s int32
var h,t,u,v,w,x,y int32
e=0
i=m.G0
b=i-32
m.G0=b
*_i32(a,uint32(b)+28)=e
*_i32(a,uint32(b)+20)=e
c= *_i32(a,uint32(l0)+16)
j= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+8)=b+28
*_i32(a,uint32(b)+4)=b+20
*_i32(a,uint32(b))=b+24
k=Fn11538(m,j,9511117,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k== -1{goto b
}
n= *_i32(a,uint32(c-4128))
if n==0{goto c
}
d=0
g=c-4096
p= *_i32(a,uint32(g))
q=Fn8176(m,c-4168,d,base.I64_extend_i32_u(base.B2i32(p!=d)),d)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q== -1{goto b
}
s= *_i32(a,uint32(g))
h=20
t= *_i32(a,uint32(b)+24)
u= *_i32(a,uint32(b)+28)
v= *_i32(a,uint32(b)+20)
w=Fn9189(m,s+h,t+h,u,v,l1)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w!= -3{goto b
}
Fn11495(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
b:m.G0=b+32
return
a:return
c:f=0
Fn13876(m,f,9022530,f)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
goto b
}
func Fn8201(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,b,c,j,k,l,d,e,f,n,o,g,p,q,r,s int32
var t,u,v,w,x,h int32
var y,z int64
_=t
i=m.G0
b=i-32
m.G0=b
c= *_i32(a,uint32(l0)+16)
j= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+16)=b+24
k=Fn11538(m,j,8805266,b+16)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k== -1{goto b
}
d=c-4128
e= *_i32(a,uint32(d))
if e==0{goto c
}
y= *_i64(a,uint32(b)+24)
if y<0{goto d
}
g=0
p=Fn11214(m,e,10,g,g)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p!=0{goto e
}
v= *_i32(a,uint32(d))
z= *_i64(a,uint32(b)+24)
w=Fn11227(m,v,z)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w!=0{goto f
}
h=3
g: *_i32(a,uint32(l1)+8)=h
b:m.G0=b+32
return
a:return
c:f=0
Fn13876(m,f,9022530,f)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
d:Fn11511(m,1,9434711,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
e:r= *_i32(a,uint32(c-4152))
*_i32(a,uint32(b))=r
s= *(*int32)(unsafe.Add(a,_consts[5]))
t=Fn11991(m,s,0,9204232,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
f:h=2
goto g
}
func Fn8431(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,n,o,p,q,e,r,f,s,g,t,u,b,v,h,i int32
var j,w,d,k,x,c,y,z int32
var A int64
l=m.G0
n=m.G4
if l-n<65536{goto d
}
o=m.G0
m.G0=o-32
p= *_i32(a,uint32(l0)+28)
if p!=0{goto e
}
e= *_i32(a,uint32(l0)+16)
r= *_i32(a,uint32(e-56))
if r== -1{goto f
}
g= *_i32(a,uint32(e-104))
t= *_i32(a,uint32(g)+64)
u= *_i32(a,uint32(t)+8)
b=m.T0[u].(func(*base.Module,int32)int32)(m,g)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
if b!=0{goto g
}
a:z=m.G0
m.G0=z+32
return
d:base.Wasm_trap_unreachable()
for{}
e:Fn11501(m)
a=m.M
q=m.ExcPending
if q==0{goto a
}
b:return
f:f=0
Fn13876(m,f,9057933,f)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
goto a
g:h= *_i32(a,uint32(b)+8)
if h&65280==0{c=b
goto c
}
if h&255==10{goto h
}
d=b
i:k= *_i32(a,uint32(d))
x= *_i32(a,uint32(k))
*_i32(a,uint32(k))=x+1
c=d
c:A= *_i64(a,uint32(c))
y= *_i32(a,uint32(c)+8)
*_i32(a,uint32(l1)+8)=y
*_i64(a,uint32(l1))=A
goto a
h:i= *_i32(a,uint32(b))
j=i+8
w=int32(*_u8(a,uint32(i)+17))
if w==0{c=j
goto c
}
d=j
goto i
}
func Fn8454(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var z,A,B,b,g,o,C,D,p,E,F,q,G,h,H,I int32
var r,i,J,s,j,t,c,d,u,K,L,v,k,w,l,e int32
var x,N,O,P,Q,R,S,f int32
var y,T,U,n,V int64
_=T
z=m.G0
A=m.G4
if z-A<65536{goto f
}
B=m.G0
b=B-16
m.G0=b
g= *_i32(a,uint32(l0))
o= *_i32(a,uint32(g-88))
if o==0{goto g
}
F= *_i32(a,uint32(g-84))
q=Fn13579(m,l0,l1,l2)
a=m.M
G=m.ExcPending
if G!=0{goto c
}
if q!=0{f=q
goto a
}
h=o+F*40
H= *_i32(a,uint32(h)+8)
I= *_i32(a,uint32(H)+16)
r=I+48
y= *_i64(a,uint32(l1)+8)
if y==0{goto h
}
n=y
i:i= *_i32(a,uint32(r)+16)
J= *_i32(a,uint32(r)+12)
s= *_i32(a,uint32(i+(J|base.I32_wrap_i64(n))<<2))
if s== -1{goto j
}
j=s+i
t= *_i32(a,uint32(j)+24)
if t==l1{l=j
goto d
}
c=j
d=t
k:V= *_i64(a,uint32(c)+16)
if V!=n{goto b
}
if d==0{goto b
}
u= *_i32(a,uint32(d)+16)
K= *_i32(a,uint32(l1)+16)
if u!=K{goto b
}
L=Fn37983(m,d+20,l1+20,u)
a=m.M
if L==0{l=c
goto d
}
b:v= *_i32(a,uint32(c)+12)
if v== -1{goto l
}
k=v+i
w= *_i32(a,uint32(k)+24)
if w!=l1{c=k
d=w
goto k
}
l=k
d:e=l
e:if e==0{goto m
}
R= *_i32(a,uint32(e))
S= *_i32(a,uint32(h)+8)
*_i32(a,uint32(l0))=S
f=R
a:m.G0=b+16
return f
f:base.Wasm_trap_unreachable()
for{}
g:C= *_i32(a,uint32(g)+16)
D= *_i32(a,uint32(C)+4)
*_i32(a,uint32(b))=D
p=0
Fn13876(m,p,8406734,b)
a=m.M
E=m.ExcPending
if E==0{f=p
goto a
}
c:return 0
h:T=Fn13772(m,l1)
a=m.M
U= *_i64(a,uint32(l1)+8)
n=U
goto i
j:e=0
goto e
l:e=0
goto e
m:x= *_i32(a,uint32(h)+8)
*_i32(a,uint32(l0))=x
N= *_i32(a,uint32(x)+20)
O= *_i32(a,uint32(N)+60)
P=m.T0[O].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
a=m.M
Q=m.ExcPending
if Q!=0{goto c
}
f=P
goto a
}
func Fn8502(m*base.Module,l0 int32,l1 int32){a:=m.M
var an,ao,T,b,f,n,ap,aq,v,w,ar,U,as,x,y,at int32
var V,z,o,p,g,au,W,av,A,B,aw,X,ax,C,D,ay int32
var Y,t,Z,h,E,az,aa,aA,d,aB,ab,aC,aD,q,aE,aF int32
var ac,aG,aH,aI,c,i,aJ,ad,aK,F,G,aL,ae,aM,H,I int32
var aN,af,e,ag,aO,aP,J,K,aQ,ah,L,N,aR,ai,j,r int32
var s,k,aS,aj,aT,O,P,aU,ak,aV,Q,R,aW,al,u,am int32
var l,S,aX int32
an= *_i32(a,uint32(l0)+28)
if an!=0{goto n
}
T= *_i32(a,uint32(l0)+16)
b=T-88
f=T-24
n= *_i32(a,uint32(b)+20)
ap=int32(*_u8(a,uint32(b)+8))
if ap&4!=0{goto o
}
if n!=0{goto p
}
*_i32(a,uint32(f))=0
h:o=0
p= *_i32(a,uint32(b)+20)
g= *_i32(a,uint32(f))
au= *_i32(a,uint32(b)+8)
W=au&4
if W!=0{goto q
}
if uint32(p)<=uint32(g){h=o
goto a
}
ax= *_i32(a,uint32(b)+16)
C=g
D=ax+g<<5+8
r:ay=int32(*_u8(a,uint32(D)))
if ay!=0{t=C
goto i
}
Y=C+1
if p!=Y{C=Y
D=D+32
goto r
}
h=o
a:E=h
s:if E==0{goto e
}
az= *(*int32)(unsafe.Add(a,_consts[40]))
if az!=0{goto e
}
aa=E
t:aA= *_i32(a,uint32(aa))
d= *_i32(a,uint32(aA))
aB= *_i32(a,uint32(d))
*_i32(a,uint32(d))=aB+1
ab= *_i32(a,uint32(d)+16)
aC= *_i32(a,uint32(ab)+284)
aD= *_i32(a,uint32(aC)+20)
q=0
Fn12023(m,aD,d,ab,q,q,q,q,q)
a=m.M
aE=m.ExcPending
if aE!=0{goto f
}
aF= *_i32(a,uint32(d))
ac=aF-1
*_i32(a,uint32(d))=ac
if ac==0{goto u
}
aH= *_i32(a,uint32(d)+4)
if aH&-1008!=0{goto j
}
Fn13207(m,d)
a=m.M
aI=m.ExcPending
if aI!=0{goto f
}
j:c= *_i32(a,uint32(b)+20)
i= *_i32(a,uint32(f))
aJ= *_i32(a,uint32(b)+8)
ad=aJ&4
if ad!=0{goto v
}
if uint32(c)<=uint32(i){goto b
}
aM= *_i32(a,uint32(b)+16)
H=i
I=aM+i<<5+8
w:aN=int32(*_u8(a,uint32(I)))
if aN!=0{e=H
goto k
}
af=H+1
if c!=af{H=af
I=I+32
goto w
}
b:r=0
s= *_i32(a,uint32(b)+20)
k= *_i32(a,uint32(f))
aS= *_i32(a,uint32(b)+8)
aj=aS&4
if aj!=0{goto x
}
if uint32(s)<=uint32(k){l=r
goto c
}
aV= *_i32(a,uint32(b)+16)
Q=k
R=aV+k<<5+8
y:aW=int32(*_u8(a,uint32(R)))
if aW!=0{u=Q
goto l
}
al=Q+1
if s!=al{Q=al
R=R+32
goto y
}
l=r
c:S=l
z:if S==0{goto e
}
aX= *(*int32)(unsafe.Add(a,_consts[40]))
if aX==0{aa=S
goto t
}
e:return
n:Fn11501(m)
a=m.M
ao=m.ExcPending
if ao==0{return
}
f:return
g: *_i32(a,uint32(f))=z
goto h
m:z=n
goto g
p:as= *_i32(a,uint32(b)+16)
x=0
y=as+8
A:at=int32(*_u8(a,uint32(y)))
if at!=0{z=x
goto g
}
V=x+1
if n!=V{x=V
y=y+32
goto A
}
goto m
B:aq= *_i32(a,uint32(b)+16)
v=0
w=aq+8
C:ar=int32(*_u8(a,uint32(w)))
if ar!=0{z=v
goto g
}
U=v+1
if n!=U{v=U
w=w+16
goto C
}
goto m
o:if n!=0{goto B
}
*_i32(a,uint32(f))=0
goto h
i:if uint32(p)<=uint32(t){h=o
goto a
}
Z= *_i32(a,uint32(b)+16)
if W!=0{goto D
}
h=Z+t<<5
goto a
q:if uint32(p)<=uint32(g){h=o
goto a
}
av= *_i32(a,uint32(b)+16)
A=g
B=av+g<<4+8
E:aw=int32(*_u8(a,uint32(B)))
if aw!=0{t=A
goto i
}
X=A+1
if p!=X{A=X
B=B+16
goto E
}
h=o
goto a
D:E=Z+t<<4
goto s
u:Fn13596(m,d)
a=m.M
aG=m.ExcPending
if aG!=0{goto f
}
goto j
k:if uint32(c)<=uint32(e){goto b
}
ag=c-1
if ad!=0{goto F
}
if e==ag{j=c
goto d
}
aP= *_i32(a,uint32(b)+16)
L=aP+e<<5+40
N=e+1
G:aR=int32(*_u8(a,uint32(L)))
if aR==0{goto H
}
j=N
d: *_i32(a,uint32(f))=j
goto b
v:if uint32(c)<=uint32(i){goto b
}
aK= *_i32(a,uint32(b)+16)
F=i
G=aK+i<<4+8
I:aL=int32(*_u8(a,uint32(G)))
if aL!=0{e=F
goto k
}
ae=F+1
if c!=ae{F=ae
G=G+16
goto I
}
goto b
J:J=aO+e<<4+24
K=e+1
K:aQ=int32(*_u8(a,uint32(J)))
if aQ==0{goto L
}
j=K
goto d
F:if e==ag{j=c
goto d
}
aO= *_i32(a,uint32(b)+16)
goto J
L:ah=K+1
if ah!=c{J=J+16
K=ah
goto K
}
j=c
goto d
H:ai=N+1
if ai!=c{L=L+32
N=ai
goto G
}
j=c
goto d
l:if uint32(s)<=uint32(u){l=r
goto c
}
am= *_i32(a,uint32(b)+16)
if aj!=0{goto M
}
l=am+u<<5
goto c
x:if uint32(s)<=uint32(k){l=r
goto c
}
aT= *_i32(a,uint32(b)+16)
O=k
P=aT+k<<4+8
N:aU=int32(*_u8(a,uint32(P)))
if aU!=0{u=O
goto l
}
ak=O+1
if s!=ak{O=ak
P=P+16
goto N
}
l=r
goto c
M:S=am+u<<4
goto z
}
func Fn8503(m*base.Module,l0 int32,l1 int32){a:=m.M
var an,ao,T,b,f,n,ap,aq,v,w,ar,U,as,x,y,at int32
var V,z,o,p,g,au,W,av,A,B,aw,X,ax,C,D,ay int32
var Y,t,Z,h,E,az,aa,aA,d,aB,ab,aC,aD,q,aE,aF int32
var ac,aG,aH,aI,c,i,aJ,ad,aK,F,G,aL,ae,aM,H,I int32
var aN,af,e,ag,aO,aP,J,K,aQ,ah,L,N,aR,ai,j,r int32
var s,k,aS,aj,aT,O,P,aU,ak,aV,Q,R,aW,al,u,am int32
var l,S,aX int32
an= *_i32(a,uint32(l0)+28)
if an!=0{goto n
}
T= *_i32(a,uint32(l0)+16)
b=T-88
f=T-24
n= *_i32(a,uint32(b)+20)
ap=int32(*_u8(a,uint32(b)+8))
if ap&4!=0{goto o
}
if n!=0{goto p
}
*_i32(a,uint32(f))=0
h:o=0
p= *_i32(a,uint32(b)+20)
g= *_i32(a,uint32(f))
au= *_i32(a,uint32(b)+8)
W=au&4
if W!=0{goto q
}
if uint32(p)<=uint32(g){h=o
goto a
}
ax= *_i32(a,uint32(b)+16)
C=g
D=ax+g<<5+8
r:ay=int32(*_u8(a,uint32(D)))
if ay!=0{t=C
goto i
}
Y=C+1
if p!=Y{C=Y
D=D+32
goto r
}
h=o
a:E=h
s:if E==0{goto e
}
az= *(*int32)(unsafe.Add(a,_consts[40]))
if az!=0{goto e
}
aa=E
t:aA= *_i32(a,uint32(aa))
d= *_i32(a,uint32(aA))
aB= *_i32(a,uint32(d))
*_i32(a,uint32(d))=aB+1
ab= *_i32(a,uint32(d)+16)
aC= *_i32(a,uint32(ab)+284)
aD= *_i32(a,uint32(aC)+16)
q=0
Fn12023(m,aD,d,ab,q,q,q,q,q)
a=m.M
aE=m.ExcPending
if aE!=0{goto f
}
aF= *_i32(a,uint32(d))
ac=aF-1
*_i32(a,uint32(d))=ac
if ac==0{goto u
}
aH= *_i32(a,uint32(d)+4)
if aH&-1008!=0{goto j
}
Fn13207(m,d)
a=m.M
aI=m.ExcPending
if aI!=0{goto f
}
j:c= *_i32(a,uint32(b)+20)
i= *_i32(a,uint32(f))
aJ= *_i32(a,uint32(b)+8)
ad=aJ&4
if ad!=0{goto v
}
if uint32(c)<=uint32(i){goto b
}
aM= *_i32(a,uint32(b)+16)
H=i
I=aM+i<<5+8
w:aN=int32(*_u8(a,uint32(I)))
if aN!=0{e=H
goto k
}
af=H+1
if c!=af{H=af
I=I+32
goto w
}
b:r=0
s= *_i32(a,uint32(b)+20)
k= *_i32(a,uint32(f))
aS= *_i32(a,uint32(b)+8)
aj=aS&4
if aj!=0{goto x
}
if uint32(s)<=uint32(k){l=r
goto c
}
aV= *_i32(a,uint32(b)+16)
Q=k
R=aV+k<<5+8
y:aW=int32(*_u8(a,uint32(R)))
if aW!=0{u=Q
goto l
}
al=Q+1
if s!=al{Q=al
R=R+32
goto y
}
l=r
c:S=l
z:if S==0{goto e
}
aX= *(*int32)(unsafe.Add(a,_consts[40]))
if aX==0{aa=S
goto t
}
e:return
n:Fn11501(m)
a=m.M
ao=m.ExcPending
if ao==0{return
}
f:return
g: *_i32(a,uint32(f))=z
goto h
m:z=n
goto g
p:as= *_i32(a,uint32(b)+16)
x=0
y=as+8
A:at=int32(*_u8(a,uint32(y)))
if at!=0{z=x
goto g
}
V=x+1
if n!=V{x=V
y=y+32
goto A
}
goto m
B:aq= *_i32(a,uint32(b)+16)
v=0
w=aq+8
C:ar=int32(*_u8(a,uint32(w)))
if ar!=0{z=v
goto g
}
U=v+1
if n!=U{v=U
w=w+16
goto C
}
goto m
o:if n!=0{goto B
}
*_i32(a,uint32(f))=0
goto h
i:if uint32(p)<=uint32(t){h=o
goto a
}
Z= *_i32(a,uint32(b)+16)
if W!=0{goto D
}
h=Z+t<<5
goto a
q:if uint32(p)<=uint32(g){h=o
goto a
}
av= *_i32(a,uint32(b)+16)
A=g
B=av+g<<4+8
E:aw=int32(*_u8(a,uint32(B)))
if aw!=0{t=A
goto i
}
X=A+1
if p!=X{A=X
B=B+16
goto E
}
h=o
goto a
D:E=Z+t<<4
goto s
u:Fn13596(m,d)
a=m.M
aG=m.ExcPending
if aG!=0{goto f
}
goto j
k:if uint32(c)<=uint32(e){goto b
}
ag=c-1
if ad!=0{goto F
}
if e==ag{j=c
goto d
}
aP= *_i32(a,uint32(b)+16)
L=aP+e<<5+40
N=e+1
G:aR=int32(*_u8(a,uint32(L)))
if aR==0{goto H
}
j=N
d: *_i32(a,uint32(f))=j
goto b
v:if uint32(c)<=uint32(i){goto b
}
aK= *_i32(a,uint32(b)+16)
F=i
G=aK+i<<4+8
I:aL=int32(*_u8(a,uint32(G)))
if aL!=0{e=F
goto k
}
ae=F+1
if c!=ae{F=ae
G=G+16
goto I
}
goto b
J:J=aO+e<<4+24
K=e+1
K:aQ=int32(*_u8(a,uint32(J)))
if aQ==0{goto L
}
j=K
goto d
F:if e==ag{j=c
goto d
}
aO= *_i32(a,uint32(b)+16)
goto J
L:ah=K+1
if ah!=c{J=J+16
K=ah
goto K
}
j=c
goto d
H:ai=N+1
if ai!=c{L=L+32
N=ai
goto G
}
j=c
goto d
l:if uint32(s)<=uint32(u){l=r
goto c
}
am= *_i32(a,uint32(b)+16)
if aj!=0{goto M
}
l=am+u<<5
goto c
x:if uint32(s)<=uint32(k){l=r
goto c
}
aT= *_i32(a,uint32(b)+16)
O=k
P=aT+k<<4+8
N:aU=int32(*_u8(a,uint32(P)))
if aU!=0{u=O
goto l
}
ak=O+1
if s!=ak{O=ak
P=P+16
goto N
}
l=r
goto c
M:S=am+u<<4
goto z
}
func Fn8745(m*base.Module,l0 int32){a:=m.M
var e,k,d,f,l,n,g,o,p,q,b,r,h,s,t,u int32
var v,c,w,i,x,y,z int32
var j int64
e=0
k= *_i32(a,uint32(l0)+24)
if k!=0{goto d
}
e:p= *_i32(a,uint32(l0)+20)
Fn11415(m,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b= *_i32(a,uint32(l0)+12)
if b==0{goto c
}
r= *_i32(a,uint32(b))
h=r-1
*_i32(a,uint32(b))=h
if h==0{goto f
}
t= *_i32(a,uint32(b)+4)
if t&-1008!=0{goto c
}
Fn13207(m,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
c:Fn11603(m,l0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c= *_i32(a,uint32(l0)+16)
if c==0{goto b
}
w= *_i32(a,uint32(c))
i=w-1
*_i32(a,uint32(c))=i
if i==0{goto g
}
y= *_i32(a,uint32(c)+4)
if y&-1008!=0{goto b
}
Fn13207(m,c)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
b: *_i32(a,uint32(l0)+16)=0
j=0
*_i64(a,uint32(l0)+8)=j
*_i64(a,uint32(l0))=j
return
d:d=e
f=e
h:l= *_i32(a,uint32(l0)+20)
Fn13803(m,l+d)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
g=f+1
o= *_i32(a,uint32(l0)+24)
if uint32(g)<uint32(o){d=d+16
f=g
goto h
}
goto e
a:return
f:Fn13596(m,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto c
g:Fn13596(m,c)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
goto b
}
func Fn8787(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,b,l,n,o,e,f,g,h,i,p,q,r,s,c,d int32
var t,j,u int32
k=m.G0
b=k-272
m.G0=b
l= *_i32(a,uint32(l0)+28)
if l!=0{goto c
}
o=Fn14095(m,b+16,256)
a=m.M
if o!=0{goto d
}
c=Fn37997(m,b+16)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
j=d+20
if c!=0{goto e
}
f: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
u=0
*_u8(a,uint32(c+j))=uint8(u)
b:m.G0=b+272
return
c:Fn11501(m)
a=m.M
n=m.ExcPending
if n==0{goto b
}
a:return
d:e= *(*int32)(unsafe.Add(a,_consts[38]))
f= *(*int32)(unsafe.Add(a,_consts[51]))
if f==0{goto g
}
h=f
h:if uint32(e)<=76{goto i
}
i=0
j:p=int32(*_u16(a,uint32(i<<1)+uint32(_consts[52])))
q= *_i32(a,uint32(h)+20)
r=Fn37851(m,p+26781896,q)
a=m.M
*_i32(a,uint32(b)+4)=r
*_i32(a,uint32(b))=e
Fn10898(m,0,2,8631530,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
g:g=28255024
*(*int32)(unsafe.Add(a,_consts[51]))=g
h=g
goto h
i:i=e
goto j
e:base.MemoryCopy(m,j,b+16,c)
goto f
}
func Fn8806(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32,l4 int32){a:=m.M
var d,e,f,b,g,h,i,j,k,l,n,c,o,p,q int32
d=base.I32_wrap_i64(l1)
e=d&3
if e==0{goto d
}
if l3==0{goto c
}
b= *_i32(a,uint32(l3))
g= *_i32(a,uint32(b)+24)
if g!=0{goto e
}
Fn13804(m,b+8)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(b)+16)=4
*_i64(a,uint32(b)+8)=0
c:j= *_i32(a,uint32(e<<2)+uint32(_consts[53]))
k=Fn11214(m,l0,6,j|d&4,0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k!=0{goto f
}
*_i32(a,uint32(l4)+8)=3
return
d:Fn11511(m,l2,9243089,0)
a=m.M
f=m.ExcPending
if f==0{return
}
a:return
e:Fn11616(m,b,0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto c
f:if l3==0{goto b
}
if l1==0{goto b
}
n= *(*int32)(unsafe.Add(a,_consts[38]))
if n!=6{goto b
}
c= *_i32(a,uint32(l3))
o= *_i32(a,uint32(c)+24)
if o!=0{goto g
}
Fn13804(m,c+8)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(c)+16)=4
*_i64(a,uint32(c)+8)=1
b: *_i32(a,uint32(l4)+8)=2
return
g:Fn11616(m,c,1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
goto b
}
func Fn8891(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var j,t,c,k,l,b,f,n,g,o,d,p,q,u,v,w int32
var x,y,z,r,h,i,A,B,C,D,s,E,e int32
j=0
t=m.G0
c=t-16
m.G0=c
*_i32(a,uint32(c)+12)=j
k= *_i32(a,uint32(l1)+8)
l= *_i32(a,uint32(l2))
if l!=0{goto e
}
h=j
f:if l5&2!=0{goto g
}
h:if l4==0{goto i
}
D= *_i32(a,uint32(c)+12)
*_i32(a,uint32(l4))=D
e=2
b:m.G0=c+16
return e
c:Fn11124(m,s)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
e=0
goto b
e:b=l
j:f= *_i32(a,uint32(b)+4)
if f!=0{goto k
}
g= *_i32(a,uint32(b))
o= *_i32(a,uint32(b)+8)
if o==0{d=g
goto d
}
*_i32(a,uint32(o))=g
d=g
d:if d==0{goto l
}
q=d
m: *_i32(a,uint32(q)+4)=f
n: *_i32(a,uint32(b)+8)=0
*_i64(a,uint32(b))=0
u= *_i32(a,uint32(b)+12)
v= *_i32(a,uint32(b)+16)
w=int32(*_u16(a,uint32(l0)+80))
x=Fn8892(m,k,l0,l3,u,v,c+12,w&1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x!=0{s=b
goto c
}
Fn11124(m,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
r= *_i32(a,uint32(l2))
if r!=0{b=r
goto j
}
h=b
goto f
k:n= *_i32(a,uint32(b))
*_i32(a,uint32(f))=n
d=n
goto d
l:p= *_i32(a,uint32(b)+8)
if p==0{goto n
}
q=p
goto m
a:return 0
o:if h==0{e=i
goto b
}
s=h
goto c
g:i=0
A=int32(*_u16(a,uint32(l0)+80))
B=Fn8892(m,k,l0,l3,i,i,c+12,A&1)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!=0{goto o
}
goto h
i:e=2
goto b
}
func Fn8914(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,l,s,b,t,u,n,o,v,e,f,w,p,g,h int32
var i,j,x,y,q,k,z,A,r int32
c=0
d= *_i32(a,uint32(l0)+28)
if d==c{goto d
}
b=l0+48
t=int32(*_u8(a,uint32(l0)+56))
if t==6{goto e
}
n=1
o=Fn11520(m,b,n)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if o!=0{e=o
goto b
}
g=9
h=n
i=b
j=4
c:Fn11503(m,g,h,0,j,i)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
return
f:y= *_i32(a,uint32(e)+16)
if f!=0{goto g
}
q=0
h:k=Fn8915(m,e+20,y,q,f,1)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if k!=0{goto i
}
j:return
d:l=1
Fn11502(m,l,-1)
a=m.M
s=m.ExcPending
if s==0{g=l
h=c
i=c
j=0
goto c
}
a:return
b:f=d-1
w=int32(*_u8(a,uint32(l0)+27))
if w&8==0{goto f
}
if f!=0{goto k
}
p=1
l:g=10
h=p
i=b
j=0
goto c
e:u= *_i32(a,uint32(b))
e=u
goto b
k:p=d
goto l
g:q=l0- -64
goto h
i: *_i32(a,uint32(l1))=k
A= *_i32(a,uint32(k)+4)
if A&64!=0{goto m
}
r=262
n: *_i32(a,uint32(l1)+8)=r
goto j
m:r=6
goto n
}
func Fn8999(m*base.Module,l0 int32){a:=m.M
var g,b,e,d,h,c,i,j,k,l,n,f,o,p int32
g=m.G0
b=g-32
m.G0=b
e= *_i32(a,uint32(l0)+24)
if e==0{goto a
}
d=Fn13251(m,e,8940735,27)
a=m.M
if d==0{goto a
}
h=int32(*_u8(a,uint32(d)+8))
if h!=6{goto a
}
c= *_i32(a,uint32(d))
i=int32(*_u8(a,uint32(c)+4))
if i&64==0{goto d
}
e: *_i32(a,uint32(b)+16)=8393774
*_i32(a,uint32(b)+20)=c+20
Fn10898(m,0,2,8718192,b+16)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
l=int32(*_u8(a,uint32(c)+4))
if l&64!=0{goto c
}
n= *_i32(a,uint32(c))
f=n-1
*_i32(a,uint32(c))=f
if f!=0{goto c
}
Fn11415(m,c)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
c:m.G0=b+32
return
a: *_i32(a,uint32(b)+4)=8707918
*_i32(a,uint32(b))=8393774
Fn10898(m,0,2,8718192,b)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
goto c
d:j= *_i32(a,uint32(c))
*_i32(a,uint32(c))=j+1
goto e
b:return
}
func Fn9041(m*base.Module,l0 int32,l1 int32){a:=m.M
var w,n,x,c,y,d,b,z,h,e,A,o,B,i,j,p int32
var q,r,f,s,g,t,C,k,D,E,F,u,v,G,l,H int32
var I,J int32
w= *_i32(a,uint32(l0)+28)
if w!=1{goto d
}
d=l0+48
b= *(*int32)(unsafe.Add(a,_consts[54]))
z=int32(*_u8(a,uint32(l0)+56))
if z==8{goto e
}
l=b
f:if l==0{goto g
}
I= *_i32(a,uint32(l)+4)
Fn11503(m,3,1,I+20,0,d)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
return
d:n=1
Fn11502(m,n,n)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
c=0
Fn11503(m,1,c,c,c,c)
a=m.M
y=m.ExcPending
if y==0{return
}
a:return
e:h= *_i32(a,uint32(d))
if b==0{k=h
goto c
}
e= *_i32(a,uint32(h)+16)
if e==b{k=h
goto c
}
A=int32(*_u8(a,uint32(b)+16))
if A&1!=0{goto h
}
r=e
i:f= *_i32(a,uint32(r)+8)
s=base.B2i32(f==b)
if f==b{g=s
goto b
}
if f!=0{r=f
goto i
}
g=s
b:t=g
j:if t==0{goto k
}
C= *_i32(a,uint32(d))
k=C
c:D= *_i32(a,uint32(l0)+16)
E= *_i32(a,uint32(D-48))
F= *_i32(a,uint32(k-8))
u=1
if int32(uint32(E)>>(uint(F-u)%32))&u!=0{goto l
}
v=2
m: *_i32(a,uint32(l1)+8)=v
return
k:G= *(*int32)(unsafe.Add(a,_consts[54]))
l=G
goto f
h:o= *_i32(a,uint32(e)+312)
if o==0{goto n
}
B= *_i32(a,uint32(e)+328)
i=B
j=o-1
o:p= *_i32(a,uint32(i))
q=base.B2i32(p==b)
if p==b{g=q
goto b
}
if j!=0{i=i+4
j=j-1
goto o
}
g=q
goto b
n:t=0
goto j
l:v=3
goto m
g:Fn11503(m,9,1,0,18,d)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
return
}
func Fn9056(m*base.Module,l0 int32){a:=m.M
var d,e,b,j,k,l,f,n,o,g,p,q,r,c,s,h int32
var i,t,u,v,w,x int32
_=k
d=l0-56
e=l0-8
b= *_i32(a,uint32(e))
if b==0{goto b
}
*_i32(a,uint32(e))=0
j= *_i32(a,uint32(b)+164)
k=Fn13312(m,j,base.I64_rotl(base.I64_extend_i32_u(d),int64(61)))
a=m.M
l=m.ExcPending
if l!=0{goto a
}
f= *_i32(a,uint32(b)+164)
n= *_i32(a,uint32(f)+24)
if n!=0{goto b
}
Fn13313(m,f)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
g= *_i32(a,uint32(b)+164)
p=int32(*_u8(a,uint32(b)+80))
if p&1!=0{goto d
}
Fn11415(m,g)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
e: *_i32(a,uint32(b)+164)=0
b:Fn13803(m,l0-40)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
c= *_i32(a,uint32(d))
if c==0{goto c
}
s= *_i32(a,uint32(c)+8)
h=s-1
*_i32(a,uint32(c)+8)=h
i=c+8
if h==0{goto f
}
v= *_i32(a,uint32(c)+12)
if v&-1008!=0{goto c
}
Fn13207(m,i)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
c:Fn13600(m,l0)
a=m.M
x=m.ExcPending
if x==0{return
}
a:return
d:Fn38023(m,g)
a=m.M
goto e
f:Fn13596(m,i)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn13600(m,l0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
return
}
func Fn9084(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,b,e,o,f,p,g,c,q,h,r,s,i,j,k,l int32
var t,u,d,v,w int32
var x,y float64
n=m.G0
b=n-16
m.G0=b
e=1
o= *_i32(a,uint32(l0)+28)
if o!=e{goto d
}
c=l0+48
q=int32(*_u8(a,uint32(l0)+56))
if q&254==4{goto e
}
h=1
r=Fn11530(m,c,b+12,h)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r!=0{goto f
}
i=h
j=c
k=9
l=22
g:Fn11503(m,k,i,0,l,j)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b:m.G0=b+16
return
c:v=int32(*_u8(a,uint32(d)+8))
if v==4{goto h
}
y= *_f64(a,uint32(d))
*_i32(a,uint32(l1)+8)=5
*_f64(a,uint32(l1))=base.F64_ceil(y)
goto b
f:u= *_i32(a,uint32(b)+12)
d=u
goto c
d:f=1
Fn11502(m,f,f)
a=m.M
p=m.ExcPending
if p==0{g=0
i=g
j=0
k=e
l=g
goto g
}
a:return
e: *_i32(a,uint32(b)+12)=c
d=c
goto c
h:x=Fn13654(m,d)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l1)+8)=5
*_f64(a,uint32(l1))=x
goto b
}
func Fn9085(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,b,e,o,f,p,g,c,q,h,r,s,i,j,k,l int32
var t,u,d,v,w int32
var x,y float64
n=m.G0
b=n-16
m.G0=b
e=1
o= *_i32(a,uint32(l0)+28)
if o!=e{goto d
}
c=l0+48
q=int32(*_u8(a,uint32(l0)+56))
if q&254==4{goto e
}
h=1
r=Fn11530(m,c,b+12,h)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r!=0{goto f
}
i=h
j=c
k=9
l=22
g:Fn11503(m,k,i,0,l,j)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b:m.G0=b+16
return
c:v=int32(*_u8(a,uint32(d)+8))
if v==4{goto h
}
y= *_f64(a,uint32(d))
*_i32(a,uint32(l1)+8)=5
*_f64(a,uint32(l1))=base.F64_floor(y)
goto b
f:u= *_i32(a,uint32(b)+12)
d=u
goto c
d:f=1
Fn11502(m,f,f)
a=m.M
p=m.ExcPending
if p==0{g=0
i=g
j=0
k=e
l=g
goto g
}
a:return
e: *_i32(a,uint32(b)+12)=c
d=c
goto c
h:x=Fn13654(m,d)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l1)+8)=5
*_f64(a,uint32(l1))=x
goto b
}
func Fn9223(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,s,g,h,i,j,k,l,n,o,t,u,b,p int32
var q,v,c,w,x,y,r,z int32
d=0
e= *_i32(a,uint32(l0)+28)
if 2<=uint32(e){goto d
}
if e==0{b=d
goto a
}
h=l0+48
i=7
j=int32(*_u8(a,uint32(l0)+56))
if j==i{goto e
}
if j==1{b=d
goto a
}
k=9
l=h
n=i
o=1
f:Fn11503(m,k,o,0,n,l)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
return
a:p= *(*int32)(unsafe.Add(a,_consts[55]))
if p==0{goto g
}
c=p
h:if b!=0{goto i
}
c:y= *_i32(a,uint32(c)+24)
*_i32(a,uint32(l1)+8)=265
*_i32(a,uint32(l1))=y
r= *_i32(a,uint32(c)+24)
z= *_i32(a,uint32(r))
*_i32(a,uint32(r))=z+1
j:return
e:u= *_i32(a,uint32(h))
b=u
goto a
d:f=1
Fn11502(m,0,f)
a=m.M
s=m.ExcPending
if s==0{g=0
k=f
l=g
n=d
o=g
goto f
}
b:return
g:q=Fn11243(m)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
*(*int32)(unsafe.Add(a,_consts[55]))=q
c=q
goto h
i:w=Fn9216(m,c,b)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
if w== -1{goto j
}
goto c
goto c
}
func Fn9269(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,b,c,n,e,o,p,q,g,r,h,s,t,d,f,i int32
var u,v,j,k,w int32
l=m.G0
b=l-16
m.G0=b
c= *_i32(a,uint32(l1))
n=int32(*_u8(a,uint32(l1)+8))
if n==6{d=l1
f=c
goto b
}
*_i32(a,uint32(b))=c
e= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+8)=e
o= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b)+4)=o
if e&65280!=0{goto c
}
g=e
d:if g&255==6{goto e
}
h=Fn11532(m,b,1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if h!=0{d=b
f=h
goto b
}
Fn11508(m,1,4,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
k=b
f:Fn13803(m,k)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
g:m.G0=b+16
return
b:i=Fn13713(m,f)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(l0))=i
v= *_i32(a,uint32(i)+4)
if v&64!=0{goto h
}
j=262
i: *_i32(a,uint32(l0)+8)=j
if d!=b{goto g
}
k=d
goto f
c:p= *_i32(a,uint32(c))
*_i32(a,uint32(c))=p+1
q=int32(*_u8(a,uint32(b)+8))
g=q
goto d
e:r= *_i32(a,uint32(b))
d=b
f=r
goto b
a:return
h:j=6
goto i
}
func Fn9289(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,G,n,H,d,I,J,o,p,K,e,f,L,N,q,r int32
var O,s,t,u,v,w,x,P,g,y,b,z,h,i,j,A int32
var B,C,k,D,l,E,F int32
c=0
G= *_i32(a,uint32(l0)+28)
if G!=2{goto d
}
d=l0+48
I=int32(*_u8(a,uint32(l0)+56))
if I==6{goto e
}
o=1
p=Fn11520(m,d,o)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if p==0{s=d
t=o
goto f
}
e=p
g:f=l0- -64
L=int32(*_u8(a,uint32(l0)+72))
if L==6{goto h
}
q=2
r=Fn11520(m,f,q)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if r!=0{g=r
goto b
}
s=f
t=q
f:u=s
v=t
w=4
x=9
i:Fn11503(m,x,v,0,w,u)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
return
b:y= *_i32(a,uint32(e)+16)
b= *_i32(a,uint32(g)+16)
if uint32(b)<=uint32(y){goto j
}
F=2
k: *_i32(a,uint32(l1)+8)=F
return
d:n=2
Fn11502(m,n,n)
a=m.M
H=m.ExcPending
if H==0{u=c
v=c
w=c
x=1
goto i
}
a:return
e:J= *_i32(a,uint32(d))
e=J
goto g
h:N= *_i32(a,uint32(f))
g=N
goto b
j:z=20
h=0
if b==h{l=h
goto c
}
i=y+e-b+z
j=g+z
A=b
l:B=int32(*_u8(a,uint32(i)))
C=int32(*_u8(a,uint32(j)))
if B==C{goto m
}
l=B-C
c:if l!=0{goto n
}
E=3
o:F=E
goto k
m:k=1
D=A-k
if D!=0{i=i+k
j=j+k
A=D
goto l
}
l=h
goto c
n:E=2
goto o
}
func Fn9528(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,b,k,l,n,o,p,q,r,d,f,s,c,g,h,t int32
var u,v,w,x,y,z,A,B,C,e int32
var i int64
j=m.G0
b=j-48
m.G0=b
if l2==0{goto b
}
k= *_i32(a,uint32(l0)+12)
l= *_i32(a,uint32(k))
n=Fn14748(m,l,l2)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if 0<=n{goto b
}
*_i32(a,uint32(b)+16)=l2
Fn10898(m,0,2,9591010,b+16)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
e= -1
c:m.G0=b+48
return e
b:q= *_i32(a,uint32(l0)+12)
r=1
*_u8(a,uint32(q)+16)=uint8(r)
d=b+28
i=0
*_i64(a,uint32(d)+12)=i
*_i64(a,uint32(d)+4)=i
*_i32(a,uint32(d))=27832196
f= *_i32(a,uint32(l0)+12)
s= *_i32(a,uint32(f)+12)
*_i32(a,uint32(f)+12)=s+1
c=b+28
g= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(c)+12)=g
*_i32(a,uint32(c)+4)=l1+20
h=0
*_i32(a,uint32(c)+16)=h
*_i32(a,uint32(c)+8)=g
t= *_i32(a,uint32(c))
if t==h{goto d
}
e:u= *_i32(a,uint32(l0)+12)
v= *_i32(a,uint32(u))
w=Fn14756(m,v,b+28)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w<0{goto f
}
Fn9529(m,l0)
a=m.M
C=m.ExcPending
if C==0{e=0
goto c
}
a:return 0
d: *_i32(a,uint32(c))=27832196
goto e
f:y= *_i32(a,uint32(l0)+12)
z= *_i32(a,uint32(y)+4)
A= *_i32(a,uint32(z)+4)
*_i32(a,uint32(b))=A
Fn10898(m,0,2,8635152,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
e= -1
goto c
}
func Fn9748(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,g,h,i,j,k int64
var l,n,c,o,p,q,r,s,b,t,d,e int32
f= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(l0)+8)=f
g= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(l0)+16)=g
l= *_i32(a,uint32(l1)+24)
if l!=0{goto c
}
*_i32(a,uint32(l0)+24)=0
r= *_i32(a,uint32(l1)+28)
if r!=0{goto d
}
*_i32(a,uint32(l0)+28)=0
j= *_i64(a,uint32(l1)+32)
*_i64(a,uint32(l0)+32)=j
a:k= *_i64(a,uint32(l1)+40)
*_i64(a,uint32(l0)+40)=k
e=1
e:return e
c:n= *_i32(a,uint32(l2))
c=m.T0[n].(func(*base.Module,int32,int32)int32)(m,l2,4)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
*_i32(a,uint32(l0)+24)=c
if c==0{goto f
}
p= *_i32(a,uint32(l1)+24)
q= *_i32(a,uint32(p))
*_i32(a,uint32(c))=q
*_i32(a,uint32(l0)+36)=0
*_i64(a,uint32(l0)+28)=0
goto a
b:return 0
f:return 0
d:s= *_i32(a,uint32(l2))
b=m.T0[s].(func(*base.Module,int32,int32)int32)(m,l2,16)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
*_i32(a,uint32(l0)+28)=b
if b==0{e=0
goto e
}
d= *_i32(a,uint32(l1)+28)
h= *_i64(a,uint32(d)+8)
*_i64(a,uint32(b)+8)=h
i= *_i64(a,uint32(d))
*_i64(a,uint32(b))=i
*_i64(a,uint32(l0)+32)=0
goto a
}
func Fn9961(m*base.Module,l0 int32)int32{b:=m.M
var a,e,f,n,q,g,h,i,c,o,j,p,k,d,l,r int32
a=l0
e=0-l0
d:f=int32(*(*uint8)(unsafe.Add(b,uint32(a))))
if uint32(f-9)<5{goto a
}
if f==32{goto a
}
if f==0{goto e
}
i=Fn37997(m,a)
b=m.M
if i<2{goto f
}
c=a+i-1
g:o=int32(*(*uint8)(unsafe.Add(b,uint32(c))))
if base.B2i32(5<=uint32(o-9))&base.B2i32(o!=32)!=0{goto h
}
j=c-1
if uint32(a)<uint32(j){c=j
goto g
}
k=j+1
b:d=k+e
l=Fn38022(m,d+1)
b=m.M
if d!=0{goto i
}
j:r=0
*(*uint8)(unsafe.Add(b,uint32(l+d)))=uint8(r)
return l
h:k=c+1
goto b
a:p=1
a=a+p
e=e-p
goto d
e:n=9844351
q=Fn37997(m,n)
b=m.M
g=q+1
h=Fn38022(m,g)
b=m.M
if h==0{goto c
}
if g==0{goto c
}
base.MemoryCopy(m,h,n,g)
c:return h
f:k=a+i
goto b
i:base.MemoryCopy(m,l,a,d)
goto j
}
func Fn10151(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,h,b,i,j,k,l,n,o,p,q,f,d,r,s,g int32
var t,u,v,c int32
e=0
h=m.G0
b=h-32
m.G0=b
*_u8(a,uint32(b)+31)=uint8(e)
i=int32(*(*uint8)(unsafe.Add(a,_consts[56])))
if i&1==e{goto d
}
k= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+16)=b+31
l=Fn11538(m,k,9136266,b+16)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l== -1{goto b
}
o=Fn13254(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=o
q= *(*int32)(unsafe.Add(a,_consts[57]))
f= *_i32(a,uint32(q))
if f!=0{goto e
}
c:t=int32(*_u8(a,uint32(b)+31))
if t!=1{goto b
}
u= *(*int32)(unsafe.Add(a,_consts[57]))
Fn9926(m,u,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c=Fn38022(m,16)
a=m.M
*_i32(a,uint32(c)+8)=7669
*_i32(a,uint32(c)+12)=0
*_i64(a,uint32(c))=0
*(*int32)(unsafe.Add(a,_consts[57]))=c
b:m.G0=b+32
return
d: *_i32(a,uint32(b))=8690115
Fn13870(m,2,9565637,b)
a=m.M
j=m.ExcPending
if j==0{goto b
}
a:return
e:d=f
f:r= *_i32(a,uint32(d))
Fn11571(m,l1,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
g= *_i32(a,uint32(d)+8)
if g!=0{d=g
goto f
}
goto c
goto c
}
func Fn10304(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,o,p,c,h,d,e,q,f,i,r,j,k,l,g,b int32
n= *_i32(a,uint32(l0)+28)
if n!=0{goto e
}
p= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(p-16))
if c==0{goto c
}
h= -1
if c==0{b=h
goto a
}
d= *_i32(a,uint32(c)+64)
if d==0{b=h
goto a
}
e=0
q= *_i32(a,uint32(d)+4)
if q!=1{b=e
goto a
}
f= *_i32(a,uint32(c)+68)
if f==0{goto f
}
r= *_i32(a,uint32(f)+4)
switch r-2{case 0:goto g
default:b=e
case 16:goto h
}
a:if b!=1{goto c
}
*_i32(a,uint32(l1)+8)=3
return
e:Fn11501(m)
a=m.M
o=m.ExcPending
if o==0{return
}
return
c: *_i32(a,uint32(l1)+8)=2
return
b: *_i32(a,uint32(c)+68)=g
b=1
goto a
d:l= *_i32(a,uint32(d)+44)
if l==0{b=e
goto a
}
g=l
goto b
f:i= *_i32(a,uint32(d)+48)
if i!=0{g=i
goto b
}
goto d
g:k= *_i32(a,uint32(f)+24)
if k==0{b=e
goto a
}
g=k
goto b
h:j= *_i32(a,uint32(f))
if j==0{goto d
}
g=j
goto b
}
func Fn10400(m*base.Module,l0 int32,l1 int32){a:=m.M
var w,c,x,y,z,A,B,b,C,D,o,h,E,p,i,q int32
var d,e,r,F,G,s,j,t,k,f,H,I,u,J,g,K int32
var L,l int32
var v,N,O,n,P int64
_=N
w=m.G0
c=w-16
m.G0=c
x= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c)+4)=c+8
*_i32(a,uint32(c))=c+12
y=Fn11538(m,x,9237720,c)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y== -1{goto c
}
A= *_i32(a,uint32(c)+12)
B= *_i32(a,uint32(c)+8)
b=Fn10399(m,A,B)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if b==0{goto c
}
D= *_i32(a,uint32(l0)+16)
o= *_i32(a,uint32(D-52))
v= *_i64(a,uint32(b)+8)
if v==0{goto h
}
n=v
i:h= *_i32(a,uint32(o)+16)
E= *_i32(a,uint32(o)+12)
p= *_i32(a,uint32(h+(E|base.I32_wrap_i64(n))<<2))
if p== -1{goto j
}
i=p+h
q= *_i32(a,uint32(i)+24)
if q==b{k=i
goto d
}
d=i
e=q
k:P= *_i64(a,uint32(d)+16)
if P!=n{goto b
}
if e==0{goto b
}
r= *_i32(a,uint32(e)+16)
F= *_i32(a,uint32(b)+16)
if r!=F{goto b
}
G=Fn37983(m,e+20,b+20,r)
a=m.M
if G==0{k=d
goto d
}
b:s= *_i32(a,uint32(d)+12)
if s== -1{goto l
}
j=s+h
t= *_i32(a,uint32(j)+24)
if t!=b{d=j
e=t
goto k
}
k=j
d:f=k
e:H=int32(*_u8(a,uint32(b)+4))
if H&64!=0{goto f
}
I= *_i32(a,uint32(b))
u=I-1
*_i32(a,uint32(b))=u
if u!=0{goto f
}
Fn11415(m,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
f:if f==0{l=2
goto g
}
g= *_i32(a,uint32(f))
*_i32(a,uint32(l1))=g
K=int32(*_u8(a,uint32(g)+4))
if K&64!=0{l=6
goto g
}
L= *_i32(a,uint32(g))
*_i32(a,uint32(g))=L+1
l=262
g: *_i32(a,uint32(l1)+8)=l
c:m.G0=c+16
return
a:return
h:N=Fn13772(m,b)
a=m.M
O= *_i64(a,uint32(b)+8)
n=O
goto i
j:f=0
goto e
l:f=0
goto e
}
func Fn10503(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,b,y,z,A,B,h,c,C,D,k,E,F,d,G,H int32
var I,l,n,J,o,K,f,i,L,p,N,O,q,j,e,r int32
var P,s,g,t,u int32
var v,w,Q int64
x=m.G0
b=x-48
m.G0=b
*_i64(a,uint32(b)+24)=0
y= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+40
*_i32(a,uint32(b)+4)=b+32
*_i32(a,uint32(b)+8)=b+24
z=Fn11538(m,y,8784345,b)
a=m.M
A=m.ExcPending
if A!=0{goto c
}
if z== -1{goto d
}
B= *_i32(a,uint32(l0)+16)
h= *_i32(a,uint32(B-32))
if h!=0{goto f
}
g:Fn13880(m,8521288,0)
a=m.M
C=m.ExcPending
if C!=0{goto c
}
d:m.G0=b+48
return
c:return
h:D=int32(*_u8(a,uint32(h)+14))
if D==1{goto i
}
v= *_i64(a,uint32(b)+40)
w= *_i64(a,uint32(b)+32)
F=m.G0
d=F-16
m.G0=d
*_i64(a,uint32(d)+8)=w
G=Fn37388(m,w,d+4,c+8)
a=m.M
if G<0{goto j
}
H=int32(*_u16(a,uint32(d)+4))
I=int32(*_u16(a,uint32(d)+6))
l=d+8
n=0
J=Fn37387(m,c,v,n,n)
a=m.M
if J!=0{goto k
}
s= -1
l:g=s
a:t=g
m:m.G0=d+16
if t!=0{goto n
}
u=3
o: *_i32(a,uint32(l1)+8)=u
goto d
f:c= *_i32(a,uint32(h))
if c!=0{goto h
}
goto g
i:k=0
Fn13876(m,k,9049254,k)
a=m.M
E=m.ExcPending
if E!=0{goto c
}
goto d
j:t= -1
goto m
k:o= *_i32(a,uint32(c)+24)
if o&2!=0{goto p
}
if o&8!=0{goto q
}
K= *_i32(a,uint32(c)+64)
f=K+base.I32_wrap_i64(v)<<4
i= *_i32(a,uint32(f))
if i==0{goto b
}
L=int32(*_u16(a,uint32(i)+84))
if L!=1{goto b
}
p= *_i32(a,uint32(f)+4)
if p!=0{goto r
}
s:O= *_i32(a,uint32(f)+8)
if O!=0{goto b
}
Fn37398(m,c+8,28,0)
a=m.M
g= -1
goto a
p:Fn37398(m,c+8,25,0)
a=m.M
g= -1
goto a
q:Fn37398(m,c+8,34,0)
a=m.M
g= -1
goto a
b:q= *_i32(a,uint32(f)+4)
if q!=0{e=q
goto e
}
j=Fn37381(m,i)
a=m.M
*_i32(a,uint32(f)+4)=j
if j!=0{e=j
goto e
}
Fn37398(m,c+8,14,0)
a=m.M
g= -1
goto a
r:N=int32(*_u8(a,uint32(p)))
if N&64!=0{goto b
}
goto s
e: *_u16(a,uint32(e)+22)=uint16(I)
*_u16(a,uint32(e)+20)=uint16(H)
if l!=0{goto t
}
r=0
u: *_u8(a,uint32(e)+7)=uint8(r)
P= *_i32(a,uint32(e))
*_i32(a,uint32(e))=P|32
s=0
goto l
t:Q= *_i64(a,uint32(l))
*_i64(a,uint32(e)+96)=Q
r=1
goto u
n:u=2
goto o
}
func Fn10661(m*base.Module,l0 int32)int32{a:=m.M
var g,h,i,j,k,c,l,n,o,p,q,b,r,d,s,e int32
var t,f,u,v,w,x,y,z,A,B int32
g=m.G0
h=m.G4
if g-h<65536{goto b
}
i=m.G0
m.G0=i-32
j= *(*int32)(unsafe.Add(a,_consts[58]))
k= *(*int32)(unsafe.Add(a,_consts[59]))
c=m.T0[k].(func(*base.Module,int32,int32)int32)(m,1,j<<2+8)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *(*int32)(unsafe.Add(a,_consts[60]))
o=m.T0[n].(func(*base.Module)int32)(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(c)+4)=o
q= *(*int32)(unsafe.Add(a,_consts[59]))
b=m.T0[q].(func(*base.Module,int32,int32)int32)(m,1,712)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(c))=b
d=b+92
Fn10579(m,d,0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(b)+88)=d
e=b+56
Fn10576(m,e)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
f=4096
*_i32(a,uint32(b)+704)=f
*_i32(a,uint32(b)+24)=0
*_i32(a,uint32(b)+52)=e
u= *(*int32)(unsafe.Add(a,_consts[61]))
v=m.T0[u].(func(*base.Module,int32)int32)(m,f)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(b)+700)=v
x= *_i32(a,uint32(l0)+864)
y= *_i32(a,uint32(x)+164)
z=m.T0[y].(func(*base.Module,int32)int32)(m,l0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(b))=z
B=m.G0
m.G0=B+32
return c
b:base.Wasm_trap_unreachable()
for{}
a:return 0
}
func Fn10662(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,h,i,j,k,f,g,l,b,n,c,o,d,p,q,r int32
var s,t int32
var u,v,w,x,y int64
e=l0
h=m.G0
i=m.G4
if h-i<65536{goto c
}
j=m.G0
m.G0=j-32
k= *(*int32)(unsafe.Add(a,_consts[58]))
f=k<<2
g=(f+20)& -8
l= *(*int32)(unsafe.Add(a,_consts[62]))
b=m.T0[l].(func(*base.Module,int32,int32,int32)int32)(m,1,g+f+72,e)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if b!=0{goto d
}
b:t=m.G0
m.G0=t+32
return b
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d: *_u8(a,uint32(b)+12)=uint8(e)
c=g+b
*_u8(a,uint32(c)+26)=uint8(e)
*_i32(a,uint32(b)+8)=c
o= *(*int32)(unsafe.Add(a,_consts[63]))
d=m.T0[o].(func(*base.Module)int32)(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
u= *_i64(a,uint32(d)+32)
*_i64(a,uint32(c)+60)=u
v= *_i64(a,uint32(d)+24)
*_i64(a,uint32(c)+52)=v
w= *_i64(a,uint32(d)+16)
*_i64(a,uint32(c)+44)=w
x= *_i64(a,uint32(d)+8)
*_i64(a,uint32(c)+36)=x
y= *_i64(a,uint32(d))
*_i64(a,uint32(c)+28)=y
q= *_i32(a,uint32(b)+8)
r= *_i32(a,uint32(q)+28)
m.T0[r].(func(*base.Module,int32,int32,int32))(m,b,l1,l2)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
goto b
}
func Fn11011(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var d,a,e,f,g,h,i,j,k,l,n,c,o,p,q int32
_,_=e,o
d=m.G0
a=d-4304
m.G0=a
base.MemoryFill(m,a+4160,int32(0),int32(144))
*(*int32)(unsafe.Add(b,uint32(a)))=l0
*(*int32)(unsafe.Add(b,uint32(a)+4))=47
*(*int32)(unsafe.Add(b,uint32(a)+8))=l1
e=Fn11088(m,a- -64,4096,8607028,a)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
g=Fn14104(m,a- -64,a+4160)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
if g!=0{goto b
}
i= *(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[64])))
if i&61440!=32768{goto b
}
j=Fn37934(m,a- -64,8685424)
b=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn13760(m,a+24,j,a- -64)
b=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *(*int32)(unsafe.Add(b,uint32(a)+24))
if n!=0{goto d
}
c:Fn13768(m,a+24)
b=m.M
q=m.ExcPending
if q!=0{goto a
}
b:m.G0=a+4304
return
a:return
d:c=0
*(*uint8)(unsafe.Add(b,_consts[65]))=uint8(c)
*(*int32)(unsafe.Add(b,_consts[66]))=c
o=Fn13390(m,a+24,1,c,8505,l2)
b=m.M
p=m.ExcPending
if p!=0{goto a
}
goto c
goto c
}
func Fn11022(m*base.Module)int32{a:=m.M
var n,c,f,o,p,y,z,A,B,C,D,g,h,q,i,E int32
var j,r,k,l,F,s,G,t,d,b,H,u,v,I,w,J int32
var K,L,N,e,x int32
n= *(*int32)(unsafe.Add(a,_consts[67]))
if n==0{goto f
}
x=n
g:return x
f:c= *(*int32)(unsafe.Add(a,_consts[68]))
if c==0{goto b
}
f= *_i32(a,uint32(c)+16)
if 2<=uint32(f){goto h
}
if f==0{goto b
}
B=int32(*_u8(a,uint32(c+20)))
if B==47{goto b
}
i:C=Fn11472(m,c+20,f)
a=m.M
D=m.ExcPending
if D!=0{goto c
}
e=C
d: *(*int32)(unsafe.Add(a,_consts[67]))=e
x=e
goto g
b:g=9229386
h=0
Fn37763(m)
a=m.M
q=Fn37989(m,g,61)
a=m.M
if g==q{goto j
}
i=q-g
E=int32(*_u8(a,uint32(i)+uint32(_consts[69])))
if E!=0{d=h
goto a
}
j= *(*int32)(unsafe.Add(a,_consts[70]))
if j==0{d=h
goto a
}
r= *_i32(a,uint32(j))
if r==0{d=h
goto a
}
k=r
l=j+4
k:F=Fn38000(m,g,k,i)
a=m.M
if F==0{goto l
}
m:t= *_i32(a,uint32(l))
if t!=0{k=t
l=l+4
goto k
}
d=h
a:b=d
n:if b==0{goto e
}
H=int32(*_u8(a,uint32(b)))
if H==0{goto e
}
u=Fn37997(m,b)
a=m.M
v=u-1
I=int32(*_u8(a,uint32(b+v)))
if I==47{goto o
}
w=u
p:J=Fn11472(m,b,w)
a=m.M
K=m.ExcPending
if K!=0{goto c
}
e=J
goto d
h:o=c+20
p=f-1
y=int32(*_u8(a,uint32(o+p)))
if y!=47{goto i
}
z=Fn11472(m,o,p)
a=m.M
A=m.ExcPending
if A==0{e=z
goto d
}
c:return 0
e:L=Fn11471(m,8690538)
a=m.M
N=m.ExcPending
if N!=0{goto c
}
e=L
goto d
j:b=0
goto n
q:d=s+1
goto a
l:s=k+i
G=int32(*_u8(a,uint32(s)))
if G==61{goto q
}
goto m
o:w=v
goto p
}
func Fn11163(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,b,h,i,c,n,e,o,p,q,j,r,s,t,u,d int32
var v,f,w,g,k int32
l=m.G0
b=l-272
m.G0=b
h= *_i32(a,uint32(l0)+4)
i= *_i32(a,uint32(h)+4)
if 0<=i{goto d
}
s= *_i32(a,uint32(h))
t=Fn37951(m,l1,1,l2,s)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
d=t
b:v=int32(*(*uint8)(unsafe.Add(a,_consts[71])))
if v!=1{g=d
goto c
}
f=0
Fn8856(m,f,f,f)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
g=d
c:k=g
e:m.G0=b+272
return k
d:c=Fn14037(m,i,l1,l2)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if 0<=c{d=c
goto b
}
e= *(*int32)(unsafe.Add(a,_consts[38]))
if e==6{k=0
goto e
}
if e==27{g=c
goto c
}
o=int32(*_u8(a,uint32(l0)+101))
if o&1!=0{d=c
goto b
}
p=Fn10949(m,e,b+16,256)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(b)+8)=p
*_i32(a,uint32(b)+4)=e
*_i32(a,uint32(b))=l2
j=0
Fn11193(m,l0,j,8,j,4,8619279,b)
a=m.M
r=m.ExcPending
if r==0{d=c
goto b
}
a:return 0
}
func Fn11220(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,j,b,c,e,f,d,g,k,l int32
var h,n int64
if l1==0{goto b
}
j= *_i32(a,uint32(l1)+16)
b=l1+20
c=j
c:e= *_i32(a,uint32(l0)+100)
if e&4!=0{goto d
}
if e&8!=0{goto e
}
l=Fn37982(m,b,10,c)
a=m.M
return l
b:i= *_i32(a,uint32(l0)+128)
h= *_i64(a,uint32(l0)+136)
n= *_i64(a,uint32(l0)+144)
b=i+base.I32_wrap_i64(h)
c=base.I32_wrap_i64(n-h)
goto c
d:f=Fn37982(m,b,13,c)
a=m.M
d=Fn37982(m,b,10,c)
a=m.M
if f==0{goto a
}
if d==f+1{goto a
}
if uint32(d)<uint32(f){goto f
}
g=0
g:if g==0{*_i32(a,uint32(l0)+100)=e&-13|8
return f
}
h: *_i32(a,uint32(l0)+100)=e& -5
return d
a:if d!=0{goto h
}
return 0
f:g=d
goto g
e:k=Fn37982(m,b,13,c)
a=m.M
return k
}
func Fn11232(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,b,f,g,i,h,j,k,l,p,c,q,r,s,d,t int32
var u,n,e int32
o=m.G0
b=o-16
m.G0=b
f=Fn37997(m,l0)
a=m.M
if f!=0{goto d
}
e:p= *(*int32)(unsafe.Add(a,_consts[72]))
c=m.T0[p].(func(*base.Module,int32,int32,int32)int32)(m,l0,f,1)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
*_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=l1
r=Fn13284(m,28087856,c,b)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
if r!=0{goto f
}
d= -1
g:t=int32(*_u8(a,uint32(c)+4))
if t&64!=0{e=d
goto a
}
u= *_i32(a,uint32(c))
n=u-1
*_i32(a,uint32(c))=n
if n!=0{e=d
goto a
}
Fn38023(m,c)
a=m.M
e=d
a:m.G0=b+16
return e
c:e= -1
goto a
d:g=l0
i=f
h:h=int32(*_u8(a,uint32(g)))
if base.B2i32(uint32(h-48)<10)|base.B2i32(uint32(h|32-97)<26)==0{goto i
}
j:k=1
l=i-k
if l!=0{g=g+k
i=l
goto h
}
goto e
i:j=h-43
if 3<uint32(j){goto c
}
if j==1{goto c
}
goto j
b:return 0
f:d=0
goto g
}
func Fn11349(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var o,c,d,p,q,h,i,b,j,k,e,r,s,t,u,v int32
var f,g,l,n,w,x int32
var y int64
_,_,_=p,r,w
o=m.G0
c=o-16
m.G0=c
*_i32(a,uint32(c))=l1
d= *(*int32)(unsafe.Add(a,_consts[73]))
p=Fn37939(m,d,8391047,c)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
h= *_i32(a,uint32(l0)+44)
i= *_i32(a,uint32(l0)+60)
if h!=0-i{goto c
}
d:w=Fn37951(m,9720376,2,1,d)
a=m.M
x=m.ExcPending
if x==0{m.G0=c+16
return
}
a:return
c:b=0
j=h
k=i
e=1
e:y= *_i64(a,uint32(l2+int32(uint32(b)>>3)&536870904))
if base.I32_wrap_i64(int64(uint64(y)>>(uint(base.I64_extend_i32_u(b))%64)))&1!=0{goto f
}
f=j
g=k
l=e
g:n=b+1
if uint32(n)<uint32(f+g){b=n
j=f
k=g
e=l
goto e
}
goto d
f:if e==0{goto h
}
b:Fn11341(m,l0,8,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(l0)+60)
v= *_i32(a,uint32(l0)+44)
f=v
g=u
l=0
goto g
h:r=Fn37951(m,9716809,2,1,d)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
goto b
}
func Fn11377(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,l,h,n,i,b,o,c,p,j,q,k,r,s,t,d int32
var u,e,f int32
g=int32(*_u8(a,uint32(l1)+25))
if g==8{goto c
}
if g&6!=0{goto d
}
b= *_i32(a,uint32(l0)+124)
o= *_i32(a,uint32(l1)+4)
c=b+o<<4
p=int32(*_u8(a,uint32(c)+9))
if p==0{d=b
goto a
}
j= *_i32(a,uint32(c))
q= *_i32(a,uint32(j))
k=q-1
*_i32(a,uint32(j))=k
if k!=0{d=b
goto a
}
r= *_i32(a,uint32(c))
Fn13802(m,r)
a=m.M
s=m.ExcPending
if s!=0{goto e
}
t= *_i32(a,uint32(l0)+124)
d=t
a:u= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(d+u<<4)+8)=1
*_i32(a,uint32(l1)+24)=0
*_i64(a,uint32(l1)+4)= -1
e= -1
f=12
b: *_i32(a,uint32(f+l1))=e
return
c:l=49
*_u8(a,uint32(l1)+24)=uint8(l)
h=0
*_u16(a,uint32(l1)+26)=uint16(h)
*_i64(a,uint32(l1)+8)= -1
e=h
f=16
goto b
d:n=70
*_u8(a,uint32(l1)+24)=uint8(n)
i=0
*_u16(a,uint32(l1)+26)=uint16(i)
*_i64(a,uint32(l1)+8)= -1
e=i
f=16
goto b
e:return
}
func Fn11434(m*base.Module)int32{a:=m.M
var k,l,n,b,o,p,q,r,s,d,h,i,c,e,t,u int32
var f,j,v,w,x,g,y int32
k=m.G0
l=m.G4
if k-l<65536{goto d
}
n=m.G0
m.G0=n-32
b= *(*int32)(unsafe.Add(a,_consts[74]))
o= *_i32(a,uint32(b))
if o!=0{goto e
}
s= *_i32(a,uint32(b)+8)
d=s+8
*_i32(a,uint32(b)+8)=d
h= *_i32(a,uint32(b)+12)
if uint32(d)<uint32(h){goto f
}
i=d
g: *_i32(a,uint32(b)+12)=i
c= *_i32(a,uint32(b)+20)
if c!=0{goto h
}
v=Fn11424(m,b,0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
g=v
b:y=m.G0
m.G0=y+32
return g
d:base.Wasm_trap_unreachable()
for{}
e:p= *_i32(a,uint32(b)+216)
q=m.T0[p].(func(*base.Module,int32)int32)(m,8)
a=m.M
r=m.ExcPending
if r==0{g=q
goto b
}
a:return 0
f:i=h
goto g
i:Fn11412(m,9034478)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
h:e= *_i32(a,uint32(c))
if e!=0{goto j
}
c: *_i32(a,uint32(b)+20)=e
g=c
goto b
j:t= *_i32(a,uint32(b)+16)
u= *_i32(a,uint32(c)+4)
f=t^(u^(c+4))
j=8
if e!=int32(uint32((f^base.I32_rotr(f,int32(16)))&-16711936)>>(uint(j)%32))^base.I32_rotr(f,j){goto i
}
goto c
goto c
}
func Fn11435(m*base.Module)int32{a:=m.M
var k,l,n,b,o,p,q,r,s,d,h,i,c,e,t,u int32
var f,j,v,w,x,g,y int32
k=m.G0
l=m.G4
if k-l<65536{goto d
}
n=m.G0
m.G0=n-32
b= *(*int32)(unsafe.Add(a,_consts[74]))
o= *_i32(a,uint32(b))
if o!=0{goto e
}
s= *_i32(a,uint32(b)+8)
d=s+16
*_i32(a,uint32(b)+8)=d
h= *_i32(a,uint32(b)+12)
if uint32(d)<uint32(h){goto f
}
i=d
g: *_i32(a,uint32(b)+12)=i
c= *_i32(a,uint32(b)+24)
if c!=0{goto h
}
v=Fn11424(m,b,1)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
g=v
b:y=m.G0
m.G0=y+32
return g
d:base.Wasm_trap_unreachable()
for{}
e:p= *_i32(a,uint32(b)+216)
q=m.T0[p].(func(*base.Module,int32)int32)(m,16)
a=m.M
r=m.ExcPending
if r==0{g=q
goto b
}
a:return 0
f:i=h
goto g
i:Fn11412(m,9034478)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
h:e= *_i32(a,uint32(c))
if e!=0{goto j
}
c: *_i32(a,uint32(b)+24)=e
g=c
goto b
j:t= *_i32(a,uint32(b)+16)
u= *_i32(a,uint32(c)+12)
f=t^(u^(c+12))
j=8
if e!=int32(uint32((f^base.I32_rotr(f,int32(16)))&-16711936)>>(uint(j)%32))^base.I32_rotr(f,j){goto i
}
goto c
goto c
}
func Fn11436(m*base.Module)int32{a:=m.M
var k,l,n,b,o,p,q,r,s,d,h,i,c,e,t,u int32
var f,j,v,w,x,g,y int32
k=m.G0
l=m.G4
if k-l<65536{goto d
}
n=m.G0
m.G0=n-32
b= *(*int32)(unsafe.Add(a,_consts[74]))
o= *_i32(a,uint32(b))
if o!=0{goto e
}
s= *_i32(a,uint32(b)+8)
d=s+24
*_i32(a,uint32(b)+8)=d
h= *_i32(a,uint32(b)+12)
if uint32(d)<uint32(h){goto f
}
i=d
g: *_i32(a,uint32(b)+12)=i
c= *_i32(a,uint32(b)+28)
if c!=0{goto h
}
v=Fn11424(m,b,2)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
g=v
b:y=m.G0
m.G0=y+32
return g
d:base.Wasm_trap_unreachable()
for{}
e:p= *_i32(a,uint32(b)+216)
q=m.T0[p].(func(*base.Module,int32)int32)(m,24)
a=m.M
r=m.ExcPending
if r==0{g=q
goto b
}
a:return 0
f:i=h
goto g
i:Fn11412(m,9034478)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
h:e= *_i32(a,uint32(c))
if e!=0{goto j
}
c: *_i32(a,uint32(b)+28)=e
g=c
goto b
j:t= *_i32(a,uint32(b)+16)
u= *_i32(a,uint32(c)+20)
f=t^(u^(c+20))
j=8
if e!=int32(uint32((f^base.I32_rotr(f,int32(16)))&-16711936)>>(uint(j)%32))^base.I32_rotr(f,j){goto i
}
goto c
goto c
}
func Fn11437(m*base.Module)int32{a:=m.M
var k,l,n,b,o,p,q,r,s,d,h,i,c,e,t,u int32
var f,j,v,w,x,g,y int32
k=m.G0
l=m.G4
if k-l<65536{goto d
}
n=m.G0
m.G0=n-32
b= *(*int32)(unsafe.Add(a,_consts[74]))
o= *_i32(a,uint32(b))
if o!=0{goto e
}
s= *_i32(a,uint32(b)+8)
d=s+32
*_i32(a,uint32(b)+8)=d
h= *_i32(a,uint32(b)+12)
if uint32(d)<uint32(h){goto f
}
i=d
g: *_i32(a,uint32(b)+12)=i
c= *_i32(a,uint32(b)+32)
if c!=0{goto h
}
v=Fn11424(m,b,3)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
g=v
b:y=m.G0
m.G0=y+32
return g
d:base.Wasm_trap_unreachable()
for{}
e:p= *_i32(a,uint32(b)+216)
q=m.T0[p].(func(*base.Module,int32)int32)(m,32)
a=m.M
r=m.ExcPending
if r==0{g=q
goto b
}
a:return 0
f:i=h
goto g
i:Fn11412(m,9034478)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
h:e= *_i32(a,uint32(c))
if e!=0{goto j
}
c: *_i32(a,uint32(b)+32)=e
g=c
goto b
j:t= *_i32(a,uint32(b)+16)
u= *_i32(a,uint32(c)+28)
f=t^(u^(c+28))
j=8
if e!=int32(uint32((f^base.I32_rotr(f,int32(16)))&-16711936)>>(uint(j)%32))^base.I32_rotr(f,j){goto i
}
goto c
goto c
}
func Fn11438(m*base.Module)int32{a:=m.M
var k,l,n,b,o,p,q,r,s,d,h,i,c,e,t,u int32
var f,j,v,w,x,g,y int32
k=m.G0
l=m.G4
if k-l<65536{goto d
}
n=m.G0
m.G0=n-32
b= *(*int32)(unsafe.Add(a,_consts[74]))
o= *_i32(a,uint32(b))
if o!=0{goto e
}
s= *_i32(a,uint32(b)+8)
d=s+40
*_i32(a,uint32(b)+8)=d
h= *_i32(a,uint32(b)+12)
if uint32(d)<uint32(h){goto f
}
i=d
g: *_i32(a,uint32(b)+12)=i
c= *_i32(a,uint32(b)+36)
if c!=0{goto h
}
v=Fn11424(m,b,4)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
g=v
b:y=m.G0
m.G0=y+32
return g
d:base.Wasm_trap_unreachable()
for{}
e:p= *_i32(a,uint32(b)+216)
q=m.T0[p].(func(*base.Module,int32)int32)(m,40)
a=m.M
r=m.ExcPending
if r==0{g=q
goto b
}
a:return 0
f:i=h
goto g
i:Fn11412(m,9034478)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
h:e= *_i32(a,uint32(c))
if e!=0{goto j
}
c: *_i32(a,uint32(b)+36)=e
g=c
goto b
j:t= *_i32(a,uint32(b)+16)
u= *_i32(a,uint32(c)+36)
f=t^(u^(c+36))
j=8
if e!=int32(uint32((f^base.I32_rotr(f,int32(16)))&-16711936)>>(uint(j)%32))^base.I32_rotr(f,j){goto i
}
goto c
goto c
}
func Fn11439(m*base.Module)int32{a:=m.M
var k,l,n,b,o,p,q,r,s,d,h,i,c,e,t,u int32
var f,j,v,w,x,g,y int32
k=m.G0
l=m.G4
if k-l<65536{goto d
}
n=m.G0
m.G0=n-32
b= *(*int32)(unsafe.Add(a,_consts[74]))
o= *_i32(a,uint32(b))
if o!=0{goto e
}
s= *_i32(a,uint32(b)+8)
d=s+48
*_i32(a,uint32(b)+8)=d
h= *_i32(a,uint32(b)+12)
if uint32(d)<uint32(h){goto f
}
i=d
g: *_i32(a,uint32(b)+12)=i
c= *_i32(a,uint32(b)+40)
if c!=0{goto h
}
v=Fn11424(m,b,5)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
g=v
b:y=m.G0
m.G0=y+32
return g
d:base.Wasm_trap_unreachable()
for{}
e:p= *_i32(a,uint32(b)+216)
q=m.T0[p].(func(*base.Module,int32)int32)(m,48)
a=m.M
r=m.ExcPending
if r==0{g=q
goto b
}
a:return 0
f:i=h
goto g
i:Fn11412(m,9034478)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
h:e= *_i32(a,uint32(c))
if e!=0{goto j
}
c: *_i32(a,uint32(b)+40)=e
g=c
goto b
j:t= *_i32(a,uint32(b)+16)
u= *_i32(a,uint32(c)+44)
f=t^(u^(c+44))
j=8
if e!=int32(uint32((f^base.I32_rotr(f,int32(16)))&-16711936)>>(uint(j)%32))^base.I32_rotr(f,j){goto i
}
goto c
goto c
}
func Fn11440(m*base.Module)int32{a:=m.M
var k,l,n,b,o,p,q,r,s,d,h,i,c,e,t,u int32
var f,j,v,w,x,g,y int32
k=m.G0
l=m.G4
if k-l<65536{goto d
}
n=m.G0
m.G0=n-32
b= *(*int32)(unsafe.Add(a,_consts[74]))
o= *_i32(a,uint32(b))
if o!=0{goto e
}
s= *_i32(a,uint32(b)+8)
d=s+56
*_i32(a,uint32(b)+8)=d
h= *_i32(a,uint32(b)+12)
if uint32(d)<uint32(h){goto f
}
i=d
g: *_i32(a,uint32(b)+12)=i
c= *_i32(a,uint32(b)+44)
if c!=0{goto h
}
v=Fn11424(m,b,6)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
g=v
b:y=m.G0
m.G0=y+32
return g
d:base.Wasm_trap_unreachable()
for{}
e:p= *_i32(a,uint32(b)+216)
q=m.T0[p].(func(*base.Module,int32)int32)(m,56)
a=m.M
r=m.ExcPending
if r==0{g=q
goto b
}
a:return 0
f:i=h
goto g
i:Fn11412(m,9034478)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
h:e= *_i32(a,uint32(c))
if e!=0{goto j
}
c: *_i32(a,uint32(b)+44)=e
g=c
goto b
j:t= *_i32(a,uint32(b)+16)
u= *_i32(a,uint32(c)+52)
f=t^(u^(c+52))
j=8
if e!=int32(uint32((f^base.I32_rotr(f,int32(16)))&-16711936)>>(uint(j)%32))^base.I32_rotr(f,j){goto i
}
goto c
goto c
}
func Fn11441(m*base.Module)int32{a:=m.M
var k,l,n,b,o,p,q,r,s,d,h,i,c,e,t,u int32
var f,j,v,w,x,g,y int32
k=m.G0
l=m.G4
if k-l<65536{goto d
}
n=m.G0
m.G0=n-32
b= *(*int32)(unsafe.Add(a,_consts[74]))
o= *_i32(a,uint32(b))
if o!=0{goto e
}
s= *_i32(a,uint32(b)+8)
d=s- -64
*_i32(a,uint32(b)+8)=d
h= *_i32(a,uint32(b)+12)
if uint32(d)<uint32(h){goto f
}
i=d
g: *_i32(a,uint32(b)+12)=i
c= *_i32(a,uint32(b)+48)
if c!=0{goto h
}
v=Fn11424(m,b,7)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
g=v
b:y=m.G0
m.G0=y+32
return g
d:base.Wasm_trap_unreachable()
for{}
e:p= *_i32(a,uint32(b)+216)
q=m.T0[p].(func(*base.Module,int32)int32)(m,64)
a=m.M
r=m.ExcPending
if r==0{g=q
goto b
}
a:return 0
f:i=h
goto g
i:Fn11412(m,9034478)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
h:e= *_i32(a,uint32(c))
if e!=0{goto j
}
c: *_i32(a,uint32(b)+48)=e
g=c
goto b
j:t= *_i32(a,uint32(b)+16)
u= *_i32(a,uint32(c)+60)
f=t^(u^(c+60))
j=8
if e!=int32(uint32((f^base.I32_rotr(f,int32(16)))&-16711936)>>(uint(j)%32))^base.I32_rotr(f,j){goto i
}
goto c
goto c
}
func Fn11528(m*base.Module,l0 int32,l1 int32)float64{b:=m.M
var g,c,d,h,e,i,j,k int32
var l,n int64
var o,f,a float64
g=m.G0
c=g-16
m.G0=c
d=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+8)))
if d!=4{goto c
}
n= *(*int64)(unsafe.Add(b,uint32(l0)))
a=base.F64_convert_i64_s(n)
a:m.G0=c+16
return a
c:if d==6{goto d
}
if uint32(d)<=2{goto e
}
if d==3{goto f
}
f=math.Float64frombits(uint64(0x7ff8000000000000))
g:a=f
goto a
d:h= *(*int32)(unsafe.Add(b,uint32(l0)))
e=Fn13703(m,h,c+8,c)
b=m.M
i=m.ExcPending
if i!=0{goto b
}
if e!=5{goto h
}
o= *(*float64)(unsafe.Add(b,uint32(c)))
a=o
goto a
b:return float64(0)
h:if e!=0{l= *(*int64)(unsafe.Add(b,uint32(c)+8))
a=base.F64_convert_i64_s(l)
goto a
}
a=math.Float64frombits(uint64(0x7ff8000000000000))
goto a
e:if d==1{goto i
}
j:a=float64(0)
goto a
i:j=Fn11522(m,8524692,l1)
b=m.M
k=m.ExcPending
if k!=0{goto b
}
if j==0{a=math.Float64frombits(uint64(0x7ff8000000000000))
goto a
}
goto j
f:f=float64(1)
goto g
}
func Fn11632(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var g,h,i,c,j,k,b,l,d,e,n,o,p,q,r,s int32
var f,t int32
_,_=j,p
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
c=i-16
m.G0=c
j=28089396
k= *(*int32)(unsafe.Add(a,_consts[75]))
*(*int32)(unsafe.Add(a,_consts[75]))=l0
*_i32(a,uint32(c)+8)=1
b=Fn11462(m,(l3+28)&-8)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(b)+16)=l3
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
d=b+20
if l3!=0{goto d
}
e:e=0
*_u8(a,uint32(l3+d))=uint8(e)
n= *_i32(a,uint32(l1)+20)
o= *_i32(a,uint32(n)+24)
p=m.T0[o].(func(*base.Module,int32,int32,int32,int32)int32)(m,l1,b,c,e)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r=int32(*_u8(a,uint32(b)+4))
if r&64!=0{goto b
}
s= *_i32(a,uint32(b))
f=s-1
*_i32(a,uint32(b))=f
if f!=0{goto b
}
Fn11415(m,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b: *(*int32)(unsafe.Add(a,_consts[75]))=k
m.G0=c+16
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:base.MemoryCopy(m,d,l2,l3)
goto e
}
func Fn11652(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,d,h,f,i,j,g,b,n,c,k,o,e,p int32
l=l0
d= *(*int32)(unsafe.Add(a,_consts[76]))
h= *_i32(a,uint32(d)+4)
f= *_i32(a,uint32(d))
if 16<=uint32(h-f){goto b
}
i=32
j=h-d
if uint32(j)<=uint32(i){goto c
}
g=j
d:b=Fn11462(m,g)
a=m.M
n=m.ExcPending
if n!=0{goto e
}
*_i32(a,uint32(b)+8)=d
*(*int32)(unsafe.Add(a,_consts[76]))=b
*_i32(a,uint32(b)+4)=b+g
*_i32(a,uint32(b))=b+32
c=b+16
f: *_i32(a,uint32(c)+8)=l1
k=0
*_u16(a,uint32(c)+2)=uint16(k)
*_u16(a,uint32(c))=uint16(l)
if l1==k{e=28088592
goto a
}
o=int32(*_u16(a,uint32(l1)))
switch o+ -64{case 0:goto g
case 1:goto h
default:}
e=l1+4
a:p= *_i32(a,uint32(e))
*_i32(a,uint32(c)+4)=p
return c
b: *_i32(a,uint32(d))=f+16
c=f
goto f
c:g=i
goto d
e:return 0
h:e=l1+20
goto a
g:e=l1+20
goto a
}
func Fn11766(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,b,y,z,A,B,C,n,g,o,h,i,D,p,E,c int32
var q,r,d,j,F,s,e,G,H,I,J,K,t,L,N,k int32
var f,O,P,Q int32
var l,u,R,v,w int64
x=m.G0
b=x-32
m.G0=b
*_i64(a,uint32(b)+24)=1024
y= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+24
*_i32(a,uint32(b))=b+20
z=Fn11538(m,y,8784381,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z== -1{goto c
}
l= *_i64(a,uint32(b)+24)
if base.I64_popcnt(l)!=1{goto d
}
u=base.I64_ctz(l)-8
if 6<uint64(u){goto d
}
switch base.I32_wrap_i64(u)-1{case 0,1,5:v=l
goto h
case 2,3,4:goto d
default:}
Fn13870(m,8192,9081688,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *(*int32)(unsafe.Add(a,_consts[40]))
if C!=0{goto c
}
R= *_i64(a,uint32(b)+24)
v=R
h:n= *(*int32)(unsafe.Add(a,_consts[77]))
if n!=0{c=n
goto e
}
g=0
o= *(*int32)(unsafe.Add(a,_consts[78]))
if o==g{c=g
goto e
}
h=o
i:i= *_i32(a,uint32(h)+12)
if i!=0{goto j
}
k:p= *_i32(a,uint32(h)+32)
if p!=0{h=p
goto i
}
c=g
e:q=0
w= *(*int64)(unsafe.Add(a,_consts[79]))
if w== -1{goto l
}
f=base.I32_wrap_i64(w)
f:O= *_i32(a,uint32(b)+20)
Fn13865(m,base.I32_wrap_i64(v),c,f,O)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(l1)+8)=3
c:m.G0=b+32
return
a:return
d:Fn11511(m,2,9315983,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto c
m:E= *_i32(a,uint32(i)+104)
c=E
goto e
j:D=int32(*_u8(a,uint32(i)))
if D!=1{goto m
}
goto k
l:r= *(*int32)(unsafe.Add(a,_consts[78]))
if r==0{k=q
goto g
}
d=r
n:j= *_i32(a,uint32(d)+12)
if j!=0{goto o
}
p:s= *_i32(a,uint32(d)+32)
if s!=0{d=s
goto n
}
k=q
g:f=k
goto f
q:e= *_i32(a,uint32(d))
if e==0{goto r
}
I= *(*int32)(unsafe.Add(a,_consts[40]))
if I==0{goto b
}
J=int32(*_u8(a,uint32(e)+24))
if J!=149{goto b
}
K= *_i32(a,uint32(e)+20)
if K!=0{goto b
}
t= *(*int32)(unsafe.Add(a,_consts[80]))
if t==0{goto b
}
L= *_i32(a,uint32(t)+20)
f=L
goto f
o:F=int32(*_u8(a,uint32(j)))
if F!=1{goto q
}
goto p
r:G= *_i32(a,uint32(j)+68)
H= *_i32(a,uint32(G)+20)
f=H
goto f
b:N= *_i32(a,uint32(e)+20)
k=N
goto g
}
func Fn11778(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,c,h,i,j,k,b,l,n,o,d,p,e,q,f,r int32
var s,t int32
g=m.G0
c=g-16
m.G0=c
h= *_i32(a,uint32(l0)+28)
if h!=0{goto c
}
j= *(*int32)(unsafe.Add(a,_consts[78]))
k=int32(*_u8(a,uint32(j)+27))
if k&2!=0{goto d
}
f=Fn12041(m)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if f==0{goto e
}
s=Fn13279(m,f)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=s
a:m.G0=c+16
return
c:Fn11501(m)
a=m.M
i=m.ExcPending
if i==0{goto a
}
b:return
d:b=Fn12010(m)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
n= *_i32(a,uint32(b)+16)
*_i32(a,uint32(c)+4)=b+20
*_i32(a,uint32(c))=n
Fn13876(m,0,8409371,c)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
d= *_i32(a,uint32(b)+4)
if d&64!=0{goto a
}
p= *_i32(a,uint32(b))
e=p-1
*_i32(a,uint32(b))=e
if e!=0{goto a
}
if d&128!=0{goto f
}
Fn11415(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
goto a
f:Fn38023(m,b)
a=m.M
goto a
e: *_i32(a,uint32(l1)+8)=7
*_i32(a,uint32(l1))=23707240
goto a
}
func Fn11802(m*base.Module,l0 int32)int32{a:=m.M
var b,h,c,d,e,f,i,g,j,k,l int32
var n,o,p,q,r,s,t int64
b=Fn11446(m)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
n= *_i64(a,uint32(l0)+48)
*_i64(a,uint32(b))=n
o= *_i64(a,uint32(l0)+96)
*_i64(a,uint32(b)+48)=o
p= *_i64(a,uint32(l0)+88)
*_i64(a,uint32(b)+40)=p
q= *_i64(a,uint32(l0)+80)
*_i64(a,uint32(b)+32)=q
r= *_i64(a,uint32(l0)+72)
*_i64(a,uint32(b)+24)=r
s= *_i64(a,uint32(l0)+64)
*_i64(a,uint32(b)+16)=s
t= *_i64(a,uint32(l0)+56)
*_i64(a,uint32(b)+8)=t
c=1
*_u8(a,uint32(b))=uint8(c)
d= *_i32(a,uint32(l0)+52)
e=d&30720
*_i32(a,uint32(b)+4)=e|786433
f=0
i=int32(*_u8(a,uint32(l0)+48))
if base.B2i32(d&67108864==f)&base.B2i32(i==c)==f{*_i32(a,uint32(b)+4)=e|67895297
}else{}
g=0
*_i32(a,uint32(b)+60)=g
*_i32(a,uint32(b)+40)=g
*_i32(a,uint32(b)+56)=8739
j= *(*int32)(unsafe.Add(a,_consts[81]))
*_i32(a,uint32(b)+12)=j
k= *(*int32)(unsafe.Add(a,_consts[82]))
l= *_i32(a,uint32(k)+100)
*_i32(a,uint32(b)+8)=l
return b
}
func Fn11845(m*base.Module,l0 int32)int32{e:=m.M
var b,c,d,a int32
b=1
c=int32(*(*uint8)(unsafe.Add(e,uint32(l0)+24)))
switch c-16{case 0,1,2,3,4,5,32,98,99,106,107,122,132,138:a=b
goto a
case 6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,90,91,92,93,94,95,96,97,100,101,102,103,104,105,108,109,110,111,112,113,114,115,116,117,118,119,120,121,123,124,125,126,127,128,129,130,131,133,134,135,136,137:goto b
default:}
d=c-180
if 16<uint32(d){goto b
}
if int32(1)<<(uint(d)%32)&82433!=0{a=b
goto a
}
b:a=0
a:return a
}
func Fn11977(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,h,y,z,l,d,b,A,n,B,i,j,o,p,q,e int32
var r,f,s,t,C,D,u,v,E,F,k,G,H,c,I,J int32
var K,L,g,N,w int32
x=m.G0
h=x-16
m.G0=h
y= *_i32(a,uint32(l0)+28)
if y!=0{goto d
}
l= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(l)+16)
b= *(*int32)(unsafe.Add(a,_consts[83]))
if d!=b{goto e
}
u=l
v=b
f:E= *(*int32)(unsafe.Add(a,_consts[82]))
F= *_i32(a,uint32(E))
k=Fn11639(m,v,u,F,0,h)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
H=int32(*_u8(a,uint32(k)+8))
if H==6{goto g
}
K=Fn13655(m,k)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
g=K
c: *_i32(a,uint32(l1))=g
N= *_i32(a,uint32(g)+4)
if N&64!=0{goto h
}
w=262
i: *_i32(a,uint32(l1)+8)=w
j:m.G0=h+16
return
d:Fn11501(m)
a=m.M
z=m.ExcPending
if z==0{goto j
}
b:return
e:A=int32(*_u8(a,uint32(b)+16))
if A&1!=0{goto k
}
q=d
l:e= *_i32(a,uint32(q)+8)
r=base.B2i32(e==b)
if e==b{f=r
goto a
}
if e!=0{q=e
goto l
}
f=r
a:s=f
m:if s&1!=0{goto n
}
t=28091152
o:C= *_i32(a,uint32(t))
D= *_i32(a,uint32(l0)+16)
u=D
v=C
goto f
k:n= *_i32(a,uint32(d)+312)
if n==0{goto p
}
B= *_i32(a,uint32(d)+328)
i=B
j=n-1
q:o= *_i32(a,uint32(i))
p=base.B2i32(o==b)
if o==b{f=p
goto a
}
if j!=0{i=i+4
j=j-1
goto q
}
f=p
goto a
p:s=0
goto m
n:t=28091028
goto o
g:c= *_i32(a,uint32(k))
I=int32(*_u8(a,uint32(c)+4))
if I&64!=0{g=c
goto c
}
J= *_i32(a,uint32(c))
*_i32(a,uint32(c))=J+1
g=c
goto c
h:w=6
goto i
}
func Fn11979(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,h,y,z,l,d,b,A,n,B,i,j,o,p,q,e int32
var r,f,s,t,C,D,u,v,E,F,k,G,H,c,I,J int32
var K,L,g,N,w int32
x=m.G0
h=x-16
m.G0=h
y= *_i32(a,uint32(l0)+28)
if y!=0{goto d
}
l= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(l)+16)
b= *(*int32)(unsafe.Add(a,_consts[83]))
if d!=b{goto e
}
u=l
v=b
f:E= *(*int32)(unsafe.Add(a,_consts[82]))
F= *_i32(a,uint32(E)+112)
k=Fn11639(m,v,u,F,0,h)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
H=int32(*_u8(a,uint32(k)+8))
if H==6{goto g
}
K=Fn13655(m,k)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
g=K
c: *_i32(a,uint32(l1))=g
N= *_i32(a,uint32(g)+4)
if N&64!=0{goto h
}
w=262
i: *_i32(a,uint32(l1)+8)=w
j:m.G0=h+16
return
d:Fn11501(m)
a=m.M
z=m.ExcPending
if z==0{goto j
}
b:return
e:A=int32(*_u8(a,uint32(b)+16))
if A&1!=0{goto k
}
q=d
l:e= *_i32(a,uint32(q)+8)
r=base.B2i32(e==b)
if e==b{f=r
goto a
}
if e!=0{q=e
goto l
}
f=r
a:s=f
m:if s&1!=0{goto n
}
t=28091152
o:C= *_i32(a,uint32(t))
D= *_i32(a,uint32(l0)+16)
u=D
v=C
goto f
k:n= *_i32(a,uint32(d)+312)
if n==0{goto p
}
B= *_i32(a,uint32(d)+328)
i=B
j=n-1
q:o= *_i32(a,uint32(i))
p=base.B2i32(o==b)
if o==b{f=p
goto a
}
if j!=0{i=i+4
j=j-1
goto q
}
f=p
goto a
p:s=0
goto m
n:t=28091028
goto o
g:c= *_i32(a,uint32(k))
I=int32(*_u8(a,uint32(c)+4))
if I&64!=0{g=c
goto c
}
J= *_i32(a,uint32(c))
*_i32(a,uint32(c))=J+1
g=c
goto c
h:w=6
goto i
}
func Fn12070(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,b,j,k,l,n,d,o,p,q,c,e,f,r,g,s int32
var h,t int32
i=m.G0
b=i-32
m.G0=b
j= *_i32(a,uint32(l0)+20)
k= *_i32(a,uint32(l0)+24)
l=Fn12068(m,j,k,b+28)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
if l== -1{goto a
}
d= *_i32(a,uint32(l0)+24)
o=int32(*_u8(a,uint32(d)))
p= *_i32(a,uint32(l0)+12)
q= *_i32(a,uint32(d)+4)
*_i32(a,uint32(b)+4)=q
*_i32(a,uint32(b)+8)=l1
c= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+12)=c
if p&64!=0{goto c
}
e=8494914
d: *_i32(a,uint32(b))=e
if o==1{goto e
}
f=16384
f:Fn13870(m,f,9198544,b)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
g= *_i32(a,uint32(c)+4)
if g&64!=0{goto a
}
s= *_i32(a,uint32(c))
h=s-1
*_i32(a,uint32(c))=h
if h!=0{goto a
}
if g&128!=0{goto g
}
Fn11415(m,c)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
a:m.G0=b+32
return
b:return
c:e=8907121
goto d
e:f=8192
goto f
g:Fn38023(m,c)
a=m.M
goto a
}
func Fn12097(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,b,d,j,e,f,k,g,h,c,l,n,o,p int32
i= *_i32(a,uint32(l0))
if i&1==0{goto c
}
b=i& -2
d= *_i32(a,uint32(b))
if d==1{goto d
}
e=b+8
if d==0{h=e
goto a
}
f=e
e:k= *_i32(a,uint32(f))
if k==l1{h=f
goto a
}
g=f+4
if uint32(g)<uint32(e+d<<2){f=g
goto e
}
h=g
a:c=d-1
*_i32(a,uint32(b))=c
l= *_i32(a,uint32(e+c<<2))
*_i32(a,uint32(h))=l
if uint32(c)<4{goto b
}
n= *_i32(a,uint32(b)+4)
if n!=c<<2{goto b
}
*_i32(a,uint32(b)+4)=c<<1
o=Fn11463(m,b,c<<3+8)
a=m.M
p=m.ExcPending
if p!=0{goto f
}
*_i32(a,uint32(l0))=o|1
b:return
c: *_i32(a,uint32(l0))=0
return
d:Fn11415(m,b)
a=m.M
j=m.ExcPending
if j==0{*_i32(a,uint32(l0))=0
return
}
f:return
}
func Fn12383(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,b,l,n,f,o,p,c,q,r,s,d,t,g,u,h int32
var v,w,x,e,y,i,z,j,A,B,C int32
*_i32(a,uint32(l0))=l1
k= *_i32(a,uint32(l1)+4)
b=l0+k
l=int32(*_u8(a,uint32(b)+8))
if l==12{goto d
}
f=b
e:o= *_i32(a,uint32(l1)+8)
p= *_i32(a,uint32(l1)+32)
c=l0+p
q=int32(*_u8(a,uint32(c)+8))
if q==0{goto f
}
g:Fn12382(m,f,l0+o,c,l1,l0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(l1)+4)
d=l0+s
t=int32(*_u8(a,uint32(d)+9))
if t==0{goto b
}
g= *_i32(a,uint32(d))
u= *_i32(a,uint32(g))
h=u-1
*_i32(a,uint32(g))=h
if h!=0{goto b
}
v= *_i32(a,uint32(d))
Fn13802(m,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
b:x= *_i32(a,uint32(l1)+8)
e=l0+x
y=int32(*_u8(a,uint32(e)+9))
if y==0{goto c
}
i= *_i32(a,uint32(e))
z= *_i32(a,uint32(i))
j=z-1
*_i32(a,uint32(i))=j
if j!=0{goto c
}
A= *_i32(a,uint32(e))
Fn13802(m,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
c:C= *_i32(a,uint32(l0))
return C+56
d:n= *_i32(a,uint32(b))
f=n
goto e
f: *_i32(a,uint32(c)+8)=1
goto g
a:return 0
}
func Fn12406(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,b,k,e,h,l,n,o,c,p,d,q,f,r,s,g int32
var i,t,u int32
j= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l0))=l1
b=l0+j
k=int32(*_u8(a,uint32(b)+8))
switch k{case 0:goto d
default:c=b
case 10:goto e
}
a:Fn13702(m,c)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
d=c
f:q=int32(*_u8(a,uint32(l1)+27))
if q==0{goto c
}
f= *_i32(a,uint32(d))
r= *_i32(a,uint32(d)+4)
s= *_i32(a,uint32(l1)+12)
g=l0+s
i= *_i32(a,uint32(d)+8)
*_i32(a,uint32(g)+8)=i
*_i32(a,uint32(g)+4)=r
*_i32(a,uint32(g))=f
if i&65280==0{goto c
}
t= *_i32(a,uint32(f))
*_i32(a,uint32(f))=t+1
c:u= *_i32(a,uint32(l0))
return u+28
d:Fn12084(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
*_i32(a,uint32(b)+8)=1
c=b
goto a
e:e= *_i32(a,uint32(b))
h=e+8
l= *_i32(a,uint32(e)+24)
if l==0{c=h
goto a
}
Fn13169(m,e,0,l1,l0)
a=m.M
n=m.ExcPending
if n==0{d=h
goto f
}
b:return 0
}
func Fn12412(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,b,k,e,h,l,n,o,c,p,d,q,f,r,s,g int32
var i,t,u int32
j= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l0))=l1
b=l0+j
k=int32(*_u8(a,uint32(b)+8))
switch k{case 0:goto d
default:c=b
case 10:goto e
}
a:Fn13704(m,c)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
d=c
f:q=int32(*_u8(a,uint32(l1)+27))
if q==0{goto c
}
f= *_i32(a,uint32(d))
r= *_i32(a,uint32(d)+4)
s= *_i32(a,uint32(l1)+12)
g=l0+s
i= *_i32(a,uint32(d)+8)
*_i32(a,uint32(g)+8)=i
*_i32(a,uint32(g)+4)=r
*_i32(a,uint32(g))=f
if i&65280==0{goto c
}
t= *_i32(a,uint32(f))
*_i32(a,uint32(f))=t+1
c:u= *_i32(a,uint32(l0))
return u+28
d:Fn12084(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
*_i32(a,uint32(b)+8)=1
c=b
goto a
e:e= *_i32(a,uint32(b))
h=e+8
l= *_i32(a,uint32(e)+24)
if l==0{c=h
goto a
}
Fn13169(m,e,0,l1,l0)
a=m.M
n=m.ExcPending
if n==0{d=h
goto f
}
b:return 0
}
func Fn12556(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,n,o,e,f,g,p,q,c,h,r,d,s,b,i,j int32
var t,u,v,w,x,k,y,z,A int32
l=m.G0
n=m.G4
if l-n<65536{goto c
}
o=m.G0
m.G0=o-32
*_i32(a,uint32(l0))=l1
e= *_i32(a,uint32(l1)+8)
f=l0+e
g=int32(*_u8(a,uint32(f)+8))
if g==0{goto d
}
c=f
h=g
e:if h&255==6{goto f
}
d=Fn13649(m,c)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
if d==0{goto a
}
b=d
i=d
g:j= *_i32(a,uint32(l0)+16)
t= *_i32(a,uint32(j)+20)
u= *_i32(a,uint32(t)+44)
m.T0[u].(func(*base.Module,int32,int32,int32))(m,j,i,0)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
if b==0{goto a
}
w=int32(*_u8(a,uint32(b)+4))
if w&64!=0{goto a
}
x= *_i32(a,uint32(b))
k=x-1
*_i32(a,uint32(b))=k
if k!=0{goto a
}
Fn11415(m,b)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
a:z= *_i32(a,uint32(l0))
A=m.G0
m.G0=A+32
return z+28
c:base.Wasm_trap_unreachable()
for{}
d:Fn12090(m,e,l0)
a=m.M
p=m.ExcPending
if p==0{q=int32(*(*uint8)(unsafe.Add(a,_consts[84])))
c=28089048
h=q
goto e
}
b:return 0
f:r= *_i32(a,uint32(c))
b=0
i=r
goto g
}
func Fn12597(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,c,l,n,g,o,p,q,h,r,d,s,i,t,b,u int32
var e,f,v,j,w,x,y int32
*_i32(a,uint32(l0))=l1
k= *_i32(a,uint32(l1)+4)
c=l0+k
l=int32(*_u8(a,uint32(c)+8))
if l==12{goto d
}
g=c
e:o= *_i32(a,uint32(l1)+8)
Fn12598(m,g,o,1,l1,l0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l1)+4)
h=l0+q
r=int32(*_u8(a,uint32(h)+9))
if r==0{goto b
}
d= *_i32(a,uint32(h))
s= *_i32(a,uint32(d))
i=s-1
*_i32(a,uint32(d))=i
if i!=0{goto b
}
t= *_i32(a,uint32(l1)+12)
b=l0+t
u=int32(*_u8(a,uint32(b)+8))
if u!=12{goto c
}
e= *_i32(a,uint32(b))
f= *_i32(a,uint32(e))
v= *_i32(a,uint32(e)+4)
j= *_i32(a,uint32(e)+8)
*_i32(a,uint32(b)+8)=j
*_i32(a,uint32(b)+4)=v
*_i32(a,uint32(b))=f
if j&65280==0{goto c
}
w= *_i32(a,uint32(f))
*_i32(a,uint32(f))=w+1
c:Fn13802(m,d)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b:y= *_i32(a,uint32(l0))
return y+28
d:n= *_i32(a,uint32(c))
g=n
goto e
a:return 0
}
func Fn12600(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,c,n,o,g,h,p,q,i,r,d,s,j,t,b,u int32
var e,f,v,k,w,x,y int32
*_i32(a,uint32(l0))=l1
l= *_i32(a,uint32(l1)+4)
c=l0+l
n=int32(*_u8(a,uint32(c)+8))
if n==12{goto d
}
g=c
e:h=0
Fn12598(m,g,h,h,l1,l0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l1)+4)
i=l0+q
r=int32(*_u8(a,uint32(i)+9))
if r==0{goto b
}
d= *_i32(a,uint32(i))
s= *_i32(a,uint32(d))
j=s-1
*_i32(a,uint32(d))=j
if j!=0{goto b
}
t= *_i32(a,uint32(l1)+12)
b=l0+t
u=int32(*_u8(a,uint32(b)+8))
if u!=12{goto c
}
e= *_i32(a,uint32(b))
f= *_i32(a,uint32(e))
v= *_i32(a,uint32(e)+4)
k= *_i32(a,uint32(e)+8)
*_i32(a,uint32(b)+8)=k
*_i32(a,uint32(b)+4)=v
*_i32(a,uint32(b))=f
if k&65280==0{goto c
}
w= *_i32(a,uint32(f))
*_i32(a,uint32(f))=w+1
c:Fn13802(m,d)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b:y= *_i32(a,uint32(l0))
return y+28
d:o= *_i32(a,uint32(c))
g=o
goto e
a:return 0
}
func Fn12618(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,c,l,n,g,o,p,q,h,r,d,s,i,t,b,u int32
var e,f,v,j,w,x,y int32
*_i32(a,uint32(l0))=l1
k= *_i32(a,uint32(l1)+4)
c=l0+k
l=int32(*_u8(a,uint32(c)+8))
if l==12{goto d
}
g=c
e:o= *_i32(a,uint32(l1)+8)
Fn12619(m,g,o,1,l1,l0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l1)+4)
h=l0+q
r=int32(*_u8(a,uint32(h)+9))
if r==0{goto b
}
d= *_i32(a,uint32(h))
s= *_i32(a,uint32(d))
i=s-1
*_i32(a,uint32(d))=i
if i!=0{goto b
}
t= *_i32(a,uint32(l1)+12)
b=l0+t
u=int32(*_u8(a,uint32(b)+8))
if u!=12{goto c
}
e= *_i32(a,uint32(b))
f= *_i32(a,uint32(e))
v= *_i32(a,uint32(e)+4)
j= *_i32(a,uint32(e)+8)
*_i32(a,uint32(b)+8)=j
*_i32(a,uint32(b)+4)=v
*_i32(a,uint32(b))=f
if j&65280==0{goto c
}
w= *_i32(a,uint32(f))
*_i32(a,uint32(f))=w+1
c:Fn13802(m,d)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b:y= *_i32(a,uint32(l0))
return y+28
d:n= *_i32(a,uint32(c))
g=n
goto e
a:return 0
}
func Fn12621(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,c,n,o,g,h,p,q,i,r,d,s,j,t,b,u int32
var e,f,v,k,w,x,y int32
*_i32(a,uint32(l0))=l1
l= *_i32(a,uint32(l1)+4)
c=l0+l
n=int32(*_u8(a,uint32(c)+8))
if n==12{goto d
}
g=c
e:h=0
Fn12619(m,g,h,h,l1,l0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l1)+4)
i=l0+q
r=int32(*_u8(a,uint32(i)+9))
if r==0{goto b
}
d= *_i32(a,uint32(i))
s= *_i32(a,uint32(d))
j=s-1
*_i32(a,uint32(d))=j
if j!=0{goto b
}
t= *_i32(a,uint32(l1)+12)
b=l0+t
u=int32(*_u8(a,uint32(b)+8))
if u!=12{goto c
}
e= *_i32(a,uint32(b))
f= *_i32(a,uint32(e))
v= *_i32(a,uint32(e)+4)
k= *_i32(a,uint32(e)+8)
*_i32(a,uint32(b)+8)=k
*_i32(a,uint32(b)+4)=v
*_i32(a,uint32(b))=f
if k&65280==0{goto c
}
w= *_i32(a,uint32(f))
*_i32(a,uint32(f))=w+1
c:Fn13802(m,d)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b:y= *_i32(a,uint32(l0))
return y+28
d:o= *_i32(a,uint32(c))
g=o
goto e
a:return 0
}
func Fn12699(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,c,l,n,g,o,p,q,h,r,d,s,i,t,b,u int32
var e,f,v,j,w,x,y int32
*_i32(a,uint32(l0))=l1
k= *_i32(a,uint32(l1)+4)
c=l0+k
l=int32(*_u8(a,uint32(c)+8))
if l==12{goto d
}
g=c
e:o= *_i32(a,uint32(l1)+8)
Fn12700(m,g,o,1,l1,l0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l1)+4)
h=l0+q
r=int32(*_u8(a,uint32(h)+9))
if r==0{goto b
}
d= *_i32(a,uint32(h))
s= *_i32(a,uint32(d))
i=s-1
*_i32(a,uint32(d))=i
if i!=0{goto b
}
t= *_i32(a,uint32(l1)+12)
b=l0+t
u=int32(*_u8(a,uint32(b)+8))
if u!=12{goto c
}
e= *_i32(a,uint32(b))
f= *_i32(a,uint32(e))
v= *_i32(a,uint32(e)+4)
j= *_i32(a,uint32(e)+8)
*_i32(a,uint32(b)+8)=j
*_i32(a,uint32(b)+4)=v
*_i32(a,uint32(b))=f
if j&65280==0{goto c
}
w= *_i32(a,uint32(f))
*_i32(a,uint32(f))=w+1
c:Fn13802(m,d)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b:y= *_i32(a,uint32(l0))
return y+28
d:n= *_i32(a,uint32(c))
g=n
goto e
a:return 0
}
func Fn12752(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,h,b,e,f,i,j,c,k,l,g,n,o,p int32
var q int64
*_i32(a,uint32(l0))=l1
d= *_i32(a,uint32(l0)+8)
h= *_i32(a,uint32(l1)+4)
b=l0+h
e=int32(*_u8(a,uint32(b)+8))
if e!=0{goto c
}
*_i32(a,uint32(b)+8)=1
if d==0{goto b
}
d:c=Fn11437(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i64(a,uint32(c))=111669149698
*_i32(a,uint32(c)+24)=0
l= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=778
q= *_i64(a,uint32(b))
*_i32(a,uint32(b))=c
*_i32(a,uint32(c)+16)=l
*_i64(a,uint32(c)+8)=q
g=c
e: *_i32(a,uint32(d)+8)=778
*_i32(a,uint32(d))=g
b:Fn12748(m,l0,d)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o=Fn12476(m,l0,l1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
return o
c:if d==0{goto b
}
if e!=10{goto d
}
f= *_i32(a,uint32(b))
i= *_i32(a,uint32(f))
*_i32(a,uint32(f))=i+1
j= *_i32(a,uint32(b))
g=j
goto e
a:return 0
}
func Fn12923(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,f,g,h,i,j,k,l,n,o,c,p,q,r,d int32
var s,t,e int64
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l0)+8)
f=int32(*_u8(a,uint32(b)+204))
if f&2!=0{goto b
}
Fn13803(m,b+56)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn13803(m,b+72)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l0)+12)
l=int32(*_u8(a,uint32(k)+5))
if l&16!=0{goto c
}
d:o= *_i32(a,uint32(l1)+4)
c=l0+o
s= *_i64(a,uint32(c))
p= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+80)=4
t= *_i64(a,uint32(b)+112)
e=t+1
*_i64(a,uint32(b)+72)=e
*_i32(a,uint32(b)+64)=p
*_i64(a,uint32(b)+56)=s
*_i64(a,uint32(b)+112)=e
q=int32(*_u8(a,uint32(l1)+27))
if q!=0{goto e
}
*_i32(a,uint32(b)+104)=0
f: *_i32(a,uint32(l0))=l1
return 1
b:g=Fn12917(m,l0,l1)
a=m.M
h=m.ExcPending
if h==0{return g
}
a:return 0
c:Fn13870(m,8,8990232,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto d
e:r= *_i32(a,uint32(l1)+12)
d=l0+r
*_i32(a,uint32(b)+104)=d
*_i32(a,uint32(d)+8)=1
goto f
}
func Fn12999(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,d,p,c,q,r,f,s,t,e,u,v,w,x,i,j int32
var y,k,l,z,A,B,n,b,C,D,g,h,E int32
o=m.G0
d=o-16
m.G0=d
*_i32(a,uint32(l0))=l1
p= *_i32(a,uint32(l1)+4)
c=l0+p
d:q=int32(*_u8(a,uint32(c)+8))
switch q{case 0:goto e
default:case 8:goto f
case 10:goto g
}
h:i=int32(*_u8(a,uint32(c)+8))
if i==10{goto i
}
k=c
l=i
j:switch l&255-2{case 0:goto k
case 1:goto l
case 2:goto m
case 3:goto n
case 4:goto o
case 5:goto p
case 6:goto q
case 7:goto r
case 8,9,13,15:goto s
case 10:goto t
case 11:goto u
case 12:goto v
case 14:goto w
case 16:goto x
case 17:goto y
default:n=8793884
}
z:b=n
a: *_i32(a,uint32(d))=b
Fn13878(m,8753820,d)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
D= *_i32(a,uint32(l1)+12)
g=l0+D
h=0
c: *_i32(a,uint32(g)+8)=h
E= *_i32(a,uint32(l0))
m.G0=d+16
return E+28
e:Fn12084(m,l0)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
goto h
g:w= *_i32(a,uint32(c))
c=w+8
goto d
f:r= *_i32(a,uint32(l1)+12)
f=l0+r
s= *_i32(a,uint32(c))
t= *_i32(a,uint32(s)+16)
e= *_i32(a,uint32(t)+4)
*_i32(a,uint32(f))=e
u=int32(*_u8(a,uint32(e)+4))
if u&64!=0{g=f
h=6
goto c
}
v= *_i32(a,uint32(e))
*_i32(a,uint32(e))=v+1
g=f
h=262
goto c
b:return 0
x:n=8787396
goto z
l:b=8879606
goto a
k:b=8905609
goto a
s:base.Wasm_trap_unreachable()
for{}
y:b=8524527
goto a
w:b=9023364
goto a
v:b=9017202
goto a
p:b=8423666
goto a
u:b=8952703
goto a
t:b=8952984
goto a
r:b=8987399
goto a
o:b=8850815
goto a
n:b=8524692
goto a
m:b=8482294
goto a
q:z= *_i32(a,uint32(k))
A= *_i32(a,uint32(z)+16)
B= *_i32(a,uint32(A)+4)
b=B+20
goto a
i:j= *_i32(a,uint32(c))
y=int32(*_u8(a,uint32(j)+16))
k=j+8
l=y
goto j
}
func Fn13172(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var g,b,h,c,i,j,d,k,e,l,f,n,o int32
g= *_i32(a,uint32(l1)+12)
b=l2+g
switch l0-1{case 0,1:goto b
case 2:goto c
case 3:goto d
case 4:goto e
default:}
h=int32(*_u8(a,uint32(l2)+24))
if h==8{c= *_i32(a,uint32(l2)+16)
*_i32(a,uint32(b)+8)=776
*_i32(a,uint32(b))=c
i= *_i32(a,uint32(c))
*_i32(a,uint32(c))=i+1
return
}
*_i32(a,uint32(b)+8)=1
Fn13870(m,2,8574036,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return
d:base.Wasm_trap_unreachable()
for{}
e:f=0
*_i32(a,uint32(b)+8)=f
Fn13876(m,f,8573994,f)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
return
b:e=0
*_i32(a,uint32(b)+8)=e
Fn13876(m,e,8574013,e)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return
c:j=int32(*_u8(a,uint32(l2)+24))
if j!=8{*_i32(a,uint32(b)+8)=1
return
}
d= *_i32(a,uint32(l2)+16)
*_i32(a,uint32(b)+8)=776
*_i32(a,uint32(b))=d
k= *_i32(a,uint32(d))
*_i32(a,uint32(d))=k+1
return
a:return
}
func Fn13237(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,b,k,l,n,o,p,d,e,f,g,q,h,r,s,t int32
var c,u,v,i,w,x,y,z,A int32
_=z
j=m.G0
b=j-16
m.G0=b
k= *_i32(a,uint32(l0)+28)
if k!=0{goto b
}
n= *_i32(a,uint32(l0)+16)
o=Fn13254(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=o
d= *_i32(a,uint32(n)+200)
e= *_i32(a,uint32(d)+12)
if e!=0{goto c
}
c= *_i32(a,uint32(d)+8)
*_i32(a,uint32(b))=c
u=int32(*_u8(a,uint32(c)+4))
if u&64!=0{i=6
goto d
}
v= *_i32(a,uint32(c))
*_i32(a,uint32(c))=v+1
e:i=262
d: *_i32(a,uint32(b)+8)=i
w= *_i32(a,uint32(l1))
x= *(*int32)(unsafe.Add(a,_consts[82]))
y= *_i32(a,uint32(x)+8)
z=Fn13286(m,w,y,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
f:m.G0=b+16
return
b:Fn11501(m)
a=m.M
l=m.ExcPending
if l==0{goto f
}
a:return
c:f= *_i32(a,uint32(e)+4)
g=20
q= *_i32(a,uint32(f)+16)
h= *_i32(a,uint32(d)+8)
r= *_i32(a,uint32(h)+16)
s=Fn13786(m,f+g,q,9362338,2,h+g,r)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(b))=s
goto e
}
func Fn13283(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,b,d,f,g,l,n,o,h,c,p,i,q,r,j,s int32
var k int32
e= *(*int32)(unsafe.Add(a,_consts[85]))
if e==0{}else{b= *(*int32)(unsafe.Add(a,_consts[86]))
d=12
f=e*d
g=f-d
l=base.I32_div_u_s(g,d)
if l&1==0{n= *_i32(a,uint32(b))
if n!=l0{}else{o= *_i32(a,uint32(b)+4)
if o!=l1{}else{*_i32(a,uint32(b)+4)=l2
}
}
h=b+12
}else{h=b
}
if uint32(g)<12{}else{c=h
for{p= *_i32(a,uint32(c))
if p!=l0{}else{i=c+4
q= *_i32(a,uint32(i))
if q!=l1{}else{*_i32(a,uint32(i))=l2
}
}
r= *_i32(a,uint32(c+12))
if r!=l0{}else{j=c+16
s= *_i32(a,uint32(j))
if s!=l1{}else{*_i32(a,uint32(j))=l2
}
}
k=c+24
if k!=b+f{c=k
continue
}
break
break
}
}
}
return
}
func Fn13332(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,o,p,q,e,f,r,i,j,g,h,s,k,l,c int32
var n int32
b= *_i32(a,uint32(l1))
d= *_i32(a,uint32(l0)+20)
if uint32(b)<uint32(d){goto b
}
n= -1
c:return n
b:o=int32(*_u8(a,uint32(l0)+8))
if o&4!=0{goto d
}
if b==0{c=d
goto a
}
q= *_i32(a,uint32(l0)+16)
g=q+b<<5-24
h=1-b
e:s=int32(*_u8(a,uint32(g)))
if s==0{goto f
}
c=0-h
a: *_i32(a,uint32(l1))=c
n=0
goto c
g:e=p+b<<4-8
f=1-b
h:r=int32(*_u8(a,uint32(e)))
if r==0{goto i
}
c=0-f
goto a
d:if b==0{c=d
goto a
}
p= *_i32(a,uint32(l0)+16)
goto g
i:i=1
j=f+i
if j!=i{e=e-16
f=j
goto h
}
c=d
goto a
f:k=1
l=h+k
if l!=k{g=g-32
h=l
goto e
}
c=d
goto a
}
func Fn13335(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,q,k,r,f,g,s,l,n,t,h,i,u,o,d int32
var v,j,w,x,p,e int32
_=v
b= *_i32(a,uint32(l0)+20)
c= *_i32(a,uint32(l1))
q= *_i32(a,uint32(l0)+8)
k=q&4
if k==0{goto c
}
n=3
if uint32(b)<=uint32(c){e=n
goto a
}
t= *_i32(a,uint32(l0)+16)
h=c
i=t+c<<4+8
d:u=int32(*_u8(a,uint32(i)))
if u!=0{d=h
goto b
}
o=h+1
if b!=o{h=o
i=i+16
goto d
}
e=n
a:return e
b:v=base.B2i32(uint32(b)<=uint32(d))
if uint32(b)<=uint32(d){goto e
}
j=2
f:if k!=0{e=j
goto a
}
if uint32(b)<=uint32(d){e=j
goto a
}
w= *_i32(a,uint32(l0)+16)
x= *_i32(a,uint32(w+d<<5)+24)
if x!=0{goto g
}
p=2
h:e=p
goto a
c:if uint32(b)<=uint32(c){d=c
goto b
}
r= *_i32(a,uint32(l0)+16)
f=c
g=r+c<<5+8
i:s=int32(*_u8(a,uint32(g)))
if s!=0{d=f
goto b
}
l=f+1
if b!=l{f=l
g=g+32
goto i
}
return 3
e:j=3
goto f
g:p=1
goto h
}
func Fn13396(m*base.Module,l0 int32){a:=m.M
var g,b,e,c,h,i,f,j,k,l,n,o,p,d,q,r int32
var s,t,u,v int32
_,_=l,s
g=m.G0
b=g-48
m.G0=b
e= *(*int32)(unsafe.Add(a,_consts[87]))
if e!=0{goto c
}
c=8707961
d:if c!=0{goto e
}
o=Fn11471(m,9757268)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
d=o
f:q=int32(*(*uint8)(unsafe.Add(a,_consts[89])))
if q==1{goto g
}
*_i32(a,uint32(b)+16)=d
Fn13870(m,2,8635152,b+16)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
b:Fn11415(m,d)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
m.G0=b+48
return
c:c=e+20
goto d
e:h=Fn37997(m,l0)
a=m.M
i=Fn37997(m,c)
a=m.M
f=Fn11462(m,h+i+128)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *(*int32)(unsafe.Add(a,_consts[88]))
*_i32(a,uint32(b)+40)=k
*_i32(a,uint32(b)+36)=c
*_i32(a,uint32(b)+32)=l0
l=Fn37959(m,f,9724400,b+32)
a=m.M
n=m.ExcPending
if n==0{d=f
goto f
}
a:return
g: *_i32(a,uint32(b))=d
r= *(*int32)(unsafe.Add(a,_consts[73]))
s=Fn37939(m,r,8634870,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
goto b
}
func Fn13718(m*base.Module,l0 int64)int32{a:=m.M
var n,d,o,p,f,h,i,g,q,c,b,r,s,j int32
var e,k,l int64
n=m.G0
d=n-32
m.G0=d
if uint64(l0)<=9{goto a
}
p=0
*_u8(a,uint32(d)+20)=uint8(p)
e=l0
f=0
h=d+20
b:i=1
g=h-i
k=10
l=base.I64_div_u_s(e,k)
q=base.I32_wrap_i64(e-l*k)|48
*_u8(a,uint32(g))=uint8(q)
c=f+i
if 9<uint64(e){e=l
f=c
h=g
goto b
}
b=Fn11462(m,(f+29)&-8)
a=m.M
r=m.ExcPending
if r!=0{goto c
}
*_i32(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=0
*_i32(a,uint32(b))=1
if c!=0{goto d
}
e:s=0
*_u8(a,uint32(b+c+20))=uint8(s)
*_i32(a,uint32(b)+4)=534
j=b
f:m.G0=d+32
return j
a:o= *_i32(a,uint32(base.I32_wrap_i64(l0)<<2)+uint32(_consts[90]))
j=o
goto f
c:return 0
d:base.MemoryCopy(m,b+20,g,c)
goto e
}
func Fn13743(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,g,c,h,e,i,k,l,n,o,b,p,j,q,r,s int32
var t,f int32
d=(l1+4116)& -4096
g=d-21
c= *_i32(a,uint32(l0))
if c==0{goto b
}
p= *_i32(a,uint32(c)+16)
j=p+20
if l2!=0{goto c
}
s=Fn11464(m,c,d,j)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
f=s
d:if f!=0{*_i32(a,uint32(l0))=f
*_i32(a,uint32(l0)+4)=g
return 1
}
e:return 0
f: *_i32(a,uint32(l0))=b
goto e
b:h=235
if uint32(l1)<=uint32(h){goto g
}
e=g
h:i=(e+28)& -256
if l2!=0{goto i
}
n=Fn11462(m,i)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
b=n
j:if b==0{goto f
}
*_i32(a,uint32(b)+16)=0
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
*_i32(a,uint32(l0)+4)=e
*_i32(a,uint32(l0))=b
return 1
g:e=h
goto h
i:k=Fn11474(m,i)
a=m.M
l=m.ExcPending
if l==0{b=k
goto j
}
a:return 0
c:q=Fn11478(m,c,d,j)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
f=q
goto d
}
func Fn13750(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){var a,b,c,d,e,f,g,h,i,j,k,l,n,o,p,q int32
var r,s,t,u,v,w,x,y int32
a=m.T0[l4].(func(*base.Module,int32,int32)int32)(m,l0,l1)
b=m.ExcPending
if b!=0{goto a
}
if a<=0{goto d
}
i=m.T0[l4].(func(*base.Module,int32,int32)int32)(m,l2,l1)
j=m.ExcPending
if j!=0{goto a
}
if i<=0{goto e
}
m.T0[l5].(func(*base.Module,int32,int32))(m,l0,l1)
l=m.ExcPending
if l!=0{goto a
}
n=m.T0[l4].(func(*base.Module,int32,int32)int32)(m,l1,l2)
o=m.ExcPending
if o!=0{goto a
}
if n<=0{goto b
}
m.T0[l5].(func(*base.Module,int32,int32))(m,l1,l2)
p=m.ExcPending
if p!=0{goto a
}
b:q=m.T0[l4].(func(*base.Module,int32,int32)int32)(m,l2,l3)
r=m.ExcPending
if r!=0{goto a
}
if q<=0{goto c
}
m.T0[l5].(func(*base.Module,int32,int32))(m,l2,l3)
s=m.ExcPending
if s!=0{goto a
}
t=m.T0[l4].(func(*base.Module,int32,int32)int32)(m,l1,l2)
u=m.ExcPending
if u!=0{goto a
}
if t<=0{goto c
}
m.T0[l5].(func(*base.Module,int32,int32))(m,l1,l2)
v=m.ExcPending
if v!=0{goto a
}
w=m.T0[l4].(func(*base.Module,int32,int32)int32)(m,l0,l1)
x=m.ExcPending
if x!=0{goto a
}
if w<=0{goto c
}
m.T0[l5].(func(*base.Module,int32,int32))(m,l0,l1)
y=m.ExcPending
if y!=0{goto a
}
c:return
a:return
d:c=m.T0[l4].(func(*base.Module,int32,int32)int32)(m,l1,l2)
d=m.ExcPending
if d!=0{goto a
}
if c<=0{goto b
}
m.T0[l5].(func(*base.Module,int32,int32))(m,l1,l2)
e=m.ExcPending
if e!=0{goto a
}
f=m.T0[l4].(func(*base.Module,int32,int32)int32)(m,l0,l1)
g=m.ExcPending
if g!=0{goto a
}
if f<=0{goto b
}
m.T0[l5].(func(*base.Module,int32,int32))(m,l0,l1)
h=m.ExcPending
if h!=0{goto a
}
goto b
e:m.T0[l5].(func(*base.Module,int32,int32))(m,l0,l2)
k=m.ExcPending
if k!=0{goto a
}
goto b
goto b
}
func Fn13817(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var h,q,r,s,i,t,j,u,k,l,d,v,n,f,e,w int32
var g,c,o,x,y,z,A,B,C,D,E,F,G,H,I,J int32
var p,K,L int32
var b,N,O int64
_,_,_,_,_,_=q,x,A,C,I,K
h=0
q=28090328
b=base.I64_extend_i32_u(int32(uint32(l0)>>3))
r=int32(*(*uint8)(unsafe.Add(a,_consts[91])))
if r&4!=0{goto f
}
j= *(*int32)(unsafe.Add(a,_consts[92]))
u= *(*int32)(unsafe.Add(a,_consts[93]))
k= *_i32(a,uint32(j+(u|base.I32_wrap_i64(b))<<2))
if k== -1{f=h
goto b
}
l=k
g:d=l+j
O= *_i64(a,uint32(d)+16)
if O!=b{goto c
}
v= *_i32(a,uint32(d)+24)
if v!=0{goto c
}
e=d
d:if e!=0{goto h
}
g=0
i:c=g& -4
o=g&3
if o!=2{goto j
}
C=Fn13312(m,c,base.I64_extend_i32_u(l1))
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(c)+24)
if E==0{goto k
}
l:if l2==0{goto e
}
p=l1& -4
if l1&3==0{goto m
}
K=Fn13312(m,p,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
e:return
b:e=f
goto d
f:N=int64(*(*uint32)(unsafe.Add(a,_consts[94])))
if uint64(b)<uint64(N){goto n
}
o:e=0
goto d
n:s= *(*int32)(unsafe.Add(a,_consts[92]))
i=s+base.I32_wrap_i64(b)<<4
t=int32(*_u8(a,uint32(i)+8))
if t!=0{f=i
goto b
}
goto o
p:f=h
goto b
c:n= *_i32(a,uint32(d)+12)
if n!= -1{l=n
goto g
}
goto p
h:w= *_i32(a,uint32(e))
g=w
goto i
j:x=Fn13312(m,28090328,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=z& -129
if l2==0{goto e
}
if o==0{goto q
}
A=Fn13312(m,c,b)
a=m.M
B=m.ExcPending
if B==0{return
}
a:return
q: *_i32(a,uint32(c))=0
return
k:F= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=F& -129
Fn13313(m,c)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn11459(m,c)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I=Fn13312(m,28090328,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto l
m: *_i32(a,uint32(p))=0
return
}
func Fn13876(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var g,b,h,i,c,j,k,l,d,n,o,e,p,f,q,r int32
_=n
g=m.G0
b=g-32
m.G0=b
h= *(*int32)(unsafe.Add(a,_consts[40]))
if h== -1{goto a
}
i= *(*int32)(unsafe.Add(a,_consts[95]))
*_i32(a,uint32(b)+28)=l2
c=Fn13851(m,0,l1,l2)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
k= *(*int32)(unsafe.Add(a,_consts[78]))
if k==0{goto c
}
l=int32(*(*uint8)(unsafe.Add(a,_consts[96])))
if l&1!=0{goto c
}
*_i32(a,uint32(b)+16)=c
if l0!=0{goto d
}
d=i
e:n=Fn11991(m,d,0,9204975,b+16)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
e= *_i32(a,uint32(c)+4)
if e&64!=0{goto a
}
p= *_i32(a,uint32(c))
f=p-1
*_i32(a,uint32(c))=f
if f!=0{goto a
}
if e&128==0{goto f
}
Fn38023(m,c)
a=m.M
a:m.G0=b+32
return
b:return
f:Fn11415(m,c)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
goto a
c: *_i32(a,uint32(b))=c
Fn13872(m,1,9204975,b)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
d:d=l0
goto e
}
func Fn13994(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,b,g,h,i,e,c,d,j,k,l,n,o,p,q,r int32
var s,t int32
_,_=p,s
f=m.G0
b=f-32
m.G0=b
g=Fn13957(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g==0{goto c
}
i=int32(*(*uint8)(unsafe.Add(a,_consts[97])))
if i&1==0{goto c
}
e= *(*int32)(unsafe.Add(a,_consts[98]))
if e!=0{goto d
}
*_i32(a,uint32(b))=l0
o= *(*int32)(unsafe.Add(a,_consts[73]))
p=Fn37939(m,o,9742251,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b:m.G0=b+32
return
c: *_i32(a,uint32(b)+16)=l0
r= *(*int32)(unsafe.Add(a,_consts[73]))
s=Fn37939(m,r,9742251,b+16)
a=m.M
t=m.ExcPending
if t==0{goto b
}
a:return
d:c=Fn37997(m,l0)
a=m.M
d=Fn38022(m,c+2)
a=m.M
if c!=0{goto e
}
f:j=10
*_u16(a,uint32(c+d))=uint16(j)
k=Fn13964(m,e,7,d,c+1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn38023(m,d)
a=m.M
if 0<=k{goto b
}
Fn10920(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
e:base.MemoryCopy(m,d,l0,c)
goto f
}
func Fn14015(m*base.Module,l0 int32)int32{a:=m.M
var e,n,g,b,h,o,c,i,j,k,d,f,l int32
e= *(*int32)(unsafe.Add(a,_consts[99]))
if l0<e{goto a
}
if e!=0{goto b
}
g=64
c:b=g
d:if b<=l0{b=b<<1
goto d
}
h=0
o= *(*int32)(unsafe.Add(a,_consts[100]))
c=Fn38025(m,o,b*12)
a=m.M
if c==h{l=h
goto e
}
i= *(*int32)(unsafe.Add(a,_consts[99]))
j=(b-i)*12
if j!=0{goto f
}
g: *(*int32)(unsafe.Add(a,_consts[99]))=b
*(*int32)(unsafe.Add(a,_consts[100]))=c
k=c
h:d=k+l0*12
*_i64(a,uint32(d))=12884901888
*_i32(a,uint32(d)+8)=6
f=1
*_u8(a,uint32(d)+2)=uint8(f)
*_u8(a,uint32(d))=uint8(f)
l=f
e:return l
a:n= *(*int32)(unsafe.Add(a,_consts[100]))
k=n
goto h
b:g=e
goto c
f:base.MemoryFill(m,c+i*12,int32(0),j)
goto g
}
func Fn14084(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,j,b,f,k,l,c,n,o,g,h,i int32
var d int64
e=0
j=m.G0
b=j-48
m.G0=b
f=Fn14076(m,b+12,l0,e,e,l1,l2)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if f==0{goto b
}
*(*int32)(unsafe.Add(a,_consts[38]))=f
m.G0=b+48
return
c:g= *_i32(a,uint32(b)+44)
h=g&127
if h!=0{goto d
}
i=int32(uint32(g)>>8)&255
e:Fn37753(m,i)
a=m.M
base.Wasm_trap_unreachable()
for{}
a:return
b:l= *_i32(a,uint32(b)+12)
f: *_i32(a,uint32(b)+44)=0
d=0
*_i64(a,uint32(b)+32)=d
*_i64(a,uint32(b)+24)=d
*_i64(a,uint32(b)+16)=d
g:c=m.Gophper.Proc_wait(m,l,int32(0),b+44,b+16)
a=m.M
if c== -27{goto h
}
if 0<=c{goto c
}
i: *(*int32)(unsafe.Add(a,_consts[38]))=0-c
if c== -27{goto f
}
Fn37753(m,127)
a=m.M
base.Wasm_trap_unreachable()
for{}
h:n=Fn14117(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n!=0{goto g
}
goto i
d:i=h|128
goto e
}
func Fn14198(m*base.Module,l0 int32,l1 int64){b:=m.M
var k,a,c,l,d,e,f,g,h,i,n,o,p,q,r,s int32
var j int64
k=m.G0
a=k-48
m.G0=a
c=Fn31610(m,a,8)
b=m.M
l=m.ExcPending
if l!=0{goto a
}
if c!=0{goto c
}
*(*int64)(unsafe.Add(b,uint32(a)+24))=3
d=268435455
e=base.I32_wrap_i64(l1)&d
*(*int32)(unsafe.Add(b,uint32(a)+36))=e
f=base.I32_wrap_i64(int64(uint64(l1)>>28))&d
*(*int32)(unsafe.Add(b,uint32(a)+40))=f
j=int64(uint64(l1)>>56)
*(*uint32)(unsafe.Add(b,uint32(a)+44))=uint32(j)
if f!=0{goto d
}
g=base.B2i32(e!=0)
e:if j==0{goto f
}
h=3
g: *(*int32)(unsafe.Add(b,uint32(a)+20))=h
*(*int32)(unsafe.Add(b,uint32(a)+32))=a+36
i=Fn31601(m,a+20,a)
b=m.M
n=m.ExcPending
if n!=0{goto a
}
if i!=0{goto h
}
Fn14199(m,l0,a)
b=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn31597(m,a)
b=m.M
q=m.ExcPending
if q!=0{goto a
}
m.G0=a+48
return
b:Fn14151(m)
b=m.M
s=m.ExcPending
if s!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
i:Fn14149(m,9722699)
b=m.M
r=m.ExcPending
if r!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
a:return
c:if c== -2{goto i
}
goto b
d:g=2
goto e
f:h=g
goto g
h:if i!= -2{goto b
}
Fn14149(m,9722699)
b=m.M
o=m.ExcPending
if o!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
}
func Fn14202(m*base.Module,l0 int32,l1 int32,l2 int64){b:=m.M
var j,a,e,f,g,h,c,k,l,n,o,d,p,q int32
var i,r int64
j=m.G0
a=j-32
m.G0=a
*(*int64)(unsafe.Add(b,uint32(a)+8))=3
e=268435455
f=base.I32_wrap_i64(l2)&e
*(*int32)(unsafe.Add(b,uint32(a)+20))=f
g=base.I32_wrap_i64(int64(uint64(l2)>>28))&e
*(*int32)(unsafe.Add(b,uint32(a)+24))=g
i=int64(uint64(l2)>>56)
*(*uint32)(unsafe.Add(b,uint32(a)+28))=uint32(i)
if g!=0{goto c
}
h=base.B2i32(f!=0)
d:if i==0{goto e
}
c=3
f: *(*int32)(unsafe.Add(b,uint32(a)+4))=c
r=int64(*(*int32)(unsafe.Add(b,uint32(l1))))
*(*int32)(unsafe.Add(b,uint32(a)+16))=a+20
if 76695843<=r+base.I64_extend_i32_u(c){goto b
}
if a+4==l1{goto g
}
n=Fn31618(m,l1,a+4,l0)
b=m.M
o=m.ExcPending
if o!=0{goto a
}
d=n
h:if d!=0{goto i
}
m.G0=a+32
return
c:h=2
goto d
e:c=h
goto f
b:Fn14151(m)
b=m.M
q=m.ExcPending
if q!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
g:k=Fn31622(m,l1,l0)
b=m.M
l=m.ExcPending
if l==0{d=k
goto h
}
a:return
i:if d!= -2{goto b
}
Fn14149(m,9722699)
b=m.M
p=m.ExcPending
if p!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
}
func Fn14527(m*base.Module,l0 int32)int32{a:=m.M
var o,w,x,y,j,z,e,A,k,B,C,p,b,q,D,r int32
var E,F,G,l,H,f,I,n,J,K,s,g,t,L,N,u int32
var h,c,O,v,i,d,P int32
o=0
w=m.G0
x=m.G4
if w-x<65536{goto k
}
y=m.G0
m.G0=y-32
j= *_i32(a,uint32(l0)+4)
if j==0{goto g
}
z= *_i32(a,uint32(j)+8)
if z==l0{goto g
}
d=0
a:P=m.G0
m.G0=P+32
return d
k:base.Wasm_trap_unreachable()
for{}
g:e= *_i32(a,uint32(l0)+8)
if e!=0{goto l
}
m:k= *_i32(a,uint32(l0))
if k==0{goto e
}
if j!=0{goto h
}
B= *_i32(a,uint32(k)+12)
if B==l0{goto h
}
d=0
goto a
c:d=i
goto a
l:if l0==e{i=o
goto c
}
A= *_i32(a,uint32(e)+4)
if A!=l0{i=o
goto c
}
goto m
e:p= *_i32(a,uint32(l0)+12)
if p==0{goto n
}
b=p
o:q=0
D= *_i32(a,uint32(b))
if D!=l0{i=q
goto c
}
r=0
E=m.G0
F=m.G4
if E-F<65536{goto p
}
G=m.G0
m.G0=G-32
l= *_i32(a,uint32(b)+4)
if l==0{goto i
}
H= *_i32(a,uint32(l)+8)
if H==b{goto i
}
c=0
b:O=m.G0
m.G0=O+32
if c==0{i=q
goto c
}
v= *_i32(a,uint32(b)+8)
if v!=0{b=v
goto o
}
d=1
goto a
h:if e!=0{goto e
}
C= *_i32(a,uint32(k)+16)
if C==l0{goto e
}
d=0
goto a
n:d=1
goto a
p:base.Wasm_trap_unreachable()
for{}
i:f= *_i32(a,uint32(b)+8)
if f!=0{goto q
}
r:n= *_i32(a,uint32(b))
if n==0{goto f
}
if l!=0{goto j
}
J= *_i32(a,uint32(n)+12)
if J==b{goto j
}
c=0
goto b
d:c=h
goto b
q:if b==f{h=r
goto d
}
I= *_i32(a,uint32(f)+4)
if I!=b{h=r
goto d
}
goto r
f:s= *_i32(a,uint32(b)+12)
if s==0{goto s
}
g=s
t:t=0
L= *_i32(a,uint32(g))
if L!=b{h=t
goto d
}
N=Fn14527(m,g)
a=m.M
if N==0{h=t
goto d
}
u= *_i32(a,uint32(g)+8)
if u!=0{g=u
goto t
}
c=1
goto b
j:if f!=0{goto f
}
K= *_i32(a,uint32(n)+16)
if K==b{goto f
}
c=0
goto b
s:c=1
goto b
}
func Fn14557(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var h,b,i,j,d,c,k,l,e,n,o,p,q,r,s,f int32
var t,g,u int32
h= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(h)+72)=l1
b=Fn14735(m,l0,5)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(j)+72)=0
if b!=0{goto c
}
g=0
Fn14607(m,l0,l1,g,602,g)
a=m.M
u=m.ExcPending
if u==0{return
}
a:return
c: *_i32(a,uint32(b))=l1
d= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+4)=d
if d!=0{goto d
}
*_i32(a,uint32(l1)+12)=b
e: *_i32(a,uint32(l1)+16)=b
c=Fn14735(m,l0,0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if c!=0{goto f
}
f=0
Fn14607(m,l0,l1,f,602,f)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
return
d: *_i32(a,uint32(d)+8)=b
goto e
f:l= *_i32(a,uint32(c)+44)
if l!=6{goto b
}
e= *_i32(a,uint32(c)+28)
if e==0{goto b
}
n= *_i32(a,uint32(e))
o= *_i32(a,uint32(l1)+28)
p= *_i32(a,uint32(o))
if n==p{goto g
}
b:Fn14607(m,l0,l1,c,602,0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(r)+12)=1
return
g:Fn14716(m,l0,c)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
return
}
func Fn14631(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var j,b,d,e,k,l,f,g,n,o,h,p,q,r,s,t int32
var u,c,A,B,C,D,v,w,E,F,G,H,I,J,K,L int32
var N,x,O,P,y,i,z int32
j= *_i32(a,uint32(l1)+20)
if j!=0{goto b
}
c:c=Fn14741(m,l0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(c)+16)=34
B= *_i32(a,uint32(l0)+uint32(_consts[101]))
C=Fn14437(m,B,l2)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(c)+20)=C
if l3!=0{goto d
}
x=0
e: *_i32(a,uint32(c)+24)=x
O=Fn14628(m,l0,l0+1644,l2)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(c)+4)=O
y= *_i32(a,uint32(l1)+20)
if y==0{goto f
}
i=y
g:z= *_i32(a,uint32(i))
if z!=0{i=z
goto g
}
*_i32(a,uint32(i))=c
h:return
d:K= *_i32(a,uint32(l0)+uint32(_consts[101]))
L=Fn14437(m,K,l3)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
x=L
goto e
i:v= *_i32(a,uint32(b)+24)
if v!=0{goto j
}
k:if l3==0{goto l
}
H= *_i32(a,uint32(l0)+uint32(_consts[101]))
I=Fn14437(m,H,l3)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(b)+24)=I
return
b:b=j
m:d= *_i32(a,uint32(b)+20)
if d!=0{goto n
}
o:u= *_i32(a,uint32(b))
if u!=0{b=u
goto m
}
goto c
n:e=int32(*_u8(a,uint32(d)))
k=int32(*_u8(a,uint32(l2)))
if e==k{goto p
}
q=e
r=k
q:if base.I32_extend8_s(r)<base.I32_extend8_s(q){goto r
}
s= -1
s:t=s
t:if t==0{goto i
}
goto o
p:l=1
f=d+l
g=l2+l
n=e
u:if n==0{goto v
}
o=int32(*_u8(a,uint32(g)))
h=int32(*_u8(a,uint32(f)))
p=1
if h==o{f=f+p
g=g+p
n=h
goto u
}
q=h
r=o
goto q
v:t=0
goto t
r:s=1
goto s
a:return
j:w= *_i32(a,uint32(l0)+uint32(_consts[101]))
E= *_i32(a,uint32(w))
F= *_i32(a,uint32(E)+8)
m.T0[F].(func(*base.Module,int32,int32))(m,w,v)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto k
l: *_i32(a,uint32(b)+24)=0
return
f: *_i32(a,uint32(l1+20))=c
goto h
}
func Fn14651(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var h,i,c,j,u,k,v,d,l,w,n,o,e,f,g,p int32
var q,x,r,s,t,b,y int32
h=0
i=598
if l2==h{b=i
goto a
}
c= *_i32(a,uint32(l2)+24)
if c==0{b=i
goto a
}
j= *_i32(a,uint32(l2)+4)
if j==0{goto b
}
if l1==0{goto b
}
u= *_i32(a,uint32(j))
if u!=161{goto b
}
k= *_i32(a,uint32(l1)+28)
if k==0{goto b
}
v= *_i32(a,uint32(k))
if uint32(v-23)<2{goto c
}
b:d=555
l=int32(*_i8(a,uint32(c)))
if uint32(l)<=127{goto d
}
n=0
e:if n==0{b=d
goto a
}
o=int32(*_u8(a,uint32(c)+1))
if o==0{goto c
}
e=o
f=c+2
g=h
f:if g==0{goto g
}
h:if g!=0{b=d
goto a
}
p=0
q=base.I32_extend8_s(e)
if uint32(q)<=127{goto i
}
r=p
j:if r==0{b=d
goto a
}
s=p
k:t=int32(*_u8(a,uint32(f)))
if t!=0{e=t
f=f+1
g=s
goto f
}
c:return
a:Fn14611(m,l0,l1,l2,b)
a=m.M
y=m.ExcPending
if y!=0{goto l
}
goto c
d:w= *_i32(a,uint32(l<<2)+uint32(_consts[102]))
n=w&1
goto e
g:if e&255==37{s=1
goto k
}
goto h
i:x= *_i32(a,uint32(q<<2)+uint32(_consts[102]))
r=x&1
goto j
l:return
}
func Fn14733(m*base.Module,l0 int32){a:=m.M
var k,h,y,l,z,A,b,B,c,C,i,n,D,d,o,e int32
var p,E,q,r,s,f,t,F,u,v,w,x,j,G,H,g int32
var I,J,K,L int32
var N int64
_,_=I,K
k= *_i32(a,uint32(l0)+68)
h= *_i32(a,uint32(l0)+12)
if h!=0{goto f
}
g:l= *_i32(a,uint32(k)+124)
z= *_i32(a,uint32(l))
A= *_i32(a,uint32(z))
b=m.T0[A].(func(*base.Module,int32,int32)int32)(m,l,68)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
base.MemoryFill(m,b,int32(0),int32(68))
*_i32(a,uint32(b)+44)=13
N= *_i64(a,uint32(k))
*_i64(a,uint32(b)+48)=N
c= *_i32(a,uint32(l0)+12)
if c!=0{goto h
}
*_i32(a,uint32(l0)+12)=b
d=b
c:o= *_i32(a,uint32(d)+20)
if o!=0{goto i
}
j:r=0
k:s= *_i32(a,uint32(d)+20)
if s!=0{goto l
}
m:v=0
n:if v!=0{goto b
}
w= *_i32(a,uint32(l0)+312)
if w==4{goto b
}
x=0
j=w-1
if 12<uint32(j){g=x
goto d
}
if int32(base.Ui32(int32(8175))>>(uint(j)%32))&1==0{g=x
goto d
}
G= *_i32(a,uint32(j<<2)+uint32(_consts[103]))
H= *_i32(a,uint32(G)+4)
g=H
d:if g==0{goto b
}
I=Fn14630(m,l0,d,8857443,g)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
b:if r==0{goto o
}
e:return
f:y= *_i32(a,uint32(h)+44)
if y==13{d=h
goto c
}
goto g
a:return
h:C= *_i32(a,uint32(c)+4)
*_i32(a,uint32(b)+4)=C
*_i32(a,uint32(c)+4)=b
*_i32(a,uint32(b)+8)=c
i= *_i32(a,uint32(c))
*_i32(a,uint32(b))=i
n= *_i32(a,uint32(b)+4)
if n!=0{goto p
}
q:D= *_i32(a,uint32(i)+12)
if c==D{goto r
}
s:d=b
goto c
p: *_i32(a,uint32(n)+8)=b
goto q
r: *_i32(a,uint32(i)+12)=b
goto s
i:e=o
t:p= *_i32(a,uint32(e)+20)
if p==0{goto u
}
E=Fn14443(m,p,8742621)
a=m.M
if E==0{r=e
goto k
}
u:q= *_i32(a,uint32(e))
if q!=0{e=q
goto t
}
goto j
l:f=s
v:t= *_i32(a,uint32(f)+20)
if t==0{goto w
}
F=Fn14443(m,t,8857443)
a=m.M
if F==0{v=f
goto n
}
w:u= *_i32(a,uint32(f))
if u!=0{f=u
goto v
}
goto m
o:K=Fn14630(m,l0,d,8742621,9433393)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto e
goto e
}
func Fn15351(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,W,x,e,l,y,X,c,z,A,B,C,D,E,Y,n int32
var g,o,F,G,H,I,Z,p,b,aa,h,J,ab,d,K,L int32
var N,O,P,Q,ac,q,i,r,R,S,T,U,ad,s,f,t int32
var u,v,V,ae,w,k int32
if l0==0{goto h
}
if l1==0{e=l0
goto d
}
j=l0
i:W=int32(*_u8(a,uint32(j)))
x=W-9
if 23<uint32(x){e=j
goto d
}
if int32(1)<<(uint(x)%32)&8388627==0{e=j
goto d
}
j=j+1
goto i
h:return-1
d:l=1
y= -1
X=m.G0
c=X-16
m.G0=c
z=58
A=int32(*_i8(a,uint32(e)))
if A<0{goto j
}
C=A&255
if z==C{b=e
goto a
}
*_i32(a,uint32(c)+12)=1
D=C
k:E=0
Y=Fn15206(m,D,E)
a=m.M
if Y==0{b=e
goto a
}
n= *_i32(a,uint32(c)+12)
if uint32(y)<uint32(n){goto e
}
g=e+n
o=y-n
l:F=int32(*_i8(a,uint32(g)))
if 0<=F{goto m
}
*_i32(a,uint32(c)+12)=4
H=Fn15595(m,g,c+12)
a=m.M
if H<0{b=g
goto a
}
I=H
n:Z=Fn15205(m,I,E)
a=m.M
if Z==0{b=g
goto a
}
p= *_i32(a,uint32(c)+12)
if uint32(o)<uint32(p){goto e
}
g=g+p
o=o-p
goto l
c:return k
o:if b==0{k=l
goto c
}
if e==b{k=l
goto c
}
aa=int32(*_u8(a,uint32(b)))
if aa==58{goto p
}
t=b
q:if l1!=0{goto r
}
ae=int32(*_u8(a,uint32(t)))
w=ae
f:k=base.B2i32(w&255!=0)
goto c
a:m.G0=c+16
goto o
j: *_i32(a,uint32(c)+12)=4
B=Fn15595(m,e,c+12)
a=m.M
if 0<=B{D=B
goto k
}
b=e
goto a
e:b=0
goto a
m:G=F&255
if z==G{b=g
goto a
}
*_i32(a,uint32(c)+12)=1
I=G
goto n
p:h=b+1
J= -1
ab=m.G0
d=ab-16
m.G0=d
K=58
L=int32(*_i8(a,uint32(h)))
if L<0{goto s
}
O=L&255
if K==O{f=h
goto b
}
*_i32(a,uint32(d)+12)=1
P=O
t:Q=0
ac=Fn15206(m,P,Q)
a=m.M
if ac==0{f=h
goto b
}
q= *_i32(a,uint32(d)+12)
if uint32(J)<uint32(q){goto g
}
i=h+q
r=J-q
u:R=int32(*_i8(a,uint32(i)))
if 0<=R{goto v
}
*_i32(a,uint32(d)+12)=4
T=Fn15595(m,i,d+12)
a=m.M
if T<0{f=i
goto b
}
U=T
w:ad=Fn15205(m,U,Q)
a=m.M
if ad==0{f=i
goto b
}
s= *_i32(a,uint32(d)+12)
if uint32(r)<uint32(s){goto g
}
i=i+s
r=r-s
goto u
x:if f==0{k=l
goto c
}
if h==f{k=l
goto c
}
t=f
goto q
b:m.G0=d+16
goto x
s: *_i32(a,uint32(d)+12)=4
N=Fn15595(m,h,d+12)
a=m.M
if 0<=N{P=N
goto t
}
f=h
goto b
g:f=0
goto b
v:S=R&255
if K==S{f=i
goto b
}
*_i32(a,uint32(d)+12)=1
U=S
goto w
r:u=t
y:v=int32(*_u8(a,uint32(u)))
V=v-9
if 23<uint32(V){w=v
goto f
}
if int32(1)<<(uint(V)%32)&8388627==0{w=v
goto f
}
u=u+1
goto y
}
func Fn15369(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,p,q,r,s,t,f,c,e,g,h,i,u,j,k,l int32
var v,d,b,w,x,y,z,n,A,B,C,D,E int32
_,_,_=s,y,D
if l0==0{goto a
}
if l1==0{goto a
}
o= *_i32(a,uint32(l1)+4)
switch o-1{case 0,8,10,12,16:goto f
case 1:goto g
case 2,3,6,7:goto h
case 4:goto i
default:case 17:goto j
}
a:return
j:C= *_i32(a,uint32(l1)+8)
D=Fn15084(m,l0,C)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
goto a
i:f= *_i32(a,uint32(l1)+12)
if f==0{goto k
}
b=f
l:w= *_i32(a,uint32(b)+48)
if w==6{goto m
}
n= *_i32(a,uint32(b)+72)
if n&8!=0{goto a
}
*_i32(a,uint32(b)+72)=n|8
Fn15370(m,l0,b,0)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
B= *_i32(a,uint32(b)+72)
*_i32(a,uint32(b)+72)=B& -9
return
h:r= *_i32(a,uint32(l1)+40)
s=Fn15084(m,l0,r)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
return
g:Fn15370(m,l0,l1,1)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
return
f:Fn15370(m,l0,l1,0)
a=m.M
p=m.ExcPending
if p==0{return
}
b:return
k:c= *_i32(a,uint32(l1)+32)
e= *_i32(a,uint32(l1)+8)
if c==0{goto c
}
g= *_i32(a,uint32(c)+44)
if g==0{goto d
}
h= *_i32(a,uint32(g)+48)
if h==0{goto d
}
i=Fn15177(m,h,e)
a=m.M
if i!=0{d=i
goto e
}
d:u= *_i32(a,uint32(c)+40)
if u==1{goto c
}
j= *_i32(a,uint32(c)+48)
if j==0{goto c
}
k= *_i32(a,uint32(j)+48)
if k==0{goto c
}
l=Fn15177(m,k,e)
a=m.M
if l!=0{d=l
goto e
}
c:v=Fn15111(m,e)
a=m.M
d=v
e:if d==0{goto a
}
b=d
goto l
m:x= *_i32(a,uint32(b)+40)
y=Fn15084(m,l0,x)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
return
}
func Fn15589(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,d,f,g,h,l,n,b,i,o,c,p,q,j,r,k int32
e=0
if l0==e{goto a
}
if l1==0{goto a
}
d=Fn37997(m,l1)
a=m.M
if d<=0{goto c
}
f=int32(*_u8(a,uint32(l0)))
if f==0{goto a
}
g=0
if g<d{goto d
}
h=g
e:l=int32(*_u8(a,uint32(l1)))
n=int32(*_u8(a,uint32(l)+uint32(_consts[104])))
b=l0
i=f
f:o=int32(*_u8(a,uint32(i&255)+uint32(_consts[104])))
if o!=n{goto b
}
if b==l1{goto g
}
c=0
h:p=int32(*_u8(a,uint32(b+c)))
q=int32(*_u8(a,uint32(p)+uint32(_consts[104])))
j=int32(*_u8(a,uint32(l1+c)))
r=int32(*_u8(a,uint32(j)+uint32(_consts[104])))
if q!=r{goto b
}
if c==h-1{goto i
}
if j!=0{c=c+1
goto h
}
return b
a:return e
c:return l0
d:h=d
goto e
b:k=int32(*_u8(a,uint32(b)+1))
if k!=0{b=b+1
i=k
goto f
}
goto a
g:return b
i:return b
}
func Fn15596(m*base.Module,l0 int32)int32{b:=m.M
var e,a,c,h,i,j,k,l,n,d,f,g int32
if l0==0{goto b
}
e=int32(*(*uint8)(unsafe.Add(b,uint32(l0))))
if e==0{goto c
}
a=l0
c=e
d:if 0<=base.I32_extend8_s(c){d=1
goto a
}
if c&224==192{goto e
}
if c&240==224{goto f
}
if c&248!=240{goto g
}
k=int32(*(*int8)(unsafe.Add(b,uint32(a)+1)))
if-65<k{goto h
}
l=int32(*(*int8)(unsafe.Add(b,uint32(a)+2)))
if-65<l{goto i
}
n=int32(*(*int8)(unsafe.Add(b,uint32(a)+3)))
if-65<n{goto j
}
d=4
a:f=d+a
g=int32(*(*uint8)(unsafe.Add(b,uint32(f))))
if g!=0{a=f
c=g
goto d
}
return 1
b:return 0
c:return 1
e:h=int32(*(*int8)(unsafe.Add(b,uint32(a)+1)))
if!(-64<=h){d=2
goto a
}
return 0
f:i=int32(*(*int8)(unsafe.Add(b,uint32(a)+1)))
if-65<i{goto k
}
j=int32(*(*int8)(unsafe.Add(b,uint32(a)+2)))
if-64<=j{goto l
}
d=3
goto a
k:return 0
l:return 0
g:return 0
h:return 0
i:return 0
j:return 0
}
func Fn15598(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var d,j,e,f,k,l,g,u,n,o,a,p,q,r,s,t int32
var b,v,h,w,x,i int32
d=0
if l0==d{i=d
goto a
}
if l1<0{i=d
goto a
}
if l1!=0{goto c
}
b=d
d:v= *(*int32)(unsafe.Add(c,_consts[105]))
h=m.T0[v].(func(*base.Module,int32)int32)(m,b+1)
c=m.M
w=m.ExcPending
if w!=0{goto e
}
if h==0{i=0
goto a
}
if b!=0{goto f
}
g:x=0
*(*uint8)(unsafe.Add(c,uint32(h+b)))=uint8(x)
i=h
a:return i
c:j=l1
e=l0
h:f=int32(*(*uint8)(unsafe.Add(c,uint32(e))))
if f==0{q=e
goto i
}
k=e+1
if 0<=base.I32_extend8_s(f){a=k
goto b
}
if f&64==0{a=k
goto b
}
l=f
g=k
j:u=int32(*(*uint8)(unsafe.Add(c,uint32(g))))
if u==0{a=g
goto b
}
n=1
o=g+n
if l&32!=0{l=l<<(uint(n)%32)
g=o
goto j
}
a=o
b:p=1
if p<j{j=j-p
e=a
goto h
}
q=a
i:r=q-l0
s=0
if s<r{goto k
}
t=s
l:b=t
goto d
k:t=r
goto l
e:return 0
f:base.MemoryCopy(m,h,l0,b)
goto g
}
func Fn15657(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,j,B,k,l,al,am,C,an,D,E,F,G,H,b,d int32
var n,ao,o,I,p,q,ap,aq,J,ar,K,L,N,O,r,P int32
var s,t,as,at,Q,au,R,S,T,U,f,u,V,v,w,av int32
var aw,W,ax,X,Y,Z,aa,i,ay,az,x,ab,y,z,aA,aB int32
var ac,aC,ad,ae,af,ag,ah,e,c,ai,A,aj,ak,g int32
h=0
j= *_i32(a,uint32(l0)+8)
B=9141379
if j!=B{goto c
}
d:F=0
e:G=F
f:if G!=0{g=h
goto b
}
H= *_i32(a,uint32(l0)+44)
if H==0{g=h
goto b
}
b=H
d=h
n=h
g:ao= *_i32(a,uint32(b)+36)
if ao!=0{e=d
c=n
goto a
}
o= *_i32(a,uint32(b)+8)
I=8506380
if o!=I{goto h
}
i:N=0
j:O=N
k:if O==0{goto l
}
r= *_i32(a,uint32(b)+8)
P=8483064
if r!=P{goto m
}
n:T=0
o:U=T
p:if U!=0{goto q
}
f=b
r:u= *_i32(a,uint32(b)+8)
V=8438028
if u!=V{goto s
}
t:Z=0
u:aa=Z
v:if aa!=0{e=d
c=f
goto a
}
i= *_i32(a,uint32(b)+12)
if i==0{e=d
c=f
goto a
}
ay= *_i32(a,uint32(i)+4)
if ay!=3{e=d
c=f
goto a
}
az= *_i32(a,uint32(i)+24)
if az!=0{e=d
c=f
goto a
}
x= *_i32(a,uint32(i)+40)
ab=8924402
if x!=ab{goto w
}
x:af=0
y:ag=af
z:if ag!=0{goto A
}
ah=1
B:e=ah
c=f
a:ai= *_i32(a,uint32(b)+24)
if ai!=0{b=ai
d=e
n=c
goto g
}
A=0
if e==A{g=A
goto b
}
if c==0{g=A
goto b
}
aj=1
ak=c
C: *_i32(a,uint32(l1))=aj
g=ak
b:return g
c:if j==0{goto D
}
k=j
l=B
E:al=int32(*_u8(a,uint32(k)))
am=int32(*_u8(a,uint32(al)+uint32(_consts[104])))
C=int32(*_u8(a,uint32(l)))
an=int32(*_u8(a,uint32(C)+uint32(_consts[104])))
D=am-an
if D!=0{F=D
goto e
}
E=1
if C!=0{k=k+E
l=l+E
goto E
}
goto d
D:G= -1
goto f
h:if o==0{goto F
}
p=o
q=I
G:ap=int32(*_u8(a,uint32(p)))
aq=int32(*_u8(a,uint32(ap)+uint32(_consts[104])))
J=int32(*_u8(a,uint32(q)))
ar=int32(*_u8(a,uint32(J)+uint32(_consts[104])))
K=aq-ar
if K!=0{N=K
goto j
}
L=1
if J!=0{p=p+L
q=q+L
goto G
}
goto i
F:O= -1
goto k
l:aj=0
ak=b
goto C
m:if r==0{goto H
}
s=r
t=P
I:as=int32(*_u8(a,uint32(s)))
at=int32(*_u8(a,uint32(as)+uint32(_consts[104])))
Q=int32(*_u8(a,uint32(t)))
au=int32(*_u8(a,uint32(Q)+uint32(_consts[104])))
R=at-au
if R!=0{T=R
goto o
}
S=1
if Q!=0{s=s+S
t=t+S
goto I
}
goto n
H:U= -1
goto p
q:f=n
goto r
s:if u==0{goto J
}
v=u
w=V
K:av=int32(*_u8(a,uint32(v)))
aw=int32(*_u8(a,uint32(av)+uint32(_consts[104])))
W=int32(*_u8(a,uint32(w)))
ax=int32(*_u8(a,uint32(W)+uint32(_consts[104])))
X=aw-ax
if X!=0{Z=X
goto u
}
Y=1
if W!=0{v=v+Y
w=w+Y
goto K
}
goto t
J:aa= -1
goto v
w:if x==0{goto L
}
y=x
z=ab
M:aA=int32(*_u8(a,uint32(y)))
aB=int32(*_u8(a,uint32(aA)+uint32(_consts[104])))
ac=int32(*_u8(a,uint32(z)))
aC=int32(*_u8(a,uint32(ac)+uint32(_consts[104])))
ad=aB-aC
if ad!=0{af=ad
goto y
}
ae=1
if ac!=0{y=y+ae
z=z+ae
goto M
}
goto x
L:ag= -1
goto z
A:ah=d
goto B
}
func Fn15838(m*base.Module,l0 int32){a:=m.M
var k,f,g,l,b,h,c,e,i,w,n,o,p,q,r,s int32
var t,u,d,j,v,x,y,z int32
_=y
k=0
f= *_i32(a,uint32(l0)+64)
if f==k{goto a
}
g= *_i32(a,uint32(f))
if g<=0{goto a
}
l= *_i32(a,uint32(f)+8)
b= -1
h=l
c=1000000
e=k
c:i= *_i32(a,uint32(h))
if i==0{d=b
j=c
goto b
}
w= *_i32(a,uint32(i)+4)
if w!=0{goto d
}
r= *_i32(a,uint32(i)+16)
s=base.B2i32(b== -1)|base.B2i32(r<c)
if s!=0{goto e
}
t=c
f:if s!=0{goto g
}
u=b
h:d=u
j=t
b:v=e+1
if g!=v{b=d
h=h+4
c=j
e=v
goto c
}
if uint32(g)<=uint32(d){goto a
}
x= *_i32(a,uint32(l+d<<2))
*_i32(a,uint32(l0)+60)=x
y=Fn15836(m,l0,1)
a=m.M
z=m.ExcPending
if z!=0{goto i
}
a:return
d:n=100000
o=base.B2i32(b== -1)|base.B2i32(n<c)
if o!=0{goto j
}
p=c
k:if o!=0{goto l
}
q=b
m:d=q
j=p
goto b
j:p=n
goto k
l:q=e
goto m
e:t=r
goto f
g:u=e
goto h
i:return
}
func Fn15943(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var F,G,H,e,b,I,n,o,p,J,K,L,f,c,N,q int32
var r,s,O,t,P,Q,u,v,h,i,R,S,w,T,U,V int32
var g,d,W,x,y,z,X,A,Y,Z,B,C,j,k,aa,D int32
var l,E,ab int32
F=m.G0
G=m.G4
if F-G<65536{goto g
}
H=m.G0
m.G0=H-32
if l1!=0{goto h
}
i:l=0
d:E=l
j:ab=m.G0
m.G0=ab+32
return E
g:base.Wasm_trap_unreachable()
for{}
h:e=l1
k:b= *_i32(a,uint32(e)+12)
if b==0{goto a
}
I= *_i32(a,uint32(b))
switch I-6{case 0,1,2:goto l
default:case 11:goto m
}
a:D= *_i32(a,uint32(e)+8)
if D!=0{e=D
goto k
}
goto i
l:w= *_i32(a,uint32(b)+12)
T=m.G0
U=m.G4
if T-U<65536{goto n
}
V=m.G0
m.G0=V-32
if w!=0{goto o
}
p:j=0
e:k=j
q:aa=m.G0
m.G0=aa+32
if k!=0{l=k
goto d
}
goto a
m:if l0==b{goto r
}
n= *_i32(a,uint32(b)+28)
if n&1!=0{goto a
}
o= *_i32(a,uint32(b)+12)
if o==0{goto a
}
*_i32(a,uint32(b)+28)=n|1
p= *_i32(a,uint32(o)+12)
J=m.G0
K=m.G4
if J-K<65536{goto s
}
L=m.G0
m.G0=L-32
if p!=0{goto t
}
u:h=0
f:i=h
v:R=m.G0
m.G0=R+32
S= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=S^1
if i==0{goto a
}
l=i
goto d
r:E=e
goto j
s:base.Wasm_trap_unreachable()
for{}
t:f=p
w:c= *_i32(a,uint32(f)+12)
if c==0{goto b
}
N= *_i32(a,uint32(c))
switch N-6{case 0,1,2:goto x
default:case 11:goto y
}
b:v= *_i32(a,uint32(f)+8)
if v!=0{f=v
goto w
}
goto u
x:Q= *_i32(a,uint32(c)+12)
u=Fn15943(m,l0,Q)
a=m.M
if u!=0{h=u
goto f
}
goto b
y:if l0==c{goto z
}
q= *_i32(a,uint32(c)+28)
if q&1!=0{goto b
}
r= *_i32(a,uint32(c)+12)
if r==0{goto b
}
s=1
*_i32(a,uint32(c)+28)=q|s
O= *_i32(a,uint32(r)+12)
t=Fn15943(m,l0,O)
a=m.M
P= *_i32(a,uint32(c)+28)
*_i32(a,uint32(c)+28)=P^s
if t==0{goto b
}
h=t
goto f
z:i=f
goto v
n:base.Wasm_trap_unreachable()
for{}
o:g=w
A:d= *_i32(a,uint32(g)+12)
if d==0{goto c
}
W= *_i32(a,uint32(d))
switch W-6{case 0,1,2:goto B
default:case 11:goto C
}
c:C= *_i32(a,uint32(g)+8)
if C!=0{g=C
goto A
}
goto p
B:Z= *_i32(a,uint32(d)+12)
B=Fn15943(m,l0,Z)
a=m.M
if B!=0{j=B
goto e
}
goto c
C:if l0==d{goto D
}
x= *_i32(a,uint32(d)+28)
if x&1!=0{goto c
}
y= *_i32(a,uint32(d)+12)
if y==0{goto c
}
z=1
*_i32(a,uint32(d)+28)=x|z
X= *_i32(a,uint32(y)+12)
A=Fn15943(m,l0,X)
a=m.M
Y= *_i32(a,uint32(d)+28)
*_i32(a,uint32(d)+28)=Y^z
if A==0{goto c
}
j=A
goto e
D:k=g
goto q
}
func Fn16289(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var j,k,l,g,n,c,o,p,d,q,r,e,s,t,u,h int32
var v,w,x,i,y,z,A,f,b,B int32
j=m.G0
k=m.G4
if j-k<65536{goto f
}
l=m.G0
m.G0=l-32
g= -1
if l0==0{f=g
goto b
}
n= *_i32(a,uint32(l0))
if n!=0{f=g
goto b
}
c=0
if l0==c{d=c
goto e
}
o= *_i32(a,uint32(l0))
if o!=0{d=c
goto e
}
p= *_i32(a,uint32(l0)+128)
d=p
e:if d==0{goto c
}
q= *_i32(a,uint32(l0)+136)
if q!=0{goto c
}
r= *_i32(a,uint32(l0)+56)
e=m.T0[r].(func(*base.Module,int32)int32)(m,l0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if e<0{goto g
}
if e!=0{goto c
}
Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9129733,27,8581123)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
h=0
Fn17930(m,20,229,h,h)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b= -1
d:B=m.G0
m.G0=B+32
return b
f:base.Wasm_trap_unreachable()
for{}
b:b=f
goto d
c:if 16385<=uint32(l3){goto h
}
z=Fn16661(m,l0,l1,l2,l3,l4)
a=m.M
A=m.ExcPending
if A==0{f=z
goto b
}
a:return 0
g:b=e
goto d
h:Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17929(m,9129733,33,8581123)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
i=0
Fn17930(m,20,334,i,i)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
b= -1
goto d
}
func Fn16345(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,n,b,f,i,o,g,j,p,k,d,q,r,s,e,t int32
var u,v,w,x,y,z,A,l,B,C,D,E,F,h,G,H int32
c=0
n=m.G0
b=n-16
m.G0=b
f= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+12)=c
i= *_i32(a,uint32(f)+980)
if i==c{d=c
goto c
}
o= *_i32(a,uint32(f)+976)
g=o
j=i
e:p=int32(*_u16(a,uint32(g+16)))
if l1!=p{goto f
}
d=g
c:if d==0{h=c
goto d
}
q= *_i32(a,uint32(f))
r= *_i32(a,uint32(d)+8)
s= *_i32(a,uint32(f)+672)
e=Fn18620(m,q,r,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if e==0{h=c
goto d
}
u=Fn18609(m,e)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u<=0{goto b
}
w= *_i32(a,uint32(d)+4)
x=Fn18089(m,e,w)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x<=0{goto g
}
C=Fn18614(m,e,b+12)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if 0<C{goto b
}
E= *_i32(a,uint32(b)+12)
Fn18570(m,E)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(b)+12)=0
b:h=e
d:Fn18622(m,h)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(b)+12)
m.G0=b+16
return H
f:k=j-1
if k!=0{g=g+40
j=k
goto e
}
d=c
goto c
a:return 0
g:Fn17928(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn17929(m,9134262,5449,8687417)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
l=0
Fn16899(m,l0,80,524294,l,l)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
goto b
}
func Fn16582(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,h,b,i,j,k,l,n,o,p,c,q,r,s,t,f int32
var g,u,v,d int32
e=0
h=m.G0
b=h-144
m.G0=b
i= *_i32(a,uint32(l0)+1896)
j=int32(*_u8(a,uint32(i)+784))
if j&1!=0{goto d
}
f=32
g=0
u=Fn16580(m,l0,8510606,13,l0+260,f,g,g,l0+228,f,l2,l3,l1,48,1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u==0{d=e
goto b
}
e: *_i32(a,uint32(l4))=48
d=1
b:m.G0=b+144
return d
d:k=Fn16317(m,l0,1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k==0{goto c
}
n=Fn16497(m,l0,b+16,128,b+12)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n==0{goto c
}
p= *_i32(a,uint32(b)+12)
c=0
q=Fn16580(m,l0,8510597,22,b+16,p,c,c,c,c,l2,l3,l1,48,1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q!=0{goto f
}
c:d=e
goto b
f:s= *_i32(a,uint32(b)+12)
Fn18832(m,b+16,s)
a=m.M
t=m.ExcPending
if t==0{goto e
}
a:return 0
}
func Fn16682(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,g,h,i,j,k,l,n,o,p,q,r,e,s,t,f int32
var b,u,v,w,x,y,c int32
var z,A int64
*_i32(a,uint32(l4))=0
d= *_i32(a,uint32(l2)+12)
g= *_i32(a,uint32(l0)+2492)
h=Fn18870(m,l1,base.I64_extend_i32_u(l3),1)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h==0{goto b
}
z=int64(*_u32(a,uint32(l2)+4))
j=Fn18870(m,l1,z,2)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j==0{goto b
}
A=int64(*_u16(a,uint32(l0)+32))
l=Fn18870(m,l1,A,2)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l==0{goto b
}
o=Fn18872(m,l1,l0+2454,6)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o==0{goto b
}
q=Fn18859(m,l1,2)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q==0{goto b
}
e= *_i32(a,uint32(l0)+2484)
if e!=0{goto d
}
e:f=1
if g!=0{goto f
}
b=d
g:if b==0{c=f
goto c
}
u=Fn18856(m,l1,b,l4)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u!=0{c=f
goto c
}
b:Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17929(m,9128932,663,8677778)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn16699(m,l0,80,786691)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c=0
c:return c
a:return 0
d:s=Fn18855(m,l1,e,0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s==0{goto b
}
goto e
f:b=d+1024
goto g
}
func Fn16811(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,g,h,i,c,j,k,l,n,o,p,q,r,s,t,u int32
var v,w,b,x,d,y,z,e int32
f= *_i32(a,uint32(l0)+2244)
if f==0{goto d
}
if l2!=128{goto b
}
g= *_i32(a,uint32(l0)+60)
if g!=0{goto b
}
h= *_i32(a,uint32(l0)+2284)
if h==0{goto b
}
i= *_i32(a,uint32(l0)+2436)
if i!=0{goto b
}
c=Fn16749(m,l0,l1)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if uint32(c)<2{e=c
goto e
}
b:k=Fn18870(m,l1,44,2)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k==0{goto c
}
n=Fn18859(m,l1,2)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n==0{goto c
}
p= *_i32(a,uint32(l0)+2240)
q= *_i32(a,uint32(l0)+2244)
r=Fn18873(m,l1,p,q,2)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r==0{goto c
}
t=Fn18860(m,l1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t!=0{d=1
goto f
}
c:Fn17928(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn17929(m,9121362,969,8957447)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
b=0
Fn16899(m,l0,80,786691,b,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
d=b
f:y= *_i32(a,uint32(l0)+2240)
Fn18829(m,y,9121362,975)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i64(a,uint32(l0)+2240)=0
e=d
e:return e
d:return 2
a:return 0
}
func Fn16817(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var h,i,j,c,k,d,b,e,l,n,f,o,p,q,r,g int32
var s,t int32
h= *_i32(a,uint32(l1)+8)
if h!=1{goto b
}
d= *_i32(a,uint32(l1))
b=int32(*_u8(a,uint32(d)))
*_i32(a,uint32(l1)+8)=0
e=1
*_i32(a,uint32(l1))=d+e
if 4<=uint32((b-e)&255){goto c
}
p=int32(*_u8(a,uint32(l0)+2252))
if p!=b{goto d
}
t= *_i32(a,uint32(l0)+1896)
*_u8(a,uint32(t)+768)=uint8(b)
return 1
b:Fn17928(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn17929(m,9121362,1648,8762574)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
c=0
Fn16899(m,l0,50,110,c,c)
a=m.M
k=m.ExcPending
if k==0{return 0
}
a:return 0
c:Fn17928(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn17929(m,9121362,1655,8762574)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
f=0
Fn16899(m,l0,47,232,f,f)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return 0
d:Fn17928(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn17929(m,9121362,1667,8762574)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
g=0
Fn16899(m,l0,47,232,g,g)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
return 0
}
func Fn16821(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var i,j,k,b,c,l,d,n,o,e,p,q,r,s,f,t int32
var u,v,g,h int32
if l2!=16384{goto c
}
g=1
d:return g
b:h=1
*_i32(a,uint32(l0)+2108)=h
return h
c:i= *_i32(a,uint32(l0)+2096)
if i!=1{goto e
}
d= *_i32(a,uint32(l0)+12)
n= *_i32(a,uint32(d)+116)
o=int32(*_u8(a,uint32(n)+40))
if o&8==0{goto f
}
q= *_i32(a,uint32(l1)+8)
if q==0{goto b
}
g:Fn17928(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn17929(m,9121362,1797,8461612)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
f=0
Fn16899(m,l0,50,110,f,f)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
return 0
e:Fn17928(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn17929(m,9121362,1793,8461612)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
b=110
c=0
Fn16899(m,l0,b,b,c,c)
a=m.M
l=m.ExcPending
if l==0{return 0
}
a:return 0
h:u=Fn16922(m,l0,l4,l1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
g=u
goto d
f:e= *_i32(a,uint32(d))
if base.B2i32(772<=e)&base.B2i32(e!=65536)!=0{goto h
}
p= *_i32(a,uint32(l1)+8)
if p!=0{goto g
}
goto b
goto b
}
func Fn16874(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var j,k,l,b,n,f,d,g,h,o,p,q,r,s,t,u int32
var v,w,x,y,z,e,A,i,c int32
j=m.G0
k=m.G4
if j-k<65536{goto d
}
l=m.G0
b=l-16
m.G0=b
n= *_i32(a,uint32(l0)+904)
f=0
*_i32(a,uint32(l0)+904)=f
d=2
if n==f{c=d
goto b
}
g= *_i32(a,uint32(l0)+4)
h= *_i32(a,uint32(g)+436)
if h==0{c=d
goto b
}
o= *_i32(a,uint32(l0)+32)
p= *_i32(a,uint32(g)+440)
q=m.T0[h].(func(*base.Module,int32,int32,int32,int32)int32)(m,o,b+12,b+8,p)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q!=0{c=d
goto b
}
s=Fn18870(m,l1,13172,2)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=0{goto e
}
c:Fn17928(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn17929(m,9123752,1821,8861570)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
e=0
Fn16899(m,l0,80,786691,e,e)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
c=e
b:m.G0=b+16
return c
d:base.Wasm_trap_unreachable()
for{}
a:return 0
f:i=1
*_i32(a,uint32(l0)+904)=i
c=i
goto b
e:u= *_i32(a,uint32(b)+12)
v= *_i32(a,uint32(b)+8)
w=Fn18873(m,l1,u,v,2)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w!=0{goto f
}
goto c
goto c
}
func Fn16965(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var h,b,e,i,j,f,k,l,g,d,n,o,p,q,r,s int32
var t,u,v,w,x,y,z,A,B,c int32
h=m.G0
b=h-96
m.G0=b
*_i32(a,uint32(b)+92)=l2
*_i32(a,uint32(b)+12)=254
if l1==0{goto d
}
g=l1
e:d=0
n=Fn16314(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n==0{c=d
goto b
}
p= *_i32(a,uint32(b)+92)
*_u8(a,uint32(b)+15)=uint8(p)
q=Fn16316(m,l0,b+12,4)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q==0{c=d
goto b
}
s= *_i32(a,uint32(b)+92)
t=Fn16316(m,l0,g,s)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t==0{c=d
goto b
}
if l3!=0{goto f
}
c:c=1
b:m.G0=b+96
return c
d:e=0
*_i32(a,uint32(b)+92)=e
i=Fn16317(m,l0,e)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i==0{c=e
goto b
}
f=b+16
k=Fn16497(m,l0,f,64,b+92)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k==0{c=e
goto b
}
g=f
goto e
a:return 0
f:v=Fn16316(m,l0,l3,l4)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v==0{c=d
goto b
}
x= *_i32(a,uint32(l0)+172)
y= *_i32(a,uint32(x)+4)
z= *_i32(a,uint32(l0)+600)
A=Fn16316(m,l0,y,z+4)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A==0{c=d
goto b
}
goto c
goto c
}
func Fn17150(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,l,b,f,n,o,p,q,g,h,r,s,i,j,t,u int32
var k,d,v,w,x,e int32
c=0
l=m.G0
b=l-16
m.G0=b
*_i32(a,uint32(b)+12)=c
*_i32(a,uint32(l0))=c
*_i32(a,uint32(b)+8)=c
f=1
if l1==c{e=f
goto c
}
n=Fn18072(m,l1,9420218)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n!=0{e=f
goto c
}
p=Fn17147(m,b+12,l1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
g= *_i32(a,uint32(b)+12)
h=0
if p==h{d=h
goto b
}
r=Fn17060(m,g,24126696,b+8)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
i= *_i32(a,uint32(b)+8)
if r==0{d=i
goto b
}
j=Fn17142(m,911,16,i)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(l0))=j
if j==0{goto d
}
k=0
*_i32(a,uint32(b)+8)=k
d=k
b:Fn17052(m,d)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn17094(m,g,24126696)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(l0))
e=base.B2i32(x!=0)
c:m.G0=b+16
return e
a:return 0
d:u= *_i32(a,uint32(b)+8)
d=u
goto b
}
func Fn17265(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,g,c,h,i,d,j,e,k,l,n,f int32
var o,p int64
b=Fn18827(m,8,9126314,111)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b!=0{goto b
}
f=0
c:return f
a:return 0
b:c=Fn18827(m,16,9124351,35)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if c!=0{goto d
}
e: *_i32(a,uint32(b))=c
if c==0{goto f
}
d=Fn18827(m,16,9126314,119)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(b)+4)=d
e= *_i32(a,uint32(b))
if d==0{goto g
}
o= *_i64(a,uint32(e)+8)
*_i64(a,uint32(d)+8)=o
p= *_i64(a,uint32(e))
*_i64(a,uint32(d))=p
*_i32(a,uint32(l0)+36)= -1
*_i64(a,uint32(l0)+20)=4294967297
*_i32(a,uint32(l0)+40)=b
n= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=n|4096
f=1
goto c
d: *_i32(a,uint32(c)+12)=l1
goto e
f:Fn18829(m,b,9126314,116)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return 0
g:Fn17401(m,e)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn18829(m,b,9126314,121)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return 0
}
func Fn17272(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,f,g,b,h,i,e,j,k,l,c int32
d=0
if l1==d{c=d
goto a
}
if l2<=0{c=d
goto a
}
f= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=f& -2049
*(*int32)(unsafe.Add(a,_consts[38]))=0
g= *_i32(a,uint32(l0)+36)
b=Fn14034(m,g,l1,l2)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
i= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=i& -16
e=1
if uint32(e)<uint32(b+e){goto c
}
j= *(*int32)(unsafe.Add(a,_consts[38]))
switch j-6{case 0,1,20,21,47,59:goto d
default:}
if b!=0{c= -1
goto a
}
l= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=l|2048
c=0
a:return c
b:return 0
c:return b
d:k= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=k|9
return b
}
func Fn17359(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,z,c,A,B,C,D,E,F,G,o,H,I,J,p,K int32
var L,N,O,P,Q,q,b,r,R,s,g,S,d,t,e,h int32
var i,u,v,T,U,j,k,l,w,V,W,n,X,Y,x,y int32
f=0
Fn17286(m,l4)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
c=Fn17288(m,l4)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if c==0{b=f
goto b
}
if l1==l2{goto g
}
D=Fn17381(m,c,l1,l2,l4)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D==0{b=f
goto b
}
h:if l0==l3{goto i
}
I=Fn17297(m,0,l0,c,l3,l4)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I==0{goto c
}
p=1
K= *_i32(a,uint32(l0)+12)
if K==0{b=p
goto b
}
L= *_i32(a,uint32(l3)+12)
if L!=0{goto j
}
P=Fn17348(m,l0,l0,l3)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
q=P
k:if q!=0{b=p
goto b
}
c:b=0
b:if l4!=0{goto l
}
d:return b
a:return 0
g:B=Fn17391(m,c,l1,l4)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!=0{goto h
}
b=f
goto b
i:Fn17928(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn17929(m,9132309,22,9000425)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
o=0
Fn17930(m,3,524550,o,o)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto c
j:N=Fn17351(m,l0,l0,l3)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
q=N
goto k
l:r= *_i32(a,uint32(l4)+36)
if r!=0{goto m
}
R= *_i32(a,uint32(l4)+24)
s=R-1
*_i32(a,uint32(l4)+24)=s
g= *_i32(a,uint32(l4)+32)
S= *_i32(a,uint32(l4)+20)
d= *_i32(a,uint32(S+s<<2))
if uint32(g)<=uint32(d){goto e
}
t= *_i32(a,uint32(l4)+12)
e=g-d
*_i32(a,uint32(l4)+12)=t-e
h=1
i=(t-h)&15
if e&h==0{j=e
k=i
goto f
}
u=1
v=e-u
if i!=0{j=v
k=i-u
goto f
}
T= *_i32(a,uint32(l4)+4)
U= *_i32(a,uint32(T)+320)
*_i32(a,uint32(l4)+4)=U
j=v
k=15
f:if g==d+h{goto e
}
l=k
w=j
n:if l==0{goto o
}
n=l-1
p:if n!=0{goto q
}
X= *_i32(a,uint32(l4)+4)
Y= *_i32(a,uint32(X)+320)
*_i32(a,uint32(l4)+4)=Y
x=15
r:y=w-2
if y!=0{l=x
w=y
goto n
}
e: *_i32(a,uint32(l4)+40)=0
*_i32(a,uint32(l4)+32)=d
goto d
m: *_i32(a,uint32(l4)+36)=r-1
goto d
o:V= *_i32(a,uint32(l4)+4)
W= *_i32(a,uint32(V)+320)
*_i32(a,uint32(l4)+4)=W
n=15
goto p
q:x=n-1
goto r
}
func Fn17385(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,s,t,u,v,f,w,x,y,z,g,h,A,i,c,d int32
var j,k,l,n,o,p,q,B,e,r,C int32
b=0
if l0!=l1{goto b
}
w= *_i32(a,uint32(l1)+4)
x=Fn17313(m,l0,w+1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x==0{goto c
}
z= *_i32(a,uint32(l1)+4)
g=z
d:h= *_i32(a,uint32(l0))
if g<=0{goto e
}
A= *_i32(a,uint32(l1))
i=b
c=A
d=h
j=b
f:k= *_i32(a,uint32(c))
l=1
*_i32(a,uint32(d))=i|k<<(uint(l)%32)
n=4
o=d+n
p=int32(uint32(k)>>31)
q=j+l
B= *_i32(a,uint32(l1)+4)
if q<B{i=p
c=c+n
d=o
j=q
goto f
}
e=p
r=o
g: *_i32(a,uint32(r))=e
C= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=C+e
return 1
b:s= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0)+12)=s
t= *_i32(a,uint32(l1)+4)
u=Fn17313(m,l0,t+1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u==0{goto h
}
f= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l0)+4)=f
g=f
goto d
a:return 0
h:return 0
c:return 0
e:e=b
r=h
goto g
}
func Fn17575(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,h,b,i,j,d,e,k,l,n,o,p,q,r,s,t int32
var u,f,v,g int32
c=Fn19435(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if c!=0{goto d
}
e:if c==0{goto b
}
b=Fn18826(m,12,9128498,193)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if b==0{goto b
}
j=Fn37997(m,l1)
a=m.M
d=j+1
e=Fn18826(m,d,9128498,196)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(b))=e
if e==0{goto c
}
if d!=0{goto f
}
g: *_i32(a,uint32(b)+8)=c
*_i32(a,uint32(b)+4)=0
l= *_i32(a,uint32(l0)+8)
n=Fn18714(m,l,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n!=0{goto c
}
p= *_i32(a,uint32(l0)+8)
q= *_i32(a,uint32(p)+56)
if q<=0{g=b
goto h
}
c:Fn19439(m,c)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(b))
Fn18829(m,s,9128498,211)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
f=b
i:Fn18829(m,f,9128498,212)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
g=0
h:return g
b:Fn19439(m,c)
a=m.M
u=m.ExcPending
if u==0{f=0
goto i
}
a:return 0
d: *_i32(a,uint32(c)+24)=11099
goto e
f:base.MemoryCopy(m,e,l1,d)
goto g
}
func Fn17726(m*base.Module,l0 int32){a:=m.M
var h,i,j,b,c,d,e,k,f,l,g,n,o,p,q,r int32
var s,t,u,v,w,x,y int32
h=m.G0
i=m.G4
if h-i<65536{goto e
}
j=m.G0
m.G0=j-32
if l0==0{goto b
}
b= *_i32(a,uint32(l0)+28)
c=1
*_i32(a,uint32(l0)+28)=b-c
if c<b{goto b
}
d= *_i32(a,uint32(l0))
if d==0{goto c
}
e= *_i32(a,uint32(d)+12)
if e==0{goto c
}
m.T0[e].(func(*base.Module,int32))(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
c:f= *_i32(a,uint32(l0)+8)
if f==0{goto d
}
l= *_i32(a,uint32(f))
g= *_i32(a,uint32(l)+184)
if g==0{goto d
}
m.T0[g].(func(*base.Module,int32))(m,l0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
d:Fn18789(m,8,l0,l0+36)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(l0)+8)
Fn17755(m,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(l0)+12)
Fn17756(m,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(l0)+16)
Fn17305(m,t)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(l0)+48)
Fn18829(m,v,9118823,94)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn18831(m,l0,56,9118823,96)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b:y=m.G0
m.G0=y+32
return
e:base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn17923(m*base.Module,l0 int32)int32{a:=m.M
var d,h,b,i,j,k,l,n,o,e,p,q,r,s,f,t int32
var g,u,c int32
d=0
h=m.G0
b=h-16
m.G0=b
i=Fn19032(m,28160892,11285)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
if l0<0{c=d
goto a
}
if i==0{c=d
goto a
}
k= *(*int32)(unsafe.Add(a,_consts[106]))
if k==0{c=d
goto a
}
*_i32(a,uint32(b)+8)=l0
l= *(*int32)(unsafe.Add(a,_consts[107]))
n= *_i32(a,uint32(l))
if n==1{goto d
}
c: *_i32(a,uint32(b)+8)=l0&8388607
q= *(*int32)(unsafe.Add(a,_consts[107]))
r= *_i32(a,uint32(q))
if base.B2i32(r==1)==0{c=d
goto a
}
s= *(*int32)(unsafe.Add(a,_consts[108]))
f=Fn18716(m,s,b+8)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
if f==0{c=d
goto a
}
g=f
e:u= *_i32(a,uint32(g)+4)
c=u
a:m.G0=b+16
return c
b:return 0
d:o= *(*int32)(unsafe.Add(a,_consts[108]))
e=Fn18716(m,o,b+8)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
if e!=0{g=e
goto e
}
goto c
goto c
}
func Fn17980(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,j,k,c,d,e,l,n,b,o,f,g,p,q,r,s int32
var t,h,u int32
i=m.G0
j=m.G4
if i-j<65536{goto d
}
k=m.G0
m.G0=k-32
c= *_i32(a,uint32(l0)+16)
if c!=0{goto e
}
f:if l1!=0{goto g
}
h:b= *_i32(a,uint32(l0)+20)
if b==0{goto b
}
o= *_i32(a,uint32(b)+16)
if o!=0{goto b
}
f= *_i32(a,uint32(b)+40)
g=1
*_i32(a,uint32(b)+40)=f-g
if g<f{goto b
}
p= *_i32(a,uint32(b)+28)
Fn18829(m,p,9121063,1011)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(b)+36)
Fn18963(m,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn18829(m,b,9121063,1014)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b:h=0
*_i32(a,uint32(l0))=h
*_i32(a,uint32(l0)+20)=h
u=m.G0
m.G0=u+32
return
d:base.Wasm_trap_unreachable()
for{}
e:d= *_i32(a,uint32(l0)+4)
if d==0{goto c
}
e= *_i32(a,uint32(d)+68)
if e==0{goto c
}
m.T0[e].(func(*base.Module,int32))(m,c)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
c: *_i32(a,uint32(l0)+16)=0
n= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=n|2
goto f
a:return
g: *_i32(a,uint32(l0)+4)=0
goto h
}
func Fn18027(m*base.Module,l0 int32)int32{a:=m.M
var h,i,j,c,k,d,e,l,b,n,f,g,o,p,q,r int32
var s,t int32
h=m.G0
i=m.G4
if h-i<65536{goto d
}
j=m.G0
m.G0=j-32
if l0==0{goto a
}
c= *_i32(a,uint32(l0))
if c==0{goto a
}
k= *_i32(a,uint32(c)+36)
if k==0{goto a
}
d= *_i32(a,uint32(l0)+144)
if d!=0{goto e
}
f:b= *_i32(a,uint32(l0)+148)
if b==0{goto b
}
n= *_i32(a,uint32(b)+20)
if n!=0{goto b
}
f= *_i32(a,uint32(b)+40)
g=1
*_i32(a,uint32(b)+40)=f-g
if g<f{goto b
}
o= *_i32(a,uint32(b)+28)
Fn18829(m,o,9133085,1569)
a=m.M
p=m.ExcPending
if p!=0{goto c
}
q= *_i32(a,uint32(b)+36)
Fn18963(m,q)
a=m.M
r=m.ExcPending
if r!=0{goto c
}
Fn18829(m,b,9133085,1572)
a=m.M
s=m.ExcPending
if s!=0{goto c
}
b:base.MemoryFill(m,l0,int32(0),int32(152))
*_i32(a,uint32(l0)+88)= -1
a:t=m.G0
m.G0=t+32
return 1
d:base.Wasm_trap_unreachable()
for{}
e:e= *_i32(a,uint32(c)+84)
if e!=0{goto g
}
h: *_i32(a,uint32(l0)+144)=0
goto f
g:m.T0[e].(func(*base.Module,int32))(m,d)
a=m.M
l=m.ExcPending
if l==0{goto h
}
c:return 0
}
func Fn18117(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,e,i,j,f,k,l,n,o,p,q,r,s,t,u,v int32
var w,c,g,d int32
var h int64
b=l0+28
if l1!=0{goto c
}
e=0
d:if e==0{goto e
}
l= *_i32(a,uint32(b))
if l==1{goto f
}
g:q= *_i32(a,uint32(b)+16)
r= *_i32(a,uint32(b)+20)
Fn18831(m,q,r,9131314,29)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(b)+20)=0
h=0
*_i64(a,uint32(b)+12)=h
*_i64(a,uint32(b)+4)=h
*_i32(a,uint32(b))=1
if l2!=0{goto h
}
v=Fn18826(m,1,9131314,44)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
c=v
i: *_i32(a,uint32(b)+4)=c
g=0
if c==g{d=g
goto b
}
*_i32(a,uint32(b)+8)=l2
d=1
b:return d
c:e=b
goto d
e:Fn17928(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn17929(m,9131314,38,8906030)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
f=0
Fn17930(m,15,786690,f,f)
a=m.M
k=m.ExcPending
if k==0{d=0
goto b
}
a:return 0
f:n= *_i32(a,uint32(b)+4)
o= *_i32(a,uint32(b)+8)
Fn18831(m,n,o,9131314,21)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto g
h:t=Fn18843(m,l1,l2,9131314,43)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
c=t
goto i
}
func Fn18239(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,j,b,k,c,l,n,o,d,e,p,f,g,q,r,h int32
var s,t,u int32
i= *_i32(a,uint32(l0)+92)
if i!=24179808{goto d
}
j= *_i32(a,uint32(l0)+100)
b=Fn18225(m,j)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if b==0{goto d
}
if l1&4!=0{goto f
}
r= *_i32(a,uint32(l0)+72)
*_i32(a,uint32(b)+72)=r
if l1&3!=0{goto b
}
c:h=84
s=Fn18787(m,7,b+h,l0+h)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s==0{goto b
}
return b
d:return 0
a:return 0
b:Fn18226(m,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto d
f:c=8
l=Fn18677(m,b+c,l0+c)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l==0{goto b
}
o= *_i32(a,uint32(l0)+72)
*_i32(a,uint32(b)+72)=o
if l1&2==0{goto e
}
d= *_i32(a,uint32(l0)+64)
if d==0{goto e
}
e=Fn17311(m,d)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(b)+64)=e
if e==0{goto b
}
e:if l1&1==0{goto c
}
f= *_i32(a,uint32(l0)+68)
if f==0{goto c
}
g=Fn17311(m,f)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(b)+68)=g
if g==0{goto b
}
goto c
goto c
}
func Fn18257(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var i,b,j,k,l,c,n,d,o,g,h,p,q,r,s,t int32
var u,v,w,x,y,f,z,A,B,C,D,e int32
i=m.G0
b=i-16
m.G0=b
if l2==0{goto d
}
l= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(b)+12)=l
c=0
n= *_i32(a,uint32(l2))
d=Fn18215(m,c,b+12,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if d!=0{goto e
}
A=Fn17213(m,l0,9843598)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A<=0{goto f
}
C=Fn19526(m,l0,l2,l3)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
e=C
b:m.G0=b+16
return e
d:j=Fn17213(m,l0,9843598)
a=m.M
k=m.ExcPending
if k==0{e=base.B2i32(0<j)
goto b
}
a:return 0
e:g=b+8
h=b+4
if g!=0{goto g
}
h:if h!=0{goto i
}
j:r=Fn17210(m,l0,9843598,1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r!=1{f=c
goto c
}
t= *_i32(a,uint32(b)+8)
u=Fn18163(m,l0,9717936,t,l3)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u==0{f=c
goto c
}
w= *_i32(a,uint32(b)+4)
x=Fn18163(m,l0,9717930,w,l3)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
f=base.B2i32(x!=0)
c:Fn18214(m,d)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
e=f
goto b
g:p= *_i32(a,uint32(d))
*_i32(a,uint32(g))=p
goto h
i:q= *_i32(a,uint32(d)+4)
*_i32(a,uint32(h))=q
goto j
f:e=c
goto b
}
func Fn18341(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var ah,d,ai,aj,ak,al,am,an,ao,ap,b,p,aq,ar,k,i int32
var l,as,q,at,r,s,e,au,f,t,u,v,w,x,y,z int32
var A,B,C,D,E,c,F,av,aw,n,j,o,ax,G,ay,H int32
var I,g,az,h,J,K,L,N,O,P,Q,R,S,T,U,V int32
var aA,aB,aC,aD,aE,aF,W int32
var X,aG,Y,aH,Z,aa,ab,ac,aI,ad,aJ,ae,af,ag int64
ah=m.G0
d=ah-384
m.G0=d
ai=Fn18339(m,l0,d+320,57,l2,l3)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai!=0{goto b
}
W=0
c:m.G0=d+384
return base.B2i32(W== -1)
a:return 0
b:ak=int32(*_u8(a,uint32(d)+320))
al=ak&252
*_u8(a,uint32(d)+320)=uint8(al)
am=int32(*_u8(a,uint32(d)+375))
an=am|128
*_u8(a,uint32(d)+375)=uint8(an)
ao=0
*_u8(a,uint32(d)+376)=uint8(ao)
Fn18328(m,d+256,d+320,57)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
b=d+256
p=0
aq=m.G0
ar= *_i32(a,uint32(b))
k=p-ar&1
*_i32(a,uint32(aq-16)+12)=k
i=p
X=0
d:l=b+i
as= *_i32(a,uint32(i)+uint32(_consts[109]))
aG=int64(*_u32(a,uint32(l)))
Y=base.I64_extend_i32_u(as&k)+(X+aG)
*_u32(a,uint32(l))=uint32(Y)
q=l+4
at= *_i32(a,uint32(i)+uint32(_consts[110]))
aH=int64(*_u32(a,uint32(q)))
Z=32
aa=base.I64_extend_i32_u(at&k)+(aH+int64(uint64(Y)>>(uint(Z)%64)))
*_u32(a,uint32(q))=uint32(aa)
ab=int64(uint64(aa)>>(uint(Z)%64))
r=i+8
if r!=56{i=r
X=ab
goto d
}
s= *_i32(a,uint32(b)+4)
e=31
au= *_i32(a,uint32(b))
f=1
*_i32(a,uint32(b))=s<<(uint(e)%32)|int32(uint32(au)>>(uint(f)%32))
t= *_i32(a,uint32(b)+12)
u= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=t<<(uint(e)%32)|int32(uint32(u)>>(uint(f)%32))
*_i32(a,uint32(b)+4)=u<<(uint(e)%32)|int32(uint32(s)>>(uint(f)%32))
v= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+12)=v<<(uint(e)%32)|int32(uint32(t)>>(uint(f)%32))
w= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+16)=w<<(uint(e)%32)|int32(uint32(v)>>(uint(f)%32))
x= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+20)=x<<(uint(e)%32)|int32(uint32(w)>>(uint(f)%32))
y= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+24)=y<<(uint(e)%32)|int32(uint32(x)>>(uint(f)%32))
z= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+28)=z<<(uint(e)%32)|int32(uint32(y)>>(uint(f)%32))
A= *_i32(a,uint32(b)+36)
*_i32(a,uint32(b)+32)=A<<(uint(e)%32)|int32(uint32(z)>>(uint(f)%32))
B= *_i32(a,uint32(b)+40)
*_i32(a,uint32(b)+36)=B<<(uint(e)%32)|int32(uint32(A)>>(uint(f)%32))
C= *_i32(a,uint32(b)+44)
*_i32(a,uint32(b)+40)=C<<(uint(e)%32)|int32(uint32(B)>>(uint(f)%32))
D= *_i32(a,uint32(b)+48)
*_i32(a,uint32(b)+44)=D<<(uint(e)%32)|int32(uint32(C)>>(uint(f)%32))
E= *_i32(a,uint32(b)+52)
*_i32(a,uint32(b)+52)=base.I32_wrap_i64(ab)<<(uint(e)%32)|int32(uint32(E)>>(uint(f)%32))
*_i32(a,uint32(b)+48)=E<<(uint(e)%32)|int32(uint32(D)>>(uint(f)%32))
c=d+256
F=0
av=m.G0
aw= *_i32(a,uint32(c))
n=F-aw&1
*_i32(a,uint32(av-16)+12)=n
j=F
ac=0
e:o=c+j
ax= *_i32(a,uint32(j)+uint32(_consts[109]))
aI=int64(*_u32(a,uint32(o)))
ad=base.I64_extend_i32_u(ax&n)+(ac+aI)
*_u32(a,uint32(o))=uint32(ad)
G=o+4
ay= *_i32(a,uint32(j)+uint32(_consts[110]))
aJ=int64(*_u32(a,uint32(G)))
ae=32
af=base.I64_extend_i32_u(ay&n)+(aJ+int64(uint64(ad)>>(uint(ae)%64)))
*_u32(a,uint32(G))=uint32(af)
ag=int64(uint64(af)>>(uint(ae)%64))
H=j+8
if H!=56{j=H
ac=ag
goto e
}
I= *_i32(a,uint32(c)+4)
g=31
az= *_i32(a,uint32(c))
h=1
*_i32(a,uint32(c))=I<<(uint(g)%32)|int32(uint32(az)>>(uint(h)%32))
J= *_i32(a,uint32(c)+12)
K= *_i32(a,uint32(c)+8)
*_i32(a,uint32(c)+8)=J<<(uint(g)%32)|int32(uint32(K)>>(uint(h)%32))
*_i32(a,uint32(c)+4)=K<<(uint(g)%32)|int32(uint32(I)>>(uint(h)%32))
L= *_i32(a,uint32(c)+16)
*_i32(a,uint32(c)+12)=L<<(uint(g)%32)|int32(uint32(J)>>(uint(h)%32))
N= *_i32(a,uint32(c)+20)
*_i32(a,uint32(c)+16)=N<<(uint(g)%32)|int32(uint32(L)>>(uint(h)%32))
O= *_i32(a,uint32(c)+24)
*_i32(a,uint32(c)+20)=O<<(uint(g)%32)|int32(uint32(N)>>(uint(h)%32))
P= *_i32(a,uint32(c)+28)
*_i32(a,uint32(c)+24)=P<<(uint(g)%32)|int32(uint32(O)>>(uint(h)%32))
Q= *_i32(a,uint32(c)+32)
*_i32(a,uint32(c)+28)=Q<<(uint(g)%32)|int32(uint32(P)>>(uint(h)%32))
R= *_i32(a,uint32(c)+36)
*_i32(a,uint32(c)+32)=R<<(uint(g)%32)|int32(uint32(Q)>>(uint(h)%32))
S= *_i32(a,uint32(c)+40)
*_i32(a,uint32(c)+36)=S<<(uint(g)%32)|int32(uint32(R)>>(uint(h)%32))
T= *_i32(a,uint32(c)+44)
*_i32(a,uint32(c)+40)=T<<(uint(g)%32)|int32(uint32(S)>>(uint(h)%32))
U= *_i32(a,uint32(c)+48)
*_i32(a,uint32(c)+44)=U<<(uint(g)%32)|int32(uint32(T)>>(uint(h)%32))
V= *_i32(a,uint32(c)+52)
*_i32(a,uint32(c)+52)=base.I32_wrap_i64(ag)<<(uint(g)%32)|int32(uint32(V)>>(uint(h)%32))
*_i32(a,uint32(c)+48)=V<<(uint(g)%32)|int32(uint32(U)>>(uint(h)%32))
aA= *(*int32)(unsafe.Add(a,_consts[111]))
Fn18331(m,d,aA,d+256)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
Fn18333(m,l1,d)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
Fn18327(m,d+256)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
Fn18334(m,d)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
Fn18832(m,d+320,57)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
W= -1
goto c
}
func Fn18663(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var t,d,u,v,aV,X,aW,w,k,Y,Z,aa,x,ab,ac,y int32
var z,ad,ae,A,B,af,C,D,ag,E,F,ah,ai,aj,ak,al int32
var am,an,ao,aX,G,ap,aq,H,ar,I,J,as,K,L,at,N int32
var O,au,av,P,aw,ax,ay,l,az,e,b,aY,aZ,a0,f,aA int32
var aB,Q,n,a1,g,aC,aD,aE,a2,a3,R,S,aF,aG,aH,aI int32
var aJ,o,p,a4,c,a5,a6,a7,a8,aK,aL,T,q,a9,h,aM int32
var aN,aO,ba,bb,U,V,aP,aQ,aR,aS,aT,r,s,aU,i,j int32
var bc,W int32
t=0
d= *_i32(a,uint32(l1)+4)
u= *_i32(a,uint32(d)+4)
v=u-1
aV=int32(*_u8(a,uint32(d)+16))
if aV&4!=0{goto m
}
if u==0{goto n
}
aX= *_i32(a,uint32(d))
G= *_i32(a,uint32(aX+v<<2))
ap=0
aq=16
H=int32(uint32(G)>>(uint(aq)%32))
if H!=0{goto o
}
ar=ap
p:if H!=0{goto q
}
I=G
r:J=int32(uint32(I)>>8)
if J!=0{goto s
}
as=0
t:if J!=0{goto u
}
K=I
v:L=int32(uint32(K)>>4)
if L!=0{goto w
}
at=0
x:if L!=0{goto y
}
N=K
z:O=int32(uint32(N)>>2)
if O!=0{goto A
}
au=0
B:if O!=0{goto C
}
av=N
D:P=v<<5|base.B2i32(G!=ap)|ar|as|at|au+base.B2i32(1<uint32(av))
g:if l3==0{goto h
}
if l2!=0{goto E
}
aw= *_i32(a,uint32(l1)+52)
ax=l3<<1
if aw!=0{goto F
}
ay=ax
G:l=ay
az=ax
H:e=0
if l<az{W=e
goto i
}
if P<l{W=e
goto i
}
b=Fn17308(m)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if b==0{goto h
}
aZ=Fn17387(m,b,24142280,l)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if aZ==0{i=e
j=b
goto b
}
f= *_i32(a,uint32(l1)+4)
if f!=0{goto I
}
aA=0
J:if aA==0{goto K
}
Q= *_i32(a,uint32(b)+12)
if Q!=0{goto L
}
n=1
M:a1= *_i32(a,uint32(f)+12)
if Q!=a1{o=n
goto c
}
g= *_i32(a,uint32(b)+4)
aC= *_i32(a,uint32(f)+4)
if aC<g{o=n
goto c
}
if Q!=0{goto N
}
aD= -1
O:if g<aC{goto j
}
if g<=0{goto P
}
aE=g<<2-4
a2= *_i32(a,uint32(b))
a3= *_i32(a,uint32(f))
R=aE+a2
S=a3+aE
aF=g+1
Q:aG= *_i32(a,uint32(R))
aH= *_i32(a,uint32(S))
if uint32(aH)<uint32(aG){o=n
goto c
}
if uint32(aG)<uint32(aH){goto j
}
aI=4
aJ=aF-1
if 2<=aJ{R=R-aI
S=S-aI
aF=aJ
goto Q
}
p=0
e:if 0<p{goto R
}
c=b
k:a5=Fn17649(m,l4,b,l0)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if a5==0{i=e
j=b
goto b
}
a7=Fn17397(m,l4,1)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if a7==0{i=e
j=b
goto b
}
if c!=0{goto S
}
aK=0
T:if aK==0{goto U
}
T= *_i32(a,uint32(l4)+12)
if T!=0{goto V
}
q=1
W:a9= *_i32(a,uint32(c)+12)
if T!=a9{r=q
goto d
}
h= *_i32(a,uint32(l4)+4)
aM= *_i32(a,uint32(c)+4)
if aM<h{r=q
goto d
}
if T!=0{goto X
}
aN= -1
Y:if h<aM{goto l
}
if h<=0{goto Z
}
aO=h<<2-4
ba= *_i32(a,uint32(l4))
bb= *_i32(a,uint32(c))
U=aO+ba
V=bb+aO
aP=h+1
aa:aQ= *_i32(a,uint32(U))
aR= *_i32(a,uint32(V))
if uint32(aR)<uint32(aQ){r=q
goto d
}
if uint32(aQ)<uint32(aR){goto l
}
aS=4
aT=aP-1
if 2<=aT{U=U-aS
V=V-aS
aP=aT
goto aa
}
s=0
f:if 0<=s{goto k
}
i=1
j=b
b:Fn17307(m,j)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
W=i
i:return W
m:X= *_i32(a,uint32(d)+8)
if 0<X{goto ab
}
an=t
ac:if u!=0{goto ad
}
ao=0
ae:P=ao
goto g
ab:aW= *_i32(a,uint32(d))
w=aW
k=v
Y=t
Z=X
aa=t
af:if k!=0{goto ag
}
x= -1
ah:ab=0
ac=16
y= *_i32(a,uint32(w))
z=int32(uint32(y)>>(uint(ac)%32))
if z!=0{goto ai
}
ad=ab
aj:ae=0
if z!=0{goto ak
}
A=y
al:B=int32(uint32(A)>>8)
if B!=0{goto am
}
af=ae
an:if B!=0{goto ao
}
C=A
ap:D=int32(uint32(C)>>4)
if D!=0{goto aq
}
ag=0
ar:if D!=0{goto as
}
E=C
at:F=int32(uint32(E)>>2)
if F!=0{goto au
}
ah=0
av:if F!=0{goto aw
}
ai=E
ax:if k!=0{goto ay
}
aj=ad|base.B2i32(y!=ae)|af|ag|ah+base.B2i32(1<uint32(ai))
az:ak=(x^-1)&32+Y+aj
al=1
am=Z-al
if am!=0{w=w+4
k=k-al
Y=ak
Z=am
aa=x
goto af
}
an=ak
goto ac
ag:x=aa
goto ah
ai:ad=ac
goto aj
ak:A=z
goto al
am:af=8
goto an
ao:C=B
goto ap
aq:ag=4
goto ar
as:E=D
goto at
au:ah=2
goto av
aw:ai=F
goto ax
ay:aj=ab
goto az
ad:ao=an
goto ae
n:P=0
goto g
o:ar=aq
goto p
q:I=H
goto r
s:as=8
goto t
u:K=J
goto v
w:at=4
goto x
y:N=L
goto z
A:au=2
goto B
C:av=O
goto D
h:aU=0
i=aU
j=aU
goto b
E:l=l2
az=l3<<1
goto H
F:ay=aw
goto G
a:return 0
I:aA=b
goto J
K:if b!=0{goto aA
}
aB=base.B2i32(f!=0)
aB:p=aB
goto e
aA:aB= -1
goto aB
L:n= -1
goto M
c:p=o
goto e
N:aD=1
goto O
j:o=aD
goto c
P:p=0
goto e
R:a4= *_i32(a,uint32(l1)+4)
c=a4
goto k
S:aK=l4
goto T
U:if l4!=0{goto aC
}
aL=base.B2i32(c!=0)
aD:s=aL
goto f
aC:aL= -1
goto aD
V:q= -1
goto W
d:s=r
goto f
X:aN=1
goto Y
l:r=aN
goto d
Z:s=0
goto f
}
func Fn18837(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,k,z,f,b,A,B,g,l,C,h,n,D,i,c,o int32
var E,F,p,q,r,G,s,t,d,u,v,w,e,x,y,H int32
var I,J int32
_,_,_=D,E,I
if l1!=0{goto d
}
j=0
e:if j==0{goto f
}
*(*int32)(unsafe.Add(a,_consts[38]))=0
k= *_i32(a,uint32(l0))
if k!=0{goto g
}
f=base.I32_wrap_i64(base.I64_extend_i32_u(int32(1))*base.I64_extend_i32_u(int32(4104)))
b=Fn38022(m,f)
a=m.M
if b==0{goto a
}
A=int32(*_u8(a,uint32(b-4)))
if A&3==0{goto a
}
if f==0{goto a
}
base.MemoryFill(m,b,int32(0),f)
a: *_i32(a,uint32(l0))=b
if b==0{goto h
}
B=m.G0
g=B-16
m.G0=g
l=Fn14097(m,l1,g+12,28254700,28254704,1)
a=m.M
if l== -1{goto i
}
C= *(*int32)(unsafe.Add(a,_consts[112]))
h=Fn37757(m,l,C,67117060)
a=m.M
if h== -1{i=0
goto b
}
n=Fn14072(m,h)
a=m.M
if n!=0{i=n
goto b
}
D=Fn14042(m,h)
a=m.M
i=0
b:c=i
j:m.G0=g+16
o= *_i32(a,uint32(l0))
*_i32(a,uint32(o))=c
if c!=0{q=c
goto c
}
E=28254668
F= *(*int32)(unsafe.Add(a,_consts[38]))
Fn38023(m,o)
a=m.M
*(*int32)(unsafe.Add(a,_consts[38]))=F
p=0
*_i32(a,uint32(l0))=p
return p
d:j=l0
goto e
f: *(*int32)(unsafe.Add(a,_consts[38]))=28
return 0
c:r=Fn37726(m,q)
a=m.M
if r==0{goto k
}
G= *_i32(a,uint32(l0))
s=G+4
t=r+9
d=0
l:u=s+d
v=t+d
w=int32(*_u8(a,uint32(v)))
if w==0{goto m
}
*_u8(a,uint32(u))=uint8(w)
e=d+1
if 4096!=e{d=e
goto l
}
x=s+e
y=t+e
n:H=0
*_u8(a,uint32(x))=uint8(H)
I=Fn37997(m,y)
a=m.M
J= *_i32(a,uint32(l0))
return J+4
g:z= *_i32(a,uint32(k))
q=z
goto c
h: *(*int32)(unsafe.Add(a,_consts[38]))=48
return 0
i: *(*int32)(unsafe.Add(a,_consts[38]))=44
c=0
goto j
k:return 0
m:x=u
y=v
goto n
}
func Fn18849(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,j,b,g,k,l,h,n,f,c,o,p,q,i,r,s int32
var t,u,d int32
e=0
j=m.G0
b=j-16
m.G0=b
g=Fn37997(m,l0)
a=m.M
if uint32(g)<=1{goto d
}
f=int32(uint32(g)>>1)
c=Fn18826(m,f,9123885,274)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if c==0{d=e
goto b
}
if l1==0{goto e
}
i=0
*_i32(a,uint32(l1))=i
*_i32(a,uint32(b)+12)=i
r=Fn18848(m,c,f,b+12,l0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r==0{goto c
}
t= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l1))=t
d=c
b:m.G0=b+16
return d
d:Fn17928(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn17929(m,9123885,270,8693634)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
h=0
Fn17930(m,15,121,h,h)
a=m.M
n=m.ExcPending
if n==0{d=e
goto b
}
a:return 0
c:Fn18829(m,c,9123885,285)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
d=e
goto b
e:p=Fn18848(m,c,f,b+12,l0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p==0{goto c
}
d=c
goto b
}
func Fn19003(m*base.Module,l0 int32){a:=m.M
var s,t,u,v,d,w,x,y,j,z,A,B,k,C,h,b int32
var i,f,D,E,F,e,G,c,g,H,l,n,o,p,q,I int32
var J,r,K int32
s=m.G0
t=m.G4
if s-t<65536{goto f
}
u=m.G0
m.G0=u-32
v= *_i32(a,uint32(l0)+40)
d=Fn18739(m,v,1)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if d==0{goto g
}
A= *_i32(a,uint32(d)+16)
B= *_i32(a,uint32(A))
if B==1{goto h
}
d:K=m.G0
m.G0=K+32
return
f:base.Wasm_trap_unreachable()
for{}
a:return
g:Fn17928(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn17929(m,9131519,335,8912418)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
j=0
Fn17930(m,15,786691,j,j)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto d
h:k= *_i32(a,uint32(d)+8)
if k==0{goto i
}
C= *_i32(a,uint32(k))
h=C
j:if h<=0{goto e
}
b=0
k:i= *_i32(a,uint32(d)+8)
f=0
if i==f{e=f
goto b
}
if b<0{e=f
goto b
}
D= *_i32(a,uint32(i))
if D<=b{e=f
goto b
}
E= *_i32(a,uint32(i)+4)
F= *_i32(a,uint32(E+b<<2))
e=F
b:G= *_i32(a,uint32(e))
if l0==G{goto l
}
r=b+1
if h!=r{b=r
goto k
}
e:goto d
i:h= -1
goto j
l:c= *_i32(a,uint32(d)+8)
if c==0{goto c
}
if b<0{goto c
}
g= *_i32(a,uint32(c))
if g<=b{goto c
}
H= *_i32(a,uint32(c)+4)
l=H+b<<2
if g-1!=b{goto m
}
p=g
q=b
n: *_i32(a,uint32(c))=q
I= *_i32(a,uint32(c)+8)
*_i32(a,uint32(c)+8)=base.B2i32(I!=0)|base.B2i32(p<3)
c:Fn18829(m,e,9131519,2230)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto e
m:n=(g+(b^ -1))<<2
if n!=0{goto o
}
p:o= *_i32(a,uint32(c))
p=o
q=o-1
goto n
o:base.MemoryCopy(m,l,l+4,n)
goto p
}
func Fn19264(m*base.Module,l0 int32){a:=m.M
var j,k,l,b,d,e,f,n,o,p,q,g,c,h,i,r int32
var s,t,u,v,w,x int32
j=m.G0
k=m.G4
if j-k<65536{goto d
}
l=m.G0
m.G0=l-32
if l0==0{goto b
}
b=l0
e:d= *_i32(a,uint32(b)+12)
e=1
*_i32(a,uint32(b)+12)=d-e
if e<d{goto b
}
f= *_i32(a,uint32(b)+8)
n= *_i32(a,uint32(b)+4)
o= *_i32(a,uint32(b))
p= *_i32(a,uint32(o)+28)
m.T0[p].(func(*base.Module,int32))(m,n)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
g=0
*_i32(a,uint32(b)+4)=g
c= *_i32(a,uint32(b))
if c==g{goto c
}
h= *_i32(a,uint32(c)+16)
i=1
*_i32(a,uint32(c)+16)=h-i
if i<h{goto c
}
r= *_i32(a,uint32(c)+8)
Fn18829(m,r,9132492,73)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(c))
Fn18963(m,t)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn18829(m,c,9132492,76)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c:Fn18829(m,b,9132492,399)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if f!=0{b=f
goto e
}
b:x=m.G0
m.G0=x+32
return
d:base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn19727(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var a,i,d,j,e,g,f,h,k,l,c int32
a= *(*int32)(unsafe.Add(b,uint32(l1)+132))
if a&4==0{goto c
}
i=int32(*(*uint8)(unsafe.Add(b,uint32(l1)+140)))
if i&2==0{return 0
}
c:d=a&2
if l2!=0{goto d
}
if d==0{goto b
}
k=int32(*(*uint8)(unsafe.Add(b,uint32(l1)+136)))
if k&136!=0{goto b
}
return 0
a:return c
d:if d==0{goto e
}
j=int32(*(*uint8)(unsafe.Add(b,uint32(l1)+136)))
if j&4==0{return 0
}
e:e=1
if a&e!=0{goto f
}
g=8256
if a&g==g{c=e
goto a
}
if d!=0{c=e
goto a
}
f=0
if a&8==f{c=f
goto a
}
h= *(*int32)(unsafe.Add(b,uint32(l1)+144))
if h&7==0{c=f
goto a
}
return int32(uint32(h)>>2)&1
f:return int32(uint32(a)>>4)&1
b:if a&8==0{goto g
}
l=int32(*(*uint8)(unsafe.Add(b,uint32(l1)+144)))
if l&128==0{return 0
}
g:c=1
goto a
}
func Fn19728(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var a,i,f,j,d,g,e,h,k,l,c int32
a= *(*int32)(unsafe.Add(b,uint32(l1)+132))
if a&4==0{goto c
}
i=int32(*(*uint8)(unsafe.Add(b,uint32(l1)+140)))
if i&17==0{return 0
}
c:if l2!=0{goto d
}
if a&8==0{goto b
}
k=int32(*(*uint8)(unsafe.Add(b,uint32(l1)+144)))
if k&64!=0{goto b
}
return 0
a:return c
d:f=a&2
if f==0{goto e
}
j=int32(*(*uint8)(unsafe.Add(b,uint32(l1)+136)))
if j&4==0{return 0
}
e:d=1
if a&d!=0{goto f
}
g=8256
if a&g==g{c=d
goto a
}
if f!=0{c=d
goto a
}
e=0
if a&8==e{c=e
goto a
}
h= *(*int32)(unsafe.Add(b,uint32(l1)+144))
if h&7==0{c=e
goto a
}
return int32(uint32(h)>>2)&1
f:return int32(uint32(a)>>4)&1
b:if a&2==0{goto g
}
l=int32(*(*uint8)(unsafe.Add(b,uint32(l1)+136)))
if l&168==0{return 0
}
g:c=1
goto a
}
func Fn20075(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,g,b,f,h,i,j,k,l,n,o,c,d int32
e=0
g=m.G0
b=g-32
m.G0=b
if base.I32_popcnt(l1)!=1{goto e
}
switch base.I32_ctz(l1)-4{case 0,10:goto f
case 1,11:c=e
goto b
case 2,6,9:f=e
goto c
default:case 5,8:goto g
}
e:Fn17928(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn17929(m,9128095,54,8518219)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(b))=l1
Fn17930(m,57,786691,9104948,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
d=0
d:m.G0=b+32
return d
b: *_i32(a,uint32(l2))=c
d=1
goto d
f:c=1
goto b
c:h= *_i32(a,uint32(l0)+88)
if h&61440!=4096{c=f
goto b
}
Fn17928(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn17929(m,9128095,47,8518219)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(b)+16)=l1
Fn17930(m,57,178,9104956,b+16)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
d=0
goto d
g:f=1
goto c
a:return 0
}
func Fn20183(m*base.Module,l0 int32)int32{a:=m.M
var h,i,j,k,b,l,c,d,n,e,o,p,q,r,s,t int32
var f,u,v,w,g,x int32
h=m.G0
i=m.G4
if h-i<65536{goto c
}
j=m.G0
m.G0=j-32
k= *_i32(a,uint32(l0)+4)
if k==0{goto b
}
b=Fn18843(m,l0,416,9120663,68)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if b==0{goto b
}
c=0
*_i32(a,uint32(b)+8)=c
*_i32(a,uint32(b))=c
d= *_i32(a,uint32(l0)+8)
if d!=0{goto d
}
e:p= *_i32(a,uint32(l0)+4)
q= *_i32(a,uint32(p)+8)
r=m.T0[q].(func(*base.Module,int32,int32)int32)(m,b,l0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r!=0{goto f
}
t= *_i32(a,uint32(b)+8)
f=t
g:u= *_i32(a,uint32(b)+20)
Fn18831(m,f,u,9120663,86)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn18829(m,b,9120663,87)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
b:g=0
h:x=m.G0
m.G0=x+32
return g
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:n= *_i32(a,uint32(b)+20)
e=Fn18843(m,d,(n+15)&-16,9120663,76)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(b)+8)=e
if e==0{f=0
goto g
}
goto e
f:g=b
goto h
}
func Fn20226(m*base.Module,l0 int32)int32{a:=m.M
var b,l,f,g,d,c,h,n,o,e,p,i,q,j,r,k int32
var s int32
b=Fn18826(m,848,9134324,339)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if b!=0{goto c
}
d:return 0
a:return 0
c:base.MemoryCopy(m,b,l0,int32(848))
f=b+376
g=624
d=b+g
c=l0+g
base.MemoryCopy(m,d,c,int32(152))
h=b+128
if h!=0{goto e
}
f:if f!=0{goto g
}
h:n= *_i32(a,uint32(c)+64)
if n==0{goto b
}
o= *_i32(a,uint32(c)+24)
e=Fn18720(m,o,16,9134719,203)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(d)+64)=e
i=0
if e==i{k=i
goto i
}
q= *_i32(a,uint32(c)+20)
j=q<<4+16
if j==0{goto b
}
r= *_i32(a,uint32(c)+64)
base.MemoryCopy(m,e,r,j)
b:k=1
i:if k!=0{goto j
}
Fn18829(m,b,9134324,344)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto d
e: *_i32(a,uint32(d)+8)=h
goto f
g: *_i32(a,uint32(d)+12)=f
goto h
j:return b
}
func Fn20303(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var b,d,e,f,k,l,g,n,h,i,o,j,p,q,c int32
b=0
d= *_i32(a,uint32(l0)+624)
if d==b{c=b
goto a
}
e= *_i32(a,uint32(l0)+628)
if e==0{c=b
goto a
}
if uint32(l5)<16{c=b
goto a
}
if l4==0{c=b
goto a
}
if l1==0{c=b
goto a
}
f=int32(*_u8(a,uint32(l0)+80))
if f&4==0{c=b
goto a
}
if 16777217<=uint32(l5){goto d
}
h=l0+32
i= *_i32(a,uint32(l0)+640)
if i!=0{goto e
}
j=1
p=Fn20297(m,l0+624,h,l4,l1,l5,int32(uint32(f)>>(uint(j)%32))&j)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
if p!=0{c=b
goto a
}
c: *_i32(a,uint32(l2))=l5
c=1
a:return c
d:Fn17928(m)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
Fn17929(m,9122595,201,8666991)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
g=0
Fn17930(m,57,148,g,g)
a=m.M
n=m.ExcPending
if n==0{return 0
}
b:return 0
e:m.T0[i].(func(*base.Module,int32,int32,int32,int32,int32,int32))(m,l4,l1,l5,d,e,h)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
goto c
goto c
}
func Fn20413(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var g,ac,ad,f,B,C,ae,D,af,E,ag,ba,bb,bc,bd,be int32
var ah,d,ai,aj,ak,al,am,an,ao,ap,h,F,G,aq,i,j int32
var ar,H,I,as,J,at,K,au,av,aw,k,l,n,ax,L,N int32
var ay,O,az,P,aA,bf,bg,bh,bi,bj,aB,e,aC,aD,aE,aF int32
var aG,aH,aI,aJ,o,Q,R,aK,p,q,aL,S,T,aM,U,aN int32
var V,aO,aP,aQ,aR int32
var aS,W,aT,X,r,bk,bl,bm,aU,b,aV,aW,Y,s,t,u int64
var v,aX,aY,aZ,a0,a1,Z,a2,aa,w,bn,bo,bp,a3,c,a4 int64
var a5,ab,x,y,z,A,a6,a7,a8,a9 int64
g= *_i32(a,uint32(l0)+224)
if g!=0{goto a
}
k=l1
l=l2
b:n=l&15
if 16<=uint32(l){goto c
}
aR=k
d:if n==0{*_i32(a,uint32(l0)+224)=0
return
}
if n!=0{goto e
}
f: *_i32(a,uint32(l0)+224)=n
return
g:if l2!=0{goto h
}
i: *_i32(a,uint32(l0)+224)=l2+g
return
a:ac=l0+208
ad=ac+g
f=16-g
if uint32(l2)<uint32(f){goto g
}
if f!=0{goto j
}
k:B= *_i32(a,uint32(l0)+24)
C=2
ae=int32(uint32(B)>>(uint(C)%32))+B
D= *_i32(a,uint32(l0)+28)
af=int32(uint32(D)>>(uint(C)%32))+D
aS=base.I64_extend_i32_u(af)
E= *_i32(a,uint32(l0)+32)
ag=int32(uint32(E)>>(uint(C)%32))+E
W=base.I64_extend_i32_u(ag)
ba= *_i32(a,uint32(l0)+16)
bb= *_i32(a,uint32(l0)+12)
bc= *_i32(a,uint32(l0)+8)
bd= *_i32(a,uint32(l0)+4)
be= *_i32(a,uint32(l0))
aT=base.I64_extend_i32_u(D)
X=base.I64_extend_i32_u(B)
ah= *_i32(a,uint32(l0)+20)
r=base.I64_extend_i32_u(ah)
d=ac
ai=16
aj=bb
ak=ba
al=be
am=bc
an=bd
l:bk=int64(*_u32(a,uint32(d+12)))
bl=int64(*_u32(a,uint32(d+8)))
ao= *_i32(a,uint32(d))
ap=ao+al
bm=int64(*_u32(a,uint32(d+4)))
aU=base.I64_extend_i32_u(base.B2i32(uint32(ap)<uint32(ao)))+(bm+base.I64_extend_i32_u(an))
b=32
aV=bl+base.I64_extend_i32_u(am)+int64(uint64(aU)>>(uint(b)%64))
aW=bk+base.I64_extend_i32_u(aj)+int64(uint64(aV)>>(uint(b)%64))
h=1+ak+base.I32_wrap_i64(int64(uint64(aW)>>(uint(b)%64)))
Y=4294967295
s=aU&Y
t=base.I64_extend_i32_u(ap)
u=aV&Y
v=aW&Y
aX=s*W+t*r+u*aS+v*base.I64_extend_i32_u(ae)
aY=base.I64_extend_i32_u(h*ae)+(s*r+t*X+u*W+v*aS+int64(uint64(aX)>>(uint(b)%64)))
aZ=base.I64_extend_i32_u(h*af)+(s*X+t*aT+u*r+v*W)+int64(uint64(aY)>>(uint(b)%64))
a0=base.I64_extend_i32_u(h*ag)+(s*aT+t*base.I64_extend_i32_u(E)+u*X+v*r)+int64(uint64(aZ)>>(uint(b)%64))
F=h*ah+base.I32_wrap_i64(int64(uint64(a0)>>(uint(b)%64)))
G=int32(uint32(F)>>2)+F&-4
aq=base.I32_wrap_i64(aX)
i=G+aq
j=31
ar=base.I32_wrap_i64(aY)
H=int32(uint32(i^G|(G^aq)^i)>>(uint(j)%32))+ar
I= -1
as=base.I32_wrap_i64(aZ)
J=int32(uint32((H^I)&ar)>>(uint(j)%32))+as
at=base.I32_wrap_i64(a0)
K=int32(uint32((J^I)&as)>>(uint(j)%32))+at
au=int32(uint32((K^I)&at)>>(uint(j)%32))+F&3
av=16
aw=ai-av
if 15<uint32(aw){d=d+av
ai=aw
aj=K
ak=au
al=i
am=J
an=H
goto l
}
*_i32(a,uint32(l0)+16)=au
*_i32(a,uint32(l0)+12)=K
*_i32(a,uint32(l0)+8)=J
*_i32(a,uint32(l0)+4)=H
*_i32(a,uint32(l0))=i
k=l1+f
l=l2-f
goto b
j:base.MemoryCopy(m,ad,l1,f)
goto k
c:ax=l& -16
L= *_i32(a,uint32(l0)+24)
N=2
ay=int32(uint32(L)>>(uint(N)%32))+L
O= *_i32(a,uint32(l0)+28)
az=int32(uint32(O)>>(uint(N)%32))+O
a1=base.I64_extend_i32_u(az)
P= *_i32(a,uint32(l0)+32)
aA=int32(uint32(P)>>(uint(N)%32))+P
Z=base.I64_extend_i32_u(aA)
bf= *_i32(a,uint32(l0)+16)
bg= *_i32(a,uint32(l0)+12)
bh= *_i32(a,uint32(l0)+8)
bi= *_i32(a,uint32(l0)+4)
bj= *_i32(a,uint32(l0))
a2=base.I64_extend_i32_u(O)
aa=base.I64_extend_i32_u(L)
aB= *_i32(a,uint32(l0)+20)
w=base.I64_extend_i32_u(aB)
e=k
aC=ax
aD=bg
aE=bf
aF=bj
aG=bh
aH=bi
m:bn=int64(*_u32(a,uint32(e+12)))
bo=int64(*_u32(a,uint32(e+8)))
aI= *_i32(a,uint32(e))
aJ=aI+aF
bp=int64(*_u32(a,uint32(e+4)))
a3=base.I64_extend_i32_u(base.B2i32(uint32(aJ)<uint32(aI)))+(bp+base.I64_extend_i32_u(aH))
c=32
a4=bo+base.I64_extend_i32_u(aG)+int64(uint64(a3)>>(uint(c)%64))
a5=bn+base.I64_extend_i32_u(aD)+int64(uint64(a4)>>(uint(c)%64))
o=1+aE+base.I32_wrap_i64(int64(uint64(a5)>>(uint(c)%64)))
ab=4294967295
x=a3&ab
y=base.I64_extend_i32_u(aJ)
z=a4&ab
A=a5&ab
a6=x*Z+y*w+z*a1+A*base.I64_extend_i32_u(ay)
a7=base.I64_extend_i32_u(o*ay)+(x*w+y*aa+z*Z+A*a1+int64(uint64(a6)>>(uint(c)%64)))
a8=base.I64_extend_i32_u(o*az)+(x*aa+y*a2+z*w+A*Z)+int64(uint64(a7)>>(uint(c)%64))
a9=base.I64_extend_i32_u(o*aA)+(x*a2+y*base.I64_extend_i32_u(P)+z*aa+A*w)+int64(uint64(a8)>>(uint(c)%64))
Q=o*aB+base.I32_wrap_i64(int64(uint64(a9)>>(uint(c)%64)))
R=int32(uint32(Q)>>2)+Q&-4
aK=base.I32_wrap_i64(a6)
p=R+aK
q=31
aL=base.I32_wrap_i64(a7)
S=int32(uint32(p^R|(R^aK)^p)>>(uint(q)%32))+aL
T= -1
aM=base.I32_wrap_i64(a8)
U=int32(uint32((S^T)&aL)>>(uint(q)%32))+aM
aN=base.I32_wrap_i64(a9)
V=int32(uint32((U^T)&aM)>>(uint(q)%32))+aN
aO=int32(uint32((V^T)&aN)>>(uint(q)%32))+Q&3
aP=16
aQ=aC-aP
if 15<uint32(aQ){e=e+aP
aC=aQ
aD=V
aE=aO
aF=p
aG=U
aH=S
goto m
}
*_i32(a,uint32(l0)+16)=aO
*_i32(a,uint32(l0)+12)=V
*_i32(a,uint32(l0)+8)=U
*_i32(a,uint32(l0)+4)=S
*_i32(a,uint32(l0))=p
aR=k+ax
goto d
h:base.MemoryCopy(m,ad,l1,l2)
goto i
e:base.MemoryCopy(m,l0+208,aR,n)
goto f
}
func Fn20544(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var f,g,h,i,j,k,c,l,n,o,d,p,q,r,s,t int32
var u,v,e,w,b,x int32
f=m.G0
g=m.G4
if f-g<65536{goto c
}
h=m.G0
m.G0=h-32
i=int32(*_u8(a,uint32(l0)+80))
if i&8==0{goto d
}
if uint32(l3)<uint32(l5){goto e
}
q= *_i32(a,uint32(l0)+112)
r= *_i32(a,uint32(q)+4)
s=m.T0[r].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,l4,l5)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s==0{goto f
}
*_i32(a,uint32(l2))=l5
b=1
b:x=m.G0
m.G0=x+32
return b
c:base.Wasm_trap_unreachable()
for{}
d:Fn17928(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn17929(m,9125473,540,8667116)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
c=0
Fn17930(m,57,114,c,c)
a=m.M
l=m.ExcPending
if l==0{b=0
goto b
}
a:return 0
e:Fn17928(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn17929(m,9125473,545,8667116)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
d=0
Fn17930(m,57,106,d,d)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b=0
goto b
f:Fn17928(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn17929(m,9125473,550,8667116)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
e=0
Fn17930(m,57,102,e,e)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
b=0
goto b
}
func Fn20594(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,b,j,f,c,k,g,l,n,h,d,i,o int32
e= *_i32(a,uint32(l0)+224)
b=128-e
if uint32(l2)<=uint32(b){h=l1
d=l2
i=e
}else{if e!=0{j=l0+96
if b!=0{base.MemoryCopy(m,e+j,l1,b)
}else{}
Fn20595(m,l0,j,128)
a=m.M
*_i32(a,uint32(l0)+224)=0
f=l1+b
c=l2-b
}else{f=l1
c=l2
}
if uint32(c)<129{h=f
d=c
i=0
}else{k=c&127
if k!=0{g=k
}else{g=128
}
l=c-g
Fn20595(m,l0,f,l)
a=m.M
n= *_i32(a,uint32(l0)+224)
h=f+l
d=g
i=n
}
}
if d!=0{base.MemoryCopy(m,l0+i+96,h,d)
}else{}
o= *_i32(a,uint32(l0)+224)
*_i32(a,uint32(l0)+224)=o+d
return 1
}
func Fn20618(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,b,d,o,g,h,e,i,p,q,r,s,j,t,c,f int32
var u,v,w,x,y,k int32
var l,z,A int64
_=o
n=m.G0
b=n-80
m.G0=b
d= *_i32(a,uint32(l0)+544)
o=base.B2i32(d==128)
if d==128{goto c
}
g=9376737
d:if d==128{goto e
}
h=9380536
f:if l1!=0{goto g
}
e=h
h:i= *_i32(a,uint32(l0)+12)
if i!=0{goto i
}
j:r= *_i32(a,uint32(l0))
s= *_i32(a,uint32(l0)+4)
j=Fn18003(m,r,e,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(l0)+12)=j
if j!=0{goto b
}
k=0
k:m.G0=b+80
return k
c:g=9369073
goto d
e:h=9369171
goto f
g:e=g
goto h
b:c=b+32
*_i64(a,uint32(c)+12)= -4294967292
*_i32(a,uint32(c)+8)=l0+548
*_i32(a,uint32(c)+4)=2
*_i32(a,uint32(c))=8762882
f=b+12
*_i32(a,uint32(f)+16)=0
l=0
*_i64(a,uint32(f)+8)=l
*_i64(a,uint32(f))=l
u= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+68)=u
z= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+60)=z
A= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+52)=A
v= *_i32(a,uint32(l0)+8)
w= *_i32(a,uint32(l0)+12)
x=Fn17987(m,v,w,b+32)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
k=x
goto k
i:p=Fn18072(m,i,e)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p!=0{goto b
}
goto j
a:return 0
}
func Fn20757(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,e,f,d,c int32
var g,h,i,j,k,l,n,o,p,q,r int64
b=0
if l0==b{c=b
}else{if l1==0{c=b
}else{if l2!=224{c=b
}else{g= *_i64(a,uint32(l1))
if g!=3564091342038583379{c=b
}else{e= *_i32(a,uint32(l1)+8)
f= *_i32(a,uint32(l0)+212)
if e!=f{c=b
}else{d= *_i32(a,uint32(l1)+12)
if 127<uint32(d){c=b
}else{*_i32(a,uint32(l0)+208)=d
h= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(l0))=h
i= *_i64(a,uint32(l1)+24)
*_i64(a,uint32(l0)+8)=i
j= *_i64(a,uint32(l1)+32)
*_i64(a,uint32(l0)+16)=j
k= *_i64(a,uint32(l1)+40)
*_i64(a,uint32(l0)+24)=k
l= *_i64(a,uint32(l1)+48)
*_i64(a,uint32(l0)+32)=l
n= *_i64(a,uint32(l1)+56)
*_i64(a,uint32(l0)+40)=n
o= *_i64(a,uint32(l1)+64)
*_i64(a,uint32(l0)+48)=o
p= *_i64(a,uint32(l1)+72)
*_i64(a,uint32(l0)+56)=p
q= *_i64(a,uint32(l1)+80)
*_i64(a,uint32(l0)+64)=q
r= *_i64(a,uint32(l1)+88)
*_i64(a,uint32(l0)+72)=r
base.MemoryCopy(m,l0+80,l1+96,int32(128))
c=1
}
}
}
}
}
}
return c
}
func Fn20872(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,h,d,e,i,j,k,l,f,n,o,g,p int32
b= *_i32(a,uint32(l1)+4)
if b==0{goto b
}
c=Fn18843(m,b,400,9129270,456)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(l0)+4)=c
if c==0{return 0
}
b:d= *_i32(a,uint32(l1)+8)
if d!=0{goto c
}
n= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0)+12)=n
o= *_i32(a,uint32(l0)+8)
if o==0{goto d
}
e:g=Fn18826(m,400,9129270,471)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(l0)+16)=g
if g==0{goto f
}
*_i32(a,uint32(l0)+20)=400
return 1
a:return 0
d: *_i64(a,uint32(l0)+16)=0
return 1
c:e=Fn18843(m,d,400,9129270,461)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(l0)+8)=e
if e!=0{goto g
}
k= *_i32(a,uint32(l0)+4)
Fn18829(m,k,9129270,463)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
f=0
*_i32(a,uint32(l0)+4)=f
return f
g:j= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0)+12)=j
goto e
f:return 0
}
func Fn20881(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var e,k,d,l,f,n,b,c,g,h,o,p,q,r,i,s int32
var t,u,v,w,x,j,y int32
_,_,_,_=o,p,q,r
e=0
k=m.G0
d=k-96
m.G0=d
l= *_i32(a,uint32(l0))
f= *_i32(a,uint32(l)+144)
n= *_i32(a,uint32(f)+36)
b= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(f)+12)
g=base.B2i32(c==e)
if g==e{goto b
}
c:if g==0{goto d
}
e:h=32
base.MemoryFill(m,b+h,int32(0),int32(76))
*_i32(a,uint32(b)+108)=h
*_i64(a,uint32(b)+24)=6620516960021240235
*_i64(a,uint32(b)+16)= -7276294671082564993
*_i64(a,uint32(b)+8)= -6534734903820487822
*_i64(a,uint32(b))= -4942790177982912921
o=Fn20708(m,b,l1,c)
a=m.M
p=Fn20708(m,b,l2,c)
a=m.M
q=Fn20708(m,b,l3,c)
a=m.M
r=Fn20708(m,b,l4,l5)
a=m.M
i=c<<1
s=Fn20710(m,d+i,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=0{goto f
}
j=0
g:Fn18832(m,d,96)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
m.G0=d+96
return j
b:base.MemoryCopy(m,d,l1,c)
goto c
d:base.MemoryCopy(m,c+d,l2,c)
goto e
a:return 0
f:u= *_i32(a,uint32(l0))
v= *_i32(a,uint32(u)+156)
w=Fn19397(m,l6,n,d,i+32,v)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
j=base.B2i32(w==0)
goto g
}
func Fn20887(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var e,k,d,l,f,n,b,c,g,o,p,q,r,h,s,t int32
var u,v,w,i,x int32
var j int64
_,_,_,_=o,p,q,r
e=0
k=m.G0
d=k-128
m.G0=d
l= *_i32(a,uint32(l0))
f= *_i32(a,uint32(l)+144)
n= *_i32(a,uint32(f)+36)
b= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(f)+12)
g=base.B2i32(c==e)
if g==e{goto a
}
b:if g==0{goto c
}
d: *_i64(a,uint32(b)+56)=6620516959819538809
*_i64(a,uint32(b)+48)=2270897969802886507
*_i64(a,uint32(b)+40)= -7276294671716946913
*_i64(a,uint32(b)+32)=5840696475078001361
*_i64(a,uint32(b)+24)= -6534734903238641935
*_i64(a,uint32(b)+16)=4354685564936845355
*_i64(a,uint32(b)+8)= -4942790177534073029
*_i64(a,uint32(b))=7640891576956012808
j=0
*_i64(a,uint32(b)+64)=j
*_i64(a,uint32(b)+72)=j
*_i64(a,uint32(b)+208)=274877906944
o=Fn20717(m,b,l1,c)
a=m.M
p=Fn20717(m,b,l2,c)
a=m.M
q=Fn20717(m,b,l3,c)
a=m.M
r=Fn20717(m,b,l4,l5)
a=m.M
h=c<<1
s=Fn20715(m,d+h,b)
a=m.M
if s!=0{goto e
}
i=0
f:Fn18832(m,d,128)
a=m.M
x=m.ExcPending
if x!=0{goto g
}
m.G0=d+128
return i
a:base.MemoryCopy(m,d,l1,c)
goto b
c:base.MemoryCopy(m,c+d,l2,c)
goto d
e:t= *_i32(a,uint32(l0))
u= *_i32(a,uint32(t)+160)
v=Fn19397(m,l6,n,d,h- -64,u)
a=m.M
w=m.ExcPending
if w==0{i=base.B2i32(v==0)
goto f
}
g:return 0
}
func Fn20919(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{e:=m.M
var p,h,c,q,r,f,g,b,a,i,d,j,k,s,l,t int32
var n,o,u int32
p=m.G0
h=128
c=p-h
m.G0=c
q=Fn20929(m,c,h,l1,l2,l3)
e=m.M
r=m.ExcPending
if r!=0{goto a
}
if q==0{goto b
}
f=l0
g=0
c:b=1
a=int32(*(*uint8)(unsafe.Add(e,uint32(g+c))))
i=4
d=31
j=int32(uint32(a)>>5)&b-int32(uint32(a)>>7)+int32(uint32(a)>>(uint(i)%32))&b+a<<25>>(uint(d)%32)
k=3329
s=j>>(uint(d)%32)&k+j
*(*uint16)(unsafe.Add(e,uint32(f+2)))=uint16(s)
l=a&b+a<<28>>(uint(d)%32)+a<<29>>(uint(d)%32)+int32(uint32(a)>>(uint(b)%32))&b
t=l>>(uint(d)%32)&k+l
*(*uint16)(unsafe.Add(e,uint32(f)))=uint16(t)
n=g+b
if n!=128{f=f+i
g=n
goto c
}
o=b
d:Fn18832(m,c,128)
e=m.M
u=m.ExcPending
if u==0{m.G0=c+128
return o
}
a:return 0
b:o=0
goto d
}
func Fn20936(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,o,b,i,d,g,j,h,p,e,k,l,n,q,r,s int32
var t,u,f int32
c=0
o=m.G0
b=o-16
m.G0=b
if l0==c{f=c
goto c
}
if l1==0{goto a
}
i= *_i32(a,uint32(l1))
if i==0{goto a
}
d=l1
g=i
j=c
h=c
d:p=Fn37990(m,8594220,g)
a=m.M
if p!=0{goto e
}
if h!=0{goto f
}
e=d
k=d
g:l=d+20
n= *_i32(a,uint32(l))
if n!=0{d=l
g=n
j=e
h=k
goto d
}
*_i32(a,uint32(b)+12)=l0+4
if e==0{goto a
}
q=Fn18912(m,e,b+12,256)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if q!=0{goto a
}
f=0
c:m.G0=b+16
return f
f:Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
Fn17929(m,9108784,38,8672261)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
*_i32(a,uint32(b))=g
Fn17930(m,57,252,9040380,b)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
f=0
goto c
a:f=1
goto c
e:e=j
k=h
goto g
b:return 0
}
func Fn21020(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,n,d,o,b,p,h,q,r,s,t,u,i,v,e,w int32
var j,k,l,f,x,y,g int32
c=0
n=m.G0
d=n-16
m.G0=d
o= *_i32(a,uint32(l0))
*_i32(a,uint32(d)+12)=o
b=Fn20003(m,d+12,l1,c,c,1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if b==0{g=c
goto b
}
h= *_i32(a,uint32(b))
if h==408{goto c
}
if h==1172{goto c
}
Fn18570(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
g=c
b:m.G0=d+16
return g
a:return 0
c:r=Fn18585(m,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r!=408{goto e
}
e=Fn18580(m,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if e==0{f=0
goto d
}
j=0
k= *_i32(a,uint32(e)+28)
*_i32(a,uint32(e)+28)=k+1
if j<k{goto f
}
l=j
g:f=l
d:Fn18570(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if f==0{g=c
goto b
}
y= *_i32(a,uint32(d)+12)
*_i32(a,uint32(l0))=y
g=f
goto b
e:Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9119184,79,8481629)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
i=0
Fn17930(m,6,142,i,i)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
f=0
goto d
f:l=e
goto g
}
func Fn21043(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,o,b,i,d,g,j,h,p,e,k,l,n,q,r,s int32
var t,u,f int32
c=0
o=m.G0
b=o-16
m.G0=b
if l0==c{f=c
goto c
}
if l1==0{goto a
}
i= *_i32(a,uint32(l1))
if i==0{goto a
}
d=l1
g=i
j=c
h=c
d:p=Fn37990(m,8594220,g)
a=m.M
if p!=0{goto e
}
if h!=0{goto f
}
e=d
k=d
g:l=d+20
n= *_i32(a,uint32(l))
if n!=0{d=l
g=n
j=e
h=k
goto d
}
*_i32(a,uint32(b)+12)=l0+4
if e==0{goto a
}
q=Fn18912(m,e,b+12,256)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if q!=0{goto a
}
f=0
c:m.G0=b+16
return f
f:Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
Fn17929(m,9111073,38,8673071)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
*_i32(a,uint32(b))=g
Fn17930(m,57,252,9040380,b)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
f=0
goto c
a:f=1
goto c
e:e=j
k=h
goto g
b:return 0
}
func Fn21074(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,o,b,i,d,g,j,h,p,e,k,l,n,q,r,s int32
var t,u,f int32
c=0
o=m.G0
b=o-16
m.G0=b
if l0==c{f=c
goto c
}
if l1==0{goto a
}
i= *_i32(a,uint32(l1))
if i==0{goto a
}
d=l1
g=i
j=c
h=c
d:p=Fn37990(m,8594220,g)
a=m.M
if p!=0{goto e
}
if h!=0{goto f
}
e=d
k=d
g:l=d+20
n= *_i32(a,uint32(l))
if n!=0{d=l
g=n
j=e
h=k
goto d
}
*_i32(a,uint32(b)+12)=l0+4
if e==0{goto a
}
q=Fn18912(m,e,b+12,256)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if q!=0{goto a
}
f=0
c:m.G0=b+16
return f
f:Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
Fn17929(m,9108843,38,8672292)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
*_i32(a,uint32(b))=g
Fn17930(m,57,252,9040380,b)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
f=0
goto c
a:f=1
goto c
e:e=j
k=h
goto g
b:return 0
}
func Fn21081(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,o,b,i,d,g,j,h,p,e,k,l,n,q,r,s int32
var t,u,f int32
c=0
o=m.G0
b=o-16
m.G0=b
if l0==c{f=c
goto c
}
if l1==0{goto a
}
i= *_i32(a,uint32(l1))
if i==0{goto a
}
d=l1
g=i
j=c
h=c
d:p=Fn37990(m,8594220,g)
a=m.M
if p!=0{goto e
}
if h!=0{goto f
}
e=d
k=d
g:l=d+20
n= *_i32(a,uint32(l))
if n!=0{d=l
g=n
j=e
h=k
goto d
}
*_i32(a,uint32(b)+12)=l0+4
if e==0{goto a
}
q=Fn18912(m,e,b+12,256)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if q!=0{goto a
}
f=0
c:m.G0=b+16
return f
f:Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
Fn17929(m,9111008,38,8673034)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
*_i32(a,uint32(b))=g
Fn17930(m,57,252,9040380,b)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
f=0
goto c
a:f=1
goto c
e:e=j
k=h
goto g
b:return 0
}
func Fn21104(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,g,h,b,i,j,k,c,l,d,n,o,p,e,q,r int32
f= *_i32(a,uint32(l0)+8)
g= *_i32(a,uint32(l0)+12)
h= *_i32(a,uint32(l0)+16)
if l2==0{goto b
}
if f==0{goto b
}
if g==0{goto b
}
if h==0{goto b
}
b=Fn17051(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if b==0{goto c
}
d=Fn18235(m,l0,b+8)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(b))=d
if d<=0{goto d
}
*_i32(a,uint32(l3))=b
*_i32(a,uint32(l4))=16
return 1
b: *_i32(a,uint32(l4))= -1
*_i32(a,uint32(l3))=0
return 1
a:return 0
c:Fn17928(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn17929(m,9118415,572,8569863)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
c=0
Fn17930(m,57,524301,c,c)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return 0
d:Fn17928(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn17929(m,9118415,579,8569863)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
e=0
Fn17930(m,57,524301,e,e)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn17052(m,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
return 0
}
func Fn21488(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,e,f,g,k,c,l,n,o,h,p,q,r,s,t,i int32
var u,v,w,j,x,y,d int32
b=0
if l1==b{d=b
goto b
}
if l0==0{d=b
goto b
}
e= *_i32(a,uint32(l0)+4)
f= *_i32(a,uint32(e)+8)
g= *_i32(a,uint32(l1)+8)
k= *_i32(a,uint32(e)+44)
c=Fn17281(m,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if c==0{goto d
}
if f==0{goto c
}
if g==0{goto c
}
q=Fn17771(m,f,g,c)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q==0{goto e
}
c:Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn17929(m,9129421,155,8569735)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
i=0
Fn17930(m,57,203,i,i)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn17285(m,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
return 0
b:return d
a:return 0
d:Fn17928(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn17929(m,9129421,148,8569735)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
h=0
Fn17930(m,57,524291,h,h)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
return 0
e:Fn17285(m,c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
j= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(l1)+28)=j+1
if base.B2i32(0<j)==0{d=b
goto b
}
x= *_i32(a,uint32(l0)+8)
Fn17726(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(l0)+8)=l1
d=1
goto b
}
func Fn21566(m*base.Module,l0 int32){a:=m.M
var d,e,f,g,h,i,j,k,l,n,o,p,q,r,s,t int32
var b,c int64
if l0!=0{goto b
}
c:return
b:d= *_i32(a,uint32(l0))
e= *_i32(a,uint32(l0)+8)
Fn18459(m,e)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *_i32(a,uint32(l0)+32)
h= *_i32(a,uint32(l0)+36)
Fn18831(m,g,h,9130889,158)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l0)+24)
k= *_i32(a,uint32(l0)+28)
Fn18831(m,j,k,9130889,159)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l0)+16)
o= *_i32(a,uint32(l0)+20)
Fn18831(m,n,o,9130889,160)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l0)+40)
r= *_i32(a,uint32(l0)+44)
Fn18831(m,q,r,9130889,161)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b=0
*_i64(a,uint32(l0)+12)=b
*_i64(a,uint32(l0)+36)=b
*_i64(a,uint32(l0)+28)=b
*_i64(a,uint32(l0)+20)=b
*_i64(a,uint32(l0)+4)=b
c=4294967296
*_i64(a,uint32(l0)+44)=c
*_i32(a,uint32(l0))=d
*_i64(a,uint32(l0)+52)=c
*_i32(a,uint32(l0)+12)=32
Fn18829(m,l0,9130889,148)
a=m.M
t=m.ExcPending
if t==0{goto c
}
a:return
}
func Fn21585(m*base.Module,l0 int32){a:=m.M
var j,g,d,e,f,k,l,n,o,p,q,r,h,c,i,s int32
var t,u,v int32
var b int64
j=m.G0
g=32
d=j-g
m.G0=d
e= *_i32(a,uint32(l0))
f=l0+g
Fn20067(m,f)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(l0)+12)
Fn18829(m,l,9135365,131)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(l0)+4)
p= *_i32(a,uint32(l0)+8)
Fn18831(m,o,p,9135365,133)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b=0
*_i64(a,uint32(l0))=b
*_i64(a,uint32(l0)+40)=b
*_i64(a,uint32(l0)+32)=b
*_i64(a,uint32(l0)+24)=b
*_i64(a,uint32(l0)+16)=b
*_i64(a,uint32(l0)+8)=b
*_i32(a,uint32(l0))=e
if e==0{goto c
}
r= *_i32(a,uint32(e)+4)
h=r
d:c=d+12
i=9420218
s=Fn37997(m,i)
a=m.M
*_i32(a,uint32(c)+16)= -1
*_i32(a,uint32(c)+12)=s
*_i32(a,uint32(c)+8)=i
*_i32(a,uint32(c)+4)=4
*_i32(a,uint32(c))=8464842
t=Fn20070(m,f,d+12,0,h)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t==0{goto e
}
b: *_i32(a,uint32(l0)+40)=0
*_i64(a,uint32(l0)+24)=2048
m.G0=d+32
return
a:return
c:h=0
goto d
e:Fn20067(m,f)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
goto b
}
func Fn21627(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,l,c,i,h,d,e,n,o,b,j,k,p,q,r,s int32
var t,u,v,f int32
g=0
l=m.G0
c=l-16
m.G0=c
if l0==g{f=g
goto c
}
if l1==0{goto a
}
i= *_i32(a,uint32(l1))
if i==0{goto a
}
h=l1
d=i
e=g
e:n=int32(*_u8(a,uint32(d)))
if n!=115{b=e
goto d
}
o=Fn37990(m,8873217,d+1)
a=m.M
if o!=0{b=e
goto d
}
if e!=0{goto f
}
b=h
d:j=h+20
k= *_i32(a,uint32(j))
if k!=0{h=j
d=k
e=b
goto e
}
if b==0{goto a
}
p= *_i32(a,uint32(l0+4))
q= *_i32(a,uint32(p)+8)
r=Fn18902(m,b,q)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
if r!=0{goto a
}
f=0
c:m.G0=c+16
return f
f:Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
Fn17929(m,9111752,179,8674455)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
*_i32(a,uint32(c))=d
Fn17930(m,57,252,9040380,c)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
f=0
goto c
a:f=1
goto c
b:return 0
}
func Fn21706(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,i,j,k,l,d,e,n,f,o,p,q,r,s,t,u int32
var g,h,v,w,b int32
c=0
if l1==8192{goto d
}
e:j= *_i32(a,uint32(l0))
Fn18343(m,j)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
*_i32(a,uint32(l0))=0
l= *_i32(a,uint32(l2)+76)
if l!=0{goto f
}
d=9364157
g:e=Fn18701(m,d)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
*_i32(a,uint32(l0)+36)=e
if e==0{goto h
}
*_i32(a,uint32(l0)+32)=9286569
f= *_i32(a,uint32(l2)+80)
*_i32(a,uint32(l2)+80)=f+1
if base.B2i32(0<f)==0{b=c
goto a
}
*_i32(a,uint32(l0))=l2
if l3!=0{goto i
}
j: *_i32(a,uint32(l0)+20)=l1
v=Fn21698(m,l0,l4)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
b=v
a:return b
d:i= *_i32(a,uint32(l2)+68)
if i==0{b=c
goto a
}
goto e
b:return 0
f:d=9368451
goto g
h:return-2
i:o= *_i32(a,uint32(l3)+76)
p= *_i32(a,uint32(l2)+76)
if o!=p{b=c
goto a
}
q= *_i32(a,uint32(l3)+72)
r= *_i32(a,uint32(l2)+72)
if q!=r{b=c
goto a
}
if l1==4096{goto k
}
c:t= *_i32(a,uint32(l0)+4)
Fn18343(m,t)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
g=0
*_i32(a,uint32(l0)+4)=g
h= *_i32(a,uint32(l3)+80)
*_i32(a,uint32(l3)+80)=h+1
if base.B2i32(g<h)==0{b=c
goto a
}
*_i32(a,uint32(l0)+4)=l3
goto j
k:s= *_i32(a,uint32(l3)+68)
if s==0{b=c
goto a
}
goto c
goto c
}
func Fn21791(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A,B,C,D int32
if l0!=0{goto b
}
c:return
b:b= *_i32(a,uint32(l0)+72)
c= *_i32(a,uint32(l0)+76)
Fn18831(m,b,c,9121902,1387)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e= *_i32(a,uint32(l0)+68)
Fn17755(m,e)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *_i32(a,uint32(l0)+24)
Fn17307(m,g)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(l0)+28)
Fn17307(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l0)+32)
Fn17307(m,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l0)+36)
Fn17307(m,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(l0)+40)
Fn17307(m,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(l0)+4)
Fn18829(m,r,9121902,1394)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(l0)+20)
Fn18829(m,t,9121902,1395)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(l0)+12)
Fn18829(m,v,9121902,1396)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(l0)+8)
Fn18829(m,x,9121902,1397)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(l0)+48)
Fn18829(m,z,9121902,1398)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(l0)+44)
Fn18829(m,B,9121902,1399)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn18829(m,l0,9121902,1400)
a=m.M
D=m.ExcPending
if D==0{goto c
}
a:return
}
func Fn21870(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,p,b,g,j,e,h,k,i,q,f,l,n,o,r,s int32
var t,u,v,c int32
d=0
p=m.G0
b=p-16
m.G0=b
if l0==d{goto c
}
*_i64(a,uint32(b)+8)=0
g=1
if l1==0{c=g
goto a
}
j= *_i32(a,uint32(l1))
if j==0{c=g
goto a
}
e=l1
h=j
k=d
i=d
d:q=Fn37990(m,8438167,h)
a=m.M
if q!=0{goto e
}
if i!=0{goto f
}
f=e
l=e
g:n=e+20
o= *_i32(a,uint32(n))
if o!=0{e=n
h=o
k=f
i=l
goto d
}
*_i32(a,uint32(b)+4)=f
if f==0{c=g
goto a
}
r=Fn21871(m,l0,b+4)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
c=r
a:m.G0=b+16
return c
c:c=d
goto a
f:Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
Fn17929(m,9109628,273,8676014)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
*_i32(a,uint32(b))=h
Fn17930(m,57,252,9040380,b)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
c=0
goto a
e:f=k
l=i
goto g
b:return 0
}
func Fn22200(m*base.Module,l0 int32)int32{a:=m.M
var b,h,i,l,f,d,n,o,p,q,j,g,e,r,s,t int32
var u,k,c,v int32
b=0
h= *_i32(a,uint32(l0)+140)
i= *_i32(a,uint32(l0))
if i==b{goto b
}
l= *_i32(a,uint32(i))
if l!=1{return 0
}
b:f=b
c:d=f+h
n=int32(*_u8(a,uint32(d+16)))
if n!=0{c=b
goto a
}
o=int32(*_u8(a,uint32(d+17)))
if o!=0{c=b
goto a
}
p=int32(*_u8(a,uint32(d+18)))
if p!=0{c=b
goto a
}
q=int32(*_u8(a,uint32(d+19)))
if q!=0{c=b
goto a
}
j=f+4
if j!=64{f=j
goto c
}
g=0
d:e=g+h
r=int32(*_u8(a,uint32(e+80)))
if r!=0{c=b
goto a
}
s=int32(*_u8(a,uint32(e+81)))
if s!=0{c=b
goto a
}
t=int32(*_u8(a,uint32(e+82)))
if t!=0{c=b
goto a
}
u=int32(*_u8(a,uint32(e+83)))
if u!=0{c=b
goto a
}
k=g+4
if k!=64{g=k
goto d
}
c=1
a:v= *_i32(a,uint32(l0))
if v==0{}
e:return c
goto e
}
func Fn22231(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var d,h,b,i,j,k,l,n,e,o,p,q,r,s,f,g int32
var t,u,v,w,x,y,z,c int32
_=o
d=0
h=m.G0
b=h-80
m.G0=b
i= *_i32(a,uint32(l0)+12)
if i==16384{goto d
}
y=Fn22232(m,l0,l1,l2,l3,l4,l5)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
c=y
b:m.G0=b+80
return c
d:if l1==0{goto e
}
q= *_i32(a,uint32(l0)+340)
r=Fn17992(m,q,l4,l5)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r<=0{c=d
goto b
}
f=0
*_i32(a,uint32(b)+12)=f
g= *_i32(a,uint32(l0)+340)
if g==f{c=d
goto b
}
t=Fn17994(m,g,b+16,b+12)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t==0{c=d
goto b
}
v= *_i32(a,uint32(b)+12)
w=Fn22232(m,l0,l1,l2,l3,b+16,v)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
c=w
goto b
e:j= *_i32(a,uint32(l0)+340)
if j==0{c=d
goto b
}
k= *_i32(a,uint32(l0)+8)
l=Fn18216(m,k)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
e= *_i32(a,uint32(l0)+336)
if e!=0{goto f
}
c: *_i32(a,uint32(l2))=l
c=1
goto b
a:return 0
f:o=Fn18082(m,e)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto c
goto c
}
func Fn22605(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,o,b,i,d,g,j,h,p,e,k,l,n,q,r,s int32
var t,u,f int32
c=0
o=m.G0
b=o-16
m.G0=b
if l0==c{f=c
goto c
}
if l1==0{goto a
}
i= *_i32(a,uint32(l1))
if i==0{goto a
}
d=l1
g=i
j=c
h=c
d:p=Fn37990(m,8908572,g)
a=m.M
if p!=0{goto e
}
if h!=0{goto f
}
e=d
k=d
g:l=d+20
n= *_i32(a,uint32(l))
if n!=0{d=l
g=n
j=e
h=k
goto d
}
*_i32(a,uint32(b)+12)=l0+4
if e==0{goto a
}
q=Fn18912(m,e,b+12,32)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if q!=0{goto a
}
f=0
c:m.G0=b+16
return f
f:Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
Fn17929(m,9110949,38,8673003)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
*_i32(a,uint32(b))=g
Fn17930(m,57,252,9040380,b)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
f=0
goto c
a:f=1
goto c
e:e=j
k=h
goto g
b:return 0
}
func Fn22909(m*base.Module,l0 int32)int32{a:=m.M
var e,b,j,k,l,f,n,g,d,o,h,p,q,r,i,s int32
var t,u,c,v,w,x int32
_=q
e= *_i32(a,uint32(l0)+36)
b= *_i32(a,uint32(l0))
j= *_i32(a,uint32(l0)+124)
if j!=0{goto c
}
c= *_i32(a,uint32(b)+292)
if c==0{goto a
}
v=int32(*_u8(a,uint32(c)+17))
if v&144!=0{goto d
}
x=1
*_u16(a,uint32(c)+16)=uint16(x)
a: *_i32(a,uint32(b)+68)= -1
*_i32(a,uint32(b)+64)=e
return e
c:k=int32(*_u8(a,uint32(b)+88))
l=k+1
*_u8(a,uint32(b)+88)=uint8(l)
f= *(*int32)(unsafe.Add(a,_consts[113]))
if f!=0{goto e
}
f:g= *_i32(a,uint32(b)+292)
if g==0{goto g
}
h=g
h:p= *_i32(a,uint32(l0)+124)
q=Fn22917(m,h,p,-1,1,-1)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
i:i= *(*int32)(unsafe.Add(a,_consts[114]))
if i!=0{goto j
}
k:t=int32(*_u8(a,uint32(b)+88))
u=t-1
*_u8(a,uint32(b)+88)=uint8(u)
goto a
e:m.T0[f].(func(*base.Module))(m)
a=m.M
n=m.ExcPending
if n==0{goto f
}
b:return 0
g:d=Fn22928(m,b)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
*_i32(a,uint32(b)+292)=d
if d==0{goto i
}
h=d
goto h
j:m.T0[i].(func(*base.Module))(m)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
goto k
d:Fn22918(m,c)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
goto a
goto a
}
func Fn22939(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,g,l,h,n,b,c,o,p,q,r,s,t,i,u,v int32
var w,x,y,z,e,j,k,f int32
d=l2
g= *_i32(a,uint32(l0)+4)
l= *_i32(a,uint32(l0))
*_i32(a,uint32(g)+4)=l
h= *_i32(a,uint32(g)+12)
n= *_i32(a,uint32(h)+56)
b= *_i32(a,uint32(h)+72)
c= *_i32(a,uint32(b)+20)
o=int32(*_u8(a,uint32(b)+28))
if o&4==0{goto b
}
p= *_i32(a,uint32(c)+28)
q= *_i32(a,uint32(b)+24)
if uint32(p)<uint32(q){goto b
}
r= *_i32(a,uint32(c)+104)
if r==0{goto e
}
s=Fn22942(m,b)
a=m.M
t=m.ExcPending
if t!=0{goto c
}
e=s
d:if e!=0{f=e
goto a
}
e:j=8
*_i32(a,uint32(n+l1<<2+36))=int32(uint32((d^base.I32_rotr(d,int32(16)))&-16711936)>>(uint(j)%32))^base.I32_rotr(d,j)
k=0
if l1!=7{f=k
goto a
}
*_u8(a,uint32(g)+18)=uint8(d)
f=k
a:return f
b:i= *_i32(a,uint32(c)+44)
if i!=0{f=i
goto a
}
u= *_i32(a,uint32(c)+156)
v= *_i32(a,uint32(c)+168)
if uint32(v)<uint32(u){goto f
}
y=Fn22944(m,b)
a=m.M
z=m.ExcPending
if z==0{e=y
goto d
}
c:return 0
f:w=Fn22943(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto c
}
e=w
goto d
}
func Fn22955(m*base.Module,l0 int32){a:=m.M
var f,b,d,c,h,e,i,j,k,l,n,o,p,q,g int32
var r int64
f= *_i32(a,uint32(l0))
if f!=0{goto d
}
e:return
d:b=f
f:d= *_i32(a,uint32(b)+44)
c= *_i32(a,uint32(b)+12)
h= *_i32(a,uint32(c)+8)
if b==h{goto g
}
h:e= *_i32(a,uint32(b)+40)
if e==0{goto i
}
*_i32(a,uint32(e)+44)=d
if d!=0{goto a
}
*_i32(a,uint32(c))=e
b:j=int32(*_u16(a,uint32(b)+28))
k=j&65520|1
*_u16(a,uint32(b)+28)=uint16(k)
r= *_i64(a,uint32(b)+32)
if r!=0{goto c
}
l=int32(*_u8(a,uint32(c)+40))
if l==0{goto c
}
n= *_i32(a,uint32(c)+52)
o= *_i32(a,uint32(b))
p= *(*int32)(unsafe.Add(a,_consts[115]))
m.T0[p].(func(*base.Module,int32,int32,int32))(m,n,o,0)
a=m.M
q=m.ExcPending
if q!=0{goto j
}
c:g= *_i32(a,uint32(l0))
if g!=0{b=g
goto f
}
goto e
g: *_i32(a,uint32(c)+8)=d
goto h
a: *_i32(a,uint32(d)+40)=e
goto b
k:i=2
*_u8(a,uint32(c)+41)=uint8(i)
*_i32(a,uint32(c))=0
goto b
i: *_i32(a,uint32(c)+4)=d
if d==0{goto k
}
goto a
j:return
}
func Fn22989(m*base.Module,l0 int32)int32{a:=m.M
var b,k,l,f,g,n,o,h,p,q,r,s,t,i,c,u int32
var v,w,j,x,y,d,z,e int32
b=int32(*_u16(a,uint32(l0)+16))
if b&18==0{d=b
goto a
}
if b&1024==0{c=b
goto b
}
k= *_i32(a,uint32(l0))
l= *_i32(a,uint32(l0)+12)
f=k+l
if f<=0{goto f
}
g=f
g:n=Fn22914(m,l0,g,1)
a=m.M
o=m.ExcPending
if o!=0{goto c
}
if n!=0{e=7
goto d
}
h= *_i32(a,uint32(l0))
if h!=0{goto h
}
i:r= *_i32(a,uint32(l0)+12)
s= *_i32(a,uint32(l0))
*_i32(a,uint32(l0)+12)=r+s
t=int32(*_u16(a,uint32(l0)+16))
i=t& -1537
*_u16(a,uint32(l0)+16)=uint16(i)
c=i
b:u= *_i32(a,uint32(l0)+24)
if u!=0{goto j
}
e:j=Fn22990(m,l0)
a=m.M
x=m.ExcPending
if x!=0{goto c
}
if j!=0{e=j
goto d
}
y=int32(*_u16(a,uint32(l0)+16))
d=y
a:z=d&49151
*_u16(a,uint32(l0)+16)=uint16(z)
e=0
d:return e
f:if b&16==0{c=b
goto b
}
g=1
goto g
c:return 0
h:p= *_i32(a,uint32(l0)+8)
q= *_i32(a,uint32(l0)+12)
base.MemoryFill(m,p+q,int32(0),h)
goto i
j:v= *_i32(a,uint32(l0)+8)
w= *_i32(a,uint32(l0)+32)
if v==w{d=c
goto a
}
goto e
goto e
}
func Fn23149(m*base.Module,l0 int32)int32{a:=m.M
var e,f,g,c,h,i,j,k,d,l,n,b,o,p,q,r int32
var s,t,u,v,w,x,y,z int32
_,_=s,u
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
m.G0=g-32
c= *_i32(a,uint32(l0)+24)
h=int32(*_u8(a,uint32(l0)+16))
if h!=0{goto d
}
b=c
e:if b!=0{goto f
}
g:Fn23124(m,l0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=m.G0
m.G0=z+32
return 0
c:base.Wasm_trap_unreachable()
for{}
d:i= *(*int32)(unsafe.Add(a,_consts[116]))
j=m.T0[i].(func(*base.Module,int32)int32)(m,c)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j<0{goto h
}
l=0
*_u8(a,uint32(l0)+16)=uint8(l)
b:n= *_i32(a,uint32(l0)+24)
b=n
goto e
a:return 0
h:d= *(*int32)(unsafe.Add(a,_consts[38]))
if d==44{goto b
}
*_i32(a,uint32(l0)+20)=d
goto b
f:o= *(*int32)(unsafe.Add(a,_consts[117]))
if o!=0{goto i
}
j:w= *(*int32)(unsafe.Add(a,_consts[119]))
m.T0[w].(func(*base.Module,int32))(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto g
i:p= *(*int32)(unsafe.Add(a,_consts[118]))
q=m.T0[p].(func(*base.Module,int32)int32)(m,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s=28166848
t= *(*int32)(unsafe.Add(a,_consts[120]))
*(*int32)(unsafe.Add(a,_consts[120]))=t-q
u=28166884
v= *(*int32)(unsafe.Add(a,_consts[121]))
*(*int32)(unsafe.Add(a,_consts[121]))=v-1
goto j
}
func Fn23764(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,t,o,p,i,q,r,c,d,e,j,u,s,b,f,v int32
var k,g,h,l,w int32
n=0
t=int32(*_u8(a,uint32(l1)))
if t!=118{goto a
}
o= *_i32(a,uint32(l1)+8)
p=int32(*_u8(a,uint32(o)))
if p==0{goto e
}
i=int32(*_u16(a,uint32(l0)+20))
if i!=0{goto f
}
q=63
g:if i!=0{goto h
}
r=42
i:c=o
d=p
e=n
j:j=c+1
if i!=0{goto c
}
if d!=91{goto c
}
u=int32(*_u8(a,uint32(c)+1))
if u!=0{goto k
}
s=j
l:b=s
m:f=int32(*_u8(a,uint32(b)))
if f==0{k=b
g=f
h=e
goto b
}
if f==93{k=b
g=f
h=e
goto b
}
b=b+1
goto m
a:return 0
d:w= *_i32(a,uint32(l0)+24)
if l<=w{goto a
}
*_i32(a,uint32(l0)+24)=l
goto a
e:l=n
goto d
f:q=95
goto g
h:r=37
goto i
n:l=h
goto d
b:if g!=0{c=k
d=g
e=h
goto j
}
goto n
c:v=int32(*_u8(a,uint32(j)))
k=j
g=v
h=e+base.B2i32(r!=d)&base.B2i32(d!=q)
goto b
k:s=c+2
goto l
}
func Fn23963(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var j,e,k,l,c,b,n,f,g,h,o,d int32
var i,p int64
j=Fn37997(m,l1)
a=m.M
e=7
k=Fn22857(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k!=0{d=e
goto b
}
c=j+1
i=base.I64_extend_i32_u(c)+48
b=Fn22859(m,i)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if b==0{d=e
goto b
}
f=base.I32_wrap_i64(i)
if f!=0{goto c
}
d:g=b+48
*_i32(a,uint32(b))=g
if c!=0{goto e
}
f: *_i32(a,uint32(b)+40)=l4
*_i32(a,uint32(b)+4)=l2
h= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(l0)+44)=b
*_i32(a,uint32(b)+44)=h
if h==0{goto g
}
h:o= *_i32(a,uint32(l3)+8)
*_i32(a,uint32(b)+20)=o
p= *_i64(a,uint32(l3))
*_i64(a,uint32(b)+12)=p
*_i32(a,uint32(b)+36)=15689
*_i32(a,uint32(b)+28)=15687
*_i32(a,uint32(b)+32)=15688
d=0
b:return d
a:return 0
c:base.MemoryFill(m,b,int32(0),f)
goto d
e:base.MemoryCopy(m,g,l1,c)
goto f
g: *_i32(a,uint32(l0)+48)=b
goto h
}
func Fn24012(m*base.Module,l0 int32)int32{a:=m.M
var n,e,b,o,p,q,f,c,r,s,t,g,u,d,v,h int32
var w,x,y,i,j,k,l,z,A int32
var B int64
n= *_i32(a,uint32(l0)+24)
e= *_i32(a,uint32(n)+52)
if e!=0{goto c
}
d:c= *_i32(a,uint32(l0)+20)
r= *_i32(a,uint32(c))
s= *_i32(a,uint32(r))
B= *_i64(a,uint32(s)+40)
t= *_i32(a,uint32(c)+8)
if t!=0{goto e
}
f:d= *_i32(a,uint32(c)+4)
Fn24014(m,d)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
h= *_i32(a,uint32(d)+52)
if h==0{goto g
}
*_i32(a,uint32(d)+52)=0
x=Fn23062(m,h)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
i= *_i32(a,uint32(d)+44)
if i!=0{goto h
}
j=x
i:k=j
j: *_i32(a,uint32(d)+44)=0
l=k
k:z= *_i32(a,uint32(c))
A= *_i32(a,uint32(z))
*_i64(a,uint32(A)+40)=B
return l
c:b=e
l:o= *_i32(a,uint32(b)+24)
if o!=1{goto b
}
p= *_i32(a,uint32(b))
if p!=l0{goto b
}
q= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+60)=q|32
b:f= *_i32(a,uint32(b)+4)
if f!=0{b=f
goto l
}
goto d
e:g=Fn24026(m,c)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if g!=0{l=g
goto k
}
*_i32(a,uint32(c)+8)=0
goto f
a:return 0
g:w= *_i32(a,uint32(d)+44)
k=w
goto j
h:j=i
goto i
}
func Fn24430(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var p,c,q,r,s,d,t,u,v,w,h,e,x,y,z,i int32
var f,A,B,C,j,g,k,l,n,D,E,o,F,G,H,I int32
var b int32
p=m.G0
c=p-128
m.G0=c
q= *_i32(a,uint32(l0)+4)
if q!=0{goto i
}
j: *_i32(a,uint32(l0)+4)=0
k:d=Fn37931(m,c,128,l1)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
if d==0{goto l
}
A= *_i32(a,uint32(l1)+68)
if A<0{goto m
}
C=Fn37920(m,l1)
a=m.M
j= *_i32(a,uint32(l1))
if C==0{g=j
goto c
}
Fn37921(m,l1)
a=m.M
g=j
c:k=0
*_u8(a,uint32(l2))=uint8(base.B2i32(int32(uint32(g)>>4)&1!=k))
l=Fn37997(m,d)
a=m.M
if l==k{goto d
}
n=Fn25394(m,l0,d,l)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
if n!=0{b=n
goto a
}
d:E= *_i32(a,uint32(l0))
o= *_i32(a,uint32(l0)+4)
if o==0{goto e
}
F=int32(*_u8(a,uint32(o+E-1)))
if F!=10{goto e
}
b=0
a:m.G0=c+128
return b
i:r= *_i32(a,uint32(l0))
s=0
*_u8(a,uint32(r))=uint8(s)
goto j
f:H=Fn25394(m,l0,9843598,1)
a=m.M
I=m.ExcPending
if I==0{b=H
goto a
}
b:return 0
l:u= *_i32(a,uint32(l1)+68)
if u<0{goto n
}
w=Fn37920(m,l1)
a=m.M
h= *_i32(a,uint32(l1))
if w==0{e=h
goto g
}
Fn37921(m,l1)
a=m.M
e=h
g:if int32(uint32(e)>>5)&1!=0{goto o
}
x= *_i32(a,uint32(l1)+68)
if x<0{goto p
}
z=Fn37920(m,l1)
a=m.M
i= *_i32(a,uint32(l1))
if z==0{f=i
goto h
}
Fn37921(m,l1)
a=m.M
f=i
h: *_u8(a,uint32(l2))=uint8(base.B2i32(int32(uint32(f)>>4)&1!=0))
goto d
n:v= *_i32(a,uint32(l1))
e=v
goto g
o:b=26
goto a
p:y= *_i32(a,uint32(l1))
f=y
goto h
m:B= *_i32(a,uint32(l1))
g=B
goto c
e:G=int32(*_u8(a,uint32(l2)))
if G!=1{goto k
}
goto f
goto f
}
func Fn24468(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,b,h,c,i,d,j,k,l,n,o,e,p,f,q,r int32
var s,t,u int32
g=m.G0
b=g-272
m.G0=b
if l2==0{goto a
}
h= *_i32(a,uint32(l2)+8)
c= *_i32(a,uint32(h)+4)
if c==0{goto a
}
i=int32(*_u8(a,uint32(c)+1075))
if i&64==0{goto a
}
d= *_i32(a,uint32(c)+2064)
if d!=0{goto d
}
e:k= *_i32(a,uint32(l2))
l= *_i32(a,uint32(k)+8)
if l<=0{goto a
}
n=Fn24604(m,l1,b+16)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
e=0
*_u8(a,uint32(n+(b+16)))=uint8(e)
p=int32(*_u8(a,uint32(c)+1075))
if p&64==e{goto a
}
f= *_i32(a,uint32(c)+2064)
if f!=0{goto f
}
c:r= *_i32(a,uint32(l2))
s= *_i32(a,uint32(r)+8)
if s<=0{goto a
}
t= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b))=t
*_i32(a,uint32(b)+4)=b+16
Fn24491(m,c,l2,8620646,b)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
a:m.G0=b+272
return 0
d:j= *_i32(a,uint32(d)+4)
if j<=0{goto a
}
goto e
b:return 0
f:q= *_i32(a,uint32(f)+4)
if q<=0{goto a
}
goto c
goto c
}
func Fn24643(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,x,b,f,c,g,y,z,k,A,l,h,B,C,n,D int32
var E,F,o,p,d,q,G,H,r,s,t,I,J,K,u,i int32
var L,N,v,w,e int32
j=0
x=m.G0
b=x-16
m.G0=b
f= *_i32(a,uint32(l0)+8)
c=f+40
g= *_i32(a,uint32(c))
if g==j{goto d
}
y= *_i32(a,uint32(g)+8)
z= *_i32(a,uint32(g)+12)
k=base.B2i32(uint32(z)<=uint32(y))
e:if k!=0{e=j
goto b
}
A= *_i32(a,uint32(l0)+4)
l=0
h=Fn24306(m,A,l1,c,l,l,b+12)
a=m.M
B=m.ExcPending
if B!=0{goto c
}
if h!=0{goto f
}
u=0
i= *_i32(a,uint32(c))
if i==u{goto g
}
L= *_i32(a,uint32(i)+8)
N= *_i32(a,uint32(i)+12)
v=base.B2i32(uint32(N)<=uint32(L))
h:if v!=0{goto i
}
w=81
j:e=w
b:m.G0=b+16
return e
d:k=1
goto e
c:return 0
f:if h!=81{e=h
goto b
}
if l1==0{goto a
}
C=int32(*_u8(a,uint32(l1)+1075))
if C&64==0{goto a
}
n= *_i32(a,uint32(l1)+2064)
if n!=0{goto k
}
l:E= *_i32(a,uint32(l0))
F= *_i32(a,uint32(E)+8)
if F<=0{goto a
}
o=0
p= *_i32(a,uint32(c))
if p==o{goto m
}
d=p
q=o
n:G= *_i32(a,uint32(d)+12)
H= *_i32(a,uint32(d)+8)
r=G+q-H
s= *_i32(a,uint32(d))
if s!=0{d=s
q=r
goto n
}
t=r
o: *_i32(a,uint32(b))=t
Fn24491(m,l1,l0,9249792,b)
a=m.M
I=m.ExcPending
if I!=0{goto c
}
a:J=int32(*_u8(a,uint32(f)+144))
K=J|64
*_u8(a,uint32(f)+144)=uint8(K)
e=81
goto b
k:D= *_i32(a,uint32(n)+4)
if D<=0{goto a
}
goto l
m:t=0
goto o
g:v=1
goto h
i:w=u
goto j
}
func Fn24751(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,b,h,i,j,t,u,k,c,l,d,v,w,n,x,y int32
var z,o,A,B,C,D,E,F,G,H,I,p,q,g,e,f int32
var J,K,r,L int32
var N,O,P int64
s=m.G0
b=s-16
m.G0=b
h=l0+60
i= *_i32(a,uint32(l1)+4)
j=int32(uint32(i)>>6)
t= *_i32(a,uint32(h)+4)
if uint32(j)<uint32(t){goto d
}
e:c=l0+36
l= *_i32(a,uint32(l1)+4)
d=int32(uint32(l)>>6)
v= *_i32(a,uint32(c)+4)
if uint32(v)<=uint32(d){goto c
}
w= *_i32(a,uint32(c))
n=w+d<<3
O= *_i64(a,uint32(n))
*_i64(a,uint32(n))=O|int64(1)<<(uint(base.I64_extend_i32_u(l))%64)
x= *_i32(a,uint32(c)+8)
if uint32(x)<=uint32(d){goto c
}
*_i32(a,uint32(c)+8)=d
c:y= *_i32(a,uint32(l1)+8)
if y!=3{goto f
}
g:q= *_i32(a,uint32(l1)+20)
if q==0{goto a
}
g= *_i32(a,uint32(l1)+4)
if g== -1{goto a
}
e=q+48
f=int32(uint32(g)>>6)
J= *_i32(a,uint32(e)+4)
if uint32(J)<=uint32(f){goto a
}
K= *_i32(a,uint32(e))
r=K+f<<3
P= *_i64(a,uint32(r))
*_i64(a,uint32(r))=P|int64(1)<<(uint(base.I64_extend_i32_u(g))%64)
L= *_i32(a,uint32(e)+8)
if uint32(L)<=uint32(f){goto a
}
*_i32(a,uint32(e)+8)=f
a:m.G0=b+16
return
d:u= *_i32(a,uint32(h))
k=u+j<<3
N= *_i64(a,uint32(k))
*_i64(a,uint32(k))=N&base.I64_rotl(int64(-2),base.I64_extend_i32_u(i))
goto e
f:z=int32(*_u8(a,uint32(l1)+1075))
if z&64==0{goto b
}
o= *_i32(a,uint32(l1)+2064)
if o!=0{goto h
}
C= *(*int32)(unsafe.Add(a,_consts[122]))
if C<=0{goto b
}
i:D= *(*int32)(unsafe.Add(a,_consts[123]))
*_i32(a,uint32(b))=D
Fn24494(m,l1,9158803,b)
a=m.M
E=m.ExcPending
if E!=0{goto j
}
b: *_i32(a,uint32(l1)+8)=3
F= *_i32(a,uint32(l1)+348)
*_i32(a,uint32(l1)+1936)=F
G= *_i32(a,uint32(l1)+296)
*_i32(a,uint32(l1)+1940)=G
H= *_i32(a,uint32(l1)+2164)
I=int32(*_u8(a,uint32(l1)+2163))
if I==4{goto k
}
p=0
l: *_i32(a,uint32(l1)+2164)=H&-65537|p
goto g
h:A= *_i32(a,uint32(o)+4)
if A<=0{goto b
}
B= *(*int32)(unsafe.Add(a,_consts[122]))
if 0<B{goto i
}
goto b
j:return
k:p=65536
goto l
}
func Fn24890(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var u,v,w,f,x,b,y,z,c,A,i,B,d,C,j,D int32
var k,l,n,o,p,q,g,h,E,F,r,G,H,I,J,K int32
var s,L,N,O,t,e,P int32
var Q,R int64
u=m.G0
v=m.G4
if u-v<65536{goto d
}
w=m.G0
m.G0=w-32
f=27
x= *(*int32)(unsafe.Add(a,_consts[124]))
b=m.T0[x].(func(*base.Module,int32,int32)int32)(m,1,144)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if b==0{e=f
goto b
}
z=3
*_u8(a,uint32(b)+141)=uint8(z)
*_i32(a,uint32(b)+76)=16324
*_i32(a,uint32(b)+72)=16325
c=b+88
A=24603156
i=0
*_u16(a,uint32(c)+12)=uint16(i)
*_i64(a,uint32(c)+4)=0
*_i32(a,uint32(c))=A
*_u16(a,uint32(c)+16)=uint16(i)
B=int32(*(*uint16)(unsafe.Add(a,_consts[125])))
*_u16(a,uint32(c)+14)=uint16(B)
d= *_i32(a,uint32(l0)+304)
C=int32(*_u8(a,uint32(c)+18))
j=1
D=C&248|j
*_u8(a,uint32(c)+18)=uint8(D)
if d==j{goto c
}
k=3
l=64
n=d<<2
o=d<<(uint(k)%32)&l|((0-d&1)&k|n&8)
if d&l!=0{goto e
}
p=o
f:q=p|n&16
if q==0{goto c
}
*_u16(a,uint32(c)+14)=uint16(q)
c:g=b+108
*_i32(a,uint32(g)+12)=65536
*_i32(a,uint32(g)+8)=0
*_i64(a,uint32(g))=0
h=l0+1096
Fn25425(m,h)
a=m.M
*_i32(a,uint32(b))=0
Q= *_i64(a,uint32(h))
*_i64(a,uint32(b)+16)=Q
R= *_i64(a,uint32(h)+8)
*_i64(a,uint32(b)+24)=R
E=int32(*_u8(a,uint32(b)+80))
F=E|2
*_u8(a,uint32(b)+80)=uint8(F)
r=65536
Fn25391(m,b+32,r)
a=m.M
Fn25391(m,b+48,r)
a=m.M
G=int32(*_u8(a,uint32(b)+80))
H=G|1
*_u8(a,uint32(b)+80)=uint8(H)
I=Fn25190(m,l1,8746239,b,16326)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I!=0{e=f
goto b
}
K= *(*int32)(unsafe.Add(a,_consts[124]))
s=m.T0[K].(func(*base.Module,int32,int32)int32)(m,1,44)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if s==0{e=f
goto b
}
N=Fn24522(m,l0,8398622,s,16327)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N!=0{goto g
}
t=0
h:e=t
b:P=m.G0
m.G0=P+32
return e
d:base.Wasm_trap_unreachable()
for{}
a:return 0
e:p=o|384
goto f
g:t=27
goto h
}
func Fn24896(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,v,b,w,x,y,c,i,z,A,j,k,q,B,r,s int32
var t,l,n,C,o,u,f,D,E,F,G,H,g,p,I,J int32
var K,L,N,O,P,d int32
var h int64
_=x
e=0
v=m.G0
b=v-16
m.G0=b
if l0==e{d=e
goto a
}
w=Fn37997(m,l0)
a=m.M
x=9595540
y=m.G0
c=y-32
m.G0=c
i=int32(*(*uint8)(unsafe.Add(a,_consts[126])))
if i!=0{goto g
}
h:A=Fn37989(m,l0,base.I32_extend8_s(i))
a=m.M
f=A
c:m.G0=c+32
if w==f-l0{goto i
}
*_i32(a,uint32(b)+12)=2000
*_i32(a,uint32(b)+8)=0
*_i64(a,uint32(b))=0
if l1==0{goto j
}
k:g=l0
l:p=int32(*_u8(a,uint32(g)))
if p==34{goto d
}
if p==92{goto d
}
if p!=0{goto e
}
if l1==0{goto m
}
f:K= *_i32(a,uint32(b))
d=K
a:m.G0=b+16
return d
n:h=0
*_i64(a,uint32(c)+24)=h
*_i64(a,uint32(c)+16)=h
*_i64(a,uint32(c)+8)=h
*_i64(a,uint32(c))=h
j=9595541
k=i
o:q=c+int32(uint32(k)>>3)&28
B= *_i32(a,uint32(q))
r=1
*_i32(a,uint32(q))=int32(int64(B)|int64(r<<(uint(k)%32)))
s=int32(*_u8(a,uint32(j)))
if s!=0{j=j+r
k=s
goto o
}
t=int32(*_u8(a,uint32(l0)))
if t==0{f=l0
goto c
}
l=l0
n=t
p:C= *_i32(a,uint32(c+int32(uint32(n)>>3)&28))
if int32(uint32(C)>>(uint(n)%32))&1!=0{f=l
goto c
}
o=l+1
u=int32(*_u8(a,uint32(o)))
if u!=0{l=o
n=u
goto p
}
f=o
goto c
g:z=int32(*(*uint8)(unsafe.Add(a,_consts[127])))
if z!=0{goto n
}
goto h
i:D= *(*int32)(unsafe.Add(a,_consts[128]))
E=m.T0[D].(func(*base.Module,int32)int32)(m,l0)
a=m.M
F=m.ExcPending
if F==0{d=E
goto a
}
b:return 0
j:G=Fn25394(m,b,9599225,1)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
if G!=0{d=e
goto a
}
goto k
q:d=e
goto a
e:O=Fn25394(m,b,g,1)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
if O==0{g=g+1
goto l
}
goto q
d:L=Fn25394(m,b,9165863,1)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
if L!=0{d=e
goto a
}
goto e
m:I=Fn25394(m,b,9599225,1)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
if I!=0{d=e
goto a
}
goto f
goto f
}
func Fn25019(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var j,k,l,c,f,g,n,h,e,o,p,q,r,b,s,i int32
var t,u,v,w,d int32
j=m.G0
k=m.G4
if j-k<65536{goto d
}
l=m.G0
c=l-16
m.G0=c
f= *_i32(a,uint32(l0)+200)
if f!=0{e=f
goto b
}
g=Fn25020(m,l0)
a=m.M
n=m.ExcPending
if n!=0{goto c
}
if g!=0{d=g
goto a
}
h= *_i32(a,uint32(l0)+200)
if h!=0{e=h
goto b
}
b=23
e:s=int32(*_u8(a,uint32(l0)+1075))
if s&64==0{d=b
goto a
}
i= *_i32(a,uint32(l0)+2064)
if i!=0{goto f
}
v= *(*int32)(unsafe.Add(a,_consts[129]))
if v<=0{d=b
goto a
}
g: *_i32(a,uint32(c)+8)=b
*_i32(a,uint32(c)+4)=l3
*_i32(a,uint32(c))=l1
Fn24496(m,l0,9103986,c)
a=m.M
w=m.ExcPending
if w!=0{goto c
}
d=b
a:m.G0=c+16
return d
d:base.Wasm_trap_unreachable()
for{}
b:o= *_i32(a,uint32(e))
p= *_i32(a,uint32(o)+16)
q=m.T0[p].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,e,l1,l2,l3)
a=m.M
r=m.ExcPending
if r==0{b=q
goto e
}
c:return 0
f:t= *_i32(a,uint32(i)+4)
if t<=0{d=b
goto a
}
u= *(*int32)(unsafe.Add(a,_consts[129]))
if 0<u{goto g
}
d=b
goto a
}
func Fn25120(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,g,d,h,f,e,i,j int32
var k,l,n,o int64
c= *_i32(a,uint32(l0)+1952)
b=Fn37997(m,c)
a=m.M
g=4
*_u8(a,uint32(l1)+458)=uint8(g)
if 14<=uint32(b){goto b
}
if uint32(b)<11{goto a
}
c:e=b+c-11
n= *_i64(a,uint32(e))
o= *_i64(a,uint32(e+3))
if n^7165013037855763771|(o^8387237851464295780)!=0{goto a
}
i= *_i32(a,uint32(l0)+2164)
*_i32(a,uint32(l0)+2164)=i& -8193
j=0
*_u8(a,uint32(e))=uint8(j)
a:return 0
b:d=b+c-14
k= *_i64(a,uint32(d))
l= *_i64(a,uint32(d+6))
if k^7308846750954908987|(l^7595711593744459118)!=0{goto c
}
h= *_i32(a,uint32(l0)+2164)
*_i32(a,uint32(l0)+2164)=h|8192
f=0
*_u8(a,uint32(d))=uint8(f)
return f
}
func Fn25182(m*base.Module,l0 int32)int32{a:=m.M
var s,b,t,u,v,d,l,c,w,i,n,o,x,j,p,f int32
var y,z,A,B,C,g,D,h,E,F,G,H,I,J int32
var q,e,k,r int64
s= *(*int32)(unsafe.Add(a,_consts[124]))
b=m.T0[s].(func(*base.Module,int32,int32)int32)(m,1,2384)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if b==0{goto b
}
q= -1
*_i64(a,uint32(b)+1568)=q
*_i64(a,uint32(b))= -1059136595
*_i64(a,uint32(b)+80)=q
*_i32(a,uint32(b)+88)= -1
u=int32(*_u8(a,uint32(b)+1564))
v=u|1
*_u8(a,uint32(b)+1564)=uint8(v)
d=b+96
l=0
*_i32(a,uint32(d)+20)=l
*_i32(a,uint32(d)+12)=16452
*_i32(a,uint32(d)+8)=16149
*_i32(a,uint32(d)+4)=16148
*_i32(a,uint32(d))=l
*_i32(a,uint32(d)+16)=23
c=b+804
*_i32(a,uint32(c)+60)=0
e=0
*_i64(a,uint32(c)+52)=e
*_i64(a,uint32(c)+44)=e
*_i64(a,uint32(c)+36)=e
*_i64(a,uint32(c)+28)=e
*_i64(a,uint32(c)+20)=e
*_i64(a,uint32(c)+12)=e
w=3
*_u8(a,uint32(c)+62)=uint8(w)
*_i32(a,uint32(c)+8)=b+856
*_i32(a,uint32(c)+4)=b+848
*_i32(a,uint32(c))=b+816
i=b+1600
*_i32(a,uint32(i)+12)=102400
*_i32(a,uint32(i)+8)=0
*_i64(a,uint32(i))=0
n=b+1960
*_i32(a,uint32(n)+8)=0
*_i64(a,uint32(n))=0
o=b+1972
*_i32(a,uint32(o)+8)=0
*_i64(a,uint32(o))=0
base.MemoryFill(m,b+120,int32(0),int32(160))
Fn24530(m,b)
a=m.M
x=m.ExcPending
if x==0{j=b+1996
p=0
*_i32(a,uint32(j)+8)=p
*_i32(a,uint32(j)+12)=p
*_i64(a,uint32(j))=0
f=b+2068
Fn25391(m,f,131072)
a=m.M
*_i32(a,uint32(f)+16)=0
y=int32(*_u8(a,uint32(f)+20))
z=y&254
*_u8(a,uint32(f)+20)=uint8(z)
A= *(*int32)(unsafe.Add(a,_consts[130]))
*_i32(a,uint32(b)+296)=A
B= *(*int32)(unsafe.Add(a,_consts[131]))
*_i32(a,uint32(b)+292)=B
C= *(*int32)(unsafe.Add(a,_consts[73]))
*_i32(a,uint32(b)+280)=C
Fn25162(m,b+804)
a=m.M
*_i32(a,uint32(b)+348)=16193
*_i32(a,uint32(b)+336)=16413
k= -1
*_i64(a,uint32(b)+448)=k
g=0
*_i32(a,uint32(b)+400)=g
*_u8(a,uint32(b)+1067)=uint8(g)
D=30
*_u16(a,uint32(b)+1044)=uint16(D)
*_i64(a,uint32(b)+328)=k
h=1
*_u8(a,uint32(b)+1061)=uint8(h)
*_u8(a,uint32(b)+1058)=uint8(h)
r=60000
*_i64(a,uint32(b)+728)=r
*_i32(a,uint32(b)+720)=86400
*_i32(a,uint32(b)+304)=h
E= *_i32(a,uint32(b)+1072)
*_i32(a,uint32(b)+1072)=E&-1966097|1441792
Fn25340(m,b+520)
a=m.M
Fn25340(m,b+616)
a=m.M
*_i32(a,uint32(b)+308)=h
*_i32(a,uint32(b)+716)=83886080
*_i64(a,uint32(b)+920)=15
*_i64(a,uint32(b)+912)=k
*_i32(a,uint32(b)+900)=420
*_i64(a,uint32(b)+796)=2121713844223
F= *_i32(a,uint32(b)+1076)
*_i32(a,uint32(b)+1076)=F|1572864
Fn25060(m,b,32)
a=m.M
Fn25060(m,b,250)
a=m.M
*_i32(a,uint32(b)+940)=g
*_i64(a,uint32(b)+932)=0
G=1000
*_u16(a,uint32(b)+1046)=uint16(G)
*_i32(a,uint32(b)+1032)=9
*_i64(a,uint32(b)+1024)=257698037820
H=16
*_u8(a,uint32(b)+1070)=uint8(H)
*_i64(a,uint32(b)+736)=281474976727040
*_i64(a,uint32(b)+1000)=r
*_i64(a,uint32(b)+968)=200
*_u8(a,uint32(b)+1068)=uint8(g)
*_i64(a,uint32(b)+440)=86400000
*_i64(a,uint32(b)+432)=118000
*_i64(a,uint32(b)+1036)=5
I= *_i32(a,uint32(b)+1076)
*_i32(a,uint32(b)+1076)=I&-29361925|1028
J= *_i32(a,uint32(b)+1072)
*_i32(a,uint32(b)+1072)=J&-2098241|64
*_i32(a,uint32(l0))=b
return 0
}
a:return 0
b:return 27
}
func Fn25350(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,d,o,p,b,q,r,s,e,i,t,j,f,k,u,g int32
var v,h,l int32
var c int64
*_i32(a,uint32(l1))=0
n= *(*int32)(unsafe.Add(a,_consts[124]))
d=m.T0[n].(func(*base.Module,int32,int32)int32)(m,l0,112)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if d!=0{goto c
}
l=27
d:return l
a:return 0
c:p= *(*int32)(unsafe.Add(a,_consts[124]))
b=m.T0[p].(func(*base.Module,int32,int32)int32)(m,1,52)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if b==0{goto e
}
*_i32(a,uint32(b))=922961
*_i32(a,uint32(b)+8)=l0
*_i64(a,uint32(b)+12)=4295053696
*_i32(a,uint32(b)+4)=d
if l0!=0{goto f
}
b:g=b+20
v=m.G0
h=v-32
c=0
*_i64(a,uint32(h)+8)=c
*_i64(a,uint32(g))=c
*_i64(a,uint32(h)+16)=c
*_i64(a,uint32(g)+8)=c
*_i64(a,uint32(h)+24)=c
*_i64(a,uint32(g)+16)=c
*_i32(a,uint32(l1))=b
l=0
goto d
e:r= *(*int32)(unsafe.Add(a,_consts[132]))
m.T0[r].(func(*base.Module,int32))(m,d)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
return 27
f:e=100
i=0
g:t= *_i32(a,uint32(b)+4)
j=t+e
*_i32(a,uint32(j))=2
f=j-88
*_i32(a,uint32(f)+8)=16532
*_i32(a,uint32(f)+12)=0
*_i64(a,uint32(f))=0
k=i+1
u= *_i32(a,uint32(b)+8)
if uint32(k)<uint32(u){e=e+112
i=k
goto g
}
goto b
goto b
}
func Fn25384(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var h,b,c,i,d,j,k,l,e,n,f,o,g,p int32
h=m.G0
b=h-16
m.G0=b
if l0==0{goto a
}
c= *_i32(a,uint32(l1)+16)
if c==l2{goto a
}
i=int32(*_u8(a,uint32(l0)+1075))
if i&64==0{goto a
}
d= *_i32(a,uint32(l0)+2064)
if d!=0{goto b
}
l= *(*int32)(unsafe.Add(a,_consts[133]))
if l<=0{goto a
}
c:e=9844351
if uint32(c)<=59{goto d
}
f=e
e:if uint32(l2)<=59{goto f
}
g=e
g: *_i32(a,uint32(b)+4)=g
*_i32(a,uint32(b))=f
Fn24501(m,l0,9158798,b)
a=m.M
p=m.ExcPending
if p!=0{goto h
}
a: *_i32(a,uint32(l1)+16)=l2
m.G0=b+16
return
b:j= *_i32(a,uint32(d)+4)
if j<=0{goto a
}
k= *(*int32)(unsafe.Add(a,_consts[133]))
if 0<k{goto c
}
goto a
d:n= *_i32(a,uint32(c<<2)+uint32(_consts[134]))
f=n
goto e
f:o= *_i32(a,uint32(l2<<2)+uint32(_consts[134]))
g=o
goto g
h:return
}
func Fn25408(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,b,h,o,c,i,d,p,j,k,l,q,r,s,t,e int32
var u,v,f,w,x,g int32
_=r
n=m.G0
b=n-16
m.G0=b
if l2==0{goto e
}
h= *(*int32)(unsafe.Add(a,_consts[38]))
o=0
*_u8(a,uint32(l1))=uint8(o)
c=Fn37789(m,l0)
a=m.M
i=Fn37997(m,c)
a=m.M
if uint32(l2)<=uint32(i){goto f
}
j=i+1
if j!=0{goto g
}
h:k=0
i:l=k
j:if uint32(l2)<36{goto a
}
if l==0{goto a
}
q=int32(*_u8(a,uint32(l1)))
if q!=0{goto a
}
*_i32(a,uint32(b))=l0
r=Fn24725(m,l1,l2,9097492,b)
a=m.M
s=m.ExcPending
if s!=0{goto k
}
a:t=Fn37997(m,l1)
a=m.M
e=Fn37984(m,l1,10,t+1)
a=m.M
if e==0{goto b
}
if e-l1<2{goto b
}
u=0
*_u8(a,uint32(e))=uint8(u)
b:v=Fn37997(m,l1)
a=m.M
f=Fn37984(m,l1,13,v+1)
a=m.M
if f==0{goto c
}
if f-l1<=0{goto c
}
w=0
*_u8(a,uint32(f))=uint8(w)
c:x= *(*int32)(unsafe.Add(a,_consts[38]))
if x==h{g=l1
goto d
}
*(*int32)(unsafe.Add(a,_consts[38]))=h
g=l1
d:m.G0=b+16
return g
e:g=0
goto d
f:if l2==0{k=68
goto i
}
d=l2-1
if d!=0{goto l
}
m:p=0
*_u8(a,uint32(l1+d))=uint8(p)
l=68
goto j
l:base.MemoryCopy(m,l1,c,d)
goto m
g:base.MemoryCopy(m,l1,c,j)
goto h
k:return 0
}
func Fn25435(m*base.Module,l0 int32,l1 int64)int32{a:=m.M
var p,d,e,f,q,g,r,h,b,s,t,i,j,k,u int32
var v,l,c,n,o,w int64
p= *_i32(a,uint32(l0)+24)
if p==0{goto a
}
d= *_i32(a,uint32(l0)+4)
v= *_i64(a,uint32(l0)+16)
l=v^l1
c=33
n=(int64(uint64(l)>>(uint(c)%64))^l)* -49064778989728563
o=(int64(uint64(n)>>(uint(c)%64))^n)* -4265267296055464877
e= *_i32(a,uint32(l0)+28)
f=base.I32_wrap_i64(int64(uint64(int64(uint64(o)>>(uint(c)%64))^o)>>(uint(base.I64_extend_i32_u(64-e))%64)))
q= *_i32(a,uint32(d+f<<2))
if q==0{goto a
}
g= -1
r= *_i32(a,uint32(l0))
h=1
b=f
b:w= *_i64(a,uint32(r+b<<3))
if l1==w{goto c
}
i=1
j=h+i
k=(b+i)&int32(int64(g<<(uint(e)%32))^int64(g))
u= *_i32(a,uint32(d+k<<2))
if uint32(j)<=uint32(u){h=j
b=k
goto b
}
a:return 0
c:s= *_i32(a,uint32(l0)+8)
t= *_i32(a,uint32(s+b<<2))
return t
}
func Fn25605(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,n,b,f,o,p,q,r,s,c,d,i,t,j,u,g int32
var v,w,k,x,y,h int32
var z,A,l,B,C int64
e=0
n=m.G0
b=n-96
m.G0=b
f=Fn18468(m,e,9324027,e)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if f==0{h=e
goto b
}
p=Fn18458(m,f)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(l0))=p
Fn18470(m,f)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(l0))
if s==0{h=e
goto b
}
c=b+32
*_i32(a,uint32(c)+16)= -1
*_i32(a,uint32(c)+12)=l2
*_i32(a,uint32(c)+8)=l1
*_i32(a,uint32(c)+4)=5
*_i32(a,uint32(c))=8418371
d=b+12
i=0
if l3==i{j=i
goto c
}
t=Fn37997(m,l3)
a=m.M
j=t
c: *_i32(a,uint32(d)+16)= -1
*_i32(a,uint32(d)+12)=j
*_i32(a,uint32(d)+8)=l3
*_i32(a,uint32(d)+4)=4
*_i32(a,uint32(d))=8464842
u= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+68)=u
z= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+60)=z
A= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+52)=A
g=b+12
*_i32(a,uint32(g)+16)=0
l=0
*_i64(a,uint32(g)+8)=l
*_i64(a,uint32(g))=l
v= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+88)=v
B= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+80)=B
C= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+72)=C
w= *_i32(a,uint32(l0))
k=0
x=Fn18462(m,w,k,k,b+32)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
h=x
b:m.G0=b+96
return h
a:return 0
}
func Fn25679(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var t,u,l,b,n,e,v,o,w,x,h,i,y,z,L,A int32
var N,B,C,f,p,c,D,q,d,r,g,E,s,F,G,j int32
var k,H,I,O,J,P,K int32
if l0==0{goto a
}
if l2==0{goto a
}
if uint32(l1)<=uint32(l3-1){goto a
}
if l3==0{goto f
}
t=int32(*_u8(a,uint32(l0)))
if t==0{goto g
}
u=1
l=l0+u
b=l2
n=l3-u
e=t
h:v=int32(*_u8(a,uint32(b)))
if e!=v{h=b
i=e
goto b
}
if v==0{h=b
i=e
goto b
}
if n==0{h=b
i=e
goto b
}
o=1
w=b+o
x=int32(*_u8(a,uint32(l)))
if x!=0{l=l+o
b=w
n=n-o
e=x
goto h
}
h=w
i=0
b:y=h
z=i
i:L=int32(*_u8(a,uint32(y)))
A=z-L
j:if A!=0{goto d
}
if l1==l3{goto k
}
N=int32(*_u8(a,uint32(l0+l3)))
if N!=44{goto d
}
return l0
a:return 0
d:B=Fn37982(m,l0,44,l1)
a=m.M
if B==0{goto a
}
C=l0+l1
f=B
l:if f==C{goto a
}
p=C-f
if uint32(l1)<uint32(p){goto a
}
if uint32(p)<=uint32(l3){goto a
}
c=f+1
if l3==0{goto m
}
D=int32(*_u8(a,uint32(c)))
if D==0{goto n
}
q=f+2
d=l2
r=l3-1
g=D
o:E=int32(*_u8(a,uint32(d)))
if g!=E{j=d
k=g
goto c
}
if E==0{j=d
k=g
goto c
}
if r==0{j=d
k=g
goto c
}
s=1
F=d+s
G=int32(*_u8(a,uint32(q)))
if G!=0{q=q+s
d=F
r=r-s
g=G
goto o
}
j=F
k=0
c:H=j
I=k
p:O=int32(*_u8(a,uint32(H)))
J=I-O
q:if J!=0{goto e
}
if l1==c+(l3-l0){goto r
}
P=int32(*_u8(a,uint32(l3+c)))
if P!=44{goto e
}
return c
f:A=0
goto j
g:y=l2
z=0
goto i
k:return l0
e:K=Fn37982(m,c,44,p-1)
a=m.M
if K!=0{f=K
goto l
}
goto a
m:J=0
goto q
n:H=l2
I=0
goto p
r:return c
}
func Fn25852(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,i,b,c,j,y,z,A,k,l,B,C,D,n,o,E int32
var F,G,p,q,H,I,J,f,r,s,t,u,v,w,e,g int32
var K,L,N,h,x int32
d= *_i32(a,uint32(l0)+4)
if d==0{goto a
}
i=d&3
if 4<=uint32(d){goto b
}
u=l1
v=l2
c:w=i
e=u
g=v
d:K=int32(*_u8(a,uint32(g)))
L=int32(*_u8(a,uint32(e)))
N=K+L
*_u8(a,uint32(e))=uint8(N)
h=1
x=w-h
if x!=0{w=x
e=e+h
g=g+h
goto d
}
a:return
b:b=l1
c=l2
j=d& -4
e:y=int32(*_u8(a,uint32(c)))
z=int32(*_u8(a,uint32(b)))
A=y+z
*_u8(a,uint32(b))=uint8(A)
k=1
l=b+k
B=int32(*_u8(a,uint32(c+k)))
C=int32(*_u8(a,uint32(l)))
D=B+C
*_u8(a,uint32(l))=uint8(D)
n=2
o=b+n
E=int32(*_u8(a,uint32(c+n)))
F=int32(*_u8(a,uint32(o)))
G=E+F
*_u8(a,uint32(o))=uint8(G)
p=3
q=b+p
H=int32(*_u8(a,uint32(c+p)))
I=int32(*_u8(a,uint32(q)))
J=H+I
*_u8(a,uint32(q))=uint8(J)
f=4
r=c+f
s=b+f
t=j-f
if t!=0{b=s
c=r
j=t
goto e
}
if i==0{goto a
}
u=s
v=r
goto c
}
func Fn25866(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var r,b,g,s,h,i,j,t,k,u,v,d,w,x,e,l int32
var n,c,o,f,p,y,z,q int32
r=m.G0
b=r-16
m.G0=b
if l0!=0{goto c
}
d:d=0
w=Fn25846(m,l0,d,d)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
if w==0{goto e
}
q=d
f:m.G0=b+16
return q
c:g=8
Fn25836(m,l0,b+g,g)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
h=8
i= *_i32(a,uint32(l0)+220)
j=768
t=int32(*_u8(a,uint32(l0)+391))
if t&32!=0{goto g
}
k=base.B2i32(i&2048==0)
h:if k==0{goto i
}
u= *_i32(a,uint32(l0)+416)
v=Fn14991(m,u,b+h,h)
a=m.M
*_i32(a,uint32(l0)+416)=v
i:goto d
b:return 0
g:k=base.B2i32(i&j!=j)
goto h
e:e= *_i32(a,uint32(b)+8)
l=16
n= -16711936
c=8
o=int32(uint32((e^base.I32_rotr(e,l))&n)>>(uint(c)%32))^base.I32_rotr(e,c)
f= *_i32(a,uint32(b)+12)
p=int32(uint32((f^base.I32_rotr(f,l))&n)>>(uint(c)%32))^base.I32_rotr(f,c)
if l0==0{goto a
}
if l1==0{goto a
}
if p|o<0{goto j
}
*_i32(a,uint32(l1)+60)=p
*_i32(a,uint32(l1)+56)=o
z= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+8)=z|262144
a:q=3
goto f
j:Fn25817(m,l0,8501072)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
goto a
goto a
}
func Fn25938(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,k,l,q,d,n,o,r,s,c,t,b,u,v,e,g int32
var h,w,x,p,y,i int32
var j,z,A int64
f= *_i32(a,uint32(l0)+156)
if 153391688<uint32(f){goto d
}
k=f+1
l=k*28
if l==0{goto e
}
q=Fn38022(m,l)
a=m.M
d=q
f:if d==0{goto g
}
n= *_i32(a,uint32(l0)+156)
if n==0{goto a
}
o=n*28
if o==0{goto a
}
r= *_i32(a,uint32(l0)+152)
base.MemoryCopy(m,d,r,o)
a:s= *_i32(a,uint32(l0)+152)
Fn38023(m,s)
a=m.M
*_i32(a,uint32(l0)+156)=k
*_i32(a,uint32(l0)+152)=d
c=d+f*28
*_i32(a,uint32(c)+24)=0
j=0
*_i64(a,uint32(c)+16)=j
*_i64(a,uint32(c)+8)=j
*_i64(a,uint32(c))=j
t= *_i32(a,uint32(l1))
*_i32(a,uint32(c))=t
z= *_i64(a,uint32(l2))
*_i64(a,uint32(c)+4)=z
A= *_i64(a,uint32(l2)+8)
*_i64(a,uint32(c)+12)=A
b=c+20
if l4!=0{goto h
}
y= *_i32(a,uint32(b))
Fn38023(m,y)
a=m.M
*_i64(a,uint32(b))=0
i:i=0
b:return i
d:return 24
e:d=0
goto f
g:return 26
h:u= *_i32(a,uint32(b)+4)
if l4==u{goto j
}
e=Fn25953(m,l4)
a=m.M
if e==0{goto k
}
g= *_i32(a,uint32(b)+4)
if g==0{goto c
}
if uint32(g)<uint32(l4){goto l
}
h=l4
m:if h==0{goto c
}
w= *_i32(a,uint32(b))
base.MemoryCopy(m,e,w,h)
c:x= *_i32(a,uint32(b))
Fn38023(m,x)
a=m.M
*_i32(a,uint32(b)+4)=l4
*_i32(a,uint32(b))=e
p=e
n:if l4==0{goto i
}
base.MemoryCopy(m,p,l3,l4)
i=0
goto b
j:v= *_i32(a,uint32(b))
p=v
goto n
k:i=26
goto b
l:h=g
goto m
}
func Fn25977(m*base.Module,l0 int32){a:=m.M
var n,b,G,d,H,e,c,o,p,f,q,I,g,J,K,L int32
var h,r,s,t,N,u,i,v,j,w,k,x,l,y int32
var z,A,B,C,D,E,F int64
n= *_i32(a,uint32(l0))
if n!=0{Fn38023(m,n)
a=m.M
}else{}
z=0
*_i64(a,uint32(l0)+8)=z
*_i64(a,uint32(l0))=z
b=l0+16
G= *_i32(a,uint32(l0)+24)
if G!=0{d=0
for{H= *_i32(a,uint32(b))
e=H+d*20
c=e+4
o= *_i32(a,uint32(e)+12)
if o!=0{p=o
f=24
q=0
for{I= *_i32(a,uint32(c))
g=I+f
J= *_i32(a,uint32(g-20))
if J!=0{K= *_i32(a,uint32(g))
Fn38023(m,K)
a=m.M
*_i64(a,uint32(g))=0
L= *_i32(a,uint32(e)+12)
h=L
}else{h=p
}
r=q+1
if uint32(r)<uint32(h){p=h
f=f+72
q=r
continue
}
break
break
}
}else{}
s= *_i32(a,uint32(c))
if s!=0{Fn38023(m,s)
a=m.M
}else{}
A=0
*_i64(a,uint32(c)+8)=A
*_i64(a,uint32(c))=A
t=d+1
N= *_i32(a,uint32(l0)+24)
if uint32(t)<uint32(N){d=t
continue
}
break
break
}
}else{}
u= *_i32(a,uint32(b))
if u!=0{Fn38023(m,u)
a=m.M
}else{}
B=0
*_i64(a,uint32(b)+8)=B
*_i64(a,uint32(b))=B
i=l0+32
v= *_i32(a,uint32(i))
if v!=0{Fn38023(m,v)
a=m.M
}else{}
C=0
*_i64(a,uint32(i)+8)=C
*_i64(a,uint32(i))=C
j=l0+48
w= *_i32(a,uint32(j))
if w!=0{Fn38023(m,w)
a=m.M
}else{}
D=0
*_i64(a,uint32(j)+8)=D
*_i64(a,uint32(j))=D
k=l0- -64
x= *_i32(a,uint32(k))
if x!=0{Fn38023(m,x)
a=m.M
}else{}
E=0
*_i64(a,uint32(k)+8)=E
*_i64(a,uint32(k))=E
l=l0+80
y= *_i32(a,uint32(l))
if y!=0{Fn38023(m,y)
a=m.M
}else{}
F=0
*_i64(a,uint32(l)+8)=F
*_i64(a,uint32(l))=F
Fn38023(m,l0)
a=m.M
return
}
func Fn25980(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var g,a,e,c,h,i,j,k,l,n,o,p,q,r,s,t int32
var u,v,f,w,x,d int32
g=m.G0
a=g-48
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+24))=l1
*(*int32)(unsafe.Add(b,uint32(a)+20))=l0
e=a+28
*(*int32)(unsafe.Add(b,uint32(e)+16))=9159039
*(*int32)(unsafe.Add(b,uint32(e)+12))=l3
*(*int64)(unsafe.Add(b,uint32(e)+4))=0
*(*int32)(unsafe.Add(b,uint32(e)))=a+20
c=0
h=Fn26013(m,a+28,c)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
if h==0{d=c
goto b
}
j=Fn26004(m,a+28,a+16)
b=m.M
k=m.ExcPending
if k!=0{goto a
}
if j==0{d=c
goto b
}
l= *(*int32)(unsafe.Add(b,uint32(a)+16))
if l!=0{goto c
}
o=Fn26001(m,a+28,l2,4)
b=m.M
p=m.ExcPending
if p!=0{goto a
}
if o==0{d=c
goto b
}
q=Fn26004(m,a+28,a+12)
b=m.M
r=m.ExcPending
if r!=0{goto a
}
if q==0{d=c
goto b
}
s=Fn26004(m,a+28,a+12)
b=m.M
t=m.ExcPending
if t!=0{goto a
}
if s==0{d=c
goto b
}
u=Fn26004(m,a+28,a+12)
b=m.M
v=m.ExcPending
if v!=0{goto a
}
if u==0{d=c
goto b
}
f=0
w=Fn26009(m,a+28,f,f)
b=m.M
x=m.ExcPending
if x!=0{goto a
}
d=base.B2i32(w!=0)
b:m.G0=a+48
return d
a:return 0
c:Fn25952(m,l3,8698207,0)
b=m.M
n=m.ExcPending
if n!=0{goto a
}
d=c
goto b
}
func Fn26050(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var a9,n,U,V,W,o,X,z,p,A,ba,Y,B,Z,bb,bc int32
var aa,ab,bd,be,f,bf,ac,ad,q,ae,bg,af,C,ag,bh,bi int32
var bj,bk,bl,g,bm,ah,ai,r,aj,bn,ak,D,al,bo,bp,bq int32
var br,bs,h,bt,am,an,s,ao,bu,ap,E,aq,bv,bw,bx,by int32
var bz,i,bA,F,ar,bB,t,G,c,as,H,bC,at,au,I,av int32
var bD,bE,aw,ax,bF,bG,bH,ay,bI,J,az,aA,u,aB,bJ,bK int32
var aC,bL,aD,K,aE,bM,aF,aG,aH,v,L,bN,w,N,d,aI int32
var O,bO,aJ,aK,P,aL,bP,bQ,aM,aN,bR,bS,bT,aO,bU,Q int32
var aP,aQ,x,aR,bV,bW,aS,bX,aT,R,aU,bY,aV,aW,aX,j int32
var aY,bZ,aZ,b0,b1,b2,S,y,a0,b3,k,a1,b4,b5,b6,b7 int32
var b8,b9,a2,a3,l,a4,a5,ca,cb,a6,cc,a7,T,a8,e,b int32
a9=m.G0
n=a9-16
m.G0=n
if l4!=0{goto j
}
k:V=0
W=Fn26018(m,l0,8651376,V,-1,V,n+12)
a=m.M
if W!=0{b=W
goto a
}
o=4
X=26
z= *_i32(a,uint32(l0)+4)
if uint32(z^-1)<uint32(o){f=X
goto c
}
p=o+z
A= *_i32(a,uint32(l0))
ba= *_i32(a,uint32(A)+4)
if uint32(ba)<uint32(p){goto l
}
aa=z
ab=A
m:bd= *_i32(a,uint32(ab))
base.MemoryCopy(m,bd+aa,int32(8426646),o)
be= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=be+o
f=0
c:if f!=0{b=f
goto a
}
bf=int32(*_u16(a,uint32(l2)+76))
ac=26
ad= *_i32(a,uint32(l0)+4)
if 4294967293<uint32(ad){g=ac
goto d
}
q=ad+2
ae= *_i32(a,uint32(l0))
bg= *_i32(a,uint32(ae)+4)
if uint32(bg)<uint32(q){goto n
}
o:bh=Fn2321(m,bf)
a=m.M
bi= *_i32(a,uint32(l0))
bj= *_i32(a,uint32(bi))
bk= *_i32(a,uint32(l0)+4)
*_u16(a,uint32(bj+bk))=uint16(bh)
bl= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=bl+2
g=0
d:if g!=0{b=g
goto a
}
bm=int32(*_u16(a,uint32(l2)+78))
ah=26
ai= *_i32(a,uint32(l0)+4)
if 4294967293<uint32(ai){h=ah
goto e
}
r=ai+2
aj= *_i32(a,uint32(l0))
bn= *_i32(a,uint32(aj)+4)
if uint32(bn)<uint32(r){goto p
}
q:bo=Fn2321(m,bm)
a=m.M
bp= *_i32(a,uint32(l0))
bq= *_i32(a,uint32(bp))
br= *_i32(a,uint32(l0)+4)
*_u16(a,uint32(bq+br))=uint16(bo)
bs= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=bs+2
h=0
e:if h!=0{b=h
goto a
}
bt=int32(*_u16(a,uint32(l2)+80))
am=26
an= *_i32(a,uint32(l0)+4)
if 4294967293<uint32(an){i=am
goto f
}
s=an+2
ao= *_i32(a,uint32(l0))
bu= *_i32(a,uint32(ao)+4)
if uint32(bu)<uint32(s){goto r
}
s:bv=Fn2321(m,bt)
a=m.M
bw= *_i32(a,uint32(l0))
bx= *_i32(a,uint32(bw))
by= *_i32(a,uint32(l0)+4)
*_u16(a,uint32(bx+by))=uint16(bv)
bz= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=bz+2
i=0
f:if i!=0{b=i
goto a
}
bA= *_i32(a,uint32(l2)+16)
F=1
ar=base.B2i32(bA==F)
if int32(uint32(ar)>>(uint(F)%32))==0{goto t
}
L=24
u:if L!=0{b=L
goto a
}
bN= *_i32(a,uint32(l0)+8)
w=7
N=bN
v:d= *_i32(a,uint32(l0)+4)
if N==0{goto w
}
Q=N
aP=d
x:aQ=8-Q
if uint32(w)<uint32(aQ){goto y
}
x=aQ
z:aR=x+Q
*_i32(a,uint32(l0)+8)=aR
bV= *_i32(a,uint32(l0))
bW= *_i32(a,uint32(bV))
aS=bW+aP-1
bX=int32(*_u8(a,uint32(aS)))
aT= -1
R=w-x
aU=8
bY=int32(int64(bX)|int64(int32(int64(aT<<(uint(x)%32))^int64(aT))&int32(base.Ui32(int32(0))>>(uint(R)%32))<<(uint(aU-aR)%32)))
*_u8(a,uint32(aS))=uint8(bY)
aV= *_i32(a,uint32(l0)+8)
if aV==aU{goto A
}
aX=aV
B:if R!=0{w=R
N=aX
goto v
}
j=0
g:if j!=0{b=j
goto a
}
aY= *_i32(a,uint32(n)+12)
bZ= *_i32(a,uint32(l0)+4)
aZ=bZ-aY
if 8<=uint32(aZ){goto C
}
S=29
D:if S!=0{b=S
goto a
}
if l4!=0{goto E
}
F:b=0
a:m.G0=n+16
return b
j:U=l4+16
*_i64(a,uint32(U)+4)=0
*_i32(a,uint32(U))=l4+28
goto k
l:Y=p&1048575
if Y!=0{goto G
}
B=0
H:if uint32(B^-1)<uint32(p){f=X
goto c
}
Z=Fn25954(m,A,B+p)
a=m.M
if Z!=0{f=Z
goto c
}
bb= *_i32(a,uint32(l0))
bc= *_i32(a,uint32(l0)+4)
aa=bc
ab=bb
goto m
G:B=1048576-Y
goto H
n:af=q&1048575
if af!=0{goto I
}
C=0
J:if uint32(C^-1)<uint32(q){g=ac
goto d
}
ag=Fn25954(m,ae,q+C)
a=m.M
if ag!=0{g=ag
goto d
}
goto o
I:C=1048576-af
goto J
p:ak=r&1048575
if ak!=0{goto K
}
D=0
L:if uint32(D^-1)<uint32(r){h=ah
goto e
}
al=Fn25954(m,aj,r+D)
a=m.M
if al!=0{h=al
goto e
}
goto q
K:D=1048576-ak
goto L
r:ap=s&1048575
if ap!=0{goto M
}
E=0
N:if uint32(E^-1)<uint32(s){i=am
goto f
}
aq=Fn25954(m,ao,s+E)
a=m.M
if aq!=0{i=aq
goto f
}
goto s
M:E=1048576-ap
goto N
t:bB= *_i32(a,uint32(l0)+8)
t=F
G=bB
O:c= *_i32(a,uint32(l0)+4)
if G==0{goto P
}
J=G
az=c
Q:aA=8-J
if uint32(t)<uint32(aA){goto R
}
u=aA
S:aB=u+J
*_i32(a,uint32(l0)+8)=aB
bJ= *_i32(a,uint32(l0))
bK= *_i32(a,uint32(bJ))
aC=bK+az-1
bL=int32(*_u8(a,uint32(aC)))
aD= -1
K=t-u
aE=8
bM=int32(int64(bL)|int64(int32(int64(aD<<(uint(u)%32))^int64(aD))&int32(uint32(ar)>>(uint(K)%32))<<(uint(aE-aB)%32)))
*_u8(a,uint32(aC))=uint8(bM)
aF= *_i32(a,uint32(l0)+8)
if aF==aE{goto T
}
aH=aF
U:if K!=0{t=K
G=aH
goto O
}
v=0
h:L=v
goto u
P:as=26
if c== -1{v=as
goto h
}
H= *_i32(a,uint32(l0))
bC= *_i32(a,uint32(H)+4)
if uint32(bC)<=uint32(c){goto V
}
aw=H
ax=c
W:bF= *_i32(a,uint32(aw))
bG=0
*_u8(a,uint32(bF+ax))=uint8(bG)
bH= *_i32(a,uint32(l0)+4)
ay=bH+1
*_i32(a,uint32(l0)+4)=ay
bI= *_i32(a,uint32(l0)+8)
J=bI
az=ay
goto Q
V:at=c+1
au=at&1048575
if au!=0{goto X
}
I=0
Y:if uint32(I^-1)<=uint32(c){v=as
goto h
}
av=Fn25954(m,H,I+at)
a=m.M
if av!=0{v=av
goto h
}
bD= *_i32(a,uint32(l0)+4)
bE= *_i32(a,uint32(l0))
aw=bE
ax=bD
goto W
X:I=1048576-au
goto Y
R:u=t
goto S
T:aG=0
*_i32(a,uint32(l0)+8)=aG
aH=aG
goto U
w:aI=26
if d== -1{j=aI
goto g
}
O= *_i32(a,uint32(l0))
bO= *_i32(a,uint32(O)+4)
if uint32(bO)<=uint32(d){goto Z
}
aM=O
aN=d
aa:bR= *_i32(a,uint32(aM))
bS=0
*_u8(a,uint32(bR+aN))=uint8(bS)
bT= *_i32(a,uint32(l0)+4)
aO=bT+1
*_i32(a,uint32(l0)+4)=aO
bU= *_i32(a,uint32(l0)+8)
Q=bU
aP=aO
goto x
Z:aJ=d+1
aK=aJ&1048575
if aK!=0{goto ab
}
P=0
ac:if uint32(P^-1)<=uint32(d){j=aI
goto g
}
aL=Fn25954(m,O,P+aJ)
a=m.M
if aL!=0{j=aL
goto g
}
bP= *_i32(a,uint32(l0)+4)
bQ= *_i32(a,uint32(l0))
aM=bQ
aN=bP
goto aa
ab:P=1048576-aK
goto ac
y:x=w
goto z
A:aW=0
*_i32(a,uint32(l0)+8)=aW
aX=aW
goto B
C:b0=Fn2322(m,aZ)
a=m.M
b1= *_i32(a,uint32(l0))
b2= *_i32(a,uint32(b1))
*_i32(a,uint32(b2+aY))=b0
S=0
goto D
E:y= *_i32(a,uint32(l4+16)+4)
a0= *_i32(a,uint32(l4)+8)
if a0!=0{goto ad
}
ae:l=Fn26029(m,l4)
a=m.M
if l==0{goto af
}
a4=int32(*_u8(a,uint32(l4)+36))
if 126<uint32(a4){goto ag
}
*_i32(a,uint32(l)+8)=y
a5=a4+1
*_u8(a,uint32(l))=uint8(a5)
*_u8(a,uint32(l4)+36)=uint8(a5)
ca= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l)+4)=ca
cb= *_i32(a,uint32(l4)+28)
a6=Fn26017(m,l1,cb,y)
a=m.M
if a6!=0{a8=a6
goto ah
}
cc=int32(*_u8(a,uint32(l)))
a7=cc
ai:T=Fn26029(m,l3)
a=m.M
if T==0{goto aj
}
*_i32(a,uint32(T)+4)=0
*_u8(a,uint32(T))=uint8(a7)
a8=0
ah:e=a8
b:if e!=0{b=e
goto a
}
goto F
ad:b3= *_i32(a,uint32(l4))
k=b3
a1=a0
ak:b4= *_i32(a,uint32(k+8))
if b4!=y{goto i
}
b5= *_i32(a,uint32(l1))
b6= *_i32(a,uint32(b5))
b7= *_i32(a,uint32(k+4))
b8= *_i32(a,uint32(l4)+28)
b9=Fn37983(m,b6+b7,b8,y)
a=m.M
if b9!=0{goto i
}
a2=int32(*_u8(a,uint32(k)))
if a2!=0{a7=a2
goto ai
}
e=29
goto b
i:a3=a1-1
if a3!=0{k=k+12
a1=a3
goto ak
}
goto ae
af:e=26
goto b
ag:e=24
goto b
aj:e=26
goto b
}
func Fn26079(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var q,C,D,r,g,E,s,F,G,H,h,t,u,v,b,i int32
var c,d,j,I,e,J,k,K,l,L,n,o,p,N,O,P int32
var Q,R,S,w,T,U,V,W,X,Y,Z,aa,ab,ac,x,f int32
var y,z,ad,A,ae,B,af,ag,ah,ai int32
q=l0+l1
C=int32(*_u8(a,uint32(q)))
D=int32(*_u8(a,uint32(l0)))
r=3
g=2
E=int32(uint32(C+D*r+g)>>(uint(g)%32))
*_u8(a,uint32(l2))=uint8(E)
s=l2+l3
F=int32(*_u8(a,uint32(l0)))
G=int32(*_u8(a,uint32(q)))
H=int32(uint32(F+G*r+g)>>(uint(g)%32))
*_u8(a,uint32(s))=uint8(H)
h=l4-1
if r<=l4{t=1
u=0
v=h& -2>>(uint(t)%32)
if u<v{b=l2+t
i=u
for{c=i+(l0+l1)
d=1
j=c+d
I=int32(*_u8(a,uint32(j)))
e=l0+i
J=int32(*_u8(a,uint32(e)))
k=9
K=int32(*_u8(a,uint32(c)))
l=e+d
L=int32(*_u8(a,uint32(l)))
n=3
o=8
p=4
N=int32(uint32(I+J*k+(K+L)*n+o)>>(uint(p)%32))
*_u8(a,uint32(b))=uint8(N)
O=int32(*_u8(a,uint32(c)))
P=int32(*_u8(a,uint32(l)))
Q=int32(*_u8(a,uint32(j)))
R=int32(*_u8(a,uint32(e)))
S=int32(uint32(O+P*k+(Q+R)*n+o)>>(uint(p)%32))
*_u8(a,uint32(b+d))=uint8(S)
w=b+l3
T=int32(*_u8(a,uint32(l)))
U=int32(*_u8(a,uint32(c)))
V=int32(*_u8(a,uint32(j)))
W=int32(*_u8(a,uint32(e)))
X=int32(uint32(T+U*k+(V+W)*n+o)>>(uint(p)%32))
*_u8(a,uint32(w))=uint8(X)
Y=int32(*_u8(a,uint32(e)))
Z=int32(*_u8(a,uint32(j)))
aa=int32(*_u8(a,uint32(c)))
ab=int32(*_u8(a,uint32(l)))
ac=int32(uint32(Y+Z*k+(aa+ab)*n+o)>>(uint(p)%32))
*_u8(a,uint32(w+d))=uint8(ac)
x=i+d
if v!=x{b=b+2
i=x
continue
}
break
break
}
}else{}
}else{}
f=2
y=base.I32_div_s(h,f)
z=q+y
ad=int32(*_u8(a,uint32(z)))
A=l0+y
ae=int32(*_u8(a,uint32(A)))
B=3
af=int32(uint32(ad+ae*B+f)>>(uint(f)%32))
*_u8(a,uint32(l2+h))=uint8(af)
ag=int32(*_u8(a,uint32(A)))
ah=int32(*_u8(a,uint32(z)))
ai=int32(uint32(ag+ah*B+f)>>(uint(f)%32))
*_u8(a,uint32(h+s))=uint8(ai)
return
}
func Fn26185(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,z,A,r,k,d,s,t,h,i,l,u,v,B,C,j int32
var D,w,e,E,b,n,o,c,F,x,G,p,q,y,H,I int32
var J,f int32
g= -1
if l0==0{f=g
goto a
}
if l1==0{f=g
goto a
}
z= *_i32(a,uint32(l1)+4)
if z==0{f=g
goto a
}
A= *_i32(a,uint32(l0)+144)
if l1!=A{goto e
}
f:f=0
a:return f
e:if l0==0{goto c
}
r= *_i32(a,uint32(l0)+144)
if r==0{goto c
}
Fn26107(m,r)
a=m.M
*_i32(a,uint32(l0)+144)=0
c:k= *_i32(a,uint32(l1))
d=Fn38024(m,1,8)
a=m.M
if d!=0{goto g
}
t=0
h:h=t
i: *_i32(a,uint32(l0)+144)=h
if h==0{f=g
goto a
}
i=0
l=h
u= -1
j:v=u+1
B= *_i32(a,uint32(l))
if uint32(B)<=uint32(v){goto k
}
C= *_i32(a,uint32(l1)+4)
j= *_i32(a,uint32(C+i))
D= *_i32(a,uint32(j))
w= *_i32(a,uint32(j)+4)
e= *_i32(a,uint32(j)+8)
E= *_i32(a,uint32(j)+12)
if w==0{goto b
}
if e==0{goto b
}
b=Fn38022(m,16)
a=m.M
if b==0{goto b
}
*_i32(a,uint32(b))=D
n=Fn38022(m,e)
a=m.M
*_i32(a,uint32(b)+4)=n
if n==0{goto l
}
if e!=0{goto m
}
n: *_i32(a,uint32(b)+12)=E
*_i32(a,uint32(b)+8)=e
o=b
o:c= *_i32(a,uint32(l0)+144)
F= *_i32(a,uint32(c)+4)
*_i32(a,uint32(F+i))=o
if o!=0{i=i+4
l=c
u=v
goto j
}
x=0
if c!=0{goto p
}
q: *_i32(a,uint32(l0)+144)=0
return-1
g:if k!=0{goto r
}
s:t=d
goto h
r:s=Fn38024(m,k,4)
a=m.M
*_i32(a,uint32(d)+4)=s
if s!=0{*_i32(a,uint32(d))=k
goto s
}
Fn26107(m,d)
a=m.M
h=0
goto i
k:J= *_i32(a,uint32(l1))
*_i32(a,uint32(l))=J
goto f
b:o=0
goto o
l:Fn38023(m,b)
a=m.M
goto b
m:base.MemoryCopy(m,n,w,e)
goto n
p:G= *_i32(a,uint32(c)+4)
if G==0{goto d
}
p=x
q=x
t:y= *_i32(a,uint32(c)+4)
H= *_i32(a,uint32(c))
if uint32(H)<=uint32(p){goto u
}
I= *_i32(a,uint32(y+q))
Fn26109(m,I)
a=m.M
p=p+1
q=q+4
goto t
d:Fn38023(m,c)
a=m.M
goto q
u:Fn38023(m,y)
a=m.M
goto d
}
func Fn26786(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){j:=m.M
var k,l,n,o,p,b,c,d,e,f,g,h,i,u,v,q int32
var r,s,t,a int32
switch l1{case 0:k=l1
goto a
case 1:goto b
default:}
c:return
a:l=0
if l<l6{goto d
}
n=l
e:o=0
if o<l7{goto f
}
p=o
g:b=l0
c=l2
d=l4
e=0
h:if e!=n{goto i
}
goto c
b:k=1
goto a
d:n=l6
goto e
f:p=l7
goto g
i:f=p
g=b
h=d
i=c
j:if f==0{b=b+l7
c=c+l3
d=d+l5
e=e+1
goto h
}
u=int32(*(*uint8)(unsafe.Add(j,uint32(i))))
v=int32(*(*uint8)(unsafe.Add(j,uint32(h))))
q=u-v
r=q>>31
s=int32(uint32(q^r-r)>>4)
if k!=0{goto k
}
t=s+38
l: *(*uint8)(unsafe.Add(j,uint32(g)))=uint8(t)
a=1
f=f-a
g=g+a
h=h+a
i=i+a
goto j
k:t=26-s
goto l
}
func Fn26794(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var p,e,q,r,b,c,d,D,E,s,t,u,f,F,G,v int32
var w,x,g,h,y,i,j,H,z,A,k,l int32
var n,B,o,C int64
if l2==0{}else{p=0
if p<l6{e=l6
}else{e=p
}
if 3<=e{q=3
}else{q=e
}
r=24
b=0
c=l0+r
for{if b==q<<2{break
}
d=c+l1*20+24
D= *_i32(a,uint32(l0)+4048)
E= *_i32(a,uint32(D))
s=int32(*_u8(a,uint32(E)))
t= *_i32(a,uint32(b+(l2+40)))
u=0
f=base.B2i32(b!=u)<<2
F= *_i32(a,uint32(l2+16+f))
G= *_i32(a,uint32(f+(l2+r)))
v= *_i32(a,uint32(f+(l2+32)))
w= *_i32(a,uint32(c-4))
x= *_i32(a,uint32(c))
if l3&1==u{g=l3
}else{if x==0{g=l3
}else{g=l3-base.B2i32(int32(1)<<(uint(s)%32)&131077!=0)
}
}
if l4&1==0{h=l4
}else{if w==0{h=l4
}else{h=l4-base.B2i32(int32(1)<<(uint(s)%32)&65539!=0)
}
}
y=2
i=g<<(uint(y)%32)>>(uint(x)%32)
j=h<<(uint(y)%32)>>(uint(w)%32)
if l5==0{k=i
l=j
}else{H=Fn26782(m,l5)
a=m.M
if H==0{k=i
l=j
}else{z= *_i32(a,uint32(l5))
n=base.I64_extend_i32_s(z)*base.I64_extend_i32_s(j)+base.I64_extend_i32_s(z<<3-131072)
if n<0{B=0-int64(uint64(128-n)>>8)
}else{B=int64(uint64(n+128)>>8)
}
A= *_i32(a,uint32(l5)+4)
o=base.I64_extend_i32_s(A)*base.I64_extend_i32_s(i)+base.I64_extend_i32_s(A<<3-131072)
if o<0{C=0-int64(uint64(128-o)>>8)
}else{C=int64(uint64(o+128)>>8)
}
k=base.I32_wrap_i64(C)>>6
l=base.I32_wrap_i64(B)>>6
}
}
*_i32(a,uint32(d)+16)=v
*_i32(a,uint32(d)+12)=G
*_i32(a,uint32(d)+8)=F
*_i32(a,uint32(d)+4)=t
*_i32(a,uint32(d))=t+v*k+l
b=b+4
c=c+1336
continue
break
}
}
return
}
func Fn26804(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,j,k,b,l,d,n,e,o,p,q,f,r,g,h,s int32
var i int32
c= *_i32(a,uint32(l0)+uint32(_consts[135]))
j= *_i32(a,uint32(l0)+uint32(_consts[136]))
k=int32(*_u8(a,uint32(j)+140))
if k&8!=0{b=1
*_i32(a,uint32(l1))=int32(uint32(c)>>(uint(b)%32))
l= *_i32(a,uint32(l0)+uint32(_consts[135]))
d=16384
*_i32(a,uint32(l1)+4)=int32(uint32(l)>>(uint(b)%32))+d
n= *_i32(a,uint32(l0)+uint32(_consts[135]))
e=32768
*_i32(a,uint32(l1)+8)=int32(uint32(n)>>(uint(b)%32))+e
o= *_i32(a,uint32(l0)+uint32(_consts[137]))
*_i32(a,uint32(l2))=int32(uint32(o)>>(uint(b)%32))
p= *_i32(a,uint32(l0)+uint32(_consts[137]))
*_i32(a,uint32(l2)+4)=int32(uint32(p)>>(uint(b)%32))+d
q= *_i32(a,uint32(l0)+uint32(_consts[137]))
i=int32(uint32(q)>>(uint(b)%32))+e
}else{*_i32(a,uint32(l1))=c
f=16384
*_i32(a,uint32(l1)+4)=c+f
r= *_i32(a,uint32(l0)+uint32(_consts[135]))
g=32768
*_i32(a,uint32(l1)+8)=r+g
h= *_i32(a,uint32(l0)+uint32(_consts[137]))
*_i32(a,uint32(l2))=h
*_i32(a,uint32(l2)+4)=h+f
s= *_i32(a,uint32(l0)+uint32(_consts[137]))
i=s+g
}
*_i32(a,uint32(l2)+8)=i
return
}
func Fn26842(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{var c,d,a,e,f,g,h,b,i,j,k,l,n,o,p,q int32
var r,s,t,u int32
c=l10-8
d=l4-l7
a=31
e=d>>(uint(a)%32)
f=1
g=l5-l6
h=g>>(uint(a)%32)
b=base.I32_extend16_s(l0<<(uint(c)%32))
i=l9-l8
j=i>>(uint(a)%32)
k=l8-l7
l=k>>(uint(a)%32)
n=l7-l6
o=n>>(uint(a)%32)
p=l4-l5
q=p>>(uint(a)%32)
r=l2-l3
s=r>>(uint(a)%32)
t=l3-l4
u=t>>(uint(a)%32)
return 0-base.B2i32(int32(uint32(d^e-e)>>(uint(f)%32))+(g^h-h)<<(uint(f)%32)<=base.I32_extend16_s(l1<<(uint(c)%32)))&(base.B2i32(i^j-j<=b)&(base.B2i32(k^l-l<=b)&(base.B2i32(n^o-o<=b)&(base.B2i32(p^q-q<=b)&(base.B2i32(r^s-s<=b)&base.B2i32(t^u-u<=b))))))
}
func Fn27026(m*base.Module,l0 int32){a:=m.M
var e,i,j,k,b,c,d,f,l,n,o,g,h,p int32
e=0
i= *_i32(a,uint32(l0)+uint32(_consts[138]))
j= *_i32(a,uint32(l0)+uint32(_consts[139]))
base.MemoryCopy(m,i,j,int32(21244))
k= *_i32(a,uint32(l0)+uint32(_consts[140]))
if k==e{}else{b=e
for{if b==28{break
}
g= *_i32(a,uint32(b+(l0+220)))
if g== -1{}else{h= *_i32(a,uint32(l0+396+g<<2))
if h==0{}else{p= *_i32(a,uint32(l0)+uint32(_consts[139]))
base.MemoryCopy(m,h+1416,p,int32(21244))
}
}
b=b+4
continue
break
}
c=0
d=1416
for{f= *_i32(a,uint32(l0)+uint32(_consts[141]))
l=int32(*_u8(a,uint32(f)+16))
if uint32(l)<=uint32(c){break
}
n= *_i32(a,uint32(f)+12)
o= *_i32(a,uint32(l0)+uint32(_consts[139]))
base.MemoryCopy(m,n+d,o,int32(21244))
c=c+1
d=d+22668
continue
break
}
}
return
}
func Fn27245(m*base.Module,l0 int32)int32{a:=m.M
var n,w,g,f,j,x,d,y,o,z,A,B,C,D,E,F int32
var G,H,h,b,c,p,q,I,k,l,i,r,J,K,L,N int32
var O,P,Q,R,S,T,U,V,s,W,X,Y,e,Z,aa,ab int32
var ac,ad,t,u,ae,af,v int32
var ag,ah int64
n=0
w=m.G0
g=w-160
m.G0=g
f=g+12
j= -1
x= *_i32(a,uint32(l0)+2824)
d= *_i32(a,uint32(x)+228)
y= *_i32(a,uint32(d)+uint32(_consts[142]))
if y==n{h=j
}else{o= *_i32(a,uint32(d)+uint32(_consts[143]))
if o==0{h=j
}else{z=int32(*_u8(a,uint32(d)+uint32(_consts[144])))
if z!=0{h=j
}else{base.MemoryCopy(m,f,o+1228,int32(148))
A= *_i32(a,uint32(d)+uint32(_consts[145]))
*_i32(a,uint32(f))=A
B= *_i32(a,uint32(d)+uint32(_consts[146]))
*_i32(a,uint32(f)+8)=B
C= *_i32(a,uint32(d)+uint32(_consts[145]))
D= *_i32(a,uint32(d)+uint32(_consts[147]))
E= *_i32(a,uint32(D)+96)
*_i32(a,uint32(f)+4)=C>>(uint(E)%32)
F= *_i32(a,uint32(d)+uint32(_consts[146]))
G= *_i32(a,uint32(d)+uint32(_consts[147]))
H= *_i32(a,uint32(G)+100)
*_i32(a,uint32(f)+12)=F>>(uint(H)%32)
h=0
}
}
}
if h==0{b=l0+2840
c=g+12
p= *_i32(a,uint32(c)+96)
if p==0{q= *_i32(a,uint32(c)+92)
if q==0{*_i32(a,uint32(b))=262
k=0
l=2310
i=24
}else{*_i32(a,uint32(b))=261
k=q
l=2309
i=16
}
}else{*_i32(a,uint32(b))=258
I= *_i32(a,uint32(c)+92)
k=I
l=2306
i=12
}
r=8
*_i32(a,uint32(b)+36)=r
J= *_i32(a,uint32(c)+104)
*_i32(a,uint32(b)+4)=J
ag= *_i64(a,uint32(c)+108)
*_i64(a,uint32(b)+8)=ag
K=int32(*_u8(a,uint32(c)+116))
*_i32(a,uint32(b)+16)=K
ah= *_i64(a,uint32(c)+120)
*_i64(a,uint32(b)+20)=ah
L= *_i32(a,uint32(c))
*_i32(a,uint32(b)+28)=L
N= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+32)=N
O= *_i32(a,uint32(c)+16)
*_i32(a,uint32(b)+40)=O
P= *_i32(a,uint32(c)+24)
*_i32(a,uint32(b)+44)=P
Q= *_i32(a,uint32(c)+128)
*_i32(a,uint32(b)+48)=Q
*_i32(a,uint32(b)+60)=p
*_i32(a,uint32(b)+56)=k
R= *_i32(a,uint32(c)+132)
*_i32(a,uint32(b)+52)=R
S= *_i32(a,uint32(c)+40)
*_i32(a,uint32(b)+64)=S
T= *_i32(a,uint32(c)+44)
*_i32(a,uint32(b)+68)=T
U= *_i32(a,uint32(c)+48)
*_i32(a,uint32(b)+72)=U
V= *_i32(a,uint32(c)+32)
*_i32(a,uint32(b)+76)=V
s= *_i32(a,uint32(c)+36)
*_i32(a,uint32(b)+84)=s
*_i32(a,uint32(b)+80)=s
W=int32(*_u8(a,uint32(c)+140))
if W&r!=0{*_i32(a,uint32(b))=l
X= *_i32(a,uint32(c)+100)
*_i32(a,uint32(b)+36)=X
Y= *_i32(a,uint32(c)+40)
e=1
*_i32(a,uint32(b)+64)=Y<<(uint(e)%32)
Z= *_i32(a,uint32(c)+44)
*_i32(a,uint32(b)+68)=Z<<(uint(e)%32)
aa= *_i32(a,uint32(c)+48)
*_i32(a,uint32(b)+72)=aa<<(uint(e)%32)
ab= *_i32(a,uint32(c)+32)
*_i32(a,uint32(b)+76)=ab<<(uint(e)%32)
ac= *_i32(a,uint32(c)+36)
*_i32(a,uint32(b)+80)=ac<<(uint(e)%32)
ad= *_i32(a,uint32(c)+36)
*_i32(a,uint32(b)+84)=ad<<(uint(e)%32)
t=i<<(uint(e)%32)
}else{t=i
}
u=0
*_i32(a,uint32(b)+104)=u
*_i32(a,uint32(b)+92)=t
*_i64(a,uint32(b)+112)=0
*_i32(a,uint32(b)+120)=u
ae= *_i32(a,uint32(c)+76)
*_i32(a,uint32(b)+108)=ae
af= *_i32(a,uint32(c)+88)
*_i32(a,uint32(b)+88)=af
v=b
}else{v=n
}
m.G0=g+160
return v
}
func Fn27501(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,k,l,y,z,d,n,o,e,p,q,A,B,C,D,E int32
var F,G,H,I,J,K,L,c,f,g,N,h,r,O,P,s int32
var Q,R,t,S,T,U,i,u,v,V,j,w,x int32
b= *_i32(a,uint32(l0)+uint32(_consts[148]))
k= *_i32(a,uint32(l0)+68)
l= *_i32(a,uint32(l0)+64)
if l1!=0{goto c
}
A= *_i32(a,uint32(b)+8)
if A==l{goto d
}
e:C= *_i32(a,uint32(l0)+44)
Fn26098(m,C,5,9434078,0)
a=m.M
D=m.ExcPending
if D!=0{goto f
}
a:E= *_i32(a,uint32(l0)+uint32(_consts[148]))
F=int32(*_u8(a,uint32(E)+66))
if F!=0{goto g
}
b:I= *_i32(a,uint32(l0)+64)
J= *_i32(a,uint32(l0)+56)
if I==J{goto h
}
c=1
i:f= *_i32(a,uint32(l2)+4)
g=base.I32_div_s(f,int32(8))
N= *_i32(a,uint32(l2))
h=g+N
r=f-g<<3
if r==0{goto j
}
P=int32(*_u8(a,uint32(h)))
s=7-r
Q=P&base.I32_rotl(int32(-2),s)
*_u8(a,uint32(h))=uint8(Q)
R= *_i32(a,uint32(l2))
t=R+g
S=int32(*_u8(a,uint32(t)))
T=int32(int64(S)|int64(c<<(uint(s)%32)))
*_u8(a,uint32(t))=uint8(T)
k: *_i32(a,uint32(l2)+4)=f+1
if c!=0{goto l
}
m:return
c:y= *_i32(a,uint32(b)+4)
z= *_i32(a,uint32(b))
d=z
n:if 0<d{goto o
}
e=y
p:if 0<e{goto q
}
goto a
o:n=1
o=d-n
Fn27475(m,l2,int32(uint32(l-1)>>(uint(o)%32))&n)
a=m.M
d=o
goto n
q:p=1
q=e-p
Fn27475(m,l2,int32(uint32(k-1)>>(uint(q)%32))&p)
a=m.M
e=q
goto p
d:B= *_i32(a,uint32(b)+12)
if k==B{goto a
}
goto e
f:return
g:G=int32(*_u8(a,uint32(l0)+72))
if G!=8{Fn27475(m,l2,1)
a=m.M
H=int32(*_u8(a,uint32(l0)+72))
Fn27476(m,l2,H-9,3)
a=m.M
goto b
}
Fn27475(m,l2,0)
a=m.M
goto b
h:K= *_i32(a,uint32(l0)+68)
L= *_i32(a,uint32(l0)+60)
c=base.B2i32(K!=L)
goto i
j:O=c<<7
*_u8(a,uint32(h))=uint8(O)
goto k
l:U= *_i32(a,uint32(l0)+56)
i=16
r:if 0<i{goto s
}
V= *_i32(a,uint32(l0)+60)
j=16
t:if 0<j{goto u
}
goto m
s:u=1
v=i-u
Fn27475(m,l2,int32(uint32(U-1)>>(uint(v)%32))&u)
a=m.M
i=v
goto r
u:w=1
x=j-w
Fn27475(m,l2,int32(uint32(V-1)>>(uint(x)%32))&w)
a=m.M
j=x
goto t
}
func Fn27546(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,p,h,i,b,d,c,q,j,e,r,f,k,l,s,n int32
var o,t int32
if l0==0{}else{g= *_i32(a,uint32(l0)+312)
if g!=0{p= *_i32(a,uint32(g-4))
Fn38023(m,p)
a=m.M
}else{}
h=0
if h<l1{i=l1
}else{i=h
}
b=l0+252
d=i
for{if d==0{break
}
f=0
*_i32(a,uint32(b))=f
*_i32(a,uint32(b+24))=f
*_i32(a,uint32(b+12))=f
k=b+36
l= *_i32(a,uint32(k))
if l!=0{s= *_i32(a,uint32(l-4))
Fn38023(m,s)
a=m.M
}else{}
*_i32(a,uint32(k))=0
n=b+48
o= *_i32(a,uint32(n))
if o!=0{t= *_i32(a,uint32(o-4))
Fn38023(m,t)
a=m.M
}else{}
*_i32(a,uint32(n))=0
b=b+4
d=d-1
continue
break
}
c=244
for{if c==252{break
}
j=l0+c
e= *_i32(a,uint32(j))
if e!=0{if e!=0{r= *_i32(a,uint32(e-4))
Fn38023(m,r)
a=m.M
}else{}
*_i32(a,uint32(j))=0
}else{}
c=c+4
continue
break
}
if l0!=0{q= *_i32(a,uint32(l0-4))
Fn38023(m,q)
a=m.M
}else{}
}
return
}
func Fn27592(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var k,l,B,e,n,o,p,b,c,f,d,g,h,i,j,q int32
var r,C,s,t,u,v,D,w,x,y,E,F,G,H,I,J int32
var K,L,z,N,A,O,P int32
k= *_i32(a,uint32(l1)+uint32(_consts[147]))
l=int32(*_u8(a,uint32(k)+28))
B=int32(*_u8(a,uint32(k)+77))
if B!=0{e=1
}else{e=3
}
n=0
if n<e{o=e
}else{o=n
}
p=l4&31
b=int32(*_u8(a,uint32(l)+uint32(_consts[149])))
c=int32(*_u8(a,uint32(l)+uint32(_consts[150])))
f=l0
d=l2+248
g=o
h=l0+96
i=l2+4344
j=l2+4332
for{if g!=0{q= *_i32(a,uint32(d-4))
r=int32(uint32(c)>>(uint(q)%32))
if r!=0{C= *_i32(a,uint32(j))
base.MemoryCopy(m,C+l5>>(uint(q)%32),f,r)
}else{}
s= *_i32(a,uint32(d))
t=int32(uint32(b)>>(uint(s)%32))
if t!=0{base.MemoryCopy(m,i+int32(uint32(p)>>(uint(s)%32)),h,t)
}else{}
f=f+c
d=d+1336
g=g-1
h=b+h
i=i+32
j=j+4
continue
}
break
break
}
u=0
v=base.B2i32(c==u)
if v==u{D= *_i32(a,uint32(l2)+uint32(_consts[151]))
base.MemoryCopy(m,D+l5,l0+192,c)
}else{}
w=0
x=base.B2i32(b==w)
if x==w{base.MemoryCopy(m,l2+p+4444,l0+224,b)
}else{}
y= *_i32(a,uint32(l0)+256)
*_i32(a,uint32(l2)+uint32(_consts[152]))=y
E= *_i32(a,uint32(l0)+260)
*_i32(a,uint32(l2)+uint32(_consts[153]))=E
if v==0{base.MemoryCopy(m,y,l0+264,c)
}else{}
if x==0{F= *_i32(a,uint32(l2)+uint32(_consts[153]))
base.MemoryCopy(m,F,l0+296,b)
}else{}
base.MemoryCopy(m,l2+151592,l0+328,int32(1432))
G= *_i32(a,uint32(l0)+1760)
*_i32(a,uint32(l2)+uint32(_consts[154]))=G
H= *_i32(a,uint32(l2)+uint32(_consts[155]))
base.MemoryCopy(m,H,l0+1764,int32(192))
I= *_i32(a,uint32(l1)+uint32(_consts[156]))
if I==1{base.MemoryCopy(m,l3+21296,l0+1960,int32(2464))
}else{}
base.MemoryCopy(m,l2+97212,l0+4424,int32(14872))
J= *_i32(a,uint32(l1)+uint32(_consts[157]))
K= *_i32(a,uint32(l1)+uint32(_consts[158]))
L=int32(*_u8(a,uint32(l1)+uint32(_consts[159])))
z=int32(*_u8(a,uint32(L)+uint32(_consts[150])))
N=base.I32_div_s(l4,z)
A=160
O=base.I32_div_s(l5,z)
P= *_i32(a,uint32(l0)+uint32(_consts[160]))
*_i32(a,uint32(J+K*N*A+O*A)+4)=P
return
}
func Fn27709(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){c:=m.M
var d,o,p,q,a,e,f,g,r,h,i,b,t,u,j int32
var s,k,l,n int64
d=0
s=0
if d<l5{o=l5
}else{o=d
}
p=0
if p<l4{q=l4
}else{q=p
}
a=1
e=l0<<(uint(a)%32)
f=l2<<(uint(a)%32)
g=d
k=s
l=s
for{if g!=o{r=0
h=r
i=q
b=r
n=l
for{if i!=0{t=int32(*(*uint16)(unsafe.Add(c,uint32(e+b))))
u=int32(*(*uint16)(unsafe.Add(c,uint32(f+b))))
j=t-u
h=j+h
i=i-1
b=b+2
n=n+base.I64_extend_i32_u(j*j)
continue
}
break
break
}
e=e+l1<<(uint(a)%32)
f=f+l3<<(uint(a)%32)
g=g+1
k=k+base.I64_extend_i32_s(h)
l=n
continue
}
break
break
}
*(*int64)(unsafe.Add(c,uint32(l7)))=k
*(*int64)(unsafe.Add(c,uint32(l6)))=l
return
}
func Fn29074(m*base.Module,l0 int32){a:=m.M
var l,n,g,o,p,q,r,s,t,d,b,h,c,u,v,w int32
var x,y,i,z,A,B,j,k,e,f,C int32
base.MemoryCopy(m,l0+257552,l0+381960,int32(48))
l= *_i32(a,uint32(l0)+uint32(_consts[161]))
*_i32(a,uint32(l0)+uint32(_consts[162]))=l
n= *_i32(a,uint32(l0)+uint32(_consts[163]))
*_i32(a,uint32(l0)+uint32(_consts[164]))=n
g=64
base.MemoryCopy(m,l0+257952,l0+382072,g)
base.MemoryCopy(m,l0+258016,l0+382136,g)
o= *_i32(a,uint32(l0)+uint32(_consts[165]))
*_i32(a,uint32(l0)+uint32(_consts[166]))=o
base.MemoryCopy(m,l0+383424,l0+382360,int32(712))
p= *_i32(a,uint32(l0))
base.MemoryCopy(m,p+69512,l0+383072,int32(76))
q= *_i32(a,uint32(l0)+uint32(_consts[167]))
*_i32(a,uint32(l0)+uint32(_consts[168]))=q
r= *_i32(a,uint32(l0)+uint32(_consts[169]))
*_i32(a,uint32(l0)+uint32(_consts[170]))=r
s=int32(*_u8(a,uint32(l0)+uint32(_consts[171])))
if s&253!=0{goto d
}
e:return
d:t=int32(*_u8(a,uint32(l0)+uint32(_consts[172])))
d=261936
b=1
f:if d!=261964{goto g
}
goto e
a:if c==0{goto b
}
if e&1==0{goto b
}
*_i32(a,uint32(h))=0
C= *_i32(a,uint32(c))
*_i32(a,uint32(c))=C-1
b:d=d+4
b=f
goto f
c:e=b
f=b
goto a
g:h=l0+d
c= *_i32(a,uint32(h))
if d!=261948{e=1
f=b
goto a
}
u=Fn28601(m,l0)
a=m.M
if u==0{goto c
}
v= *_i32(a,uint32(l0))
w= *_i32(a,uint32(v)+uint32(_consts[173]))
if w!=0{goto c
}
if c==0{e=b
f=b
goto a
}
x= *_i32(a,uint32(c)+1244)
y= *_i32(a,uint32(l0)+uint32(_consts[174]))
i= *_i32(a,uint32(l0+244140+y<<2))
z= *_i32(a,uint32(i)+1244)
if x==z{goto h
}
j=0
i:k=j|t
e=k
f=k
goto a
h:A= *_i32(a,uint32(c)+1252)
B= *_i32(a,uint32(i)+1252)
j=base.B2i32(A==B)
goto i
}
func Fn29180(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var f,g,c,d,h,e,k,b,l int32
var i int64
var n,o,p,q,r,s,t,u,v,j,w,x,y,z,A,B float64
var C,D,E,F,G,H,I,J,K,L,N,O,P,Q,R,S float64
var T,U,V,W,X,Y,Z,aa,ab,ac,ad,ae,af,ag,ah,ai float64
var aj,ak,al,am,an float64
f=0
if l1==f{*_i32(a,uint32(l0)+uint32(_consts[175]))=49
*_i32(a,uint32(l0)+uint32(_consts[176]))=l0
g=0
base.MemoryFill(m,l0+11792,g,int32(240))
*_i32(a,uint32(l0)+uint32(_consts[177]))=g
i=0
*_i64(a,uint32(l0)+uint32(_consts[178]))=i
*_i64(a,uint32(l0)+uint32(_consts[179]))=i
}else{c=0
*_i32(a,uint32(l0)+uint32(_consts[178]))=c
*_i32(a,uint32(l0)+uint32(_consts[179]))=c
*_i32(a,uint32(l0)+uint32(_consts[175]))=l2
*_i32(a,uint32(l0)+uint32(_consts[176]))=l1
*_i32(a,uint32(l0)+uint32(_consts[177]))=c
*_i32(a,uint32(l0)+uint32(_consts[180]))=l2
*_i32(a,uint32(l0)+uint32(_consts[181]))=l2
base.MemoryFill(m,l0+11792,c,int32(240))
d=c
h=l2
e=f
for{if h<=d{break
}
k= *_i32(a,uint32(l0)+uint32(_consts[176]))
b=k+e
n= *_f64(a,uint32(b)+16)
o= *_f64(a,uint32(l0)+uint32(_consts[182]))
*_f64(a,uint32(l0)+uint32(_consts[182]))=base.F64_add(n,o)
p= *_f64(a,uint32(b))
q= *_f64(a,uint32(l0)+uint32(_consts[183]))
*_f64(a,uint32(l0)+uint32(_consts[183]))=base.F64_add(p,q)
r= *_f64(a,uint32(b)+8)
s= *_f64(a,uint32(l0)+uint32(_consts[184]))
*_f64(a,uint32(l0)+uint32(_consts[184]))=base.F64_add(r,s)
t= *_f64(a,uint32(b)+16)
u=Fn37882(m,t)
a=m.M
v= *_f64(a,uint32(l0)+uint32(_consts[185]))
*_f64(a,uint32(l0)+uint32(_consts[185]))=base.F64_add(u,v)
j= *_f64(a,uint32(b)+32)
w=Fn37882(m,j)
a=m.M
x= *_f64(a,uint32(l0)+uint32(_consts[186]))
*_f64(a,uint32(l0)+uint32(_consts[186]))=base.F64_add(w,x)
y= *_f64(a,uint32(b)+24)
z= *_f64(a,uint32(l0)+uint32(_consts[187]))
*_f64(a,uint32(l0)+uint32(_consts[187]))=base.F64_add(y,z)
A= *_f64(a,uint32(l0)+uint32(_consts[188]))
*_f64(a,uint32(l0)+uint32(_consts[188]))=base.F64_add(j,A)
B= *_f64(a,uint32(b)+40)
C= *_f64(a,uint32(l0)+uint32(_consts[189]))
*_f64(a,uint32(l0)+uint32(_consts[189]))=base.F64_add(B,C)
D= *_f64(a,uint32(b)+48)
E= *_f64(a,uint32(l0)+uint32(_consts[190]))
*_f64(a,uint32(l0)+uint32(_consts[190]))=base.F64_add(D,E)
F= *_f64(a,uint32(b)+56)
G= *_f64(a,uint32(l0)+uint32(_consts[191]))
*_f64(a,uint32(l0)+uint32(_consts[191]))=base.F64_add(F,G)
H= *_f64(a,uint32(b)+64)
I= *_f64(a,uint32(l0)+uint32(_consts[192]))
*_f64(a,uint32(l0)+uint32(_consts[192]))=base.F64_add(H,I)
J= *_f64(a,uint32(b)+72)
K= *_f64(a,uint32(l0)+uint32(_consts[193]))
*_f64(a,uint32(l0)+uint32(_consts[193]))=base.F64_add(J,K)
L= *_f64(a,uint32(b)+80)
N= *_f64(a,uint32(l0)+uint32(_consts[194]))
*_f64(a,uint32(l0)+uint32(_consts[194]))=base.F64_add(L,N)
O= *_f64(a,uint32(b)+88)
P= *_f64(a,uint32(l0)+uint32(_consts[195]))
*_f64(a,uint32(l0)+uint32(_consts[195]))=base.F64_add(O,P)
Q= *_f64(a,uint32(b)+96)
R= *_f64(a,uint32(l0)+uint32(_consts[196]))
*_f64(a,uint32(l0)+uint32(_consts[196]))=base.F64_add(Q,R)
S= *_f64(a,uint32(b)+104)
T= *_f64(a,uint32(l0)+uint32(_consts[197]))
*_f64(a,uint32(l0)+uint32(_consts[197]))=base.F64_add(S,T)
U= *_f64(a,uint32(b)+112)
V= *_f64(a,uint32(l0)+uint32(_consts[198]))
*_f64(a,uint32(l0)+uint32(_consts[198]))=base.F64_add(U,V)
W= *_f64(a,uint32(b)+120)
X= *_f64(a,uint32(l0)+uint32(_consts[199]))
*_f64(a,uint32(l0)+uint32(_consts[199]))=base.F64_add(W,X)
Y= *_f64(a,uint32(b)+128)
Z= *_f64(a,uint32(l0)+uint32(_consts[200]))
*_f64(a,uint32(l0)+uint32(_consts[200]))=base.F64_add(Y,Z)
aa= *_f64(a,uint32(b)+136)
ab= *_f64(a,uint32(l0)+uint32(_consts[201]))
*_f64(a,uint32(l0)+uint32(_consts[201]))=base.F64_add(aa,ab)
ac= *_f64(a,uint32(b)+144)
ad= *_f64(a,uint32(l0)+uint32(_consts[202]))
*_f64(a,uint32(l0)+uint32(_consts[202]))=base.F64_add(ac,ad)
ae= *_f64(a,uint32(b)+152)
af= *_f64(a,uint32(l0)+uint32(_consts[203]))
*_f64(a,uint32(l0)+uint32(_consts[203]))=base.F64_add(ae,af)
ag= *_f64(a,uint32(b)+160)
ah= *_f64(a,uint32(l0)+uint32(_consts[204]))
*_f64(a,uint32(l0)+uint32(_consts[204]))=base.F64_add(ag,ah)
ai= *_f64(a,uint32(b)+168)
aj= *_f64(a,uint32(l0)+uint32(_consts[205]))
*_f64(a,uint32(l0)+uint32(_consts[205]))=base.F64_add(ai,aj)
ak= *_f64(a,uint32(b)+184)
al= *_f64(a,uint32(l0)+uint32(_consts[206]))
*_f64(a,uint32(l0)+uint32(_consts[206]))=base.F64_add(ak,al)
am= *_f64(a,uint32(b)+176)
an= *_f64(a,uint32(l0)+uint32(_consts[207]))
*_f64(a,uint32(l0)+uint32(_consts[207]))=base.F64_add(am,an)
l= *_i32(a,uint32(l0)+uint32(_consts[181]))
d=d+1
h=l
e=e+240
continue
break
}
}
return
}
func Fn29425(m*base.Module,l0 int32)float64{a:=m.M
var j,b,f,c,k,l,d,g,n,e,h,i float64
j= *_f64(a,uint32(l0)+40)
b= *_f64(a,uint32(l0)+32)
f=base.F64_sub(j,b)
c= *_f64(a,uint32(l0)+56)
if base.F64_gt(b,float64(0.01))==0{d=c
}else{k= *_f64(a,uint32(l0)+16)
if base.F64_lt(base.F64_div(k,base.F64_add(b,float64(1e-06))),float64(5))==0{d=c
}else{l= *_f64(a,uint32(l0)+80)
d=base.F64_sub(c,l)
}
}
if base.F64_gt(f,float64(0.01))!=0{g=float64(1)
n= *_f64(a,uint32(l0)+16)
e=base.F64_add(base.F64_mul(base.F64_mul(base.F64_sub(g,d),float64(100)),float64(-0.005)),base.F64_add(base.F64_div(base.F64_mul(f,float64(-0.25)),n),g))
}else{e=float64(1)
}
h=float64(0.75)
if base.F64_gt(e,h)!=0{i=e
}else{i=h
}
return i
}
func Fn29553(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var e,f,v,g,h,b,i,j,c,k,l,n,w,o,p,d int32
var q,r,s,t,u int32
e= *_i32(a,uint32(l0)+uint32(_consts[208]))
if 0<=e{goto a
}
v=int32(*_u8(a,uint32(l2)+uint32(_consts[211])))
g=1
h= *_i32(a,uint32(l0+l1*1336+248))
b=v-(g<<(uint(h)%32)>>(uint(g)%32)-e)>>(uint(h)%32)
if uint32(b)<uint32(l4){goto b
}
i=l4
c:j=0
if j<=b{goto d
}
c=j
e:k= *_i32(a,uint32(l0)+uint32(_consts[209]))
if 0<=k{t=l3
u=c
goto f
}
l=c
n=k
g:w=int32(*_u8(a,uint32(l2)+uint32(_consts[210])))
o=1
p= *_i32(a,uint32(l0+l1*1336+244))
d=w-(o<<(uint(p)%32)>>(uint(o)%32)-n)>>(uint(p)%32)
if uint32(d)<uint32(l3){goto h
}
q=l3
i:r=0
if r<=d{goto j
}
s=r
k:t=s
u=l
f: *_i32(a,uint32(l5))=t
*_i32(a,uint32(l6))=u
return
a:f= *_i32(a,uint32(l0)+uint32(_consts[209]))
if f<0{l=l4
n=f
goto g
}
*_i32(a,uint32(l6))=l4
*_i32(a,uint32(l5))=l3
return
b:i=b
goto c
d:c=i
goto e
h:q=d
goto i
j:s=q
goto k
}
func Fn29762(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{d:=m.M
var e,f,g,t,h,i,b,j,k,l,n,o,a,p,q,u int32
var r,s,c int32
e=3
if uint32(e)<=uint32(l1){goto d
}
f=l1
e:g= *(*int32)(unsafe.Add(d,uint32(l5+l3*12+f<<2+100)))
if l1==0{c=g
goto b
}
if l0!=0{goto f
}
t= *(*int32)(unsafe.Add(d,uint32(l5+l4<<3+l2<<2+1568)))
h=t
g:i=h+g
if uint32(l1)<3{c=i
goto b
}
if l0==0{goto h
}
b=l0>>(uint(l6)%32)
j=b<<(uint(l6)%32)
k=7
if l7!=0{goto c
}
if 1<l0-j{goto c
}
if b<2{a=k
goto a
}
c:if base.B2i32(b==0)&base.B2i32(l7==1)!=0{a=k
goto a
}
l=14
if l0==j{goto i
}
n=l
j:if l7!=2{goto k
}
o=n
l:a=o
a:p=15
if uint32(p)<=uint32(l1){goto m
}
q=l1
n:u= *(*int32)(unsafe.Add(d,uint32(l5+a*104+1592+q<<2-12)))
r=14
if uint32(r)<uint32(l1){goto o
}
s=0
p:c=u+s+i
b:return c
d:f=e
goto e
f:h=512
goto g
h:a=0
goto a
i:n=7
goto j
k:o=l
goto l
m:q=p
goto n
o:s=base.I32_clz(l1-r)<<10^32256
goto p
}
func Fn29863(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var i,j,c,d,e,f,b,k,l,g,s,h,t,n,u,v int32
var o,w,x,p,q,r int32
if l3<=0{}else{if l2<=0{}else{i=0
if l1!=0{j=i
}else{j=3
}
c=l3
d=l0+base.B2i32(l1!=i)
e=l0+j
for{f=e
b=d
k=l2
for{l=int32(*_u8(a,uint32(f)))
if l!=255{g=l*32897
s=int32(*_u8(a,uint32(b)))
h=23
t=int32(uint32(g*s)>>(uint(h)%32))
*_u8(a,uint32(b))=uint8(t)
n=b+1
u=int32(*_u8(a,uint32(n)))
v=int32(uint32(g*u)>>(uint(h)%32))
*_u8(a,uint32(n))=uint8(v)
o=b+2
w=int32(*_u8(a,uint32(o)))
x=int32(uint32(g*w)>>(uint(h)%32))
*_u8(a,uint32(o))=uint8(x)
}else{}
p=4
q=k-1
if q!=0{f=f+p
b=b+p
k=q
continue
}
break
break
}
r=1
if r<c{c=c-r
d=l4+d
e=l4+e
continue
}
break
break
}
}
}
return
}
func Fn29935(m*base.Module,l0 int32,l1 int32)int32{o:=m.M
var a,b,c,d,e,p,q,f,g,r,h,i,j,s,k,l int32
var n,t int32
a= *(*int32)(unsafe.Add(o,uint32(l1)))
b=24
c= *(*int32)(unsafe.Add(o,uint32(l0)))
d= *(*int32)(unsafe.Add(o,uint32(l1-4)))
e=int32(uint32(a)>>(uint(b)%32))+int32(uint32(c)>>(uint(b)%32))-int32(uint32(d)>>(uint(b)%32))
if uint32(e)<256{p=e
}else{p=int32(uint32(e^-1)>>(uint(b)%32))
}
q=24
f=255
g=a&f+c&f-d&f
if uint32(g)<256{r=g
}else{r=int32(uint32(g^-1)>>(uint(q)%32))
}
h=16
i=255
j=int32(uint32(a)>>(uint(h)%32))&i+int32(uint32(c)>>(uint(h)%32))&i-int32(uint32(d)>>(uint(h)%32))&i
if uint32(j)<256{s=j
}else{s=int32(uint32(j^-1)>>24)
}
k=8
l=255
n=int32(uint32(a)>>(uint(k)%32))&l+int32(uint32(c)>>(uint(k)%32))&l-int32(uint32(d)>>(uint(k)%32))&l
if uint32(n)<256{t=n
}else{t=int32(uint32(n^-1)>>24)
}
return p<<(uint(q)%32)+r+s<<16+t<<8
}
func Fn30065(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,i,e,j,c,k,d,l,n,o,p,q,r,s,t,f int32
var g,u,h int32
b= *_i32(a,uint32(l0)+84)
i= *_i32(a,uint32(l0)+88)
e=1
j=int32(*_u16(a,uint32(i<<(uint(e)%32))+uint32(_consts[212])))
c=l1+j
k=int32(*_u8(a,uint32(c)+96))
*_u8(a,uint32(b-4))=uint8(k)
d=3
l=int32(*_u8(a,uint32(c)+97))
*_u8(a,uint32(b-d))=uint8(l)
n=int32(*_u8(a,uint32(c)+98))
*_u8(a,uint32(b-2))=uint8(n)
o=int32(*_u8(a,uint32(c)+99))
*_u8(a,uint32(b-e))=uint8(o)
p= *_i32(a,uint32(l0)+88)
if p&d!=d{q=int32(*_u8(a,uint32(c)+67))
*_u8(a,uint32(b))=uint8(q)
r=int32(*_u8(a,uint32(c)+35))
*_u8(a,uint32(b+1))=uint8(r)
s=int32(*_u8(a,uint32(c)+3))
*_u8(a,uint32(b+2))=uint8(s)
}else{t= *_i32(a,uint32(b+4))
*_i32(a,uint32(b))=t
}
f= *_i32(a,uint32(l0)+88)
g=f+1
*_i32(a,uint32(l0)+88)=g
if g!=16{u=int32(*_u8(a,uint32(f)+uint32(_consts[213])))
*_i32(a,uint32(l0)+84)=l0+u+44
h=1
}else{h=0
}
return h
}
func Fn30199(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var i,b,e,f,j,c,d,B,k,l,n,o,p,q,r,g int32
var s,t,u,v,C,h,w,x,y,z,A int32
if 0<l2{i= -1
b=int32(int64(i<<(uint(l5)%32))^int64(i))
e=l0
f=l1
j=l2
c=l3
d=l4
for{B=int32(*_u16(a,uint32(c)))
k=2
l=f+k
n=int32(*_i16(a,uint32(l)))
o=int32(*_i16(a,uint32(e)))
p=int32(*_i16(a,uint32(f)))
q=e+k
r=int32(*_i16(a,uint32(q)))
g=B+(n+o*9+(p+r)*3+8)>>4
if g<b{s=g
}else{s=b
}
t=0
if t<=g{u=s
}else{u=t
}
*_u16(a,uint32(d))=uint16(u)
v=2
C=int32(*_u16(a,uint32(c+v)))
h=C+(p+r*9+(n+o)*3+8)>>4
if h<b{w=h
}else{w=b
}
x=0
if x<=h{y=w
}else{y=x
}
*_u16(a,uint32(d+v))=uint16(y)
z=4
A=j-1
if A!=0{e=q
f=l
j=A
c=c+z
d=d+z
continue
}
break
break
}
}else{}
return
}
func Fn30296(m*base.Module,l0 int32){a:=m.M
var f,r,b,s,g,h,c,i,t,u,d,j,v,k,l,n int32
var w,o,x,y,z,e,p int32
var q int64
f=0
r=m.G0
b=r-16
m.G0=b
s= *_i32(a,uint32(l0)+364)
q=0
*_i64(a,uint32(b)+8)=q
*_i64(a,uint32(b))=q
g= *_i32(a,uint32(l0)+244)
if f<g{goto a
}
b:m.G0=b+16
return
a:h=g
c=l0+248
i=f
c:t= *_i32(a,uint32(c))
u= *_i32(a,uint32(t)+20)
d=u<<2
j=b+d
v= *_i32(a,uint32(j))
if v==0{goto d
}
e=h
e:p=i+1
if p<e{h=e
c=c+4
i=p
goto c
}
goto b
d:k=d+(l0+88)
l= *_i32(a,uint32(k))
if l==0{goto f
}
o=l
g:x= *_i32(a,uint32(d+(s+92)))
Fn30280(m,l0,o,x)
a=m.M
y=m.ExcPending
if y!=0{goto h
}
*_i32(a,uint32(j))=1
z= *_i32(a,uint32(l0)+244)
e=z
goto e
f:n=Fn30354(m,l0)
a=m.M
w=m.ExcPending
if w==0{*_i32(a,uint32(k))=n
o=n
goto g
}
h:return
}
func Fn31080(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,c,j,k,l,n,o,p,q,r,f,e,s,t,g,h int32
var i,b int32
d=0
c= *_i32(a,uint32(l0)+8)
if c==d{b=d
goto a
}
j=int32(*_u8(a,uint32(l0)))
switch j{case 0:goto b
default:b=d
case 3:goto c
}
a:return b
c:l= *_i32(a,uint32(l0)+20)
n= *_i32(a,uint32(l0)+16)
if uint32(l1-n)<uint32(l){goto d
}
p= *_i32(a,uint32(l0)+12)
q=int32(*_u8(a,uint32(c)+1))
r=int32(*_u8(a,uint32(c)))
f=q|r<<8
e=c+2
e:if uint32(l1)<uint32(f){b=d
goto a
}
s=int32(*_u8(a,uint32(e+2)))
t=int32(*_u8(a,uint32(e+1)))
g=s|t<<8
if uint32(l1)<uint32(g){goto f
}
i=e+3
if uint32(i)<uint32(c+p){f=g
e=i
goto e
}
b=d
goto a
b:k=int32(*_u8(a,uint32(l1+c)))
b=k
goto a
d:o=int32(*_u8(a,uint32(l0)+24))
b=o
goto a
f:h=int32(*_u8(a,uint32(e)))
*_u8(a,uint32(l0)+24)=uint8(h)
*_i32(a,uint32(l0)+20)=g-f
*_i32(a,uint32(l0)+16)=f
b=h
goto a
}
func Fn31340(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var g,e,b,d,h,i,j,k,l,f,n,c,o,p,q,r int32
var s,t int32
g= *_i32(a,uint32(l1)+4)
if g!=0{e=0
for{b=l2+e
d=int32(*_u8(a,uint32(b+3)))
if d==0{*_i32(a,uint32(b))=0
}else{h=b+2
i=int32(*_u8(a,uint32(h)))
j=b+1
k=int32(*_u8(a,uint32(j)))
l=int32(*_u8(a,uint32(b)))
if d!=255{f=128
n=d*l+f
c=8
o=d*k+f
p=d*i+f
q=int32(uint32(int32(uint32(o)>>(uint(c)%32))+o)>>(uint(c)%32))
r=int32(uint32(int32(uint32(n)>>(uint(c)%32))+n)>>(uint(c)%32))
s=int32(uint32(int32(uint32(p)>>(uint(c)%32))+p)>>(uint(c)%32))
}else{q=k
r=l
s=i
}
*_u8(a,uint32(b))=uint8(s)
*_u8(a,uint32(h))=uint8(r)
*_u8(a,uint32(j))=uint8(q)
}
t=e+4
if uint32(t)<uint32(g){e=t
continue
}
break
break
}
}else{}
return
}
func Fn31451(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var ac,aM,s,y,b,z,t,ad,ae,af,ck,cl,aN,cm,cn,aO int32
var aP,co,aQ,aR,aS,ag,A,cp,u,j,cq,ah,B,aT,aU,aV int32
var v,aW,C,aX,aY,cr,aZ,a0,a1,cs,ct,ai,aj,cu,D,a2 int32
var cv,q,E,cw,cx,F,a3,ak,cy,cz,al,a4,cA,G,am,a5 int32
var an,a6,ao,cB,a7,a8,a9,cC,ap,aq,ar,H,I,g,r,cD int32
var as,ba,at,cE,J,cF,k,cG,h,au,av,bb,aw,bc,bd,be int32
var ax,bf,e,bg,bh,bi,ay,bj,c,bk,l,bl,bm,cH,az,bn int32
var K,bo,L,N,O,cI,bp,bq,br,bs,bt,bu,aA,bv,bw,P int32
var bx,Q,cJ,by,bz,bA,bB,R,cK,bC,bD,bE,bF,bG,w,bH int32
var S,n,T,aB,aC,cL,aD,bI,aE,cM,U,cN,o,cO,i,aF int32
var aG,bJ,aH,bK,bL,bM,aI,bN,f,bO,bP,bQ,aJ,bR,d,bS int32
var p,bT,bU,cP,aK,bV,V,bW,W,X,Y,cQ,bX,bY,bZ,b0 int32
var b1,b2,aL,b3,b4,Z,b5,aa,cR,b6,b7,b8,b9,ab,cS,ca int32
var cb,cc,cd,ce,x,cf int32
var cg,ch,cT,cU,ci,cj,cV,cW int64
_,_,_,_,_,_,_,_=cH,cI,cJ,cK,cP,cQ,cR,cS
ac= *_i32(a,uint32(l0)+48)
if l2==ac{goto c
}
aM= *_i32(a,uint32(l0)+80)
if ac<l2{goto l
}
s=2
m:if aM==s{goto g
}
if aM==0{goto h
}
y= *_i32(a,uint32(l0)+32)
b= *_i32(a,uint32(l0)+68)
z=b+28
t=(y-z)>>2
if t<0{goto n
}
if z!=y{goto o
}
p:ai=0
i:if ai==0{goto h
}
return 1
c: *_i32(a,uint32(l0)+48)=l2
*_i32(a,uint32(l0)+44)=l1
return 0
g:H= *_i32(a,uint32(l0)+56)
I= *_i32(a,uint32(l0)+52)
g= *_i32(a,uint32(l0)+48)
r= *_i32(a,uint32(l0)+44)
if ac<l2{goto q
}
S=0
n=S-g
T=S-l2
aB=S-H
aC=S-I
if T<aB{goto d
}
if aC<n{goto d
}
if T<=aC{goto r
}
aD=aC
s:if aB<=n{goto t
}
aE=aB
u:if n==aE{goto v
}
U=aE
w:if aD<U{goto d
}
cN= *_i32(a,uint32(l0)+28)
o= *_i32(a,uint32(l0)+32)
cO= *_i32(a,uint32(l0))
i=int32(uint32(aD-U)>>(uint(cO)%32))
aF=i+1
if uint32(cN)<=uint32(o+aF<<2){goto x
}
if r==l1{goto y
}
aJ=l1-r
ci=base.I64_extend_i32_s(aJ)
bR=U-n
d=T-n
cj=base.I64_extend_i32_s(d)
cV=base.I64_div_s(ci*base.I64_extend_i32_s(bR),cj)
bS=base.I32_wrap_i64(cV)
p=r+bS
*_i32(a,uint32(o))=p
bT=o+4
if i==0{goto z
}
bU=aJ*bR-bS*d
cP=base.B2i32(l1<p)
if l1<p{goto A
}
aK=bU
B:bV= *_i32(a,uint32(l0)+4)
cW=base.I64_div_s(base.I64_extend_i32_s(bV)*ci,cj)
V=base.I32_wrap_i64(cW)
bW=bV*aJ-d*V
if l1<p{goto C
}
W=bW
D:if l1<p{goto E
}
X=1
F:if i&1==0{goto G
}
Y=aK+W
cQ=base.B2i32(Y<d)
if Y<d{goto H
}
bX=X
I:bY=p+V+bX
*_i32(a,uint32(o)+4)=bY
if Y<d{goto J
}
bZ=d
K:b0=bY
b1=Y-bZ
b2=i-1
aL=o+8
L:if i==1{x=aL
goto a
}
b3=b0
b4=b1
Z=aL
b5=b2
M:aa=b4+W
cR=base.B2i32(aa<d)
if aa<d{goto N
}
b6=X
O:b7=b3+V+b6
*_i32(a,uint32(Z))=b7
b8=0
if aa<d{goto P
}
b9=d
Q:ab=aa-b9+W
cS=base.B2i32(ab<d)
if ab<d{goto R
}
ca=X
S:cb=V+b7+ca
*_i32(a,uint32(Z+4))=cb
if ab<d{goto T
}
cc=d
U:cd=Z+8
ce=b5-2
if ce!=0{b3=cb
b4=ab-cc
Z=cd
b5=ce
goto M
}
x=cd
a: *_i32(a,uint32(l0)+32)=x
d:cf=0
V:if cf==0{goto c
}
return 1
l:s=1
goto m
h:aj= *_i32(a,uint32(l0)+68)
if aj!=0{goto W
}
X:D= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l0)+68)=D
a2=D+28
*_i32(a,uint32(l0)+32)=a2
cv= *_i32(a,uint32(l0)+28)
if uint32(cv)<=uint32(a2){goto Y
}
*_i32(a,uint32(D)+12)=0
q=D
Z:E=int32(*_u8(a,uint32(l0)+40))
*_u16(a,uint32(q)+20)=uint16(E)
if s==1{goto aa
}
cz= *_i32(a,uint32(l0)+8)
al= *_i32(a,uint32(l0)+48)
a4= *_i32(a,uint32(l0)+4)
if cz<=al&(a4-1){goto ab
}
ac:G=al&(0-a4)
am=al
j:a5= *_i32(a,uint32(l0)+56)
if G<a5{goto ad
}
an=a5
ae:a6= *_i32(a,uint32(l0)+52)
if a6<an{goto af
}
ao=a6
ag:cB= *_i32(a,uint32(l0))
*_i32(a,uint32(q)+16)=ao>>(uint(cB)%32)
a7=0
a8=80
if ao!=am{ap=s
aq=a8
ar=a7
goto k
}
a9= *_i32(a,uint32(l0)+32)
cC= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(a9))=cC
*_i32(a,uint32(l0)+32)=a9+4
ap=s
aq=a8
ar=a7
k: *_i32(a,uint32(l0+aq))=ap
if ar==0{goto g
}
return 1
n: *_i32(a,uint32(l0)+36)=99
ai=1
goto i
ah: *_i32(a,uint32(l0)+36)=98
ai=1
goto i
o: *_i32(a,uint32(b)+12)=t
ad= *_i32(a,uint32(l0)+4)
ae= *_i32(a,uint32(l0)+48)
af=int32(*_u16(a,uint32(b)+20))
if af&8!=0{goto ai
}
cm= *_i32(a,uint32(l0)+8)
if cm<=(ae+ad-1)&(0-ad)-ae{goto aj
}
ak:aO=1
aP=t-aO
*_i32(a,uint32(b)+8)=aP
co= *_i32(a,uint32(b)+16)
aQ=co+aO
aR=aQ-t
*_i32(a,uint32(b)+16)=aR
aS=z+aP<<2
ag=aQ
A=aR
al:cp= *_i32(a,uint32(aS))
*_i32(a,uint32(b)+24)=cp
u= *_i32(a,uint32(l0)+28)
j= *_i32(a,uint32(l0)+64)
if j!=0{goto am
}
an: *_i32(a,uint32(u+j<<2))=ag
ao:if j==0{goto ap
}
ah=j<<2+u-4
B=j
aq:aT= *_i32(a,uint32(ah))
if aT<=A{goto ar
}
aU=B-1
if aU!=0{ah=ah-4
B=aU
goto aq
}
v= -1
e:aW=u-4
*_i32(a,uint32(l0)+28)=aW
if uint32(aW)<=uint32(y){goto ah
}
C=u+v<<2
aX=v+1
aY=A
as:cr= *_i32(a,uint32(C))
*_i32(a,uint32(C))=aY
aZ=aX-1
if 0<=aZ{C=C-4
aX=aZ
aY=cr
goto as
}
*_i32(a,uint32(l0)+64)=j+1
at:a0= *_i32(a,uint32(l0)+76)
if a0==0{goto au
}
a1=a0
av: *_i32(a,uint32(b))=y
*_i32(a,uint32(b)+4)=a1
cs=int32(*_u16(a,uint32(l0)+60))
ct=cs+1
*_u16(a,uint32(l0)+60)=uint16(ct)
goto p
ai:ck= *_i32(a,uint32(l0)+8)
if ck<=(ad-1)&ae{goto aw
}
ax: *_i32(a,uint32(b)+8)=0
aN= *_i32(a,uint32(b)+16)
aS=z
ag=aN+t
A=aN
goto al
aw:cl=af|16
*_u16(a,uint32(b)+20)=uint16(cl)
goto ax
aj:cn=af|32
*_u16(a,uint32(b)+20)=uint16(cn)
goto ak
am:cq= *_i32(a,uint32(u+j<<2))
if ag<=cq{goto ao
}
goto an
ap:v= -1
goto e
ar:aV=B-1
if B<=0{v=aV
goto e
}
if A<=aT{goto at
}
v=aV
goto e
au: *_i32(a,uint32(l0)+76)=b
a1=b
goto av
W:cu= *_i32(a,uint32(aj)+12)
if cu==0{q=aj
goto Z
}
goto X
Y:ap=98
aq=36
ar=1
goto k
aa:cw=E|8
*_u16(a,uint32(q)+20)=uint16(cw)
cx= *_i32(a,uint32(l0)+8)
F= *_i32(a,uint32(l0)+48)
a3= *_i32(a,uint32(l0)+4)
ak=(F+a3-1)&(0-a3)
if ak-F<cx{G=ak
am=F
goto j
}
cy=E|40
*_u16(a,uint32(q)+20)=uint16(cy)
G=ak
am=F
goto j
ab:cA=E|16
*_u16(a,uint32(q)+20)=uint16(cA)
goto ac
ad:an=G
goto ae
af:ao=an
goto ag
q:if l2<I{goto f
}
if H<g{goto f
}
if l2<=H{goto ay
}
as=H
az:if I<=g{goto aA
}
at=I
aB:if g==at{goto aC
}
J=at
aD:if as<J{goto f
}
cF= *_i32(a,uint32(l0)+28)
k= *_i32(a,uint32(l0)+32)
cG= *_i32(a,uint32(l0))
h=int32(uint32(as-J)>>(uint(cG)%32))
au=h+1
if uint32(cF)<=uint32(k+au<<2){goto aE
}
if r==l1{goto aF
}
ay=l1-r
cg=base.I64_extend_i32_s(ay)
bj=J-g
c=l2-g
ch=base.I64_extend_i32_s(c)
cT=base.I64_div_s(cg*base.I64_extend_i32_s(bj),ch)
bk=base.I32_wrap_i64(cT)
l=r+bk
*_i32(a,uint32(k))=l
bl=k+4
if h==0{goto aG
}
bm=ay*bj-bk*c
cH=base.B2i32(l1<l)
if l1<l{goto aH
}
az=bm
aI:bn= *_i32(a,uint32(l0)+4)
cU=base.I64_div_s(base.I64_extend_i32_s(bn)*cg,ch)
K=base.I32_wrap_i64(cU)
bo=bn*ay-c*K
if l1<l{goto aJ
}
L=bo
aK:if l1<l{goto aL
}
N=1
aM:if h&1==0{goto aN
}
O=az+L
cI=base.B2i32(O<c)
if O<c{goto aO
}
bp=N
aP:bq=l+K+bp
*_i32(a,uint32(k)+4)=bq
if O<c{goto aQ
}
br=c
aR:bs=bq
bt=O-br
bu=h-1
aA=k+8
aS:if h==1{w=aA
goto b
}
bv=bs
bw=bt
P=aA
bx=bu
aT:Q=bw+L
cJ=base.B2i32(Q<c)
if Q<c{goto aU
}
by=N
aV:bz=bv+K+by
*_i32(a,uint32(P))=bz
bA=0
if Q<c{goto aW
}
bB=c
aX:R=Q-bB+L
cK=base.B2i32(R<c)
if R<c{goto aY
}
bC=N
aZ:bD=K+bz+bC
*_i32(a,uint32(P+4))=bD
if R<c{goto a0
}
bE=c
a1:bF=P+8
bG=bx-2
if bG!=0{bv=bD
bw=R-bE
P=bF
bx=bG
goto aT
}
w=bF
b: *_i32(a,uint32(l0)+32)=w
f:bH=0
a2:if bH==0{goto c
}
return 1
ay:cD= *_i32(a,uint32(l0)+4)
as=l2&(0-cD)
goto az
aA:ba= *_i32(a,uint32(l0)+4)
at=(g+ba-1)&(0-ba)
goto aB
aC:cE= *_i32(a,uint32(l0)+4)
J=cE+g
goto aD
aE: *_i32(a,uint32(l0)+36)=98
bH=1
goto a2
aF:av=au&7
if av!=0{goto a3
}
be=au
ax=k
a4:if uint32(h)<7{w=ax
goto b
}
bf=be
e=ax
a5: *_i32(a,uint32(e))=l1
*_i32(a,uint32(e+28))=l1
*_i32(a,uint32(e+24))=l1
*_i32(a,uint32(e+20))=l1
*_i32(a,uint32(e+16))=l1
*_i32(a,uint32(e+12))=l1
bg=8
*_i32(a,uint32(e+bg))=l1
*_i32(a,uint32(e+4))=l1
bh=e+32
bi=bf-bg
if bi!=0{bf=bi
e=bh
goto a5
}
w=bh
goto b
a3:bb=av
aw=k
a6: *_i32(a,uint32(aw))=l1
bc=aw+4
bd=bb-1
if bd!=0{bb=bd
aw=bc
goto a6
}
be=h-av+1
ax=bc
goto a4
aG:w=bl
goto b
aH:az=0-bm
goto aI
aJ:L=0-bo
goto aK
aL:N= -1
goto aM
aN:bs=l
bt=az
bu=h
aA=bl
goto aS
aO:bp=0
goto aP
aQ:br=0
goto aR
aU:by=0
goto aV
aW:bB=bA
goto aX
aY:bC=bA
goto aZ
a0:bE=0
goto a1
r:cL= *_i32(a,uint32(l0)+4)
aD=T&(0-cL)
goto s
t:bI= *_i32(a,uint32(l0)+4)
aE=(n+bI-1)&(0-bI)
goto u
v:cM= *_i32(a,uint32(l0)+4)
U=cM+n
goto w
x: *_i32(a,uint32(l0)+36)=98
cf=1
goto V
y:aG=aF&7
if aG!=0{goto a7
}
bM=aF
aI=o
a8:if uint32(i)<7{x=aI
goto a
}
bN=bM
f=aI
a9: *_i32(a,uint32(f))=l1
*_i32(a,uint32(f+28))=l1
*_i32(a,uint32(f+24))=l1
*_i32(a,uint32(f+20))=l1
*_i32(a,uint32(f+16))=l1
*_i32(a,uint32(f+12))=l1
bO=8
*_i32(a,uint32(f+bO))=l1
*_i32(a,uint32(f+4))=l1
bP=f+32
bQ=bN-bO
if bQ!=0{bN=bQ
f=bP
goto a9
}
x=bP
goto a
a7:bJ=aG
aH=o
ba: *_i32(a,uint32(aH))=l1
bK=aH+4
bL=bJ-1
if bL!=0{bJ=bL
aH=bK
goto ba
}
bM=i-aG+1
aI=bK
goto a8
z:x=bT
goto a
A:aK=0-bU
goto B
C:W=0-bW
goto D
E:X= -1
goto F
G:b0=p
b1=aK
b2=i
aL=bT
goto L
H:bX=0
goto I
J:bZ=0
goto K
N:b6=0
goto O
P:b9=b8
goto Q
R:ca=b8
goto S
T:cc=0
goto U
}
func Fn31481(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,j,c,h,e,b,k,i,l,f int32
var d,n,o,p,q,r int64
g=0
j=m.G0
c=j-16
m.G0=c
h= *_i32(a,uint32(l3))
e= *_i32(a,uint32(l3)+4)
*_i32(a,uint32(c)+12)=g
if h==g{goto b
}
b=Fn30775(m,h,40,c+12)
a=m.M
k=m.ExcPending
if k!=0{goto c
}
i= *_i32(a,uint32(c)+12)
if i!=0{f=i
goto a
}
d=0
*_i64(a,uint32(b)+32)=d
*_i64(a,uint32(b)+24)=d
*_i64(a,uint32(b)+16)=d
*_i64(a,uint32(b)+8)=d
*_i64(a,uint32(b))=d
*_i32(a,uint32(b)+32)=3
n= *_i64(a,uint32(e))
*_i64(a,uint32(b))=n
o= *_i64(a,uint32(l0))
*_i64(a,uint32(b)+16)=o
p= *_i64(a,uint32(l1))
*_i64(a,uint32(b)+24)=p
q= *_i64(a,uint32(l2))
*_i64(a,uint32(b)+8)=q
l= *_i32(a,uint32(e)+8)
*_i32(a,uint32(b)+36)=l
*_i32(a,uint32(e)+8)=b
r= *_i64(a,uint32(l2))
*_i64(a,uint32(e))=r
f=0
a:m.G0=c+16
return f
b:f=6
goto a
c:return 0
}
func Fn31489(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,b,e,h,i,j,f,k,l,n,o,p,q,g,r,c int32
_=l
d=m.G0
b=d+ -64
m.G0=b
e=6
if l1==0{c=e
goto a
}
if l0==0{c=e
goto a
}
if l2==0{c=e
goto a
}
*_i32(a,uint32(b)+20)=l1
*_i32(a,uint32(b)+12)=l4
*_i32(a,uint32(b)+8)=l3
*_i32(a,uint32(b)+48)=l0
*_i32(a,uint32(b)+44)=20209
*_i32(a,uint32(b)+40)=20210
h= *_i32(a,uint32(l2))
*_i32(a,uint32(b)+24)=h
i=Fn15006(m,d+-56,47)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
if i!=0{c=e
goto a
}
f=Fn15008(m,d+-56,4)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
if f!=1{goto c
}
o= *_i32(a,uint32(b)+28)
*_i32(a,uint32(l2))=o
p=Fn15010(m,d+-56)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
g=p
d:if 7<uint32(g+5){goto e
}
r=int32(*_u8(a,uint32(g)+uint32(_consts[214])))
c=r
a:m.G0=b- -64
return c
b:return 0
c:l=Fn15010(m,d+-56)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
if f!=0{g=f
goto d
}
c=10
goto a
e:c=0
goto a
}
func Fn31519(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var g,e,h,i,b,c,j,f,k,l,n,o int32
var p,q,r,s,d,t,u,v,w int64
g=1
*_u8(a,uint32(l0)+68)=uint8(g)
e=0
*_i32(a,uint32(l0)+64)=e
*_i32(a,uint32(l0)+8)=l3
*_i32(a,uint32(l0)+4)=l1
h= *_i32(a,uint32(l1)+100)
*_i32(a,uint32(l0))=h
if l3==e{}else{i= *_i32(a,uint32(l3)+156)
b= *_i32(a,uint32(i))
*_i32(a,uint32(l0)+12)=b
*_i32(a,uint32(l0)+20)=b+56
*_i32(a,uint32(l0)+16)=b+20
c=0
*_i32(a,uint32(b)+20)=c
*_i32(a,uint32(b)+36)=c
*_i32(a,uint32(b)+48)=c
p= *_i64(a,uint32(b)+28)
*_i64(a,uint32(b)+64)=p
j= *_i32(a,uint32(b)+52)
*_i32(a,uint32(b)+88)=j
q= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+56)=q
r= *_i64(a,uint32(b)+36)
*_i64(a,uint32(b)+72)=r
s= *_i64(a,uint32(b)+44)
*_i64(a,uint32(b)+80)=s
f=0
*_i32(a,uint32(l0)+72)=f
k= *_i32(a,uint32(l2)+40)
l= *_i32(a,uint32(k))
*_i32(a,uint32(l0)+76)=l
if l4==f{}else{n= *_i32(a,uint32(l3)+156)
o= *_i32(a,uint32(n)+36)
*_i32(a,uint32(l0)+72)=o
}
}
d=0
*_i64(a,uint32(l0)+40)=d
*_i64(a,uint32(l0)+32)=d
*_i64(a,uint32(l0)+24)=d
t= *(*int64)(unsafe.Add(a,_consts[215]))
*_i64(a,uint32(l0)+80)=t
u= *(*int64)(unsafe.Add(a,_consts[216]))
*_i64(a,uint32(l0)+88)=u
v= *(*int64)(unsafe.Add(a,_consts[217]))
*_i64(a,uint32(l0)+96)=v
w= *(*int64)(unsafe.Add(a,_consts[218]))
*_i64(a,uint32(l0)+104)=w
return
}
func Fn31682(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,g,h,i,j,e,k,l,n,o,p,q,r,s,t,d int32
var u,v,w,x,y,z,f,A,B,C,D,E,b,F int32
c=0
g=m.G0
h=m.G4
if g-h<65536{goto b
}
i=m.G0
m.G0=i-32
j= *_i32(a,uint32(l0))
e=4
k= *_i32(a,uint32(j-e))
l= *_i32(a,uint32(k)+4)
n= *_i32(a,uint32(l1))
o= *_i32(a,uint32(n-e))
p= *_i32(a,uint32(o)+4)
if l!=p{b=c
goto a
}
q=int32(*_u8(a,uint32(l1)+140))
r=int32(*_u8(a,uint32(l0)+140))
if 15<uint32(q^r){b=c
goto a
}
s=int32(*_u16(a,uint32(l1)+141))
t=int32(*_u16(a,uint32(l0)+141))
d=s^t
if d&127!=0{b=c
goto a
}
if d&1920!=0{b=c
goto a
}
u=int32(*_u8(a,uint32(l0)+143))
v=int32(*_u8(a,uint32(l1)+143))
if u!=v{b=c
goto a
}
if d&30720!=0{b=c
goto a
}
w= *_i32(a,uint32(l0)+144)
x= *_i32(a,uint32(l1)+144)
if w!=x{b=c
goto a
}
y= *_i32(a,uint32(l0)+148)
z= *_i32(a,uint32(l1)+148)
if y!=z{b=c
goto a
}
f= *_i32(a,uint32(l0)+136)
A= *_i32(a,uint32(l1)+136)
B= *_i32(a,uint32(f))
C= *_i32(a,uint32(B)+12)
D=m.T0[C].(func(*base.Module,int32,int32)int32)(m,f,A)
a=m.M
E=m.ExcPending
if E!=0{goto c
}
b=D
a:F=m.G0
m.G0=F+32
return b
b:base.Wasm_trap_unreachable()
for{}
c:return 0
}
func Fn31738(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var n,o,p,b,e,q,f,r,g,s,h,t,u,v,w,x int32
var y,z,A,B,C,D,E,F,G,H,I,J,K,L,N,O int32
var P,Q,R,S,T,U,V,W,X,j,c,Y,Z,aa,ab,ac int32
var ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao,ap,k,d,aq int32
var ar,i,as,at,au,av,l int32
_,_,_,_,_=w,A,C,as,au
n=m.G0
o=m.G4
if n-o<65536{goto e
}
p=m.G0
b=p-240
m.G0=b
e=0
q= *_i32(a,uint32(l3))
if q<=e{goto f
}
l=e
g:m.G0=b+240
return l
e:base.Wasm_trap_unreachable()
for{}
f:f=Fn15043(m,l1,25987672,25987892,0)
a=m.M
r=m.ExcPending
if r!=0{goto c
}
g=Fn34399(m,b+204)
a=m.M
s=m.ExcPending
if s!=0{goto c
}
h=Fn34399(m,b+168)
a=m.M
t=m.ExcPending
if t!=0{goto c
}
u= *_i32(a,uint32(f))
v= *_i32(a,uint32(u)+48)
w=m.T0[v].(func(*base.Module,int32,int32)int32)(m,f,g)
a=m.M
x=m.ExcPending
if x!=0{goto c
}
y= *_i32(a,uint32(f))
z= *_i32(a,uint32(y)+44)
A=m.T0[z].(func(*base.Module,int32,int32)int32)(m,f,h)
a=m.M
B=m.ExcPending
if B!=0{goto c
}
C=Fn34420(m,g,25829667,b,157,l3)
a=m.M
D=m.ExcPending
if D!=0{goto c
}
E= *_i32(a,uint32(l3))
if 0<E{i=e
goto d
}
F=Fn34287(m,b,25833292)
a=m.M
if F==0{goto h
}
G=Fn34287(m,b,8905990)
a=m.M
if G==0{goto i
}
H=Fn34287(m,b,8460865)
a=m.M
if H==0{goto j
}
I=Fn34287(m,b,9107744)
a=m.M
if I==0{goto k
}
J=Fn34287(m,b,8766385)
a=m.M
if J==0{goto l
}
K=Fn34287(m,b,8796923)
a=m.M
if K==0{goto m
}
L=Fn34287(m,b,9114130)
a=m.M
if L==0{goto n
}
N=Fn34287(m,b,8436115)
a=m.M
if N==0{goto o
}
O=Fn34287(m,b,8905932)
a=m.M
if O==0{goto p
}
P=Fn34287(m,b,8766600)
a=m.M
if P==0{goto q
}
Q=Fn34287(m,b,9113292)
a=m.M
if Q==0{goto r
}
R=Fn34287(m,b,9113940)
a=m.M
if R==0{goto s
}
S=Fn34287(m,b,8779679)
a=m.M
if S==0{goto t
}
T=Fn34287(m,b,9423714)
a=m.M
if T==0{goto u
}
U=Fn34287(m,b,8817723)
a=m.M
if U==0{goto v
}
V=Fn34287(m,b,9150156)
a=m.M
if V==0{goto w
}
W=Fn34287(m,b,9152365)
a=m.M
if W==0{goto x
}
X=Fn34287(m,b,9149731)
a=m.M
if X!=0{goto y
}
j=17
z:c=j
a:if c== -1{i=e
goto d
}
Y=Fn34287(m,b,25833292)
a=m.M
if Y==0{goto A
}
Z=Fn34287(m,b,8905990)
a=m.M
if Z==0{goto B
}
aa=Fn34287(m,b,8460865)
a=m.M
if aa==0{goto C
}
ab=Fn34287(m,b,9107744)
a=m.M
if ab==0{goto D
}
ac=Fn34287(m,b,8766385)
a=m.M
if ac==0{goto E
}
ad=Fn34287(m,b,8796923)
a=m.M
if ad==0{goto F
}
ae=Fn34287(m,b,9114130)
a=m.M
if ae==0{goto G
}
af=Fn34287(m,b,8436115)
a=m.M
if af==0{goto H
}
ag=Fn34287(m,b,8905932)
a=m.M
if ag==0{goto I
}
ah=Fn34287(m,b,8766600)
a=m.M
if ah==0{goto J
}
ai=Fn34287(m,b,9113292)
a=m.M
if ai==0{goto K
}
aj=Fn34287(m,b,9113940)
a=m.M
if aj==0{goto L
}
ak=Fn34287(m,b,8779679)
a=m.M
if ak==0{goto M
}
al=Fn34287(m,b,9423714)
a=m.M
if al==0{goto N
}
am=Fn34287(m,b,8817723)
a=m.M
if am==0{goto O
}
an=Fn34287(m,b,9150156)
a=m.M
if an==0{goto P
}
ao=Fn34287(m,b,9152365)
a=m.M
if ao==0{goto Q
}
ap=Fn34287(m,b,9149731)
a=m.M
if ap!=0{goto R
}
k=17
S:d=k
b:aq=Fn31656(m,d,h,l3)
a=m.M
ar=m.ExcPending
if ar!=0{goto c
}
i=aq
d:as=Fn34397(m,h)
a=m.M
at=m.ExcPending
if at!=0{goto c
}
au=Fn34397(m,g)
a=m.M
av=m.ExcPending
if av==0{l=i
goto g
}
c:return 0
h:c=0
goto a
i:c=1
goto a
j:c=2
goto a
k:c=3
goto a
l:c=4
goto a
m:c=5
goto a
n:c=6
goto a
o:c=7
goto a
p:c=8
goto a
q:c=9
goto a
r:c=10
goto a
s:c=11
goto a
t:c=12
goto a
u:c=13
goto a
v:c=14
goto a
w:c=15
goto a
x:c=16
goto a
y:j= -1
goto z
A:d=0
goto b
B:d=1
goto b
C:d=2
goto b
D:d=3
goto b
E:d=4
goto b
F:d=5
goto b
G:d=6
goto b
H:d=7
goto b
I:d=8
goto b
J:d=9
goto b
K:d=10
goto b
L:d=11
goto b
M:d=12
goto b
N:d=13
goto b
O:d=14
goto b
P:d=15
goto b
Q:d=16
goto b
R:k= -1
goto S
}
func Fn32339(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var j,k,l,b,n,o,p,c,q,r,d,g,h,e,s,t int32
var u,f,i int32
j=m.G0
k=m.G4
if j-k<65536{goto d
}
l=m.G0
b=l-16
m.G0=b
n=int32(*_u8(a,uint32(l0)+208))
if n!=0{goto e
}
*_i64(a,uint32(b)+8)= -4294967296
*_i32(a,uint32(b)+4)=25935596
o= *_i32(a,uint32(l0))
p= *_i32(a,uint32(o)+92)
c=m.T0[p].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,b+4,l2)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(b)+8)
if r!=0{goto f
}
*_i32(a,uint32(l3))=6
d=0
if c==d{f=d
goto b
}
g= *_i32(a,uint32(c-4))
if g!=0{goto g
}
c:Fn33742(m,c-8)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
f=d
b:i=f
h:m.G0=b+16
return i
d:base.Wasm_trap_unreachable()
for{}
e: *_i32(a,uint32(l3))=65804
i=0
goto h
a:return 0
f:f=c
goto b
g:h=96
e=g*h+c-h
i:s=Fn32044(m,e)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if c!=s{e=e-96
goto i
}
goto c
goto c
}
func Fn32522(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var j,k,l,b,c,n,o,p,f,d,q,r,g,s,t,h int32
var i,u,v,e,w,x,y int32
_,_=u,w
j=m.G0
k=m.G4
if j-k<65536{goto c
}
l=m.G0
b=l-128
m.G0=b
c= *_i32(a,uint32(l0)+780)
if c!=0{goto d
}
e:f= *_i32(a,uint32(l0)+776)
d=Fn32395(m,b,l1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn32696(m,l2+96,d,l3)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
g=5
if f==0{e=g
goto b
}
s= *_i32(a,uint32(l3))
if 0<s{e=g
goto b
}
Fn33117(m,b- -64,f,d)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
h=Fn33534(m,b- -64)
a=m.M
if h<0{goto f
}
i=h
g:u=Fn35521(m,b- -64)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
e=i
b:w=Fn32393(m,d)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(l2)+180)=l0+e*96+8
y= *_i32(a,uint32(l0)+784)
*_i32(a,uint32(l2)+176)=y
m.G0=b+128
return
c:base.Wasm_trap_unreachable()
for{}
d:n= *_i32(a,uint32(c))
o= *_i32(a,uint32(n)+8)
m.T0[o].(func(*base.Module,int32,int32,int32,int32))(m,c,l1,l2,l3)
a=m.M
p=m.ExcPending
if p==0{goto e
}
a:return
f:i=5
goto g
}
func Fn32528(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var d,j,k,l,e,n,o,p,q,b,c,f,r,g,s,t int32
var u,v,h,w,x,y,i,z,A,B,C int32
d=0
j=m.G0
k=m.G4
if j-k<65536{goto c
}
l=m.G0
m.G0=l-32
e= *_i32(a,uint32(l0)+148)
n= *_i32(a,uint32(e))
o= *_i32(a,uint32(n)+8)
m.T0[o].(func(*base.Module,int32,int32,int32,int32))(m,e,l1,l2,l3)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l0)+104)
if 0<q{goto d
}
e:x= *_i32(a,uint32(l3))
if x<=0{goto f
}
b:C=m.G0
m.G0=C+32
return
c:base.Wasm_trap_unreachable()
for{}
a:return
g:y= *_i32(a,uint32(l0)+100)
i= *_i32(a,uint32(y+c))
z= *_i32(a,uint32(i))
A= *_i32(a,uint32(z)+8)
m.T0[A].(func(*base.Module,int32,int32,int32,int32))(m,i,l1,l2,l3)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
d:b=0
c=d
f=d
h:r= *_i32(a,uint32(l0)+144)
g=r+b
s= *_i32(a,uint32(g))
t= *_i32(a,uint32(s)+16)
u=m.T0[t].(func(*base.Module,int32,int32)int32)(m,g,l2+336)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u!=0{goto g
}
h=f+1
w= *_i32(a,uint32(l0)+104)
if h<w{b=b+12
c=c+4
f=h
goto h
}
goto e
f: *_i32(a,uint32(l3))=5
goto b
}
func Fn33035(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,n,h,o,p,q,r,s,d,t,u,v,w,x,y,z int32
var A,B,e,f,g,i,j,b int32
var k,l int64
c=0
n= *_i32(a,uint32(l0))
h=4
o= *_i32(a,uint32(n-h))
p= *_i32(a,uint32(o)+4)
q= *_i32(a,uint32(l1))
r= *_i32(a,uint32(q-h))
s= *_i32(a,uint32(r)+4)
if p!=s{b=c
goto a
}
d= *_i32(a,uint32(l0)+16)
t= *_i32(a,uint32(l1)+16)
if d!=t{b=c
goto a
}
u= *_i32(a,uint32(l0)+360)
v= *_i32(a,uint32(l1)+360)
if u!=v{b=c
goto a
}
w= *_i32(a,uint32(l0)+368)
x= *_i32(a,uint32(l1)+368)
if w!=x{b=c
goto a
}
y=int32(*_u8(a,uint32(l0)+372))
z=int32(*_u8(a,uint32(l1)+372))
if y!=z{b=c
goto a
}
if d<=0{b=1
goto a
}
A= *_i32(a,uint32(l1)+24)
B= *_i32(a,uint32(l0)+24)
e=B
f=A
g=d-1
b:k= *_i64(a,uint32(e))
l= *_i64(a,uint32(f))
i=base.B2i32(k==l)
if k!=l{b=i
goto a
}
j=8
if g!=0{e=e+j
f=f+j
g=g-1
goto b
}
b=i
a:return b
}
func Fn33054(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var n,d,x,y,e,o,k,b,z,p,f,q,r,l,A,g int32
var h,s,c,B,t,u,i,C,D,E,F,v,j,G,H,I int32
var J,K,w,L,N,O,P int32
_,_=A,L
n=int32(*_i8(a,uint32(l0)+17))
if n==0{goto b
}
if n<0{goto e
}
d=l0+20
if l1==l2{goto f
}
e= *_i32(a,uint32(d)+8)
o= *_i32(a,uint32(e))
if o<=l1{goto g
}
t=o
h:u=base.B2i32(l2<t)
i:if u!=0{goto b
}
i=l0+172
C=Fn35437(m,i,l1,l2)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn35444(m,C,d)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(i)+16)
v=base.I32_div_s(F,int32(2))
if v<=0{goto d
}
j=0
j:G= *_i32(a,uint32(i)+8)
H= *_i32(a,uint32(G+j<<3))
I= *_i32(a,uint32(i)+8)
J= *_i32(a,uint32(I+j<<3+4))
Fn33055(m,l0,H,J-1,l3)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
w=j+1
if v!=w{j=w
goto j
}
d:P= *_i32(a,uint32(l0)+640)
return base.B2i32(P<=0)
b:Fn33055(m,l0,l1,l2,l3)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto d
k:L=Fn35404(m,l0+20,l1,l2)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto b
e:if l3!=192{goto k
}
return 1
f:x=Fn35425(m,d,l1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x==0{goto b
}
return 1
a:return 0
g:k= *_i32(a,uint32(d)+16)
b=k-1
if k<2{c=b
goto c
}
z= *_i32(a,uint32(e+k<<2-8))
if z<=l1{c=b
goto c
}
p=int32(uint32(b)>>1)
if p==0{c=b
goto c
}
f=p
q=0
r=b
l:l= *_i32(a,uint32(e+f<<2))
A=base.B2i32(l1<l)
if l1<l{goto m
}
g=f
n:if l1<l{goto o
}
h=r
p:s=int32(uint32(g+h)>>1)
if g!=s{f=s
q=g
r=h
goto l
}
c=h
c:if c&1!=0{u=0
goto i
}
B= *_i32(a,uint32(e+c<<2))
t=B
goto h
m:g=q
goto n
o:h=f
goto p
}
func Fn33095(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,Y,Z,aa,ab,w,ac,ad,ae,af,ag,x,y,z,A,ah int32
var ai,B,C,p,aj,ak,D,E,q,al,F,f,c,g,am,an int32
var G,ao,H,ap,I,r,aq,s,J,ar,K,as,t,at,u,au int32
var L,av,N,k,O,i,aw,j,ax,P,ay,az,Q,aA,aB,R int32
var aC,aD,S,aE,aF,T,b,e,l,U,V,aG,aH,aI,aJ,n int32
var o,aK,v,W,aL,aM,aN,aO,d,X,aP int32
h=0
Y=m.G0
Z=m.G4
if Y-Z<65536{goto h
}
aa=m.G0
m.G0=aa-32
if l0==l1{goto i
}
ab= *_i32(a,uint32(l0))
w=4
ac= *_i32(a,uint32(ab-w))
ad= *_i32(a,uint32(ac)+4)
ae= *_i32(a,uint32(l1))
af= *_i32(a,uint32(ae-w))
ag= *_i32(a,uint32(af)+4)
if base.B2i32(ad==ag)==0{d=h
goto a
}
x=76
y=l0+x
z=l1+x
A=9844351
ah=int32(*_u8(a,uint32(z)+4))
switch ah{case 0:p=A
goto d
case 1:goto j
case 2:goto k
default:}
l:base.Wasm_trap_unreachable()
for{}
h:base.Wasm_trap_unreachable()
for{}
f:aP=m.G0
m.G0=aP+32
return X
i:X=1
goto f
a:X=d
goto f
m:if base.B2i32(al==0)==0{d=h
goto a
}
F=112
f=l0+F
c=l1+F
g=0
if f==c{goto n
}
am= *_i32(a,uint32(f)+4)
an= *_i32(a,uint32(c)+4)
if am!=an{b=g
goto b
}
G=int32(*_u16(a,uint32(f)+12))
if G&1!=0{goto o
}
H=int32(*_u16(a,uint32(c)+12))
if H&1!=0{b=g
goto b
}
ap= *_i32(a,uint32(f)+16)
I=base.I32_extend16_s(G)
if I<0{goto p
}
r=I>>5
q:aq= *_i32(a,uint32(c)+16)
s=base.I32_extend16_s(H)
if s<0{goto r
}
J=s>>5
s:if r!=J{b=g
goto b
}
ar= *_i32(a,uint32(c)+24)
if s&2!=0{goto t
}
K=ar
u:as=Fn35533(m,l0+120,K,r)
a=m.M
if as==0{b=g
goto b
}
v:t= *_i32(a,uint32(f)+80)
at= *_i32(a,uint32(c)+80)
if t!=at{b=g
goto b
}
u=1
if t<=0{b=u
goto b
}
au= *_i32(a,uint32(f)+72)
L= *_i32(a,uint32(au))
av= *_i32(a,uint32(c)+72)
N= *_i32(a,uint32(av))
if L==N{b=u
goto b
}
k=0
O=t
w:i=k+L
aw= *_i32(a,uint32(i))
j=k+N
ax= *_i32(a,uint32(j))
if aw!=ax{goto x
}
P=4
ay= *_i32(a,uint32(i+P))
az= *_i32(a,uint32(j+P))
if ay!=az{goto y
}
Q=8
aA=int32(*_u16(a,uint32(i+Q)))
aB=int32(*_u16(a,uint32(j+Q)))
if aA!=aB{goto z
}
R=10
aC=int32(*_u16(a,uint32(i+R)))
aD=int32(*_u16(a,uint32(j+R)))
if aC!=aD{goto A
}
S=12
aE= *_i32(a,uint32(i+S))
aF= *_i32(a,uint32(j+S))
if aE!=aF{goto B
}
T=O-1
if T!=0{k=k+16
O=T
goto w
}
b=u
b:e=b
c:if e==0{d=h
goto a
}
l= *_i32(a,uint32(l0)+212)
U=0
V= *_i32(a,uint32(l1)+212)
if base.B2i32(l==U)==base.B2i32(V!=U){d=h
goto a
}
if l!=0{goto C
}
D:n= *_i32(a,uint32(l0)+228)
o=0
aK=base.B2i32(n==o)
v= *_i32(a,uint32(l1)+228)
W=base.B2i32(aK^base.B2i32(v==o)==o)
if n==o{d=W
goto a
}
if v==0{d=W
goto a
}
aL= *_i32(a,uint32(n))
aM= *_i32(a,uint32(aL)+12)
aN=m.T0[aM].(func(*base.Module,int32,int32)int32)(m,n,v)
a=m.M
aO=m.ExcPending
if aO!=0{goto g
}
d=aN
goto a
e:al=Fn37990(m,p,q)
a=m.M
goto m
E:q=l0+95
goto e
d:aj=int32(*_u8(a,uint32(y)+4))
switch aj{case 0:q=A
goto e
case 1:goto E
case 2:goto F
default:goto l
}
j:p=l1+95
goto d
k:ai= *_i32(a,uint32(z)+28)
B= *_i32(a,uint32(ai)+4)
if B!=0{goto G
}
C=9844351
H:p=C
goto d
G:C=B
goto H
F:ak= *_i32(a,uint32(y)+28)
D= *_i32(a,uint32(ak)+4)
if D!=0{goto I
}
E=9844351
J:q=E
goto e
I:E=D
goto J
n:e=1
goto c
o:ao=int32(*_u16(a,uint32(c)+12))
if ao&1!=0{goto v
}
b=g
goto b
p:r=ap
goto q
r:J=aq
goto s
t:K=l1+126
goto u
x:e=0
goto c
y:e=0
goto c
z:e=0
goto c
A:e=0
goto c
B:e=0
goto c
C:aG= *_i32(a,uint32(l))
aH= *_i32(a,uint32(aG)+12)
aI=m.T0[aH].(func(*base.Module,int32,int32)int32)(m,l,V)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto g
}
if aI==0{d=h
goto a
}
goto D
g:return 0
}
func Fn33156(m*base.Module,l0 int32)int32{a:=m.M
var f,g,h,c,i,d,j,b,k,l,n,o,p,q,r,s int32
var t,e,u,v,w,x,y,z,A,B,C,D int32
_,_=z,B
f=m.G0
g=m.G4
if f-g<65536{goto c
}
h=m.G0
m.G0=h-32
*_i32(a,uint32(l0))=25875180
c= *_i32(a,uint32(l0)+20)
if c!=0{goto d
}
e:d= *_i32(a,uint32(l0)+128)
if d!=0{goto f
}
g:b= *_i32(a,uint32(l0)+132)
if b!=0{goto h
}
i:o= *_i32(a,uint32(l0)+136)
Fn35230(m,o)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l0)+140)
Fn35641(m,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(l0)+144)
Fn35846(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
e= *_i32(a,uint32(l0)+148)
if e!=0{goto j
}
b:x= *_i32(a,uint32(l0)+152)
Fn35245(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(l0)+156)=0
z=Fn34397(m,l0+88)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B=Fn35521(m,l0+24)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D=m.G0
m.G0=D+32
return l0
c:base.Wasm_trap_unreachable()
for{}
d:Fn34825(m,c)
a=m.M
i=m.ExcPending
if i==0{*_i32(a,uint32(l0)+20)=0
goto e
}
a:return 0
f:Fn33742(m,d)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto g
h:k= *_i32(a,uint32(b))
l= *_i32(a,uint32(k)+4)
m.T0[l].(func(*base.Module,int32))(m,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto i
j:u=Fn35414(m,e)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn33742(m,u)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
goto b
}
func Fn33364(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,b,o,g,h,i,e,d,c,p,f,q,j,r,s,t int32
var k,l int32
n= *_i32(a,uint32(l0)+4)
if n==0{goto c
}
b= *_i32(a,uint32(l0)+20)
o= *_i32(a,uint32(l0)+8)
g=1
h=o<<(uint(g)%32)
i=l2+l1<<(uint(g)%32)
if i<h{goto d
}
e=i
e:if e<=200{goto f
}
d=e
g:c=Fn34278(m,d)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if c!=0{goto h
}
i: *_i32(a,uint32(l0)+4)=c
if c!=0{goto j
}
l=0
k: *_i32(a,uint32(l0)+8)=l
return base.B2i32(c!=0)
c:return 0
d:e=h
goto e
f:d=200
goto g
a:return 0
h:f= *_i32(a,uint32(b)+4)
if l2<=0{goto b
}
if l2==0{goto b
}
q= *_i32(a,uint32(b)+12)
if f<0{goto l
}
j=b+12
m:base.MemoryCopy(m,c,j,l2)
b:if f<0{goto n
}
k=f
o: *_i32(a,uint32(b)+16)=d
*_i32(a,uint32(b)+12)=c
*_i32(a,uint32(b)+4)=k| -2147483648
goto i
l:j=q
goto m
n:r= *_i32(a,uint32(b)+12)
Fn34280(m,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(b)+4)
k=t
goto o
j:l=d
goto k
}
func Fn33445(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,c,b,i,j,k,g,l,n,o,p,q,r,f,s,h int32
var t,u,v,w,d int32
_=p
e=0
c=m.G0
b=c+ -64
m.G0=b
*_i32(a,uint32(b)+12)=e
i=Fn35390(m,l1)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l1))
if 0<k{d=e
goto b
}
g=0
*_u8(a,uint32(b)+24)=uint8(g)
*_i32(a,uint32(b)+20)=g
*_i32(a,uint32(b)+16)=25883376
l=Fn34402(m,c+-36,l0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn31671(m,i,c+-48,0,c+-52,l1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(b)+16)=25883376
p=Fn34397(m,l)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(l1))
if 0<r{d=e
goto b
}
f=Fn34278(m,564)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
h= *_i32(a,uint32(b)+12)
if f!=0{goto c
}
Fn34825(m,h)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l1))=7
d=0
b:m.G0=b- -64
return d
a:return 0
c:Fn33453(m,f,h+16)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(b)+12)
Fn34825(m,u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
d=f
goto b
}
func Fn33511(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var t,b,H,i,u,j,ac,c,n,ad,v,ae,I,J,w,af int32
var x,o,ag,K,L,ah,N,ai,y,p,O,aj,P,ak,al,f int32
var am,z,A,Q,B,d,R,k,l,an,e,q,ao,C,ap,S int32
var T,D,aq,E,r,ar,U,V,as,W,at,F,s,X,au,Y int32
var av,aw,g,ax,G,h,Z,aa,ay,az,aA,aB,ab,aC int32
_,_,_,_=ah,am,as,ax
t=0
if l4<=t{goto c
}
b=l2
H= -1
i=t
u=t
h:j=0
ac=m.G0
c=ac-16
m.G0=c
*_i32(a,uint32(c)+12)=j
*_i32(a,uint32(c)+8)=j
*_i32(a,uint32(c)+4)=j
n=int32(*_i16(a,uint32(l0)+4))
if n&17!=0{v=j
goto d
}
if n&2!=0{v=l0+6
goto d
}
ad= *_i32(a,uint32(l0)+16)
v=ad
d:ae= *_i32(a,uint32(l0)+8)
if n<0{goto i
}
I=n>>5
j:J=int32(*_u16(a,uint32(b)+4))
w=base.I32_extend16_s(J)
if J&17!=0{x=j
goto e
}
if w&2!=0{goto k
}
af= *_i32(a,uint32(b)+16)
x=af
e:o=0
ag= *_i32(a,uint32(b)+8)
if w<o{goto l
}
K=w>>5
m:L=0
ah=Fn35747(m,v+l1<<1,I-l1,x,K,L,c+8,c+4,c+12)
a=m.M
N= *_i32(a,uint32(c)+4)
ai= *_i32(a,uint32(b)+8)
y=int32(*_i16(a,uint32(b)+4))
if y<L{goto n
}
p=y>>5
o:if N!=p{goto p
}
q:al= *_i32(a,uint32(c)+8)
f=al
a:m.G0=c+16
am=base.B2i32(i<f)
if i<f{goto r
}
z=i
s:if i<f{goto t
}
A=H
u:Q=u+1
if l4!=Q{b=b- -64
H=A
i=z
u=Q
goto h
}
B=0
d=l3
R=A
k=z
v:l=0
an=m.G0
e=an-16
m.G0=e
*_i32(a,uint32(e)+12)=l
*_i32(a,uint32(e)+8)=l
*_i32(a,uint32(e)+4)=l
q=int32(*_i16(a,uint32(l0)+4))
if q&17!=0{C=l
goto f
}
if q&2!=0{C=l0+6
goto f
}
ao= *_i32(a,uint32(l0)+16)
C=ao
f:ap= *_i32(a,uint32(l0)+8)
if q<0{goto w
}
S=q>>5
x:T=int32(*_u16(a,uint32(d)+4))
D=base.I32_extend16_s(T)
if T&17!=0{E=l
goto g
}
if D&2!=0{goto y
}
aq= *_i32(a,uint32(d)+16)
E=aq
g:r=0
ar= *_i32(a,uint32(d)+8)
if D<r{goto z
}
U=D>>5
A:V=0
as=Fn35747(m,C+l1<<1,S-l1,E,U,V,e+8,e+4,e+12)
a=m.M
W= *_i32(a,uint32(e)+4)
at= *_i32(a,uint32(d)+8)
F=int32(*_i16(a,uint32(d)+4))
if F<V{goto B
}
s=F>>5
C:if W!=s{goto D
}
E:aw= *_i32(a,uint32(e)+8)
g=aw
b:m.G0=e+16
ax=base.B2i32(k<g)
if k<g{goto F
}
G=k
G:if k<g{goto H
}
h=R
I:Z=B+1
if l4!=Z{B=Z
d=d- -64
R=h
k=G
goto v
}
if h<0{goto c
}
if h==13{goto J
}
aa=h
K:ay= *_i32(a,uint32(l5))
az= *_i32(a,uint32(ay-4))
aA= *_i32(a,uint32(az)+4)
aB= *(*int32)(unsafe.Add(a,_consts[219]))
if aA==aB{goto L
}
ab=h
M:Fn31688(m,l5,2,ab)
a=m.M
aC=m.ExcPending
if aC!=0{goto N
}
return l1+G
c:return 0-l1
i:I=ae
goto j
k:x=b+6
goto e
l:K=ag
goto m
n:p=ai
goto o
p:if p==0{f=o
goto a
}
O=p-1
if N!=O{f=o
goto a
}
aj= *_i32(a,uint32(b)+16)
if y&2!=0{goto O
}
P=aj
P:ak=int32(*_u16(a,uint32(O<<1+P)))
if ak!=46{f=o
goto a
}
goto q
O:P=b+6
goto P
r:z=f
goto s
t:A=u
goto u
w:S=ap
goto x
y:E=d+6
goto g
z:U=ar
goto A
B:s=at
goto C
D:if s==0{g=r
goto b
}
X=s-1
if W!=X{g=r
goto b
}
au= *_i32(a,uint32(d)+16)
if F&2!=0{goto Q
}
Y=au
R:av=int32(*_u16(a,uint32(X<<1+Y)))
if av!=46{g=r
goto b
}
goto E
Q:Y=d+6
goto R
F:G=g
goto G
H:h=B
goto I
J:aa=6
goto K
L:ab=aa
goto M
N:return 0
}
func Fn33771(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,c,i,h,d,j,e,f,k,l,g,n int32
b=l0+88
c= *_i32(a,uint32(l0)+84)
if c==0{goto b
}
if c==b{goto b
}
Fn34280(m,c)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
b:if 33<=l2{goto d
}
*_i32(a,uint32(l0)+84)=b
e=b
f=l2<<3
e:if f!=0{goto f
}
g: *_i32(a,uint32(l0)+80)=l2
Fn34868(m,e,l2,8,21870,0,1,l3)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(l3))
if 0<l{goto h
}
i:return
a:return
d:h=l2<<3
d=Fn34278(m,h)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(l0)+84)=d
if d!=0{e=d
f=h
goto e
}
*_i32(a,uint32(l0)+80)=0
*_i32(a,uint32(l3))=7
return
f:base.MemoryCopy(m,e,l1,f)
goto g
h:g= *_i32(a,uint32(l0)+84)
if g==0{goto c
}
if g==b{goto c
}
Fn34280(m,g)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
c: *_i32(a,uint32(l0)+80)=0
goto i
}
func Fn34068(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,d,k,b,e,l,n,o,f,i,p,q,r,s,t,u int32
var v,w,g,x,y,z,j,A,B,C,c int32
h=0
d=l0+140
k= *_i32(a,uint32(l0)+144)
if h<k{goto d
}
e:q=int32(*_u16(a,uint32(l0)+308))
r=int32(*_u16(a,uint32(l0)+310))
if uint32(r)<=uint32(q){goto f
}
Fn35878(m,d,l1,l2)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
w= *_i32(a,uint32(l2))
if 0<w{goto g
}
j=int32(*_u16(a,uint32(l0)+308))
A=j+1
*_u16(a,uint32(l0)+308)=uint16(A)
c=j
a:return c&65535
h:B= *_i32(a,uint32(l0)+56)
C=int32(*_u16(a,uint32(B)+1110))
c=C+b
goto a
d:b=h
i:e=0
if b<e{f=e
goto c
}
l= *_i32(a,uint32(d)+4)
if l<=b{f=e
goto c
}
n= *_i32(a,uint32(d)+12)
o= *_i32(a,uint32(n+b<<2))
f=o
c:if f==l1{goto h
}
i=b+1
p= *_i32(a,uint32(l0)+144)
if i<p{b=i
goto i
}
goto e
f:if l1!=0{goto j
}
k: *_i32(a,uint32(l2))=65565
c=0
goto a
j:s= *_i32(a,uint32(l1))
t= *_i32(a,uint32(s)+4)
m.T0[t].(func(*base.Module,int32))(m,l1)
a=m.M
u=m.ExcPending
if u==0{goto k
}
b:return 0
g:g=0
if l1==g{c=g
goto a
}
x= *_i32(a,uint32(l1))
y= *_i32(a,uint32(x)+4)
m.T0[y].(func(*base.Module,int32))(m,l1)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
c=g
goto a
}
func Fn34205(m*base.Module,l0 int32)int32{a:=m.M
var B,b,n,k,o,C,c,e,D,p,q,r,s,f,g,t int32
var h,E,u,i,F,v,l,w,G,H,j,x,y,z,A,d int32
var I,J,K,L,N,O,P,Q int32
_,_=J,L
B=m.G0
b=B-160
m.G0=b
n=b+16
k=0
c:o=k+2
C=int32(*_u16(a,uint32(l0+k)))
if C!=0{k=o
goto c
}
c=(o-2)>>1
if c<=0{goto b
}
if c&1!=0{goto d
}
q=l0
r=n
s=c
e:if c==1{goto b
}
f=q
g=r
t=s+2
f:h=int32(*_u16(a,uint32(f)))
if uint32(h)<=127{goto g
}
h:u=0
i: *_u8(a,uint32(g))=uint8(u)
i=int32(*_u16(a,uint32(f+2)))
if uint32(i)<=127{goto j
}
k:v=0
l: *_u8(a,uint32(g+1))=uint8(v)
l=2
w=t-l
if l<w{f=f+4
g=g+l
t=w
goto f
}
b:G=0
*_u8(a,uint32(c+(b+16)))=uint8(G)
H=int32(*_u8(a,uint32(b)+16))
if H!=0{goto m
}
n:A=0
*_i32(a,uint32(b)+12)=A
d=Fn35679(m,A,25894656,b+12)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J=Fn35666(m,d,25894668,d,b+12)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L=Fn35666(m,d,25894676,d,b+12)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O=Fn35668(m,d,b+16,0,b+12)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Fn35641(m,d)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
m.G0=b+160
return O
d:e=int32(*_u16(a,uint32(l0)))
if uint32(e)<=127{goto o
}
p:p=0
q: *_u8(a,uint32(n))=uint8(p)
q=l0+2
r=b+17
s=c-1
goto e
o:D= *_i32(a,uint32(int32(uint32(e)>>3)&8188)+uint32(_consts[220]))
if int32(uint32(D)>>(uint(e)%32))&1!=0{p=e
goto q
}
goto p
g:E= *_i32(a,uint32(int32(uint32(h)>>3)&8188)+uint32(_consts[220]))
if int32(uint32(E)>>(uint(h)%32))&1!=0{u=h
goto i
}
goto h
j:F= *_i32(a,uint32(int32(uint32(i)>>3)&8188)+uint32(_consts[220]))
if int32(uint32(F)>>(uint(i)%32))&1!=0{v=i
goto l
}
goto k
m:j=b+16|1
r:x=int32(*_u8(a,uint32(j)))
if x==47{goto s
}
z=x
t:if z!=0{j=j+1
goto r
}
goto n
s:y=58
*_u8(a,uint32(j))=uint8(y)
z=y
goto t
a:return 0
}
func Fn34259(m*base.Module,l0 int32){a:=m.M
var f,g,h,c,p,b,i,j,d,q,r,s,t,e,k,u int32
var l,v,n,w,o,x int32
f= *_i32(a,uint32(l0)+72)
if f!=0{goto b
}
c:n= *_i32(a,uint32(l0)+80)
if n!=0{goto d
}
e:o= *_i32(a,uint32(l0)+84)
if o!=0{goto f
}
g:return
b:g= *_i32(a,uint32(l0)+76)
if 0<g{goto h
}
l=f
i:Fn34280(m,l)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i64(a,uint32(l0)+72)=0
goto c
h:h=g
c=0
j:p= *_i32(a,uint32(l0)+72)
b= *_i32(a,uint32(p+c<<2))
if b!=0{goto k
}
e=h
l:k=c+1
if k<e{h=e
c=k
goto j
}
u= *_i32(a,uint32(l0)+72)
l=u
goto i
k:i=b-4
j= *_i32(a,uint32(i))
if j!=0{goto m
}
n:Fn33742(m,i)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(l0)+76)
e=t
goto l
m:d=b+j<<6+ -64
o:q=Fn35521(m,d)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q!=b{d=d+ -64
goto o
}
goto n
a:return
d:Fn34280(m,n)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l0)+80)=0
goto e
f:Fn34280(m,o)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i64(a,uint32(l0)+84)=0
goto g
}
func Fn34526(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,c,v,b,w,x,y,z,A,d,B,k,C,l,n,f int32
var o,p,D,g,q,r,E,s,F,t,G,e,H,u,h,I int32
var J,K,i int32
j=1
c= *_i32(a,uint32(l0)+4)
v=int32(*_u16(a,uint32(c)+6))
if l1<v{i=j
}else{if l1&-1024!=55296{b= *_i32(a,uint32(c)+32)
w= *_i32(a,uint32(b)+4)
if uint32(l1)<=65535{x= *_i32(a,uint32(b))
y=int32(*_u16(a,uint32(x+int32(uint32(l1)>>5)&134217726)))
e=y+l1&63
}else{if uint32(l1)<=1114111{z= *_i32(a,uint32(b)+16)
if z<=l1{A= *_i32(a,uint32(b)+12)
e=A-2
}else{d= *_i32(a,uint32(b))
B=int32(*_u8(a,uint32(b)+22))
if B!=0{k=128
}else{k=2040
}
C=int32(*_u16(a,uint32(d+l1>>14<<1+k)))
l=int32(*_i16(a,uint32(d+int32(uint32(l1)>>8)&62+C<<1)))
n=l&65535
f=int32(uint32(l1)>>4)
o=f&31
if 0<=l{p=1
D=int32(*_u16(a,uint32(d+o<<(uint(p)%32)+n<<(uint(p)%32))))
t=D
}else{g=1
q=2
r=d+n&32767<<(uint(g)%32)+f&24<<(uint(g)%32)+int32(uint32(o)>>(uint(q)%32))&6
E=int32(*_u16(a,uint32(r)))
s=f&7<<(uint(g)%32)
F=int32(*_u16(a,uint32(r+s)+2))
t=E<<(uint(s+q)%32)&196608|F
}
e=t+l1&15
}
}else{G= *_i32(a,uint32(b)+12)
e=G-1
}
}
H=int32(*_u16(a,uint32(w+e<<1)))
u=H
}else{u=1
}
h=u&65535
I=int32(*_u16(a,uint32(c)+18))
if uint32(h)<uint32(I){i=j
}else{J=int32(*_u16(a,uint32(c)+26))
K=int32(*_u16(a,uint32(c)+22))
i=base.B2i32(uint32(h)<uint32(J))&base.B2i32(uint32(K)<=uint32(h))
}
}
return i
}
func Fn34544(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var q,L,v,i,N,j,d,w,O,P,x,Q,r,R,s,g int32
var S,y,z,b,A,T,e,U,V,W,X,Y,Z,aa,k,B int32
var C,D,l,E,t,n,ab,u,h,ac,F,G,c,H,ad,f int32
var ae,af,ag,ah,ai,aj,ak,o,I,J,K,p,al int32
q= *_i32(a,uint32(l0)+4)
L= *_i32(a,uint32(q)+8)
v=int32(*_i16(a,uint32(q)+4))
i=Fn35525(m,q,l1)
a=m.M
N=m.ExcPending
if N!=0{return 0
}
*_i32(a,uint32(l0)+8)=i
if i==0{*_i32(a,uint32(l2))=7
return 0
}
if v<0{j=L
}else{j=v>>5
}
d=i+j<<1
*_i32(a,uint32(l0)+16)=d
w= *_i32(a,uint32(l0)+4)
O= *_i32(a,uint32(w)+12)
P=int32(*_u16(a,uint32(w)+4))
*_i32(a,uint32(l0)+12)=i
if P&2!=0{x=29
}else{x=O
}
*_i32(a,uint32(l0)+20)=x-j
if j==0{Q=0
*_u8(a,uint32(l0)+24)=uint8(Q)
return 1
}
*_i32(a,uint32(l0)+28)=d
r=0
*_i32(a,uint32(l0)+32)=d
R= *_i32(a,uint32(l0)+12)
if uint32(d)<=uint32(R){l=r
}else{s=d-2
*_i32(a,uint32(l0)+28)=s
g=int32(*_u16(a,uint32(s)))
if g&64512!=56320{b=g
}else{S= *_i32(a,uint32(l0)+8)
if uint32(s)<=uint32(S){b=g
}else{y=d-4
z=int32(*_u16(a,uint32(y)))
if z&64512!=55296{b=g
}else{*_i32(a,uint32(l0)+28)=y
b=g+z<<10-56613888
}
}
}
if b&-1024==55296{l=r
}else{A= *_i32(a,uint32(l0))
T=int32(*_u16(a,uint32(A)+6))
if uint32(b)<uint32(T){l=r
}else{e= *_i32(a,uint32(A)+32)
U= *_i32(a,uint32(e)+4)
if uint32(b)<=65535{V= *_i32(a,uint32(e))
W=int32(*_u16(a,uint32(V+int32(uint32(b)>>5)&134217726)))
k=W+b&63
}else{if uint32(b)<=1114111{X= *_i32(a,uint32(e)+16)
if X<=b{Y= *_i32(a,uint32(e)+12)
k=Y-2
}else{Z=Fn35190(m,e,b)
a=m.M
k=Z
}
}else{aa= *_i32(a,uint32(e)+12)
k=aa-1
}
}
B=1
C=int32(*_u16(a,uint32(U+k<<(uint(B)%32))))
if 64511<uint32(C){D=int32(uint32(C)>>(uint(B)%32))
}else{D=0
}
l=D
}
}
}
E=l&255
*_u8(a,uint32(l0)+24)=uint8(E)
if 2<=uint32(E){for{t=0
n= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+32)=n
ab= *_i32(a,uint32(l0)+12)
if uint32(n)<=uint32(ab){p=t
}else{u=n-2
*_i32(a,uint32(l0)+28)=u
h=int32(*_u16(a,uint32(u)))
if h&64512!=56320{c=h
}else{ac= *_i32(a,uint32(l0)+8)
if uint32(u)<=uint32(ac){c=h
}else{F=n-4
G=int32(*_u16(a,uint32(F)))
if G&64512!=55296{c=h
}else{*_i32(a,uint32(l0)+28)=F
c=h+G<<10-56613888
}
}
}
if c&-1024==55296{p=t
}else{H= *_i32(a,uint32(l0))
ad=int32(*_u16(a,uint32(H)+6))
if uint32(c)<uint32(ad){p=t
}else{f= *_i32(a,uint32(H)+32)
ae= *_i32(a,uint32(f)+4)
if uint32(c)<=65535{af= *_i32(a,uint32(f))
ag=int32(*_u16(a,uint32(af+int32(uint32(c)>>5)&134217726)))
o=ag+c&63
}else{if uint32(c)<=1114111{ah= *_i32(a,uint32(f)+16)
if ah<=c{ai= *_i32(a,uint32(f)+12)
o=ai-2
}else{aj=Fn35190(m,f,c)
a=m.M
o=aj
}
}else{ak= *_i32(a,uint32(f)+12)
o=ak-1
}
}
I=1
J=int32(*_u16(a,uint32(ae+o<<(uint(I)%32))))
if 64511<uint32(J){K=int32(uint32(J)>>(uint(I)%32))
}else{K=0
}
p=K
}
}
}
if 1<uint32(p&255){continue
}
break
break
}
}else{}
al= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l0)+12)=al
return 1
}
func Fn34603(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var j,k,l,n,o,p,q,r,s,d,h,t,u,v,w,x int32
var y,z,e,A,B,b,C,D,E,F,G,i,H int32
var I,f,g,c int64
_=v
j=m.G0
k=m.G4
if j-k<65536{goto c
}
l=m.G0
m.G0=l-32
n= *_i32(a,uint32(l6))
if n<=0{goto d
}
i=0
e:H=m.G0
m.G0=H+32
return i
c:base.Wasm_trap_unreachable()
for{}
d:Fn35793(m,l1,base.I64_extend_i32_s(l2))
a=m.M
o=m.ExcPending
if o!=0{goto a
}
I=Fn35792(m,l1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q=Fn35795(m,l1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
f=Fn35792(m,l1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
d=base.I32_wrap_i64(f)
if l3<=d{b=d
c=f
goto b
}
h=l0+4
t=Fn35425(m,h,q)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t==0{b=d
c=f
goto b
}
f:v=Fn35789(m,l1)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x=Fn35795(m,l1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
g=Fn35792(m,l1)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
e=base.I32_wrap_i64(g)
if l3<=e{b=e
c=g
goto b
}
A=Fn35425(m,h,x)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A!=0{goto f
}
b=e
c=g
b:C= *_i32(a,uint32(l0))
D= *_i32(a,uint32(C)+24)
E=m.T0[D].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32)(m,l0,l1,base.I32_wrap_i64(I),b,l4,l5,l6)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn35793(m,l1,base.I64_extend32_s(c))
a=m.M
G=m.ExcPending
if G==0{i=E
goto e
}
a:return 0
}
func Fn34725(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,o,p,g,b,q,r,s,h,t,u,j,v,w,x,y int32
var z,A,B,C,D,d,E,F,c,G,H,I,i,J,K,k int32
var L,N,O,P,Q,R,S,T,U,e,V,W,l,X,Y,Z int32
var aa,ab,ac,ad,ae,af,f,ag,ah int32
n=m.G0
o=m.G4
if n-o<65536{goto d
}
p=m.G0
m.G0=p-32
if l1!=0{goto e
}
f:ah=m.G0
m.G0=ah+32
return
d:base.Wasm_trap_unreachable()
for{}
e:g= *_i32(a,uint32(l1))
if base.B2i32(uint32(g)<=6)&(int32(base.Ui32(int32(113))>>(uint(g)%32))&1)==0{goto g
}
f=int32(base.Ui32(int32(48))>>(uint(g)%32))
a:ag=f&1
*_u8(a,uint32(l1)+96)=uint8(ag)
goto f
g:b= *_i32(a,uint32(l1)+8)
q=m.G0
r=m.G4
if q-r<65536{goto h
}
s=m.G0
m.G0=s-32
if b!=0{goto i
}
j:F=m.G0
m.G0=F+32
c= *_i32(a,uint32(l1)+12)
G=m.G0
H=m.G4
if G-H<65536{goto k
}
I=m.G0
m.G0=I-32
if c!=0{goto l
}
m:W=m.G0
m.G0=W+32
l=1
X= *_i32(a,uint32(l1))
switch X-8{case 0:goto n
case 1:goto o
case 2,4:f=l
goto a
default:}
f=0
goto a
h:base.Wasm_trap_unreachable()
for{}
i:h= *_i32(a,uint32(b))
if base.B2i32(uint32(h)<=6)&(int32(base.Ui32(int32(113))>>(uint(h)%32))&1)==0{goto p
}
d=int32(base.Ui32(int32(48))>>(uint(h)%32))
b:E=d&1
*_u8(a,uint32(b)+96)=uint8(E)
goto j
p:t= *_i32(a,uint32(b)+8)
Fn34725(m,l0,t)
a=m.M
u= *_i32(a,uint32(b)+12)
Fn34725(m,l0,u)
a=m.M
j=1
v= *_i32(a,uint32(b))
switch v-8{case 0:goto q
case 1:goto r
case 2,4:d=j
goto b
default:}
d=0
goto b
q:A= *_i32(a,uint32(b)+8)
B=int32(*_u8(a,uint32(A)+96))
if B==0{goto s
}
C= *_i32(a,uint32(b)+12)
D=int32(*_u8(a,uint32(C)+96))
d=base.B2i32(D!=0)
goto b
r:w= *_i32(a,uint32(b)+8)
x=int32(*_u8(a,uint32(w)+96))
if x!=0{d=j
goto b
}
y= *_i32(a,uint32(b)+12)
z=int32(*_u8(a,uint32(y)+96))
d=base.B2i32(z!=0)
goto b
s:d=0
goto b
k:base.Wasm_trap_unreachable()
for{}
l:i= *_i32(a,uint32(c))
if base.B2i32(uint32(i)<=6)&(int32(base.Ui32(int32(113))>>(uint(i)%32))&1)==0{goto t
}
e=int32(base.Ui32(int32(48))>>(uint(i)%32))
c:V=e&1
*_u8(a,uint32(c)+96)=uint8(V)
goto m
t:J= *_i32(a,uint32(c)+8)
Fn34725(m,l0,J)
a=m.M
K= *_i32(a,uint32(c)+12)
Fn34725(m,l0,K)
a=m.M
k=1
L= *_i32(a,uint32(c))
switch L-8{case 0:goto u
case 1:goto v
case 2,4:e=k
goto c
default:}
e=0
goto c
u:R= *_i32(a,uint32(c)+8)
S=int32(*_u8(a,uint32(R)+96))
if S==0{goto w
}
T= *_i32(a,uint32(c)+12)
U=int32(*_u8(a,uint32(T)+96))
e=base.B2i32(U!=0)
goto c
v:N= *_i32(a,uint32(c)+8)
O=int32(*_u8(a,uint32(N)+96))
if O!=0{e=k
goto c
}
P= *_i32(a,uint32(c)+12)
Q=int32(*_u8(a,uint32(P)+96))
e=base.B2i32(Q!=0)
goto c
w:e=0
goto c
n:ac= *_i32(a,uint32(l1)+8)
ad=int32(*_u8(a,uint32(ac)+96))
if ad==0{goto x
}
ae= *_i32(a,uint32(l1)+12)
af=int32(*_u8(a,uint32(ae)+96))
f=base.B2i32(af!=0)
goto a
o:Y= *_i32(a,uint32(l1)+8)
Z=int32(*_u8(a,uint32(Y)+96))
if Z!=0{f=l
goto a
}
aa= *_i32(a,uint32(l1)+12)
ab=int32(*_u8(a,uint32(aa)+96))
f=base.B2i32(ab!=0)
goto a
x:f=0
goto a
}
func Fn34788(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var C,D,E,b,F,G,g,H,I,k,l,n,o,p,J,q int32
var c,h,K,r,d,s,t,u,L,i,N,O,P,Q,R,v int32
var w,x,y,z,S,A,e,j,T,B,f int32
_=O
C=m.G0
D=m.G4
if C-D<65536{goto e
}
E=m.G0
b=E-16
m.G0=b
F= *_i32(a,uint32(l0))
G= *_i32(a,uint32(F)+32)
g=m.T0[G].(func(*base.Module,int32,int32)int32)(m,l0,l2)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if g==0{goto b
}
I= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(b)+12)= -1
k= *_i32(a,uint32(g))
l=b+12
n= *_i32(a,uint32(l))
o=n+1
p= *_i32(a,uint32(k)+28)
if p<=o{goto f
}
J= *_i32(a,uint32(k))
q=12
c=J+n*q+q
h=o
g:K= *_i32(a,uint32(c))
if 0<=K{goto h
}
r=h+1
if r<p{c=c+12
h=r
goto g
}
d=0
c:if d==0{goto b
}
s=d
i:t= *_i32(a,uint32(l1))
u= *_i32(a,uint32(s)+8)
if I&1!=0{goto j
}
i=Fn34278(m,64)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if i!=0{goto k
}
l:Fn35252(m,t,i,l0,l2)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *_i32(a,uint32(l2))
if 0<R{goto b
}
m:v= *_i32(a,uint32(g))
w=b+12
x= *_i32(a,uint32(w))
y=x+1
z= *_i32(a,uint32(v)+28)
if z<=y{goto n
}
S= *_i32(a,uint32(v))
A=12
e=S+x*A+A
j=y
o:T= *_i32(a,uint32(e))
if 0<=T{goto p
}
B=j+1
if B<z{e=e+12
j=B
goto o
}
f=0
d:if f!=0{s=f
goto i
}
b:m.G0=b+16
return
e:base.Wasm_trap_unreachable()
for{}
a:return
f:d=0
goto c
h: *_i32(a,uint32(l))=h
d=c
goto c
j:Fn35259(m,t,u)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto m
k:O=Fn35514(m,i,u)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto l
n:f=0
goto d
p: *_i32(a,uint32(w))=j
f=e
goto d
}
func Fn34831(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var g,k,b,l,h,c,i,n,d,j,o,e,p,q,f,r int32
g=0
k=m.G0
b=k-16
m.G0=b
*_i32(a,uint32(b)+12)=l2
*_i32(a,uint32(b)+8)=l1
l= *_i32(a,uint32(l4))
if g<l{goto a
}
h=int32(*_u16(a,uint32(l0)+8))
c=base.I32_extend16_s(h)
i=h&17
if i!=0{d=g
goto b
}
if c&2!=0{goto e
}
n= *_i32(a,uint32(l0)+20)
d=n
b:j=0
o= *_i32(a,uint32(l0)+12)
if c<j{goto f
}
e=c>>5
g:if e==0{goto c
}
p=int32(*_u16(a,uint32(d)))
if uint32(p)<3{goto c
}
*_i32(a,uint32(l4))=1
a:m.G0=b+16
return
e:d=l0+10
goto b
c:if i!=0{f=j
goto d
}
if c&2!=0{goto h
}
q= *_i32(a,uint32(l0)+20)
f=q
d:Fn34830(m,f,e,b+8,l3,0,1,l4)
a=m.M
r=m.ExcPending
if r!=0{goto i
}
goto a
f:e=o
goto g
h:f=l0+10
goto d
i:return
}
func Fn35111(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,e,c,i,j,k,l,n,f,g,o,p,q,r,d,h int32
b= *_i32(a,uint32(l0)+8)
e= *_i32(a,uint32(l0)+12)
if uint32(e)<=uint32(b){d=8
goto a
}
c=e-b
if c<=3{goto c
}
k=int32(*_u16(a,uint32(b)))
l=int32(*_u8(a,uint32(b)+2))
n=int32(*_u8(a,uint32(b)+3))
*_i32(a,uint32(l0)+8)=b+4
f=l<<16|n<<24
if uint32(f)<=1114111{goto d
}
b:o= *_i32(a,uint32(l0)+4)
p= *_i32(a,uint32(b))
*_i32(a,uint32(o)+37)=p
q= *_i32(a,uint32(l0)+4)
r=4
*_u8(a,uint32(q)+36)=uint8(r)
d=12
a: *_i32(a,uint32(l1))=d
h=65535
e:return h
c:if c!=0{goto f
}
g: *_i32(a,uint32(l0)+8)=c+b
j= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(j)+36)=uint8(c)
d=11
goto a
f:i= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,i+37,b,c)
goto g
d:g=f|k
if g&2095104!=55296{h=g
goto e
}
goto b
goto b
}
func Fn35475(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var e,b,f,g,h,i,c,d,j,k,l,n,o,p int32
var q int64
_=o
e=m.G0
b=e-112
m.G0=b
f= *_i32(a,uint32(l5))
if 0<f{goto b
}
g= *_i32(a,uint32(l0)+24)
h= *_i32(a,uint32(l0)+48)
if g|h!=0{goto d
}
i=2
*_u16(a,uint32(b)+52)=uint16(i)
*_i32(a,uint32(b)+48)=26254004
c=b+28
*_i64(a,uint32(c)+12)=0
*_i32(a,uint32(c)+8)=l4
*_i32(a,uint32(c)+4)=l2
*_i32(a,uint32(c))=l1
d=0
*_i32(a,uint32(b)+24)=d
*_i32(a,uint32(b)+20)=22906
q= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+8)=q
Fn35484(m,l0,c,l4,b+48,l3,b+8,d,l5)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l5))
if 0<k{goto c
}
l= *_i32(a,uint32(c)+12)
if l!=0{goto e
}
Fn35478(m,l0,b+48)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
c:o=Fn35521(m,b+48)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b:m.G0=b+112
return l0
d: *_i32(a,uint32(l5))=30
goto b
a:return 0
e: *_i32(a,uint32(l5))=65538
goto c
}
func Fn35534(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{b:=m.M
var l,B,d,c,n,o,e,p,q,r,a,C,s,f,g,t int32
var D,u,v,w,h,i,j,E,F,x,y,z,A,k int32
l=int32(*(*uint16)(unsafe.Add(b,uint32(l0)+4)))
if l&1!=0{goto c
}
B= *(*int32)(unsafe.Add(b,uint32(l0)+8))
d=base.I32_extend16_s(l)
if d<0{goto d
}
c=d>>5
e:if l1<c{goto f
}
n=c
g:o=0
if o<=l1{goto h
}
e=o
i:p=c-e
if l2<p{goto j
}
q=p
k:r=0
if r<=l2{goto l
}
a=r
m:if l3==0{goto n
}
C= *(*int32)(unsafe.Add(b,uint32(l0)+16))
s=l4<<1
f=l3+s
if l5<0{goto o
}
u=l5
p:if u!=a{goto q
}
v=1
if a==0{k=v
goto a
}
if d&2!=0{goto r
}
w=C
s:h=e<<1+w
if h==f{k=v
goto a
}
if 0<a{goto t
}
b:A=0
u:k=base.B2i32(A==0)
a:return k
c:return 0
d:c=B
goto e
f:n=l1
goto g
h:e=n
goto i
j:q=l2
goto k
l:a=q
goto m
n:return base.B2i32(a==0)
o:g=0
v:t=g+2
D=int32(*(*uint16)(unsafe.Add(b,uint32(f+s+g))))
if D!=0{g=t
goto v
}
u=(t-2)>>1
goto p
q:return 0
r:w=l0+6
goto s
t:i=h
j=f
w:E=int32(*(*uint16)(unsafe.Add(b,uint32(i))))
F=int32(*(*uint16)(unsafe.Add(b,uint32(j))))
x=E-F
if x!=0{A=x
goto u
}
y=2
z=i+y
if uint32(z)<uint32(h+a<<1){i=z
j=j+y
goto w
}
goto b
goto b
}
func Fn35538(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var k,d,e,l,f,g,a,h,i,j,b int32
k= *(*int32)(unsafe.Add(c,uint32(l0)+8))
d=int32(*(*int16)(unsafe.Add(c,uint32(l0)+4)))
if d<0{goto b
}
e=d>>5
c:if uint32(e)<=uint32(l1){b=65535
goto a
}
l= *(*int32)(unsafe.Add(c,uint32(l0)+16))
if d&2!=0{goto d
}
f=l
e:g=f+l1<<1
a=int32(*(*uint16)(unsafe.Add(c,uint32(g))))
if a&63488!=55296{b=a
goto a
}
if a&1024==0{goto f
}
if l1<=0{b=a
goto a
}
j=int32(*(*uint16)(unsafe.Add(c,uint32(g-2))))
if j&64512!=55296{b=a
goto a
}
b=a+j<<10-56613888
a:return b
b:e=k
goto c
d:f=l0+6
goto e
f:h=l1+1
if h==e{b=a
goto a
}
i=int32(*(*uint16)(unsafe.Add(c,uint32(f+h<<1))))
if i&64512!=56320{b=a
goto a
}
return a<<10+i-56613888
}
func Fn35612(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var b,c,a int32
if l1<8706{a=0
goto a
}
b=1
if l1<=120596{goto c
}
if l1<=120686{goto d
}
if l1<=120744{goto e
}
if l1==120745{a=b
goto a
}
if l1==120771{a=b
goto a
}
b:a=0
a:return a
c:if l1<=120512{goto f
}
if l1==120513{a=b
goto a
}
if l1==120539{a=b
goto a
}
if l1!=120571{goto b
}
a=b
goto a
f:c=l1-8706
if 28<uint32(c){goto b
}
if int32(1)<<(uint(c)%32)&268435489==0{goto b
}
a=b
goto a
d:if l1==120597{a=b
goto a
}
if l1==120629{a=b
goto a
}
if l1!=120655{goto b
}
a=b
goto a
e:if l1==120687{a=b
goto a
}
if l1!=120713{goto b
}
a=b
goto a
}
func Fn35626(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,d,g,h,i,b,c,e int32
if uint32(l1)<=55295{f=int32(*_u16(a,uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[221])))
b=l1&31+f<<2
}else{if uint32(l1)<=65535{if uint32(l1)<56320{d=640
}else{d=0
}
g=int32(*_u16(a,uint32(int32(uint32(l1)>>4)&268435454+d)+uint32(_consts[221])))
b=l1&31+g<<2
}else{if 1114111<uint32(l1){b=4756
}else{h=int32(*_u16(a,uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[222])))
i=int32(*_u16(a,uint32(int32(uint32(l1)>>4)&126+h<<1)+uint32(_consts[221])))
b=l1&31+i<<2
}
}
}
c=int32(*_u16(a,uint32(b<<1)+uint32(_consts[221])))
if uint32(c)<64{return 0
}
if uint32(c)<704{return 1
}
if uint32(c)<1344{e=2
}else{e=3
}
return e
}
func Fn35726(m*base.Module,l0 int32)int32{a:=m.M
var c,l,i,n,d,o,p,q,r,s,t,e,b,u,v,j int32
var f,w,x,y,g,h,k int32
c= *_i32(a,uint32(l0)+32)
l= *_i32(a,uint32(l0)+28)
if c<=l{goto c
}
i= *_i32(a,uint32(l0)+24)
n= *_i32(a,uint32(l0)+20)
if i<n{goto d
}
b= *_i32(a,uint32(l0)+36)
u= *_i32(a,uint32(l0)+40)
if u<=b{k=0
goto e
}
*_i32(a,uint32(l0)+4)= -1
*_i32(a,uint32(l0)+36)=b+1
v= *_i32(a,uint32(l0)+16)
j= *_i32(a,uint32(v)+44)
f=0
if b<f{g=f
goto a
}
w= *_i32(a,uint32(j)+4)
if w<=b{g=f
goto a
}
x= *_i32(a,uint32(j)+12)
y= *_i32(a,uint32(x+b<<2))
g=y
a:h=g
b: *_i32(a,uint32(l0)+12)=h
k=1
e:return k
c: *_i32(a,uint32(l0)+8)=c
*_i32(a,uint32(l0)+4)=c
*_i32(a,uint32(l0)+32)=c+1
h=0
goto b
d:d=i+1
*_i32(a,uint32(l0)+24)=d
o= *_i32(a,uint32(l0)+16)
p= *_i32(a,uint32(o)+8)
q= *_i32(a,uint32(p+d<<3))
*_i32(a,uint32(l0)+32)=q
r= *_i32(a,uint32(l0)+16)
s= *_i32(a,uint32(r)+8)
t= *_i32(a,uint32(s+d<<3+4))
*_i32(a,uint32(l0)+28)=t-1
e= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l0)+8)=e
*_i32(a,uint32(l0)+4)=e
*_i32(a,uint32(l0)+32)=e+1
h=0
goto b
}
func Fn35790(m*base.Module,l0 int32)int32{a:=m.M
var g,l,n,o,p,q,d,h,e,i,b,r,s,t,u,v int32
var w,f,j,k,c int32
var x,y int64
g= *_i32(a,uint32(l0)+40)
if g<=0{goto c
}
d=g
d:h=1
e=d-h
*_i32(a,uint32(l0)+40)=e
i= *_i32(a,uint32(l0)+48)
b=int32(*_u16(a,uint32(i+e<<(uint(h)%32))))
if b&64512!=56320{c=b
goto a
}
if d<=1{goto e
}
f=e
j=i
f:k=int32(*_u16(a,uint32(j+f<<1-2)))
if k&64512!=55296{c=b
goto a
}
*_i32(a,uint32(l0)+40)=f-1
c=b+k<<10-56613888
a:return c
c:x= *_i64(a,uint32(l0)+32)
l= *_i32(a,uint32(l0)+52)
n= *_i32(a,uint32(l)+24)
o=m.T0[n].(func(*base.Module,int32,int64,int32)int32)(m,l0,x,0)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
if o==0{goto g
}
q= *_i32(a,uint32(l0)+40)
d=q
goto d
b:return 0
g:return-1
e:y= *_i64(a,uint32(l0)+32)
r= *_i32(a,uint32(l0)+52)
s= *_i32(a,uint32(r)+24)
t=m.T0[s].(func(*base.Module,int32,int64,int32)int32)(m,l0,y,0)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
if t==0{c=b
goto a
}
v= *_i32(a,uint32(l0)+48)
w= *_i32(a,uint32(l0)+40)
f=w
j=v
goto f
}
func Fn35878(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var l,b,d,e,n,g,c,o,f,p,h,i,j,k int32
l= *_i32(a,uint32(l2))
if l<=0{goto a
}
b:return
a:b= *_i32(a,uint32(l0)+4)
if b<= -2{goto c
}
d=b+1
e= *_i32(a,uint32(l0)+8)
if b<e{goto d
}
if 1073741824<=e{goto e
}
g=e<<1
if d<g{goto f
}
c=d
g:if 536870912<=uint32(c){goto h
}
o= *_i32(a,uint32(l0)+12)
f=Fn34279(m,o,c<<2)
a=m.M
p=m.ExcPending
if p!=0{goto i
}
if f==0{goto j
}
*_i32(a,uint32(l0)+8)=c
*_i32(a,uint32(l0)+12)=f
h= *_i32(a,uint32(l0)+4)
i=h
j=f
k=h+1
k: *_i32(a,uint32(l0)+4)=k
*_i32(a,uint32(j+i<<2))=l1
goto b
c: *_i32(a,uint32(l2))=1
return
d:n= *_i32(a,uint32(l0)+12)
i=b
j=n
k=d
goto k
e: *_i32(a,uint32(l2))=1
return
f:c=g
goto g
h: *_i32(a,uint32(l2))=1
return
i:return
j: *_i32(a,uint32(l2))=7
return
}
func Fn35883(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var a,d,e,f,b int32
a=0
if l1<a{b=a
}else{d= *(*int32)(unsafe.Add(c,uint32(l0)+4))
if d<=l1{b=a
}else{e= *(*int32)(unsafe.Add(c,uint32(l0)+12))
f= *(*int32)(unsafe.Add(c,uint32(e+l1<<2)))
b=f
}
}
return b
}
func Fn35898(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,f,b,h,c,i,d,l,j,n,o,e,k,p int32
if l1<0{goto a
}
g= *_i32(a,uint32(l0)+4)
if l1<=g{goto b
}
f= *_i32(a,uint32(l0)+8)
if f<l1{goto c
}
e=g
d:if l1<=e{goto b
}
k=(l1-e)<<2
if k==0{goto b
}
p= *_i32(a,uint32(l0)+16)
base.MemoryFill(m,p+e<<2,int32(0),k)
b: *_i32(a,uint32(l0)+4)=l1
a:return
c:if 1073741823<f{goto a
}
b= *_i32(a,uint32(l0)+12)
if base.B2i32(0<b)&base.B2i32(b<l1)!=0{goto a
}
h=f<<1
if l1<h{goto e
}
c=l1
f:if c<b{goto g
}
i=b
h:if 0<b{goto i
}
d=c
j:if 536870911<d{goto a
}
l= *_i32(a,uint32(l0)+16)
j=Fn34279(m,l,d<<2)
a=m.M
n=m.ExcPending
if n!=0{goto k
}
if j==0{goto a
}
*_i32(a,uint32(l0)+8)=d
*_i32(a,uint32(l0)+16)=j
o= *_i32(a,uint32(l0)+4)
e=o
goto d
e:c=h
goto f
g:i=c
goto h
i:d=i
goto j
k:return
}
func Fn36001(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var l,n,o,b,p,q,d,r,c,s,e,t,f,u,g,h int32
var v,w,x,y,z int32
var i,j,k,A,B int64
_=w
l=m.G0
n=m.G4
if l-n<65536{goto b
}
o=m.G0
b=o-1072
m.G0=b
p= *(*int32)(unsafe.Add(a,_consts[223]))
if p&l0!=0{goto c
}
d:m.G0=b+1072
return
b:base.Wasm_trap_unreachable()
for{}
c:q= *(*int32)(unsafe.Add(a,_consts[224]))
if q!=23099{goto e
}
d=b+24
r=m.G0
c=r-16
m.G0=c
s= *(*int32)(unsafe.Add(a,_consts[225]))
e=Fn37745(m,s,1,c+8)
a=m.M
if e!=0{goto f
}
*_i32(a,uint32(d)+12)=0
i= *_i64(a,uint32(c)+8)
j=1000000000
k=base.I64_div_u_s(i,j)
*_i64(a,uint32(d))=k
A=i-k*j
*_u32(a,uint32(d)+8)=uint32(A)
g:m.G0=c+16
B= *_i64(a,uint32(b)+24)
*_i64(a,uint32(b))=B
t= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+8)=t
f=Fn37959(m,b+48,9603795,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
g=1023-f
h=b+48+f
h: *_i32(a,uint32(b)+44)=l2
v=0
*_u8(a,uint32(b)+1071)=uint8(v)
w=Fn37964(m,h,g,l1,l2)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *(*int32)(unsafe.Add(a,_consts[224]))
m.T0[y].(func(*base.Module,int32))(m,b+48)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto d
e:g=1023
h=b+48
goto h
f: *(*int32)(unsafe.Add(a,_consts[38]))=e
goto g
a:return
}
func Fn36350(m*base.Module,l0 int32,l1 int32)int32{f:=m.M
var b,c,d,g,h,i,j,k,l,e,n,a int32
b=0
if uint32(l0)<uint32(l1){goto c
}
d:a=1
a:return a
c:c=l0
e:d=int32(*(*int8)(unsafe.Add(f,uint32(c))))
if 0<=d{e=1
goto b
}
if uint32(d)<=4294967200{goto f
}
if uint32(d)<4294967264{e=1
goto b
}
if 4294967292<uint32(d){a=b
goto a
}
j=c+1
if uint32(l1)<=uint32(j){a=b
goto a
}
k=int32(*(*uint8)(unsafe.Add(f,uint32(j))))
if uint32(k)<64{a=b
goto a
}
l=k&255
if uint32(l-253)<3{a=b
goto a
}
if l==127{a=b
goto a
}
g:e=2
b:n=e+c
if uint32(n)<uint32(l1){c=n
goto e
}
goto d
f:if d&255|32==160{a=b
goto a
}
g=c+1
if uint32(l1)<=uint32(g){a=b
goto a
}
h=int32(*(*uint8)(unsafe.Add(f,uint32(g))))
if uint32(h)<64{a=b
goto a
}
i=h&255
if uint32(i-253)<3{a=b
goto a
}
if i!=127{goto g
}
a=b
goto a
}
func Fn36536(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,i,j,k,l,n,o,p,q,c,r,b,e,d,s,t int32
var g,u int32
var f int64
h=m.G0
i=m.G4
if h-i<65536{goto a
}
j=m.G0
m.G0=j-32
if l1!=0{goto b
}
if l0!=0{goto c
}
q=Fn38022(m,328)
a=m.M
c=q
d:if c==0{goto e
}
r=int32(*_u8(a,uint32(c)+323))
b=c
e=r|1
f: *_u8(a,uint32(b)+323)=uint8(e)
d=0
*_u8(a,uint32(b)+72)=uint8(d)
f=0
*_i64(a,uint32(b)+64)=f
*_i64(a,uint32(b)+56)= -1
*_i32(a,uint32(b)+32)=l0
*_i64(a,uint32(b)+24)=f
*_i32(a,uint32(b)+16)=d
*_i64(a,uint32(b)+8)=f
*_i32(a,uint32(b))=d
s=e|2
*_u8(a,uint32(b)+323)=uint8(s)
Fn36555(m,l0,b+36,d)
a=m.M
t=m.ExcPending
if t!=0{goto g
}
g=b
h:u=m.G0
m.G0=u+32
return g
a:base.Wasm_trap_unreachable()
for{}
b:k=int32(*_u8(a,uint32(l1)+323))
b=l1
e=k& -2
goto f
c:l= *_i32(a,uint32(l0)+508)
n= *_i32(a,uint32(l0)+500)
o=m.T0[n].(func(*base.Module,int32,int32,int32)int32)(m,l0,328,l)
a=m.M
p=m.ExcPending
if p==0{c=o
goto d
}
g:return 0
e:g=0
goto h
}
func Fn36568(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,i,d,b,c,s,t,u,v,e,f,j,k,l,g,n int32
var w,o,p,q,r int32
if l1==0{goto a
}
h=l1&3
if uint32(l1)<4{goto b
}
i= -2128831035
d=0
c:b=16777619
c=l0+d
s=int32(*_i8(a,uint32(c)))
t=int32(*_i8(a,uint32(c+1)))
u=int32(*_i8(a,uint32(c+2)))
v=int32(*_i8(a,uint32(c+3)))
e=(((i*b^s)*b^t)*b^u)*b^v
f=d+4
if l1&-4!=f{i=e
d=f
goto c
}
if h==0{r=e
goto d
}
j=e
k=f
e:l=j
g=l0+k
n=h
f:w=int32(*_i8(a,uint32(g)))
o=w^l*16777619
p=1
q=n-p
if q!=0{l=o
g=g+p
n=q
goto f
}
r=o
d:return r
a:return-2128831035
b:j= -2128831035
k=0
goto e
}
func Fn36652(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var c,i,e,j,k,l,n,o,p,q,r,f,d,s,t,g int32
var h,u,b int32
c=0
i=m.G0
e=i-16
m.G0=e
j=Fn36650(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j==0{b=c
goto b
}
l=Fn36637(m,l0,1)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l==0{b=c
goto b
}
if l1==0{goto c
}
if 65536<=uint32(l2){goto d
}
q=Fn36641(m,l0,l1,9844351,l2,l3,l4,l5,l6)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q==0{b=c
goto b
}
f=0
e:d=Fn36648(m,l0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if d==0{goto f
}
Fn36628(m,f)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
g= *_i32(a,uint32(d)+28)
if int32(1)<<(uint(g)%32)&280!=0{goto g
}
h=0
h:if h!=0{b=d
goto b
}
u= *_i32(a,uint32(l0)+256)
if u!=1{f=d
goto e
}
b=d
b:m.G0=e+16
return b
a:return 0
c:Fn36713(m,l0,8657358,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
b=c
goto b
d: *_i32(a,uint32(e))=65535
Fn36713(m,l0,9101901,e)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b=c
goto b
f:b=f
goto b
g:h=base.B2i32(uint32(g)<=8)
goto h
}
func Fn36808(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var f,g,h,j,d,k,l,e,i,n,c,a int32
f=int32(*(*uint8)(unsafe.Add(b,uint32(l0))))
switch f-142{case 0:goto c
case 1:goto d
default:}
e= -1
i=base.I32_extend8_s(f)
if 0<=i{goto e
}
if l1<2{a=e
goto a
}
if 93<uint32((i+95)&255){a=e
goto a
}
n=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+1)))
if 93<uint32((n+95)&255){a=e
goto a
}
c=2
b:a=c
a:return a
d:d= -1
if l1<3{a=d
goto a
}
k=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+1)))
if 93<uint32((k+95)&255){a=d
goto a
}
l=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+2)))
if 94<=uint32((l+95)&255){a=d
goto a
}
c=3
goto b
c:g=2
h= -1
if l1<g{a=h
goto a
}
j=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+1)))
if 193<=uint32((j+32)&255){c=g
goto b
}
a=h
goto a
e:c=1
goto b
}
func Fn36854(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var g,c,h,i,j,k,e,l,n,o,f,a,d int32
g=m.G0
c=g-16
m.G0=c
if l0==0{d= -1
goto d
}
h= *(*int32)(unsafe.Add(b,uint32(l0)+4))
switch h{case 0:goto e
case 1:goto f
case 2:goto g
case 3:goto h
case 4:goto i
case 5:goto j
default:}
a:i= *(*int32)(unsafe.Add(b,uint32(l0)))
j=Fn18691(m,i,l1,c+12)
b=m.M
k=m.ExcPending
if k!=0{goto c
}
if 0<j{d=0
goto d
}
e=Fn17917(m)
b=m.M
l=m.ExcPending
if l!=0{goto c
}
if e!=0{goto k
}
f=0
l: *(*int32)(unsafe.Add(b,uint32(l0)+12))=f
a=2
b: *(*int32)(unsafe.Add(b,uint32(l0)+8))=a
d= -1
d:m.G0=c+16
return d
j:if 64<=uint32(l2){goto a
}
a=1
goto b
i:if 48<=uint32(l2){goto a
}
a=1
goto b
h:if 32<=uint32(l2){goto a
}
a=1
goto b
g:if 28<=uint32(l2){goto a
}
a=1
goto b
f:if 20<=uint32(l2){goto a
}
a=1
goto b
e:if 16<=uint32(l2){goto a
}
a=1
goto b
c:return 0
k:n=Fn17923(m,e)
b=m.M
o=m.ExcPending
if o!=0{goto c
}
f=n
goto l
}
func Fn37039(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,n,b,h,e,d,o,p,q,r,s,t,u,v,w,x int32
var y,z,f,i,g,j,A,B,C,k,l,D int32
c=0
n=m.G0
b=n-16
*_u8(a,uint32(b)+15)=uint8(c)
if l1==c{goto a
}
h=l1&3
if 4<=uint32(l1){goto b
}
i=c
c:g=l0+i
j=h
d:A=int32(*_u8(a,uint32(g)))
B=int32(*_u8(a,uint32(b)+15))
C=A|B
*_u8(a,uint32(b)+15)=uint8(C)
k=1
l=j-k
if l!=0{g=g+k
j=l
goto d
}
a:D=int32(*_u8(a,uint32(b)+15))
return int32(uint32(D-1)>>31)
b:e=c
e:d=l0+e
o=int32(*_u8(a,uint32(d)))
p=int32(*_u8(a,uint32(b)+15))
q=o|p
*_u8(a,uint32(b)+15)=uint8(q)
r=int32(*_u8(a,uint32(d+1)))
s=int32(*_u8(a,uint32(b)+15))
t=r|s
*_u8(a,uint32(b)+15)=uint8(t)
u=int32(*_u8(a,uint32(d+2)))
v=int32(*_u8(a,uint32(b)+15))
w=u|v
*_u8(a,uint32(b)+15)=uint8(w)
x=int32(*_u8(a,uint32(d+3)))
y=int32(*_u8(a,uint32(b)+15))
z=x|y
*_u8(a,uint32(b)+15)=uint8(z)
f=e+4
if l1&-4!=f{e=f
goto e
}
if h==0{goto a
}
i=f
goto c
}
func Fn37048(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,c,j,d,k,e,l,f,n,g,b,h int32
i=int32(*_u8(a,uint32(l1)))
c=Fn37982(m,8391206,i,65)
a=m.M
if c==0{goto a
}
j=int32(*_u8(a,uint32(l1+1)))
d=Fn37982(m,8391206,j,65)
a=m.M
if d==0{goto a
}
k=int32(*_u8(a,uint32(l1+2)))
e=Fn37982(m,8391206,k,65)
a=m.M
if e==0{goto a
}
l=int32(*_u8(a,uint32(l1+3)))
f=Fn37982(m,8391206,l,65)
a=m.M
if f==0{goto a
}
n=int32(*_u8(a,uint32(l1+4)))
g=Fn37982(m,8391206,n,65)
a=m.M
if g!=0{b=8391206
*_i32(a,uint32(l0))=(g-b)<<24|(c-b|(d-b)<<6|(e-b)<<12|(f-b)<<18)
return l1+5
}
a:h=0
*_i32(a,uint32(l0))=h
return h
}
func Fn37115(m*base.Module)int32{a:=m.M
var C,D,E,b,F,G,H,d,I,h,i,J,K,L,e,N int32
var O,j,P,k,Q,R,S,T,U,V,W,l,X,Y,Z,c int32
var aa,ab,n,ac,o,ad,ae,af,ag,ah,ai,aj,ak,p,al,am int32
var an,f,ao,q,ap,g,aq,r,ar,as,at,au,s int32
var t,u,v,av,aw,ax,w,x,y,ay,z,A,B,az,aA,aB int64
_,_,_,_,_,_,_,_,_,_,_=G,O,P,S,T,W,ab,ac,af,ag,am
C=m.G0
D=m.G4
if C-D<65536{goto a
}
E=m.G0
b=E-16
m.G0=b
F= *(*int32)(unsafe.Add(a,_consts[226]))
if F<0{goto b
}
ap=m.G0
g=ap-16
m.G0=g
aq= *(*int32)(unsafe.Add(a,_consts[227]))
r=Fn37745(m,aq,1,g+8)
a=m.M
if r!=0{goto c
}
*_i32(a,uint32(b)+12)=0
z= *_i64(a,uint32(g)+8)
A=1000000000
B=base.I64_div_u_s(z,A)
*_i64(a,uint32(b))=B
az=z-B*A
*_u32(a,uint32(b)+8)=uint32(az)
d:m.G0=g+16
aA= *_i64(a,uint32(b))
aB= *(*int64)(unsafe.Add(a,_consts[229]))
ar= *(*int32)(unsafe.Add(a,_consts[226]))
as= *_i32(a,uint32(b)+8)
at= *(*int32)(unsafe.Add(a,_consts[230]))
au=base.I32_div_s(as-at,int32(10000))
s=base.I32_wrap_i64(aA-aB)*100000-ar+au
e:m.G0=b+16
return s
a:base.Wasm_trap_unreachable()
for{}
b:G=28253600
H=m.G0
d=H-16
m.G0=d
I= *(*int32)(unsafe.Add(a,_consts[227]))
h=Fn37745(m,I,1,d+8)
a=m.M
if h!=0{goto f
}
*(*int32)(unsafe.Add(a,_consts[228]))=0
t= *_i64(a,uint32(d)+8)
u=1000000000
v=base.I64_div_u_s(t,u)
*(*int64)(unsafe.Add(a,_consts[229]))=v
av=t-v*u
*(*uint32)(unsafe.Add(a,_consts[230]))=uint32(av)
g:m.G0=d+16
*(*int32)(unsafe.Add(a,_consts[226]))=0
i=999
h:J=m.G0
K=m.G4
if J-K<65536{goto i
}
L=m.G0
e=L-16
m.G0=e
N= *(*int32)(unsafe.Add(a,_consts[226]))
if N<0{goto j
}
T=Fn37733(m,26781864,e)
a=m.M
U= *_i32(a,uint32(e)+8)
V= *(*int32)(unsafe.Add(a,_consts[230]))
W=base.I32_div_s(U-V,int32(10000))
k:m.G0=e+16
l=i-1
if l!=0{i=l
goto h
}
X=m.G0
Y=m.G4
if X-Y<65536{goto l
}
Z=m.G0
c=Z-16
m.G0=c
aa= *(*int32)(unsafe.Add(a,_consts[226]))
if aa<0{goto m
}
ag=Fn37733(m,26781864,c)
a=m.M
aw= *_i64(a,uint32(c))
ax= *(*int64)(unsafe.Add(a,_consts[229]))
ah= *(*int32)(unsafe.Add(a,_consts[226]))
ai= *_i32(a,uint32(c)+8)
aj= *(*int32)(unsafe.Add(a,_consts[230]))
ak=base.I32_div_s(ai-aj,int32(10000))
p=base.I32_wrap_i64(aw-ax)*100000-ah+ak
n:m.G0=c+16
al=base.I32_div_s(p,int32(1000))
*(*int32)(unsafe.Add(a,_consts[226]))=al
am=28253600
an=m.G0
f=an-16
m.G0=f
ao= *(*int32)(unsafe.Add(a,_consts[227]))
q=Fn37745(m,ao,1,f+8)
a=m.M
if q!=0{goto o
}
*(*int32)(unsafe.Add(a,_consts[228]))=0
w= *_i64(a,uint32(f)+8)
x=1000000000
y=base.I64_div_u_s(w,x)
*(*int64)(unsafe.Add(a,_consts[229]))=y
ay=w-y*x
*(*uint32)(unsafe.Add(a,_consts[230]))=uint32(ay)
p:m.G0=f+16
s=0
goto e
f: *(*int32)(unsafe.Add(a,_consts[38]))=h
goto g
i:base.Wasm_trap_unreachable()
for{}
j:O=Fn37733(m,26781864,28253600)
a=m.M
*(*int32)(unsafe.Add(a,_consts[226]))=0
j=999
q:P=Fn37115(m)
a=m.M
k=j-1
if k!=0{j=k
goto q
}
Q=Fn37115(m)
a=m.M
R=base.I32_div_s(Q,int32(1000))
*(*int32)(unsafe.Add(a,_consts[226]))=R
S=Fn37733(m,26781864,28253600)
a=m.M
goto k
l:base.Wasm_trap_unreachable()
for{}
m:ab=Fn37733(m,26781864,28253600)
a=m.M
*(*int32)(unsafe.Add(a,_consts[226]))=0
n=999
r:ac=Fn37115(m)
a=m.M
o=n-1
if o!=0{n=o
goto r
}
ad=Fn37115(m)
a=m.M
ae=base.I32_div_s(ad,int32(1000))
*(*int32)(unsafe.Add(a,_consts[226]))=ae
af=Fn37733(m,26781864,28253600)
a=m.M
p=0
goto n
o: *(*int32)(unsafe.Add(a,_consts[38]))=q
goto p
c: *(*int32)(unsafe.Add(a,_consts[38]))=r
goto d
}
func Fn37155(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,C,ai,aj,ak,al,am,D,an,E,f,ao,k,l,n,F int32
var ap,G,h,o,p,q,H,aq,I,i,j,c,J,K,L,N int32
var O,P,r,Q,R,s,S,T,t,U,V,W,X,u,v,w int32
var x,Y,Z,y,aa,ab,ac,b,ad,z,ae,ar,as,at,au,av int32
var aw,af,A,B,ag,ax,d,ah,ay,az,g int32
e=0
if l0==e{g=e
goto a
}
if l1==0{g=e
goto a
}
if l3==0{g=e
goto a
}
C= *_i32(a,uint32(l0)+68)
if C==0{g=e
goto a
}
ai= *_i32(a,uint32(C)+24)
aj= *_i32(a,uint32(l0)+216)
if aj<=ai{goto h
}
ak= *_i32(a,uint32(l0)+252)
if ak!=0{goto h
}
al=Fn37156(m,l0)
a=m.M
am=m.ExcPending
if am!=0{goto i
}
if al!=0{g=e
goto a
}
h:D=1
k:an= *_i32(a,uint32(l0)+68)
E= *_i32(a,uint32(an)+12)
if E!=0{goto l
}
m:ay= *_i32(a,uint32(l0)+252)
if(base.B2i32(ay==0)|(D^-1))&1!=0{goto n
}
Fn37157(m,l0,l1,l2)
a=m.M
az=m.ExcPending
if az!=0{goto i
}
D=0
goto k
a:return g
i:return 0
l:f=E
o:ao= *_i32(a,uint32(f)+8)
if base.B2i32(l2!=0)==base.B2i32(ao==0){goto e
}
k= *_i32(a,uint32(f)+4)
if k==l1{goto p
}
if k==0{goto q
}
if l1==0{goto r
}
l=k
n=l1
s:F=int32(*_u8(a,uint32(l)))
ap=int32(*_u8(a,uint32(n)))
if F!=ap{goto t
}
G=1
if F!=0{l=l+G
n=n+G
goto s
}
h=1
c:if h==0{goto e
}
o= *_i32(a,uint32(f)+8)
if o==l2{goto u
}
if o==0{goto v
}
if l2==0{goto w
}
p=o
q=l2
x:H=int32(*_u8(a,uint32(p)))
aq=int32(*_u8(a,uint32(q)))
if H!=aq{goto y
}
I=1
if H!=0{p=p+I
q=q+I
goto x
}
i=1
d:if i==0{goto e
}
j= *_i32(a,uint32(f)+12)
c=0
if j==c{d=c
goto b
}
if l3==0{d=c
goto b
}
J= *_i32(a,uint32(j)+4)
if J==0{d=c
goto b
}
K= *_i32(a,uint32(j)+16)
L=base.I32_rotl(K,int32(15))
N=K^15104
O=int32(*_u8(a,uint32(l3)))
if O!=0{goto z
}
t=N
U=L
A:V= *_i32(a,uint32(j))
W=t*81
X=7
u=5
v=base.I32_rotl(W+base.I32_rotl(U+t*9,X)*u,X)*u
w=v^W+base.I32_rotl(v,int32(14))
x=w^v+base.I32_rotl(w,int32(26))
Y=x^w+base.I32_rotl(x,u)
Z=Y^x+base.I32_rotl(Y,int32(24))
y=J-1
aa=Z&y
ab=V+aa*20
ac= *_i32(a,uint32(ab))
if ac==0{d=c
goto b
}
b=ab
ad=ac
z=0
B:if ad!=Z|-2147483648{goto f
}
ae= *_i32(a,uint32(b)+4)
ar= *_i32(a,uint32(j)+12)
if ar==0{goto g
}
if l3!=ae{goto g
}
as= *_i32(a,uint32(b)+8)
if as!=0{goto g
}
at= *_i32(a,uint32(b)+12)
if at==0{goto j
}
g:au=Fn37990(m,ae,l3)
a=m.M
if au!=0{goto f
}
av= *_i32(a,uint32(b)+8)
if av!=0{goto f
}
aw= *_i32(a,uint32(b)+12)
if aw==0{goto j
}
f:af=z+(aa+1)
if af&y!=0{goto C
}
A=V
D:B= *_i32(a,uint32(A))
if B==0{d=c
goto b
}
ag=z+1
if uint32(ag)<=uint32((af-B)&y){b=A
ad=B
z=ag
goto B
}
d=c
b:return d
e:ah= *_i32(a,uint32(f))
if ah!=0{f=ah
goto o
}
goto m
p:h=1
goto c
q:h=0
goto c
r:h=0
goto c
t:h=0
goto c
u:i=1
goto d
v:i=0
goto d
w:i=0
goto d
y:i=0
goto d
z:P=O
r=l3+1
Q=N
R=L
E:s=(Q+P&255)*9
S=base.I32_rotl(s+R,int32(7))*5
T=int32(*_u8(a,uint32(r)))
if T!=0{P=T
r=r+1
Q=s
R=S
goto E
}
t=s
U=S
goto A
F:ax= *_i32(a,uint32(b)+16)
d=ax
goto b
j:goto F
C:A=b+20
goto D
n:g=0
goto a
}
func Fn37307(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,j,k,l,n,o,c,p,d,e,f,q,r,s int32
var t,u,v,w,x int32
var b float64
g=m.G0
h=m.G4
if g-h<65536{goto f
}
i=m.G0
m.G0=i-32
if 2<=uint32(l1){goto g
}
if l1!=1{c=0
goto b
}
k=Fn16150(m,l0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l0)+8)
if n==0{c=k
goto b
}
Fn16139(m,l0,11)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(l0)+8)=11
c:x=m.G0
m.G0=x+32
return
f:base.Wasm_trap_unreachable()
for{}
d:goto c
g:Fn16139(m,l0,12)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if l0==0{goto d
}
*_i32(a,uint32(l0)+8)=12
goto c
a:return
b:b=Fn37336(m,c)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if base.F64_ne(b,b)!=0{goto h
}
d=base.I32_trunc_sat_f64_s(b)
i:if base.F64_ge(b,float64(1))!=0{goto j
}
e=0
k:if base.F64_le(b,float64(7))!=0{goto l
}
f=0
m:if c!=0{goto n
}
e:s=Fn15578(m,f<<2+26754128)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u=Fn16176(m,s)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn16145(m,l0,u)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto d
h:d=0
goto i
j:e=d
goto k
l:f=e
goto m
n:q= *(*int32)(unsafe.Add(a,_consts[231]))
m.T0[q].(func(*base.Module,int32))(m,c)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto e
goto e
}
func Fn37311(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,j,k,l,n,o,c,p,d,e,f,q,r,s int32
var t,u,v,w,x int32
var b float64
g=m.G0
h=m.G4
if g-h<65536{goto f
}
i=m.G0
m.G0=i-32
if 2<=uint32(l1){goto g
}
if l1!=1{c=0
goto b
}
k=Fn16150(m,l0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l0)+8)
if n==0{c=k
goto b
}
Fn16139(m,l0,11)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(l0)+8)=11
c:x=m.G0
m.G0=x+32
return
f:base.Wasm_trap_unreachable()
for{}
d:goto c
g:Fn16139(m,l0,12)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if l0==0{goto d
}
*_i32(a,uint32(l0)+8)=12
goto c
a:return
b:b=Fn37336(m,c)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if base.F64_ne(b,b)!=0{goto h
}
d=base.I32_trunc_sat_f64_s(b)
i:if base.F64_ge(b,float64(1))!=0{goto j
}
e=0
k:if base.F64_le(b,float64(7))!=0{goto l
}
f=0
m:if c!=0{goto n
}
e:s=Fn15578(m,f*10+26754256)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u=Fn16176(m,s)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn16145(m,l0,u)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto d
h:d=0
goto i
j:e=d
goto k
l:f=e
goto m
n:q= *(*int32)(unsafe.Add(a,_consts[231]))
m.T0[q].(func(*base.Module,int32))(m,c)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto e
goto e
}
func Fn37361(m*base.Module,l0 int32,l1 int32,l2 int64)int64{a:=m.M
var e,s,t,k,b,c,l,n,d,f,g,u,h,i int64
var v,o,w,p,q,r,j int32
e=0
v=int32(*_u8(a,uint32(l0)))
if v!=1{i=e
goto a
}
s= *_i64(a,uint32(l0)+8)
t= *_i64(a,uint32(l0)+16)
k=s-t
if uint64(k)<uint64(l2){goto d
}
b=l2
e:if b==0{i=e
goto a
}
c=e
f:l=4294967295
n=b-c
if uint64(l)<=uint64(n){goto g
}
d=n
h:o=base.I32_wrap_i64(d)
w=int32(*_u8(a,uint32(l0)))
if w!=1{goto b
}
f= *_i64(a,uint32(l0)+16)
g=f+d
if uint64(g)<uint64(f){goto b
}
u= *_i64(a,uint32(l0)+8)
if uint64(g)<=uint64(u){goto i
}
b:p=0
*_u8(a,uint32(l0))=uint8(p)
j=p
c:if o!=0{goto j
}
k:h=d+c
if uint64(h)<uint64(b){c=h
goto f
}
i=h
a:return i
d:b=k
goto e
g:d=l
goto h
i:q=0
r= *_i32(a,uint32(l0)+4)
if r==q{j=q
goto c
}
*_i64(a,uint32(l0)+16)=g
j=r+base.I32_wrap_i64(f)
goto c
j:base.MemoryCopy(m,l1+base.I32_wrap_i64(c),j,o)
goto k
}
func Fn37441(m*base.Module,l0 int32)int32{a:=m.M
var b,d,f,g,e int32
var h,c int64
b=Fn38022(m,112)
a=m.M
if b==0{if l0!=0{*_i32(a,uint32(l0)+4)=0
*_i32(a,uint32(l0))=14
}else{}
return 0
}
d=Fn38022(m,24)
a=m.M
if d==0{if l0!=0{*_i32(a,uint32(l0)+4)=0
*_i32(a,uint32(l0))=14
}else{}
}else{f=0
*_i32(a,uint32(d)+16)=f
*_i64(a,uint32(d)+8)=0
*_i32(a,uint32(d))=f
}
*_i32(a,uint32(b)+92)=d
if d==0{Fn38023(m,b)
a=m.M
return 0
}
h=0
*_i64(a,uint32(b))=h
g=b+8
*_i32(a,uint32(g)+8)=0
*_i64(a,uint32(g))=h
c=0
*_i64(a,uint32(b)+104)=c
e=0
*_i32(a,uint32(b)+96)=e
*_i64(a,uint32(b)+20)=c
*_i64(a,uint32(b)+28)=c
*_i64(a,uint32(b)+33)=c
*_i64(a,uint32(b)+48)=c
*_i64(a,uint32(b)+56)=c
*_i32(a,uint32(b)+64)=e
*_i64(a,uint32(b)+72)=c
*_i64(a,uint32(b)+80)=c
*_i32(a,uint32(b)+88)=e
return b
}
func Fn37446(m*base.Module,l0 int32,l1 float64)int32{a:=m.M
var e,f,n,o,p,g,q,r,s,t,c int32
var u,h,d,i,j,v,k,b,l float64
e=0
if l0==e{c=e
goto b
}
f= *_i32(a,uint32(l0)+4)
if f==0{goto a
}
u= *_f64(a,uint32(l0)+32)
h=float64(0)
if base.F64_gt(l1,h)!=0{goto e
}
d=h
f:i=float64(1)
if base.F64_lt(d,i)!=0{goto g
}
j=i
h:v= *_f64(a,uint32(l0)+56)
k= *_f64(a,uint32(l0)+48)
b=base.F64_add(base.F64_mul(j,base.F64_sub(v,k)),k)
l= *_f64(a,uint32(l0)+40)
if base.F64_lt(u,base.F64_sub(b,l))==0{goto i
}
j:n= *_i32(a,uint32(l0))
o= *_i32(a,uint32(l0)+12)
m.T0[f].(func(*base.Module,int32,float64,int32))(m,n,b,o)
a=m.M
p=m.ExcPending
if p!=0{goto c
}
*_f64(a,uint32(l0)+40)=b
a:g= *_i32(a,uint32(l0)+16)
if g!=0{goto k
}
d:c=0
b:return c
e:d=l1
goto f
g:j=d
goto h
i:if base.F64_lt(l,float64(1))==0{goto a
}
if base.F64_ne(b,float64(1))!=0{goto a
}
goto j
c:return 0
k:q= *_i32(a,uint32(l0))
r= *_i32(a,uint32(l0)+24)
s=m.T0[g].(func(*base.Module,int32,int32)int32)(m,q,r)
a=m.M
t=m.ExcPending
if t!=0{goto c
}
if s!=0{c= -1
goto b
}
goto d
goto d
}
func Fn37551(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,f,o,h,b,p,q,g,i,j,e,k,r,c,s,t int32
var l,d,u int32
n= *_i32(a,uint32(l0)+40)
f=m.T0[n].(func(*base.Module,int32,int32)int32)(m,l0,l2)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
if f==0{goto c
}
h=l2+f<<3
b= *_i32(a,uint32(h-8))
p= *_i32(a,uint32(l0)+72)
if b!=p{d=b
goto a
}
q= *_i32(a,uint32(l0)+32)
g= *_i32(a,uint32(l0)+20)
i=q-g+1
j= *_i32(a,uint32(l0)+76)
if uint32(i)<uint32(j){goto d
}
e=j
e:if uint32(e)<=uint32(b){d=b
goto a
}
k= *_i32(a,uint32(l0))
r= *_i32(a,uint32(h-4))
c=b
f:s=int32(*_u8(a,uint32(c+(k+g-1))))
t=int32(*_u8(a,uint32(c+(k+(g-r))-2)))
if s!=t{d=c
goto a
}
l=c+1
if e!=l{c=l
goto f
}
d=e
a: *_i32(a,uint32(l1))=f
u= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=u+1
return d
b:return 0
c:d=0
goto a
d:e=i
goto e
}
func Fn37775(m*base.Module,l0 int32)int32{a:=m.M
var n,c,d,g,h,i,e,f,j,o,p,k,l,b int32
n=m.G0
c=n-16
m.G0=c
d=Fn14097(m,l0,c+12,28254700,28254704,1)
a=m.M
g= -1
if d==g{goto c
}
h=0
i= *(*int32)(unsafe.Add(a,_consts[112]))
e=Fn37760(m,d,i)
a=m.M
if e==h{b=h
goto a
}
f= *(*int32)(unsafe.Add(a,_consts[38]))
switch f-44{case 0,19:goto b
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18:b=e
goto a
default:}
if f==31{goto b
}
if f!=2{b=e
goto a
}
b:j=Fn37761(m,d,i)
a=m.M
o=28254668
p= *(*int32)(unsafe.Add(a,_consts[38]))
if p!=54{b=j
goto a
}
k=j
l=o
d: *_i32(a,uint32(l))=44
b=k
a:m.G0=c+16
return b
c:k=g
l=28254668
goto d
}
func Fn37953(m*base.Module,l0 int32){a:=m.M
var l,n,o,p,q,D,E,r,F,G,H,I,i,J,j,s int32
var t,f,u,v,c,w,k,x,b,K,d,y,L,N,O,P int32
var z,Q,R,S,g,A,h,B,T,U,V,W,X,Y,Z,aa int32
var ab,ac,ad,ae,af,ag,ah,ai,e,C int32
_,_,_,_,_,_,_=R,X,Z,ab,ae,ag,ai
l= *(*int32)(unsafe.Add(a,_consts[38]))
n= *(*int32)(unsafe.Add(a,_consts[51]))
if n==0{goto e
}
p=n
f:if uint32(l)<=76{goto g
}
q=0
h:D=int32(*_u16(a,uint32(q<<1)+uint32(_consts[52])))
E= *_i32(a,uint32(p)+20)
r=Fn37851(m,D+26781896,E)
a=m.M
F= *(*int32)(unsafe.Add(a,_consts[232]))
if F<0{goto i
}
G= *(*int32)(unsafe.Add(a,_consts[232]))
H=28255056
I= *(*int32)(unsafe.Add(a,_consts[233]))
if I!=H{goto j
}
k:i= *(*int32)(unsafe.Add(a,_consts[234]))
if G&-1073741825==i{h=0
goto c
}
J=27963156
j= *(*int32)(unsafe.Add(a,_consts[232]))
if j!=0{goto l
}
s=i
m: *(*int32)(unsafe.Add(a,_consts[232]))=s
t=1
if j==0{h=t
goto c
}
f= *(*int32)(unsafe.Add(a,_consts[232]))
u=i|1073741824
if f!=0{goto n
}
v=u
o: *(*int32)(unsafe.Add(a,_consts[232]))=v
if f==0{h=t
goto c
}
c=f
p:if c&1073741824==0{goto q
}
b=c
r:K=m.G0
d=K-16
m.G0=d
y= -100
s:L= *(*int32)(unsafe.Add(a,_consts[232]))
if L!=b{goto a
}
*_i32(a,uint32(d)+12)=0
N= *(*int32)(unsafe.Add(a,_consts[232]))
if N!=b{goto a
}
*_i32(a,uint32(d)+12)=0
O= *(*int32)(unsafe.Add(a,_consts[232]))
if O!=b{goto a
}
*_i32(a,uint32(d)+12)=0
P= *(*int32)(unsafe.Add(a,_consts[232]))
if P!=b{goto a
}
*_i32(a,uint32(d)+12)=0
z=y+4
if z!=0{y=z
goto s
}
Q= *(*int32)(unsafe.Add(a,_consts[232]))
if Q!=b{goto a
}
t:R=Fn38010(m,J,b,0)
a=m.M
S= *(*int32)(unsafe.Add(a,_consts[232]))
if S==b{goto t
}
a:m.G0=d+16
u:g= *(*int32)(unsafe.Add(a,_consts[232]))
if g!=0{goto v
}
A=u
w: *(*int32)(unsafe.Add(a,_consts[232]))=A
if g!=0{c=g
goto p
}
h=1
c:B=base.B2i32(h==0)
x:T= *(*int32)(unsafe.Add(a,_consts[235]))
U= *(*int32)(unsafe.Add(a,_consts[236]))
if l0==0{goto d
}
V=int32(*_u8(a,uint32(l0)))
if V==0{goto d
}
W=Fn37997(m,l0)
a=m.M
X=Fn37951(m,l0,W,1,27963088)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
Z=Fn37942(m,58,27963088)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
ab=Fn37942(m,32,27963088)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
d:ad=Fn37997(m,r)
a=m.M
ae=Fn37951(m,r,ad,1,27963088)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
ag=Fn37942(m,10,27963088)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
*(*int32)(unsafe.Add(a,_consts[236]))=U
*(*int32)(unsafe.Add(a,_consts[235]))=T
if B==0{goto y
}
z:return
e:o=28255024
*(*int32)(unsafe.Add(a,_consts[51]))=o
p=o
goto f
g:q=l
goto h
i:B=1
goto x
j:Fn37797(m)
a=m.M
goto k
l:s=j
goto m
n:v=f
goto o
q:w=c|1073741824
k= *(*int32)(unsafe.Add(a,_consts[232]))
if c==k{goto A
}
x=k
B: *(*int32)(unsafe.Add(a,_consts[232]))=x
if c!=k{goto u
}
b=w
goto r
A:x=w
goto B
v:A=g
goto w
b:return
y:ai=27963156
C:e= *(*int32)(unsafe.Add(a,_consts[232]))
if e!=e{goto D
}
C=0
E: *(*int32)(unsafe.Add(a,_consts[232]))=C
if e!=e{goto C
}
goto z
D:C=e
goto E
}
func Fn37992(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var R,b,n,S,e,y,z,T,f,A,g,B,C,h,D,d int32
var o,E,p,F,G,H,q,r,I,s,J,i,K,c,j,t int32
var u,L,U,N,O,P,v,w,V,x,Q,k int32
var l int64
R=m.G0
b=R-32
m.G0=b
n=int32(*_u8(a,uint32(l1)))
if n!=0{goto f
}
g:e=base.I32_extend8_s(n)
y=e&255
if y!=0{goto h
}
T=Fn37997(m,l0)
a=m.M
j=T+l0
c:k=j
d:m.G0=b+32
return k-l0
i:l=0
*_i64(a,uint32(b)+24)=l
*_i64(a,uint32(b)+16)=l
*_i64(a,uint32(b)+8)=l
*_i64(a,uint32(b))=l
t=l1+1
u=n
j:L=b+int32(uint32(u)>>3)&28
U= *_i32(a,uint32(L))
N=1
*_i32(a,uint32(L))=int32(int64(U)|int64(N<<(uint(u)%32)))
O=int32(*_u8(a,uint32(t)))
if O!=0{t=t+N
u=O
goto j
}
P=int32(*_u8(a,uint32(l0)))
if P==0{k=l0
goto d
}
v=l0
w=P
k:V= *_i32(a,uint32(b+int32(uint32(w)>>3)&28))
if int32(uint32(V)>>(uint(w)%32))&1!=0{k=v
goto d
}
x=v+1
Q=int32(*_u8(a,uint32(x)))
if Q!=0{v=x
w=Q
goto k
}
k=x
goto d
f:S=int32(*_u8(a,uint32(l1)+1))
if S!=0{goto i
}
goto g
a:j=c
goto c
b:o= *_i32(a,uint32(d))
E= -2139062144
if(16843008-o|o)&E!=E{s=d
goto e
}
p=d
F=o
l:G=F^y*16843009
H= -2139062144
if(16843008-G|G)&H!=H{s=p
goto e
}
q=p+4
r= *_i32(a,uint32(q))
I= -2139062144
if(16843008-r|r)&I==I{p=q
F=r
goto l
}
s=q
e:J=s-1
m:i=J+1
K=int32(*_u8(a,uint32(i)))
if K==0{c=i
goto a
}
if K!=e&255{J=i
goto m
}
c=i
goto a
n:f=l0+1
if f&3==0{goto o
}
A=int32(*_u8(a,uint32(f)))
if A==0{c=f
goto a
}
if A==e&255{c=f
goto a
}
g=l0+2
if g&3==0{goto p
}
B=int32(*_u8(a,uint32(g)))
if B==0{c=g
goto a
}
if B==e&255{c=g
goto a
}
C=3
h=l0+C
if h&C==0{goto q
}
D=int32(*_u8(a,uint32(h)))
if D==0{c=h
goto a
}
if D==e&255{c=h
goto a
}
d=l0+4
goto b
h:if l0&3==0{d=l0
goto b
}
z=int32(*_u8(a,uint32(l0)))
if z==0{goto r
}
if z!=e&255{goto n
}
j=l0
goto c
r:j=l0
goto c
o:d=f
goto b
p:d=g
goto b
q:d=h
goto b
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
