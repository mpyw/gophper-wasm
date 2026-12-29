//go:build !arm64 && !amd64

package p76
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p75"
"math"
"unsafe"
)
func Fn2298(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32)int32{a:=m.M
var ao,cK,b,bg,E,f,O,cL,P,cM,cN,bh,x,cO,cP,Q int32
var cQ,t,F,cR,cS,bi,cT,ap,aq,u,cU,ar,cV,as,cW,cX int32
var cY,bj,bk,bl,bm,at,v,cZ,c0,bn,g,i,au,bo,bp,c1 int32
var c2,av,bq,br,y,c3,l,R,S,G,bs,bt,T,aw,U,bu int32
var c4,bv,c5,bw,c6,c7,ax,c8,ay,c9,da,db,az,aA,V,W int32
var aB,bx,by,aC,X,aD,bz,bA,bB,n,o,bC,dc,dd,aE,bD int32
var bE,bF,aF,de,df,dg,dh,bG,H,di,dj,bH,bI,dk,dl,bJ int32
var dm,dn,bK,do,dp,dq,dr,bL,ds,bM,I,d,aG,bN,h,aH int32
var dt,z,du,dv,e,dw,dx,dy,bO,dz,dA,dB,dC,dD,dE,dF int32
var dG,dH,dI,dJ,dK,dL,dM,dN,dO,dP,dQ,aI,bP,bQ,J,aJ int32
var aK,aL,A,bR,K,bS,bT,dR,dS,dT,dU,dV,dW,dX,Y,bU int32
var Z,w,bV,bW,dY,aa,dZ,d0,bX,ab,d1,d2,aM,d3,d4,d5 int32
var d6,d7,ac,L,d8,ad,d9,p,bY,ea,aN,eb,ec,bZ,ed,ee int32
var b0,b1,ef,aO,eg,eh,ei,ej,c,b2,ek,aP,b3,el,em,en int32
var eo,ep,eq,b4,aQ,aR,er,es,aS,aT,et,b5,eu,b6,aU,ev int32
var b7,ew,ex,b8,b9,ca,ey,ez,eA,eB,cb,cc,eC,eD,aV,eE int32
var eF,cd,ce,B,aW,ae,cf,aX,cg,af,aY,aZ,C,eG,a0,ch int32
var eH,D,ag,j,a1,q,ci,a2,cj,ck,a3,eI,cl,ah,N,cm int32
var cn,co,ai,cp,aj,ak,eJ,eK,eL,eM,a4,cq,cr,a5,a6,cs int32
var eN,ct,cu,eO,cv,cw,cx,a7,eP,a8,al,a9,eQ,ba,am,bb int32
var bc,bd,an,be,cy,cz,bf,eR,eS,eT,cA,eU,eV,cB,cC,eW int32
var eX,eY,cD,eZ,e0,e1,e2,e3,r,k int32
var e4,e5,e6,e7,e8,cE,e9,fa,s,fb,fc,cF,fd,fe,ff,fg int64
var cG,cH,fh,fi,cI,cJ int64
var fj float32
var fk float64
_,_,_,_=du,dx,d3,ed
ao=0
cK=m.G0
b=cK-1408
m.G0=b
bg= -1
E=b+276
f=b+272
O=b+268
cL=m.G0
P=cL-16
m.G0=P
cM= *_i32(a,uint32(l7)+4)
cN= *_i32(a,uint32(l7)+12)
bh=cM*cN
if uint32(bh)<=27{goto A
}
if uint32(bh)<=47{goto B
}
x= *_i32(a,uint32(l7))
cO=int32(*_u16(a,uint32(x)))
*_u16(a,uint32(E))=uint16(cO)
cP= *_i32(a,uint32(x)+4)
*_i32(a,uint32(E)+4)=cP
e4= *_i64(a,uint32(x)+16)
*_i64(a,uint32(E)+16)=e4
e5= *_i64(a,uint32(x)+8)
*_i64(a,uint32(E)+8)=e5
Q=0
*_i32(a,uint32(O))=Q
*_i32(a,uint32(f))=Q
cQ= *_i32(a,uint32(x)+24)
*_i32(a,uint32(E)+24)=cQ
*_i32(a,uint32(P)+12)=Q
t=P+12
F= *_i32(a,uint32(x)+44)
if 1073741824<=uint32(F){goto C
}
cR= *_i32(a,uint32(l7)+4)
cS= *_i32(a,uint32(l7)+12)
bi=cR*cS
if uint32(bi)<uint32(F+8){goto D
}
cT= *_i32(a,uint32(l7))
ap=cT+F
aq= *_i32(a,uint32(ap))
if 67108864<=uint32(aq){goto E
}
if uint32(bi)<uint32(F+aq){goto F
}
u= *_i32(a,uint32(ap)+4)
if 4194303<uint32(u){goto d
}
cU= *_i32(a,uint32(t))
ar=cU+u
if uint32(ar)<=4194303{goto G
}
H:cX= *_i32(a,uint32(f))
Fn11415(m,cX)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
bj=0
*_i32(a,uint32(f))=bj
*_i32(a,uint32(t))=bj
d:dc= *_i32(a,uint32(f))
Fn11415(m,dc)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
aE=0
*_i32(a,uint32(O))=aE
*_i32(a,uint32(f))=aE
*(*int32)(unsafe.Add(a,_consts[0]))=28
*_i32(a,uint32(t))=aE
bD= -1
I:bE=bD
J:if bE== -1{goto K
}
bF=Q
L:aF=bF
q:m.G0=P+16
if aF== -1{r=bg
goto f
}
de=int32(*_u16(a,uint32(l0)+40))
if de&1040!=0{goto k
}
df=Fn2271(m,l0,8488747,0)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
if df== -1{r=bg
goto f
}
dh=int32(*_u16(a,uint32(b)+276))
if dh==65534{goto M
}
bG=8861283
N: *_i32(a,uint32(b)+256)=bG
H= -2
di=Fn2271(m,l0,8766950,b+256)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
if di== -1{r=H
goto f
}
bH=int32(*_u16(a,uint32(b)+282))
switch bH-1{case 0:goto O
case 1:goto P
default:}
*_i32(a,uint32(b)+208)=bH
bK=int32(*_u16(a,uint32(b)+280))
*_i32(a,uint32(b)+212)=bK&255
*_i32(a,uint32(b)+216)=int32(uint32(bK)>>8)
do=Fn2271(m,l0,9095285,b+208)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
if do== -1{r=H
goto f
}
r:if l8==0{goto k
}
e7= *_i64(a,uint32(l8)+80)
if e7!=790660{goto k
}
e8= *_i64(a,uint32(l8)+88)
if e8!=5044031582654955712{goto k
}
*_i32(a,uint32(b)+192)=8663000
dq=Fn2271(m,l0,8634580,b+192)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
if dq== -1{r=H
goto f
}
k:bL= *_i32(a,uint32(b)+268)
ds= *_i32(a,uint32(b)+272)
cE=0
*_i64(a,uint32(b)+1392)=cE
*_i64(a,uint32(b)+1400)=cE
bM= *_i32(a,uint32(l0)+40)
if l8==0{I=ao
goto m
}
if bM&1040==0{I=ao
goto m
}
e9= *_i64(a,uint32(l8)+80)
if e9==790660{goto Q
}
R:I=0
m:if bL!=0{goto S
}
aP=I
b3=bM
T:if b3&16!=0{goto U
}
V:en= *_i32(a,uint32(b)+272)
Fn11415(m,en)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
j:k=1
g:m.G0=b+1408
return k
A: *(*int32)(unsafe.Add(a,_consts[0]))=28
aF= -1
goto q
B: *(*int32)(unsafe.Add(a,_consts[0]))=28
aF= -1
goto q
C: *(*int32)(unsafe.Add(a,_consts[0]))=28
goto d
D: *(*int32)(unsafe.Add(a,_consts[0]))=28
goto d
E: *(*int32)(unsafe.Add(a,_consts[0]))=28
goto d
F: *(*int32)(unsafe.Add(a,_consts[0]))=28
goto d
W: *_i32(a,uint32(t))=ar
*_i32(a,uint32(f))=as
bk= *_i32(a,uint32(O))
*_i32(a,uint32(O))=bk+u
bl= *_i32(a,uint32(l7))
bm=bl+F
at=bm+8
v=aq+ap
if uint32(v)<=uint32(at){goto d
}
cZ= *_i32(a,uint32(l7)+4)
c0= *_i32(a,uint32(l7)+12)
if uint32(v-bl)<=uint32(cZ*c0){goto X
}
*(*int32)(unsafe.Add(a,_consts[0]))=28
goto d
G:cV= *_i32(a,uint32(f))
as=Fn11479(m,cV,1,ar<<4,0)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
if as!=0{goto W
}
goto H
a:return 0
X:bn=0
if u==bn{bE=bn
goto J
}
g=0
i=as+bk<<4
Y:au=at+g<<3
bo=au+8
bp= *_i32(a,uint32(l7))
if uint32(bp)<=uint32(bo){goto Z
}
aa: *(*int32)(unsafe.Add(a,_consts[0]))=28
goto d
ab:bD=0
goto I
ac:av= *_i32(a,uint32(au)+4)
if uint32(av)<8{goto d
}
if uint32(v-at)<uint32(av-8){goto d
}
bq=4
br=g<<(uint(bq)%32)
y=i+br
c3= *_i32(a,uint32(au))
*_i32(a,uint32(y))=c3
l=av+bm
R=v-l
if uint32(R)<uint32(bq){goto d
}
S= *_i32(a,uint32(l))
*_i32(a,uint32(y)+4)=S
G=S&4096
if G==0{goto ad
}
if uint32(R)<8{goto d
}
bt= *_i32(a,uint32(l)+4)
if uint32(bt-100001)<4294867296{goto d
}
T=bt
aw=2
ae:if S&57344!=0{goto h
}
U=aw<<2
switch S&4095{case 0,1:n=g
o=i
goto i
case 2:goto af
case 3,4,11,19:goto ag
case 5,20,21,64:goto ah
default:case 30,31:goto ai
case 71:goto aj
}
h: *_i64(a,uint32(y)+8)=0
n=g
o=i
i:bC=n+1
if uint32(bC)<uint32(u){g=bC
i=o
goto Y
}
goto ab
Z:c1= *_i32(a,uint32(l7)+4)
c2= *_i32(a,uint32(l7)+12)
if uint32(bo-bp)<=uint32(c1*c2){goto ac
}
goto aa
ad:bs=1
T=bs
aw=bs
goto ae
aj:if G==0{n=g
o=i
goto i
}
goto h
ai:if 2<=uint32(T){goto ak
}
V=i
al:if uint32(u)<=uint32(g){goto am
}
W=V+br+12
aB=aw
bx=0
by=U
an:aC=by+4
if uint32(R)<uint32(aC){goto d
}
X= *_i32(a,uint32(l+aB<<2))
if uint32(R)<uint32(X+aC){goto d
}
*_i32(a,uint32(W))=l+aC
*_i32(a,uint32(W-4))=X
aD=bx+1
bz=aD+g
if uint32(aD)<uint32(T){goto ao
}
ap:n=bz-1
o=V
goto i
ah:if G!=0{goto h
}
bw=l+U
if uint32(v-bw)<8{goto h
}
e6= *_i64(a,uint32(bw))
*_i64(a,uint32(y)+8)=e6
n=g
o=i
goto i
ag:if G!=0{goto h
}
bv=l+U
if uint32(v-bv)<4{goto h
}
c5= *_i32(a,uint32(bv))
*_i32(a,uint32(y)+8)=c5
n=g
o=i
goto i
af:if G!=0{goto h
}
bu=l+U
if uint32(v-bu)<2{goto h
}
c4=int32(*_u16(a,uint32(bu)))
*_u16(a,uint32(y)+8)=uint16(c4)
n=g
o=i
goto i
ak:c6= *_i32(a,uint32(f))
c7= *_i32(a,uint32(t))
ax=c7+T
if 4194303<uint32(ax){goto s
}
c8= *_i32(a,uint32(f))
ay=Fn11479(m,c8,1,ax<<4,0)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
if ay==0{goto s
}
*_i32(a,uint32(t))=ax
*_i32(a,uint32(f))=ay
aA=ay
aq:if aA==0{goto d
}
V=aA+(i-c6)
goto al
s:da= *_i32(a,uint32(f))
Fn11415(m,da)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
az=0
*_i32(a,uint32(f))=az
*_i32(a,uint32(t))=az
aA=az
goto aq
am:n=g-1
o=V
goto i
ao:bA=1
bB=int32(uint32(X&bA+X)>>(uint(bA)%32))+aB
if uint32(bz)<uint32(u){W=W+16
aB=bB
bx=aD
by=bB<<2
goto an
}
goto ap
K:bF= -1
goto L
f: *_i32(a,uint32(l9))=8701745
k=r
goto g
M:bG=8941664
goto N
O:bJ=int32(*_u16(a,uint32(b)+280))
*_i32(a,uint32(b)+240)=int32(uint32(bJ)>>8)
*_i32(a,uint32(b)+244)=bJ&255
dm=Fn2271(m,l0,9095258,b+240)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
if dm!= -1{goto r
}
r=H
goto f
P:bI=int32(*_u16(a,uint32(b)+280))
*_i32(a,uint32(b)+224)=bI&255
*_i32(a,uint32(b)+228)=int32(uint32(bI)>>8)
dk=Fn2271(m,l0,9095229,b+224)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
if dk!= -1{goto r
}
r=H
goto f
Q:fa= *_i64(a,uint32(l8)+88)
if fa==5044031582654955712{I=8814243
goto m
}
goto R
e:e2= *_i32(a,uint32(b)+272)
Fn11415(m,e2)
a=m.M
e3=m.ExcPending
if e3!=0{goto a
}
r= -2
goto f
ar:ep= *_i32(a,uint32(b)+272)
Fn11415(m,ep)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
b4=0
aQ=b4
aR=b4
as:er= *_i32(a,uint32(l6)+4)
if uint32(er)<=uint32(aQ){goto at
}
es= *_i32(a,uint32(l6))
aS=0
aT=es+aR
au:et=int32(*_u16(a,uint32(aT)))
*_u8(a,uint32(b+1328+aS))=uint8(et)
b5=aS+1
if b5!=32{aS=b5
aT=aT+2
goto au
}
eu= *_i32(a,uint32(l0)+40)
if eu&1040!=0{goto av
}
b6=21236912
aw:aU=Fn2299(m,b+1328,b6)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
if aU==0{aQ=aQ+1
aR=aR+136
goto as
}
b7= *_i32(a,uint32(l0)+40)
if b7&1040!=0{b9=b7
ca=aU
goto t
}
*_i32(a,uint32(b))=aU
ew=Fn2271(m,l0,8635152,b)
a=m.M
ex=m.ExcPending
if ex!=0{goto a
}
if ew!= -1{goto j
}
k= -1
goto g
S:d=I
aG=ao
ax:bN=b+1328
h=ds+aG<<4
aH= *_i32(a,uint32(h))
dt=m.G0
z=dt-32
m.G0=z
switch aH-1{case 0:e=21234912
goto c
case 1:goto ay
case 2:goto az
case 3:goto aA
case 4:goto aB
case 5:goto aC
case 6:goto aD
case 7:goto aE
case 8:goto aF
case 9:goto aG
case 10:goto aH
case 11:goto aI
case 12:goto aJ
case 13:goto aK
case 14:goto aL
case 15:goto aM
case 16:goto aN
case 17:goto aO
case 18:goto aP
default:}
if aH== -2147483648{goto aQ
}
*_i32(a,uint32(z))=aH
du=Fn11088(m,bN,64,8433093,z)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
aR:m.G0=z+32
bO= *_i32(a,uint32(h)+4)
switch bO-1{case 0,70:c=d
goto b
case 1:goto aS
case 2:goto aT
case 3:goto aU
case 4:goto aV
default:goto e
case 18:goto aW
case 29,30:goto aX
case 63:goto aY
}
aZ:ek= *_i32(a,uint32(l0)+40)
aP=c
b3=ek
goto T
c:dw= *_i32(a,uint32(e)+4)
*_i32(a,uint32(z)+16)=dw
dx=Fn11088(m,bN,64,8635152,z+16)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
goto aR
aQ:e=21235064
goto c
aP:e=21235056
goto c
aO:e=21235048
goto c
aN:e=21235040
goto c
aM:e=21235032
goto c
aL:e=21235024
goto c
aK:e=21235016
goto c
aJ:e=21235008
goto c
aI:e=21235000
goto c
aH:e=21234992
goto c
aG:e=21234984
goto c
aF:e=21234976
goto c
aE:e=21234968
goto c
aD:e=21234960
goto c
aC:e=21234952
goto c
aB:e=21234944
goto c
aA:e=21234936
goto c
az:e=21234928
goto c
ay:e=21234920
goto c
b:b2=aG+1
if b2!=bL{d=c
aG=b2
goto ax
}
goto aZ
aY:s= *_i64(a,uint32(h)+8)
if s==0{c=d
goto b
}
if s<=999999999999999{goto a0
}
ac=b+1392
Fn2261(m,ac,s)
a=m.M
L=b+304
d8=m.G0
ad=d8-16
m.G0=ad
cG= *_i64(a,uint32(ac))
if cG<=253402318799{goto a1
}
cI=cG
a2: *_i64(a,uint32(ad))=cI
ed=Fn11088(m,L,26,9723216,ad)
a=m.M
ee=m.ExcPending
if ee!=0{goto a
}
a3:m.G0=ad+16
if L==0{goto u
}
b0=10
b1=Fn37989(m,L,b0)
a=m.M
ef=int32(*_u8(a,uint32(b1)))
if ef==b0{goto a4
}
aO=0
a5:if aO==0{goto u
}
eg=0
*_u8(a,uint32(aO))=uint8(eg)
u:eh=int32(*_u16(a,uint32(l0)+40))
if eh&1040!=0{c=d
goto b
}
*_i32(a,uint32(b)+180)=L
*_i32(a,uint32(b)+176)=b+1328
ei=Fn2271(m,l0,8623264,b+176)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
if ei== -1{goto e
}
c=d
goto b
aX:aI= *_i32(a,uint32(h)+8)
if aI<2{c=d
goto b
}
if bO==31{goto a6
}
bP=1
a7:bQ= *_i32(a,uint32(h)+12)
J=0
aJ=bQ
aK=aI-1
a8:aL=int32(*_u8(a,uint32(aJ)))
if aL==0{K=J
goto n
}
if uint32((aL-32)&255)<=94{goto a9
}
A=J
ba:bR=aJ+bP
if uint32(bQ+aI)<=uint32(bR){K=A
goto n
}
if 1023<uint32(A){K=A
goto n
}
if aK!=0{J=A
aJ=bR
aK=aK-1
goto a8
}
K=A
n:if K==1024{goto bb
}
bS=K
bc:bT=0
*_u8(a,uint32(b+304+bS))=uint8(bT)
dR=int32(*_u16(a,uint32(l0)+40))
if dR&1040==bT{goto bd
}
if d!=0{c=d
goto b
}
dV= *_i32(a,uint32(h))
if dV!=18{c=0
goto b
}
dW=Fn2299(m,b+304,21237008)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
c=dW
goto b
aV:dO=int32(*_u16(a,uint32(l0)+40))
if dO&1040!=0{c=d
goto b
}
fk= *_f64(a,uint32(h)+8)
*_f64(a,uint32(b)+136)=fk
*_i32(a,uint32(b)+128)=b+1328
dP=Fn2271(m,l0,8863096,b+128)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
if dP== -1{goto e
}
c=d
goto b
aU:dL=int32(*_u16(a,uint32(l0)+40))
if dL&1040!=0{c=d
goto b
}
fj= *_f32(a,uint32(h)+8)
*_f64(a,uint32(b)+120)=base.F64_promote_f32(fj)
*_i32(a,uint32(b)+112)=b+1328
dM=Fn2271(m,l0,8863096,b+112)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
if dM== -1{goto e
}
c=d
goto b
aW:dH=int32(*_u16(a,uint32(l0)+40))
if dH&1040!=0{c=d
goto b
}
dI= *_i32(a,uint32(h)+8)
*_i32(a,uint32(b)+100)=dI
*_i32(a,uint32(b)+96)=b+1328
dJ=Fn2271(m,l0,8447381,b+96)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
if dJ== -1{goto e
}
c=d
goto b
aT:dD=int32(*_u16(a,uint32(l0)+40))
if dD&1040!=0{c=d
goto b
}
dE= *_i32(a,uint32(h)+8)
*_i32(a,uint32(b)+84)=dE
*_i32(a,uint32(b)+80)=b+1328
dF=Fn2271(m,l0,9104785,b+80)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
if dF== -1{goto e
}
c=d
goto b
aS:dz=int32(*_u16(a,uint32(l0)+40))
if dz&1040!=0{c=d
goto b
}
dA=int32(*_i16(a,uint32(h)+8))
*_i32(a,uint32(b)+68)=dA
*_i32(a,uint32(b)+64)=b+1328
dB=Fn2271(m,l0,9021651,b- -64)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
if dB== -1{goto e
}
c=d
goto b
a6:bP=2
goto a7
a9: *_u8(a,uint32(b+304+J))=uint8(aL)
A=J+1
goto ba
bb:bS=1023
goto bc
bd:dS=int32(*_u8(a,uint32(b)+304))
if dS==0{c=d
goto b
}
*_i32(a,uint32(b)+148)=b+304
*_i32(a,uint32(b)+144)=b+1328
dT=Fn2271(m,l0,8623264,b+144)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
if dT!= -1{c=d
goto b
}
goto e
a0:Y=b+304
bU=0
Z=m.G0
w=Z+ -64
m.G0=w
fb=base.I64_div_s(s,int64(36000000000))
bV=base.I32_rem_s(base.I32_wrap_i64(fb),int32(24))
fc=base.I64_div_s(s,int64(600000000))
cF=60
fd=base.I64_rem_s(fc,cF)
fe=base.I64_div_s(s,int64(10000000))
ff=base.I64_rem_s(fe,cF)
if uint64(s-864000000000)<=18446742345709551616{goto be
}
if bV==0{ab=bU
goto bf
}
aa=bU
bg: *_i32(a,uint32(w)+32)=bV
dZ=Fn11088(m,aa+Y,64-aa,9362022,Z+-32)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
bX=dZ+aa
if 64<=uint32(bX){goto o
}
ab=bX
bf: *_u32(a,uint32(w)+16)=uint32(fd)
d1=Fn11088(m,ab+Y,64-ab,9362022,Z+-48)
a=m.M
d2=m.ExcPending
if d2!=0{goto a
}
aM=d1+ab
if 64<=uint32(aM){goto o
}
*_u32(a,uint32(w))=uint32(ff)
d3=Fn11088(m,aM+Y,64-aM,9091564,w)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
o:m.G0=w- -64
d5=int32(*_u16(a,uint32(l0)+40))
if d5&1040!=0{c=d
goto b
}
*_i32(a,uint32(b)+164)=b+304
*_i32(a,uint32(b)+160)=b+1328
d6=Fn2271(m,l0,8623264,b+160)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
if d6== -1{goto e
}
c=d
goto b
be:fg=base.I64_div_s(s,int64(864000000000))
*_u32(a,uint32(w)+48)=uint32(fg)
bW=Fn11088(m,Y,64,9510927,Z+-16)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
if uint32(bW)<64{aa=bW
goto bg
}
goto o
a1:d9=m.G0
p=d9-48
m.G0=p
cH= *_i64(a,uint32(ac))
if 18310926899920143615<=uint64(cH-67908586878892801){goto bh
}
bi: *(*int32)(unsafe.Add(a,_consts[0]))=61
aN=0
bj:if aN!=0{goto bk
}
bZ=0
bl:m.G0=p+48
if bZ!=0{goto a3
}
fi= *_i64(a,uint32(ac))
cI=fi
goto a2
bh:bY=0
Fn37816(m,p+32,p+36,bY,p+40)
a=m.M
fh=int64(*_i32(a,uint32(p)+36))
ea=Fn37813(m,cH+fh,p)
a=m.M
if bY<=ea{aN=p
goto bj
}
goto bi
bk:eb=Fn37810(m,aN,L)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
bZ=eb
goto bl
a4:aO=b1
goto a5
U:if aP==0{goto ar
}
*_i32(a,uint32(b)+48)=aP
el=Fn2271(m,l0,8609621,b+48)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
if el== -1{goto e
}
goto V
v:eA=Fn2265(m,l1,l2,l3,l4,l5,l6,8836815,l7)
a=m.M
eB=m.ExcPending
if eB!=0{goto a
}
if eA== -1{k= -1
goto g
}
cb= *_i32(a,uint32(l0)+40)
if cb&1040==0{goto bm
}
if cb&16==0{goto j
}
e0=Fn2271(m,l0,9405076,0)
a=m.M
e1=m.ExcPending
if e1!=0{goto a
}
if e0== -1{k= -1
goto g
}
goto j
t:if b9&16==0{goto v
}
*_i32(a,uint32(b)+32)=ca
ey=Fn2271(m,l0,8609621,b+32)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
if ey!= -1{goto j
}
k= -1
goto g
at:b8= *_i32(a,uint32(l0)+40)
if b8&1040==0{goto v
}
b9=b8
ca=8993386
goto t
av:b6=21236960
goto aw
bm:cc= -1
eC=Fn2271(m,l0,9165926,0)
a=m.M
eD=m.ExcPending
if eD!=0{goto a
}
if eC== -1{k=cc
goto g
}
aV= -1
eE= *_i32(a,uint32(l7)+4)
eF= *_i32(a,uint32(l7)+12)
cd=eE*eF
if uint32(cd)<2{al=aV
goto p
}
ce= *_i32(a,uint32(l7))
B=ce+cd
aW=ce
ae=0
bn:cf=int32(*_u16(a,uint32(aW)))
if cf==0{af=ae
goto w
}
aX=aW+cf
if uint32(B)<uint32(aX){af=ae
goto w
}
cg=ae+1
if uint32(aX+2)<=uint32(B){aW=aX
ae=cg
goto bn
}
af=cg
w:if af==0{al=aV
goto p
}
aY=af-1
aZ=aY*528
C=Fn11474(m,aZ+536)
a=m.M
eG=m.ExcPending
if eG!=0{goto a
}
*_i32(a,uint32(b+276))=C
if C==0{al=aV
goto p
}
a0=C+8
ch=0
if aZ!=0{goto bo
}
bp:if aY==0{a8=ch
goto x
}
eH= *_i32(a,uint32(l7))
D=0
ag=ch
j=eH
bq:a1=ag*528
q=a0+a1
if uint32(B)<uint32(j+2){goto l
}
ci=int32(*_u16(a,uint32(j)))
*_u16(a,uint32(q))=uint16(ci)
a2=a0+D*528
*_u16(a,uint32(a2))=uint16(ci)
cj=j+8
if uint32(B)<uint32(cj){goto l
}
ck= *_i32(a,uint32(j)+4)
*_i32(a,uint32(q)+4)=ck
*_i32(a,uint32(a2)+4)=ck&65535
if uint32(B)<uint32(j+16){goto l
}
cJ= *_i64(a,uint32(cj))
*_i64(a,uint32(q)+8)=cJ
*_i64(a,uint32(a2)+8)=cJ
a3=int32(*_u16(a,uint32(q)))
if uint32(a3)<=13{goto br
}
cl=255
ah=(a3-14)&65535
if uint32(cl)<=uint32(ah){goto bs
}
N=ah
bt: *_u16(a,uint32(q))=uint16(N)
cm=N<<1
if uint32(B)<uint32(j+cm+16){goto l
}
if ah==0{goto y
}
cn=N&3
co=0
if 4<=uint32(ah){goto bu
}
cq=co
bv:cr=cq<<1
a5=C+24+(a1+cr)
a6=cr+j+16
cs=cn
bw:eN=int32(*_u16(a,uint32(a6)))
*_u16(a,uint32(a5))=uint16(eN)
ct=2
cu=cs-1
if cu!=0{a5=a5+ct
a6=a6+ct
cs=cu
goto bw
}
y:eO=0
*_u16(a,uint32(q+cm)+16)=uint16(eO)
cv=D+1
cw=cv
cx=cv
a7=D
bx:if uint32(cx)<uint32(aY){D=cw
ag=a7
j=j+a3
goto bq
}
a8=a7
x: *_i32(a,uint32(C))=a8
al=0
p:if al== -1{k=cc
goto g
}
a9= *_i32(a,uint32(b)+276)
eQ= *_i32(a,uint32(a9))
if uint32(eQ)<2{cD=a9
goto by
}
ba=1
am=a9+552
bz:bb=b+304
bc=0
bd=int32(*_u16(a,uint32(am-16)))
if bd==bc{bf=bc
goto z
}
an=bc
be=am
bA:cy=int32(*_u16(a,uint32(be)))
if cy==0{bf=an
goto z
}
*_u8(a,uint32(an+bb))=uint8(cy)
cz=an+1
if bd!=cz{an=cz
be=be+2
goto bA
}
bf=bd
z:eR=0
*_u8(a,uint32(bf+bb))=uint8(eR)
eS= *_i32(a,uint32(b)+276)
eT= *_i32(a,uint32(eS))
*_i32(a,uint32(b)+16)=bb
if ba==eT-1{goto bB
}
cA=9716809
bC: *_i32(a,uint32(b)+20)=cA
eU=Fn2271(m,l0,8606821,b+16)
a=m.M
eV=m.ExcPending
if eV!=0{goto a
}
if eU== -1{goto bD
}
cB=ba+1
cC= *_i32(a,uint32(b)+276)
eW= *_i32(a,uint32(cC))
if uint32(cB)<uint32(eW){ba=cB
am=am+528
goto bz
}
cD=cC
by:Fn11415(m,cD)
a=m.M
eZ=m.ExcPending
if eZ!=0{goto a
}
goto j
bo:base.MemoryFill(m,a0,int32(0),aZ)
goto bp
bE:eP=0
*_u16(a,uint32(q))=uint16(eP)
a8=ag
goto x
l:goto bE
br:eI=0
*_u16(a,uint32(q))=uint16(eI)
cw=D
cx=D
a7=ag
goto bx
bs:N=cl
goto bt
bu:ai=0
cp=co
bF:aj=ai+(C+a1)
ak=ai+j
eJ=int32(*_u16(a,uint32(ak+16)))
*_u16(a,uint32(aj+24))=uint16(eJ)
eK=int32(*_u16(a,uint32(ak+18)))
*_u16(a,uint32(aj+26))=uint16(eK)
eL=int32(*_u16(a,uint32(ak+20)))
*_u16(a,uint32(aj+28))=uint16(eL)
eM=int32(*_u16(a,uint32(ak+22)))
*_u16(a,uint32(aj+30))=uint16(eM)
a4=cp+4
if N&252!=a4{ai=ai+8
cp=a4
goto bF
}
if cn==0{goto y
}
cq=a4
goto bv
bD:eX= *_i32(a,uint32(b)+276)
Fn11415(m,eX)
a=m.M
eY=m.ExcPending
if eY!=0{goto a
}
k= -1
goto g
bB:cA=9165802
goto bC
}
func Fn4385(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var bW,bX,bY,bZ,b0,b1,b2,b3,b4,b5,V,b6,b7,b8,b9,ca int32
var cb,ao,cc,cd,ce,cf,cg,ch,ci,cj,ck,cl,cm,cn,co,cp int32
var cq,cr,cs,ct,cu,ap,cv,cw,aq,cx,ar,C,cy,as,at,cz int32
var au,cA,n,cB,X,cC,cD,cE,cF,cG,av,cH,cI,aw,cJ,D int32
var cK,ax,ay,cL,az,cM,o,cN,Y,cO,cP,cQ,cR,cS,aA,cT int32
var cU,aB,cV,E,cW,aC,aD,cX,aE,cY,p,cZ,Z,c0,c1,c2 int32
var c3,c4,aF,c5,c6,aG,c7,F,c8,aH,aI,c9,aJ,da,q,db int32
var aa,dc,dd,de,df,dg,aK,dh,di,aL,dj,G,dk,aM,aN,dl int32
var aO,dm,r,dn,ab,do,dp,dq,dr,ds,aP,dt,du,aQ,dv,H int32
var dw,aR,aS,dx,aT,dy,s,dz,ac,dA,dB,dC,dD,dE,aU,dF int32
var dG,aV,dH,I,dI,aW,aX,dJ,aY,dK,t,dL,ad,dM,dN,dO int32
var dP,dQ,aZ,dR,dS,a0,dT,J,dU,a1,a2,dV,a3,dW,u,dX int32
var ae,dY,dZ,d0,d1,d2,a4,d3,d4,a5,d5,K,d6,a6,a7,d7 int32
var a8,d8,v,d9,af,ea,eb,ec,ed,ee,a9,ef,eg,ba,eh,L int32
var ei,bb,bc,ej,bd,ek,w,el,ag,em,en,eo,ep,eq,be,er int32
var es,bf,et,N,eu,bg,bh,ev,bi,ew,x,ex,ah,ey,ez,eA int32
var eB,eC,bj,eD,eE,bk,eF,O,eG,bl,bm,eH,bn,eI,y,eJ int32
var ai,eK,eL,eM,eN,eO,bo,eP,eQ,bp,eR,P,eS,bq,br,eT int32
var bs,eU,z,eV,aj,eW,eX,eY,eZ,e0,bt,e1,e2,bu,e3,Q int32
var e4,bv,bw,e5,bx,e6,i,e7,ak,e8,e9,fa,fb,fc,by,fd int32
var fe,bz,ff,R,fg,bA,bB,fh,bC,fi,j,fj,al,fk,fl,fm int32
var fn,fo,bD,fp,fq,bE,fr,S,fs,bF,bG,ft,bH,fu,k,fv int32
var am,bI,fw,fx,fy,T,fz,A,fA,fB,fC,fD,fE,fF,l,fG int32
var fH,fI,fJ,fK,B,fL,bJ,fM,W,fN,bK,fO,fP,bL,fQ,fR int32
var bM,fS,fT,bN,fU,fV,fW,fX,fY,fZ,f0,f1,f2,bO,f3,bP int32
var f4,bQ,an,f5,bR,f6,f7,f8,bS,bT,bU,U,bV,f9 int32
var b,c,d,e,f,g,h,ga,gb,gc,gd,ge,gf,gg,gh int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=ca,cd,cf,ch,cj,cl,cn,cp,cr,cC,cO,c0,dc,do,dA,dM
_,_,_,_,_,_,_,_,_,_,_,_,_=dY,ea,em,ey,eK,eW,e8,fk,fV,fX,fY,fZ,f0
bW=m.G0
bX=m.G4
if bW-bX<65536{goto d
}
bY=m.G0
m.G0=bY-32
Fn13406(m,22470608,l1,l0)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[1]))=3220
Fn4386(m)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
b1=int32(*(*uint8)(unsafe.Add(a,_consts[2])))
if b1==1{goto e
}
f: *(*int32)(unsafe.Add(a,_consts[3]))=3221
g:b3=int32(*(*uint8)(unsafe.Add(a,_consts[4])))
if b3==1{goto h
}
i:b5=m.G0
V=b5-16
m.G0=V
b6=int32(*(*uint8)(unsafe.Add(a,_consts[5])))
if b6==0{goto j
}
k: *_i32(a,uint32(V)+8)=10
*_i64(a,uint32(V))=38654705670
ca=Fn11088(m,27983600,256,9095149,V)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
m.G0=V+16
ao=Fn11939(m,9248039,20,27983600,5,l1)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
cd=Fn11936(m,9231956,13,0,1,l1)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
cf=Fn11936(m,9229881,13,1,1,l1)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
ch=Fn11936(m,9301840,13,2,1,l1)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
cj=Fn11936(m,9312390,12,3,1,l1)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
cl=Fn11936(m,9301903,20,4,1,l1)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
cn=Fn11936(m,9301882,20,5,1,l1)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
cp=Fn11936(m,9301924,20,6,1,l1)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
cr=Fn11936(m,9301945,19,7,1,l1)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
ct= *(*int32)(unsafe.Add(a,_consts[6]))
cu=Fn13251(m,ct,8855628,17)
a=m.M
ap= *_i32(a,uint32(cu))
cv= *(*int32)(unsafe.Add(a,_consts[7]))
cw= *_i32(a,uint32(cv)+336)
aq=2
cx=int32(*_u8(a,uint32(ap)))
ar=0
C=Fn11708(m,ap+32,cw,aq,base.B2i32(cx!=aq),ar,ar)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
as= *(*int32)(unsafe.Add(a,_consts[7]))
at= *_i32(a,uint32(as)+380)
*_i32(a,uint32(C)+40)=at
cz= *_i32(a,uint32(at)+4)
if cz&64!=0{goto l
}
au=262
m: *_i32(a,uint32(C)+48)=au
cA= *_i32(a,uint32(as)+340)
*_i32(a,uint32(C)+32)=cA
n=Fn11413(m,80)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
*_i32(a,uint32(n)+16)=54
*_i64(a,uint32(n)+8)=0
*_i64(a,uint32(n))=644245094401
X=0
*_u8(a,uint32(n)+74)=uint8(X)
b= *(*int64)(unsafe.Add(a,_consts[8]))
*_i64(a,uint32(n)+66)=b
c= *(*int64)(unsafe.Add(a,_consts[9]))
*_i64(a,uint32(n)+60)=c
d= *(*int64)(unsafe.Add(a,_consts[10]))
*_i64(a,uint32(n)+52)=d
e= *(*int64)(unsafe.Add(a,_consts[11]))
*_i64(a,uint32(n)+44)=e
f= *(*int64)(unsafe.Add(a,_consts[12]))
*_i64(a,uint32(n)+36)=f
g= *(*int64)(unsafe.Add(a,_consts[13]))
*_i64(a,uint32(n)+28)=g
h= *(*int64)(unsafe.Add(a,_consts[14]))
*_i64(a,uint32(n)+20)=h
*_i32(a,uint32(C)+72)=262
*_i32(a,uint32(C)+64)=n
cC=28094520
cD= *(*int32)(unsafe.Add(a,_consts[7]))
cE= *_i32(a,uint32(cD)+112)
*_i32(a,uint32(C)+56)=cE
cF= *(*int32)(unsafe.Add(a,_consts[6]))
cG=Fn13251(m,cF,8861428,7)
a=m.M
av= *_i32(a,uint32(cG))
cH= *(*int32)(unsafe.Add(a,_consts[7]))
cI= *_i32(a,uint32(cH)+336)
aw=2
cJ=int32(*_u8(a,uint32(av)))
D=Fn11708(m,av+32,cI,aw,base.B2i32(cJ!=aw),X,X)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
ax= *(*int32)(unsafe.Add(a,_consts[7]))
ay= *_i32(a,uint32(ax)+380)
*_i32(a,uint32(D)+40)=ay
cL= *_i32(a,uint32(ay)+4)
if cL&64!=0{goto n
}
az=262
o: *_i32(a,uint32(D)+48)=az
cM= *_i32(a,uint32(ax)+340)
*_i32(a,uint32(D)+32)=cM
o=Fn11413(m,80)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
*_i32(a,uint32(o)+16)=54
*_i64(a,uint32(o)+8)=0
*_i64(a,uint32(o))=644245094401
Y=0
*_u8(a,uint32(o)+74)=uint8(Y)
*_i64(a,uint32(o)+66)=b
*_i64(a,uint32(o)+60)=c
*_i64(a,uint32(o)+52)=d
*_i64(a,uint32(o)+44)=e
*_i64(a,uint32(o)+36)=f
*_i64(a,uint32(o)+28)=g
*_i64(a,uint32(o)+20)=h
*_i32(a,uint32(D)+72)=262
*_i32(a,uint32(D)+64)=o
cO=28094520
cP= *(*int32)(unsafe.Add(a,_consts[7]))
cQ= *_i32(a,uint32(cP)+112)
*_i32(a,uint32(D)+56)=cQ
cR= *(*int32)(unsafe.Add(a,_consts[6]))
cS=Fn13251(m,cR,8817729,8)
a=m.M
aA= *_i32(a,uint32(cS))
cT= *(*int32)(unsafe.Add(a,_consts[7]))
cU= *_i32(a,uint32(cT)+336)
aB=2
cV=int32(*_u8(a,uint32(aA)))
E=Fn11708(m,aA+32,cU,aB,base.B2i32(cV!=aB),Y,Y)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
aC= *(*int32)(unsafe.Add(a,_consts[7]))
aD= *_i32(a,uint32(aC)+380)
*_i32(a,uint32(E)+40)=aD
cX= *_i32(a,uint32(aD)+4)
if cX&64!=0{goto p
}
aE=262
q: *_i32(a,uint32(E)+48)=aE
cY= *_i32(a,uint32(aC)+340)
*_i32(a,uint32(E)+32)=cY
p=Fn11413(m,80)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
*_i32(a,uint32(p)+16)=54
*_i64(a,uint32(p)+8)=0
*_i64(a,uint32(p))=644245094401
Z=0
*_u8(a,uint32(p)+74)=uint8(Z)
*_i64(a,uint32(p)+66)=b
*_i64(a,uint32(p)+60)=c
*_i64(a,uint32(p)+52)=d
*_i64(a,uint32(p)+44)=e
*_i64(a,uint32(p)+36)=f
*_i64(a,uint32(p)+28)=g
*_i64(a,uint32(p)+20)=h
*_i32(a,uint32(E)+72)=262
*_i32(a,uint32(E)+64)=p
c0=28094520
c1= *(*int32)(unsafe.Add(a,_consts[7]))
c2= *_i32(a,uint32(c1)+112)
*_i32(a,uint32(E)+56)=c2
c3= *(*int32)(unsafe.Add(a,_consts[6]))
c4=Fn13251(m,c3,8995371,15)
a=m.M
aF= *_i32(a,uint32(c4))
c5= *(*int32)(unsafe.Add(a,_consts[7]))
c6= *_i32(a,uint32(c5)+336)
aG=2
c7=int32(*_u8(a,uint32(aF)))
F=Fn11708(m,aF+32,c6,aG,base.B2i32(c7!=aG),Z,Z)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
aH= *(*int32)(unsafe.Add(a,_consts[7]))
aI= *_i32(a,uint32(aH)+380)
*_i32(a,uint32(F)+40)=aI
c9= *_i32(a,uint32(aI)+4)
if c9&64!=0{goto r
}
aJ=262
s: *_i32(a,uint32(F)+48)=aJ
da= *_i32(a,uint32(aH)+340)
*_i32(a,uint32(F)+32)=da
q=Fn11413(m,80)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
*_i32(a,uint32(q)+16)=54
*_i64(a,uint32(q)+8)=0
*_i64(a,uint32(q))=644245094401
aa=0
*_u8(a,uint32(q)+74)=uint8(aa)
*_i64(a,uint32(q)+66)=b
*_i64(a,uint32(q)+60)=c
*_i64(a,uint32(q)+52)=d
*_i64(a,uint32(q)+44)=e
*_i64(a,uint32(q)+36)=f
*_i64(a,uint32(q)+28)=g
*_i64(a,uint32(q)+20)=h
*_i32(a,uint32(F)+72)=262
*_i32(a,uint32(F)+64)=q
dc=28094520
dd= *(*int32)(unsafe.Add(a,_consts[7]))
de= *_i32(a,uint32(dd)+112)
*_i32(a,uint32(F)+56)=de
df= *(*int32)(unsafe.Add(a,_consts[6]))
dg=Fn13251(m,df,8995341,16)
a=m.M
aK= *_i32(a,uint32(dg))
dh= *(*int32)(unsafe.Add(a,_consts[7]))
di= *_i32(a,uint32(dh)+336)
aL=2
dj=int32(*_u8(a,uint32(aK)))
G=Fn11708(m,aK+32,di,aL,base.B2i32(dj!=aL),aa,aa)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
aM= *(*int32)(unsafe.Add(a,_consts[7]))
aN= *_i32(a,uint32(aM)+380)
*_i32(a,uint32(G)+40)=aN
dl= *_i32(a,uint32(aN)+4)
if dl&64!=0{goto t
}
aO=262
u: *_i32(a,uint32(G)+48)=aO
dm= *_i32(a,uint32(aM)+340)
*_i32(a,uint32(G)+32)=dm
r=Fn11413(m,80)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
*_i32(a,uint32(r)+16)=54
*_i64(a,uint32(r)+8)=0
*_i64(a,uint32(r))=644245094401
ab=0
*_u8(a,uint32(r)+74)=uint8(ab)
*_i64(a,uint32(r)+66)=b
*_i64(a,uint32(r)+60)=c
*_i64(a,uint32(r)+52)=d
*_i64(a,uint32(r)+44)=e
*_i64(a,uint32(r)+36)=f
*_i64(a,uint32(r)+28)=g
*_i64(a,uint32(r)+20)=h
*_i32(a,uint32(G)+72)=262
*_i32(a,uint32(G)+64)=r
do=28094520
dp= *(*int32)(unsafe.Add(a,_consts[7]))
dq= *_i32(a,uint32(dp)+112)
*_i32(a,uint32(G)+56)=dq
dr= *(*int32)(unsafe.Add(a,_consts[6]))
ds=Fn13251(m,dr,8811564,24)
a=m.M
aP= *_i32(a,uint32(ds))
dt= *(*int32)(unsafe.Add(a,_consts[7]))
du= *_i32(a,uint32(dt)+336)
aQ=2
dv=int32(*_u8(a,uint32(aP)))
H=Fn11708(m,aP+32,du,aQ,base.B2i32(dv!=aQ),ab,ab)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
aR= *(*int32)(unsafe.Add(a,_consts[7]))
aS= *_i32(a,uint32(aR)+380)
*_i32(a,uint32(H)+40)=aS
dx= *_i32(a,uint32(aS)+4)
if dx&64!=0{goto v
}
aT=262
w: *_i32(a,uint32(H)+48)=aT
dy= *_i32(a,uint32(aR)+340)
*_i32(a,uint32(H)+32)=dy
s=Fn11413(m,80)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
*_i32(a,uint32(s)+16)=54
*_i64(a,uint32(s)+8)=0
*_i64(a,uint32(s))=644245094401
ac=0
*_u8(a,uint32(s)+74)=uint8(ac)
*_i64(a,uint32(s)+66)=b
*_i64(a,uint32(s)+60)=c
*_i64(a,uint32(s)+52)=d
*_i64(a,uint32(s)+44)=e
*_i64(a,uint32(s)+36)=f
*_i64(a,uint32(s)+28)=g
*_i64(a,uint32(s)+20)=h
*_i32(a,uint32(H)+72)=262
*_i32(a,uint32(H)+64)=s
dA=28094520
dB= *(*int32)(unsafe.Add(a,_consts[7]))
dC= *_i32(a,uint32(dB)+112)
*_i32(a,uint32(H)+56)=dC
dD= *(*int32)(unsafe.Add(a,_consts[6]))
dE=Fn13251(m,dD,8501278,8)
a=m.M
aU= *_i32(a,uint32(dE))
dF= *(*int32)(unsafe.Add(a,_consts[7]))
dG= *_i32(a,uint32(dF)+336)
aV=2
dH=int32(*_u8(a,uint32(aU)))
I=Fn11708(m,aU+32,dG,aV,base.B2i32(dH!=aV),ac,ac)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
aW= *(*int32)(unsafe.Add(a,_consts[7]))
aX= *_i32(a,uint32(aW)+380)
*_i32(a,uint32(I)+40)=aX
dJ= *_i32(a,uint32(aX)+4)
if dJ&64!=0{goto x
}
aY=262
y: *_i32(a,uint32(I)+48)=aY
dK= *_i32(a,uint32(aW)+340)
*_i32(a,uint32(I)+32)=dK
t=Fn11413(m,80)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
*_i32(a,uint32(t)+16)=54
*_i64(a,uint32(t)+8)=0
*_i64(a,uint32(t))=644245094401
ad=0
*_u8(a,uint32(t)+74)=uint8(ad)
*_i64(a,uint32(t)+66)=b
*_i64(a,uint32(t)+60)=c
*_i64(a,uint32(t)+52)=d
*_i64(a,uint32(t)+44)=e
*_i64(a,uint32(t)+36)=f
*_i64(a,uint32(t)+28)=g
*_i64(a,uint32(t)+20)=h
*_i32(a,uint32(I)+72)=262
*_i32(a,uint32(I)+64)=t
dM=28094520
dN= *(*int32)(unsafe.Add(a,_consts[7]))
dO= *_i32(a,uint32(dN)+112)
*_i32(a,uint32(I)+56)=dO
dP= *(*int32)(unsafe.Add(a,_consts[6]))
dQ=Fn13251(m,dP,8832839,13)
a=m.M
aZ= *_i32(a,uint32(dQ))
dR= *(*int32)(unsafe.Add(a,_consts[7]))
dS= *_i32(a,uint32(dR)+336)
a0=2
dT=int32(*_u8(a,uint32(aZ)))
J=Fn11708(m,aZ+32,dS,a0,base.B2i32(dT!=a0),ad,ad)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
a1= *(*int32)(unsafe.Add(a,_consts[7]))
a2= *_i32(a,uint32(a1)+380)
*_i32(a,uint32(J)+40)=a2
dV= *_i32(a,uint32(a2)+4)
if dV&64!=0{goto z
}
a3=262
A: *_i32(a,uint32(J)+48)=a3
dW= *_i32(a,uint32(a1)+340)
*_i32(a,uint32(J)+32)=dW
u=Fn11413(m,80)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
*_i32(a,uint32(u)+16)=54
*_i64(a,uint32(u)+8)=0
*_i64(a,uint32(u))=644245094401
ae=0
*_u8(a,uint32(u)+74)=uint8(ae)
*_i64(a,uint32(u)+66)=b
*_i64(a,uint32(u)+60)=c
*_i64(a,uint32(u)+52)=d
*_i64(a,uint32(u)+44)=e
*_i64(a,uint32(u)+36)=f
*_i64(a,uint32(u)+28)=g
*_i64(a,uint32(u)+20)=h
*_i32(a,uint32(J)+72)=262
*_i32(a,uint32(J)+64)=u
dY=28094520
dZ= *(*int32)(unsafe.Add(a,_consts[7]))
d0= *_i32(a,uint32(dZ)+112)
*_i32(a,uint32(J)+56)=d0
d1= *(*int32)(unsafe.Add(a,_consts[6]))
d2=Fn13251(m,d1,8833342,14)
a=m.M
a4= *_i32(a,uint32(d2))
d3= *(*int32)(unsafe.Add(a,_consts[7]))
d4= *_i32(a,uint32(d3)+336)
a5=2
d5=int32(*_u8(a,uint32(a4)))
K=Fn11708(m,a4+32,d4,a5,base.B2i32(d5!=a5),ae,ae)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
a6= *(*int32)(unsafe.Add(a,_consts[7]))
a7= *_i32(a,uint32(a6)+380)
*_i32(a,uint32(K)+40)=a7
d7= *_i32(a,uint32(a7)+4)
if d7&64!=0{goto B
}
a8=262
C: *_i32(a,uint32(K)+48)=a8
d8= *_i32(a,uint32(a6)+340)
*_i32(a,uint32(K)+32)=d8
v=Fn11413(m,80)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
*_i32(a,uint32(v)+16)=54
*_i64(a,uint32(v)+8)=0
*_i64(a,uint32(v))=644245094401
af=0
*_u8(a,uint32(v)+74)=uint8(af)
*_i64(a,uint32(v)+66)=b
*_i64(a,uint32(v)+60)=c
*_i64(a,uint32(v)+52)=d
*_i64(a,uint32(v)+44)=e
*_i64(a,uint32(v)+36)=f
*_i64(a,uint32(v)+28)=g
*_i64(a,uint32(v)+20)=h
*_i32(a,uint32(K)+72)=262
*_i32(a,uint32(K)+64)=v
ea=28094520
eb= *(*int32)(unsafe.Add(a,_consts[7]))
ec= *_i32(a,uint32(eb)+112)
*_i32(a,uint32(K)+56)=ec
ed= *(*int32)(unsafe.Add(a,_consts[6]))
ee=Fn13251(m,ed,8560210,18)
a=m.M
a9= *_i32(a,uint32(ee))
ef= *(*int32)(unsafe.Add(a,_consts[7]))
eg= *_i32(a,uint32(ef)+336)
ba=2
eh=int32(*_u8(a,uint32(a9)))
L=Fn11708(m,a9+32,eg,ba,base.B2i32(eh!=ba),af,af)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
bb= *(*int32)(unsafe.Add(a,_consts[7]))
bc= *_i32(a,uint32(bb)+380)
*_i32(a,uint32(L)+40)=bc
ej= *_i32(a,uint32(bc)+4)
if ej&64!=0{goto D
}
bd=262
E: *_i32(a,uint32(L)+48)=bd
ek= *_i32(a,uint32(bb)+340)
*_i32(a,uint32(L)+32)=ek
w=Fn11413(m,80)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
*_i32(a,uint32(w)+16)=54
*_i64(a,uint32(w)+8)=0
*_i64(a,uint32(w))=644245094401
ag=0
*_u8(a,uint32(w)+74)=uint8(ag)
*_i64(a,uint32(w)+66)=b
*_i64(a,uint32(w)+60)=c
*_i64(a,uint32(w)+52)=d
*_i64(a,uint32(w)+44)=e
*_i64(a,uint32(w)+36)=f
*_i64(a,uint32(w)+28)=g
*_i64(a,uint32(w)+20)=h
*_i32(a,uint32(L)+72)=262
*_i32(a,uint32(L)+64)=w
em=28094520
en= *(*int32)(unsafe.Add(a,_consts[7]))
eo= *_i32(a,uint32(en)+112)
*_i32(a,uint32(L)+56)=eo
ep= *(*int32)(unsafe.Add(a,_consts[6]))
eq=Fn13251(m,ep,8577087,19)
a=m.M
be= *_i32(a,uint32(eq))
er= *(*int32)(unsafe.Add(a,_consts[7]))
es= *_i32(a,uint32(er)+336)
bf=2
et=int32(*_u8(a,uint32(be)))
N=Fn11708(m,be+32,es,bf,base.B2i32(et!=bf),ag,ag)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
bg= *(*int32)(unsafe.Add(a,_consts[7]))
bh= *_i32(a,uint32(bg)+380)
*_i32(a,uint32(N)+40)=bh
ev= *_i32(a,uint32(bh)+4)
if ev&64!=0{goto F
}
bi=262
G: *_i32(a,uint32(N)+48)=bi
ew= *_i32(a,uint32(bg)+340)
*_i32(a,uint32(N)+32)=ew
x=Fn11413(m,80)
a=m.M
ex=m.ExcPending
if ex!=0{goto a
}
*_i32(a,uint32(x)+16)=54
*_i64(a,uint32(x)+8)=0
*_i64(a,uint32(x))=644245094401
ah=0
*_u8(a,uint32(x)+74)=uint8(ah)
*_i64(a,uint32(x)+66)=b
*_i64(a,uint32(x)+60)=c
*_i64(a,uint32(x)+52)=d
*_i64(a,uint32(x)+44)=e
*_i64(a,uint32(x)+36)=f
*_i64(a,uint32(x)+28)=g
*_i64(a,uint32(x)+20)=h
*_i32(a,uint32(N)+72)=262
*_i32(a,uint32(N)+64)=x
ey=28094520
ez= *(*int32)(unsafe.Add(a,_consts[7]))
eA= *_i32(a,uint32(ez)+112)
*_i32(a,uint32(N)+56)=eA
eB= *(*int32)(unsafe.Add(a,_consts[6]))
eC=Fn13251(m,eB,8499334,19)
a=m.M
bj= *_i32(a,uint32(eC))
eD= *(*int32)(unsafe.Add(a,_consts[7]))
eE= *_i32(a,uint32(eD)+336)
bk=2
eF=int32(*_u8(a,uint32(bj)))
O=Fn11708(m,bj+32,eE,bk,base.B2i32(eF!=bk),ah,ah)
a=m.M
eG=m.ExcPending
if eG!=0{goto a
}
bl= *(*int32)(unsafe.Add(a,_consts[7]))
bm= *_i32(a,uint32(bl)+380)
*_i32(a,uint32(O)+40)=bm
eH= *_i32(a,uint32(bm)+4)
if eH&64!=0{goto H
}
bn=262
I: *_i32(a,uint32(O)+48)=bn
eI= *_i32(a,uint32(bl)+340)
*_i32(a,uint32(O)+32)=eI
y=Fn11413(m,80)
a=m.M
eJ=m.ExcPending
if eJ!=0{goto a
}
*_i32(a,uint32(y)+16)=54
*_i64(a,uint32(y)+8)=0
*_i64(a,uint32(y))=644245094401
ai=0
*_u8(a,uint32(y)+74)=uint8(ai)
*_i64(a,uint32(y)+66)=b
*_i64(a,uint32(y)+60)=c
*_i64(a,uint32(y)+52)=d
*_i64(a,uint32(y)+44)=e
*_i64(a,uint32(y)+36)=f
*_i64(a,uint32(y)+28)=g
*_i64(a,uint32(y)+20)=h
*_i32(a,uint32(O)+72)=262
*_i32(a,uint32(O)+64)=y
eK=28094520
eL= *(*int32)(unsafe.Add(a,_consts[7]))
eM= *_i32(a,uint32(eL)+112)
*_i32(a,uint32(O)+56)=eM
eN= *(*int32)(unsafe.Add(a,_consts[6]))
eO=Fn13251(m,eN,8577064,22)
a=m.M
bo= *_i32(a,uint32(eO))
eP= *(*int32)(unsafe.Add(a,_consts[7]))
eQ= *_i32(a,uint32(eP)+336)
bp=2
eR=int32(*_u8(a,uint32(bo)))
P=Fn11708(m,bo+32,eQ,bp,base.B2i32(eR!=bp),ai,ai)
a=m.M
eS=m.ExcPending
if eS!=0{goto a
}
bq= *(*int32)(unsafe.Add(a,_consts[7]))
br= *_i32(a,uint32(bq)+380)
*_i32(a,uint32(P)+40)=br
eT= *_i32(a,uint32(br)+4)
if eT&64!=0{goto J
}
bs=262
K: *_i32(a,uint32(P)+48)=bs
eU= *_i32(a,uint32(bq)+340)
*_i32(a,uint32(P)+32)=eU
z=Fn11413(m,80)
a=m.M
eV=m.ExcPending
if eV!=0{goto a
}
*_i32(a,uint32(z)+16)=54
*_i64(a,uint32(z)+8)=0
*_i64(a,uint32(z))=644245094401
aj=0
*_u8(a,uint32(z)+74)=uint8(aj)
*_i64(a,uint32(z)+66)=b
*_i64(a,uint32(z)+60)=c
*_i64(a,uint32(z)+52)=d
*_i64(a,uint32(z)+44)=e
*_i64(a,uint32(z)+36)=f
*_i64(a,uint32(z)+28)=g
*_i64(a,uint32(z)+20)=h
*_i32(a,uint32(P)+72)=262
*_i32(a,uint32(P)+64)=z
eW=28094520
eX= *(*int32)(unsafe.Add(a,_consts[7]))
eY= *_i32(a,uint32(eX)+112)
*_i32(a,uint32(P)+56)=eY
eZ= *(*int32)(unsafe.Add(a,_consts[6]))
e0=Fn13251(m,eZ,8560025,21)
a=m.M
bt= *_i32(a,uint32(e0))
e1= *(*int32)(unsafe.Add(a,_consts[7]))
e2= *_i32(a,uint32(e1)+336)
bu=2
e3=int32(*_u8(a,uint32(bt)))
Q=Fn11708(m,bt+32,e2,bu,base.B2i32(e3!=bu),aj,aj)
a=m.M
e4=m.ExcPending
if e4!=0{goto a
}
bv= *(*int32)(unsafe.Add(a,_consts[7]))
bw= *_i32(a,uint32(bv)+380)
*_i32(a,uint32(Q)+40)=bw
e5= *_i32(a,uint32(bw)+4)
if e5&64!=0{goto L
}
bx=262
M: *_i32(a,uint32(Q)+48)=bx
e6= *_i32(a,uint32(bv)+340)
*_i32(a,uint32(Q)+32)=e6
i=Fn11413(m,80)
a=m.M
e7=m.ExcPending
if e7!=0{goto a
}
*_i32(a,uint32(i)+16)=54
*_i64(a,uint32(i)+8)=0
*_i32(a,uint32(i)+4)=150
*_i32(a,uint32(i))=1
ak=0
*_u8(a,uint32(i)+74)=uint8(ak)
*_i64(a,uint32(i)+66)=b
*_i64(a,uint32(i)+60)=c
*_i64(a,uint32(i)+52)=d
*_i64(a,uint32(i)+44)=e
*_i64(a,uint32(i)+36)=f
*_i64(a,uint32(i)+28)=g
*_i64(a,uint32(i)+20)=h
*_i32(a,uint32(Q)+72)=262
*_i32(a,uint32(Q)+64)=i
e8=28094520
e9= *(*int32)(unsafe.Add(a,_consts[7]))
fa= *_i32(a,uint32(e9)+112)
*_i32(a,uint32(Q)+56)=fa
fb= *(*int32)(unsafe.Add(a,_consts[6]))
fc=Fn13251(m,fb,8560003,21)
a=m.M
by= *_i32(a,uint32(fc))
fd= *(*int32)(unsafe.Add(a,_consts[7]))
fe= *_i32(a,uint32(fd)+336)
bz=2
ff=int32(*_u8(a,uint32(by)))
R=Fn11708(m,by+32,fe,bz,base.B2i32(ff!=bz),ak,ak)
a=m.M
fg=m.ExcPending
if fg!=0{goto a
}
bA= *(*int32)(unsafe.Add(a,_consts[7]))
bB= *_i32(a,uint32(bA)+380)
*_i32(a,uint32(R)+40)=bB
fh= *_i32(a,uint32(bB)+4)
if fh&64!=0{goto N
}
bC=262
O: *_i32(a,uint32(R)+48)=bC
fi= *_i32(a,uint32(bA)+340)
*_i32(a,uint32(R)+32)=fi
j=Fn11413(m,80)
a=m.M
fj=m.ExcPending
if fj!=0{goto a
}
*_i32(a,uint32(j)+16)=54
*_i64(a,uint32(j)+8)=0
*_i32(a,uint32(j)+4)=150
*_i32(a,uint32(j))=1
al=0
*_u8(a,uint32(j)+74)=uint8(al)
*_i64(a,uint32(j)+66)=b
*_i64(a,uint32(j)+60)=c
*_i64(a,uint32(j)+52)=d
*_i64(a,uint32(j)+44)=e
*_i64(a,uint32(j)+36)=f
*_i64(a,uint32(j)+28)=g
*_i64(a,uint32(j)+20)=h
*_i32(a,uint32(R)+72)=262
*_i32(a,uint32(R)+64)=j
fk=28094520
fl= *(*int32)(unsafe.Add(a,_consts[7]))
fm= *_i32(a,uint32(fl)+112)
*_i32(a,uint32(R)+56)=fm
fn= *(*int32)(unsafe.Add(a,_consts[6]))
fo=Fn13251(m,fn,8561230,20)
a=m.M
bD= *_i32(a,uint32(fo))
fp= *(*int32)(unsafe.Add(a,_consts[7]))
fq= *_i32(a,uint32(fp)+336)
bE=2
fr=int32(*_u8(a,uint32(bD)))
S=Fn11708(m,bD+32,fq,bE,base.B2i32(fr!=bE),al,al)
a=m.M
fs=m.ExcPending
if fs!=0{goto a
}
bF= *(*int32)(unsafe.Add(a,_consts[7]))
bG= *_i32(a,uint32(bF)+380)
*_i32(a,uint32(S)+40)=bG
ft= *_i32(a,uint32(bG)+4)
if ft&64!=0{goto P
}
bH=262
Q: *_i32(a,uint32(S)+48)=bH
fu= *_i32(a,uint32(bF)+340)
*_i32(a,uint32(S)+32)=fu
k=Fn11413(m,80)
a=m.M
fv=m.ExcPending
if fv!=0{goto a
}
*_i32(a,uint32(k)+16)=54
*_i64(a,uint32(k)+8)=0
*_i32(a,uint32(k)+4)=150
*_i32(a,uint32(k))=1
am=0
*_u8(a,uint32(k)+74)=uint8(am)
*_i64(a,uint32(k)+66)=b
*_i64(a,uint32(k)+60)=c
*_i64(a,uint32(k)+52)=d
*_i64(a,uint32(k)+44)=e
*_i64(a,uint32(k)+36)=f
*_i64(a,uint32(k)+28)=g
*_i64(a,uint32(k)+20)=h
*_i32(a,uint32(S)+72)=262
*_i32(a,uint32(S)+64)=k
bI= *(*int32)(unsafe.Add(a,_consts[7]))
fw= *_i32(a,uint32(bI)+112)
*_i32(a,uint32(S)+56)=fw
fx= *_i32(a,uint32(bI)+336)
fy= *_i32(a,uint32(ao)+12)
T=Fn11708(m,ao+24,fx,2,base.B2i32(fy&-256!=2147483392),am,am)
a=m.M
fz=m.ExcPending
if fz!=0{goto a
}
A=Fn11413(m,24)
a=m.M
fA=m.ExcPending
if fA!=0{goto a
}
*_i32(a,uint32(A)+16)=3
*_i64(a,uint32(A)+8)=0
*_i32(a,uint32(A)+4)=150
*_i32(a,uint32(A))=1
fB=0
*_u8(a,uint32(A)+23)=uint8(fB)
fC=int32(*(*uint16)(unsafe.Add(a,_consts[15])))
*_u16(a,uint32(A)+20)=uint16(fC)
fD=int32(*(*uint8)(unsafe.Add(a,_consts[16])))
*_u8(a,uint32(A)+22)=uint8(fD)
*_i32(a,uint32(T)+48)=262
*_i32(a,uint32(T)+40)=A
fE= *(*int32)(unsafe.Add(a,_consts[7]))
fF= *_i32(a,uint32(fE)+340)
*_i32(a,uint32(T)+32)=fF
l=Fn11413(m,80)
a=m.M
fG=m.ExcPending
if fG!=0{goto a
}
*_i32(a,uint32(l)+16)=54
*_i64(a,uint32(l)+8)=0
*_i32(a,uint32(l)+4)=150
*_i32(a,uint32(l))=1
fH=0
*_u8(a,uint32(l)+74)=uint8(fH)
*_i64(a,uint32(l)+66)=b
*_i64(a,uint32(l)+60)=c
*_i64(a,uint32(l)+52)=d
*_i64(a,uint32(l)+44)=e
*_i64(a,uint32(l)+36)=f
*_i64(a,uint32(l)+28)=g
*_i64(a,uint32(l)+20)=h
*_i32(a,uint32(T)+72)=262
*_i32(a,uint32(T)+64)=l
fI= *(*int32)(unsafe.Add(a,_consts[7]))
fJ= *_i32(a,uint32(fI)+112)
*_i32(a,uint32(T)+56)=fJ
fK=m.G0
B=fK-16
m.G0=B
fL= *(*int32)(unsafe.Add(a,_consts[17]))
bJ=m.T0[fL].(func(*base.Module,int32)int32)(m,9309593)
a=m.M
fM=m.ExcPending
if fM!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[18]))=bJ
W= -1
if bJ==0{U=W
goto b
}
fN= *(*int32)(unsafe.Add(a,_consts[17]))
bK=m.T0[fN].(func(*base.Module,int32)int32)(m,9304314)
a=m.M
fO=m.ExcPending
if fO!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[19]))=bK
if bK==0{U=W
goto b
}
fP= *(*int32)(unsafe.Add(a,_consts[17]))
bL=m.T0[fP].(func(*base.Module,int32)int32)(m,9309576)
a=m.M
fQ=m.ExcPending
if fQ!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[20]))=bL
if bL==0{U=W
goto b
}
fR= *(*int32)(unsafe.Add(a,_consts[17]))
bM=m.T0[fR].(func(*base.Module,int32)int32)(m,9304297)
a=m.M
fS=m.ExcPending
if fS!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[21]))=bM
if bM==0{U=W
goto b
}
fT= *(*int32)(unsafe.Add(a,_consts[17]))
bN=m.T0[fT].(func(*base.Module,int32)int32)(m,9370927)
a=m.M
fU=m.ExcPending
if fU!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[22]))=bN
if bN==0{U=W
goto b
}
fV=27831404
fW= *(*int32)(unsafe.Add(a,_consts[23]))
*(*int32)(unsafe.Add(a,_consts[24]))=fW
fX=27831396
ga= *(*int64)(unsafe.Add(a,_consts[25]))
*(*int64)(unsafe.Add(a,_consts[26]))=ga
fY=27831388
gb= *(*int64)(unsafe.Add(a,_consts[27]))
*(*int64)(unsafe.Add(a,_consts[28]))=gb
fZ=27831380
gc= *(*int64)(unsafe.Add(a,_consts[29]))
*(*int64)(unsafe.Add(a,_consts[30]))=gc
f0=27831372
gd= *(*int64)(unsafe.Add(a,_consts[31]))
*(*int64)(unsafe.Add(a,_consts[32]))=gd
ge= *(*int64)(unsafe.Add(a,_consts[33]))
*(*int64)(unsafe.Add(a,_consts[31]))=ge
gf= *(*int64)(unsafe.Add(a,_consts[34]))
*(*int64)(unsafe.Add(a,_consts[29]))=gf
gg= *(*int64)(unsafe.Add(a,_consts[35]))
*(*int64)(unsafe.Add(a,_consts[27]))=gg
gh= *(*int64)(unsafe.Add(a,_consts[36]))
*(*int64)(unsafe.Add(a,_consts[25]))=gh
f1= *(*int32)(unsafe.Add(a,_consts[37]))
*(*int32)(unsafe.Add(a,_consts[23]))=f1
f2= *(*int32)(unsafe.Add(a,_consts[38]))
bO=Fn13251(m,f2,8855709,20)
a=m.M
if bO==0{goto R
}
f3= *_i32(a,uint32(bO))
bP= *_i32(a,uint32(20+f3))
f4= *(*int32)(unsafe.Add(a,_consts[39]))
if bP!=0{goto S
}
bQ=f4
T:an=bQ
U:f5= *_i32(a,uint32(an)+16)
bR=0
*_i32(a,uint32(B)+12)=bR
*_i32(a,uint32(B)+8)=bR
f6= *(*int32)(unsafe.Add(a,_consts[25]))
f7=m.T0[f6].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,an+20,f5,B+12,B+8,1)
a=m.M
f8=m.ExcPending
if f8!=0{goto a
}
if f7== -1{goto c
}
bS= *_i32(a,uint32(B)+12)
bT= *_i32(a,uint32(B)+8)
if bT==0{goto V
}
bU= *(*int32)(unsafe.Add(a,_consts[40]))
if bU!=0{goto W
}
X: *(*int32)(unsafe.Add(a,_consts[41]))=bT
*(*int32)(unsafe.Add(a,_consts[40]))=bS
c:U=0
b:m.G0=B+16
if U!= -1{goto Y
}
bV= -1
Z:f9=m.G0
m.G0=f9+32
return bV
d:base.Wasm_trap_unreachable()
for{}
a:return 0
e:b2= *(*int32)(unsafe.Add(a,_consts[42]))
if b2!=0{goto g
}
goto f
h:Fn11075(m,22467936)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
goto i
j:b7=int32(*(*uint8)(unsafe.Add(a,_consts[43])))
if b7==0{goto aa
}
ab:b9=1
*(*uint8)(unsafe.Add(a,_consts[5]))=uint8(b9)
goto k
aa:b8=1
*(*uint8)(unsafe.Add(a,_consts[43]))=uint8(b8)
goto ab
l:au=6
goto m
n:az=6
goto o
p:aE=6
goto q
r:aJ=6
goto s
t:aO=6
goto u
v:aT=6
goto w
x:aY=6
goto y
z:a3=6
goto A
B:a8=6
goto C
D:bd=6
goto E
F:bi=6
goto G
H:bn=6
goto I
J:bs=6
goto K
L:bx=6
goto M
N:bC=6
goto O
P:bH=6
goto Q
R:an=0
goto U
S:bQ=bP
goto T
V:Fn38023(m,bS)
a=m.M
goto c
W:Fn38023(m,bU)
a=m.M
goto X
Y: *(*int32)(unsafe.Add(a,_consts[44]))=3223
*(*int32)(unsafe.Add(a,_consts[45]))=3222
*(*int32)(unsafe.Add(a,_consts[46]))=3225
*(*int32)(unsafe.Add(a,_consts[47]))=3226
*(*int32)(unsafe.Add(a,_consts[48]))=3227
bV=0
goto Z
}
func Fn5196(m*base.Module,l0 int32){a:=m.M
var ag,ah,ai,aj,d,ak,al,am,an,ao,t,ap,u,aq,ar,v int32
var as,j,at,au,av,w,aw,ax,ay,az,aA,aB,x,k,y,aC int32
var l,z,A,B,aD,C,D,aE,E,aF,e,n,aG,F,G,b int32
var H,aH,I,J,g,o,K,h,L,aI,i,N,aJ,aK,O,P int32
var f,Q,aL,p,c,aM,aN,aO,aP,aQ,R,aR,S,aS,aT,T int32
var aU,q,aV,aW,aX,U,aY,aZ,V,W,a0,a1,X,r,Y,a2 int32
var s,Z,aa,ab,a3,ac,ad,a4,ae,a5,af,a6,a7,a8,a9 int32
ag=m.G0
ah=m.G4
if ag-ah<65536{goto l
}
ai=m.G0
m.G0=ai-32
aj=int32(*_u8(a,uint32(l0)+8))
switch aj-6{case 0:goto m
case 1:goto n
default:case 5:goto o
}
a:a9=m.G0
m.G0=a9+32
return
l:base.Wasm_trap_unreachable()
for{}
o:a0= *(*int32)(unsafe.Add(a,_consts[49]))
a1=int32(*_u8(a,uint32(a0)+296))
if a1==0{goto p
}
q:a4= *_i32(a,uint32(l0))
ae=Fn5218(m,a4,8)
a=m.M
a5=m.ExcPending
if a5!=0{goto b
}
if ae==0{goto a
}
af= *(*int32)(unsafe.Add(a,_consts[49]))
a6= *_i32(a,uint32(af)+320)
*_i32(a,uint32(af)+320)=a6+(ae+7)&-8
a7= *_i32(a,uint32(l0))
Fn5200(m,a7+8)
a=m.M
a8=m.ExcPending
if a8!=0{goto b
}
goto a
n:aA= *(*int32)(unsafe.Add(a,_consts[49]))
aB=int32(*_u8(a,uint32(aA)+296))
if aB==0{goto r
}
s:aE= *_i32(a,uint32(l0))
E=Fn5218(m,aE,56)
a=m.M
aF=m.ExcPending
if aF!=0{goto b
}
if E==0{goto a
}
e= *_i32(a,uint32(l0))
n= *(*int32)(unsafe.Add(a,_consts[49]))
aG= *_i32(a,uint32(n)+320)
F=aG+(E+7)&-8
*_i32(a,uint32(n)+320)=F
G= *_i32(a,uint32(e)+8)
if G&8!=0{goto g
}
b= *_i32(a,uint32(e)+20)
if b==0{goto g
}
if G&4!=0{goto t
}
I= *_i32(a,uint32(e)+12)
if uint32(b)<9{goto h
}
J=0-I
if uint32(int32(uint32(J)>>2))<=uint32(b){goto h
}
g=J
u:if uint32(b)<uint32(int32(uint32(g)>>2)){g=int32(uint32(g)>>1)
goto u
}
o=g<<2+b<<5+4
i: *_i32(a,uint32(n)+320)=F+o&-8
g:K= *_i32(a,uint32(l0))
h= *_i32(a,uint32(K)+20)
L= *_i32(a,uint32(K)+16)
aI=int32(*_u8(a,uint32(e)+8))
if aI&4!=0{goto v
}
if h==0{goto a
}
f=L
Q=h<<5
w:aL=int32(*_u8(a,uint32(f+8)))
if aL!=0{goto x
}
y:V=32
W=Q-V
if W!=0{f=f+V
Q=W
goto w
}
goto a
m:d= *_i32(a,uint32(l0))
ak= *(*int32)(unsafe.Add(a,_consts[49]))
al=int32(*_u8(a,uint32(ak)+296))
if al==1{goto z
}
u= *(*int32)(unsafe.Add(a,_consts[50]))
aq= *_i32(a,uint32(u)+152)
if uint32(aq)<=uint32(d){goto A
}
B:v=Fn5233(m,d)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
j= *_i32(a,uint32(l0))
if v!=j{goto C
}
at= *_i32(a,uint32(j)+16)
au=Fn5218(m,j,at+21)
a=m.M
av=m.ExcPending
if av!=0{goto b
}
w= *(*int32)(unsafe.Add(a,_consts[49]))
aw= *_i32(a,uint32(w)+320)
*_i32(a,uint32(w)+320)=au+aw
e:ax= *_i32(a,uint32(l0))
ay=int32(*_u8(a,uint32(ax)+4))
if ay&64==0{goto a
}
az=0
*_u8(a,uint32(l0)+9)=uint8(az)
goto a
z:am= *_i32(a,uint32(d)+16)
an=Fn5218(m,d,am+21)
a=m.M
ao=m.ExcPending
if ao==0{t= *(*int32)(unsafe.Add(a,_consts[49]))
ap= *_i32(a,uint32(t)+320)
*_i32(a,uint32(t)+320)=an+ap
goto e
}
b:return
A:ar= *_i32(a,uint32(u)+156)
if uint32(d)<uint32(ar){goto e
}
goto B
C: *_i32(a,uint32(l0))=v
goto e
r:x= *_i32(a,uint32(l0))
k= *(*int32)(unsafe.Add(a,_consts[51]))
if k==0{goto f
}
y= *_i32(a,uint32(k)+4)
if y<=0{goto f
}
aC= *_i32(a,uint32(k))
l=aC
z=y
D:A= *_i32(a,uint32(l))
B= *_i32(a,uint32(A)+12)
if uint32(x)<uint32(B){goto j
}
aD= *_i32(a,uint32(A)+4)
if uint32(B+aD)<=uint32(x){goto j
}
D=1
E:if D!=0{goto a
}
goto s
f:D=0
goto E
j:C=z-1
if C!=0{l=l+4
z=C
goto D
}
goto f
t:H=4
aH= *_i32(a,uint32(e)+12)
o=b<<(uint(H)%32)|H-aH<<2
goto i
h:o=b<<5|4-I<<2
goto i
v:if h==0{goto a
}
i=L
N=h<<4
F:aJ=int32(*_u8(a,uint32(i+8)))
if aJ!=0{goto G
}
H:O=16
P=N-O
if P!=0{i=i+O
N=P
goto F
}
goto a
G:Fn5196(m,i)
a=m.M
aK=m.ExcPending
if aK!=0{goto b
}
goto H
x:p=f+24
c= *_i32(a,uint32(p))
if c==0{goto c
}
aM= *(*int32)(unsafe.Add(a,_consts[49]))
aN=int32(*_u8(a,uint32(aM)+296))
if aN==1{goto I
}
S= *(*int32)(unsafe.Add(a,_consts[50]))
aS= *_i32(a,uint32(S)+152)
if uint32(aS)<=uint32(c){goto J
}
K:T=Fn5233(m,c)
a=m.M
aU=m.ExcPending
if aU!=0{goto b
}
q= *_i32(a,uint32(p))
if T!=q{goto L
}
aV= *_i32(a,uint32(q)+16)
aW=Fn5218(m,q,aV+21)
a=m.M
aX=m.ExcPending
if aX!=0{goto b
}
U= *(*int32)(unsafe.Add(a,_consts[49]))
aY= *_i32(a,uint32(U)+320)
*_i32(a,uint32(U)+320)=aW+aY
c:Fn5196(m,f)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto b
}
goto y
I:aO= *_i32(a,uint32(c)+16)
aP=Fn5218(m,c,aO+21)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto b
}
R= *(*int32)(unsafe.Add(a,_consts[49]))
aR= *_i32(a,uint32(R)+320)
*_i32(a,uint32(R)+320)=aP+aR
goto c
J:aT= *_i32(a,uint32(S)+156)
if uint32(c)<uint32(aT){goto c
}
goto K
L: *_i32(a,uint32(p))=T
goto c
p:X= *_i32(a,uint32(l0))
r= *(*int32)(unsafe.Add(a,_consts[51]))
if r==0{goto d
}
Y= *_i32(a,uint32(r)+4)
if Y<=0{goto d
}
a2= *_i32(a,uint32(r))
s=a2
Z=Y
M:aa= *_i32(a,uint32(s))
ab= *_i32(a,uint32(aa)+12)
if uint32(X)<uint32(ab){goto k
}
a3= *_i32(a,uint32(aa)+4)
if uint32(ab+a3)<=uint32(X){goto k
}
ad=1
N:if ad!=0{goto a
}
goto q
d:ad=0
goto N
k:ac=Z-1
if ac!=0{s=s+4
Z=ac
goto M
}
goto d
goto d
}
func Fn5197(m*base.Module,l0 int32){a:=m.M
var z,af,A,ag,ah,o,B,ai,p,C,D,E,aj,F,G,ak int32
var q,al,H,c,I,J,am,K,L,h,r,i,N,j,an,k int32
var ao,b,ap,f,aq,ar,as,at,s,au,O,av,aw,P,ax,t int32
var ay,az,aA,aB,u,aC,l,g,aD,aE,aF,aG,Q,aH,R,aI int32
var aJ,S,aK,v,aL,aM,aN,T,aO,d,aP,aQ,aR,aS,aT,U int32
var aU,V,aV,aW,W,aX,w,aY,aZ,a0,X,a1,a2,n,Y,x int32
var e,a3,a4,a5,a6,a7,Z,a8,aa,a9,ba,ab,bb,y,bc,bd int32
var be,ac,bf,bg,ad,bh,ae int32
z=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(l0),int64(61)))
a=m.M
if z==0{goto m
}
af= *_i32(a,uint32(z))
A=af
n:if A!=0{goto d
}
ag= *(*int32)(unsafe.Add(a,_consts[49]))
ah=int32(*_u8(a,uint32(ag)+296))
if ah==0{goto o
}
p:Fn5226(m,l0,l0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
q= *(*int32)(unsafe.Add(a,_consts[49]))
al= *_i32(a,uint32(q)+320)
H=al+56
*_i32(a,uint32(q)+320)=H
c= *_i32(a,uint32(l0)+20)
I= *_i32(a,uint32(l0)+8)
if I&8!=0{i=c
goto h
}
if c==0{goto q
}
if I&4!=0{goto r
}
K= *_i32(a,uint32(l0)+12)
if uint32(c)<9{goto i
}
L=0-K
if uint32(int32(uint32(L)>>2))<=uint32(c){goto i
}
h=L
s:if uint32(c)<uint32(int32(uint32(h)>>2)){h=int32(uint32(h)>>1)
goto s
}
r=h<<2+c<<5+4
j: *_i32(a,uint32(q)+320)=r&-8+H
i=c
h:if i==0{goto d
}
N= *_i32(a,uint32(l0)+16)
j=N
t:an=int32(*_u8(a,uint32(j)+8))
if an==0{goto k
}
k= *(*int32)(unsafe.Add(a,_consts[49]))
ao= *_i32(a,uint32(k)+320)
b= *_i32(a,uint32(j))
ap= *_i32(a,uint32(b)+24)
*_i32(a,uint32(k)+320)=ao+ap*24+32
f= *_i32(a,uint32(b))
aq=int32(*_u8(a,uint32(k)+296))
if aq==1{goto u
}
O= *(*int32)(unsafe.Add(a,_consts[50]))
av= *_i32(a,uint32(O)+152)
if uint32(av)<=uint32(f){goto v
}
w:P=Fn5233(m,f)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
t= *_i32(a,uint32(b))
if P!=t{goto x
}
az= *_i32(a,uint32(t)+16)
aA=Fn5218(m,t,az+21)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
u= *(*int32)(unsafe.Add(a,_consts[49]))
aC= *_i32(a,uint32(u)+320)
*_i32(a,uint32(u)+320)=aA+aC
l=u
e:g= *_i32(a,uint32(b)+4)
aD=int32(*_u8(a,uint32(l)+296))
if aD==1{goto y
}
R= *(*int32)(unsafe.Add(a,_consts[50]))
aI= *_i32(a,uint32(R)+152)
if uint32(aI)<=uint32(g){goto z
}
A:S=Fn5233(m,g)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
v= *_i32(a,uint32(b)+4)
if S!=v{goto B
}
aL= *_i32(a,uint32(v)+16)
aM=Fn5218(m,v,aL+21)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
T= *(*int32)(unsafe.Add(a,_consts[49]))
aO= *_i32(a,uint32(T)+320)
*_i32(a,uint32(T)+320)=aM+aO
f:d= *_i32(a,uint32(b)+8)
if d==0{goto b
}
aP= *(*int32)(unsafe.Add(a,_consts[49]))
aQ=int32(*_u8(a,uint32(aP)+296))
if aQ==1{goto C
}
V= *(*int32)(unsafe.Add(a,_consts[50]))
aV= *_i32(a,uint32(V)+152)
if uint32(aV)<=uint32(d){goto D
}
E:W=Fn5233(m,d)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
w= *_i32(a,uint32(b)+8)
if W!=w{goto F
}
aY= *_i32(a,uint32(w)+16)
aZ=Fn5218(m,w,aY+21)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
X= *(*int32)(unsafe.Add(a,_consts[49]))
a1= *_i32(a,uint32(X)+320)
*_i32(a,uint32(X)+320)=aZ+a1
b:a2= *_i32(a,uint32(b)+24)
if a2==0{goto k
}
n=b+40
Y=0
G:x=n-8
e= *_i32(a,uint32(x))
if e==0{goto c
}
a3= *(*int32)(unsafe.Add(a,_consts[49]))
a4=int32(*_u8(a,uint32(a3)+296))
if a4==1{goto H
}
aa= *(*int32)(unsafe.Add(a,_consts[50]))
a9= *_i32(a,uint32(aa)+152)
if uint32(a9)<=uint32(e){goto I
}
J:ab=Fn5233(m,e)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
y= *_i32(a,uint32(x))
if ab!=y{goto K
}
bc= *_i32(a,uint32(y)+16)
bd=Fn5218(m,y,bc+21)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
ac= *(*int32)(unsafe.Add(a,_consts[49]))
bf= *_i32(a,uint32(ac)+320)
*_i32(a,uint32(ac)+320)=bd+bf
c:Fn5196(m,n)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
ad=Y+1
bh= *_i32(a,uint32(b)+24)
if uint32(ad)<uint32(bh){n=n+24
Y=ad
goto G
}
k:ae=j+16
if ae!=N+i<<4{j=ae
goto t
}
d:return
m:A=0
goto n
o:o= *(*int32)(unsafe.Add(a,_consts[51]))
if o==0{goto g
}
B= *_i32(a,uint32(o)+4)
if B<=0{goto g
}
ai= *_i32(a,uint32(o))
p=ai
C=B
L:D= *_i32(a,uint32(p))
E= *_i32(a,uint32(D)+12)
if uint32(l0)<uint32(E){goto l
}
aj= *_i32(a,uint32(D)+4)
if uint32(E+aj)<=uint32(l0){goto l
}
G=1
M:if G!=0{goto d
}
goto p
g:G=0
goto M
l:F=C-1
if F!=0{p=p+4
C=F
goto L
}
goto g
a:return
q:i=0
goto h
r:J=4
am= *_i32(a,uint32(l0)+12)
r=c<<(uint(J)%32)|J-am<<2
goto j
i:r=c<<5|4-K<<2
goto j
u:ar= *_i32(a,uint32(f)+16)
as=Fn5218(m,f,ar+21)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
s= *(*int32)(unsafe.Add(a,_consts[49]))
au= *_i32(a,uint32(s)+320)
*_i32(a,uint32(s)+320)=as+au
l=s
goto e
v:aw= *_i32(a,uint32(O)+156)
if uint32(f)<uint32(aw){l=k
goto e
}
goto w
x: *_i32(a,uint32(b))=P
ay= *(*int32)(unsafe.Add(a,_consts[49]))
l=ay
goto e
y:aE= *_i32(a,uint32(g)+16)
aF=Fn5218(m,g,aE+21)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
Q= *(*int32)(unsafe.Add(a,_consts[49]))
aH= *_i32(a,uint32(Q)+320)
*_i32(a,uint32(Q)+320)=aF+aH
goto f
z:aJ= *_i32(a,uint32(R)+156)
if uint32(g)<uint32(aJ){goto f
}
goto A
B: *_i32(a,uint32(b)+4)=S
goto f
C:aR= *_i32(a,uint32(d)+16)
aS=Fn5218(m,d,aR+21)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
U= *(*int32)(unsafe.Add(a,_consts[49]))
aU= *_i32(a,uint32(U)+320)
*_i32(a,uint32(U)+320)=aS+aU
goto b
D:aW= *_i32(a,uint32(V)+156)
if uint32(d)<uint32(aW){goto b
}
goto E
F: *_i32(a,uint32(b)+8)=W
goto b
H:a5= *_i32(a,uint32(e)+16)
a6=Fn5218(m,e,a5+21)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
Z= *(*int32)(unsafe.Add(a,_consts[49]))
a8= *_i32(a,uint32(Z)+320)
*_i32(a,uint32(Z)+320)=a6+a8
goto c
I:ba= *_i32(a,uint32(aa)+156)
if uint32(e)<uint32(ba){goto c
}
goto J
K: *_i32(a,uint32(x))=ab
goto c
}
func Fn5199(m*base.Module,l0 int32){a:=m.M
var bd,be,bf,e,c,bg,bh,bi,bj,bk,R,bl,S,bm,bn,T int32
var bo,t,bp,bq,br,U,bs,bt,V,bu,W,bv,bw,bx,X,by int32
var Y,Z,bz,bA,u,v,aa,bB,w,ab,ac,ad,bC,ae,af,bD int32
var ag,bE,ah,ai,bF,x,bG,aj,i,b,ak,al,bH,am,an,n int32
var y,o,bI,j,ao,bJ,z,k,bK,bL,bM,bN,bO,ap,bP,aq int32
var bQ,bR,ar,bS,A,bT,bU,bV,as,bW,bX,at,au,B,av,bY int32
var aw,ax,C,bZ,ay,az,b0,aA,b1,aB,aC,b2,b3,aD,p,b4 int32
var b5,b6,b7,aE,D,b8,b9,ca,aF,cb,aG,aH,cc,cd,E,F int32
var d,aI,f,ce,cf,cg,ch,ci,aJ,cj,aK,ck,cl,aL,cm,G int32
var cn,co,cp,aM,cq,cr,H,g,cs,ct,cu,cv,cw,aN,cx,aO int32
var cy,cz,aP,cA,I,cB,cC,cD,aQ,cE,aR,cF,aS,cG,cH,cI int32
var J,cJ,cK,cL,aT,cM,aU,cN,cO,aV,cP,cQ,cR,K,cS,aW int32
var aX,q,aY,L,cT,l,cU,cV,cW,cX,N,cY,aZ,cZ,c0,a0 int32
var c1,c2,a1,O,c3,c4,c5,c6,P,c7,r,a2,c8,a3,a4,c9 int32
var a5,Q,a6,da,s,a7,db,a8,dc,a9,dd,de,ba,df,dg,h int32
var dh,di,dj,bb,bc,dk,dl int32
bd=m.G0
be=m.G4
if bd-be<65536{goto u
}
bf=m.G0
m.G0=bf-32
e=l0+8
c= *_i32(a,uint32(l0)+8)
if c==0{goto e
}
bg= *(*int32)(unsafe.Add(a,_consts[49]))
bh=int32(*_u8(a,uint32(bg)+296))
if bh==1{goto v
}
S= *(*int32)(unsafe.Add(a,_consts[50]))
bm= *_i32(a,uint32(S)+152)
if uint32(bm)<=uint32(c){goto w
}
x:T=Fn5233(m,c)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
t= *_i32(a,uint32(e))
if T!=t{goto y
}
bp= *_i32(a,uint32(t)+16)
bq=Fn5218(m,t,bp+21)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
U= *(*int32)(unsafe.Add(a,_consts[49]))
bs= *_i32(a,uint32(U)+320)
*_i32(a,uint32(U)+320)=bq+bs
f:bt= *_i32(a,uint32(e))
if bt==c{goto e
}
V=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(e),int64(61)))
a=m.M
if V==0{goto z
}
bu= *_i32(a,uint32(V))
W=bu
A:if W!=0{goto e
}
Fn5226(m,e,c)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
e:bw= *_i32(a,uint32(l0)+12)
if bw==0{goto g
}
bx= *_i32(a,uint32(l0)+68)
X=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(bx),int64(61)))
a=m.M
if X==0{goto B
}
by= *_i32(a,uint32(X))
Y=by
C:if Y!=0{goto l
}
Z= *_i32(a,uint32(l0)+12)
if Z==0{goto g
}
bz=int32(*_u8(a,uint32(l0)+6))
if bz&64!=0{goto g
}
bA=int32(*_u8(a,uint32(Z)+18))
if bA&64!=0{goto D
}
g:u= *_i32(a,uint32(l0)+76)
if u==0{goto b
}
v= *(*int32)(unsafe.Add(a,_consts[51]))
if v==0{goto h
}
aa= *_i32(a,uint32(v)+4)
if aa<=0{goto h
}
bB= *_i32(a,uint32(v))
w=bB
ab=aa
E:ac= *_i32(a,uint32(w))
ad= *_i32(a,uint32(ac)+12)
if uint32(u)<uint32(ad){goto m
}
bC= *_i32(a,uint32(ac)+4)
if uint32(ad+bC)<=uint32(u){goto m
}
af=1
F:if af!=0{goto b
}
bD= *_i32(a,uint32(l0)+76)
ag=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(bD),int64(61)))
a=m.M
if ag==0{goto G
}
bE= *_i32(a,uint32(ag))
ah=bE
H:if ah!=0{goto b
}
ai= *_i32(a,uint32(l0)+76)
Fn5226(m,ai,ai)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
x= *(*int32)(unsafe.Add(a,_consts[49]))
bG= *_i32(a,uint32(x)+320)
aj=bG+56
*_i32(a,uint32(x)+320)=aj
i= *_i32(a,uint32(l0)+76)
b= *_i32(a,uint32(i)+20)
ak= *_i32(a,uint32(i)+8)
if ak&8!=0{o=b
goto n
}
if b==0{goto I
}
if ak&4!=0{goto J
}
am= *_i32(a,uint32(i)+12)
if uint32(b)<9{goto o
}
an=0-am
if uint32(int32(uint32(an)>>2))<=uint32(b){goto o
}
n=an
K:if uint32(b)<uint32(int32(uint32(n)>>2)){n=int32(uint32(n)>>1)
goto K
}
y=n<<2+b<<5+4
p: *_i32(a,uint32(x)+320)=aj+y&-8
o=b
n:if o==0{goto b
}
bI= *_i32(a,uint32(i)+16)
j=bI
ao=o<<5
L:bJ=int32(*_u8(a,uint32(j+8)))
if bJ!=0{goto M
}
N:at=32
au=ao-at
if au!=0{j=j+at
ao=au
goto L
}
b:B= *_i32(a,uint32(l0)+124)
if B==0{goto q
}
av= *(*int32)(unsafe.Add(a,_consts[49]))
bY= *_i32(a,uint32(av)+320)
aw= *_i32(a,uint32(l0)+116)
ax=aw<<4
*_i32(a,uint32(av)+320)=bY+ax
if aw==0{goto q
}
C=B
O:Fn5196(m,C)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
ay=C+16
if uint32(ay)<uint32(B+ax){C=ay
goto O
}
q:az= *_i32(a,uint32(l0)+68)
Fn5226(m,az,az)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
aA= *(*int32)(unsafe.Add(a,_consts[49]))
b1= *_i32(a,uint32(aA)+320)
aB= *_i32(a,uint32(l0)+64)
aC=aB*28
*_i32(a,uint32(aA)+320)=b1+(aC+4)&-8
b2=int32(*_u8(a,uint32(l0)+7))
if b2&16==0{goto i
}
b3= *_i32(a,uint32(e))
if b3!=0{goto i
}
if aB==0{goto i
}
aD= *_i32(a,uint32(l0)+68)
p=aD
P:b4=int32(*_u8(a,uint32(p+24)))
if b4==210{goto Q
}
R:aE=p+28
if uint32(aE)<uint32(aD+aC){p=aE
goto P
}
i:D= *_i32(a,uint32(l0)+104)
if D!=0{goto S
}
T:aG= *_i32(a,uint32(l0)+28)
if aG==0{goto r
}
aH= *(*int32)(unsafe.Add(a,_consts[49]))
cc= *_i32(a,uint32(aH)+320)
cd= *_i32(a,uint32(l0)+20)
E= *_i32(a,uint32(l0)+4)
F=cd+int32(uint32(E)>>14)&1+int32(uint32(E&8192)>>13)
*_i32(a,uint32(aH)+320)=cc+(F*20+4)&-8
if F==0{goto r
}
d=aG+E<<18>>31&-20
aI=F
U:f= *_i32(a,uint32(d))
if f==0{goto c
}
ce= *(*int32)(unsafe.Add(a,_consts[49]))
cf=int32(*_u8(a,uint32(ce)+296))
if cf==1{goto V
}
aK= *(*int32)(unsafe.Add(a,_consts[50]))
ck= *_i32(a,uint32(aK)+152)
if uint32(ck)<=uint32(f){goto W
}
X:aL=Fn5233(m,f)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
G= *_i32(a,uint32(d))
if aL!=G{goto Y
}
cn= *_i32(a,uint32(G)+16)
co=Fn5218(m,G,cn+21)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
aM= *(*int32)(unsafe.Add(a,_consts[49]))
cq= *_i32(a,uint32(aM)+320)
*_i32(a,uint32(aM)+320)=co+cq
c:Fn5198(m,d+4)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
H=d+16
g= *_i32(a,uint32(H))
if g==0{goto d
}
cs= *(*int32)(unsafe.Add(a,_consts[49]))
ct=int32(*_u8(a,uint32(cs)+296))
if ct==1{goto Z
}
aO= *(*int32)(unsafe.Add(a,_consts[50]))
cy= *_i32(a,uint32(aO)+152)
if uint32(cy)<=uint32(g){goto aa
}
ab:aP=Fn5233(m,g)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
I= *_i32(a,uint32(H))
if aP!=I{goto ac
}
cB= *_i32(a,uint32(I)+16)
cC=Fn5218(m,I,cB+21)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
aQ= *(*int32)(unsafe.Add(a,_consts[49]))
cE= *_i32(a,uint32(aQ)+320)
*_i32(a,uint32(aQ)+320)=cC+cE
d:aR=aI-1
if aR!=0{d=d+20
aI=aR
goto U
}
r:cF= *_i32(a,uint32(l0)+96)
if cF!=0{goto ad
}
ae:cI=int32(*(*uint8)(unsafe.Add(a,_consts[52])))
if cI!=1{goto s
}
J= *_i32(a,uint32(l0)+40)
if J==0{goto s
}
cJ= *_i32(a,uint32(J)+16)
cK=Fn5218(m,J,cJ+21)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
aT= *(*int32)(unsafe.Add(a,_consts[49]))
cM= *_i32(a,uint32(aT)+320)
*_i32(a,uint32(aT)+320)=cK+cM
s:aU= *_i32(a,uint32(l0)+32)
if aU!=0{goto af
}
ag:cO= *_i32(a,uint32(l0)+100)
if cO!=0{goto ah
}
ai:cR= *_i32(a,uint32(l0)+80)
if cR==0{goto t
}
K= *(*int32)(unsafe.Add(a,_consts[49]))
cS= *_i32(a,uint32(K)+320)
aW= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(K)+320)=cS+(aW<<2+4)&-8
if aW<=0{goto t
}
aX=0
q=aX
aY=aX
L=K
aj:cT= *_i32(a,uint32(l0)+80)
l= *_i32(a,uint32(cT+q))
cU=int32(*_u8(a,uint32(L)+296))
if cU==1{goto ak
}
aZ= *(*int32)(unsafe.Add(a,_consts[50]))
cZ= *_i32(a,uint32(aZ)+152)
if uint32(cZ)<=uint32(l){goto al
}
am:a0=Fn5233(m,l)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
c2= *_i32(a,uint32(l0)+80)
a1=c2+q
O= *_i32(a,uint32(a1))
if a0!=O{goto an
}
c4= *_i32(a,uint32(O)+16)
c5=Fn5218(m,O,c4+21)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
P= *(*int32)(unsafe.Add(a,_consts[49]))
c7= *_i32(a,uint32(P)+320)
*_i32(a,uint32(P)+320)=c5+c7
r=P
j:a2=aY+1
c8= *_i32(a,uint32(l0)+60)
if a2<c8{q=q+4
aY=a2
L=r
goto aj
}
t:a3= *_i32(a,uint32(l0)+120)
if a3==0{goto l
}
a4= *(*int32)(unsafe.Add(a,_consts[49]))
c9= *_i32(a,uint32(a4)+320)
*_i32(a,uint32(a4)+320)=c9+(a3<<2+4)&-8
a5=0
Q=a5
a6=a5
ao:da= *_i32(a,uint32(l0)+128)
s= *_i32(a,uint32(da+Q))
a7=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(s),int64(61)))
a=m.M
if a7==0{goto ap
}
db= *_i32(a,uint32(a7))
a8=db
aq:if a8==0{goto ar
}
as:ba=a6+1
df= *_i32(a,uint32(l0)+120)
if uint32(ba)<uint32(df){Q=Q+4
a6=ba
goto ao
}
l:dg=m.G0
h=dg-16
m.G0=h
dh=int32(*(*uint8)(unsafe.Add(a,_consts[53])))
if dh&8!=0{goto at
}
bb=0
au:m.G0=h+16
bc= *(*int32)(unsafe.Add(a,_consts[49]))
dk= *_i32(a,uint32(bc)+320)
*_i32(a,uint32(bc)+320)=dk+(bb+7)&-8
D:dl=m.G0
m.G0=dl+32
return
u:base.Wasm_trap_unreachable()
for{}
v:bi= *_i32(a,uint32(c)+16)
bj=Fn5218(m,c,bi+21)
a=m.M
bk=m.ExcPending
if bk==0{R= *(*int32)(unsafe.Add(a,_consts[49]))
bl= *_i32(a,uint32(R)+320)
*_i32(a,uint32(R)+320)=bj+bl
goto f
}
a:return
w:bn= *_i32(a,uint32(S)+156)
if uint32(c)<uint32(bn){goto f
}
goto x
y: *_i32(a,uint32(e))=T
goto f
z:W=0
goto A
B:Y=0
goto C
h:af=0
goto F
m:ae=ab-1
if ae!=0{w=w+4
ab=ae
goto E
}
goto h
G:ah=0
goto H
I:o=0
goto n
J:al=4
bH= *_i32(a,uint32(i)+12)
y=b<<(uint(al)%32)|al-bH<<2
goto p
o:y=b<<5|4-am<<2
goto p
M:z=j+24
k= *_i32(a,uint32(z))
bK= *(*int32)(unsafe.Add(a,_consts[49]))
bL=int32(*_u8(a,uint32(bK)+296))
if bL==1{goto av
}
aq= *(*int32)(unsafe.Add(a,_consts[50]))
bQ= *_i32(a,uint32(aq)+152)
if uint32(bQ)<=uint32(k){goto aw
}
ax:ar=Fn5233(m,k)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
A= *_i32(a,uint32(z))
if ar!=A{goto ay
}
bT= *_i32(a,uint32(A)+16)
bU=Fn5218(m,A,bT+21)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
as= *(*int32)(unsafe.Add(a,_consts[49]))
bW= *_i32(a,uint32(as)+320)
*_i32(a,uint32(as)+320)=bU+bW
k:Fn5196(m,j)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
goto N
av:bM= *_i32(a,uint32(k)+16)
bN=Fn5218(m,k,bM+21)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
ap= *(*int32)(unsafe.Add(a,_consts[49]))
bP= *_i32(a,uint32(ap)+320)
*_i32(a,uint32(ap)+320)=bN+bP
goto k
aw:bR= *_i32(a,uint32(aq)+156)
if uint32(k)<uint32(bR){goto k
}
goto ax
ay: *_i32(a,uint32(z))=ar
goto k
Q:b5= *_i32(a,uint32(p+32))
b6= *_i32(a,uint32(b5))
Fn5197(m,b6)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
goto R
S:b8= *_i32(a,uint32(D)+16)
b9=Fn5218(m,D,b8+21)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
aF= *(*int32)(unsafe.Add(a,_consts[49]))
cb= *_i32(a,uint32(aF)+320)
*_i32(a,uint32(aF)+320)=b9+cb
goto T
V:cg= *_i32(a,uint32(f)+16)
ch=Fn5218(m,f,cg+21)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
aJ= *(*int32)(unsafe.Add(a,_consts[49]))
cj= *_i32(a,uint32(aJ)+320)
*_i32(a,uint32(aJ)+320)=ch+cj
goto c
W:cl= *_i32(a,uint32(aK)+156)
if uint32(f)<uint32(cl){goto c
}
goto X
Y: *_i32(a,uint32(d))=aL
goto c
Z:cu= *_i32(a,uint32(g)+16)
cv=Fn5218(m,g,cu+21)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
aN= *(*int32)(unsafe.Add(a,_consts[49]))
cx= *_i32(a,uint32(aN)+320)
*_i32(a,uint32(aN)+320)=cv+cx
goto d
aa:cz= *_i32(a,uint32(aO)+156)
if uint32(g)<uint32(cz){goto d
}
goto ab
ac: *_i32(a,uint32(H))=aP
goto d
ad:aS= *(*int32)(unsafe.Add(a,_consts[49]))
cG= *_i32(a,uint32(aS)+320)
cH= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(aS)+320)=cG+(cH*12+4)&-8
goto ae
af:Fn5197(m,aU)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
goto ag
ah:aV= *(*int32)(unsafe.Add(a,_consts[49]))
cP= *_i32(a,uint32(aV)+320)
cQ= *_i32(a,uint32(l0)+92)
*_i32(a,uint32(aV)+320)=cP+cQ<<4
goto ai
ak:cV= *_i32(a,uint32(l)+16)
cW=Fn5218(m,l,cV+21)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
N= *(*int32)(unsafe.Add(a,_consts[49]))
cY= *_i32(a,uint32(N)+320)
*_i32(a,uint32(N)+320)=cW+cY
r=N
goto j
al:c0= *_i32(a,uint32(aZ)+156)
if uint32(l)<uint32(c0){r=L
goto j
}
goto am
an: *_i32(a,uint32(a1))=a0
c3= *(*int32)(unsafe.Add(a,_consts[49]))
r=c3
goto j
ap:a8=0
goto aq
ar:Fn5226(m,s,s)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
a9= *(*int32)(unsafe.Add(a,_consts[49]))
dd= *_i32(a,uint32(a9)+320)
*_i32(a,uint32(a9)+320)=dd+160
Fn5199(m,s)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
goto as
at: *_i64(a,uint32(h)+8)=0
*_i32(a,uint32(h)+4)=l0
Fn13523(m,28093036,9794,h+4)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
dj= *_i32(a,uint32(h)+8)
bb=dj
goto au
}
func Fn5200(m*base.Module,l0 int32){a:=m.M
var R,S,T,q,b,e,r,U,g,h,s,t,u,V,W,i int32
var v,w,x,X,f,y,Y,z,Z,A,aa,ab,j,ac,c,ad int32
var ae,af,ag,B,ah,C,ai,aj,D,ak,k,al,am,an,E,ao int32
var d,ap,aq,ar,as,at,F,au,G,av,aw,H,ax,l,ay,az int32
var aA,I,aB,n,J,K,L,aC,aD,N,aE,o,p,O,P,aF int32
var Q,aG int32
R=m.G0
S=m.G4
if R-S<65536{goto g
}
T=m.G0
m.G0=T-32
q=int32(*_u16(a,uint32(l0)))
if q&65534!=64{goto h
}
K=l0
i:L= *(*int32)(unsafe.Add(a,_consts[49]))
aC= *_i32(a,uint32(L)+320)
*_i32(a,uint32(L)+320)=aC+24
Fn5196(m,K+8)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
e:aG=m.G0
m.G0=aG+32
return
g:base.Wasm_trap_unreachable()
for{}
b:goto e
j:N= *(*int32)(unsafe.Add(a,_consts[49]))
aE= *_i32(a,uint32(N)+320)
o=int32(uint32(e)>>8)&255
*_i32(a,uint32(N)+320)=aE+(o<<2+12)&2040
if o==0{goto b
}
p=b+8
O=o
k:P= *_i32(a,uint32(p))
if P!=0{goto l
}
f:Q=O-1
if Q!=0{p=p+4
O=Q
goto k
}
goto b
h:b=l0
e=q
m:if e&128!=0{goto n
}
w=e&65535
if w!=3{goto o
}
j= *(*int32)(unsafe.Add(a,_consts[49]))
ac= *_i32(a,uint32(j)+320)
*_i32(a,uint32(j)+320)=ac+24
c= *_i32(a,uint32(b)+8)
if c==0{goto c
}
ad=int32(*_u8(a,uint32(j)+296))
if ad==1{goto p
}
C= *(*int32)(unsafe.Add(a,_consts[50]))
ai= *_i32(a,uint32(C)+152)
if uint32(ai)<=uint32(c){goto q
}
r:D=Fn5233(m,c)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
k= *_i32(a,uint32(b)+8)
if D!=k{goto s
}
al= *_i32(a,uint32(k)+16)
am=Fn5218(m,k,al+21)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
E= *(*int32)(unsafe.Add(a,_consts[49]))
ao= *_i32(a,uint32(E)+320)
*_i32(a,uint32(E)+320)=am+ao
c:d= *_i32(a,uint32(b)+12)
if d==0{goto d
}
ap= *(*int32)(unsafe.Add(a,_consts[49]))
aq=int32(*_u8(a,uint32(ap)+296))
if aq==1{goto t
}
G= *(*int32)(unsafe.Add(a,_consts[50]))
av= *_i32(a,uint32(G)+152)
if uint32(av)<=uint32(d){goto u
}
v:H=Fn5233(m,d)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
l= *_i32(a,uint32(b)+12)
if H!=l{goto w
}
ay= *_i32(a,uint32(l)+16)
az=Fn5218(m,l,ay+21)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
I= *(*int32)(unsafe.Add(a,_consts[49]))
aB= *_i32(a,uint32(I)+320)
*_i32(a,uint32(I)+320)=az+aB
d:n= *_i32(a,uint32(b)+16)
J=int32(*_u16(a,uint32(n)))
if J&65534!=64{b=n
e=J
goto m
}
K=n
goto i
n:r= *(*int32)(unsafe.Add(a,_consts[49]))
U= *_i32(a,uint32(r)+320)
g= *_i32(a,uint32(b)+8)
*_i32(a,uint32(r)+320)=U+g<<2&-8+16
if g==0{goto b
}
h=b+12
s=0
t=g
x:u= *_i32(a,uint32(h))
if u!=0{goto y
}
i=t
z:v=s+1
if uint32(v)<uint32(i){h=h+4
s=v
t=i
goto x
}
goto b
y:Fn5200(m,u)
a=m.M
V=m.ExcPending
if V==0{W= *_i32(a,uint32(b)+8)
i=W
goto z
}
a:return
o:if w!=66{goto j
}
x= *(*int32)(unsafe.Add(a,_consts[49]))
X= *_i32(a,uint32(x)+320)
*_i32(a,uint32(x)+320)=X+16
f= *_i32(a,uint32(b)+8)
y=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(f),int64(61)))
a=m.M
if y==0{goto A
}
Y= *_i32(a,uint32(y))
z=Y
B:if z!=0{goto b
}
Fn5226(m,f,f)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
A= *(*int32)(unsafe.Add(a,_consts[49]))
aa= *_i32(a,uint32(A)+320)
*_i32(a,uint32(A)+320)=aa+160
Fn5199(m,f)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto e
A:z=0
goto B
p:ae= *_i32(a,uint32(c)+16)
af=Fn5218(m,c,ae+21)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
B= *(*int32)(unsafe.Add(a,_consts[49]))
ah= *_i32(a,uint32(B)+320)
*_i32(a,uint32(B)+320)=af+ah
goto c
q:aj= *_i32(a,uint32(C)+156)
if uint32(c)<uint32(aj){goto c
}
goto r
s: *_i32(a,uint32(b)+8)=D
goto c
t:ar= *_i32(a,uint32(d)+16)
as=Fn5218(m,d,ar+21)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
F= *(*int32)(unsafe.Add(a,_consts[49]))
au= *_i32(a,uint32(F)+320)
*_i32(a,uint32(F)+320)=as+au
goto d
u:aw= *_i32(a,uint32(G)+156)
if uint32(d)<uint32(aw){goto d
}
goto v
w: *_i32(a,uint32(b)+12)=H
goto d
l:Fn5200(m,P)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto f
goto f
}
func Fn8987(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var w,em,b,aD,br,en,aE,eo,ep,bs,bt,eq,bu,bv,bw,bx int32
var er,q,es,et,eu,by,aF,bz,ev,ew,O,ex,x,ey,ez,eA int32
var P,bA,eB,eC,eD,eE,e,f,r,eF,aG,eG,eH,eI,eJ,y int32
var eK,eL,eM,bB,bC,eN,eO,bD,eP,eQ,aH,eR,eS,eT,eU,Q int32
var eV,eW,aI,bE,bF,R,aJ,aK,eX,eY,eZ,e0,z,e1,e2,h int32
var bG,bH,bI,aL,n,A,S,bJ,bK,bL,bM,e3,bN,bO,T,bP int32
var e4,aM,aN,bQ,bR,U,bS,e5,bT,aO,bU,B,V,bV,bW,bX int32
var bY,e6,bZ,b0,aP,b1,e7,aQ,b2,b3,b4,W,e8,b5,e9,b6 int32
var b7,C,X,b8,b9,ca,cb,fa,cc,cd,Y,ce,fb,aR,aS,cf int32
var cg,Z,ch,fc,ci,cj,D,aa,ck,cl,cm,cn,fd,co,cp,ab int32
var cq,fe,aT,aU,cr,cs,ac,ct,ff,cu,fg,cv,s,fh,fi,fj int32
var fk,cw,fl,g,fm,fn,fo,fp,fq,j,fr,cx,t,cy,ad,cz int32
var E,fs,ft,aV,fu,fv,fw,cA,fx,fy,fz,fA,aW,fB,F,ae int32
var fC,fD,cB,fE,cC,fF,af,fG,fH,i,cD,cE,cF,aX,o,G int32
var ag,cG,cH,cI,fI,cJ,cK,ah,cL,fJ,aY,aZ,cM,cN,ai,cO int32
var fK,cP,a0,cQ,H,aj,cR,cS,cT,fL,cU,cV,a1,cW,fM,a2 int32
var cX,cY,cZ,ak,fN,c0,fO,c1,c2,I,al,c3,c4,c5,fP,c6 int32
var c7,am,c8,fQ,a3,a4,c9,da,an,db,fR,dc,dd,J,ao,de int32
var df,dg,fS,dh,di,ap,dj,fT,a5,a6,dk,dl,aq,dm,fU,dn int32
var fV,do,ar,fW,a7,fX,fY,fZ,f0,a8,f1,a9,dp,dq,as,ba int32
var u,f2,f3,dr,f4,f5,at,au,f6,f7,f8,f9,av,ga,gb,ds int32
var dt,gc,du,gd,ge,gf,gg,gh,gi,gj,gk,bb,gl,gm,dv,bc int32
var dw,gn,gp,gq,gr,gs,gt,k,gu,gv,gw,gx,gy,gz,gA,dx int32
var dy,gB,gC,bd,be,bf,dz,gD,gE,dA,dB,dC,dD,dE,dF,dG int32
var K,gF,gG,gH,gI,gJ,bg,gK,bh,gL,gM,gN,gO,gP,gQ,aw int32
var gR,gS,dH,dI,dJ,dK,l,gT,dL,dM,gU,gV,dN,gW,gX,gY int32
var dO,dP,dQ,dR,dS,dT,L,gZ,g0,g1,g2,bi,dU,v,g3,g4 int32
var g5,dV,dW,g6,g7,g8,dX,dY,g9,ha,hb,hc,dZ,d0,hd,he int32
var bj,hf,hg,bk,hh,d1,hi,hj,hk,p,hl,hm,bl,hn,d2,ho int32
var d3,hp,hq,d4,hr,d5,hs,d6,d7,ax,ht,d8,bm,ay,d9,hu int32
var hv,hw,hx,hy,hz,ea,hA,bn,hB,eb,c,d,hC,hD,hE,hF int32
var hG,bo,hH,hI,bp,hJ,hK,hL,hM,hN,ec,hO,ed,hP,hQ,ee int32
var hR,hS,ef,hT,eg,hU,eh,ei,az,hV,ej,bq,aA,hW,hX,hY int32
var aB,hZ,ek,h0,h1,el,h2,h3,h4,h5,h6,h7 int32
var h8,h9,ia,ib,aC,ic,id,ie,ig,N,ih,ii,ij int64
_,_,_,_,_,_=gO,ho,hy,hL,hQ,h6
w=0
em=m.G0
b=em-128
m.G0=b
aD= *_i32(a,uint32(l0)+28)
if uint32(aD-3)<=4294967293{goto B
}
aE=l0+48
eo=int32(*_u8(a,uint32(l0)+56))
if eo==6{goto C
}
bs=1
bt=Fn11520(m,aE,bs)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
if bt!=0{q=bt
goto m
}
bu=9
bv=aE
bw=bs
bx=4
D:Fn11503(m,bu,bw,0,bx,bv)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
d:m.G0=b+128
return
m:if l2==0{goto n
}
es= *_i32(a,uint32(q)+16)
et=Fn37997(m,q+20)
a=m.M
if es==et{goto n
}
Fn11511(m,1,8582139,0)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
goto d
B:br=1
Fn11502(m,br,2)
a=m.M
en=m.ExcPending
if en==0{bu=br
bv=w
bw=w
bx=0
goto D
}
a:return
C:ep= *_i32(a,uint32(aE))
q=ep
goto m
n:by=l0- -64
if aD!=1{goto E
}
aF=0
F:if aD!=2{P=aF
goto o
}
bz=Fn13254(m)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
ew=int32(*_u8(a,uint32(l0)+72))
if ew==10{goto G
}
x=aF
H:Fn13804(m,x)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
*_i32(a,uint32(x)+8)=775
*_i32(a,uint32(x))=bz
P=x
o:if l2!=0{goto I
}
eD=Fn11147(m,q)
a=m.M
eE=m.ExcPending
if eE!=0{goto a
}
e=eD
J:if e==0{goto K
}
f=0
r=Fn8983(m,e,q+20)
a=m.M
eF=m.ExcPending
if eF!=0{goto a
}
switch r{case 0:goto e
case 1:goto L
case 2:goto M
case 3:goto N
case 4:goto O
case 5:goto P
case 6:goto Q
case 7:goto R
case 8:goto S
case 9:goto T
case 10:goto p
default:case 13:goto U
case 14:goto V
case 15:goto W
case 16:goto X
case 17:goto Y
case 18:goto Z
case 19:goto aa
case 20:goto ab
}
ho=28010096
aC=base.I64_extend_i32_s(r)
d3=0
hp=int32(*(*uint8)(unsafe.Add(a,_consts[54])))
if hp&4!=0{goto ac
}
d5= *(*int32)(unsafe.Add(a,_consts[55]))
hs= *(*int32)(unsafe.Add(a,_consts[56]))
d6= *_i32(a,uint32(d5+(hs|base.I32_wrap_i64(aC))<<2))
if d6== -1{bm=d3
goto g
}
d7=d6
ad:ax=d7+d5
id= *_i64(a,uint32(ax)+16)
if id!=aC{goto q
}
ht= *_i32(a,uint32(ax)+24)
if ht!=0{goto q
}
ay=ax
r:if ay==0{goto e
}
d9= *_i32(a,uint32(ay))
hu= *_i32(a,uint32(d9)+16)
hv=m.T0[hu].(func(*base.Module,int32)int32)(m,e)
a=m.M
hw=m.ExcPending
if hw!=0{goto a
}
hx= *_i32(a,uint32(d9))
c=hv
d=hx
b:if c==0{goto e
}
hC=Fn13254(m)
a=m.M
hD=m.ExcPending
if hD!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=hC
ie=int64(*_u32(a,uint32(c)))
Fn11558(m,l1,0,ie)
a=m.M
hE=m.ExcPending
if hE!=0{goto a
}
ig=int64(*_u32(a,uint32(c)+4))
Fn11558(m,l1,1,ig)
a=m.M
hF=m.ExcPending
if hF!=0{goto a
}
N=base.I64_extend_i32_s(r)
Fn11558(m,l1,2,N)
a=m.M
hG=m.ExcPending
if hG!=0{goto a
}
bo= *_i32(a,uint32(c)+8)
if bo!=0{goto ae
}
af:bp= *_i32(a,uint32(c)+12)
if bp!=0{goto ag
}
ah:ih= *_i64(a,uint32(c))
*_i64(a,uint32(b))=ih
hL=Fn11088(m,b+16,59,9595234,b)
a=m.M
hM=m.ExcPending
if hM!=0{goto a
}
Fn11563(m,l1,3,b+16)
a=m.M
hN=m.ExcPending
if hN!=0{goto a
}
f:ec= *_i32(a,uint32(c)+16)
if ec!=0{goto ai
}
aj:ed= *_i32(a,uint32(c)+20)
if ed!=0{goto ak
}
al:if d!=0{aB=d
goto h
}
if int32(base.Ui32(int32(2091007))>>(uint(r)%32))&1&base.B2i32(uint32(r)<=20)==0{goto am
}
hY= *_i32(a,uint32(r<<2)+uint32(_consts[57]))
aB=hY
h:Fn11555(m,l1,8931317,4,aB)
a=m.M
hZ=m.ExcPending
if hZ!=0{goto a
}
ek= *_i32(a,uint32(c)+8)
if ek!=0{goto an
}
Fn11555(m,l1,8498397,10,8425831)
a=m.M
h1=m.ExcPending
if h1!=0{goto a
}
ao:el= *_i32(a,uint32(c)+12)
if el!=0{goto ap
}
Fn11555(m,l1,8498385,11,8425831)
a=m.M
h4=m.ExcPending
if h4!=0{goto a
}
Fn11415(m,c)
a=m.M
h5=m.ExcPending
if h5!=0{goto a
}
i:h6=Fn11207(m,e,3)
a=m.M
h7=m.ExcPending
if h7!=0{goto a
}
goto d
E:aF=by
goto F
aq:ez=Fn11622(m,O,bz)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
if ez== -1{goto d
}
P=O+8
goto o
G:O= *_i32(a,uint32(by))
ex= *_i32(a,uint32(O)+24)
if ex!=0{goto aq
}
x=O+8
goto H
I:bA=0
eB=Fn11241(m,q+20,9137603,24,bA,bA)
a=m.M
eC=m.ExcPending
if eC!=0{goto a
}
e=eB
goto J
K: *_i32(a,uint32(l1)+8)=2
goto d
e: *_i32(a,uint32(l1)+8)=2
goto i
s:c=eb
d=0
goto b
c:bn=0
Fn10898(m,bn,2,8798211,bn)
a=m.M
hB=m.ExcPending
if hB!=0{goto a
}
eb=bn
goto s
t:hy=Fn11225(m,e,3,1)
a=m.M
hz=m.ExcPending
if hz!=0{goto a
}
ea=Fn8990(m,e)
a=m.M
hA=m.ExcPending
if hA!=0{goto a
}
if ea!=0{eb=ea
goto s
}
goto c
ab:hi=Fn11225(m,e,0,0)
a=m.M
hj=m.ExcPending
if hj!=0{goto a
}
if hi!=0{goto e
}
hk=m.G0
p=hk-112
m.G0=p
*_i32(a,uint32(p)+4)=e
hl=Fn9070(m,p+4,p+72)
a=m.M
hm=m.ExcPending
if hm!=0{goto a
}
if hl==0{goto ar
}
d2=f
as:m.G0=p+112
c=d2
d=0
goto b
aa: *_i32(a,uint32(b)+16)=e
hf=Fn9070(m,b+16,b+88)
a=m.M
hg=m.ExcPending
if hg!=0{goto a
}
if hf==0{goto at
}
d1=f
au:c=d1
d=0
goto b
Z:L=0
gZ=Fn11211(m,e,b+16,18)
a=m.M
g0=m.ExcPending
if g0!=0{goto a
}
if gZ!=18{c=f
d=L
goto b
}
g1=int32(*_u16(a,uint32(b)+16))
g2=int32(*_u8(a,uint32(b)+18))
if g1^20566|(g2^56)!=0{c=f
d=L
goto b
}
bi=int32(*_u8(a,uint32(b)+19))
dU=bi-76
switch dU{case 0,12:goto av
case 1,2,3,4,5,6,7,8,9,10,11:c=f
d=L
goto b
default:}
if bi!=32{c=f
d=L
goto b
}
av:v=Fn11470(m,1,24)
a=m.M
g3=m.ExcPending
if g3!=0{goto a
}
switch dU{case 0:goto aw
case 1,2,3,4,5,6,7,8,9,10,11:goto u
case 12:goto ax
default:}
if bi!=32{goto u
}
g4=int32(*_u8(a,uint32(b)+30))
g5=int32(*_u8(a,uint32(b)+31))
dV=63
dW=8
*_i32(a,uint32(v))=g4|g5&dV<<(uint(dW)%32)
g6=int32(*_u8(a,uint32(b)+32))
g7=int32(*_u8(a,uint32(b)+33))
bj=g6|g7&dV<<(uint(dW)%32)
v: *_i32(a,uint32(v)+4)=bj
u: *_i32(a,uint32(v)+16)=8
c=v
d=L
goto b
Y:aw=0
gR=Fn11211(m,e,b+16,2)
a=m.M
gS=m.ExcPending
if gS!=0{goto a
}
if gR!=2{c=f
d=aw
goto b
}
dH=int32(*_u8(a,uint32(b)+17))
if dH!=0{c=f
d=aw
goto b
}
dI=dH<<8
dJ=int32(*_u8(a,uint32(b)+16))
if dI|dJ==0{c=f
d=aw
goto b
}
dK=1
l=Fn11470(m,dK,24)
a=m.M
gT=m.ExcPending
if gT!=0{goto a
}
dL=dI+dJ+dK
ay:dM=16
gU=Fn11211(m,e,b+dM,dM)
a=m.M
gV=m.ExcPending
if gV!=0{goto a
}
if gU==16{goto az
}
aA:dQ= *_i32(a,uint32(l))
if dQ!=0{goto aB
}
dR=256
aC: *_i32(a,uint32(l))=dR
dS= *_i32(a,uint32(l)+4)
if dS!=0{goto aD
}
dT=256
aE: *_i32(a,uint32(l)+4)=dT
c=l
d=aw
goto b
X:gO=Fn8985(m,e,b+16)
a=m.M
gP=m.ExcPending
if gP!=0{goto a
}
gQ= *_i32(a,uint32(b)+16)
c=gQ
d=0
goto b
W:bg=Fn11470(m,1,24)
a=m.M
gK=m.ExcPending
if gK!=0{goto a
}
*_i32(a,uint32(b)+16)=bg
bh=0
gL=Fn8984(m,e,b+16,bh)
a=m.M
gM=m.ExcPending
if gM!=0{goto a
}
if gL!=0{c=bg
d=bh
goto b
}
Fn11415(m,bg)
a=m.M
gN=m.ExcPending
if gN!=0{goto a
}
c=0
d=bh
goto b
V:k=0
gu=Fn11211(m,e,b+16,8)
a=m.M
gv=m.ExcPending
if gv!=0{goto a
}
if gu!=8{c=f
d=k
goto b
}
gw= *_i32(a,uint32(b)+20)
if gw!=1296190537{goto aF
}
aG:gy=Fn11211(m,e,b+16,8)
a=m.M
gz=m.ExcPending
if gz!=0{goto a
}
if gy!=8{c=f
d=k
goto b
}
aH:gA=int32(*_u8(a,uint32(b)+20))
dx=gA<<24
if dx<0{c=f
d=k
goto b
}
dy=int32(*_u8(a,uint32(b)+23))
gB=int32(*_u8(a,uint32(b)+21))
gC=int32(*_u8(a,uint32(b)+22))
bd=dy|(gB<<16|gC<<8|dx)
be= *_i32(a,uint32(b)+16)
if dy&1!=0{goto aI
}
bf=bd
aJ:dz=8
if int32(uint32((be^base.I32_rotr(be,int32(16)))&-16711936)>>(uint(dz)%32))^base.I32_rotr(be,dz)==1112361028{goto aK
}
gG=Fn11225(m,e,base.I64_extend_i32_u(bf),1)
a=m.M
gH=m.ExcPending
if gH!=0{goto a
}
if gG!=0{c=f
d=k
goto b
}
j:gI=Fn11211(m,e,b+16,8)
a=m.M
gJ=m.ExcPending
if gJ!=0{goto a
}
if gI==8{goto aH
}
c=f
d=k
goto b
p:gj=Fn11211(m,e,b+16,4)
a=m.M
gk=m.ExcPending
if gk!=0{goto a
}
if gj==4{goto aL
}
gn=Fn11211(m,e,b+88,4)
a=m.M
gp=m.ExcPending
if gp!=0{goto a
}
if gn!=4{goto c
}
gq= *_i32(a,uint32(b)+88)
if gq!=1664249962{goto c
}
goto t
T:gh=Fn8990(m,e)
a=m.M
gi=m.ExcPending
if gi!=0{goto a
}
c=gh
d=0
goto b
S:gf=Fn8989(m,e,1)
a=m.M
gg=m.ExcPending
if gg!=0{goto a
}
c=gf
d=0
goto b
R:du=0
gd=Fn8989(m,e,du)
a=m.M
ge=m.ExcPending
if ge!=0{goto a
}
c=gd
d=du
goto b
Q:u=0
f2=Fn11225(m,e,11,1)
a=m.M
f3=m.ExcPending
if f3!=0{goto a
}
if f2!=0{c=f
d=u
goto b
}
dr=16
f4=Fn11211(m,e,b+dr,dr)
a=m.M
f5=m.ExcPending
if f5!=0{goto a
}
if f4!=16{c=f
d=u
goto b
}
at= *_i32(a,uint32(b)+16)
if at==12{goto aM
}
if at<13{c=f
d=u
goto b
}
if base.B2i32(at&2147483631!=108)&base.B2i32(65<=uint32(at))!=0{c=f
d=u
goto b
}
av=Fn11470(m,1,24)
a=m.M
ga=m.ExcPending
if ga!=0{goto a
}
gb= *_i32(a,uint32(b)+20)
*_i32(a,uint32(av))=gb
ds= *_i32(a,uint32(b)+24)
dt=ds>>31
*_i32(a,uint32(av)+4)=ds^dt-dt
gc=int32(*_u16(a,uint32(b)+30))
*_i32(a,uint32(av)+16)=gc
c=av
d=u
goto b
P:a7=0
fX=Fn11225(m,e,11,1)
a=m.M
fY=m.ExcPending
if fY!=0{goto a
}
if fX!=0{c=f
d=a7
goto b
}
fZ=Fn11211(m,e,b+16,8)
a=m.M
f0=m.ExcPending
if f0!=0{goto a
}
if fZ!=8{c=f
d=a7
goto b
}
a8=Fn11470(m,1,24)
a=m.M
f1=m.ExcPending
if f1!=0{goto a
}
a9= *_i32(a,uint32(b)+16)
dp=16
dq= -16711936
as=8
*_i32(a,uint32(a8)+4)=int32(uint32((a9^base.I32_rotr(a9,dp))&dq)>>(uint(as)%32))^base.I32_rotr(a9,as)
ba= *_i32(a,uint32(b)+20)
*_i32(a,uint32(a8))=int32(uint32((ba^base.I32_rotr(ba,dp))&dq)>>(uint(as)%32))^base.I32_rotr(ba,as)
c=a8
d=a7
goto b
U: *_i32(a,uint32(b)+88)=64
s=0
fh=Fn11225(m,e,5,1)
a=m.M
fi=m.ExcPending
if fi!=0{goto a
}
if fh!=0{c=f
d=s
goto b
}
fj=Fn11211(m,e,b+16,64)
a=m.M
fk=m.ExcPending
if fk!=0{goto a
}
if fj!=64{c=f
d=s
goto b
}
cw=1
fl= *_i32(a,uint32(b)+88)
g=Fn11470(m,cw,fl+cw)
a=m.M
fm=m.ExcPending
if fm!=0{goto a
}
fn=Fn15024(m,g,b+88,b+16,64)
a=m.M
fo=m.ExcPending
if fo!=0{goto a
}
if fn!=0{goto aN
}
aO:af=Fn11470(m,1,24)
a=m.M
fG=m.ExcPending
if fG!=0{goto a
}
fH=int32(*_u8(a,uint32(g)))
i=int32(uint32(fH)>>3)
if i==0{goto aP
}
cE=i+5
cF=1
aX=i<<(uint(cF)%32)
o=i-cF
if o==0{goto aQ
}
G=cE
ag=o
cG=0
cH=i&30
aR:cI=3
fI=int32(*_u8(a,uint32(g+int32(uint32(G)>>(uint(cI)%32)))))
cJ= -1
cK=7
ah=1
cL=G+ah
fJ=int32(*_u8(a,uint32(g+int32(uint32(cL)>>(uint(cI)%32)))))
aY=int32(int64(int32(int64(int32(uint32(fI)>>(uint((G^cJ)&cK)%32))&ah<<(uint(ag)%32))+int64(cG)))+int64(int32(uint32(fJ)>>(uint((cL^cJ)&cK)%32))&ah<<(uint(ag-ah)%32)))
aZ=2
cM=G+aZ
cN=cH-aZ
if cN!=0{G=cM
ag=ag-aZ
cG=aY
cH=cN
goto aR
}
if i&1==0{cP=aY
goto aS
}
ai=cM
cO=aY
aT:fK=int32(*_u8(a,uint32(g+int32(uint32(ai)>>3))))
cP=int32(int64(int32(uint32(fK)>>(uint((ai^-1)&7)%32))&1<<(uint(aX+4-ai)%32))+int64(cO))
aS:a0=i+4
if o==0{goto aU
}
cQ=0
H=cQ
aj=i-2
cR=cQ
aV:cS=H+6
cT=3
fL=int32(*_u8(a,uint32(g+int32(uint32(cS)>>(uint(cT)%32)))))
cU= -1
cV=7
a1=1
cW=H+5
fM=int32(*_u8(a,uint32(g+int32(uint32(cW)>>(uint(cT)%32)))))
a2=int32(int64(int32(uint32(fL)>>(uint((cS^cU)&cV)%32))&a1<<(uint(aj)%32))+int64(int32(int64(int32(uint32(fM)>>(uint((cW^cU)&cV)%32))&a1<<(uint(aj+a1)%32))+int64(cR))))
cX=2
cY=H+cX
if i&30!=cY{H=cY
aj=aj-cX
cR=a2
goto aV
}
if i&1==0{c0=a2
goto aW
}
cZ=a2
ak=H+7
aX:fN=int32(*_u8(a,uint32(g+int32(uint32(ak)>>3))))
c0=int32(int64(int32(uint32(fN)>>(uint((ak^-1)&7)%32))&1<<(uint(a0-ak)%32))+int64(cZ))
aW:fO=base.I32_div_u_s(cP-c0,int32(20))
*_i32(a,uint32(af))=fO
c1=i*3
c2=c1+5
if o==0{goto aY
}
I=c2
al=o
c3=0
c4=i&30
aZ:c5=3
fP=int32(*_u8(a,uint32(g+int32(uint32(I)>>(uint(c5)%32)))))
c6= -1
c7=7
am=1
c8=I+am
fQ=int32(*_u8(a,uint32(g+int32(uint32(c8)>>(uint(c5)%32)))))
a3=int32(int64(int32(int64(int32(uint32(fP)>>(uint((I^c6)&c7)%32))&am<<(uint(al)%32))+int64(c3)))+int64(int32(uint32(fQ)>>(uint((c8^c6)&c7)%32))&am<<(uint(al-am)%32)))
a4=2
c9=I+a4
da=c4-a4
if da!=0{I=c9
al=al-a4
c3=a3
c4=da
goto aZ
}
if i&1==0{dc=a3
goto a0
}
an=c9
db=a3
a1:fR=int32(*_u8(a,uint32(g+int32(uint32(an)>>3))))
dc=int32(int64(int32(uint32(fR)>>(uint((an^-1)&7)%32))&1<<(uint(c1+a0-an)%32))+int64(db))
a0:dd=aX+5
if o==0{goto a2
}
J=dd
ao=o
de=0
df=i&30
a3:dg=3
fS=int32(*_u8(a,uint32(g+int32(uint32(J)>>(uint(dg)%32)))))
dh= -1
di=7
ap=1
dj=J+ap
fT=int32(*_u8(a,uint32(g+int32(uint32(dj)>>(uint(dg)%32)))))
a5=int32(int64(int32(int64(int32(uint32(fS)>>(uint((J^dh)&di)%32))&ap<<(uint(ao)%32))+int64(de)))+int64(int32(uint32(fT)>>(uint((dj^dh)&di)%32))&ap<<(uint(ao-ap)%32)))
a6=2
dk=J+a6
dl=df-a6
if dl!=0{J=dk
ao=ao-a6
de=a5
df=dl
goto a3
}
if i&1==0{dn=a5
goto a4
}
aq=dk
dm=a5
a5:fU=int32(*_u8(a,uint32(g+int32(uint32(aq)>>3))))
dn=int32(int64(int32(uint32(fU)>>(uint((aq^-1)&7)%32))&1<<(uint(aX+a0-aq)%32))+int64(dm))
a4:fV=base.I32_div_u_s(dc-dn,int32(20))
do=fV
a6: *_i32(a,uint32(af)+4)=do
ar=af
k:Fn11415(m,g)
a=m.M
fW=m.ExcPending
if fW!=0{goto a
}
c=ar
d=s
goto b
O:aK=0
eX=Fn11225(m,e,5,1)
a=m.M
eY=m.ExcPending
if eY!=0{goto a
}
if eX!=0{c=f
d=aK
goto b
}
eZ=Fn11211(m,e,b+16,32)
a=m.M
e0=m.ExcPending
if e0!=0{goto a
}
if eZ!=32{c=f
d=aK
goto b
}
z=Fn11470(m,1,24)
a=m.M
e1=m.ExcPending
if e1!=0{goto a
}
e2=int32(*_u8(a,uint32(b)+16))
h=int32(uint32(e2)>>3)
if h==0{goto a7
}
bH=h+5
bI=1
aL=h<<(uint(bI)%32)
n=h-bI
if n!=0{goto a8
}
U=bH
bS=w
a9:e5=int32(*_u8(a,uint32(b+16+int32(uint32(U)>>3))))
bT=int32(int64(int32(uint32(e5)>>(uint((U^-1)&7)%32))&1<<(uint(aL+4-U)%32))+int64(bS))
ba:aO=h+4
if n==0{goto bb
}
bU=0
B=bU
V=h-2
bV=bU
bc:bW=b+16
bX=B+6
bY=3
e6=int32(*_u8(a,uint32(bW+int32(uint32(bX)>>(uint(bY)%32)))))
bZ= -1
b0=7
aP=1
b1=B+5
e7=int32(*_u8(a,uint32(bW+int32(uint32(b1)>>(uint(bY)%32)))))
aQ=int32(int64(int32(uint32(e6)>>(uint((bX^bZ)&b0)%32))&aP<<(uint(V)%32))+int64(int32(int64(int32(uint32(e7)>>(uint((b1^bZ)&b0)%32))&aP<<(uint(V+aP)%32))+int64(bV))))
b2=2
b3=B+b2
if h&30!=b3{B=b3
V=V-b2
bV=aQ
goto bc
}
if h&1==0{b5=aQ
goto bd
}
b4=aQ
W=B+7
be:e8=int32(*_u8(a,uint32(b+16+int32(uint32(W)>>3))))
b5=int32(int64(int32(uint32(e8)>>(uint((W^-1)&7)%32))&1<<(uint(aO-W)%32))+int64(b4))
bd:e9=base.I32_div_u_s(bT-b5,int32(20))
*_i32(a,uint32(z))=e9
b6=h*3
b7=b6+5
if n==0{goto bf
}
C=b7
X=n
b8=0
b9=h&30
bg:ca=b+16
cb=3
fa=int32(*_u8(a,uint32(ca+int32(uint32(C)>>(uint(cb)%32)))))
cc= -1
cd=7
Y=1
ce=C+Y
fb=int32(*_u8(a,uint32(ca+int32(uint32(ce)>>(uint(cb)%32)))))
aR=int32(int64(int32(int64(int32(uint32(fa)>>(uint((C^cc)&cd)%32))&Y<<(uint(X)%32))+int64(b8)))+int64(int32(uint32(fb)>>(uint((ce^cc)&cd)%32))&Y<<(uint(X-Y)%32)))
aS=2
cf=C+aS
cg=b9-aS
if cg!=0{C=cf
X=X-aS
b8=aR
b9=cg
goto bg
}
if h&1==0{ci=aR
goto bh
}
Z=cf
ch=aR
bi:fc=int32(*_u8(a,uint32(b+16+int32(uint32(Z)>>3))))
ci=int32(int64(int32(uint32(fc)>>(uint((Z^-1)&7)%32))&1<<(uint(b6+aO-Z)%32))+int64(ch))
bh:cj=aL+5
if n==0{goto bj
}
D=cj
aa=n
ck=0
cl=h&30
bk:cm=b+16
cn=3
fd=int32(*_u8(a,uint32(cm+int32(uint32(D)>>(uint(cn)%32)))))
co= -1
cp=7
ab=1
cq=D+ab
fe=int32(*_u8(a,uint32(cm+int32(uint32(cq)>>(uint(cn)%32)))))
aT=int32(int64(int32(int64(int32(uint32(fd)>>(uint((D^co)&cp)%32))&ab<<(uint(aa)%32))+int64(ck)))+int64(int32(uint32(fe)>>(uint((cq^co)&cp)%32))&ab<<(uint(aa-ab)%32)))
aU=2
cr=D+aU
cs=cl-aU
if cs!=0{D=cr
aa=aa-aU
ck=aT
cl=cs
goto bk
}
if h&1==0{cu=aT
goto bl
}
ac=cr
ct=aT
bm:ff=int32(*_u8(a,uint32(b+16+int32(uint32(ac)>>3))))
cu=int32(int64(int32(uint32(ff)>>(uint((ac^-1)&7)%32))&1<<(uint(aL+aO-ac)%32))+int64(ct))
bl:fg=base.I32_div_u_s(ci-cu,int32(20))
cv=fg
bn: *_i64(a,uint32(z)+16)=0
*_i32(a,uint32(z)+4)=cv
c=z
d=aK
goto b
N:aH=0
eR=Fn11225(m,e,8,1)
a=m.M
eS=m.ExcPending
if eS!=0{goto a
}
if eR!=0{c=f
d=aH
goto b
}
eT=Fn11211(m,e,b+16,9)
a=m.M
eU=m.ExcPending
if eU!=0{goto a
}
if uint32(eT)<9{c=f
d=aH
goto b
}
Q=Fn11470(m,1,24)
a=m.M
eV=m.ExcPending
if eV!=0{goto a
}
eW=int32(*_u8(a,uint32(b)+24))
*_i32(a,uint32(Q)+16)=eW
aI= *_i32(a,uint32(b)+16)
bE=16
bF= -16711936
R=8
*_i32(a,uint32(Q))=int32(uint32((aI^base.I32_rotr(aI,bE))&bF)>>(uint(R)%32))^base.I32_rotr(aI,R)
aJ= *_i32(a,uint32(b)+20)
*_i32(a,uint32(Q)+4)=int32(uint32((aJ^base.I32_rotr(aJ,bE))&bF)>>(uint(R)%32))^base.I32_rotr(aJ,R)
c=Q
d=aH
goto b
M:if P!=0{goto bo
}
bD=0
eP=Fn8988(m,e,bD)
a=m.M
eQ=m.ExcPending
if eQ!=0{goto a
}
c=eP
d=bD
goto b
L:aG=0
eG=Fn11225(m,e,3,1)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
if eG!=0{c=f
d=aG
goto b
}
eI=Fn11211(m,e,b+16,5)
a=m.M
eJ=m.ExcPending
if eJ!=0{goto a
}
if eI!=5{c=f
d=aG
goto b
}
y=Fn11470(m,1,24)
a=m.M
eK=m.ExcPending
if eK!=0{goto a
}
*_i32(a,uint32(y)+20)=3
eL=int32(*_u16(a,uint32(b)+16))
*_i32(a,uint32(y))=eL
eM=int32(*_u16(a,uint32(b)+18))
*_i32(a,uint32(y)+4)=eM
bB=int32(*_u8(a,uint32(b)+20))
bC=7
*_i32(a,uint32(y)+16)=int32(uint32(base.I32_extend8_s(bB))>>(uint(bC)%32))&(bB&bC+1)
c=y
d=aG
goto b
bo:eN=Fn8988(m,e,P)
a=m.M
eO=m.ExcPending
if eO!=0{goto a
}
c=eN
d=0
goto b
a7:bG=0
*_i32(a,uint32(z))=bG
cv=bG
goto bn
a8:A=bH
S=n
bJ=w
bK=h&30
bp:bL=b+16
bM=3
e3=int32(*_u8(a,uint32(bL+int32(uint32(A)>>(uint(bM)%32)))))
bN= -1
bO=7
T=1
bP=A+T
e4=int32(*_u8(a,uint32(bL+int32(uint32(bP)>>(uint(bM)%32)))))
aM=int32(int64(int32(int64(int32(uint32(e3)>>(uint((A^bN)&bO)%32))&T<<(uint(S)%32))+int64(bJ)))+int64(int32(uint32(e4)>>(uint((bP^bN)&bO)%32))&T<<(uint(S-T)%32)))
aN=2
bQ=A+aN
bR=bK-aN
if bR!=0{A=bQ
S=S-aN
bJ=aM
bK=bR
goto bp
}
if h&1==0{bT=aM
goto ba
}
U=bQ
bS=aM
goto a9
bb:b4=0
W=5
goto be
bf:Z=b7
ch=0
goto bi
bj:ac=cj
ct=0
goto bm
aN:fp=Fn11225(m,e,8,0)
a=m.M
fq=m.ExcPending
if fq!=0{goto a
}
if fp!=0{ar=f
goto k
}
j=Fn11229(m,e,-1)
a=m.M
fr=m.ExcPending
if fr!=0{goto a
}
if j==0{ar=f
goto k
}
cx=1
t=w
bq:cy= *_i32(a,uint32(j)+16)
ad=cx<<1
if uint32(int32(base.Ui32(int32(-1))>>(uint(base.I32_ctz(ad))%32)))<uint32(cy){goto br
}
cz=ad*cy
*_i32(a,uint32(b)+12)=cz
E=Fn11479(m,t,1,cz,0)
a=m.M
fs=m.ExcPending
if fs!=0{goto a
}
if E==0{goto bs
}
fA= *_i32(a,uint32(j)+16)
aW=Fn15024(m,E,b+12,j+20,fA)
a=m.M
fB=m.ExcPending
if fB!=0{goto a
}
if 32767<ad{F=E
ae=aW
goto w
}
if aW== -5{cx=ad
t=E
goto bq
}
F=E
ae=aW
w:fC=int32(*_u8(a,uint32(j)+4))
if fC&64!=0{goto x
}
fD= *_i32(a,uint32(j))
cB=fD-1
*_i32(a,uint32(j))=cB
if cB!=0{goto x
}
Fn11415(m,j)
a=m.M
fE=m.ExcPending
if fE!=0{goto a
}
x:if ae!=0{goto y
}
cC= *_i32(a,uint32(b)+88)
if cC==0{goto y
}
base.MemoryCopy(m,g,F,cC)
y:if F!=0{goto bt
}
bu:if ae!=0{ar=0
goto k
}
goto aO
br:F=t
ae= -4
goto w
bs:Fn11415(m,g)
a=m.M
ft=m.ExcPending
if ft!=0{goto a
}
aV=0
fu=int32(*_u8(a,uint32(j)+4))
if fu&64!=0{goto bv
}
fw= *_i32(a,uint32(j))
cA=fw-1
*_i32(a,uint32(j))=cA
if cA!=0{goto bw
}
Fn11415(m,j)
a=m.M
fy=m.ExcPending
if fy!=0{goto a
}
Fn11415(m,t)
a=m.M
fz=m.ExcPending
if fz!=0{goto a
}
c=aV
d=s
goto b
bv:Fn11415(m,t)
a=m.M
fv=m.ExcPending
if fv!=0{goto a
}
c=aV
d=s
goto b
bw:Fn11415(m,t)
a=m.M
fx=m.ExcPending
if fx!=0{goto a
}
c=aV
d=s
goto b
bt:Fn11415(m,F)
a=m.M
fF=m.ExcPending
if fF!=0{goto a
}
goto bu
aP:cD=0
*_i32(a,uint32(af))=cD
do=cD
goto a6
aQ:ai=cE
cO=0
goto aT
aU:cZ=0
ak=5
goto aX
aY:an=c2
db=0
goto a1
a2:aq=dd
dm=0
goto a5
aM:au=Fn11470(m,1,24)
a=m.M
f6=m.ExcPending
if f6!=0{goto a
}
f7=int32(*_u16(a,uint32(b)+20))
*_i32(a,uint32(au))=f7
f8=int32(*_u16(a,uint32(b)+22))
*_i32(a,uint32(au)+4)=f8
f9=int32(*_u8(a,uint32(b)+27))
*_i32(a,uint32(au)+16)=f9
c=au
d=u
goto b
bx:gr= *_i32(a,uint32(b)+88)
if gr==1664249962{goto t
}
if bc<=0{goto c
}
gs=Fn11225(m,e,base.I64_extend_i32_u(bc-8),1)
a=m.M
gt=m.ExcPending
if gt!=0{goto a
}
if gs==0{goto p
}
goto c
aL:bb= *_i32(a,uint32(b)+16)
gl=Fn11211(m,e,b+88,4)
a=m.M
gm=m.ExcPending
if gm!=0{goto a
}
if gl!=4{goto c
}
dv=8
bc=int32(uint32((bb^base.I32_rotr(bb,int32(16)))&-16711936)>>(uint(dv)%32))^base.I32_rotr(bb,dv)
if bc!=1{goto bx
}
dw=0
c=dw
d=dw
goto b
aF:gx= *_i32(a,uint32(b)+20)
if gx!=541934160{c=f
d=k
goto b
}
goto aG
aI:if bd==2147483647{c=f
d=k
goto b
}
bf=bd+1
goto aJ
aK:if uint32(bf)<9{c=f
d=k
goto b
}
gD=Fn11211(m,e,b+16,9)
a=m.M
gE=m.ExcPending
if gE!=0{goto a
}
if gD!=9{c=f
d=k
goto b
}
dA=int32(*_u16(a,uint32(b)+16))
dB=8
dC=base.I32_extend16_s(dA<<(uint(dB)%32)|int32(uint32(dA)>>(uint(dB)%32)))
if dC<=0{goto j
}
dD=int32(*_u16(a,uint32(b)+18))
dE=8
dF=base.I32_extend16_s(dD<<(uint(dE)%32)|int32(uint32(dD)>>(uint(dE)%32)))
if dF<=0{goto j
}
dG=int32(*_u8(a,uint32(b)+24))
if 31<uint32((dG-1)&255){goto j
}
K=Fn11470(m,1,24)
a=m.M
gF=m.ExcPending
if gF!=0{goto a
}
*_i32(a,uint32(K)+20)=0
*_i32(a,uint32(K)+16)=dG
*_i32(a,uint32(K)+4)=dF
*_i32(a,uint32(K))=dC
c=K
d=k
goto b
az:dN=int32(*_u16(a,uint32(b)+22))
gW= *_i32(a,uint32(l)+16)
if uint32(gW)<=uint32(dN){goto by
}
bz:dO=1
dP=dL-dO
if dO<dP{dL=dP
goto ay
}
goto aA
by:gX=int32(*_u8(a,uint32(b)+16))
*_i32(a,uint32(l))=gX
*_i32(a,uint32(l)+16)=dN
gY=int32(*_u8(a,uint32(b)+17))
*_i32(a,uint32(l)+4)=gY
goto bz
aB:dR=dQ
goto aC
aD:dT=dS
goto aE
ax:hb=int32(*_u16(a,uint32(b)+28))
hc=int32(*_u8(a,uint32(b)+30))
dZ=16
d0=1
*_i32(a,uint32(v))=hb|hc<<(uint(dZ)%32)+d0
hd=int32(*_u16(a,uint32(b)+31))
he=int32(*_u8(a,uint32(b)+33))
bj=hd|he<<(uint(dZ)%32)+d0
goto v
aw:g8=int32(*_u8(a,uint32(b)+25))
dX=int32(*_u8(a,uint32(b)+26))
dY=1
*_i32(a,uint32(v))=g8|dX&63<<8+dY
g9=int32(*_u8(a,uint32(b)+27))
ha=int32(*_u8(a,uint32(b)+28))
bj=g9<<2|int32(uint32(dX)>>6)|ha&15<<10+dY
goto v
at:bk=Fn11470(m,1,24)
a=m.M
hh=m.ExcPending
if hh!=0{goto a
}
h8= *_i64(a,uint32(b)+88)
*_i64(a,uint32(bk))=h8
h9= *_i64(a,uint32(b)+96)
*_i64(a,uint32(bk)+16)=h9
d1=bk
goto au
ar:bl=Fn11470(m,1,24)
a=m.M
hn=m.ExcPending
if hn!=0{goto a
}
ia= *_i64(a,uint32(p)+72)
*_i64(a,uint32(bl))=ia
ib= *_i64(a,uint32(p)+80)
*_i64(a,uint32(bl)+16)=ib
d2=bl
goto as
g:ay=bm
goto r
ac:ic=int64(*(*uint32)(unsafe.Add(a,_consts[58])))
if uint64(aC)<uint64(ic){goto bA
}
bB:ay=0
goto r
bA:hq= *(*int32)(unsafe.Add(a,_consts[55]))
d4=hq+base.I32_wrap_i64(aC)<<4
hr=int32(*_u8(a,uint32(d4)+8))
if hr!=0{bm=d4
goto g
}
goto bB
bC:bm=d3
goto g
q:d8= *_i32(a,uint32(ax)+12)
if d8!= -1{d7=d8
goto ad
}
goto bC
ae:hH= *_i32(a,uint32(bo)+16)
if hH!=2{goto f
}
hI=int32(*_u16(a,uint32(bo)+20))
if hI!=30832{goto f
}
goto af
ag:hJ= *_i32(a,uint32(bp)+16)
if hJ!=2{goto f
}
hK=int32(*_u16(a,uint32(bp)+20))
if hK!=30832{goto f
}
goto ah
ai:Fn11550(m,l1,8541551,4,base.I64_extend_i32_u(ec))
a=m.M
hO=m.ExcPending
if hO!=0{goto a
}
goto aj
ak:Fn11550(m,l1,8571368,8,base.I64_extend_i32_u(ed))
a=m.M
hP=m.ExcPending
if hP!=0{goto a
}
goto al
am:hQ=28010096
ee=0
hR=int32(*(*uint8)(unsafe.Add(a,_consts[54])))
if hR&4!=0{goto bD
}
eg= *(*int32)(unsafe.Add(a,_consts[55]))
hU= *(*int32)(unsafe.Add(a,_consts[56]))
eh= *_i32(a,uint32(eg+(hU|base.I32_wrap_i64(N))<<2))
if eh== -1{bq=ee
goto l
}
ei=eh
bE:az=ei+eg
ij= *_i64(a,uint32(az)+16)
if ij!=N{goto z
}
hV= *_i32(a,uint32(az)+24)
if hV!=0{goto z
}
aA=az
A:if aA==0{goto bF
}
hW= *_i32(a,uint32(aA))
hX= *_i32(a,uint32(hW))
aB=hX
goto h
l:aA=bq
goto A
bD:ii=int64(*(*uint32)(unsafe.Add(a,_consts[58])))
if uint64(N)<uint64(ii){goto bG
}
bH:aA=0
goto A
bG:hS= *(*int32)(unsafe.Add(a,_consts[55]))
ef=hS+base.I32_wrap_i64(N)<<4
hT=int32(*_u8(a,uint32(ef)+8))
if hT!=0{bq=ef
goto l
}
goto bH
bI:bq=ee
goto l
z:ej= *_i32(a,uint32(az)+12)
if ej!= -1{ei=ej
goto bE
}
goto bI
bF:aB=8781707
goto h
an:Fn11554(m,l1,8498397,10,ek)
a=m.M
h0=m.ExcPending
if h0!=0{goto a
}
goto ao
ap:Fn11554(m,l1,8498385,11,el)
a=m.M
h2=m.ExcPending
if h2!=0{goto a
}
Fn11415(m,c)
a=m.M
h3=m.ExcPending
if h3!=0{goto a
}
goto i
goto i
}
func Fn10094(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var jf,jg,jh,b,c,em,ji,O,jj,jk,j,k,jl,jm,en,jn int32
var eo,P,jo,b8,ep,jp,jq,eq,jr,er,Q,js,b9,es,ca,jt int32
var ju,et,R,jv,cb,eu,ev,jw,cc,aS,jx,aT,bA,jy,ew,jz int32
var cd,ex,jA,ce,ey,jB,jC,jD,jE,jF,jG,jH,jI,jJ,jK,S int32
var jL,ez,bB,jM,jN,eA,jO,cf,aU,jP,jQ,eB,T,jR,cg,eC int32
var eD,eE,U,jS,jT,jU,jV,jW,jX,ch,jY,jZ,j0,eF,j1,j2 int32
var j3,j4,V,j5,j6,eG,ci,eH,j7,j8,aV,eI,l,n,j9,ka int32
var eJ,kb,eK,W,kc,cj,eL,kd,ke,eM,kf,eN,X,kg,ck,eO int32
var cl,kh,ki,eP,Y,kj,cm,eQ,eR,kk,cn,aW,kl,aX,bC,km int32
var eS,kn,co,eT,ko,cp,eU,kp,eV,kq,cq,o,p,kr,ks,eW int32
var kt,eX,Z,ku,cr,eY,kv,kw,eZ,kx,e0,aa,ky,cs,e1,ct int32
var kz,kA,e2,ab,kB,cu,e3,e4,kC,cv,aY,kD,aZ,bD,kE,e5 int32
var kF,cw,e6,kG,cx,e7,kH,e8,ac,e9,bE,ad,bF,fa,bG,kI int32
var bH,kJ,kK,cy,kL,cz,fb,fc,fd,fe,kM,ff,cA,fg,fh,fi int32
var fj,ae,cB,kN,kO,kP,fk,bI,fl,a0,a1,kQ,fm,kR,kS,a2 int32
var f,kT,fn,kU,fo,af,fp,bJ,ag,bK,fq,bL,kV,bM,kW,kX int32
var cC,kY,cD,fr,fs,ft,fu,kZ,fv,cE,fw,fx,fy,fz,ah,cF int32
var k0,k1,k2,fA,bN,cG,a3,a4,k3,cH,k4,k5,k6,a5,fB,k7 int32
var fC,k8,a6,a7,k9,fD,la,fE,lb,fF,lc,ld,fG,fH,le,lf int32
var lg,lh,fI,fJ,fK,fL,fM,li,lj,lk,ll,cI,lm,cJ,fN,g int32
var fO,fP,fQ,e,a8,fR,fS,bO,a9,ai,fT,fU,fV,h,cK,fW int32
var ln,fX,fY,lo,fZ,lp,lq,f0,lr,f1,ls,lt,f2,lu,lv,ba int32
var f3,f4,f5,f6,bP,bb,bQ,lw,f7,lx,ly,aj,lz,lA,lB,lC int32
var lD,q,r,lE,lF,f8,lG,f9,ak,lH,cL,ga,lI,lJ,gb,lK int32
var gc,al,lL,cM,gd,cN,lM,lN,ge,am,lO,cO,gf,gg,lP,cP int32
var bc,lQ,bd,bR,lR,gh,lS,cQ,gi,lT,cR,gj,lU,lV,lW,lX int32
var lY,be,lZ,l3,gk,l4,l5,gl,l6,cS,cT,cU,l7,l8,l9,ma int32
var mb,mc,gm,s,gn,md,bS,i,gp,cV,gq,me,bT,gr,bf,cW int32
var gs,cX,mf,gt,gu,gv,mg,mh,mi,mj,mk,ml,cY,bU,gw,cZ int32
var mm,gx,c0,bg,gy,mn,mo,mp,gz,mq,mr,ms,gA,c1,mt,mu int32
var mv,gB,gC,t,mw,an,mx,my,gD,mz,mA,gE,gF,mB,gG,mC int32
var mD,bV,gH,gI,u,v,mE,mF,gJ,mG,gK,ao,mH,c2,gL,mI int32
var mJ,gM,mK,gN,ap,mL,c3,gO,c4,mM,mN,gP,aq,mO,c5,gQ int32
var gR,mP,c6,bh,mQ,bi,bW,mR,gS,mS,c7,gT,mT,c8,gU,bX int32
var mU,c9,da,gV,db,mV,dc,dd,gW,mW,mX,gX,mY,mZ,d,bY int32
var de,gY,df,m0,gZ,g0,g1,m1,m2,m3,m4,m5,m6,dg,bZ,g2 int32
var dh,m7,g3,di,bj,g4,m8,m9,na,g5,nb,nc,nd,g6,dj,w int32
var x,ne,nf,g7,ng,g8,ar,nh,dk,g9,ni,nj,ha,nk,hb,as int32
var nl,dl,hc,dm,nm,nn,hd,at,no,dn,he,hf,np,do,bk,nq int32
var bl,b0,nr,hg,ns,dp,hh,nt,dq,hi,nu,nv,nw,nx,y,z int32
var ny,nz,hj,nA,hk,au,nB,dr,hl,nC,nD,hm,nE,hn,av,nF int32
var ds,ho,dt,nG,nH,hp,aw,nI,du,hq,hr,nJ,dv,bm,nK,bn int32
var b1,nL,hs,nM,dw,ht,nN,dx,hu,nO,dy,A,B,nP,nQ,hv int32
var nR,hw,ax,nS,dz,hx,nT,nU,hy,nV,hz,ay,nW,dA,hA,dB int32
var nX,nY,hB,az,nZ,dC,hC,hD,n0,dD,bo,n1,bp,b2,n2,hE int32
var n3,dE,hF,n4,dF,hG,dG,n5,dH,dI,n6,n7,n8,n9,C,D int32
var oa,ob,hH,oc,hI,aA,od,dJ,hJ,oe,of,hK,og,hL,aB,oh int32
var dK,hM,dL,oi,oj,hN,aC,ok,dM,hO,hP,ol,dN,bq,om,br int32
var b3,on,hQ,oo,dO,hR,op,dP,hS,oq,or,os,ot,ou,E,F int32
var ov,ow,hT,ox,hU,aD,oy,dQ,hV,oz,oA,hW,oB,hX,aE,oC int32
var dR,hY,dS,oD,oE,hZ,aF,oF,dT,h0,h1,oG,dU,bs,oH,bt int32
var b4,oI,h2,oJ,dV,h3,oK,dW,h4,oL,oM,oN,oO,dX,oP,oQ int32
var oR,h5,aG,oS,dY,h6,oT,h7,oU,h8,h9,ia,aH,oV,dZ,ib int32
var ic,aI,oW,d0,id,oX,G,H,oY,oZ,ie,o0,ig,aJ,o1,d1 int32
var ih,o2,o3,ii,o4,ij,aK,o5,d2,ik,d3,o6,o7,il,aL,o8 int32
var d4,im,in,o9,d5,bu,pa,bv,b5,pb,io,pc,d6,ip,pd,d7 int32
var iq,I,J,pe,pf,ir,pg,is,aM,ph,d8,it,pi,pj,iu,pk int32
var iv,aN,pl,d9,iw,ea,pm,pn,ix,aO,po,eb,iy,iz,pp,ec int32
var bw,pq,bx,b6,pr,iA,ps,ed,iB,pt,ee,iC,K,L,pu,pv int32
var iD,pw,iE,aP,px,ef,iF,py,pz,iG,pA,iH,aQ,pB,eg,iI int32
var eh,pC,pD,iJ,aR,pE,ei,iK,iL,pF,ej,by,pG,bz,b7,pH int32
var iM,pI,ek,iN,pJ,el,iO int32
var N,iP,iQ,iR,iS,iT,iU,iV,iW,iX,iY,iZ,i0,i1,i2,i3 int64
var i4,i5,i6,i7,i8,i9,ja,jb,jc,jd,je int64
_,_=lZ,ma
jf=m.G0
jg=m.G4
if jf-jg<65536{goto ab
}
jh=m.G0
b=jh-4416
m.G0=b
c=Fn38022(m,64)
a=m.M
N=0
*_i64(a,uint32(c)+8)=N
*_i64(a,uint32(c))= -1
*_i64(a,uint32(c)+16)=N
*_i64(a,uint32(c)+24)=N
*_i64(a,uint32(c)+32)=N
*_i64(a,uint32(c)+40)=N
*_i64(a,uint32(c)+48)=N
*_i64(a,uint32(c)+56)=N
em= *_i32(a,uint32(l2)+76)
if em!=0{goto ac
}
Fn10128(m,c)
a=m.M
jk=m.ExcPending
if jk!=0{goto a
}
j=Fn38022(m,24)
a=m.M
iP=0
*_i64(a,uint32(j)+4)=iP
*_i32(a,uint32(j))=8649546
*_i64(a,uint32(j)+12)=iP
*_i32(a,uint32(j)+20)=0
k=Fn38022(m,24)
a=m.M
iQ=0
*_i64(a,uint32(k)+4)=iQ
*_i32(a,uint32(k))=8965495
*_i64(a,uint32(k)+12)=iQ
*_i32(a,uint32(k)+20)=0
jl= *_i32(a,uint32(l0))
jm= *(*int32)(unsafe.Add(a,_consts[59]))
en= *_i32(a,uint32(jm<<2)+uint32(_consts[60]))
jn=Fn37997(m,en)
a=m.M
eo=0
P=Fn38022(m,20)
a=m.M
*_i32(a,uint32(P)+4)=6
*_i32(a,uint32(P))=8530283
jo=Fn9952(m,en,jn)
a=m.M
*_i32(a,uint32(P)+16)=eo
*_i32(a,uint32(P)+12)=eo
*_i32(a,uint32(P)+8)=jo
b8=jl+8
ad:ep= *_i32(a,uint32(b8))
if ep!=0{b8=ep+12
goto ad
}
*_i32(a,uint32(b8))=P
jp= *_i32(a,uint32(l0))
jq= *(*int32)(unsafe.Add(a,_consts[61]))
eq= *_i32(a,uint32(jq<<2)+uint32(_consts[62]))
jr=Fn37997(m,eq)
a=m.M
er=0
Q=Fn38022(m,20)
a=m.M
*_i32(a,uint32(Q)+4)=6
*_i32(a,uint32(Q))=8711517
js=Fn9952(m,eq,jr)
a=m.M
*_i32(a,uint32(Q)+16)=er
*_i32(a,uint32(Q)+12)=er
*_i32(a,uint32(Q)+8)=js
b9=jp+8
ae:es= *_i32(a,uint32(b9))
if es!=0{b9=es+12
goto ae
}
*_i32(a,uint32(b9))=Q
*_i32(a,uint32(b))=3
ca=Fn9949(m,8447544,b)
a=m.M
jt=m.ExcPending
if jt!=0{goto a
}
ju=Fn37997(m,ca)
a=m.M
et=0
R=Fn38022(m,20)
a=m.M
*_i32(a,uint32(R)+4)=4
*_i32(a,uint32(R))=8984818
jv=Fn9952(m,ca,ju)
a=m.M
*_i32(a,uint32(R)+16)=et
*_i32(a,uint32(R)+12)=et
*_i32(a,uint32(R)+8)=jv
Fn38023(m,ca)
a=m.M
cb=j+8
af:eu= *_i32(a,uint32(cb))
if eu!=0{cb=eu+12
goto af
}
*_i32(a,uint32(cb))=R
ev=8561648
jw=Fn37997(m,ev)
a=m.M
cc=jw+1
aS=Fn38022(m,cc)
a=m.M
if aS==0{goto s
}
if cc==0{goto s
}
base.MemoryCopy(m,aS,ev,cc)
s:jx=Fn37997(m,aS)
a=m.M
aT=Fn38022(m,16)
a=m.M
*_i64(a,uint32(aT)+4)=1
bA= *_i32(a,uint32(k)+4)
if bA!=0{goto ag
}
ah: *_i32(a,uint32(aT)+12)=jx
*_i32(a,uint32(aT))=aS
*_i32(a,uint32(k)+4)=aT
jz=Fn38006(m,aS,9357596)
a=m.M
if jz!=0{goto ai
}
aj:cd=j+12
ak:ex= *_i32(a,uint32(cd))
if ex!=0{cd=ex+16
goto ak
}
*_i32(a,uint32(cd))=k
jA= *_i32(a,uint32(l0))
ce=jA+12
al:ey= *_i32(a,uint32(ce))
if ey!=0{ce=ey+16
goto al
}
*_i32(a,uint32(ce))=j
b:m.G0=b+4416
return
ab:base.Wasm_trap_unreachable()
for{}
c:K=Fn38022(m,24)
a=m.M
jd=0
*_i64(a,uint32(K)+4)=jd
*_i32(a,uint32(K))=8649546
*_i64(a,uint32(K)+12)=jd
*_i32(a,uint32(K)+20)=0
L=Fn38022(m,24)
a=m.M
je=0
*_i64(a,uint32(L)+4)=je
*_i32(a,uint32(L))=8965495
*_i64(a,uint32(L)+12)=je
*_i32(a,uint32(L)+20)=0
pu= *_i32(a,uint32(l0))
pv= *(*int32)(unsafe.Add(a,_consts[59]))
iD= *_i32(a,uint32(pv<<2)+uint32(_consts[60]))
pw=Fn37997(m,iD)
a=m.M
iE=0
aP=Fn38022(m,20)
a=m.M
*_i32(a,uint32(aP)+4)=6
*_i32(a,uint32(aP))=8530283
px=Fn9952(m,iD,pw)
a=m.M
*_i32(a,uint32(aP)+16)=iE
*_i32(a,uint32(aP)+12)=iE
*_i32(a,uint32(aP)+8)=px
ef=pu+8
am:iF= *_i32(a,uint32(ef))
if iF!=0{ef=iF+12
goto am
}
*_i32(a,uint32(ef))=aP
py= *_i32(a,uint32(l0))
pz= *(*int32)(unsafe.Add(a,_consts[61]))
iG= *_i32(a,uint32(pz<<2)+uint32(_consts[62]))
pA=Fn37997(m,iG)
a=m.M
iH=0
aQ=Fn38022(m,20)
a=m.M
*_i32(a,uint32(aQ)+4)=6
*_i32(a,uint32(aQ))=8711517
pB=Fn9952(m,iG,pA)
a=m.M
*_i32(a,uint32(aQ)+16)=iH
*_i32(a,uint32(aQ)+12)=iH
*_i32(a,uint32(aQ)+8)=pB
eg=py+8
an:iI= *_i32(a,uint32(eg))
if iI!=0{eg=iI+12
goto an
}
*_i32(a,uint32(eg))=aQ
*_i32(a,uint32(b)+256)=3
eh=Fn9949(m,8447544,b+256)
a=m.M
pC=m.ExcPending
if pC!=0{goto a
}
pD=Fn37997(m,eh)
a=m.M
iJ=0
aR=Fn38022(m,20)
a=m.M
*_i32(a,uint32(aR)+4)=4
*_i32(a,uint32(aR))=8984818
pE=Fn9952(m,eh,pD)
a=m.M
*_i32(a,uint32(aR)+16)=iJ
*_i32(a,uint32(aR)+12)=iJ
*_i32(a,uint32(aR)+8)=pE
Fn38023(m,eh)
a=m.M
ei=K+8
ao:iK= *_i32(a,uint32(ei))
if iK!=0{ei=iK+12
goto ao
}
*_i32(a,uint32(ei))=aR
iL=8561648
pF=Fn37997(m,iL)
a=m.M
ej=pF+1
by=Fn38022(m,ej)
a=m.M
if by==0{goto t
}
if ej==0{goto t
}
base.MemoryCopy(m,by,iL,ej)
t:pG=Fn37997(m,by)
a=m.M
bz=Fn38022(m,16)
a=m.M
*_i64(a,uint32(bz)+4)=1
b7= *_i32(a,uint32(L)+4)
if b7!=0{goto ap
}
aq: *_i32(a,uint32(bz)+12)=pG
*_i32(a,uint32(bz))=by
*_i32(a,uint32(L)+4)=bz
pI=Fn38006(m,by,9357596)
a=m.M
if pI!=0{goto ar
}
as:ek=K+12
at:iN= *_i32(a,uint32(ek))
if iN!=0{ek=iN+16
goto at
}
*_i32(a,uint32(ek))=L
pJ= *_i32(a,uint32(l0))
el=pJ+12
au:iO= *_i32(a,uint32(el))
if iO!=0{el=iO+16
goto au
}
*_i32(a,uint32(el))=K
goto b
av:I=Fn38022(m,24)
a=m.M
jb=0
*_i64(a,uint32(I)+4)=jb
*_i32(a,uint32(I))=8649546
*_i64(a,uint32(I)+12)=jb
*_i32(a,uint32(I)+20)=0
J=Fn38022(m,24)
a=m.M
jc=0
*_i64(a,uint32(J)+4)=jc
*_i32(a,uint32(J))=8965495
*_i64(a,uint32(J)+12)=jc
*_i32(a,uint32(J)+20)=0
pe= *_i32(a,uint32(l0))
pf= *(*int32)(unsafe.Add(a,_consts[59]))
ir= *_i32(a,uint32(pf<<2)+uint32(_consts[60]))
pg=Fn37997(m,ir)
a=m.M
is=0
aM=Fn38022(m,20)
a=m.M
*_i32(a,uint32(aM)+4)=6
*_i32(a,uint32(aM))=8530283
ph=Fn9952(m,ir,pg)
a=m.M
*_i32(a,uint32(aM)+16)=is
*_i32(a,uint32(aM)+12)=is
*_i32(a,uint32(aM)+8)=ph
d8=pe+8
aw:it= *_i32(a,uint32(d8))
if it!=0{d8=it+12
goto aw
}
*_i32(a,uint32(d8))=aM
pi= *_i32(a,uint32(l0))
pj= *(*int32)(unsafe.Add(a,_consts[61]))
iu= *_i32(a,uint32(pj<<2)+uint32(_consts[62]))
pk=Fn37997(m,iu)
a=m.M
iv=0
aN=Fn38022(m,20)
a=m.M
*_i32(a,uint32(aN)+4)=6
*_i32(a,uint32(aN))=8711517
pl=Fn9952(m,iu,pk)
a=m.M
*_i32(a,uint32(aN)+16)=iv
*_i32(a,uint32(aN)+12)=iv
*_i32(a,uint32(aN)+8)=pl
d9=pi+8
ax:iw= *_i32(a,uint32(d9))
if iw!=0{d9=iw+12
goto ax
}
*_i32(a,uint32(d9))=aN
*_i32(a,uint32(b)+272)=3
ea=Fn9949(m,8447544,b+272)
a=m.M
pm=m.ExcPending
if pm!=0{goto a
}
pn=Fn37997(m,ea)
a=m.M
ix=0
aO=Fn38022(m,20)
a=m.M
*_i32(a,uint32(aO)+4)=4
*_i32(a,uint32(aO))=8984818
po=Fn9952(m,ea,pn)
a=m.M
*_i32(a,uint32(aO)+16)=ix
*_i32(a,uint32(aO)+12)=ix
*_i32(a,uint32(aO)+8)=po
Fn38023(m,ea)
a=m.M
eb=I+8
ay:iy= *_i32(a,uint32(eb))
if iy!=0{eb=iy+12
goto ay
}
*_i32(a,uint32(eb))=aO
iz=8561648
pp=Fn37997(m,iz)
a=m.M
ec=pp+1
bw=Fn38022(m,ec)
a=m.M
if bw==0{goto u
}
if ec==0{goto u
}
base.MemoryCopy(m,bw,iz,ec)
u:pq=Fn37997(m,bw)
a=m.M
bx=Fn38022(m,16)
a=m.M
*_i64(a,uint32(bx)+4)=1
b6= *_i32(a,uint32(J)+4)
if b6!=0{goto az
}
aA: *_i32(a,uint32(bx)+12)=pq
*_i32(a,uint32(bx))=bw
*_i32(a,uint32(J)+4)=bx
ps=Fn38006(m,bw,9357596)
a=m.M
if ps!=0{goto aB
}
aC:ed=I+12
aD:iB= *_i32(a,uint32(ed))
if iB!=0{ed=iB+16
goto aD
}
*_i32(a,uint32(ed))=J
pt= *_i32(a,uint32(l0))
ee=pt+12
aE:iC= *_i32(a,uint32(ee))
if iC!=0{ee=iC+16
goto aE
}
*_i32(a,uint32(ee))=I
goto b
aF:Fn10128(m,c)
a=m.M
oX=m.ExcPending
if oX!=0{goto a
}
G=Fn38022(m,24)
a=m.M
i9=0
*_i64(a,uint32(G)+4)=i9
*_i32(a,uint32(G))=8649546
*_i64(a,uint32(G)+12)=i9
*_i32(a,uint32(G)+20)=0
H=Fn38022(m,24)
a=m.M
ja=0
*_i64(a,uint32(H)+4)=ja
*_i32(a,uint32(H))=8965495
*_i64(a,uint32(H)+12)=ja
*_i32(a,uint32(H)+20)=0
oY= *_i32(a,uint32(l0))
oZ= *(*int32)(unsafe.Add(a,_consts[59]))
ie= *_i32(a,uint32(oZ<<2)+uint32(_consts[60]))
o0=Fn37997(m,ie)
a=m.M
ig=0
aJ=Fn38022(m,20)
a=m.M
*_i32(a,uint32(aJ)+4)=6
*_i32(a,uint32(aJ))=8530283
o1=Fn9952(m,ie,o0)
a=m.M
*_i32(a,uint32(aJ)+16)=ig
*_i32(a,uint32(aJ)+12)=ig
*_i32(a,uint32(aJ)+8)=o1
d1=oY+8
aG:ih= *_i32(a,uint32(d1))
if ih!=0{d1=ih+12
goto aG
}
*_i32(a,uint32(d1))=aJ
o2= *_i32(a,uint32(l0))
o3= *(*int32)(unsafe.Add(a,_consts[61]))
ii= *_i32(a,uint32(o3<<2)+uint32(_consts[62]))
o4=Fn37997(m,ii)
a=m.M
ij=0
aK=Fn38022(m,20)
a=m.M
*_i32(a,uint32(aK)+4)=6
*_i32(a,uint32(aK))=8711517
o5=Fn9952(m,ii,o4)
a=m.M
*_i32(a,uint32(aK)+16)=ij
*_i32(a,uint32(aK)+12)=ij
*_i32(a,uint32(aK)+8)=o5
d2=o2+8
aH:ik= *_i32(a,uint32(d2))
if ik!=0{d2=ik+12
goto aH
}
*_i32(a,uint32(d2))=aK
*_i32(a,uint32(b)+288)=3
d3=Fn9949(m,8447544,b+288)
a=m.M
o6=m.ExcPending
if o6!=0{goto a
}
o7=Fn37997(m,d3)
a=m.M
il=0
aL=Fn38022(m,20)
a=m.M
*_i32(a,uint32(aL)+4)=4
*_i32(a,uint32(aL))=8984818
o8=Fn9952(m,d3,o7)
a=m.M
*_i32(a,uint32(aL)+16)=il
*_i32(a,uint32(aL)+12)=il
*_i32(a,uint32(aL)+8)=o8
Fn38023(m,d3)
a=m.M
d4=G+8
aI:im= *_i32(a,uint32(d4))
if im!=0{d4=im+12
goto aI
}
*_i32(a,uint32(d4))=aL
in=8561648
o9=Fn37997(m,in)
a=m.M
d5=o9+1
bu=Fn38022(m,d5)
a=m.M
if bu==0{goto v
}
if d5==0{goto v
}
base.MemoryCopy(m,bu,in,d5)
v:pa=Fn37997(m,bu)
a=m.M
bv=Fn38022(m,16)
a=m.M
*_i64(a,uint32(bv)+4)=1
b5= *_i32(a,uint32(H)+4)
if b5!=0{goto aJ
}
aK: *_i32(a,uint32(bv)+12)=pa
*_i32(a,uint32(bv))=bu
*_i32(a,uint32(H)+4)=bv
pc=Fn38006(m,bu,9357596)
a=m.M
if pc!=0{goto aL
}
aM:d6=G+12
aN:ip= *_i32(a,uint32(d6))
if ip!=0{d6=ip+16
goto aN
}
*_i32(a,uint32(d6))=H
pd= *_i32(a,uint32(l0))
d7=pd+12
aO:iq= *_i32(a,uint32(d7))
if iq!=0{d7=iq+16
goto aO
}
*_i32(a,uint32(d7))=G
goto b
d:jL= *_i32(a,uint32(S))
*_i32(a,uint32(c)+4)=jL
ez= *_i32(a,uint32(l2)+72)
if ez!=0{goto aP
}
aQ:eD= *_i32(a,uint32(l2)+56)
if eD==0{goto k
}
eE= *_i32(a,uint32(l2)+28)
if eE==0{goto k
}
U= *_i32(a,uint32(eD)+8)
jS=int32(*_u8(a,uint32(U)))
switch jS-37{case 0:goto aR
default:goto c
case 24:goto aS
case 25:goto aT
}
aU:jB= *(*int32)(unsafe.Add(a,_consts[63]))
jC=Fn37990(m,jB,O)
a=m.M
if jC==0{S=27827432
goto d
}
jD= *(*int32)(unsafe.Add(a,_consts[64]))
jE=Fn37990(m,jD,O)
a=m.M
if jE==0{S=27827440
goto d
}
jF= *(*int32)(unsafe.Add(a,_consts[65]))
jG=Fn37990(m,jF,O)
a=m.M
if jG==0{S=27827448
goto d
}
jH= *(*int32)(unsafe.Add(a,_consts[66]))
jI=Fn37990(m,jH,O)
a=m.M
if jI==0{S=27827456
goto d
}
jJ= *(*int32)(unsafe.Add(a,_consts[67]))
jK=Fn37990(m,jJ,O)
a=m.M
if jK!=0{goto aF
}
S=27827464
goto d
ac:ji= *(*int32)(unsafe.Add(a,_consts[68]))
O= *_i32(a,uint32(em)+8)
jj=Fn37990(m,ji,O)
a=m.M
if jj!=0{goto aU
}
S=27827424
goto d
a:return
ag:jy= *_i32(a,uint32(bA)+4)
if jy==0{goto w
}
ew= *_i32(a,uint32(bA))
if ew==0{goto w
}
Fn38023(m,ew)
a=m.M
w:Fn38023(m,bA)
a=m.M
goto ah
ai: *_i32(a,uint32(aT)+8)=1
goto aj
aP:bB= *_i32(a,uint32(ez)+8)
jM=Fn37990(m,bB,9066992)
a=m.M
if jM!=0{goto aV
}
eA=0
aW: *_i32(a,uint32(c)+44)=eA
jO=Fn37997(m,bB)
a=m.M
cf=jO+1
aU=Fn38022(m,cf)
a=m.M
if aU==0{goto x
}
if cf==0{goto x
}
base.MemoryCopy(m,aU,bB,cf)
x:jP= *_i32(a,uint32(l0))
jQ=Fn37997(m,aU)
a=m.M
eB=0
T=Fn38022(m,20)
a=m.M
*_i32(a,uint32(T)+4)=5
*_i32(a,uint32(T))=8892664
jR=Fn9952(m,aU,jQ)
a=m.M
*_i32(a,uint32(T)+16)=eB
*_i32(a,uint32(T)+12)=eB
*_i32(a,uint32(T)+8)=jR
Fn38023(m,aU)
a=m.M
cg=jP+8
aX:eC= *_i32(a,uint32(cg))
if eC!=0{cg=eC+12
goto aX
}
*_i32(a,uint32(cg))=T
goto aQ
aV:jN=Fn37990(m,bB,9065878)
a=m.M
if jN!=0{goto av
}
eA=1
goto aW
k:eF= *_i32(a,uint32(l2)+68)
if eF!=0{goto aY
}
aZ:j4= *_i32(a,uint32(l2)+76)
V= *_i32(a,uint32(j4)+8)
j5=Fn37990(m,V,8928476)
a=m.M
if j5!=0{goto a0
}
a1:eG=0
*_i32(a,uint32(b)+uint32(_consts[69]))=eG
ci= *(*int32)(unsafe.Add(a,_consts[70]))
eH= *_i32(a,uint32(ci)+4)
if eH!=0{goto a2
}
aV=eG
a3:eI= *_i32(a,uint32(l2)+52)
if eI==0{goto a4
}
kp= *_i32(a,uint32(eI)+8)
eV=Fn37981(m,kp,0,10)
a=m.M
kq=m.ExcPending
if kq!=0{goto a
}
*_i32(a,uint32(c)+36)=eV
*_i32(a,uint32(c)+32)=eV
cq= *_i32(a,uint32(l2)+20)
if cq==0{goto a5
}
kS= *_i32(a,uint32(cq)+8)
a2= *_i32(a,uint32(cq))
f=Fn11462(m,(a2+28)&-8)
a=m.M
kT=m.ExcPending
if kT!=0{goto a
}
*_i32(a,uint32(f)+16)=a2
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
fn=f+20
if a2!=0{goto a6
}
a7:kU=0
*_u8(a,uint32(a2+fn))=uint8(kU)
fo=f+20
af=Fn37993(m,fo)
a=m.M
fp=Fn37997(m,af)
a=m.M
if fp!=0{goto a8
}
fy=af
a9:fz=0
*_u8(a,uint32(fy))=uint8(fz)
ah=Fn38006(m,af,9439286)
a=m.M
if ah==fz{bN=fo
goto l
}
cF=ah+7
k0=int32(*_u8(a,uint32(ah)+7))
if k0!=47{bN=cF
goto l
}
k1=int32(*_u8(a,uint32(ah)+8))
if k1==0{bN=cF
goto l
}
k2=int32(*_u8(a,uint32(ah)+9))
if k2==58{goto ba
}
fA=cF
bb:bN=fA
l:cG=Fn37993(m,bN)
a=m.M
Fn38023(m,af)
a=m.M
a3=Fn37997(m,cG)
a=m.M
a4=Fn11462(m,(a3+28)&-8)
a=m.M
k3=m.ExcPending
if k3!=0{goto a
}
*_i32(a,uint32(a4)+16)=a3
*_i64(a,uint32(a4)+8)=0
*_i64(a,uint32(a4))=94489280513
cH=a4+20
if a3!=0{goto bc
}
bd:k4=0
*_u8(a,uint32(a3+cH))=uint8(k4)
*_i32(a,uint32(c)+28)=a4
k5=Fn13814(m,cH,b+304)
a=m.M
k6=m.ExcPending
if k6!=0{goto a
}
if k5!=0{goto be
}
bf:fE= *_i32(a,uint32(f)+4)
if fE&64!=0{goto m
}
lb= *_i32(a,uint32(f))
fF=lb-1
*_i32(a,uint32(f))=fF
if fF!=0{goto m
}
if fE&128!=0{goto bg
}
Fn11415(m,f)
a=m.M
lc=m.ExcPending
if lc!=0{goto a
}
m:Fn38023(m,cG)
a=m.M
bh:Fn10087(m,c)
a=m.M
ld=m.ExcPending
if ld!=0{goto a
}
fG= *_i32(a,uint32(c)+28)
if fG==0{goto n
}
fH=fG+20
le=Fn38006(m,fH,9439340)
a=m.M
if le!=0{goto n
}
lf=Fn14104(m,fH,b+304)
a=m.M
lg=m.ExcPending
if lg!=0{goto a
}
if lf==0{goto n
}
lh= *_i32(a,uint32(c)+28)
fI= *(*int32)(unsafe.Add(a,_consts[0]))
fJ= *(*int32)(unsafe.Add(a,_consts[71]))
if fJ==0{goto bi
}
fL=fJ
bj:if uint32(fI)<=76{goto bk
}
fM=0
bl:li=int32(*_u16(a,uint32(fM<<1)+uint32(_consts[72])))
lj= *_i32(a,uint32(fL)+20)
lk=Fn37851(m,li+26781896,lj)
a=m.M
*_i32(a,uint32(b)+116)=lk
*_i32(a,uint32(b)+112)=lh+20
Fn9927(m,2,3,9302915,9497996,b+112)
a=m.M
ll=m.ExcPending
if ll!=0{goto a
}
n:cI= *_i32(a,uint32(l2)+104)
if cI!=0{goto bm
}
bn:lx= *_i32(a,uint32(c)+28)
ly= *_i32(a,uint32(c)+32)
*_i32(a,uint32(b)+100)=ly
*_i32(a,uint32(b)+96)=lx+20
aj=Fn9949(m,8442332,b+96)
a=m.M
lz=m.ExcPending
if lz!=0{goto a
}
*_i32(a,uint32(b)+304)=0
lA= *_i32(a,uint32(l1)+24)
Fn9891(m,lA,b+304,7712,aj)
a=m.M
lB=m.ExcPending
if lB!=0{goto a
}
lC= *_i32(a,uint32(b)+304)
if lC!=0{goto bo
}
lU= *_i32(a,uint32(l2)+76)
lV= *_i32(a,uint32(lU)+8)
lW=Fn37990(m,lV,8928476)
a=m.M
if lW==0{goto bp
}
be=Fn38022(m,12)
a=m.M
lZ=28082148
l3= *(*int32)(unsafe.Add(a,_consts[73]))
gk=1
*(*int32)(unsafe.Add(a,_consts[73]))=l3+gk
l4=Fn14000(m)
a=m.M
*_i32(a,uint32(be)+4)=2
l5= *(*int32)(unsafe.Add(a,_consts[73]))
gl=l5+base.I32_wrap_i64(base.I64_extend_i32_s(l4))&131071*10000
*_i32(a,uint32(be))=gl
l6=Fn37997(m,aj)
a=m.M
cS=l6+gk
cT=Fn38022(m,cS)
a=m.M
if cT==0{goto y
}
if cS==0{goto y
}
base.MemoryCopy(m,cT,aj,cS)
y: *_i32(a,uint32(be)+8)=cT
*_i32(a,uint32(b)+64)=gl
cU=Fn9949(m,8442666,b- -64)
a=m.M
l7=m.ExcPending
if l7!=0{goto a
}
l8= *_i32(a,uint32(l1)+24)
l9=Fn37997(m,cU)
a=m.M
ma=Fn9887(m,l8,cU,l9,be)
a=m.M
mb=m.ExcPending
if mb!=0{goto a
}
Fn38023(m,cU)
a=m.M
mc= *_i32(a,uint32(be))
gm=mc
bq: *_i32(a,uint32(c))=gm
Fn38023(m,aj)
a=m.M
s= *_i32(a,uint32(l1)+40)
gn= *_i32(a,uint32(s)+4)
if gn==0{goto br
}
bS=gn
bs:i=Fn38022(m,12)
a=m.M
*_i32(a,uint32(i))=c
gp= *_i32(a,uint32(s)+12)
if gp==0{goto bt
}
*_i32(a,uint32(i)+4)=bS
cV= *_i32(a,uint32(bS)+8)
*_i32(a,uint32(i)+8)=cV
if cV!=0{goto bu
}
gq=s
bv: *_i32(a,uint32(gq)+4)=i
*_i32(a,uint32(bS)+8)=i
bw: *_i32(a,uint32(s)+12)=gp+1
me= *(*int32)(unsafe.Add(a,_consts[74]))
if me==0{goto z
}
bT= *(*int32)(unsafe.Add(a,_consts[75]))
gr= *_i32(a,uint32(c)+28)
bf=gr+20
cW= *_i32(a,uint32(gr)+16)
if bf!=0{goto bx
}
mj= *_i32(a,uint32(bT))
mk= *_i32(a,uint32(bT)+12)
ml=base.I32_rem_u_s(int32(-1237862857),mk)
cY=0
bU=0
gw=mj+ml<<2
by:cZ=0
mm= *_i32(a,uint32(gw))
gx= *_i32(a,uint32(mm))
if gx==cZ{c1=cZ
goto A
}
c0=gx
bz:bg= *_i32(a,uint32(c0))
gy= *_i32(a,uint32(bg)+12)
if bf==0{goto bA
}
if gy==1{goto e
}
mo= *_i32(a,uint32(bg)+8)
if cY!=mo{goto e
}
mp=int32(*_u8(a,uint32(bU)))
gz= *_i32(a,uint32(bg)+4)
mq=int32(*_u8(a,uint32(gz)))
if mp!=mq{goto e
}
mr=Fn37983(m,bU,gz,cY)
a=m.M
if mr!=0{goto e
}
bB:ms= *_i32(a,uint32(bg))
*_i32(a,uint32(b+304))=ms
c1=1
A:if c1==0{goto z
}
mt= *_i32(a,uint32(b)+304)
Fn10086(m,l1,mt,c)
a=m.M
mu=m.ExcPending
if mu!=0{goto a
}
z:if aV==0{goto g
}
mv= *(*int32)(unsafe.Add(a,_consts[70]))
gB= *_i32(a,uint32(mv)+4)
if gB==0{goto g
}
gC=gB
t=aV
bC:mw=m.G0
an=mw-16
m.G0=an
mx=int32(*_u8(a,uint32(t)+55))
if mx==0{goto bD
}
bE:m.G0=an+16
gG=gC-1
if gG!=0{gC=gG
t=t-160
goto bC
}
g:oO= *_i32(a,uint32(c))
*_i32(a,uint32(b)+48)=oO
dX=Fn9949(m,8442666,b+48)
a=m.M
oP=m.ExcPending
if oP!=0{goto a
}
oQ= *_i32(a,uint32(l0))
oR=Fn37997(m,dX)
a=m.M
h5=0
aG=Fn38022(m,20)
a=m.M
*_i32(a,uint32(aG)+4)=2
*_i32(a,uint32(aG))=9021539
oS=Fn9952(m,dX,oR)
a=m.M
*_i32(a,uint32(aG)+16)=h5
*_i32(a,uint32(aG)+12)=h5
*_i32(a,uint32(aG)+8)=oS
Fn38023(m,dX)
a=m.M
dY=oQ+8
bF:h6= *_i32(a,uint32(dY))
if h6!=0{dY=h6+12
goto bF
}
*_i32(a,uint32(dY))=aG
oT= *(*int32)(unsafe.Add(a,_consts[74]))
if oT==0{goto b
}
h7= *_i32(a,uint32(l0))
oU= *_i32(a,uint32(c)+8)
if oU==1{goto bG
}
ic=0
aI=Fn38022(m,20)
a=m.M
*_i32(a,uint32(aI)+4)=8
*_i32(a,uint32(aI))=9026246
oW=Fn9952(m,9026224,10)
a=m.M
*_i32(a,uint32(aI)+16)=ic
*_i32(a,uint32(aI)+12)=ic
*_i32(a,uint32(aI)+8)=oW
d0=h7+8
bH:id= *_i32(a,uint32(d0))
if id!=0{d0=id+12
goto bH
}
*_i32(a,uint32(d0))=aI
goto b
o: *_i32(a,uint32(c)+60)=ch
jY= *_i32(a,uint32(eE)+8)
jZ=Fn37981(m,jY,0,10)
a=m.M
j0=m.ExcPending
if j0!=0{goto a
}
*_i32(a,uint32(c)+56)=jZ
goto k
aR:jX=int32(*_u8(a,uint32(U)+1))
if jX!=0{goto c
}
ch=3
goto o
aS:jV=int32(*_u8(a,uint32(U)+1))
if jV!=61{goto c
}
jW=int32(*_u8(a,uint32(U)+2))
if jW!=0{goto c
}
ch=2
goto o
aT:jT=int32(*_u8(a,uint32(U)+1))
if jT!=61{goto c
}
jU=int32(*_u8(a,uint32(U)+2))
if jU!=0{goto c
}
ch=1
goto o
aY:j1= *_i32(a,uint32(eF)+8)
j2=Fn37981(m,j1,0,10)
a=m.M
j3=m.ExcPending
if j3!=0{goto a
}
*_i32(a,uint32(c)+48)=j2
goto aZ
bI:mC=Fn37990(m,V,8796494)
a=m.M
if mC!=0{goto bJ
}
bV=4
bK: *_i32(a,uint32(c)+24)=bV
gH=0
*_i32(a,uint32(b)+304)=gH
gI= *_i32(a,uint32(l2)+48)
if gI==gH{goto bL
}
bX= *_i32(a,uint32(gI)+8)
mU=Fn37997(m,bX)
a=m.M
c9=mU+1
da=Fn38022(m,c9)
a=m.M
if da==0{goto B
}
if c9==0{goto B
}
base.MemoryCopy(m,da,bX,c9)
B: *_i32(a,uint32(c)+16)=da
gV= *_i32(a,uint32(l2))
if gV!=0{goto bM
}
*_i32(a,uint32(b)+180)=bX
if bV&4!=0{goto bN
}
gX=82
bO: *_i32(a,uint32(b)+176)=gX
mY=Fn9949(m,8609645,b+176)
a=m.M
mZ=m.ExcPending
if mZ!=0{goto a
}
d=mY
bP:bY= *_i32(a,uint32(l1)+28)
de=Fn37997(m,d)
a=m.M
if d!=0{goto bQ
}
m4= *_i32(a,uint32(bY))
m5= *_i32(a,uint32(bY)+12)
m6=base.I32_rem_u_s(int32(-1237862857),m5)
dg=0
bZ=0
g2=m4+m6<<2
bR:dh=0
m7= *_i32(a,uint32(g2))
g3= *_i32(a,uint32(m7))
if g3==dh{dj=dh
goto C
}
di=g3
bS:bj= *_i32(a,uint32(di))
g4= *_i32(a,uint32(bj)+12)
if d==0{goto bT
}
if g4==1{goto f
}
m9= *_i32(a,uint32(bj)+8)
if dg!=m9{goto f
}
na=int32(*_u8(a,uint32(bZ)))
g5= *_i32(a,uint32(bj)+4)
nb=int32(*_u8(a,uint32(g5)))
if na!=nb{goto f
}
nc=Fn37983(m,bZ,g5,dg)
a=m.M
if nc!=0{goto f
}
bU:nd= *_i32(a,uint32(bj))
*_i32(a,uint32(b+304))=nd
dj=1
C:if dj!=0{goto bV
}
nu= *_i32(a,uint32(l1)+28)
nv=Fn37997(m,d)
a=m.M
nw=Fn9887(m,nu,d,nv,c)
a=m.M
nx=m.ExcPending
if nx!=0{goto a
}
if nw!=0{goto bW
}
Fn38023(m,d)
a=m.M
y=Fn38022(m,24)
a=m.M
i1=0
*_i64(a,uint32(y)+4)=i1
*_i32(a,uint32(y))=8649546
*_i64(a,uint32(y)+12)=i1
*_i32(a,uint32(y)+20)=0
z=Fn38022(m,24)
a=m.M
i2=0
*_i64(a,uint32(z)+4)=i2
*_i32(a,uint32(z))=8965495
*_i64(a,uint32(z)+12)=i2
*_i32(a,uint32(z)+20)=0
ny= *_i32(a,uint32(l0))
nz= *(*int32)(unsafe.Add(a,_consts[59]))
hj= *_i32(a,uint32(nz<<2)+uint32(_consts[60]))
nA=Fn37997(m,hj)
a=m.M
hk=0
au=Fn38022(m,20)
a=m.M
*_i32(a,uint32(au)+4)=6
*_i32(a,uint32(au))=8530283
nB=Fn9952(m,hj,nA)
a=m.M
*_i32(a,uint32(au)+16)=hk
*_i32(a,uint32(au)+12)=hk
*_i32(a,uint32(au)+8)=nB
dr=ny+8
bX:hl= *_i32(a,uint32(dr))
if hl!=0{dr=hl+12
goto bX
}
*_i32(a,uint32(dr))=au
nC= *_i32(a,uint32(l0))
nD= *(*int32)(unsafe.Add(a,_consts[61]))
hm= *_i32(a,uint32(nD<<2)+uint32(_consts[62]))
nE=Fn37997(m,hm)
a=m.M
hn=0
av=Fn38022(m,20)
a=m.M
*_i32(a,uint32(av)+4)=6
*_i32(a,uint32(av))=8711517
nF=Fn9952(m,hm,nE)
a=m.M
*_i32(a,uint32(av)+16)=hn
*_i32(a,uint32(av)+12)=hn
*_i32(a,uint32(av)+8)=nF
ds=nC+8
bY:ho= *_i32(a,uint32(ds))
if ho!=0{ds=ho+12
goto bY
}
*_i32(a,uint32(ds))=av
*_i32(a,uint32(b)+144)=200
dt=Fn9949(m,8447544,b+144)
a=m.M
nG=m.ExcPending
if nG!=0{goto a
}
nH=Fn37997(m,dt)
a=m.M
hp=0
aw=Fn38022(m,20)
a=m.M
*_i32(a,uint32(aw)+4)=4
*_i32(a,uint32(aw))=8984818
nI=Fn9952(m,dt,nH)
a=m.M
*_i32(a,uint32(aw)+16)=hp
*_i32(a,uint32(aw)+12)=hp
*_i32(a,uint32(aw)+8)=nI
Fn38023(m,dt)
a=m.M
du=y+8
bZ:hq= *_i32(a,uint32(du))
if hq!=0{du=hq+12
goto bZ
}
*_i32(a,uint32(du))=aw
hr=8510267
nJ=Fn37997(m,hr)
a=m.M
dv=nJ+1
bm=Fn38022(m,dv)
a=m.M
if bm==0{goto D
}
if dv==0{goto D
}
base.MemoryCopy(m,bm,hr,dv)
D:nK=Fn37997(m,bm)
a=m.M
bn=Fn38022(m,16)
a=m.M
*_i64(a,uint32(bn)+4)=1
b1= *_i32(a,uint32(z)+4)
if b1!=0{goto b0
}
b1: *_i32(a,uint32(bn)+12)=nK
*_i32(a,uint32(bn))=bm
*_i32(a,uint32(z)+4)=bn
nM=Fn38006(m,bm,9357596)
a=m.M
if nM!=0{goto b2
}
b3:dw=y+12
b4:ht= *_i32(a,uint32(dw))
if ht!=0{dw=ht+16
goto b4
}
*_i32(a,uint32(dw))=z
nN= *_i32(a,uint32(l0))
dx=nN+12
b5:hu= *_i32(a,uint32(dx))
if hu!=0{dx=hu+16
goto b5
}
*_i32(a,uint32(dx))=y
goto b
a0:j6=Fn37990(m,V,8802722)
a=m.M
if j6!=0{goto bI
}
goto a1
a2:j7= *_i32(a,uint32(ci)+12)
j8= *_i32(a,uint32(ci)+8)
aV=j7+j8*(eH-1)
goto a3
a4:l=Fn38022(m,24)
a=m.M
iR=0
*_i64(a,uint32(l)+4)=iR
*_i32(a,uint32(l))=8649546
*_i64(a,uint32(l)+12)=iR
*_i32(a,uint32(l)+20)=0
n=Fn38022(m,24)
a=m.M
iS=0
*_i64(a,uint32(n)+4)=iS
*_i32(a,uint32(n))=8965495
*_i64(a,uint32(n)+12)=iS
*_i32(a,uint32(n)+20)=0
j9= *_i32(a,uint32(l0))
ka= *(*int32)(unsafe.Add(a,_consts[59]))
eJ= *_i32(a,uint32(ka<<2)+uint32(_consts[60]))
kb=Fn37997(m,eJ)
a=m.M
eK=0
W=Fn38022(m,20)
a=m.M
*_i32(a,uint32(W)+4)=6
*_i32(a,uint32(W))=8530283
kc=Fn9952(m,eJ,kb)
a=m.M
*_i32(a,uint32(W)+16)=eK
*_i32(a,uint32(W)+12)=eK
*_i32(a,uint32(W)+8)=kc
cj=j9+8
b6:eL= *_i32(a,uint32(cj))
if eL!=0{cj=eL+12
goto b6
}
*_i32(a,uint32(cj))=W
kd= *_i32(a,uint32(l0))
ke= *(*int32)(unsafe.Add(a,_consts[61]))
eM= *_i32(a,uint32(ke<<2)+uint32(_consts[62]))
kf=Fn37997(m,eM)
a=m.M
eN=0
X=Fn38022(m,20)
a=m.M
*_i32(a,uint32(X)+4)=6
*_i32(a,uint32(X))=8711517
kg=Fn9952(m,eM,kf)
a=m.M
*_i32(a,uint32(X)+16)=eN
*_i32(a,uint32(X)+12)=eN
*_i32(a,uint32(X)+8)=kg
ck=kd+8
b7:eO= *_i32(a,uint32(ck))
if eO!=0{ck=eO+12
goto b7
}
*_i32(a,uint32(ck))=X
*_i32(a,uint32(b)+16)=3
cl=Fn9949(m,8447544,b+16)
a=m.M
kh=m.ExcPending
if kh!=0{goto a
}
ki=Fn37997(m,cl)
a=m.M
eP=0
Y=Fn38022(m,20)
a=m.M
*_i32(a,uint32(Y)+4)=4
*_i32(a,uint32(Y))=8984818
kj=Fn9952(m,cl,ki)
a=m.M
*_i32(a,uint32(Y)+16)=eP
*_i32(a,uint32(Y)+12)=eP
*_i32(a,uint32(Y)+8)=kj
Fn38023(m,cl)
a=m.M
cm=l+8
b8:eQ= *_i32(a,uint32(cm))
if eQ!=0{cm=eQ+12
goto b8
}
*_i32(a,uint32(cm))=Y
eR=8561648
kk=Fn37997(m,eR)
a=m.M
cn=kk+1
aW=Fn38022(m,cn)
a=m.M
if aW==0{goto E
}
if cn==0{goto E
}
base.MemoryCopy(m,aW,eR,cn)
E:kl=Fn37997(m,aW)
a=m.M
aX=Fn38022(m,16)
a=m.M
*_i64(a,uint32(aX)+4)=1
bC= *_i32(a,uint32(n)+4)
if bC!=0{goto b9
}
ca: *_i32(a,uint32(aX)+12)=kl
*_i32(a,uint32(aX))=aW
*_i32(a,uint32(n)+4)=aX
kn=Fn38006(m,aW,9357596)
a=m.M
if kn!=0{goto cb
}
cc:co=l+12
cd:eT= *_i32(a,uint32(co))
if eT!=0{co=eT+16
goto cd
}
*_i32(a,uint32(co))=n
ko= *_i32(a,uint32(l0))
cp=ko+12
ce:eU= *_i32(a,uint32(cp))
if eU!=0{cp=eU+16
goto ce
}
*_i32(a,uint32(cp))=l
goto b
b9:km= *_i32(a,uint32(bC)+4)
if km==0{goto F
}
eS= *_i32(a,uint32(bC))
if eS==0{goto F
}
Fn38023(m,eS)
a=m.M
F:Fn38023(m,bC)
a=m.M
goto ca
cb: *_i32(a,uint32(aX)+8)=1
goto cc
a5:if aV==0{goto cf
}
kH= *_i32(a,uint32(aV)+72)
e8=kH+20
ac=Fn37993(m,e8)
a=m.M
e9=Fn37997(m,ac)
a=m.M
if e9!=0{goto cg
}
fi=ac
ch:fj=0
*_u8(a,uint32(fi))=uint8(fj)
ae=Fn38006(m,ac,9439286)
a=m.M
if ae==fj{bI=e8
goto p
}
cB=ae+7
kN=int32(*_u8(a,uint32(ae)+7))
if kN!=47{bI=cB
goto p
}
kO=int32(*_u8(a,uint32(ae)+8))
if kO==0{bI=cB
goto p
}
kP=int32(*_u8(a,uint32(ae)+9))
if kP==58{goto ci
}
fk=cB
cj:bI=fk
p:fl=Fn37993(m,bI)
a=m.M
Fn38023(m,ac)
a=m.M
a0=Fn37997(m,fl)
a=m.M
a1=Fn11462(m,(a0+28)&-8)
a=m.M
kQ=m.ExcPending
if kQ!=0{goto a
}
*_i32(a,uint32(a1)+16)=a0
*_i64(a,uint32(a1)+8)=0
*_i64(a,uint32(a1))=94489280513
fm=a1+20
if a0!=0{goto ck
}
cl:kR=0
*_u8(a,uint32(a0+fm))=uint8(kR)
*_i32(a,uint32(c)+28)=a1
goto bh
cf:o=Fn38022(m,24)
a=m.M
iT=0
*_i64(a,uint32(o)+4)=iT
*_i32(a,uint32(o))=8649546
*_i64(a,uint32(o)+12)=iT
*_i32(a,uint32(o)+20)=0
p=Fn38022(m,24)
a=m.M
iU=0
*_i64(a,uint32(p)+4)=iU
*_i32(a,uint32(p))=8965495
*_i64(a,uint32(p)+12)=iU
*_i32(a,uint32(p)+20)=0
kr= *_i32(a,uint32(l0))
ks= *(*int32)(unsafe.Add(a,_consts[59]))
eW= *_i32(a,uint32(ks<<2)+uint32(_consts[60]))
kt=Fn37997(m,eW)
a=m.M
eX=0
Z=Fn38022(m,20)
a=m.M
*_i32(a,uint32(Z)+4)=6
*_i32(a,uint32(Z))=8530283
ku=Fn9952(m,eW,kt)
a=m.M
*_i32(a,uint32(Z)+16)=eX
*_i32(a,uint32(Z)+12)=eX
*_i32(a,uint32(Z)+8)=ku
cr=kr+8
cm:eY= *_i32(a,uint32(cr))
if eY!=0{cr=eY+12
goto cm
}
*_i32(a,uint32(cr))=Z
kv= *_i32(a,uint32(l0))
kw= *(*int32)(unsafe.Add(a,_consts[61]))
eZ= *_i32(a,uint32(kw<<2)+uint32(_consts[62]))
kx=Fn37997(m,eZ)
a=m.M
e0=0
aa=Fn38022(m,20)
a=m.M
*_i32(a,uint32(aa)+4)=6
*_i32(a,uint32(aa))=8711517
ky=Fn9952(m,eZ,kx)
a=m.M
*_i32(a,uint32(aa)+16)=e0
*_i32(a,uint32(aa)+12)=e0
*_i32(a,uint32(aa)+8)=ky
cs=kv+8
cn:e1= *_i32(a,uint32(cs))
if e1!=0{cs=e1+12
goto cn
}
*_i32(a,uint32(cs))=aa
*_i32(a,uint32(b)+32)=301
ct=Fn9949(m,8447544,b+32)
a=m.M
kz=m.ExcPending
if kz!=0{goto a
}
kA=Fn37997(m,ct)
a=m.M
e2=0
ab=Fn38022(m,20)
a=m.M
*_i32(a,uint32(ab)+4)=4
*_i32(a,uint32(ab))=8984818
kB=Fn9952(m,ct,kA)
a=m.M
*_i32(a,uint32(ab)+16)=e2
*_i32(a,uint32(ab)+12)=e2
*_i32(a,uint32(ab)+8)=kB
Fn38023(m,ct)
a=m.M
cu=o+8
co:e3= *_i32(a,uint32(cu))
if e3!=0{cu=e3+12
goto co
}
*_i32(a,uint32(cu))=ab
e4=9018704
kC=Fn37997(m,e4)
a=m.M
cv=kC+1
aY=Fn38022(m,cv)
a=m.M
if aY==0{goto G
}
if cv==0{goto G
}
base.MemoryCopy(m,aY,e4,cv)
G:kD=Fn37997(m,aY)
a=m.M
aZ=Fn38022(m,16)
a=m.M
*_i64(a,uint32(aZ)+4)=1
bD= *_i32(a,uint32(p)+4)
if bD!=0{goto cp
}
cq: *_i32(a,uint32(aZ)+12)=kD
*_i32(a,uint32(aZ))=aY
*_i32(a,uint32(p)+4)=aZ
kF=Fn38006(m,aY,9357596)
a=m.M
if kF!=0{goto cr
}
cs:cw=o+12
ct:e6= *_i32(a,uint32(cw))
if e6!=0{cw=e6+16
goto ct
}
*_i32(a,uint32(cw))=p
kG= *_i32(a,uint32(l0))
cx=kG+12
cu:e7= *_i32(a,uint32(cx))
if e7!=0{cx=e7+16
goto cu
}
*_i32(a,uint32(cx))=o
goto b
cp:kE= *_i32(a,uint32(bD)+4)
if kE==0{goto H
}
e5= *_i32(a,uint32(bD))
if e5==0{goto H
}
Fn38023(m,e5)
a=m.M
H:Fn38023(m,bD)
a=m.M
goto cq
cr: *_i32(a,uint32(aZ)+8)=1
goto cs
cg:bE=ac
ad=ac
bF=e9
cv:fa=int32(*_u8(a,uint32(ad)))
if bF<3{goto i
}
if fa&255!=37{goto i
}
bG=int32(*_i8(a,uint32(ad)+1))
kI=Fn37837(m,bG)
a=m.M
if kI==0{goto i
}
bH=int32(*_i8(a,uint32(ad)+2))
kJ=Fn37837(m,bH)
a=m.M
if kJ==0{goto i
}
if uint32(bG-65)<=25{goto cw
}
cy=bG
cx:if uint32(bH-65)<=25{goto cy
}
cz=bH
cz:fb=cz-48
if uint32(fb)<10{goto cA
}
fc=cz+169
cB:fd=cy-48
if uint32(fd)<10{goto cC
}
fe=cy-87
cD:kM=fc+fe<<4
*_u8(a,uint32(bE))=uint8(kM)
ff=ad+2
cA=bF-3
cE:fg=1
fh=bE+fg
if cA!=0{bE=fh
ad=ff+fg
bF=cA
goto cv
}
fi=fh
goto ch
i: *_u8(a,uint32(bE))=uint8(fa)
ff=ad
cA=bF-1
goto cE
cw:kK=Fn37838(m,bG)
a=m.M
cy=kK
goto cx
cy:kL=Fn37838(m,bH)
a=m.M
cz=kL
goto cz
cA:fc=fb
goto cB
cC:fe=fd
goto cD
ci:fk=ae+8
goto cj
ck:base.MemoryCopy(m,fm,fl,a0)
goto cl
a6:base.MemoryCopy(m,fn,kS,a2)
goto a7
a8:bJ=af
ag=af
bK=fp
cF:fq=int32(*_u8(a,uint32(ag)))
if bK<3{goto j
}
if fq&255!=37{goto j
}
bL=int32(*_i8(a,uint32(ag)+1))
kV=Fn37837(m,bL)
a=m.M
if kV==0{goto j
}
bM=int32(*_i8(a,uint32(ag)+2))
kW=Fn37837(m,bM)
a=m.M
if kW==0{goto j
}
if uint32(bL-65)<=25{goto cG
}
cC=bL
cH:if uint32(bM-65)<=25{goto cI
}
cD=bM
cJ:fr=cD-48
if uint32(fr)<10{goto cK
}
fs=cD+169
cL:ft=cC-48
if uint32(ft)<10{goto cM
}
fu=cC-87
cN:kZ=fs+fu<<4
*_u8(a,uint32(bJ))=uint8(kZ)
fv=ag+2
cE=bK-3
cO:fw=1
fx=bJ+fw
if cE!=0{bJ=fx
ag=fv+fw
bK=cE
goto cF
}
fy=fx
goto a9
j: *_u8(a,uint32(bJ))=uint8(fq)
fv=ag
cE=bK-1
goto cO
cG:kX=Fn37838(m,bL)
a=m.M
cC=kX
goto cH
cI:kY=Fn37838(m,bM)
a=m.M
cD=kY
goto cJ
cK:fs=fr
goto cL
cM:fu=ft
goto cN
ba:fA=ah+8
goto bb
bc:base.MemoryCopy(m,cH,cG,a3)
goto bd
be:a5= *_i32(a,uint32(c)+28)
fB= *_i32(a,uint32(a5)+4)
if fB&64!=0{goto q
}
k7= *_i32(a,uint32(a5))
fC=k7-1
*_i32(a,uint32(a5))=fC
if fC!=0{goto q
}
if fB&128!=0{goto cP
}
Fn11415(m,a5)
a=m.M
k8=m.ExcPending
if k8!=0{goto a
}
q:a6=Fn37997(m,b+304)
a=m.M
a7=Fn11462(m,(a6+28)&-8)
a=m.M
k9=m.ExcPending
if k9!=0{goto a
}
*_i32(a,uint32(a7)+16)=a6
*_i64(a,uint32(a7)+8)=0
*_i64(a,uint32(a7))=94489280513
fD=a7+20
if a6!=0{goto cQ
}
cR:la=0
*_u8(a,uint32(a6+fD))=uint8(la)
*_i32(a,uint32(c)+28)=a7
goto bf
cP:Fn38023(m,a5)
a=m.M
goto q
cQ:base.MemoryCopy(m,fD,b+304,a6)
goto cR
bg:Fn38023(m,f)
a=m.M
goto m
bi:fK=28255024
*(*int32)(unsafe.Add(a,_consts[71]))=fK
fL=fK
goto bj
bk:fM=fI
goto bl
bm:lm= *_i32(a,uint32(cI)+8)
cJ= *_i32(a,uint32(cI))
fN=0
g=Fn38022(m,cJ+1)
a=m.M
fO= *_i32(a,uint32(b)+uint32(_consts[69]))
if cJ!=0{goto cS
}
f5=fO
f6=fN
cT:bP=f5
bb=0
bQ=f6
I:if bQ&3==1{goto h
}
if bb!=0{goto cU
}
cV: *_i32(a,uint32(b)+uint32(_consts[69]))=bP
lw=0
*_u8(a,uint32(bP+g))=uint8(lw)
f7=g
cW: *_i32(a,uint32(c)+40)=f7
goto bn
h:Fn38023(m,g)
a=m.M
f7=0
goto cW
cS:fP=lm
fQ=cJ
e=fO
a8=fN
cX:fR=fP
fS=fQ
bO=0
cY:a9=fR
ai=1-fS
cZ:fT=int32(*_u8(a,uint32(a9)))
if fT==61{goto c0
}
h=int32(*_u16(a,uint32(fT<<1)+uint32(_consts[76])))
if h==65535{goto c1
}
if h==65534{goto h
}
if bO!=0{goto h
}
switch a8&3-1{case 0:goto c2
case 1:goto c3
case 2:goto c4
default:}
ln=h<<2
*_u8(a,uint32(e+g))=uint8(ln)
ba=e
r:f3=1
f4=a8+f3
if ai!=0{fP=a9+f3
fQ=0-ai
e=ba
a8=f4
goto cX
}
f5=ba
f6=f4
goto cT
c0:fU=1
fV=bO+fU
if ai!=0{fR=a9+fU
fS=0-ai
bO=fV
goto cY
}
bP=e
bb=fV
bQ=a8
goto I
c1:cK=1
fW=ai+cK
if fW==cK{bP=e
bb=bO
bQ=a8
goto I
}
a9=a9+cK
ai=fW
goto cZ
c4:f2=e+g
lu=int32(*_u8(a,uint32(f2)))
lv=lu|h
*_u8(a,uint32(f2))=uint8(lv)
ba=e+1
goto r
c3:f0=e+1
lr=h<<6
*_u8(a,uint32(g+f0))=uint8(lr)
f1=e+g
ls=int32(*_u8(a,uint32(f1)))
lt=ls|int32(uint32(h)>>2)
*_u8(a,uint32(f1))=uint8(lt)
ba=f0
goto r
c2:fX=e+1
fY=4
lo=h<<(uint(fY)%32)
*_u8(a,uint32(g+fX))=uint8(lo)
fZ=e+g
lp=int32(*_u8(a,uint32(fZ)))
lq=lp|int32(uint32(h)>>(uint(fY)%32))
*_u8(a,uint32(fZ))=uint8(lq)
ba=fX
goto r
cU:if 2<uint32(bb){goto h
}
if(bb+bQ)&3!=0{goto h
}
goto cV
bo:Fn38023(m,aj)
a=m.M
Fn10128(m,c)
a=m.M
lD=m.ExcPending
if lD!=0{goto a
}
q=Fn38022(m,24)
a=m.M
iV=0
*_i64(a,uint32(q)+4)=iV
*_i32(a,uint32(q))=8649546
*_i64(a,uint32(q)+12)=iV
*_i32(a,uint32(q)+20)=0
r=Fn38022(m,24)
a=m.M
iW=0
*_i64(a,uint32(r)+4)=iW
*_i32(a,uint32(r))=8965495
*_i64(a,uint32(r)+12)=iW
*_i32(a,uint32(r)+20)=0
lE= *_i32(a,uint32(l0))
lF= *(*int32)(unsafe.Add(a,_consts[59]))
f8= *_i32(a,uint32(lF<<2)+uint32(_consts[60]))
lG=Fn37997(m,f8)
a=m.M
f9=0
ak=Fn38022(m,20)
a=m.M
*_i32(a,uint32(ak)+4)=6
*_i32(a,uint32(ak))=8530283
lH=Fn9952(m,f8,lG)
a=m.M
*_i32(a,uint32(ak)+16)=f9
*_i32(a,uint32(ak)+12)=f9
*_i32(a,uint32(ak)+8)=lH
cL=lE+8
c5:ga= *_i32(a,uint32(cL))
if ga!=0{cL=ga+12
goto c5
}
*_i32(a,uint32(cL))=ak
lI= *_i32(a,uint32(l0))
lJ= *(*int32)(unsafe.Add(a,_consts[61]))
gb= *_i32(a,uint32(lJ<<2)+uint32(_consts[62]))
lK=Fn37997(m,gb)
a=m.M
gc=0
al=Fn38022(m,20)
a=m.M
*_i32(a,uint32(al)+4)=6
*_i32(a,uint32(al))=8711517
lL=Fn9952(m,gb,lK)
a=m.M
*_i32(a,uint32(al)+16)=gc
*_i32(a,uint32(al)+12)=gc
*_i32(a,uint32(al)+8)=lL
cM=lI+8
c6:gd= *_i32(a,uint32(cM))
if gd!=0{cM=gd+12
goto c6
}
*_i32(a,uint32(cM))=al
*_i32(a,uint32(b)+80)=200
cN=Fn9949(m,8447544,b+80)
a=m.M
lM=m.ExcPending
if lM!=0{goto a
}
lN=Fn37997(m,cN)
a=m.M
ge=0
am=Fn38022(m,20)
a=m.M
*_i32(a,uint32(am)+4)=4
*_i32(a,uint32(am))=8984818
lO=Fn9952(m,cN,lN)
a=m.M
*_i32(a,uint32(am)+16)=ge
*_i32(a,uint32(am)+12)=ge
*_i32(a,uint32(am)+8)=lO
Fn38023(m,cN)
a=m.M
cO=q+8
c7:gf= *_i32(a,uint32(cO))
if gf!=0{cO=gf+12
goto c7
}
*_i32(a,uint32(cO))=am
gg=8510267
lP=Fn37997(m,gg)
a=m.M
cP=lP+1
bc=Fn38022(m,cP)
a=m.M
if bc==0{goto J
}
if cP==0{goto J
}
base.MemoryCopy(m,bc,gg,cP)
J:lQ=Fn37997(m,bc)
a=m.M
bd=Fn38022(m,16)
a=m.M
*_i64(a,uint32(bd)+4)=1
bR= *_i32(a,uint32(r)+4)
if bR!=0{goto c8
}
c9: *_i32(a,uint32(bd)+12)=lQ
*_i32(a,uint32(bd))=bc
*_i32(a,uint32(r)+4)=bd
lS=Fn38006(m,bc,9357596)
a=m.M
if lS!=0{goto da
}
db:cQ=q+12
dc:gi= *_i32(a,uint32(cQ))
if gi!=0{cQ=gi+16
goto dc
}
*_i32(a,uint32(cQ))=r
lT= *_i32(a,uint32(l0))
cR=lT+12
dd:gj= *_i32(a,uint32(cR))
if gj!=0{cR=gj+16
goto dd
}
*_i32(a,uint32(cR))=q
goto b
c8:lR= *_i32(a,uint32(bR)+4)
if lR==0{goto K
}
gh= *_i32(a,uint32(bR))
if gh==0{goto K
}
Fn38023(m,gh)
a=m.M
K:Fn38023(m,bR)
a=m.M
goto c9
da: *_i32(a,uint32(bd)+8)=1
goto db
bp:lX=Fn10096(m,l1,1,aj)
a=m.M
lY=m.ExcPending
if lY!=0{goto a
}
gm=lX
goto bq
br:md= *_i32(a,uint32(s)+4)
bS=md
goto bs
bt: *_i64(a,uint32(i)+4)=0
*_i32(a,uint32(s))=i
*_i32(a,uint32(s)+4)=i
goto bw
bu:gq=cV
goto bv
bx:if cW==0{goto de
}
gs=5381
cX=bf
df:mf=int32(*_i8(a,uint32(cX)))
gt=mf^gs*33
gu=cX+1
if uint32(gu)<uint32(bf+cW){gs=gt
cX=gu
goto df
}
gv=gt
dg:mg= *_i32(a,uint32(bT))
mh= *_i32(a,uint32(bT)+12)
mi=base.I32_rem_u_s(gv,mh)
cY=cW
bU=bf
gw=mg+mi<<2
goto by
de:gv=5381
goto dg
dh:c1=cZ
goto A
e:gA= *_i32(a,uint32(c0)+8)
if gA!=0{c0=gA
goto bz
}
goto dh
bA:if gy==0{goto e
}
mn= *_i32(a,uint32(bg)+4)
if mn==bU{goto bB
}
goto e
bD:my=1
*_u8(a,uint32(t)+55)=uint8(my)
gD= *_i32(a,uint32(t)+8)
mz= *_i32(a,uint32(t)+72)
mA= *_i32(a,uint32(t)+68)
*_i32(a,uint32(an)+8)=mA
gE=20
*_i32(a,uint32(an)+4)=mz+gE
if gD!=0{goto di
}
gF=8390360
dj: *_i32(a,uint32(an))=gF
Fn9927(m,2,10,9325781,9534204,an)
a=m.M
mB=m.ExcPending
if mB!=0{goto a
}
goto bE
di:gF=gD+gE
goto dj
bW:oL= *_i32(a,uint32(c)+24)
oM=Fn10096(m,l1,8-oL&4,d)
a=m.M
oN=m.ExcPending
if oN!=0{goto a
}
*_i32(a,uint32(c)+8)=1
*_i32(a,uint32(c))=oM
Fn38023(m,d)
a=m.M
goto g
dk:nO=Fn37990(m,V,8715711)
a=m.M
if nO==0{goto dl
}
ou=Fn37990(m,V,8831543)
a=m.M
if ou!=0{goto g
}
E=Fn38022(m,24)
a=m.M
i7=0
*_i64(a,uint32(E)+4)=i7
*_i32(a,uint32(E))=8649546
*_i64(a,uint32(E)+12)=i7
*_i32(a,uint32(E)+20)=0
F=Fn38022(m,24)
a=m.M
i8=0
*_i64(a,uint32(F)+4)=i8
*_i32(a,uint32(F))=8965495
*_i64(a,uint32(F)+12)=i8
*_i32(a,uint32(F)+20)=0
ov= *_i32(a,uint32(l0))
ow= *(*int32)(unsafe.Add(a,_consts[59]))
hT= *_i32(a,uint32(ow<<2)+uint32(_consts[60]))
ox=Fn37997(m,hT)
a=m.M
hU=0
aD=Fn38022(m,20)
a=m.M
*_i32(a,uint32(aD)+4)=6
*_i32(a,uint32(aD))=8530283
oy=Fn9952(m,hT,ox)
a=m.M
*_i32(a,uint32(aD)+16)=hU
*_i32(a,uint32(aD)+12)=hU
*_i32(a,uint32(aD)+8)=oy
dQ=ov+8
dm:hV= *_i32(a,uint32(dQ))
if hV!=0{dQ=hV+12
goto dm
}
*_i32(a,uint32(dQ))=aD
oz= *_i32(a,uint32(l0))
oA= *(*int32)(unsafe.Add(a,_consts[61]))
hW= *_i32(a,uint32(oA<<2)+uint32(_consts[62]))
oB=Fn37997(m,hW)
a=m.M
hX=0
aE=Fn38022(m,20)
a=m.M
*_i32(a,uint32(aE)+4)=6
*_i32(a,uint32(aE))=8711517
oC=Fn9952(m,hW,oB)
a=m.M
*_i32(a,uint32(aE)+16)=hX
*_i32(a,uint32(aE)+12)=hX
*_i32(a,uint32(aE)+8)=oC
dR=oz+8
dn:hY= *_i32(a,uint32(dR))
if hY!=0{dR=hY+12
goto dn
}
*_i32(a,uint32(dR))=aE
*_i32(a,uint32(b)+240)=201
dS=Fn9949(m,8447544,b+240)
a=m.M
oD=m.ExcPending
if oD!=0{goto a
}
oE=Fn37997(m,dS)
a=m.M
hZ=0
aF=Fn38022(m,20)
a=m.M
*_i32(a,uint32(aF)+4)=4
*_i32(a,uint32(aF))=8984818
oF=Fn9952(m,dS,oE)
a=m.M
*_i32(a,uint32(aF)+16)=hZ
*_i32(a,uint32(aF)+12)=hZ
*_i32(a,uint32(aF)+8)=oF
Fn38023(m,dS)
a=m.M
dT=E+8
do:h0= *_i32(a,uint32(dT))
if h0!=0{dT=h0+12
goto do
}
*_i32(a,uint32(dT))=aF
h1=9029837
oG=Fn37997(m,h1)
a=m.M
dU=oG+1
bs=Fn38022(m,dU)
a=m.M
if bs==0{goto L
}
if dU==0{goto L
}
base.MemoryCopy(m,bs,h1,dU)
L:oH=Fn37997(m,bs)
a=m.M
bt=Fn38022(m,16)
a=m.M
*_i64(a,uint32(bt)+4)=1
b4= *_i32(a,uint32(F)+4)
if b4!=0{goto dp
}
dq: *_i32(a,uint32(bt)+12)=oH
*_i32(a,uint32(bt))=bs
*_i32(a,uint32(F)+4)=bt
oJ=Fn38006(m,bs,9357596)
a=m.M
if oJ!=0{goto dr
}
ds:dV=E+12
dt:h3= *_i32(a,uint32(dV))
if h3!=0{dV=h3+16
goto dt
}
*_i32(a,uint32(dV))=F
oK= *_i32(a,uint32(l0))
dW=oK+12
du:h4= *_i32(a,uint32(dW))
if h4!=0{dW=h4+16
goto du
}
*_i32(a,uint32(dW))=E
goto b
bJ:mD=Fn37990(m,V,8709009)
a=m.M
if mD!=0{goto dk
}
bV=8
goto bK
bL:u=Fn38022(m,24)
a=m.M
iX=0
*_i64(a,uint32(u)+4)=iX
*_i32(a,uint32(u))=8649546
*_i64(a,uint32(u)+12)=iX
*_i32(a,uint32(u)+20)=0
v=Fn38022(m,24)
a=m.M
iY=0
*_i64(a,uint32(v)+4)=iY
*_i32(a,uint32(v))=8965495
*_i64(a,uint32(v)+12)=iY
*_i32(a,uint32(v)+20)=0
mE= *_i32(a,uint32(l0))
mF= *(*int32)(unsafe.Add(a,_consts[59]))
gJ= *_i32(a,uint32(mF<<2)+uint32(_consts[60]))
mG=Fn37997(m,gJ)
a=m.M
gK=0
ao=Fn38022(m,20)
a=m.M
*_i32(a,uint32(ao)+4)=6
*_i32(a,uint32(ao))=8530283
mH=Fn9952(m,gJ,mG)
a=m.M
*_i32(a,uint32(ao)+16)=gK
*_i32(a,uint32(ao)+12)=gK
*_i32(a,uint32(ao)+8)=mH
c2=mE+8
dv:gL= *_i32(a,uint32(c2))
if gL!=0{c2=gL+12
goto dv
}
*_i32(a,uint32(c2))=ao
mI= *_i32(a,uint32(l0))
mJ= *(*int32)(unsafe.Add(a,_consts[61]))
gM= *_i32(a,uint32(mJ<<2)+uint32(_consts[62]))
mK=Fn37997(m,gM)
a=m.M
gN=0
ap=Fn38022(m,20)
a=m.M
*_i32(a,uint32(ap)+4)=6
*_i32(a,uint32(ap))=8711517
mL=Fn9952(m,gM,mK)
a=m.M
*_i32(a,uint32(ap)+16)=gN
*_i32(a,uint32(ap)+12)=gN
*_i32(a,uint32(ap)+8)=mL
c3=mI+8
dw:gO= *_i32(a,uint32(c3))
if gO!=0{c3=gO+12
goto dw
}
*_i32(a,uint32(c3))=ap
*_i32(a,uint32(b)+128)=3
c4=Fn9949(m,8447544,b+128)
a=m.M
mM=m.ExcPending
if mM!=0{goto a
}
mN=Fn37997(m,c4)
a=m.M
gP=0
aq=Fn38022(m,20)
a=m.M
*_i32(a,uint32(aq)+4)=4
*_i32(a,uint32(aq))=8984818
mO=Fn9952(m,c4,mN)
a=m.M
*_i32(a,uint32(aq)+16)=gP
*_i32(a,uint32(aq)+12)=gP
*_i32(a,uint32(aq)+8)=mO
Fn38023(m,c4)
a=m.M
c5=u+8
dx:gQ= *_i32(a,uint32(c5))
if gQ!=0{c5=gQ+12
goto dx
}
*_i32(a,uint32(c5))=aq
gR=8561648
mP=Fn37997(m,gR)
a=m.M
c6=mP+1
bh=Fn38022(m,c6)
a=m.M
if bh==0{goto M
}
if c6==0{goto M
}
base.MemoryCopy(m,bh,gR,c6)
M:mQ=Fn37997(m,bh)
a=m.M
bi=Fn38022(m,16)
a=m.M
*_i64(a,uint32(bi)+4)=1
bW= *_i32(a,uint32(v)+4)
if bW!=0{goto dy
}
dz: *_i32(a,uint32(bi)+12)=mQ
*_i32(a,uint32(bi))=bh
*_i32(a,uint32(v)+4)=bi
mS=Fn38006(m,bh,9357596)
a=m.M
if mS!=0{goto dA
}
dB:c7=u+12
dC:gT= *_i32(a,uint32(c7))
if gT!=0{c7=gT+16
goto dC
}
*_i32(a,uint32(c7))=v
mT= *_i32(a,uint32(l0))
c8=mT+12
dD:gU= *_i32(a,uint32(c8))
if gU!=0{c8=gU+16
goto dD
}
*_i32(a,uint32(c8))=u
goto b
dy:mR= *_i32(a,uint32(bW)+4)
if mR==0{goto N
}
gS= *_i32(a,uint32(bW))
if gS==0{goto N
}
Fn38023(m,gS)
a=m.M
N:Fn38023(m,bW)
a=m.M
goto dz
dA: *_i32(a,uint32(bi)+8)=1
goto dB
bM:db= *_i32(a,uint32(gV)+8)
mV=Fn37997(m,db)
a=m.M
dc=mV+1
dd=Fn38022(m,dc)
a=m.M
if dd==0{goto O
}
if dc==0{goto O
}
base.MemoryCopy(m,dd,db,dc)
O: *_i32(a,uint32(c)+12)=dd
*_i32(a,uint32(b)+200)=bX
*_i32(a,uint32(b)+196)=db
if bV&4!=0{goto dE
}
gW=82
dF: *_i32(a,uint32(b)+192)=gW
mW=Fn9949(m,8609432,b+192)
a=m.M
mX=m.ExcPending
if mX!=0{goto a
}
d=mW
goto bP
dE:gW=67
goto dF
bN:gX=67
goto bO
bQ:if de==0{goto dG
}
gY=5381
df=d
dH:m0=int32(*_i8(a,uint32(df)))
gZ=m0^gY*33
g0=df+1
if uint32(g0)<uint32(d+de){gY=gZ
df=g0
goto dH
}
g1=gZ
dI:m1= *_i32(a,uint32(bY))
m2= *_i32(a,uint32(bY)+12)
m3=base.I32_rem_u_s(g1,m2)
dg=de
bZ=d
g2=m1+m3<<2
goto bR
dG:g1=5381
goto dI
dJ:dj=dh
goto C
f:g6= *_i32(a,uint32(di)+8)
if g6!=0{di=g6
goto bS
}
goto dJ
bT:if g4==0{goto f
}
m8= *_i32(a,uint32(bj)+4)
if m8==bZ{goto bU
}
goto f
bV:Fn38023(m,d)
a=m.M
w=Fn38022(m,24)
a=m.M
iZ=0
*_i64(a,uint32(w)+4)=iZ
*_i32(a,uint32(w))=8649546
*_i64(a,uint32(w)+12)=iZ
*_i32(a,uint32(w)+20)=0
x=Fn38022(m,24)
a=m.M
i0=0
*_i64(a,uint32(x)+4)=i0
*_i32(a,uint32(x))=8965495
*_i64(a,uint32(x)+12)=i0
*_i32(a,uint32(x)+20)=0
ne= *_i32(a,uint32(l0))
nf= *(*int32)(unsafe.Add(a,_consts[59]))
g7= *_i32(a,uint32(nf<<2)+uint32(_consts[60]))
ng=Fn37997(m,g7)
a=m.M
g8=0
ar=Fn38022(m,20)
a=m.M
*_i32(a,uint32(ar)+4)=6
*_i32(a,uint32(ar))=8530283
nh=Fn9952(m,g7,ng)
a=m.M
*_i32(a,uint32(ar)+16)=g8
*_i32(a,uint32(ar)+12)=g8
*_i32(a,uint32(ar)+8)=nh
dk=ne+8
dK:g9= *_i32(a,uint32(dk))
if g9!=0{dk=g9+12
goto dK
}
*_i32(a,uint32(dk))=ar
ni= *_i32(a,uint32(l0))
nj= *(*int32)(unsafe.Add(a,_consts[61]))
ha= *_i32(a,uint32(nj<<2)+uint32(_consts[62]))
nk=Fn37997(m,ha)
a=m.M
hb=0
as=Fn38022(m,20)
a=m.M
*_i32(a,uint32(as)+4)=6
*_i32(a,uint32(as))=8711517
nl=Fn9952(m,ha,nk)
a=m.M
*_i32(a,uint32(as)+16)=hb
*_i32(a,uint32(as)+12)=hb
*_i32(a,uint32(as)+8)=nl
dl=ni+8
dL:hc= *_i32(a,uint32(dl))
if hc!=0{dl=hc+12
goto dL
}
*_i32(a,uint32(dl))=as
*_i32(a,uint32(b)+160)=200
dm=Fn9949(m,8447544,b+160)
a=m.M
nm=m.ExcPending
if nm!=0{goto a
}
nn=Fn37997(m,dm)
a=m.M
hd=0
at=Fn38022(m,20)
a=m.M
*_i32(a,uint32(at)+4)=4
*_i32(a,uint32(at))=8984818
no=Fn9952(m,dm,nn)
a=m.M
*_i32(a,uint32(at)+16)=hd
*_i32(a,uint32(at)+12)=hd
*_i32(a,uint32(at)+8)=no
Fn38023(m,dm)
a=m.M
dn=w+8
dM:he= *_i32(a,uint32(dn))
if he!=0{dn=he+12
goto dM
}
*_i32(a,uint32(dn))=at
hf=8510267
np=Fn37997(m,hf)
a=m.M
do=np+1
bk=Fn38022(m,do)
a=m.M
if bk==0{goto P
}
if do==0{goto P
}
base.MemoryCopy(m,bk,hf,do)
P:nq=Fn37997(m,bk)
a=m.M
bl=Fn38022(m,16)
a=m.M
*_i64(a,uint32(bl)+4)=1
b0= *_i32(a,uint32(x)+4)
if b0!=0{goto dN
}
dO: *_i32(a,uint32(bl)+12)=nq
*_i32(a,uint32(bl))=bk
*_i32(a,uint32(x)+4)=bl
ns=Fn38006(m,bk,9357596)
a=m.M
if ns!=0{goto dP
}
dQ:dp=w+12
dR:hh= *_i32(a,uint32(dp))
if hh!=0{dp=hh+16
goto dR
}
*_i32(a,uint32(dp))=x
nt= *_i32(a,uint32(l0))
dq=nt+12
dS:hi= *_i32(a,uint32(dq))
if hi!=0{dq=hi+16
goto dS
}
*_i32(a,uint32(dq))=w
goto b
dN:nr= *_i32(a,uint32(b0)+4)
if nr==0{goto Q
}
hg= *_i32(a,uint32(b0))
if hg==0{goto Q
}
Fn38023(m,hg)
a=m.M
Q:Fn38023(m,b0)
a=m.M
goto dO
dP: *_i32(a,uint32(bl)+8)=1
goto dQ
b0:nL= *_i32(a,uint32(b1)+4)
if nL==0{goto R
}
hs= *_i32(a,uint32(b1))
if hs==0{goto R
}
Fn38023(m,hs)
a=m.M
R:Fn38023(m,b1)
a=m.M
goto b1
b2: *_i32(a,uint32(bn)+8)=1
goto b3
dl:dy= *_i32(a,uint32(l2)+92)
if dy==0{goto dT
}
dG= *_i32(a,uint32(dy)+8)
n5=Fn37997(m,dG)
a=m.M
dH=n5+1
dI=Fn38022(m,dH)
a=m.M
if dI==0{goto S
}
if dH==0{goto S
}
base.MemoryCopy(m,dI,dG,dH)
S: *_i32(a,uint32(c)+20)=dI
n6= *_i32(a,uint32(l1)+44)
n7= *_i32(a,uint32(dy))
n8=Fn9887(m,n6,dG,n7,c)
a=m.M
n9=m.ExcPending
if n9!=0{goto a
}
if n8==0{goto dU
}
oq= *_i32(a,uint32(l2)+92)
or= *_i32(a,uint32(oq)+8)
os=Fn10096(m,l1,16,or)
a=m.M
ot=m.ExcPending
if ot!=0{goto a
}
*_i32(a,uint32(c)+8)=1
*_i32(a,uint32(c))=os
goto g
dT:A=Fn38022(m,24)
a=m.M
i3=0
*_i64(a,uint32(A)+4)=i3
*_i32(a,uint32(A))=8649546
*_i64(a,uint32(A)+12)=i3
*_i32(a,uint32(A)+20)=0
B=Fn38022(m,24)
a=m.M
i4=0
*_i64(a,uint32(B)+4)=i4
*_i32(a,uint32(B))=8965495
*_i64(a,uint32(B)+12)=i4
*_i32(a,uint32(B)+20)=0
nP= *_i32(a,uint32(l0))
nQ= *(*int32)(unsafe.Add(a,_consts[59]))
hv= *_i32(a,uint32(nQ<<2)+uint32(_consts[60]))
nR=Fn37997(m,hv)
a=m.M
hw=0
ax=Fn38022(m,20)
a=m.M
*_i32(a,uint32(ax)+4)=6
*_i32(a,uint32(ax))=8530283
nS=Fn9952(m,hv,nR)
a=m.M
*_i32(a,uint32(ax)+16)=hw
*_i32(a,uint32(ax)+12)=hw
*_i32(a,uint32(ax)+8)=nS
dz=nP+8
dV:hx= *_i32(a,uint32(dz))
if hx!=0{dz=hx+12
goto dV
}
*_i32(a,uint32(dz))=ax
nT= *_i32(a,uint32(l0))
nU= *(*int32)(unsafe.Add(a,_consts[61]))
hy= *_i32(a,uint32(nU<<2)+uint32(_consts[62]))
nV=Fn37997(m,hy)
a=m.M
hz=0
ay=Fn38022(m,20)
a=m.M
*_i32(a,uint32(ay)+4)=6
*_i32(a,uint32(ay))=8711517
nW=Fn9952(m,hy,nV)
a=m.M
*_i32(a,uint32(ay)+16)=hz
*_i32(a,uint32(ay)+12)=hz
*_i32(a,uint32(ay)+8)=nW
dA=nT+8
dW:hA= *_i32(a,uint32(dA))
if hA!=0{dA=hA+12
goto dW
}
*_i32(a,uint32(dA))=ay
*_i32(a,uint32(b)+208)=3
dB=Fn9949(m,8447544,b+208)
a=m.M
nX=m.ExcPending
if nX!=0{goto a
}
nY=Fn37997(m,dB)
a=m.M
hB=0
az=Fn38022(m,20)
a=m.M
*_i32(a,uint32(az)+4)=4
*_i32(a,uint32(az))=8984818
nZ=Fn9952(m,dB,nY)
a=m.M
*_i32(a,uint32(az)+16)=hB
*_i32(a,uint32(az)+12)=hB
*_i32(a,uint32(az)+8)=nZ
Fn38023(m,dB)
a=m.M
dC=A+8
dX:hC= *_i32(a,uint32(dC))
if hC!=0{dC=hC+12
goto dX
}
*_i32(a,uint32(dC))=az
hD=8561648
n0=Fn37997(m,hD)
a=m.M
dD=n0+1
bo=Fn38022(m,dD)
a=m.M
if bo==0{goto T
}
if dD==0{goto T
}
base.MemoryCopy(m,bo,hD,dD)
T:n1=Fn37997(m,bo)
a=m.M
bp=Fn38022(m,16)
a=m.M
*_i64(a,uint32(bp)+4)=1
b2= *_i32(a,uint32(B)+4)
if b2!=0{goto dY
}
dZ: *_i32(a,uint32(bp)+12)=n1
*_i32(a,uint32(bp))=bo
*_i32(a,uint32(B)+4)=bp
n3=Fn38006(m,bo,9357596)
a=m.M
if n3!=0{goto d0
}
d1:dE=A+12
d2:hF= *_i32(a,uint32(dE))
if hF!=0{dE=hF+16
goto d2
}
*_i32(a,uint32(dE))=B
n4= *_i32(a,uint32(l0))
dF=n4+12
d3:hG= *_i32(a,uint32(dF))
if hG!=0{dF=hG+16
goto d3
}
*_i32(a,uint32(dF))=A
goto b
dY:n2= *_i32(a,uint32(b2)+4)
if n2==0{goto U
}
hE= *_i32(a,uint32(b2))
if hE==0{goto U
}
Fn38023(m,hE)
a=m.M
U:Fn38023(m,b2)
a=m.M
goto dZ
d0: *_i32(a,uint32(bp)+8)=1
goto d1
dU:C=Fn38022(m,24)
a=m.M
i5=0
*_i64(a,uint32(C)+4)=i5
*_i32(a,uint32(C))=8649546
*_i64(a,uint32(C)+12)=i5
*_i32(a,uint32(C)+20)=0
D=Fn38022(m,24)
a=m.M
i6=0
*_i64(a,uint32(D)+4)=i6
*_i32(a,uint32(D))=8965495
*_i64(a,uint32(D)+12)=i6
*_i32(a,uint32(D)+20)=0
oa= *_i32(a,uint32(l0))
ob= *(*int32)(unsafe.Add(a,_consts[59]))
hH= *_i32(a,uint32(ob<<2)+uint32(_consts[60]))
oc=Fn37997(m,hH)
a=m.M
hI=0
aA=Fn38022(m,20)
a=m.M
*_i32(a,uint32(aA)+4)=6
*_i32(a,uint32(aA))=8530283
od=Fn9952(m,hH,oc)
a=m.M
*_i32(a,uint32(aA)+16)=hI
*_i32(a,uint32(aA)+12)=hI
*_i32(a,uint32(aA)+8)=od
dJ=oa+8
d4:hJ= *_i32(a,uint32(dJ))
if hJ!=0{dJ=hJ+12
goto d4
}
*_i32(a,uint32(dJ))=aA
oe= *_i32(a,uint32(l0))
of= *(*int32)(unsafe.Add(a,_consts[61]))
hK= *_i32(a,uint32(of<<2)+uint32(_consts[62]))
og=Fn37997(m,hK)
a=m.M
hL=0
aB=Fn38022(m,20)
a=m.M
*_i32(a,uint32(aB)+4)=6
*_i32(a,uint32(aB))=8711517
oh=Fn9952(m,hK,og)
a=m.M
*_i32(a,uint32(aB)+16)=hL
*_i32(a,uint32(aB)+12)=hL
*_i32(a,uint32(aB)+8)=oh
dK=oe+8
d5:hM= *_i32(a,uint32(dK))
if hM!=0{dK=hM+12
goto d5
}
*_i32(a,uint32(dK))=aB
*_i32(a,uint32(b)+224)=200
dL=Fn9949(m,8447544,b+224)
a=m.M
oi=m.ExcPending
if oi!=0{goto a
}
oj=Fn37997(m,dL)
a=m.M
hN=0
aC=Fn38022(m,20)
a=m.M
*_i32(a,uint32(aC)+4)=4
*_i32(a,uint32(aC))=8984818
ok=Fn9952(m,dL,oj)
a=m.M
*_i32(a,uint32(aC)+16)=hN
*_i32(a,uint32(aC)+12)=hN
*_i32(a,uint32(aC)+8)=ok
Fn38023(m,dL)
a=m.M
dM=C+8
d6:hO= *_i32(a,uint32(dM))
if hO!=0{dM=hO+12
goto d6
}
*_i32(a,uint32(dM))=aC
hP=8510267
ol=Fn37997(m,hP)
a=m.M
dN=ol+1
bq=Fn38022(m,dN)
a=m.M
if bq==0{goto V
}
if dN==0{goto V
}
base.MemoryCopy(m,bq,hP,dN)
V:om=Fn37997(m,bq)
a=m.M
br=Fn38022(m,16)
a=m.M
*_i64(a,uint32(br)+4)=1
b3= *_i32(a,uint32(D)+4)
if b3!=0{goto d7
}
d8: *_i32(a,uint32(br)+12)=om
*_i32(a,uint32(br))=bq
*_i32(a,uint32(D)+4)=br
oo=Fn38006(m,bq,9357596)
a=m.M
if oo!=0{goto d9
}
ea:dO=C+12
eb:hR= *_i32(a,uint32(dO))
if hR!=0{dO=hR+16
goto eb
}
*_i32(a,uint32(dO))=D
op= *_i32(a,uint32(l0))
dP=op+12
ec:hS= *_i32(a,uint32(dP))
if hS!=0{dP=hS+16
goto ec
}
*_i32(a,uint32(dP))=C
goto b
d7:on= *_i32(a,uint32(b3)+4)
if on==0{goto W
}
hQ= *_i32(a,uint32(b3))
if hQ==0{goto W
}
Fn38023(m,hQ)
a=m.M
W:Fn38023(m,b3)
a=m.M
goto d8
d9: *_i32(a,uint32(br)+8)=1
goto ea
dp:oI= *_i32(a,uint32(b4)+4)
if oI==0{goto X
}
h2= *_i32(a,uint32(b4))
if h2==0{goto X
}
Fn38023(m,h2)
a=m.M
X:Fn38023(m,b4)
a=m.M
goto dq
dr: *_i32(a,uint32(bt)+8)=1
goto ds
bG:h8=9026246
h9=8
ia=0
aH=Fn38022(m,20)
a=m.M
*_i32(a,uint32(aH)+4)=h9
*_i32(a,uint32(aH))=h8
oV=Fn9952(m,h8,h9)
a=m.M
*_i32(a,uint32(aH)+16)=ia
*_i32(a,uint32(aH)+12)=ia
*_i32(a,uint32(aH)+8)=oV
dZ=h7+8
ed:ib= *_i32(a,uint32(dZ))
if ib!=0{dZ=ib+12
goto ed
}
*_i32(a,uint32(dZ))=aH
goto b
aJ:pb= *_i32(a,uint32(b5)+4)
if pb==0{goto Y
}
io= *_i32(a,uint32(b5))
if io==0{goto Y
}
Fn38023(m,io)
a=m.M
Y:Fn38023(m,b5)
a=m.M
goto aK
aL: *_i32(a,uint32(bv)+8)=1
goto aM
az:pr= *_i32(a,uint32(b6)+4)
if pr==0{goto Z
}
iA= *_i32(a,uint32(b6))
if iA==0{goto Z
}
Fn38023(m,iA)
a=m.M
Z:Fn38023(m,b6)
a=m.M
goto aA
aB: *_i32(a,uint32(bx)+8)=1
goto aC
ap:pH= *_i32(a,uint32(b7)+4)
if pH==0{goto aa
}
iM= *_i32(a,uint32(b7))
if iM==0{goto aa
}
Fn38023(m,iM)
a=m.M
aa:Fn38023(m,b7)
a=m.M
goto aq
ar: *_i32(a,uint32(bz)+8)=1
goto as
}
func Fn14546(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var dY,dZ,d0,d1,d2,d3,ai,bM,d4,aj,bN,d5,ak,bO,d6,al int32
var bP,A,d7,bQ,d8,am,bR,d9,an,ea,B,eb,h,ec,C,ed int32
var bS,ao,ee,bT,ef,R,ap,eg,aq,bU,eh,ei,ej,bV,ek,el int32
var em,bW,bX,bY,ar,en,eo,ep,eq,er,es,et,eu,bZ,b0,b1 int32
var ev,D,as,E,b2,ew,c,b,b3,ex,ey,ez,eA,eB,eC,b4 int32
var eD,g,eE,b5,eF,eG,b6,eH,b7,eI,b8,at,b9,ca,eJ,cb int32
var eK,cc,au,cd,av,ce,aw,eL,eM,ax,cf,eN,cg,ay,eO,eP int32
var az,eQ,aA,ch,ci,eR,eS,eT,cj,eU,ck,eV,F,aB,eW,t int32
var eX,cl,cm,cn,S,co,eY,cp,cq,eZ,e0,e1,cr,aC,cs,ct int32
var aD,e2,cu,e3,e4,aE,cv,aF,e5,e6,aG,cw,e7,cx,aH,e8 int32
var cy,e9,cz,aI,T,fa,fb,fc,G,aJ,cA,cB,cC,cD,cE,cF int32
var aK,H,i,U,I,cG,fd,V,fe,cH,cI,J,K,cJ,ff,cK int32
var W,aL,fg,fh,cL,fi,fj,fk,fl,fm,aM,aN,n,cM,X,fn int32
var aO,u,fo,fp,fq,aP,fr,fs,aQ,v,cN,w,cO,aR,ft,fu int32
var fv,cP,fw,cQ,aS,cR,fx,cS,cT,fy,cU,fz,aT,j,f,fA int32
var fB,fC,fD,fE,fF,fG,fH,cV,k,cW,fI,fJ,fK,fL,fM,fN int32
var fO,fP,aU,fQ,fR,fS,fT,cX,aV,cY,fU,cZ,c0,fV,fW,aW int32
var fX,x,fY,aX,aY,c1,fZ,aZ,c2,f0,a0,c3,f1,a1,a2,c4 int32
var f2,a3,a4,f3,f4,a5,c5,a6,f5,f6,a7,c6,f7,c7,a8,a9 int32
var c8,ba,f8,f9,bb,c9,ga,da,bc,Y,bd,be,o,Z,db,bf int32
var gb,dc,dd,bg,gc,de,gd,bh,aa,bi,L,ge,df,p,dg,gf int32
var dh,bj,di,dj,gg,gh,dk,N,dl,dm,dn,gi,do,dp,ab,gj int32
var dq,gk,bk,gl,bl,gm,gn,gp,gq,gr,gs,bm,dr,gt,bn,ds int32
var gu,gv,bo,dt,gw,bp,bq,du,gx,br,gy,gz,gA,gB,gC,gD int32
var q,dv,gE,dw,gF,dx,bs,dy,gG,dz,O,ac,gH,gI,gJ,gK int32
var gL,gM,dA,bt,gN,gO,gP,ad,gQ,gR,gS,dB,gT,dC,ae,gU int32
var bu,gV,l,gW,bv,dD,bw,gX,y,gY,gZ,dE,g0,g1,bx,g2 int32
var r,g3,af,g4,by,g5,g6,dF,bz,g7,d,g8,z,g9,ha,dG int32
var hb,bA,hc,bB,bC,hd,s,he,ag,hf,bD,dH,hg,P,Q,hh int32
var dI,bE,hi,hj,hk,dJ,bF,hl,dK,dL,hm,hn,ho,dM,hp,hq int32
var hr,hs,ht,dN,bG,bH,hu,dO,hv,hw,hx,hy,dP,hz,dQ,hA int32
var hB,hC,hD,hE,hF,dR,bI,hG,hH,dS,hI,hJ,bJ,ah,bK,dT int32
var dU,hK,dV,hL,hM,hN,hO,hP,hQ,e,dW,hR,bL,hS,hT,dX int32
var hU,hV,hW int32
var hX,hY,hZ,h0,h1,h2 int64
_,_,_=fe,fu,hD
dY=m.G0
dZ=m.G4
if dY-dZ<65536{goto aK
}
d0=m.G0
m.G0=d0-32
d1= *_i32(a,uint32(l1)+28)
d2=int32(*_u8(a,uint32(d1)+16))
if d2&1!=0{goto d
}
d3= *_i32(a,uint32(l0)+68)
ai=0
if l1==ai{aj=ai
goto G
}
bM= *_i32(a,uint32(l1)+28)
if bM==0{aj=ai
goto G
}
d4= *_i32(a,uint32(bM)+16)
aj=base.B2i32(d4&8!=0)
G:if aj==0{goto aL
}
aM:ak=0
if l1==ak{al=ak
goto H
}
bO= *_i32(a,uint32(l1)+28)
if bO==0{al=ak
goto H
}
d6= *_i32(a,uint32(bO)+16)
al=base.B2i32(d6&131072!=0)
H:if al!=0{goto v
}
bP=0
A= *_i32(a,uint32(l0)+68)
d7= *_i32(a,uint32(A)+112)
bQ= *_i32(a,uint32(A)+116)
if bP<d7-bQ{goto aN
}
w:bZ= *_i32(a,uint32(l1)+28)
if bZ==0{goto I
}
b0= *_i32(a,uint32(bZ))
if b0==70{goto aO
}
if b0!=36{goto I
}
b1=8
aP:ev= *_i32(a,uint32(l0)+uint32(_consts[77]))
*_i32(a,uint32(l0)+uint32(_consts[77]))=b1|ev
I:D=2
as=base.B2i32(l2==D)
if l2==D{goto aQ
}
E=1
aR:b2=Fn14735(m,l0,E)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
if b2!=0{goto aS
}
bL=l1
aT:hS= *_i32(a,uint32(bL)+28)
hT=int32(*_u8(a,uint32(hS)+17))
if hT&128!=0{goto d
}
dX=0
Fn14607(m,l0,bL,dX,602,dX)
a=m.M
hU=m.ExcPending
if hU!=0{goto a
}
J:hW=m.G0
m.G0=hW+32
return
aK:base.Wasm_trap_unreachable()
for{}
d:goto J
v:am=0
if l1==am{an=am
goto K
}
bR= *_i32(a,uint32(l1)+28)
if bR==0{an=am
goto K
}
d9= *_i32(a,uint32(bR)+16)
an=base.B2i32(d9&16!=0)
K:if an==0{goto w
}
ea= *_i32(a,uint32(l1)+60)
if ea!=0{goto l
}
B= *_i32(a,uint32(l1)+28)
if B==0{goto l
}
eb= *_i32(a,uint32(B)+16)
if eb&2064!=16{goto l
}
h= *_i32(a,uint32(l0)+68)
ec= *_i32(a,uint32(B))
switch ec-27{case 0,27:goto l
default:case 9:goto aU
}
C= *_i32(a,uint32(h)+112)
if C-1<0{R=C
goto L
}
ed= *_i32(a,uint32(h)+104)
bS=C
ao=ed+C<<4-12
aV:ee= *_i32(a,uint32(ao))
if ee==B{goto l
}
bT=bS-1
if 0<bT{bS=bT
ao=ao-16
goto aV
}
R=C
L:ap= *_i32(a,uint32(h)+108)
if uint32(R+1)<=uint32(ap){goto aW
}
if ap!=0{goto aX
}
aq=6
aY: *_i32(a,uint32(h)+108)=aq<<1
bU= *_i32(a,uint32(l0)+uint32(_consts[78]))
eh= *_i32(a,uint32(h)+104)
ei= *_i32(a,uint32(bU))
ej= *_i32(a,uint32(ei)+4)
bV=m.T0[ej].(func(*base.Module,int32,int32,int32)int32)(m,bU,eh,aq<<5)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
*_i32(a,uint32(h)+104)=bV
el= *_i32(a,uint32(l1)+28)
em= *_i32(a,uint32(h)+112)
bW=em
bX=bV
bY=el
aZ:ar=bX+bW<<4
*_i32(a,uint32(ar)+4)=bY
en= *_i32(a,uint32(l0)+uint32(_consts[78]))
eo= *_i32(a,uint32(l1)+32)
ep=Fn14437(m,en,eo)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
*_i32(a,uint32(ar)+8)=ep
er= *_i32(a,uint32(l1)+20)
es=Fn14474(m,l0,er)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
*_i32(a,uint32(ar)+12)=es
eu= *_i32(a,uint32(h)+112)
*_i32(a,uint32(h)+112)=eu+1
l:goto w
aL:bN= *_i32(a,uint32(l1)+28)
if bN==0{goto v
}
d5= *_i32(a,uint32(bN))
if d5!=32{goto v
}
goto aM
aN: *_i32(a,uint32(A)+96)=bP
d8= *_i32(a,uint32(A)+104)
*_i32(a,uint32(A)+100)=d8+bQ<<4
goto w
aU:ef= *_i32(a,uint32(h)+112)
R=ef
goto L
aW:eg= *_i32(a,uint32(h)+104)
bW=R
bX=eg
bY=B
goto aZ
aX:aq=ap
goto aY
a:return
aO:b1=4
goto aP
f:Fn14541(m,l0,c)
a=m.M
hV=m.ExcPending
if hV!=0{goto a
}
goto d
aQ:E=D
goto aR
aS:c=l1
b=b2
a0:b3= *_i32(a,uint32(c)+28)
ex= *_i32(a,uint32(b)+28)
if b3!=ex{goto e
}
ey= *_i32(a,uint32(b)+44)
switch ey-5{case 0:goto a1
case 1:goto a2
default:}
e:aE=0
cv= *_i32(a,uint32(l0)+68)
aF= *_i32(a,uint32(cv)+112)
if aF-1<aE{aH=aE
goto M
}
e5= *_i32(a,uint32(cv)+104)
e6= *_i32(a,uint32(b)+28)
aG=e5+aF<<4-12
cw=aF
a3:e7= *_i32(a,uint32(aG))
if e6!=e7{goto a4
}
aH=1
M:if aH==0{goto k
}
e8= *_i32(a,uint32(b)+44)
if e8!=5{goto k
}
cy= *_i32(a,uint32(b)+28)
if cy==0{goto k
}
e9= *_i32(a,uint32(cy))
if e9!=85{goto k
}
cz= *_i32(a,uint32(l0)+128)
aI= *_i32(a,uint32(l0)+68)
T= *_i32(a,uint32(aI)+36)
fa= *_i32(a,uint32(l0)+472)
if fa!=0{goto N
}
fb= *_i32(a,uint32(aI)+28)
if fb!=0{goto N
}
G=0
a5:aJ=0
cA=base.B2i32(T&8188!=aJ)|base.B2i32(uint32(cz-3)<2)
if cA!=0{goto a6
}
cB=base.B2i32(cz&-3==aJ)
a7:if T==0{goto a8
}
if base.B2i32(T!=393216)|G!=0{goto a9
}
cK=131072
ba:W=cK
x:if W==131072{goto k
}
aL=613
O:Fn14607(m,l0,c,b,aL,0)
a=m.M
fg=m.ExcPending
if fg!=0{goto a
}
k:if b==0{goto bb
}
fh= *_i32(a,uint32(b)+44)
cL=base.B2i32(fh==4)
bc:if cL!=0{goto bd
}
aN= *_i32(a,uint32(b)+44)
if 13<uint32(aN){goto p
}
if int32(1)<<(uint(aN)%32)&7948==0{goto be
}
*_i32(a,uint32(b))=c
aO= *_i32(a,uint32(c)+16)
*_i32(a,uint32(b)+4)=aO
if aO==0{goto P
}
*_i32(a,uint32(aO)+8)=b
Q: *_i32(a,uint32(c)+16)=b
bf:v=1
m:if v!=0{e=c
goto b
}
cN= *_i32(a,uint32(b)+28)
if cN==0{goto g
}
w= *_i32(a,uint32(cN))
if w==48{goto bg
}
fu=base.B2i32(w!=80)
if w!=80{goto q
}
fv= *_i32(a,uint32(b)+44)
switch fv-5{case 0:goto bh
case 1:goto R
default:}
h:bo=0
if b==bo{bp=bo
goto S
}
dt= *_i32(a,uint32(b)+28)
if dt==0{bp=bo
goto S
}
gw= *_i32(a,uint32(dt)+16)
bp=base.B2i32(gw&16384!=0)
S:if bp==0{goto T
}
bq=0
if c==bq{br=bq
goto U
}
du= *_i32(a,uint32(c)+28)
if du==0{br=bq
goto U
}
gx= *_i32(a,uint32(du)+16)
br=base.B2i32(gx&16384!=0)
U:if br==0{goto T
}
gy= *_i32(a,uint32(b)+28)
gz= *_i32(a,uint32(c)+28)
if gy==gz{goto bi
}
Fn14607(m,l0,c,b,601,0)
a=m.M
gC=m.ExcPending
if gC!=0{goto a
}
gD= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(gD)+12)=1
bj:if l2!=2{goto f
}
goto d
bk:bL=e
goto aT
b:dW=Fn14735(m,l0,E)
a=m.M
hR=m.ExcPending
if hR!=0{goto a
}
if dW!=0{c=e
b=dW
goto a0
}
goto bk
V:hQ= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(hQ)+12)=1
e=c
goto b
a1:av=0
ce= *_i32(a,uint32(l0)+68)
aw= *_i32(a,uint32(ce)+112)
if aw-1<av{ay=av
goto W
}
eL= *_i32(a,uint32(ce)+104)
eM= *_i32(a,uint32(b)+28)
ax=eL+aw<<4-12
cf=aw
bl:eN= *_i32(a,uint32(ax))
if eM!=eN{goto bm
}
ay=1
W:if ay==0{goto e
}
eO= *_i32(a,uint32(b)+60)
if eO!=0{goto e
}
eP= *_i32(a,uint32(c)+60)
if eP!=0{goto e
}
az= *_i32(a,uint32(b)+28)
if az==0{goto e
}
eQ=int32(*_u8(a,uint32(az)+16))
if eQ&16==0{goto e
}
aA= *_i32(a,uint32(az))
ch=aA-85
if int32(1)<<(uint(ch)%32)&1613825!=0{goto bn
}
ci=0
bo:if ci!=0{goto e
}
switch aA-1{case 0,12:goto e
case 1,2,3,4,5,6,7,8,9,10,11:goto bp
default:}
if aA==36{goto e
}
bp:eR= *_i32(a,uint32(l0)+108)
if eR==0{goto e
}
eS= *_i32(a,uint32(c)+12)
if eS==0{goto r
}
eT= *_i32(a,uint32(b)+20)
if eT!=0{goto r
}
cj= *_i32(a,uint32(c)+16)
if cj==0{goto bq
}
eU= *_i32(a,uint32(cj)+44)
ck=base.B2i32(eU==4)
br:if ck==0{goto r
}
eV= *_i32(a,uint32(l0)+68)
F= *_i32(a,uint32(c)+16)
aB=0
eW=m.G0
t=eW-16
m.G0=t
if F==aB{goto bs
}
eX= *_i32(a,uint32(F)+44)
cl=base.B2i32(eX==4)
bt:if cl==0{aD=aB
goto X
}
cm= *_i32(a,uint32(F)+40)
cn= *_i32(a,uint32(F)+36)
if uint32(cm)<=uint32(cn){aD=aB
goto X
}
*_i32(a,uint32(t)+12)=0
S=cn
co=cm
bu:eY= *_i32(a,uint32(eV)+84)
cp=eY+S
cq=int32(*_i8(a,uint32(cp)))
*_i32(a,uint32(t)+12)=cq&255
if cq<0{goto bv
}
cr=S
aC=co
bw:cs=cr+1
if uint32(cs)<uint32(aC){S=cs
co=aC
goto bu
}
ct= *_i32(a,uint32(t)+12)
aD=base.B2i32(ct==32)|base.B2i32(ct==10)
X:m.G0=t+16
if aD!=0{goto r
}
Fn14607(m,l0,c,b,562,0)
a=m.M
e2=m.ExcPending
if e2!=0{goto a
}
*_i32(a,uint32(b)+44)=6
goto V
a2:ez=int32(*_u8(a,uint32(b3)+16))
if ez&16!=0{goto bx
}
by:Fn14716(m,l0,b)
a=m.M
eB=m.ExcPending
if eB!=0{goto a
}
if l2!=2{goto bz
}
bA:b4= *_i32(a,uint32(c)+28)
if b4==0{goto i
}
eD= *_i32(a,uint32(b4))
if eD!=36{goto i
}
g= *_i32(a,uint32(c)+12)
if g==0{goto i
}
eE= *_i32(a,uint32(c)+16)
if g!=eE{goto i
}
b5= *_i32(a,uint32(g)+28)
if b5==0{goto i
}
eF= *_i32(a,uint32(b5))
if eF!=1{goto i
}
hX= *_i64(a,uint32(c))
*_i64(a,uint32(g))=hX
hY= *_i64(a,uint32(g)+12)
*_i64(a,uint32(c)+12)=hY
eG= *_i32(a,uint32(c)+8)
*_i32(a,uint32(g)+8)=eG
*_i32(a,uint32(c))=g
*_i32(a,uint32(g)+12)=c
*_i64(a,uint32(c)+4)=0
b6= *_i32(a,uint32(g)+4)
if b6!=0{goto bB
}
eH= *_i32(a,uint32(g))
*_i32(a,uint32(eH)+12)=g
bC:b7= *_i32(a,uint32(g)+8)
if b7!=0{goto bD
}
eI= *_i32(a,uint32(g))
*_i32(a,uint32(eI)+16)=g
bE:b8= *_i32(a,uint32(g)+12)
if b8!=0{goto bF
}
bG:ca= *_i32(a,uint32(c)+4)
if ca!=0{goto bH
}
eJ= *_i32(a,uint32(c))
*_i32(a,uint32(eJ)+12)=c
bI:cb= *_i32(a,uint32(c)+8)
if cb!=0{goto bJ
}
eK= *_i32(a,uint32(c))
*_i32(a,uint32(eK)+16)=c
bK:cc= *_i32(a,uint32(c)+12)
if cc!=0{goto bL
}
i: *_i32(a,uint32(c)+56)=1
goto f
bx:Fn14476(m,l0,b)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
goto by
bz:Fn14541(m,l0,c)
a=m.M
eC=m.ExcPending
if eC!=0{goto a
}
goto bA
bB: *_i32(a,uint32(b6)+8)=g
goto bC
bD: *_i32(a,uint32(b7)+4)=g
goto bE
bF:at=b8
bM: *_i32(a,uint32(at))=g
b9= *_i32(a,uint32(at)+8)
if b9!=0{at=b9
goto bM
}
goto bG
bH: *_i32(a,uint32(ca)+8)=c
goto bI
bJ: *_i32(a,uint32(cb)+4)=c
goto bK
bL:au=cc
bN: *_i32(a,uint32(au))=c
cd= *_i32(a,uint32(au)+8)
if cd!=0{au=cd
goto bN
}
goto i
bm:cg=cf-1
if 0<cg{ax=ax-16
cf=cg
goto bl
}
ay=av
goto W
bn:ci=base.B2i32(uint32(ch)<=20)
goto bo
r:cu=612
e3= *_i32(a,uint32(b)+20)
if e3==0{aL=cu
goto O
}
e4= *_i32(a,uint32(c)+20)
if e4==0{aL=cu
goto O
}
goto k
bq:ck=0
goto br
bs:cl=0
goto bt
bv:eZ=Fn14453(m,cp,t+12)
a=m.M
e0=m.ExcPending
if e0!=0{goto a
}
e1= *_i32(a,uint32(F)+40)
cr=eZ+S
aC=e1
goto bw
a4:cx=cw-1
if 0<cx{aG=aG-16
cw=cx
goto a3
}
aH=aE
goto M
N:fc= *_i32(a,uint32(l0)+204)
G=base.B2i32(fc==0)
goto a5
a6:cB=aJ
goto a7
a8:cC=131072
if G!=0{goto bO
}
cD=cC
bP:if T!=0{goto bQ
}
cE=cD
bR:W=cE
goto x
bO:cD=262144
goto bP
bQ:cE=cC
goto bR
a9:cF= *_i32(a,uint32(aI)+32)
if cB&G==0{goto bS
}
if cF&393216==262144{W=262144
goto x
}
bS:aK=0
H=aK
i=aK
U=24027152
I=aK
bT:if int32(1)<<(uint(H)%32)&659455!=0{goto bU
}
cG=0
bV:if cG!=0{J=i
K=I
goto y
}
if cA&base.B2i32(uint32(H-17)<4294967285)!=0{J=i
K=I
goto y
}
fd= *_i32(a,uint32(U+4))
if fd&cF==0{J=i
K=I
goto y
}
V= *_i32(a,uint32(U))
fe=base.B2i32(uint32(i-1)<uint32(V))
if uint32(i-1)<uint32(V){goto bW
}
cH=H
bX:if uint32(i-1)<uint32(V){goto bY
}
cI=V
bZ:J=cI
K=cH
y:cJ=H+1
if cJ!=19{H=cJ
i=J
U=U+28
I=K
goto bT
}
if J==0{goto b0
}
ff= *_i32(a,uint32(K*28)+uint32(_consts[79]))
cK=ff
goto ba
bU:cG=G
goto bV
bW:cH=I
goto bX
bY:cI=i
goto bZ
b0:W=0
goto x
g:Fn14607(m,l0,c,b,565,0)
a=m.M
hO=m.ExcPending
if hO!=0{goto a
}
Fn14716(m,l0,b)
a=m.M
hP=m.ExcPending
if hP!=0{goto a
}
e=c
goto b
b1:aY=0
if b==aY{aZ=aY
goto Y
}
c1= *_i32(a,uint32(b)+28)
if c1==0{aZ=aY
goto Y
}
fZ= *_i32(a,uint32(c1)+16)
aZ=base.B2i32(fZ&16!=0)
Y:if aZ==0{goto s
}
c2= *_i32(a,uint32(b)+28)
if c2!=0{goto b2
}
b3:a0=0
if b==a0{a1=a0
goto Z
}
c3= *_i32(a,uint32(b)+28)
if c3==0{a1=a0
goto Z
}
f1= *_i32(a,uint32(c3)+16)
a1=base.B2i32(f1&2048!=0)
Z:if a1!=0{goto s
}
a2=0
if c==a2{a3=a2
goto aa
}
c4= *_i32(a,uint32(c)+28)
if c4==0{a3=a2
goto aa
}
f2= *_i32(a,uint32(c4)+16)
a3=base.B2i32(f2&16!=0)
aa:if a3==0{goto s
}
a4= *_i32(a,uint32(c)+28)
if a4!=0{goto b4
}
b5:f4= *_i32(a,uint32(b)+28)
if f4==a4{goto n
}
a5=0
c5= *_i32(a,uint32(l0)+68)
a6= *_i32(a,uint32(c5)+112)
if a6-1<a5{a8=a5
goto ab
}
f5= *_i32(a,uint32(c5)+104)
f6= *_i32(a,uint32(b)+28)
a7=f5+a6<<4-12
c6=a6
b6:f7= *_i32(a,uint32(a7))
if f6!=f7{goto b7
}
a8=1
ab:if a8==0{goto n
}
a9=0
c8= *_i32(a,uint32(l0)+68)
ba= *_i32(a,uint32(c8)+112)
if ba-1<a9{bc=a9
goto ac
}
f8= *_i32(a,uint32(c8)+104)
f9= *_i32(a,uint32(c)+28)
bb=f8+ba<<4-12
c9=ba
b8:ga= *_i32(a,uint32(bb))
if f9!=ga{goto b9
}
bc=1
ac:if bc==0{goto n
}
if c==0{goto c
}
Y= *_i32(a,uint32(l0)+68)
if Y==0{goto c
}
if b==0{goto c
}
bd= *_i32(a,uint32(c)+28)
if bd==0{goto c
}
be= *_i32(a,uint32(b)+28)
if be==0{goto c
}
o= *_i32(a,uint32(Y)+112)
if o-1<0{goto c
}
Z= *_i32(a,uint32(Y)+104)
db=o
bf=Z+o<<4-12
ca:gb= *_i32(a,uint32(bf))
if bd!=gb{goto cb
}
if o-1<0{goto c
}
dd=o
bg=o<<4+Z-12
cc:gc= *_i32(a,uint32(bg))
if be!=gc{goto cd
}
gd= *_i32(a,uint32(Y)+116)
bh=o-gd
if uint32(bh+2147483647)<2147483649{goto c
}
aa=bh
bi=bh-1
ce:L=Z+bi<<4
ge= *_i32(a,uint32(L)+4)
if ge!=bd{bj=bi
goto ad
}
df=aa-2
if df<0{bj=df
goto ad
}
p=Z+aa<<4-32
dg=aa-1
cf:gf= *_i32(a,uint32(p+4))
if be!=gf{goto cg
}
hZ= *_i64(a,uint32(p)+8)
h0= *_i64(a,uint32(L)+8)
*_i64(a,uint32(p)+8)=h0
h1= *_i64(a,uint32(p))
h2= *_i64(a,uint32(L))
*_i64(a,uint32(p))=h2
*_i64(a,uint32(L)+8)=hZ
*_i64(a,uint32(L))=h1
dj=1
ch:if dj==0{goto n
}
Fn14607(m,l0,c,b,616,0)
a=m.M
gg=m.ExcPending
if gg!=0{goto a
}
gh= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(gh)+12)=1
if c==0{goto t
}
dk= *_i32(a,uint32(c)+28)
if dk==0{goto t
}
N= *_i32(a,uint32(l0)+68)
dl= *_i32(a,uint32(N)+112)
dm= *_i32(a,uint32(N)+116)
dn=dl-dm
if dn<=0{goto t
}
gi= *_i32(a,uint32(N)+104)
do=4
dp=dn+1
ab=gi+(dl<<(uint(do)%32)-dm<<(uint(do)%32))-16
ci:gj= *_i32(a,uint32(ab+4))
if dk!=gj{goto cj
}
*_i32(a,uint32(N)+96)=0
*_i32(a,uint32(N)+100)=ab
t:if l2!=2{goto f
}
goto d
ae: *_i32(a,uint32(c)+16)=b
x=Fn14731(m,l0,17)
a=m.M
fY=m.ExcPending
if fY!=0{goto a
}
*_i32(a,uint32(x))=c
aX= *_i32(a,uint32(c)+16)
*_i32(a,uint32(x)+4)=aX
if aX!=0{goto ck
}
*_i32(a,uint32(c)+12)=x
*_i32(a,uint32(c)+16)=x
e=c
goto b
cl: *_i32(a,uint32(c)+12)=b
goto ae
cm:fX= *_i32(a,uint32(b)+44)
if fX!=6{goto h
}
*_i32(a,uint32(b)+44)=5
goto h
R:cX= *_i32(a,uint32(c))
if cX!=0{goto cn
}
co:c0=0
Fn14528(m,l0,b,17,c0,c0)
a=m.M
fV=m.ExcPending
if fV!=0{goto a
}
Fn14541(m,l0,c)
a=m.M
fW=m.ExcPending
if fW!=0{goto a
}
*_i32(a,uint32(b))=c
aW= *_i32(a,uint32(c)+16)
*_i32(a,uint32(b)+4)=aW
if aW==0{goto cl
}
*_i32(a,uint32(aW)+8)=b
goto ae
q:if w==17{goto cm
}
if w==81{goto g
}
fT= *_i32(a,uint32(b)+44)
if fT!=6{goto h
}
if w!=80{goto b1
}
goto R
af: *_i32(a,uint32(c)+16)=b
fQ= *_i32(a,uint32(b)+28)
fR= *_i32(a,uint32(fQ)+20)
m.T0[fR].(func(*base.Module,int32,int32,int32))(m,l0,b,E)
a=m.M
fS=m.ExcPending
if fS!=0{goto a
}
e=c
goto b
cp: *_i32(a,uint32(c)+12)=b
goto af
ag: *_i32(a,uint32(c)+12)=b
*_i32(a,uint32(c)+16)=b
e=c
goto b
bb:cL=0
goto bc
bd:if l2==D{goto ah
}
fi= *_i32(a,uint32(c)+12)
if fi!=0{goto ah
}
Fn14541(m,l0,c)
a=m.M
fj=m.ExcPending
if fj!=0{goto a
}
ah:fk= *_i32(a,uint32(b)+36)
fl= *_i32(a,uint32(b)+40)
if uint32(fl)<=uint32(fk){goto cq
}
*_i32(a,uint32(b))=c
aM= *_i32(a,uint32(c)+16)
*_i32(a,uint32(b)+4)=aM
if aM==0{goto ag
}
*_i32(a,uint32(aM)+8)=b
*_i32(a,uint32(c)+16)=b
e=c
goto b
cq:Fn14716(m,l0,b)
a=m.M
fm=m.ExcPending
if fm!=0{goto a
}
e=c
goto b
ai: *_i32(a,uint32(b))=n
*_i32(a,uint32(b)+4)=0
*_i32(a,uint32(b)+8)=X
*_i32(a,uint32(n)+12)=b
goto bf
cr: *_i32(a,uint32(n)+16)=b
goto ai
P: *_i32(a,uint32(c)+12)=b
goto Q
p:u=0
fo= *_i32(a,uint32(b)+28)
if fo==u{v=u
goto m
}
fp=Fn14580(m,b)
a=m.M
if fp==0{v=u
goto m
}
fq=Fn14583(m,b)
a=m.M
if fq==0{v=u
goto m
}
aP= *_i32(a,uint32(b)+28)
if aP!=0{goto cs
}
ct:fs=int32(*_u8(a,uint32(aP)+9))
if fs&224==0{v=u
goto m
}
*_i32(a,uint32(b))=c
aQ= *_i32(a,uint32(c)+16)
*_i32(a,uint32(b)+4)=aQ
if aQ==0{goto P
}
*_i32(a,uint32(aQ)+8)=b
goto Q
be:if aN!=13{goto p
}
n=c
cu:if n==0{goto p
}
cM= *_i32(a,uint32(n))
if cM!=0{n=cM
goto cu
}
X= *_i32(a,uint32(n)+12)
if X==0{goto cr
}
fn= *_i32(a,uint32(X)+44)
if fn==13{goto p
}
*_i32(a,uint32(X)+4)=b
goto ai
cs:fr= *_i32(a,uint32(aP))
if fr!=0{v=u
goto m
}
goto ct
bg:if b==0{goto cv
}
cO= *_i32(a,uint32(b)+44)
if cO==5{goto cw
}
aR=base.B2i32(cO==7)
aj:if aR!=0{goto g
}
ft= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(ft)+12)=1
if l2!=2{goto f
}
goto d
cv:aR=0
goto aj
cw:aR=1
goto aj
bh:if l2==D{goto z
}
cP= *_i32(a,uint32(c)+28)
if cP!=0{goto cx
}
cy:cQ= *_i32(a,uint32(c))
if cQ!=0{goto cz
}
cA:if c==0{goto q
}
cT= *_i32(a,uint32(c)+28)
if cT==0{goto q
}
fy= *_i32(a,uint32(cT))
if fy!=4{goto q
}
cU= *_i32(a,uint32(l0)+68)
fz= *_i32(a,uint32(cU)+32)
*_i32(a,uint32(cU)+32)=fz& -293
*_i32(a,uint32(b))=c
aT= *_i32(a,uint32(c)+16)
*_i32(a,uint32(b)+4)=aT
if aT==0{goto cp
}
*_i32(a,uint32(aT)+8)=b
goto af
z:j=17
f=27832384
cB:fA= *_i32(a,uint32(f-96))
if fA==j{goto cC
}
fB= *_i32(a,uint32(f+-64))
if fB==j{goto cD
}
fC= *_i32(a,uint32(f-32))
if fC==j{goto cE
}
fD= *_i32(a,uint32(f))
if fD==j{cV=f
goto ak
}
fE= *_i32(a,uint32(f+32))
if fE==j{goto cF
}
fF= *_i32(a,uint32(f- -64))
if fF==j{goto cG
}
fG= *_i32(a,uint32(f+96))
if fG==j{goto cH
}
fH= *_i32(a,uint32(f+128))
if fH==j{goto cI
}
if uint32(f+160)<27837152{f=f+256
goto cB
}
k=0
j: *_i32(a,uint32(b)+28)=k
cW= *_i32(a,uint32(l0)+uint32(_consts[78]))
fI= *_i32(a,uint32(b)+32)
fJ= *_i32(a,uint32(cW))
fK= *_i32(a,uint32(fJ)+8)
m.T0[fK].(func(*base.Module,int32,int32))(m,cW,fI)
a=m.M
fL=m.ExcPending
if fL!=0{goto a
}
fM= *_i32(a,uint32(l0)+uint32(_consts[78]))
fN=Fn14437(m,fM,8682150)
a=m.M
fO=m.ExcPending
if fO!=0{goto a
}
*_i32(a,uint32(b)+32)=fN
Fn14541(m,l0,c)
a=m.M
fP=m.ExcPending
if fP!=0{goto a
}
*_i32(a,uint32(b))=c
aU= *_i32(a,uint32(c)+16)
*_i32(a,uint32(b)+4)=aU
if aU==0{goto ag
}
*_i32(a,uint32(aU)+8)=b
*_i32(a,uint32(c)+16)=b
e=c
goto b
cx:fw= *_i32(a,uint32(cP))
if fw==32{goto z
}
goto cy
cz:aS=cQ
cJ:cR= *_i32(a,uint32(aS)+28)
if cR!=0{goto cK
}
cL:cS= *_i32(a,uint32(aS))
if cS!=0{aS=cS
goto cJ
}
goto cA
cK:fx= *_i32(a,uint32(cR))
if fx==32{goto z
}
goto cL
ak:k=cV
goto j
cC:cV=f-96
goto ak
cD:k=f+ -64
goto j
cE:k=f-32
goto j
cF:k=f+32
goto j
cG:k=f- -64
goto j
cH:k=f+96
goto j
cI:k=f+128
goto j
cn:aV=cX
cM:cY= *_i32(a,uint32(aV)+28)
if cY!=0{goto cN
}
cO:cZ= *_i32(a,uint32(aV))
if cZ!=0{aV=cZ
goto cM
}
goto co
cN:fU= *_i32(a,uint32(cY))
if fU==80{goto h
}
goto cO
ck: *_i32(a,uint32(aX)+8)=x
*_i32(a,uint32(c)+16)=x
e=c
goto b
s:gs= *_i32(a,uint32(d3)+24)
if gs==0{goto h
}
bm=0
if b==bm{bn=bm
goto al
}
dr= *_i32(a,uint32(b)+28)
if dr==0{bn=bm
goto al
}
gt= *_i32(a,uint32(dr)+16)
bn=base.B2i32(gt&128!=0)
al:if bn==0{goto cP
}
cQ:gv= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(gv)+12)=1
goto f
b2:f0= *_i32(a,uint32(c2))
if f0==1{goto s
}
goto b3
n:Fn14476(m,l0,c)
a=m.M
gk=m.ExcPending
if gk!=0{goto a
}
bk= *_i32(a,uint32(c)+28)
if bk!=0{goto cR
}
cS:bl= *_i32(a,uint32(b)+28)
if bl==0{goto A
}
gm= *_i32(a,uint32(bl))
if gm!=1{goto A
}
if bk==bl{goto A
}
Fn14607(m,l0,c,b,601,0)
a=m.M
gn=m.ExcPending
if gn!=0{goto a
}
gp= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(gp)+12)=1
cT:if l2!=2{goto f
}
goto d
b4:f3= *_i32(a,uint32(a4))
if f3==1{goto n
}
goto b5
b7:c7=c6-1
if 0<c7{a7=a7-16
c6=c7
goto b6
}
a8=a5
goto ab
b9:da=c9-1
if 0<da{bb=bb-16
c9=da
goto b8
}
bc=a9
goto ac
c:dj=0
goto ch
cb:dc=db-1
if 0<dc{db=dc
bf=bf-16
goto ca
}
goto c
cd:de=dd-1
if 0<de{dd=de
bg=bg-16
goto cc
}
goto c
ad:di=bj-1
if 0<=di{aa=bj
bi=di
goto ce
}
goto c
cg:dh=dg-1
if 0<dh{p=p-16
dg=dh
goto cf
}
goto c
cj:dq=dp-1
if 2<=dq{dp=dq
ab=ab-16
goto ci
}
goto t
cR:gl= *_i32(a,uint32(bk))
if gl==1{goto g
}
goto cS
A:Fn14607(m,l0,c,b,616,0)
a=m.M
gq=m.ExcPending
if gq!=0{goto a
}
Fn14716(m,l0,b)
a=m.M
gr=m.ExcPending
if gr!=0{goto a
}
goto cT
cP:ds= *_i32(a,uint32(b)+28)
if ds==0{goto h
}
gu= *_i32(a,uint32(ds))
if gu!=107{goto h
}
goto cQ
T:q= *_i32(a,uint32(b)+28)
if q!=0{goto cU
}
dH= *_i32(a,uint32(c)+28)
hg= *_i32(a,uint32(dH)+16)
P=dH
Q=hg
B:hh= *_i32(a,uint32(b)+44)
if hh!=6{goto am
}
dI=c
cV:bE= *_i32(a,uint32(dI))
if bE==0{goto am
}
hi= *_i32(a,uint32(bE)+28)
if q!=hi{dI=bE
goto cV
}
if Q&32768!=0{goto an
}
hj= *_i32(a,uint32(c)+60)
if hj!=0{goto an
}
Fn14607(m,l0,c,b,601,0)
a=m.M
hk=m.ExcPending
if hk!=0{goto a
}
an:dJ= *_i32(a,uint32(l0)+68)
if c!=0{goto cW
}
cX:dL= *_i32(a,uint32(dJ)+112)
if dL==0{goto ao
}
hm= *_i32(a,uint32(dJ)+104)
hn= *_i32(a,uint32(hm+dL<<4-12))
ho= *_i32(a,uint32(b)+28)
if hn!=ho{goto ao
}
dM=1
cY:if dM!=0{goto cZ
}
c0:hq= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(hq)+12)=1
if l2!=2{goto f
}
goto d
bi:Fn14607(m,l0,c,b,616,0)
a=m.M
gA=m.ExcPending
if gA!=0{goto a
}
Fn14716(m,l0,b)
a=m.M
gB=m.ExcPending
if gB!=0{goto a
}
goto bj
cU:dv= *_i32(a,uint32(q))
if dv!=1{goto C
}
gE= *_i32(a,uint32(b)+60)
if gE!=0{goto C
}
if c==0{goto ap
}
dw= *_i32(a,uint32(c)+28)
if dw==0{goto ap
}
gF= *_i32(a,uint32(dw))
if gF==1{goto aq
}
ap:dx= *_i32(a,uint32(c))
if dx==0{goto C
}
bs=dx
c1:dy= *_i32(a,uint32(bs)+28)
if dy!=0{goto c2
}
c3:dz= *_i32(a,uint32(bs))
if dz!=0{bs=dz
goto c1
}
C:O= *_i32(a,uint32(c)+28)
ac= *_i32(a,uint32(O)+16)
if ac&16384==0{goto c4
}
switch dv-20{case 0,10:goto c5
default:P=O
Q=ac
goto B
case 27:goto c6
}
c4:g5= *_i32(a,uint32(O))
if g5!=32{P=O
Q=ac
goto B
}
g6= *_i32(a,uint32(q))
if g6!=47{P=O
Q=ac
goto B
}
if b==0{goto c7
}
dF= *_i32(a,uint32(b)+44)
if dF==5{goto c8
}
bz=base.B2i32(dF==7)
ar:if bz==0{goto g
}
Fn14607(m,l0,c,b,638,0)
a=m.M
g7=m.ExcPending
if g7!=0{goto a
}
d=Fn14731(m,l0,26)
a=m.M
g8=m.ExcPending
if g8!=0{goto a
}
z= *_i32(a,uint32(c))
*_i32(a,uint32(d))=z
g9= *_i32(a,uint32(c)+12)
if g9==0{goto c9
}
if z==0{goto as
}
hc= *_i32(a,uint32(z)+16)
if hc!=c{goto as
}
*_i32(a,uint32(z)+16)=d
at: *_i32(a,uint32(d)+4)=c
*_i32(a,uint32(c)+8)=d
*_i32(a,uint32(b))=d
bC= *_i32(a,uint32(d)+16)
*_i32(a,uint32(b)+4)=bC
if bC!=0{goto da
}
*_i32(a,uint32(d)+12)=b
db: *_i32(a,uint32(d)+16)=b
if as==0{goto dc
}
dd:s=Fn14719(m,l0,c)
a=m.M
he=m.ExcPending
if he!=0{goto a
}
ag= *_i32(a,uint32(d))
*_i32(a,uint32(s))=ag
if ag==0{goto au
}
hf= *_i32(a,uint32(ag)+16)
if hf!=d{goto au
}
*_i32(a,uint32(ag)+16)=s
av: *_i32(a,uint32(s)+4)=d
*_i32(a,uint32(d)+8)=s
e=s
goto b
c6:if b==0{goto de
}
dD= *_i32(a,uint32(b)+44)
if dD==5{goto df
}
bw=base.B2i32(dD==7)
aw:if bw==0{goto g
}
Fn14607(m,l0,c,b,638,0)
a=m.M
gX=m.ExcPending
if gX!=0{goto a
}
y= *_i32(a,uint32(c))
*_i32(a,uint32(b))=y
gY= *_i32(a,uint32(c)+12)
if gY==0{goto dg
}
if y==0{goto ax
}
g1= *_i32(a,uint32(y)+16)
if g1!=c{goto ax
}
*_i32(a,uint32(y)+16)=b
ay: *_i32(a,uint32(b)+4)=c
*_i32(a,uint32(c)+8)=b
if as==0{goto dh
}
di:r=Fn14719(m,l0,c)
a=m.M
g3=m.ExcPending
if g3!=0{goto a
}
af= *_i32(a,uint32(b))
*_i32(a,uint32(r))=af
if af==0{goto az
}
g4= *_i32(a,uint32(af)+16)
if g4!=b{goto az
}
*_i32(a,uint32(af)+16)=r
aA: *_i32(a,uint32(r)+4)=b
*_i32(a,uint32(b)+8)=r
e=r
goto b
c5:if b==0{goto dj
}
dA= *_i32(a,uint32(b)+44)
if dA==5{goto dk
}
bt=base.B2i32(dA==7)
aB:if bt==0{goto g
}
Fn14607(m,l0,c,b,638,0)
a=m.M
gN=m.ExcPending
if gN!=0{goto a
}
gO= *_i32(a,uint32(c)+12)
if gO==0{goto dl
}
ae= *_i32(a,uint32(c))
*_i32(a,uint32(b))=ae
if ae==0{goto aC
}
gU= *_i32(a,uint32(ae)+16)
if gU!=c{goto aC
}
*_i32(a,uint32(ae)+16)=b
aD: *_i32(a,uint32(b)+4)=c
*_i32(a,uint32(c)+8)=b
if as==0{goto dm
}
dn:l=Fn14719(m,l0,c)
a=m.M
gW=m.ExcPending
if gW!=0{goto a
}
*_i32(a,uint32(l))=b
bv= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l)+4)=bv
if bv!=0{goto do
}
*_i32(a,uint32(b)+12)=l
*_i32(a,uint32(b)+16)=l
e=l
goto b
aq:gH= *_i32(a,uint32(b)+44)
if gH==6{goto D
}
gI= *_i32(a,uint32(b)+20)
if gI!=0{goto D
}
gJ= *_i32(a,uint32(l0)+108)
if gJ==0{goto D
}
*_i32(a,uint32(b)+44)=6
Fn14607(m,l0,c,b,562,0)
a=m.M
gK=m.ExcPending
if gK!=0{goto a
}
goto V
c2:gG= *_i32(a,uint32(dy))
if gG==1{goto aq
}
goto c3
D:gL= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(gL)+12)=1
Fn14607(m,l0,c,b,601,0)
a=m.M
gM=m.ExcPending
if gM!=0{goto a
}
if l2!=2{goto f
}
goto d
dj:bt=0
goto aB
dk:bt=1
goto aB
dl:gP= *_i32(a,uint32(c))
*_i32(a,uint32(b))=gP
*_i32(a,uint32(c))=b
*_i32(a,uint32(b)+12)=c
*_i32(a,uint32(b)+16)=c
ad= *_i32(a,uint32(b))
gQ= *_i32(a,uint32(ad)+12)
if c==gQ{goto dp
}
dq:gR= *_i32(a,uint32(ad)+16)
if c==gR{goto dr
}
ds:gS= *_i32(a,uint32(c)+4)
*_i32(a,uint32(b)+4)=gS
*_i32(a,uint32(c)+4)=0
dB= *_i32(a,uint32(b)+4)
if dB!=0{goto dt
}
du:gT= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+8)=gT
*_i32(a,uint32(c)+8)=0
dC= *_i32(a,uint32(b)+8)
if dC!=0{goto dv
}
dw:e=c
goto b
dp: *_i32(a,uint32(ad)+12)=b
goto dq
dr: *_i32(a,uint32(ad)+16)=b
goto ds
dt: *_i32(a,uint32(dB)+8)=b
goto du
dv: *_i32(a,uint32(dC)+4)=b
goto dw
aC:bu= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+8)=bu
if bu==0{goto aD
}
*_i32(a,uint32(bu)+4)=b
goto aD
dm:Fn14541(m,l0,c)
a=m.M
gV=m.ExcPending
if gV!=0{goto a
}
goto dn
do: *_i32(a,uint32(bv)+8)=l
*_i32(a,uint32(b)+16)=l
e=l
goto b
de:bw=0
goto aw
df:bw=1
goto aw
dg:gZ= *_i32(a,uint32(c)+4)
*_i32(a,uint32(b)+4)=gZ
*_i32(a,uint32(c)+4)=b
*_i32(a,uint32(b)+8)=c
dE= *_i32(a,uint32(b)+4)
if dE!=0{goto dx
}
dy:g0= *_i32(a,uint32(y)+12)
if g0!=c{e=c
goto b
}
*_i32(a,uint32(y)+12)=b
e=c
goto b
dx: *_i32(a,uint32(dE)+8)=b
goto dy
ax:bx= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+8)=bx
if bx==0{goto ay
}
*_i32(a,uint32(bx)+4)=b
goto ay
dh:Fn14541(m,l0,c)
a=m.M
g2=m.ExcPending
if g2!=0{goto a
}
goto di
az:by= *_i32(a,uint32(b)+8)
*_i32(a,uint32(r)+8)=by
if by==0{goto aA
}
*_i32(a,uint32(by)+4)=r
goto aA
c7:bz=0
goto ar
c8:bz=1
goto ar
c9:ha= *_i32(a,uint32(c)+4)
*_i32(a,uint32(d)+4)=ha
*_i32(a,uint32(c)+4)=d
*_i32(a,uint32(d)+8)=c
dG= *_i32(a,uint32(d)+4)
if dG!=0{goto dz
}
dA:hb= *_i32(a,uint32(z)+12)
if c==hb{goto dB
}
dC: *_i32(a,uint32(b))=d
bA= *_i32(a,uint32(d)+16)
*_i32(a,uint32(b)+4)=bA
if bA!=0{goto dD
}
*_i32(a,uint32(d)+12)=b
*_i32(a,uint32(d)+16)=b
e=c
goto b
dz: *_i32(a,uint32(dG)+8)=d
goto dA
dB: *_i32(a,uint32(z)+12)=d
goto dC
dD: *_i32(a,uint32(bA)+8)=b
*_i32(a,uint32(d)+16)=b
e=c
goto b
as:bB= *_i32(a,uint32(c)+8)
*_i32(a,uint32(d)+8)=bB
if bB==0{goto at
}
*_i32(a,uint32(bB)+4)=d
goto at
da: *_i32(a,uint32(bC)+8)=b
goto db
dc:Fn14541(m,l0,c)
a=m.M
hd=m.ExcPending
if hd!=0{goto a
}
goto dd
au:bD= *_i32(a,uint32(d)+8)
*_i32(a,uint32(s)+8)=bD
if bD==0{goto av
}
*_i32(a,uint32(bD)+4)=s
goto av
am:hr= *_i32(a,uint32(q)+16)
if hr&16|Q&131072!=0{goto aE
}
if P==0{goto E
}
if q==0{goto E
}
hs= *_i32(a,uint32(P))
if hs!=100{goto E
}
ht= *_i32(a,uint32(q))
if ht==68{goto aE
}
E:if b==0{goto dE
}
dN= *_i32(a,uint32(b)+44)
if dN==5{goto dF
}
bG=base.B2i32(dN==7)
aF:if bG==0{goto g
}
bH= *_i32(a,uint32(c)+28)
if bH==0{goto aG
}
hu= *_i32(a,uint32(bH))
if hu!=130{goto aG
}
dO= *_i32(a,uint32(l0)+68)
hv= *_i32(a,uint32(dO)+32)
*_i32(a,uint32(dO)+32)=hv& -393217
aH:hy= *_i32(a,uint32(b)+28)
dP= *_i32(a,uint32(hy)+16)
if dP&12==4{goto dG
}
dQ= *_i32(a,uint32(c)+28)
if dQ==0{goto u
}
hA= *_i32(a,uint32(dQ))
if hA!=1{goto u
}
if dP&16384==0{goto dH
}
hC= *_i32(a,uint32(c)+12)
if hC!=0{goto u
}
hD=Fn14530(m,l0,c)
a=m.M
hE=m.ExcPending
if hE!=0{goto a
}
hF= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(hF)+12)=1
goto J
o:dM=0
goto cY
cW:bF= *_i32(a,uint32(c)+28)
if bF==0{goto o
}
hl= *_i32(a,uint32(bF)+16)
if hl&2064!=16{goto o
}
dK= *_i32(a,uint32(bF))
if dK==27{goto o
}
if dK==54{goto o
}
goto cX
ao:goto o
cZ:Fn14476(m,l0,c)
a=m.M
hp=m.ExcPending
if hp!=0{goto a
}
goto c0
u:hN= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(hN)+12)=1
if l2!=2{goto f
}
goto d
aE:if b==0{goto dI
}
dR= *_i32(a,uint32(b)+44)
if dR==5{goto dJ
}
bI=base.B2i32(dR==7)
aI:if bI==0{goto g
}
hG= *_i32(a,uint32(b)+60)
if hG!=0{goto dK
}
dL:dS= *_i32(a,uint32(b)+28)
if dS==0{goto aJ
}
hI= *_i32(a,uint32(dS))
if hI!=17{goto aJ
}
Fn14541(m,l0,c)
a=m.M
hJ=m.ExcPending
if hJ!=0{goto a
}
aJ: *_i32(a,uint32(b))=c
bJ= *_i32(a,uint32(c)+16)
*_i32(a,uint32(b)+4)=bJ
if bJ!=0{goto dM
}
*_i32(a,uint32(c)+12)=b
dN: *_i32(a,uint32(c)+16)=b
ah= *_i32(a,uint32(b)+28)
if ah==0{e=c
goto b
}
bK= *_i32(a,uint32(l0)+68)
dT= *_i32(a,uint32(ah)+16)
if dT&1!=0{goto dO
}
if dT&16!=0{goto F
}
*_i32(a,uint32(bK)+16)=0
F:dV= *_i32(a,uint32(ah)+20)
if dV==0{e=c
goto b
}
hL= *_i32(a,uint32(b)+44)
if hL==7{e=c
goto b
}
*_i32(a,uint32(bK)+72)=b
m.T0[dV].(func(*base.Module,int32,int32,int32))(m,l0,b,E)
a=m.M
hM=m.ExcPending
if hM!=0{goto a
}
e=c
goto b
dE:bG=0
goto aF
dF:bG=1
goto aF
aG:hw=int32(*_u8(a,uint32(bH)+17))
if hw&128!=0{goto aH
}
Fn14607(m,l0,c,b,601,0)
a=m.M
hx=m.ExcPending
if hx!=0{goto a
}
goto aH
dG:Fn14538(m,l0,c,b)
a=m.M
hz=m.ExcPending
if hz!=0{goto a
}
e=c
goto b
dH:Fn14476(m,l0,c)
a=m.M
hB=m.ExcPending
if hB!=0{goto a
}
goto u
dI:bI=0
goto aI
dJ:bI=1
goto aI
dK:Fn14607(m,l0,c,b,583,0)
a=m.M
hH=m.ExcPending
if hH!=0{goto a
}
goto dL
dM: *_i32(a,uint32(bJ)+8)=b
goto dN
dO:dU=0
*_i32(a,uint32(bK)+8)=dU
hK= *_i32(a,uint32(ah)+20)
if hK==dU{e=c
goto b
}
goto F
goto F
}
func Fn15694(m*base.Module,l0 int32)int32{a:=m.M
var Z,ez,eA,eB,ay,b8,eC,F,b9,ba,bb,ca,bc,eD,bd,az int32
var eE,eF,N,O,eG,cb,eH,eI,eJ,aa,eK,eL,eM,cc,eN,cd int32
var ce,cf,eO,cg,ch,eP,eQ,ci,eR,cj,ck,cl,cm,cn,co,b int32
var aA,be,h,i,C,w,eS,bf,eT,eU,eV,eW,eX,eY,eZ,bg int32
var e0,cp,bh,cq,bi,bj,cr,e1,cs,aB,e2,e3,bk,ct,bl,bm int32
var cu,e4,cv,aC,e5,e6,cw,e7,S,e8,cx,cy,ab,e9,fa,cz int32
var fb,fc,bn,cA,fd,bo,fe,ff,bp,aD,aE,fg,fh,bq,fi,fj int32
var cB,T,cC,fk,ac,br,bs,fl,fm,x,fn,cD,fo,cE,q,cF int32
var cG,aF,fp,aG,bt,fq,fr,bu,fs,ft,fu,fv,fw,cH,cI,cJ int32
var cK,cL,cM,bv,cN,fx,fy,fz,cO,fA,fB,fC,fD,fE,fF,v int32
var bw,fG,fH,cP,cQ,cR,fI,fJ,U,fK,fL,fM,fN,cS,fO,fP int32
var fQ,fR,fS,fT,fU,ad,bx,fV,cT,by,aH,fW,fX,fY,fZ,f0 int32
var cU,f1,f2,f3,f4,f5,f6,f7,f8,f9,aI,ga,gb,gc,gd,y int32
var z,A,cV,cW,ge,bz,gf,gg,gh,gi,cX,gj,cY,gk,gl,V int32
var B,gm,bA,gn,gp,gq,gr,gs,gt,aJ,cZ,c0,c1,c2,c3,bB int32
var gu,gv,gw,c4,gx,gy,c5,c6,gz,gA,gB,gC,c7,gD,gE,gF int32
var bC,c8,G,c9,gG,aK,gH,gI,gJ,gK,gL,gM,da,db,gN,aL int32
var dc,dd,de,gO,df,dg,gP,P,gQ,gR,W,aM,gS,bD,d,D int32
var H,I,J,K,gT,dh,gU,di,aN,dj,dk,dl,gV,dm,dn,gW int32
var bE,gX,aO,ae,gY,do,gZ,g0,g1,aP,dp,dq,dr,ds,dt,bF int32
var g2,g3,g4,du,g5,g6,dv,dw,g7,g8,g9,ha,s,X,bG,hb int32
var hc,dx,bH,dy,dz,dA,hd,dB,dC,Y,he,aQ,e,c,f,k int32
var g,dD,u,hf,hg,dE,hh,hi,af,hj,aR,hk,bI,bJ,dF,hl int32
var dG,ag,dH,hm,aS,aT,bK,bL,dI,hn,dJ,ah,dK,ho,dL,aU int32
var hp,aV,hq,aW,hr,bM,bN,dM,hs,dN,ai,dO,ht,aj,hu,aX int32
var hv,bO,bP,dP,hw,dQ,ak,al,dR,bQ,bR,bS,dS,hx,dT,am int32
var dU,dV,Q,an,hy,aY,hz,bT,bU,dW,hA,dX,ao,dY,hB,aZ int32
var a0,bV,bW,dZ,hC,d0,ap,hD,d1,d2,bX,hE,hF,aq,E,d3 int32
var d4,L,t,hG,a1,hH,a2,hI,bY,bZ,d5,hJ,d6,ar,d7,hK int32
var a3,a4,b0,b1,d8,hL,d9,as,hM,ea,b2,hN,eb,hO,ec,ed int32
var b3,hP,ee,hQ,at,a5,a6,ef,hR,eg,hS,a7,a8,b4,b5,eh int32
var hT,ei,au,hU,l,n,j,o,p,ej,hV,a9,ek,el,hW,em int32
var hX,en,hY,hZ,h0,h1,eo,av,b6,ep,h2,aw,h3,h4,h5,h6 int32
var eq,ax,h7,h8,h9,er,ia,ib,b7,ic,es,et,eu,ev,ew,ex int32
var ey,R,r,id int32
Z=0
ez=m.G0
eA=m.G4
if ez-eA<65536{goto aq
}
eB=m.G0
m.G0=eB-32
if l0==0{goto ar
}
ay= *_i32(a,uint32(l0)+16)
if ay==6{goto as
}
*_i32(a,uint32(l0)+68)=0
b8= *_i32(a,uint32(l0)+4)
if b8!=0{goto at
}
cb= *_i32(a,uint32(l0)+20)
if cb==0{goto au
}
eH= *_i32(a,uint32(l0))
if eH==0{goto av
}
eR= *_i32(a,uint32(cb)+56)
cj= *_i32(a,uint32(l0)+64)
ck=cj
cl=cj
cm=ay
cn=eR
co=0
aw:b=l0
aA=ck
be=co
h=cl
i=cm
C=cn
w=Z
V:if be==0{goto ax
}
bf= *_i32(a,uint32(b)+64)
if bf==0{goto t
}
eT= *_i32(a,uint32(bf)+24)
if eT!=0{goto t
}
eU= *_i32(a,uint32(bf)+4)
if 1<uint32(eU-3){goto t
}
eV=Fn15696(m,b)
a=m.M
eW=m.ExcPending
if eW!=0{goto b
}
if eV!=0{goto t
}
r= -1
d:id=m.G0
m.G0=id+32
return r
aq:base.Wasm_trap_unreachable()
for{}
ar:r= -1
goto d
as:r= -1
goto d
i:r=R
goto d
at:if ay==2{R=Z
goto i
}
eC= *_i32(a,uint32(l0)+64)
F=eC
b9=ay
ay:if F==0{goto az
}
if b9==4{goto L
}
bb= *_i32(a,uint32(F)+4)
if int32(1)<<(uint(bb)%32)&540704!=0{goto aA
}
ca=0
aB:if ca!=0{goto L
}
bc= *_i32(a,uint32(F)+12)
if bc!=0{goto aC
}
if bb!=2{goto L
}
N=F
O=4
o: *_i32(a,uint32(l0)+16)=O
eG= *_i32(a,uint32(N)+4)
if uint32(eG-19)<2{F=N
b9=O
goto ay
}
r=1
goto d
W: *_i32(a,uint32(l0)+16)=2
r=0
goto d
az:ba= *_i32(a,uint32(b8)+12)
if ba==0{goto W
}
*_i32(a,uint32(l0)+64)=ba
N=ba
O=0
goto o
L:bd= *_i32(a,uint32(F)+24)
if bd!=0{goto aD
}
az= *_i32(a,uint32(F)+20)
if az==0{N=F
O=2
goto o
}
eE= *_i32(a,uint32(az)+4)
switch eE-9{case 0,4:goto W
default:}
*_i32(a,uint32(l0)+64)=az
eF= *_i32(a,uint32(l0)+72)
*_i32(a,uint32(l0)+72)=eF-1
N=az
O=4
goto o
aA:ca=base.B2i32(uint32(bb)<=19)
goto aB
aC: *_i32(a,uint32(l0)+64)=bc
eD= *_i32(a,uint32(l0)+72)
*_i32(a,uint32(l0)+72)=eD+1
N=bc
O=0
goto o
aD: *_i32(a,uint32(l0)+64)=bd
N=bd
O=0
goto o
au:r= -1
goto d
aE:ck=Z
cl=Z
cm=ci
cn=Z
co=1
goto aw
av: *_i32(a,uint32(l0))=1
aF:eI=Fn15695(m,l0)
a=m.M
eJ=m.ExcPending
if eJ!=0{goto b
}
if eI<0{goto aG
}
aa= *_i32(a,uint32(l0)+20)
eK= *_i32(a,uint32(aa)+52)
if eK!=0{goto aH
}
eL= *_i32(a,uint32(l0))
if eL!=3{goto aI
}
aJ:cc= *_i32(a,uint32(aa)+8)
if cc==0{goto aK
}
cd= *_i32(a,uint32(cc)+12)
*_i32(a,uint32(l0)+64)=cd
ce=cd
aL:if ce==0{*_i32(a,uint32(l0)+16)=6
*_i32(a,uint32(l0))=2
r= -1
goto d
}
X:ci=0
*_i32(a,uint32(l0)+72)=ci
*_i32(a,uint32(l0)+16)=1
*_i32(a,uint32(aa)+436)=5
goto aE
aH:cf= *_i32(a,uint32(aa)+8)
if cf==0{goto aM
}
cg= *_i32(a,uint32(cf)+12)
*_i32(a,uint32(l0)+64)=cg
ch=cg
aN:if ch!=0{goto X
}
eP= *_i32(a,uint32(aa)+64)
eQ= *_i32(a,uint32(eP))
*_i32(a,uint32(l0)+64)=eQ
goto X
b:return 0
aG: *_i32(a,uint32(l0)+16)=6
*_i32(a,uint32(l0))=2
r= -1
goto d
aI:eM= *_i32(a,uint32(l0)+16)
if eM!=5{goto aF
}
goto aJ
aK:eN= *_i32(a,uint32(l0)+64)
ce=eN
goto aL
aM:eO= *_i32(a,uint32(l0)+64)
ch=eO
goto aN
Y:b=et
aA=eu
be=0
h=ev
i=ew
C=ex
w=ey
goto V
l:bG=1
hb= *_i32(a,uint32(s)+168)
if hb<=0{goto m
}
hc= *_i32(a,uint32(s)+16)
switch hc-2{case 0,2:goto m
default:}
dx=0
bH=dx
dy=dx
aO:dz= *_i32(a,uint32(s)+64)
dA= -1
hd= *_i32(a,uint32(s)+176)
dB= *_i32(a,uint32(hd+bH))
if dB==0{av=dA
goto p
}
if dz==0{av=dA
goto p
}
dC=1
Y=dB
aP:he= *_i32(a,uint32(Y)+20)
if he<=0{av=dC
goto p
}
aQ=0
e=dz
c=aQ
f=aQ
k=aQ
g=aQ
Z:dD= *_i32(a,uint32(Y)+28)
u=dD+k*12
hf= *_i32(a,uint32(u))
switch hf{case 0:a9=f
goto aa
case 1:goto aQ
case 2:goto aR
case 3:goto aS
case 4:goto aT
case 5:goto aU
case 6:goto aV
case 7:goto aW
case 8:goto aX
default:l=e
n=c
j=f
o=k
p=g
}
c:ej=o+1
hV= *_i32(a,uint32(Y)+20)
if ej<hV{e=l
c=n
f=j
k=ej
g=p
goto Z
}
a9=j
aa:if a9==0{av=dC
goto p
}
en=a9
aY:hY= *(*int32)(unsafe.Add(a,_consts[80]))
m.T0[hY].(func(*base.Module,int32))(m,en)
a=m.M
hZ=m.ExcPending
if hZ!=0{goto b
}
b6=1
ab:if b6!=1{goto aZ
}
if s==0{goto m
}
aw= *_i32(a,uint32(s)+64)
if aw==0{goto m
}
h3= *_i32(a,uint32(aw)+4)
switch h3-9{case 0,5:goto a0
default:}
h4=int32(*_u16(a,uint32(aw)+58))
h5=h4|6
*_u16(a,uint32(aw)+58)=uint16(h5)
a0:h6= *_i32(a,uint32(s)+180)
*_i32(a,uint32(s)+180)=h6+1
eq= *_i32(a,uint32(aw)+20)
if eq!=0{goto a1
}
m:ia= *_i32(a,uint32(X))
if ia!=4{R=bG
goto i
}
ib= *_i32(a,uint32(s)+148)
if ib!=0{R=bG
goto i
}
b7= *_i32(a,uint32(s)+140)
if b7==0{R=bG
goto i
}
if b7!=0{goto a2
}
es= -1
a3: *_i32(a,uint32(s)+148)=base.B2i32(es==0)
r=1
goto d
M:ae=d+8
gY= *_i32(a,uint32(d)+8)
if gY==0{s=d
X=ae
goto l
}
do= *_i32(a,uint32(D)+4)
if do==1{goto a4
}
if 1<uint32(do-3){s=d
X=ae
goto l
}
aP= *_i32(a,uint32(D)+40)
if aP==0{goto a5
}
dp=Fn37997(m,aP)
a=m.M
dq=0
if dq<dp{goto a6
}
dr=dq
a7:ds=dr
a8:dt= *_i32(a,uint32(d)+8)
if dt==1{goto a9
}
dv=dt
ba:if dv!=2{goto n
}
dw= *_i32(a,uint32(d)+120)
if dw==0{goto n
}
g7= *_i32(a,uint32(d)+132)
if g7!=0{goto n
}
g8=Fn15840(m,dw,aP)
a=m.M
g9=m.ExcPending
if g9!=0{goto b
}
if g8==1{goto n
}
ha= *_i32(a,uint32(d)+128)
*_i32(a,uint32(d)+128)=ha+1
n:s=d
X=ae
goto l
N:s=aO
X=aO+8
goto l
f:gT= *_i32(a,uint32(D)+4)
if gT!=17{goto M
}
dh= *_i32(a,uint32(d)+92)
if dh==0{goto M
}
gU= *_i32(a,uint32(dh)+12)
if gU!=D{goto M
}
di=0
aN= *_i32(a,uint32(d)+96)
if di<aN{goto bb
}
bE=di
bc: *_i32(a,uint32(d)+64)=bE
gX= *_i32(a,uint32(d)+72)
*_i32(a,uint32(d)+72)=gX+1
et=d
eu=bE
ev=H
ew=I
ex=J
ey=K
goto Y
bd:cW= *_i32(a,uint32(b)+20)
if cW==0{d=b
D=x
H=h
I=i
J=C
K=w
goto f
}
ge= *_i32(a,uint32(cW)+16)
if ge==1{goto be
}
gk= *_i32(a,uint32(b)+20)
if gk==0{d=b
D=x
H=h
I=i
J=C
K=w
goto f
}
gl= *_i32(a,uint32(b)+8)
if gl==0{d=b
D=x
H=h
I=i
J=C
K=w
goto f
}
V= *_i32(a,uint32(b)+64)
B=V
bf:gm= *_i32(a,uint32(B)+4)
switch gm-1{case 0:goto bg
default:case 2,3:goto bh
case 4:goto bi
}
g:c7= *_i32(a,uint32(B)+12)
if c7!=0{W=c7
goto u
}
gD= *_i32(a,uint32(B)+4)
if gD!=1{goto v
}
gE=Fn15699(m,b)
a=m.M
gF=m.ExcPending
if gF!=0{goto b
}
if 0<=gE{goto v
}
aM= -1
O:if aM<0{goto bj
}
gS= *_i32(a,uint32(b)+64)
bD=gS
bk:if bD==0{aO=b
goto N
}
d=b
D=bD
H=h
I=i
J=C
K=w
goto f
ac:q=cE
bl:cF= *_i32(a,uint32(q)+24)
cG=base.B2i32(cF==0)
if cF==0{goto bm
}
if i==4{goto q
}
bn:cH=0
cI= *_i32(a,uint32(q)+12)
if cI==cH{bv=cH
cN=cG
goto bo
}
cJ=cI
cK=cG
bp:cL= *_i32(a,uint32(q)+4)
if 19<uint32(cL){goto ad
}
cM=1
if cM<<(uint(cL)%32)&540704==0{goto ad
}
bv=cM
cN=cK
bo:if cN!=0{goto bq
}
if i!=1{goto q
}
fx= *_i32(a,uint32(q)+4)
if base.B2i32(fx!=1)|bv!=0{goto q
}
fy=int32(*_u8(a,uint32(q)+58))
if fy&1!=0{goto q
}
fz= *_i32(a,uint32(b)+164)
if 0<fz{goto q
}
*_i32(a,uint32(b)+16)=2
y=q
z=h
A=1
e:aA=y
be=1
h=z
i=A
goto V
ax:if aA!=0{cE=aA
goto ac
}
eS= *_i32(a,uint32(b))
if eS==3{R=w
goto i
}
*_i32(a,uint32(b)+16)=6
*_i32(a,uint32(b))=2
r= -1
goto d
t:eX= *_i32(a,uint32(b)+156)
if eX==0{goto j
}
eY= *_i32(a,uint32(b)+164)
if eY!=0{goto j
}
eZ= *_i32(a,uint32(b)+16)
if eZ==4{goto j
}
bg= *_i32(a,uint32(b)+64)
if bg==0{aO=b
goto N
}
e0= *_i32(a,uint32(bg)+4)
if e0!=1{goto j
}
cp= *_i32(a,uint32(bg)+36)
if cp==0{goto j
}
bh= *_i32(a,uint32(cp)+8)
cq=8968125
if bh==cq{goto br
}
if bh==0{goto bs
}
bi=bh
bj=cq
bt:cr=int32(*_u8(a,uint32(bi)))
e1=int32(*_u8(a,uint32(bj)))
if cr!=e1{goto bu
}
cs=1
if cr!=0{bi=bi+cs
bj=bj+cs
goto bt
}
aB=1
P:if aB==0{goto bv
}
bw:e5= *_i32(a,uint32(b)+160)
if e5!=0{goto Q
}
e6= *_i32(a,uint32(b)+20)
cw= *_i32(a,uint32(e6)+8)
if cw!=0{goto bx
}
ab=0
by: *_i32(a,uint32(b)+160)=ab
if ab==0{goto bz
}
fa= *_i32(a,uint32(b)+184)
if ab!=0{goto bA
}
bB:cz= *_i32(a,uint32(b)+160)
if cz!=0{goto bC
}
bD:fb= *_i32(a,uint32(b)+108)
if fb==0{goto bE
}
bF:bn= *_i32(a,uint32(b)+160)
if bn!=0{goto bG
}
ae:cA= *_i32(a,uint32(b)+192)
if cA==0{goto Q
}
fd= *_i32(a,uint32(b)+196)
bo= *_i32(a,uint32(b)+160)
if bo!=0{goto bH
}
Q:fe=Fn15696(m,b)
a=m.M
ff=m.ExcPending
if ff!=0{goto b
}
if fe==0{goto bI
}
bp= *_i32(a,uint32(b)+160)
aD= -1
aE= *_i32(a,uint32(b)+64)
if aE==0{T=aD
goto r
}
fg= *_i32(a,uint32(aE)+4)
if fg==18{T=aD
goto r
}
if bp==0{T=aD
goto r
}
fh= *_i32(a,uint32(aE)+32)
if fh==0{T=aD
goto r
}
bq=Fn16112(m,bp,aE)
a=m.M
fi=m.ExcPending
if fi!=0{goto b
}
if bq<0{T=bq
goto r
}
fj= *_i32(a,uint32(bp)+40)
if 0<fj{goto bJ
}
cB=bq
bK:T=cB
r:if 0<=T{goto j
}
cC= *_i32(a,uint32(b)+160)
if cC!=0{goto bL
}
ac=115
bM:br=1
if uint32(ac-br)<2{bs=br
goto af
}
if uint32(ac-115)<2{bs=br
goto af
}
bs=base.B2i32(uint32(ac-1500)<100)
af:if bs==0{goto bN
}
fl= *_i32(a,uint32(b)+20)
Fn15278(m,fl,ac,0)
a=m.M
fm=m.ExcPending
if fm!=0{goto b
}
*_i32(a,uint32(b)+16)=6
*_i32(a,uint32(b))=2
r= -1
goto d
j:x= *_i32(a,uint32(b)+64)
if x==0{aO=b
goto N
}
fn= *_i32(a,uint32(x)+4)
switch fn-5{case 0:goto bd
default:d=b
D=x
H=h
I=i
J=C
K=w
goto f
case 14:cD=1
goto ag
case 15:goto bO
}
br:aB=1
goto P
bs:aB=0
goto P
bu:aB=0
goto P
bv:e2= *_i32(a,uint32(b)+64)
e3= *_i32(a,uint32(e2)+36)
bk= *_i32(a,uint32(e3)+8)
ct=8968157
if bk==ct{goto bP
}
if bk==0{goto bQ
}
bl=bk
bm=ct
bR:cu=int32(*_u8(a,uint32(bl)))
e4=int32(*_u8(a,uint32(bm)))
if cu!=e4{goto bS
}
cv=1
if cu!=0{bl=bl+cv
bm=bm+cv
goto bR
}
aC=1
R:if aC==0{goto j
}
goto bw
bP:aC=1
goto R
bQ:aC=0
goto R
bS:aC=0
goto R
bx:e7= *(*int32)(unsafe.Add(a,_consts[81]))
S=m.T0[e7].(func(*base.Module,int32)int32)(m,92)
a=m.M
e8=m.ExcPending
if e8!=0{goto b
}
if S!=0{goto bT
}
cy=0
bU:ab=cy
goto by
bT:cx=0
base.MemoryFill(m,S+16,cx,int32(76))
*_i32(a,uint32(S)+12)=cx
*_i64(a,uint32(S)+4)=0
*_i32(a,uint32(S))=cw
cy=S
goto bU
bz:Fn15697(m,b)
a=m.M
e9=m.ExcPending
if e9!=0{goto b
}
r= -1
goto d
bA: *_i32(a,uint32(ab)+56)=fa& -32769
goto bB
bC: *_i32(a,uint32(cz)+68)=1
goto bD
bE:fc= *_i32(a,uint32(b)+188)
if fc==0{goto ae
}
goto bF
bG: *_i32(a,uint32(bn)+80)=b
*_i32(a,uint32(bn)+76)=10396
goto ae
bH: *_i32(a,uint32(bo)+88)=fd
*_i32(a,uint32(bo)+84)=cA
goto Q
bI:r= -1
goto d
bJ:cB= -1
goto bK
bL:fk= *_i32(a,uint32(cC)+48)
ac=fk
goto bM
bN:r= -1
goto d
ag:fo= *_i32(a,uint32(b)+164)
*_i32(a,uint32(b)+164)=fo+cD
cE=x
goto ac
bO:cD= -1
goto ag
bV: *_i32(a,uint32(b)+16)=5
R=w
goto i
h:goto bV
bW:cV= *_i32(a,uint32(b)+64)
if cV!=0{q=cV
goto bl
}
goto h
w:fQ= *_i32(a,uint32(b)+8)
if fQ==0{ad=q
goto ah
}
fR= *_i32(a,uint32(q)+4)
if fR!=1{ad=q
goto ah
}
fS=Fn15699(m,b)
a=m.M
fT=m.ExcPending
if fT!=0{goto b
}
if fS<0{goto bX
}
fU= *_i32(a,uint32(b)+64)
ad=fU
ah:bx= *_i32(a,uint32(b)+180)
if bx<=0{goto bY
}
fV=int32(*_u8(a,uint32(ad)+58))
if fV&4==0{by=1
goto ai
}
cT=bx-1
*_i32(a,uint32(b)+180)=cT
by=cT
ai:aH= *_i32(a,uint32(ad)+20)
*_i32(a,uint32(b)+64)=aH
if aH==0{goto aj
}
fW= *_i32(a,uint32(aH)+4)
switch fW-9{case 0,4:goto aj
default:}
if by!=0{goto s
}
f8= *_i32(a,uint32(b)+164)
if f8!=0{goto s
}
f9= *_i32(a,uint32(b)+96)
if f9!=0{goto s
}
aI= *_i32(a,uint32(aH)+16)
if aI==0{goto s
}
ga=int32(*_u8(a,uint32(aI)+58))
if ga&2!=0{goto s
}
Fn15401(m,aI)
a=m.M
gb=m.ExcPending
if gb!=0{goto b
}
Fn15700(m,b,aI)
a=m.M
gc=m.ExcPending
if gc!=0{goto b
}
s: *_i32(a,uint32(b)+16)=4
gd= *_i32(a,uint32(b)+72)
*_i32(a,uint32(b)+72)=gd-1
y=ad
z=h
A=i
goto e
bq:if i!=1{goto w
}
fO= *_i32(a,uint32(q)+4)
if base.B2i32(fO!=1)|bv!=0{goto w
}
fP=int32(*_u8(a,uint32(q)+58))
if fP&1!=0{goto w
}
*_i32(a,uint32(b)+16)=2
y=q
z=h
A=1
goto e
q:fB= *_i32(a,uint32(b)+8)
if fB==0{v=q
goto ak
}
fC= *_i32(a,uint32(q)+4)
if fC!=1{v=q
goto ak
}
fD=Fn15699(m,b)
a=m.M
fE=m.ExcPending
if fE!=0{goto b
}
if fD<0{goto bZ
}
fF= *_i32(a,uint32(b)+64)
v=fF
ak:bw= *_i32(a,uint32(b)+180)
if 0<bw{goto b0
}
cQ=bw
b1: *_i32(a,uint32(b)+16)=1
cR= *_i32(a,uint32(v)+24)
*_i32(a,uint32(b)+64)=cR
if cQ!=0{y=v
z=h
A=i
goto e
}
fI= *_i32(a,uint32(b)+164)
if fI!=0{y=v
z=h
A=i
goto e
}
fJ= *_i32(a,uint32(b)+96)
if fJ!=0{y=v
z=h
A=i
goto e
}
U= *_i32(a,uint32(cR)+28)
if U==0{y=v
z=h
A=i
goto e
}
fK= *_i32(a,uint32(U)+4)
if fK==14{y=v
z=h
A=i
goto e
}
fL=int32(*_u8(a,uint32(U)+58))
if fL&2!=0{y=v
z=h
A=i
goto e
}
Fn15401(m,U)
a=m.M
fM=m.ExcPending
if fM!=0{goto b
}
Fn15700(m,b,U)
a=m.M
fN=m.ExcPending
if fN!=0{goto b
}
if U!=h{goto b2
}
cS=0
b3:y=v
z=cS
A=i
goto e
ad: *_i32(a,uint32(b)+64)=cJ
cO=1
*_i32(a,uint32(b)+16)=cO
fA= *_i32(a,uint32(b)+72)
*_i32(a,uint32(b)+72)=fA+cO
y=q
z=h
A=i
goto e
x:if i==4{goto w
}
goto bn
al:cJ=aG
cK=1
goto bp
bm:aF= *_i32(a,uint32(b)+20)
fp= *_i32(a,uint32(aF)+56)
if fp!=C{goto x
}
if i==4{goto y
}
aG= *_i32(a,uint32(q)+12)
if aG==0{goto y
}
bt= *_i32(a,uint32(q)+4)
if bt==5{goto y
}
fq= *_i32(a,uint32(aG)+4)
if fq==3{goto b4
}
b5:if 14<uint32(bt){goto al
}
if int32(1)<<(uint(bt)%32)&25088==0{goto al
}
y:bu= *_i32(a,uint32(aF)+52)
if bu==0{goto am
}
if q==bu{goto am
}
fs= *_i32(a,uint32(q)+20)
if bu!=fs{goto x
}
am:ft= *_i32(a,uint32(aF)+172)
if ft== -1{goto x
}
fu= *_i32(a,uint32(aF)+212)
if 1<fu{goto x
}
fv=Fn15695(m,b)
a=m.M
fw=m.ExcPending
if fw!=0{goto b
}
if 0<=fv{goto bW
}
*_i32(a,uint32(b)+16)=6
*_i32(a,uint32(b))=2
r= -1
goto d
b4:fr= *_i32(a,uint32(aG)+24)
if fr==0{goto y
}
goto b5
bZ:r= -1
goto d
b0:fG=int32(*_u8(a,uint32(v)+58))
if fG&4!=0{cP=bw-1
*_i32(a,uint32(b)+180)=cP
cQ=cP
goto b1
}
*_i32(a,uint32(b)+16)=1
fH= *_i32(a,uint32(v)+24)
*_i32(a,uint32(b)+64)=fH
y=v
z=h
A=i
goto e
b2:cS=h
goto b3
bX:r= -1
goto d
bY:by=bx
goto ai
aj:fX= *_i32(a,uint32(b))
if fX==3{goto b6
}
fY= *_i32(a,uint32(b)+20)
fZ=Fn15253(m,fY,9844351,0,1)
a=m.M
f0=m.ExcPending
if f0!=0{goto b
}
*_i32(a,uint32(b)+16)=5
if fZ!=0{*_i32(a,uint32(b)+16)=6
*_i32(a,uint32(b))=2
r= -1
goto d
}
b6: *_i32(a,uint32(b)+72)= -1
cU=0
*_i32(a,uint32(b)+64)=cU
if h==cU{goto h
}
f1= *_i32(a,uint32(b)+180)
if f1!=0{goto h
}
f2= *_i32(a,uint32(b)+164)
if f2!=0{goto h
}
f3= *_i32(a,uint32(b)+96)
if f3!=0{goto h
}
f4= *_i32(a,uint32(h)+4)
if f4==14{goto h
}
f5=int32(*_u8(a,uint32(h)+58))
if f5&2!=0{goto h
}
Fn15401(m,h)
a=m.M
f6=m.ExcPending
if f6!=0{goto b
}
Fn15700(m,b,h)
a=m.M
f7=m.ExcPending
if f7!=0{goto b
}
goto h
be:bz= *_i32(a,uint32(x)+12)
if bz==0{d=b
D=x
H=h
I=i
J=C
K=w
goto f
}
gf= *_i32(a,uint32(bz)+4)
if gf!=17{d=b
D=x
H=h
I=i
J=C
K=w
goto f
}
gg= *_i32(a,uint32(bz)+12)
if gg==0{d=b
D=x
H=h
I=i
J=C
K=w
goto f
}
gh=Fn15701(m,b,x)
a=m.M
gi=m.ExcPending
if gi!=0{goto b
}
cX= *_i32(a,uint32(b)+64)
if gh<0{et=b
eu=cX
ev=h
ew=i
ex=C
ey=w
goto Y
}
gj= *_i32(a,uint32(cX)+12)
cY= *_i32(a,uint32(gj)+12)
*_i32(a,uint32(b)+64)=cY
bD=cY
goto bk
b7: *_i32(a,uint32(b)+64)=V
aM=0
goto O
z:goto b7
u:if W==0{goto z
}
if W!=V{B=W
goto bf
}
goto z
b8:gQ= *_i32(a,uint32(B)+12)
gR= *_i32(a,uint32(gQ)+12)
W=gR
goto u
v:bC=B
b9:c8= *_i32(a,uint32(bC)+24)
if c8!=0{W=c8
goto u
}
G= *_i32(a,uint32(bC)+20)
c9= *_i32(a,uint32(G)+4)
if c9==1{goto ca
}
da=c9
cb:if da!=17{P=G
goto A
}
db= *_i32(a,uint32(b)+92)
if db==0{P=G
goto A
}
gN= *_i32(a,uint32(db)+12)
if gN!=G{P=G
goto A
}
aL= *_i32(a,uint32(b)+96)
if aL<=0{goto cc
}
dc=1
dd=aL-dc
*_i32(a,uint32(b)+96)=dd
de= *_i32(a,uint32(b)+104)
if aL!=dc{goto cd
}
df=0
ce: *_i32(a,uint32(b)+92)=df
dg=de+dd<<2
gP= *_i32(a,uint32(dg))
*_i32(a,uint32(dg))=0
P=gP
A:if P!=V{bC=P
goto b9
}
W=P
goto u
S:if B==V{goto z
}
goto v
bh:aJ= *_i32(a,uint32(B)+40)
if aJ==0{goto cf
}
cZ=Fn37997(m,aJ)
a=m.M
c0=0
if c0<cZ{goto cg
}
c1=c0
ch:c2=c1
ci:c3= *_i32(a,uint32(b)+8)
if c3==1{goto cj
}
c5=c3
ck:if c5!=2{goto g
}
c6= *_i32(a,uint32(b)+120)
if c6==0{goto g
}
gz= *_i32(a,uint32(b)+132)
if gz!=0{goto g
}
gA=Fn15840(m,c6,aJ)
a=m.M
gB=m.ExcPending
if gB!=0{goto b
}
if gA==1{goto g
}
gC= *_i32(a,uint32(b)+128)
*_i32(a,uint32(b)+128)=gC+1
goto g
bg: *_i32(a,uint32(b)+64)=B
gs=Fn15702(m,b)
a=m.M
gt=m.ExcPending
if gt!=0{goto b
}
if 0<=gs{goto g
}
aM= -1
goto O
bi:bA= *_i32(a,uint32(B)+12)
if bA==0{goto S
}
gn= *_i32(a,uint32(bA)+4)
if gn!=17{goto S
}
gp= *_i32(a,uint32(bA)+12)
if gp==0{goto S
}
gq=Fn15701(m,b,B)
a=m.M
gr=m.ExcPending
if gr!=0{goto b
}
if 0<=gq{goto b8
}
if B!=V{goto v
}
goto z
cf:c2=0
goto ci
cg:c1=cZ
goto ch
cj:bB= *_i32(a,uint32(b)+20)
if bB==0{goto g
}
gu= *_i32(a,uint32(bB)+104)
if gu!=1{goto g
}
gv=Fn15526(m,bB+108,aJ,c2)
a=m.M
gw=m.ExcPending
if gw!=0{goto b
}
c4= *_i32(a,uint32(b)+20)
gx= *_i32(a,uint32(c4)+100)
*_i32(a,uint32(c4)+100)=gv&gx
gy= *_i32(a,uint32(b)+8)
c5=gy
goto ck
ca:gG= *_i32(a,uint32(b)+96)
if gG!=0{goto T
}
cl:aK= *_i32(a,uint32(G)+16)
if aK==0{goto T
}
gH=int32(*_u8(a,uint32(aK)+58))
if gH&2!=0{goto T
}
Fn15401(m,aK)
a=m.M
gI=m.ExcPending
if gI!=0{goto b
}
Fn15700(m,b,aK)
a=m.M
gJ=m.ExcPending
if gJ!=0{goto b
}
goto cl
T: *_i32(a,uint32(b)+64)=G
gK=Fn15699(m,b)
a=m.M
gL=m.ExcPending
if gL!=0{goto b
}
if gK<0{aM= -1
goto O
}
gM= *_i32(a,uint32(G)+4)
da=gM
goto cb
cc:P=0
goto A
cd:gO= *_i32(a,uint32(de+aL<<2-8))
df=gO
goto ce
bj:r= -1
goto d
bb:dj=1
dk=aN-dj
*_i32(a,uint32(d)+96)=dk
dl= *_i32(a,uint32(d)+104)
if aN!=dj{goto cm
}
dm=0
cn: *_i32(a,uint32(d)+92)=dm
dn=dl+dk<<2
gW= *_i32(a,uint32(dn))
*_i32(a,uint32(dn))=0
bE=gW
goto bc
cm:gV= *_i32(a,uint32(dl+aN<<2-8))
dm=gV
goto cn
a4:gZ= *_i32(a,uint32(d)+16)
switch gZ-2{case 0,2:s=d
X=ae
goto l
default:}
g0=Fn15702(m,d)
a=m.M
g1=m.ExcPending
if g1!=0{goto b
}
if 0<=g0{s=d
X=ae
goto l
}
R= -1
goto i
a5:ds=0
goto a8
a6:dr=dp
goto a7
a9:bF= *_i32(a,uint32(d)+20)
if bF==0{goto n
}
g2= *_i32(a,uint32(bF)+104)
if g2!=1{goto n
}
g3=Fn15526(m,bF+108,aP,ds)
a=m.M
g4=m.ExcPending
if g4!=0{goto b
}
du= *_i32(a,uint32(d)+20)
g5= *_i32(a,uint32(du)+100)
*_i32(a,uint32(du)+100)=g3&g5
g6= *_i32(a,uint32(d)+8)
dv=g6
goto ba
p:b6=av
goto ab
co:av=0
goto p
an:eo= *_i32(a,uint32(Y)+8)
if eo!=0{Y=eo
goto aP
}
goto co
cp:h0= *(*int32)(unsafe.Add(a,_consts[80]))
m.T0[h0].(func(*base.Module,int32))(m,f)
a=m.M
h1=m.ExcPending
if h1!=0{goto b
}
goto an
a:if f==0{goto an
}
if g<=0{goto cp
}
ek=g-1
el=f+ek<<3
hW= *_i32(a,uint32(el)+4)
em= *_i32(a,uint32(el))
hX= *_i32(a,uint32(Y)+20)
if em<hX{e=hW
k=em
g=ek
goto Z
}
en=f
goto aY
aX:hU= *_i32(a,uint32(e)+4)
if hU!=1{goto a
}
l=e
n=c
j=f
o=k
p=g
goto c
aW:hR= *_i32(a,uint32(e)+4)
if hR!=1{goto a
}
eg= *_i32(a,uint32(e)+36)
if eg==0{goto cq
}
a7= *_i32(a,uint32(eg)+8)
if a7==0{l=e
n=c
j=f
o=k
p=g
goto c
}
a8= *_i32(a,uint32(u)+4)
if a8==0{goto a
}
if a8==a7{goto cr
}
if a8==0{goto cs
}
if a7==0{goto ct
}
b4=a8
b5=a7
cu:eh=int32(*_u8(a,uint32(b4)))
hT=int32(*_u8(a,uint32(b5)))
if eh!=hT{goto cv
}
ei=1
if eh!=0{b4=b4+ei
b5=b5+ei
goto cu
}
au=1
B:if au!=0{l=e
n=c
j=f
o=k
p=g
goto c
}
goto a
aV:hD= *_i32(a,uint32(u)+4)
if hD!=0{aq=u
E=k
goto ao
}
d1=1
d2=k+d1
bX=dD+d2*12
hE= *_i32(a,uint32(bX))
switch hE-d1{case 0:a9=f
goto aa
case 1:goto cw
default:goto a
}
aU:dU= *_i32(a,uint32(e)+4)
if int32(1)<<(uint(dU)%32)&270848!=0{goto cx
}
dV=0
cy:if dV!=0{goto a
}
Q= *_i32(a,uint32(e)+20)
if Q==0{goto a
}
an= *_i32(a,uint32(u)+4)
if an==0{l=Q
n=c
j=f
o=k
p=g
goto c
}
hy=int32(*_u8(a,uint32(an)))
aY= *_i32(a,uint32(Q)+8)
hz=int32(*_u8(a,uint32(aY)))
if hy!=hz{goto a
}
if an==aY{goto cz
}
if an==0{goto cA
}
if aY==0{goto cB
}
bT=an
bU=aY
cC:dW=int32(*_u8(a,uint32(bT)))
hA=int32(*_u8(a,uint32(bU)))
if dW!=hA{goto cD
}
dX=1
if dW!=0{bT=bT+dX
bU=bU+dX
goto cC
}
ao=1
C:if ao==0{goto a
}
dY= *_i32(a,uint32(Q)+36)
if dY==0{goto cE
}
aZ= *_i32(a,uint32(dY)+8)
if aZ==0{l=Q
n=c
j=f
o=k
p=g
goto c
}
a0= *_i32(a,uint32(u)+8)
if a0==0{goto a
}
if a0==aZ{goto cF
}
if a0==0{goto cG
}
if aZ==0{goto cH
}
bV=a0
bW=aZ
cI:dZ=int32(*_u8(a,uint32(bV)))
hC=int32(*_u8(a,uint32(bW)))
if dZ!=hC{goto cJ
}
d0=1
if dZ!=0{bV=bV+d0
bW=bW+d0
goto cI
}
ap=1
D:if ap==0{goto a
}
l=Q
n=c
j=f
o=k
p=g
goto c
aT:ht= *_i32(a,uint32(e)+4)
if ht!=2{goto a
}
aj= *_i32(a,uint32(u)+4)
if aj!=0{goto cK
}
cL:al= *_i32(a,uint32(u)+8)
dR= *_i32(a,uint32(e)+36)
if dR==0{goto cM
}
if al==0{l=e
n=c
j=f
o=k
p=g
goto c
}
bQ= *_i32(a,uint32(dR)+8)
if al==bQ{goto cN
}
if al==0{goto cO
}
if bQ==0{goto cP
}
bR=al
bS=bQ
cQ:dS=int32(*_u8(a,uint32(bR)))
hx=int32(*_u8(a,uint32(bS)))
if dS!=hx{goto cR
}
dT=1
if dS!=0{bR=bR+dT
bS=bS+dT
goto cQ
}
am=1
E:if am==0{goto a
}
l=e
n=c
j=f
o=k
p=g
goto c
aS:dK= *_i32(a,uint32(e)+4)
if 13<uint32(dK){goto a
}
if int32(1)<<(uint(dK)%32)&8706==0{goto a
}
ho= *_i32(a,uint32(u)+4)
if ho==0{goto a
}
dL= *_i32(a,uint32(e)+12)
if dL==0{goto a
}
aU=dL
cS:hp= *_i32(a,uint32(aU)+4)
if hp!=1{goto ap
}
aV= *_i32(a,uint32(u)+4)
hq=int32(*_u8(a,uint32(aV)))
aW= *_i32(a,uint32(aU)+8)
hr=int32(*_u8(a,uint32(aW)))
if hq!=hr{goto ap
}
if aV==aW{goto cT
}
if aV==0{goto cU
}
if aW==0{goto cV
}
bM=aV
bN=aW
cW:dM=int32(*_u8(a,uint32(bM)))
hs=int32(*_u8(a,uint32(bN)))
if dM!=hs{goto cX
}
dN=1
if dM!=0{bM=bM+dN
bN=bN+dN
goto cW
}
ai=1
F:if ai!=0{l=e
n=c
j=f
o=k
p=g
goto c
}
ap:dO= *_i32(a,uint32(aU)+24)
if dO!=0{aU=dO
goto cS
}
goto a
aR:hi= *_i32(a,uint32(e)+4)
if hi!=1{goto a
}
af= *_i32(a,uint32(u)+4)
if af==0{l=e
n=c
j=f
o=k
p=g
goto c
}
hj=int32(*_u8(a,uint32(af)))
aR= *_i32(a,uint32(e)+8)
hk=int32(*_u8(a,uint32(aR)))
if hj!=hk{goto a
}
if af==aR{goto cY
}
if af==0{goto cZ
}
if aR==0{goto c0
}
bI=af
bJ=aR
c1:dF=int32(*_u8(a,uint32(bI)))
hl=int32(*_u8(a,uint32(bJ)))
if dF!=hl{goto c2
}
dG=1
if dF!=0{bI=bI+dG
bJ=bJ+dG
goto c1
}
ag=1
G:if ag==0{goto a
}
dH= *_i32(a,uint32(e)+36)
if dH==0{goto c3
}
aS= *_i32(a,uint32(dH)+8)
if aS==0{l=e
n=c
j=f
o=k
p=g
goto c
}
aT= *_i32(a,uint32(u)+8)
if aT==0{goto a
}
if aT==aS{goto c4
}
if aT==0{goto c5
}
if aS==0{goto c6
}
bK=aT
bL=aS
c7:dI=int32(*_u8(a,uint32(bK)))
hn=int32(*_u8(a,uint32(bL)))
if dI!=hn{goto c8
}
dJ=1
if dI!=0{bK=bK+dJ
bL=bL+dJ
goto c7
}
ah=1
H:if ah==0{goto a
}
l=e
n=c
j=f
o=k
p=g
goto c
aQ:hg= *_i32(a,uint32(e)+4)
if hg==18{goto a
}
dE= *_i32(a,uint32(e)+20)
hh= *_i32(a,uint32(dE)+4)
switch hh-9{case 0,4:l=dE
n=c
j=f
o=k
p=g
goto c
default:goto a
}
cY:ag=1
goto G
cZ:ag=0
goto G
c0:ag=0
goto G
c2:ag=0
goto G
c3:hm= *_i32(a,uint32(u)+8)
if hm!=0{goto a
}
l=e
n=c
j=f
o=k
p=g
goto c
c4:ah=1
goto H
c5:ah=0
goto H
c6:ah=0
goto H
c8:ah=0
goto H
cT:ai=1
goto F
cU:ai=0
goto F
cV:ai=0
goto F
cX:ai=0
goto F
cK:hu=int32(*_u8(a,uint32(aj)))
aX= *_i32(a,uint32(e)+8)
hv=int32(*_u8(a,uint32(aX)))
if hu!=hv{goto a
}
if aj==aX{goto c9
}
if aj==0{goto da
}
if aX==0{goto db
}
bO=aj
bP=aX
dc:dP=int32(*_u8(a,uint32(bO)))
hw=int32(*_u8(a,uint32(bP)))
if dP!=hw{goto dd
}
dQ=1
if dP!=0{bO=bO+dQ
bP=bP+dQ
goto dc
}
ak=1
I:if ak==0{goto a
}
goto cL
c9:ak=1
goto I
da:ak=0
goto I
db:ak=0
goto I
dd:ak=0
goto I
cM:if al!=0{goto a
}
l=e
n=c
j=f
o=k
p=g
goto c
cN:am=1
goto E
cO:am=0
goto E
cP:am=0
goto E
cR:am=0
goto E
cx:dV=base.B2i32(uint32(dU)<=18)
goto cy
cz:ao=1
goto C
cA:ao=0
goto C
cB:ao=0
goto C
cD:ao=0
goto C
cE:hB= *_i32(a,uint32(u)+8)
if hB!=0{goto a
}
l=Q
n=c
j=f
o=k
p=g
goto c
cF:ap=1
goto D
cG:ap=0
goto D
cH:ap=0
goto D
cJ:ap=0
goto D
ao:if e==0{goto a
}
d3= *_i32(a,uint32(e)+4)
if int32(1)<<(uint(d3)%32)&270848!=0{goto de
}
d4=0
df:if d4!=0{goto a
}
L=e
k:t= *_i32(a,uint32(L)+20)
if t==0{goto a
}
hG= *_i32(a,uint32(t)+4)
if hG!=1{L=t
goto k
}
a1= *_i32(a,uint32(aq)+4)
hH=int32(*_u8(a,uint32(a1)))
a2= *_i32(a,uint32(t)+8)
hI=int32(*_u8(a,uint32(a2)))
if hH!=hI{L=t
goto k
}
if a1==a2{goto dg
}
if a1==0{goto dh
}
if a2==0{goto di
}
bY=a1
bZ=a2
dj:d5=int32(*_u8(a,uint32(bY)))
hJ=int32(*_u8(a,uint32(bZ)))
if d5!=hJ{goto dk
}
d6=1
if d5!=0{bY=bY+d6
bZ=bZ+d6
goto dj
}
ar=1
J:if ar==0{L=t
goto k
}
d7= *_i32(a,uint32(t)+36)
if d7==0{goto dl
}
a3= *_i32(a,uint32(d7)+8)
if a3==0{L=t
goto k
}
a4= *_i32(a,uint32(aq)+8)
if a4==0{L=t
goto k
}
if a4==a3{goto dm
}
if a4==0{goto dn
}
if a3==0{goto do
}
b0=a4
b1=a3
dp:d8=int32(*_u8(a,uint32(b0)))
hL=int32(*_u8(a,uint32(b1)))
if d8!=hL{goto dq
}
d9=1
if d8!=0{b0=b0+d9
b1=b1+d9
goto dp
}
as=1
K:if as==0{L=t
goto k
}
dr:hM= *_i32(a,uint32(aq))
if hM==6{goto ds
}
ec=E-1
if g<c{goto dt
}
if c<=0{goto du
}
if 268435455<uint32(c){l=t
n=c
j=f
o=E
p=g
goto c
}
ed=1
b3=int32(uint32(c+ed)>>(uint(ed)%32))+c
dv:hP= *(*int32)(unsafe.Add(a,_consts[82]))
ee=m.T0[hP].(func(*base.Module,int32,int32)int32)(m,f,b3<<3)
a=m.M
hQ=m.ExcPending
if hQ!=0{goto b
}
if ee==0{l=t
n=c
j=f
o=E
p=g
goto c
}
at=ee
a5=b3
a6=ec
U:ef=at+g<<3
*_i32(a,uint32(ef)+4)=t
*_i32(a,uint32(ef))=a6
l=t
n=a5
j=at
o=E
p=g+1
goto c
cw:hF= *_i32(a,uint32(bX)+4)
if hF!=0{aq=bX
E=d2
goto ao
}
b6= -1
goto ab
de:d4=base.B2i32(uint32(d3)<=18)
goto df
dg:ar=1
goto J
dh:ar=0
goto J
di:ar=0
goto J
dk:ar=0
goto J
dl:hK= *_i32(a,uint32(aq)+8)
if hK!=0{L=t
goto k
}
goto dr
dm:as=1
goto K
dn:as=0
goto K
do:as=0
goto K
dq:as=0
goto K
ds:if g<c{goto dw
}
if c<=0{goto dx
}
if 268435455<uint32(c){l=t
n=c
j=f
o=E
p=g
goto c
}
ea=1
b2=int32(uint32(c+ea)>>(uint(ea)%32))+c
dy:hN= *(*int32)(unsafe.Add(a,_consts[82]))
eb=m.T0[hN].(func(*base.Module,int32,int32)int32)(m,f,b2<<3)
a=m.M
hO=m.ExcPending
if hO!=0{goto b
}
if eb!=0{at=eb
a5=b2
a6=E
goto U
}
l=t
n=c
j=f
o=E
p=g
goto c
dw:at=f
a5=c
a6=E
goto U
dx:b2=4
goto dy
dt:at=f
a5=c
a6=ec
goto U
du:b3=4
goto dv
cq:hS= *_i32(a,uint32(u)+4)
if hS!=0{goto a
}
l=e
n=c
j=f
o=k
p=g
goto c
cr:au=1
goto B
cs:au=0
goto B
ct:au=0
goto B
cv:au=0
goto B
aZ:ep=dy+1
h2= *_i32(a,uint32(s)+168)
if ep<h2{bH=bH+4
dy=ep
goto aO
}
goto m
a1:ax=eq
dz:h7= *_i32(a,uint32(ax)+4)
if h7==1{goto dA
}
dB:er= *_i32(a,uint32(ax)+20)
if er!=0{ax=er
goto dz
}
goto m
dA:h8=int32(*_u16(a,uint32(ax)+58))
h9=h8|2
*_u16(a,uint32(ax)+58)=uint16(h9)
goto dB
a2:ic= *_i32(a,uint32(b7)+52)
es=base.B2i32(ic==0)
goto a3
}
func Fn20497(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var aB,a5,a6,a7,a8,a9,ba,bb,bc,bd,be,bf,bg,bh,bi,bj int32
var bk,bl,bm,bn,bo,n,bp,bO,p,b,bP,d,bQ,e,bR,f int32
var bS,bT,j,q,bU,bV,bW,bX,aC,bY,r,bZ,b0,b1,b2,b3 int32
var s,b4,b5,b6,b7,aD,b8,t,b9,ca,cb,cc,cd,u,ce,cf int32
var cg,ch,aE,ci,v,cj,ck,cl,cm,cn,w,co,cp,cq,cr,aF int32
var cs,x,ct,cu,cv,cw,cx,y,cy,cz,cA,cB,aG,cC,z,cD int32
var cE,cF,cG,cH,A,cI,cJ,cK,cL,aH,cM,B,cN,cO,cP,cQ int32
var cR,C,cS,cT,cU,cV,aI,cW,D,cX,cY,cZ,c0,c1,E,c2 int32
var c3,c4,c5,aJ,c6,F,c7,c8,c9,da,db,G,dc,dd,de,df int32
var aK,dg,H,dh,di,dj,dk,dl,I,dm,dn,do,dp,aL,dq,J int32
var dr,ds,dt,du,dv,K,dw,dx,dy,dz,aM,dA,L,dB,dC,dD int32
var dE,dF,N,dG,dH,dI,dJ,aN,dK,O,dL,dM,dN,dO,dP,P int32
var dQ,dR,dS,dT,aO,dU,Q,dV,dW,dX,dY,dZ,R,d0,d1,d2 int32
var d3,aP,d4,S,d5,d6,d7,d8,d9,T,ea,eb,ec,ed,bq,ee int32
var ef,U,c,eg,g,eh,h,ei,i,ej,ek,k,V,el,em,en int32
var eo,aQ,ep,W,eq,er,es,et,eu,X,ev,ew,ex,ey,aR,ez int32
var Y,eA,eB,eC,eD,eE,Z,eF,eG,eH,eI,aS,eJ,aa,eK,eL int32
var eM,eN,eO,ab,eP,eQ,eR,eS,aT,eT,ac,eU,eV,eW,eX,eY int32
var ad,eZ,e0,e1,e2,aU,e3,ae,e4,e5,e6,e7,e8,af,e9,fa int32
var fb,fc,aV,fd,ag,fe,ff,fg,fh,fi,ah,fj,fk,fl,fm,aW int32
var fn,ai,fo,fp,fq,fr,fs,aj,ft,fu,fv,fw,aX,fx,ak,fy int32
var fz,fA,fB,fC,al,fD,fE,fF,fG,aY,fH,am,fI,fJ,fK,fL int32
var fM,an,fN,fO,fP,fQ,aZ,fR,ao,fS,fT,fU,fV,fW,ap,fX int32
var fY,fZ,f0,a0,f1,aq,f2,f3,f4,f5,f6,ar,f7,f8,f9,ga int32
var a1,gb,as,gc,gd,ge,gf,gg,at,gh,gi,gj,gk,a2,gl,au int32
var gm,gn,gp,gq,gr,av,gs,gt,gu,gv,a3,gw,aw,gx,gy,gz int32
var gA,gB,ax,gC,gD,gE,gF,br,gG,bs,a4,bt,o,gH,ay,l int32
var gI,bu,gJ,az,gK,gL,aA,gM,gN,gO,gP,bv,bw,bx,by,bz int32
var bA,bB,bC,bD,bE,bF,bG,bH,bI,bJ,bK,bL,bM,bN int32
aB=4
a5= *_i32(a,uint32(l0))
a6= *_i32(a,uint32(l0)+4)
a7=(a5^int32(uint32(a6)>>(uint(aB)%32)))&252645135
a8=a7<<(uint(aB)%32)^a6
a9=a5^a7
ba=16
bb=a8&65535^int32(uint32(a9)>>(uint(ba)%32))
bc=bb^a8
bd=2
be=bb<<(uint(ba)%32)^a9
bf=(int32(uint32(bc)>>(uint(bd)%32))^be)&858993459
bg=bf^be
bh=8
bi=bf<<(uint(bd)%32)^bc
bj=(int32(uint32(bg)>>(uint(bh)%32))^bi)&16711935
bk=bj^bi
bl=1
bm=bj<<(uint(bh)%32)^bg
bn=(int32(uint32(bk)>>(uint(bl)%32))^bm)&1431655765
bo=3
n=base.I32_rotl(bn^bm,bo)
bp=base.I32_rotl(bn<<(uint(bl)%32)^bk,bo)
if l2!=0{bO= *_i32(a,uint32(l1))
p=bO^n
b=252
bP= *_i32(a,uint32(p&b)+uint32(_consts[83]))
d=8
bQ= *_i32(a,uint32(int32(uint32(p)>>(uint(d)%32))&b)+uint32(_consts[84]))
e=16
bR= *_i32(a,uint32(int32(uint32(p)>>(uint(e)%32))&b)+uint32(_consts[85]))
f=24
bS= *_i32(a,uint32(int32(uint32(p)>>(uint(f)%32))&b)+uint32(_consts[86]))
bT= *_i32(a,uint32(l1)+4)
j=28
q=base.I32_rotl(bT^n,j)
bU= *_i32(a,uint32(q&b)+uint32(_consts[87]))
bV= *_i32(a,uint32(int32(uint32(q)>>(uint(d)%32))&b)+uint32(_consts[88]))
bW= *_i32(a,uint32(int32(uint32(q)>>(uint(e)%32))&b)+uint32(_consts[89]))
bX= *_i32(a,uint32(int32(uint32(q)>>(uint(f)%32))&b)+uint32(_consts[90]))
aC=bP^bQ^bR^bS^bU^bV^bW^bX^bp
bY= *_i32(a,uint32(l1)+8)
r=aC^bY
bZ= *_i32(a,uint32(r&b)+uint32(_consts[83]))
b0= *_i32(a,uint32(int32(uint32(r)>>(uint(d)%32))&b)+uint32(_consts[84]))
b1= *_i32(a,uint32(int32(uint32(r)>>(uint(e)%32))&b)+uint32(_consts[85]))
b2= *_i32(a,uint32(int32(uint32(r)>>(uint(f)%32))&b)+uint32(_consts[86]))
b3= *_i32(a,uint32(l1)+12)
s=base.I32_rotl(aC^b3,j)
b4= *_i32(a,uint32(s&b)+uint32(_consts[87]))
b5= *_i32(a,uint32(int32(uint32(s)>>(uint(d)%32))&b)+uint32(_consts[88]))
b6= *_i32(a,uint32(int32(uint32(s)>>(uint(e)%32))&b)+uint32(_consts[89]))
b7= *_i32(a,uint32(int32(uint32(s)>>(uint(f)%32))&b)+uint32(_consts[90]))
aD=bZ^b0^b1^b2^b4^b5^b6^b7^n
b8= *_i32(a,uint32(l1)+16)
t=aD^b8
b9= *_i32(a,uint32(t&b)+uint32(_consts[83]))
ca= *_i32(a,uint32(int32(uint32(t)>>(uint(d)%32))&b)+uint32(_consts[84]))
cb= *_i32(a,uint32(int32(uint32(t)>>(uint(e)%32))&b)+uint32(_consts[85]))
cc= *_i32(a,uint32(int32(uint32(t)>>(uint(f)%32))&b)+uint32(_consts[86]))
cd= *_i32(a,uint32(l1)+20)
u=base.I32_rotl(aD^cd,j)
ce= *_i32(a,uint32(u&b)+uint32(_consts[87]))
cf= *_i32(a,uint32(int32(uint32(u)>>(uint(d)%32))&b)+uint32(_consts[88]))
cg= *_i32(a,uint32(int32(uint32(u)>>(uint(e)%32))&b)+uint32(_consts[89]))
ch= *_i32(a,uint32(int32(uint32(u)>>(uint(f)%32))&b)+uint32(_consts[90]))
aE=b9^ca^cb^cc^ce^cf^cg^ch^aC
ci= *_i32(a,uint32(l1)+24)
v=aE^ci
cj= *_i32(a,uint32(v&b)+uint32(_consts[83]))
ck= *_i32(a,uint32(int32(uint32(v)>>(uint(d)%32))&b)+uint32(_consts[84]))
cl= *_i32(a,uint32(int32(uint32(v)>>(uint(e)%32))&b)+uint32(_consts[85]))
cm= *_i32(a,uint32(int32(uint32(v)>>(uint(f)%32))&b)+uint32(_consts[86]))
cn= *_i32(a,uint32(l1)+28)
w=base.I32_rotl(aE^cn,j)
co= *_i32(a,uint32(w&b)+uint32(_consts[87]))
cp= *_i32(a,uint32(int32(uint32(w)>>(uint(d)%32))&b)+uint32(_consts[88]))
cq= *_i32(a,uint32(int32(uint32(w)>>(uint(e)%32))&b)+uint32(_consts[89]))
cr= *_i32(a,uint32(int32(uint32(w)>>(uint(f)%32))&b)+uint32(_consts[90]))
aF=cj^ck^cl^cm^co^cp^cq^cr^aD
cs= *_i32(a,uint32(l1)+32)
x=aF^cs
ct= *_i32(a,uint32(x&b)+uint32(_consts[83]))
cu= *_i32(a,uint32(int32(uint32(x)>>(uint(d)%32))&b)+uint32(_consts[84]))
cv= *_i32(a,uint32(int32(uint32(x)>>(uint(e)%32))&b)+uint32(_consts[85]))
cw= *_i32(a,uint32(int32(uint32(x)>>(uint(f)%32))&b)+uint32(_consts[86]))
cx= *_i32(a,uint32(l1)+36)
y=base.I32_rotl(aF^cx,j)
cy= *_i32(a,uint32(y&b)+uint32(_consts[87]))
cz= *_i32(a,uint32(int32(uint32(y)>>(uint(d)%32))&b)+uint32(_consts[88]))
cA= *_i32(a,uint32(int32(uint32(y)>>(uint(e)%32))&b)+uint32(_consts[89]))
cB= *_i32(a,uint32(int32(uint32(y)>>(uint(f)%32))&b)+uint32(_consts[90]))
aG=ct^cu^cv^cw^cy^cz^cA^cB^aE
cC= *_i32(a,uint32(l1)+40)
z=aG^cC
cD= *_i32(a,uint32(z&b)+uint32(_consts[83]))
cE= *_i32(a,uint32(int32(uint32(z)>>(uint(d)%32))&b)+uint32(_consts[84]))
cF= *_i32(a,uint32(int32(uint32(z)>>(uint(e)%32))&b)+uint32(_consts[85]))
cG= *_i32(a,uint32(int32(uint32(z)>>(uint(f)%32))&b)+uint32(_consts[86]))
cH= *_i32(a,uint32(l1)+44)
A=base.I32_rotl(aG^cH,j)
cI= *_i32(a,uint32(A&b)+uint32(_consts[87]))
cJ= *_i32(a,uint32(int32(uint32(A)>>(uint(d)%32))&b)+uint32(_consts[88]))
cK= *_i32(a,uint32(int32(uint32(A)>>(uint(e)%32))&b)+uint32(_consts[89]))
cL= *_i32(a,uint32(int32(uint32(A)>>(uint(f)%32))&b)+uint32(_consts[90]))
aH=cD^cE^cF^cG^cI^cJ^cK^cL^aF
cM= *_i32(a,uint32(l1)+48)
B=aH^cM
cN= *_i32(a,uint32(B&b)+uint32(_consts[83]))
cO= *_i32(a,uint32(int32(uint32(B)>>(uint(d)%32))&b)+uint32(_consts[84]))
cP= *_i32(a,uint32(int32(uint32(B)>>(uint(e)%32))&b)+uint32(_consts[85]))
cQ= *_i32(a,uint32(int32(uint32(B)>>(uint(f)%32))&b)+uint32(_consts[86]))
cR= *_i32(a,uint32(l1)+52)
C=base.I32_rotl(aH^cR,j)
cS= *_i32(a,uint32(C&b)+uint32(_consts[87]))
cT= *_i32(a,uint32(int32(uint32(C)>>(uint(d)%32))&b)+uint32(_consts[88]))
cU= *_i32(a,uint32(int32(uint32(C)>>(uint(e)%32))&b)+uint32(_consts[89]))
cV= *_i32(a,uint32(int32(uint32(C)>>(uint(f)%32))&b)+uint32(_consts[90]))
aI=cN^cO^cP^cQ^cS^cT^cU^cV^aG
cW= *_i32(a,uint32(l1)+56)
D=aI^cW
cX= *_i32(a,uint32(D&b)+uint32(_consts[83]))
cY= *_i32(a,uint32(int32(uint32(D)>>(uint(d)%32))&b)+uint32(_consts[84]))
cZ= *_i32(a,uint32(int32(uint32(D)>>(uint(e)%32))&b)+uint32(_consts[85]))
c0= *_i32(a,uint32(int32(uint32(D)>>(uint(f)%32))&b)+uint32(_consts[86]))
c1= *_i32(a,uint32(l1)+60)
E=base.I32_rotl(aI^c1,j)
c2= *_i32(a,uint32(E&b)+uint32(_consts[87]))
c3= *_i32(a,uint32(int32(uint32(E)>>(uint(d)%32))&b)+uint32(_consts[88]))
c4= *_i32(a,uint32(int32(uint32(E)>>(uint(e)%32))&b)+uint32(_consts[89]))
c5= *_i32(a,uint32(int32(uint32(E)>>(uint(f)%32))&b)+uint32(_consts[90]))
aJ=cX^cY^cZ^c0^c2^c3^c4^c5^aH
c6= *_i32(a,uint32(l1)+64)
F=aJ^c6
c7= *_i32(a,uint32(F&b)+uint32(_consts[83]))
c8= *_i32(a,uint32(int32(uint32(F)>>(uint(d)%32))&b)+uint32(_consts[84]))
c9= *_i32(a,uint32(int32(uint32(F)>>(uint(e)%32))&b)+uint32(_consts[85]))
da= *_i32(a,uint32(int32(uint32(F)>>(uint(f)%32))&b)+uint32(_consts[86]))
db= *_i32(a,uint32(l1)+68)
G=base.I32_rotl(aJ^db,j)
dc= *_i32(a,uint32(G&b)+uint32(_consts[87]))
dd= *_i32(a,uint32(int32(uint32(G)>>(uint(d)%32))&b)+uint32(_consts[88]))
de= *_i32(a,uint32(int32(uint32(G)>>(uint(e)%32))&b)+uint32(_consts[89]))
df= *_i32(a,uint32(int32(uint32(G)>>(uint(f)%32))&b)+uint32(_consts[90]))
aK=c7^c8^c9^da^dc^dd^de^df^aI
dg= *_i32(a,uint32(l1)+72)
H=aK^dg
dh= *_i32(a,uint32(H&b)+uint32(_consts[83]))
di= *_i32(a,uint32(int32(uint32(H)>>(uint(d)%32))&b)+uint32(_consts[84]))
dj= *_i32(a,uint32(int32(uint32(H)>>(uint(e)%32))&b)+uint32(_consts[85]))
dk= *_i32(a,uint32(int32(uint32(H)>>(uint(f)%32))&b)+uint32(_consts[86]))
dl= *_i32(a,uint32(l1)+76)
I=base.I32_rotl(aK^dl,j)
dm= *_i32(a,uint32(I&b)+uint32(_consts[87]))
dn= *_i32(a,uint32(int32(uint32(I)>>(uint(d)%32))&b)+uint32(_consts[88]))
do= *_i32(a,uint32(int32(uint32(I)>>(uint(e)%32))&b)+uint32(_consts[89]))
dp= *_i32(a,uint32(int32(uint32(I)>>(uint(f)%32))&b)+uint32(_consts[90]))
aL=dh^di^dj^dk^dm^dn^do^dp^aJ
dq= *_i32(a,uint32(l1)+80)
J=aL^dq
dr= *_i32(a,uint32(J&b)+uint32(_consts[83]))
ds= *_i32(a,uint32(int32(uint32(J)>>(uint(d)%32))&b)+uint32(_consts[84]))
dt= *_i32(a,uint32(int32(uint32(J)>>(uint(e)%32))&b)+uint32(_consts[85]))
du= *_i32(a,uint32(int32(uint32(J)>>(uint(f)%32))&b)+uint32(_consts[86]))
dv= *_i32(a,uint32(l1)+84)
K=base.I32_rotl(aL^dv,j)
dw= *_i32(a,uint32(K&b)+uint32(_consts[87]))
dx= *_i32(a,uint32(int32(uint32(K)>>(uint(d)%32))&b)+uint32(_consts[88]))
dy= *_i32(a,uint32(int32(uint32(K)>>(uint(e)%32))&b)+uint32(_consts[89]))
dz= *_i32(a,uint32(int32(uint32(K)>>(uint(f)%32))&b)+uint32(_consts[90]))
aM=dr^ds^dt^du^dw^dx^dy^dz^aK
dA= *_i32(a,uint32(l1)+88)
L=aM^dA
dB= *_i32(a,uint32(L&b)+uint32(_consts[83]))
dC= *_i32(a,uint32(int32(uint32(L)>>(uint(d)%32))&b)+uint32(_consts[84]))
dD= *_i32(a,uint32(int32(uint32(L)>>(uint(e)%32))&b)+uint32(_consts[85]))
dE= *_i32(a,uint32(int32(uint32(L)>>(uint(f)%32))&b)+uint32(_consts[86]))
dF= *_i32(a,uint32(l1)+92)
N=base.I32_rotl(aM^dF,j)
dG= *_i32(a,uint32(N&b)+uint32(_consts[87]))
dH= *_i32(a,uint32(int32(uint32(N)>>(uint(d)%32))&b)+uint32(_consts[88]))
dI= *_i32(a,uint32(int32(uint32(N)>>(uint(e)%32))&b)+uint32(_consts[89]))
dJ= *_i32(a,uint32(int32(uint32(N)>>(uint(f)%32))&b)+uint32(_consts[90]))
aN=dB^dC^dD^dE^dG^dH^dI^dJ^aL
dK= *_i32(a,uint32(l1)+96)
O=aN^dK
dL= *_i32(a,uint32(O&b)+uint32(_consts[83]))
dM= *_i32(a,uint32(int32(uint32(O)>>(uint(d)%32))&b)+uint32(_consts[84]))
dN= *_i32(a,uint32(int32(uint32(O)>>(uint(e)%32))&b)+uint32(_consts[85]))
dO= *_i32(a,uint32(int32(uint32(O)>>(uint(f)%32))&b)+uint32(_consts[86]))
dP= *_i32(a,uint32(l1)+100)
P=base.I32_rotl(aN^dP,j)
dQ= *_i32(a,uint32(P&b)+uint32(_consts[87]))
dR= *_i32(a,uint32(int32(uint32(P)>>(uint(d)%32))&b)+uint32(_consts[88]))
dS= *_i32(a,uint32(int32(uint32(P)>>(uint(e)%32))&b)+uint32(_consts[89]))
dT= *_i32(a,uint32(int32(uint32(P)>>(uint(f)%32))&b)+uint32(_consts[90]))
aO=dL^dM^dN^dO^dQ^dR^dS^dT^aM
dU= *_i32(a,uint32(l1)+104)
Q=aO^dU
dV= *_i32(a,uint32(Q&b)+uint32(_consts[83]))
dW= *_i32(a,uint32(int32(uint32(Q)>>(uint(d)%32))&b)+uint32(_consts[84]))
dX= *_i32(a,uint32(int32(uint32(Q)>>(uint(e)%32))&b)+uint32(_consts[85]))
dY= *_i32(a,uint32(int32(uint32(Q)>>(uint(f)%32))&b)+uint32(_consts[86]))
dZ= *_i32(a,uint32(l1)+108)
R=base.I32_rotl(aO^dZ,j)
d0= *_i32(a,uint32(R&b)+uint32(_consts[87]))
d1= *_i32(a,uint32(int32(uint32(R)>>(uint(d)%32))&b)+uint32(_consts[88]))
d2= *_i32(a,uint32(int32(uint32(R)>>(uint(e)%32))&b)+uint32(_consts[89]))
d3= *_i32(a,uint32(int32(uint32(R)>>(uint(f)%32))&b)+uint32(_consts[90]))
aP=dV^dW^dX^dY^d0^d1^d2^d3^aN
d4= *_i32(a,uint32(l1)+112)
S=aP^d4
d5= *_i32(a,uint32(S&b)+uint32(_consts[83]))
d6= *_i32(a,uint32(int32(uint32(S)>>(uint(d)%32))&b)+uint32(_consts[84]))
d7= *_i32(a,uint32(int32(uint32(S)>>(uint(e)%32))&b)+uint32(_consts[85]))
d8= *_i32(a,uint32(int32(uint32(S)>>(uint(f)%32))&b)+uint32(_consts[86]))
d9= *_i32(a,uint32(l1)+116)
T=base.I32_rotl(aP^d9,j)
ea= *_i32(a,uint32(T&b)+uint32(_consts[87]))
eb= *_i32(a,uint32(int32(uint32(T)>>(uint(d)%32))&b)+uint32(_consts[88]))
ec= *_i32(a,uint32(int32(uint32(T)>>(uint(e)%32))&b)+uint32(_consts[89]))
ed= *_i32(a,uint32(int32(uint32(T)>>(uint(f)%32))&b)+uint32(_consts[90]))
bq=d5^d6^d7^d8^ea^eb^ec^ed^aO
ee= *_i32(a,uint32(l1)+120)
bs=aP
a4=bq
bt=124
o=bq^ee
}else{ef= *_i32(a,uint32(l1)+120)
U=ef^n
c=252
eg= *_i32(a,uint32(U&c)+uint32(_consts[83]))
g=8
eh= *_i32(a,uint32(int32(uint32(U)>>(uint(g)%32))&c)+uint32(_consts[84]))
h=16
ei= *_i32(a,uint32(int32(uint32(U)>>(uint(h)%32))&c)+uint32(_consts[85]))
i=24
ej= *_i32(a,uint32(int32(uint32(U)>>(uint(i)%32))&c)+uint32(_consts[86]))
ek= *_i32(a,uint32(l1)+124)
k=28
V=base.I32_rotl(ek^n,k)
el= *_i32(a,uint32(V&c)+uint32(_consts[87]))
em= *_i32(a,uint32(int32(uint32(V)>>(uint(g)%32))&c)+uint32(_consts[88]))
en= *_i32(a,uint32(int32(uint32(V)>>(uint(h)%32))&c)+uint32(_consts[89]))
eo= *_i32(a,uint32(int32(uint32(V)>>(uint(i)%32))&c)+uint32(_consts[90]))
aQ=eg^eh^ei^ej^el^em^en^eo^bp
ep= *_i32(a,uint32(l1)+112)
W=aQ^ep
eq= *_i32(a,uint32(W&c)+uint32(_consts[83]))
er= *_i32(a,uint32(int32(uint32(W)>>(uint(g)%32))&c)+uint32(_consts[84]))
es= *_i32(a,uint32(int32(uint32(W)>>(uint(h)%32))&c)+uint32(_consts[85]))
et= *_i32(a,uint32(int32(uint32(W)>>(uint(i)%32))&c)+uint32(_consts[86]))
eu= *_i32(a,uint32(l1)+116)
X=base.I32_rotl(aQ^eu,k)
ev= *_i32(a,uint32(X&c)+uint32(_consts[87]))
ew= *_i32(a,uint32(int32(uint32(X)>>(uint(g)%32))&c)+uint32(_consts[88]))
ex= *_i32(a,uint32(int32(uint32(X)>>(uint(h)%32))&c)+uint32(_consts[89]))
ey= *_i32(a,uint32(int32(uint32(X)>>(uint(i)%32))&c)+uint32(_consts[90]))
aR=eq^er^es^et^ev^ew^ex^ey^n
ez= *_i32(a,uint32(l1)+104)
Y=aR^ez
eA= *_i32(a,uint32(Y&c)+uint32(_consts[83]))
eB= *_i32(a,uint32(int32(uint32(Y)>>(uint(g)%32))&c)+uint32(_consts[84]))
eC= *_i32(a,uint32(int32(uint32(Y)>>(uint(h)%32))&c)+uint32(_consts[85]))
eD= *_i32(a,uint32(int32(uint32(Y)>>(uint(i)%32))&c)+uint32(_consts[86]))
eE= *_i32(a,uint32(l1)+108)
Z=base.I32_rotl(aR^eE,k)
eF= *_i32(a,uint32(Z&c)+uint32(_consts[87]))
eG= *_i32(a,uint32(int32(uint32(Z)>>(uint(g)%32))&c)+uint32(_consts[88]))
eH= *_i32(a,uint32(int32(uint32(Z)>>(uint(h)%32))&c)+uint32(_consts[89]))
eI= *_i32(a,uint32(int32(uint32(Z)>>(uint(i)%32))&c)+uint32(_consts[90]))
aS=eA^eB^eC^eD^eF^eG^eH^eI^aQ
eJ= *_i32(a,uint32(l1)+96)
aa=aS^eJ
eK= *_i32(a,uint32(aa&c)+uint32(_consts[83]))
eL= *_i32(a,uint32(int32(uint32(aa)>>(uint(g)%32))&c)+uint32(_consts[84]))
eM= *_i32(a,uint32(int32(uint32(aa)>>(uint(h)%32))&c)+uint32(_consts[85]))
eN= *_i32(a,uint32(int32(uint32(aa)>>(uint(i)%32))&c)+uint32(_consts[86]))
eO= *_i32(a,uint32(l1)+100)
ab=base.I32_rotl(aS^eO,k)
eP= *_i32(a,uint32(ab&c)+uint32(_consts[87]))
eQ= *_i32(a,uint32(int32(uint32(ab)>>(uint(g)%32))&c)+uint32(_consts[88]))
eR= *_i32(a,uint32(int32(uint32(ab)>>(uint(h)%32))&c)+uint32(_consts[89]))
eS= *_i32(a,uint32(int32(uint32(ab)>>(uint(i)%32))&c)+uint32(_consts[90]))
aT=eK^eL^eM^eN^eP^eQ^eR^eS^aR
eT= *_i32(a,uint32(l1)+88)
ac=aT^eT
eU= *_i32(a,uint32(ac&c)+uint32(_consts[83]))
eV= *_i32(a,uint32(int32(uint32(ac)>>(uint(g)%32))&c)+uint32(_consts[84]))
eW= *_i32(a,uint32(int32(uint32(ac)>>(uint(h)%32))&c)+uint32(_consts[85]))
eX= *_i32(a,uint32(int32(uint32(ac)>>(uint(i)%32))&c)+uint32(_consts[86]))
eY= *_i32(a,uint32(l1)+92)
ad=base.I32_rotl(aT^eY,k)
eZ= *_i32(a,uint32(ad&c)+uint32(_consts[87]))
e0= *_i32(a,uint32(int32(uint32(ad)>>(uint(g)%32))&c)+uint32(_consts[88]))
e1= *_i32(a,uint32(int32(uint32(ad)>>(uint(h)%32))&c)+uint32(_consts[89]))
e2= *_i32(a,uint32(int32(uint32(ad)>>(uint(i)%32))&c)+uint32(_consts[90]))
aU=eU^eV^eW^eX^eZ^e0^e1^e2^aS
e3= *_i32(a,uint32(l1)+80)
ae=aU^e3
e4= *_i32(a,uint32(ae&c)+uint32(_consts[83]))
e5= *_i32(a,uint32(int32(uint32(ae)>>(uint(g)%32))&c)+uint32(_consts[84]))
e6= *_i32(a,uint32(int32(uint32(ae)>>(uint(h)%32))&c)+uint32(_consts[85]))
e7= *_i32(a,uint32(int32(uint32(ae)>>(uint(i)%32))&c)+uint32(_consts[86]))
e8= *_i32(a,uint32(l1)+84)
af=base.I32_rotl(aU^e8,k)
e9= *_i32(a,uint32(af&c)+uint32(_consts[87]))
fa= *_i32(a,uint32(int32(uint32(af)>>(uint(g)%32))&c)+uint32(_consts[88]))
fb= *_i32(a,uint32(int32(uint32(af)>>(uint(h)%32))&c)+uint32(_consts[89]))
fc= *_i32(a,uint32(int32(uint32(af)>>(uint(i)%32))&c)+uint32(_consts[90]))
aV=e4^e5^e6^e7^e9^fa^fb^fc^aT
fd= *_i32(a,uint32(l1)+72)
ag=aV^fd
fe= *_i32(a,uint32(ag&c)+uint32(_consts[83]))
ff= *_i32(a,uint32(int32(uint32(ag)>>(uint(g)%32))&c)+uint32(_consts[84]))
fg= *_i32(a,uint32(int32(uint32(ag)>>(uint(h)%32))&c)+uint32(_consts[85]))
fh= *_i32(a,uint32(int32(uint32(ag)>>(uint(i)%32))&c)+uint32(_consts[86]))
fi= *_i32(a,uint32(l1)+76)
ah=base.I32_rotl(aV^fi,k)
fj= *_i32(a,uint32(ah&c)+uint32(_consts[87]))
fk= *_i32(a,uint32(int32(uint32(ah)>>(uint(g)%32))&c)+uint32(_consts[88]))
fl= *_i32(a,uint32(int32(uint32(ah)>>(uint(h)%32))&c)+uint32(_consts[89]))
fm= *_i32(a,uint32(int32(uint32(ah)>>(uint(i)%32))&c)+uint32(_consts[90]))
aW=fe^ff^fg^fh^fj^fk^fl^fm^aU
fn= *_i32(a,uint32(l1)+64)
ai=aW^fn
fo= *_i32(a,uint32(ai&c)+uint32(_consts[83]))
fp= *_i32(a,uint32(int32(uint32(ai)>>(uint(g)%32))&c)+uint32(_consts[84]))
fq= *_i32(a,uint32(int32(uint32(ai)>>(uint(h)%32))&c)+uint32(_consts[85]))
fr= *_i32(a,uint32(int32(uint32(ai)>>(uint(i)%32))&c)+uint32(_consts[86]))
fs= *_i32(a,uint32(l1)+68)
aj=base.I32_rotl(aW^fs,k)
ft= *_i32(a,uint32(aj&c)+uint32(_consts[87]))
fu= *_i32(a,uint32(int32(uint32(aj)>>(uint(g)%32))&c)+uint32(_consts[88]))
fv= *_i32(a,uint32(int32(uint32(aj)>>(uint(h)%32))&c)+uint32(_consts[89]))
fw= *_i32(a,uint32(int32(uint32(aj)>>(uint(i)%32))&c)+uint32(_consts[90]))
aX=fo^fp^fq^fr^ft^fu^fv^fw^aV
fx= *_i32(a,uint32(l1)+56)
ak=aX^fx
fy= *_i32(a,uint32(ak&c)+uint32(_consts[83]))
fz= *_i32(a,uint32(int32(uint32(ak)>>(uint(g)%32))&c)+uint32(_consts[84]))
fA= *_i32(a,uint32(int32(uint32(ak)>>(uint(h)%32))&c)+uint32(_consts[85]))
fB= *_i32(a,uint32(int32(uint32(ak)>>(uint(i)%32))&c)+uint32(_consts[86]))
fC= *_i32(a,uint32(l1)+60)
al=base.I32_rotl(aX^fC,k)
fD= *_i32(a,uint32(al&c)+uint32(_consts[87]))
fE= *_i32(a,uint32(int32(uint32(al)>>(uint(g)%32))&c)+uint32(_consts[88]))
fF= *_i32(a,uint32(int32(uint32(al)>>(uint(h)%32))&c)+uint32(_consts[89]))
fG= *_i32(a,uint32(int32(uint32(al)>>(uint(i)%32))&c)+uint32(_consts[90]))
aY=fy^fz^fA^fB^fD^fE^fF^fG^aW
fH= *_i32(a,uint32(l1)+48)
am=aY^fH
fI= *_i32(a,uint32(am&c)+uint32(_consts[83]))
fJ= *_i32(a,uint32(int32(uint32(am)>>(uint(g)%32))&c)+uint32(_consts[84]))
fK= *_i32(a,uint32(int32(uint32(am)>>(uint(h)%32))&c)+uint32(_consts[85]))
fL= *_i32(a,uint32(int32(uint32(am)>>(uint(i)%32))&c)+uint32(_consts[86]))
fM= *_i32(a,uint32(l1)+52)
an=base.I32_rotl(aY^fM,k)
fN= *_i32(a,uint32(an&c)+uint32(_consts[87]))
fO= *_i32(a,uint32(int32(uint32(an)>>(uint(g)%32))&c)+uint32(_consts[88]))
fP= *_i32(a,uint32(int32(uint32(an)>>(uint(h)%32))&c)+uint32(_consts[89]))
fQ= *_i32(a,uint32(int32(uint32(an)>>(uint(i)%32))&c)+uint32(_consts[90]))
aZ=fI^fJ^fK^fL^fN^fO^fP^fQ^aX
fR= *_i32(a,uint32(l1)+40)
ao=aZ^fR
fS= *_i32(a,uint32(ao&c)+uint32(_consts[83]))
fT= *_i32(a,uint32(int32(uint32(ao)>>(uint(g)%32))&c)+uint32(_consts[84]))
fU= *_i32(a,uint32(int32(uint32(ao)>>(uint(h)%32))&c)+uint32(_consts[85]))
fV= *_i32(a,uint32(int32(uint32(ao)>>(uint(i)%32))&c)+uint32(_consts[86]))
fW= *_i32(a,uint32(l1)+44)
ap=base.I32_rotl(aZ^fW,k)
fX= *_i32(a,uint32(ap&c)+uint32(_consts[87]))
fY= *_i32(a,uint32(int32(uint32(ap)>>(uint(g)%32))&c)+uint32(_consts[88]))
fZ= *_i32(a,uint32(int32(uint32(ap)>>(uint(h)%32))&c)+uint32(_consts[89]))
f0= *_i32(a,uint32(int32(uint32(ap)>>(uint(i)%32))&c)+uint32(_consts[90]))
a0=fS^fT^fU^fV^fX^fY^fZ^f0^aY
f1= *_i32(a,uint32(l1)+32)
aq=a0^f1
f2= *_i32(a,uint32(aq&c)+uint32(_consts[83]))
f3= *_i32(a,uint32(int32(uint32(aq)>>(uint(g)%32))&c)+uint32(_consts[84]))
f4= *_i32(a,uint32(int32(uint32(aq)>>(uint(h)%32))&c)+uint32(_consts[85]))
f5= *_i32(a,uint32(int32(uint32(aq)>>(uint(i)%32))&c)+uint32(_consts[86]))
f6= *_i32(a,uint32(l1)+36)
ar=base.I32_rotl(a0^f6,k)
f7= *_i32(a,uint32(ar&c)+uint32(_consts[87]))
f8= *_i32(a,uint32(int32(uint32(ar)>>(uint(g)%32))&c)+uint32(_consts[88]))
f9= *_i32(a,uint32(int32(uint32(ar)>>(uint(h)%32))&c)+uint32(_consts[89]))
ga= *_i32(a,uint32(int32(uint32(ar)>>(uint(i)%32))&c)+uint32(_consts[90]))
a1=f2^f3^f4^f5^f7^f8^f9^ga^aZ
gb= *_i32(a,uint32(l1)+24)
as=a1^gb
gc= *_i32(a,uint32(as&c)+uint32(_consts[83]))
gd= *_i32(a,uint32(int32(uint32(as)>>(uint(g)%32))&c)+uint32(_consts[84]))
ge= *_i32(a,uint32(int32(uint32(as)>>(uint(h)%32))&c)+uint32(_consts[85]))
gf= *_i32(a,uint32(int32(uint32(as)>>(uint(i)%32))&c)+uint32(_consts[86]))
gg= *_i32(a,uint32(l1)+28)
at=base.I32_rotl(a1^gg,k)
gh= *_i32(a,uint32(at&c)+uint32(_consts[87]))
gi= *_i32(a,uint32(int32(uint32(at)>>(uint(g)%32))&c)+uint32(_consts[88]))
gj= *_i32(a,uint32(int32(uint32(at)>>(uint(h)%32))&c)+uint32(_consts[89]))
gk= *_i32(a,uint32(int32(uint32(at)>>(uint(i)%32))&c)+uint32(_consts[90]))
a2=gc^gd^ge^gf^gh^gi^gj^gk^a0
gl= *_i32(a,uint32(l1)+16)
au=a2^gl
gm= *_i32(a,uint32(au&c)+uint32(_consts[83]))
gn= *_i32(a,uint32(int32(uint32(au)>>(uint(g)%32))&c)+uint32(_consts[84]))
gp= *_i32(a,uint32(int32(uint32(au)>>(uint(h)%32))&c)+uint32(_consts[85]))
gq= *_i32(a,uint32(int32(uint32(au)>>(uint(i)%32))&c)+uint32(_consts[86]))
gr= *_i32(a,uint32(l1)+20)
av=base.I32_rotl(a2^gr,k)
gs= *_i32(a,uint32(av&c)+uint32(_consts[87]))
gt= *_i32(a,uint32(int32(uint32(av)>>(uint(g)%32))&c)+uint32(_consts[88]))
gu= *_i32(a,uint32(int32(uint32(av)>>(uint(h)%32))&c)+uint32(_consts[89]))
gv= *_i32(a,uint32(int32(uint32(av)>>(uint(i)%32))&c)+uint32(_consts[90]))
a3=gm^gn^gp^gq^gs^gt^gu^gv^a1
gw= *_i32(a,uint32(l1)+8)
aw=a3^gw
gx= *_i32(a,uint32(aw&c)+uint32(_consts[83]))
gy= *_i32(a,uint32(int32(uint32(aw)>>(uint(g)%32))&c)+uint32(_consts[84]))
gz= *_i32(a,uint32(int32(uint32(aw)>>(uint(h)%32))&c)+uint32(_consts[85]))
gA= *_i32(a,uint32(int32(uint32(aw)>>(uint(i)%32))&c)+uint32(_consts[86]))
gB= *_i32(a,uint32(l1)+12)
ax=base.I32_rotl(a3^gB,k)
gC= *_i32(a,uint32(ax&c)+uint32(_consts[87]))
gD= *_i32(a,uint32(int32(uint32(ax)>>(uint(g)%32))&c)+uint32(_consts[88]))
gE= *_i32(a,uint32(int32(uint32(ax)>>(uint(h)%32))&c)+uint32(_consts[89]))
gF= *_i32(a,uint32(int32(uint32(ax)>>(uint(i)%32))&c)+uint32(_consts[90]))
br=gx^gy^gz^gA^gC^gD^gE^gF^a2
gG= *_i32(a,uint32(l1))
bs=a3
a4=br
bt=aB
o=br^gG
}
gH= *_i32(a,uint32(l1+bt))
ay=base.I32_rotl(a4^gH,int32(28))
l=252
gI= *_i32(a,uint32(ay&l)+uint32(_consts[87]))
bu=24
gJ= *_i32(a,uint32(int32(uint32(o)>>(uint(bu)%32))&l)+uint32(_consts[86]))
az=16
gK= *_i32(a,uint32(int32(uint32(o)>>(uint(az)%32))&l)+uint32(_consts[85]))
gL= *_i32(a,uint32(o&l)+uint32(_consts[83]))
aA=8
gM= *_i32(a,uint32(int32(uint32(o)>>(uint(aA)%32))&l)+uint32(_consts[84]))
gN= *_i32(a,uint32(int32(uint32(ay)>>(uint(aA)%32))&l)+uint32(_consts[88]))
gO= *_i32(a,uint32(int32(uint32(ay)>>(uint(az)%32))&l)+uint32(_consts[89]))
gP= *_i32(a,uint32(int32(uint32(ay)>>(uint(bu)%32))&l)+uint32(_consts[90]))
bv=29
bw=base.I32_rotl(gI^(gJ^(gK^(gL^gM)))^gN^gO^gP^bs,bv)
bx=1
by=base.I32_rotl(a4,bv)
bz=(int32(uint32(bw)>>(uint(bx)%32))^by)&1431655765
bA=bz^by
bB=bz<<(uint(bx)%32)^bw
bC=(int32(uint32(bA)>>(uint(aA)%32))^bB)&16711935
bD=bC^bB
bE=2
bF=bC<<(uint(aA)%32)^bA
bG=(int32(uint32(bD)>>(uint(bE)%32))^bF)&858993459
bH=bG<<(uint(bE)%32)^bD
bI=bG^bF
bJ=bH&65535^int32(uint32(bI)>>(uint(az)%32))
bK=bJ^bH
bL=4
bM=bJ<<(uint(az)%32)^bI
bN=(int32(uint32(bK)>>(uint(bL)%32))^bM)&252645135
*_i32(a,uint32(l0))=bN^bM
*_i32(a,uint32(l0)+4)=bN<<(uint(bL)%32)^bK
return
}
func Fn23627(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var h,cr,f,a5,cs,ct,cu,cv,cw,cx,b,cy,q,cz,a6,a7 int32
var av,a8,a9,cA,j,aw,ba,cB,cC,cD,cE,cF,ax,cG,bb,bc int32
var cH,cI,T,cJ,cK,cL,cM,cN,cO,r,bd,be,bf,cP,cQ,U int32
var cR,bg,cS,cT,cU,V,bh,ay,cV,cW,cX,cY,bi,cZ,s,W int32
var c,bj,bk,bl,i,az,aA,d,e,aB,bm,bn,c0,c1,bo,bp int32
var aC,c2,X,aD,Y,c3,Z,c4,bq,c5,c6,c7,aa,br,aE,k int32
var c8,c9,da,db,bs,dc,bt,dd,bu,aF,de,df,dg,dh,t,di int32
var bv,aG,dj,dk,dl,dm,u,bw,aH,dn,do,dp,dq,v,bx,by int32
var aI,dr,ds,dt,du,w,bz,dv,bA,aJ,dw,dx,dy,dz,x,bB int32
var dA,ab,dB,bC,dC,dD,dE,ac,aK,aL,dF,bD,dG,dH,dI,ad int32
var bE,ae,dJ,bF,y,g,dK,aM,dL,aN,dM,dN,dO,af,dP,l int32
var dQ,dR,dS,dT,dU,dV,z,bG,bH,o,ag,aO,bI,dW,bJ,bK int32
var A,dX,dY,dZ,d0,aP,aQ,d1,d2,d3,d4,B,bL,aR,d5,d6 int32
var d7,d8,C,d9,ea,D,eb,ec,bM,ed,ee,ef,eg,E,bN,aS int32
var eh,bO,ei,ej,ek,ah,bP,el,em,en,eo,bQ,bR,bS,bT,F int32
var aT,ai,ep,eq,er,es,bU,bV,et,eu,ev,ew,G,bW,bX,bY int32
var aj,ex,ey,ez,eA,eB,eC,eD,eE,eF,eG,eH,eI,eJ,eK,eL int32
var eM,eN,eO,eP,eQ,eR,eS,n,eT,bZ,p,eU,b0,eV,eW,eX int32
var ak,b1,al,eY,b2,eZ,e0,e1,am,b3,an,e2,e3,e4,b4,e5 int32
var H,b5,ao,e6,e7,e8,b6,e9,fa,fb,fc,I,b7,ap,fd,fe int32
var ff,b8,b9,fg,fh,fi,J,ca,fj,fk,fl,fm,cb,fn,aU,cc int32
var fo,aq,fp,fq,fr,fs,K,aV,ft,fu,fv,fw,cd,fx,aW,fy int32
var fz,fA,fB,L,ce,aX,fC,fD,fE,fF,N,aY,fG,fH,fI,fJ int32
var fK,cf,O,cg,ch,aZ,fL,fM,fN,fO,P,ci,ar,fP,cj,fQ int32
var fR,fS,as,ck,a0,fT,cl,fU,fV,fW,at,cm,au,fX,fY,fZ int32
var f0,Q,a1,f1,f2,f3,f4,cn,f5,a2,f6,f7,f8,f9,R,co int32
var a3,ga,gb,gc,gd,S,a4,ge,gf,gg,gh,gi,cp int32
var cq int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=df,dk,do,ds,dx,dG,dM,dT,d2,d6,ee,ei,eu,eN,eP,fa
_,_,_,_,_,_,_,_=ff,fg,fz,fD,fM,fU,f7,gb
h=l4+9
cr= *_i32(a,uint32(l0)+48)
if cr<h{goto n
}
o:f= *_i32(a,uint32(l0))
a5= *_i32(a,uint32(l0)+8)
if a5==0{goto p
}
b=a5
q:if l1==0{goto b
}
if b==0{goto b
}
cy=int32(*_u8(a,uint32(l1)+43))
if cy!=0{goto b
}
q= *_i32(a,uint32(l1))
if q!=0{goto r
}
s:a6= *_i32(a,uint32(f)+16)
a7= *_i32(a,uint32(l1)+60)
if a7==0{goto t
}
av=a6+12
a8= -1
u:a9=a8+1
cA= *_i32(a,uint32(av))
if cA!=a7{av=av+16
a8=a9
goto u
}
j=a9
v:aw= *_i32(a,uint32(l0))
ba= *_i32(a,uint32(aw)+364)
if ba==0{T=q
goto c
}
cB=int32(*_u8(a,uint32(aw)+181))
if cB!=0{T=q
goto c
}
cC=int32(*_u8(a,uint32(l0)+220))
if cC!=0{T=q
goto c
}
cD= *_i32(a,uint32(aw)+368)
cE= *_i32(a,uint32(a6+j<<4))
cF= *_i32(a,uint32(l0)+260)
ax=m.T0[ba].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,cD,28,q,0,cE,cF)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
if ax==1{goto w
}
if ax&-3==0{goto x
}
bb=1
bc=8720278
y:Fn22913(m,l0,bc,0)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
*_i32(a,uint32(l0)+12)=bb
return
n: *_i32(a,uint32(l0)+48)=h
goto o
p:cs= *_i32(a,uint32(l0)+120)
if cs!=0{goto h
}
ct=int32(*_u8(a,uint32(f)+80))
if ct&8!=0{goto h
}
cu=int32(*_u16(a,uint32(l0)+27))
cv=cu|128
*_u16(a,uint32(l0)+27)=uint16(cv)
h:cw=Fn23043(m,l0)
a=m.M
cx=m.ExcPending
if cx==0{b=cw
goto q
}
a:return
b:return
r:cz=Fn23072(m,9582295,q,24560548,92)
a=m.M
if cz==0{goto b
}
goto s
t:j= -32768
goto v
c:if j==1{goto i
}
cJ= *_i32(a,uint32(l0))
cK= *_i32(a,uint32(cJ)+16)
cL= *_i32(a,uint32(cK+j<<4)+4)
cM=int32(*_u8(a,uint32(cL)+9))
if cM==0{goto i
}
cN= *_i32(a,uint32(l1)+20)
Fn23638(m,l0,j,cN,0,T)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
i:r=l4+6
bd= *_i32(a,uint32(l0)+44)
be=l5+2
if be<bd{goto z
}
bf=be
A: *_i32(a,uint32(l0)+44)=bf
Fn23479(m,l0,l5,j,l1,114)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
cQ= *_i32(a,uint32(l1))
U= *_i32(a,uint32(b)+108)
cR= *_i32(a,uint32(b)+112)
if cR<=U{goto B
}
*_i32(a,uint32(b)+108)=U+1
cU= *_i32(a,uint32(b)+104)
V=cU+U*20
bh=0
*_i32(a,uint32(V)+16)=bh
*_i32(a,uint32(V)+12)=bh
*_i32(a,uint32(V)+8)=r
*_i64(a,uint32(V))=118
ay=U
C:cV= *_i32(a,uint32(b))
cW=int32(*_u8(a,uint32(cV)+87))
if cW==0{goto D
}
E:s=l4+8
W=l4+7
c=l4+4
bj= *_i32(a,uint32(l1)+8)
if bj!=0{goto F
}
ch=1
G:if l2!=0{goto b
}
if ch==0{goto b
}
aZ= *_i32(a,uint32(b)+108)
fL= *_i32(a,uint32(b)+112)
if fL<=aZ{goto H
}
*_i32(a,uint32(b)+108)=aZ+1
fO= *_i32(a,uint32(b)+104)
P=fO+aZ*20
ci=0
*_i32(a,uint32(P)+16)=ci
*_i32(a,uint32(P)+12)=ci
*_i32(a,uint32(P)+8)=s
*_i32(a,uint32(P)+4)=l5
*_i32(a,uint32(P))=100
I:ar= *_i32(a,uint32(b)+108)
fP= *_i32(a,uint32(b)+112)
if fP<=ar{goto J
}
*_i32(a,uint32(b)+108)=ar+1
fS= *_i32(a,uint32(b)+104)
as=fS+ar*20
*_i32(a,uint32(as)+16)=0
*_i64(a,uint32(as)+8)=0
*_i32(a,uint32(as)+4)=s
*_i32(a,uint32(as))=17
ck=ar
K:a0= *_i32(a,uint32(b)+108)
fT= *_i32(a,uint32(b)+112)
if fT<=a0{goto L
}
*_i32(a,uint32(b)+108)=a0+1
fW= *_i32(a,uint32(b)+104)
at=fW+a0*20
cm=0
*_i32(a,uint32(at)+16)=cm
*_i32(a,uint32(at)+12)=cm
*_i32(a,uint32(at)+8)=W
*_i64(a,uint32(at))=77
M:au= *_i32(a,uint32(b)+108)
fX= *_i32(a,uint32(b)+112)
if fX<=au{goto N
}
*_i32(a,uint32(b)+108)=au+1
f0= *_i32(a,uint32(b)+104)
Q=f0+au*20
*_i32(a,uint32(Q)+16)=0
*_i32(a,uint32(Q)+12)=c
*_i32(a,uint32(Q)+8)=3
*_i32(a,uint32(Q)+4)=r
*_i32(a,uint32(Q))=99
a1=au
O:f1= *_i32(a,uint32(b))
f2=int32(*_u8(a,uint32(f1)+87))
if f2==0{goto P
}
Q:a2= *_i32(a,uint32(b)+108)
f6= *_i32(a,uint32(b)+112)
if f6<=a2{goto R
}
*_i32(a,uint32(b)+108)=a2+1
f9= *_i32(a,uint32(b)+104)
R=f9+a2*20
co=0
*_i32(a,uint32(R)+16)=co
*_i32(a,uint32(R)+12)=co
*_i32(a,uint32(R)+8)=l4
*_i32(a,uint32(R)+4)=l3
*_i32(a,uint32(R))=129
S:a3= *_i32(a,uint32(b)+108)
ga= *_i32(a,uint32(b)+112)
if ga<=a3{goto T
}
*_i32(a,uint32(b)+108)=a3+1
gd= *_i32(a,uint32(b)+104)
S=gd+a3*20
*_i32(a,uint32(S)+16)=0
*_i32(a,uint32(S)+12)=l4
*_i32(a,uint32(S)+8)=c
*_i32(a,uint32(S)+4)=l3
*_i32(a,uint32(S))=130
U:a4= *_i32(a,uint32(b)+108)
if 0<a4{goto V
}
W:gg= *_i32(a,uint32(b))
gh=int32(*_u8(a,uint32(gg)+87))
if gh!=0{goto X
}
gi= *_i32(a,uint32(b)+104)
cp=gi+ck*20
Y: *_i32(a,uint32(cp)+8)=a4
goto b
x:if ax!=0{goto b
}
cI= *_i32(a,uint32(l1))
T=cI
goto c
w:bb=23
bc=9021922
goto y
z:bf=bd
goto A
B:bg=0
cS=Fn23055(m,b,118,bg,r,bg)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
ay=cS
goto C
D:cX= *_i32(a,uint32(b)+104)
if ay<0{goto Z
}
bi=ay
aa:Fn23046(m,b,cX+bi*20,cQ,0)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
goto E
Z:cY= *_i32(a,uint32(b)+108)
bi=cY-1
goto aa
F:bk=l4+5
bl=l4+3
i=l4+2
az=1
aA=l4+az
d=l5+az
e=bj
aB=az
ab:if l2!=e{goto ac
}
bm=0
ad:if bm!=0{O=aB
goto f
}
bn=int32(*_u16(a,uint32(e)+55))
c0=int32(*_u8(a,uint32(l1)+28))
if c0&128==0{goto j
}
if bn&3!=2{goto j
}
c1= *_i32(a,uint32(l1))
bo=int32(*_u16(a,uint32(e)+50))
X=bo
aD=c1
Y=bo
k:c3= *_i32(a,uint32(e)+36)
Z= *_i32(a,uint32(b)+108)
c4= *_i32(a,uint32(b)+112)
if c4<=Z{goto ae
}
*_i32(a,uint32(b)+108)=Z+1
c7= *_i32(a,uint32(b)+104)
aa=c7+Z*20
br=0
*_i32(a,uint32(aa)+16)=br
*_i32(a,uint32(aa)+12)=br
*_i32(a,uint32(aa)+8)=W
*_i64(a,uint32(aa))=118
aE=Z
af:k=Y-1
c8= *_i32(a,uint32(b))
c9=int32(*_u8(a,uint32(c8)+87))
if c9==0{goto ag
}
ah:bt=k+h
dd= *_i32(a,uint32(l0)+48)
if dd<bt{goto ai
}
aj:bu= *_i32(a,uint32(e)+44)
aF= *_i32(a,uint32(b)+108)
de= *_i32(a,uint32(b)+112)
if de<=aF{goto ak
}
*_i32(a,uint32(b)+108)=aF+1
dh= *_i32(a,uint32(b)+104)
t=dh+aF*20
*_i32(a,uint32(t)+16)=0
*_i32(a,uint32(t)+12)=j
*_i32(a,uint32(t)+8)=bu
*_i32(a,uint32(t)+4)=d
*_i32(a,uint32(t))=114
al:Fn23578(m,l0,e)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
bv= *_i32(a,uint32(f)+496)
aG= *_i32(a,uint32(b)+108)
dj= *_i32(a,uint32(b)+112)
if dj<=aG{goto am
}
*_i32(a,uint32(b)+108)=aG+1
dm= *_i32(a,uint32(b)+104)
u=dm+aG*20
bw=0
*_i32(a,uint32(u)+16)=bw
*_i32(a,uint32(u)+12)=bw
*_i32(a,uint32(u)+8)=bk
*_i32(a,uint32(u)+4)=bv
*_i32(a,uint32(u))=73
an:aH= *_i32(a,uint32(b)+108)
dn= *_i32(a,uint32(b)+112)
if dn<=aH{goto ao
}
*_i32(a,uint32(b)+108)=aH+1
dq= *_i32(a,uint32(b)+104)
v=dq+aH*20
bx=0
*_i32(a,uint32(v)+16)=bx
*_i32(a,uint32(v)+12)=bx
*_i32(a,uint32(v)+8)=i
*_i32(a,uint32(v)+4)=X
*_i32(a,uint32(v))=73
ap:by=int32(*_u16(a,uint32(e)+50))
aI= *_i32(a,uint32(b)+108)
dr= *_i32(a,uint32(b)+112)
if dr<=aI{goto aq
}
*_i32(a,uint32(b)+108)=aI+1
du= *_i32(a,uint32(b)+104)
w=du+aI*20
bz=0
*_i32(a,uint32(w)+16)=bz
*_i32(a,uint32(w)+12)=bz
*_i32(a,uint32(w)+8)=bl
*_i32(a,uint32(w)+4)=by
*_i32(a,uint32(w))=73
ar:dv= *_i32(a,uint32(f)+80)
bA=int32(uint32(dv)>>11)&1
aJ= *_i32(a,uint32(b)+108)
dw= *_i32(a,uint32(b)+112)
if dw<=aJ{goto as
}
*_i32(a,uint32(b)+108)=aJ+1
dz= *_i32(a,uint32(b)+104)
x=dz+aJ*20
*_i32(a,uint32(x)+16)=0
*_i32(a,uint32(x)+12)=bA
*_i32(a,uint32(x)+8)=c
*_i32(a,uint32(x)+4)=d
*_i32(a,uint32(x))=100
at:bB=0
Fn23651(m,l0,bB,i,aA,4,24583104,bB)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
ab= *_i32(a,uint32(b)+108)
dB= *_i32(a,uint32(b)+112)
if dB<=ab{goto au
}
*_i32(a,uint32(b)+108)=ab+1
dE= *_i32(a,uint32(b)+104)
ac=dE+ab*20
*_i32(a,uint32(ac)+16)=0
*_i64(a,uint32(ac)+8)=0
*_i32(a,uint32(ac)+4)=d
*_i32(a,uint32(ac))=36
aK=ab
av:aL= *_i32(a,uint32(b)+108)
dF= *_i32(a,uint32(b)+112)
if dF<=aL{goto aw
}
*_i32(a,uint32(b)+108)=aL+1
dI= *_i32(a,uint32(b)+104)
ad=dI+aL*20
bE=0
*_i32(a,uint32(ad)+16)=bE
*_i32(a,uint32(ad)+12)=bE
*_i32(a,uint32(ad)+8)=i
*_i64(a,uint32(ad))=73
ax:if c3!=0{goto ay
}
ae=0
az:if uint32(Y)<2{goto aA
}
bF= *_i32(a,uint32(l0)+64)
y=bF-1
*_i32(a,uint32(l0)+64)=y
g=Fn22872(m,f,base.I64_extend_i32_u(k<<2))
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
if g==0{O=ae
goto f
}
aM= *_i32(a,uint32(b)+108)
dL= *_i32(a,uint32(b)+112)
if dL<=aM{goto aB
}
*_i32(a,uint32(b)+108)=aM+1
dO= *_i32(a,uint32(b)+104)
af=dO+aM*20
cq=0
*_i64(a,uint32(af)+1)=cq
dP=9
*_u8(a,uint32(af))=uint8(dP)
*_i64(a,uint32(af)+9)=cq
*_i32(a,uint32(af)+16)=0
aC:l= *_i32(a,uint32(b)+108)
if k!=1{goto d
}
dQ=int32(*_u16(a,uint32(e)+50))
if dQ!=1{goto d
}
dR=int32(*_u8(a,uint32(e)+54))
if dR==0{goto d
}
dS= *_i32(a,uint32(b)+112)
if dS<=l{goto aD
}
*_i32(a,uint32(b)+108)=l+1
dV= *_i32(a,uint32(b)+104)
z=dV+l*20
bG=0
*_i32(a,uint32(z)+16)=bG
*_i32(a,uint32(z)+12)=bG
*_i32(a,uint32(z)+8)=y
*_i32(a,uint32(z)+4)=h
*_i32(a,uint32(z))=52
d:bH=0
o=bH
ag=bH
aE:aO= *_i32(a,uint32(l0))
bI=int32(*_u8(a,uint32(aO)+84))
dW= *_i32(a,uint32(e)+32)
bJ= *_i32(a,uint32(dW+ag))
bK=int32(*_u8(a,uint32(aO)+181))
A=Fn23108(m,aO,bI,bJ,bK)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
if bK!=0{aP=A
goto l
}
if A!=0{goto aF
}
aG:dZ=Fn23414(m,l0,bI,A,bJ)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
aP=dZ
l:aQ= *_i32(a,uint32(b)+108)
d1= *_i32(a,uint32(b)+112)
if d1<=aQ{goto aH
}
*_i32(a,uint32(b)+108)=aQ+1
d4= *_i32(a,uint32(b)+104)
B=d4+aQ*20
bL=0
*_i32(a,uint32(B)+16)=bL
*_i32(a,uint32(B)+12)=bL
*_i32(a,uint32(B)+8)=i
*_i32(a,uint32(B)+4)=o
*_i32(a,uint32(B))=73
aI:aR= *_i32(a,uint32(b)+108)
d5= *_i32(a,uint32(b)+112)
if d5<=aR{goto aJ
}
*_i32(a,uint32(b)+108)=aR+1
d8= *_i32(a,uint32(b)+104)
C=d8+aR*20
*_i32(a,uint32(C)+16)=0
*_i32(a,uint32(C)+12)=c
*_i32(a,uint32(C)+8)=o
*_i32(a,uint32(C)+4)=d
*_i32(a,uint32(C))=96
aK:d9=Fn23478(m,b,53,c,0,o+h,aP,-2)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
*_i32(a,uint32(ag+g))=d9
D= *_i32(a,uint32(b)+108)
if 0<D{goto aL
}
aM:bM=o+1
if k!=bM{o=bM
ag=ag+4
goto aE
}
ed= *_i32(a,uint32(b)+112)
if ed<=D{goto aN
}
*_i32(a,uint32(b)+108)=D+1
eg= *_i32(a,uint32(b)+104)
E=eg+D*20
bN=0
*_i32(a,uint32(E)+16)=bN
*_i32(a,uint32(E)+12)=bN
*_i32(a,uint32(E)+8)=i
*_i32(a,uint32(E)+4)=k
*_i32(a,uint32(E))=73
aO:aS= *_i32(a,uint32(b)+108)
eh= *_i32(a,uint32(b)+112)
if eh<=aS{goto aP
}
*_i32(a,uint32(b)+108)=aS+1
ek= *_i32(a,uint32(b)+104)
ah=ek+aS*20
bP=0
*_i32(a,uint32(ah)+16)=bP
*_i32(a,uint32(ah)+12)=bP
*_i32(a,uint32(ah)+8)=y
*_i64(a,uint32(ah))=9
aQ:el= *_i32(a,uint32(b)+108)
em= *_i32(a,uint32(b))
en=int32(*_u8(a,uint32(em)+87))
if en!=0{goto aR
}
eo= *_i32(a,uint32(b)+104)
bQ=20
bR=eo+l*bQ-bQ
aS: *_i32(a,uint32(bR)+8)=el
bS=1
if k<=bS{goto aT
}
bT=k
aU:F=0
aT=g
aV:ai= *_i32(a,uint32(b)+108)
ep= *_i32(a,uint32(b))
eq=int32(*_u8(a,uint32(ep)+87))
if eq!=0{goto aW
}
er= *_i32(a,uint32(b)+104)
es= *_i32(a,uint32(aT))
bU=er+es*20
aX: *_i32(a,uint32(bU)+8)=ai
bV=F+h
et= *_i32(a,uint32(b)+112)
if et<=ai{goto aY
}
*_i32(a,uint32(b)+108)=ai+1
ew= *_i32(a,uint32(b)+104)
G=ew+ai*20
*_i32(a,uint32(G)+16)=0
*_i32(a,uint32(G)+12)=bV
*_i32(a,uint32(G)+8)=F
*_i32(a,uint32(G)+4)=d
*_i32(a,uint32(G))=96
aZ:bW=F+1
if bT!=bW{F=bW
aT=aT+4
goto aV
}
bX=0
bY=bX-bF
aj= *_i32(a,uint32(b)+12)
ex= *_i32(a,uint32(aj)+64)
ey= *_i32(a,uint32(aj)+68)
if ex+ey<bX{goto a0
}
eA= *_i32(a,uint32(aj)+72)
eB= *_i32(a,uint32(b)+108)
*_i32(a,uint32(eA+bY<<2))=eB
a1:eC= *_i32(a,uint32(f)+356)
if uint32(eC)<=uint32(g){goto m
}
eD= *_i32(a,uint32(f)+348)
if uint32(eD)<=uint32(g){goto a2
}
eF= *_i32(a,uint32(f)+352)
if uint32(g)<uint32(eF){goto m
}
eG= *_i32(a,uint32(f)+336)
*_i32(a,uint32(g))=eG
*_i32(a,uint32(f)+336)=g
n=l
e:Fn23651(m,l0,1,aA,c,2,24583144,0)
a=m.M
eT=m.ExcPending
if eT!=0{goto a
}
bZ= *_i32(a,uint32(b)+112)
p= *_i32(a,uint32(b)+108)
eU= *_i32(a,uint32(f)+496)
if eU!=0{goto a3
}
if bZ<=p{goto a4
}
*_i32(a,uint32(b)+108)=p+1
fi= *_i32(a,uint32(b)+104)
J=fi+p*20
ca=0
*_i32(a,uint32(J)+16)=ca
*_i32(a,uint32(J)+12)=ca
*_i32(a,uint32(J)+8)=n
*_i32(a,uint32(J)+4)=d
*_i32(a,uint32(J))=40
g:fj= *_i32(a,uint32(e)+36)
if fj!=0{goto a5
}
aU=aK
a6:cc=0
Fn23651(m,l0,cc,aA,s,1,24583184,cc)
a=m.M
fo=m.ExcPending
if fo!=0{goto a
}
aq= *_i32(a,uint32(b)+108)
fp= *_i32(a,uint32(b)+112)
if fp<=aq{goto a7
}
*_i32(a,uint32(b)+108)=aq+1
fs= *_i32(a,uint32(b)+104)
K=fs+aq*20
*_i32(a,uint32(K)+16)=0
*_i32(a,uint32(K)+12)=c
*_i32(a,uint32(K)+8)=3
*_i32(a,uint32(K)+4)=r
*_i32(a,uint32(K))=99
aV=aq
a8:ft= *_i32(a,uint32(b))
fu=int32(*_u8(a,uint32(ft)+87))
if fu==0{goto a9
}
ba:aW= *_i32(a,uint32(b)+108)
fy= *_i32(a,uint32(b)+112)
if fy<=aW{goto bb
}
*_i32(a,uint32(b)+108)=aW+1
fB= *_i32(a,uint32(b)+104)
L=fB+aW*20
ce=0
*_i32(a,uint32(L)+16)=ce
*_i32(a,uint32(L)+12)=ce
*_i32(a,uint32(L)+8)=l4
*_i32(a,uint32(L)+4)=l3
*_i32(a,uint32(L))=129
bc:aX= *_i32(a,uint32(b)+108)
fC= *_i32(a,uint32(b)+112)
if fC<=aX{goto bd
}
*_i32(a,uint32(b)+108)=aX+1
fF= *_i32(a,uint32(b)+104)
N=fF+aX*20
*_i32(a,uint32(N)+16)=0
*_i32(a,uint32(N)+12)=l4
*_i32(a,uint32(N)+8)=c
*_i32(a,uint32(N)+4)=l3
*_i32(a,uint32(N))=130
be:aY= *_i32(a,uint32(b)+108)
if 0<aY{goto bf
}
bg:if aU==0{O=ae
goto f
}
fI= *_i32(a,uint32(b))
fJ=int32(*_u8(a,uint32(fI)+87))
if fJ!=0{goto bh
}
fK= *_i32(a,uint32(b)+104)
cf=fK+aU*20
bi: *_i32(a,uint32(cf)+8)=aY
O=ae
f:cg= *_i32(a,uint32(e)+20)
if cg!=0{e=cg
aB=O
goto ab
}
ch=base.B2i32(O&255!=0)
goto G
ac:bm=l2
goto ad
j:bp= *_i32(a,uint32(e))
aC=int32(*_u16(a,uint32(e)+52))
if bn&8==0{X=aC
aD=bp
Y=aC
goto k
}
c2=int32(*_u16(a,uint32(e)+50))
X=aC
aD=bp
Y=c2
goto k
ae:bq=0
c5=Fn23055(m,b,118,bq,W,bq)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
aE=c5
goto af
ag:da= *_i32(a,uint32(b)+104)
if aE<0{goto bj
}
bs=aE
bk:Fn23046(m,b,da+bs*20,aD,0)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
goto ah
bj:db= *_i32(a,uint32(b)+108)
bs=db-1
goto bk
ai: *_i32(a,uint32(l0)+48)=bt
goto aj
ak:df=Fn23055(m,b,114,d,bu,j)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
goto al
am:dk=Fn23055(m,b,73,bv,bk,0)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
goto an
ao:do=Fn23055(m,b,73,X,i,0)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
goto ap
aq:ds=Fn23055(m,b,73,by,bl,0)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
goto ar
as:dx=Fn23055(m,b,100,d,c,bA)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
goto at
au:bC=0
dC=Fn23055(m,b,36,d,bC,bC)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
aK=dC
goto av
aw:bD=0
dG=Fn23055(m,b,73,bD,i,bD)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
goto ax
ay:ae=aB
goto az
aA:dJ= *_i32(a,uint32(b)+108)
n=dJ
goto e
aB:aN=0
dM=Fn23055(m,b,9,aN,aN,aN)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
goto aC
aD:dT=Fn23055(m,b,52,h,y,0)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
goto d
aF:dY= *_i32(a,uint32(A)+12)
if dY!=0{aP=A
goto l
}
goto aG
aH:d2=Fn23055(m,b,73,o,i,0)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
goto aI
aJ:d6=Fn23055(m,b,96,d,o,c)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
goto aK
aL:eb= *_i32(a,uint32(b)+104)
ec=128
*_u16(a,uint32(eb+D*20-18))=uint16(ec)
goto aM
aN:ee=Fn23055(m,b,73,k,i,0)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
goto aO
aP:bO=0
ei=Fn23055(m,b,9,bO,y,bO)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
goto aQ
aR:bR=28167352
goto aS
aT:bT=bS
goto aU
aW:bU=28167352
goto aX
aY:eu=Fn23055(m,b,96,d,F,bV)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
goto aZ
a0:Fn23618(m,aj,b,bY)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
goto a1
m:eH= *_i32(a,uint32(f)+528)
if eH!=0{goto bl
}
eJ= *(*int32)(unsafe.Add(a,_consts[91]))
if eJ!=0{goto bm
}
bn:eR= *(*int32)(unsafe.Add(a,_consts[92]))
m.T0[eR].(func(*base.Module,int32))(m,g)
a=m.M
eS=m.ExcPending
if eS!=0{goto a
}
n=l
goto e
a2:eE= *_i32(a,uint32(f)+344)
*_i32(a,uint32(g))=eE
*_i32(a,uint32(f)+344)=g
n=l
goto e
bl:Fn22852(m,f,g)
a=m.M
eI=m.ExcPending
if eI!=0{goto a
}
n=l
goto e
bm:eK= *(*int32)(unsafe.Add(a,_consts[93]))
eL=m.T0[eK].(func(*base.Module,int32)int32)(m,g)
a=m.M
eM=m.ExcPending
if eM!=0{goto a
}
eN=28166848
eO= *(*int32)(unsafe.Add(a,_consts[94]))
*(*int32)(unsafe.Add(a,_consts[94]))=eO-eL
eP=28166884
eQ= *(*int32)(unsafe.Add(a,_consts[95]))
*(*int32)(unsafe.Add(a,_consts[95]))=eQ-1
goto bn
a3:if bZ<=p{goto bo
}
*_i32(a,uint32(b)+108)=p+1
eX= *_i32(a,uint32(b)+104)
ak=eX+p*20
*_i32(a,uint32(ak)+16)=0
*_i64(a,uint32(ak)+8)=0
*_i32(a,uint32(ak)+4)=c
*_i32(a,uint32(ak))=51
b1=p
bp:al= *_i32(a,uint32(b)+108)
eY= *_i32(a,uint32(b)+112)
if eY<=al{goto bq
}
*_i32(a,uint32(b)+108)=al+1
e1= *_i32(a,uint32(b)+104)
am=e1+al*20
*_i32(a,uint32(am)+16)=0
*_i64(a,uint32(am)+8)=0
*_i32(a,uint32(am)+4)=c
*_i32(a,uint32(am))=16
b3=al
br:an= *_i32(a,uint32(b)+108)
e2= *_i32(a,uint32(b)+112)
if e2<=an{goto bs
}
b4=1
*_i32(a,uint32(b)+108)=an+b4
e5= *_i32(a,uint32(b)+104)
H=e5+an*20
*_i32(a,uint32(H)+16)=b4
*_i32(a,uint32(H)+12)=h
*_i32(a,uint32(H)+8)=0
*_i32(a,uint32(H)+4)=d
*_i32(a,uint32(H))=64792
b5=an
bt:ao= *_i32(a,uint32(b)+108)
e6= *_i32(a,uint32(b))
e7=int32(*_u8(a,uint32(e6)+87))
if e7!=0{goto bu
}
e8= *_i32(a,uint32(b)+104)
b6=e8+b1*20
bv: *_i32(a,uint32(b6)+8)=ao
e9= *_i32(a,uint32(b)+112)
if e9<=ao{goto bw
}
*_i32(a,uint32(b)+108)=ao+1
fc= *_i32(a,uint32(b)+104)
I=fc+ao*20
b7=0
*_i32(a,uint32(I)+16)=b7
*_i32(a,uint32(I)+12)=b7
*_i32(a,uint32(I)+8)=n
*_i32(a,uint32(I)+4)=d
*_i32(a,uint32(I))=40
bx:ap= *_i32(a,uint32(b)+108)
fd= *_i32(a,uint32(b))
fe=int32(*_u8(a,uint32(fd)+87))
if fe!=0{goto by
}
b8= *_i32(a,uint32(b)+104)
b9=20
*_i32(a,uint32(b8+b3*b9)+8)=ap
*_i32(a,uint32(b8+b5*b9)+8)=ap
goto g
bo:b0=0
eV=Fn23055(m,b,51,c,b0,b0)
a=m.M
eW=m.ExcPending
if eW!=0{goto a
}
b1=eV
goto bp
bq:b2=0
eZ=Fn23055(m,b,16,c,b2,b2)
a=m.M
e0=m.ExcPending
if e0!=0{goto a
}
b3=eZ
goto br
bs:e3=Fn23044(m,b,24,d,0,h,1)
a=m.M
e4=m.ExcPending
if e4!=0{goto a
}
b5=e3
goto bt
bu:b6=28167352
goto bv
bw:fa=Fn23055(m,b,40,d,n,0)
a=m.M
fb=m.ExcPending
if fb!=0{goto a
}
goto bx
by:ff=28167360
*(*int32)(unsafe.Add(a,_consts[96]))=ap
*(*int32)(unsafe.Add(a,_consts[96]))=ap
goto g
a4:fg=Fn23055(m,b,40,d,n,0)
a=m.M
fh=m.ExcPending
if fh!=0{goto a
}
goto g
a5:fk= *_i32(a,uint32(b))
fl=int32(*_u8(a,uint32(fk)+87))
if fl!=0{goto bz
}
fm= *_i32(a,uint32(b)+104)
cb=fm+aK*20
bA:fn= *_i32(a,uint32(b)+108)
*_i32(a,uint32(cb)+8)=fn
aU=0
goto a6
bz:cb=28167352
goto bA
a7:fq=Fn23055(m,b,99,r,3,c)
a=m.M
fr=m.ExcPending
if fr!=0{goto a
}
aV=fq
goto a8
a9:fv= *_i32(a,uint32(b)+104)
if aV<0{goto bB
}
cd=aV
bC:Fn23046(m,b,fv+cd*20,9326823,0)
a=m.M
fx=m.ExcPending
if fx!=0{goto a
}
goto ba
bB:fw= *_i32(a,uint32(b)+108)
cd=fw-1
goto bC
bb:fz=Fn23055(m,b,129,l3,l4,0)
a=m.M
fA=m.ExcPending
if fA!=0{goto a
}
goto bc
bd:fD=Fn23055(m,b,130,l3,c,l4)
a=m.M
fE=m.ExcPending
if fE!=0{goto a
}
goto be
bf:fG= *_i32(a,uint32(b)+104)
fH=8
*_u16(a,uint32(fG+aY*20-18))=uint16(fH)
goto bg
bh:cf=28167352
goto bi
H:fM=Fn23055(m,b,100,l5,s,0)
a=m.M
fN=m.ExcPending
if fN!=0{goto a
}
goto I
J:cj=0
fQ=Fn23055(m,b,17,s,cj,cj)
a=m.M
fR=m.ExcPending
if fR!=0{goto a
}
ck=fQ
goto K
L:cl=0
fU=Fn23055(m,b,77,cl,W,cl)
a=m.M
fV=m.ExcPending
if fV!=0{goto a
}
goto M
N:fY=Fn23055(m,b,99,r,3,c)
a=m.M
fZ=m.ExcPending
if fZ!=0{goto a
}
a1=fY
goto O
P:f3= *_i32(a,uint32(b)+104)
if a1<0{goto bD
}
cn=a1
bE:Fn23046(m,b,f3+cn*20,9326823,0)
a=m.M
f5=m.ExcPending
if f5!=0{goto a
}
goto Q
bD:f4= *_i32(a,uint32(b)+108)
cn=f4-1
goto bE
R:f7=Fn23055(m,b,129,l3,l4,0)
a=m.M
f8=m.ExcPending
if f8!=0{goto a
}
goto S
T:gb=Fn23055(m,b,130,l3,c,l4)
a=m.M
gc=m.ExcPending
if gc!=0{goto a
}
goto U
V:ge= *_i32(a,uint32(b)+104)
gf=8
*_u16(a,uint32(ge+a4*20-18))=uint16(gf)
goto W
X:cp=28167352
goto Y
}
func Fn24100(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var cJ,gZ,b,cK,cL,g0,ah,g1,g2,g3,g4,cM,cN,g5,cO,g6 int32
var g7,g8,g9,ha,hb,hc,hd,he,hf,hg,c,hh,hi,hj,aF,hk int32
var hl,hm,cP,hn,ho,cQ,cR,aG,hp,br,hq,hr,hs,ht,hu,hv int32
var hw,cS,hx,cT,aH,cU,bs,hy,cV,hz,bt,hA,hB,hC,hD,hE int32
var bu,cW,hF,hG,bv,cX,hH,Z,U,Q,cY,cZ,d,aI,c0,c1 int32
var c2,r,bw,c3,c4,c5,bx,c6,ai,c7,aJ,c8,by,c9,da,bz int32
var aK,db,dc,dd,de,df,dg,hI,dh,s,hJ,aL,aa,bA,di,V int32
var W,R,e,n,f,dj,bB,dk,dl,dm,t,bC,dn,do,dp,bD int32
var dq,aj,dr,aM,ds,bE,dt,du,bF,aN,dv,dw,dx,dy,dz,dA int32
var hK,dB,u,hL,bG,bH,v,ab,hM,hN,hO,dC,hP,hQ,dD,dE int32
var aO,ak,hR,hS,dF,ac,aP,hT,hU,ad,g,dG,bI,dH,dI,dJ int32
var w,bJ,dK,dL,dM,bK,dN,al,dO,aQ,dP,bL,dQ,dR,bM,aR int32
var dS,dT,dU,dV,dW,dX,hV,dY,x,hW,aS,aT,o,hX,hY,hZ int32
var dZ,h0,h1,aU,h,d0,bN,d1,d2,d3,y,bO,d4,d5,d6,bP int32
var d7,am,d8,aV,d9,bQ,ea,eb,bR,aW,ec,ed,ee,ef,eg,eh int32
var h2,ei,z,h3,h4,aX,aY,ej,bS,i,ek,bT,el,em,h5,h6 int32
var h7,h8,h9,ia,ib,ic,id,ie,en,A,bU,eo,ep,eq,bV,er int32
var an,es,aZ,et,bW,eu,ev,bX,a0,ew,ex,ey,ez,eA,eB,ig int32
var eC,B,ih,a1,S,ii,ij,ik,eD,il,im,a2,in,a3,j,eE int32
var bY,eF,eG,eH,C,bZ,eI,eJ,eK,b0,eL,ao,eM,a4,eN,b1 int32
var eO,eP,b2,a5,eQ,eR,eS,eT,eU,eV,io,eW,D,ip,a6,iq int32
var a7,E,p,ap,X,ae,aq,ir,is,it,eX,iu,iv,b3,eY,iw int32
var b4,ix,eZ,iy,iz,iA,b5,iB,iC,e0,e1,iD,e2,iE,iF,iG int32
var e3,iH,iI,iJ,a8,e4,b6,iK,e5,iL,iM,iN,b7,iO,iP,e6 int32
var e7,iQ,e8,iR,k,e9,b8,fa,fb,fc,F,b9,fd,fe,ff,ca int32
var fg,ar,fh,a9,fi,cb,fj,fk,cc,ba,fl,fm,fn,fo,fp,fq int32
var iS,fr,G,iT,bb,bc,iU,cd,fs,iV,ce,iW,ft,iX,H,I int32
var cf,fu,fv,fw,cg,fx,as,fy,bd,fz,ch,fA,fB,ci,be,fC int32
var fD,fE,fF,fG,fH,iY,fI,J,iZ,i0,i1,i2,fJ,i3,i4,i5 int32
var bf,i6,K,i7,i8,i9,fK,fL,fM,cj,fN,ja,fO,ck,jb,jc int32
var jd,bg,fP,cl,fQ,fR,fS,je,jf,cm,cn,co,fT,fU,jg,at int32
var jh,fV,fW,fX,fY,fZ,f0,ji,jj,f1,jk,jl,jm,jn,jo,f2 int32
var jp,jq,f3,jr,T,js,f4,jt,f5,ju,jv,f6,cp,f7,jw,jx int32
var jy,jz,jA,jB,jC,jD,jE,jF,jG,jH,f8,f9,jI,jJ,cq,jK int32
var bh,ga,jL,jM,jN,jO,gb,gc,af,au,cr,q,jP,bi,jQ,gd int32
var jR,jS,ge,av,gf,jT,jU,jV,jW,jX,jY,jZ,j0,j1,j2,j3 int32
var j4,j5,gg,j6,j7,cs,aw,ax,bj,j8,j9,ka,kb,kc,kd,ke int32
var kf,kg,kh,bk,bl,ki,ag,ay,Y,ct,cu,kj,kk,kl,km,kn int32
var ko,kp,kq,kr,ks,kt,cv,ku,kv,cw,kw,kx,ky,gh,kz,kA int32
var L,N,cx,gi,gj,gk,cy,gl,az,gm,bm,gn,cz,gp,gq,cA int32
var bn,gr,gs,gt,gu,gv,gw,kB,gx,O,gy,gz,kC,l,gA,cB int32
var gB,gC,gD,P,cC,gE,gF,gG,cD,gH,aA,gI,bo,gJ,cE,gK int32
var gL,cF,bp,gM,gN,gO,gP,gQ,kD,gR,kE,bq,kF,kG,kH,kI int32
var kJ,cG,kK,kL,kM,aB,kN,gS int32
var kO,gT,kP,gU,aC,aD,gV,kQ,cH,kR,gW,cI,aE,kS,kT,gX int64
var gY int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_=ha,hc,ht,hF,h9,ib,jC,jE,jZ,j1,kc,ke,kn,kp
cJ=0
gZ=m.G0
b=gZ-176
m.G0=b
base.MemoryFill(m,l5,cJ,int32(104))
*_i32(a,uint32(l5))=l4
cK= *_i32(a,uint32(l0)+72)
if cK==cJ{goto U
}
c=cK
V:hh= *_i32(a,uint32(l0)+44)
if hh!=0{goto n
}
gT=int64(*_i32(a,uint32(l4)))
hi=Fn23021(m,c,0)
a=m.M
hj=m.ExcPending
if hj!=0{goto a
}
if hi!=0{goto D
}
aF= *_i32(a,uint32(c)+100)
hk=int32(*_u8(a,uint32(aF)+17))
if hk&144!=0{goto W
}
hm=4
*_u16(a,uint32(aF)+16)=uint16(hm)
*_i64(a,uint32(aF))=gT
D:cP=1
hn=Fn23021(m,c,cP)
a=m.M
ho=m.ExcPending
if ho!=0{goto a
}
if l1==0{goto s
}
if hn!=0{goto s
}
cQ= *_i32(a,uint32(c)+100)
cR=0
aG=Fn22917(m,cQ+40,l1,base.I64_extend_i32_s(l2),cR,cR)
a=m.M
hp=m.ExcPending
if hp!=0{goto a
}
br= *_i32(a,uint32(c))
hq=int32(*_u8(a,uint32(br)+84))
*_u8(a,uint32(cQ)+58)=uint8(hq)
if aG==0{goto s
}
*_i32(a,uint32(br)+64)=aG
Fn22921(m,br,aG)
a=m.M
hr=m.ExcPending
if hr!=0{goto a
}
hs= *_i32(a,uint32(c))
ht=Fn22912(m,hs,aG)
a=m.M
hu=m.ExcPending
if hu!=0{goto a
}
s:hv=Fn22901(m,c)
a=m.M
hw=m.ExcPending
if hw!=0{goto a
}
if hv==100{goto X
}
aH=1
cU=cP
Y:if c==0{goto Z
}
bs= *_i32(a,uint32(c))
kP= *_i64(a,uint32(c)+136)
if 0<kP{goto aa
}
ab:cV=Fn22911(m,c)
a=m.M
hz=m.ExcPending
if hz!=0{goto a
}
bt=0
*_i32(a,uint32(c)+36)=bt
hA=1
*_u8(a,uint32(c)+151)=uint8(hA)
gU=0
*_i64(a,uint32(c)+40)=gU
hB=65282
*_u16(a,uint32(c)+148)=uint16(hB)
*_i64(a,uint32(c)+28)= -4294967295
*_i64(a,uint32(c)+64)=gU
*_i32(a,uint32(c)+48)=bt
if cV==bt{goto ac
}
ad:hD=Fn22912(m,bs,cV)
a=m.M
hE=m.ExcPending
if hE!=0{goto a
}
bu=hD
E: *_i32(a,uint32(l0)+44)=bu
cW=1
hF=Fn23021(m,c,cW)
a=m.M
hG=m.ExcPending
if hG!=0{goto a
}
bv= *_i32(a,uint32(l4)+4)
if bv<aH{goto ae
}
cX=bv
af: *_i32(a,uint32(l5)+8)=cX-1
Fn24085(m,l0,l5)
a=m.M
hH=m.ExcPending
if hH!=0{goto a
}
Z= *_i32(a,uint32(l5)+12)
if Z==0{goto b
}
U= *_i32(a,uint32(Z)+4)
Q= *_i32(a,uint32(Z))
cY=0
*_i32(a,uint32(b)+164)=cY
cZ= *_i32(a,uint32(Z)+8)
d=Q+cZ
aI=int32(*_u8(a,uint32(d)))
if cY<=base.I32_extend8_s(aI){aL=cW
aa=aI
goto t
}
c0=int32(*_i8(a,uint32(d)+1))
c1=c0&255
if 0<=c0{goto ag
}
c2=int32(*_i8(a,uint32(d)+2))
if 0<=c2{goto ah
}
r=b+168
bw=int32(*_i8(a,uint32(d)))
if 0<=bw{goto ai
}
c3=255
c4=bw&c3
c5=int32(*_i8(a,uint32(d)+1))
bx=c5&c3
if 0<=c5{goto aj
}
c6=int32(*_i8(a,uint32(d)+2))
ai=(c6&127|c4<<14)&2080895
if 0<=c6{goto ak
}
c7=int32(*_i8(a,uint32(d)+3))
aJ=(bx<<14|c7&127)&2080895
if 0<=c7{goto al
}
c8=int32(*_u8(a,uint32(d)+4))
by=c8|ai<<14
c9=base.I32_extend8_s(c8)
if 0<=c9{goto am
}
da=int32(*_i8(a,uint32(d)+5))
bz=da&255|aJ<<14
aK=aJ|ai<<7
if 0<=da{goto an
}
db=int32(*_i8(a,uint32(d)+6))
dc=db&255|by<<14
if 0<=db{goto ao
}
de=int32(*_i8(a,uint32(d)+7))
df=de&255|bz<<14
dg=dc&2080895
if 0<=de{goto ap
}
hI=int32(*_u8(a,uint32(d)+8))
dh=15
*_i64(a,uint32(r))=base.I64_extend_i32_u(df<<8&532709120|(hI|dg<<(uint(dh)%32)))|base.I64_extend_i32_u(int32(uint32(c9)>>3)&dh|aK<<4)<<32
s=9
c:hJ= *_i32(a,uint32(b)+168)
aL=s
aa=hJ&2147483647
t:if uint32(aa)<=uint32(U){goto aq
}
*_i32(a,uint32(l0)+44)=267
iE= *_i32(a,uint32(l5)+8)
iF= *_i32(a,uint32(l5))
iG= *_i32(a,uint32(iF))
e3= *_i32(a,uint32(l0))
iH= *_i32(a,uint32(e3)+12)
*_i32(a,uint32(b)+56)=iH
*_i32(a,uint32(b)+52)=iG
*_i32(a,uint32(b)+48)=iE
Fn24032(m,e3,9593278,b+48)
a=m.M
iI=m.ExcPending
if iI!=0{goto a
}
b:if l3&264==8{goto o
}
jh= *_i32(a,uint32(l0)+44)
if jh!=0{goto o
}
fV= *_i32(a,uint32(l5)+4)
fW=fV|1
*_i32(a,uint32(l5)+4)=fW
fX= *_i32(a,uint32(l5)+12)
if fX==0{goto o
}
fY=l3&2
if fY!=0{goto ar
}
f0=fW
as:if cU|base.B2i32(aH<bv)!=0{goto F
}
ji= *_i32(a,uint32(l5))
jj= *_i32(a,uint32(ji))
f1= *_i32(a,uint32(l5)+40)
jk= *_i32(a,uint32(l5)+8)
if f1==jk{goto at
}
au:jn=Fn24105(m,l0,f0&2,jj,f1)
a=m.M
jo=m.ExcPending
if jo!=0{goto a
}
*_i32(a,uint32(l5)+68)=jn
F:if fY==0{goto o
}
f2= *_i32(a,uint32(l5)+68)
if f2==0{goto G
}
jp= *_i32(a,uint32(l0))
jq= *_i32(a,uint32(jp)+112)
if jq!=4{goto G
}
f3= *_i32(a,uint32(f2)+24)
jr= *_i32(a,uint32(l5))
kR=int64(*_u32(a,uint32(jr)))
gW=base.I64_extend_i32_s(f3)+kR<<37
T=Fn24094(m,l0,gW)
a=m.M
js=m.ExcPending
if js!=0{goto a
}
if T==0{goto m
}
f4= *_i32(a,uint32(T)+4)
if f4<=3{goto av
}
f5= *_i32(a,uint32(T))
ju=int32(*_u8(a,uint32(f5)+2))
jv=int32(*_u8(a,uint32(f5)+3))
f6=ju<<8|jv
*_i32(a,uint32(T)+8)=f6
cp=f6
aw:if base.B2i32(4<=cp)&base.B2i32(cp<=f4)!=0{Y=T
ct=f3
goto H
}
*_i32(a,uint32(l0)+44)=267
f7= *_i32(a,uint32(l0))
jw= *_i32(a,uint32(f7)+12)
*_i32(a,uint32(b)+40)=jw
*_i64(a,uint32(b)+32)=gW
Fn24032(m,f7,9593092,b+32)
a=m.M
jx=m.ExcPending
if jx!=0{goto a
}
jy= *(*int32)(unsafe.Add(a,_consts[91]))
if jy!=0{goto ax
}
ay:jG= *(*int32)(unsafe.Add(a,_consts[92]))
m.T0[jG].(func(*base.Module,int32))(m,T)
a=m.M
jH=m.ExcPending
if jH!=0{goto a
}
m:Fn24095(m,l0,l5)
a=m.M
kF=m.ExcPending
if kF!=0{goto a
}
o:kG=int32(*_u8(a,uint32(l5)+4))
if kG&2!=0{goto az
}
kH= *_i32(a,uint32(l0))
kI= *_i32(a,uint32(kH)+68)
if kI==1{goto aA
}
*_i32(a,uint32(l5)+36)=15708
I:if 255<uint32(l3){goto n
}
kJ= *_i32(a,uint32(l5))
cG= *_i32(a,uint32(kJ)+32)
if cG<=0{goto n
}
kK= *_i32(a,uint32(l0)+44)
if kK!=0{goto n
}
kL=Fn22857(m)
a=m.M
kM=m.ExcPending
if kM!=0{goto a
}
if kL==0{goto aB
}
aC: *_i32(a,uint32(l0)+44)=7
n:m.G0=b+176
return
U:cL=l0+72
g0= *_i32(a,uint32(l0))
kO= *_i64(a,uint32(g0)+8)
*_i64(a,uint32(b)+144)=kO
ah=Fn22877(m,9426415,b+144)
a=m.M
g1=m.ExcPending
if g1!=0{goto a
}
g2= *_i32(a,uint32(l0)+44)
if g2==0{goto aD
}
if ah==0{goto J
}
aE:g6= *(*int32)(unsafe.Add(a,_consts[91]))
if g6!=0{goto aF
}
aG:he= *(*int32)(unsafe.Add(a,_consts[92]))
m.T0[he].(func(*base.Module,int32))(m,ah)
a=m.M
hf=m.ExcPending
if hf!=0{goto a
}
J:hg= *_i32(a,uint32(cL))
c=hg
goto V
a:return
aD:if ah==0{*_i32(a,uint32(l0)+44)=7
goto J
}
g3= *_i32(a,uint32(l0))
g4= *_i32(a,uint32(g3))
cM=0
cN=Fn22900(m,g4,ah,-1,133,cM,cL,cM)
a=m.M
g5=m.ExcPending
if g5!=0{goto a
}
if cN==1{goto aH
}
cO=cN
aI: *_i32(a,uint32(l0)+44)=cO
goto aE
aH:cO=11
goto aI
aF:g7= *(*int32)(unsafe.Add(a,_consts[93]))
g8=m.T0[g7].(func(*base.Module,int32)int32)(m,ah)
a=m.M
g9=m.ExcPending
if g9!=0{goto a
}
ha=28166848
hb= *(*int32)(unsafe.Add(a,_consts[94]))
*(*int32)(unsafe.Add(a,_consts[94]))=hb-g8
hc=28166884
hd= *(*int32)(unsafe.Add(a,_consts[95]))
*(*int32)(unsafe.Add(a,_consts[95]))=hd-1
goto aG
W:Fn22916(m,aF,gT)
a=m.M
hl=m.ExcPending
if hl!=0{goto a
}
goto D
X:cS=Fn22905(m,c,0)
a=m.M
hx=m.ExcPending
if hx!=0{goto a
}
cT=1
aH=cS>>(uint(cT)%32)
cU=base.B2i32(cS&cT==0)
goto Y
Z:bu=0
goto E
aa:Fn22910(m,bs,c)
a=m.M
hy=m.ExcPending
if hy!=0{goto a
}
goto ab
ac:hC=int32(*_u8(a,uint32(bs)+87))
if hC==0{bu=0
goto E
}
goto ad
ae:cX=aH
goto af
ag:aL=2
aa=aI<<7&16256|c1
goto t
ah:aL=3
aa=c1<<7&16256|aI<<14&2080768|c2
goto t
ai: *_i64(a,uint32(r))=base.I64_extend_i32_u(bw)&255
s=1
goto c
aj: *_i64(a,uint32(r))=base.I64_extend_i32_u(c4<<7&16256|bx)
s=2
goto c
ak: *_i64(a,uint32(r))=base.I64_extend_i32_u(ai|bx<<7&16256)
s=3
goto c
al: *_i64(a,uint32(r))=base.I64_extend_i32_u(aJ|ai<<7)
s=4
goto c
am: *_i64(a,uint32(r))=base.I64_extend_i32_u(by|aJ<<7)|base.I64_extend_i32_u(int32(uint32(ai)>>18))<<32
s=5
goto c
an: *_i64(a,uint32(r))=base.I64_extend_i32_u(bz|by<<7&266354560)|base.I64_extend_i32_u(int32(uint32(aK)>>18))<<32
s=6
goto c
ao:dd=7
*_i64(a,uint32(r))=base.I64_extend_i32_u(dc&-266354561|bz<<(uint(dd)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(aK)>>11))<<32
s=dd
goto c
ap: *_i64(a,uint32(r))=base.I64_extend_i32_u(df&-266354561|dg<<7)|base.I64_extend_i32_u(int32(uint32(aK)>>4))<<32
s=8
goto c
u:e4=a8+p
b6= *_i32(a,uint32(l5)+80)
if uint32(e4)<=uint32(b6){goto aJ
}
if b6!=0{goto aK
}
e5=64
aL:aD=base.I64_extend_i32_s(e5)
aM:if uint64(aD)<uint64(base.I64_extend_i32_u(e4)){aD=aD<<1
goto aM
}
iL= *_i32(a,uint32(l5)+72)
iM=Fn22857(m)
a=m.M
iN=m.ExcPending
if iN!=0{goto a
}
if iM!=0{goto K
}
b7=Fn22861(m,iL,aD)
a=m.M
iO=m.ExcPending
if iO!=0{goto a
}
if b7==0{goto K
}
*_i32(a,uint32(l5)+72)=b7
*_u32(a,uint32(l5)+80)=uint32(aD)
iP= *_i32(a,uint32(l5)+76)
e6=b7
e7=iP
aN:if p!=0{goto aO
}
aP:iQ= *_i32(a,uint32(l5)+76)
*_i32(a,uint32(l5)+76)=iQ+p
aQ:if uint32(aq)<=uint32(X){goto aR
}
k=ap+X
e9=int32(*_i8(a,uint32(k)))
b8=e9&255
if 0<=e9{bb=1
bc=b8
goto v
}
fa=int32(*_i8(a,uint32(k)+1))
fb=fa&255
if 0<=fa{goto aS
}
fc=int32(*_i8(a,uint32(k)+2))
if 0<=fc{goto aT
}
F=b+168
b9=int32(*_i8(a,uint32(k)))
if 0<=b9{goto aU
}
fd=255
fe=b9&fd
ff=int32(*_i8(a,uint32(k)+1))
ca=ff&fd
if 0<=ff{goto aV
}
fg=int32(*_i8(a,uint32(k)+2))
ar=(fg&127|fe<<14)&2080895
if 0<=fg{goto aW
}
fh=int32(*_i8(a,uint32(k)+3))
a9=(ca<<14|fh&127)&2080895
if 0<=fh{goto aX
}
fi=int32(*_u8(a,uint32(k)+4))
cb=fi|ar<<14
fj=base.I32_extend8_s(fi)
if 0<=fj{goto aY
}
fk=int32(*_i8(a,uint32(k)+5))
cc=fk&255|a9<<14
ba=a9|ar<<7
if 0<=fk{goto aZ
}
fl=int32(*_i8(a,uint32(k)+6))
fm=fl&255|cb<<14
if 0<=fl{goto a0
}
fo=int32(*_i8(a,uint32(k)+7))
fp=fo&255|cc<<14
fq=fm&2080895
if 0<=fo{goto a1
}
iS=int32(*_u8(a,uint32(k)+8))
fr=15
*_i64(a,uint32(F))=base.I64_extend_i32_u(fp<<8&532709120|(iS|fq<<(uint(fr)%32)))|base.I64_extend_i32_u(int32(uint32(fj)>>3)&fr|ba<<4)<<32
G=9
d:iT= *_i32(a,uint32(b)+168)
bb=G
bc=iT&2147483647
v: *_i32(a,uint32(l5)+52)=bc+a7
iU= *_i32(a,uint32(l5)+12)
cd=iU
fs=bb+X
a2: *_i32(a,uint32(l5)+48)=fs
gV= *_i64(a,uint32(l5)+24)
kQ=int64(*_i32(a,uint32(cd)+8))
if kQ<=gV{goto L
}
ft=cd
cH=gV
a3:iX= *_i32(a,uint32(ft))
H=iX+base.I32_wrap_i64(cH)
I=l5+88
cf=int32(*_i8(a,uint32(H)))
if 0<=cf{goto a4
}
fu=255
fv=cf&fu
fw=int32(*_i8(a,uint32(H)+1))
cg=fw&fu
if 0<=fw{goto a5
}
fx=int32(*_i8(a,uint32(H)+2))
as=(fx&127|fv<<14)&2080895
if 0<=fx{goto a6
}
fy=int32(*_i8(a,uint32(H)+3))
bd=(cg<<14|fy&127)&2080895
if 0<=fy{goto a7
}
fz=int32(*_u8(a,uint32(H)+4))
ch=fz|as<<14
fA=base.I32_extend8_s(fz)
if 0<=fA{goto a8
}
fB=int32(*_i8(a,uint32(H)+5))
ci=fB&255|bd<<14
be=bd|as<<7
if 0<=fB{goto a9
}
fC=int32(*_i8(a,uint32(H)+6))
fD=fC&255|ch<<14
if 0<=fC{goto ba
}
fF=int32(*_i8(a,uint32(H)+7))
fG=fF&255|ci<<14
fH=fD&2080895
if 0<=fF{goto bb
}
iY=int32(*_u8(a,uint32(H)+8))
fI=15
*_i64(a,uint32(I))=base.I64_extend_i32_u(fG<<8&532709120|(iY|fH<<(uint(fI)%32)))|base.I64_extend_i32_u(int32(uint32(fA)>>3)&fI|be<<4)<<32
J=9
e: *_i64(a,uint32(l5)+24)=cH+base.I64_extend_i32_u(J)
M:i5=m.G0
bf=i5-16
m.G0=bf
i6= *_i32(a,uint32(l0)+44)
if i6==0{goto bc
}
bd:m.G0=bf+16
goto b
N: *_i32(a,uint32(l0)+44)=7
iJ= *_i32(a,uint32(l5)+76)
a8=iJ
goto u
aq:bA=l3&8
di=0
V=aa
W=di
R=aa
e=di
n=cZ+aL
p:f=V+Q
dj=int32(*_i8(a,uint32(f)))
bB=dj&255
if 0<=dj{goto be
}
dk=int32(*_i8(a,uint32(f)+1))
dl=dk&255
if 0<=dk{goto bf
}
dm=int32(*_i8(a,uint32(f)+2))
if 0<=dm{goto bg
}
t=b+168
bC=int32(*_i8(a,uint32(f)))
if 0<=bC{goto bh
}
dn=255
do=bC&dn
dp=int32(*_i8(a,uint32(f)+1))
bD=dp&dn
if 0<=dp{goto bi
}
dq=int32(*_i8(a,uint32(f)+2))
aj=(dq&127|do<<14)&2080895
if 0<=dq{goto bj
}
dr=int32(*_i8(a,uint32(f)+3))
aM=(bD<<14|dr&127)&2080895
if 0<=dr{goto bk
}
ds=int32(*_u8(a,uint32(f)+4))
bE=ds|aj<<14
dt=base.I32_extend8_s(ds)
if 0<=dt{goto bl
}
du=int32(*_i8(a,uint32(f)+5))
bF=du&255|aM<<14
aN=aM|aj<<7
if 0<=du{goto bm
}
dv=int32(*_i8(a,uint32(f)+6))
dw=dv&255|bE<<14
if 0<=dv{goto bn
}
dy=int32(*_i8(a,uint32(f)+7))
dz=dy&255|bF<<14
dA=dw&2080895
if 0<=dy{goto bo
}
hK=int32(*_u8(a,uint32(f)+8))
dB=15
*_i64(a,uint32(t))=base.I64_extend_i32_u(dz<<8&532709120|(hK|dA<<(uint(dB)%32)))|base.I64_extend_i32_u(int32(uint32(dt)>>3)&dB|aN<<4)<<32
u=9
f:hL= *_i32(a,uint32(b)+168)
bG=u
bH=hL&2147483647
O:v=bH
ab=bG+V
bp:if uint32(e)<uint32(W){goto P
}
if uint32(U)<uint32(v+ab){goto bq
}
if W!=e{ad=W
goto Q
}
dD=Q+ab
dE=l2-e
if uint32(v)<uint32(dE){goto br
}
aO=dE
bs:if aO==0{goto bt
}
ak=0
bu:hR=int32(*_u8(a,uint32(dD+ak)))
hS=int32(*_u8(a,uint32(ak+(l1+e))))
if hR!=hS{ac=ak
goto R
}
dF=ak+1
if aO!=dF{ak=dF
goto bu
}
ac=aO
R:aP=ac+e
if aP==l2{goto bv
}
if uint32(v)<=uint32(ac){ad=aP
goto Q
}
hT=int32(*_u8(a,uint32(dD+ac)))
hU=int32(*_u8(a,uint32(l1+aP)))
if uint32(hU)<uint32(hT){goto P
}
ad=aP
Q:if uint32(n)<uint32(U){goto bw
}
if bA==0{goto w
}
bx:Fn24085(m,l0,l5)
a=m.M
h4=m.ExcPending
if h4!=0{goto a
}
aX= *_i32(a,uint32(l5)+12)
if aX==0{goto b
}
aY= *_i32(a,uint32(aX)+8)
ej= *_i32(a,uint32(aX)+4)
if ej<=aY{goto bx
}
bS= *_i32(a,uint32(aX))
i=bS+aY
ek=int32(*_i8(a,uint32(i)))
bT=ek&255
if 0<=ek{a1=1
S=bT
goto x
}
el=int32(*_i8(a,uint32(i)+1))
em=el&255
if el<0{goto by
}
a1=2
S=bT<<7&16256|em
x:if base.B2i32(S<aY)&base.B2i32(4<=uint32(S))==0{goto bz
}
a2=b+164
in=m.G0
a3=in-16
m.G0=a3
j=S+bS
eE=int32(*_i8(a,uint32(j)))
bY=eE&255
if 0<=eE{goto bA
}
eF=int32(*_i8(a,uint32(j)+1))
eG=eF&255
if 0<=eF{goto bB
}
eH=int32(*_i8(a,uint32(j)+2))
if 0<=eH{goto bC
}
C=a3+8
bZ=int32(*_i8(a,uint32(j)))
if 0<=bZ{goto bD
}
eI=255
eJ=bZ&eI
eK=int32(*_i8(a,uint32(j)+1))
b0=eK&eI
if 0<=eK{goto bE
}
eL=int32(*_i8(a,uint32(j)+2))
ao=(eL&127|eJ<<14)&2080895
if 0<=eL{goto bF
}
eM=int32(*_i8(a,uint32(j)+3))
a4=(b0<<14|eM&127)&2080895
if 0<=eM{goto bG
}
eN=int32(*_u8(a,uint32(j)+4))
b1=eN|ao<<14
eO=base.I32_extend8_s(eN)
if 0<=eO{goto bH
}
eP=int32(*_i8(a,uint32(j)+5))
b2=eP&255|a4<<14
a5=a4|ao<<7
if 0<=eP{goto bI
}
eQ=int32(*_i8(a,uint32(j)+6))
eR=eQ&255|b1<<14
if 0<=eQ{goto bJ
}
eT=int32(*_i8(a,uint32(j)+7))
eU=eT&255|b2<<14
eV=eR&2080895
if 0<=eT{goto bK
}
io=int32(*_u8(a,uint32(j)+8))
eW=15
*_i64(a,uint32(C))=base.I64_extend_i32_u(eU<<8&532709120|(io|eV<<(uint(eW)%32)))|base.I64_extend_i32_u(int32(uint32(eO)>>3)&eW|a5<<4)<<32
D=9
g:ip= *_i32(a,uint32(a3)+8)
*_i32(a,uint32(a2))=ip&2147483647
a6=D
y:m.G0=a3+16
iq= *_i32(a,uint32(b)+164)
a7=S
E=0
p=iq
ap=bS
X=aY+a1
ae=a6+S
aq=ej
z:if p!=0{goto bL
}
bM: *_i32(a,uint32(l0)+44)=267
ir= *_i32(a,uint32(l5)+8)
is= *_i32(a,uint32(l5))
it= *_i32(a,uint32(is))
eX= *_i32(a,uint32(l0))
iu= *_i32(a,uint32(eX)+12)
*_i32(a,uint32(b)+72)=iu
*_i32(a,uint32(b)+68)=it
*_i32(a,uint32(b)+64)=ir
Fn24032(m,eX,9593278,b- -64)
a=m.M
iv=m.ExcPending
if iv!=0{goto a
}
goto b
by:en=int32(*_i8(a,uint32(i)+2))
if 0<=en{goto bN
}
A=b+168
bU=int32(*_i8(a,uint32(i)))
if 0<=bU{goto bO
}
eo=255
ep=bU&eo
eq=int32(*_i8(a,uint32(i)+1))
bV=eq&eo
if 0<=eq{goto bP
}
er=int32(*_i8(a,uint32(i)+2))
an=(er&127|ep<<14)&2080895
if 0<=er{goto bQ
}
es=int32(*_i8(a,uint32(i)+3))
aZ=(bV<<14|es&127)&2080895
if 0<=es{goto bR
}
et=int32(*_u8(a,uint32(i)+4))
bW=et|an<<14
eu=base.I32_extend8_s(et)
if 0<=eu{goto bS
}
ev=int32(*_i8(a,uint32(i)+5))
bX=ev&255|aZ<<14
a0=aZ|an<<7
if 0<=ev{goto bT
}
ew=int32(*_i8(a,uint32(i)+6))
ex=ew&255|bW<<14
if 0<=ew{goto bU
}
ez=int32(*_i8(a,uint32(i)+7))
eA=ez&255|bX<<14
eB=ex&2080895
if 0<=ez{goto bV
}
ig=int32(*_u8(a,uint32(i)+8))
eC=15
*_i64(a,uint32(A))=base.I64_extend_i32_u(eA<<8&532709120|(ig|eB<<(uint(eC)%32)))|base.I64_extend_i32_u(int32(uint32(eu)>>3)&eC|a0<<4)<<32
B=9
h:ih= *_i32(a,uint32(b)+168)
a1=B
S=ih&2147483647
goto x
w:h5= *(*int32)(unsafe.Add(a,_consts[91]))
if h5!=0{goto bW
}
bX:id= *(*int32)(unsafe.Add(a,_consts[92]))
m.T0[id].(func(*base.Module,int32))(m,Z)
a=m.M
ie=m.ExcPending
if ie!=0{goto a
}
*_i32(a,uint32(l5)+12)=0
goto b
P:if bA!=0{a7=R
E=e
p=v
ap=Q
X=n
ae=ab
aq=U
goto z
}
goto w
be:v=bB
ab=V+1
goto bp
bf:bG=2
bH=bB<<7&16256|dl
goto O
bg:bG=3
bH=dl<<7&16256|bB<<14&2080768|dm
goto O
bh: *_i64(a,uint32(t))=base.I64_extend_i32_u(bC)&255
u=1
goto f
bi: *_i64(a,uint32(t))=base.I64_extend_i32_u(do<<7&16256|bD)
u=2
goto f
bj: *_i64(a,uint32(t))=base.I64_extend_i32_u(aj|bD<<7&16256)
u=3
goto f
bk: *_i64(a,uint32(t))=base.I64_extend_i32_u(aM|aj<<7)
u=4
goto f
bl: *_i64(a,uint32(t))=base.I64_extend_i32_u(bE|aM<<7)|base.I64_extend_i32_u(int32(uint32(aj)>>18))<<32
u=5
goto f
bm: *_i64(a,uint32(t))=base.I64_extend_i32_u(bF|bE<<7&266354560)|base.I64_extend_i32_u(int32(uint32(aN)>>18))<<32
u=6
goto f
bn:dx=7
*_i64(a,uint32(t))=base.I64_extend_i32_u(dw&-266354561|bF<<(uint(dx)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(aN)>>11))<<32
u=dx
goto f
bo: *_i64(a,uint32(t))=base.I64_extend_i32_u(dz&-266354561|dA<<7)|base.I64_extend_i32_u(int32(uint32(aN)>>4))<<32
u=8
goto f
bq: *_i32(a,uint32(l0)+44)=267
hM= *_i32(a,uint32(l5)+8)
hN= *_i32(a,uint32(l5))
hO= *_i32(a,uint32(hN))
dC= *_i32(a,uint32(l0))
hP= *_i32(a,uint32(dC)+12)
*_i32(a,uint32(b)+104)=hP
*_i32(a,uint32(b)+100)=hO
*_i32(a,uint32(b)+96)=hM
Fn24032(m,dC,9593278,b+96)
a=m.M
hQ=m.ExcPending
if hQ!=0{goto a
}
goto b
br:aO=v
goto bs
bt:ac=0
goto R
bv:if bA!=0{a7=R
E=e
p=v
ap=Q
X=n
ae=ab
aq=U
goto z
}
if ac!=v{goto w
}
a7=R
E=e
p=v
ap=Q
X=n
ae=ab
aq=U
goto z
bw:g=Q+n
dG=int32(*_i8(a,uint32(g)))
bI=dG&255
if 0<=dG{aS=1
aT=bI
goto A
}
dH=int32(*_i8(a,uint32(g)+1))
dI=dH&255
if 0<=dH{goto bY
}
dJ=int32(*_i8(a,uint32(g)+2))
if 0<=dJ{goto bZ
}
w=b+168
bJ=int32(*_i8(a,uint32(g)))
if 0<=bJ{goto b0
}
dK=255
dL=bJ&dK
dM=int32(*_i8(a,uint32(g)+1))
bK=dM&dK
if 0<=dM{goto b1
}
dN=int32(*_i8(a,uint32(g)+2))
al=(dN&127|dL<<14)&2080895
if 0<=dN{goto b2
}
dO=int32(*_i8(a,uint32(g)+3))
aQ=(bK<<14|dO&127)&2080895
if 0<=dO{goto b3
}
dP=int32(*_u8(a,uint32(g)+4))
bL=dP|al<<14
dQ=base.I32_extend8_s(dP)
if 0<=dQ{goto b4
}
dR=int32(*_i8(a,uint32(g)+5))
bM=dR&255|aQ<<14
aR=aQ|al<<7
if 0<=dR{goto b5
}
dS=int32(*_i8(a,uint32(g)+6))
dT=dS&255|bL<<14
if 0<=dS{goto b6
}
dV=int32(*_i8(a,uint32(g)+7))
dW=dV&255|bM<<14
dX=dT&2080895
if 0<=dV{goto b7
}
hV=int32(*_u8(a,uint32(g)+8))
dY=15
*_i64(a,uint32(w))=base.I64_extend_i32_u(dW<<8&532709120|(hV|dX<<(uint(dY)%32)))|base.I64_extend_i32_u(int32(uint32(dQ)>>3)&dY|aR<<4)<<32
x=9
i:hW= *_i32(a,uint32(b)+168)
aS=x
aT=hW&2147483647
A:o=aT+R
if uint32(U)<=uint32(o){goto b8
}
aU=aS+n
h=o+Q
d0=int32(*_i8(a,uint32(h)))
bN=d0&255
if 0<=d0{V=o+1
W=ad
R=o
e=bN
n=aU
goto p
}
d1=int32(*_i8(a,uint32(h)+1))
d2=d1&255
if 0<=d1{goto b9
}
d3=int32(*_i8(a,uint32(h)+2))
if 0<=d3{goto ca
}
y=b+168
bO=int32(*_i8(a,uint32(h)))
if 0<=bO{goto cb
}
d4=255
d5=bO&d4
d6=int32(*_i8(a,uint32(h)+1))
bP=d6&d4
if 0<=d6{goto cc
}
d7=int32(*_i8(a,uint32(h)+2))
am=(d7&127|d5<<14)&2080895
if 0<=d7{goto cd
}
d8=int32(*_i8(a,uint32(h)+3))
aV=(bP<<14|d8&127)&2080895
if 0<=d8{goto ce
}
d9=int32(*_u8(a,uint32(h)+4))
bQ=d9|am<<14
ea=base.I32_extend8_s(d9)
if 0<=ea{goto cf
}
eb=int32(*_i8(a,uint32(h)+5))
bR=eb&255|aV<<14
aW=aV|am<<7
if 0<=eb{goto cg
}
ec=int32(*_i8(a,uint32(h)+6))
ed=ec&255|bQ<<14
if 0<=ec{goto ch
}
ef=int32(*_i8(a,uint32(h)+7))
eg=ef&255|bR<<14
eh=ed&2080895
if 0<=ef{goto ci
}
h2=int32(*_u8(a,uint32(h)+8))
ei=15
*_i64(a,uint32(y))=base.I64_extend_i32_u(eg<<8&532709120|(h2|eh<<(uint(ei)%32)))|base.I64_extend_i32_u(int32(uint32(ea)>>3)&ei|aW<<4)<<32
z=9
j:h3= *_i32(a,uint32(b)+168)
V=z+o
W=ad
R=o
e=h3&2147483647
n=aU
goto p
bY:aS=2
aT=bI<<7&16256|dI
goto A
bZ:aS=3
aT=dI<<7&16256|bI<<14&2080768|dJ
goto A
b0: *_i64(a,uint32(w))=base.I64_extend_i32_u(bJ)&255
x=1
goto i
b1: *_i64(a,uint32(w))=base.I64_extend_i32_u(dL<<7&16256|bK)
x=2
goto i
b2: *_i64(a,uint32(w))=base.I64_extend_i32_u(al|bK<<7&16256)
x=3
goto i
b3: *_i64(a,uint32(w))=base.I64_extend_i32_u(aQ|al<<7)
x=4
goto i
b4: *_i64(a,uint32(w))=base.I64_extend_i32_u(bL|aQ<<7)|base.I64_extend_i32_u(int32(uint32(al)>>18))<<32
x=5
goto i
b5: *_i64(a,uint32(w))=base.I64_extend_i32_u(bM|bL<<7&266354560)|base.I64_extend_i32_u(int32(uint32(aR)>>18))<<32
x=6
goto i
b6:dU=7
*_i64(a,uint32(w))=base.I64_extend_i32_u(dT&-266354561|bM<<(uint(dU)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(aR)>>11))<<32
x=dU
goto i
b7: *_i64(a,uint32(w))=base.I64_extend_i32_u(dW&-266354561|dX<<7)|base.I64_extend_i32_u(int32(uint32(aR)>>4))<<32
x=8
goto i
b8: *_i32(a,uint32(l0)+44)=267
hX= *_i32(a,uint32(l5)+8)
hY= *_i32(a,uint32(l5))
hZ= *_i32(a,uint32(hY))
dZ= *_i32(a,uint32(l0))
h0= *_i32(a,uint32(dZ)+12)
*_i32(a,uint32(b)+120)=h0
*_i32(a,uint32(b)+116)=hZ
*_i32(a,uint32(b)+112)=hX
Fn24032(m,dZ,9593278,b+112)
a=m.M
h1=m.ExcPending
if h1!=0{goto a
}
goto b
b9:V=o+2
W=ad
R=o
e=bN<<7&16256|d2
n=aU
goto p
ca:V=o+3
W=ad
R=o
e=d2<<7&16256|bN<<14&2080768|d3
n=aU
goto p
cb: *_i64(a,uint32(y))=base.I64_extend_i32_u(bO)&255
z=1
goto j
cc: *_i64(a,uint32(y))=base.I64_extend_i32_u(d5<<7&16256|bP)
z=2
goto j
cd: *_i64(a,uint32(y))=base.I64_extend_i32_u(am|bP<<7&16256)
z=3
goto j
ce: *_i64(a,uint32(y))=base.I64_extend_i32_u(aV|am<<7)
z=4
goto j
cf: *_i64(a,uint32(y))=base.I64_extend_i32_u(bQ|aV<<7)|base.I64_extend_i32_u(int32(uint32(am)>>18))<<32
z=5
goto j
cg: *_i64(a,uint32(y))=base.I64_extend_i32_u(bR|bQ<<7&266354560)|base.I64_extend_i32_u(int32(uint32(aW)>>18))<<32
z=6
goto j
ch:ee=7
*_i64(a,uint32(y))=base.I64_extend_i32_u(ed&-266354561|bR<<(uint(ee)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(aW)>>11))<<32
z=ee
goto j
ci: *_i64(a,uint32(y))=base.I64_extend_i32_u(eg&-266354561|eh<<7)|base.I64_extend_i32_u(int32(uint32(aW)>>4))<<32
z=8
goto j
bW:h6= *(*int32)(unsafe.Add(a,_consts[93]))
h7=m.T0[h6].(func(*base.Module,int32)int32)(m,Z)
a=m.M
h8=m.ExcPending
if h8!=0{goto a
}
h9=28166848
ia= *(*int32)(unsafe.Add(a,_consts[94]))
*(*int32)(unsafe.Add(a,_consts[94]))=ia-h7
ib=28166884
ic= *(*int32)(unsafe.Add(a,_consts[95]))
*(*int32)(unsafe.Add(a,_consts[95]))=ic-1
goto bX
bN:a1=3
S=em<<7&16256|bT<<14&2080768|en
goto x
bO: *_i64(a,uint32(A))=base.I64_extend_i32_u(bU)&255
B=1
goto h
bP: *_i64(a,uint32(A))=base.I64_extend_i32_u(ep<<7&16256|bV)
B=2
goto h
bQ: *_i64(a,uint32(A))=base.I64_extend_i32_u(an|bV<<7&16256)
B=3
goto h
bR: *_i64(a,uint32(A))=base.I64_extend_i32_u(aZ|an<<7)
B=4
goto h
bS: *_i64(a,uint32(A))=base.I64_extend_i32_u(bW|aZ<<7)|base.I64_extend_i32_u(int32(uint32(an)>>18))<<32
B=5
goto h
bT: *_i64(a,uint32(A))=base.I64_extend_i32_u(bX|bW<<7&266354560)|base.I64_extend_i32_u(int32(uint32(a0)>>18))<<32
B=6
goto h
bU:ey=7
*_i64(a,uint32(A))=base.I64_extend_i32_u(ex&-266354561|bX<<(uint(ey)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(a0)>>11))<<32
B=ey
goto h
bV: *_i64(a,uint32(A))=base.I64_extend_i32_u(eA&-266354561|eB<<7)|base.I64_extend_i32_u(int32(uint32(a0)>>4))<<32
B=8
goto h
bz: *_i32(a,uint32(l0)+44)=267
ii= *_i32(a,uint32(l5)+8)
ij= *_i32(a,uint32(l5))
ik= *_i32(a,uint32(ij))
eD= *_i32(a,uint32(l0))
il= *_i32(a,uint32(eD)+12)
*_i32(a,uint32(b)+136)=il
*_i32(a,uint32(b)+132)=ik
*_i32(a,uint32(b)+128)=ii
Fn24032(m,eD,9593278,b+128)
a=m.M
im=m.ExcPending
if im!=0{goto a
}
goto b
bA: *_i32(a,uint32(a2))=bY
a6=1
goto y
bB: *_i32(a,uint32(a2))=bY<<7&16256|eG
a6=2
goto y
bC: *_i32(a,uint32(a2))=eG<<7&16256|bY<<14&2080768|eH
a6=3
goto y
bD: *_i64(a,uint32(C))=base.I64_extend_i32_u(bZ)&255
D=1
goto g
bE: *_i64(a,uint32(C))=base.I64_extend_i32_u(eJ<<7&16256|b0)
D=2
goto g
bF: *_i64(a,uint32(C))=base.I64_extend_i32_u(ao|b0<<7&16256)
D=3
goto g
bG: *_i64(a,uint32(C))=base.I64_extend_i32_u(a4|ao<<7)
D=4
goto g
bH: *_i64(a,uint32(C))=base.I64_extend_i32_u(b1|a4<<7)|base.I64_extend_i32_u(int32(uint32(ao)>>18))<<32
D=5
goto g
bI: *_i64(a,uint32(C))=base.I64_extend_i32_u(b2|b1<<7&266354560)|base.I64_extend_i32_u(int32(uint32(a5)>>18))<<32
D=6
goto g
bJ:eS=7
*_i64(a,uint32(C))=base.I64_extend_i32_u(eR&-266354561|b2<<(uint(eS)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(a5)>>11))<<32
D=eS
goto g
bK: *_i64(a,uint32(C))=base.I64_extend_i32_u(eU&-266354561|eV<<7)|base.I64_extend_i32_u(int32(uint32(a5)>>4))<<32
D=8
goto g
cj:b3=0
*_i32(a,uint32(l5)+76)=b3
eY=p+ae
*_i32(a,uint32(l5)+44)=eY
iw= *_i32(a,uint32(l5)+8)
*_i32(a,uint32(l5)+40)=iw
*_i64(a,uint32(l5)+24)=base.I64_extend_i32_u(eY)
if E==b3{a8=b3
goto u
}
b4= *_i32(a,uint32(l5)+80)
if uint32(E)<=uint32(b4){goto ck
}
if b4!=0{goto cl
}
eZ=64
cm:aC=base.I64_extend_i32_u(eZ)
cn:if uint64(aC)<uint64(base.I64_extend_i32_u(E)){aC=aC<<1
goto cn
}
iy= *_i32(a,uint32(l5)+72)
iz=Fn22857(m)
a=m.M
iA=m.ExcPending
if iA!=0{goto a
}
if iz!=0{goto N
}
b5=Fn22861(m,iy,aC)
a=m.M
iB=m.ExcPending
if iB!=0{goto a
}
if b5==0{goto N
}
*_i32(a,uint32(l5)+72)=b5
*_u32(a,uint32(l5)+80)=uint32(aC)
iC= *_i32(a,uint32(l5)+76)
e0=b5
e1=iC
co:if E!=0{goto cp
}
cq:iD= *_i32(a,uint32(l5)+76)
e2=iD+E
*_i32(a,uint32(l5)+76)=e2
a8=e2
goto u
bL:if uint64(base.I64_extend_i32_u(ae)+base.I64_extend_i32_u(p))<=uint64(base.I64_extend_i32_u(aq)){goto cj
}
goto bM
ck:ix= *_i32(a,uint32(l5)+72)
e0=ix
e1=0
goto co
cl:eZ=b4
goto cm
cp:base.MemoryCopy(m,e1+e0,l1,E)
goto cq
K: *_i32(a,uint32(l0)+44)=7
goto aQ
aJ:iK= *_i32(a,uint32(l5)+72)
e6=iK
e7=a8
goto aN
aK:e5=b6
goto aL
aO:base.MemoryCopy(m,e6+e7,ap+ae,p)
goto aP
aR:e8= *_i32(a,uint32(l5)+12)
iR= *_i32(a,uint32(e8)+4)
*_i32(a,uint32(l5)+52)=iR+1
cd=e8
fs=X
goto a2
aS:bb=2
bc=b8<<7&16256|fb
goto v
aT:bb=3
bc=fb<<7&16256|b8<<14&2080768|fc
goto v
aU: *_i64(a,uint32(F))=base.I64_extend_i32_u(b9)&255
G=1
goto d
aV: *_i64(a,uint32(F))=base.I64_extend_i32_u(fe<<7&16256|ca)
G=2
goto d
aW: *_i64(a,uint32(F))=base.I64_extend_i32_u(ar|ca<<7&16256)
G=3
goto d
aX: *_i64(a,uint32(F))=base.I64_extend_i32_u(a9|ar<<7)
G=4
goto d
aY: *_i64(a,uint32(F))=base.I64_extend_i32_u(cb|a9<<7)|base.I64_extend_i32_u(int32(uint32(ar)>>18))<<32
G=5
goto d
aZ: *_i64(a,uint32(F))=base.I64_extend_i32_u(cc|cb<<7&266354560)|base.I64_extend_i32_u(int32(uint32(ba)>>18))<<32
G=6
goto d
a0:fn=7
*_i64(a,uint32(F))=base.I64_extend_i32_u(fm&-266354561|cc<<(uint(fn)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(ba)>>11))<<32
G=fn
goto d
a1: *_i64(a,uint32(F))=base.I64_extend_i32_u(fp&-266354561|fq<<7)|base.I64_extend_i32_u(int32(uint32(ba)>>4))<<32
G=8
goto d
cr:iZ= *_i32(a,uint32(l0)+44)
if iZ!=0{goto M
}
*_i32(a,uint32(l0)+44)=267
i0= *_i32(a,uint32(l5)+8)
i1= *_i32(a,uint32(l5))
i2= *_i32(a,uint32(i1))
fJ= *_i32(a,uint32(l0))
i3= *_i32(a,uint32(fJ)+12)
*_i32(a,uint32(b)+88)=i3
*_i32(a,uint32(b)+84)=i2
*_i32(a,uint32(b)+80)=i0
Fn24032(m,fJ,9593278,b+80)
a=m.M
i4=m.ExcPending
if i4!=0{goto a
}
goto M
L:Fn24085(m,l0,l5)
a=m.M
iV=m.ExcPending
if iV!=0{goto a
}
ce= *_i32(a,uint32(l5)+12)
if ce==0{goto cr
}
iW= *_i32(a,uint32(ce)+8)
if iW<=4{goto L
}
ft=ce
cH=4
goto a3
a4: *_i64(a,uint32(I))=base.I64_extend_i32_u(cf)&255
J=1
goto e
a5: *_i64(a,uint32(I))=base.I64_extend_i32_u(fv<<7&16256|cg)
J=2
goto e
a6: *_i64(a,uint32(I))=base.I64_extend_i32_u(as|cg<<7&16256)
J=3
goto e
a7: *_i64(a,uint32(I))=base.I64_extend_i32_u(bd|as<<7)
J=4
goto e
a8: *_i64(a,uint32(I))=base.I64_extend_i32_u(ch|bd<<7)|base.I64_extend_i32_u(int32(uint32(as)>>18))<<32
J=5
goto e
a9: *_i64(a,uint32(I))=base.I64_extend_i32_u(ci|ch<<7&266354560)|base.I64_extend_i32_u(int32(uint32(be)>>18))<<32
J=6
goto e
ba:fE=7
*_i64(a,uint32(I))=base.I64_extend_i32_u(fD&-266354561|ci<<(uint(fE)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(be)>>11))<<32
J=fE
goto e
bb: *_i64(a,uint32(I))=base.I64_extend_i32_u(fG&-266354561|fH<<7)|base.I64_extend_i32_u(int32(uint32(be)>>4))<<32
J=8
goto e
bc:K= *_i32(a,uint32(l5)+24)
i7= *_i32(a,uint32(l0))
i8= *_i32(a,uint32(i7)+68)
if i8==1{goto cs
}
jc= *_i32(a,uint32(l5)+12)
jd= *_i32(a,uint32(jc))
bg=jd+K
fP=int32(*_i8(a,uint32(bg)))
cl=fP&255
if 0<=fP{goto ct
}
fQ=int32(*_i8(a,uint32(bg)+1))
fR=fQ&255
if 0<=fQ{goto cu
}
fS=int32(*_i8(a,uint32(bg)+2))
if 0<=fS{goto cv
}
je=Fn24086(m,bg,bf+8)
a=m.M
jf= *_i32(a,uint32(bf)+8)
cm=je
cn=jf&2147483647
S:co=cn
fT=cm+K
cw:fU=1
*_i32(a,uint32(l5)+96)=int32(uint32(co)>>(uint(fU)%32))
jg=co&fU
*_u8(a,uint32(l5)+100)=uint8(jg)
at=fT
q: *_i64(a,uint32(l5)+24)=base.I64_extend_i32_s(at)
goto bd
cs:i9=0
*_u8(a,uint32(l5)+100)=uint8(i9)
*_i32(a,uint32(l5)+96)=1
fK= *_i32(a,uint32(l5)+52)
fL= *_i32(a,uint32(l5)+12)
fM= *_i32(a,uint32(fL)+8)
if fK<fM{goto cx
}
cj=fM
cy:if cj<=K{goto cz
}
fN= *_i32(a,uint32(fL))
ja=int32(*_u8(a,uint32(fN+K)))
if ja!=0{goto cA
}
fO=1
*_u8(a,uint32(l5)+100)=uint8(fO)
ck=K+fO
if cj<=ck{goto T
}
jb=int32(*_u8(a,uint32(ck+fN)))
if jb!=0{goto T
}
*_i32(a,uint32(l5)+96)=1
at=K+2
goto q
cx:cj=fK
goto cy
cz:at=K
goto q
cA:at=K
goto q
T: *_i32(a,uint32(l5)+96)=0
at=ck
goto q
ct:co=cl
fT=K+1
goto cw
cu:cm=2
cn=cl<<7&16256|fR
goto S
cv:cm=3
cn=fR<<7&16256|cl<<14&2080768|fS
goto S
ar:fZ=fV|3
*_i32(a,uint32(l5)+4)=fZ
f0=fZ
goto as
at:jl= *_i32(a,uint32(l5)+52)
jm= *_i32(a,uint32(fX)+8)
if jl<jm{goto F
}
goto au
H:cu= *_i32(a,uint32(l5)+12)
if cu!=0{goto cB
}
cC: *_i32(a,uint32(l5)+8)=ct
*_i32(a,uint32(l5)+12)=Y
kt= *_i32(a,uint32(l0)+44)
if kt!=0{goto m
}
cv= *_i32(a,uint32(Y))
ku=int32(*_u8(a,uint32(cv)))
kv=int32(*_u8(a,uint32(cv)+1))
cw=ku<<8|kv
kw= *_i32(a,uint32(Y)+8)
if kw<cw{goto cD
}
L=cw+cv
N=l5+88
cx=int32(*_i8(a,uint32(L)))
if 0<=cx{goto cE
}
gi=255
gj=cx&gi
gk=int32(*_i8(a,uint32(L)+1))
cy=gk&gi
if 0<=gk{goto cF
}
gl=int32(*_i8(a,uint32(L)+2))
az=(gl&127|gj<<14)&2080895
if 0<=gl{goto cG
}
gm=int32(*_i8(a,uint32(L)+3))
bm=(cy<<14|gm&127)&2080895
if 0<=gm{goto cH
}
gn=int32(*_u8(a,uint32(L)+4))
cz=gn|az<<14
gp=base.I32_extend8_s(gn)
if 0<=gp{goto cI
}
gq=int32(*_i8(a,uint32(L)+5))
cA=gq&255|bm<<14
bn=bm|az<<7
if 0<=gq{goto cJ
}
gr=int32(*_i8(a,uint32(L)+6))
gs=gr&255|cz<<14
if 0<=gr{goto cK
}
gu=int32(*_i8(a,uint32(L)+7))
gv=gu&255|cA<<14
gw=gs&2080895
if 0<=gu{goto cL
}
kB=int32(*_u8(a,uint32(L)+8))
gx=15
*_i64(a,uint32(N))=base.I64_extend_i32_u(gv<<8&532709120|(kB|gw<<(uint(gx)%32)))|base.I64_extend_i32_u(int32(uint32(gp)>>3)&gx|bn<<4)<<32
O=9
k: *_i64(a,uint32(l5)+24)=base.I64_extend_i32_u(O+cw)
gy= *_i32(a,uint32(Y)+8)
gz= *_i32(a,uint32(Y)+4)
if gz<=gy{goto cM
}
kC= *_i32(a,uint32(Y))
l=kC+gy
gA=int32(*_i8(a,uint32(l)))
cB=gA&255
if 0<=gA{bq=cB
goto B
}
gB=int32(*_i8(a,uint32(l)+1))
gC=gB&255
if 0<=gB{goto cN
}
gD=int32(*_i8(a,uint32(l)+2))
if 0<=gD{goto cO
}
P=b+168
cC=int32(*_i8(a,uint32(l)))
if 0<=cC{goto cP
}
gE=255
gF=cC&gE
gG=int32(*_i8(a,uint32(l)+1))
cD=gG&gE
if 0<=gG{goto cQ
}
gH=int32(*_i8(a,uint32(l)+2))
aA=(gH&127|gF<<14)&2080895
if 0<=gH{goto cR
}
gI=int32(*_i8(a,uint32(l)+3))
bo=(cD<<14|gI&127)&2080895
if 0<=gI{goto cS
}
gJ=int32(*_u8(a,uint32(l)+4))
cE=gJ|aA<<14
gK=base.I32_extend8_s(gJ)
if 0<=gK{goto cT
}
gL=int32(*_i8(a,uint32(l)+5))
cF=gL&255|bo<<14
bp=bo|aA<<7
if 0<=gL{goto cU
}
gM=int32(*_i8(a,uint32(l)+6))
gN=gM&255|cE<<14
if 0<=gM{goto cV
}
gO=int32(*_i8(a,uint32(l)+7))
gP=gO&255|cF<<14
gQ=gN&2080895
if 0<=gO{goto cW
}
kD=int32(*_u8(a,uint32(l)+8))
gR=15
*_i64(a,uint32(P))=base.I64_extend_i32_u(gP<<8&532709120|(kD|gQ<<(uint(gR)%32)))|base.I64_extend_i32_u(int32(uint32(gK)>>3)&gR|bp<<4)<<32
l:kE= *_i32(a,uint32(b)+168)
bq=kE&2147483647
B: *_i32(a,uint32(l5)+52)=bq
goto m
G:f8= *_i32(a,uint32(l5)+12)
f9= *_i32(a,uint32(l5)+8)
jI= *_i32(a,uint32(l5)+40)
if f9==jI{goto cX
}
cq=4
cY:jK= *_i32(a,uint32(f8))
bh=cq
cZ:ga=bh+1
jL=int32(*_i8(a,uint32(bh+jK)))
if 0<=jL{goto c0
}
if bh<cq+8{bh=ga
goto cZ
}
c0: *_i64(a,uint32(l5)+24)=base.I64_extend_i32_s(ga)
jM= *_i32(a,uint32(l5)+52)
jN= *_i32(a,uint32(f8)+8)
if jM<jN{goto m
}
jO= *_i32(a,uint32(l0)+44)
if jO!=0{goto m
}
gb= *_i32(a,uint32(l5))
gc=0
af=gc
au=gc
cI=base.I64_extend_i32_s(f9)
c1:cr=base.I32_wrap_i64(cI)+1
aE=cI+1
c2:kS=int64(*_i32(a,uint32(gb)+8))
if kS<=aE-1{goto c3
}
kT=int64(*_u32(a,uint32(gb)))
gX=aE+kT<<37
q=Fn24094(m,l0,gX)
a=m.M
jP=m.ExcPending
if jP!=0{goto a
}
if q==0{goto c4
}
bi= *_i32(a,uint32(q)+4)
if bi<=3{goto c5
}
gd= *_i32(a,uint32(q))
jR=int32(*_u8(a,uint32(gd)+2))
jS=int32(*_u8(a,uint32(gd)+3))
ge=jR<<8|jS
*_i32(a,uint32(q)+8)=ge
av=ge
c6:if base.B2i32(av<=bi)&base.B2i32(4<=av)!=0{goto c7
}
*_i32(a,uint32(l0)+44)=267
gf= *_i32(a,uint32(l0))
jT= *_i32(a,uint32(gf)+12)
*_i32(a,uint32(b)+24)=jT
*_i64(a,uint32(b)+16)=gX
Fn24032(m,gf,9593092,b+16)
a=m.M
jU=m.ExcPending
if jU!=0{goto a
}
jV= *(*int32)(unsafe.Add(a,_consts[91]))
if jV!=0{goto c8
}
c9:j3= *(*int32)(unsafe.Add(a,_consts[92]))
m.T0[j3].(func(*base.Module,int32))(m,q)
a=m.M
j4=m.ExcPending
if j4!=0{goto a
}
j5= *_i32(a,uint32(l0)+44)
if j5==0{cr=cr+1
aE=aE+1
goto c2
}
ag=af
ay=au
r:if ag==0{goto m
}
Y=ag
ct=ay
goto H
av:jt= *_i32(a,uint32(T)+8)
cp=jt
goto aw
ax:jz= *(*int32)(unsafe.Add(a,_consts[93]))
jA=m.T0[jz].(func(*base.Module,int32)int32)(m,T)
a=m.M
jB=m.ExcPending
if jB!=0{goto a
}
jC=28166848
jD= *(*int32)(unsafe.Add(a,_consts[94]))
*(*int32)(unsafe.Add(a,_consts[94]))=jD-jA
jE=28166884
jF= *(*int32)(unsafe.Add(a,_consts[95]))
*(*int32)(unsafe.Add(a,_consts[95]))=jF-1
goto ay
cX:jJ= *_i32(a,uint32(l5)+44)
cq=jJ
goto cY
C:ki= *_i32(a,uint32(l0)+44)
if ki==0{af=bk
au=bl
cI=aE
goto c1
}
ag=bk
ay=bl
goto r
c7:gg= *_i32(a,uint32(q))
j6=int32(*_u8(a,uint32(gg)+1))
j7=int32(*_u8(a,uint32(gg)))
cs=j6|j7
if cs!=0{goto da
}
aw=af
db:if cs!=0{goto dc
}
ax=au
dd:if cs!=0{goto de
}
bj=q
df:if bj!=0{goto dg
}
if av<bi{ag=aw
ay=ax
goto r
}
bk=aw
bl=ax
goto C
c3:ag=af
ay=au
goto r
c4:bk=af
bl=au
goto C
c5:jQ= *_i32(a,uint32(q)+8)
av=jQ
goto c6
c8:jW= *(*int32)(unsafe.Add(a,_consts[93]))
jX=m.T0[jW].(func(*base.Module,int32)int32)(m,q)
a=m.M
jY=m.ExcPending
if jY!=0{goto a
}
jZ=28166848
j0= *(*int32)(unsafe.Add(a,_consts[94]))
*(*int32)(unsafe.Add(a,_consts[94]))=j0-jX
j1=28166884
j2= *(*int32)(unsafe.Add(a,_consts[95]))
*(*int32)(unsafe.Add(a,_consts[95]))=j2-1
goto c9
da:aw=q
goto db
dc:ax=cr
goto dd
de:bj=af
goto df
dg:j8= *(*int32)(unsafe.Add(a,_consts[91]))
if j8!=0{goto dh
}
di:kg= *(*int32)(unsafe.Add(a,_consts[92]))
m.T0[kg].(func(*base.Module,int32))(m,bj)
a=m.M
kh=m.ExcPending
if kh!=0{goto a
}
if bi<=av{bk=aw
bl=ax
goto C
}
ag=aw
ay=ax
goto r
dh:j9= *(*int32)(unsafe.Add(a,_consts[93]))
ka=m.T0[j9].(func(*base.Module,int32)int32)(m,bj)
a=m.M
kb=m.ExcPending
if kb!=0{goto a
}
kc=28166848
kd= *(*int32)(unsafe.Add(a,_consts[94]))
*(*int32)(unsafe.Add(a,_consts[94]))=kd-ka
ke=28166884
kf= *(*int32)(unsafe.Add(a,_consts[95]))
*(*int32)(unsafe.Add(a,_consts[95]))=kf-1
goto di
cB:kj= *(*int32)(unsafe.Add(a,_consts[91]))
if kj!=0{goto dj
}
dk:kr= *(*int32)(unsafe.Add(a,_consts[92]))
m.T0[kr].(func(*base.Module,int32))(m,cu)
a=m.M
ks=m.ExcPending
if ks!=0{goto a
}
goto cC
dj:kk= *(*int32)(unsafe.Add(a,_consts[93]))
kl=m.T0[kk].(func(*base.Module,int32)int32)(m,cu)
a=m.M
km=m.ExcPending
if km!=0{goto a
}
kn=28166848
ko= *(*int32)(unsafe.Add(a,_consts[94]))
*(*int32)(unsafe.Add(a,_consts[94]))=ko-kl
kp=28166884
kq= *(*int32)(unsafe.Add(a,_consts[95]))
*(*int32)(unsafe.Add(a,_consts[95]))=kq-1
goto dk
cD: *_i32(a,uint32(l0)+44)=267
kx= *_i32(a,uint32(l5))
ky= *_i32(a,uint32(kx))
gh= *_i32(a,uint32(l0))
kz= *_i32(a,uint32(gh)+12)
*_i32(a,uint32(b)+8)=kz
*_i32(a,uint32(b)+4)=ky
*_i32(a,uint32(b))=ct
Fn24032(m,gh,9593278,b)
a=m.M
kA=m.ExcPending
if kA!=0{goto a
}
goto o
cE: *_i64(a,uint32(N))=base.I64_extend_i32_u(cx)&255
O=1
goto k
cF: *_i64(a,uint32(N))=base.I64_extend_i32_u(gj<<7&16256|cy)
O=2
goto k
cG: *_i64(a,uint32(N))=base.I64_extend_i32_u(az|cy<<7&16256)
O=3
goto k
cH: *_i64(a,uint32(N))=base.I64_extend_i32_u(bm|az<<7)
O=4
goto k
cI: *_i64(a,uint32(N))=base.I64_extend_i32_u(cz|bm<<7)|base.I64_extend_i32_u(int32(uint32(az)>>18))<<32
O=5
goto k
cJ: *_i64(a,uint32(N))=base.I64_extend_i32_u(cA|cz<<7&266354560)|base.I64_extend_i32_u(int32(uint32(bn)>>18))<<32
O=6
goto k
cK:gt=7
*_i64(a,uint32(N))=base.I64_extend_i32_u(gs&-266354561|cA<<(uint(gt)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(bn)>>11))<<32
O=gt
goto k
cL: *_i64(a,uint32(N))=base.I64_extend_i32_u(gv&-266354561|gw<<7)|base.I64_extend_i32_u(int32(uint32(bn)>>4))<<32
O=8
goto k
cM: *_i32(a,uint32(l5)+52)=gz+1
goto m
cN:bq=cB<<7&16256|gC
goto B
cO:bq=gC<<7&16256|cB<<14&2080768|gD
goto B
cP: *_i64(a,uint32(P))=base.I64_extend_i32_u(cC)&255
goto l
cQ: *_i64(a,uint32(P))=base.I64_extend_i32_u(gF<<7&16256|cD)
goto l
cR: *_i64(a,uint32(P))=base.I64_extend_i32_u(aA|cD<<7&16256)
goto l
cS: *_i64(a,uint32(P))=base.I64_extend_i32_u(bo|aA<<7)
goto l
cT: *_i64(a,uint32(P))=base.I64_extend_i32_u(cE|bo<<7)|base.I64_extend_i32_u(int32(uint32(aA)>>18))<<32
goto l
cU: *_i64(a,uint32(P))=base.I64_extend_i32_u(cF|cE<<7&266354560)|base.I64_extend_i32_u(int32(uint32(bp)>>18))<<32
goto l
cV: *_i64(a,uint32(P))=base.I64_extend_i32_u(gN&-266354561|cF<<7&266354560)|base.I64_extend_i32_u(int32(uint32(bp)>>11))<<32
goto l
cW: *_i64(a,uint32(P))=base.I64_extend_i32_u(gP&-266354561|gQ<<7)|base.I64_extend_i32_u(int32(uint32(bp)>>4))<<32
goto l
az: *_i32(a,uint32(l5)+36)=15706
goto I
aA: *_i32(a,uint32(l5)+36)=15707
goto I
dl:gS=base.I32_wrap_i64(gY)
if gS!=0{goto dm
}
dn: *_i32(a,uint32(aB))=1
*_i32(a,uint32(aB)+4)=cG
*_i32(a,uint32(l5)+32)=aB
goto n
aB:gY=base.I64_extend_i32_u(cG+1)<<2+8
aB=Fn22859(m,gY)
a=m.M
kN=m.ExcPending
if kN!=0{goto a
}
if aB!=0{goto dl
}
goto aC
dm:base.MemoryFill(m,aB,int32(0),gS)
goto dn
}
func Fn24723(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var ao,ek,el,em,b,ap,be,B,bf,H,p,d,n,aq,bg,f int32
var en,bh,ar,bi,as,bj,bk,bl,bm,bn,bo,bp,S,bq,br,at int32
var bs,bt,bu,bv,eo,bw,bx,by,bz,au,av,bA,T,i,l,ep int32
var eq,er,es,bB,bC,bD,bE,bF,bG,aw,o,bH,bI,bJ,ax,v int32
var et,ay,eu,bK,ev,U,az,bL,bM,ew,ex,aA,bN,bO,bP,C int32
var bQ,I,bR,aB,bS,bT,bU,aC,e,q,r,ey,bV,ez,s,eA int32
var D,eB,eC,E,J,u,bW,eD,eE,eF,bX,aD,V,bY,bZ,aE int32
var b0,eG,eH,b1,b2,K,b3,W,aF,b4,b5,eI,eJ,aG,b6,b7 int32
var b8,aH,b9,eK,eL,aI,ca,eM,eN,eO,cb,eP,eQ,aJ,cc,cd int32
var ce,aK,cf,eR,eS,cg,ch,L,eT,eU,N,eV,eW,eX,eY,eZ int32
var e0,e1,e2,aL,aM,ci,e3,e4,aN,cj,e5,e6,X,e7,Y,e8 int32
var Z,aO,e9,O,ck,cl,aP,cm,fa,aa,ab,cn,ac,ad,co,P int32
var aQ,cp,aR,F,cq,cr,cs,fb,fc,ae,fd,aS,fe,ct,cu,cv int32
var cw,aT,ff,fg,cx,cy,aU,cz,aV,fh,fi,cA,cB,cC,cD,fj int32
var fk,fl,cE,fm,fn,fo,fp,fq,fr,cF,fs,cG,aW,af,ag,Q int32
var cH,g,c,w,x,ah,ft,fu,fv,fw,fx,aX,cI,cJ,cK,cL int32
var cM,cN,cO,cP,ai,cQ,cR,aY,cS,cT,cU,cV,fy,cW,fz,cX int32
var cY,cZ,c0,c1,c2,aj,c3,c4,aZ,c5,c6,c7,ak,a0,c8,fA int32
var fB,fC,fD,fE,fF,fG,c9,da,db,dc,dd,de,al,df,dg,a1 int32
var dh,fH,fI,di,dj,dk,dl,dm,dn,do,am,dp,dq,a2,dr,ds int32
var dt,du,fJ,dv,fK,dw,a3,a4,a5,fL,fM,dx,dy,dz,dA,dB int32
var dC,dD,dE,dF,dG,dH,dI,dJ,dK,dL,dM,h,j,k,fN,y int32
var dN,fO,dO,fP,fQ,dP,dQ,an,R,fR,z,dR,fS,dS,fT,fU int32
var dT,dU,a6,a7,A,fV,dV,fW,fX,G,dW,t int32
var dX,dY,a8,dZ,fY,d0,d1,fZ,f0,f1,f2,f3,f4,f5,f6,f7 int64
var f8,f9,ga,gb,d2,gc,d3,a9,d4,gd,d5,d6,d7,ba,d8,ge int64
var d9,ea,bb,eb,gf,ec,ed,bc,ee,gg,ef,eg int64
var gh,gi,bd,eh,ei,ej float64
_=ff
ao=0
ek=m.G0
el=m.G4
if ek-el<65536{goto A
}
em=m.G0
b=em-5552
m.G0=b
*_i32(a,uint32(b)+uint32(_consts[97]))=0
dX=0
*_i64(a,uint32(b)+56)=dX
*_i64(a,uint32(b)+48)=dX
ap=l2
be=ao
B= -1
bf=ao
H=ao
B:p=ap
d=ap
n=be
aq=bf
j:bg=int32(*_u8(a,uint32(p)))
if bg!=37{goto C
}
f=p+1
en=int32(*_u8(a,uint32(p)+1))
if en==37{goto D
}
as=1
bj= -1
if aq==as{goto E
}
*_i32(a,uint32(b)+36)=f
bk=b+36
dY=0
*_i64(a,uint32(b)+uint32(_consts[98]))=dY
bl=8
bm= *_i32(a,uint32(bk))
bn=int32(*_u8(a,uint32(bm)))
if uint32((bn-58)&255)<246{at=bl
goto m
}
bo=int32(*_u8(a,uint32(bn)+uint32(_consts[99])))
if bo==0{at=bl
goto m
}
bp=bo
S=bm+1
a8=dY
F:dZ=base.I64_extend_i32_u(bp)&15
fY=base.I64_div_s(128-dZ,int64(10))
if fY<a8{goto G
}
d0=a8*10+dZ
bq=int32(*_u8(a,uint32(S)))
if uint32((bq-58)&255)<246{goto H
}
br=int32(*_u8(a,uint32(bq)+uint32(_consts[99])))
if br!=0{bp=br
S=S+1
a8=d0
goto F
}
H: *_i32(a,uint32(bk))=S
*_i64(a,uint32(b)+uint32(_consts[98]))=d0
at=0
m:bs=at
I:if bs!=0{goto n
}
bt=36
bu=b+bt
bv= *_i32(a,uint32(bu))
eo=int32(*_u8(a,uint32(bv)))
if eo==bt{goto J
}
bw=5
K:if bw!=0{goto n
}
d1= *_i64(a,uint32(b)+uint32(_consts[98]))
if d1!=0{goto L
}
n:cG=f
M:if aq==2{goto a
}
aW=cG
af=as
ag=0
Q=bj
o:cH=0
g=aW
c=0
w=cH
x=cH
e:ah=g+1
*_i32(a,uint32(b)+uint32(_consts[100]))=ah
ft=int32(*_u8(a,uint32(g)))
switch ft-32{case 0:goto N
default:case 3:goto O
case 10:goto P
case 11:goto Q
case 13:goto R
case 14:goto S
case 16:goto T
case 17,18,19,20,21,22,23,24,25:c9=c
goto p
case 44:goto U
case 47:goto V
case 72:goto W
case 76:goto X
case 81:goto Y
case 90:goto Z
}
fM=int32(*_u8(a,uint32(g)))
switch fM-69{case 0:goto aa
case 1:goto ab
case 2:goto ac
default:p=g
aq=af
goto j
case 14:goto ad
case 19:goto ae
case 30:goto af
case 31,36:goto ag
case 32:goto ah
case 33:goto ai
case 34:goto aj
case 41:goto ak
case 42:goto al
case 43:goto am
case 46:goto an
case 48:goto ao
case 51:goto ap
}
A:base.Wasm_trap_unreachable()
for{}
f:m.G0=b+5552
return t
aq:t=0
goto f
a:goto aq
c:if h&16384!=0{goto ar
}
dQ=w
an=B
R=H
as:if h&65536!=0{goto at
}
dU=x
a6=an
a7=R
au:if Q<0{goto av
}
A=Q
aw:if 127<A{goto a
}
*_i32(a,uint32(b+384+A<<4))=j
fV=base.I32_div_s(A,int32(8))
dV=b+48+fV
fW=int32(*_u8(a,uint32(dV)))
fX=int32(int64(fW)|int64(int32(1)<<(uint(A&7)%32)))
*_u8(a,uint32(dV))=uint8(fX)
if 127<n{goto a
}
G=b+2432+n*24
*_i32(a,uint32(G)+8)=h
*_i32(a,uint32(G)+12)=A
*_i32(a,uint32(G)+20)=k
*_i32(a,uint32(G)+16)=d
*_i32(a,uint32(G)+4)=dU
*_i32(a,uint32(G))=dQ
if a6<A{goto ax
}
dW=a6
ay:ap=ah
be=n+1
B=dW
bf=af
H=a7+int32(uint32(Q)>>31)
goto B
am:h=c
j=1
k=d^ -1+f
goto c
ak:h=c
j=2
k=d^ -1+f
goto c
an:h=c
j=0
k=d^ -1+f
goto c
ac:if c&128!=0{goto az
}
dM=9
aA:h=c|528384
j=dM
k=d^ -1+f
goto c
aj:if c&128!=0{goto aB
}
dL=9
aC:h=c|524288
j=dL
k=d^ -1+f
goto c
aa:if c&128!=0{goto aD
}
dK=9
aE:h=c|266240
j=dK
k=d^ -1+f
goto c
ah:if c&128!=0{goto aF
}
dJ=9
aG:h=c|262144
j=dJ
k=d^ -1+f
goto c
ab:if c&128!=0{goto aH
}
dI=9
aI:h=c|4096
j=dI
k=d^ -1+f
goto c
ai:if c&128!=0{goto aJ
}
dH=9
aK:h=c
j=dH
k=d^ -1+f
goto c
af:h=c|131072
j=3
k=d^ -1+f
goto c
ae:if c&32!=0{goto aL
}
dF=6
aM:if c&64!=0{goto aN
}
dG=dF
aO:h=c|6656
j=dG
k=d^ -1+f
goto c
ap:if c&32!=0{goto aP
}
dD=6
aQ:if c&64!=0{goto aR
}
dE=dD
aS:h=c|2560
j=dE
k=d^ -1+f
goto c
al:if c&32!=0{goto aT
}
dB=6
aU:if c&64!=0{goto aV
}
dC=dB
aW:h=c|1536
j=dC
k=d^ -1+f
goto c
ao:if c&32!=0{goto aX
}
dz=6
aY:if c&64!=0{goto aZ
}
dA=dz
a0:h=c|512
j=dA
k=d^ -1+f
goto c
ag:dx=d^ -1+f
if c&64!=0{h=c
j=5
k=dx
goto c
}
if c&32!=0{goto a1
}
dy=3
a2:h=c
j=dy
k=dx
goto c
ad:h=c|8
j=0
k=d^ -1+f
goto c
a3:if p!=d{goto a4
}
av=n
a5:bA=0
if bA<=B{goto a6
}
a7:if av<=0{goto a8
}
bI=1
bJ=b+5520
ax=0
a9:v=b+2432+ax*24
et= *_i32(a,uint32(v)+12)
ay= *_i32(a,uint32(v)+20)
if ay==0{goto ba
}
bK= *_i32(a,uint32(b)+uint32(_consts[97]))
ev= *_i32(a,uint32(v)+16)
U=bK
az=ev
bL=ay
bb:bM=int32(*_u8(a,uint32(az)))
if bM==0{bO=U
goto bc
}
ew=m.T0[l1].(func(*base.Module,int32,int32)int32)(m,bM,l0)
a=m.M
ex=m.ExcPending
if ex!=0{goto b
}
if ew!=0{t=U
goto f
}
aA=1
bN=bL-aA
if bN!=0{U=U+aA
az=az+aA
bL=bN
goto bb
}
bO=ay+bK
bc: *_i32(a,uint32(b)+uint32(_consts[97]))=bO
bP= *_i32(a,uint32(v)+8)
if bP&1048576!=0{goto d
}
C=bP
bd: *_i32(a,uint32(b)+44)=C
bQ= *_i32(a,uint32(v))
if C&16384!=0{goto be
}
bU=C
aC=bQ
bf: *_i32(a,uint32(b)+36)=aC
e=bU
q=aC
bg:r=b+384+et<<4
if e&65536!=0{goto bh
}
if e&32768==0{s= -1
goto q
}
ez= *_i32(a,uint32(v)+4)
s=ez
q: *_i32(a,uint32(b)+40)=s
eA= *_i32(a,uint32(r))
switch eA{case 0:goto bi
case 1:goto bj
case 2:goto bk
case 3,4,5:goto bl
case 6,7,8:goto bm
case 9,10:goto bn
default:}
d:cF=ax+1
if cF!=av{ax=cF
goto a9
}
g:fs= *_i32(a,uint32(b)+uint32(_consts[97]))
t=fs
goto f
C:if bg==0{goto a3
}
p=p+1
goto j
D:bh=d^ -1+f
if bh!=0{goto bo
}
bi=n
bp:p=p+2
d=f
n=bi
goto j
bo:if 127<n{goto a
}
ar=b+2432+n*24
*_i32(a,uint32(ar)+20)=bh
*_i32(a,uint32(ar)+16)=d
*_i64(a,uint32(ar)+8)=1048576
bi=n+1
goto bp
E:aW=f
af=as
ag=0
Q=bj
goto o
L:bx= *_i32(a,uint32(b)+36)
by=base.I32_wrap_i64(d1)
if by<=0{cG=bx
goto M
}
bz=1
aW=bx
af=2
ag=bz
Q=by-bz
goto o
G:bs=7
goto I
J: *_i32(a,uint32(bu))=bv+1
bw=0
goto K
a4:if 127<n{goto a
}
au=b+2432+n*24
*_i32(a,uint32(au)+20)=p-d
*_i32(a,uint32(au)+16)=d
*_i64(a,uint32(au)+8)=1048576
av=n+1
goto a5
a6:T=bA
i=l3
l=b+384
bq:ep=int32(*_u8(a,uint32(b+48+int32(uint32(T)>>3))))
if int32(uint32(ep)>>(uint(T&7)%32))&1==0{goto a
}
eq= *_i32(a,uint32(l))
switch eq{case 0:goto br
case 1,2:goto bs
case 3,11,12:goto bt
case 4:goto bu
case 5:goto bv
case 6:goto bw
case 7:goto bx
case 8:goto by
case 9:goto bz
case 10:goto bA
default:o=i
}
h:bH=T+1
if B+1!=bH{T=bH
i=o
l=l+16
goto bq
}
goto a7
bA:aw=(i+15)& -16
f5= *_i64(a,uint32(aw))
f6= *_i64(a,uint32(aw)+8)
gi=Fn38030(m,f5,f6)
a=m.M
*_f64(a,uint32(l+8))=gi
o=aw+16
goto h
bz:bF=8
bG=(i+7)& -8
gh= *_f64(a,uint32(bG))
*_f64(a,uint32(l+bF))=gh
o=bG+bF
goto h
bt:f4=int64(*_i32(a,uint32(i)))
*_i64(a,uint32(l+8))=f4
o=i+4
goto h
bw:f3=int64(*_u32(a,uint32(i)))
*_i64(a,uint32(l+8))=f3
o=i+4
goto h
bu:f2=int64(*_i32(a,uint32(i)))
*_i64(a,uint32(l+8))=f2
o=i+4
goto h
bx:f1=int64(*_u32(a,uint32(i)))
*_i64(a,uint32(l+8))=f1
o=i+4
goto h
bv:bD=8
bE=(i+7)& -8
f0= *_i64(a,uint32(bE))
*_i64(a,uint32(l+bD))=f0
o=bE+bD
goto h
by:bB=8
bC=(i+7)& -8
fZ= *_i64(a,uint32(bC))
*_i64(a,uint32(l+bB))=fZ
o=bC+bB
goto h
bs:es= *_i32(a,uint32(i))
*_i32(a,uint32(l+8))=es
o=i+4
goto h
br:er= *_i32(a,uint32(i))
*_i32(a,uint32(l+8))=er
o=i+4
goto h
a8:t=0
goto f
ba:eu= *_i32(a,uint32(v)+8)
C=eu
goto bd
b:return 0
be:I= *_i32(a,uint32(b+384+bQ<<4)+8)
*_i32(a,uint32(b)+36)=I
if 0<=I{e=C
q=I
goto bg
}
bR=C&-261|4
*_i32(a,uint32(b)+44)=bR
aB=0
bS=aB-I
if base.B2i32(bS<aB)^base.B2i32(aB<I)!=0{goto bB
}
bT=bS
bC:bU=bR
aC=bT
goto bf
bB:bT=2147483647
goto bC
bh:ey= *_i32(a,uint32(v)+4)
bV= *_i32(a,uint32(b+384+ey<<4)+8)
s=bV|bV>>31
goto q
bm: *_i32(a,uint32(b)+44)=e|512
gc= *_i64(a,uint32(r)+8)
fq=Fn24724(m,l0,l1,b+36,gc,0,b+48,b+5512)
a=m.M
fr=m.ExcPending
if fr!=0{goto b
}
if fq!=0{goto g
}
goto d
bl:d2= *_i64(a,uint32(r)+8)
fo=Fn24724(m,l0,l1,b+36,d2,d2,b+48,b+5512)
a=m.M
fp=m.ExcPending
if fp!=0{goto b
}
if fo==0{goto d
}
goto g
bk:if e&64!=0{goto bD
}
if e&32!=0{goto bE
}
cE= *_i32(a,uint32(b)+uint32(_consts[97]))
if e&16==0{goto bF
}
fn= *_i32(a,uint32(r)+8)
*_u16(a,uint32(fn))=uint16(cE)
goto d
bn:bd= *_f64(a,uint32(r)+8)
f7= *(*int64)(unsafe.Add(a,_consts[101]))
*_i64(a,uint32(b)+uint32(_consts[102]))=f7
f8= *(*int64)(unsafe.Add(a,_consts[103]))
*_i64(a,uint32(b)+uint32(_consts[104]))=f8
f9= *(*int64)(unsafe.Add(a,_consts[105]))
*_i64(a,uint32(b)+uint32(_consts[106]))=f9
ga= *(*int64)(unsafe.Add(a,_consts[107]))
*_i64(a,uint32(b)+uint32(_consts[98]))=ga
e5=Fn37997(m,b+5520)
a=m.M
if e&4!=0{goto bG
}
X=bJ|bI
bH:if e&2!=0{goto bI
}
Y=X
bJ:if e&1!=0{goto bK
}
Z=Y
bL:aO=32-e5
if e&8!=0{goto bM
}
O=Z
bN:ck=0
*_u8(a,uint32(O))=uint8(ck)
if ck<=q{goto bO
}
aa=q
ab=O
cn=aO
bP:if 0<=s{goto bQ
}
ae=ab
bR:if e&32!=0{goto bS
}
aS=ae
bT:fe=0
*_u8(a,uint32(aS)+1)=uint8(fe)
if e&4096!=0{goto bU
}
ct=101
bV:if e&262144!=0{aT=ct
goto r
}
cu=e&4096
if cu!=0{goto bW
}
cv=103
bX:if e&524288!=0{aT=cv
goto r
}
if cu!=0{goto bY
}
cw=102
bZ:aT=cw
r: *_u8(a,uint32(aS))=uint8(aT)
*_f64(a,uint32(b))=bd
ff=Fn37958(m,b+48,326,b+5520,b)
a=m.M
fg=m.ExcPending
if fg!=0{goto b
}
cx= *_i32(a,uint32(b)+uint32(_consts[97]))
cy=int32(*_u8(a,uint32(b)+48))
if cy!=0{goto b0
}
cD=cx
b1: *_i32(a,uint32(b)+uint32(_consts[97]))=cD
goto d
bj:cb= *_i32(a,uint32(r)+8)
if cb!=0{goto b2
}
aJ=q-5
cc=e&4
if cc==0{L=aJ
goto s
}
cd=6
if q<cd{L=q-cd
goto s
}
ce= *_i32(a,uint32(b)+uint32(_consts[97]))
aK=ce
cf=aJ
b3:eR=m.T0[l1].(func(*base.Module,int32,int32)int32)(m,32,l0)
a=m.M
eS=m.ExcPending
if eS!=0{goto b
}
if eR!=0{t=aK
goto f
}
cg=1
ch=cf-cg
if 0<ch{aK=aK+cg
cf=ch
goto b3
}
*_i32(a,uint32(b)+uint32(_consts[97]))=aJ+ce
L= -1
s:eT=m.T0[l1].(func(*base.Module,int32,int32)int32)(m,40,l0)
a=m.M
eU=m.ExcPending
if eU!=0{goto b
}
if eT!=0{goto g
}
N= *_i32(a,uint32(b)+uint32(_consts[97]))
*_i32(a,uint32(b)+uint32(_consts[97]))=N+1
eV=m.T0[l1].(func(*base.Module,int32,int32)int32)(m,110,l0)
a=m.M
eW=m.ExcPending
if eW!=0{goto b
}
if eV!=0{goto g
}
*_i32(a,uint32(b)+uint32(_consts[97]))=N+2
eX=m.T0[l1].(func(*base.Module,int32,int32)int32)(m,105,l0)
a=m.M
eY=m.ExcPending
if eY!=0{goto b
}
if eX!=0{goto g
}
*_i32(a,uint32(b)+uint32(_consts[97]))=N+3
eZ=m.T0[l1].(func(*base.Module,int32,int32)int32)(m,108,l0)
a=m.M
e0=m.ExcPending
if e0!=0{goto b
}
if eZ!=0{goto g
}
*_i32(a,uint32(b)+uint32(_consts[97]))=N+4
e1=m.T0[l1].(func(*base.Module,int32,int32)int32)(m,41,l0)
a=m.M
e2=m.ExcPending
if e2!=0{goto b
}
if e1!=0{goto g
}
aL=N+5
*_i32(a,uint32(b)+uint32(_consts[97]))=aL
if cc!=0{goto d
}
if L<=0{goto d
}
aM=aL
ci=L+1
b4:e3=m.T0[l1].(func(*base.Module,int32,int32)int32)(m,32,l0)
a=m.M
e4=m.ExcPending
if e4!=0{goto b
}
if e3!=0{t=aM
goto f
}
aN=1
cj=ci-aN
if aN<cj{aM=aM+aN
ci=cj
goto b4
}
*_i32(a,uint32(b)+uint32(_consts[97]))=aL+L
goto d
bi:D= *_i32(a,uint32(r)+8)
if D==0{goto b5
}
if s!= -1{E=e
J=D
u=s
goto i
}
eB=int32(*_u8(a,uint32(D)))
if eB==0{goto b6
}
eC=Fn37997(m,D)
a=m.M
E=e
J=D
u=eC
i:bW=E&8
if bW!=0{goto b7
}
b8:bX=2147483647
if uint32(bX)<=uint32(u){goto b9
}
aD=u
ca:V=q-aD
bY=E&4
if bY!=0{K=V
goto t
}
if V<=0{K=V-1
goto t
}
bZ= *_i32(a,uint32(b)+uint32(_consts[97]))
aE=bZ
b0=V
cb:eG=m.T0[l1].(func(*base.Module,int32,int32)int32)(m,32,l0)
a=m.M
eH=m.ExcPending
if eH!=0{goto b
}
if eG!=0{t=aE
goto f
}
b1=1
b2=b0-b1
if 0<b2{aE=aE+b1
b0=b2
goto cb
}
*_i32(a,uint32(b)+uint32(_consts[97]))=q+bZ-aD
K= -1
t:if u!=0{goto cc
}
cd:if bY==0{goto u
}
if K<=0{goto u
}
b8= *_i32(a,uint32(b)+uint32(_consts[97]))
aH=b8
b9=K+1
ce:eK=m.T0[l1].(func(*base.Module,int32,int32)int32)(m,32,l0)
a=m.M
eL=m.ExcPending
if eL!=0{goto b
}
if eK!=0{t=aH
goto f
}
aI=1
ca=b9-aI
if aI<ca{aH=aH+aI
b9=ca
goto ce
}
*_i32(a,uint32(b)+uint32(_consts[97]))=K+b8
u:if bW==0{goto d
}
eM=m.T0[l1].(func(*base.Module,int32,int32)int32)(m,34,l0)
a=m.M
eN=m.ExcPending
if eN!=0{goto b
}
if eM!=0{goto g
}
eO= *_i32(a,uint32(b)+uint32(_consts[97]))
*_i32(a,uint32(b)+uint32(_consts[97]))=eO+1
goto d
b5:if s== -1{goto cf
}
if!(5<=s){E=e
J=9844351
u=0
goto i
}
cf:E=e& -9
J=9526393
u=5
goto i
b6:E=e
J=D
u=0
goto i
b7:eD=m.T0[l1].(func(*base.Module,int32,int32)int32)(m,34,l0)
a=m.M
eE=m.ExcPending
if eE!=0{goto b
}
if eD!=0{goto g
}
eF= *_i32(a,uint32(b)+uint32(_consts[97]))
*_i32(a,uint32(b)+uint32(_consts[97]))=eF+1
goto b8
b9:aD=bX
goto ca
cc:b3= *_i32(a,uint32(b)+uint32(_consts[97]))
W=b3
aF=J
b4=u
cg:b5=int32(*_u8(a,uint32(aF)))
if b5==0{b7=W
goto ch
}
eI=m.T0[l1].(func(*base.Module,int32,int32)int32)(m,b5,l0)
a=m.M
eJ=m.ExcPending
if eJ!=0{goto b
}
if eI!=0{t=W
goto f
}
aG=1
b6=b4-aG
if b6!=0{W=W+aG
aF=aF+aG
b4=b6
goto cg
}
b7=u+b3
ch: *_i32(a,uint32(b)+uint32(_consts[97]))=b7
goto cd
b2: *_i32(a,uint32(b)+44)=e|2056
eP=Fn24724(m,l0,l1,b+36,base.I64_extend_i32_u(cb),0,b+48,b+5512)
a=m.M
eQ=m.ExcPending
if eQ!=0{goto b
}
if eP==0{goto d
}
goto g
bG:e6=45
*_u8(a,uint32(b)+uint32(_consts[108]))=uint8(e6)
X=bJ|2
goto bH
bI:e7=43
*_u8(a,uint32(X))=uint8(e7)
Y=X+1
goto bJ
bK:e8=32
*_u8(a,uint32(Y))=uint8(e8)
Z=Y+1
goto bL
bM:e9=35
*_u8(a,uint32(Z))=uint8(e9)
O=Z+1
goto bN
bO:cl=325
if uint32(cl)<=uint32(q){goto ci
}
aP=q
cj: *_i32(a,uint32(b)+32)=aP
cm=Fn24725(m,O,aO,9106399,b+32)
a=m.M
fa=m.ExcPending
if fa!=0{goto b
}
aa=aP
ab=O+cm
cn=aO-cm
goto bP
ci:aP=cl
goto cj
bQ:ac=325
if uint32(ac)<uint32(s){goto ck
}
ad=s
cl:if aa<ad{goto cm
}
co=ac-aa
cn:if aa<=0{goto co
}
P=co
cp:if P==0{goto cq
}
if base.F64_ge(bd,float64(10))==0{goto cr
}
aQ=P
eh=bd
cs:cp=1
aR=aQ-cp
if aQ==cp{F=aR
goto k
}
ei=float64(10)
ej=base.F64_div(eh,ei)
if base.F64_ge(ej,ei)!=0{aQ=aR
eh=ej
goto cs
}
F=aR
k:cq=1
if F<=cq{goto ct
}
cr=F
cu:if F<ad{goto cv
}
cs=ad
cw: *_i32(a,uint32(b)+16)=cs
fb=Fn24725(m,ab,cn,9095430,b+16)
a=m.M
fc=m.ExcPending
if fc!=0{goto b
}
ae=fb+ab
goto bR
ck:ad=324
goto cl
cm:co=ac
goto cn
co:P=ac
goto cp
cq:F=P
goto k
cr:F=P
goto k
ct:cr=cq
goto cu
cv:cs=cr-1
goto cw
bS:fd=108
*_u8(a,uint32(ae))=uint8(fd)
aS=ae+1
goto bT
bU:ct=69
goto bV
bW:cv=71
goto bX
bY:cw=70
goto bZ
b0:aU=cx
cz=cy
aV=b+48|bI
cx:fh=m.T0[l1].(func(*base.Module,int32,int32)int32)(m,cz&255,l0)
a=m.M
fi=m.ExcPending
if fi!=0{goto b
}
if fh!=0{t=aU
goto f
}
cA=1
cB=aU+cA
cC=int32(*_u8(a,uint32(aV)))
if cC!=0{aU=cB
cz=cC
aV=aV+cA
goto cx
}
cD=cB
goto b1
bD:fj= *_i32(a,uint32(r)+8)
gb=int64(*_i32(a,uint32(b)+uint32(_consts[97])))
*_i64(a,uint32(fj))=gb
goto d
bE:fk= *_i32(a,uint32(r)+8)
fl= *_i32(a,uint32(b)+uint32(_consts[97]))
*_i32(a,uint32(fk))=fl
goto d
bF:fm= *_i32(a,uint32(r)+8)
*_i32(a,uint32(fm))=cE
goto d
l:fL= *_i32(a,uint32(b)+uint32(_consts[100]))
g=fL
c=a3
w=a4
x=a5
goto e
P:di=c|16384
if ag==0{a3=di
a4= -1
a5=x
goto l
}
*_i32(a,uint32(b)+36)=ah
dj=b+36
ed=0
*_i64(a,uint32(b)+uint32(_consts[98]))=ed
dk=8
dl= *_i32(a,uint32(dj))
dm=int32(*_u8(a,uint32(dl)))
if uint32((dm-58)&255)<246{a2=dk
goto v
}
dn=int32(*_u8(a,uint32(dm)+uint32(_consts[99])))
if dn==0{a2=dk
goto v
}
do=dn
am=dl+1
bc=ed
cy:ee=base.I64_extend_i32_u(do)&15
gg=base.I64_div_s(128-ee,int64(10))
if gg<bc{goto cz
}
ef=bc*10+ee
dp=int32(*_u8(a,uint32(am)))
if uint32((dp-58)&255)<246{goto cA
}
dq=int32(*_u8(a,uint32(dp)+uint32(_consts[99])))
if dq!=0{do=dq
am=am+1
bc=ef
goto cy
}
cA: *_i32(a,uint32(dj))=am
*_i64(a,uint32(b)+uint32(_consts[98]))=ef
a2=0
v:dr=a2
cB:if dr!=0{goto a
}
ds=36
dt=b+ds
du= *_i32(a,uint32(dt))
fJ=int32(*_u8(a,uint32(du)))
if fJ==ds{goto cC
}
dv=5
cD:if dv!=0{goto a
}
eg= *_i64(a,uint32(b)+uint32(_consts[98]))
if eg==0{goto a
}
fK= *_i32(a,uint32(b)+36)
*_i32(a,uint32(b)+uint32(_consts[100]))=fK
dw=base.I32_wrap_i64(eg)
if dw<=0{goto a
}
a3=di
a4=dw-1
a5=x
goto l
p: *_i32(a,uint32(b)+uint32(_consts[100]))=g
ea=0
*_i64(a,uint32(b)+uint32(_consts[98]))=ea
da=8
db= *_i32(a,uint32(b)+uint32(_consts[100]))
dc=int32(*_u8(a,uint32(db)))
if uint32((dc-58)&255)<246{a1=da
goto w
}
dd=int32(*_u8(a,uint32(dc)+uint32(_consts[99])))
if dd==0{a1=da
goto w
}
de=dd
al=db+1
bb=ea
cE:eb=base.I64_extend_i32_u(de)&15
gf=base.I64_div_s(2147483647-eb,int64(10))
if gf<bb{goto cF
}
ec=bb*10+eb
df=int32(*_u8(a,uint32(al)))
if uint32((df-58)&255)<246{goto cG
}
dg=int32(*_u8(a,uint32(df)+uint32(_consts[99])))
if dg!=0{de=dg
al=al+1
bb=ec
goto cE
}
cG: *_i32(a,uint32(b)+uint32(_consts[100]))=al
*_i64(a,uint32(b)+uint32(_consts[98]))=ec
a1=0
w:dh=a1
cH:if dh!=0{goto a
}
fH= *_i32(a,uint32(b)+uint32(_consts[98]))
fI= *_i32(a,uint32(b)+uint32(_consts[100]))
g=fI
c=c9|8192
w=fH
goto e
T:c9=(c^-1)<<6&256|c
goto p
V:fG= *_i32(a,uint32(b)+uint32(_consts[100]))
g=fG
c=c|64
goto e
Z:fF= *_i32(a,uint32(b)+uint32(_consts[100]))
g=fF
c=c|32
goto e
Y:fE= *_i32(a,uint32(b)+uint32(_consts[100]))
g=fE
c=c|64
goto e
U:fD= *_i32(a,uint32(b)+uint32(_consts[100]))
g=fD
c=c|128
goto e
X:if c&32!=0{goto cI
}
fC= *_i32(a,uint32(b)+uint32(_consts[100]))
g=fC
c=c|32
goto e
W:fA= *_i32(a,uint32(b)+uint32(_consts[100]))
g=fA
c=c|16
goto e
S:aX=int32(*_u8(a,uint32(ah)))
if aX==42{goto cJ
}
if aX==45{goto cK
}
cL:d7=0
*_i64(a,uint32(b)+uint32(_consts[98]))=d7
cY=8
cZ= *_i32(a,uint32(b)+uint32(_consts[100]))
c0=int32(*_u8(a,uint32(cZ)))
if uint32((c0-58)&255)<246{aZ=cY
goto x
}
c1=int32(*_u8(a,uint32(c0)+uint32(_consts[99])))
if c1==0{aZ=cY
goto x
}
c2=c1
aj=cZ+1
ba=d7
cM:d8=base.I64_extend_i32_u(c2)&15
ge=base.I64_div_s(2147483647-d8,int64(10))
if ge<ba{goto cN
}
d9=ba*10+d8
c3=int32(*_u8(a,uint32(aj)))
if uint32((c3-58)&255)<246{goto cO
}
c4=int32(*_u8(a,uint32(c3)+uint32(_consts[99])))
if c4!=0{c2=c4
aj=aj+1
ba=d9
goto cM
}
cO: *_i32(a,uint32(b)+uint32(_consts[100]))=aj
*_i64(a,uint32(b)+uint32(_consts[98]))=d9
aZ=0
x:c5=aZ
cP:if c5!=0{goto a
}
c6= *_i32(a,uint32(b)+uint32(_consts[98]))
if aX==45{goto cQ
}
c7=c6
cR:ak=c|32768
a0=c7
y:c8=98304
if ak&c8==c8{goto a
}
a3=ak
a4=w
a5=a0
goto l
O:fx= *_i32(a,uint32(b)+uint32(_consts[100]))
g=fx
c=c|8
goto e
R:fw= *_i32(a,uint32(b)+uint32(_consts[100]))
g=fw
c=c&-261|4
goto e
Q:fv= *_i32(a,uint32(b)+uint32(_consts[100]))
g=fv
c=c|2
goto e
N:fu= *_i32(a,uint32(b)+uint32(_consts[100]))
g=fu
c=c|1
goto e
cJ:cI=g+2
*_i32(a,uint32(b)+uint32(_consts[100]))=cI
cJ=c|65536
if ag==0{ak=cJ
a0= -1
goto y
}
*_i32(a,uint32(b)+36)=cI
cK=b+36
d3=0
*_i64(a,uint32(b)+uint32(_consts[98]))=d3
cL=8
cM= *_i32(a,uint32(cK))
cN=int32(*_u8(a,uint32(cM)))
if uint32((cN-58)&255)<246{aY=cL
goto z
}
cO=int32(*_u8(a,uint32(cN)+uint32(_consts[99])))
if cO==0{aY=cL
goto z
}
cP=cO
ai=cM+1
a9=d3
cS:d4=base.I64_extend_i32_u(cP)&15
gd=base.I64_div_s(128-d4,int64(10))
if gd<a9{goto cT
}
d5=a9*10+d4
cQ=int32(*_u8(a,uint32(ai)))
if uint32((cQ-58)&255)<246{goto cU
}
cR=int32(*_u8(a,uint32(cQ)+uint32(_consts[99])))
if cR!=0{cP=cR
ai=ai+1
a9=d5
goto cS
}
cU: *_i32(a,uint32(cK))=ai
*_i64(a,uint32(b)+uint32(_consts[98]))=d5
aY=0
z:cS=aY
cV:if cS!=0{goto a
}
cT=36
cU=b+cT
cV= *_i32(a,uint32(cU))
fy=int32(*_u8(a,uint32(cV)))
if fy==cT{goto cW
}
cW=5
cX:if cW!=0{goto a
}
d6= *_i64(a,uint32(b)+uint32(_consts[98]))
if d6==0{goto a
}
fz= *_i32(a,uint32(b)+36)
*_i32(a,uint32(b)+uint32(_consts[100]))=fz
cX=base.I32_wrap_i64(d6)
if cX<=0{goto a
}
ak=cJ
a0=cX-1
goto y
cT:cS=7
goto cV
cW: *_i32(a,uint32(cU))=cV+1
cW=0
goto cX
cK: *_i32(a,uint32(b)+uint32(_consts[100]))=g+2
goto cL
cN:c5=7
goto cP
cQ:c7=0-c6
goto cR
cI:fB= *_i32(a,uint32(b)+uint32(_consts[100]))
g=fB
c=c|64
goto e
cF:dh=7
goto cH
cz:dr=7
goto cB
cC: *_i32(a,uint32(dt))=du+1
dv=0
goto cD
a1:dy=4
goto a2
aX:dz=7
goto aY
aZ:dA=8
goto a0
aT:dB=7
goto aU
aV:dC=8
goto aW
aP:dD=7
goto aQ
aR:dE=8
goto aS
aL:dF=7
goto aM
aN:dG=8
goto aO
aJ:dH=10
goto aK
aH:dI=10
goto aI
aF:dJ=10
goto aG
aD:dK=10
goto aE
aB:dL=10
goto aC
az:dM=10
goto aA
ar:if w<0{goto cY
}
fN=int32(*_u8(a,uint32(b+48+int32(uint32(w)>>3))))
if int32(uint32(fN)>>(uint(w&7)%32))&1!=0{goto a
}
y=w
dN=H
cZ:if 127<y{goto a
}
*_i32(a,uint32(b+384+y<<4))=11
fO=base.I32_div_s(y,int32(8))
dO=b+48+fO
fP=int32(*_u8(a,uint32(dO)))
fQ=int32(int64(fP)|int64(int32(1)<<(uint(y&7)%32)))
*_u8(a,uint32(dO))=uint8(fQ)
if B<y{goto c0
}
dP=B
c1:dQ=y
an=dP
R=dN
goto as
cY:y=H
dN=H+1
goto cZ
c0:dP=y
goto c1
at:if x<0{goto c2
}
fR=int32(*_u8(a,uint32(b+48+int32(uint32(x)>>3))))
if int32(uint32(fR)>>(uint(x&7)%32))&1!=0{goto a
}
z=x
dR=R
c3:if 127<z{goto a
}
*_i32(a,uint32(b+384+z<<4))=12
fS=base.I32_div_s(z,int32(8))
dS=b+48+fS
fT=int32(*_u8(a,uint32(dS)))
fU=int32(int64(fT)|int64(int32(1)<<(uint(z&7)%32)))
*_u8(a,uint32(dS))=uint8(fU)
if an<z{goto c4
}
dT=an
c5:dU=z
a6=dT
a7=dR
goto au
c2:z=R
dR=R+1
goto c3
c4:dT=z
goto c5
av:A=a7
goto aw
ax:dW=A
goto ay
}
func Fn24725(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var h,a,c,i,e,f,j,g,k,l,d int32
h=m.G0
a=h-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)))=l3
*(*int32)(unsafe.Add(b,uint32(a)+12))=l1
*(*int32)(unsafe.Add(b,uint32(a)+8))=0
*(*int32)(unsafe.Add(b,uint32(a)+4))=l0
c=Fn24723(m,a+4,16281,l2,l3)
b=m.M
i=m.ExcPending
if i!=0{return 0
}
e= *(*int32)(unsafe.Add(b,uint32(a)+12))
if e==0{d=c
}else{f= *(*int32)(unsafe.Add(b,uint32(a)+4))
j= *(*int32)(unsafe.Add(b,uint32(a)+8))
if j==e{g=1
k=0
*(*uint8)(unsafe.Add(b,uint32(f-g)))=uint8(k)
d=c-g
}else{l=0
*(*uint8)(unsafe.Add(b,uint32(f)))=uint8(l)
d=c
}
}
m.G0=a+16
return d
}
func Fn36863(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var br,dQ,dR,dS,aH,dT,b,x,ag,c,bs,aI,dU,dV,dW,bt int32
var ah,bu,ai,bv,aj,bw,ak,bx,E,aU,by,aV,bz,bA,bB,aW int32
var aX,bC,aY,bD,aJ,bE,z,al,dX,dY,dZ,am,aK,bF,t,bG int32
var d,an,n,bH,r,e,k,h,f,g,l,o,v,s,A,w int32
var bI,aZ,y,bJ,bK,bL,bM,a0,bN,bO,K,a1,d0,bP,bQ,bR int32
var bS,B,C,bT,bU,bV,d1,a2,bW,a3,bX,p,bY,bZ,b0,j int32
var u,L,F,N,b1,b2,q,G,ao,aL,b3,b4,b5,b6,b7,d2 int32
var b8,b9,ca,cb,cc,cd,ce,cf,cg,ch,a4,ci,cj,ck,cl,cm int32
var cn,co,cp,d3,cq,cr,cs,ct,cu,d4,cv,cw,cx,cy,cz,d5 int32
var cA,a5,H,D,cB,d6,d7,d8,cC,cD,d9,aM,cE,a6,aN,O int32
var a7,ea,cF,cG,cH,cI,cJ,cK,ap,cL,aq,cM,eb,ec,cN,ed int32
var ee,cO,ar,cP,as,cQ,ef,eg,cR,eh,ei,cS,cT,ej,cU,cV int32
var cW,cX,a8,aO,ek,a9,cY,at,cZ,c0,el,em,ba,c1,c2,en int32
var eo,ep,eq,aP,c3,er,c4,c5,c6,c7,c8,P,c9,bb,da,db int32
var es,aQ,bc,bd,dc,be,au,et,eu,ev,ew,dd,de,ex,df,dg int32
var dh,ey,ez,eA,di,dj,bf,dk,dl,dm,bg,eB,eC,eD,eE,eF int32
var dn,bh,do,aR,bi,eG,eH,dp,eI,eJ,eK,dq,bj,Q,R,bk int32
var dr,ds,dt,du,bl,dv,eL,dw,eM,dx,dy,eN,dz,bm,dA,dB int32
var eO,eP,eQ,eR,eS,eT,dC,eU,dD,eV,dE,dF,eW,eX,eY,av int32
var dG,dH,eZ,e0,bn,dI,dJ,e1,e2,e3,e4,aS,e5,i,e6,e7 int32
var dK,dL,dM,dN,bo,bp,aw,ax,ay,az,aA,aB,aC,aD,aE,aF int32
var aG,S,T,I,U,V,W,X,Y,Z,aa,ab,ac,ad,ae,e8 int32
var dO,bq,e9,fa,fb,af,dP int32
var fc,fd,fe,ff,fg,fh,fi,fj,fk,fl int64
var fm,J,aT float64
_=eB
br=0
dQ=m.G0
dR=m.G4
if dQ-dR<65536{goto H
}
dS=m.G0
aH=dS-1360
m.G0=aH
dT= *(*int32)(unsafe.Add(a,_consts[0]))
b=l0
x=l1
ag=l2
c=aH
bs=br
aI=br
dU=dT
dV=aH+320|4
dW=aH+48|8
r:bt=int32(*_u8(a,uint32(x)))
if bt==37{goto I
}
if bt==0{af=c
goto g
}
ah=x+1
if ah&3==0{E=ah
goto h
}
bu=int32(*_u8(a,uint32(ah)))
if bu==0{goto J
}
if bu!=37{goto K
}
al=ah
s:Fn36864(m,x,al-x,b)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
dY=int32(*_u8(a,uint32(b)+20))
if dY!=0{af=c
goto g
}
dZ=int32(*_u8(a,uint32(al)))
if dZ==0{af=c
goto g
}
am=al
L:if aI!=0{goto M
}
aK=am
N:bF=int32(*_u8(a,uint32(am)+1))
if bF!=115{goto O
}
dO= *_i32(a,uint32(ag))
if dO!=0{goto P
}
bq=9526282
Q:e9=Fn37997(m,bq)
a=m.M
Fn36864(m,bq,e9,b)
a=m.M
fa=m.ExcPending
if fa!=0{goto a
}
fb=int32(*_u8(a,uint32(b)+20))
if fb==0{x=am+2
ag=ag+4
aI=aK
goto r
}
af=c
g:m.G0=af+1360
return
H:base.Wasm_trap_unreachable()
for{}
I:am=x
goto L
d:al=z
goto s
h:aU= *_i32(a,uint32(E))
by= -2139062144
if(16843008-aU|aU)&by!=by{aY=E
goto t
}
aV=E
bz=aU
R:bA=bz^623191333
bB= -2139062144
if(16843008-bA|bA)&bB!=bB{aY=aV
goto t
}
aW=aV+4
aX= *_i32(a,uint32(aW))
bC= -2139062144
if(16843008-aX|aX)&bC==bC{aV=aW
bz=aX
goto R
}
aY=aW
t:bD=aY-1
S:aJ=bD+1
bE=int32(*_u8(a,uint32(aJ)))
if bE==0{z=aJ
goto d
}
if bE!=37{bD=aJ
goto S
}
z=aJ
goto d
K:ai=x+2
if ai&3==0{goto T
}
bv=int32(*_u8(a,uint32(ai)))
if bv==0{z=ai
goto d
}
if bv==37{z=ai
goto d
}
dP=3
aj=x+dP
if aj&dP==0{goto U
}
bw=int32(*_u8(a,uint32(aj)))
if bw==0{z=aj
goto d
}
if bw==37{z=aj
goto d
}
ak=x+4
if ak&3==0{goto V
}
bx=int32(*_u8(a,uint32(ak)))
if bx==0{z=ak
goto d
}
if bx==37{z=ak
goto d
}
E=x+5
goto h
J:al=ah
goto s
T:E=ai
goto h
U:E=aj
goto h
V:E=ak
goto h
a:return
M:aK=aI
goto N
O:t=0
bG=am+1
d=ag
an=bF
n=t
bH=t
r=bs
e=t
k=t
h=t
f=t
g=t
l=t
o=t
v=t
s=t
A=t
w=t
W:bI=1
aZ=bG+bI
y=base.I32_extend8_s(an)
switch an&255-36{case 0:goto X
case 1:goto Y
default:case 3,68:bo=g
bp=w
goto l
case 6:goto Z
case 7:goto aa
case 9:S=d
T=bI
I=bH
U=r
V=e
W=h
X=f
Y=g
Z=l
aa=o
ab=v
ac=s
ad=A
ae=w
goto e
case 10:goto ab
case 12:goto ac
case 13,14,15,16,17,18,19,20,21:bK=f
goto u
case 33,35,65,66,67:goto ad
case 52,75,81,84:goto ae
case 63:goto af
case 64,69:goto ag
case 72:goto ah
case 73:goto ai
case 76:goto aj
case 79:goto ak
case 86:goto al
}
c:e7=1
*_u8(a,uint32(b)+20)=uint8(e7)
*(*int32)(unsafe.Add(a,_consts[0]))=28
af=c
goto g
e:e8=int32(*_u8(a,uint32(aZ)))
bG=aZ
d=S
an=e8
n=I
bH=I
r=U
e=V
k=T
h=W
f=X
g=Y
l=Z
o=aa
v=ab
s=ac
A=ad
w=ae
goto W
i:S=d
T=k
I=aG
U=aw
V=ax
W=ay
X=az
Y=aA
Z=aB
aa=aC
ab=v
ac=aD
ad=aE
ae=aF
goto e
l:aw=r
ax=e
ay=h
az=f
aA=bo
aB=l
aC=o
aD=s
aE=A
aF=bp
aG=n
goto i
v:S=d+4
T=dK
I=bN
U=0
V=dL
W=dM
X=f
Y=g
Z=a0
aa=dN
ab=v
ac=s
ad=A
ae=w
goto e
b:e6=int32(*_u8(a,uint32(b)+20))
if e6==0{x=aZ
ag=i
bs=r
aI=aK
goto r
}
af=c
goto g
Y:av= *_i32(a,uint32(b))
dG= *_i32(a,uint32(b)+8)
if dG==0{aS=av
goto w
}
if uint32(av)<uint32(dG){aS=av
goto w
}
dH= *_i32(a,uint32(b)+12)
if dH==0{goto am
}
e0=int32(*_u8(a,uint32(b)+20))
if e0!=0{goto m
}
bn= *_i32(a,uint32(b)+4)
if av==bn{goto m
}
dI=av-bn
dJ=Fn37951(m,bn,1,dI,dH)
a=m.M
e1=m.ExcPending
if e1!=0{goto a
}
e2= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=dJ+e2
if dI==dJ{goto m
}
e3=1
*_u8(a,uint32(b)+20)=uint8(e3)
m:e4= *_i32(a,uint32(b)+4)
aS=e4
w: *_i32(a,uint32(b))=aS+1
e5=37
*_u8(a,uint32(aS))=uint8(e5)
i=d
goto b
ai:dF=Fn36871(m,dU,c+320,256)
a=m.M
eW=m.ExcPending
if eW!=0{goto a
}
eX=Fn37997(m,dF)
a=m.M
Fn36864(m,dF,eX,b)
a=m.M
eY=m.ExcPending
if eY!=0{goto a
}
i=d
goto b
ad:di=(d+7)& -8
dj=di+8
bf=r&1
if bf!=0{goto an
}
dk=di
ao:J= *_f64(a,uint32(dk))
if base.F64_ne(J,J)!=0{goto ap
}
if base.F64_lt(J,float64(0))!=0{goto x
}
if base.B2i32(base.I64_reinterpret_f64(J)!=0)&base.F64_eq(J,float64(0))!=0{goto x
}
if g!=0{goto aq
}
dm=0
ar:aT=J
bg=dm
as:if base.F64_eq(base.F64_abs(aT),math.Float64frombits(uint64(0x7ff0000000000000)))!=0{goto at
}
if e!=0{goto au
}
dp=0
*_u8(a,uint32(c)+1354)=uint8(dp)
*_u8(a,uint32(c)+1353)=uint8(an)
eI=37
*_u8(a,uint32(c)+1352)=uint8(eI)
*_f64(a,uint32(c)+32)=aT
eJ=Fn37958(m,c+320,1024,c+1352,c+32)
a=m.M
eK=m.ExcPending
if eK!=0{goto a
}
dq=dp
bj=eJ
av:if bj<0{goto aw
}
Q=dq
R=bj
bk=bg
y:if e!=0{goto ax
}
dr=n
ay:if l!=0{goto az
}
ds=dr
aA:dt=ds-(Q+R)
du=0
if du<dt{goto aB
}
bl=du
aC:if k!=0{goto aD
}
dv=bl
aE: *_i32(a,uint32(c)+316)=dv
Fn36867(m,f,bk,c+316,b)
a=m.M
eL=m.ExcPending
if eL!=0{goto a
}
if 0<Q{goto aF
}
Fn36864(m,c+320,R,b)
a=m.M
eT=m.ExcPending
if eT!=0{goto a
}
z:dC= *_i32(a,uint32(c)+316)
if 0<=dC{goto A
}
Fn36866(m,32,0-dC,b)
a=m.M
eU=m.ExcPending
if eU!=0{goto a
}
if bf!=0{goto aG
}
dD=dj
aH:i=dD
goto b
aj:dd=r&1
if dd!=0{goto aI
}
de=d
aJ:ex= *_i32(a,uint32(de))
*_i32(a,uint32(c))=ex
if dd!=0{goto aK
}
df=4
aL:dg=d+df
dh=Fn37958(m,c+320,64,8696500,c)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
if dh<0{goto aM
}
Fn36864(m,c+320,dh,b)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
i=dg
goto b
ak:if e!=0{goto aN
}
c4=n
aO:if l!=0{goto aP
}
c5=c4
aQ:c6=r&1
if c6!=0{goto aR
}
c7=d
aS:c8= *_i32(a,uint32(c7))
if c8!=0{goto aT
}
P=9526282
aU:if c6!=0{goto aV
}
c9=4
aW:if e!=0{goto aX
}
es=Fn37997(m,P)
a=m.M
aQ=es
aY:bc=d+c9
bd=0
dc=c5-aQ
if bd<dc{goto aZ
}
be=bd
a0:if k!=0{goto a1
}
au=be
a2:if 0<au{goto a3
}
Fn36864(m,P,aQ,b)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
if 0<=au{i=bc
goto b
}
Fn36866(m,32,0-au,b)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
i=bc
goto b
af:cS=r&1
if cS!=0{goto a4
}
cT=d
a5:ej= *_i32(a,uint32(cT))
if e!=0{goto a6
}
cU=n
a7:if l!=0{goto a8
}
cV=cU
a9:cW=cV-1
cX=0
if cX<cW{goto ba
}
a8=cX
bb:if k!=0{goto bc
}
aO=a8
bd:if 0<aO{goto be
}
a9=aO
bf:if cS!=0{goto bg
}
cY=4
bh:at= *_i32(a,uint32(b))
cZ= *_i32(a,uint32(b)+8)
if cZ==0{aP=at
goto B
}
if uint32(at)<uint32(cZ){aP=at
goto B
}
c0= *_i32(a,uint32(b)+12)
if c0==0{goto bi
}
em=int32(*_u8(a,uint32(b)+20))
if em!=0{goto n
}
ba= *_i32(a,uint32(b)+4)
if at==ba{goto n
}
c1=at-ba
c2=Fn37951(m,ba,1,c1,c0)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
eo= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=c2+eo
if c1==c2{goto n
}
ep=1
*_u8(a,uint32(b)+20)=uint8(ep)
n:eq= *_i32(a,uint32(b)+4)
aP=eq
B: *_i32(a,uint32(b))=aP+1
*_u8(a,uint32(aP))=uint8(ej)
bj:c3=d+cY
if 0<=a9{i=c3
goto b
}
Fn36866(m,32,0-a9,b)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
i=c3
goto b
ae:if e!=0{goto bk
}
cO=o
bl:if l!=0{goto bm
}
ar=cO
bn:if e!=0{goto bo
}
cP=n
bp:if l!=0{goto bq
}
as=cP
br:if r&1!=0{goto bs
}
if s!=0{goto bt
}
fk=int64(*_u32(a,uint32(d)))
Fn36865(m,fk,y,g,k,as,f,ar,e,b)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
i=d+4
goto b
ag:if e!=0{goto bu
}
cK=o
bv:if l!=0{goto bw
}
ap=cK
bx:if e!=0{goto by
}
cL=n
bz:if l!=0{goto bA
}
aq=cL
bB:if r&1!=0{goto bC
}
if s!=0{goto bD
}
fg=int64(*_i32(a,uint32(d)))
Fn36865(m,fg,y,g,k,aq,f,ap,e,b)
a=m.M
ee=m.ExcPending
if ee!=0{goto a
}
i=d+4
goto b
al:bo=g
bp=1
goto l
ah:if w!=0{goto bE
}
cJ=s
bF:aw=r
ax=e
ay=h
az=f
aA=g
aB=l
aC=o
aD=cJ
aE=A
aF=1
aG=n
goto i
X:if r&1!=0{goto o
}
bS=0
base.MemoryFill(m,c+320,bS,int32(128))
B=aK
C=bS
j:bT=int32(*_u8(a,uint32(B)))
if bT!=37{goto bG
}
bW=B
bH:a3=0
bX=bW+1
p=a3
bY=C
bZ=a3
b0=a3
bI:j=bX
u=bY
L=0
F=bZ
N=b0
f:b1=int32(*_u8(a,uint32(j)))
switch b1-36{case 0:goto bJ
case 1,73:goto bK
default:goto c
case 3,7,9,68:j=j+1
goto f
case 6:goto bL
case 10:goto bM
case 12,13,14,15,16,17,18,19,20,21:goto bN
case 33,35,65,66,67:goto bO
case 52,64,69,75,81,84:goto bP
case 63:goto bQ
case 72:goto bR
case 76,79:goto bS
case 86:goto bT
}
Z:a0=1
bN=0
if r&a0!=0{goto bU
}
K= *_i32(a,uint32(d))
if e!=0{goto bV
}
bQ=K>>31
if K<0{goto bW
}
bR=k
bX:dK=bR
dL=0
dM=K^bQ-bQ
dN=o
goto v
ab:if l!=0{goto bY
}
bL=n
bZ:bM=0
aw=r
ax=1
ay=bL
az=f
aA=g
aB=bM
aC=o
aD=s
aE=A
aF=w
aG=bM
goto i
u:aw=r
ax=e
ay=h
az=bK
aA=g
aB=l
aC=o
aD=s
aE=A
aF=w
aG=n*10+y-48
goto i
ac:if n|e!=0{goto b0
}
bJ=48
b1:bK=bJ
goto u
aa:bo=1
bp=w
goto l
b0:bJ=f
goto b1
bY:bL=h
goto bZ
bU:bO=1
S=d
T=k
I=bN
U=bO
V=e
W=h
X=f
Y=g
Z=a0
aa=o
ab=v
ac=s
ad=bO
ae=w
goto e
bV:a1=0
d0=base.B2i32(a1<=K)
if a1<=K{goto b2
}
bP=a1
b3:dK=k
dL=d0
dM=h
dN=bP
goto v
b2:bP=K
goto b3
bW:bR=1
goto bX
o:a6=1
aN=0
if A==aN{goto b4
}
O= *_i32(a,uint32(c+48+n<<3))
if e!=0{goto b5
}
cG=O>>31
if O<0{goto b6
}
cH=k
b7:cI=0
S=d
T=cH
I=cI
U=a6
V=cI
W=O^cG-cG
X=f
Y=g
Z=l
aa=o
ab=v
ac=s
ad=aN
ae=w
goto e
b8:if C<=0{goto o
}
a5=dV
H=dW
D=d
cB=1
b9:d6= *_i32(a,uint32(a5))
switch d6{case 0:goto c
case 1:goto ca
case 2:goto cb
case 3:goto cc
case 4:goto cd
case 5:goto ce
default:aM=D
}
p:cE=cB+1
if cE<=C{a5=a5+4
H=H+8
D=aM
cB=cE
goto b9
}
goto o
C:goto b8
bG:if bT==0{goto C
}
bU=37
bV=Fn37989(m,B+1,bU)
a=m.M
d1=int32(*_u8(a,uint32(bV)))
if d1==bU{goto cf
}
a2=0
cg:if a2==0{goto C
}
bW=a2
goto bH
cf:a2=bV
goto cg
bK:B=j+1
C=u
goto j
D:if p==0{goto c
}
cz=c+320+p<<2
d5= *_i32(a,uint32(cz))
switch d5{case 0,4:goto ch
default:goto c
}
bO:cx=0
cy=j+1
goto D
ci:cw=1
cx=cw
cy=q+cw
goto D
E:if p==0{goto c
}
cu=c+320+p<<2
d4= *_i32(a,uint32(cu))
switch d4{case 0,5:goto cj
default:goto c
}
bS:cs=0
ct=j+1
goto E
ck:cr=1
cs=cr
ct=q+cr
goto E
F:if p==0{goto c
}
cp=c+320+p<<2
d3= *_i32(a,uint32(cp))
if 1<uint32(d3){goto c
}
*_i32(a,uint32(cp))=1
if p<u{goto cl
}
cq=p
cm:if cn==0{B=co
C=cq
goto j
}
goto c
bQ:cn=0
co=j+1
goto F
cn:cm=1
cn=cm
co=q+cm
goto F
G:if p==0{goto c
}
if ce!=0{goto co
}
ch=1
cp:if cf!=0{goto cq
}
a4=ch
cr:ci=c+320+p<<2
cj= *_i32(a,uint32(ci))
if a4!=cj{goto cs
}
ck=0
ct:if ck!=0{goto c
}
*_i32(a,uint32(ci))=a4
if p<u{goto cu
}
cl=p
cv:if cd==0{B=cg
C=cl
goto j
}
goto c
bP:cd=0
ce=F
cf=N
cg=j+1
goto G
cw:cc=1
cd=cc
ce=ao
cf=aL
cg=q+cc
goto G
bR:if F!=0{goto cx
}
ca=N
cy:cb=1
j=j+cb
F=cb
N=ca
goto f
cz:if uint32(G-32)<4294967265{goto c
}
b7=c+320+G<<2
d2= *_i32(a,uint32(b7))
if 1<uint32(d2){goto c
}
b8=1
*_i32(a,uint32(b7))=b8
if G<u{goto cA
}
b9=G
cB:j=q+b8
u=b9
L=0
F=ao
N=aL
goto f
bJ:if 4294967265<=uint32(L-32){bX=j+1
p=L
bY=u
bZ=F
b0=N
goto bI
}
goto c
bL:q=j+1
G=0
ao=F
aL=N
k:b3=int32(*_u8(a,uint32(q)))
switch b3-36{case 0:goto cz
default:goto c
case 3,7,9,68:q=q+1
goto k
case 10:goto cC
case 12,13,14,15,16,17,18,19,20,21:goto cD
case 33,35,65,66,67:goto ci
case 52,64,69,75,81,84:goto cw
case 63:goto cn
case 72:goto cE
case 76,79:goto ck
case 86:goto cF
}
bM:j=j+1
L=0
goto f
bN:j=j+1
L=L*10+b1-48
goto f
bT:b2=1
j=j+b2
F=b2
goto f
cC:q=q+1
G=0
goto k
cD:q=q+1
G=G*10+b3-48
goto k
cE:if ao!=0{goto cG
}
b5=aL
cH:b6=1
q=q+b6
ao=b6
aL=b5
goto k
cF:b4=1
q=q+b4
ao=b4
goto k
cG:b5=1
goto cH
cA:b9=u
goto cB
cx:ca=1
goto cy
co:ch=2
goto cp
cq:a4=3
goto cr
cs:ck=cj
goto ct
cu:cl=u
goto cv
cl:cq=u
goto cm
cj: *_i32(a,uint32(cu))=5
if p<u{goto cI
}
cv=p
cJ:if cs==0{B=ct
C=cv
goto j
}
goto c
cI:cv=u
goto cJ
ch: *_i32(a,uint32(cz))=4
if p<u{goto cK
}
cA=p
cL:if cx==0{B=cy
C=cA
goto j
}
goto c
cK:cA=u
goto cL
q:aM=D+4
goto p
ce:d9= *_i32(a,uint32(D))
*_i32(a,uint32(H))=d9
goto q
cd:cD=(D+7)& -8
fm= *_f64(a,uint32(cD))
*_f64(a,uint32(H))=fm
aM=cD+8
goto p
cc:cC=(D+7)& -8
fc= *_i64(a,uint32(cC))
*_i64(a,uint32(H))=fc
aM=cC+8
goto p
cb:d8= *_i32(a,uint32(D))
*_i32(a,uint32(H))=d8
goto q
ca:d7= *_i32(a,uint32(D))
*_i32(a,uint32(H))=d7
goto q
b4:S=d
T=k
I=0
U=a6
V=e
W=h
X=f
Y=g
Z=l
aa=o
ab=n
ac=s
ad=aN
ae=w
goto e
b5:a7=0
ea=base.B2i32(a7<=O)
if a7<=O{goto cM
}
cF=a7
cN:aw=a6
ax=ea
ay=h
az=f
aA=g
aB=l
aC=cF
aD=s
aE=aN
aF=w
aG=0
goto i
cM:cF=O
goto cN
b6:cH=1
goto b7
bE:cJ=1
goto bF
bu:cK=n
goto bv
bw:ap=o
goto bx
by:cL=h
goto bz
bA:aq=h
goto bB
bC:cM=c+48+v<<3
if s!=0{goto cO
}
fe=int64(*_i32(a,uint32(cM)))
Fn36865(m,fe,y,g,k,aq,f,ap,e,b)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
i=d
goto b
cO:fd= *_i64(a,uint32(cM))
Fn36865(m,fd,y,g,k,aq,f,ap,e,b)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
i=d
goto b
bD:cN=(d+7)& -8
ff= *_i64(a,uint32(cN))
Fn36865(m,ff,y,g,k,aq,f,ap,e,b)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
i=cN+8
goto b
bk:cO=n
goto bl
bm:ar=o
goto bn
bo:cP=h
goto bp
bq:as=h
goto br
bs:cQ=c+48+v<<3
if s!=0{goto cP
}
fi=int64(*_u32(a,uint32(cQ)))
Fn36865(m,fi,y,g,k,as,f,ar,e,b)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
i=d
goto b
cP:fh= *_i64(a,uint32(cQ))
Fn36865(m,fh,y,g,k,as,f,ar,e,b)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
i=d
goto b
bt:cR=(d+7)& -8
fj= *_i64(a,uint32(cR))
Fn36865(m,fj,y,g,k,as,f,ar,e,b)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
i=cR+8
goto b
a4:cT=c+48+v<<3
goto a5
a6:cU=h
goto a7
a8:cV=h
goto a9
ba:a8=cW
goto bb
bc:aO=0-a8
goto bd
be:Fn36866(m,32,aO,b)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
a9=0
goto bf
bg:cY=0
goto bh
bi:el= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=el+1
goto bj
aN:c4=h
goto aO
aP:c5=h
goto aQ
aR:c7=c+48+v<<3
goto aS
aT:P=c8
goto aU
aV:c9=0
goto aW
aX:if l!=0{goto cQ
}
bb=n
cR:da=Fn37982(m,P,0,bb)
a=m.M
if da!=0{goto cS
}
db=bb
cT:aQ=db
goto aY
cQ:bb=o
goto cR
cS:db=da-P
goto cT
aZ:be=dc
goto a0
a1:au=bd-be
goto a2
a3:Fn36866(m,32,au,b)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
Fn36864(m,P,aQ,b)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
i=bc
goto b
aI:de=c+48+v<<3
goto aJ
aK:df=0
goto aL
aM:ez=1
*_u8(a,uint32(b)+20)=uint8(ez)
i=dg
goto b
A:if bf!=0{goto cU
}
dE=dj
cV:i=dE
goto b
aw:eV=1
*_u8(a,uint32(b)+20)=uint8(eV)
goto A
an:dk=c+48+v<<3
goto ao
ap: *_i32(a,uint32(c)+320)=5136718
dl=0
Q=dl
R=3
bk=dl
goto y
x:aT=base.F64_neg(J)
bg=45
goto as
aq:dm=43
goto ar
at:eB=8397116
eC=int32(*(*uint8)(unsafe.Add(a,_consts[109])))
*_u8(a,uint32(c)+328)=uint8(eC)
fl= *(*int64)(unsafe.Add(a,_consts[110]))
*_i64(a,uint32(c)+320)=fl
Q=0
R=8
bk=bg
goto y
au:eD=0
*_u8(a,uint32(c)+1356)=uint8(eD)
*_u8(a,uint32(c)+1355)=uint8(an)
eE=42
*_u8(a,uint32(c)+1354)=uint8(eE)
eF=11813
*_u16(a,uint32(c)+1352)=uint16(eF)
*_f64(a,uint32(c)+24)=aT
if e!=0{goto cW
}
dn=o
cX:if l!=0{goto cY
}
bh=dn
cZ:do=0
if do<bh{goto c0
}
aR=do
c1:if 350<=aR{goto c2
}
bi=aR
c3: *_i32(a,uint32(c)+16)=bi
eG=Fn37958(m,c+320,1024,c+1352,c+16)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
dq=aR-bi
bj=eG
goto av
cW:dn=n
goto cX
cY:bh=o
goto cZ
c0:aR=bh
goto c1
c2:bi=350
goto c3
ax:dr=h
goto ay
az:ds=h
goto aA
aB:bl=dt
goto aC
aD:dv=0-bl
goto aE
aF:dw=c+320
eM=Fn37997(m,dw)
a=m.M
dx=Fn37984(m,dw,101,eM+1)
a=m.M
if dx==0{goto c4
}
bm=dx
c5:dA=c+320
dB=bm-dA
Fn36864(m,dA,dB,b)
a=m.M
eO=m.ExcPending
if eO!=0{goto a
}
Fn36866(m,48,Q,b)
a=m.M
eP=m.ExcPending
if eP!=0{goto a
}
Fn36864(m,bm,R-dB,b)
a=m.M
eQ=m.ExcPending
if eQ!=0{goto a
}
goto z
c6:Fn36864(m,c+320,R,b)
a=m.M
eR=m.ExcPending
if eR!=0{goto a
}
Fn36866(m,48,Q,b)
a=m.M
eS=m.ExcPending
if eS!=0{goto a
}
goto z
c4:dy=c+320
eN=Fn37997(m,dy)
a=m.M
dz=Fn37984(m,dy,69,eN+1)
a=m.M
if dz==0{goto c6
}
bm=dz
goto c5
aG:dD=d
goto aH
cU:dE=d
goto cV
am:eZ= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=eZ+1
i=d
goto b
P:bq=dO
goto Q
}
func Fn36868(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var h,a,c,d,e,i,j,f,k,l,n,o,g int32
h=m.G0
a=h-32
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)))=l3
*(*int64)(unsafe.Add(b,uint32(a)+20))=0
if l1!=0{c=l0
}else{c=a+7
}
d=1
if uint32(l1)<=uint32(d){e=d
}else{e=l1
}
*(*int32)(unsafe.Add(b,uint32(a)+16))=c+e-1
*(*int32)(unsafe.Add(b,uint32(a)+12))=c
*(*int32)(unsafe.Add(b,uint32(a)+8))=c
i=0
*(*uint8)(unsafe.Add(b,uint32(a)+28))=uint8(i)
Fn36863(m,a+8,l2,l3)
b=m.M
j=m.ExcPending
if j!=0{return 0
}
f= *(*int32)(unsafe.Add(b,uint32(a)+8))
k=0
*(*uint8)(unsafe.Add(b,uint32(f)))=uint8(k)
l= *(*int32)(unsafe.Add(b,uint32(a)+12))
n= *(*int32)(unsafe.Add(b,uint32(a)+24))
o=int32(*(*uint8)(unsafe.Add(b,uint32(a)+28)))
m.G0=a+32
if o!=0{g= -1
}else{g=n+(f-l)
}
return g
}
func Fn36871(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var k,c,d,f,e,l,g,h,i,j,n,o,a int32
_=n
k=m.G0
c=k-16
m.G0=c
d=Fn37789(m,l0)
b=m.M
f=Fn37997(m,d)
b=m.M
if uint32(l2)<=uint32(f){goto c
}
g=f+1
if g!=0{goto d
}
e:h=0
f:i=h
g:if l1==0{goto b
}
if i!=0{goto b
}
j=int32(*(*uint8)(unsafe.Add(b,uint32(l1))))
if j==63{goto b
}
if j!=0{goto h
}
b:switch l0-1{case 0:a=9283286
goto a
case 1:goto i
case 2:goto j
case 3:goto k
case 4:goto l
case 5:goto m
case 6:goto n
case 7:goto o
case 8:goto p
case 9:goto q
case 10,16,18,24,35,45,46,48,49,55,61,64,66,69,71:goto r
case 11:goto s
case 12:goto t
case 13:goto u
case 14:goto v
case 15:goto w
case 17:goto x
case 19:goto y
case 20:goto z
case 21:goto A
case 22:goto B
case 23:goto C
case 25:goto D
case 26:goto E
case 27:goto F
case 28:goto G
case 29:goto H
case 30:goto I
case 31:goto J
case 32:goto K
case 33:goto L
case 34:goto M
case 36:goto N
case 37:goto O
case 38:goto P
case 39:goto Q
case 40:goto R
case 41:goto S
case 42:goto T
case 43:goto U
case 44:goto V
case 47:goto W
case 50:goto X
case 51:goto Y
case 52:goto Z
case 53:goto aa
case 54:goto ab
case 56:goto ac
case 57:goto ad
case 58:goto ae
case 59:goto af
case 60:goto ag
case 62:goto ah
case 63:goto ai
case 65:goto aj
case 67:goto ak
case 68:goto al
case 70:goto am
case 72:goto an
case 73:goto ao
case 74:goto ap
default:}
if l0==65536{goto aq
}
r: *(*int32)(unsafe.Add(b,uint32(c)))=l0
n=Fn36868(m,l1,l2,9097509,c)
b=m.M
o=m.ExcPending
if o!=0{goto ar
}
h:a=l1
a:m.G0=c+16
return a
c:if l2==0{h=68
goto f
}
e=l2-1
if e!=0{goto as
}
at:l=0
*(*uint8)(unsafe.Add(b,uint32(l1+e)))=uint8(l)
i=68
goto g
as:base.MemoryCopy(m,l1,d,e)
goto at
d:base.MemoryCopy(m,l1,d,g)
goto e
aq:a=9243016
goto a
ap:a=9179116
goto a
ao:a=9167262
goto a
an:a=9181718
goto a
am:a=9277122
goto a
al:a=9215787
goto a
ak:a=9305538
goto a
aj:a=9184547
goto a
ai:a=9297244
goto a
ah:a=9253575
goto a
ag:a=9177366
goto a
af:a=9241389
goto a
ae:a=9166781
goto a
ad:a=9236845
goto a
ac:a=9268254
goto a
ab:a=9166897
goto a
aa:a=9229324
goto a
Z:a=9248692
goto a
Y:a=9205077
goto a
X:a=9321049
goto a
W:a=9254604
goto a
V:a=9322955
goto a
U:a=9188494
goto a
T:a=9179129
goto a
S:a=9215753
goto a
R:a=9302820
goto a
Q:a=9277276
goto a
P:a=9194788
goto a
O:a=9243033
goto a
N:a=9278806
goto a
M:a=9287906
goto a
L:a=9267551
goto a
K:a=9302847
goto a
J:a=9238301
goto a
I:a=9229352
goto a
H:a=9248708
goto a
G:a=9241457
goto a
F:a=9263771
goto a
E:a=9223956
goto a
D:a=9207908
goto a
C:a=9253588
goto a
B:a=9277256
goto a
A:a=9283251
goto a
z:a=9191651
goto a
y:a=9182685
goto a
x:a=9253885
goto a
w:a=9267862
goto a
v:a=9194805
goto a
u:a=9316319
goto a
t:a=9315164
goto a
s:a=9312498
goto a
q:a=9167250
goto a
p:a=9277659
goto a
o:a=9286666
goto a
n:a=9172716
goto a
m:a=9249821
goto a
l:a=9184570
goto a
k:a=9262708
goto a
j:a=9293115
goto a
i:a=9221449
goto a
ar:return 0
}
func Fn36910(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var aq,aV,Y,Z,aa,ab,ac,ad,ae,c,b,aW,aX,aY,aZ,a0 int32
var a1,a2,a3,a4,aL,aM,aN,aO,aP,aQ,aR,a5,a6,a7,a8,a9 int32
var ba,bb,bc,bd,be,bf,bg,bh,bi int32
var R,bj,bk,bl,bm,bn,bo,bp,bI,bJ,bK,bL,bM,bN,bO,bP int64
var bQ,bR,bS,S,d,e,f,ar,aS,bq,bT,C,D,g,h,i int64
var aT,af,q,bU,bV,br,E,r,bW,bX,bs,F,s,bY,bZ,bt int64
var G,t,b0,b1,bu,u,H,b2,b3,bv,v,I,b4,b5,bw,w int64
var J,b6,b7,bx,x,K,b8,b9,by,y,L,ca,cb,bz,z,N int64
var cc,cd,bA,A,O,ce,cf,bB,B,P,cg,ch,bC,Q,T,ci int64
var cj,bD,V,X,ck,cl,bE,ag,ah,cm,cn,bF,bG,co,bH,as int64
var j,k,l,at,n,o,p,U,au,W,av,ai,aw,ax,aj,ay int64
var az,ak,aA,aB,al,aC,aD,am,aE,aF,an,ao,aG,aU,ap,cp int64
var aH,cq,aI,cr,aJ,cs,aK,ct,cu,cv,cw,cx,cy,cz,cA,cB int64
var cC,cD,cE,cF,cG,cH,cI int64
aq=0
for{R= *_i64(a,uint32(l1+aq))
bj=56
bk=65280
bl=40
bm=16711680
bn=24
bo=4278190080
bp=8
*_i64(a,uint32(l2+aq))=R<<(uint(bj)%64)|R&bk<<(uint(bl)%64)|(R&bm<<(uint(bn)%64)|R&bo<<(uint(bp)%64))|(int64(uint64(R)>>(uint(bp)%64))&bo|int64(uint64(R)>>(uint(bn)%64))&bm|(int64(uint64(R)>>(uint(bl)%64))&bk|int64(uint64(R)>>(uint(bj)%64))))
aV=aq+8
if aV!=128{aq=aV
continue
}
break
break
}
bI= *_i64(a,uint32(l0)+56)
*_i64(a,uint32(l3)+56)=bI
bJ= *_i64(a,uint32(l0)+48)
*_i64(a,uint32(l3)+48)=bJ
bK= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(l3)+40)=bK
bL= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(l3)+32)=bL
bM= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(l3)+24)=bM
bN= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(l3)+16)=bN
bO= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(l3)+8)=bO
bP= *_i64(a,uint32(l0))
*_i64(a,uint32(l3))=bP
Y=l3+40
Z=l3+48
aa=l3+32
ab=l3+56
ac=l3+24
ad=l3+8
ae=l3+16
c= -512
for{bQ= *_i64(a,uint32(ab))
bR= *_i64(a,uint32(c)+uint32(_consts[111]))
b=l2+c
aW=b+512
bS= *_i64(a,uint32(aW))
S= *_i64(a,uint32(aa))
d=50
e=46
f=23
ar= *_i64(a,uint32(Y))
aS= *_i64(a,uint32(Z))
bq=bQ+(bR+(bS+(base.I64_rotl(S,d)^base.I64_rotl(S,e)^base.I64_rotl(S,f)))+(S&(ar^aS)^aS))
bT= *_i64(a,uint32(ac))
C=bq+bT
*_i64(a,uint32(ac))=C
D= *_i64(a,uint32(l3))
g=36
h=30
i=25
aT= *_i64(a,uint32(ae))
af= *_i64(a,uint32(ad))
q=base.I64_rotl(D,g)^base.I64_rotl(D,h)^base.I64_rotl(D,i)+bq+((aT|af)&D|aT&af)
*_i64(a,uint32(ab))=q
bU= *_i64(a,uint32(c)+uint32(_consts[112]))
aX=b+520
bV= *_i64(a,uint32(aX))
br=bU+(bV+(aS+(ar^C&(ar^S))+(base.I64_rotl(C,d)^base.I64_rotl(C,e)^base.I64_rotl(C,f))))
E=aT+br
*_i64(a,uint32(ae))=E
r=q&(D|af)|D&af+br+(base.I64_rotl(q,g)^base.I64_rotl(q,h)^base.I64_rotl(q,i))
*_i64(a,uint32(Z))=r
bW= *_i64(a,uint32(c)+uint32(_consts[113]))
aY=b+528
bX= *_i64(a,uint32(aY))
bs=bW+(ar+bX)+(S^E&(C^S))+(base.I64_rotl(E,d)^base.I64_rotl(E,e)^base.I64_rotl(E,f))
F=af+bs
*_i64(a,uint32(ad))=F
s=r&(D|q)|D&q+(base.I64_rotl(r,g)^base.I64_rotl(r,h)^base.I64_rotl(r,i))+bs
*_i64(a,uint32(Y))=s
bY= *_i64(a,uint32(c)+uint32(_consts[114]))
aZ=b+536
bZ= *_i64(a,uint32(aZ))
bt=bY+(S+bZ)+(F&(C^E)^C)+(base.I64_rotl(F,d)^base.I64_rotl(F,e)^base.I64_rotl(F,f))
G=D+bt
*_i64(a,uint32(l3))=G
t=s&(q|r)|q&r+(base.I64_rotl(s,g)^base.I64_rotl(s,h)^base.I64_rotl(s,i))+bt
*_i64(a,uint32(aa))=t
b0= *_i64(a,uint32(c)+uint32(_consts[115]))
a0=b+544
b1= *_i64(a,uint32(a0))
bu=b0+(b1+C)+(G&(E^F)^E)+(base.I64_rotl(G,d)^base.I64_rotl(G,e)^base.I64_rotl(G,f))
u=bu+(t&(s|r)|s&r+(base.I64_rotl(t,g)^base.I64_rotl(t,h)^base.I64_rotl(t,i)))
*_i64(a,uint32(ac))=u
H=q+bu
*_i64(a,uint32(ab))=H
b2= *_i64(a,uint32(c)+uint32(_consts[116]))
a1=b+552
b3= *_i64(a,uint32(a1))
bv=b2+(b3+E)+(H&(F^G)^F)+(base.I64_rotl(H,d)^base.I64_rotl(H,e)^base.I64_rotl(H,f))
v=bv+(u&(t|s)|t&s+(base.I64_rotl(u,g)^base.I64_rotl(u,h)^base.I64_rotl(u,i)))
*_i64(a,uint32(ae))=v
I=bv+r
*_i64(a,uint32(Z))=I
b4= *_i64(a,uint32(c)+uint32(_consts[117]))
a2=b+560
b5= *_i64(a,uint32(a2))
bw=b4+(b5+F)+(I&(G^H)^G)+(base.I64_rotl(I,d)^base.I64_rotl(I,e)^base.I64_rotl(I,f))
w=bw+(v&(t|u)|t&u+(base.I64_rotl(v,g)^base.I64_rotl(v,h)^base.I64_rotl(v,i)))
*_i64(a,uint32(ad))=w
J=s+bw
*_i64(a,uint32(Y))=J
b6= *_i64(a,uint32(c)+uint32(_consts[118]))
a3=b+568
b7= *_i64(a,uint32(a3))
bx=b6+(b7+G)+(J&(I^H)^H)+(base.I64_rotl(J,d)^base.I64_rotl(J,e)^base.I64_rotl(J,f))
x=bx+(w&(v|u)|v&u+(base.I64_rotl(w,g)^base.I64_rotl(w,h)^base.I64_rotl(w,i)))
*_i64(a,uint32(l3))=x
K=t+bx
*_i64(a,uint32(aa))=K
b8= *_i64(a,uint32(c)+uint32(_consts[119]))
a4=b+576
b9= *_i64(a,uint32(a4))
by=b8+(b9+H)+(K&(I^J)^I)+(base.I64_rotl(K,d)^base.I64_rotl(K,e)^base.I64_rotl(K,f))
y=by+(x&(v|w)|v&w+(base.I64_rotl(x,g)^base.I64_rotl(x,h)^base.I64_rotl(x,i)))
*_i64(a,uint32(ab))=y
L=u+by
*_i64(a,uint32(ac))=L
ca= *_i64(a,uint32(c)+uint32(_consts[120]))
aL=b+584
cb= *_i64(a,uint32(aL))
bz=ca+(cb+I)+(L&(J^K)^J)+(base.I64_rotl(L,d)^base.I64_rotl(L,e)^base.I64_rotl(L,f))
z=bz+(y&(x|w)|x&w+(base.I64_rotl(y,g)^base.I64_rotl(y,h)^base.I64_rotl(y,i)))
*_i64(a,uint32(Z))=z
N=v+bz
*_i64(a,uint32(ae))=N
cc= *_i64(a,uint32(c)+uint32(_consts[121]))
aM=b+592
cd= *_i64(a,uint32(aM))
bA=cc+(J+cd)+(N&(K^L)^K)+(base.I64_rotl(N,d)^base.I64_rotl(N,e)^base.I64_rotl(N,f))
A=bA+(z&(y|x)|y&x+(base.I64_rotl(z,g)^base.I64_rotl(z,h)^base.I64_rotl(z,i)))
*_i64(a,uint32(Y))=A
O=bA+w
*_i64(a,uint32(ad))=O
ce= *_i64(a,uint32(c)+uint32(_consts[122]))
aN=b+600
cf= *_i64(a,uint32(aN))
bB=ce+cf+K+(O&(N^L)^L)+(base.I64_rotl(O,d)^base.I64_rotl(O,e)^base.I64_rotl(O,f))
B=bB+(A&(y|z)|y&z+(base.I64_rotl(A,g)^base.I64_rotl(A,h)^base.I64_rotl(A,i)))
*_i64(a,uint32(aa))=B
P=x+bB
*_i64(a,uint32(l3))=P
cg= *_i64(a,uint32(c)+uint32(_consts[123]))
aO=b+608
ch= *_i64(a,uint32(aO))
bC=cg+ch+L+(P&(N^O)^N)+(base.I64_rotl(P,d)^base.I64_rotl(P,e)^base.I64_rotl(P,f))
Q=bC+(B&(A|z)|A&z+(base.I64_rotl(B,g)^base.I64_rotl(B,h)^base.I64_rotl(B,i)))
*_i64(a,uint32(ac))=Q
T=y+bC
*_i64(a,uint32(ab))=T
ci= *_i64(a,uint32(c)+uint32(_consts[124]))
aP=b+616
cj= *_i64(a,uint32(aP))
bD=ci+cj+N+(T&(P^O)^O)+(base.I64_rotl(T,d)^base.I64_rotl(T,e)^base.I64_rotl(T,f))
V=bD+(Q&(A|B)|A&B+(base.I64_rotl(Q,g)^base.I64_rotl(Q,h)^base.I64_rotl(Q,i)))
*_i64(a,uint32(ae))=V
X=z+bD
*_i64(a,uint32(Z))=X
ck= *_i64(a,uint32(c)+uint32(_consts[125]))
aQ=b+624
cl= *_i64(a,uint32(aQ))
bE=ck+cl+O+(X&(T^P)^P)+(base.I64_rotl(X,d)^base.I64_rotl(X,e)^base.I64_rotl(X,f))
ag=bE+(V&(B|Q)|B&Q+(base.I64_rotl(V,g)^base.I64_rotl(V,h)^base.I64_rotl(V,i)))
*_i64(a,uint32(ad))=ag
ah=A+bE
*_i64(a,uint32(Y))=ah
cm= *_i64(a,uint32(c)+uint32(_consts[126]))
aR=b+632
cn= *_i64(a,uint32(aR))
bF=cm+cn+P+(ah&(T^X)^T)+(base.I64_rotl(ah,d)^base.I64_rotl(ah,e)^base.I64_rotl(ah,f))
bG=bF+(ag&(V|Q)|V&Q+(base.I64_rotl(ag,g)^base.I64_rotl(ag,h)^base.I64_rotl(ag,i)))
*_i64(a,uint32(l3))=bG
*_i64(a,uint32(aa))=bF+B
if c!=0{co= *_i64(a,uint32(aW))
bH= *_i64(a,uint32(aL))
as= *_i64(a,uint32(aQ))
j=45
k=3
l=6
at= *_i64(a,uint32(aX))
n=63
o=56
p=7
U=co+(bH+(base.I64_rotl(as,j)^base.I64_rotl(as,k)^int64(uint64(as)>>(uint(l)%64))))+(base.I64_rotl(at,n)^base.I64_rotl(at,o)^int64(uint64(at)>>(uint(p)%64)))
*_i64(a,uint32(b+640))=U
au= *_i64(a,uint32(aM))
W= *_i64(a,uint32(aR))
av= *_i64(a,uint32(aY))
ai=at+au+(base.I64_rotl(W,j)^base.I64_rotl(W,k)^int64(uint64(W)>>(uint(l)%64)))+(base.I64_rotl(av,n)^base.I64_rotl(av,o)^int64(uint64(av)>>(uint(p)%64)))
*_i64(a,uint32(b+648))=ai
aw= *_i64(a,uint32(aN))
ax= *_i64(a,uint32(aZ))
aj=av+(aw+(base.I64_rotl(U,j)^base.I64_rotl(U,k)^int64(uint64(U)>>(uint(l)%64))))+(base.I64_rotl(ax,n)^base.I64_rotl(ax,o)^int64(uint64(ax)>>(uint(p)%64)))
*_i64(a,uint32(b+656))=aj
ay= *_i64(a,uint32(aO))
az= *_i64(a,uint32(a0))
ak=ax+(ay+(base.I64_rotl(ai,j)^base.I64_rotl(ai,k)^int64(uint64(ai)>>(uint(l)%64))))+(base.I64_rotl(az,n)^base.I64_rotl(az,o)^int64(uint64(az)>>(uint(p)%64)))
*_i64(a,uint32(b+664))=ak
aA= *_i64(a,uint32(aP))
aB= *_i64(a,uint32(a1))
al=az+(aA+(base.I64_rotl(aj,j)^base.I64_rotl(aj,k)^int64(uint64(aj)>>(uint(l)%64))))+(base.I64_rotl(aB,n)^base.I64_rotl(aB,o)^int64(uint64(aB)>>(uint(p)%64)))
*_i64(a,uint32(b+672))=al
aC= *_i64(a,uint32(aQ))
aD= *_i64(a,uint32(a2))
am=aB+(aC+(base.I64_rotl(ak,j)^base.I64_rotl(ak,k)^int64(uint64(ak)>>(uint(l)%64))))+(base.I64_rotl(aD,n)^base.I64_rotl(aD,o)^int64(uint64(aD)>>(uint(p)%64)))
*_i64(a,uint32(b+680))=am
aE= *_i64(a,uint32(a3))
aF= *_i64(a,uint32(a4))
an=aE+U+(base.I64_rotl(am,j)^base.I64_rotl(am,k)^int64(uint64(am)>>(uint(l)%64)))+(base.I64_rotl(aF,n)^base.I64_rotl(aF,o)^int64(uint64(aF)>>(uint(p)%64)))
*_i64(a,uint32(b+696))=an
ao=aD+(W+(base.I64_rotl(al,j)^base.I64_rotl(al,k)^int64(uint64(al)>>(uint(l)%64))))+(base.I64_rotl(aE,n)^base.I64_rotl(aE,o)^int64(uint64(aE)>>(uint(p)%64)))
*_i64(a,uint32(b+688))=ao
aG=bH+(base.I64_rotl(au,n)^base.I64_rotl(au,o)^int64(uint64(au)>>(uint(p)%64)))+aj+(base.I64_rotl(an,j)^base.I64_rotl(an,k)^int64(uint64(an)>>(uint(l)%64)))
*_i64(a,uint32(b+712))=aG
aU= *_i64(a,uint32(aL))
ap=ai+aF+(base.I64_rotl(ao,j)^base.I64_rotl(ao,k)^int64(uint64(ao)>>(uint(l)%64)))+(base.I64_rotl(aU,n)^base.I64_rotl(aU,o)^int64(uint64(aU)>>(uint(p)%64)))
*_i64(a,uint32(b+704))=ap
cp= *_i64(a,uint32(aN))
aH=cp+(al+(base.I64_rotl(ay,n)^base.I64_rotl(ay,o)^int64(uint64(ay)>>(uint(p)%64))))+(base.I64_rotl(aG,j)^base.I64_rotl(aG,k)^int64(uint64(aG)>>(uint(l)%64)))
*_i64(a,uint32(b+728))=aH
cq= *_i64(a,uint32(aM))
aI=cq+(ak+(base.I64_rotl(aw,n)^base.I64_rotl(aw,o)^int64(uint64(aw)>>(uint(p)%64))))+(base.I64_rotl(ap,j)^base.I64_rotl(ap,k)^int64(uint64(ap)>>(uint(l)%64)))
*_i64(a,uint32(b+720))=aI
cr= *_i64(a,uint32(aO))
aJ=cr+(am+(base.I64_rotl(aA,n)^base.I64_rotl(aA,o)^int64(uint64(aA)>>(uint(p)%64))))+(base.I64_rotl(aI,j)^base.I64_rotl(aI,k)^int64(uint64(aI)>>(uint(l)%64)))
*_i64(a,uint32(b+736))=aJ
cs= *_i64(a,uint32(aP))
aK=cs+(ao+(base.I64_rotl(aC,n)^base.I64_rotl(aC,o)^int64(uint64(aC)>>(uint(p)%64))))+(base.I64_rotl(aH,j)^base.I64_rotl(aH,k)^int64(uint64(aH)>>(uint(l)%64)))
*_i64(a,uint32(b+744))=aK
*_i64(a,uint32(b+752))=as+(base.I64_rotl(W,n)^base.I64_rotl(W,o)^int64(uint64(W)>>(uint(p)%64)))+an+(base.I64_rotl(aJ,j)^base.I64_rotl(aJ,k)^int64(uint64(aJ)>>(uint(l)%64)))
ct= *_i64(a,uint32(aR))
*_i64(a,uint32(b+760))=ct+(ap+(base.I64_rotl(U,n)^base.I64_rotl(U,o)^int64(uint64(U)>>(uint(p)%64))))+(base.I64_rotl(aK,j)^base.I64_rotl(aK,k)^int64(uint64(aK)>>(uint(l)%64)))
c=c+128
continue
}
break
break
}
cu= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=cu+bG
a5=8
a6=l0+a5
cv= *_i64(a,uint32(a6))
cw= *_i64(a,uint32(l3+a5))
*_i64(a,uint32(a6))=cv+cw
a7=16
a8=l0+a7
cx= *_i64(a,uint32(a8))
cy= *_i64(a,uint32(l3+a7))
*_i64(a,uint32(a8))=cx+cy
a9=24
ba=l0+a9
cz= *_i64(a,uint32(ba))
cA= *_i64(a,uint32(l3+a9))
*_i64(a,uint32(ba))=cz+cA
bb=32
bc=l0+bb
cB= *_i64(a,uint32(bc))
cC= *_i64(a,uint32(l3+bb))
*_i64(a,uint32(bc))=cB+cC
bd=40
be=l0+bd
cD= *_i64(a,uint32(be))
cE= *_i64(a,uint32(l3+bd))
*_i64(a,uint32(be))=cD+cE
bf=48
bg=l0+bf
cF= *_i64(a,uint32(bg))
cG= *_i64(a,uint32(l3+bf))
*_i64(a,uint32(bg))=cF+cG
bh=56
bi=l0+bh
cH= *_i64(a,uint32(bi))
cI= *_i64(a,uint32(l3+bh))
*_i64(a,uint32(bi))=cH+cI
return
}
func Fn37001(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64,l4 int32){a:=m.M
var c3,iS,iT,iU,iV,iW,iX,iY,iZ,c4,i0,i1,i2,i3,i4,i5 int64
var i6,i7,as,bT,bU,bV,bW,bX,bY,bZ,at,au,c5,c6,c7,c8 int64
var c9,da,db,i8,i9,ja,jb,aH,q,jc,jd,K,cz,dc,i,dd int64
var d,aI,je,aJ,k,aK,r,jf,an,jg,aL,aM,s,jh,ji,aN int64
var t,jj,b0,aO,u,jk,jl,bx,aP,v,de,df,n,jm,jn,dg int64
var dh,di,dj,dk,dl,jo,jp,by,dm,dn,do,dp,aQ,jq,jr,dq int64
var dr,ds,dt,aR,du,dv,dw,dx,js,jt,dy,dz,dA,dB,aS,aT int64
var dC,dD,dE,dF,ju,jv,jw,dG,dH,aU,dI,dJ,dK,dL,dM,dN int64
var aV,jx,jy,jz,dO,dP,dQ,dR,jA,jB,dS,dT,dU,dV,dW,dX int64
var dY,dZ,d0,d1,d2,d3,d4,d5,d6,cA,aW,b1,jC,bz,d7,jD int64
var jE,d8,cB,jF,b2,jG,d9,ea,jH,bA,eb,jI,jJ,ec,ed,jK int64
var bB,jL,ee,jM,ef,jN,b3,jO,jP,bC,jQ,jR,jS,b4,jT,jU int64
var b5,jV,jW,bD,jX,jY,jZ,b6,j0,j1,eg,cC,j2,j3,j4,j5 int64
var eh,j6,j7,j8,j9,ka,kb,kc,kd,av,b7,b8,b9,ca,cb,cc int64
var cd,aw,ax,ei,ej,ek,el,em,en,eo,aX,w,ke,kf,L,cD int64
var ep,j,eq,e,aY,kg,aZ,l,a0,x,kh,ao,ki,a1,a2,y int64
var kj,kk,a3,z,kl,ce,a4,A,km,kn,bE,a5,B,er,es,o int64
var ko,kp,et,eu,ev,ew,ex,ey,kq,kr,bF,ez,eA,eB,eC,a6 int64
var ks,kt,eD,eE,eF,eG,a7,eH,eI,eJ,eK,ku,kv,eL,eM,eN int64
var eO,a8,a9,eP,eQ,eR,eS,kw,kx,ky,eT,eU,ba,eV,eW,eX int64
var eY,eZ,e0,bb,kz,kA,kB,e1,e2,e3,e4,kC,kD,e5,e6,e7 int64
var e8,e9,fa,fb,fc,fd,fe,ff,fg,fh,fi,fj,cE,bc,cf,kE int64
var bG,fk,kF,kG,fl,cF,kH,cg,kI,fm,fn,kJ,bH,fo,kK,kL int64
var fp,fq,kM,bI,kN,fr,kO,fs,kP,ch,kQ,kR,bJ,kS,kT,kU int64
var ci,kV,kW,cj,kX,kY,bK,kZ,k0,k1,ck,k2,k3,ft,cG,k4 int64
var k5,k6,k7,k8,k9,p,bd,N,O,la,C,lb,ap,h,P,Q int64
var lc,ld,R,S,le,lf,T,U,lg,lh,be,V,li,lj,W,fu int64
var f,fv,c,fw,fx,fy,fz,fA,bf,D,fB,fC,bg,E,g,bh int64
var F,X,Y,lk,ll,bL,Z,lm,ln,aa,fD,fE,fF,fG,bi,G int64
var lo,lp,ab,ac,lq,bj,ad,ae,lr,ls,af,lt,ag,ah,lu,lv int64
var ai,lw,lx,aj,ak,ly,lz,fH,fI,fJ,fK,lA,lB,fL,fM,fN int64
var fO,fP,fQ,fR,fS,fT,fU,bk,H,fV,fW,fX,fY,fZ,f0,bl int64
var lC,lD,f1,bm,I,f2,f3,f4,f5,f6,f7,f8,f9,ga,gb,gc int64
var gd,bn,bo,lE,lF,ge,gf,gg,gh,gi,gj,gk,gl,gm,gn,gp int64
var gq,gr,gs,gt,gu,gv,gw,gx,bp,bq,gy,gz,gA,gB,gC,gD int64
var br,lG,lH,lI,gE,gF,gG,gH,gI,gJ,gK,gL,gM,gN,bs,lJ int64
var lK,gO,gP,gQ,gR,gS,gT,gU,gV,gW,gX,gY,gZ,g0,g1,g2 int64
var g3,g4,g5,g6,g7,g8,g9,ha,cH,bt,cl,lL,bM,hb,lM,lN int64
var hc,cI,lO,cm,cJ,lP,hd,he,lQ,bN,hf,lR,lS,hg,hh,lT int64
var bO,lU,hi,lV,hj,lW,cn,lX,lY,bP,lZ,l5,l6,co,l7,l8 int64
var cp,l9,ma,bQ,mb,mc,md,cq,me,mf,hk,cK,mg,mh,mi,mj int64
var mk,b,aq,ml,hl,J,aD,mm,aE,cr,mn,cs,hm,hn,ho,ct int32
var hp,hq,hr,hs,ht,hu,hv,hw,mo,hx,hy,cL,ay,hz,cM,hA int32
var az,hB,cN,hC,cO,hD,hE,hF,hG,hH,cP,hI,hJ,hK,hL,hM int32
var hN,hO,hP,cQ,cR,hQ,hR,mp,hS,aA,cS,hT,hU,mq,mr,ms int32
var ar,aF,mt,aG,cu,mu,cv,hV,hW,hX,cw,hY,hZ,h0,mv,h1 int32
var h2,cT,aB,h3,cU,h4,aC,h5,cV,h6,cW,h7,h8,h9,ia,ib int32
var cX,ic,id,ie,ig,ih,ii,ij,ik,cY,cZ,il,im,mw,mx,my int32
var in,mz,io,ip,iq,mA,c0,ir,is,al,it,bu,am,iu,mB,iv int32
var iw,ix,iy,c1,iz,iA,iB,iC,iD,c2,iE,iF,iG,iH,iI,iJ int32
var iK,iL,iM,mC,iN,iO,iP,mD,bR,bv,mE,cx,mF,mG,mH,iQ int32
var mI,bS,bw,mJ,cy,mK,mL,mM,iR int32
c3=0
mk=m.G0
b=mk-560
m.G0=b
aq=b+352
*_i64(a,uint32(b+424))=c3
*_i64(a,uint32(aq- -64))=c3
iS= *(*int64)(unsafe.Add(a,_consts[127]))
*_i64(a,uint32(aq))=iS
iT= *(*int64)(unsafe.Add(a,_consts[128]))
*_i64(a,uint32(aq)+8)=iT
iU= *(*int64)(unsafe.Add(a,_consts[129]))
*_i64(a,uint32(aq)+16)=iU
iV= *(*int64)(unsafe.Add(a,_consts[130]))
*_i64(a,uint32(aq)+24)=iV
iW= *(*int64)(unsafe.Add(a,_consts[131]))
*_i64(a,uint32(aq)+32)=iW
iX= *(*int64)(unsafe.Add(a,_consts[132]))
*_i64(a,uint32(aq)+40)=iX
iY= *(*int64)(unsafe.Add(a,_consts[133]))
*_i64(a,uint32(aq)+48)=iY
iZ= *(*int64)(unsafe.Add(a,_consts[134]))
*_i64(a,uint32(aq)+56)=iZ
ml=m.G0
hl=208
J=ml-hl
m.G0=J
c4=0
*_i64(a,uint32(J)+72)=c4
*_i64(a,uint32(J)+64)=c4
i0= *(*int64)(unsafe.Add(a,_consts[127]))
*_i64(a,uint32(J))=i0
i1= *(*int64)(unsafe.Add(a,_consts[128]))
*_i64(a,uint32(J)+8)=i1
i2= *(*int64)(unsafe.Add(a,_consts[129]))
*_i64(a,uint32(J)+16)=i2
i3= *(*int64)(unsafe.Add(a,_consts[130]))
*_i64(a,uint32(J)+24)=i3
i4= *(*int64)(unsafe.Add(a,_consts[131]))
*_i64(a,uint32(J)+32)=i4
i5= *(*int64)(unsafe.Add(a,_consts[132]))
*_i64(a,uint32(J)+40)=i5
i6= *(*int64)(unsafe.Add(a,_consts[133]))
*_i64(a,uint32(J)+48)=i6
i7= *(*int64)(unsafe.Add(a,_consts[134]))
*_i64(a,uint32(J)+56)=i7
Fn36909(m,J,l4,32)
a=m.M
Fn36911(m,J,b+288)
a=m.M
m.G0=J+hl
aD=b+352
Fn36909(m,aD,b+320,32)
a=m.M
Fn36909(m,aD,l2,l3)
a=m.M
mm=m.G0
aE=mm-704
m.G0=aE
cr=b+432
mn= *_i32(a,uint32(b+424))
cs=int32(uint32(mn)>>3)&127
hm=cr+cs
if 112<=uint32(cs){hn=128-cs
if hn!=0{base.MemoryCopy(m,hm,int32(26718608),hn)
}else{}
Fn36910(m,aD,cr,aE,aE+640)
a=m.M
base.MemoryFill(m,cr,int32(0),int32(112))
}else{ho=112-cs
if ho==0{}else{base.MemoryCopy(m,hm,int32(26718608),ho)
}
}
as= *_i64(a,uint32(aD- -64))
bT=56
bU=65280
bV=40
bW=16711680
bX=24
bY=4278190080
bZ=8
*_i64(a,uint32(b+544))=as<<(uint(bT)%64)|as&bU<<(uint(bV)%64)|(as&bW<<(uint(bX)%64)|as&bY<<(uint(bZ)%64))|(int64(uint64(as)>>(uint(bZ)%64))&bY|int64(uint64(as)>>(uint(bX)%64))&bW|(int64(uint64(as)>>(uint(bV)%64))&bU|int64(uint64(as)>>(uint(bT)%64))))
at= *_i64(a,uint32(b+424))
*_i64(a,uint32(b+552))=at<<(uint(bT)%64)|at&bU<<(uint(bV)%64)|(at&bW<<(uint(bX)%64)|at&bY<<(uint(bZ)%64))|(int64(uint64(at)>>(uint(bZ)%64))&bY|int64(uint64(at)>>(uint(bX)%64))&bW|(int64(uint64(at)>>(uint(bV)%64))&bU|int64(uint64(at)>>(uint(bT)%64))))
Fn36910(m,aD,cr,aE,aE+640)
a=m.M
ct=0
for{au= *_i64(a,uint32(aD+ct))
c5=56
c6=65280
c7=40
c8=16711680
c9=24
da=4278190080
db=8
*_i64(a,uint32(b+224+ct))=au<<(uint(c5)%64)|au&c6<<(uint(c7)%64)|(au&c8<<(uint(c9)%64)|au&da<<(uint(db)%64))|(int64(uint64(au)>>(uint(db)%64))&da|int64(uint64(au)>>(uint(c9)%64))&c8|(int64(uint64(au)>>(uint(c7)%64))&c6|int64(uint64(au)>>(uint(c5)%64))))
hp=ct+8
if hp!=64{ct=hp
continue
}
break
break
}
hq=704
Fn37037(m,aE,hq)
a=m.M
Fn37037(m,aD,208)
a=m.M
m.G0=aE+hq
hr=32
i8= *_i64(a,uint32(l4+hr))
hs=40
i9= *_i64(a,uint32(l4+hs))
ht=48
ja= *_i64(a,uint32(l4+ht))
hu=56
jb= *_i64(a,uint32(l4+hu))
*_i64(a,uint32(l0+hu))=jb
*_i64(a,uint32(l0+ht))=ja
*_i64(a,uint32(l0+hs))=i9
hv=l0+hr
*_i64(a,uint32(hv))=i8
hw=b+224
mo= *_i32(a,uint32(b+284))
aH=base.I64_extend_i32_u(int32(uint32(mo)>>3))
q= -683901
jc=int64(*_u16(a,uint32(b+266)))
hx=b+268
jd=int64(*_u8(a,uint32(hx)))
K=16
cz=2031616
dc=aH*q+(jc|jd<<(uint(K)%64)&cz)
i= -1048576
dd=dc-i
d=21
hy= *_i32(a,uint32(hx))
cL=5
ay=2097151
aI=dd>>(uint(d)%64)+base.I64_extend_i32_u(int32(uint32(hy)>>(uint(cL)%32))&ay)
hz=b+273
je=int64(*_u32(a,uint32(hz)))
aJ=7
k=2097151
aK=int64(uint64(je)>>(uint(aJ)%64))&k
r= -997805
cM=b+247
hA= *_i32(a,uint32(cM))
az=24
hB=b+251
jf=int64(*_u8(a,uint32(hB)))
an=8
cN=b+252
jg=int64(*_u8(a,uint32(cN)))
aL=2
hC= *_i32(a,uint32(b+276))
cO=4
aM=base.I64_extend_i32_u(int32(uint32(hC)>>(uint(cO)%32))&ay)
s=654183
jh=int64(*_u8(a,uint32(b+272)))
ji=int64(*_u8(a,uint32(hz)))
aN=int64(uint64(base.I64_extend_i32_u(int32(uint32(hy)>>(uint(az)%32)))|jh<<(uint(an)%64)|ji<<(uint(K)%64))>>(uint(aL)%64))&k
t=136657
hD=b+281
jj=int64(*_u32(a,uint32(hD)))
b0=6
aO=int64(uint64(jj)>>(uint(b0)%64))&k
u=666643
jk=int64(*_u8(a,uint32(b+280)))
jl=int64(*_u8(a,uint32(hD)))
bx=1
aP=int64(uint64(base.I64_extend_i32_u(int32(uint32(hC)>>(uint(az)%32)))|jk<<(uint(an)%64)|jl<<(uint(K)%64))>>(uint(bx)%64))&k
v=470296
de=aK*r+int64(uint64(base.I64_extend_i32_u(int32(uint32(hA)>>(uint(az)%32)))|jf<<(uint(an)%64)|jg<<(uint(K)%64))>>(uint(aL)%64))&k+aM*s+aN*t+aO*u+aP*v
df=de-i
n= -2097152
hE=b+245
jm=int64(*_u16(a,uint32(hE)))
jn=int64(*_u8(a,uint32(cM)))
dg=aK*v+(jm|jn<<(uint(K)%64)&cz)+aM*u+aN*s
dh=dg-i
di=base.I64_extend_i32_u(int32(uint32(hA)>>(uint(cL)%32))&ay)+aK*s+aM*v+aN*r+aP*u+int64(uint64(dh)>>(uint(d)%64))
dj=di-i
dk=aI*q+de-df&n+dj>>(uint(d)%64)
dl=dk-i
hF=b+260
hG= *_i32(a,uint32(hF))
jo=int64(*_u8(a,uint32(b+264)))
jp=int64(*_u8(a,uint32(b+265)))
by=3
hH=6
dm=base.I64_extend_i32_u(int32(uint32(hG)>>(uint(hH)%32))&ay)+aH*r+aO*t+aP*q
dn=dm-i
do=aH*t+int64(uint64(base.I64_extend_i32_u(int32(uint32(hG)>>(uint(az)%32)))|jo<<(uint(an)%64)|jp<<(uint(K)%64))>>(uint(by)%64))+aO*q+dn>>(uint(d)%64)
dp=do-i
aQ=dc-dd&n+dp>>(uint(d)%64)
cP=b+239
hI= *_i32(a,uint32(cP))
hJ=b+243
jq=int64(*_u8(a,uint32(hJ)))
hK=b+244
jr=int64(*_u8(a,uint32(hK)))
dq=base.I64_extend_i32_u(int32(uint32(hI)>>(uint(hH)%32))&ay)+aN*u
dr=dq-i
ds=aK*u+int64(uint64(base.I64_extend_i32_u(int32(uint32(hI)>>(uint(az)%32)))|jq<<(uint(an)%64)|jr<<(uint(K)%64))>>(uint(by)%64))+aN*v+int64(uint64(dr)>>(uint(d)%64))
dt=ds-i
aR=do-dp&n
du=dg-dh&17592183947264+int64(uint64(dt)>>(uint(d)%64))+aI*r+aQ*t+aR*q
dv=du-i
dw=di+aI*t-dj&n+aQ*q+dv>>(uint(d)%64)
dx=dw-i
hL=b+255
hM= *_i32(a,uint32(hL))
js=int64(*_u8(a,uint32(b+259)))
jt=int64(*_u8(a,uint32(hF)))
dy=base.I64_extend_i32_u(int32(uint32(hM)>>(uint(cO)%32))&ay)+aK*q+aM*t+aH*v+aO*s+aP*r
dz=dy-i
dA=aM*q+int64(uint64(base.I64_extend_i32_u(int32(uint32(hM)>>(uint(az)%32)))|js<<(uint(an)%64)|jt<<(uint(K)%64))>>(uint(bx)%64))&k+aH*s+aO*r+aP*t+dz>>(uint(d)%64)
dB=dA-i
aS=dm-dn&n+dB>>(uint(d)%64)
aT=dA-dB&n
dC=dq-dr&8796090925056+aI*v+aQ*s+aR*r+aS*t+aT*q
dD=dC-i
dE=ds-dt&9223372036852678656+aI*s+aQ*r+aR*t+aS*q+dD>>(uint(d)%64)
dF=dE-i
hN=b+234
hO= *_i32(a,uint32(hN))
hP=b+238
ju=int64(*_u8(a,uint32(hP)))
jv=int64(*_u8(a,uint32(cP)))
jw=int64(*_u32(a,uint32(cN)))
dG=aK*t+int64(uint64(jw)>>(uint(aJ)%64))&k+aM*r+aN*q+aH*u+aO*v+aP*s+df>>(uint(d)%64)
dH=dG-i
aU=dy-dz&n+dH>>(uint(d)%64)
dI=base.I64_extend_i32_u(int32(uint32(hO)>>(uint(cO)%32))&ay)+aQ*u+aR*v+aS*s+aT*r+aU*t
dJ=dI-i
dK=aI*u+int64(uint64(base.I64_extend_i32_u(int32(uint32(hO)>>(uint(az)%32)))|ju<<(uint(an)%64)|jv<<(uint(K)%64))>>(uint(bx)%64))&k+aQ*v+aR*s+aS*r+aT*t+aU*q+dJ>>(uint(d)%64)
dL=dK-i
dM=dG-dH&n+dl>>(uint(d)%64)
dN=dM-i
aV=dN>>(uint(d)%64)
cQ=b+231
jx=int64(*_u32(a,uint32(cQ)))
cR=b+226
hQ= *_i32(a,uint32(cR))
hR=b+230
jy=int64(*_u8(a,uint32(hR)))
jz=int64(*_u8(a,uint32(cQ)))
dO=aS*u+int64(uint64(base.I64_extend_i32_u(int32(uint32(hQ)>>(uint(az)%32)))|jy<<(uint(an)%64)|jz<<(uint(K)%64))>>(uint(aL)%64))&k+aT*v+aU*s
dP=dO-i
dQ=aR*u+int64(uint64(jx)>>(uint(aJ)%64))&k+aS*v+aT*s+aU*r+dP>>(uint(d)%64)
dR=dQ-i
jA=int64(*_u16(a,uint32(hw)))
jB=int64(*_u8(a,uint32(cR)))
dS=aU*u+(jA|jB<<(uint(K)%64)&cz)
dT=dS-i
dU=base.I64_extend_i32_u(int32(uint32(hQ)>>(uint(cL)%32))&ay)+aT*u+aU*v+dT>>(uint(d)%64)
dV=dU-i
dW=dS-dT&n+aV*u
dX=aV*v+dU-dV&n+dW>>(uint(d)%64)
dY=aV*s+dO-dP&n+dV>>(uint(d)%64)+dX>>(uint(d)%64)
dZ=dQ+aV*r-dR&n+dY>>(uint(d)%64)
d0=aV*t+dI-dJ&n+dR>>(uint(d)%64)+dZ>>(uint(d)%64)
d1=dK+aV*q-dL&n+d0>>(uint(d)%64)
d2=dC-dD&n+dL>>(uint(d)%64)+d1>>(uint(d)%64)
d3=dE-dF&n+d2>>(uint(d)%64)
d4=du-dv&n+dF>>(uint(d)%64)+d3>>(uint(d)%64)
d5=dw-dx&n+d4>>(uint(d)%64)
d6=dk-dl&n+dx>>(uint(d)%64)+d5>>(uint(d)%64)
cA=d6>>(uint(d)%64)+(dM-dN&n)
aW=cA>>(uint(d)%64)
b1=aW*u+dW&k
*_u8(a,uint32(hw))=uint8(b1)
jC=int64(uint64(b1)>>(uint(an)%64))
*_u8(a,uint32(b+225))=uint8(jC)
bz=aW*v+dX&k+b1>>(uint(d)%64)
d7=11
jD=int64(uint64(bz)>>(uint(d7)%64))
*_u8(a,uint32(b+228))=uint8(jD)
jE=int64(uint64(bz)>>(uint(by)%64))
*_u8(a,uint32(b+227))=uint8(jE)
d8=31
cB=5
jF=int64(uint64(b1)>>(uint(K)%64))&d8|bz<<(uint(cB)%64)
*_u8(a,uint32(cR))=uint8(jF)
b2=aW*s+dY&k+bz>>(uint(d)%64)
jG=int64(uint64(b2)>>(uint(b0)%64))
*_u8(a,uint32(hR))=uint8(jG)
d9=1572864
ea=19
jH=b2<<(uint(aL)%64)|int64(uint64(bz&d9)>>(uint(ea)%64))
*_u8(a,uint32(b+229))=uint8(jH)
bA=aW*r+dZ&k+b2>>(uint(d)%64)
eb=9
jI=int64(uint64(bA)>>(uint(eb)%64))
*_u8(a,uint32(b+233))=uint8(jI)
jJ=int64(uint64(bA)>>(uint(bx)%64))
*_u8(a,uint32(b+232))=uint8(jJ)
ec=2080768
ed=14
jK=bA<<(uint(aJ)%64)|int64(uint64(b2&ec)>>(uint(ed)%64))
*_u8(a,uint32(cQ))=uint8(jK)
bB=aW*t+d0&k+bA>>(uint(d)%64)
jL=int64(uint64(bB)>>12)
*_u8(a,uint32(b+236))=uint8(jL)
ee=4
jM=int64(uint64(bB)>>(uint(ee)%64))
*_u8(a,uint32(b+235))=uint8(jM)
ef=17
jN=bB<<(uint(ee)%64)|int64(uint64(bA&1966080)>>(uint(ef)%64))
*_u8(a,uint32(hN))=uint8(jN)
b3=aW*q+d1&k+bB>>(uint(d)%64)
jO=int64(uint64(b3)>>(uint(aJ)%64))
*_u8(a,uint32(hP))=uint8(jO)
jP=b3<<(uint(bx)%64)|int64(uint64(bB&1048576)>>20)
*_u8(a,uint32(b+237))=uint8(jP)
bC=d2&k+b3>>(uint(d)%64)
jQ=int64(uint64(bC)>>10)
*_u8(a,uint32(b+241))=uint8(jQ)
jR=int64(uint64(bC)>>(uint(aL)%64))
*_u8(a,uint32(b+240))=uint8(jR)
jS=bC<<(uint(b0)%64)|int64(uint64(b3&2064384)>>15)
*_u8(a,uint32(cP))=uint8(jS)
b4=d3&k+bC>>(uint(d)%64)
jT=int64(uint64(b4)>>13)
*_u8(a,uint32(hK))=uint8(jT)
jU=int64(uint64(b4)>>(uint(cB)%64))
*_u8(a,uint32(hJ))=uint8(jU)
b5=d4&k+b4>>(uint(d)%64)
*_u8(a,uint32(hE))=uint8(b5)
jV=b4<<(uint(by)%64)|int64(uint64(bC&1835008)>>18)
*_u8(a,uint32(b+242))=uint8(jV)
jW=int64(uint64(b5)>>(uint(an)%64))
*_u8(a,uint32(b+246))=uint8(jW)
bD=d5&k+b5>>(uint(d)%64)
jX=int64(uint64(bD)>>(uint(d7)%64))
*_u8(a,uint32(b+249))=uint8(jX)
jY=int64(uint64(bD)>>(uint(by)%64))
*_u8(a,uint32(b+248))=uint8(jY)
jZ=int64(uint64(b5)>>(uint(K)%64))&d8|bD<<(uint(cB)%64)
*_u8(a,uint32(cM))=uint8(jZ)
b6=d6&k+bD>>(uint(d)%64)
j0=int64(uint64(b6)>>(uint(b0)%64))
*_u8(a,uint32(hB))=uint8(j0)
j1=b6<<(uint(aL)%64)|int64(uint64(bD&d9)>>(uint(ea)%64))
*_u8(a,uint32(b+250))=uint8(j1)
eg=b6>>(uint(d)%64)
cC=eg+cA&k
j2=int64(uint64(cC)>>(uint(ef)%64))
*_u8(a,uint32(hL))=uint8(j2)
j3=int64(uint64(cC)>>(uint(eb)%64))
*_u8(a,uint32(b+254))=uint8(j3)
j4=cC<<(uint(aJ)%64)|int64(uint64(b6&ec)>>(uint(ed)%64))
*_u8(a,uint32(cN))=uint8(j4)
j5=base.I64_extend_i32_u(int32(uint32(base.I32_wrap_i64(eg)+base.I32_wrap_i64(cA))>>1))
*_u8(a,uint32(b+253))=uint8(j5)
Fn36982(m,b,b+224)
a=m.M
mp=m.G0
hS=176
aA=mp-hS
m.G0=aA
cS=aA+96
Fn36968(m,cS,b+80)
a=m.M
hT=aA+48
Fn36970(m,hT,b,cS)
a=m.M
Fn36970(m,aA,b+40,cS)
a=m.M
Fn36967(m,l0,aA)
a=m.M
Fn36967(m,aA+144,hT)
a=m.M
hU=l0+31
mq=int32(*_u8(a,uint32(hU)))
mr=int32(*_u8(a,uint32(aA)+144))
ms=mq^mr<<7
*_u8(a,uint32(hU))=uint8(ms)
m.G0=aA+hS
ar=b+352
eh=0
*_i64(a,uint32(b+424))=eh
*_i64(a,uint32(ar- -64))=eh
j6= *(*int64)(unsafe.Add(a,_consts[127]))
*_i64(a,uint32(ar))=j6
j7= *(*int64)(unsafe.Add(a,_consts[128]))
*_i64(a,uint32(ar)+8)=j7
j8= *(*int64)(unsafe.Add(a,_consts[129]))
*_i64(a,uint32(ar)+16)=j8
j9= *(*int64)(unsafe.Add(a,_consts[130]))
*_i64(a,uint32(ar)+24)=j9
ka= *(*int64)(unsafe.Add(a,_consts[131]))
*_i64(a,uint32(ar)+32)=ka
kb= *(*int64)(unsafe.Add(a,_consts[132]))
*_i64(a,uint32(ar)+40)=kb
kc= *(*int64)(unsafe.Add(a,_consts[133]))
*_i64(a,uint32(ar)+48)=kc
kd= *(*int64)(unsafe.Add(a,_consts[134]))
*_i64(a,uint32(ar)+56)=kd
aF=b+352
Fn36909(m,aF,l0,64)
a=m.M
Fn36909(m,aF,l2,l3)
a=m.M
mt=m.G0
aG=mt-704
m.G0=aG
cu=b+432
mu= *_i32(a,uint32(b+424))
cv=int32(uint32(mu)>>3)&127
hV=cu+cv
if 112<=uint32(cv){hW=128-cv
if hW!=0{base.MemoryCopy(m,hV,int32(26718608),hW)
}else{}
Fn36910(m,aF,cu,aG,aG+640)
a=m.M
base.MemoryFill(m,cu,int32(0),int32(112))
}else{hX=112-cv
if hX==0{}else{base.MemoryCopy(m,hV,int32(26718608),hX)
}
}
av= *_i64(a,uint32(aF- -64))
b7=56
b8=65280
b9=40
ca=16711680
cb=24
cc=4278190080
cd=8
*_i64(a,uint32(b+544))=av<<(uint(b7)%64)|av&b8<<(uint(b9)%64)|(av&ca<<(uint(cb)%64)|av&cc<<(uint(cd)%64))|(int64(uint64(av)>>(uint(cd)%64))&cc|int64(uint64(av)>>(uint(cb)%64))&ca|(int64(uint64(av)>>(uint(b9)%64))&b8|int64(uint64(av)>>(uint(b7)%64))))
aw= *_i64(a,uint32(b+424))
*_i64(a,uint32(b+552))=aw<<(uint(b7)%64)|aw&b8<<(uint(b9)%64)|(aw&ca<<(uint(cb)%64)|aw&cc<<(uint(cd)%64))|(int64(uint64(aw)>>(uint(cd)%64))&cc|int64(uint64(aw)>>(uint(cb)%64))&ca|(int64(uint64(aw)>>(uint(b9)%64))&b8|int64(uint64(aw)>>(uint(b7)%64))))
Fn36910(m,aF,cu,aG,aG+640)
a=m.M
cw=0
for{ax= *_i64(a,uint32(aF+cw))
ei=56
ej=65280
ek=40
el=16711680
em=24
en=4278190080
eo=8
*_i64(a,uint32(b+160+cw))=ax<<(uint(ei)%64)|ax&ej<<(uint(ek)%64)|(ax&el<<(uint(em)%64)|ax&en<<(uint(eo)%64))|(int64(uint64(ax)>>(uint(eo)%64))&en|int64(uint64(ax)>>(uint(em)%64))&el|(int64(uint64(ax)>>(uint(ek)%64))&ej|int64(uint64(ax)>>(uint(ei)%64))))
hY=cw+8
if hY!=64{cw=hY
continue
}
break
break
}
hZ=704
Fn37037(m,aG,hZ)
a=m.M
Fn37037(m,aF,208)
a=m.M
m.G0=aG+hZ
h0=b+160
mv= *_i32(a,uint32(b+220))
aX=base.I64_extend_i32_u(int32(uint32(mv)>>3))
w= -683901
ke=int64(*_u16(a,uint32(b+202)))
h1=b+204
kf=int64(*_u8(a,uint32(h1)))
L=16
cD=2031616
ep=aX*w+(ke|kf<<(uint(L)%64)&cD)
j= -1048576
eq=ep-j
e=21
h2= *_i32(a,uint32(h1))
cT=5
aB=2097151
aY=eq>>(uint(e)%64)+base.I64_extend_i32_u(int32(uint32(h2)>>(uint(cT)%32))&aB)
h3=b+209
kg=int64(*_u32(a,uint32(h3)))
aZ=7
l=2097151
a0=int64(uint64(kg)>>(uint(aZ)%64))&l
x= -997805
cU=b+183
h4= *_i32(a,uint32(cU))
aC=24
h5=b+187
kh=int64(*_u8(a,uint32(h5)))
ao=8
cV=b+188
ki=int64(*_u8(a,uint32(cV)))
a1=2
h6= *_i32(a,uint32(b+212))
cW=4
a2=base.I64_extend_i32_u(int32(uint32(h6)>>(uint(cW)%32))&aB)
y=654183
kj=int64(*_u8(a,uint32(b+208)))
kk=int64(*_u8(a,uint32(h3)))
a3=int64(uint64(base.I64_extend_i32_u(int32(uint32(h2)>>(uint(aC)%32)))|kj<<(uint(ao)%64)|kk<<(uint(L)%64))>>(uint(a1)%64))&l
z=136657
h7=b+217
kl=int64(*_u32(a,uint32(h7)))
ce=6
a4=int64(uint64(kl)>>(uint(ce)%64))&l
A=666643
km=int64(*_u8(a,uint32(b+216)))
kn=int64(*_u8(a,uint32(h7)))
bE=1
a5=int64(uint64(base.I64_extend_i32_u(int32(uint32(h6)>>(uint(aC)%32)))|km<<(uint(ao)%64)|kn<<(uint(L)%64))>>(uint(bE)%64))&l
B=470296
er=a0*x+int64(uint64(base.I64_extend_i32_u(int32(uint32(h4)>>(uint(aC)%32)))|kh<<(uint(ao)%64)|ki<<(uint(L)%64))>>(uint(a1)%64))&l+a2*y+a3*z+a4*A+a5*B
es=er-j
o= -2097152
h8=b+181
ko=int64(*_u16(a,uint32(h8)))
kp=int64(*_u8(a,uint32(cU)))
et=a0*B+(ko|kp<<(uint(L)%64)&cD)+a2*A+a3*y
eu=et-j
ev=base.I64_extend_i32_u(int32(uint32(h4)>>(uint(cT)%32))&aB)+a0*y+a2*B+a3*x+a5*A+int64(uint64(eu)>>(uint(e)%64))
ew=ev-j
ex=aY*w+er-es&o+ew>>(uint(e)%64)
ey=ex-j
h9=b+196
ia= *_i32(a,uint32(h9))
kq=int64(*_u8(a,uint32(b+200)))
kr=int64(*_u8(a,uint32(b+201)))
bF=3
ib=6
ez=base.I64_extend_i32_u(int32(uint32(ia)>>(uint(ib)%32))&aB)+aX*x+a4*z+a5*w
eA=ez-j
eB=aX*z+int64(uint64(base.I64_extend_i32_u(int32(uint32(ia)>>(uint(aC)%32)))|kq<<(uint(ao)%64)|kr<<(uint(L)%64))>>(uint(bF)%64))+a4*w+eA>>(uint(e)%64)
eC=eB-j
a6=ep-eq&o+eC>>(uint(e)%64)
cX=b+175
ic= *_i32(a,uint32(cX))
id=b+179
ks=int64(*_u8(a,uint32(id)))
ie=b+180
kt=int64(*_u8(a,uint32(ie)))
eD=base.I64_extend_i32_u(int32(uint32(ic)>>(uint(ib)%32))&aB)+a3*A
eE=eD-j
eF=a0*A+int64(uint64(base.I64_extend_i32_u(int32(uint32(ic)>>(uint(aC)%32)))|ks<<(uint(ao)%64)|kt<<(uint(L)%64))>>(uint(bF)%64))+a3*B+int64(uint64(eE)>>(uint(e)%64))
eG=eF-j
a7=eB-eC&o
eH=et-eu&17592183947264+int64(uint64(eG)>>(uint(e)%64))+aY*x+a6*z+a7*w
eI=eH-j
eJ=ev+aY*z-ew&o+a6*w+eI>>(uint(e)%64)
eK=eJ-j
ig=b+191
ih= *_i32(a,uint32(ig))
ku=int64(*_u8(a,uint32(b+195)))
kv=int64(*_u8(a,uint32(h9)))
eL=base.I64_extend_i32_u(int32(uint32(ih)>>(uint(cW)%32))&aB)+a0*w+a2*z+aX*B+a4*y+a5*x
eM=eL-j
eN=a2*w+int64(uint64(base.I64_extend_i32_u(int32(uint32(ih)>>(uint(aC)%32)))|ku<<(uint(ao)%64)|kv<<(uint(L)%64))>>(uint(bE)%64))&l+aX*y+a4*x+a5*z+eM>>(uint(e)%64)
eO=eN-j
a8=ez-eA&o+eO>>(uint(e)%64)
a9=eN-eO&o
eP=eD-eE&8796090925056+aY*B+a6*y+a7*x+a8*z+a9*w
eQ=eP-j
eR=eF-eG&9223372036852678656+aY*y+a6*x+a7*z+a8*w+eQ>>(uint(e)%64)
eS=eR-j
ii=b+170
ij= *_i32(a,uint32(ii))
ik=b+174
kw=int64(*_u8(a,uint32(ik)))
kx=int64(*_u8(a,uint32(cX)))
ky=int64(*_u32(a,uint32(cV)))
eT=a0*z+int64(uint64(ky)>>(uint(aZ)%64))&l+a2*x+a3*w+aX*A+a4*B+a5*y+es>>(uint(e)%64)
eU=eT-j
ba=eL-eM&o+eU>>(uint(e)%64)
eV=base.I64_extend_i32_u(int32(uint32(ij)>>(uint(cW)%32))&aB)+a6*A+a7*B+a8*y+a9*x+ba*z
eW=eV-j
eX=aY*A+int64(uint64(base.I64_extend_i32_u(int32(uint32(ij)>>(uint(aC)%32)))|kw<<(uint(ao)%64)|kx<<(uint(L)%64))>>(uint(bE)%64))&l+a6*B+a7*y+a8*x+a9*z+ba*w+eW>>(uint(e)%64)
eY=eX-j
eZ=eT-eU&o+ey>>(uint(e)%64)
e0=eZ-j
bb=e0>>(uint(e)%64)
cY=b+167
kz=int64(*_u32(a,uint32(cY)))
cZ=b+162
il= *_i32(a,uint32(cZ))
im=b+166
kA=int64(*_u8(a,uint32(im)))
kB=int64(*_u8(a,uint32(cY)))
e1=a8*A+int64(uint64(base.I64_extend_i32_u(int32(uint32(il)>>(uint(aC)%32)))|kA<<(uint(ao)%64)|kB<<(uint(L)%64))>>(uint(a1)%64))&l+a9*B+ba*y
e2=e1-j
e3=a7*A+int64(uint64(kz)>>(uint(aZ)%64))&l+a8*B+a9*y+ba*x+e2>>(uint(e)%64)
e4=e3-j
kC=int64(*_u16(a,uint32(h0)))
kD=int64(*_u8(a,uint32(cZ)))
e5=ba*A+(kC|kD<<(uint(L)%64)&cD)
e6=e5-j
e7=base.I64_extend_i32_u(int32(uint32(il)>>(uint(cT)%32))&aB)+a9*A+ba*B+e6>>(uint(e)%64)
e8=e7-j
e9=e5-e6&o+bb*A
fa=bb*B+e7-e8&o+e9>>(uint(e)%64)
fb=bb*y+e1-e2&o+e8>>(uint(e)%64)+fa>>(uint(e)%64)
fc=e3+bb*x-e4&o+fb>>(uint(e)%64)
fd=bb*z+eV-eW&o+e4>>(uint(e)%64)+fc>>(uint(e)%64)
fe=eX+bb*w-eY&o+fd>>(uint(e)%64)
ff=eP-eQ&o+eY>>(uint(e)%64)+fe>>(uint(e)%64)
fg=eR-eS&o+ff>>(uint(e)%64)
fh=eH-eI&o+eS>>(uint(e)%64)+fg>>(uint(e)%64)
fi=eJ-eK&o+fh>>(uint(e)%64)
fj=ex-ey&o+eK>>(uint(e)%64)+fi>>(uint(e)%64)
cE=fj>>(uint(e)%64)+(eZ-e0&o)
bc=cE>>(uint(e)%64)
cf=bc*A+e9&l
*_u8(a,uint32(h0))=uint8(cf)
kE=int64(uint64(cf)>>(uint(ao)%64))
*_u8(a,uint32(b+161))=uint8(kE)
bG=bc*B+fa&l+cf>>(uint(e)%64)
fk=11
kF=int64(uint64(bG)>>(uint(fk)%64))
*_u8(a,uint32(b+164))=uint8(kF)
kG=int64(uint64(bG)>>(uint(bF)%64))
*_u8(a,uint32(b+163))=uint8(kG)
fl=31
cF=5
kH=int64(uint64(cf)>>(uint(L)%64))&fl|bG<<(uint(cF)%64)
*_u8(a,uint32(cZ))=uint8(kH)
cg=bc*y+fb&l+bG>>(uint(e)%64)
kI=int64(uint64(cg)>>(uint(ce)%64))
*_u8(a,uint32(im))=uint8(kI)
fm=1572864
fn=19
kJ=cg<<(uint(a1)%64)|int64(uint64(bG&fm)>>(uint(fn)%64))
*_u8(a,uint32(b+165))=uint8(kJ)
bH=bc*x+fc&l+cg>>(uint(e)%64)
fo=9
kK=int64(uint64(bH)>>(uint(fo)%64))
*_u8(a,uint32(b+169))=uint8(kK)
kL=int64(uint64(bH)>>(uint(bE)%64))
*_u8(a,uint32(b+168))=uint8(kL)
fp=2080768
fq=14
kM=bH<<(uint(aZ)%64)|int64(uint64(cg&fp)>>(uint(fq)%64))
*_u8(a,uint32(cY))=uint8(kM)
bI=bc*z+fd&l+bH>>(uint(e)%64)
kN=int64(uint64(bI)>>12)
*_u8(a,uint32(b+172))=uint8(kN)
fr=4
kO=int64(uint64(bI)>>(uint(fr)%64))
*_u8(a,uint32(b+171))=uint8(kO)
fs=17
kP=bI<<(uint(fr)%64)|int64(uint64(bH&1966080)>>(uint(fs)%64))
*_u8(a,uint32(ii))=uint8(kP)
ch=bc*w+fe&l+bI>>(uint(e)%64)
kQ=int64(uint64(ch)>>(uint(aZ)%64))
*_u8(a,uint32(ik))=uint8(kQ)
kR=ch<<(uint(bE)%64)|int64(uint64(bI&1048576)>>20)
*_u8(a,uint32(b+173))=uint8(kR)
bJ=ff&l+ch>>(uint(e)%64)
kS=int64(uint64(bJ)>>10)
*_u8(a,uint32(b+177))=uint8(kS)
kT=int64(uint64(bJ)>>(uint(a1)%64))
*_u8(a,uint32(b+176))=uint8(kT)
kU=bJ<<(uint(ce)%64)|int64(uint64(ch&2064384)>>15)
*_u8(a,uint32(cX))=uint8(kU)
ci=fg&l+bJ>>(uint(e)%64)
kV=int64(uint64(ci)>>13)
*_u8(a,uint32(ie))=uint8(kV)
kW=int64(uint64(ci)>>(uint(cF)%64))
*_u8(a,uint32(id))=uint8(kW)
cj=fh&l+ci>>(uint(e)%64)
*_u8(a,uint32(h8))=uint8(cj)
kX=ci<<(uint(bF)%64)|int64(uint64(bJ&1835008)>>18)
*_u8(a,uint32(b+178))=uint8(kX)
kY=int64(uint64(cj)>>(uint(ao)%64))
*_u8(a,uint32(b+182))=uint8(kY)
bK=fi&l+cj>>(uint(e)%64)
kZ=int64(uint64(bK)>>(uint(fk)%64))
*_u8(a,uint32(b+185))=uint8(kZ)
k0=int64(uint64(bK)>>(uint(bF)%64))
*_u8(a,uint32(b+184))=uint8(k0)
k1=int64(uint64(cj)>>(uint(L)%64))&fl|bK<<(uint(cF)%64)
*_u8(a,uint32(cU))=uint8(k1)
ck=fj&l+bK>>(uint(e)%64)
k2=int64(uint64(ck)>>(uint(ce)%64))
*_u8(a,uint32(h5))=uint8(k2)
k3=ck<<(uint(a1)%64)|int64(uint64(bK&fm)>>(uint(fn)%64))
*_u8(a,uint32(b+186))=uint8(k3)
ft=ck>>(uint(e)%64)
cG=ft+cE&l
k4=int64(uint64(cG)>>(uint(fs)%64))
*_u8(a,uint32(ig))=uint8(k4)
k5=int64(uint64(cG)>>(uint(fo)%64))
*_u8(a,uint32(b+190))=uint8(k5)
k6=cG<<(uint(aZ)%64)|int64(uint64(ck&fp)>>(uint(fq)%64))
*_u8(a,uint32(cV))=uint8(k6)
k7=base.I64_extend_i32_u(int32(uint32(base.I32_wrap_i64(ft)+base.I32_wrap_i64(cE))>>1))
*_u8(a,uint32(b+189))=uint8(k7)
mw=int32(*_u8(a,uint32(b)+288))
mx=mw&248
*_u8(a,uint32(b)+288)=uint8(mx)
my=int32(*_u8(a,uint32(b)+319))
in=63
mz=my&in|64
*_u8(a,uint32(b)+319)=uint8(mz)
io=b+288
k8=int64(*_u16(a,uint32(b+309)))
ip=b+311
k9=int64(*_u8(a,uint32(ip)))
p=16
bd=2031616
N=k8|k9<<(uint(p)%64)&bd
iq=b+188
mA= *_i32(a,uint32(iq))
c0=7
O=base.I64_extend_i32_u(int32(uint32(mA)>>(uint(c0)%32)))
ir=b+183
is= *_i32(a,uint32(ir))
al=24
la=int64(*_u8(a,uint32(b+187)))
C=8
lb=int64(*_u8(a,uint32(iq)))
ap=2
h=2097151
P=int64(uint64(base.I64_extend_i32_u(int32(uint32(is)>>(uint(al)%32)))|la<<(uint(C)%64)|lb<<(uint(p)%64))>>(uint(ap)%64))&h
it= *_i32(a,uint32(ip))
bu=5
am=2097151
Q=base.I64_extend_i32_u(int32(uint32(it)>>(uint(bu)%32))&am)
lc=int64(*_u16(a,uint32(b+181)))
ld=int64(*_u8(a,uint32(ir)))
R=lc|ld<<(uint(p)%64)&bd
iu=b+316
mB= *_i32(a,uint32(iu))
S=base.I64_extend_i32_u(int32(uint32(mB)>>(uint(c0)%32)))
le=int64(*_u8(a,uint32(b+315)))
lf=int64(*_u8(a,uint32(iu)))
T=int64(uint64(base.I64_extend_i32_u(int32(uint32(it)>>(uint(al)%32)))|le<<(uint(C)%64)|lf<<(uint(p)%64))>>(uint(ap)%64))&h
U=base.I64_extend_i32_u(int32(uint32(is)>>(uint(bu)%32))&am)
iv=b+303
iw= *_i32(a,uint32(iv))
lg=int64(*_u8(a,uint32(b+307)))
lh=int64(*_u8(a,uint32(b+308)))
be=3
V=int64(uint64(base.I64_extend_i32_u(int32(uint32(iw)>>(uint(al)%32)))|lg<<(uint(C)%64)|lh<<(uint(p)%64))>>(uint(be)%64))
ix=b+175
iy= *_i32(a,uint32(ix))
li=int64(*_u8(a,uint32(b+179)))
lj=int64(*_u8(a,uint32(b+180)))
W=int64(uint64(base.I64_extend_i32_u(int32(uint32(iy)>>(uint(al)%32)))|li<<(uint(C)%64)|lj<<(uint(p)%64))>>(uint(be)%64))
fu=Q*U+V*O+N*P+W*S+R*T
f= -1048576
fv=fu-f
c=21
fw=N*O+P*Q+R*S+T*U+int64(uint64(fv)>>(uint(c)%64))
fx=fw-f
fy=S*U+O*Q+P*T
fz=fy-f
fA=562949951324160
bf=int64(uint64(fx)>>(uint(c)%64))+(fy-fz&fA)
D=470296
fB=O*T+P*S+int64(uint64(fz)>>(uint(c)%64))
fC=fB-f
bg=fB-fC&fA
E=666643
g= -2097152
bh=fw-fx&g
F=654183
c1=6
X=base.I64_extend_i32_u(int32(uint32(iw)>>(uint(c1)%32))&am)
Y=base.I64_extend_i32_u(int32(uint32(iy)>>(uint(c1)%32))&am)
iz= *_i32(a,uint32(b+298))
lk=int64(*_u8(a,uint32(b+302)))
ll=int64(*_u8(a,uint32(iv)))
bL=1
Z=int64(uint64(base.I64_extend_i32_u(int32(uint32(iz)>>(uint(al)%32)))|lk<<(uint(C)%64)|ll<<(uint(p)%64))>>(uint(bL)%64))&h
iA= *_i32(a,uint32(b+170))
lm=int64(*_u8(a,uint32(b+174)))
ln=int64(*_u8(a,uint32(ix)))
aa=int64(uint64(base.I64_extend_i32_u(int32(uint32(iA)>>(uint(al)%32)))|lm<<(uint(C)%64)|ln<<(uint(p)%64))>>(uint(bL)%64))&h
fD=Z*O+P*X+U*V+Q*W+N*R+aa*S+T*Y
fE=fD-f
fF=P*V+X*O+Q*R+N*U+S*Y+T*W+int64(uint64(fE)>>(uint(c)%64))
fG=fF-f
bi=fu-fv&g+int64(uint64(fG)>>(uint(c)%64))
G= -997805
lo=int64(*_u16(a,uint32(io)))
iB=b+290
lp=int64(*_u8(a,uint32(iB)))
ab=lo|lp<<(uint(p)%64)&bd
iC= *_i32(a,uint32(iB))
ac=base.I64_extend_i32_u(int32(uint32(iC)>>(uint(bu)%32))&am)
iD=b+295
lq=int64(*_u32(a,uint32(iD)))
bj=7
ad=int64(uint64(lq)>>(uint(bj)%64))&h
c2=4
ae=base.I64_extend_i32_u(int32(uint32(iz)>>(uint(c2)%32))&am)
lr=int64(*_u8(a,uint32(b+294)))
ls=int64(*_u8(a,uint32(iD)))
af=int64(uint64(base.I64_extend_i32_u(int32(uint32(iC)>>(uint(al)%32)))|lr<<(uint(C)%64)|ls<<(uint(p)%64))>>(uint(ap)%64))&h
iE=b+167
lt=int64(*_u32(a,uint32(iE)))
ag=int64(uint64(lt)>>(uint(bj)%64))&h
ah=base.I64_extend_i32_u(int32(uint32(iA)>>(uint(c2)%32))&am)
iF=b+162
iG= *_i32(a,uint32(iF))
lu=int64(*_u8(a,uint32(b+166)))
lv=int64(*_u8(a,uint32(iE)))
ai=int64(uint64(base.I64_extend_i32_u(int32(uint32(iG)>>(uint(al)%32)))|lu<<(uint(C)%64)|lv<<(uint(p)%64))>>(uint(ap)%64))&h
lw=int64(*_u16(a,uint32(b+160)))
lx=int64(*_u8(a,uint32(iF)))
aj=lw|lx<<(uint(p)%64)&bd
ak=base.I64_extend_i32_u(int32(uint32(iG)>>(uint(bu)%32))&am)
iH=b+247
iI= *_i32(a,uint32(iH))
ly=int64(*_u16(a,uint32(b+245)))
lz=int64(*_u8(a,uint32(iH)))
fH=ly+(R*ab+W*ac+aa*ad+ae*ah+Y*af+X*ai+Z*ag+V*ak+N*aj)+lz<<(uint(p)%64)&bd
fI=fH-f
fJ=ab*U+R*ac+ad*Y+aa*ae+af*W+X*ag+Z*ah+V*ai+aj*Q+N*ak+base.I64_extend_i32_u(int32(uint32(iI)>>(uint(bu)%32))&am)+int64(uint64(fI)>>(uint(c)%64))
fK=fJ-f
iJ=b+239
iK= *_i32(a,uint32(iJ))
lA=int64(*_u8(a,uint32(b+243)))
lB=int64(*_u8(a,uint32(b+244)))
fL=base.I64_extend_i32_u(int32(uint32(iK)>>(uint(c1)%32))&am)+(Y*ab+aa*ac+ad*ag+ae*ai+af*ah+X*aj+Z*ak)
fM=fL-f
fN=W*ab+Y*ac+ad*ah+ae*ag+aa*af+X*ak+Z*ai+V*aj+int64(uint64(base.I64_extend_i32_u(int32(uint32(iK)>>(uint(al)%32)))|lA<<(uint(C)%64)|lB<<(uint(p)%64))>>(uint(be)%64))+int64(uint64(fM)>>(uint(c)%64))
fO=fN-f
fP=bh*D+bf*E+bi*F+int64(uint64(fO)>>(uint(c)%64))+fH-fI&g
fQ=fP-f
fR=bf*D+bg*E+bh*F+bi*G+fJ-fK&g+fQ>>(uint(c)%64)
fS=fR-f
fT=O*S
fU=fT-f
bk=int64(uint64(fU)>>(uint(c)%64))
H= -683901
fV=P*ae+O*ad+R*X+Z*U+V*W+Q*aa+N*Y+S*ag+T*ah
fW=fV-f
fX=U*X+O*ae+P*Z+R*V+Q*Y+N*W+S*ah+T*aa+int64(uint64(fW)>>(uint(c)%64))
fY=fX-f
fZ=fD+bk*H-fE&g+int64(uint64(fY)>>(uint(c)%64))
f0=fZ-f
bl=fF-fG&g+f0>>(uint(c)%64)
lC=int64(*_u8(a,uint32(b+251)))
iL=b+252
lD=int64(*_u8(a,uint32(iL)))
f1=P*ab+U*ac+W*ad+Y*ae+R*af+X*ah+Z*aa+V*ag+Q*ak+N*ai+T*aj+int64(uint64(base.I64_extend_i32_u(int32(uint32(iI)>>(uint(al)%32)))|lC<<(uint(C)%64)|lD<<(uint(p)%64))>>(uint(ap)%64))&h
bm=fT-fU&2251799811588096+int64(uint64(fC)>>(uint(c)%64))
I=136657
f2=f1-f
f3=f1+(bg*D+bm*E+bf*F+bh*G+bi*I+int64(uint64(fK)>>(uint(c)%64)))-f2&g
f4=f3-f
f5=fS>>(uint(c)%64)+bl*H+f3-f4&g
f6=U*ad+O*ac+R*ae+P*af+X*Y+Z*W+aa*V+Q*ag+N*ah+S*ak+T*ai
f7=f6-f
f8=U*ae+P*ad+O*af+X*W+Z*R+Y*V+Q*ah+N*aa+S*ai+T*ag+int64(uint64(f7)>>(uint(c)%64))
f9=f8-f
ga=fV+bk*G+bm*I+bg*H-fW&g+int64(uint64(f9)>>(uint(c)%64))
gb=ga-f
gc=bm*H+bk*I+fX-fY&g+gb>>(uint(c)%64)
gd=gc-f
bn=fZ-f0&g+gd>>(uint(c)%64)
bo=gc-gd&g
iM= *_i32(a,uint32(b+234))
lE=int64(*_u8(a,uint32(b+238)))
lF=int64(*_u8(a,uint32(iJ)))
ge=base.I64_extend_i32_u(int32(uint32(iM)>>(uint(c2)%32))&am)+(ab*ah+ac*ag+ad*ak+ae*aj+af*ai)
gf=ge-f
gg=aa*ab+ac*ah+ad*ai+ae*ak+af*ag+Z*aj+int64(uint64(base.I64_extend_i32_u(int32(uint32(iM)>>(uint(al)%32)))|lE<<(uint(C)%64)|lF<<(uint(p)%64))>>(uint(bL)%64))&h+int64(uint64(gf)>>(uint(c)%64))
gh=gg-f
gi=fL+bi*E-fM&g+int64(uint64(gh)>>(uint(c)%64))
gj=gi-f
gk=bi*D+bh*E+fN+gj>>(uint(c)%64)-fO&g
gl=gk-f
gm=bn*I+bl*G+bo*H+gl>>(uint(c)%64)+fP-fQ&g
gn=gm-f
gp=bn*H+bl*I+fR-fS&g+gn>>(uint(c)%64)
gq=gp-f
gr=f5-f
mC= *_i32(a,uint32(iL))
gs=base.I64_extend_i32_u(int32(uint32(mC)>>(uint(c0)%32)))+(O*ab+P*ac+R*ad+W*ae+U*af+X*aa+Z*Y+V*ah+Q*ai+N*ag+S*aj+T*ak)+int64(uint64(f2)>>(uint(c)%64))
gt=gs-f
gu=bm*F+bk*D+bg*G+f6+bf*I+bh*H-f7&g+int64(uint64(gt)>>(uint(c)%64))
gv=gu-f
gw=bm*G+bk*F+bg*I+bf*H+f8-f9&g+gv>>(uint(c)%64)
gx=gw-f
bp=ga-gb&g+gx>>(uint(c)%64)
bq=gw-gx&g
gy=gi+bl*D-gj&g+bn*F+bo*G+bp*I+bq*H
gz=gy-f
gA=bn*G+bl*F+bo*I+gk-gl&g+bp*H+gz>>(uint(c)%64)
gB=gA-f
gC=bm*D+bk*E+bg*F+bf*G+bh*I+bi*H+gs-gt&g+f4>>(uint(c)%64)
gD=gC-f
br=gu-gv&g+gD>>(uint(c)%64)
iN=b+231
lG=int64(*_u32(a,uint32(iN)))
iO=b+226
iP= *_i32(a,uint32(iO))
lH=int64(*_u8(a,uint32(b+230)))
lI=int64(*_u8(a,uint32(iN)))
gE=ab*ai+ac*ak+af*aj+int64(uint64(base.I64_extend_i32_u(int32(uint32(iP)>>(uint(al)%32)))|lH<<(uint(C)%64)|lI<<(uint(p)%64))>>(uint(ap)%64))&h
gF=gE-f
gG=ab*ag+ac*ai+ad*aj+af*ak+int64(uint64(lG)>>(uint(bj)%64))&h+int64(uint64(gF)>>(uint(c)%64))
gH=gG-f
gI=ge-gf&g+int64(uint64(gH)>>(uint(c)%64))+bn*E+bo*D+br*I+bp*F+bq*G
gJ=gI-f
gK=bl*E+gg-gh&g+bn*D+bo*F+br*H+bp*G+bq*I+gJ>>(uint(c)%64)
gL=gK-f
gM=gC-gD&g+gr>>(uint(c)%64)
gN=gM-f
bs=gN>>(uint(c)%64)
lJ=int64(*_u16(a,uint32(b+224)))
lK=int64(*_u8(a,uint32(iO)))
gO=ab*aj+(lJ|lK<<(uint(p)%64)&bd)
gP=gO-f
gQ=base.I64_extend_i32_u(int32(uint32(iP)>>(uint(bu)%32))&am)+(ab*ak+ac*aj)+int64(uint64(gP)>>(uint(c)%64))
gR=gQ-f
gS=gE+int64(uint64(gR)>>(uint(c)%64))-gF&g+br*F+bp*E+bq*D
gT=gS-f
gU=gG-gH&g+bo*E+br*G+bp*D+bq*F+gT>>(uint(c)%64)
gV=gU-f
gW=gO-gP&17592183947264+br*E
gX=gW-f
gY=gQ-gR&g+br*D+bq*E+gX>>(uint(c)%64)
gZ=gY-f
g0=gW-gX&g+bs*E
g1=gY+bs*D-gZ&g+g0>>(uint(c)%64)
g2=gS+bs*F-gT&g+gZ>>(uint(c)%64)+g1>>(uint(c)%64)
g3=gU+bs*G-gV&g+g2>>(uint(c)%64)
g4=gI+bs*I-gJ&g+gV>>(uint(c)%64)+g3>>(uint(c)%64)
g5=gK+bs*H-gL&g+g4>>(uint(c)%64)
g6=gy-gz&g+gL>>(uint(c)%64)+g5>>(uint(c)%64)
g7=gA-gB&g+g6>>(uint(c)%64)
g8=gm-gn&g+gB>>(uint(c)%64)+g7>>(uint(c)%64)
g9=gp-gq&g+g8>>(uint(c)%64)
ha=f5+gq>>(uint(c)%64)-gr&g+g9>>(uint(c)%64)
cH=ha>>(uint(c)%64)+(gM-gN&g)
bt=cH>>(uint(c)%64)
cl=bt*E+g0&h
*_u8(a,uint32(hv))=uint8(cl)
lL=int64(uint64(cl)>>(uint(C)%64))
*_u8(a,uint32(l0+33))=uint8(lL)
bM=bt*D+g1&h+cl>>(uint(c)%64)
hb=11
lM=int64(uint64(bM)>>(uint(hb)%64))
*_u8(a,uint32(l0+36))=uint8(lM)
lN=int64(uint64(bM)>>(uint(be)%64))
*_u8(a,uint32(l0+35))=uint8(lN)
hc=31
cI=5
lO=int64(uint64(cl)>>(uint(p)%64))&hc|bM<<(uint(cI)%64)
*_u8(a,uint32(l0+34))=uint8(lO)
cm=bt*F+g2&h+bM>>(uint(c)%64)
cJ=6
lP=int64(uint64(cm)>>(uint(cJ)%64))
*_u8(a,uint32(l0+38))=uint8(lP)
hd=1572864
he=19
lQ=cm<<(uint(ap)%64)|int64(uint64(bM&hd)>>(uint(he)%64))
*_u8(a,uint32(l0+37))=uint8(lQ)
bN=bt*G+g3&h+cm>>(uint(c)%64)
hf=9
lR=int64(uint64(bN)>>(uint(hf)%64))
*_u8(a,uint32(l0+41))=uint8(lR)
lS=int64(uint64(bN)>>(uint(bL)%64))
*_u8(a,uint32(l0+40))=uint8(lS)
hg=2080768
hh=14
lT=bN<<(uint(bj)%64)|int64(uint64(cm&hg)>>(uint(hh)%64))
*_u8(a,uint32(l0+39))=uint8(lT)
bO=bt*I+g4&h+bN>>(uint(c)%64)
lU=int64(uint64(bO)>>12)
*_u8(a,uint32(l0+44))=uint8(lU)
hi=4
lV=int64(uint64(bO)>>(uint(hi)%64))
*_u8(a,uint32(l0+43))=uint8(lV)
hj=17
lW=bO<<(uint(hi)%64)|int64(uint64(bN&1966080)>>(uint(hj)%64))
*_u8(a,uint32(l0+42))=uint8(lW)
cn=bt*H+g5&h+bO>>(uint(c)%64)
lX=int64(uint64(cn)>>(uint(bj)%64))
*_u8(a,uint32(l0+46))=uint8(lX)
lY=cn<<(uint(bL)%64)|int64(uint64(bO&1048576)>>20)
*_u8(a,uint32(l0+45))=uint8(lY)
bP=g6&h+cn>>(uint(c)%64)
lZ=int64(uint64(bP)>>10)
*_u8(a,uint32(l0+49))=uint8(lZ)
l5=int64(uint64(bP)>>(uint(ap)%64))
*_u8(a,uint32(l0+48))=uint8(l5)
l6=bP<<(uint(cJ)%64)|int64(uint64(cn&2064384)>>15)
*_u8(a,uint32(l0+47))=uint8(l6)
co=g7&h+bP>>(uint(c)%64)
l7=int64(uint64(co)>>13)
*_u8(a,uint32(l0+52))=uint8(l7)
l8=int64(uint64(co)>>(uint(cI)%64))
*_u8(a,uint32(l0+51))=uint8(l8)
cp=g8&h+co>>(uint(c)%64)
*_u8(a,uint32(l0+53))=uint8(cp)
l9=co<<(uint(be)%64)|int64(uint64(bP&1835008)>>18)
*_u8(a,uint32(l0+50))=uint8(l9)
ma=int64(uint64(cp)>>(uint(C)%64))
*_u8(a,uint32(l0+54))=uint8(ma)
bQ=g9&h+cp>>(uint(c)%64)
mb=int64(uint64(bQ)>>(uint(hb)%64))
*_u8(a,uint32(l0+57))=uint8(mb)
mc=int64(uint64(bQ)>>(uint(be)%64))
*_u8(a,uint32(l0+56))=uint8(mc)
md=int64(uint64(cp)>>(uint(p)%64))&hc|bQ<<(uint(cI)%64)
*_u8(a,uint32(l0+55))=uint8(md)
cq=ha&h+bQ>>(uint(c)%64)
me=int64(uint64(cq)>>(uint(cJ)%64))
*_u8(a,uint32(l0+59))=uint8(me)
mf=cq<<(uint(ap)%64)|int64(uint64(bQ&hd)>>(uint(he)%64))
*_u8(a,uint32(l0+58))=uint8(mf)
hk=cq>>(uint(c)%64)
cK=hk+cH&h
mg=int64(uint64(cK)>>(uint(hj)%64))
*_u8(a,uint32(l0+in))=uint8(mg)
mh=int64(uint64(cK)>>(uint(hf)%64))
*_u8(a,uint32(l0+62))=uint8(mh)
mi=cK<<(uint(bj)%64)|int64(uint64(cq&hg)>>(uint(hh)%64))
*_u8(a,uint32(l0+60))=uint8(mi)
mj=base.I64_extend_i32_u(int32(uint32(base.I32_wrap_i64(hk)+base.I32_wrap_i64(cH))>>1))
*_u8(a,uint32(l0+61))=uint8(mj)
mD=m.G0
bR=mD-16
*_i32(a,uint32(bR)+12)=io
bv=0
for{mE= *_i32(a,uint32(bR)+12)
cx=0
*_u8(a,uint32(mE+bv))=uint8(cx)
mF= *_i32(a,uint32(bR)+12)
*_u8(a,uint32(mF+bv+1))=uint8(cx)
mG= *_i32(a,uint32(bR)+12)
*_u8(a,uint32(mG+bv+2))=uint8(cx)
mH= *_i32(a,uint32(bR)+12)
*_u8(a,uint32(mH+bv+3))=uint8(cx)
iQ=bv+4
if 64!=iQ{bv=iQ
continue
}
break
break
}
mI=m.G0
bS=mI-16
*_i32(a,uint32(bS)+12)=b+224
bw=0
for{mJ= *_i32(a,uint32(bS)+12)
cy=0
*_u8(a,uint32(mJ+bw))=uint8(cy)
mK= *_i32(a,uint32(bS)+12)
*_u8(a,uint32(mK+bw+1))=uint8(cy)
mL= *_i32(a,uint32(bS)+12)
*_u8(a,uint32(mL+bw+2))=uint8(cy)
mM= *_i32(a,uint32(bS)+12)
*_u8(a,uint32(mM+bw+3))=uint8(cy)
iR=bw+4
if 64!=iR{bw=iR
continue
}
break
break
}
if l1!=0{*_i64(a,uint32(l1))=64
}else{}
m.G0=b+560
return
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
