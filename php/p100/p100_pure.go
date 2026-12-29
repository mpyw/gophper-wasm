//go:build !arm64 && !amd64

package p100
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p99"
"unsafe"
)
func Fn687(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var Q,ce,cf,cg,n,aZ,ch,ci,cj,a0,aj,a1,a2,ak,a3,e int32
var c,i,d,al,G,k,p,H,am,R,an,a4,ao,ap,aq,a5 int32
var ar,S,as,ck,j,b,o,cl,cm,a6,cn,co,a7,cp,at,T int32
var cq,cr,au,cs,ct,cu,a8,av,aw,a9,U,cv,cw,ax,cx,D int32
var cy,cz,ba,V,cA,cB,ay,bb,bc,bd,cC,cD,cE,cF,W,cG int32
var cH,az,cI,aA,aB,be,cJ,bf,cK,bg,aC,cL,cM,aD,bh,cN int32
var cO,cP,cQ,bi,bj,bk,bl,bm,cR,bn,cS,bo,cT,bp,cU,bq int32
var cV,cW,cX,x,cY,br,bs,bt,cZ,c0,bu,I,c1,c2,c3,bv int32
var c4,c5,c6,c7,aE,X,aF,aG,aH,c8,bw,bx,v,by,bz,f int32
var q,c9,da,db,dc,dd,de,df,y,dg,bA,dh,bB,bC,di,bD int32
var dj,aI,dk,dl,J,bE,dm,Y,dn,do,aJ,dp,bF,aK,dq,bG int32
var aL,Z,aM,aN,bH,bI,aa,ab,ac,dr,bJ,ds,bK,bL,r,dt int32
var bM,ad,du,bN,g,s,dv,dw,dx,dy,dz,dA,dB,z,dC,bO int32
var dD,bP,bQ,dE,bR,dF,aO,dG,dH,K,bS,dI,ae,dJ,dK,af int32
var dL,bT,h,t,dM,dN,dO,dP,dQ,dR,dS,bU,dT,bV,dU,bW int32
var bX,dV,bY,dW,aP,dX,dY,L,bZ,dZ,aQ,d0,b0,aR,E,N int32
var aS,b1,b2,b3,w,A,F,B,d1,b4,b5,b6,d2,d3,d4,d5 int32
var b7,C,d6,d7,b8,ag,d8,d9,aT,ea,aU,eb,b9,ah,ec,ai int32
var ca,ed,ee,ef,eg,aV,aW,aX,aY,O,P,eh,cb,cc,cd,u int32
var l int32
_=ck
Q=0
ce=m.G0
cf=m.G4
if ce-cf<65536{goto G
}
cg=m.G0
n=cg-16
m.G0=n
aZ=int32(*_u8(a,uint32(l1)))
if uint32((aZ+116)&255)<5{goto H
}
ch= *_i32(a,uint32(l0)+72)
ci=int32(*_u8(a,uint32(l1)+2))
cj=int32(*_u8(a,uint32(l1)+1))
a0= *_i32(a,uint32(l5))
*_i32(a,uint32(l5))=a0+1
if 1000<a0{goto k
}
aj=ch&2097152
a1=l6+4
if uint32((aZ+119)&255)<2{goto I
}
a2=3
J:ak= -1
a3=0
c=a3
d=l1+a2
G=a3
p=Q
am=ak
an=Q
ao=l1+cj<<8+ci
aq=ak
ar=Q
as=ak
e=c
i=d
al=G
k=p
H=am
R=an
a4=ao
ap=aq
a5=ar
S=as
a:ck=base.B2i32(65534<e)
if 65534<e{goto K
}
j=e
L:if 65534<e{goto M
}
b=i
N:o=int32(*_u8(a,uint32(b)))
switch o{case 0,120,121,122,123,124:goto O
case 1,2,4,5,23,24,25,26,27,28,118,125,126,145,146,147,148,149,150,169,170:bc=b
bd=o
goto p
case 3,155,157,159,161,163,166:goto P
case 6,7,8,9,10,11,12,13,18,19,20,21,22:bj=b
goto q
case 14:goto Q
case 15,16:goto R
case 17:goto S
case 29,30,31,32,35,36,43,48,49,56,61,62,69,74,75,82:goto T
case 33,34,37,38,39,40,42,44,45,46,47,50,51,52,53,55,57,58,59,60,63,64,65,66,68,70,71,72,73,76,77,78,79,81,83,84:goto U
case 41,54,67,80:goto V
case 85,86,89,90,94,96:goto W
case 87,88,95:goto X
case 91,92,97:goto Y
case 93:goto Z
default:l= -3
case 110,111,112:goto aa
case 113,114:goto ab
case 115,116:goto ac
case 117:goto ad
case 119:goto ae
case 127,128,129,130,131,132:goto af
case 133,134,136,140,141:goto i
case 135:goto ag
case 137,138,142,143:goto ah
case 139,144:goto ai
case 151,152,153,167:goto aj
case 154,156,158,160,162:goto ak
case 164,165:goto k
}
b:m.G0=n+16
return l
G:base.Wasm_trap_unreachable()
for{}
H:l=Q
goto b
k:l= -1
goto b
I:a2=5
goto J
K:j=65535
goto L
c:c=j
d=u
e=c
i=d
goto a
j:if 0<w{goto al
}
am:cb=65535
cc=w*P
if cb-j<cc{goto an
}
cd=cc+j
ao:c=cd
d=O
p=A
e=c
i=d
k=p
goto a
l:c=aY
d=b+al+3
G=0
p=aV
an=aW
as=aX
e=c
i=d
al=G
k=p
R=an
S=as
goto a
r:aV=1
aW=R
aX=S
aY=j
goto l
ap:O=B+1
P=0
goto j
P:eg=int32(*_u8(a,uint32(o)+uint32(_consts[0])))
u=b+eg
goto c
ak:ee=int32(*_u8(a,uint32(b)+1))
ef=int32(*_u8(a,uint32(o)+uint32(_consts[0])))
u=ee+(b+ef)
goto c
U:ec=int32(*_u8(a,uint32(o)+uint32(_consts[0])))
ai=b+ec
if l3==0{c=j
d=ai
e=c
i=d
goto a
}
ca=int32(*_u8(a,uint32(ai-1)))
if uint32(ca)<192{c=j
d=ai
e=c
i=d
goto a
}
ed=int32(*_u8(a,uint32(ca&63)+uint32(_consts[1])))
u=ai+ed
goto c
ad:d4=int32(*_u8(a,uint32(b)+2))
d5=int32(*_u8(a,uint32(b)+1))
b7=8
C=d4+(l2+d5<<(uint(b7)%32))
d6=int32(*_u8(a,uint32(C)+4))
d7=int32(*_u8(a,uint32(C)+3))
b8=d6|d7<<(uint(b7)%32)
if S==b8{aV=k
aW=R
aX=S
aY=j+R
goto l
}
ag=C
aq:d8=int32(*_u8(a,uint32(ag)+2))
d9=int32(*_u8(a,uint32(ag)+1))
aT=d8+(ag+d9<<8)
ea=int32(*_u8(a,uint32(aT)))
if ea==120{ag=aT
goto aq
}
if base.B2i32(uint32(b)<uint32(aT))&base.B2i32(uint32(C)<uint32(b))!=0{goto r
}
if l4!=0{goto ar
}
as: *_i32(a,uint32(n)+12)=C
*_i32(a,uint32(n)+8)=l4
ah=Fn687(m,l0,C,l2,l3,n+8,l5,l6)
a=m.M
if ah<0{goto at
}
aV=k
aW=ah
aX=b8
aY=j+ah
goto l
g:B=b+F
d1=int32(*_u8(a,uint32(B)))
b4=d1-98
if 11<uint32(b4){goto au
}
b5=int32(1)<<(uint(b4)%32)
if b5&1331!=0{goto ap
}
if b5&524!=0{goto av
}
d2=int32(*_u8(a,uint32(B)+2))
d3=int32(*_u8(a,uint32(B)+1))
O=B+5
P=d2|d3<<8
goto j
ab:ds=int32(*_u8(a,uint32(b)+1))
bK=ds<<8
bL=int32(*_u8(a,uint32(b)+2))
r=bK|bL
dt= *_i32(a,uint32(l6))
if r<=dt{goto aw
}
ax:ad=0
du=int32(*_u8(a,uint32(l0)+65))
if du&2!=0{E=ad
N=k
goto h
}
bN=0
g=l2
d:s=int32(*_u8(a,uint32(g)))
switch s-112{case 0:goto ay
case 1,2,3,4,5,6:goto az
case 7:goto aA
default:}
if s==0{z=bN
goto s
}
az:if uint32((s-125)&255)<=1{goto aB
}
switch s-85{case 0,1,2,3,4,5,9,10,11:goto aC
case 6,7,8,12:goto aD
default:case 52,53,57,58:goto aE
case 69,71,73,75,77:goto aF
}
dH=int32(*_u8(a,uint32(s)+uint32(_consts[0])))
K=g+dH
if l3==0{g=K
goto d
}
if 55<uint32((s-29)&255){g=K
goto d
}
bS=int32(*_u8(a,uint32(K-1)))
if uint32(bS)<192{g=K
goto d
}
dI=int32(*_u8(a,uint32(bS&63)+uint32(_consts[1])))
g=K+dI
goto d
ac:bu=0
I=5
if aj!=0{w=bu
A=k
F=I
goto g
}
c1=int32(*_u8(a,uint32(l0)+65))
if c1&2!=0{w=bu
A=k
F=I
goto g
}
c2=int32(*_u8(a,uint32(b)+4))
c3=int32(*_u8(a,uint32(b)+3))
bv=c2|c3<<8
if bv==0{goto aG
}
c4=int32(*_u16(a,uint32(l0)+108))
c5=int32(*_u8(a,uint32(b)+2))
c6=int32(*_u8(a,uint32(b)+1))
c7= *_i32(a,uint32(l6))
aE=c7
X=l0+112+c4*(c5|c6<<8)
aF=k
aG=2147483647
aH=bv
aH:c8=int32(*_u8(a,uint32(X)))
bw=c8<<8
bx=int32(*_u8(a,uint32(X)+1))
v=bw|bx
if aE<v{goto t
}
by= *_i32(a,uint32(l6+v<<2))
if by<0{goto t
}
bI=aE
aa=by
ab=aF
aI:if aa<aG{goto aJ
}
ac=aG
aK:if aa==0{goto aL
}
dr=int32(*_u16(a,uint32(l0)+108))
bJ=1
if bJ<aH{aE=bI
X=X+dr
aF=ab
aG=ac
aH=aH-bJ
goto aH
}
w=ac
A=ab
F=I
goto g
aa:if o==112{goto aM
}
cX=int32(*(*uint8)(unsafe.Add(a,_consts[2])))
x=b+cX
aN:cY=int32(*_u8(a,uint32(x)))
br=cY-98
if uint32(br)<=11{goto aO
}
c=j+1
d=x
e=c
i=d
goto a
Y:cT=int32(*_u8(a,uint32(o)+uint32(_consts[0])))
bp=2
cU=int32(*_u8(a,uint32(b)+3))
if uint32((cU-15)&255)<uint32(bp){goto aP
}
bq=0
aQ:u=cT+(b+bq)
goto c
W:cR=int32(*_u8(a,uint32(o)+uint32(_consts[0])))
bn=2
cS=int32(*_u8(a,uint32(b)+1))
if uint32((cS-15)&255)<uint32(bn){goto aR
}
bo=0
aS:u=cR+(b+bo)
goto c
Q:if l3!=0{goto k
}
bm=1
c=j+bm
d=b+bm
e=c
i=d
goto a
S:bl=1
c=j+bl
d=b+bl
e=c
i=d
goto a
q:bk=1
c=j+bk
d=bj+bk
e=c
i=d
goto a
R:bj=b+2
goto q
Z:cO=int32(*_u8(a,uint32(b)+2))
cP=int32(*_u8(a,uint32(b)+1))
cQ=int32(*_u8(a,uint32(b)+3))
if uint32((cQ-15)&255)<2{goto aT
}
bi=4
aU:c=cO|cP<<8+j
d=b+bi
e=c
i=d
goto a
V:aC=b+4
cL=int32(*_u8(a,uint32(b)+2))
cM=int32(*_u8(a,uint32(b)+1))
aD=cL|cM<<8+j
if l3==0{c=aD
d=aC
e=c
i=d
goto a
}
bh=int32(*_u8(a,uint32(b)+3))
if uint32(bh)<192{c=aD
d=aC
e=c
i=d
goto a
}
cN=int32(*_u8(a,uint32(bh&63)+uint32(_consts[1])))
c=aD
d=aC+cN
e=c
i=d
goto a
X:bf=2
cK=int32(*_u8(a,uint32(b)+1))
if uint32((cK-15)&255)<uint32(bf){goto aV
}
bg=bf
aW:c=j+1
d=b+bg
e=c
i=d
goto a
T:aA=b+2
aB=j+1
if l3==0{c=aB
d=aA
e=c
i=d
goto a
}
be=int32(*_u8(a,uint32(b)+1))
if uint32(be)<192{c=aB
d=aA
e=c
i=d
goto a
}
cJ=int32(*_u8(a,uint32(be&63)+uint32(_consts[1])))
c=aB
d=aA+cJ
e=c
i=d
goto a
aj:cF=int32(*_u8(a,uint32(o)+uint32(_consts[0])))
W=b+cF
aX:cG=int32(*_u8(a,uint32(W)+2))
cH=int32(*_u8(a,uint32(W)+1))
az=cG+(W+cH<<8)
cI=int32(*_u8(a,uint32(az)))
if cI==120{W=az
goto aX
}
u=az+3
goto c
ae:cD=int32(*_u8(a,uint32(b)+6))
cE=int32(*_u8(a,uint32(b)+5))
u=cD+(b+cE<<8)
goto c
p:cC=int32(*_u8(a,uint32(bd)+uint32(_consts[0])))
u=bc+cC
goto c
af:V=b
aY:cA=int32(*_u8(a,uint32(V)+2))
cB=int32(*_u8(a,uint32(V)+1))
ay=cA+(V+cB<<8)
bb=int32(*_u8(a,uint32(ay)))
if bb==120{V=ay
goto aY
}
bc=ay
bd=bb
goto p
O:if 0<=H{goto aZ
}
a0:D=j
u:if o!=120{goto a1
}
if D==0{goto a2
}
cy=int32(*_u8(a,uint32(b)+2))
cz=int32(*_u8(a,uint32(b)+1))
ba=0
c=ba
d=b+3
p=ba
am=D
ao=cy+(b+cz<<8)
e=c
i=d
k=p
H=am
a4=ao
goto a
ah:ct=int32(*_u8(a,uint32(b)+4))
cu=int32(*_u8(a,uint32(b)+3))
a8=ct|cu<<8
if aj==0{goto a3
}
a4:av=Fn687(m,l0,b,l2,l3,l4,l5,l6)
a=m.M
if av<0{l=av
goto b
}
aw=av
a9=a8
a5:U=b
a6:cv=int32(*_u8(a,uint32(U)+2))
cw=int32(*_u8(a,uint32(U)+1))
ax=cv+(U+cw<<8)
cx=int32(*_u8(a,uint32(ax)))
if cx==120{U=ax
goto a6
}
c=aw+j
d=ax+3
aq=a9
ar=aw
e=c
i=d
ap=aq
a5=ar
goto a
i:at=Fn687(m,l0,b,l2,l3,l4,l5,l6)
a=m.M
if at<0{l=at
goto b
}
T=b
a7:cq=int32(*_u8(a,uint32(T)+2))
cr=int32(*_u8(a,uint32(T)+1))
au=cq+(T+cr<<8)
cs=int32(*_u8(a,uint32(au)))
if cs==120{T=au
goto a7
}
c=at+j
d=au+3
e=c
i=d
goto a
ag:co=int32(*_u8(a,uint32(b)+3))
if co!=117{goto i
}
a7=3
cp=int32(*_u8(a,uint32(b)+6))
if cp==121{c=j
d=b+a7
G=a7
e=c
i=d
al=G
goto a
}
goto i
ai:cl=int32(*_u8(a,uint32(b)+2))
cm=int32(*_u8(a,uint32(b)+1))
a6=cl+(b+cm<<8)
cn=int32(*_u8(a,uint32(a6)))
if cn==120{goto i
}
u=a6+3
goto c
M:b=a4
goto N
a3:if a8==ap{aw=a5
a9=ap
goto a5
}
goto a4
aZ:if k!=0{D=H
goto u
}
if H<=j{D=H
goto u
}
goto a0
a1:l=D
goto b
a2:l=D
goto b
aV:bg=4
goto aW
aT:bi=6
goto aU
aR:bo=bn
goto aS
aP:bq=bp
goto aQ
aM:cV=int32(*_u8(a,uint32(b)+2))
cW=int32(*_u8(a,uint32(b)+1))
x=cV+(b+cW<<8)
goto aN
aO:bs=int32(1)<<(uint(br)%32)
if bs&1331!=0{goto a8
}
if bs&524==0{goto a9
}
bt=j+1
ba:c=bt
d=x+1
e=c
i=d
goto a
a9:cZ=int32(*_u8(a,uint32(x)+2))
c0=int32(*_u8(a,uint32(x)+1))
c=cZ|c0<<8+j
d=x+5
e=c
i=d
goto a
a8:bt=j
goto ba
aG:w=2147483647
A=k
F=I
goto g
t:bz=0
f=l2
e:q=int32(*_u8(a,uint32(f)))
switch q-112{case 0:goto bb
case 1,2,3,4,5,6:goto bc
case 7:goto bd
default:}
if q==0{y=bz
goto v
}
bc:if uint32((q-125)&255)<=1{goto be
}
switch q-85{case 0,1,2,3,4,5,9,10,11:goto bf
case 6,7,8,12:goto bg
default:case 52,53,57,58:goto bh
case 69,71,73,75,77:goto bi
}
dl=int32(*_u8(a,uint32(q)+uint32(_consts[0])))
J=f+dl
if l3==0{f=J
goto e
}
if 55<uint32((q-29)&255){f=J
goto e
}
bE=int32(*_u8(a,uint32(J-1)))
if uint32(bE)<192{f=J
goto e
}
dm=int32(*_u8(a,uint32(bE&63)+uint32(_consts[1])))
f=J+dm
goto e
bj:if y==0{goto bk
}
Y=y
bl:dn=int32(*_u8(a,uint32(Y)+2))
do=int32(*_u8(a,uint32(Y)+1))
aJ=dn+(Y+do<<8)
dp=int32(*_u8(a,uint32(aJ)))
if dp==120{Y=aJ
goto bl
}
bF=0
if uint32(b)<=uint32(y){goto w
}
if uint32(aJ)<=uint32(b){goto w
}
Z=bF
aM=1
x: *_i32(a,uint32(l6+v<<2))=Z
aN= *_i32(a,uint32(l6))
if v<=aN+1{goto y
}
bH=(bw+bx+(aN^ -1))<<2
if bH==0{goto y
}
base.MemoryFill(m,a1+aN<<2,int32(255),bH)
y: *_i32(a,uint32(l6))=v
bI=v
aa=Z
ab=aM
goto aI
m:dk=int32(*_u8(a,uint32(q)+uint32(_consts[0])))
f=dk+(f+aI)
goto e
bi:dj=int32(*_u8(a,uint32(f)+1))
aI=dj
goto m
bg:bC=2
di=int32(*_u8(a,uint32(f)+3))
if uint32((di-15)&255)<uint32(bC){goto bm
}
bD=0
bn:aI=bD
goto m
bf:bA=2
dh=int32(*_u8(a,uint32(f)+1))
if uint32((dh-15)&255)<uint32(bA){goto bo
}
bB=0
bp:aI=bB
goto m
bq:dg=int32(*_u8(a,uint32(q)+uint32(_consts[0])))
f=f+dg
goto e
v:goto bj
bd:db=int32(*_u8(a,uint32(f)+6))
dc=int32(*_u8(a,uint32(f)+5))
f=db+(f+dc<<8)
goto e
bb:c9=int32(*_u8(a,uint32(f)+2))
da=int32(*_u8(a,uint32(f)+1))
f=c9+(f+da<<8)
goto e
z:y=f
goto v
be:if v<bz{goto z
}
dd=int32(*_u8(a,uint32(q)+uint32(_consts[0])))
f=f+dd
goto e
bh:de=int32(*_u8(a,uint32(f)+4))
df=int32(*_u8(a,uint32(f)+3))
if de|df<<8!=v{goto bq
}
goto z
bo:bB=bA
goto bp
bm:bD=bC
goto bn
bk:l= -2
goto b
w:if l4!=0{goto br
}
bs: *_i32(a,uint32(n)+12)=y
*_i32(a,uint32(n)+8)=l4
aL=Fn687(m,l0,y,l2,l3,n+8,l5,l6)
a=m.M
if aL<0{l=aL
goto b
}
Z=aL
aM=aF
goto x
br:aK=l4
bt:dq= *_i32(a,uint32(aK)+4)
if y==dq{goto bu
}
bG= *_i32(a,uint32(aK))
if bG!=0{aK=bG
goto bt
}
goto bs
bu:Z=bF
aM=1
goto x
aJ:ac=aa
goto aK
aL:w=ac
A=ab
F=I
goto g
A:w=b2
A=b3
F=3
goto g
aw:bM= *_i32(a,uint32(l6+r<<2))
if 0<=bM{b2=bM
b3=k
goto A
}
goto ax
h: *_i32(a,uint32(l6+r<<2))=E
aS= *_i32(a,uint32(l6))
if r<=aS+1{goto B
}
b1=(bK+bL+(aS^ -1))<<2
if b1==0{goto B
}
base.MemoryFill(m,a1+aS<<2,int32(255),b1)
B: *_i32(a,uint32(l6))=r
b2=E
b3=N
goto A
bv:if z==0{goto bw
}
ae=z
bx:dJ=int32(*_u8(a,uint32(ae)+2))
dK=int32(*_u8(a,uint32(ae)+1))
af=dJ+(ae+dK<<8)
dL=int32(*_u8(a,uint32(af)))
if dL==120{ae=af
goto bx
}
if aj!=0{goto by
}
bz:if uint32(b)<=uint32(z){goto C
}
if uint32(af)<=uint32(b){goto C
}
E=ad
N=1
goto h
n:dG=int32(*_u8(a,uint32(s)+uint32(_consts[0])))
g=dG+(g+aO)
goto d
aF:dF=int32(*_u8(a,uint32(g)+1))
aO=dF
goto n
aD:bQ=2
dE=int32(*_u8(a,uint32(g)+3))
if uint32((dE-15)&255)<uint32(bQ){goto bA
}
bR=0
bB:aO=bR
goto n
aC:bO=2
dD=int32(*_u8(a,uint32(g)+1))
if uint32((dD-15)&255)<uint32(bO){goto bC
}
bP=0
bD:aO=bP
goto n
bE:dC=int32(*_u8(a,uint32(s)+uint32(_consts[0])))
g=g+dC
goto d
s:goto bv
aA:dx=int32(*_u8(a,uint32(g)+6))
dy=int32(*_u8(a,uint32(g)+5))
g=dx+(g+dy<<8)
goto d
ay:dv=int32(*_u8(a,uint32(g)+2))
dw=int32(*_u8(a,uint32(g)+1))
g=dv+(g+dw<<8)
goto d
D:z=g
goto s
aB:if r<bN{goto D
}
dz=int32(*_u8(a,uint32(s)+uint32(_consts[0])))
g=g+dz
goto d
aE:dA=int32(*_u8(a,uint32(g)+4))
dB=int32(*_u8(a,uint32(g)+3))
if dA|dB<<8!=r{goto bE
}
goto D
bC:bP=bO
goto bD
bA:bR=bQ
goto bB
bw:l= -2
goto b
by:bT=0
h=af
f:t=int32(*_u8(a,uint32(h)))
switch t-112{case 0:goto bF
case 1,2,3,4,5,6:goto bG
case 7:goto bH
default:}
if t==0{bU=bT
goto E
}
bG:if uint32((t-125)&255)<=1{goto bI
}
switch t-85{case 0,1,2,3,4,5,9,10,11:goto bJ
case 6,7,8,12:goto bK
default:case 52,53,57,58:goto bL
case 69,71,73,75,77:goto bM
}
dY=int32(*_u8(a,uint32(t)+uint32(_consts[0])))
L=h+dY
if l3==0{h=L
goto f
}
if 55<uint32((t-29)&255){h=L
goto f
}
bZ=int32(*_u8(a,uint32(L-1)))
if uint32(bZ)<192{h=L
goto f
}
dZ=int32(*_u8(a,uint32(bZ&63)+uint32(_consts[1])))
h=L+dZ
goto f
bN:if bU!=0{E=ad
N=k
goto h
}
goto bz
o:dX=int32(*_u8(a,uint32(t)+uint32(_consts[0])))
h=dX+(h+aP)
goto f
bM:dW=int32(*_u8(a,uint32(h)+1))
aP=dW
goto o
bK:bX=2
dV=int32(*_u8(a,uint32(h)+3))
if uint32((dV-15)&255)<uint32(bX){goto bO
}
bY=0
bP:aP=bY
goto o
bJ:bV=2
dU=int32(*_u8(a,uint32(h)+1))
if uint32((dU-15)&255)<uint32(bV){goto bQ
}
bW=0
bR:aP=bW
goto o
bS:dT=int32(*_u8(a,uint32(t)+uint32(_consts[0])))
h=h+dT
goto f
E:goto bN
bH:dO=int32(*_u8(a,uint32(h)+6))
dP=int32(*_u8(a,uint32(h)+5))
h=dO+(h+dP<<8)
goto f
bF:dM=int32(*_u8(a,uint32(h)+2))
dN=int32(*_u8(a,uint32(h)+1))
h=dM+(h+dN<<8)
goto f
F:bU=h
goto E
bI:if r<bT{goto F
}
dQ=int32(*_u8(a,uint32(t)+uint32(_consts[0])))
h=h+dQ
goto f
bL:dR=int32(*_u8(a,uint32(h)+4))
dS=int32(*_u8(a,uint32(h)+3))
if dR|dS<<8!=r{goto bS
}
goto F
bQ:bW=bV
goto bR
bO:bY=bX
goto bP
C:if l4!=0{goto bT
}
bU: *_i32(a,uint32(n)+12)=z
*_i32(a,uint32(n)+8)=l4
aR=Fn687(m,l0,z,l2,l3,n+8,l5,l6)
a=m.M
if aR<0{l=aR
goto b
}
E=aR
N=k
goto h
bT:aQ=l4
bV:d0= *_i32(a,uint32(aQ)+4)
if z==d0{goto bW
}
b0= *_i32(a,uint32(aQ))
if b0!=0{aQ=b0
goto bV
}
goto bU
bW:E=ad
N=1
goto h
au:O=B
P=1
goto j
av:b6=1
O=B+b6
P=b6
goto j
ar:aU=l4
bX:eb= *_i32(a,uint32(aU)+4)
if eb==C{goto r
}
b9= *_i32(a,uint32(aU))
if b9!=0{aU=b9
goto bX
}
goto as
at:l=ah
goto b
al:eh=base.I32_div_u_s(int32(2147483647),w)
if uint32(eh)<uint32(P){c=65535
d=O
p=A
e=c
i=d
k=p
goto a
}
goto am
an:cd=cb
goto ao
}
func Fn1560(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var T,A,e,dj,dk,J,b,dl,dm,dn,do,dp,a6,ap,dq,dr int32
var ds,dt,a7,du,a8,K,dv,dw,dx,dy,dz,a9,dA,dB,ba,U int32
var bb,bc,bd,be,dC,dD,dE,dF,aq,bf,bg,bh,bi,dG,dH,dI int32
var dJ,bj,ar,dK,bk,dL,dM,as,bl,bm,bn,bo,dN,dO,dP,dQ int32
var at,bp,bq,br,bs,dR,dS,dT,dU,bt,dV,dW,V,B,dX,L int32
var bu,dY,dZ,d0,d1,bv,C,bw,d2,d3,d4,d5,d6,d7,bx,by int32
var d8,bz,au,av,d9,aw,ea,bA,t,N,eb,ec,ed,ee,ef,eg int32
var eh,ei,ej,ek,el,em,en,eo,bB,W,bC,bD,bE,bF,ep,eq int32
var er,es,X,ax,bG,bH,bI,bJ,et,eu,bK,ev,ew,ex,ey,ez int32
var eA,eB,eC,D,eD,O,eE,eF,eG,eH,ay,eI,eJ,eK,eL,eM int32
var eN,bL,u,eO,eP,eQ,bM,az,bN,bO,eR,eS,eT,g,eU,Y int32
var eV,eW,v,bP,bQ,bR,q,aA,eX,eY,eZ,e0,bS,e1,e2,bT int32
var bU,Z,bV,bW,e3,e4,bX,bY,aB,e5,e6,e7,e8,aC,aD,e9 int32
var bZ,b0,b1,aa,b2,b3,b4,b5,w,p,fa,aE,fb,fc,fd,fe int32
var b6,ff,fg,b7,b8,ab,b9,ca,fh,fi,cb,cc,aF,fj,fk,fl int32
var fm,aG,aH,fn,cd,ac,ce,fo,cf,fp,aI,cg,fq,fr,fs,ft int32
var c,x,ad,fu,fv,fw,n,fx,fy,fz,fA,fB,fC,h,fD,fE int32
var fF,fG,ch,ci,cj,ae,af,ag,fH,r,fI,aJ,fJ,ck,fK,cl int32
var fL,fM,cm,fN,fO,fP,cn,fQ,f,co,aK,fR,E,aL,aM,cp int32
var aN,fS,fT,cq,cr,aO,cs,fU,fV,fW,fX,fY,fZ,aP,f0,ct int32
var ah,ai,f1,f2,f3,cu,f4,cv,f5,f6,cw,f7,f8,cx,cy,f9 int32
var ga,cz,cA,aj,cB,cC,gb,gc,gd,ge,cD,gf,cE,P,aQ,gg int32
var gh,gi,y,aR,Q,gj,ak,gk,al,cF,d,j,aS,cG,aT,cH int32
var aU,gl,cI,gm,gn,gp,F,o,G,s,aV,aW,gq,gr,cJ,cK int32
var cL,cM,aX,aY,gs,gt,cN,cO,cP,cQ,cR,cS,k,l,aZ,R int32
var cT,gu,cU,cV,a0,cW,cX,z,cY,cZ,a1,gv,gw,gx,gy,gz int32
var c0,am,a2,a3,an,gA,gB,i,gC,c1,c2,c3,gD,gE,gF,c4 int32
var gG,gH,gI,gJ,c5,gK,gL,c6,c7,gM,gN,c8,c9,ao,da,db int32
var gO,gP,gQ,gR,gS,gT,a4,dc,gU,gV,dd,de,S,gW,df,dg int32
var gX,gY,gZ,a5,g0,g1,g2,g3,H int32
var dh,di,g4,I int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=dA,dC,dE,dG,dL,dN,dP,dR,dT,eb,ee,eg,ei,el,en,ep
_,_,_,_,_,_,_,_,_,_,_,_,_,_=er,et,ev,eL,f5,f7,f9,gb,gD,gI,gK,gM,gO,g1
T=0
A=m.G0
e=A+ -64
m.G0=e
dj= *_i32(a,uint32(l1)+32)
dk= *_i32(a,uint32(dj)+4)
if dk==9{goto M
}
eS= *_i32(a,uint32(l0)+4)
eT=int32(*_u8(a,uint32(eS)+25))
g=Fn4138(m)
a=m.M
eU=m.ExcPending
if eU!=0{goto a
}
*_i32(a,uint32(g)+52)=eT
Y=Fn3934(m,g)
a=m.M
eV=m.ExcPending
if eV!=0{goto a
}
eW= *_i32(a,uint32(g)+92)
v= *_i32(a,uint32(l1)+8)
if v==0{goto N
}
bP=Fn37997(m,v)
a=m.M
bQ=0
if bQ<bP{goto O
}
bR=bQ
P:q=bR
Q:aA=0
if v==aA{aC=aA
goto p
}
if q==0{aC=aA
goto p
}
eX=21700304
eY=int32(*_u8(a,uint32(v+q-1)))
eZ=int32(*_u8(a,uint32(eY)+uint32(_consts[3])))
e0=int32(*_u8(a,uint32(v)))
bS=int32(*_u8(a,uint32(e0)+uint32(_consts[3])))
e1= *(*int32)(unsafe.Add(a,_consts[4]))
e2=base.I32_rem_u_s(eZ*(bS*bS)+q,e1)
bT=e2<<4
bU= *_i32(a,uint32(bT)+uint32(_consts[5]))
if bU==0{goto q
}
Z=bT+21700320
bV=bU
R:bW= *_i32(a,uint32(Z)+8)
if q==bW{goto S
}
if uint32(q)<uint32(bW){goto q
}
T:e4= *_i32(a,uint32(Z)+12)
bX=e4<<4
bY= *_i32(a,uint32(bX)+uint32(_consts[6]))
if bY!=0{Z=eX+bX
bV=bY
goto R
}
q:aB=0
U:if aB!=0{goto V
}
e6= *(*int32)(unsafe.Add(a,_consts[7]))
e7=Fn3772(m,eW,e6,v,q)
a=m.M
e8=m.ExcPending
if e8!=0{goto a
}
aC=e7
p:aD=aC
W:if aD!=0{goto X
}
bZ=0
Y: *_i32(a,uint32(Y)+4)=bZ
b0=9844351
b1= *_i32(a,uint32(l1)+36)
if b1==0{w=b0
p=T
goto r
}
aa= *_i32(a,uint32(b1)+8)
if aa==0{w=b0
p=T
goto r
}
if aa==0{goto Z
}
b2=Fn37997(m,aa)
a=m.M
b3=0
if b3<b2{goto aa
}
b4=b3
ab:b5=b4
ac:w=aa
p=b5
r:fa= *_i32(a,uint32(g)+104)
aE=0
if w==aE{aG=aE
goto s
}
if p==0{aG=aE
goto s
}
fb=21698832
fc=int32(*_u8(a,uint32(w+p-1)))
fd=int32(*_u8(a,uint32(fc)+uint32(_consts[3])))
fe=int32(*_u8(a,uint32(w)))
b6=int32(*_u8(a,uint32(fe)+uint32(_consts[3])))
ff= *(*int32)(unsafe.Add(a,_consts[8]))
fg=base.I32_rem_u_s(fd*(b6*b6)+p,ff)
b7=fg<<4
b8= *_i32(a,uint32(b7)+uint32(_consts[9]))
if b8==0{goto t
}
ab=b7+21698848
b9=b8
ad:ca= *_i32(a,uint32(ab)+8)
if p==ca{goto ae
}
if uint32(p)<uint32(ca){goto t
}
af:fi= *_i32(a,uint32(ab)+12)
cb=fi<<4
cc= *_i32(a,uint32(cb)+uint32(_consts[10]))
if cc!=0{ab=fb+cb
b9=cc
goto ad
}
t:aF=0
ag:if aF!=0{goto ah
}
fk= *(*int32)(unsafe.Add(a,_consts[7]))
fl=Fn3772(m,fa,fk,w,p)
a=m.M
fm=m.ExcPending
if fm!=0{goto a
}
aG=fl
s:aH=aG
ai:if aH!=0{goto aj
}
cd=0
ak: *_i32(a,uint32(Y)+12)=cd
ac= *_i32(a,uint32(g)+108)
if ac==0{goto al
}
fr= *_i32(a,uint32(ac)+20)
if fr==0{c=ac
goto u
}
Fn4146(m,ac)
a=m.M
fs=m.ExcPending
if fs!=0{goto a
}
ft= *_i32(a,uint32(g)+108)
c=ft
u:x= *_i32(a,uint32(Y)+4)
ad= *_i32(a,uint32(Y)+12)
fu= *_i32(a,uint32(c)+20)
if fu!=0{goto am
}
an: *_i32(a,uint32(c)+20)=3
h=Fn4135(m,g)
a=m.M
fD=m.ExcPending
if fD!=0{goto a
}
if h==0{goto ao
}
if g!=0{goto ap
}
*_i32(a,uint32(h)+52)=0
fG= *_i32(a,uint32(c)+4)
ch=int32(*_u8(a,uint32(fG)+42))
*_u8(a,uint32(h)+122)=uint8(ch)
ci=ch
aq:cj= *_i32(a,uint32(c))
if ad!=2{ag=3087
goto i
}
switch x-103{case 0,34,35,70,94:goto ar
default:case 36:goto as
case 46:ag=3088
goto i
case 58:goto at
case 79,85:ae=x
af=3089
goto j
}
au:fH= *_i32(a,uint32(c))
*_i32(a,uint32(fH)+60)=0
r=Fn4115(m,h,101,2)
a=m.M
fI=m.ExcPending
if fI!=0{goto a
}
*_i32(a,uint32(c)+12)=r
if r==0{goto av
}
aJ= *_i32(a,uint32(h)+36)
if aJ!=0{goto aw
}
*_i32(a,uint32(h)+32)=r
ax: *_i32(a,uint32(r)+24)=aJ
*_i32(a,uint32(r)+20)=0
*_i32(a,uint32(r)+28)=h
*_i32(a,uint32(h)+36)=r
fJ= *_i32(a,uint32(c)+12)
*_i32(a,uint32(h)+64)=fJ
ck=Fn4115(m,h,x,ad)
a=m.M
fK=m.ExcPending
if fK!=0{goto a
}
cl= *_i32(a,uint32(c)+4)
*_i32(a,uint32(cl)+8)=ck
if ck==0{goto ay
}
fL= *_i32(a,uint32(cl)+16)
fM= *_i32(a,uint32(c)+12)
cm=Fn3749(m,fL,fM)
a=m.M
fN=m.ExcPending
if fN!=0{goto a
}
*_i32(a,uint32(c)+24)=cm
if cm!=0{goto k
}
if x!=181{goto v
}
if ad!=2{goto v
}
fO= *_i32(a,uint32(c)+4)
fP= *_i32(a,uint32(fO)+24)
cn=Fn3744(m,fP)
a=m.M
fQ=m.ExcPending
if fQ!=0{goto a
}
if cn==0{goto az
}
*_i32(a,uint32(c)+24)=0
*_i32(a,uint32(cn))=3085
v:f= *_i32(a,uint32(c)+4)
*_i32(a,uint32(f)+4)=h
co= *_i32(a,uint32(f)+16)
aK= *_i32(a,uint32(co)+8)
if aK==0{goto b
}
fR= *_i32(a,uint32(co))
E=aK-1
aL=fR+aK<<2-4
aA:aM= *_i32(a,uint32(aL))
if E==0{goto aB
}
fT= *_i32(a,uint32(aM)+12)
if fT!=2{goto w
}
cq=aM
aC:cr= *_i32(a,uint32(cq)+4)
switch cr-89{case 0:goto aD
case 1,2,3,4,5,6,7,9,10,11,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,93,94,98,99:goto aE
case 8:goto aF
case 12:goto aG
case 89:goto aH
case 90,95,97:goto aI
case 91,96:goto aJ
case 92:goto aK
case 100:goto aL
default:}
switch cr-31{case 0:goto aM
default:case 4:goto aN
case 10:goto aO
}
aE:if E!=0{goto w
}
x: *_i32(a,uint32(f)+48)=3184
b:if base.B2i32(x==87)&base.B2i32(ad==2)==0{goto aP
}
aP=Fn4115(m,h,87,2)
a=m.M
f0=m.ExcPending
if f0!=0{goto a
}
*_i32(a,uint32(c)+16)=aP
if aP==0{goto aQ
}
ct= *_i32(a,uint32(c)+4)
*_i32(a,uint32(ct)+12)=aP
ah=ct
aR: *_i32(a,uint32(ah)+4)=h
ai= *_i32(a,uint32(c))
g4= *_i64(a,uint32(h)+92)
*_i64(a,uint32(ai)+16)=g4
f1= *_i32(a,uint32(h)+88)
*_i32(a,uint32(ai)+24)=f1
f2= *_i32(a,uint32(ai)+48)
*_i32(a,uint32(c)+8)=f2
*_i32(a,uint32(ai)+48)=ah
f3= *_i32(a,uint32(ah))
cu=Fn4159(m,f3)
a=m.M
f4=m.ExcPending
if f4!=0{goto a
}
*_i32(a,uint32(c)+24)=cu
if cu==0{goto m
}
k:cv= *_i32(a,uint32(c)+12)
if cv==0{goto y
}
f5=Fn3928(m,cv)
a=m.M
f6=m.ExcPending
if f6!=0{goto a
}
y: *_i32(a,uint32(c)+12)=0
*_i32(a,uint32(c)+20)=4
cw= *_i32(a,uint32(c)+16)
if cw!=0{goto aS
}
aT:cx= *_i32(a,uint32(c)+4)
cy= *_i32(a,uint32(cx)+8)
if cy!=0{goto aU
}
cA=cx
aV:aj= *_i32(a,uint32(cA)+4)
if aj==0{goto m
}
cB= *_i32(a,uint32(aj)+16)
if cB==aj{goto m
}
cC= *_i32(a,uint32(c)+12)
if cC!=0{goto aW
}
aX:gb=Fn4137(m,aj)
a=m.M
gc=m.ExcPending
if gc!=0{goto a
}
gd= *_i32(a,uint32(c)+4)
*_i32(a,uint32(gd)+4)=0
m:ge= *_i32(a,uint32(c)+24)
cD=ge
aY:cE=cD
aZ:if cE!=0{goto g
}
*_i32(a,uint32(e)+60)=0
I=0
*_i64(a,uint32(e)+52)=I
*_i64(a,uint32(e)+44)=I
*_i64(a,uint32(e)+36)=I
*_i64(a,uint32(e)+28)=I
*_i64(a,uint32(e)+20)=I
*_i64(a,uint32(e)+12)=I
*_i32(a,uint32(e)+8)=21380264
P=l2+20
*_i32(a,uint32(e)+4)=P
aQ= *_i32(a,uint32(l2)+16)
gg=int32(*_u8(a,uint32(l2)+5))
if gg&2!=0{goto a0
}
if aQ==0{goto n
}
y=aQ+P
aR=P
Q=P
a1:gj= *_i32(a,uint32(e)+48)
if gj!=0{cF=aR
goto z
}
ak=aR
a2:gk=int32(*_i8(a,uint32(ak)))
if gk<0{cF=ak
goto z
}
al=ak+1
*_i32(a,uint32(e)+4)=al
if uint32(al)<uint32(y){ak=al
goto a2
}
a3=al
an=Q
a3:if a3==an{goto n
}
gA=Fn4141(m,g,an,a3-an)
a=m.M
gB=m.ExcPending
if gB!=0{goto a
}
if gA!=0{goto g
}
n:i= *_i32(a,uint32(g)+108)
gC= *_i32(a,uint32(i)+20)
if gC!=3{goto a4
}
c1= *_i32(a,uint32(i)+4)
c2= *_i32(a,uint32(c1)+4)
c3= *_i32(a,uint32(c2)+140)
if c3!=0{goto a5
}
a6:gF= *_i32(a,uint32(c1))
c4=Fn4161(m,gF)
a=m.M
gG=m.ExcPending
if gG!=0{goto a
}
*_i32(a,uint32(i)+24)=c4
if c4!=0{goto a7
}
a8:c5= *_i32(a,uint32(i)+16)
if c5!=0{goto a9
}
ba:c6= *_i32(a,uint32(i)+4)
c7= *_i32(a,uint32(c6)+8)
if c7!=0{goto bb
}
c9=c6
bc:ao= *_i32(a,uint32(c9)+4)
if ao==0{goto A
}
da= *_i32(a,uint32(ao)+16)
if da==ao{goto A
}
db= *_i32(a,uint32(i)+12)
if db!=0{goto bd
}
be:gO=Fn4137(m,ao)
a=m.M
gP=m.ExcPending
if gP!=0{goto a
}
gQ= *_i32(a,uint32(i)+4)
*_i32(a,uint32(gQ)+4)=0
A: *_i32(a,uint32(i)+20)=2
gR= *_i32(a,uint32(i))
gS= *_i32(a,uint32(i)+8)
*_i32(a,uint32(gR)+48)=gS
gT= *_i32(a,uint32(i)+12)
a4=gT
bf:dc=0
*_i32(a,uint32(e)+8)=dc
if a4==dc{goto B
}
gU= *_i32(a,uint32(a4)+36)
gV= *_i32(a,uint32(l0)+4)
dd= *_i32(a,uint32(gV)+12)
de= *_i32(a,uint32(l1)+32)
S=Fn15381(m,de)
a=m.M
gW=m.ExcPending
if gW!=0{goto a
}
if S==0{a5=4
goto C
}
df=1
dg=Fn1550(m,gU,de,S,df,df,l3,dd)
a=m.M
gX=m.ExcPending
if gX!=0{goto a
}
if dg!=0{goto bg
}
*_i32(a,uint32(A+-56))=S
a5=0
C:if a5==0{goto bh
}
B:Fn1428(m,11,1)
a=m.M
g0=m.ExcPending
if g0!=0{goto a
}
bh:g1=Fn4137(m,g)
a=m.M
g2=m.ExcPending
if g2!=0{goto a
}
g3= *_i32(a,uint32(e)+8)
H=g3
h:m.G0=e- -64
return H
M:J=0
b=Fn15257(m,J,J,J,J,J)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
if b==0{goto bi
}
dn= *_i32(a,uint32(b)+296)
Fn15097(m,dn)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
dp= *_i32(a,uint32(l1)+32)
a6= *_i32(a,uint32(dp)+80)
if a6!=0{goto bj
}
ap=Fn15095(m)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
dr= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(dr)+80)=ap
if ap==0{goto bk
}
*_i32(a,uint32(ap)+28)=100000000
bk:ds= *_i32(a,uint32(l1)+32)
dt= *_i32(a,uint32(ds)+80)
a7=dt
bl: *_i32(a,uint32(b)+296)=a7
if b==0{goto D
}
du= *_i32(a,uint32(b)+32)
if du!=0{goto bm
}
a8=1
K=0
*_i32(a,uint32(b)+288)=K
*_i32(a,uint32(b)+360)=10485856
*_i32(a,uint32(b)+16)=K
*_i32(a,uint32(b)+268)=K
*_i32(a,uint32(b)+104)=K
*_i32(a,uint32(b)+276)=K
*_i32(a,uint32(b)+364)=a8
*_i32(a,uint32(b)+208)=a8
D:dv=Fn15124(m,9370927)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
Fn15288(m,b,dv)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
dy= *_i32(a,uint32(l0)+4)
dz= *_i32(a,uint32(dy)+12)
a9=dz+8
dA=Fn15253(m,b,9359045,1,0)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
ba= *_i32(a,uint32(l1)+36)
if ba==0{goto E
}
U= *_i32(a,uint32(ba)+12)
if U==0{goto E
}
if U==0{goto bn
}
bb=Fn37997(m,U)
a=m.M
bc=0
if bc<bb{goto bo
}
bd=bc
bp:be=bd
bq:dC=Fn15253(m,b,U,be,0)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
dE=Fn15253(m,b,9362624,1,0)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
E:aq= *_i32(a,uint32(l1)+8)
if aq==0{goto br
}
bf=Fn37997(m,aq)
a=m.M
bg=0
if bg<bf{goto bs
}
bh=bg
bt:bi=bh
bu:dG=Fn15253(m,b,aq,bi,0)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
Fn1584(m,A+-56,a9,l1,1)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
dJ= *_i32(a,uint32(e)+12)
if dJ!=0{goto bv
}
bw:Fn1585(m,A+-56)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
V=0
B=l1
F:dX= *_i32(a,uint32(B)+4)
switch dX-1{case 0:goto bx
default:case 8,12:goto by
case 10,13:t=V
goto e
}
aw= *_i32(a,uint32(B)+20)
if aw==0{t=V
goto e
}
ea= *_i32(a,uint32(aw)+4)
if ea==1{B=aw
goto F
}
t=V
e:N=t
G:if N!=0{goto bz
}
bA:ei=Fn15253(m,b,9358281,1,0)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
ek= *_i32(a,uint32(l2)+16)
el=Fn15253(m,b,l2+20,ek,0)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
en=Fn15253(m,b,9437774,2,0)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
bB= *_i32(a,uint32(l1)+36)
if bB==0{goto H
}
W= *_i32(a,uint32(bB)+12)
if W==0{goto H
}
if W==0{goto bB
}
bC=Fn37997(m,W)
a=m.M
bD=0
if bD<bC{goto bC
}
bE=bD
bD:bF=bE
bE:ep=Fn15253(m,b,W,bF,0)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
er=Fn15253(m,b,9362624,1,0)
a=m.M
es=m.ExcPending
if es!=0{goto a
}
H:X=0
ax= *_i32(a,uint32(l1)+8)
if ax==X{goto bF
}
bG=Fn37997(m,ax)
a=m.M
bH=0
if bH<bG{goto bG
}
bI=bH
bH:bJ=bI
bI:et=Fn15253(m,b,ax,bJ,0)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
bK=1
ev=Fn15253(m,b,9358281,bK,bK)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
ex= *_i32(a,uint32(b)+12)
if ex!=0{goto bJ
}
bK: *_i32(a,uint32(b)+296)=0
ez= *_i32(a,uint32(b)+8)
Fn15366(m,ez)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
Fn15304(m,b)
a=m.M
eB=m.ExcPending
if eB!=0{goto a
}
Fn1427(m,12,9057503,1)
a=m.M
eC=m.ExcPending
if eC==0{H=X
goto h
}
a:return 0
bi:Fn1428(m,11,1)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
H=T
goto h
bj:a7=a6
goto bl
bm:Fn15648(m,b,10485856)
a=m.M
goto D
bn:be=0
goto bq
bo:bd=bb
goto bp
br:bi=0
goto bu
bs:bh=bf
goto bt
bv:bj=T
ar=0
bL:dK= *_i32(a,uint32(e)+8)
bk= *_i32(a,uint32(dK+ar))
dL=Fn15253(m,b,9361075,7,0)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
as= *_i32(a,uint32(bk)+12)
if as==0{goto bM
}
bl=Fn37997(m,as)
a=m.M
bm=0
if bm<bl{goto bN
}
bn=bm
bO:bo=bn
bP:dN=Fn15253(m,b,as,bo,0)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
dP=Fn15253(m,b,9597001,2,0)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
at= *_i32(a,uint32(bk)+8)
if at==0{goto bQ
}
bp=Fn37997(m,at)
a=m.M
bq=0
if bq<bp{goto bR
}
br=bq
bS:bs=br
bT:dR=Fn15253(m,b,at,bs,0)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
dT=Fn15253(m,b,9599225,1,0)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
bt=bj+1
dV= *_i32(a,uint32(e)+12)
if uint32(bt)<uint32(dV){bj=bt
ar=ar+4
goto bL
}
goto bw
bM:bo=0
goto bP
bN:bn=bl
goto bO
bQ:bs=0
goto bT
bR:br=bp
goto bS
by:bA=Fn15418(m,B)
a=m.M
if bA!=0{B=bA
goto F
}
t=V
goto e
bx:L=B
bU:bu= *_i32(a,uint32(L)+36)
if bu==0{goto I
}
dY= *_i32(a,uint32(bu)+12)
dZ=Fn15581(m,dY,0)
a=m.M
if dZ==0{goto I
}
d0= *_i32(a,uint32(L)+36)
d1= *_i32(a,uint32(d0)+8)
N=d1
goto G
bV:t=au
goto e
I:bv= *_i32(a,uint32(L)+44)
if bv!=0{goto bW
}
bX:au=0
av= *_i32(a,uint32(L)+20)
if av==au{t=au
goto e
}
d9= *_i32(a,uint32(av)+4)
if d9==1{L=av
goto bU
}
goto bV
bW:C=bv
bY:bw= *_i32(a,uint32(C)+36)
if bw==0{goto l
}
d2= *(*int32)(unsafe.Add(a,_consts[11]))
d3=Fn1579(m,bw,d2)
a=m.M
if d3==0{goto l
}
d4= *_i32(a,uint32(C)+36)
d5= *_i32(a,uint32(d4)+12)
if d5!=0{goto l
}
d6= *_i32(a,uint32(C)+8)
d7=Fn15581(m,d6,8565601)
a=m.M
if d7==0{goto l
}
bx= *_i32(a,uint32(C)+12)
if bx!=0{goto bZ
}
b0:N=0
goto G
l:bz= *_i32(a,uint32(C)+24)
if bz!=0{C=bz
goto bY
}
goto bX
bZ:by= *_i32(a,uint32(bx)+40)
d8=int32(*_u8(a,uint32(by)))
if d8!=0{t=by
goto e
}
goto b0
bz:eb=Fn15253(m,b,9596529,8,0)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
ed=Fn37997(m,N)
a=m.M
ee=Fn15253(m,b,N,ed,0)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
eg=Fn15253(m,b,9599225,1,0)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
goto bA
bB:bF=0
goto bE
bC:bE=bC
goto bD
bF:bJ=0
goto bI
bG:bI=bG
goto bH
b1:D= *_i32(a,uint32(b)+8)
Fn15304(m,b)
a=m.M
eD=m.ExcPending
if eD!=0{goto a
}
if D==0{H=X
goto h
}
*_i32(a,uint32(D)+80)=0
O= *_i32(a,uint32(D)+12)
if O!=0{goto b2
}
b3:Fn15366(m,D)
a=m.M
eF=m.ExcPending
if eF!=0{goto a
}
Fn1427(m,12,9057503,1)
a=m.M
eG=m.ExcPending
if eG!=0{goto a
}
H=X
goto h
bJ:ey= *_i32(a,uint32(b)+356)
if ey!=0{goto b1
}
goto bK
b4:eH= *_i32(a,uint32(l1)+32)
ay=Fn15381(m,eH)
a=m.M
eI=m.ExcPending
if eI!=0{goto a
}
if ay!=0{goto b5
}
b6:Fn15366(m,D)
a=m.M
eR=m.ExcPending
if eR!=0{goto a
}
H=ay
goto h
b2:eE= *_i32(a,uint32(O)+24)
if eE==0{goto b4
}
goto b3
b5:eJ= *_i32(a,uint32(O)+12)
eK= *_i32(a,uint32(l1)+32)
eL=Fn15390(m,O,eK)
a=m.M
eM=m.ExcPending
if eM!=0{goto a
}
Fn15398(m,ay,eJ)
a=m.M
eN=m.ExcPending
if eN!=0{goto a
}
bL= *_i32(a,uint32(D)+12)
if bL!=0{goto b7
}
b8: *_i64(a,uint32(O)+12)=0
goto b6
b7:u=bL
J:eO= *_i32(a,uint32(u)+4)
if eO!=1{goto K
}
Fn1578(m,a9,u)
a=m.M
eP=m.ExcPending
if eP!=0{goto a
}
eQ= *_i32(a,uint32(u)+4)
if eQ!=1{goto K
}
bM= *_i32(a,uint32(u)+12)
if bM!=0{u=bM
goto J
}
K:az=u
b9:bN= *_i32(a,uint32(az)+24)
if bN!=0{u=bN
goto J
}
bO= *_i32(a,uint32(az)+20)
if bO!=0{az=bO
goto b9
}
goto b8
N:q=0
goto Q
O:bR=bP
goto P
S:e3=Fn3799(m,bV,v,q)
a=m.M
if e3==0{goto T
}
aB=Z
goto U
V:e5= *_i32(a,uint32(aB)+4)
aD=e5
goto W
X:e9= *_i32(a,uint32(aD)+28)
bZ=e9
goto Y
Z:b5=0
goto ac
aa:b4=b2
goto ab
ae:fh=Fn3799(m,b9,w,p)
a=m.M
if fh==0{goto af
}
aF=ab
goto ag
ah:fj= *_i32(a,uint32(aF)+4)
aH=fj
goto ai
aj:fn= *_i32(a,uint32(aH)+28)
cd=fn
goto ak
g: *_i32(a,uint32(e)+8)=0
goto B
ca:Fn4147(m,aI)
a=m.M
gf=m.ExcPending
if gf!=0{goto a
}
cE=cf
goto aZ
al:ce=Fn4144(m)
a=m.M
fo=m.ExcPending
if fo!=0{goto a
}
*_i32(a,uint32(g)+108)=ce
cf=Fn4145(m,ce)
a=m.M
fp=m.ExcPending
if fp!=0{goto a
}
aI= *_i32(a,uint32(g)+108)
if cf!=0{goto ca
}
cg= *_i32(a,uint32(aI))
fq= *_i32(a,uint32(cg)+120)
*_i32(a,uint32(cg)+120)=fq|16
c=aI
goto u
am:dh=0
*_i64(a,uint32(c)+16)=dh
*_i64(a,uint32(c)+8)=dh
fv= *_i32(a,uint32(c))
Fn4158(m,fv)
a=m.M
fw=m.ExcPending
if fw!=0{goto a
}
n= *_i32(a,uint32(c)+4)
fx= *_i32(a,uint32(n)+16)
Fn3742(m,fx)
a=m.M
fy= *_i32(a,uint32(n)+20)
Fn3742(m,fy)
a=m.M
fz= *_i32(a,uint32(n)+24)
Fn3742(m,fz)
a=m.M
fA= *_i32(a,uint32(n)+28)
Fn3742(m,fA)
a=m.M
fB= *_i32(a,uint32(n)+36)
Fn3742(m,fB)
a=m.M
di=0
*_i64(a,uint32(n)+56)=di
*_i32(a,uint32(n)+48)=3181
fC=256
*_u16(a,uint32(n)+40)=uint16(fC)
*_i32(a,uint32(n)+12)=0
*_i64(a,uint32(n)+4)=di
goto an
ao: *_i32(a,uint32(c)+20)=4
fE= *_i32(a,uint32(c)+24)
cD=fE
goto aY
ap:fF=int32(*_u8(a,uint32(h)+122))
ci=fF
goto aq
i: *_i32(a,uint32(cj))=ag
goto au
j: *_i32(a,uint32(cj)+60)=ae
ag=af
goto i
as:if ci&1==0{ag=3087
goto i
}
ae=139
af=3090
goto j
at:ae=x
af=3091
goto j
ar:ae=x
af=3090
goto j
av: *_i32(a,uint32(c)+24)=2
goto y
aw: *_i32(a,uint32(aJ)+20)=r
goto ax
ay: *_i32(a,uint32(c)+24)=2
goto k
az: *_i32(a,uint32(c)+24)=2
goto k
w:E=E-1
aL=aL-4
goto aA
aB:cp= *_i32(a,uint32(f)+8)
if cp!=0{goto cb
}
aN=aM
cc:fS= *_i32(a,uint32(aN)+12)
if fS==2{cq=aN
goto aC
}
*_i32(a,uint32(f)+48)=3184
goto b
cb:aN=cp
goto cc
aG:fX= *_i32(a,uint32(f)+4)
fY= *_i32(a,uint32(fX)+128)
if fY==0{goto cd
}
*_i32(a,uint32(f)+48)=3194
goto b
aD: *_i32(a,uint32(f)+48)=3192
goto b
aM: *_i32(a,uint32(f)+48)=3184
goto b
aF:if E==0{goto x
}
*_i32(a,uint32(f)+48)=3191
goto b
aK:aO= *_i32(a,uint32(f)+24)
cs= *_i32(a,uint32(aO)+8)
if cs==0{goto ce
}
fU= *_i32(a,uint32(aO))
fV= *_i32(a,uint32(aO)+12)
fW= *_i32(a,uint32(fU+fV*(cs-1)))
*_i32(a,uint32(f)+48)=fW
goto b
aH: *_i32(a,uint32(f)+48)=3190
goto b
aO: *_i32(a,uint32(f)+48)=3189
goto b
aN: *_i32(a,uint32(f)+48)=3188
goto b
aI: *_i32(a,uint32(f)+48)=3187
goto b
aL: *_i32(a,uint32(f)+48)=3186
goto b
aJ:if E==0{goto x
}
*_i32(a,uint32(f)+48)=3185
goto b
ce: *_i32(a,uint32(f)+48)=0
goto b
cd: *_i32(a,uint32(f)+48)=3193
goto b
aP:fZ= *_i32(a,uint32(c)+4)
ah=fZ
goto aR
aQ: *_i32(a,uint32(c)+24)=2
goto k
aS:f7=Fn3928(m,cw)
a=m.M
f8=m.ExcPending
if f8!=0{goto a
}
*_i32(a,uint32(c)+16)=0
goto aT
aU:f9=Fn4117(m,cy)
a=m.M
ga=m.ExcPending
if ga!=0{goto a
}
cz= *_i32(a,uint32(c)+4)
*_i32(a,uint32(cz)+8)=0
cA=cz
goto aV
aW: *_i32(a,uint32(cC)+28)=cB
goto aX
a0:gh=Fn4141(m,g,P,aQ)
a=m.M
gi=m.ExcPending
if gi!=0{goto a
}
if gh==0{goto n
}
goto g
z:d=A+ -56
j=A+ -60
aS= *_i32(a,uint32(d)+40)
if aS!=0{goto cf
}
F= *_i32(a,uint32(j))
o=F+1
*_i32(a,uint32(j))=o
G=int32(*_i8(a,uint32(F)))
s=G&255
if 0<=G{cY=s
goto cg
}
if uint32(G)<=4294967263{goto ch
}
if uint32(G)<=4294967279{goto ci
}
if 4294967284<uint32(G){goto o
}
aX=s&7
*_i32(a,uint32(d)+24)=aX
if y==o{goto cj
}
switch s-240{case 0:goto ck
default:k=o
l=3
case 4:goto cl
}
c:if uint32(k)<uint32(y){goto cm
}
cW=k
cX=l
cn: *_i32(a,uint32(j))=cW
z=cX
f: *_i32(a,uint32(d)+40)=z
cY=3145727
cg:a1=cY
L:if uint32(a1)<=1114111{goto co
}
gw=Fn4141(m,g,Q,cF-Q)
a=m.M
gx=m.ExcPending
if gx!=0{goto a
}
if gw!=0{goto g
}
gy=Fn4141(m,g,8388691,3)
a=m.M
gz=m.ExcPending
if gz!=0{goto a
}
if gy!=0{goto g
}
c0= *_i32(a,uint32(e)+4)
am=c0
a2=c0
cp:if uint32(am)<uint32(y){aR=am
Q=a2
goto a1
}
a3=am
an=a2
goto a3
o:a1=2097151
goto L
d:cZ=0
*_i32(a,uint32(d)+40)=cZ
*_u8(a,uint32(d)+44)=uint8(cZ)
goto o
cf:cG=0
*_i32(a,uint32(d)+40)=cG
aT= *_i32(a,uint32(j))
cH=int32(*_u8(a,uint32(d)+44))
if cH==cG{k=aT
l=aS
goto c
}
aU=int32(*_u8(a,uint32(aT)))
if uint32(aU)<uint32(cH){goto d
}
gl=int32(*_u8(a,uint32(d)+45))
if uint32(gl)<uint32(aU){goto d
}
cI=1
*_i32(a,uint32(j))=aT+cI
gm=0
*_u8(a,uint32(d)+44)=uint8(gm)
gn= *_i32(a,uint32(d)+24)
*_i32(a,uint32(d)+24)=aU&63|gn<<6
gp= *_i32(a,uint32(j))
k=gp
l=aS-cI
goto c
ch:if uint32(G)<4294967234{goto o
}
*_i32(a,uint32(d)+24)=s&31
k=o
l=1
goto c
ci:aV=s&15
*_i32(a,uint32(d)+24)=aV
if y==o{goto cq
}
switch s-224{case 0:goto cr
default:k=o
l=2
goto c
case 13:goto cs
}
cq:aW=2
switch s-224{case 0:goto ct
default:z=aW
goto f
case 13:}
gr=40832
*_u16(a,uint32(d)+44)=uint16(gr)
z=aW
goto f
ct:gq=49056
*_u16(a,uint32(d)+44)=uint16(gq)
z=aW
goto f
cs:cL=int32(*_i8(a,uint32(o)))
if-97<cL{goto d
}
cM=F+2
*_i32(a,uint32(j))=cM
*_i32(a,uint32(d)+24)=cL&31|aV<<6
k=cM
l=1
goto c
cr:cJ=int32(*_u8(a,uint32(o)))
if uint32((cJ- -64)&255)<224{goto d
}
cK=F+2
*_i32(a,uint32(j))=cK
*_i32(a,uint32(d)+24)=cJ&63|aV<<6
k=cK
l=1
goto c
cj:aY=3
switch s-240{case 0:goto cu
default:z=aY
goto f
case 4:}
gt=36736
*_u16(a,uint32(d)+44)=uint16(gt)
z=aY
goto f
cu:gs=49040
*_u16(a,uint32(d)+44)=uint16(gs)
z=aY
goto f
cl:cQ=int32(*_i8(a,uint32(o)))
if-113<cQ{goto d
}
cR=2
cS=F+cR
*_i32(a,uint32(j))=cS
*_i32(a,uint32(d)+24)=cQ&15|aX<<6
k=cS
l=cR
goto c
ck:cN=int32(*_u8(a,uint32(o)))
if uint32((cN- -64)&255)<208{goto d
}
cO=2
cP=F+cO
*_i32(a,uint32(j))=cP
*_i32(a,uint32(d)+24)=cN&63|aX<<6
k=cP
l=cO
goto c
cm:aZ=l-1
R=k
cv:cT=int32(*_i8(a,uint32(R)))
if-64<=cT{goto cw
}
gu= *_i32(a,uint32(d)+24)
cU=cT&63|gu<<6
*_i32(a,uint32(d)+24)=cU
if aZ==0{goto cx
}
cV=1
a0=R+cV
if a0!=y{aZ=aZ-cV
R=a0
goto cv
}
cW=a0
cX=k+l-y
goto cn
cw: *_i32(a,uint32(j))=R
goto d
cx: *_i32(a,uint32(j))=R+1
a1=cU
goto L
co:gv= *_i32(a,uint32(e)+4)
am=gv
a2=Q
goto cp
a4: *_i32(a,uint32(i)+24)=10
a4=0
goto bf
a5:gD=m.T0[c3].(func(*base.Module,int32)int32)(m,c2)
a=m.M
gE=m.ExcPending
if gE!=0{goto a
}
goto a6
a7:gH= *_i32(a,uint32(i)+12)
gI=Fn3928(m,gH)
a=m.M
gJ=m.ExcPending
if gJ!=0{goto a
}
*_i32(a,uint32(i)+12)=0
goto a8
a9:gK=Fn3928(m,c5)
a=m.M
gL=m.ExcPending
if gL!=0{goto a
}
*_i32(a,uint32(i)+16)=0
goto ba
bb:gM=Fn4117(m,c7)
a=m.M
gN=m.ExcPending
if gN!=0{goto a
}
c8= *_i32(a,uint32(i)+4)
*_i32(a,uint32(c8)+8)=0
c9=c8
goto bc
bd: *_i32(a,uint32(db)+28)=da
goto be
bg:Fn1799(m,dd,S)
a=m.M
gY=m.ExcPending
if gY!=0{goto a
}
Fn15359(m,S)
a=m.M
gZ=m.ExcPending
if gZ!=0{goto a
}
a5=dg
goto C
}
func Fn4338(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var bV,bW,bX,c,j,i,f,k,g,aN,t,bY,aO,aP,bZ,b0 int32
var b1,aQ,b2,b3,b4,ak,P,b,b5,b6,b7,aR,b8,b9,aS,l int32
var aT,ca,aU,cb,cc,cd,aV,ce,cf,aW,n,cg,aX,aY,aZ,ch int32
var al,am,an,Q,ci,R,a0,cj,ao,D,a1,ck,ap,S,cl,T int32
var a2,cm,aq,E,a3,cn,U,ar,as,a4,a5,a6,co,V,a7,F int32
var a8,a9,ba,w,bb,x,cp,at,cq,bc,cr,bd,cs,be,au,av int32
var bf,bg,bh,aw,ax,ct,bi,bj,bk,ay,W,X,az,cu,Y,h int32
var aA,aB,d,cv,cw,cx,bl,cy,cz,bm,o,bn,cA,bo,cB,bp int32
var cC,cD,bq,br,cE,bs,cF,Z,bt,aa,cG,e,cH,bu,G,aC int32
var ab,bv,cI,cJ,aD,cK,aE,p,y,cL,ac,q,bw,s,ad,cM int32
var cN,bx,aF,aG,cO,cP,r,cQ,cR,by,bz,bA,bB,aH,H,I int32
var bC,bD,J,bE,bF,cS,bG,bH,cT,cU,z,aI,cV,cW,ae,K int32
var af,aJ,bI,cX,cY,cZ,L,bJ,c0,A,bK,aK,ag,bL,bM,bN int32
var bO,c1,B,bP,c2,c3,ah,bQ,bR,bS,ai,c4,aL,bT,N,aM int32
var c5,bU,c6,aj,O,c7,c8,c9,u,v,da,db,C int32
var dc,dd int64
_,_=bY,da
bV=m.G0
bW=m.G4
if bV-bW<65536{goto F
}
bX=m.G0
c=bX-16416
m.G0=c
*_i32(a,uint32(c)+uint32(_consts[12]))=l1
if l2==0{goto G
}
j=l1+l2
i=c
f=c
k=c+16384
H:g= *_i32(a,uint32(c)+uint32(_consts[12]))
aN=int32(*_i8(a,uint32(g)))
t=aN&255
if 0<=aN{goto I
}
if t&224==192{goto J
}
if t&240==224{goto K
}
if t&248==240{goto L
}
P=g+1
l: *_i32(a,uint32(c)+uint32(_consts[12]))=P
b=2097151
j:if 1114111<uint32(b){goto M
}
if 1114110<uint32(b){l=21712432
goto b
}
if uint32(b)<=210041{goto N
}
if uint32(b)<917505{goto e
}
if uint32(b)<=983040{goto O
}
if uint32(b)<1048573{goto e
}
aS=21712656
if uint32(b)<1048577{l=aS
goto b
}
if uint32(b)<1114109{goto e
}
if b!=1114110{l=aS
goto b
}
e:l=21712432
b:aT=int32(*_u16(a,uint32(l)+2))
if aT!=0{goto P
}
aU=2
Q:switch aU&255-3{case 0:W=i
X=f
az=k
goto q
case 1:goto R
default:}
if uint32(i)<uint32(k){U=i
ar=f
as=k
goto r
}
ap=(k-f+1)<<2
if f==c{goto S
}
a2=Fn4328(m,f,ap)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
if a2==0{goto T
}
aq=i-f
E=a2
s:U=aq+E
ar=E
as=ap+E
r: *_i32(a,uint32(U))=b
W=U+4
X=ar
az=as
q:cu= *_i32(a,uint32(c)+uint32(_consts[12]))
if uint32(cu)<uint32(j){i=W
f=X
k=az
goto H
}
Y=W
h=X
U: *_i32(a,uint32(c)+uint32(_consts[13]))=24
*_i32(a,uint32(c)+uint32(_consts[14]))=l4
*_i32(a,uint32(c)+uint32(_consts[15]))=l3
aA=(Y-h)>>2
if aA!=0{goto V
}
W:br=0
*_u8(a,uint32(l0)+33)=uint8(br)
bs=br
X:if bs!=0{goto Y
}
bT=0
if Y==h{u=h
v=bT
goto h
}
N=h
aM=h
Z:c5= *_i32(a,uint32(N))
if c5==46{goto aa
}
aj=aM
ab:O=N+4
if uint32(O)<uint32(Y){N=O
aM=aj
goto Z
}
if uint32(O)<=uint32(aj){goto ac
}
t:c8=Fn4340(m,aj,O,c+16396)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
u=h
v=c8
h:if u==c{C=v
goto i
}
da=Fn4330(m,u)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
C=v
i:m.G0=c+16416
return C
F:base.Wasm_trap_unreachable()
for{}
G:Y=c
h=c
goto U
I:bY=base.B2i32(j-g<=0)
if j-g<=0{goto ad
}
aO=g+1
ae: *_i32(a,uint32(c)+uint32(_consts[12]))=aO
if j-g<=0{goto af
}
aP=t
ag:b=aP
goto j
ad:aO=j
goto ae
af:aP=2097151
goto ag
J:if j-g<2{P=j
goto l
}
bZ=int32(*_u8(a,uint32(g)+1))
*_i32(a,uint32(c)+uint32(_consts[12]))=g+2
b=t<<6&1984|bZ&127
goto j
K:if j-g<3{P=j
goto l
}
b0=int32(*_u8(a,uint32(g)+1))
b1=int32(*_u8(a,uint32(g)+2))
*_i32(a,uint32(c)+uint32(_consts[12]))=g+3
aQ=127
b=b1&aQ|(t<<12&61440|b0&aQ<<6)
goto j
L:if j-g<4{P=j
goto l
}
b2=int32(*_u8(a,uint32(g)+1))
b3=int32(*_u8(a,uint32(g)+2))
b4=int32(*_u8(a,uint32(g)+3))
*_i32(a,uint32(c)+uint32(_consts[12]))=g+4
ak=127
b=b4&ak|(t<<18&1835008|b2&ak<<12|b3&ak<<6)
goto j
M:u=f
v=12
goto h
u:if F==0{ay=V
goto v
}
a9=F&3
ba=0
if 4<=uint32(F){goto ah
}
bf=V
bg=ba
ai:bh=a9
aw=bf
ax=al+bg<<2
aj:ct= *_i32(a,uint32(ax))
*_i32(a,uint32(aw))=ct
bi=4
bj=aw+bi
bk=bh-1
if bk!=0{bh=bk
aw=bj
ax=ax+bi
goto aj
}
ay=bj
v:W=ay
X=a7
az=a8
goto q
w:co= *_i32(a,uint32(c)+uint32(_consts[16]))
V=a4
a7=a5
F=co
a8=a6
goto u
R:if 1114110<uint32(b){n=21712432
goto c
}
if uint32(b)<=210041{goto ak
}
if uint32(b)<917505{goto f
}
if uint32(b)<=983040{goto al
}
if uint32(b)<1048573{goto f
}
aW=21712656
if uint32(b)<1048577{n=aW
goto c
}
if uint32(b)<1114109{goto f
}
if b!=1114110{n=aW
goto c
}
f:n=21712432
c:cg=int32(*_u16(a,uint32(n)+2))
aX=cg<<2
aY=int32(*_u8(a,uint32(aX)+uint32(_consts[17])))
if aY==0{goto am
}
ch=int32(*_u16(a,uint32(aX)+uint32(_consts[18])))
*_i32(a,uint32(c)+uint32(_consts[16]))=aY
al=ch<<2+22397856
an:am= *_i32(a,uint32(c)+uint32(_consts[16]))
if uint32(i+am<<2)<=uint32(k){goto ao
}
an=(am+(k-f))<<2
if f==c{goto ap
}
a0=Fn4328(m,f,an)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
if a0==0{goto aq
}
ao=i-f
D=a0
x:a4=ao+D
a5=D
a6=an+D
goto w
N:if uint32(b)<=83526{goto ar
}
if uint32(b)<90368{goto e
}
if uint32(b)<=101874{goto as
}
if uint32(b)<110576{goto e
}
aR=2
b8= *_i32(a,uint32(b<<(uint(aR)%32))+uint32(_consts[19]))
l=b8<<(uint(aR)%32)+21712432
goto b
ar:if uint32(b)<=57344{goto at
}
if uint32(b)<63743{goto e
}
b6=int32(*_u16(a,uint32(b<<1)+uint32(_consts[20])))
l=b6<<2+21712432
goto b
at:b5=int32(*_u16(a,uint32(b<<1)+uint32(_consts[21])))
l=b5<<2+21712432
goto b
as:b7=int32(*_u16(a,uint32(b<<1)+uint32(_consts[22])))
l=b7<<2+21712432
goto b
O:if uint32(b)<=917999{goto au
}
if b!=983040{goto e
}
l=21712656
goto b
au:b9=int32(*_u16(a,uint32(b<<1)+uint32(_consts[23])))
l=b9<<2+21712432
goto b
P:ca=int32(*_u8(a,uint32(aT<<2)+uint32(_consts[24])))
aU=ca
goto Q
ak:if uint32(b)<=83526{goto av
}
if uint32(b)<90368{goto f
}
if uint32(b)<=101874{goto aw
}
if uint32(b)<110576{goto f
}
aV=2
ce= *_i32(a,uint32(b<<(uint(aV)%32))+uint32(_consts[19]))
n=ce<<(uint(aV)%32)+21712432
goto c
av:if uint32(b)<=57344{goto ax
}
if uint32(b)<63743{goto f
}
cc=int32(*_u16(a,uint32(b<<1)+uint32(_consts[20])))
n=cc<<2+21712432
goto c
ax:cb=int32(*_u16(a,uint32(b<<1)+uint32(_consts[21])))
n=cb<<2+21712432
goto c
aw:cd=int32(*_u16(a,uint32(b<<1)+uint32(_consts[22])))
n=cd<<2+21712432
goto c
al:if uint32(b)<=917999{goto ay
}
if b!=983040{goto f
}
n=21712656
goto c
ay:cf=int32(*_u16(a,uint32(b<<1)+uint32(_consts[23])))
n=cf<<2+21712432
goto c
am:aZ=0
*_i32(a,uint32(c)+uint32(_consts[16]))=aZ
al=aZ
goto an
ao:V=i
a7=f
F=am
a8=k
goto u
aq:a1=Fn4330(m,f)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
if a1!=0{a4=i
a5=a1
a6=k
goto w
}
C=2
goto i
ap:Q=Fn4327(m,an)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
if Q==0{goto az
}
R=i-f
if R==0{ao=R
D=Q
goto x
}
base.MemoryCopy(m,Q,f,R)
ao=R
D=Q
goto x
a:return 0
az:C=2
goto i
T:a3=Fn4330(m,f)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
if a3!=0{U=i
ar=a3
as=k
goto r
}
C=2
goto i
S:S=Fn4327(m,ap)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
if S==0{goto aA
}
T=i-f
if T==0{aq=T
E=S
goto s
}
base.MemoryCopy(m,S,f,T)
aq=T
E=S
goto s
aA:C=2
goto i
ah:w=V
bb=ba
x=al
aB:cp= *_i32(a,uint32(x))
*_i32(a,uint32(w))=cp
at=4
cq= *_i32(a,uint32(x+at))
*_i32(a,uint32(w+at))=cq
bc=8
cr= *_i32(a,uint32(x+bc))
*_i32(a,uint32(w+bc))=cr
bd=12
cs= *_i32(a,uint32(x+bd))
*_i32(a,uint32(w+bd))=cs
be=16
au=w+be
av=bb+at
if F&-4!=av{w=au
bb=av
x=x+be
goto aB
}
if a9==0{ay=au
goto v
}
bf=au
bg=av
goto ai
m:cE=0
*_u8(a,uint32(l0)+33)=uint8(cE)
bs=1
goto X
V:aB=h
aC:d= *_i32(a,uint32(aB))
if 1114110<uint32(d){o=21712432
goto d
}
if uint32(d)<=210041{goto aD
}
if uint32(d)<917505{goto g
}
if uint32(d)<=983040{goto aE
}
if uint32(d)<1048573{goto g
}
bm=21712656
if uint32(d)<1048577{o=bm
goto d
}
if uint32(d)<1114109{goto g
}
if d!=1114110{o=bm
goto d
}
g:o=21712432
d:bn=int32(*_u16(a,uint32(o)))
if bn!=0{goto aF
}
if 11171<uint32(d-44032){goto y
}
cD=int32(*_u8(a,uint32(l0)+34))
if cD&36!=0{goto m
}
y:bq=aB+4
if uint32(bq)<uint32(h+aA<<2){aB=bq
goto aC
}
goto W
aD:if uint32(d)<=83526{goto aG
}
if uint32(d)<90368{goto g
}
if uint32(d)<=101874{goto aH
}
if uint32(d)<110576{goto g
}
bl=2
cy= *_i32(a,uint32(d<<(uint(bl)%32))+uint32(_consts[19]))
o=cy<<(uint(bl)%32)+21712432
goto d
aG:if uint32(d)<=57344{goto aI
}
if uint32(d)<63743{goto g
}
cw=int32(*_u16(a,uint32(d<<1)+uint32(_consts[20])))
o=cw<<2+21712432
goto d
aI:cv=int32(*_u16(a,uint32(d<<1)+uint32(_consts[21])))
o=cv<<2+21712432
goto d
aH:cx=int32(*_u16(a,uint32(d<<1)+uint32(_consts[22])))
o=cx<<2+21712432
goto d
aE:if uint32(d)<=917999{goto aJ
}
if d!=983040{goto g
}
o=21712656
goto d
aJ:cz=int32(*_u16(a,uint32(d<<1)+uint32(_consts[23])))
o=cz<<2+21712432
goto d
aF:cA=int32(*_u8(a,uint32(l0)+34))
bo=bn<<3
cB=int32(*_u8(a,uint32(bo)+uint32(_consts[25])))
if cA&cB!=0{goto m
}
bp=int32(*_u8(a,uint32(bo)+uint32(_consts[26])))
cC=int32(*_u8(a,uint32(l0)+33))
if uint32(bp)<uint32(cC){goto m
}
*_u8(a,uint32(l0)+33)=uint8(bp)
goto y
Y: *_i32(a,uint32(l0)+36)= -1
cF=m.G0
Z=cF-16
m.G0=Z
*_i32(a,uint32(Z)+12)=3210
bt=Z+12
aa=c+16396
cG=m.G0
e=cG-16400
m.G0=e
*_i32(a,uint32(e)+8)=h
cH= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(e))=cH
bu= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(e)+4)=bu
G=bu
aC=0
ab=h
bv=0
z:if aC==0{goto aK
}
cJ= *_i32(a,uint32(l0))
aD=m.T0[cJ].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,bv,e+4,e)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
if aD==0{goto aL
}
aE= *_i32(a,uint32(e)+4)
if uint32(aD)<=uint32(aE){ai=aE
goto A
}
p=aE
y=aD
B:cL=int32(*_u8(a,uint32(p)+4))
if cL!=0{goto aM
}
ac=p-8
q= *_i32(a,uint32(l0)+12)
bw= *_i32(a,uint32(l0)+8)
if bw==0{goto aN
}
*_i32(a,uint32(e)+4)=p
cO= *_i32(a,uint32(l0)+4)
m.T0[cO].(func(*base.Module,int32,int32,int32))(m,bw,ac,p+8)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
r= *_i32(a,uint32(e)+4)
cQ= *_i32(a,uint32(r))
if cQ==2097151{goto aO
}
*_i32(a,uint32(l0)+24)=r
*_i32(a,uint32(l0)+8)=r
cR= *_i32(a,uint32(l0)+36)
if uint32((r-q)>>3)<uint32(cR){goto aP
}
by= *_i32(a,uint32(bt))
bz=0
bA= *_i32(a,uint32(l0)+12)
if uint32(r)<=uint32(bA){z=bz
goto k
}
bB=e+16
aH=bB
H=bz
I=bA
C:bC= *_i32(a,uint32(I))
if bC!=2097151{goto aQ
}
J=H
aR:bE=I+8
if uint32(bE)<uint32(r){aH=e+16+J
H=J
I=bE
goto C
}
if J!=0{goto aS
}
z=0
k:if z!=0{aL=z
goto n
}
*_i32(a,uint32(l0)+24)=q
*_i32(a,uint32(l0)+8)=q
aI= *_i32(a,uint32(e)+4)
cV= *_i32(a,uint32(aI))
*_i32(a,uint32(q))=cV
cW=int32(*_u8(a,uint32(aI)+4))
*_u8(a,uint32(q)+4)=uint8(cW)
ae=q
K=q+(y-aI)
o:af=ae+8
*_i32(a,uint32(e)+4)=af
if uint32(af)<uint32(K){p=af
y=K
goto B
}
ai=af
A: *_i32(a,uint32(e)+4)=ai
c4= *_i32(a,uint32(e)+8)
G=ai
aC=0
ab=c4
goto z
aT:m.G0=e+16400
m.G0=Z+16
u=h
v=aL
goto h
n:goto aT
aL:bR=0
*_i32(a,uint32(l0)+8)=bR
*_u16(a,uint32(l0)+32)=uint16(bR)
bS= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+24)=bS
*_i32(a,uint32(l0)+20)=bS
aL=2
goto n
aU:aJ= *_i32(a,uint32(l0)+8)
if aJ==0{L=G
goto D
}
bI=G-8
if aJ==bI{L=G
goto D
}
cX= *_i32(a,uint32(l0)+4)
m.T0[cX].(func(*base.Module,int32,int32,int32))(m,aJ,bI,G)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
cZ= *_i32(a,uint32(e)+4)
L=cZ
D: *_i32(a,uint32(l0)+24)=L
bJ= *_i32(a,uint32(bt))
c0=m.G0
A=c0-16384
m.G0=A
bK= *_i32(a,uint32(l0)+12)
if uint32(L)<=uint32(bK){ah=0
goto p
}
aK=bK
ag=0
bL=A
aV:bM= *_i32(a,uint32(aK))
if bM==2097151{B=ag
goto E
}
*_i32(a,uint32(bL))=bM
bN=ag+4
if ag<16380{goto aW
}
bO=m.T0[bJ].(func(*base.Module,int32,int32,int32)int32)(m,A,int32(uint32(bN)>>2),aa)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
if bO!=0{ah=bO
goto p
}
B=0
E:bP=aK+8
if uint32(bP)<uint32(L){aK=bP
ag=B
bL=B+A
goto aV
}
if B==0{goto aX
}
c2=m.T0[bJ].(func(*base.Module,int32,int32,int32)int32)(m,A,B>>2,aa)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
ah=c2
p:m.G0=A+16384
*_i32(a,uint32(l0)+8)=0
bQ= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+24)=bQ
*_i32(a,uint32(l0)+20)=bQ
aL=ah
goto n
aK:if uint32(h+aA<<2)<=uint32(ab){goto aU
}
*_i32(a,uint32(e)+8)=ab+4
cI= *_i32(a,uint32(ab))
aC=1
bv=cI
goto z
aM:ae=p
K=y
goto o
aN:if uint32(q)<uint32(ac){goto aY
}
aZ: *_i32(a,uint32(l0)+8)=p
aG=p+8
if uint32(y)<=uint32(aG){ai=aG
goto A
}
p=aG
goto B
aY:s=ac
a0:ad=s-8
cM=int32(*_u8(a,uint32(s-4)))
cN=int32(*_u8(a,uint32(s)+4))
if uint32(cM)<=uint32(cN){goto a1
}
dc= *_i64(a,uint32(s))
dd= *_i64(a,uint32(ad))
*_i64(a,uint32(s))=dd
*_i64(a,uint32(ad))=dc
if uint32(s)<uint32(ac){goto a2
}
bx=ad
a3:aF=bx
a4:if uint32(q)<uint32(aF){s=aF
goto a0
}
goto aZ
a1:aF=ad
goto a4
a2:bx=s+8
goto a3
aO:ae=r
K=y
goto o
aP:ae=r
K=y
goto o
aS:cT=m.T0[by].(func(*base.Module,int32,int32,int32)int32)(m,e+16,J>>2,aa)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
z=cT
goto k
a5:bF=m.T0[by].(func(*base.Module,int32,int32,int32)int32)(m,e+16,int32(uint32(bD)>>2),aa)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
if bF!=0{z=bF
goto k
}
bG=0
bH=I+8
if uint32(bH)<uint32(r){aH=bB
H=bG
I=bH
goto C
}
z=bG
goto k
aQ: *_i32(a,uint32(aH))=bC
bD=H+4
if 16380<=H{goto a5
}
J=bD
goto aR
aW:B=bN
goto E
aX:ah=0
goto p
aa:bU=Fn4340(m,aM,N,c+16396)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
if bU==0{aj=N+4
goto ab
}
u=h
v=bU
goto h
ac:c7= *_i32(a,uint32(O-4))
if c7!=46{u=h
v=bT
goto h
}
goto t
goto t
}
func Fn5430(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,eR,eS,eT,b,R,eU,eV,eW,cG,S,cH,eX,ab,j,k int32
var f,p,B,C,ac,aF,cI,cJ,cK,cL,eY,eZ,bl,cM,cN,bm int32
var T,bn,ad,cO,bo,cP,cQ,aG,aH,cR,cS,e0,cT,cU,cV,e1 int32
var cW,e2,bp,cX,cY,e3,cZ,c0,c1,e4,c2,bq,br,bs,l,e5 int32
var c3,e6,e7,c4,c5,c6,c7,bt,aI,aJ,aK,aL,bu,c8,e8,e9 int32
var c9,ae,af,da,fa,aM,ag,aN,ah,fb,fc,bv,D,db,c,g int32
var ai,dc,aO,fd,fe,ff,dd,fg,fh,fi,fj,de,aP,U,bw,h int32
var aQ,df,dg,fk,fl,dh,fm,di,fn,dj,dk,aR,fo,dl,bx,aS int32
var fp,fq,dm,fr,fs,dn,E,do,ft,fu,fv,fw,q,dp,dq,fx int32
var fy,dr,fz,ds,fA,dt,fB,F,fC,fD,fE,aT,fF,fG,fH,du int32
var fI,fJ,aj,ak,al,am,by,dv,bz,dw,bA,dx,bB,dy,bC,dz int32
var bD,bE,bF,dA,r,s,G,an,fK,bG,aU,aV,bH,dB,bI,dC int32
var dD,bJ,aW,aX,bK,dE,dF,dG,bL,aY,bM,dH,bN,dI,dJ,bO int32
var t,H,fL,fM,bP,bQ,fN,fO,dK,fP,fQ,fR,fS,fT,fU,fV int32
var fW,ao,fX,fY,fZ,f0,u,f1,ap,aq,ar,bR,dL,bS,dM,bT int32
var dN,bU,dO,bV,dP,bW,bX,bY,dQ,v,w,I,as,f2,bZ,aZ int32
var a0,b0,dR,b1,dS,dT,b2,a1,a2,b3,dU,dV,dW,b4,a3,b5 int32
var dX,b6,dY,dZ,b7,x,J,d0,f3,f4,at,f5,au,av,aw,b8 int32
var d1,b9,d2,ca,d3,cb,d4,cc,d5,cd,ce,cf,d6,y,z,K int32
var ax,f6,cg,a4,a5,ch,d7,ci,d8,d9,cj,a6,a7,ck,ea,eb int32
var ec,cl,a8,cm,ed,cn,ee,ef,co,A,L,f7,f8,eg,f9,ga int32
var gb,eh,ay,gc,gd,N,V,ge,a9,ei,gf,gg,O,ej,ek,gh int32
var el,gi,gj,em,n,az,cp,gk,gl,W,d,gm,cq,gn,gp,en int32
var cr,gq,eo,cs,ep,ba,bb,eq,gr,gs,er,ct,es,cu,bc,X int32
var gt,gu,gv,P,gw,et,eu,gx,gy,gz,gA,gB,gC,gD,Y,cv int32
var Z,gE,gF,gG,bd,gH,gI,ev,gJ,ew,gK,aA,aa,ex,ey,gL int32
var ez,gM,gN,Q,eA,gO,aB,aC,gP,eB,gQ,gR,gS,gT,gU,gV int32
var eC,eD,o,aD,gW,be,i,bf,eE,cw,bg,cx,eF,gX,eG,gY int32
var eH,gZ,g0,bh,g1,bi,eI,g2,eJ,cy,cz,g3,eK,cA,cB,cC int32
var eL,eM,eN,bj,eO,aE,g4,g5,eP,g6,g7,cD,cE int32
var bk,g8,g9,ha,hb,eQ,hc,hd,cF,he,hf,hg int64
_,_,_,_=gB,gH,gS,hc
e=0
eR=m.G0
eS=m.G4
if eR-eS<65536{goto Y
}
eT=m.G0
b=eT-48
m.G0=b
R=l1+20
*_i32(a,uint32(b)+20)=R
eU= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+28)=R+eU+1
eV= *_i32(a,uint32(l0)+64)
eW= *_i32(a,uint32(eV))
cG= *_i32(a,uint32(eW)+64)
if cG!=0{goto Z
}
S=4041
aa:cH=m.T0[S].(func(*base.Module,int32)int32)(m,b+16)
a=m.M
eX=m.ExcPending
if eX!=0{goto a
}
if cH==6{bv=e
D=e
db=e
c=e
goto A
}
ab=cH
j=e
k=e
f=e
p=e
B=e
C=e
ac=e
B:if j==0{goto ab
}
switch ab-4{case 0:goto ac
case 1:goto ad
default:ae=j
af=B
}
i:da=m.T0[S].(func(*base.Module,int32)int32)(m,b+16)
a=m.M
fa=m.ExcPending
if fa!=0{goto a
}
if da!=6{ab=da
j=ae
B=af
goto B
}
aM=k
ag=f
aN=p
ah=C
o:if ag!=3{bv=aM
D=ag
db=aN
c=ah
goto A
}
fb= *_i32(a,uint32(l0)+64)
Fn5342(m,fb,l0,9399926,8552568)
a=m.M
fc=m.ExcPending
if fc!=0{goto a
}
O=ah
c:cA=b
cB=O
cC= -1
ae:if cB==0{cD=cC
cE=cA
goto C
}
eL=cC
eM=cA
eN=cB
af:bj=eN
ag:eO= *_i32(a,uint32(bj)+16)
aE= *_i32(a,uint32(bj)+8)
if aE==0{goto p
}
g4=int32(*_u8(a,uint32(aE)+4))
if g4&64!=0{goto p
}
g5= *_i32(a,uint32(aE))
eP=g5-1
*_i32(a,uint32(aE))=eP
if eP!=0{goto p
}
Fn11415(m,aE)
a=m.M
g6=m.ExcPending
if g6!=0{goto a
}
p:Fn11415(m,bj)
a=m.M
g7=m.ExcPending
if g7!=0{goto a
}
if eO!=0{bj=eO
goto ag
}
cD=eL
cE=eM
C:m.G0=cE+48
return cD
Y:base.Wasm_trap_unreachable()
for{}
b:aD=Fn11462(m,(o+28)&-8)
a=m.M
gW=m.ExcPending
if gW!=0{goto a
}
*_i32(a,uint32(aD)+16)=o
*_i64(a,uint32(aD)+8)=0
*_i64(a,uint32(aD))=94489280513
*_i32(a,uint32(l2))=aD
be=R
i=c
bf=aD+20
ah:eE= *_i32(a,uint32(i))
if be!=eE{goto ai
}
bg=bf
aj:cx= *_i32(a,uint32(i)+8)
if cx!=0{goto ak
}
eG= *_i32(a,uint32(i)+4)
if eG!=0{goto al
}
am:eH=i+4
an:gZ= *_i32(a,uint32(i))
g0= *_i32(a,uint32(i)+4)
bh=gZ+g0
g1= *_i32(a,uint32(eH))
bi=bg+g1
eI= *_i32(a,uint32(i)+16)
if eI!=0{be=bh
i=eI
bf=bi
goto ah
}
g2= *_i32(a,uint32(l1)+16)
eJ=R+g2
if bh!=eJ{goto ao
}
cz=bi
ap:g3=0
*_u8(a,uint32(cz))=uint8(g3)
eK= *_i32(a,uint32(l2))
*_i32(a,uint32(eK)+16)=cz-eK-20
cA=b
cB=c
cC=1
goto ae
aq:if U==2{goto ar
}
ey= *_i32(a,uint32(l1)+16)
gL= *_i32(a,uint32(l0)+20)
if gL==0{goto as
}
at:if c==0{o=ey
goto b
}
Q=c
eA=ey
au:gO= *_i32(a,uint32(Q))
aB= *_i32(a,uint32(Q)+4)
aC=Fn11462(m,(aB+28)&-8)
a=m.M
gP=m.ExcPending
if gP!=0{goto a
}
*_i32(a,uint32(aC)+16)=aB
*_i64(a,uint32(aC)+8)=0
*_i64(a,uint32(aC))=94489280513
eB=aC+20
if aB!=0{goto av
}
aw:gQ=0
*_u8(a,uint32(aB+eB))=uint8(gQ)
gR= *_i32(a,uint32(l0)+20)
hg=int64(*_i32(a,uint32(Q)+12))
*_i32(a,uint32(b)+40)=13
*_i32(a,uint32(b)+32)=aC
gS=Fn13303(m,gR,hg,b+32)
a=m.M
gT=m.ExcPending
if gT!=0{goto a
}
gU= *(*int32)(unsafe.Add(a,_consts[27]))
*_i32(a,uint32(Q)+8)=gU
gV= *_i32(a,uint32(Q)+4)
eC=eA-gV+1
eD= *_i32(a,uint32(Q)+16)
if eD!=0{Q=eD
eA=eC
goto au
}
o=eC
goto b
A:g= *_i32(a,uint32(l0)+16)
ai=int32(*_u16(a,uint32(l0)+14))
if ai&12!=0{goto q
}
if g==0{goto q
}
dc= *_i32(a,uint32(g)+24)
if bv==dc{goto q
}
if D==2{goto r
}
if uint32(bv)<=uint32(dc){goto r
}
if c==0{aP=ai
U=D
goto s
}
aO=c
ax:fd= *_i32(a,uint32(aO))
fe= *_i32(a,uint32(aO)+4)
ff=Fn13251(m,g,fd,fe)
a=m.M
if ff==0{goto r
}
dd= *_i32(a,uint32(aO)+16)
if dd!=0{aO=dd
goto ax
}
fg=int32(*_u16(a,uint32(l0)+14))
aP=fg
U=D
s:if aP&12!=0{goto aq
}
bw= *_i32(a,uint32(l1)+16)
if c==0{o=bw
goto b
}
if g==0{o=bw
goto b
}
h=c
aQ=bw
ay:df= *_i32(a,uint32(h)+12)
if df== -1{a9=aQ
goto t
}
if U==0{a9=aQ
goto t
}
if base.B2i32(U!=2)==0{goto az
}
fp= *_i32(a,uint32(h))
fq= *_i32(a,uint32(h)+4)
dm=Fn13251(m,g,fp,fq)
a=m.M
if dm!=0{dn=dm
goto D
}
aA:fr= *_i32(a,uint32(l0)+64)
Fn5342(m,fr,l0,9399926,9056163)
a=m.M
fs=m.ExcPending
if fs!=0{goto a
}
O=c
goto c
Z:S=cG
goto aa
a:return 0
E:e9= *_i32(a,uint32(b)+20)
c9= *_i32(a,uint32(b)+24)
ae=c9
af=e9-c9
goto i
u:c8=m.T0[S].(func(*base.Module,int32)int32)(m,b+16)
a=m.M
e8=m.ExcPending
if e8!=0{goto a
}
if c8!=6{ab=c8
j=bt
k=aI
f=aJ
p=aK
C=aL
ac=bu
goto B
}
aM=aI
ag=aJ
aN=aK
ah=aL
goto o
v:l=Fn11436(m)
a=m.M
e5=m.ExcPending
if e5!=0{goto a
}
*_i32(a,uint32(l)+16)=0
*_i64(a,uint32(l)+8)=0
c3= *_i32(a,uint32(b)+24)
*_i32(a,uint32(l))=c3
e6= *_i32(a,uint32(b)+20)
*_i32(a,uint32(l)+4)=e6-c3
if bs!=0{goto aB
}
c4=k+1
c5=p
c6=k
aC: *_i32(a,uint32(l)+12)=c6
if ac==0{goto aD
}
*_i32(a,uint32(ac)+16)=l
c7=C
aE:bt=bq
aI=c4
aJ=br
aK=c5
aL=c7
bu=l
goto u
F:bq=aF
br=f
bs=1
goto v
G:bq=aF
br=c2
bs=0
goto v
j:c2=f|1
goto G
H:c2=f|2
goto G
I:cW=m.T0[S].(func(*base.Module,int32)int32)(m,b+16)
a=m.M
e2=m.ExcPending
if e2!=0{goto a
}
if cW==6{aM=k
ag=f
aN=p
ah=C
goto o
}
bp=cW
aF:if bp==5{goto E
}
cX=2
cY=bp-cX
if uint32(cX)<uint32(cY){bt=aF
aI=k
aJ=f
aK=p
aL=C
bu=ac
goto u
}
switch cY-1{case 0:goto H
case 1:goto aG
default:}
cZ= *_i32(a,uint32(b)+24)
if uint32(cZ)<=uint32(R){goto j
}
c0=int32(*_u8(a,uint32(cZ-1)))
if base.B2i32(uint32(c0-48)<10)|base.B2i32(uint32(c0|32-97)<26)==0{goto j
}
aH:c1=m.T0[S].(func(*base.Module,int32)int32)(m,b+16)
a=m.M
e4=m.ExcPending
if e4!=0{goto a
}
if c1!=6{bp=c1
goto aF
}
aM=k
ag=f
aN=p
ah=C
goto o
ab:if ab==5{goto E
}
aF=0
cI=2
cJ=ab-cI
if uint32(cI)<uint32(cJ){bt=aF
aI=k
aJ=f
aK=p
aL=C
bu=ac
goto u
}
switch cJ-1{case 0:goto H
case 1:goto aI
default:}
cK= *_i32(a,uint32(b)+24)
if uint32(cK)<=uint32(R){goto j
}
cL=int32(*_u8(a,uint32(cK-1)))
if base.B2i32(uint32(cL-48)<10)|base.B2i32(uint32(cL|32-97)<26)==0{goto j
}
goto I
aI:eY=int32(*_u16(a,uint32(l0)+14))
if eY&12==8{goto I
}
goto F
ac:cV=0
Fn10898(m,cV,8192,9044608,cV)
a=m.M
e1=m.ExcPending
if e1!=0{goto a
}
bq=j
br=f
bs=1
goto v
ad:eZ= *_i32(a,uint32(b)+20)
bl= *_i32(a,uint32(b)+24)
if B!=eZ-bl{ae=j
af=B
goto i
}
if B==0{goto aJ
}
cM=int32(*_u8(a,uint32(bl)))
if cM==0{goto aK
}
cN=1
bm=bl+cN
T=j
bn=B-cN
ad=cM
aL:cO=int32(*_u8(a,uint32(T)))
if ad!=cO{aG=T
aH=ad
goto w
}
if cO==0{aG=T
aH=ad
goto w
}
if bn==0{aG=T
aH=ad
goto w
}
bo=1
cP=T+bo
cQ=int32(*_u8(a,uint32(bm)))
if cQ!=0{bm=bm+bo
T=cP
bn=bn-bo
ad=cQ
goto aL
}
aG=cP
aH=0
w:cR=aG
cS=aH
aM:e0=int32(*_u8(a,uint32(cR)))
cT=cS-e0
aN:if cT!=0{ae=j
af=B
goto i
}
cU=0
ae=cU
af=cU
goto i
aJ:cT=0
goto aN
aK:cR=j
cS=0
goto aM
aG:e3=int32(*_u16(a,uint32(l0)+14))
if e3&12!=8{goto F
}
goto aH
aB:e7= *(*int32)(unsafe.Add(a,_consts[27]))
*_i32(a,uint32(l)+8)=e7
c4=k
c5=p+1
c6= -1
goto aC
aD:c7=l
goto aE
r:gf= *_i32(a,uint32(l0)+64)
Fn5342(m,gf,l0,9399926,8565735)
a=m.M
gg=m.ExcPending
if gg!=0{goto a
}
O=c
goto c
q:if c==0{goto aO
}
if D!=int32(uint32(ai)>>2)&3{goto J
}
fh= *_i32(a,uint32(l0)+88)
if fh!=0{goto J
}
if db==0{goto aP
}
fi= *_i32(a,uint32(l1)+16)
o=fi
goto b
aO:cD=0
cE=b
goto C
J:if D!=1{aP=ai
U=D
goto s
}
fj= *_i32(a,uint32(l0)+88)
if fj!=0{goto aQ
}
de=1
aR:aP=ai
U=de
goto s
aP:eL=0
eM=b
eN=c
goto af
aQ:de=2
goto aR
aS:o=a9
goto b
t:ei= *_i32(a,uint32(h)+16)
if ei!=0{h=ei
aQ=a9
goto ay
}
goto aS
D:E= *_i32(a,uint32(dn))
do=int32(*_u8(a,uint32(E)+8))
ft= *_i32(a,uint32(l0)+64)
fu= *_i32(a,uint32(ft))
fv= *_i32(a,uint32(fu)+12)
if fv!=0{goto aT
}
if do&255==10{goto aU
}
eh=E
aV:ay= *_i32(a,uint32(eh))
gc=int32(*_u8(a,uint32(ay)+4))
if gc&64!=0{N=ay
goto g
}
gd= *_i32(a,uint32(ay))
*_i32(a,uint32(ay))=gd+1
N=ay
g: *_i32(a,uint32(h)+8)=N
V=N
h:ge= *_i32(a,uint32(V)+16)
a9=ge+aQ
goto t
az:bk=base.I64_extend_i32_s(df)
dg=0
fk=int32(*_u8(a,uint32(g)+8))
if fk&4!=0{goto aW
}
di= *_i32(a,uint32(g)+16)
fn= *_i32(a,uint32(g)+12)
dj= *_i32(a,uint32(di+(fn|base.I32_wrap_i64(bk))<<2))
if dj== -1{bx=dg
goto x
}
dk=dj
aX:aR=dk+di
g9= *_i64(a,uint32(aR)+16)
if g9!=bk{goto K
}
fo= *_i32(a,uint32(aR)+24)
if fo!=0{goto K
}
aS=aR
L:if aS==0{goto aA
}
dn=aS
goto D
x:aS=bx
goto L
aW:g8=int64(*_u32(a,uint32(g)+20))
if uint64(bk)<uint64(g8){goto aY
}
aZ:aS=0
goto L
aY:fl= *_i32(a,uint32(g)+16)
dh=fl+base.I32_wrap_i64(bk)<<4
fm=int32(*_u8(a,uint32(dh)+8))
if fm!=0{bx=dh
goto x
}
goto aZ
a0:bx=dg
goto x
K:dl= *_i32(a,uint32(aR)+12)
if dl!= -1{dk=dl
goto aX
}
goto a0
aT:if do&255==10{goto a1
}
q=E
a2:dp=int32(*_u8(a,uint32(q)+8))
dq= *_i32(a,uint32(E)+64)
if dq!=3{goto M
}
if dp&255!=9{goto M
}
fx= *(*int32)(unsafe.Add(a,_consts[28]))
fy= *(*int32)(unsafe.Add(a,_consts[29]))
dr=Fn13506(m,q,8783558,fx,fy)
a=m.M
fz=m.ExcPending
if fz!=0{goto a
}
if dr!=0{goto a3
}
fL= *_i32(a,uint32(l0)+64)
Fn5342(m,fL,l0,9388305,8987261)
a=m.M
fM=m.ExcPending
if fM!=0{goto a
}
O=c
goto c
a1:fw= *_i32(a,uint32(E))
q=fw+8
goto a2
M:bP=dp&255
if bP!=1{goto a4
}
bQ=0
a5:switch bQ{case 0:goto a6
case 1:goto a7
default:case 5:goto a8
}
if bP==6{goto a9
}
fZ=Fn13649(m,q)
a=m.M
f0=m.ExcPending
if f0!=0{goto a
}
u=fZ
N:f1= *(*int32)(unsafe.Add(a,_consts[30]))
if f1!=0{goto ba
}
d0= *_i32(a,uint32(l0)+64)
f3= *_i32(a,uint32(d0))
f4= *_i32(a,uint32(f3)+12)
at=m.T0[f4].(func(*base.Module,int32,int32,int32)int32)(m,d0,u,bQ)
a=m.M
f5=m.ExcPending
if f5!=0{goto a
}
*_i32(a,uint32(h)+8)=at
if at==0{goto bb
}
if u==0{V=at
goto h
}
f7=int32(*_u8(a,uint32(u)+4))
if f7&64!=0{V=at
goto h
}
f8= *_i32(a,uint32(u))
eg=f8-1
*_i32(a,uint32(u))=eg
if eg!=0{V=at
goto h
}
Fn11415(m,u)
a=m.M
f9=m.ExcPending
if f9!=0{goto a
}
ga= *_i32(a,uint32(h)+8)
V=ga
goto h
a3:ds=Fn11229(m,dr,-1)
a=m.M
fA=m.ExcPending
if fA!=0{goto a
}
dt= *_i32(a,uint32(l0)+64)
fB= *(*int32)(unsafe.Add(a,_consts[31]))
if ds!=0{goto bc
}
F=fB
bd:fC= *_i32(a,uint32(E)+64)
fD= *_i32(a,uint32(dt))
fE= *_i32(a,uint32(fD)+12)
aT=m.T0[fE].(func(*base.Module,int32,int32,int32)int32)(m,dt,F,fC)
a=m.M
fF=m.ExcPending
if fF!=0{goto a
}
*_i32(a,uint32(h)+8)=aT
if F==0{aj=aT
goto y
}
fG=int32(*_u8(a,uint32(F)+4))
if fG&64!=0{aj=aT
goto y
}
fH= *_i32(a,uint32(F))
du=fH-1
*_i32(a,uint32(F))=du
if du!=0{aj=aT
goto y
}
Fn11415(m,F)
a=m.M
fI=m.ExcPending
if fI!=0{goto a
}
fJ= *_i32(a,uint32(h)+8)
aj=fJ
y:if aj!=0{V=aj
goto h
}
ak=l0+8
al= *_i32(a,uint32(l0)+64)
am=al+32
by=6
if(ak^am)&3!=0{goto be
}
if am&3==0{goto bf
}
dv=int32(*_u8(a,uint32(am)))
*_u8(a,uint32(ak))=uint8(dv)
if dv==0{goto bg
}
bz=l0+9
dw=5
bA=al+33
if bA&3==0{goto bh
}
dx=int32(*_u8(a,uint32(bA)))
*_u8(a,uint32(bz))=uint8(dx)
if dx==0{t=dw
H=bz
goto d
}
bB=l0+10
dy=4
bC=al+34
if bC&3==0{goto bi
}
dz=int32(*_u8(a,uint32(bC)))
*_u8(a,uint32(bB))=uint8(dz)
if dz==0{t=dy
H=bB
goto d
}
bD=3
bE=l0+11
bF=al+35
if bF&bD==0{goto bj
}
dA=int32(*_u8(a,uint32(bF)))
*_u8(a,uint32(bE))=uint8(dA)
if dA==0{t=bD
H=bE
goto d
}
r=2
s=l0+12
G=al+36
an=1
k:if an==0{bO=s
goto O
}
fK=int32(*_u8(a,uint32(G)))
if fK==0{goto bk
}
if uint32(r)<4{aW=r
aX=s
bK=G
goto P
}
bG=r
aU=s
aV=G
bl:bH= *_i32(a,uint32(aV))
dB= -2139062144
if(16843008-bH|bH)&dB!=dB{dE=bG
dF=aU
dG=aV
goto bm
}
*_i32(a,uint32(aU))=bH
bI=4
dC=aU+bI
dD=aV+bI
bJ=bG-bI
if 3<uint32(bJ){bG=bJ
aU=dC
aV=dD
goto bl
}
aW=bJ
aX=dC
bK=dD
P:if aW==0{bO=aX
goto O
}
dE=aW
dF=aX
dG=bK
bm:bL=dE
aY=dF
bM=dG
bn:dH=int32(*_u8(a,uint32(bM)))
*_u8(a,uint32(aY))=uint8(dH)
if dH==0{goto bo
}
bN=1
dI=aY+bN
dJ=bL-bN
if dJ!=0{bL=dJ
aY=dI
bM=bM+bN
goto bn
}
bO=dI
O:t=0
H=bO
d:if t!=0{goto bp
}
bq:O=c
goto c
bc:F=ds
goto bd
be:aW=by
aX=ak
bK=am
goto P
bf:r=by
s=ak
G=am
an=1
goto k
bg:t=by
H=ak
goto d
bh:r=dw
s=bz
G=bA
an=1
goto k
bi:r=dy
s=bB
G=bC
an=1
goto k
bj:r=bD
s=bE
G=bF
an=1
goto k
bk:t=r
H=s
goto d
bo:t=bL
H=aY
goto d
bp:base.MemoryFill(m,H,int32(0),t)
goto bq
a6:fV= *(*int32)(unsafe.Add(a,_consts[32]))
fW= *_i32(a,uint32(fV)+168)
N=fW
goto g
a7:if bP==4{goto br
}
hb=Fn13641(m,q,0)
a=m.M
fS=m.ExcPending
if fS!=0{goto a
}
fT=Fn13647(m,hb)
a=m.M
fU=m.ExcPending
if fU!=0{goto a
}
N=fT
goto g
a8:fN=Fn13668(m,q)
a=m.M
fO=m.ExcPending
if fO!=0{goto a
}
if fN&1!=0{goto bs
}
dK=192
bt:fP= *_i32(a,uint32(dK)+uint32(_consts[33]))
N=fP
goto g
a4:bQ=dq
goto a5
bs:dK=196
goto bt
br:ha= *_i64(a,uint32(q))
fQ=Fn13647(m,ha)
a=m.M
fR=m.ExcPending
if fR!=0{goto a
}
N=fQ
goto g
a9:ao= *_i32(a,uint32(q))
fX=int32(*_u8(a,uint32(ao)+4))
if fX&64!=0{u=ao
goto N
}
fY= *_i32(a,uint32(ao))
*_i32(a,uint32(ao))=fY+1
u=ao
goto N
ba:ap=l0+8
aq= *_i32(a,uint32(l0)+64)
ar=aq+32
bR=6
if(ap^ar)&3!=0{goto bu
}
if ar&3==0{goto bv
}
dL=int32(*_u8(a,uint32(ar)))
*_u8(a,uint32(ap))=uint8(dL)
if dL==0{goto bw
}
bS=l0+9
dM=5
bT=aq+33
if bT&3==0{goto bx
}
dN=int32(*_u8(a,uint32(bT)))
*_u8(a,uint32(bS))=uint8(dN)
if dN==0{x=dM
J=bS
goto e
}
bU=l0+10
dO=4
bV=aq+34
if bV&3==0{goto by
}
dP=int32(*_u8(a,uint32(bV)))
*_u8(a,uint32(bU))=uint8(dP)
if dP==0{x=dO
J=bU
goto e
}
bW=3
bX=l0+11
bY=aq+35
if bY&bW==0{goto bz
}
dQ=int32(*_u8(a,uint32(bY)))
*_u8(a,uint32(bX))=uint8(dQ)
if dQ==0{x=bW
J=bX
goto e
}
v=2
w=l0+12
I=aq+36
as=1
l:if as==0{b7=w
goto Q
}
f2=int32(*_u8(a,uint32(I)))
if f2==0{goto bA
}
if uint32(v)<4{a1=v
a2=w
b3=I
goto R
}
bZ=v
aZ=w
a0=I
bB:b0= *_i32(a,uint32(a0))
dR= -2139062144
if(16843008-b0|b0)&dR!=dR{dU=bZ
dV=aZ
dW=a0
goto bC
}
*_i32(a,uint32(aZ))=b0
b1=4
dS=aZ+b1
dT=a0+b1
b2=bZ-b1
if 3<uint32(b2){bZ=b2
aZ=dS
a0=dT
goto bB
}
a1=b2
a2=dS
b3=dT
R:if a1==0{b7=a2
goto Q
}
dU=a1
dV=a2
dW=b3
bC:b4=dU
a3=dV
b5=dW
bD:dX=int32(*_u8(a,uint32(b5)))
*_u8(a,uint32(a3))=uint8(dX)
if dX==0{goto bE
}
b6=1
dY=a3+b6
dZ=b4-b6
if dZ!=0{b4=dZ
a3=dY
b5=b5+b6
goto bD
}
b7=dY
Q:x=0
J=b7
e:if x!=0{goto bF
}
bG:O=c
goto c
bu:a1=bR
a2=ap
b3=ar
goto R
bv:v=bR
w=ap
I=ar
as=1
goto l
bw:x=bR
J=ap
goto e
bx:v=dM
w=bS
I=bT
as=1
goto l
by:v=dO
w=bU
I=bV
as=1
goto l
bz:v=bW
w=bX
I=bY
as=1
goto l
bA:x=v
J=w
goto e
bE:x=b4
J=a3
goto e
bF:base.MemoryFill(m,J,int32(0),x)
goto bG
bb:au=l0+8
av= *_i32(a,uint32(l0)+64)
aw=av+32
b8=6
if(au^aw)&3!=0{goto bH
}
if aw&3==0{goto bI
}
d1=int32(*_u8(a,uint32(aw)))
*_u8(a,uint32(au))=uint8(d1)
if d1==0{goto bJ
}
b9=l0+9
d2=5
ca=av+33
if ca&3==0{goto bK
}
d3=int32(*_u8(a,uint32(ca)))
*_u8(a,uint32(b9))=uint8(d3)
if d3==0{A=d2
L=b9
goto f
}
cb=l0+10
d4=4
cc=av+34
if cc&3==0{goto bL
}
d5=int32(*_u8(a,uint32(cc)))
*_u8(a,uint32(cb))=uint8(d5)
if d5==0{A=d4
L=cb
goto f
}
cd=3
ce=l0+11
cf=av+35
if cf&cd==0{goto bM
}
d6=int32(*_u8(a,uint32(cf)))
*_u8(a,uint32(ce))=uint8(d6)
if d6==0{A=cd
L=ce
goto f
}
y=2
z=l0+12
K=av+36
ax=1
m:if ax==0{co=z
goto S
}
f6=int32(*_u8(a,uint32(K)))
if f6==0{goto bN
}
if uint32(y)<4{a6=y
a7=z
ck=K
goto T
}
cg=y
a4=z
a5=K
bO:ch= *_i32(a,uint32(a5))
d7= -2139062144
if(16843008-ch|ch)&d7!=d7{ea=cg
eb=a4
ec=a5
goto bP
}
*_i32(a,uint32(a4))=ch
ci=4
d8=a4+ci
d9=a5+ci
cj=cg-ci
if 3<uint32(cj){cg=cj
a4=d8
a5=d9
goto bO
}
a6=cj
a7=d8
ck=d9
T:if a6==0{co=a7
goto S
}
ea=a6
eb=a7
ec=ck
bP:cl=ea
a8=eb
cm=ec
bQ:ed=int32(*_u8(a,uint32(cm)))
*_u8(a,uint32(a8))=uint8(ed)
if ed==0{goto bR
}
cn=1
ee=a8+cn
ef=cl-cn
if ef!=0{cl=ef
a8=ee
cm=cm+cn
goto bQ
}
co=ee
S:A=0
L=co
f:if A!=0{goto bS
}
bT:O=c
goto c
bH:a6=b8
a7=au
ck=aw
goto T
bI:y=b8
z=au
K=aw
ax=1
goto m
bJ:A=b8
L=au
goto f
bK:y=d2
z=b9
K=ca
ax=1
goto m
bL:y=d4
z=cb
K=cc
ax=1
goto m
bM:y=cd
z=ce
K=cf
ax=1
goto m
bN:A=y
L=z
goto f
bR:A=cl
L=a8
goto f
bS:base.MemoryFill(m,L,int32(0),A)
goto bT
aU:gb= *_i32(a,uint32(E))
eh=gb+8
goto aV
ar:ej= *_i32(a,uint32(l0)+88)
ek= *_i32(a,uint32(l1)+16)
gh= *_i32(a,uint32(l0)+20)
if gh==0{goto bU
}
bV:if c==0{o=ek
goto b
}
if ej!=0{goto bW
}
em=9091740
bX:n=c
az=1
cp=ek
bY:gk= *_i32(a,uint32(n)+12)
if gk== -1{aA=az
aa=cp
goto n
}
gl= *_i32(a,uint32(n))
W= *_i32(a,uint32(n)+4)
d=Fn11462(m,(W+28)&-8)
a=m.M
gm=m.ExcPending
if gm!=0{goto a
}
*_i32(a,uint32(d)+16)=W
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
cq=d+20
if W!=0{goto bZ
}
b0:gn=0
*_u8(a,uint32(W+cq))=uint8(gn)
if W==1{goto b1
}
b2:en= *_i32(a,uint32(l0)+20)
eQ= *_i64(a,uint32(d)+8)
if eQ==0{goto b3
}
cF=eQ
b4:cr= *_i32(a,uint32(en)+16)
gq= *_i32(a,uint32(en)+12)
eo= *_i32(a,uint32(cr+(gq|base.I32_wrap_i64(cF))<<2))
if eo== -1{goto b5
}
cs=eo+cr
ep= *_i32(a,uint32(cs)+24)
if ep==d{cu=cs
goto U
}
ba=cs
bb=ep
b6:he= *_i64(a,uint32(ba)+16)
if he!=cF{goto z
}
if bb==0{goto z
}
eq= *_i32(a,uint32(bb)+16)
gr= *_i32(a,uint32(d)+16)
if eq!=gr{goto z
}
gs=Fn37983(m,bb+20,d+20,eq)
a=m.M
if gs==0{cu=ba
goto U
}
z:er= *_i32(a,uint32(ba)+12)
if er== -1{goto b7
}
ct=er+cr
es= *_i32(a,uint32(ct)+24)
if es!=d{ba=ct
bb=es
goto b6
}
cu=ct
U:bc=cu
V:if bc==0{goto W
}
X= *_i32(a,uint32(bc))
gt=int32(*_u8(a,uint32(X)+4))
if gt&64==0{goto b8
}
b9: *_i32(a,uint32(n)+8)=X
gv= *_i32(a,uint32(X)+16)
Y=X
cv=gv
Z=az
X:hf=int64(*_i32(a,uint32(n)+12))
gE= *_i32(a,uint32(l0)+20)
gF=int32(*_u8(a,uint32(Y)+4))
if gF&64==0{goto ca
}
cb:bd=cv+cp
*_i32(a,uint32(b)+40)=13
*_i32(a,uint32(b)+32)=Y
gH=Fn13303(m,gE,hf,b+32)
a=m.M
gI=m.ExcPending
if gI!=0{goto a
}
ev= *_i32(a,uint32(d)+4)
if ev&64!=0{aA=Z
aa=bd
goto n
}
gJ= *_i32(a,uint32(d))
ew=gJ-1
*_i32(a,uint32(d))=ew
if ew!=0{aA=Z
aa=bd
goto n
}
if ev&128!=0{goto cc
}
Fn11415(m,d)
a=m.M
gK=m.ExcPending
if gK!=0{goto a
}
aA=Z
aa=bd
n:ex= *_i32(a,uint32(n)+16)
if ex!=0{n=ex
az=aA
cp=aa
goto bY
}
o=aa
goto b
bU:el=Fn11440(m)
a=m.M
gi=m.ExcPending
if gi!=0{goto a
}
*_i32(a,uint32(l0)+20)=el
Fn13253(m,el,13,4042,0)
a=m.M
gj=m.ExcPending
if gj!=0{goto a
}
goto bV
bW:em=ej
goto bX
bZ:base.MemoryCopy(m,cq,gl,W)
goto b0
W: *_i32(a,uint32(b))=az
P=Fn13852(m,0,em,b)
a=m.M
gw=m.ExcPending
if gw!=0{goto a
}
*_i32(a,uint32(n)+8)=P
et=az+1
eu= *_i32(a,uint32(P)+16)
gx= *_i32(a,uint32(l0)+88)
if gx==0{Y=P
cv=eu
Z=et
goto X
}
gy= *_i32(a,uint32(l0)+20)
gz=int32(*_u8(a,uint32(P)+4))
if gz&64==0{goto cd
}
ce: *_i32(a,uint32(b)+40)=13
*_i32(a,uint32(b)+32)=P
gB=Fn13286(m,gy,d,b+32)
a=m.M
gC=m.ExcPending
if gC!=0{goto a
}
gD= *_i32(a,uint32(n)+8)
Y=gD
cv=eu
Z=et
goto X
b1:gp=int32(*_u8(a,uint32(cq)))
if gp==63{goto W
}
goto b2
b3:hc=Fn13772(m,d)
a=m.M
hd= *_i64(a,uint32(d)+8)
cF=hd
goto b4
b5:bc=0
goto V
b7:bc=0
goto V
b8:gu= *_i32(a,uint32(X))
*_i32(a,uint32(X))=gu+1
goto b9
cd:gA= *_i32(a,uint32(P))
*_i32(a,uint32(P))=gA+1
goto ce
ca:gG= *_i32(a,uint32(Y))
*_i32(a,uint32(Y))=gG+1
goto cb
cc:Fn38023(m,d)
a=m.M
aA=Z
aa=bd
goto n
as:ez=Fn11440(m)
a=m.M
gM=m.ExcPending
if gM!=0{goto a
}
*_i32(a,uint32(l0)+20)=ez
Fn13253(m,ez,13,4042,0)
a=m.M
gN=m.ExcPending
if gN!=0{goto a
}
goto at
av:base.MemoryCopy(m,eB,gO,aB)
goto aw
ai:cw=eE-be
if cw!=0{goto cf
}
cg:bg=cw+bf
goto aj
cf:base.MemoryCopy(m,bf,be,cw)
goto cg
ak:eF= *_i32(a,uint32(cx)+16)
if eF!=0{goto ch
}
ci:gX= *_i32(a,uint32(i)+8)
eH=gX+16
goto an
ch:base.MemoryCopy(m,bg,cx+20,eF)
goto ci
al:gY= *_i32(a,uint32(i))
base.MemoryCopy(m,bg,gY,eG)
goto am
ao:cy=eJ-bh
if cy!=0{goto cj
}
ck:cz=cy+bi
goto ap
cj:base.MemoryCopy(m,bi,bh,cy)
goto ck
}
func Fn7649(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var L,bF,bG,bH,c,bI,N,bJ,O,bK,P,bL,bM,bN,Q,az int32
var bO,bP,bQ,bR,bS,bT,bU,bV,bW,bX,bY,bZ,R,b0,S,b1 int32
var T,b2,b3,b4,t,aA,aB,b5,u,b6,b7,b8,b9,aC,ca,cb int32
var cc,e,cd,ce,U,cf,V,cg,ch,ci,aD,W,aE,cj,ck,cl int32
var cm,cn,co,cp,cq,cr,cs,ct,cu,cv,cw,cx,cy,cz,cA,cB int32
var cC,cD,cE,cF,cG,cH,cI,cJ,cK,cL,cM,cN,cO,cP,cQ,cR int32
var aF,cS,f,X,cT,Y,cU,Z,cV,cW,cX,g,aG,aH,cY,v int32
var cZ,c0,c1,c2,aI,aJ,c3,w,c4,c5,c6,c7,aK,aL,c8,x int32
var c9,da,db,dc,aM,dd,de,aN,aO,df,r,aP,dg,dh,di,dj int32
var dk,aQ,aR,dl,aa,dm,ab,dn,do,dp,ac,aS,dq,dr,aT,ds int32
var d,ad,dt,ae,du,af,dv,dw,dx,h,aU,aV,dy,y,dz,dA int32
var dB,dC,aW,aX,dD,z,dE,dF,dG,dH,aY,aZ,dI,A,dJ,dK int32
var dL,dM,a0,dN,B,dO,a1,dP,ag,a2,dQ,i,C,a3,a4,dR int32
var dS,ah,a5,dT,dU,dV,dW,dX,a6,dY,dZ,a7,a8,j,a9,d0 int32
var k,ai,d1,aj,d2,ak,d3,d4,d5,l,ba,bb,d6,D,d7,d8 int32
var d9,ea,bc,bd,eb,E,ec,ed,ee,ef,be,bf,eg,F,eh,ei int32
var ej,ek,bg,el,al,bh,em,bi,n,bj,en,eo,am,bk,ep,b int32
var eq,er,es,et,eu,ev,ew,ex,ey,ez,eA,eB,an,eC,ao,eD int32
var ap,eE,eF,eG,G,bl,bm,eH,H,eI,eJ,eK,eL,bn,eM,eN int32
var eO,bo,eP,o,aq,eQ,ar,eR,as,eS,eT,eU,p,bp,bq,eV int32
var I,eW,eX,eY,eZ,br,bs,e0,J,e1,e2,e3,e4,bt,bu,e5 int32
var K,e6,e7,e8,e9,bv,fa,bw,bx,fb,s,by,fc,bz,fd,fe int32
var ff,fg,fh,fi,bA,bB,bC,q,fj,fk,at,fl,au,fm,fn,fo int32
var bD,av,fp,fq,fr,fs,ft,aw,fu,ax,fv,fw,fx,bE,ay,fy int32
var fz,fA,fB int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=bL,b2,b7,cg,cV,c0,c5,da,dn,dv,dA,dF,dK,dY,d3,d8
_,_,_,_,_,_,_,_,_,_=ed,ei,eE,eJ,eS,eX,e2,e7,fm,fv
L=0
bF=m.G0
bG=m.G4
if bF-bG<65536{goto g
}
bH=m.G0
c=bH-32
m.G0=c
bI= *_i32(a,uint32(l0))
N= *_i32(a,uint32(l3))
if N==0{goto h
}
bJ= *_i32(a,uint32(N)+16)
O=bJ+1
bK= *_i32(a,uint32(l3)+4)
if uint32(O)<uint32(bK){Q=O
az=N
goto i
}
P=O
j:bL=Fn13743(m,l3,P,0)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
bN= *_i32(a,uint32(l3))
Q=P
az=bN
i: *_u8(a,uint32(Q+az+19))=uint8(bI)
bO= *_i32(a,uint32(l3))
*_i32(a,uint32(bO)+16)=Q
bP= *_i32(a,uint32(l0)+8)
Fn7647(m,bP,l3)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
bR= *_i32(a,uint32(l0)+12)
Fn7647(m,bR,l3)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
bT= *_i32(a,uint32(l0)+36)
Fn7647(m,bT,l3)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
bV= *_i32(a,uint32(l0)+40)
Fn7647(m,bV,l3)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
bX= *_i32(a,uint32(l0)+44)
Fn7647(m,bX,l3)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
bZ=int32(*_u8(a,uint32(l0)+4))
R= *_i32(a,uint32(l3))
if R==0{goto k
}
b0= *_i32(a,uint32(R)+16)
S=b0+1
b1= *_i32(a,uint32(l3)+4)
if uint32(S)<uint32(b1){t=S
aA=R
goto l
}
T=S
m:b2=Fn13743(m,l3,T,0)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
b4= *_i32(a,uint32(l3))
t=T
aA=b4
l: *_u8(a,uint32(t+aA+19))=uint8(bZ)
aB= *_i32(a,uint32(l3))
*_i32(a,uint32(aB)+16)=t
b5= *_i32(a,uint32(l0)+48)
u=t+1
b6= *_i32(a,uint32(l3)+4)
if uint32(b6)<=uint32(u){goto n
}
aC=aB
o: *_u8(a,uint32(aC+u+19))=uint8(b5)
ca= *_i32(a,uint32(l3))
*_i32(a,uint32(ca)+16)=u
cb= *_i32(a,uint32(l0)+28)
Fn7650(m,cb,l1,l3)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
e= *_i32(a,uint32(l3))
cd= *_i32(a,uint32(l0)+24)
if cd!=0{goto p
}
if e==0{goto q
}
dl= *_i32(a,uint32(e)+16)
aa=dl+1
dm= *_i32(a,uint32(l3)+4)
if uint32(aa)<uint32(dm){ac=aa
aS=e
goto r
}
ab=aa
s:dn=Fn13743(m,l3,ab,0)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
dp= *_i32(a,uint32(l3))
ac=ab
aS=dp
r:dq=0
*_u8(a,uint32(ac+aS+19))=uint8(dq)
dr= *_i32(a,uint32(l3))
*_i32(a,uint32(dr)+16)=ac
b:aT= *_i32(a,uint32(l0)+16)
if aT!=0{goto t
}
d=0
u:ad= *_i32(a,uint32(l3))
if ad==0{goto v
}
dt= *_i32(a,uint32(ad)+16)
ae=dt+1
du= *_i32(a,uint32(l3)+4)
if uint32(ae)<uint32(du){h=ae
aU=ad
goto w
}
af=ae
x:dv=Fn13743(m,l3,af,0)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
dx= *_i32(a,uint32(l3))
h=af
aU=dx
w: *_u8(a,uint32(h+aU+19))=uint8(d)
aV= *_i32(a,uint32(l3))
*_i32(a,uint32(aV)+16)=h
dy=int32(uint32(d)>>8)
y=h+1
dz= *_i32(a,uint32(l3)+4)
if uint32(dz)<=uint32(y){goto y
}
aW=aV
z: *_u8(a,uint32(y+aW+19))=uint8(dy)
aX= *_i32(a,uint32(l3))
*_i32(a,uint32(aX)+16)=y
dD=int32(uint32(d)>>16)
z=h+2
dE= *_i32(a,uint32(l3)+4)
if uint32(dE)<=uint32(z){goto A
}
aY=aX
B: *_u8(a,uint32(z+aY+19))=uint8(dD)
aZ= *_i32(a,uint32(l3))
*_i32(a,uint32(aZ)+16)=z
dI=int32(uint32(d)>>24)
A=h+3
dJ= *_i32(a,uint32(l3)+4)
if uint32(dJ)<=uint32(A){goto C
}
a0=aZ
D: *_u8(a,uint32(A+a0+19))=uint8(dI)
dN= *_i32(a,uint32(l3))
*_i32(a,uint32(dN)+16)=A
if d==0{j=L
goto d
}
B=Fn11440(m)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
a1=0
Fn13253(m,B,d,a1,a1)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
ag= *_i32(a,uint32(l0)+16)
a2= *_i32(a,uint32(ag)+20)
if a2==0{j=B
goto d
}
dQ= *_i32(a,uint32(ag)+16)
i=dQ
C=d
a3=a2
a4=0
E:dR=int32(*_u8(a,uint32(ag)+8))
if dR&4!=0{goto F
}
dS= *_i32(a,uint32(i)+24)
ah=dS
a5=i+32
G:dT=int32(*_u8(a,uint32(i)+8))
if dT!=0{goto H
}
a7=C
I:a8=a3-1
if a8!=0{i=a5
C=a7
a3=a8
a4=ah
goto E
}
j=B
d:a9= *_i32(a,uint32(l0)+20)
if a9!=0{goto J
}
k=L
K:ai= *_i32(a,uint32(l3))
if ai==0{goto L
}
d1= *_i32(a,uint32(ai)+16)
aj=d1+1
d2= *_i32(a,uint32(l3)+4)
if uint32(aj)<uint32(d2){l=aj
ba=ai
goto M
}
ak=aj
N:d3=Fn13743(m,l3,ak,0)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
d5= *_i32(a,uint32(l3))
l=ak
ba=d5
M: *_u8(a,uint32(l+ba+19))=uint8(k)
bb= *_i32(a,uint32(l3))
*_i32(a,uint32(bb)+16)=l
d6=int32(uint32(k)>>8)
D=l+1
d7= *_i32(a,uint32(l3)+4)
if uint32(d7)<=uint32(D){goto O
}
bc=bb
P: *_u8(a,uint32(bc+D+19))=uint8(d6)
bd= *_i32(a,uint32(l3))
*_i32(a,uint32(bd)+16)=D
eb=int32(uint32(k)>>16)
E=l+2
ec= *_i32(a,uint32(l3)+4)
if uint32(ec)<=uint32(E){goto Q
}
be=bd
R: *_u8(a,uint32(be+E+19))=uint8(eb)
bf= *_i32(a,uint32(l3))
*_i32(a,uint32(bf)+16)=E
eg=int32(uint32(k)>>24)
F=l+3
eh= *_i32(a,uint32(l3)+4)
if uint32(eh)<=uint32(F){goto S
}
bg=bf
T: *_u8(a,uint32(bg+F+19))=uint8(eg)
el= *_i32(a,uint32(l3))
*_i32(a,uint32(el)+16)=F
if k==0{goto e
}
al= *_i32(a,uint32(l0)+20)
bh= *_i32(a,uint32(al)+20)
if bh==0{goto e
}
em= *_i32(a,uint32(al)+16)
bi=bh
n=em
bj=L
U:en=int32(*_u8(a,uint32(al)+8))
if en&4!=0{goto V
}
eo= *_i32(a,uint32(n)+24)
am=eo
bk=n+32
W:ep=int32(*_u8(a,uint32(n)+8))
if ep==0{goto c
}
b= *_i32(a,uint32(n))
Fn7648(m,am,l3)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
er= *_i32(a,uint32(b))
Fn7647(m,er,l3)
a=m.M
es=m.ExcPending
if es!=0{goto a
}
et= *_i32(a,uint32(b)+4)
Fn7647(m,et,l3)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
ev= *_i32(a,uint32(b)+8)
Fn7647(m,ev,l3)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
ex= *_i32(a,uint32(b)+12)
Fn7647(m,ex,l3)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
ez= *_i32(a,uint32(b)+16)
Fn7647(m,ez,l3)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
eB= *_i32(a,uint32(b)+20)
an= *_i32(a,uint32(l3))
if an==0{goto X
}
eC= *_i32(a,uint32(an)+16)
ao=eC+1
eD= *_i32(a,uint32(l3)+4)
if uint32(ao)<uint32(eD){G=ao
bl=an
goto Y
}
ap=ao
Z:eE=Fn13743(m,l3,ap,0)
a=m.M
eF=m.ExcPending
if eF!=0{goto a
}
eG= *_i32(a,uint32(l3))
G=ap
bl=eG
Y: *_u8(a,uint32(G+bl+19))=uint8(eB)
bm= *_i32(a,uint32(l3))
*_i32(a,uint32(bm)+16)=G
eH= *_i32(a,uint32(b)+24)
H=G+1
eI= *_i32(a,uint32(l3)+4)
if uint32(eI)<=uint32(H){goto aa
}
bn=bm
ab: *_u8(a,uint32(bn+H+19))=uint8(eH)
eM= *_i32(a,uint32(l3))
*_i32(a,uint32(eM)+16)=H
eN= *_i32(a,uint32(b)+32)
Fn7650(m,eN,l1,l3)
a=m.M
eO=m.ExcPending
if eO!=0{goto a
}
bo= *_i32(a,uint32(b)+28)
if bo!=0{goto ac
}
o=0
ad:aq= *_i32(a,uint32(l3))
if aq==0{goto ae
}
eQ= *_i32(a,uint32(aq)+16)
ar=eQ+1
eR= *_i32(a,uint32(l3)+4)
if uint32(ar)<uint32(eR){p=ar
bp=aq
goto af
}
as=ar
ag:eS=Fn13743(m,l3,as,0)
a=m.M
eT=m.ExcPending
if eT!=0{goto a
}
eU= *_i32(a,uint32(l3))
p=as
bp=eU
af: *_u8(a,uint32(p+bp+19))=uint8(o)
bq= *_i32(a,uint32(l3))
*_i32(a,uint32(bq)+16)=p
eV=int32(uint32(o)>>8)
I=p+1
eW= *_i32(a,uint32(l3)+4)
if uint32(eW)<=uint32(I){goto ah
}
br=bq
ai: *_u8(a,uint32(I+br+19))=uint8(eV)
bs= *_i32(a,uint32(l3))
*_i32(a,uint32(bs)+16)=I
e0=int32(uint32(o)>>16)
J=p+2
e1= *_i32(a,uint32(l3)+4)
if uint32(e1)<=uint32(J){goto aj
}
bt=bs
ak: *_u8(a,uint32(J+bt+19))=uint8(e0)
bu= *_i32(a,uint32(l3))
*_i32(a,uint32(bu)+16)=J
e5=int32(uint32(o)>>24)
K=p+3
e6= *_i32(a,uint32(l3)+4)
if uint32(e6)<=uint32(K){goto al
}
bv=bu
am: *_u8(a,uint32(K+bv+19))=uint8(e5)
fa= *_i32(a,uint32(l3))
*_i32(a,uint32(fa)+16)=K
if o==0{goto c
}
bw= *_i32(a,uint32(b)+28)
bx= *_i32(a,uint32(bw)+20)
if bx==0{goto c
}
fb= *_i32(a,uint32(bw)+16)
s=fb
by=bx<<5
an:fc=int32(*_u8(a,uint32(s+8)))
if fc!=0{goto ao
}
ap:bA=32
bB=by-bA
if bB!=0{s=s+bA
by=bB
goto an
}
c:bC=bi-1
if bC!=0{bi=bC
n=bk
bj=am
goto U
}
e:q= *_i32(a,uint32(l3))
fj= *_i32(a,uint32(l0)+32)
if fj!=0{goto aq
}
if q==0{goto ar
}
ft= *_i32(a,uint32(q)+16)
aw=ft+1
fu= *_i32(a,uint32(l3)+4)
if uint32(aw)<uint32(fu){bE=q
ay=aw
goto as
}
ax=aw
at:fv=Fn13743(m,l3,ax,0)
a=m.M
fw=m.ExcPending
if fw!=0{goto a
}
fx= *_i32(a,uint32(l3))
bE=fx
ay=ax
as:fy=0
*_u8(a,uint32(bE+ay+19))=uint8(fy)
fz= *_i32(a,uint32(l3))
*_i32(a,uint32(fz)+16)=ay
au:if j!=0{goto av
}
f:m.G0=c+32
return
g:base.Wasm_trap_unreachable()
for{}
h:P=1
goto j
a:return
k:T=1
goto m
n:b7=Fn13743(m,l3,u,0)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
b9= *_i32(a,uint32(l3))
aC=b9
goto o
p:if e==0{goto aw
}
ce= *_i32(a,uint32(e)+16)
U=ce+1
cf= *_i32(a,uint32(l3)+4)
if uint32(U)<uint32(cf){aD=e
W=U
goto ax
}
V=U
ay:cg=Fn13743(m,l3,V,0)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
ci= *_i32(a,uint32(l3))
aD=ci
W=V
ax:aE=1
*_u8(a,uint32(aD+W+19))=uint8(aE)
cj= *_i32(a,uint32(l3))
*_i32(a,uint32(cj)+16)=W
ck= *_i32(a,uint32(l0)+24)
cl= *_i32(a,uint32(ck)+4)
Fn7675(m,cl,l3)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
cn= *_i32(a,uint32(l0)+24)
co= *_i32(a,uint32(cn)+8)
Fn7675(m,co,l3)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
cq= *_i32(a,uint32(l0)+24)
cr= *_i32(a,uint32(cq)+12)
Fn7675(m,cr,l3)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
ct= *_i32(a,uint32(l0)+24)
cu= *_i32(a,uint32(ct)+16)
Fn7675(m,cu,l3)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
cw= *_i32(a,uint32(l0)+24)
cx= *_i32(a,uint32(cw)+20)
Fn7675(m,cx,l3)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
cz= *_i32(a,uint32(l0)+24)
cA= *_i32(a,uint32(cz)+24)
Fn7675(m,cA,l3)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
cC= *_i32(a,uint32(l0)+24)
cD= *_i32(a,uint32(cC)+28)
Fn7675(m,cD,l3)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
cF= *_i32(a,uint32(l0)+24)
cG= *_i32(a,uint32(cF)+32)
Fn7675(m,cG,l3)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
cI= *_i32(a,uint32(l0)+24)
cJ= *_i32(a,uint32(cI)+36)
Fn7675(m,cJ,l3)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
cL= *_i32(a,uint32(l0)+24)
cM= *_i32(a,uint32(cL)+40)
Fn7676(m,cM,l3)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
cO= *_i32(a,uint32(l0)+24)
cP= *_i32(a,uint32(cO)+44)
Fn7676(m,cP,l3)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
cR= *_i32(a,uint32(l0)+24)
aF= *_i32(a,uint32(cR))
if aF!=0{goto az
}
f=0
aA:X= *_i32(a,uint32(l3))
if X!=0{goto aB
}
Z=aE
aC:cV=Fn13743(m,l3,Z,0)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
cX= *_i32(a,uint32(l3))
g=Z
aG=cX
aD: *_u8(a,uint32(g+aG+19))=uint8(f)
aH= *_i32(a,uint32(l3))
*_i32(a,uint32(aH)+16)=g
cY=int32(uint32(f)>>8)
v=g+1
cZ= *_i32(a,uint32(l3)+4)
if uint32(cZ)<=uint32(v){goto aE
}
aI=aH
aF: *_u8(a,uint32(v+aI+19))=uint8(cY)
aJ= *_i32(a,uint32(l3))
*_i32(a,uint32(aJ)+16)=v
c3=int32(uint32(f)>>16)
w=g+2
c4= *_i32(a,uint32(l3)+4)
if uint32(c4)<=uint32(w){goto aG
}
aK=aJ
aH: *_u8(a,uint32(w+aK+19))=uint8(c3)
aL= *_i32(a,uint32(l3))
*_i32(a,uint32(aL)+16)=w
c8=int32(uint32(f)>>24)
x=g+3
c9= *_i32(a,uint32(l3)+4)
if uint32(c9)<=uint32(x){goto aI
}
aM=aL
aJ: *_u8(a,uint32(x+aM+19))=uint8(c8)
dd= *_i32(a,uint32(l3))
*_i32(a,uint32(dd)+16)=x
if f==0{goto b
}
de= *_i32(a,uint32(l0)+24)
aN= *_i32(a,uint32(de))
aO= *_i32(a,uint32(aN)+20)
if aO==0{goto b
}
df= *_i32(a,uint32(aN)+16)
r=df
aP=aO<<5
aK:dg=int32(*_u8(a,uint32(r+8)))
if dg!=0{goto aL
}
aM:aQ=32
aR=aP-aQ
if aR!=0{r=r+aQ
aP=aR
goto aK
}
goto b
aw:V=1
goto ay
az:cS= *_i32(a,uint32(aF)+24)
f=cS
goto aA
aB:cT= *_i32(a,uint32(X)+16)
Y=cT+1
cU= *_i32(a,uint32(l3)+4)
if uint32(Y)<uint32(cU){g=Y
aG=X
goto aD
}
Z=Y
goto aC
aE:c0=Fn13743(m,l3,v,0)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
c2= *_i32(a,uint32(l3))
aI=c2
goto aF
aG:c5=Fn13743(m,l3,w,0)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
c7= *_i32(a,uint32(l3))
aK=c7
goto aH
aI:da=Fn13743(m,l3,x,0)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
dc= *_i32(a,uint32(l3))
aM=dc
goto aJ
aL:dh= *_i32(a,uint32(r+24))
di= *_i32(a,uint32(r))
Fn7676(m,di,l3)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
Fn7648(m,dh,l3)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
goto aM
q:ab=1
goto s
t:ds= *_i32(a,uint32(aT)+24)
d=ds
goto u
v:af=1
goto x
y:dA=Fn13743(m,l3,y,0)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
dC= *_i32(a,uint32(l3))
aW=dC
goto z
A:dF=Fn13743(m,l3,z,0)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
dH= *_i32(a,uint32(l3))
aY=dH
goto B
C:dK=Fn13743(m,l3,A,0)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
dM= *_i32(a,uint32(l3))
a0=dM
goto D
F:ah=a4
a5=i+16
goto G
H:dU= *_i32(a,uint32(i))
*_i32(a,uint32(c)+28)=dU
Fn7648(m,ah,l3)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
dW= *_i32(a,uint32(c)+28)
Fn7649(m,dW,l1,l2,l3)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
a6=4
*_i32(a,uint32(c)+16)=a6
*_i64(a,uint32(c)+8)=base.I64_extend_i32_u(C)
dY=Fn13291(m,B,c+28,a6,c+8)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
a7=C-1
goto I
J:d0= *_i32(a,uint32(a9)+24)
k=d0
goto K
L:ak=1
goto N
O:d8=Fn13743(m,l3,D,0)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
ea= *_i32(a,uint32(l3))
bc=ea
goto P
Q:ed=Fn13743(m,l3,E,0)
a=m.M
ee=m.ExcPending
if ee!=0{goto a
}
ef= *_i32(a,uint32(l3))
be=ef
goto R
S:ei=Fn13743(m,l3,F,0)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
ek= *_i32(a,uint32(l3))
bg=ek
goto T
V:am=bj
bk=n+16
goto W
X:ap=1
goto Z
aa:eJ=Fn13743(m,l3,H,0)
a=m.M
eK=m.ExcPending
if eK!=0{goto a
}
eL= *_i32(a,uint32(l3))
bn=eL
goto ab
ac:eP= *_i32(a,uint32(bo)+24)
o=eP
goto ad
ae:as=1
goto ag
ah:eX=Fn13743(m,l3,I,0)
a=m.M
eY=m.ExcPending
if eY!=0{goto a
}
eZ= *_i32(a,uint32(l3))
br=eZ
goto ai
aj:e2=Fn13743(m,l3,J,0)
a=m.M
e3=m.ExcPending
if e3!=0{goto a
}
e4= *_i32(a,uint32(l3))
bt=e4
goto ak
al:e7=Fn13743(m,l3,K,0)
a=m.M
e8=m.ExcPending
if e8!=0{goto a
}
e9= *_i32(a,uint32(l3))
bv=e9
goto am
ao:bz= *_i32(a,uint32(s))
fd= *_i32(a,uint32(s+24))
Fn7648(m,fd,l3)
a=m.M
fe=m.ExcPending
if fe!=0{goto a
}
ff= *_i32(a,uint32(bz))
Fn7647(m,ff,l3)
a=m.M
fg=m.ExcPending
if fg!=0{goto a
}
fh= *_i32(a,uint32(bz)+4)
Fn7647(m,fh,l3)
a=m.M
fi=m.ExcPending
if fi!=0{goto a
}
goto ap
aq:if q==0{goto aN
}
fk= *_i32(a,uint32(q)+16)
at=fk+1
fl= *_i32(a,uint32(l3)+4)
if uint32(at)<uint32(fl){bD=q
av=at
goto aO
}
au=at
aP:fm=Fn13743(m,l3,au,0)
a=m.M
fn=m.ExcPending
if fn!=0{goto a
}
fo= *_i32(a,uint32(l3))
bD=fo
av=au
aO:fp=1
*_u8(a,uint32(bD+av+19))=uint8(fp)
fq= *_i32(a,uint32(l3))
*_i32(a,uint32(fq)+16)=av
fr= *_i32(a,uint32(l0)+32)
Fn7677(m,fr,l2,j,l3)
a=m.M
fs=m.ExcPending
if fs!=0{goto a
}
goto au
aN:au=1
goto aP
ar:ax=1
goto at
av:Fn13313(m,j)
a=m.M
fA=m.ExcPending
if fA!=0{goto a
}
Fn11415(m,j)
a=m.M
fB=m.ExcPending
if fB!=0{goto a
}
goto f
goto f
}
func Fn8634(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var J,bL,bM,bN,b,al,bO,aD,bP,bQ,am,aE,aF,aG,aH,S int32
var T,U,O,V,bR,bS,bT,d,P,l,aI,aJ,bU,bV,bW,n int32
var an,bX,g,bY,bZ,c,b0,t,W,b1,b2,u,b3,Q,b4,aK int32
var aL,b5,aM,aN,b6,b7,b8,aO,e,b9,h,ca,aP,cb,cc,cd int32
var ce,cf,v,aQ,aR,X,cg,ch,w,Y,aS,aT,ci,cj,ck,ao int32
var ap,cl,x,y,aU,aV,cm,cn,aq,ar,aW,Z,aX,co,cp,aY int32
var cq,aZ,aa,cr,cs,a0,ct,cu,cv,a1,o,a2,cw,ab,cx,a3 int32
var p,ac,cy,cz,ad,z,as,a4,cA,a5,at,cB,a6,a7,cC,K int32
var a8,cD,a9,au,cE,ba,bb,cF,av,aw,cG,cH,bc,cI,bd,be int32
var i,bf,bg,cJ,cK,cL,bh,cM,bi,bj,bk,cN,ae,ax,L,bl int32
var bm,cO,cP,cQ,cR,af,cS,cT,cU,cV,bn,cW,bo,ag,cX,cY int32
var bp,ah,bq,cZ,R,ai,c0,ay,c1,N,br,bs,c2,c3,c4,c5 int32
var c6,A,q,B,C,D,E,c7,bt,f,bu,bv,az,bw,bx,by int32
var aA,aB,bz,bA,c8,c9,da,db,bB,dc,dd,de,bC,df,aj int32
var ak,j,bD,k,dg,dh,di,dj,dk,dl,dm,dn,do,dp,dq,dr int64
var ds,dt,bE,r,s,aC,du,bF,dv,dw,dx,dy,dz,dA,dB,dC int64
var dD,dE,dF,dG,dH,dI,dJ,dK,dL,dM,dN,dO,dP,dQ,dR,dS int64
var dT,dU,dV,dW,dX,dY,F,G,H,I,bG,bH,bI,bJ,dZ,d0 int64
var d1,d2,d3,d4,bK int64
_,_,_,_,_,_,_=bU,bV,bW,cO,cQ,c2,c4
J=0
bL=m.G0
bM=m.G4
if bL-bM<65536{goto t
}
bN=m.G0
b=bN-256
m.G0=b
al=0
*_i32(a,uint32(b)+252)=al
*_i32(a,uint32(b)+144)=al
ak=0
*_i64(a,uint32(b)+136)=ak
*_i64(a,uint32(b)+128)=ak
*_i32(a,uint32(b)+120)=al
*_i64(a,uint32(b)+112)=ak
*_i64(a,uint32(b)+104)=ak
if l2==1{goto u
}
aE=6630
if l3|l4==0{goto v
}
aF=8869200
aG=6629
if l3==0{goto j
}
if l4!=0{goto j
}
S=aF
T=aG
U=J
O=aE
V=0
g:bR= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+52))=b+104
*_i32(a,uint32(b+48))=b+152
*_i32(a,uint32(b)+44)=b+128
*_i32(a,uint32(b)+40)=b+200
*_i32(a,uint32(b)+36)=b+248
*_i32(a,uint32(b)+32)=b+252
bS=Fn11538(m,bR,S,b+32)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
if bS== -1{aj=b
goto e
}
d=V
P=T
l=U
aI=O
aJ=O
w:bU=28000840
j= *(*int64)(unsafe.Add(a,_consts[34]))
bD=0
*(*int64)(unsafe.Add(a,_consts[34]))=bD
bV=28000848
k= *(*int64)(unsafe.Add(a,_consts[35]))
*(*int64)(unsafe.Add(a,_consts[35]))=bD
bW=28000856
n= *(*int32)(unsafe.Add(a,_consts[36]))
an=0
*(*int32)(unsafe.Add(a,_consts[36]))=an
*(*uint8)(unsafe.Add(a,_consts[37]))=uint8(an)
dg= *(*int64)(unsafe.Add(a,_consts[38]))
*_i64(a,uint32(b)+96)=dg
dh= *(*int64)(unsafe.Add(a,_consts[39]))
*_i64(a,uint32(b)+88)=dh
di= *(*int64)(unsafe.Add(a,_consts[40]))
*_i64(a,uint32(b)+80)=di
dj= *(*int64)(unsafe.Add(a,_consts[41]))
*_i64(a,uint32(b)+72)=dj
dk= *(*int64)(unsafe.Add(a,_consts[42]))
*_i64(a,uint32(b)+64)=dk
dl= *(*int64)(unsafe.Add(a,_consts[43]))
*_i64(a,uint32(b)+56)=dl
bX= *_i32(a,uint32(b)+248)
g=Fn11465(m,bX,4,an)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
bZ= *_i32(a,uint32(b)+248)
c=Fn11465(m,bZ,4,0)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
if l2!=1{goto k
}
if l3==0{goto k
}
t=b+200
W=b+128
x:dm= *_i64(a,uint32(t)+40)
*(*int64)(unsafe.Add(a,_consts[38]))=dm
dn= *_i64(a,uint32(t)+32)
*(*int64)(unsafe.Add(a,_consts[39]))=dn
do= *_i64(a,uint32(t)+24)
*(*int64)(unsafe.Add(a,_consts[40]))=do
dp= *_i64(a,uint32(t)+16)
*(*int64)(unsafe.Add(a,_consts[41]))=dp
dq= *_i64(a,uint32(t)+8)
*(*int64)(unsafe.Add(a,_consts[42]))=dq
dr= *_i64(a,uint32(t))
*(*int64)(unsafe.Add(a,_consts[43]))=dr
ds= *_i64(a,uint32(W))
*(*int64)(unsafe.Add(a,_consts[34]))=ds
dt= *_i64(a,uint32(W)+8)
*(*int64)(unsafe.Add(a,_consts[35]))=dt
b1= *_i32(a,uint32(W)+16)
*(*int32)(unsafe.Add(a,_consts[36]))=b1
l:bE=32
r=int64(uint64(k)>>(uint(bE)%64))
s=int64(uint64(j)>>(uint(bE)%64))
b2= *_i32(a,uint32(b)+248)
if b2!=0{goto y
}
z:aZ= *_i32(a,uint32(b)+252)
aa= *_i32(a,uint32(aZ))
cr=int32(*_u8(a,uint32(aZ)+9))
if cr==0{goto m
}
cs=int32(*_u8(a,uint32(aa)+4))
if cs&192!=0{goto m
}
a0=1
ct= *_i32(a,uint32(aa))
if ct==a0{a1=aa
o=a0
goto A
}
m:cu=Fn13279(m,aa)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
a1=cu
o=0
A: *_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=a1
a2= *_i32(a,uint32(c))
cw=int32(*_u8(a,uint32(a2)+8))
if cw==0{A=l1
q=b
B=c
C=g
F=j
G=k
D=o
E=n
H=r
I=s
goto c
}
ab=1
cx=base.B2i32(uint32(ab)<uint32(l2))
a3=0
p=a2
ac=a3
B:if cx&base.B2i32(l4!=a3)!=0{goto C
}
D:cz= *_i32(a,uint32(b)+248)
if 2<=uint32(cz){goto E
}
if ac==0{goto n
}
ae=ac
ax=1
o:L=p+40
F:bl= *_i32(a,uint32(l1))
bm= *_i32(a,uint32(L-16))
if bm==0{goto G
}
cQ=Fn13309(m,bl,bm)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
H:af=L-8
*_i32(a,uint32(c))=af
cS=int32(*_u8(a,uint32(L)))
if cS==0{A=l1
q=b
B=c
C=g
F=j
G=k
D=o
E=n
H=r
I=s
goto c
}
if l2==1{goto I
}
if uint32(ab)<uint32(l2){R=af
ai=ae
goto f
}
J:L=L+32
goto F
t:base.Wasm_trap_unreachable()
for{}
e:m.G0=aj+256
return
u:bO= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+28)=b+128
*_i32(a,uint32(b)+24)=b+200
*_i32(a,uint32(b)+20)=b+248
*_i32(a,uint32(b)+16)=b+252
if l3!=0{goto K
}
aD=9510954
L:bP=Fn11538(m,bO,aD,b+16)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
if bP== -1{aj=b
goto e
}
if l3!=0{goto M
}
am=6620
N:d=J
P=am
l=J
aI=am
aJ=6611
goto w
K:aD=8869200
goto L
a:return
M:am=6629
goto N
v:S=9510954
T=6620
U=J
O=aE
V=0
goto g
j:aH=6631
if l3!=0{goto O
}
if l4!=0{S=aF
T=6620
U=b+128
O=aH
V=b+200
goto g
}
O:S=8867605
T=aG
U=b+104
O=aH
V=b+152
goto g
k:if uint32(l2)<2{goto l
}
if l4==0{goto l
}
t=d
W=l
goto x
p:if bu!=0{goto P
}
Q:dZ= *_i64(a,uint32(f)+96)
*(*int64)(unsafe.Add(a,_consts[38]))=dZ
d0= *_i64(a,uint32(f)+88)
*(*int64)(unsafe.Add(a,_consts[39]))=d0
d1= *_i64(a,uint32(f)+80)
*(*int64)(unsafe.Add(a,_consts[40]))=d1
d2= *_i64(a,uint32(f)+72)
*(*int64)(unsafe.Add(a,_consts[41]))=d2
d3= *_i64(a,uint32(f)+64)
*(*int64)(unsafe.Add(a,_consts[42]))=d3
d4= *_i64(a,uint32(f)+56)
*(*int64)(unsafe.Add(a,_consts[43]))=d4
*(*int32)(unsafe.Add(a,_consts[36]))=bx
bK=32
*(*int64)(unsafe.Add(a,_consts[34]))=base.I64_extend_i32_u(base.I32_wrap_i64(bG))|base.I64_extend_i32_u(base.I32_wrap_i64(bJ))<<(uint(bK)%64)
*(*int64)(unsafe.Add(a,_consts[35]))=base.I64_extend_i32_u(base.I32_wrap_i64(bH))|base.I64_extend_i32_u(base.I32_wrap_i64(bI))<<(uint(bK)%64)
Fn11415(m,bv)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
Fn11415(m,az)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
if bw==0{aj=f
goto e
}
bC= *_i32(a,uint32(bt))
df= *_i32(a,uint32(bC))
*_i32(a,uint32(bC))=df+1
aj=f
goto e
y:u=J
R:b3= *_i32(a,uint32(b)+252)
Q=b3+u<<4
b4=int32(*_u8(a,uint32(Q)+8))
if b4!=7{goto S
}
h= *_i32(a,uint32(Q))
ca= *_i32(a,uint32(h)+24)
aP=ca<<5+32
cb=int32(*_u8(a,uint32(h)+4))
if cb&128!=0{goto T
}
ce=Fn11462(m,aP)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
v=ce
U:aQ=u<<2
*_i32(a,uint32(c+aQ))=v
aR=aQ+g
*_i32(a,uint32(aR))=v
X= *_i32(a,uint32(h)+20)
cg=int32(*_u8(a,uint32(h)+8))
if cg&4!=0{goto V
}
if X==0{Z=v
goto h
}
cl= *_i32(a,uint32(h)+16)
x=v
y=cl
aU=X
aV=0
W:cm=int32(*_u8(a,uint32(y+8)))
if cm!=0{goto X
}
aq=x
ar=aU
Y:aW=aV+1
if uint32(aW)<uint32(ar){x=aq
y=y+32
aU=ar
aV=aW
goto W
}
Z=aq
h: *_i32(a,uint32(Z)+8)=0
aX= *_i32(a,uint32(h)+24)
if 2<=uint32(aX){goto Z
}
aa:aY=u+1
cq= *_i32(a,uint32(b)+248)
if uint32(aY)<uint32(cq){u=aY
goto R
}
goto z
S:aK=int32(*_u8(a,uint32(Q)+8))
if aK==10{goto ab
}
aM=Q
aN=aK
ac:switch aN&255-2{case 0:goto ad
case 1:goto ae
case 2:goto af
case 3:goto ag
case 4:goto ah
case 5:goto ai
case 6:goto aj
case 7:goto ak
case 8,9,13,15:goto al
case 10:goto am
case 11:goto an
case 12:goto ao
case 14:goto ap
case 16:goto aq
case 17:goto ar
default:aO=8793884
}
as:e=aO
b: *_i32(a,uint32(b))=e
Fn11510(m,u+1,8752040,b)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
*_i32(a,uint32(b)+248)=u
bt=l1
f=b
bu=u
bv=c
az=g
bG=j
bH=k
bw=J
bx=n
bI=r
bJ=s
goto p
aq:aO=8787396
goto as
ae:e=8879606
goto b
ad:e=8905609
goto b
al:base.Wasm_trap_unreachable()
for{}
ar:e=8524527
goto b
ap:e=9023364
goto b
ao:e=9017202
goto b
ai:e=8423666
goto b
an:e=8952703
goto b
am:e=8952984
goto b
ak:e=8987399
goto b
ah:e=8850815
goto b
ag:e=8524692
goto b
af:e=8482294
goto b
aj:b6= *_i32(a,uint32(aM))
b7= *_i32(a,uint32(b6)+16)
b8= *_i32(a,uint32(b7)+4)
e=b8+20
goto b
ab:aL= *_i32(a,uint32(Q))
b5=int32(*_u8(a,uint32(aL)+16))
aM=aL+8
aN=b5
goto ac
T:cc=Fn11413(m,aP)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
v=cc
goto U
V:if X==0{Z=v
goto h
}
ch= *_i32(a,uint32(h)+16)
w=v
Y=ch
aS=X
aC=0
at:aT=Y+8
ci=int32(*_u8(a,uint32(aT)))
if ci!=0{goto au
}
ao=w
ap=aS
av:bF=aC+1
if uint64(bF)<uint64(base.I64_extend_i32_u(ap)){w=ao
Y=Y+16
aS=ap
aC=bF
goto at
}
Z=ao
goto h
au:du= *_i64(a,uint32(Y))
cj= *_i32(a,uint32(aT))
*_i32(a,uint32(w)+8)=cj
*_i64(a,uint32(w))=du
*_i32(a,uint32(w)+24)=0
*_i64(a,uint32(w)+16)=aC
ck= *_i32(a,uint32(h)+20)
ao=w+32
ap=ck
goto av
X:dv= *_i64(a,uint32(y)+24)
*_i64(a,uint32(x)+24)=dv
dw= *_i64(a,uint32(y)+16)
*_i64(a,uint32(x)+16)=dw
dx= *_i64(a,uint32(y)+8)
*_i64(a,uint32(x)+8)=dx
dy= *_i64(a,uint32(y))
*_i64(a,uint32(x))=dy
cn= *_i32(a,uint32(h)+20)
aq=x+32
ar=cn
goto Y
Z:co= *_i32(a,uint32(aR))
Fn13751(m,co,aX,32,aI,6632)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
goto aa
c:c7= *_i32(a,uint32(q)+248)
bt=A
f=q
bu=c7
bv=B
az=C
bG=F
bH=G
bw=D
bx=E
bI=H
bJ=I
goto p
aw:ay= *_i32(a,uint32(c))
*_i32(a,uint32(c))=ay+32
c1=int32(*_u8(a,uint32(ay)+8))
if c1==0{A=l1
q=b
B=c
C=g
F=j
G=k
D=o
E=n
H=r
I=s
goto c
}
N=ay- -64
ax:br= *_i32(a,uint32(l1))
bs= *_i32(a,uint32(N-40))
if bs==0{goto ay
}
c4=Fn13309(m,br,bs)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
az: *_i32(a,uint32(c))=N
c6=int32(*_u8(a,uint32(N-24)))
if c6!=0{N=N+32
goto ax
}
A=l1
q=b
B=c
C=g
F=j
G=k
D=o
E=n
H=r
I=s
goto c
C:dz= *_i64(a,uint32(d)+40)
*(*int64)(unsafe.Add(a,_consts[38]))=dz
dA= *_i64(a,uint32(d)+32)
*(*int64)(unsafe.Add(a,_consts[39]))=dA
dB= *_i64(a,uint32(d)+24)
*(*int64)(unsafe.Add(a,_consts[40]))=dB
dC= *_i64(a,uint32(d)+16)
*(*int64)(unsafe.Add(a,_consts[41]))=dC
dD= *_i64(a,uint32(d)+8)
*(*int64)(unsafe.Add(a,_consts[42]))=dD
dE= *_i64(a,uint32(d))
*(*int64)(unsafe.Add(a,_consts[43]))=dE
dF= *_i64(a,uint32(l))
*(*int64)(unsafe.Add(a,_consts[34]))=dF
dG= *_i64(a,uint32(l)+8)
*(*int64)(unsafe.Add(a,_consts[35]))=dG
cy= *_i32(a,uint32(l)+16)
*(*int32)(unsafe.Add(a,_consts[36]))=cy
goto D
i:goto aw
f:c0=int32(*_u8(a,uint32(R)+8))
if c0!=0{p=R
ac=ai
goto B
}
A=l1
q=b
B=c
C=g
F=j
G=k
D=o
E=n
H=r
I=s
goto c
n:bn=p+32
*_i32(a,uint32(c))=bn
cW=int32(*_u8(a,uint32(p)+40))
if cW==0{A=l1
q=b
B=c
C=g
F=j
G=k
D=o
E=n
H=r
I=s
goto c
}
bo=p
ag=bn
aA:if l2==1{goto aB
}
if uint32(ab)<uint32(l2){goto aC
}
ah=ag
aD:bq=ah+32
*_i32(a,uint32(c))=bq
cZ=int32(*_u8(a,uint32(ah)+40))
if cZ!=0{bo=ah
ag=bq
goto aA
}
A=l1
q=b
B=c
C=g
F=j
G=k
D=o
E=n
H=r
I=s
goto c
E:ad=ac
z=1
aE:if l2&ab!=0{goto aF
}
if uint32(l2)<2{i=ad
goto d
}
K=c+z<<2
a8= *_i32(a,uint32(K))
cD=int32(*_u8(a,uint32(a8)+8))
if cD==0{av=ad
goto q
}
a9=a8
aG:au=m.T0[aJ].(func(*base.Module,int32,int32)int32)(m,p,a9)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
if au<=0{av=au
goto q
}
ba= *_i32(a,uint32(K))
bb=ba+32
*_i32(a,uint32(K))=bb
cF=int32(*_u8(a,uint32(ba)+40))
if cF!=0{a9=bb
goto aG
}
i=au
d:bf=c+z<<2
bg= *_i32(a,uint32(bf))
cJ=int32(*_u8(a,uint32(bg)+8))
if cJ!=0{goto aH
}
goto i
r: *_i32(a,uint32(bi))=bj+32
bk=z+1
cN= *_i32(a,uint32(b)+248)
if uint32(bk)<uint32(cN){ad=0
z=bk
goto aE
}
goto n
s:bh= *_i32(a,uint32(K))
cM=int32(*_u8(a,uint32(bh)+8))
if cM==0{goto i
}
bi=K
bj=bh
goto r
aH:if i==0{bi=bf
bj=bg
goto r
}
ae=i
ax=z
goto o
aI:dP= *_i64(a,uint32(d)+40)
*(*int64)(unsafe.Add(a,_consts[38]))=dP
dQ= *_i64(a,uint32(d)+32)
*(*int64)(unsafe.Add(a,_consts[39]))=dQ
dR= *_i64(a,uint32(d)+24)
*(*int64)(unsafe.Add(a,_consts[40]))=dR
dS= *_i64(a,uint32(d)+16)
*(*int64)(unsafe.Add(a,_consts[41]))=dS
dT= *_i64(a,uint32(d)+8)
*(*int64)(unsafe.Add(a,_consts[42]))=dT
dU= *_i64(a,uint32(d))
*(*int64)(unsafe.Add(a,_consts[43]))=dU
cK= *_i32(a,uint32(l)+16)
*(*int32)(unsafe.Add(a,_consts[36]))=cK
dV= *_i64(a,uint32(l)+8)
*(*int64)(unsafe.Add(a,_consts[35]))=dV
dW= *_i64(a,uint32(l))
*(*int64)(unsafe.Add(a,_consts[34]))=dW
cL=int32(*_u8(a,uint32(aw)+8))
if cL==0{goto i
}
ae=1
ax=z
goto o
aF:as=c+z<<2
a4= *_i32(a,uint32(as))
cA=int32(*_u8(a,uint32(a4)+8))
if cA==0{i=ad
goto d
}
a5=a4
aJ:at=m.T0[P].(func(*base.Module,int32,int32)int32)(m,p,a5)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
if at<=0{i=at
goto d
}
a6= *_i32(a,uint32(as))
a7=a6+32
*_i32(a,uint32(as))=a7
cC=int32(*_u8(a,uint32(a6)+40))
if cC!=0{a5=a7
goto aJ
}
i=at
goto d
q:if av!=0{i=av
goto d
}
if l2!=6{goto s
}
aw= *_i32(a,uint32(K))
cG=int32(*_u8(a,uint32(aw)+8))
if cG==0{goto s
}
if l3!=0{goto aK
}
aL:bc=m.T0[P].(func(*base.Module,int32,int32)int32)(m,p,aw)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
bd=0
be=base.B2i32(bc!=bd)
if l4==bd{i=be
goto d
}
if bc!=0{goto aI
}
i=be
goto d
aK:dH= *_i64(a,uint32(b)+240)
*(*int64)(unsafe.Add(a,_consts[38]))=dH
dI= *_i64(a,uint32(b)+232)
*(*int64)(unsafe.Add(a,_consts[39]))=dI
dJ= *_i64(a,uint32(b)+224)
*(*int64)(unsafe.Add(a,_consts[40]))=dJ
dK= *_i64(a,uint32(b)+216)
*(*int64)(unsafe.Add(a,_consts[41]))=dK
dL= *_i64(a,uint32(b)+208)
*(*int64)(unsafe.Add(a,_consts[42]))=dL
dM= *_i64(a,uint32(b)+200)
*(*int64)(unsafe.Add(a,_consts[43]))=dM
dN= *_i64(a,uint32(b)+128)
*(*int64)(unsafe.Add(a,_consts[34]))=dN
dO= *_i64(a,uint32(b)+136)
*(*int64)(unsafe.Add(a,_consts[35]))=dO
cH= *_i32(a,uint32(b)+144)
*(*int32)(unsafe.Add(a,_consts[36]))=cH
goto aL
G:dX= *_i64(a,uint32(L-24))
cO=Fn13312(m,bl,dX)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
goto H
I:cT= *_i32(a,uint32(c+ax<<2))
cU=m.T0[P].(func(*base.Module,int32,int32)int32)(m,af,cT)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
if 0<=cU{R=af
ai=ae
goto f
}
goto J
aC:R=ag
ai=0
goto f
aB:cX=m.T0[P].(func(*base.Module,int32,int32)int32)(m,bo,ag)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
bp= *_i32(a,uint32(c))
if cX==0{ah=bp
goto aD
}
R=bp
ai=0
goto f
ay:dY= *_i64(a,uint32(N-48))
c2=Fn13312(m,br,dY)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
goto az
P:by=0
aA=by
aB=az
bz=by
aM:bA= *_i32(a,uint32(aB))
c8= *_i32(a,uint32(f)+252)
c9= *_i32(a,uint32(c8+aA))
da=int32(*_u8(a,uint32(c9)+4))
if da&128!=0{goto aN
}
Fn11415(m,bA)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
aO:bB=bz+1
dc= *_i32(a,uint32(f)+248)
if uint32(bB)<uint32(dc){aA=aA+16
aB=aB+4
bz=bB
goto aM
}
goto Q
aN:Fn38023(m,bA)
a=m.M
goto aO
}
func Fn9848(m*base.Module,l0 int32){a:=m.M
var bZ,A,h,b0,b1,b2,b3,b4,b5,ay,B,b6,b7,b8,b9,ca int32
var O,cb,cc,az,cd,ce,cf,cg,ch,ci,P,cj,ck,aA,aB,cl int32
var Q,cm,cn,co,aC,cp,c,cq,aD,cr,cs,ct,R,cu,aE,n int32
var aF,cv,cw,cx,cy,cz,cA,S,cB,aG,cC,cD,cE,cF,cG,cH int32
var cI,cJ,cK,cL,cM,cN,cO,aH,cP,cQ,cR,cS,cT,cU,cV,aI int32
var aJ,o,aK,aL,T,cW,aM,aN,aO,p,aP,aQ,U,cX,aR,cY int32
var cZ,aS,c0,aT,c1,c2,c3,c4,c5,c6,c7,c8,c9,da,db,dc int32
var dd,de,df,dg,dh,di,b,dj,aU,V,aV,dk,dl,C,dm,dn int32
var do,aW,dp,dq,aX,dr,ds,aY,dt,aZ,du,a0,dv,dw,dx,dy int32
var a1,W,dz,e,dA,dB,dC,D,dD,dE,dF,dG,a2,t,a3,X int32
var a4,E,a5,a6,a7,dH,dI,u,a8,dJ,Y,Z,dK,q,a9,dL int32
var ba,dM,r,bb,dN,bc,dO,s,bd,dP,be,dQ,F,dR,aa,dS int32
var dT,l,dU,dV,bf,dW,dX,f,ab,dY,j,g,dZ,k,bg,G int32
var bh,ac,d0,bi,bj,bk,d1,d2,d3,d4,d5,d6,ad,H,bl,ae int32
var d7,bm,af,v,bn,d8,d9,ea,bo,eb,ec,ed,bp,ag,I,ee int32
var ef,eg,eh,d,ei,ej,ek,w,bq,ah,br,bs,ai,bt,bu,el int32
var bv,em,en,eo,aj,bw,bx,ak,ep,al,eq,by,er,am,bz,es int32
var bA,an,bB,et,eu,bC,ev,ew,ex,ey,ez,x,bD,ao,bE,bF int32
var ap,bG,bH,eA,bI,eB,eC,eD,aq,bJ,bK,ar,eE,as,eF,bL int32
var eG,at,bM,eH,bN,au,bO,eI,eJ,bP,eK,eL,eM,bQ,eN,bR int32
var eO,eP,eQ,eR,bS,eS,bT,eT,eU,eV,bU,eW,eX,i,J,eY int32
var eZ,e0,e1,e2,e3,bV,bW,bX,K,L,e4,av,e5,N,e6,aw int32
var y,z,e7,bY,e8,e9,fa,fb int32
var fc,ax,fd,fe,ff,fg,fh int64
_,_,_,_=cR,dh,eg,eQ
bZ=m.G0
A=bZ-16
m.G0=A
h= *_i32(a,uint32(l0)+12)
b0=int32(*_u8(a,uint32(h)+7))
if b0&1==0{goto y
}
z:b2=int32(*(*uint8)(unsafe.Add(a,_consts[44])))
if b2!=1{goto d
}
b3= *(*int32)(unsafe.Add(a,_consts[45]))
b4= *_i32(a,uint32(b3)+4)
if b4!=0{goto d
}
b5=int32(*(*uint8)(unsafe.Add(a,_consts[46])))
if b5&1!=0{goto d
}
ay= *(*int32)(unsafe.Add(a,_consts[47]))
if ay&4!=0{goto A
}
O=ay
B:if O&8!=0{goto C
}
P=O
D:if P&16!=0{goto E
}
aS=P
F:if aS&32==0{goto d
}
c0= *(*int32)(unsafe.Add(a,_consts[48]))
if c0==2{aT=1
goto G
}
aT=0
G:if aT==0{goto H
}
I:c3= *_i32(a,uint32(h)+104)
c4= *(*int32)(unsafe.Add(a,_consts[49]))
c5=Fn10211(m,0,c3,c4)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
Fn38023(m,c5)
a=m.M
d:c7= *(*int32)(unsafe.Add(a,_consts[50]))
if c7!=0{goto J
}
K:de=int32(*(*uint8)(unsafe.Add(a,_consts[47])))
if de&1==0{goto k
}
ax= *(*int64)(unsafe.Add(a,_consts[51]))
df= *(*int32)(unsafe.Add(a,_consts[45]))
fd=int64(*_i32(a,uint32(df)+4))
if fd<ax{goto k
}
if ax== -1{goto k
}
*_i64(a,uint32(A))=ax
dg= *(*int32)(unsafe.Add(a,_consts[52]))
dh=Fn11991(m,dg,0,8590612,A)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
k:b=Fn9836(m,l0,h,1)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
*_i32(a,uint32(b)+20)=0
aU=b-160
V= *(*int32)(unsafe.Add(a,_consts[45]))
aV= *_i32(a,uint32(V)+12)
if uint32(aU)<uint32(aV){goto e
}
dk= *_i32(a,uint32(V)+8)
dl= *_i32(a,uint32(V)+4)
if uint32(aV+dk*(dl-1))<uint32(aU){goto e
}
C= *_i32(a,uint32(b)+8)
if C==0{goto e
}
dm= *_i32(a,uint32(C)+16)
if dm!=6{goto e
}
dn= *_i32(a,uint32(C)+20)
do=int32(*_u16(a,uint32(C+24)))
if dn^1633902431|(do^27756)!=0{goto e
}
aW=b-132
dp=int32(*_u16(a,uint32(aW)))
dq=dp|1
*_u16(a,uint32(aW))=uint16(dq)
e:aX= *(*int32)(unsafe.Add(a,_consts[47]))
if aX&1!=0{goto L
}
aY=aX
M:if aY&32!=0{goto N
}
O:dw= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(b)+48)=dw
dx=int32(*_u8(a,uint32(l0)+26))
if dx&16!=0{goto P
}
Q:a1= *(*int32)(unsafe.Add(a,_consts[47]))
if a1&2!=0{goto R
}
aa=a1
S:if aa&4!=0{goto T
}
bU=aa
U:if bU&16!=0{goto V
}
W:m.G0=A+16
return
y:b1= *_i32(a,uint32(h)+68)
*_i32(a,uint32(l0))=b1
goto z
A:B= *_i32(a,uint32(h)+104)
b6= *(*int32)(unsafe.Add(a,_consts[53]))
if b6==0{goto X
}
Y:Fn10049(m)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
ca= *(*int32)(unsafe.Add(a,_consts[47]))
O=ca
goto B
X:b7=int32(*_u8(a,uint32(B)+4))
if b7&64==0{goto Z
}
aa: *(*int32)(unsafe.Add(a,_consts[53]))=B
goto Y
Z:b8= *_i32(a,uint32(B))
*_i32(a,uint32(B))=b8+1
goto aa
a:return
C:cb=int32(*(*uint8)(unsafe.Add(a,_consts[47])))
if cb&8==0{goto f
}
cc= *(*int32)(unsafe.Add(a,_consts[48]))
if cc==2{az=1
goto ab
}
az=0
ab:if az==0{goto f
}
cd=int32(*(*uint8)(unsafe.Add(a,_consts[54])))
if cd&1!=0{goto f
}
ce= *_i32(a,uint32(h)+104)
cf=Fn10170(m,0,ce)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
if cf!=0{goto f
}
ch=1
*(*uint8)(unsafe.Add(a,_consts[54]))=uint8(ch)
f:ci= *(*int32)(unsafe.Add(a,_consts[47]))
P=ci
goto D
E:cj=int32(*(*uint8)(unsafe.Add(a,_consts[55])))
if cj!=0{goto l
}
ck=int32(*(*uint8)(unsafe.Add(a,_consts[46])))
if ck&1!=0{goto l
}
aA=1
aB= *(*int32)(unsafe.Add(a,_consts[48]))
if aB==2{Q=aA
goto p
}
if aB!=1{goto ac
}
cl=int32(*(*uint8)(unsafe.Add(a,_consts[47])))
if cl&16!=0{Q=aA
goto p
}
ac:Q=0
p:if Q==0{goto ad
}
ae:co= *_i32(a,uint32(h)+104)
aC=co+20
cp=m.G0
c=cp-112
m.G0=c
*_i32(a,uint32(c)+108)=0
cq=int32(*(*uint8)(unsafe.Add(a,_consts[55])))
if cq!=0{goto m
}
aD= *(*int32)(unsafe.Add(a,_consts[56]))
cr=int32(*_u8(a,uint32(aD)))
if cr==0{goto m
}
cs=Fn9864(m,c+108,aD,aC)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
if cs<=0{goto m
}
R= *(*int32)(unsafe.Add(a,_consts[57]))
if R==0{goto af
}
cu=int32(*_u8(a,uint32(R)))
if cu!=0{goto ag
}
aE=0
ah:n=aE
ai:aF= *_i32(a,uint32(c)+108)
cv=Fn37997(m,n)
a=m.M
cw=int32(*_u8(a,uint32(cv+n-1)))
if cw==47{goto aj
}
*_i32(a,uint32(c)+72)=aF
*_i32(a,uint32(c)+68)=47
*_i32(a,uint32(c)+64)=n
cz=Fn9949(m,8607028,c- -64)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
S=cz
ak:cB=int32(*(*uint8)(unsafe.Add(a,_consts[58])))
if cB!=0{goto al
}
aG=9136329
am:cC=Fn9880(m,28084640,S,0,aG)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
if cC==0{goto an
}
cG=int32(*(*uint8)(unsafe.Add(a,_consts[58])))
if cG==1{goto ao
}
ap: *_i32(a,uint32(c)+32)=8438485
cI= *(*int32)(unsafe.Add(a,_consts[59]))
*_i32(a,uint32(c)+36)=cI
Fn9881(m,28084640,9824124,c+32)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
*_i32(a,uint32(c)+16)=aC
Fn9881(m,28084640,9836795,c+16)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
Fn9881(m,28084640,9843089,0)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
Fn9882(m,28084640)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
cN=int32(*(*uint8)(unsafe.Add(a,_consts[60])))
if cN==0{goto aq
}
ar:fc=Fn9959(m)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
cV=1
*(*uint8)(unsafe.Add(a,_consts[55]))=uint8(cV)
*(*int64)(unsafe.Add(a,_consts[61]))=fc
aI=128
aJ=0
o=Fn38022(m,20)
a=m.M
*_i32(a,uint32(o)+16)=aJ
*_i32(a,uint32(o)+8)=aJ
*_i32(a,uint32(o)+4)=3209
*_i32(a,uint32(o)+12)=aI
aK=Fn38022(m,512)
a=m.M
*_i32(a,uint32(o))=aK
aL=aI
T=aK
as:cW=Fn9921(m,7674)
a=m.M
*_i32(a,uint32(T))=cW
aM=aL-1
if aM!=0{aL=aM
T=T+4
goto as
}
*(*int32)(unsafe.Add(a,_consts[62]))=o
aN=128
aO=0
p=Fn38022(m,20)
a=m.M
*_i32(a,uint32(p)+16)=aO
*_i32(a,uint32(p)+8)=aO
*_i32(a,uint32(p)+4)=3209
*_i32(a,uint32(p)+12)=aN
aP=Fn38022(m,512)
a=m.M
*_i32(a,uint32(p))=aP
aQ=aN
U=aP
at:cX=Fn9921(m,7674)
a=m.M
*_i32(a,uint32(U))=cX
aR=aQ-1
if aR!=0{aQ=aR
U=U+4
goto at
}
*(*int32)(unsafe.Add(a,_consts[63]))=0
*(*int32)(unsafe.Add(a,_consts[64]))=1
*(*int32)(unsafe.Add(a,_consts[65]))=p
au:Fn38023(m,S)
a=m.M
cY= *_i32(a,uint32(c)+108)
Fn38023(m,cY)
a=m.M
m:m.G0=c+112
l:cZ= *(*int32)(unsafe.Add(a,_consts[47]))
aS=cZ
goto F
ad:cm=Fn9906(m,16,0)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
if cm==0{goto l
}
goto ae
af:n=0
goto ai
ag:aE=R
goto ah
aj: *_i32(a,uint32(c)+52)=aF
*_i32(a,uint32(c)+48)=n
cx=Fn9949(m,8606821,c+48)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
S=cx
goto ak
al:aG=9140360
goto am
an:cE= *_i32(a,uint32(c)+108)
Fn9928(m,4,n,cE)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
goto au
ao:Fn9881(m,28084640,9791113,0)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
goto ap
aq: *_i64(a,uint32(c)+96)=0
cO= *(*int32)(unsafe.Add(a,_consts[66]))
*_i32(a,uint32(c))=cO
aH=Fn9949(m,8627051,c)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
*_i32(a,uint32(c)+88)=aH
cQ=Fn37997(m,aH)
a=m.M
*_i32(a,uint32(c)+92)=cQ
cR=Fn11073(m,0,c+88)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
cT= *_i32(a,uint32(c)+88)
Fn38023(m,cT)
a=m.M
goto ar
H:c1=Fn9906(m,32,0)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
if c1==0{goto d
}
goto I
J: *(*int32)(unsafe.Add(a,_consts[50]))=0
Fn11839(m,9195895,4)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
Fn11839(m,9182097,5)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
Fn11839(m,9304530,7)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
Fn11839(m,9230287,7)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
Fn11839(m,9178821,4)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
Fn10049(m)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
goto K
L:Fn10134(m,b)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
ds= *(*int32)(unsafe.Add(a,_consts[47]))
aY=ds
goto M
N:dt=int32(*_u8(a,uint32(b)+58))
if dt!=0{goto n
}
aZ= *(*int32)(unsafe.Add(a,_consts[67]))
if aZ==0{goto n
}
du= *(*int32)(unsafe.Add(a,_consts[68]))
a0= *_i32(a,uint32(du)+20)
if a0==0{goto n
}
m.T0[a0].(func(*base.Module,int32,int32))(m,aZ,b)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
n:goto O
P:dy= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(b)+44)=dy
goto Q
R:W=0
dz=m.G0
e=dz-1056
m.G0=e
dA=int32(*_u8(a,uint32(b)+56))
if dA!=0{F=W
goto o
}
dB=int32(*(*uint8)(unsafe.Add(a,_consts[69])))
if dB&1==0{F=W
goto o
}
dC=int32(*(*uint8)(unsafe.Add(a,_consts[70])))
if dC&1==0{F=W
goto o
}
D= *_i32(a,uint32(h)+104)
dD=int32(*_u8(a,uint32(D)+4))
if dD&64==0{goto av
}
aw: *_i32(a,uint32(b- -64))=D
Fn10026(m,e+1032,h)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
dG= *_i32(a,uint32(e)+1048)
switch dG-1{case 0:goto ax
default:case 2:goto ay
}
q:dI=63
*_u8(a,uint32(e))=uint8(dI)
u=1
g:a8=0
*_u8(a,uint32(u+e))=uint8(a8)
dJ=Fn37997(m,e)
a=m.M
Y=dJ+1
Z=Fn38022(m,Y)
a=m.M
if Z==a8{goto r
}
if Y==0{goto r
}
base.MemoryCopy(m,Z,e,Y)
r: *_i32(a,uint32(b+60))=Z
Fn10023(m,h)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
q= *_i32(a,uint32(e)+1032)
if q==0{goto h
}
a9= *_i32(a,uint32(q)+4)
if a9&64!=0{goto h
}
dL= *_i32(a,uint32(q))
ba=dL-1
*_i32(a,uint32(q))=ba
if ba!=0{goto h
}
if a9&128!=0{goto az
}
Fn11415(m,q)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
h:r= *_i32(a,uint32(e)+1036)
if r==0{goto i
}
bb= *_i32(a,uint32(r)+4)
if bb&64!=0{goto i
}
dN= *_i32(a,uint32(r))
bc=dN-1
*_i32(a,uint32(r))=bc
if bc!=0{goto i
}
if bb&128!=0{goto aA
}
Fn11415(m,r)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
i:s= *_i32(a,uint32(e)+1040)
if s==0{goto j
}
bd= *_i32(a,uint32(s)+4)
if bd&64!=0{goto j
}
dP= *_i32(a,uint32(s))
be=dP-1
*_i32(a,uint32(s))=be
if be!=0{goto j
}
if bd&128!=0{goto aB
}
Fn11415(m,s)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
j:F=1
o:m.G0=e+1056
*_u8(a,uint32(b)+59)=uint8(base.B2i32(F!=0))
dR= *(*int32)(unsafe.Add(a,_consts[47]))
aa=dR
goto S
av:dE= *_i32(a,uint32(D))
*_i32(a,uint32(D))=dE+1
goto aw
ay:a3= *_i32(a,uint32(e)+1040)
X= *_i32(a,uint32(a3)+16)
a4= *_i32(a,uint32(e)+1032)
E= *_i32(a,uint32(a4)+16)
a5=X+E
if uint32(a5-1022)<4294966271{goto q
}
if E!=0{goto aC
}
aD:a6=a5+2
a7=E+e
dH=15917
*_u16(a,uint32(a7))=uint16(dH)
if X==0{u=a6
goto g
}
base.MemoryCopy(m,a7+2,a3+20,X)
u=a6
goto g
ax:a2= *_i32(a,uint32(e)+1040)
t= *_i32(a,uint32(a2)+16)
if uint32(t-1024)<4294966271{goto q
}
if t==0{u=t
goto g
}
base.MemoryCopy(m,e,a2+20,t)
u=t
goto g
aC:base.MemoryCopy(m,e,a4+20,E)
goto aD
az:Fn38023(m,q)
a=m.M
goto h
aA:Fn38023(m,r)
a=m.M
goto i
aB:Fn38023(m,s)
a=m.M
goto j
T:dS= *_i32(a,uint32(b)+16)
if dS==16{goto aE
}
aF:Fn10057(m,b,68,0)
a=m.M
eU=m.ExcPending
if eU!=0{goto a
}
eV= *(*int32)(unsafe.Add(a,_consts[47]))
bU=eV
goto U
aE:dT=m.G0
l=dT-16
m.G0=l
dU=int32(*(*uint8)(unsafe.Add(a,_consts[71])))
if dU!=1{goto s
}
dV= *(*int32)(unsafe.Add(a,_consts[72]))
bf= *_i32(a,uint32(dV)+40)
if bf==0{goto s
}
dW=m.T0[bf].(func(*base.Module,int32,int32)int32)(m,28082012,b)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
f= *_i32(a,uint32(b)+148)
*_i32(a,uint32(l))=dW
ab=Fn9949(m,9095093,l)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
j=Fn37997(m,ab)
a=m.M
g=Fn11462(m,(j+28)&-8)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
*_i32(a,uint32(g)+16)=j
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
k=g+20
if j!=0{goto aG
}
aH:bg=0
*_u8(a,uint32(j+k))=uint8(bg)
G= *(*int32)(unsafe.Add(a,_consts[73]))
if k!=0{goto aI
}
d4= *_i32(a,uint32(G))
d5= *_i32(a,uint32(G)+12)
d6=base.I32_rem_u_s(int32(-1237862857),d5)
ad=0
H=bg
bl=d4+d6<<2
aJ:ae=0
d7= *_i32(a,uint32(bl))
bm= *_i32(a,uint32(d7))
if bm==ae{ag=ae
goto t
}
af=bm
aK:v= *_i32(a,uint32(af))
bn= *_i32(a,uint32(v)+12)
if k==0{goto aL
}
if bn==1{goto b
}
d9= *_i32(a,uint32(v)+8)
if ad!=d9{goto b
}
ea=int32(*_u8(a,uint32(H)))
bo= *_i32(a,uint32(v)+4)
eb=int32(*_u8(a,uint32(bo)))
if ea!=eb{goto b
}
ec=Fn37983(m,H,bo,ad)
a=m.M
if ec!=0{goto b
}
aM:ed= *_i32(a,uint32(v))
*_i32(a,uint32(l+12))=ed
ag=1
t:if ag==0{goto aN
}
aO:d= *_i32(a,uint32(l)+12)
ei=m.G0
ej=m.G4
if ei-ej<65536{goto aP
}
ek=m.G0
m.G0=ek-32
w=Fn38022(m,16)
a=m.M
bq= *_i32(a,uint32(f)+108)
*_i32(a,uint32(w))=bq
ah= *_i32(a,uint32(f)+112)
*_i32(a,uint32(w)+4)=ah
*_i32(a,uint32(w)+8)=ah-bq
br=Fn9934(m,ah+1)
a=m.M
bs= *_i32(a,uint32(f)+64)
if bs!=0{goto aQ
}
aR: *_i32(a,uint32(w)+12)=br
bx= *_i32(a,uint32(d))
ak= *_i32(a,uint32(d)+4)
if uint32(bx)<uint32(ak){goto aS
}
if ak!=0{goto aT
}
al=16
aU: *_i32(a,uint32(d)+4)=al
eq= *_i32(a,uint32(d)+8)
by=Fn38025(m,eq,al<<2)
a=m.M
*_i32(a,uint32(d)+8)=by
er= *_i32(a,uint32(d))
am=er
bz=by
aV: *_i32(a,uint32(d))=am+1
*_i32(a,uint32(bz+am<<2))=w
es= *_i32(a,uint32(f)+120)
if es!=0{goto aW
}
aX:ew=m.G0
m.G0=ew+32
ex=m.G0
ey=m.G4
if ex-ey<65536{goto aY
}
ez=m.G0
m.G0=ez-32
x=Fn38022(m,16)
a=m.M
bD= *_i32(a,uint32(f)+108)
*_i32(a,uint32(x))=bD
ao= *_i32(a,uint32(f)+112)
*_i32(a,uint32(x)+4)=ao
*_i32(a,uint32(x)+8)=ao-bD
bE=Fn9934(m,ao+1)
a=m.M
bF= *_i32(a,uint32(f)+64)
if bF!=0{goto aZ
}
a0: *_i32(a,uint32(x)+12)=bE
bK= *_i32(a,uint32(d))
ar= *_i32(a,uint32(d)+4)
if uint32(bK)<uint32(ar){goto a1
}
if ar!=0{goto a2
}
as=16
a3: *_i32(a,uint32(d)+4)=as
eF= *_i32(a,uint32(d)+8)
bL=Fn38025(m,eF,as<<2)
a=m.M
*_i32(a,uint32(d)+8)=bL
eG= *_i32(a,uint32(d))
at=eG
bM=bL
a4: *_i32(a,uint32(d))=at+1
*_i32(a,uint32(bM+at<<2))=x
eH= *_i32(a,uint32(f)+120)
if eH!=0{goto a5
}
a6:eL=m.G0
m.G0=eL+32
eM=int32(*(*uint8)(unsafe.Add(a,_consts[71])))
if eM==0{goto a7
}
eO= *(*int32)(unsafe.Add(a,_consts[72]))
eP= *_i32(a,uint32(eO)+20)
eQ=m.T0[eP].(func(*base.Module,int32,int32)int32)(m,28082012,g)
a=m.M
eR=m.ExcPending
if eR!=0{goto a
}
bS= *_i32(a,uint32(g)+4)
if bS&64!=0{goto c
}
eS= *_i32(a,uint32(g))
bT=eS-1
*_i32(a,uint32(g))=bT
if bT!=0{goto c
}
if bS&128==0{goto u
}
Fn38023(m,g)
a=m.M
c:Fn38023(m,ab)
a=m.M
s:m.G0=l+16
goto aF
aG:base.MemoryCopy(m,k,ab,j)
goto aH
aI:if j==0{goto a8
}
bh=5381
ac=k
a9:d0=int32(*_i8(a,uint32(ac)))
bi=d0^bh*33
bj=ac+1
if uint32(bj)<uint32(k+j){bh=bi
ac=bj
goto a9
}
bk=bi
ba:d1= *_i32(a,uint32(G))
d2= *_i32(a,uint32(G)+12)
d3=base.I32_rem_u_s(bk,d2)
ad=j
H=k
bl=d1+d3<<2
goto aJ
a8:bk=5381
goto ba
bb:ag=ae
goto t
b:bp= *_i32(a,uint32(af)+8)
if bp!=0{af=bp
goto aK
}
goto bb
aL:if bn==0{goto b
}
d8= *_i32(a,uint32(v)+4)
if d8==H{goto aM
}
goto b
aN:I=Fn38022(m,12)
a=m.M
*_i32(a,uint32(I)+8)=0
*_i64(a,uint32(I))=0
*_i32(a,uint32(l)+12)=I
ee= *(*int32)(unsafe.Add(a,_consts[73]))
ef= *_i32(a,uint32(g)+16)
eg=Fn9887(m,ee,k,ef,I)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
goto aO
aP:base.Wasm_trap_unreachable()
for{}
aQ:ai=20
bt=0
bu=bs
bc:el= *_i32(a,uint32(f)+68)
bv=el+ai
em=int32(*_u8(a,uint32(bv+4)))
if em==101{goto bd
}
aj=bu
be:bw=bt+1
if uint32(bw)<uint32(aj){ai=ai+28
bt=bw
bu=aj
goto bc
}
goto aR
bd:en= *_i32(a,uint32(bv))
Fn9936(m,br,en)
a=m.M
eo= *_i32(a,uint32(f)+64)
aj=eo
goto be
aS:ep= *_i32(a,uint32(d)+8)
am=bx
bz=ep
goto aV
aT:al=ak<<1
goto aU
aW:bA=0
an=bA
bB=bA
bf:et= *_i32(a,uint32(f)+128)
eu= *_i32(a,uint32(et+an))
Fn10059(m,d,eu)
a=m.M
bC=bB+1
ev= *_i32(a,uint32(f)+120)
if uint32(bC)<uint32(ev){an=an+4
bB=bC
goto bf
}
goto aX
aY:base.Wasm_trap_unreachable()
for{}
aZ:ap=20
bG=0
bH=bF
bg:eA= *_i32(a,uint32(f)+68)
bI=eA+ap
eB=int32(*_u8(a,uint32(bI+4)))
if eB==101{goto bh
}
aq=bH
bi:bJ=bG+1
if uint32(bJ)<uint32(aq){ap=ap+28
bG=bJ
bH=aq
goto bg
}
goto a0
bh:eC= *_i32(a,uint32(bI))
Fn9936(m,bE,eC)
a=m.M
eD= *_i32(a,uint32(f)+64)
aq=eD
goto bi
a1:eE= *_i32(a,uint32(d)+8)
at=bK
bM=eE
goto a4
a2:as=ar<<1
goto a3
a5:bN=0
au=bN
bO=bN
bj:eI= *_i32(a,uint32(f)+128)
eJ= *_i32(a,uint32(eI+au))
Fn10059(m,d,eJ)
a=m.M
bP=bO+1
eK= *_i32(a,uint32(f)+120)
if uint32(bP)<uint32(eK){au=au+4
bO=bP
goto bj
}
goto a6
u:Fn11415(m,g)
a=m.M
eT=m.ExcPending
if eT!=0{goto a
}
goto c
a7:bQ= *_i32(a,uint32(g)+4)
if bQ&64!=0{goto c
}
eN= *_i32(a,uint32(g))
bR=eN-1
*_i32(a,uint32(g))=bR
if bR!=0{goto c
}
if bQ&128==0{goto u
}
Fn38023(m,g)
a=m.M
goto c
V:eW=int32(*(*uint8)(unsafe.Add(a,_consts[55])))
if eW==1{goto bk
}
bl:goto W
bk:eX=m.G0
i=eX-32
m.G0=i
fe= *_i64(a,uint32(b)+16)
*_i64(a,uint32(i)+24)=fe
ff= *_i64(a,uint32(b)+8)
*_i64(a,uint32(i)+16)=ff
fg= *_i64(a,uint32(b))
*_i64(a,uint32(i)+8)=fg
J=Fn9973(m,i+8,0)
a=m.M
eY=m.ExcPending
if eY!=0{goto a
}
eZ= *_i32(a,uint32(b)+16)
if uint32(eZ-17)<=3{goto bm
}
if h!=0{goto bn
}
bV=b+68
bo:bW= *_i32(a,uint32(bV))
*_i32(a,uint32(b)+136)=bW
if bW!=0{K=J
goto bp
}
bX=J
bq: *_i32(a,uint32(b)+136)=1
K=bX
bp:if h==0{goto v
}
L= *_i32(a,uint32(h)+104)
if L==0{goto v
}
e4=int32(*_u8(a,uint32(L)+4))
if e4&64==0{N=L
goto w
}
aw=L
x: *_i32(a,uint32(b)+140)=aw
y=Fn37997(m,K)
a=m.M
z=Fn11462(m,(y+28)&-8)
a=m.M
e7=m.ExcPending
if e7!=0{goto a
}
*_i32(a,uint32(z)+16)=y
*_i64(a,uint32(z)+8)=0
*_i64(a,uint32(z))=94489280513
bY=z+20
if y!=0{goto br
}
bs: *_i32(a,uint32(b)+144)=z
e8=0
*_u8(a,uint32(y+bY))=uint8(e8)
Fn38023(m,K)
a=m.M
m.G0=i+32
*_i64(a,uint32(b)+104)=0
fh=Fn9959(m)
a=m.M
e9=m.ExcPending
if e9!=0{goto a
}
*_i32(a,uint32(b)+120)=0
*_i64(a,uint32(b)+112)=fh
fa= *(*int32)(unsafe.Add(a,_consts[74]))
fb= *_i32(a,uint32(fa+8))
*_i32(a,uint32(b)+124)=fb
goto bl
bm:e0= *_i32(a,uint32(b)+12)
*_i32(a,uint32(i))=J
*_i32(a,uint32(i)+4)=e0+20
e1=Fn9949(m,8609520,i)
a=m.M
e2=m.ExcPending
if e2!=0{goto a
}
Fn38023(m,J)
a=m.M
bX=e1
goto bq
bn:e3= *_i32(a,uint32(b)+148)
bV=e3+108
goto bo
w:e6= *_i32(a,uint32(N))
*_i32(a,uint32(N))=e6+1
aw=N
goto x
v:av= *_i32(a,uint32(b)+72)
e5=int32(*_u8(a,uint32(av)+4))
if e5&64!=0{aw=av
goto x
}
N=av
goto w
br:base.MemoryCopy(m,bY,K,y)
goto bs
}
func Fn11985(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var bD,d9,b,bE,ab,ea,i,w,bF,g,eb,bG,bH,bI,ec,c int32
var ac,ed,ad,ee,ae,ef,eg,eh,af,bJ,ei,ag,bK,bL,bM,bN int32
var ah,ej,x,bO,y,ek,el,em,bP,en,bQ,bR,bS,z,eo,ep int32
var eq,er,bT,es,et,eu,j,ai,ev,bU,aj,bV,A,B,bW,ew int32
var ex,bX,ak,bY,al,k,ey,ez,am,bZ,an,eA,ao,eB,eC,b0 int32
var eD,ap,b1,b2,b3,eE,l,aq,eF,b4,ar,b5,C,D,b6,eG int32
var eH,b7,as,b8,at,n,eI,eJ,b9,E,au,ca,av,eK,aw,eL int32
var eM,cb,eN,ax,cc,cd,ce,cf,F,eO,eP,eQ,eR,cg,eS,ay int32
var eT,az,eU,aA,eV,eW,ch,aB,eX,aC,aD,ci,o,eY,eZ,e0 int32
var cj,e1,ck,cl,cm,aE,e2,e3,e4,cn,e5,co,cp,cq,e6,e7 int32
var e8,aF,cr,aG,e9,aH,fa,fb,cs,fc,aI,ct,cu,aJ,aK,aL int32
var fd,d,aM,fe,cv,aN,cw,G,H,cx,ff,fg,cy,aO,cz,aP int32
var p,fh,fi,aQ,cA,aR,fj,aS,fk,fl,cB,fm,aT,cC,cD,cE int32
var fn,fo,cF,I,aU,cG,aV,fp,aW,fq,fr,cH,fs,cI,cJ,cK int32
var ft,cL,cM,fu,e,aX,fv,cN,aY,cO,J,K,cP,fw,fx,cQ int32
var aZ,cR,a0,q,fy,fz,fA,fB,a1,cS,a2,fC,a3,fD,fE,cT int32
var fF,a4,cU,cV,cW,fG,cX,L,a5,cY,a6,fH,a7,fI,fJ,cZ int32
var fK,c0,c1,c2,c3,fL,c4,c5,fM,f,a8,fN,c6,a9,c7,N int32
var O,c8,fO,fP,c9,ba,da,bb,r,fQ,fR,fS,fT,bc,db,bd int32
var fU,be,fV,fW,dc,fX,bf,P,dd,de,fY,df,Q,bg,dg,bh int32
var fZ,bi,f0,f1,dh,f2,bj,di,dj,dk,dl,bk,f3,bl,bm,bn int32
var f4,bo,f5,f6,f7,bp,dm,f8,f9,ga,s,bq,gb,dn,br,do int32
var R,S,dp,gc,gd,dq,bs,dr,bt,T,ge,bu,ds,bv,gf,bw int32
var gg,gh,dt,gi,du,dv,dw,gj,gk,U,dx,h,gl,bx,gm,by int32
var gn,gp,gq,dy,t,gr,dz,dA,dB,dC,dD,bz,gs,V,u,gt int32
var gu,gv,dE,gw,dF,dG,dH,W,gx,gy,gz,dI,gA,dJ,dK,dL int32
var gB,gC,dM,gD,dN,dO,gE,dP,gF,dQ int32
var dR,gG,dS,X,dT,dU,dV,gH,gI,gJ,dW,dX,gK,gL,v,Y int64
var dY,dZ,Z,d0,d1,gM,gN,gO,d2,gP,gQ,bA,gR,gS,d3,gT int64
var gU,bB,gV,gW,d4,gX,gY,bC,gZ,g0,d5,g1,d6,aa,d7,d8 int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=ef,el,ep,eB,eL,eP,eZ,e3,fa,fk,fq,fD,fI,fV,f0,f5
_,_,_,_,_,_,_=gg,gn,gu,gy,gP,gT,gX
bD=0
dR=0
d9=m.G0
b=d9-80
m.G0=b
*_i64(a,uint32(b)+40)=dR
bE= *_i32(a,uint32(l0)+20)
if bE!=0{goto x
}
d6=dR
y:h= *_i32(a,uint32(b)+40)
if l1!=0{goto z
}
if h==0{goto A
}
gD= *_i32(a,uint32(h)+16)
dN=h
dO=gD
B:gE=0
*_u8(a,uint32(dN+dO)+20)=uint8(gE)
dP= *_i32(a,uint32(b)+40)
if dP!=0{dQ=dP
goto C
}
A:gF= *(*int32)(unsafe.Add(a,_consts[31]))
dQ=gF
C:m.G0=b+80
return dQ
x:ab=b+79
ea= *_i32(a,uint32(l0)+16)
i=bD
w=bD
bF=bE
g=ea
D:eb=int32(*_u8(a,uint32(l0)+8))
if eb&4!=0{goto E
}
gG= *_i64(a,uint32(g)+16)
dS=gG
bG=w
bH=g+32
F:bI=int32(*_u8(a,uint32(g)+8))
if bI!=7{goto G
}
c= *_i32(a,uint32(g))
ac= *_i32(a,uint32(b)+40)
if ac!=0{goto H
}
ae=1
I:ef=Fn13743(m,b+40,ae,0)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
eh= *_i32(a,uint32(b)+40)
af=ae
bJ=eh
J:ei=35
*_u8(a,uint32(af+bJ+19))=uint8(ei)
ag= *_i32(a,uint32(b)+40)
*_i32(a,uint32(ag)+16)=af
bK=0
*_u8(a,uint32(b)+79)=uint8(bK)
bL=bK
bM=ab
X=base.I64_extend_i32_u(i)
K:bN=1
ah=bM-bN
dT=10
dU=base.I64_div_u_s(X,dT)
ej=base.I32_wrap_i64(X-dU*dT)|48
*_u8(a,uint32(ah))=uint8(ej)
x=bL+bN
if 9<uint64(X){bL=x
bM=ah
X=dU
goto K
}
bO= *_i32(a,uint32(ag)+16)
y=bO+x
ek= *_i32(a,uint32(b)+44)
if uint32(ek)<=uint32(y){goto L
}
bQ=ag
bR=bO
M:if x!=0{goto N
}
O:bS= *_i32(a,uint32(b)+40)
*_i32(a,uint32(bS)+16)=y
z=y+1
eo= *_i32(a,uint32(b)+44)
if uint32(eo)<=uint32(z){goto P
}
bT=bS
Q:es=32
*_u8(a,uint32(bT+z+19))=uint8(es)
et= *_i32(a,uint32(b)+40)
*_i32(a,uint32(et)+16)=z
eu= *(*int32)(unsafe.Add(a,_consts[32]))
j= *_i32(a,uint32(eu))
ai= *_i32(a,uint32(c)+16)
ev= *_i32(a,uint32(c)+12)
dV= *_i64(a,uint32(j)+8)
bU= *_i32(a,uint32(ai+(ev|base.I32_wrap_i64(dV))<<2))
if bU== -1{goto R
}
aj=bU+ai
bV= *_i32(a,uint32(aj)+24)
if bV==j{al=aj
goto h
}
A=aj
B=bV
S:gH= *_i64(a,uint32(A)+16)
if gH!=dV{goto b
}
if B==0{goto b
}
bW= *_i32(a,uint32(B)+16)
ew= *_i32(a,uint32(j)+16)
if bW!=ew{goto b
}
ex=Fn37983(m,B+20,j+20,bW)
a=m.M
if ex==0{al=A
goto h
}
b:bX= *_i32(a,uint32(A)+12)
if bX== -1{goto T
}
ak=bX+ai
bY= *_i32(a,uint32(ak)+24)
if bY!=j{A=ak
B=bY
goto S
}
al=ak
h:k=al
i:if k!=0{goto U
}
aF= *_i32(a,uint32(b)+40)
if aF==0{goto V
}
cr= *_i32(a,uint32(aF)+16)
aG=cr+21
e9= *_i32(a,uint32(b)+44)
if uint32(aG)<uint32(e9){aI=aF
ct=aG
cu=cr
goto W
}
aH=aG
X:fa=Fn13743(m,b+40,aH,0)
a=m.M
fb=m.ExcPending
if fb!=0{goto a
}
cs= *_i32(a,uint32(b)+40)
fc= *_i32(a,uint32(cs)+16)
aI=cs
ct=aH
cu=fc
W:aJ=aI+cu
gM= *(*int64)(unsafe.Add(a,_consts[75]))
*_i64(a,uint32(aJ)+33)=gM
gN= *(*int64)(unsafe.Add(a,_consts[76]))
*_i64(a,uint32(aJ)+28)=gN
gO= *(*int64)(unsafe.Add(a,_consts[77]))
*_i64(a,uint32(aJ)+20)=gO
aK=aI
aL=ct
j: *_i32(a,uint32(aK)+16)=aL
fd= *(*int32)(unsafe.Add(a,_consts[32]))
d= *_i32(a,uint32(fd)+12)
d2= *_i64(a,uint32(d)+8)
if d2==0{goto Y
}
bA=d2
Z:aM= *_i32(a,uint32(c)+16)
fe= *_i32(a,uint32(c)+12)
cv= *_i32(a,uint32(aM+(fe|base.I32_wrap_i64(bA))<<2))
if cv== -1{goto aa
}
aN=cv+aM
cw= *_i32(a,uint32(aN)+24)
if cw==d{aP=aN
goto k
}
G=aN
H=cw
ab:gR= *_i64(a,uint32(G)+16)
if gR!=bA{goto c
}
if H==0{goto c
}
cx= *_i32(a,uint32(H)+16)
ff= *_i32(a,uint32(d)+16)
if cx!=ff{goto c
}
fg=Fn37983(m,H+20,d+20,cx)
a=m.M
if fg==0{aP=G
goto k
}
c:cy= *_i32(a,uint32(G)+12)
if cy== -1{goto ac
}
aO=cy+aM
cz= *_i32(a,uint32(aO)+24)
if cz!=d{G=aO
H=cz
goto ab
}
aP=aO
k:p=aP
l:if p!=0{goto ad
}
ae:fu= *(*int32)(unsafe.Add(a,_consts[32]))
e= *_i32(a,uint32(fu)+20)
d3= *_i64(a,uint32(e)+8)
if d3==0{goto af
}
bB=d3
ag:aX= *_i32(a,uint32(c)+16)
fv= *_i32(a,uint32(c)+12)
cN= *_i32(a,uint32(aX+(fv|base.I32_wrap_i64(bB))<<2))
if cN== -1{goto ah
}
aY=cN+aX
cO= *_i32(a,uint32(aY)+24)
if cO==e{a0=aY
goto m
}
J=aY
K=cO
ai:gV= *_i64(a,uint32(J)+16)
if gV!=bB{goto d
}
if K==0{goto d
}
cP= *_i32(a,uint32(K)+16)
fw= *_i32(a,uint32(e)+16)
if cP!=fw{goto d
}
fx=Fn37983(m,K+20,e+20,cP)
a=m.M
if fx==0{a0=J
goto m
}
d:cQ= *_i32(a,uint32(J)+12)
if cQ== -1{goto aj
}
aZ=cQ+aX
cR= *_i32(a,uint32(aZ)+24)
if cR!=e{J=aZ
K=cR
goto ai
}
a0=aZ
m:q=a0
n:if q!=0{goto ak
}
al:fM= *(*int32)(unsafe.Add(a,_consts[32]))
f= *_i32(a,uint32(fM)+8)
d4= *_i64(a,uint32(f)+8)
if d4==0{goto am
}
bC=d4
an:a8= *_i32(a,uint32(c)+16)
fN= *_i32(a,uint32(c)+12)
c6= *_i32(a,uint32(a8+(fN|base.I32_wrap_i64(bC))<<2))
if c6== -1{goto ao
}
a9=c6+a8
c7= *_i32(a,uint32(a9)+24)
if c7==f{bb=a9
goto o
}
N=a9
O=c7
ap:gZ= *_i64(a,uint32(N)+16)
if gZ!=bC{goto e
}
if O==0{goto e
}
c8= *_i32(a,uint32(O)+16)
fO= *_i32(a,uint32(f)+16)
if c8!=fO{goto e
}
fP=Fn37983(m,O+20,f+20,c8)
a=m.M
if fP==0{bb=N
goto o
}
e:c9= *_i32(a,uint32(N)+12)
if c9== -1{goto aq
}
ba=c9+a8
da= *_i32(a,uint32(ba)+24)
if da!=f{N=ba
O=da
goto ap
}
bb=ba
o:r=bb
p:if r!=0{goto ar
}
bk= *_i32(a,uint32(b)+40)
if bk==0{goto as
}
f3= *_i32(a,uint32(bk)+16)
bl=f3
bm=bk
q:bn=bl+1
f4= *_i32(a,uint32(b)+44)
if uint32(bn)<uint32(f4){bp=bn
dm=bm
goto at
}
bo=bn
au:f5=Fn13743(m,b+40,bo,0)
a=m.M
f6=m.ExcPending
if f6!=0{goto a
}
f7= *_i32(a,uint32(b)+40)
bp=bo
dm=f7
at:f8=40
*_u8(a,uint32(bp+dm+19))=uint8(f8)
f9= *_i32(a,uint32(b)+40)
*_i32(a,uint32(f9)+16)=bp
ga= *(*int32)(unsafe.Add(a,_consts[32]))
s= *_i32(a,uint32(ga)+32)
bq= *_i32(a,uint32(c)+16)
gb= *_i32(a,uint32(c)+12)
d5= *_i64(a,uint32(s)+8)
dn= *_i32(a,uint32(bq+(gb|base.I32_wrap_i64(d5))<<2))
if dn== -1{goto av
}
br=dn+bq
do= *_i32(a,uint32(br)+24)
if do==s{bt=br
goto r
}
R=br
S=do
aw:g1= *_i64(a,uint32(R)+16)
if g1!=d5{goto f
}
if S==0{goto f
}
dp= *_i32(a,uint32(S)+16)
gc= *_i32(a,uint32(s)+16)
if dp!=gc{goto f
}
gd=Fn37983(m,S+20,s+20,dp)
a=m.M
if gd==0{bt=R
goto r
}
f:dq= *_i32(a,uint32(R)+12)
if dq== -1{goto ax
}
bs=dq+bq
dr= *_i32(a,uint32(bs)+24)
if dr!=s{R=bs
S=dr
goto aw
}
bt=bs
r:T=bt
s:if T!=0{goto ay
}
az:bu= *_i32(a,uint32(b)+40)
if bu==0{goto aA
}
ds= *_i32(a,uint32(bu)+16)
bv=ds+2
gf= *_i32(a,uint32(b)+44)
if uint32(bv)<uint32(gf){du=bu
dv=bv
dw=ds
goto aB
}
bw=bv
aC:gg=Fn13743(m,b+40,bw,0)
a=m.M
gh=m.ExcPending
if gh!=0{goto a
}
dt= *_i32(a,uint32(b)+40)
gi= *_i32(a,uint32(dt)+16)
du=dt
dv=bw
dw=gi
aB:gj=2601
*_u16(a,uint32(du+dw)+20)=uint16(gj)
gk= *_i32(a,uint32(b)+40)
*_i32(a,uint32(gk)+16)=dv
U=i+1
t:dx=bF-1
if dx!=0{i=U
w=bG
bF=dx
g=bH
goto D
}
d6=base.I64_extend_i32_u(U)
goto y
E:dS=base.I64_extend_i32_u(w)
bG=w+1
bH=g+16
goto F
G:if bI==0{U=i
goto t
}
*_i64(a,uint32(b))=dS
Fn13870(m,2,8442177,b)
a=m.M
ec=m.ExcPending
if ec==0{U=i
goto t
}
a:return 0
H:ed= *_i32(a,uint32(ac)+16)
ad=ed+1
ee= *_i32(a,uint32(b)+44)
if uint32(ad)<uint32(ee){af=ad
bJ=ac
goto J
}
ae=ad
goto I
L:el=Fn13743(m,b+40,y,0)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
bP= *_i32(a,uint32(b)+40)
en= *_i32(a,uint32(bP)+16)
bQ=bP
bR=en
goto M
N:base.MemoryCopy(m,bQ+bR+20,ah,x)
goto O
P:ep=Fn13743(m,b+40,z,0)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
er= *_i32(a,uint32(b)+40)
bT=er
goto Q
R:k=0
goto i
T:k=0
goto i
U:ey=int32(*_u8(a,uint32(k)+8))
if ey!=6{goto aD
}
dW=0
eE= *(*int32)(unsafe.Add(a,_consts[32]))
l= *_i32(a,uint32(eE)+4)
aq= *_i32(a,uint32(c)+16)
eF= *_i32(a,uint32(c)+12)
dX= *_i64(a,uint32(l)+8)
b4= *_i32(a,uint32(aq+(eF|base.I32_wrap_i64(dX))<<2))
if b4== -1{goto aE
}
ar=b4+aq
b5= *_i32(a,uint32(ar)+24)
if b5==l{at=ar
goto u
}
C=ar
D=b5
aF:gK= *_i64(a,uint32(C)+16)
if gK!=dX{goto g
}
if D==0{goto g
}
b6= *_i32(a,uint32(D)+16)
eG= *_i32(a,uint32(l)+16)
if b6!=eG{goto g
}
eH=Fn37983(m,D+20,l+20,b6)
a=m.M
if eH==0{at=C
goto u
}
g:b7= *_i32(a,uint32(C)+12)
if b7== -1{goto aG
}
as=b7+aq
b8= *_i32(a,uint32(as)+24)
if b8!=l{C=as
D=b8
goto aF
}
at=as
u:n=at
v:if n==0{v=dW
goto w
}
eI=int32(*_u8(a,uint32(n)+8))
if eI==4{goto aH
}
Fn13870(m,2,8481932,0)
a=m.M
eJ=m.ExcPending
if eJ!=0{goto a
}
v=dW
w:b9= *_i32(a,uint32(k))
E= *_i32(a,uint32(b9)+16)
au= *_i32(a,uint32(b)+40)
if au!=0{goto aI
}
aw=E
aJ:eL=Fn13743(m,b+40,aw,0)
a=m.M
eM=m.ExcPending
if eM!=0{goto a
}
cb= *_i32(a,uint32(b)+40)
eN= *_i32(a,uint32(cb)+16)
ax=aw
cc=cb
cd=eN
aK:if E!=0{goto aL
}
aM:cf= *_i32(a,uint32(b)+40)
*_i32(a,uint32(cf)+16)=ax
F=ax+1
eO= *_i32(a,uint32(b)+44)
if uint32(eO)<=uint32(F){goto aN
}
cg=cf
aO:eS=40
*_u8(a,uint32(cg+F+19))=uint8(eS)
ay= *_i32(a,uint32(b)+40)
*_i32(a,uint32(ay)+16)=F
if v<0{goto aP
}
eW=0
*_u8(a,uint32(b)+79)=uint8(eW)
ch=ab
Z=v
aQ:aB=ch-1
d0=10
d1=base.I64_div_u_s(Z,d0)
eX=base.I32_wrap_i64(Z-d1*d0)|48
*_u8(a,uint32(aB))=uint8(eX)
if 9<uint64(Z){ch=aB
Z=d1
goto aQ
}
aC=aB
aR:aD=ab-aC
ci= *_i32(a,uint32(ay)+16)
o=aD+ci
eY= *_i32(a,uint32(b)+44)
if uint32(eY)<=uint32(o){goto aS
}
ck=ay
cl=ci
aT:if aD!=0{goto aU
}
aV:cm= *_i32(a,uint32(b)+40)
*_i32(a,uint32(cm)+16)=o
aE=o+3
e2= *_i32(a,uint32(b)+44)
if uint32(e2)<=uint32(aE){goto aW
}
co=cm
cp=o
aX:cq=co+cp
e6=int32(*(*uint8)(unsafe.Add(a,_consts[78])))
*_u8(a,uint32(cq)+22)=uint8(e6)
e7=int32(*(*uint16)(unsafe.Add(a,_consts[79])))
*_u16(a,uint32(cq)+20)=uint16(e7)
e8= *_i32(a,uint32(b)+40)
aK=e8
aL=aE
goto j
aD:Fn13870(m,2,8849627,0)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
am= *_i32(a,uint32(b)+40)
if am==0{goto aY
}
bZ= *_i32(a,uint32(am)+16)
an=bZ+16
eA= *_i32(a,uint32(b)+44)
if uint32(an)<uint32(eA){ap=am
b1=an
b2=bZ
goto aZ
}
ao=an
a0:eB=Fn13743(m,b+40,ao,0)
a=m.M
eC=m.ExcPending
if eC!=0{goto a
}
b0= *_i32(a,uint32(b)+40)
eD= *_i32(a,uint32(b0)+16)
ap=b0
b1=ao
b2=eD
aZ:b3=ap+b2
gI= *(*int64)(unsafe.Add(a,_consts[80]))
*_i64(a,uint32(b3)+28)=gI
gJ= *(*int64)(unsafe.Add(a,_consts[81]))
*_i64(a,uint32(b3)+20)=gJ
aK=ap
aL=b1
goto j
aY:ao=16
goto a0
aE:n=0
goto v
aG:n=0
goto v
aH:gL= *_i64(a,uint32(n))
v=gL
goto w
aI:ca= *_i32(a,uint32(au)+16)
av=ca+E
eK= *_i32(a,uint32(b)+44)
if uint32(av)<uint32(eK){ax=av
cc=au
cd=ca
goto aK
}
aw=av
goto aJ
aL:ce=20
base.MemoryCopy(m,cc+cd+ce,b9+ce,E)
goto aM
aN:eP=Fn13743(m,b+40,F,0)
a=m.M
eQ=m.ExcPending
if eQ!=0{goto a
}
eR= *_i32(a,uint32(b)+40)
cg=eR
goto aO
aP:eT=0
*_u8(a,uint32(b)+79)=uint8(eT)
az=b+78
Y=0-v
a1:dY=10
dZ=base.I64_div_u_s(Y,dY)
eU=base.I32_wrap_i64(Y-dZ*dY)|48
*_u8(a,uint32(az))=uint8(eU)
aA=az-1
if 9<uint64(Y){az=aA
Y=dZ
goto a1
}
eV=45
*_u8(a,uint32(aA))=uint8(eV)
aC=aA
goto aR
aS:eZ=Fn13743(m,b+40,o,0)
a=m.M
e0=m.ExcPending
if e0!=0{goto a
}
cj= *_i32(a,uint32(b)+40)
e1= *_i32(a,uint32(cj)+16)
ck=cj
cl=e1
goto aT
aU:base.MemoryCopy(m,ck+cl+20,aC,aD)
goto aV
aW:e3=Fn13743(m,b+40,aE,0)
a=m.M
e4=m.ExcPending
if e4!=0{goto a
}
cn= *_i32(a,uint32(b)+40)
e5= *_i32(a,uint32(cn)+16)
co=cn
cp=e5
goto aX
V:aH=21
goto X
Y:gP=Fn13772(m,d)
a=m.M
gQ= *_i64(a,uint32(d)+8)
bA=gQ
goto Z
aa:p=0
goto l
ac:p=0
goto l
ad:fh=int32(*_u8(a,uint32(p)+8))
if fh!=6{goto a2
}
fo= *_i32(a,uint32(p))
cF=fo+20
I=Fn37997(m,cF)
a=m.M
aU= *_i32(a,uint32(b)+40)
if aU!=0{goto a3
}
aW=I
a4:fq=Fn13743(m,b+40,aW,0)
a=m.M
fr=m.ExcPending
if fr!=0{goto a
}
cH= *_i32(a,uint32(b)+40)
fs= *_i32(a,uint32(cH)+16)
cI=aW
cJ=cH
cK=fs
a5:if I!=0{goto a6
}
a7:ft= *_i32(a,uint32(b)+40)
cL=ft
cM=cI
a8: *_i32(a,uint32(cL)+16)=cM
goto ae
a2:Fn13870(m,2,8849595,0)
a=m.M
fi=m.ExcPending
if fi!=0{goto a
}
aQ= *_i32(a,uint32(b)+40)
if aQ==0{goto a9
}
cA= *_i32(a,uint32(aQ)+16)
aR=cA+9
fj= *_i32(a,uint32(b)+44)
if uint32(aR)<uint32(fj){aT=aQ
cC=aR
cD=cA
goto ba
}
aS=aR
bb:fk=Fn13743(m,b+40,aS,0)
a=m.M
fl=m.ExcPending
if fl!=0{goto a
}
cB= *_i32(a,uint32(b)+40)
fm= *_i32(a,uint32(cB)+16)
aT=cB
cC=aS
cD=fm
ba:cE=aT+cD
fn=int32(*(*uint8)(unsafe.Add(a,_consts[82])))
*_u8(a,uint32(cE)+28)=uint8(fn)
gS= *(*int64)(unsafe.Add(a,_consts[83]))
*_i64(a,uint32(cE)+20)=gS
cL=aT
cM=cC
goto a8
a9:aS=9
goto bb
a3:cG= *_i32(a,uint32(aU)+16)
aV=cG+I
fp= *_i32(a,uint32(b)+44)
if uint32(aV)<uint32(fp){cI=aV
cJ=aU
cK=cG
goto a5
}
aW=aV
goto a4
a6:base.MemoryCopy(m,cJ+cK+20,cF,I)
goto a7
af:gT=Fn13772(m,e)
a=m.M
gU= *_i64(a,uint32(e)+8)
bB=gU
goto ag
ah:q=0
goto n
aj:q=0
goto n
ak:fy=int32(*_u8(a,uint32(q)+8))
if fy!=6{goto bc
}
cX= *_i32(a,uint32(q))
L= *_i32(a,uint32(cX)+16)
a5= *_i32(a,uint32(b)+40)
if a5!=0{goto bd
}
a7=L
be:fI=Fn13743(m,b+40,a7,0)
a=m.M
fJ=m.ExcPending
if fJ!=0{goto a
}
cZ= *_i32(a,uint32(b)+40)
fK= *_i32(a,uint32(cZ)+16)
c0=a7
c1=cZ
c2=fK
bf:if L!=0{goto bg
}
bh:fL= *_i32(a,uint32(b)+40)
c4=fL
c5=c0
bi: *_i32(a,uint32(c4)+16)=c5
goto al
bc:fz= *(*int32)(unsafe.Add(a,_consts[32]))
fA= *_i32(a,uint32(fz)+20)
*_i32(a,uint32(b)+32)=fA
Fn13870(m,2,8849653,b+32)
a=m.M
fB=m.ExcPending
if fB!=0{goto a
}
a1= *_i32(a,uint32(b)+40)
if a1==0{goto bj
}
cS= *_i32(a,uint32(a1)+16)
a2=cS+9
fC= *_i32(a,uint32(b)+44)
if uint32(a2)<uint32(fC){a4=a1
cU=a2
cV=cS
goto bk
}
a3=a2
bl:fD=Fn13743(m,b+40,a3,0)
a=m.M
fE=m.ExcPending
if fE!=0{goto a
}
cT= *_i32(a,uint32(b)+40)
fF= *_i32(a,uint32(cT)+16)
a4=cT
cU=a3
cV=fF
bk:cW=a4+cV
fG=int32(*(*uint8)(unsafe.Add(a,_consts[82])))
*_u8(a,uint32(cW)+28)=uint8(fG)
gW= *(*int64)(unsafe.Add(a,_consts[83]))
*_i64(a,uint32(cW)+20)=gW
c4=a4
c5=cU
goto bi
bj:a3=9
goto bl
bd:cY= *_i32(a,uint32(a5)+16)
a6=cY+L
fH= *_i32(a,uint32(b)+44)
if uint32(a6)<uint32(fH){c0=a6
c1=a5
c2=cY
goto bf
}
a7=a6
goto be
bg:c3=20
base.MemoryCopy(m,c1+c2+c3,cX+c3,L)
goto bh
am:gX=Fn13772(m,f)
a=m.M
gY= *_i64(a,uint32(f)+8)
bC=gY
goto an
ao:r=0
goto p
aq:r=0
goto p
ar:fQ=int32(*_u8(a,uint32(r)+8))
if fQ!=6{goto bm
}
df= *_i32(a,uint32(r))
Q= *_i32(a,uint32(df)+16)
bg= *_i32(a,uint32(b)+40)
if bg!=0{goto bn
}
bi=Q
bo:f0=Fn13743(m,b+40,bi,0)
a=m.M
f1=m.ExcPending
if f1!=0{goto a
}
dh= *_i32(a,uint32(b)+40)
f2= *_i32(a,uint32(dh)+16)
bj=bi
di=dh
dj=f2
bp:if Q!=0{goto bq
}
br:dl= *_i32(a,uint32(b)+40)
*_i32(a,uint32(dl)+16)=bj
bl=bj
bm=dl
goto q
bm:fR= *(*int32)(unsafe.Add(a,_consts[32]))
fS= *_i32(a,uint32(fR)+8)
*_i32(a,uint32(b)+16)=fS
Fn13870(m,2,8849653,b+16)
a=m.M
fT=m.ExcPending
if fT!=0{goto a
}
bc= *_i32(a,uint32(b)+40)
if bc==0{goto bs
}
db= *_i32(a,uint32(bc)+16)
bd=db+9
fU= *_i32(a,uint32(b)+44)
if uint32(bd)<uint32(fU){bf=bd
P=bc
dd=db
goto bt
}
be=bd
bu:fV=Fn13743(m,b+40,be,0)
a=m.M
fW=m.ExcPending
if fW!=0{goto a
}
dc= *_i32(a,uint32(b)+40)
fX= *_i32(a,uint32(dc)+16)
bf=be
P=dc
dd=fX
bt: *_i32(a,uint32(P)+16)=bf
de=P+dd
fY=int32(*(*uint8)(unsafe.Add(a,_consts[82])))
*_u8(a,uint32(de)+28)=uint8(fY)
g0= *(*int64)(unsafe.Add(a,_consts[83]))
*_i64(a,uint32(de)+20)=g0
bl=bf
bm=P
goto q
bs:be=9
goto bu
bn:dg= *_i32(a,uint32(bg)+16)
bh=dg+Q
fZ= *_i32(a,uint32(b)+44)
if uint32(bh)<uint32(fZ){bj=bh
di=bg
dj=dg
goto bp
}
bi=bh
goto bo
bq:dk=20
base.MemoryCopy(m,di+dj+dk,df+dk,Q)
goto br
as:bo=1
goto au
av:T=0
goto s
ax:T=0
goto s
ay:Fn11983(m,T,b+40)
a=m.M
ge=m.ExcPending
if ge!=0{goto a
}
goto az
aA:bw=2
goto aC
z:if h==0{goto bv
}
gl= *_i32(a,uint32(h)+16)
bx=gl+1
gm= *_i32(a,uint32(b)+44)
if uint32(bx)<uint32(gm){dy=h
t=bx
goto bw
}
by=bx
bx:gn=Fn13743(m,b+40,by,0)
a=m.M
gp=m.ExcPending
if gp!=0{goto a
}
gq= *_i32(a,uint32(b)+40)
dy=gq
t=by
bw:gr=35
*_u8(a,uint32(dy+t+19))=uint8(gr)
dz= *_i32(a,uint32(b)+40)
*_i32(a,uint32(dz)+16)=t
dA=0
*_u8(a,uint32(b)+79)=uint8(dA)
dB=dA
dC=b+79
aa=d6
by:dD=1
bz=dC-dD
d7=10
d8=base.I64_div_u_s(aa,d7)
gs=base.I32_wrap_i64(aa-d8*d7)|48
*_u8(a,uint32(bz))=uint8(gs)
V=dB+dD
if 9<uint64(aa){dB=V
dC=bz
aa=d8
goto by
}
u=V+t
gt= *_i32(a,uint32(b)+44)
if uint32(gt)<=uint32(u){goto bz
}
dF=dz
dG=t
bA:if V!=0{goto bB
}
bC:dH= *_i32(a,uint32(b)+40)
*_i32(a,uint32(dH)+16)=u
W=u+7
gx= *_i32(a,uint32(b)+44)
if uint32(gx)<=uint32(W){goto bD
}
dJ=dH
dK=u
bE:dL=dJ+dK
gB= *(*int32)(unsafe.Add(a,_consts[84]))
*_i32(a,uint32(dL)+23)=gB
gC= *(*int32)(unsafe.Add(a,_consts[85]))
*_i32(a,uint32(dL)+20)=gC
dM= *_i32(a,uint32(b)+40)
*_i32(a,uint32(dM)+16)=W
dN=dM
dO=W
goto B
bv:by=1
goto bx
bz:gu=Fn13743(m,b+40,u,0)
a=m.M
gv=m.ExcPending
if gv!=0{goto a
}
dE= *_i32(a,uint32(b)+40)
gw= *_i32(a,uint32(dE)+16)
dF=dE
dG=gw
goto bA
bB:base.MemoryCopy(m,dF+dG+20,bz,V)
goto bC
bD:gy=Fn13743(m,b+40,W,0)
a=m.M
gz=m.ExcPending
if gz!=0{goto a
}
dI= *_i32(a,uint32(b)+40)
gA= *_i32(a,uint32(dI)+16)
dJ=dI
dK=gA
goto bE
}
func Fn13923(m*base.Module,l0 int32){a:=m.M
var cp,cq,cr,b,c,ba,av,u,I,cs,bb,ct,cu,cv,cw,W int32
var cx,bc,cy,v,aw,cz,o,bd,be,cA,cB,f,J,ax,bf,ay int32
var bg,az,bh,aA,bi,aB,bj,aC,bk,aD,bl,p,q,w,K,cC int32
var aE,X,Y,aF,bm,aG,bn,bo,aH,Z,aa,aI,bp,bq,br,aJ int32
var ab,aK,bs,aL,bt,bu,aM,r,x,cD,g,e,aN,d,bv,bw int32
var bx,by,aO,ac,bz,aP,bA,bB,aQ,ad,bC,aR,bD,aS,aT,ae int32
var bE,aU,bF,bG,bH,h,i,s,H,cE,aV,af,ag,aW,bI,aX int32
var bJ,bK,aY,ah,ai,aZ,bL,bM,bN,a0,aj,a1,bO,a2,bP,bQ int32
var a3,t,y,cF,L,cG,bR,cH,cI,cJ,cK,ak,cL,bS,cM,z int32
var N,cN,bT,cO,cP,cQ,cR,al,cS,bU,cT,cU,cV,bV,cW,j int32
var cX,cY,cZ,bW,c0,c1,c2,bX,c3,bY,bZ,b0,k,c4,c5,c6 int32
var b1,c7,c8,c9,b2,da,db,a4,A,O,dc,b3,dd,de,df,dg int32
var am,b4,dh,b5,di,dj,dk,l,dl,dm,dn,b6,do,dp,dq,b7 int32
var dr,P,ds,dt,b8,du,a5,B,Q,dv,b9,dw,dx,dy,dz,an int32
var dA,ca,dB,a6,C,R,dC,cb,dD,dE,dF,dG,ao,dH,cc,dI int32
var ap,D,S,dJ,cd,dK,dL,dM,dN,aq,dO,ce,dP,cf,a7,E int32
var T,dQ,cg,dR,dS,dT,dU,ar,dV,ch,dW,a8,F,U,dX,ci int32
var dY,dZ,d0,d1,as,d2,cj,d3,at,d4,d5,n,d6,d7,d8,ck int32
var d9,ea,eb,cl,ec,G,V,ed,cm,ee,ef,eg,eh,au,ei,cn int32
var ej,a9,ek,el,em,en,eo,ep,eq,er,co int32
cp=m.G0
cq=m.G4
if cp-cq<65536{goto C
}
cr=m.G0
b=cr-160
m.G0=b
c= *(*int32)(unsafe.Add(a,_consts[86]))
ba= *_i32(a,uint32(c))
av= *_i32(a,uint32(ba)+uint32(_consts[87]))
if av!=0{goto D
}
E:v= *_i32(a,uint32(c)+16)
aw=v+20
cz=Fn37997(m,aw)
a=m.M
o=Fn37984(m,aw,58,cz+1)
a=m.M
if o!=0{goto F
}
*_i32(a,uint32(b)+80)=v
cU=int32(*_u8(a,uint32(v)+4))
if cU&64!=0{goto G
}
cV= *_i32(a,uint32(v))
*_i32(a,uint32(v))=cV+1
bV=262
H: *_i32(a,uint32(b)+88)=bV
Fn11037(m,9234923,11,b+80,l0)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
I: *_i32(a,uint32(b)+64)=9432964
j=Fn13852(m,0,9523477,b- -64)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
if j!=0{goto J
}
K:c1=int32(*_u8(a,uint32(j)+4))
if c1&64!=0{goto g
}
c2= *_i32(a,uint32(j))
bX=c2-1
*_i32(a,uint32(j))=bX
if bX!=0{goto g
}
Fn11415(m,j)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
g:bY= *_i32(a,uint32(c)+68)
bZ=100
b0=base.I32_div_s(bY,bZ)
*_i32(a,uint32(b)+48)=b0
*_i32(a,uint32(b)+52)=bY-b0*bZ
k=Fn13852(m,0,9095103,b+48)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
if k!=0{goto L
}
M:c8=int32(*_u8(a,uint32(k)+4))
if c8&64!=0{goto h
}
c9= *_i32(a,uint32(k))
b2=c9-1
*_i32(a,uint32(k))=b2
if b2!=0{goto h
}
Fn11415(m,k)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
h:db= *_i32(a,uint32(c))
a4= *_i32(a,uint32(db)+uint32(_consts[16]))
A=Fn37997(m,a4)
a=m.M
if 2<=uint32(A){goto N
}
if A==0{goto O
}
df=int32(*_u8(a,uint32(a4)))
dg= *_i32(a,uint32(df<<2)+uint32(_consts[33]))
am=dg
i: *_i32(a,uint32(b)+80)=am
b4=6
dh= *_i32(a,uint32(am)+4)
if dh&64!=0{goto P
}
b5=262
Q: *_i32(a,uint32(b)+88)=b5
Fn11037(m,9300424,11,b+80,l0)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
dj= *_i32(a,uint32(c))
dk= *_i32(a,uint32(dj)+uint32(_consts[88]))
*_i32(a,uint32(b)+32)=dk
l=Fn13852(m,0,8821674,b+32)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
if l!=0{goto R
}
S:dp=int32(*_u8(a,uint32(l)+4))
if dp&64!=0{goto j
}
dq= *_i32(a,uint32(l))
b7=dq-1
*_i32(a,uint32(l))=b7
if b7!=0{goto j
}
Fn11415(m,l)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
j:P= *_i32(a,uint32(c)+72)
if P!=0{goto T
}
U:a5= *(*int32)(unsafe.Add(a,_consts[89]))
B=Fn37997(m,a5)
a=m.M
if 2<=uint32(B){goto V
}
if B==0{goto W
}
dy=int32(*_u8(a,uint32(a5)))
dz= *_i32(a,uint32(dy<<2)+uint32(_consts[33]))
an=dz
k: *_i32(a,uint32(b)+80)=an
dA= *_i32(a,uint32(an)+4)
if dA&64!=0{goto X
}
ca=262
Y: *_i32(a,uint32(b)+88)=ca
Fn11037(m,9310988,14,b+80,l0)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
a6= *_i32(a,uint32(c)+76)
if a6!=0{goto Z
}
aa:ap= *(*int32)(unsafe.Add(a,_consts[90]))
if ap!=0{goto ab
}
cf= *_i32(a,uint32(c))
a7= *_i32(a,uint32(cf)+uint32(_consts[91]))
if a7==0{goto l
}
E= *_i32(a,uint32(cf)+uint32(_consts[92]))
if 2<=uint32(E){goto ac
}
if E==0{goto ad
}
dT=int32(*_u8(a,uint32(a7)))
dU= *_i32(a,uint32(dT<<2)+uint32(_consts[33]))
ar=dU
m: *_i32(a,uint32(b)+80)=ar
dV= *_i32(a,uint32(ar)+4)
if dV&64!=0{goto ae
}
ch=262
af: *_i32(a,uint32(b)+88)=ch
Fn11037(m,9301389,15,b+80,l0)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
l:a8= *_i32(a,uint32(c)+92)
if a8!=0{goto ag
}
ah:at= *_i32(a,uint32(c)+76)
d4= *_i32(a,uint32(c)+96)
if d4!=0{goto ai
}
if at==0{goto e
}
G= *_i32(a,uint32(c)+80)
if 2<=uint32(G){goto aj
}
if G==0{goto ak
}
eg=int32(*_u8(a,uint32(at)))
eh= *_i32(a,uint32(eg<<2)+uint32(_consts[33]))
au=eh
n: *_i32(a,uint32(b)+80)=au
ei= *_i32(a,uint32(au)+4)
if ei&64!=0{goto al
}
cn=262
am: *_i32(a,uint32(b)+88)=cn
Fn11037(m,9285385,8,b+80,l0)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
e:a9= *_i32(a,uint32(c)+100)
if a9==0{goto o
}
*_i32(a,uint32(b)+80)=a9
ek=Fn37997(m,a9)
a=m.M
el= *(*int32)(unsafe.Add(a,_consts[93]))
em=m.T0[el].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,5,9279213,b+80,ek,b+144)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
if em==0{goto o
}
eo= *_i32(a,uint32(b)+80)
ep= *_i32(a,uint32(b)+144)
Fn11036(m,9279213,eo,ep,l0)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
o: *_i32(a,uint32(b))=l0
Fn13320(m,c+112,10023,b)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
m.G0=b+160
return
C:base.Wasm_trap_unreachable()
for{}
D:u= *_i32(a,uint32(ba)+uint32(_consts[94]))
if 2<=uint32(u){goto an
}
if u==0{goto ao
}
cv=int32(*_u8(a,uint32(av)))
cw= *_i32(a,uint32(cv<<2)+uint32(_consts[33]))
W=cw
p: *_i32(a,uint32(b)+80)=W
cx= *_i32(a,uint32(W)+4)
if cx&64!=0{goto ap
}
bc=262
aq: *_i32(a,uint32(b)+88)=bc
Fn11037(m,9186843,13,b+80,l0)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
goto E
an:I=Fn11465(m,u,1,24)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
*_i32(a,uint32(I)+16)=u
*_i64(a,uint32(I)+8)=0
*_i64(a,uint32(I))=94489280513
bb=I+20
if u!=0{goto ar
}
as:ct=0
*_u8(a,uint32(u+bb))=uint8(ct)
W=I
goto p
a:return
ar:base.MemoryCopy(m,bb,av,u)
goto as
ao:cu= *(*int32)(unsafe.Add(a,_consts[31]))
W=cu
goto p
ap:bc=6
goto aq
F:bd=1
be=o-bd
cA=int32(*_u8(a,uint32(be)))
cB=int32(*_u8(a,uint32(v)+20))
f=b+72
J=o+bd
ax=8
if(f^J)&3!=0{goto at
}
if J&3==0{goto au
}
bf=int32(*_u8(a,uint32(J)))
*_u8(a,uint32(f))=uint8(bf)
if bf==0{goto av
}
ay=b+73
bg=7
az=o+2
if az&3==0{goto aw
}
bh=int32(*_u8(a,uint32(az)))
*_u8(a,uint32(ay))=uint8(bh)
if bh==0{r=bg
x=ay
goto b
}
aA=b+74
bi=6
co=3
aB=o+co
if aB&co==0{goto ax
}
bj=int32(*_u8(a,uint32(aB)))
*_u8(a,uint32(aA))=uint8(bj)
if bj==0{r=bi
x=aA
goto b
}
aC=b+75
bk=5
aD=o+4
if aD&3==0{goto ay
}
bl=int32(*_u8(a,uint32(aD)))
*_u8(a,uint32(aC))=uint8(bl)
if bl==0{r=bk
x=aC
goto b
}
p=4
q=b+76
w=o+5
K=1
f:if K==0{aM=q
goto q
}
cC=int32(*_u8(a,uint32(w)))
if cC==0{goto az
}
if uint32(p)<4{Z=p
aa=q
aI=w
goto r
}
aE=p
X=q
Y=w
aA:aF= *_i32(a,uint32(Y))
bm= -2139062144
if(16843008-aF|aF)&bm!=bm{bp=aE
bq=X
br=Y
goto aB
}
*_i32(a,uint32(X))=aF
aG=4
bn=X+aG
bo=Y+aG
aH=aE-aG
if 3<uint32(aH){aE=aH
X=bn
Y=bo
goto aA
}
Z=aH
aa=bn
aI=bo
r:if Z==0{aM=aa
goto q
}
bp=Z
bq=aa
br=aI
aB:aJ=bp
ab=bq
aK=br
aC:bs=int32(*_u8(a,uint32(aK)))
*_u8(a,uint32(ab))=uint8(bs)
if bs==0{goto aD
}
aL=1
bt=ab+aL
bu=aJ-aL
if bu!=0{aJ=bu
ab=bt
aK=aK+aL
goto aC
}
aM=bt
q:r=0
x=aM
b:if r!=0{goto aE
}
aF:cD=0
*_u8(a,uint32(f)+7)=uint8(cD)
g=b+80
if cB==91{goto aG
}
e=aw
aH:if cA==93{goto aI
}
aN=o
aJ:d=aN-e
if(g^e)&3!=0{goto aK
}
bv=0
bw=base.B2i32(d!=bv)
if e&3==bv{goto aL
}
if d==0{goto aM
}
bx=int32(*_u8(a,uint32(e)))
*_u8(a,uint32(g))=uint8(bx)
if bx==0{goto aN
}
by=1
aO=b+81
ac=d-by
bz=0
aP=e+by
if aP&3==bz{goto s
}
if ac==0{goto s
}
bA=int32(*_u8(a,uint32(aP)))
*_u8(a,uint32(aO))=uint8(bA)
if bA==0{t=ac
y=aO
goto c
}
bB=2
aQ=b+82
ad=d-bB
bC=0
aR=e+bB
if aR&3==bC{goto t
}
if ad==0{goto t
}
bD=int32(*_u8(a,uint32(aR)))
*_u8(a,uint32(aQ))=uint8(bD)
if bD==0{t=ad
y=aQ
goto c
}
aS=3
aT=b+83
ae=d-aS
bE=0
aU=e+aS
if aU&aS==bE{goto u
}
if ae==0{goto u
}
bF=int32(*_u8(a,uint32(aU)))
*_u8(a,uint32(aT))=uint8(bF)
if bF==0{t=ae
y=aT
goto c
}
bG=4
bH=d-bG
h=bH
i=b+84
s=e+bG
H=base.B2i32(bH!=0)
d:if H==0{a3=i
goto v
}
cE=int32(*_u8(a,uint32(s)))
if cE==0{goto aO
}
if uint32(h)<4{ah=h
ai=i
aZ=s
goto w
}
aV=h
af=i
ag=s
aP:aW= *_i32(a,uint32(ag))
bI= -2139062144
if(16843008-aW|aW)&bI!=bI{bL=aV
bM=af
bN=ag
goto aQ
}
*_i32(a,uint32(af))=aW
aX=4
bJ=af+aX
bK=ag+aX
aY=aV-aX
if 3<uint32(aY){aV=aY
af=bJ
ag=bK
goto aP
}
ah=aY
ai=bJ
aZ=bK
w:if ah==0{a3=ai
goto v
}
bL=ah
bM=ai
bN=aZ
aQ:a0=bL
aj=bM
a1=bN
aR:bO=int32(*_u8(a,uint32(a1)))
*_u8(a,uint32(aj))=uint8(bO)
if bO==0{goto aS
}
a2=1
bP=aj+a2
bQ=a0-a2
if bQ!=0{a0=bQ
aj=bP
a1=a1+a2
goto aR
}
a3=bP
v:t=0
y=a3
c:if t!=0{goto aT
}
aU:cF=0
*_u8(a,uint32(g+d))=uint8(cF)
if 2<=uint32(d){goto aV
}
if aN==e{goto aW
}
cJ=int32(*_u8(a,uint32(g)))
cK= *_i32(a,uint32(cJ<<2)+uint32(_consts[33]))
ak=cK
x: *_i32(a,uint32(b)+144)=ak
cL= *_i32(a,uint32(ak)+4)
if cL&64!=0{goto aX
}
bS=262
aY: *_i32(a,uint32(b)+152)=bS
Fn11037(m,9234923,11,b+144,l0)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
z=Fn37997(m,f)
a=m.M
if 2<=uint32(z){goto aZ
}
if z==0{goto a0
}
cQ=int32(*_u8(a,uint32(f)))
cR= *_i32(a,uint32(cQ<<2)+uint32(_consts[33]))
al=cR
y: *_i32(a,uint32(b)+144)=al
cS= *_i32(a,uint32(al)+4)
if cS&64!=0{goto a1
}
bU=262
a2: *_i32(a,uint32(b)+152)=bU
Fn11037(m,9184454,11,b+144,l0)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
goto I
at:Z=ax
aa=f
aI=J
goto r
au:p=ax
q=f
w=J
K=1
goto f
av:r=ax
x=f
goto b
aw:p=bg
q=ay
w=az
K=1
goto f
ax:p=bi
q=aA
w=aB
K=1
goto f
ay:p=bk
q=aC
w=aD
K=1
goto f
az:r=p
x=q
goto b
aD:r=aJ
x=ab
goto b
aE:base.MemoryFill(m,x,int32(0),r)
goto aF
aG:e=v+21
goto aH
aI:aN=be
goto aJ
aK:ah=d
ai=g
aZ=e
goto w
aL:h=d
i=g
s=e
H=bw
goto d
aM:h=d
i=g
s=e
H=bw
goto d
aN:t=d
y=g
goto c
s:h=ac
i=aO
s=aP
H=base.B2i32(ac!=bz)
goto d
t:h=ad
i=aQ
s=aR
H=base.B2i32(ad!=bC)
goto d
u:h=ae
i=aT
s=aU
H=base.B2i32(ae!=bE)
goto d
aO:t=h
y=i
goto c
aS:t=a0
y=aj
goto c
aT:base.MemoryFill(m,y,int32(0),t)
goto aU
aV:L=Fn11465(m,d,1,24)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
*_i32(a,uint32(L)+16)=d
*_i64(a,uint32(L)+8)=0
*_i64(a,uint32(L))=94489280513
bR=L+20
if d!=0{goto a3
}
a4:cH=0
*_u8(a,uint32(d+bR))=uint8(cH)
ak=L
goto x
a3:base.MemoryCopy(m,bR,g,d)
goto a4
aW:cI= *(*int32)(unsafe.Add(a,_consts[31]))
ak=cI
goto x
aX:bS=6
goto aY
aZ:N=Fn11465(m,z,1,24)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
*_i32(a,uint32(N)+16)=z
*_i64(a,uint32(N)+8)=0
*_i64(a,uint32(N))=94489280513
bT=N+20
if z!=0{goto a5
}
a6:cO=0
*_u8(a,uint32(z+bT))=uint8(cO)
al=N
goto y
a5:base.MemoryCopy(m,bT,f,z)
goto a6
a0:cP= *(*int32)(unsafe.Add(a,_consts[31]))
al=cP
goto y
a1:bU=6
goto a2
G:bV=6
goto H
J: *_i32(a,uint32(b)+80)=j
cY=int32(*_u8(a,uint32(j)+4))
if cY&64!=0{goto a7
}
cZ= *_i32(a,uint32(j))
*_i32(a,uint32(j))=cZ+1
bW=262
a8: *_i32(a,uint32(b)+88)=bW
Fn11037(m,9295794,15,b+80,l0)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
goto K
a7:bW=6
goto a8
L: *_i32(a,uint32(b)+80)=k
c5=int32(*_u8(a,uint32(k)+4))
if c5&64!=0{goto a9
}
c6= *_i32(a,uint32(k))
*_i32(a,uint32(k))=c6+1
b1=262
ba: *_i32(a,uint32(b)+88)=b1
Fn11037(m,9257854,15,b+80,l0)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
goto M
a9:b1=6
goto ba
N:O=Fn11465(m,A,1,24)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
*_i32(a,uint32(O)+16)=A
*_i64(a,uint32(O)+8)=0
*_i64(a,uint32(O))=94489280513
b3=O+20
if A!=0{goto bb
}
bc:dd=0
*_u8(a,uint32(A+b3))=uint8(dd)
am=O
goto i
bb:base.MemoryCopy(m,b3,a4,A)
goto bc
O:de= *(*int32)(unsafe.Add(a,_consts[31]))
am=de
goto i
P:b5=b4
goto Q
R: *_i32(a,uint32(b)+80)=l
dm=int32(*_u8(a,uint32(l)+4))
if dm&64!=0{goto bd
}
dn= *_i32(a,uint32(l))
*_i32(a,uint32(l))=dn+1
b6=262
be: *_i32(a,uint32(b)+88)=b6
Fn11037(m,9184385,11,b+80,l0)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
goto S
bd:b6=b4
goto be
T: *_i32(a,uint32(b)+80)=P
ds=int32(*_u8(a,uint32(P)+4))
if ds&64!=0{goto bf
}
dt= *_i32(a,uint32(P))
*_i32(a,uint32(P))=dt+1
b8=262
bg: *_i32(a,uint32(b)+88)=b8
Fn11037(m,9270328,11,b+80,l0)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
goto U
bf:b8=6
goto bg
V:Q=Fn11465(m,B,1,24)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
*_i32(a,uint32(Q)+16)=B
*_i64(a,uint32(Q)+8)=0
*_i64(a,uint32(Q))=94489280513
b9=Q+20
if B!=0{goto bh
}
bi:dw=0
*_u8(a,uint32(B+b9))=uint8(dw)
an=Q
goto k
bh:base.MemoryCopy(m,b9,a5,B)
goto bi
W:dx= *(*int32)(unsafe.Add(a,_consts[31]))
an=dx
goto k
X:ca=6
goto Y
Z:C= *_i32(a,uint32(c)+80)
if 2<=uint32(C){goto bj
}
if C==0{goto bk
}
dF=int32(*_u8(a,uint32(a6)))
dG= *_i32(a,uint32(dF<<2)+uint32(_consts[33]))
ao=dG
z: *_i32(a,uint32(b)+80)=ao
dH= *_i32(a,uint32(ao)+4)
if dH&64!=0{goto bl
}
cc=262
bm: *_i32(a,uint32(b)+88)=cc
Fn11037(m,9300243,11,b+80,l0)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
goto aa
bj:R=Fn11465(m,C,1,24)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
*_i32(a,uint32(R)+16)=C
*_i64(a,uint32(R)+8)=0
*_i64(a,uint32(R))=94489280513
cb=R+20
if C!=0{goto bn
}
bo:dD=0
*_u8(a,uint32(C+cb))=uint8(dD)
ao=R
goto z
bn:base.MemoryCopy(m,cb,a6,C)
goto bo
bk:dE= *(*int32)(unsafe.Add(a,_consts[31]))
ao=dE
goto z
bl:cc=6
goto bm
ab:D=Fn37997(m,ap)
a=m.M
if 2<=uint32(D){goto bp
}
if D==0{goto bq
}
dM=int32(*_u8(a,uint32(ap)))
dN= *_i32(a,uint32(dM<<2)+uint32(_consts[33]))
aq=dN
A: *_i32(a,uint32(b)+80)=aq
dO= *_i32(a,uint32(aq)+4)
if dO&64!=0{goto br
}
ce=262
bs: *_i32(a,uint32(b)+88)=ce
Fn11037(m,9301389,15,b+80,l0)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
goto l
bp:S=Fn11465(m,D,1,24)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
*_i32(a,uint32(S)+16)=D
*_i64(a,uint32(S)+8)=0
*_i64(a,uint32(S))=94489280513
cd=S+20
if D!=0{goto bt
}
bu:dK=0
*_u8(a,uint32(D+cd))=uint8(dK)
aq=S
goto A
bt:base.MemoryCopy(m,cd,ap,D)
goto bu
bq:dL= *(*int32)(unsafe.Add(a,_consts[31]))
aq=dL
goto A
br:ce=6
goto bs
ac:T=Fn11465(m,E,1,24)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
*_i32(a,uint32(T)+16)=E
*_i64(a,uint32(T)+8)=0
*_i64(a,uint32(T))=94489280513
cg=T+20
if E!=0{goto bv
}
bw:dR=0
*_u8(a,uint32(E+cg))=uint8(dR)
ar=T
goto m
bv:base.MemoryCopy(m,cg,a7,E)
goto bw
ad:dS= *(*int32)(unsafe.Add(a,_consts[31]))
ar=dS
goto m
ae:ch=6
goto af
ag:F= *_i32(a,uint32(c)+96)
if 2<=uint32(F){goto bx
}
if F==0{goto by
}
d0=int32(*_u8(a,uint32(a8)))
d1= *_i32(a,uint32(d0<<2)+uint32(_consts[33]))
as=d1
B: *_i32(a,uint32(b)+80)=as
d2= *_i32(a,uint32(as)+4)
if d2&64!=0{goto bz
}
cj=262
bA: *_i32(a,uint32(b)+88)=cj
Fn11037(m,9241924,9,b+80,l0)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
goto ah
bx:U=Fn11465(m,F,1,24)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
*_i32(a,uint32(U)+16)=F
*_i64(a,uint32(U)+8)=0
*_i64(a,uint32(U))=94489280513
ci=U+20
if F!=0{goto bB
}
bC:dY=0
*_u8(a,uint32(F+ci))=uint8(dY)
as=U
goto B
bB:base.MemoryCopy(m,ci,a8,F)
goto bC
by:dZ= *(*int32)(unsafe.Add(a,_consts[31]))
as=dZ
goto B
bz:cj=6
goto bA
ai:d5= *_i32(a,uint32(c)+92)
*_i32(a,uint32(b)+20)=d5
*_i32(a,uint32(b)+16)=at
n=Fn13852(m,0,8606821,b+16)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
if n!=0{goto bD
}
bE:ea=int32(*_u8(a,uint32(n)+4))
if ea&64!=0{goto e
}
eb= *_i32(a,uint32(n))
cl=eb-1
*_i32(a,uint32(n))=cl
if cl!=0{goto e
}
Fn11415(m,n)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
goto e
bD: *_i32(a,uint32(b)+80)=n
d7=int32(*_u8(a,uint32(n)+4))
if d7&64!=0{goto bF
}
d8= *_i32(a,uint32(n))
*_i32(a,uint32(n))=d8+1
ck=262
bG: *_i32(a,uint32(b)+88)=ck
Fn11037(m,9285385,8,b+80,l0)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
goto bE
bF:ck=6
goto bG
aj:V=Fn11465(m,G,1,24)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
*_i32(a,uint32(V)+16)=G
*_i64(a,uint32(V)+8)=0
*_i64(a,uint32(V))=94489280513
cm=V+20
if G!=0{goto bH
}
bI:ee=0
*_u8(a,uint32(G+cm))=uint8(ee)
au=V
goto n
bH:base.MemoryCopy(m,cm,at,G)
goto bI
ak:ef= *(*int32)(unsafe.Add(a,_consts[31]))
au=ef
goto n
al:cn=6
goto am
}
func Fn13931(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var bB,b,bC,bD,q,bE,bF,bG,bH,bI,bJ,bK,bL,bM,bN,bO int32
var bP,bQ,bR,bS,bT,bU,d,J,al,am,r,bV,bW,an,bX,ao int32
var ap,s,j,aq,K,bY,ar,as,L,bZ,at,t,b0,N,b1,b2 int32
var b3,b4,b5,au,O,b6,b7,av,b8,b9,ca,cb,aw,ax,cc,ay int32
var az,cd,ce,cf,cg,ch,ci,cj,ck,cl,u,aA,cm,cn,co,cp int32
var cq,cr,cs,ct,v,cu,cv,cw,cx,cy,cz,cA,cB,cC,cD,cE int32
var w,cF,cG,cH,cI,cJ,P,cK,cL,aB,aC,Q,cM,cN,R,cO int32
var cP,cQ,cR,cS,cT,k,cU,cV,cW,cX,cY,e,aD,S,aE,T int32
var cZ,aF,c0,c1,x,aG,y,aH,aI,U,f,c2,aJ,c3,aK,aL int32
var V,W,aM,aN,X,g,Y,l,aO,Z,aP,aQ,z,A,aR,aS int32
var c4,B,c5,c6,aT,c7,aU,C,aV,aW,aa,aX,aY,D,c8,aZ int32
var c9,a0,a1,da,a2,db,ab,a3,ac,dc,ad,dd,a4,de,a5,a6 int32
var n,a7,a8,a9,ba,bb,ae,df,E,bc,h,dg,dh,bd,di,be int32
var bf,bg,F,dj,dk,bh,dl,bi,bj,dm,bk,G,dn,do,bl,dp int32
var bm,bn,dq,af,i,dr,ag,bo,bp,bq,ds,o,br,ah,bs,ai int32
var dt,bt,du,dv,p,bu,aj,bv,ak,dw,bw,bx,dx,H,dy,dz int32
var dA,dB,dC,dD,by,c int32
var dE,dF,dG,dH,dI,dJ,dK,dL,dM,dN,dO,dP,I,bz,bA,dQ int64
_,_,_,_,_,_,_=bN,ck,cs,cD,cH,cR,dC
bB=m.G0
b=bB-144
m.G0=b
*_i32(a,uint32(b)+100)=0
bC=Fn13935(m,l1,b+100)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
switch bC{case 0:goto r
case 1:goto s
default:}
q= *_i32(a,uint32(b)+100)
if q!=0{goto t
}
u:bL= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b))=bL+20
Fn13927(m,3,8846391,b)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
dE=int64(*_i32(a,uint32(l1)+4))
bN=Fn13312(m,l0+16448,dE)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
c= -1
b:m.G0=b+144
return c
c:by=0
*(*int32)(unsafe.Add(a,_consts[86]))=by
c=by
goto b
j:dA= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+48)=dA+20
Fn13927(m,3,8846391,b+48)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
dQ=int64(*_i32(a,uint32(l1)+4))
dC=Fn13312(m,l0+16448,dQ)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
goto c
e:dy=Fn13936(m,l0,l1,H)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
if dy!= -1{goto c
}
goto j
r:p= *_i32(a,uint32(l1)+4)
if 1023<p{goto k
}
bu=l0+8
aj= *_i32(a,uint32(l0)+4)
bv=bu+aj<<2
if aj!=0{goto v
}
l: *_i32(a,uint32(bv))=p
*_i32(a,uint32(l0)+4)=aj+1
k:bx=0
dx= *_i32(a,uint32(l0)+uint32(_consts[13]))
if p<=dx{c=bx
goto b
}
*_i32(a,uint32(l0)+uint32(_consts[13]))=p
c=bx
goto b
s:bP= *_i32(a,uint32(l1)+64)
if bP==27{goto w
}
bS=int32(*_u8(a,uint32(l1)+45))
if bS==1{goto x
}
d= *_i32(a,uint32(l1)+4)
if 1023<d{goto f
}
J= *_i32(a,uint32(l0)+4)
if J==0{goto f
}
al=l0+8
am=al+J<<2
r=al
y:bV= *_i32(a,uint32(r))
if d==bV{goto z
}
an=r+4
if uint32(an)<uint32(am){r=an
goto y
}
f:bX= *_i32(a,uint32(l0)+uint32(_consts[13]))
if bX==d{goto A
}
B: *(*int32)(unsafe.Add(a,_consts[86]))=l1
b0= *_i32(a,uint32(l1)+236)
if b0!=3{goto d
}
N= *_i32(a,uint32(l1)+232)
b1=int32(*_u8(a,uint32(N)))
if b1|32!=112{goto d
}
b2=int32(*_u8(a,uint32(N)+1))
if b2|32!=104{goto d
}
b3=int32(*_u8(a,uint32(N)+2))
if b3|32!=112{goto d
}
b4= *_i32(a,uint32(l1)+84)
if b4==0{goto d
}
au=0
O=l0+16432
C:b6= *_i32(a,uint32(l1)+64)
b7= *_i32(a,uint32(b6<<2)+uint32(_consts[95]))
*(*int32)(unsafe.Add(a,_consts[89]))=b7
av=0
*(*int32)(unsafe.Add(a,_consts[96]))=av
*(*int64)(unsafe.Add(a,_consts[97]))=0
b8= *_i32(a,uint32(l1)+68)
*(*int32)(unsafe.Add(a,_consts[98]))=b8
b9= *_i32(a,uint32(l1)+84)
*(*int32)(unsafe.Add(a,_consts[90]))=b9
ca= *_i32(a,uint32(l1)+100)
*(*int32)(unsafe.Add(a,_consts[99]))=ca
dF=int64(*_u32(a,uint32(l1)+228))
*(*int64)(unsafe.Add(a,_consts[100]))=dF
cb= *_i32(a,uint32(l1)+72)
*(*int32)(unsafe.Add(a,_consts[101]))=cb+20
aw=l1+112
ax=Fn13251(m,aw,8916628,12)
a=m.M
if ax!=0{goto D
}
ay=av
E: *(*int32)(unsafe.Add(a,_consts[102]))=ay
az=Fn13251(m,aw,8725754,13)
a=m.M
if az!=0{goto F
}
G: *(*int32)(unsafe.Add(a,_consts[103]))=200
cf=Fn10905(m)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
if cf== -1{goto H
}
aA=0
*(*uint8)(unsafe.Add(a,_consts[104]))=uint8(aA)
cm= *_i32(a,uint32(O))
if cm==aA{goto m
}
cn=Fn13937(m,l0)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
if cn!=0{goto m
}
Fn10906(m)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
cq= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+96)=cq+20
Fn13927(m,3,8846391,b+96)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
dH=int64(*_i32(a,uint32(l1)+4))
cs=Fn13312(m,l0+16448,dH)
a=m.M
ct=m.ExcPending
if ct==0{v=0
*(*uint8)(unsafe.Add(a,_consts[105]))=uint8(v)
*(*int32)(unsafe.Add(a,_consts[106]))=v
*(*int32)(unsafe.Add(a,_consts[86]))=v
base.MemoryFill(m,int32(28087544),v,int32(80))
c=0
goto b
}
a:return 0
t:bE=Fn37990(m,q,23786032)
a=m.M
if bE!=0{goto n
}
bF=int32(*_u8(a,uint32(l1)+21))
if bF!=17{goto n
}
bG= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+16)=bG+20
Fn13927(m,3,8723169,b+16)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
I:Fn11415(m,q)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
goto u
n:bI= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+36)=q
*_i32(a,uint32(b)+32)=bI+20
Fn13927(m,2,9520254,b+32)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
goto I
w:bQ=Fn13936(m,l0,l1,501)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
c=bQ
goto b
x:bT=Fn13936(m,l0,l1,413)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
c=bT
goto b
z: *_i32(a,uint32(l0)+4)=J-1
bW= *_i32(a,uint32(am-4))
*_i32(a,uint32(r))=bW
goto f
A:if d<=0{t=d
goto g
}
ao=l0+4108
ap=l0+8
s=d
J:j=s-1
if 1024<uint32(s){goto o
}
aq= *_i32(a,uint32(l0)+4)
if aq!=0{goto K
}
L:as= *_i32(a,uint32(l0)+uint32(_consts[107]))
if as==0{goto o
}
L=ao
M:bZ= *_i32(a,uint32(L))
if bZ==j{t=j
goto g
}
at=L+4
if uint32(at)<uint32(ao+as<<2){L=at
goto M
}
o:if 1<s{s=j
goto J
}
t=0
g: *_i32(a,uint32(l0)+uint32(_consts[13]))=t
goto B
K:K=ap
N:bY= *_i32(a,uint32(K))
if bY==j{t=j
goto g
}
ar=K+4
if uint32(ar)<uint32(ap+aq<<2){K=ar
goto N
}
goto L
h:aB= *_i32(a,uint32(l1)+64)
if 5<uint32(aB){goto p
}
if int32(1)<<(uint(aB)%32)&49==0{goto p
}
H=405
goto e
d:b5= *_i32(a,uint32(l0)+uint32(_consts[91]))
if b5==0{goto h
}
au=1
O=l0+16432
goto C
D:cc= *_i32(a,uint32(ax))
ay=cc+20
goto E
F:cd= *_i32(a,uint32(az))
Fn10921(m,cd+20)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
goto G
H:Fn10906(m)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
ci= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+64)=ci+20
Fn13927(m,3,8846391,b- -64)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
dG=int64(*_i32(a,uint32(l1)+4))
ck=Fn13312(m,l0+16448,dG)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
u=0
*(*uint8)(unsafe.Add(a,_consts[105]))=uint8(u)
*(*int32)(unsafe.Add(a,_consts[106]))=u
*(*int32)(unsafe.Add(a,_consts[86]))=u
base.MemoryFill(m,int32(28087544),u,int32(80))
c= -1
goto b
m:if au==0{goto O
}
cF= *_i32(a,uint32(O))
if cF==0{goto h
}
cG=0
*(*uint8)(unsafe.Add(a,_consts[108]))=uint8(cG)
cH=28087020
cI= *(*int32)(unsafe.Add(a,_consts[109]))
*(*int32)(unsafe.Add(a,_consts[110]))=cI
*(*int32)(unsafe.Add(a,_consts[109]))=10028
Fn10906(m)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
P=0
*(*uint8)(unsafe.Add(a,_consts[105]))=uint8(P)
*(*int32)(unsafe.Add(a,_consts[106]))=P
cK=1
*(*uint8)(unsafe.Add(a,_consts[108]))=uint8(cK)
cL= *(*int32)(unsafe.Add(a,_consts[110]))
*(*int32)(unsafe.Add(a,_consts[109]))=cL
base.MemoryFill(m,int32(28087544),P,int32(80))
goto h
O:cu=Fn13938(m,l0,l1)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
if cu!=0{goto P
}
Q:cy= *(*int32)(unsafe.Add(a,_consts[103]))
if cy==304{goto R
}
S:Fn10906(m)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
cB= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+80)=cB+20
Fn13927(m,3,8846391,b+80)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
dI=int64(*_i32(a,uint32(l1)+4))
cD=Fn13312(m,l0+16448,dI)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
w=0
*(*uint8)(unsafe.Add(a,_consts[105]))=uint8(w)
*(*int32)(unsafe.Add(a,_consts[106]))=w
*(*int32)(unsafe.Add(a,_consts[86]))=w
base.MemoryFill(m,int32(28087544),w,int32(80))
c=0
goto b
P:cw=Fn13936(m,l0,l1,500)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
if cw!= -1{goto c
}
goto Q
R:cz=0
*(*uint8)(unsafe.Add(a,_consts[108]))=uint8(cz)
goto S
p:aC=404
Q= *_i32(a,uint32(l1)+84)
if Q==0{H=aC
goto e
}
cM=Fn37997(m,Q)
a=m.M
cN= *_i32(a,uint32(l1)+88)
if cM!=cN{goto T
}
R=Fn14064(m,Q,67108864,0)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
if R<0{H=aC
goto e
}
cP=1
*_u8(a,uint32(l1)+384)=uint8(cP)
*_i64(a,uint32(l1)+388)=0
cQ= *_i32(a,uint32(l1)+64)
if cQ!=2{goto U
}
cR=Fn14042(m,R)
a=m.M
V: *_i64(a,uint32(b)+104)=0
cS= *_i32(a,uint32(l1)+232)
cT= *_i32(a,uint32(l1)+236)
k=Fn13250(m,l0+16504,cS,cT)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
cV= *_i32(a,uint32(l1)+68)
Fn13919(m,b+104,cV,200,1)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
cX= *_i32(a,uint32(b)+104)
if cX!=0{goto W
}
Fn13939(m,l1,500,0)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
goto j
T:H=400
goto e
U: *_i32(a,uint32(l1)+396)=R
goto V
W:Fn13920(m,b+104,1,0)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
e= *_i32(a,uint32(b)+104)
if k!=0{goto X
}
if e==0{goto Y
}
db= *_i32(a,uint32(e)+16)
ab=db
a3=e
Z:ac=ab+16
dc= *_i32(a,uint32(b)+108)
if uint32(ac)<uint32(dc){a5=ab
a6=ac
n=a3
goto aa
}
ad=ac
ab:Fn13744(m,b+104,ad)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
a4= *_i32(a,uint32(b)+104)
de= *_i32(a,uint32(a4)+16)
a5=de
a6=ad
n=a4
aa:a7=0
a8=a5+n
dN= *(*int64)(unsafe.Add(a,_consts[111]))
*_i64(a,uint32(a8)+28)=dN
dO= *(*int64)(unsafe.Add(a,_consts[112]))
*_i64(a,uint32(a8)+20)=dO
*_i32(a,uint32(n)+16)=a6
dP= *_i64(a,uint32(l1)+288)
*_u8(a,uint32(b)+143)=uint8(a7)
a9=b+143
ba=a7
I=dP
ac:bb=1
ae=a9-bb
bz=10
bA=base.I64_div_u_s(I,bz)
df=base.I32_wrap_i64(I-bA*bz)|48
*_u8(a,uint32(ae))=uint8(df)
E=ba+bb
if 9<uint64(I){a9=ae
ba=E
I=bA
goto ac
}
bc= *_i32(a,uint32(n)+16)
h=bc+E
dg= *_i32(a,uint32(b)+108)
if uint32(dg)<=uint32(h){goto ad
}
be=n
bf=bc
ae:if E!=0{goto af
}
ag:bg= *_i32(a,uint32(b)+104)
*_i32(a,uint32(bg)+16)=h
F=h+2
dj= *_i32(a,uint32(b)+108)
if uint32(dj)<=uint32(F){goto ah
}
bi=bg
bj=h
ai:dm=2573
*_u16(a,uint32(bi+bj)+20)=uint16(dm)
bk= *_i32(a,uint32(b)+104)
*_i32(a,uint32(bk)+16)=F
G=h+4
dn= *_i32(a,uint32(b)+108)
if uint32(dn)<=uint32(G){goto aj
}
bm=bk
bn=F
ak:dq=2573
*_u16(a,uint32(bn+bm)+20)=uint16(dq)
af= *_i32(a,uint32(b)+104)
*_i32(a,uint32(af)+16)=G
i=Fn11413(m,20)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
*_i32(a,uint32(i)+16)=G
*_i32(a,uint32(i)+12)=af+20
*_i32(a,uint32(i)+8)=af
*_i64(a,uint32(i))=0
ag=i
al:bo= *_i32(a,uint32(ag))
if bo!=0{ag=bo
goto al
}
bp= *_i32(a,uint32(l1)+392)
if bp!=0{goto am
}
bq=l1+388
an: *_i32(a,uint32(bq))=i
*_i32(a,uint32(l1)+392)=ag
Fn13939(m,l1,200,0)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
o= *_i32(a,uint32(l1)+4)
if 1023<o{goto q
}
br=l0+4108
ah= *_i32(a,uint32(l0)+uint32(_consts[107]))
bs=br+ah<<2
if ah!=0{goto ao
}
ap: *_i32(a,uint32(bs))=o
*_i32(a,uint32(l0)+uint32(_consts[107]))=ah+1
q:du= *_i32(a,uint32(l0)+uint32(_consts[13]))
if o<=du{goto c
}
*_i32(a,uint32(l0)+uint32(_consts[13]))=o
goto c
X:if e==0{goto aq
}
aD= *_i32(a,uint32(e)+16)
S=aD+14
aE= *_i32(a,uint32(b)+108)
if uint32(S)<uint32(aE){x=S
aG=aD
y=e
aH=aE
goto ar
}
T=S
as:Fn13744(m,b+104,T)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
aF= *_i32(a,uint32(b)+104)
c0= *_i32(a,uint32(aF)+16)
c1= *_i32(a,uint32(b)+108)
x=T
aG=c0
y=aF
aH=c1
ar: *_i32(a,uint32(y)+16)=x
aI=aG+y
dJ= *(*int64)(unsafe.Add(a,_consts[113]))
*_i64(a,uint32(aI)+26)=dJ
dK= *(*int64)(unsafe.Add(a,_consts[114]))
*_i64(a,uint32(aI)+20)=dK
U=Fn37997(m,k)
a=m.M
f=U+x
if uint32(aH)<=uint32(f){goto at
}
aK=x
aL=y
au:if U!=0{goto av
}
aw:V= *_i32(a,uint32(b)+104)
*_i32(a,uint32(V)+16)=f
W= *_i32(a,uint32(b)+108)
aM=9436952
aN=int32(*_u8(a,uint32(k)))
if aN==0{goto ax
}
X=k+1
g=aM
Y=4
l=aN
ay:aO=int32(*_u8(a,uint32(g)))
if l!=aO{z=g
A=l
goto i
}
if aO==0{z=g
A=l
goto i
}
if Y==0{z=g
A=l
goto i
}
Z=1
aP=g+Z
aQ=int32(*_u8(a,uint32(X)))
if aQ!=0{X=X+Z
g=aP
Y=Y-Z
l=aQ
goto ay
}
z=aP
A=0
i:aR=z
aS=A
az:c4=int32(*_u8(a,uint32(aR)))
if aS-c4!=0{goto aA
}
B=f+15
if uint32(W)<=uint32(B){goto aB
}
aU=f
C=V
aV=W
aC: *_i32(a,uint32(C)+16)=B
aW=aU+C
dL= *(*int64)(unsafe.Add(a,_consts[115]))
*_i64(a,uint32(aW)+27)=dL
dM= *(*int64)(unsafe.Add(a,_consts[116]))
*_i64(a,uint32(aW)+20)=dM
aa=B
aX=C
aY=aV
aD:D=aa+2
if uint32(aY)<=uint32(D){goto aE
}
a0=aX
a1=aa
aF:da=2573
*_u16(a,uint32(a1+a0)+20)=uint16(da)
a2= *_i32(a,uint32(b)+104)
*_i32(a,uint32(a2)+16)=D
ab=D
a3=a2
goto Z
aq:T=14
goto as
at:Fn13744(m,b+104,f)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
aJ= *_i32(a,uint32(b)+104)
c3= *_i32(a,uint32(aJ)+16)
aK=c3
aL=aJ
goto au
av:base.MemoryCopy(m,aK+aL+20,k,U)
goto aw
ax:aR=aM
aS=0
goto az
aA:aa=f
aX=V
aY=W
goto aD
aB:Fn13744(m,b+104,B)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
c6= *_i32(a,uint32(b)+108)
aT= *_i32(a,uint32(b)+104)
c7= *_i32(a,uint32(aT)+16)
aU=c7
C=aT
aV=c6
goto aC
aE:Fn13744(m,b+104,D)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
aZ= *_i32(a,uint32(b)+104)
c9= *_i32(a,uint32(aZ)+16)
a0=aZ
a1=c9
goto aF
Y:ad=16
goto ab
ad:Fn13744(m,b+104,h)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
bd= *_i32(a,uint32(b)+104)
di= *_i32(a,uint32(bd)+16)
be=bd
bf=di
goto ae
af:base.MemoryCopy(m,be+bf+20,ae,E)
goto ag
ah:Fn13744(m,b+104,F)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
bh= *_i32(a,uint32(b)+104)
dl= *_i32(a,uint32(bh)+16)
bi=bh
bj=dl
goto ai
aj:Fn13744(m,b+104,G)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
bl= *_i32(a,uint32(b)+104)
dp= *_i32(a,uint32(bl)+16)
bm=bl
bn=dp
goto ak
am:bq=bp
goto an
ao:ai=br
aG:dt= *_i32(a,uint32(ai))
if dt==o{goto q
}
bt=ai+4
if uint32(bt)<uint32(bs){ai=bt
goto aG
}
goto ap
v:ak=bu
aH:dw= *_i32(a,uint32(ak))
if dw==p{goto k
}
bw=ak+4
if uint32(bw)<uint32(bv){ak=bw
goto aH
}
goto l
goto l
}
func Fn14968(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var P,cu,n,at,au,h,av,Q,R,aw,o,s,p,ax,ay,S int32
var A,az,aA,aB,cv,aC,aD,aE,cw,aF,aG,aH,cx,aI,aJ,aK int32
var cy,T,aL,aM,B,aN,aO,cz,aP,aQ,aR,aS,aT,aU,aV,U int32
var V,cA,aW,aX,aY,j,aZ,a0,a1,C,a2,i,W,cB,a3,a4 int32
var cC,a5,cD,a6,cE,a7,X,a8,a9,ba,D,Y,cF,bb,bc,E int32
var F,q,G,cG,w,bd,be,x,cH,bf,bg,cI,cJ,bh,bi,cK int32
var cL,bj,bk,cM,Z,r,bl,bm,aa,ab,cN,bn,bo,bp,y,bq int32
var cO,ac,br,bs,ad,cP,bt,bu,cQ,bv,ae,z,bw,cR,t,g int32
var e,f,b,af,bx,u,by,bz,bA,bB,v,ag,bC,bD,bE,ah int32
var bF,bG,bH,bI,bJ,bK,H,ai,bL,bM,bN,aj,bO,bP,bQ,bR int32
var bS,ak,k,bT,bU,bV,bW,bX,bY,al,bZ,b0,I,b1,b2,b3 int32
var l,am,J,cS,b4,cT,cU,b5,cV,K,b6,b7,b8,an,L,cW int32
var ao,b9,ca,cb,cc,cd,ce,N,ap,cf,d,cg,ch,ci,cj,aq int32
var O,ck,cl,cm int32
var ar,cX,cn,co,cp,cY,cq,cZ,cr,as,c0,cs,ct,c1,c2,c3 int64
var c int64
P=0
cu=m.G0
n=cu-16
m.G0=n
*_i32(a,uint32(n)+12)=P
*_i32(a,uint32(n)+8)=P
at=l3+1236
au=Fn14795(m,at,l3,n+8,n+12,l1,l2,l3+104)
a=m.M
if uint32(au)<=4294967176{goto e
}
f:cm=au
g:m.G0=n+16
return cm
e:h= *_i32(a,uint32(n)+8)
av=10
Q= *_i32(a,uint32(l0))
R=Q&255
if uint32(av)<=uint32(R){goto h
}
aw=R
i:o=aw+1
s= *_i32(a,uint32(n)+12)
if uint32(o)<uint32(s){goto j
}
if uint32(o)<=uint32(s){j=o
goto b
}
p=o-s
if h==0{goto c
}
ax=h&3
ay=0
if 4<=uint32(h){goto k
}
aL=ay
l:aM=ax
B=aL+l3+1236
m:aN=int32(*_u8(a,uint32(B)))
if aN!=0{goto n
}
aO=0
o:cz=aO+aN
*_u8(a,uint32(B))=uint8(cz)
aP=1
aQ=aM-aP
if aQ!=0{aM=aQ
B=B+aP
goto m
}
c:if s!=0{goto p
}
q:aY=p<<2
if aY==0{j=o
goto b
}
base.MemoryFill(m,l3+4,int32(0),aY)
j=o
b:if uint32(R+1)<uint32(j){cm= -44
goto g
}
*_i32(a,uint32(l0))=Q&-16776961|j<<16&16711680
aZ=j+1
a0=3
a1=aZ&a0
C=0
if uint32(a0)<=uint32(j){goto r
}
a8=C
a9=C
s:ba=a1
D=l3+a8<<2
Y=a9
t: *_i32(a,uint32(D+52))=Y
cF= *_i32(a,uint32(D))
bb=ba-1
if bb!=0{ba=bb
D=D+4
Y=cF+Y
goto t
}
u:bc=0
if 4<=h{goto v
}
r=bc
w:if h<=r{goto d
}
bl=1
bm=r+bl
aa=l3+52
ab=l3+980
if(h-r)&bl!=0{goto x
}
bp=r
y:if bm==h{goto d
}
y=bp
z:bq=l3+y
cO=int32(*_u8(a,uint32(bq+1236)))
ac=2
br=aa+cO<<(uint(ac)%32)
bs= *_i32(a,uint32(br))
ad=1
*_i32(a,uint32(br))=bs+ad
*_u8(a,uint32(ab+bs))=uint8(y)
cP=int32(*_u8(a,uint32(bq+1237)))
bt=aa+cP<<(uint(ac)%32)
bu= *_i32(a,uint32(bt))
*_i32(a,uint32(bt))=bu+ad
cQ=y+ad
*_u8(a,uint32(bu+ab))=uint8(cQ)
bv=y+ac
if h!=bv{y=bv
goto z
}
d:ae=l0+4
z=l3+980
bw=1
cR= *_i32(a,uint32(l3))
t=bw
g=cR
e=P
A:f=j+bw-t
b= *_i32(a,uint32(l3+t<<2))
af=1
bx=af<<(uint(t)%32)
u=bx>>(uint(af)%32)
by=u-af
if u&by!=0{goto B
}
switch base.I32_ctz(u){case 0:goto C
case 1:goto D
case 2:goto E
case 3:goto F
default:}
B:if b<=0{goto a
}
if u<=0{goto a
}
ca=1
cb=4
cc=int32(uint32(by)>>(uint(cb)%32))+ca
cd=cc&3
ce=cc&536870908
N=l0+e<<(uint(ca)%32)
ap=0
G:c3=int64(*_u8(a,uint32(ap+(g+z))))
c=(c3<<8|base.I64_extend_i32_u(f&255))*281479271743489
cf=0
if base.B2i32(uint32(u)<49)==cf{goto H
}
cj=cf
I:aq=0
J:O=N+cj<<1+aq
*_i64(a,uint32(O+28))=c
*_i64(a,uint32(O+20))=c
*_i64(a,uint32(O+12))=c
*_i64(a,uint32(O+4))=c
ck=aq+32
if cd<<5!=ck{aq=ck
goto J
}
K:cl=ap+1
if cl!=b{N=int32(int64(N)+int64(bx))
ap=cl
goto G
}
a:if j!=t{t=t+1
g=b+g
e=b*u+e
goto A
}
goto f
h:aw=av
goto i
j:j=s
goto b
k:S=ay
L:A=S+l3
az=A+1236
aA=int32(*_u8(a,uint32(az)))
if aA!=0{goto M
}
aB=0
N:cv=aB+aA
*_u8(a,uint32(az))=uint8(cv)
aC=A+1237
aD=int32(*_u8(a,uint32(aC)))
if aD!=0{goto O
}
aE=0
P:cw=aE+aD
*_u8(a,uint32(aC))=uint8(cw)
aF=A+1238
aG=int32(*_u8(a,uint32(aF)))
if aG!=0{goto Q
}
aH=0
R:cx=aH+aG
*_u8(a,uint32(aF))=uint8(cx)
aI=A+1239
aJ=int32(*_u8(a,uint32(aI)))
if aJ!=0{goto S
}
aK=0
T:cy=aK+aJ
*_u8(a,uint32(aI))=uint8(cy)
T=S+4
if h&-4!=T{S=T
goto L
}
if ax==0{goto c
}
aL=T
goto l
M:aB=p
goto N
O:aE=p
goto P
Q:aH=p
goto R
S:aK=p
goto T
n:aO=p
goto o
p:aR=10
aS=Q&255
if uint32(aR)<=uint32(aS){goto U
}
aT=aS
V:aU=2
aV=o
U=l3+s<<(uint(aU)%32)
V=aT<<(uint(aU)%32)+l3+4
W:cA= *_i32(a,uint32(U))
*_i32(a,uint32(V))=cA
aW=4
aX=aV-1
if uint32(p)<uint32(aX){aV=aX
U=U-aW
V=V-aW
goto W
}
goto q
U:aT=aR
goto V
r:a2=C
i=l3
W=C
X: *_i32(a,uint32(i+52))=W
cB= *_i32(a,uint32(i))
a3=cB+W
*_i32(a,uint32(i+56))=a3
a4=4
cC= *_i32(a,uint32(i+a4))
a5=cC+a3
*_i32(a,uint32(i+60))=a5
cD= *_i32(a,uint32(i+8))
a6=cD+a5
*_i32(a,uint32(i- -64))=a6
cE= *_i32(a,uint32(i+12))
a7=cE+a6
X=a2+a4
if aZ&-4!=X{a2=X
i=i+16
W=a7
goto X
}
if a1==0{goto u
}
a8=X
a9=a7
goto s
v:E=l3+52
F=l3+980
q=bc
Y:G=l3+q
cG=int32(*_u8(a,uint32(G+1236)))
w=2
bd=E+cG<<(uint(w)%32)
be= *_i32(a,uint32(bd))
x=1
*_i32(a,uint32(bd))=be+x
*_u8(a,uint32(F+be))=uint8(q)
cH=int32(*_u8(a,uint32(G+1237)))
bf=E+cH<<(uint(w)%32)
bg= *_i32(a,uint32(bf))
*_i32(a,uint32(bf))=bg+x
cI=q+x
*_u8(a,uint32(F+bg))=uint8(cI)
cJ=int32(*_u8(a,uint32(G+1238)))
bh=E+cJ<<(uint(w)%32)
bi= *_i32(a,uint32(bh))
*_i32(a,uint32(bh))=bi+x
cK=q+w
*_u8(a,uint32(F+bi))=uint8(cK)
cL=int32(*_u8(a,uint32(G+1239)))
bj=E+cL<<(uint(w)%32)
bk= *_i32(a,uint32(bj))
*_i32(a,uint32(bj))=bk+x
cM=q+3
*_u8(a,uint32(bk+F))=uint8(cM)
Z=q+4
if Z<h-3{q=Z
goto Y
}
r=Z
goto w
x:cN=int32(*_u8(a,uint32(r+at)))
bn=aa+cN<<2
bo= *_i32(a,uint32(bn))
*_i32(a,uint32(bn))=bo+1
*_u8(a,uint32(ab+bo))=uint8(r)
bp=bm
goto y
C:if b<=0{goto a
}
b2=b&3
b3=0
if 4<=uint32(b){goto Z
}
b6=b3
b7=e
aa:b8=b2
an=z+(b6+g)
L=l0+5+b7<<1
ab:cW=int32(*_u8(a,uint32(an)))
*_u8(a,uint32(L))=uint8(cW)
ao=1
*_u8(a,uint32(L-ao))=uint8(f)
b9=b8-ao
if b9!=0{b8=b9
an=an+ao
L=L+2
goto ab
}
goto a
D:if b<=0{goto a
}
bQ=0
if b!=1{goto ac
}
bZ=e
b0=bQ
ad:I=ae+bZ<<1
b1=int32(*_u8(a,uint32(g+z+b0)))
*_u8(a,uint32(I)+1)=uint8(b1)
*_u8(a,uint32(I))=uint8(f)
*_u8(a,uint32(I+3))=uint8(b1)
*_u8(a,uint32(I+2))=uint8(f)
goto a
E:if b<=0{goto a
}
as=base.I64_extend_i32_u(f&255)
bI=0
if b!=1{goto ae
}
bO=e
bP=bI
af:c2=int64(*_u8(a,uint32(g+z+bP)))
*_i64(a,uint32(ae+bO<<1))=(c2<<8|as)*281479271743489
goto a
F:if b<=0{goto a
}
ar=base.I64_extend_i32_u(f&255)
bz=0
if b!=1{goto ag
}
bF=e
bG=bz
ah:bH=ae+bF<<1
cZ=int64(*_u8(a,uint32(g+z+bG)))
cr=(cZ<<8|ar)*281479271743489
*_i64(a,uint32(bH)+8)=cr
*_i64(a,uint32(bH))=cr
goto a
ag:bA=1
bB=e
v=l0+28+e<<(uint(bA)%32)
ag=bz
ai:bC=16
bD=ag+(l3+g)
cX=int64(*_u8(a,uint32(bD+980)))
cn=8
co=281479271743489
cp=(cX<<(uint(cn)%64)|ar)*co
*_i64(a,uint32(v-bC))=cp
*_i64(a,uint32(v-24))=cp
cY=int64(*_u8(a,uint32(bD+981)))
cq=(cY<<(uint(cn)%64)|ar)*co
*_i64(a,uint32(v))=cq
*_i64(a,uint32(v-8))=cq
bE=bB+bC
ah=ag+2
if b&2147483646!=ah{bB=bE
v=v+32
ag=ah
goto ai
}
if b&bA==0{goto a
}
bF=bE
bG=ah
goto ah
ae:bJ=1
bK=e
H=l0+12+e<<(uint(bJ)%32)
ai=bI
aj:bL=8
bM=ai+(l3+g)
c0=int64(*_u8(a,uint32(bM+980)))
cs=8
ct=281479271743489
*_i64(a,uint32(H-bL))=(c0<<(uint(cs)%64)|as)*ct
c1=int64(*_u8(a,uint32(bM+981)))
*_i64(a,uint32(H))=(c1<<(uint(cs)%64)|as)*ct
bN=bK+bL
aj=ai+2
if b&2147483646!=aj{bK=bN
H=H+16
ai=aj
goto aj
}
if b&bJ==0{goto a
}
bO=bN
bP=aj
goto af
ac:bR=1
bS=e
ak=bQ
k=l0+e<<(uint(bR)%32)
ak:bT=ak+(l3+g)
bU=int32(*_u8(a,uint32(bT+980)))
*_u8(a,uint32(k+7))=uint8(bU)
*_u8(a,uint32(k+6))=uint8(f)
*_u8(a,uint32(k+5))=uint8(bU)
bV=4
*_u8(a,uint32(k+bV))=uint8(f)
bW=int32(*_u8(a,uint32(bT+981)))
*_u8(a,uint32(k+11))=uint8(bW)
*_u8(a,uint32(k+10))=uint8(f)
*_u8(a,uint32(k+9))=uint8(bW)
bX=k+8
*_u8(a,uint32(bX))=uint8(f)
bY=bS+bV
al=ak+2
if b&2147483646!=al{bS=bY
ak=al
k=bX
goto ak
}
if b&bR==0{goto a
}
bZ=bY
b0=al
goto ad
Z:l=l0+e<<1
am=b3
al:J=am+(l3+g)
cS=int32(*_u8(a,uint32(J+980)))
*_u8(a,uint32(l+5))=uint8(cS)
b4=4
*_u8(a,uint32(l+b4))=uint8(f)
cT=int32(*_u8(a,uint32(J+981)))
*_u8(a,uint32(l+7))=uint8(cT)
*_u8(a,uint32(l+6))=uint8(f)
cU=int32(*_u8(a,uint32(J+982)))
*_u8(a,uint32(l+9))=uint8(cU)
b5=l+8
*_u8(a,uint32(b5))=uint8(f)
cV=int32(*_u8(a,uint32(J+983)))
*_u8(a,uint32(l+11))=uint8(cV)
*_u8(a,uint32(l+10))=uint8(f)
K=am+b4
if b&2147483644!=K{l=b5
am=K
goto al
}
if b2==0{goto a
}
b6=K
b7=K+e
goto aa
H:d=N
cg=ce
am: *_i64(a,uint32(d+124))=c
*_i64(a,uint32(d+116))=c
*_i64(a,uint32(d+108))=c
*_i64(a,uint32(d+100))=c
*_i64(a,uint32(d+92))=c
*_i64(a,uint32(d+84))=c
*_i64(a,uint32(d+76))=c
*_i64(a,uint32(d+68))=c
*_i64(a,uint32(d+60))=c
*_i64(a,uint32(d+52))=c
*_i64(a,uint32(d+44))=c
*_i64(a,uint32(d+36))=c
*_i64(a,uint32(d+28))=c
*_i64(a,uint32(d+20))=c
*_i64(a,uint32(d+12))=c
ch=4
*_i64(a,uint32(d+ch))=c
ci=cg-ch
if ci!=0{d=d+128
cg=ci
goto am
}
if cd==0{goto K
}
cj=ce<<(uint(cb)%32)
goto I
}
func Fn15103(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var n,ef,eg,eh,b,bN,bO,bP,bQ,bR,T,au,av,bS,aw,bT int32
var bU,o,ax,B,ay,az,bV,bW,bX,bY,bZ,b0,b1,b2,aA,b3 int32
var b4,aB,b5,b6,b7,b8,U,aC,b9,ca,aD,cb,cc,cd,ce,aE int32
var cf,cg,p,ch,V,aF,aG,aH,ci,W,cj,ck,g,ei,X,aI int32
var ej,aJ,cl,aK,cm,aL,cn,C,h,co,cp,aM,q,aN,D,cq int32
var aO,cr,cs,Y,Z,ct,cu,ek,cv,el,E,aP,aQ,cw,em,aR int32
var en,cx,F,aS,cy,eo,cz,cA,ep,aa,cB,eq,cC,r,s,cD int32
var er,ab,aT,cE,es,ac,aU,cF,et,cG,aV,i,t,eu,ad,cH int32
var cI,aW,ae,aX,aY,cJ,aZ,cK,cL,a0,G,a1,a2,a3,cM,cN int32
var cO,a4,cP,a5,cQ,cR,cS,cT,a6,cU,cV,cW,cX,cY,a7,cZ int32
var c0,c1,a8,c2,c3,c4,a9,c5,c6,c7,c8,af,ba,bb,c9,bc int32
var ag,ev,ew,bd,da,be,db,bf,H,dc,j,dd,de,bg,u,bh int32
var I,df,bi,dg,dh,ah,ai,di,dj,ex,dk,ey,J,bj,bk,dl int32
var ez,bl,eA,dm,K,bm,dn,eB,do,dp,eC,aj,dq,eD,dr,v int32
var w,ds,eE,ak,bn,dt,al,eF,am,du,bo,eG,x,eH,bp,dv int32
var L,dw,eI,dx,dy,an,eJ,dz,ao,dA,dB,bq,eK,dC,dD,ap int32
var eL,dE,dF,eM,dG,dH,eN,eO,eP,br,dI,eQ,bs,bt,bu,dJ int32
var aq,dK,bv,dL,ar,dM,c,l,bw,dN,dO,y,bx,eR,dP,by int32
var N,dQ,dR,dS,dT,bz,as,eS,e,eT,bA,eU,bB,O,eV,dU int32
var dV,eW,eX,dW,bC,P,Q,bD,dX,dY,bE,z,eY,dZ,bF,R int32
var d0,d1,d2,d3,bG,bH,at,eZ,f,e0,bI,e1,k,bJ,e2,d4 int32
var e3,e4,e5,d5,d6,e6,e7,d7,bK,bL,e8,S,e9,d8,d9,ea int32
var A,fa,eb,fb,ec,ed,ee,fc,bM,d int32
var fd,fe int64
n=0
ef=m.G0
eg=m.G4
if ef-eg<65536{goto F
}
eh=m.G0
b=eh-16
m.G0=b
bN=0
*_i32(a,uint32(b)+4)=bN
if l0==bN{d=n
goto a
}
if l2==0{d=n
goto a
}
if l1==0{goto G
}
bW= *_i32(a,uint32(l0)+24)
bX=base.I32_rotl(bW,int32(15))
bY=bW^15104
bZ=0
b0=int32(*_u8(a,uint32(l1)))
if b0!=0{goto H
}
b7=bY
b8=bX
U=n
I: *_i32(a,uint32(b)+8)=U
aC=b7*9+522
b9=base.I32_rotl(aC+b8,int32(7))*5
ca=int32(*_u8(a,uint32(l2)))
if ca!=0{goto J
}
p=bZ
ch=aC
V=b9
K: *_i32(a,uint32(b)+12)=p
aF=0
if 1073741823<uint32(p){d=aF
goto a
}
if uint32(p^1073741823)<=uint32(U){d=aF
goto a
}
aG=ch^V+base.I32_rotl(V,int32(14))
aH=aG^V+base.I32_rotl(aG,int32(26))
ci=aH^aG+base.I32_rotl(aH,int32(5))
W=p
cj=ci^aH+base.I32_rotl(ci,int32(24))
ck=aF
g=p+U+1
L:ei= *_i32(a,uint32(l0)+28)
if uint32(ei-1)<uint32(g){d=ck
goto a
}
X=cj| -2147483648
aI= *_i32(a,uint32(l0)+8)
if aI==0{goto M
}
ej= *_i32(a,uint32(l0)+4)
aJ=aI-1
cl=aJ&X
aK=ej+cl<<3
cm= *_i32(a,uint32(aK))
if cm!=0{goto N
}
ac=aI
aU=aK
O:cF=0
*_i32(a,uint32(b)+4)=cF
et= *_i32(a,uint32(l0)+12)
if uint32(et+1)<=uint32(int32(uint32(ac)>>3)*7){aV=aU
i=cF
goto m
}
cG=0
if ac<cG{d=cG
goto a
}
aV=aU
i=ac<<1
m:t= *_i32(a,uint32(l0)+20)
if t==0{goto n
}
eu= *_i32(a,uint32(t)+8)
if eu==0{goto n
}
ad= *_i32(a,uint32(t)+24)
if l1==0{goto P
}
cN=base.I32_rotl(ad,int32(15))
cO=ad^15104
a4=0
cP=int32(*_u8(a,uint32(l1)))
if cP==a4{goto Q
}
a5=0
cQ=cP
cR=cO
cS=cN
R:cT=a5+1
a6=(cR+cQ&255)*9
cU=base.I32_rotl(a6+cS,int32(7))*5
cV=int32(*_u8(a,uint32(a5+(l1+1))))
if cV!=0{a5=cT
cQ=cV
cR=a6
cS=cU
goto R
}
cW=cT
cX=a6
cY=cU
S: *_i32(a,uint32(b+8))=cW
a7=cX*9+522
cZ=base.I32_rotl(a7+cY,int32(7))*5
c0=int32(*_u8(a,uint32(l2)))
if c0!=0{goto T
}
c7=a4
c8=a7
af=cZ
U: *_i32(a,uint32(b+12))=c7
ba=c8^af+base.I32_rotl(af,int32(14))
bb=ba^af+base.I32_rotl(ba,int32(26))
c9=bb^ba+base.I32_rotl(bb,int32(5))
bc=c9^bb+base.I32_rotl(c9,int32(24))| -2147483648
V:ag=b+4
ev= *_i32(a,uint32(t)+4)
ew= *_i32(a,uint32(t)+8)
bd=ew-1
da=bd&bc
be=ev+da<<3
db= *_i32(a,uint32(be))
if db==0{goto W
}
bf=0
H=be
dc=db
X:if bc!=dc{goto f
}
j= *_i32(a,uint32(H)+4)
if l1==0{goto Y
}
J=0
if l1==J{goto Z
}
if l2==0{v=J
goto b
}
if j==0{v=J
goto b
}
eA=int32(*_u8(a,uint32(l1)))
dm=eA
K=j
bm=l1+1
aa:dn=dm&255
eB=int32(*_u8(a,uint32(K)))
if dn!=eB{v=J
goto b
}
if dn!=0{goto ab
}
ac:eC=int32(*_u8(a,uint32(K+1)))
if eC!=58{v=J
goto b
}
aj=0
ad:dq=int32(*_u8(a,uint32(l2+aj)))
eD=int32(*_u8(a,uint32(aj+K+2)))
if dq!=eD{goto ae
}
dr=1
if dq!=0{aj=aj+dr
goto ad
}
v=dr
b:w=v
c:if w==0{goto f
}
*_i32(a,uint32(ag))=1
al=H
h:eF= *_i32(a,uint32(b)+4)
if eF!=0{d=al
goto a
}
n:am=0
if l4==am{d=am
goto a
}
if i==0{c=aV
goto i
}
du= -1
if 536870911<uint32(i){br=du
goto o
}
bo=i<<3
eG= *(*int32)(unsafe.Add(a,_consts[117]))
x=m.T0[eG].(func(*base.Module,int32)int32)(m,bo)
a=m.M
eH=m.ExcPending
if eH!=0{goto g
}
if x==0{br=du
goto o
}
if bo!=0{goto af
}
ag:bp= *_i32(a,uint32(l0)+8)
if bp!=0{goto ah
}
ai: *_i32(a,uint32(l0)+8)=i
*_i32(a,uint32(l0)+4)=x
br=0
o:if br!=0{d=am
goto a
}
dI= *_i32(a,uint32(l0)+4)
eQ= *_i32(a,uint32(l0)+8)
bs=eQ-1
bt=bs&X
bu=dI+bt<<3
dJ= *_i32(a,uint32(bu))
if dJ==0{c=bu
goto i
}
aq=0
dK=dJ
bv=bu
aj:if uint32((aq+bt-dK)&bs)<uint32(aq){c=bv
goto i
}
dL=aq+1
if(dL+bt)&bs!=0{goto ak
}
ar=dI
al:dM= *_i32(a,uint32(ar))
if dM!=0{aq=dL
dK=dM
bv=ar
goto aj
}
c=ar
i:if l1==0{goto am
}
P= *_i32(a,uint32(b)+8)
Q= *_i32(a,uint32(b)+12)
bD=0
dX= *_i32(a,uint32(l0)+16)
if dX==bD{goto p
}
dY=bD
bE=bD
z=dX
an:eY= *_i32(a,uint32(z)+8)
dZ= *_i32(a,uint32(z)+4)
if uint32(P+Q+1)<uint32(eY-dZ){k=z
bJ=dZ
goto q
}
bF= *_i32(a,uint32(z)+12)
if uint32(bE)<uint32(bF){goto ao
}
R=bE
ap:d0=dY+bF
d1= *_i32(a,uint32(z))
if d1!=0{dY=d0
bE=R
z=d1
goto an
}
d2= *_i32(a,uint32(l0)+28)
if d2==0{goto r
}
if uint32(d0)<=uint32(d2){goto r
}
bK=0
s:bL=bK
aq:if bL==0{d=am
goto a
}
e8= *_i32(a,uint32(c))
if e8==0{goto t
}
S= *_i32(a,uint32(l0)+4)
e9= *_i32(a,uint32(l0)+8)
d8=S+e9<<3
d9=c
ar:ea=d9+8
if uint32(ea)<uint32(d8){goto as
}
A=S
at:fa= *_i32(a,uint32(A))
if fa!=0{d9=A
goto ar
}
if uint32(A)<uint32(c){goto au
}
ed=A
av:ee=ed-c
if ee==0{goto t
}
base.MemoryCopy(m,c+8,c,ee)
t: *_i32(a,uint32(c)+4)=bL
*_i32(a,uint32(c))=X
fc= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=fc+1
bM=c
u:d=bM
a:m.G0=b+16
return d
F:base.Wasm_trap_unreachable()
for{}
G:bO= *_i32(a,uint32(l0)+24)
bP=base.I32_rotl(bO,int32(15))
bQ=bO^15104
if l3==0{goto aw
}
bR=l3|l3>>31
T=0
au=bQ
av=bP
ax:bS=int32(*_u8(a,uint32(l2+T)))
if bS==0{o=T
ax=au
B=av
goto v
}
aw=(bS+au)*9
bT=base.I32_rotl(aw+av,int32(7))*5
bU=T+1
if bR!=bU{T=bU
au=aw
av=bT
goto ax
}
o=bR
ax=aw
B=bT
v: *_i32(a,uint32(b)+12)=o
if 1073741823<uint32(o){d=n
goto a
}
ay=ax^B+base.I32_rotl(B,int32(14))
az=ay^B+base.I32_rotl(ay,int32(26))
bV=az^ay+base.I32_rotl(az,int32(5))
W=o
cj=bV^az+base.I32_rotl(bV,int32(24))
ck=n
g=o
goto L
aw:o=0
ax=bQ
B=bP
goto v
H:b1=bY
b2=bX
aA=n
b3=b0
ay:b4=aA+1
aB=(b1+b3&255)*9
b5=base.I32_rotl(aB+b2,int32(7))*5
b6=int32(*_u8(a,uint32(aA+(l1+1))))
if b6!=0{b1=aB
b2=b5
aA=b4
b3=b6
goto ay
}
b7=aB
b8=b5
U=b4
goto I
J:aD=bZ
cb=aC
cc=b9
cd=ca
az:ce=aD+1
aE=(cb+cd&255)*9
cf=base.I32_rotl(aE+cc,int32(7))*5
cg=int32(*_u8(a,uint32(aD+(l2+1))))
if cg!=0{aD=ce
cb=aE
cc=cf
cd=cg
goto az
}
p=ce
ch=aE
V=cf
goto K
M:aV=0
i=8
goto m
N:aL=0
cn=cm
C=aK
aA:if cn!=X{goto j
}
h= *_i32(a,uint32(C)+4)
if l1==0{goto aB
}
E=0
if l1==E{goto aC
}
if l2==0{r=E
goto d
}
if h==0{r=E
goto d
}
en=int32(*_u8(a,uint32(l1)))
cx=en
F=h
aS=l1+1
aD:cy=cx&255
eo=int32(*_u8(a,uint32(F)))
if cy!=eo{r=E
goto d
}
if cy!=0{goto aE
}
aF:ep=int32(*_u8(a,uint32(F+1)))
if ep!=58{r=E
goto d
}
aa=0
aG:cB=int32(*_u8(a,uint32(l2+aa)))
eq=int32(*_u8(a,uint32(aa+F+2)))
if cB!=eq{goto aH
}
cC=1
if cB!=0{aa=aa+cC
goto aG
}
r=cC
d:s=r
e:if s!=0{bM=C
goto u
}
j:cD=aL+(cl+1)
if cD&aJ!=0{goto aI
}
er= *_i32(a,uint32(l0)+4)
ab=er
aJ:aT= *_i32(a,uint32(ab))
if aT!=0{goto aK
}
aL:es= *_i32(a,uint32(l0)+8)
ac=es
aU=ab
goto O
aB:if g==0{goto aM
}
co=int32(*_u8(a,uint32(h)))
if co==0{goto aN
}
cp=1
aM=h+cp
q=l2
aN=g-cp
D=co
aO:cq=int32(*_u8(a,uint32(q)))
if D!=cq{Y=q
Z=D
goto k
}
if cq==0{Y=q
Z=D
goto k
}
if aN==0{Y=q
Z=D
goto k
}
aO=1
cr=q+aO
cs=int32(*_u8(a,uint32(aM)))
if cs!=0{aM=aM+aO
q=cr
aN=aN-aO
D=cs
goto aO
}
Y=cr
Z=0
k:ct=Y
cu=Z
aP:ek=int32(*_u8(a,uint32(ct)))
cv=cu-ek
aQ:if cv!=0{goto j
}
el=int32(*_u8(a,uint32(h+g)))
if el!=0{goto j
}
bM=C
goto u
aM:cv=0
goto aQ
aN:ct=l2
cu=0
goto aP
aC:if l2==h{goto aR
}
if l2==0{goto aS
}
if h==0{goto aT
}
aP=l2
aQ=h
aU:cw=int32(*_u8(a,uint32(aP)))
em=int32(*_u8(a,uint32(aQ)))
if cw==em{goto aV
}
s=0
goto e
aR:s=1
goto e
aS:s=0
goto e
aT:s=0
goto e
aV:aR=1
if cw!=0{aP=aP+aR
aQ=aQ+aR
goto aU
}
r=aR
goto d
aE:cz=1
cA=int32(*_u8(a,uint32(aS)))
if cA!=0{cx=cA
F=F+cz
aS=aS+cz
goto aD
}
goto aF
aH:s=0
goto e
aI:ab=C+8
goto aJ
aK:cE=aL+1
if uint32(cE)<=uint32((cD-aT)&aJ){aL=cE
cn=aT
C=ab
goto aA
}
goto aL
P:cH=base.I32_rotl(ad,int32(15))
cI=ad^15104
aW=0
if W==aW{a0=aW
G=cH
a1=cI
goto w
}
ae=aW
aX=cH
aY=cI
aW:cJ=int32(*_u8(a,uint32(l2+ae)))
if cJ==0{a0=ae
G=aX
a1=aY
goto w
}
aZ=(cJ+aY)*9
cK=base.I32_rotl(aZ+aX,int32(7))*5
cL=ae+1
if W!=cL{ae=cL
aX=cK
aY=aZ
goto aW
}
a0=W
G=cK
a1=aZ
w: *_i32(a,uint32(b+12))=a0
a2=G^a1+base.I32_rotl(G,int32(14))
a3=a2^G+base.I32_rotl(a2,int32(26))
cM=a3^a2+base.I32_rotl(a3,int32(5))
bc=cM^a3+base.I32_rotl(cM,int32(24))| -2147483648
goto V
Q:cW=0
cX=cO
cY=cN
goto S
T:c1=c0
a8=a4
c2=a7
c3=cZ
aX:c4=a8+1
a9=(c2+c1&255)*9
c5=base.I32_rotl(a9+c3,int32(7))*5
c6=int32(*_u8(a,uint32(a8+(l2+1))))
if c6!=0{c1=c6
a8=c4
c2=a9
c3=c5
goto aX
}
c7=c4
c8=a9
af=c5
goto U
W: *_i32(a,uint32(ag))=0
al=be
goto h
aY: *_i32(a,uint32(ag))=0
al=ak
goto h
f:ds=da+1+bf
if ds&bd!=0{goto aZ
}
eE= *_i32(a,uint32(t)+4)
ak=eE
a0:bn= *_i32(a,uint32(ak))
if bn!=0{goto a1
}
a2:goto aY
Y:if g==0{goto a3
}
dd=int32(*_u8(a,uint32(j)))
if dd==0{goto a4
}
de=1
bg=j+de
u=l2
bh=g-de
I=dd
a5:df=int32(*_u8(a,uint32(u)))
if I!=df{ah=u
ai=I
goto l
}
if df==0{ah=u
ai=I
goto l
}
if bh==0{ah=u
ai=I
goto l
}
bi=1
dg=u+bi
dh=int32(*_u8(a,uint32(bg)))
if dh!=0{bg=bg+bi
u=dg
bh=bh-bi
I=dh
goto a5
}
ah=dg
ai=0
l:di=ah
dj=ai
a6:ex=int32(*_u8(a,uint32(di)))
dk=dj-ex
a7:if dk!=0{goto f
}
ey=int32(*_u8(a,uint32(g+j)))
if ey!=0{goto f
}
*_i32(a,uint32(ag))=1
al=H
goto h
a3:dk=0
goto a7
a4:di=l2
dj=0
goto a6
Z:if l2==j{goto a8
}
if l2==0{goto a9
}
if j==0{goto ba
}
bj=l2
bk=j
bb:dl=int32(*_u8(a,uint32(bj)))
ez=int32(*_u8(a,uint32(bk)))
if dl==ez{goto bc
}
w=0
goto c
a8:w=1
goto c
a9:w=0
goto c
ba:w=0
goto c
bc:bl=1
if dl!=0{bj=bj+bl
bk=bk+bl
goto bb
}
v=bl
goto b
ab:do=1
dp=int32(*_u8(a,uint32(bm)))
if dp!=0{dm=dp
K=K+do
bm=bm+do
goto aa
}
goto ac
ae:w=0
goto c
aZ:ak=H+8
goto a0
a1:dt=bf+1
if uint32(dt)<=uint32((ds-bn)&bd){bf=dt
H=ak
dc=bn
goto X
}
goto a2
g:return 0
af:base.MemoryFill(m,x,int32(0),bo)
goto ag
ah:dv=3
L= *_i32(a,uint32(l0)+4)
dw=L+bp<<(uint(dv)%32)
eI= *_i32(a,uint32(L))
if eI==0{goto bd
}
dx=L
be:dy=dx+8
if uint32(dy)<uint32(dw){goto bf
}
an=L
bg:eJ= *_i32(a,uint32(an))
if eJ!=0{dx=an
goto be
}
dz=an
bh:ao=dz
dA=0
bi:dB= *_i32(a,uint32(ao))
if dB!=0{goto bj
}
bk:dF=ao+8
if uint32(dw)<=uint32(dF){goto bl
}
dG=dF
bm:dH=dA+1
if dH!=bp{ao=dG
dA=dH
goto bi
}
eN= *_i32(a,uint32(l0)+4)
eO= *(*int32)(unsafe.Add(a,_consts[118]))
m.T0[eO].(func(*base.Module,int32))(m,eN)
a=m.M
eP=m.ExcPending
if eP!=0{goto g
}
goto ai
bd:dz=L
goto bh
bf:an=dy
goto bg
bj:bq=x+(i-1)&dB<<3
eK= *_i32(a,uint32(bq))
if eK!=0{goto bn
}
dE=bq
bo:fd= *_i64(a,uint32(ao))
*_i64(a,uint32(dE))=fd
goto bk
bn:dC=bq
bp:dD=dC+8
if uint32(dD)<uint32(i<<(uint(dv)%32)+x){goto bq
}
ap=x
br:eL= *_i32(a,uint32(ap))
if eL!=0{dC=ap
goto bp
}
dE=ap
goto bo
bq:ap=dD
goto br
bl:eM= *_i32(a,uint32(l0)+4)
dG=eM
goto bm
ak:ar=bv+8
goto al
am:l= *_i32(a,uint32(b)+12)
bw=0
dN= *_i32(a,uint32(l0)+16)
if dN==bw{goto x
}
dO=bw
y=dN
bx=bw
bs:eR= *_i32(a,uint32(y)+8)
dP= *_i32(a,uint32(y)+4)
if uint32(l)<uint32(eR-dP){bB=dP
O=y
goto y
}
by= *_i32(a,uint32(y)+12)
if uint32(bx)<uint32(by){goto bt
}
N=bx
bu:dQ=dO+by
dR= *_i32(a,uint32(y))
if dR!=0{dO=dQ
y=dR
bx=N
goto bs
}
dS= *_i32(a,uint32(l0)+28)
if dS==0{goto z
}
if uint32(dQ)<=uint32(dS){goto z
}
bC=0
A:bL=bC
goto aq
B:bC=dW
goto A
y:if l!=0{goto bv
}
bw:eV= *_i32(a,uint32(O)+4)
dU=eV+l
dV=1
*_i32(a,uint32(O)+4)=dU+dV
eW=0
*_u8(a,uint32(dU))=uint8(eW)
eX= *_i32(a,uint32(O)+16)
*_i32(a,uint32(O)+16)=eX+dV
dW=bB
goto B
C:if uint32(int32(uint32(bz)>>2))<uint32(l){goto bx
}
as=bz
by:eS= *(*int32)(unsafe.Add(a,_consts[117]))
e=m.T0[eS].(func(*base.Module,int32)int32)(m,as+24)
a=m.M
eT=m.ExcPending
if eT!=0{goto g
}
if e==0{dW=0
goto B
}
*_i32(a,uint32(e)+16)=0
*_i32(a,uint32(e)+12)=as
bA=e+20
*_i32(a,uint32(e)+4)=bA
eU= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=e
*_i32(a,uint32(e))=eU
*_i32(a,uint32(e)+8)=bA+as
bB=bA
O=e
goto y
x:bz=1000
goto C
bt:N=by
goto bu
z:if N==0{goto x
}
if 1073741817<=uint32(N){goto bz
}
dT=N<<2
bA:bz=dT
goto C
bz:dT= -25
goto bA
bx:if 1073741816<uint32(l){bC=0
goto A
}
as=l<<2
goto by
bv:base.MemoryCopy(m,bB,l2,l)
goto bw
D:bK=d7
goto s
q:if P!=0{goto bB
}
bC:e2= *_i32(a,uint32(k)+4)
d4=e2+P
*_i32(a,uint32(k)+4)=d4+1
e3=58
*_u8(a,uint32(d4))=uint8(e3)
if Q!=0{goto bD
}
bE:e5= *_i32(a,uint32(k)+4)
d5=e5+Q
d6=1
*_i32(a,uint32(k)+4)=d5+d6
e6=0
*_u8(a,uint32(d5))=uint8(e6)
e7= *_i32(a,uint32(k)+16)
*_i32(a,uint32(k)+16)=e7+d6
d7=bJ
goto D
E:bH=P+Q+1
if uint32(int32(uint32(bG)>>2))<uint32(bH){goto bF
}
at=bG
bG:eZ= *(*int32)(unsafe.Add(a,_consts[117]))
f=m.T0[eZ].(func(*base.Module,int32)int32)(m,at+24)
a=m.M
e0=m.ExcPending
if e0!=0{goto g
}
if f==0{d7=0
goto D
}
*_i32(a,uint32(f)+16)=0
*_i32(a,uint32(f)+12)=at
bI=f+20
*_i32(a,uint32(f)+4)=bI
e1= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=f
*_i32(a,uint32(f))=e1
*_i32(a,uint32(f)+8)=at+bI
k=f
bJ=bI
goto q
p:bG=1000
goto E
ao:R=bF
goto ap
r:if R==0{goto p
}
if 1073741817<=uint32(R){goto bH
}
d3=R<<2
bI:bG=d3
goto E
bH:d3= -25
goto bI
bF:if 1073741816<uint32(bH){bK=0
goto s
}
at=bH<<2
goto bG
bB:base.MemoryCopy(m,bJ,l1,P)
goto bC
bD:e4= *_i32(a,uint32(k)+4)
base.MemoryCopy(m,e4,l2,Q)
goto bE
as:A=ea
goto at
au:eb=A-S
if eb!=0{goto bJ
}
bK:fb= *_i32(a,uint32(l0)+4)
ec=d8-8
fe= *_i64(a,uint32(ec))
*_i64(a,uint32(fb))=fe
ed=ec
goto av
bJ:base.MemoryCopy(m,S+8,S,eb)
goto bK
}
func Fn19612(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,fD,b,c,fE,fF,cA,R,ae,fG,fH,fI,e,cB,cC,cD int32
var cE,cF,cG,cH,cI,cJ,cK,cL,cM,cN,cO,cP,cQ,cR,cS,cT int32
var cU,cV,cW,cX,cY,cZ,c0,c1,c2,fJ,fK,aW,fL,c3,fM,E int32
var fN,fO,F,aX,fP,aY,aZ,c4,fQ,c5,c6,c7,a0,a1,fR,a2 int32
var c8,a3,a4,c9,fS,a5,a6,t,fT,fU,fV,a7,fW,fX,fY,fZ int32
var f0,f1,G,a8,f2,a9,ba,da,f3,db,dc,dd,bb,bc,f4,bd int32
var de,be,bf,df,f5,bg,dg,f6,f7,f8,f9,ga,gb,dh,di,dj int32
var gc,gd,ge,s,S,u,v,f,gf,af,gg,ag,bh,gh,gi,H int32
var bi,gj,bj,bk,dk,gk,dl,dm,dn,bl,bm,gl,bn,do,bo,bp int32
var dp,gm,ah,I,gn,gp,J,bq,gq,br,bs,dq,gr,dr,ds,dt int32
var bt,bu,gs,bv,du,bw,bx,dv,gt,by,dw,dx,gu,gv,gw,gx int32
var gy,dy,gz,gA,gB,gC,dz,dA,dB,gD,dC,gE,gF,gG,dD,gH int32
var gI,gJ,gK,dE,gL,gM,gN,dF,gO,gP,gQ,gR,gS,dG,gT,K int32
var gU,gV,L,bz,gW,bA,bB,dH,gX,dI,dJ,dK,bC,bD,gY,bE int32
var dL,bF,bG,dM,gZ,bH,w,g0,N,bI,g1,bJ,bK,dN,g2,dO int32
var dP,dQ,bL,bM,g3,bN,dR,bO,bP,dS,g4,ai,g5,g6,g7,dT int32
var g8,g9,ha,hb,hc,hd,he,hf,dU,hg,hh,hi,hj,bQ,bR,bS int32
var dV,dW,dX,bT,dY,bU,hk,hl,dZ,hm,hn,ho,hp,hq,aj,d0 int32
var hr,d1,d2,hs,ht,d3,hu,hv,hw,d4,hx,hy,d5,hz,hA,hB int32
var d6,hC,hD,hE,hF,d7,hG,hH,hI,d8,hJ,hK,hL,hM,hN,d9 int32
var hO,ea,hP,hQ,hR,eb,hS,hT,ec,hU,hV,hW,hX,bV,hY,ed int32
var hZ,ee,h0,h,h1,ef,T,ak,h2,h3,h4,U,eg,h5,eh,h6 int32
var g,bW,h7,h8,ei,ej,ek,d,h9,ia,el,x,al,ib,ic,id int32
var o,p,am,ie,ig,ih,q,O,an,y,ii,V,ao,em,ij,en int32
var ik,eo,ep,il,im,in,ap,eq,aq,ar,er,io,ip,iq,W,as int32
var es,ir,et,is,eu,ev,it,iu,iv,at,ew,iw,au,av,ex,ix int32
var iy,bX,bY,ey,ez,iz,iA,iB,X,eA,z,P,aw,A,iC,Y int32
var ax,eB,iD,eC,iE,eD,eE,iF,iG,iH,ay,eF,az,aA,eG,iI int32
var iJ,iK,Z,aB,eH,iL,eI,iM,eJ,eK,iN,iO,iP,aC,eL,iQ int32
var aD,aE,eM,iR,iS,bZ,b0,eN,eO,iT,iU,iV,aa,eP,B,b1 int32
var b2,b3,eQ,eR,eS,b4,eT,b5,b6,b7,b8,eU,eV,eW,b9,eX int32
var ca,cb,cc,cd,eY,eZ,e0,ce,e1,cf,cg,e2,e3,iW,e4,ch int32
var ci,cj,e5,e6,e7,ck,e8,cl,iX,iY,iZ,i0,i1,aF,i2,e9 int32
var fa,fb,fc,fd,i3,i4,i5,cm,i6,fe,i7,ff,cn,aG,i8,i9 int32
var ja,l,jb,Q,aH,C,jc,ab,aI,fg,jd,fh,je,fi,fj,jf int32
var jg,jh,aJ,fk,aK,aL,fl,ji,jj,jk,ac,aM,fm,jl,fn,jm int32
var fo,fp,jn,jo,jp,aN,fq,jq,aO,aP,fr,jr,js,co,cp,fs int32
var ft,jt,ju,jv,ad,fu,D,cq,cr,cs,fv,fw,fx,ct,fy,cu int32
var fz,jw,fA,fB,jx,jy,jz,jA,jB,jC,fC,jD,r,cv,cw,i int32
var j,k,jE,jF,jG,jH,cx,jI,cy,cz int32
var aQ,aR,aS,aT,aU,aV int64
_,_,_,_,_=fN,f0,gn,gU,i0
n=0
fD=m.G0
b=fD-192
m.G0=b
c=Fn19438(m,12038)
a=m.M
fE=m.ExcPending
if fE!=0{goto a
}
if c!=0{goto ag
}
ah:if c!=0{goto ai
}
Fn17928(m)
a=m.M
jG=m.ExcPending
if jG!=0{goto a
}
Fn17929(m,9124453,928,8572935)
a=m.M
jH=m.ExcPending
if jH!=0{goto a
}
cx=0
Fn17930(m,34,524303,cx,cx)
a=m.M
jI=m.ExcPending
if jI!=0{goto a
}
cy=b
cz=cx
u:m.G0=cy+192
return cz
a:return 0
ag: *_i32(a,uint32(c)+20)=12039
goto ah
ai:if l2==0{goto aj
}
fF= *_i32(a,uint32(l2))
cA=fF
ak:if 0<cA{goto al
}
am:h0=m.G0
h=h0-80
m.G0=h
if c!=0{goto an
}
Fn17928(m)
a=m.M
jB=m.ExcPending
if jB!=0{goto a
}
Fn17929(m,9124453,894,8872329)
a=m.M
jC=m.ExcPending
if jC!=0{goto a
}
fC=0
Fn17930(m,34,107,fC,fC)
a=m.M
jD=m.ExcPending
if jD!=0{goto a
}
r=n
c:m.G0=h+80
if r!=0{cy=b
cz=c
goto u
}
cv=b
cw=c
v:i=cv
j=0
k=cw
b:Fn18829(m,j,9124453,1079)
a=m.M
jE=m.ExcPending
if jE!=0{goto a
}
Fn19451(m,k,12040)
a=m.M
jF=m.ExcPending
if jF!=0{goto a
}
cy=i
cz=0
goto u
aj:cA= -1
goto ak
al:R=n
ao:ae=0
if l2==ae{e=ae
goto l
}
if R<0{e=ae
goto l
}
fG= *_i32(a,uint32(l2))
if fG<=R{e=ae
goto l
}
fH= *_i32(a,uint32(l2)+4)
fI= *_i32(a,uint32(fH+R<<2))
e=fI
l:cB= *_i32(a,uint32(e)+4)
cC=9389065
cD=Fn37997(m,cC)
a=m.M
cE=Fn38000(m,cB,cC,cD)
a=m.M
if cE!=0{goto ap
}
cF=int32(*_u8(a,uint32(cB+cD)))
cG=base.B2i32(cF!=46)&base.B2i32(cF!=0)
aq:if cG==0{goto ar
}
cH= *_i32(a,uint32(e)+4)
cI=9374174
cJ=Fn37997(m,cI)
a=m.M
cK=Fn38000(m,cH,cI,cJ)
a=m.M
if cK!=0{goto as
}
cL=int32(*_u8(a,uint32(cH+cJ)))
cM=base.B2i32(cL!=46)&base.B2i32(cL!=0)
at:if cM==0{goto au
}
cN= *_i32(a,uint32(e)+4)
cO=9272226
cP=Fn37997(m,cO)
a=m.M
cQ=Fn38000(m,cN,cO,cP)
a=m.M
if cQ!=0{goto av
}
cR=int32(*_u8(a,uint32(cN+cP)))
cS=base.B2i32(cR!=46)&base.B2i32(cR!=0)
aw:if cS==0{goto ax
}
cT= *_i32(a,uint32(e)+4)
cU=9272216
cV=Fn37997(m,cU)
a=m.M
cW=Fn38000(m,cT,cU,cV)
a=m.M
if cW!=0{goto ay
}
cX=int32(*_u8(a,uint32(cT+cV)))
cY=base.B2i32(cX!=46)&base.B2i32(cX!=0)
az:if cY!=0{goto aA
}
cZ=2
c0=24352368
c1=16
aB:c2= *_i32(a,uint32(e)+8)
if c2==0{goto aC
}
c3=Fn37980(m,c2,b+184,0)
a=m.M
fM=m.ExcPending
if fM!=0{goto a
}
*_i32(a,uint32(b)+140)=c3
E= *_i32(a,uint32(b)+184)
fN=9844178
fO=m.G0
F=fO-32
aQ=0
*_i64(a,uint32(F)+24)=aQ
*_i64(a,uint32(F)+16)=aQ
*_i64(a,uint32(F)+8)=aQ
*_i64(a,uint32(F))=aQ
aX=int32(*(*uint8)(unsafe.Add(a,_consts[119])))
if aX==0{goto aD
}
fP=int32(*(*uint8)(unsafe.Add(a,_consts[120])))
if fP!=0{goto aE
}
a4=0
aF:c9=a4+1
fS=int32(*_u8(a,uint32(E+a4)))
if fS==aX{a4=c9
goto aF
}
a5=c9-1
w:a6=a5+E
*_i32(a,uint32(b)+184)=a6
if uint32(c3)<=255{goto aG
}
aH:Fn17928(m)
a=m.M
fU=m.ExcPending
if fU!=0{goto a
}
Fn17929(m,9124453,978,8572935)
a=m.M
fV=m.ExcPending
if fV!=0{goto a
}
a7=0
Fn17930(m,34,164,a7,a7)
a=m.M
fW=m.ExcPending
if fW!=0{goto a
}
fX= *_i32(a,uint32(e)+4)
fY= *_i32(a,uint32(e)+8)
*_i32(a,uint32(b)+124)=fY
*_i32(a,uint32(b)+120)=9358681
*_i32(a,uint32(b)+116)=fX
*_i32(a,uint32(b)+112)=9358730
Fn17926(m,4,b+112)
a=m.M
fZ=m.ExcPending
if fZ!=0{goto a
}
i=b
j=a7
k=c
goto b
x:if f==0{cv=b
cw=c
goto v
}
gf=Fn37990(m,f,8498361)
a=m.M
if gf==0{goto aI
}
gi=m.G0
H=gi-32
aS=0
*_i64(a,uint32(H)+24)=aS
*_i64(a,uint32(H)+16)=aS
*_i64(a,uint32(H)+8)=aS
*_i64(a,uint32(H))=aS
bi=int32(*_u8(a,uint32(v)))
if bi==0{goto aJ
}
gj=int32(*_u8(a,uint32(v)+1))
if gj!=0{goto aK
}
bp=0
aL:dp=bp+1
gm=int32(*_u8(a,uint32(f+bp)))
if gm==bi{bp=dp
goto aL
}
ah=dp-1
y:I=ah+f
gn=9844178
gp=m.G0
J=gp-32
aT=0
*_i64(a,uint32(J)+24)=aT
*_i64(a,uint32(J)+16)=aT
*_i64(a,uint32(J)+8)=aT
*_i64(a,uint32(J))=aT
bq=int32(*(*uint8)(unsafe.Add(a,_consts[119])))
if bq==0{goto aM
}
gq=int32(*(*uint8)(unsafe.Add(a,_consts[120])))
if gq!=0{goto aN
}
bx=0
aO:dv=bx+1
gt=int32(*_u8(a,uint32(I+bx)))
if gt==bq{bx=dv
goto aO
}
by=dv-1
z:dw=by+ah
dx=int32(*_u8(a,uint32(f+dw)))
gu=0
*_u8(a,uint32(I))=uint8(gu)
gv=Fn19798(m,b+160,f)
a=m.M
gw=m.ExcPending
if gw!=0{goto a
}
if gv!=s{goto aP
}
dz=dw+1
switch dx-45{case 0:goto aQ
case 1:goto aR
case 2:goto aS
default:}
if dx==0{goto aT
}
aR:Fn17928(m)
a=m.M
hA=m.ExcPending
if hA!=0{goto a
}
Fn17929(m,9124453,1062,8572935)
a=m.M
hB=m.ExcPending
if hB!=0{goto a
}
d6=0
Fn17930(m,34,116,d6,d6)
a=m.M
hC=m.ExcPending
if hC!=0{goto a
}
hD= *_i32(a,uint32(e)+4)
hE= *_i32(a,uint32(e)+8)
*_i32(a,uint32(b)+28)=hE
*_i32(a,uint32(b)+24)=9358681
*_i32(a,uint32(b)+20)=hD
*_i32(a,uint32(b)+16)=9358730
Fn17926(m,4,b+16)
a=m.M
hF=m.ExcPending
if hF!=0{goto a
}
i=b
j=f
k=c
goto b
A:gc= *_i32(a,uint32(e)+8)
gd=Fn18840(m,gc,9124453,985)
a=m.M
ge=m.ExcPending
if ge!=0{goto a
}
s=dh
S=0
u=di
v=dj
f=gd
goto x
ap:cG=cE
goto aq
ar:dh=4
di=1
dj=24352352
goto A
as:cM=cK
goto at
au:dh=16
di=2
dj=24352368
goto A
aA:Fn17928(m)
a=m.M
f8=m.ExcPending
if f8!=0{goto a
}
Fn17929(m,9124453,950,8572935)
a=m.M
f9=m.ExcPending
if f9!=0{goto a
}
ga= *_i32(a,uint32(e)+4)
*_i32(a,uint32(b)+128)=ga
Fn17930(m,34,115,8635152,b+128)
a=m.M
gb=m.ExcPending
if gb!=0{goto a
}
cv=b
cw=c
goto v
av:cS=cQ
goto aw
ax:cZ=1
c0=24352352
c1=4
goto aB
ay:cY=cW
goto az
aC:Fn17928(m)
a=m.M
fJ=m.ExcPending
if fJ!=0{goto a
}
Fn17929(m,9124453,972,8572935)
a=m.M
fK=m.ExcPending
if fK!=0{goto a
}
aW=0
Fn17930(m,34,124,aW,aW)
a=m.M
fL=m.ExcPending
if fL!=0{goto a
}
i=b
j=aW
k=c
goto b
aD:a5=0
goto w
aE:aY=9844179
aZ=aX
aU:c4=F+int32(uint32(aZ)>>3)&28
fQ= *_i32(a,uint32(c4))
c5=1
*_i32(a,uint32(c4))=int32(int64(fQ)|int64(c5<<(uint(aZ)%32)))
c6=int32(*_u8(a,uint32(aY)))
if c6!=0{aY=aY+c5
aZ=c6
goto aU
}
c7=int32(*_u8(a,uint32(E)))
if c7==0{a3=E
goto B
}
a0=E
a1=c7
aV:fR= *_i32(a,uint32(F+int32(uint32(a1)>>3)&28))
if int32(uint32(fR)>>(uint(a1)%32))&1==0{a3=a0
goto B
}
a2=a0+1
c8=int32(*_u8(a,uint32(a2)))
if c8!=0{a0=a2
a1=c8
goto aV
}
a3=a2
B:a5=a3-E
goto w
aW:f0=9844178
f1=m.G0
G=f1-32
aR=0
*_i64(a,uint32(G)+24)=aR
*_i64(a,uint32(G)+16)=aR
*_i64(a,uint32(G)+8)=aR
*_i64(a,uint32(G))=aR
a8=int32(*(*uint8)(unsafe.Add(a,_consts[119])))
if a8==0{goto aX
}
f2=int32(*(*uint8)(unsafe.Add(a,_consts[120])))
if f2!=0{goto aY
}
bf=0
aZ:df=bf+1
f5=int32(*_u8(a,uint32(t+bf)))
if f5==a8{bf=df
goto aZ
}
bg=df-1
C:dg=bg+t
*_i32(a,uint32(b)+184)=dg
f6=Fn18840(m,dg,9124453,983)
a=m.M
f7=m.ExcPending
if f7!=0{goto a
}
s=c1
S=b+140
u=cZ
v=c0
f=f6
goto x
aG:t=a6+1
*_i32(a,uint32(b)+184)=t
fT=int32(*_u8(a,uint32(a6)))
if fT==58{goto aW
}
goto aH
aX:bg=0
goto C
aY:a9=9844179
ba=a8
a0:da=G+int32(uint32(ba)>>3)&28
f3= *_i32(a,uint32(da))
db=1
*_i32(a,uint32(da))=int32(int64(f3)|int64(db<<(uint(ba)%32)))
dc=int32(*_u8(a,uint32(a9)))
if dc!=0{a9=a9+db
ba=dc
goto a0
}
dd=int32(*_u8(a,uint32(t)))
if dd==0{be=t
goto D
}
bb=t
bc=dd
a1:f4= *_i32(a,uint32(G+int32(uint32(bc)>>3)&28))
if int32(uint32(f4)>>(uint(bc)%32))&1==0{be=bb
goto D
}
bd=bb+1
de=int32(*_u8(a,uint32(bd)))
if de!=0{bb=bd
bc=de
goto a1
}
be=bd
D:bg=be-t
goto C
m:Fn18829(m,f,9124453,bV)
a=m.M
hY=m.ExcPending
if hY!=0{goto a
}
ed=R+1
if l2==0{goto a2
}
hZ= *_i32(a,uint32(l2))
ee=hZ
a3:if ed<ee{R=ed
goto ao
}
goto am
g:Fn17928(m)
a=m.M
hS=m.ExcPending
if hS!=0{goto a
}
Fn17929(m,9124453,996,8572935)
a=m.M
hT=m.ExcPending
if hT!=0{goto a
}
ec=0
Fn17930(m,34,165,ec,ec)
a=m.M
hU=m.ExcPending
if hU!=0{goto a
}
hV= *_i32(a,uint32(e)+4)
hW= *_i32(a,uint32(e)+8)
*_i32(a,uint32(b)+12)=hW
*_i32(a,uint32(b)+8)=9358681
*_i32(a,uint32(b)+4)=hV
*_i32(a,uint32(b))=9358730
Fn17926(m,4,b)
a=m.M
hX=m.ExcPending
if hX!=0{goto a
}
i=b
j=f
k=c
goto b
E: *_i32(a,uint32(eb))=0
bV=1000
goto m
n:ea=Fn17099(m,24126320)
a=m.M
hP=m.ExcPending
if hP!=0{goto a
}
hQ= *_i32(a,uint32(af)+4)
*_i32(a,uint32(hQ)+4)=ea
if ea==0{goto g
}
hR= *_i32(a,uint32(af)+4)
eb=hR
goto E
aI:af=Fn19601(m,c,u,S)
a=m.M
gg=m.ExcPending
if gg!=0{goto a
}
if af==0{goto g
}
ag= *_i32(a,uint32(af)+4)
if ag==0{goto g
}
bh= *_i32(a,uint32(ag)+4)
gh= *_i32(a,uint32(ag))
switch gh{case 0:goto a4
case 1:goto a5
default:}
if bh!=0{eb=ag
goto E
}
goto n
a5:if bh==0{goto n
}
goto g
a4:if bh==0{goto n
}
bV=1000
goto m
aJ:ah=0
goto y
aK:bj=v+1
bk=bi
a6:dk=H+int32(uint32(bk)>>3)&28
gk= *_i32(a,uint32(dk))
dl=1
*_i32(a,uint32(dk))=int32(int64(gk)|int64(dl<<(uint(bk)%32)))
dm=int32(*_u8(a,uint32(bj)))
if dm!=0{bj=bj+dl
bk=dm
goto a6
}
dn=int32(*_u8(a,uint32(f)))
if dn==0{bo=f
goto F
}
bl=f
bm=dn
a7:gl= *_i32(a,uint32(H+int32(uint32(bm)>>3)&28))
if int32(uint32(gl)>>(uint(bm)%32))&1==0{bo=bl
goto F
}
bn=bl+1
do=int32(*_u8(a,uint32(bn)))
if do!=0{bl=bn
bm=do
goto a7
}
bo=bn
F:ah=bo-f
goto y
aM:by=0
goto z
aN:br=9844179
bs=bq
a8:dq=J+int32(uint32(bs)>>3)&28
gr= *_i32(a,uint32(dq))
dr=1
*_i32(a,uint32(dq))=int32(int64(gr)|int64(dr<<(uint(bs)%32)))
ds=int32(*_u8(a,uint32(br)))
if ds!=0{br=br+dr
bs=ds
goto a8
}
dt=int32(*_u8(a,uint32(I)))
if dt==0{bw=I
goto G
}
bt=I
bu=dt
a9:gs= *_i32(a,uint32(J+int32(uint32(bu)>>3)&28))
if int32(uint32(gs)>>(uint(bu)%32))&1==0{bw=bt
goto G
}
bv=bt+1
du=int32(*_u8(a,uint32(bv)))
if du!=0{bt=bv
bu=du
goto a9
}
bw=bv
G:by=bw-I
goto z
aP:Fn17928(m)
a=m.M
gx=m.ExcPending
if gx!=0{goto a
}
Fn17929(m,9124453,1011,8572935)
a=m.M
gy=m.ExcPending
if gy!=0{goto a
}
dy=0
Fn17930(m,34,166,dy,dy)
a=m.M
gz=m.ExcPending
if gz!=0{goto a
}
gA= *_i32(a,uint32(e)+4)
gB= *_i32(a,uint32(e)+8)
*_i32(a,uint32(b)+108)=gB
*_i32(a,uint32(b)+104)=9358681
*_i32(a,uint32(b)+100)=gA
*_i32(a,uint32(b)+96)=9358730
Fn17926(m,4,b+96)
a=m.M
gC=m.ExcPending
if gC!=0{goto a
}
i=b
j=f
k=c
goto b
o:bV=1067
goto m
aT:d7=Fn19602(m,c,u,S)
a=m.M
hG=m.ExcPending
if hG!=0{goto a
}
if d7==0{goto H
}
hH=Fn19603(m,b+188,b+160,s<<3,s)
a=m.M
hI=m.ExcPending
if hI!=0{goto a
}
if hH==0{goto H
}
d8= *_i32(a,uint32(b)+188)
hJ=Fn19448(m,d7,d8)
a=m.M
hK=m.ExcPending
if hK!=0{goto a
}
if hJ!=0{goto o
}
Fn17094(m,d8,24352008)
a=m.M
hL=m.ExcPending
if hL!=0{goto a
}
H:Fn17928(m)
a=m.M
hM=m.ExcPending
if hM!=0{goto a
}
Fn17929(m,9124453,1057,8572935)
a=m.M
hN=m.ExcPending
if hN!=0{goto a
}
d9=0
Fn17930(m,34,524322,d9,d9)
a=m.M
hO=m.ExcPending
if hO!=0{goto a
}
i=b
j=f
k=c
goto b
aQ:K=f+dz
gU=9844178
gV=m.G0
L=gV-32
aU=0
*_i64(a,uint32(L)+24)=aU
*_i64(a,uint32(L)+16)=aU
*_i64(a,uint32(L)+8)=aU
*_i64(a,uint32(L))=aU
bz=int32(*(*uint8)(unsafe.Add(a,_consts[119])))
if bz==0{goto ba
}
gW=int32(*(*uint8)(unsafe.Add(a,_consts[120])))
if gW!=0{goto bb
}
bG=0
bc:dM=bG+1
gZ=int32(*_u8(a,uint32(K+bG)))
if gZ==bz{bG=dM
goto bc
}
bH=dM-1
I:w=bH+K
g0=m.G0
N=g0-32
aV=0
*_i64(a,uint32(N)+24)=aV
*_i64(a,uint32(N)+16)=aV
*_i64(a,uint32(N)+8)=aV
*_i64(a,uint32(N))=aV
bI=int32(*_u8(a,uint32(v)))
if bI==0{goto bd
}
g1=int32(*_u8(a,uint32(v)+1))
if g1!=0{goto be
}
bP=0
bf:dS=bP+1
g4=int32(*_u8(a,uint32(w+bP)))
if g4==bI{bP=dS
goto bf
}
ai=dS-1
J:if ai!=0{goto bg
}
bh:Fn17928(m)
a=m.M
g6=m.ExcPending
if g6!=0{goto a
}
Fn17929(m,9124453,1036,8572935)
a=m.M
g7=m.ExcPending
if g7!=0{goto a
}
dT=0
Fn17930(m,34,116,dT,dT)
a=m.M
g8=m.ExcPending
if g8!=0{goto a
}
g9= *_i32(a,uint32(e)+4)
ha= *_i32(a,uint32(e)+8)
*_i32(a,uint32(b)+60)=ha
*_i32(a,uint32(b)+56)=9358681
*_i32(a,uint32(b)+52)=g9
*_i32(a,uint32(b)+48)=9358730
Fn17926(m,4,b+48)
a=m.M
hb=m.ExcPending
if hb!=0{goto a
}
i=b
j=f
k=c
goto b
aS:dA=f+dz
dB=Fn37980(m,dA,b+184,10)
a=m.M
gD=m.ExcPending
if gD!=0{goto a
}
dC= *_i32(a,uint32(b)+184)
if dC==dA{goto K
}
gE=int32(*_u8(a,uint32(dC)))
if gE!=0{goto K
}
if uint32(dB)<=uint32(s<<3){goto bi
}
K:Fn17928(m)
a=m.M
gF=m.ExcPending
if gF!=0{goto a
}
Fn17929(m,9124453,1023,8572935)
a=m.M
gG=m.ExcPending
if gG!=0{goto a
}
dD=0
Fn17930(m,34,116,dD,dD)
a=m.M
gH=m.ExcPending
if gH!=0{goto a
}
gI= *_i32(a,uint32(e)+4)
gJ= *_i32(a,uint32(e)+8)
*_i32(a,uint32(b)+44)=gJ
*_i32(a,uint32(b)+40)=9358681
*_i32(a,uint32(b)+36)=gI
*_i32(a,uint32(b)+32)=9358730
Fn17926(m,4,b+32)
a=m.M
gK=m.ExcPending
if gK!=0{goto a
}
i=b
j=f
k=c
goto b
bi:dE=Fn19602(m,c,u,S)
a=m.M
gL=m.ExcPending
if gL!=0{goto a
}
if dE==0{goto L
}
gM=Fn19603(m,b+188,b+160,dB,s)
a=m.M
gN=m.ExcPending
if gN!=0{goto a
}
if gM==0{goto L
}
dF= *_i32(a,uint32(b)+188)
gO=Fn19448(m,dE,dF)
a=m.M
gP=m.ExcPending
if gP!=0{goto a
}
if gO!=0{goto o
}
Fn17094(m,dF,24352008)
a=m.M
gQ=m.ExcPending
if gQ!=0{goto a
}
L:Fn17928(m)
a=m.M
gR=m.ExcPending
if gR!=0{goto a
}
Fn17929(m,9124453,1028,8572935)
a=m.M
gS=m.ExcPending
if gS!=0{goto a
}
dG=0
Fn17930(m,34,524322,dG,dG)
a=m.M
gT=m.ExcPending
if gT!=0{goto a
}
i=b
j=f
k=c
goto b
bj:hc=Fn19798(m,b+144,w)
a=m.M
hd=m.ExcPending
if hd!=0{goto a
}
if hc!=s{goto bk
}
bQ=0
if s==bQ{bU=bQ
goto M
}
bR=b+160
bS=b+144
dV=s
bl:dW=int32(*_u8(a,uint32(bR)))
dX=int32(*_u8(a,uint32(bS)))
if dW==dX{goto bm
}
bU=dW-dX
M:if 0<bU{goto bn
}
hq=m.G0
aj=hq-16
m.G0=aj
d0=Fn19602(m,c,u,S)
a=m.M
hr=m.ExcPending
if hr!=0{goto a
}
if d0==0{goto N
}
if u==2{goto bo
}
d1=0
bp:if u==1{goto bq
}
d2=d1
br:hs=Fn19606(m,aj+12,b+160,b+144,d2)
a=m.M
ht=m.ExcPending
if ht!=0{goto a
}
if hs==0{goto N
}
d3= *_i32(a,uint32(aj)+12)
hu=Fn19448(m,d0,d3)
a=m.M
hv=m.ExcPending
if hv!=0{goto a
}
if hu!=0{d4=1
goto bs
}
Fn17094(m,d3,24352008)
a=m.M
hw=m.ExcPending
if hw!=0{goto a
}
N:d4=0
bs:m.G0=aj+16
if d4!=0{goto o
}
Fn17928(m)
a=m.M
hx=m.ExcPending
if hx!=0{goto a
}
Fn17929(m,9124453,1051,8572935)
a=m.M
hy=m.ExcPending
if hy!=0{goto a
}
d5=0
Fn17930(m,34,524322,d5,d5)
a=m.M
hz=m.ExcPending
if hz!=0{goto a
}
i=b
j=f
k=c
goto b
ba:bH=0
goto I
bb:bA=9844179
bB=bz
bt:dH=L+int32(uint32(bB)>>3)&28
gX= *_i32(a,uint32(dH))
dI=1
*_i32(a,uint32(dH))=int32(int64(gX)|int64(dI<<(uint(bB)%32)))
dJ=int32(*_u8(a,uint32(bA)))
if dJ!=0{bA=bA+dI
bB=dJ
goto bt
}
dK=int32(*_u8(a,uint32(K)))
if dK==0{bF=K
goto O
}
bC=K
bD=dK
bu:gY= *_i32(a,uint32(L+int32(uint32(bD)>>3)&28))
if int32(uint32(gY)>>(uint(bD)%32))&1==0{bF=bC
goto O
}
bE=bC+1
dL=int32(*_u8(a,uint32(bE)))
if dL!=0{bC=bE
bD=dL
goto bu
}
bF=bE
O:bH=bF-K
goto I
bd:ai=0
goto J
be:bJ=v+1
bK=bI
bv:dN=N+int32(uint32(bK)>>3)&28
g2= *_i32(a,uint32(dN))
dO=1
*_i32(a,uint32(dN))=int32(int64(g2)|int64(dO<<(uint(bK)%32)))
dP=int32(*_u8(a,uint32(bJ)))
if dP!=0{bJ=bJ+dO
bK=dP
goto bv
}
dQ=int32(*_u8(a,uint32(w)))
if dQ==0{bO=w
goto P
}
bL=w
bM=dQ
bw:g3= *_i32(a,uint32(N+int32(uint32(bM)>>3)&28))
if int32(uint32(g3)>>(uint(bM)%32))&1==0{bO=bL
goto P
}
bN=bL+1
dR=int32(*_u8(a,uint32(bN)))
if dR!=0{bL=bN
bM=dR
goto bw
}
bO=bN
P:ai=bO-w
goto J
bg:g5=int32(*_u8(a,uint32(w+ai)))
if g5==0{goto bj
}
goto bh
bk:Fn17928(m)
a=m.M
he=m.ExcPending
if he!=0{goto a
}
Fn17929(m,9124453,1041,8572935)
a=m.M
hf=m.ExcPending
if hf!=0{goto a
}
dU=0
Fn17930(m,34,166,dU,dU)
a=m.M
hg=m.ExcPending
if hg!=0{goto a
}
hh= *_i32(a,uint32(e)+4)
hi= *_i32(a,uint32(e)+8)
*_i32(a,uint32(b)+92)=hi
*_i32(a,uint32(b)+88)=9358681
*_i32(a,uint32(b)+84)=hh
*_i32(a,uint32(b)+80)=9358730
Fn17926(m,4,b+80)
a=m.M
hj=m.ExcPending
if hj!=0{goto a
}
i=b
j=f
k=c
goto b
bm:bT=1
dY=dV-bT
if dY!=0{bR=bR+bT
bS=bS+bT
dV=dY
goto bl
}
bU=bQ
goto M
bn:Fn17928(m)
a=m.M
hk=m.ExcPending
if hk!=0{goto a
}
Fn17929(m,9124453,1046,8572935)
a=m.M
hl=m.ExcPending
if hl!=0{goto a
}
dZ=0
Fn17930(m,34,116,dZ,dZ)
a=m.M
hm=m.ExcPending
if hm!=0{goto a
}
hn= *_i32(a,uint32(e)+4)
ho= *_i32(a,uint32(e)+8)
*_i32(a,uint32(b)+76)=ho
*_i32(a,uint32(b)+72)=9358681
*_i32(a,uint32(b)+68)=hn
*_i32(a,uint32(b)+64)=9358730
Fn17926(m,4,b- -64)
a=m.M
hp=m.ExcPending
if hp!=0{goto a
}
i=b
j=f
k=c
goto b
bo:d1=16
goto bp
bq:d2=4
goto br
a2:ee= -1
goto a3
an:if c==0{goto bx
}
h1= *_i32(a,uint32(c))
ef=h1
by:if 0<ef{goto bz
}
bA:fB=12038
jx= *_i32(a,uint32(c)+16)
if jx==fB{goto Q
}
jy= *_i32(a,uint32(c))
if jy<2{goto Q
}
*_i32(a,uint32(c)+8)=0
Q: *_i32(a,uint32(c)+16)=fB
Fn19455(m,c)
a=m.M
jz=m.ExcPending
if jz!=0{goto a
}
jA=Fn19609(m,c)
a=m.M
r=jA
goto c
bx:ef= -1
goto by
bz:T=0
bB:ak=0
if c==ak{U=ak
goto p
}
if T<0{U=ak
goto p
}
h2= *_i32(a,uint32(c))
if h2<=T{U=ak
goto p
}
h3= *_i32(a,uint32(c)+4)
h4= *_i32(a,uint32(h3+T<<2))
U=h4
p:eg= *_i32(a,uint32(U))
h5= *_i32(a,uint32(eg))
if h5&-2!=2{r=n
goto c
}
eh= *_i32(a,uint32(U)+4)
h6= *_i32(a,uint32(eh))
if h6!=1{goto h
}
g= *_i32(a,uint32(eh)+4)
bW= *_i32(a,uint32(eg)+8)
if bW!=0{goto bC
}
d=0
bD:Fn19455(m,g)
a=m.M
h9=m.ExcPending
if h9!=0{goto a
}
if g==0{goto bE
}
ia= *_i32(a,uint32(g))
el=ia
bF:if 2<=el{goto bG
}
bH:if g==0{goto bI
}
i7= *_i32(a,uint32(g))
ff=i7
bJ:cn=ff-1
aG=0
if g==aG{l=aG
goto q
}
if cn<0{l=aG
goto q
}
i8= *_i32(a,uint32(g))
if i8<=cn{l=aG
goto q
}
i9= *_i32(a,uint32(g)+4)
ja= *_i32(a,uint32(i9+cn<<2))
l=ja
q:if l==0{goto h
}
jb= *_i32(a,uint32(l))
if jb!=1{goto h
}
Q=h- -64
aH=h+48
C=0
if l==C{D=C
goto d
}
jc= *_i32(a,uint32(l))
switch jc{case 0:goto bK
case 1:goto bL
default:D=C
}
d:if D!=0{goto bM
}
bN:r=n
goto c
h:fz=T+1
if c==0{goto bO
}
jw= *_i32(a,uint32(c))
fA=jw
bP:if fz<fA{T=fz
goto bB
}
goto bA
bC:h7=int32(*_u8(a,uint32(bW)+1))
h8=int32(*_u8(a,uint32(bW)))
ei=h7|h8<<8
if ei==2{goto bQ
}
ej=0
bR:if ei==1{goto bS
}
ek=ej
bT:d=ek
goto bD
bQ:ej=16
goto bR
bS:ek=4
goto bT
bE:el= -1
goto bF
bG:x=0
bU:al=0
if g==al{o=al
goto r
}
if x<0{o=al
goto r
}
ib= *_i32(a,uint32(g))
if ib<=x{o=al
goto r
}
ic= *_i32(a,uint32(g)+4)
id= *_i32(a,uint32(ic+x<<2))
o=id
r:p=x+1
am=0
if g==am{q=am
goto s
}
if p<0{q=am
goto s
}
ie= *_i32(a,uint32(g))
if ie<=p{q=am
goto s
}
ig= *_i32(a,uint32(g)+4)
ih= *_i32(a,uint32(ig+p<<2))
q=ih
s:O=h- -64
an=h+48
y=0
if o==y{z=y
goto e
}
ii= *_i32(a,uint32(o))
switch ii{case 0:goto bV
case 1:goto bW
default:z=y
}
e:if z==0{r=n
goto c
}
P=h+32
aw=h+16
A=0
if q==A{B=A
goto f
}
iC= *_i32(a,uint32(q))
switch iC{case 0:goto bX
case 1:goto bY
default:B=A
}
f:if B==0{r=n
goto c
}
b1=0
if d==b1{b5=b1
goto R
}
b2=h- -64
b3=h+48
eQ=d
bZ:eR=int32(*_u8(a,uint32(b2)))
eS=int32(*_u8(a,uint32(b3)))
if eR==eS{goto b0
}
b5=eR-eS
R:if 0<b5{r=n
goto c
}
b6=0
if d==b6{ca=b6
goto S
}
b7=h+32
b8=h+16
eU=d
b1:eV=int32(*_u8(a,uint32(b7)))
eW=int32(*_u8(a,uint32(b8)))
if eV==eW{goto b2
}
ca=eV-eW
S:if 0<ca{r=n
goto c
}
cb=0
if d==cb{cf=cb
goto T
}
cc=h+48
cd=h+32
eY=d
b3:eZ=int32(*_u8(a,uint32(cc)))
e0=int32(*_u8(a,uint32(cd)))
if eZ==e0{goto b4
}
cf=eZ-e0
T:if 0<=cf{r=n
goto c
}
if d<=0{goto U
}
cg=d+1
b5:e2=cg+h+30
e3=int32(*_u8(a,uint32(e2)))
iW=e3-1
*_u8(a,uint32(e2))=uint8(iW)
if e3!=0{goto U
}
e4=cg-1
if 2<=e4{cg=e4
goto b5
}
U:ch=0
if d==ch{cl=ch
goto V
}
ci=h+48
cj=h+32
e5=d
b6:e6=int32(*_u8(a,uint32(ci)))
e7=int32(*_u8(a,uint32(cj)))
if e6==e7{goto b7
}
cl=e6-e7
V:if cl!=0{goto b8
}
iX=Fn19606(m,h+12,h- -64,h+16,d)
a=m.M
iY=m.ExcPending
if iY!=0{goto a
}
if iX==0{goto b9
}
iZ= *_i32(a,uint32(h)+12)
i0=Fn19454(m,g,x,iZ)
a=m.M
i1=m.ExcPending
if i1!=0{goto a
}
if g==0{goto t
}
if p<0{goto t
}
aF= *_i32(a,uint32(g))
if aF<=p{goto t
}
i2= *_i32(a,uint32(g)+4)
e9=i2+p<<2
if aF-1!=p{goto ca
}
fc=aF
fd=p
cb: *_i32(a,uint32(g))=fd
i3= *_i32(a,uint32(g)+8)
*_i32(a,uint32(g)+8)=base.B2i32(i3!=0)|base.B2i32(fc<3)
t:Fn17094(m,o,24352008)
a=m.M
i4=m.ExcPending
if i4!=0{goto a
}
Fn17094(m,q,24352008)
a=m.M
i5=m.ExcPending
if i5!=0{goto a
}
cm=x
cc:if g==0{goto cd
}
i6= *_i32(a,uint32(g))
fe=i6
ce:if cm<fe-1{x=cm
goto bU
}
goto bH
i:eA=d-X
if eA!=0{goto cf
}
cg:z=1
goto e
W:ey= *_i32(a,uint32(bX))
if bY==0{X=ey
goto i
}
ez=an+ey-1
iz=int32(*_u8(a,uint32(ez)))
iA=iz|int32(base.Ui32(int32(255))>>(uint(8-bY)%32))
*_u8(a,uint32(ez))=uint8(iA)
iB= *_i32(a,uint32(bX))
X=iB
goto i
bW:iq= *_i32(a,uint32(o)+4)
W= *_i32(a,uint32(iq))
as= *_i32(a,uint32(W))
if uint32(d)<uint32(as){z=y
goto e
}
es=0
if as==es{at=es
goto X
}
if as!=0{goto ch
}
ci:et= *_i32(a,uint32(W))
is= *_i32(a,uint32(W)+12)
eu=is&7
if eu==0{at=et
goto X
}
ev=O+et-1
it=int32(*_u8(a,uint32(ev)))
iu=it&(int32(-1)<<(uint(eu)%32))
*_u8(a,uint32(ev))=uint8(iu)
iv= *_i32(a,uint32(W))
at=iv
X:ew=d-at
if ew!=0{goto cj
}
ck:iw= *_i32(a,uint32(o)+4)
au= *_i32(a,uint32(iw)+4)
av= *_i32(a,uint32(au))
if uint32(d)<uint32(av){z=y
goto e
}
ex=0
if av==ex{X=ex
goto i
}
if av!=0{goto cl
}
cm:iy= *_i32(a,uint32(au)+12)
bX=au
bY=iy&7
goto W
bV:V= *_i32(a,uint32(o)+4)
ao= *_i32(a,uint32(V))
if uint32(d)<uint32(ao){z=y
goto e
}
em=0
if ao==em{ap=em
goto Y
}
if ao!=0{goto cn
}
co:en= *_i32(a,uint32(V))
ik= *_i32(a,uint32(V)+12)
eo=ik&7
if eo==0{ap=en
goto Y
}
ep=O+en-1
il=int32(*_u8(a,uint32(ep)))
im=il&(int32(-1)<<(uint(eo)%32))
*_u8(a,uint32(ep))=uint8(im)
in= *_i32(a,uint32(V))
ap=in
Y:eq=d-ap
if eq!=0{goto cp
}
cq:aq= *_i32(a,uint32(o)+4)
ar= *_i32(a,uint32(aq))
if uint32(d)<uint32(ar){z=y
goto e
}
er=0
if ar==er{X=er
goto i
}
if ar!=0{goto cr
}
cs:ip= *_i32(a,uint32(aq)+12)
bX=aq
bY=ip&7
goto W
cn:ij= *_i32(a,uint32(V)+8)
base.MemoryCopy(m,O,ij,ao)
goto co
cp:base.MemoryFill(m,O+ap,int32(0),eq)
goto cq
cr:io= *_i32(a,uint32(aq)+8)
base.MemoryCopy(m,an,io,ar)
goto cs
ch:ir= *_i32(a,uint32(W)+8)
base.MemoryCopy(m,O,ir,as)
goto ci
cj:base.MemoryFill(m,O+at,int32(0),ew)
goto ck
cl:ix= *_i32(a,uint32(au)+8)
base.MemoryCopy(m,an,ix,av)
goto cm
cf:base.MemoryFill(m,an+X,int32(255),eA)
goto cg
j:eP=d-aa
if eP!=0{goto ct
}
cu:B=1
goto f
Z:eN= *_i32(a,uint32(bZ))
if b0==0{aa=eN
goto j
}
eO=aw+eN-1
iT=int32(*_u8(a,uint32(eO)))
iU=iT|int32(base.Ui32(int32(255))>>(uint(8-b0)%32))
*_u8(a,uint32(eO))=uint8(iU)
iV= *_i32(a,uint32(bZ))
aa=iV
goto j
bY:iK= *_i32(a,uint32(q)+4)
Z= *_i32(a,uint32(iK))
aB= *_i32(a,uint32(Z))
if uint32(d)<uint32(aB){B=A
goto f
}
eH=0
if aB==eH{aC=eH
goto aa
}
if aB!=0{goto cv
}
cw:eI= *_i32(a,uint32(Z))
iM= *_i32(a,uint32(Z)+12)
eJ=iM&7
if eJ==0{aC=eI
goto aa
}
eK=P+eI-1
iN=int32(*_u8(a,uint32(eK)))
iO=iN&(int32(-1)<<(uint(eJ)%32))
*_u8(a,uint32(eK))=uint8(iO)
iP= *_i32(a,uint32(Z))
aC=iP
aa:eL=d-aC
if eL!=0{goto cx
}
cy:iQ= *_i32(a,uint32(q)+4)
aD= *_i32(a,uint32(iQ)+4)
aE= *_i32(a,uint32(aD))
if uint32(d)<uint32(aE){B=A
goto f
}
eM=0
if aE==eM{aa=eM
goto j
}
if aE!=0{goto cz
}
cA:iS= *_i32(a,uint32(aD)+12)
bZ=aD
b0=iS&7
goto Z
bX:Y= *_i32(a,uint32(q)+4)
ax= *_i32(a,uint32(Y))
if uint32(d)<uint32(ax){B=A
goto f
}
eB=0
if ax==eB{ay=eB
goto ab
}
if ax!=0{goto cB
}
cC:eC= *_i32(a,uint32(Y))
iE= *_i32(a,uint32(Y)+12)
eD=iE&7
if eD==0{ay=eC
goto ab
}
eE=P+eC-1
iF=int32(*_u8(a,uint32(eE)))
iG=iF&(int32(-1)<<(uint(eD)%32))
*_u8(a,uint32(eE))=uint8(iG)
iH= *_i32(a,uint32(Y))
ay=iH
ab:eF=d-ay
if eF!=0{goto cD
}
cE:az= *_i32(a,uint32(q)+4)
aA= *_i32(a,uint32(az))
if uint32(d)<uint32(aA){B=A
goto f
}
eG=0
if aA==eG{aa=eG
goto j
}
if aA!=0{goto cF
}
cG:iJ= *_i32(a,uint32(az)+12)
bZ=az
b0=iJ&7
goto Z
cB:iD= *_i32(a,uint32(Y)+8)
base.MemoryCopy(m,P,iD,ax)
goto cC
cD:base.MemoryFill(m,P+ay,int32(0),eF)
goto cE
cF:iI= *_i32(a,uint32(az)+8)
base.MemoryCopy(m,aw,iI,aA)
goto cG
cv:iL= *_i32(a,uint32(Z)+8)
base.MemoryCopy(m,P,iL,aB)
goto cw
cx:base.MemoryFill(m,P+aC,int32(0),eL)
goto cy
cz:iR= *_i32(a,uint32(aD)+8)
base.MemoryCopy(m,aw,iR,aE)
goto cA
ct:base.MemoryFill(m,aw+aa,int32(255),eP)
goto cu
b0:b4=1
eT=eQ-b4
if eT!=0{b2=b2+b4
b3=b3+b4
eQ=eT
goto bZ
}
b5=b1
goto R
b2:b9=1
eX=eU-b9
if eX!=0{b7=b7+b9
b8=b8+b9
eU=eX
goto b1
}
ca=b6
goto S
b4:ce=1
e1=eY-ce
if e1!=0{cc=cc+ce
cd=cd+ce
eY=e1
goto b3
}
cf=cb
goto T
b7:ck=1
e8=e5-ck
if e8!=0{ci=ci+ck
cj=cj+ck
e5=e8
goto b6
}
cl=ch
goto V
b8:cm=p
goto cc
b9:r=n
goto c
ca:fa=(aF+(p^ -1))<<2
if fa!=0{goto cH
}
cI:fb= *_i32(a,uint32(g))
fc=fb
fd=fb-1
goto cb
cH:base.MemoryCopy(m,e9,e9+4,fa)
goto cI
cd:fe= -1
goto ce
bI:ff= -1
goto bJ
k:fu=d-ad
if fu!=0{goto cJ
}
cK:D=1
goto d
ac:fs= *_i32(a,uint32(co))
if cp==0{ad=fs
goto k
}
ft=aH+fs-1
jt=int32(*_u8(a,uint32(ft)))
ju=jt|int32(base.Ui32(int32(255))>>(uint(8-cp)%32))
*_u8(a,uint32(ft))=uint8(ju)
jv= *_i32(a,uint32(co))
ad=jv
goto k
bL:jk= *_i32(a,uint32(l)+4)
ac= *_i32(a,uint32(jk))
aM= *_i32(a,uint32(ac))
if uint32(d)<uint32(aM){D=C
goto d
}
fm=0
if aM==fm{aN=fm
goto ad
}
if aM!=0{goto cL
}
cM:fn= *_i32(a,uint32(ac))
jm= *_i32(a,uint32(ac)+12)
fo=jm&7
if fo==0{aN=fn
goto ad
}
fp=Q+fn-1
jn=int32(*_u8(a,uint32(fp)))
jo=jn&(int32(-1)<<(uint(fo)%32))
*_u8(a,uint32(fp))=uint8(jo)
jp= *_i32(a,uint32(ac))
aN=jp
ad:fq=d-aN
if fq!=0{goto cN
}
cO:jq= *_i32(a,uint32(l)+4)
aO= *_i32(a,uint32(jq)+4)
aP= *_i32(a,uint32(aO))
if uint32(d)<uint32(aP){D=C
goto d
}
fr=0
if aP==fr{ad=fr
goto k
}
if aP!=0{goto cP
}
cQ:js= *_i32(a,uint32(aO)+12)
co=aO
cp=js&7
goto ac
bK:ab= *_i32(a,uint32(l)+4)
aI= *_i32(a,uint32(ab))
if uint32(d)<uint32(aI){D=C
goto d
}
fg=0
if aI==fg{aJ=fg
goto ae
}
if aI!=0{goto cR
}
cS:fh= *_i32(a,uint32(ab))
je= *_i32(a,uint32(ab)+12)
fi=je&7
if fi==0{aJ=fh
goto ae
}
fj=Q+fh-1
jf=int32(*_u8(a,uint32(fj)))
jg=jf&(int32(-1)<<(uint(fi)%32))
*_u8(a,uint32(fj))=uint8(jg)
jh= *_i32(a,uint32(ab))
aJ=jh
ae:fk=d-aJ
if fk!=0{goto cT
}
cU:aK= *_i32(a,uint32(l)+4)
aL= *_i32(a,uint32(aK))
if uint32(d)<uint32(aL){D=C
goto d
}
fl=0
if aL==fl{ad=fl
goto k
}
if aL!=0{goto cV
}
cW:jj= *_i32(a,uint32(aK)+12)
co=aK
cp=jj&7
goto ac
cR:jd= *_i32(a,uint32(ab)+8)
base.MemoryCopy(m,Q,jd,aI)
goto cS
cT:base.MemoryFill(m,Q+aJ,int32(0),fk)
goto cU
cV:ji= *_i32(a,uint32(aK)+8)
base.MemoryCopy(m,aH,ji,aL)
goto cW
cL:jl= *_i32(a,uint32(ac)+8)
base.MemoryCopy(m,Q,jl,aM)
goto cM
cN:base.MemoryFill(m,Q+aN,int32(0),fq)
goto cO
cP:jr= *_i32(a,uint32(aO)+8)
base.MemoryCopy(m,aH,jr,aP)
goto cQ
cJ:base.MemoryFill(m,aH+ad,int32(255),fu)
goto cK
bM:cq=0
if d==cq{cu=cq
goto af
}
cr=h- -64
cs=h+48
fv=d
cX:fw=int32(*_u8(a,uint32(cr)))
fx=int32(*_u8(a,uint32(cs)))
if fw==fx{goto cY
}
cu=fw-fx
af:if cu<=0{goto h
}
goto bN
cY:ct=1
fy=fv-ct
if fy!=0{cr=cr+ct
cs=cs+ct
fv=fy
goto cX
}
cu=cq
goto af
bO:fA= -1
goto bP
}
func Fn23052(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var y,aX,d,aY,aZ,S,z,a0,T,a1,a2,a3,i,A,a4,B int32
var a5,a6,a7,a8,c,a9,ba,U,bb,bc,bd,u,be,bf,bg,bh int32
var bi,C,bj,bk,bl,D,bm,bn,V,bo,bp,bq,br,bs,W,bt int32
var X,bu,Y,Z,o,bv,aa,bw,bx,by,bz,bA,bB,bC,bD,bE int32
var bF,bG,bH,bI,bJ,bK,bL,bM,b,ab,bN,ac,ad,E,ae,af int32
var bO,ag,bP,bQ,bR,bS,bT,ah,p,bU,bV,bW,ai,bX,bY,bZ int32
var b0,b1,b2,aj,b3,ak,b4,al,am,q,b5,an,ao,b6,b7,b8 int32
var b9,F,ca,cb,cc,cd,ce,cf,cg,ch,ci,cj,ck,cl,cm,cn int32
var co,cp,cq,cr,cs,ct,cu,cv,cw,cx,cy,cz,cA,G,H,ap int32
var cB,cC,cD,cE,cF,cG,cH,cI,aq,cJ,I,J,ar,K,as,L int32
var cK,at,cL,cM,au,av,e,cN,r,cO,cP,aw,cQ,cR,cS,cT int32
var j,k,cU,cV,ax,ay,az,v,N,s,h,cW,cX,aA,cY,cZ int32
var c0,aB,c1,l,n,c2,c3,c4,aC,aD,aE,aF,c5,aG,t,aH int32
var O,w,x,aI,c6,aJ,aK,c7,c8,c9,aL,aM,aN,da,db,dc int32
var aO,P,aP,aQ,Q,f,dd,de,df,dg,dh,di,dj,aR,dk,dl int32
var dm,dn,do,dp,dq,dr,ds,dt,g int32
var aS,aT,aU,aV,aW,R int64
_,_,_,_,_,_,_,_,_=bk,bH,bJ,ce,cg,cv,cx,do,dq
y=0
aX=m.G0
d=aX-80
m.G0=d
aY= *_i32(a,uint32(l1)+44)
*_i32(a,uint32(d)+60)=y
aZ= *_i32(a,uint32(l1)+48)
S= *_i32(a,uint32(l0)+404)
if S==y{goto k
}
z=S
v:a0= *_i32(a,uint32(z)+4)
if l1!=a0{goto w
}
a1= *_i32(a,uint32(l1))
*_i32(a,uint32(d)+48)=a1
a2=Fn23042(m,l0,8620834,d+48)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
*_i32(a,uint32(l4))=a2
g=6
b:m.G0=d+80
return g
k:i=7
A= *_i32(a,uint32(l1))
if A==0{g=i
goto b
}
a4=Fn37997(m,A)
a=m.M
B=a4+1
aS=base.I64_extend_i32_u(B)
if l0!=0{goto x
}
a7=Fn22859(m,aS)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
c=a7
y:if c==0{g=i
goto b
}
if B!=0{goto z
}
A:a9= *(*int32)(unsafe.Add(a,_consts[121]))
if a9!=0{goto B
}
bn= *(*int32)(unsafe.Add(a,_consts[122]))
V=m.T0[bn].(func(*base.Module,int32)int32)(m,28)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if V!=0{b=V
goto h
}
l:bp=int32(*_u8(a,uint32(l0)+87))
if bp!=0{goto g
}
bq=int32(*_u8(a,uint32(l0)+88))
if bq!=0{goto g
}
br=1
*_u8(a,uint32(l0)+87)=uint8(br)
bs= *_i32(a,uint32(l0)+200)
if 0<bs{goto C
}
D:W=0
*_u16(a,uint32(l0)+308)=uint16(W)
bt= *_i32(a,uint32(l0)+304)
*_i32(a,uint32(l0)+304)=bt+1
X= *_i32(a,uint32(l0)+268)
if X==W{goto g
}
Fn22913(m,X,8402340,0)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
Y= *_i32(a,uint32(l0)+268)
*_i32(a,uint32(Y)+12)=7
Z= *_i32(a,uint32(Y)+168)
if Z==0{goto g
}
o=Z
E: *_i32(a,uint32(o)+12)=7
bv= *_i32(a,uint32(o)+40)
*_i32(a,uint32(o)+40)=bv+1
aa= *_i32(a,uint32(o)+168)
if aa!=0{o=aa
goto E
}
g:bw= *_i32(a,uint32(l0)+356)
if uint32(bw)<=uint32(c){goto m
}
bx= *_i32(a,uint32(l0)+348)
if uint32(bx)<=uint32(c){goto F
}
bz= *_i32(a,uint32(l0)+352)
if uint32(c)<uint32(bz){goto m
}
bA= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(c))=bA
*_i32(a,uint32(l0)+336)=c
g=i
goto b
w:T= *_i32(a,uint32(z)+8)
if T!=0{z=T
goto v
}
goto k
a:return 0
x:a5=Fn22872(m,l0,aS)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
c=a5
goto y
z:base.MemoryCopy(m,c,A,B)
goto A
h:R=0
*_i64(a,uint32(b)+16)=R
*_i64(a,uint32(b))=R
ab=0
*_i32(a,uint32(b)+24)=ab
*_i64(a,uint32(b)+8)=R
bN=1
*_u8(a,uint32(b)+18)=uint8(bN)
*_i32(a,uint32(b)+4)=l2
*_i32(a,uint32(b))=l0
ac= *_i32(a,uint32(l0)+16)
ad= *_i32(a,uint32(l1)+60)
if ad==ab{goto G
}
E=ac+12
ae= -1
H:af=ae+1
bO= *_i32(a,uint32(E))
if ad!=bO{E=E+16
ae=af
goto H
}
ag=af
I:bP= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(l1)+24)=bP+1
bQ= *_i32(a,uint32(l1)+48)
bR= *_i32(a,uint32(ac+ag<<4))
*_i32(a,uint32(bQ)+4)=bR
*_i32(a,uint32(d)+68)=l1
*_i32(a,uint32(d)+76)=0
bS= *_i32(a,uint32(l0)+404)
*_i32(a,uint32(l0)+404)=d- -64
*_i32(a,uint32(d)+72)=bS
*_i32(a,uint32(d)+64)=b
bT= *_i32(a,uint32(l2)+12)
ah=b+8
p=m.T0[l3].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l0,bT,aY,aZ,ah,d+60)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
bV= *_i32(a,uint32(l0)+528)
if bV==0{goto J
}
K:Fn22849(m,l0,l1)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
L:bY= *_i32(a,uint32(d)+72)
*_i32(a,uint32(l0)+404)=bY
switch p{case 0:goto M
default:case 7:goto N
}
d:ao= *_i32(a,uint32(d)+60)
if ao==0{goto O
}
*_i32(a,uint32(d)+16)=ao
b8=Fn23042(m,l0,8635152,d+16)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
*_i32(a,uint32(l4))=b8
F= *_i32(a,uint32(d)+60)
if F==0{goto n
}
ca= *(*int32)(unsafe.Add(a,_consts[121]))
if ca!=0{goto P
}
Q:ci= *(*int32)(unsafe.Add(a,_consts[123]))
m.T0[ci].(func(*base.Module,int32))(m,F)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
n:ck= *_i32(a,uint32(l0)+356)
if uint32(ck)<=uint32(b){goto o
}
cl= *_i32(a,uint32(l0)+348)
if uint32(cl)<=uint32(b){goto R
}
cn= *_i32(a,uint32(l0)+352)
if uint32(b)<uint32(cn){goto o
}
co= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(b))=co
*_i32(a,uint32(l0)+336)=b
f=p
c:dd= *_i32(a,uint32(l0)+356)
if uint32(dd)<=uint32(c){goto p
}
de= *_i32(a,uint32(l0)+348)
if uint32(de)<=uint32(c){goto S
}
dg= *_i32(a,uint32(l0)+352)
if uint32(c)<uint32(dg){goto p
}
dh= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(c))=dh
*_i32(a,uint32(l0)+336)=c
g=f
goto b
B:ba= *(*int32)(unsafe.Add(a,_consts[124]))
U=m.T0[ba].(func(*base.Module,int32)int32)(m,28)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
bc= *(*int32)(unsafe.Add(a,_consts[125]))
if uint32(bc)<=27{goto T
}
U:aT= *(*int64)(unsafe.Add(a,_consts[126]))
if aT<=0{goto i
}
aU=base.I64_extend_i32_s(U)
aV=int64(*(*uint32)(unsafe.Add(a,_consts[127])))
if aT-aU<=aV{goto V
}
*(*int32)(unsafe.Add(a,_consts[128]))=0
i:bd= *(*int32)(unsafe.Add(a,_consts[122]))
u=m.T0[bd].(func(*base.Module,int32)int32)(m,U)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if u==0{goto l
}
bf= *(*int32)(unsafe.Add(a,_consts[129]))
bg=m.T0[bf].(func(*base.Module,int32)int32)(m,u)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
bi= *(*int32)(unsafe.Add(a,_consts[127]))
C=bg+bi
*(*int32)(unsafe.Add(a,_consts[127]))=C
bj= *(*int32)(unsafe.Add(a,_consts[130]))
if uint32(bj)<uint32(C){goto W
}
X:bk=28166884
bl= *(*int32)(unsafe.Add(a,_consts[131]))
D=bl+1
*(*int32)(unsafe.Add(a,_consts[131]))=D
bm= *(*int32)(unsafe.Add(a,_consts[132]))
if uint32(D)<=uint32(bm){b=u
goto h
}
*(*int32)(unsafe.Add(a,_consts[132]))=D
b=u
goto h
T: *(*int32)(unsafe.Add(a,_consts[125]))=28
goto U
V: *(*int32)(unsafe.Add(a,_consts[128]))=1
aW= *(*int64)(unsafe.Add(a,_consts[133]))
if aW==0{goto i
}
if aV<aW-aU{goto i
}
goto l
W: *(*int32)(unsafe.Add(a,_consts[130]))=C
goto X
C: *_i32(a,uint32(l0)+296)=1
goto D
m:bB= *_i32(a,uint32(l0)+528)
if bB!=0{goto Y
}
bD= *(*int32)(unsafe.Add(a,_consts[121]))
if bD!=0{goto Z
}
aa:bL= *(*int32)(unsafe.Add(a,_consts[123]))
m.T0[bL].(func(*base.Module,int32))(m,c)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
g=i
goto b
F:by= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(c))=by
*_i32(a,uint32(l0)+344)=c
g=i
goto b
Y:Fn22852(m,l0,c)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
g=i
goto b
Z:bE= *(*int32)(unsafe.Add(a,_consts[129]))
bF=m.T0[bE].(func(*base.Module,int32)int32)(m,c)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
bH=28166848
bI= *(*int32)(unsafe.Add(a,_consts[127]))
*(*int32)(unsafe.Add(a,_consts[127]))=bI-bF
bJ=28166884
bK= *(*int32)(unsafe.Add(a,_consts[131]))
*(*int32)(unsafe.Add(a,_consts[131]))=bK-1
goto aa
G:ag= -32768
goto I
J:bW= *_i32(a,uint32(l1)+24)
ai=bW-1
*_i32(a,uint32(l1)+24)=ai
if ai!=0{goto L
}
goto K
q:dk= *(*int32)(unsafe.Add(a,_consts[121]))
if dk!=0{goto ab
}
ac:ds= *(*int32)(unsafe.Add(a,_consts[123]))
m.T0[ds].(func(*base.Module,int32))(m,c)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
g=aR
goto b
M:G= *_i32(a,uint32(ah))
if G==0{goto ad
}
H=0
*_i32(a,uint32(G)+8)=H
*_i64(a,uint32(G))=0
ap=1
*_i32(a,uint32(b)+12)=ap
cB= *_i32(a,uint32(b)+8)
cC= *_i32(a,uint32(l2))
*_i32(a,uint32(cB))=cC
cD= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(l2)+8)=cD+ap
cE= *_i32(a,uint32(d)+76)
if cE==H{goto ae
}
cI= *_i32(a,uint32(l1)+52)
*_i32(a,uint32(b)+24)=cI
*_i32(a,uint32(l1)+52)=b
aq=int32(*_i16(a,uint32(l1)+34))
if aq<=0{f=H
goto c
}
cJ= *_i32(a,uint32(l1)+4)
I=0
J=cJ
ar=aq
K=y
af:as=I*12
L=J+as
cK=int32(*_u8(a,uint32(L)+10))
if cK&4!=0{goto ag
}
cM=int32(*_u8(a,uint32(L)+4))
au=int32(uint32(cM)>>4)
if au==0{goto ah
}
av= *_i32(a,uint32(au<<2)+uint32(_consts[134]))
if av==0{goto j
}
e=av
r:cN=Fn37997(m,e)
a=m.M
r=cN&1073741823
if r==0{goto j
}
cO=int32(*_u8(a,uint32(e)))
if cO&223!=72{goto ai
}
cP=int32(*_u8(a,uint32(e)+1))
if cP&223!=73{goto aj
}
aw=100
cQ=int32(*_u8(a,uint32(e)+2))
if cQ&223!=68{j=aw
k=e+2
goto e
}
cR=int32(*_u8(a,uint32(e)+3))
if cR&223!=68{j=aw
k=e+3
goto e
}
cS=int32(*_u8(a,uint32(e)+4))
if cS&223!=69{goto ak
}
cT=int32(*_u8(a,uint32(e)+5))
if cT&223==78{goto al
}
j=110
k=e+5
e:cU=int32(*_u8(a,uint32(k)))
cV=int32(*_u8(a,uint32(cU)+uint32(_consts[135])))
if cV!=j{goto am
}
al:ax=int32(*_u8(a,uint32(e+6)))
ay=32
if ax|ay==ay{t=0
aH=ax
O=e
goto s
}
am:if r==1{goto j
}
az=1
v=0
N=az
an:s=e+N
h=e+v
cW=int32(*_u8(a,uint32(h+1)))
if cW&223!=72{goto ao
}
cX=int32(*_u8(a,uint32(h+2)))
if cX&223!=73{goto ap
}
aA=100
cY=int32(*_u8(a,uint32(h+3)))
if cY&223!=68{goto aq
}
cZ=int32(*_u8(a,uint32(h+4)))
if cZ&223!=68{goto ar
}
c0=int32(*_u8(a,uint32(h+5)))
if c0&223!=69{goto as
}
aB=h+6
c1=int32(*_u8(a,uint32(aB)))
if c1&223==78{goto at
}
l=110
n=aB
f:c2=int32(*_u8(a,uint32(n)))
c3=int32(*_u8(a,uint32(c2)+uint32(_consts[135])))
if l!=c3{goto t
}
at:c4=int32(*_u8(a,uint32(h)))
if c4!=32{goto t
}
aC=int32(*_u8(a,uint32(h+7)))
aD=32
if aC|aD==aD{goto au
}
t:aE=1
aF=v+aE
if r-az!=aF{v=aF
N=N+aE
goto an
}
j:c5= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(l1)+28)=c5|K
aO=J
P=ar
aP=K
av:aQ=I+1
if aQ<base.I32_extend16_s(P){I=aQ
J=aO
ar=P
K=aP
goto af
}
Q=0
if l0==Q{aR=Q
goto q
}
f=Q
goto c
N:bZ=int32(*_u8(a,uint32(l0)+87))
if bZ!=0{goto d
}
b0=int32(*_u8(a,uint32(l0)+88))
if b0!=0{goto d
}
b1=1
*_u8(a,uint32(l0)+87)=uint8(b1)
b2= *_i32(a,uint32(l0)+200)
if 0<b2{goto aw
}
ax:aj=0
*_u16(a,uint32(l0)+308)=uint16(aj)
b3= *_i32(a,uint32(l0)+304)
*_i32(a,uint32(l0)+304)=b3+1
ak= *_i32(a,uint32(l0)+268)
if ak==aj{goto d
}
Fn22913(m,ak,8402340,0)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
al= *_i32(a,uint32(l0)+268)
*_i32(a,uint32(al)+12)=7
am= *_i32(a,uint32(al)+168)
if am==0{goto d
}
q=am
ay: *_i32(a,uint32(q)+12)=7
b5= *_i32(a,uint32(q)+40)
*_i32(a,uint32(q)+40)=b5+1
an= *_i32(a,uint32(q)+168)
if an!=0{q=an
goto ay
}
goto d
aw: *_i32(a,uint32(l0)+296)=1
goto ax
O: *_i32(a,uint32(d))=c
b6=Fn23042(m,l0,8629251,d)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
*_i32(a,uint32(l4))=b6
goto n
P:cb= *(*int32)(unsafe.Add(a,_consts[129]))
cc=m.T0[cb].(func(*base.Module,int32)int32)(m,F)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
ce=28166848
cf= *(*int32)(unsafe.Add(a,_consts[127]))
*(*int32)(unsafe.Add(a,_consts[127]))=cf-cc
cg=28166884
ch= *(*int32)(unsafe.Add(a,_consts[131]))
*(*int32)(unsafe.Add(a,_consts[131]))=ch-1
goto Q
o:cp= *_i32(a,uint32(l0)+528)
if cp!=0{goto az
}
cr= *(*int32)(unsafe.Add(a,_consts[121]))
if cr!=0{goto aA
}
aB:cz= *(*int32)(unsafe.Add(a,_consts[123]))
m.T0[cz].(func(*base.Module,int32))(m,b)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
f=p
goto c
R:cm= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(b))=cm
*_i32(a,uint32(l0)+344)=b
f=p
goto c
az:Fn22852(m,l0,b)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
f=p
goto c
aA:cs= *(*int32)(unsafe.Add(a,_consts[129]))
ct=m.T0[cs].(func(*base.Module,int32)int32)(m,b)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
cv=28166848
cw= *(*int32)(unsafe.Add(a,_consts[127]))
*(*int32)(unsafe.Add(a,_consts[127]))=cw-ct
cx=28166884
cy= *(*int32)(unsafe.Add(a,_consts[131]))
*(*int32)(unsafe.Add(a,_consts[131]))=cy-1
goto aB
ad:f=0
goto c
ae: *_i32(a,uint32(d)+32)=c
cF=Fn23042(m,l0,8631402,d+32)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
*_i32(a,uint32(l4))=cF
Fn22950(m,b)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
f=1
goto c
s:if aH!=0{goto aC
}
w=6
aD:if uint32(t+w)<=uint32(r){goto aE
}
aF:if t==0{goto u
}
c7=int32(*_u8(a,uint32(O)))
if c7!=0{goto u
}
c8=0
*_u8(a,uint32(O-1))=uint8(c8)
u:c9= *_i32(a,uint32(l1)+28)
aL=2
*_i32(a,uint32(l1)+28)=c9|aL
aM= *_i32(a,uint32(l1)+4)
aN=aM+as
da=int32(*_u16(a,uint32(aN)+10))
db=da|aL
*_u16(a,uint32(aN)+10)=uint16(db)
dc=int32(*_u16(a,uint32(l1)+34))
aO=aM
P=dc
aP=1024
goto av
au:aG=v+1
t=aG
aH=aC
O=aG+e
goto s
ag:at= *_i32(a,uint32(L))
cL=Fn37997(m,at)
a=m.M
e=cL+at+1
goto r
ah:e=9844351
goto r
ai:j=104
k=e
goto e
aj:j=105
k=e+1
goto e
ak:j=101
k=e+4
goto e
ao:l=104
n=s
goto f
ap:l=105
n=s+1
goto f
aq:l=aA
n=s+2
goto f
ar:l=aA
n=s+3
goto f
as:l=101
n=s+4
goto f
aC:w=7
goto aD
aE:x=e+t
aI=r-t+1
aG:c6=int32(*_u8(a,uint32(x+w)))
*_u8(a,uint32(x))=uint8(c6)
aJ=1
aK=aI-aJ
if w!=aK{x=x+aJ
aI=aK
goto aG
}
goto aF
p:di= *_i32(a,uint32(l0)+528)
if di==0{aR=f
goto q
}
Fn22852(m,l0,c)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
g=f
goto b
S:df= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(c))=df
*_i32(a,uint32(l0)+344)=c
g=f
goto b
ab:dl= *(*int32)(unsafe.Add(a,_consts[129]))
dm=m.T0[dl].(func(*base.Module,int32)int32)(m,c)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
do=28166848
dp= *(*int32)(unsafe.Add(a,_consts[127]))
*(*int32)(unsafe.Add(a,_consts[127]))=dp-dm
dq=28166884
dr= *(*int32)(unsafe.Add(a,_consts[131]))
*(*int32)(unsafe.Add(a,_consts[131]))=dr-1
goto ac
}
func Fn23072(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var dX,dY,dZ,b,bz,am,bA,z,d,an,D,A,bB,bC,bD,bE int32
var bF,bG,ao,bH,E,F,aJ,aK,bI,aL,aM,j,G,e,q,aN int32
var H,bJ,bK,bL,bM,bN,bO,ap,bP,bQ,I,aO,bR,bS,bT,r int32
var s,bU,aq,aP,bV,bW,bX,bY,bZ,b0,aQ,b1,J,K,b2,b3 int32
var d0,b4,aR,aS,b5,aT,b6,d1,L,b7,b8,d2,b9,d3,N,aU int32
var ca,cb,cc,aV,cd,ar,ce,cf,d4,cg,aW,ch,aX,ci,t,d5 int32
var as,O,P,cj,ck,cl,cm,cn,co,aY,cp,Q,R,aZ,a0,cq int32
var u,S,cr,d6,d7,T,a1,cs,ct,cu,cv,cw,cx,at,cy,k int32
var U,a2,a3,a4,l,n,o,au,a5,av,a6,cz,cA,cB,cC,cD int32
var cE,a7,cF,V,W,a8,a9,cG,aw,v,X,ba,cH,cI,cJ,cK int32
var cL,cM,ax,cN,Y,Z,bb,bc,ay,bd,az,B,aa,be,cO,cP int32
var cQ,cR,cS,cT,aA,cU,ab,ac,bf,cV,cW,cX,cY,cZ,c0,bg int32
var c1,c2,ad,bh,c3,c4,c5,aB,ae,c6,d8,d9,bi,aC,af,ag int32
var ah,c7,bj,c8,c9,da,db,dc,dd,aD,de,df,ai,bk,dg,dh int32
var di,f,g,h,i,w,x,aE,C,aj,dj,aF,dk,dl,dm,dn int32
var do,dp,bl,dq,dr,ak,bm,ds,dt,du,dv,dw,dx,dy,dz,bn int32
var bo,bp,aG,bq,dA,dB,dC,dD,dE,dF,br,dG,dH,al,bs,dI int32
var dJ,dK,ea,eb,ec,dL,dM,ed,y,dN,ee,p,bt,ef,eg,bu int32
var bv,dO,eh,dP,dQ,dR,bw,bx,ei,by,dS,aH,dT,ej,dU,dV int32
var dW,c int32
var aI int64
dX=m.G0
dY=m.G4
if dX-dY<65536{goto q
}
dZ=m.G0
b=dZ-16
m.G0=b
*_i32(a,uint32(b)+12)=l0
bz=int32(*_u8(a,uint32(l2)))
am=int32(*_u8(a,uint32(l2)+1))
bA=int32(*_u8(a,uint32(l2)+3))
z=l0
d=l1
an=0
e:D=int32(*_u8(a,uint32(z)))
A=z+1
*_i32(a,uint32(b)+12)=A
if base.I32_extend8_s(D)<0{goto r
}
aK=D
bI=A
s:if aK==0{goto t
}
aL=aK
aM=bI
u:if aL==bz{goto v
}
j=aM
G=aL
i:if l3==G{goto w
}
l=j
n=G
o=an
f:au=d+1
a5=int32(*_u8(a,uint32(d)))
if 192<=uint32(a5){goto x
}
aB=au
ae=a5
y:if ae==n{z=l
d=aB
an=o
goto e
}
if bA==0{goto m
}
if 127<uint32(ae|n){goto m
}
c6=255
d8=int32(*_u8(a,uint32(n&c6)+uint32(_consts[135])))
d9=int32(*_u8(a,uint32(ae&c6)+uint32(_consts[135])))
if d8==d9{z=l
d=aB
an=o
goto e
}
m:bi=1
if n!=am{c=bi
goto a
}
if ae==0{c=bi
goto a
}
if l!=o{z=l
d=aB
an=o
goto e
}
c=bi
a:m.G0=b+16
return c
q:base.Wasm_trap_unreachable()
for{}
z:if bA!=0{goto A
}
dL=0
dM=t
B: *_u8(a,uint32(b)+10)=uint8(dL)
*_u8(a,uint32(b)+9)=uint8(dM)
ed= *_i32(a,uint32(b)+12)
y=e
C:dN=b+9
ee=m.G0
p=ee-32
m.G0=p
bt=int32(*_u8(a,uint32(dN)))
if bt!=0{goto D
}
E:eg=Fn37989(m,y,base.I32_extend8_s(bt))
a=m.M
aH=eg
j:m.G0=p+32
dT=aH-y+y
ej=int32(*_u8(a,uint32(dT)))
if ej==0{goto F
}
dU=1
dV=dT+dU
dW=Fn23072(m,ed,dV,l2,l3)
a=m.M
if dW==dU{y=dV
goto C
}
c=dW
goto a
G:c=1
goto a
g:goto G
b:w=f
x=g
aE=0
C=h
n:if x!=45{goto H
}
aj=int32(*_u8(a,uint32(w)))
if aj==93{goto h
}
if aE==0{goto h
}
if aj==0{goto h
}
dj=1
aF=w+dj
if 192<=uint32(aj){goto I
}
dv=aF
dw=aj
J:if uint32(v)<=uint32(dw){goto K
}
dx=C
L:if uint32(v)<uint32(aE){goto M
}
dy=dx
N:bn=dv
bo=0
bp=dy
O:aG=bn+1
bq=int32(*_u8(a,uint32(bn)))
if uint32(bq)<192{w=aG
x=bq
aE=bo
C=bp
goto n
}
dA=int32(*_u8(a,uint32(bq)+uint32(_consts[136])))
dB=int32(*_i8(a,uint32(aG)))
if dB<= -65{goto P
}
dH=aG
al=dA
Q:bs=65533
if al&-2048==55296{goto R
}
dI=al
S:if uint32(al)<128{goto T
}
dJ=dI
U:if al&-2==65534{goto V
}
dK=dJ
W:w=dH
x=dK
aE=bo
C=bp
goto n
k:if aC!=93{goto X
}
ah=af+1
*_i32(a,uint32(b)+12)=ah
c7=base.B2i32(v==93)
bj=int32(*_u8(a,uint32(af)))
if uint32(bj)<192{f=ah
g=bj
h=c7
i=ag
goto b
}
c8=int32(*_u8(a,uint32(bj)+uint32(_consts[136])))
c9=int32(*_i8(a,uint32(ah)))
if c9<= -65{goto Y
}
df=ah
ai=c8
Z:bk=65533
if ai&-2048==55296{goto aa
}
dg=ai
ab:if uint32(ai)<128{goto ac
}
dh=dg
ad:if ai&-2==65534{goto ae
}
di=dh
af:f=df
g=di
h=c7
i=ag
goto b
x:cV=int32(*_u8(a,uint32(a5)+uint32(_consts[136])))
cW=int32(*_i8(a,uint32(au)))
if-65<cW{goto ag
}
cX=au
cY=cV
cZ=cW
ah:c0=cZ&63|cY<<6
bg=cX+1
c1=int32(*_i8(a,uint32(bg)))
if c1< -64{cX=bg
cY=c0
cZ=c1
goto ah
}
c2=bg
ad=c0
ai:bh=65533
if ad&-2048==55296{goto aj
}
c3=ad
ak:if uint32(ad)<128{goto al
}
c4=c3
am:if ad&-2==65534{goto an
}
c5=c4
ao:aB=c2
ae=c5
goto y
ap:av=d+1
a6=int32(*_u8(a,uint32(d)))
if uint32(a6)<192{goto aq
}
cz=int32(*_u8(a,uint32(a6)+uint32(_consts[136])))
cA=int32(*_i8(a,uint32(av)))
if-65<cA{goto ar
}
cB=cz
cC=av
cD=cA
as:cE=cD&63|cB<<6
a7=cC+1
cF=int32(*_i8(a,uint32(a7)))
if cF< -64{cB=cE
cC=a7
cD=cF
goto as
}
V=cE
W=a7
at:a8=65533
if V&-2==65534{aw=W
v=a8
goto l
}
if uint32(V)<128{aw=W
v=a8
goto l
}
if V&-2048==55296{aw=W
v=a8
goto l
}
a9=V
cG=W
au:if a9==0{goto g
}
aw=cG
v=a9
l:X=j+1
*_i32(a,uint32(b)+12)=X
ba=int32(*_u8(a,uint32(j)))
if 192<=uint32(ba){goto av
}
ay=X
bd=ba
aw:az=0
if bd!=94{goto ax
}
B=1
aa=ay+B
*_i32(a,uint32(b)+12)=aa
be=int32(*_u8(a,uint32(ay)))
if uint32(be)<192{aC=be
af=aa
ag=B
goto k
}
cO=int32(*_u8(a,uint32(be)+uint32(_consts[136])))
cP=int32(*_i8(a,uint32(aa)))
if cP<= -65{goto ay
}
ab=cO
ac=aa
az:bf=65533
if ab&-2==65534{goto aA
}
if uint32(ab)<128{goto aB
}
if ab&-2048!=55296{aC=ab
af=ac
ag=B
goto k
}
f=ac
g=bf
h=az
i=B
goto b
w:d7=int32(*_u8(a,uint32(l2)+2))
if d7!=0{goto ap
}
T=j+1
*_i32(a,uint32(b)+12)=T
a1=int32(*_u8(a,uint32(j)))
if 192<=uint32(a1){goto aC
}
a3=T
a4=a1
aD:if a4==0{goto g
}
l=a3
n=a4
o=a3
goto f
t:d6=int32(*_u8(a,uint32(d)))
c=base.B2i32(d6!=0)
goto a
v:e=d
q=aM
c:aN=int32(*_u8(a,uint32(q)))
H=q+1
*_i32(a,uint32(b)+12)=H
if uint32(aN)<192{goto aE
}
bJ=int32(*_u8(a,uint32(aN)+uint32(_consts[136])))
bK=int32(*_i8(a,uint32(H)))
if bK<= -65{goto aF
}
bQ=H
I=bJ
aG:aO=65533
if I&-2048==55296{goto aH
}
bR=I
aI:if uint32(I)<128{goto aJ
}
bS=bR
aK:if I&-2==65534{goto aL
}
bT=bS
aM:r=bT
s=bQ
aN:bU=0
if base.B2i32(base.B2i32(am!=0)&base.B2i32(r==am)==bU)&base.B2i32(r!=bz)==bU{goto aO
}
if r==0{goto aP
}
if l3!=r{t=r
goto o
}
d0=int32(*_u8(a,uint32(l2)+2))
if d0!=0{goto aQ
}
aR=b+12
aS= *_i32(a,uint32(aR))
b5=aS+1
*_i32(a,uint32(aR))=b5
aT=int32(*_u8(a,uint32(aS)))
if 192<=uint32(aT){goto aR
}
aV=aT
aS:if aV!=0{t=aV
goto o
}
c=2
goto a
r:if uint32(D)<192{aL=D
aM=A
goto u
}
bB=int32(*_u8(a,uint32(D)+uint32(_consts[136])))
bC=int32(*_i8(a,uint32(A)))
if bC<= -65{goto aT
}
E=bB
F=A
aU:aJ=65533
if E&-2==65534{j=F
G=aJ
goto i
}
if uint32(E)<128{j=F
G=aJ
goto i
}
if E&-2048==55296{j=F
G=aJ
goto i
}
aK=E
bI=F
goto s
aT:bD=bC
bE=bB
bF=A
aV:bG=bD&63|bE<<6
ao=bF+1
bH=int32(*_i8(a,uint32(ao)))
if bH< -64{bD=bH
bE=bG
bF=ao
goto aV
}
*_i32(a,uint32(b)+12)=ao
E=bG
F=ao
goto aU
aE:r=aN
s=H
goto aN
aF:bL=H
bM=bJ
bN=bK
aW:bO=bN&63|bM<<6
ap=bL+1
bP=int32(*_i8(a,uint32(ap)))
if bP< -64{bL=ap
bM=bO
bN=bP
goto aW
}
*_i32(a,uint32(b)+12)=ap
bQ=ap
I=bO
goto aG
aH:bR=aO
goto aI
aJ:bS=aO
goto aK
aL:bT=aO
goto aM
aO:if r!=am{q=s
goto c
}
aq=e+1
aP=int32(*_u8(a,uint32(e)))
if uint32(aP)<192{goto aX
}
bV=int32(*_u8(a,uint32(aP)+uint32(_consts[136])))
bW=int32(*_i8(a,uint32(aq)))
if-65<bW{goto aY
}
bX=bV
bY=aq
bZ=bW
aZ:b0=bZ&63|bX<<6
aQ=bY+1
b1=int32(*_i8(a,uint32(aQ)))
if b1< -64{bX=b0
bY=aQ
bZ=b1
goto aZ
}
J=b0
K=aQ
a0:if J&-2==65534{e=K
q=s
goto c
}
if uint32(J)<128{e=K
q=s
goto c
}
if J&-2048==55296{e=K
q=s
goto c
}
b2=J
b3=K
a1:if b2!=0{e=b3
q=s
goto c
}
c=2
goto a
aX:b2=aP
b3=aq
goto a1
aY:J=bV
K=aq
goto a0
aP:c=0
goto a
o:if uint32(t)<128{goto z
}
d5= *_i32(a,uint32(b)+12)
as=e
p:O=as+1
P=int32(*_u8(a,uint32(as)))
if 0<=base.I32_extend8_s(P){goto a2
}
if uint32(P)<192{goto a3
}
cj=int32(*_u8(a,uint32(P)+uint32(_consts[136])))
ck=int32(*_i8(a,uint32(O)))
if-65<ck{goto a4
}
cl=cj
cm=O
cn=ck
a5:co=cn&63|cl<<6
aY=cm+1
cp=int32(*_i8(a,uint32(aY)))
if cp< -64{cl=co
cm=aY
cn=cp
goto a5
}
Q=co
R=aY
a6:aZ=65533
if Q&-2==65534{u=R
S=aZ
goto d
}
if uint32(Q)<128{u=R
S=aZ
goto d
}
if Q&-2048==55296{u=R
S=aZ
goto d
}
a0=Q
cq=R
a7:if a0!=0{u=cq
S=a0
goto d
}
c=2
goto a
a8:cd=b4
ar=e
a9:ce=Fn23072(m,s-1,ar,l2,l3)
a=m.M
if ce!=1{c=ce
goto a
}
if uint32(cd&255)<192{goto ba
}
cg=ar
bb:aW=cg+1
ch=int32(*_i8(a,uint32(aW)))
if ch< -64{cg=aW
goto bb
}
aX=ch
ci=aW
bc:if aX&255!=0{cd=aX
ar=ci
goto a9
}
c=2
goto a
aQ:b4=int32(*_u8(a,uint32(e)))
if b4!=0{goto a8
}
c=2
goto a
aR:b6=int32(*_u8(a,uint32(aT)+uint32(_consts[136])))
d1=int32(*_i8(a,uint32(b5)))
if d1<= -65{goto bd
}
N=b6
be:aU=65533
if N&-2048==55296{goto bf
}
ca=N
bg:if uint32(N)<128{goto bh
}
cb=ca
bi:if N&-2==65534{goto bj
}
cc=cb
bk:aV=cc
goto aS
bd:L=aS+2
b7=b6
bl: *_i32(a,uint32(aR))=L
b8=1
d2=int32(*_u8(a,uint32(L-b8)))
b9=d2&63|b7<<6
d3=int32(*_i8(a,uint32(L)))
if d3< -64{L=L+b8
b7=b9
goto bl
}
N=b9
goto be
bf:ca=aU
goto bg
bh:cb=aU
goto bi
bj:cc=aU
goto bk
ba:cf=ar+1
d4=int32(*_u8(a,uint32(cf)))
aX=d4
ci=cf
goto bc
bm:c=cr
goto a
d:if t!=S{as=u
goto p
}
cr=Fn23072(m,d5,u,l2,l3)
a=m.M
if cr==1{as=u
goto p
}
goto bm
a2:a0=P
cq=O
goto a7
a3:u=O
S=P
goto d
a4:Q=cj
R=O
goto a6
aC:cs=int32(*_u8(a,uint32(a1)+uint32(_consts[136])))
ct=int32(*_i8(a,uint32(T)))
if ct<= -65{goto bn
}
k=T
U=cs
bo:a2=65533
if U&-2==65534{goto bp
}
if uint32(U)<128{goto bq
}
if U&-2048==55296{l=k
n=a2
o=k
goto f
}
a3=k
a4=U
goto aD
bn:cu=T
cv=cs
cw=ct
br:cx=cw&63|cv<<6
at=cu+1
cy=int32(*_i8(a,uint32(at)))
if cy< -64{cu=at
cv=cx
cw=cy
goto br
}
*_i32(a,uint32(b)+12)=at
k=at
U=cx
goto bo
bp:l=k
n=a2
o=k
goto f
bq:l=k
n=a2
o=k
goto f
aq:a9=a6
cG=av
goto au
ar:V=cz
W=av
goto at
av:cH=int32(*_u8(a,uint32(ba)+uint32(_consts[136])))
cI=int32(*_i8(a,uint32(X)))
if cI<= -65{goto bs
}
Y=X
Z=cH
bt:bb=0
bc=65533
if Z&-2==65534{goto bu
}
if uint32(Z)<128{goto bv
}
if Z&-2048==55296{f=Y
g=bc
h=0
i=bb
goto b
}
ay=Y
bd=Z
goto aw
bs:cJ=X
cK=cI
cL=cH
bw:cM=cK&63|cL<<6
ax=cJ+1
cN=int32(*_i8(a,uint32(ax)))
if cN< -64{cJ=ax
cK=cN
cL=cM
goto bw
}
*_i32(a,uint32(b)+12)=ax
Y=ax
Z=cM
goto bt
bu:f=Y
g=bc
h=0
i=bb
goto b
bv:f=Y
g=bc
h=0
i=bb
goto b
ax:aC=bd
af=ay
ag=0
goto k
ay:cQ=cP
cR=cO
cS=aa
bx:cT=cQ&63|cR<<6
aA=cS+1
cU=int32(*_i8(a,uint32(aA)))
if cU< -64{cQ=cU
cR=cT
cS=aA
goto bx
}
*_i32(a,uint32(b)+12)=aA
ab=cT
ac=aA
goto az
aA:f=ac
g=bf
h=az
i=B
goto b
aB:f=ac
g=bf
h=az
i=B
goto b
ag:c2=au
ad=cV
goto ai
aj:c3=bh
goto ak
al:c4=bh
goto am
an:c5=bh
goto ao
X:f=af
g=aC
h=az
i=ag
goto b
Y:da=ah
db=c8
dc=c9
by:dd=dc&63|db<<6
aD=da+1
de=int32(*_i8(a,uint32(aD)))
if de< -64{da=aD
db=dd
dc=de
goto by
}
*_i32(a,uint32(b)+12)=aD
df=aD
ai=dd
goto Z
aa:dg=bk
goto ab
ac:dh=bk
goto ad
ae:di=bk
goto af
h:if x==v{goto bz
}
dz=C
bA:bn=w
bo=x
bp=dz
goto O
bB: *_i32(a,uint32(b)+12)=w
if C!=i{z=w
d=aw
goto e
}
goto g
H:if x==0{goto g
}
if x==93{goto bB
}
goto h
I:dk=int32(*_u8(a,uint32(aj)+uint32(_consts[136])))
dl=int32(*_i8(a,uint32(aF)))
if dl<= -65{goto bC
}
dr=aF
ak=dk
bD:bm=65533
if ak&-2048==55296{goto bE
}
ds=ak
bF:if uint32(ak)<128{goto bG
}
dt=ds
bH:if ak&-2==65534{goto bI
}
du=dt
bJ:dv=dr
dw=du
goto J
bC:dm=aF
dn=dk
do=dl
bK:dp=do&63|dn<<6
bl=dm+1
dq=int32(*_i8(a,uint32(bl)))
if dq< -64{dm=bl
dn=dp
do=dq
goto bK
}
dr=bl
ak=dp
goto bD
bE:ds=bm
goto bF
bG:dt=bm
goto bH
bI:du=bm
goto bJ
K:dx=dj
goto L
M:dy=C
goto N
bz:dz=1
goto bA
P:dC=aG
dD=dA
dE=dB
bL:dF=dE&63|dD<<6
br=dC+1
dG=int32(*_i8(a,uint32(br)))
if dG< -64{dC=br
dD=dF
dE=dG
goto bL
}
dH=br
al=dF
goto Q
R:dI=bs
goto S
T:dJ=bs
goto U
V:dK=bs
goto W
A:ea=0
*_u8(a,uint32(b)+11)=uint8(ea)
eb=int32(*_u8(a,uint32(t)+uint32(_consts[135])))
ec=int32(*_u8(a,uint32(t)+uint32(_consts[137])))
dL=eb
dM=(ec^ -1| -33)&t
goto B
bM:aI=0
*_i64(a,uint32(p)+24)=aI
*_i64(a,uint32(p)+16)=aI
*_i64(a,uint32(p)+8)=aI
*_i64(a,uint32(p))=aI
bu=b+10
bv=bt
bN:dO=p+int32(uint32(bv)>>3)&28
eh= *_i32(a,uint32(dO))
dP=1
*_i32(a,uint32(dO))=int32(int64(eh)|int64(dP<<(uint(bv)%32)))
dQ=int32(*_u8(a,uint32(bu)))
if dQ!=0{bu=bu+dP
bv=dQ
goto bN
}
dR=int32(*_u8(a,uint32(y)))
if dR==0{aH=y
goto j
}
bw=y
bx=dR
bO:ei= *_i32(a,uint32(p+int32(uint32(bx)>>3)&28))
if int32(uint32(ei)>>(uint(bx)%32))&1!=0{aH=bw
goto j
}
by=bw+1
dS=int32(*_u8(a,uint32(by)))
if dS!=0{bw=by
bx=dS
goto bO
}
aH=by
goto j
D:ef=int32(*_u8(a,uint32(dN)+1))
if ef!=0{goto bM
}
goto E
F:c=2
goto a
}
func Fn23193(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var O,cD,b,cE,cF,aE,u,cG,cH,aF,cI,aG,cJ,cK,cL,cM int32
var cN,aH,cO,cP,aI,cQ,cR,aJ,cS,cT,cU,cV,aK,cW,aL,cX int32
var cY,aM,cZ,c0,c1,c2,aN,aO,aP,c3,c4,c5,aQ,aR,aS,c6 int32
var aT,c7,c8,aU,c9,aV,da,db,aW,dc,aX,aY,dd,de,aZ,df int32
var a0,dg,dh,di,dj,a1,dk,dl,a2,dm,l,a3,a4,P,a5,Q int32
var a6,a7,a8,a9,v,ba,R,S,bb,bc,q,T,U,bd,be,w int32
var bf,V,dn,W,do,bg,bh,bi,bj,dp,X,bk,dq,Y,bl,Z int32
var bm,bn,dr,bo,ds,dt,c,du,dv,bp,bq,br,bs,aa,ab,x int32
var y,g,bt,dw,dx,bu,dy,dz,ac,ad,bv,dA,ae,bw,z,bx int32
var by,af,ag,A,bz,dB,dC,bA,dD,r,ah,bB,bC,bD,bE,bF int32
var dE,bG,ai,bH,bI,B,aj,dF,dG,bJ,bK,bL,dH,ak,bM,dI int32
var al,bN,am,bO,o,dJ,bP,dK,bQ,dL,dM,an,ao,ap,s,C int32
var t,aq,dN,D,bR,ar,E,as,dO,dP,dQ,dR,dS,dT,dU,dV int32
var dW,dX,F,G,dY,bS,bT,dZ,bU,d0,d1,bV,bW,d2,bX,bY int32
var d3,bZ,b0,d4,d5,e,f,d6,b1,d7,d8,d9,ea,n,b2,eb int32
var ec,b3,ed,ee,b4,ef,b5,b6,eg,b7,eh,ei,ej,ek,el,b8 int32
var em,en,b9,eo,ep,ca,eq,er,es,et,eu,cb,ev,ew,cc,ex int32
var ey,cd,ez,eA,eB,eC,eD,ce,eE,eF,at,eG,cf,eH,cg,eI int32
var eJ,eK,eL,H,eM,eN,eO,eP,d,eQ,ch,eR,eS,eT,eU,au int32
var av,I,eV,eW,ci,eX,eY,eZ,e0,cj,e1,h,i,j,e2,aw int32
var e3,e4,k,ax,ck,cl,cm,e5,cn,J,ay,co,cp,az,e6,e7 int32
var e8,e9,fa,fb,fc,fd,fe,ff,fg,fh,aA,aB,cq,fi,cr,fj int32
var fk,fl,fm,fn,cs,ct,cu,cv,fo,K,L int32
var p,fp,fq,fr,aC,cw,cx,N,cy,cz,cA,aD,cB,fs,ft,cC int64
var fu,fv,fw,fx,fy,fz,fA,fB,fC,fD,fE,fF int64
_,_,_,_,_,_,_,_,_,_,_,_=cU,dS,dU,ej,es,eB,eK,eT,eZ,fa,fc,fl
O=0
cD=m.G0
b=cD-112
m.G0=b
cE= *_i32(a,uint32(l0)+24)
if O<cE{goto x
}
y:u=Fn23190(m,l0,0,b+48)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
if u!=0{goto z
}
A:cI= *_i32(a,uint32(b)+48)
if cI==0{goto B
}
aG=u
C:cJ=Fn23195(m,l0,l1)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
if cJ==0{cj=aG
goto l
}
B:cL=int32(*_u8(a,uint32(l0)+50))
if cL!=0{goto m
}
cM=int32(*_u8(a,uint32(l0)+46))
if cM&2==0{goto m
}
cN=int32(*_u8(a,uint32(l0)+43))
if cN!=0{goto D
}
aH= *_i32(a,uint32(l0)+4)
cO= *_i32(a,uint32(aH))
cP= *_i32(a,uint32(cO)+56)
aI=m.T0[cP].(func(*base.Module,int32,int32,int32,int32)int32)(m,aH,0,1,6)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
if aI!=0{h=l0
i=aI
j=b
goto c
}
cR=int32(*_u8(a,uint32(l0)+43))
if cR!=0{goto E
}
aJ= *_i32(a,uint32(l0)+4)
cS= *_i32(a,uint32(aJ))
cT= *_i32(a,uint32(cS)+56)
cU=m.T0[cT].(func(*base.Module,int32,int32,int32,int32)int32)(m,aJ,0,1,5)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
h=l0
i=264
j=b
c:e2=int32(*_u8(a,uint32(h)+50))
if e2==0{K=i
L=j
goto f
}
if i==0{goto F
}
k=h
ax=i
ck=j
cl=h+50
G:cm= *_i32(a,uint32(k)+24)
if 0<cm{goto H
}
I:fi=int32(*_u8(a,uint32(k)+43))
if fi!=2{goto J
}
K:fn=0
*_u8(a,uint32(cl))=uint8(fn)
if ax==522{goto L
}
cs=ax
M:ct=k
cu=ck
cv=cs
N:fo=0
*_u8(a,uint32(ct)+43)=uint8(fo)
K=cv
L=cu
f:m.G0=L+112
return K
F:ct=h
cu=j
cv=0
goto N
O: *_i32(a,uint32(b)+8)=9116851
*_i32(a,uint32(b)+4)=70265
*_i32(a,uint32(b))=8945188
aw=14
Fn22847(m,aw,9158234,b)
a=m.M
e3=m.ExcPending
if e3!=0{goto a
}
e4=int32(*_u8(a,uint32(l0)+50))
if e4==0{K=aw
L=b
goto f
}
k=l0
ax=aw
ck=b
cl=l0+50
goto G
l:e1= *_i32(a,uint32(l0)+52)
if e1!=3007000{goto O
}
h=l0
i=cj
j=b
goto c
x:cF= *_i32(a,uint32(l0)+32)
aE= *_i32(a,uint32(cF))
*_i32(a,uint32(b)+48)=aE
if aE!=0{aG=O
goto C
}
goto y
a:return 0
z:if u!=1288{K=u
L=b
goto f
}
cH=2
*_u8(a,uint32(l0)+43)=uint8(cH)
aF=1
*_u8(a,uint32(l0)+50)=uint8(aF)
*_i32(a,uint32(l1))=aF
goto A
m:aK=int32(*_u8(a,uint32(l0)+44))
if aK==0{goto P
}
Q:c1= *_i32(a,uint32(l0)+24)
if 0<c1{goto R
}
S:aO=0
aP=Fn23190(m,l0,aO,b+48)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
if aP!=0{av=aO
I=aP
goto n
}
T:c4=Fn23195(m,l0,l1)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
if c4==0{goto U
}
aQ=int32(*_u8(a,uint32(l0)+45))
aR=2-aQ
aS=aQ+1
c6=int32(*_u8(a,uint32(l0)+43))
if c6==0{goto V
}
W:p=0
*_i64(a,uint32(l0)+92)=p
*_i64(a,uint32(l0)+84)=p
*_i64(a,uint32(l0)+76)=p
*_i64(a,uint32(l0)+68)=p
*_i64(a,uint32(l0)+60)=p
*_i64(a,uint32(l0)+52)=p
aV= *_i32(a,uint32(l0)+8)
da= *_i32(a,uint32(aV))
db= *_i32(a,uint32(da)+24)
aW=m.T0[db].(func(*base.Module,int32,int32)int32)(m,aV,b+104)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
if aW!=0{d=aW
goto b
}
aX=0
fp= *_i64(a,uint32(b)+104)
if fp<33{F=aX
G=O
goto o
}
aY= *_i32(a,uint32(l0)+8)
dd= *_i32(a,uint32(aY))
de= *_i32(a,uint32(dd)+8)
aZ=m.T0[de].(func(*base.Module,int32,int32,int32,int64)int32)(m,aY,b- -64,32,0)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
if aZ!=0{d=aZ
goto b
}
a0=int32(*_u8(a,uint32(b)+67))
dg=int32(*_u8(a,uint32(b)+65))
dh=int32(*_u8(a,uint32(b)+64))
di=int32(*_u8(a,uint32(b)+66))
if a0&254|(dg<<16|dh<<24|di<<8)!=931071618{goto d
}
dj=int32(*_u8(a,uint32(b)+74))
a1=dj<<8
dk=int32(*_u8(a,uint32(b)+73))
dl=int32(*_u8(a,uint32(b)+72))
a2=dk<<16|dl<<24
dm=int32(*_u8(a,uint32(b)+75))
l=a1|(a2|dm)
if l&(l-1)!=0{goto d
}
if uint32(l-65537)<4294902271{goto d
}
*_i32(a,uint32(l0)+36)=l
fq= *_i64(a,uint32(b)+80)
*_i64(a,uint32(l0)+84)=fq
a3=1
a4=a0&a3
*_u8(a,uint32(l0)+65)=uint8(a4)
P= *_i32(a,uint32(b)+76)
a5=8
*_i32(a,uint32(l0)+112)=int32(uint32((P^base.I32_rotr(P,int32(16)))&-16711936)>>(uint(a5)%32))^base.I32_rotr(P,a5)
Q=b- -64
a6=0
a7=l0+76
a8=0
a9=Q+24
if a4^a3==0{goto X
}
w=Q
bf=a8
V=a6
Y:dn= *_i32(a,uint32(w))
W=dn+(bf+V)
do= *_i32(a,uint32(w+4))
bg=W+(do+V)
bh=w+8
if uint32(bh)<uint32(a9){w=bh
bf=W
V=bg
goto Y
}
bi=W
bj=bg
Z: *_i32(a,uint32(a7)+4)=bj
*_i32(a,uint32(a7))=bi
dp= *_i32(a,uint32(l0)+76)
X= *_i32(a,uint32(b)+88)
bk=8
if dp!=int32(uint32((X^base.I32_rotr(X,int32(16)))&-16711936)>>(uint(bk)%32))^base.I32_rotr(X,bk){goto d
}
dq= *_i32(a,uint32(l0)+80)
Y= *_i32(a,uint32(b)+92)
bl=8
if dq!=int32(uint32((Y^base.I32_rotr(Y,int32(16)))&-16711936)>>(uint(bl)%32))^base.I32_rotr(Y,bl){goto d
}
Z= *_i32(a,uint32(b)+68)
bm=8
if int32(uint32((Z^base.I32_rotr(Z,int32(16)))&-16711936)>>(uint(bm)%32))^base.I32_rotr(Z,bm)!=3007000{goto aa
}
bo=7
ds=Fn22857(m)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
if ds!=0{d=bo
goto b
}
c=Fn22859(m,base.I64_extend_i32_u(l+32792))
a=m.M
du=m.ExcPending
if du!=0{goto a
}
if c==0{d=bo
goto b
}
dv=int32(uint32(a2)>>16)|a1
bp=24
bq=c+bp
br=bq+l
fr= *_i64(a,uint32(b)+104)
bs=l+bp
aC=base.I64_extend_i32_u(bs)
cw=base.I64_div_s(fr-32,aC)
cx=cw&4294967295
aa=base.I32_wrap_i64(cw)
ab=0
x=ab
y=ab
g=ab
N=4062
ab:bt=b+60
dw= *_i32(a,uint32(l0)+24)
if g<dw{goto ac
}
ad:dy=Fn23190(m,l0,g,bt)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
ac=dy
ae:ad= *_i32(a,uint32(b)+60)
if ad==0{ar=x
E=ac
as=y
goto p
}
bv=g<<2
dA= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(bv+dA))=br
ae=1
bw=g<<12
if g!=0{goto af
}
z=ae
ag:bx=bw|4062
if uint32(bx)<uint32(aa){goto ah
}
by=aa
ai:if uint32(by)<uint32(z){s=x
C=ac
t=y
aq=ae
goto q
}
if uint64(N)<uint64(cx){goto aj
}
cy=cx
ak:cz=base.I64_extend_i32_u(z)
cA=1
af=x
ag=y
A=z
aD=aC*(cz-cA)+32
cB=cy-cz+cA
al:bz= *_i32(a,uint32(l0)+8)
dB= *_i32(a,uint32(bz))
dC= *_i32(a,uint32(dB)+8)
bA=m.T0[dC].(func(*base.Module,int32,int32,int32,int64)int32)(m,bz,c,bs,aD)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
if bA!=0{ap=bA
goto g
}
r=0
fs= *_i64(a,uint32(l0)+84)
ft= *_i64(a,uint32(c)+8)
if fs!=ft{o=r
goto e
}
ah= *_i32(a,uint32(c))
bB=8
bC=int32(uint32((ah^base.I32_rotr(ah,int32(16)))&-16711936)>>(uint(bB)%32))^base.I32_rotr(ah,bB)
if bC==0{o=r
goto e
}
bD= *_i32(a,uint32(l0)+36)
if bD==0{o=r
goto e
}
bE=l0+76
bF= *_i32(a,uint32(l0)+80)
dE= *_i32(a,uint32(l0)+76)
bG=int32(*_u8(a,uint32(l0)+65))
if bG!=0{goto am
}
dF= *_i32(a,uint32(c))
dG= *_i32(a,uint32(c)+4)
bJ=dF
bK=dG
an:bL=bJ+(bF+dE)
*_i32(a,uint32(l0)+76)=bL
*_i32(a,uint32(l0)+80)=bK+bF+bL
Fn23196(m,base.B2i32(bG==0),bq,bD,bE,bE)
a=m.M
dH= *_i32(a,uint32(l0)+76)
ak= *_i32(a,uint32(c)+16)
bM=8
if dH!=int32(uint32((ak^base.I32_rotr(ak,int32(16)))&-16711936)>>(uint(bM)%32))^base.I32_rotr(ak,bM){o=r
goto e
}
dI= *_i32(a,uint32(l0)+80)
al= *_i32(a,uint32(c)+20)
bN=8
if dI!=int32(uint32((al^base.I32_rotr(al,int32(16)))&-16711936)>>(uint(bN)%32))^base.I32_rotr(al,bN){o=r
goto e
}
*_i32(a,uint32(b+56))=bC
am= *_i32(a,uint32(c)+4)
bO=8
*_i32(a,uint32(b+52))=int32(uint32((am^base.I32_rotr(am,int32(16)))&-16711936)>>(uint(bO)%32))^base.I32_rotr(am,bO)
o=1
e:if o==0{goto ao
}
dJ= *_i32(a,uint32(b)+56)
bP=Fn23197(m,l0,A,dJ)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
if bP!=0{ap=bP
goto g
}
bQ= *_i32(a,uint32(b)+52)
if bQ!=0{goto ap
}
an=af
ao=ag
aq:cC=cB-1
if cC!=0{af=an
ag=ao
A=A+1
aD=aD+aC
cB=cC
goto al
}
s=an
C=0
t=ao
aq=ae
q:dN= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(dN+bv))=ad
if g!=0{goto ar
}
D=136
as:bR=32768-D
if bR!=0{goto at
}
au:if aq==0{ar=s
E=C
as=t
goto p
}
if g!=int32(uint32(aa+33)>>12){x=s
y=t
g=g+1
N=N+4096
goto ab
}
ar=s
E=C
as=t
p:dO= *(*int32)(unsafe.Add(a,_consts[121]))
if dO!=0{goto av
}
aw:dW= *(*int32)(unsafe.Add(a,_consts[123]))
m.T0[dW].(func(*base.Module,int32))(m,c)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
if E!=0{d=E
goto b
}
F=ar
G=as
o:dY=1
*_u8(a,uint32(l0)+64)=uint8(dY)
bS=3007000
*_i32(a,uint32(l0)+52)=bS
*_i32(a,uint32(l0)+80)=G
*_i32(a,uint32(l0)+76)=F
bT= *_i32(a,uint32(l0)+56)
dZ= *_i32(a,uint32(l0)+60)
bU=bT+dZ+6014000
d0= *_i32(a,uint32(l0)+68)
d1= *_i32(a,uint32(l0)+64)
bV=bT+d1+bU+bS
bW=bU+d0+bV
d2= *_i32(a,uint32(l0)+72)
bX=d2+bV+bW
bY=bW+F+bX
d3= *_i32(a,uint32(l0)+84)
bZ=bX+G+bY
b0=bY+d3+bZ
*_i32(a,uint32(l0)+92)=b0
d4= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(l0)+96)=bZ+d4+b0
d5= *_i32(a,uint32(l0)+32)
e= *_i32(a,uint32(d5))
f=l0+52
fu= *_i64(a,uint32(f)+32)
*_i64(a,uint32(e)+80)=fu
fv= *_i64(a,uint32(f)+24)
*_i64(a,uint32(e)+72)=fv
fw= *_i64(a,uint32(f)+16)
*_i64(a,uint32(e)+64)=fw
fx= *_i64(a,uint32(f)+8)
*_i64(a,uint32(e)+56)=fx
fy= *_i64(a,uint32(f))
*_i64(a,uint32(e)+48)=fy
fz= *_i64(a,uint32(f)+40)
*_i64(a,uint32(e)+88)=fz
d6=int32(*_u8(a,uint32(l0)+43))
if d6!=2{goto ax
}
ay:fA= *_i64(a,uint32(f)+40)
*_i64(a,uint32(e)+40)=fA
fB= *_i64(a,uint32(f)+32)
*_i64(a,uint32(e)+32)=fB
fC= *_i64(a,uint32(f)+24)
*_i64(a,uint32(e)+24)=fC
fD= *_i64(a,uint32(f)+16)
*_i64(a,uint32(e)+16)=fD
fE= *_i64(a,uint32(f)+8)
*_i64(a,uint32(e)+8)=fE
fF= *_i64(a,uint32(f))
*_i64(a,uint32(e))=fF
ea= *_i32(a,uint32(l0)+32)
n= *_i32(a,uint32(ea))
b2=0
*_i32(a,uint32(n)+96)=b2
eb= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(n)+128)=eb
*_i32(a,uint32(n)+100)=b2
ec=int32(*_u8(a,uint32(l0)+43))
if ec!=0{goto r
}
b3= *_i32(a,uint32(l0)+4)
ed= *_i32(a,uint32(b3))
ee= *_i32(a,uint32(ed)+56)
b4=m.T0[ee].(func(*base.Module,int32,int32,int32,int32)int32)(m,b3,4,1,10)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
switch b4{case 0:goto r
default:d=b4
case 5:goto s
}
b:eQ=int32(*_u8(a,uint32(l0)+43))
if eQ!=0{au=d
goto t
}
ch= *_i32(a,uint32(l0)+4)
eR= *_i32(a,uint32(ch))
eS= *_i32(a,uint32(eR)+56)
eT=m.T0[eS].(func(*base.Module,int32,int32,int32,int32)int32)(m,ch,aS,aR,9)
a=m.M
eU=m.ExcPending
if eU!=0{goto a
}
au=d
t: *_i32(a,uint32(l1))=1
av=0
I=au
n:if aK!=0{goto u
}
eV=0
*_u8(a,uint32(l0)+44)=uint8(eV)
eW=int32(*_u8(a,uint32(l0)+43))
if eW!=0{goto u
}
ci= *_i32(a,uint32(l0)+4)
eX= *_i32(a,uint32(ci))
eY= *_i32(a,uint32(eX)+56)
eZ=m.T0[eY].(func(*base.Module,int32,int32,int32,int32)int32)(m,ci,0,1,9)
a=m.M
e0=m.ExcPending
if e0!=0{goto a
}
u:if av==0{h=l0
i=I
j=b
goto c
}
cj=I
goto l
D:h=l0
i=264
j=b
goto c
E:h=l0
i=264
j=b
goto c
P:cW=int32(*_u8(a,uint32(l0)+43))
if cW==0{goto az
}
aA:c0=2
*_u8(a,uint32(l0)+44)=uint8(c0)
goto Q
az:aL= *_i32(a,uint32(l0)+4)
cX= *_i32(a,uint32(aL))
cY= *_i32(a,uint32(cX)+56)
aM=m.T0[cY].(func(*base.Module,int32,int32,int32,int32)int32)(m,aL,0,1,10)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
if aM!=0{h=l0
i=aM
j=b
goto c
}
goto aA
R:c2= *_i32(a,uint32(l0)+32)
aN= *_i32(a,uint32(c2))
*_i32(a,uint32(b)+48)=aN
if aN!=0{goto T
}
goto S
U:av=1
I=0
goto n
V:aT= *_i32(a,uint32(l0)+4)
c7= *_i32(a,uint32(aT))
c8= *_i32(a,uint32(c7)+56)
aU=m.T0[c8].(func(*base.Module,int32,int32,int32,int32)int32)(m,aT,aS,aR,10)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
if aU!=0{au=aU
goto t
}
goto W
d:F=aX
G=0
goto o
X:v=Q
ba=a8
R=a6
aB:S= *_i32(a,uint32(v+4))
bb=16
bc= -16711936
q=8
T= *_i32(a,uint32(v))
U=ba+R+(int32(uint32((T^base.I32_rotr(T,bb))&bc)>>(uint(q)%32))^base.I32_rotr(T,q))
bd=int32(uint32((S^base.I32_rotr(S,bb))&bc)>>(uint(q)%32))^base.I32_rotr(S,q)+R+U
be=v+q
if uint32(be)<uint32(a9){v=be
ba=U
R=bd
goto aB
}
bi=U
bj=bd
goto Z
aa: *_i32(a,uint32(b)+40)=9116851
*_i32(a,uint32(b)+36)=68990
*_i32(a,uint32(b)+32)=8945188
bn=14
Fn22847(m,bn,9158234,b+32)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
d=bn
goto b
ac:dx= *_i32(a,uint32(l0)+32)
bu= *_i32(a,uint32(dx+g<<2))
*_i32(a,uint32(bt))=bu
if bu!=0{ac=0
goto ae
}
goto ad
af:z=bw-33
goto ag
ah:by=bx
goto ai
aj:cy=N
goto ak
g:s=af
C=ap
t=ag
aq=0
goto q
am:ai= *_i32(a,uint32(c))
bH=16
bI= -16711936
B=8
aj= *_i32(a,uint32(c)+4)
bJ=int32(uint32((ai^base.I32_rotr(ai,bH))&bI)>>(uint(B)%32))^base.I32_rotr(ai,B)
bK=int32(uint32((aj^base.I32_rotr(aj,bH))&bI)>>(uint(B)%32))^base.I32_rotr(aj,B)
goto an
ao:ap=0
goto g
ap: *_i32(a,uint32(l0)+72)=bQ
*_i32(a,uint32(l0)+68)=A
*_u16(a,uint32(l0)+66)=uint16(dv)
dL= *_i32(a,uint32(l0)+80)
dM= *_i32(a,uint32(l0)+76)
an=dM
ao=dL
goto aq
ar:D=0
goto as
at:base.MemoryCopy(m,D+ad,D+br,bR)
goto au
av:dP= *(*int32)(unsafe.Add(a,_consts[129]))
dQ=m.T0[dP].(func(*base.Module,int32)int32)(m,c)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
dS=28166848
dT= *(*int32)(unsafe.Add(a,_consts[127]))
*(*int32)(unsafe.Add(a,_consts[127]))=dT-dQ
dU=28166884
dV= *(*int32)(unsafe.Add(a,_consts[131]))
*(*int32)(unsafe.Add(a,_consts[131]))=dV-1
goto aw
ax:b1= *_i32(a,uint32(l0)+4)
d7= *_i32(a,uint32(b1))
d8= *_i32(a,uint32(d7)+60)
m.T0[d8].(func(*base.Module,int32))(m,b1)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
goto ay
h:eM= *_i32(a,uint32(l0)+72)
if eM==0{d=H
goto b
}
eN= *_i32(a,uint32(l0)+68)
eO= *_i32(a,uint32(l0)+108)
*_i32(a,uint32(b)+20)=eO
*_i32(a,uint32(b)+16)=eN
Fn22847(m,283,8618254,b+16)
a=m.M
eP=m.ExcPending
if eP!=0{goto a
}
d=H
goto b
i: *_i32(a,uint32(n)+116)= -1
cf=0
eH=int32(*_u8(a,uint32(l0)+43))
if eH!=0{H=cf
goto h
}
cg= *_i32(a,uint32(l0)+4)
eI= *_i32(a,uint32(cg))
eJ= *_i32(a,uint32(eI)+56)
eK=m.T0[eJ].(func(*base.Module,int32,int32,int32,int32)int32)(m,cg,7,1,9)
a=m.M
eL=m.ExcPending
if eL!=0{goto a
}
H=cf
goto h
v:eD=int32(*_u8(a,uint32(l0)+43))
if eD!=0{goto i
}
ce= *_i32(a,uint32(l0)+4)
eE= *_i32(a,uint32(ce))
eF= *_i32(a,uint32(eE)+56)
at=m.T0[eF].(func(*base.Module,int32,int32,int32,int32)int32)(m,ce,7,1,10)
a=m.M
eG=m.ExcPending
if eG!=0{goto a
}
switch at{case 0:goto i
default:d=at
goto b
case 5:H=at
goto h
}
j: *_i32(a,uint32(n)+112)= -1
ey=int32(*_u8(a,uint32(l0)+43))
if ey!=0{goto i
}
cd= *_i32(a,uint32(l0)+4)
ez= *_i32(a,uint32(cd))
eA= *_i32(a,uint32(ez)+56)
eB=m.T0[eA].(func(*base.Module,int32,int32,int32,int32)int32)(m,cd,6,1,9)
a=m.M
eC=m.ExcPending
if eC!=0{goto a
}
goto v
w:eu=int32(*_u8(a,uint32(l0)+43))
if eu!=0{goto j
}
cb= *_i32(a,uint32(l0)+4)
ev= *_i32(a,uint32(cb))
ew= *_i32(a,uint32(ev)+56)
cc=m.T0[ew].(func(*base.Module,int32,int32,int32,int32)int32)(m,cb,6,1,10)
a=m.M
ex=m.ExcPending
if ex!=0{goto a
}
switch cc{case 0:goto j
default:d=cc
goto b
case 5:goto v
}
k: *_i32(a,uint32(n)+108)= -1
ep=int32(*_u8(a,uint32(l0)+43))
if ep!=0{goto j
}
ca= *_i32(a,uint32(l0)+4)
eq= *_i32(a,uint32(ca))
er= *_i32(a,uint32(eq)+56)
es=m.T0[er].(func(*base.Module,int32,int32,int32,int32)int32)(m,ca,5,1,9)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
goto w
s:el=int32(*_u8(a,uint32(l0)+43))
if el!=0{goto k
}
b8= *_i32(a,uint32(l0)+4)
em= *_i32(a,uint32(b8))
en= *_i32(a,uint32(em)+56)
b9=m.T0[en].(func(*base.Module,int32,int32,int32,int32)int32)(m,b8,5,1,10)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
switch b9{case 0:goto k
default:d=b9
goto b
case 5:goto w
}
r:b5= *_i32(a,uint32(l0)+68)
if b5!=0{goto aC
}
b6= -1
aD: *_i32(a,uint32(n)+104)=b6
eg=int32(*_u8(a,uint32(l0)+43))
if eg!=0{goto k
}
b7= *_i32(a,uint32(l0)+4)
eh= *_i32(a,uint32(b7))
ei= *_i32(a,uint32(eh)+56)
ej=m.T0[ei].(func(*base.Module,int32,int32,int32,int32)int32)(m,b7,4,1,9)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
goto s
aC:b6=b5
goto aD
H:e5= *_i32(a,uint32(k)+32)
cn=0
J=cn
ay=e5
co=cm
cp=cn
aE:az= *_i32(a,uint32(J+ay))
if az!=0{goto aF
}
aA=ay
aB=co
aG: *_i32(a,uint32(J+aA))=0
cq=cp+1
if cq<aB{J=J+4
ay=aA
co=aB
cp=cq
goto aE
}
goto I
aF:e6= *(*int32)(unsafe.Add(a,_consts[121]))
if e6!=0{goto aH
}
aI:fe= *(*int32)(unsafe.Add(a,_consts[123]))
m.T0[fe].(func(*base.Module,int32))(m,az)
a=m.M
ff=m.ExcPending
if ff!=0{goto a
}
fg= *_i32(a,uint32(k)+24)
fh= *_i32(a,uint32(k)+32)
aA=fh
aB=fg
goto aG
aH:e7= *(*int32)(unsafe.Add(a,_consts[129]))
e8=m.T0[e7].(func(*base.Module,int32)int32)(m,az)
a=m.M
e9=m.ExcPending
if e9!=0{goto a
}
fa=28166848
fb= *(*int32)(unsafe.Add(a,_consts[127]))
*(*int32)(unsafe.Add(a,_consts[127]))=fb-e8
fc=28166884
fd= *(*int32)(unsafe.Add(a,_consts[131]))
*(*int32)(unsafe.Add(a,_consts[131]))=fd-1
goto aI
J:cr= *_i32(a,uint32(k)+4)
fj= *_i32(a,uint32(cr))
fk= *_i32(a,uint32(fj)+64)
fl=m.T0[fk].(func(*base.Module,int32,int32)int32)(m,cr,0)
a=m.M
fm=m.ExcPending
if fm!=0{goto a
}
goto K
L:cs= -1
goto M
}
func Fn23658(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var Q,bG,e,ax,bH,bI,bJ,bK,bL,bM,bN,b,g,bO,bP,ay int32
var C,o,az,s,R,bQ,aA,aB,bR,S,T,aC,bS,bT,aD,p int32
var aE,t,bU,bV,q,bW,bX,bY,bZ,U,b0,b1,j,b2,V,W int32
var d,X,aF,b3,b4,aG,aH,b5,b6,Y,aI,aJ,b7,k,aK,D int32
var aL,aM,b8,b9,ca,cb,cc,cd,ce,cf,cg,ch,ci,E,cj,Z int32
var ck,cl,cm,F,cn,aN,co,cp,cq,cr,cs,ct,cu,aO,G,aa int32
var l,ab,cv,aP,aQ,cw,aR,cx,cy,cz,cA,aS,cB,cC,ac,aT int32
var cD,ad,cE,cF,cG,w,c,cH,H,cI,aU,ae,aV,af,cJ,cK int32
var cL,cM,cN,cO,cP,cQ,cR,cS,cT,cU,cV,cW,cX,cY,aW,cZ int32
var ag,c0,c1,u,aX,aY,aZ,a0,a1,a2,a3,a4,f,ah,c2,c3 int32
var c4,x,n,ai,c5,a5,a6,c6,a7,c7,c8,c9,da,a8,db,dc int32
var y,z,dd,de,a9,df,aj,dg,dh,ak,di,dj,r,dk,dl,dm int32
var dn,al,am,an,ba,do,dp,bb,bc,bd,I,dq,ao,dr,ds,dt int32
var J,du,be,dv,dw,bf,ap,dx,dy,dz,dA,A,dB,dC,dD,dE int32
var bg,aq,dF,dG,dH,dI,dJ,bh,bi,dK,dL,dM,dN,dO,dP,dQ int32
var dR,dS,bj,dT,bk,dU,ar,K,bl,bm,dV,dW,dX,bn,as,dY int32
var dZ,L,B,N,bo,d0,bp,bq,d1,br,d2,bs,O,bt,bu,h int32
var i,bv,bw,at,au,av,aw,bx,by,bz int32
var bA,bB,v,bC,bD,P,bE,bF int64
_,_,_=b8,dy,dN
Q=0
bG=m.G0
e=bG-48
m.G0=e
ax= *_i32(a,uint32(l0)+8)
if ax==Q{goto D
}
b=ax
E:g= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(l0)+44)=g+1
if l3==0{goto F
}
bO=int32(*_u8(a,uint32(l1)+5))
if bO&16==0{t=l3
goto j
}
bP= *_i32(a,uint32(l1)+20)
ay= *_i32(a,uint32(bP)+20)
C= *_i32(a,uint32(ay))
if C<=0{p=Q
goto c
}
o=Q
G:az=ay+8+o<<4
H:s= *_i32(a,uint32(az))
R=int32(*_u8(a,uint32(s)))
if 2<=uint32(R-173){goto I
}
az=s+12
goto H
D:bH= *_i32(a,uint32(l0)+120)
if bH!=0{goto n
}
bI= *_i32(a,uint32(l0))
bJ=int32(*_u8(a,uint32(bI)+80))
if bJ&8!=0{goto n
}
bK=int32(*_u16(a,uint32(l0)+27))
bL=bK|128
*_u16(a,uint32(l0)+27)=uint16(bL)
n:bM=Fn23043(m,l0)
a=m.M
bN=m.ExcPending
if bN==0{b=bM
goto E
}
a:return 0
j:bU= *_i32(a,uint32(l0)+40)
if bU!=0{goto b
}
bV= *_i32(a,uint32(l1)+4)
if bV&4160!=4096{goto b
}
q= *_i32(a,uint32(l1)+20)
bW= *_i32(a,uint32(q)+44)
if bW!=0{goto b
}
bX=int32(*_u8(a,uint32(q)+4))
if bX&9!=0{goto b
}
bY= *_i32(a,uint32(q)+52)
if bY!=0{goto b
}
bZ= *_i32(a,uint32(q)+28)
if bZ!=0{goto b
}
U= *_i32(a,uint32(q)+24)
b0= *_i32(a,uint32(U))
if b0!=1{goto b
}
b1=int32(*_u8(a,uint32(U)+21))
if b1&4!=0{goto b
}
j= *_i32(a,uint32(U)+16)
b2=int32(*_u8(a,uint32(j)+43))
if b2==1{goto b
}
V= *_i32(a,uint32(q)+20)
W=V+8
d= *_i32(a,uint32(V))
if 0<d{goto J
}
K:aH= *_i32(a,uint32(j)+60)
if aH==0{goto L
}
b5= *_i32(a,uint32(l0))
b6= *_i32(a,uint32(b5)+16)
Y=b6+12
aI= -1
M:aJ=aI+1
b7= *_i32(a,uint32(Y))
if b7!=aH{Y=Y+16
aI=aJ
goto M
}
k=aJ
N:aK= *_i32(a,uint32(l0)+120)
if aK!=0{goto O
}
D=l0
P:aL= *_i32(a,uint32(D)+92)
aM=int32(1)<<(uint(k)%32)
if aL&aM==0{goto Q
}
if k==1{goto k
}
R:ca= *_i32(a,uint32(l0))
cb= *_i32(a,uint32(ca)+16)
cc= *_i32(a,uint32(cb+k<<4)+4)
cd=int32(*_u8(a,uint32(cc)+9))
if cd==0{goto k
}
ce= *_i32(a,uint32(j)+20)
cf= *_i32(a,uint32(j))
Fn23638(m,l0,k,ce,0,cf)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
k:if d==1{goto S
}
if d<=0{goto T
}
U:G=8
aa=1
V:l= *_i32(a,uint32(l1)+12)
ab=int32(*_u8(a,uint32(l)))
if ab==176{goto W
}
aP=ab
X:aQ=aP&255
if aQ!=177{goto Y
}
aR=l
Z:cx= *_i32(a,uint32(aR)+20)
cy= *_i32(a,uint32(cx))
if cy<2{ac=l
goto o
}
if ab!=139{goto aa
}
ab:cA= *_i32(a,uint32(l)+20)
aS=cA
ac:cB= *_i32(a,uint32(aS)+20)
cC= *_i32(a,uint32(cB+G))
ac=cC
o:aT=68
cD= *_i32(a,uint32(G+V))
ad=int32(*_i16(a,uint32(cD)+32))
if ad<0{w=aT
goto p
}
cE=int32(*_i16(a,uint32(j)+34))
if cE<=ad{w=aT
goto p
}
cF= *_i32(a,uint32(j)+4)
cG=int32(*_u8(a,uint32(cF+ad*12)+5))
w=cG
p:c=ac
f:cH=int32(*_u8(a,uint32(c)))
H=cH
ad:switch H-139{case 0:goto ae
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,30,32,34,35,36,37:goto l
case 29:goto af
case 31:goto ag
case 33:goto ah
case 38:goto q
case 39:goto ai
default:}
if H==36{goto aj
}
l:cX=int32(*_u16(a,uint32(c)+5))
if cX&1056!=0{goto ak
}
if H==176{goto al
}
am:cZ=int32(*_u8(a,uint32(c)+1))
ag=cZ
r:u=base.I32_extend8_s(ag)
s:aX=base.I32_extend8_s(w)
if aX<65{goto t
}
if u<65{goto t
}
aY=67
if 66<uint32(u){goto an
}
aZ=65
ao:if 66<uint32(w&255){goto ap
}
a0=aZ
aq:a2=a0
ar:a3=base.B2i32(uint32((a2-65)&255)<2)|base.B2i32(66<aX)
if aa<d{goto as
}
at:if a3==0{goto b
}
T:a4= *_i32(a,uint32(j)+8)
if a4==0{goto b
}
bB=int64(-1)<<(uint(base.I64_extend_i32_u(d))%64)
f=a4
au:ah=int32(*_u16(a,uint32(f)+52))
if ah<d{goto d
}
if 62<uint32(ah){goto d
}
c2= *_i32(a,uint32(f)+36)
if c2!=0{goto d
}
if uint32(l2)<4{goto u
}
c3=int32(*_u16(a,uint32(f)+50))
if d<c3{goto d
}
if uint32(ah)<=uint32(d){goto u
}
c4=int32(*_u8(a,uint32(f)+54))
if c4==0{goto d
}
u:if d<=0{goto av
}
v=0
x=0
aw:n= *_i32(a,uint32(l1)+12)
ai=int32(*_u8(a,uint32(n)))
if ai==176{goto ax
}
a5=ai
ay:a6=a5&255
if a6!=177{goto az
}
a7=n
aA:c7= *_i32(a,uint32(a7)+20)
c8= *_i32(a,uint32(c7))
if c8<2{y=n
goto v
}
if ai!=139{goto aB
}
aC:da= *_i32(a,uint32(n)+20)
a8=da
aD:db= *_i32(a,uint32(a8)+20)
dc= *_i32(a,uint32(db+x<<4)+8)
y=dc
v:z= *_i32(a,uint32(W+x<<4))
dd=int32(*_u8(a,uint32(y)+5))
if dd&2!=0{goto aE
}
if z!=0{goto aF
}
aG:a9=Fn23081(m,l0,y)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
if a9!=0{ak=a9
goto aH
}
aj=z
w:dg=Fn23081(m,l0,aj)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
ak=dg
aH:di= *_i32(a,uint32(f)+4)
dj=int32(*_u16(a,uint32(z)+32))
r=0
aI:dk=int32(*_u16(a,uint32(di+r<<1)))
if dk!=dj{goto x
}
if ak==0{goto y
}
dl= *_i32(a,uint32(f)+32)
dm= *_i32(a,uint32(dl+r<<2))
dn= *_i32(a,uint32(ak))
al=dm
am=dn
aJ:an=int32(*_u8(a,uint32(am)))
ba=int32(*_u8(a,uint32(al)))
if an==ba{goto aK
}
do=int32(*_u8(a,uint32(an)+uint32(_consts[135])))
dp=int32(*_u8(a,uint32(ba)+uint32(_consts[135])))
if do!=dp{goto x
}
aL:bb=1
al=al+bb
am=am+bb
goto aJ
F:t=0
goto j
c:if p!=C{goto aM
}
aE=0
aN:t=aE
goto j
aO:p=C
goto c
I:if R==176{goto aP
}
aA=R
aQ:aB=aA&255
switch aB-154{case 0,1,2:goto e
case 3,4,5,6,7,8,9,10,11,12,13:p=o
goto c
case 14:goto aR
default:}
if aB!=118{p=o
goto c
}
e:aD=o+1
if aD!=C{o=aD
goto G
}
goto aO
aR:bR=int32(*_u8(a,uint32(s)+6))
if bR&32!=0{p=o
goto c
}
S= *_i32(a,uint32(s)+44)
if S==0{p=o
goto c
}
T=int32(*_i16(a,uint32(s)+32))
if T<0{goto e
}
aC= *_i32(a,uint32(S)+4)
if aC==0{goto e
}
bS=int32(*_i16(a,uint32(S)+34))
if bS<=T{goto e
}
bT=int32(*_u8(a,uint32(aC+T*12)+4))
if bT&15==0{p=o
goto c
}
goto e
aP:bQ=int32(*_u8(a,uint32(s)+2))
aA=bQ
goto aQ
aM:aE=l3
goto aN
g:if l4==0{goto h
}
if 4294967293<uint32(B-5){goto h
}
N= *_i32(a,uint32(l1)+12)
bo=int32(*_u8(a,uint32(N)))
if bo==176{goto aS
}
bp=bo
aT:bq=bp&255
if bq!=177{goto aU
}
br=N
aV:d2= *_i32(a,uint32(br)+20)
bs= *_i32(a,uint32(d2))
if bs<=0{goto h
}
O=bs
aW:bt=O&7
bu=0
if 8<=uint32(O){goto aX
}
au=bu
aY:av=au
aw=l4+au<<2
bx=bt
aZ: *_i32(a,uint32(aw))=av
by=1
bz=bx-by
if bz!=0{av=av+by
aw=aw+4
bx=bz
goto aZ
}
h: *_i32(a,uint32(l5))=L
m.G0=e+48
return B
b:if l2&1==0{goto m
}
dK=int32(*_u8(a,uint32(l1)+5))
if dK&16!=0{goto m
}
dL= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=0
*_i32(a,uint32(e)+28)=15580
*_i32(a,uint32(e)+24)=15581
*_i32(a,uint32(e)+20)=l0
dM=1
*_u16(a,uint32(e)+40)=uint16(dM)
dN=Fn23462(m,e+20,l1)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
dP=int32(*_u16(a,uint32(e)+40))
*_i32(a,uint32(l1)+12)=dL
if dP!=0{goto a0
}
a1:dS= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(l0)+44)=dS-1
L= -1
B=5
goto g
J:X=W
aF=d
a2:b3= *_i32(a,uint32(X))
b4=int32(*_u8(a,uint32(b3)))
if b4!=168{goto b
}
aG=aF-1
if aG!=0{X=X+16
aF=aG
goto a2
}
if q==0{goto b
}
goto K
L:k= -32768
goto N
O:D=aK
goto P
Q: *_i32(a,uint32(D)+92)=int32(int64(aL)|int64(aM))
if k!=1{goto R
}
b8=Fn22931(m,D)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
goto k
S:ch= *_i32(a,uint32(W))
ci=int32(*_i16(a,uint32(ch)+32))
if 0<=ci{goto U
}
E= *_i32(a,uint32(b)+108)
cj= *_i32(a,uint32(b)+112)
if cj<=E{goto a3
}
*_i32(a,uint32(b)+108)=E+1
cm= *_i32(a,uint32(b)+104)
F=cm+E*20
bA=0
*_i64(a,uint32(F)+1)=bA
cn=15
*_u8(a,uint32(F))=uint8(cn)
*_i64(a,uint32(F)+9)=bA
*_i32(a,uint32(F)+16)=0
aN=E
a4:Fn23479(m,l0,g,k,j,114)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
cp= *_i32(a,uint32(j))
*_i32(a,uint32(e))=cp
Fn23537(m,l0,0,9225522,e)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
cr= *_i32(a,uint32(b)+108)
cs= *_i32(a,uint32(b))
ct=int32(*_u8(a,uint32(cs)+87))
if ct!=0{goto a5
}
cu= *_i32(a,uint32(b)+104)
aO=cu+aN*20
a6: *_i32(a,uint32(aO)+8)=cr
L=g
B=1
goto g
a3:Z=0
ck=Fn23055(m,b,15,Z,Z,Z)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
aN=ck
goto a4
a5:aO=28167352
goto a6
W:cv=int32(*_u8(a,uint32(l)+2))
aP=cv
goto X
Y:if aQ!=139{ac=l
goto o
}
cw= *_i32(a,uint32(l)+20)
aR=cw
goto Z
aa:cz=int32(*_u8(a,uint32(l)+2))
if cz!=139{aS=l
goto ac
}
goto ab
aj:c0= *_i32(a,uint32(c)+8)
c1=Fn23415(m,c0,0)
a=m.M
u=base.I32_extend8_s(c1)
goto s
q:cV= *_i32(a,uint32(c)+20)
cW= *_i32(a,uint32(cV+8))
c=cW
goto f
ah:cU=int32(*_u8(a,uint32(c)+1))
if cU!=88{goto l
}
goto q
ai:cP= *_i32(a,uint32(c)+12)
cQ= *_i32(a,uint32(cP)+20)
cR= *_i32(a,uint32(cQ)+20)
cS=int32(*_i16(a,uint32(c)+32))
cT= *_i32(a,uint32(cR+cS<<4+8))
c=cT
goto f
ae:cM= *_i32(a,uint32(c)+20)
cN= *_i32(a,uint32(cM)+20)
cO= *_i32(a,uint32(cN+8))
c=cO
goto f
z:aV=68
af=int32(*_i16(a,uint32(c)+32))
if af<0{ag=aV
goto r
}
cJ=int32(*_i16(a,uint32(ae)+34))
if cJ<=af{ag=aV
goto r
}
cK= *_i32(a,uint32(ae)+4)
cL=int32(*_u8(a,uint32(cK+af*12)+5))
u=base.I32_extend8_s(cL)
goto s
ag:aU= *_i32(a,uint32(c)+44)
if aU==0{goto l
}
ae=aU
goto z
af:cI= *_i32(a,uint32(c)+44)
ae=cI
goto z
ak:cY= *_i32(a,uint32(c+12))
c=cY
goto f
al:aW=int32(*_u8(a,uint32(c)+2))
if aW!=176{H=aW
goto ad
}
goto am
t:if u<65{goto a7
}
a1=u
a8:a2=a1|64
goto ar
an:aZ=aY
goto ao
ap:a0=aY
goto aq
a7:a1=w
goto a8
as:if a3!=0{G=G+16
aa=aa+1
goto V
}
goto at
d:bi= *_i32(a,uint32(f)+20)
if bi!=0{f=bi
goto au
}
goto b
av:bE=bB
a9:if bE!= -1{goto d
}
I= *_i32(a,uint32(b)+108)
dq= *_i32(a,uint32(b)+112)
if dq<=I{goto ba
}
*_i32(a,uint32(b)+108)=I+1
dt= *_i32(a,uint32(b)+104)
J=dt+I*20
bF=0
*_i64(a,uint32(J)+1)=bF
du=15
*_u8(a,uint32(J))=uint8(du)
*_i64(a,uint32(J)+9)=bF
*_i32(a,uint32(J)+16)=0
be=I
bb:dv= *_i32(a,uint32(f))
*_i32(a,uint32(e)+16)=dv
Fn23537(m,l0,0,9225491,e+16)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
bf= *_i32(a,uint32(f)+44)
ap= *_i32(a,uint32(b)+108)
dx= *_i32(a,uint32(b)+112)
if dx<=ap{goto bc
}
*_i32(a,uint32(b)+108)=ap+1
dA= *_i32(a,uint32(b)+104)
A=dA+ap*20
*_i32(a,uint32(A)+16)=0
*_i32(a,uint32(A)+12)=k
*_i32(a,uint32(A)+8)=bf
*_i32(a,uint32(A)+4)=g
*_i32(a,uint32(A))=114
bd:Fn23578(m,l0,f)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
dC= *_i32(a,uint32(f)+28)
dD=int32(*_u8(a,uint32(dC)))
if t==0{goto A
}
dE= *_i32(a,uint32(l0)+48)
bg=1
aq=dE+bg
*_i32(a,uint32(l0)+48)=aq
*_i32(a,uint32(t))=aq
if d!=bg{goto A
}
Fn23667(m,b,g,aq)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
A:dG= *_i32(a,uint32(b)+108)
dH= *_i32(a,uint32(b))
dI=int32(*_u8(a,uint32(dH)+87))
if dI!=0{goto be
}
dJ= *_i32(a,uint32(b)+104)
bh=dJ+be*20
bf: *_i32(a,uint32(bh)+8)=dG
L=g
B=dD+3
goto g
bg:bE=P^bB
goto a9
ax:c5=int32(*_u8(a,uint32(n)+2))
a5=c5
goto ay
az:if a6!=139{y=n
goto v
}
c6= *_i32(a,uint32(n)+20)
a7=c6
goto aA
aB:c9=int32(*_u8(a,uint32(n)+2))
if c9!=139{a8=n
goto aD
}
goto aC
aE:aj=y
goto w
aF:de=int32(*_u8(a,uint32(z)+5))
if de&2!=0{aj=z
goto w
}
goto aG
i:goto bg
bh:if r==d{P=v
goto i
}
bC=int64(1)<<(uint(base.I64_extend_i32_u(r))%64)
if bC&v!=0{P=v
goto i
}
if l4!=0{goto bi
}
bj:bD=v|bC
bd=x+1
if bd!=d{v=bD
x=bd
goto aw
}
P=bD
goto i
y:goto bh
x:bc=r+1
if bc!=d{r=bc
goto aI
}
P=v
goto i
aK:if an!=0{goto aL
}
goto y
bi: *_i32(a,uint32(l4+x<<2))=r
goto bj
ba:ao=0
dr=Fn23055(m,b,15,ao,ao,ao)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
be=dr
goto bb
bc:dy=Fn23055(m,b,114,g,bf,k)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
goto bd
be:bh=28167352
goto bf
m:bj=l2&2
dT=int32(*_u16(a,uint32(l0)+16))
if 4<=uint32(l2){goto bk
}
if t==0{goto bl
}
dU= *_i32(a,uint32(l0)+48)
ar=dU+1
*_i32(a,uint32(l0)+48)=ar
*_i32(a,uint32(t))=ar
K=ar
B:bl=int32(uint32(bj)>>1)
if bj!=0{as=bl
goto C
}
bm=0
dV=int32(*_u8(a,uint32(l1)+5))
if dV&16==bm{as=bm
goto C
}
dW= *_i32(a,uint32(l1)+20)
dX=int32(*_u8(a,uint32(dW)+4))
if dX&32!=0{goto bm
}
bn=bl
bn:as=bn
C:Fn23668(m,l0,l1,g,as)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
if K!=0{goto bo
}
bp: *_u16(a,uint32(l0)+16)=uint16(dT)
L=g
B=2
goto g
a0:dQ= *_i32(a,uint32(l1)+20)
dR= *_i32(a,uint32(dQ))
if 2<dR{goto m
}
goto a1
bk:bk=0
*_u16(a,uint32(l0)+16)=uint16(bk)
K=bk
goto B
bl:K=0
goto B
bm:bn=1
goto bn
bo:Fn23667(m,b,g,K)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
goto bp
aS:d0=int32(*_u8(a,uint32(N)+2))
bp=d0
goto aT
aU:if bq!=139{O=1
goto aW
}
d1= *_i32(a,uint32(N)+20)
br=d1
goto aV
aX:h=bu
i=l4
bq: *_i32(a,uint32(i))=h
*_i32(a,uint32(i+28))=h+7
*_i32(a,uint32(i+24))=h+6
*_i32(a,uint32(i+20))=h+5
bv=4
*_i32(a,uint32(i+16))=h+bv
*_i32(a,uint32(i+12))=h+3
bw=8
*_i32(a,uint32(i+bw))=h+2
*_i32(a,uint32(i+bv))=h+1
at=h+bw
if at!=O&2147483640{h=at
i=i+32
goto bq
}
if bt==0{goto h
}
au=at
goto aY
}
func Fn27107(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var dT,dU,dV,e,o,bb,q,dW,h,r,s,bc,ag,k,j,dX int32
var dY,bd,n,be,B,dZ,bf,bg,bh,ah,d0,d1,d2,ai,d3,d4 int32
var bi,aj,ak,bj,bk,w,bl,bm,d5,d6,al,C,bn,bo,d7,bp int32
var d8,bq,br,bs,am,d9,ea,eb,bt,an,l,f,ec,bu,bv,ao int32
var ap,ed,bw,aq,ar,ee,ef,p,eg,D,bx,as,eh,by,bz,bA int32
var at,E,F,bB,bC,ei,ej,c,au,bD,ek,bE,el,av,em,bF int32
var bG,en,bH,eo,bI,ep,aw,bJ,eq,er,es,et,bK,eu,ax,ev int32
var bL,bM,ew,bN,ex,bO,ey,ay,ez,eA,eB,x,G,az,H,aA int32
var eC,bP,eD,eE,bQ,eF,eG,bR,bS,eH,bT,bU,aB,bV,eI,bW int32
var eJ,I,J,bX,bY,eK,bZ,b0,b1,aC,K,L,b2,b3,eL,eM int32
var d,aD,b4,eN,b5,eO,aE,eP,b6,b7,eQ,b8,eR,b9,eS,aF int32
var ca,eT,eU,eV,eW,cb,eX,aG,eY,cc,cd,eZ,ce,e0,cf,e1 int32
var aH,e2,e3,e4,N,cg,ch,e5,ci,cj,ck,aI,O,P,cl,cm int32
var e6,e7,y,Q,aJ,R,aK,e8,cn,e9,fa,co,fb,fc,cp,cq int32
var fd,cr,cs,aL,ct,fe,cu,ff,S,cv,fg,fh,fi,aM,cw,cx int32
var fj,i,aN,cy,t,cz,fk,cA,cB,cC,cD,aO,cE,cF,cG,aP int32
var T,U,cH,cI,fl,fm,fn,fo,cJ,fp,fq,cK,fr,fs,cL,ft int32
var fu,aQ,aR,cM,cN,cO,aS,aT,cP,aU,aV,aW,cQ,aX,cR,cS int32
var cT,cU,cV,V,cW,cX,fv,fw,fx,fy,cY,fz,fA,cZ,fB,fC int32
var c0,aY,aZ,c1,c2,c3,a0,a1,c4,a2,a3,a4,c5,a5,c6,c7 int32
var c8,c9,da,W,db,dc,fD,dd,de,a6,fE,z,X,Y,u,df int32
var dg,fF,dh,di,fG,dj,dk,fH,fI,fJ,fK,dl,dm,fL,g,A int32
var dn,v,fM,b,fN,fO,fP,fQ,fR,fS,fT,fU,fV,fW,fX,do int32
var dp,fY,fZ,dq,dr,f0,f1,f2,f3,f4,f5,a7,f6,f7,f8,a8 int32
var f9,ga,gb,a9,gc,gd,ge,ba,gf,gg,gh,Z,aa,gi,gj,gk int32
var ab,ac,gl,gm,gn,gp,gq,ad,ds,dt,gr,gs,du,gt,dv,dw int32
var gu,gv,dx,gw,dy,dz,gx,gy,dA,gz,dB,dC,gA,gB,dD,gC int32
var dE,dF,gD,gE,dG,gF,dH,dI,gG,gH,dJ,gI,dK,dL,gJ,gK int32
var dM,gL,dN,dO,gM,gN,dP,gO,dQ,dR,gP,gQ,dS,gR int32
var ae,gS,gT,gU,gV,gW,af,gX,gY,gZ,g0,g1 int64
dT=m.G0
dU=m.G4
if dT-dU<65536{goto t
}
dV=m.G0
e=dV-48
m.G0=e
o=int32(*_u8(a,uint32(l5)+uint32(_consts[138])))
bb=255
switch l5{case 0:q=l5
goto e
case 1,2,4,5,7,8:h=bb
goto k
case 3:goto u
case 6:goto v
case 9:goto w
default:}
switch l5-12{case 0:goto x
default:h=bb
case 3:goto y
}
k:r= *_i32(a,uint32(l0)+uint32(_consts[139]))
if r<=l2{goto d
}
s= *_i32(a,uint32(l0)+uint32(_consts[140]))
if s<=l3{goto d
}
bc=1
ag=int32(uint32(o)>>(uint(bc)%32))
k=ag+l3
j=l2+ag
if l6&bc!=0{goto z
}
fD= *_i32(a,uint32(l0)+uint32(_consts[141]))
dd= *_i32(a,uint32(l0)+uint32(_consts[142]))
de=2
a6=fD+dd*l2<<(uint(de)%32)+l3<<(uint(de)%32)
fE= *_i32(a,uint32(a6))
z=int32(*_u8(a,uint32(fE)))
if z==l5{goto l
}
X=int32(*_u8(a,uint32(z)+uint32(_consts[138])))
Y=int32(*_u8(a,uint32(z)+uint32(_consts[143])))
u=int32(*_u8(a,uint32(l5)+uint32(_consts[143])))
if uint32(l5)<4{goto h
}
if r<=j{goto h
}
df=int32(uint32(u)>>1)
if s<=df+l3{goto h
}
dg= *_i32(a,uint32(a6+dd*df<<2))
if X==o{goto A
}
di= *_i32(a,uint32(a6+ag<<2))
if u==Y{goto B
}
dk=3
if X<<1!=o{g=dk
goto c
}
if Y<<1!=u{g=dk
goto c
}
fH=int32(*_u8(a,uint32(dg)))
fI=int32(*_u8(a,uint32(fH)+uint32(_consts[138])))
if o==fI{goto C
}
fJ=int32(*_u8(a,uint32(di)))
fK=int32(*_u8(a,uint32(fJ)+uint32(_consts[143])))
if fK==u{goto D
}
dl=3
E:g=dl
c:A=255
dn=g&A
if dn==A{b=A
goto i
}
switch l5{case 0:v=l5
goto f
case 1,2,4,5,7,8:b=A
goto i
case 3:goto F
case 6:goto G
case 9:goto H
default:}
switch l5-12{case 0:goto I
default:b=A
case 3:goto J
}
i:if b==255{goto K
}
L:fR= *_i32(a,uint32(l1)+1360)
fS= *_i32(a,uint32(l1)+1356)
fT=int32(*_u8(a,uint32(fR+(b<<2+24791040+fS<<1))))
if fT==255{goto M
}
N:do=int32(uint32(o)>>2)
switch g&255{case 0:goto O
case 1:goto P
case 2:goto Q
case 3:goto R
case 4:goto S
case 5:goto T
case 6:goto U
case 7:goto V
case 8:goto W
case 9:goto X
default:}
b:if uint32(l5)<3{goto d
}
if l6&1==0{goto d
}
ad=int32(uint32(o)>>1)
switch g&255{case 0,1,2,8,9:goto m
case 3:goto Y
case 4:goto Z
case 5:goto aa
case 6:goto ab
case 7:goto ac
default:}
d:m.G0=e+48
return
t:base.Wasm_trap_unreachable()
for{}
e:dW=int32(*_u8(a,uint32(q)+uint32(_consts[144])))
h=dW
goto k
y:q=5
goto e
x:q=4
goto e
w:q=3
goto e
v:q=2
goto e
u:q=1
goto e
l:g=0
goto c
z:dX= *_i32(a,uint32(l0)+uint32(_consts[145]))
dY=int32(*_u8(a,uint32(dX)+77))
if dY!=0{goto ad
}
bd=3
ae:n=0
af:if n==bd{goto ag
}
B=l0+25088+n*44
dZ= *_i32(a,uint32(B))
if dZ==0{goto j
}
bf=e+44
bg=e+40
bh=e+36
ah= *_i32(a,uint32(l0)+uint32(_consts[145]))
d0=int32(*_u8(a,uint32(ah)+28))
if l5!=d0{goto n
}
d1=int32(*_u8(a,uint32(l5)+uint32(_consts[146])))
d2=int32(*_u8(a,uint32(l5)+uint32(_consts[147])))
ai=l0+11232+n*44
if n<=0{goto ah
}
d3= *_i32(a,uint32(ah)+96)
d4= *_i32(a,uint32(ah)+100)
if d4!=0{goto ai
}
bi=2
aj:aj=base.B2i32(d3!=0)
ak=bi
ak:bj= *_i32(a,uint32(ai)+uint32(_consts[148]))
bk= *_i32(a,uint32(ai)+uint32(_consts[149]))
w= *_i32(a,uint32(ai)+uint32(_consts[150]))
bl= *_i32(a,uint32(l0)+uint32(_consts[151]))
bm= *_i32(a,uint32(l0)+uint32(_consts[152]))
d5=base.B2i32(bl==bm)
if d5==0{goto al
}
al=int32(base.Ui32(int32(4))>>(uint(aj)%32))
am:if bl==bm{goto an
}
C=w<<3
ao:bn=1
bo=C-bn
d7=base.I32_div_s(l3*al+bo,C)
*_i32(a,uint32(bf))=d7
bp=w-bn
d8=base.I32_div_s(int32(int64(l2<<(uint(ak)%32))+int64(bp)),w)
*_i32(a,uint32(bh))=d8
bq=base.I32_div_s(al*(l3+d1)+bo,C)
if bq<bk{goto ap
}
br=bk
aq: *_i32(a,uint32(bg))=br
bs=base.I32_div_s(int32(int64((l2+d2)<<(uint(ak)%32))+int64(bp)),w)
if bs<bj{goto ar
}
am=bj
as: *_i32(a,uint32(e+32))=am
d9= *_i32(a,uint32(bf))
ea= *_i32(a,uint32(bg))
if ea<=d9{goto n
}
eb= *_i32(a,uint32(bh))
bt=base.B2i32(eb<am)
at:if bt==0{goto j
}
if n!=0{goto au
}
an=7
av:l=l1+4400+n*12
f=l1+4304+n<<5
ec= *_i32(a,uint32(B)+16)
bu=ec<<6
bv= *_i32(a,uint32(e)+36)
ao=bu*bv
ap=bv
aw:ed= *_i32(a,uint32(e)+32)
if ed<=ap{goto j
}
bw= *_i32(a,uint32(e)+44)
aq=bw
ar=bw<<6
ax:ee= *_i32(a,uint32(e)+40)
if ee<=aq{goto ay
}
ef= *_i32(a,uint32(B)+20)
p=ef+ao+ar
eg= *_i32(a,uint32(B))
switch eg-1{case 0:goto az
case 1:goto aA
case 2:goto aB
default:}
g:aq=aq+1
ar=ar- -64
goto ax
ad:bd=1
goto ae
aC:if base.B2i32(s<=k)&base.B2i32(r<=j)!=0{g=be
goto c
}
cv=int32(*_u8(a,uint32(l5)+uint32(_consts[153])))
fg= *_i32(a,uint32(l1)+uint32(_consts[154]))
fh= *_i32(a,uint32(l1)+uint32(_consts[155]))
fi=int32(*_i8(a,uint32(fh+l3)))
aM=1
cw=cv-aM
cx=22
fj=int32(*_i8(a,uint32(l1+l2&31)+uint32(_consts[156])))
i=cv*88+(fg+int32(uint32(fi)>>(uint(cw)%32))&aM*cx+int32(uint32(fj)>>(uint(cw)%32))<<(uint(aM)%32)&2*cx)
aN=i+13530
if r<=j{goto o
}
if s<=k{goto o
}
if l5==15{goto aD
}
cy=10
aE:if l5==3{goto aF
}
t=cy
aG:cz=Fn27039(m,l4+8,aN,t)
a=m.M
fk=int32(*_u8(a,uint32(l4)+32))
if fk!=0{goto aH
}
aI:g=cz
goto c
ag:be=3
if uint32(be)<=uint32(l5){goto aC
}
goto l
j:n=n+1
goto af
n:bt=0
goto at
ah:aj=0
ak=2
goto ak
ai:bi=1
goto aj
al:d6=int32(*_u8(a,uint32(l0)+uint32(_consts[157])))
al=d6<<(uint(2-aj)%32)
goto am
an:C=w
goto ao
ap:br=bq
goto aq
ar:am=bs
goto as
au:an=5
goto av
ay:ao=ao+bu
ap=ap+1
goto aw
p: *_i32(a,uint32(p))=0
goto g
aA:N= *_i32(a,uint32(l1)+uint32(_consts[154]))
cg=N+12720
ch=Fn27039(m,l4+8,cg,2)
a=m.M
e5=int32(*_u8(a,uint32(l4)+32))
if e5!=0{goto aJ
}
aK:if ch==0{goto p
}
*_i32(a,uint32(p))=2
y=p+48
aJ=3
aK=0
Q=aJ
R=aK
aL:if 0<=Q{goto aM
}
*_i32(a,uint32(y))=R
cn=R<<4
e9= *_i32(a,uint32(cn)+uint32(_consts[158]))
if e9==0{goto aN
}
fc=int32(*_u16(a,uint32(l)+4))
cp=96
cq=Fn27064(m,l4,128,4,(fc+cp)&65535)
a=m.M
*_i32(a,uint32(y)+4)=cq-cp
fd= *_i32(a,uint32(cn)+uint32(_consts[159]))
if fd==0{goto aO
}
fe=int32(*_u16(a,uint32(l)+8))
cu=32
ff=Fn27064(m,l4,128,4,(fe+cu)&65535)
a=m.M
S=ff-cu
q: *_i32(a,uint32(y)+8)=S
*_i32(a,uint32(l)+8)=S
g1= *_i64(a,uint32(y))
*_i64(a,uint32(l))=g1
goto g
az:J= *_i32(a,uint32(l1)+uint32(_consts[154]))
bX=J+12714
bY=Fn27039(m,l4+8,bX,2)
a=m.M
eK=int32(*_u8(a,uint32(l4)+32))
if eK!=0{goto aP
}
aQ:if bY==0{goto p
}
*_i32(a,uint32(p))=1
d=p+16
aD=0
af=0
*_i64(a,uint32(d)+24)=af
*_i64(a,uint32(d)+16)=af
*_i64(a,uint32(d)+8)=af
*_i64(a,uint32(d))=af
b4=base.B2i32(an!=7)
if b4==aD{goto aR
}
aE=aD
aS: *_u16(a,uint32(d))=uint16(aE)
*_u16(a,uint32(d)+12)=uint16(aE)
eP=int32(*_u16(a,uint32(f)+2))
b6=23
b7=65535
eQ=Fn27064(m,l4,32,2,(eP+b6)&b7)
a=m.M
b8=eQ-b6
*_u16(a,uint32(d)+2)=uint16(b8)
*_u16(a,uint32(d)+10)=uint16(b8)
eR=int32(*_u16(a,uint32(f)+4))
b9=17
eS=Fn27064(m,l4,64,3,(eR+b9)&b7)
a=m.M
aF=eS-b9
*_u16(a,uint32(d)+4)=uint16(aF)
*_u16(a,uint32(d)+8)=uint16(aF)
ca=0
eT=int32(*_u16(a,uint32(d)+2))
eU=int32(*_u16(a,uint32(d)))
eV=ca-(eT+(eU+aF))<<1
*_u16(a,uint32(d)+6)=uint16(eV)
if b4==ca{goto aT
}
aG=aD
aU: *_u16(a,uint32(d)+16)=uint16(aG)
*_u16(a,uint32(d)+28)=uint16(aG)
eY=int32(*_u16(a,uint32(f)+18))
cc=23
cd=65535
eZ=Fn27064(m,l4,32,2,(eY+cc)&cd)
a=m.M
ce=eZ-cc
*_u16(a,uint32(d)+18)=uint16(ce)
*_u16(a,uint32(d)+26)=uint16(ce)
e0=int32(*_u16(a,uint32(f)+20))
cf=17
e1=Fn27064(m,l4,64,3,(e0+cf)&cd)
a=m.M
aH=e1-cf
*_u16(a,uint32(d)+24)=uint16(aH)
*_u16(a,uint32(d)+20)=uint16(aH)
e2=int32(*_u16(a,uint32(d)+18))
e3=int32(*_u16(a,uint32(d)+16))
e4=0-(e2+(e3+aH))<<1
*_u16(a,uint32(d)+22)=uint16(e4)
gX= *_i64(a,uint32(d)+24)
*_i64(a,uint32(f)+24)=gX
gY= *_i64(a,uint32(d)+8)
*_i64(a,uint32(f)+8)=gY
gZ= *_i64(a,uint32(d))
*_i64(a,uint32(f))=gZ
g0= *_i64(a,uint32(d)+16)
*_i64(a,uint32(f)+16)=g0
goto g
aB:D= *_i32(a,uint32(l1)+uint32(_consts[154]))
bx=D+12706
as=Fn27039(m,l4+8,bx,3)
a=m.M
eh=int32(*_u8(a,uint32(l4)+32))
if eh!=0{goto aV
}
aW: *_i32(a,uint32(p))=as
switch as-1{case 0:goto aX
case 1:goto aY
default:goto g
}
aV:by=int32(*_u16(a,uint32(D)+uint32(_consts[160])))
bz=4
bA=int32(uint32(by)>>(uint(bz)%32))+bz
at=0
E=bx
aZ:F=int32(*_u16(a,uint32(E)))
if at<base.I32_extend8_s(as){goto a0
}
bB=F-int32(uint32(F)>>(uint(bA)%32))
a1: *_u16(a,uint32(E))=uint16(bB)
bC=at+1
if 2!=bC{at=bC
E=E+2
goto aZ
}
ei=int32(*_u16(a,uint32(D)+uint32(_consts[160])))
ej=ei+base.B2i32(uint32(by)<32)
*_u16(a,uint32(D)+uint32(_consts[160]))=uint16(ej)
goto aW
a0:bB=F+(32768-F)>>(uint(bA)%32)
goto a1
aY:x=p+48
az=3
aA=0
G=az
H=aA
a2:if 0<=G{goto a3
}
*_i32(a,uint32(x))=H
bP=H<<4
eD= *_i32(a,uint32(bP)+uint32(_consts[158]))
if eD==0{goto a4
}
eG=int32(*_u16(a,uint32(l)+4))
bR=96
bS=Fn27064(m,l4,128,4,(eG+bR)&65535)
a=m.M
*_i32(a,uint32(x)+4)=bS-bR
eH= *_i32(a,uint32(bP)+uint32(_consts[159]))
if eH==0{goto a5
}
eI=int32(*_u16(a,uint32(l)+8))
bW=32
eJ=Fn27064(m,l4,128,4,(eI+bW)&65535)
a=m.M
I=eJ-bW
r: *_i32(a,uint32(x)+8)=I
*_i32(a,uint32(l)+8)=I
gW= *_i64(a,uint32(x))
*_i64(a,uint32(l))=gW
goto g
aX:c=p+16
au=0
ae=0
*_i64(a,uint32(c)+24)=ae
*_i64(a,uint32(c)+16)=ae
*_i64(a,uint32(c)+8)=ae
*_i64(a,uint32(c))=ae
bD=base.B2i32(an!=7)
if bD==au{goto a6
}
av=au
a7: *_u16(a,uint32(c))=uint16(av)
*_u16(a,uint32(c)+12)=uint16(av)
em=int32(*_u16(a,uint32(f)+2))
bF=23
bG=65535
en=Fn27064(m,l4,32,2,(em+bF)&bG)
a=m.M
bH=en-bF
*_u16(a,uint32(c)+2)=uint16(bH)
*_u16(a,uint32(c)+10)=uint16(bH)
eo=int32(*_u16(a,uint32(f)+4))
bI=17
ep=Fn27064(m,l4,64,3,(eo+bI)&bG)
a=m.M
aw=ep-bI
*_u16(a,uint32(c)+4)=uint16(aw)
*_u16(a,uint32(c)+8)=uint16(aw)
bJ=0
eq=int32(*_u16(a,uint32(c)+2))
er=int32(*_u16(a,uint32(c)))
es=bJ-(eq+(er+aw))<<1
*_u16(a,uint32(c)+6)=uint16(es)
if bD==bJ{goto a8
}
ax=au
a9: *_u16(a,uint32(c)+16)=uint16(ax)
*_u16(a,uint32(c)+28)=uint16(ax)
ev=int32(*_u16(a,uint32(f)+18))
bL=23
bM=65535
ew=Fn27064(m,l4,32,2,(ev+bL)&bM)
a=m.M
bN=ew-bL
*_u16(a,uint32(c)+18)=uint16(bN)
*_u16(a,uint32(c)+26)=uint16(bN)
ex=int32(*_u16(a,uint32(f)+20))
bO=17
ey=Fn27064(m,l4,64,3,(ex+bO)&bM)
a=m.M
ay=ey-bO
*_u16(a,uint32(c)+24)=uint16(ay)
*_u16(a,uint32(c)+20)=uint16(ay)
ez=int32(*_u16(a,uint32(c)+18))
eA=int32(*_u16(a,uint32(c)+16))
eB=0-(ez+(eA+ay))<<1
*_u16(a,uint32(c)+22)=uint16(eB)
gS= *_i64(a,uint32(c)+24)
*_i64(a,uint32(f)+24)=gS
gT= *_i64(a,uint32(c)+8)
*_i64(a,uint32(f)+8)=gT
gU= *_i64(a,uint32(c))
*_i64(a,uint32(f))=gU
gV= *_i64(a,uint32(c)+16)
*_i64(a,uint32(f)+16)=gV
goto g
a6:ek=int32(*_u16(a,uint32(f)))
bE=5
el=Fn27064(m,l4,16,1,(ek+bE)&65535)
a=m.M
av=el-bE
goto a7
a8:et=int32(*_u16(a,uint32(f)+16))
bK=5
eu=Fn27064(m,l4,16,1,(et+bK)&65535)
a=m.M
ax=eu-bK
goto a9
a3:eC=Fn27037(m,l4+8)
a=m.M
az=G-1
aA=int32(int64(eC<<(uint(G)%32))|int64(H))
G=az
H=aA
goto a2
a4: *_i32(a,uint32(x)+4)=0
eE=int32(*_u16(a,uint32(l)+8))
bQ=32
eF=Fn27064(m,l4,128,4,(eE+bQ)&65535)
a=m.M
I=eF-bQ
goto r
a5:bT= -32
bU=224-bS
if bU<=bT{goto ba
}
aB=bU
bb:if 95<=aB{goto bc
}
bV=aB
bd:I=bV
goto r
ba:aB=bT
goto bb
bc:bV=95
goto bd
aP:bZ=4
b0=int32(*_u16(a,uint32(J)+uint32(_consts[161])))
b1=int32(uint32(b0)>>(uint(bZ)%32))+bZ
aC=0
K=bX
be:L=int32(*_u16(a,uint32(K)))
if aC<base.I32_extend8_s(bY){goto bf
}
b2=L-int32(uint32(L)>>(uint(b1)%32))
bg: *_u16(a,uint32(K))=uint16(b2)
b3=aC+1
if 1!=b3{aC=b3
K=K+2
goto be
}
eL=int32(*_u16(a,uint32(J)+uint32(_consts[161])))
eM=eL+base.B2i32(uint32(b0)<32)
*_u16(a,uint32(J)+uint32(_consts[161]))=uint16(eM)
goto aQ
bf:b2=L+(32768-L)>>(uint(b1)%32)
goto bg
aR:eN=int32(*_u16(a,uint32(f)))
b5=5
eO=Fn27064(m,l4,16,1,(eN+b5)&65535)
a=m.M
aE=eO-b5
goto aS
aT:eW=int32(*_u16(a,uint32(f)+16))
cb=5
eX=Fn27064(m,l4,16,1,(eW+cb)&65535)
a=m.M
aG=eX-cb
goto aU
aJ:ci=4
cj=int32(*_u16(a,uint32(N)+uint32(_consts[162])))
ck=int32(uint32(cj)>>(uint(ci)%32))+ci
aI=0
O=cg
bh:P=int32(*_u16(a,uint32(O)))
if aI<base.I32_extend8_s(ch){goto bi
}
cl=P-int32(uint32(P)>>(uint(ck)%32))
bj: *_u16(a,uint32(O))=uint16(cl)
cm=aI+1
if 1!=cm{aI=cm
O=O+2
goto bh
}
e6=int32(*_u16(a,uint32(N)+uint32(_consts[162])))
e7=e6+base.B2i32(uint32(cj)<32)
*_u16(a,uint32(N)+uint32(_consts[162]))=uint16(e7)
goto aK
bi:cl=P+(32768-P)>>(uint(ck)%32)
goto bj
aM:e8=Fn27037(m,l4+8)
a=m.M
aJ=Q-1
aK=int32(int64(e8<<(uint(Q)%32))|int64(R))
Q=aJ
R=aK
goto aL
aN: *_i32(a,uint32(y)+4)=0
fa=int32(*_u16(a,uint32(l)+8))
co=32
fb=Fn27064(m,l4,128,4,(fa+co)&65535)
a=m.M
S=fb-co
goto q
aO:cr= -32
cs=224-cq
if cs<=cr{goto bk
}
aL=cs
bl:if 95<=aL{goto bm
}
ct=aL
bn:S=ct
goto q
bk:aL=cr
goto bl
bm:ct=95
goto bn
o:if s<=k{goto s
}
if j<r{goto s
}
fn=int32(*_u16(a,uint32(i)+uint32(_consts[163])))
fo=int32(*_u16(a,uint32(i)+uint32(_consts[164])))
cJ=int32(*_u16(a,uint32(i)+uint32(_consts[165])))
fp=int32(*_u16(a,uint32(i)+uint32(_consts[166])))
fq=int32(*_u16(a,uint32(i)+uint32(_consts[167])))
cK=fn+(fo+(cJ-fp)-(cJ+fq))-32768
if l5!=15{goto bo
}
cL=cK
bp:ft=0
*_u16(a,uint32(e)+46)=uint16(ft)
fu= -32768-cL
*_u16(a,uint32(e)+44)=uint16(fu)
aQ=8
aR=l4+aQ
cM=int32(*_u16(a,uint32(aR)+20))
cN=int32(uint32(cM)>>(uint(aQ)%32))
cO= *_i32(a,uint32(aR)+16)
aT=e+44
aU=aQ
aW= -1
aX=cM
aS=aT
cP=aU
aV=aW
cQ=aX
bq:cR=int32(*_u16(a,uint32(aS)))
cS=1
cT=int32(uint32(cN*int32(uint32(cR)>>6))>>(uint(cS)%32))
cU=2
cV=aV+cS
V=cP-4
if uint32(int32(uint32(cO)>>16))<uint32(cT+V){aT=aS+cU
aU=V
aW=cV
aX=cT+(2-aV)<<(uint(cU)%32)-8
aS=aT
cP=aU
aV=aW
cQ=aX
goto bq
}
cW=int32(uint32(cN*int32(uint32(cR)>>6))>>1)
Fn27038(m,aR,cO-(cW+V)<<16,cQ-cW-V)
a=m.M
if cV!=0{goto br
}
cX=1
bs:g=cX
goto c
aD:cy=8
goto aE
aF:t=4
goto aG
aH:cA=0
cB=t-2
if uint32(cB)<=uint32(t){goto bt
}
cC=cA
bu:cD=1
aO=aN+t<<(uint(cD)%32)
cE=int32(*_u16(a,uint32(aO)))
cF=4
cG=int32(uint32(cE)>>(uint(cF)%32))+base.B2i32(3<uint32(t))+cF
aP=cA
T=aN
bv:U=int32(*_u16(a,uint32(T)))
if aP<base.I32_extend8_s(cz){goto bw
}
cH=U-int32(uint32(U)>>(uint(cG)%32))
bx: *_u16(a,uint32(T))=uint16(cH)
cI=aP+1
if cC+cD!=cI{aP=cI
T=T+2
goto bv
}
fl=int32(*_u16(a,uint32(aO)))
fm=fl+base.B2i32(uint32(cE)<32)
*_u16(a,uint32(aO))=uint16(fm)
goto aI
bt:cC=cB
goto bu
bw:cH=U+(32768-U)>>(uint(cG)%32)
goto bx
s:fv=int32(*_u16(a,uint32(i)+uint32(_consts[168])))
fw=int32(*_u16(a,uint32(i)+uint32(_consts[166])))
fx=int32(*_u16(a,uint32(i)+uint32(_consts[169])))
fy=int32(*_u16(a,uint32(i)+uint32(_consts[165])))
cY=fv+(fw-fx^ -32768-fy)
if l5!=15{goto by
}
cZ=cY
bz:fB=0
*_u16(a,uint32(e)+46)=uint16(fB)
fC= -32768-cZ
*_u16(a,uint32(e)+44)=uint16(fC)
c0=2
aY=8
aZ=l4+aY
c1=int32(*_u16(a,uint32(aZ)+20))
c2=int32(uint32(c1)>>(uint(aY)%32))
c3= *_i32(a,uint32(aZ)+16)
a1=e+44
a2=aY
a4= -1
a5=c1
a0=a1
c4=a2
a3=a4
c5=a5
bA:c6=int32(*_u16(a,uint32(a0)))
c7=1
c8=int32(uint32(c2*int32(uint32(c6)>>6))>>(uint(c7)%32))
c9=2
da=a3+c7
W=c4-4
if uint32(int32(uint32(c3)>>16))<uint32(c8+W){a1=a0+c9
a2=W
a4=da
a5=c8+(c0-a3)<<(uint(c9)%32)-8
a0=a1
c4=a2
a3=a4
c5=a5
goto bA
}
db=int32(uint32(c2*int32(uint32(c6)>>6))>>1)
Fn27038(m,aZ,c3-(db+W)<<16,c5-db-W)
a=m.M
if da!=0{goto bB
}
dc=c0
bC:g=dc
goto c
bo:fr=int32(*_u16(a,uint32(i)+uint32(_consts[170])))
fs=int32(*_u16(a,uint32(i)+uint32(_consts[171])))
cL=fr+(cK-fs)
goto bp
br:cX=3
goto bs
by:fz=int32(*_u16(a,uint32(i)+uint32(_consts[171])))
fA=int32(*_u16(a,uint32(i)+uint32(_consts[163])))
cZ=fz+(cY-fA)
goto bz
bB:dc=3
goto bC
h:if uint32(X)<uint32(o){goto bD
}
dm=0
bE:fL=int32(*_u8(a,uint32(base.B2i32(uint32(Y)<uint32(u))|dm)+uint32(_consts[172])))
g=fL
goto c
A:if u==Y<<2{goto bF
}
fF=int32(*_u8(a,uint32(dg)))
if fF==z{goto bG
}
dh=5
bH:g=dh
goto c
bF:g=8
goto c
bG:dh=1
goto bH
B:if o==X<<2{goto bI
}
fG=int32(*_u8(a,uint32(di)))
if fG==z{goto bJ
}
dj=7
bK:g=dj
goto c
bI:g=9
goto c
bJ:dj=2
goto bK
C:g=4
goto c
D:dl=6
goto E
bD:dm=2
goto bE
f:fM=int32(*_u8(a,uint32(dn*6+v)+uint32(_consts[173])))
b=fM
goto i
J:v=5
goto f
I:v=4
goto f
H:v=3
goto f
G:v=2
goto f
F:v=1
goto f
K: *_i32(a,uint32(l1))=l2
fN= *_i32(a,uint32(l1)+uint32(_consts[174]))
fO=int32(*_u8(a,uint32(l5)+uint32(_consts[175])))
*_i32(a,uint32(e)+20)=fO
fP=int32(*_u8(a,uint32(l5)+uint32(_consts[176])))
*_i32(a,uint32(e)+16)=fP
Fn26098(m,fN,7,9091647,e+16)
a=m.M
fQ=m.ExcPending
if fQ==0{goto L
}
a:return
M: *_i32(a,uint32(l1))=l2
fU= *_i32(a,uint32(l1)+uint32(_consts[174]))
fV=int32(*_u8(a,uint32(b)+uint32(_consts[175])))
*_i32(a,uint32(e)+4)=fV
fW=int32(*_u8(a,uint32(b)+uint32(_consts[176])))
*_i32(a,uint32(e))=fW
Fn26098(m,fU,7,8971312,e)
a=m.M
fX=m.ExcPending
if fX!=0{goto a
}
goto N
O:gp= *_i32(a,uint32(l6<<2)+uint32(_consts[177]))
m.T0[gp].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,l0,l1,l2,l3,l4,0,b)
a=m.M
gq=m.ExcPending
if gq!=0{goto a
}
goto b
X:ab=0
ac=l3
bL:if ab==4{goto b
}
if ab!=0{goto bM
}
bN:gm= *_i32(a,uint32(l6<<2)+uint32(_consts[177]))
m.T0[gm].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,l0,l1,l2,ac,l4,9,b)
a=m.M
gn=m.ExcPending
if gn!=0{goto a
}
ab=ab+1
ac=ac+do
goto bL
W:Z=0
aa=l2
bO:if Z==4{goto b
}
if Z!=0{goto bP
}
bQ:gj= *_i32(a,uint32(l6<<2)+uint32(_consts[177]))
m.T0[gj].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,l0,l1,aa,l3,l4,8,b)
a=m.M
gk=m.ExcPending
if gk!=0{goto a
}
Z=Z+1
aa=aa+do
goto bO
V:ba= *_i32(a,uint32(l6<<2)+uint32(_consts[177]))
m.T0[ba].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,l0,l1,l2,l3,l4,7,b)
a=m.M
gf=m.ExcPending
if gf!=0{goto a
}
m.T0[ba].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,l0,l1,l2,k,l4,7,h)
a=m.M
gg=m.ExcPending
if gg!=0{goto a
}
m.T0[ba].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,l0,l1,j,k,l4,7,h)
a=m.M
gh=m.ExcPending
if gh!=0{goto a
}
goto b
U:a9= *_i32(a,uint32(l6<<2)+uint32(_consts[177]))
m.T0[a9].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,l0,l1,l2,l3,l4,6,h)
a=m.M
gc=m.ExcPending
if gc!=0{goto a
}
m.T0[a9].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,l0,l1,j,l3,l4,6,h)
a=m.M
gd=m.ExcPending
if gd!=0{goto a
}
m.T0[a9].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,l0,l1,l2,k,l4,6,b)
a=m.M
ge=m.ExcPending
if ge!=0{goto a
}
goto b
T:a8= *_i32(a,uint32(l6<<2)+uint32(_consts[177]))
m.T0[a8].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,l0,l1,l2,l3,l4,5,b)
a=m.M
f9=m.ExcPending
if f9!=0{goto a
}
m.T0[a8].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,l0,l1,j,l3,l4,5,h)
a=m.M
ga=m.ExcPending
if ga!=0{goto a
}
m.T0[a8].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,l0,l1,j,k,l4,5,h)
a=m.M
gb=m.ExcPending
if gb!=0{goto a
}
goto b
S:a7= *_i32(a,uint32(l6<<2)+uint32(_consts[177]))
m.T0[a7].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,l0,l1,l2,l3,l4,4,h)
a=m.M
f6=m.ExcPending
if f6!=0{goto a
}
m.T0[a7].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,l0,l1,l2,k,l4,4,h)
a=m.M
f7=m.ExcPending
if f7!=0{goto a
}
m.T0[a7].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,l0,l1,j,l3,l4,4,b)
a=m.M
f8=m.ExcPending
if f8!=0{goto a
}
goto b
R:Fn27107(m,l0,l1,l2,l3,l4,b,l6)
a=m.M
f2=m.ExcPending
if f2!=0{goto a
}
Fn27107(m,l0,l1,l2,k,l4,b,l6)
a=m.M
f3=m.ExcPending
if f3!=0{goto a
}
Fn27107(m,l0,l1,j,l3,l4,b,l6)
a=m.M
f4=m.ExcPending
if f4!=0{goto a
}
Fn27107(m,l0,l1,j,k,l4,b,l6)
a=m.M
f5=m.ExcPending
if f5!=0{goto a
}
goto b
Q:dq=2
dr= *_i32(a,uint32(l6<<(uint(dq)%32))+uint32(_consts[177]))
m.T0[dr].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,l0,l1,l2,l3,l4,dq,b)
a=m.M
f0=m.ExcPending
if f0!=0{goto a
}
if s<=k{goto b
}
m.T0[dr].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,l0,l1,l2,k,l4,2,b)
a=m.M
f1=m.ExcPending
if f1!=0{goto a
}
goto b
P:dp= *_i32(a,uint32(l6<<2)+uint32(_consts[177]))
m.T0[dp].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,l0,l1,l2,l3,l4,1,b)
a=m.M
fY=m.ExcPending
if fY!=0{goto a
}
if r<=j{goto b
}
m.T0[dp].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,l0,l1,j,l3,l4,1,b)
a=m.M
fZ=m.ExcPending
if fZ!=0{goto a
}
goto b
bP:gi= *_i32(a,uint32(l0)+uint32(_consts[139]))
if gi<=aa{goto b
}
goto bQ
bM:gl= *_i32(a,uint32(l0)+uint32(_consts[140]))
if gl<=ac{goto b
}
goto bN
ac:dN=b<<1
dO=int32(*_u8(a,uint32(b)+uint32(_consts[138])))
if dO!=0{goto bR
}
bS:dP=int32(*_u8(a,uint32(b)+uint32(_consts[143])))
if dP!=0{goto bT
}
bU:dQ=h<<1
dR=int32(*_u8(a,uint32(b)+uint32(_consts[138])))
if dR!=0{goto bV
}
bW:dS=int32(*_u8(a,uint32(b)+uint32(_consts[143])))
if dS!=0{goto bX
}
bY:goto d
ab:dH=h<<1
dI=int32(*_u8(a,uint32(b)+uint32(_consts[138])))
if dI!=0{goto bZ
}
b0:dJ=int32(*_u8(a,uint32(b)+uint32(_consts[143])))
if dJ!=0{goto b1
}
b2:dK=b<<1
dL=int32(*_u8(a,uint32(b)+uint32(_consts[138])))
if dL!=0{goto b3
}
b4:dM=int32(*_u8(a,uint32(b)+uint32(_consts[143])))
if dM!=0{goto b5
}
b6:goto d
aa:dB=b<<1
dC=int32(*_u8(a,uint32(b)+uint32(_consts[138])))
if dC!=0{goto b7
}
b8:dD=int32(*_u8(a,uint32(b)+uint32(_consts[143])))
if dD!=0{goto b9
}
ca:dE=h<<1
dF=int32(*_u8(a,uint32(b)+uint32(_consts[138])))
if dF!=0{goto cb
}
cc:dG=int32(*_u8(a,uint32(b)+uint32(_consts[143])))
if dG!=0{goto cd
}
ce:goto d
Z:dv=h<<1
dw=int32(*_u8(a,uint32(b)+uint32(_consts[138])))
if dw!=0{goto cf
}
cg:dx=int32(*_u8(a,uint32(b)+uint32(_consts[143])))
if dx!=0{goto ch
}
ci:dy=b<<1
dz=int32(*_u8(a,uint32(b)+uint32(_consts[138])))
if dz!=0{goto cj
}
ck:dA=int32(*_u8(a,uint32(b)+uint32(_consts[143])))
if dA!=0{goto cl
}
cm:goto d
m:ds=b<<1
dt=int32(*_u8(a,uint32(l5)+uint32(_consts[138])))
if dt!=0{goto cn
}
co:du=int32(*_u8(a,uint32(l5)+uint32(_consts[143])))
if du!=0{goto cp
}
cq:goto d
Y:if l5!=3{goto d
}
goto m
cn:gr= *_i32(a,uint32(l1)+uint32(_consts[155]))
gs=int32(*_u8(a,uint32(ds)+uint32(_consts[178])))
base.MemoryFill(m,gr+l3,gs,dt)
goto co
cp:gt=int32(*_u8(a,uint32(ds)+uint32(_consts[179])))
base.MemoryFill(m,l1+l2&31+4220,gt,du)
goto cq
cf:gu= *_i32(a,uint32(l1)+uint32(_consts[155]))
gv=int32(*_u8(a,uint32(dv)+uint32(_consts[178])))
base.MemoryFill(m,gu+l3,gv,dw)
goto cg
ch:gw=int32(*_u8(a,uint32(dv)+uint32(_consts[179])))
base.MemoryFill(m,l1+l2&31+4220,gw,dx)
goto ci
cj:gx= *_i32(a,uint32(l1)+uint32(_consts[155]))
gy=int32(*_u8(a,uint32(dy)+uint32(_consts[178])))
base.MemoryFill(m,gx+l3,gy,dz)
goto ck
cl:gz=int32(*_u8(a,uint32(dy)+uint32(_consts[179])))
base.MemoryFill(m,l1+(l2+ad)&31+4220,gz,dA)
goto cm
b7:gA= *_i32(a,uint32(l1)+uint32(_consts[155]))
gB=int32(*_u8(a,uint32(dB)+uint32(_consts[178])))
base.MemoryFill(m,gA+l3,gB,dC)
goto b8
b9:gC=int32(*_u8(a,uint32(dB)+uint32(_consts[179])))
base.MemoryFill(m,l1+l2&31+4220,gC,dD)
goto ca
cb:gD= *_i32(a,uint32(l1)+uint32(_consts[155]))
gE=int32(*_u8(a,uint32(dE)+uint32(_consts[178])))
base.MemoryFill(m,gD+l3,gE,dF)
goto cc
cd:gF=int32(*_u8(a,uint32(dE)+uint32(_consts[179])))
base.MemoryFill(m,l1+(l2+ad)&31+4220,gF,dG)
goto ce
bZ:gG= *_i32(a,uint32(l1)+uint32(_consts[155]))
gH=int32(*_u8(a,uint32(dH)+uint32(_consts[178])))
base.MemoryFill(m,gG+l3,gH,dI)
goto b0
b1:gI=int32(*_u8(a,uint32(dH)+uint32(_consts[179])))
base.MemoryFill(m,l1+l2&31+4220,gI,dJ)
goto b2
b3:gJ= *_i32(a,uint32(l1)+uint32(_consts[155]))
gK=int32(*_u8(a,uint32(dK)+uint32(_consts[178])))
base.MemoryFill(m,gJ+(l3+ad),gK,dL)
goto b4
b5:gL=int32(*_u8(a,uint32(dK)+uint32(_consts[179])))
base.MemoryFill(m,l1+l2&31+4220,gL,dM)
goto b6
bR:gM= *_i32(a,uint32(l1)+uint32(_consts[155]))
gN=int32(*_u8(a,uint32(dN)+uint32(_consts[178])))
base.MemoryFill(m,gM+l3,gN,dO)
goto bS
bT:gO=int32(*_u8(a,uint32(dN)+uint32(_consts[179])))
base.MemoryFill(m,l1+l2&31+4220,gO,dP)
goto bU
bV:gP= *_i32(a,uint32(l1)+uint32(_consts[155]))
gQ=int32(*_u8(a,uint32(dQ)+uint32(_consts[178])))
base.MemoryFill(m,gP+(l3+ad),gQ,dR)
goto bW
bX:gR=int32(*_u8(a,uint32(dQ)+uint32(_consts[179])))
base.MemoryFill(m,l1+l2&31+4220,gR,dS)
goto bY
}
func Fn29648(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var az,cn,b,co,cp,I,h,c,aA,cq,cr,cs,ct,cu,cv,cw int32
var cx,cy,fe,ff,v,aB,cz,cA,cB,w,aC,aD,aE,aF,x,aG int32
var fg,fh,fi,aH,cC,cD,cE,aI,aJ,aK,aL,y,aM,fj,fk,fl int32
var i,p,cF,aN,cG,cH,J,aO,aP,aQ,aR,aS,aT,aU,fm,fn int32
var K,L,fo,j,N,aV,O,aW,z,aX,aY,aZ,P,a0,fp,fq int32
var A,a1,e,cI,cJ,cK,cL,B,a2,Q,a3,a4,a5,C,d,R int32
var a6,a7,a8,fr,q,cM,cN,S,a9,ba,T,r,cO,cP,cQ,cR int32
var U,cS,cT,cU,cV,cW,cX,cY,bb,bc,V,cZ,c0,fs,c1,ft int32
var bd,c2,fu,fv,fw,be,fx,s,W,bf,X,bg,bh,bi,bj,Y int32
var bk,fy,fz,fA,fB,bl,fC,fD,k,Z,bm,aa,bn,D,bo,bp int32
var bq,ab,br,fE,fF,bs,fG,fH,c3,c4,fI,c5,bt,bu,ac,fJ int32
var c6,c7,bv,bw,c8,bx,c9,by,fK,da,bz,db,fL,dc,dd,fM int32
var fN,de,df,dg,dh,fO,di,dj,dk,dl,ad,bA,bB,ae,dm,fP int32
var t,f,l,af,dn,E,do,fQ,fR,fS,dp,fT,fU,fV,dq,dr int32
var ds,dt,du,dv,dw,dx,dy,fW,fX,fY,fZ,bC,ag,dz,dA,bD int32
var dB,bE,bF,bG,dC,dD,dE,f0,dF,f1,dG,dH,bH,bI,bJ,dI int32
var f2,dJ,bK,dK,dL,ah,ai,bL,aj,F,dM,dN,dO,dP,ak,dQ int32
var dR,dS,dT,dU,f3,dV,dW,f4,f5,f6,dX,dY,f7,n,al,bM int32
var am,bN,G,bO,bP,bQ,an,bR,f8,f9,ga,gb,dZ,d0,gc,d1 int32
var bS,bT,ao,gd,d2,d3,bU,bV,d4,bW,d5,bX,ge,d6,bY,d7 int32
var gf,d8,d9,gg,gh,ea,eb,gi,ec,ed,ee,ef,ap,bZ,b0,aq int32
var eg,gj,eh,gk,u,g,o,ar,H,ei,ej,gl,gm,gn,ek,el int32
var gp,gq,gr,gs,em,en,eo,b1,b2,b3,ep,eq,b4,er,es,et int32
var eu,as,at,gt,ev,ew,ex,gu,gv,gw,gx,gy,ey,ez,gz,gA int32
var eA,b5,b6,au,gB,eB,eC,b7,b8,eD,b9,eE,ca,gC,eF,cb int32
var eG,gD,eH,eI,gE,gF,eJ,av,aw,eK,eL,cc,eM,cd,ce,cf int32
var eN,eO,eP,gG,eQ,eR,eS,cg,ch,ci,gH,gI,eT,eU,eV,eW int32
var eX,gJ int32
var gK,cj,eY,eZ,e0,e1,e2,e3,ax,ay,gL,e4,e5,e6,gM,gN int64
var gO,e7,ck,cl,e8,e9,fa,fb,gP,cm,gQ,fc,fd int64
az=0
cn=m.G0
b=(cn-3200)& -64
m.G0=b
co=int32(*_u8(a,uint32(l3)+uint32(_consts[180])))
cp=2
I=co<<(uint(cp)%32)
h=int32(*_u8(a,uint32(l3)+uint32(_consts[181])))
c=h<<(uint(cp)%32)
aA=l4<<1
cq= *_i32(a,uint32(l0)+uint32(_consts[182]))
cr=31
cs=5
ct= *_i32(a,uint32(l0)+uint32(_consts[183]))
cu= *_i32(a,uint32(l0)+268)
cv= *_i32(a,uint32(l0)+252)
cw= *_i32(a,uint32(l0)+40)
cx= *_i32(a,uint32(l0)+24)
cy= *_i32(a,uint32(l0))
fe= *_i32(a,uint32(l0)+uint32(_consts[184]))
ff= *_i32(a,uint32(fe)+140)
v=ff&8
if v!=0{goto g
}
aH=0
if aH<I{goto h
}
cC=aH
i:cD=0
if cD<c{goto j
}
cE=cD
k:aI=cy
aJ=cx
aK=cv
aL=aH
l:if base.B2i32(aL==cC)==0{goto m
}
n:i=1
p=i<<(uint(l4)%32)
cF=co+cq&(cq>>(uint(cr)%32))>>(uint(cs)%32)
aN=ct&(ct>>(uint(cr)%32))>>(uint(cs)%32)+h
*_i32(a,uint32(l1))=0
*_i64(a,uint32(l1)+8)=0
if l4!=i{A=i
goto a
}
cG=int32(1)<<(uint(l3)%32)
if cG&3866592==0{A=i
goto a
}
if cG&4063226==0{A=i
goto a
}
if v!=0{A=i
goto a
}
if h<aN{goto o
}
cH=aN
p:J=0
aO=J
aP=J
aQ=J
q:if cF<=aO{A=J
goto a
}
aR=0
aS=aQ
aT=aP
aU=aQ<<5
r:if cH<=aR{goto s
}
fm= *_i32(a,uint32(l0))
fn= *_i32(a,uint32(l0)+12)
K=0
L=fn+aU
t:if K==32{goto u
}
fo=m.G0
j=fo-256
m.G0=j
N=0
aV=j+128
v:if N==16{goto w
}
Fn27426(m,K+(fm+aT)+N,c,aV)
a=m.M
N=N+2
aV=aV+16
goto v
g:aB=0
if aB<I{goto x
}
cz=aB
y:cA=0
if cA<c{goto z
}
cB=cA
A:w=1
aC=cy
aD=cv<<(uint(w)%32)
aE=cx<<(uint(w)%32)
aF=aB
B:if base.B2i32(aF==cz)==0{goto C
}
goto n
x:cz=I
goto y
z:cB=c
goto A
C:x=0
aG=cB
D:if aG==0{aC=aC+c<<(uint(w)%32)
aD=aD+cu<<(uint(w)%32)
aE=cw<<(uint(w)%32)+aE
aF=aF+1
goto B
}
fg=int32(*_u16(a,uint32(x+aE)))
fh=int32(*_u16(a,uint32(x+aD)))
fi=fg-fh
*_u16(a,uint32(x+aC))=uint16(fi)
x=x+2
aG=aG-1
goto D
h:cC=I
goto i
j:cE=c
goto k
m:y=0
aM=aI
E:if base.B2i32(y==cE)!=0{aI=aI+c<<1
aJ=aJ+cw
aK=aK+cu
aL=aL+1
goto l
}
fj=int32(*_u8(a,uint32(y+aJ)))
fk=int32(*_u8(a,uint32(y+aK)))
fl=fj-fk
*_u16(a,uint32(aM))=uint16(fl)
y=y+1
aM=aM+2
goto E
a:a1=5
e=int32(16)<<(uint(aA)%32)
cI=h*p
cJ=l4<<7
cK=1
cL=b- -64
B=cK
a2=0
Q=l0+149229
a3=az
a4=az
a5=az
F:if a3<cF{goto G
}
*_u8(a,uint32(l1)+32)=uint8(B)
*_i32(a,uint32(l2))=B
fc= *_i64(a,uint32(l1)+24)
if fc==9223372036854775807{goto d
}
fd=fc<<6>>2
*_i64(a,uint32(l1)+24)=fd
if B==0{goto d
}
*_i64(a,uint32(l1)+8)=fd
H:m.G0=cn
return
o:cH=h
goto p
s:aO=int32(int64(aO)+int64(p))
aP=aP+h*p<<5
aQ=aS
goto q
u:aR=aR+4
aS=aS+8
aT=aT+32
aU=aU+256
goto r
I:K=K+16
L=L+128
goto t
w:O=0
aW=j
J:if O!=16{Fn27426(m,j+128+O,8,aW)
a=m.M
O=O+2
aW=aW+16
goto J
}
z=0
K:if z==128{goto L
}
fq=int32(*_u16(a,uint32(z+j)))
*_u16(a,uint32(L+z))=uint16(fq)
z=z+2
goto K
M:m.G0=j+256
goto I
L:aX=j
aY=0
aZ=L
N:if aY==8{goto M
}
P=0
a0=aX
O:if P!=16{fp=int32(*_u16(a,uint32(a0)))
*_u16(a,uint32(aZ+P))=uint16(fp)
P=P+2
a0=a0+16
goto O
}
aX=aX+2
aY=aY+1
aZ=aZ+16
goto N
G:C=0
d=cL
R=B
a6=a4
a7=a5
a8=a2
P:if aN<=C{goto Q
}
fr= *_i32(a,uint32(l0))
q=fr+a7
switch l4-cK{case 0:goto R
case 1:goto S
default:}
if v==0{goto T
}
df= -64
dg=b-df
dh=0
fO=m.G0
di=fO+df
dj=di
dk=q
dl=dh
ad=dh
U:if ad==2{goto V
}
t=dj
f=dk
l=dl
af=0
W:if af==4{goto X
}
if ad==0{goto Y
}
dp=4
fT= *_i32(a,uint32(l)+48)
fU= *_i32(a,uint32(l)+32)
fV= *_i32(a,uint32(l)+16)
gK=int64(*_i32(a,uint32(l)))
dq=f
dr=l+dp
ds=32
dt=48
du=dp
dv=fT
cj=gK
dw=fU
dx=fV
dy=16
Z:eY=base.I64_extend_i32_s(dx)
eZ=base.I64_extend_i32_s(dw)
e0=eY-eZ
e1=6270
e2=base.I64_extend_i32_s(dv)
e3=cj-e2
ax= -8192
ay=14
gL=int64(uint64(e0*e1+e3*15137-ax)>>(uint(ay)%64))
*_u32(a,uint32(dy+t))=uint32(gL)
e4=cj+e2
e5=eY+eZ
e6=11585
gM=int64(uint64((e4-e5)*e6-ax)>>(uint(ay)%64))
*_u32(a,uint32(t+ds))=uint32(gM)
gN=int64(uint64(e0*70368744162527+e3*e1-ax)>>(uint(ay)%64))
*_u32(a,uint32(t+dt))=uint32(gN)
gO=int64(uint64((e4+e5)*e6-ax)>>(uint(ay)%64))
*_u32(a,uint32(t))=uint32(gO)
t=t+du
f=dq
l=dr
af=af+1
goto W
Q:cL=d
B=R
a2=a8
Q=Q+cI
a3=int32(int64(p)+int64(a3))
a4=a4+h<<(uint(aA)%32)>>(uint(l4)%32)<<(uint(a1)%32)
a5=a5+cI<<(uint(a1)%32)
goto F
e:C=int32(int64(C)+int64(p))
d=eW
R=eX
a6=a6+i<<(uint(aA)%32)<<(uint(a1)%32)
a7=a7+p<<3
a8=eV^31+a8
goto P
b:aw=int32(*_u16(a,uint32(b)+62))
*_u8(a,uint32(C+Q))=uint8(base.B2i32(aw==0))
switch aw{case 0:goto aa
case 1:goto ab
default:}
cc=0
if cc<e{goto ac
}
eM=cc
ad:cd=b+1088
ce=eM
cf=cc
ae:if ce!=0{goto af
}
eP=cf
ag:gG= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=eP+gG
aa:if aw!=0{goto ah
}
eQ=R
ai:eR=0
if eR<e{goto aj
}
eS=eR
ak:cg=av
ch=b+2112
ci=eS
cm=0
al:if ci!=0{goto am
}
gQ= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(l1)+8)=gQ+cm>>2
eV=base.I32_clz(aw+1)
eW=av
eX=eQ
goto e
T:eb=0
gi=m.G0
ec=gi-32
ed=ec
ee=q
ef=eb
ap=eb
an:if ap==2{goto ao
}
u=ed
g=ee
o=ef
ar=0
ap:if ar==4{goto aq
}
if ap==0{goto ar
}
el=2
gp=int32(*_i16(a,uint32(o)+24))
gq=int32(*_i16(a,uint32(o)+16))
gr=int32(*_i16(a,uint32(o)+8))
gs=int32(*_i16(a,uint32(o)))
em=g
en=o+el
eo=el
b1=gr
b2=gq
b3=gs
ep=16
eq=24
b4=gp
er=8
as:es=b1-b2
et=6270
eu=b3-b4
as= -8192
at=14
gt=int32(uint32(es*et+eu*15137-as)>>(uint(at)%32))
*_u16(a,uint32(er+u))=uint16(gt)
ev=b3+b4
ew=b1+b2
ex=11585
gu=int32(uint32((ev-ew)*ex-as)>>(uint(at)%32))
*_u16(a,uint32(u+ep))=uint16(gu)
gv=int32(uint32(es*1073726687+eu*et-as)>>(uint(at)%32))
*_u16(a,uint32(u+eq))=uint16(gv)
gw=int32(uint32((ev+ew)*ex-as)>>(uint(at)%32))
*_u16(a,uint32(u))=uint16(gw)
u=u+eo
g=em
o=en
ar=ar+1
goto ap
at:dL=0
ah=dL
ai=d
bL=dL
au:if ah==16{goto av
}
dX=8
dY=1
f7=m.G0
n=f7-256
m.G0=n
al=0
bM=n+128
aw:if al==16{goto ax
}
Fn27426(m,q+ah&dX*c<<(uint(dY)%32)+bL&dX<<(uint(dY)%32)+al,c,bM)
a=m.M
al=al+2
bM=bM+16
goto aw
c:ag=int32(*_u16(a,uint32(b)+62))
*_u8(a,uint32(C+Q))=uint8(base.B2i32(ag==0))
switch ag{case 0:goto ay
case 1:goto az
default:}
bD=0
if bD<e{goto aA
}
dB=bD
aB:bE=b+1088
bF=dB
bG=bD
aC:if bF!=0{goto aD
}
dE=bG
aE:f0= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=dE+f0
ay:if ag!=0{goto aF
}
dF=R
aG:f1= *_i32(a,uint32(l0)+uint32(_consts[185]))
e7=0
dG=0
if dG<e{goto aH
}
dH=dG
aI:bH=b- -64
bI=b+2112
bJ=dH
ck=e7
cl=e7
aJ:if bJ!=0{goto aK
}
bK=1
dK=f1<<(uint(bK)%32)-16
fa=base.I64_extend_i32_u(int32(uint32(bK<<(uint(dK)%32))>>(uint(bK)%32)))
fb=base.I64_extend_i32_u(dK)
*_i64(a,uint32(b+3192))=int64(uint64(ck+fa)>>(uint(fb)%64))
gP= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(l1)+8)=gP+int64(uint64(fa+cl)>>(uint(fb)%64))>>2
eV=base.I32_clz(ag+1)
eW=d
eX=dF
goto e
R:if v!=0{goto aL
}
if A==0{goto aM
}
fD=m.G0
k=fD-256
m.G0=k
Z=0
bm=k+128
aN:if Z==16{goto aO
}
Fn27426(m,q+Z,c,bm)
a=m.M
Z=Z+2
bm=bm+16
goto aN
S:if v==0{goto at
}
cM=b- -64
cN=0
S=cN
a9=cN
ba=cM
aP:if S==16{goto aQ
}
bd=8
c2=1
Fn27425(m,q+S&bd*c<<(uint(c2)%32)+a9&bd<<(uint(c2)%32),c,ba)
a=m.M
S=S+4
a9=a9+bd
ba=ba+256
goto aP
aR:fu= *_i32(a,uint32(l0)+48)
fv= *_i32(a,uint32(l0)+44)
fw= *_i32(a,uint32(l0)+68)
be=0
Fn27452(m,b- -64,256,fu,fv,b+1088,b+2112,fw,b+62,25572464,be,be,be)
a=m.M
goto c
aQ:T=0
aS:r=cM+T
if base.B2i32(T==256)==0{goto aT
}
bb=r
bc=0
aU:if bc==16{goto aR
}
V= -16
aV:if V!=0{goto aW
}
bb=bb- -64
bc=bc+1
goto aU
aT:cO=r+768
cP= *_i32(a,uint32(cO))
cQ=r+512
cR= *_i32(a,uint32(cQ))
U=1
cS=(cP+cR)>>(uint(U)%32)
cT=r+256
cU= *_i32(a,uint32(cT))
cV= *_i32(a,uint32(r))
cW=(cU+cV)>>(uint(U)%32)
*_i32(a,uint32(r))=cS+cW
cX=(cV-cU)>>(uint(U)%32)
cY=(cR-cP)>>(uint(U)%32)
*_i32(a,uint32(cO))=cX-cY
*_i32(a,uint32(cQ))=cW-cS
*_i32(a,uint32(cT))=cX+cY
T=T+4
goto aS
aW:cZ=bb+V
c0=cZ-208
fs= *_i32(a,uint32(c0))
c1=cZ-224
ft= *_i32(a,uint32(c1))
*_i32(a,uint32(c0))=ft
*_i32(a,uint32(c1))=fs
V=V+4
goto aV
aL:fx=m.G0
s=fx-256
m.G0=s
W=0
bf=s+128
aX:if W==16{goto aY
}
Fn27426(m,q+W,c,bf)
a=m.M
W=W+2
bf=bf+16
goto aX
aZ:fz= *_i32(a,uint32(l0)+48)
fA= *_i32(a,uint32(l0)+44)
fB= *_i32(a,uint32(l0)+68)
bl=0
Fn27452(m,b- -64,64,fz,fA,b+1088,b+2112,fB,b+62,25574512,bl,bl,bl)
a=m.M
goto c
aY:X=0
bg=s
a0:if X==16{goto a1
}
Fn27426(m,s+128+X,8,bg)
a=m.M
X=X+2
bg=bg+16
goto a0
a2:m.G0=s+256
goto aZ
a1:bh=s
bi=0
bj=b- -64
a3:if bi==8{goto a2
}
Y=0
bk=bh
a4:if Y!=32{fy=int32(*_i16(a,uint32(bk)))
*_i32(a,uint32(bj+Y))=fy
Y=Y+4
bk=bk+16
goto a4
}
bh=bh+2
bi=bi+1
bj=bj+32
goto a3
f:fG= *_i32(a,uint32(l0)+48)
fH= *_i32(a,uint32(l0)+44)
c3=b+1088
c4=b+2112
fI= *_i32(a,uint32(l0)+68)
c5=128
base.MemoryFill(m,c3,int32(0),c5)
base.MemoryFill(m,c4,int32(0),c5)
bt=25574512
bu= -1
ac=0
a5:if ac==64{goto a6
}
c6=int32(*_i16(a,uint32(bt)))
c7=1
bv=c6<<(uint(c7)%32)
bw=int32(*_i16(a,uint32(bs+bv)))
c8=15
bx=bw>>(uint(c8)%32)
c9= -32768
by=base.B2i32(c6!=0)<<(uint(c7)%32)
fK=int32(*_i16(a,uint32(fG+by)))
da=fK+int32(uint32(bw&32768)>>(uint(c8)%32))+(bw^bx)
if da<=c9{goto a7
}
bz=da
a8:if 32767<=bz{goto a9
}
db=bz
ba:fL=int32(*_i16(a,uint32(fH+by)))
dc=db*fL>>16
dd=bx^dc-bx
*_u16(a,uint32(c3+bv))=uint16(dd)
fM=int32(*_u16(a,uint32(fI+by)))
fN=dd*fM
*_u16(a,uint32(bv+c4))=uint16(fN)
if dc!=0{goto bb
}
de=bu
bc:bt=bt+2
bu=de
ac=ac+1
goto a5
aM:fC= *_i32(a,uint32(l0)+12)
bs=fC+a6
goto f
bd:bs=d
goto f
aO:aa=0
bn=k
be:if aa!=16{Fn27426(m,k+128+aa,8,bn)
a=m.M
aa=aa+2
bn=bn+16
goto be
}
D=0
bf:if D==128{goto bg
}
fF=int32(*_u16(a,uint32(D+k)))
*_u16(a,uint32(d+D))=uint16(fF)
D=D+2
goto bf
bh:m.G0=k+256
goto bd
bg:bo=k
bp=0
bq=d
bi:if bp==8{goto bh
}
ab=0
br=bo
bj:if ab!=16{fE=int32(*_u16(a,uint32(br)))
*_u16(a,uint32(bq+ab))=uint16(fE)
ab=ab+2
br=br+16
goto bj
}
bo=bo+2
bp=bp+1
bq=bq+16
goto bi
bk:av=bs
goto b
a6:fJ=bu+1
*_u16(a,uint32(b+62))=uint16(fJ)
goto bk
a7:bz=c9
goto a8
a9:db=32767
goto ba
bb:de=ac
goto bc
bl:fW= *_i32(a,uint32(l0)+48)
fX= *_i32(a,uint32(l0)+44)
fY= *_i32(a,uint32(l0)+68)
fZ= *_i32(a,uint32(cJ)+uint32(_consts[186]))
bC=0
Fn27452(m,b- -64,16,fW,fX,b+1088,b+2112,fY,b+62,fZ,bC,bC,bC)
a=m.M
goto c
V:bA=dg
bB=0
bm:if bB==4{goto bl
}
ae=0
bn:if ae!=16{dm=ae+bA
fP= *_i32(a,uint32(dm))
*_i32(a,uint32(dm))=(fP+1)>>2
ae=ae+4
goto bn
}
bA=bA+16
bB=bB+1
goto bm
X:dj=dg
dk=f
dl=di
ad=ad+1
goto U
Y:dn=int32(*_i16(a,uint32(f)))
E=4
do=0
fQ=int32(*_i16(a,uint32(f+c*6)))
fR=int32(*_i16(a,uint32(f+c<<2)))
fS=int32(*_i16(a,uint32(f+c<<1)))
dq=f+2
dr=l
ds=8
dt=12
du=16
dv=fQ<<(uint(E)%32)
cj=base.I64_extend_i32_s(dn<<(uint(E)%32))|base.I64_extend_i32_u(base.B2i32(af==do)&base.B2i32(dn!=do))
dw=fR<<(uint(E)%32)
dx=fS<<(uint(E)%32)
dy=E
goto Z
az:dz= *_i32(a,uint32(b)+1088)
dA=dz>>31
dE=dz^dA-dA
goto aE
aA:dB=e
goto aB
aD:dC= *_i32(a,uint32(bE))
dD=dC>>31
bE=bE+4
bF=bF-1
bG=bG+(dC^dD-dD)
goto aC
aF:dF=0
goto aG
aH:dH=e
goto aI
aK:dI= *_i32(a,uint32(bH))
e8=base.I64_extend_i32_s(dI)
f2= *_i32(a,uint32(bI))
e9=base.I64_extend_i32_s(dI-f2)
dJ=4
bH=bH+dJ
bI=bI+dJ
bJ=bJ-1
ck=e8*e8+ck
cl=e9*e9+cl
goto aJ
bo:ga= *_i32(a,uint32(l0)+48)
gb= *_i32(a,uint32(l0)+44)
dZ=b+1088
d0=b+2112
gc= *_i32(a,uint32(l0)+68)
d1=512
base.MemoryFill(m,dZ,int32(0),d1)
base.MemoryFill(m,d0,int32(0),d1)
bS=25573488
bT= -1
ao=0
bp:if ao==256{goto bq
}
d2=int32(*_i16(a,uint32(bS)))
d3=1
bU=d2<<(uint(d3)%32)
bV=int32(*_i16(a,uint32(d+bU)))
d4=15
bW=bV>>(uint(d4)%32)
d5= -32768
bX=base.B2i32(d2!=0)<<(uint(d3)%32)
ge=int32(*_i16(a,uint32(ga+bX)))
d6=ge+int32(uint32(bV&32768)>>(uint(d4)%32))+(bV^bW)
if d6<=d5{goto br
}
bY=d6
bs:if 32767<=bY{goto bt
}
d7=bY
bu:gf=int32(*_i16(a,uint32(gb+bX)))
d8=d7*gf>>16
d9=bW^d8-bW
*_u16(a,uint32(dZ+bU))=uint16(d9)
gg=int32(*_u16(a,uint32(gc+bX)))
gh=d9*gg
*_u16(a,uint32(bU+d0))=uint16(gh)
if d8!=0{goto bv
}
ea=bT
bw:bS=bS+2
bT=ea
ao=ao+1
goto bp
av:aj=0
bx:if aj==128{goto bo
}
F=d+aj
dM=F+384
dN=int32(*_i16(a,uint32(F)))
dO=F+128
dP=int32(*_i16(a,uint32(dO)))
ak=1
dQ=(dN-dP)>>(uint(ak)%32)
dR=F+256
dS=int32(*_i16(a,uint32(dR)))
dT=int32(*_i16(a,uint32(dM)))
dU=(dS-dT)>>(uint(ak)%32)
f3=dQ-dU
*_u16(a,uint32(dM))=uint16(f3)
dV=(dN+dP)>>(uint(ak)%32)
dW=(dS+dT)>>(uint(ak)%32)
f4=dV-dW
*_u16(a,uint32(dR))=uint16(f4)
f5=dU+dQ
*_u16(a,uint32(dO))=uint16(f5)
f6=dV+dW
*_u16(a,uint32(F))=uint16(f6)
aj=aj+2
goto bx
by:ah=ah+4
ai=ai+128
bL=bL+8
goto au
ax:am=0
bN=n
bz:if am!=16{Fn27426(m,n+128+am,8,bN)
a=m.M
am=am+2
bN=bN+16
goto bz
}
G=0
bA:if G==128{goto bB
}
f9=int32(*_u16(a,uint32(G+n)))
*_u16(a,uint32(ai+G))=uint16(f9)
G=G+2
goto bA
bC:m.G0=n+256
goto by
bB:bO=n
bP=0
bQ=ai
bD:if bP==8{goto bC
}
an=0
bR=bO
bE:if an!=16{f8=int32(*_u16(a,uint32(bR)))
*_u16(a,uint32(bQ+an))=uint16(f8)
an=an+2
bR=bR+16
goto bE
}
bO=bO+2
bP=bP+1
bQ=bQ+16
goto bD
bF:av=d
goto b
bq:gd=bT+1
*_u16(a,uint32(b+62))=uint16(gd)
goto bF
br:bY=d5
goto bs
bt:d7=32767
goto bu
bv:ea=ao
goto bw
bG:gx= *_i32(a,uint32(l0)+48)
gy= *_i32(a,uint32(l0)+44)
ey=b+1088
ez=b+2112
gz= *_i32(a,uint32(l0)+68)
gA= *_i32(a,uint32(cJ)+uint32(_consts[186]))
eA=32
base.MemoryFill(m,ey,int32(0),eA)
base.MemoryFill(m,ez,int32(0),eA)
b5=gA
b6= -1
au=0
bH:if au==16{goto bI
}
eB=int32(*_i16(a,uint32(b5)))
eC=1
b7=eB<<(uint(eC)%32)
b8=int32(*_i16(a,uint32(d+b7)))
eD=15
b9=b8>>(uint(eD)%32)
eE= -32768
ca=base.B2i32(eB!=0)<<(uint(eC)%32)
gC=int32(*_i16(a,uint32(gx+ca)))
eF=gC+int32(uint32(b8&32768)>>(uint(eD)%32))+(b8^b9)
if eF<=eE{goto bJ
}
cb=eF
bK:if 32767<=cb{goto bL
}
eG=cb
bM:gD=int32(*_i16(a,uint32(gy+ca)))
eH=eG*gD>>16
eI=b9^eH-b9
*_u16(a,uint32(ey+b7))=uint16(eI)
gE=int32(*_u16(a,uint32(gz+ca)))
gF=eI*gE
*_u16(a,uint32(b7+ez))=uint16(gF)
if eH!=0{goto bN
}
eJ=b6
bO:b5=b5+2
b6=eJ
au=au+1
goto bH
ao:bZ=d
b0=0
bP:if b0==4{goto bG
}
aq=0
bQ:if aq!=8{eg=bZ+aq
gj=int32(*_i16(a,uint32(eg)))
eh=2
gk=int32(uint32(gj+1)>>(uint(eh)%32))
*_u16(a,uint32(eg))=uint16(gk)
aq=aq+eh
goto bQ
}
bZ=bZ+8
b0=b0+1
goto bP
aq:ed=d
ee=g
ef=ec
ap=ap+1
goto an
ar:H=4
ei=int32(*_i16(a,uint32(g)))
ej=0
gl=int32(*_i16(a,uint32(g+c*6)))
gm=int32(*_i16(a,uint32(g+c<<2)))
gn=int32(*_i16(a,uint32(g+c<<1)))
ek=2
em=g+ek
en=o
eo=8
b1=gn<<(uint(H)%32)
b2=gm<<(uint(H)%32)
b3=ei<<(uint(H)%32)|base.B2i32(ar==ej)&base.B2i32(ei!=ej)
ep=H
eq=6
b4=gl<<(uint(H)%32)
er=ek
goto as
bR:av=d
goto b
bI:gB=b6+1
*_u16(a,uint32(b+62))=uint16(gB)
goto bR
bJ:cb=eE
goto bK
bL:eG=32767
goto bM
bN:eJ=au
goto bO
ab:eK=int32(*_i16(a,uint32(b)+1088))
eL=eK>>31
eP=eK^eL-eL
goto ag
ac:eM=e
goto ad
af:eN=int32(*_i16(a,uint32(cd)))
eO=eN>>31
cd=cd+2
ce=ce-1
cf=cf+(eN^eO-eO)
goto ae
ah:eQ=0
goto ai
aj:eS=e
goto ak
am:gH=int32(*_i16(a,uint32(cg)))
gI=int32(*_i16(a,uint32(ch)))
eT=gH-gI
eU=2
cg=cg+eU
ch=ch+eU
ci=ci-1
cm=cm+base.I64_extend_i32_u(eT*eT)
goto al
d:gJ= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=gJ<<11+a2<<9
goto H
}
func Fn31448(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var dr,b,W,bt,bu,r,B,X,ds,bv,dt,du,aC,aD,Y,bw int32
var bx,by,bz,Z,dv,aa,bA,dw,bB,dx,aE,C,dy,bC,dz,bD int32
var aF,aG,aH,aI,aJ,aK,aL,dA,dB,aM,bE,bF,dC,dD,bG,bH int32
var bI,aN,bJ,e,s,l,c,n,bK,bL,bM,bN,dE,bO,bP,dF int32
var bQ,ab,o,aO,bR,aP,dG,dH,bS,bT,bU,bV,dI,D,dJ,E int32
var bW,dK,bX,bY,dL,bZ,b0,b1,t,ac,F,G,b2,dM,b3,b4 int32
var dN,b5,ad,ae,b6,b7,aQ,dO,dP,b8,dQ,dR,dS,b9,dT,u int32
var dU,v,ca,dV,cb,dW,cc,dX,cd,af,ag,aR,aS,ce,dY,cf int32
var dZ,cg,aT,aU,ch,ci,cj,ah,ck,d0,d1,cl,cm,d2,d3,cn int32
var co,d4,ai,aV,aW,cp,aX,d5,d6,cq,cr,cs,ct,d7,H,d8 int32
var I,cu,aY,d9,ea,eb,ec,ed,ee,ef,aj,d,ak,J,aZ,a0 int32
var a1,eg,eh,cv,ei,ej,cw,cx,ek,cy,cz,cA,a2,al,el,K int32
var p,em,a3,am,cB,cC,cD,L,cE,an,cF,cG,en,cH,cI,cJ int32
var eo,ep,a4,eq,er,cK,es,q,a5,a6,a7,et,eu,a8,cL,ao int32
var cM,N,ev,ew,ap,ex,ey,cN,a9,ba,cO,bb,ez,bc,eA,eB int32
var cP,cQ,bd,cR,j,be,eC,eD,cS,eE,aq,ar,eF,as,at,eG int32
var au,av,bf,cT,eH,cU,cV,eI,bg,aw,ax,f,w,k,ay,O int32
var P,x,az,cW,Q,cX,eJ,eK,y,eL,eM,eN,eO,eP,eQ,eR int32
var bh,cY,cZ,c0,eS,i,c1,c2,c3,c4,bi,c5,R,eT,eU,eV int32
var eW,eX,eY,eZ,bj,e0,e1,g,bk,e2,c6,e3,c7,e4,e5,c8 int32
var bl,c9,bm,da,z,S,db,e6,e7,e8,e9,bn,dc,dd,bo,de int32
var h,bp,fa,df,fb,dg,fc,fd,dh,bq,di,T,dj,A,U,dk int32
var dl,fe,ff,fg,dm,br,bs,dn,do,V,aA,dp,fh,dq,aB int32
_=d3
dr=m.G0
b=dr-144
m.G0=b
W=l2
bt=0
bu=b
B:r=bt
B=bu
C:X=0
*_i32(a,uint32(l0)+72)=X
*_i32(a,uint32(l0)+36)=X
*_i64(a,uint32(l0)+64)=0
*_u16(a,uint32(l0)+60)=uint16(X)
ds= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+32)=ds
bv= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+56)=bv*W
*_i32(a,uint32(l0)+52)=bv*r
dt= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+28)=dt-4
du=int32(*_u16(a,uint32(l0)+84))
if du==X{goto i
}
aC=0
aD= -1
D: *_i64(a,uint32(l0)+76)=0
Y= *_i32(a,uint32(l0)+12)
bw= *_i32(a,uint32(l0)+88)
bx=1
by=aD+bx
bz=3
Z=bw+by<<(uint(bz)%32)
dv= *_i32(a,uint32(Z)+4)
aa= *_i32(a,uint32(l0)+8)
bA=Y*dv-aa
dw= *_i32(a,uint32(Z))
bB=Y*dw-aa
dx= *_i32(a,uint32(l0)+96)
aE=int32(*_u16(a,uint32(dx+aC<<(uint(bx)%32))))
C=bw+aE<<(uint(bz)%32)
dy= *_i32(a,uint32(C)+4)
bC=dy*Y-aa
dz= *_i32(a,uint32(C))
bD=dz*Y-aa
if l1==0{goto E
}
aF=bB
aG=bA
aH=bD
aI=bC
F:aJ= *_i32(a,uint32(l0)+92)
aK=aJ+by
aL=int32(*_u8(a,uint32(aK)))
if aL&4!=0{goto G
}
aM=aL
H:if aM&1!=0{goto I
}
bE=int32(*_u8(a,uint32(aJ+aE)))
if bE&1!=0{goto J
}
if(bE^aM)&2!=0{goto c
}
bF=2
dC=base.I32_div_s(aF+aH,bF)
dD=base.I32_div_s(aG+aI,bF)
bG=dC
bH=C
bI=dD
K:aN=Z-8
bJ=aJ+aD
e=bG
s=bH
l=bI
L: *_i32(a,uint32(l0)+48)=e
*_i32(a,uint32(l0)+44)=l
if uint32(aN)<uint32(s){goto M
}
N:aW= *_i32(a,uint32(l0)+48)
if e==aW{goto j
}
cp= *_i32(a,uint32(l0)+80)
if aW<e{goto O
}
aX=2
P:if cp==aX{goto s
}
if cp==0{goto t
}
d5=Fn31454(m,l0)
a=m.M
if d5==0{goto t
}
I=1
d:if I!=0{goto a
}
u:cu= *_i32(a,uint32(l0)+76)
if cu==0{goto v
}
aY= *_i32(a,uint32(l0)+48)
d9= *_i32(a,uint32(l0)+4)
if aY&(d9-1)!=0{goto e
}
ea= *_i32(a,uint32(l0)+52)
if aY<ea{goto e
}
eb= *_i32(a,uint32(l0)+56)
if eb<aY{goto e
}
ec= *_i32(a,uint32(l0)+68)
ed=int32(*_u16(a,uint32(ec)+20))
ee=int32(*_u16(a,uint32(cu)+20))
if(ed^ee)&8!=0{goto e
}
ef= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l0)+32)=ef-4
e:aj= *_i32(a,uint32(l0)+32)
d= *_i32(a,uint32(l0)+68)
ak=d+28
J=(aj-ak)>>2
if J<0{goto Q
}
if ak!=aj{goto R
}
S:a4=0
w:if a4!=0{goto a
}
eq= *_i32(a,uint32(l0)+72)
if eq!=0{goto v
}
er= *_i32(a,uint32(l0)+76)
*_i32(a,uint32(l0)+72)=er
v:cK=aC+1
es=int32(*_u16(a,uint32(l0)+84))
if uint32(cK)<uint32(es){aC=cK
aD=aE
goto D
}
q= *_i32(a,uint32(l0)+72)
if q==0{goto i
}
a5=int32(*_u16(a,uint32(l0)+60))
a6=a5-1
if a6&65535==0{a9=q
goto x
}
if a6&1!=0{goto T
}
a8=q
cL=a6
U:if a5&65535==2{a9=a8
goto x
}
ao=a8
cM=cL
V:N= *_i32(a,uint32(ao))
ev= *_i32(a,uint32(N)+4)
ew= *_i32(a,uint32(ao)+4)
if ev==ew{goto W
}
X:ap= *_i32(a,uint32(N))
ex= *_i32(a,uint32(ap)+4)
ey= *_i32(a,uint32(N)+4)
if ex==ey{goto Y
}
Z:cN=cM-2
if cN&65535!=0{ao=ap
cM=cN
goto V
}
a9=ap
x:ba=0
*_i32(a,uint32(a9))=ba
*_i32(a,uint32(b)+140)=q
*_i32(a,uint32(b)+136)=ba
*_i32(a,uint32(b)+132)=ba
cO= *_i32(a,uint32(l0)+28)
bb= *_i32(a,uint32(cO))
ez= *_i32(a,uint32(l0)+64)
bc= *_i32(a,uint32(cO+ez<<2))
eA= *_i32(a,uint32(l0)+124)
m.T0[eA].(func(*base.Module,int32,int32,int32))(m,l0,bb,bc-1)
a=m.M
eB=m.ExcPending
if eB!=0{goto f
}
if bc<=bb{goto i
}
cQ=0
bd=bb
aa:cR= *_i32(a,uint32(b)+140)
if cR!=0{goto ab
}
cU=cQ
ac:cV= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=cV+4
eI= *_i32(a,uint32(cV)+4)
bg=cU
aw=bd
ad:ax= *_i32(a,uint32(b)+136)
if ax==0{goto k
}
if bg==0{goto k
}
f=ax
w=bg
k=0
ae:ay= *_i32(a,uint32(l0)+4)
O= *_i32(a,uint32(f)+24)
P= *_i32(a,uint32(w)+24)
if O<P{goto af
}
x=P
ag:az=0-ay
cW=(ay+x-1)&az
if P<O{goto ah
}
Q=P
ai:cX=Q&az
if cW<=cX{goto aj
}
y=int32(*_u16(a,uint32(f)+20))
if y&2!=0{i=k
goto b
}
if y&1==0{goto l
}
eL= *_i32(a,uint32(f)+12)
if eL!=1{goto y
}
eM= *_i32(a,uint32(f)+4)
if eM!=w{goto y
}
if y&16==0{i=k
goto b
}
eN= *_i32(a,uint32(l0)+8)
if Q-x<eN{i=k
goto b
}
y:eO= *_i32(a,uint32(f)+8)
if eO!=0{goto l
}
eP= *_i32(a,uint32(w)+4)
if eP!=f{goto l
}
if y&32==0{i=k
goto b
}
eQ= *_i32(a,uint32(l0)+8)
if Q-x<eQ{i=k
goto b
}
l:if y&4!=0{goto ak
}
cZ=cW
c0=cX
al: *_i32(a,uint32(f)+24)=c0
eS=y|64
*_u16(a,uint32(f)+20)=uint16(eS)
*_i32(a,uint32(w)+24)=cZ
i=k+1
b:c1= *_i32(a,uint32(f))
if c1!=0{goto am
}
an:if i==0{goto k
}
c3=b+136
c4=b+132
bi=i
ao:c5= *_i32(a,uint32(c4))
R= *_i32(a,uint32(c3))
eT=int32(*_u8(a,uint32(R)+20))
if eT&64!=0{goto ap
}
bj=bi
aq:if bj!=0{c3=R
c4=c5
bi=bj
goto ao
}
k:e0= *_i32(a,uint32(l0)+136)
m.T0[e0].(func(*base.Module,int32))(m,l0)
a=m.M
e1=m.ExcPending
if e1!=0{goto f
}
if ax==0{goto m
}
g=ax
bk=b+136
ar:e2= *_i32(a,uint32(g)+12)
c6=e2-1
*_i32(a,uint32(g)+12)=c6
if c6!=0{goto as
}
c8= *_i32(a,uint32(g))
*_i32(a,uint32(bk))=c8
bl=c8
c9=bk
at:if bl!=0{g=bl
bk=c9
goto ar
}
bm= *_i32(a,uint32(b)+136)
if bm==0{goto m
}
da= *_i32(a,uint32(bm))
if da==0{goto m
}
z=da
S=bm
db=b+136
au:e6= *_i32(a,uint32(S)+24)
e7= *_i32(a,uint32(z)+24)
if e6<=e7{goto av
}
*_i32(a,uint32(db))=z
e8= *_i32(a,uint32(z))
*_i32(a,uint32(S))=e8
*_i32(a,uint32(z))=S
e9= *_i32(a,uint32(b)+136)
bn=e9
dc=b+136
aw:dd= *_i32(a,uint32(bn))
if dd!=0{z=dd
S=bn
db=dc
goto au
}
m:bo=0
de= *_i32(a,uint32(b)+132)
if de==bo{V=bo
goto n
}
h=de
bp=b+132
ax:fa= *_i32(a,uint32(h)+12)
df=fa-1
*_i32(a,uint32(h)+12)=df
if df!=0{goto ay
}
dh= *_i32(a,uint32(h))
*_i32(a,uint32(bp))=dh
bq=dh
di=bp
az:if bq!=0{h=bq
bp=di
goto ax
}
T= *_i32(a,uint32(b)+132)
if T==0{V=bo
goto n
}
dj= *_i32(a,uint32(T))
if dj==0{goto aA
}
A=dj
U=T
dk=b+132
dl=T
aB:fe= *_i32(a,uint32(U)+24)
ff= *_i32(a,uint32(A)+24)
if fe<=ff{goto aC
}
*_i32(a,uint32(dk))=A
fg= *_i32(a,uint32(A))
*_i32(a,uint32(U))=fg
*_i32(a,uint32(A))=U
dm= *_i32(a,uint32(b)+132)
br=dm
bs=dm
dn=b+132
aD:do= *_i32(a,uint32(br))
if do!=0{A=do
U=br
dk=dn
dl=bs
goto aB
}
V=bs
n:aA=aw+1
if aA<eI{bg=V
aw=aA
goto ad
}
if aA<bc{cQ=V
bd=aA
goto aa
}
i:if b==B{goto aE
}
dp=B-4
fh= *_i32(a,uint32(dp))
W=r-1
bt=fh
bu=dp
goto B
g:m.G0=b+144
return aB
aF:dq=20
*_i32(a,uint32(l0)+36)=dq
aB=dq
goto g
c:goto aF
a:cP= *_i32(a,uint32(l0)+36)
if cP!=98{aB=cP
goto g
}
if W==r{goto aG
}
*_i32(a,uint32(B))=r
r=(r+(W+1))>>1
B=B+4
goto C
E:aF=bA
aG=bB
aH=bC
aI=bD
goto F
G:dA=int32(uint32(aL)>>5)
*_u8(a,uint32(l0)+40)=uint8(dA)
dB=int32(*_u8(a,uint32(aK)))
aM=dB
goto H
I:aN=Z
bJ=aK
e=aF
s=C
l=aG
goto L
J:bG=aH
bH=C-8
bI=aI
goto K
M:c=aN
n=bJ
aH:bK=1
bL=int32(*_u8(a,uint32(n)+1))
if bL&bK!=0{goto aI
}
bM=bL&2
aJ:switch bM{case 0:goto aK
case 1:goto aL
default:}
b9=c+16
if uint32(s)<uint32(b9){goto c
}
dT=int32(*_u8(a,uint32(n)+2))
if dT&3!=2{goto c
}
u= *_i32(a,uint32(l0)+12)
dU= *_i32(a,uint32(c)+20)
v= *_i32(a,uint32(l0)+8)
ca=u*dU-v
dV= *_i32(a,uint32(c)+16)
cb=dV*u-v
dW= *_i32(a,uint32(c)+12)
cc=dW*u-v
dX= *_i32(a,uint32(c)+8)
cd=u*dX-v
if l1==0{goto aM
}
af=cb
ag=ca
aR=cd
aS=cc
aN:ce=c+24
if uint32(ce)<=uint32(s){goto aO
}
d4=Fn31453(m,l0,aS,aR,ag,af,l,e)
a=m.M
if d4==0{goto u
}
goto a
o:if uint32(ai)<uint32(s){c=ai
n=aV
goto aH
}
goto N
aK:bW= *_i32(a,uint32(l0)+12)
dK= *_i32(a,uint32(c)+8)
bX= *_i32(a,uint32(l0)+8)
bY=bW*dK-bX
dL= *_i32(a,uint32(c)+12)
bZ=dL*bW-bX
if l1!=0{goto aP
}
b0=bZ
aQ:if l1!=0{goto aR
}
b1=bY
aS:t=c+16
ac=n+2
F=b0
G=b1
aT:if uint32(t-8)<uint32(s){goto aU
}
dP=Fn31452(m,l0,G,F,l,e)
a=m.M
if dP!=0{goto a
}
goto u
aL:bN= *_i32(a,uint32(l0)+12)
dE= *_i32(a,uint32(c)+12)
bO= *_i32(a,uint32(l0)+8)
bP=bN*dE-bO
dF= *_i32(a,uint32(c)+8)
bQ=bN*dF-bO
if l1!=0{goto aV
}
ab=bQ
aW:if l1!=0{goto aX
}
o=bP
aY:aO= *_i32(a,uint32(l0)+48)
if o==aO{goto p
}
bR= *_i32(a,uint32(l0)+80)
if aO<o{goto aZ
}
aP=2
a0:if bR==aP{goto z
}
if bR==0{goto A
}
dG=Fn31454(m,l0)
a=m.M
if dG==0{goto A
}
E=1
h:if E!=0{goto a
}
ai=c+8
aV=n+1
goto o
aI:bM=bK
goto aJ
aV:ab=bP
goto aW
aX:o=bQ
goto aY
p: *_i32(a,uint32(l0)+48)=o
*_i32(a,uint32(l0)+44)=ab
E=0
goto h
z:bS= *_i32(a,uint32(l0)+56)
bT= *_i32(a,uint32(l0)+52)
bU= *_i32(a,uint32(l0)+48)
bV= *_i32(a,uint32(l0)+44)
if aO<o{goto a1
}
D=0
dJ=Fn31456(m,l0,bV,D-bU,ab,D-o,D-bS,D-bT)
a=m.M
if dJ==D{goto p
}
E=1
goto h
aZ:aP=1
goto a0
A:dH=Fn31455(m,l0,aP)
a=m.M
if dH==0{goto z
}
E=1
goto h
a1:dI=Fn31456(m,l0,bV,bU,ab,o,bT,bS)
a=m.M
if dI==0{goto p
}
E=1
goto h
aP:b0=bY
goto aQ
aR:b1=bZ
goto aS
a2:b8=2
dQ=base.I32_div_s(G+ae,b8)
dR=base.I32_div_s(F+ad,b8)
dS=Fn31452(m,l0,G,F,dQ,dR)
a=m.M
if dS==0{t=t+8
ac=ac+1
F=ad
G=ae
goto aT
}
goto a
aU:b2= *_i32(a,uint32(l0)+12)
dM= *_i32(a,uint32(t))
b3= *_i32(a,uint32(l0)+8)
b4=b2*dM-b3
dN= *_i32(a,uint32(t+4))
b5=dN*b2-b3
if l1!=0{goto a3
}
ad=b5
a4:if l1!=0{goto a5
}
ae=b4
a6:b6=1
b7=int32(*_u8(a,uint32(ac)))
if b7&b6!=0{goto a7
}
aQ=b7&2
a8:if aQ==0{goto a2
}
if aQ!=1{goto c
}
dO=Fn31452(m,l0,G,F,ae,ad)
a=m.M
if dO==0{ai=t
aV=ac
goto o
}
goto a
a3:ad=b4
goto a4
a5:ae=b5
goto a6
a7:aQ=b6
goto a8
aM:af=ca
ag=cb
aR=cc
aS=cd
goto aN
aO:dY= *_i32(a,uint32(c)+24)
cf=dY*u-v
dZ= *_i32(a,uint32(c)+28)
cg=dZ*u-v
if l1!=0{goto a9
}
aT=cg
ba:if l1!=0{goto bb
}
aU=cf
bc:ch=3
ci=n+ch
cj=int32(*_u8(a,uint32(ci)))
ah=cj&ch
if ah==2{goto bd
}
if cj&1==0{goto c
}
cl=aT
cm=aU
be:d2=Fn31453(m,l0,aS,aR,ag,af,cm,cl)
a=m.M
if d2!=0{goto a
}
d3=base.B2i32(ah==2)
if ah==2{goto bf
}
cn=ce
bg:if ah==2{goto bh
}
co=ci
bi:ai=cn
aV=co
goto o
a9:aT=cf
goto ba
bb:aU=cg
goto bc
bd:ck=2
d0=base.I32_div_s(aT+af,ck)
d1=base.I32_div_s(aU+ag,ck)
cl=d0
cm=d1
goto be
bf:cn=b9
goto bg
bh:co=n+2
goto bi
j: *_i32(a,uint32(l0)+48)=e
*_i32(a,uint32(l0)+44)=l
I=0
goto d
s:cq= *_i32(a,uint32(l0)+56)
cr= *_i32(a,uint32(l0)+52)
cs= *_i32(a,uint32(l0)+48)
ct= *_i32(a,uint32(l0)+44)
if aW<e{goto bj
}
H=0
d8=Fn31456(m,l0,ct,H-cs,l,H-e,H-cq,H-cr)
a=m.M
if d8==H{goto j
}
I=1
goto d
O:aX=1
goto P
t:d6=Fn31455(m,l0,aX)
a=m.M
if d6==0{goto s
}
I=1
goto d
bj:d7=Fn31456(m,l0,ct,cs,l,e,cr,cq)
a=m.M
if d7==0{goto j
}
I=1
goto d
Q: *_i32(a,uint32(l0)+36)=99
a4=1
goto w
bk: *_i32(a,uint32(l0)+36)=98
a4=1
goto w
R: *_i32(a,uint32(d)+12)=J
aZ= *_i32(a,uint32(l0)+4)
a0= *_i32(a,uint32(l0)+48)
a1=int32(*_u16(a,uint32(d)+20))
if a1&8!=0{goto bl
}
ei= *_i32(a,uint32(l0)+8)
if ei<=(a0+aZ-1)&(0-aZ)-a0{goto bm
}
bn:cw=1
cx=J-cw
*_i32(a,uint32(d)+8)=cx
ek= *_i32(a,uint32(d)+16)
cy=ek+cw
cz=cy-J
*_i32(a,uint32(d)+16)=cz
cA=ak+cx<<2
a2=cy
al=cz
bo:el= *_i32(a,uint32(cA))
*_i32(a,uint32(d)+24)=el
K= *_i32(a,uint32(l0)+28)
p= *_i32(a,uint32(l0)+64)
if p!=0{goto bp
}
bq: *_i32(a,uint32(K+p<<2))=a2
br:if p==0{goto bs
}
a3=p<<2+K-4
am=p
bt:cB= *_i32(a,uint32(a3))
if cB<=al{goto bu
}
cC=am-1
if cC!=0{a3=a3-4
am=cC
goto bt
}
L= -1
q:cE=K-4
*_i32(a,uint32(l0)+28)=cE
if uint32(cE)<=uint32(aj){goto bk
}
an=K+L<<2
cF=L+1
cG=al
bv:en= *_i32(a,uint32(an))
*_i32(a,uint32(an))=cG
cH=cF-1
if 0<=cH{an=an-4
cF=cH
cG=en
goto bv
}
*_i32(a,uint32(l0)+64)=p+1
bw:cI= *_i32(a,uint32(l0)+76)
if cI==0{goto bx
}
cJ=cI
by: *_i32(a,uint32(d))=aj
*_i32(a,uint32(d)+4)=cJ
eo=int32(*_u16(a,uint32(l0)+60))
ep=eo+1
*_u16(a,uint32(l0)+60)=uint16(ep)
goto S
bl:eg= *_i32(a,uint32(l0)+8)
if eg<=(aZ-1)&a0{goto bz
}
bA: *_i32(a,uint32(d)+8)=0
cv= *_i32(a,uint32(d)+16)
cA=ak
a2=cv+J
al=cv
goto bo
bz:eh=a1|16
*_u16(a,uint32(d)+20)=uint16(eh)
goto bA
bm:ej=a1|32
*_u16(a,uint32(d)+20)=uint16(ej)
goto bn
bp:em= *_i32(a,uint32(K+p<<2))
if a2<=em{goto br
}
goto bq
bs:L= -1
goto q
bu:cD=am-1
if am<=0{L=cD
goto q
}
if al<=cB{goto bw
}
L=cD
goto q
bx: *_i32(a,uint32(l0)+76)=d
cJ=d
goto by
T:a7= *_i32(a,uint32(q))
et= *_i32(a,uint32(a7)+4)
eu= *_i32(a,uint32(q)+4)
if et==eu{goto bB
}
bC:a8=a7
cL=a5-2
goto U
bB: *_i32(a,uint32(q)+4)=a7
goto bC
W: *_i32(a,uint32(ao)+4)=N
goto X
Y: *_i32(a,uint32(N)+4)=ap
goto Z
f:return 0
aG:aB=98
goto g
ab:j=cR
be=b+140
bD:eC= *_i32(a,uint32(j)+16)
if bd!=eC{goto bE
}
eD= *_i32(a,uint32(j))
*_i32(a,uint32(be))=eD
cS= *_i32(a,uint32(j)+24)
eE=int32(*_u8(a,uint32(j)+20))
if eE&8!=0{goto bF
}
as=b+132
bG:at= *_i32(a,uint32(as))
if at==0{goto bH
}
eG= *_i32(a,uint32(at)+24)
if eG<cS{as=at
goto bG
}
au=at
av=as
r: *_i32(a,uint32(j))=au
*_i32(a,uint32(av))=j
bf=be
bI:cT= *_i32(a,uint32(bf))
if cT!=0{j=cT
be=bf
goto bD
}
eH= *_i32(a,uint32(b)+132)
cU=eH
goto ac
bE:bf=j
goto bI
bF:aq=b+136
bJ:ar= *_i32(a,uint32(aq))
if ar==0{goto bK
}
eF= *_i32(a,uint32(ar)+24)
if eF<cS{aq=ar
goto bJ
}
au=ar
av=aq
goto r
bK:au=0
av=aq
goto r
bH:au=0
av=as
goto r
af:x=O
goto ag
ah:Q=O
goto ai
aj:eJ= *_i32(a,uint32(l0)+128)
m.T0[eJ].(func(*base.Module,int32,int32,int32,int32))(m,l0,aw,x,Q)
a=m.M
eK=m.ExcPending
if eK!=0{goto f
}
i=k
goto b
ak:eR=base.I32_div_s(ay*63,int32(64))
bh=(O+P+eR)>>1&az
if bh<x{goto bL
}
cY=az
bM:cZ=cY+bh
c0=bh
goto al
bL:cY=ay
goto bM
am:c2= *_i32(a,uint32(w))
if c2!=0{f=c1
w=c2
k=i
goto ae
}
goto an
ap:eU= *_i32(a,uint32(R)+24)
eV= *_i32(a,uint32(c5)+24)
eW= *_i32(a,uint32(l0)+132)
m.T0[eW].(func(*base.Module,int32,int32,int32,int32))(m,l0,aw,eU,eV)
a=m.M
eX=m.ExcPending
if eX!=0{goto f
}
eY=int32(*_u16(a,uint32(R)+20))
eZ=eY&65471
*_u16(a,uint32(R)+20)=uint16(eZ)
bj=bi-1
goto aq
as:e3= *_i32(a,uint32(g)+8)
c7=e3+1
*_i32(a,uint32(g)+8)=c7
e4= *_i32(a,uint32(g+c7<<2+28))
*_i32(a,uint32(g)+24)=e4
e5= *_i32(a,uint32(g))
bl=e5
c9=g
goto at
av:bn=z
dc=S
goto aw
ay:fb= *_i32(a,uint32(h)+8)
dg=fb-1
*_i32(a,uint32(h)+8)=dg
fc= *_i32(a,uint32(h+dg<<2+28))
*_i32(a,uint32(h)+24)=fc
fd= *_i32(a,uint32(h))
bq=fd
di=h
goto az
aA:V=T
goto n
aC:br=A
bs=dl
dn=U
goto aD
aE:aB=0
goto g
}
func Fn31622(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var dz,dA,dB,aL,c,d,aM,dC,aN,f,aO,dD,aP,dE,dF,q int32
var aQ,dG,R,aR,aS,aT,aU,h,i,dH,aV,dI,S,dJ,aW,dK int32
var aX,dL,aY,dM,aZ,dN,a0,dO,a1,T,a2,a3,a4,a5,U,V int32
var a6,dP,a7,a8,a9,z,r,ba,W,X,Y,bb,dQ,bc,bd,be int32
var bf,Z,bg,bh,bi,j,k,dR,bj,dS,aa,dT,bk,dU,bl,dV int32
var bm,dW,bn,dX,bo,dY,bp,bq,br,E,ab,dZ,d0,bs,ac,ad int32
var d1,d2,bt,bu,bv,d3,F,G,d4,ae,af,d5,bw,bx,H,I int32
var d6,ag,ah,d7,by,bz,J,d8,ai,aj,d9,bA,bB,bC,ea,bD int32
var bE,eb,bF,ec,bG,bH,ed,bI,bJ,ee,bK,ef,bL,bM,eg,bN int32
var bO,eh,bP,ei,bQ,ej,bR,ek,bS,bT,el,bU,bV,em,bW,en int32
var bX,eo,bY,ep,bZ,eq,b0,er,b1,es,b2,et,b3,eu,b4,ev int32
var ew,ex,e,ey,b5,ez,b6,eA,b7,eB,b8,eC,b,t,b9,g int32
var eD,eE,eF,eG,eH,eI,eJ,eK,eL,eM,eN,ca,eO,eP,eQ,eR int32
var eS,ak,cb,cc,l,cd,n,eT,ce,eU,al,eV,cf,eW,cg,eX int32
var ch,eY,ci,eZ,cj,e0,ck,am,cl,cm,cn,co,an,ao,cp,e1 int32
var cq,cr,cs,ap,ct,e2,aq,ar,cu,e3,cv,cw,cx,cy,K,L int32
var e4,as,at,e5,cz,cA,p,e6,e7,e8,e9,fa,fb,cB,fc,fd int32
var fe,ff,cC,fg,fh,fi,fj,fk,fl,cD,fm,fn,fo,fp,cE,o int32
var fq,cF,fr,cG,fs,cH,ft,cI,fu,cJ,fv,cK,cL,fw,A,N int32
var u,fx,cM,fy,fz,B,cN,fA,fB,cO,au,s,C,cP,av,cQ int32
var aw,cR,D,cS,cT,cU,cV,v,w,cW,ax,cX,cY,cZ,c0,c1 int32
var c2,c3,c4,ay,az,c5,c6,c7,c8,fC,c9,da,x,y,db,fD int32
var O,aA,fE,dc,fF,dd,fG,de,aB,aC,aD,df,P,fH,aE,dg int32
var dh,di,dj,dk,dl,Q,fI,aF,aG,fJ,dm,dn,do,aH,aI,fK int32
var dp,dq,dr,fL,fM,fN,fO,fP,fQ,fR,fS,aJ,ds,dt,fT,fU int64
var du,dv,dw,dx,dy,aK int64
dz=m.G0
dA=m.G4
if dz-dA<65536{goto o
}
dB=m.G0
m.G0=dB-32
aL= *_i32(a,uint32(l0))
if 400<=aL{goto p
}
if 120<=aL{goto q
}
fw=m.G0
A=fw-2048
m.G0=A
N= *_i32(a,uint32(l0))
u=N<<1
fx= *_i32(a,uint32(l1)+4)
if fx<u{goto r
}
B=N
s:cN=0
if N<=cN{goto t
}
cO=B-1
au= *_i32(a,uint32(l0)+12)
s=0
dp=0
u:dq=0
if s<cO{goto v
}
C=cO
w:cP=C+1
av=s-C
cQ=B-av
if C<cQ{goto x
}
aw=cQ
y:cR=(cP-av)>>1
if aw<cR{goto z
}
D=cR
A:if 0<D{goto B
}
dw=0
C:dx=dw+dp
if s&1==0{goto D
}
aK=dx
E: *_i32(a,uint32(A+s<<2))=base.I32_wrap_i64(aK)&268435455
c8=s+1
if c8!=u{s=c8
dp=int64(uint64(aK)>>28)
goto u
}
fC= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=B<<1
c9= *_i32(a,uint32(l1)+12)
if uint32(u)<4{goto F
}
da=0
x=c9
y=A
db=da
G:fD= *_i32(a,uint32(y))
O=268435455
*_i32(a,uint32(x))=fD&O
aA=4
fE= *_i32(a,uint32(y+aA))
*_i32(a,uint32(x+aA))=fE&O
dc=8
fF= *_i32(a,uint32(y+dc))
*_i32(a,uint32(x+dc))=fF&O
dd=12
fG= *_i32(a,uint32(y+dd))
*_i32(a,uint32(x+dd))=fG&O
de=16
aB=x+de
aC=db-aA
if da-N<<1&2147483644!=aC{x=aB
y=y+de
db=aC
goto G
}
if u&2==0{dg=aB
goto H
}
aD=aB
df=0-aC
I:P=0
J:fH= *_i32(a,uint32(P+(A+df<<2)))
*_i32(a,uint32(P+aD))=fH&268435455
aE=P+4
if aE!=8{P=aE
goto J
}
dg=aE+aD
H:dh=fC
di=u
dj=dg
K:dk=dh-di
if dk<=0{goto d
}
dl=dk<<2
if dl==0{goto d
}
base.MemoryFill(m,dj,int32(0),dl)
d:Q= *_i32(a,uint32(l1))
if 0<Q{goto L
}
if Q!=0{goto e
}
f: *_i32(a,uint32(l1)+8)=0
e:do=0
M:m.G0=A+2048
aH=l1
aI=do
g: *_i32(a,uint32(aH)+8)=0
fK=m.G0
m.G0=fK+32
return aI
o:base.Wasm_trap_unreachable()
for{}
p:c=m.G0
d=c+ -64
m.G0=d
aM=Fn31608(m,c+-16)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
if aM==0{goto N
}
b8=aM
O:m.G0=d- -64
aH=l1
aI=b8
goto g
a:return 0
N:aN= *_i32(a,uint32(l0))
f=base.I32_div_s(aN,int32(3))
aO=Fn31610(m,c+-32,f)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
if aO==0{goto P
}
b7=aO
Q:Fn31597(m,c+-16)
a=m.M
eB=m.ExcPending
if eB!=0{goto a
}
b8=b7
goto O
P: *_i32(a,uint32(d)+32)=f
aP=Fn31610(m,c+-48,f)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
if aP==0{goto R
}
b6=aP
S:Fn31597(m,c+-32)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
b7=b6
goto Q
R: *_i32(a,uint32(d)+16)=f
dF= *_i32(a,uint32(l0))
q=f<<1
aQ=Fn31610(m,d,dF-q)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
if aQ==0{goto T
}
b5=aQ
U:Fn31597(m,c+-48)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
b6=b5
goto S
T:R= *_i32(a,uint32(l0)+12)
if aN<3{z=R
r=0
goto h
}
aR=7
aS=f&aR
aT= *_i32(a,uint32(d)+44)
if uint32(aR)<=uint32(f-1){goto V
}
a4=R
a5=aT
W:U=a4
V=a5
a6=aS
X:dP= *_i32(a,uint32(U))
*_i32(a,uint32(V))=dP
a7=4
a8=U+a7
a9=a6-1
if a9!=0{U=a8
V=V+a7
a6=a9
goto X
}
z=a8
r=f
h:if q<=r{E=r
ab=z
goto i
}
ba= *_i32(a,uint32(d)+28)
W=(q-r)&7
if W==0{goto Y
}
X=z
Y=ba
bb=W
Z:dQ= *_i32(a,uint32(X))
*_i32(a,uint32(Y))=dQ
bc=4
bd=Y+bc
be=X+bc
bf=bb-1
if bf!=0{X=be
Y=bd
bb=bf
goto Z
}
Z=be
bg=bd
bh=r+W
aa:if 4294967288<uint32(r-q){E=q
ab=Z
goto i
}
bi=bh-q
j=Z
k=bg
ab:dR= *_i32(a,uint32(j))
*_i32(a,uint32(k))=dR
bj=4
dS= *_i32(a,uint32(j+bj))
*_i32(a,uint32(k+bj))=dS
aa=8
dT= *_i32(a,uint32(j+aa))
*_i32(a,uint32(k+aa))=dT
bk=12
dU= *_i32(a,uint32(j+bk))
*_i32(a,uint32(k+bk))=dU
bl=16
dV= *_i32(a,uint32(j+bl))
*_i32(a,uint32(k+bl))=dV
bm=20
dW= *_i32(a,uint32(j+bm))
*_i32(a,uint32(k+bm))=dW
bn=24
dX= *_i32(a,uint32(j+bn))
*_i32(a,uint32(k+bn))=dX
bo=28
dY= *_i32(a,uint32(j+bo))
*_i32(a,uint32(k+bo))=dY
bp=32
bq=j+bp
br=bi+aa
if br!=0{bi=br
j=bq
k=k+bp
goto ab
}
E=q
ab=bq
i:dZ= *_i32(a,uint32(l0))
if E<dZ{goto ac
}
ad:F=c+ -32
G= *_i32(a,uint32(F))
if 0<G{goto ae
}
if G!=0{goto j
}
af: *_i32(a,uint32(F)+8)=0
j:H=c+ -48
I= *_i32(a,uint32(H))
if 0<I{goto ag
}
if I!=0{goto k
}
ah: *_i32(a,uint32(H)+8)=0
k:J= *_i32(a,uint32(d))
if 0<J{goto ai
}
if J!=0{goto l
}
aj: *_i32(a,uint32(d)+8)=0
l:bC=Fn31622(m,c+-32,c+-16)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
if bC!=0{e=bC
goto b
}
bD=c+ -32
bE=Fn31595(m,bD,d,bD)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
if bE!=0{e=bE
goto b
}
bF=Fn31623(m,c+-32,c+-48,l1)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
if bF!=0{e=bF
goto b
}
bG=c+ -32
bH=Fn31595(m,bG,c+-48,bG)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
if bH!=0{e=bH
goto b
}
bI=c+ -32
bJ=Fn31622(m,bI,bI)
a=m.M
ee=m.ExcPending
if ee!=0{goto a
}
if bJ!=0{e=bJ
goto b
}
bK=Fn31622(m,l1,l1)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
if bK!=0{e=bK
goto b
}
bL=c+ -48
bM=Fn31618(m,bL,d,bL)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
if bM!=0{e=bM
goto b
}
bN=c+ -48
bO=Fn31631(m,bN,bN)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
if bO!=0{e=bO
goto b
}
bP=Fn31622(m,d,d)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
if bP!=0{e=bP
goto b
}
bQ=Fn31595(m,c+-32,l1,l1)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
if bQ!=0{e=bQ
goto b
}
bR=Fn31635(m,l1,l1)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
if bR!=0{e=bR
goto b
}
bS=c+ -32
bT=Fn31623(m,bS,l1,bS)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
if bT!=0{e=bT
goto b
}
bU=c+ -32
bV=Fn31623(m,bU,c+-48,bU)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
if bV!=0{e=bV
goto b
}
bW=Fn31623(m,l1,d,l1)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
if bW!=0{e=bW
goto b
}
bX=Fn31623(m,l1,c+-16,l1)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
if bX!=0{e=bX
goto b
}
bY=Fn31614(m,d,f<<2)
a=m.M
ep=m.ExcPending
if ep!=0{goto a
}
if bY!=0{e=bY
goto b
}
bZ=Fn31614(m,c+-48,f*3)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
if bZ!=0{e=bZ
goto b
}
b0=Fn31614(m,l1,q)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
if b0!=0{e=b0
goto b
}
b1=Fn31614(m,c+-32,f)
a=m.M
es=m.ExcPending
if es!=0{goto a
}
if b1!=0{e=b1
goto b
}
b2=Fn31595(m,d,c+-48,d)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
if b2!=0{e=b2
goto b
}
b3=Fn31595(m,d,l1,l1)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
if b3!=0{e=b3
goto b
}
b4=Fn31595(m,l1,c+-32,l1)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
if b4!=0{e=b4
goto b
}
ew=Fn31595(m,l1,c+-16,l1)
a=m.M
ex=m.ExcPending
if ex!=0{goto a
}
e=ew
b:Fn31597(m,d)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
b5=e
goto U
V:aU=f&1073741816
h=R
i=aT
ak:dH= *_i32(a,uint32(h))
*_i32(a,uint32(i))=dH
aV=4
dI= *_i32(a,uint32(h+aV))
*_i32(a,uint32(i+aV))=dI
S=8
dJ= *_i32(a,uint32(h+S))
*_i32(a,uint32(i+S))=dJ
aW=12
dK= *_i32(a,uint32(h+aW))
*_i32(a,uint32(i+aW))=dK
aX=16
dL= *_i32(a,uint32(h+aX))
*_i32(a,uint32(i+aX))=dL
aY=20
dM= *_i32(a,uint32(h+aY))
*_i32(a,uint32(i+aY))=dM
aZ=24
dN= *_i32(a,uint32(h+aZ))
*_i32(a,uint32(i+aZ))=dN
a0=28
dO= *_i32(a,uint32(h+a0))
*_i32(a,uint32(i+a0))=dO
a1=32
T=h+a1
a2=i+a1
a3=aU-S
if a3!=0{aU=a3
h=T
i=a2
goto ak
}
if aS==0{z=T
r=f
goto h
}
a4=T
a5=a2
goto W
Y:Z=z
bg=ba
bh=r
goto aa
ac:d0= *_i32(a,uint32(d)+12)
bs=E
ac=ab
ad=d0
al:d1= *_i32(a,uint32(ac))
*_i32(a,uint32(ad))=d1
d2= *_i32(a,uint32(d))
bt=1
*_i32(a,uint32(d))=d2+bt
bu=4
bv=bs+bt
d3= *_i32(a,uint32(l0))
if bv<d3{bs=bv
ac=ac+bu
ad=ad+bu
goto al
}
goto ad
ae:d4= *_i32(a,uint32(F)+12)
ae=d4+G<<2-4
af=G+1
am:d5= *_i32(a,uint32(ae))
if d5!=0{goto j
}
*_i32(a,uint32(F))=af-2
bw=1
bx=af-bw
if bw<bx{ae=ae-4
af=bx
goto am
}
goto af
ag:d6= *_i32(a,uint32(H)+12)
ag=d6+I<<2-4
ah=I+1
an:d7= *_i32(a,uint32(ag))
if d7!=0{goto k
}
*_i32(a,uint32(H))=ah-2
by=1
bz=ah-by
if by<bz{ag=ag-4
ah=bz
goto an
}
goto ah
ai:d8= *_i32(a,uint32(d)+12)
ai=d8+J<<2-4
aj=J+1
ao:d9= *_i32(a,uint32(ai))
if d9!=0{goto l
}
*_i32(a,uint32(d))=aj-2
bA=1
bB=aj-bA
if bA<bB{ai=ai-4
aj=bB
goto ao
}
goto aj
q:eC=m.G0
b=eC-96
m.G0=b
t= -2
b9= *_i32(a,uint32(l0))
g=b9>>1
eD=Fn31610(m,b+80,g)
a=m.M
eE=m.ExcPending
if eE!=0{goto a
}
if eD==0{goto ap
}
cK=l1
cL=t
aq:m.G0=b+96
aH=cK
aI=cL
goto g
ap:eF= *_i32(a,uint32(l0))
eG=Fn31610(m,b- -64,eF-g)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
if eG==0{goto ar
}
cJ=t
as:Fn31597(m,b+80)
a=m.M
fv=m.ExcPending
if fv!=0{goto a
}
cK=l1
cL=cJ
goto aq
ar:eI= *_i32(a,uint32(l0))
eJ=Fn31610(m,b+48,eI<<1)
a=m.M
eK=m.ExcPending
if eK!=0{goto a
}
if eJ==0{goto at
}
cI=t
au:Fn31597(m,b- -64)
a=m.M
fu=m.ExcPending
if fu!=0{goto a
}
cJ=cI
goto as
at:eL= *_i32(a,uint32(l0))
eM=Fn31610(m,b+32,eL<<1)
a=m.M
eN=m.ExcPending
if eN!=0{goto a
}
if eM==0{goto av
}
cH=t
aw:Fn31597(m,b+48)
a=m.M
ft=m.ExcPending
if ft!=0{goto a
}
cI=cH
goto au
av:ca=b9& -2
eO=Fn31610(m,b+16,ca)
a=m.M
eP=m.ExcPending
if eP!=0{goto a
}
if eO==0{goto ax
}
cG=t
ay:Fn31597(m,b+32)
a=m.M
fs=m.ExcPending
if fs!=0{goto a
}
cH=cG
goto aw
ax:eQ= *_i32(a,uint32(l0))
eR=Fn31610(m,b,(eQ-g)<<1)
a=m.M
eS=m.ExcPending
if eS!=0{goto a
}
if eR==0{goto az
}
cF=t
aA:Fn31597(m,b+16)
a=m.M
fr=m.ExcPending
if fr!=0{goto a
}
cG=cF
goto ay
az:ak= *_i32(a,uint32(l0)+12)
if g<=0{ap=ak
goto m
}
cb=g&7
cc= *_i32(a,uint32(b)+92)
if 8<=uint32(g){goto aB
}
cn=ak
co=cc
aC:an=cn
ao=co
cp=cb
aD:e1= *_i32(a,uint32(an))
*_i32(a,uint32(ao))=e1
cq=4
cr=an+cq
cs=cp-1
if cs!=0{an=cr
ao=ao+cq
cp=cs
goto aD
}
ap=cr
m:ct= *_i32(a,uint32(l0))
if g<ct{goto aE
}
cy=ct
aF: *_i32(a,uint32(b)+80)=g
*_i32(a,uint32(b)+64)=cy-g
K=b+80
L= *_i32(a,uint32(K))
if 0<L{goto aG
}
if L!=0{goto n
}
aH: *_i32(a,uint32(K)+8)=0
n:p= -2
e6=Fn31622(m,b+80,b+16)
a=m.M
e7=m.ExcPending
if e7!=0{goto a
}
if e6!=0{o=p
goto c
}
e8=Fn31622(m,b- -64,b)
a=m.M
e9=m.ExcPending
if e9!=0{goto a
}
if e8!=0{o=p
goto c
}
fa=Fn31625(m,b- -64,b+80,b+48)
a=m.M
fb=m.ExcPending
if fb!=0{goto a
}
if fa!=0{o=p
goto c
}
cB=b+48
fc=Fn31622(m,cB,cB)
a=m.M
fd=m.ExcPending
if fd!=0{goto a
}
if fc!=0{o=p
goto c
}
fe=Fn31625(m,b+16,b,b+32)
a=m.M
ff=m.ExcPending
if ff!=0{goto a
}
if fe!=0{o=p
goto c
}
cC=b+48
fg=Fn31639(m,cC,b+32,cC)
a=m.M
fh=m.ExcPending
if fh!=0{goto a
}
if fg!=0{o=p
goto c
}
fi=Fn31614(m,b+48,g)
a=m.M
fj=m.ExcPending
if fj!=0{goto a
}
if fi!=0{o=p
goto c
}
fk=Fn31614(m,b,ca)
a=m.M
fl=m.ExcPending
if fl!=0{goto a
}
if fk!=0{o=p
goto c
}
cD=b+48
fm=Fn31595(m,b+16,cD,cD)
a=m.M
fn=m.ExcPending
if fn!=0{goto a
}
if fm!=0{o=p
goto c
}
fo=Fn31595(m,b+48,b,l1)
a=m.M
fp=m.ExcPending
if fp!=0{goto a
}
if fo!=0{goto aI
}
cE=0
aJ:o=cE
c:Fn31597(m,b)
a=m.M
fq=m.ExcPending
if fq!=0{goto a
}
cF=o
goto aA
aB:l=ak
cd=g&2147483640
n=cc
aK:eT= *_i32(a,uint32(l))
*_i32(a,uint32(n))=eT
ce=4
eU= *_i32(a,uint32(l+ce))
*_i32(a,uint32(n+ce))=eU
al=8
eV= *_i32(a,uint32(l+al))
*_i32(a,uint32(n+al))=eV
cf=12
eW= *_i32(a,uint32(l+cf))
*_i32(a,uint32(n+cf))=eW
cg=16
eX= *_i32(a,uint32(l+cg))
*_i32(a,uint32(n+cg))=eX
ch=20
eY= *_i32(a,uint32(l+ch))
*_i32(a,uint32(n+ch))=eY
ci=24
eZ= *_i32(a,uint32(l+ci))
*_i32(a,uint32(n+ci))=eZ
cj=28
e0= *_i32(a,uint32(l+cj))
*_i32(a,uint32(n+cj))=e0
ck=32
am=l+ck
cl=n+ck
cm=cd-al
if cm!=0{l=am
cd=cm
n=cl
goto aK
}
if cb==0{ap=am
goto m
}
cn=am
co=cl
goto aC
aE:e2= *_i32(a,uint32(b)+76)
aq=ap
ar=e2
cu=g
aL:e3= *_i32(a,uint32(aq))
*_i32(a,uint32(ar))=e3
cv=4
cw=cu+1
cx= *_i32(a,uint32(l0))
if cw<cx{aq=aq+cv
ar=ar+cv
cu=cw
goto aL
}
cy=cx
goto aF
aG:e4= *_i32(a,uint32(K)+12)
as=e4+L<<2-4
at=L+1
aM:e5= *_i32(a,uint32(as))
if e5!=0{goto n
}
*_i32(a,uint32(K))=at-2
cz=1
cA=at-cz
if cz<cA{as=as-4
at=cA
goto aM
}
goto aH
aI:cE= -2
goto aJ
r:cM=Fn31607(m,l1,u)
a=m.M
fy=m.ExcPending
if fy!=0{goto a
}
if cM!=0{do=cM
goto M
}
fz= *_i32(a,uint32(l0))
B=fz
goto s
t:fA= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=B<<1
fB= *_i32(a,uint32(l1)+12)
dh=fA
di=cN
dj=fB
goto K
v:C=s
goto w
x:aw=cP
goto y
z:D=aw
goto A
B:cS=D&3
cT=2
cU=au+av<<(uint(cT)%32)
cV=au+C<<(uint(cT)%32)
if 4<=uint32(D){goto aN
}
c3=cV
c4=cU
ds=dq
aO:ay=c3
az=c4
c5=cS
dt=ds
aP:fT=int64(*_u32(a,uint32(ay)))
fU=int64(*_u32(a,uint32(az)))
du=fT*fU+dt
c6=4
c7=c5-1
if c7!=0{ay=ay-c6
az=az+c6
c5=c7
dt=du
goto aP
}
dv=du
aQ:dw=dv<<1
goto C
aN:v=cV
w=cU
cW=D&2147483644
dr=dq
aR:fL=int64(*_u32(a,uint32(v)))
fM=int64(*_u32(a,uint32(w)))
ax=4
fN=int64(*_u32(a,uint32(v-ax)))
fO=int64(*_u32(a,uint32(w+ax)))
cX=8
fP=int64(*_u32(a,uint32(v-cX)))
fQ=int64(*_u32(a,uint32(w+cX)))
cY=12
fR=int64(*_u32(a,uint32(v-cY)))
fS=int64(*_u32(a,uint32(w+cY)))
aJ=fL*fM+dr+fN*fO+fP*fQ+fR*fS
cZ=16
c0=v-cZ
c1=w+cZ
c2=cW-ax
if c2!=0{v=c0
w=c1
cW=c2
dr=aJ
goto aR
}
if cS==0{dv=aJ
goto aQ
}
c3=c0
c4=c1
ds=aJ
goto aO
D:dy=int64(*_u32(a,uint32(au+s<<1)))
aK=dy*dy+dx
goto E
F:aD=c9
df=0
goto I
L:fI= *_i32(a,uint32(l1)+12)
aF=fI+Q<<2-4
aG=Q+1
aS:fJ= *_i32(a,uint32(aF))
if fJ!=0{goto e
}
*_i32(a,uint32(l1))=aG-2
dm=1
dn=aG-dm
if dm<dn{aF=aF-4
aG=dn
goto aS
}
goto f
goto f
}
func Fn33852(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var Z,l,bm,n,E,bn,aa,F,ab,ac,bo,bp,bq,br,bs,d int32
var bt,bu,c,bv,bw,ad,ae,bx,G,af,ag,by,bz,ah,ai,bA int32
var aj,H,ak,al,bB,bC,o,bD,am,I,an,ao,bE,ap,bF,bG int32
var J,aq,bH,bI,bJ,bK,bL,ar,as,K,at,au,bM,av,bN,bO int32
var L,aw,bP,bQ,bR,bS,f,bT,g,bU,r,bV,bW,e,bX,b int32
var s,bY,h,bZ,b0,b1,t,b2,b3,b4,b5,b6,b7,ax,b8,ay int32
var az,b9,u,ca,i,cb,cc,cd,v,ce,cf,cg,ch,ci,cj,aA int32
var ck,aB,aC,cl,p,cm,cn,co,cp,cq,N,cr,cs,ct,q,cu int32
var cv,cw,cx,cy,O,cz,cA,cB,P,aD,cC,Q,aE,cD,cE,cF int32
var aF,cG,cH,aG,cI,cJ,aH,cK,cL,aI,cM,cN,aJ,cO,cP,aK int32
var cQ,cR,aL,cS,cT,aM,cU,cV,aN,cW,cX,aO,cY,cZ,aP,c0 int32
var c1,aQ,c2,c3,aR,c4,c5,aS,c6,c7,aT,c8,c9,da,db,dc int32
var dd,de,df,dg,dh,di,dj,dk,dl,dm,dn,do,dp,dq,dr,ds int32
var dt,du,dv,dw,dx,dy,dz,dA,dB,aU,w,R,x,aV,aW,dC int32
var dD,dE,dF,aX,dG,dH,dI,dJ,dK,aY,dL,dM,aZ,y,S,z int32
var a0,a1,a2,dN,T int32
var dO,dP,dQ,U,a3,dR,dS,dT,dU,dV,j,a4,k,a5 int64
var dW,a6,dX,a7,dY,a8,a9,ba,bb,bc,bd,be,bf,dZ,A,B float64
var d0,bg,bh,bi,V,W,d1,d2,C,D,d3,bj,bk,bl,X,Y float64
_,_=b9,cl
Z=0
l= *_i32(a,uint32(l0)+8)
bm= *_i32(a,uint32(l0))
if l==bm{goto r
}
s:d=Fn34278(m,192)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if d!=0{goto t
}
u:a2= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=a2+1
dN= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(dN+a2<<2))=d
T=d
i:return T
r:if l==8{goto v
}
n=l<<1
w:if n<=0{T=Z
goto i
}
E=Fn34278(m,n<<2)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if E==0{T=Z
goto i
}
if l<=0{goto j
}
aa= *_i32(a,uint32(l0)+8)
if l<aa{goto x
}
F=aa
y:if F<n{goto z
}
ab=n
A:ac=ab<<2
if ac==0{goto j
}
bo= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,E,bo,ac)
j:bp=int32(*_u8(a,uint32(l0)+12))
if bp!=0{goto B
}
C:bs=1
*_u8(a,uint32(l0)+12)=uint8(bs)
*_i32(a,uint32(l0)+8)=n
*_i32(a,uint32(l0)+4)=E
goto s
v:n=32
goto w
a:return 0
x:F=l
goto y
z:ab=F
goto A
B:bq= *_i32(a,uint32(l0)+4)
Fn34280(m,bq)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
goto C
t:bu=m.G0
c=bu-128
m.G0=c
Fn32291(m,c- -64,l1,l4)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
Fn32291(m,c,l2,l4)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
dO= *_i64(a,uint32(c)+64)
*_i64(a,uint32(d)+16)=dO
ad= *_i32(a,uint32(c)+72)
*_i32(a,uint32(d)+24)=ad
ae= *_i32(a,uint32(c)+76)
*_i32(a,uint32(d)+28)=ae
bx=int32(*_u8(a,uint32(c)+80))
*_u8(a,uint32(d)+32)=uint8(bx)
G=c+84
if G==ad{goto D
}
by=0
*_u8(a,uint32(c)+80)=uint8(by)
*_i32(a,uint32(c)+76)=8
*_i32(a,uint32(c)+72)=G
k:bz= *_i32(a,uint32(c)+116)
*_i32(a,uint32(d)+68)=bz
dP= *_i64(a,uint32(c)+120)
*_i64(a,uint32(d)+72)=dP
dQ= *_i64(a,uint32(c))
*_i64(a,uint32(d)+80)=dQ
ah= *_i32(a,uint32(c)+8)
*_i32(a,uint32(d)+88)=ah
ai= *_i32(a,uint32(c)+12)
*_i32(a,uint32(d)+92)=ai
bA=int32(*_u8(a,uint32(c)+16))
*_u8(a,uint32(d)+96)=uint8(bA)
aj=0
*_i32(a,uint32(c)+68)=aj
*_i32(a,uint32(c)+116)=aj
H=c+20
if H==ah{goto E
}
bB=0
*_u8(a,uint32(c)+16)=uint8(bB)
*_i32(a,uint32(c)+12)=8
*_i32(a,uint32(c)+8)=H
l:bC= *_i32(a,uint32(c)+52)
*_i32(a,uint32(d)+132)=bC
U=0
*_i64(a,uint32(d)+168)=U
a3=4607182418800017408
*_i64(a,uint32(d)+160)=a3
*_i64(a,uint32(d)+152)=a3
*_i64(a,uint32(d)+144)=U
dR= *_i64(a,uint32(c)+56)
*_i64(a,uint32(d)+136)=dR
*_i64(a,uint32(d)+176)=U
o=0
*_u8(a,uint32(d)+184)=uint8(o)
*_i32(a,uint32(c)+4)=o
*_i32(a,uint32(c)+52)=o
Fn33742(m,o)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
am= *_i32(a,uint32(c)+4)
if 0<am{goto F
}
G:bH=int32(*_u8(a,uint32(c)+16))
if bH!=0{goto H
}
I:bK= *_i32(a,uint32(c)+116)
Fn33742(m,bK)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
ar= *_i32(a,uint32(c)+68)
if 0<ar{goto J
}
K:bP=int32(*_u8(a,uint32(c)+80))
if bP!=0{goto L
}
M:bS= *_i32(a,uint32(l4))
if 0<bS{goto d
}
f=d+16
bT= *_i32(a,uint32(f))
if bT!=2{goto N
}
O: *_i32(a,uint32(l4))=65804
d:m.G0=c+128
goto u
D:af=d+36
*_i32(a,uint32(d)+24)=af
ag=ae<<2
if ag==0{goto k
}
base.MemoryCopy(m,af,G,ag)
goto k
E:ak=d+100
*_i32(a,uint32(d)+88)=ak
al=ai<<2
if al==0{goto l
}
base.MemoryCopy(m,ak,H,al)
goto l
F:I=o
an=0
ao=am
P:bE= *_i32(a,uint32(c)+8)
ap= *_i32(a,uint32(bE+I))
if ap!=0{goto Q
}
J=ao
R:aq=an+1
if aq<J{I=I+4
an=aq
ao=J
goto P
}
goto G
Q:Fn33742(m,ap)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
bG= *_i32(a,uint32(c)+4)
J=bG
goto R
H:bI= *_i32(a,uint32(c)+8)
Fn34280(m,bI)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
goto I
J:as=0
K=as
at=as
au=ar
S:bM= *_i32(a,uint32(c)+72)
av= *_i32(a,uint32(bM+K))
if av!=0{goto T
}
L=au
U:aw=at+1
if aw<L{K=K+4
at=aw
au=L
goto S
}
goto K
T:Fn33742(m,av)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
bO= *_i32(a,uint32(c)+68)
L=bO
goto U
L:bQ= *_i32(a,uint32(c)+72)
Fn34280(m,bQ)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
goto M
V:r=Fn33857(m,f,g,l3,l4)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
bW= *_i32(a,uint32(l4))
if 0<bW{goto d
}
if r==2{goto W
}
e=d+8
bX=m.G0
b=bX-288
m.G0=b
s=b+280
bY=m.G0
h=bY-32
m.G0=h
bZ= *_i32(a,uint32(l4))
if 0<bZ{goto e
}
b0= *_i32(a,uint32(f))
if b0!=0{goto e
}
b1= *_i32(a,uint32(f)+8)
t= *_i32(a,uint32(b1))
b2= *_i32(a,uint32(f)+4)
if b2==0{goto m
}
b3= *_i32(a,uint32(t)+8)
if b3!=1{goto e
}
b4= *_i32(a,uint32(t)+4)
if b4==30{goto m
}
e: *_i64(a,uint32(s))=0
f:m.G0=h+32
u=b+272
ca=m.G0
i=ca-32
m.G0=i
cb= *_i32(a,uint32(l4))
if 0<cb{goto g
}
cc= *_i32(a,uint32(g))
if cc!=0{goto g
}
cd= *_i32(a,uint32(g)+8)
v= *_i32(a,uint32(cd))
ce= *_i32(a,uint32(g)+4)
if ce==0{goto n
}
cf= *_i32(a,uint32(v)+8)
if cf!=1{goto g
}
cg= *_i32(a,uint32(v)+4)
if cg==30{goto n
}
g: *_i64(a,uint32(u))=0
h:m.G0=i+32
p= *_i32(a,uint32(b)+284)
if p==0{goto X
}
co= *_i32(a,uint32(b)+280)
cp= *_i32(a,uint32(e)+136)
Fn33742(m,cp)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
N=Fn34278(m,p+1)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
*_i32(a,uint32(e)+136)=N
if N==0{goto o
}
if p!=0{goto Y
}
Z:cs= *_i32(a,uint32(e)+136)
ct=0
*_u8(a,uint32(cs+p))=uint8(ct)
o:q= *_i32(a,uint32(b)+276)
if q==0{goto aa
}
cw= *_i32(a,uint32(b)+272)
cx= *_i32(a,uint32(e)+140)
Fn33742(m,cx)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
O=Fn34278(m,q+1)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
*_i32(a,uint32(e)+140)=O
if O==0{goto p
}
if q!=0{goto ab
}
ac:cA= *_i32(a,uint32(e)+140)
cB=0
*_u8(a,uint32(cA+q))=uint8(cB)
p:P= *_i32(a,uint32(e)+136)
aD=0
cC= *_i32(a,uint32(b)+284)
if base.B2i32(P==aD)!=base.B2i32(cC!=aD){goto ad
}
ae: *_i32(a,uint32(l4))=7
c:m.G0=b+288
goto d
N:g=d+80
bU= *_i32(a,uint32(g))
if bU!=2{goto V
}
goto O
W: *_i32(a,uint32(l4))=65804
goto d
m:b5= *_i32(a,uint32(t)+8)
*_i32(a,uint32(h)+24)=b5
dS= *_i64(a,uint32(t))
*_i64(a,uint32(h)+16)=dS
b6=Fn32470(m,h+16)
a=m.M
b7=Fn34841(m,h+8,b6)
a=m.M
dT= *_i64(a,uint32(b7))
*_i64(a,uint32(h))=dT
ax=Fn33845(m,l3,h,l4)
a=m.M
b8= *_i32(a,uint32(l4))
if 0<b8{goto af
}
if ax==0{goto ag
}
ay= *_i32(a,uint32(ax)+20)
if ay!=0{goto ah
}
az=9844351
ai:b9=Fn34841(m,s,az)
a=m.M
goto f
af: *_i64(a,uint32(s))=0
goto f
ag: *_i64(a,uint32(s))=0
*_i32(a,uint32(l4))=5
goto f
ah:az=ay
goto ai
n:ch= *_i32(a,uint32(v)+8)
*_i32(a,uint32(i)+24)=ch
dU= *_i64(a,uint32(v))
*_i64(a,uint32(i)+16)=dU
ci=Fn32470(m,i+16)
a=m.M
cj=Fn34841(m,i+8,ci)
a=m.M
dV= *_i64(a,uint32(cj))
*_i64(a,uint32(i))=dV
aA=Fn33845(m,l3,i,l4)
a=m.M
ck= *_i32(a,uint32(l4))
if 0<ck{goto aj
}
if aA==0{goto ak
}
aB= *_i32(a,uint32(aA)+20)
if aB!=0{goto al
}
aC=9844351
am:cl=Fn34841(m,u,aC)
a=m.M
goto h
aj: *_i64(a,uint32(u))=0
goto h
ak: *_i64(a,uint32(u))=0
*_i32(a,uint32(l4))=5
goto h
al:aC=aB
goto am
X:cm= *_i32(a,uint32(e)+136)
Fn33742(m,cm)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
*_i32(a,uint32(e)+136)=0
goto o
Y:base.MemoryCopy(m,N,co,p)
goto Z
aa:cu= *_i32(a,uint32(e)+140)
Fn33742(m,cu)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
*_i32(a,uint32(e)+140)=0
goto p
ab:base.MemoryCopy(m,O,cw,q)
goto ac
an:if P==0{goto ao
}
if Q!=0{goto c
}
ap:if r!=1{goto aq
}
k=0
*_i64(a,uint32(b)+212)=k
a5=4607182418800017408
*_i64(a,uint32(b)+192)=a5
*_i64(a,uint32(b)+184)=a5
*_i64(a,uint32(b)+220)=k
*_i64(a,uint32(b)+228)=k
*_i64(a,uint32(b)+236)=k
*_i64(a,uint32(b)+244)=k
*_i64(a,uint32(b)+252)=k
*_i64(a,uint32(b)+260)=k
*_i32(a,uint32(b)+268)=0
if P!=0{goto ar
}
aZ=f
as:Fn33860(m,b+184,aZ,l3,l4)
a=m.M
d1= *_f64(a,uint32(b)+192)
d2= *_f64(a,uint32(b)+184)
y=b+212
S= -120
C=d2
D=d1
at:z= *_i32(a,uint32(y))
if z!=0{goto au
}
X=C
Y=D
av:a1=S+8
if a1!=0{y=y+4
S=a1
C=X
D=Y
goto at
}
*_f64(a,uint32(e)+152)=Y
*_f64(a,uint32(e)+144)=X
goto c
ad:Q= *_i32(a,uint32(e)+140)
aE=0
cD= *_i32(a,uint32(b)+276)
if base.B2i32(Q==aE)^base.B2i32(cD!=aE)!=0{goto an
}
goto ae
ao:if Q!=0{goto ap
}
j=0
*_i64(a,uint32(b)+212)=j
a4=4607182418800017408
*_i64(a,uint32(b)+192)=a4
*_i64(a,uint32(b)+184)=a4
*_i64(a,uint32(b)+220)=j
*_i64(a,uint32(b)+228)=j
*_i64(a,uint32(b)+236)=j
*_i64(a,uint32(b)+244)=j
*_i64(a,uint32(b)+252)=j
*_i64(a,uint32(b)+260)=j
*_i32(a,uint32(b)+268)=0
Fn33860(m,b+96,f,l3,l4)
a=m.M
Fn33860(m,b+8,g,l3,l4)
a=m.M
cE= *_i32(a,uint32(b)+268)
cF= *_i32(a,uint32(b)+180)
aF=cE+cF
cG= *_i32(a,uint32(b)+264)
cH= *_i32(a,uint32(b)+176)
aG=cG+cH
cI= *_i32(a,uint32(b)+260)
cJ= *_i32(a,uint32(b)+172)
aH=cI+cJ
cK= *_i32(a,uint32(b)+256)
cL= *_i32(a,uint32(b)+168)
aI=cK+cL
cM= *_i32(a,uint32(b)+252)
cN= *_i32(a,uint32(b)+164)
aJ=cM+cN
cO= *_i32(a,uint32(b)+248)
cP= *_i32(a,uint32(b)+160)
aK=cO+cP
cQ= *_i32(a,uint32(b)+244)
cR= *_i32(a,uint32(b)+156)
aL=cQ+cR
cS= *_i32(a,uint32(b)+240)
cT= *_i32(a,uint32(b)+152)
aM=cS+cT
cU= *_i32(a,uint32(b)+236)
cV= *_i32(a,uint32(b)+148)
aN=cU+cV
cW= *_i32(a,uint32(b)+232)
cX= *_i32(a,uint32(b)+144)
aO=cW+cX
cY= *_i32(a,uint32(b)+228)
cZ= *_i32(a,uint32(b)+140)
aP=cY+cZ
c0= *_i32(a,uint32(b)+224)
c1= *_i32(a,uint32(b)+136)
aQ=c0+c1
c2= *_i32(a,uint32(b)+220)
c3= *_i32(a,uint32(b)+132)
aR=c2+c3
c4= *_i32(a,uint32(b)+216)
c5= *_i32(a,uint32(b)+128)
aS=c4+c5
c6= *_i32(a,uint32(b)+212)
c7= *_i32(a,uint32(b)+124)
aT=c6+c7
dW= *_f64(a,uint32(b)+192)
a6= *_f64(a,uint32(b)+104)
dX= *_f64(a,uint32(b)+184)
a7= *_f64(a,uint32(b)+96)
dY= *_f64(a,uint32(b)+112)
switch r{case 0:goto aw
case 1:goto ax
default:}
*_i32(a,uint32(l4))=65804
goto c
q: *_i32(a,uint32(b)+268)=aU
dZ= *_f64(a,uint32(b)+24)
w=b+212
R= -120
A=base.F64_mul(base.F64_mul(a7,dX),be)
B=base.F64_mul(base.F64_mul(a6,dW),bf)
ay:x= *_i32(a,uint32(w))
if x!=0{goto az
}
V=A
W=B
aA:aW=R+8
if aW!=0{w=w+4
R=aW
A=V
B=W
goto ay
}
*_f64(a,uint32(e)+152)=W
*_f64(a,uint32(e)+144)=V
dC= *_i32(a,uint32(l4))
if 0<dC{goto b
}
dD= *_i32(a,uint32(f))
if dD!=0{goto b
}
dE= *_i32(a,uint32(f)+4)
if dE!=0{goto aB
}
aC:dI= *_i32(a,uint32(g))
if dI!=0{goto b
}
dJ= *_i32(a,uint32(g)+4)
if dJ!=0{goto aD
}
aE: *_f64(a,uint32(e)+168)=base.F64_div(base.F64_mul(dZ,bc),bd)
*_f64(a,uint32(e)+160)=base.F64_div(base.F64_mul(a6,dY),a7)
b: *_u8(a,uint32(e)+176)=uint8(base.B2i32(r==0))
goto c
ax:dn= *_i32(a,uint32(b)+36)
*_i32(a,uint32(b)+212)=aT-dn
do= *_i32(a,uint32(b)+40)
*_i32(a,uint32(b)+216)=aS-do
dp= *_i32(a,uint32(b)+44)
*_i32(a,uint32(b)+220)=aR-dp
dq= *_i32(a,uint32(b)+48)
*_i32(a,uint32(b)+224)=aQ-dq
dr= *_i32(a,uint32(b)+52)
*_i32(a,uint32(b)+228)=aP-dr
ds= *_i32(a,uint32(b)+56)
*_i32(a,uint32(b)+232)=aO-ds
dt= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+236)=aN-dt
du= *_i32(a,uint32(b)+64)
*_i32(a,uint32(b)+240)=aM-du
ba= *_f64(a,uint32(b)+8)
bb= *_f64(a,uint32(b)+16)
dv= *_i32(a,uint32(b)+68)
*_i32(a,uint32(b)+244)=aL-dv
dw= *_i32(a,uint32(b)+72)
*_i32(a,uint32(b)+248)=aK-dw
dx= *_i32(a,uint32(b)+76)
*_i32(a,uint32(b)+252)=aJ-dx
dy= *_i32(a,uint32(b)+80)
*_i32(a,uint32(b)+256)=aI-dy
dz= *_i32(a,uint32(b)+84)
*_i32(a,uint32(b)+260)=aH-dz
dA= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+264)=aG-dA
dB= *_i32(a,uint32(b)+92)
aU=aF-dB
bc=bb
bd=ba
be=bb
bf=ba
goto q
aw:c8= *_i32(a,uint32(b)+36)
*_i32(a,uint32(b)+212)=c8+aT
c9= *_i32(a,uint32(b)+40)
*_i32(a,uint32(b)+216)=c9+aS
da= *_i32(a,uint32(b)+44)
*_i32(a,uint32(b)+220)=da+aR
db= *_i32(a,uint32(b)+48)
*_i32(a,uint32(b)+224)=db+aQ
dc= *_i32(a,uint32(b)+52)
*_i32(a,uint32(b)+228)=dc+aP
dd= *_i32(a,uint32(b)+56)
*_i32(a,uint32(b)+232)=dd+aO
de= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+236)=de+aN
df= *_i32(a,uint32(b)+64)
*_i32(a,uint32(b)+240)=df+aM
a8= *_f64(a,uint32(b)+16)
a9= *_f64(a,uint32(b)+8)
dg= *_i32(a,uint32(b)+68)
*_i32(a,uint32(b)+244)=dg+aL
dh= *_i32(a,uint32(b)+72)
*_i32(a,uint32(b)+248)=dh+aK
di= *_i32(a,uint32(b)+76)
*_i32(a,uint32(b)+252)=di+aJ
dj= *_i32(a,uint32(b)+80)
*_i32(a,uint32(b)+256)=dj+aI
dk= *_i32(a,uint32(b)+84)
*_i32(a,uint32(b)+260)=dk+aH
dl= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+264)=dl+aG
dm= *_i32(a,uint32(b)+92)
aU=dm+aF
bc=a8
bd=a9
be=a9
bf=a8
goto q
az:d0= *_f64(a,uint32(R)+uint32(_consts[187]))
aV=x>>31
bg=Fn37887(m,d0,base.F64_convert_i32_u(x^aV-aV))
a=m.M
if x<0{goto aF
}
bh=base.F64_mul(A,bg)
bi=B
aG: *_i32(a,uint32(w))=0
V=bh
W=bi
goto aA
aF:bh=A
bi=base.F64_mul(B,bg)
goto aG
aB:dF= *_i32(a,uint32(f)+8)
aX= *_i32(a,uint32(dF))
dG= *_i32(a,uint32(aX)+8)
if dG!=1{goto b
}
dH= *_i32(a,uint32(aX)+4)
if dH!=30{goto b
}
goto aC
aD:dK= *_i32(a,uint32(g)+8)
aY= *_i32(a,uint32(dK))
dL= *_i32(a,uint32(aY)+8)
if dL!=1{goto b
}
dM= *_i32(a,uint32(aY)+4)
if dM!=30{goto b
}
goto aE
aq: *_i32(a,uint32(l4))=65804
goto c
ar:aZ=g
goto as
au:d3= *_f64(a,uint32(S)+uint32(_consts[187]))
a0=z>>31
bj=Fn37887(m,d3,base.F64_convert_i32_u(z^a0-a0))
a=m.M
if z<0{goto aH
}
bk=base.F64_mul(C,bj)
bl=D
aI: *_i32(a,uint32(y))=0
X=bk
Y=bl
goto av
aH:bk=C
bl=base.F64_mul(D,bj)
goto aI
}
func Fn35121(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,d,aM,dD,f,dE,w,dF,bC,r,h,aN,s,av,t,S int32
var o,p,T,bD,bE,bF,aO,i,U,aP,aQ,V,j,W,aw,bG int32
var dG,aR,aS,bH,aT,bI,aU,bJ,bK,dH,dI,bL,aV,aW,bM,bN int32
var bO,bP,bQ,q,bR,bS,aX,aY,aZ,a0,a1,a2,a3,b,E,k int32
var aj,x,ak,c,al,am,a4,e,F,G,a5,y,a6,ax,H,an int32
var I,u,a7,bT,bU,dJ,bV,bW,bX,bY,dK,bZ,b0,b1,b2,b3 int32
var b4,dL,b5,dM,b6,dN,b7,b8,b9,ca,dO,cb,cc,cd,ce,dP int32
var cf,cg,ch,ci,cj,ck,dQ,cl,dR,cm,cn,co,cp,cq,dS,cr int32
var cs,ct,dT,cu,dU,ao,cv,dV,cw,cx,cy,cz,dW,cA,cB,cC int32
var cD,dX,cE,cF,cG,cH,cI,cJ,dY,cK,dZ,cL,cM,cN,cO,d0 int32
var cP,cQ,cR,d1,cS,d2,J,z,K,cT,ay,cU,cV,L,A,N int32
var az,a8,cW,X,O,Y,aA,cX,cY,cZ,c0,c1,c2,c3,c4,c5 int32
var c6,c7,c8,a9,ba,bb,bc,bd,aB,be,d3,aC,ap,aD,P,aE int32
var aF,bf,c9,aG,bg,da,aH,bh,bi,bj,bk,db,aI,bl,aq,bm int32
var aJ,bn,bo,bp,d4,dc,dd,de,df,dg,dh,di,d5,d6,d7,bq int32
var br,bs,bt,bu,bv,bw,bx,by,dj,dk,dl,dm,dn,do,dp,aK int32
var ar,as,aL,bz,bA,Z,aa,ab,ac,ad,ae,af,ag,l,g,Q int32
var B,C,D,v,R,d8,dq,d9,dr,bB,ds,ea,dt,du,eb,ah int32
var ai,dv,ec,ed,dw,ee,dx,dy,dz,ef,eg,at,au,eh,dA,dB int32
var dC int32
n=0
d= *_i32(a,uint32(l0)+4)
aM= *_i32(a,uint32(d)+52)
dD= *_i32(a,uint32(l0)+24)
f= *_i32(a,uint32(l0)+20)
dE= *_i32(a,uint32(l0)+16)
w= *_i32(a,uint32(l0)+12)
dF= *_i32(a,uint32(l0)+8)
if aM&16777216!=0{goto v
}
bC=1
w:r=dD
h=dE
aN=bC
s=n
av=n
t=dF
S=n
o=int32(uint32(aM)>>16)
p=aM
T=n
k:if aN==0{goto x
}
if uint32(w)<=uint32(t){goto y
}
q=t
z:if uint32(f)<=uint32(h){goto A
}
bR=int32(*_u16(a,uint32(q)))
if uint32((bR-32)&65535)<95{goto B
}
switch o&255{case 0:goto C
case 1:goto D
case 2:goto E
default:}
aX=q+2
if uint32(aX)<uint32(w){q=aX
goto z
}
c2=r
c3=aX
c4=h
c5=1
c6=s
c7=o
c8=p
F:l=c2
g=c4
Q=c5
B=c3
C=c6
D=c7
v=c8
R=n
a:d8=int32(*_u8(a,uint32(l0)+2))
if d8==0{goto l
}
if uint32(B)<uint32(w){goto l
}
if Q==0{goto G
}
if D&255==0{ah=l
ai=g
goto m
}
if uint32(g)<uint32(f){goto H
}
ds=v&255
if uint32(ds)<=62{goto I
}
dt=44
J:du=int32(*_i8(a,uint32(d)+63))
eb=du+1
*_u8(a,uint32(d)+63)=uint8(eb)
*_u8(a,uint32(du+d+76))=uint8(dt)
*_i32(a,uint32(l1))=15
ah=l
ai=g
m:if uint32(ai)<uint32(f){goto K
}
dx=ah
dy=ai
L:dz=int32(*_i8(a,uint32(d)+63))
ef=dz+1
*_u8(a,uint32(d)+63)=uint8(ef)
eg=45
*_u8(a,uint32(dz+d+76))=uint8(eg)
*_i32(a,uint32(l1))=15
at=dx
au=dy
c:eh= *_i32(a,uint32(d)+52)
dA=at
dB=au
dC=eh&-268435456|16777216
M: *_i32(a,uint32(l0)+24)=dA
*_i32(a,uint32(l0)+16)=dB
*_i32(a,uint32(l0)+8)=B
*_i32(a,uint32(d)+52)=dC
return
v:bC=0
goto w
b: *_i32(a,uint32(l1))=15
l=Z
g=aa
Q=ab
B=ac
C=ad
D=ae
v=af
R=ag
goto a
n:bz=16777216
bA=0
if uint32(w)<=uint32(as){l=aK
g=ar
Q=bA
B=as
C=aL
D=o
v=p
R=bz
goto a
}
if uint32(ar)<uint32(f){l=aK
g=ar
Q=bA
B=as
C=aL
D=o
v=p
R=bz
goto a
}
Z=aK
aa=ar
ab=bA
ac=as
ad=aL
ae=o
af=p
ag=bz
goto b
o:aK=dm
ar=dn
as=do
aL=dp
goto n
N:dm=dj
dn=dk
do=V+2
dp=dl
goto o
p:goto N
x:bD=w-t
bE=bD>>1
bF=f-h
if bE<bF{goto O
}
aO=bF
P:if aO<=0{dm=r
dn=h
do=t
dp=S
goto o
}
i=r
U=h
aP=aO
aQ=bD-2
V=t
j=S
Q:W=U+1
aw=int32(*_u16(a,uint32(V)))
if aw==38{goto q
}
if 94<uint32((aw-32)&65535){goto q
}
*_u8(a,uint32(U))=uint8(aw)
if i!=0{goto R
}
aV=j
aW=0
S:if aP<2{goto T
}
bM=aW
bN=W
bO=aP-1
bP=aV
U:bQ=2
i=bM
U=bN
aP=bO
aQ=aQ-bQ
V=V+bQ
j=bP
goto Q
O:aO=bE
goto P
R: *_i32(a,uint32(i))=j
aV=j+1
aW=i+4
goto S
q:bG=38
*_u8(a,uint32(U))=uint8(bG)
if aw==bG{goto V
}
if i!=0{goto W
}
bL=0
X:r=bL
h=W
aN=1
s=j
av=W
t=V
S=j
o=0
goto k
V:if uint32(W)<uint32(f){goto Y
}
if i!=0{goto Z
}
bJ=j
bK=0
aa:dH=45
*_u8(a,uint32(d)+76)=uint8(dH)
dI=1
*_u8(a,uint32(d)+63)=uint8(dI)
*_i32(a,uint32(l1))=15
aK=bK
ar=W
as=V+2
aL=bJ
goto n
Y:dG=45
*_u8(a,uint32(U)+1)=uint8(dG)
if i!=0{goto ab
}
aR=j
aS=0
ac:bH=aQ>>1
aT=U+2
bI=f-aT
if bH<bI{goto ad
}
aU=bI
ae:if 0<aU{bM=aS
bN=aT
bO=aU
bP=aR
goto U
}
dj=aS
dk=aT
dl=aR
goto p
ab: *_i32(a,uint32(i)+4)=j
*_i32(a,uint32(i))=j
aR=j+1
aS=i+8
goto ac
ad:aU=bH
goto ae
Z: *_i32(a,uint32(i))=j
bJ=j+1
bK=i+4
goto aa
W: *_i32(a,uint32(i))=j
bL=i+4
goto X
T:dj=aW
dk=W
dl=aV
goto p
y:l=r
g=h
Q=1
B=t
C=s
D=o
v=p
R=n
goto a
e:r=by
h=bq
aN=0
s=br
av=bs
t=bt
S=bu
o=bv
p=bw
T=bx
goto k
af: *_i32(a,uint32(aI))=aJ-1
bq=dc
br=bl
bs=aq
bt=bm
bu=aJ
bv=bn
bw=bo
bx=bp
by=aI+4
goto e
ag:d7=45
*_u8(a,uint32(ap)+1)=uint8(d7)
bq=ap+2
br=P
bs=aG
bt=aD
bu=P
bv=aE
bw=aF
bx=bf
by=0
goto e
r:d5=1
*_u8(a,uint32(d)+63)=uint8(d5)
d6=45
*_u8(a,uint32(d)+76)=uint8(d6)
Z=dd
aa=de
ab=0
ac=df
ad=dg
ae=dh
af=di
ag=16777216
goto b
ah:if uint32(aG)<uint32(f){goto ag
}
dd=0
de=aG
df=aD
dg=P
dh=aE
di=aF
goto r
s:d4=45
*_u8(a,uint32(aq))=uint8(d4)
dc=aq+1
if aI!=0{goto af
}
bq=dc
br=bl
bs=aq
bt=bm
bu=aJ
bv=bn
bw=bo
bx=bp
by=0
goto e
t:if uint32(f)<=uint32(aH){dd=bg
de=aH
df=bh
dg=bi
dh=bj
di=bk
goto r
}
aI=bg
bl=da
aq=aH
bm=bh
aJ=bi
bn=bj
bo=bk
bp=db
goto s
u: *_u8(a,uint32(ap))=uint8(c9)
aG=ap+1
if aC==0{goto ah
}
*_i32(a,uint32(aC))=P-1
bg=aC+4
da=P
aH=aG
bh=aD
bi=P
bj=aE
bk=aF
db=bf
goto t
f:d3=int32(*_u8(a,uint32(aB&255)+uint32(_consts[188])))
aC=a9
ap=ba
aD=bb
P=bc
aE=bd
aF=aB
bf=be
c9=d3
goto u
B:if o&255==0{goto ai
}
if 62<uint32(p&255){aC=r
ap=h
aD=q
P=s
aE=o
aF=p
bf=T
c9=44
goto u
}
a9=r
ba=h
bb=q
bc=s
bd=o
aB=p
be=T
goto f
g:E=r
aj=h
ak=aY
al=s
a4=aZ
F=bR
a5=a0
a6=a1
H=a2
I=p
a7=a3
b=E
k=aj
x=ak
c=al
am=a4
e=F
G=a5
y=a6
ax=H
an=I
u=a7
h:switch ax{case 0:goto aj
case 1:goto ak
default:}
ao=44
cv=(an|int32(uint32(e&61440)>>12))&255
if uint32(cv)<=62{goto al
}
cw=ao
am: *_u8(a,uint32(k))=uint8(cw)
cx=k+1
if uint32(cx)<uint32(f){goto an
}
if b==0{goto ao
}
*_i32(a,uint32(b))=c
cL=b+4
cM=c+1
ap:cN=63
cO=int32(uint32(e)>>6)&cN
if cO!=cN{goto aq
}
cP=44
ar: *_u8(a,uint32(d)+76)=uint8(cP)
cQ=63
cR=e&cQ
if cR!=cQ{goto as
}
cS=ao
at: *_u8(a,uint32(d)+77)=uint8(cS)
d2=2
*_u8(a,uint32(d)+63)=uint8(d2)
*_i32(a,uint32(l1))=15
J=cL
z=cx
K=cM
i:if uint32(G)<uint32(w){goto au
}
cV=0
l=J
g=z
Q=1
B=G
C=K
D=cV
v=cV
R=n
goto a
A:Z=r
aa=h
ab=1
ac=q
ad=s
ae=o
af=p
ag=n
goto b
E:bS=2
aY=q
aZ=av
a0=q+bS
a1=S
a2=bS
a3=T
goto g
D:aY=q
aZ=av
a0=t
a1=S
a2=1
a3=q+2
goto g
C:aY=q+2
aZ=h
a0=t
a1=s
a2=0
a3=T
goto g
av:E=L
aj=A
ak=u
al=N
F=cW
a5=u+a8
H=a8
I=az
b=E
k=aj
x=ak
c=al
e=F
G=a5
ax=H
an=I
goto h
aw:E=X
aj=O
al=Y
F=c0
H=cZ
I=aA
a7=cY
b=E
k=aj
c=al
e=F
ax=H
an=I
u=a7
goto h
ax:E=J
ak=G+2
a4=z
F=cU
a6=K
H=ay
I=ay
b=E
x=ak
am=a4
e=F
y=a6
ax=H
an=I
goto h
j:aA=e<<2&60
if uint32(x)<uint32(w){goto ay
}
c1=1
c2=X
c3=x
c4=O
c5=c1
c6=Y
c7=c1
c8=aA
goto F
az: *_i32(a,uint32(b)+4)=y
*_i32(a,uint32(b))=y
X=b+8
O=b0
Y=y+1
goto j
d:az=e<<4&48
if uint32(u)<uint32(w){goto aA
}
l=L
g=A
Q=1
B=u
C=N
D=2
v=az
R=n
goto a
aB: *_i32(a,uint32(b)+8)=c
*_i32(a,uint32(b)+4)=c
*_i32(a,uint32(b))=c
L=b+12
A=cg
N=c+1
goto d
ak:b6=(an|int32(uint32(e&49152)>>14))&255
if uint32(b6)<=62{goto aC
}
b7=44
aD: *_u8(a,uint32(k))=uint8(b7)
b8=k+1
if uint32(b8)<uint32(f){goto aE
}
if b!=0{goto aF
}
cm=c
cn=0
aG:co=44
cp=63
cq=int32(uint32(e)>>8)&cp
if cq!=cp{goto aH
}
cr=co
aI: *_u8(a,uint32(d)+76)=uint8(cr)
cs=63
ct=int32(uint32(e)>>2)&cs
if ct!=cs{goto aJ
}
cu=co
aK: *_u8(a,uint32(d)+77)=uint8(cu)
dU=2
*_u8(a,uint32(d)+63)=uint8(dU)
*_i32(a,uint32(l1))=15
L=cn
A=b8
N=cm
goto d
aj:bT=63
bU=int32(uint32(e)>>10)&bT
if bU!=bT{goto aL
}
bV=44
aM: *_u8(a,uint32(am))=uint8(bV)
bW=am+1
if uint32(bW)<uint32(f){goto aN
}
if b==0{goto aO
}
*_i32(a,uint32(b))=y
b1=b+4
b2=y+1
aP:b3=63
b4=int32(uint32(e)>>4)&b3
if b4!=b3{goto aQ
}
b5=44
aR: *_u8(a,uint32(d)+76)=uint8(b5)
dM=1
*_u8(a,uint32(d)+63)=uint8(dM)
*_i32(a,uint32(l1))=15
X=b1
O=bW
Y=b2
goto j
aL:dJ=int32(*_u8(a,uint32(bU)+uint32(_consts[188])))
bV=dJ
goto aM
aN:bX=63
bY=int32(uint32(e)>>4)&bX
if bY!=bX{goto aS
}
bZ=44
aT: *_u8(a,uint32(am)+1)=uint8(bZ)
b0=am+2
if b!=0{goto az
}
X=0
O=b0
Y=y
goto j
aS:dK=int32(*_u8(a,uint32(bY)+uint32(_consts[188])))
bZ=dK
goto aT
aO:b1=0
b2=y
goto aP
aQ:dL=int32(*_u8(a,uint32(b4)+uint32(_consts[188])))
b5=dL
goto aR
aC:dN=int32(*_u8(a,uint32(b6)+uint32(_consts[188])))
b7=dN
goto aD
aE:b9=63
ca=int32(uint32(e)>>8)&b9
if ca!=b9{goto aU
}
cb=44
aV: *_u8(a,uint32(k)+1)=uint8(cb)
cc=k+2
if uint32(cc)<uint32(f){goto aW
}
if b!=0{goto aX
}
ch=c
ci=0
aY:cj=63
ck=int32(uint32(e)>>2)&cj
if ck!=cj{goto aZ
}
cl=44
a0: *_u8(a,uint32(d)+76)=uint8(cl)
dR=1
*_u8(a,uint32(d)+63)=uint8(dR)
*_i32(a,uint32(l1))=15
L=ci
A=cc
N=ch
goto d
aU:dO=int32(*_u8(a,uint32(ca)+uint32(_consts[188])))
cb=dO
goto aV
aW:cd=63
ce=int32(uint32(e)>>2)&cd
if ce!=cd{goto a1
}
cf=44
a2: *_u8(a,uint32(k)+2)=uint8(cf)
cg=k+3
if b!=0{goto aB
}
L=0
A=cg
N=c
goto d
a1:dP=int32(*_u8(a,uint32(ce)+uint32(_consts[188])))
cf=dP
goto a2
aX: *_i32(a,uint32(b)+4)=c
*_i32(a,uint32(b))=c
ch=c+1
ci=b+8
goto aY
aZ:dQ=int32(*_u8(a,uint32(ck)+uint32(_consts[188])))
cl=dQ
goto a0
aF: *_i32(a,uint32(b))=c
cm=c+1
cn=b+4
goto aG
aH:dS=int32(*_u8(a,uint32(cq)+uint32(_consts[188])))
cr=dS
goto aI
aJ:dT=int32(*_u8(a,uint32(ct)+uint32(_consts[188])))
cu=dT
goto aK
al:dV=int32(*_u8(a,uint32(cv)+uint32(_consts[188])))
cw=dV
goto am
a3: *_i32(a,uint32(b)+8)=c
*_i32(a,uint32(b)+4)=c
*_i32(a,uint32(b))=c
J=b+12
z=cF
K=c+1
goto i
an:cy=63
cz=int32(uint32(e)>>6)&cy
if cz!=cy{goto a4
}
cA=ao
a5: *_u8(a,uint32(k)+1)=uint8(cA)
cB=k+2
if uint32(cB)<uint32(f){goto a6
}
if b==0{goto a7
}
*_i32(a,uint32(b)+4)=c
*_i32(a,uint32(b))=c
cG=b+8
cH=c+1
a8:cI=63
cJ=e&cI
if cJ!=cI{goto a9
}
cK=ao
ba: *_u8(a,uint32(d)+76)=uint8(cK)
dZ=1
*_u8(a,uint32(d)+63)=uint8(dZ)
*_i32(a,uint32(l1))=15
J=cG
z=cB
K=cH
goto i
a4:dW=int32(*_u8(a,uint32(cz)+uint32(_consts[188])))
cA=dW
goto a5
a6:cC=63
cD=e&cC
if cD!=cC{goto bb
}
cE=ao
bc: *_u8(a,uint32(k)+2)=uint8(cE)
cF=k+3
if b!=0{goto a3
}
J=0
z=cF
K=c
goto i
bb:dX=int32(*_u8(a,uint32(cD)+uint32(_consts[188])))
cE=dX
goto bc
a7:cG=0
cH=c
goto a8
a9:dY=int32(*_u8(a,uint32(cJ)+uint32(_consts[188])))
cK=dY
goto ba
ao:cL=0
cM=c
goto ap
aq:d0=int32(*_u8(a,uint32(cO)+uint32(_consts[188])))
cP=d0
goto ar
as:d1=int32(*_u8(a,uint32(cR)+uint32(_consts[188])))
cS=d1
goto at
au:if uint32(f)<=uint32(z){goto bd
}
ay=0
cU=int32(*_u16(a,uint32(G)))
if uint32((cU-32)&65535)<95{bg=J
da=c
aH=z
bh=G
bi=K
bj=ay
bk=ay
db=u
goto t
}
goto ax
bd:cT=0
Z=J
aa=z
ab=1
ac=G
ad=K
ae=cT
af=cT
ag=n
goto b
aA:if uint32(f)<=uint32(A){goto be
}
a8=2
cW=int32(*_u16(a,uint32(u)))
if uint32((cW-32)&65535)<95{a9=L
ba=A
bb=u
bc=N
bd=a8
aB=az
be=u
goto f
}
goto av
be:Z=L
aa=A
ab=1
ac=u
ad=N
ae=2
af=az
ag=n
goto b
ay:if uint32(f)<=uint32(O){goto bf
}
cY=x+2
cZ=1
c0=int32(*_u16(a,uint32(x)))
if uint32((c0-32)&65535)<95{a9=X
ba=O
bb=x
bc=Y
bd=cZ
aB=aA
be=cY
goto f
}
goto aw
bf:cX=1
Z=X
aa=O
ab=cX
ac=x
ad=Y
ae=cX
af=aA
ag=n
goto b
ai:aI=r
bl=s
aq=h
bm=q
aJ=s
bn=0
bo=p
bp=T
goto s
l:ee= *_i32(a,uint32(d)+52)
dA=l
dB=g
dC=ee&-268435456|(R|v&255|base.I32_extend8_s(D)<<16)
goto M
G:at=l
au=g
goto c
K:ed=45
*_u8(a,uint32(ai))=uint8(ed)
dw=ai+1
if ah==0{goto bg
}
*_i32(a,uint32(ah))=C-1
at=ah+4
au=dw
goto c
bh:dv=0
if uint32(f)<=uint32(bB){dx=dv
dy=bB
goto L
}
ec=45
*_u8(a,uint32(g)+1)=uint8(ec)
at=dv
au=g+2
goto c
H:dq=v&255
if uint32(dq)<=62{goto bi
}
dr=44
bj: *_u8(a,uint32(g))=uint8(dr)
bB=g+1
if l==0{goto bh
}
*_i32(a,uint32(l))=C-1
ah=l+4
ai=bB
goto m
bi:d9=int32(*_u8(a,uint32(dq)+uint32(_consts[188])))
dr=d9
goto bj
I:ea=int32(*_u8(a,uint32(ds)+uint32(_consts[188])))
dt=ea
goto J
bg:at=0
au=dw
goto c
}
func Fn36171(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var aJ,b,D,i,d,aK,aL,o,aM,G,aN,aO,aP,aQ,H,ab int32
var aR,aS,ac,ad,I,J,ae,aT,w,af,aU,p,aV,aW,aX,aY int32
var f,aZ,a0,a1,K,a2,a3,a4,a5,e,a6,a7,a8,a9,ba,bb int32
var bc,bd,be,q,bf,bg,bh,bi,bj,bk,bl,bm,bn,bo,bp,bq int32
var br,bs,bt,ag,bu,L,x,bv,ah,bw,bx,by,bz,bA,bB,bC int32
var ai,bD,bE,bF,aj,ak,bG,N,y,bH,al,bI,bJ,bK,bL,r int32
var j,bM,bN,bO,am,bP,bQ,bR,bS,bT,bU,O,bV,s,l,z int32
var P,Q,bW,k,bX,bY,bZ,b0,A,t,b1,E,b2,b3,b4,b5 int32
var F,R,S,B,b6,b7,b8,b9,ca,cb,an,ao,T,U,ap,cc int32
var aq,ar,as,n,cd,at,ce,cf,cg,au,ch,ci,cj,av,ck,aw int32
var cl,ax,ay,cm,V,cn,co,az,cp,cq,cr,cs,ct,cu,cv,cw int32
var cx,C,cy,W,cz,cA,cB,cC,aA,X,u,Y,aB,cD,cE,cF int32
var aC,cG,aD,cH,cI,cJ,cK,aE,Z,cL,cM,cN,aF,cO,cP,v int32
var cQ,cR,cS,aG,cT,cU,cV,cW,cX,cY,cZ,c0,c1,c2,c3,c4 int32
var c5,aa,aH,c6,c7,c8,aI,c,c9,da,g,h int32
aJ=m.G0
b=aJ-16
m.G0=b
D= *_i32(a,uint32(l1))
*_i32(a,uint32(b)+4)=D
i= *_i32(a,uint32(l3)+12)
d= *_i32(a,uint32(l3)+8)
aK= *_i32(a,uint32(l0)+4)
if aK!=0{goto v
}
w=D
w:if uint32(l2)<=uint32(w){goto x
}
aU= *_i32(a,uint32(d)+20)
p=m.T0[aU].(func(*base.Module,int32,int32)int32)(m,w,l2)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
aW= *_i32(a,uint32(d))
aX=m.T0[aW].(func(*base.Module,int32)int32)(m,w)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
*_i32(a,uint32(l0)+20)=p
*_i32(a,uint32(l0))=2
*_i64(a,uint32(l0)+8)=0
f=aX+w
*_i32(a,uint32(b)+4)=f
if p!=45{goto y
}
*_i32(a,uint32(l0))=25
c=b
b:c9= *_i32(a,uint32(c)+4)
*_i32(a,uint32(l1))=c9
da= *_i32(a,uint32(l0))
g=da
h=c
c:m.G0=h+16
return g
v:aL= *_i32(a,uint32(l0)+12)
o=D
z:if uint32(l2)<=uint32(o){goto i
}
aM= *_i32(a,uint32(d)+20)
G=m.T0[aM].(func(*base.Module,int32,int32)int32)(m,o,l2)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO= *_i32(a,uint32(d))
aP=m.T0[aO].(func(*base.Module,int32)int32)(m,o)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
H=aP+o
switch G-32{case 0:goto j
case 1,2,3,4,5,6,7,8,9,10,11,12:goto i
case 13:goto A
default:}
if G==10{goto j
}
if G==125{goto B
}
i: *_i32(a,uint32(b)+12)=o
ab=Fn36149(m,b+12,l2,d,b+8,aL)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if ab!=0{J=ab
ae=D
goto C
}
aS= *_i32(a,uint32(b)+12)
ad=0
I=aS
D: *_i32(a,uint32(b)+4)=I
J=ad
ae=I
C:switch J{case 0:goto E
case 1:goto F
case 2:goto G
default:g=J
h=b
goto c
}
k:ad=ac
I=H
goto D
A:ac=2
goto k
B:ac=1
goto k
H:g= -400
h=b
goto c
j:if uint32(H)<uint32(l2){o=H
goto z
}
goto H
a:return 0
F: *_i32(a,uint32(l0)+4)=0
w=ae
goto w
E: *_i32(a,uint32(l0))=4
aT= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l0)+20)=aT
c=b
goto b
G: *_i32(a,uint32(l0))=25
c=b
goto b
x:af=0
*_i32(a,uint32(l0))=af
g=af
h=b
goto c
I:aZ= *_i32(a,uint32(i)+16)
if aZ==p{goto J
}
if p!=38{goto K
}
cZ=int32(*_u8(a,uint32(i)+4))
if cZ&64==0{c=b
goto b
}
if uint32(l2)<=uint32(f){c=b
goto b
}
c0= *_i32(a,uint32(d)+20)
c1=m.T0[c0].(func(*base.Module,int32,int32)int32)(m,f,l2)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
if c1!=38{c=b
goto b
}
c3= *_i32(a,uint32(d))
c4=m.T0[c3].(func(*base.Module,int32)int32)(m,f)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
*_i32(a,uint32(l0))=27
*_i32(a,uint32(b)+4)=c4+f
c=b
goto b
y:if p!=93{goto I
}
*_i32(a,uint32(l0))=24
c=b
goto b
l:aH=Fn36152(m,b+4,l2,aa,aa,d,b+8)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
if aH<0{g=aH
h=b
goto c
}
*_i32(a,uint32(l0)+12)=16
*_i32(a,uint32(l0))=4
c7= *_i32(a,uint32(b)+8)
c8= *_i32(a,uint32(b)+4)
if c8!=e{goto L
}
aI=0
M: *_i32(a,uint32(l0)+20)=aI
c=b
goto b
J:a0=int32(*_u8(a,uint32(i)+10))
if a0&32==0{c=b
goto b
}
if uint32(l2)<=uint32(f){goto N
}
a1= *_i32(a,uint32(d)+20)
K=m.T0[a1].(func(*base.Module,int32,int32)int32)(m,f,l2)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
a3= *_i32(a,uint32(d))
a4=m.T0[a3].(func(*base.Module,int32)int32)(m,f)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
*_i32(a,uint32(l0)+20)=K
*_i32(a,uint32(l0)+8)=1
e=f+a4
*_i32(a,uint32(b)+4)=e
switch K-48{case 0,1,2,3,4,5,6,7:goto O
default:case 20:goto P
case 24:goto Q
case 32,64:goto R
case 35:goto S
case 37:goto T
case 39:goto U
case 52:goto V
case 56:goto W
case 63:goto X
case 67:goto Y
case 69:goto Z
case 71:goto aa
case 72:goto ab
}
*_i32(a,uint32(b)+4)=f
ay=Fn36154(m,b+4,l2,l3,b+12)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
if ay!=0{g=ay
h=b
goto c
}
V= *_i32(a,uint32(b)+12)
cn= *_i32(a,uint32(l3)+8)
co= *_i32(a,uint32(cn)+24)
az=m.T0[co].(func(*base.Module,int32)int32)(m,V)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
if az<0{g=az
h=b
goto c
}
cq= *_i32(a,uint32(l0)+20)
if cq==V{c=b
goto b
}
*_i32(a,uint32(l0))=4
*_i32(a,uint32(l0)+20)=V
c=b
goto b
N:g= -104
h=b
goto c
O:cj=int32(*_u8(a,uint32(i)+3))
if cj&16==0{c=b
goto b
}
*_i32(a,uint32(b)+4)=f
av=Fn36151(m,b+4,l2,3,d,b+8)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
if av<0{g=av
h=b
goto c
}
aw= *_i32(a,uint32(b)+8)
if 255<uint32(aw){goto ac
}
*_i32(a,uint32(l0)+12)=8
*_i32(a,uint32(l0))=1
cl= *_i32(a,uint32(b)+4)
if cl!=f{goto ad
}
ax=0
ae: *_u8(a,uint32(l0)+20)=uint8(ax)
c=b
goto b
T:if uint32(l2)<=uint32(e){c=b
goto b
}
ci=int32(*_u8(a,uint32(i)+9))
if ci&16==0{c=b
goto b
}
aa=8
goto l
Z:if uint32(l2)<=uint32(e){c=b
goto b
}
ch=int32(*_u8(a,uint32(i)+5))
if ch&64==0{c=b
goto b
}
aa=4
goto l
m:if ai&536870912==0{c=b
goto b
}
at=Fn36152(m,b+4,l2,0,2,d,b+8)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
if at<0{g=at
h=b
goto c
}
*_i32(a,uint32(l0)+12)=16
*_i32(a,uint32(l0))=1
cf=int32(*_u8(a,uint32(b)+8))
cg= *_i32(a,uint32(b)+4)
if cg!=e{goto af
}
au=0
ag: *_u8(a,uint32(l0)+20)=uint8(au)
c=b
goto b
e: *_i32(a,uint32(l0)+12)=r
bM= *_i32(a,uint32(d))
bN=m.T0[bM].(func(*base.Module,int32)int32)(m,e)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
if uint32(bN+e)<uint32(j){goto ah
}
*_i32(a,uint32(b)+4)=e
c=b
goto b
ab:if uint32(l2)<=uint32(e){c=b
goto b
}
bA= *_i32(a,uint32(d)+20)
bB=m.T0[bA].(func(*base.Module,int32,int32)int32)(m,e,l2)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
ai= *_i32(a,uint32(i))
if bB!=123{goto m
}
if ai&1073741824==0{goto m
}
bD= *_i32(a,uint32(d))
bE=m.T0[bD].(func(*base.Module,int32)int32)(m,e)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
*_i32(a,uint32(b)+4)=bE+e
aj=8
ak=Fn36152(m,b+4,l2,0,aj,d,b+aj)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
if ak<0{g=ak
h=b
goto c
}
N=16
y= *_i32(a,uint32(b)+4)
if uint32(l2)<=uint32(y){r=N
j=y
goto e
}
bH= *_i32(a,uint32(d)+20)
al=m.T0[bH].(func(*base.Module,int32,int32)int32)(m,y,l2)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
if 127<uint32(al){r=N
j=y
goto e
}
bJ= *_i32(a,uint32(d)+48)
bK=m.T0[bJ].(func(*base.Module,int32,int32)int32)(m,al,11)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
if bK==0{r=N
j=y
goto e
}
g= -212
h=b
goto c
X:if uint32(l2)<=uint32(e){c=b
goto b
}
bn= *_i32(a,uint32(d)+20)
bo=m.T0[bn].(func(*base.Module,int32,int32)int32)(m,e,l2)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
if bo!=123{c=b
goto b
}
bq= *_i32(a,uint32(i))
if 0<=bq{c=b
goto b
}
br= *_i32(a,uint32(d))
bs=m.T0[br].(func(*base.Module,int32)int32)(m,e)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
*_i32(a,uint32(b)+4)=bs+e
ag=Fn36151(m,b+4,l2,11,d,b+8)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
if ag<0{g=ag
h=b
goto c
}
L=8
x= *_i32(a,uint32(b)+4)
if uint32(l2)<=uint32(x){r=L
j=x
goto e
}
bv= *_i32(a,uint32(d)+20)
ah=m.T0[bv].(func(*base.Module,int32,int32)int32)(m,x,l2)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
if 127<uint32(ah){r=L
j=x
goto e
}
bx= *_i32(a,uint32(d)+48)
by=m.T0[bx].(func(*base.Module,int32,int32)int32)(m,ah,4)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
if by==0{r=L
j=x
goto e
}
g= -212
h=b
goto c
R:if uint32(l2)<=uint32(e){c=b
goto b
}
a8= *_i32(a,uint32(d)+20)
a9=m.T0[a8].(func(*base.Module,int32,int32)int32)(m,e,l2)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if a9!=123{c=b
goto b
}
bb=int32(*_u8(a,uint32(i)+6))
if bb&1==0{c=b
goto b
}
bc= *_i32(a,uint32(d))
bd=m.T0[bc].(func(*base.Module,int32)int32)(m,e)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
*_i32(a,uint32(l0)+24)=base.B2i32(K==80)
*_i32(a,uint32(l0))=18
q=bd+e
*_i32(a,uint32(b)+4)=q
if uint32(l2)<=uint32(q){c=b
goto b
}
bf=int32(*_u8(a,uint32(i)+6))
if bf&2==0{c=b
goto b
}
bg= *_i32(a,uint32(d)+20)
bh=m.T0[bg].(func(*base.Module,int32,int32)int32)(m,q,l2)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
bj= *_i32(a,uint32(d))
bk=m.T0[bj].(func(*base.Module,int32)int32)(m,q)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
*_i32(a,uint32(b)+4)=bk+q
if bh==94{goto ai
}
*_i32(a,uint32(b)+4)=q
c=b
goto b
Q:a7=int32(*_u8(a,uint32(i)+6))
if a7&8==0{c=b
goto b
}
*_i64(a,uint32(l0)+20)=4294967307
*_i32(a,uint32(l0))=6
c=b
goto b
W:a6=int32(*_u8(a,uint32(i)+6))
if a6&8==0{c=b
goto b
}
*_i64(a,uint32(l0)+20)=11
*_i32(a,uint32(l0))=6
c=b
goto b
S: *_i64(a,uint32(l0)+20)=4294967305
*_i32(a,uint32(l0))=6
c=b
goto b
Y: *_i64(a,uint32(l0)+20)=9
*_i32(a,uint32(l0))=6
c=b
goto b
P: *_i64(a,uint32(l0)+20)=4294967300
*_i32(a,uint32(l0))=6
c=b
goto b
V: *_i64(a,uint32(l0)+20)=4
*_i32(a,uint32(l0))=6
c=b
goto b
U: *_i64(a,uint32(l0)+20)=4294967308
*_i32(a,uint32(l0))=6
c=b
goto b
aa: *_i64(a,uint32(l0)+20)=12
*_i32(a,uint32(l0))=6
c=b
goto b
ai:bm= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=base.B2i32(bm==0)
c=b
goto b
ah:am= -400
if uint32(l2)<=uint32(j){g=am
h=b
goto c
}
bP= *_i32(a,uint32(d)+20)
bQ=m.T0[bP].(func(*base.Module,int32,int32)int32)(m,j,l2)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
if bQ==125{goto aj
}
O= *_i32(a,uint32(l0)+12)
bV=m.G0
s=bV-16
m.G0=s
if uint32(l2)<=uint32(j){goto d
}
l=j
z=base.B2i32(l4!=1)
P=0
Q=0
n:bW= *_i32(a,uint32(d)+20)
k=m.T0[bW].(func(*base.Module,int32,int32)int32)(m,l,l2)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
bY= *_i32(a,uint32(d))
bZ=m.T0[bY].(func(*base.Module,int32)int32)(m,l)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
A=bZ+l
switch k-32{case 0:goto o
case 1,2,3,4,5,6,7,8,9,10,11,12:goto p
case 13:U=A
goto q
default:}
if k==10{goto o
}
if k!=125{goto p
}
ak:if z==2{goto al
}
as=P
am:n=as
g:m.G0=s+16
if n<0{goto an
}
if n==0{g=am
h=b
goto c
}
*_i32(a,uint32(l0)+4)=1
ao: *_i32(a,uint32(l0))=4
cd= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l0)+20)=cd
c=b
goto b
aj:bS= *_i32(a,uint32(d))
bT=m.T0[bS].(func(*base.Module,int32)int32)(m,j)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
*_i32(a,uint32(b)+4)=bT+j
goto ao
d:n= -400
goto g
ap:if T==125{goto ak
}
*_i32(a,uint32(s)+12)=ao
ap=Fn36149(m,s+12,l2,d,s+8,O)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
if ap!=0{n=ap
goto g
}
aq=1
ar= *_i32(a,uint32(s)+12)
if uint32(ar)<uint32(l2){l=ar
z=base.B2i32(z!=2)
P=P+aq
Q=aq
goto n
}
goto d
q:if z!=1{goto d
}
if uint32(U)<uint32(l2){l=U
z=2
Q=0
goto n
}
goto d
r:if T!=45{goto ap
}
U=an
goto q
p:if Q==0{an=A
ao=l
T=k
goto r
}
if O==16{goto aq
}
if O!=8{goto d
}
if 127<uint32(k){goto d
}
b9= *_i32(a,uint32(d)+48)
ca=m.T0[b9].(func(*base.Module,int32,int32)int32)(m,k,4)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
if ca==0{goto d
}
if 56<=uint32(k){goto d
}
n= -212
goto g
o:if uint32(l2)<=uint32(A){R=A
S=l
B=k
goto s
}
t=A
ar:b1= *_i32(a,uint32(d)+20)
E=m.T0[b1].(func(*base.Module,int32,int32)int32)(m,t,l2)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
b3= *_i32(a,uint32(d))
b4=m.T0[b3].(func(*base.Module,int32)int32)(m,t)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
F=b4+t
if base.B2i32(E!=32)&base.B2i32(E!=10)!=0{R=F
S=t
B=E
goto s
}
if uint32(F)<uint32(l2){t=F
goto ar
}
R=F
S=t
B=E
s:if B==10{goto d
}
if B==32{goto d
}
an=R
ao=S
T=B
goto r
aq:if 127<uint32(k){goto d
}
b6= *_i32(a,uint32(d)+48)
b7=m.T0[b6].(func(*base.Module,int32,int32)int32)(m,k,11)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
if b7==0{goto d
}
n= -212
goto g
al:as= -400
goto am
an:g=n
h=b
goto c
af:au=cf
goto ag
ac:g= -200
h=b
goto c
ad:ax=aw
goto ae
K:if p!=91{c=b
goto b
}
cr=int32(*_u8(a,uint32(i)+3))
if cr&1==0{goto h
}
if uint32(l2)<=uint32(f){goto h
}
cs= *_i32(a,uint32(d)+20)
ct=m.T0[cs].(func(*base.Module,int32,int32)int32)(m,f,l2)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
if ct!=58{goto h
}
*_i32(a,uint32(l0)+16)=f
cv= *_i32(a,uint32(d))
cw=m.T0[cv].(func(*base.Module,int32)int32)(m,f)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
C=cw+f
*_i32(a,uint32(b)+4)=C
if uint32(l2)<=uint32(C){goto f
}
cy= *_i32(a,uint32(d)+20)
W=m.T0[cy].(func(*base.Module,int32,int32)int32)(m,C,l2)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
cA= *_i32(a,uint32(d))
cB=m.T0[cA].(func(*base.Module,int32)int32)(m,C)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
aA=cB+C
if W!=58{goto as
}
Z=aA
at:if uint32(l2)<=uint32(Z){goto f
}
cL= *_i32(a,uint32(d)+20)
cM=m.T0[cL].(func(*base.Module,int32,int32)int32)(m,Z,l2)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
aF=base.B2i32(cM==93)&base.B2i32(W!=58)
au:if aF!=0{goto av
}
*_i32(a,uint32(b)+4)=f
h:cO=int32(*_u8(a,uint32(i)+4))
if cO&64!=0{goto aw
}
cP=m.G0
v=cP-272
m.G0=v
cQ= *(*int32)(unsafe.Add(a,_consts[189]))
if cQ==23153{goto t
}
cR= *_i32(a,uint32(l3)+12)
cS= *_i32(a,uint32(cR)+8)
aG=18874368
if cS&aG!=aG{goto t
}
cT= *_i32(a,uint32(l3)+32)
cU= *_i32(a,uint32(l3)+28)
cV= *_i32(a,uint32(l3)+8)
*_i32(a,uint32(v))=9165946
Fn36267(m,v+16,cV,cU,cT,8925565,v)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
cX= *(*int32)(unsafe.Add(a,_consts[189]))
m.T0[cX].(func(*base.Module,int32))(m,v+16)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
t:m.G0=v+272
c=b
goto b
f:aF=0
goto au
as:X=W
u=aA
Y=0
ax:aB=0
if base.B2i32(Y==aB)&base.B2i32(X==94)==aB{goto ay
}
if uint32(u)<uint32(l2){aC=1
goto u
}
goto f
az:Z=aE
goto at
u:cG= *_i32(a,uint32(d)+20)
aD=m.T0[cG].(func(*base.Module,int32,int32)int32)(m,u,l2)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
cI= *_i32(a,uint32(d))
cJ=m.T0[cI].(func(*base.Module,int32)int32)(m,u)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
aE=cJ+u
if aD!=58{X=aD
u=aE
Y=aC
goto ax
}
goto az
ay:cD= *_i32(a,uint32(d)+48)
cE=m.T0[cD].(func(*base.Module,int32,int32)int32)(m,X,1)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
if cE==0{goto f
}
if uint32(l2)<=uint32(u){goto f
}
aC=Y+1
goto u
av: *_i32(a,uint32(l0))=26
c=b
goto b
aw: *_i32(a,uint32(l0))=28
c=b
goto b
L:aI=c7
goto M
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
