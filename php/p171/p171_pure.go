//go:build !arm64 && !amd64

package p171
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p170"
"math"
"unsafe"
)
func Fn421(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var E,b,F,c,G,k,l,n,o,p,g,H,q,I,J,r int32
var K,s,t,h,u,i,L,j,N,O,v,P,w,x,y,Q int32
var R,S,T,U,V,W,X,Y,Z,d,z,A,aa,ab,ac,B int32
var C,ad,ae,af,ag,f,ah,ai,D,aj int32
var e int64
_=N
E=m.G0
b=E-176
m.G0=b
F= *(*int32)(unsafe.Add(a,_consts[0]))
if F!=0{goto d
}
c=Fn13849(m,b+116,l2,l3)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
k= *_i32(a,uint32(b)+116)
if c!=0{goto h
}
s=k
t=0
i:h= *(*int32)(unsafe.Add(a,_consts[1]))
if h!=0{goto j
}
j=c
k:N=Fn13743(m,27964144,j,0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
v= *(*int32)(unsafe.Add(a,_consts[1]))
P= *_i32(a,uint32(v)+16)
w=j
x=v
y=P
l:if c!=0{goto m
}
n:Q= *(*int32)(unsafe.Add(a,_consts[1]))
*_i32(a,uint32(Q)+16)=w
R= *_i32(a,uint32(b)+116)
Fn11415(m,R)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if t==0{goto d
}
T= *(*int32)(unsafe.Add(a,_consts[2]))
if T!=0{goto o
}
Z= *(*int32)(unsafe.Add(a,_consts[3]))
if Z!=0{goto b
}
d= *(*int32)(unsafe.Add(a,_consts[1]))
switch l0-1{case 0:goto p
case 1:goto q
default:}
*_i32(a,uint32(b))=d+20
Fn10898(m,0,2,8635152,b)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
b:f= *(*int32)(unsafe.Add(a,_consts[1]))
if f!=0{goto r
}
s: *(*int32)(unsafe.Add(a,_consts[4]))=0
d:m.G0=b+176
return
a:return
h:l=c-1
n=k+l
o=int32(*_u8(a,uint32(n)))
if o!=10{goto c
}
p=0
*_u8(a,uint32(n))=uint8(p)
if l==p{goto c
}
g=c-2
t:H= *_i32(a,uint32(b)+116)
q=H+g
I=int32(*_u8(a,uint32(q)))
if I!=10{goto c
}
J=0
*_u8(a,uint32(q))=uint8(J)
r=g-1
if r!= -1{g=r
goto t
}
c:K= *_i32(a,uint32(b)+116)
s=K
t=base.B2i32(o==10)
goto i
j:u= *_i32(a,uint32(h)+16)
i=u+c
L= *(*int32)(unsafe.Add(a,_consts[4]))
if uint32(i)<uint32(L){w=i
x=h
y=u
goto l
}
j=i
goto k
m:base.MemoryCopy(m,x+y+20,s,c)
goto n
o:U= *(*int32)(unsafe.Add(a,_consts[1]))
e=0
*_i64(a,uint32(b)+160)=e
*_i64(a,uint32(b)+136)=e
*_i64(a,uint32(b)+128)=e
*_i64(a,uint32(b)+120)=e
*_i32(a,uint32(b)+168)=0
*_i64(a,uint32(b)+152)=e
*_i64(a,uint32(b)+144)=e
*_i32(a,uint32(b)+160)=l5
*_i32(a,uint32(b)+140)=l4
*_i32(a,uint32(b)+132)=2
*_i32(a,uint32(b)+124)=1
V=Fn15578(m,U+20)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(b)+128)=V
X= *(*int32)(unsafe.Add(a,_consts[2]))
Fn13516(m,X,b+120)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto b
q:if l1==0{goto e
}
B= *_i32(a,uint32(l1)+36)
if B==0{goto e
}
C= *_i32(a,uint32(B)+4)
if C!=0{goto u
}
*_i32(a,uint32(b)+84)=l4
*_i32(a,uint32(b)+80)=d+20
Fn10898(m,0,8,9105570,b+80)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto b
p:if l1==0{goto f
}
z= *_i32(a,uint32(l1)+36)
if z==0{goto f
}
A= *_i32(a,uint32(z)+4)
if A!=0{goto v
}
*_i32(a,uint32(b)+36)=l4
*_i32(a,uint32(b)+32)=d+20
Fn10898(m,0,2,9105570,b+32)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto b
f: *_i32(a,uint32(b)+16)=d+20
Fn10898(m,0,2,8635152,b+16)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
v: *_i32(a,uint32(b)+56)=l4
*_i32(a,uint32(b)+52)=A
*_i32(a,uint32(b)+48)=d+20
Fn10898(m,0,2,9105593,b+48)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto b
e: *_i32(a,uint32(b)+64)=d+20
Fn10898(m,0,2,8635152,b- -64)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto b
u: *_i32(a,uint32(b)+104)=l4
*_i32(a,uint32(b)+100)=C
*_i32(a,uint32(b)+96)=d+20
Fn10898(m,0,8,9105593,b+96)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto b
r:ah=int32(*_u8(a,uint32(f)+4))
if ah&64!=0{goto g
}
ai= *_i32(a,uint32(f))
D=ai-1
*_i32(a,uint32(f))=D
if D!=0{goto g
}
Fn11415(m,f)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
g: *(*int32)(unsafe.Add(a,_consts[1]))=0
goto s
}
func Fn607(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var cf,cg,ch,d,ci,cj,ck,cl,b,cm,g,cn,co,aF,aG,aH int32
var Y,h,Z,s,aI,aa,aJ,aK,F,G,aL,aM,cp,aN,aO,aP int32
var aQ,cq,cr,aR,cs,ct,cu,t,cv,cw,aS,aT,aU,ab,i,ac int32
var u,aV,ad,aW,aX,H,I,aY,aZ,cx,a0,a1,cy,cz,cA,a2 int32
var a3,a4,ae,j,af,v,a5,ag,a6,a7,J,K,a8,a9,cB,ba int32
var bb,cC,cD,cE,bc,bd,be,ah,k,ai,w,bf,aj,bg,bh,L int32
var N,bi,bj,cF,bk,bl,bm,bn,cG,cH,bo,cI,cJ,cK,x,cL int32
var cM,bp,bq,br,ak,l,al,y,bs,am,bt,bu,O,P,bv,bw int32
var cN,bx,by,bz,bA,an,n,ao,z,bB,ap,bC,bD,Q,R,bE int32
var bF,cO,bG,bH,bI,bJ,aq,o,ar,A,bK,as,bL,bM,S,T int32
var bN,bO,cP,bP,bQ,bR,bS,at,p,au,B,bT,av,bU,bV,U int32
var V,bW,bX,cQ,bY,c,e,bZ,q,cR,cS,b0,cT,aw,cU,cV int32
var C,cW,W,ax,ay,az,b1,b2,cX,cY,cZ,b3,c0,aA,b4,b5 int32
var b6,b7,c1,aB,b8,c2,aC,c3,b9,c4,aD,c5,f,c6,c7,c8 int32
var c9,da,db,aE,ca,cb,D,dc,cc,dd,de,df,dg,r,dh,di int32
var dj,dk,dl,dm,X,E int32
var dn,do,dp,dq,dr,cd,ds,dt,ce int64
_,_=cz,cD
cf=m.G0
cg=m.G4
if cf-cg<65536{goto q
}
ch=m.G0
d=ch-32
m.G0=d
if l4!=0{goto r
}
ck=Fn11446(m)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
b=ck
s:base.MemoryFill(m,b,int32(0),int32(136))
cm=1
*_u8(a,uint32(b)+4)=uint8(cm)
*_i32(a,uint32(b))= -1
dn= *(*int64)(unsafe.Add(a,_consts[5]))
*_i64(a,uint32(b)+8)=dn
do= *_i64(a,uint32(l7))
*_i64(a,uint32(b)+40)=do
dp= *_i64(a,uint32(l7)+8)
*_i64(a,uint32(b)+48)=dp
g=Fn11205(m,10245136,b,l4,9510924)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
if g==0{goto t
}
aF=8785150
if l1==0{goto u
}
aG=int32(*_u8(a,uint32(l0)))
if aG==0{goto v
}
aH=1
Y=l0+aH
h=aF
Z=l1-aH
s=aG
w:aI=int32(*_u8(a,uint32(h)))
if s!=aI{F=h
G=s
goto f
}
if aI==0{F=h
G=s
goto f
}
if Z==0{F=h
G=s
goto f
}
aa=1
aJ=h+aa
aK=int32(*_u8(a,uint32(Y)))
if aK!=0{Y=Y+aa
h=aJ
Z=Z-aa
s=aK
goto w
}
F=aJ
G=0
f:aL=F
aM=G
x:cp=int32(*_u8(a,uint32(aL)))
aN=aM-cp
y:if aN==0{goto z
}
aS=9403070
if l1==0{goto A
}
aT=int32(*_u8(a,uint32(l0)))
if aT==0{goto B
}
aU=1
ab=l0+aU
i=aS
ac=l1-aU
u=aT
C:aV=int32(*_u8(a,uint32(i)))
if u!=aV{H=i
I=u
goto g
}
if aV==0{H=i
I=u
goto g
}
if ac==0{H=i
I=u
goto g
}
ad=1
aW=i+ad
aX=int32(*_u8(a,uint32(ab)))
if aX!=0{ab=ab+ad
i=aW
ac=ac-ad
u=aX
goto C
}
H=aW
I=0
g:aY=H
aZ=I
D:cx=int32(*_u8(a,uint32(aY)))
a0=aZ-cx
E:if a0==0{goto F
}
a2=9396740
if l1==0{goto G
}
a3=int32(*_u8(a,uint32(l0)))
if a3==0{goto H
}
a4=1
ae=l0+a4
j=a2
af=l1-a4
v=a3
I:a5=int32(*_u8(a,uint32(j)))
if v!=a5{J=j
K=v
goto h
}
if a5==0{J=j
K=v
goto h
}
if af==0{J=j
K=v
goto h
}
ag=1
a6=j+ag
a7=int32(*_u8(a,uint32(ae)))
if a7!=0{ae=ae+ag
j=a6
af=af-ag
v=a7
goto I
}
J=a6
K=0
h:a8=J
a9=K
J:cB=int32(*_u8(a,uint32(a8)))
ba=a9-cB
K:if ba==0{goto L
}
bc=8570539
if l1==0{goto M
}
bd=int32(*_u8(a,uint32(l0)))
if bd==0{goto N
}
be=1
ah=l0+be
k=bc
ai=l1-be
w=bd
O:bf=int32(*_u8(a,uint32(k)))
if w!=bf{L=k
N=w
goto i
}
if bf==0{L=k
N=w
goto i
}
if ai==0{L=k
N=w
goto i
}
aj=1
bg=k+aj
bh=int32(*_u8(a,uint32(ah)))
if bh!=0{ah=ah+aj
k=bg
ai=ai-aj
w=bh
goto O
}
L=bg
N=0
i:bi=L
bj=N
P:cF=int32(*_u8(a,uint32(bi)))
bk=bj-cF
Q:if bk==0{goto R
}
bp=9433088
if l1==0{goto S
}
bq=int32(*_u8(a,uint32(l0)))
if bq==0{goto T
}
br=1
ak=l0+br
l=bp
al=l1-br
y=bq
U:bs=int32(*_u8(a,uint32(l)))
if y!=bs{O=l
P=y
goto j
}
if bs==0{O=l
P=y
goto j
}
if al==0{O=l
P=y
goto j
}
am=1
bt=l+am
bu=int32(*_u8(a,uint32(ak)))
if bu!=0{ak=ak+am
l=bt
al=al-am
y=bu
goto U
}
O=bt
P=0
j:bv=O
bw=P
V:cN=int32(*_u8(a,uint32(bv)))
bx=bw-cN
W:if bx==0{goto X
}
by=9425250
if l1==0{goto Y
}
bz=int32(*_u8(a,uint32(l0)))
if bz==0{goto Z
}
bA=1
an=l0+bA
n=by
ao=l1-bA
z=bz
aa:bB=int32(*_u8(a,uint32(n)))
if z!=bB{Q=n
R=z
goto k
}
if bB==0{Q=n
R=z
goto k
}
if ao==0{Q=n
R=z
goto k
}
ap=1
bC=n+ap
bD=int32(*_u8(a,uint32(an)))
if bD!=0{an=an+ap
n=bC
ao=ao-ap
z=bD
goto aa
}
Q=bC
R=0
k:bE=Q
bF=R
ab:cO=int32(*_u8(a,uint32(bE)))
bG=bF-cO
ac:if bG==0{goto ad
}
bH=9412251
if l1==0{goto ae
}
bI=int32(*_u8(a,uint32(l0)))
if bI==0{goto af
}
bJ=1
aq=l0+bJ
o=bH
ar=l1-bJ
A=bI
ag:bK=int32(*_u8(a,uint32(o)))
if A!=bK{S=o
T=A
goto l
}
if bK==0{S=o
T=A
goto l
}
if ar==0{S=o
T=A
goto l
}
as=1
bL=o+as
bM=int32(*_u8(a,uint32(aq)))
if bM!=0{aq=aq+as
o=bL
ar=ar-as
A=bM
goto ag
}
S=bL
T=0
l:bN=S
bO=T
ah:cP=int32(*_u8(a,uint32(bN)))
bP=bO-cP
ai:if bP==0{goto aj
}
bQ=9402249
if l1==0{goto ak
}
bR=int32(*_u8(a,uint32(l0)))
if bR==0{goto al
}
bS=1
at=l0+bS
p=bQ
au=l1-bS
B=bR
am:bT=int32(*_u8(a,uint32(p)))
if B!=bT{U=p
V=B
goto m
}
if bT==0{U=p
V=B
goto m
}
if au==0{U=p
V=B
goto m
}
av=1
bU=p+av
bV=int32(*_u8(a,uint32(at)))
if bV!=0{at=at+av
p=bU
au=au-av
B=bV
goto am
}
U=bU
V=0
m:bW=U
bX=V
an:cQ=int32(*_u8(a,uint32(bW)))
bY=bX-cQ
ao:if bY!=0{goto ap
}
*_i32(a,uint32(b)+56)=1
c=65
b: *_i32(a,uint32(b)+72)=c
ap:e=0
if l2==e{X=e
goto n
}
bZ=8785150
q=0
if l8==q{C=q
goto c
}
cR= *_i32(a,uint32(l8)+8)
cS=Fn37997(m,bZ)
a=m.M
b0=Fn13251(m,cR,bZ,cS)
a=m.M
if b0==0{C=q
goto c
}
cT= *_i32(a,uint32(b0))
aw=Fn13251(m,cT,8547686,16)
a=m.M
if aw==0{C=q
goto c
}
cU=int32(*_u8(a,uint32(aw)+8))
switch cU-1{case 0:C=q
goto c
default:W=q
case 5:goto aq
}
ar:if W==0{goto as
}
aC=0
c3= *_i32(a,uint32(W)+4)
b9=m.T0[c3].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l2,l3,aC,aC,1)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
if b9!=0{goto at
}
f=aC
au:if f==0{X=e
goto n
}
c6= *_i32(a,uint32(f)+4)
c7= *_i32(a,uint32(f))
c8= *_i32(a,uint32(c7)+44)
c9=m.T0[c8].(func(*base.Module,int32,int32,int32)int32)(m,c6,0,d+16)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
if c9!=0{r=e
goto d
}
db=int32(*_u8(a,uint32(d)+24))
if db!=6{r=e
goto d
}
aE= *_i32(a,uint32(d)+16)
ca= *_i32(a,uint32(aE)+16)
if ca==0{r=e
goto d
}
cb=aE+20
D=ca
av:dc=int32(*_u8(a,uint32(D+(aE+19))))
if dc==46{goto aw
}
if l4!=0{goto ax
}
df=Fn11472(m,cb,D)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
r=df
d:dh= *_i32(a,uint32(f)+4)
di= *_i32(a,uint32(f))
dj= *_i32(a,uint32(di)+16)
m.T0[dj].(func(*base.Module,int32))(m,dh)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
*_i64(a,uint32(f))=0
Fn11415(m,f)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
Fn13803(m,d+16)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
X=r
n: *_i32(a,uint32(b)+128)=X
E=g
e:m.G0=d+32
return E
q:base.Wasm_trap_unreachable()
for{}
r:ci=Fn11413(m,136)
a=m.M
cj=m.ExcPending
if cj==0{b=ci
goto s
}
a:return 0
t:if l4!=0{goto ay
}
Fn11415(m,b)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
E=0
goto e
ay:Fn38023(m,b)
a=m.M
E=0
goto e
u:aN=0
goto y
v:aL=aF
aM=0
goto x
z: *_i32(a,uint32(b)+56)=1
aO=121
if l8==0{c=aO
goto b
}
aP=8785150
aQ=9000775
cq= *_i32(a,uint32(l8)+8)
cr=Fn37997(m,aP)
a=m.M
aR=Fn13251(m,cq,aP,cr)
a=m.M
if aR==0{goto az
}
cs= *_i32(a,uint32(aR))
ct=Fn37997(m,aQ)
a=m.M
cu=Fn13251(m,cs,aQ,ct)
a=m.M
t=cu
aA:if t==0{c=aO
goto b
}
cv=int32(*_u8(a,uint32(t)+8))
if cv==4{goto aB
}
dr=Fn13641(m,t,0)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
cd=dr
aC:c=base.I32_wrap_i64(cd)|1
goto b
az:t=0
goto aA
aB:dq= *_i64(a,uint32(t))
cd=dq
goto aC
A:a0=0
goto E
B:aY=aS
aZ=0
goto D
F:a1=0
Fn11193(m,g,a1,2,1,44,8742455,a1)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
cz=Fn11207(m,g,3)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
E=0
goto e
G:ba=0
goto K
H:a8=a2
a9=0
goto J
L:bb=0
Fn11193(m,g,bb,2,1,44,9067268,bb)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
cD=Fn11207(m,g,3)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
E=0
goto e
M:bk=0
goto Q
N:bi=bc
bj=0
goto P
R: *_i32(a,uint32(b)+56)=1
bl=121
if l8==0{c=bl
goto b
}
bm=8785150
bn=9000775
cG= *_i32(a,uint32(l8)+8)
cH=Fn37997(m,bm)
a=m.M
bo=Fn13251(m,cG,bm,cH)
a=m.M
if bo==0{goto aD
}
cI= *_i32(a,uint32(bo))
cJ=Fn37997(m,bn)
a=m.M
cK=Fn13251(m,cI,bn,cJ)
a=m.M
x=cK
aE:if x==0{c=bl
goto b
}
cL=int32(*_u8(a,uint32(x)+8))
if cL==4{goto aF
}
dt=Fn13641(m,x,0)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
ce=dt
aG:c=base.I32_wrap_i64(ce)|1
goto b
aD:x=0
goto aE
aF:ds= *_i64(a,uint32(x))
ce=ds
goto aG
S:bx=0
goto W
T:bv=bp
bw=0
goto V
X: *_i32(a,uint32(b)+56)=1
c=9
goto b
Y:bG=0
goto ac
Z:bE=by
bF=0
goto ab
ad: *_i32(a,uint32(b)+56)=1
c=17
goto b
ae:bP=0
goto ai
af:bN=bH
bO=0
goto ah
aj: *_i32(a,uint32(b)+56)=1
c=33
goto b
ak:bY=0
goto ao
al:bW=bQ
bX=0
goto an
c:cW=Fn9587(m,C)
a=m.M
W=cW
goto ar
aq:cV= *_i32(a,uint32(aw))
C=cV
goto c
as:ax=0
ay= *(*int32)(unsafe.Add(a,_consts[6]))
if ay==ax{aB=ax
goto o
}
az= *_i32(a,uint32(ay)+12)
b1=int32(*_u8(a,uint32(az)))
if b1==1{b7=az
goto p
}
b2= *_i32(a,uint32(ay))
cX=int32(*_u8(a,uint32(b2)+24))
if cX&252==204{goto aH
}
aA=az
b4=b1
aI:switch b4-1{case 0:b7=aA
goto p
case 1:goto aJ
default:aB=ax
}
o:b8=aB
aK: *_i32(a,uint32(d))=b8
Fn13880(m,8714730,d)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
X=e
goto n
p:c1= *_i32(a,uint32(b7)+8)
aB=c1+20
goto o
aJ:b5= *_i32(a,uint32(aA)+8)
if b5!=0{goto aL
}
b6=8749315
aM:b8=b6
goto aK
aH:cY= *(*int32)(unsafe.Add(a,_consts[7]))
cZ= *_i32(a,uint32(b2)+16)
b3= *_i32(a,uint32(cY+cZ<<2))
c0=int32(*_u8(a,uint32(b3)))
aA=b3
b4=c0
goto aI
aL:b6=b5+20
goto aM
at:aD=Fn11434(m)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
*_i32(a,uint32(aD)+4)=b9
*_i32(a,uint32(aD))=W
f=aD
goto au
aw:cc=D-1
if cc!=0{D=cc
goto av
}
r=e
goto d
ax:dd=Fn11473(m,cb,D)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
r=dd
goto d
}
func Fn2565(m*base.Module,l0 int32,l1 int32){a:=m.M
var I,d,c,af,J,ag,x,ah,K,ai,aj,e,L,N,ak,O int32
var P,al,Q,R,am,an,ao,S,b,ap,y,z,A,T,aq,ar int32
var f,as,s,at,au,t,av,aw,g,h,ax,o,B,ay,i,az int32
var p,C,aA,j,aB,aC,k,q,U,aD,aE,aF,aG,aH,aI,aJ int32
var aK,aL,aM int32
var aN,V,aO,W,X,Y,D,Z,E,aa,ab,u int64
var aP,F,r,aQ,aR,G,aS,aT,H,l,aU,aV,aW,aX,v,n float64
var aY,aZ,a0,a1,w,ac,ad,ae,a2,a3,a4,a5,a6,a7 float64
I=0
d=m.G0
c=d+ -64
m.G0=c
af= *_i32(a,uint32(l0)+28)
if af!=2{goto i
}
x=l0+48
ah=int32(*_u8(a,uint32(l0)+56))
if ah==4{goto j
}
K=1
ai=Fn11526(m,x,d+-56,K)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai==0{y=x
z=9
A=K
goto h
}
k:e=l0- -64
L=int32(*_u8(a,uint32(l0)+72))
if L==7{goto l
}
if L==5{goto m
}
N=2
F=Fn11529(m,e,N)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if base.F64_eq(F,F)!=0{r=F
f=0
goto e
}
O=int32(*_u8(a,uint32(e)+8))
if O==10{goto n
}
Q=e
R=O
o:switch R&255-2{case 0:goto p
case 1:goto q
case 2:goto r
case 3:goto s
case 4:goto t
case 5:goto u
case 6:goto v
case 7:goto w
case 8,9,13,15:goto x
case 10:goto y
case 11:goto z
case 12:goto A
case 14:goto B
case 16:goto C
case 17:goto D
default:S=8793884
}
E:b=S
b: *_i32(a,uint32(c))=b
Fn11510(m,2,8754026,c)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
y=e
z=1
A=N
h:T=0
Fn11503(m,z,A,T,T,y)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
c:m.G0=c- -64
return
e:V= *_i64(a,uint32(c)+8)
switch base.I32_wrap_i64(V){case 0,1:goto F
case 2,3,4:goto G
default:}
Fn11511(m,1,8918510,0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto c
l:ar= *_i32(a,uint32(e))
r=float64(0)
f=ar
goto e
i:J=2
Fn11502(m,J,J)
a=m.M
ag=m.ExcPending
if ag==0{y=I
z=1
A=I
goto h
}
a:return
j:aN= *_i64(a,uint32(x))
*_i64(a,uint32(c)+8)=aN
goto k
m:aP= *_f64(a,uint32(e))
r=aP
f=0
goto e
C:S=8787396
goto E
q:b=8879606
goto b
p:b=8905609
goto b
x:base.Wasm_trap_unreachable()
for{}
D:b=8524527
goto b
B:b=9023364
goto b
A:b=9017202
goto b
u:b=8423666
goto b
z:b=8952703
goto b
y:b=8952984
goto b
w:b=8987399
goto b
t:b=8850815
goto b
s:b=8524692
goto b
r:b=8482294
goto b
v:am= *_i32(a,uint32(Q))
an= *_i32(a,uint32(am)+16)
ao= *_i32(a,uint32(an)+4)
b=ao+20
goto b
n:P= *_i32(a,uint32(e))
al=int32(*_u8(a,uint32(P)+16))
Q=P+8
R=al
goto o
H:Fn11511(m,2,8417841,0)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto c
I:Fn11511(m,2,8417861,0)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto c
d:if q==0{goto J
}
U=Fn13254(m)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=U
Fn13263(m,U)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
a2= *_f64(a,uint32(c)+16)
Fn11561(m,l1,0,a2)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
a3= *_f64(a,uint32(c)+24)
Fn11561(m,l1,1,a3)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
a4= *_f64(a,uint32(c)+32)
Fn11561(m,l1,2,a4)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
a5= *_f64(a,uint32(c)+40)
Fn11561(m,l1,3,a5)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
a6= *_f64(a,uint32(c)+48)
Fn11561(m,l1,4,a6)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
a7= *_f64(a,uint32(c)+56)
Fn11561(m,l1,5,a7)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto c
K:k=d+ -48
u=0
*_i64(a,uint32(k)+8)=u
*_f64(a,uint32(k))=G
*_i64(a,uint32(k)+16)=u
*_i64(a,uint32(k)+32)=u
*_f64(a,uint32(k)+24)=H
*_i64(a,uint32(k)+40)=u
q=1
goto d
G:if f==0{goto L
}
Fn11510(m,2,8684109,0)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto c
F:if f==0{goto M
}
s=Fn13251(m,f,8433110,1)
a=m.M
if s==0{goto I
}
at=int32(*_u8(a,uint32(s)+8))
if at==5{goto N
}
aR=Fn13654(m,s)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
G=aR
O:t=Fn13251(m,f,8424937,1)
a=m.M
if t==0{goto H
}
av=int32(*_u8(a,uint32(t)+8))
if av==5{goto P
}
aT=Fn13654(m,t)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
H=aT
Q:aO= *_i64(a,uint32(c)+8)
if aO!=0{goto K
}
g=d+ -48
W=0
*_i64(a,uint32(g)+8)=W
X=4607182418800017408
*_i64(a,uint32(g))=X
*_i64(a,uint32(g)+16)=W
*_f64(a,uint32(g)+40)=H
*_f64(a,uint32(g)+32)=G
*_i64(a,uint32(g)+24)=X
q=1
goto d
M:Fn11510(m,2,8956198,0)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto c
N:aQ= *_f64(a,uint32(s))
G=aQ
goto O
P:aS= *_f64(a,uint32(t))
H=aS
goto Q
L:Y=V-3
if!(uint64(Y)<=1){j=d+ -48
ab=0
*_i64(a,uint32(j)+32)=ab
*_i64(a,uint32(j)+40)=ab
ac=base.F64_div(base.F64_mul(r,float64(3.141592653589793)),float64(180))
ad=Fn37866(m,ac)
a=m.M
*_f64(a,uint32(j)+24)=ad
ae=Fn37892(m,ac)
a=m.M
*_f64(a,uint32(j)+8)=ae
*_f64(a,uint32(j))=ad
*_f64(a,uint32(j)+16)=base.F64_neg(ae)
q=1
goto d
}
if base.I32_wrap_i64(Y)!=1{goto R
}
i=d+ -48
E=0
*_i64(a,uint32(i)+32)=E
aa=4607182418800017408
*_i64(a,uint32(i)+24)=aa
*_i64(a,uint32(i)+16)=E
*_i64(a,uint32(i))=aa
*_i64(a,uint32(i)+40)=E
n=base.F64_div(base.F64_mul(r,float64(3.141592653589793)),float64(180))
az=m.G0
p=az-16
m.G0=p
C=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(n))>>32))&2147483647
if uint32(C)<=1072243195{goto S
}
if 2146435072<=uint32(C){goto T
}
aA=Fn37864(m,n,p)
a=m.M
aZ= *_f64(a,uint32(p))
a0= *_f64(a,uint32(p)+8)
a1=Fn37894(m,aZ,a0,aA&1)
a=m.M
w=a1
f:m.G0=p+16
*_f64(a,uint32(i)+8)=w
q=1
goto d
R:h=d+ -48
D=0
*_i64(a,uint32(h)+32)=D
Z=4607182418800017408
*_i64(a,uint32(h)+24)=Z
*_i64(a,uint32(h)+8)=D
*_i64(a,uint32(h))=Z
*_i64(a,uint32(h)+40)=D
l=base.F64_div(base.F64_mul(r,float64(3.141592653589793)),float64(180))
ax=m.G0
o=ax-16
m.G0=o
B=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l))>>32))&2147483647
if uint32(B)<=1072243195{goto U
}
if 2146435072<=uint32(B){goto V
}
ay=Fn37864(m,l,o)
a=m.M
aV= *_f64(a,uint32(o))
aW= *_f64(a,uint32(o)+8)
aX=Fn37894(m,aV,aW,ay&1)
a=m.M
v=aX
g:m.G0=o+16
*_f64(a,uint32(h)+16)=v
q=1
goto d
U:if uint32(B)<1044381696{v=l
goto g
}
aU=Fn37894(m,l,float64(0),0)
a=m.M
v=aU
goto g
V:v=base.F64_sub(l,l)
goto g
S:if uint32(C)<1044381696{w=n
goto f
}
aY=Fn37894(m,n,float64(0),0)
a=m.M
w=aY
goto f
T:w=base.F64_sub(n,n)
goto f
J: *_i32(a,uint32(l1)+8)=2
goto c
}
func Fn2872(m*base.Module,l0 int32,l1 int32){a:=m.M
var w,b,J,x,y,z,K,d,A,k,L,B,l,e,n,C int32
var o,f,N,p,D,q,g,O,r,h,E,s,P,t,i,F int32
var u,Q,v,G,R,H,I,S,T,c,U,V,W,X,Y,Z int32
var aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao,ap int32
var aq,ar,as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE,aF int32
var j,aG,aH,aI,aJ,aK int64
w=m.G0
b=w+ -64
m.G0=b
j=0
*_i64(a,uint32(b)+24)=j
*_i64(a,uint32(b)+16)=j
*_i64(a,uint32(b)+8)=j
*_i64(a,uint32(b))=j
J=int32(*_u8(a,uint32(l1)+72))
if J!=0{x= *_i32(a,uint32(l1)+32)
y= *_i32(a,uint32(l1)+73)
z=x+y
*_i32(a,uint32(l1)+32)=z
K= *_i32(a,uint32(l1)+36)
d= *_i32(a,uint32(l1)+77)
A=base.B2i32(uint32(z)<uint32(x))
k=K+(d+A)
*_i32(a,uint32(l1)+36)=k
L= *_i32(a,uint32(l1)+40)
if k==d{B=A
}else{B=0
}
if uint32(k)<uint32(d){l=1
}else{l=B
}
e= *_i32(a,uint32(l1)+81)
n=L+(l+e)
*_i32(a,uint32(l1)+40)=n
if e==n{C=l
}else{C=0
}
if uint32(n)<uint32(e){o=1
}else{o=C
}
f= *_i32(a,uint32(l1)+85)
N= *_i32(a,uint32(l1)+44)
p=o+(f+N)
*_i32(a,uint32(l1)+44)=p
if f==p{D=o
}else{D=0
}
if uint32(p)<uint32(f){q=1
}else{q=D
}
g= *_i32(a,uint32(l1)+89)
O= *_i32(a,uint32(l1)+48)
r=q+(g+O)
*_i32(a,uint32(l1)+48)=r
*_i32(a,uint32(b)+32)=y
*_i32(a,uint32(b)+36)=d
*_i32(a,uint32(b)+40)=e
*_i32(a,uint32(b)+44)=f
*_i32(a,uint32(b)+48)=g
h= *_i32(a,uint32(l1)+93)
*_i32(a,uint32(b)+52)=h
if g==r{E=q
}else{E=0
}
if uint32(r)<uint32(g){s=1
}else{s=E
}
P= *_i32(a,uint32(l1)+52)
t=s+(h+P)
*_i32(a,uint32(l1)+52)=t
i= *_i32(a,uint32(l1)+97)
*_i32(a,uint32(b)+56)=i
if t==h{F=s
}else{F=0
}
if uint32(t)<uint32(h){u=1
}else{u=F
}
Q= *_i32(a,uint32(l1)+56)
v=u+(i+Q)
*_i32(a,uint32(l1)+56)=v
G= *_i32(a,uint32(l1)+101)
*_i32(a,uint32(b)+60)=G
R= *_i32(a,uint32(l1)+60)
if i==v{H=u
}else{H=0
}
if uint32(v)<uint32(i){I=1
}else{I=H
}
*_i32(a,uint32(l1)+60)=G+R+I
Fn2871(m,l1,w+-32)
a=m.M
}else{}
aG= *_i64(a,uint32(l1)+64)
*_i64(a,uint32(b))=aG
Fn2871(m,l1,b)
a=m.M
aH= *_i64(a,uint32(l1)+56)
*_i64(a,uint32(b)+24)=aH
aI= *_i64(a,uint32(l1)+48)
*_i64(a,uint32(b)+16)=aI
aJ= *_i64(a,uint32(l1)+40)
*_i64(a,uint32(b)+8)=aJ
aK= *_i64(a,uint32(l1)+32)
*_i64(a,uint32(b))=aK
Fn2871(m,l1,b)
a=m.M
S= *_i32(a,uint32(l1))
*_u8(a,uint32(l0))=uint8(S)
T= *_i32(a,uint32(l1))
c=8
U=int32(uint32(T)>>(uint(c)%32))
*_u8(a,uint32(l0)+1)=uint8(U)
V=int32(*_u16(a,uint32(l1)+2))
*_u8(a,uint32(l0)+2)=uint8(V)
W=int32(*_u8(a,uint32(l1)+3))
*_u8(a,uint32(l0)+3)=uint8(W)
X= *_i32(a,uint32(l1)+4)
*_u8(a,uint32(l0)+4)=uint8(X)
Y= *_i32(a,uint32(l1)+4)
Z=int32(uint32(Y)>>(uint(c)%32))
*_u8(a,uint32(l0)+5)=uint8(Z)
aa=int32(*_u16(a,uint32(l1)+6))
*_u8(a,uint32(l0)+6)=uint8(aa)
ab=int32(*_u8(a,uint32(l1)+7))
*_u8(a,uint32(l0)+7)=uint8(ab)
ac= *_i32(a,uint32(l1)+8)
*_u8(a,uint32(l0)+8)=uint8(ac)
ad= *_i32(a,uint32(l1)+8)
ae=int32(uint32(ad)>>(uint(c)%32))
*_u8(a,uint32(l0)+9)=uint8(ae)
af=int32(*_u16(a,uint32(l1)+10))
*_u8(a,uint32(l0)+10)=uint8(af)
ag=int32(*_u8(a,uint32(l1)+11))
*_u8(a,uint32(l0)+11)=uint8(ag)
ah= *_i32(a,uint32(l1)+12)
*_u8(a,uint32(l0)+12)=uint8(ah)
ai= *_i32(a,uint32(l1)+12)
aj=int32(uint32(ai)>>(uint(c)%32))
*_u8(a,uint32(l0)+13)=uint8(aj)
ak=int32(*_u16(a,uint32(l1)+14))
*_u8(a,uint32(l0)+14)=uint8(ak)
al=int32(*_u8(a,uint32(l1)+15))
*_u8(a,uint32(l0)+15)=uint8(al)
am= *_i32(a,uint32(l1)+16)
*_u8(a,uint32(l0)+16)=uint8(am)
an= *_i32(a,uint32(l1)+16)
ao=int32(uint32(an)>>(uint(c)%32))
*_u8(a,uint32(l0)+17)=uint8(ao)
ap=int32(*_u16(a,uint32(l1)+18))
*_u8(a,uint32(l0)+18)=uint8(ap)
aq=int32(*_u8(a,uint32(l1)+19))
*_u8(a,uint32(l0)+19)=uint8(aq)
ar= *_i32(a,uint32(l1)+20)
*_u8(a,uint32(l0)+20)=uint8(ar)
as= *_i32(a,uint32(l1)+20)
at=int32(uint32(as)>>(uint(c)%32))
*_u8(a,uint32(l0)+21)=uint8(at)
au=int32(*_u16(a,uint32(l1)+22))
*_u8(a,uint32(l0)+22)=uint8(au)
av=int32(*_u8(a,uint32(l1)+23))
*_u8(a,uint32(l0)+23)=uint8(av)
aw= *_i32(a,uint32(l1)+24)
*_u8(a,uint32(l0)+24)=uint8(aw)
ax= *_i32(a,uint32(l1)+24)
ay=int32(uint32(ax)>>(uint(c)%32))
*_u8(a,uint32(l0)+25)=uint8(ay)
az=int32(*_u16(a,uint32(l1)+26))
*_u8(a,uint32(l0)+26)=uint8(az)
aA=int32(*_u8(a,uint32(l1)+27))
*_u8(a,uint32(l0)+27)=uint8(aA)
aB= *_i32(a,uint32(l1)+28)
*_u8(a,uint32(l0)+28)=uint8(aB)
aC= *_i32(a,uint32(l1)+28)
aD=int32(uint32(aC)>>(uint(c)%32))
*_u8(a,uint32(l0)+29)=uint8(aD)
aE=int32(*_u16(a,uint32(l1)+30))
*_u8(a,uint32(l0)+30)=uint8(aE)
aF=int32(*_u8(a,uint32(l1)+31))
*_u8(a,uint32(l0)+31)=uint8(aF)
base.MemoryFill(m,l1,int32(0),int32(112))
m.G0=b- -64
return
}
func Fn2877(m*base.Module,l0 int32,l1 int32){a:=m.M
var O,P,Q,b,w,x,c,y,d,z,A,B,R,C,S,T int32
var U,f,D,V,W,g,X,Y,E,F,q,G,h,H,r,Z int32
var i,s,aa,ab,t,I,J,ac,j,u,k,l,n,o,p,v int32
var ad,K,ae,e,L,af,N,ag,ah,ai,aj,ak,al,am,an,ao int32
var ap,aq,ar,as,at,au,av,aw,ax,ay int32
var az int64
O=m.G0
P=m.G4
if O-P<65536{goto b
}
Q=m.G0
b=Q-16
m.G0=b
az= *_i64(a,uint32(l1)+32)
w=118
x= *_i32(a,uint32(l1)+32)
c=int32(uint32(x)>>3)&127
if uint32(c)<uint32(w){goto c
}
y=246
d:d=y-c
z=3
A=d<<(uint(z)%32)
B=A+x
*_i32(a,uint32(l1)+32)=B
R= *_i32(a,uint32(l1)+36)
*_i32(a,uint32(l1)+36)=R+int32(uint32(d)>>29)+base.B2i32(uint32(B)<uint32(A))
*_i64(a,uint32(b)+8)=az
C=int32(*_u16(a,uint32(l1)+170))
S=int32(uint32(C)>>2)
*_u8(a,uint32(b)+7)=uint8(S)
T=int32(*_u8(a,uint32(l1)+168))
U=T<<(uint(z)%32)&56|C<<6|1
*_u8(a,uint32(b)+6)=uint8(U)
f=128-c
if uint32(f)<=uint32(d){goto e
}
q=0
G=c
f:h=l1+40
H=d-q
if H!=0{goto g
}
h:r= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(l1)+32)=r+80
Z= *_i32(a,uint32(l1)+36)
*_i32(a,uint32(l1)+36)=Z+base.B2i32(4294967215<uint32(r))
i=int32(uint32(r)>>3)&127
if 118<=uint32(i){goto i
}
t=0
I=i
j:J=10-t
if J!=0{goto k
}
l:ac= *_i32(a,uint32(l1)+12)
j= *_i32(a,uint32(l1)+16)
u=255
k= *_i32(a,uint32(l1)+20)
l=65280
n= *_i32(a,uint32(l1)+24)
o=16711680
p= *_i32(a,uint32(l1)+28)
v= -16777216
*_i32(a,uint32(l1)+12)=ac+(j&u|(k&l|(n&o|p&v)))
ad= *_i32(a,uint32(l1)+4)
K=16
*_i32(a,uint32(l1)+4)=ad+((n&u|p&l)<<(uint(K)%32)|int32(uint32(j&o|k&v)>>(uint(K)%32)))
ae= *_i32(a,uint32(l1)+8)
e=8
L=24
*_i32(a,uint32(l1)+8)=ae+((k&u|(n&l|p&o))<<(uint(e)%32)|int32(uint32(j)>>(uint(L)%32)))
af= *_i32(a,uint32(l1))
N=af+(p<<(uint(L)%32)|int32(uint32(j&l|(k&o|n&v))>>(uint(e)%32)))
*_i32(a,uint32(l1))=N
*_u8(a,uint32(l0))=uint8(N)
ag= *_i32(a,uint32(l1))
ah=int32(uint32(ag)>>(uint(e)%32))
*_u8(a,uint32(l0)+1)=uint8(ah)
ai=int32(*_u16(a,uint32(l1)+2))
*_u8(a,uint32(l0)+2)=uint8(ai)
aj=int32(*_u8(a,uint32(l1)+3))
*_u8(a,uint32(l0)+3)=uint8(aj)
ak= *_i32(a,uint32(l1)+4)
*_u8(a,uint32(l0)+4)=uint8(ak)
al= *_i32(a,uint32(l1)+4)
am=int32(uint32(al)>>(uint(e)%32))
*_u8(a,uint32(l0)+5)=uint8(am)
an=int32(*_u16(a,uint32(l1)+6))
*_u8(a,uint32(l0)+6)=uint8(an)
ao=int32(*_u8(a,uint32(l1)+7))
*_u8(a,uint32(l0)+7)=uint8(ao)
ap= *_i32(a,uint32(l1)+8)
*_u8(a,uint32(l0)+8)=uint8(ap)
aq= *_i32(a,uint32(l1)+8)
ar=int32(uint32(aq)>>(uint(e)%32))
*_u8(a,uint32(l0)+9)=uint8(ar)
as=int32(*_u16(a,uint32(l1)+10))
*_u8(a,uint32(l0)+10)=uint8(as)
at=int32(*_u8(a,uint32(l1)+11))
*_u8(a,uint32(l0)+11)=uint8(at)
au= *_i32(a,uint32(l1)+12)
*_u8(a,uint32(l0)+12)=uint8(au)
av= *_i32(a,uint32(l1)+12)
aw=int32(uint32(av)>>(uint(e)%32))
*_u8(a,uint32(l0)+13)=uint8(aw)
ax=int32(*_u16(a,uint32(l1)+14))
*_u8(a,uint32(l0)+14)=uint8(ax)
ay=int32(*_u8(a,uint32(l1)+15))
*_u8(a,uint32(l0)+15)=uint8(ay)
base.MemoryFill(m,l1,int32(0),int32(176))
m.G0=b+16
return
b:base.Wasm_trap_unreachable()
for{}
c:y=w
goto d
e:D=l1+40
if f!=0{goto m
}
n:V= *_i32(a,uint32(l1)+172)
m.T0[V].(func(*base.Module,int32,int32))(m,l1,D)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if uint32(c^255)<uint32(d){goto o
}
F=f
p:q=F
G=0
goto f
m:base.MemoryCopy(m,D+c,int32(21275440),f)
goto n
a:return
o:g=f
q:X= *_i32(a,uint32(l1)+172)
m.T0[X].(func(*base.Module,int32,int32))(m,l1,g+21275440)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
E=g+128
if uint32(g+255)<uint32(d){g=E
goto q
}
F=E
goto p
g:base.MemoryCopy(m,G+h,q+21275440,H)
goto h
i:s=128-i
if s!=0{goto r
}
s:aa= *_i32(a,uint32(l1)+172)
m.T0[aa].(func(*base.Module,int32,int32))(m,l1,h)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
t=s
I=0
goto j
r:base.MemoryCopy(m,i+h,b+6,s)
goto s
k:base.MemoryCopy(m,I+h,b+6+t,J)
goto l
}
func Fn3205(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var Q,R,n,b,S,T,U,f,o,V,x,W,X,Y,y,h int32
var i,Z,z,p,t,j,A,aa,c,d,k,ab,B,u,C,ac int32
var q,ad,D,E,F,G,H,r,I,ae,J,af,v,g,e,K int32
var L,ag,w,N,ah,ai,s,O,aj,ak,P int32
var l int64
Q=m.G0
R=m.G4
if Q-R<65536{goto g
}
n=m.G0
b=n+ -64
m.G0=b
S=int32(*_u8(a,uint32(l0)+8))
switch S-1{case 0:goto a
default:case 3:goto h
case 5:goto i
case 6:goto j
}
Fn3176(m,l2,1,8660441,0)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
a:m.G0=b- -64
return
g:base.Wasm_trap_unreachable()
for{}
j:w= *_i32(a,uint32(l0))
N= *_i32(a,uint32(w)+20)
if N==0{goto a
}
ah= *_i32(a,uint32(w)+8)
ai= *_i32(a,uint32(w)+16)
s=ai
O=N
k:aj=int32(*_u8(a,uint32(s+8)))
if aj!=0{goto l
}
f:P=O-1
if P!=0{s=s+(32-ah<<2&16)
O=P
goto k
}
goto a
i:y= *_i32(a,uint32(l0))
h= *_i32(a,uint32(y)+16)
if h==0{goto a
}
i=y+20
Z= *_i32(a,uint32(l1)+20)
z= *_i32(a,uint32(l1)+16)
p=0
t=Z-z
j=z
m:A=t>>1
if A<=0{goto n
}
c=p+1
d=int32(*_i8(a,uint32(p+i)))
if 0<=d{goto o
}
if c==h{goto d
}
if 4294967264<=uint32(d){goto p
}
if uint32(d)<4294967234{v=c
goto e
}
r=c
I=d&31
q:ae=int32(*_u8(a,uint32(r+i)))
J=(ae^ -128)&255
if 63<uint32(J){v=r
goto e
}
g=I<<6|J
e=r+1
c: *_u16(a,uint32(j))=uint16(g)
K=2
L=j+K
*_i32(a,uint32(l1)+16)=L
if e!=h{p=e
t=t-K
j=L
goto m
}
goto a
h:l= *_i64(a,uint32(l0))
if 1114112<=uint64(l){goto r
}
U= *_i32(a,uint32(l1)+20)
f= *_i32(a,uint32(l1)+16)
o=(U-f)>>1
if 65536<=uint64(l){goto s
}
if o<=0{goto t
}
*_u16(a,uint32(f))=uint16(l)
*_i32(a,uint32(l1)+16)=f+2
goto a
r: *_i64(a,uint32(b))=l
Fn3176(m,l2,1,8426657,b)
a=m.M
T=m.ExcPending
if T==0{goto a
}
b:return
s:if!(o<=1){*_i32(a,uint32(l1)+16)=f+4
x=base.I32_wrap_i64(l)
W=x&1023|56320
*_u16(a,uint32(f)+2)=uint16(W)
X=int32(uint32(x)>>10)-10304
*_u16(a,uint32(f))=uint16(X)
goto a
}
*_i64(a,uint32(b)+16)=2
*_i64(a,uint32(b)+24)=base.I64_extend_i32_s(o)
Fn3176(m,l2,15,8954271,n+-48)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
goto a
t: *_i64(a,uint32(b)+32)=1
*_i64(a,uint32(b)+40)=base.I64_extend_i32_s(o)
Fn3176(m,l2,15,8954271,n+-32)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
goto a
n: *_i64(a,uint32(b)+48)=1
*_i64(a,uint32(b)+56)=base.I64_extend_i32_s(A)
Fn3176(m,l2,15,8954271,n+-16)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
goto a
o:g=d&255
e=c
goto c
e:g=65535
e=v
goto c
d:af=65535
*_u16(a,uint32(j))=uint16(af)
*_i32(a,uint32(l1)+16)=j+2
goto a
p:k=d&15
if uint32(d)<=4294967279{goto u
}
u=65535
if 4<uint32(k){g=u
e=c
goto c
}
C=int32(*_u8(a,uint32(c+i)))
ac=int32(*_i8(a,uint32(int32(uint32(C)>>4))+uint32(_consts[8])))
if int32(uint32(ac)>>(uint(k)%32))&1==0{g=u
e=c
goto c
}
q=p+2
if q==h{goto d
}
ad=int32(*_u8(a,uint32(q+i)))
D=ad^ -128
if 63<uint32(D&255){g=u
e=q
goto c
}
E=D
F=q
G=C&63|k<<6
v:H=F+1
if H==h{goto d
}
r=H
I=E&255|G<<6
goto q
u:ab=int32(*_u8(a,uint32(k)+uint32(_consts[9])))
B=int32(*_u8(a,uint32(c+i)))
if int32(uint32(ab)>>(uint(int32(uint32(B)>>5))%32))&1==0{v=c
goto e
}
E=B&63
F=c
G=k
goto v
l:Fn3205(m,s,l1,l2)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
goto f
goto f
}
func Fn3303(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,aa,b,ab,ac,x,ad,l,ae,af,y,z,ag,n,o,ah int32
var ai,A,aj,ak,B,C,D,E,F,G,H,al,am,I,an,ao int32
var ap,aq,ar,p,as,c,q,at,J,i,K,au,av,e,aw,ax int32
var L,r,N,ay,az,O,P,aA,s,aB,Q,t,R,u,aC,aD int32
var aE,S,aF,T,aG,aH,aI,aJ,d,f,aK,j,aL,aM,aN,aO int32
var aP,g,k,U,aQ,aR,aS,aT,aU,aV,aW,aX,V,v,aY,w int32
var aZ,W,a0,a1,a2,a3,a4,X,a5,a6,a7,a8 int32
var Y,a9,Z int64
_,_,_,_,_=aw,aQ,aS,a5,a7
h=0
aa=m.G0
b=aa-160
m.G0=b
Fn3096(m,h)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *_i32(a,uint32(l0)+28)
if ac!=2{goto l
}
l=l0+48
ae=int32(*_u8(a,uint32(l0)+56))
if ae==6{goto m
}
y=1
z=Fn11520(m,l,y)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if z!=0{n=z
goto d
}
B=l
C=y
D=4
n:E=D
F=B
G=C
H=9
o:Fn11503(m,H,G,0,E,F)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
e:m.G0=b+160
return
a:return
f:if uint64(Z-2147483648)<=18446744069414584319{goto p
}
I=0
*_i32(a,uint32(b)+148)=I
an=2
*_u16(a,uint32(b)+88)=uint16(an)
*_i32(a,uint32(b)+84)=26254004
ao=Fn3115(m,b+84,n+20,ah,b+148)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if ao== -1{goto q
}
p= *_i32(a,uint32(b)+152)
as=m.G0
c=as-240
m.G0=c
q=b+20
at=2
*_u16(a,uint32(q)+4)=uint16(at)
*_i32(a,uint32(q))=26254004
J=0
*_i32(a,uint32(c)+236)=J
i=c+124
base.MemoryFill(m,i,J,int32(112))
K=Fn33582(m,b+84,i,c+236)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av= *_i32(a,uint32(c)+236)
if 0<av{goto b
}
e=c+12
base.MemoryFill(m,e,int32(0),int32(112))
aw=Fn35666(m,i,8572686,e,c+236)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
L=c+8
r=c+236
N=0
if r!=0{goto r
}
s:u=0
g:if p<0{goto h
}
aC= *_i32(a,uint32(c)+236)
if 0<aC{goto h
}
aD= *_i32(a,uint32(c)+8)
if p<aD{goto t
}
h:Fn35641(m,e)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
b:Fn35641(m,K)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
Fn35641(m,i)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
m.G0=c+240
V=int32(*_u16(a,uint32(b)+24))
v=base.I32_extend16_s(V)
if V&17!=0{w=I
goto i
}
if v&2!=0{goto u
}
aY= *_i32(a,uint32(b)+36)
w=aY
i:aZ= *_i32(a,uint32(b)+28)
if v<0{goto v
}
W=v>>5
w:a0=Fn3090(m,w,W,b+148)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
a2= *_i32(a,uint32(b)+148)
*(*int32)(unsafe.Add(a,_consts[10]))=a2
a3= *_i32(a,uint32(b)+148)
if 0<a3{goto x
}
*_i32(a,uint32(l1))=a0
X=262
y: *_i32(a,uint32(l1)+8)=X
a5=Fn35521(m,b+20)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
z:a7=Fn35521(m,b+84)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
goto e
A:a9= *_i64(a,uint32(b)+152)
Z=a9
goto f
l:x=2
Fn11502(m,x,x)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
E=h
F=h
G=h
H=1
goto o
d:o=l0- -64
ah= *_i32(a,uint32(n)+16)
ai=int32(*_u8(a,uint32(l0)+72))
if ai==4{goto B
}
A=2
aj=Fn11526(m,o,b+152,A)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj!=0{goto A
}
B=o
C=A
D=0
goto n
m:af= *_i32(a,uint32(l))
n=af
goto d
B:Y= *_i64(a,uint32(o))
*_i64(a,uint32(b)+152)=Y
Z=Y
goto f
p: *_i64(a,uint32(b))=9223372034707292160
Fn11511(m,2,9101494,b)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto e
q:aq= *_i32(a,uint32(b)+148)
Fn3101(m,aq,9383050)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto z
r:ay= *_i32(a,uint32(r))
if 0<ay{u=N
goto g
}
if e!=0{goto C
}
R=1
D: *_i32(a,uint32(r))=R
goto s
C:az= *_i32(a,uint32(e)+4)
O= *_i32(a,uint32(e)+88)
if O&-268435456== -536870912{goto E
}
Q=0
t=N
F:if L!=0{goto G
}
H:if t!=0{u=t
goto g
}
R=17
goto D
E:P=O&268435455
if P!=0{goto I
}
s=26272376
J:aB= *_i32(a,uint32(s))
Q=aB
t=s+4
goto F
I:aA= *_i32(a,uint32(az+20)+4)
s=aA+P<<2
goto J
G: *_i32(a,uint32(L))=Q
goto H
t:S= *_i32(a,uint32(u+p<<2))
Fn35641(m,e)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if S<0{goto b
}
T=Fn35666(m,K,8591141,0,c+236)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH= *_i32(a,uint32(c)+236)
if aH<=0{goto K
}
L:Fn35641(m,T)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
goto b
K: *_i32(a,uint32(c)+8)=0
aI=Fn35656(m,T,S,c+8,c+236)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
*_i32(a,uint32(c)+4)=aI
d=c+12
f= *_i32(a,uint32(c)+8)
aK=8
*_u16(a,uint32(d)+4)=uint16(aK)
*_i32(a,uint32(d))=26254004
j= *_i32(a,uint32(c+4))
if j==0{goto M
}
if f< -1{goto c
}
if 0&base.B2i32(f== -1)!=0{goto c
}
if f== -1{goto N
}
aM=int32(*_u16(a,uint32(j+f<<1)))
if aM!=0{goto c
}
g=f
k=8
j:if g<=1023{goto O
}
*_i32(a,uint32(d)+8)=g
U=k| -32
P: *_i32(a,uint32(d)+16)=j
*_u16(a,uint32(d)+4)=uint16(U)
*_i32(a,uint32(d)+12)=g+1
k:aQ=Fn35528(m,q,d)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS=Fn35521(m,d)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aU= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c))=aU
goto L
M:aL=2
*_u16(a,uint32(d)+4)=uint16(aL)
goto k
N:if f!= -1{g=f
k=8
goto j
}
aO=Fn35766(m,j)
a=m.M
aP=int32(*_u16(a,uint32(d)+4))
g=aO
k=aP
goto j
c:aN=1
*_u16(a,uint32(d)+4)=uint16(aN)
*_i64(a,uint32(d)+12)=0
goto k
O:U=k&31|g<<5
goto P
u:w=b+26
goto i
v:W=aZ
goto w
x:Fn3097(m,0,9383091)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
X=2
goto y
}
func Fn3520(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,N,b,O,t,u,P,v,Q,p,R,w,x,S,T,q int32
var r,y,U,z,A,B,C,D,E,V,W,X,Y,Z,aa,ab int32
var ac,ad,l,g,ae,af,ag,F,ah,h,c,ai,G,s,d,aj int32
var H,ak,al,i,am,an,e,ao,ap,I,aq,ar,n,as,at,au int32
var av,j,aw,ax,f,ay,J,az,aA,k,aB,K,aC,aD,aE,aF int32
var aG,aH,aI,L,aJ,aK int32
_,_=W,as
o=0
N=m.G0
b=N-16
m.G0=b
Fn3096(m,o)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
t=0
*_i32(a,uint32(b)+12)=t
*_i32(a,uint32(b)+8)=t
u=1
P= *_i32(a,uint32(l0)+28)
if P!=u{goto h
}
p=l0+48
R=int32(*_u8(a,uint32(l0)+56))
if R!=6{goto i
}
T= *_i32(a,uint32(p))
q=T
j:r= *_i32(a,uint32(q)+16)
y=q+20
U=Fn37997(m,y)
a=m.M
if r==U{goto k
}
z=1
A=9
l:B=p
C=z
D=A
E=16
m:Fn11503(m,D,C,0,E,B)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
b:m.G0=b+16
return
a:return
k:if 157<=uint32(r){goto n
}
if r==0{goto o
}
l=y
p:g=Fn35310(m,l,b+12)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if g==0{goto c
}
af=Fn13254(m)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=af
F=Fn35238(m,g,b+8,b+12)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if F==0{goto c
}
h=F
q:c=Fn11445(m)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
G=100
*_i32(a,uint32(c)+16)=G
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
s=c+20
d=Fn35298(m,l,h,s,G,b+12)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
H= *_i32(a,uint32(b)+12)
if H==15{goto r
}
if 0<H{K=c
goto s
}
au=int32(*_u8(a,uint32(c)+4))
if au&64!=0{goto e
}
av= *_i32(a,uint32(c))
if av!=1{goto e
}
j=Fn11467(m,c,1,d,24)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
*_i64(a,uint32(j)+8)=0
*_i32(a,uint32(j)+16)=d
ax= *_i32(a,uint32(j)+4)
*_i32(a,uint32(j)+4)=ax& -513
k=j
d:aB= *_i32(a,uint32(b)+12)
if aB<=0{goto t
}
K=k
s:Fn3101(m,1,8998063)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
Fn11415(m,K)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aE= *_i32(a,uint32(l1))
Fn13315(m,aE)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
Fn35233(m,g)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
h:v=1
Fn11502(m,v,v)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
B=o
C=o
D=u
E=0
goto m
i:w=1
x=Fn11520(m,p,w)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if x!=0{q=x
goto j
}
z=w
A=9
goto l
n: *_i32(a,uint32(b))=156
W=Fn13850(m,b+4,0,8553833,b)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *_i32(a,uint32(b)+4)
Fn3101(m,1,Y)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(b)+4)
Fn11415(m,aa)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(l1)+8)=1
goto b
o:ac=Fn3107(m)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
l=ac
goto p
c:Fn35233(m,g)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto b
t:aH=Fn37997(m,h)
a=m.M
Fn11554(m,l1,h,aH,k)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
L=Fn35238(m,g,b+8,b+12)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if L!=0{h=L
goto q
}
goto c
r: *_i32(a,uint32(b)+12)=0
ak=int32(*_u8(a,uint32(c)+4))
if ak&64!=0{goto f
}
al= *_i32(a,uint32(c))
if al!=1{goto f
}
i=Fn11467(m,c,1,d,24)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*_i64(a,uint32(i)+8)=0
*_i32(a,uint32(i)+16)=d
an= *_i32(a,uint32(i)+4)
*_i32(a,uint32(i)+4)=an& -513
n=i
g:as=Fn35298(m,l,h,n+20,d+1,b+12)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
k=n
goto d
f:e=Fn11462(m,(d+28)&-8)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
ap= *_i32(a,uint32(c)+16)
I=ap+1
if I!=0{goto u
}
v:aq=int32(*_u8(a,uint32(c)+4))
if aq&64!=0{n=e
goto g
}
ar= *_i32(a,uint32(c))
*_i32(a,uint32(c))=ar-1
n=e
goto g
u:base.MemoryCopy(m,e+20,s,I)
goto v
e:f=Fn11462(m,(d+28)&-8)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
*_i32(a,uint32(f)+16)=d
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
J=d+1
if J!=0{goto w
}
x:az=int32(*_u8(a,uint32(c)+4))
if az&64!=0{k=f
goto d
}
aA= *_i32(a,uint32(c))
*_i32(a,uint32(c))=aA-1
k=f
goto d
w:base.MemoryCopy(m,f+20,s,J)
goto x
}
func Fn4056(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var y,z,b,l,Y,Z,A,aa,n,B,ab,ac,ad,o,p,q int32
var ae,r,C,af,D,E,F,ag,G,ah,H,s,ai,aj,ak,t int32
var c,e,d,f,g,al,h,I,i,j,u,v,am,w,k,an int32
var J,K,L,ao,N,ap,O,P,Q,R,S,aq,T,ar,U,V int32
var W,as,X,at,au,av,x int32
y= *_i32(a,uint32(l1))
if uint32(y)<uint32(l2){goto g
}
h:return 0
g:z=y
i:b= *_i32(a,uint32(z))
if uint32(b)<=127{goto j
}
if b==58853{goto k
}
if 65510<uint32(b){goto a
}
if uint32(b)<=40891{goto l
}
if uint32(b)<57344{goto a
}
if b==65510{goto a
}
o=27737152
p= -114688
d:q=int32(*_u16(a,uint32(p+(o+b<<1))))
if q==65535{goto a
}
ae= *_i32(a,uint32(l0)+8)
r= *_i32(a,uint32(l0)+12)
if uint32(ae)<uint32(r+2){goto m
}
C=1
*_i32(a,uint32(l0)+12)=r+C
af= *_i32(a,uint32(l0)+4)
D=65535
E=190
F=base.I32_div_u_s(q&D,E)
ag=F-127
*_u8(a,uint32(af+r))=uint8(ag)
G= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=G+C
ah= *_i32(a,uint32(l0)+4)
H=G+ah
s=q-F*E
if uint32(s&D)<=62{goto n
}
aj=s+65
*_u8(a,uint32(H))=uint8(aj)
b:av= *_i32(a,uint32(l1))
x=av+4
*_i32(a,uint32(l1))=x
if uint32(x)<uint32(l2){z=x
goto i
}
goto h
j:l= *_i32(a,uint32(l0)+12)
Y= *_i32(a,uint32(l0)+8)
if l!=Y{*_i32(a,uint32(l0)+12)=l+1
Z= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(Z+l))=uint8(b)
goto b
}
return 15
k:A= *_i32(a,uint32(l0)+16)
if A==0{goto o
}
aa= *_i32(a,uint32(l0)+8)
n= *_i32(a,uint32(l0)+20)
B= *_i32(a,uint32(l0)+12)
if uint32(aa)<uint32(n+B){goto p
}
if n!=0{goto q
}
r:ac= *_i32(a,uint32(l0)+12)
ad= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=ac+ad
goto b
o:return 1
p:return 15
q:ab= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,ab+B,A,n)
goto r
a:ak= *_i32(a,uint32(l0)+8)
t= *_i32(a,uint32(l0)+12)
if uint32(ak)<uint32(t+4){goto s
}
if b!=59335{goto t
}
w=7457
u:k=1
*_i32(a,uint32(l0)+12)=t+k
an= *_i32(a,uint32(l0)+4)
J=12600
K=base.I32_div_u_s(w,J)
L=127
ao=K-L
*_u8(a,uint32(an+t))=uint8(ao)
N= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=N+k
ap= *_i32(a,uint32(l0)+4)
O=w-K*J
P=65535
Q=1260
R=base.I32_div_u_s(O&P,Q)
S=48
aq=R|S
*_u8(a,uint32(N+ap))=uint8(aq)
T= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=T+k
ar= *_i32(a,uint32(l0)+4)
U=O-R*Q
V=10
W=base.I32_div_u_s(U&P,V)
as=W-L
*_u8(a,uint32(T+ar))=uint8(as)
X= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=X+k
at= *_i32(a,uint32(l0)+4)
au=U-W*V|S
*_u8(a,uint32(X+at))=uint8(au)
goto b
l:if uint32(b-164)<942{goto v
}
if uint32(b)<=7742{goto a
}
o=27670848
p= -15486
goto d
v:o=27668960
p= -328
goto d
m:return 15
n:ai=s|64
*_u8(a,uint32(H))=uint8(ai)
goto b
s:return 15
t:c=207
e=0
w:d=int32(uint32(c-e)>>1)+e
f= *_i32(a,uint32(d<<3)+uint32(_consts[11]))
if uint32(f)<uint32(b){goto x
}
if uint32(f)<=uint32(b){goto c
}
h=d-1
if h==0{goto c
}
I= *_i32(a,uint32(h<<3)+uint32(_consts[11]))
if uint32(I)<=uint32(b){u=h
v=I
goto e
}
i=h
j=e
f:if uint32(j)<uint32(i){c=i
e=j
goto w
}
u=d
v=f
e:am= *_i32(a,uint32(u<<3)+uint32(_consts[12]))
w=am+(b-v)
goto u
y:u=d
v=f
goto e
c:goto y
x:g=d+1
if uint32(c)<=uint32(g){i=c
j=g
goto f
}
al= *_i32(a,uint32(g<<3)+uint32(_consts[11]))
if uint32(b)<uint32(al){goto c
}
i=c
j=g
goto f
}
func Fn4176(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var z,A,B,c,C,D,E,F,G,k,H,l,I,J,n,K int32
var o,p,L,N,q,O,P,d,Q,R,S,T,U,V,W,X int32
var Y,h,Z,aa,r,s,i,ab,j,ac,ad,ae,af,ag,t,ah int32
var u,v,ai,aj,ak,al,am,w,an,ao,ap,x,aq,ar,e,as int32
var at,au,av,aw,ax,ay,az,aA,aB,aC,aD,y,b,aE int32
var f,g int64
z=m.G0
A=m.G4
if z-A<65536{goto d
}
B=m.G0
m.G0=B-32
if l1==l2{goto e
}
c=l1
f:C=int32(*_u8(a,uint32(c)))
switch C{case 0:goto g
default:case 9,10,12,13,32:goto h
case 62:goto i
}
av=int32(*_u8(a,uint32(l0)+120))
if av&16==0{goto j
}
k:ax= *_i32(a,uint32(l0)+32)
ay= *_i32(a,uint32(l0)+40)
az=Fn4150(m,ax,ay)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if az==0{goto l
}
*_i32(a,uint32(l0))=3103
aB= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=aB
aC= *_i32(a,uint32(l0)+32)
aD= *_i32(a,uint32(aC)+28)
*_i32(a,uint32(aD))=c
b=c
b:aE=m.G0
m.G0=aE+32
return b
d:base.Wasm_trap_unreachable()
for{}
e:b=l1
goto b
m: *_i32(a,uint32(l0)+124)=2
b=l2
goto b
n:b=l2
goto b
c:goto n
h:y=c+1
if y!=l2{c=y
goto f
}
goto c
i: *_i32(a,uint32(l0))=3087
v= *_i32(a,uint32(l0)+32)
ai= *_i32(a,uint32(v)+44)
*_i32(a,uint32(v)+44)=ai|4
aj= *_i32(a,uint32(l0)+44)
Fn3912(m,aj,c,22)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al=int32(*_u8(a,uint32(l0)+120))
if al&16==0{goto o
}
p:w= *_i32(a,uint32(l0)+32)
an=int32(*_u8(a,uint32(w)+44))
if an&1!=0{goto q
}
x=w
r:aq= *_i32(a,uint32(l0)+12)
ar= *_i32(a,uint32(l0)+8)
e=m.T0[ar].(func(*base.Module,int32,int32,int32)int32)(m,l0,x,aq)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
*_i32(a,uint32(l0)+32)=e
if e==0{goto s
}
g=0
*_i64(a,uint32(e)+40)=g
*_i64(a,uint32(e)+32)=g
*_i64(a,uint32(e)+24)=g
*_i64(a,uint32(e)+16)=g
*_i64(a,uint32(e)+8)=g
*_i64(a,uint32(e))=g
au= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=au
b=c+1
goto b
g:D=int32(*_u8(a,uint32(l0)+128))
if D==1{goto t
}
T=int32(*_u8(a,uint32(l0)+120))
if T&16==0{goto u
}
v:V= *_i32(a,uint32(l0)+32)
W= *_i32(a,uint32(l0)+40)
X=Fn4150(m,V,W)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X==0{goto w
}
h= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=h
Z= *_i32(a,uint32(l0)+32)
aa= *_i32(a,uint32(Z)+28)
*_i32(a,uint32(aa))=c
r= *_i32(a,uint32(l0)+72)
if uint32(r)<uint32(h+3){goto x
}
j=h
y:ac=int32(*(*uint8)(unsafe.Add(a,_consts[13])))
*_u8(a,uint32(j)+2)=uint8(ac)
ad=int32(*(*uint16)(unsafe.Add(a,_consts[14])))
*_u16(a,uint32(j))=uint16(ad)
*_i32(a,uint32(l0)+68)=j+3
ae= *_i32(a,uint32(l0)+44)
Fn3912(m,ae,c,45)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(l0))=3103
ag= *_i32(a,uint32(l0)+32)
t= *_i32(a,uint32(ag)+28)
ah= *_i32(a,uint32(t)+36)
u=1
*_i32(a,uint32(t)+36)=ah|u
b=c+u
goto b
t:E= *_i32(a,uint32(l0)+44)
F= *_i32(a,uint32(l0)+80)
Fn3912(m,E,F,14)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
k= *_i32(a,uint32(l0)+32)
H= *_i32(a,uint32(k)+44)
l=H|4
*_i32(a,uint32(k)+44)=l
I=int32(*_u8(a,uint32(l0)+120))
if I&16!=0{goto z
}
Fn4163(m,l0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
n= *_i32(a,uint32(l0)+32)
K= *_i32(a,uint32(n)+44)
o=n
p=K
A:if p&1!=0{goto B
}
q=o
C:O= *_i32(a,uint32(l0)+12)
P= *_i32(a,uint32(l0)+8)
d=m.T0[P].(func(*base.Module,int32,int32,int32)int32)(m,l0,q,O)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(l0)+32)=d
if d==0{goto D
}
f=0
*_i64(a,uint32(d)+40)=f
*_i64(a,uint32(d)+32)=f
*_i64(a,uint32(d)+24)=f
*_i64(a,uint32(d)+16)=f
*_i64(a,uint32(d)+8)=f
*_i64(a,uint32(d))=f
S= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=S
b=l2
goto b
a:return 0
z:o=k
p=l
goto A
B:Fn4164(m,l0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *_i32(a,uint32(l0)+32)
q=N
goto C
D:R= *_i32(a,uint32(l0)+124)
if R!=0{goto c
}
*_i32(a,uint32(l0)+124)=1
b=l2
goto b
u:Fn4163(m,l0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto v
w: *_i32(a,uint32(l0)+124)=2
b=l2
goto b
x:s=r-h+4099
i=Fn4328(m,h,s)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(l0)+64)=i
if i==0{goto m
}
*_i32(a,uint32(l0)+72)=i+s
j=i
goto y
o:Fn4163(m,l0)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto p
q:Fn4164(m,l0)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap= *_i32(a,uint32(l0)+32)
x=ap
goto r
s:at= *_i32(a,uint32(l0)+124)
if at!=0{goto c
}
*_i32(a,uint32(l0)+124)=1
b=l2
goto b
j:Fn4163(m,l0)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto k
l: *_i32(a,uint32(l0)+124)=2
b=l2
goto b
}
func Fn4559(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{b:=m.M
var l,s,n,a,j,o,h,t,J,f,u,K,L,e,g,v int32
var q,r,w,x,y,z,A,B,C,D,E,F,G,H,I,d int32
var c,p,k,i int32
l= *(*int32)(unsafe.Add(b,uint32(l0)))
s= *(*int32)(unsafe.Add(b,uint32(l1)))
n=l+s
if s==0{goto g
}
if uint32(l3)<2{goto h
}
a=l2
j=l
i:o=j+1
h=int32(*(*uint8)(unsafe.Add(b,uint32(j))))
t=base.I32_extend8_s(h)
if 0<=t{goto j
}
if uint32((t+95)&255)<=62{goto k
}
if o==n{goto l
}
J=int32(*(*uint8)(unsafe.Add(b,uint32(j)+1)))
f=j+2
u=1
K=int32(*(*uint16)(unsafe.Add(b,uint32(J<<(uint(u)%32))+uint32(_consts[15]))))
L=int32(*(*uint16)(unsafe.Add(b,uint32(h<<(uint(u)%32))+uint32(_consts[16]))))
e=K+L
if uint32(e)<=137{goto m
}
if uint32(e-10434)<=281{goto n
}
if uint32(e-1128)<=93{goto o
}
if 7807<uint32(e){goto p
}
c:B=int32(*(*uint16)(unsafe.Add(b,uint32(e<<1)+uint32(_consts[17]))))
if B!=0{goto q
}
C= -1
r: *(*int32)(unsafe.Add(b,uint32(a)))=C
d=a
c=f
a:p=d+4
if uint32(n)<=uint32(c){k=p
i=c
goto b
}
if uint32(p)<uint32(l2+l3<<2-4){a=p
j=c
goto i
}
k=p
i=c
b: *(*int32)(unsafe.Add(b,uint32(l0)))=i
*(*int32)(unsafe.Add(b,uint32(l1)))=n-i
return(k-l2)>>2
g:k=l2
i=l
goto b
h:k=l2
i=l
goto b
j: *(*int32)(unsafe.Add(b,uint32(a)))=h
d=a
c=o
goto a
k: *(*int32)(unsafe.Add(b,uint32(a)))=h+65216
d=a
c=o
goto a
l: *(*int32)(unsafe.Add(b,uint32(a)))= -1
k=a+4
i=n
goto b
s:if uint32(h-253)<3{goto d
}
if h==160{goto d
}
if h!=128{I=f
goto t
}
d:I=o
t: *(*int32)(unsafe.Add(b,uint32(a)))= -1
d=a
c=I
goto a
e: *(*int32)(unsafe.Add(b,uint32(a)))=H
d=a
c=f
goto a
p:if uint32(e-8272)<=375{goto u
}
if uint32(e-10716)<=387{goto v
}
if 1879<uint32(e-8836){goto s
}
H=e+48508
goto e
m:switch e-31{case 0:goto w
case 1:goto x
case 2:goto y
case 3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48:goto c
case 29:goto z
case 49:goto A
case 50:goto B
default:}
if e!=137{goto c
}
*(*int32)(unsafe.Add(b,uint32(a)))=65506
d=a
c=f
goto a
B: *(*int32)(unsafe.Add(b,uint32(a)))=65505
d=a
c=f
goto a
A: *(*int32)(unsafe.Add(b,uint32(a)))=65504
d=a
c=f
goto a
z: *(*int32)(unsafe.Add(b,uint32(a)))=65293
d=a
c=f
goto a
y: *(*int32)(unsafe.Add(b,uint32(a)))=8741
d=a
c=f
goto a
x: *(*int32)(unsafe.Add(b,uint32(a)))=65374
d=a
c=f
goto a
w: *(*int32)(unsafe.Add(b,uint32(a)))=65340
d=a
c=f
goto a
n:g=int32(*(*uint16)(unsafe.Add(b,uint32(e<<1)+uint32(_consts[18]))))
v=g|65536
if base.B2i32(e!=10596)&base.B2i32(9<uint32(e-10598))==0{goto C
}
if 61440<uint32(g){H=v
goto e
}
if 57344<uint32(g){goto D
}
r=g
E:if r!=0{goto F
}
w= -1
G: *(*int32)(unsafe.Add(b,uint32(a)))=w
d=a
c=f
goto a
f: *(*int32)(unsafe.Add(b,uint32(a)))=x
y=a+4
*(*int32)(unsafe.Add(b,uint32(y)))=8419
d=y
c=f
goto a
C:if 61440<uint32(g){x=v
goto f
}
if 57344<uint32(g){goto H
}
q=g
I:if q!=0{x=q
goto f
}
*(*int32)(unsafe.Add(b,uint32(a)))=8419
d=a
c=f
goto a
H:q=g|983040
goto I
D:r=g|983040
goto E
F:w=r
goto G
o:z=int32(*(*uint16)(unsafe.Add(b,uint32(e<<1)+uint32(_consts[19]))))
if z!=0{goto J
}
A= -1
K: *(*int32)(unsafe.Add(b,uint32(a)))=A
d=a
c=f
goto a
J:A=z
goto K
q:C=B
goto r
u:D=int32(*(*uint16)(unsafe.Add(b,uint32(e<<1)+uint32(_consts[20]))))
if D!=0{goto L
}
E= -1
M: *(*int32)(unsafe.Add(b,uint32(a)))=E
d=a
c=f
goto a
L:E=D
goto M
v:F=int32(*(*uint16)(unsafe.Add(b,uint32(e<<1)+uint32(_consts[21]))))
if F!=0{goto N
}
G= -1
O: *(*int32)(unsafe.Add(b,uint32(a)))=G
d=a
c=f
goto a
N:G=F
goto O
}
func Fn4864(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var L,c,N,O,e,P,Q,s,t,R,S,f,T,U,u,v int32
var V,W,w,X,g,Y,Z,x,y,aa,ab,h,ac,ad,z,A int32
var ae,af,i,ag,ah,B,C,ai,aj,ak,j,al,am,D,E,an int32
var ao,ap,k,aq,ar,F,G,as,at,l,au,av,H,I,aw,n int32
var ax,ay,az,d,J,aA,K,aB,o,aC,b int32
var aD,aE,aF,p,aG,q,aH,aI,aJ,r,aK int64
_=ay
L=m.G0
c=L-144
m.G0=c
N=int32(*(*uint8)(unsafe.Add(a,_consts[22])))
if N!=1{goto c
}
aD=Fn36448(m,l0,18)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if aD==1{goto j
}
e=Fn36443(m,l0,18,1)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if e==0{goto j
}
if l1!=0{goto l
}
if 48<uint32(e){goto m
}
Q= *_i32(a,uint32(e<<2)+uint32(_consts[31]))
s=Q
n: *_i32(a,uint32(c)+128)=s
t=0
Fn10898(m,t,2,8624989,c+128)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
b=t
b:m.G0=c+144
return b
c:W=int32(*(*uint8)(unsafe.Add(a,_consts[23])))
if W!=1{goto d
}
w= *(*int32)(unsafe.Add(a,_consts[32]))
aF=Fn36448(m,l0,w)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if aF==1{goto d
}
g=Fn36443(m,l0,w,1)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if g==0{goto d
}
if l1!=0{goto o
}
if 48<uint32(g){goto p
}
Z= *_i32(a,uint32(g<<2)+uint32(_consts[31]))
x=Z
q: *_i32(a,uint32(c)+96)=x
y=0
Fn10898(m,y,2,8624989,c+96)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
b=y
goto b
j:aE=Fn36448(m,l0,1)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if aE==1{goto c
}
f=Fn36443(m,l0,1,1)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if f==0{goto c
}
if l1!=0{goto r
}
if 48<uint32(f){goto s
}
U= *_i32(a,uint32(f<<2)+uint32(_consts[31]))
u=U
t: *_i32(a,uint32(c)+112)=u
v=0
Fn10898(m,v,2,8624989,c+112)
a=m.M
V=m.ExcPending
if V==0{b=v
goto b
}
a:return 0
l:b=0
goto b
m:s=8527166
goto n
r:b=0
goto b
s:u=8527166
goto t
d:p= *(*int64)(unsafe.Add(a,_consts[24]))
if p==0{goto e
}
aG=Fn36448(m,l0,21)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aG==p{goto e
}
h=Fn36443(m,l0,21,p)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if h==0{goto e
}
if l1!=0{goto u
}
if 48<uint32(h){goto v
}
ad= *_i32(a,uint32(h<<2)+uint32(_consts[31]))
z=ad
w: *_i32(a,uint32(c)+80)=z
A=0
Fn10898(m,A,2,8624989,c+80)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
b=A
goto b
o:b=0
goto b
p:x=8527166
goto q
e:q= *(*int64)(unsafe.Add(a,_consts[25]))
if q==0{goto f
}
aH=Fn36448(m,l0,29)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if aH==q{goto f
}
i=Fn36443(m,l0,29,q)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if i==0{goto f
}
if l1!=0{goto x
}
if 48<uint32(i){goto y
}
ah= *_i32(a,uint32(i<<2)+uint32(_consts[31]))
B=ah
z: *_i32(a,uint32(c)+64)=B
C=0
Fn10898(m,C,2,8624989,c- -64)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
b=C
goto b
u:b=0
goto b
v:z=8527166
goto w
f:aj=int32(*(*uint8)(unsafe.Add(a,_consts[26])))
if aj!=1{goto g
}
aI=Fn36448(m,l0,30)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aI==1{goto g
}
j=Fn36443(m,l0,30,1)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if j==0{goto g
}
if l1!=0{goto A
}
if 48<uint32(j){goto B
}
am= *_i32(a,uint32(j<<2)+uint32(_consts[31]))
D=am
C: *_i32(a,uint32(c)+48)=D
E=0
Fn10898(m,E,2,8624989,c+48)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
b=E
goto b
x:b=0
goto b
y:B=8527166
goto z
g:ao=int32(*(*uint8)(unsafe.Add(a,_consts[27])))
if ao!=1{goto h
}
aJ=Fn36448(m,l0,35)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if aJ==1{goto h
}
k=Fn36443(m,l0,35,1)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if k==0{goto h
}
if l1!=0{goto D
}
if 48<uint32(k){goto E
}
ar= *_i32(a,uint32(k<<2)+uint32(_consts[31]))
F=ar
F: *_i32(a,uint32(c)+32)=F
G=0
Fn10898(m,G,2,8624989,c+32)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
b=G
goto b
A:b=0
goto b
B:D=8527166
goto C
h:r= *(*int64)(unsafe.Add(a,_consts[28]))
if r==0{goto i
}
aK=Fn36448(m,l0,14)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if aK==r{goto i
}
l=Fn36443(m,l0,14,r)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if l==0{goto i
}
if l1!=0{goto G
}
if 48<uint32(l){goto H
}
av= *_i32(a,uint32(l<<2)+uint32(_consts[31]))
H=av
I: *_i32(a,uint32(c)+16)=H
I=0
Fn10898(m,I,2,8624989,c+16)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
b=I
goto b
D:b=0
goto b
E:F=8527166
goto F
i:n= *(*int32)(unsafe.Add(a,_consts[29]))
if n==0{goto k
}
ax=int32(*_u8(a,uint32(n)))
if ax==0{goto k
}
ay=Fn36450(m,l0,n)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
k:d=1
J= *(*int32)(unsafe.Add(a,_consts[30]))
if J==0{b=d
goto b
}
aA=int32(*_u8(a,uint32(J)))
if aA==0{b=d
goto b
}
K= *(*int32)(unsafe.Add(a,_consts[33]))
if K==0{b=d
goto b
}
aB=int32(*_u8(a,uint32(K)))
if aB==0{b=d
goto b
}
o=0
Fn10898(m,o,1,8466644,o)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
b=o
goto b
G:b=0
goto b
H:H=8527166
goto I
}
func Fn5170(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var p,l,q,T,b,d,r,U,V,W,X,Y,s,Z,aa,ab int32
var n,t,u,ac,v,j,w,x,ad,y,z,k,e,A,ae,af int32
var ag,ah,ai,B,f,C,aj,ak,al,am,an,D,E,ao,o,F int32
var G,ap,H,c,I,g,J,aq,ar,as,at,au,K,L,h,N int32
var av,aw,ax,ay,az,O,P,i,Q,aA,aB,aC,aD,aE,R,S int32
var aF int32
var aG,aH,aI,aJ,aK int64
p=0
*_i64(a,uint32(l1))=19501227087974479
aG= *(*int64)(unsafe.Add(a,_consts[34]))
*_i64(a,uint32(l1)+8)=aG
aH= *(*int64)(unsafe.Add(a,_consts[35]))
*_i64(a,uint32(l1)+16)=aH
aI= *(*int64)(unsafe.Add(a,_consts[36]))
*_i64(a,uint32(l1)+24)=aI
aJ= *(*int64)(unsafe.Add(a,_consts[37]))
*_i64(a,uint32(l1)+32)=aJ
*_i32(a,uint32(l1)+44)=p
l= *_i32(a,uint32(l0)+320)
*_i32(a,uint32(l1)+40)=l
aK= *_i64(a,uint32(l0)+288)
*_i64(a,uint32(l1)+56)=aK
q= *_i32(a,uint32(l0)+316)
*_i32(a,uint32(l1)+48)=l0-q
if l!=0{goto j
}
k:T= *_i32(a,uint32(l1)+48)
b=l2+T
d= *_i32(a,uint32(b))
if d!=0{goto l
}
m:Fn5173(m,b+216,l0,l1,l2,3884)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
Fn5173(m,b+160,l0,l1,l2,3885)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
Fn5175(m,b+4,l0,l1,l2)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
n= *_i32(a,uint32(b)+308)
if n==0{goto b
}
t= *_i32(a,uint32(b)+316)
u=n-t
*_i32(a,uint32(b)+308)=u
ac= *_i32(a,uint32(b)+300)
if ac==0{goto b
}
if n!=t{goto n
}
v=0
o:j=v
w=p
p:x= *_i32(a,uint32(j))
if x==0{goto q
}
ad= *_i32(a,uint32(b)+316)
y=x-ad
*_i32(a,uint32(j))=y
z=y
r:k=l2+z
e= *_i32(a,uint32(k)+8)
if e!=0{goto s
}
t:f= *_i32(a,uint32(k)+12)
if f!=0{goto u
}
v:E=w+1
ao= *_i32(a,uint32(b)+300)
if uint32(E)<uint32(ao){j=j+4
w=E
goto p
}
b:o= *_i32(a,uint32(b)+312)
if o==0{goto c
}
F= *_i32(a,uint32(b)+316)
G=o-F
*_i32(a,uint32(b)+312)=G
ap= *_i32(a,uint32(b)+304)
if ap==0{goto c
}
if o!=F{goto w
}
H=0
x:c=H
I=0
y:g= *_i32(a,uint32(c))
if g!=0{goto z
}
A:L=c+4
h= *_i32(a,uint32(L))
if h!=0{goto B
}
C:P=c+8
i= *_i32(a,uint32(P))
if i!=0{goto D
}
E:S=I+1
aF= *_i32(a,uint32(b)+304)
if uint32(S)<uint32(aF){c=c+16
I=S
goto y
}
c: *_i32(a,uint32(b)+316)=0
return
j:base.MemoryCopy(m,l2,q,l)
goto k
l:r= *(*int32)(unsafe.Add(a,_consts[38]))
U= *_i32(a,uint32(r)+152)
if uint32(d)<uint32(U){goto d
}
V= *_i32(a,uint32(r)+156)
if uint32(V)<=uint32(d){goto d
}
W=Fn5171(m,d,l1)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
s=W
F: *_i32(a,uint32(b))=s
goto m
d:Y= *_i32(a,uint32(l0)+316)
s=d-Y
goto F
a:return
n:v=l2+u
goto o
q:z=0
goto r
s:A= *(*int32)(unsafe.Add(a,_consts[38]))
ae= *_i32(a,uint32(A)+152)
if uint32(e)<uint32(ae){goto e
}
af= *_i32(a,uint32(A)+156)
if uint32(af)<=uint32(e){goto e
}
ag=Fn5171(m,e,l1)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
B=ag
G: *_i32(a,uint32(k)+8)=B
goto t
e:ai= *_i32(a,uint32(b)+316)
B=e-ai
goto G
u:C= *(*int32)(unsafe.Add(a,_consts[38]))
aj= *_i32(a,uint32(C)+152)
if uint32(f)<uint32(aj){goto f
}
ak= *_i32(a,uint32(C)+156)
if uint32(ak)<=uint32(f){goto f
}
al=Fn5171(m,f,l1)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
D=al
H: *_i32(a,uint32(k)+12)=D
goto v
f:an= *_i32(a,uint32(b)+316)
D=f-an
goto H
w:H=l2+G
goto x
z:J= *(*int32)(unsafe.Add(a,_consts[38]))
aq= *_i32(a,uint32(J)+152)
if uint32(g)<uint32(aq){goto g
}
ar= *_i32(a,uint32(J)+156)
if uint32(ar)<=uint32(g){goto g
}
as=Fn5171(m,g,l1)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
K=as
I: *_i32(a,uint32(c))=K
goto A
g:au= *_i32(a,uint32(b)+316)
K=g-au
goto I
B:N= *(*int32)(unsafe.Add(a,_consts[38]))
av= *_i32(a,uint32(N)+152)
if uint32(h)<uint32(av){goto h
}
aw= *_i32(a,uint32(N)+156)
if uint32(aw)<=uint32(h){goto h
}
ax=Fn5171(m,h,l1)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
O=ax
J: *_i32(a,uint32(L))=O
goto C
h:az= *_i32(a,uint32(b)+316)
O=h-az
goto J
D:Q= *(*int32)(unsafe.Add(a,_consts[38]))
aA= *_i32(a,uint32(Q)+152)
if uint32(i)<uint32(aA){goto i
}
aB= *_i32(a,uint32(Q)+156)
if uint32(aB)<=uint32(i){goto i
}
aC=Fn5171(m,i,l1)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
R=aC
K: *_i32(a,uint32(P))=R
goto E
i:aE= *_i32(a,uint32(b)+316)
R=i-aE
goto K
}
func Fn5289(m*base.Module,l0 int32,l1 int32){a:=m.M
var J,b,K,L,N,d,t,O,P,Q,R,u,S,T,U,v int32
var V,W,X,w,Y,x,Z,q,l,y,h,i,z,aa,ab,A int32
var B,ac,ad,C,ae,af,ag,e,ah,ai,aj,j,n,D,o,ak int32
var E,al,F,am,c,f,an,p,G,ao,H,ap,aq,ar,r,k int32
var s,g,I,as,at,au,av,aw,ax int32
_=aq
J=m.G0
b=J-80
m.G0=b
K= *_i32(a,uint32(l0)+28)
if K!=0{goto g
}
N=m.G0
d=N-48
m.G0=d
t= *(*int32)(unsafe.Add(a,_consts[39]))
O=Fn37990(m,t,8816925)
a=m.M
if O!=0{goto h
}
R= *(*int32)(unsafe.Add(a,_consts[40]))
if R!=8755{goto i
}
U= *(*int32)(unsafe.Add(a,_consts[41]))
if U!=0{goto j
}
X= *(*int32)(unsafe.Add(a,_consts[6]))
w=Fn14359(m,X,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if w!=0{f=w
goto k
}
x= *(*int32)(unsafe.Add(a,_consts[42]))
if uint32(x)<2{goto f
}
Z= *(*int32)(unsafe.Add(a,_consts[43]))
q=4
l=x
y=1
h=Z
l:i= *_i32(a,uint32(q+h))
if i&1!=0{j=l
n=h
goto d
}
z= *_i32(a,uint32(i)+16)
aa= *(*int32)(unsafe.Add(a,_consts[44]))
if z!=aa{j=l
n=h
goto d
}
ab= *_i32(a,uint32(i)+72)
if ab!=2{j=l
n=h
goto d
}
A= *_i32(a,uint32(i)+188)
B= *_i32(a,uint32(A)+12)
ac=int32(*_u8(a,uint32(B)))
if ac==1{goto m
}
n:C=0
ae=Fn13852(m,C,9073328,C)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
c=ae
c:if c==0{goto f
}
f=c
k: *_i32(a,uint32(d))=f+20
Fn10898(m,0,2,8616402,d)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
p=58
G= *_i32(a,uint32(f)+4)
if G&64!=0{k=p
goto e
}
ao= *_i32(a,uint32(f))
H=ao-1
*_i32(a,uint32(f))=H
if H!=0{k=p
goto e
}
if G&128!=0{goto o
}
Fn11415(m,f)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
k=p
e: *(*int32)(unsafe.Add(a,_consts[45]))=k
s= -1
p:m.G0=d+48
switch s+1{case 0:goto q
case 1:goto r
default:}
b: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(s)
s:m.G0=b+80
return
g:Fn11501(m)
a=m.M
L=m.ExcPending
if L==0{goto s
}
a:return
f:aq=Fn37926(m,0)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
r=m.Gophper.Proc_fork(m)
a=m.M
if 0<=r{s=r
goto p
}
k=0-r
goto e
h: *_i32(a,uint32(d)+32)=t
P=Fn13852(m,0,9271542,d+32)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
c=P
goto c
i:u=0
S=Fn13852(m,u,8745989,u)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
c=S
goto c
j:v=0
V=Fn13852(m,v,8681390,v)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
c=V
goto c
t: *_i32(a,uint32(d)+16)=e+20
o=Fn13852(m,0,8619209,d+16)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
E= *_i32(a,uint32(e)+4)
if E&64!=0{c=o
goto c
}
al= *_i32(a,uint32(e))
F=al-1
*_i32(a,uint32(e))=F
if F!=0{c=o
goto c
}
if E&128!=0{goto u
}
Fn11415(m,e)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
c=o
goto c
d:D=y+1
if uint32(D)<uint32(j){q=q+4
l=j
y=D
h=n
goto l
}
goto f
v:ag= *_i32(a,uint32(i)+192)
e=Fn14359(m,A,ag)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if e!=0{goto t
}
ai= *(*int32)(unsafe.Add(a,_consts[42]))
aj= *(*int32)(unsafe.Add(a,_consts[43]))
j=ai
n=aj
goto d
m:ad= *_i32(a,uint32(B)+12)
if ad==z{goto v
}
goto n
u:Fn38023(m,e)
a=m.M
c=o
goto c
o:Fn38023(m,f)
a=m.M
k=p
goto e
r:Fn10904(m)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto b
q:g= *(*int32)(unsafe.Add(a,_consts[45]))
*(*int32)(unsafe.Add(a,_consts[46]))=g
I=base.I32_rotl(g-6,int32(31))
if I==26{goto b
}
switch I{case 0:goto w
case 1:goto x
default:case 21:goto y
case 23:goto z
}
*_i32(a,uint32(b))=g
Fn10898(m,0,2,9097906,b)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto b
x: *_i32(a,uint32(b)+64)=g
Fn10898(m,0,2,8879491,b- -64)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto b
z: *_i32(a,uint32(b)+48)=g
Fn10898(m,0,2,9035150,b+48)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto b
y: *_i32(a,uint32(b)+32)=g
Fn10898(m,0,2,8402016,b+32)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto b
w: *_i32(a,uint32(b)+16)=g
Fn10898(m,0,2,8586822,b+16)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto b
goto b
}
func Fn5323(m*base.Module,l0 int32,l1 int32){a:=m.M
var L,bA,b,bB,bC,bD,t,u,av,N,bE,O,aw,P,Q,bF int32
var ax,bG,ay,n,c,bH,az,aA,aB,R,f,S,g,T,bI,bJ int32
var U,aC,aD,aE,v,w,bK,bL,bM,aF,aG,V,h,W,i,X int32
var bN,bO,Y,aH,aI,aJ,x,y,bP,bQ,bR,bS,aK,bT,aL,bU int32
var aM,d,aN,aO,bV,bW,Z,aP,bX,bY,aQ,aR,bZ,b0,o,aS int32
var aT,aU,aa,j,ab,k,ac,b1,b2,ad,aV,aW,aX,z,A,b3 int32
var b4,b5,b6,b7,b8,b9,aY,ca,cb,ae,aZ,cc,cd,B,a0,ce int32
var cf,cg,a1,a2,ch,ci,a3,a4,p,q,cj,l,a5,ck,cl,af int32
var a6,cm,cn,C,a7,co,ag,ah,cp,ai,aj,ak,a8,a9,ba,al int32
var bb,am,bc,cq,cr,D,bd,be,cs,ct,r,bf,an,bg,cu,ao int32
var bh,cv,cw,cx,bi,bj,bk,E,bl,e,ap,cy,bm,aq,bn,F int32
var G,bo,cz,cA,bp,ar,bq,as,H,s,br,cB,cC,bs,cD,bt int32
var cE,bu,bv,I,cF,bw,at,J,bx int32
var cG,by,bz,cH,cI,au,cJ,K,cK,cL int64
_=cH
L=0
bA=m.G0
b=bA-32
m.G0=b
*_i64(a,uint32(b)+24)=0
*_i32(a,uint32(b)+20)=L
bB= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+24
*_i32(a,uint32(b)+4)=b+20
bC=Fn11538(m,bB,9152080,b)
a=m.M
bD=m.ExcPending
if bD!=0{goto b
}
if bC!=0{goto a
}
t=9317794
u=0
Fn37763(m)
a=m.M
av=Fn37989(m,t,61)
a=m.M
if t==av{goto v
}
N=av-t
bE=int32(*_u8(a,uint32(N)+uint32(_consts[47])))
if bE!=0{n=u
goto e
}
O= *(*int32)(unsafe.Add(a,_consts[48]))
if O==0{n=u
goto e
}
aw= *_i32(a,uint32(O))
if aw==0{n=u
goto e
}
P=aw
Q=O+4
w:bF=Fn38000(m,t,P,N)
a=m.M
if bF==0{goto x
}
y:ay= *_i32(a,uint32(Q))
if ay!=0{P=ay
Q=Q+4
goto w
}
n=u
e:c=n
z:if c!=0{goto A
}
bS= *(*int32)(unsafe.Add(a,_consts[49]))
aK=Fn13251(m,bS,9066081,12)
a=m.M
if aK==0{goto B
}
bT= *_i32(a,uint32(aK))
aL= *_i32(a,uint32(20+bT))
bU= *(*int32)(unsafe.Add(a,_consts[50]))
if aL!=0{goto C
}
aM=bU
D:d=aM
E:if d==0{goto F
}
aN= *_i32(a,uint32(d)+16)
if aN==4{goto G
}
Z=aN
H:if Z==3{goto I
}
aQ=Z
J:if aQ!=2{goto m
}
aR=2
bZ=Fn13678(m,d+20,aR,8746113,aR)
a=m.M
if bZ!=0{goto m
}
o=1
f:if o!=0{goto d
}
a:m.G0=b+32
return
b:return
d:cG= *_i64(a,uint32(b)+24)
if 3<=uint64(cG){goto K
}
b8=Fn13254(m)
a=m.M
b9=m.ExcPending
if b9!=0{goto b
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=b8
aY= *(*int32)(unsafe.Add(a,_consts[51]))
ca= *(*int32)(unsafe.Add(a,_consts[52]))
if aY==ca{goto a
}
*(*int32)(unsafe.Add(a,_consts[52]))=aY
by= *_i64(a,uint32(b)+24)
if 2<uint64(by){goto c
}
switch base.I32_wrap_i64(by)-1{case 0:goto L
case 1:goto M
default:}
be= *(*int32)(unsafe.Add(a,_consts[53]))
if be==0{goto c
}
cs= *(*int32)(unsafe.Add(a,_consts[54]))
ct= *(*int32)(unsafe.Add(a,_consts[55]))
r=ct
bf=be
an=cs
bg=L
N:if an&4!=0{goto O
}
cu= *_i32(a,uint32(r)+24)
ao=cu
bh=r+32
P:cv=int32(*_u8(a,uint32(r)+8))
if cv!=0{goto Q
}
bi=an
R:bj=bf-1
if bj!=0{r=bh
bf=bj
an=bi
bg=ao
goto N
}
c:bk= *(*int32)(unsafe.Add(a,_consts[56]))
if bk==0{goto a
}
E=bk
S:bl= *_i32(a,uint32(l1))
e= *_i32(a,uint32(E))
bz= *_i64(a,uint32(e)+8)
if bz==0{goto T
}
au=bz
U:ap= *_i32(a,uint32(bl)+16)
cy= *_i32(a,uint32(bl)+12)
bm= *_i32(a,uint32(ap+(cy|base.I32_wrap_i64(au))<<2))
if bm== -1{goto V
}
aq=bm+ap
bn= *_i32(a,uint32(aq)+24)
if bn==e{as=aq
goto n
}
F=aq
G=bn
W:cJ= *_i64(a,uint32(F)+16)
if cJ!=au{goto g
}
if G==0{goto g
}
bo= *_i32(a,uint32(G)+16)
cz= *_i32(a,uint32(e)+16)
if bo!=cz{goto g
}
cA=Fn37983(m,G+20,e+20,bo)
a=m.M
if cA==0{as=F
goto n
}
g:bp= *_i32(a,uint32(F)+12)
if bp== -1{goto X
}
ar=bp+ap
bq= *_i32(a,uint32(ar)+24)
if bq!=e{F=ar
G=bq
goto W
}
as=ar
n:H=as
o:if H==0{goto p
}
s= *_i32(a,uint32(H))
K=int64(*_u32(a,uint32(E)+4))
br=0
cB=int32(*_u8(a,uint32(s)+8))
if cB&4!=0{goto Y
}
bt= *_i32(a,uint32(s)+16)
cE= *_i32(a,uint32(s)+12)
bu= *_i32(a,uint32(bt+(cE|base.I32_wrap_i64(K))<<2))
if bu== -1{at=br
goto h
}
bv=bu
Z:I=bv+bt
cL= *_i64(a,uint32(I)+16)
if cL!=K{goto q
}
cF= *_i32(a,uint32(I)+24)
if cF!=0{goto q
}
J=I
r:if J==0{goto p
}
*_i64(a,uint32(J))=1
p:bx= *_i32(a,uint32(E)+8)
if bx!=0{E=bx
goto S
}
goto a
aa:aS=8746113
aT=int32(*_u8(a,uint32(c)))
if aT!=0{goto ab
}
aX=aS
ac:z=aX
A=0
i:b3=Fn37838(m,A)
a=m.M
b4=int32(*_u8(a,uint32(z)))
b5=Fn37838(m,b4)
a=m.M
if b3-b5!=0{goto a
}
goto d
v:c=0
goto z
ad:n=ax+1
goto e
x:ax=P+N
bG=int32(*_u8(a,uint32(ax)))
if bG==61{goto ad
}
goto y
A:bH=Fn37997(m,c)
a=m.M
switch bH-1{case 0:goto ae
case 1:goto aa
case 2:default:goto a
}
aA=8866974
aB=int32(*_u8(a,uint32(c)))
if aB!=0{goto af
}
aE=aA
ag:v=aE
w=0
j:bK=Fn37838(m,w)
a=m.M
bL=int32(*_u8(a,uint32(v)))
bM=Fn37838(m,bL)
a=m.M
if bK-bM==0{goto a
}
aF=8578816
aG=int32(*_u8(a,uint32(c)))
if aG!=0{goto ah
}
aJ=aF
ai:x=aJ
y=0
k:bP=Fn37838(m,y)
a=m.M
bQ=int32(*_u8(a,uint32(x)))
bR=Fn37838(m,bQ)
a=m.M
if bP-bR==0{goto d
}
goto a
ae:az=int32(*_u8(a,uint32(c)))
if az==49{goto d
}
if az==121{goto d
}
goto a
af:R=c+1
f=aA
S=2
g=aB
aj:T=int32(*_u8(a,uint32(f)))
if T==0{v=f
w=g
goto j
}
if S==0{v=f
w=g
goto j
}
if g!=T{goto ak
}
al:U=1
aC=f+U
aD=int32(*_u8(a,uint32(R)))
if aD!=0{R=R+U
f=aC
S=S-U
g=aD
goto aj
}
aE=aC
goto ag
ak:bI=Fn37838(m,g)
a=m.M
bJ=Fn37838(m,T)
a=m.M
if bI!=bJ{v=f
w=g
goto j
}
goto al
ah:V=c+1
h=aF
W=2
i=aG
am:X=int32(*_u8(a,uint32(h)))
if X==0{x=h
y=i
goto k
}
if W==0{x=h
y=i
goto k
}
if i!=X{goto an
}
ao:Y=1
aH=h+Y
aI=int32(*_u8(a,uint32(V)))
if aI!=0{V=V+Y
h=aH
W=W-Y
i=aI
goto am
}
aJ=aH
goto ai
an:bN=Fn37838(m,i)
a=m.M
bO=Fn37838(m,X)
a=m.M
if bN!=bO{x=h
y=i
goto k
}
goto ao
B:d=0
goto E
C:aM=aL
goto D
F:o=0
goto f
G:aO=4
bV=Fn13678(m,d+20,aO,8879606,aO)
a=m.M
if bV!=0{bW= *_i32(a,uint32(d)+16)
Z=bW
goto H
}
o=1
goto f
m:b0=Fn37968(m,d+20)
a=m.M
o=base.B2i32(b0!=0)
goto f
I:aP=3
bX=Fn13678(m,d+20,aP,8578816,aP)
a=m.M
if bX!=0{bY= *_i32(a,uint32(d)+16)
aQ=bY
goto J
}
o=1
goto f
ab:aU=1
aa=c+aU
j=aS
ab=aU
k=aT
ap:ac=int32(*_u8(a,uint32(j)))
if ac==0{z=j
A=k
goto i
}
if ab==0{z=j
A=k
goto i
}
if k!=ac{goto aq
}
ar:ad=1
aV=j+ad
aW=int32(*_u8(a,uint32(aa)))
if aW!=0{aa=aa+ad
j=aV
ab=ab-ad
k=aW
goto ap
}
aX=aV
goto ac
aq:b1=Fn37838(m,k)
a=m.M
b2=Fn37838(m,ac)
a=m.M
if b1!=b2{z=j
A=k
goto i
}
goto ar
K:b6= *(*int32)(unsafe.Add(a,_consts[57]))
Fn13876(m,b6,8796595,0)
a=m.M
b7=m.ExcPending
if b7!=0{goto b
}
goto a
M:a2= *(*int32)(unsafe.Add(a,_consts[53]))
if a2==0{goto c
}
ch= *(*int32)(unsafe.Add(a,_consts[54]))
ci= *(*int32)(unsafe.Add(a,_consts[55]))
a3=L
a4=a2
p=ch
q=ci
as:if p&4!=0{goto at
}
cj= *_i32(a,uint32(q)+24)
l=cj
a5=q+32
au:ck=int32(*_u8(a,uint32(q)+8))
if ck==0{D=p
goto l
}
cl= *_i32(a,uint32(b)+20)
af= *_i32(a,uint32(cl))
a6= *_i32(a,uint32(af)+20)
if a6!=0{goto av
}
aw:Fn5324(m,l,l1)
a=m.M
cq=m.ExcPending
if cq!=0{goto b
}
cr= *(*int32)(unsafe.Add(a,_consts[54]))
D=cr
l:bd=a4-1
if bd!=0{a3=l
a4=bd
p=D
q=a5
goto as
}
goto c
L:cb= *_i32(a,uint32(b)+20)
ae= *_i32(a,uint32(cb))
aZ= *_i32(a,uint32(ae)+20)
if aZ==0{goto c
}
cc= *_i32(a,uint32(ae)+8)
cd= *_i32(a,uint32(ae)+16)
B=cd
a0=aZ
ax:ce=int32(*_u8(a,uint32(B+8)))
if ce==6{goto ay
}
az:a1=a0-1
if a1!=0{B=B+(32-cc<<2&16)
a0=a1
goto ax
}
goto c
ay:cf= *_i32(a,uint32(B))
Fn5324(m,cf,l1)
a=m.M
cg=m.ExcPending
if cg!=0{goto b
}
goto az
at:l=a3
a5=q+16
goto au
av:cm= *_i32(a,uint32(af)+8)
cn= *_i32(a,uint32(af)+16)
C=cn
a7=a6
aA:co=int32(*_u8(a,uint32(C+8)))
if co!=6{goto s
}
ag= *_i32(a,uint32(C))
if l==ag{D=p
goto l
}
ah= *_i32(a,uint32(l)+16)
cp= *_i32(a,uint32(ag)+16)
if ah!=cp{goto s
}
ai=0
if ah==ai{am=ai
goto t
}
aj=l+20
ak=ag+20
a8=ah
aB:a9=int32(*_u8(a,uint32(aj)))
ba=int32(*_u8(a,uint32(ak)))
if a9==ba{goto aC
}
am=a9-ba
t:if am==0{D=p
goto l
}
s:bc=a7-1
if bc!=0{C=C+(32-cm<<2&16)
a7=bc
goto aA
}
goto aw
aC:al=1
bb=a8-al
if bb!=0{aj=aj+al
ak=ak+al
a8=bb
goto aB
}
am=ai
goto t
O:ao=bg
bh=r+16
goto P
Q:Fn5324(m,ao,l1)
a=m.M
cw=m.ExcPending
if cw!=0{goto b
}
cx= *(*int32)(unsafe.Add(a,_consts[54]))
bi=cx
goto R
T:cH=Fn13772(m,e)
a=m.M
cI= *_i64(a,uint32(e)+8)
au=cI
goto U
V:H=0
goto o
X:H=0
goto o
h:J=at
goto r
Y:cK=int64(*_u32(a,uint32(s)+20))
if uint64(K)<uint64(cK){goto aD
}
aE:J=0
goto r
aD:cC= *_i32(a,uint32(s)+16)
bs=cC+base.I32_wrap_i64(K)<<4
cD=int32(*_u8(a,uint32(bs)+8))
if cD!=0{at=bs
goto h
}
goto aE
u:at=br
goto h
q:bw= *_i32(a,uint32(I)+12)
if bw!= -1{bv=bw
goto Z
}
goto u
goto u
}
func Fn5452(m*base.Module,l0 int32,l1 int64,l2 int32)int32{a:=m.M
var n,K,L,N,l,b,O,p,P,q,Q,R,S,o,d,e int32
var T,r,U,s,V,t,W,u,X,v,w,Y,x,Z,y,aa int32
var ab,ac,ad,z,ae,A,af,ag,B,ah,ai,C,aj,f,g,ak int32
var D,al,am,E,an,ao,F,ap,h,i,aq,G,ar,j,k,as int32
var H,at,c int32
var I,J int64
n=0
K=m.G0
L=m.G4
if K-L<65536{goto d
}
N=m.G0
l=N-16
m.G0=l
b= *_i32(a,uint32(l0)+4)
if 21<uint64(l1){goto e
}
switch base.I32_wrap_i64(l1)-1{case 0,1,2,7,8,9,10,11,12,14,15,16,17,18:c=n
goto c
case 3:goto f
case 4:goto g
case 5:goto h
case 6:goto i
case 13:goto j
case 19:goto k
case 20:goto l
default:}
w=2
Y=int32(*_u8(a,uint32(l0)+16))
if Y&w!=0{goto m
}
x=w
n: *_i32(a,uint32(l2)+8)=x
a:c=1
c:m.G0=l+16
return c
d:base.Wasm_trap_unreachable()
for{}
e:I=l1-1000
if 14<uint64(I){c=n
goto c
}
switch base.I32_wrap_i64(I)-1{case 0:goto o
case 1,2,3,4,5,6,7,8,9,10,11,12:c=n
goto c
case 13:goto p
default:}
O=int32(*_u8(a,uint32(b)+4))
if O&4!=0{goto q
}
p=2
r: *_i32(a,uint32(l2)+8)=p
goto a
p:Q= *_i32(a,uint32(b))
R= *_i32(a,uint32(Q))
S= *_i32(a,uint32(R)+724)
o= *_i32(a,uint32(S)+56)
if o!=0{goto s
}
s=1
*_i32(a,uint32(l2)+8)=s
c=s
goto c
o:P=int32(*_u8(a,uint32(b)+4))
if P&32!=0{goto t
}
q=2
u: *_i32(a,uint32(l2)+8)=q
goto a
q:p=3
goto r
t:q=3
goto u
s:d=Fn37997(m,o)
a=m.M
e=Fn11462(m,(d+28)&-8)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
r=e+20
if d!=0{goto v
}
w: *_i32(a,uint32(l2)+8)=262
*_i32(a,uint32(l2))=e
U=0
*_u8(a,uint32(d+r))=uint8(U)
goto a
b:return 0
v:base.MemoryCopy(m,r,o,d)
goto w
g:j=Fn37997(m,9432956)
a=m.M
k=Fn11462(m,(j+28)&-8)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
*_i32(a,uint32(k)+16)=j
*_i64(a,uint32(k)+8)=0
*_i64(a,uint32(k))=94489280513
H=k+20
if j!=0{goto x
}
y: *_i32(a,uint32(l2)+8)=262
*_i32(a,uint32(l2))=k
at=0
*_u8(a,uint32(j+H))=uint8(at)
goto a
f:am= *_i32(a,uint32(b))
E= *_i32(a,uint32(am))
an= *_i32(a,uint32(E)+864)
ao= *_i32(a,uint32(an)+92)
F=m.T0[ao].(func(*base.Module,int32)int32)(m,E)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
h=Fn37997(m,F)
a=m.M
i=Fn11462(m,(h+28)&-8)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
*_i32(a,uint32(i)+16)=h
*_i64(a,uint32(i)+8)=0
*_i64(a,uint32(i))=94489280513
G=i+20
if h!=0{goto z
}
A: *_i32(a,uint32(l2)+8)=262
*_i32(a,uint32(l2))=i
ar=0
*_u8(a,uint32(h+G))=uint8(ar)
goto a
i:ag= *_i32(a,uint32(b))
B= *_i32(a,uint32(ag))
ah= *_i32(a,uint32(B)+864)
ai= *_i32(a,uint32(ah)+100)
C=m.T0[ai].(func(*base.Module,int32)int32)(m,B)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
f=Fn37997(m,C)
a=m.M
g=Fn11462(m,(f+28)&-8)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
*_i32(a,uint32(g)+16)=f
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
D=g+20
if f!=0{goto B
}
C: *_i32(a,uint32(l2)+8)=262
*_i32(a,uint32(l2))=g
al=0
*_u8(a,uint32(f+D))=uint8(al)
goto a
h:Z= *_i32(a,uint32(b))
y= *_i32(a,uint32(Z))
aa= *_i32(a,uint32(y)+864)
ab= *_i32(a,uint32(aa)+96)
ac=m.T0[ab].(func(*base.Module,int32,int32)int32)(m,y,l+12)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
if ac==0{goto D
}
Fn5440(m,l0,0,9124145,536)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
c= -1
goto c
l:X=int32(*_u8(a,uint32(b)+4))
*_i32(a,uint32(l2)+8)=4
v=1
if X&v!=0{goto E
}
J=536870912
F: *_i64(a,uint32(l2))=J
c=v
goto c
k:W=int32(*_u8(a,uint32(b)+4))
if W&8!=0{goto G
}
u=2
H: *_i32(a,uint32(l2)+8)=u
goto a
j:V=int32(*_u8(a,uint32(b)+4))
if V&16!=0{goto I
}
t=2
J: *_i32(a,uint32(l2)+8)=t
goto a
I:t=3
goto J
G:u=3
goto H
E:J=1073741824
goto F
m:x=3
goto n
D:z= *_i32(a,uint32(l)+12)
*_i32(a,uint32(l2))=z
ae= *_i32(a,uint32(z)+4)
if ae&64!=0{goto K
}
A=262
L: *_i32(a,uint32(l2)+8)=A
goto a
K:A=6
goto L
B:base.MemoryCopy(m,D,C,f)
goto C
z:base.MemoryCopy(m,G,F,h)
goto A
x:base.MemoryCopy(m,H,int32(9432956),j)
goto y
}
func Fn5755(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,b,t,u,v,h,w,x,c,i,y,z,A,B,C,D int32
var E,F,j,G,k,H,I,J,K,L,N,O,l,n,e,o int32
var P,Q,R,p,S,T,U,f,d,V,W,q,X,Y,Z,g int32
var aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao,ap int32
var aq,ar,as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD,r,aE int32
var aF,aG,aH,aI,aJ,aK,aL,aM,aN int32
var aO int64
_,_,_,_,_,_,_,_=z,E,ag,ao,at,aC,aF,aL
s=m.G0
b=s-192
m.G0=b
*_i32(a,uint32(b)+104)=0
t= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+48)=b+108
*_i32(a,uint32(b)+52)=b+104
u=Fn11538(m,t,9198469,b+48)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u== -1{goto b
}
h= *_i32(a,uint32(l0)+16)
w= *_i32(a,uint32(h)+20)
x= *_i32(a,uint32(w))
c=h-x
i= *_i32(a,uint32(c))
if i==0{goto g
}
B=int32(*(*uint8)(unsafe.Add(a,_consts[59])))
if B!=1{goto c
}
C=int32(*_u8(a,uint32(i)+268))
if C&128!=0{goto c
}
D= *(*int32)(unsafe.Add(a,_consts[60]))
E=Fn11991(m,D,0,8843441,0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
b:m.G0=b+192
return
a:return
g:y= *(*int32)(unsafe.Add(a,_consts[58]))
z=Fn11991(m,y,0,8520894,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
c:j= *_i32(a,uint32(b)+108)
*_i32(a,uint32(b)+64)=j
G= *_i32(a,uint32(j)+4)
*_i64(a,uint32(b)+80)=12288
*_i32(a,uint32(b)+88)=4
if G&64!=0{goto h
}
k=262
i: *_i32(a,uint32(b)+72)=k
H= *(*int32)(unsafe.Add(a,_consts[61]))
I=Fn11548(m,b+168,H,2,b- -64,0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I!=0{goto b
}
K= *(*int32)(unsafe.Add(a,_consts[62]))
L=Fn11548(m,b+152,K,1,b+168,0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn13803(m,b+168)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if L!=0{goto b
}
l=b+152
n=0
e= *_i32(a,uint32(b)+104)
if e==n{f=l
d=n
goto d
}
o=0
P= *_i32(a,uint32(e)+16)
if P==o{f=l
d=o
goto d
}
Q= *_i32(a,uint32(b)+160)
*_i32(a,uint32(b)+72)=Q
aO= *_i64(a,uint32(b)+152)
*_i64(a,uint32(b)+64)=aO
*_i32(a,uint32(b)+80)=e
R= *_i32(a,uint32(e)+4)
if R&64!=0{goto j
}
p=262
k: *_i32(a,uint32(b)+88)=p
S= *(*int32)(unsafe.Add(a,_consts[63]))
T=Fn11548(m,b+136,S,2,b- -64,0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T!=0{goto l
}
f=b+136
d=1
d:V=Fn13254(m)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=V
*_i32(a,uint32(b)+112)=c
q=0
*_i32(a,uint32(b)+132)=q
*_i32(a,uint32(b)+124)=l1
X= *_i32(a,uint32(b)+108)
*_i32(a,uint32(b)+120)=X
Y= *_i32(a,uint32(f))
Z= *_i32(a,uint32(Y)+16)
*_i32(a,uint32(b)+116)=Z
g=Fn11160(m,q)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(b)+128)=g
if g==0{goto m
}
ai= *_i32(a,uint32(c))
aj=int32(*_u8(a,uint32(ai)+269))
if aj&1==0{goto e
}
ak=Fn5895(m,c)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak!= -1{goto e
}
Fn13803(m,b+152)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if d!=0{goto n
}
o:ao=Fn11207(m,g,3)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *_i32(a,uint32(c))
ar= *_i32(a,uint32(aq))
*_i32(a,uint32(b)+32)=ar
as= *(*int32)(unsafe.Add(a,_consts[64]))
at=Fn11991(m,as,0,8889906,b+32)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto b
h:k=6
goto i
l:Fn13803(m,b+152)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
goto b
j:p=6
goto k
m:Fn13803(m,b+152)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if d!=0{goto p
}
q:ad= *_i32(a,uint32(c))
ae= *_i32(a,uint32(ad))
*_i32(a,uint32(b))=ae
af= *(*int32)(unsafe.Add(a,_consts[64]))
ag=Fn11991(m,af,0,8944457,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto b
p:Fn13803(m,b+136)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto q
e:av=Fn8446(m,f,4333,b+112)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
Fn13803(m,b+152)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if av==0{goto r
}
if d!=0{goto s
}
f:aK= *_i32(a,uint32(b)+128)
aL=Fn11207(m,aK,3)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto b
n:Fn13803(m,b+136)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto o
r:if d!=0{goto t
}
u:az= *_i32(a,uint32(c))
aA= *_i32(a,uint32(b)+128)
*_i32(a,uint32(az)+224)=aA
aB= *_i32(a,uint32(c))
aC=Fn5833(m,aB,b+188)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
r= *_i32(a,uint32(b)+188)
if r==0{goto b
}
*_i32(a,uint32(b)+16)=r
aE= *(*int32)(unsafe.Add(a,_consts[64]))
aF=Fn11991(m,aE,0,8635152,b+16)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH= *_i32(a,uint32(b)+188)
Fn11415(m,aH)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto b
t:Fn13803(m,b+136)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto u
s:Fn13803(m,b+136)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto f
goto f
}
func Fn5773(m*base.Module,l0 int32,l1 int32){a:=m.M
var w,b,f,x,y,c,g,z,A,B,h,i,C,D,E,F int32
var j,G,H,I,J,K,L,N,d,O,P,k,Q,l,R,S int32
var T,U,V,n,W,X,Y,Z,aa,ab,ac,ad,ae,af,o,e int32
var ag,ah,ai,aj,ak,al,am,an,ao,ap,aq,p,ar,q,as,at int32
var au,av,aw,ax,ay,az,aA,aB,aC,r,aD,aE,aF,s,aG,aH int32
var aI,aJ,t,aK,aL,aM,u,aN,aO,aP,aQ,aR int32
var v int64
_,_,_,_,_,_,_,_,_,_,_,_=A,E,G,I,ae,ak,an,at,ay,aI,aL,aO
w=m.G0
b=w-144
m.G0=b
*_i64(a,uint32(b)+120)= -1
f= *_i32(a,uint32(l0)+16)
x= *_i32(a,uint32(f)+20)
y= *_i32(a,uint32(x))
c=f-y
g= *_i32(a,uint32(c))
if g==0{goto h
}
h=int32(*_u16(a,uint32(g)+268))
i=h&128
C=int32(*(*uint8)(unsafe.Add(a,_consts[59])))
if C!=1{goto d
}
if i!=0{goto d
}
D= *(*int32)(unsafe.Add(a,_consts[60]))
E=Fn11991(m,D,0,8408147,0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
b:m.G0=b+144
return
h:z= *(*int32)(unsafe.Add(a,_consts[58]))
A=Fn11991(m,z,0,8520894,0)
a=m.M
B=m.ExcPending
if B==0{goto b
}
a:return
d:if i!=0{goto i
}
K= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+116)=b+120
*_i32(a,uint32(b)+112)=b+132
L=Fn11534(m,K,8784310,b+112)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L==0{goto j
}
aA= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+96)=b+136
aB=Fn11538(m,aA,9223099,b+96)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if aB!=0{goto b
}
r= *_i32(a,uint32(c))
aD=int32(*_u8(a,uint32(r)+269))
if aD&1==0{t=r
goto e
}
aE=Fn5895(m,c)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
s= *_i32(a,uint32(c))
if aE!= -1{t=s
goto e
}
aG= *_i32(a,uint32(s))
*_i32(a,uint32(b)+80)=aG
aH= *(*int32)(unsafe.Add(a,_consts[64]))
aI=Fn11991(m,aH,0,8889906,b+80)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto b
i:j= *(*int32)(unsafe.Add(a,_consts[60]))
if h&64!=0{goto k
}
I=Fn11991(m,j,0,8878747,0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto b
k:G=Fn11991(m,j,0,8878393,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto b
j:d=Fn12010(m)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(b)+48)=d
Fn13870(m,8192,9045166,b+48)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
k= *_i32(a,uint32(d)+4)
if k&64!=0{goto c
}
Q= *_i32(a,uint32(d))
l=Q-1
*_i32(a,uint32(d))=l
if l!=0{goto c
}
if k&128!=0{goto l
}
Fn11415(m,d)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
c:S= *(*int32)(unsafe.Add(a,_consts[3]))
if S!=0{goto b
}
T= *_i32(a,uint32(b)+132)
U= *(*int32)(unsafe.Add(a,_consts[65]))
V= *(*int32)(unsafe.Add(a,_consts[66]))
n=Fn13506(m,T,8783558,U,V)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if n!=0{goto m
}
ax= *(*int32)(unsafe.Add(a,_consts[60]))
ay=Fn11991(m,ax,0,8781921,0)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto b
l:Fn38023(m,d)
a=m.M
goto c
m:X= *_i32(a,uint32(c))
Y=int32(*_u8(a,uint32(X)+269))
if Y&1==0{goto f
}
Z=Fn5895(m,c)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z!= -1{goto f
}
ab= *_i32(a,uint32(c))
ac= *_i32(a,uint32(ab))
*_i32(a,uint32(b)+32)=ac
ad= *(*int32)(unsafe.Add(a,_consts[64]))
ae=Fn11991(m,ad,0,8889906,b+32)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto b
f:v= *_i64(a,uint32(b)+120)
if v<=0{goto n
}
o=base.I32_wrap_i64(v)
o:e=Fn11229(m,n,o)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if e==0{goto p
}
am= *_i32(a,uint32(c))
an=Fn5832(m,am,e,0,b+140)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap=int32(*_u8(a,uint32(e)+4))
if ap&64!=0{goto g
}
aq= *_i32(a,uint32(e))
p=aq-1
*_i32(a,uint32(e))=p
if p!=0{goto g
}
Fn11415(m,e)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
g:q= *_i32(a,uint32(b)+140)
if q!=0{goto q
}
r: *_i32(a,uint32(l1)+8)=3
goto b
n:o= -1
goto o
p:ah= *_i32(a,uint32(c))
ai= *_i32(a,uint32(ah))
*_i32(a,uint32(b))=ai
aj= *(*int32)(unsafe.Add(a,_consts[64]))
ak=Fn11991(m,aj,0,9595863,b)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto b
q: *_i32(a,uint32(b)+16)=q
as= *(*int32)(unsafe.Add(a,_consts[64]))
at=Fn11991(m,as,0,8635152,b+16)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av= *_i32(a,uint32(b)+140)
Fn11415(m,av)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto r
e:aK= *_i32(a,uint32(b)+136)
aL=Fn5832(m,t,aK,0,b+140)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
u= *_i32(a,uint32(b)+140)
if u==0{*_i32(a,uint32(l1)+8)=3
goto b
}
*_i32(a,uint32(b)+64)=u
aN= *(*int32)(unsafe.Add(a,_consts[64]))
aO=Fn11991(m,aN,0,8635152,b- -64)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ= *_i32(a,uint32(b)+140)
Fn11415(m,aQ)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
goto b
goto b
}
func Fn6086(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,X,c,Y,Z,b,aa,ab,ac,ad,ae,af,ag,d,x,ah int32
var y,ai,z,aj,A,B,C,D,ak,j,E,al,F,am,an,h int32
var G,ao,ap,H,aq,I,ar,as,q,e,k,at,J,au,K,av int32
var aw,ax,r,L,ay,az,aA,aB,N,aC,aD,aE,l,aF,O,P int32
var s,f,t,i,Q,u,R,S,n,o,T,U,aG,aH,aI,v int32
var aJ,aK,g,aL,aM,V,aN,w,aO,W,aP int32
_,_=ab,aD
p=0
X=m.G0
c=X-16
m.G0=c
*_i32(a,uint32(c)+8)=p
Y=int32(*_u8(a,uint32(l0)+24))
if Y==8{goto g
}
h:aa= *(*int32)(unsafe.Add(a,_consts[67]))
ab=Fn11970(m,aa,8421528,0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
i: *_i32(a,uint32(l1)+8)=2
b:m.G0=c+16
return
j:ag=m.G0
d=ag-16
m.G0=d
*_i32(a,uint32(d)+8)=0
*_i64(a,uint32(d))=0
x=1
ah= *_i32(a,uint32(l0)+28)
if ah!=x{goto k
}
z=l0+48
aj=int32(*_u8(a,uint32(l0)+56))
if aj==7{goto l
}
A=6
B=z
C=9
D=1
m:Fn11503(m,C,D,0,A,B)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
q= -1
d:m.G0=d+16
if q== -1{goto n
}
e= *_i32(a,uint32(c)+4)
k= *_i32(a,uint32(c))
at=int32(*_u8(a,uint32(b)+148))
if at&2!=0{goto o
}
ay=Fn6489(m,b,k,e)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if 0<=ay{goto e
}
Fn11415(m,k)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
p:ad=Fn6590(m,b)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if 0<=ad{goto j
}
Fn6055(m,b)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto i
g:Z= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(Z-8))
if b!=0{goto p
}
goto h
a:return
l:j= *_i32(a,uint32(z))
E= *_i32(a,uint32(j)+24)
if E==0{q= -1
goto d
}
Fn6483(m,d,E,9195952,4)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
F= *_i32(a,uint32(j)+20)
if F!=0{goto q
}
r:ar= *_i32(a,uint32(d))
*_i32(a,uint32(c))=ar
as= *_i32(a,uint32(d)+4)
*_i32(a,uint32(c+4))=as
q=0
goto d
k:y=1
Fn11502(m,y,y)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
A=p
B=p
C=x
D=0
goto m
q:am= *_i32(a,uint32(j)+8)
an= *_i32(a,uint32(j)+16)
h=an
G=F
s:ao=int32(*_u8(a,uint32(h+8)))
switch ao{case 0:goto t
default:H=h
case 10:goto u
}
v:Fn6527(m,d,H,b,0)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
t:I=G-1
if I!=0{h=h+(32-am<<2&16)
G=I
goto s
}
goto r
u:ap= *_i32(a,uint32(h))
H=ap+8
goto v
n: *_i32(a,uint32(l1)+8)=2
goto b
e:Fn11415(m,k)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
N=int32(*_u16(a,uint32(b)+148))
if N==0{goto w
}
if N&2!=0{goto f
}
l=Fn6501(m,b,c+12)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if l!=0{goto x
}
y: *_i32(a,uint32(l1)+8)=2
goto b
o:J= *_i32(a,uint32(b)+164)
if J!=0{goto z
}
A:Fn13748(m,b+164,e)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw= *_i32(a,uint32(b)+164)
ax= *_i32(a,uint32(b)+168)
r=ax
L=aw
B:if e!=0{goto C
}
D: *_i32(a,uint32(b)+168)=e+r
goto e
z:au= *_i32(a,uint32(b)+172)
K= *_i32(a,uint32(b)+168)
if uint32(e)<uint32(au-K){r=K
L=J
goto B
}
goto A
C:base.MemoryCopy(m,r+L,k,e)
goto D
w:aC= *_i32(a,uint32(c)+8)
aD=Fn6497(m,l0,l1,b,0,aC)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto b
f:aI= *_i32(a,uint32(c)+8)
v=Fn6595(m,b)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
*_i32(a,uint32(v)+8)=aI
*_i32(a,uint32(v))=4584
aK=int32(*_u8(a,uint32(b)+200))
*_u8(a,uint32(v)+4)=uint8(aK)
g= *_i32(a,uint32(l0)+16)
aL=int32(*_u8(a,uint32(l0)+24))
if aL!=10{goto E
}
w= *_i32(a,uint32(g)+8)
aO= *_i32(a,uint32(g)+12)
W= *_i32(a,uint32(g)+16)
*_i32(a,uint32(l1)+8)=W
*_i32(a,uint32(l1)+4)=aO
*_i32(a,uint32(l1))=w
if W&65280==0{goto b
}
aP= *_i32(a,uint32(w))
*_i32(a,uint32(w))=aP+1
goto b
x:O=9314852
P=int32(*_u8(a,uint32(l)))
if P==0{goto F
}
s=l+1
f=O
t=6
i=P
G:Q=int32(*_u8(a,uint32(f)))
if i!=Q{n=f
o=i
goto c
}
if Q==0{n=f
o=i
goto c
}
if t==0{n=f
o=i
goto c
}
u=1
R=f+u
S=int32(*_u8(a,uint32(s)))
if S!=0{s=s+u
f=R
t=t-u
i=S
goto G
}
n=R
o=0
c:T=n
U=o
H:aG=int32(*_u8(a,uint32(T)))
Fn11415(m,l)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if U-aG==0{goto f
}
goto y
F:T=O
U=0
goto H
E:aM= *_i32(a,uint32(l0)+20)
V= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=V
*_i32(a,uint32(l1)+4)=aM
*_i32(a,uint32(l1))=g
if V&65280==0{goto b
}
aN= *_i32(a,uint32(g))
*_i32(a,uint32(g))=aN+1
goto b
}
func Fn6365(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var j,k,bG,bH,l,bI,bJ,bK,bL,ah,bM,bN int64
var ai,bO,p,aj,ak,bP,al,am,e,bQ,bR,c,an,bS,bT,b int32
var bU,ao,ap,q,r,aq,bV,ar,bW,as,s,at,t,bX,bY,bZ int32
var au,av,u,v,aw,b0,ax,b1,ay,w,az,x,b2,h,aA,b3 int32
var b4,aB,b5,aC,b6,aD,aE,n,b7,aF,y,f,i,aG,b8,b9 int32
var aH,ca,aI,cb,aJ,aK,o,cc,aL,z,g,cd,ce,cf,cg,ch int32
var aM,ci,cj,aN,aO,A,B,aP,ck,aQ,cl,aR,C,aS,D,cm int32
var aT,cn,aU,aV,E,F,aW,co,aX,cp,aY,G,aZ,H,a0,cq int32
var a1,a2,I,J,a3,cr,a4,cs,a5,K,a6,L,a7,ct,a8,a9 int32
var N,O,ba,cu,bb,cv,bc,P,bd,Q,be,cw,cx,cy,d,bf int32
var bg,bh,R,S,bi,cz,bj,cA,bk,T,bl,U,cB,cC,bm,bn int32
var bo,V,W,bp,cD,bq,cE,br,X,bs,Y,cF,cG,bt,bu,Z int32
var aa,bv,cH,bw,cI,bx,ab,by,ac,cJ,cK,bz,bA,ad,ae,bB int32
var cL,bC,cM,bD,af,bE,ag,cN,bF int32
j=0
*_i64(a,uint32(l0)+24)=j
*_i64(a,uint32(l0)+16)=j
*_i64(a,uint32(l0)+8)=j
*_i64(a,uint32(l0))=j
if l1==0{goto c
}
ai=int32(*_u8(a,uint32(l1)+8))
if ai!=7{goto B
}
p= *_i32(a,uint32(l1))
aj= *_i32(a,uint32(p)+20)
if aj==0{goto c
}
ak=l2&2
bP= *_i32(a,uint32(p)+16)
al=0
am=aj
e=bP
C:bQ=int32(*_u8(a,uint32(p)+8))
if bQ&4!=0{goto D
}
bR= *_i32(a,uint32(e)+24)
c=bR
an=e+32
E:bS=int32(*_u8(a,uint32(e)+8))
switch bS{case 0:goto a
default:b=e
case 10:goto F
}
G:if c!=0{goto H
}
cy=int32(*_u8(a,uint32(b)+8))
if cy!=6{goto a
}
d= *_i32(a,uint32(b))
if l2&4==0{goto e
}
bf= *_i32(a,uint32(d)+16)
if bf==7{goto I
}
bm=bf
J:if bm!=5{goto e
}
bn=d+20
bo=9174705
if bn==bo{goto K
}
V=bn
W=bo
bp=5
L:cD=int32(*_u8(a,uint32(V)))
bq=int32(*_u8(a,uint32(cD)+uint32(_consts[68])))
cE=int32(*_u8(a,uint32(W)))
br=int32(*_u8(a,uint32(cE)+uint32(_consts[68])))
if bq==br{goto M
}
Y=bq-br
l:if Y!=0{goto e
}
cF=256
*_u16(a,uint32(l0)+1)=uint16(cF)
a:bF=am-1
if bF!=0{al=c
am=bF
e=an
goto C
}
c:return
B:if l2&2==0{goto c
}
if ai!=3{goto c
}
bO=1
*_u8(a,uint32(l0))=uint8(bO)
return
D:c=al
an=e+16
goto E
F:bT= *_i32(a,uint32(e))
b=bT+8
goto G
H:if ak==0{goto f
}
bU= *_i32(a,uint32(c)+16)
if bU!=10{goto f
}
ao=c+20
ap=9220026
if ao==ap{goto N
}
q=ao
r=ap
aq=10
O:bV=int32(*_u8(a,uint32(q)))
ar=int32(*_u8(a,uint32(bV)+uint32(_consts[68])))
bW=int32(*_u8(a,uint32(r)))
as=int32(*_u8(a,uint32(bW)+uint32(_consts[68])))
if ar==as{goto P
}
t=ar-as
m:if t!=0{goto f
}
bX=Fn13668(m,b)
a=m.M
bY=m.ExcPending
if bY!=0{goto b
}
*_u8(a,uint32(l0))=uint8(bX)
goto a
f:if l2&16==0{goto d
}
bZ= *_i32(a,uint32(c)+16)
if bZ!=5{goto d
}
au=c+20
av=9193385
if au==av{goto Q
}
u=au
v=av
aw=5
R:b0=int32(*_u8(a,uint32(u)))
ax=int32(*_u8(a,uint32(b0)+uint32(_consts[68])))
b1=int32(*_u8(a,uint32(v)))
ay=int32(*_u8(a,uint32(b1)+uint32(_consts[68])))
if ax==ay{goto S
}
x=ax-ay
n:if x!=0{goto d
}
b2=int32(*_u8(a,uint32(b)+8))
if b2!=7{goto d
}
h= *_i32(a,uint32(b))
k=0
aA=0
b3=int32(*_u8(a,uint32(h)+8))
if b3&4!=0{goto T
}
aC= *_i32(a,uint32(h)+16)
b6= *_i32(a,uint32(h)+12)
aD= *_i32(a,uint32(aC+(b6|base.I32_wrap_i64(k))<<2))
if aD== -1{y=aA
goto g
}
aE=aD
U:n=aE+aC
bH= *_i64(a,uint32(n)+16)
if bH!=k{goto o
}
b7= *_i32(a,uint32(n)+24)
if b7!=0{goto o
}
f=n
p:if f==0{goto q
}
i= *_i32(a,uint32(b))
l=1
aG=0
b8=int32(*_u8(a,uint32(i)+8))
if b8&4!=0{goto V
}
aI= *_i32(a,uint32(i)+16)
cb= *_i32(a,uint32(i)+12)
aJ= *_i32(a,uint32(aI+(cb|base.I32_wrap_i64(l))<<2))
if aJ== -1{z=aG
goto h
}
aK=aJ
W:o=aK+aI
bJ= *_i64(a,uint32(o)+16)
if bJ!=l{goto r
}
cc= *_i32(a,uint32(o)+24)
if cc!=0{goto r
}
g=o
s:if g==0{goto q
}
cd=1
*_u8(a,uint32(l0)+8)=uint8(cd)
ce=int32(*_u8(a,uint32(f)+8))
if ce==4{goto X
}
bL=Fn13641(m,f,0)
a=m.M
cf=m.ExcPending
if cf!=0{goto b
}
ah=bL
Y: *_i64(a,uint32(l0)+16)=ah
cg=int32(*_u8(a,uint32(g)+8))
if cg==4{goto Z
}
bN=Fn13641(m,g,0)
a=m.M
ch=m.ExcPending
if ch!=0{goto b
}
*_i64(a,uint32(l0)+24)=bN
goto a
N:t=0
goto m
aa:t=0
goto m
P:s=1
at=aq-s
if at!=0{q=q+s
r=r+s
aq=at
goto O
}
goto aa
b:return
d:if l2&64==0{goto a
}
cj= *_i32(a,uint32(c)+16)
if cj!=9{goto a
}
aN=c+20
aO=9292668
if aN==aO{goto ab
}
A=aN
B=aO
aP=9
ac:ck=int32(*_u8(a,uint32(A)))
aQ=int32(*_u8(a,uint32(ck)+uint32(_consts[68])))
cl=int32(*_u8(a,uint32(B)))
aR=int32(*_u8(a,uint32(cl)+uint32(_consts[68])))
if aQ==aR{goto ad
}
D=aQ-aR
t:if D!=0{goto a
}
cm=int32(*_u8(a,uint32(b)+8))
if cm!=6{goto a
}
aT= *_i32(a,uint32(b))
cn= *_i32(a,uint32(aT)+16)
if cn!=3{goto i
}
aU=aT+20
aV=9252758
if aU==aV{goto ae
}
E=aU
F=aV
aW=3
af:co=int32(*_u8(a,uint32(E)))
aX=int32(*_u8(a,uint32(co)+uint32(_consts[68])))
cp=int32(*_u8(a,uint32(F)))
aY=int32(*_u8(a,uint32(cp)+uint32(_consts[68])))
if aX==aY{goto ag
}
H=aX-aY
u:if H==0{goto j
}
a0= *_i32(a,uint32(b))
cq= *_i32(a,uint32(a0)+16)
if cq!=3{goto i
}
a1=a0+20
a2=9249447
if a1==a2{goto ah
}
I=a1
J=a2
a3=3
ai:cr=int32(*_u8(a,uint32(I)))
a4=int32(*_u8(a,uint32(cr)+uint32(_consts[68])))
cs=int32(*_u8(a,uint32(J)))
a5=int32(*_u8(a,uint32(cs)+uint32(_consts[68])))
if a4==a5{goto aj
}
L=a4-a5
v:if L==0{goto j
}
a7= *_i32(a,uint32(b))
ct= *_i32(a,uint32(a7)+16)
if ct!=3{goto i
}
a8=a7+20
a9=9176236
if a8==a9{goto ak
}
N=a8
O=a9
ba=3
al:cu=int32(*_u8(a,uint32(N)))
bb=int32(*_u8(a,uint32(cu)+uint32(_consts[68])))
cv=int32(*_u8(a,uint32(O)))
bc=int32(*_u8(a,uint32(cv)+uint32(_consts[68])))
if bb==bc{goto am
}
Q=bb-bc
w:if Q==0{goto j
}
i:be=0
Fn10898(m,be,2,9575809,be)
a=m.M
cw=m.ExcPending
if cw!=0{goto b
}
goto a
Q:x=0
goto n
an:x=0
goto n
S:w=1
az=aw-w
if az!=0{u=u+w
v=v+w
aw=az
goto R
}
goto an
q:aM=0
Fn10898(m,aM,2,8538371,aM)
a=m.M
ci=m.ExcPending
if ci!=0{goto b
}
goto a
g:f=y
goto p
T:bG=int64(*_u32(a,uint32(h)+20))
if uint64(k)<uint64(bG){goto ao
}
ap:f=0
goto p
ao:b4= *_i32(a,uint32(h)+16)
aB=b4+base.I32_wrap_i64(k)<<4
b5=int32(*_u8(a,uint32(aB)+8))
if b5!=0{y=aB
goto g
}
goto ap
aq:y=aA
goto g
o:aF= *_i32(a,uint32(n)+12)
if aF!= -1{aE=aF
goto U
}
goto aq
h:g=z
goto s
V:bI=int64(*_u32(a,uint32(i)+20))
if uint64(l)<uint64(bI){goto ar
}
as:g=0
goto s
ar:b9= *_i32(a,uint32(i)+16)
aH=b9+base.I32_wrap_i64(l)<<4
ca=int32(*_u8(a,uint32(aH)+8))
if ca!=0{z=aH
goto h
}
goto as
at:z=aG
goto h
r:aL= *_i32(a,uint32(o)+12)
if aL!= -1{aK=aL
goto W
}
goto at
X:bK= *_i64(a,uint32(f))
ah=bK
goto Y
Z:bM= *_i64(a,uint32(g))
*_i64(a,uint32(l0)+24)=bM
goto a
ab:D=0
goto t
au:D=0
goto t
ad:C=1
aS=aP-C
if aS!=0{A=A+C
B=B+C
aP=aS
goto ac
}
goto au
j:cx= *_i32(a,uint32(b))
*_i32(a,uint32(l0)+4)=cx
goto a
ae:H=0
goto u
av:H=0
goto u
ag:G=1
aZ=aW-G
if aZ!=0{E=E+G
F=F+G
aW=aZ
goto af
}
goto av
ah:L=0
goto v
aw:L=0
goto v
aj:K=1
a6=a3-K
if a6!=0{I=I+K
J=J+K
a3=a6
goto ai
}
goto aw
ak:Q=0
goto w
ax:Q=0
goto w
am:P=1
bd=ba-P
if bd!=0{N=N+P
O=O+P
ba=bd
goto al
}
goto ax
e:if l2&8==0{goto k
}
cG= *_i32(a,uint32(d)+16)
if cG!=3{goto k
}
bt=d+20
bu=9179105
if bt==bu{goto ay
}
Z=bt
aa=bu
bv=3
az:cH=int32(*_u8(a,uint32(Z)))
bw=int32(*_u8(a,uint32(cH)+uint32(_consts[68])))
cI=int32(*_u8(a,uint32(aa)))
bx=int32(*_u8(a,uint32(cI)+uint32(_consts[68])))
if bw==bx{goto aA
}
ac=bw-bx
x:if ac!=0{goto k
}
cJ=1
*_u8(a,uint32(l0)+3)=uint8(cJ)
goto a
I:bg=d+20
bh=9295684
if bg==bh{goto aB
}
R=bg
S=bh
bi=7
aC:cz=int32(*_u8(a,uint32(R)))
bj=int32(*_u8(a,uint32(cz)+uint32(_consts[68])))
cA=int32(*_u8(a,uint32(S)))
bk=int32(*_u8(a,uint32(cA)+uint32(_consts[68])))
if bj==bk{goto aD
}
U=bj-bk
y:if U==0{goto aE
}
cC= *_i32(a,uint32(d)+16)
bm=cC
goto J
aB:U=0
goto y
aF:U=0
goto y
aD:T=1
bl=bi-T
if bl!=0{R=R+T
S=S+T
bi=bl
goto aC
}
goto aF
aE:cB=1
*_u16(a,uint32(l0)+1)=uint16(cB)
goto a
K:Y=0
goto l
aG:Y=0
goto l
M:X=1
bs=bp-X
if bs!=0{V=V+X
W=W+X
bp=bs
goto L
}
goto aG
k:if ak==0{goto a
}
cK= *_i32(a,uint32(d)+16)
if cK!=10{goto a
}
bz=d+20
bA=9220026
if bz==bA{goto aH
}
ad=bz
ae=bA
bB=10
aI:cL=int32(*_u8(a,uint32(ad)))
bC=int32(*_u8(a,uint32(cL)+uint32(_consts[68])))
cM=int32(*_u8(a,uint32(ae)))
bD=int32(*_u8(a,uint32(cM)+uint32(_consts[68])))
if bC==bD{goto aJ
}
ag=bC-bD
z:if ag!=0{goto a
}
cN=1
*_u8(a,uint32(l0))=uint8(cN)
goto a
ay:ac=0
goto x
aK:ac=0
goto x
aA:ab=1
by=bv-ab
if by!=0{Z=Z+ab
aa=aa+ab
bv=by
goto az
}
goto aK
aH:ag=0
goto z
A:ag=0
goto z
aJ:af=1
bE=bB-af
if bE!=0{ad=ad+af
ae=ae+af
bB=bE
goto aI
}
goto A
goto A
}
func Fn6618(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,I,b,J,K,L,N,O,s,P,j,c,t,Q,u,R int32
var S,v,f,T,w,k,x,y,U,z,V,W,X,d,A,Y int32
var B,Z,h,aa,l,ab,C,D,ac,ad,ae,af,n,ag,ah,ai int32
var E,o,p,g,aj,ak,al,am,an,ao,e,F,G,H,ap,aq int32
var ar,as,q,at,au,av,r int32
var aw,ax,ay,az,aA int64
_=X
i=0
I=m.G0
b=I-336
m.G0=b
base.MemoryFill(m,b- -64,i,int32(255))
J=int32(*_u8(a,uint32(l1)))
if J!=0{r=i
goto d
}
aw=Fn13411(m,9065975,29)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if aw==0{r=i
goto d
}
ax=Fn13411(m,8929966,28)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
ay=Fn13411(m,8595440,26)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
az=Fn13411(m,8913344,25)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
s=base.I32_wrap_i64(az)
if s==0{goto g
}
j=s
h:c= *_i32(a,uint32(l1)+8)
if c==0{goto b
}
t= *_i32(a,uint32(c)+4)
if t&64!=0{goto b
}
Q= *_i32(a,uint32(c))
u=Q-1
*_i32(a,uint32(c))=u
if u!=0{goto b
}
if t&128!=0{goto i
}
Fn11415(m,c)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
b:S= *_i32(a,uint32(l1)+4)
v= *_i32(a,uint32(S)+16)
f=Fn11462(m,(v+33)&-8)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(f)+16)=v+5
*_i64(a,uint32(f))=94489280513
*_i64(a,uint32(f)+8)=0
*_i32(a,uint32(l1)+8)=f
w=f+20
k= *_i32(a,uint32(l1)+4)
x= *_i32(a,uint32(k)+16)
if x!=0{goto j
}
k:y=base.I32_wrap_i64(ay)
U= *_i32(a,uint32(k)+16)
z=w+U
V=int32(*(*uint8)(unsafe.Add(a,_consts[69])))
*_u8(a,uint32(z)+4)=uint8(V)
W= *(*int32)(unsafe.Add(a,_consts[70]))
*_i32(a,uint32(z))=W
X=Fn14095(m,b- -64,255)
a=m.M
d= *_i32(a,uint32(l1)+12)
if d==0{goto c
}
A= *_i32(a,uint32(d)+4)
if A&64!=0{goto c
}
Y= *_i32(a,uint32(d))
B=Y-1
*_i32(a,uint32(d))=B
if B!=0{goto c
}
if A&128!=0{goto l
}
Fn11415(m,d)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
c:if y!=0{goto m
}
h=100
n:aa=Fn14000(m)
a=m.M
*_i64(a,uint32(b)+56)=base.I64_extend_i32_s(aa)
*_i32(a,uint32(b)+48)=b- -64
l=Fn13852(m,0,9010578,b+48)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(l1)+12)=l
C= *_i32(a,uint32(l1)+8)
if 0<j{goto o
}
*_i32(a,uint32(b)+44)=2
*_i32(a,uint32(b)+40)=9174092
*_i32(a,uint32(b)+36)=l
*_i32(a,uint32(b)+32)=C
ae=Fn6514(m,l0,0,b+328,9194927,8603551,b+32)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
n=ae
p:if h< -1{goto e
}
ag= *_i32(a,uint32(b)+328)
ah=Fn6489(m,l0,ag,n)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if ah<0{q=0
goto f
}
E=base.I32_wrap_i64(ax)
if E!=0{goto q
}
o=20000
r:p=0
s:g=Fn6501(m,l0,b+332)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if g!=0{goto t
}
u:if base.B2i32(base.B2i32(h== -1)==0)&base.B2i32(h<=p)!=0{goto e
}
ao=m.G0
e=ao-16
m.G0=e
*_i32(a,uint32(e)+12)=0
F=1000000
G=base.I32_div_u_s(o,F)
*_i64(a,uint32(e))=base.I64_extend_i32_u(G)
*_i32(a,uint32(e)+8)=(o-G*F)*1000
H=Fn37735(m,e)
a=m.M
if H!=0{goto v
}
w:m.G0=e+16
ap= *_i32(a,uint32(b)+328)
aq=Fn6489(m,l0,ap,n)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if 0<=aq{p=p+1
goto s
}
q=0
f: *_u8(a,uint32(l1))=uint8(q)
e:at= *_i32(a,uint32(b)+328)
Fn11415(m,at)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av=int32(*_u8(a,uint32(l1)))
r=0-(av^1)
d:m.G0=b+336
return r
a:return 0
g:aA=Fn13411(m,8930201,18)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
j=base.I32_wrap_i64(aA)
goto h
i:Fn38023(m,c)
a=m.M
goto b
j:base.MemoryCopy(m,w,k+20,x)
goto k
l:Fn38023(m,d)
a=m.M
goto c
m:h=y
goto n
o: *_i32(a,uint32(b+24))=j*1000
D=2
*_i32(a,uint32(b+20))=D
*_i32(a,uint32(b+16))=9174012
*_i32(a,uint32(b)+12)=D
*_i32(a,uint32(b)+8)=9174092
*_i32(a,uint32(b)+4)=l
*_i32(a,uint32(b))=C
ac=Fn6514(m,l0,0,b+328,9194927,8997802,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
n=ac
goto p
q:o=E
goto r
x:Fn11415(m,g)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
q=1
goto f
t:ak= *_i32(a,uint32(b)+332)
if ak==3{goto y
}
z:Fn11415(m,g)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto u
y:al=int32(*_u16(a,uint32(g)))
am=int32(*_u8(a,uint32(g+2)))
if al^20267|(am^75)==0{goto x
}
goto z
v: *(*int32)(unsafe.Add(a,_consts[45]))=H
goto w
}
func Fn7719(m*base.Module,l0 int32,l1 int32){a:=m.M
var aj,b,ak,al,am,an,e,C,ao,g,ap,aq,ar,as,at,au int32
var av,aw,ax,D,r,E,ay,az,h,F,aA,aB,aC,c,aD,G int32
var s,aE,H,t,I,i,j,J,aF,aG,K,u,L,v,k,aH int32
var aI,N,aJ,aK,aL,aM,l,aN,aO,O,aP,aQ,aR,aS,aT,P int32
var aU,Q,aV,d,aW,R,w,aX,S,x,T,n,o,U,aY,aZ int32
var V,y,W,z,p,a0,a1,X,a2,a3,a4,a5,a6,a7,a8,a9 int32
var ba,q,bb,bc,Y,bd,be,bf,bg,bh,Z,bi,aa,bj,bk,ab int32
var bl,bm,bn,bo,bp,ac,ad,bq,ae,af,br,bs,bt,ag,f,bu int32
var ah,bv,bw,A,bx,ai,by,bz,B,bA,bB int64
_,_,_,_=aQ,be,bv,by
aj=m.G0
b=aj-80
m.G0=b
ak= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+48)=b+76
al=Fn11538(m,ak,8391991,b+48)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al== -1{goto b
}
an= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(an-8))
if e==0{goto m
}
g= *_i32(a,uint32(b)+76)
ap=int32(*_u8(a,uint32(g)+8))
switch ap-4{case 0:goto n
default:case 2:goto o
case 3:goto p
}
ac=int32(*_u8(a,uint32(g)+8))
if ac==10{goto q
}
ae=g
af=ac
r:switch af&255-2{case 0:goto s
case 1:goto t
case 2:goto u
case 3:goto v
case 4:goto w
case 5:goto x
case 6:goto y
case 7:goto z
case 8,9,13,15:goto A
case 10:goto B
case 11:goto C
case 12:goto D
case 14:goto E
case 16:goto F
case 17:goto G
default:ag=8793884
}
H:f=ag
c: *_i32(a,uint32(b))=f
Fn11510(m,1,8752105,b)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
b:m.G0=b+80
return
a:return
m:C=0
Fn13876(m,C,8520821,C)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto b
n:bB= *_i64(a,uint32(g))
if bB==999{goto I
}
Fn11511(m,1,9047108,0)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
goto b
o:aV= *_i32(a,uint32(g))
d=Fn13712(m,aV,0)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
R= *(*int32)(unsafe.Add(a,_consts[71]))
ai= *_i64(a,uint32(d)+8)
if ai==0{goto J
}
B=ai
K:w= *_i32(a,uint32(R)+16)
aX= *_i32(a,uint32(R)+12)
S= *_i32(a,uint32(w+(aX|base.I32_wrap_i64(B))<<2))
if S== -1{goto L
}
x=S+w
T= *_i32(a,uint32(x)+24)
if T==d{z=x
goto g
}
n=x
o=T
M:bA= *_i64(a,uint32(n)+16)
if bA!=B{goto e
}
if o==0{goto e
}
U= *_i32(a,uint32(o)+16)
aY= *_i32(a,uint32(d)+16)
if U!=aY{goto e
}
aZ=Fn37983(m,o+20,d+20,U)
a=m.M
if aZ==0{z=n
goto g
}
e:V= *_i32(a,uint32(n)+12)
if V== -1{goto N
}
y=V+w
W= *_i32(a,uint32(y)+24)
if W!=d{n=y
o=W
goto M
}
z=y
g:p=z
h:if p==0{goto O
}
a6= *_i32(a,uint32(p))
a7= *_i32(a,uint32(e)+4)
if a7==0{goto P
}
Q:q= *_i32(a,uint32(a6)+8)
*_i32(a,uint32(b)+56)=q
bb=int32(*_u8(a,uint32(q)+4))
if bb&64!=0{goto R
}
bc= *_i32(a,uint32(q))
*_i32(a,uint32(q))=bc+1
Y=262
S: *_i32(a,uint32(b)+64)=Y
bd= *_i32(a,uint32(e)+4)
be=Fn13286(m,bd,d,b+56)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
bg=int32(*_u8(a,uint32(d)+4))
if bg&64!=0{goto b
}
bh= *_i32(a,uint32(d))
Z=bh-1
*_i32(a,uint32(d))=Z
if Z!=0{goto b
}
Fn11415(m,d)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
goto b
p:aq= *_i32(a,uint32(e)+56)
if aq!=2{goto b
}
ar= *_i32(a,uint32(e)+4)
if ar!=0{goto T
}
as=0
*_u8(a,uint32(e)+8)=uint8(as)
at= *_i32(a,uint32(g))
au= *_i32(a,uint32(at)+24)
av=Fn13257(m,au)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
*_i32(a,uint32(e)+4)=av
ax= *_i32(a,uint32(b)+76)
D=ax
U:r= *_i32(a,uint32(D))
E= *_i32(a,uint32(r)+20)
if E==0{goto b
}
ay= *_i32(a,uint32(r)+8)
az= *_i32(a,uint32(r)+16)
h=az
F=E
V:aA=int32(*_u8(a,uint32(h+8)))
switch aA{case 0:goto d
default:case 6:goto W
}
Fn11510(m,1,8575974,0)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto b
T:D=g
goto U
d:Q=F-1
if Q!=0{h=h+(32-ay<<2&16)
F=Q
goto V
}
goto b
W:aC= *_i32(a,uint32(h))
c=Fn13712(m,aC,0)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
G= *(*int32)(unsafe.Add(a,_consts[71]))
ah= *_i64(a,uint32(c)+8)
if ah==0{goto X
}
A=ah
Y:s= *_i32(a,uint32(G)+16)
aE= *_i32(a,uint32(G)+12)
H= *_i32(a,uint32(s+(aE|base.I32_wrap_i64(A))<<2))
if H== -1{goto Z
}
t=H+s
I= *_i32(a,uint32(t)+24)
if I==c{v=t
goto i
}
i=t
j=I
aa:bx= *_i64(a,uint32(i)+16)
if bx!=A{goto f
}
if j==0{goto f
}
J= *_i32(a,uint32(j)+16)
aF= *_i32(a,uint32(c)+16)
if J!=aF{goto f
}
aG=Fn37983(m,j+20,c+20,J)
a=m.M
if aG==0{v=i
goto i
}
f:K= *_i32(a,uint32(i)+12)
if K== -1{goto ab
}
u=K+s
L= *_i32(a,uint32(u)+24)
if L!=c{i=u
j=L
goto aa
}
v=u
i:k=v
j:if k==0{goto ac
}
aM= *_i32(a,uint32(k))
l= *_i32(a,uint32(aM)+8)
*_i32(a,uint32(b)+56)=l
aN=int32(*_u8(a,uint32(l)+4))
if aN&64!=0{goto ad
}
aO= *_i32(a,uint32(l))
*_i32(a,uint32(l))=aO+1
O=262
ae: *_i32(a,uint32(b)+64)=O
aP= *_i32(a,uint32(e)+4)
aQ=Fn13286(m,aP,c,b+56)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS=int32(*_u8(a,uint32(c)+4))
if aS&64!=0{goto d
}
aT= *_i32(a,uint32(c))
P=aT-1
*_i32(a,uint32(c))=P
if P!=0{goto d
}
Fn11415(m,c)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto d
X:bv=Fn13772(m,c)
a=m.M
bw= *_i64(a,uint32(c)+8)
A=bw
goto Y
Z:k=0
goto j
ab:k=0
goto j
ac:aH=int32(*_u8(a,uint32(c)+4))
if aH&64!=0{goto k
}
aI= *_i32(a,uint32(c))
N=aI-1
*_i32(a,uint32(c))=N
if N!=0{goto k
}
Fn11415(m,c)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
k:aK= *_i32(a,uint32(h))
*_i32(a,uint32(b)+16)=aK+20
Fn13878(m,9002948,b+16)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto b
ad:O=6
goto ae
J:by=Fn13772(m,d)
a=m.M
bz= *_i64(a,uint32(d)+8)
B=bz
goto K
L:p=0
goto h
N:p=0
goto h
O:a0=int32(*_u8(a,uint32(d)+4))
if a0&64!=0{goto l
}
a1= *_i32(a,uint32(d))
X=a1-1
*_i32(a,uint32(d))=X
if X!=0{goto l
}
Fn11415(m,d)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
l:a3= *_i32(a,uint32(b)+76)
a4= *_i32(a,uint32(a3))
*_i32(a,uint32(b)+32)=a4+20
Fn11510(m,1,9002893,b+32)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
goto b
P:a8=0
*_u8(a,uint32(e)+8)=uint8(a8)
a9=Fn13254(m)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
*_i32(a,uint32(e)+4)=a9
goto Q
R:Y=6
goto S
I:aa=0
Fn10898(m,aa,8192,9046068,aa)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
bk= *(*int32)(unsafe.Add(a,_consts[3]))
if bk!=0{goto b
}
ab= *_i32(a,uint32(e)+4)
if ab!=0{goto af
}
ag:bo=1
*_u8(a,uint32(e)+8)=uint8(bo)
goto b
af:Fn13313(m,ab)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
bm= *_i32(a,uint32(e)+4)
Fn11415(m,bm)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
*_i32(a,uint32(e)+4)=0
goto ag
F:ag=8787396
goto H
t:f=8879606
goto c
s:f=8905609
goto c
A:base.Wasm_trap_unreachable()
for{}
G:f=8524527
goto c
E:f=9023364
goto c
D:f=9017202
goto c
x:f=8423666
goto c
C:f=8952703
goto c
B:f=8952984
goto c
z:f=8987399
goto c
w:f=8850815
goto c
v:f=8524692
goto c
u:f=8482294
goto c
y:br= *_i32(a,uint32(ae))
bs= *_i32(a,uint32(br)+16)
bt= *_i32(a,uint32(bs)+4)
f=bt+20
goto c
q:ad= *_i32(a,uint32(g))
bq=int32(*_u8(a,uint32(ad)+16))
ae=ad+8
af=bq
goto r
}
func Fn7784(m*base.Module,l0 int32,l1 int32){a:=m.M
var S,b,x,T,g,U,h,c,V,W,i,X,y,Y,p,q int32
var z,A,B,j,C,k,D,Z,r,aa,s,ab,ac,E,ad,ae int32
var af,ag,e,t,F,G,ah,ai,aj,l,u,f,H,I,ak,al int32
var am,an,J,K,ao,ap,aq,ar,as,L,N,at,au,av,aw,ax int32
var ay,n,az,aA,aB,aC,aD,aE,O,aF,aG,v,d,aH,aI,w int32
var P,aJ int32
var aK,Q,o,R int64
S=m.G0
b=S-160
m.G0=b
x= *_i32(a,uint32(l0)+28)
if x&-2!=2{goto i
}
h=l0+48
c= *(*int32)(unsafe.Add(a,_consts[72]))
V=int32(*_u8(a,uint32(l0)+56))
if V==8{goto j
}
r=c
k:if r!=0{goto l
}
Fn11503(m,9,1,0,18,h)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
b:m.G0=b+160
return
i:Fn11502(m,2,3)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
g=0
Fn11503(m,1,g,g,g,g)
a=m.M
U=m.ExcPending
if U==0{goto b
}
a:return
f:if x==2{goto m
}
t=l0+80
F=int32(*_u8(a,uint32(l0)+88))
if F!=4{goto n
}
aK= *_i64(a,uint32(t))
Q=aK
G=0
o: *_i64(a,uint32(b)+152)=Q
l=G
g:u= *_i32(a,uint32(h))
f=u-32
H= *_i32(a,uint32(f))
if H<0{goto p
}
al= *_i32(a,uint32(u-28))
switch al-1{case 0:goto q
case 1:goto r
case 2:goto s
default:}
Fn11511(m,1,9374724,0)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto b
l:af= *_i32(a,uint32(r)+4)
Fn11503(m,3,1,af+20,0,h)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto b
c:s=l0- -64
ab=int32(*_u8(a,uint32(l0)+72))
if ab==6{goto t
}
E=Fn11520(m,s,2)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if E!=0{e=E
goto f
}
Fn11503(m,9,2,0,4,s)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto b
j:if c==0{goto c
}
W= *_i32(a,uint32(h))
i= *_i32(a,uint32(W)+16)
if i==c{goto c
}
X=int32(*_u8(a,uint32(c)+16))
if X&1!=0{goto u
}
B=i
v:j= *_i32(a,uint32(B)+8)
C=base.B2i32(j==c)
if j==c{k=C
goto d
}
if j!=0{B=j
goto v
}
k=C
d:D=k
w:if D!=0{goto c
}
Z= *(*int32)(unsafe.Add(a,_consts[72]))
r=Z
goto k
u:y= *_i32(a,uint32(i)+312)
if y==0{goto x
}
Y= *_i32(a,uint32(i)+328)
p=Y
q=y-1
y:z= *_i32(a,uint32(p))
A=base.B2i32(z==c)
if z==c{k=A
goto d
}
if q!=0{p=p+4
q=q-1
goto y
}
k=A
goto d
x:D=0
goto w
t:ac= *_i32(a,uint32(s))
e=ac
goto f
m:l=1
goto g
z:ah=Fn11526(m,t,b+152,3)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if ah!=0{l=0
goto g
}
Fn11503(m,9,3,0,1,t)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto b
n:if F!=1{goto z
}
Q=0
G=1
goto o
p:I=0
Fn11514(m,I,1,9049039,I)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto b
e:if v!=0{goto A
}
*_i32(a,uint32(l1)+8)=3
goto b
B:aE= *_i32(a,uint32(f))
O=32
aF=Fn14018(m,aE,b+O,O)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
v=aF
goto e
s:base.MemoryFill(m,b+32,int32(0),int32(112))
n= *_i32(a,uint32(e)+16)
if uint32(n)<=107{goto C
}
*_i32(a,uint32(b)+16)=108
Fn11511(m,2,9099411,b+16)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto b
q:R=0
*_i64(a,uint32(b)+40)=R
*_i64(a,uint32(b)+32)=R
if l!=0{goto D
}
as=1
*_u16(a,uint32(b)+32)=uint16(as)
L=int32(*_u16(a,uint32(b)+152))
N=8
at=(L<<(uint(N)%32)|int32(uint32(L)>>(uint(N)%32)))&65535
*_u16(a,uint32(b)+34)=uint16(at)
au=Fn7864(m,b+32,e,f)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if au==0{goto E
}
aw= *_i32(a,uint32(f))
ax=Fn14018(m,aw,b+32,16)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
v=ax
goto e
r:o=0
*_i64(a,uint32(b)+56)=o
*_i64(a,uint32(b)+48)=o
*_i64(a,uint32(b)+40)=o
*_i64(a,uint32(b)+32)=o
if l!=0{goto F
}
an=2
*_u16(a,uint32(b)+32)=uint16(an)
J=int32(*_u16(a,uint32(b)+152))
K=8
ao=(J<<(uint(K)%32)|int32(uint32(J)>>(uint(K)%32)))&65535
*_u16(a,uint32(b)+34)=uint16(ao)
ap=Fn7863(m,b+32,e,f)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if ap!=0{goto B
}
*_i32(a,uint32(l1)+8)=2
goto b
F:Fn11511(m,3,9374528,0)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto b
D:Fn11511(m,3,9195165,0)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto b
E: *_i32(a,uint32(l1)+8)=2
goto b
C:az=3
*_u16(a,uint32(b)+32)=uint16(az)
if n!=0{goto G
}
H:aA=Fn14018(m,H,b+32,n+2)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
v=aA
goto e
G:base.MemoryCopy(m,b+32|2,e+20,n)
goto H
A:d= *(*int32)(unsafe.Add(a,_consts[45]))
*(*int32)(unsafe.Add(a,_consts[73]))=d
*_i32(a,uint32(u-24))=d
if d==6{goto h
}
if d==26{goto h
}
if d<= -10001{goto I
}
aI=Fn37789(m,d)
a=m.M
w=aI
J:if w!=0{goto K
}
P=9844351
L: *_i32(a,uint32(b)+8)=P
*_i32(a,uint32(b)+4)=d
*_i32(a,uint32(b))=8519518
Fn10898(m,0,2,8631619,b)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
h: *_i32(a,uint32(l1)+8)=2
goto b
I:aH=Fn14059(m,-10000-d)
a=m.M
w=aH
goto J
K:P=w
goto L
}
func Fn8678(m*base.Module,l0 int32,l1 int32){a:=m.M
var ag,b,ah,B,ai,j,aj,f,r,C,D,e,k,ak,E,al int32
var s,t,F,G,H,l,I,n,J,am,an,K,L,N,ao,O int32
var ap,aq,ar,as,d,c,at,au,av,aw,P,u,g,h,ax,Q int32
var ay,R,S,o,v,az,T,p,aA,aB,aC,aD,aE,U,aF,aG int32
var w,q,V,x,W,y,z,aH,X,aI,i,aJ,aK,A,aL,Y int32
var Z,aM,aa,ab,aN,aO,aP,aQ,aR,ac,aS,aT,aU,aV,aW,aX int32
var aY,ad,aZ,a0,ae,a1,a2,a3,a4 int32
var a5,af int64
_,_,_,_=aN,aS,aW,a1
ag=m.G0
b=ag-96
m.G0=b
ah=int32(*(*uint8)(unsafe.Add(a,_consts[74])))
if ah==1{goto m
}
n: *_i32(a,uint32(l1)+8)=3
b:m.G0=b+96
return
o:B= *_i32(a,uint32(l0)+28)
if uint32(B-3)<=4294967293{goto p
}
if B==1{goto q
}
f=l0- -64
r=0
C=int32(*_u8(a,uint32(l0)+72))
if C==8{goto r
}
K=C
s:L=K&255
if L!=6{goto t
}
as= *_i32(a,uint32(f))
d=r
c=as
c:at=Fn13668(m,l0+48)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at!=0{goto u
}
if d!=0{goto v
}
P=int32(*(*uint8)(unsafe.Add(a,_consts[75])))
if P!=0{goto i
}
u= *(*int32)(unsafe.Add(a,_consts[76]))
if u==0{goto i
}
g=Fn37997(m,u)
a=m.M
h=Fn11462(m,(g+28)&-8)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
*_i32(a,uint32(h)+16)=g
*_i64(a,uint32(h)+8)=0
*_i64(a,uint32(h))=94489280513
Q=h+20
if g!=0{goto w
}
x: *(*int32)(unsafe.Add(a,_consts[75]))=262
*(*int32)(unsafe.Add(a,_consts[77]))=h
ay=0
*_u8(a,uint32(g+Q))=uint8(ay)
y:R=0
af= *(*int64)(unsafe.Add(a,_consts[78]))
if af== -1{goto z
}
q=base.I32_wrap_i64(af)
e:V= *(*int32)(unsafe.Add(a,_consts[79]))
if V!=0{i=V
goto f
}
x=0
W= *(*int32)(unsafe.Add(a,_consts[6]))
if W==x{i=x
goto f
}
y=W
A:z= *_i32(a,uint32(y)+12)
if z!=0{goto B
}
C:X= *_i32(a,uint32(y)+32)
if X!=0{y=X
goto A
}
i=x
f:if i==0{goto D
}
A=i
E: *_i32(a,uint32(b)+32)=A
aL= *_i32(a,uint32(A)+4)
*_i32(a,uint32(b)+24)=2
*_i64(a,uint32(b)+48)=base.I64_extend_i32_u(q)
Y=4
*_i32(a,uint32(b)+56)=Y
*_i32(a,uint32(b)+72)=1
if aL&64!=0{goto F
}
Z=262
G: *_i32(a,uint32(b)+40)=Z
if c==0{goto H
}
*_i32(a,uint32(b)+80)=c
aM= *_i32(a,uint32(c)+4)
if aM&64!=0{goto I
}
aa=262
J: *_i32(a,uint32(b)+88)=aa
ab=Y
K:aN=Fn12020(m,0,28000416,b+16,ab,b+32)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
Fn13803(m,b+16)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
L:aQ=int32(*(*uint8)(unsafe.Add(a,_consts[80])))
if aQ==1{goto M
}
aY=int32(*(*uint8)(unsafe.Add(a,_consts[81])))
if aY!=1{goto g
}
if c!=0{goto N
}
ad=8712723
O: *_i32(a,uint32(b))=ad
Fn10898(m,0,2,9059522,b)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
g:a0=int32(*(*uint8)(unsafe.Add(a,_consts[82])))
if a0==1{goto P
}
*_i32(a,uint32(l1)+8)=2
goto b
m:a5= *(*int64)(unsafe.Add(a,_consts[83]))
if 0<a5{goto o
}
goto n
p:Fn11502(m,1,2)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
j=0
Fn11503(m,1,j,j,j,j)
a=m.M
aj=m.ExcPending
if aj==0{goto b
}
a:return
q:d=0
c=0
goto c
j:d=D
c=0
goto c
r:D= *_i32(a,uint32(f))
e= *(*int32)(unsafe.Add(a,_consts[84]))
if e==0{goto j
}
k= *_i32(a,uint32(D)+16)
if k==e{goto j
}
ak=int32(*_u8(a,uint32(e)+16))
if ak&1!=0{goto Q
}
H=k
R:l= *_i32(a,uint32(H)+8)
I=base.B2i32(l==e)
if l==e{n=I
goto h
}
if l!=0{H=l
goto R
}
n=I
h:J=n
S:if J!=0{goto T
}
an=int32(*_u8(a,uint32(l0)+72))
K=an
goto s
Q:E= *_i32(a,uint32(k)+312)
if E==0{goto U
}
al= *_i32(a,uint32(k)+328)
s=al
t=E-1
V:F= *_i32(a,uint32(s))
G=base.B2i32(F==e)
if F==e{n=G
goto h
}
if t!=0{s=s+4
t=t-1
goto V
}
n=G
goto h
U:J=0
goto S
T:am= *_i32(a,uint32(f))
d=am
c=0
goto c
t:if L==1{goto W
}
N=Fn11520(m,f,2)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if N!=0{d=r
c=N
goto c
}
O= *(*int32)(unsafe.Add(a,_consts[84]))
if O==0{goto X
}
aq= *_i32(a,uint32(O)+4)
Fn11503(m,6,2,aq+20,0,f)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto b
W:d=r
c=0
goto c
X:Fn11503(m,9,2,0,35,f)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto b
u: *_i32(a,uint32(l1)+8)=3
goto b
v:av= *_i32(a,uint32(d))
*_i32(a,uint32(d))=av+1
Fn11965(m,d)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto b
i:if P==0{goto L
}
goto y
w:base.MemoryCopy(m,Q,u,g)
goto x
z:S= *(*int32)(unsafe.Add(a,_consts[6]))
if S==0{w=R
goto k
}
o=S
Y:v= *_i32(a,uint32(o)+12)
if v!=0{goto Z
}
aa:T= *_i32(a,uint32(o)+32)
if T!=0{o=T
goto Y
}
w=R
k:q=w
goto e
ab:p= *_i32(a,uint32(o))
if p==0{goto ac
}
aC= *(*int32)(unsafe.Add(a,_consts[3]))
if aC==0{goto d
}
aD=int32(*_u8(a,uint32(p)+24))
if aD!=149{goto d
}
aE= *_i32(a,uint32(p)+20)
if aE!=0{goto d
}
U= *(*int32)(unsafe.Add(a,_consts[85]))
if U==0{goto d
}
aF= *_i32(a,uint32(U)+20)
q=aF
goto e
Z:az=int32(*_u8(a,uint32(v)))
if az!=1{goto ab
}
goto aa
ac:aA= *_i32(a,uint32(v)+68)
aB= *_i32(a,uint32(aA)+20)
q=aB
goto e
d:aG= *_i32(a,uint32(p)+20)
w=aG
goto k
ad:aI= *_i32(a,uint32(z)+104)
i=aI
goto f
B:aH=int32(*_u8(a,uint32(z)))
if aH!=1{goto ad
}
goto C
D:aJ= *(*int32)(unsafe.Add(a,_consts[86]))
aK= *_i32(a,uint32(aJ)+44)
A=aK
goto E
F:Z=6
goto G
H:ab=3
goto K
I:aa=6
goto J
M:aR= *(*int32)(unsafe.Add(a,_consts[87]))
if c!=0{goto ae
}
ac=0
af:aS=Fn11970(m,aR,ac,1)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aU=int32(*(*uint8)(unsafe.Add(a,_consts[82])))
if aU!=1{goto g
}
aV= *(*int32)(unsafe.Add(a,_consts[3]))
aW=Fn11966(m,aV,1)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
goto g
ae:ac=c+20
goto af
N:ad=c+20
goto O
P:ae= *(*int32)(unsafe.Add(a,_consts[3]))
if ae!=0{goto ag
}
l:Fn11995(m)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
goto b
ag:a1=Fn11966(m,ae,2)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
a3= *(*int32)(unsafe.Add(a,_consts[3]))
if a3!=0{goto b
}
goto l
goto l
}
func Fn8782(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,ao,b,z,A,ap,i,aq,B,C,ar,D,as,j,E,at int32
var F,G,l,au,H,av,aw,I,J,K,n,o,p,q,ax,ay int32
var L,az,aA,aB,aC,aD,aE,aF,aG,r,f,N,O,P,aH,aI int32
var aJ,aK,aL,aM,Q,aN,aO,aP,aQ,aR,aS,R,g,h,aT,S int32
var aU,aV,aW,aX,s,T,aY,c,t,U,aZ,u,V,a0,W,a1 int32
var X,Y,a2,Z,v,aa,a3,a4,ab,a5,a6,ac,ad,a7,a8,d int32
var w,ae,a9,x,af,ba,ag,bb,ah,ai,bc,aj,y,ak,bd,be int32
var al,bf,bg,am int32
var bh,an,e int64
_=aW
k=0
ao=m.G0
b=ao-224
m.G0=b
*_i64(a,uint32(b)+216)=0
z= *_i32(a,uint32(l0)+28)
if uint32(z-3)<=4294967293{goto i
}
i=l0+48
aq=int32(*_u8(a,uint32(l0)+56))
if aq!=6{goto j
}
D= *_i32(a,uint32(i))
if D!=0{j=D
goto e
}
as= *_i32(a,16)
F=0
G=as
k:if z==1{goto c
}
l=l0- -64
au=int32(*_u8(a,uint32(l0)+72))
if au==4{goto l
}
H=2
av=Fn11526(m,l,b+216,H)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if av!=0{goto c
}
I=l
J=H
K=0
m:n=9
o=I
p=K
q=J
f:Fn11503(m,n,q,0,p,o)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
b:m.G0=b+224
return
c:if 4096<=uint32(G){goto n
}
an= *_i64(a,uint32(b)+216)
if an&-1073746109!=0{goto o
}
e=0
*_i64(a,uint32(b)+208)=e
*_i64(a,uint32(b)+200)=e
*_i64(a,uint32(b)+192)=e
*_i64(a,uint32(b)+184)=e
*_i64(a,uint32(b)+176)=e
*_i64(a,uint32(b)+168)=e
aA=Fn11016(m,F+20,base.I32_wrap_i64(an)&4284,b+168)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
switch aA+3{case 0:goto d
default:case 3:goto p
}
*_i32(a,uint32(l1)+8)=2
goto b
i:A=1
Fn11502(m,A,2)
a=m.M
ap=m.ExcPending
if ap==0{n=A
o=k
p=k
q=k
goto f
}
a:return
e:E= *_i32(a,uint32(j)+16)
at=Fn37997(m,j+20)
a=m.M
if E==at{F=j
G=E
goto k
}
n=9
o=i
p=16
q=1
goto f
j:B=1
C=Fn11520(m,i,B)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if C!=0{j=C
goto e
}
I=i
J=B
K=16
goto m
l:bh= *_i64(a,uint32(l))
*_i64(a,uint32(b)+216)=bh
goto c
n: *_i32(a,uint32(b))=4096
Fn10898(m,0,2,8554013,b)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
o:L=0
Fn10898(m,L,2,8772592,L)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
q:aE=Fn13254(m)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=aE
aG= *_i32(a,uint32(b)+168)
if aG!=0{goto r
}
d=b+168
w= *_i32(a,uint32(d)+16)
if w!=0{goto s
}
t:ai= *_i32(a,uint32(d)+20)
if ai!=0{goto u
}
v:goto b
d: *_i32(a,uint32(l1)+8)=7
*_i32(a,uint32(l1))=23707240
goto b
p:aC= *_i32(a,uint32(b)+168)
if aC==0{goto d
}
aD= *_i32(a,uint32(b)+184)
if aD!=0{goto q
}
goto d
r:r=0
f=r
N=r
O=r
w:P= *(*int32)(unsafe.Add(a,_consts[88]))
if P==0{goto g
}
aH=int32(*_u8(a,uint32(P)))
if aH==0{goto g
}
aI= *_i32(a,uint32(b)+184)
aJ= *_i32(a,uint32(aI+f))
aK=Fn10878(m,aJ,0)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if aK!=0{s=1
goto x
}
g:aM=int32(*_u8(a,uint32(b)+219))
if aM&64!=0{goto y
}
z:aS= *_i32(a,uint32(b)+184)
R= *_i32(a,uint32(aS+f))
g=Fn37997(m,R)
a=m.M
h=Fn11462(m,(g+28)&-8)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
*_i32(a,uint32(h)+16)=g
*_i64(a,uint32(h)+8)=0
*_i64(a,uint32(h))=94489280513
S=h+20
if g!=0{goto A
}
B:aU=0
*_u8(a,uint32(g+S))=uint8(aU)
*_i32(a,uint32(b)+160)=262
*_i32(a,uint32(b)+152)=h
aV= *_i32(a,uint32(l1))
aW=Fn13302(m,aV,b+152)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
h:s=N
x:T=O+1
aY= *_i32(a,uint32(b)+168)
if uint32(T)<uint32(aY){f=f+4
N=s
O=T
goto w
}
c=b+168
t= *_i32(a,uint32(c)+16)
if t!=0{goto C
}
D:Y= *_i32(a,uint32(c)+20)
if Y!=0{goto E
}
F:if s&1==0{goto b
}
ad= *_i32(a,uint32(l1))
a7= *_i32(a,uint32(ad)+24)
if a7!=0{goto b
}
Fn13315(m,ad)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
y:Q=b+8
base.MemoryFill(m,Q,int32(0),int32(144))
aN= *_i32(a,uint32(b)+184)
aO= *_i32(a,uint32(aN+f))
aP=Fn14104(m,aO,Q)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if aP!=0{goto h
}
aR= *_i32(a,uint32(b)+32)
if aR&61440!=16384{goto h
}
goto z
A:base.MemoryCopy(m,S,R,g)
goto B
C:U= *_i32(a,uint32(c))
if U!=0{goto G
}
X=t
H:Fn38023(m,X)
a=m.M
*_i32(a,uint32(c)+16)=0
goto D
G:aZ= *_i32(a,uint32(c)+8)
u=t+aZ<<2
V=U
I:a0= *_i32(a,uint32(u))
Fn38023(m,a0)
a=m.M
W=V-1
if W!=0{u=u+4
V=W
goto I
}
a1= *_i32(a,uint32(c)+16)
X=a1
goto H
E:a2= *_i32(a,uint32(c))
if a2!=0{goto J
}
ac=Y
K:Fn38023(m,ac)
a=m.M
*_i32(a,uint32(c)+20)=0
goto F
J:Z=0
v=Z
aa=Z
L:a3= *_i32(a,uint32(c)+20)
a4= *_i32(a,uint32(a3+v))
Fn38023(m,a4)
a=m.M
ab=aa+1
a5= *_i32(a,uint32(c))
if uint32(ab)<uint32(a5){v=v+4
aa=ab
goto L
}
a6= *_i32(a,uint32(c)+20)
ac=a6
goto K
s:ae= *_i32(a,uint32(d))
if ae!=0{goto M
}
ah=w
N:Fn38023(m,ah)
a=m.M
*_i32(a,uint32(d)+16)=0
goto t
M:a9= *_i32(a,uint32(d)+8)
x=w+a9<<2
af=ae
O:ba= *_i32(a,uint32(x))
Fn38023(m,ba)
a=m.M
ag=af-1
if ag!=0{x=x+4
af=ag
goto O
}
bb= *_i32(a,uint32(d)+16)
ah=bb
goto N
u:bc= *_i32(a,uint32(d))
if bc!=0{goto P
}
am=ai
Q:Fn38023(m,am)
a=m.M
*_i32(a,uint32(d)+20)=0
goto v
P:aj=0
y=aj
ak=aj
R:bd= *_i32(a,uint32(d)+20)
be= *_i32(a,uint32(bd+y))
Fn38023(m,be)
a=m.M
al=ak+1
bf= *_i32(a,uint32(d))
if uint32(al)<uint32(bf){y=y+4
ak=al
goto R
}
bg= *_i32(a,uint32(d)+20)
am=bg
goto Q
}
func Fn8809(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,ae,b,j,y,af,o,ag,z,A,ah,B,p,ai,aj,C int32
var D,E,F,G,H,ak,c,I,q,J,k,s,K,al,am,an int32
var t,L,N,O,ao,ap,aq,l,n,u,P,ar,as,at,au,Q int32
var R,av,e,d,aw,ax,ay,S,az,aA,T,aB,aC,aD,aE,aF int32
var aG,U,v,aH,aI,V,aJ,W,aK,aL,aM,X,Y,Z,f,g int32
var h,i,aN int32
var aO,aP,aa,ab,w,aQ,ac,x,ad int64
_,_,_=az,aD,aK
r=0
ae=m.G0
b=ae-32
m.G0=b
*_i64(a,uint32(b)+24)=0
j= *_i32(a,uint32(l0)+28)
if uint32(j-6)<=4294967290{goto k
}
o=l0+48
ag=int32(*_u8(a,uint32(l0)+56))
if ag!=6{goto l
}
B= *_i32(a,uint32(o))
if B!=0{p=B
goto e
}
C=0
m:D=1
if j==D{goto n
}
E=int32(*_u8(a,uint32(l0)+72))
if E==3{c=D
goto f
}
F=2
if E!=F{goto o
}
c=0
f:if uint32(j)<3{goto p
}
I=l0+80
q=9
J=int32(*_u8(a,uint32(l0)+88))
if J==q{goto q
}
if J!=1{goto r
}
k=0
s:if j==3{l=k
n=c
goto c
}
s=l0+96
K=4
al=int32(*_u8(a,uint32(l0)+104))
if al==K{goto t
}
am=Fn11526(m,s,b+24,4)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if am==0{X=s
Y=K
Z=q
goto g
}
u:if j!=5{l=k
n=c
goto c
}
t=l0+112
L=int32(*_u8(a,uint32(l0)+120))
if L!=4{goto v
}
aa= *_i64(a,uint32(t))
*_i64(a,uint32(b)+16)=aa
ab=aa
w:if 0<=ab{u=k
P=c
goto h
}
Fn11511(m,5,9434711,0)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
d:m.G0=b+32
return
b:Fn11503(m,i,h,0,g,f)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
goto d
g:f=X
g=0
h=Y
i=Z
goto b
k:y=1
Fn11502(m,y,5)
a=m.M
af=m.ExcPending
if af==0{X=r
Y=r
Z=y
goto g
}
a:return
e:ai= *_i32(a,uint32(p)+16)
aj=Fn37997(m,p+20)
a=m.M
if ai==aj{C=p
goto m
}
f=o
g=16
h=1
i=9
goto b
l:z=1
A=Fn11520(m,o,z)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if A!=0{p=A
goto e
}
f=o
g=16
h=z
i=9
goto b
h:Fn11185(m)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if u!=0{goto x
}
Q= *(*int32)(unsafe.Add(a,_consts[89]))
if Q!=0{e=Q
goto i
}
R=Fn11243(m)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[89]))=R
e=R
i:d=Fn11241(m,C+20,9137603,P|8,0,e)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if d==0{goto y
}
ay= *_i32(a,uint32(d))
if ay==27830688{goto z
}
A:w= *_i64(a,uint32(b)+24)
if w==0{goto j
}
if w<=0{goto B
}
T=0
C:aB=Fn11225(m,d,w,T)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if 0<=aB{goto j
}
aD=Fn11207(m,d,3)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
Fn11186(m,e)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
aQ= *_i64(a,uint32(b)+24)
*_i64(a,uint32(b))=aQ
Fn10898(m,0,2,8782800,b)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto d
c: *_i64(a,uint32(b)+16)= -1
u=l
P=n
goto h
n:l=r
n=0
goto c
o:G=l0- -64
H=Fn11523(m,G,2)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if H!=2{c=base.B2i32(H!=0)
goto f
}
f=G
g=2
h=F
i=9
goto b
p:l=0
n=c
goto c
q:k=I
goto s
r:f=I
g=15
h=3
i=q
goto b
t:aO= *_i64(a,uint32(s))
*_i64(a,uint32(b)+24)=aO
goto u
v:N=1
if L==N{l=k
n=c
goto c
}
O=5
ao=Fn11526(m,t,b+16,O)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if ao==0{f=t
g=N
h=O
i=q
goto b
}
aP= *_i64(a,uint32(b)+16)
ab=aP
goto w
x:as= *(*int32)(unsafe.Add(a,_consts[90]))
at=Fn13505(m,u,8450230,as)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
e=at
goto i
y:Fn11186(m,e)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto d
z:S=0
az=Fn11214(m,d,2,S,S)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto A
j:ac=4026531840
x= *_i64(a,uint32(b)+16)
if uint64(ac)<=uint64(x){goto D
}
ad=x
E:if x<0{goto F
}
U=base.I32_wrap_i64(ad)
G:v=Fn11229(m,d,U)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if v!=0{goto H
}
aJ= *(*int32)(unsafe.Add(a,_consts[50]))
*_i32(a,uint32(l1))=aJ
W=6
I: *_i32(a,uint32(l1)+8)=W
aK=Fn11207(m,d,3)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
Fn11186(m,e)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto d
B:T=2
goto C
D:ad=ac
goto E
F:U= -1
goto G
H: *_i32(a,uint32(l1))=v
aI=int32(*_u8(a,uint32(v)+4))
if aI&64!=0{goto J
}
V=262
K:W=V
goto I
J:V=6
goto K
}
func Fn8973(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,ae,af,ag,b,q,D,ah,f,E,r,F,t,ai,aj,G int32
var H,ak,u,al,v,I,J,K,am,an,i,w,ao,L,ap,aq int32
var j,k,l,n,ar,s,as,x,N,O,P,at,au,av,Q,R int32
var aw,S,T,ax,ay,az,U,c,aA,V,aB,aC,W,y,aD,X int32
var aE,aF,aG,aH,aI,Y,z,A,aJ,aK,B,C,aL,d,e,aM int32
var aN,aO,o,aP,aQ,p,aR,Z,aa,ab,ac,aS,aT,aU,h,aV int32
var ad int32
var aW int64
g=0
ae=m.G0
af=m.G4
if ae-af<65536{goto l
}
ag=m.G0
b=ag-32
m.G0=b
*_i64(a,uint32(b)+24)=0
*_i64(a,uint32(b)+16)=1
q= *_i32(a,uint32(l0)+28)
if uint32(q-5)<=4294967291{goto m
}
f=l0+48
E=1
r=9
F=int32(*_u8(a,uint32(l0)+56))
if uint32(E)<uint32((F-7)&255){j=E
k=f
l=r
n=6
goto c
}
if q==1{goto n
}
t=l0- -64
ai=int32(*_u8(a,uint32(l0)+72))
if ai==6{goto o
}
G=2
H=Fn11520(m,t,G)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
if H!=0{u=H
goto f
}
j=G
k=t
l=r
n=4
c:Fn11503(m,l,j,0,n,k)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
g:m.G0=b+32
return
l:base.Wasm_trap_unreachable()
for{}
h:if x&255==8{goto p
}
W=x
q:y=0
switch W&255-7{case 0:goto r
case 1:goto s
default:z=y
A=y
}
i:aJ= *_i32(a,uint32(b)+16)
Fn8972(m,z,b+24,N,P,0,A,O,aJ)
a=m.M
aK=m.ExcPending
if aK!=0{goto b
}
B= *_i32(a,uint32(b)+24)
if B!=0{goto t
}
aU= *(*int32)(unsafe.Add(a,_consts[50]))
h=aU
d: *_i32(a,uint32(l1))=h
aV= *_i32(a,uint32(h)+4)
if aV&64!=0{goto u
}
ad=262
v: *_i32(a,uint32(l1)+8)=ad
goto g
e:as=int32(*_u8(a,uint32(l0)+56))
x=as
N=u+20
O=s
P=al
goto h
m:D=1
Fn11502(m,D,4)
a=m.M
ah=m.ExcPending
if ah==0{j=g
k=g
l=D
n=0
goto c
}
b:return
n:x=F
N=0
O=g
P=g
goto h
f:al= *_i32(a,uint32(u)+16)
if uint32(q)<3{goto w
}
v=l0+80
I=int32(*_u8(a,uint32(l0)+88))
if I!=6{goto x
}
an= *_i32(a,uint32(v))
i=an
j:if q!=4{s=i
goto e
}
w=l0+96
ao=int32(*_u8(a,uint32(l0)+104))
if ao==4{goto y
}
L=4
ap=Fn11526(m,w,b+16,L)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
if ap!=0{s=i
goto e
}
j=L
k=w
l=r
n=0
goto c
o:aj= *_i32(a,uint32(t))
u=aj
goto f
w:s=g
goto e
x:if I==1{i=g
goto j
}
J=3
K=Fn11520(m,v,J)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
if K!=0{i=K
goto j
}
j=J
k=v
l=r
n=5
goto c
y:aW= *_i64(a,uint32(w))
*_i64(a,uint32(b)+16)=aW
s=i
goto e
p:at= *_i32(a,uint32(f))
au= *_i32(a,uint32(at)+16)
av=int32(*_u8(a,uint32(au)+19))
if av&16!=0{goto z
}
V=0
Fn10898(m,V,8192,9078757,V)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
aC=int32(*_u8(a,uint32(l0)+56))
W=aC
goto q
z:Q=int32(*_u8(a,uint32(f)+8))
if Q==10{goto A
}
S=f
T=Q
B:switch T&255-2{case 0:goto C
case 1:goto D
case 2:goto E
case 3:goto F
case 4:goto G
case 5:goto H
case 6:goto I
case 7:goto J
case 8,9,13,15:goto K
case 10:goto L
case 11:goto M
case 12:goto N
case 14:goto O
case 16:goto P
case 17:goto Q
default:U=8793884
}
R:c=U
a: *_i32(a,uint32(b))=c
Fn11510(m,1,8755121,b)
a=m.M
aA=m.ExcPending
if aA!=0{goto b
}
goto g
P:U=8787396
goto R
D:c=8879606
goto a
C:c=8905609
goto a
K:base.Wasm_trap_unreachable()
for{}
Q:c=8524527
goto a
O:c=9023364
goto a
N:c=9017202
goto a
H:c=8423666
goto a
M:c=8952703
goto a
L:c=8952984
goto a
J:c=8987399
goto a
G:c=8850815
goto a
F:c=8524692
goto a
E:c=8482294
goto a
I:ax= *_i32(a,uint32(S))
ay= *_i32(a,uint32(ax)+16)
az= *_i32(a,uint32(ay)+4)
c=az+20
goto a
A:R= *_i32(a,uint32(f))
aw=int32(*_u8(a,uint32(R)+16))
S=R+8
T=aw
goto B
s:X= *_i32(a,uint32(l0)+48)
aE= *_i32(a,uint32(X)+20)
aF= *_i32(a,uint32(aE)+56)
aG=m.T0[aF].(func(*base.Module,int32)int32)(m,X)
a=m.M
aH=m.ExcPending
if aH!=0{goto b
}
aI=int32(*_u8(a,uint32(l0)+56))
if aI==8{goto S
}
Y=0
T:z=aG
A=Y
goto i
r:aD= *_i32(a,uint32(f))
z=aD
A=y
goto i
S:Y=f
goto T
t:C=0
aL= *_i32(a,uint32(B)+16)
*_u8(a,uint32(B+aL)+20)=uint8(C)
d= *_i32(a,uint32(b)+24)
if d==C{h=C
goto d
}
e= *_i32(a,uint32(d)+16)
aM= *_i32(a,uint32(b)+28)
if uint32(aM)<=uint32(e){goto U
}
aN=int32(*_u8(a,uint32(d)+4))
if aN&64!=0{goto k
}
aO= *_i32(a,uint32(d))
if aO!=1{goto k
}
o=Fn11467(m,d,1,e,24)
a=m.M
aP=m.ExcPending
if aP!=0{goto b
}
*_i64(a,uint32(o)+8)=0
*_i32(a,uint32(o)+16)=e
aQ= *_i32(a,uint32(o)+4)
*_i32(a,uint32(o)+4)=aQ& -513
*_i32(a,uint32(b)+28)=e
h=o
goto d
U:h=d
goto d
k:p=Fn11462(m,(e+28)&-8)
a=m.M
aR=m.ExcPending
if aR!=0{goto b
}
*_i32(a,uint32(p)+16)=e
*_i64(a,uint32(p))=94489280513
*_i64(a,uint32(p)+8)=0
Z= *_i32(a,uint32(d)+16)
if uint32(e)<uint32(Z){goto V
}
aa=Z
W:ab=aa+1
if ab!=0{goto X
}
Y:aS=int32(*_u8(a,uint32(d)+4))
if aS&64==0{goto Z
}
aa: *_i32(a,uint32(b)+28)=e
h=p
goto d
V:aa=e
goto W
X:ac=20
base.MemoryCopy(m,p+ac,d+ac,ab)
goto Y
Z:aT= *_i32(a,uint32(d))
*_i32(a,uint32(d))=aT-1
goto aa
u:ad=6
goto v
}
func Fn9658(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,y,c,i,z,j,A,d,k,l,n,B,C,D,E,F int32
var b,o,G,H,I,J,K,L,N,O,P,Q,R,S,T,U int32
var V,W,X,Y,Z,aa,ab,p,ac,ad,ae,af,q,ag,ah,ai int32
var aj,ak,al,am,an,ao,ap,aq,ar,as,at,au,av,aw,ax,ay int32
var az,aA,r,aB,aC,aD,aE,s,t,aF,aG,e,aH,u,aI,v int32
var w,f,aJ int32
var aK,x,g,aL int64
_,_,_,_=I,Z,ai,ay
h=0
y=m.G0
c=y-16
m.G0=c
i=1
z= *_i32(a,uint32(l0)+28)
if z!=i{goto e
}
d=l0+48
k=int32(*_u8(a,uint32(l0)+56))
if k!=4{goto f
}
x= *_i64(a,uint32(d))
*_i64(a,uint32(c)+8)=x
g=x
g:F=m.G0
b=F-80
m.G0=b
if g<0{goto h
}
if uint64(g)<65536{s=0
goto i
}
q=Fn13254(m)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(b)+40)=775
*_i32(a,uint32(b)+32)=q
ah= *(*int32)(unsafe.Add(a,_consts[91]))
ai=Fn11547(m,b- -64,ah)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak= *(*int32)(unsafe.Add(a,_consts[91]))
al= *_i32(a,uint32(b)+64)
Fn11637(m,ak,al,8450068,7,9844351)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *(*int32)(unsafe.Add(a,_consts[92]))
ao=Fn11959(m,an,8963150)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
*_i32(a,uint32(b)+56)=776
*_i32(a,uint32(b)+48)=ao
aq= *(*int32)(unsafe.Add(a,_consts[91]))
ar= *_i32(a,uint32(b)+64)
as= *(*int32)(unsafe.Add(a,_consts[86]))
at= *_i32(a,uint32(as)+20)
Fn11630(m,aq,ar,at,b+48)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av= *(*int32)(unsafe.Add(a,_consts[91]))
aw= *_i32(a,uint32(b)+64)
Fn11634(m,av,aw,8911993,7,1)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay=Fn13301(m,q,b- -64)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
*_i32(a,uint32(b)+16)=8468567
*_i32(a,uint32(b)+20)=9560758
*_i32(a,uint32(b)+24)=8963150
*_i32(a,uint32(b)+28)=9560404
aA= *(*int32)(unsafe.Add(a,_consts[93]))
r=Fn11991(m,aA,0,8605818,b+16)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC= *_i32(a,uint32(r)+16)
Fn11631(m,aC,r,8551057,6,b+32)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
Fn13803(m,b+32)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
c:s= -1
i:m.G0=b+80
if s== -1{goto b
}
t= *_i32(a,uint32(l0)+16)
aF= *_i32(a,uint32(t)+16)
aL= *_i64(a,uint32(c)+8)
Fn11635(m,aF,t,8468567,4,aL)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
j:e= *_i32(a,uint32(l0)+16)
aH= *_i32(a,uint32(l0)+20)
u= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=u
*_i32(a,uint32(l1)+4)=aH
*_i32(a,uint32(l1))=e
if u&65280==0{goto b
}
aI= *_i32(a,uint32(e))
*_i32(a,uint32(e))=aI+1
b:m.G0=c+16
return
d:Fn11503(m,w,f,0,f,v)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto b
e:j=1
Fn11502(m,j,j)
a=m.M
A=m.ExcPending
if A==0{v=h
w=i
f=h
goto d
}
a:return
f:l=1
if k==l{goto k
}
D=Fn11526(m,d,c+8,1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D==0{v=d
w=9
f=l
goto d
}
aK= *_i64(a,uint32(c)+8)
g=aK
goto g
k:n= *_i32(a,uint32(l0)+16)
B= *_i32(a,uint32(n)+16)
Fn11632(m,B,n,8468567,4)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto j
h:o=Fn13254(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(b)+40)=775
*_i32(a,uint32(b)+32)=o
H= *(*int32)(unsafe.Add(a,_consts[91]))
I=Fn11547(m,b- -64,H)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *(*int32)(unsafe.Add(a,_consts[91]))
L= *_i32(a,uint32(b)+64)
Fn11637(m,K,L,8450068,7,9844351)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *(*int32)(unsafe.Add(a,_consts[92]))
P=Fn11959(m,O,9018979)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(b)+56)=776
*_i32(a,uint32(b)+48)=P
R= *(*int32)(unsafe.Add(a,_consts[91]))
S= *_i32(a,uint32(b)+64)
T= *(*int32)(unsafe.Add(a,_consts[86]))
U= *_i32(a,uint32(T)+20)
Fn11630(m,R,S,U,b+48)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *(*int32)(unsafe.Add(a,_consts[91]))
X= *_i32(a,uint32(b)+64)
Fn11634(m,W,X,8911993,7,1)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z=Fn13301(m,o,b- -64)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(b))=8468567
*_i32(a,uint32(b)+4)=9560758
*_i32(a,uint32(b)+8)=9018979
*_i32(a,uint32(b)+12)=9560404
ab= *(*int32)(unsafe.Add(a,_consts[93]))
p=Fn11991(m,ab,0,8605818,b)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *_i32(a,uint32(p)+16)
Fn11631(m,ad,p,8551057,6,b+32)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
Fn13803(m,b+32)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto c
goto c
}
func Fn12345(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var S,T,U,V,n,v,w,W,h,o,x,y,z,A,f,c int32
var X,B,Y,Z,aa,ab,d,C,D,ac,E,ad,F,ae,b,af int32
var ag,ah,ai,aj,G,ak,al,am,g,an,i,ao,j,H,I,ap int32
var aq,e,ar,p,J,as,at,k,au,av,aw,ax,l,ay,q,az int32
var aA,r,K,aB,aC,aD,s,aE,L,aF,N,aG,aH,aI,aJ,t int32
var aK,O,aL,P,aM,aN,aO,aP,aQ,u,aR,Q,aS,R,aT,aU int32
var aV,aW int32
_=aw
S=m.G0
T=m.G4
if S-T<65536{goto k
}
U=m.G0
m.G0=U-32
*_i32(a,uint32(l0))=l1
V= *_i32(a,uint32(l1)+4)
n=l0+V
v=int32(*_u8(a,uint32(n)+8))
if v==12{goto l
}
h=n
o=v
m:x=o&255
if x!=7{goto n
}
f=h
o:c= *_i32(a,uint32(f))
X= *_i32(a,uint32(c))
if uint32(X)<2{goto p
}
B=Fn13279(m,c)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(f)+8)=775
*_i32(a,uint32(f))=B
Z=int32(*_u8(a,uint32(c)+4))
if Z&64!=0{g=B
goto c
}
aa= *_i32(a,uint32(c))
*_i32(a,uint32(c))=aa-1
ab= *_i32(a,uint32(f))
g=ab
c:an= *_i32(a,uint32(l1)+8)
i=Fn12348(m,g,an,l0)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if i==0{goto e
}
j= *_i32(a,uint32(l1)+32)
H=int32(*_u8(a,uint32(l1)+53))
if H&6!=0{goto q
}
switch H-1{case 0:goto r
default:e=0
case 7:goto s
}
d:ar=int32(*_u8(a,uint32(i)+8))
if ar!=10{k=i
goto g
}
p= *_i32(a,uint32(i))
J=p+8
as= *_i32(a,uint32(p)+24)
if as==0{k=J
goto g
}
Fn12339(m,p,e,l1,l0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
l=J
t:ay=int32(*_u8(a,uint32(l1)+27))
if ay==0{goto h
}
q= *_i32(a,uint32(l))
az= *_i32(a,uint32(l)+4)
aA= *_i32(a,uint32(l1)+12)
r=l0+aA
K= *_i32(a,uint32(l)+8)
*_i32(a,uint32(r)+8)=K
*_i32(a,uint32(r)+4)=az
*_i32(a,uint32(r))=q
if K&65280==0{goto h
}
aB= *_i32(a,uint32(q))
*_i32(a,uint32(q))=aB+1
h:aC=int32(*_u8(a,uint32(l1)+53))
if aC&6==0{goto b
}
aD= *_i32(a,uint32(l1)+32)
s=l0+aD
aE=int32(*_u8(a,uint32(s)+9))
if aE==0{goto b
}
L= *_i32(a,uint32(s))
aF= *_i32(a,uint32(L))
N=aF-1
*_i32(a,uint32(L))=N
if N!=0{goto b
}
aG= *_i32(a,uint32(s))
Fn13802(m,aG)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
b:aQ= *_i32(a,uint32(l1)+4)
u=l0+aQ
aR=int32(*_u8(a,uint32(u)+9))
if aR==0{goto i
}
Q= *_i32(a,uint32(u))
aS= *_i32(a,uint32(Q))
R=aS-1
*_i32(a,uint32(Q))=R
if R!=0{goto i
}
aT= *_i32(a,uint32(u))
Fn13802(m,aT)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
i:aV= *_i32(a,uint32(l0))
aW=m.G0
m.G0=aW+32
return aV+56
k:base.Wasm_trap_unreachable()
for{}
l:w= *_i32(a,uint32(n))
W=int32(*_u8(a,uint32(w)+8))
h=w
o=W
goto m
e:aI=int32(*_u8(a,uint32(l1)+53))
if aI&6==0{goto f
}
aJ= *_i32(a,uint32(l1)+32)
t=l0+aJ
aK=int32(*_u8(a,uint32(t)+9))
if aK==0{goto f
}
O= *_i32(a,uint32(t))
aL= *_i32(a,uint32(O))
P=aL-1
*_i32(a,uint32(O))=P
if P!=0{goto f
}
aM= *_i32(a,uint32(t))
Fn13802(m,aM)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
f:aO=int32(*_u8(a,uint32(l1)+27))
if aO==0{goto b
}
aP= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aP)+8)=1
goto b
j:D=C&255
if D==8{goto u
}
if uint32(D)<=2{goto v
}
al= *_i32(a,uint32(l1)+8)
Fn12347(m,d,al,l1,l0)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto e
n:if x!=10{d=h
C=o
goto j
}
y= *_i32(a,uint32(h))
z=y+8
A=int32(*_u8(a,uint32(y)+16))
if A!=7{d=z
C=A
goto j
}
f=z
goto o
p:g=c
goto c
a:return 0
u:ac= *_i32(a,uint32(d))
E= *_i32(a,uint32(l1)+8)
ad= *_i32(a,uint32(E)+12)
if ad==1{goto w
}
F=0
x:Fn12346(m,ac,E+F,l1,l0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto b
w:F=16
goto x
v:b=Fn13254(m)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(d))=b
ag=int32(*_u8(a,uint32(d)+8))
*_i32(a,uint32(d)+8)=775
if ag!=2{g=b
goto c
}
ah= *_i32(a,uint32(b))
*_i32(a,uint32(b))=ah+1
Fn13870(m,8192,9041323,0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *_i32(a,uint32(b))
G=aj-1
*_i32(a,uint32(b))=G
if G!=0{g=b
goto c
}
Fn13315(m,b)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto e
q:e=l0+j
goto d
s:I=l0+j
ap=int32(*_u8(a,uint32(I)+8))
if ap!=0{e=I
goto d
}
Fn12090(m,j,l0)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
e=28089048
goto d
r:e=j
goto d
g:au= *_i32(a,uint32(l1)+16)
av= *_i32(a,uint32(au<<2)+uint32(_consts[94]))
aw=m.T0[av].(func(*base.Module,int32,int32,int32)int32)(m,k,k,e)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
l=k
goto t
}
func Fn12627(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ac,ad,ae,af,ag,ah,b,q,ai,r,F,G,aj,k,H,I int32
var J,ak,K,c,al,e,am,s,f,an,d,L,N,ao,t,ap int32
var aq,ar,as,at,u,au,v,av,O,aw,ax,ay,az,g,P,aA int32
var Q,aB,w,i,x,aC,R,y,S,l,n,T,aD,aE,U,z int32
var V,A,o,W,aF,aG,B,aH,aI,aJ,h,aK,aL,p,aM,aN int32
var aO,aP,aQ,X,aR,aS,Y,aT,C,aU,Z,aV,j,aW,D,E int32
var aX,aa,aY,aZ,a0,a1 int32
var ab,a2,a3 int64
ac=m.G0
ad=m.G4
if ac-ad<65536{goto l
}
ae=m.G0
m.G0=ae-32
*_i32(a,uint32(l0))=l1
af= *_i32(a,uint32(l1)+16)
ag= *_i32(a,uint32(l0)+40)
ah= *_i32(a,uint32(l1)+12)
b=l0+ah
q= *_i32(a,uint32(l1)+8)
ai= *_i32(a,uint32(l1)+4)
r=l0+ai
F=int32(*_u8(a,uint32(r)+8))
if F==12{goto m
}
k=r
H=F
n:I=H&255
if I!=8{goto o
}
K=k
p:c= *_i32(a,uint32(K))
al= *_i32(a,uint32(c)+16)
e=af+ag
am= *_i32(a,uint32(e))
if al==am{goto q
}
*_i32(a,uint32(e)+8)=0
*_i64(a,uint32(e))=0
c:W= *_i32(a,uint32(q))
aF= *_i32(a,uint32(c)+20)
aG= *_i32(a,uint32(aF)+36)
B=m.T0[aG].(func(*base.Module,int32,int32,int32,int32)int32)(m,c,W,2,e)
a=m.M
aH=m.ExcPending
if aH!=0{goto b
}
if B==0{goto r
}
aQ=int32(*_u8(a,uint32(B)+8))
if aQ!=15{X=B
goto e
}
*_i32(a,uint32(b)+8)=15
a:aS= *_i32(a,uint32(l1)+4)
Y=l0+aS
aT=int32(*_u8(a,uint32(Y)+9))
if aT==0{goto f
}
C= *_i32(a,uint32(Y))
aU= *_i32(a,uint32(C))
Z=aU-1
*_i32(a,uint32(C))=Z
if Z!=0{goto f
}
aV= *_i32(a,uint32(l1)+12)
j=l0+aV
aW=int32(*_u8(a,uint32(j)+8))
if aW!=12{goto g
}
D= *_i32(a,uint32(j))
E= *_i32(a,uint32(D))
aX= *_i32(a,uint32(D)+4)
aa= *_i32(a,uint32(D)+8)
*_i32(a,uint32(j)+8)=aa
*_i32(a,uint32(j)+4)=aX
*_i32(a,uint32(j))=E
if aa&65280==0{goto g
}
aY= *_i32(a,uint32(E))
*_i32(a,uint32(E))=aY+1
g:Fn13802(m,C)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto b
}
f:a0= *_i32(a,uint32(l0))
a1=m.G0
m.G0=a1+32
return a0+28
l:base.Wasm_trap_unreachable()
for{}
h:Fn12307(m,k,q,l1,l0)
a=m.M
aR=m.ExcPending
if aR!=0{goto b
}
*_i32(a,uint32(b)+8)=15
goto a
m:G= *_i32(a,uint32(r))
aj=int32(*_u8(a,uint32(G)+8))
k=G
H=aj
goto n
o:if I!=10{goto h
}
J= *_i32(a,uint32(k))
ak=int32(*_u8(a,uint32(J)+16))
if ak!=8{goto h
}
K=J+8
goto p
q:s= *_i32(a,uint32(e)+4)
if 16<=s{goto s
}
if 0<s{goto c
}
g= *_i32(a,uint32(c)+24)
if g==0{goto c
}
P= *_i32(a,uint32(g))
if 2<=uint32(P){goto t
}
w=g
u:i= *_i32(a,uint32(q))
x= *_i32(a,uint32(w)+16)
aC= *_i32(a,uint32(w)+12)
ab= *_i64(a,uint32(i)+8)
R= *_i32(a,uint32(x+(aC|base.I32_wrap_i64(ab))<<2))
if R== -1{goto v
}
y=R+x
S= *_i32(a,uint32(y)+24)
if S==i{A=y
goto i
}
l=y
n=S
w:a2= *_i64(a,uint32(l)+16)
if a2!=ab{goto d
}
if n==0{goto d
}
T= *_i32(a,uint32(n)+16)
aD= *_i32(a,uint32(i)+16)
if T!=aD{goto d
}
aE=Fn37983(m,n+20,i+20,T)
a=m.M
if aE==0{A=l
goto i
}
d:U= *_i32(a,uint32(l)+12)
if U== -1{goto x
}
z=U+x
V= *_i32(a,uint32(z)+24)
if V!=i{l=z
n=V
goto w
}
A=z
i:o=A
j:if o==0{goto c
}
*_i32(a,uint32(b)+8)=12
*_i32(a,uint32(b))=o
goto a
s:f=s+c
an=int32(*_u8(a,uint32(f)+8))
if an==0{goto c
}
*_i32(a,uint32(b)+8)=12
*_i32(a,uint32(b))=f
d= *_i32(a,uint32(e)+8)
if d==0{goto a
}
L= *_i32(a,uint32(d)+4)
if L&7296==0{goto a
}
if L&128==0{goto y
}
z:au=int32(*_u8(a,uint32(f)+8))
if au==8{goto A
}
ax=int32(*_u8(a,uint32(d)+4))
if ax&128!=0{goto B
}
Fn12056(m,d,8411317)
a=m.M
az=m.ExcPending
if az!=0{goto b
}
C: *_i32(a,uint32(b)+8)=15
goto a
y:N= *(*int32)(unsafe.Add(a,_consts[95]))
if N==0{goto D
}
t=N
E:ap= *_i32(a,uint32(d)+20)
if t==ap{goto F
}
aq=int32(*_u8(a,uint32(d)+5))
if aq&8==0{goto G
}
ar= *_i32(a,uint32(d)+32)
as= *_i32(a,uint32(ar)+20)
at=Fn13547(m,as,t)
a=m.M
u=at
k:if u!=0{goto a
}
goto z
D:ao=Fn12017(m)
a=m.M
t=ao
goto E
F:u=1
goto k
G:u=0
goto k
A:v= *_i32(a,uint32(f))
av= *_i32(a,uint32(f)+4)
O= *_i32(a,uint32(f)+8)
*_i32(a,uint32(b)+8)=O
*_i32(a,uint32(b)+4)=av
*_i32(a,uint32(b))=v
if O&65280==0{goto a
}
aw= *_i32(a,uint32(v))
*_i32(a,uint32(v))=aw+1
goto a
B:Fn12054(m,d)
a=m.M
ay=m.ExcPending
if ay==0{goto C
}
b:return 0
t:aA=int32(*_u8(a,uint32(g)+4))
if aA&64==0{goto H
}
I:Q=Fn13279(m,g)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
*_i32(a,uint32(c)+24)=Q
w=Q
goto u
H: *_i32(a,uint32(g))=P-1
goto I
v:o=0
goto j
x:o=0
goto j
e: *_i32(a,uint32(b)+8)=12
*_i32(a,uint32(b))=X
goto a
r:aI= *_i32(a,uint32(c)+20)
aJ= *_i32(a,uint32(aI)+20)
h=m.T0[aJ].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,c,W,2,e,b)
a=m.M
aK=m.ExcPending
if aK!=0{goto b
}
if b==h{goto J
}
aP= *(*int32)(unsafe.Add(a,_consts[3]))
if aP==0{X=h
goto e
}
*_i32(a,uint32(b)+8)=15
goto a
J:aL=int32(*_u8(a,uint32(h)+8))
if aL!=10{goto a
}
p= *_i32(a,uint32(h))
aM= *_i32(a,uint32(p))
if aM!=1{goto a
}
a3= *_i64(a,uint32(p)+8)
aN= *_i32(a,uint32(p)+16)
*_i32(a,uint32(h)+8)=aN
*_i64(a,uint32(h))=a3
Fn11458(m,p)
a=m.M
aO=m.ExcPending
if aO!=0{goto b
}
goto a
goto a
}
func Fn13305(m*base.Module,l0 int32,l1 int64)int32{a:=m.M
var p,q,R,r,S,T,U,e,V,W,X,Y,Z,b,aa,ab int32
var ac,ad,ae,af,ag,i,ah,ai,s,aj,ak,al,c,am,an,ao int32
var ap,t,u,v,j,w,aq,x,ar,y,z,f,as,A,at,au int32
var av,B,C,D,g,aw,E,ax,ay,az,h,F,k,G,H,l int32
var I,J,K,L,N,aA,n,o int32
var O,d,aB,aC,P,Q int64
_,_,_,_=T,W,Y,au
p= *_i32(a,uint32(l0)+8)
if p&4!=0{goto h
}
if p&8!=0{goto i
}
aq= *_i32(a,uint32(l0)+28)
x= *_i32(a,uint32(l0)+16)
ar= *_i32(a,uint32(l0)+12)
y= *_i32(a,uint32(x+(ar|base.I32_wrap_i64(l1))<<2))
if y!= -1{goto j
}
k:at= *_i32(a,uint32(l0)+20)
if uint32(at)<uint32(aq){goto b
}
au=Fn13288(m,l0,0)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
b:B= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=B+1
C= *_i32(a,uint32(l0)+16)
D=B<<5
g=C+D
aw= *_i32(a,uint32(l0)+12)
E=(aw|base.I32_wrap_i64(l1))<<2
ax= *_i32(a,uint32(C+E))
*_i32(a,uint32(g)+12)=ax
ay= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(ay+E))=D
aC= *_i64(a,uint32(l0)+40)
if aC<=l1{goto l
}
m: *_i32(a,uint32(g)+24)=0
*_i64(a,uint32(g)+16)=l1
az= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=az+1
n=g
n: *_i32(a,uint32(n)+8)=1
o=n
d:return o
c:h=base.I32_wrap_i64(l1)
F= *_i32(a,uint32(l0)+16)
k= *_i32(a,uint32(l0)+20)
if uint64(l1)<=uint64(base.I64_extend_i32_u(k)){goto e
}
if k==h{goto e
}
G=4
H=k<<(uint(G)%32)
l=H+F+8
I=h<<(uint(G)%32)-H
o: *_i32(a,uint32(l))=0
J=16
K=I-J
if K!=0{l=l+J
I=K
goto o
}
e:L=1
N=h+L
*_i32(a,uint32(l0)+20)=N
*_i64(a,uint32(l0)+40)=base.I64_extend_i32_u(N)
aA= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=aA+L
n=F+h<<4
goto n
h:q= *_i32(a,uint32(l0)+20)
if uint64(l1)<uint64(base.I64_extend_i32_u(q)){goto p
}
e= *_i32(a,uint32(l0)+28)
O=base.I64_extend_i32_u(e)
if uint64(l1)<uint64(O){goto c
}
if uint64(O)<=uint64(int64(uint64(l1)>>1)){goto f
}
V= *_i32(a,uint32(l0)+24)
if uint32(V)<=uint32(int32(uint32(e)>>1)){goto f
}
W=Fn13260(m,l0,0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto c
p:R= *_i32(a,uint32(l0)+16)
r=R+base.I32_wrap_i64(l1)<<4
S=int32(*_u8(a,uint32(r)+8))
if S!=0{o=r
goto d
}
T=Fn13267(m,l0,0)
a=m.M
U=m.ExcPending
if U==0{goto b
}
a:return 0
f:if uint32(e)<=uint32(q){goto q
}
r:Y=Fn13267(m,l0,0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto b
q: *_i32(a,uint32(l0)+28)=e<<1
goto r
i:b= *_i32(a,uint32(l0)+28)
if uint64(l1)<uint64(base.I64_extend_i32_u(b)){goto s
}
aj=int32(*_u8(a,uint32(l0)+4))
if aj&128!=0{goto t
}
if b==8{goto u
}
ao=Fn11462(m,b*40)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
t=ao
v:u=0
v=u-b<<1
*_i32(a,uint32(l0)+12)=v
*_i32(a,uint32(l0)+8)=16
j=b<<3
w=t+j
*_i32(a,uint32(l0)+16)=w
if j==u{goto b
}
base.MemoryFill(m,w+v<<2,int32(255),j)
goto b
s:aa=int32(*_u8(a,uint32(l0)+4))
if aa&128!=0{goto w
}
if b==8{goto x
}
af=Fn11462(m,b<<4|8)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
i=af
g:ah=20
*_u8(a,uint32(l0)+8)=uint8(ah)
ai= *_i32(a,uint32(l0)+12)
s=i-ai<<2
*_i32(a,uint32(l0)+16)=s
*_i64(a,uint32(s-8))= -1
goto c
w:ab=Fn11413(m,b<<4|8)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
i=ab
goto g
x:ad=Fn11446(m)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
i=ad
goto g
t:ak=Fn11413(m,b*40)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
t=ak
goto v
u:c=Fn11450(m)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*_i32(a,uint32(l0)+12)= -16
an=16
*_u8(a,uint32(l0)+8)=uint8(an)
d= -1
*_i64(a,uint32(c))=d
*_i64(a,uint32(c)+8)=d
*_i64(a,uint32(c)+16)=d
*_i64(a,uint32(c)+24)=d
*_i64(a,uint32(c)+32)=d
*_i64(a,uint32(c)+40)=d
*_i64(a,uint32(c)+48)=d
*_i64(a,uint32(c)+56)=d
*_i32(a,uint32(l0)+16)=c- -64
goto b
j:z=y
y:f=z+x
aB= *_i64(a,uint32(f)+16)
if l1==aB{goto z
}
A:A= *_i32(a,uint32(f)+12)
if A!= -1{z=A
goto y
}
goto k
z:as= *_i32(a,uint32(f)+24)
if as==0{o=f
goto d
}
goto A
l:P=l1+1
if P<l1{goto B
}
Q=P
C: *_i64(a,uint32(l0)+40)=Q
goto m
B:Q=9223372036854775807
goto C
}
func Fn13730(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var ao,d,g,A,B,ap,e,aq,ar,C,D,E,F,G,H,q int32
var as,r,s,I,J,K,L,t,N,O,P,at,k,Q,au,f int32
var R,h,av,aw,S,j,b,ax,T,ay,u,az,U,v,V,l int32
var n,W,aA,aB,X,w,Y,x,o,aC,aD,Z,aE,aa,aF,c int32
var aG,aH,aI,aJ,aK,aL,aM,aN,ab,aO,aP,aQ,ac,aR,ad,aS int32
var ae,af,aT,p,ag,aU,i,ah,ai,aV,aW,y,aj,aX,ak,aY int32
var aZ,al,a0,am int32
var an,a1,a2,z,a3 int64
_,_,_=av,aJ,a1
ao=m.G0
d=ao-32
m.G0=d
g= *_i32(a,uint32(l0)+16)
if l3!=0{goto k
}
l:B=g
m:ap= *_i32(a,uint32(B)+24)
e=Fn13257(m,ap)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
Fn13265(m,e)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
C=0
if g!=0{goto n
}
H=C
o:q=Fn11462(m,H)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if g!=0{goto p
}
q:Fn11415(m,q)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if l3==0{goto d
}
p= *_i32(a,uint32(l0)+24)
if p==0{goto d
}
ag= *_i32(a,uint32(p)+20)
if ag==0{goto d
}
aU= *_i32(a,uint32(p)+16)
i=aU
ah=ag
ai=0
r:aV=int32(*_u8(a,uint32(p)+8))
if aV&4!=0{goto s
}
aW= *_i32(a,uint32(i)+24)
y=aW
aj=i+32
t:aX=int32(*_u8(a,uint32(i)+8))
switch aX{case 0,12:goto f
default:}
ak=Fn13285(m,e,y,i)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
aZ=int32(*_u8(a,uint32(ak)+9))
if aZ==0{goto f
}
al= *_i32(a,uint32(ak))
a0= *_i32(a,uint32(al))
*_i32(a,uint32(al))=a0+1
f:am=ah-1
if am!=0{i=aj
ah=am
ai=y
goto r
}
d:m.G0=d+32
return e
k:A= *_i32(a,uint32(l0)+24)
if A!=0{B=A
goto m
}
goto l
a:return 0
n:D=C
E=g
u:F=D+4
G= *_i32(a,uint32(E)+8)
if G!=0{D=F
E=G
goto u
}
H=F
goto o
p:r=q
s=g
I=0
v: *_i32(a,uint32(r))=s
J=I+1
K= *_i32(a,uint32(s)+8)
if K!=0{r=r+4
s=K
I=J
goto v
}
L=g+104
t=J
w:N=t-1
O= *_i32(a,uint32(q+N<<2))
P= *_i32(a,uint32(O)+124)
if P!=0{goto x
}
y:if 2<=t{t=N
goto w
}
goto q
x:at= *_i32(a,uint32(O)+120)
k=at
Q=P<<5
z:au=int32(*_u8(a,uint32(k+8)))
if au==0{goto b
}
f= *_i32(a,uint32(k))
R= *_i32(a,uint32(f)+4)
if R&16!=0{goto b
}
h= *_i32(a,uint32(f)+8)
if R&2==0{c=h
goto c
}
av=Fn11837(m,h,d+16,d+12,0)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
S= *_i32(a,uint32(d)+12)
j=Fn37997(m,S)
a=m.M
b=Fn11462(m,(j+28)&-8)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
*_i32(a,uint32(b)+16)=j
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
T=b+20
if j!=0{goto A
}
B:ay=0
*_u8(a,uint32(j+T))=uint8(ay)
an= *_i64(a,uint32(b)+8)
if an==0{goto C
}
z=an
D:u= *_i32(a,uint32(L)+16)
az= *_i32(a,uint32(L)+12)
U= *_i32(a,uint32(u+(az|base.I32_wrap_i64(z))<<2))
if U== -1{goto E
}
v=U+u
V= *_i32(a,uint32(v)+24)
if V==b{x=v
goto g
}
l=v
n=V
F:a3= *_i64(a,uint32(l)+16)
if a3!=z{goto e
}
if n==0{goto e
}
W= *_i32(a,uint32(n)+16)
aA= *_i32(a,uint32(b)+16)
if W!=aA{goto e
}
aB=Fn37983(m,n+20,b+20,W)
a=m.M
if aB==0{x=l
goto g
}
e:X= *_i32(a,uint32(l)+12)
if X== -1{goto G
}
w=X+u
Y= *_i32(a,uint32(w)+24)
if Y!=b{l=w
n=Y
goto F
}
x=w
g:o=x
h:if o==0{goto i
}
aC= *_i32(a,uint32(o))
aD=int32(*_u8(a,uint32(aC)+4))
if aD&1==0{goto i
}
c=b
c:if l1!=0{goto H
}
I:if l2==0{goto J
}
K: *_i32(a,uint32(d)+24)=13
*_i32(a,uint32(d)+16)=f
aJ=Fn13286(m,e,c,d+16)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
j:aQ= *_i32(a,uint32(f)+8)
if c==aQ{goto b
}
ac= *_i32(a,uint32(c)+4)
if ac&64!=0{goto b
}
aR= *_i32(a,uint32(c))
ad=aR-1
*_i32(a,uint32(c))=ad
if ad!=0{goto b
}
if ac&128!=0{goto L
}
Fn11415(m,c)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
b:ae=32
af=Q-ae
if af!=0{k=k+ae
Q=af
goto z
}
goto y
A:base.MemoryCopy(m,T,S,j)
goto B
i:Z= *_i32(a,uint32(b)+4)
if Z&64!=0{c=h
goto c
}
aE= *_i32(a,uint32(b))
aa=aE-1
*_i32(a,uint32(b))=aa
if aa!=0{c=h
goto c
}
if Z&128!=0{goto M
}
Fn11415(m,b)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
c=h
goto c
C:a1=Fn13772(m,b)
a=m.M
a2= *_i64(a,uint32(b)+8)
z=a2
goto D
E:o=0
goto h
G:o=0
goto h
M:Fn38023(m,b)
a=m.M
c=h
goto c
H:aG=Fn13549(m,l0,c,0)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if aG== -1{goto j
}
goto I
N:aL= *_i32(a,uint32(f))
aM=int32(*_u8(a,uint32(l0+aL)+8))
if aM==0{goto O
}
P:ab=Fn13290(m,e,c)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP= *_i32(a,uint32(f))
*_i32(a,uint32(ab)+8)=12
*_i32(a,uint32(ab))=l0+aP
goto j
J:aI= *_i32(a,uint32(f)+36)
if aI==0{goto N
}
goto K
O:aN= *_i32(a,uint32(e)+8)
*_i32(a,uint32(e)+8)=aN|32
goto P
L:Fn38023(m,c)
a=m.M
goto b
s:y=ai
aj=i+16
goto t
}
func Fn14492(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var ai,aj,z,A,B,ak,C,D,E,al,am,b,F,G,H,an int32
var ao,c,k,l,I,d,J,ap,aq,ar,n,as,K,L,N,O int32
var P,Q,e,f,at,au,R,av,aw,o,p,q,r,S,ax,T int32
var U,ay,V,az,aA,g,s,t,W,h,X,aB,aC,aD,u,aE int32
var Y,Z,aa,ab,ac,ad,i,j,aF,aG,ae,aH,aI,v,w,x int32
var y,af,aJ,ag,ah,aK,aL int32
_,_=al,aK
ai= *_i32(a,uint32(l0)+432)
if ai==0{goto f
}
z=l0+6796
A= *_i32(a,uint32(l0)+444)
B=16
ak= *_i32(a,uint32(l0)+440)
if ak!=0{b=z
F=A
G=B
goto g
}
C=z
D=A
E=B
h:al=Fn14597(m,l0,93,-1)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
b=C
F=D
G=E
g:H= *_i32(a,uint32(b)+12)
an=int32(*(*uint8)(unsafe.Add(a,_consts[96])))
if an==0{c=0
goto i
}
ao=Fn37997(m,9582306)
a=m.M
c=ao+1
i:k=H+c
l= *_i32(a,uint32(b)+8)
if uint32(k)<uint32(l){goto b
}
if l!=0{goto j
}
I=256
k:d=I
l:if uint32(d)<=uint32(k){d=d<<1
goto l
}
J= *_i32(a,uint32(b))
ap= *_i32(a,uint32(b)+4)
aq= *_i32(a,uint32(J))
ar= *_i32(a,uint32(aq)+4)
n=m.T0[ar].(func(*base.Module,int32,int32,int32)int32)(m,J,ap,d<<2)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if n==0{goto b
}
K= *_i32(a,uint32(b)+8)
L=(d-K)<<2
if L!=0{goto m
}
n: *_i32(a,uint32(b)+4)=n
*_i32(a,uint32(b)+8)=d
b:if c==0{goto c
}
N=c&3
O=H<<2
P= *_i32(a,uint32(b)+4)
Q=0
if 4<=uint32(c){goto o
}
p=Q
p:q=p+9582305
r=P+(p<<2+O)
S=N
q:ax=int32(*_i8(a,uint32(q)))
*_i32(a,uint32(r))=ax
T=1
U=S-T
if U!=0{q=q+T
r=r+4
S=U
goto q
}
c: *_i32(a,uint32(b)+12)=k
Fn14485(m,l0,G,l1,l2)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
V= *_i32(a,uint32(b)+12)
az=int32(*(*uint8)(unsafe.Add(a,_consts[100])))
if az==0{g=0
goto r
}
aA=Fn37997(m,9358032)
a=m.M
g=aA+1
r:s=V+g
t= *_i32(a,uint32(b)+8)
if uint32(s)<uint32(t){goto d
}
if t!=0{goto s
}
W=256
t:h=W
u:if uint32(h)<=uint32(s){h=h<<1
goto u
}
X= *_i32(a,uint32(b))
aB= *_i32(a,uint32(b)+4)
aC= *_i32(a,uint32(X))
aD= *_i32(a,uint32(aC)+4)
u=m.T0[aD].(func(*base.Module,int32,int32,int32)int32)(m,X,aB,h<<2)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if u==0{goto d
}
Y= *_i32(a,uint32(b)+8)
Z=(h-Y)<<2
if Z!=0{goto v
}
w: *_i32(a,uint32(b)+4)=u
*_i32(a,uint32(b)+8)=h
d:if g==0{goto e
}
aa=g&3
ab=V<<2
ac= *_i32(a,uint32(b)+4)
ad=0
if 4<=uint32(g){goto x
}
w=ad
y:x=w+9358031
y=ac+(w<<2+ab)
af=aa
z:aJ=int32(*_i8(a,uint32(x)))
*_i32(a,uint32(y))=aJ
ag=1
ah=af-ag
if ah!=0{x=x+ag
y=y+4
af=ah
goto z
}
e: *_i32(a,uint32(b)+12)=s
aK=Fn14597(m,l0,93,F)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
return
f:aj= *_i32(a,uint32(l0)+444)
C=l0+6796
D=aj
E=2
goto h
a:return
j:I=l
goto k
m:base.MemoryFill(m,n+K<<2,int32(0),L)
goto n
o:e=Q
f=O+P
A:at=int32(*_i8(a,uint32(e)+uint32(_consts[97])))
*_i32(a,uint32(f+12))=at
au=int32(*_i8(a,uint32(e)+uint32(_consts[98])))
*_i32(a,uint32(f+8))=au
R=4
av=int32(*_i8(a,uint32(e)+uint32(_consts[99])))
*_i32(a,uint32(f+R))=av
aw=int32(*_i8(a,uint32(e)+uint32(_consts[96])))
*_i32(a,uint32(f))=aw
o=e+R
if c&-4!=o{e=o
f=f+16
goto A
}
if N==0{goto c
}
p=o
goto p
s:W=t
goto t
v:base.MemoryFill(m,u+Y<<2,int32(0),Z)
goto w
x:i=ad
j=ac+ab
B:aF=int32(*_i8(a,uint32(i)+uint32(_consts[101])))
*_i32(a,uint32(j+12))=aF
aG=int32(*_i8(a,uint32(i)+uint32(_consts[102])))
*_i32(a,uint32(j+8))=aG
ae=4
aH=int32(*_i8(a,uint32(i)+uint32(_consts[103])))
*_i32(a,uint32(j+ae))=aH
aI=int32(*_i8(a,uint32(i)+uint32(_consts[100])))
*_i32(a,uint32(j))=aI
v=i+ae
if g&-4!=v{i=v
j=j+16
goto B
}
if aa==0{goto e
}
w=v
goto y
}
func Fn14494(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var Z,y,aa,ab,b,k,l,z,c,A,ac,ad,ae,n,af,B int32
var C,D,E,F,G,d,e,ag,ah,H,ai,aj,o,p,q,r int32
var I,ak,J,K,al,L,am,an,f,j,s,N,g,O,ao,ap int32
var aq,t,ar,P,Q,R,S,T,U,h,i,as,at,V,au,av int32
var u,v,w,x,W,aw,X,Y,ax,ay,az,aA,aB int32
Z= *_i32(a,uint32(l0)+448)
y= *_i32(a,uint32(l0)+uint32(_consts[104]))
aa=int32(*(*uint8)(unsafe.Add(a,_consts[105])))
if aa==0{b=0
goto g
}
ab=Fn37997(m,9335457)
a=m.M
b=ab+1
g:k=y+b
l= *_i32(a,uint32(l0)+uint32(_consts[106]))
if uint32(k)<uint32(l){goto b
}
if l!=0{goto h
}
z=256
i:c=z
j:if uint32(c)<=uint32(k){c=c<<1
goto j
}
A= *_i32(a,uint32(l0)+uint32(_consts[111]))
ac= *_i32(a,uint32(l0)+uint32(_consts[107]))
ad= *_i32(a,uint32(A))
ae= *_i32(a,uint32(ad)+4)
n=m.T0[ae].(func(*base.Module,int32,int32,int32)int32)(m,A,ac,c<<2)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if n==0{goto b
}
B= *_i32(a,uint32(l0)+uint32(_consts[106]))
C=(c-B)<<2
if C!=0{goto k
}
l: *_i32(a,uint32(l0)+uint32(_consts[107]))=n
*_i32(a,uint32(l0)+uint32(_consts[106]))=c
b:if b==0{goto c
}
D=b&3
E=y<<2
F= *_i32(a,uint32(l0)+uint32(_consts[107]))
G=0
if 4<=uint32(b){goto m
}
p=G
n:q=p+9335456
r=F+(p<<2+E)
I=D
o:ak=int32(*_i8(a,uint32(q)))
*_i32(a,uint32(r))=ak
J=1
K=I-J
if K!=0{q=q+J
r=r+4
I=K
goto o
}
c: *_i32(a,uint32(l0)+uint32(_consts[104]))=k
Fn14485(m,l0,16,l1,l2)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
L= *_i32(a,uint32(l0)+uint32(_consts[104]))
am=int32(*(*uint8)(unsafe.Add(a,_consts[112])))
if am==0{f=0
goto p
}
an=Fn37997(m,9357750)
a=m.M
f=an+1
p:j=L+f
s= *_i32(a,uint32(l0)+uint32(_consts[106]))
if uint32(j)<uint32(s){goto d
}
if s!=0{goto q
}
N=256
r:g=N
s:if uint32(g)<=uint32(j){g=g<<1
goto s
}
O= *_i32(a,uint32(l0)+uint32(_consts[111]))
ao= *_i32(a,uint32(l0)+uint32(_consts[107]))
ap= *_i32(a,uint32(O))
aq= *_i32(a,uint32(ap)+4)
t=m.T0[aq].(func(*base.Module,int32,int32,int32)int32)(m,O,ao,g<<2)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if t==0{goto d
}
P= *_i32(a,uint32(l0)+uint32(_consts[106]))
Q=(g-P)<<2
if Q!=0{goto t
}
u: *_i32(a,uint32(l0)+uint32(_consts[107]))=t
*_i32(a,uint32(l0)+uint32(_consts[106]))=g
d:if f==0{goto e
}
R=f&3
S=L<<2
T= *_i32(a,uint32(l0)+uint32(_consts[107]))
U=0
if 4<=uint32(f){goto v
}
v=U
w:w=v+9357749
x=T+(v<<2+S)
W=R
x:aw=int32(*_i8(a,uint32(w)))
*_i32(a,uint32(x))=aw
X=1
Y=W-X
if Y!=0{w=w+X
x=x+4
W=Y
goto x
}
e: *_i32(a,uint32(l0)+uint32(_consts[104]))=j
if Z==0{goto f
}
if j!=0{goto y
}
z:aB= *_i32(a,uint32(l0)+uint32(_consts[113]))
if aB==l1{goto f
}
*_i32(a,uint32(l0)+uint32(_consts[113]))=l1
f:return
h:z=l
goto i
a:return
k:base.MemoryFill(m,n+B<<2,int32(0),C)
goto l
m:d=G
e=E+F
A:ag=int32(*_i8(a,uint32(d)+uint32(_consts[108])))
*_i32(a,uint32(e+12))=ag
ah=int32(*_i8(a,uint32(d)+uint32(_consts[109])))
*_i32(a,uint32(e+8))=ah
H=4
ai=int32(*_i8(a,uint32(d)+uint32(_consts[110])))
*_i32(a,uint32(e+H))=ai
aj=int32(*_i8(a,uint32(d)+uint32(_consts[105])))
*_i32(a,uint32(e))=aj
o=d+H
if b&-4!=o{d=o
e=e+16
goto A
}
if D==0{goto c
}
p=o
goto n
q:N=s
goto r
t:base.MemoryFill(m,t+P<<2,int32(0),Q)
goto u
v:h=U
i=S+T
B:as=int32(*_i8(a,uint32(h)+uint32(_consts[114])))
*_i32(a,uint32(i+12))=as
at=int32(*_i8(a,uint32(h)+uint32(_consts[115])))
*_i32(a,uint32(i+8))=at
V=4
au=int32(*_i8(a,uint32(h)+uint32(_consts[116])))
*_i32(a,uint32(i+V))=au
av=int32(*_i8(a,uint32(h)+uint32(_consts[112])))
*_i32(a,uint32(i))=av
u=h+V
if f&-4!=u{h=u
i=i+16
goto B
}
if R==0{goto e
}
v=u
goto w
y:Fn14482(m,l0)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay= *_i32(a,uint32(l0)+uint32(_consts[117]))
Fn14471(m,10,ay)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA= *_i32(a,uint32(l0)+uint32(_consts[118]))
*_i32(a,uint32(l0)+uint32(_consts[118]))=aA+1
goto z
}
func Fn14638(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var N,f,aZ,t,a0,b,c,O,a1,a2,u,P,Q,a3,h,R int32
var S,T,U,V,W,X,v,w,x,Y,Z,y,z,aa,ab,A int32
var ac,ad,ae,af,ag,ah,ai,aj,a4,a5,ak,a6,al,a7,a8,a9 int32
var i,d,B,ba,am,bb,e,j,an,ao,bc,bd,C,be,ap,bf int32
var D,E,bg,bh,aq,ar,k,as,at,bi,au,av,aw,l,ax,ay int32
var bj,bk,F,bl,az,bm,G,H,bn,bo,aA,aB,n,aC,aD,bp int32
var aE,aF,aG,o,aH,aI,bq,aJ,aK,p,aL,aM,br,bs,I,bt int32
var aN,bu,J,q,bv,bw,aO,aP,r,aQ,bx,K,by,aR,aS,aT int32
var s,aU,aV,bz,bA,bB,aW,bC,bD,aX,bE,bF,aY,L,bG,g int32
N= *_i32(a,uint32(l1)+20)
if N!=0{goto q
}
r:return
q:f=N
s:aZ= *_i32(a,uint32(f)+8)
if aZ!=0{goto t
}
t= *_i32(a,uint32(f))
a0= *_i32(a,uint32(f)+12)
if a0!=0{goto u
}
if t==0{goto v
}
b=f
c=t
O=1
d:a1= *_i32(a,uint32(c)+8)
if a1!=0{goto b
}
a2= *_i32(a,uint32(c)+12)
if a2!=0{goto b
}
u=0
if b==u{h=u
goto h
}
P=0
Q= *_i32(a,uint32(b)+4)
if Q==P{h=P
goto h
}
a3= *_i32(a,uint32(Q))
h=base.B2i32(a3!=0)
h:R= *_i32(a,uint32(c)+4)
if R==0{X=u
goto i
}
S= *_i32(a,uint32(R))
T=0
U=base.B2i32(S!=T)
if h&U==T{X=U
goto i
}
if b==0{goto b
}
V= *_i32(a,uint32(b)+4)
if V==0{goto b
}
W= *_i32(a,uint32(V))
if W==0{goto b
}
if W!=S{goto b
}
w:if l2!=0{goto c
}
ai= *_i32(a,uint32(b)+4)
if ai==0{goto c
}
aj= *_i32(a,uint32(ai))
if aj!=145{goto x
}
a9= *_i32(a,uint32(l0)+236)
if a9==0{goto c
}
i= *_i32(a,uint32(b)+24)
if i==0{goto c
}
d= *_i32(a,uint32(c)+24)
if d==0{goto c
}
B=0
if i==B{e=B
goto j
}
ba=int32(*_u8(a,uint32(i)))
if ba==0{e=B
goto j
}
am=1
bb=Fn37997(m,i+am)
a=m.M
e=bb+am
j:j= *_i32(a,uint32(b)+24)
if e==0{goto k
}
an=int32(*_u8(a,uint32(e+j-1)))
if an!=125{goto y
}
ay= *_i32(a,uint32(l0)+uint32(_consts[119]))
bj= *_i32(a,uint32(ay))
bk= *_i32(a,uint32(bj)+4)
F=0
if d==F{G=F
goto l
}
bl=int32(*_u8(a,uint32(d)))
if bl==0{G=F
goto l
}
az=1
bm=Fn37997(m,d+az)
a=m.M
G=bm+az
l:H=m.T0[bk].(func(*base.Module,int32,int32,int32)int32)(m,ay,j,G+e+6)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
*_i32(a,uint32(b)+24)=H
bo=Fn37997(m,H)
a=m.M
aA=bo+H
aB=int32(*(*uint8)(unsafe.Add(a,_consts[120])))
*_u8(a,uint32(aA))=uint8(aB)
if aB==0{goto z
}
n=0
A:aC=int32(*_u8(a,uint32(n)+uint32(_consts[121])))
*_u8(a,uint32(n+(aA+1)))=uint8(aC)
if aC!=0{n=n+1
goto A
}
z:aD= *_i32(a,uint32(b)+24)
bp=Fn37997(m,aD)
a=m.M
aE=bp+aD
aF=int32(*_u8(a,uint32(d)))
*_u8(a,uint32(aE))=uint8(aF)
if aF==0{goto B
}
aG=1
o=0
C:aH=int32(*_u8(a,uint32(o+(d+aG))))
*_u8(a,uint32(o+(aE+aG)))=uint8(aH)
if aH!=0{o=o+1
goto C
}
B:aI= *_i32(a,uint32(b)+24)
bq=Fn37997(m,aI)
a=m.M
aJ=bq+aI
aK=int32(*(*uint8)(unsafe.Add(a,_consts[122])))
*_u8(a,uint32(aJ))=uint8(aK)
if aK==0{goto e
}
p=0
D:aL=int32(*_u8(a,uint32(p)+uint32(_consts[123])))
*_u8(a,uint32(p+(aJ+1)))=uint8(aL)
if aL!=0{p=p+1
goto D
}
e:aV= *_i32(a,uint32(c))
Fn14611(m,l0,l1,c,590)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
Fn14722(m,l0,l1,c)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
if aV!=0{c=aV
goto d
}
f:if O==0{g=b
goto g
}
L=b
m:bG= *_i32(a,uint32(L))
g=bG
g:if g!=0{f=g
goto s
}
goto r
t:L=f
goto m
u:g=t
goto g
v:L=f
goto m
E:g=aX
goto g
F:aX= *_i32(a,uint32(b))
Fn14611(m,l0,l1,b,626)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
Fn14722(m,l0,l1,b)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
aY= *_i32(a,uint32(c))
if aY!=0{b=aX
c=aY
O=0
goto d
}
goto E
b:ah= *_i32(a,uint32(c))
if ah!=0{c=ah
goto d
}
goto f
i:if(h|X)&1!=0{goto b
}
v= *_i32(a,uint32(b)+20)
if v==0{goto b
}
w= *_i32(a,uint32(c)+20)
if w==0{goto b
}
x=int32(*_u8(a,uint32(v)))
Y=int32(*_u8(a,uint32(w)))
if x==Y{goto G
}
ad=x
ae=Y
H:if base.I32_extend8_s(ae)<base.I32_extend8_s(ad){goto I
}
af= -1
J:ag=af
K:if ag==0{goto w
}
goto b
G:Z=1
y=v+Z
z=w+Z
aa=x
L:if aa==0{goto M
}
ab=int32(*_u8(a,uint32(z)))
A=int32(*_u8(a,uint32(y)))
ac=1
if A==ab{y=y+ac
z=z+ac
aa=A
goto L
}
ad=A
ae=ab
goto H
M:ag=0
goto K
I:af=1
goto J
c:bB= *_i32(a,uint32(l0)+144)
if bB==1{goto F
}
aW= *_i32(a,uint32(c))
Fn14611(m,l0,l1,c,626)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
Fn14722(m,l0,l1,c)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
if aW!=0{c=aW
goto d
}
goto f
x:if aj!=26{goto c
}
a4= *_i32(a,uint32(l0)+232)
if a4==0{goto c
}
a5= *_i32(a,uint32(b)+24)
if a5==0{goto c
}
ak= *_i32(a,uint32(c)+24)
if ak==0{goto c
}
Fn14637(m,l0,b,ak)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
al= *_i32(a,uint32(c))
Fn14611(m,l0,l1,c,590)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
Fn14722(m,l0,l1,c)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if al!=0{c=al
goto d
}
goto f
a:return
k:aM= *_i32(a,uint32(l0)+uint32(_consts[119]))
br= *_i32(a,uint32(aM))
bs= *_i32(a,uint32(br)+4)
I=0
if d==I{J=I
goto n
}
bt=int32(*_u8(a,uint32(d)))
if bt==0{J=I
goto n
}
aN=1
bu=Fn37997(m,d+aN)
a=m.M
J=bu+aN
n:q=m.T0[bs].(func(*base.Module,int32,int32,int32)int32)(m,aM,j,J+e+3)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
*_i32(a,uint32(b)+24)=q
if e!=0{goto N
}
K=q
O:by=Fn37997(m,K)
a=m.M
aR=by+K
aS=int32(*_u8(a,uint32(d)))
*_u8(a,uint32(aR))=uint8(aS)
if aS==0{goto o
}
aT=1
s=0
P:aU=int32(*_u8(a,uint32(s+(d+aT))))
*_u8(a,uint32(s+(aR+aT)))=uint8(aU)
if aU!=0{s=s+1
goto P
}
o:goto e
y:if an!=59{goto k
}
ao= *_i32(a,uint32(l0)+uint32(_consts[119]))
bc= *_i32(a,uint32(ao))
bd= *_i32(a,uint32(bc)+4)
C=0
if d==C{D=C
goto p
}
be=int32(*_u8(a,uint32(d)))
if be==0{D=C
goto p
}
ap=1
bf=Fn37997(m,d+ap)
a=m.M
D=bf+ap
p:E=m.T0[bd].(func(*base.Module,int32,int32,int32)int32)(m,ao,j,D+e+2)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
*_i32(a,uint32(b)+24)=E
bh=Fn37997(m,E)
a=m.M
aq=bh+E
ar=int32(*(*uint8)(unsafe.Add(a,_consts[124])))
*_u8(a,uint32(aq))=uint8(ar)
if ar==0{goto Q
}
k=0
R:as=int32(*_u8(a,uint32(k)+uint32(_consts[125])))
*_u8(a,uint32(k+(aq+1)))=uint8(as)
if as!=0{k=k+1
goto R
}
Q:at= *_i32(a,uint32(b)+24)
bi=Fn37997(m,at)
a=m.M
au=bi+at
av=int32(*_u8(a,uint32(d)))
*_u8(a,uint32(au))=uint8(av)
if av==0{goto S
}
aw=1
l=0
T:ax=int32(*_u8(a,uint32(l+(d+aw))))
*_u8(a,uint32(l+(au+aw)))=uint8(ax)
if ax!=0{l=l+1
goto T
}
S:goto e
N:bw=Fn37997(m,q)
a=m.M
aO=bw+q
aP=int32(*(*uint8)(unsafe.Add(a,_consts[126])))
*_u8(a,uint32(aO))=uint8(aP)
if aP==0{goto U
}
r=0
V:aQ=int32(*_u8(a,uint32(r)+uint32(_consts[127])))
*_u8(a,uint32(r+(aO+1)))=uint8(aQ)
if aQ!=0{r=r+1
goto V
}
U:bx= *_i32(a,uint32(b)+24)
K=bx
goto O
goto o
}
func Fn15238(m*base.Module,l0 int32){a:=m.M
var S,c,f,T,U,V,W,X,Y,e,g,Z,aa,h,ab,y int32
var ac,ad,ae,af,ag,p,ah,i,ai,aj,ak,z,q,b,A,al int32
var am,an,B,j,k,r,l,C,ao,ap,aq,ar,as,at,d,s int32
var au,av,D,aw,ax,ay,az,E,t,u,aA,F,G,aB,aC,aD int32
var aE,n,H,I,J,aF,K,o,L,N,v,O,P,aG,Q,w int32
var R,x,aH int32
_,_,_,_,_=W,ae,al,ar,ay
S=m.G0
c=S-32
m.G0=c
f= *_i32(a,uint32(l0)+36)
T=int32(*_u8(a,uint32(f)+52))
if T&64!=0{e=f
goto e
}
U= *_i32(a,uint32(f)+20)
V= *_i32(a,uint32(f)+16)
if 249<U-V{e=f
goto e
}
W=Fn15280(m,l0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *_i32(a,uint32(l0)+36)
e=Y
e:g= *_i32(a,uint32(e)+16)
Z=int32(*_u8(a,uint32(g)))
if Z==60{goto j
}
k: *_i32(a,uint32(c)+16)=9763222
h=0
Fn15275(m,l0,1,74,3,h,h,h,h,8635152,c+16)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
f:m.G0=c+32
return
a:return
l:y=2
*_i32(a,uint32(e)+16)=g+y
ac= *_i32(a,uint32(e)+32)
*_i32(a,uint32(e)+32)=ac+y
ad=int32(*_u8(a,uint32(g)+2))
if ad==0{goto m
}
n:ag= *_i32(a,uint32(l0)+184)
p=Fn15239(m,l0,ag)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
i= *_i32(a,uint32(l0)+36)
ai=int32(*_u8(a,uint32(i)+52))
if ai&64!=0{goto g
}
aj= *_i32(a,uint32(i)+20)
ak= *_i32(a,uint32(i)+16)
if 249<aj-ak{goto g
}
z=0
o:q=z
b=i
A=0
h:if q==0{goto p
}
B= *_i32(a,uint32(b)+16)
j=B
k=A
r=B
q:l=int32(*_u8(a,uint32(j)))
if l==32{goto b
}
if 2<=uint32((l-9)&255){goto r
}
if l!=10{goto b
}
C=1
*_i32(a,uint32(b)+32)=C
ao= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=ao+C
s:Q=k+1
if Q<k{goto t
}
w=Q
u:R=1
x=j+R
aH=int32(*_u8(a,uint32(x)))
if aH!=0{j=x
k=w
r=r+R
goto q
}
*_i32(a,uint32(b)+16)=x
q=0
A=w
goto h
j:aa=int32(*_u8(a,uint32(g)+1))
if aa==47{goto l
}
goto k
m:ae=Fn15280(m,l0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto n
g:z=1
goto o
p:al=Fn15280(m,l0)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *_i32(a,uint32(l0)+36)
q=1
b=an
goto h
b:aG= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+32)=aG+1
goto s
v: *_i32(a,uint32(b)+16)=j
if k<5{d=b
goto c
}
ap=int32(*_u8(a,uint32(b)+52))
if ap&64!=0{d=b
goto c
}
aq= *_i32(a,uint32(b)+20)
if 249<aq-r{d=b
goto c
}
ar=Fn15280(m,l0)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at= *_i32(a,uint32(l0)+36)
d=at
c:s= *_i32(a,uint32(d)+16)
au=int32(*_u8(a,uint32(s)))
if au!=62{goto w
}
D=1
*_i32(a,uint32(d)+16)=s+D
aw= *_i32(a,uint32(d)+32)
*_i32(a,uint32(d)+32)=aw+D
ax=int32(*_u8(a,uint32(s)+1))
if ax!=0{goto i
}
ay=Fn15280(m,l0)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
i:if p!=1{goto x
}
y:F= *_i32(a,uint32(l0))
if F==0{goto d
}
G= *_i32(a,uint32(F)+60)
if G==0{goto d
}
aB= *_i32(a,uint32(l0)+212)
if aB!=0{goto d
}
aC= *_i32(a,uint32(l0)+4)
aD= *_i32(a,uint32(l0)+184)
m.T0[G].(func(*base.Module,int32,int32))(m,aC,aD)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
d:n= *_i32(a,uint32(l0)+188)
if 0<n{goto z
}
A:o= *_i32(a,uint32(l0)+236)
if o<=0{goto f
}
L=1
N=o-L
*_i32(a,uint32(l0)+236)=N
v= *_i32(a,uint32(l0)+244)
O=2
*_i32(a,uint32(v+N<<(uint(O)%32)))= -1
if o==L{goto B
}
P=v+o<<(uint(O)%32)-8
C: *_i32(a,uint32(l0)+232)=P
goto f
r:if l!=13{goto v
}
goto b
w:Fn15278(m,l0,73,0)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto i
x:E= *_i32(a,uint32(l0)+184)
if p!=0{goto D
}
t=8952481
E: *_i32(a,uint32(c)+8)=t
u=0
*_i32(a,uint32(c)+4)=u
*_i32(a,uint32(c))=E
Fn15275(m,l0,1,76,3,E,t,u,u,9738922,c)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto y
D:t=p
goto E
z:H=1
I=n-H
*_i32(a,uint32(l0)+188)=I
J= *_i32(a,uint32(l0)+196)
if n!=H{goto F
}
K=0
G: *_i32(a,uint32(l0)+184)=K
*_i32(a,uint32(J+I<<2))=0
goto A
F:aF= *_i32(a,uint32(J+n<<2-8))
K=aF
goto G
B:P=v
goto C
t:w=2147483647
goto u
}
func Fn16185(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,Z,aa,ab,ac,ad,u,ae,v,af,ag,ah,ai,aj,w,n int32
var x,y,z,ak,A,B,al,p,am,g,C,D,E,F,an,G int32
var ao,H,ap,q,r,s,t,I,aq,J,j,ar,as,K,o,L int32
var N,O,at,P,Q,au,f,av,R,S,T,U,b,c,d,aw int32
var ax,ay,az int32
var V,W,X,Y,k,h,l,i float64
e=0
Z= *_i32(a,uint32(l1))
switch Z-2{case 0:goto e
case 1:goto f
case 2:goto g
default:b=l1
c=l2
d=e
}
a:aw= *_i32(a,uint32(l0)+12)
Fn16146(m,aw,b)
a=m.M
ax=m.ExcPending
if ax!=0{goto b
}
ay= *_i32(a,uint32(l0)+12)
Fn16146(m,ay,c)
a=m.M
az=m.ExcPending
if az!=0{goto b
}
return d
g:an= *_i32(a,uint32(l2))
switch an-2{case 0:goto h
case 1:goto i
case 2:goto j
default:b=l1
c=l2
d=e
goto a
}
f:ag= *_i32(a,uint32(l2))
switch ag-2{case 0:goto k
case 1:g=l2
goto d
case 2:goto l
default:b=l1
c=l2
d=e
goto a
}
e:aa= *_i32(a,uint32(l2))
switch aa-2{case 0:goto m
case 1:goto n
case 2:default:b=l1
c=l2
d=e
goto a
}
u= *_i32(a,uint32(l2)+24)
if u!=0{goto o
}
v=0
p:af= *_i32(a,uint32(l1)+8)
b=l1
c=l2
d=base.B2i32(v==af)
goto a
n:ad= *_i32(a,uint32(l1)+8)
V= *_f64(a,uint32(l2)+16)
W=float64(0)
b=l1
c=l2
d=base.B2i32(ad==base.F64_gt(V,W)|base.F64_lt(V,W))
goto a
m:ab= *_i32(a,uint32(l1)+8)
ac= *_i32(a,uint32(l2)+8)
b=l1
c=l2
d=base.B2i32(ab==ac)
goto a
o:ae=int32(*_u8(a,uint32(u)))
v=base.B2i32(ae!=0)
goto p
d:k= *_f64(a,uint32(l1)+16)
if base.F64_ne(k,k)!=0{b=l1
c=g
d=e
goto a
}
h= *_f64(a,uint32(g)+16)
if base.F64_ne(h,h)!=0{b=l1
c=g
d=e
goto a
}
if base.F64_gt(k,float64(0))!=0{goto q
}
C= -1
r:if base.F64_eq(base.F64_abs(k),math.Float64frombits(uint64(0x7ff0000000000000)))!=0{goto s
}
D=0
t:switch D+1{case 0:goto u
default:case 2:goto v
}
if base.F64_gt(h,float64(0))!=0{goto w
}
E= -1
x:if base.F64_eq(base.F64_abs(h),math.Float64frombits(uint64(0x7ff0000000000000)))!=0{goto y
}
F=0
z:switch F+1{case 0,2:b=l1
c=g
d=e
goto a
default:}
b=l1
c=g
d=base.F64_eq(k,h)
goto a
l:Fn16145(m,l0,l2)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
Fn16188(m,l0,1)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
w=0
n= *_i32(a,uint32(l0)+20)
if w<n{goto A
}
p=w
B:am= *_i32(a,uint32(l0)+8)
if am==0{g=p
goto d
}
b=l1
c=p
d=e
goto a
k:ah= *_i32(a,uint32(l2)+8)
X= *_f64(a,uint32(l1)+16)
Y=float64(0)
b=l1
c=l2
d=base.B2i32(ah==base.F64_gt(X,Y)|base.F64_lt(X,Y))
goto a
b:return 0
A:x=1
y=n-x
*_i32(a,uint32(l0)+20)=y
z= *_i32(a,uint32(l0)+28)
if n!=x{goto C
}
A=e
D: *_i32(a,uint32(l0)+16)=A
B=z+y<<2
al= *_i32(a,uint32(B))
*_i32(a,uint32(B))=0
p=al
goto B
C:ak= *_i32(a,uint32(z+n<<2-8))
A=ak
goto D
u:b=l1
c=g
d=base.F64_eq(h,math.Float64frombits(uint64(0xfff0000000000000)))
goto a
v:b=l1
c=g
d=base.F64_eq(h,math.Float64frombits(uint64(0x7ff0000000000000)))
goto a
q:C=1
goto r
s:D=C
goto t
w:E=1
goto x
y:F=E
goto z
i:Fn16145(m,l0,l1)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
Fn16188(m,l0,1)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
K=0
o= *_i32(a,uint32(l0)+20)
if K<o{goto E
}
f=K
F:av= *_i32(a,uint32(l0)+8)
if av!=0{b=f
c=l2
d=e
goto a
}
l= *_f64(a,uint32(f)+16)
if base.F64_ne(l,l)!=0{b=f
c=l2
d=e
goto a
}
i= *_f64(a,uint32(l2)+16)
if base.F64_ne(i,i)!=0{b=f
c=l2
d=e
goto a
}
if base.F64_gt(l,float64(0))!=0{goto G
}
R= -1
H:if base.F64_eq(base.F64_abs(l),math.Float64frombits(uint64(0x7ff0000000000000)))!=0{goto I
}
S=0
J:switch S+1{case 0:goto K
default:case 2:goto L
}
if base.F64_gt(i,float64(0))!=0{goto M
}
T= -1
N:if base.F64_eq(base.F64_abs(i),math.Float64frombits(uint64(0x7ff0000000000000)))!=0{goto O
}
U=0
P:switch U+1{case 0,2:b=f
c=l2
d=e
goto a
default:}
b=f
c=l2
d=base.F64_eq(l,i)
goto a
j:q= *_i32(a,uint32(l1)+24)
r= *_i32(a,uint32(l2)+24)
if q==r{goto Q
}
if q==0{goto R
}
if r==0{goto S
}
s=q
t=r
T:I=int32(*_u8(a,uint32(s)))
aq=int32(*_u8(a,uint32(t)))
if I!=aq{goto U
}
J=1
if I!=0{s=s+J
t=t+J
goto T
}
j=1
c:b=l1
c=l2
d=j
goto a
h:G= *_i32(a,uint32(l1)+24)
if G!=0{goto V
}
H=0
W:ap= *_i32(a,uint32(l2)+8)
b=l1
c=l2
d=base.B2i32(H==ap)
goto a
V:ao=int32(*_u8(a,uint32(G)))
H=base.B2i32(ao!=0)
goto W
Q:j=1
goto c
R:j=0
goto c
S:j=0
goto c
U:j=0
goto c
E:L=1
N=o-L
*_i32(a,uint32(l0)+20)=N
O= *_i32(a,uint32(l0)+28)
if o!=L{goto X
}
P=e
Y: *_i32(a,uint32(l0)+16)=P
Q=O+N<<2
au= *_i32(a,uint32(Q))
*_i32(a,uint32(Q))=0
f=au
goto F
X:at= *_i32(a,uint32(O+o<<2-8))
P=at
goto Y
K:b=f
c=l2
d=base.F64_eq(i,math.Float64frombits(uint64(0xfff0000000000000)))
goto a
L:b=f
c=l2
d=base.F64_eq(i,math.Float64frombits(uint64(0x7ff0000000000000)))
goto a
G:R=1
goto H
I:S=R
goto J
M:T=1
goto N
O:U=T
goto P
}
func Fn16890(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,N,b,O,P,Q,R,S,T,U,V,W,s,X,E,Y int32
var Z,aa,ab,ac,ad,F,ae,af,ag,ah,t,ai,aj,u,ak,n int32
var al,am,an,G,H,g,v,w,x,ao,y,h,f,i,z,o int32
var ap,aq,ar,e,as,I,A,at,J,au,av,p,q,K,L,aw int32
var B,j,k,l,r,ax,ay,C,az,aA,aB,aC,aD,aE,aF,aG int32
var aH,aI,aJ,aK,aL,aM,aN,aO,D,aP,aQ,aR,aS,aT,c int32
var aU int64
d=0
N=m.G0
b=N-16
m.G0=b
*_i32(a,uint32(b)+12)=d
*_i32(a,uint32(b)+8)=d
if l2==2048{goto j
}
n=2
al= *_i32(a,uint32(l0)+2436)
if al!=1{c=n
goto b
}
am=int32(*_u16(a,uint32(l0)+2408))
if am!=65037{c=n
goto b
}
an= *_i32(a,uint32(l0)+2284)
if an==0{c=n
goto b
}
G=b+12
H=b+8
g=0
if l0==g{r=d
goto d
}
if G==0{r=d
goto d
}
if H==0{r=d
goto d
}
v=1
w= *_i32(a,uint32(l0)+2284)
if w==0{j=g
k=v
l=d
goto c
}
x= *_i32(a,uint32(w))
if x==0{j=g
k=v
l=d
goto c
}
if x==0{goto k
}
ao= *_i32(a,uint32(x))
y=ao
l:if y==0{j=g
k=v
l=d
goto c
}
h=g
f=d
i=0
m:z= *_i32(a,uint32(w))
o=0
if z==o{e=o
goto e
}
if i<0{e=o
goto e
}
ap= *_i32(a,uint32(z))
if ap<=i{e=o
goto e
}
aq= *_i32(a,uint32(z)+4)
ar= *_i32(a,uint32(aq+i<<2))
e=ar
e:if e==0{p=h
q=f
goto g
}
as= *_i32(a,uint32(e)+44)
if as!=1{p=h
q=f
goto g
}
I= *_i32(a,uint32(e)+48)
if uint32(f^-1)<uint32(I){goto h
}
A=Fn18828(m,h,f+I,9127954,259)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if A==0{goto h
}
J= *_i32(a,uint32(e)+48)
if J!=0{goto n
}
o:av= *_i32(a,uint32(e)+48)
p=A
q=av+f
g:K=1
L=i+K
if y!=L{h=p
f=q
i=L
goto m
}
j=p
k=K
l=q
c: *_i32(a,uint32(H))=l
*_i32(a,uint32(G))=j
r=k
d:if r!=1{goto p
}
aA= *_i32(a,uint32(b)+8)
if aA==0{goto q
}
aD=Fn18870(m,l1,65037,2)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD==0{goto f
}
aF=Fn18859(m,l1,2)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if aF==0{goto f
}
aH= *_i32(a,uint32(b)+12)
aI= *_i32(a,uint32(b)+8)
aJ=Fn18873(m,l1,aH,aI,2)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if aJ==0{goto f
}
aL=Fn18860(m,l1)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if aL!=0{goto r
}
f:Fn17928(m)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
Fn17929(m,9123752,2607,8835079)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
D=0
Fn16899(m,l0,80,786691,D,D)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ= *_i32(a,uint32(b)+12)
Fn18829(m,aQ,9123752,2608)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
c=D
b:m.G0=b+16
return c
j:O= *_i32(a,uint32(l0)+2424)
if O!=1{goto s
}
t:Q=int32(*_u16(a,uint32(l0)+2408))
if Q!=65037{c=2
goto b
}
*_i64(a,uint32(b))=0
R=Fn18870(m,l1,65037,2)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R!=0{goto u
}
v:Fn17928(m)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn17929(m,9123752,2532,8835079)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
s=0
Fn16899(m,l0,80,786691,s,s)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
c=s
goto b
w:E=2
Y=int32(*_u16(a,uint32(l0)+2408))
if Y!=65037{c=E
goto b
}
Z= *_i32(a,uint32(l0)+2400)
if Z!=1{c=E
goto b
}
aa= *_i32(a,uint32(l0)+4)
ab= *_i32(a,uint32(aa))
ac=Fn19282(m,ab,b,8,256)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac<=0{goto x
}
F=2556
aU=int64(*_u16(a,uint32(l0)+2408))
ae=Fn18870(m,l1,aU,2)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae==0{t=F
goto i
}
ag=Fn18873(m,l1,b,8,2)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if ag!=0{c=1
goto b
}
t=F
i:Fn17928(m)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
Fn17929(m,9123752,t,8835079)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
u=0
Fn16899(m,l0,80,786691,u,u)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
c=u
goto b
s:P= *_i32(a,uint32(l0)+2416)
if P!=1{goto w
}
goto t
a:return 0
u:T=Fn18873(m,l1,b,8,2)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T!=0{c=1
goto b
}
goto v
x:t=2551
goto i
k:y= -1
goto l
y:Fn18829(m,h,9127954,271)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
B=0
j=B
k=B
l=B
goto c
h:goto y
n:au= *_i32(a,uint32(e)+52)
base.MemoryCopy(m,f+A,au,J)
goto o
p:Fn17928(m)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
Fn17929(m,9123752,2589,8835079)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
C=0
Fn16899(m,l0,80,786691,C,C)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
c=C
goto b
q:aB= *_i32(a,uint32(b)+12)
Fn18829(m,aB,9123752,2600)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
c=n
goto b
r:aS= *_i32(a,uint32(b)+12)
Fn18829(m,aS,9123752,2611)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
c=1
goto b
}
func Fn17288(m*base.Module,l0 int32)int32{a:=m.M
var N,aA,aB,t,aC,aD,b,aE,u,v,w,x,y,z,A,B int32
var C,D,E,F,G,H,I,aF,d,aG,e,aH,f,aI,g,aJ int32
var h,aK,i,aL,j,aM,k,aN,l,aO,n,aP,o,aQ,p,aR int32
var q,aS,r,aT,s,aU,O,P,aV,aW,aX,aY,Q,R,aZ,J int32
var K,S,c,T,a0,a1,L,a2,a3,U,a4 int32
var V,W,X,Y,Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak int64
var al,am,an,ao,ap,aq,ar,as,at,au,av,aw,ax,ay,az int64
N=0
aA= *_i32(a,uint32(l0)+36)
if aA!=0{L=N
goto b
}
aB= *_i32(a,uint32(l0)+40)
if aB!=0{L=N
goto b
}
t= *_i32(a,uint32(l0)+12)
aC= *_i32(a,uint32(l0)+16)
if t==aC{goto d
}
if t==0{goto e
}
Q= *_i32(a,uint32(l0)+4)
R=t&15
if R!=0{K=Q
S=R
goto f
}
aZ= *_i32(a,uint32(Q)+324)
J=aZ
g: *_i32(a,uint32(l0)+4)=J
K=J
S=0
f: *_i32(a,uint32(l0)+12)=t+1
if K==0{goto c
}
c=K+S*20
h:T=0
*_i32(a,uint32(c)+4)=T
*_i32(a,uint32(c)+12)=T
a0= *_i32(a,uint32(c)+16)
*_i32(a,uint32(c)+16)=a0& -5
a1= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l0)+32)=a1+1
L=c
b:return L
c: *_i32(a,uint32(l0)+40)=1
Fn17928(m)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
Fn17929(m,9119283,231,8515647)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
U=0
Fn17930(m,3,109,U,U)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
return 0
d:aD= *_i32(a,uint32(l0)+44)
b=Fn18826(m,328,9119283,324)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if b==0{goto c
}
*_i32(a,uint32(b)+16)=0
V=0
*_i64(a,uint32(b)+8)=V
*_i64(a,uint32(b))=V
if aD&8==0{goto i
}
aF= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=aF|8
d=b+20
*_i32(a,uint32(d)+16)=0
al=0
*_i64(a,uint32(d)+8)=al
*_i64(a,uint32(d))=al
aG= *_i32(a,uint32(d)+16)
*_i32(a,uint32(d)+16)=aG|8
e=b+40
*_i32(a,uint32(e)+16)=0
am=0
*_i64(a,uint32(e)+8)=am
*_i64(a,uint32(e))=am
aH= *_i32(a,uint32(e)+16)
*_i32(a,uint32(e)+16)=aH|8
f=b+60
*_i32(a,uint32(f)+16)=0
an=0
*_i64(a,uint32(f)+8)=an
*_i64(a,uint32(f))=an
aI= *_i32(a,uint32(f)+16)
*_i32(a,uint32(f)+16)=aI|8
g=b+80
*_i32(a,uint32(g)+16)=0
ao=0
*_i64(a,uint32(g)+8)=ao
*_i64(a,uint32(g))=ao
aJ= *_i32(a,uint32(g)+16)
*_i32(a,uint32(g)+16)=aJ|8
h=b+100
*_i32(a,uint32(h)+16)=0
ap=0
*_i64(a,uint32(h)+8)=ap
*_i64(a,uint32(h))=ap
aK= *_i32(a,uint32(h)+16)
*_i32(a,uint32(h)+16)=aK|8
i=b+120
*_i32(a,uint32(i)+16)=0
aq=0
*_i64(a,uint32(i)+8)=aq
*_i64(a,uint32(i))=aq
aL= *_i32(a,uint32(i)+16)
*_i32(a,uint32(i)+16)=aL|8
j=b+140
*_i32(a,uint32(j)+16)=0
ar=0
*_i64(a,uint32(j)+8)=ar
*_i64(a,uint32(j))=ar
aM= *_i32(a,uint32(j)+16)
*_i32(a,uint32(j)+16)=aM|8
k=b+160
*_i32(a,uint32(k)+16)=0
as=0
*_i64(a,uint32(k)+8)=as
*_i64(a,uint32(k))=as
aN= *_i32(a,uint32(k)+16)
*_i32(a,uint32(k)+16)=aN|8
l=b+180
*_i32(a,uint32(l)+16)=0
at=0
*_i64(a,uint32(l)+8)=at
*_i64(a,uint32(l))=at
aO= *_i32(a,uint32(l)+16)
*_i32(a,uint32(l)+16)=aO|8
n=b+200
*_i32(a,uint32(n)+16)=0
au=0
*_i64(a,uint32(n)+8)=au
*_i64(a,uint32(n))=au
aP= *_i32(a,uint32(n)+16)
*_i32(a,uint32(n)+16)=aP|8
o=b+220
*_i32(a,uint32(o)+16)=0
av=0
*_i64(a,uint32(o)+8)=av
*_i64(a,uint32(o))=av
aQ= *_i32(a,uint32(o)+16)
*_i32(a,uint32(o)+16)=aQ|8
p=b+240
*_i32(a,uint32(p)+16)=0
aw=0
*_i64(a,uint32(p)+8)=aw
*_i64(a,uint32(p))=aw
aR= *_i32(a,uint32(p)+16)
*_i32(a,uint32(p)+16)=aR|8
q=b+260
*_i32(a,uint32(q)+16)=0
ax=0
*_i64(a,uint32(q)+8)=ax
*_i64(a,uint32(q))=ax
aS= *_i32(a,uint32(q)+16)
*_i32(a,uint32(q)+16)=aS|8
r=b+280
*_i32(a,uint32(r)+16)=0
ay=0
*_i64(a,uint32(r)+8)=ay
*_i64(a,uint32(r))=ay
aT= *_i32(a,uint32(r)+16)
*_i32(a,uint32(r)+16)=aT|8
s=b+300
*_i32(a,uint32(s)+16)=0
az=0
*_i64(a,uint32(s)+8)=az
*_i64(a,uint32(s))=az
aU= *_i32(a,uint32(s)+16)
*_i32(a,uint32(s)+16)=aU|8
j:O=0
*_i32(a,uint32(b)+324)=O
P= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(b)+320)=P
aV= *_i32(a,uint32(l0))
if aV==O{goto k
}
*_i32(a,uint32(P)+324)=b
l: *_i32(a,uint32(l0)+4)=b
*_i32(a,uint32(l0)+8)=b
aW= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=aW+16
aX= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=aX+1
c=b
goto h
a:return 0
i:u=b+20
*_i32(a,uint32(u)+16)=0
W=0
*_i64(a,uint32(u)+8)=W
*_i64(a,uint32(u))=W
v=b+40
*_i32(a,uint32(v)+16)=0
X=0
*_i64(a,uint32(v)+8)=X
*_i64(a,uint32(v))=X
w=b+60
*_i32(a,uint32(w)+16)=0
Y=0
*_i64(a,uint32(w)+8)=Y
*_i64(a,uint32(w))=Y
x=b+80
*_i32(a,uint32(x)+16)=0
Z=0
*_i64(a,uint32(x)+8)=Z
*_i64(a,uint32(x))=Z
y=b+100
*_i32(a,uint32(y)+16)=0
aa=0
*_i64(a,uint32(y)+8)=aa
*_i64(a,uint32(y))=aa
z=b+120
*_i32(a,uint32(z)+16)=0
ab=0
*_i64(a,uint32(z)+8)=ab
*_i64(a,uint32(z))=ab
A=b+140
*_i32(a,uint32(A)+16)=0
ac=0
*_i64(a,uint32(A)+8)=ac
*_i64(a,uint32(A))=ac
B=b+160
*_i32(a,uint32(B)+16)=0
ad=0
*_i64(a,uint32(B)+8)=ad
*_i64(a,uint32(B))=ad
C=b+180
*_i32(a,uint32(C)+16)=0
ae=0
*_i64(a,uint32(C)+8)=ae
*_i64(a,uint32(C))=ae
D=b+200
*_i32(a,uint32(D)+16)=0
af=0
*_i64(a,uint32(D)+8)=af
*_i64(a,uint32(D))=af
E=b+220
*_i32(a,uint32(E)+16)=0
ag=0
*_i64(a,uint32(E)+8)=ag
*_i64(a,uint32(E))=ag
F=b+240
*_i32(a,uint32(F)+16)=0
ah=0
*_i64(a,uint32(F)+8)=ah
*_i64(a,uint32(F))=ah
G=b+260
*_i32(a,uint32(G)+16)=0
ai=0
*_i64(a,uint32(G)+8)=ai
*_i64(a,uint32(G))=ai
H=b+280
*_i32(a,uint32(H)+16)=0
aj=0
*_i64(a,uint32(H)+8)=aj
*_i64(a,uint32(H))=aj
I=b+300
*_i32(a,uint32(I)+16)=0
ak=0
*_i64(a,uint32(I)+8)=ak
*_i64(a,uint32(I))=ak
goto j
k: *_i32(a,uint32(l0))=b
goto l
e:aY= *_i32(a,uint32(l0))
J=aY
goto g
}
func Fn17634(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,am,B,x,an,ao,K,L,z,v,A,ap,N,H,O,I int32
var y,i,f,aq,P,Q,R,c,ar,d,as,at,S,au,T,av int32
var b,g,aw,U,h,ax,u,ay,az,aA,V,w,aB,aC,aD,aE int32
var aF,aG,aH,aI,aJ,C,aK,aL,W,aM,D,E,F,G,X,Y int32
var Z,aa,ab,ac,j,k,l,n,o,p,q,r,s,t,aN,aO int32
var ad,aP,aQ,ae,J,af,ag,ah,ai,aj,ak,aR,aS,aT,aU,aV int32
var aW,aX,aY,aZ,a0,a1,a2,a3,al int32
e=0
am=m.G0
B=am-16
m.G0=B
if l1<=e{goto d
}
x=e
g:an= *_i32(a,uint32(x)+uint32(_consts[128]))
if l1!=an{goto h
}
L=x+24148544
i:z= *_i32(a,uint32(L)+4)
v=524291
A=Fn17281(m,l0)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if A==0{goto j
}
N=0
H=2907
O=z+16
I= *_i32(a,uint32(z)+4)
y=O+I
i= *_i32(a,uint32(z)+8)
f=Fn17317(m,y,i,N)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if f!=0{goto k
}
P=N
Q=H
l:R=0
X=P
Y=Q
Z=v
aa=R
ab=e
ac=R
m:j=X
k=0
l=Y
n=Z
o=e
p=aa
q=ab
r=e
s=ac
t=e
b:Fn17928(m)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
Fn17929(m,9131099,l,9143452)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
ad=0
Fn17930(m,16,n,ad,ad)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
Fn17755(m,k)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
ae=j
J=0
af=o
ag=p
ah=q
ai=r
aj=s
ak=t
n:Fn17756(m,ai)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
Fn17285(m,A)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
Fn17307(m,ag)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
Fn17307(m,ae)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
Fn17307(m,ah)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
Fn17307(m,aj)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
Fn17307(m,af)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
Fn17307(m,ak)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if J!=0{al=J
goto o
}
d:Fn17928(m)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
Fn17929(m,9131099,3027,8430407)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
a1=Fn19057(m,l1)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
*_i32(a,uint32(B))=a1
Fn17930(m,16,129,8607885,B)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
al=0
o:m.G0=B+16
return al
p:L=x+24148560
goto i
h:ao= *_i32(a,uint32(x)+uint32(_consts[129]))
if ao==l1{goto p
}
K=x+32
if K!=1312{x=K
goto g
}
goto d
k:c=Fn17317(m,i+y,i,0)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if c==0{goto q
}
d=Fn17317(m,y+i<<1,i,0)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if d==0{goto r
}
at= *_i32(a,uint32(z))
if at==406{goto s
}
T=Fn17691(m,f,c,d,A)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if T!=0{b=T
goto e
}
D=c
E=2927
F=524304
G=d
c:X=D
Y=E
Z=F
aa=f
ab=G
ac=0
goto m
a:return 0
j:P=0
Q=2876
goto l
q:D=0
E=H
F=v
G=e
goto c
r:D=c
E=H
F=v
G=0
goto c
e: *_i32(a,uint32(b)+16)=l1
*_i32(a,uint32(b)+20)=base.B2i32(l1!=0)
g=Fn17759(m,b)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if g==0{goto t
}
U=2942
h=Fn17317(m,y+i*3,i,0)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if h==0{goto u
}
u=Fn17317(m,y+i<<2,i,0)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if u==0{goto v
}
az=Fn17774(m,b,g,h,u,A)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if az==0{goto w
}
V=2951
w=Fn17317(m,y+i*5,i,0)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if w==0{goto x
}
aC= *_i32(a,uint32(z)+12)
aD=Fn17316(m,h,aC)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD==0{j=c
k=b
l=V
n=v
o=h
p=f
q=d
r=g
s=w
t=u
goto b
}
aF=Fn17762(m,b,g,w,h)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if aF==0{goto y
}
if I==0{goto f
}
aH=Fn17767(m,b,O,I)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aH!=0{goto f
}
j=c
k=b
l=2960
n=524304
o=h
p=f
q=d
r=g
s=w
t=u
goto b
s:S=Fn17690(m,f,c,d,A)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if S!=0{b=S
goto e
}
D=c
E=2918
F=524304
G=d
goto c
t:j=c
k=b
l=2936
n=524304
o=e
p=f
q=d
r=0
s=e
t=e
goto b
u:j=c
k=b
l=U
n=v
o=0
p=f
q=d
r=g
s=e
t=e
goto b
v:j=c
k=b
l=U
n=v
o=h
p=f
q=d
r=g
s=e
t=0
goto b
w:j=c
k=b
l=2946
n=524304
o=h
p=f
q=d
r=g
s=e
t=u
goto b
x:j=c
k=b
l=V
n=v
o=h
p=f
q=d
r=g
s=0
t=u
goto b
y:j=c
k=b
l=2955
n=524304
o=h
p=f
q=d
r=g
s=w
t=u
goto b
f:aJ= *_i32(a,uint32(b)+20)
if aJ==1{goto z
}
A:ae=c
J=b
af=h
ag=f
ah=d
ai=g
aj=w
ak=u
goto n
z:C=Fn19055(m,l1)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if C==0{goto B
}
if C==0{goto C
}
aL= *_i32(a,uint32(C)+12)
W=aL
D:if W==0{goto E
}
F:Fn17014(m,C)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto A
B:j=c
k=b
l=2982
n=524296
o=h
p=f
q=d
r=g
s=w
t=u
goto b
C:W=0
goto D
E: *_i32(a,uint32(b)+20)=0
goto F
}
func Fn17999(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var A,B,C,D,E,j,F,e,G,H,I,J,K,c,L,k int32
var l,N,O,P,Q,R,S,T,U,V,n,W,X,o,Y,Z int32
var aa,ab,ac,ad,ae,af,ag,p,q,r,ah,ai,b,d,aj,ak int32
var al,am,s,t,an,ao,ap,aq,ar,g,u,as,at,v,au,av int32
var aw,h,ax,ay,w,x,y,az,aA,aB,z,aC,aD,aE,aF,aG int32
var aH,i,f,aI int32
var aJ,aK,aL,aM,aN,aO int64
_=aj
A=m.G0
B=m.G4
if A-B<65536{goto j
}
C=m.G0
m.G0=C-32
if l1==0{goto k
}
e= *_i32(a,uint32(l1)+4)
if e==0{goto l
}
S= *_i32(a,uint32(e)+36)
if S!=0{goto m
}
n:Fn17928(m)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
Fn17929(m,9121063,491,8429104)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
n=0
Fn17930(m,6,190,n,n)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
f=0
d:aI=m.G0
m.G0=aI+32
return f
j:base.Wasm_trap_unreachable()
for{}
k:Fn17928(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn17929(m,9121063,477,8429104)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
j=0
Fn17930(m,6,786690,j,j)
a=m.M
F=m.ExcPending
if F==0{f=0
goto d
}
a:return 0
e:f=i
goto d
b:ay= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=ay& -1025
w=1
x= *_i32(a,uint32(l1)+12)
if x==0{i=w
goto e
}
y=Fn18627(m,x)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
*_i32(a,uint32(l0)+12)=y
if y!=0{i=w
goto e
}
Fn17928(m)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
Fn17929(m,9121063,533,8429104)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
z=0
Fn17930(m,6,190,z,z)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD= *_i32(a,uint32(l0)+8)
if aD&1024==0{goto o
}
p:Fn17980(m,l0,0)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
Fn18832(m,l0,24)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
f=0
goto d
l:if l0!=0{goto q
}
r:c= *_i32(a,uint32(l0)+20)
if c==0{goto f
}
L= *_i32(a,uint32(c)+16)
if L!=0{goto f
}
k= *_i32(a,uint32(c)+40)
l=1
*_i32(a,uint32(c)+40)=k-l
if l<k{goto f
}
N= *_i32(a,uint32(c)+28)
Fn18829(m,N,9121063,1011)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P= *_i32(a,uint32(c)+36)
Fn18963(m,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn18829(m,c,9121063,1014)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
f:aJ= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(l0)+16)=aJ
aK= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(l0)+8)=aK
aL= *_i64(a,uint32(l1))
*_i64(a,uint32(l0))=aL
goto b
q:G= *_i32(a,uint32(l0)+8)
if G&1024==0{goto s
}
t:Fn17980(m,l0,0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn18832(m,l0,24)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto r
s:H= *_i32(a,uint32(l0)+12)
Fn18622(m,H)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(l0)+12)=0
goto t
u:X= *_i32(a,uint32(l0)+4)
if X!=e{goto h
}
o= *_i32(a,uint32(e)+72)
if o==0{goto h
}
Y= *_i32(a,uint32(l0)+16)
Z= *_i32(a,uint32(l1)+16)
m.T0[o].(func(*base.Module,int32,int32))(m,Y,Z)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *_i32(a,uint32(l0)+12)
Fn18622(m,ab)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(l0)+12)=0
ad= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l0)+8)=ad
goto b
m:T= *_i32(a,uint32(e)+76)
if T!=0{goto u
}
goto n
h:ae= *_i32(a,uint32(l0)+8)
if ae&1024==0{goto v
}
w:p= *_i32(a,uint32(l0)+16)
if p!=0{goto x
}
y:b= *_i32(a,uint32(l0)+20)
d= *_i32(a,uint32(l1)+20)
aj=base.B2i32(b==d)
if b==d{goto g
}
if d==0{goto g
}
ak= *_i32(a,uint32(d)+16)
if ak!=0{goto g
}
al= *_i32(a,uint32(d)+40)
*_i32(a,uint32(d)+40)=al+1
g:if b==0{goto c
}
if b==d{goto c
}
am= *_i32(a,uint32(b)+16)
if am!=0{goto c
}
s= *_i32(a,uint32(b)+40)
t=1
*_i32(a,uint32(b)+40)=s-t
if t<s{goto c
}
an= *_i32(a,uint32(b)+28)
Fn18829(m,an,9121063,1011)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap= *_i32(a,uint32(b)+36)
Fn18963(m,ap)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
Fn18829(m,b,9121063,1014)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
c:aM= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(l0)+16)=aM
aN= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(l0)+8)=aN
aO= *_i64(a,uint32(l1))
*_i64(a,uint32(l0))=aO
g=0
*_i32(a,uint32(l0)+16)=g
*_i32(a,uint32(l0)+12)=g
u= *_i32(a,uint32(l1)+16)
if u==g{goto b
}
as= *_i32(a,uint32(l1)+4)
at= *_i32(a,uint32(as)+76)
v=m.T0[at].(func(*base.Module,int32)int32)(m,u)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
*_i32(a,uint32(l0)+16)=v
if v!=0{goto b
}
Fn17928(m)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
Fn17929(m,9121063,520,8429104)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
h=0
Fn17930(m,6,190,h,h)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
i=h
goto e
v:af= *_i32(a,uint32(l0)+12)
Fn18622(m,af)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(l0)+12)=0
goto w
x:q= *_i32(a,uint32(l0)+4)
if q==0{goto i
}
r= *_i32(a,uint32(q)+68)
if r==0{goto i
}
m.T0[r].(func(*base.Module,int32))(m,p)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
i: *_i32(a,uint32(l0)+16)=0
ai= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=ai|2
goto y
o:aE= *_i32(a,uint32(l0)+12)
Fn18622(m,aE)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
*_i32(a,uint32(l0)+12)=0
goto p
}
func Fn18114(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var u,d,v,w,x,e,y,z,A,f,b,B,g,C,h,i int32
var D,E,F,G,H,I,J,j,K,k,l,L,N,O,P,Q int32
var R,S,c,T,U,V,W,X,Y,Z,aa,ab,ac,ad,ae,af int32
var ag,ah,ai,aj,ak,al,am,an,ao,n,ap,aq,o,ar,as,p int32
var q,at,au,av,aw,ax,ay,az,aA,aB,r,aC,aD,aE,s,t int32
var aF,aG,aH,aI,aJ,aK,aL,aM,aN int32
if l1==0{goto f
}
u= *_i32(a,uint32(l1)+40)
d=u
g:v=Fn18764(m,d)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(l0))
e=Fn18772(m,v,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if e==0{goto c
}
z= *_i32(a,uint32(l0)+8)
if l1==0{goto h
}
A= *_i32(a,uint32(l1)+40)
f=A
i:b=Fn18827(m,64,9128963,43)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if b==0{goto c
}
*_i32(a,uint32(b)+4)=e
*_i32(a,uint32(b)+20)=1
g=Fn18744(m,l0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(b)+8)=g
if g==0{goto j
}
*_i32(a,uint32(b)+12)=l0
J= *_i32(a,uint32(l0)+4)
j=Fn19236(m,f,J)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(b)+16)=j
if j==0{goto k
}
c=z
l:T= *_i32(a,uint32(c))
switch T{case 0:goto m
case 1:goto n
case 2:goto o
case 3:goto p
case 4:goto q
case 5:goto r
case 6:goto s
default:case 10:goto t
case 11:goto u
case 20:goto v
case 21:goto w
}
b:c=c+8
goto l
d: *_i32(a,uint32(b))=l1
return b
c:aM=int32(*_u8(a,uint32(l2)+20))
aN=aM|1
*_u8(a,uint32(l2)+20)=uint8(aN)
return 0
f:d=0
goto g
a:return 0
h:f=0
goto i
j:h= *_i32(a,uint32(b)+20)
i=1
*_i32(a,uint32(b)+20)=h-i
if i<h{goto c
}
Fn18829(m,0,9128963,71)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(b)+16)
Fn19245(m,E)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(b))
Fn18963(m,G)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn18829(m,b,9128963,75)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto c
k:k= *_i32(a,uint32(b)+20)
l=1
*_i32(a,uint32(b)+20)=k-l
if l<k{goto c
}
L= *_i32(a,uint32(b)+8)
Fn18829(m,L,9128963,71)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(b)+16)
Fn19245(m,O)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(b))
Fn18963(m,Q)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn18829(m,b,9128963,75)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto c
m:ao= *_i32(a,uint32(b)+24)
n=0
ap= *_i32(a,uint32(b)+28)
if base.B2i32(ao==n)!=base.B2i32(ap==n){goto x
}
y:as= *_i32(a,uint32(b)+52)
if as!=0{goto z
}
A:p= *_i32(a,uint32(b)+20)
q=1
*_i32(a,uint32(b)+20)=p-q
if p<=q{goto B
}
e:Fn17928(m)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
Fn17929(m,9128963,287,8775491)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
r=0
Fn17930(m,59,786696,r,r)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto c
w:am= *_i32(a,uint32(b)+60)
if am!=0{goto b
}
an= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+60)=an
goto b
v:ak= *_i32(a,uint32(b)+56)
if ak!=0{goto b
}
al= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+56)=al
goto b
u:ai= *_i32(a,uint32(b)+52)
if ai!=0{goto b
}
aj= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+52)=aj
goto b
t:ag= *_i32(a,uint32(b)+48)
if ag!=0{goto b
}
ah= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+48)=ah
goto b
s:ae= *_i32(a,uint32(b)+44)
if ae!=0{goto b
}
af= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+44)=af
goto b
r:ac= *_i32(a,uint32(b)+40)
if ac!=0{goto b
}
ad= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+40)=ad
goto b
q:aa= *_i32(a,uint32(b)+36)
if aa!=0{goto b
}
ab= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+36)=ab
goto b
p:Y= *_i32(a,uint32(b)+32)
if Y!=0{goto b
}
Z= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+32)=Z
goto b
o:W= *_i32(a,uint32(b)+28)
if W!=0{goto b
}
X= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+28)=X
goto b
n:U= *_i32(a,uint32(b)+24)
if U!=0{goto b
}
V= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+24)=V
goto b
z:if l1==0{goto d
}
aD=Fn18966(m,l1)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD!=0{goto d
}
s= *_i32(a,uint32(b)+20)
t=1
*_i32(a,uint32(b)+20)=s-t
if t<s{goto c
}
aF= *_i32(a,uint32(b)+8)
Fn18829(m,aF,9128963,71)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH= *_i32(a,uint32(b)+16)
Fn19245(m,aH)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ= *_i32(a,uint32(b))
Fn18963(m,aJ)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
Fn18829(m,b,9128963,75)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto c
x:aq= *_i32(a,uint32(b)+56)
o=0
ar= *_i32(a,uint32(b)+60)
if base.B2i32(aq==o)^base.B2i32(ar==o)!=0{goto A
}
goto y
B:at= *_i32(a,uint32(b)+8)
Fn18829(m,at,9128963,71)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av= *_i32(a,uint32(b)+16)
Fn19245(m,av)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax= *_i32(a,uint32(b))
Fn18963(m,ax)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
Fn18829(m,b,9128963,75)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto e
goto e
}
func Fn18411(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,r,b,s,t,u,v,w,x,l,y,n,z,A,j,h int32
var f,g,c,i,d,B,C,D,E,F,G,H,I,J,K,L int32
var N,O,P,Q,R,S,T,U,V,W,X,Y,Z,aa,ab,ac int32
var e,ad,ae,o,af,p,q,ag,ah,ai,aj,ak int32
k=0
r= *_i32(a,uint32(l1)+8)
b=Fn18827(m,72,9126581,287)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
if b!=0{goto g
}
h:Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
Fn17929(m,9126581,312,8775564)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
l=0
Fn17930(m,6,524294,l,l)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
return 0
i: *_i32(a,uint32(b))=l0
*_i32(a,uint32(b)+12)=l2
n=Fn18744(m,l1)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
*_i32(a,uint32(b)+4)=n
if n!=0{goto j
}
k:p= *_i32(a,uint32(b)+16)
q=1
*_i32(a,uint32(b)+16)=p-q
if p<=q{goto l
}
e:return 0
b:return 0
g: *_i32(a,uint32(b)+16)=1
t=Fn18966(m,l2)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
if t!=0{goto i
}
Fn18829(m,b,9126581,295)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
goto h
j:A= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(b)+8)=A
j=0
h=j
f=j
g=j
c=r
i=k
d=k
c:B= *_i32(a,uint32(c))
switch B{case 0:goto m
case 1:goto n
case 2:goto o
case 3:goto p
case 4:goto q
case 5:goto r
case 6:goto s
case 7:goto t
case 8:goto u
case 9:goto v
case 10:goto w
case 11:goto x
case 12:goto y
case 13:goto z
default:e=d
}
a:c=c+8
d=e
goto c
m:if h!=2{goto d
}
if 3<uint32(f){goto d
}
if f==1{goto d
}
if 3<uint32(g){goto d
}
if g==1{goto d
}
if f!=g{goto d
}
if i&-3!=0{goto d
}
if d&-3!=0{goto d
}
return b
f:e=d+1
goto a
x:ab= *_i32(a,uint32(b)+60)
if ab!=0{e=d
goto a
}
ac= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+60)=ac
goto f
w:Z= *_i32(a,uint32(b)+56)
if Z!=0{e=d
goto a
}
aa= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+56)=aa
goto f
v:X= *_i32(a,uint32(b)+52)
if X!=0{e=d
goto a
}
Y= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+52)=Y
c=c+8
i=i+1
goto c
u:V= *_i32(a,uint32(b)+48)
if V!=0{e=d
goto a
}
W= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+48)=W
c=c+8
i=i+1
goto c
t:T= *_i32(a,uint32(b)+44)
if T!=0{e=d
goto a
}
U= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+44)=U
c=c+8
goto c
s:R= *_i32(a,uint32(b)+40)
if R!=0{e=d
goto a
}
S= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+40)=S
h=h+1
c=c+8
goto c
r:P= *_i32(a,uint32(b)+36)
if P!=0{e=d
goto a
}
Q= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+36)=Q
g=g+1
c=c+8
goto c
z:N= *_i32(a,uint32(b)+68)
if N!=0{e=d
goto a
}
O= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+68)=O
g=g+1
c=c+8
goto c
q:K= *_i32(a,uint32(b)+32)
if K!=0{e=d
goto a
}
L= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+32)=L
g=g+1
c=c+8
goto c
p:I= *_i32(a,uint32(b)+28)
if I!=0{e=d
goto a
}
J= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+28)=J
f=f+1
c=c+8
goto c
y:G= *_i32(a,uint32(b)+64)
if G!=0{e=d
goto a
}
H= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+64)=H
f=f+1
c=c+8
goto c
o:E= *_i32(a,uint32(b)+24)
if E!=0{e=d
goto a
}
F= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+24)=F
f=f+1
c=c+8
goto c
n:C= *_i32(a,uint32(b)+20)
if C!=0{e=d
goto a
}
D= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+20)=D
h=h+1
c=c+8
goto c
d:Fn17928(m)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
Fn17929(m,9126581,423,8775564)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
o=0
Fn17930(m,6,193,o,o)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
goto k
l:ag= *_i32(a,uint32(b)+4)
Fn18829(m,ag,9126581,443)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
ai= *_i32(a,uint32(b)+12)
Fn18963(m,ai)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
Fn18829(m,b,9126581,446)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
goto e
goto e
}
func Fn19281(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64)int32{a:=m.M
var an,ao,ap,b,e,aq,D,E,ar,v,as,at,au,w,av,f int32
var aw,ax,ay,az,x,aA,F,aB,G,aC,H,aD,aE,aF,aG,aH int32
var c,I,y,J,aI,K,L,N,l,O,r,P,aJ,Q,g,aK int32
var R,z,S,aL,T,U,V,n,A,W,aM,X,aN,h,s,o int32
var Y,aO,Z,aP,j,aa,B,ab,aQ,ac,ad,ae,p,af,aR,aS int32
var k,ag,C,ah,aT,ai,aj,ak,t,aU,d,u,aV,i,aW,aX int32
var aY,aZ,a0,a1,al,a2,a3,q int32
var a4,a5,a6,a7,a8,a9,ba,bb,bc,bd,be,bf,am,bg,bh int64
an=m.G0
ao=m.G4
if an-ao<65536{goto h
}
ap=m.G0
b=ap-240
m.G0=b
*_i64(a,uint32(b)+224)=l3
*_i32(a,uint32(b)+236)=l2
e=Fn18739(m,l0,5)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
*_i32(a,uint32(b)+28)=1
if e==0{goto i
}
D= *_i32(a,uint32(e)+20)
if D!=0{goto j
}
E=9283492
k:ar= *_i32(a,uint32(e)+32)
v=Fn19259(m,l0,E,ar)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if v==0{goto l
}
f=Fn19263(m,v,l1)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
Fn19262(m,v)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if f==0{goto m
}
F= *_i32(a,uint32(f))
aB= *_i32(a,uint32(F)+72)
if aB!=0{goto n
}
c=0
o:if c==0{goto c
}
I= *_i32(a,uint32(c))
if I==0{goto c
}
y=c
J=I
p:aI=Fn37990(m,8667458,J)
a=m.M
if aI==0{goto q
}
K=y+20
L= *_i32(a,uint32(K))
if L!=0{y=K
J=L
goto p
}
c:N=0
r:if N!=0{goto s
}
g=b+32
t:aK= *_i32(a,uint32(e)+28)
if aK==0{h=g
goto d
}
if c==0{goto e
}
R= *_i32(a,uint32(c))
if R==0{goto e
}
z=c
S=R
u:aL=Fn37990(m,8464842,S)
a=m.M
if aL==0{goto v
}
T=z+20
U= *_i32(a,uint32(T))
if U!=0{z=T
S=U
goto u
}
e:V=0
w:if V==0{h=g
goto d
}
n=b+8
A= *_i32(a,uint32(e)+28)
W=0
if A==W{X=W
goto x
}
aM=Fn37997(m,A)
a=m.M
X=aM
x: *_i32(a,uint32(n)+16)= -1
*_i32(a,uint32(n)+12)=X
*_i32(a,uint32(n)+8)=A
*_i32(a,uint32(n)+4)=4
*_i32(a,uint32(n))=8464842
aN= *_i32(a,uint32(b)+24)
*_i32(a,uint32(g)+16)=aN
a4= *_i64(a,uint32(b)+16)
*_i64(a,uint32(g)+8)=a4
a5= *_i64(a,uint32(b)+8)
*_i64(a,uint32(g))=a5
h=g+20
d:s= *_i32(a,uint32(e)+32)
if s!=0{goto y
}
j=h
z:if c==0{goto f
}
aa= *_i32(a,uint32(c))
if aa==0{goto f
}
B=c
ab=aa
A:aQ=Fn37990(m,9118166,ab)
a=m.M
if aQ==0{goto B
}
ac=B+20
ad= *_i32(a,uint32(ac))
if ad!=0{B=ac
ab=ad
goto A
}
f:ae=0
C:if ae!=0{goto D
}
k=j
E:if c==0{goto g
}
ag= *_i32(a,uint32(c))
if ag==0{goto g
}
C=c
ah=ag
F:aT=Fn37990(m,8720375,ah)
a=m.M
if aT==0{goto G
}
ai=C+20
aj= *_i32(a,uint32(ai))
if aj!=0{C=ai
ah=aj
goto F
}
g:ak=0
H:if ak!=0{goto I
}
d=k
J:u=b+8
*_i64(a,uint32(u)+12)= -4294967292
*_i32(a,uint32(u)+8)=b+236
*_i32(a,uint32(u)+4)=2
*_i32(a,uint32(u))=8533608
aV= *_i32(a,uint32(b)+24)
*_i32(a,uint32(d)+16)=aV
bc= *_i64(a,uint32(b)+16)
*_i64(a,uint32(d)+8)=bc
bd= *_i64(a,uint32(b)+8)
*_i64(a,uint32(d))=bd
i=b+8
*_i64(a,uint32(i)+12)= -4294967288
*_i32(a,uint32(i)+8)=b+224
*_i32(a,uint32(i)+4)=1
*_i32(a,uint32(i))=8800639
aW= *_i32(a,uint32(b)+24)
*_i32(a,uint32(d)+36)=aW
be= *_i64(a,uint32(b)+16)
*_i64(a,uint32(d)+28)=be
bf= *_i64(a,uint32(b)+8)
*_i64(a,uint32(d)+20)=bf
*_i32(a,uint32(i)+16)=0
am=0
*_i64(a,uint32(i)+8)=am
*_i64(a,uint32(i))=am
aX= *_i32(a,uint32(b)+24)
*_i32(a,uint32(d)+56)=aX
bg= *_i64(a,uint32(b)+16)
*_i64(a,uint32(d)+48)=bg
bh= *_i64(a,uint32(b)+8)
*_i64(a,uint32(d)+40)=bh
aY=Fn19265(m,f,b+32)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if aY!=0{goto K
}
Fn17928(m)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
Fn17929(m,9134113,675,8861692)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
al=0
Fn17930(m,36,108,al,al)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
Fn19264(m,f)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
q=0
b:m.G0=b+240
return q
h:base.Wasm_trap_unreachable()
for{}
a:return 0
i:q=0
goto b
j:E=D
goto k
l:Fn17928(m)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
Fn17929(m,9134113,642,8861692)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
w=0
Fn17930(m,36,144,w,w)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
q=w
goto b
m:Fn17928(m)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
Fn17929(m,9134113,648,8861692)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
x=0
Fn17930(m,36,143,x,x)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
q=x
goto b
n:G= *_i32(a,uint32(F))
if G==0{goto L
}
aC= *_i32(a,uint32(G)+108)
H=aC
M:aD= *_i32(a,uint32(f)+4)
aE= *_i32(a,uint32(f))
aF= *_i32(a,uint32(aE)+72)
aG=m.T0[aF].(func(*base.Module,int32,int32)int32)(m,aD,H)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
c=aG
goto o
L:H=0
goto M
q:N=y
goto r
s:l=b+32
O= *_i32(a,uint32(e)+24)
if O!=0{goto N
}
r=9224013
O:P=0
if r==P{Q=P
goto P
}
aJ=Fn37997(m,r)
a=m.M
Q=aJ
P: *_i32(a,uint32(l)+16)= -1
*_i32(a,uint32(l)+12)=Q
*_i32(a,uint32(l)+8)=r
*_i32(a,uint32(l)+4)=4
*_i32(a,uint32(l))=8667458
g=b+52
goto t
N:r=O
goto O
v:V=z
goto w
y:o=b+8
Y=0
if s==Y{Z=Y
goto Q
}
aO=Fn37997(m,s)
a=m.M
Z=aO
Q: *_i32(a,uint32(o)+16)= -1
*_i32(a,uint32(o)+12)=Z
*_i32(a,uint32(o)+8)=s
*_i32(a,uint32(o)+4)=4
*_i32(a,uint32(o))=8594220
aP= *_i32(a,uint32(b)+24)
*_i32(a,uint32(h)+16)=aP
a6= *_i64(a,uint32(b)+16)
*_i64(a,uint32(h)+8)=a6
a7= *_i64(a,uint32(b)+8)
*_i64(a,uint32(h))=a7
j=h+20
goto z
B:ae=B
goto C
D:p=b+8
af=9324027
aR=Fn37997(m,af)
a=m.M
*_i32(a,uint32(p)+16)= -1
*_i32(a,uint32(p)+12)=aR
*_i32(a,uint32(p)+8)=af
*_i32(a,uint32(p)+4)=4
*_i32(a,uint32(p))=9118166
aS= *_i32(a,uint32(b)+24)
*_i32(a,uint32(j)+16)=aS
a8= *_i64(a,uint32(b)+16)
*_i64(a,uint32(j)+8)=a8
a9= *_i64(a,uint32(b)+8)
*_i64(a,uint32(j))=a9
k=j+20
goto E
G:ak=C
goto H
I:t=b+8
*_i64(a,uint32(t)+12)= -4294967292
*_i32(a,uint32(t)+8)=b+28
*_i32(a,uint32(t)+4)=1
*_i32(a,uint32(t))=8720375
aU= *_i32(a,uint32(b)+24)
*_i32(a,uint32(k)+16)=aU
ba= *_i64(a,uint32(b)+16)
*_i64(a,uint32(k)+8)=ba
bb= *_i64(a,uint32(b)+8)
*_i64(a,uint32(k))=bb
d=k+20
goto J
K:q=f
goto b
}
func Fn19519(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,I,J,K,h,o,L,N,O,d,P,Q,R,S,g,T int32
var U,V,p,W,X,Y,q,Z,r,s,aa,f,ab,ac,ad,t int32
var ae,af,ag,ah,ai,u,aj,ak,i,al,am,an,ao,ap,aq,ar int32
var as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD,j,v,aE,aF int32
var aG,aH,aI,aJ,aK,aL,w,aM,aN,x,aO,aP,aQ,aR,c,aS int32
var aT,aU,aV,y,z,aW,aX,A,aY,aZ,a0,B,a1,e,C,a2 int32
var a3,a4,D,a5,a6,a7,a8,E,a9,ba,bb,bc,F,bd,be,k int32
var bf,bg,l,G,bh,n,bi,H int32
var bj int64
_,_,_,_=Q,aI,aQ,aZ
b=0
I=m.G0
J=m.G4
if I-J<65536{goto h
}
K=m.G0
h=K-16
m.G0=h
o= *_i32(a,uint32(l0)+16)
L= *_i32(a,uint32(l1))
N= *_i32(a,uint32(l1)+4)
O= *_i32(a,uint32(l1)+8)
d=Fn19457(m,L,N,O)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if d!=0{goto i
}
H=b
j:m.G0=h+16
return H
h:base.Wasm_trap_unreachable()
for{}
a:return 0
i:if l2!=0{goto k
}
l:B=Fn19461(m,d)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if B==0{goto m
}
e=B
C=1
n:a2= *_i32(a,uint32(e))
switch a2-1{case 0:goto o
default:case 4:goto p
case 5:goto q
}
r:Fn19459(m,e)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
l=C
s:G=Fn19461(m,d)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if G!=0{e=G
C=l
goto n
}
n=l
f:Fn19464(m,d)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
H=n
goto j
k:Q=Fn17932(m)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S=m.G0
g=S-16
m.G0=g
T= *_i32(a,uint32(d)+28)
if T!=0{goto t
}
if l2==0{goto u
}
r= *_i32(a,uint32(d)+4)
if r!=0{goto v
}
aL= *_i32(a,uint32(d))
w= *_i32(a,uint32(aL)+20)
if w==0{goto w
}
aP= *_i32(a,uint32(d)+8)
aQ=m.T0[w].(func(*base.Module,int32,int32)int32)(m,aP,l2)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
c:m.G0=g+16
aZ=Fn17933(m)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
goto l
t:Fn17928(m)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
Fn17929(m,9134088,329,9006100)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
p=0
Fn17930(m,44,117,p,p)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto c
u:Fn17928(m)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Fn17929(m,9134088,333,9006100)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
q=0
Fn17930(m,44,786690,q,q)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto c
g:Fn17928(m)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
Fn17929(m,9134088,y,9006100)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
A=0
Fn17930(m,44,z,A,A)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
goto c
b:Fn18878(m,f)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
aT= *_i32(a,uint32(g)+12)
Fn18829(m,aT,9134088,404)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
Fn17307(m,c)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
goto c
v:s=0
*_i32(a,uint32(g)+12)=s
aa= *_i32(a,uint32(r)+76)
if aa==s{goto x
}
f=Fn18877(m)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if f==0{goto y
}
ac= *_i32(a,uint32(l2))
switch ac-1{case 0:goto z
case 1:goto A
case 2:goto B
case 3:goto C
default:c=b
goto b
}
x:y=347
z=118
goto g
y:y=352
z=524303
goto g
d:v=Fn18887(m,f)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
aF= *_i32(a,uint32(d)+8)
aG= *_i32(a,uint32(d)+4)
aH= *_i32(a,uint32(aG)+76)
aI=m.T0[aH].(func(*base.Module,int32,int32)int32)(m,aF,v)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
Fn18935(m,v)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
c=j
goto b
D:aA= *_i32(a,uint32(l2)+16)
aB= *_i32(a,uint32(l2)+20)
aC=Fn18886(m,f,8479215,aA,aB)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if aC==0{c=b
goto b
}
j=b
goto d
C:aw= *_i32(a,uint32(l2)+16)
ax= *_i32(a,uint32(l2)+20)
ay=Fn18885(m,f,8602985,aw,ax)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if ay!=0{j=b
goto d
}
c=b
goto b
B:ar= *_i32(a,uint32(l2)+12)
as=Fn18080(m,ar)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au=Fn18885(m,f,8464842,as,0)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if au!=0{goto D
}
c=b
goto b
A:ai= *_i32(a,uint32(l2)+4)
u=Fn19981(m,ai,g+12)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if u<=0{c=b
goto b
}
ak= *_i32(a,uint32(l2)+8)
i=Fn17003(m,ak,0)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if i==0{goto E
}
am= *_i32(a,uint32(g)+12)
an=Fn18886(m,f,8939413,am,u)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if an==0{c=i
goto b
}
ap=Fn18882(m,f,8804147,i)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if ap!=0{j=i
goto d
}
c=i
goto b
z:ad= *_i32(a,uint32(l2)+4)
t=Fn19981(m,ad,g+12)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if t<=0{c=b
goto b
}
af= *_i32(a,uint32(g)+12)
ag=Fn18886(m,f,8519893,af,t)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if ag!=0{j=b
goto d
}
c=b
goto b
E:c=0
goto b
w:Fn17928(m)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
Fn17929(m,9134088,410,9006100)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
x=0
Fn17930(m,44,118,x,x)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto c
m:n=1
goto f
e:Fn19459(m,e)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if k!=0{l=k
goto s
}
n=0
goto f
p:bb= *_i32(a,uint32(e))
if bb==5{goto F
}
F=0
G:bd=Fn19857(m,o,F)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
k=bd
goto e
q:a7= *_i32(a,uint32(e))
if a7==6{goto H
}
E=0
I:a9=Fn19859(m,o,E)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
k=a9
goto e
o:if l3==0{goto r
}
a3= *_i32(a,uint32(e))
if a3==1{goto J
}
D=0
K: *_i32(a,uint32(h)+4)=D
bj= *_i64(a,uint32(l1)+4)
*_i64(a,uint32(h)+8)=bj
a5=Fn19519(m,l0,h+4,l2,0)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
k=a5
goto e
J:a4= *_i32(a,uint32(e)+4)
D=a4
goto K
H:a8= *_i32(a,uint32(e)+4)
E=a8
goto I
F:bc= *_i32(a,uint32(e)+4)
F=bc
goto G
}
func Fn19613(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var s,D,b,E,t,h,c,F,G,H,d,o,p,I,J,K int32
var l,L,N,O,P,g,Q,R,i,u,S,T,q,U,V,W int32
var X,Y,Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am int32
var an,ao,ap,aq,ar,as,f,at,v,j,n,au,av,aw,e,ax int32
var ay,az,w,aA,aB,aC,x,aD,aE,aF,aG,r,aH,aI,aJ,aK int32
var aL,aM,aN,aO,aP,aQ,aR,aS,y,aT,z,A,B,aU,C,k int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=L,O,Q,U,W,Y,aa,ac,ae,ag,ai,ak,ao,aq,ax,aF
_,_=aL,aR
s=0
D=m.G0
b=D-96
m.G0=b
if l1==s{goto j
}
E= *_i32(a,uint32(l1))
t=E
k:if t<=0{k=1
goto c
}
h=s
l:c=0
if l1==c{d=c
goto e
}
if h<0{d=c
goto e
}
F= *_i32(a,uint32(l1))
if F<=h{d=c
goto e
}
G= *_i32(a,uint32(l1)+4)
H= *_i32(a,uint32(G+h<<2))
d=H
e:if d==0{g=c
goto d
}
o= *_i32(a,uint32(d))
if o==0{g=c
goto d
}
p= *_i32(a,uint32(o)+8)
if p==0{g=c
goto d
}
I= *_i32(a,uint32(o))
if I<2{g=c
goto d
}
J=int32(*_u8(a,uint32(p)+1))
K=int32(*_u8(a,uint32(p)))
l=J|K<<8
switch l-1{case 0:goto m
case 1:goto n
default:g=l
}
d: *_i32(a,uint32(b)+56)=g
*_i32(a,uint32(b)+52)=9844351
*_i32(a,uint32(b)+48)=l3
Q=Fn17237(m,l2,8446990,b+48)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
i=g
h:u= *_i32(a,uint32(d))
S= *_i32(a,uint32(u))
if S<3{goto b
}
T= *_i32(a,uint32(u)+8)
q=int32(*_u8(a,uint32(T)+2))
switch q-1{case 0:goto o
case 1:goto p
case 2:goto q
case 3:goto r
case 4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,58,59,60,61,62:goto s
case 63:goto t
case 64:goto u
case 65:goto v
default:}
if q==128{goto w
}
s: *_i32(a,uint32(b)+32)=q
ai=Fn17237(m,l2,9514958,b+32)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
b:am= *_i32(a,uint32(d)+4)
an= *_i32(a,uint32(am))
switch an{case 0:goto x
case 1:goto y
default:}
f:A=1
B=h+A
if l1==0{goto z
}
aU= *_i32(a,uint32(l1))
C=aU
A:if B<C{h=B
goto l
}
k=A
c:m.G0=b+96
return k
j:t= -1
goto k
n: *_i32(a,uint32(b)+84)=9844351
*_i32(a,uint32(b)+80)=l3
O=Fn17237(m,l2,9374171,b+80)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
i=l
goto h
m: *_i32(a,uint32(b)+68)=9844351
*_i32(a,uint32(b)+64)=l3
L=Fn17237(m,l2,9389062,b- -64)
a=m.M
N=m.ExcPending
if N==0{i=l
goto h
}
a:return 0
w:ak=Fn17213(m,l2,9541946)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto b
v:ag=Fn17213(m,l2,9539859)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto b
u:ae=Fn17213(m,l2,9541147)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto b
t:ac=Fn17213(m,l2,9526399)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto b
r:aa=Fn17213(m,l2,9541155)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto b
q:Y=Fn17213(m,l2,9515224)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto b
p:W=Fn17213(m,l2,9515245)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto b
o:U=Fn17213(m,l2,9515258)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto b
y:aq=Fn17213(m,l2,9792998)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as= *_i32(a,uint32(d)+4)
f= *_i32(a,uint32(as)+4)
if f==0{goto B
}
at= *_i32(a,uint32(f))
v=at
C:if v<=0{goto f
}
j=0
D:n=0
if f==n{e=n
goto g
}
if j<0{e=n
goto g
}
au= *_i32(a,uint32(f))
if au<=j{e=n
goto g
}
av= *_i32(a,uint32(f)+4)
aw= *_i32(a,uint32(av+j<<2))
e=aw
g: *_i32(a,uint32(b)+20)=9844351
*_i32(a,uint32(b)+16)=l3+2
ax=Fn17237(m,l2,8605332,b+16)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az= *_i32(a,uint32(e))
switch az{case 0:goto E
case 1:goto F
default:}
i:y=j+1
if f==0{goto G
}
aT= *_i32(a,uint32(f))
z=aT
H:if y<z{j=y
goto D
}
goto f
x:ao=Fn17213(m,l2,9727567)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto f
B:v= -1
goto C
F:r=0
aH= *_i32(a,uint32(e)+4)
aI= *_i32(a,uint32(aH))
aJ=Fn19614(m,l2,i,r,aI)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if aJ==0{k=r
goto c
}
aL=Fn17213(m,l2,9510599)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
aN= *_i32(a,uint32(e)+4)
aO= *_i32(a,uint32(aN)+4)
aP=Fn19614(m,l2,i,255,aO)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if aP==0{k=r
goto c
}
aR=Fn17213(m,l2,9843598)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
goto i
E:w=0
aA= *_i32(a,uint32(e)+4)
aB=Fn19614(m,l2,i,w,aA)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if aB==0{k=w
goto c
}
x= *_i32(a,uint32(e)+4)
aD= *_i32(a,uint32(x))
aE= *_i32(a,uint32(x)+12)
*_i32(a,uint32(b))=aD<<3-aE&7
aF=Fn17237(m,l2,9770384,b)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto i
G:z= -1
goto H
z:C= -1
goto A
}
func Fn22675(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var aO,b,f,g,l,n,c,h,o,p,x,K,L,aP,N,aQ int32
var q,aR,y,aS,z,O,P,Q,R,A,r,B,C,e,i,S int32
var aT,T,U,V,aU,W,X,Y,aV,Z,aa,ab,aW,ac,ad,ae int32
var af,aX,ag,ah,ai,aj,aY,ak,al,am,aZ,an,ao,a0,ap,a1 int32
var aq,s,t,D,ar,as,E,at,F,u,a2,a3,au,av,aw,G int32
var ax,H,ay,az,I,J,d,a4,v,a5,w,aA,a6,aB,aC,a7 int32
var aD,aE,a8,aF,aG,aH,aI,a9,aJ,aK,ba,aL,aM,bb,aN,j int32
var k int32
aO=m.G0
b=aO-16
m.G0=b
f= *_i32(a,uint32(l4)+4)
g= *_i32(a,uint32(l4))
l= *_i32(a,uint32(l6)+4)
n= *_i32(a,uint32(l6))
c= *_i32(a,uint32(l5)+4)
h= *_i32(a,uint32(l5))
if l7!=0{goto o
}
if 9<=l2{goto p
}
if l2==0{j=g
k=f
goto a
}
G=l0
ax=l1
H=l2
ay=f
az=g
q:I= *_i32(a,uint32(G))
*_i32(a,uint32(b)+8)=I^n
J= *_i32(a,uint32(G)+4)
*_i32(a,uint32(b)+12)=J^l
Fn20497(m,b+8,l3,0)
a=m.M
d=ax+H
a4= *_i32(a,uint32(b)+12)
v=a4^ay^c
a5= *_i32(a,uint32(b)+8)
w=a5^az^h
switch H-1{case 0:aN=d
goto b
case 1:aL=d
goto c
case 2:aJ=d
goto d
case 3:aH=d
goto e
case 4:aF=d
goto f
case 5:aD=d
goto g
case 6:aB=d
goto h
case 7:goto r
default:j=I
k=J
}
a: *_i32(a,uint32(l4)+4)=k
*_i32(a,uint32(l4))=j
m.G0=b+16
return
o:if 8<=l2{goto s
}
R=l0
A=l1
r=l2
B=f
C=g
t:if r==0{goto u
}
e=R+r
i=0
switch r-1{case 0:ak=e
al=i
am=c
goto i
case 1:ag=e
ah=i
ai=c
goto j
case 2:ac=e
ad=i
ae=c
goto k
case 3:Z=e
aa=c
goto l
case 4:W=e
X=i
goto m
case 5:T=e
U=i
goto n
case 6:goto v
default:an=h
ao=c
}
w: *_i32(a,uint32(b)+12)=B^ao
*_i32(a,uint32(b)+8)=an^C
Fn20497(m,b+8,l3,1)
a=m.M
a0= *_i32(a,uint32(b)+8)
ap=a0^n
*_i32(a,uint32(A))=ap
a1= *_i32(a,uint32(b)+12)
aq=a1^l
*_i32(a,uint32(A)+4)=aq
j=ap
k=aq
goto a
s:o=l0
p=l1
x=l2
K=f
L=g
x:aP= *_i32(a,uint32(o))
*_i32(a,uint32(b)+8)=L^aP^h
N=4
aQ= *_i32(a,uint32(o+N))
*_i32(a,uint32(b)+12)=K^aQ^c
q=8
Fn20497(m,b+q,l3,1)
a=m.M
aR= *_i32(a,uint32(b)+8)
y=aR^n
*_i32(a,uint32(p))=y
aS= *_i32(a,uint32(b)+12)
z=aS^l
*_i32(a,uint32(p+N))=z
O=o+q
P=p+q
Q=x-q
if 15<uint32(x){o=O
p=P
x=Q
K=z
L=y
goto x
}
R=O
A=P
r=Q
B=z
C=y
goto t
u:j=C
k=B
goto a
i:aZ=int32(*_u8(a,uint32(ak-1)))
an=al|aZ^h
ao=am
goto w
j:aj=ag-1
aY=int32(*_u8(a,uint32(aj)))
ak=aj
al=aY<<8|ah
am=ai
goto i
k:af=ac-1
aX=int32(*_u8(a,uint32(af)))
ag=af
ah=aX<<16|ad
ai=ae
goto j
l:ab=Z-1
aW=int32(*_u8(a,uint32(ab)))
ac=ab
ad=aW<<24
ae=aa
goto k
m:Y=W-1
aV=int32(*_u8(a,uint32(Y)))
Z=Y
aa=X|aV^c
goto l
n:V=T-1
aU=int32(*_u8(a,uint32(V)))
W=V
X=aU<<8|U
goto m
v:S=e-1
aT=int32(*_u8(a,uint32(S)))
T=S
U=aT<<16
goto n
p:s=l0
t=l1
D=l2
ar=f
as=g
y:E= *_i32(a,uint32(s))
*_i32(a,uint32(b)+8)=E^n
at=4
F= *_i32(a,uint32(s+at))
*_i32(a,uint32(b)+12)=F^l
u=8
Fn20497(m,b+u,l3,0)
a=m.M
a2= *_i32(a,uint32(b)+12)
*_i32(a,uint32(t+at))=ar^a2^c
a3= *_i32(a,uint32(b)+8)
*_i32(a,uint32(t))=as^a3^h
au=s+u
av=t+u
aw=D-u
if 16<uint32(D){s=au
t=av
D=aw
ar=F
as=E
goto y
}
G=au
ax=av
H=aw
ay=F
az=E
goto q
b: *_u8(a,uint32(aN-1))=uint8(w)
j=I
k=J
goto a
c:aM=aL-1
bb=int32(uint32(w)>>8)
*_u8(a,uint32(aM))=uint8(bb)
aN=aM
goto b
d:aK=aJ-1
ba=int32(uint32(w)>>16)
*_u8(a,uint32(aK))=uint8(ba)
aL=aK
goto c
e:aI=aH-1
a9=int32(uint32(w)>>24)
*_u8(a,uint32(aI))=uint8(a9)
aJ=aI
goto d
f:aG=aF-1
*_u8(a,uint32(aG))=uint8(v)
aH=aG
goto e
g:aE=aD-1
a8=int32(uint32(v)>>8)
*_u8(a,uint32(aE))=uint8(a8)
aF=aE
goto f
h:aC=aB-1
a7=int32(uint32(v)>>16)
*_u8(a,uint32(aC))=uint8(a7)
aD=aC
goto g
r:aA=d-1
a6=int32(uint32(v)>>24)
*_u8(a,uint32(aA))=uint8(a6)
aB=aA
goto h
}
func Fn23108(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var q,U,V,W,r,s,h,t,u,v,i,w,x,X,Y,y int32
var z,A,B,C,D,E,g,Z,aa,j,k,l,F,ab,ac,G int32
var H,n,o,ad,I,p,ae,af,ag,ah,b,ai,e,aj,J,K int32
var c,ak,al,am,an,ao,L,ap,N,aq,O,P,f,ar,Q,as int32
var at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE,aF,aG,aH,aI int32
var R,S,aJ,d,aK int32
var T int64
_,_=aD,aF
q=0
U=m.G0
V=m.G4
if U-V<65536{goto i
}
W=m.G0
m.G0=W-32
if l2!=0{goto j
}
aJ= *_i32(a,uint32(l0)+8)
d=aJ
a:aK=m.G0
m.G0=aK+32
return d
i:base.Wasm_trap_unreachable()
for{}
j:r=int32(*_u8(a,uint32(l2)))
if r==0{goto k
}
s=r
h=l2+1
t=q
l:u=(t+s&223)* -1640531535
v=int32(*_u8(a,uint32(h)))
if v!=0{s=v
h=h+1
t=u
goto l
}
i=u
m:w=l0+432
x= *_i32(a,uint32(l0)+444)
if x!=0{goto n
}
z=l0+436
A=l0+440
o:B=28167332
C= *_i32(a,uint32(z))
if C==0{n=B
goto d
}
D=A
E=C
p:g= *_i32(a,uint32(D))
Z= *_i32(a,uint32(g)+16)
if i!=Z{goto e
}
aa= *_i32(a,uint32(g)+12)
j=aa
k=l2
q:l=int32(*_u8(a,uint32(j)))
F=int32(*_u8(a,uint32(k)))
if l==F{goto r
}
ab=int32(*_u8(a,uint32(l)+uint32(_consts[130])))
ac=int32(*_u8(a,uint32(F)+uint32(_consts[130])))
if ab!=ac{goto e
}
s:G=1
j=j+G
k=k+G
goto q
k:i=q
goto m
n:X= *_i32(a,uint32(w))
Y=base.I32_rem_u_s(i,X)
y=x+Y<<3
z=y
A=y+4
goto o
d:o= *_i32(a,uint32(n)+8)
if l3==0{goto f
}
if o!=0{goto f
}
ad=Fn37997(m,l2)
a=m.M
I=ad&1073741823
p=I+61
T=base.I64_extend_i32_u(p)
if l0!=0{goto t
}
ag=Fn22859(m,T)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
b=ag
u:if b==0{goto v
}
if p!=0{goto w
}
x:ai=3
*_u8(a,uint32(b)+44)=uint8(ai)
e=b+60
*_i32(a,uint32(b)+40)=e
aj=2
*_u8(a,uint32(b)+24)=uint8(aj)
*_i32(a,uint32(b)+20)=e
J=1
*_u8(a,uint32(b)+4)=uint8(J)
*_i32(a,uint32(b))=e
K=I+J
if K!=0{goto y
}
z:c=Fn23095(m,w,e,b)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
if c==0{R=b
goto g
}
al=int32(*_u8(a,uint32(l0)+87))
if al!=0{goto c
}
am=int32(*_u8(a,uint32(l0)+88))
if am!=0{goto c
}
an=1
*_u8(a,uint32(l0)+87)=uint8(an)
ao= *_i32(a,uint32(l0)+200)
if 0<ao{goto A
}
B:L=0
*_u16(a,uint32(l0)+308)=uint16(L)
ap= *_i32(a,uint32(l0)+304)
*_i32(a,uint32(l0)+304)=ap+1
N= *_i32(a,uint32(l0)+268)
if N==L{goto c
}
Fn22913(m,N,8402340,0)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
O= *_i32(a,uint32(l0)+268)
*_i32(a,uint32(O)+12)=7
P= *_i32(a,uint32(O)+168)
if P==0{goto c
}
f=P
C: *_i32(a,uint32(f)+12)=7
ar= *_i32(a,uint32(f)+40)
*_i32(a,uint32(f)+40)=ar+1
Q= *_i32(a,uint32(f)+168)
if Q!=0{f=Q
goto C
}
c:as= *_i32(a,uint32(l0)+356)
if uint32(as)<=uint32(c){goto h
}
at= *_i32(a,uint32(l0)+348)
if uint32(at)<=uint32(c){goto D
}
av= *_i32(a,uint32(l0)+352)
if uint32(c)<uint32(av){goto h
}
aw= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(c))=aw
*_i32(a,uint32(l0)+336)=c
d=0
goto a
E:n=B
goto d
e:H=E-1
if H!=0{D=g
E=H
goto p
}
goto E
r:if l!=0{goto s
}
n=g
goto d
g:S=20
d=R+l1*S-S
goto a
f:if o!=0{R=o
goto g
}
d=0
goto a
t:ae=Fn22872(m,l0,T)
a=m.M
af=m.ExcPending
if af==0{b=ae
goto u
}
b:return 0
v:d=0
goto a
w:base.MemoryFill(m,b,int32(0),p)
goto x
y:base.MemoryCopy(m,e,l2,K)
goto z
A: *_i32(a,uint32(l0)+296)=1
goto B
h:ax= *_i32(a,uint32(l0)+528)
if ax!=0{goto F
}
az= *(*int32)(unsafe.Add(a,_consts[131]))
if az!=0{goto G
}
H:aH= *(*int32)(unsafe.Add(a,_consts[132]))
m.T0[aH].(func(*base.Module,int32))(m,c)
a=m.M
aI=m.ExcPending
if aI!=0{goto b
}
d=0
goto a
D:au= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(c))=au
*_i32(a,uint32(l0)+344)=c
d=0
goto a
F:Fn22852(m,l0,c)
a=m.M
ay=m.ExcPending
if ay!=0{goto b
}
d=0
goto a
G:aA= *(*int32)(unsafe.Add(a,_consts[133]))
aB=m.T0[aA].(func(*base.Module,int32)int32)(m,c)
a=m.M
aC=m.ExcPending
if aC!=0{goto b
}
aD=28166848
aE= *(*int32)(unsafe.Add(a,_consts[134]))
*(*int32)(unsafe.Add(a,_consts[134]))=aE-aB
aF=28166884
aG= *(*int32)(unsafe.Add(a,_consts[135]))
*(*int32)(unsafe.Add(a,_consts[135]))=aG-1
goto H
}
func Fn23494(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var n,T,U,V,W,X,t,Y,Z,aa,ab,ac,u,v,j,c int32
var ad,w,x,y,ae,af,ag,ah,e,z,o,ai,aj,ak,al,f int32
var A,am,an,ao,ap,B,aq,C,d,ar,D,p,k,E,F,as int32
var G,at,au,av,q,r,H,l,I,s,J,aw,ax,K,g,ay int32
var h,az,aA,b,aB,aC,aD,aE,L,aF,N,aG,O,P,i,aH int32
var Q,R,aI,aJ,aK,aL,S,aM int32
var aN int64
_,_,_=af,aj,az
n=0
T=int32(*_u8(a,uint32(l1)+30))
if T&1!=0{goto d
}
C= *_i32(a,uint32(l1)+12)
if C==0{goto e
}
g=C
f:ay=Fn37997(m,g)
a=m.M
h=ay&1073741823
if h==0{goto a
}
if l2==0{goto g
}
az=Fn23478(m,l0,98,l2,h,0,g,h)
a=m.M
aA=m.ExcPending
if aA!=0{goto b
}
return
a:return
d:if l2==0{goto h
}
z=int32(*_i16(a,uint32(l1)+36))
o= *_i32(a,uint32(l0)+108)
ai= *_i32(a,uint32(l0)+112)
if ai<=o{goto i
}
*_i32(a,uint32(l0)+108)=o+1
al= *_i32(a,uint32(l0)+104)
f=al+o*20
A=0
*_i32(a,uint32(f)+16)=A
*_i32(a,uint32(f)+12)=A
*_i32(a,uint32(f)+8)=z
*_i32(a,uint32(f)+4)=l2
*_i32(a,uint32(f))=97
j:am= *_i32(a,uint32(l0))
an=int32(*_u8(a,uint32(am)+87))
if an!=0{goto a
}
ao= *_i32(a,uint32(l0)+104)
ap= *_i32(a,uint32(l0)+108)
B=ao+ap*20
*_i32(a,uint32(B-4))=l1
aq=251
*_u8(a,uint32(B-19))=uint8(aq)
return
h:U= *_i32(a,uint32(l0))
V=int32(*_u8(a,uint32(U)+87))
if V==0{goto k
}
l:ab= *_i32(a,uint32(l0)+108)
j=ab
c=28167352
m:ad=97
*_u8(a,uint32(c))=uint8(ad)
w= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+12)=0
x= *_i32(a,uint32(c)+8)
y= *_i32(a,uint32(c)+4)
ae= *_i32(a,uint32(l0)+112)
if ae<=j{goto n
}
*_i32(a,uint32(l0)+108)=j+1
ah= *_i32(a,uint32(l0)+104)
e=ah+j*20
*_i32(a,uint32(e)+16)=0
*_i32(a,uint32(e)+12)=w
*_i32(a,uint32(e)+8)=x
*_i32(a,uint32(e)+4)=y
*_i32(a,uint32(e))=99
return
o:ac= *_i32(a,uint32(l0)+104)
u= *_i32(a,uint32(l0)+108)
v=20
j=u
c=ac+u*v-v
goto m
k:W= *_i32(a,uint32(l0)+104)
X= *_i32(a,uint32(l0)+108)
t=W+X*20
*_i32(a,uint32(t-4))=l1
Y=251
*_u8(a,uint32(t-19))=uint8(Y)
Z= *_i32(a,uint32(l0))
aa=int32(*_u8(a,uint32(Z)+87))
if aa==0{goto o
}
goto l
n:af=Fn23055(m,l0,99,y,x,w)
a=m.M
ag=m.ExcPending
if ag==0{return
}
b:return
i:aj=Fn23055(m,l0,97,l2,z,0)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
goto j
g:R= *_i32(a,uint32(l0))
aI=int32(*_u8(a,uint32(R)+87))
if aI!=0{goto p
}
aK= *_i32(a,uint32(l0)+104)
aL= *_i32(a,uint32(l0)+108)
S=20
Fn23046(m,l0,aK+aL*S-S,g,h)
a=m.M
aM=m.ExcPending
if aM!=0{goto b
}
goto a
q:b= *_i32(a,uint32(l0))
aB=int32(*_u8(a,uint32(b)+87))
if aB!=0{goto a
}
aC=int32(*_u8(a,uint32(b)+88))
if aC!=0{goto a
}
aD=1
*_u8(a,uint32(b)+87)=uint8(aD)
aE= *_i32(a,uint32(b)+200)
if 0<aE{goto r
}
s:L=0
*_u16(a,uint32(b)+308)=uint16(L)
aF= *_i32(a,uint32(b)+304)
*_i32(a,uint32(b)+304)=aF+1
N= *_i32(a,uint32(b)+268)
if N==L{goto a
}
Fn22913(m,N,8402340,0)
a=m.M
aG=m.ExcPending
if aG!=0{goto b
}
O= *_i32(a,uint32(b)+268)
*_i32(a,uint32(O)+12)=7
P= *_i32(a,uint32(O)+168)
if P==0{goto a
}
i=P
t: *_i32(a,uint32(i)+12)=7
aH= *_i32(a,uint32(i)+40)
*_i32(a,uint32(i)+40)=aH+1
Q= *_i32(a,uint32(i)+168)
if Q!=0{i=Q
goto t
}
goto a
e:aN=int64(*_i16(a,uint32(l1)+34))
d=Fn22859(m,aN+1)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
if d==0{goto q
}
D=int32(*_i16(a,uint32(l1)+34))
if 0<D{goto u
}
l=n
v:I=0
*_u8(a,uint32(d+l))=uint8(I)
if l<=I{goto c
}
s=l+1
w:J=s+d-2
aw=int32(*_i8(a,uint32(J)))
if 66<=aw{goto c
}
ax=0
*_u8(a,uint32(J))=uint8(ax)
K=s-1
if 2<=K{s=K
goto w
}
c: *_i32(a,uint32(l1)+12)=d
g=d
goto f
u:p=5
k=n
E=n
F=D
x:as= *_i32(a,uint32(l1)+4)
G=as+p
at=int32(*_u8(a,uint32(G+5)))
if at&32==0{goto y
}
q=k
r=F
z:H=E+1
if H<r{p=p+12
k=q
E=H
F=r
goto x
}
l=q
goto v
y:au=int32(*_u8(a,uint32(G)))
*_u8(a,uint32(d+k))=uint8(au)
av=int32(*_i16(a,uint32(l1)+34))
q=k+1
r=av
goto z
r: *_i32(a,uint32(b)+296)=1
goto s
p:Fn23059(m,R,h,g)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto b
}
return
}
func Fn23590(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,aR,e,aS,aT,aU,N,i,f,j,O,P,c,Q,R,k int32
var l,S,T,U,V,W,X,Y,n,w,Z,aa,x,ab,ac,ad int32
var y,ae,o,af,z,p,A,ag,ah,B,ai,aj,ak,C,al,aV int32
var aW,am,an,ao,ap,aq,ar,as,q,aX,aY,D,E,F,at,aZ int32
var a0,au,av,G,aw,g,H,ax,a1,a2,I,r,ay,az,aA,d int32
var aB,aC,s,t,aD,aE,aF,aG,aH,aI,aJ,u,J,aK,aL,K int32
var aM,aN,aO,L,aP,h,aQ,v int32
_=a1
b=0
aR=m.G0
e=aR-16
m.G0=e
aS= *_i32(a,uint32(l0))
aT=int32(*_u8(a,uint32(aS)+33))
if aT&64==b{v=b
goto a
}
aU=int32(*_u8(a,uint32(l1)+43))
if aU!=0{v=b
goto a
}
N= *_i32(a,uint32(l1)+48)
if N!=0{goto f
}
z=b
g:p= *_i32(a,uint32(l1)+60)
A= *_i32(a,uint32(l1))
ag=int32(*_u8(a,uint32(A)))
if ag!=0{goto h
}
C=b
i:al= *_i32(a,uint32(p)+68)
if al!=0{goto j
}
an=p+60
ao=p- -64
k:ap=28167332
aq= *_i32(a,uint32(an))
if aq==0{G=ap
goto b
}
ar=ao
as=aq
l:q= *_i32(a,uint32(ar))
aX= *_i32(a,uint32(q)+16)
if C!=aX{goto d
}
aY= *_i32(a,uint32(q)+12)
D=aY
E=A
m:F=int32(*_u8(a,uint32(D)))
at=int32(*_u8(a,uint32(E)))
if F==at{goto n
}
aZ=int32(*_u8(a,uint32(F)+uint32(_consts[130])))
a0=int32(*_u8(a,uint32(at)+uint32(_consts[130])))
if aZ!=a0{goto d
}
o:au=1
D=D+au
E=E+au
goto m
a:m.G0=e+16
return v
f:i=b
f=N
p:j= *_i32(a,uint32(f)+20)
if j<=0{o=i
goto e
}
O=j&3
P=0
if 4<=uint32(j){goto q
}
Z=P
aa=i
r:x=f+Z<<3+36
ab=O
ac=aa
s:ad= *_i32(a,uint32(x))
if 31<ad{goto t
}
y=int32(int64(int32(1)<<(uint(ad)%32))|int64(ac))
u:ae=ab-1
if ae!=0{x=x+8
ab=ae
ac=y
goto s
}
o=y
e:af= *_i32(a,uint32(f)+4)
if af!=0{i=o
f=af
goto p
}
z=o
goto g
q:c=f+60
Q=P
R=i
v:k= -1
l=1
S= *_i32(a,uint32(c))
T= *_i32(a,uint32(c-8))
U= *_i32(a,uint32(c-16))
V= *_i32(a,uint32(c-24))
if 31<V{goto w
}
W=int32(int64(l<<(uint(V)%32))|int64(R))
x:if 31<U{goto y
}
X=int32(int64(l<<(uint(U)%32))|int64(W))
z:if 31<T{goto A
}
Y=int32(int64(l<<(uint(T)%32))|int64(X))
B:if 31<S{goto C
}
n=int32(int64(l<<(uint(S)%32))|int64(Y))
D:w=Q+4
if j&2147483644!=w{c=c+32
Q=w
R=n
goto v
}
if O==0{o=n
goto e
}
Z=w
aa=n
goto r
w:W=k
goto x
y:X=k
goto z
A:Y=k
goto B
C:n=k
goto D
t:y= -1
goto u
h:ah=ag
B=A+1
ai=b
E:aj=(ai+ah&223)* -1640531535
ak=int32(*_u8(a,uint32(B)))
if ak!=0{ah=ak
B=B+1
ai=aj
goto E
}
C=aj
goto i
j:aV= *_i32(a,uint32(p)+56)
aW=base.I32_rem_u_s(C,aV)
am=al+aW<<3
an=am
ao=am+4
goto k
b:aw= *_i32(a,uint32(G)+8)
if aw==0{v=z
goto a
}
g=z
H=aw
F:ax=0
*_i32(a,uint32(e)+12)=ax
a1=Fn23621(m,l0,l1,H,e+12,ax)
a=m.M
a2=m.ExcPending
if a2!=0{goto G
}
I= *_i32(a,uint32(e)+12)
if I==0{h=g
goto c
}
r=int32(*_u16(a,uint32(I)+50))
if r==0{h=g
goto c
}
ay=r&3
az= *_i32(a,uint32(I)+4)
aA=0
if 4<=uint32(r){goto H
}
aK=aA
aL=g
I:K=az+aK<<1
aM=ay
aN=aL
J:aO=int32(*_i16(a,uint32(K)))
if 31<aO{goto K
}
L=int32(int64(int32(1)<<(uint(aO)%32))|int64(aN))
L:aP=aM-1
if aP!=0{K=K+2
aM=aP
aN=L
goto J
}
h=L
c:aQ= *_i32(a,uint32(H)+12)
if aQ!=0{g=h
H=aQ
goto F
}
v=h
goto a
M:G=ap
goto b
d:av=as-1
if av!=0{ar=q
as=av
goto l
}
goto M
n:if F!=0{goto o
}
G=q
goto b
G:return 0
H:d=az
aB=aA
aC=g
N:s= -1
t=1
aD=int32(*_i16(a,uint32(d+6)))
aE=int32(*_i16(a,uint32(d+4)))
aF=int32(*_i16(a,uint32(d+2)))
aG=int32(*_i16(a,uint32(d)))
if 31<aG{goto O
}
aH=int32(int64(t<<(uint(aG)%32))|int64(aC))
P:if 31<aF{goto Q
}
aI=int32(int64(t<<(uint(aF)%32))|int64(aH))
R:if 31<aE{goto S
}
aJ=int32(int64(t<<(uint(aE)%32))|int64(aI))
T:if 31<aD{goto U
}
u=int32(int64(t<<(uint(aD)%32))|int64(aJ))
V:J=aB+4
if r&65532!=J{d=d+8
aB=J
aC=u
goto N
}
if ay==0{h=u
goto c
}
aK=J
aL=u
goto I
O:aH=s
goto P
Q:aI=s
goto R
S:aJ=s
goto T
U:u=s
goto V
K:L= -1
goto L
}
func Fn23722(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var s,t,D,E,F,G,H,I,J,b,K,e,c,L,j,l int32
var n,N,u,O,P,Q,v,R,S,w,o,T,U,V,W,f int32
var x,X,Y,Z,y,d,aa,ab,ac,ad,ae,af,ag,ah,ai,aj int32
var ak,al,am,an,ao,ap,aq,ar,as,z,at,p,g,au,av,aw int32
var ax,h,A,q,ay,az,aA,aB,i,r,aC,B,aD,aE,aF,k int32
var C int32
_,_,_,_,_,_=U,al,an,av,az,aD
s=0
t= *_i32(a,uint32(l0)+8)
if t==s{goto e
}
b=t
f:if l1!=0{goto g
}
r= *_i32(a,uint32(b)+108)
aC= *_i32(a,uint32(b)+112)
if aC<=r{goto h
}
*_i32(a,uint32(b)+108)=r+1
aF= *_i32(a,uint32(b)+104)
k=aF+r*20
C=0
*_i32(a,uint32(k)+16)=C
*_i32(a,uint32(k)+12)=C
*_i32(a,uint32(k)+8)=l4
*_i64(a,uint32(k))=9
return
e:D= *_i32(a,uint32(l0)+120)
if D!=0{goto c
}
E= *_i32(a,uint32(l0))
F=int32(*_u8(a,uint32(E)+80))
if F&8!=0{goto c
}
G=int32(*_u16(a,uint32(l0)+27))
H=G|128
*_u16(a,uint32(l0)+27)=uint16(H)
c:I=Fn23043(m,l0)
a=m.M
J=m.ExcPending
if J==0{b=I
goto f
}
a:return
g:K= *_i32(a,uint32(l0))
e= *_i32(a,uint32(l1))
c=Fn23568(m,K,e,1)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if e<=0{goto d
}
if c==0{goto d
}
j=l1+8
l=c+20
n=s
i:N= *_i32(a,uint32(j))
u=Fn23081(m,l0,N)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if u!=0{goto j
}
P= *_i32(a,uint32(l0))
Q= *_i32(a,uint32(P)+8)
v=Q
k: *_i32(a,uint32(l))=v
R= *_i32(a,uint32(c)+16)
S=int32(*_u8(a,uint32(j+8)))
*_u8(a,uint32(R+n))=uint8(S)
w=n+1
if e!=w{j=j+16
l=l+4
n=w
goto i
}
d:o= *_i32(a,uint32(b)+108)
T= *_i32(a,uint32(b)+112)
if T<=o{goto l
}
*_i32(a,uint32(b)+108)=o+1
W= *_i32(a,uint32(b)+104)
f=W+o*20
*_i32(a,uint32(f)+16)=0
*_i32(a,uint32(f)+12)=e
*_i32(a,uint32(f)+8)=l2
*_i32(a,uint32(f)+4)=l3
*_i32(a,uint32(f))=92
m:x= *_i32(a,uint32(b))
X=int32(*_u8(a,uint32(x)+87))
if X!=0{goto n
}
ar= *_i32(a,uint32(b)+104)
as= *_i32(a,uint32(b)+108)
z=ar+as*20
*_i32(a,uint32(z-4))=c
at=247
*_u8(a,uint32(z-19))=uint8(at)
b:p= *_i32(a,uint32(b)+108)
g=p+1
au= *_i32(a,uint32(b)+112)
if au<=p{goto o
}
*_i32(a,uint32(b)+108)=g
ax= *_i32(a,uint32(b)+104)
h=ax+p*20
*_i32(a,uint32(h)+16)=0
*_i32(a,uint32(h)+12)=g
*_i32(a,uint32(h)+8)=l4
*_i32(a,uint32(h)+4)=g
*_i32(a,uint32(h))=14
p:A=e-1
q= *_i32(a,uint32(b)+108)
ay= *_i32(a,uint32(b)+112)
if ay<=q{goto q
}
*_i32(a,uint32(b)+108)=q+1
aB= *_i32(a,uint32(b)+104)
i=aB+q*20
*_i32(a,uint32(i)+16)=0
*_i32(a,uint32(i)+12)=A
*_i32(a,uint32(i)+8)=l3
*_i32(a,uint32(i)+4)=l2
*_i32(a,uint32(i))=82
return
j:v=u
goto k
l:U=Fn23055(m,b,92,l3,l2,e)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto m
n:if c==0{goto b
}
Y= *_i32(a,uint32(x)+528)
if Y!=0{goto b
}
Z= *_i32(a,uint32(c))
y=Z-1
*_i32(a,uint32(c))=y
if y!=0{goto b
}
d= *_i32(a,uint32(c)+12)
aa= *_i32(a,uint32(d)+356)
if uint32(aa)<=uint32(c){goto r
}
ab= *_i32(a,uint32(d)+348)
if uint32(ab)<=uint32(c){goto s
}
ad= *_i32(a,uint32(d)+352)
if!(uint32(c)<uint32(ad)){ae= *_i32(a,uint32(d)+336)
*_i32(a,uint32(c))=ae
*_i32(a,uint32(d)+336)=c
goto b
}
r:af= *_i32(a,uint32(d)+528)
if af!=0{goto t
}
ah= *(*int32)(unsafe.Add(a,_consts[131]))
if ah!=0{goto u
}
v:ap= *(*int32)(unsafe.Add(a,_consts[132]))
m.T0[ap].(func(*base.Module,int32))(m,c)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto b
s:ac= *_i32(a,uint32(d)+344)
*_i32(a,uint32(c))=ac
*_i32(a,uint32(d)+344)=c
goto b
t:Fn22852(m,d,c)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto b
u:ai= *(*int32)(unsafe.Add(a,_consts[133]))
aj=m.T0[ai].(func(*base.Module,int32)int32)(m,c)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al=28166848
am= *(*int32)(unsafe.Add(a,_consts[134]))
*(*int32)(unsafe.Add(a,_consts[134]))=am-aj
an=28166884
ao= *(*int32)(unsafe.Add(a,_consts[135]))
*(*int32)(unsafe.Add(a,_consts[135]))=ao-1
goto v
o:av=Fn23055(m,b,14,g,l4,g)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto p
q:az=Fn23055(m,b,82,l2,l3,A)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
return
h:B=0
aD=Fn23055(m,b,9,B,l4,B)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
return
}
func Fn23784(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var ab,d,ac,e,ad,ae,f,o,af,ag,C,ah,ai,aj,g,ak int32
var D,al,am,an,h,E,F,ao,ap,aq,ar,c,i,s,G,t int32
var H,as,I,u,J,v,w,K,at,au,av,L,N,O,x,P int32
var Q,R,j,y,S,T,U,b,aw,ax,z,ay,V,az,aA,p int32
var q,A,k,W,X,aB,aC,aD,aE,l,n,Y,Z,aF,aG,aH int32
var aI,B,aJ,r,aK,aL,aM int32
var aa int64
_,_=am,au
ab=m.G0
d=ab-16
m.G0=d
ac= *_i32(a,uint32(l0)+4)
e= *_i32(a,uint32(ac)+8)
ad= *_i32(a,uint32(l0))
ae= *_i32(a,uint32(ad)+20)
f= *_i32(a,uint32(l2))
o=int32(*_u16(a,uint32(f)+16))
if o&2==0{goto f
}
af=int32(*_u8(a,uint32(f)+18))
if af!=1{goto f
}
ag= *_i32(a,uint32(f)+12)
g=ag
c:ak= *_i32(a,uint32(ae)+152)
if ak<g{goto k
}
if l1==3{goto l
}
aA=int32(*_u8(a,uint32(e)+2))
p=aA
q=e
d:A=0
k= *_i32(a,uint32(l2))
if k==A{l=A
goto e
}
W=int32(*_u16(a,uint32(k)+16))
X=514
if W&X!=X{goto g
}
aB=int32(*_u8(a,uint32(k)+18))
if aB!=1{goto g
}
aC= *_i32(a,uint32(k)+8)
l=aC
e:n= *_i32(a,uint32(l2)+4)
if n==0{goto a
}
Y=int32(*_u16(a,uint32(n)+16))
Z=514
if Y&Z!=Z{goto h
}
aF=int32(*_u8(a,uint32(n)+18))
if aF!=1{goto h
}
aG= *_i32(a,uint32(n)+8)
B=aG
m:if B==0{goto a
}
if l==0{goto a
}
aJ=Fn23072(m,l,B,q,p)
a=m.M
aa=base.I64_extend_i32_u(base.B2i32(aJ==0))
r= *_i32(a,uint32(l0))
aK=int32(*_u8(a,uint32(r)+17))
if aK&144!=0{goto n
}
aM=4
*_u16(a,uint32(r)+16)=uint16(aM)
*_i64(a,uint32(r))=aa
a:m.G0=d+16
return
f:if o&16!=0{goto o
}
if o&1!=0{g=0
goto c
}
ai=Fn22983(m,f,1)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
g=ai
goto c
o:C= *_i32(a,uint32(f)+12)
if o&1024==0{g=C
goto c
}
ah= *_i32(a,uint32(f))
g=ah+C
goto c
b:return
k:D=1
*_i32(a,uint32(l0)+20)=D
al= *_i32(a,uint32(l0))
am=Fn22917(m,al,8428040,-1,D,-1)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
goto a
l:h= *_i32(a,uint32(l2)+8)
if h==0{goto a
}
E=int32(*_u16(a,uint32(h)+16))
F=514
if E&F!=F{goto i
}
ao=int32(*_u8(a,uint32(h)+18))
if ao!=1{goto i
}
ap= *_i32(a,uint32(h)+8)
c=ap
p:if c==0{goto a
}
if c== -1{goto j
}
i=int32(*_u8(a,uint32(c)))
if i==0{goto j
}
s=c
G=i
t=0
q:if uint32(G&255)<192{goto r
}
I=s
s:u=I+1
J=int32(*_i8(a,uint32(u)))
if J< -64{I=u
goto s
}
v=u
w=J
t:if w&255!=0{goto u
}
v:if t==0{goto w
}
j:K=1
*_i32(a,uint32(l0)+20)=K
at= *_i32(a,uint32(l0))
au=Fn22917(m,at,8660935,-1,K,-1)
a=m.M
av=m.ExcPending
if av!=0{goto b
}
goto a
i:if E&1!=0{goto a
}
aq=Fn22866(m,h,1)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
c=aq
goto p
w:if 192<=uint32(i){goto x
}
b=i
y:aw=int32(*_u8(a,uint32(e)))
if aw!=b{goto z
}
A:z= *_i32(a,uint32(e))
*_i32(a,uint32(d)+12)=z
if z&255==b{goto B
}
C:V=d+12
if b!=int32(uint32(z)>>8)&255{p=b
q=V
goto d
}
az=0
*_u8(a,uint32(d)+13)=uint8(az)
p=b
q=V
goto d
r:H=s+1
as=int32(*_u8(a,uint32(H)))
v=H
w=as
goto t
u:if v!= -1{s=v
G=w
t=t+1
goto q
}
goto v
x:L=int32(*_u8(a,uint32(i)+uint32(_consts[136])))
N=int32(*_i8(a,uint32(c)+1))
if N<= -65{goto D
}
j=L
E:y=65533
if j&-2048==55296{goto F
}
S=j
G:if uint32(j)<128{goto H
}
T=S
I:if j&-2==65534{goto J
}
U=T
K:b=U
goto y
D:O=N
x=c+2
P=L
L:Q=O&63|P<<6
R=int32(*_i8(a,uint32(x)))
if R< -64{O=R
x=x+1
P=Q
goto L
}
j=Q
goto E
F:S=y
goto G
H:T=y
goto I
J:U=y
goto K
z:ax=int32(*_u8(a,uint32(e)+1))
if b!=ax{p=b
q=e
goto d
}
goto A
B:ay=0
*_u8(a,uint32(d)+12)=uint8(ay)
goto C
g:if W&1!=0{l=A
goto e
}
aD=Fn22866(m,k,1)
a=m.M
aE=m.ExcPending
if aE!=0{goto b
}
l=aD
goto e
h:if Y&1!=0{goto a
}
aH=Fn22866(m,n,1)
a=m.M
aI=m.ExcPending
if aI!=0{goto b
}
B=aH
goto m
n:Fn22916(m,r,aa)
a=m.M
aL=m.ExcPending
if aL!=0{goto b
}
goto a
goto a
}
func Fn24055(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,P,Q,R,z,A,S,T,U,V,B,W,X,Y,j,Z int32
var aa,ab,ac,ad,q,ae,af,ag,r,ah,ai,C,aj,c,s,d int32
var e,D,t,k,l,u,E,ak,al,n,v,F,am,an,G,ao int32
var w,H,ap,I,x,y,J,f,g,h,aq,ar,as,at,au,av int32
var aw,ax,ay,az,o,p,i,aA int32
var K,L,N,O int64
_,_,_=af,au,aw
b=0
P=m.G0
Q=m.G4
if P-Q<65536{goto k
}
R=m.G0
m.G0=R-32
z=1
if l2&z!=0{o=z
p=b
goto d
}
A=7
S=Fn22857(m)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S!=0{o=A
p=b
goto d
}
U= *(*int32)(unsafe.Add(a,_consts[131]))
if U!=0{goto l
}
ai= *(*int32)(unsafe.Add(a,_consts[137]))
C=m.T0[ai].(func(*base.Module,int32)int32)(m,8)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if C==0{o=A
p=b
goto d
}
c=C
f: *_i64(a,uint32(c))=1
if l2<=0{goto g
}
s=b
d=1
e=b
m:D=l1+s<<2
t= *_i32(a,uint32(D))
if t==0{f=b
g=d
h=e
goto b
}
k= *_i32(a,uint32(D)+4)
l=0
n:u=int32(*_u8(a,uint32(l+t)))
E=int32(*_u8(a,uint32(l)+uint32(_consts[138])))
if u==E{goto o
}
ak=int32(*_u8(a,uint32(u)+uint32(_consts[130])))
al=int32(*_u8(a,uint32(E)+uint32(_consts[130])))
if ak==al{goto h
}
n=0
p:v=int32(*_u8(a,uint32(n+t)))
F=int32(*_u8(a,uint32(n)+uint32(_consts[139])))
if v==F{goto q
}
am=int32(*_u8(a,uint32(v)+uint32(_consts[130])))
an=int32(*_u8(a,uint32(F)+uint32(_consts[130])))
if am==an{goto i
}
f=b
g=d
h=e
b:if h!=0{goto r
}
if f!=0{goto g
}
s:aq= *(*int32)(unsafe.Add(a,_consts[131]))
if aq!=0{goto t
}
u:ay= *(*int32)(unsafe.Add(a,_consts[132]))
m.T0[ay].(func(*base.Module,int32))(m,c)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
o=1
p=0
d: *_i32(a,uint32(l3))=p
i=o
c:aA=m.G0
m.G0=aA+32
return i
k:base.Wasm_trap_unreachable()
for{}
g: *_i32(a,uint32(l3))=c
i=0
goto c
a:return 0
l:V= *(*int32)(unsafe.Add(a,_consts[140]))
B=m.T0[V].(func(*base.Module,int32)int32)(m,8)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *(*int32)(unsafe.Add(a,_consts[141]))
if uint32(X)<=7{goto v
}
w:K= *(*int64)(unsafe.Add(a,_consts[142]))
if K<=0{goto e
}
L=base.I64_extend_i32_s(B)
N=int64(*(*uint32)(unsafe.Add(a,_consts[134])))
if K-L<=N{goto x
}
*(*int32)(unsafe.Add(a,_consts[143]))=0
e:Y= *(*int32)(unsafe.Add(a,_consts[137]))
j=m.T0[Y].(func(*base.Module,int32)int32)(m,B)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if j==0{goto y
}
aa= *(*int32)(unsafe.Add(a,_consts[133]))
ab=m.T0[aa].(func(*base.Module,int32)int32)(m,j)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *(*int32)(unsafe.Add(a,_consts[134]))
q=ab+ad
*(*int32)(unsafe.Add(a,_consts[134]))=q
ae= *(*int32)(unsafe.Add(a,_consts[144]))
if uint32(ae)<uint32(q){goto z
}
A:af=28166884
ag= *(*int32)(unsafe.Add(a,_consts[135]))
r=ag+1
*(*int32)(unsafe.Add(a,_consts[135]))=r
ah= *(*int32)(unsafe.Add(a,_consts[145]))
if uint32(r)<=uint32(ah){c=j
goto f
}
*(*int32)(unsafe.Add(a,_consts[145]))=r
c=j
goto f
v: *(*int32)(unsafe.Add(a,_consts[141]))=8
goto w
x: *(*int32)(unsafe.Add(a,_consts[143]))=1
O= *(*int64)(unsafe.Add(a,_consts[146]))
if O==0{goto e
}
if N<O-L{goto e
}
*_i32(a,uint32(l3))=0
i=7
goto c
y: *_i32(a,uint32(l3))=0
i=7
goto c
z: *(*int32)(unsafe.Add(a,_consts[144]))=q
goto A
h:l=l+1
goto n
j:J=s+2
if J<l2{s=J
d=x
e=y
goto m
}
f=1
g=x
h=y
goto b
B:H=int32(*_u8(a,uint32(k)))
if H&254!=48{goto C
}
ap=int32(*_u8(a,uint32(k)+1))
if ap!=0{goto D
}
I=base.B2i32(H==48)
*_i32(a,uint32(c))=I
x=I
y=e
goto j
o:if u==0{goto B
}
goto h
i:n=n+1
goto p
E:G=int32(*_u8(a,uint32(k)))
if 2<uint32((G-48)&255){goto F
}
ao=int32(*_u8(a,uint32(k)+1))
if ao!=0{goto G
}
if G&255!=48{goto H
}
w=0
I: *_i32(a,uint32(c)+4)=w
x=d
y=w
goto j
q:if v==0{goto E
}
goto i
F:f=b
g=d
h=e
goto b
G:f=b
g=d
h=e
goto b
H:w=2
goto I
C:f=b
g=d
h=e
goto b
D:f=b
g=d
h=e
goto b
r:if f&g==0{goto s
}
*_i32(a,uint32(l3))=c
i=0
goto c
t:ar= *(*int32)(unsafe.Add(a,_consts[133]))
as=m.T0[ar].(func(*base.Module,int32)int32)(m,c)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au=28166848
av= *(*int32)(unsafe.Add(a,_consts[134]))
*(*int32)(unsafe.Add(a,_consts[134]))=av-as
aw=28166884
ax= *(*int32)(unsafe.Add(a,_consts[135]))
*(*int32)(unsafe.Add(a,_consts[135]))=ax-1
goto u
}
func Fn24068(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var D,E,F,G,H,p,I,J,K,f,L,N,O,P,Q,h int32
var R,S,T,i,U,V,q,W,r,X,Y,s,Z,aa,j,t int32
var ab,ac,u,ad,k,ae,af,ag,ah,ai,aj,ak,al,am,an,ao int32
var ap,aq,ar,as,at,au,av,aw,ax,ay,b,c,g,e,l,az int32
var aA,aB,v,aC,aD,aE,aF,w,x,aG,aH,n,o,y int32
var z,A,B,C,d int64
_,_,_,_,_=S,ai,ak,as,au
D= *_i32(a,uint32(l0)+8)
if D==0{goto h
}
if l1==0{goto f
}
i:aa= *_i32(a,uint32(l1)+8)
if 0<aa{goto j
}
k:k= *_i32(a,uint32(l1)+4)
if k!=0{goto l
}
m:ao= *(*int32)(unsafe.Add(a,_consts[131]))
if ao!=0{goto n
}
o:aw= *(*int32)(unsafe.Add(a,_consts[132]))
m.T0[aw].(func(*base.Module,int32))(m,l1)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
f:Fn24059(m,l2)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
return 0
b:g= *_i32(a,uint32(c)+8)
if g<=0{n=g
goto g
}
e=c+8
l= *_i32(a,uint32(e+g<<2))
az= *_i32(a,uint32(l2)+16)
if az==0{goto p
}
aE= *_i32(a,uint32(l)+16)
if aE!=0{n=g
goto g
}
Fn24059(m,l)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
w= *_i32(a,uint32(l0)+12)
x=1
*_i32(a,uint32(l0)+12)=w-x
aG= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(aG+w<<2-8))=l2
aH= *_i32(a,uint32(e))
n=aH-x
g:o=n
y=l2
q: *_i32(a,uint32(c)+8)=o+1
*_i32(a,uint32(c+o<<2+12))=y
return c
c:d=0
*_i64(a,uint32(b)+40)=d
*_i64(a,uint32(b)+32)=d
*_i64(a,uint32(b)+24)=d
*_i64(a,uint32(b)+16)=d
*_i64(a,uint32(b)+8)=d
*_i64(a,uint32(b))=d
c=b
goto b
h:if l1==0{goto r
}
r= *_i32(a,uint32(l1)+8)
if r&7!=0{goto s
}
X=Fn22857(m)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X==0{goto t
}
u: *_i32(a,uint32(l0)+8)=7
goto i
r:E=Fn22857(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E!=0{goto d
}
G= *(*int32)(unsafe.Add(a,_consts[131]))
if G!=0{goto v
}
V= *(*int32)(unsafe.Add(a,_consts[137]))
q=m.T0[V].(func(*base.Module,int32)int32)(m,48)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if q!=0{b=q
goto c
}
d: *_i32(a,uint32(l0)+8)=7
goto f
a:return 0
v:H= *(*int32)(unsafe.Add(a,_consts[140]))
p=m.T0[H].(func(*base.Module,int32)int32)(m,48)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *(*int32)(unsafe.Add(a,_consts[141]))
if uint32(J)<=47{goto w
}
x:z= *(*int64)(unsafe.Add(a,_consts[142]))
if z<=0{goto e
}
A=base.I64_extend_i32_s(p)
B=int64(*(*uint32)(unsafe.Add(a,_consts[134])))
if z-A<=B{goto y
}
*(*int32)(unsafe.Add(a,_consts[143]))=0
e:K= *(*int32)(unsafe.Add(a,_consts[137]))
f=m.T0[K].(func(*base.Module,int32)int32)(m,p)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if f==0{goto d
}
N= *(*int32)(unsafe.Add(a,_consts[133]))
O=m.T0[N].(func(*base.Module,int32)int32)(m,f)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *(*int32)(unsafe.Add(a,_consts[134]))
h=O+Q
*(*int32)(unsafe.Add(a,_consts[134]))=h
R= *(*int32)(unsafe.Add(a,_consts[144]))
if uint32(R)<uint32(h){goto z
}
A:S=28166884
T= *(*int32)(unsafe.Add(a,_consts[135]))
i=T+1
*(*int32)(unsafe.Add(a,_consts[135]))=i
U= *(*int32)(unsafe.Add(a,_consts[145]))
if uint32(i)<=uint32(U){b=f
goto c
}
*(*int32)(unsafe.Add(a,_consts[145]))=i
b=f
goto c
w: *(*int32)(unsafe.Add(a,_consts[141]))=48
goto x
y: *(*int32)(unsafe.Add(a,_consts[143]))=1
C= *(*int64)(unsafe.Add(a,_consts[146]))
if C==0{goto e
}
if B<C-A{goto e
}
goto d
z: *(*int32)(unsafe.Add(a,_consts[144]))=h
goto A
s:c=l1
goto b
t:s=Fn22861(m,l1,base.I64_extend_i32_u(r<<2+48))
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if s!=0{c=s
goto b
}
goto u
j:j=l1+12
t=0
B:ab= *_i32(a,uint32(j))
Fn24059(m,ab)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
u=t+1
ad= *_i32(a,uint32(l1)+8)
if u<ad{j=j+4
t=u
goto B
}
goto k
l:ae= *(*int32)(unsafe.Add(a,_consts[131]))
if ae!=0{goto C
}
D:am= *(*int32)(unsafe.Add(a,_consts[132]))
m.T0[am].(func(*base.Module,int32))(m,k)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto m
C:af= *(*int32)(unsafe.Add(a,_consts[133]))
ag=m.T0[af].(func(*base.Module,int32)int32)(m,k)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai=28166848
aj= *(*int32)(unsafe.Add(a,_consts[134]))
*(*int32)(unsafe.Add(a,_consts[134]))=aj-ag
ak=28166884
al= *(*int32)(unsafe.Add(a,_consts[135]))
*(*int32)(unsafe.Add(a,_consts[135]))=al-1
goto D
n:ap= *(*int32)(unsafe.Add(a,_consts[133]))
aq=m.T0[ap].(func(*base.Module,int32)int32)(m,l1)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as=28166848
at= *(*int32)(unsafe.Add(a,_consts[134]))
*(*int32)(unsafe.Add(a,_consts[134]))=at-aq
au=28166884
av= *(*int32)(unsafe.Add(a,_consts[135]))
*(*int32)(unsafe.Add(a,_consts[135]))=av-1
goto o
p:Fn24059(m,l2)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB= *_i32(a,uint32(e))
v=1
*_i32(a,uint32(e))=aB-v
aC= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=aC-v
aD= *_i32(a,uint32(e))
o=aD
y=l
goto q
}
func Fn24105(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var ap,aq,ar,as,s,w,x,at,au,d,av,i,y,aw,ax,ay int32
var N,O,z,c,P,az,f,A,j,Q,aA,k,R,aB,S,l int32
var T,B,U,V,W,X,aC,aD,n,aE,aF,Y,aG,aH,Z,aI int32
var C,b,aJ,g,D,o,aa,aK,p,ab,aL,ac,q,ad,E,ae int32
var af,ag,ah,aM,aN,r,aO,aP,ai,aQ,aR,aS,h,F,aT,aU int32
var aV,aW,aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6,G,e,aj,ak int32
var H,al,I,a7,a8,a9,ba,bb,bc,bd,be,bf,bg,bh,J,am int32
var bi,bj,bk,bl,bm,bn,bo,bp,bq,br,an,bs int32
var K,L,t,bt,bu,u,ao,bv,bw,v,bx,by int64
_,_,_,_,_,_=aX,aZ,bb,bd,bm,bo
ap=m.G0
aq=m.G4
if ap-aq<65536{goto k
}
ar=m.G0
m.G0=ar-32
as= *_i32(a,uint32(l0)+44)
if as!=0{goto g
}
s=0
w=8
x=1
K=base.I64_extend_i32_s(l3)+base.I64_extend_i32_u(l2)<<37+68719476736
L=32
l:at=Fn22857(m)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at!=0{goto h
}
d=Fn22861(m,s,L&4294967264|8)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if d==0{goto h
}
i=d+w
t=0
*_i64(a,uint32(i)+24)=t
*_i64(a,uint32(i)+16)=t
*_i64(a,uint32(i)+8)=t
*_i64(a,uint32(i))=t
y=Fn24094(m,l0,K)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
*_i32(a,uint32(i))=y
if y!=0{goto m
}
N=0
n: *_i32(a,uint32(d))=x
O= *_i32(a,uint32(l0)+44)
if O|N==0{s=d
w=w+32
x=x+1
K=K+2147483648
L=L+32
goto l
}
if O!=0{e=d
goto b
}
*_i32(a,uint32(d)+4)=l2
z= *_i32(a,uint32(d))
if l1==0{goto o
}
C= *_i32(a,uint32(l0)+44)
if C!=0{G=C
goto c
}
if z<=0{G=C
goto c
}
u=base.I64_extend_i32_u(z)
p:ao=u-1
b=d+8+base.I32_wrap_i64(ao)<<5
q:aJ=m.G0
g=aJ-16
m.G0=g
D= *_i32(a,uint32(b))
o= *_i32(a,uint32(b)+4)
if o!=0{goto r
}
*_i32(a,uint32(b)+4)=1
q= *_i32(a,uint32(D))
ad=int32(*_i8(a,uint32(q)+1))
E=ad&255
if 0<=ad{goto s
}
ae=int32(*_i8(a,uint32(q)+2))
af=ae&255
if 0<=ae{goto t
}
ag=int32(*_i8(a,uint32(q)+3))
if 0<=ag{goto u
}
ah=1
aM=Fn24086(m,q+ah,g+8)
a=m.M
aN= *_i32(a,uint32(g)+8)
*_i32(a,uint32(b)+16)=aN&2147483647
r=aM+ah
d: *_i32(a,uint32(b)+4)=r
aO=Fn24086(m,r+q,b+24)
a=m.M
aP= *_i32(a,uint32(b)+4)
ai=aO+aP
*_i32(a,uint32(b)+12)=ai
*_i32(a,uint32(b)+4)=ai
i:aS= *_i32(a,uint32(b)+8)
m.G0=g+16
if aS==0{goto q
}
*_i32(a,uint32(b)+8)=0
if uint64(u)<2{goto e
}
h=b-32
F= *_i32(a,uint32(h))
if F!=0{goto v
}
w:v=0
*_i64(a,uint32(h)+24)=v
*_i64(a,uint32(h)+16)=v
*_i64(a,uint32(h)+8)=v
*_i64(a,uint32(h))=v
bx=int64(*_i32(a,uint32(b)+16))
by=int64(*_u32(a,uint32(d)+4))
a3=Fn24094(m,l0,bx+(u<<31+by<<37)+64424509440)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
*_i32(a,uint32(h))=a3
a5= *_i32(a,uint32(l0)+44)
if a5==0{u=ao
goto p
}
e=d
b:aj= *_i32(a,uint32(e))
if 0<aj{goto x
}
y:bi= *(*int32)(unsafe.Add(a,_consts[131]))
if bi!=0{goto z
}
A:bq= *(*int32)(unsafe.Add(a,_consts[132]))
m.T0[bq].(func(*base.Module,int32))(m,e)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
g:an=0
B:bs=m.G0
m.G0=bs+32
return an
k:base.Wasm_trap_unreachable()
for{}
c:if G==0{an=d
goto B
}
e=d
goto b
e:a6= *_i32(a,uint32(l0)+44)
G=a6
goto c
h: *_i32(a,uint32(l0)+44)=7
if s==0{goto g
}
e=s
goto b
a:return 0
m:ax= *_i32(a,uint32(y))
ay=int32(*_u8(a,uint32(ax)))
N=(ay^ -1)&1
goto n
o:if z<=0{goto e
}
c=d+8
P=0
C:az=m.G0
f=az-16
m.G0=f
A= *_i32(a,uint32(c))
j= *_i32(a,uint32(c)+4)
if j!=0{goto D
}
*_i32(a,uint32(c)+4)=1
l= *_i32(a,uint32(A))
T=int32(*_i8(a,uint32(l)+1))
B=T&255
if 0<=T{goto E
}
U=int32(*_i8(a,uint32(l)+2))
V=U&255
if 0<=U{goto F
}
W=int32(*_i8(a,uint32(l)+3))
if 0<=W{goto G
}
X=1
aC=Fn24086(m,l+X,f+8)
a=m.M
aD= *_i32(a,uint32(f)+8)
*_i32(a,uint32(c)+16)=aD&2147483647
n=aC+X
f: *_i32(a,uint32(c)+4)=n
aE=Fn24086(m,n+l,c+24)
a=m.M
aF= *_i32(a,uint32(c)+4)
Y=aE+aF
*_i32(a,uint32(c)+12)=Y
*_i32(a,uint32(c)+4)=Y
j:m.G0=f+16
Z=P+1
aI= *_i32(a,uint32(d))
if Z<aI{c=c+32
P=Z
goto C
}
goto e
H:aG= *_i32(a,uint32(c)+16)
*_i32(a,uint32(c)+16)=aG+k+1
aH=Fn24086(m,R,f+8)
a=m.M
bt= *_i64(a,uint32(c)+24)
bu= *_i64(a,uint32(f)+8)
*_i64(a,uint32(c)+24)=bt+bu
*_i32(a,uint32(c)+4)=aH+j+k
goto j
D:Q= *_i32(a,uint32(A)+4)
if j<Q{goto I
}
J: *_i32(a,uint32(c)+8)=1
goto j
I:aA= *_i32(a,uint32(A))
k=0
K:R=k+(aA+j)
aB=int32(*_u8(a,uint32(R)))
if aB!=0{goto H
}
S=k+1
if j-Q+S!=0{k=S
goto K
}
goto J
E: *_i32(a,uint32(c)+16)=B
n=2
goto f
F: *_i32(a,uint32(c)+16)=B<<7&16256|V
n=3
goto f
G: *_i32(a,uint32(c)+16)=V<<7&16256|B<<14&2080768|W
n=4
goto f
L:aQ= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=aQ+p+1
aR=Fn24086(m,ab,g+8)
a=m.M
bv= *_i64(a,uint32(b)+24)
bw= *_i64(a,uint32(g)+8)
*_i64(a,uint32(b)+24)=bv+bw
*_i32(a,uint32(b)+4)=aR+o+p
goto i
r:aa= *_i32(a,uint32(D)+4)
if o<aa{goto M
}
N: *_i32(a,uint32(b)+8)=1
goto i
M:aK= *_i32(a,uint32(D))
p=0
O:ab=p+(aK+o)
aL=int32(*_u8(a,uint32(ab)))
if aL!=0{goto L
}
ac=p+1
if o-aa+ac!=0{p=ac
goto O
}
goto N
s: *_i32(a,uint32(b)+16)=E
r=2
goto d
t: *_i32(a,uint32(b)+16)=E<<7&16256|af
r=3
goto d
u: *_i32(a,uint32(b)+16)=af<<7&16256|E<<14&2080768|ag
r=4
goto d
v:aT= *(*int32)(unsafe.Add(a,_consts[131]))
if aT!=0{goto P
}
Q:a1= *(*int32)(unsafe.Add(a,_consts[132]))
m.T0[a1].(func(*base.Module,int32))(m,F)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
goto w
P:aU= *(*int32)(unsafe.Add(a,_consts[133]))
aV=m.T0[aU].(func(*base.Module,int32)int32)(m,F)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
aX=28166848
aY= *(*int32)(unsafe.Add(a,_consts[134]))
*(*int32)(unsafe.Add(a,_consts[134]))=aY-aV
aZ=28166884
a0= *(*int32)(unsafe.Add(a,_consts[135]))
*(*int32)(unsafe.Add(a,_consts[135]))=a0-1
goto Q
x:ak=aj
H=e+8
al=0
R:I= *_i32(a,uint32(H))
if I!=0{goto S
}
J=ak
T:am=al+1
if am<J{ak=J
H=H+32
al=am
goto R
}
goto y
S:a7= *(*int32)(unsafe.Add(a,_consts[131]))
if a7!=0{goto U
}
V:bf= *(*int32)(unsafe.Add(a,_consts[132]))
m.T0[bf].(func(*base.Module,int32))(m,I)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
bh= *_i32(a,uint32(e))
J=bh
goto T
U:a8= *(*int32)(unsafe.Add(a,_consts[133]))
a9=m.T0[a8].(func(*base.Module,int32)int32)(m,I)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
bb=28166848
bc= *(*int32)(unsafe.Add(a,_consts[134]))
*(*int32)(unsafe.Add(a,_consts[134]))=bc-a9
bd=28166884
be= *(*int32)(unsafe.Add(a,_consts[135]))
*(*int32)(unsafe.Add(a,_consts[135]))=be-1
goto V
z:bj= *(*int32)(unsafe.Add(a,_consts[133]))
bk=m.T0[bj].(func(*base.Module,int32)int32)(m,e)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
bm=28166848
bn= *(*int32)(unsafe.Add(a,_consts[134]))
*(*int32)(unsafe.Add(a,_consts[134]))=bn-bk
bo=28166884
bp= *(*int32)(unsafe.Add(a,_consts[135]))
*(*int32)(unsafe.Add(a,_consts[135]))=bp-1
goto A
}
func Fn24459(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var s,b,t,u,h,v,w,x,y,c,z,A,B,d,C,D int32
var E,F,G,H,i,I,J,K,L,j,e,N,O,P,Q,k int32
var R,S,T,U,V,l,W,X,Y,Z,aa,n,ab,ac,ad,ae int32
var af,o,ag,ah,ai,p,aj,ak,al,am,q,an,ao,ap,aq,f int32
var ar,as,at,g,au,av,aw,ax,ay,az int32
var r int64
s=m.G0
b=s-16
m.G0=b
t= *_i32(a,uint32(l1)+120)
if t==l2{goto g
}
switch l2-1{case 0:goto j
case 1:goto k
case 2:goto l
case 3:goto m
case 4:goto n
default:}
if l3==0{goto c
}
u=int32(*_u8(a,uint32(l3)+1075))
if u&64==0{goto c
}
h= *_i32(a,uint32(l3)+2064)
if h!=0{goto o
}
if l0==0{goto c
}
p:w= *_i32(a,uint32(l0))
x= *_i32(a,uint32(w)+8)
if x<=0{goto c
}
Fn24491(m,l3,l0,9561308,0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c:c=l1+4
z= *_i32(a,uint32(c)+4)
if z!=0{goto q
}
r: *_i32(a,uint32(c)+4)=0
d=l1+20
C= *_i32(a,uint32(d)+4)
if C!=0{goto s
}
t: *_i32(a,uint32(d)+4)=0
r=0
*_i64(a,uint32(l1)+112)=r
*_i32(a,uint32(l1)+108)=1
*_i32(a,uint32(l1)+120)=0
*_i64(a,uint32(l1)+36)=r
F=int32(*_u8(a,uint32(l1)+124))
G=F&241
*_u8(a,uint32(l1)+124)=uint8(G)
g:m.G0=b+16
return
b: *_i32(a,uint32(l1)+120)=l2
f=l1+4
ar= *_i32(a,uint32(f)+4)
if ar!=0{goto u
}
v: *_i32(a,uint32(f)+4)=0
g=l1+20
au= *_i32(a,uint32(g)+4)
if au!=0{goto w
}
x: *_i32(a,uint32(g)+4)=0
*_i32(a,uint32(l3)+2332)=0
ax= *_i32(a,uint32(l3)+268)
ay= *(*int32)(unsafe.Add(a,_consts[147]))
m.T0[ay].(func(*base.Module,int32))(m,ax)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
*_i32(a,uint32(l3)+268)=0
goto g
n:if l3==0{goto b
}
am=int32(*_u8(a,uint32(l3)+1075))
if am&64==0{goto b
}
q= *_i32(a,uint32(l3)+2064)
if q!=0{goto y
}
if l0==0{goto b
}
z:ao= *_i32(a,uint32(l0))
ap= *_i32(a,uint32(ao)+8)
if ap<=0{goto b
}
Fn24491(m,l3,l0,9575067,0)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto b
m:if l3==0{goto h
}
aa=int32(*_u8(a,uint32(l3)+1075))
if aa&64==0{goto h
}
n= *_i32(a,uint32(l3)+2064)
if n!=0{goto A
}
if l0==0{goto i
}
B:ac= *_i32(a,uint32(l0))
ad= *_i32(a,uint32(ac)+8)
if ad<=0{goto i
}
Fn24491(m,l3,l0,9575098,0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af=int32(*_u8(a,uint32(l3)+1075))
if af&64==0{goto h
}
i:o= *_i32(a,uint32(l3)+2064)
if o!=0{goto C
}
D:ah= *_i32(a,uint32(l0)+8)
ai=int32(*_u8(a,uint32(ah)+4))
if ai&1!=0{goto E
}
p=9844351
F: *_i32(a,uint32(b))=p
Fn24489(m,l3,8392296,b)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
h:ak=int32(*_u8(a,uint32(l3)+1740))
al=ak&252|1
*_u8(a,uint32(l3)+1740)=uint8(al)
goto b
l:if l3==0{goto d
}
V=int32(*_u8(a,uint32(l3)+1075))
if V&64==0{goto d
}
l= *_i32(a,uint32(l3)+2064)
if l!=0{goto G
}
if l0==0{goto d
}
H:X= *_i32(a,uint32(l0))
Y= *_i32(a,uint32(X)+8)
if Y<=0{goto d
}
Fn24491(m,l3,l0,9573281,0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
d: *_i32(a,uint32(l1)+120)=3
goto g
k:if l3==0{goto e
}
Q=int32(*_u8(a,uint32(l3)+1075))
if Q&64==0{goto e
}
k= *_i32(a,uint32(l3)+2064)
if k!=0{goto I
}
if l0==0{goto e
}
J:S= *_i32(a,uint32(l0))
T= *_i32(a,uint32(S)+8)
if T<=0{goto e
}
Fn24491(m,l3,l0,9573249,0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
e: *_i32(a,uint32(l1)+120)=2
goto g
j:if l3==0{goto f
}
H=int32(*_u8(a,uint32(l3)+1075))
if H&64==0{goto f
}
i= *_i32(a,uint32(l3)+2064)
if i!=0{goto K
}
if l0==0{goto f
}
L:J= *_i32(a,uint32(l0))
K= *_i32(a,uint32(J)+8)
if K<=0{goto f
}
Fn24491(m,l3,l0,9561374,0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
f:j=1
*_i32(a,uint32(l1)+108)=j
*_i32(a,uint32(l1)+120)=j
e=l1+4
N= *_i32(a,uint32(e)+4)
if N!=0{goto M
}
N: *_i32(a,uint32(e)+4)=0
goto g
o:if l0==0{goto c
}
v= *_i32(a,uint32(h)+4)
if 0<v{goto p
}
goto c
a:return
q:A= *_i32(a,uint32(c))
B=0
*_u8(a,uint32(A))=uint8(B)
goto r
s:D= *_i32(a,uint32(d))
E=0
*_u8(a,uint32(D))=uint8(E)
goto t
K:if l0==0{goto f
}
I= *_i32(a,uint32(i)+4)
if 0<I{goto L
}
goto f
M:O= *_i32(a,uint32(e))
P=0
*_u8(a,uint32(O))=uint8(P)
goto N
I:if l0==0{goto e
}
R= *_i32(a,uint32(k)+4)
if 0<R{goto J
}
goto e
G:if l0==0{goto d
}
W= *_i32(a,uint32(l)+4)
if 0<W{goto H
}
goto d
A:if l0==0{goto i
}
ab= *_i32(a,uint32(n)+4)
if 0<ab{goto B
}
goto i
C:ag= *_i32(a,uint32(o)+4)
if ag<=0{goto h
}
goto D
E:p=9240203
goto F
y:if l0==0{goto b
}
an= *_i32(a,uint32(q)+4)
if 0<an{goto z
}
goto b
u:as= *_i32(a,uint32(f))
at=0
*_u8(a,uint32(as))=uint8(at)
goto v
w:av= *_i32(a,uint32(g))
aw=0
*_u8(a,uint32(av))=uint8(aw)
goto x
}
func Fn25589(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var am,an,ao,b,d,x,ap,aq,y,ar,as,p,at,au,av,aw int32
var l,ax,h,ay,L,az,N,aA,n,aB,O,aC,P,aD,q,Q int32
var r,R,S,i,z,aE,T,aF,aG,U,V,aH,aI,aJ,W,aK int32
var aL,aM,X,aN,aO,aP,aQ,Y,s,o,t,aR,Z,A,aa,f int32
var aS,B,aT,u,aU,aV,aW,c,e,aX,ab,aY,aZ,C,a0,a1 int32
var a2,a3,a4,a5,a6,a7,j,v,ac,a8,a9,D,E,F,ad,ae int32
var af,G,ag,H,ah,ba,I,ai,J,bb,aj,bc,K,bd,ak,be int32
var k,bf,bg,g,bh,bi,bj,bk,bl,bm,al,bn,bo,w int32
var bp,bq,br,bs,bt,bu,bv,bw,bx,by,bz int64
am=m.G0
an=m.G4
if am-an<65536{goto i
}
ao=m.G0
b=ao-16
m.G0=b
d= *_i32(a,uint32(l5))
x=d+12
ap= *_i32(a,uint32(d)+28)
if ap!=0{goto j
}
y= *_i32(a,uint32(d)+36)
ar= *_i32(a,uint32(y)+24)
as= *_i32(a,uint32(l0)+4)
p=m.T0[as].(func(*base.Module,int32,int32)int32)(m,l4+ar+13,l0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
*_i32(a,uint32(x))=p
if p==0{goto k
}
*_i32(a,uint32(b)+12)=p+1
aw=13
*_u8(a,uint32(p))=uint8(aw)
l=b+12
ax= *_i32(a,uint32(y)+20)
h= *_i32(a,uint32(y)+24)
ay= *_i32(a,uint32(l))
L=8
*_i32(a,uint32(ay))=int32(uint32((h^base.I32_rotr(h,int32(16)))&-16711936)>>(uint(L)%32))^base.I32_rotr(h,L)
az= *_i32(a,uint32(l))
N=az+4
*_i32(a,uint32(l))=N
if h!=0{goto l
}
m:n=b+12
aB= *_i32(a,uint32(n))
O=8
*_i32(a,uint32(aB))=int32(uint32((l4^base.I32_rotr(l4,int32(16)))&-16711936)>>(uint(O)%32))^base.I32_rotr(l4,O)
aC= *_i32(a,uint32(n))
P=aC+4
*_i32(a,uint32(n))=P
if l4!=0{goto n
}
o:q=0
Q= *_i32(a,uint32(l0)+uint32(_consts[148]))
if Q==q{i=q
goto e
}
if Q!=12{i=q
goto e
}
r= *_i32(a,uint32(l0)+uint32(_consts[149]))
if r==0{i=q
goto e
}
bp= *_i64(a,uint32(r))
R=r+8
bq=int64(*_u32(a,uint32(R)))
if bp^3630297618529219442|(bq^842085677)==0{goto p
}
br= *_i64(a,uint32(r))
bs=int64(*_u32(a,uint32(R)))
if br^3630297618529219442|(bs^909455917)==0{goto q
}
S=0
r:i=S
e:z=b+12
aE= *_i32(a,uint32(z))
T=8
*_i32(a,uint32(aE))=int32(uint32((i^base.I32_rotr(i,int32(16)))&-16711936)>>(uint(T)%32))^base.I32_rotr(i,T)
aF= *_i32(a,uint32(z))
*_i32(a,uint32(z))=aF+4
*_i64(a,uint32(d)+28)=1
aG= *_i32(a,uint32(b)+12)
U= *_i32(a,uint32(d)+12)
*_i32(a,uint32(d)+16)=aG-U
V=U
s:aH=int32(*_u8(a,uint32(V)))
if aH!=13{goto t
}
W= *_i32(a,uint32(d)+8)
if W==0{goto u
}
aM= *_i32(a,uint32(W)+4)
X=m.T0[aM].(func(*base.Module,int32,int32)int32)(m,d,x)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if X!=0{g=X
goto b
}
aO= *_i32(a,uint32(d)+12)
aP= *_i32(a,uint32(l0)+12)
m.T0[aP].(func(*base.Module,int32,int32))(m,aO,l0)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
Y=0
*_i32(a,uint32(d)+12)=Y
s= *_i32(a,uint32(d)+20)
*_i32(a,uint32(b)+12)=s
o= -42
t= *_i32(a,uint32(d)+24)
if t<=Y{g=o
goto b
}
aR=int32(*_u8(a,uint32(s)))
if aR!=14{g=o
goto b
}
*_i32(a,uint32(b)+12)=s+1
if uint32(t)<5{g=o
goto b
}
Z=s+5
*_i32(a,uint32(b)+12)=Z
if uint32(t)<9{g=o
goto b
}
A= *_i32(a,uint32(Z))
aa=8
f=int32(uint32((A^base.I32_rotr(A,int32(16)))&-16711936)>>(uint(aa)%32))^base.I32_rotr(A,aa)
aS= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=aS+4
B=t-f-9
if B<0{g=o
goto b
}
aT= *_i32(a,uint32(l0)+4)
u=m.T0[aT].(func(*base.Module,int32,int32)int32)(m,f,l0)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if u==0{goto v
}
if f!=0{goto w
}
x:aW= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=aW+f
c= *_i32(a,uint32(l0)+uint32(_consts[149]))
e= *_i32(a,uint32(l0)+uint32(_consts[148]))
aX=Fn38000(m,8774368,c,e)
a=m.M
if aX==0{goto y
}
ab=12
aY=Fn38000(m,8774477,c,e)
a=m.M
if aY==0{j=ab
goto c
}
aZ=Fn38000(m,8774552,c,e)
a=m.M
if aZ==0{j=ab
goto c
}
C=19
a0=Fn38000(m,8774436,c,e)
a=m.M
if a0==0{j=C
goto c
}
a1=Fn38000(m,8774511,c,e)
a=m.M
if a1==0{j=C
goto c
}
a2=Fn38000(m,8774586,c,e)
a=m.M
if a2==0{j=C
goto c
}
a3=Fn38000(m,8774400,c,e)
a=m.M
if a3==0{goto z
}
a4=Fn38000(m,8774433,c,e)
a=m.M
if a4==0{goto A
}
a6=Fn38000(m,8774397,c,e)
a=m.M
if a6!=0{j=e
goto c
}
a7=int32(*(*uint16)(unsafe.Add(a,_consts[150])))
*_u16(a,uint32(c)+24)=uint16(a7)
bx= *(*int64)(unsafe.Add(a,_consts[151]))
*_i64(a,uint32(c)+16)=bx
by= *(*int64)(unsafe.Add(a,_consts[152]))
*_i64(a,uint32(c)+8)=by
bz= *(*int64)(unsafe.Add(a,_consts[153]))
*_i64(a,uint32(c))=bz
j=26
c:v=j
f:ac= -51
a8= *_i32(a,uint32(l0)+uint32(_consts[148]))
if base.B2i32(a8!=f)&base.B2i32(f!=v)!=0{k=ac
goto d
}
a9= *_i32(a,uint32(l0)+uint32(_consts[149]))
D=0
if f==D{H=D
goto h
}
E=u
F=a9
ad=f
B:ae=int32(*_u8(a,uint32(E)))
af=int32(*_u8(a,uint32(F)))
if ae==af{goto C
}
H=ae-af
h:if H!=0{k=ac
goto d
}
ah= -42
if uint32(B)<4{k=ah
goto d
}
ba= *_i32(a,uint32(b)+12)
I= *_i32(a,uint32(ba))
ai=8
J=int32(uint32((I^base.I32_rotr(I,int32(16)))&-16711936)>>(uint(ai)%32))^base.I32_rotr(I,ai)
*_i32(a,uint32(l2))=J
bb= *_i32(a,uint32(b)+12)
aj=4
*_i32(a,uint32(b)+12)=bb+aj
if B-J-aj<0{k=ah
goto d
}
bc= *_i32(a,uint32(l0)+4)
K=m.T0[bc].(func(*base.Module,int32,int32)int32)(m,J,l0)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
*_i32(a,uint32(l1))=K
if K==0{goto D
}
ak= *_i32(a,uint32(l2))
if ak!=0{goto E
}
F:k=0
d:bf= *_i32(a,uint32(l0)+12)
m.T0[bf].(func(*base.Module,int32,int32))(m,u,l0)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
g=k
b:bh= *_i32(a,uint32(d)+12)
bi= *_i32(a,uint32(l0)+12)
m.T0[bi].(func(*base.Module,int32,int32))(m,bh,l0)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
*_i32(a,uint32(d)+12)=0
bk= *_i32(a,uint32(d)+20)
bl= *_i32(a,uint32(l0)+12)
m.T0[bl].(func(*base.Module,int32,int32))(m,bk,l0)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
al=0
*_i32(a,uint32(d)+28)=al
*_i32(a,uint32(d)+20)=al
bn=Fn25714(m,l0,g,8911374)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
w=bn
g:m.G0=b+16
return w
i:base.Wasm_trap_unreachable()
for{}
j:aq= *_i32(a,uint32(x))
V=aq
goto s
a:return 0
k:au=Fn25714(m,l0,-6,8402340)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
w=au
goto g
l:if h!=0{goto G
}
H:aA= *_i32(a,uint32(l))
*_i32(a,uint32(l))=aA+h
goto m
G:base.MemoryCopy(m,N,ax,h)
goto H
n:if l4!=0{goto I
}
J:aD= *_i32(a,uint32(n))
*_i32(a,uint32(n))=aD+l4
goto o
I:base.MemoryCopy(m,P,l3,l4)
goto J
p:i=4
goto e
q:S=2
goto r
t:aI=Fn25714(m,l0,-39,8462902)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
w=aI
goto g
u:aK=Fn25714(m,l0,-39,9039173)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
w=aK
goto g
v:g= -6
goto b
w:aV= *_i32(a,uint32(b)+12)
base.MemoryCopy(m,u,aV,f)
goto x
y:v=7
goto f
z:v=11
goto f
A:a5=int32(*(*uint16)(unsafe.Add(a,_consts[154])))
*_u16(a,uint32(c)+32)=uint16(a5)
bt= *(*int64)(unsafe.Add(a,_consts[155]))
*_i64(a,uint32(c)+24)=bt
bu= *(*int64)(unsafe.Add(a,_consts[156]))
*_i64(a,uint32(c)+16)=bu
bv= *(*int64)(unsafe.Add(a,_consts[157]))
*_i64(a,uint32(c)+8)=bv
bw= *(*int64)(unsafe.Add(a,_consts[158]))
*_i64(a,uint32(c))=bw
v=34
goto f
C:G=1
ag=ad-G
if ag!=0{E=E+G
F=F+G
ad=ag
goto B
}
H=D
goto h
D:k= -6
goto d
E:be= *_i32(a,uint32(b)+12)
base.MemoryCopy(m,K,be,ak)
goto F
}
func Fn25739(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var N,O,P,b,e,Q,R,S,T,u,v,U,w,V,x,y int32
var W,X,Y,Z,z,o,A,B,aa,p,C,i,D,E,ab,ac int32
var ad,f,F,G,j,k,q,r,ae,af,ag,ah,ai,aj,l,c int32
var g,ak,al,am,s,H,I,an,t,J,n,K,L,ao,ap,aq int32
var h,ar,as,at,au,av,aw,d int32
var ax,ay,az,aA,aB,aC,aD,aE,aF,aG int64
_=av
N=m.G0
O=m.G4
if N-O<65536{goto i
}
P=m.G0
b=P-128
m.G0=b
e= -1
j:Q=0
*_u8(a,uint32(b))=uint8(Q)
R=Fn37931(m,b,128,l2)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R==0{d=e
goto b
}
T=int32(*_u8(a,uint32(b)))
if T==0{goto c
}
u=Fn37997(m,b)
a=m.M
if u==0{goto f
}
v=b+u-1
U=int32(*_u8(a,uint32(v)))
if U!=10{goto f
}
w=0
*_u8(a,uint32(v))=uint8(w)
V=int32(*_u8(a,uint32(b)))
if V==w{goto c
}
f:x=Fn37997(m,b)
a=m.M
if x==0{goto c
}
y=b+x-1
W=int32(*_u8(a,uint32(y)))
if W!=13{goto c
}
X=0
*_u8(a,uint32(y))=uint8(X)
c:ax= *_i64(a,uint32(b))
ay= *_i64(a,uint32(b)+8)
az= *_i64(a,uint32(b+16))
aA= *_i64(a,uint32(b+24))
aB=int64(*_u32(a,uint32(b+32)))
if ax^5135583711884815661|(ay^6002811564558667337)|(az^4708031078342871123|(aA^3255356259806758228))|(aB^2960685)!=0{goto j
}
Y=Fn37931(m,b,128,l2)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y==0{d=e
goto b
}
z=0
o=int32(*_u8(a,uint32(b)))
if o==z{f=z
goto d
}
A=Fn37997(m,b)
a=m.M
if A==0{i=o
goto g
}
B=b+A-1
aa=int32(*_u8(a,uint32(B)))
if aa!=10{i=o
goto g
}
p=0
*_u8(a,uint32(B))=uint8(p)
C=int32(*_u8(a,uint32(b)))
if C==p{f=p
goto d
}
i=C
g:D=Fn37997(m,b)
a=m.M
if D==0{goto k
}
E=b+D-1
ab=int32(*_u8(a,uint32(E)))
if ab!=13{f=i
goto d
}
ac=0
*_u8(a,uint32(E))=uint8(ac)
ad=int32(*_u8(a,uint32(b)))
f=ad
d:F=0
G=f
j=F
k=F
l:if G&255!=0{goto m
}
c=j
g=k
n:ak=0
*_u8(a,uint32(b))=uint8(ak)
al=Fn37931(m,b,128,l2)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al==0{d=e
goto b
}
s=int32(*_u8(a,uint32(b)))
if s==0{goto o
}
H=Fn37997(m,b)
a=m.M
if H==0{n=s
goto h
}
I=b+H-1
an=int32(*_u8(a,uint32(I)))
if an!=10{n=s
goto h
}
t=0
*_u8(a,uint32(I))=uint8(t)
J=int32(*_u8(a,uint32(b)))
if J==t{h=t
goto e
}
n=J
h:K=Fn37997(m,b)
a=m.M
if K==0{goto p
}
L=b+K-1
ao=int32(*_u8(a,uint32(L)))
if ao!=13{h=n
goto e
}
ap=0
*_u8(a,uint32(L))=uint8(ap)
aq=int32(*_u8(a,uint32(b)))
h=aq
e:aC= *_i64(a,uint32(b))
aD= *_i64(a,uint32(b)+8)
aE= *_i64(a,uint32(b+16))
aF= *_i64(a,uint32(b+24))
aG=int64(*_u16(a,uint32(b+32)))
if aC^4921947503096311085|(aD^5211600789433241376)|(aE^4995689725513846816|(aF^3255307778453228320))|(aG^45)!=0{G=h
j=c
k=g
goto l
}
if c==0{d=e
goto b
}
ar=Fn25740(m,l0,l1,c,g,l3)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if g!=0{goto q
}
r:at= *_i32(a,uint32(l0)+12)
m.T0[at].(func(*base.Module,int32,int32))(m,c,l0)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
d=ar
b:m.G0=b+128
return d
i:base.Wasm_trap_unreachable()
for{}
a:return 0
k:f=i
goto d
s:av=Fn25714(m,l0,-6,8846300)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
d=e
goto b
m:q=Fn37997(m,b)
a=m.M
r=q+k
if j!=0{goto t
}
ah= *_i32(a,uint32(l0)+4)
ai=m.T0[ah].(func(*base.Module,int32,int32)int32)(m,r,l0)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
l=ai
u:if l==0{goto s
}
if q!=0{goto v
}
w:c=l
g=r
goto n
t:ae= *_i32(a,uint32(l0)+8)
af=m.T0[ae].(func(*base.Module,int32,int32,int32)int32)(m,j,r,l0)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
l=af
goto u
v:base.MemoryCopy(m,l+k,b,q)
goto w
o:h=0
goto e
p:h=n
goto e
q:base.MemoryFill(m,c,int32(0),g)
goto r
}
func Fn25761(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var S,c,z,T,A,B,C,l,n,U,f,V,D,b,E,W int32
var X,Y,Z,aa,o,ab,ac,ad,p,q,ae,af,F,G,g,r int32
var s,ag,ah,t,h,ai,aj,H,ak,u,i,al,am,I,an,ao int32
var J,ap,aq,ar,as,at,au,av,v,aw,ax,ay,az,aA,aB,aC int32
var aD,aE,e,aF,w,K,x,aG,aH,aI,aJ,aK,aL,L,aM,aN int32
var aO,aP,y,N,j,aQ,O,aR,aS,aT,aU,d,aV,P,aW,Q int32
var aX,k int32
var R,aY,aZ int64
_,_=T,V
S=m.G0
c=S-16
m.G0=c
if l0==0{goto g
}
if l5!=0{goto h
}
z=20
i:T=base.B2i32(l5==2)
if l5==2{goto j
}
A=z
k:if l5!=0{goto l
}
B=l4+4
m:C=l2+B
l=C+9
n=C+13
U=m.G0
f=U-16
m.G0=f
*_i64(a,uint32(f)+8)=0
R=1000000000
V=Fn37745(m,0,R,f+8)
a=m.M
aY= *_i64(a,uint32(f)+8)
aZ=base.I64_div_u_s(aY,R)
m.G0=f+16
n:D= *_i32(a,uint32(l0))
b= *_i32(a,uint32(D)+76)
E=0
*_i32(a,uint32(c)+12)=E
*_i32(a,uint32(c)+4)=E
W= *_i32(a,uint32(l0)+248)
switch W{case 0:goto o
default:case 2:goto d
}
p:av= *_i32(a,uint32(l0)+256)
v=Fn25753(m,l0,24646230,av,c+4,c+12,9)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
switch v+38{case 0:goto q
case 1:goto e
default:}
if v!=0{goto r
}
*_i32(a,uint32(l0)+248)=0
e= *_i32(a,uint32(c)+4)
aF=int32(*_u8(a,uint32(e)))
w= *_i32(a,uint32(e+5))
K=8
x=int32(uint32((w^base.I32_rotr(w,int32(16)))&-16711936)>>(uint(K)%32))^base.I32_rotr(w,K)
if aF==101{goto s
}
if x==0{goto t
}
L= *_i32(a,uint32(c)+12)
if uint32(L)<=12{goto u
}
y= *_i32(a,uint32(e+9))
N=8
j=int32(uint32((y^base.I32_rotr(y,int32(16)))&-16711936)>>(uint(N)%32))^base.I32_rotr(y,N)
if uint32(j)<uint32(l4){goto v
}
O= -38
w:aR= *_i32(a,uint32(b)+12)
m.T0[aR].(func(*base.Module,int32,int32))(m,e,b)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
d=O
b:if d!= -37{k=d
goto c
}
e:aV= *_i32(a,uint32(l0))
P= *_i32(a,uint32(aV)+76)
aW= *_i32(a,uint32(P)+96)
if aW==0{goto x
}
Q=Fn25744(m,P,aZ)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if Q==0{goto n
}
k=Q
c:m.G0=c+16
return k
g:k= -39
goto c
h:z=19
goto i
j:A=16
goto k
l:B=0
goto m
d:ao= *_i32(a,uint32(l0)+252)
J=Fn25601(m,D,ao,n)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if J== -37{goto e
}
aq= *_i32(a,uint32(l0)+252)
ar= *_i32(a,uint32(b)+12)
m.T0[ar].(func(*base.Module,int32,int32))(m,aq,b)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
*_i32(a,uint32(l0)+252)=0
if J!=n{goto y
}
*_i32(a,uint32(l0)+248)=3
goto p
o: *_i32(a,uint32(l0)+40)=0
if l5==2{goto f
}
X= *_i32(a,uint32(l0)+8)
if 2<uint32(X){goto f
}
Y=Fn25714(m,b,-31,9267603)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
d=Y
goto b
f:aa= *_i32(a,uint32(b)+4)
o=m.T0[aa].(func(*base.Module,int32,int32)int32)(m,n,b)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(l0)+252)=o
*_i32(a,uint32(c)+8)=o
if o==0{goto z
}
p=8
q=c+p
ae= *_i32(a,uint32(q))
*_i32(a,uint32(ae))=int32(uint32((l^base.I32_rotr(l,int32(16)))&-16711936)>>(uint(p)%32))^base.I32_rotr(l,p)
af= *_i32(a,uint32(q))
*_i32(a,uint32(q))=af+4
F= *_i32(a,uint32(c)+8)
G=1
*_i32(a,uint32(c)+8)=F+G
*_u8(a,uint32(F))=uint8(A)
g= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+256)=g
*_i32(a,uint32(l0)+4)=g+G
r=8
s=c+r
ag= *_i32(a,uint32(s))
*_i32(a,uint32(ag))=int32(uint32((g^base.I32_rotr(g,int32(16)))&-16711936)>>(uint(r)%32))^base.I32_rotr(g,r)
ah= *_i32(a,uint32(s))
*_i32(a,uint32(s))=ah+4
t=8
h=c+t
ai= *_i32(a,uint32(h))
*_i32(a,uint32(ai))=int32(uint32((l2^base.I32_rotr(l2,int32(16)))&-16711936)>>(uint(t)%32))^base.I32_rotr(l2,t)
aj= *_i32(a,uint32(h))
H=aj+4
*_i32(a,uint32(h))=H
if l2!=0{goto A
}
B:if l5==0{goto C
}
D: *_i32(a,uint32(l0)+248)=2
goto d
a:return 0
z:ac=Fn25714(m,b,-6,8514585)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
d=ac
goto b
A:if l2!=0{goto E
}
F:ak= *_i32(a,uint32(h))
*_i32(a,uint32(h))=ak+l2
goto B
E:base.MemoryCopy(m,H,l1,l2)
goto F
C:u=8
i=c+u
al= *_i32(a,uint32(i))
*_i32(a,uint32(al))=int32(uint32((l4^base.I32_rotr(l4,int32(16)))&-16711936)>>(uint(u)%32))^base.I32_rotr(l4,u)
am= *_i32(a,uint32(i))
I=am+4
*_i32(a,uint32(i))=I
if l4!=0{goto G
}
H:goto D
G:if l4!=0{goto I
}
J:an= *_i32(a,uint32(i))
*_i32(a,uint32(i))=an+l4
goto H
I:base.MemoryCopy(m,I,l3,l4)
goto J
y: *_i32(a,uint32(l0)+248)=0
at=Fn25714(m,b,-7,9008221)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
d=at
goto b
q:ax= *_i32(a,uint32(c)+12)
if ax!=0{goto K
}
L:aB=Fn25714(m,b,-31,8468911)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
d=aB
goto b
K:ay= *_i32(a,uint32(c)+4)
az= *_i32(a,uint32(b)+12)
m.T0[az].(func(*base.Module,int32,int32))(m,ay,b)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto L
r: *_i32(a,uint32(l0)+248)=0
aD=Fn25714(m,b,v,8964876)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
d=aD
goto b
M: *_i32(a,uint32(l0)+40)=x
aT=Fn25714(m,b,-31,8650140)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
d=aT
goto b
s:aG= *_i32(a,uint32(b)+12)
m.T0[aG].(func(*base.Module,int32,int32))(m,e,b)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if x!=0{goto M
}
k=0
goto c
t:aI= *_i32(a,uint32(b)+12)
m.T0[aI].(func(*base.Module,int32,int32))(m,e,b)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aK=Fn25714(m,b,-31,8594979)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
d=aK
goto b
u:if L!=0{goto N
}
O:aO=Fn25714(m,b,-31,8468799)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
d=aO
goto b
N:aM= *_i32(a,uint32(b)+12)
m.T0[aM].(func(*base.Module,int32,int32))(m,e,b)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
goto O
v:if j!=0{goto P
}
Q:aQ=0
*_u8(a,uint32(l3+j))=uint8(aQ)
O=j
goto w
P:base.MemoryCopy(m,l3,e+13,j)
goto Q
x:k= -37
goto c
}
func Fn25900(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,b,ae,l,c,n,o,af,ag,p,q,ah,r,ai,s,aj int32
var t,ak,u,al,v,am,w,x,y,z,g,A,an,ao,B,C int32
var d,D,E,ap,aq,F,ar,G,as,H,at,I,au,J,av,K int32
var aw,L,N,O,P,h,Q,ax,ay,R,S,e,az,T,aA,U int32
var aB,V,aC,W,X,i,aD,aE,Y,f,aF,Z,aG,aa,aH,ab int32
var aI,ac,ad,j,aJ,aK int32
k=int32(*_u8(a,uint32(l0)+8))
if k&2==0{goto a
}
b= *_i32(a,uint32(l0))
ae=int32(*_u8(a,uint32(l0)+9))
switch ae-8{case 0:goto b
default:case 8:goto c
}
a:return
c:switch k-2{case 0:goto d
default:goto a
case 4:goto e
}
b:switch k-2{case 0:default:goto a
case 4:goto f
}
if b==0{goto a
}
C=b&3
if 4<=uint32(b){goto g
}
O=l1
h:P=C
h=O
i:Q=h+2
ax=int32(*_u8(a,uint32(Q)))
ay=int32(*_u8(a,uint32(h)))
*_u8(a,uint32(Q))=uint8(ay)
*_u8(a,uint32(h))=uint8(ax)
R=P-1
if R!=0{P=R
h=h+3
goto i
}
goto a
f:if b==0{goto a
}
l=b&3
if 4<=uint32(b){goto j
}
y=l1
k:z=l
g=y
l:A=g+2
an=int32(*_u8(a,uint32(A)))
ao=int32(*_u8(a,uint32(g)))
*_u8(a,uint32(A))=uint8(ao)
*_u8(a,uint32(g))=uint8(an)
B=z-1
if B!=0{z=B
g=g+4
goto l
}
goto a
j:c=l1
n=b& -4
m:o=c+2
af=int32(*_u8(a,uint32(o)))
ag=int32(*_u8(a,uint32(c)))
*_u8(a,uint32(o))=uint8(ag)
*_u8(a,uint32(c))=uint8(af)
p=4
q=c+p
ah=int32(*_u8(a,uint32(q)))
r=c+6
ai=int32(*_u8(a,uint32(r)))
*_u8(a,uint32(q))=uint8(ai)
*_u8(a,uint32(r))=uint8(ah)
s=c+8
aj=int32(*_u8(a,uint32(s)))
t=c+10
ak=int32(*_u8(a,uint32(t)))
*_u8(a,uint32(s))=uint8(ak)
*_u8(a,uint32(t))=uint8(aj)
u=c+12
al=int32(*_u8(a,uint32(u)))
v=c+14
am=int32(*_u8(a,uint32(v)))
*_u8(a,uint32(u))=uint8(am)
*_u8(a,uint32(v))=uint8(al)
w=c+16
x=n-p
if x!=0{c=w
n=x
goto m
}
if l==0{goto a
}
y=w
goto k
g:d=l1
D=b& -4
n:E=d+2
ap=int32(*_u8(a,uint32(E)))
aq=int32(*_u8(a,uint32(d)))
*_u8(a,uint32(E))=uint8(aq)
*_u8(a,uint32(d))=uint8(ap)
F=d+3
ar=int32(*_u8(a,uint32(F)))
G=d+5
as=int32(*_u8(a,uint32(G)))
*_u8(a,uint32(F))=uint8(as)
*_u8(a,uint32(G))=uint8(ar)
H=d+6
at=int32(*_u8(a,uint32(H)))
I=d+8
au=int32(*_u8(a,uint32(I)))
*_u8(a,uint32(H))=uint8(au)
*_u8(a,uint32(I))=uint8(at)
J=d+9
av=int32(*_u8(a,uint32(J)))
K=d+11
aw=int32(*_u8(a,uint32(K)))
*_u8(a,uint32(J))=uint8(aw)
*_u8(a,uint32(K))=uint8(av)
L=d+12
N=D-4
if N!=0{d=L
D=N
goto n
}
if C==0{goto a
}
O=L
goto h
d:if b==0{goto a
}
if b!=1{goto o
}
j=l1
p:aJ=int32(*_u16(a,uint32(j)))
aK=int32(*_u16(a,uint32(j)+4))
*_u16(a,uint32(j))=uint16(aK)
*_u16(a,uint32(j)+4)=uint16(aJ)
goto a
e:if b==0{goto a
}
if b!=1{goto q
}
i=l1
r:aD=int32(*_u16(a,uint32(i)))
aE=int32(*_u16(a,uint32(i)+4))
*_u16(a,uint32(i))=uint16(aE)
*_u16(a,uint32(i)+4)=uint16(aD)
return
q:S=b& -2
e=l1
s:az=int32(*_u16(a,uint32(e)))
T=e+4
aA=int32(*_u16(a,uint32(T)))
*_u16(a,uint32(e))=uint16(aA)
*_u16(a,uint32(T))=uint16(az)
U=e+8
aB=int32(*_u16(a,uint32(U)))
V=e+12
aC=int32(*_u16(a,uint32(V)))
*_u16(a,uint32(U))=uint16(aC)
*_u16(a,uint32(V))=uint16(aB)
W=e+16
X=S-2
if X!=0{S=X
e=W
goto s
}
if b&1==0{goto a
}
i=W
goto r
o:Y=b& -2
f=l1
t:aF=int32(*_u16(a,uint32(f)))
Z=f+4
aG=int32(*_u16(a,uint32(Z)))
*_u16(a,uint32(f))=uint16(aG)
*_u16(a,uint32(Z))=uint16(aF)
aa=f+6
aH=int32(*_u16(a,uint32(aa)))
ab=f+10
aI=int32(*_u16(a,uint32(ab)))
*_u16(a,uint32(aa))=uint16(aI)
*_u16(a,uint32(ab))=uint16(aH)
ac=f+12
ad=Y-2
if ad!=0{Y=ad
f=ac
goto t
}
if b&1==0{goto a
}
j=ac
goto p
}
func Fn29277(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var b,c,d,l,e,n,K,B,L,N,O,P,C,Q,R,S int32
var g,aJ,aK,D,aL,E,aM,aN,aO,aP,f,aQ,h,aR,aS,aT int32
var aU,aV,T,o,aW,aX,p,aY,U,V,W,X,Y,Z,aa,ab int32
var ac,ad,ae,af,ag,ah,ai,i,aZ,aj,q,a0,ak,r,s,a1 int32
var al,am,a2,an,ao,ap,aq,ar,j,t,u,F,v,k,w,x int32
var a3,a4,as,a5,a6,a7,at,a8,au,av,aw,a9,ax,ba,bb,ay int32
var az,G,y,bc,bd,be,bf,bg,bh,aA,bi,aB,aC,aD,bj,aE int32
var bk,bl,bm,H,z,bn,bo,bp,bq,br,I,A,J,bs,bt,aF int32
var aG,aH,bu,aI,bv,bw,bx int32
b=m.G0
c=b+ -64
m.G0=c
d= *_i32(a,uint32(l1)+8)
l= *_i32(a,uint32(d)+16)
e= *_i32(a,uint32(l1)+12)
n=l1+48
K= *_i32(a,uint32(n))
B=int32(*_i16(a,uint32(l0)+2))
L= *_i32(a,uint32(n)+4)
if B<L{goto g
}
N=L
h:if B<K{goto i
}
O=N
j: *_u16(a,uint32(l0)+2)=uint16(O)
P= *_i32(a,uint32(n)+8)
C=int32(*_i16(a,uint32(l0)))
Q= *_i32(a,uint32(n)+12)
if C<Q{goto k
}
R=Q
l:if C<P{goto m
}
S=R
n: *_u16(a,uint32(l0))=uint16(S)
g= *_i32(a,uint32(l0))
*_i32(a,uint32(l4))=g
aJ= *_i32(a,uint32(e))
aK= *_i32(a,uint32(e)+16)
D=g>>16
aL= *_i32(a,uint32(d))
E=base.I32_extend16_s(g)
aM= *_i32(a,uint32(d)+16)
aN= *_i32(a,uint32(l1)+132)
aO=m.T0[aN].(func(*base.Module,int32,int32,int32,int32)int32)(m,aJ,aK,D+(aL+E*aM),l)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
f=l1+100
aQ=m.G0
h=aQ-16
m.G0=h
aR= *_i32(a,uint32(f)+28)
aS= *_i32(a,uint32(f)+12)
aT=int32(*_u8(a,uint32(f)+8))
aU=int32(*_u16(a,uint32(l0)))
aV=int32(*_u16(a,uint32(f)+4))
T=3
o=(aU-aV)<<(uint(T)%32)
*_u16(a,uint32(h)+12)=uint16(o)
aW=int32(*_u16(a,uint32(l0)+2))
aX=int32(*_u16(a,uint32(f)+6))
p=(aW-aX)<<(uint(T)%32)
*_u16(a,uint32(h)+14)=uint16(p)
switch aT{case 0:goto o
case 1:goto p
case 2:goto q
case 3:goto r
default:i=0
}
b:m.G0=h+16
*_i32(a,uint32(c)+60)=aO+i
aZ= *_i32(a,uint32(l1)+52)
aj=aZ-D
if l2<aj{goto s
}
q=aj
t:a0= *_i32(a,uint32(l1)+48)
ak=a0-D
r=0-l2
if r<ak{goto u
}
s=r
v:a1= *_i32(a,uint32(l1)+60)
al=a1-E
if l2<al{goto w
}
am=al
x:a2= *_i32(a,uint32(l1)+56)
an=a2-E
if r<an{goto y
}
ao=r
z:ap=16
aq=int32(uint32(g)>>(uint(ap)%32))
ar=s+aq
if l3<=1{goto A
}
j=l3
B:t=ao
C:if t<=am{goto D
}
bx= *_i32(a,uint32(c)+60)
m.G0=c- -64
return bx
g:N=B
goto h
i:O=K
goto j
k:R=C
goto l
m:S=P
goto n
a:return 0
r:ae=base.I32_extend16_s(p)
af=31
ag=ae>>(uint(af)%32)
ah=base.I32_extend16_s(o)
ai=ah>>(uint(af)%32)
i=ae^ag-ag+(ah^ai-ai)
goto b
q:Z=base.I32_extend16_s(p)
aa=31
ab=Z>>(uint(aa)%32)
ac=base.I32_extend16_s(o)
ad=ac>>(uint(aa)%32)
i=int32(uint32((Z^ab-ab+(ac^ad-ad))*15)>>3)
goto b
p:U=base.I32_extend16_s(p)
V=31
W=U>>(uint(V)%32)
X=base.I32_extend16_s(o)
Y=X>>(uint(V)%32)
i=(U^W-W+(X^Y-Y))<<2
goto b
o:aY=Fn29264(m,h+12,aS,l1+116)
a=m.M
i=int32(uint32(aY*aR+256)>>9)
goto b
s:q=l2
goto t
u:s=ak
goto v
w:am=l2
goto x
y:ao=an
goto z
A:j=4
goto B
D:u=g+t
F=base.I32_extend16_s(u)
v=ar
k=s
w=ar<<(uint(ap)%32)
x=q-s
E:if k<=q{goto F
}
t=l3+t
goto C
c:v=v+j
k=k+j
w=w+j<<16
x=x-j
goto E
F:if base.B2i32(l3<2)==0{goto G
}
if q<k+3{goto H
}
bm= *_i32(a,uint32(d)+16)
H=w
z=0
I:if base.B2i32(z==16)==0{goto J
}
bo= *_i32(a,uint32(e))
bp= *_i32(a,uint32(e)+16)
bq= *_i32(a,uint32(l1)+136)
m.T0[bq].(func(*base.Module,int32,int32,int32,int32,int32))(m,bo,bp,b+-48,l,b+-32)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
I=b+ -32
A=0
K:if A==4{goto c
}
J= *_i32(a,uint32(I))
bs= *_i32(a,uint32(c)+60)
if uint32(J)<uint32(bs){goto L
}
M:I=I+4
A=A+1
goto K
G: *_u16(a,uint32(c)+32)=uint16(u)
a3= *_i32(a,uint32(d)+16)
a4= *_i32(a,uint32(d))
as=k+aq
*_u16(a,uint32(c)+34)=uint16(as)
a5= *_i32(a,uint32(e))
a6= *_i32(a,uint32(e)+16)
a7= *_i32(a,uint32(l1)+132)
at=m.T0[a7].(func(*base.Module,int32,int32,int32,int32)int32)(m,a5,a6,base.I32_extend16_s(as)+(a4+a3*F),l)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
au=b+ -32
av=b+ -4
aw= *_i32(a,uint32(av))
if uint32(aw)<=uint32(at){goto d
}
a9=Fn29270(m,au,f)
a=m.M
ax=a9+at
if uint32(aw)<=uint32(ax){goto d
}
*_i32(a,uint32(av))=ax
if l5!=0{goto N
}
O:bb= *_i32(a,uint32(au))
*_i32(a,uint32(l4))=bb
d:goto c
N:ba= *_i32(a,uint32(l4))
*_i32(a,uint32(l5))=ba
goto O
H:ay=0
if ay<x{goto P
}
az=ay
Q:G=w
y=0
R:if y==az{goto c
}
*_u16(a,uint32(c)+32)=uint16(u)
bc=y+v
*_u16(a,uint32(c)+34)=uint16(bc)
bd= *_i32(a,uint32(e))
be= *_i32(a,uint32(e)+16)
bf= *_i32(a,uint32(d))
bg= *_i32(a,uint32(d)+16)
bh= *_i32(a,uint32(l1)+132)
aA=m.T0[bh].(func(*base.Module,int32,int32,int32,int32)int32)(m,bd,be,bf+bg*F+G>>16,l)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
aB=b+ -32
aC=b+ -4
aD= *_i32(a,uint32(aC))
if uint32(aD)<=uint32(aA){goto e
}
bj=Fn29270(m,aB,f)
a=m.M
aE=bj+aA
if uint32(aD)<=uint32(aE){goto e
}
*_i32(a,uint32(aC))=aE
if l5!=0{goto S
}
T:bl= *_i32(a,uint32(aB))
*_i32(a,uint32(l4))=bl
e:G=G+65536
y=y+1
goto R
P:az=x
goto Q
S:bk= *_i32(a,uint32(l4))
*_i32(a,uint32(l5))=bk
goto T
J:bn= *_i32(a,uint32(d))
*_i32(a,uint32(b+-48+z))=bn+bm*F+H>>16
H=H+65536
z=z+4
goto I
L: *_u16(a,uint32(c)+12)=uint16(u)
bt=A+v
*_u16(a,uint32(c)+14)=uint16(bt)
aF=b+ -52
aG=b+ -4
aH= *_i32(a,uint32(aG))
if uint32(aH)<=uint32(J){goto f
}
bu=Fn29270(m,aF,f)
a=m.M
aI=bu+J
if uint32(aH)<=uint32(aI){goto f
}
*_i32(a,uint32(aG))=aI
if l5!=0{goto U
}
V:bw= *_i32(a,uint32(aF))
*_i32(a,uint32(l4))=bw
f:goto M
U:bv= *_i32(a,uint32(l4))
*_i32(a,uint32(l5))=bv
goto V
}
func Fn30384(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var H,az,aA,aB,I,o,J,p,h,q,i,K,aC,r,c,s int32
var L,N,O,P,Q,b,R,t,S,u,T,e,f,U,V,g int32
var v,w,W,X,Y,x,j,aD,Z,y,aE,aa,ab,aF,aG,aH int32
var ac,aI,ad,d,z,k,A,ae,B,af,C,ag,ah,ai,aj,aJ int32
var aK,aL,D,aM,E,ak,al,aN,F,l,n,am,an,ao,G,aO int32
var ap,aP,aq,ar,aQ,aR,aS,as,at,au,aT,av,aw,aU,ax,ay int32
H=0
az= *_i32(a,uint32(l1)+28)
aA= *_i32(a,uint32(l0)+332)
aB= *_i32(a,uint32(aA)+20)
if aB!=0{I=H
}else{I=3
}
o=az<<(uint(I)%32)
J= *_i32(a,uint32(l0)+236)
if J< -1{}else{p= *_i32(a,uint32(l0)+28)
h=o-p
if h<=0{}else{q=h&7
i=H
for{K=2
aC= *_i32(a,uint32(l2-4+i<<(uint(K)%32)))
r=aC+p<<1
c=int32(*_u16(a,uint32(r-K)))
if q!=0{s=r
L=q
for{*_u16(a,uint32(s))=uint16(c)
N=s+2
O=L-1
if O!=0{s=N
L=O
continue
}
break
break
}
P=N
Q=h-q
}else{P=r
Q=h
}
if base.B2i32(4294967288<uint32(p-o))==0{b=P
R=Q+8
for{*_u16(a,uint32(b))=uint16(c)
*_u16(a,uint32(b+14))=uint16(c)
*_u16(a,uint32(b+12))=uint16(c)
*_u16(a,uint32(b+10))=uint16(c)
t=8
*_u16(a,uint32(b+t))=uint16(c)
*_u16(a,uint32(b+6))=uint16(c)
*_u16(a,uint32(b+4))=uint16(c)
*_u16(a,uint32(b+2))=uint16(c)
S=R-t
if t<S{b=b+16
R=S
continue
}
break
break
}
}else{}
if i!=J+1{i=i+1
continue
}
break
break
}
}
}
u= *_i32(a,uint32(l1)+12)
if u<=0{}else{T= *_i32(a,uint32(l0)+192)
e=T<<6
f=65536-T<<9
U= *_i32(a,uint32(l2))
V=o-2
if V!=0{g=U
v=0
for{w=2
W=v<<(uint(w)%32)
X= *_i32(a,uint32(l3+W))
Y=int32(*_i16(a,uint32(g)))
x=v+1
j= *_i32(a,uint32(l2+x<<(uint(w)%32)))
aD=int32(*_i16(a,uint32(j)))
Z=4
y= *_i32(a,uint32(l2+W-Z))
aE=int32(*_i16(a,uint32(y)))
aa=aD+aE
ab=aa+Y
aF=int32(*_i16(a,uint32(g)+2))
aG=int32(*_i16(a,uint32(j)+2))
aH=int32(*_i16(a,uint32(y)+2))
ac=aF+(aG+aH)
aI=int32(uint32(f*Y+(ab+aa+ac)*e+32768)>>16)
*_u16(a,uint32(X))=uint16(aI)
ad=X+w
z=0
A=ac
B=V
C=ab
d=z
k=A
ae=B
af=C
for{ag=d+g
ah=2
ai=int32(*_i16(a,uint32(ag+ah)))
aj=4
aJ=int32(*_i16(a,uint32(ag+aj)))
aK=int32(*_i16(a,uint32(d+j+aj)))
aL=int32(*_i16(a,uint32(y+Z+d)))
D=aJ+(aK+aL)
aM=int32(uint32(f*ai+(af+k-ai+D)*e+32768)>>16)
*_u16(a,uint32(ad+d))=uint16(aM)
E=d+ah
ak=ae-1
if ak!=0{z=E
A=D
B=ak
C=k
d=z
k=A
ae=B
af=C
continue
}
break
break
}
al=int32(*_i16(a,uint32(E+g+2)))
aN=int32(uint32(f*al+(D<<1+k-al)*e+32768)>>16)
*_u16(a,uint32(ad+E))=uint16(aN)
if x!=u{g=j
v=x
continue
}
break
break
}
}else{F=l3
l=l2+4
n=U
am=u
for{an= *_i32(a,uint32(F))
ao=int32(*_i16(a,uint32(n)))
G= *_i32(a,uint32(l))
aO=int32(*_i16(a,uint32(G)))
ap= *_i32(a,uint32(l-8))
aP=int32(*_i16(a,uint32(ap)))
aq=aO+aP
ar=aq+ao
aQ=int32(*_i16(a,uint32(n)+2))
aR=int32(*_i16(a,uint32(G)+2))
aS=int32(*_i16(a,uint32(ap)+2))
as=aQ+(aR+aS)
at=32768
au=16
aT=int32(uint32(f*ao+(ar+aq+as)*e+at)>>(uint(au)%32))
*_u16(a,uint32(an))=uint16(aT)
av=int32(*_i16(a,uint32(n)+2))
aw=1
aU=int32(uint32(f*av+(as<<(uint(aw)%32)+ar-av)*e+at)>>(uint(au)%32))
*_u16(a,uint32(an)+2)=uint16(aU)
ax=4
ay=am-aw
if ay!=0{F=F+ax
l=l+ax
n=G
am=ay
continue
}
break
break
}
}
}
return
}
func Fn30390(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var H,az,aA,aB,I,o,J,p,h,q,i,K,aC,r,c,s int32
var L,N,O,P,Q,b,R,t,S,u,T,e,f,U,V,g int32
var v,w,W,X,Y,x,j,aD,Z,y,aE,aa,ab,aF,aG,aH int32
var ac,aI,ad,d,z,k,A,ae,B,af,C,ag,ah,ai,aj,aJ int32
var aK,aL,D,aM,E,ak,al,aN,F,l,n,am,an,ao,G,aO int32
var ap,aP,aq,ar,aQ,aR,aS,as,at,au,aT,av,aw,aU,ax,ay int32
H=0
az= *_i32(a,uint32(l1)+28)
aA= *_i32(a,uint32(l0)+332)
aB= *_i32(a,uint32(aA)+20)
if aB!=0{I=H
}else{I=3
}
o=az<<(uint(I)%32)
J= *_i32(a,uint32(l0)+236)
if J< -1{}else{p= *_i32(a,uint32(l0)+28)
h=o-p
if h<=0{}else{q=h&7
i=H
for{K=2
aC= *_i32(a,uint32(l2-4+i<<(uint(K)%32)))
r=aC+p<<1
c=int32(*_u16(a,uint32(r-K)))
if q!=0{s=r
L=q
for{*_u16(a,uint32(s))=uint16(c)
N=s+2
O=L-1
if O!=0{s=N
L=O
continue
}
break
break
}
P=N
Q=h-q
}else{P=r
Q=h
}
if base.B2i32(4294967288<uint32(p-o))==0{b=P
R=Q+8
for{*_u16(a,uint32(b))=uint16(c)
*_u16(a,uint32(b+14))=uint16(c)
*_u16(a,uint32(b+12))=uint16(c)
*_u16(a,uint32(b+10))=uint16(c)
t=8
*_u16(a,uint32(b+t))=uint16(c)
*_u16(a,uint32(b+6))=uint16(c)
*_u16(a,uint32(b+4))=uint16(c)
*_u16(a,uint32(b+2))=uint16(c)
S=R-t
if t<S{b=b+16
R=S
continue
}
break
break
}
}else{}
if i!=J+1{i=i+1
continue
}
break
break
}
}
}
u= *_i32(a,uint32(l1)+12)
if u<=0{}else{T= *_i32(a,uint32(l0)+192)
e=T<<6
f=65536-T<<9
U= *_i32(a,uint32(l2))
V=o-2
if V!=0{g=U
v=0
for{w=2
W=v<<(uint(w)%32)
X= *_i32(a,uint32(l3+W))
Y=int32(*_u16(a,uint32(g)))
x=v+1
j= *_i32(a,uint32(l2+x<<(uint(w)%32)))
aD=int32(*_u16(a,uint32(j)))
Z=4
y= *_i32(a,uint32(l2+W-Z))
aE=int32(*_u16(a,uint32(y)))
aa=aD+aE
ab=aa+Y
aF=int32(*_u16(a,uint32(g)+2))
aG=int32(*_u16(a,uint32(j)+2))
aH=int32(*_u16(a,uint32(y)+2))
ac=aF+(aG+aH)
aI=int32(uint32(f*Y+(ab+aa+ac)*e+32768)>>16)
*_u16(a,uint32(X))=uint16(aI)
ad=X+w
z=0
A=ac
B=V
C=ab
d=z
k=A
ae=B
af=C
for{ag=d+g
ah=2
ai=int32(*_u16(a,uint32(ag+ah)))
aj=4
aJ=int32(*_u16(a,uint32(ag+aj)))
aK=int32(*_u16(a,uint32(d+j+aj)))
aL=int32(*_u16(a,uint32(y+Z+d)))
D=aJ+(aK+aL)
aM=int32(uint32(f*ai+(af+k-ai+D)*e+32768)>>16)
*_u16(a,uint32(ad+d))=uint16(aM)
E=d+ah
ak=ae-1
if ak!=0{z=E
A=D
B=ak
C=k
d=z
k=A
ae=B
af=C
continue
}
break
break
}
al=int32(*_u16(a,uint32(E+g+2)))
aN=int32(uint32(f*al+(D<<1+k-al)*e+32768)>>16)
*_u16(a,uint32(ad+E))=uint16(aN)
if x!=u{g=j
v=x
continue
}
break
break
}
}else{F=l3
l=l2+4
n=U
am=u
for{an= *_i32(a,uint32(F))
ao=int32(*_u16(a,uint32(n)))
G= *_i32(a,uint32(l))
aO=int32(*_u16(a,uint32(G)))
ap= *_i32(a,uint32(l-8))
aP=int32(*_u16(a,uint32(ap)))
aq=aO+aP
ar=aq+ao
aQ=int32(*_u16(a,uint32(n)+2))
aR=int32(*_u16(a,uint32(G)+2))
aS=int32(*_u16(a,uint32(ap)+2))
as=aQ+(aR+aS)
at=32768
au=16
aT=int32(uint32(f*ao+(ar+aq+as)*e+at)>>(uint(au)%32))
*_u16(a,uint32(an))=uint16(aT)
av=int32(*_u16(a,uint32(n)+2))
aw=1
aU=int32(uint32(f*av+(as<<(uint(aw)%32)+ar-av)*e+at)>>(uint(au)%32))
*_u16(a,uint32(an)+2)=uint16(aU)
ax=4
ay=am-aw
if ay!=0{F=F+ax
l=l+ax
n=G
am=ay
continue
}
break
break
}
}
}
return
}
func Fn30422(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var b,f,g,h,i,j,au,av,aw,ax,ay,az,u,v,w,k int32
var x,y,z,A,B,l,C,aA,D,U,aB,aC,V,aD,E,e int32
var aE,W,aF,aG,aH,aI,aJ,F,G,H,I,n,X,o,p,q int32
var J,r,Y,K,aK,c,Z,aL,aM,aa,aN,s,ab,L,d,aO int32
var t,ac,aP,aQ,N,ad,aR,aS,O,P,aT,ae,aU,aV,aW,aX int32
var af,aY,aZ,a0,a1,ag,ah,ai,aj,ak,al,am,an,ao,ap,Q int32
var a2,aq,ar,a3,a4,as,a5,R,S,a6,at,a7,a8,a9,ba,bb int32
var T int32
if 0<l4{b= *_i32(a,uint32(l0)+324)
f= *_i32(a,uint32(l0)+456)
g= *_i32(a,uint32(f)+32)
h= *_i32(a,uint32(f)+28)
i= *_i32(a,uint32(f)+24)
j= *_i32(a,uint32(f)+20)
au= *_i32(a,uint32(l0)+140)
av= *_i32(a,uint32(au&3<<2)+uint32(_consts[159]))
aw= *_i32(a,uint32(l1)+8)
ax= *_i32(a,uint32(l1)+4)
ay= *_i32(a,uint32(l1))
az= *_i32(a,uint32(l0)+112)
u=l2
v=l3
w=l4
k=av
x=az
for{y=u<<2
z= *_i32(a,uint32(aw+y))
A= *_i32(a,uint32(y+ax))
B= *_i32(a,uint32(y+ay))
l= *_i32(a,uint32(v))
if l&3!=0{C=int32(*_u8(a,uint32(B)))
aA=int32(*_u8(a,uint32(z)))
D=2
U=aA<<(uint(D)%32)
aB= *_i32(a,uint32(h+U))
aC=int32(*_u8(a,uint32(A)))
V=aC<<(uint(D)%32)
aD= *_i32(a,uint32(g+V))
E=k&255
e=1
aE=int32(*_u8(a,uint32(C+(b+(aB+aD)>>16)+int32(uint32(E)>>(uint(e)%32)))))
W=3
aF= *_i32(a,uint32(j+U))
aG=int32(*_u8(a,uint32(b+aF+C+E)))
aH= *_i32(a,uint32(V+i))
aI=int32(*_u8(a,uint32(b+aH+C+E)))
aJ=aE<<(uint(W)%32)&2016|aG<<8&63488|int32(uint32(aI)>>(uint(W)%32))
*_u16(a,uint32(l))=uint16(aJ)
F=z+e
G=A+e
H=B+e
I=l+D
n=x-e
}else{F=z
G=A
H=B
I=l
n=x
}
X=int32(uint32(n)>>1)
if X!=0{o=F
p=G
q=H
J=I
r=k
Y=X
for{K=int32(*_u8(a,uint32(q)))
aK=int32(*_u8(a,uint32(o)))
c=2
Z=aK<<(uint(c)%32)
aL= *_i32(a,uint32(h+Z))
aM=int32(*_u8(a,uint32(p)))
aa=aM<<(uint(c)%32)
aN= *_i32(a,uint32(g+aa))
s=16
ab=255
L=r&ab
d=1
aO=int32(*_u8(a,uint32(K+(b+(aL+aN)>>(uint(s)%32))+int32(uint32(L)>>(uint(d)%32)))))
t=3
ac=2016
aP= *_i32(a,uint32(Z+j))
aQ=int32(*_u8(a,uint32(b+aP+K+L)))
N=8
ad=63488
aR= *_i32(a,uint32(i+aa))
aS=int32(*_u8(a,uint32(b+aR+K+L)))
O=int32(uint32(r)>>(uint(N)%32))&ab
P=int32(*_u8(a,uint32(q+d)))
aT=int32(*_u8(a,uint32(o+d)))
ae=aT<<(uint(c)%32)
aU= *_i32(a,uint32(j+ae))
aV=int32(*_u8(a,uint32(O+(P+(b+aU)))))
aW= *_i32(a,uint32(ae+h))
aX=int32(*_u8(a,uint32(p+d)))
af=aX<<(uint(c)%32)
aY= *_i32(a,uint32(g+af))
aZ=int32(*_u8(a,uint32(b+(aW+aY)>>(uint(s)%32)+P+int32(uint32(O)>>(uint(d)%32)))))
a0= *_i32(a,uint32(af+i))
a1=int32(*_u8(a,uint32(b+a0+P+O)))
*_i32(a,uint32(J))=aO<<(uint(t)%32)&ac|aQ<<(uint(N)%32)&ad|int32(uint32(aS)>>(uint(t)%32))|(aV<<(uint(N)%32)&ad|aZ<<(uint(t)%32)&ac|int32(uint32(a1)>>(uint(t)%32)))<<(uint(s)%32)
ag=o+c
ah=p+c
ai=q+c
aj=J+4
ak=base.I32_rotl(r,s)
al=Y-d
if al!=0{o=ag
p=ah
q=ai
J=aj
r=ak
Y=al
continue
}
break
break
}
am=ag
an=ah
ao=ai
ap=aj
Q=ak
}else{am=F
an=G
ao=H
ap=I
Q=k
}
if n&1!=0{a2=int32(*_u8(a,uint32(am)))
aq=2
ar=a2<<(uint(aq)%32)
a3= *_i32(a,uint32(h+ar))
a4=int32(*_u8(a,uint32(an)))
as=a4<<(uint(aq)%32)
a5= *_i32(a,uint32(g+as))
R=int32(*_u8(a,uint32(ao)))
S=Q&255
a6=int32(*_u8(a,uint32(b+(a3+a5)>>16+R+int32(uint32(S)>>1))))
at=3
a7= *_i32(a,uint32(ar+j))
a8=int32(*_u8(a,uint32(b+a7+R+S)))
a9= *_i32(a,uint32(as+i))
ba=int32(*_u8(a,uint32(b+a9+R+S)))
bb=a6<<(uint(at)%32)&2016|a8<<8&63488|int32(uint32(ba)>>(uint(at)%32))
*_u16(a,uint32(ap))=uint16(bb)
}else{}
T=1
if uint32(T)<uint32(w){u=u+T
v=v+4
w=w-T
k=Q
x=n
continue
}
break
break
}
}else{}
return
}
func Fn30872(m*base.Module,l0 int32)int32{a:=m.M
var C,w,k,ah,ai,aj,d,D,x,y,E,ak,l,z,al,f int32
var F,j,A,G,g,am,an,H,ao,ap,aq,b,I,J,ar,K int32
var n,L,B,N,O,o,P,as,at,au,av,Q,aw,ax,ay,az int32
var p,c,R,S,T,U,V,W,q,X,Y,Z,aa,ab,ac,e int32
var r,ad,ae,af,h,s,t,u,v,ag,aA,aB,i int32
C=0
w= *_i32(a,uint32(l0)+12)
k= *_i32(a,uint32(l0)+180)
ah= *_i32(a,uint32(l0)+176)
ai= *_i32(a,uint32(l0))
aj= *_i32(a,uint32(ai)+16)
d=ah
D=C
x=C
f:y=D+1
E=Fn30734(m,w,y)
a=m.M
ak=m.ExcPending
if ak!=0{goto g
}
if E!=0{i=E
goto a
}
l=21
z=d+4
if uint32(k)<uint32(z){i=l
goto a
}
al= *_i32(a,uint32(w)+88)
f=al+x
F=8
j=f+F
*_i64(a,uint32(j))=0
A=int32(*_u8(a,uint32(d)+1))
G=int32(*_u8(a,uint32(d)))
g=A|G<<(uint(F)%32)
*_u16(a,uint32(f+4))=uint16(g)
am= *_i32(a,uint32(l0))
an=int32(*_u8(a,uint32(am)+304))
if an==0{goto d
}
if G&32==0{goto d
}
H=d+5
if uint32(k)<uint32(H){i=l
goto a
}
ao=int32(*_u8(a,uint32(d)+3))
ap=int32(*_u8(a,uint32(d)+2))
b=H
I=z
J=ao<<8|ap<<16
h:ar=int32(*_u8(a,uint32(I)))
K=J|ar
*_i32(a,uint32(f))=K
if aj<=K{i=l
goto a
}
if A&1!=0{goto i
}
n=2
j:L=g&8
if L!=0{B=n+2
goto e
}
if g&64!=0{B=n+4
goto e
}
B=int32(uint32(g)>>4)&8|n
e:if uint32(k)<uint32(B+b){i=l
goto a
}
N=g&1
if g&2!=0{goto k
}
if N!=0{goto l
}
ay=int32(*_u8(a,uint32(b)))
*_i32(a,uint32(j))=ay
az=int32(*_u8(a,uint32(b)+1))
p=az
c=b+2
b: *_i32(a,uint32(f+12))=p
if L!=0{goto m
}
if g&64!=0{goto n
}
if g&128==0{goto o
}
ac=int32(*_u16(a,uint32(c)+6))
e=8
r=2
ad=int32(*_u16(a,uint32(c)+4))
ae=int32(*_u16(a,uint32(c)+2))
af=int32(*_u16(a,uint32(c)))
h=c+e
s=base.I32_extend16_s(ad<<(uint(e)%32)|int32(uint32(ad)>>(uint(e)%32)))<<(uint(r)%32)
t=base.I32_extend16_s(af<<(uint(e)%32)|int32(uint32(af)>>(uint(e)%32)))<<(uint(r)%32)
u=base.I32_extend16_s(ac<<(uint(e)%32)|int32(uint32(ac)>>(uint(e)%32)))<<(uint(r)%32)
v=base.I32_extend16_s(ae<<(uint(e)%32)|int32(uint32(ae)>>(uint(e)%32)))<<(uint(r)%32)
c: *_i32(a,uint32(f+28))=u
*_i32(a,uint32(f+24))=v
*_i32(a,uint32(f+20))=s
*_i32(a,uint32(f+16))=t
ag=32
if A&ag!=0{d=h
D=y
x=x+ag
goto f
}
*_i32(a,uint32(w)+84)=y
aA= *_i32(a,uint32(l0)+24)
aB= *_i32(a,uint32(aA)+8)
*_i32(a,uint32(l0)+176)=h
*_i32(a,uint32(l0)+144)=h+aB-k
i=0
a:return i
g:return 0
d:aq=int32(*_u8(a,uint32(d)+2))
b=z
I=d+3
J=aq<<8
goto h
i:n=4
goto j
k:if N==0{as=int32(*_i8(a,uint32(b)))
*_i32(a,uint32(j))=as
at=int32(*_i8(a,uint32(b)+1))
p=at
c=b+2
goto b
}
O=int32(*_u16(a,uint32(b)))
o=8
*_i32(a,uint32(j))=base.I32_extend16_s(O<<(uint(o)%32)|int32(uint32(O)>>(uint(o)%32)))
P=int32(*_u16(a,uint32(b)+2))
p=base.I32_extend16_s(P<<(uint(o)%32)|int32(uint32(P)>>(uint(o)%32)))
c=b+4
goto b
l:au=int32(*_u8(a,uint32(b)+1))
av=int32(*_u8(a,uint32(b)))
Q=8
*_i32(a,uint32(j))=au|av<<(uint(Q)%32)
aw=int32(*_u8(a,uint32(b)+3))
ax=int32(*_u8(a,uint32(b)+2))
p=aw|ax<<(uint(Q)%32)
c=b+4
goto b
m:R=int32(*_u16(a,uint32(c)))
S=2
T=0
U=8
V=base.I32_extend16_s(R<<(uint(U)%32)|int32(uint32(R)>>(uint(U)%32)))<<(uint(S)%32)
h=c+S
s=T
t=V
u=V
v=T
goto c
n:W=int32(*_u16(a,uint32(c)+2))
q=8
X=2
Y=int32(*_u16(a,uint32(c)))
Z=0
h=c+4
s=Z
t=base.I32_extend16_s(Y<<(uint(q)%32)|int32(uint32(Y)>>(uint(q)%32)))<<(uint(X)%32)
u=base.I32_extend16_s(W<<(uint(q)%32)|int32(uint32(W)>>(uint(q)%32)))<<(uint(X)%32)
v=Z
goto c
o:aa=0
ab=65536
h=c
s=aa
t=ab
u=ab
v=aa
goto c
}
func Fn31280(m*base.Module,l0 int32){a:=m.M
var g,B,C,D,b,c,h,E,i,F,j,G,H,I,k,J int32
var K,l,L,N,n,O,P,Q,R,S,T,U,V,W,o,p int32
var q,r,s,e,t,X,d,Y,Z,aa,u,ab,ac,ad,f,v int32
var ae,af,ag,ah,ai,aj,ak,al,am,an,ao,w,ap,aq,x,ar int32
var as,at,au,av,aw,ax,ay,az,aA,y,aB,aC,aD,aE,aF,aG int32
var aH,aI,aJ,aK,aL,aM,aN,aO,z,aP int32
var A int64
g=0
B=m.G0
C=m.G4
if B-C<65536{goto d
}
D=m.G0
m.G0=D-32
if l0!=0{goto e
}
f:aP=m.G0
m.G0=aP+32
return
d:base.Wasm_trap_unreachable()
for{}
e:b= *_i32(a,uint32(l0)+100)
c= *_i32(a,uint32(l0)+580)
if c==0{goto b
}
h= *_i32(a,uint32(c)+84)
if h!=0{goto g
}
h:i= *_i32(a,uint32(c)+108)
if i!=0{goto i
}
j:j= *_i32(a,uint32(c)+128)
if j!=0{goto k
}
l:k= *_i32(a,uint32(l0)+604)
if k!=0{goto m
}
n:l= *_i32(a,uint32(c)+184)
if l==0{goto b
}
m.T0[l].(func(*base.Module,int32))(m,l0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
b:N=int32(*_u8(a,uint32(l0)+904))
if N!=0{goto o
}
p:R= *_i32(a,uint32(l0)+104)
Fn30820(m,R,l0+864)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
A=0
*_i64(a,uint32(l0)+876)=A
*_i64(a,uint32(l0)+868)=A
T= *_i32(a,uint32(l0)+144)
Fn30730(m,b,T)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i64(a,uint32(l0)+140)=0
V= *_i32(a,uint32(l0)+156)
Fn30730(m,b,V)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
o=0
*_u16(a,uint32(l0)+152)=uint16(o)
*_i32(a,uint32(l0)+156)=o
p= *_i32(a,uint32(l0)+100)
q= *_i32(a,uint32(l0)+104)
r= *_i32(a,uint32(l0)+544)
if r!=0{goto q
}
r:ae= *_i32(a,uint32(l0)+540)
Fn30730(m,p,ae)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i64(a,uint32(l0)+540)=0
ag= *_i32(a,uint32(l0)+548)
Fn30730(m,p,ag)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i64(a,uint32(l0)+548)=0
Fn30820(m,q,l0+524)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
*_i32(a,uint32(l0)+528)=0
Fn30820(m,q,l0+532)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i64(a,uint32(l0)+808)=0
*_i32(a,uint32(l0)+536)=0
ak=int32(*_u8(a,uint32(l0)+305))
if ak!=0{goto s
}
t:ap= *_i32(a,uint32(l0)+616)
Fn30730(m,b,ap)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
x=0
*_u16(a,uint32(l0)+614)=uint16(x)
*_i32(a,uint32(l0)+616)=x
if c!=0{goto u
}
c:at= *_i32(a,uint32(l0)+20)
Fn30730(m,b,at)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
*_i32(a,uint32(l0)+20)=0
av= *_i32(a,uint32(l0)+24)
Fn30730(m,b,av)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
*_i32(a,uint32(l0)+24)=0
ax= *_i32(a,uint32(l0)+32)
Fn30730(m,b,ax)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
*_i32(a,uint32(l0)+32)=0
az= *_i32(a,uint32(l0)+860)
Fn30730(m,b,az)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
y=0
*_i32(a,uint32(l0)+28)=y
*_i32(a,uint32(l0)+860)=y
aB= *_i32(a,uint32(l0)+768)
Fn30730(m,b,aB)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
*_i32(a,uint32(l0)+768)=0
aD= *_i32(a,uint32(l0)+792)
Fn30730(m,b,aD)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
*_i32(a,uint32(l0)+792)=0
aF= *_i32(a,uint32(l0)+804)
Fn30730(m,b,aF)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
*_i32(a,uint32(l0)+804)=0
aH= *_i32(a,uint32(l0)+704)
Fn30730(m,b,aH)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
*_i32(a,uint32(l0)+704)=0
aJ= *_i32(a,uint32(l0)+708)
Fn30730(m,b,aJ)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
*_i32(a,uint32(l0)+708)=0
aL= *_i32(a,uint32(l0)+716)
Fn30730(m,b,aL)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
*_i32(a,uint32(l0)+716)=0
aN= *_i32(a,uint32(l0)+724)
Fn30730(m,b,aN)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
*_i64(a,uint32(l0)+600)=0
z=0
*_i32(a,uint32(l0)+580)=z
*_i32(a,uint32(l0)+724)=z
goto f
g:m.T0[h].(func(*base.Module,int32))(m,l0)
a=m.M
E=m.ExcPending
if E==0{goto h
}
a:return
i:m.T0[i].(func(*base.Module,int32))(m,l0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto j
k:m.T0[j].(func(*base.Module,int32))(m,l0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(c)+132)
m.T0[H].(func(*base.Module,int32))(m,l0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto l
m:J= *_i32(a,uint32(k)+8)
m.T0[J].(func(*base.Module,int32))(m,l0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto n
o:n=l0+884
O= *_i32(a,uint32(n))
if O!=0{goto v
}
w: *_i32(a,uint32(l0)+896)=0
*_i64(a,uint32(l0)+888)=0
goto p
v:P= *_i32(a,uint32(l0)+104)
Fn30820(m,P,n)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto w
q:s=r
e=g
t=g
x:X= *_i32(a,uint32(l0)+540)
d= *_i32(a,uint32(X+e))
if d!=0{goto y
}
f=s
z:v=t+1
if uint32(v)<uint32(f){s=f
e=e+4
t=v
goto x
}
goto r
y:Y= *_i32(a,uint32(d))
Z= *_i32(a,uint32(Y)+100)
aa= *_i32(a,uint32(d)+12)
u= *_i32(a,uint32(aa)+8)
if u!=0{goto A
}
B:Fn30730(m,Z,d)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *_i32(a,uint32(l0)+544)
f=ad
goto z
A:m.T0[u].(func(*base.Module,int32))(m,d)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto B
s:al= *_i32(a,uint32(l0)+344)
Fn30730(m,b,al)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*_i32(a,uint32(l0)+344)=0
an= *_i32(a,uint32(l0)+348)
Fn30730(m,b,an)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
w=0
*_u8(a,uint32(l0)+305)=uint8(w)
*_i32(a,uint32(l0)+348)=w
goto t
u:ar= *_i32(a,uint32(c)+52)
m.T0[ar].(func(*base.Module,int32))(m,l0)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto c
goto c
}
func Fn31421(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aA,c,H,aB,I,p,b,s,J,t,h,u,K,q,L,N int32
var v,e,O,w,P,l,Q,x,y,R,aC,aD,S,z,T,A int32
var U,aE,aF,B,n,d,o,f,aG,aH,V,C,W,X,aI,aJ int32
var aK,Y,i,Z,aa,ab,r,D,ac,aL,aM,aN,E,ad,ae,af int32
var ag,ah,ai,g,j,aj,aO,aP,aQ,ak,al,aR,aS,aT,am,an int32
var aU,aV,aW,ao,ap,aX,aY,aZ,F,aq,ar,as,at,G,au,a0 int32
var av,aw,ax,k,ay,az int32
var a1,a2,a3,a4 int64
aA=m.G0
c=aA-16
m.G0=c
H= *_i32(a,uint32(l0)+12)
if H!=0{goto d
}
e:p= *_i32(a,uint32(l0)+24)
if p!=0{goto f
}
g:az=0
h:m.G0=c+16
return az
d:aB= *_i32(a,uint32(l0)+20)
I=4
*_i32(a,uint32(aB+H<<(uint(I)%32)-I))=l1
goto e
f:s=p-1
t=p
u=p
b=s
J=t
h=u
i:K=J-2
if uint32(b)<=uint32(K){k=h
goto a
}
q= *_i32(a,uint32(l0)+32)
L=q+b<<4
N= *_i32(a,uint32(L))
v= *_i32(a,uint32(L)+8)
e=K
j:O=q+e<<4
w= *_i32(a,uint32(O)+8)
P= *_i32(a,uint32(O))
if uint32(N)<uint32(P){goto k
}
l=P
l:if uint32(l)<8{goto m
}
Q=int32(uint32(l-8)>>3)+1
x=w
y=v
R=l
n:aC=int32(*_u8(a,uint32(x)))
aD=int32(*_u8(a,uint32(y)))
if aC&aD!=0{goto o
}
S=1
z=R-8
if 7<uint32(z){x=x+S
y=y+S
R=z
goto n
}
T=w+Q
A=z
U=Q+v
p:if A==0{goto c
}
aE=int32(*_u8(a,uint32(T)))
aF=int32(*_u8(a,uint32(U)))
if uint32(aE&aF)<=uint32(int32(base.Ui32(int32(255))>>(uint(A)%32))){goto c
}
o:if uint32(e)<uint32(b){goto q
}
B=b
r:if uint32(b)<uint32(e){goto s
}
n=b
t:if uint32(n)<=uint32(B){k=h
goto a
}
if uint32(h)<=uint32(n){k=h
goto a
}
d=q+n<<4
o= *_i32(a,uint32(d))
if o==0{goto b
}
f=q+B<<4
aG= *_i32(a,uint32(f))
if uint32(o)<=uint32(aG){goto u
}
aH= *_i32(a,uint32(f)+4)
*_i32(a,uint32(c))=0
V=3
C=int32(uint32(o+7)>>(uint(V)%32))
W=int32(uint32(aH)>>(uint(V)%32))
if uint32(W)<uint32(C){goto v
}
w: *_i32(a,uint32(f))=o
i=C
x:if i==0{goto b
}
Z= *_i32(a,uint32(d)+8)
aa= *_i32(a,uint32(f)+8)
ab=i&3
if ab==0{goto y
}
r=aa
D=Z
ac=ab
z:aL=int32(*_u8(a,uint32(D)))
aM=int32(*_u8(a,uint32(r)))
aN=aL|aM
*_u8(a,uint32(r))=uint8(aN)
E=1
ad=D+E
ae=r+E
af=ac-E
if af!=0{r=ae
D=ad
ac=af
goto z
}
ag=ae
ah=ad
ai=i&536870908
A:if uint32(i)<4{goto b
}
g=ag
j=ah
aj=ai
B:aO=int32(*_u8(a,uint32(j)))
aP=int32(*_u8(a,uint32(g)))
aQ=aO|aP
*_u8(a,uint32(g))=uint8(aQ)
ak=1
al=g+ak
aR=int32(*_u8(a,uint32(j+ak)))
aS=int32(*_u8(a,uint32(al)))
aT=aR|aS
*_u8(a,uint32(al))=uint8(aT)
am=2
an=g+am
aU=int32(*_u8(a,uint32(j+am)))
aV=int32(*_u8(a,uint32(an)))
aW=aU|aV
*_u8(a,uint32(an))=uint8(aW)
ao=3
ap=g+ao
aX=int32(*_u8(a,uint32(j+ao)))
aY=int32(*_u8(a,uint32(ap)))
aZ=aX|aY
*_u8(a,uint32(ap))=uint8(aZ)
F=4
aq=aj-F
if aq!=0{g=g+F
j=j+F
aj=aq
goto B
}
b:ar=0
*_i32(a,uint32(d)+12)=ar
*_i32(a,uint32(d))=ar
as= *_i32(a,uint32(l0)+24)
at=as+(n^ -1)
if at!=0{goto C
}
av=as
D:aw=av-1
*_i32(a,uint32(l0)+24)=aw
k=aw
a:ay=b-1
if uint32(ay)<uint32(k){s=ay
t=b
u=k
b=s
J=t
h=u
goto i
}
goto g
E:k=h
goto a
c:ax=e-1
if uint32(ax)<uint32(b){e=ax
goto j
}
goto E
k:l=N
goto l
m:T=w
A=l
U=v
goto p
q:B=e
goto r
s:n=e
goto t
u:i=int32(uint32(o+7)>>3)
goto x
v:X=(C+7)&1073741816
aI= *_i32(a,uint32(f)+8)
aJ=Fn30732(m,l2,1,W,X,aI,c)
a=m.M
aK=m.ExcPending
if aK!=0{goto F
}
*_i32(a,uint32(f)+8)=aJ
Y= *_i32(a,uint32(c))
if Y!=0{az=Y
goto h
}
*_i32(a,uint32(f)+4)=X<<3
goto w
F:return 0
y:ag=aa
ah=Z
ai=i
goto A
C:a1= *_i64(a,uint32(d)+8)
*_i64(a,uint32(c)+8)=a1
a2= *_i64(a,uint32(d))
*_i64(a,uint32(c))=a2
G=at<<4
if G!=0{goto G
}
H:au=G+d
a3= *_i64(a,uint32(c)+8)
*_i64(a,uint32(au)+8)=a3
a4= *_i64(a,uint32(c))
*_i64(a,uint32(au))=a4
a0= *_i32(a,uint32(l0)+24)
av=a0
goto D
G:base.MemoryCopy(m,d,d+16,G)
goto H
}
func Fn32466(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var i,G,b,H,q,r,s,I,t,J,K,L,N,d,u,O int32
var P,Q,v,j,R,S,T,w,U,e,f,V,W,x,y,X int32
var z,A,k,g,c,h,Y,Z,aa,ab,l,n,o,ac,ad,ae int32
var af,ag,ah,ai,aj,ak,al,B,C,p,am,D,E,an,ao int32
var F,ap,aq,ar,as,at,au,av int64
i=0
F=0
G=m.G0
b=G-32
m.G0=b
*_i64(a,uint32(l0)+56)=F
*_i32(a,uint32(l0)+52)=i
*_u8(a,uint32(l0)+16)=uint8(i)
*_i32(a,uint32(l0)+12)=8
*_i64(a,uint32(l0))=F
*_i32(a,uint32(l0)+8)=l0+20
H= *_i32(a,uint32(l2))
if i<H{goto a
}
q= *_i32(a,uint32(l1)+8)
if q==0{goto a
}
r= *_i32(a,uint32(l1))
if r<q{goto h
}
i: *_i32(a,uint32(l2))=1
a:m.G0=b+32
return
h:s=r
j:Fn32472(m,b+16,l1,l2)
a=m.M
I= *_i32(a,uint32(l2))
if 0<I{goto a
}
t= *_i32(a,uint32(b)+24)
if t==7{goto k
}
d=t
l:u=0
*_u8(a,uint32(l1)+85)=uint8(u)
if s==u{goto m
}
if d!=2{goto b
}
v=1
j=0
R= *_i32(a,uint32(b)+16)
switch R-128{case 0:goto n
case 1:goto o
case 2:goto p
default:e=v
f=j
}
c:Fn32472(m,b,l1,l2)
a=m.M
V= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+24)=V
ar= *_i64(a,uint32(b))
*_i64(a,uint32(b)+16)=ar
W= *_i32(a,uint32(l2))
if 0<W{goto a
}
x=e
y=f
q:X= *_i32(a,uint32(b)+24)
z=X
A=x
k=y
r:if z!=6{goto s
}
ag=int32(*_u8(a,uint32(l1)+85))
if ag!=0{goto t
}
b: *_i32(a,uint32(l2))=1
goto a
u:ao= *_i32(a,uint32(l0)+4)
if ao!=0{goto a
}
goto i
k:Fn32473(m,l1,b+16,l2)
a=m.M
J=m.ExcPending
if J!=0{goto d
}
Fn32472(m,b,l1,l2)
a=m.M
K= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+24)=K
ap= *_i64(a,uint32(b))
*_i64(a,uint32(b)+16)=ap
L= *_i32(a,uint32(l2))
if 0<L{goto a
}
N= *_i32(a,uint32(b)+24)
d=N
goto l
d:return
e:E= *_i32(a,uint32(l1))
an= *_i32(a,uint32(l1)+8)
if E<an{s=E
goto j
}
goto u
g: *_i32(a,uint32(l0))=D
goto e
v:av= *_i64(a,uint32(b)+16)
*_i64(a,uint32(l0)+56)=av
D=1
goto g
w:ai= *_i32(a,uint32(l2))
if 0<ai{goto a
}
au= *_i64(a,uint32(b)+16)
*_i32(a,uint32(b)+24)=c
*_i32(a,uint32(b)+20)=h
*_i32(a,uint32(b)+16)=base.I32_wrap_i64(au)-512
aj=Fn32463(m,l0,b+16,l2)
a=m.M
ak=m.ExcPending
if ak!=0{goto d
}
al= *_i32(a,uint32(l2))
if 0<al{goto a
}
B=0
if aj|base.B2i32(k==B)==B{goto x
}
C= *_i32(a,uint32(l0)+4)
if C<2{goto e
}
if k!=0{goto y
}
p=1
z:if C==2{D=p
goto g
}
am= *_i32(a,uint32(l0))
if am==p{goto e
}
*_i32(a,uint32(l2))=1
goto a
t:ah= *_i32(a,uint32(l2))
if 0<ah{goto a
}
at= *_i64(a,uint32(l0)+56)
if at==0{goto v
}
*_i32(a,uint32(l2))=1
goto a
m:if d!=3{goto A
}
O=257
*_u16(a,uint32(l1)+84)=uint16(O)
Fn32472(m,b,l1,l2)
a=m.M
P= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+24)=P
aq= *_i64(a,uint32(b))
*_i64(a,uint32(b)+16)=aq
Q= *_i32(a,uint32(l2))
if 0<Q{goto a
}
x= -1
y=0
goto q
A:z=d
A=1
k=0
goto r
p:U=int32(*_u8(a,uint32(l1)+84))
if U!=0{goto b
}
e=v
f=1
goto c
o:T=int32(*_u8(a,uint32(l1)+84))
if T!=0{goto B
}
w=1
C:e=w
f=j
goto c
n:S=257
*_u16(a,uint32(l1)+84)=uint16(S)
e= -1
f=j
goto c
B:w= -1
goto C
s:g=0
c=A
h=30
D:Y= *_i32(a,uint32(b)+24)
switch Y-1{case 0:goto E
default:goto b
case 3:goto F
case 4:goto w
case 6:goto G
}
H:goto a
f:ac= *_i32(a,uint32(l1))
ad= *_i32(a,uint32(l1)+8)
if ad<=ac{goto b
}
Fn32472(m,b,l1,l2)
a=m.M
ae= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+24)=ae
as= *_i64(a,uint32(b))
*_i64(a,uint32(b)+16)=as
af= *_i32(a,uint32(l2))
if af<=0{g=l
c=n
h=o
goto D
}
goto H
G:Fn32473(m,l1,b+16,l2)
a=m.M
ab=m.ExcPending
if ab!=0{goto d
}
l=g
n=c
o=h
goto f
E:if 1<g{goto b
}
aa= *_i32(a,uint32(b)+16)
l=2
n=c
o=aa+ -64
goto f
F:if 0<g{goto b
}
Z=int32(*_i8(a,uint32(b)+16))
l=1
n=c*Z
o=h
goto f
x: *_i32(a,uint32(l2))=1
goto a
y:p=2
goto z
}
func Fn33280(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ap,aq,ar,as,E,at,au,av,aw,ax,F,G,H,I,ay,az int32
var J,K,n,aA,aB,L,N,o,aC,aD,aE,p,q,aF,aG,aH int32
var aI,h,i,O,P,Q,r,j,c,d,g,aJ,aK,aL,aM,R int32
var aN,S,aO,T,s,aP,t,U,V,aQ,W,aR,aS,X,aT,u int32
var Y,aU,aV,v,Z,aa,aW,aX,w,ab,ac,aY,aZ,x,ad,ae int32
var a0,a1,y,af,ag,a2,a3,z,ah,ai,a4,a5,a6,aj,k,ak int32
var a7,a8,a9,ba,A,bb,al,bc,f,b,am,an,B,ao,C,D int32
var bd,be,l,e,bf int32
ap=m.G0
aq=m.G4
if ap-aq<65536{goto o
}
ar=m.G0
m.G0=ar-32
if l0==l1{goto p
}
as= *_i32(a,uint32(l0))
E=4
at= *_i32(a,uint32(as-E))
au= *_i32(a,uint32(at)+4)
av= *_i32(a,uint32(l1))
aw= *_i32(a,uint32(av-E))
ax= *_i32(a,uint32(aw)+4)
if au!=ax{goto q
}
F=128
G=l0+F
H=l1+F
I=9844351
ay=int32(*_u8(a,uint32(H)+4))
switch ay{case 0:n=I
goto e
case 1:goto r
case 2:goto s
default:}
t:base.Wasm_trap_unreachable()
for{}
o:base.Wasm_trap_unreachable()
for{}
b:bf=m.G0
m.G0=bf+32
return e
p:e=1
goto b
q:e=0
goto b
u:if base.B2i32(aC==0)==0{goto v
}
aD=int32(*_u8(a,uint32(l0)+184))
aE=int32(*_u8(a,uint32(l1)+184))
if aD!=aE{goto w
}
p= *_i32(a,uint32(l1)+192)
q= *_i32(a,uint32(l0)+192)
if q==0{goto x
}
if p==0{goto y
}
aF= *_i32(a,uint32(q))
aG= *_i32(a,uint32(aF)+8)
aH=m.T0[aG].(func(*base.Module,int32,int32)int32)(m,q,p)
a=m.M
aI=m.ExcPending
if aI!=0{goto c
}
if aH!=0{goto h
}
e=0
goto b
f:aC=Fn37990(m,n,o)
a=m.M
goto u
z:o=l0+147
goto f
e:aA=int32(*_u8(a,uint32(G)+4))
switch aA{case 0:o=I
goto f
case 1:goto z
case 2:goto A
default:goto t
}
r:n=l1+147
goto e
s:az= *_i32(a,uint32(H)+28)
J= *_i32(a,uint32(az)+4)
if J!=0{goto B
}
K=9844351
C:n=K
goto e
B:K=J
goto C
A:aB= *_i32(a,uint32(G)+28)
L= *_i32(a,uint32(aB)+4)
if L!=0{goto D
}
N=9844351
E:o=N
goto f
D:N=L
goto E
v:e=0
goto b
w:e=0
goto b
h:h= *_i32(a,uint32(l0)+112)
i= *_i32(a,uint32(l1)+112)
O=0
P=base.B2i32(h|i==O)
if h==O{l=P
goto g
}
if i==0{l=P
goto g
}
Q= *_i32(a,uint32(h))
if Q==0{C=h
D=i
goto i
}
r=h
j=i
c=Q
F:d= *_i32(a,uint32(j))
if d==0{goto G
}
g=0
aJ= *_i32(a,uint32(c)+72)
aK= *_i32(a,uint32(d)+72)
if aJ!=aK{b=g
goto a
}
aL=int32(*_u8(a,uint32(c)+120))
aM=int32(*_u8(a,uint32(d)+120))
if aL!=aM{b=0
goto a
}
R=int32(*_u16(a,uint32(c)+8))
if R&1!=0{goto H
}
S=int32(*_u16(a,uint32(d)+8))
if S&1!=0{f=g
goto d
}
aO= *_i32(a,uint32(c)+12)
T=base.I32_extend16_s(R)
if T<0{goto I
}
s=T>>5
J:aP= *_i32(a,uint32(d)+12)
t=base.I32_extend16_s(S)
if t<0{goto K
}
U=t>>5
L:if s!=U{f=g
goto d
}
V=c+4
aQ= *_i32(a,uint32(d)+20)
if t&2!=0{goto M
}
W=aQ
N:aR= *_i32(a,uint32(V)+16)
aS=int32(*_u16(a,uint32(V)+4))
if aS&2!=0{goto O
}
X=aR
P:aT=Fn37983(m,X,W,s<<1)
a=m.M
if base.B2i32(aT==0)==0{f=g
goto d
}
Q:u= *_i32(a,uint32(d)+80)
Y= *_i32(a,uint32(c)+80)
if Y!=0{goto R
}
if u==0{goto j
}
b=0
a:if b==0{C=r
D=j
goto i
}
am=4
an=j+am
B=r+am
ao= *_i32(a,uint32(B))
if ao!=0{r=B
j=an
c=ao
goto F
}
C=B
D=an
i:bd= *_i32(a,uint32(D))
if bd!=0{l=0
goto g
}
be= *_i32(a,uint32(C))
l=base.B2i32(be==0)
g:e=l
goto b
x:if p==0{goto h
}
e=0
goto b
y:e=0
goto b
c:return 0
G:e=0
goto b
d:b=f
goto a
H:aN=int32(*_u16(a,uint32(d)+8))
if aN&1!=0{goto Q
}
b=0
goto a
I:s=aO
goto J
K:U=aP
goto L
M:W=d+10
goto N
O:X=c+10
goto P
j:v= *_i32(a,uint32(d)+84)
Z= *_i32(a,uint32(c)+84)
if Z!=0{goto S
}
if v==0{goto k
}
b=0
goto a
T:aU=Fn33076(m,Y,u)
a=m.M
aV=m.ExcPending
if aV!=0{goto c
}
if aU!=0{goto j
}
b=0
goto a
R:if u!=0{goto T
}
b=0
goto a
k:w= *_i32(a,uint32(d)+88)
ab= *_i32(a,uint32(c)+88)
if ab!=0{goto U
}
if w==0{goto l
}
b=0
goto a
S:aa=0
if v==aa{b=aa
goto a
}
aW=Fn33076(m,Z,v)
a=m.M
aX=m.ExcPending
if aX!=0{goto c
}
if aW!=0{goto k
}
b=0
goto a
l:x= *_i32(a,uint32(d)+92)
ad= *_i32(a,uint32(c)+92)
if ad!=0{goto V
}
if x==0{goto m
}
b=0
goto a
U:ac=0
if w==ac{b=ac
goto a
}
aY=Fn33076(m,ab,w)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto c
}
if aY!=0{goto l
}
b=0
goto a
m:y= *_i32(a,uint32(d)+96)
af= *_i32(a,uint32(c)+96)
if af!=0{goto W
}
if y==0{goto n
}
b=0
goto a
V:ae=0
if x==ae{b=ae
goto a
}
a0=Fn33076(m,ad,x)
a=m.M
a1=m.ExcPending
if a1!=0{goto c
}
if a0!=0{goto m
}
b=0
goto a
n:z= *_i32(a,uint32(d)+100)
ah= *_i32(a,uint32(c)+100)
if ah!=0{goto X
}
if z!=0{f=g
goto d
}
Y:a6= *_i32(a,uint32(c)+72)
if a6==0{b=1
goto a
}
aj=0
k=aj
ak=aj
Z:a7= *_i32(a,uint32(c)+68)
a8= *_i32(a,uint32(a7+k))
a9= *_i32(a,uint32(d)+68)
ba= *_i32(a,uint32(a9+k))
A=Fn33076(m,a8,ba)
a=m.M
bb=m.ExcPending
if bb!=0{goto c
}
if A==0{f=A
goto d
}
al=ak+1
bc= *_i32(a,uint32(c)+72)
if uint32(al)<uint32(bc){k=k+4
ak=al
goto Z
}
f=A
goto d
W:ag=0
if y==ag{b=ag
goto a
}
a2=Fn33076(m,af,y)
a=m.M
a3=m.ExcPending
if a3!=0{goto c
}
if a2!=0{goto n
}
b=0
goto a
X:ai=0
if z==ai{b=ai
goto a
}
a4=Fn33076(m,ah,z)
a=m.M
a5=m.ExcPending
if a5!=0{goto c
}
if a4!=0{goto Y
}
f=g
goto d
}
func Fn33520(m*base.Module,l0 int32,l1 int32){a:=m.M
var ae,b,af,ag,e,ah,h,i,ai,w,j,k,x,l,y,aj int32
var ak,al,z,A,am,an,ao,ap,c,aq,B,f,ar,as,at,au int32
var g,av,C,aw,D,ax,E,n,ay,o,F,az,G,aA,aB,H int32
var aC,aD,aE,aF,p,q,I,J,aG,K,aH,aI,aJ,aK,aL,aM int32
var aN,aO,r,aP,aQ,aR,aS,L,N,aT,O,P,Q,aU,s,R int32
var S,T,U,t,aV,V,W,X,Y,u,Z,aa,aW,d,aX,aY int32
var ab,ac,aZ,ad,v,a0,a1,a2,a3,a4,a5 int32
var a6 int64
_,_,_,_=af,aE,aJ,a4
ae=m.G0
b=ae-80
m.G0=b
af=Fn35527(m,l0+92,l1)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
e=0
*_u8(a,uint32(l0)+338)=uint8(e)
*_u16(a,uint32(l0)+336)=uint16(e)
ah= *_i32(a,uint32(l0)+100)
h=int32(*_i16(a,uint32(l0)+96))
if h<e{goto o
}
i=h>>5
p:if 0<i{goto q
}
r:A= *_i32(a,uint32(l0)+76)
if A==0{goto b
}
am= *_i32(a,uint32(A))
an= *_i32(a,uint32(am-4))
ao= *_i32(a,uint32(an)+4)
ap= *(*int32)(unsafe.Add(a,_consts[160]))
if ao!=ap{goto b
}
c=l0+284
aq=int32(*_u8(a,uint32(c)+4))
switch aq{case 0:B=9844351
goto f
case 1:goto s
case 2:goto t
default:}
base.Wasm_trap_unreachable()
for{}
a:return
o:i=ah
goto p
q:ai= *_i32(a,uint32(l0)+108)
if h&2!=0{goto u
}
w=ai
v:j=e
k=w
x=i
w:l=int32(*_u16(a,uint32(k)))
y=base.B2i32(l==39)
if l==24180{goto x
}
y:if j&255!=y{goto d
}
switch l&65535-109{case 0:goto z
default:case 6:goto A
}
d:z=x-1
if z!=0{j=j^y
k=k+2
x=z
goto w
}
goto r
u:w=l0+98
goto v
x:aj=1
*_u8(a,uint32(l0)+338)=uint8(aj)
goto y
A:al=1
*_u8(a,uint32(l0)+337)=uint8(al)
goto d
z:ak=1
*_u8(a,uint32(l0)+336)=uint8(ak)
goto d
b:m.G0=b+80
return
g:ar=int32(*_u8(a,uint32(f)))
if ar!=106{goto b
}
as=int32(*_u8(a,uint32(f)+1))
if as!=97{goto b
}
at=int32(*_u8(a,uint32(f)+2))
if at!=0{goto b
}
*_i32(a,uint32(b)+76)=10
*_i32(a,uint32(b)+72)=25883968
au=2
*_u16(a,uint32(b)+12)=uint16(au)
*_i32(a,uint32(b)+8)=26254004
a6= *_i64(a,uint32(b)+72)
*_i64(a,uint32(b))=a6
g=l0+156
Fn35561(m,b+8,b)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
C=int32(*_u16(a,uint32(l0)+160))
if C&1!=0{goto B
}
D=int32(*_u16(a,uint32(b)+12))
if D&1!=0{goto c
}
ax= *_i32(a,uint32(l0)+164)
E=base.I32_extend16_s(C)
if E<0{goto C
}
n=E>>5
D:ay= *_i32(a,uint32(b)+16)
o=base.I32_extend16_s(D)
if o<0{goto E
}
F=o>>5
F:if n!=F{goto c
}
az= *_i32(a,uint32(b)+24)
if o&2!=0{goto G
}
G=az
H:aA= *_i32(a,uint32(g)+16)
aB=int32(*_u16(a,uint32(g)+4))
if aB&2!=0{goto I
}
H=aA
J:aC=Fn37983(m,H,G,n<<1)
a=m.M
if base.B2i32(aC==0)==0{goto c
}
K:aD=int32(*_u8(a,uint32(l0)+338))
aE=Fn35521(m,b+8)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if aD!=0{goto h
}
p= *_i32(a,uint32(l0)+344)
if p!=0{goto L
}
M:Fn35503(m,g)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto b
f:f=B
goto g
s:B=l0+289
goto f
t:f=l0+289
goto g
h:aL=int32(*_u8(a,uint32(l0)+160))
if aL&1==0{goto b
}
aM=int32(*_u8(a,uint32(l0)+338))
if aM==0{goto b
}
Fn35368(m,28248444)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO= *_i32(a,uint32(l0)+344)
if aO==0{goto N
}
O:aQ= *(*int32)(unsafe.Add(a,_consts[161]))
Fn37808(m,aQ)
a=m.M
aR= *_i32(a,uint32(l0)+344)
if aR==0{goto b
}
aS=int32(*_u8(a,uint32(c)+4))
switch aS{case 0:L=9844351
goto i
case 1:goto P
case 2:goto Q
default:}
base.Wasm_trap_unreachable()
for{}
c:aJ=Fn35521(m,b+8)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto h
B:aw=int32(*_u16(a,uint32(b)+12))
if aw&1!=0{goto K
}
goto c
C:n=ax
goto D
E:F=ay
goto F
G:G=b+14
goto H
I:H=l0+162
goto J
L:q=0
R:I=q+p
J= *_i32(a,uint32(I))
if J!=0{goto S
}
T:K=q+4
if K!=152{q=K
goto R
}
Fn34280(m,p)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
*_i32(a,uint32(l0)+344)=0
goto M
S:Fn34825(m,J)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
*_i32(a,uint32(I))=0
goto T
N:r=Fn34278(m,152)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if r!=0{goto U
}
V: *_i32(a,uint32(l0)+344)=r
goto O
U:base.MemoryFill(m,r,int32(0),int32(152))
goto V
j:aT=int32(*_u8(a,uint32(c)+4))
switch aT{case 0:O=9844351
goto k
case 1:goto W
case 2:goto X
default:}
base.Wasm_trap_unreachable()
for{}
i:N=L
goto j
P:L=l0+289
goto i
Q:N=l0+289
goto j
l:Q=9844351
aU=int32(*_u8(a,uint32(c)+4))
switch aU{case 0:u=Q
goto e
case 1:goto Y
case 2:goto Z
default:}
base.Wasm_trap_unreachable()
for{}
k:P=O
goto l
W:O=l0+298
goto k
X:P=l0+307
goto l
m:aa=Fn34401(m,b+8,N,P,Z,8683772)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
*_i32(a,uint32(b)+72)=0
d=Fn33491(m,aa,b+72)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
aY= *_i32(a,uint32(b)+72)
if aY<=0{goto aa
}
ab:a4=Fn34397(m,aa)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
goto b
e:Z=u
goto m
Y:X=int32(*_u8(a,uint32(c)+18))
if X!=0{goto ac
}
Y=9844351
ad:u=Y
goto e
Z:s= *_i32(a,uint32(c)+28)
R= *_i32(a,uint32(s)+12)
if R==0{u=Q
goto e
}
S= *_i32(a,uint32(s)+8)
if S!=0{goto ae
}
T=9844351
U= *_i32(a,uint32(s)+4)
if U!=0{goto af
}
t=T
ag:aV=int32(*_u8(a,uint32(t)))
if aV==64{goto ah
}
V=t
ai:W=V
aj:Z=W+R
goto m
ae:W=S
goto aj
af:t=U
goto ag
ah:V=T
goto ai
ac:Y=c+X+19
goto ad
aa:ab=int32(*(*uint8)(unsafe.Add(a,_consts[162])))
if ab==255{goto ak
}
ac=ab
al:aZ= *_i32(a,uint32(l0)+344)
ad=aZ+base.I32_extend8_s(ac)<<2
v= *_i32(a,uint32(ad))
if d==v{goto am
}
if v!=0{goto an
}
n: *_i32(a,uint32(ad))=d
if d!=0{a1= *_i32(a,uint32(d)+8)
*_i32(a,uint32(d)+8)=a1+1
}
am:Fn34826(m,d)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
Fn32795(m,g,25883968,-1)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
goto ab
ak:ac=38
goto al
an:Fn34825(m,v)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
goto n
goto n
}
func Fn34519(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var K,b,aA,z,aB,A,aC,aD,L,aE,N,O,aF,aG,s,g int32
var P,aH,aI,Q,R,h,i,aJ,aK,t,aL,S,aM,T,U,B int32
var V,W,aN,C,X,Y,aO,Z,aP,aa,aQ,ab,aR,e,u,j int32
var aS,k,aT,aU,aV,ac,aW,aX,l,ad,aY,aZ,ae,n,c,v int32
var o,a0,a1,af,ag,p,a2,a3,w,a4,ah,a5,ai,aj,D,ak int32
var al,a6,E,am,an,a7,ao,a8,ap,a9,ba,f,x,q,bb,r int32
var bc,bd,be,aq,bf,bg,y,F,G,H,d,I,ar,as,at,au int32
var J,av,aw,ax,ay,az,bh,bi,bj,bk int32
_,_,_=aF,aY,bj
K=0
b= *_i32(a,uint32(l0)+4)
aA=m.G0
z=aA-16
m.G0=z
aB= *_i32(a,uint32(l5)+16)
A= *_i32(a,uint32(l5)+12)
aC=int32(*_u8(a,uint32(l4)+4))
if aC&1!=0{goto k
}
l:L=0
aE= *_i32(a,uint32(l4)+8)
N=int32(*_i16(a,uint32(l4)+4))
if N<L{goto m
}
O=N>>5
n:aF=Fn35518(m,l4,L,O,A,0,(aB-A)>>1)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
*_i32(a,uint32(z)+12)=A
if l3==0{goto o
}
aY=Fn34560(m,b,l1,l2,l5,l6)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
j:m.G0=z+16
return
k:aD=2
*_u16(a,uint32(l4)+4)=uint16(aD)
goto l
m:O=aE
goto n
a:return
d:if l2==0{goto p
}
ay=l2
q:az=255
bh=Fn34548(m,l5,l1,(d-l1)>>1,0,I&az,H&az,l6)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if bh==0{goto j
}
bj=Fn34550(m,l5,d,ay,l6)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
goto j
b:H=K
d=l1
I=0
goto d
e:H=F
d=G
I=l
goto d
r:ae=l
n=e
c=j
s:v=n+2
o=int32(*_u16(a,uint32(n)))
if o&63488!=55296{goto t
}
if o&1024!=0{goto f
}
if v==l2{goto f
}
af=int32(*_u16(a,uint32(v)))
if af&64512!=56320{goto f
}
ag=n+4
p=o<<10+af-56613888
a2= *_i32(a,uint32(c)+16)
if a2<=p{goto u
}
w= *_i32(a,uint32(c))
a4=int32(*_u8(a,uint32(c)+22))
if a4!=0{goto v
}
ah=2040
w:a5=int32(*_u16(a,uint32(w+p>>14<<1+ah)))
ai=int32(*_i16(a,uint32(w+int32(uint32(p)>>8)&62+a5<<1)))
aj=ai&65535
D=int32(uint32(p)>>4)
ak=D&31
if 0<=ai{goto x
}
E=1
am=2
an=w+aj&32767<<(uint(E)%32)+D&24<<(uint(E)%32)+int32(uint32(ak)>>(uint(am)%32))&6
a7=int32(*_u16(a,uint32(an)))
ao=D&7<<(uint(E)%32)
a8=int32(*_u16(a,uint32(an+ao)+2))
ap=a7<<(uint(ao+am)%32)&196608|a8
y:a9= *_i32(a,uint32(b)+32)
f=ag
x=ap+p&15
q=a9
g:bb= *_i32(a,uint32(q)+4)
r=int32(*_u16(a,uint32(bb+x<<1)))
if 64512<=uint32(r){goto z
}
bc=int32(*_u16(a,uint32(b)+14))
if uint32(r)<uint32(bc){goto c
}
bd=int32(*_u16(a,uint32(b)+22))
if uint32(bd)<=uint32(r){goto c
}
be= *_i32(a,uint32(b)+36)
aq=be+r&65534
bf=int32(*_u8(a,uint32(aq)))
if bf&128==0{goto c
}
bg=int32(*_u8(a,uint32(aq-2)))
y=bg
A:if y&255==0{goto c
}
if f!=l2{ae=y
n=f
c=q
goto s
}
F=y
G=f
goto e
o:if l1==l2{goto b
}
s=l1+2
g=int32(*_u16(a,uint32(l1)))
if g&63488!=55296{goto B
}
if g&1024!=0{goto h
}
if s==l2{goto h
}
Q=int32(*_u16(a,uint32(s)))
if Q&64512!=56320{goto h
}
R=l1+4
h=g<<10+Q-56613888
i= *_i32(a,uint32(b)+32)
aJ= *_i32(a,uint32(i)+16)
if aJ<=h{goto C
}
t= *_i32(a,uint32(i))
aL=int32(*_u8(a,uint32(i)+22))
if aL!=0{goto D
}
S=2040
E:aM=int32(*_u16(a,uint32(t+h>>14<<1+S)))
T=int32(*_i16(a,uint32(t+int32(uint32(h)>>8)&62+aM<<1)))
U=T&65535
B=int32(uint32(h)>>4)
V=B&31
if 0<=T{goto F
}
C=1
X=2
Y=t+U&32767<<(uint(C)%32)+B&24<<(uint(C)%32)+int32(uint32(V)>>(uint(X)%32))&6
aO=int32(*_u16(a,uint32(Y)))
Z=B&7<<(uint(C)%32)
aP=int32(*_u16(a,uint32(Y+Z)+2))
aa=aO<<(uint(Z+X)%32)&196608|aP
G:aQ= *_i32(a,uint32(b)+32)
e=R
u=aa+h&15
j=aQ
i:aS= *_i32(a,uint32(j)+4)
k=int32(*_u16(a,uint32(aS+u<<1)))
if uint32(k)<=64511{goto H
}
l=int32(uint32(k)>>1)
I:ad=0
if l&255==ad{H=K
d=l1
I=ad
goto d
}
if e!=l2{goto r
}
F=l
G=e
goto e
B:P= *_i32(a,uint32(b)+32)
aH= *_i32(a,uint32(P))
aI=int32(*_u16(a,uint32(aH+int32(uint32(g)>>5)&2046)))
e=s
u=aI+g&63
j=P
goto i
h:ab= *_i32(a,uint32(b)+32)
aR= *_i32(a,uint32(ab)+12)
e=s
u=aR-1
j=ab
goto i
C:aK= *_i32(a,uint32(i)+12)
e=R
u=aK-2
j=i
goto i
D:S=128
goto E
F:W=1
aN=int32(*_u16(a,uint32(t+V<<(uint(W)%32)+U<<(uint(W)%32))))
aa=aN
goto G
H:aT=int32(*_u16(a,uint32(b)+14))
if uint32(k)<uint32(aT){goto b
}
aU=int32(*_u16(a,uint32(b)+22))
if uint32(aU)<=uint32(k){goto b
}
aV= *_i32(a,uint32(b)+36)
ac=aV+k&65534
aW=int32(*_u8(a,uint32(ac)))
if aW&128==0{goto b
}
aX=int32(*_u8(a,uint32(ac-2)))
l=aX
goto I
c:F=ae
G=n
goto e
t:a0= *_i32(a,uint32(c))
a1=int32(*_u16(a,uint32(a0+int32(uint32(o)>>5)&2046)))
f=v
x=a1+o&63
q=c
goto g
f:ba= *_i32(a,uint32(c)+12)
f=v
x=ba-1
q=c
goto g
u:a3= *_i32(a,uint32(c)+12)
f=ag
x=a3-2
q=c
goto g
v:ah=128
goto w
x:al=1
a6=int32(*_u16(a,uint32(w+ak<<(uint(al)%32)+aj<<(uint(al)%32))))
ap=a6
goto y
z:y=int32(uint32(r)>>1)
goto A
p:ar=0
as=int32(*_u16(a,uint32(d)))
if as==ar{aw=d
goto J
}
at=d
au=as
K:if au==0{goto L
}
J=at+2
av=int32(*_u16(a,uint32(J)))
if av!=ar{at=J
au=av
goto K
}
aw=J
J:ax=aw
M:ay=ax
goto q
L:ax=0
goto M
}
func Fn35001(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,H,I,J,b,K,L,N,O,P,x,y,Q,R,S,z int32
var q,T,n,k,U,A,g,o,V,i,r,s,t,u,W,B int32
var d,v,C,l,X,Y,c,Z,e,aa,ab,D,E,ac,j,ad int32
var F,ae,G,af,ag,ah,w,ai,aj,ak,p,al,am,an,ao,f int32
var ap,aq,ar,as,at,au,av,aw,ax,ay,az,aA,aB,aC int64
_,_=Q,V
h=0
H=m.G0
I=m.G4
if H-I<65536{goto f
}
J=m.G0
b=J-80
m.G0=b
K= *(*int32)(unsafe.Add(a,_consts[163]))
*_i32(a,uint32(b)+64)=K
ap= *(*int64)(unsafe.Add(a,_consts[164]))
*_i64(a,uint32(b)+56)=ap
aq= *(*int64)(unsafe.Add(a,_consts[165]))
*_i64(a,uint32(b)+48)=aq
ar= *(*int64)(unsafe.Add(a,_consts[166]))
*_i64(a,uint32(b)+40)=ar
L= *(*int32)(unsafe.Add(a,_consts[167]))
*_i32(a,uint32(b)+32)=L
as= *(*int64)(unsafe.Add(a,_consts[168]))
*_i64(a,uint32(b)+24)=as
at= *(*int64)(unsafe.Add(a,_consts[169]))
*_i64(a,uint32(b)+16)=at
au= *(*int64)(unsafe.Add(a,_consts[170]))
*_i64(a,uint32(b)+8)=au
if l3==0{f=h
goto b
}
N= *_i32(a,uint32(l3))
if 0<N{f=h
goto b
}
if l0==0{goto g
}
O= *_i32(a,uint32(l0)+24)
P= *_i32(a,uint32(O)+20)
x= *_i32(a,uint32(P)+56)
if x!=0{goto h
}
*_i32(a,uint32(b)+72)=260
i:if l2==0{goto j
}
q= *_i32(a,uint32(l2))
*_i32(a,uint32(b)+76)=q
if 0<q{n=l2
k=q
goto d
}
T= *_i32(a,uint32(b)+72)
*_i32(a,uint32(l2))=T
f=h
b:m.G0=b+80
return f
f:base.Wasm_trap_unreachable()
for{}
g: *_i32(a,uint32(l3))=1
f=h
goto b
h:y=0
*_i32(a,uint32(b)+72)=y
Q=m.T0[x].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,y,b+72,l3)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *_i32(a,uint32(l3))
if S<=0{goto i
}
f=h
goto b
a:return 0
d:if l1==0{goto k
}
A=(l1+3)& -4
g= *_i32(a,uint32(b)+72)
o=A-l1
V=base.B2i32(k<g+o)
if k<g+o{goto l
}
i=A
m:if k<g+o{goto n
}
r=k-o
o: *_i32(a,uint32(b)+76)=r
if r<g{s=g
t=i
goto e
}
if i!=0{d=i
v=g
C=i
l=0
goto p
}
s=g
t=i
e:u=Fn34278(m,s)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if u==0{goto q
}
if b+76!=n{goto r
}
s:B= *_i32(a,uint32(b)+72)
*_i32(a,uint32(n))=B
d=u
v=B
C=t
l=u
p:if v!=0{goto t
}
u:base.MemoryCopy(m,d,l0,int32(260))
X=0
*_u16(a,uint32(d)+33)=uint16(X)
Y= *_i32(a,uint32(l0)+20)
if Y==l0+108{goto v
}
c=Fn34278(m,64)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(d)+20)=c
if c==0{goto c
}
e= *_i32(a,uint32(l0)+20)
av= *_i64(a,uint32(e))
*_i64(a,uint32(c))=av
aw= *_i64(a,uint32(e)+8)
*_i64(a,uint32(c)+8)=aw
ax= *_i64(a,uint32(e)+16)
*_i64(a,uint32(c)+16)=ax
ay= *_i64(a,uint32(e)+24)
*_i64(a,uint32(c)+24)=ay
az= *_i64(a,uint32(e)+32)
*_i64(a,uint32(c)+32)=az
aA= *_i64(a,uint32(e)+40)
*_i64(a,uint32(c)+40)=aA
aB= *_i64(a,uint32(e)+48)
*_i64(a,uint32(c)+48)=aB
aC= *_i64(a,uint32(e)+56)
*_i64(a,uint32(c)+56)=aC
w:aa= *_i32(a,uint32(l0)+24)
ab= *_i32(a,uint32(aa)+20)
D= *_i32(a,uint32(ab)+56)
if D!=0{goto x
}
j=d
y:ad= *_i32(a,uint32(l3))
if ad<=0{goto z
}
A:if l==0{goto c
}
F= *_i32(a,uint32(l)+20)
if F==l+108{goto c
}
Fn34280(m,F)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
c:Fn34280(m,l)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
f=0
goto b
j:z=1
*_i32(a,uint32(b)+76)=z
n=b+76
k=z
goto d
k:U= *_i32(a,uint32(b)+72)
s=U
t=h
goto e
l:i=l1
goto m
n:r=1
goto o
q: *_i32(a,uint32(l3))=7
f=0
goto b
r: *_i32(a,uint32(l3))= -126
goto s
t:base.MemoryFill(m,d,int32(0),v)
goto u
v: *_i32(a,uint32(d)+20)=d+108
goto w
z:G= *_i32(a,uint32(l0)+24)
af=int32(*_u8(a,uint32(G)+17))
if af!=0{goto B
}
C:if j==C{goto D
}
E: *_i32(a,uint32(b)+44)=j
*_i32(a,uint32(b)+12)=j
w=0
*_i32(a,uint32(b)+68)=w
ai= *_i32(a,uint32(l0)+16)
aj= *_i32(a,uint32(l0)+4)
m.T0[aj].(func(*base.Module,int32,int32,int32,int32,int32,int32))(m,ai,b+40,w,w,5,b+68)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
p=0
*_i32(a,uint32(b)+68)=p
al= *_i32(a,uint32(l0)+12)
am= *_i32(a,uint32(l0))
m.T0[am].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,al,b+8,p,p,p,5,b+68)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
f=j
goto b
x:E=m.T0[D].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,d,n,l3)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if E==0{goto A
}
j=E
goto y
B:Fn35032(m,G)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto C
D:ah=1
*_u8(a,uint32(j)+33)=uint8(ah)
goto E
}
func Fn35037(m*base.Module,l0 int32)int32{a:=m.M
var n,D,b,E,F,G,H,I,J,K,c,L,N,g,O,P int32
var Q,o,d,h,R,p,q,S,r,s,T,e,U,V,W,t int32
var X,Y,Z,aa,u,f,ab,ac,i,ad,v,ae,af,ag,ah,j int32
var ai,k,aj,w,x,y,z,ak,al,am,an,A,ao,ap,B,aq int32
var ar,l,as,C,at int32
var au,av,aw,ax,ay,az int64
_=an
n=0
D=m.G0
b=D-528
m.G0=b
E= *_i32(a,uint32(l0))
if n<E{goto b
}
F= *(*int32)(unsafe.Add(a,_consts[171]))
if F==2{goto c
}
G=Fn35370(m,28251040)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G==0{goto c
}
Fn34999(m,21,22707)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J=Fn35060(m,l0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J!=0{goto h
}
o=n
i:d=o
d:h=Fn35234(m,d,l0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
p= *_i32(a,uint32(l0))
if 0<p{l=p
goto e
}
q=Fn34278(m,h<<2)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[172]))=q
if q==0{goto j
}
s=0
*_i32(a,uint32(b)+268)=s
T= *(*int32)(unsafe.Add(a,_consts[173]))
*_i32(a,uint32(b)+296)=T
ax= *(*int64)(unsafe.Add(a,_consts[174]))
*_i64(a,uint32(b)+288)=ax
ay= *(*int64)(unsafe.Add(a,_consts[175]))
*_i64(a,uint32(b)+280)=ay
az= *(*int64)(unsafe.Add(a,_consts[176]))
*_i64(a,uint32(b)+272)=az
e=Fn35033(m,s,b+304,b+272,b+268)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *_i32(a,uint32(b)+268)
if 0<V{goto k
}
t=0
base.MemoryFill(m,b+8,t,int32(260))
*_i32(a,uint32(b)+32)=e
X=1
*_u8(a,uint32(b)+41)=uint8(X)
Y= *_i32(a,uint32(b)+284)
*_i32(a,uint32(b)+36)=Y
Z=int32(*_u8(a,uint32(b)+280))
if Z==t{goto l
}
m:ad= *_i32(a,uint32(e)+20)
v= *_i32(a,uint32(ad)+12)
if v==0{j=b+8
goto f
}
m.T0[v].(func(*base.Module,int32,int32,int32))(m,b+8,b+272,b+268)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af= *_i32(a,uint32(b)+268)
if af<=0{goto n
}
ag=int32(*_u8(a,uint32(b)+280))
if ag!=0{goto o
}
Fn35002(m,b+8)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
j=0
f:ai= *_i32(a,uint32(b)+268)
if ai<=0{k=j
goto g
}
o:k=0
g:Fn35002(m,k)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
w=0
*(*uint16)(unsafe.Add(a,_consts[177]))=uint16(w)
if w<h{goto p
}
q:Fn35233(m,d)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar= *_i32(a,uint32(l0))
l=ar
e: *(*int32)(unsafe.Add(a,_consts[178]))=l
Fn35371(m,28251040)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
b:at= *_i32(a,uint32(l0))
m.G0=b+528
return base.B2i32(at<=0)
c:C= *(*int32)(unsafe.Add(a,_consts[178]))
if C<=0{goto b
}
*_i32(a,uint32(l0))=C
goto b
a:return 0
h:c=Fn34278(m,28)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if c==0{goto r
}
N= *(*int32)(unsafe.Add(a,_consts[179]))
*_i32(a,uint32(c)+24)=N
au= *(*int64)(unsafe.Add(a,_consts[180]))
*_i64(a,uint32(c)+16)=au
av= *(*int64)(unsafe.Add(a,_consts[181]))
*_i64(a,uint32(c)+8)=av
aw= *(*int64)(unsafe.Add(a,_consts[182]))
*_i64(a,uint32(c))=aw
g=Fn34278(m,2)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if g==0{goto s
}
*_i32(a,uint32(c)+4)=g
Q=0
*_u16(a,uint32(g))=uint16(Q)
o=c
goto i
r: *_i32(a,uint32(l0))=7
d=0
goto d
s: *_i32(a,uint32(l0))=7
Fn34280(m,c)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
d=0
goto d
j:r=7
*_i32(a,uint32(l0))=r
l=r
goto e
k:Fn35031(m,e)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
j=b+8
goto f
l: *_i32(a,uint32(b)+12)=22692
*_i32(a,uint32(b)+188)= -1
*_i32(a,uint32(b)+8)=22693
aa= *_i32(a,uint32(e)+24)
*_i32(a,uint32(b)+52)=aa
u=b+116
*_i32(a,uint32(b)+28)=u
f= *_i32(a,uint32(e)+12)
ab=int32(*_u8(a,uint32(f)+71))
*_u8(a,uint32(b)+68)=uint8(ab)
ac=int32(*_u8(a,uint32(f)+80))
*_u8(a,uint32(b)+74)=uint8(ac)
i=int32(*_i8(a,uint32(f)+76))
*_u8(a,uint32(b)+69)=uint8(i)
if i!=0{goto t
}
u: *_i32(a,uint32(b)+264)=1
goto m
t:base.MemoryCopy(m,u,f+72,i)
goto u
n:k=b+8
goto g
p:x=h
v:y=0
*_i32(a,uint32(b)+268)=y
z=Fn35238(m,d,y,b+268)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al=Fn35036(m,z,b+268)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al!=0{goto w
}
x:B=x-1
if B!=0{x=B
goto v
}
goto q
w:an=28250960
A=int32(*(*uint16)(unsafe.Add(a,_consts[177])))
ao=A+1
*(*uint16)(unsafe.Add(a,_consts[177]))=uint16(ao)
ap= *(*int32)(unsafe.Add(a,_consts[172]))
*_i32(a,uint32(ap+A<<2))=z
goto x
}
func Fn36596(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aS,bK,b,aT,aU,E,bL,aV,bM,aW,bN,F,G,aX,ag,bO int32
var ah,aY,ai,aj,bP,aZ,bQ,a0,p,ak,H,I,J,a1,al,bR int32
var am,a2,an,ao,bS,a3,bT,a4,q,c,r,ap,a5,aq,a6,K int32
var a7,ar,a8,L,a9,ba,as,bb,N,bc,f,e,g,s,bU,O int32
var P,at,au,bd,av,be,bf,aw,t,u,v,j,k,l,Q,R int32
var bg,bh,ax,bi,bj,bk,S,T,bV,bW,bX,bY,bZ,b0,b1,b2 int32
var ay,b3,b4,U,V,bl,az,b5,aA,bm,aB,aC,b6,bn,b7,bo int32
var w,aD,bp,b8,b9,ca,cb,bq,cc,cd,ce,W,br,bs,n,x int32
var bt,h,X,bu,y,cf,z,cg,o,Y,bv,aE,ch,aF,bw,aG int32
var aH,ci,bx,cj,by,A,Z,ck,aI,aa,cl,ab,ac,bz,aJ,cm int32
var aK,bA,aL,aM,cn,bB,co,bC,B,aN,cp,bD,cq,aO,C,ad int32
var aP,cr,aQ,ae,cs,ct,cu,i,af,bE,bF,bG,cv,cw,bH,cx int32
var aR,D,bI,bJ,cy,d int32
_,_,_=bW,bZ,b8
aS=0
bK=m.G0
b=bK-2256
m.G0=b
aT= *_i32(a,uint32(l0))
if aT!=0{goto x
}
y:bM=0
*_u8(a,uint32(b)+1231)=uint8(bM)
z:F=9308282
G=0
Fn37763(m)
a=m.M
aX=Fn37989(m,F,61)
a=m.M
if F==aX{goto A
}
ag=aX-F
bO=int32(*_u8(a,uint32(ag)+uint32(_consts[183])))
if bO!=0{p=G
goto e
}
ah= *(*int32)(unsafe.Add(a,_consts[48]))
if ah==0{p=G
goto e
}
aY= *_i32(a,uint32(ah))
if aY==0{p=G
goto e
}
ai=aY
aj=ah+4
B:bP=Fn38000(m,F,ai,ag)
a=m.M
if bP==0{goto C
}
D:a0= *_i32(a,uint32(aj))
if a0!=0{ai=a0
aj=aj+4
goto B
}
p=G
e:ak=p
E:if ak==0{goto p
}
H=ak
F:I=9303001
J=0
Fn37763(m)
a=m.M
a1=Fn37989(m,I,61)
a=m.M
if I==a1{goto G
}
al=a1-I
bR=int32(*_u8(a,uint32(al)+uint32(_consts[184])))
if bR!=0{q=J
goto f
}
am= *(*int32)(unsafe.Add(a,_consts[48]))
if am==0{q=J
goto f
}
a2= *_i32(a,uint32(am))
if a2==0{q=J
goto f
}
an=a2
ao=am+4
H:bS=Fn38000(m,I,an,al)
a=m.M
if bS==0{goto I
}
J:a4= *_i32(a,uint32(ao))
if a4!=0{an=a4
ao=ao+4
goto H
}
q=J
f:c=q
K:if c!=0{goto L
}
bX=Fn36606(m,b+48)
a=m.M
bY=m.ExcPending
if bY!=0{goto b
}
if bX==0{goto q
}
*_i32(a,uint32(b)+36)=8865209
*_i32(a,uint32(b)+32)=b+48
bZ=Fn36868(m,b+1232,1024,8609615,b+32)
a=m.M
b0=m.ExcPending
if b0!=0{goto b
}
b1=Fn14104(m,b+1232,b+1080)
a=m.M
b2=m.ExcPending
if b2!=0{goto b
}
if b1!=0{goto q
}
M:ay=Fn36610(m,b+1232,H,l0,l1,b+1231)
a=m.M
b3=m.ExcPending
if b3!=0{goto b
}
b4=int32(*_u8(a,uint32(b)+1231))
if b4!=0{W=ay
goto l
}
if ay!=0{W=ay
goto l
}
q:U=9229532
V=0
Fn37763(m)
a=m.M
bl=Fn37989(m,U,61)
a=m.M
if U==bl{goto N
}
az=bl-U
b5=int32(*_u8(a,uint32(az)+uint32(_consts[185])))
if b5!=0{w=V
goto g
}
aA= *(*int32)(unsafe.Add(a,_consts[48]))
if aA==0{w=V
goto g
}
bm= *_i32(a,uint32(aA))
if bm==0{w=V
goto g
}
aB=bm
aC=aA+4
O:b6=Fn38000(m,U,aB,az)
a=m.M
if b6==0{goto P
}
Q:bo= *_i32(a,uint32(aC))
if bo!=0{aB=bo
aC=aC+4
goto O
}
w=V
g:aD=w
R:if aD!=0{goto S
}
bp=8786471
T: *_i32(a,uint32(b)+16)=bp
b8=Fn36868(m,b+1232,1024,8865190,b+16)
a=m.M
b9=m.ExcPending
if b9!=0{goto b
}
ca=Fn14104(m,b+1232,b+1080)
a=m.M
cb=m.ExcPending
if cb!=0{goto b
}
if ca==0{goto U
}
V: *_i32(a,uint32(b))=H
Fn36718(m,l1,9003027,b)
a=m.M
ce=m.ExcPending
if ce!=0{goto b
}
W=3
l:br=0
bs=base.B2i32(l1!=br)
if l1==br{n=bs
goto r
}
if W!=0{d=aS
goto a
}
n=bs
r:x=1
bt= *_i32(a,uint32(l0))
if bt==0{d=x
goto a
}
h=l0
X=bt
bu=0
y=aS
W:cf=Fn37990(m,X,8470347)
a=m.M
z=h+12
cg= *_i32(a,uint32(z))
if cg!=0{i=y
goto c
}
o= *_i32(a,uint32(h+4))
if o==0{goto s
}
Y=0
Fn37763(m)
a=m.M
bv=Fn37989(m,o,61)
a=m.M
if o==bv{goto X
}
aE=bv-o
ch=int32(*_u8(a,uint32(o+aE)))
if ch!=0{A=Y
goto h
}
aF= *(*int32)(unsafe.Add(a,_consts[48]))
if aF==0{A=Y
goto h
}
bw= *_i32(a,uint32(aF))
if bw==0{A=Y
goto h
}
aG=bw
aH=aF+4
Y:ci=Fn38000(m,o,aG,aE)
a=m.M
if ci==0{goto Z
}
aa:by= *_i32(a,uint32(aH))
if by!=0{aG=by
aH=aH+4
goto Y
}
A=Y
h:Z=A
ab:if Z==0{goto s
}
ck=Fn37997(m,Z)
a=m.M
aI=ck+1
aa=Fn38022(m,aI)
a=m.M
if aa==0{goto t
}
if aI==0{goto t
}
base.MemoryCopy(m,aa,Z,aI)
t: *_i32(a,uint32(z))=aa
if aa!=0{i=y
goto c
}
if n!=0{goto i
}
d=0
a:m.G0=b+2256
return d
p:n=base.B2i32(l1!=0)
goto r
ac:aW= *_i32(a,uint32(E-16))
bN=0
*_u8(a,uint32(b)+1231)=uint8(bN)
if aW!=0{H=aW
goto F
}
goto z
x:aU=aT
E=l0+28
ad:bL=Fn37990(m,aU,8992388)
a=m.M
if bL==0{goto ac
}
aV= *_i32(a,uint32(E))
if aV!=0{aU=aV
E=E+28
goto ad
}
goto y
A:ak=0
goto E
ae:p=aZ+1
goto e
C:aZ=ai+ag
bQ=int32(*_u8(a,uint32(aZ)))
if bQ==61{goto ae
}
goto D
G:c=0
goto K
af:q=a3+1
goto f
I:a3=an+al
bT=int32(*_u8(a,uint32(a3)))
if bT==61{goto af
}
goto J
L:r=b+1232
ap=1023
if(r^c)&3!=0{goto ag
}
if c&3==0{goto ah
}
a5=int32(*_u8(a,uint32(c)))
*_u8(a,uint32(r))=uint8(a5)
if a5==0{goto ai
}
aq=b+1233
a6=1022
K=c+1
if K&3==0{f=aq
e=K
g=a6
s=1
goto j
}
a7=int32(*_u8(a,uint32(K)))
*_u8(a,uint32(aq))=uint8(a7)
if a7==0{j=aq
k=K
l=a6
goto d
}
ar=b+1234
a8=1021
L=c+2
if L&3==0{f=ar
e=L
g=a8
s=1
goto j
}
a9=int32(*_u8(a,uint32(L)))
*_u8(a,uint32(ar))=uint8(a9)
if a9==0{j=ar
k=L
l=a8
goto d
}
ba=3
as=b+1235
bb=1020
N=c+ba
if N&ba==0{f=as
e=N
g=bb
s=1
goto j
}
bc=int32(*_u8(a,uint32(N)))
*_u8(a,uint32(as))=uint8(bc)
if bc==0{j=as
k=N
l=bb
goto d
}
f=b+1236
e=c+4
g=1019
s=1
j:if s==0{S=f
T=e
goto m
}
bU=int32(*_u8(a,uint32(e)))
if bU==0{t=f
u=e
v=g
goto n
}
if uint32(g)<4{t=f
u=e
v=g
goto n
}
O=f
P=e
at=g
aj:au= *_i32(a,uint32(P))
bd= -2139062144
if(16843008-au|au)&bd!=bd{j=O
k=P
l=at
goto d
}
*_i32(a,uint32(O))=au
av=4
be=O+av
bf=P+av
aw=at-av
if 3<uint32(aw){O=be
P=bf
at=aw
goto aj
}
t=be
u=bf
v=aw
n:if v==0{S=t
T=u
goto m
}
j=t
k=u
l=v
d:Q=j
R=k
bg=l
ak:bh=int32(*_u8(a,uint32(R)))
*_u8(a,uint32(Q))=uint8(bh)
if bh==0{S=Q
T=R
goto m
}
ax=1
bi=Q+ax
bj=R+ax
bk=bg-ax
if bk!=0{Q=bi
R=bj
bg=bk
goto ak
}
S=bi
T=bj
m:bV=0
*_u8(a,uint32(S))=uint8(bV)
bW=Fn37997(m,T)
a=m.M
goto M
ag:t=r
u=c
v=ap
goto n
ah:f=r
e=c
g=ap
s=1
goto j
ai:j=r
k=c
l=ap
goto d
b:return 0
N:aD=0
goto R
al:w=bn+1
goto g
P:bn=aB+az
b7=int32(*_u8(a,uint32(bn)))
if b7==61{goto al
}
goto Q
S:bp=aD
goto T
U:bq=Fn36610(m,b+1232,H,l0,l1,b+1231)
a=m.M
cc=m.ExcPending
if cc!=0{goto b
}
if bq!=0{W=bq
goto l
}
cd=int32(*_u8(a,uint32(b)+1231))
if cd!=0{goto p
}
goto V
i:bJ=0
Fn36718(m,l1,8402340,bJ)
a=m.M
cy=m.ExcPending
if cy!=0{goto b
}
d=bJ
goto a
am:if i==0{d=x
goto a
}
if af==0{d=x
goto a
}
bG= *_i32(a,uint32(af)+12)
if bG==0{d=x
goto a
}
cv=Fn37990(m,bG,8778298)
a=m.M
if cv!=0{d=x
goto a
}
cw= *_i32(a,uint32(i)+12)
Fn38023(m,cw)
a=m.M
bH=8793900
cx=Fn37997(m,bH)
a=m.M
aR=cx+1
D=Fn38022(m,aR)
a=m.M
if D==0{goto u
}
if aR==0{goto u
}
base.MemoryCopy(m,D,bH,aR)
u: *_i32(a,uint32(i)+12)=D
bI=base.B2i32(D!=0)
if D!=0{d=bI
goto a
}
if n==0{d=bI
goto a
}
goto i
c:if cf!=0{goto an
}
af=h
ao:bE=h+28
bF= *_i32(a,uint32(bE))
if bF!=0{h=bE
X=bF
bu=af
y=i
goto W
}
goto am
s:cl=Fn37990(m,X,8969060)
a=m.M
if cl!=0{goto ap
}
ab=9256382
ac=0
Fn37763(m)
a=m.M
bz=Fn37989(m,ab,61)
a=m.M
if ab==bz{goto aq
}
aJ=bz-ab
cm=int32(*_u8(a,uint32(aJ)+uint32(_consts[186])))
if cm!=0{B=ac
goto k
}
aK= *(*int32)(unsafe.Add(a,_consts[48]))
if aK==0{B=ac
goto k
}
bA= *_i32(a,uint32(aK))
if bA==0{B=ac
goto k
}
aL=bA
aM=aK+4
ar:cn=Fn38000(m,ab,aL,aJ)
a=m.M
if cn==0{goto as
}
at:bC= *_i32(a,uint32(aM))
if bC!=0{aL=bC
aM=aM+4
goto ar
}
B=ac
k:aN=B
au:if aN==0{ad=h
goto o
}
cp=int32(*_u8(a,uint32(aN)))
if cp!=49{ad=h
goto o
}
bD=8913242
cq=Fn37997(m,bD)
a=m.M
aO=cq+1
C=Fn38022(m,aO)
a=m.M
if C==0{goto v
}
if aO==0{goto v
}
base.MemoryCopy(m,C,bD,aO)
v: *_i32(a,uint32(z))=C
if n&base.B2i32(C==0)!=0{goto i
}
if C!=0{i=y
goto c
}
d=0
goto a
X:Z=0
goto ab
av:A=bx+1
goto h
Z:bx=aG+aE
cj=int32(*_u8(a,uint32(bx)))
if cj==61{goto av
}
goto aa
o:aP= *_i32(a,uint32(h+8))
if aP!=0{goto aw
}
cs=Fn37990(m,X,8661596)
a=m.M
if cs==0{goto ax
}
ay:i=ad
goto c
ap:ad=y
goto o
aq:aN=0
goto au
az:B=bB+1
goto k
as:bB=aL+aJ
co=int32(*_u8(a,uint32(bB)))
if co==61{goto az
}
goto at
aw:cr=Fn37997(m,aP)
a=m.M
aQ=cr+1
ae=Fn38022(m,aQ)
a=m.M
if ae==0{goto w
}
if aQ==0{goto w
}
base.MemoryCopy(m,ae,aP,aQ)
w: *_i32(a,uint32(z))=ae
if ae!=0{i=ad
goto c
}
if n!=0{goto i
}
d=0
goto a
ax:ct=Fn36750(m,0)
a=m.M
cu=m.ExcPending
if cu!=0{goto b
}
*_i32(a,uint32(z))=ct
goto ay
an:af=bu
goto ao
}
func Fn36641(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var k,t,ad,ae,b,af,u,v,ag,ah,ai,w,aj,ak,d,al int32
var am,an,ao,x,ap,aq,e,ar,as,at,au,y,av,aw,l,z int32
var ax,ay,az,A,aA,aB,aC,aD,aE,B,C,aF,aG,aH,D,E int32
var aI,aJ,f,aK,aL,aM,aN,F,aO,aP,g,aQ,aR,aS,aT,G int32
var aU,aV,H,n,aW,aX,aY,I,aZ,a0,a1,a2,o,J,h,p int32
var K,a3,a4,a5,c,a6,a7,a8,a9,ba,bb,bc,bd,L,be,bf int32
var q,N,bg,bh,bi,bj,bk,bl,bm,O,P,bn,bo,bp,Q,bq int32
var br,bs,bt,bu,bv,R,S,bw,bx,i,by,bz,bA,bB,T,bC int32
var bD,bE,U,V,bF,bG,bH,W,X,bI,bJ,j,bK,bL,bM,bN int32
var Y,bO,bP,bQ,bR,bS,bT,Z,aa,bU,bV,bW,ab,bX,bY,bZ int32
var r,s,b0,b1,b2,b3,b4,b5,ac,b6 int32
k= *_i32(a,uint32(l0)+328)
if k==0{goto h
}
ae= *_i32(a,uint32(k)+8)
*_i32(a,uint32(l0)+328)=ae
b=k
i: *_i64(a,uint32(b)+4)=0
if l1!=0{goto j
}
k:aE=66
B= *_i32(a,uint32(l0)+820)
C=B+5
aF=Fn36699(m,C,l0)
a=m.M
if aF!=0{goto l
}
aG= *_i32(a,uint32(l0)+812)
aH= *_i32(a,uint32(l0)+820)
*_u8(a,uint32(aG+aH))=uint8(aE)
*_i32(a,uint32(l0)+828)=C
*_i32(a,uint32(l0)+824)=B+1
D=0
m:if D<0{goto a
}
E=9844351
aI= *_i32(a,uint32(l0)+828)
aJ=Fn37997(m,E)
a=m.M
f=aJ+1
aK=Fn36699(m,aI+f,l0)
a=m.M
if aK!=0{goto n
}
if f!=0{goto o
}
p:aN= *_i32(a,uint32(l0)+828)
*_i32(a,uint32(l0)+828)=aN+f
F=0
q:if F<0{goto a
}
aO= *_i32(a,uint32(l0)+828)
aP=Fn37997(m,l2)
a=m.M
g=aP+1
aQ=Fn36699(m,aO+g,l0)
a=m.M
if aQ!=0{goto r
}
if g!=0{goto s
}
t:aT= *_i32(a,uint32(l0)+828)
*_i32(a,uint32(l0)+828)=aT+g
G=0
u:if G<0{goto a
}
if l3==0{goto c
}
if l7==0{goto c
}
aU=Fn36705(m,l3,2,l0)
a=m.M
aV=m.ExcPending
if aV!=0{goto b
}
if aU<0{goto a
}
H=l3
n=l7
v:aW= *_i32(a,uint32(n))
aX=Fn36705(m,aW,2,l0)
a=m.M
aY=m.ExcPending
if aY!=0{goto b
}
if aX<0{goto a
}
I=H-1
if I!=0{H=I
n=n+4
goto v
}
w:a1=Fn36705(m,l3,2,l0)
a=m.M
a2=m.ExcPending
if a2!=0{goto b
}
if a1<0{goto a
}
if l3!=0{goto x
}
y:bg=Fn36705(m,1,2,l0)
a=m.M
bh=m.ExcPending
if bh!=0{goto b
}
if bg<0{goto a
}
bi=Fn36705(m,0,2,l0)
a=m.M
bj=m.ExcPending
if bj!=0{goto b
}
if bi!=0{goto a
}
bk=Fn36709(m,l0)
a=m.M
bl=m.ExcPending
if bl!=0{goto b
}
if bk<0{goto a
}
bm=68
O= *_i32(a,uint32(l0)+820)
P=O+5
bn=Fn36699(m,P,l0)
a=m.M
if bn!=0{goto z
}
bo= *_i32(a,uint32(l0)+812)
bp= *_i32(a,uint32(l0)+820)
*_u8(a,uint32(bo+bp))=uint8(bm)
*_i32(a,uint32(l0)+828)=P
*_i32(a,uint32(l0)+824)=O+1
Q=0
A:if Q<0{goto a
}
bq=80
br= *_i32(a,uint32(l0)+828)
bs=Fn36699(m,br+1,l0)
a=m.M
if bs!=0{goto B
}
bt= *_i32(a,uint32(l0)+812)
bu= *_i32(a,uint32(l0)+828)
*_u8(a,uint32(bt+bu))=uint8(bq)
bv= *_i32(a,uint32(l0)+828)
*_i32(a,uint32(l0)+828)=bv+1
R=0
C:if R<0{goto a
}
S=9844351
bw= *_i32(a,uint32(l0)+828)
bx=Fn37997(m,S)
a=m.M
i=bx+1
by=Fn36699(m,bw+i,l0)
a=m.M
if by!=0{goto D
}
if i!=0{goto E
}
F:bB= *_i32(a,uint32(l0)+828)
*_i32(a,uint32(l0)+828)=bB+i
T=0
G:if T<0{goto a
}
bC=Fn36709(m,l0)
a=m.M
bD=m.ExcPending
if bD!=0{goto b
}
if bC<0{goto a
}
bE=69
U= *_i32(a,uint32(l0)+820)
V=U+5
bF=Fn36699(m,V,l0)
a=m.M
if bF!=0{goto H
}
bG= *_i32(a,uint32(l0)+812)
bH= *_i32(a,uint32(l0)+820)
*_u8(a,uint32(bG+bH))=uint8(bE)
*_i32(a,uint32(l0)+828)=V
*_i32(a,uint32(l0)+824)=U+1
W=0
I:if W<0{goto a
}
X=9844351
bI= *_i32(a,uint32(l0)+828)
bJ=Fn37997(m,X)
a=m.M
j=bJ+1
bK=Fn36699(m,bI+j,l0)
a=m.M
if bK!=0{goto J
}
if j!=0{goto K
}
L:bN= *_i32(a,uint32(l0)+828)
*_i32(a,uint32(l0)+828)=bN+j
Y=0
M:if Y<0{goto a
}
bO=Fn36705(m,0,4,l0)
a=m.M
bP=m.ExcPending
if bP!=0{goto b
}
if bO<0{goto a
}
bQ=Fn36709(m,l0)
a=m.M
bR=m.ExcPending
if bR!=0{goto b
}
if bQ<0{goto a
}
bS= *_i32(a,uint32(l0)+276)
if bS==0{goto N
}
O: *_i32(a,uint32(b))=1
if l1!=0{goto P
}
Q:b0= *_i32(a,uint32(l0)+276)
if b0==1{goto R
}
S:b2=Fn36714(m,l0)
a=m.M
b3=m.ExcPending
if b3!=0{goto b
}
if b2<0{goto a
}
T:Fn36638(m,l0,b)
a=m.M
b4=m.ExcPending
if b4!=0{goto b
}
return 1
h:t=Fn38022(m,12)
a=m.M
if t!=0{b=t
goto i
}
Fn36713(m,l0,8402340,0)
a=m.M
ad=m.ExcPending
if ad==0{return 0
}
b:return 0
a:ac= *_i32(a,uint32(b)+4)
if ac!=0{goto U
}
V:b6= *_i32(a,uint32(l0)+328)
*_i32(a,uint32(b)+8)=b6
*_i32(a,uint32(l0)+328)=b
return 0
j:af=80
u= *_i32(a,uint32(l0)+820)
v=u+5
ag=Fn36699(m,v,l0)
a=m.M
if ag!=0{goto W
}
ah= *_i32(a,uint32(l0)+812)
ai= *_i32(a,uint32(l0)+820)
*_u8(a,uint32(ah+ai))=uint8(af)
*_i32(a,uint32(l0)+828)=v
*_i32(a,uint32(l0)+824)=u+1
w=0
X:if w<0{goto a
}
aj= *_i32(a,uint32(l0)+828)
ak=Fn37997(m,l2)
a=m.M
d=ak+1
al=Fn36699(m,aj+d,l0)
a=m.M
if al!=0{goto Y
}
if d!=0{goto Z
}
aa:ao= *_i32(a,uint32(l0)+828)
*_i32(a,uint32(l0)+828)=ao+d
x=0
ab:if x<0{goto a
}
ap= *_i32(a,uint32(l0)+828)
aq=Fn37997(m,l1)
a=m.M
e=aq+1
ar=Fn36699(m,ap+e,l0)
a=m.M
if ar!=0{goto ac
}
if e!=0{goto ad
}
ae:au= *_i32(a,uint32(l0)+828)
*_i32(a,uint32(l0)+828)=au+e
y=0
af:if y<0{goto a
}
if l3==0{goto d
}
if l4==0{goto d
}
av=Fn36705(m,l3,2,l0)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
if av<0{goto a
}
l=l4
z=l3
ag:ax= *_i32(a,uint32(l))
ay=Fn36705(m,ax,4,l0)
a=m.M
az=m.ExcPending
if az!=0{goto b
}
if ay<0{goto a
}
A=z-1
if A!=0{l=l+4
z=A
goto ag
}
ah:aC=Fn36709(m,l0)
a=m.M
aD=m.ExcPending
if aD!=0{goto b
}
if aC<0{goto a
}
goto k
W:w= -1
goto X
Y:x= -1
goto ab
Z:am= *_i32(a,uint32(l0)+812)
an= *_i32(a,uint32(l0)+828)
base.MemoryCopy(m,am+an,l2,d)
goto aa
ac:y= -1
goto af
ad:as= *_i32(a,uint32(l0)+812)
at= *_i32(a,uint32(l0)+828)
base.MemoryCopy(m,as+at,l1,e)
goto ae
d:aA=Fn36705(m,0,2,l0)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
if aA<0{goto a
}
goto ah
l:D= -1
goto m
n:F= -1
goto q
o:aL= *_i32(a,uint32(l0)+812)
aM= *_i32(a,uint32(l0)+828)
base.MemoryCopy(m,aL+aM,E,f)
goto p
r:G= -1
goto u
s:aR= *_i32(a,uint32(l0)+812)
aS= *_i32(a,uint32(l0)+828)
base.MemoryCopy(m,aR+aS,l2,g)
goto t
c:aZ=Fn36705(m,0,2,l0)
a=m.M
a0=m.ExcPending
if a0!=0{goto b
}
if aZ<0{goto a
}
goto w
ai:Fn36713(m,l0,8659169,0)
a=m.M
b5=m.ExcPending
if b5!=0{goto b
}
goto a
x:o=l7
J=l3
h=l5
p=l6
aj:if l5==0{goto e
}
K= *_i32(a,uint32(h))
if K==0{goto e
}
if l7==0{goto f
}
a3= *_i32(a,uint32(o))
if a3==0{goto f
}
if l6==0{goto ai
}
a4= *_i32(a,uint32(p))
c=a4
ak:a6=Fn36705(m,c,4,l0)
a=m.M
a7=m.ExcPending
if a7!=0{goto b
}
if a6<0{goto a
}
a8= *_i32(a,uint32(h))
a9= *_i32(a,uint32(l0)+828)
ba=Fn36699(m,a9+c,l0)
a=m.M
if ba!=0{goto al
}
if c!=0{goto am
}
an:bd= *_i32(a,uint32(l0)+828)
*_i32(a,uint32(l0)+828)=bd+c
L=0
ao:if!(0<=L){goto a
}
ap:q=4
N=J-1
if N!=0{o=o+q
J=N
h=h+q
p=p+q
goto aj
}
goto y
e:be=Fn36705(m,-1,4,l0)
a=m.M
bf=m.ExcPending
if bf!=0{goto b
}
if be<0{goto a
}
goto ap
f:a5=Fn37997(m,K)
a=m.M
c=a5
goto ak
al:L= -1
goto ao
am:bb= *_i32(a,uint32(l0)+812)
bc= *_i32(a,uint32(l0)+828)
base.MemoryCopy(m,bb+bc,a8,c)
goto an
z:Q= -1
goto A
B:R= -1
goto C
D:T= -1
goto G
E:bz= *_i32(a,uint32(l0)+812)
bA= *_i32(a,uint32(l0)+828)
base.MemoryCopy(m,bz+bA,S,i)
goto F
H:W= -1
goto I
J:Y= -1
goto M
K:bL= *_i32(a,uint32(l0)+812)
bM= *_i32(a,uint32(l0)+828)
base.MemoryCopy(m,bL+bM,X,j)
goto L
N:bT=83
Z= *_i32(a,uint32(l0)+820)
aa=Z+5
bU=Fn36699(m,aa,l0)
a=m.M
if bU!=0{goto aq
}
bV= *_i32(a,uint32(l0)+812)
bW= *_i32(a,uint32(l0)+820)
*_u8(a,uint32(bV+bW))=uint8(bT)
*_i32(a,uint32(l0)+828)=aa
*_i32(a,uint32(l0)+824)=Z+1
ab=0
ar:if ab<0{goto a
}
bX=Fn36709(m,l0)
a=m.M
bY=m.ExcPending
if bY!=0{goto b
}
if bX<0{goto a
}
goto O
aq:ab= -1
goto ar
P:bZ=Fn37997(m,l1)
a=m.M
r=bZ+1
s=Fn38022(m,r)
a=m.M
if s==0{goto g
}
if r==0{goto g
}
base.MemoryCopy(m,s,l1,r)
g: *_i32(a,uint32(b)+4)=s
goto Q
R:b1= *_i32(a,uint32(l0)+820)
if b1<65536{goto T
}
goto S
U:Fn38023(m,ac)
a=m.M
*_i32(a,uint32(b)+4)=0
goto V
}
func Fn37146(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var u,H,g,I,J,l,n,o,p,b,d,v,w,K,x,L int32
var N,h,f,O,y,e,P,i,Q,R,S,c,q,z,T,U int32
var V,W,X,Y,r,Z,A,aa,B,ab,j,C,ac,ad,ae,af int32
var ag,ah,ai,aj,D,E,k,ak,al,am,an,ao,F,ap,aq,ar int32
var G,s,t int32
var as,at int64
u=0
H=m.G0
g=H-16
m.G0=g
I= *_i32(a,uint32(l0)+8)
if I!=0{goto j
}
l= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=9027294
n= *_i32(a,uint32(l1)+240)
*_i32(a,uint32(l1)+240)=0
o= *_i32(a,uint32(l1)+100)
p= *_i32(a,uint32(l0)+20)
if p!=0{goto k
}
N= *_i32(a,uint32(l0)+24)
if N==0{goto c
}
h= *_i32(a,uint32(l1)+236)
f= *_i32(a,uint32(h))
if f!=0{goto l
}
e=Fn15365(m,0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if e==0{goto b
}
i= *_i32(a,uint32(l1)+204)
*_i32(a,uint32(e)+80)=i
if i==0{goto m
}
Q= *_i32(a,uint32(i))
*_i32(a,uint32(i))=Q+1
m:R=Fn15578(m,8497659)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(e)+8)=R
*_i32(a,uint32(e)+20)=0
*_i32(a,uint32(e)+32)=e
c=e
d: *_i32(a,uint32(c)+28)=0
*_i32(a,uint32(c)+36)=3
q= *_i32(a,uint32(l1)+172)
*_i32(a,uint32(c)+24)=q
if q!=0{goto n
}
o: *_i32(a,uint32(l1)+172)=c
as= *_i64(a,uint32(l1)+80)
*_i32(a,uint32(l1)+84)=c
*_i32(a,uint32(l1)+80)=c
z= *_i32(a,uint32(l1)+88)
T= *_i32(a,uint32(z))
U= *_i32(a,uint32(l1)+232)
*_i32(a,uint32(z))=U
V= *_i32(a,uint32(l1)+72)
W= *_i32(a,uint32(l0)+24)
Fn37244(m,l1,V,W)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i64(a,uint32(l1)+80)=as
Y= *_i32(a,uint32(l1)+88)
*_i32(a,uint32(Y))=T
r=Fn16164(m,c)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if r==0{goto c
}
*_i32(a,uint32(r)+8)=0
G=r
p: *_i32(a,uint32(l0)+12)=l
*_i32(a,uint32(l1)+240)=n
*_i32(a,uint32(l1)+100)=o
s=G
q: *_i32(a,uint32(l0)+8)=1
*_i32(a,uint32(l0)+28)=s
t=s
e:m.G0=g+16
return t
j:J= *_i32(a,uint32(l0)+28)
t=J
goto e
f:t=0
goto e
g:Fn37142(m,l1,k,3)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
G=k
goto p
b: *_i32(a,uint32(l0)+12)=l
*_i32(a,uint32(l1)+240)=n
*_i32(a,uint32(l1)+100)=o
goto f
h: *_i32(a,uint32(l1)+100)=C
ac= *_i32(a,uint32(b)+72)
ad= *_i32(a,uint32(b)+68)
*_i64(a,uint32(b)+68)=4294967297
ae= *_i32(a,uint32(b))
af= *_i32(a,uint32(b)+4)
at= *_i64(a,uint32(l1)+228)
*_i64(a,uint32(b))=base.I64_rotl(at,int64(32))
ag= *_i32(a,uint32(b)+60)
ah= *_i32(a,uint32(b)+56)
if d==0{goto r
}
ai= *_i32(a,uint32(d)+176)
aj= *_i32(a,uint32(d)+172)
D=ai
E=aj
s: *_i32(a,uint32(b)+60)=D
*_i32(a,uint32(b)+56)=E
k=Fn16244(m,j,b)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i32(a,uint32(b)+72)=ac
*_i32(a,uint32(b)+68)=ad
*_i32(a,uint32(b)+4)=af
*_i32(a,uint32(b))=ae
*_i32(a,uint32(b)+60)=ag
*_i32(a,uint32(b)+56)=ah
if d!=0{goto t
}
Fn16141(m,j)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if k!=0{goto g
}
F=0
u:ap= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(g))=ap
Fn37099(m,l1,0,F,9767562,g)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
*_i32(a,uint32(l1)+92)=2
goto b
c:B=Fn16175(m,9844351)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(l0)+12)=l
*_i32(a,uint32(l1)+240)=n
*_i32(a,uint32(l1)+100)=o
if B!=0{s=B
goto q
}
goto f
v:A=Fn16239(m,b,p)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if A!=0{j=A
C=u
goto h
}
goto b
k:b= *_i32(a,uint32(l1)+88)
d= *_i32(a,uint32(l0)+4)
if d==0{goto v
}
v= *_i32(a,uint32(d)+168)
if v==0{goto w
}
x=v
x:L= *_i32(a,uint32(d)+12)
j=x
C=L
goto h
w:w=Fn16239(m,b,p)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if w==0{goto b
}
x=w
goto x
a:return 0
l:O= *_i32(a,uint32(f)+24)
*_i32(a,uint32(h))=O
*_i64(a,uint32(f)+24)=0
y= *_i32(a,uint32(h)+4)
if y<=0{c=f
goto d
}
*_i32(a,uint32(h)+4)=y-1
c=f
goto d
n: *_i32(a,uint32(q)+28)=c
goto o
r:D=u
E=0
goto s
t:al= *_i32(a,uint32(d)+168)
if al==0{goto y
}
i:if k!=0{goto g
}
an= *_i32(a,uint32(d)+12)
F=an
goto u
y:Fn16141(m,j)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto i
goto i
}
func Fn37240(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var J,K,L,e,N,O,P,Q,R,q,S,T,U,V,r,W int32
var s,f,X,t,u,Y,Z,aa,ab,v,ac,i,j,g,w,c int32
var x,y,ad,ae,d,b,af,z,A,B,ag,h,ah,ai,aj,ak int32
var al,am,an,k,ao,ap,aq,ar,as,at,C,au,l,av,D,aw int32
var ax,ay,az,aA,E,aB,n,aC,F,aD,aE,G,aF,o,aG,aH int32
var p,H,I int32
J=m.G0
K=m.G4
if J-K<65536{goto e
}
L=m.G0
e=L-16
m.G0=e
N= *_i32(a,uint32(l0)+92)
if N==2{goto b
}
O= *_i32(a,uint32(l1)+4)
switch O-1{case 0,8,12:goto f
case 1:goto g
case 2:goto h
case 3:goto i
default:}
b:m.G0=e+16
return
e:base.Wasm_trap_unreachable()
for{}
f:i= *_i32(a,uint32(l1)+12)
if i!=0{goto j
}
o= *_i32(a,uint32(l0)+88)
aG= *_i32(a,uint32(o)+72)
aH= *_i32(a,uint32(o)+68)
p=o
H=aG
I=aH
k: *_i32(a,uint32(p)+72)=H
*_i32(a,uint32(p)+68)=I
goto b
g:s= *_i32(a,uint32(l1)+12)
if s!=0{goto l
}
m:u=0
Fn37099(m,l0,u,l1,9758827,u)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto b
h:T= *_i32(a,uint32(l0)+84)
U=Fn37242(m,l0,T,l1,0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U!=0{goto b
}
r=0
Fn37099(m,l0,r,l1,9767153,r)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto b
i:P= *_i32(a,uint32(l0)+84)
Q=Fn37242(m,l0,P,l1,0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q!=0{goto b
}
q=0
Fn37099(m,l0,q,l1,9767198,q)
a=m.M
S=m.ExcPending
if S==0{goto b
}
a:return
n:Z= *_i32(a,uint32(l0)+84)
aa=Fn37242(m,l0,Z,f,0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa!=0{goto b
}
v=0
Fn37099(m,l0,v,l1,9767153,v)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
l:f=s
o:X= *_i32(a,uint32(f)+4)
if X==3{goto n
}
t= *_i32(a,uint32(f)+24)
if t!=0{f=t
goto o
}
goto m
j:j=i
g=0
p:w= *_i32(a,uint32(j)+4)
if 13<uint32(w){c=g
goto d
}
if int32(1)<<(uint(w)%32)&9118==0{c=g
goto d
}
c=g+1
d:x= *_i32(a,uint32(j)+24)
if x!=0{j=x
g=c
goto p
}
y= *_i32(a,uint32(l0)+88)
ad= *_i32(a,uint32(y)+72)
ae= *_i32(a,uint32(y)+68)
d=1
b=i
q:af= *_i32(a,uint32(b)+4)
switch af-1{case 0,8,12:goto r
default:case 2:goto s
case 3:goto t
case 6,7:goto u
}
c:G= *_i32(a,uint32(b)+24)
if G!=0{d=d+1
b=G
goto q
}
aF= *_i32(a,uint32(l0)+88)
p=aF
H=ad
I=ae
goto k
u:n=Fn37131(m,l0,b,0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if n==0{goto c
}
F= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(F)+72)=d
*_i32(a,uint32(F)+68)=c
aD= *_i32(a,uint32(n)+32)
Fn37241(m,l0,b,aD,n,l2)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto c
s:l=Fn37131(m,l0,b,0)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if l!=0{goto v
}
ay= *_i32(a,uint32(l0)+84)
az=Fn37242(m,l0,ay,b,0)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if az!=0{goto c
}
E=0
Fn37099(m,l0,E,b,9767153,E)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto c
t:k=Fn37131(m,l0,b,0)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if k!=0{goto w
}
ar= *_i32(a,uint32(l0)+84)
as=Fn37242(m,l0,ar,b,0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as!=0{goto c
}
C=0
Fn37099(m,l0,C,b,9767198,C)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto c
r:z= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(z)+72)=d
*_i32(a,uint32(z)+68)=c
A= *_i32(a,uint32(l0)+256)
B= *_i32(a,uint32(l0)+260)
if B<=A{goto x
}
*_i32(a,uint32(l0)+256)=A+1
h=Fn37131(m,l0,b,0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if h==0{goto y
}
ak= *_i32(a,uint32(l0)+224)
*_i32(a,uint32(l0)+224)=h
al= *_i32(a,uint32(h)+32)
Fn37241(m,l0,b,al,h,l2)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*_i32(a,uint32(l0)+224)=ak
z:an= *_i32(a,uint32(l0)+256)
*_i32(a,uint32(l0)+256)=an-1
goto c
x: *_i32(a,uint32(e))=B
Fn37099(m,l0,0,b,9820227,e)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(l0)+92)=2
goto b
y:ai= *_i32(a,uint32(l0)+72)
*_i32(a,uint32(l0)+72)=b
Fn37240(m,l0,b,l2)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(l0)+72)=ai
goto z
w:ap= *_i32(a,uint32(k)+32)
Fn37241(m,l0,b,ap,k,l2)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto c
v:D= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(D)+72)=d
*_i32(a,uint32(D)+68)=c
aw= *_i32(a,uint32(l)+32)
Fn37241(m,l0,b,aw,l,l2)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto c
goto c
}
func Fn37572(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var d,i,aj,F,ak,e,al,am,G,H,an,ao,I,ap,aq,q int32
var ar,as,at,J,au,av,aw,ax,ay,K,r,az,aA,aB,aC,aD int32
var s,aE,aF,aG,b,L,aH,n,aI,p,aJ,aK,aL,aM,aN,aO int32
var aP,aQ,aR,aS,aT,aU,aV,o,aW,aX,aY,aZ,a0,a1,N,O int32
var P,Q,a2,a3,a4,bL,a5,R,j,bM,a6,a7,a8,a9,bN,ba int32
var bO,h,bP,k,bb,f,bQ,bc,t,u,bd,bR,S,bS,be,bf int32
var bg,bh,c,l,v,bi,bT,T,bU,bj,bk,U,w,bl,bV,V int32
var bW,bm,bn,bo,W,x,bp,bX,X,bY,bq,br,Y,y,bs,bZ int32
var Z,b0,bt,bu,aa,z,bv,b1,ab,b2,bw,bx,ac,A,by,b3 int32
var ad,b4,bz,bA,ae,B,bB,b5,af,b6,bC,bD,ag,C,bE,b7 int32
var ah,b8,bF,bG,g,D,E,bH,b9,ai,ca,bI,bJ,bK int32
d=l0+252
i= *_i32(a,uint32(l0)+32)
aj=2
F=i<<(uint(aj)%32)
ak=d+F
e=l0+40
al=e+F
am=i+1
G=l3-aj
if uint32(G)<=7{*_i32(a,uint32(ak))=l1
*_i32(a,uint32(al))=0
H=2
an=am<<(uint(H)%32)
ao=int32(uint32(G)>>(uint(H)%32))
*_i32(a,uint32(e+an))=ao
I=4
ap=l1+l2<<(uint(I)%32)
*_i32(a,uint32(an+d))=ap+6
aq=F+8
q=1
ar=int32(uint32(G)>>(uint(q)%32))&q
*_i32(a,uint32(e+aq))=ar
as=ap+I
at=ao|H
*_i32(a,uint32(aq+d))=as+at<<(uint(q)%32)
N=at
O=as+ar<<(uint(q)%32)
P=i+3
Q=I
}else{*_i32(a,uint32(ak))=l1
*_i32(a,uint32(al))=1
J=2
au=i+J
av=l1+J
aw=am<<(uint(J)%32)
ax=d+aw
ay=aw+e
K=l3-10
if uint32(K)<=7{*_i32(a,uint32(ax))=av
*_i32(a,uint32(ay))=0
r=2
az=au<<(uint(r)%32)
aA=int32(uint32(K)>>(uint(r)%32))
*_i32(a,uint32(e+az))=aA
aB=4
aC=l1+l2<<(uint(aB)%32)
*_i32(a,uint32(az+d))=aC+262
aD=i<<(uint(r)%32)+12
s=1
aE=int32(uint32(K)>>(uint(s)%32))&s
*_i32(a,uint32(e+aD))=aE
aF=aC+260
aG=aA|r
*_i32(a,uint32(aD+d))=aF+aG<<(uint(s)%32)
N=aG
O=aF+aE<<(uint(s)%32)
P=i+aB
Q=5
}else{*_i32(a,uint32(ax))=av
b=1
*_i32(a,uint32(ay))=b
L=2
aH=au<<(uint(L)%32)
*_i32(a,uint32(d+aH))=l1+518
n=l3-18
aI=int32(uint32(n)>>7)&b
*_i32(a,uint32(aH+e))=aI
p=i<<(uint(L)%32)
aJ=p+12
aK=int32(uint32(n)>>6)&b
*_i32(a,uint32(e+aJ))=aK
aL=p+16
aM=int32(uint32(n)>>5)&b
*_i32(a,uint32(e+aL))=aM
aN=p+20
aO=4
aP=int32(uint32(n)>>(uint(aO)%32))&b
*_i32(a,uint32(e+aN))=aP
aQ=p+24
aR=int32(uint32(n)>>3)&b
*_i32(a,uint32(e+aQ))=aR
aS=p+28
aT=int32(uint32(n)>>(uint(L)%32))&b
*_i32(a,uint32(e+aS))=aT
aU=p+32
aV=int32(uint32(n)>>(uint(b)%32))&b
*_i32(a,uint32(e+aU))=aV
o=l1+516
aW=aI<<(uint(b)%32)|aO
*_i32(a,uint32(d+aJ))=o+aW
aX=(aK|aW)<<(uint(b)%32)
*_i32(a,uint32(d+aL))=o+aX
aY=(aX|aM)<<(uint(b)%32)
*_i32(a,uint32(d+aN))=o+aY
aZ=(aY|aP)<<(uint(b)%32)
*_i32(a,uint32(d+aQ))=o+aZ
a0=(aZ|aR)<<(uint(b)%32)
*_i32(a,uint32(d+aS))=o+a0
a1=a0|aT
*_i32(a,uint32(d+aU))=o+a1<<(uint(b)%32)
N=a1
O=o+aV<<(uint(b)%32)
P=i+9
Q=10
}
}
*_i32(a,uint32(l0)+32)=Q+i
a2=2
a3=P<<(uint(a2)%32)
*_i32(a,uint32(d+a3))=O+N<<(uint(a2)%32)
*_i32(a,uint32(a3+e))=l3&1
if l4!=0{}else{a4=l1+l2<<2
bL= *_i32(a,uint32(a4)+uint32(_consts[187]))
a5=bL-1
*_i32(a,uint32(a4)+uint32(_consts[187]))=a5
if a5!=0{}else{R=0
j= *_i32(a,uint32(l1)+uint32(_consts[188]))
*_i32(a,uint32(l1+l2<<2)+uint32(_consts[187]))=j
bM=int32(*_u16(a,uint32(l1)))
a6=4
a7=int32(uint32(bM)>>(uint(a6)%32))
a8=127
a9=int32(*_u8(a,uint32(a7^a8)+uint32(_consts[189])))
bN=int32(*_u16(a,uint32(l1)+2))
ba=int32(uint32(bN)>>(uint(a6)%32))
bO=int32(*_u8(a,uint32(ba^a8)+uint32(_consts[189])))
h=l1+l2*1088+1028
if j==R{g=R
}else{bP=int32(*_u8(a,uint32(ba)+uint32(_consts[189])))
k=bP+a9
bb=8
if uint32(bb)<=uint32(j){f=bb
}else{f=j
}
bQ=int32(*_u8(a,uint32(a7)+uint32(_consts[189])))
bc=4
t=R
for{u=t|8
bd=0
for{bR=int32(*_u16(a,uint32(l1+l2<<(uint(bc)%32)+bc+u&-2)))
S=1
bS=int32(*_u8(a,uint32(int32(uint32(bR^(0-u&S)&2032)>>4))+uint32(_consts[189])))
be=bd+bS
bf=int32(uint32(u)>>(uint(S)%32))
if bf!=S{u=bf
bd=be
continue
}
break
break
}
*_i32(a,uint32(h+t<<2))=be+bQ
bg=t+1
if bg!=f{t=bg
continue
}
break
break
}
if uint32(j)<9{g=f
}else{bh=16
if uint32(bh)<=uint32(j){c=bh
}else{c=j
}
l=l1+l2<<4+260
v=f
bi=0
for{bT=int32(*_u16(a,uint32(l+v&-2)))
T=1
bU=int32(*_u8(a,uint32(int32(uint32(bT^(0-v&T)&2032)>>4))+uint32(_consts[189])))
bj=bi+bU
bk=int32(uint32(v)>>(uint(T)%32))
if bk!=T{v=bk
bi=bj
continue
}
break
break
}
*_i32(a,uint32(h+f<<2))=bj+k
U=f+1
if U==c{g=c
}else{w=U
bl=0
for{bV=int32(*_u16(a,uint32(l+w&-2)))
V=1
bW=int32(*_u8(a,uint32(int32(uint32(bV^(0-w&V)&2032)>>4))+uint32(_consts[189])))
bm=bl+bW
bn=int32(uint32(w)>>(uint(V)%32))
if bn!=V{w=bn
bl=bm
continue
}
break
break
}
bo=2
*_i32(a,uint32(h+U<<(uint(bo)%32)))=bm+k
W=f+bo
if W==c{g=c
}else{x=W
bp=0
for{bX=int32(*_u16(a,uint32(l+x&-2)))
X=1
bY=int32(*_u8(a,uint32(int32(uint32(bX^(0-x&X)&2032)>>4))+uint32(_consts[189])))
bq=bp+bY
br=int32(uint32(x)>>(uint(X)%32))
if br!=X{x=br
bp=bq
continue
}
break
break
}
*_i32(a,uint32(h+W<<2))=bq+k
Y=f+3
if Y==c{g=c
}else{y=Y
bs=0
for{bZ=int32(*_u16(a,uint32(l+y&-2)))
Z=1
b0=int32(*_u8(a,uint32(int32(uint32(bZ^(0-y&Z)&2032)>>4))+uint32(_consts[189])))
bt=bs+b0
bu=int32(uint32(y)>>(uint(Z)%32))
if bu!=Z{y=bu
bs=bt
continue
}
break
break
}
*_i32(a,uint32(h+Y<<2))=bt+k
aa=f+4
if aa==c{g=c
}else{z=aa
bv=0
for{b1=int32(*_u16(a,uint32(l+z&-2)))
ab=1
b2=int32(*_u8(a,uint32(int32(uint32(b1^(0-z&ab)&2032)>>4))+uint32(_consts[189])))
bw=bv+b2
bx=int32(uint32(z)>>(uint(ab)%32))
if bx!=ab{z=bx
bv=bw
continue
}
break
break
}
*_i32(a,uint32(h+aa<<2))=bw+k
ac=f+5
if ac==c{g=c
}else{A=ac
by=0
for{b3=int32(*_u16(a,uint32(l+A&-2)))
ad=1
b4=int32(*_u8(a,uint32(int32(uint32(b3^(0-A&ad)&2032)>>4))+uint32(_consts[189])))
bz=by+b4
bA=int32(uint32(A)>>(uint(ad)%32))
if bA!=ad{A=bA
by=bz
continue
}
break
break
}
*_i32(a,uint32(h+ac<<2))=bz+k
ae=f+6
if ae==c{g=c
}else{B=ae
bB=0
for{b5=int32(*_u16(a,uint32(l+B&-2)))
af=1
b6=int32(*_u8(a,uint32(int32(uint32(b5^(0-B&af)&2032)>>4))+uint32(_consts[189])))
bC=bB+b6
bD=int32(uint32(B)>>(uint(af)%32))
if bD!=af{B=bD
bB=bC
continue
}
break
break
}
*_i32(a,uint32(h+ae<<2))=bC+k
ag=f+7
if ag==c{g=c
}else{C=ag
bE=0
for{b7=int32(*_u16(a,uint32(l+C&-2)))
ah=1
b8=int32(*_u8(a,uint32(int32(uint32(b7^(0-C&ah)&2032)>>4))+uint32(_consts[189])))
bF=bE+b8
bG=int32(uint32(C)>>(uint(ah)%32))
if bG!=ah{C=bG
bE=bF
continue
}
break
break
}
*_i32(a,uint32(h+ag<<2))=bF+k
g=c
}
}
}
}
}
}
}
}
}
if uint32(g)<uint32(j){D=g
for{E=D+240
bH=0
for{b9=int32(*_u16(a,uint32(l1+516+E&-2)))
ai=1
ca=int32(*_u8(a,uint32(int32(uint32(b9^(0-E&ai)&2032)>>4))+uint32(_consts[189])))
bI=bH+ca
bJ=int32(uint32(E)>>(uint(ai)%32))
if bJ!=ai{E=bJ
bH=bI
continue
}
break
break
}
*_i32(a,uint32(h+D<<2))=bI+(a9+bO)
bK=D+1
if bK!=j{D=bK
continue
}
break
break
}
}else{}
}
}
return
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
