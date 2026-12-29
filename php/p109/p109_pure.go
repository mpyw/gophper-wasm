//go:build !arm64 && !amd64

package p109
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p108"
"math"
"unsafe"
)
func Fn936(m*base.Module,l0 int32)int32{a:=m.M
var w,ba,bb,bc,b,j,O,P,h,i,aq,C,Q,o,k,bd int32
var be,bf,R,bg,ar,bh,S,z,as,bi,at,bj,bk,bl,bm,bn int32
var bo,bp,bq,br,bs,bt,au,av,T,U,D,V,aw,bu,bv,ax int32
var ay,az,c,d,g,e,n,bw,E,F,bx,by,aA,aB,G,bz int32
var l,bA,W,bB,bC,bD,bE,bF,aC,bG,bH,aD,X,bI,x,Y int32
var bJ,aE,Z,aF,H,I,aG,bK,bL,aH,aa,aI,ab,ac,aJ,aK int32
var bM,bN,J,aL,bO,K,aM,aN,bP,ad,aO,bQ,bR,p,ae,L int32
var aP,aQ,bS,bT,bU,aR,aS,aT,aU,af,aV,ag,ah,aW,A,aX int32
var B,bV,bW,ai,bX,bY,bZ,b0,b1,b2,b3,aY,b4,b5,aZ,a0 int32
var b6,b7,b8,s,t,q,u,aj,ak,y,b9,ca,al,cb,a1,cc int32
var a2,cd,ce,cf,cg,a3,a4,am,a5,a6,ch,an,ci,cj,ck,cl int32
var cm,cn,a7 int32
var N,r,ao,f,a8,co,a9,cp,cq,ap,cr,cs,v,ct,cu,cv int64
_,_,_=bs,bu,cp
w=0
ba=m.G0
bb=m.G4
if ba-bb<65536{goto s
}
bc=m.G0
b=bc-400
m.G0=b
j=l0+28
O=w
P=w
h=w
i=w
N=0
aq= -1
C=w
Q=w
t:switch aq-1{case 0:az=O
c=P
d=h
g=i
f=N
e=C
n=Q
goto f
case 1:T=O
U=P
D=i
ao=N
V=C
goto g
default:}
*_i32(a,uint32(b)+368)=h
*_i32(a,uint32(b)+376)=i
*_i32(a,uint32(b)+380)=C
*_i64(a,uint32(b)+384)=N
o=Q&1
*_u8(a,uint32(b)+375)=uint8(o)
k= *(*int32)(unsafe.Add(a,_consts[0]))
*_i32(a,uint32(b)+396)=k
r=Fn934(m)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
*_i32(a,uint32(b)+368)=h
*_i32(a,uint32(b)+376)=i
*_i64(a,uint32(b)+384)=r
*_i32(a,uint32(b)+396)=k
*_u8(a,uint32(b)+375)=uint8(o)
*_i32(a,uint32(b)+380)=j
be= *_i32(a,uint32(l0)+28)
bf= *_i32(a,uint32(be)+8)
if 0<bf{goto h
}
u:bo= *(*int32)(unsafe.Add(a,_consts[1]))
if bo!=0{goto i
}
*_i32(a,uint32(b)+368)=h
*_i32(a,uint32(b)+376)=i
*_i32(a,uint32(b)+380)=j
*_i64(a,uint32(b)+384)=r
*_u8(a,uint32(b)+375)=uint8(o)
*_i32(a,uint32(b)+396)=k
bp= *_i32(a,uint32(k))
bq=Fn877(m,bp)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if bq!=0{goto i
}
a7=0
v:m.G0=b+400
return a7
s:base.Wasm_trap_unreachable()
for{}
w:base.Wasm_trap_unreachable()
for{}
j:goto w
a:cg=int32(m.ExcTag)
cu=int64(m.ExcVals[0])
m.ExcPending=0
if cg==0{goto x
}
m.ExcPending=1
y:return 0
b: *_i32(a,uint32(b)+368)=t
*_i32(a,uint32(b)+376)=q
*_i32(a,uint32(b)+380)=u
*_i64(a,uint32(b)+384)=v
*_i32(a,uint32(b)+396)=s
y=aj&1
*_u8(a,uint32(b)+375)=uint8(y)
b9= *_i32(a,uint32(l0)+32)
ca= *_i32(a,uint32(b9)+8)
if 0<ca{goto k
}
z: *(*int32)(unsafe.Add(a,_consts[2]))=q
if y!=0{a7=ak
goto v
}
*_i32(a,uint32(b)+368)=t
*_i32(a,uint32(b)+376)=q
*_i32(a,uint32(b)+380)=u
*_i64(a,uint32(b)+384)=v
*_i32(a,uint32(b)+396)=s
*_u8(a,uint32(b)+375)=uint8(y)
Fn13860(m)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
goto j
A: *(*int32)(unsafe.Add(a,_consts[2]))=D
s=U
t=h
q=D
v=ao
u=V
aj=aw
ak=0
goto b
f:if az==0{goto B
}
aZ=0
*_i32(a,uint32(l0)+36)=aZ
*(*int32)(unsafe.Add(a,_consts[2]))=d
*_i32(a,uint32(b)+368)=d
*_i32(a,uint32(b)+376)=g
*_i32(a,uint32(b)+380)=e
*_i64(a,uint32(b)+384)=f
*_i32(a,uint32(b)+396)=c
a0=n&1
*_u8(a,uint32(b)+375)=uint8(a0)
b6= *(*int32)(unsafe.Add(a,_consts[1]))
if b6==aZ{goto C
}
D: *(*int32)(unsafe.Add(a,_consts[2]))=d
*_i32(a,uint32(b)+368)=d
*_i32(a,uint32(b)+376)=g
*_i32(a,uint32(b)+380)=e
*_i64(a,uint32(b)+384)=f
*_i32(a,uint32(b)+396)=c
*_u8(a,uint32(b)+375)=uint8(a0)
Fn13860(m)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
goto j
g:aw=base.B2i32(T==0)
if T!=0{goto A
}
bu=28089328
bv= *(*int32)(unsafe.Add(a,_consts[2]))
*(*int32)(unsafe.Add(a,_consts[2]))=b+16
ax=b+16
ay=b+12
if ay==0{goto E
}
*_i32(a,uint32(ax)+4)=1
*_i32(a,uint32(ax))=ay
az=0
c=U
d=bv
g=D
f=ao
e=V
n=aw
goto f
h: *_i32(a,uint32(b)+368)=h
*_i32(a,uint32(b)+376)=i
*_i64(a,uint32(b)+384)=r
*_i32(a,uint32(b)+396)=k
*_u8(a,uint32(b)+375)=uint8(o)
*_i32(a,uint32(b)+380)=j
R= *_i32(a,uint32(j))
bg= *_i32(a,uint32(R)+8)
ar=bg-1
*_i32(a,uint32(R)+8)=ar
bh= *_i32(a,uint32(R))
S= *_i32(a,uint32(bh+ar<<2))
z= *_i32(a,uint32(S))
as= *_i32(a,uint32(z)+4)
if as&64!=0{goto c
}
bi= *_i32(a,uint32(z))
at=bi-1
*_i32(a,uint32(z))=at
if at!=0{goto c
}
if as&128!=0{goto F
}
*_i32(a,uint32(b)+368)=h
*_i32(a,uint32(b)+376)=i
*_i32(a,uint32(b)+380)=j
*_i64(a,uint32(b)+384)=r
*_i32(a,uint32(b)+396)=k
*_u8(a,uint32(b)+375)=uint8(o)
Fn11415(m,z)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
c: *_i32(a,uint32(b)+368)=h
*_i32(a,uint32(b)+376)=i
*_i32(a,uint32(b)+380)=j
*_i64(a,uint32(b)+384)=r
*_i32(a,uint32(b)+396)=k
*_u8(a,uint32(b)+375)=uint8(o)
Fn13803(m,S+8)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
*_i32(a,uint32(b)+368)=h
*_i32(a,uint32(b)+376)=i
*_i32(a,uint32(b)+380)=j
*_i64(a,uint32(b)+384)=r
*_i32(a,uint32(b)+396)=k
*_u8(a,uint32(b)+375)=uint8(o)
Fn11415(m,S)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
*_i32(a,uint32(b)+368)=h
*_i32(a,uint32(b)+376)=i
*_i64(a,uint32(b)+384)=r
*_i32(a,uint32(b)+396)=k
*_u8(a,uint32(b)+375)=uint8(o)
*_i32(a,uint32(b)+380)=j
bm= *_i32(a,uint32(j))
bn= *_i32(a,uint32(bm)+8)
if 0<bn{goto h
}
goto u
F:Fn38023(m,z)
a=m.M
goto c
i:bs=28089328
bt= *(*int32)(unsafe.Add(a,_consts[2]))
*(*int32)(unsafe.Add(a,_consts[2]))=b+192
au=b+192
av=b+12
if av!=0{*_i32(a,uint32(au)+4)=2
*_i32(a,uint32(au))=av
T=0
U=k
D=bt
ao=r
V=j
goto g
}
base.Wasm_trap_unreachable()
for{}
E:base.Wasm_trap_unreachable()
for{}
B:bw= *_i32(a,uint32(l0)+20)
E=bw
F=0
G:bx= *_i32(a,uint32(c)+16)
if uint32(E)<uint32(bx){goto H
}
ad=F
I:aO=0
*_i32(a,uint32(l0)+36)=aO
bQ= *(*int32)(unsafe.Add(a,_consts[1]))
if bQ==aO{goto J
}
K: *(*int32)(unsafe.Add(a,_consts[2]))=d
*_i32(a,uint32(b)+368)=d
*_i32(a,uint32(b)+376)=g
*_i32(a,uint32(b)+380)=e
*_i64(a,uint32(b)+384)=f
*_i32(a,uint32(b)+396)=c
B=n&1
*_u8(a,uint32(b)+375)=uint8(B)
bV= *_i32(a,uint32(l0)+32)
bW= *_i32(a,uint32(bV)+8)
if bW<=0{s=c
t=d
q=g
v=f
u=e
aj=n
ak=ad
goto b
}
ai=0
L:bX= *_i32(a,uint32(e))
*_i32(a,uint32(b)+368)=d
*_u8(a,uint32(b)+375)=uint8(B)
*_i32(a,uint32(b)+376)=g
*_i32(a,uint32(b)+380)=e
*_i64(a,uint32(b)+384)=f
*_i32(a,uint32(b)+396)=c
bY= *_i32(a,uint32(l0)+32)
bZ= *_i32(a,uint32(bY))
b0= *_i32(a,uint32(bZ+ai<<2))
*_i32(a,uint32(b)+368)=d
*_i32(a,uint32(b)+376)=g
*_i32(a,uint32(b)+380)=e
*_i64(a,uint32(b)+384)=f
*_i32(a,uint32(b)+396)=c
*_u8(a,uint32(b)+375)=uint8(B)
b1=Fn938(m,l0,b0)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
*_i32(a,uint32(b)+368)=d
*_i32(a,uint32(b)+376)=g
*_i32(a,uint32(b)+380)=e
*_i64(a,uint32(b)+384)=f
*_i32(a,uint32(b)+396)=c
*_u8(a,uint32(b)+375)=uint8(B)
Fn928(m,bX,b1)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
*_i32(a,uint32(b)+368)=d
*_i32(a,uint32(b)+376)=g
*_i32(a,uint32(b)+380)=e
*_i64(a,uint32(b)+384)=f
*_i32(a,uint32(b)+396)=c
*_u8(a,uint32(b)+375)=uint8(B)
aY=ai+1
b4= *_i32(a,uint32(l0)+32)
b5= *_i32(a,uint32(b4)+8)
if aY<b5{ai=aY
goto L
}
s=c
t=d
q=g
v=f
u=e
aj=n
ak=ad
goto b
H:by= *_i32(a,uint32(c)+4)
aA= *_i32(a,uint32(by+E<<2))
if aA!=0{goto M
}
K=F
aM=E
N:aN=aM+1
*_i32(a,uint32(l0)+20)=aN
bP= *_i32(a,uint32(l0)+24)
if uint32(K)<=uint32(bP){E=aN
F=K
goto G
}
ad=K
goto I
M:aB=aA
G=F
O:bz= *_i32(a,uint32(c))
l=aB+bz
a8= *_i64(a,uint32(l)+8)
if a8!=0{goto P
}
Q:bA= *_i32(a,uint32(l0)+48)
if bA!=0{goto R
}
aD=1
S:X= *_i32(a,uint32(l0)+52)
if X!=0{goto T
}
aJ=aD
U:if aJ==0{J=G
goto l
}
*_i32(a,uint32(b)+368)=d
*_i32(a,uint32(b)+376)=g
*_i32(a,uint32(b)+380)=e
*_i64(a,uint32(b)+384)=f
*_i32(a,uint32(b)+396)=c
aK=n&1
*_u8(a,uint32(b)+375)=uint8(aK)
bM= *_i32(a,uint32(l0)+32)
Fn928(m,bM,l)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
*_i32(a,uint32(b)+368)=d
*_i32(a,uint32(b)+376)=g
*_i32(a,uint32(b)+380)=e
*_i64(a,uint32(b)+384)=f
*_i32(a,uint32(b)+396)=c
*_u8(a,uint32(b)+375)=uint8(aK)
cs= *_i64(a,uint32(l)+16)
*_i64(a,uint32(l)+16)=cs+1
J=G+1
l:aL= *_i32(a,uint32(l))
if aL!=0{aB=aL
G=J
goto O
}
bO= *_i32(a,uint32(l0)+20)
K=J
aM=bO
goto N
P:co= *_i64(a,uint32(l)+32)
if co+a8<f{J=G
goto l
}
goto Q
R: *_i32(a,uint32(b)+368)=d
*_i32(a,uint32(b)+376)=g
*_i32(a,uint32(b)+380)=e
*_i64(a,uint32(b)+384)=f
*_i32(a,uint32(b)+396)=c
W=n&1
*_u8(a,uint32(b)+375)=uint8(W)
bB= *_i32(a,uint32(l0)+40)
bC= *_i32(a,uint32(bB))
*_i32(a,uint32(b)+368)=d
*_i32(a,uint32(b)+376)=g
*_i32(a,uint32(b)+380)=e
*_i64(a,uint32(b)+384)=f
*_i32(a,uint32(b)+396)=c
*_u8(a,uint32(b)+375)=uint8(W)
bD= *_i32(a,uint32(l0)+44)
bE= *_i32(a,uint32(l)+104)
bF= *(*int32)(unsafe.Add(a,_consts[3]))
*_i32(a,uint32(b)+368)=d
*_i32(a,uint32(b)+376)=g
*_i32(a,uint32(b)+380)=e
*_i64(a,uint32(b)+384)=f
*_i32(a,uint32(b)+396)=c
*_u8(a,uint32(b)+375)=uint8(W)
aC=0
bG=Fn675(m,bC,l+108,bE,aC,aC,bD,bF)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
aD=int32(uint32(bG^-1)>>31)
goto S
T: *_i32(a,uint32(b)+368)=d
*_i32(a,uint32(b)+376)=g
*_i32(a,uint32(b)+380)=e
*_i64(a,uint32(b)+384)=f
*_i32(a,uint32(b)+396)=c
bI=n&1
*_u8(a,uint32(b)+375)=uint8(bI)
x=l+88
a9= *_i64(a,uint32(x)+8)
if a9==0{goto V
}
ap=a9
W:Y= *_i32(a,uint32(X)+16)
bJ= *_i32(a,uint32(X)+12)
aE= *_i32(a,uint32(Y+(bJ|base.I32_wrap_i64(ap))<<2))
if aE== -1{goto X
}
Z=aE+Y
aF= *_i32(a,uint32(Z)+24)
if aF==x{ab=Z
goto m
}
H=Z
I=aF
Y:cr= *_i64(a,uint32(H)+16)
if cr!=ap{goto d
}
if I==0{goto d
}
aG= *_i32(a,uint32(I)+16)
bK= *_i32(a,uint32(x)+16)
if aG!=bK{goto d
}
bL=Fn37983(m,I+20,l+108,aG)
a=m.M
if bL==0{ab=H
goto m
}
d:aH= *_i32(a,uint32(H)+12)
if aH== -1{goto Z
}
aa=aH+Y
aI= *_i32(a,uint32(aa)+24)
if aI!=x{H=aa
I=aI
goto Y
}
ab=aa
m:ac=ab
n:aJ=base.B2i32(ac!=0)
goto U
V:cp=Fn13772(m,x)
a=m.M
cq= *_i64(a,uint32(x)+8)
ap=cq
goto W
X:ac=0
goto n
Z:ac=0
goto n
J:bR=n&1
*_u8(a,uint32(b)+375)=uint8(bR)
p= *_i32(a,uint32(c))
*_i32(a,uint32(b)+368)=d
*_i32(a,uint32(b)+376)=g
*_i32(a,uint32(b)+380)=e
*_i64(a,uint32(b)+384)=f
*_i32(a,uint32(b)+396)=c
ae=0
L= *_i32(a,uint32(p))
aP=L&128
aQ=L&15
if aQ==ae{ag=ae
ah=ae
goto e
}
bS=28255056
bT= *(*int32)(unsafe.Add(a,_consts[4]))
if bT!=bS{goto aa
}
ab:bU= *(*int32)(unsafe.Add(a,_consts[5]))
aR= *_i32(a,uint32(p)+4)
if bU!=aR&1073741823{goto o
}
if L&3!=1{goto p
}
aS= *_i32(a,uint32(p)+20)
if aS==0{goto p
}
*_i32(a,uint32(p)+20)=aS-1
ac:goto K
o:goto ac
e:aW=p+4
ad:A= *_i32(a,uint32(aW))
if A==A{goto ae
}
aX=A
af: *_i32(a,uint32(aW))=aX
if A!=A{goto ad
}
if aQ==0{goto q
}
if aP==0{goto q
}
*_i32(a,uint32(ah)+80)=0
q:goto o
aa:Fn37797(m)
a=m.M
goto ab
p:if aP!=0{goto ag
}
ah:aT=aR<<1&(L<<29)>>31&2147483647
aU= *_i32(a,uint32(p)+12)
af= *_i32(a,uint32(p)+16)
*_i32(a,uint32(aU))=af
aV=28255056
if af==28255128{ag=aT
ah=aV
goto e
}
*_i32(a,uint32(af-4))=aU
ag=aT
ah=aV
goto e
ag: *(*int32)(unsafe.Add(a,_consts[6]))=p+16
goto ah
ae:aX=ag
goto af
C:b7= *_i32(a,uint32(c))
Fn37808(m,b7)
a=m.M
goto D
k: *_i32(a,uint32(b)+368)=t
*_i32(a,uint32(b)+376)=q
*_i32(a,uint32(b)+380)=u
*_i64(a,uint32(b)+384)=v
*_i32(a,uint32(b)+396)=s
*_u8(a,uint32(b)+375)=uint8(y)
al= *_i32(a,uint32(l0)+32)
cb= *_i32(a,uint32(al)+8)
a1=cb-1
*_i32(a,uint32(al)+8)=a1
cc= *_i32(a,uint32(al))
a2= *_i32(a,uint32(cc+a1<<2))
*_i32(a,uint32(b)+368)=t
*_i32(a,uint32(b)+376)=q
*_i32(a,uint32(b)+380)=u
*_i64(a,uint32(b)+384)=v
*_i32(a,uint32(b)+396)=s
*_u8(a,uint32(b)+375)=uint8(y)
ct= *_i64(a,uint32(a2)+16)
*_i64(a,uint32(a2)+16)=ct-1
*_i32(a,uint32(b)+368)=t
*_i32(a,uint32(b)+376)=q
*_i32(a,uint32(b)+380)=u
*_i64(a,uint32(b)+384)=v
*_i32(a,uint32(b)+396)=s
*_u8(a,uint32(b)+375)=uint8(y)
cd= *_i32(a,uint32(l0)+32)
ce= *_i32(a,uint32(cd)+8)
if 0<ce{goto k
}
goto z
x:a3=int32(cu)
m.G0=b
a4= *_i32(a,uint32(a3+4))
am= *_i32(a,uint32(a3))
a5=b+12
a6= *_i32(a,uint32(am)+4)
if a6==0{goto r
}
if a5==0{goto r
}
ch= *_i32(a,uint32(am))
if ch==a5{goto ai
}
an=0
aj:if an!=0{goto ak
}
Fn14365(m,am,a4)
a=m.M
cn=m.ExcPending
if cn!=0{goto y
}
base.Wasm_trap_unreachable()
for{}
r:base.Wasm_trap_unreachable()
for{}
ai:an=a6
goto aj
ak:ci= *_i32(a,uint32(b)+396)
cv= *_i64(a,uint32(b)+384)
cj= *_i32(a,uint32(b)+380)
ck= *_i32(a,uint32(b)+376)
cl=int32(*_u8(a,uint32(b)+375))
cm= *_i32(a,uint32(b)+368)
O=a4
P=ci
h=cm
i=ck
N=cv
aq=an
C=cj
Q=cl
goto t
}
func Fn1149(m*base.Module,l0 int32,l1 int32){a:=m.M
var aU,b,aa,q,aV,ab,aW,ac,aX,aY,aZ,ad,r,a0,ae,a1 int32
var af,a2,a3,a4,s,t,a5,u,a6,ag,a7,v,a8,ah,a9,ba int32
var bb,bc,c,f,bd,be,bf,bg,bh,bi,bj,ai,bk,aj,w,bl int32
var x,bm,o,bn,d,bo,ak,bp,al,y,bq,z,br,p,bs,e int32
var bt,am,bu,an,A,bv,B,bw,bx,by,bz,bA,bB,bC,bD,bE int32
var bF,bG,bH,bI,bJ,ao,g,C,bK,ap,bL,aq,D,bM,E,bN int32
var bO,bP,bQ,bR,ar,h,F,bS,as,bT,at,G,bU,H,bV,bW int32
var bX,bY,bZ,au,i,I,b0,av,b1,aw,J,b2,K,b3,b4,b5 int32
var b6,b7,ax,j,L,b8,ay,b9,az,N,ca,O,cb,cc,cd,ce int32
var cf,aA,k,P,cg,aB,ch,aC,Q,ci,R,cj,ck,cl,cm,cn int32
var aD,l,S,co,aE,cp,aF,T,cq,U,cr,cs,ct,cu,cv,aG int32
var n,V,cw,aH,cx,aI,W,cy,X,cz,cA,cB,cC,Y,cD,aJ int32
var cE,cF,cG,cH,cI,cJ,Z,cK int32
var cL,cM,cN,cO,cP,cQ,cR,cS,cT,aK,cU,aL,cV,aM,cW,aN int64
var cX,aO,cY,aP,cZ,aQ,c0,aR,c1,aS,c2,aT int64
_,_,_,_,_,_,_,_,_,_,_=by,bB,bE,bH,bP,bX,b5,cd,cl,ct,cB
aU=m.G0
b=aU-176
m.G0=b
aa= *_i32(a,uint32(l1)+8)
q=aa+40
aV=int32(*_u8(a,uint32(aa)+48))
if aV!=0{goto l
}
m:ac= *_i32(a,uint32(l0)+8)
cL= *_i64(a,uint32(q)+8)
*_i64(a,uint32(ac)+48)=cL
cM= *_i64(a,uint32(q))
*_i64(a,uint32(ac)+40)=cM
aX= *_i32(a,uint32(l0)+8)
aY= *_i32(a,uint32(l1)+8)
aZ= *_i32(a,uint32(aY)+32)
*_i32(a,uint32(aX)+32)=aZ
ad= *_i32(a,uint32(l1)+16)
r=ad+32
a0=int32(*_u8(a,uint32(ad)+40))
if a0!=0{goto n
}
o:af= *_i32(a,uint32(l0)+16)
cN= *_i64(a,uint32(r)+8)
*_i64(a,uint32(af)+40)=cN
cO= *_i64(a,uint32(r))
*_i64(a,uint32(af)+32)=cO
a2= *_i32(a,uint32(l0)+16)
a3= *_i32(a,uint32(l1)+16)
a4= *_i32(a,uint32(a3)+28)
*_i32(a,uint32(a2)+28)=a4
s= *_i32(a,uint32(l0)+12)
t= *_i32(a,uint32(l1)+12)
a5= *_i32(a,uint32(t)+32)
*_i32(a,uint32(s)+32)=a5
u=t+40
a6=int32(*_u8(a,uint32(t)+48))
if a6!=0{goto p
}
q:cP= *_i64(a,uint32(u)+8)
*_i64(a,uint32(s)+48)=cP
cQ= *_i64(a,uint32(u))
*_i64(a,uint32(s)+40)=cQ
v=l1+24
a8=int32(*_u8(a,uint32(l1)+32))
if a8!=0{goto r
}
s:cR= *_i64(a,uint32(v)+8)
*_i64(a,uint32(l0)+32)=cR
cS= *_i64(a,uint32(v))
*_i64(a,uint32(l0)+24)=cS
ba= *_i32(a,uint32(l0)+8)
bb= *_i32(a,uint32(l1)+8)
bc= *_i32(a,uint32(bb)+20)
*_i32(a,uint32(ba)+20)=bc
c= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(l1)+16)
bd= *_i32(a,uint32(f)+20)
*_i32(a,uint32(c)+20)=bd
be= *_i32(a,uint32(f)+24)
*_i32(a,uint32(c)+24)=be
bf= *_i32(a,uint32(l0)+12)
bg= *_i32(a,uint32(l1)+12)
bh= *_i32(a,uint32(bg)+20)
*_i32(a,uint32(bf)+20)=bh
bi= *_i32(a,uint32(f))
if bi==0{goto b
}
bj= *_i32(a,uint32(f)+16)
*_i32(a,uint32(c)+16)=bj
cT= *_i64(a,uint32(f)+8)
*_i64(a,uint32(c)+8)=cT
aK= *_i64(a,uint32(f))
*_i64(a,uint32(c))=aK
if base.I32_wrap_i64(aK)==28090144{goto t
}
u:w= *_i32(a,uint32(c)+12)
if w!=0{goto v
}
w:x= *_i32(a,uint32(c)+16)
if x==0{goto b
}
bm= *_i32(a,uint32(x))
*_i32(a,uint32(x))=bm+1
b:o= *_i32(a,uint32(l1)+8)
bn= *_i32(a,uint32(o))
if bn==0{goto c
}
d= *_i32(a,uint32(l0)+8)
bo= *_i32(a,uint32(o)+16)
*_i32(a,uint32(d)+16)=bo
cU= *_i64(a,uint32(o)+8)
*_i64(a,uint32(d)+8)=cU
aL= *_i64(a,uint32(o))
*_i64(a,uint32(d))=aL
if base.I32_wrap_i64(aL)==28090144{goto x
}
y:y= *_i32(a,uint32(d)+12)
if y!=0{goto z
}
A:z= *_i32(a,uint32(d)+16)
if z==0{goto c
}
br= *_i32(a,uint32(z))
*_i32(a,uint32(z))=br+1
c:p= *_i32(a,uint32(l1)+12)
bs= *_i32(a,uint32(p))
if bs==0{goto d
}
e= *_i32(a,uint32(l0)+12)
bt= *_i32(a,uint32(p)+16)
*_i32(a,uint32(e)+16)=bt
cV= *_i64(a,uint32(p)+8)
*_i64(a,uint32(e)+8)=cV
aM= *_i64(a,uint32(p))
*_i64(a,uint32(e))=aM
if base.I32_wrap_i64(aM)==28090144{goto B
}
C:A= *_i32(a,uint32(e)+12)
if A!=0{goto D
}
E:B= *_i32(a,uint32(e)+16)
if B==0{goto d
}
bw= *_i32(a,uint32(B))
*_i32(a,uint32(B))=bw+1
d:bx= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+160)=l0+192
by=Fn25061(m,bx,10010,b+160)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
bA= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+144)=l0
bB=Fn25061(m,bA,10001,b+144)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
bD= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+128)=l0
bE=Fn25061(m,bD,10009,b+128)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
bG= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+112)=l0
bH=Fn25061(m,bG,10029,b+112)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
bJ= *_i32(a,uint32(l1)+40)
if bJ==0{goto e
}
ao=40
g=l0+ao
C=l1+ao
bK= *_i32(a,uint32(C)+16)
*_i32(a,uint32(g)+16)=bK
cW= *_i64(a,uint32(C)+8)
*_i64(a,uint32(g)+8)=cW
aN= *_i64(a,uint32(C))
*_i64(a,uint32(g))=aN
if base.I32_wrap_i64(aN)==28090144{goto F
}
G:D= *_i32(a,uint32(l0)+52)
if D!=0{goto H
}
I:E= *_i32(a,uint32(l0)+56)
if E==0{goto e
}
bN= *_i32(a,uint32(E))
*_i32(a,uint32(E))=bN+1
e:bO= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+96)=l0
bP=Fn25061(m,bO,10168,b+96)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
bR= *_i32(a,uint32(l1)+60)
if bR==0{goto f
}
ar=60
h=l0+ar
F=l1+ar
bS= *_i32(a,uint32(F)+16)
*_i32(a,uint32(h)+16)=bS
cX= *_i64(a,uint32(F)+8)
*_i64(a,uint32(h)+8)=cX
aO= *_i64(a,uint32(F))
*_i64(a,uint32(h))=aO
if base.I32_wrap_i64(aO)==28090144{goto J
}
K:G= *_i32(a,uint32(l0)+72)
if G!=0{goto L
}
M:H= *_i32(a,uint32(l0)+76)
if H==0{goto f
}
bV= *_i32(a,uint32(H))
*_i32(a,uint32(H))=bV+1
f:bW= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+80)=l0
bX=Fn25061(m,bW,10057,b+80)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
bZ= *_i32(a,uint32(l1)+80)
if bZ==0{goto g
}
au=80
i=l0+au
I=l1+au
b0= *_i32(a,uint32(I)+16)
*_i32(a,uint32(i)+16)=b0
cY= *_i64(a,uint32(I)+8)
*_i64(a,uint32(i)+8)=cY
aP= *_i64(a,uint32(I))
*_i64(a,uint32(i))=aP
if base.I32_wrap_i64(aP)==28090144{goto N
}
O:J= *_i32(a,uint32(l0)+92)
if J!=0{goto P
}
Q:K= *_i32(a,uint32(l0)+96)
if K==0{goto g
}
b3= *_i32(a,uint32(K))
*_i32(a,uint32(K))=b3+1
g:b4= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+64)=l0
b5=Fn25061(m,b4,10057,b- -64)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
b7= *_i32(a,uint32(l1)+100)
if b7==0{goto h
}
ax=100
j=l0+ax
L=l1+ax
b8= *_i32(a,uint32(L)+16)
*_i32(a,uint32(j)+16)=b8
cZ= *_i64(a,uint32(L)+8)
*_i64(a,uint32(j)+8)=cZ
aQ= *_i64(a,uint32(L))
*_i64(a,uint32(j))=aQ
if base.I32_wrap_i64(aQ)==28090144{goto R
}
S:N= *_i32(a,uint32(l0)+112)
if N!=0{goto T
}
U:O= *_i32(a,uint32(l0)+116)
if O==0{goto h
}
cb= *_i32(a,uint32(O))
*_i32(a,uint32(O))=cb+1
h:cc= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+48)=l0
cd=Fn25061(m,cc,10202,b+48)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
cf= *_i32(a,uint32(l1)+120)
if cf==0{goto i
}
aA=120
k=l0+aA
P=l1+aA
cg= *_i32(a,uint32(P)+16)
*_i32(a,uint32(k)+16)=cg
c0= *_i64(a,uint32(P)+8)
*_i64(a,uint32(k)+8)=c0
aR= *_i64(a,uint32(P))
*_i64(a,uint32(k))=aR
if base.I32_wrap_i64(aR)==28090144{goto V
}
W:Q= *_i32(a,uint32(l0)+132)
if Q!=0{goto X
}
Y:R= *_i32(a,uint32(l0)+136)
if R==0{goto i
}
cj= *_i32(a,uint32(R))
*_i32(a,uint32(R))=cj+1
i:ck= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+32)=l0
cl=Fn25061(m,ck,10095,b+32)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
cn= *_i32(a,uint32(l1)+140)
if cn==0{goto j
}
aD=140
l=l0+aD
S=l1+aD
co= *_i32(a,uint32(S)+16)
*_i32(a,uint32(l)+16)=co
c1= *_i64(a,uint32(S)+8)
*_i64(a,uint32(l)+8)=c1
aS= *_i64(a,uint32(S))
*_i64(a,uint32(l))=aS
if base.I32_wrap_i64(aS)==28090144{goto Z
}
aa:T= *_i32(a,uint32(l0)+152)
if T!=0{goto ab
}
ac:U= *_i32(a,uint32(l0)+156)
if U==0{goto j
}
cr= *_i32(a,uint32(U))
*_i32(a,uint32(U))=cr+1
j:cs= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+16)=l0
ct=Fn25061(m,cs,10313,b+16)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
cv= *_i32(a,uint32(l1)+160)
if cv==0{goto k
}
aG=160
n=l0+aG
V=l1+aG
cw= *_i32(a,uint32(V)+16)
*_i32(a,uint32(n)+16)=cw
c2= *_i64(a,uint32(V)+8)
*_i64(a,uint32(n)+8)=c2
aT= *_i64(a,uint32(V))
*_i64(a,uint32(n))=aT
if base.I32_wrap_i64(aT)==28090144{goto ad
}
ae:W= *_i32(a,uint32(l0)+172)
if W!=0{goto af
}
ag:X= *_i32(a,uint32(l0)+176)
if X==0{goto k
}
cz= *_i32(a,uint32(X))
*_i32(a,uint32(X))=cz+1
k:cA= *_i32(a,uint32(l0))
*_i32(a,uint32(b))=l0
cB=Fn25061(m,cA,10317,b)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
Y= *_i32(a,uint32(l1)+480)
cD= *_i32(a,uint32(l1)+484)
aJ= *_i32(a,uint32(l1)+488)
*_i32(a,uint32(l0)+488)=aJ
*_i32(a,uint32(l0)+484)=cD
*_i32(a,uint32(l0)+480)=Y
if aJ&65280!=0{goto ah
}
ai:cF= *_i32(a,uint32(l0)+184)
Fn11415(m,cF)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
cH= *_i32(a,uint32(l1)+184)
*_i32(a,uint32(l0)+184)=cH
cI= *_i32(a,uint32(l0)+460)
Fn11415(m,cI)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
Z= *_i32(a,uint32(l1)+460)
*_i32(a,uint32(l0)+460)=Z
cK= *_i32(a,uint32(Z))
*_i32(a,uint32(Z))=cK+1
m.G0=b+176
return
l:ab= *_i32(a,uint32(q))
aW= *_i32(a,uint32(ab))
*_i32(a,uint32(ab))=aW+1
goto m
n:ae= *_i32(a,uint32(r))
a1= *_i32(a,uint32(ae))
*_i32(a,uint32(ae))=a1+1
goto o
p:ag= *_i32(a,uint32(u))
a7= *_i32(a,uint32(ag))
*_i32(a,uint32(ag))=a7+1
goto q
r:ah= *_i32(a,uint32(v))
a9= *_i32(a,uint32(ah))
*_i32(a,uint32(ah))=a9+1
goto s
t:ai=Fn11446(m)
a=m.M
bk=m.ExcPending
if bk==0{aj= *_i32(a,uint32(c))
base.MemoryCopy(m,ai,aj,int32(156))
*_i32(a,uint32(aj)+8)=0
*_i32(a,uint32(c))=ai
goto u
}
a:return
v:bl= *_i32(a,uint32(w))
*_i32(a,uint32(w))=bl+1
goto w
x:ak=Fn11446(m)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
al= *_i32(a,uint32(d))
base.MemoryCopy(m,ak,al,int32(156))
*_i32(a,uint32(al)+8)=0
*_i32(a,uint32(d))=ak
goto y
z:bq= *_i32(a,uint32(y))
*_i32(a,uint32(y))=bq+1
goto A
B:am=Fn11446(m)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
an= *_i32(a,uint32(e))
base.MemoryCopy(m,am,an,int32(156))
*_i32(a,uint32(an)+8)=0
*_i32(a,uint32(e))=am
goto C
D:bv= *_i32(a,uint32(A))
*_i32(a,uint32(A))=bv+1
goto E
F:ap=Fn11446(m)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
aq= *_i32(a,uint32(g))
base.MemoryCopy(m,ap,aq,int32(156))
*_i32(a,uint32(aq)+8)=0
*_i32(a,uint32(g))=ap
goto G
H:bM= *_i32(a,uint32(D))
*_i32(a,uint32(D))=bM+1
goto I
J:as=Fn11446(m)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
at= *_i32(a,uint32(h))
base.MemoryCopy(m,as,at,int32(156))
*_i32(a,uint32(at)+8)=0
*_i32(a,uint32(h))=as
goto K
L:bU= *_i32(a,uint32(G))
*_i32(a,uint32(G))=bU+1
goto M
N:av=Fn11446(m)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
aw= *_i32(a,uint32(i))
base.MemoryCopy(m,av,aw,int32(156))
*_i32(a,uint32(aw)+8)=0
*_i32(a,uint32(i))=av
goto O
P:b2= *_i32(a,uint32(J))
*_i32(a,uint32(J))=b2+1
goto Q
R:ay=Fn11446(m)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
az= *_i32(a,uint32(j))
base.MemoryCopy(m,ay,az,int32(156))
*_i32(a,uint32(az)+8)=0
*_i32(a,uint32(j))=ay
goto S
T:ca= *_i32(a,uint32(N))
*_i32(a,uint32(N))=ca+1
goto U
V:aB=Fn11446(m)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
aC= *_i32(a,uint32(k))
base.MemoryCopy(m,aB,aC,int32(156))
*_i32(a,uint32(aC)+8)=0
*_i32(a,uint32(k))=aB
goto W
X:ci= *_i32(a,uint32(Q))
*_i32(a,uint32(Q))=ci+1
goto Y
Z:aE=Fn11446(m)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
aF= *_i32(a,uint32(l))
base.MemoryCopy(m,aE,aF,int32(156))
*_i32(a,uint32(aF)+8)=0
*_i32(a,uint32(l))=aE
goto aa
ab:cq= *_i32(a,uint32(T))
*_i32(a,uint32(T))=cq+1
goto ac
ad:aH=Fn11446(m)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
aI= *_i32(a,uint32(n))
base.MemoryCopy(m,aH,aI,int32(156))
*_i32(a,uint32(aI)+8)=0
*_i32(a,uint32(n))=aH
goto ae
af:cy= *_i32(a,uint32(W))
*_i32(a,uint32(W))=cy+1
goto ag
ah:cE= *_i32(a,uint32(Y))
*_i32(a,uint32(Y))=cE+1
goto ai
}
func Fn2562(m*base.Module,l0 int32,l1 int32){a:=m.M
var eT,l,at,eU,au,eV,av,o,eW,eX,aw,eY,b6,eZ,bj,bk int32
var b7,b8,b9,ax,ca,ay,cb,e0,bl,e1,e2,e3,bm,e4,e5,e6 int32
var cc,e7,bn,e8,e9,fa,bo,fb,fc,fd,cd,fe,ff,b,fg,fh int32
var c,ac,p,g,fi,fj,ce,cf,s,t,az,fk,fl,fm,fn,fo int32
var fp,cg,fq,fr,fs,ft,fu,ad,I,fv,J,ch,ci,cj,ck,cl int32
var cm,aA,fw,aB,fx,cn,fy,fz,co,fA,fB,cp,fC,fD,cq,cr int32
var cs,ct,cu,cv,cw,cx,cy,cz,cA,cB,cC,cD,cE,aC,aD,K int32
var L,aE,fE,fF,fG,fH,fI,fJ,cF,fK,fL,fM,fN,fO,ae,N int32
var fP,O,cG,cH,cI,cJ,cK,cL,aF,fQ,aG,fR,cM,fS,fT,cN int32
var fU,fV,cO,fW,fX,cP,cQ,cR,cS,cT,cU,cV,cW,cX,cY,cZ int32
var c0,c1,u,af,bp,bq,v,c2,P,aH,fY,fZ,f0,f1,f2,f3 int32
var c3,f4,f5,f6,f7,f8,ag,Q,f9,R,c4,c5,c6,c7,c8,c9 int32
var aI,ga,aJ,gb,da,gc,gd,db,ge,gf,dc,gg,gh,dd,de,df int32
var dg,dh,di,dj,dk,dl,dm,dn,do,dp,dq,br,bs,S,T,aK int32
var gi,gj,gk,gl,gm,gn,dr,gp,gq,gr,gs,gt,ah,U,gu,V int32
var ds,dt,du,dv,dw,dx,aL,gv,aM,gw,dy,gx,gy,dz,gz,gA int32
var dA,gB,gC,dB,dC,dD,dE,dF,dG,dH,dI,dJ,dK,dL,dM,dN int32
var aN,bt,dO,bu,bv,gD,gE,gF,gG,gH,w,gI,bw,aO,bx,gJ int32
var q,h,x,gK,dP,y,by,bz,aP,bA,gL,gM,dQ,gN,dR,gO int32
var dS,gP,dT,dU,dV,dW,dX,dY,bB,dZ,d0,bC,bD,aQ,gQ,d1 int32
var z,bE,bF,aR,bG,gR,gS,d2,gT,d3,gU,d4,gV,d5,d6,d7 int32
var d8,d9,ea,bH,eb,ec,bI,n,gW,gX,gY,gZ,g0,g1,ed,g2 int32
var g3,g4,g5,g6,ai,d,g7,aS,W,g8,g9,ha,hb,hc,hd,he int32
var hf,hg,hh,hi,aj,f,A,hj,aT,hk,hl,hm,hn,ho,hp,hq int32
var hr,hs,ht,hu,ak,i,hv,ee,aU,hw,aV,aW,hx,hy,hz,hA int32
var hB,hC,ef,hD,hE,hF,hG,hH,al,k,hI,aX,aY,B,j,aZ int32
var a0,a1,r,a2,hJ,a3,hK,a4,hL,a5,hM,hN,hO,a6,hP,bJ int32
var hQ,a7,hR,hS,hT,hU,hV,a8,hW,hX,hY,hZ,h0,h1,bK,eg int32
var bL,bM,eh,ei,bN,h2,ej,C,bO,bP,a9,bQ,h3,h4,ek,h5 int32
var el,h6,em,h7,en,eo,ep,eq,er,es,bR,et,eu,bS,h8,e int32
var bT,ev,D,E,ba,h9,ia,ib,ic,id,ie,ew,ig,ih,ii,ij int32
var ik,am,ex,ey,ez,bb,eA,eB,bc,X,Y,bd,il,im,in,io int32
var ip,iq,eC,ir,is,it,iu,iv,an,eD,eE,F,ao,bU,bV,G int32
var eF,Z,be,iw,ix,iy,iz,iA,iB,eG,iC,iD,iE,iF,iG,ap int32
var eH,eI,eJ,bW,bX,aa,ab,bf,iH,iI,iJ,iK,iL,iM,eK,iN int32
var iO,iP,iQ,iR,aq,eL,eM,bg,bY,eN,bZ,b0,iS,iT,iU,iV int32
var iW,H,iX,b1,bh,b2,iY,iZ,i0,i1 int32
var eO,i2,b3,bi,ar float64
var i3,i4,b4,b5,i5 int64
var as,eP,eQ,eR,eS float32
_=iZ
eT=m.G0
l=eT-16
m.G0=l
*_i64(a,uint32(l)+8)=0
*_i64(a,uint32(l))= -1
at= *_i32(a,uint32(l0)+28)
if uint32(at-5)<=4294967291{goto K
}
av=l0+48
o= *(*int32)(unsafe.Add(a,_consts[7]))
eW=int32(*_u8(a,uint32(l0)+56))
if eW==8{goto L
}
bl=o
M:if bl==0{goto N
}
e2= *_i32(a,uint32(bl)+4)
Fn11503(m,3,1,e2+20,0,av)
a=m.M
e3=m.ExcPending
if e3!=0{goto a
}
c:m.G0=l+16
return
K:Fn11502(m,1,4)
a=m.M
eU=m.ExcPending
if eU!=0{goto a
}
au=0
Fn11503(m,1,au,au,au,au)
a=m.M
eV=m.ExcPending
if eV==0{goto c
}
a:return
q:eO=float64(0.5)
if at==1{ar=eO
goto d
}
bm=l0- -64
e4=int32(*_u8(a,uint32(l0)+72))
if e4==4{goto O
}
e5=Fn11526(m,bm,l+8,2)
a=m.M
e6=m.ExcPending
if e6!=0{goto a
}
if e5!=0{goto u
}
cc=0
Fn11503(m,9,2,cc,cc,bm)
a=m.M
e7=m.ExcPending
if e7!=0{goto a
}
goto c
L:if o==0{goto q
}
eX= *_i32(a,uint32(av))
aw= *_i32(a,uint32(eX)+16)
if aw==o{goto q
}
eY=int32(*_u8(a,uint32(o)+16))
if eY&1!=0{goto P
}
b9=aw
Q:ax= *_i32(a,uint32(b9)+8)
ca=base.B2i32(ax==o)
if ax==o{ay=ca
goto r
}
if ax!=0{b9=ax
goto Q
}
ay=ca
r:cb=ay
R:if cb!=0{goto q
}
e0= *(*int32)(unsafe.Add(a,_consts[7]))
bl=e0
goto M
P:b6= *_i32(a,uint32(aw)+312)
if b6==0{goto S
}
eZ= *_i32(a,uint32(aw)+328)
bj=eZ
bk=b6-1
T:b7= *_i32(a,uint32(bj))
b8=base.B2i32(b7==o)
if b7==o{ay=b8
goto r
}
if bk!=0{bj=bj+4
bk=bk-1
goto T
}
ay=b8
goto r
S:cb=0
goto R
N:Fn11503(m,9,1,0,18,av)
a=m.M
e1=m.ExcPending
if e1!=0{goto a
}
goto c
d:ff= *_i32(a,uint32(av))
b= *_i32(a,uint32(ff-8))
b4= *_i64(a,uint32(l)+8)
if 5<=uint64(b4){goto U
}
q= *_i32(a,uint32(b)+8)
h= *_i32(a,uint32(b)+4)
switch base.I32_wrap_i64(b4)-2{case 0:goto V
case 1:goto W
case 2:goto X
default:}
h8= *_i32(a,uint32(b)+uint32(_consts[8]))
e=h8
b:if 0<q{goto Y
}
eB=0
if h|q==eB{bh=eB
goto s
}
F=0
ao=q
bU=q-1
v:bV=0
if h<=bV{goto Z
}
G=bV
aa:eF=base.B2i32(ao<=F)
if eF==0{goto ab
}
ac:eJ=G+1
if eJ!=h{G=eJ
goto aa
}
bW=h
ad:bX=h
ae:aa=bX-1
if eF==0{goto af
}
ag:if 2<=bX{bX=aa
goto ae
}
bg=bW
bY= -1
w:eN=1
bZ=bU-F+eN
b0=bY-bg+eN
iS= *_i32(a,uint32(b)+uint32(_consts[9]))
if iS!=0{goto ah
}
iV=Fn2711(m,b0,bZ)
a=m.M
iW=m.ExcPending
if iW!=0{goto a
}
H=iV
ai:if H==0{bh=0
goto s
}
iX= *_i32(a,uint32(H)+uint32(_consts[10]))
b1=0
*_i32(a,uint32(H)+uint32(_consts[10]))=b1
Fn2740(m,H,b,b1,b1,bg,F,b0,bZ)
a=m.M
*_i32(a,uint32(H)+uint32(_consts[10]))=iX
bh=H
s:b2=bh
aj:if b2==0{goto ak
}
iY= *(*int32)(unsafe.Add(a,_consts[7]))
iZ=Fn11547(m,l1,iY)
a=m.M
i0=m.ExcPending
if i0!=0{goto a
}
i1= *_i32(a,uint32(l1))
*_i32(a,uint32(i1-8))=b2
goto c
u:if uint32(at)<3{ar=eO
goto d
}
bn=l0+80
e8=int32(*_u8(a,uint32(l0)+88))
if e8==5{goto al
}
b3=Fn11529(m,bn,3)
a=m.M
e9=m.ExcPending
if e9!=0{goto a
}
if base.F64_eq(b3,b3)!=0{bi=b3
goto x
}
Fn11503(m,9,3,0,20,bn)
a=m.M
fa=m.ExcPending
if fa!=0{goto a
}
goto c
O:i3= *_i64(a,uint32(bm))
*_i64(a,uint32(l)+8)=i3
goto u
x:if at!=4{ar=bi
goto d
}
bo=l0+96
fb=int32(*_u8(a,uint32(l0)+104))
if fb==4{goto am
}
fc=Fn11526(m,bo,l,4)
a=m.M
fd=m.ExcPending
if fd!=0{goto a
}
if fc!=0{ar=bi
goto d
}
cd=0
Fn11503(m,9,4,cd,cd,bo)
a=m.M
fe=m.ExcPending
if fe!=0{goto a
}
goto c
al:i2= *_f64(a,uint32(bn))
bi=i2
goto x
am:i4= *_i64(a,uint32(bo))
*_i64(a,uint32(l))=i4
ar=bi
goto d
U:if b4==5{goto an
}
Fn11511(m,2,8971908,0)
a=m.M
gJ=m.ExcPending
if gJ!=0{goto a
}
goto c
an:b5= *_i64(a,uint32(l))
if 0<=b5{goto ao
}
ap:Fn11511(m,4,8971796,0)
a=m.M
fh=m.ExcPending
if fh!=0{goto a
}
goto c
y:c=base.I32_wrap_i64(b5)
ac=0
as=base.F32_demote_f64(ar)
if base.F32_gt(as,float32(100))!=0{aO=ac
goto t
}
p= *_i32(a,uint32(b)+8)
g= *_i32(a,uint32(b)+4)
fi= *_i32(a,uint32(b)+uint32(_consts[9]))
if fi==0{goto aq
}
ar:if 0<p{goto as
}
if g|p==0{aO=ac
goto t
}
u=ac
af=p
bp=p-1
z:bq=0
if g<=bq{goto at
}
v=bq
au:c2=base.B2i32(af<=u)
if c2==0{goto av
}
aw:dq=v+1
if dq!=g{v=dq
goto au
}
br=g
ax:bs=g
ay:S=bs-1
if c2==0{goto az
}
aA:if 2<=bs{bs=S
goto ay
}
aN=br
bt= -1
A:dO=1
bu=bp-u+dO
bv=bt-aN+dO
gD= *_i32(a,uint32(b)+uint32(_consts[9]))
if gD!=0{goto aB
}
gG=Fn2711(m,bv,bu)
a=m.M
gH=m.ExcPending
if gH!=0{goto a
}
w=gG
aC:if w==0{bx=0
goto B
}
gI= *_i32(a,uint32(w)+uint32(_consts[10]))
bw=0
*_i32(a,uint32(w)+uint32(_consts[10]))=bw
Fn2740(m,w,b,bw,bw,aN,u,bv,bu)
a=m.M
*_i32(a,uint32(w)+uint32(_consts[10]))=gI
aO=w
t:bx=aO
B:b2=bx
goto aj
ao:fg= *_i32(a,uint32(b)+uint32(_consts[9]))
if fg!=0{goto y
}
i5=int64(*_i32(a,uint32(b)+12))
if b5<i5{goto y
}
goto ap
aq:fj= *_i32(a,uint32(b)+12)
if uint32(fj)<=uint32(c){aO=ac
goto t
}
goto ar
C:aD=p
aD:K=aD-1
if g<=0{goto D
}
L=0
aE:aE=0
fE= *_i32(a,uint32(b)+uint32(_consts[11]))
if K<fE{ae=aE
goto e
}
fF= *_i32(a,uint32(b)+uint32(_consts[12]))
if fF<K{ae=aE
goto e
}
fG= *_i32(a,uint32(b)+uint32(_consts[13]))
if L<fG{ae=aE
goto e
}
fH= *_i32(a,uint32(b)+uint32(_consts[14]))
if fH<L{ae=aE
goto e
}
fI= *_i32(a,uint32(b)+uint32(_consts[9]))
if fI!=0{goto aF
}
fM= *_i32(a,uint32(b))
fN= *_i32(a,uint32(fM+K<<2))
fO=int32(*_u8(a,uint32(fN+L)))
ae=fO
e:N=ae
aG:fP= *_i32(a,uint32(b)+uint32(_consts[9]))
if fP!=0{goto aH
}
cK=b+6200
cL=2
aF=N<<(uint(cL)%32)
fQ= *_i32(a,uint32(cK+aF))
aG=c<<(uint(cL)%32)
fR= *_i32(a,uint32(cK+aG))
cM=b+2064
fS= *_i32(a,uint32(cM+aF))
fT= *_i32(a,uint32(aG+cM))
cN=b+1040
fU= *_i32(a,uint32(cN+aF))
fV= *_i32(a,uint32(aG+cN))
cO=b+16
fW= *_i32(a,uint32(cO+aF))
fX= *_i32(a,uint32(cO+aG))
cP=fW
cQ=fS
cR=fT
cS=fV
cT=fQ
cU=fR
cV=fU
cW=fX
aI:eQ=base.F32_div(as,float32(100))
cX=cS-cV
cY=cW-cP
cZ=cR-cQ
c0=(cU-cT)<<1
if cX*cX+cY*cY+cZ*cZ+c0*c0<=base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_mul(eQ,eQ),float32(260100))){goto aJ
}
u=aC
af=aD
bp=K
goto z
as:ce=0
if ce<g{goto aK
}
cf=ce
aL:s=ac
aM:if base.B2i32(g<=0)==0{goto aN
}
aO:cD=s+1
if cD!=p{s=cD
goto aM
}
cE=cf
aC=p
aP:if aC!=p{goto C
}
if cE!=g{goto C
}
bx=0
goto B
aK:cf=g
goto aL
aN:t=0
aQ:az=0
fk= *_i32(a,uint32(b)+uint32(_consts[11]))
if s<fk{ad=az
goto f
}
fl= *_i32(a,uint32(b)+uint32(_consts[12]))
if fl<s{ad=az
goto f
}
fm= *_i32(a,uint32(b)+uint32(_consts[13]))
if t<fm{ad=az
goto f
}
fn= *_i32(a,uint32(b)+uint32(_consts[14]))
if fn<t{ad=az
goto f
}
fo= *_i32(a,uint32(b)+uint32(_consts[9]))
if fo!=0{goto aR
}
fs= *_i32(a,uint32(b))
ft= *_i32(a,uint32(fs+s<<2))
fu=int32(*_u8(a,uint32(ft+t)))
ad=fu
f:I=ad
aS:fv= *_i32(a,uint32(b)+uint32(_consts[9]))
if fv!=0{goto aT
}
cl=b+6200
cm=2
aA=I<<(uint(cm)%32)
fw= *_i32(a,uint32(cl+aA))
aB=c<<(uint(cm)%32)
fx= *_i32(a,uint32(cl+aB))
cn=b+2064
fy= *_i32(a,uint32(cn+aA))
fz= *_i32(a,uint32(aB+cn))
co=b+1040
fA= *_i32(a,uint32(co+aA))
fB= *_i32(a,uint32(aB+co))
cp=b+16
fC= *_i32(a,uint32(cp+aA))
fD= *_i32(a,uint32(cp+aB))
cq=fC
cr=fy
cs=fz
ct=fB
cu=fw
cv=fx
cw=fA
cx=fD
aU:eP=base.F32_div(as,float32(100))
cy=ct-cw
cz=cx-cq
cA=cs-cr
cB=(cv-cu)<<1
if base.B2i32(cy*cy+cz*cz+cA*cA+cB*cB<=base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_mul(eP,eP),float32(260100))))==0{cE=t
aC=s
goto aP
}
cC=t+1
if g!=cC{t=cC
goto aQ
}
goto aO
aR:fp= *_i32(a,uint32(b)+uint32(_consts[15]))
cg=2
fq= *_i32(a,uint32(fp+s<<(uint(cg)%32)))
fr= *_i32(a,uint32(fq+t<<(uint(cg)%32)))
I=fr
goto aS
aT:J=255
ch=24
ci=127
cj=8
ck=16
cq=int32(uint32(I)>>(uint(ck)%32))&J
cr=I&J
cs=c&J
ct=int32(uint32(c)>>(uint(cj)%32))&J
cu=int32(uint32(I)>>(uint(ch)%32))&ci
cv=int32(uint32(c)>>(uint(ch)%32))&ci
cw=int32(uint32(I)>>(uint(cj)%32))&J
cx=int32(uint32(c)>>(uint(ck)%32))&J
goto aU
aV:u=aC
af=0
bp= -1
goto z
D:if base.B2i32(aD<2)==0{aD=K
goto aD
}
goto aV
aF:fJ= *_i32(a,uint32(b)+uint32(_consts[15]))
cF=2
fK= *_i32(a,uint32(fJ+K<<(uint(cF)%32)))
fL= *_i32(a,uint32(fK+L<<(uint(cF)%32)))
N=fL
goto aG
aH:O=255
cG=24
cH=127
cI=8
cJ=16
cP=int32(uint32(N)>>(uint(cJ)%32))&O
cQ=N&O
cR=c&O
cS=int32(uint32(c)>>(uint(cI)%32))&O
cT=int32(uint32(N)>>(uint(cG)%32))&cH
cU=int32(uint32(c)>>(uint(cG)%32))&cH
cV=int32(uint32(N)>>(uint(cI)%32))&O
cW=int32(uint32(c)>>(uint(cJ)%32))&O
goto aI
aJ:c1=L+1
if c1!=g{L=c1
goto aE
}
goto D
at:aN=bq
bt=g-1
goto A
av:P=u
aW:aH=0
fY= *_i32(a,uint32(b)+uint32(_consts[11]))
if P<fY{ag=aH
goto g
}
fZ= *_i32(a,uint32(b)+uint32(_consts[12]))
if fZ<P{ag=aH
goto g
}
f0= *_i32(a,uint32(b)+uint32(_consts[13]))
if v<f0{ag=aH
goto g
}
f1= *_i32(a,uint32(b)+uint32(_consts[14]))
if f1<v{ag=aH
goto g
}
f2= *_i32(a,uint32(b)+uint32(_consts[9]))
if f2!=0{goto aX
}
f6= *_i32(a,uint32(b))
f7= *_i32(a,uint32(f6+P<<2))
f8=int32(*_u8(a,uint32(f7+v)))
ag=f8
g:Q=ag
aY:f9= *_i32(a,uint32(b)+uint32(_consts[9]))
if f9!=0{goto aZ
}
c8=b+6200
c9=2
aI=Q<<(uint(c9)%32)
ga= *_i32(a,uint32(c8+aI))
aJ=c<<(uint(c9)%32)
gb= *_i32(a,uint32(c8+aJ))
da=b+2064
gc= *_i32(a,uint32(da+aI))
gd= *_i32(a,uint32(aJ+da))
db=b+1040
ge= *_i32(a,uint32(db+aI))
gf= *_i32(a,uint32(aJ+db))
dc=b+16
gg= *_i32(a,uint32(dc+aI))
gh= *_i32(a,uint32(dc+aJ))
dd=gg
de=gc
df=gd
dg=gf
dh=ga
di=gb
dj=ge
dk=gh
a0:eR=base.F32_div(as,float32(100))
dl=dg-dj
dm=dk-dd
dn=df-de
do=(di-dh)<<1
if base.B2i32(dl*dl+dm*dm+dn*dn+do*do<=base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_mul(eR,eR),float32(260100))))==0{br=v
goto ax
}
dp=P+1
if af!=dp{P=dp
goto aW
}
goto aw
aX:f3= *_i32(a,uint32(b)+uint32(_consts[15]))
c3=2
f4= *_i32(a,uint32(f3+P<<(uint(c3)%32)))
f5= *_i32(a,uint32(f4+v<<(uint(c3)%32)))
Q=f5
goto aY
aZ:R=255
c4=24
c5=127
c6=8
c7=16
dd=int32(uint32(Q)>>(uint(c7)%32))&R
de=Q&R
df=c&R
dg=int32(uint32(c)>>(uint(c6)%32))&R
dh=int32(uint32(Q)>>(uint(c4)%32))&c5
di=int32(uint32(c)>>(uint(c4)%32))&c5
dj=int32(uint32(Q)>>(uint(c6)%32))&R
dk=int32(uint32(c)>>(uint(c7)%32))&R
goto a0
az:T=u
a1:aK=0
gi= *_i32(a,uint32(b)+uint32(_consts[11]))
if T<gi{ah=aK
goto h
}
gj= *_i32(a,uint32(b)+uint32(_consts[12]))
if gj<T{ah=aK
goto h
}
gk= *_i32(a,uint32(b)+uint32(_consts[13]))
if S<gk{ah=aK
goto h
}
gl= *_i32(a,uint32(b)+uint32(_consts[14]))
if gl<S{ah=aK
goto h
}
gm= *_i32(a,uint32(b)+uint32(_consts[9]))
if gm!=0{goto a2
}
gr= *_i32(a,uint32(b))
gs= *_i32(a,uint32(gr+T<<2))
gt=int32(*_u8(a,uint32(gs+S)))
ah=gt
h:U=ah
a3:gu= *_i32(a,uint32(b)+uint32(_consts[9]))
if gu!=0{goto a4
}
dw=b+6200
dx=2
aL=U<<(uint(dx)%32)
gv= *_i32(a,uint32(dw+aL))
aM=c<<(uint(dx)%32)
gw= *_i32(a,uint32(dw+aM))
dy=b+2064
gx= *_i32(a,uint32(dy+aL))
gy= *_i32(a,uint32(aM+dy))
dz=b+1040
gz= *_i32(a,uint32(dz+aL))
gA= *_i32(a,uint32(aM+dz))
dA=b+16
gB= *_i32(a,uint32(dA+aL))
gC= *_i32(a,uint32(dA+aM))
dB=gB
dC=gx
dD=gy
dE=gA
dF=gv
dG=gw
dH=gz
dI=gC
a5:eS=base.F32_div(as,float32(100))
dJ=dE-dH
dK=dI-dB
dL=dD-dC
dM=(dG-dF)<<1
if base.B2i32(dJ*dJ+dK*dK+dL*dL+dM*dM<=base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_mul(eS,eS),float32(260100))))==0{aN=br
bt=S
goto A
}
dN=T+1
if af!=dN{T=dN
goto a1
}
goto aA
a2:gn= *_i32(a,uint32(b)+uint32(_consts[15]))
dr=2
gp= *_i32(a,uint32(gn+T<<(uint(dr)%32)))
gq= *_i32(a,uint32(gp+S<<(uint(dr)%32)))
U=gq
goto a3
a4:V=255
ds=24
dt=127
du=8
dv=16
dB=int32(uint32(U)>>(uint(dv)%32))&V
dC=U&V
dD=c&V
dE=int32(uint32(c)>>(uint(du)%32))&V
dF=int32(uint32(U)>>(uint(ds)%32))&dt
dG=int32(uint32(c)>>(uint(ds)%32))&dt
dH=int32(uint32(U)>>(uint(du)%32))&V
dI=int32(uint32(c)>>(uint(dv)%32))&V
goto a5
aB:gE=Fn2712(m,bv,bu)
a=m.M
gF=m.ExcPending
if gF!=0{goto a
}
w=gE
goto aC
X:n=0
gW= *_i32(a,uint32(b)+uint32(_consts[11]))
if n<gW{ai=n
goto i
}
gX= *_i32(a,uint32(b)+uint32(_consts[12]))
if gX<n{ai=n
goto i
}
gY= *_i32(a,uint32(b)+uint32(_consts[13]))
if n<gY{ai=n
goto i
}
gZ= *_i32(a,uint32(b)+uint32(_consts[14]))
if gZ<n{ai=n
goto i
}
g0= *_i32(a,uint32(b)+uint32(_consts[9]))
if g0!=0{goto a6
}
g4= *_i32(a,uint32(b))
g5= *_i32(a,uint32(g4+0))
g6=int32(*_u8(a,uint32(g5+n)))
ai=g6
i:d=ai
a7:g7= *_i32(a,uint32(b)+4)
aS=g7-1
W=0
g8= *_i32(a,uint32(b)+uint32(_consts[11]))
if W<g8{aj=W
goto j
}
g9= *_i32(a,uint32(b)+uint32(_consts[12]))
if g9<W{aj=W
goto j
}
ha= *_i32(a,uint32(b)+uint32(_consts[13]))
if aS<ha{aj=W
goto j
}
hb= *_i32(a,uint32(b)+uint32(_consts[14]))
if hb<aS{aj=W
goto j
}
hc= *_i32(a,uint32(b)+uint32(_consts[9]))
if hc!=0{goto a8
}
hg= *_i32(a,uint32(b))
hh= *_i32(a,uint32(hg+0))
hi=int32(*_u8(a,uint32(hh+aS)))
aj=hi
j:f=aj
a9:A=0
hj= *_i32(a,uint32(b)+8)
aT=hj-1
hk= *_i32(a,uint32(b)+uint32(_consts[11]))
if aT<hk{ak=A
goto k
}
hl= *_i32(a,uint32(b)+uint32(_consts[12]))
if hl<aT{ak=A
goto k
}
hm= *_i32(a,uint32(b)+uint32(_consts[13]))
if A<hm{ak=A
goto k
}
hn= *_i32(a,uint32(b)+uint32(_consts[14]))
if hn<A{ak=A
goto k
}
ho= *_i32(a,uint32(b)+uint32(_consts[9]))
if ho!=0{goto ba
}
hs= *_i32(a,uint32(b))
ht= *_i32(a,uint32(hs+aT<<2))
hu=int32(*_u8(a,uint32(ht+A)))
ak=hu
k:i=ak
bb:hv= *_i32(a,uint32(b)+4)
ee=1
aU=hv-ee
hw= *_i32(a,uint32(b)+8)
aV=hw-ee
aW=0
hx= *_i32(a,uint32(b)+uint32(_consts[11]))
if aV<hx{al=aW
goto l
}
hy= *_i32(a,uint32(b)+uint32(_consts[12]))
if hy<aV{al=aW
goto l
}
hz= *_i32(a,uint32(b)+uint32(_consts[13]))
if aU<hz{al=aW
goto l
}
hA= *_i32(a,uint32(b)+uint32(_consts[14]))
if hA<aU{al=aW
goto l
}
hB= *_i32(a,uint32(b)+uint32(_consts[9]))
if hB!=0{goto bc
}
hF= *_i32(a,uint32(b))
hG= *_i32(a,uint32(hF+aV<<2))
hH=int32(*_u8(a,uint32(hG+aU)))
al=hH
l:k=al
bd:if base.B2i32(f==i)&base.B2i32(k==f)!=0{e=f
goto b
}
if d!=i{goto E
}
if d!=k{goto E
}
e=d
goto b
W:bD=255
aQ=0
gQ= *_i32(a,uint32(b)+uint32(_consts[9]))
if gQ==aQ{goto be
}
bI=16777215
F:e=bI
goto b
V:x=0
gK= *_i32(a,uint32(b)+uint32(_consts[9]))
if gK==x{goto bf
}
bC=0
G:e=bC
goto b
bg:y=b+6200
by=1
bz= -1
aP=x
bA=x
bh:gL= *_i32(a,uint32(y-3112))
if gL==0{goto bi
}
dY=by
bB=bz
dZ=aP
bj:d0=bA+1
if dP!=d0{y=y+4
by=dY
bz=bB
aP=dZ
bA=d0
goto bh
}
bC=bB
goto G
bf:dP= *_i32(a,uint32(b)+12)
if 0<dP{goto bg
}
bC= -1
goto G
bi:gM= *_i32(a,uint32(y-5160))
dQ=gM-x
gN= *_i32(a,uint32(y-6184))
dR=gN-x
gO= *_i32(a,uint32(y-4136))
dS=gO-x
gP= *_i32(a,uint32(y))
dT=gP-x
dU=dQ*dQ+dR*dR+dS*dS+dT*dT
dV=by|base.B2i32(dU<aP)
if dV!=0{goto bk
}
dW=aP
bl:if dV!=0{goto bm
}
dX=bz
bn:dY=0
bB=dX
dZ=dW
goto bj
bk:dW=dU
goto bl
bm:dX=bA
goto bn
bo:z=b+6200
bE=1
bF= -1
aR=aQ
bG=aQ
bp:gR= *_i32(a,uint32(z-3112))
if gR==0{goto bq
}
ea=bE
bH=bF
eb=aR
br:ec=bG+1
if d1!=ec{z=z+4
bE=ea
bF=bH
aR=eb
bG=ec
goto bp
}
bI=bH
goto F
be:d1= *_i32(a,uint32(b)+12)
if 0<d1{goto bo
}
bI= -1
goto F
bq:gS= *_i32(a,uint32(z-5160))
d2=gS-bD
gT= *_i32(a,uint32(z-6184))
d3=gT-bD
gU= *_i32(a,uint32(z-4136))
d4=gU-bD
gV= *_i32(a,uint32(z))
d5=gV-aQ
d6=d2*d2+d3*d3+d4*d4+d5*d5
d7=bE|base.B2i32(d6<aR)
if d7!=0{goto bs
}
d8=aR
bt:if d7!=0{goto bu
}
d9=bF
bv:ea=0
bH=d9
eb=d8
goto br
bs:d8=d6
goto bt
bu:d9=bG
goto bv
a6:g1= *_i32(a,uint32(b)+uint32(_consts[15]))
ed=0
g2= *_i32(a,uint32(g1+ed))
g3= *_i32(a,uint32(g2+ed))
d=g3
goto a7
a8:hd= *_i32(a,uint32(b)+uint32(_consts[15]))
he= *_i32(a,uint32(hd+0))
hf= *_i32(a,uint32(he+aS<<2))
f=hf
goto a9
ba:hp= *_i32(a,uint32(b)+uint32(_consts[15]))
hq= *_i32(a,uint32(hp+aT<<2))
hr= *_i32(a,uint32(hq+0))
i=hr
goto bb
bc:hC= *_i32(a,uint32(b)+uint32(_consts[15]))
ef=2
hD= *_i32(a,uint32(hC+aV<<(uint(ef)%32)))
hE= *_i32(a,uint32(hD+aU<<(uint(ef)%32)))
k=hE
goto bd
E:if d==f{goto bw
}
if d==i{goto bx
}
if d==k{goto by
}
if f==i{e=f
goto b
}
if f==k{e=f
goto b
}
if i==k{goto bz
}
hI= *_i32(a,uint32(b)+uint32(_consts[9]))
if hI!=0{goto bA
}
a1=b+6200
r=2
a2=d<<(uint(r)%32)
hJ= *_i32(a,uint32(a1+a2))
a3=f<<(uint(r)%32)
hK= *_i32(a,uint32(a1+a3))
a4=i<<(uint(r)%32)
hL= *_i32(a,uint32(a1+a4))
a5=b+2064
hM= *_i32(a,uint32(a5+a2))
hN= *_i32(a,uint32(a3+a5))
hO= *_i32(a,uint32(a4+a5))
a6=k<<(uint(r)%32)
hP= *_i32(a,uint32(a5+a6))
bJ=4
hQ=base.I32_div_s(hM+hN+hO+hP+r,bJ)
a7=b+1040
hR= *_i32(a,uint32(a7+a2))
hS= *_i32(a,uint32(a3+a7))
hT= *_i32(a,uint32(a4+a7))
hU= *_i32(a,uint32(a6+a7))
hV=base.I32_div_s(hR+hS+hT+hU+r,bJ)
a8=b+16
hW= *_i32(a,uint32(a2+a8))
hX= *_i32(a,uint32(a8+a3))
hY= *_i32(a,uint32(a8+a4))
hZ= *_i32(a,uint32(a8+a6))
h0=base.I32_div_s(hW+hX+hY+hZ+r,bJ)
h1= *_i32(a,uint32(a6+a1))
bK=h0
eg=hJ+hK+hL+r
bL=hQ
bM=hV
eh=h1
bB:ei=base.I32_div_s(eh+eg,int32(4))
bN=0
h2= *_i32(a,uint32(b)+uint32(_consts[9]))
if h2==bN{goto bC
}
bS=bM<<8+bK<<16+bL+ei<<24
H:e=bS
goto b
bw:e=d
goto b
bx:e=d
goto b
by:e=d
goto b
bz:e=i
goto b
bA:aX=24
aY=127
B=2
j=255
aZ=8
a0=16
bK=int32(uint32(int32(uint32(d)>>(uint(a0)%32))&j+int32(uint32(f)>>(uint(a0)%32))&j+int32(uint32(i)>>(uint(a0)%32))&j+int32(uint32(k)>>(uint(a0)%32))&j+B)>>(uint(B)%32))
eg=int32(uint32(d)>>(uint(aX)%32))&aY+int32(uint32(f)>>(uint(aX)%32))&aY+int32(uint32(i)>>(uint(aX)%32))&aY+B
bL=int32(uint32(d&j+f&j+i&j+k&j+B)>>(uint(B)%32))
bM=int32(uint32(int32(uint32(d)>>(uint(aZ)%32))&j+int32(uint32(f)>>(uint(aZ)%32))&j+int32(uint32(i)>>(uint(aZ)%32))&j+int32(uint32(k)>>(uint(aZ)%32))&j+B)>>(uint(B)%32))
eh=int32(uint32(k)>>(uint(aX)%32))&aY
goto bB
bD:C=b+6200
bO=1
bP= -1
a9=bN
bQ=bN
bE:h3= *_i32(a,uint32(C-3112))
if h3==0{goto bF
}
es=bO
bR=bP
et=a9
bG:eu=bQ+1
if ej!=eu{C=C+4
bO=es
bP=bR
a9=et
bQ=eu
goto bE
}
bS=bR
goto H
bC:ej= *_i32(a,uint32(b)+12)
if 0<ej{goto bD
}
bS= -1
goto H
bF:h4= *_i32(a,uint32(C-5160))
ek=h4-bM
h5= *_i32(a,uint32(C-6184))
el=h5-bK
h6= *_i32(a,uint32(C-4136))
em=h6-bL
h7= *_i32(a,uint32(C))
en=h7-ei
eo=ek*ek+el*el+em*em+en*en
ep=bO|base.B2i32(eo<a9)
if ep!=0{goto bH
}
eq=a9
bI:if ep!=0{goto bJ
}
er=bP
bK:es=0
bR=er
et=eq
goto bG
bH:eq=eo
goto bI
bJ:er=bQ
goto bK
I:bc=q
bL:X=bc-1
if h<=0{goto J
}
Y=0
bM:bd=0
il= *_i32(a,uint32(b)+uint32(_consts[11]))
if X<il{an=bd
goto m
}
im= *_i32(a,uint32(b)+uint32(_consts[12]))
if im<X{an=bd
goto m
}
in= *_i32(a,uint32(b)+uint32(_consts[13]))
if Y<in{an=bd
goto m
}
io= *_i32(a,uint32(b)+uint32(_consts[14]))
if io<Y{an=bd
goto m
}
ip= *_i32(a,uint32(b)+uint32(_consts[9]))
if ip!=0{goto bN
}
it= *_i32(a,uint32(b))
iu= *_i32(a,uint32(it+X<<2))
iv=int32(*_u8(a,uint32(iu+Y)))
an=iv
m:eD=an
bO:if eD==e{goto bP
}
F=bb
ao=bc
bU=X
goto v
Y:bT=0
if bT<h{goto bQ
}
ev=bT
bR:D=bT
bS:if base.B2i32(h<=0)==0{goto bT
}
bU:ez=D+1
if ez!=q{D=ez
goto bS
}
bb=q
eA=ev
bV:if bb!=q{goto I
}
if eA!=h{goto I
}
bh=0
goto s
bQ:ev=h
goto bR
bT:E=0
bW:ba=0
h9= *_i32(a,uint32(b)+uint32(_consts[11]))
if D<h9{am=ba
goto n
}
ia= *_i32(a,uint32(b)+uint32(_consts[12]))
if ia<D{am=ba
goto n
}
ib= *_i32(a,uint32(b)+uint32(_consts[13]))
if E<ib{am=ba
goto n
}
ic= *_i32(a,uint32(b)+uint32(_consts[14]))
if ic<E{am=ba
goto n
}
id= *_i32(a,uint32(b)+uint32(_consts[9]))
if id!=0{goto bX
}
ii= *_i32(a,uint32(b))
ij= *_i32(a,uint32(ii+D<<2))
ik=int32(*_u8(a,uint32(ij+E)))
am=ik
n:ex=am
bY:if ex!=e{bb=D
eA=E
goto bV
}
ey=E+1
if h!=ey{E=ey
goto bW
}
goto bU
bX:ie= *_i32(a,uint32(b)+uint32(_consts[15]))
ew=2
ig= *_i32(a,uint32(ie+D<<(uint(ew)%32)))
ih= *_i32(a,uint32(ig+E<<(uint(ew)%32)))
ex=ih
goto bY
bZ:F=bb
ao=0
bU= -1
goto v
J:if base.B2i32(bc<2)==0{bc=X
goto bL
}
goto bZ
bN:iq= *_i32(a,uint32(b)+uint32(_consts[15]))
eC=2
ir= *_i32(a,uint32(iq+X<<(uint(eC)%32)))
is= *_i32(a,uint32(ir+Y<<(uint(eC)%32)))
eD=is
goto bO
bP:eE=Y+1
if eE!=h{Y=eE
goto bM
}
goto J
Z:bg=bV
bY=h-1
goto w
ab:Z=F
b0:be=0
iw= *_i32(a,uint32(b)+uint32(_consts[11]))
if Z<iw{ap=be
goto o
}
ix= *_i32(a,uint32(b)+uint32(_consts[12]))
if ix<Z{ap=be
goto o
}
iy= *_i32(a,uint32(b)+uint32(_consts[13]))
if G<iy{ap=be
goto o
}
iz= *_i32(a,uint32(b)+uint32(_consts[14]))
if iz<G{ap=be
goto o
}
iA= *_i32(a,uint32(b)+uint32(_consts[9]))
if iA!=0{goto b1
}
iE= *_i32(a,uint32(b))
iF= *_i32(a,uint32(iE+Z<<2))
iG=int32(*_u8(a,uint32(iF+G)))
ap=iG
o:eH=ap
b2:if eH!=e{bW=G
goto ad
}
eI=Z+1
if ao!=eI{Z=eI
goto b0
}
goto ac
b1:iB= *_i32(a,uint32(b)+uint32(_consts[15]))
eG=2
iC= *_i32(a,uint32(iB+Z<<(uint(eG)%32)))
iD= *_i32(a,uint32(iC+G<<(uint(eG)%32)))
eH=iD
goto b2
af:ab=F
b3:bf=0
iH= *_i32(a,uint32(b)+uint32(_consts[11]))
if ab<iH{aq=bf
goto p
}
iI= *_i32(a,uint32(b)+uint32(_consts[12]))
if iI<ab{aq=bf
goto p
}
iJ= *_i32(a,uint32(b)+uint32(_consts[13]))
if aa<iJ{aq=bf
goto p
}
iK= *_i32(a,uint32(b)+uint32(_consts[14]))
if iK<aa{aq=bf
goto p
}
iL= *_i32(a,uint32(b)+uint32(_consts[9]))
if iL!=0{goto b4
}
iP= *_i32(a,uint32(b))
iQ= *_i32(a,uint32(iP+ab<<2))
iR=int32(*_u8(a,uint32(iQ+aa)))
aq=iR
p:eL=aq
b5:if eL!=e{bg=bW
bY=aa
goto w
}
eM=ab+1
if ao!=eM{ab=eM
goto b3
}
goto ag
b4:iM= *_i32(a,uint32(b)+uint32(_consts[15]))
eK=2
iN= *_i32(a,uint32(iM+ab<<(uint(eK)%32)))
iO= *_i32(a,uint32(iN+aa<<(uint(eK)%32)))
eL=iO
goto b5
ah:iT=Fn2712(m,b0,bZ)
a=m.M
iU=m.ExcPending
if iU!=0{goto a
}
H=iT
goto ai
ak: *_i32(a,uint32(l1)+8)=2
goto c
}
func Fn4610(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aP,aQ,aR,e,ag,j,g,aS,aT,aU,aV,B,C,D,E,F int32
var aW,h,aX,aY,G,ah,ai,aj,r,aZ,a0,a1,a2,a3,a4,a5 int32
var a6,a7,a8,a9,ba,bb,bc,bd,be,ak,s,t,al,bf,bg,bh int32
var bi,bj,bk,bl,bm,bn,k,am,l,n,bo,an,bp,o,H,I int32
var J,ao,p,bq,br,K,L,ap,bs,bt,i,aq,ar,N,O,as int32
var P,at,Q,R,bu,f,S,T,U,au,V,av,W,X,bv,Y int32
var aw,Z,c,q,bw,ax,ay,bx,by,bz,bA,bB,bC,bD,bE,bF int32
var bG,bH,bI,bJ,bK,d,aa,bL,bM,az,aA,aB,ab,aC,u,bN int32
var bO,bP,bQ,bR,bS,bT,bU,bV,bW,bX,bY,bZ,b0,b1,b2,v int32
var w,aD,b3,b4,b5,b6,b7,b8,b9,ca,cb,aE,aF,aG,aH,aI int32
var ac,aJ,cc,ad,aK,cd,ce,cf,cg,aL,x,ch,ci,cj,ck,cl int32
var cm,cn,co,cp,cq,cr,cs,ct,cu,cv,cw,y,z,aM,cx,cy int32
var cz,cA,cB,cC,cD,cE,aN,aO,cF,cG,ae,cH,cI,cJ,cK,cL int32
var cM,cN,cO,cP,cQ,cR,cS,cT,cU,cV,cW,cX,cY,b,A,af int32
var cZ int32
aP=m.G0
aQ=m.G4
if aP-aQ<65536{goto w
}
aR=m.G0
m.G0=aR-32
x:e= *_i32(a,uint32(l1)+28)
ag=e&15
if ag!=1{goto y
}
B= *_i32(a,uint32(l1)+32)
if 24<uint32(B){goto f
}
*_i32(a,uint32(l1)+32)=0
C=e& -16
*_i32(a,uint32(l1)+28)=C
D=2
E=int32(*_u16(a,uint32(B<<(uint(D)%32))+uint32(_consts[16])))
F=B+base.B2i32(l0==769)&(base.B2i32(E==596)|base.B2i32(E==652)|base.B2i32(uint32((E-601)&65535)<uint32(D)))
aW=int32(*_u16(a,uint32(F<<(uint(D)%32))+uint32(_consts[17])))
if aW!=l0{goto z
}
bn=int32(*_u16(a,uint32(F<<1)+uint32(_consts[18])))
c=bn
q=C
m:if uint32(c)<=127{aN=c
aO=q
goto n
}
if uint32(c)<=255{goto A
}
if 32511<uint32(c){goto B
}
d=c
aa=q
o:bL= *_i32(a,uint32(l1)+40)
bM= *_i32(a,uint32(bL))
switch bM-30{case 0:goto C
default:case 7:goto D
}
if aa&65280!=512{goto E
}
F: *_i32(a,uint32(l1)+28)=512
v=int32(uint32(d)>>8)
w=d&255
i:aD= -1
b3= *_i32(a,uint32(l1)+24)
b4= *_i32(a,uint32(l1)+16)
b5=m.T0[b4].(func(*base.Module,int32,int32)int32)(m,v,b3)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
if b5<0{b=aD
goto b
}
b7= *_i32(a,uint32(l1)+24)
b8= *_i32(a,uint32(l1)+16)
b9=m.T0[b8].(func(*base.Module,int32,int32)int32)(m,w,b7)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
if 0<=b9{goto c
}
b=aD
b:af=b
p:cZ=m.G0
m.G0=cZ+32
return af
w:base.Wasm_trap_unreachable()
for{}
g: *_i32(a,uint32(l1)+32)=A
*_i32(a,uint32(l1)+28)=e+1
af=0
goto p
G:A=g-2
goto g
H:A=g-1
goto g
c:af=0
goto p
d:b= -1
goto b
q:cX=Fn4752(m,l0,l1)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
if 0<=cX{goto c
}
goto d
n:cF= *_i32(a,uint32(l1)+40)
cG= *_i32(a,uint32(cF))
if cG!=43{goto r
}
if aO&65280==0{goto r
}
ae= -1
cH= *_i32(a,uint32(l1)+24)
cI= *_i32(a,uint32(l1)+16)
cJ=m.T0[cI].(func(*base.Module,int32,int32)int32)(m,27,cH)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
if cJ<0{b=ae
goto b
}
cL= *_i32(a,uint32(l1)+24)
cM= *_i32(a,uint32(l1)+16)
cN=m.T0[cM].(func(*base.Module,int32,int32)int32)(m,40,cL)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
if cN<0{b=ae
goto b
}
cP= *_i32(a,uint32(l1)+24)
cQ= *_i32(a,uint32(l1)+16)
cR=m.T0[cQ].(func(*base.Module,int32,int32)int32)(m,66,cP)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
if cR<0{b=ae
goto b
}
r: *_i32(a,uint32(l1)+28)=0
cT= *_i32(a,uint32(l1)+24)
cU= *_i32(a,uint32(l1)+16)
cV=m.T0[cU].(func(*base.Module,int32,int32)int32)(m,aN,cT)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
if 0<=cV{goto c
}
goto d
I:if l0!=0{goto q
}
aN=0
aO=e
goto n
B:cb= *_i32(a,uint32(l1)+40)
aE= *_i32(a,uint32(cb))
if aE==37{goto J
}
aJ=int32(uint32(c)>>8)&255
if uint32(aJ-127)<=25{goto K
}
ad=c
L:aK=c&255
if aE==30{goto M
}
if q&65280!=512{goto N
}
s: *_i32(a,uint32(l1)+28)=512
y=ad
z=aK
j:aM= -1
cx= *_i32(a,uint32(l1)+24)
cy= *_i32(a,uint32(l1)+16)
cz=m.T0[cy].(func(*base.Module,int32,int32)int32)(m,y,cx)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
if cz<0{b=aM
goto b
}
cB= *_i32(a,uint32(l1)+24)
cC= *_i32(a,uint32(l1)+16)
cD=m.T0[cC].(func(*base.Module,int32,int32)int32)(m,z,cB)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
if cD<0{b=aM
goto b
}
goto c
f:k=0
if l0<k{S=k
goto t
}
if uint32(l0)<=1119{goto O
}
if uint32(l0)<12288{o=k
goto u
}
if uint32(l0)<12544{goto P
}
if uint32(l0)<19968{o=k
goto u
}
if uint32(l0)<40960{goto Q
}
if 65280<=uint32(l0){goto R
}
if uint32(l0-64107)<4294967204{S=k
goto t
}
l= -64015
n=4
h:bo= *_i32(a,uint32(n<<2)+uint32(_consts[19]))
an=1
bp=int32(*_u16(a,uint32(bo+l<<(uint(an)%32)+l0<<(uint(an)%32))))
o=bp
u:if 12287<uint32(l0-7680){f=o
goto e
}
if o!=0{f=o
goto e
}
H=408
I=0
S:J=H+I
ao=1
p=J>>(uint(ao)%32)
bq=int32(*_u16(a,uint32(J&2147483646<<(uint(ao)%32))+uint32(_consts[20])))
if uint32(l0)<uint32(bq){goto T
}
br=int32(*_u16(a,uint32(J<<1|2)+uint32(_consts[20])))
if uint32(l0&65535)<=uint32(br){goto U
}
K=H
L=p+1
V:if L<=K{H=K
I=L
goto S
}
i=0
k:if 42663<uint32(l0-131083){f=i
goto e
}
aq=0
if aq<i{f=i
goto e
}
ar=l0-131072
N=aq
O=302
W:as=N+O
P=int32(uint32(as)>>1)
at=int32(*_u16(a,uint32(as&-2)+uint32(_consts[21])))
if ar<at{goto X
}
if uint32(ar)<=uint32(at){goto Y
}
Q=P+1
R=O
Z:if Q<=R{N=Q
O=R
goto W
}
f=i
e:if 0<f{c=f
q=e
goto m
}
S=f
t:switch l0-65093{case 0:d=9022
aa=e
goto o
case 1:goto aa
default:}
if 191<uint32(l0-63773){goto I
}
T=6
U=0
ab:au=T+U
V=int32(uint32(au)>>1)
av=int32(*_u16(a,uint32(au&-2)+uint32(_consts[22])))
if l0<av{goto ac
}
if uint32(l0)<=uint32(av){goto ad
}
W=T
X=V+1
ae:if X<=W{T=W
U=X
goto ab
}
Y=S
af:if l0!=0{goto ag
}
aw=0
ah:if Y<=0{goto ai
}
Z=Y
aj:if Z<0{goto q
}
c=Z
q=e
goto m
y:if ag!=0{goto f
}
if base.B2i32(l0==12791)|base.B2i32(uint32(l0-12459)<30)|(base.B2i32(uint32(l0-596)<150)|base.B2i32(uint32(l0-12363)<9)|base.B2i32(l0==230))!=1{goto f
}
j=22927152
g=3
ak:aS=int32(*_u16(a,uint32(j)))
if aS==l0{goto al
}
if g==27{goto f
}
aT=int32(*_u16(a,uint32(j+4)))
if l0==aT{goto G
}
aU=int32(*_u16(a,uint32(j+8)))
if l0==aU{goto H
}
aV=int32(*_u16(a,uint32(j+12)))
if l0==aV{A=g
goto g
}
j=j+16
g=g+4
goto ak
al:A=g-3
goto g
z:h=int32(*_u16(a,uint32(F<<1)+uint32(_consts[23])))
aX= *_i32(a,uint32(l1)+40)
aY= *_i32(a,uint32(aX))
switch aY-30{case 0:goto am
default:case 7:goto an
}
if C!=512{goto ao
}
ap: *_i32(a,uint32(l1)+28)=512
ak=127
s=int32(uint32(h)>>8)&ak
t=h&ak
l:al= -1
bf= *_i32(a,uint32(l1)+24)
bg= *_i32(a,uint32(l1)+16)
bh=m.T0[bg].(func(*base.Module,int32,int32)int32)(m,s,bf)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if bh<0{b=al
goto b
}
bj= *_i32(a,uint32(l1)+24)
bk= *_i32(a,uint32(l1)+16)
bl=m.T0[bk].(func(*base.Module,int32,int32)int32)(m,t,bj)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if 0<=bl{goto x
}
b=al
goto b
am:aj=128
s=int32(uint32(h)>>8)+aj
t=h&255+aj
goto l
an:G=h&255
ah=1
ai=(int32(uint32(h)>>8)-ah)>>(uint(ah)%32)+113
if h&256!=0{s=ai
t=G-base.B2i32(uint32(G)<96)+32
goto l
}
s=ai
t=G+126
goto l
ao:r= -1
aZ= *_i32(a,uint32(l1)+24)
a0= *_i32(a,uint32(l1)+16)
a1=m.T0[a0].(func(*base.Module,int32,int32)int32)(m,27,aZ)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if a1<0{b=r
goto b
}
a3= *_i32(a,uint32(l1)+24)
a4= *_i32(a,uint32(l1)+16)
a5=m.T0[a4].(func(*base.Module,int32,int32)int32)(m,36,a3)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if a5<0{b=r
goto b
}
a7= *_i32(a,uint32(l1)+24)
a8= *_i32(a,uint32(l1)+16)
a9=m.T0[a8].(func(*base.Module,int32,int32)int32)(m,40,a7)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if a9<0{b=r
goto b
}
bb= *_i32(a,uint32(l1)+24)
bc= *_i32(a,uint32(l1)+16)
bd=m.T0[bc].(func(*base.Module,int32,int32)int32)(m,81,bb)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if bd<0{b=r
goto b
}
goto ap
a:return 0
O:am=0
l=am
n=am
goto h
P:l= -12288
n=1
goto h
Q:l= -19968
n=2
goto h
R:if 65509<uint32(l0){i=0
goto k
}
l= -65280
n=3
goto h
U:ap=0
if p<ap{i=ap
goto k
}
bs=int32(*_u16(a,uint32(p<<1)+uint32(_consts[24])))
bt=int32(*_u16(a,uint32(p<<2)+uint32(_consts[20])))
i=l0+bs-bt
goto k
T:K=p-1
L=I
goto V
Y:bu=int32(*_u16(a,uint32(P<<1)+uint32(_consts[25])))
f=bu
goto e
X:Q=N
R=P-1
goto Z
aa:d=9021
aa=e
goto o
ad:bv=int32(*_u16(a,uint32(V<<1)+uint32(_consts[26])))
Y=bv
goto af
ac:W=V-1
X=U
goto ae
ag:aw= -1
goto ah
ai:Z=aw
goto aj
A:bw= *_i32(a,uint32(l1)+40)
ax= *_i32(a,uint32(bw))
if ax==30{goto aq
}
if 62<uint32(c-161){goto v
}
if ax!=37{goto v
}
bF= *_i32(a,uint32(l1)+24)
bG= *_i32(a,uint32(l1)+16)
bH=m.T0[bG].(func(*base.Module,int32,int32)int32)(m,c,bF)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
if 0<=bH{goto c
}
goto d
aq:ay= -1
bx= *_i32(a,uint32(l1)+24)
by= *_i32(a,uint32(l1)+16)
bz=m.T0[by].(func(*base.Module,int32,int32)int32)(m,142,bx)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
if bz<0{b=ay
goto b
}
bB= *_i32(a,uint32(l1)+24)
bC= *_i32(a,uint32(l1)+16)
bD=m.T0[bC].(func(*base.Module,int32,int32)int32)(m,c,bB)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
if 0<=bD{goto c
}
b=ay
goto b
v:bJ=Fn4752(m,l0,l1)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if 0<=bJ{goto c
}
goto d
C:aC=128
v=int32(uint32(d)>>8)|aC
w=d&255+aC
goto i
D:az=1
if uint32(d)<24320{goto ar
}
aA=177
as:aB=int32(uint32(int32(uint32(d)>>8)-az)>>(uint(az)%32))+aA
ab=d&255
if d&256!=0{v=aB
w=ab-base.B2i32(uint32(ab)<96)+32
goto i
}
v=aB
w=ab+126
goto i
ar:aA=113
goto as
E:u= -1
bN= *_i32(a,uint32(l1)+24)
bO= *_i32(a,uint32(l1)+16)
bP=m.T0[bO].(func(*base.Module,int32,int32)int32)(m,27,bN)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
if bP<0{b=u
goto b
}
bR= *_i32(a,uint32(l1)+24)
bS= *_i32(a,uint32(l1)+16)
bT=m.T0[bS].(func(*base.Module,int32,int32)int32)(m,36,bR)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
if bT<0{b=u
goto b
}
bV= *_i32(a,uint32(l1)+24)
bW= *_i32(a,uint32(l1)+16)
bX=m.T0[bW].(func(*base.Module,int32,int32)int32)(m,40,bV)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
if bX<0{b=u
goto b
}
bZ= *_i32(a,uint32(l1)+24)
b0= *_i32(a,uint32(l1)+16)
b1=m.T0[b0].(func(*base.Module,int32,int32)int32)(m,81,bZ)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
if b1<0{b=u
goto b
}
goto F
J:aF=int32(uint32(c)>>8)&255
aG=1
if uint32(aF)<95{goto at
}
aH=177
au:aI=(aF-aG)>>(uint(aG)%32)+aH
ac=c&255
if c&256!=0{goto av
}
y=aI
z=ac+126
goto j
at:aH=113
goto au
av:y=aI
z=ac-base.B2i32(uint32(ac)<96)+32
goto j
K:cc=int32(*_u16(a,uint32(aJ<<1)+uint32(_consts[27])))
ad=cc+33
goto L
M:cd= *_i32(a,uint32(l1)+24)
ce= *_i32(a,uint32(l1)+16)
cf=m.T0[ce].(func(*base.Module,int32,int32)int32)(m,143,cd)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
if cf<0{goto d
}
aL=128
y=ad|aL
z=aK|aL
goto j
N:x= -1
ch= *_i32(a,uint32(l1)+24)
ci= *_i32(a,uint32(l1)+16)
cj=m.T0[ci].(func(*base.Module,int32,int32)int32)(m,27,ch)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
if cj<0{b=x
goto b
}
cl= *_i32(a,uint32(l1)+24)
cm= *_i32(a,uint32(l1)+16)
cn=m.T0[cm].(func(*base.Module,int32,int32)int32)(m,36,cl)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
if cn<0{b=x
goto b
}
cp= *_i32(a,uint32(l1)+24)
cq= *_i32(a,uint32(l1)+16)
cr=m.T0[cq].(func(*base.Module,int32,int32)int32)(m,40,cp)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
if cr<0{b=x
goto b
}
ct= *_i32(a,uint32(l1)+24)
cu= *_i32(a,uint32(l1)+16)
cv=m.T0[cu].(func(*base.Module,int32,int32)int32)(m,80,ct)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
if cv<0{b=x
goto b
}
goto s
goto s
}
func Fn8846(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var X,cG,bv,cH,aM,Y,E,aN,bw,cI,bx,cJ,aO,cK,ao,ap int32
var aq,by,bz,bA,ar,bB,Z,bC,cL,cM,cN,cO,aP,bD,bE,bF int32
var aQ,f,k,aR,o,aa,v,aS,as,ab,cP,cQ,bG,bH,aT,aU int32
var bI,aV,bJ,at,aW,bK,bL,bM,F,au,bN,aX,cR,bO,q,c int32
var ac,ad,d,e,p,l,r,aY,aZ,b,s,av,ae,aw,w,a0 int32
var cS,bP,a1,g,ax,af,cT,a2,a3,bQ,G,bR,cU,cV,x,bS int32
var cW,cX,H,bT,bU,bV,a4,a5,bW,a6,a7,a8,a9,ba,h,i int32
var cY,cZ,ag,bX,bY,bZ,b0,b1,b2,b3,b4,b5,b6,b7,b8,b9 int32
var ca,cb,ay,bb,I,j,ah,bc,bd,J,az,cc,cd,y,c0,c1 int32
var ce,cf,c2,c3,be,cg,bf,ai,K,bg,c4,ch,c5,bh,c6,aA int32
var aB,aC,ci,cj,ck,aD,cl,aj,L,N,n,t,O,P,Q,R int32
var c7,c8,cm,aE,bi,S,T,z,A,B,U,bj,c9,cn,da,co int32
var C,db,dc,bk,bl,aF,cp,u,V,bm,dd,cq,de,cr,D,df int32
var dg,cs,aG,ct,W,bn,bo,ak,dh,cu,di,bp,dj,aH,aI,aJ int32
var cv,cw,aK,cx,cy,aL,dk,cz,cA,bq,cB,al,cC,br,cD,cE int32
var am,an,dl,cF,dm,dn,do,dp,bs,bt,bu,dq,dr int32
_,_,_,_,_,_,_,_=cH,cK,cS,c6,c9,dd,dj,dn
X=0
cG=m.G0
bv=cG-32
m.G0=bv
cH=Fn37901(m,X,X,X)
a=m.M
if l4==0{Z=l5
goto d
}
aM=l4
Y=X
E=l5
aN=X
L:bw=1
cI=int32(*_u8(a,uint32(E)))
if cI==0{goto M
}
bx=Fn37901(m,0,E,aM)
a=m.M
switch bx+2{case 0,1:goto N
case 2:bA=Y
ar=E
bB=aN
goto O
default:}
cJ=int32(*_u8(a,uint32(E)))
ao=bx
ap=cJ
aq=Y
m:by=ao+E
bz=aM-ao
if bz!=0{aM=bz
Y=ap
E=by
aN=aq
goto L
}
bA=ap
ar=by
bB=aq
O:switch bA&255-10{case 0:goto P
default:Z=ar
case 3:goto n
}
d:bC=l5-Z+l4
cL=Fn11462(m,l4+bC+1)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
cN=Fn13254(m)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
aP=l0
bD=l1
bE=l2
bF=l3
aQ=l4
f=l5
k=Z
aR=1
o=cL
aa=l1&255
v=bv
aS=bC
as=cN
ab=l5
Q:cP= *(*int32)(unsafe.Add(a,_consts[28]))
if cP!=0{bs=o
bt=as
bu=ab
goto e
}
if uint32(f)<uint32(k){goto R
}
if base.B2i32(f==k)&aR!=0{goto o
}
bN=f
S:aF=bN
cp=0
T:u=aF
V=cp
f:switch V+2{case 0,1:goto U
case 2:cs=V
goto p
case 3:goto q
default:cr=V
}
V:D=u+cr
if uint32(k)<=uint32(D){u=D
V=0
goto f
}
df=int32(*_u8(a,uint32(D)))
if df==0{u=D
V=1
goto f
}
dg=Fn37901(m,0,D,k-D)
a=m.M
u=D
V=dg
goto f
M:ao=bw
ap=0
aq=Y
goto m
N:aO=0
cK=Fn37901(m,aO,aO,aO)
a=m.M
ao=bw
ap=Y
aq=aN
goto m
n:Z=ar-1
goto d
P:if bB&255!=13{goto n
}
Z=ar-2
goto d
a:return 0
e:Fn11415(m,bs)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
if aP!=0{goto W
}
r:m.G0=v+32
return bt
X:Fn13315(m,as)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
bs=o
bt=0
bu=ab
goto e
o:goto X
s:cE=0
*_u8(a,uint32(bq))=uint8(cE)
am=bq-al
an=Fn11462(m,(am+28)&-8)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
*_i32(a,uint32(an)+16)=am
*_i64(a,uint32(an)+8)=0
*_i64(a,uint32(an))=94489280513
cF=an+20
if am!=0{goto Y
}
Z:dm=0
*_u8(a,uint32(am+cF))=uint8(dm)
*_i32(a,uint32(v)+16)=262
*_i32(a,uint32(v)+8)=an
dn=Fn13302(m,as,v+8)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
if 0<cA{aQ=cz
f=cD
k=cB
aR=cE
o=al
aS=cC
ab=br
goto Q
}
bs=al
bt=as
bu=br
goto e
aa:aX=bE&255
cR=int32(*_u8(a,uint32(F)))
if aX!=cR{aF=F
cp=au
goto T
}
bO=F+1
q=aQ
c=bO
ac=bO
ad=au
d=k
e=o
p=o
l=aS
r=ab
g:aY=0
switch ad+2{case 0,1:goto ab
case 2:I=c
j=ac
ah=e
goto h
case 3:goto ac
default:}
aZ=2
t:b=ac
s=ad
av=aY
ae=aY
aw=aZ
w=aY
i:switch aw{case 0:goto ad
case 1:goto ae
default:}
switch w-1{case 0:goto af
case 1:goto ag
default:}
h=b+s
i=w
ah:if uint32(d)<=uint32(h){goto u
}
cY=int32(*_u8(a,uint32(h)))
if cY!=0{goto ai
}
ag=1
aj:switch ag+2{case 0,1:bX=h
bY=ag
bZ=i
b0=i
b1=i
goto v
case 2:goto u
case 3:b2=h
b3=ag
b4=i
b5=i
b6=i
goto w
default:b7=h
b8=ag
b9=i
ca=i
cb=i
}
ak:b=b7
s=b8
av=b9
ae=ca
aw=2
w=cb
goto i
al:if au!=0{goto aa
}
bN=F
goto S
R:cQ=int32(*_u8(a,uint32(f)))
if cQ!=0{goto am
}
an:bH=int32(*_u8(a,uint32(f)))
if bH==aa{at=f
aW=bD
goto x
}
aT=bH
aU=f
ao:bI=aT&255
if base.B2i32(5<=uint32(bI-9))&base.B2i32(bI!=32)!=0{goto ap
}
aV=aU+1
bJ=int32(*_u8(a,uint32(aV)))
if bJ!=aa{aT=bJ
aU=aV
goto ao
}
at=aV
aW=bD
x:if uint32(at)<uint32(k){goto aq
}
bK=f
ar:bL=255
if aW&bL==bE&bL{goto as
}
bM=f
at:F=bM
au=1
au:if aR&base.B2i32(F==k)==0{goto al
}
goto o
am:bG=Fn37901(m,0,f,k-f)
a=m.M
if bG!=1{F=f
au=bG
goto au
}
goto an
ap:at=aU
aW=aT
goto x
aq:bK=at
goto ar
as:bM=bK
goto at
b:B=S
U=T
j:switch U+2{case 0,1:goto av
case 2:bk=U
goto y
case 3:goto z
default:co=U
}
aw:C=B+co
if uint32(d)<=uint32(C){B=C
U=0
goto j
}
db=int32(*_u8(a,uint32(C)))
if db==0{B=C
U=1
goto j
}
dc=Fn37901(m,0,C,d-C)
a=m.M
B=C
U=dc
goto j
A:bi=aE+(c^ -1)
if bi!=0{goto ax
}
ay:S=aE
T=0
z=bi+e
A=aE
goto b
az:aE=h
goto A
aA:cm=base.B2i32(uint32(d)<uint32(j))
S=j-cm
T=0
z=az
A=J-cm&base.B2i32(j==J)
goto b
c:if uint32(t)<=uint32(n){q=L
c=N
ac=n
ad=0
d=t
e=O
p=P
l=Q
r=R
goto g
}
c7=int32(*_u8(a,uint32(n)))
if c7==0{q=L
c=N
ac=n
ad=1
d=t
e=O
p=P
l=Q
r=R
goto g
}
c8=Fn37901(m,0,n,t-n)
a=m.M
q=L
c=N
ac=n
ad=c8
d=t
e=O
p=P
l=Q
r=R
goto g
h:if I==d{goto aB
}
bc=j-I
if bc!=0{goto aC
}
aD:bd=bc+ah
J=j
aE:if l!=0{goto aF
}
aG:az=bd+l
if aP==0{goto aH
}
cd=0
y=Fn11221(m,aP,cd,cd,v+28)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
if y==0{goto aA
}
c1= *_i32(a,uint32(v)+28)
ce=c1+q
cf=Fn11463(m,p,ce)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
Fn11415(m,r)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
be= *_i32(a,uint32(v)+28)
if be==0{aj=y
goto k
}
cg=0
bf=be
ai=cg
K=y
bg=cg
aI:c4=int32(*_u8(a,uint32(K)))
if c4==0{goto aJ
}
ch=Fn37901(m,0,K,bf)
a=m.M
switch ch+2{case 0,1:goto aK
case 2:ck=ai
aD=K
cl=bg
goto aL
default:}
c5=int32(*_u8(a,uint32(K)))
aA=ch
aB=c5
aC=ai
B:ci=aA+K
cj=bf-aA
if cj!=0{bf=cj
ai=aB
K=ci
bg=aC
goto aI
}
ck=aB
aD=ci
cl=aC
aL:switch ck&255-10{case 0:goto aM
default:aj=aD
case 3:goto C
}
k:L=ce
N=y
n=y
t=aj
O=cf+(az-p)
P=cf
Q=y+be-aj
R=y
goto c
ac:aZ=1
goto t
ab:aZ=0
goto t
D:bb=ay-c
if bb!=0{goto aN
}
aO:I=ay
j=ay
ah=bb+e
goto h
aP:switch i-1{case 0:ay=h
goto D
case 1:goto az
default:I=c
j=h
ah=e
goto h
}
u:goto aP
w:b=b2
s=b3
av=b4
ae=b5
aw=1
w=b6
goto i
v:b=bX
s=bY
av=bZ
ae=b0
aw=0
w=b1
goto i
ae:bP=s
a1=av
g=0
ax=b^ -1+d
aQ:af=b+g
switch a1-1{case 0:goto aR
case 1:goto aS
default:}
G=af+1
bR=int32(*_u8(a,uint32(af)))
if aX!=bR{goto aT
}
if uint32(G)<uint32(d){goto aU
}
aV:aE=b+g+1
goto A
ad:a0=0
cS=Fn37901(m,a0,a0,a0)
a=m.M
b2=b
b3=s
b4=ae
b5=ae
b6=w
goto w
E:b7=b+g+1
b8=a6
b9=a6
ca=a7
cb=a7
goto ak
F:bX=b+g+1
bY=a5
bZ=a5
b0=bW
b1=w
goto v
aW:a4=2
switch H+a4{case 0,1:a5=H
bW=a4
goto F
case 2:goto aV
default:a6=H
a7=a4
goto E
}
aX:goto aW
G:bV=1
bP=bT
a1=bU
g=g+bV
ax=ax-bV
goto aQ
aU:cW=int32(*_u8(a,uint32(G)))
if cW!=0{goto aY
}
H=1
aZ:if H!=1{goto aX
}
bT=H
bU=2
goto G
H:ay=b+g+1
goto D
a0:cU=int32(*_u8(a,uint32(G)))
if cU!=0{goto a1
}
x=1
a2:if x==1{goto a3
}
bS=1
switch x+2{case 0,1:a5=x
bW=bS
goto F
case 2:goto H
default:a6=x
a7=bS
goto E
}
aR:L=q
N=c
n=b+g+1
t=d
O=e
P=p
Q=l
R=r
goto c
aS:cT=int32(*_u8(a,uint32(af)))
if aX!=cT{goto a4
}
a3=b-c+g
if a3!=0{goto a5
}
a6:bQ=b+g+1
L=q
N=bQ
n=bQ
t=d
O=a3+e
P=p
Q=l
R=r
goto c
a4:a2=b-c+g-1
if a2!=0{goto a7
}
a8:S=af
T=bP
z=a2+e
A=af
goto b
a7:base.MemoryCopy(m,e,c,a2)
goto a8
a5:base.MemoryCopy(m,e,c,a3)
goto a6
aT:if bF== -1{goto I
}
if bF!=base.I32_extend8_s(bR){goto I
}
if uint32(G)<uint32(d){goto a0
}
goto H
I:h=b+g+1
i=a1
goto ah
a1:cV=Fn37901(m,0,G,ax)
a=m.M
x=cV
goto a2
a3:bT=x
bU=x
goto G
aY:cX=Fn37901(m,0,G,ax)
a=m.M
H=cX
goto aZ
af:a9=b+s
ba=a9-c
if ba!=0{goto a9
}
ba:L=q
N=a9
n=a9
t=d
O=ba+e
P=p
Q=l
R=r
goto c
ag:a8=b+(c^ -1)
if a8!=0{goto bb
}
bc:S=b
T=s
z=a8+e
A=b
goto b
bb:base.MemoryCopy(m,e,c,a8)
goto bc
a9:base.MemoryCopy(m,e,c,ba)
goto ba
ai:cZ=Fn37901(m,0,h,d-h)
a=m.M
ag=cZ
goto aj
aN:base.MemoryCopy(m,e,c,bb)
goto aO
aB:bd=ah
J=I
goto aE
aC:base.MemoryCopy(m,ah,I,bc)
goto aD
aF:base.MemoryCopy(m,bd,d,l)
goto aG
aH:cc=0
if uint32(j)<=uint32(d){S=j
T=cc
z=az
A=J
goto b
}
S=j-1
T=cc
z=az
A=J-base.B2i32(j==J)
goto b
aJ:aA=1
aB=0
aC=ai
goto B
aK:bh=0
c6=Fn37901(m,bh,bh,bh)
a=m.M
aA=1
aB=ai
aC=bg
goto B
C:aj=aD-1
goto k
aM:if cl&255!=13{goto C
}
aj=aD-2
goto k
ax:base.MemoryCopy(m,e,c,bi)
goto ay
bd:bl=B-A
if bl!=0{goto be
}
bf:cz=q
cA=bk
bq=z+bl
cB=d
al=p
cC=l
br=r
cD=B+bk
goto s
y:goto bd
z:cn=1
da=int32(*_u8(a,uint32(B)))
if da==aa{bk=cn
goto y
}
co=cn
goto aw
av:bj=0
c9=Fn37901(m,bj,bj,bj)
a=m.M
goto z
be:base.MemoryCopy(m,z,A,bl)
goto bf
bg:aG=u-aF
if aG!=0{goto bh
}
bi:if aG==0{aL=o
goto l
}
ct=0
W=o
bn=aG
bo=ct
ak=ct
bj:dh=int32(*_u8(a,uint32(W)))
if dh==0{goto bk
}
cu=Fn37901(m,0,W,bn)
a=m.M
switch cu+2{case 0,1:goto bl
case 2:aK=W
cx=bo
cy=ak
goto bm
default:}
di=int32(*_u8(a,uint32(W)))
aH=cu
aI=ak
aJ=di
J:cv=aH+W
cw=bn-aH
if cw!=0{W=cv
bn=cw
bo=aI
ak=aJ
goto bj
}
aK=cv
cx=aI
cy=aJ
bm:switch cy&255-10{case 0:goto bn
default:aL=aK
case 3:goto K
}
l:dk=int32(*_u8(a,uint32(u)))
cz=aQ
cA=cs
bq=aL
cB=k
al=o
cC=aS
br=ab
cD=u+base.B2i32(dk==aa)
goto s
p:goto bg
q:cq=1
de=int32(*_u8(a,uint32(u)))
if de==aa{cs=cq
goto p
}
cr=cq
goto V
U:bm=0
dd=Fn37901(m,bm,bm,bm)
a=m.M
goto q
bh:base.MemoryCopy(m,o,aF,aG)
goto bi
bk:aH=1
aI=ak
aJ=0
goto J
bl:bp=0
dj=Fn37901(m,bp,bp,bp)
a=m.M
aH=1
aI=bo
aJ=ak
goto J
K:aL=aK-1
goto l
bn:if cx&255!=13{goto K
}
aL=aK-2
goto l
Y:base.MemoryCopy(m,cF,al,am)
goto Z
W:Fn11415(m,bu)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
goto r
goto r
}
func Fn11343(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var C,d,b,D,E,F,G,H,I,J,K,L,N,O,P,Q int32
var R,e,S,T,U,V,t,W,X,Y,Z,c,aa,ab,ac,ad int32
var u,ae,af,ag,ah,v,ai,aj,ak,al,am,an,ao,ap,w,x int32
var aq,ar,as,at,au,av,aw,ax,ay,az,aA,aB,f,aC,aD,aE int32
var aF,aG,aH,aI,aJ,g,aK,aL,aM,aN,aO,aP,aQ,aR,n,aS int32
var aT,aU,aV,k,aW,aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7 int32
var a8,a9,ba,bb,bc,bd,y,o,z,be,bf,bg,bh,bi,bj,bk int32
var bl,bm,bn,p,bo,bp,A,bq,br,bs,bt,bu,bv,bw,bx,by int32
var bz,bA,bB,l,bC,bD,bE,bF,bG,bH,bI,bJ,h,bK,bL,bM int32
var bN,bO,bP,bQ,bR,i,bS,bT,bU,bV,bW,bX,bY,bZ,q,b0 int32
var b1,b2,b3,b4,b5,j,b6,b7,b8,b9,r,ca,B,cb,cc,s int32
var cd,ce,cf,cg,ch,ci int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=D,F,H,J,L,O,Q,S,U,W,Y,aa,ac,ae,ag,ai
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=ak,am,ao,aq,as,au,aw,ay,aA,aC,aE,aG,aI,aK,aM,aO
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=aQ,aS,aU,aW,aY,a0,a2,a4,a6,a8,ba,bc,be,bg,bi,bk
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=bm,bo,bq,bs,bu,bw,by,bA,bC,bE,bG,bI,bK,bM,bO,bQ
_,_,_,_,_,_,_,_,_,_,_,_,_=bS,bU,bW,bY,b0,b2,b4,b6,b8,cb,cd,cf,ch
C=m.G0
d=C-48
m.G0=d
b= *(*int32)(unsafe.Add(a,_consts[29]))
D=Fn37951(m,9165945,2,1,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if l0&268435456!=0{goto B
}
C:if l0&1==0{goto D
}
H=Fn37951(m,8867844,5,1,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if l0&33554432==0{goto E
}
J=Fn37951(m,9716809,2,1,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
F:L=Fn37951(m,9006200,3,1,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if l0&1024!=0{goto g
}
h:e=0
G:if l3&2==0{c=e
goto d
}
if l0&1073741824!=0{goto H
}
if 0<=l0{c=e
goto d
}
if e!=0{goto I
}
J:W=Fn37951(m,9716809,2,1,b)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
I:Y=Fn37951(m,8765764,3,1,b)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
c=0
d:if l0&16777216!=0{goto K
}
v=1022
if l0&v==v{goto L
}
if l0&2!=0{goto M
}
x=12
if l0&x==x{goto N
}
if l0&4==0{goto O
}
if c!=0{goto P
}
Q:aq=Fn37951(m,9716809,2,1,b)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
P:as=Fn37951(m,8905609,5,1,b)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
i:f=0
j:if l0&16!=0{goto R
}
if l0&32==0{g=f
goto k
}
if f!=0{goto S
}
T:aG=Fn37951(m,9716809,2,1,b)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
S:aI=Fn37951(m,8949786,6,1,b)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
g=0
k:if l0&64!=0{goto U
}
if l0&128==0{j=g
goto e
}
if g!=0{goto V
}
W:aO=Fn37951(m,9716809,2,1,b)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
V:if l0&134217728!=0{goto X
}
Y:n=l0&551550976
if n!=2097152{goto Z
}
aU=Fn37951(m,9607023,7,1,b)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
c:bc=Fn37951(m,8423666,5,1,b)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if l0&14680064==0{goto l
}
y=l0&6291456
o=l0&8388608
if o!=0{goto aa
}
z=0
ab:if z!=0{goto l
}
be=Fn37951(m,9165945,2,1,b)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if y==0{goto ac
}
bg=Fn37951(m,8842416,4,1,b)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if o==0{goto m
}
bi=Fn37951(m,9716809,2,1,b)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
ad:bk=Fn37951(m,8850815,6,1,b)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
m:bm=Fn37942(m,93,b)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
l:p=0
if l0&2095104==p{j=p
goto e
}
bo=Fn37951(m,9165920,5,1,b)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
A=1046528
if l0&A==A{goto ae
}
if l0&2048==0{goto af
}
bs=Fn37951(m,8793884,4,1,b)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if l0&4096==0{goto ag
}
bu=Fn37951(m,9716809,2,1,b)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
ah:bw=Fn37951(m,8905609,5,1,b)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
if l0&8192!=0{goto n
}
o:l=0
ai:if l0&16384!=0{goto aj
}
if l0&32768==0{h=l
goto p
}
if l!=0{goto ak
}
al:bG=Fn37951(m,9716809,2,1,b)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
ak:bI=Fn37951(m,8949786,6,1,b)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
h=0
p:if l0&65536!=0{goto am
}
if l0&131072==0{i=h
goto q
}
if h!=0{goto an
}
ao:bO=Fn37951(m,9716809,2,1,b)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
an:bQ=Fn37951(m,8423666,5,1,b)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
i=0
q:if l0&262144!=0{goto ap
}
if l0&524288==0{q=i
goto r
}
if i!=0{goto aq
}
ar:bW=Fn37951(m,9716809,2,1,b)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
aq:bY=Fn37951(m,8987399,8,1,b)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
as:q=0
r:if l0&1048576!=0{goto at
}
au:b4=Fn37942(m,93,b)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
j=p
e:if l0&256==0{s=j
goto s
}
if j==0{goto av
}
aw:b8=Fn37951(m,8522623,6,1,b)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
r=0
if l1==r{s=r
goto s
}
ca= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(d))=ca+20
if l2!=0{goto ax
}
B=9522060
ay:cb=Fn37939(m,b,B,d)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
s=r
s:if l0&512==0{goto b
}
if s==0{goto az
}
t:cf=Fn37951(m,8987399,8,1,b)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
b:ch=Fn37942(m,93,b)
a=m.M
ci=m.ExcPending
if ci==0{m.G0=d+48
return
}
a:return
B:F=Fn37942(m,33,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto C
u:Q=Fn37951(m,8867817,3,1,b)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto h
g:O=Fn37951(m,9716809,2,1,b)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto u
E:if l0&1024==0{goto h
}
goto g
D:if l0&33554432!=0{goto F
}
if l0&1024!=0{goto u
}
e=1
goto G
H:if e==0{goto aA
}
aB:U=Fn37951(m,9418784,3,1,b)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
t=0
if l0<t{goto J
}
c=t
goto d
aA:S=Fn37951(m,9716809,2,1,b)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto aB
K:if c==0{goto aC
}
aD:ac=Fn37951(m,8549002,5,1,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if l1==0{goto b
}
u= *_i32(a,uint32(l1)+4)
if l2!=0{goto aE
}
*_i32(a,uint32(d)+32)=u+20
ag=Fn37939(m,b,9522060,d+32)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto b
aC:aa=Fn37951(m,9716809,2,1,b)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto aD
aE: *_i32(a,uint32(d)+16)=u+20
ae=Fn37939(m,b,9522446,d+16)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto b
L:if c==0{goto aF
}
aG:ak=Fn37951(m,8406301,3,1,b)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto b
aF:ai=Fn37951(m,9716809,2,1,b)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto aG
v:aA=Fn37951(m,8787396,4,1,b)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto i
w:ay=Fn37951(m,9716809,2,1,b)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto v
N:if c!=0{goto v
}
goto w
x:aw=Fn37951(m,8879606,4,1,b)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto i
y:au=Fn37951(m,9716809,2,1,b)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto x
O:if l0&8==0{f=c
goto j
}
if c!=0{goto x
}
goto y
M:if c==0{goto aH
}
aI:ao=Fn37951(m,8793884,4,1,b)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
w=12
if l0&w==w{goto w
}
if l0&4!=0{goto Q
}
if l0&8!=0{goto y
}
f=0
goto j
aH:am=Fn37951(m,9716809,2,1,b)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto aI
R:if f==0{goto aJ
}
aK:aE=Fn37951(m,8842416,4,1,b)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if l0&32!=0{goto T
}
g=0
goto k
aJ:aC=Fn37951(m,9716809,2,1,b)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto aK
U:if g==0{goto aL
}
aM:aM=Fn37951(m,8850815,6,1,b)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if l0&128!=0{goto W
}
j=0
goto e
aL:aK=Fn37951(m,9716809,2,1,b)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto aM
X:aQ=Fn37942(m,33,b)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
goto Y
aN:k=l0&12582912
if k==0{goto z
}
if l0&538968064!=0{goto z
}
aW=Fn37951(m,9605944,5,1,b)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
goto c
Z:if n!=536870912{goto aN
}
aS=Fn37951(m,9603552,6,1,b)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
goto c
z:if 551550974<uint32(n-1){goto c
}
aY=Fn37942(m,91,b)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if l0&536870912==0{goto aO
}
a0=Fn37951(m,8395791,5,1,b)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if l0&2097152==0{goto aP
}
a2=Fn37951(m,9716809,2,1,b)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
aQ:a4=Fn37951(m,9067661,6,1,b)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if k==0{goto f
}
aR:a6=Fn37951(m,9716809,2,1,b)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
aS:a8=Fn37951(m,8830266,4,1,b)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
f:ba=Fn37951(m,9607421,2,1,b)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
goto c
aP:if k==0{goto f
}
goto aR
aO:if l0&2097152!=0{goto aQ
}
if k!=0{goto aS
}
goto f
aa:z=y
goto ab
ac:if o!=0{goto ad
}
goto m
ae:bq=Fn37951(m,8406301,3,1,b)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
goto as
A:bA=Fn37951(m,8879606,4,1,b)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
goto o
n:by=Fn37951(m,9716809,2,1,b)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
goto A
ag:if l0&8192==0{goto o
}
goto n
af:if l0&4096!=0{goto ah
}
if l0&8192!=0{goto A
}
l=1
goto ai
aj:if l==0{goto aT
}
aU:bE=Fn37951(m,8842416,4,1,b)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
if l0&32768!=0{goto al
}
h=0
goto p
aT:bC=Fn37951(m,9716809,2,1,b)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
goto aU
am:if h==0{goto aV
}
aW:bM=Fn37951(m,8850815,6,1,b)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
if l0&131072!=0{goto ao
}
i=0
goto q
aV:bK=Fn37951(m,9716809,2,1,b)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
goto aW
ap:if i==0{goto aX
}
aY:bU=Fn37951(m,8522623,6,1,b)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
if l0&524288!=0{goto ar
}
q=0
goto r
aX:bS=Fn37951(m,9716809,2,1,b)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
goto aY
at:if q==0{goto aZ
}
a0:b2=Fn37951(m,8867817,3,1,b)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
goto au
aZ:b0=Fn37951(m,9716809,2,1,b)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
goto a0
av:b6=Fn37951(m,9716809,2,1,b)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
goto aw
ax:B=9522446
goto ay
az:cd=Fn37951(m,9716809,2,1,b)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
goto t
goto t
}
func Fn11583(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var cL,cM,cN,c,aY,aZ,cO,o,cP,J,cQ,cR,cS,aa,e,ab int32
var cT,ac,ad,cU,cV,cW,cX,cY,a0,a1,cZ,K,c0,a2,c1,a3 int32
var c2,c3,ae,L,A,a4,af,a5,a6,ag,p,c4,a7,N,ah,a8 int32
var c5,c6,c7,B,q,ai,c8,a9,aj,ba,bb,bc,ak,bd,be,C int32
var bf,al,bg,am,D,E,an,c9,da,bh,bi,bj,O,P,db,dc int32
var dd,bk,ao,bl,ap,F,G,aq,de,df,bm,bn,bo,Q,R,dg int32
var dh,di,bp,dj,bq,br,dk,dl,ar,g,h,i,j,dm,bs,bt int32
var as,at,bu,dn,bv,do,bw,au,bx,av,dp,dq,by,r,s,t int32
var u,aw,bz,dr,ds,bA,bB,bC,bD,bE,bF,bG,dt,du,dv,dw int32
var dx,bH,dy,bI,bJ,dz,dA,dB,v,w,f,x,dC,dD,dE,d int32
var dF,b,dG,ax,dH,dI,dJ,bK,dK,bL,dL,bM,ay,az,dM,dN int32
var dO,bN,dP,bO,bP,dQ,dR,bQ,bR,dS,aA,bS,bT,dT,bU,aB int32
var aC,H,aD,dU,dV,dW,dX,dY,dZ,d0,d1,d2,d3,d4,d5,bV int32
var aE,bW,bX,d6,aF,d7,bY,bZ,b0,b1,d8,b2,d9,aG,b3,b4 int32
var S,aH,b5,aI,T,ea,b6,aJ,eb,b7,aK,aL,b8,b9,ec,aM int32
var ca,ed,aN,aO,aP,ee,cb,y,U,cc,V,k,cd,W,X,ce int32
var cf,ef,cg,ch,ci,eg,cj,aQ,aR,ck,aS,eh,l,ei,cl,I int32
var cm,cn,aT,co,cp,cq,cr,cs,ct,cu,aU,aV,z,cv,cw,cx int32
var cy,cz,cA,ej,ek,el,em,en,cB,eo,cC,ep,cD,eq,cE,er int32
var es,et,eu,ev,ew,ex,ey,ez,eA,eB,eC,eD,eE,cF,eF,cG int32
var eG,cH,cI,Y int32
var aW,n,eH,Z,aX,cJ,cK,eI,eJ,eK,eL,eM,eN,eO,eP,eQ int64
var eR,eS,eT,eU,eV,eW,eX,eY,eZ int64
_,_=dU,dY
cL=m.G0
cM=m.G4
if cL-cM<65536{goto z
}
cN=m.G0
c=cN-160
m.G0=c
aW=0
*_i64(a,uint32(c)+120)=aW
*_i64(a,uint32(c)+128)=aW
*_i64(a,uint32(c)+136)=aW
aY=0
aZ= *_i32(a,uint32(l1))
if aZ==aY{Y=aY
goto e
}
cO=base.B2i32(l3==1)
if l3==1{goto A
}
o=2
B:cP= *(*int32)(unsafe.Add(a,_consts[30]))
if l2!=0{goto C
}
J=cP
D:cQ=int32(*(*uint8)(unsafe.Add(a,_consts[31])))
cR= *(*int32)(unsafe.Add(a,_consts[32]))
cS= *(*int32)(unsafe.Add(a,_consts[33]))
aa=aZ
e=l1
ab=0
E:cT=Fn37997(m,aa)
a=m.M
ac= *_i32(a,uint32(e)+4)
ad= *_i32(a,uint32(e)+28)
if ad!=0{goto F
}
a0=aa
a1=0
G:cZ= *(*int32)(unsafe.Add(a,_consts[34]))
K=m.T0[cZ].(func(*base.Module,int32,int32,int32)int32)(m,a0,cT,1)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
a2=0
if base.B2i32(l3==2)==a2{goto H
}
a3=a2
I:c2=int32(*(*uint8)(unsafe.Add(a,_consts[31])))
if c2!=1{ah=0
goto k
}
c3= *(*int32)(unsafe.Add(a,_consts[35]))
ae=c3<<2
L=(ae+7)& -8
A= *(*int32)(unsafe.Add(a,_consts[36]))
a4= *_i32(a,uint32(A)+4)
af= *_i32(a,uint32(A))
if uint32(L)<=uint32(a4-af){goto J
}
a5=L+16
a6=a4-A
if uint32(a6)<uint32(a5){goto K
}
ag=a6
L:p=Fn11462(m,ag)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
*_i32(a,uint32(p)+8)=A
*(*int32)(unsafe.Add(a,_consts[36]))=p
*_i32(a,uint32(p)+4)=ag+p
a7=p+16
*_i32(a,uint32(p))=a7+L
N=a7
M:if ae==0{ah=N
goto k
}
base.MemoryFill(m,N,int32(0),ae)
ah=N
k:n= *_i64(a,uint32(e)+16)
a8=base.I32_wrap_i64(n)
if a8==0{goto N
}
if n&7!=0{B=a8
aX=n
goto l
}
if l0==0{Z=n
goto m
}
if n==2048{Z=n
goto m
}
c5= *_i32(a,uint32(l0)+4)
c6= *_i32(a,uint32(e))
*_i32(a,uint32(c)+116)=c6
*_i32(a,uint32(c)+112)=c5
Fn13870(m,o,8891029,c+112)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
eH= *_i64(a,uint32(e)+16)
Z=eH
m:B=base.I32_wrap_i64(Z)|1
aX=Z
l:q= *_i32(a,uint32(e)+8)
if q!=0{goto O
}
bp=9844351
if l0!=0{goto P
}
bq=bp
br=bp
Q:dk= *_i32(a,uint32(e))
*_i32(a,uint32(c)+88)=dk
*_i32(a,uint32(c)+84)=bq
*_i32(a,uint32(c)+80)=br
Fn13870(m,32,9552910,c+80)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
ar=0
g=B
h=ar
i=ar
j=ar
n:if l0!=0{goto R
}
cK= *_i64(a,uint32(e)+16)
if cK&64==0{goto S
}
if cK&16==0{v=g
w=h
f=i
x=j
goto c
}
bA=9844351
bB=g
bC=bA
bD=h
bE=i
bF=j
bG=bA
T:dt= *_i32(a,uint32(e))
*_i32(a,uint32(c)+40)=dt
*_i32(a,uint32(c)+36)=bC
*_i32(a,uint32(c)+32)=bG
Fn13870(m,o,8523755,c+32)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
v=bB
w=bD
f=bE
x=bF
c:dC=Fn13712(m,K,cO)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
dE= *(*int32)(unsafe.Add(a,_consts[37]))
d=m.T0[dE].(func(*base.Module,int32)int32)(m,dC)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
b=Fn11413(m,92)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
*_i32(a,uint32(b)+64)=a3
*_i32(a,uint32(b)+60)=cS
*_i32(a,uint32(b)+56)=ac
ax=0
*_i32(a,uint32(b)+52)=ax
eI=int64(uint64(aX)>>32)
*_u32(a,uint32(b)+48)=uint32(eI)
*_i32(a,uint32(b)+44)=cQ&base.B2i32(cR!= -1)
*_i32(a,uint32(b)+40)=a1
*_i32(a,uint32(b)+36)=ah
*_i32(a,uint32(b)+32)=ax
*_i32(a,uint32(b)+24)=x
*_i32(a,uint32(b)+20)=w
*_i32(a,uint32(b)+16)=ax
*_i32(a,uint32(b)+12)=l0
*_i32(a,uint32(b)+8)=K
*_i32(a,uint32(b)+4)=v
dH=1
*_u8(a,uint32(b))=uint8(dH)
eJ= *_i64(a,uint32(c)+120)
*_i64(a,uint32(b)+68)=eJ
eK= *_i64(a,uint32(c)+128)
*_i64(a,uint32(b)+76)=eK
eL= *_i64(a,uint32(c)+136)
*_i64(a,uint32(b)+84)=eL
*_i32(a,uint32(c)+152)=13
*_i32(a,uint32(c)+144)=b
dI=Fn13284(m,J,d,c+144)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
if dI!=0{goto U
}
Fn38023(m,b)
a=m.M
bK= *_i32(a,uint32(d)+4)
if bK&64!=0{goto f
}
dK= *_i32(a,uint32(d))
bL=dK-1
*_i32(a,uint32(d))=bL
if bL!=0{goto f
}
if bK&128!=0{goto V
}
Fn11415(m,d)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
f:bM= *_i32(a,uint32(e))
if bM==0{goto o
}
ay=bM
az=e
W:dM=Fn37997(m,ay)
a=m.M
dN=Fn13250(m,J,ay,dM)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
if dN!=0{goto X
}
Y:bQ=az+32
bR= *_i32(a,uint32(bQ))
if bR!=0{ay=bR
az=bQ
goto W
}
o:Fn11584(m,l1,ab,J)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
Y= -1
e:m.G0=c+160
return Y
z:base.Wasm_trap_unreachable()
for{}
A:o=32
goto B
C:J=l2
goto D
Z:Y=0
goto e
F:cU=Fn37997(m,ad)
a=m.M
cV= *(*int32)(unsafe.Add(a,_consts[34]))
cW=m.T0[cV].(func(*base.Module,int32,int32,int32)int32)(m,ad,cU,1)
a=m.M
cX=m.ExcPending
if cX==0{cY= *_i32(a,uint32(e))
a0=cY
a1=cW
goto G
}
a:return 0
H:c1= *_i32(a,uint32(e)+24)
a3=c1
goto I
J: *_i32(a,uint32(A))=af+L
N=af
goto M
K:ag=a5
goto L
N:B=1
aX=n
goto l
U:aA= *_i32(a,uint32(b)+64)
if aA!=0{goto aa
}
ab:aG= *_i32(a,uint32(b)+4)
b3=int32(uint32(aG)>>14)&1
b4= *_i32(a,uint32(b)+20)
S=b3+b4
if f==0{goto p
}
if S==0{goto p
}
aH=0
if b4-1!=aH-b3{goto ac
}
b8=aH
b9=aG
ad:ec= *_i32(a,uint32(f+b8<<4)+8)
if ec&33554431==0{goto g
}
*_i32(a,uint32(b)+4)=b9|256
g:aM=S+1
ca=Fn11413(m,aM*20)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
*_i32(a,uint32(b)+28)=ca+20
if aM==0{goto q
}
aN=0
aO=f-16
aP=ca
ae:Fn11585(m,aP,aO,base.B2i32(aN==0),1)
a=m.M
ee=m.ExcPending
if ee!=0{goto a
}
cb=aN+1
if aM!=cb{aN=cb
aO=aO+16
aP=aP+20
goto ae
}
q:y=0
*_u8(a,uint32(b)+3)=uint8(y)
*_u16(a,uint32(b)+1)=uint16(y)
U= *_i32(a,uint32(b)+28)
if U==y{goto d
}
cc=12
V= *_i32(a,uint32(b)+20)
if uint32(cc)<=uint32(V){goto af
}
k=V
ag:if V==0{l=y
goto r
}
cd= *_i32(a,uint32(b))
if V!=1{goto ah
}
ck=cd
aS=y
ai:eh= *_i32(a,uint32(U+aS*20)+8)
*_i32(a,uint32(b))=int32(int64(int32(uint32(eh)>>19)&192<<(uint(aS<<1+2)%32))|int64(ck))
l=k
r:ei=int32(*_u8(a,uint32(b)+5))
if ei&64==0{goto d
}
cl= *_i32(a,uint32(U+l*20)+8)
if cl&100663296==0{goto d
}
if 11<uint32(l){goto d
}
I=int32(uint32(cl)>>19)&192
cm= *_i32(a,uint32(b))
cn=(0-k)&3
if cn!=0{goto aj
}
aU=l
aV=cm
ak:if 3<=uint32(k-9){goto al
}
cA=aV
am: *_i32(a,uint32(b))=cA
d:if l0!=0{goto an
}
ao:cF= *_i32(a,uint32(d)+4)
if cF&64!=0{goto h
}
eF= *_i32(a,uint32(d))
cG=eF-1
*_i32(a,uint32(d))=cG
if cG!=0{goto h
}
if cF&128!=0{goto ap
}
Fn11415(m,d)
a=m.M
eG=m.ExcPending
if eG!=0{goto a
}
h:cH=e+32
cI= *_i32(a,uint32(cH))
if cI!=0{aa=cI
e=cH
ab=ab+1
goto E
}
goto Z
s: *_i32(a,uint32(c)+96)=C
Fn13872(m,16,8924935,c+96)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
O:ai= *_i32(a,uint32(e)+12)
c8= *_i32(a,uint32(q+ai<<4)+8)
a9=c8&134217728
aj= *_i32(a,uint32(q)+8)
if aj&100663296!=0{goto aq
}
ba=B
ar:bb=int32(uint32(a9)>>13)|ba
bc= *_i32(a,uint32(q))
if bc== -1{goto as
}
ak=bc
at:bd=q+16
be=a9<<4>>31+ai
if aj&33554431==0{g=bb
h=be
i=bd
j=ak
goto n
}
if aj&16777216==0{goto t
}
if l0!=0{goto t
}
C= *_i32(a,uint32(q)+4)
bf=8866410
al=0
bg=int32(*_u8(a,uint32(C)))
if bg==al{O=bf
P=al
goto i
}
am=C+1
D=bf
E=bg
au:an=int32(*_u8(a,uint32(D)))
if an==0{goto av
}
if E==an{goto u
}
c9=Fn37838(m,E)
a=m.M
da=Fn37838(m,an)
a=m.M
if c9==da{goto u
}
O=D
P=E
i:db=Fn37838(m,P)
a=m.M
dc=int32(*_u8(a,uint32(O)))
dd=Fn37838(m,dc)
a=m.M
if db-dd==0{goto s
}
bk=8486166
ao=0
bl=int32(*_u8(a,uint32(C)))
if bl==ao{Q=bk
R=ao
goto j
}
ap=C+1
F=bk
G=bl
aw:aq=int32(*_u8(a,uint32(F)))
if aq==0{goto ax
}
if G==aq{goto v
}
de=Fn37838(m,G)
a=m.M
df=Fn37838(m,aq)
a=m.M
if de==df{goto v
}
Q=F
R=G
j:dg=Fn37838(m,R)
a=m.M
dh=int32(*_u8(a,uint32(Q)))
di=Fn37838(m,dh)
a=m.M
if dg-di==0{goto s
}
t:g=bb|8192
h=be
i=bd
j=ak
goto n
aq:ba=B|4096
goto ar
as:ak=ai
goto at
ay:O=bi
P=al
goto i
av:O=D
P=E
goto i
u:bh=1
bi=D+bh
bj=int32(*_u8(a,uint32(am)))
if bj!=0{am=am+bh
D=bi
E=bj
goto au
}
goto ay
az:Q=bn
R=ao
goto j
ax:Q=F
R=G
goto j
v:bm=1
bn=F+bm
bo=int32(*_u8(a,uint32(ap)))
if bo!=0{ap=ap+bm
F=bn
G=bo
goto aw
}
goto az
P:dj= *_i32(a,uint32(l0)+4)
bq=9362338
br=dj+20
goto Q
w:dz= *_i32(a,uint32(e))
*_i32(a,uint32(c)+8)=dz
*_i32(a,uint32(c)+4)=bI
*_i32(a,uint32(c))=bJ
Fn13870(m,o,8721855,c)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
goto o
aA:if ac!=0{v=r
w=s
f=t
x=u
goto c
}
dy= *_i32(a,uint32(l0)+4)
bI=9362338
bJ=dy+20
goto w
S:if ac!=0{v=g
w=h
f=i
x=j
goto c
}
bH=9844351
bI=bH
bJ=bH
goto w
aB:if aw&1==0{goto aA
}
dv= *_i32(a,uint32(l0)+4)
dw= *_i32(a,uint32(e))
*_i32(a,uint32(c)+52)=dw
*_i32(a,uint32(c)+48)=dv
Fn13870(m,o,9553246,c+48)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
Y= -1
goto e
R:dm= *_i32(a,uint32(K)+16)
if dm!=10{r=g
s=h
t=i
u=j
goto x
}
bs=K+20
bt=8846660
if bs==bt{goto aC
}
as=bs
at=bt
bu=10
aD:dn=int32(*_u8(a,uint32(as)))
bv=int32(*_u8(a,uint32(dn)+uint32(_consts[38])))
do=int32(*_u8(a,uint32(at)))
bw=int32(*_u8(a,uint32(do)+uint32(_consts[38])))
if bv==bw{goto aE
}
av=bv-bw
y:if av|g&8192!=0{r=g
s=h
t=i
u=j
goto x
}
dp= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(c)+64)=dp
Fn13870(m,32,8919324,c- -64)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
by=0
r=g|8192
s=by
t=23683280
u=by
x:aw= *_i32(a,uint32(l0)+16)
cJ= *_i64(a,uint32(e)+16)
if cJ&64==0{goto aB
}
if aw&1!=0{goto aF
}
bz=80
aG: *_i32(a,uint32(l0)+16)=aw|bz
if cJ&16==0{v=r
w=s
f=t
x=u
goto c
}
dr=int32(*_u8(a,uint32(l0)+16))
if dr&1!=0{v=r
w=s
f=t
x=u
goto c
}
ds= *_i32(a,uint32(l0)+4)
bB=r
bC=9362338
bD=s
bE=t
bF=u
bG=ds+20
goto T
aC:av=0
goto y
aH:av=0
goto y
aE:au=1
bx=bu-au
if bx!=0{as=as+au
at=at+au
bu=bx
goto aD
}
goto aH
aF:bz=16
goto aG
V:Fn38023(m,d)
a=m.M
goto f
X:bN=9844351
if l0!=0{goto aI
}
bO=bN
bP=bN
aJ:dQ= *_i32(a,uint32(az))
*_i32(a,uint32(c)+24)=dQ
*_i32(a,uint32(c)+20)=bP
*_i32(a,uint32(c)+16)=bO
Fn13870(m,o,8606025,c+16)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
goto Y
aI:dP= *_i32(a,uint32(l0)+4)
bO=dP+20
bP=9362338
goto aJ
aa:bS= *(*int32)(unsafe.Add(a,_consts[39]))
bT= *_i32(a,uint32(aA))
if bT!=0{goto aK
}
b0=bS
aL:b1=b0<<2
d8= *(*int32)(unsafe.Add(a,_consts[40]))
b2=0
*_i32(a,uint32(b1+d8))=b2
d9= *(*int32)(unsafe.Add(a,_consts[41]))
*_i32(a,uint32(d9+b1))=b2
goto ab
aK:dT= *(*int32)(unsafe.Add(a,_consts[42]))
bU=bT
aB=aA
aC=bS
H=dT
aM:if aC==H{goto aN
}
bV=bU
aE=aC
bW=H
aO:bX=aE<<2
d6= *(*int32)(unsafe.Add(a,_consts[40]))
*_i32(a,uint32(bX+d6))=bV
aF=aE+1
*(*int32)(unsafe.Add(a,_consts[39]))=aF
d7= *(*int32)(unsafe.Add(a,_consts[41]))
*_i32(a,uint32(bX+d7))=b
bY=aB+8
bZ= *_i32(a,uint32(bY))
if bZ!=0{bU=bZ
aB=bY
aC=aF
H=bW
goto aM
}
b0=aF
goto aL
aN:if H!=0{goto aP
}
aD=8
aQ: *(*int32)(unsafe.Add(a,_consts[42]))=aD
dU=28093196
dV= *(*int32)(unsafe.Add(a,_consts[40]))
dW=Fn11469(m,dV,aD<<2|4)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[40]))=dW
dY=28093200
dZ= *(*int32)(unsafe.Add(a,_consts[41]))
d0= *(*int32)(unsafe.Add(a,_consts[42]))
d1=Fn11469(m,dZ,d0<<2+4)
a=m.M
d2=m.ExcPending
if d2!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[41]))=d1
d3= *(*int32)(unsafe.Add(a,_consts[39]))
d4= *(*int32)(unsafe.Add(a,_consts[42]))
d5= *_i32(a,uint32(aB))
bV=d5
aE=d3
bW=d4
goto aO
aP:aD=H<<1
goto aQ
p:if f==0{goto q
}
goto g
ac:b5=aH
aI=aG
T=f+24
aR:ea= *_i32(a,uint32(T-16))
if ea&33554431!=0{goto aS
}
aJ=aI
aT:eb= *_i32(a,uint32(T))
if eb&33554431!=0{goto aU
}
aK=aJ
aV:aL=b5+2
if S&-2!=aL{b5=aL
aI=aK
T=T+32
goto aR
}
if S&1==0{goto g
}
b8=aL
b9=aK
goto ad
aS:b6=aI|256
*_i32(a,uint32(b)+4)=b6
aJ=b6
goto aT
aU:b7=aJ|256
*_i32(a,uint32(b)+4)=b7
aK=b7
goto aV
af:k=cc
goto ag
ah:W=U+28
X=2
ce=cd
cf=y
aW:ef= *_i32(a,uint32(W-20))
cg=19
ch=192
ci=int32(int64(int32(uint32(ef)>>(uint(cg)%32))&ch<<(uint(X)%32))|int64(ce))
*_i32(a,uint32(b))=ci
eg= *_i32(a,uint32(W))
cj=2
aQ=int32(int64(int32(uint32(eg)>>(uint(cg)%32))&ch<<(uint(X+cj)%32))|int64(ci))
*_i32(a,uint32(b))=aQ
aR=cf+cj
if k&14!=aR{W=W+40
X=X+4
ce=aQ
cf=aR
goto aW
}
if k&1==0{l=k
goto r
}
ck=aQ
aS=aR
goto ai
aj:aT=l<<1+2
co=l
cp=cm
cq=cn
aX:cr=1
cs=co+cr
ct=int32(int64(cp)|int64(I<<(uint(aT)%32)))
cu=cq-cr
if cu!=0{aT=aT+2
co=cs
cp=ct
cq=cu
goto aX
}
aU=cs
aV=ct
goto ak
al:z=aU<<1+8
cv=aV
cw=aU-12
aY:cx=4
cy=int32(int64(int32(int64(int32(int64(int32(int64(cv)|int64(I<<(uint(z-6)%32))))|int64(I<<(uint(z-cx)%32))))|int64(I<<(uint(z-2)%32))))|int64(I<<(uint(z)%32)))
cz=cw+cx
if cz!=0{z=z+8
cv=cy
cw=cz
goto aY
}
cA=cy
goto am
an:Fn11586(m,l0,b,d,16)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
ek=int32(*_u8(a,uint32(d)+20))
if ek!=95{goto b
}
el=int32(*_u8(a,uint32(d)+21))
if el!=95{goto b
}
em= *_i32(a,uint32(d)+16)
switch em-5{case 0:goto aZ
case 1:goto a0
case 2:goto a1
default:case 5:goto a2
case 6:goto a3
case 7:goto a4
case 8:goto a5
}
b:goto ao
a5:eY= *_i64(a,uint32(d)+20)
eZ= *_i64(a,uint32(d+25))
if eY^7598247067776278367|(eZ^7312272859201106533)!=0{goto b
}
*_i32(a,uint32(l0)+276)=b
goto b
a6:eU= *_i64(a,uint32(d)+20)
eV= *_i64(a,uint32(cC))
if eU^7595168362051952479|(eV^8027224784820855397)==0{goto a7
}
eW= *_i64(a,uint32(d)+20)
eX= *_i64(a,uint32(d+23))
if eW^7809639168886398815|(eX^7312272859201106533)!=0{goto b
}
*_i32(a,uint32(l0)+272)=b
goto b
a8:eS= *_i64(a,uint32(d)+20)
eT=int64(*_u16(a,uint32(cD)))
if eS^7598263560467406687|(eT^26478)!=0{goto b
}
*_i32(a,uint32(l0)+264)=b
goto b
a4:eQ= *_i64(a,uint32(d)+20)
eR=int64(*_u32(a,uint32(d+28)))
if eQ^8391169743467536223|(eR^1667855457)!=0{goto b
}
*_i32(a,uint32(l0)+260)=b
goto b
a9:ey= *_i32(a,uint32(d)+20)
ez= *_i32(a,uint32(cB))
if ey^1853185887|(ez^1952805742)==0{goto ba
}
eB= *_i32(a,uint32(d)+20)
eC= *_i32(a,uint32(d+23))
if eB^1936285535|(eC^1952805747)!=0{goto b
}
*_i32(a,uint32(l0)+252)=b
eD= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=eD|1073741824
goto b
a0:ew= *_i32(a,uint32(d)+20)
ex=int32(*_u16(a,uint32(d+24)))
if ew^1633902431|(ex^27756)!=0{goto b
}
*_i32(a,uint32(l0)+256)=b
goto b
aZ:eq= *_i32(a,uint32(d)+20)
cE=d+24
er=int32(*_u8(a,uint32(cE)))
if eq^1701273439|(er^116)==0{goto bb
}
et= *_i32(a,uint32(d)+20)
eu=int32(*_u8(a,uint32(cE)))
if et^1702059871|(eu^116)!=0{goto b
}
*_i32(a,uint32(l0)+244)=b
ev= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=ev|1073741824
goto b
a2:eO= *_i64(a,uint32(d)+20)
cD=d+28
eP=int64(*_u16(a,uint32(cD)))
if eO^8462954688753721183|(eP^29795)!=0{goto a8
}
*_i32(a,uint32(l0)+232)=b
goto b
a3:eM= *_i64(a,uint32(d)+20)
cC=d+23
eN= *_i64(a,uint32(cC))
if eM^8247343735774601055|(eN^8386676065534439023)!=0{goto a6
}
*_i32(a,uint32(l0)+228)=b
ep= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=ep|2097152
goto b
a1:en= *_i32(a,uint32(d)+20)
cB=d+23
eo= *_i32(a,uint32(cB))
if en^1818451807|(eo^1701736300)!=0{goto a9
}
*_i32(a,uint32(l0)+236)=b
goto b
bb: *_i32(a,uint32(l0)+240)=b
es= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=es|1073741824
goto b
ba: *_i32(a,uint32(l0)+248)=b
eA= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=eA|1073741824
goto b
a7: *_i32(a,uint32(l0)+268)=b
eE= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=eE|1073741824
goto b
ap:Fn38023(m,d)
a=m.M
goto h
}
func Fn12564(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var bi,bj,bk,bl,u,bm,bn,j,bo,n,aC,bp,e,aD,bq,br int32
var b,bs,v,aE,h,w,aF,aG,ab,bt,aH,bu,aI,bv,bw,aJ int32
var bx,K,aK,by,aL,bz,x,i,bA,bB,ac,ad,bC,aM,bD,ae int32
var af,bE,aN,y,bF,L,bG,bH,f,ag,aO,aP,aQ,bI,bJ,bK int32
var bL,aR,bM,bN,aS,bO,bP,o,p,bQ,bR,bS,k,bT,aT,bU int32
var bV,ah,bW,bX,bY,bZ,b0,b1,z,A,b2,aU,aV,b3,aW,b4 int32
var N,b5,b6,b7,b8,b9,ca,cb,cc,cd,ce,cf,cg,ch,ci,ai int32
var cj,ck,cl,cm,cn,co,cp,aj,aX,cq,cr,cs,ct,cu,cv,c int32
var q,cw,cx,r,cy,cz,ak,cA,cB,cC,cD,aY,cE,B,C,cF int32
var cG,O,al,cH,aZ,cI,cJ,a0,cK,cL,cM,P,cN,cO,Q,am int32
var cP,a1,cQ,cR,a2,cS,an,ao,ap,cT,cU,aq,cV,cW,cX,cY int32
var a3,cZ,a4,c0,c1,c2,l,s,R,S,c3,c4,D,T,ar,a5 int32
var c5,c6,a6,c7,a7,c8,c9,da,db,dc,a8,dd,g,as,E,a9 int32
var de,df,ba,dg,bb,dh,di,dj,dk,dl,F,G,dm,dn,U,V int32
var W,X,d,at,do,dp,t,dq,dr,au,ds,dt,du,dv,bc,dw int32
var H,I,dx,dy,Y,av,dz,bd,dA,dB,be,dC,dD,dE,Z,dF int32
var dG,aa,aw,dH,bf,dI,dJ,dK,bg,dL,ax,ay,az,dM,dN,aA int32
var dO,aB,J,dP int32
var dQ,dR,dS,bh,dT,dU int64
_,_,_,_=bY,cX,c5,de
bi=m.G0
bj=m.G4
if bi-bj<65536{goto t
}
bk=m.G0
m.G0=bk-32
bl= *_i32(a,uint32(l1)+4)
u=l0+bl
bm=int32(*_u8(a,uint32(u)+8))
if bm!=7{goto u
}
s= *_i32(a,uint32(u)+12)
R= *_i32(a,uint32(u))
S= *_i32(a,uint32(R)+20)
c3=int32(*_u8(a,uint32(R)+8))
if c3&4!=0{goto v
}
if uint32(s)<uint32(S){goto w
}
x:de=27830836
df= *(*int32)(unsafe.Add(a,_consts[43]))
ba=df-1
*(*int32)(unsafe.Add(a,_consts[43]))=ba
dg= *_i32(a,uint32(l1)+16)
if ba==0{goto y
}
z:bb=l1+dg
dh=int32(*(*uint8)(unsafe.Add(a,_consts[44])))
if dh!=1{aB=bb
goto k
}
di=Fn12112(m,l0,bb)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
J=di
f:dP=m.G0
m.G0=dP+32
return J
t:base.Wasm_trap_unreachable()
for{}
u:bn=m.G0
j=bn-16
m.G0=j
bo= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l0))=l1
n=bo+l0
aC= *_i32(a,uint32(n))
bp= *_i32(a,uint32(aC)+20)
if bp==23711184{goto A
}
e=0
B:if e==0{goto C
}
dS= *_i64(a,uint32(e)+72)
bh=dS+1
*_i64(a,uint32(e)+72)=bh
N= *_i32(a,uint32(e)+64)
if bh==0{goto m
}
b5= *_i32(a,uint32(N)+16)
m.T0[b5].(func(*base.Module,int32))(m,e)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
b7= *(*int32)(unsafe.Add(a,_consts[45]))
if b7!=0{goto D
}
cb= *_i32(a,uint32(N)+4)
cc=m.T0[cb].(func(*base.Module,int32)int32)(m,e)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
if cc!= -1{goto m
}
ce= *(*int32)(unsafe.Add(a,_consts[45]))
if ce==0{goto g
}
cf=int32(*_u8(a,uint32(l1)+27))
if cf&6!=0{goto E
}
F:ch= *_i32(a,uint32(l0))
l=ch
c:m.G0=j+16
J=l
goto f
g:cX=27830836
cY= *(*int32)(unsafe.Add(a,_consts[43]))
a3=cY-1
*(*int32)(unsafe.Add(a,_consts[43]))=a3
cZ= *_i32(a,uint32(l1)+16)
if a3==0{goto G
}
H:a4=l1+cZ
c0=int32(*(*uint8)(unsafe.Add(a,_consts[44])))
if c0!=1{l=a4
goto c
}
c1=Fn12112(m,l0,a4)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
l=c1
goto c
d:cw=int32(*_u8(a,uint32(l1)+26))
if cw==8{goto I
}
cR=int32(*_u8(a,uint32(c)+8))
if cR==10{goto J
}
an=c
ao=q
K:ap= *_i32(a,uint32(an))
cT= *_i32(a,uint32(an)+4)
cU= *_i32(a,uint32(l1)+8)
aq=l0+cU
*_i32(a,uint32(aq)+8)=ao
*_i32(a,uint32(aq)+4)=cT
*_i32(a,uint32(aq))=ap
if ao&65280==0{goto b
}
cV= *_i32(a,uint32(ap))
*_i32(a,uint32(ap))=cV+1
b:cW= *_i32(a,uint32(l0))
l=cW+28
goto c
A:e=aC
goto B
C:aD= *_i32(a,uint32(n))
bq= *_i32(a,uint32(aD)+20)
br= *_i32(a,uint32(bq)+56)
b=m.T0[br].(func(*base.Module,int32)int32)(m,aD)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
v= *_i32(a,uint32(n)+12)
aE= *(*int32)(unsafe.Add(a,_consts[46]))
h=aE+v*12
w= *_i32(a,uint32(h))
if b!=w{goto L
}
M:bF= *_i32(a,uint32(h)+4)
L=bF
N:bG= *_i32(a,uint32(b)+20)
if uint32(bG)<=uint32(L){goto g
}
bH= *_i32(a,uint32(b)+16)
f=bH+L<<5
ag=L
O:aO= *_i32(a,uint32(f+8))
switch aO{case 0:goto h
default:case 12:goto P
}
aR= *_i32(a,uint32(n))
bM= *_i32(a,uint32(aR)+16)
bN= *_i32(a,uint32(bM)+24)
if bN==0{goto n
}
aS= *_i32(a,uint32(f+24))
if aS==0{goto n
}
bO=Fn13549(m,aR,aS,1)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
if bO!=0{goto h
}
n:o=f
p=aO
Q:bQ= *(*int32)(unsafe.Add(a,_consts[46]))
bR= *_i32(a,uint32(n)+12)
*_i32(a,uint32(bQ+bR*12)+4)=ag+1
bS=int32(*_u8(a,uint32(l1)+27))
if bS==0{c=o
q=p
goto d
}
k= *_i32(a,uint32(f+24))
if k==0{goto R
}
bU=int32(*_u8(a,uint32(k)+20))
if bU!=0{goto S
}
bY=Fn11837(m,k,j+12,j+8,j+4)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
b0= *_i32(a,uint32(l1)+12)
b1= *_i32(a,uint32(j)+8)
z= *_i32(a,uint32(j)+4)
A=Fn11462(m,(z+28)&-8)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
*_i32(a,uint32(A)+16)=z
*_i64(a,uint32(A)+8)=0
*_i64(a,uint32(A))=94489280513
aU=A+20
if z!=0{goto T
}
U:aV=l0+b0
*_i32(a,uint32(aV)+8)=262
*_i32(a,uint32(aV))=A
b3=0
*_u8(a,uint32(aU+z))=uint8(b3)
c=o
q=p
goto d
a:return 0
L:aF= *_i32(a,uint32(h)+8)
if v!=aF{goto V
}
K=w
W:if 4294967293<uint32(K-1){goto o
}
aK=int32(*_u8(a,uint32(K)+10))
if aK==255{goto o
}
by=aK-1
*_u8(a,uint32(K)+10)=uint8(by)
o:aL=int32(*_u8(a,uint32(b)+10))
if aL!=255{goto X
}
Y: *_i32(a,uint32(h))=b
x= *_i32(a,uint32(b)+20)
i= *_i32(a,uint32(b)+32)
bA=int32(*_u8(a,uint32(b)+8))
if bA&4!=0{goto Z
}
if uint32(x)<=uint32(i){y=i
goto i
}
bD= *_i32(a,uint32(b)+16)
ae=i
af=bD+i<<5+8
aa:bE=int32(*_u8(a,uint32(af)))
if bE!=0{y=ae
goto i
}
aN=ae+1
if x!=aN{ae=aN
af=af+32
goto aa
}
ab:y=x
i: *_i32(a,uint32(h)+4)=y
goto M
V:aG=aF
ac:ab=aE+aG*12
bt= *_i32(a,uint32(ab))
if b==bt{goto ad
}
aJ= *_i32(a,uint32(ab)+8)
if aJ!=v{aG=aJ
goto ac
}
Fn13277(m,v)
a=m.M
bx= *_i32(a,uint32(h))
K=bx
goto W
ad:if 4294967293<uint32(w-1){goto p
}
aH=int32(*_u8(a,uint32(w)+10))
if aH==255{goto p
}
bu=aH-1
*_u8(a,uint32(w)+10)=uint8(bu)
p:aI=int32(*_u8(a,uint32(b)+10))
if aI!=255{goto ae
}
af:dQ= *_i64(a,uint32(ab))
*_i64(a,uint32(h))=dQ
Fn13277(m,v)
a=m.M
bw= *_i32(a,uint32(h)+4)
L=bw
goto N
ae:bv=aI+1
*_u8(a,uint32(b)+10)=uint8(bv)
goto af
X:bz=aL+1
*_u8(a,uint32(b)+10)=uint8(bz)
goto Y
Z:if uint32(x)<=uint32(i){y=i
goto i
}
bB= *_i32(a,uint32(b)+16)
ac=i
ad=bB+i<<4+8
ag:bC=int32(*_u8(a,uint32(ad)))
if bC!=0{y=ac
goto i
}
aM=ac+1
if x!=aM{ac=aM
ad=ad+16
goto ag
}
goto ab
h:aW=ag+1
b4= *_i32(a,uint32(b)+20)
if uint32(aW)<uint32(b4){f=f+32
ag=aW
goto O
}
goto g
P:aP= *_i32(a,uint32(f))
aQ= *_i32(a,uint32(aP)+8)
if aQ==0{goto h
}
bI= *_i32(a,uint32(n))
bJ= *_i32(a,uint32(f+24))
bK=Fn13549(m,bI,bJ,0)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
if bK==0{o=aP
p=aQ
goto Q
}
goto h
R:dR= *_i64(a,uint32(f+16))
bT= *_i32(a,uint32(l1)+12)
aT=l0+bT
*_i32(a,uint32(aT)+8)=4
*_i64(a,uint32(aT))=dR
c=o
q=p
goto d
S:bV= *_i32(a,uint32(l1)+12)
ah=l0+bV
*_i32(a,uint32(ah))=k
bW=int32(*_u8(a,uint32(k)+4))
if bW&64==0{bX= *_i32(a,uint32(k))
*_i32(a,uint32(k))=bX+1
*_i32(a,uint32(ah)+8)=262
c=o
q=p
goto d
}
*_i32(a,uint32(ah)+8)=6
c=o
q=p
goto d
T:base.MemoryCopy(m,aU,b1,z)
goto U
m:ci= *_i32(a,uint32(N)+8)
ai=m.T0[ci].(func(*base.Module,int32)int32)(m,e)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
ck= *(*int32)(unsafe.Add(a,_consts[45]))
if ck!=0{goto ah
}
if ai==0{goto g
}
co=int32(*_u8(a,uint32(l1)+27))
if co==0{goto q
}
cp= *_i32(a,uint32(l1)+12)
aj=l0+cp
aX= *_i32(a,uint32(N)+12)
if aX!=0{goto ai
}
dT= *_i64(a,uint32(e)+72)
*_i32(a,uint32(aj)+8)=4
*_i64(a,uint32(aj))=dT
q:cv= *_i32(a,uint32(ai)+8)
c=ai
q=cv
goto d
D:b8=int32(*_u8(a,uint32(l1)+27))
if b8&6!=0{goto aj
}
ak:ca= *_i32(a,uint32(l0))
l=ca
goto c
aj:b9= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+b9)+8)=0
goto ak
E:cg= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+cg)+8)=0
goto F
ah:cl=int32(*_u8(a,uint32(l1)+27))
if cl&6!=0{goto al
}
am:cn= *_i32(a,uint32(l0))
l=cn
goto c
al:cm= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+cm)+8)=0
goto am
ai:m.T0[aX].(func(*base.Module,int32,int32))(m,e,aj)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
cr= *(*int32)(unsafe.Add(a,_consts[45]))
if cr==0{goto q
}
cs=int32(*_u8(a,uint32(l1)+27))
if cs&6!=0{goto an
}
ao:cu= *_i32(a,uint32(l0))
l=cu
goto c
an:ct= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+ct)+8)=0
goto ao
I:cx= *_i32(a,uint32(l1)+8)
r=l0+cx
cy=int32(*_u8(a,uint32(r)+9))
if cy==0{P=r
goto r
}
cz=int32(*_u8(a,uint32(r)+8))
if cz==10{goto ap
}
B=r
aq:C= *_i32(a,uint32(B))
cF=int32(*_u8(a,uint32(c)+8))
if cF==10{goto ar
}
O=c
as:al= *_i32(a,uint32(O))
cH= *_i32(a,uint32(O)+4)
aZ= *_i32(a,uint32(O)+8)
*_i32(a,uint32(B)+8)=aZ
*_i32(a,uint32(B)+4)=cH
*_i32(a,uint32(B))=al
if aZ&65280!=0{goto at
}
au:cJ= *_i32(a,uint32(C))
a0=cJ-1
*_i32(a,uint32(C))=a0
if a0==0{goto av
}
cL= *_i32(a,uint32(C)+4)
if cL&-1008!=0{goto b
}
Fn13207(m,C)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
goto b
r:cN=int32(*_u8(a,uint32(c)+8))
if cN==10{goto aw
}
Q=c
ax:am= *_i32(a,uint32(Q))
cP= *_i32(a,uint32(Q)+4)
a1= *_i32(a,uint32(Q)+8)
*_i32(a,uint32(P)+8)=a1
*_i32(a,uint32(P)+4)=cP
*_i32(a,uint32(P))=am
if a1&65280==0{goto b
}
cQ= *_i32(a,uint32(am))
*_i32(a,uint32(am))=cQ+1
goto b
ap:ak= *_i32(a,uint32(r))
cA= *_i32(a,uint32(ak)+24)
if cA!=0{goto ay
}
aY=ak+8
cE=int32(*_u8(a,uint32(ak)+17))
if cE==0{P=aY
goto r
}
B=aY
goto aq
ay:cB= *_i32(a,uint32(l0)+12)
cC= *_i32(a,uint32(cB)+4)
Fn12093(m,r,c,8,int32(uint32(cC)>>31))
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
goto b
ar:cG= *_i32(a,uint32(c))
O=cG+8
goto as
at:cI= *_i32(a,uint32(al))
*_i32(a,uint32(al))=cI+1
goto au
av:Fn13802(m,C)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
goto b
aw:cO= *_i32(a,uint32(c))
Q=cO+8
goto ax
J:a2= *_i32(a,uint32(c))
cS= *_i32(a,uint32(a2)+16)
an=a2+8
ao=cS
goto K
G: *(*int32)(unsafe.Add(a,_consts[43]))=65536
m.Gophper.Yield(m)
a=m.M
goto H
k:J=aB
goto f
l:do=int32(*_u8(a,uint32(l1)+26))
if do==8{goto az
}
dK=int32(*_u8(a,uint32(d)+8))
if dK==10{goto aA
}
ax=d
ay=at
aB:az= *_i32(a,uint32(ax))
dM= *_i32(a,uint32(ax)+4)
dN= *_i32(a,uint32(l1)+8)
aA=l0+dN
*_i32(a,uint32(aA)+8)=ay
*_i32(a,uint32(aA)+4)=dM
*_i32(a,uint32(aA))=az
if ay&65280!=0{goto aC
}
aD:aB=l1+28
goto k
j: *_i32(a,uint32(V)+8)=X
d=U
at=W
goto l
v:if uint32(s)<uint32(S){goto aE
}
aF:c5=27830836
c6= *(*int32)(unsafe.Add(a,_consts[43]))
a6=c6-1
*(*int32)(unsafe.Add(a,_consts[43]))=a6
c7= *_i32(a,uint32(l1)+16)
if a6==0{goto aG
}
aH:a7=l1+c7
c8=int32(*(*uint8)(unsafe.Add(a,_consts[44])))
if c8!=1{aB=a7
goto k
}
c9=Fn12112(m,l0,a7)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
J=c9
goto f
aI: *_i32(a,uint32(u)+12)=T+1
db=int32(*_u8(a,uint32(l1)+27))
if db==0{d=D
at=ar
goto l
}
dc= *_i32(a,uint32(l1)+12)
a8=l0+dc
*_i64(a,uint32(a8))=base.I64_extend_i32_u(T)
U=D
V=a8
W=ar
X=4
goto j
aE:c4= *_i32(a,uint32(R)+16)
D=c4+s<<4
T=s
aJ:ar= *_i32(a,uint32(D+8))
if ar!=0{goto aI
}
a5=T+1
if S!=a5{D=D+16
T=a5
goto aJ
}
goto aF
aG: *(*int32)(unsafe.Add(a,_consts[43]))=65536
m.Gophper.Yield(m)
a=m.M
goto aH
aK: *_i32(a,uint32(u)+12)=as+1
dk=int32(*_u8(a,uint32(l1)+27))
if dk==0{d=g
at=E
goto l
}
dl= *_i32(a,uint32(l1)+12)
F=l0+dl
G= *_i32(a,uint32(g+24))
if G==0{goto aL
}
*_i32(a,uint32(F))=G
dm=int32(*_u8(a,uint32(G)+4))
if dm&64!=0{U=g
V=F
W=E
X=6
goto j
}
dn= *_i32(a,uint32(G))
*_i32(a,uint32(G))=dn+1
U=g
V=F
W=E
X=262
goto j
w:dd= *_i32(a,uint32(R)+16)
g=dd+s<<5
as=s
aM:E= *_i32(a,uint32(g+8))
if E!=0{goto aK
}
a9=as+1
if S!=a9{g=g+32
as=a9
goto aM
}
goto x
y: *(*int32)(unsafe.Add(a,_consts[43]))=65536
m.Gophper.Yield(m)
a=m.M
goto z
aL:dU= *_i64(a,uint32(g+16))
*_i64(a,uint32(F))=dU
U=g
V=F
W=E
X=4
goto j
az:dp= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l0))=l1
t=l0+dp
dq=int32(*_u8(a,uint32(t)+9))
if dq==0{Z=t
goto s
}
dr=int32(*_u8(a,uint32(t)+8))
if dr==10{goto aN
}
H=t
aO:I= *_i32(a,uint32(H))
dx=int32(*_u8(a,uint32(d)+8))
if dx==10{goto aP
}
Y=d
aQ:av= *_i32(a,uint32(Y))
dz= *_i32(a,uint32(Y)+4)
bd= *_i32(a,uint32(Y)+8)
*_i32(a,uint32(H)+8)=bd
*_i32(a,uint32(H)+4)=dz
*_i32(a,uint32(H))=av
if bd&65280!=0{goto aR
}
aS:dB= *_i32(a,uint32(I))
be=dB-1
*_i32(a,uint32(I))=be
if be==0{goto aT
}
dD= *_i32(a,uint32(I)+4)
if dD&-1008!=0{goto e
}
Fn13207(m,I)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
e:dJ= *_i32(a,uint32(l0))
J=dJ+28
goto f
s:dF=int32(*_u8(a,uint32(d)+8))
if dF==10{goto aU
}
aa=d
aV:aw= *_i32(a,uint32(aa))
dH= *_i32(a,uint32(aa)+4)
bf= *_i32(a,uint32(aa)+8)
*_i32(a,uint32(Z)+8)=bf
*_i32(a,uint32(Z)+4)=dH
*_i32(a,uint32(Z))=aw
if bf&65280==0{goto e
}
dI= *_i32(a,uint32(aw))
*_i32(a,uint32(aw))=dI+1
goto e
aN:au= *_i32(a,uint32(t))
ds= *_i32(a,uint32(au)+24)
if ds!=0{goto aW
}
bc=au+8
dw=int32(*_u8(a,uint32(au)+17))
if dw==0{Z=bc
goto s
}
H=bc
goto aO
aW:dt= *_i32(a,uint32(l0)+12)
du= *_i32(a,uint32(dt)+4)
Fn12093(m,t,d,8,int32(uint32(du)>>31))
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
goto e
aP:dy= *_i32(a,uint32(d))
Y=dy+8
goto aQ
aR:dA= *_i32(a,uint32(av))
*_i32(a,uint32(av))=dA+1
goto aS
aT:Fn13802(m,I)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
goto e
aU:dG= *_i32(a,uint32(d))
aa=dG+8
goto aV
aA:bg= *_i32(a,uint32(d))
dL= *_i32(a,uint32(bg)+16)
ax=bg+8
ay=dL
goto aB
aC:dO= *_i32(a,uint32(az))
*_i32(a,uint32(az))=dO+1
goto aD
}
func Fn12807(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aj,bu,b,z,ak,al,bv,bw,i,am,bx,an,ao,by,r,ap int32
var aq,bz,ar,as,bA,bB,bC,at,d,bD,bE,bF,I,bG,au,bH int32
var av,bI,bJ,bK,bL,J,bM,aw,bN,ax,bO,bP,bQ,ay,j,A int32
var s,K,bR,bS,L,bT,bU,bV,f,B,t,az,bW,bX,bY,bZ int32
var aA,aB,b0,aC,aD,b1,b2,b3,aE,e,b4,b5,b6,N,b7,aF int32
var b8,aG,b9,ca,cb,cc,O,cd,aH,ce,aI,cf,cg,ch,aJ,o int32
var P,ci,aK,cj,ck,aL,cl,aM,aN,cm,Q,R,aO,c,aP,cn int32
var co,u,aQ,cp,aR,cq,cr,cs,S,ct,aS,cu,aT,cv,cw,cx int32
var aU,cy,cz,cA,T,cB,aV,cC,aW,cD,cE,cF,k,aX,C,cG int32
var p,D,cH,aY,cI,U,aZ,a0,cJ,cK,a1,cL,cM,cN,a2,cO int32
var v,cP,cQ,a3,cR,cS,l,V,cT,a4,cU,a5,cV,a6,cW,W int32
var X,a7,Y,cX,a8,cY,cZ,a9,c0,ba,bb,c1,c2,g,E,bc int32
var h,w,bd,Z,F,c3,q,aa,be,c4,bf,bg,c5,c6,bh,c7 int32
var c8,c9,bi,da,x,db,dc,dd,de,n,ab,df,bj,dg,bk,dh int32
var bl,di,bm,ac,ad,ae,bn,dj,dk,af,dl,bo,dm,bp,dn,do int32
var dp,dq,ag,dr,bq,ds,br,dt,du,dv,y int32
var dw,dx,bs,G,ah,H,ai,bt,dy,dz int64
aj=0
bu=m.G0
b=bu-48
m.G0=b
*_i32(a,uint32(l0))=l1
z= *_i32(a,uint32(l1)+4)
ak=int32(*_u8(a,uint32(l1)+25))
if ak&6!=0{goto D
}
if ak==1{goto E
}
al=l0+z
bv=int32(*_u8(a,uint32(al)+8))
if bv!=0{i=al
goto j
}
Fn12090(m,z,l0)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
i=28089048
j:am=int32(*_u8(a,uint32(i)+8))
if am==7{ay=i
goto s
}
if am!=10{r=i
goto t
}
bx=int32(*_u8(a,uint32(l1)+25))
if bx&12==0{r=i
goto t
}
an= *_i32(a,uint32(i))
ao=an+8
by=int32(*_u8(a,uint32(an)+16))
if by==7{ay=ao
goto s
}
r=ao
t:ap=int32(*_u8(a,uint32(r)+8))
if ap==10{goto F
}
ar=r
as=ap
G:switch as&255-2{case 0:goto H
case 1:goto I
case 2:goto J
case 3:goto K
case 4:goto L
case 5:goto M
case 6:goto N
case 7:goto O
case 8,9,13,15:goto P
case 10:goto Q
case 11:goto R
case 12:goto S
case 14:goto T
case 16:goto U
case 17:goto V
default:at=8793884
}
W:d=at
b: *_i32(a,uint32(b)+16)=d
Fn13878(m,8751934,b+16)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
bE=int32(*_u8(a,uint32(l1)+26))
if bE&6==0{goto k
}
bF= *_i32(a,uint32(l1)+8)
I=l0+bF
bG=int32(*_u8(a,uint32(I)+9))
if bG==0{goto k
}
au= *_i32(a,uint32(I))
bH= *_i32(a,uint32(au))
av=bH-1
*_i32(a,uint32(au))=av
if av!=0{goto k
}
bI= *_i32(a,uint32(I))
Fn13802(m,bI)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
k:bK=int32(*_u8(a,uint32(l1)+25))
if bK&6==0{goto l
}
bL= *_i32(a,uint32(l1)+4)
J=l0+bL
bM=int32(*_u8(a,uint32(J)+9))
if bM==0{goto l
}
aw= *_i32(a,uint32(J))
bN= *_i32(a,uint32(aw))
ax=bN-1
*_i32(a,uint32(aw))=ax
if ax!=0{goto l
}
bO= *_i32(a,uint32(J))
Fn13802(m,bO)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
l:bQ= *_i32(a,uint32(l0))
y=bQ
h:m.G0=b+48
return y
D:i=l0+z
goto j
E:i=z
goto j
a:return 0
s:j= *_i32(a,uint32(ay))
A=int32(*_u8(a,uint32(l1)+26))
if A!=0{goto X
}
aJ=4
o=l0+aJ
P= *_i32(a,uint32(j)+24)
ci= *(*int32)(unsafe.Add(a,_consts[47]))
aK= *(*int32)(unsafe.Add(a,_consts[48]))
if uint32(P)<uint32((ci-aK)>>(uint(aJ)%32)){goto Y
}
ck= *_i32(a,uint32(o))
aL=Fn12104(m,ck,0,P)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
*_i32(a,uint32(o))=aL
aM=aL
Z: *_i32(a,uint32(b)+44)=1
aN= *_i32(a,uint32(j)+20)
if aN==0{goto d
}
cm= *_i32(a,uint32(j)+16)
Q=aM+48
R=aj
aO=aj
c=cm
aP=aN
aa:cn=int32(*_u8(a,uint32(j)+8))
if cn&4!=0{goto ab
}
co= *_i32(a,uint32(c)+24)
u=co
aQ=c+32
ac:cp=int32(*_u8(a,uint32(c)+8))
if cp==0{W=Q
X=R
goto m
}
if u!=0{goto ad
}
if R&1==0{k=Q
goto u
}
aU=0
Fn13876(m,aU,8487536,aU)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
cz=int32(*_u8(a,uint32(l1)+25))
if cz&6==0{goto n
}
cA= *_i32(a,uint32(l1)+4)
T=l0+cA
cB=int32(*_u8(a,uint32(T)+9))
if cB==0{goto n
}
aV= *_i32(a,uint32(T))
cC= *_i32(a,uint32(aV))
aW=cC-1
*_i32(a,uint32(aV))=aW
if aW!=0{goto n
}
cD= *_i32(a,uint32(T))
Fn13802(m,cD)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
n:cF= *_i32(a,uint32(l0))
y=cF
goto h
U:at=8787396
goto W
I:d=8879606
goto b
H:d=8905609
goto b
P:base.Wasm_trap_unreachable()
for{}
V:d=8524527
goto b
T:d=9023364
goto b
S:d=9017202
goto b
M:d=8423666
goto b
R:d=8952703
goto b
Q:d=8952984
goto b
O:d=8987399
goto b
L:d=8850815
goto b
K:d=8524692
goto b
J:d=8482294
goto b
N:bA= *_i32(a,uint32(ar))
bB= *_i32(a,uint32(bA)+16)
bC= *_i32(a,uint32(bB)+4)
d=bC+20
goto b
F:aq= *_i32(a,uint32(r))
bz=int32(*_u8(a,uint32(aq)+16))
ar=aq+8
as=bz
goto G
d:dp=int32(*_u8(a,uint32(l1)+25))
if dp&6==0{goto o
}
dq= *_i32(a,uint32(l1)+4)
ag=l0+dq
dr=int32(*_u8(a,uint32(ag)+9))
if dr==0{goto o
}
bq= *_i32(a,uint32(ag))
ds= *_i32(a,uint32(bq))
br=ds-1
*_i32(a,uint32(bq))=br
if br!=0{goto o
}
dt= *_i32(a,uint32(ag))
Fn13802(m,dt)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
o:dv= *_i32(a,uint32(l0))
y=dv+28
goto h
v:if uint32(B)<=uint32(t){goto i
}
if H<=0{goto i
}
ai=base.I64_extend_i32_u(B-t)
if uint64(ai)<uint64(H){goto ae
}
bt=H
af:Y=base.I32_wrap_i64(bt)
cX= *(*int32)(unsafe.Add(a,_consts[47]))
a8= *(*int32)(unsafe.Add(a,_consts[48]))
if uint32(Y)<uint32((cX-a8)>>4){goto ag
}
cZ= *_i32(a,uint32(l0)+4)
a9=Fn12104(m,cZ,0,Y)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
*_i32(a,uint32(l0)+4)=a9
ba=a9
ah: *_i32(a,uint32(b)+44)=1
bb= *_i32(a,uint32(j)+20)
if bb==0{goto i
}
c1= *_i32(a,uint32(j)+8)
c2= *_i32(a,uint32(j)+16)
g=c2
E=t
bc=bb
h=ba+48
w=1
ai:bd=g+8
Z=int32(*_u8(a,uint32(bd)))
if Z==0{ac=E
ad=h
ae=w
goto w
}
if E!=0{goto aj
}
dy= *_i64(a,uint32(b)+32)
F=w-1
if dy<=base.I64_extend_i32_u(F){goto i
}
c3= *_i32(a,uint32(l0)+4)
q= *_i32(a,uint32(c3)+12)
aa= *_i32(a,uint32(q)+20)
be=base.B2i32(uint32(F)<uint32(aa))
if be==0{goto ak
}
bf=F
al:bg= *_i32(a,uint32(q)+28)
c5=int32(*_u8(a,uint32(bg+bf*20)+11))
if c5&6==0{goto x
}
if Z==10{n=g
goto f
}
if be==0{goto am
}
bh=F
an:c7=int32(*_u8(a,uint32(bg+bh*20)+11))
if c7&4!=0{n=g
goto f
}
ao:Fn12078(m,q,w)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
c9=int32(*_u8(a,uint32(g+9)))
if c9!=0{goto ap
}
aq:x=Fn11437(m)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
*_i64(a,uint32(x))=111669149697
dc= *_i32(a,uint32(bd))
dz= *_i64(a,uint32(g))
*_i32(a,uint32(x)+24)=0
*_i32(a,uint32(x)+16)=dc
*_i64(a,uint32(x)+8)=dz
*_i32(a,uint32(h)+8)=778
*_i32(a,uint32(h))=x
y:bk= *_i32(a,uint32(l0)+4)
dh= *_i32(a,uint32(bk)+28)
bl=1
*_i32(a,uint32(bk)+28)=dh+bl
di= *_i32(a,uint32(b)+44)
bm=di+bl
*_i32(a,uint32(b)+44)=bm
ac=0
ad=h+16
ae=bm
w:bn=bc-1
if bn!=0{g=g+(32-c1<<2&16)
E=ac
bc=bn
h=ad
w=ae
goto ai
}
i:dj=int32(*_u8(a,uint32(l1)+26))
if dj&6==0{goto d
}
dk= *_i32(a,uint32(l1)+8)
af=l0+dk
dl=int32(*_u8(a,uint32(af)+9))
if dl==0{goto d
}
bo= *_i32(a,uint32(af))
dm= *_i32(a,uint32(bo))
bp=dm-1
*_i32(a,uint32(bo))=bp
if bp!=0{goto d
}
dn= *_i32(a,uint32(af))
Fn13802(m,dn)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
goto d
z: *_i64(a,uint32(b)+32)=ah
H=ah
goto v
A:if 0<=G{H=G
goto v
}
ah=G+base.I64_extend_i32_u(B-t)
goto z
ar:bs= *_i64(a,uint32(f))
*_i64(a,uint32(b)+32)=bs
G=bs
goto A
X:s= *_i32(a,uint32(l1)+8)
if A&6!=0{goto as
}
if A==1{goto at
}
L=l0+s
bT=int32(*_u8(a,uint32(L)+8))
switch bT{case 0:goto au
default:f=L
case 10:goto av
}
e:B= *_i32(a,uint32(j)+24)
t= *_i32(a,uint32(l1)+16)
az=int32(*_u8(a,uint32(f)+8))
if az==4{goto ar
}
if az==1{ah=base.I64_extend_i32_u(B-t)
goto z
}
bW= *_i32(a,uint32(l0)+12)
bX= *_i32(a,uint32(bW)+4)
if 0<=bX{goto aw
}
ax:aA=int32(*_u8(a,uint32(f)+8))
if aA==10{goto ay
}
aC=f
aD=aA
az:switch aD&255-2{case 0:goto aA
case 1:goto aB
case 2:goto aC
case 3:goto aD
case 4:goto aE
case 5:goto aF
case 6:goto aG
case 7:goto aH
case 8,9,13,15:goto aI
case 10:goto aJ
case 11:goto aK
case 12:goto aL
case 14:goto aM
case 16:goto aN
case 17:goto aO
default:aE=8793884
}
aP:e=aE
c: *_i32(a,uint32(b))=e
Fn13878(m,8752335,b)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
b5=int32(*_u8(a,uint32(l1)+26))
if b5&6==0{goto p
}
b6= *_i32(a,uint32(l1)+8)
N=l0+b6
b7=int32(*_u8(a,uint32(N)+9))
if b7==0{goto p
}
aF= *_i32(a,uint32(N))
b8= *_i32(a,uint32(aF))
aG=b8-1
*_i32(a,uint32(aF))=aG
if aG!=0{goto p
}
b9= *_i32(a,uint32(N))
Fn13802(m,b9)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
p:cb=int32(*_u8(a,uint32(l1)+25))
if cb&6==0{goto q
}
cc= *_i32(a,uint32(l1)+4)
O=l0+cc
cd=int32(*_u8(a,uint32(O)+9))
if cd==0{goto q
}
aH= *_i32(a,uint32(O))
ce= *_i32(a,uint32(aH))
aI=ce-1
*_i32(a,uint32(aH))=aI
if aI!=0{goto q
}
cf= *_i32(a,uint32(O))
Fn13802(m,cf)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
q:ch= *_i32(a,uint32(l0))
y=ch
goto h
as:if A==2{goto aQ
}
K=l0+s
bR=int32(*_u8(a,uint32(K)+8))
if bR!=10{f=K
goto e
}
bS= *_i32(a,uint32(K))
f=bS+8
goto e
aQ:f=l0+s
goto e
at:f=s
goto e
av:bV= *_i32(a,uint32(L))
f=bV+8
goto e
au:Fn12090(m,s,l0)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
f=28089048
goto e
aR:dw= *_i64(a,uint32(b)+32)
G=dw
goto A
aw:bY=Fn11525(m,f,b+32,3)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
if bY!=0{goto aR
}
goto ax
aN:aE=8787396
goto aP
aB:e=8879606
goto c
aA:e=8905609
goto c
aI:base.Wasm_trap_unreachable()
for{}
aO:e=8524527
goto c
aM:e=9023364
goto c
aL:e=9017202
goto c
aF:e=8423666
goto c
aK:e=8952703
goto c
aJ:e=8952984
goto c
aH:e=8987399
goto c
aE:e=8850815
goto c
aD:e=8524692
goto c
aC:e=8482294
goto c
aG:b1= *_i32(a,uint32(aC))
b2= *_i32(a,uint32(b1)+16)
b3= *_i32(a,uint32(b2)+4)
e=b3+20
goto c
ay:aB= *_i32(a,uint32(f))
b0=int32(*_u8(a,uint32(aB)+16))
aC=aB+8
aD=b0
goto az
Y: *(*int32)(unsafe.Add(a,_consts[48]))=aK+P<<4
cj= *_i32(a,uint32(o))
aM=cj
goto Z
ab:u=aO
aQ=c+16
goto ac
m:a7=aP-1
if a7!=0{Q=W
R=X
aO=u
c=aQ
aP=a7
goto aa
}
goto d
u:aX= *_i32(a,uint32(b)+44)
C=aX-1
cG= *_i32(a,uint32(o))
p= *_i32(a,uint32(cG)+12)
D= *_i32(a,uint32(p)+20)
if uint32(C)<uint32(D){goto aS
}
aY=int32(*_u8(a,uint32(c)+8))
cI=int32(*_u8(a,uint32(p)+5))
if cI&64==0{a3=aY
goto B
}
U=aY
aZ=D
aT:a0= *_i32(a,uint32(p)+28)
cJ=int32(*_u8(a,uint32(a0+aZ*20)+11))
if cJ&6==0{a3=U
goto B
}
if U&255==10{l=c
goto g
}
if uint32(D)<=uint32(C){goto aU
}
a1=C
aV:cL=int32(*_u8(a,uint32(a0+a1*20)+11))
if cL&4!=0{l=c
goto g
}
aW:Fn12078(m,p,aX)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
cN=int32(*_u8(a,uint32(c)+9))
if cN!=0{goto aX
}
aY:v=Fn11437(m)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
*_i64(a,uint32(v))=111669149697
dx= *_i64(a,uint32(c))
cQ= *_i32(a,uint32(c)+8)
*_i32(a,uint32(v)+24)=0
*_i32(a,uint32(v)+16)=cQ
*_i64(a,uint32(v)+8)=dx
*_i32(a,uint32(k)+8)=778
*_i32(a,uint32(k))=v
C:if u!=0{W=k
X=1
goto m
}
a5= *_i32(a,uint32(o))
cV= *_i32(a,uint32(a5)+28)
a6=1
*_i32(a,uint32(a5)+28)=cV+a6
cW= *_i32(a,uint32(b)+44)
*_i32(a,uint32(b)+44)=cW+a6
W=k+16
X=0
goto m
ad: *_i64(a,uint32(b)+32)=0
aR=Fn12109(m,o,u,b+44,b+32)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
if aR!=0{k=aR
goto u
}
cr=int32(*_u8(a,uint32(l1)+25))
if cr&6==0{goto r
}
cs= *_i32(a,uint32(l1)+4)
S=l0+cs
ct=int32(*_u8(a,uint32(S)+9))
if ct==0{goto r
}
aS= *_i32(a,uint32(S))
cu= *_i32(a,uint32(aS))
aT=cu-1
*_i32(a,uint32(aS))=aT
if aT!=0{goto r
}
cv= *_i32(a,uint32(S))
Fn13802(m,cv)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
r:cx= *_i32(a,uint32(l0))
y=cx
goto h
g:V= *_i32(a,uint32(l))
cT= *_i32(a,uint32(l)+4)
a4= *_i32(a,uint32(l)+8)
*_i32(a,uint32(k)+8)=a4
*_i32(a,uint32(k)+4)=cT
*_i32(a,uint32(k))=V
if a4&65280==0{goto C
}
cU= *_i32(a,uint32(V))
*_i32(a,uint32(V))=cU+1
goto C
B:if a3&255!=10{l=c
goto g
}
cR=int32(*_u8(a,uint32(p)+6))
if cR&4!=0{l=c
goto g
}
cS= *_i32(a,uint32(c))
l=cS+8
goto g
aS:cH=int32(*_u8(a,uint32(c)+8))
U=cH
aZ=C
goto aT
aU:cK=int32(*_u8(a,uint32(p)+5))
if cK&64==0{goto aW
}
a1=D
goto aV
aX:a2= *_i32(a,uint32(c))
cO= *_i32(a,uint32(a2))
*_i32(a,uint32(a2))=cO+1
goto aY
ae: *_i64(a,uint32(b)+32)=ai
bt=ai
goto af
ag: *(*int32)(unsafe.Add(a,_consts[48]))=a8+Y<<4
cY= *_i32(a,uint32(l0)+4)
ba=cY
goto ah
aj:ac=E-1
ad=h
ae=w
goto w
f:ab= *_i32(a,uint32(n))
df= *_i32(a,uint32(n)+4)
bj= *_i32(a,uint32(n)+8)
*_i32(a,uint32(h)+8)=bj
*_i32(a,uint32(h)+4)=df
*_i32(a,uint32(h))=ab
if bj&65280==0{goto y
}
dg= *_i32(a,uint32(ab))
*_i32(a,uint32(ab))=dg+1
goto y
x:if Z!=10{n=g
goto f
}
dd=int32(*_u8(a,uint32(q)+6))
if dd&4!=0{n=g
goto f
}
de= *_i32(a,uint32(g))
n=de+8
goto f
ak:c4=int32(*_u8(a,uint32(q)+5))
if c4&64==0{goto x
}
bf=aa
goto al
am:c6=int32(*_u8(a,uint32(q)+5))
if c6&64==0{goto ao
}
bh=aa
goto an
ap:bi= *_i32(a,uint32(g))
da= *_i32(a,uint32(bi))
*_i32(a,uint32(bi))=da+1
goto aq
}
func Fn14873(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c8,e,bd,be,bf,aD,bg,ag,aE,h,f,j,aF,ah,c9,bh int32
var ai,bi,aj,bj,b,bk,bl,bm,bn,O,aG,bo,ak,bp,aH,da int32
var aI,bq,br,al,P,bs,bt,d,v,c,am,w,db,an,dc,bu int32
var dd,o,Q,aJ,bv,ao,bw,bx,by,x,bz,bA,bB,bC,bD,R int32
var y,de,df,bE,aK,z,dg,dh,bF,q,ap,bG,bH,bI,bJ,bK int32
var A,bL,bM,bN,bO,bP,S,B,di,dj,bQ,aL,C,dk,dl,bR int32
var aM,bS,dm,dn,do,dp,dq,dr,ds,dt,du,g,bT,T,bU,aq int32
var dv,aN,aO,U,ar,aP,dw,dx,bV,bW,bX,aQ,aR,n,as,at int32
var au,aS,r,s,av,V,D,bY,bZ,b0,b1,b2,b3,W,E,b4 int32
var b5,b6,b7,F,aT,b8,aU,aV,b9,dy,aW,ca,cb,cc,cd,ce int32
var k,l,dz,cf,dA,cg,dB,ch,dC,ci,dD,cj,dE,ck,dF,cl int32
var dG,cm,cn,dH,aX,dI,dJ,dK,t,co,dL,cp,aw,dM,ax,cq int32
var cr,cs,ct,aY,cu,ay,cv,aZ,dN,a0,cw,cx,i,a1,cy,a2 int32
var X,a3,az,a4,Y,dO,cz,a5,dP,dQ,cA,p,Z,a6,cB,aA int32
var cC,cD,cE,G,cF,cG,cH,cI,cJ,aa,H,dR,dS,cK,a7,I int32
var dT,dU,cL,u,aB,cM,cN,cO,cP,cQ,J,cR,cS,cT,cU,cV int32
var ab,K,dV,dW,cW,a8,L,dX,dY,cX,a9,ba,cY,dZ,N,cZ int32
var d0,c0,d1,c1,aC,ac,ad,ae,af,c2,c3,c4,c5 int32
var c6,bb,d2,d3,d4,d5,d6,d7,d8,d9,ea,eb,ec,ed,ee,ef int64
var eg,eh,c7,bc,ei,ej,ek,el int64
_,_,_=db,dv,dO
c8=m.G0
e=c8-16
m.G0=e
bd= *_i32(a,uint32(l2)+4)
be= *_i32(a,uint32(l2))
*_i32(a,uint32(l0)+220)=0
bf= *_i32(a,uint32(l0)+196)
aD=4
bg= *_i32(a,uint32(l0)+200)
if uint32(bg)<=uint32(aD){goto w
}
ag=bg
x:if 6<=uint32(ag){goto y
}
aE=ag
z:h= *_i32(a,uint32(l0)+4)
f= *_i32(a,uint32(l0)+12)
j=h+f
aF= *_i32(a,uint32(l0)+180)
ah= *_i32(a,uint32(aF)+4)
c9= *_i32(a,uint32(aF)+12)
bh=ah+c9
ai= *_i32(a,uint32(aF))
bi=base.B2i32(l3-j==bh-ai)
aj= *_i32(a,uint32(l0)+28)
bj=8
b=l3+l4
bk=b-15
bl=aj+h
bm=bk-bl
if uint32(bj)<=uint32(bm){goto A
}
bn=bm
B:O=b-16
if uint32(bl)<=uint32(O){goto C
}
aG=0
D:if uint32(aj)<uint32(aj+aG){goto E
}
F:if bi<l4-16{goto G
}
c2=l3
c3=be
c4=bd
H: *_i32(a,uint32(l2)+4)=c4
*_i32(a,uint32(l2))=c3
m.G0=e+16
return b-c2
w:ag=aD
goto x
y:aE=6
goto z
A:bn=bj
goto B
C:aG=bn
goto D
E:bo= *_i32(a,uint32(l0)+36)
c6=base.I64_extend_i32_u(56-bo)
bb= *_i64(a,uint32(l0)+80)
ak=aj
bp=aG
I:aH=ak+h
switch aE-5{case 0:goto J
case 1:goto K
default:}
da= *_i32(a,uint32(aH))
aI=int32(uint32(da*-1640531535^base.I32_wrap_i64(bb))>>(uint(24-bo)%32))
f: *_i32(a,uint32(l0+44+ak&7<<2))=aI
bq=1
br=bp-bq
if br!=0{ak=ak+bq
bp=br
goto I
}
goto F
K:d3= *_i64(a,uint32(aH))
aI=base.I32_wrap_i64(int64(uint64(d3*-3523014627193847808^bb)>>(uint(c6)%64)))
goto f
J:d2= *_i64(a,uint32(aH))
aI=base.I32_wrap_i64(int64(uint64(d2*-3523014627271114752^bb)>>(uint(c6)%64)))
goto f
G:if uint32(aD)<uint32(bf){goto L
}
al=4
M:P=b-32
bs=ah-ai+f
bt=ah-bs
d=l3
v=be
c=l3+bi
am=bd
N:w=c-(v+h)+1
if 4294967292<uint32(w-f){goto g
}
db=base.B2i32(uint32(w)<uint32(f))
if uint32(w)<uint32(f){goto O
}
an=w+h
P:dc= *_i32(a,uint32(an))
bu=c+1
dd= *_i32(a,uint32(bu))
if dc!=dd{goto g
}
o=c+5
Q=an+4
if uint32(w)<uint32(f){goto Q
}
aJ=b
R:bv=o+(aJ-Q)
if uint32(bv)<uint32(b){goto S
}
ao=b
T:bw=ao-3
if uint32(o)<uint32(bw){goto U
}
R=Q
y=o
V:if uint32(ao-1)<=uint32(y){aK=R
z=y
goto h
}
de=int32(*_u16(a,uint32(R)))
df=int32(*_u16(a,uint32(y)))
if de!=df{aK=R
z=y
goto h
}
bE=2
aK=R+bE
z=y+bE
h:if uint32(z)<uint32(ao){goto W
}
bF=z
X:q=bF-o
i:if aJ==q+Q{goto Y
}
bS=q
Z:n=bu
as=v
at=bS+4
au=am
aS=1
j:r=n-d
s= *_i32(a,uint32(l1)+12)
if uint32(n)<=uint32(P){goto aa
}
if uint32(d)<=uint32(P){goto ab
}
F=d
aT=s
ac:if uint32(n)<=uint32(F){goto b
}
b8=(n-F)&7
if b8==0{goto ad
}
aU=F
aV=aT
b9=b8
ae:dy=int32(*_u8(a,uint32(aU)))
*_u8(a,uint32(aV))=uint8(dy)
aW=1
ca=aV+aW
cb=aU+aW
cc=b9-aW
if cc!=0{aU=cb
aV=ca
b9=cc
goto ae
}
cd=cb
ce=ca
af:if 4294967288<uint32(F-n){goto b
}
k=cd
l=ce
ag:dz=int32(*_u8(a,uint32(k)))
*_u8(a,uint32(l))=uint8(dz)
cf=1
dA=int32(*_u8(a,uint32(k+cf)))
*_u8(a,uint32(l+cf))=uint8(dA)
cg=2
dB=int32(*_u8(a,uint32(k+cg)))
*_u8(a,uint32(l+cg))=uint8(dB)
ch=3
dC=int32(*_u8(a,uint32(k+ch)))
*_u8(a,uint32(l+ch))=uint8(dC)
ci=4
dD=int32(*_u8(a,uint32(k+ci)))
*_u8(a,uint32(l+ci))=uint8(dD)
cj=5
dE=int32(*_u8(a,uint32(k+cj)))
*_u8(a,uint32(l+cj))=uint8(dE)
ck=6
dF=int32(*_u8(a,uint32(k+ck)))
*_u8(a,uint32(l+ck))=uint8(dF)
cl=7
dG=int32(*_u8(a,uint32(k+cl)))
*_u8(a,uint32(l+cl))=uint8(dG)
cm=8
cn=k+cm
if cn!=n{k=cn
l=l+cm
goto ag
}
b:dH= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=dH+r
aX= *_i32(a,uint32(l1)+4)
if uint32(r)<65536{t=aX
goto k
}
*_i32(a,uint32(l1)+36)=1
dI= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(aX-dI)>>3
t=aX
k: *_i32(a,uint32(t))=aS
*_u16(a,uint32(t)+4)=uint16(r)
co=at-3
if 65536<=uint32(co){goto ah
}
ai: *_u16(a,uint32(t)+6)=uint16(co)
cp=t+8
*_i32(a,uint32(l1)+4)=cp
aw=n+at
dM= *_i32(a,uint32(l0)+220)
if dM!=0{goto aj
}
ak:if uint32(O)<uint32(aw){goto al
}
a1=aw
a2=cp
a3=au
a4=as
i=a1
cy=a2
X=a3
az=a4
am:Y=i-(X+h)
if 4294967292<uint32(Y-f){goto l
}
dO=base.B2i32(uint32(Y)<uint32(f))
if uint32(Y)<uint32(f){goto an
}
cz=h
ao:a5=cz+Y
dP= *_i32(a,uint32(a5))
dQ= *_i32(a,uint32(i))
if dP!=dQ{goto l
}
cA=4
p=i+cA
Z=a5+cA
if uint32(Y)<uint32(f){goto ap
}
a6=b
aq:cB=p+(a6-Z)
if uint32(cB)<uint32(b){goto ar
}
aA=b
as:cC=aA-3
if uint32(p)<uint32(cC){goto at
}
aa=Z
H=p
au:if uint32(aA-1)<=uint32(H){a7=aa
I=H
goto m
}
dR=int32(*_u16(a,uint32(aa)))
dS=int32(*_u16(a,uint32(H)))
if dR!=dS{a7=aa
I=H
goto m
}
cK=2
a7=aa+cK
I=H+cK
m:if uint32(I)<uint32(aA){goto av
}
cL=I
aw:u=cL-p
n:if a6==u+Z{goto ax
}
ba=u
ay:if uint32(i)<=uint32(P){goto az
}
N=cy
aA:cZ=1
*_i32(a,uint32(N))=cZ
d0=0
*_u16(a,uint32(N)+4)=uint16(d0)
c0=ba+cZ
if 65536<=uint32(c0){goto aB
}
aC: *_u16(a,uint32(N)+6)=uint16(c0)
c1=N+8
*_i32(a,uint32(l1)+4)=c1
aC=i+ba+4
if uint32(aC)<=uint32(O){a1=aC
a2=c1
a3=az
a4=X
i=a1
cy=a2
X=a3
az=a4
goto am
}
ac=aC
ad=X
ae=aC
af=az
c:if uint32(ae)<uint32(O){d=ac
v=ad
c=ae
am=af
goto N
}
c2=ac
c3=ad
c4=af
goto H
L:al=bf
goto M
g: *_i32(a,uint32(e)+12)=999999999
switch ag-4{case 0:goto aD
case 1:goto aE
default:}
switch al-4{case 0:goto aF
case 1:goto aG
default:}
du=Fn14882(m,l0,c,b,e+12)
a=m.M
g=du
a:if uint32(g)<=3{goto aH
}
T= *_i32(a,uint32(e)+12)
if uint32(T)<4{goto aI
}
if uint32(c)<=uint32(d){goto o
}
bU=c-(h+T)
aq=bU+3
dv=base.B2i32(uint32(aq)<uint32(f))
if uint32(aq)<uint32(f){goto aJ
}
aN=h
aK:if uint32(aq)<uint32(f){goto aL
}
aO=j
aM:if uint32(aN+aq)<=uint32(aO){goto o
}
U=c-1
ar=bU+aN+2
aP=g
aN:dw=int32(*_u8(a,uint32(U)))
dx=int32(*_u8(a,uint32(ar)))
if dw!=dx{goto aO
}
bV=1
bW=U-bV
bX=aP+bV
if uint32(d)<uint32(U){goto aP
}
aQ:aQ=bX
aR=bW+1
p:n=aR
as=T-3
at=aQ
au=v
aS=T
goto j
O:an=ah+(w-bs)
goto P
Q:aJ=ai
goto R
aR:q=int32(uint32(base.I32_ctz(bx^by))>>3)
goto i
S:ao=bv
goto T
U:bx= *_i32(a,uint32(Q))
by= *_i32(a,uint32(o))
if bx!=by{goto aR
}
x=0
aS:bz=x+(c+9)
if uint32(bw)<=uint32(bz){goto aT
}
bA=x+4
bB= *_i32(a,uint32(x+(an+8)))
bC= *_i32(a,uint32(bz))
if bB==bC{x=bA
goto aS
}
q=int32(uint32(base.I32_ctz(bC^bB))>>3)+bA
goto i
aT:bD=4
R=Q+x+bD
y=o+x+bD
goto V
W:dg=int32(*_u8(a,uint32(aK)))
dh=int32(*_u8(a,uint32(z)))
bF=z+base.B2i32(dg==dh)
goto X
Y:ap=o+q
bG=b-3
if uint32(bG)<=uint32(ap){goto aU
}
bH= *_i32(a,uint32(j))
bI= *_i32(a,uint32(ap))
if bH!=bI{goto aV
}
bJ=4
bK=o+q
A=0
aW:bL=bK+bJ+A
if uint32(bG)<=uint32(bL){goto aX
}
bM=A+4
bN= *_i32(a,uint32(A+(j+bJ)))
bO= *_i32(a,uint32(bL))
if bN==bO{A=bM
goto aW
}
aM=int32(uint32(base.I32_ctz(bN^bO))>>3)+bM
q:bS=aM+q
goto Z
aV:aM=int32(uint32(base.I32_ctz(bH^bI))>>3)
goto q
d:if uint32(C)<uint32(b){goto aY
}
bR=C
aZ:aM=bR-ap
goto q
r:if uint32(b-1)<=uint32(B){aL=S
C=B
goto d
}
di=int32(*_u16(a,uint32(S)))
dj=int32(*_u16(a,uint32(B)))
if di!=dj{aL=S
C=B
goto d
}
bQ=2
aL=S+bQ
C=B+bQ
goto d
aU:S=j
B=ap
goto r
aX:bP=4
S=j+A+bP
B=bK+A+bP
goto r
aY:dk=int32(*_u8(a,uint32(aL)))
dl=int32(*_u8(a,uint32(C)))
bR=C+base.B2i32(dk==dl)
goto aZ
aE:switch al-4{case 0:goto a0
case 1:goto a1
default:}
dr=Fn14879(m,l0,c,b,e+12)
a=m.M
g=dr
goto a
aD:switch al-4{case 0:goto a2
case 1:goto a3
default:}
do=Fn14876(m,l0,c,b,e+12)
a=m.M
g=do
goto a
a3:dn=Fn14875(m,l0,c,b,e+12)
a=m.M
g=dn
goto a
a2:dm=Fn14874(m,l0,c,b,e+12)
a=m.M
g=dm
goto a
a1:dq=Fn14878(m,l0,c,b,e+12)
a=m.M
g=dq
goto a
a0:dp=Fn14877(m,l0,c,b,e+12)
a=m.M
g=dp
goto a
aG:dt=Fn14881(m,l0,c,b,e+12)
a=m.M
g=dt
goto a
aF:ds=Fn14880(m,l0,c,b,e+12)
a=m.M
g=ds
goto a
aH:bT=c-d
*_i32(a,uint32(l0)+220)=base.B2i32(2047<uint32(bT))
ac=d
ad=v
ae=c+int32(uint32(bT)>>8)+1
af=am
goto c
aI:n=c
as=v
at=g
au=am
aS=T
goto j
o:aQ=g
aR=c
goto p
aJ:aN=bt
goto aK
aL:aO=bh
goto aM
aO:aQ=aP
aR=U+1
goto p
aP:if uint32(aO)<uint32(ar){U=bW
ar=ar-1
aP=bX
goto aN
}
goto aQ
s:dJ= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=dJ+r
dK= *_i32(a,uint32(l1)+4)
t=dK
goto k
aa:d4= *_i64(a,uint32(d))
d5= *_i64(a,uint32(d)+8)
*_i64(a,uint32(s)+8)=d5
*_i64(a,uint32(s))=d4
if uint32(r)<17{goto s
}
d6= *_i64(a,uint32(d)+16)
av= *_i32(a,uint32(l1)+12)
d7= *_i64(a,uint32(d)+24)
*_i64(a,uint32(av)+24)=d7
*_i64(a,uint32(av)+16)=d6
if uint32(r)<33{goto s
}
V=d+48
D=av+32
a4:bY=16
bZ=V-bY
d8= *_i64(a,uint32(bZ))
d9= *_i64(a,uint32(bZ)+8)
*_i64(a,uint32(D)+8)=d9
*_i64(a,uint32(D))=d8
ea= *_i64(a,uint32(V))
eb= *_i64(a,uint32(V)+8)
*_i64(a,uint32(D+24))=eb
*_i64(a,uint32(D+bY))=ea
b0=32
b1=D+b0
if uint32(b1)<uint32(av+r){V=V+b0
D=b1
goto a4
}
goto b
ab:ec= *_i64(a,uint32(d))
ed= *_i64(a,uint32(d)+8)
*_i64(a,uint32(s)+8)=ed
*_i64(a,uint32(s))=ec
b2=P-d
b3=s+b2
if 17<=uint32(b2){goto a5
}
a6:F=P
aT=b3
goto ac
a5:W=d+32
E=s+16
a7:b4=16
b5=W-b4
ee= *_i64(a,uint32(b5))
ef= *_i64(a,uint32(b5)+8)
*_i64(a,uint32(E)+8)=ef
*_i64(a,uint32(E))=ee
eg= *_i64(a,uint32(W))
eh= *_i64(a,uint32(W)+8)
*_i64(a,uint32(E+24))=eh
*_i64(a,uint32(E+b4))=eg
b6=32
b7=E+b6
if uint32(b7)<uint32(b3){W=W+b6
E=b7
goto a7
}
goto a6
ad:cd=F
ce=aT
goto af
ah: *_i32(a,uint32(l1)+36)=2
dL= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(t-dL)>>3
goto ai
aj:ax= *_i32(a,uint32(l0)+28)
cq=8
cr=ax+h
cs=bk-cr
if uint32(cq)<=uint32(cs){goto a8
}
ct=cs
a9:if uint32(cr)<=uint32(O){goto ba
}
aY=0
bb:if uint32(ax)<uint32(ax+aY){goto bc
}
bd: *_i32(a,uint32(l0)+220)=0
goto ak
a8:ct=cq
goto a9
ba:aY=ct
goto bb
bc:cu= *_i32(a,uint32(l0)+36)
c7=base.I64_extend_i32_u(56-cu)
bc= *_i64(a,uint32(l0)+80)
ay=ax
cv=aY
be:aZ=ay+h
switch aE-5{case 0:goto bf
case 1:goto bg
default:}
dN= *_i32(a,uint32(aZ))
a0=int32(uint32(dN*-1640531535^base.I32_wrap_i64(bc))>>(uint(24-cu)%32))
t: *_i32(a,uint32(l0+44+ay&7<<2))=a0
cw=1
cx=cv-cw
if cx!=0{ay=ay+cw
cv=cx
goto be
}
goto bd
bg:ej= *_i64(a,uint32(aZ))
a0=base.I32_wrap_i64(int64(uint64(ej*-3523014627193847808^bc)>>(uint(c7)%64)))
goto t
bf:ei= *_i64(a,uint32(aZ))
a0=base.I32_wrap_i64(int64(uint64(ei*-3523014627271114752^bc)>>(uint(c7)%64)))
goto t
al:ac=aw
ad=as
ae=aw
af=au
goto c
bh:ac=i
ad=az
ae=i
af=X
goto c
l:goto bh
an:cz=bt
goto ao
ap:a6=ai
goto aq
bi:u=int32(uint32(base.I32_ctz(cD^cE))>>3)
goto n
ar:aA=cB
goto as
at:cD= *_i32(a,uint32(Z))
cE= *_i32(a,uint32(p))
if cD!=cE{goto bi
}
c5=8
G=0
bj:cF=G+(i+c5)
if uint32(cC)<=uint32(cF){goto bk
}
cG=G+4
cH= *_i32(a,uint32(G+(a5+c5)))
cI= *_i32(a,uint32(cF))
if cH==cI{G=cG
goto bj
}
u=int32(uint32(base.I32_ctz(cI^cH))>>3)+cG
goto n
bk:cJ=4
aa=Z+G+cJ
H=p+G+cJ
goto au
av:dT=int32(*_u8(a,uint32(a7)))
dU=int32(*_u8(a,uint32(I)))
cL=I+base.B2i32(dT==dU)
goto aw
ax:aB=p+u
cM=b-3
if uint32(cM)<=uint32(aB){goto bl
}
cN= *_i32(a,uint32(j))
cO= *_i32(a,uint32(aB))
if cN!=cO{goto bm
}
cP=4
cQ=p+u
J=0
bn:cR=cQ+cP+J
if uint32(cM)<=uint32(cR){goto bo
}
cS=J+4
cT= *_i32(a,uint32(J+(j+cP)))
cU= *_i32(a,uint32(cR))
if cT==cU{J=cS
goto bn
}
a9=int32(uint32(base.I32_ctz(cT^cU))>>3)+cS
u:ba=a9+u
goto ay
bm:a9=int32(uint32(base.I32_ctz(cN^cO))>>3)
goto u
e:if uint32(L)<uint32(b){goto bp
}
cX=L
bq:a9=cX-aB
goto u
v:if uint32(b-1)<=uint32(K){a8=ab
L=K
goto e
}
dV=int32(*_u16(a,uint32(ab)))
dW=int32(*_u16(a,uint32(K)))
if dV!=dW{a8=ab
L=K
goto e
}
cW=2
a8=ab+cW
L=K+cW
goto e
bl:ab=j
K=aB
goto v
bo:cV=4
ab=j+J+cV
K=cQ+J+cV
goto v
bp:dX=int32(*_u8(a,uint32(a8)))
dY=int32(*_u8(a,uint32(L)))
cX=L+base.B2i32(dX==dY)
goto bq
az:ek= *_i64(a,uint32(i))
cY= *_i32(a,uint32(l1)+12)
el= *_i64(a,uint32(i)+8)
*_i64(a,uint32(cY)+8)=el
*_i64(a,uint32(cY))=ek
dZ= *_i32(a,uint32(l1)+4)
N=dZ
goto aA
aB: *_i32(a,uint32(l1)+36)=2
d1= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(N-d1)>>3
goto aC
}
func Fn14883(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var db,f,bg,bh,bi,aG,bj,ag,aH,h,g,j,aI,ah,dc,bk int32
var ai,bl,aj,bm,b,bn,bo,bp,bq,O,aJ,br,ak,bs,aK,dd int32
var aL,bt,bu,al,P,bv,bw,d,v,c,am,bx,aM,w,de,an int32
var df,dg,o,Q,aN,by,ao,bz,bA,bB,x,bC,bD,bE,bF,bG int32
var R,y,dh,di,bH,aO,z,dj,dk,bI,q,ap,bJ,bK,bL,bM int32
var bN,A,bO,bP,bQ,bR,bS,S,B,dl,dm,bT,aP,C,dn,do int32
var bU,aQ,bV,dp,dq,dr,ds,dt,du,dv,dw,dx,e,bW,aq,aR int32
var T,bX,ar,dy,aS,aT,U,as,aU,dz,dA,bY,bZ,b0,at,au int32
var n,av,aw,ax,aV,r,s,ay,V,D,b1,b2,b3,b4,b5,b6 int32
var W,E,b7,b8,b9,ca,F,aW,cb,aX,aY,cc,dB,aZ,cd,ce int32
var cf,cg,ch,k,l,dC,ci,dD,cj,dE,ck,dF,cl,dG,cm,dH int32
var cn,dI,co,dJ,cp,cq,dK,a0,dL,dM,dN,t,cr,dO,cs,az int32
var dP,aA,ct,cu,cv,cw,a1,cx,aB,cy,a2,dQ,a3,cz,cA,i int32
var a4,cB,a5,X,a6,aC,a7,Y,dR,cC,a8,dS,dT,cD,p,Z int32
var a9,cE,aD,cF,cG,cH,G,cI,cJ,cK,cL,cM,aa,H,dU,dV int32
var cN,ba,I,dW,dX,cO,u,aE,cP,cQ,cR,cS,cT,J,cU,cV int32
var cW,cX,cY,ab,K,dY,dZ,cZ,bb,L,d0,d1,c0,bc,bd,c1 int32
var d2,N,c2,d3,c3,d4,c4,aF,ac,ad,ae,af,c5,c6,c7,c8 int32
var c9,be,d5,d6,d7,d8,d9,ea,eb,ec,ed,ee,ef,eg,eh,ei int64
var ej,ek,da,bf,el,em,en,eo int64
_,_,_=de,dy,dR
db=m.G0
f=db-16
m.G0=f
bg= *_i32(a,uint32(l2)+4)
bh= *_i32(a,uint32(l2))
*_i32(a,uint32(l0)+220)=0
bi= *_i32(a,uint32(l0)+196)
aG=4
bj= *_i32(a,uint32(l0)+200)
if uint32(bj)<=uint32(aG){goto v
}
ag=bj
w:if 6<=uint32(ag){goto x
}
aH=ag
y:h= *_i32(a,uint32(l0)+4)
g= *_i32(a,uint32(l0)+12)
j=h+g
aI= *_i32(a,uint32(l0)+180)
ah= *_i32(a,uint32(aI)+4)
dc= *_i32(a,uint32(aI)+12)
bk=ah+dc
ai= *_i32(a,uint32(aI))
bl=base.B2i32(l3-j==bk-ai)
aj= *_i32(a,uint32(l0)+28)
bm=8
b=l3+l4
bn=b-15
bo=aj+h
bp=bn-bo
if uint32(bm)<=uint32(bp){goto z
}
bq=bp
A:O=b-16
if uint32(bo)<=uint32(O){goto B
}
aJ=0
C:if uint32(aj)<uint32(aj+aJ){goto D
}
E:if bl<l4-16{goto F
}
c5=l3
c6=bh
c7=bg
G: *_i32(a,uint32(l2)+4)=c7
*_i32(a,uint32(l2))=c6
m.G0=f+16
return b-c5
v:ag=aG
goto w
x:aH=6
goto y
z:bq=bm
goto A
B:aJ=bq
goto C
D:br= *_i32(a,uint32(l0)+36)
c9=base.I64_extend_i32_u(56-br)
be= *_i64(a,uint32(l0)+80)
ak=aj
bs=aJ
H:aK=ak+h
switch aH-5{case 0:goto I
case 1:goto J
default:}
dd= *_i32(a,uint32(aK))
aL=int32(uint32(dd*-1640531535^base.I32_wrap_i64(be))>>(uint(24-br)%32))
g: *_i32(a,uint32(l0+44+ak&7<<2))=aL
bt=1
bu=bs-bt
if bu!=0{ak=ak+bt
bs=bu
goto H
}
goto E
J:d6= *_i64(a,uint32(aK))
aL=base.I32_wrap_i64(int64(uint64(d6*-3523014627193847808^be)>>(uint(c9)%64)))
goto g
I:d5= *_i64(a,uint32(aK))
aL=base.I32_wrap_i64(int64(uint64(d5*-3523014627271114752^be)>>(uint(c9)%64)))
goto g
F:if uint32(aG)<uint32(bi){goto K
}
al=4
L:P=b-32
bv=ah-ai+g
bw=ah-bv
d=l3
v=bh
c=l3+bl
am=bg
M:bx=1
aM=c+bx
w=c-(v+h)+bx
if 4294967292<uint32(w-g){goto h
}
de=base.B2i32(uint32(w)<uint32(g))
if uint32(w)<uint32(g){goto N
}
an=w+h
O:df= *_i32(a,uint32(an))
dg= *_i32(a,uint32(aM))
if df!=dg{goto h
}
o=c+5
Q=an+4
if uint32(w)<uint32(g){goto P
}
aN=b
Q:by=o+(aN-Q)
if uint32(by)<uint32(b){goto R
}
ao=b
S:bz=ao-3
if uint32(o)<uint32(bz){goto T
}
R=Q
y=o
U:if uint32(ao-1)<=uint32(y){aO=R
z=y
goto i
}
dh=int32(*_u16(a,uint32(R)))
di=int32(*_u16(a,uint32(y)))
if dh!=di{aO=R
z=y
goto i
}
bH=2
aO=R+bH
z=y+bH
i:if uint32(z)<uint32(ao){goto V
}
bI=z
W:q=bI-o
j:if aN==q+Q{goto X
}
bV=q
Y:n=aM
av=v
aw=bV+4
ax=am
aV=1
k:r=n-d
s= *_i32(a,uint32(l1)+12)
if uint32(n)<=uint32(P){goto Z
}
if uint32(d)<=uint32(P){goto aa
}
F=d
aW=s
ab:if uint32(n)<=uint32(F){goto b
}
cb=(n-F)&7
if cb==0{goto ac
}
aX=F
aY=aW
cc=cb
ad:dB=int32(*_u8(a,uint32(aX)))
*_u8(a,uint32(aY))=uint8(dB)
aZ=1
cd=aY+aZ
ce=aX+aZ
cf=cc-aZ
if cf!=0{aX=ce
aY=cd
cc=cf
goto ad
}
cg=ce
ch=cd
ae:if 4294967288<uint32(F-n){goto b
}
k=cg
l=ch
af:dC=int32(*_u8(a,uint32(k)))
*_u8(a,uint32(l))=uint8(dC)
ci=1
dD=int32(*_u8(a,uint32(k+ci)))
*_u8(a,uint32(l+ci))=uint8(dD)
cj=2
dE=int32(*_u8(a,uint32(k+cj)))
*_u8(a,uint32(l+cj))=uint8(dE)
ck=3
dF=int32(*_u8(a,uint32(k+ck)))
*_u8(a,uint32(l+ck))=uint8(dF)
cl=4
dG=int32(*_u8(a,uint32(k+cl)))
*_u8(a,uint32(l+cl))=uint8(dG)
cm=5
dH=int32(*_u8(a,uint32(k+cm)))
*_u8(a,uint32(l+cm))=uint8(dH)
cn=6
dI=int32(*_u8(a,uint32(k+cn)))
*_u8(a,uint32(l+cn))=uint8(dI)
co=7
dJ=int32(*_u8(a,uint32(k+co)))
*_u8(a,uint32(l+co))=uint8(dJ)
cp=8
cq=k+cp
if cq!=n{k=cq
l=l+cp
goto af
}
b:dK= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=dK+r
a0= *_i32(a,uint32(l1)+4)
if uint32(r)<65536{t=a0
goto l
}
*_i32(a,uint32(l1)+36)=1
dL= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(a0-dL)>>3
t=a0
l: *_i32(a,uint32(t))=aV
*_u16(a,uint32(t)+4)=uint16(r)
cr=aw-3
if 65536<=uint32(cr){goto ag
}
ah: *_u16(a,uint32(t)+6)=uint16(cr)
cs=t+8
*_i32(a,uint32(l1)+4)=cs
az=n+aw
dP= *_i32(a,uint32(l0)+220)
if dP!=0{goto ai
}
aj:if uint32(O)<uint32(az){goto ak
}
a4=az
a5=cs
a6=ax
a7=av
i=a4
cB=a5
X=a6
aC=a7
al:Y=i-(X+h)
if 4294967292<uint32(Y-g){goto m
}
dR=base.B2i32(uint32(Y)<uint32(g))
if uint32(Y)<uint32(g){goto am
}
cC=h
an:a8=cC+Y
dS= *_i32(a,uint32(a8))
dT= *_i32(a,uint32(i))
if dS!=dT{goto m
}
cD=4
p=i+cD
Z=a8+cD
if uint32(Y)<uint32(g){goto ao
}
a9=b
ap:cE=p+(a9-Z)
if uint32(cE)<uint32(b){goto aq
}
aD=b
ar:cF=aD-3
if uint32(p)<uint32(cF){goto as
}
aa=Z
H=p
at:if uint32(aD-1)<=uint32(H){ba=aa
I=H
goto n
}
dU=int32(*_u16(a,uint32(aa)))
dV=int32(*_u16(a,uint32(H)))
if dU!=dV{ba=aa
I=H
goto n
}
cN=2
ba=aa+cN
I=H+cN
n:if uint32(I)<uint32(aD){goto au
}
cO=I
av:u=cO-p
o:if a9==u+Z{goto aw
}
bd=u
ax:if uint32(i)<=uint32(P){goto ay
}
N=cB
az:c2=1
*_i32(a,uint32(N))=c2
d3=0
*_u16(a,uint32(N)+4)=uint16(d3)
c3=bd+c2
if 65536<=uint32(c3){goto aA
}
aB: *_u16(a,uint32(N)+6)=uint16(c3)
c4=N+8
*_i32(a,uint32(l1)+4)=c4
aF=i+bd+4
if uint32(aF)<=uint32(O){a4=aF
a5=c4
a6=aC
a7=X
i=a4
cB=a5
X=a6
aC=a7
goto al
}
ac=aF
ad=X
ae=aF
af=aC
c:if uint32(ae)<uint32(O){d=ac
v=ad
c=ae
am=af
goto M
}
c5=ac
c6=ad
c7=af
goto G
K:al=bi
goto L
h: *_i32(a,uint32(f)+12)=999999999
switch ag-4{case 0:goto aC
case 1:goto aD
default:}
switch al-4{case 0:goto aE
case 1:goto aF
default:}
dx=Fn14892(m,l0,c,b,f+12)
a=m.M
e=dx
a:if uint32(e)<=3{goto aG
}
aq= *_i32(a,uint32(f)+12)
if e!=0{goto aH
}
aR=1
aI:if e!=0{goto aJ
}
T=aM
aK:if uint32(aq)<4{goto aL
}
if uint32(c)<=uint32(d){at=T
au=e
goto d
}
bX=c-(aq+h)
ar=bX+3
dy=base.B2i32(uint32(ar)<uint32(g))
if uint32(ar)<uint32(g){goto aM
}
aS=h
aN:if uint32(ar)<uint32(g){goto aO
}
aT=j
aP:if uint32(aS+ar)<=uint32(aT){at=T
au=e
goto d
}
U=T-1
as=bX+aS+2
aU=e
aQ:dz=int32(*_u8(a,uint32(U)))
dA=int32(*_u8(a,uint32(as)))
if dz!=dA{goto aR
}
bY=1
bZ=U-bY
b0=aU+bY
if uint32(d)<uint32(U){goto aS
}
aT:at=bZ+1
au=b0
d:n=at
av=aq-3
aw=au
ax=v
aV=aR
goto k
N:an=ah+(w-bv)
goto O
P:aN=ai
goto Q
aU:q=int32(uint32(base.I32_ctz(bA^bB))>>3)
goto j
R:ao=by
goto S
T:bA= *_i32(a,uint32(Q))
bB= *_i32(a,uint32(o))
if bA!=bB{goto aU
}
x=0
aV:bC=x+(c+9)
if uint32(bz)<=uint32(bC){goto aW
}
bD=x+4
bE= *_i32(a,uint32(x+(an+8)))
bF= *_i32(a,uint32(bC))
if bE==bF{x=bD
goto aV
}
q=int32(uint32(base.I32_ctz(bF^bE))>>3)+bD
goto j
aW:bG=4
R=Q+x+bG
y=o+x+bG
goto U
V:dj=int32(*_u8(a,uint32(aO)))
dk=int32(*_u8(a,uint32(z)))
bI=z+base.B2i32(dj==dk)
goto W
X:ap=o+q
bJ=b-3
if uint32(bJ)<=uint32(ap){goto aX
}
bK= *_i32(a,uint32(j))
bL= *_i32(a,uint32(ap))
if bK!=bL{goto aY
}
bM=4
bN=o+q
A=0
aZ:bO=bN+bM+A
if uint32(bJ)<=uint32(bO){goto a0
}
bP=A+4
bQ= *_i32(a,uint32(A+(j+bM)))
bR= *_i32(a,uint32(bO))
if bQ==bR{A=bP
goto aZ
}
aQ=int32(uint32(base.I32_ctz(bQ^bR))>>3)+bP
p:bV=aQ+q
goto Y
aY:aQ=int32(uint32(base.I32_ctz(bK^bL))>>3)
goto p
e:if uint32(C)<uint32(b){goto a1
}
bU=C
a2:aQ=bU-ap
goto p
q:if uint32(b-1)<=uint32(B){aP=S
C=B
goto e
}
dl=int32(*_u16(a,uint32(S)))
dm=int32(*_u16(a,uint32(B)))
if dl!=dm{aP=S
C=B
goto e
}
bT=2
aP=S+bT
C=B+bT
goto e
aX:S=j
B=ap
goto q
a0:bS=4
S=j+A+bS
B=bN+A+bS
goto q
a1:dn=int32(*_u8(a,uint32(aP)))
do=int32(*_u8(a,uint32(C)))
bU=C+base.B2i32(dn==do)
goto a2
aD:switch al-4{case 0:goto a3
case 1:goto a4
default:}
du=Fn14889(m,l0,c,b,f+12)
a=m.M
e=du
goto a
aC:switch al-4{case 0:goto a5
case 1:goto a6
default:}
dr=Fn14886(m,l0,c,b,f+12)
a=m.M
e=dr
goto a
a6:dq=Fn14885(m,l0,c,b,f+12)
a=m.M
e=dq
goto a
a5:dp=Fn14884(m,l0,c,b,f+12)
a=m.M
e=dp
goto a
a4:dt=Fn14888(m,l0,c,b,f+12)
a=m.M
e=dt
goto a
a3:ds=Fn14887(m,l0,c,b,f+12)
a=m.M
e=ds
goto a
aF:dw=Fn14891(m,l0,c,b,f+12)
a=m.M
e=dw
goto a
aE:dv=Fn14890(m,l0,c,b,f+12)
a=m.M
e=dv
goto a
aG:bW=c-d
*_i32(a,uint32(l0)+220)=base.B2i32(2047<uint32(bW))
ac=d
ad=v
ae=c+int32(uint32(bW)>>8)+1
af=am
goto c
aH:aR=aq
goto aI
aJ:T=c
goto aK
aL:n=T
av=v
aw=e
ax=am
aV=aR
goto k
aM:aS=bw
goto aN
aO:aT=bk
goto aP
aR:at=U+1
au=aU
goto d
aS:if uint32(aT)<uint32(as){U=bZ
as=as-1
aU=b0
goto aQ
}
goto aT
r:dM= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=dM+r
dN= *_i32(a,uint32(l1)+4)
t=dN
goto l
Z:d7= *_i64(a,uint32(d))
d8= *_i64(a,uint32(d)+8)
*_i64(a,uint32(s)+8)=d8
*_i64(a,uint32(s))=d7
if uint32(r)<17{goto r
}
d9= *_i64(a,uint32(d)+16)
ay= *_i32(a,uint32(l1)+12)
ea= *_i64(a,uint32(d)+24)
*_i64(a,uint32(ay)+24)=ea
*_i64(a,uint32(ay)+16)=d9
if uint32(r)<33{goto r
}
V=d+48
D=ay+32
a7:b1=16
b2=V-b1
eb= *_i64(a,uint32(b2))
ec= *_i64(a,uint32(b2)+8)
*_i64(a,uint32(D)+8)=ec
*_i64(a,uint32(D))=eb
ed= *_i64(a,uint32(V))
ee= *_i64(a,uint32(V)+8)
*_i64(a,uint32(D+24))=ee
*_i64(a,uint32(D+b1))=ed
b3=32
b4=D+b3
if uint32(b4)<uint32(ay+r){V=V+b3
D=b4
goto a7
}
goto b
aa:ef= *_i64(a,uint32(d))
eg= *_i64(a,uint32(d)+8)
*_i64(a,uint32(s)+8)=eg
*_i64(a,uint32(s))=ef
b5=P-d
b6=s+b5
if 17<=uint32(b5){goto a8
}
a9:F=P
aW=b6
goto ab
a8:W=d+32
E=s+16
ba:b7=16
b8=W-b7
eh= *_i64(a,uint32(b8))
ei= *_i64(a,uint32(b8)+8)
*_i64(a,uint32(E)+8)=ei
*_i64(a,uint32(E))=eh
ej= *_i64(a,uint32(W))
ek= *_i64(a,uint32(W)+8)
*_i64(a,uint32(E+24))=ek
*_i64(a,uint32(E+b7))=ej
b9=32
ca=E+b9
if uint32(ca)<uint32(b6){W=W+b9
E=ca
goto ba
}
goto a9
ac:cg=F
ch=aW
goto ae
ag: *_i32(a,uint32(l1)+36)=2
dO= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(t-dO)>>3
goto ah
ai:aA= *_i32(a,uint32(l0)+28)
ct=8
cu=aA+h
cv=bn-cu
if uint32(ct)<=uint32(cv){goto bb
}
cw=cv
bc:if uint32(cu)<=uint32(O){goto bd
}
a1=0
be:if uint32(aA)<uint32(aA+a1){goto bf
}
bg: *_i32(a,uint32(l0)+220)=0
goto aj
bb:cw=ct
goto bc
bd:a1=cw
goto be
bf:cx= *_i32(a,uint32(l0)+36)
da=base.I64_extend_i32_u(56-cx)
bf= *_i64(a,uint32(l0)+80)
aB=aA
cy=a1
bh:a2=aB+h
switch aH-5{case 0:goto bi
case 1:goto bj
default:}
dQ= *_i32(a,uint32(a2))
a3=int32(uint32(dQ*-1640531535^base.I32_wrap_i64(bf))>>(uint(24-cx)%32))
s: *_i32(a,uint32(l0+44+aB&7<<2))=a3
cz=1
cA=cy-cz
if cA!=0{aB=aB+cz
cy=cA
goto bh
}
goto bg
bj:em= *_i64(a,uint32(a2))
a3=base.I32_wrap_i64(int64(uint64(em*-3523014627193847808^bf)>>(uint(da)%64)))
goto s
bi:el= *_i64(a,uint32(a2))
a3=base.I32_wrap_i64(int64(uint64(el*-3523014627271114752^bf)>>(uint(da)%64)))
goto s
ak:ac=az
ad=av
ae=az
af=ax
goto c
bk:ac=i
ad=aC
ae=i
af=X
goto c
m:goto bk
am:cC=bw
goto an
ao:a9=ai
goto ap
bl:u=int32(uint32(base.I32_ctz(cG^cH))>>3)
goto o
aq:aD=cE
goto ar
as:cG= *_i32(a,uint32(Z))
cH= *_i32(a,uint32(p))
if cG!=cH{goto bl
}
c8=8
G=0
bm:cI=G+(i+c8)
if uint32(cF)<=uint32(cI){goto bn
}
cJ=G+4
cK= *_i32(a,uint32(G+(a8+c8)))
cL= *_i32(a,uint32(cI))
if cK==cL{G=cJ
goto bm
}
u=int32(uint32(base.I32_ctz(cL^cK))>>3)+cJ
goto o
bn:cM=4
aa=Z+G+cM
H=p+G+cM
goto at
au:dW=int32(*_u8(a,uint32(ba)))
dX=int32(*_u8(a,uint32(I)))
cO=I+base.B2i32(dW==dX)
goto av
aw:aE=p+u
cP=b-3
if uint32(cP)<=uint32(aE){goto bo
}
cQ= *_i32(a,uint32(j))
cR= *_i32(a,uint32(aE))
if cQ!=cR{goto bp
}
cS=4
cT=p+u
J=0
bq:cU=cT+cS+J
if uint32(cP)<=uint32(cU){goto br
}
cV=J+4
cW= *_i32(a,uint32(J+(j+cS)))
cX= *_i32(a,uint32(cU))
if cW==cX{J=cV
goto bq
}
bc=int32(uint32(base.I32_ctz(cW^cX))>>3)+cV
t:bd=bc+u
goto ax
bp:bc=int32(uint32(base.I32_ctz(cQ^cR))>>3)
goto t
f:if uint32(L)<uint32(b){goto bs
}
c0=L
bt:bc=c0-aE
goto t
u:if uint32(b-1)<=uint32(K){bb=ab
L=K
goto f
}
dY=int32(*_u16(a,uint32(ab)))
dZ=int32(*_u16(a,uint32(K)))
if dY!=dZ{bb=ab
L=K
goto f
}
cZ=2
bb=ab+cZ
L=K+cZ
goto f
bo:ab=j
K=aE
goto u
br:cY=4
ab=j+J+cY
K=cT+J+cY
goto u
bs:d0=int32(*_u8(a,uint32(bb)))
d1=int32(*_u8(a,uint32(L)))
c0=L+base.B2i32(d0==d1)
goto bt
ay:en= *_i64(a,uint32(i))
c1= *_i32(a,uint32(l1)+12)
eo= *_i64(a,uint32(i)+8)
*_i64(a,uint32(c1)+8)=eo
*_i64(a,uint32(c1))=en
d2= *_i32(a,uint32(l1)+4)
N=d2
goto az
aA: *_i32(a,uint32(l1)+36)=2
d4= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(N-d4)>>3
goto aB
}
func Fn14885(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var dl,Y,f,c,dm,aA,dn,Z,aB,do,ba,G,dp,bb,bc,aC int32
var aa,ab,dq,ac,H,ad,bd,be,bf,dr,ds,bg,aD,bh,dt,bi int32
var bj,aE,bk,bl,du,dv,aF,aG,o,bm,bn,bo,bp,bq,br,aH int32
var dw,dx,ae,bs,dy,bt,bu,af,aI,aJ,dz,dA,I,bv,bw,dB int32
var dC,bx,aK,by,dD,bz,bA,aL,bB,bC,bD,dE,dF,J,bE,bF int32
var dG,aM,bG,d,aN,bH,e,g,dH,bI,b,h,ag,ah,dI,bJ int32
var ai,aO,dJ,bK,dK,bL,dL,bM,dM,bN,dN,bO,dO,bP,bQ,bR int32
var bS,bT,K,aj,bU,bV,bW,ak,L,N,al,bX,bY,bZ,b0,aP int32
var b1,b2,b3,b4,aQ,p,aR,aS,b5,dP,dQ,b6,b7,am,b8,aT int32
var b9,ca,cb,q,O,dR,dS,cc,r,aU,dT,dU,cd,s,an,ce int32
var ao,i,P,aV,cf,dV,cg,ch,dW,ap,j,aW,aX,aY,ci,Q int32
var aZ,a0,dX,dY,R,cj,aq,ck,cl,cm,t,cn,co,cp,cq,cr int32
var S,u,dZ,d0,cs,a1,v,d1,d2,ct,l,ar,cu,cv,cw,cx int32
var cy,w,cz,cA,cB,cC,cD,T,x,d3,d4,cE,a2,y,d5,d6 int32
var cF,a3,cG,as,at,cH,a4,cI,cJ,cK,z,cL,cM,cN,cO,cP int32
var k,d7,cQ,a5,au,cR,a6,d8,U,cS,av,cT,cU,cV,A,cW int32
var cX,cY,cZ,c0,V,B,d9,ea,c1,a7,C,eb,ec,c2,n,aw int32
var c3,c4,c5,c6,c7,D,c8,c9,da,db,dc,W,E,ed,ee,dd int32
var a8,F,ef,eg,de,a9,df,ax,ay,dg,X,dh,di int32
var dj,az,dk int64
dl=m.G0
Y=dl-256
m.G0=Y
f= *_i32(a,uint32(l0)+4)
c=l1-f
dm= *_i32(a,uint32(l0)+184)
aA= *_i32(a,uint32(l0)+16)
dn= *_i32(a,uint32(l0)+24)
Z= *_i32(a,uint32(l0)+196)
aB=5
do= *_i32(a,uint32(l1))
ba=do* -1640531535
G= *_i32(a,uint32(l0)+180)
dp= *_i32(a,uint32(G)+192)
bb= *_i32(a,uint32(l0)+12)
if uint32(aB)<=uint32(Z){goto u
}
bc=Z
v:dj= *_i64(a,uint32(l0)+80)
aC= *_i32(a,uint32(l0)+36)
aa= *_i32(a,uint32(l0)+40)
ab= *_i32(a,uint32(l0)+92)
dq= *_i32(a,uint32(l0)+220)
if dq==0{goto w
}
*_i32(a,uint32(l0)+28)=c
J=int32(uint32(ba^base.I32_wrap_i64(dj))>>(uint(24-aC)%32))
x:bE=1
bF=bE<<(uint(bc)%32)
dG= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(l0)+88)=dG+J
aM=3
bG=int32(uint32(J)>>(uint(aM)%32))&536870880
d=aa+bG
aN=int32(*_u8(a,uint32(d)))
bH=ab+bG<<2
e=16843009
g=J&255*e
dH= *_i32(a,uint32(d)+28)
bI=g^dH
b= -2139062144
h=2113665
ag=24
ah=240
dI= *_i32(a,uint32(d)+24)
bJ=dI^g
ai=28
aO=8
dJ= *_i32(a,uint32(d)+20)
bK=dJ^g
dK= *_i32(a,uint32(d)+16)
bL=dK^g
dL= *_i32(a,uint32(d)+12)
bM=dL^g
dM= *_i32(a,uint32(d)+8)
bN=dM^g
dN= *_i32(a,uint32(d)+4)
bO=dN^g
dO= *_i32(a,uint32(d))
bP=dO^g
bQ=(((int32(uint32((bI|b-e|bI)&b*h)>>(uint(ag)%32))&ah|int32(uint32((bJ|b-e|bJ)&b*h)>>(uint(ai)%32)))<<(uint(aO)%32)|int32(uint32((bK|b-e|bK)&b*h)>>(uint(ag)%32))&ah|int32(uint32((bL|b-e|bL)&b*h)>>(uint(ai)%32)))<<(uint(aO)%32)|int32(uint32((bM|b-e|bM)&b*h)>>(uint(ag)%32))&ah|int32(uint32((bN|b-e|bN)&b*h)>>(uint(ai)%32)))<<(uint(aO)%32)|int32(uint32((bO|b-e|bO)&b*h)>>(uint(ag)%32))&ah|int32(uint32((bP|b-e|bP)&b*h)>>(uint(ai)%32))
if bQ== -1{goto y
}
bR=int32(1)<<(uint(dm)%32)
if uint32(bR)<uint32(c-aA){goto z
}
bS=aA
A:if dn!=0{goto B
}
bT=bS
C:K=0
aj=bF
az=base.I64_extend_i32_u(base.I32_rotr(bQ^-1,aN))
D:bU=(base.I32_wrap_i64(base.I64_ctz(az))+aN)&31
if bU!=0{goto E
}
ak=K
L=aj
F:dk=(az-1)&az
if dk==0{N=ak
al=L
goto b
}
if L!=0{K=ak
aj=L
az=dk
goto D
}
N=ak
al=L
b:if 5<uint32(Z){goto G
}
bX=0
H:bY=31
bZ=(aN-1)&bY
if bZ!=0{goto I
}
b0=bY
J:aP=b0+bZ
*_u8(a,uint32(d))=uint8(aP)
*_u8(a,uint32(aP+d))=uint8(J)
b1= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=b1+1
*_i32(a,uint32(bH+aP<<2))=b1
if N==0{ao=aM
goto e
}
b2=4
b3=3
b4=l2-b3
aQ=0
p=aM
K:aR= *_i32(a,uint32(Y+aQ<<2))
aS=f+aR
b5=3
dP= *_i32(a,uint32(aS+p-b5))
dQ= *_i32(a,uint32(l1+p-b5))
if dP!=dQ{an=p
goto f
}
if uint32(b4)<=uint32(l1){goto L
}
b6= *_i32(a,uint32(aS))
b7= *_i32(a,uint32(l1))
if b6==b7{goto M
}
s=int32(uint32(base.I32_ctz(b7^b6))>>3)
g:if uint32(s)<=uint32(p){an=p
goto f
}
*_i32(a,uint32(l3))=c+b3-aR
if l1+s==l2{ao=s
goto e
}
an=s
f:ce=aQ+1
if ce!=N{aQ=ce
p=an
goto K
}
ao=an
e:i=f+bb
P= *_i32(a,uint32(G))
aV= *_i32(a,uint32(G)+4)
cf=P-(bb+aV)
dV= *_i32(a,uint32(G)+92)
cg=dV+int32(uint32(ba)>>(uint(34-dp)%32))<<2<<2
ch= *_i32(a,uint32(cg)+12)
dW= *_i32(a,uint32(G)+100)
ap=al+bX
if ap==0{goto N
}
j=l1+4
aW=3
if uint32(aW)<=uint32(ap){goto O
}
aX=ap
P:aY=cg
ci=aX
Q=ao
Q:aZ= *_i32(a,uint32(aY))
if aZ==0{goto R
}
a0=aZ+aV
dX= *_i32(a,uint32(a0))
dY= *_i32(a,uint32(l1))
if dX!=dY{at=Q
goto h
}
R=a0+4
cj=j+(P-R)
if uint32(cj)<uint32(l2){goto S
}
aq=l2
T:ck=aq-3
if uint32(j)<uint32(ck){goto U
}
S=R
u=j
V:if uint32(aq-1)<=uint32(u){a1=S
v=u
goto i
}
dZ=int32(*_u16(a,uint32(S)))
d0=int32(*_u16(a,uint32(u)))
if dZ!=d0{a1=S
v=u
goto i
}
cs=2
a1=S+cs
v=u+cs
i:if uint32(v)<uint32(aq){goto W
}
ct=v
X:l=ct-j
j:if P==l+R{goto Y
}
cG=l
Z:as=cG+4
if uint32(as)<=uint32(Q){at=Q
goto h
}
*_i32(a,uint32(l3))=c+cf+aW-aZ
if l1+as==l2{X=as
goto a
}
at=as
h:cH=ci-1
if cH!=0{aY=aY+4
ci=cH
Q=at
goto Q
}
a4=at
cI=aX
aa:cJ=ap-cI
cK=ch&255
if uint32(cJ)<uint32(cK){goto ab
}
z=cK
ac:if z==0{X=a4
goto a
}
cL=z&3
if 4<=uint32(z){goto ad
}
ae:cO=cL
af:cP=cO-1
if cP!=0{cO=cP
goto af
}
ag:k=l1+4
d7= *_i32(a,uint32(l1))
cQ=z
a5=dW+int32(uint32(ch)>>8)<<2
au=a4
ah:cR= *_i32(a,uint32(a5))
a6=aV+cR
d8= *_i32(a,uint32(a6))
if d8!=d7{ay=au
goto k
}
U=a6+4
cS=k+(P-U)
if uint32(cS)<uint32(l2){goto ai
}
av=l2
aj:cT=av-3
if uint32(k)<uint32(cT){goto ak
}
V=U
B=k
al:if uint32(av-1)<=uint32(B){a7=V
C=B
goto l
}
d9=int32(*_u16(a,uint32(V)))
ea=int32(*_u16(a,uint32(B)))
if d9!=ea{a7=V
C=B
goto l
}
c1=2
a7=V+c1
C=B+c1
l:if uint32(C)<uint32(av){goto am
}
c2=C
an:n=c2-k
m:if P==n+U{goto ao
}
df=n
ap:ax=df+4
if uint32(ax)<=uint32(au){ay=au
goto k
}
*_i32(a,uint32(l3))=c+cf+3-cR
if l1+ax==l2{X=ax
goto a
}
ay=ax
k:dg=cQ-1
if dg!=0{cQ=dg
a5=a5+4
au=ay
goto ah
}
X=ay
a:m.G0=Y+256
return X
u:bc=aB
goto v
w:ac=l0+44
H= *_i32(a,uint32(l0)+28)
if uint32(c-H)<385{goto aq
}
if uint32(H)<=4294967199{goto ar
}
aF=ab
aG=aa
as:o=c-32
bm=8
bn=1
bo=l1+bn
bp=o+f
bq=bo-bp+bn
if uint32(bm)<=uint32(bq){goto at
}
br=bq
au:if uint32(bp)<=uint32(bo){goto av
}
aH=0
aw:if uint32(o+aH)<=uint32(o){af=o
aI=aF
aJ=aG
goto n
}
dw= *_i32(a,uint32(l0)+36)
dx= *_i32(a,uint32(l0)+80)
ae=o
bs=aH
ax:dy= *_i32(a,uint32(ae+f))
*_i32(a,uint32(ac+ae&7<<2))=int32(uint32(dy*-1640531535^dx)>>(uint(24-dw)%32))
bt=1
bu=bs-bt
if bu!=0{ae=ae+bt
bs=bu
goto ax
}
af=o
aI=aF
aJ=aG
n:if uint32(af)<uint32(c){goto ay
}
az: *_i32(a,uint32(l0)+28)=c
bD=ac+c&7<<2
dE= *_i32(a,uint32(bD))
dF= *_i32(a,uint32(c+f)+8)
*_i32(a,uint32(bD))=int32(uint32(base.I32_wrap_i64(dj)^dF*-1640531535)>>(uint(24-aC)%32))
J=dE
goto x
aq:af=H
aI=ab
aJ=aa
goto n
ar:ad=0
aA:bd=H+ad
be=ac+bd&7<<2
bf= *_i32(a,uint32(be))
dr= *_i32(a,uint32(l0)+80)
ds= *_i32(a,uint32(ad+(H+f+8)))
*_i32(a,uint32(be))=int32(uint32(dr^ds*-1640531535)>>(uint(24-aC)%32))
bg=int32(uint32(bf)>>3)&536870880
aD=aa+bg
bh=31
dt=int32(*_u8(a,uint32(aD)))
bi=(dt-1)&bh
if bi!=0{goto aB
}
bj=bh
aC:aE=bj+bi
*_u8(a,uint32(aD))=uint8(aE)
*_u8(a,uint32(aD+aE))=uint8(bf)
bk=2
*_i32(a,uint32(ab+bg<<(uint(bk)%32)+aE<<(uint(bk)%32)))=bd
bl=ad+1
if bl!=96{ad=bl
goto aA
}
du= *_i32(a,uint32(l0)+40)
dv= *_i32(a,uint32(l0)+92)
aF=dv
aG=du
goto as
aB:bj=0
goto aC
at:br=bm
goto au
av:aH=br
goto aw
ay:dz= *_i32(a,uint32(l0)+4)
dA= *_i32(a,uint32(l0)+36)
I=af
aD:bv=ac+I&7<<2
bw= *_i32(a,uint32(bv))
dB= *_i32(a,uint32(l0)+80)
dC= *_i32(a,uint32(I+(dz+8)))
*_i32(a,uint32(bv))=int32(uint32(dB^dC*-1640531535)>>(uint(24-dA)%32))
bx=int32(uint32(bw)>>3)&536870880
aK=aJ+bx
by=31
dD=int32(*_u8(a,uint32(aK)))
bz=(dD-1)&by
if bz!=0{goto aE
}
bA=by
aF:aL=bA+bz
*_u8(a,uint32(aK))=uint8(aL)
*_u8(a,uint32(aL+aK))=uint8(bw)
bB=2
*_i32(a,uint32(aI+bx<<(uint(bB)%32)+aL<<(uint(bB)%32)))=I
bC=I+1
if uint32(bC)<uint32(c){I=bC
goto aD
}
goto az
aE:bA=0
goto aF
y:N=0
al=bF
goto b
z:bS=c-bR
goto A
B:bT=aA
goto C
E:bV= *_i32(a,uint32(bH+bU<<2))
if uint32(bV)<uint32(bT){N=K
al=aj
goto b
}
*_i32(a,uint32(Y+K<<2))=bV
bW=1
ak=K+bW
L=aj-bW
goto F
G:bX=bE<<(uint(Z-aB)%32)
goto H
I:b0=0
goto J
o:if uint32(l2-1)<=uint32(q){r=q
aU=O
goto p
}
dR=int32(*_u16(a,uint32(O)))
dS=int32(*_u16(a,uint32(q)))
if dR!=dS{r=q
aU=O
goto p
}
cc=2
r=q+cc
aU=O+cc
p:if uint32(r)<uint32(l2){goto aG
}
cd=r
aH:s=cd-l1
goto g
L:q=l1
O=aS
goto o
M:am=0
aI:b8=am+(aR+(f+b2))
aT=am+(l1+b2)
if uint32(b4)<=uint32(aT){q=aT
O=b8
goto o
}
b9=am+4
ca= *_i32(a,uint32(b8))
cb= *_i32(a,uint32(aT))
if ca==cb{am=b9
goto aI
}
s=int32(uint32(base.I32_ctz(cb^ca))>>3)+b9
goto g
aG:dT=int32(*_u8(a,uint32(aU)))
dU=int32(*_u8(a,uint32(r)))
cd=r+base.B2i32(dT==dU)
goto aH
N:a4=ao
cI=0
goto aa
O:aX=aW
goto P
R:X=Q
goto a
aJ:l=int32(uint32(base.I32_ctz(cl^cm))>>3)
goto j
S:aq=cj
goto T
U:cl= *_i32(a,uint32(R))
cm= *_i32(a,uint32(j))
if cl!=cm{goto aJ
}
dh=8
t=0
aK:cn=t+(l1+dh)
if uint32(ck)<=uint32(cn){goto aL
}
co=t+4
cp= *_i32(a,uint32(t+(a0+dh)))
cq= *_i32(a,uint32(cn))
if cp==cq{t=co
goto aK
}
l=int32(uint32(base.I32_ctz(cq^cp))>>3)+co
goto j
aL:cr=4
S=R+t+cr
u=j+t+cr
goto V
W:d1=int32(*_u8(a,uint32(a1)))
d2=int32(*_u8(a,uint32(v)))
ct=v+base.B2i32(d1==d2)
goto X
Y:ar=j+l
cu=l2-3
if uint32(cu)<=uint32(ar){goto aM
}
cv= *_i32(a,uint32(i))
cw= *_i32(a,uint32(ar))
if cv!=cw{goto aN
}
cx=4
cy=j+l
w=0
aO:cz=cy+cx+w
if uint32(cu)<=uint32(cz){goto aP
}
cA=w+4
cB= *_i32(a,uint32(w+(i+cx)))
cC= *_i32(a,uint32(cz))
if cB==cC{w=cA
goto aO
}
a3=int32(uint32(base.I32_ctz(cB^cC))>>3)+cA
q:cG=a3+l
goto Z
aN:a3=int32(uint32(base.I32_ctz(cv^cw))>>3)
goto q
c:if uint32(y)<uint32(l2){goto aQ
}
cF=y
aR:a3=cF-ar
goto q
r:if uint32(l2-1)<=uint32(x){a2=T
y=x
goto c
}
d3=int32(*_u16(a,uint32(T)))
d4=int32(*_u16(a,uint32(x)))
if d3!=d4{a2=T
y=x
goto c
}
cE=2
a2=T+cE
y=x+cE
goto c
aM:T=i
x=ar
goto r
aP:cD=4
T=i+w+cD
x=cy+w+cD
goto r
aQ:d5=int32(*_u8(a,uint32(a2)))
d6=int32(*_u8(a,uint32(y)))
cF=y+base.B2i32(d5==d6)
goto aR
ab:z=cJ
goto ac
ad:cM=0
aS:cN=cM+4
if z&252!=cN{cM=cN
goto aS
}
if cL==0{goto ag
}
goto ae
aT:n=int32(uint32(base.I32_ctz(cU^cV))>>3)
goto m
ai:av=cS
goto aj
ak:cU= *_i32(a,uint32(U))
cV= *_i32(a,uint32(k))
if cU!=cV{goto aT
}
di=8
A=0
aU:cW=A+(l1+di)
if uint32(cT)<=uint32(cW){goto aV
}
cX=A+4
cY= *_i32(a,uint32(A+(a6+di)))
cZ= *_i32(a,uint32(cW))
if cY==cZ{A=cX
goto aU
}
n=int32(uint32(base.I32_ctz(cZ^cY))>>3)+cX
goto m
aV:c0=4
V=U+A+c0
B=k+A+c0
goto al
am:eb=int32(*_u8(a,uint32(a7)))
ec=int32(*_u8(a,uint32(C)))
c2=C+base.B2i32(eb==ec)
goto an
ao:aw=k+n
c3=l2-3
if uint32(c3)<=uint32(aw){goto aW
}
c4= *_i32(a,uint32(i))
c5= *_i32(a,uint32(aw))
if c4!=c5{goto aX
}
c6=4
c7=k+n
D=0
aY:c8=c7+c6+D
if uint32(c3)<=uint32(c8){goto aZ
}
c9=D+4
da= *_i32(a,uint32(D+(i+c6)))
db= *_i32(a,uint32(c8))
if da==db{D=c9
goto aY
}
a9=int32(uint32(base.I32_ctz(da^db))>>3)+c9
s:df=a9+n
goto ap
aX:a9=int32(uint32(base.I32_ctz(c4^c5))>>3)
goto s
d:if uint32(F)<uint32(l2){goto a0
}
de=F
a1:a9=de-aw
goto s
t:if uint32(l2-1)<=uint32(E){a8=W
F=E
goto d
}
ed=int32(*_u16(a,uint32(W)))
ee=int32(*_u16(a,uint32(E)))
if ed!=ee{a8=W
F=E
goto d
}
dd=2
a8=W+dd
F=E+dd
goto d
aW:W=i
E=aw
goto t
aZ:dc=4
W=i+D+dc
E=c7+D+dc
goto t
a0:ef=int32(*_u8(a,uint32(a8)))
eg=int32(*_u8(a,uint32(F)))
de=F+base.B2i32(ef==eg)
goto a1
}
func Fn16327(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,ar,as,at,au,av,D,aw,x,ax,ay,az,E,aA,aB,aC int32
var aD,aE,aF,F,aG,aH,aI,aJ,G,aK,aL,aM,aN,aO,H,aP int32
var o,p,q,r,s,aQ,aR,aS,aT,aU,aV,I,J,aW,aX,aY int32
var K,aZ,L,a0,a1,a2,N,a3,O,a4,P,a5,a6,a7,Q,a8 int32
var a9,ba,bb,bc,bd,R,S,T,y,c,be,U,z,g,V,W int32
var X,h,bf,bg,bh,bi,Y,bj,bk,A,Z,B,i,t,bl,bm int32
var bn,u,aa,ab,ac,bo,bp,bq,ad,ae,af,j,br,k,bs,bt int32
var bu,bv,bw,bx,by,bz,bA,bB,bC,bD,v,bE,bF,ag,bG,bH int32
var bI,bJ,bK,bL,bM,bN,bO,bP,bQ,bR,bS,ah,l,bT,bU,bV int32
var ai,bW,aj,bX,bY,bZ,b0,ak,b1,al,b2,b3,b4,b5,b6,b7 int32
var b8,b9,ca,cb,cc,cd,ce,cf,cg,ch,ci,cj,ck,e,cl,cm int32
var cn,am,an,co,w,C,cp,n,ao,cq,cr,ap,aq,f,b,cs int32
var ct,cu,cv,cw,cx,cy,cz,cA,cB,cC,cD,cE,cF,cG,cH,cI int64
var cJ,cK,cL,cM int64
d=0
ar=m.G0
as=m.G4
if ar-as<65536{goto p
}
at=m.G0
m.G0=at-32
switch l1-3{case 0:goto q
case 1:goto r
default:f=d
case 3:goto s
case 11:goto t
case 51:goto u
case 55,56:goto v
case 61:goto w
case 62:goto x
case 75:goto y
case 76:goto z
case 77:goto A
case 78:goto B
case 79:goto C
case 80:goto D
case 85:goto E
case 86:goto F
case 88:goto G
case 89:goto H
case 94:goto I
case 95:goto J
case 98:goto K
case 99:goto L
case 101:goto M
case 102:goto N
case 103:goto O
case 104:goto P
case 112:goto Q
case 113:goto R
case 114:goto S
case 115:goto T
case 124:goto U
case 125:goto V
case 126:goto W
case 134:goto X
case 135:goto Y
case 136:goto Z
}
c:b=f
b:cs=m.G0
m.G0=cs+32
return b
p:base.Wasm_trap_unreachable()
for{}
S:e= *_i32(a,uint32(l0)+216)
if e==0{goto d
}
switch l2-1{case 0:goto aa
case 1:goto ab
default:}
d:aq=0
ac:f=aq
goto c
R:ci= *_i32(a,uint32(l0)+216)
cj=Fn16363(m,ci,l3)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
b=cj
goto b
Q:cf= *_i32(a,uint32(l0)+216)
cg= *_i32(a,uint32(cf))
ch= *_i32(a,uint32(cg)+8)
*_i32(a,uint32(l3))=ch
b=1
goto b
F:if l2!=0{goto ad
}
cd=Fn16361(m,0,l0,l3)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
b=cd
goto b
E:if l2!=0{goto ae
}
b9=Fn16359(m,0,l0,l3)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
b=b9
goto b
D:b5= *_i32(a,uint32(l0)+168)
Fn19522(m,b5)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
*_i32(a,uint32(l0)+168)=0
b=1
goto b
C:al= *_i32(a,uint32(l0)+168)
if l2!=0{goto i
}
if al!=0{goto i
}
b2= *_i32(a,uint32(l0)+216)
b3= *_i32(a,uint32(b2))
b4= *_i32(a,uint32(b3)+8)
*_i32(a,uint32(l3))=b4
b=1
goto b
t:ah= *_i32(a,uint32(l0)+168)
if ah!=0{aj=ah
goto j
}
l=Fn19435(m)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
if l!=0{goto af
}
ag: *_i32(a,uint32(l0)+168)=l
if l!=0{aj=l
goto j
}
Fn17928(m)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
Fn17929(m,9134262,4609,8785614)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
ai=0
Fn17930(m,20,524303,ai,ai)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
b=0
goto b
Y:bR= *_i32(a,uint32(l0)+216)
bS= *_i32(a,uint32(bR+60))
*_i32(a,uint32(l3))=bS
b=1
goto b
X:bP= *_i32(a,uint32(l0)+216)
bQ= *_i32(a,uint32(bP+64))
*_i32(a,uint32(l3))=bQ
b=1
goto b
P:bM= *_i32(a,uint32(l0)+216)
bN=Fn16381(m,bM,l3,1,l2)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
b=bN
goto b
O:bJ= *_i32(a,uint32(l0)+216)
bK=Fn16381(m,bJ,l3,0,l2)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
b=bK
goto b
N:bH=Fn16380(m,0,l0,l2)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
b=bH
goto b
M:v= *_i32(a,uint32(l0)+216)
bE= *_i32(a,uint32(v)+28)
Fn18829(m,bE,9134262,5049)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
*_i64(a,uint32(v)+28)=0
if l2==0{goto ah
}
if l3==0{goto ai
}
if 255<uint32(l2){f=d
goto c
}
ag=Fn18843(m,l3,l2,9134262,5056)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
*_i32(a,uint32(v)+28)=ag
if ag==0{f=d
goto c
}
*_i32(a,uint32(v)+32)=l2
b=1
goto b
L:bB= *_i32(a,uint32(l0)+216)
bC=Fn16629(m,l0,bB,l3,1)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
b=bC
goto b
K:by= *_i32(a,uint32(l0)+216)
bz=Fn16632(m,by,l3,l2,1)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
b=bz
goto b
J:bv= *_i32(a,uint32(l0)+216)
bw=Fn16629(m,l0,bv,l3,0)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
b=bw
goto b
I:bs= *_i32(a,uint32(l0)+216)
bt=Fn16632(m,bs,l3,l2,0)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
b=bt
goto b
Z:R= *_i32(a,uint32(l0)+204)
S= *_i32(a,uint32(l0)+208)
T= *_i32(a,uint32(l0)+976)
y= *_i32(a,uint32(l0)+980)
if y<0{k=d
goto e
}
if T==0{k=d
goto e
}
if l3==0{k=d
goto e
}
c=Fn19438(m,10653)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if c!=0{goto aj
}
ak:if c!=0{goto al
}
am:if c==0{k=d
goto e
}
if y!=0{goto an
}
ao:Fn19455(m,c)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if c==0{goto ap
}
bk= *_i32(a,uint32(c))
A=bk
aq:if A<=0{j=1
goto f
}
Z=0
B=Z
i=Z
ar:t=0
if c==t{u=t
goto g
}
if i<0{u=t
goto g
}
bl= *_i32(a,uint32(c))
if bl<=i{u=t
goto g
}
bm= *_i32(a,uint32(c)+4)
bn= *_i32(a,uint32(bm+i<<2))
u=bn
g:aa= *_i32(a,uint32(u))
ab=int32(*_u16(a,uint32(aa)+16))
if l2==0{goto as
}
at:bo= *_i32(a,uint32(aa))
bp=Fn19448(m,l3,bo)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if 0<bp{ad=ab
goto k
}
j=0
f:if c!=0{goto au
}
av:Fn19451(m,c,10656)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
k=j
e:b=k
goto b
H:bc=Fn16601(m,l0,l0+400,l0+396,l0+408,l0+404,l0+416,l0+412,l3)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
b=bc
goto b
G:ba=Fn16600(m,l0+400,l0+396,l0+408,l0+404,l0+416,l0+412,l3,l2)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
b=ba
goto b
A: *_i32(a,uint32(l0)+572)=l2
b=1
goto b
y: *_i32(a,uint32(l0)+516)=l3
a9= *_i32(a,uint32(l0)+576)
*_i32(a,uint32(l0)+576)=a9|32
b=1
goto b
B: *_i32(a,uint32(l0)+528)=10559
O= *_i32(a,uint32(l0)+568)
if O!=0{goto aw
}
ax:P=Fn18840(m,l3,9134262,4535)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
*_i32(a,uint32(l0)+568)=P
if P!=0{goto ay
}
Fn17928(m)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
Fn17929(m,9134262,4536,8785614)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
Q=0
Fn17930(m,20,786691,Q,Q)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
b=0
goto b
z:aT= *_i32(a,uint32(l0)+576)
*_i32(a,uint32(l0)+576)=aT|32
aU= *_i32(a,uint32(l0)+532)
Fn18829(m,aU,9134262,4518)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
I=0
*_i32(a,uint32(l0)+532)=I
J=1
if l3==I{f=J
goto c
}
aW=Fn37997(m,l3)
a=m.M
if uint32(aW-256)<=4294967040{goto az
}
L=Fn18840(m,l3,9134262,4526)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
*_i32(a,uint32(l0)+532)=L
if L!=0{f=J
goto c
}
Fn17928(m)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
Fn17929(m,9134262,4527,8785614)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
N=0
Fn17930(m,20,786691,N,N)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
b=0
goto b
V:aS= *_i32(a,uint32(l0)+372)
*_i32(a,uint32(l3))=aS
b=1
goto b
W:aR= *_i32(a,uint32(l0)+376)
*_i32(a,uint32(l3))=aR
b=1
goto b
w: *_i32(a,uint32(l0)+376)=l3
b=1
goto b
x: *_i32(a,uint32(l0)+380)=l2
b=1
goto b
U:aQ= *_i32(a,uint32(l0)+380)
b=aQ
goto b
v:if l3==0{goto aA
}
if l2!=80{goto aB
}
o=l0+344
if l1==59{goto aC
}
cD= *_i64(a,uint32(o)+8)
*_i64(a,uint32(l3)+8)=cD
cE= *_i64(a,uint32(o))
*_i64(a,uint32(l3))=cE
r= *_i32(a,uint32(l0)+360)
cF= *_i64(a,uint32(r)+8)
*_i64(a,uint32(l3)+24)=cF
cG= *_i64(a,uint32(r)+16)
*_i64(a,uint32(l3)+32)=cG
cH= *_i64(a,uint32(r)+24)
*_i64(a,uint32(l3)+40)=cH
cI= *_i64(a,uint32(r))
*_i64(a,uint32(l3)+16)=cI
s= *_i32(a,uint32(l0)+360)
cJ= *_i64(a,uint32(s)+40)
*_i64(a,uint32(l3)+56)=cJ
cK= *_i64(a,uint32(s)+48)
*_i64(a,uint32(l3)+64)=cK
cL= *_i64(a,uint32(s)+56)
*_i64(a,uint32(l3)+72)=cL
cM= *_i64(a,uint32(s)+32)
*_i64(a,uint32(l3)+48)=cM
b=1
goto b
u: *_i32(a,uint32(l0)+340)=l3
b=1
goto b
r:if l3==0{goto aD
}
aL=Fn16658(m,l0+400,l0+396,l0+408,l0+404,l0+416,l0+412,l3)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
b=aL
goto b
T:aH= *_i32(a,uint32(l0)+216)
*_i32(a,uint32(aH)+12)=l2
b=1
goto b
s:Fn17928(m)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
Fn17929(m,9134262,4439,8785614)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
F=0
Fn17930(m,20,786689,F,F)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
b=0
goto b
q:if l3==0{goto aE
}
x=Fn16657(m,l3)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if x==0{goto aF
}
aB=Fn16510(m,l0,x)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if aB!=0{goto aG
}
Fn18570(m,x)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
b=0
goto b
aE:Fn17928(m)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
Fn17929(m,9134262,4424,8785614)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
D=0
Fn17930(m,20,786690,D,D)
a=m.M
aw=m.ExcPending
if aw==0{b=0
goto b
}
a:return 0
aF:Fn17928(m)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
Fn17929(m,9134262,4429,8785614)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
E=0
Fn17930(m,20,524293,E,E)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
b=0
goto b
aG:b=1
goto b
aD:Fn17928(m)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
Fn17929(m,9134262,4449,8785614)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
G=0
Fn17930(m,20,786690,G,G)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
b=0
goto b
aA:b=80
goto b
aB:Fn17928(m)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
Fn17929(m,9134262,4471,8785614)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
H=0
Fn17930(m,20,325,H,H)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
b=0
goto b
aC:ct= *_i64(a,uint32(l3)+8)
*_i64(a,uint32(o)+8)=ct
cu= *_i64(a,uint32(l3))
*_i64(a,uint32(o))=cu
p= *_i32(a,uint32(l0)+360)
cv= *_i64(a,uint32(l3)+24)
*_i64(a,uint32(p)+8)=cv
cw= *_i64(a,uint32(l3)+32)
*_i64(a,uint32(p)+16)=cw
cx= *_i64(a,uint32(l3)+40)
*_i64(a,uint32(p)+24)=cx
cy= *_i64(a,uint32(l3)+16)
*_i64(a,uint32(p))=cy
q= *_i32(a,uint32(l0)+360)
cz= *_i64(a,uint32(l3)+56)
*_i64(a,uint32(q)+40)=cz
cA= *_i64(a,uint32(l3)+64)
*_i64(a,uint32(q)+48)=cA
cB= *_i64(a,uint32(l3)+72)
*_i64(a,uint32(q)+56)=cB
cC= *_i64(a,uint32(l3)+48)
*_i64(a,uint32(q)+32)=cC
b=1
goto b
az:Fn17928(m)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
Fn17929(m,9134262,4523,8785614)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
K=0
Fn17930(m,20,357,K,K)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
b=0
goto b
aw:Fn18829(m,O,9134262,4534)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
goto ax
ay:b=1
goto b
aj: *_i32(a,uint32(c)+20)=10654
goto ak
al: *_i32(a,uint32(c)+24)=10655
goto am
an:U=0
z=U
g=T
aH:V= *_i32(a,uint32(g+20))
if V<=S{goto l
}
if S<=U{goto l
}
if 0<V{goto h
}
l:W= *_i32(a,uint32(g+24))
if R<=W{goto m
}
if R<=0{goto m
}
if 0<W{goto h
}
m:X=0
h=Fn18826(m,8,9134275,987)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if h==0{j=X
goto f
}
*_i32(a,uint32(h)+4)=z
*_i32(a,uint32(h))=g
bg=Fn19448(m,c,h)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if 0<bg{goto h
}
Fn18829(m,h,9134275,992)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
j=X
goto f
h:Y=z+1
if y!=Y{z=Y
g=g+40
goto aH
}
goto ao
ap:A= -1
goto aq
aI:j=ae
goto f
k:ae=1
af=i+ae
if A!=af{B=ad
i=af
goto ar
}
goto aI
as:ac=65535
if ab&ac==B&ac{ad=B
goto k
}
goto at
au: *_i32(a,uint32(c)+24)=10655
goto av
ah:b=1
goto b
ai:b=1
goto b
j:bX=Fn19448(m,aj,l3)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
if bX!=0{goto aJ
}
Fn17928(m)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
Fn17929(m,9134262,4614,8785614)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
ak=0
Fn17930(m,20,524303,ak,ak)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
b=0
goto b
af: *_i32(a,uint32(l)+24)=10560
goto ag
aJ:b=1
goto b
i: *_i32(a,uint32(l3))=al
b=1
goto b
ae:b7=Fn16360(m,0,l0,l3)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
b=b7
goto b
ad:cb=Fn16362(m,0,l0,l3)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
b=cb
goto b
n:if uint32(C)<=uint32(w){goto d
}
cp= *_i32(a,uint32(e)+20)
n=cp+w*20
ao=C-w
aK:cq= *_i32(a,uint32(n))
if cq==0{goto o
}
cr= *_i32(a,uint32(n+4))
if cr==0{goto o
}
*_i32(a,uint32(e))=n
aq=1
goto ac
aa:co= *_i32(a,uint32(e)+24)
w=0
C=co
goto n
ab:cl= *_i32(a,uint32(e))
cm= *_i32(a,uint32(e)+20)
cn=base.I32_div_s(cl-cm,int32(20))
am=cn+1
an= *_i32(a,uint32(e)+24)
if uint32(am)<uint32(an){w=am
C=an
goto n
}
goto d
o:ap=ao-1
if ap!=0{n=n+20
ao=ap
goto aK
}
goto d
goto d
}
func Fn16703(m*base.Module,l0 int32)int32{a:=m.M
var R,ba,bb,bc,e,bd,be,bf,S,T,i,z,c,q,bg,bh int32
var bi,U,bj,bk,V,bl,r,bm,bn,bo,j,W,X,bp,bq,br int32
var bs,bt,bu,bv,bw,bx,by,Y,Z,aa,ab,bz,bA,ac,bB,bC int32
var bD,bE,bF,bG,bH,bI,bJ,ad,ae,af,s,bK,bL,ag,bM,bN int32
var ah,ai,bO,aj,ak,al,bP,bQ,A,B,bR,C,bS,am,an,ao int32
var bT,D,bU,bV,bW,t,bX,bY,bZ,b0,ap,b1,b2,b3,b4,aq int32
var b5,b6,ar,b7,as,b8,b9,ca,E,F,cb,G,at,cc,cd,ce int32
var cf,f,k,cg,ch,l,au,av,aw,ci,cj,ck,ax,cl,cm,cn int32
var co,cp,ay,n,u,az,aA,cq,aB,cr,aC,cs,ct,H,I,J int32
var aD,cu,cv,aE,aF,cw,cx,cy,aG,aH,aI,aJ,cz,cA,cB,cC int32
var g,h,cD,cE,cF,cG,aK,cH,cI,cJ,cK,aL,cL,cM,cN,cO int32
var cP,cQ,cR,cS,aM,cT,cU,cV,cW,cX,cY,cZ,c0,c1,aN,c2 int32
var aO,v,K,aP,aQ,c3,c4,c5,c6,L,o,w,aR,aS,c7,aT int32
var c8,aU,c9,da,N,O,P,aV,db,dc,aW,aX,aY,dd,Q,aZ int32
var a0,p,x,de,df,dg,dh,a1,a2,di,dj,dk,a3,dl,a4,dm int32
var dn,do,a5,dp,dq,dr,ds,dt,a6,du,dv,dw,dx,d,y,a7 int32
var dy,dz,dA,a8,dB,b int32
var a9 int64
_,_,_,_,_=cD,cJ,cO,cT,cY
R=0
ba=m.G0
bb=m.G4
if ba-bb<65536{goto u
}
bc=m.G0
e=bc-80
m.G0=e
bd= *_i32(a,uint32(l0)+992)
if bd!=0{goto l
}
be=Fn16701(m,l0)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if be!=0{goto l
}
b= -2
b:m.G0=e+80
return b
u:base.Wasm_trap_unreachable()
for{}
l:S= *_i32(a,uint32(l0)+2680)
T=S-base.B2i32(S!=0)
i=R
z=R
v:c=l0+z
q=c+1020
bg= *_i32(a,uint32(l0)+2440)
if bg==241{goto w
}
x:bi= *_i32(a,uint32(l0)+1000)
U=0
bj= *_i32(a,uint32(l0)+2684)
bk= *_i32(a,uint32(bj)+16)
V=m.T0[bk].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l0,5,bi,U,base.B2i32(i==U),e+76)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
if V<=0{b=V
goto b
}
*_i32(a,uint32(l0)+2440)=241
r= *_i32(a,uint32(l0)+2448)
if r<0{goto y
}
j= *_i32(a,uint32(l0)+2444)
if r==0{goto m
}
if uint32(r)<3{goto m
}
if 4<uint32(r){goto z
}
m:W= *_i32(a,uint32(l0)+2668)
if W!=0{goto A
}
B:Fn17928(m)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
Fn17929(m,9125522,602,8598829)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
Fn16699(m,l0,50,786691)
a=m.M
bt=m.ExcPending
if bt==0{b= -2
goto b
}
a:return 0
f:if t!=0{goto e
}
bX= *_i32(a,uint32(c+1024))
if bX!=20{goto e
}
bY= *_i32(a,uint32(l0)+12)
if bY!=772{goto e
}
bZ= *_i32(a,uint32(l0)+2496)
if bZ==0{goto e
}
b0= *_i32(a,uint32(c+1028))
if b0==1{goto C
}
D:Fn17928(m)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
Fn17929(m,9125522,698,8598829)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
Fn16699(m,l0,10,260)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
b= -2
goto b
E:t=i
goto f
n:ad=c+1028
ae= *_i32(a,uint32(ad))
af= *_i32(a,uint32(q))
if af==2{goto F
}
s=ae
G:if s!=0{goto H
}
ah=af
I: *_i32(a,uint32(l0)+2440)=240
ai=0
*_i32(a,uint32(l0)+2608)=ai
*_i32(a,uint32(l0)+2448)=ai
bO= *_i32(a,uint32(l0)+2444)
aj=2
if ah==aj{goto J
}
ak=5
K:al=bO+ak
*_i32(a,uint32(c+1044))=al
*_i32(a,uint32(c+1040))=al
bP= *_i32(a,uint32(ad))
*_i32(a,uint32(c+1032))=bP
if i==T{goto L
}
bQ= *_i32(a,uint32(c+1024))
if bQ!=23{goto d
}
A= *_i32(a,uint32(l0)+12)
if uint32(A-770)<2{goto o
}
switch A-65277{case 0,2:goto o
case 1:t=i
goto f
default:}
if A!=256{goto d
}
o:B= *_i32(a,uint32(l0)+2476)
if B==0{goto d
}
if B==0{goto M
}
bR= *_i32(a,uint32(B))
C=bR
N:if C==0{goto O
}
bS= *_i32(a,uint32(C)+16)
am=bS
P:if am&8388608==0{goto d
}
an= *_i32(a,uint32(l0)+992)
if an==0{goto d
}
ao= *_i32(a,uint32(l0)+1008)
if uint32(ao)<5{goto d
}
bT= *_i32(a,uint32(l0)+1004)
D=an+bT
bU=int32(*_u8(a,uint32(D)))
if bU!=23{goto d
}
bV=int32(*_u8(a,uint32(D)+4))
bW=int32(*_u8(a,uint32(D)+3))
if uint32(bV|bW<<8+5)<=uint32(ao){i=i+1
z=z+44
goto v
}
d:goto E
w:bh= *_i32(a,uint32(l0)+2448)
if 4<uint32(bh){goto n
}
goto x
y:Fn17928(m)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
Fn17929(m,9125522,592,8598829)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
Fn16699(m,l0,80,786691)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
b= -2
goto b
z:bu=int32(*_u8(a,uint32(j)))
bv=int32(*_u8(a,uint32(j)+4))
bw=int32(*_u8(a,uint32(j)+3))
bx=int32(*_u8(a,uint32(j)+2))
by=int32(*_u8(a,uint32(j)+1))
Y=8
Z=bx|by<<(uint(Y)%32)
*_i32(a,uint32(q))=Z
*_i32(a,uint32(c+1024))=bu
aa=c+1028
*_i32(a,uint32(aa))=bv|bw<<(uint(Y)%32)
ab= *_i32(a,uint32(l0)+2668)
if ab!=0{goto Q
}
R:ac= -2
bB= *_i32(a,uint32(l0)+2684)
bC= *_i32(a,uint32(bB)+24)
bD=m.T0[bC].(func(*base.Module,int32,int32)int32)(m,l0,q)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
if bD==0{b=ac
goto b
}
bF= *_i32(a,uint32(aa))
bG= *_i32(a,uint32(l0)+1000)
if uint32(bF)<=uint32(bG-5){goto n
}
Fn17928(m)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
Fn17929(m,9125522,618,8598829)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
Fn16699(m,l0,22,198)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
b=ac
goto b
A:X=0
bp= *_i32(a,uint32(l0)+2660)
m.T0[W].(func(*base.Module,int32,int32,int32,int32,int32,int32))(m,X,X,256,j,5,bp)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
goto B
Q:bz= *_i32(a,uint32(l0)+2660)
m.T0[ab].(func(*base.Module,int32,int32,int32,int32,int32,int32))(m,0,Z,256,j,5,bz)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
goto R
F:s=ae-3
goto G
H:bK= *_i32(a,uint32(l0)+2684)
bL= *_i32(a,uint32(bK)+16)
ag=m.T0[bL].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l0,s,s,1,0,e+76)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
if ag<=0{b=ag
goto b
}
bN= *_i32(a,uint32(q))
ah=bN
goto I
J:ak=aj
goto K
L:t=T
goto f
M:C=0
goto N
O:am=0
goto P
e:E=0
F= *_i32(a,uint32(l0)+2488)
if F==E{f=E
goto g
}
if F==0{goto S
}
cb= *_i32(a,uint32(F))
G=cb
T:if G==0{f=E
goto g
}
at=Fn18082(m,G)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
if uint32(at-1)<64{f=at
goto g
}
Fn17928(m)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
Fn17929(m,9125522,727,8598829)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
Fn16699(m,l0,80,524294)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
b= -2
goto b
U:aq= *_i32(a,uint32(l0)+2668)
if aq!=0{goto V
}
W: *_i32(a,uint32(c+1024))=22
ar=1
b7= *_i32(a,uint32(l0)+2468)
as=b7+ar
*_i32(a,uint32(l0)+2468)=as
if 33<=uint32(as){goto X
}
*_i32(a,uint32(l0)+2436)=0
*_i64(a,uint32(l0)+2428)=0
b=ar
goto b
C:ap= *_i32(a,uint32(c+1040))
b1=int32(*_u8(a,uint32(ap)))
if b1==1{goto U
}
goto D
V:b5= *_i32(a,uint32(l0)+2660)
m.T0[aq].(func(*base.Module,int32,int32,int32,int32,int32,int32))(m,0,772,20,ap,1,b5)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
goto W
X:Fn17928(m)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
Fn17929(m,9125522,711,8598829)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
Fn16699(m,l0,10,262)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
b= -2
goto b
g:k=i+1
cg= *_i32(a,uint32(l0)+2584)
if cg==0{goto p
}
ch= *_i32(a,uint32(l0)+2488)
if ch==0{goto p
}
l=l0+1040
au=k
Y:av=l-12
aw= *_i32(a,uint32(av))
if uint32(aw)<uint32(f){goto Z
}
ax=aw-f
*_i32(a,uint32(av))=ax
cl= *_i32(a,uint32(l))
cm= *_i32(a,uint32(l0)+2684)
cn= *_i32(a,uint32(cm)+8)
co=m.T0[cn].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l-20,e,0)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
if co!=0{goto aa
}
ab:Fn17928(m)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
Fn17929(m,9125522,753,8598829)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
Fn16699(m,l0,20,281)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
b= -2
goto b
S:G=0
goto T
h:cD=Fn17932(m)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
cF= *_i32(a,uint32(l0)+2684)
cG= *_i32(a,uint32(cF)+4)
aK=m.T0[cG].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l0,l0+1020,k,0,h,g)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
if aK==0{goto ac
}
cY=Fn17935(m)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
c0= *_i32(a,uint32(l0)+2476)
if c0==0{goto i
}
c1= *_i32(a,uint32(l0)+2584)
if c1!=0{goto i
}
aN= *_i32(a,uint32(l0)+2488)
if aN==0{goto ad
}
c2= *_i32(a,uint32(aN))
aO=c2
ae:if aO==0{goto i
}
v=l0+1028
K=h
aP=aK
aQ=k
af:c3= *_i32(a,uint32(l0)+2684)
c4= *_i32(a,uint32(c3)+8)
c5=m.T0[c4].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,v-8,e,0)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
if h==0{goto j
}
if c5==0{goto j
}
L= *_i32(a,uint32(K))
if L==0{goto j
}
o=0
if g==o{goto ag
}
if g!=1{goto ah
}
P=o
aV=o
ai:db=int32(*_u8(a,uint32(e+P)))
dc=int32(*_u8(a,uint32(L+P)))
aW=aV|(db^dc)
aj:aX=aW
ak:if aX==0{aY=aP
goto al
}
j:aY=0
al:dd= *_i32(a,uint32(v))
if uint32(dd)<=uint32(g+17408){goto am
}
Q=0
an:aZ=aQ-1
if aZ!=0{v=v+44
K=K+8
aP=Q
aQ=aZ
goto af
}
if Q==0{goto ao
}
i:a0=k
p=l0+1036
ap:x= -2
de= *_i32(a,uint32(l0)+2684)
df= *_i32(a,uint32(de)+28)
dg=m.T0[df].(func(*base.Module,int32,int32)int32)(m,l0,p-16)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
if dg==0{d=x
goto c
}
a1= *_i32(a,uint32(p-8))
a2= *_i32(a,uint32(l0)+2500)
if a2==16384{goto q
}
if uint32(a1)<=uint32(a2){goto q
}
Fn17928(m)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
Fn17929(m,9125522,892,8598829)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
Fn16699(m,l0,22,146)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
d=x
c:if h==0{b=d
goto b
}
y=h
a7=k
aq:dy= *_i32(a,uint32(y+4))
if dy!=0{goto ar
}
r:a8=a7-1
if a8!=0{y=y+8
a7=a8
goto aq
}
Fn18829(m,h,9125522,936)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
b=d
goto b
p:if f==0{goto as
}
aJ=Fn18721(m,k,8,9125522,765)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
if aJ!=0{g=f
h=aJ
goto h
}
Fn17928(m)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
Fn17929(m,9125522,767,8598829)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
Fn16699(m,l0,80,524303)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
b= -2
goto b
at:aH=0
g=aH
h=aH
goto h
Z:Fn17928(m)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
Fn17929(m,9125522,745,8598829)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
Fn16699(m,l0,50,160)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
b= -2
goto b
au:aG=au-1
if aG!=0{l=l+44
au=aG
goto Y
}
goto at
aa:ay=ax+cl
n=0
if f==n{goto av
}
if f!=1{goto aw
}
J=n
aD=n
ax:cu=int32(*_u8(a,uint32(e+J)))
cv=int32(*_u8(a,uint32(ay+J)))
aE=aD|(cu^cv)
ay:aF=aE
az:if aF==0{goto au
}
goto ab
av:aF=0
goto az
aw:u=n
az=n
aA:aA=e+u
cq=int32(*_u8(a,uint32(aA)))
aB=ay+u
cr=int32(*_u8(a,uint32(aB)))
aC=1
cs=int32(*_u8(a,uint32(aA+aC)))
ct=int32(*_u8(a,uint32(aB+aC)))
H=az|(cq^cr)|(cs^ct)
I=u+2
if f&-2!=I{u=I
az=H
goto aA
}
if f&1==0{aE=H
goto ay
}
J=I
aD=H
goto ax
as:aI=0
g=aI
h=aI
goto h
ao:a6= -2
du= *_i32(a,uint32(l0)+2460)
if du!= -1{d=a6
goto c
}
Fn17928(m)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
Fn17929(m,9125522,868,8598829)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
Fn16699(m,l0,20,281)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
d=a6
goto c
s:d=1
goto c
ac:cI= *_i32(a,uint32(l0)+2460)
if cI!= -1{goto aB
}
if t!=0{goto k
}
aL= *_i32(a,uint32(l0)+2664)
if aL==0{goto k
}
cL= *_i32(a,uint32(l0)+2660)
cM=m.T0[aL].(func(*base.Module,int32)int32)(m,cL)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
if cM==0{goto k
}
cO=Fn17933(m)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
cQ= *_i32(a,uint32(l0)+1028)
cR=Fn16704(m,l0,cQ,104)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
if cR==0{goto aC
}
a9=0
*_i64(a,uint32(l0)+2452)=a9
aM=0
*_i32(a,uint32(l0)+2436)=aM
*_i64(a,uint32(l0)+2428)=a9
*_i32(a,uint32(l0)+1028)=aM
goto s
aB:cJ=Fn17935(m)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
d= -2
goto c
k:cT=Fn17935(m)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
Fn17928(m)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
Fn17929(m,9125522,820,8598829)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
Fn16699(m,l0,20,281)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
d= -2
goto c
aC:d= -2
goto c
ad:aO=0
goto ae
ag:aX=0
goto ak
ah:w=o
aR=o
aD:aS=e+w
c7=int32(*_u8(a,uint32(aS)))
aT=L+w
c8=int32(*_u8(a,uint32(aT)))
aU=1
c9=int32(*_u8(a,uint32(aS+aU)))
da=int32(*_u8(a,uint32(aT+aU)))
N=aR|(c7^c8)|(c9^da)
O=w+2
if g&-2!=O{w=O
aR=N
goto aD
}
if g&1==0{aW=N
goto aj
}
P=O
aV=N
goto ai
am:Q=aY
goto an
aE:dp= *_i32(a,uint32(l0)+24)
if dp!=1{goto t
}
dq= *_i32(a,uint32(l0)+1024)
if dq!=23{goto t
}
dr= *_i32(a,uint32(l0)+1028)
ds=Fn16704(m,l0,dr,0)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
if ds==0{d=x
goto c
}
t: *_i64(a,uint32(l0)+2432)=0
*_i32(a,uint32(l0)+2428)=k
goto s
q:a3=0
*_i32(a,uint32(p))=a3
if a1==a3{goto aF
}
*_i32(a,uint32(l0)+2468)=0
aG:a5=a0-1
if a5!=0{a0=a5
p=p+44
goto ap
}
goto aE
aF:dl= *_i32(a,uint32(l0)+2468)
a4=dl+1
*_i32(a,uint32(l0)+2468)=a4
if uint32(a4)<33{goto aG
}
Fn17928(m)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
Fn17929(m,9125522,909,8598829)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
Fn16699(m,l0,10,298)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
d=x
goto c
ar:dz= *_i32(a,uint32(y))
Fn18829(m,dz,9125522,934)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
goto r
goto r
}
func Fn17294(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var bD,bE,ab,bF,bG,bH,bI,b,ac,c,ad,bJ,bK,bL,bM,bN int64
var bO,ae,af,ag,bP,bQ,bR,bS,bT,bU,bV,bW,ah,ai,aj,ak int64
var bX,bY,bZ,b0,b1,b2,b3,b4,b5,b6,al,am,an,ao,ap,b7 int64
var b8,b9,ca,cb,cc,cd,ce,cf,cg,ch,ci,aq,ar,as,at,au int64
var av,cj,ck,cl,cm,cn,co,cp,cq,cr,cs,ct,cu,cv,cw,aw int64
var ax,ay,az,aA,aB,aC,cx,cy,cz,cA,cB,cC,cD,cE,cF,cG int64
var cH,cI,cJ,cK,cL,cM,aD,aE,aF,aG,aH,aI,aJ,aK,cN,cO int64
var cP,cQ,cR,cS,cT,cU,cV,cW,cX,cY,cZ,c0,aL,aM,aN,aO int64
var aP,aQ,aR,c1,c2,c3,c4,c5,c6,c7,c8,c9,da,db,dc,aS int64
var aT,aU,aV,aW,aX,dd,de,df,dg,dh,di,dj,dk,dl,dm,aY int64
var aZ,a0,a1,a2,dn,do,dp,dq,dr,ds,dt,du,a3,a4,a5,a6 int64
var dv,dw,dx,dy,dz,dA,a7,a8,a9,dB,dC,dD,dE,ba,bb,dF int64
var dG,bc int64
var bd,be,bf,d,e,bg,bh,f,g,h,bi,bj,i,j,k,l int32
var bk,bl,n,o,p,q,r,bm,bn,s,t,u,v,w,x,bo int32
var bp,y,z,A,B,C,D,E,bq,br,F,G,H,I,J,K int32
var bs,bt,L,N,O,P,Q,bu,bv,R,S,T,U,bw,bx,V int32
var W,X,by,bz,Y,Z,bA,bB,aa,bC int32
bD=int64(*_u32(a,uint32(l2)))
bE=int64(*_u32(a,uint32(l1)))
ab=bD*bE
*_u32(a,uint32(l0))=uint32(ab)
bF=int64(*_u32(a,uint32(l2)))
bG=int64(*_u32(a,uint32(l1)+4))
bH=int64(*_u32(a,uint32(l2)+4))
bI=int64(*_u32(a,uint32(l1)))
b=32
ac=bH*bI+int64(uint64(ab)>>(uint(b)%64))
c=4294967295
ad=bF*bG+ac&c
*_u32(a,uint32(l0)+4)=uint32(ad)
bJ=int64(*_u32(a,uint32(l2)+8))
bK=int64(*_u32(a,uint32(l1)))
bL=int64(*_u32(a,uint32(l2)+4))
bM=int64(*_u32(a,uint32(l1)+4))
bd=base.I32_wrap_i64(int64(uint64(ad)>>(uint(b)%64)))
be=bd+base.I32_wrap_i64(int64(uint64(ac)>>(uint(b)%64)))
bN=int64(*_u32(a,uint32(l2)))
bO=int64(*_u32(a,uint32(l1)+8))
ae=base.I64_extend_i32_u(be)+bN*bO
af=bL*bM+ae&c
ag=bJ*bK+af&c
*_u32(a,uint32(l0)+8)=uint32(ag)
bP=int64(*_u32(a,uint32(l2)))
bQ=int64(*_u32(a,uint32(l1)+12))
bR=int64(*_u32(a,uint32(l2)+4))
bS=int64(*_u32(a,uint32(l1)+8))
bT=int64(*_u32(a,uint32(l2)+8))
bU=int64(*_u32(a,uint32(l1)+4))
bf=base.I32_wrap_i64(int64(uint64(ae)>>(uint(b)%64)))
d=bf+base.B2i32(uint32(be)<uint32(bd))
e=d+base.I32_wrap_i64(int64(uint64(af)>>(uint(b)%64)))
bg=e+base.I32_wrap_i64(int64(uint64(ag)>>(uint(b)%64)))
bV=int64(*_u32(a,uint32(l2)+12))
bW=int64(*_u32(a,uint32(l1)))
ah=base.I64_extend_i32_u(bg)+bV*bW
ai=bT*bU+ah&c
aj=bR*bS+ai&c
ak=bP*bQ+aj&c
*_u32(a,uint32(l0)+12)=uint32(ak)
bX=int64(*_u32(a,uint32(l2)+16))
bY=int64(*_u32(a,uint32(l1)))
bZ=int64(*_u32(a,uint32(l2)+12))
b0=int64(*_u32(a,uint32(l1)+4))
b1=int64(*_u32(a,uint32(l2)+8))
b2=int64(*_u32(a,uint32(l1)+8))
b3=int64(*_u32(a,uint32(l2)+4))
b4=int64(*_u32(a,uint32(l1)+12))
bh=base.B2i32(uint32(d)<uint32(bf))+base.B2i32(uint32(e)<uint32(d))+base.B2i32(uint32(bg)<uint32(e))
f=bh+base.I32_wrap_i64(int64(uint64(ah)>>(uint(b)%64)))
g=f+base.I32_wrap_i64(int64(uint64(ai)>>(uint(b)%64)))
h=g+base.I32_wrap_i64(int64(uint64(aj)>>(uint(b)%64)))
bi=h+base.I32_wrap_i64(int64(uint64(ak)>>(uint(b)%64)))
b5=int64(*_u32(a,uint32(l2)))
b6=int64(*_u32(a,uint32(l1)+16))
al=base.I64_extend_i32_u(bi)+b5*b6
am=b3*b4+al&c
an=b1*b2+am&c
ao=bZ*b0+an&c
ap=bX*bY+ao&c
*_u32(a,uint32(l0)+16)=uint32(ap)
b7=int64(*_u32(a,uint32(l2)))
b8=int64(*_u32(a,uint32(l1)+20))
b9=int64(*_u32(a,uint32(l2)+4))
ca=int64(*_u32(a,uint32(l1)+16))
cb=int64(*_u32(a,uint32(l2)+8))
cc=int64(*_u32(a,uint32(l1)+12))
cd=int64(*_u32(a,uint32(l2)+12))
ce=int64(*_u32(a,uint32(l1)+8))
cf=int64(*_u32(a,uint32(l2)+16))
cg=int64(*_u32(a,uint32(l1)+4))
bj=base.B2i32(uint32(f)<uint32(bh))+base.B2i32(uint32(g)<uint32(f))+base.B2i32(uint32(h)<uint32(g))+base.B2i32(uint32(bi)<uint32(h))
i=bj+base.I32_wrap_i64(int64(uint64(al)>>(uint(b)%64)))
j=i+base.I32_wrap_i64(int64(uint64(am)>>(uint(b)%64)))
k=j+base.I32_wrap_i64(int64(uint64(an)>>(uint(b)%64)))
l=k+base.I32_wrap_i64(int64(uint64(ao)>>(uint(b)%64)))
bk=l+base.I32_wrap_i64(int64(uint64(ap)>>(uint(b)%64)))
ch=int64(*_u32(a,uint32(l2)+20))
ci=int64(*_u32(a,uint32(l1)))
aq=base.I64_extend_i32_u(bk)+ch*ci
ar=cf*cg+aq&c
as=cd*ce+ar&c
at=cb*cc+as&c
au=b9*ca+at&c
av=b7*b8+au&c
*_u32(a,uint32(l0)+20)=uint32(av)
cj=int64(*_u32(a,uint32(l2)+24))
ck=int64(*_u32(a,uint32(l1)))
cl=int64(*_u32(a,uint32(l2)+20))
cm=int64(*_u32(a,uint32(l1)+4))
cn=int64(*_u32(a,uint32(l2)+16))
co=int64(*_u32(a,uint32(l1)+8))
cp=int64(*_u32(a,uint32(l2)+12))
cq=int64(*_u32(a,uint32(l1)+12))
cr=int64(*_u32(a,uint32(l2)+8))
cs=int64(*_u32(a,uint32(l1)+16))
ct=int64(*_u32(a,uint32(l2)+4))
cu=int64(*_u32(a,uint32(l1)+20))
bl=base.B2i32(uint32(i)<uint32(bj))+base.B2i32(uint32(j)<uint32(i))+base.B2i32(uint32(k)<uint32(j))+base.B2i32(uint32(l)<uint32(k))+base.B2i32(uint32(bk)<uint32(l))
n=bl+base.I32_wrap_i64(int64(uint64(aq)>>(uint(b)%64)))
o=n+base.I32_wrap_i64(int64(uint64(ar)>>(uint(b)%64)))
p=o+base.I32_wrap_i64(int64(uint64(as)>>(uint(b)%64)))
q=p+base.I32_wrap_i64(int64(uint64(at)>>(uint(b)%64)))
r=q+base.I32_wrap_i64(int64(uint64(au)>>(uint(b)%64)))
bm=r+base.I32_wrap_i64(int64(uint64(av)>>(uint(b)%64)))
cv=int64(*_u32(a,uint32(l2)))
cw=int64(*_u32(a,uint32(l1)+24))
aw=base.I64_extend_i32_u(bm)+cv*cw
ax=ct*cu+aw&c
ay=cr*cs+ax&c
az=cp*cq+ay&c
aA=cn*co+az&c
aB=cl*cm+aA&c
aC=cj*ck+aB&c
*_u32(a,uint32(l0)+24)=uint32(aC)
cx=int64(*_u32(a,uint32(l2)))
cy=int64(*_u32(a,uint32(l1)+28))
cz=int64(*_u32(a,uint32(l2)+4))
cA=int64(*_u32(a,uint32(l1)+24))
cB=int64(*_u32(a,uint32(l2)+8))
cC=int64(*_u32(a,uint32(l1)+20))
cD=int64(*_u32(a,uint32(l2)+12))
cE=int64(*_u32(a,uint32(l1)+16))
cF=int64(*_u32(a,uint32(l2)+16))
cG=int64(*_u32(a,uint32(l1)+12))
cH=int64(*_u32(a,uint32(l2)+20))
cI=int64(*_u32(a,uint32(l1)+8))
cJ=int64(*_u32(a,uint32(l2)+24))
cK=int64(*_u32(a,uint32(l1)+4))
bn=base.B2i32(uint32(n)<uint32(bl))+base.B2i32(uint32(o)<uint32(n))+base.B2i32(uint32(p)<uint32(o))+base.B2i32(uint32(q)<uint32(p))+base.B2i32(uint32(r)<uint32(q))+base.B2i32(uint32(bm)<uint32(r))
s=bn+base.I32_wrap_i64(int64(uint64(aw)>>(uint(b)%64)))
t=s+base.I32_wrap_i64(int64(uint64(ax)>>(uint(b)%64)))
u=t+base.I32_wrap_i64(int64(uint64(ay)>>(uint(b)%64)))
v=u+base.I32_wrap_i64(int64(uint64(az)>>(uint(b)%64)))
w=v+base.I32_wrap_i64(int64(uint64(aA)>>(uint(b)%64)))
x=w+base.I32_wrap_i64(int64(uint64(aB)>>(uint(b)%64)))
bo=x+base.I32_wrap_i64(int64(uint64(aC)>>(uint(b)%64)))
cL=int64(*_u32(a,uint32(l2)+28))
cM=int64(*_u32(a,uint32(l1)))
aD=base.I64_extend_i32_u(bo)+cL*cM
aE=cJ*cK+aD&c
aF=cH*cI+aE&c
aG=cF*cG+aF&c
aH=cD*cE+aG&c
aI=cB*cC+aH&c
aJ=cz*cA+aI&c
aK=cx*cy+aJ&c
*_u32(a,uint32(l0)+28)=uint32(aK)
cN=int64(*_u32(a,uint32(l2)+28))
cO=int64(*_u32(a,uint32(l1)+4))
cP=int64(*_u32(a,uint32(l2)+24))
cQ=int64(*_u32(a,uint32(l1)+8))
cR=int64(*_u32(a,uint32(l2)+20))
cS=int64(*_u32(a,uint32(l1)+12))
cT=int64(*_u32(a,uint32(l2)+16))
cU=int64(*_u32(a,uint32(l1)+16))
cV=int64(*_u32(a,uint32(l2)+12))
cW=int64(*_u32(a,uint32(l1)+20))
cX=int64(*_u32(a,uint32(l2)+8))
cY=int64(*_u32(a,uint32(l1)+24))
bp=base.B2i32(uint32(s)<uint32(bn))+base.B2i32(uint32(t)<uint32(s))+base.B2i32(uint32(u)<uint32(t))+base.B2i32(uint32(v)<uint32(u))+base.B2i32(uint32(w)<uint32(v))+base.B2i32(uint32(x)<uint32(w))+base.B2i32(uint32(bo)<uint32(x))
y=bp+base.I32_wrap_i64(int64(uint64(aD)>>(uint(b)%64)))
z=y+base.I32_wrap_i64(int64(uint64(aE)>>(uint(b)%64)))
A=z+base.I32_wrap_i64(int64(uint64(aF)>>(uint(b)%64)))
B=A+base.I32_wrap_i64(int64(uint64(aG)>>(uint(b)%64)))
C=B+base.I32_wrap_i64(int64(uint64(aH)>>(uint(b)%64)))
D=C+base.I32_wrap_i64(int64(uint64(aI)>>(uint(b)%64)))
E=D+base.I32_wrap_i64(int64(uint64(aJ)>>(uint(b)%64)))
bq=E+base.I32_wrap_i64(int64(uint64(aK)>>(uint(b)%64)))
cZ=int64(*_u32(a,uint32(l2)+4))
c0=int64(*_u32(a,uint32(l1)+28))
aL=base.I64_extend_i32_u(bq)+cZ*c0
aM=cX*cY+aL&c
aN=cV*cW+aM&c
aO=cT*cU+aN&c
aP=cR*cS+aO&c
aQ=cP*cQ+aP&c
aR=cN*cO+aQ&c
*_u32(a,uint32(l0)+32)=uint32(aR)
c1=int64(*_u32(a,uint32(l2)+8))
c2=int64(*_u32(a,uint32(l1)+28))
c3=int64(*_u32(a,uint32(l2)+12))
c4=int64(*_u32(a,uint32(l1)+24))
c5=int64(*_u32(a,uint32(l2)+16))
c6=int64(*_u32(a,uint32(l1)+20))
c7=int64(*_u32(a,uint32(l2)+20))
c8=int64(*_u32(a,uint32(l1)+16))
c9=int64(*_u32(a,uint32(l2)+24))
da=int64(*_u32(a,uint32(l1)+12))
br=base.B2i32(uint32(y)<uint32(bp))+base.B2i32(uint32(z)<uint32(y))+base.B2i32(uint32(A)<uint32(z))+base.B2i32(uint32(B)<uint32(A))+base.B2i32(uint32(C)<uint32(B))+base.B2i32(uint32(D)<uint32(C))+base.B2i32(uint32(E)<uint32(D))+base.B2i32(uint32(bq)<uint32(E))
F=br+base.I32_wrap_i64(int64(uint64(aL)>>(uint(b)%64)))
G=F+base.I32_wrap_i64(int64(uint64(aM)>>(uint(b)%64)))
H=G+base.I32_wrap_i64(int64(uint64(aN)>>(uint(b)%64)))
I=H+base.I32_wrap_i64(int64(uint64(aO)>>(uint(b)%64)))
J=I+base.I32_wrap_i64(int64(uint64(aP)>>(uint(b)%64)))
K=J+base.I32_wrap_i64(int64(uint64(aQ)>>(uint(b)%64)))
bs=K+base.I32_wrap_i64(int64(uint64(aR)>>(uint(b)%64)))
db=int64(*_u32(a,uint32(l2)+28))
dc=int64(*_u32(a,uint32(l1)+8))
aS=base.I64_extend_i32_u(bs)+db*dc
aT=c9*da+aS&c
aU=c7*c8+aT&c
aV=c5*c6+aU&c
aW=c3*c4+aV&c
aX=c1*c2+aW&c
*_u32(a,uint32(l0)+36)=uint32(aX)
dd=int64(*_u32(a,uint32(l2)+28))
de=int64(*_u32(a,uint32(l1)+12))
df=int64(*_u32(a,uint32(l2)+24))
dg=int64(*_u32(a,uint32(l1)+16))
dh=int64(*_u32(a,uint32(l2)+20))
di=int64(*_u32(a,uint32(l1)+20))
dj=int64(*_u32(a,uint32(l2)+16))
dk=int64(*_u32(a,uint32(l1)+24))
bt=base.B2i32(uint32(F)<uint32(br))+base.B2i32(uint32(G)<uint32(F))+base.B2i32(uint32(H)<uint32(G))+base.B2i32(uint32(I)<uint32(H))+base.B2i32(uint32(J)<uint32(I))+base.B2i32(uint32(K)<uint32(J))+base.B2i32(uint32(bs)<uint32(K))
L=bt+base.I32_wrap_i64(int64(uint64(aS)>>(uint(b)%64)))
N=L+base.I32_wrap_i64(int64(uint64(aT)>>(uint(b)%64)))
O=N+base.I32_wrap_i64(int64(uint64(aU)>>(uint(b)%64)))
P=O+base.I32_wrap_i64(int64(uint64(aV)>>(uint(b)%64)))
Q=P+base.I32_wrap_i64(int64(uint64(aW)>>(uint(b)%64)))
bu=Q+base.I32_wrap_i64(int64(uint64(aX)>>(uint(b)%64)))
dl=int64(*_u32(a,uint32(l2)+12))
dm=int64(*_u32(a,uint32(l1)+28))
aY=base.I64_extend_i32_u(bu)+dl*dm
aZ=dj*dk+aY&c
a0=dh*di+aZ&c
a1=df*dg+a0&c
a2=dd*de+a1&c
*_u32(a,uint32(l0)+40)=uint32(a2)
dn=int64(*_u32(a,uint32(l2)+16))
do=int64(*_u32(a,uint32(l1)+28))
dp=int64(*_u32(a,uint32(l2)+20))
dq=int64(*_u32(a,uint32(l1)+24))
dr=int64(*_u32(a,uint32(l2)+24))
ds=int64(*_u32(a,uint32(l1)+20))
bv=base.B2i32(uint32(L)<uint32(bt))+base.B2i32(uint32(N)<uint32(L))+base.B2i32(uint32(O)<uint32(N))+base.B2i32(uint32(P)<uint32(O))+base.B2i32(uint32(Q)<uint32(P))+base.B2i32(uint32(bu)<uint32(Q))
R=bv+base.I32_wrap_i64(int64(uint64(aY)>>(uint(b)%64)))
S=R+base.I32_wrap_i64(int64(uint64(aZ)>>(uint(b)%64)))
T=S+base.I32_wrap_i64(int64(uint64(a0)>>(uint(b)%64)))
U=T+base.I32_wrap_i64(int64(uint64(a1)>>(uint(b)%64)))
bw=U+base.I32_wrap_i64(int64(uint64(a2)>>(uint(b)%64)))
dt=int64(*_u32(a,uint32(l2)+28))
du=int64(*_u32(a,uint32(l1)+16))
a3=base.I64_extend_i32_u(bw)+dt*du
a4=dr*ds+a3&c
a5=dp*dq+a4&c
a6=dn*do+a5&c
*_u32(a,uint32(l0)+44)=uint32(a6)
dv=int64(*_u32(a,uint32(l2)+28))
dw=int64(*_u32(a,uint32(l1)+20))
dx=int64(*_u32(a,uint32(l2)+24))
dy=int64(*_u32(a,uint32(l1)+24))
bx=base.B2i32(uint32(R)<uint32(bv))+base.B2i32(uint32(S)<uint32(R))+base.B2i32(uint32(T)<uint32(S))+base.B2i32(uint32(U)<uint32(T))+base.B2i32(uint32(bw)<uint32(U))
V=bx+base.I32_wrap_i64(int64(uint64(a3)>>(uint(b)%64)))
W=V+base.I32_wrap_i64(int64(uint64(a4)>>(uint(b)%64)))
X=W+base.I32_wrap_i64(int64(uint64(a5)>>(uint(b)%64)))
by=X+base.I32_wrap_i64(int64(uint64(a6)>>(uint(b)%64)))
dz=int64(*_u32(a,uint32(l2)+20))
dA=int64(*_u32(a,uint32(l1)+28))
a7=base.I64_extend_i32_u(by)+dz*dA
a8=dx*dy+a7&c
a9=dv*dw+a8&c
*_u32(a,uint32(l0)+48)=uint32(a9)
dB=int64(*_u32(a,uint32(l2)+24))
dC=int64(*_u32(a,uint32(l1)+28))
bz=base.B2i32(uint32(V)<uint32(bx))+base.B2i32(uint32(W)<uint32(V))+base.B2i32(uint32(X)<uint32(W))+base.B2i32(uint32(by)<uint32(X))
Y=bz+base.I32_wrap_i64(int64(uint64(a7)>>(uint(b)%64)))
Z=Y+base.I32_wrap_i64(int64(uint64(a8)>>(uint(b)%64)))
bA=Z+base.I32_wrap_i64(int64(uint64(a9)>>(uint(b)%64)))
dD=int64(*_u32(a,uint32(l2)+28))
dE=int64(*_u32(a,uint32(l1)+24))
ba=base.I64_extend_i32_u(bA)+dD*dE
bb=dB*dC+ba&c
*_u32(a,uint32(l0)+52)=uint32(bb)
dF=int64(*_u32(a,uint32(l2)+28))
dG=int64(*_u32(a,uint32(l1)+28))
bB=base.B2i32(uint32(Y)<uint32(bz))+base.B2i32(uint32(Z)<uint32(Y))+base.B2i32(uint32(bA)<uint32(Z))
aa=bB+base.I32_wrap_i64(int64(uint64(ba)>>(uint(b)%64)))
bC=aa+base.I32_wrap_i64(int64(uint64(bb)>>(uint(b)%64)))
bc=dF*dG+base.I64_extend_i32_u(bC)
*_u32(a,uint32(l0)+56)=uint32(bc)
*_i32(a,uint32(l0)+60)=base.I32_wrap_i64(int64(uint64(bc)>>(uint(b)%64)))+(base.B2i32(uint32(aa)<uint32(bB))+base.B2i32(uint32(bC)<uint32(aa)))
return
}
func Fn17788(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,du,b,bf,L,bg,dv,bh,bi,r,bj,dw,dx,dy,dz,N int32
var e,bk,dA,dB,dC,dD,dE,dF,dG,dH,dI,dJ,dK,dL,dM,dN int32
var dO,f,dP,O,w,dQ,x,P,dR,Q,dS,bl,bm,dT,bn,bo int32
var dU,bp,y,dV,dW,bq,dX,l,dY,dZ,d0,br,R,bs,d1,bt int32
var bu,S,d2,d3,d4,c,d5,d6,d7,T,d8,d9,ea,eb,ec,ed int32
var ee,ef,bv,eg,eh,ei,bw,ej,bx,U,by,ek,bz,bA,s,el int32
var em,en,bB,eo,ep,z,V,eq,W,er,bC,bD,es,bE,bF,et int32
var A,X,eu,Y,ev,bG,bH,ew,bI,ex,ey,Z,ez,bJ,aa,bK int32
var eA,bL,bM,bN,eB,eC,eD,eE,ab,eF,bO,ac,bP,eG,bQ,bR int32
var bS,eH,eI,eJ,eK,ad,eL,bT,ae,bU,eM,bV,bW,bX,eN,eO int32
var eP,eQ,af,eR,bY,eS,eT,eU,eV,eW,ag,eX,t,ah,ai,aj int32
var eY,bZ,eZ,ak,B,b0,b1,b2,al,b3,b4,am,an,b5,b6,ao int32
var ap,b7,aq,ar,b8,as,at,b9,ca,cb,cc,cd,ce,cf,cg,e0 int32
var au,ch,ci,av,cj,aw,ax,ck,ay,az,cl,aA,aB,cm,cn,C int32
var e1,e2,aC,e3,e4,e5,D,e6,co,e7,e8,e9,cp,fa,fb,fc int32
var fd,cq,fe,ff,fg,aD,fh,d,cr,cs,aE,ct,fi,cu,cv,u int32
var fj,fk,fl,cw,fm,fn,fo,fp,fq,cx,aF,cy,fr,cz,cA,o int32
var fs,ft,fu,fv,cB,fw,cC,p,fx,fy,fz,fA,fB,E,F,cD int32
var aG,cE,fC,cF,cG,cH,fD,fE,fF,fG,fH,fI,v,aH,aI,aJ int32
var fJ,cI,fK,aK,G,cJ,cK,cL,aL,cM,cN,aM,aN,cO,cP,aO int32
var aP,cQ,aQ,aR,cR,aS,aT,cS,cT,cU,cV,cW,cX,cY,cZ,fL int32
var aU,c0,c1,aV,c2,aW,aX,c3,aY,aZ,c4,a0,a1,c5,c6,a2 int32
var c7,a3,c8,fM,c9,da,a4,db,fN,dc,dd,fO,fP,fQ,de,fR int32
var fS,fT,df,fU,fV,fW,fX,fY,fZ,h,f0,f1,f2,f3,f4,f5 int32
var f6,f7,dg,f8,q,f9,ga,gb,a5,gc,H,gd,ge,I,dh,gf int32
var gg,gh,a6,i,j,gi,gj,a7,gk,gl,di,gm,dj,gn,gp,gq int32
var gr,dk,gs,g,gt,dl,dm,gu,dn,a8,gv,J,do,K,a9,ba int32
var dp,dq,gw,gx,bb,bc,bd,dr,gy,gz,be,gA,gB,ds,dt,gC int32
var gD,n int32
k=0
du=m.G0
b=du-32
m.G0=b
*_i32(a,uint32(b)+24)=k
*_i32(a,uint32(b)+20)=k
*_i32(a,uint32(b)+16)=k
*_i32(a,uint32(b)+12)=k
if l0==k{goto h
}
bf= *_i32(a,uint32(l0))
if bf==0{goto h
}
L=l0
bg=bf
E:dv=Fn37990(m,8687675,bg)
a=m.M
if dv==0{goto F
}
bh=L+20
bi= *_i32(a,uint32(bh))
if bi!=0{L=bh
bg=bi
goto E
}
h:r=0
G:if r!=0{goto H
}
c=Fn17281(m,l1)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
if c==0{goto I
}
Fn17286(m,c)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
ea=Fn17288(m,c)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
*_i32(a,uint32(b)+24)=ea
ec=Fn17288(m,c)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
*_i32(a,uint32(b)+20)=ec
ee=Fn17288(m,c)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
*_i32(a,uint32(b)+16)=ee
bv=Fn17288(m,c)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
*_i32(a,uint32(b)+28)=bv
if bv==0{goto J
}
if l0==0{goto i
}
bx= *_i32(a,uint32(l0))
if bx==0{goto i
}
U=l0
by=bx
K:ek=Fn37990(m,8916760,by)
a=m.M
if ek==0{goto L
}
bz=U+20
bA= *_i32(a,uint32(bz))
if bA!=0{U=bz
by=bA
goto K
}
i:s=0
M:if s!=0{goto N
}
O:Fn17928(m)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
Fn17929(m,9134136,1632,8569654)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
bB=0
Fn17930(m,16,103,bB,bB)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
g=k
c:Fn17755(m,g)
a=m.M
gt=m.ExcPending
if gt!=0{goto a
}
dl=0
P:if c!=0{goto Q
}
j:Fn17285(m,c)
a=m.M
gC=m.ExcPending
if gC!=0{goto a
}
n=dl
e:m.G0=b+32
return n
k:Fn17755(m,l)
a=m.M
gD=m.ExcPending
if gD!=0{goto a
}
n=0
goto e
R:Fn17928(m)
a=m.M
gq=m.ExcPending
if gq!=0{goto a
}
Fn17929(m,9134136,1602,8569654)
a=m.M
gr=m.ExcPending
if gr!=0{goto a
}
dk=0
Fn17930(m,16,145,dk,dk)
a=m.M
gs=m.ExcPending
if gs!=0{goto a
}
goto k
F:r=L
goto G
H:bj=0
*_i32(a,uint32(b)+8)=bj
*_i32(a,uint32(b)+28)=bj
dw= *_i32(a,uint32(r)+4)
switch dw-4{case 0:goto S
default:case 2:goto T
}
g:n=0
goto e
U:l=Fn17634(m,l1,y)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
if l==0{goto V
}
dZ=Fn17787(m,l,l0)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
if dZ==0{goto k
}
if l0==0{goto l
}
br= *_i32(a,uint32(l0))
if br==0{goto l
}
R=l0
bs=br
W:d1=Fn37990(m,8501587,bs)
a=m.M
if d1==0{goto X
}
bt=R+20
bu= *_i32(a,uint32(bt))
if bu!=0{R=bt
bs=bu
goto W
}
l:S=0
Y:if S==0{goto Z
}
d2=Fn18895(m,S,b+8)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
if d2==0{goto R
}
d4= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l)+24)=base.B2i32(0<d4)
n=l
goto e
m:bk=0
if e==bk{y=bk
goto n
}
dA=Fn37990(m,9400337,e)
a=m.M
if dA==0{f=24172224
goto b
}
dB=Fn37990(m,9400864,e)
a=m.M
if dB==0{f=24172232
goto b
}
dC=Fn37990(m,9400035,e)
a=m.M
if dC==0{f=24172240
goto b
}
dD=Fn37990(m,9364562,e)
a=m.M
if dD==0{f=24172248
goto b
}
dE=Fn37990(m,9421923,e)
a=m.M
if dE==0{f=24172256
goto b
}
dF=Fn37990(m,9400331,e)
a=m.M
if dF==0{f=24172264
goto b
}
dG=Fn37990(m,9400858,e)
a=m.M
if dG==0{f=24172272
goto b
}
dH=Fn37990(m,9400029,e)
a=m.M
if dH==0{f=24172280
goto b
}
dI=Fn37990(m,9364556,e)
a=m.M
if dI==0{f=24172288
goto b
}
dJ=Fn37990(m,9421917,e)
a=m.M
if dJ==0{f=24172296
goto b
}
dK=Fn37990(m,9405934,e)
a=m.M
if dK==0{f=24172304
goto b
}
dL=Fn37990(m,9394461,e)
a=m.M
if dL==0{f=24172312
goto b
}
dM=Fn37990(m,9380530,e)
a=m.M
if dM==0{f=24172320
goto b
}
dN=Fn37990(m,9392426,e)
a=m.M
if dN==0{f=24172328
goto b
}
dO=Fn37990(m,9422879,e)
a=m.M
if dO!=0{O=k
goto aa
}
f=24172336
b:dP= *_i32(a,uint32(f)+4)
O=dP
aa:if O!=0{goto ab
}
w= -656
ac:dQ= *_i32(a,uint32(w)+uint32(_consts[49]))
x=dQ
P=e
ad:dR=int32(*_i8(a,uint32(x)))
Q=Fn18778(m,dR)
a=m.M
dS=int32(*_i8(a,uint32(P)))
bl=Fn18778(m,dS)
a=m.M
if Q!=bl{bn=bl
goto ae
}
bm=1
dT=int32(*_u8(a,uint32(x)))
if dT!=0{x=x+bm
P=P+bm
goto ad
}
bn=Q
ae:if Q-bn==0{goto af
}
bo=w+8
if bo!=0{w=bo
goto ac
}
y=0
n:if y!=0{goto U
}
Fn17928(m)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
Fn17929(m,9134136,1521,8935901)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
bq=0
Fn17930(m,16,141,bq,bq)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
goto g
S:N= *_i32(a,uint32(r)+8)
*_i32(a,uint32(b)+28)=N
if N==0{goto g
}
e=N
goto m
T:dx=Fn18920(m,r,b+28)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
if dx==0{goto g
}
dz= *_i32(a,uint32(b)+28)
e=dz
goto m
a:return 0
ab:bp=O
ag:y=bp
goto n
af:dU= *_i32(a,uint32(w)+uint32(_consts[50]))
bp=dU
goto ag
V:n=0
goto e
X:S=R
goto Y
Z: *_i32(a,uint32(l)+24)=0
n=l
goto e
I:Fn17928(m)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
Fn17929(m,9134136,1616,8569654)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
T=0
Fn17930(m,16,524291,T,T)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
n=T
goto e
J:Fn17928(m)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
Fn17929(m,9134136,1626,8569654)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
bw=0
Fn17930(m,16,524291,bw,bw)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
g=k
goto c
ah:ep= *_i32(a,uint32(s)+8)
z=ep
V=9013553
ai:eq=int32(*_i8(a,uint32(z)))
W=Fn18778(m,eq)
a=m.M
er=int32(*_i8(a,uint32(V)))
bC=Fn18778(m,er)
a=m.M
if W!=bC{bE=bC
goto aj
}
bD=1
es=int32(*_u8(a,uint32(z)))
if es!=0{z=z+bD
V=V+bD
goto ai
}
bE=W
aj:bF=W-bE
if bF==0{goto o
}
et= *_i32(a,uint32(s)+8)
A=et
X=9013528
ak:eu=int32(*_i8(a,uint32(A)))
Y=Fn18778(m,eu)
a=m.M
ev=int32(*_i8(a,uint32(X)))
bG=Fn18778(m,ev)
a=m.M
if Y!=bG{bI=bG
goto al
}
bH=1
ew=int32(*_u8(a,uint32(A)))
if ew!=0{A=A+bH
X=X+bH
goto ak
}
bI=Y
al:if Y-bI==0{goto o
}
Fn17928(m)
a=m.M
ex=m.ExcPending
if ex!=0{goto a
}
Fn17929(m,9134136,1643,8569654)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
Z=0
Fn17930(m,16,131,Z,Z)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
g=Z
goto c
L:s=U
goto M
N:el= *_i32(a,uint32(s)+4)
if el==4{goto ah
}
goto O
o:if l0==0{goto p
}
bJ= *_i32(a,uint32(l0))
if bJ==0{goto p
}
aa=l0
bK=bJ
am:eA=Fn37990(m,9154951,bK)
a=m.M
if eA==0{goto an
}
bL=aa+20
bM= *_i32(a,uint32(bL))
if bM!=0{aa=bL
bK=bM
goto am
}
p:bN=0
ao:eB=Fn18909(m,bN,b+20)
a=m.M
eC=m.ExcPending
if eC!=0{goto a
}
if eB==0{goto ap
}
if l0==0{goto q
}
bO= *_i32(a,uint32(l0))
if bO==0{goto q
}
ac=l0
bP=bO
aq:eG=Fn37990(m,9140555,bP)
a=m.M
if eG==0{goto ar
}
bQ=ac+20
bR= *_i32(a,uint32(bQ))
if bR!=0{ac=bQ
bP=bR
goto aq
}
q:bS=0
as:eH=Fn18909(m,bS,b+16)
a=m.M
eI=m.ExcPending
if eI!=0{goto a
}
if eH==0{goto at
}
if l0==0{goto r
}
bT= *_i32(a,uint32(l0))
if bT==0{goto r
}
ae=l0
bU=bT
au:eM=Fn37990(m,8696614,bU)
a=m.M
if eM==0{goto av
}
bV=ae+20
bW= *_i32(a,uint32(bV))
if bW!=0{ae=bV
bU=bW
goto au
}
r:bX=0
aw:eN=Fn18909(m,bX,b+24)
a=m.M
eO=m.ExcPending
if eO!=0{goto a
}
if eN==0{goto ax
}
bY= *_i32(a,uint32(b)+24)
if bF==0{goto ay
}
e4= *_i32(a,uint32(b)+20)
e5= *_i32(a,uint32(b)+16)
D=Fn17691(m,bY,e4,e5,0)
a=m.M
e6=m.ExcPending
if e6!=0{goto a
}
if D==0{goto s
}
co=Fn17770(m,D)
a=m.M
e7=m.ExcPending
if e7!=0{goto a
}
if co<662{d=D
cr=co
goto t
}
Fn17928(m)
a=m.M
e8=m.ExcPending
if e8!=0{goto a
}
Fn17929(m,9134136,1688,8569654)
a=m.M
e9=m.ExcPending
if e9!=0{goto a
}
cp=0
Fn17930(m,16,143,cp,cp)
a=m.M
fa=m.ExcPending
if fa!=0{goto a
}
g=D
goto c
an:bN=aa
goto ao
ap:Fn17928(m)
a=m.M
eD=m.ExcPending
if eD!=0{goto a
}
Fn17929(m,9134136,1649,8569654)
a=m.M
eE=m.ExcPending
if eE!=0{goto a
}
ab=0
Fn17930(m,16,168,ab,ab)
a=m.M
eF=m.ExcPending
if eF!=0{goto a
}
g=ab
goto c
ar:bS=ac
goto as
at:Fn17928(m)
a=m.M
eJ=m.ExcPending
if eJ!=0{goto a
}
Fn17929(m,9134136,1654,8569654)
a=m.M
eK=m.ExcPending
if eK!=0{goto a
}
ad=0
Fn17930(m,16,169,ad,ad)
a=m.M
eL=m.ExcPending
if eL!=0{goto a
}
g=ad
goto c
av:bX=ae
goto aw
ax:Fn17928(m)
a=m.M
eP=m.ExcPending
if eP!=0{goto a
}
Fn17929(m,9134136,1661,8569654)
a=m.M
eQ=m.ExcPending
if eQ!=0{goto a
}
af=0
Fn17930(m,16,172,af,af)
a=m.M
eR=m.ExcPending
if eR!=0{goto a
}
g=af
goto c
t:if l0==0{goto u
}
cs= *_i32(a,uint32(l0))
if cs==0{goto u
}
aE=l0
ct=cs
az:fi=Fn37990(m,9072615,ct)
a=m.M
if fi==0{goto aA
}
cu=aE+20
cv= *_i32(a,uint32(cu))
if cv!=0{aE=cu
ct=cv
goto az
}
u:u=0
aB:if u!=0{goto aC
}
aD:if l0==0{goto v
}
cx= *_i32(a,uint32(l0))
if cx==0{goto v
}
aF=l0
cy=cx
aE:fr=Fn37990(m,8642778,cy)
a=m.M
if fr==0{goto aF
}
cz=aF+20
cA= *_i32(a,uint32(cz))
if cA!=0{aF=cz
cy=cA
goto aE
}
v:o=0
aG:if o==0{goto w
}
fs= *_i32(a,uint32(o)+4)
if fs!=5{goto w
}
ft= *_i32(a,uint32(o)+12)
if ft!=0{goto aH
}
w:Fn17928(m)
a=m.M
fu=m.ExcPending
if fu!=0{goto a
}
Fn17929(m,9134136,1716,8569654)
a=m.M
fv=m.ExcPending
if fv!=0{goto a
}
cB=0
Fn17930(m,16,173,cB,cB)
a=m.M
fw=m.ExcPending
if fw!=0{goto a
}
g=d
goto c
s:Fn17928(m)
a=m.M
ff=m.ExcPending
if ff!=0{goto a
}
Fn17929(m,9134136,1696,8569654)
a=m.M
fg=m.ExcPending
if fg!=0{goto a
}
aD=0
Fn17930(m,16,524304,aD,aD)
a=m.M
fh=m.ExcPending
if fh!=0{goto a
}
g=aD
goto c
aI:fb= *_i32(a,uint32(b)+24)
fc= *_i32(a,uint32(b)+20)
fd= *_i32(a,uint32(b)+16)
cq=Fn17690(m,fb,fc,fd,c)
a=m.M
fe=m.ExcPending
if fe!=0{goto a
}
if cq!=0{d=cq
cr=C
goto t
}
goto s
ay:eS= *_i32(a,uint32(bY)+12)
if base.B2i32(eS!=0)==0{goto aJ
}
aK:Fn17928(m)
a=m.M
eV=m.ExcPending
if eV!=0{goto a
}
Fn17929(m,9134136,1667,8569654)
a=m.M
eW=m.ExcPending
if eW!=0{goto a
}
ag=0
Fn17930(m,16,172,ag,ag)
a=m.M
eX=m.ExcPending
if eX!=0{goto a
}
g=ag
goto c
aL:t= *_i32(a,uint32(b)+24)
ah=0
ai= *_i32(a,uint32(t)+4)
aj=ai-1
eY=int32(*_u8(a,uint32(t)+16))
if eY&4!=0{goto aM
}
if ai==0{goto aN
}
e0= *_i32(a,uint32(t))
au= *_i32(a,uint32(e0+aj<<2))
ch=0
ci=16
av=int32(uint32(au)>>(uint(ci)%32))
if av!=0{goto aO
}
cj=ch
aP:if av!=0{goto aQ
}
aw=au
aR:ax=int32(uint32(aw)>>8)
if ax!=0{goto aS
}
ck=0
aT:if ax!=0{goto aU
}
ay=aw
aV:az=int32(uint32(ay)>>4)
if az!=0{goto aW
}
cl=0
aX:if az!=0{goto aY
}
aA=ay
aZ:aB=int32(uint32(aA)>>2)
if aB!=0{goto a0
}
cm=0
a1:if aB!=0{goto a2
}
cn=aA
a3:C=aj<<5|base.B2i32(au!=ch)|cj|ck|cl|cm+base.B2i32(1<uint32(cn))
x:if C<662{goto aI
}
Fn17928(m)
a=m.M
e1=m.ExcPending
if e1!=0{goto a
}
Fn17929(m,9134136,1672,8569654)
a=m.M
e2=m.ExcPending
if e2!=0{goto a
}
aC=0
Fn17930(m,16,143,aC,aC)
a=m.M
e3=m.ExcPending
if e3!=0{goto a
}
g=aC
goto c
aJ:eT= *_i32(a,uint32(b)+24)
eU= *_i32(a,uint32(eT)+4)
if base.B2i32(eU==0)==0{goto aL
}
goto aK
aM:bZ= *_i32(a,uint32(t)+8)
if 0<bZ{goto a4
}
cf=ah
a5:if ai!=0{goto a6
}
cg=0
a7:C=cg
goto x
a4:eZ= *_i32(a,uint32(t))
ak=eZ
B=aj
b0=ah
b1=bZ
b2=ah
a8:if B!=0{goto a9
}
al= -1
ba:b3=0
b4=16
am= *_i32(a,uint32(ak))
an=int32(uint32(am)>>(uint(b4)%32))
if an!=0{goto bb
}
b5=b3
bc:b6=0
if an!=0{goto bd
}
ao=am
be:ap=int32(uint32(ao)>>8)
if ap!=0{goto bf
}
b7=b6
bg:if ap!=0{goto bh
}
aq=ao
bi:ar=int32(uint32(aq)>>4)
if ar!=0{goto bj
}
b8=0
bk:if ar!=0{goto bl
}
as=aq
bm:at=int32(uint32(as)>>2)
if at!=0{goto bn
}
b9=0
bo:if at!=0{goto bp
}
ca=as
bq:if B!=0{goto br
}
cb=b5|base.B2i32(am!=b6)|b7|b8|b9+base.B2i32(1<uint32(ca))
bs:cc=(al^-1)&32+b0+cb
cd=1
ce=b1-cd
if ce!=0{ak=ak+4
B=B-cd
b0=cc
b1=ce
b2=al
goto a8
}
cf=cc
goto a5
a9:al=b2
goto ba
bb:b5=b4
goto bc
bd:ao=an
goto be
bf:b7=8
goto bg
bh:aq=ap
goto bi
bj:b8=4
goto bk
bl:as=ar
goto bm
bn:b9=2
goto bo
bp:ca=at
goto bq
br:cb=b3
goto bs
a6:cg=cf
goto a7
aN:C=0
goto x
aO:cj=ci
goto aP
aQ:aw=av
goto aR
aS:ck=8
goto aT
aU:ay=ax
goto aV
aW:cl=4
goto aX
aY:aA=az
goto aZ
a0:cm=2
goto a1
a2:cn=aB
goto a3
aA:u=aE
goto aB
aC:fj= *_i32(a,uint32(u)+4)
if fj!=5{goto bt
}
fn= *_i32(a,uint32(u)+8)
fo= *_i32(a,uint32(u)+12)
fp=Fn17767(m,d,fn,fo)
a=m.M
fq=m.ExcPending
if fq!=0{goto a
}
if fp==0{g=d
goto c
}
goto aD
bt:Fn17928(m)
a=m.M
fk=m.ExcPending
if fk!=0{goto a
}
Fn17929(m,9134136,1704,8569654)
a=m.M
fl=m.ExcPending
if fl!=0{goto a
}
cw=0
Fn17930(m,16,175,cw,cw)
a=m.M
fm=m.ExcPending
if fm!=0{goto a
}
g=d
goto c
aH:cC= *_i32(a,uint32(o)+8)
p=Fn17759(m,d)
a=m.M
fx=m.ExcPending
if fx!=0{goto a
}
if p==0{g=d
goto c
}
fy=int32(*_u8(a,uint32(cC)))
*_i32(a,uint32(d)+28)=fy&254
fz= *_i32(a,uint32(o)+12)
fA=Fn17794(m,d,p,cC,fz,c)
a=m.M
fB=m.ExcPending
if fB!=0{goto a
}
if fA==0{goto bu
}
E=122
F=1734
if l0==0{goto y
}
cD= *_i32(a,uint32(l0))
if cD==0{goto y
}
aG=l0
cE=cD
bv:fC=Fn37990(m,8671881,cE)
a=m.M
if fC==0{goto bw
}
cF=aG+20
cG= *_i32(a,uint32(cF))
if cG!=0{aG=cF
cE=cG
goto bv
}
y:cH=0
bx:fD=Fn18909(m,cH,b+28)
a=m.M
fE=m.ExcPending
if fE!=0{goto a
}
if fD==0{i=F
j=E
goto d
}
fF= *_i32(a,uint32(b)+28)
fG= *_i32(a,uint32(fF)+12)
if fG!=0{i=F
j=E
goto d
}
fH= *_i32(a,uint32(b)+28)
fI= *_i32(a,uint32(fH)+4)
if fI==0{i=F
j=E
goto d
}
v= *_i32(a,uint32(b)+28)
aH=0
aI= *_i32(a,uint32(v)+4)
aJ=aI-1
fJ=int32(*_u8(a,uint32(v)+16))
if fJ&4!=0{goto by
}
if aI==0{goto bz
}
fL= *_i32(a,uint32(v))
aU= *_i32(a,uint32(fL+aJ<<2))
c0=0
c1=16
aV=int32(uint32(aU)>>(uint(c1)%32))
if aV!=0{goto bA
}
c2=c0
bB:if aV!=0{goto bC
}
aW=aU
bD:aX=int32(uint32(aW)>>8)
if aX!=0{goto bE
}
c3=0
bF:if aX!=0{goto bG
}
aY=aW
bH:aZ=int32(uint32(aY)>>4)
if aZ!=0{goto bI
}
c4=0
bJ:if aZ!=0{goto bK
}
a0=aY
bL:a1=int32(uint32(a0)>>2)
if a1!=0{goto bM
}
c5=0
bN:if a1!=0{goto bO
}
c6=a0
bP:a2=aJ<<5|base.B2i32(aU!=c0)|c2|c3|c4|c5+base.B2i32(1<uint32(c6))
z:if cr+1<a2{i=F
j=E
goto d
}
if l0==0{goto A
}
c7= *_i32(a,uint32(l0))
if c7==0{goto A
}
a3=l0
c8=c7
bQ:fM=Fn37990(m,8640207,c8)
a=m.M
if fM==0{goto bR
}
c9=a3+20
da= *_i32(a,uint32(c9))
if da!=0{a3=c9
c8=da
goto bQ
}
A:a4=0
bS:if a4!=0{goto bT
}
de=0
bU:fR= *_i32(a,uint32(b)+28)
fS=Fn17762(m,d,p,fR,de)
a=m.M
fT=m.ExcPending
if fT!=0{goto a
}
if fS==0{goto bV
}
df=0
fU= *_i32(a,uint32(d)+32)
fV= *_i32(a,uint32(d)+8)
fW= *_i32(a,uint32(d)+4)
fX= *_i32(a,uint32(d)+104)
fY= *_i32(a,uint32(d)+108)
fZ= *_i32(a,uint32(d))
h=Fn17754(m,fX,fY,fZ)
a=m.M
f0=m.ExcPending
if f0!=0{goto a
}
if h==0{H=df
goto f
}
f1=Fn17758(m,h,d)
a=m.M
f2=m.ExcPending
if f2!=0{goto a
}
if f1==0{goto bW
}
f4= *_i32(a,uint32(h)+32)
Fn18829(m,f4,9134136,560)
a=m.M
f5=m.ExcPending
if f5!=0{goto a
}
*_i64(a,uint32(h)+32)=0
f6=Fn17762(m,h,fW,fV,0)
a=m.M
f7=m.ExcPending
if f7!=0{goto a
}
if f6==0{goto bX
}
dg=Fn17637(m,h,c)
a=m.M
f8=m.ExcPending
if f8!=0{goto a
}
if dg==0{a5=d
goto B
}
q=Fn17634(m,l1,dg)
a=m.M
f9=m.ExcPending
if f9!=0{goto a
}
if q==0{goto bY
}
*_i32(a,uint32(q)+20)=0
if fU!=0{a5=q
goto B
}
ga= *_i32(a,uint32(q)+32)
Fn18829(m,ga,9134136,560)
a=m.M
gb=m.ExcPending
if gb!=0{goto a
}
*_i64(a,uint32(q)+32)=0
a5=q
B:Fn17755(m,h)
a=m.M
gc=m.ExcPending
if gc!=0{goto a
}
I=a5
bZ:if I==0{goto b0
}
if I==d{goto b1
}
Fn17755(m,d)
a=m.M
gh=m.ExcPending
if gh!=0{goto a
}
a6=I
b2: *_i32(a,uint32(a6)+24)=1
di=a6
b3:gm= *_i32(a,uint32(p))
dj= *_i32(a,uint32(gm)+48)
if dj!=0{goto b4
}
b5:Fn18829(m,p,9134136,780)
a=m.M
gp=m.ExcPending
if gp!=0{goto a
}
dl=di
goto P
aF:o=aF
goto aG
d:Fn17928(m)
a=m.M
gi=m.ExcPending
if gi!=0{goto a
}
Fn17929(m,9134136,i,8569654)
a=m.M
gj=m.ExcPending
if gj!=0{goto a
}
a7=0
Fn17930(m,16,j,a7,a7)
a=m.M
gk=m.ExcPending
if gk!=0{goto a
}
Fn17755(m,d)
a=m.M
gl=m.ExcPending
if gl!=0{goto a
}
di=a7
goto b3
bu:i=1725
j=173
goto d
bw:cH=aG
goto bx
by:cI= *_i32(a,uint32(v)+8)
if 0<cI{goto b6
}
cY=aH
b7:if aI!=0{goto b8
}
cZ=0
b9:a2=cZ
goto z
b6:fK= *_i32(a,uint32(v))
aK=fK
G=aJ
cJ=aH
cK=cI
cL=aH
ca:if G!=0{goto cb
}
aL= -1
cc:cM=0
cN=16
aM= *_i32(a,uint32(aK))
aN=int32(uint32(aM)>>(uint(cN)%32))
if aN!=0{goto cd
}
cO=cM
ce:cP=0
if aN!=0{goto cf
}
aO=aM
cg:aP=int32(uint32(aO)>>8)
if aP!=0{goto ch
}
cQ=cP
ci:if aP!=0{goto cj
}
aQ=aO
ck:aR=int32(uint32(aQ)>>4)
if aR!=0{goto cl
}
cR=0
cm:if aR!=0{goto cn
}
aS=aQ
co:aT=int32(uint32(aS)>>2)
if aT!=0{goto cp
}
cS=0
cq:if aT!=0{goto cr
}
cT=aS
cs:if G!=0{goto ct
}
cU=cO|base.B2i32(aM!=cP)|cQ|cR|cS+base.B2i32(1<uint32(cT))
cu:cV=(aL^-1)&32+cJ+cU
cW=1
cX=cK-cW
if cX!=0{aK=aK+4
G=G-cW
cJ=cV
cK=cX
cL=aL
goto ca
}
cY=cV
goto b7
cb:aL=cL
goto cc
cd:cO=cN
goto ce
cf:aO=aN
goto cg
ch:cQ=8
goto ci
cj:aQ=aP
goto ck
cl:cR=4
goto cm
cn:aS=aR
goto co
cp:cS=2
goto cq
cr:cT=aT
goto cs
ct:cU=cM
goto cu
b8:cZ=cY
goto b9
bz:a2=0
goto z
bA:c2=c1
goto bB
bC:aW=aV
goto bD
bE:c3=8
goto bF
bG:aY=aX
goto bH
bI:c4=4
goto bJ
bK:a0=aZ
goto bL
bM:c5=2
goto bN
bO:c6=a1
goto bP
bR:a4=a3
goto bS
bT:db=Fn17288(m,c)
a=m.M
fN=m.ExcPending
if fN!=0{goto a
}
*_i32(a,uint32(b)+12)=db
dc=171
dd=1743
if db==0{i=dd
j=dc
goto d
}
fO=Fn18909(m,a4,b+12)
a=m.M
fP=m.ExcPending
if fP!=0{goto a
}
if fO==0{i=dd
j=dc
goto d
}
fQ= *_i32(a,uint32(b)+12)
de=fQ
goto bU
bV:i=1750
j=173
goto d
f:Fn17755(m,H)
a=m.M
gd=m.ExcPending
if gd!=0{goto a
}
Fn17755(m,0)
a=m.M
ge=m.ExcPending
if ge!=0{goto a
}
I=0
goto bZ
bW:Fn17755(m,h)
a=m.M
f3=m.ExcPending
if f3!=0{goto a
}
H=df
goto f
bX:H=h
goto f
bY:H=h
goto f
b0:i=1756
j=174
goto d
cv:i=1762
j=129
goto d
b1:dh=0
gf=Fn17632(m,d,dh,dh)
a=m.M
gg=m.ExcPending
if gg!=0{goto a
}
if gf==0{goto cv
}
a6=d
goto b2
b4:m.T0[dj].(func(*base.Module,int32))(m,p)
a=m.M
gn=m.ExcPending
if gn!=0{goto a
}
goto b5
Q:dm= *_i32(a,uint32(c)+36)
if dm!=0{goto cw
}
gu= *_i32(a,uint32(c)+24)
dn=gu-1
*_i32(a,uint32(c)+24)=dn
a8= *_i32(a,uint32(c)+32)
gv= *_i32(a,uint32(c)+20)
J= *_i32(a,uint32(gv+dn<<2))
if uint32(a8)<=uint32(J){goto C
}
do= *_i32(a,uint32(c)+12)
K=a8-J
*_i32(a,uint32(c)+12)=do-K
a9=1
ba=(do-a9)&15
if K&a9==0{bb=K
bc=ba
goto D
}
dp=1
dq=K-dp
if ba!=0{bb=dq
bc=ba-dp
goto D
}
gw= *_i32(a,uint32(c)+4)
gx= *_i32(a,uint32(gw)+320)
*_i32(a,uint32(c)+4)=gx
bb=dq
bc=15
D:if a8==J+a9{goto C
}
bd=bc
dr=bb
cx:if bd==0{goto cy
}
be=bd-1
cz:if be!=0{goto cA
}
gA= *_i32(a,uint32(c)+4)
gB= *_i32(a,uint32(gA)+320)
*_i32(a,uint32(c)+4)=gB
ds=15
cB:dt=dr-2
if dt!=0{bd=ds
dr=dt
goto cx
}
C: *_i32(a,uint32(c)+40)=0
*_i32(a,uint32(c)+32)=J
goto j
cw: *_i32(a,uint32(c)+36)=dm-1
goto j
cy:gy= *_i32(a,uint32(c)+4)
gz= *_i32(a,uint32(gy)+320)
*_i32(a,uint32(c)+4)=gz
be=15
goto cz
cA:ds=be-1
goto cB
}
func Fn19529(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var N,cd,ce,cf,i,k,b,cg,ch,aY,aZ,a0,n,a1,an,O int32
var ci,cj,ck,P,a2,cl,cm,a3,ao,ap,a4,cn,a5,z,Q,co int32
var a6,o,R,cp,cq,cr,A,S,T,cs,ct,cu,U,B,a7,C int32
var V,cv,j,a8,a9,aq,t,ar,D,ba,as,bb,bc,W,X,bd int32
var be,cw,bf,bg,at,bh,cx,bi,au,c,bj,bk,av,u,aw,E int32
var bl,ax,bm,bn,Y,Z,bo,bp,cy,bq,br,ay,v,az,F,bs int32
var aA,bt,bu,aa,ab,bv,bw,cz,bx,by,bz,G,bA,cA,bB,ac int32
var cB,e,aB,cC,cD,cE,cF,cG,cH,aC,cI,cJ,cK,cL,cM,H int32
var cN,cO,cP,I,cQ,cR,cS,aD,cT,cU,cV,cW,bC,bD,aE,aF int32
var aG,cX,cY,cZ,w,c0,c1,p,c2,c3,aH,c4,ad,ae,bE,bF int32
var c5,c6,bG,bH,c7,c8,aI,c9,aJ,af,da,db,dc,ag,d,dd int32
var de,aK,df,dg,dh,di,dj,dk,dl,q,dm,bI,dn,do,dp,dq int32
var dr,bJ,ds,dt,du,bK,dv,dw,dx,bL,bM,dy,bN,dz,dA,dB int32
var dC,aL,dD,bO,dE,dF,dG,dH,dI,dJ,r,dK,h,bP,dL,dM int32
var bQ,dN,dO,dP,aM,dQ,dR,aN,dS,dT,dU,bR,dV,aO,dW,dX int32
var dY,dZ,bS,x,d0,d1,d2,aP,d3,d4,aQ,d5,d6,d7,bT,d8 int32
var bU,d9,ea,bV,aR,eb,ec,bW,ed,J,ee,ef,bX,aS,eg,bY int32
var eh,ei,ej,ek,el,g,em,en,eo,ep,eq,l,er,f,es,aT int32
var bZ,aU,b0,ah,et,eu,ev,b1,K,s,ai,aj,ew,aV,ex,b2 int32
var b3,b4,b5,ey,ak,ez,b6,aW,b7,al,eA,eB,eC,b8,L,eD int32
var eE,eF,eG,b9,eH,ca,aX,cb,eI,cc,eJ,eK,y int32
var am int64
_=dY
N=0
cd=m.G0
ce=m.G4
if cd-ce<65536{goto w
}
cf=m.G0
i=cf-32
m.G0=i
if l1==0{goto x
}
k=l1
y:b=Fn17591(m,l0,l2)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
if b==0{y=N
goto c
}
if b==0{goto z
}
ch= *_i32(a,uint32(b))
aY=ch
A:if aY<=0{goto B
}
a0= -1
n=0
a1=a0
an=a0
C:O=0
if b==O{P=O
goto e
}
if n<0{P=O
goto e
}
ci= *_i32(a,uint32(b))
if ci<=n{P=O
goto e
}
cj= *_i32(a,uint32(b)+4)
ck= *_i32(a,uint32(cj+n<<2))
P=ck
e:a2= *_i32(a,uint32(P)+4)
cl=Fn37990(m,a2,8665496)
a=m.M
if cl==0{goto D
}
cm=Fn37990(m,a2,8665548)
a=m.M
if cm!=0{goto E
}
a3=n
F:ao=a1
ap=a3
G:a4=n+1
if b==0{goto H
}
cn= *_i32(a,uint32(b))
a5=cn
I:if a4<a5{n=a4
a1=ao
an=ap
goto C
}
z=ao
Q=ap
J:if b==0{goto K
}
co= *_i32(a,uint32(b))
a6=co
L:if 0<a6{goto M
}
N:aX=1
if l3==0{y=aX
goto c
}
cb= *_i32(a,uint32(l3))
if cb==0{goto O
}
eI= *_i32(a,uint32(cb))
cc=eI
P:if cc!=0{y=aX
goto c
}
eJ= *_i32(a,uint32(l3))
Fn19439(m,eJ)
a=m.M
eK=m.ExcPending
if eK!=0{goto a
}
*_i32(a,uint32(l3))=0
y=aX
c:m.G0=i+32
return y
w:base.Wasm_trap_unreachable()
for{}
x:am=0
*_i64(a,uint32(i)+24)=am
*_i64(a,uint32(i)+16)=am
*_i64(a,uint32(i)+8)=am
*_i64(a,uint32(i))=am
*_i32(a,uint32(i)+24)=l0
*_i32(a,uint32(i)+20)=27911248
k=i
goto y
a:return 0
z:aY= -1
goto A
B:aZ= -1
z=aZ
Q=aZ
goto J
D:ao=n
ap=an
goto G
E:a3=an
goto F
H:a5= -1
goto I
K:a6= -1
goto L
M:o=N
Q:R=0
if b==R{A=R
goto f
}
if o<0{A=R
goto f
}
cp= *_i32(a,uint32(b))
if cp<=o{A=R
goto f
}
cq= *_i32(a,uint32(b)+4)
cr= *_i32(a,uint32(cq+o<<2))
A=cr
f:if base.B2i32(z<Q)&base.B2i32(0<=z)==0{B=A
goto r
}
if z!=o{goto R
}
S=Q
S:T=0
if b==T{U=T
goto g
}
if S<0{U=T
goto g
}
cs= *_i32(a,uint32(b))
if cs<=S{U=T
goto g
}
ct= *_i32(a,uint32(b)+4)
cu= *_i32(a,uint32(ct+S<<2))
U=cu
g:B=U
r:a7= *_i32(a,uint32(B))
C= *_i32(a,uint32(B)+4)
V= *_i32(a,uint32(B)+8)
cv=m.G0
j=cv-32
m.G0=j
a8=9510736
a9=int32(*_u8(a,uint32(V)))
if a9==0{goto T
}
aq=V+1
t=a8
ar=8
D=a9
U:ba=int32(*_u8(a,uint32(t)))
if D!=ba{W=t
X=D
goto h
}
if ba==0{W=t
X=D
goto h
}
if ar==0{W=t
X=D
goto h
}
as=1
bb=t+as
bc=int32(*_u8(a,uint32(aq)))
if bc!=0{aq=aq+as
t=bb
ar=ar-as
D=bc
goto U
}
W=bb
X=0
h:bd=W
be=X
V:cw=int32(*_u8(a,uint32(bd)))
if be-cw==0{goto W
}
au=0
c=V
X:bj=9362148
bk=int32(*_u8(a,uint32(c)))
if bk==0{goto Y
}
av=c+1
u=bj
aw=3
E=bk
Z:bl=int32(*_u8(a,uint32(u)))
if E!=bl{Y=u
Z=E
goto i
}
if bl==0{Y=u
Z=E
goto i
}
if aw==0{Y=u
Z=E
goto i
}
ax=1
bm=u+ax
bn=int32(*_u8(a,uint32(av)))
if bn!=0{av=av+ax
u=bm
aw=aw-ax
E=bn
goto Z
}
Y=bm
Z=0
i:bo=Y
bp=Z
aa:cy=int32(*_u8(a,uint32(bo)))
if bp-cy!=0{goto ab
}
bx=4
by=1
ac:bz=bx+c-1
ad:G=bz+1
bA=int32(*_i8(a,uint32(G)))
if uint32(bA)<=127{goto ae
}
bB=0
af:if bB!=0{bz=G
goto ad
}
ac=0
cB=m.G0
e=cB-32
m.G0=e
*_i32(a,uint32(e)+24)=ac
aB=Fn19059(m,C,ac)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
if aB==0{goto ag
}
switch by-1{case 0:goto ah
case 1:goto ai
default:}
aj:Fn17928(m)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
Fn17929(m,9130474,270,8743906)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
*_i32(a,uint32(e)+16)=G
Fn17930(m,34,116,8607791,e+16)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
bC=0
ak:bD=0
aE=bD
aF=bC
aG=bD
s:Fn17014(m,aB)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
Fn17052(m,aE)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
Fn18829(m,aF,9130474,289)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
m.G0=e+32
l=aG
t:m.G0=j+32
if l==0{y=N
goto c
}
if l3==0{goto u
}
er= *_i32(a,uint32(k))
if er!=2{goto v
}
f= *_i32(a,uint32(l3))
if l==0{goto al
}
es= *_i32(a,uint32(l))
aT=es
am:bZ=0
aU= -1
if f==bZ{K=aU
goto j
}
b0=Fn19452(m,f)
a=m.M
if b0<=0{K=aU
goto j
}
ah=bZ
an:et=Fn19453(m,f,ah)
a=m.M
eu= *_i32(a,uint32(et))
ev=Fn19073(m,eu,aT)
a=m.M
if ev!=0{goto ao
}
K=ah
j:if K<0{goto v
}
s=K
ap:ai=0
if f==ai{ak=ai
goto k
}
if s<0{ak=ai
goto k
}
aj= *_i32(a,uint32(f))
if aj<=s{ak=ai
goto k
}
ew= *_i32(a,uint32(f)+4)
aV=ew+s<<2
ex= *_i32(a,uint32(aV))
if aj-1!=s{goto aq
}
b4=aj
b5=s
ar: *_i32(a,uint32(f))=b5
ey= *_i32(a,uint32(f)+8)
*_i32(a,uint32(f)+8)=base.B2i32(ey!=0)|base.B2i32(b4<3)
ak=ex
k:Fn19975(m,ak)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
b6=0
aW= -1
if f==b6{L=aW
goto l
}
b7=Fn19452(m,f)
a=m.M
if b7<=0{L=aW
goto l
}
al=b6
as:eA=Fn19453(m,f,al)
a=m.M
eB= *_i32(a,uint32(eA))
eC=Fn19073(m,eB,aT)
a=m.M
if eC!=0{goto at
}
L=al
l:if 0<=L{s=L
goto ap
}
v:eD=Fn19878(m,l3,l,-1)
a=m.M
eE=m.ExcPending
if eE!=0{goto a
}
if eD!=0{goto u
}
Fn19975(m,l)
a=m.M
eF=m.ExcPending
if eF!=0{goto a
}
y=N
goto c
R:if Q!=o{B=A
goto r
}
S=z
goto S
T:bd=a8
be=0
goto V
W:bf=V+8
au:bg=1
at=bf+bg
bh=int32(*_i8(a,uint32(at)))
if uint32(bh)<=127{goto av
}
bi=0
aw:if bi!=0{bf=at
goto au
}
au=bg
c=at
goto X
av:cx=int32(*_u16(a,uint32(bh<<1)+uint32(_consts[51])))
bi=base.B2i32(8&cx!=0)
goto aw
ax:w=Fn19060(m,C)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
c1=m.G0
p=c1-32
m.G0=p
if w==0{goto ay
}
ad=m.G0
ae=ad+ -64
m.G0=ae
*_i32(a,uint32(ae)+4)=ad+ -56
bE=0
if w<bE{d=bE
goto m
}
*_i32(a,uint32(ae)+8)=w
bF=Fn19067(m,ad+-60,24356064,73,4,12124)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
if bF!=0{goto az
}
bG=0
bH= *(*int32)(unsafe.Add(a,_consts[52]))
if bH==bG{d=bG
goto m
}
Fn19455(m,bH)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
c8= *(*int32)(unsafe.Add(a,_consts[52]))
aI=Fn19446(m,c8,ad+-56)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
aJ= *(*int32)(unsafe.Add(a,_consts[52]))
af=0
if aJ==af{ag=af
goto n
}
if aI<0{ag=af
goto n
}
da= *_i32(a,uint32(aJ))
if da<=aI{ag=af
goto n
}
db= *_i32(a,uint32(aJ)+4)
dc= *_i32(a,uint32(db+aI<<2))
ag=dc
n:d=ag
m:m.G0=ae- -64
if d==0{goto aA
}
dg= *_i32(a,uint32(d)+40)
if dg!=0{goto aB
}
bL= *_i32(a,uint32(d)+32)
if bL!=0{goto aC
}
bN= *_i32(a,uint32(d)+48)
if bN!=0{goto aD
}
Fn17928(m)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
Fn17929(m,9130474,137,8865031)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
dH=Fn19057(m,w)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
*_i32(a,uint32(p))=dH
Fn17930(m,34,103,8607885,p)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
g=0
b:m.G0=p+32
if g!=0{l=g
goto t
}
Fn17928(m)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
if a7!=0{goto aE
}
Fn17929(m,9130474,52,8481518)
a=m.M
ep=m.ExcPending
if ep!=0{goto a
}
*_i32(a,uint32(j)+4)=c
*_i32(a,uint32(j))=C
Fn17930(m,34,128,8607746,j)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
aF:l=0
goto t
Y:bo=bj
bp=0
goto aa
ab:bq=9362413
br=int32(*_u8(a,uint32(c)))
if br==0{goto aG
}
ay=c+1
v=bq
az=4
F=br
aH:bs=int32(*_u8(a,uint32(v)))
if F!=bs{aa=v
ab=F
goto o
}
if bs==0{aa=v
ab=F
goto o
}
if az==0{aa=v
ab=F
goto o
}
aA=1
bt=v+aA
bu=int32(*_u8(a,uint32(ay)))
if bu!=0{ay=ay+aA
v=bt
az=az-aA
F=bu
goto aH
}
aa=bt
ab=0
o:bv=aa
bw=ab
aI:cz=int32(*_u8(a,uint32(bv)))
if bw-cz!=0{goto ax
}
bx=5
by=2
goto ac
aG:bv=bq
bw=0
goto aI
ae:cA=int32(*_u16(a,uint32(bA<<1)+uint32(_consts[51])))
bB=base.B2i32(8&cA!=0)
goto af
ag:Fn17928(m)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
Fn17929(m,9130474,259,8743906)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
*_i32(a,uint32(e))=C
Fn17930(m,34,115,8607885,e)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
bC=ac
goto ak
aJ:I=Fn17054(m,4)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
if I==0{goto aK
}
*_i32(a,uint32(I)+8)=H
cU= *_i32(a,uint32(e)+24)
*_i32(a,uint32(I))=cU
cV=Fn19879(m,aB,au,I)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
aE=I
aF=0
aG=cV
goto s
p:if H!=0{goto aJ
}
goto aj
ai: *_i32(a,uint32(e)+28)=0
aC=Fn17600(m,G,k)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
if aC==0{H=ac
goto p
}
cJ=Fn17123(m,aC,e+28)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
*_i32(a,uint32(e)+24)=cJ
Fn17124(m,aC)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
cM= *_i32(a,uint32(e)+28)
H=cM
goto p
ah:cG=Fn18849(m,G,e+24)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
H=cG
goto p
aK:Fn17928(m)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
Fn17929(m,9130474,276,8743906)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
aD=0
Fn17930(m,34,524301,aD,aD)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
aE=aD
aF=H
aG=0
goto s
ay:Fn17928(m)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
Fn17929(m,9130474,101,8865031)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
aH=0
Fn17930(m,34,130,aH,aH)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
g=aH
goto b
az:c6= *_i32(a,uint32(bF))
d=c6
goto m
aA:Fn17928(m)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
Fn17929(m,9130474,105,8865031)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
aK=0
Fn17930(m,34,129,aK,aK)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
g=aK
goto b
q:dK=m.G0
h=dK-16
m.G0=h
*_i32(a,uint32(h)+12)=0
bP= *_i32(a,uint32(d)+8)
if bP!=0{goto aL
}
dR= *_i32(a,uint32(d)+24)
aN=m.T0[dR].(func(*base.Module,int32,int32)int32)(m,r,0)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
if aN<=0{goto aM
}
aO=Fn18826(m,aN,9130474,174)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
*_i32(a,uint32(h)+12)=aO
if aO==0{goto aN
}
*_i32(a,uint32(h)+8)=aO
dX= *_i32(a,uint32(d)+24)
dY=m.T0[dX].(func(*base.Module,int32,int32)int32)(m,r,h+8)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
bS=aN
aO:x=Fn17054(m,4)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
if x==0{goto aP
}
d4= *_i32(a,uint32(h)+12)
*_i32(a,uint32(x)+8)=d4
*_i32(a,uint32(x))=bS
*_i32(a,uint32(h)+12)=0
aQ=Fn19055(m,w)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
if aQ==0{goto aQ
}
bU=Fn19879(m,aQ,au,x)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
if bU!=0{goto aR
}
Fn17014(m,aQ)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
bV=0
aS:aR=bV
aT:if aR!=0{bX=x
aS=aR
goto aU
}
Fn17928(m)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
Fn17929(m,9130474,189,9091301)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
bW=0
Fn17930(m,34,524322,bW,bW)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
J=x
d:ee= *_i32(a,uint32(h)+12)
Fn18829(m,ee,9130474,197)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
bX=J
aS=0
aU:Fn17052(m,bX)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
m.G0=h+16
bY= *_i32(a,uint32(d)+8)
if bY!=0{goto aV
}
ek= *_i32(a,uint32(d)+16)
m.T0[ek].(func(*base.Module,int32))(m,r)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
g=aS
goto b
aB:dh=int32(*_u8(a,uint32(c)))
if dh==64{goto aW
}
dk=Fn19790(m,c)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
q=dk
aX:if q!=0{goto aY
}
aZ:Fn17928(m)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
Fn17929(m,9130474,115,8865031)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
dp=Fn19057(m,w)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
*_i32(a,uint32(p)+16)=dp
*_i32(a,uint32(p)+20)=c
Fn17930(m,34,105,8607618,p+16)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
bJ=0
ds=int32(*_u8(a,uint32(c)))
if ds==64{g=bJ
goto b
}
Fn19451(m,q,11122)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
g=bJ
goto b
a0:du= *_i32(a,uint32(d)+40)
bK=m.T0[du].(func(*base.Module,int32,int32,int32)int32)(m,d,k,q)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
dw=int32(*_u8(a,uint32(c)))
if dw!=64{goto a1
}
a2:if bK!=0{r=bK
goto q
}
g=0
goto b
aW:di=Fn17591(m,l0,c+1)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
q=di
goto aX
aY:if q==0{goto a3
}
dm= *_i32(a,uint32(q))
bI=dm
a4:if 0<bI{goto a0
}
goto aZ
a3:bI= -1
goto a4
a1:Fn19451(m,q,11122)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
goto a2
aC:bM=m.T0[bL].(func(*base.Module,int32,int32,int32)int32)(m,d,k,c)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
if bM!=0{r=bM
goto q
}
g=0
goto b
aD:dz= *_i32(a,uint32(k)+24)
if dz!=0{goto a5
}
a6:Fn17928(m)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
Fn17929(m,9130474,131,8865031)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
aL=0
Fn17930(m,34,136,aL,aL)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
g=aL
goto b
a7:bO=m.T0[bN].(func(*base.Module,int32,int32,int32)int32)(m,d,k,c)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
if bO!=0{r=bO
goto q
}
g=0
goto b
a5:dA= *_i32(a,uint32(k)+20)
if dA!=0{goto a7
}
goto a6
aL:dL=m.T0[bP].(func(*base.Module)int32)(m)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
bQ=Fn17089(m,r,h+12,dL)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
if 0<=bQ{bS=bQ
goto aO
}
Fn17928(m)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
Fn17929(m,9130474,163,9091301)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
aM=0
Fn17930(m,34,524301,aM,aM)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
J=aM
goto d
aM:Fn17928(m)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
Fn17929(m,9130474,171,9091301)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
bR=0
Fn17930(m,34,524301,bR,bR)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
J=0
goto d
aN:J=0
goto d
aP:Fn17928(m)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
Fn17929(m,9130474,180,9091301)
a=m.M
d2=m.ExcPending
if d2!=0{goto a
}
aP=0
Fn17930(m,34,524301,aP,aP)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
J=aP
goto d
aQ:Fn17928(m)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
Fn17929(m,9135135,201,9313478)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
bT=0
Fn17930(m,11,109,bT,bT)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
aR=0
goto aT
aR:bV=bU
goto aS
aV:eh=m.T0[bY].(func(*base.Module)int32)(m)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
Fn17094(m,r,eh)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
g=aS
goto b
aE:Fn17929(m,9130474,48,8481518)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
*_i32(a,uint32(j)+24)=c
*_i32(a,uint32(j)+20)=C
*_i32(a,uint32(j)+16)=a7
Fn17930(m,34,128,8607734,j+16)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
goto aF
u:Fn19975(m,l)
a=m.M
eG=m.ExcPending
if eG!=0{goto a
}
b9=o+1
if b==0{goto a8
}
eH= *_i32(a,uint32(b))
ca=eH
a9:if b9<ca{o=b9
goto Q
}
goto N
al:aT=0
goto am
ao:b1=ah+1
if b1<b0{ah=b1
goto an
}
K=aU
goto j
aq:b2=(aj+(s^ -1))<<2
if b2!=0{goto ba
}
bb:b3= *_i32(a,uint32(f))
b4=b3
b5=b3-1
goto ar
ba:base.MemoryCopy(m,aV,aV+4,b2)
goto bb
at:b8=al+1
if b8<b7{al=b8
goto as
}
L=aW
goto l
a8:ca= -1
goto a9
O:cc= -1
goto P
}
func Fn24598(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var bq,cK,b,br,cL,bs,bt,k,cM,cN,bu,cO,bv,S,bw,bx int32
var cP,T,by,bz,cQ,bA,cR,cS,cT,cU,cV,cW,bB,bC,l,bD int32
var bE,cX,bF,cY,n,U,bG,V,W,X,Y,bH,cZ,c0,c1,bI int32
var Z,aa,o,bJ,ab,ac,ad,c2,c3,c4,p,c5,ae,bK,c6,c7 int32
var af,c8,g,bL,c9,da,q,bM,bN,db,dc,dd,bO,bP,de,bQ int32
var bR,df,ag,dg,ah,dh,di,dj,h,dk,dl,dm,r,ai,dn,bS int32
var do,i,dp,dq,dr,ds,c,bT,dt,s,bU,aj,ak,bV,du,dv int32
var dw,bW,bX,bY,bZ,dx,al,b0,t,b1,u,b2,b3,dy,b4,v int32
var am,w,b5,b6,b7,b8,dz,dA,dB,b9,dC,e,ca,cb,an,ao int32
var cc,cd,dD,f,j,ce,ap,dE,cf,cg,aq,ar,ch,ci,dF,as int32
var at,dG,dH,dI,dJ,dK,dL,au,dM,x,cj,av,aw,ax,ay,ck int32
var dN,dO,dP,cl,az,aA,y,cm,aB,aC,aD,dQ,dR,dS,z,dT int32
var aE,dU,A,cn,aF,aG,aH,aI,co,dV,dW,dX,cp,aJ,aK,B int32
var cq,aL,aM,aN,dY,dZ,d0,C,d1,aO,cr,d2,D,cs,aP,aQ int32
var aR,aS,ct,d3,d4,d5,cu,aT,aU,E,cv,aV,aW,aX,d6,d7 int32
var d8,F,cw,d9,G,cx,aY,aZ,a0,a1,cy,ea,eb,ec,cz,a2 int32
var a3,H,cA,a4,a5,a6,ed,ee,ef,I,eg,J,eh,K,cB,a7 int32
var a8,a9,ba,cC,ei,ej,ek,cD,bb,bc,L,cE,bd,be,bf,el int32
var em,en,N,eo,bg,ep,O,cF,bh,bi,bj,bk,cG,eq,er,es int32
var cH,bl,bm,P,cI,bn,bo,bp,et,eu,ev,Q,ew,cJ,ex,ey int32
var ez,eA,eB,d,R int32
bq=0
cK=m.G0
b=cK-32
m.G0=b
*_i32(a,uint32(b)+8)=bq
br= *_i32(a,uint32(l1)+56)
if br!=0{goto E
}
cL=Fn37990(m,9196789,l1+68)
a=m.M
if cL==0{goto c
}
bs=7
bt= *_i32(a,uint32(l2)+488)
if bt!=0{goto F
}
G:S=0
H:if S!=0{goto I
}
cU= *_i32(a,uint32(l2)+1580)
cV= *_i32(a,uint32(cU))
cW= *_i32(a,uint32(cV))
*_i32(a,uint32(b)+8)=cW
c:bB= *_i32(a,uint32(l1)+60)
if bB!=0{g=bB
goto m
}
bC= *_i32(a,uint32(l1)+4)
if bC!=0{goto J
}
K:af=0
L:if af==0{goto M
}
c8= *_i32(a,uint32(af)+4)
g=c8
m:bL=0
c9= *_i32(a,uint32(l0)+4)
if c9!=0{goto N
}
O:bQ=0
*_i32(a,uint32(l0)+4)=bQ
*_i32(a,uint32(l0)+16)=bQ
*_i32(a,uint32(l0)+24)=1
bR=l1+68
df=Fn37997(m,bR)
a=m.M
ag=Fn24507(m,l0,9000857,7,bR,df)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
if ag!=0{h=ag
goto n
}
ah= *_i32(a,uint32(b)+8)
if ah==0{h=ag
goto n
}
dh=Fn37997(m,ah)
a=m.M
di=Fn24507(m,l0,8931816,7,ah,dh)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
h=di
n:if h!=0{r=h
goto o
}
if g==0{r=h
goto o
}
dk=Fn37997(m,g)
a=m.M
dl=Fn24507(m,l0,8396814,10,g,dk)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
r=dl
o:if r!=0{R=r
goto d
}
ai= *_i32(a,uint32(l1)+64)
if ai!=0{goto P
}
Q:i=0
R:dp= *_i32(a,uint32(l1)+4)
if uint32(dp)<=uint32(i){goto S
}
dq= *_i32(a,uint32(l1)+4)
if uint32(i)<uint32(dq){goto T
}
c=0
U:bT= *_i32(a,uint32(c)+8)
if bT==2{goto V
}
au=bT
W:if au==4{goto X
}
aE=au
Y:if aE==7{goto Z
}
aO=aE
aa:if aO!=10{J=aO
goto p
}
cr=0
d2=8724337
D= *_i32(a,uint32(c))
cs=10
if D==0{goto ab
}
aP=int32(*(*uint8)(unsafe.Add(a,_consts[53])))
if aP==0{goto ac
}
aQ=8724338
aR=D
aS=cs
ct=aP
ad:d3=int32(*_u8(a,uint32(ct)+uint32(_consts[54])))
d4=int32(*_u8(a,uint32(aR)))
d5=int32(*_u8(a,uint32(d4)+uint32(_consts[54])))
if d3!=d5{goto ae
}
cu=1
aT=aR+cu
aU=aS-cu
E=int32(*_u8(a,uint32(aQ)))
if E==0{aV=aT
aW=E
aX=aU
goto q
}
cv=1
if aS!=cv{aQ=aQ+cv
aR=aT
aS=aU
ct=E
goto ad
}
aV=aT
aW=E
aX=aU
q:if aX==0{goto af
}
d6=int32(*_u8(a,uint32(aW)+uint32(_consts[54])))
d7=int32(*_u8(a,uint32(aV)))
d8=int32(*_u8(a,uint32(d7)+uint32(_consts[54])))
F=base.B2i32(d6==d8)
e:if F!=0{d=cr
goto b
}
cw= *_i32(a,uint32(c)+8)
if cw!=10{J=cw
goto p
}
d9=8878072
G= *_i32(a,uint32(c))
cx=10
if G==0{goto ag
}
aY=int32(*(*uint8)(unsafe.Add(a,_consts[55])))
if aY==0{goto ah
}
aZ=8878073
a0=G
a1=cx
cy=aY
ai:ea=int32(*_u8(a,uint32(cy)+uint32(_consts[54])))
eb=int32(*_u8(a,uint32(a0)))
ec=int32(*_u8(a,uint32(eb)+uint32(_consts[54])))
if ea!=ec{goto aj
}
cz=1
a2=a0+cz
a3=a1-cz
H=int32(*_u8(a,uint32(aZ)))
if H==0{a4=a2
a5=H
a6=a3
goto r
}
cA=1
if a1!=cA{aZ=aZ+cA
a0=a2
a1=a3
cy=H
goto ai
}
a4=a2
a5=H
a6=a3
r:if a6==0{goto ak
}
ed=int32(*_u8(a,uint32(a5)+uint32(_consts[54])))
ee=int32(*_u8(a,uint32(a4)))
ef=int32(*_u8(a,uint32(ee)+uint32(_consts[54])))
I=base.B2i32(ed==ef)
f:if I!=0{d=cr
goto b
}
eg= *_i32(a,uint32(c)+8)
J=eg
p:if J==16{goto al
}
bg=J
am:if bg==17{goto an
}
cJ=bg
ao:ex= *_i32(a,uint32(c))
ey= *_i32(a,uint32(c)+4)
ez= *_i32(a,uint32(c)+12)
eA=Fn24507(m,l0,ex,cJ,ey,ez)
a=m.M
eB=m.ExcPending
if eB!=0{goto a
}
d=eA
b:if d==0{i=i+1
goto R
}
R=d
d:m.G0=b+32
return R
E: *_i32(a,uint32(b)+8)=br
goto c
F:k=bt
ap:cM= *_i32(a,uint32(k))
cN=Fn25110(m,cM,8931816,bs)
a=m.M
if cN!=0{goto aq
}
ar:bv= *_i32(a,uint32(k)+4)
if bv!=0{k=bv
goto ap
}
goto G
aq:bu= *_i32(a,uint32(k))
cO=int32(*_u8(a,uint32(bu+bs)))
if cO&254==58{S=bu
goto H
}
goto ar
I:bw=8
*_i32(a,uint32(b)+8)=S+bw
bx=b+bw
cP= *_i32(a,uint32(bx))
T=cP
as:by=int32(*_u8(a,uint32(T)))
if base.B2i32(by!=32)&base.B2i32(by!=9)==0{goto at
}
if l2==0{goto c
}
cQ=int32(*_u8(a,uint32(l2)+1075))
if cQ&64==0{goto c
}
bA= *_i32(a,uint32(l2)+2064)
if bA!=0{goto au
}
av: *_i32(a,uint32(b))=8931816
cS= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+4)=cS
Fn24489(m,l2,8614190,b)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
goto c
at:bz=T+1
*_i32(a,uint32(bx))=bz
T=bz
goto as
au:cR= *_i32(a,uint32(bA)+4)
if cR<=0{goto c
}
goto av
a:return 0
aw:c6= *_i32(a,uint32(l1))
c7= *_i32(a,uint32(c6+l))
af=c7
goto L
J:l=0
bD=bq
bE=bC
ax:cX= *_i32(a,uint32(l1))
bF= *_i32(a,uint32(cX+l))
cY= *_i32(a,uint32(bF)+8)
if cY==4{goto ay
}
ae=bE
az:bK=bD+1
if uint32(bK)<uint32(ae){l=l+4
bD=bK
bE=ae
goto ax
}
goto K
ay:n= *_i32(a,uint32(bF))
U=8455890
bG=4
if n==0{goto aA
}
V=int32(*_u8(a,uint32(n)))
if V==0{goto aB
}
W=n+1
X=U
Y=bG
bH=V
aC:cZ=int32(*_u8(a,uint32(bH)+uint32(_consts[54])))
c0=int32(*_u8(a,uint32(X)))
c1=int32(*_u8(a,uint32(c0)+uint32(_consts[54])))
if cZ!=c1{goto aD
}
bI=1
Z=X+bI
aa=Y-bI
o=int32(*_u8(a,uint32(W)))
if o==0{ab=Z
ac=o
ad=aa
goto s
}
bJ=1
if Y!=bJ{W=W+bJ
X=Z
Y=aa
bH=o
goto aC
}
ab=Z
ac=o
ad=aa
s:if ad==0{goto aE
}
c2=int32(*_u8(a,uint32(ac)+uint32(_consts[54])))
c3=int32(*_u8(a,uint32(ab)))
c4=int32(*_u8(a,uint32(c3)+uint32(_consts[54])))
p=base.B2i32(c2==c4)
g:if p!=0{goto aw
}
c5= *_i32(a,uint32(l1)+4)
ae=c5
goto az
aA:p=base.B2i32(n|U==0)&1
goto g
aB:ab=U
ac=V
ad=bG
goto s
aD:p=0
goto g
aE:p=1
goto g
M:g=0
goto m
N:da= *_i32(a,uint32(l0))
q=bL
bM=da
bN=bL
aF:db= *_i32(a,uint32(q+bM))
dc= *(*int32)(unsafe.Add(a,_consts[56]))
m.T0[dc].(func(*base.Module,int32))(m,db)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
bO= *_i32(a,uint32(l0))
*_i32(a,uint32(bO+q))=0
bP=bN+1
de= *_i32(a,uint32(l0)+4)
if uint32(bP)<uint32(de){q=q+4
bM=bO
bN=bP
goto aF
}
goto O
P:dn=Fn37997(m,ai)
a=m.M
bS=Fn24507(m,l0,8827469,5,ai,dn)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
if bS!=0{R=bS
goto d
}
goto Q
S:R=0
goto d
T:dr= *_i32(a,uint32(l1))
ds= *_i32(a,uint32(dr+i<<2))
c=ds
goto U
V:dt=9293008
s= *_i32(a,uint32(c))
if s==0{goto aG
}
bU=int32(*(*uint8)(unsafe.Add(a,_consts[57])))
if bU!=0{goto aH
}
bZ=s
aI:dx=int32(*_u8(a,uint32(bZ)))
al=base.B2i32(dx==0)
t:if al!=0{goto aJ
}
dL= *_i32(a,uint32(c)+8)
au=dL
goto W
aG:al=base.B2i32(dt|s==0)
goto t
aH:aj=9293009
ak=s
bV=bU
aK:du=int32(*_u8(a,uint32(bV)+uint32(_consts[54])))
dv=int32(*_u8(a,uint32(ak)))
dw=int32(*_u8(a,uint32(dv)+uint32(_consts[54])))
if du!=dw{goto aL
}
bW=1
bX=ak+bW
bY=int32(*_u8(a,uint32(aj)))
if bY!=0{aj=aj+bW
ak=bX
bV=bY
goto aK
}
bZ=bX
goto aI
aL:al=0
goto t
aJ:b0= *_i32(a,uint32(c)+4)
*_i32(a,uint32(b)+28)=b0
t=b0
u:b1=int32(*_u8(a,uint32(t)))
if b1==0{goto h
}
u=t+1
b2=b1
aM:b3=b2&255
switch b3-32{case 0,12:goto aN
case 1,2,3,4,5,6,7,8,9,10,11:goto v
default:}
if b3!=9{goto v
}
aN: *_i32(a,uint32(b)+28)=u
dy=int32(*_u8(a,uint32(u)))
u=u+1
b2=dy
goto aM
aO:dH= *_i32(a,uint32(c))
dI= *_i32(a,uint32(c)+8)
dJ=Fn24507(m,l0,dH,dI,8554746,8)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
d=dJ
goto b
aP:d=0
goto b
h:goto aP
aQ:b4=b+28
v=b+20
am= *_i32(a,uint32(b4))
w=Fn37992(m,am,9510812)
a=m.M
if w!=0{goto aR
}
*_i32(a,uint32(v))=0
*_i32(a,uint32(v)+4)=w
b5=2
aS:if b5!=0{goto h
}
b6=b+20
b7=8554746
b8=Fn37997(m,b7)
a=m.M
dz= *_i32(a,uint32(b6)+4)
if b8==dz{goto aT
}
b9=0
aU:if b9!=0{goto aO
}
dC= *_i32(a,uint32(b)+28)
e=dC
w:ca=int32(*_u8(a,uint32(e)))
switch ca-34{case 0:goto aV
case 1,2,3,4,5,6,7,8,9:goto aW
case 10:t=e
goto u
default:}
if ca==0{t=e
goto u
}
aW:cb=e+1
*_i32(a,uint32(b)+28)=cb
e=cb
goto w
v:goto aQ
aR: *_i32(a,uint32(v))=am
*_i32(a,uint32(b4))=w+am
*_i32(a,uint32(v)+4)=w
b5=0
goto aS
aT:dA= *_i32(a,uint32(b6))
dB=Fn25110(m,dA,b7,b8)
a=m.M
b9=base.B2i32(dB!=0)
goto aU
aV:an=b+28
ao=b+12
cc=102400
cd= *_i32(a,uint32(an))
*_i64(a,uint32(ao))=0
dD=int32(*_u8(a,uint32(cd)))
if dD!=34{goto aX
}
f=cd
j=0
aY:ce=f+1
ap=int32(*_u8(a,uint32(f)+1))
if ap!=92{goto aZ
}
dE=int32(*_u8(a,uint32(f)+2))
if dE==0{aq=j
ar=ce
goto x
}
cf=1
cg=j+cf
if uint32(cc)<uint32(cg){as=cf
goto y
}
aq=cg
ar=f+2
x:ch=1
ci=aq+ch
if uint32(ci)<=uint32(cc){f=ar
j=ci
goto aY
}
as=ch
y:at=as
z:dG= *_i32(a,uint32(b)+28)
if at==0{e=dG
goto w
}
goto h
aX:at=3
goto z
a0:dF= *_i32(a,uint32(an))
*_i32(a,uint32(ao))=dF+1
*_i32(a,uint32(ao)+4)=j
*_i32(a,uint32(an))=f+2
as=0
goto y
aZ:if ap==0{goto a1
}
if ap==34{goto a0
}
aq=j
ar=ce
goto x
a1:at=4
goto z
X:dM=8455890
x= *_i32(a,uint32(c))
cj=4
if x==0{goto a2
}
av=int32(*(*uint8)(unsafe.Add(a,_consts[58])))
if av==0{goto a3
}
aw=8455891
ax=x
ay=cj
ck=av
a4:dN=int32(*_u8(a,uint32(ck)+uint32(_consts[54])))
dO=int32(*_u8(a,uint32(ax)))
dP=int32(*_u8(a,uint32(dO)+uint32(_consts[54])))
if dN!=dP{goto a5
}
cl=1
az=ax+cl
aA=ay-cl
y=int32(*_u8(a,uint32(aw)))
if y==0{aB=az
aC=y
aD=aA
goto A
}
cm=1
if ay!=cm{aw=aw+cm
ax=az
ay=aA
ck=y
goto a4
}
aB=az
aC=y
aD=aA
A:if aD==0{goto a6
}
dQ=int32(*_u8(a,uint32(aC)+uint32(_consts[54])))
dR=int32(*_u8(a,uint32(aB)))
dS=int32(*_u8(a,uint32(dR)+uint32(_consts[54])))
z=base.B2i32(dQ==dS)
i:if z!=0{goto a7
}
dT= *_i32(a,uint32(c)+8)
aE=dT
goto Y
a2:z=base.B2i32(dM|x==0)&1
goto i
a3:aB=x
aC=av
aD=cj
goto A
a5:z=0
goto i
a6:z=1
goto i
a7:d=0
goto b
Z:dU=8986640
A= *_i32(a,uint32(c))
cn=7
if A==0{goto a8
}
aF=int32(*(*uint8)(unsafe.Add(a,_consts[59])))
if aF==0{goto a9
}
aG=8986641
aH=A
aI=cn
co=aF
ba:dV=int32(*_u8(a,uint32(co)+uint32(_consts[54])))
dW=int32(*_u8(a,uint32(aH)))
dX=int32(*_u8(a,uint32(dW)+uint32(_consts[54])))
if dV!=dX{goto bb
}
cp=1
aJ=aH+cp
aK=aI-cp
B=int32(*_u8(a,uint32(aG)))
if B==0{aL=aJ
aM=B
aN=aK
goto B
}
cq=1
if aI!=cq{aG=aG+cq
aH=aJ
aI=aK
co=B
goto ba
}
aL=aJ
aM=B
aN=aK
B:if aN==0{goto bc
}
dY=int32(*_u8(a,uint32(aM)+uint32(_consts[54])))
dZ=int32(*_u8(a,uint32(aL)))
d0=int32(*_u8(a,uint32(dZ)+uint32(_consts[54])))
C=base.B2i32(dY==d0)
j:if C!=0{goto bd
}
d1= *_i32(a,uint32(c)+8)
aO=d1
goto aa
a8:C=base.B2i32(dU|A==0)&1
goto j
a9:aL=A
aM=aF
aN=cn
goto B
bb:C=0
goto j
bc:C=1
goto j
bd:d=0
goto b
ab:F=base.B2i32(d2|D==0)&1
goto e
ac:aV=D
aW=aP
aX=cs
goto q
ae:F=0
goto e
af:F=1
goto e
ag:I=base.B2i32(d9|G==0)&1
goto f
ah:a4=G
a5=aY
a6=cx
goto r
aj:I=0
goto f
ak:I=1
goto f
al:eh=8724331
K= *_i32(a,uint32(c))
cB=16
if K==0{goto be
}
a7=int32(*(*uint8)(unsafe.Add(a,_consts[60])))
if a7==0{goto bf
}
a8=8724332
a9=K
ba=cB
cC=a7
bg:ei=int32(*_u8(a,uint32(cC)+uint32(_consts[54])))
ej=int32(*_u8(a,uint32(a9)))
ek=int32(*_u8(a,uint32(ej)+uint32(_consts[54])))
if ei!=ek{goto bh
}
cD=1
bb=a9+cD
bc=ba-cD
L=int32(*_u8(a,uint32(a8)))
if L==0{bd=bb
be=L
bf=bc
goto C
}
cE=1
if ba!=cE{a8=a8+cE
a9=bb
ba=bc
cC=L
goto bg
}
bd=bb
be=L
bf=bc
C:if bf==0{goto bi
}
el=int32(*_u8(a,uint32(be)+uint32(_consts[54])))
em=int32(*_u8(a,uint32(bd)))
en=int32(*_u8(a,uint32(em)+uint32(_consts[54])))
N=base.B2i32(el==en)
k:if N!=0{goto bj
}
eo= *_i32(a,uint32(c)+8)
bg=eo
goto am
be:N=base.B2i32(eh|K==0)&1
goto k
bf:bd=K
be=a7
bf=cB
goto C
bh:N=0
goto k
bi:N=1
goto k
bj:d=0
goto b
an:ep=8857894
O= *_i32(a,uint32(c))
cF=17
if O==0{goto bk
}
bh=int32(*(*uint8)(unsafe.Add(a,_consts[61])))
if bh==0{goto bl
}
bi=8857895
bj=O
bk=cF
cG=bh
bm:eq=int32(*_u8(a,uint32(cG)+uint32(_consts[54])))
er=int32(*_u8(a,uint32(bj)))
es=int32(*_u8(a,uint32(er)+uint32(_consts[54])))
if eq!=es{goto bn
}
cH=1
bl=bj+cH
bm=bk-cH
P=int32(*_u8(a,uint32(bi)))
if P==0{bn=bl
bo=P
bp=bm
goto D
}
cI=1
if bk!=cI{bi=bi+cI
bj=bl
bk=bm
cG=P
goto bm
}
bn=bl
bo=P
bp=bm
D:if bp==0{goto bo
}
et=int32(*_u8(a,uint32(bo)+uint32(_consts[54])))
eu=int32(*_u8(a,uint32(bn)))
ev=int32(*_u8(a,uint32(eu)+uint32(_consts[54])))
Q=base.B2i32(et==ev)
l:if Q!=0{goto bp
}
ew= *_i32(a,uint32(c)+8)
cJ=ew
goto ao
bk:Q=base.B2i32(ep|O==0)&1
goto l
bl:bn=O
bo=bh
bp=cF
goto D
bn:Q=0
goto l
bo:Q=1
goto l
bp:d=0
goto b
}
func Fn27507(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var df,dg,dh,e,l,f,aL,C,di,aM,dj,aN,aO,ac,dk,x int32
var D,E,p,aP,aQ,dl,aR,aS,dm,aT,aU,dn,do,dp,dq,aV int32
var aW,dr,d,y,aX,q,ds,b,dt,j,aY,du,dv,aZ,k,dw int32
var dx,dy,dz,a0,ad,ae,dA,af,ag,ah,ai,a1,a2,a3,aj,a4 int32
var z,dB,ak,a5,a6,al,a7,a8,a9,F,am,G,ba,bb,dC,dD int32
var g,dE,dF,bc,dG,dH,bd,dI,dJ,be,bf,dK,an,r,bg,dL int32
var ao,ap,aq,ar,bh,bi,bj,bk,bl,bm,dM,dN,dO,dP,bn,dQ int32
var dR,bo,bp,dS,as,s,bq,dT,at,au,av,aw,br,bs,bt,bu int32
var bv,bw,H,dU,bx,by,bz,ax,dV,dW,dX,ay,dY,dZ,bA,az int32
var aA,bB,bC,A,bD,bE,d0,d1,aB,I,bF,bG,d2,bH,d3,bI int32
var bJ,bK,aC,d4,d5,d6,bL,aD,n,c,d7,bM,bN,aE,aF,d8 int32
var bO,aG,aH,d9,ea,B,o,eb,J,bP,ec,bQ,bR,bS,K,aI int32
var L,bT,bU,ed,ee,h,bV,ef,bW,bX,eg,eh,bY,N,ei,ej int32
var bZ,ek,el,b0,b1,em,en,b2,O,eo,ep,b3,eq,t,er,b4 int32
var es,b5,et,eu,b6,b7,ev,ew,ex,b8,b9,ey,ez,ca,P,cb int32
var eA,cc,cd,ce,Q,aJ,R,cf,cg,eB,eC,i,ch,eD,ci,cj int32
var eE,eF,ck,S,eG,eH,cl,eI,eJ,cm,cn,eK,eL,co,T,eM int32
var eN,cp,eO,cq,U,cr,eP,cs,ct,cu,V,aK,W,cv,cw,eQ int32
var eR,u,eS,cx,eT,cy,eU,eV,cz,cA,eW,eX,eY,cB,cC,eZ int32
var e0,cD,e1,cE,e2,cF,cG,cH,cI,X,Y,e3,Z,aa,e4,ab int32
var cJ,v,e5,w,cK,cL,e6,e7,cM,e8,cN,cO,e9,fa,cP,fb int32
var cQ,cR,fc,fd,cS,fe,cT,cU,ff,fg,cV,fh,cW,cX,fi,fj int32
var cY,fk,cZ,c0,fl,fm,c1,fn,c2,c3,fo,fp,c4,fq,c5,c6 int32
var fr,fs,c7,ft,c8,c9,fu,fv,da,fw int32
var db,dc,dd,de,fx,fy,fz,fA,fB,fC,fD,fE,fF,fG int64
_=di
df=m.G0
dg=m.G4
if df-dg<65536{goto p
}
dh=m.G0
e=dh-16
m.G0=e
l=int32(*_u8(a,uint32(l7)+uint32(_consts[62])))
f=int32(uint32(l)>>1)
aL=255
C= *_i32(a,uint32(l0)+uint32(_consts[63]))
di=base.B2i32(C<=l5)
if C<=l5{d=aL
goto b
}
aM= *_i32(a,uint32(l0)+uint32(_consts[64]))
if aM<=l6{d=aL
goto b
}
dj= *_i32(a,uint32(l0)+uint32(_consts[65]))
aN= *_i32(a,uint32(l0)+uint32(_consts[66]))
aO=2
ac=dj+aN*l5<<(uint(aO)%32)+l6<<(uint(aO)%32)
dk= *_i32(a,uint32(ac))
x=int32(*_u8(a,uint32(dk)))
if l7==x{goto q
}
D=int32(*_u8(a,uint32(x)+uint32(_consts[62])))
E=int32(*_u8(a,uint32(x)+uint32(_consts[67])))
p=int32(*_u8(a,uint32(l7)+uint32(_consts[67])))
if uint32(l7)<4{goto h
}
if C<=l5+f{goto h
}
aP=int32(uint32(p)>>1)
if aM<=aP+l6{goto h
}
aQ= *_i32(a,uint32(ac+aP*aN<<2))
if D==l{goto r
}
aS= *_i32(a,uint32(ac+f<<2))
if p==E{goto s
}
aU=3
if D<<1!=l{d=aU
goto b
}
if E<<1!=p{d=aU
goto b
}
dn=int32(*_u8(a,uint32(aQ)))
do=int32(*_u8(a,uint32(dn)+uint32(_consts[62])))
if l==do{goto t
}
dp=int32(*_u8(a,uint32(aS)))
dq=int32(*_u8(a,uint32(dp)+uint32(_consts[67])))
if dq==p{goto u
}
aV=3
v:d=aV
b:y=255
aX=d&y
if aX==y{b=y
goto i
}
switch l7{case 0:q=l7
goto e
case 1,2,4,5,7,8:b=y
goto i
case 3:goto w
case 6:goto x
case 9:goto y
default:}
switch l7-12{case 0:goto z
default:b=y
case 3:goto A
}
i:if C<=l5{goto c
}
dt= *_i32(a,uint32(l0)+uint32(_consts[64]))
if dt<=l6{goto c
}
j=l1+224
aY=int32(uint32(l)>>2)
du= *_i32(a,uint32(l0)+uint32(_consts[69]))
dv=int32(*_u8(a,uint32(du)+77))
if dv!=0{goto B
}
aZ=3
C:k=0
D:if k==aZ{goto E
}
H=l0+257600+k*44
dU= *_i32(a,uint32(H))
if dU==0{goto j
}
bx=e+12
by=e+8
bz=e+4
ax= *_i32(a,uint32(l0)+uint32(_consts[69]))
dV=int32(*_u8(a,uint32(ax)+28))
if l7!=dV{goto k
}
dW=int32(*_u8(a,uint32(l7)+uint32(_consts[70])))
dX=int32(*_u8(a,uint32(l7)+uint32(_consts[71])))
ay=l0+243744+k*44
if k<=0{goto F
}
dY= *_i32(a,uint32(ax)+96)
dZ= *_i32(a,uint32(ax)+100)
if dZ!=0{goto G
}
bA=2
H:az=base.B2i32(dY!=0)
aA=bA
I:bB= *_i32(a,uint32(ay)+uint32(_consts[72]))
bC= *_i32(a,uint32(ay)+uint32(_consts[73]))
A= *_i32(a,uint32(ay)+uint32(_consts[74]))
bD= *_i32(a,uint32(l0)+uint32(_consts[75]))
bE= *_i32(a,uint32(l0)+uint32(_consts[76]))
d0=base.B2i32(bD==bE)
if d0==0{goto J
}
aB=int32(base.Ui32(int32(4))>>(uint(az)%32))
K:if bD==bE{goto L
}
I=A<<3
M:bF=1
bG=I-bF
d2=base.I32_div_s(l6*aB+bG,I)
*_i32(a,uint32(bx))=d2
bH=A-bF
d3=base.I32_div_s(int32(int64(l5<<(uint(aA)%32))+int64(bH)),A)
*_i32(a,uint32(bz))=d3
bI=base.I32_div_s(aB*(l6+dW)+bG,I)
if bI<bC{goto N
}
bJ=bC
O: *_i32(a,uint32(by))=bJ
bK=base.I32_div_s(int32(int64((l5+dX)<<(uint(aA)%32))+int64(bH)),A)
if bK<bB{goto P
}
aC=bB
Q: *_i32(a,uint32(e))=aC
d4= *_i32(a,uint32(bx))
d5= *_i32(a,uint32(by))
if d5<=d4{goto k
}
d6= *_i32(a,uint32(bz))
bL=base.B2i32(d6<aC)
R:if bL==0{goto j
}
if k!=0{goto S
}
aD=7
T:n=l1+4624+k*12
c=l1+4528+k<<5
d7= *_i32(a,uint32(H)+16)
bM=d7<<6
bN= *_i32(a,uint32(e)+4)
aE=bM*bN
aF=bN
U:d8= *_i32(a,uint32(e))
if d8<=aF{goto j
}
bO= *_i32(a,uint32(e)+12)
aG=bO
aH=bO<<6
V:d9= *_i32(a,uint32(e)+8)
if d9<=aG{goto W
}
ea= *_i32(a,uint32(H)+20)
B=ea+aE+aH
o= *_i32(a,uint32(B))
eb= *_i32(a,uint32(H))
switch eb-1{case 0:goto X
case 1:goto Y
case 2:goto Z
default:}
d:aG=aG+1
aH=aH- -64
goto V
p:base.Wasm_trap_unreachable()
for{}
q:d=0
goto b
h:if uint32(D)<uint32(l){goto aa
}
aW=0
ab:dr=int32(*_u8(a,uint32(base.B2i32(uint32(E)<uint32(p))|aW)+uint32(_consts[68])))
d=dr
goto b
r:if p==E<<2{goto ac
}
dl=int32(*_u8(a,uint32(aQ)))
if dl==x{goto ad
}
aR=5
ae:d=aR
goto b
ac:d=8
goto b
ad:aR=1
goto ae
s:if l==D<<2{goto af
}
dm=int32(*_u8(a,uint32(aS)))
if dm==x{goto ag
}
aT=7
ah:d=aT
goto b
af:d=9
goto b
ag:aT=2
goto ah
t:d=4
goto b
u:aV=6
goto v
aa:aW=2
goto ab
e:ds=int32(*_u8(a,uint32(aX*6+q)+uint32(_consts[77])))
b=ds
goto i
A:q=5
goto e
z:q=4
goto e
y:q=3
goto e
x:q=2
goto e
w:q=1
goto e
c:m.G0=e+16
return
B:aZ=1
goto C
a:if uint32(l7)<3{goto c
}
ab=int32(uint32(l)>>1)
cJ=255
switch l7{case 0:v=l7
goto f
case 1,2,4,5,7,8:w=cJ
goto l
case 3:goto ai
case 6:goto aj
case 9:goto ak
default:}
switch l7-12{case 0:goto al
default:w=cJ
case 3:goto am
}
l:switch d&255{case 0,1,2,8,9:goto m
case 3:goto an
case 4:goto ao
case 5:goto ap
case 6:goto aq
case 7:goto ar
default:goto c
}
as:Fn27518(m,l0,l1,l2,l3,l4,l5,l6)
a=m.M
goto a
at:Z=0
aa=l6
au:if Z==4{goto a
}
if Z!=0{goto av
}
aw:Fn27518(m,l0,l1,l2,l3,l4,l5,aa)
a=m.M
Z=Z+1
aa=aa+aY
goto au
ax:X=0
Y=l5
ay:if X==4{goto a
}
if X!=0{goto az
}
aA:Fn27518(m,l0,l1,l2,l3,l4,Y,l6)
a=m.M
X=X+1
Y=Y+aY
goto ay
aB:Fn27518(m,l0,l1,l2,l3,l4,l5,l6)
a=m.M
cI=l6+f
Fn27518(m,l0,l1,l2,l3,l4,l5,cI)
a=m.M
Fn27518(m,l0,l1,l2,l3,l4,l5+f,cI)
a=m.M
goto a
aC:Fn27518(m,l0,l1,l2,l3,l4,l5,l6)
a=m.M
Fn27518(m,l0,l1,l2,l3,l4,l5+f,l6)
a=m.M
Fn27518(m,l0,l1,l2,l3,l4,l5,l6+f)
a=m.M
goto a
aD:Fn27518(m,l0,l1,l2,l3,l4,l5,l6)
a=m.M
cH=l5+f
Fn27518(m,l0,l1,l2,l3,l4,cH,l6)
a=m.M
Fn27518(m,l0,l1,l2,l3,l4,cH,l6+f)
a=m.M
goto a
aE:Fn27518(m,l0,l1,l2,l3,l4,l5,l6)
a=m.M
Fn27518(m,l0,l1,l2,l3,l4,l5,l6+f)
a=m.M
Fn27518(m,l0,l1,l2,l3,l4,l5+f,l6)
a=m.M
goto a
aF:Fn27507(m,l0,l1,l2,l3,l4,l5,l6,b)
a=m.M
cF=l6+f
Fn27507(m,l0,l1,l2,l3,l4,l5,cF,b)
a=m.M
cG=l5+f
Fn27507(m,l0,l1,l2,l3,l4,cG,l6,b)
a=m.M
Fn27507(m,l0,l1,l2,l3,l4,cG,cF,b)
a=m.M
goto a
aG:Fn27518(m,l0,l1,l2,l3,l4,l5,l6)
a=m.M
cE=l6+f
e2= *_i32(a,uint32(l0)+uint32(_consts[64]))
if e2<=cE{goto a
}
Fn27518(m,l0,l1,l2,l3,l4,l5,cE)
a=m.M
goto a
aH:Fn27518(m,l0,l1,l2,l3,l4,l5,l6)
a=m.M
cD=l5+f
e1= *_i32(a,uint32(l0)+uint32(_consts[63]))
if e1<=cD{goto a
}
Fn27518(m,l0,l1,l2,l3,l4,cD,l6)
a=m.M
goto a
E:if uint32(l7)<3{goto g
}
dw=int32(*_u8(a,uint32(l7)+uint32(_consts[78])))
dx= *_i32(a,uint32(l1)+uint32(_consts[79]))
dy=int32(*_i8(a,uint32(dx+l6)))
dz=int32(*_i8(a,uint32(l1+l5&31)+uint32(_consts[80])))
a0= *_i32(a,uint32(l1)+uint32(_consts[81]))
ad=l5+f
ae= *_i32(a,uint32(l0)+uint32(_consts[63]))
dA=base.B2i32(ad<ae)
af= *_i32(a,uint32(l0)+uint32(_consts[64]))
ag=l6+f
if base.B2i32(dA==0)&base.B2i32(af<=ag)!=0{goto g
}
ah=1
ai=dw-ah
a1=2
a2=int32(uint32(dy)>>(uint(ai)%32))&ah|int32(uint32(dz)>>(uint(ai)%32))<<(uint(ah)%32)&a1|ai<<(uint(a1)%32)
if ae<=ad{goto n
}
if af<=ag{goto n
}
a3=d&255
aj=a0+a2*22+13618
if l7==15{goto aI
}
a4=10
aJ:if l7==3{goto aK
}
z=a4
aL:Fn27472(m,l3+16,a3,aj,z)
a=m.M
dB=int32(*_u8(a,uint32(l3)+48))
if dB!=0{goto aM
}
g:switch d&255{case 0:goto as
case 1:goto aH
case 2:goto aG
case 3:goto aF
case 4:goto aE
case 5:goto aD
case 6:goto aC
case 7:goto aB
case 8:goto ax
case 9:goto at
default:goto a
}
n:g=a0+a2*22
if ad<ae{goto o
}
if af<=ag{goto o
}
dE=int32(*_u16(a,uint32(g)+uint32(_consts[82])))
dF=int32(*_u16(a,uint32(g)+uint32(_consts[83])))
bc=int32(*_u16(a,uint32(g)+uint32(_consts[84])))
dG=int32(*_u16(a,uint32(g)+uint32(_consts[85])))
dH=int32(*_u16(a,uint32(g)+uint32(_consts[86])))
bd=dE+(dF+(bc-dG)-(bc+dH))-32768
if l7!=15{goto aN
}
be=bd
aO:bf=0
*_u16(a,uint32(e)+14)=uint16(bf)
dK= -32768-be
*_u16(a,uint32(e)+12)=uint16(dK)
an=l3+16
r=base.B2i32(d&255==3)
bg=e+12
if r<=bf{goto aP
}
dL=int32(*_u16(a,uint32(bg+r<<1-2)))
ao=dL
aQ:ap=1
aq=int32(*_u16(a,uint32(an)+24))
ar=int32(uint32(aq)>>8)
bh=int32(*_u16(a,uint32(bg+r<<(uint(ap)%32))))
db= *_i64(a,uint32(an)+16)
if uint32(ao)<=32767{goto aR
}
bm=(r-ap)<<2+aq-int32(uint32(ar*int32(uint32(bh)>>6))>>1)
dc=db
aS:Fn27470(m,an,dc,bm)
a=m.M
goto g
aI:a4=8
goto aJ
aK:z=4
goto aL
aM:ak=1
a5=z-ak
if a5<=ak{goto aT
}
a6=a5
aU:al=aj+z<<1
a7=int32(*_u16(a,uint32(al)))
a8=4
a9=int32(uint32(a7)>>(uint(a8)%32))+base.B2i32(3<z)+a8
F=aj
am=0
aV:G=int32(*_u16(a,uint32(F)))
if am<base.I32_extend8_s(a3){goto aW
}
ba=G-int32(uint32(G)>>(uint(a9)%32))
aX: *_u16(a,uint32(F))=uint16(ba)
bb=am+1
if a6!=bb{F=F+2
am=bb
goto aV
}
dC=int32(*_u16(a,uint32(al)))
dD=dC+base.B2i32(uint32(a7)<32)
*_u16(a,uint32(al))=uint16(dD)
goto g
aT:a6=ak
goto aU
aW:ba=G+(32768-G)>>(uint(a9)%32)
goto aX
o:dM=int32(*_u16(a,uint32(g)+uint32(_consts[87])))
dN=int32(*_u16(a,uint32(g)+uint32(_consts[85])))
dO=int32(*_u16(a,uint32(g)+uint32(_consts[88])))
dP=int32(*_u16(a,uint32(g)+uint32(_consts[84])))
bn=dM+(dN-dO^ -32768-dP)
if l7!=15{goto aY
}
bo=bn
aZ:bp=0
*_u16(a,uint32(e)+14)=uint16(bp)
dS= -32768-bo
*_u16(a,uint32(e)+12)=uint16(dS)
as=l3+16
s=base.B2i32(d&255==3)
bq=e+12
if s<=bp{goto a0
}
dT=int32(*_u16(a,uint32(bq+s<<1-2)))
at=dT
a1:au=1
av=int32(*_u16(a,uint32(as)+24))
aw=int32(uint32(av)>>8)
br=int32(*_u16(a,uint32(bq+s<<(uint(au)%32))))
dd= *_i64(a,uint32(as)+16)
if uint32(at)<=32767{goto a2
}
bw=(s-au)<<2+av-int32(uint32(aw*int32(uint32(br)>>6))>>1)
de=dd
a3:Fn27470(m,as,de,bw)
a=m.M
goto g
aN:dI=int32(*_u16(a,uint32(g)+uint32(_consts[89])))
dJ=int32(*_u16(a,uint32(g)+uint32(_consts[90])))
be=dI+(bd-dJ)
goto aO
aP:ao=32768
goto aQ
aR:bi=2
bj=6
bk=1
bl=(2-r)<<(uint(bi)%32)+int32(uint32(ar*int32(uint32(ao)>>(uint(bj)%32)))>>(uint(bk)%32))
bm=(r-ap)<<(uint(bi)%32)-int32(uint32(ar*int32(uint32(bh)>>(uint(bj)%32)))>>(uint(bk)%32))+bl
dc=db+base.I64_extend_i32_u(aq-bl)
goto aS
aY:dQ=int32(*_u16(a,uint32(g)+uint32(_consts[90])))
dR=int32(*_u16(a,uint32(g)+uint32(_consts[82])))
bo=dQ+(bn-dR)
goto aZ
a0:at=32768
goto a1
a2:bs=2
bt=6
bu=1
bv=(2-s)<<(uint(bs)%32)+int32(uint32(aw*int32(uint32(at)>>(uint(bt)%32)))>>(uint(bu)%32))
bw=(s-au)<<(uint(bs)%32)-int32(uint32(aw*int32(uint32(br)>>(uint(bt)%32)))>>(uint(bu)%32))+bv
de=dd+base.I64_extend_i32_u(av-bv)
goto a3
j:k=k+1
goto D
k:bL=0
goto R
F:az=0
aA=2
goto I
G:bA=1
goto H
J:d1=int32(*_u8(a,uint32(l0)+uint32(_consts[91])))
aB=d1<<(uint(2-az)%32)
goto K
L:I=A
goto M
N:bJ=bI
goto O
P:aC=bK
goto Q
S:aD=5
goto T
W:aE=aE+bM
aF=aF+1
goto U
Y:cq=base.B2i32(o!=0)
U= *_i32(a,uint32(l1)+uint32(_consts[81]))
cr=U+12720
Fn27472(m,l3+16,cq,cr,2)
a=m.M
eP=int32(*_u8(a,uint32(l3)+48))
if eP!=0{goto a4
}
a5:if o==0{goto d
}
u=B+48
eS= *_i32(a,uint32(u))
cx=4
Fn27486(m,l3,eS,cx)
a=m.M
eT= *_i32(a,uint32(u))
cy=eT<<(uint(cx)%32)
eU= *_i32(a,uint32(cy)+uint32(_consts[92]))
if eU!=0{goto a6
}
a7:eY=int32(*_u16(a,uint32(n)+8))
cB=32
cC=65535
eZ=int32(*_u16(a,uint32(u)+8))
Fn27484(m,l3,128,4,(eY+cB)&cC,(eZ+cB)&cC)
a=m.M
a8:e0= *_i32(a,uint32(u)+8)
*_i32(a,uint32(n)+8)=e0
fG= *_i64(a,uint32(u))
*_i64(a,uint32(n))=fG
goto d
X:ca=base.B2i32(o!=0)
P= *_i32(a,uint32(l1)+uint32(_consts[81]))
cb=P+12714
Fn27472(m,l3+16,ca,cb,2)
a=m.M
eA=int32(*_u8(a,uint32(l3)+48))
if eA!=0{goto a9
}
ba:if o==0{goto d
}
i=B+16
ch=base.B2i32(aD!=7)
if ch==0{goto bb
}
bc:eF=int32(*_u16(a,uint32(c)+2))
ck=23
S=65535
eG=int32(*_u16(a,uint32(i)+2))
Fn27484(m,l3,32,2,(eF+ck)&S,(eG+ck)&S)
a=m.M
eH=int32(*_u16(a,uint32(c)+4))
cl=17
eI=int32(*_u16(a,uint32(i)+4))
Fn27484(m,l3,64,3,(eH+cl)&S,(eI+cl)&S)
a=m.M
if ch==0{goto bd
}
be:eL=int32(*_u16(a,uint32(c)+18))
co=23
T=65535
eM=int32(*_u16(a,uint32(i)+18))
Fn27484(m,l3,32,2,(eL+co)&T,(eM+co)&T)
a=m.M
eN=int32(*_u16(a,uint32(c)+20))
cp=17
eO=int32(*_u16(a,uint32(i)+20))
Fn27484(m,l3,64,3,(eN+cp)&T,(eO+cp)&T)
a=m.M
fC= *_i64(a,uint32(i)+24)
*_i64(a,uint32(c)+24)=fC
fD= *_i64(a,uint32(i)+16)
*_i64(a,uint32(c)+16)=fD
fE= *_i64(a,uint32(i)+8)
*_i64(a,uint32(c)+8)=fE
fF= *_i64(a,uint32(i))
*_i64(a,uint32(c))=fF
goto d
Z:J= *_i32(a,uint32(l1)+uint32(_consts[81]))
bP=J+12706
Fn27472(m,l3+16,o,bP,3)
a=m.M
ec=int32(*_u8(a,uint32(l3)+48))
if ec!=0{goto bf
}
bg:switch o-1{case 0:goto bh
case 1:goto bi
default:goto d
}
bf:bQ=int32(*_u16(a,uint32(J)+uint32(_consts[93])))
bR=4
bS=int32(uint32(bQ)>>(uint(bR)%32))+bR
K=bP
aI=0
bj:L=int32(*_u16(a,uint32(K)))
if aI<base.I32_extend8_s(o){goto bk
}
bT=L-int32(uint32(L)>>(uint(bS)%32))
bl: *_u16(a,uint32(K))=uint16(bT)
bU=aI+1
if 2!=bU{K=K+2
aI=bU
goto bj
}
ed=int32(*_u16(a,uint32(J)+uint32(_consts[93])))
ee=ed+base.B2i32(uint32(bQ)<32)
*_u16(a,uint32(J)+uint32(_consts[93]))=uint16(ee)
goto bg
bk:bT=L+(32768-L)>>(uint(bS)%32)
goto bl
bi:t=B+48
er= *_i32(a,uint32(t))
b4=4
Fn27486(m,l3,er,b4)
a=m.M
es= *_i32(a,uint32(t))
b5=es<<(uint(b4)%32)
et= *_i32(a,uint32(b5)+uint32(_consts[92]))
if et!=0{goto bm
}
bn:ex=int32(*_u16(a,uint32(n)+8))
b8=32
b9=65535
ey=int32(*_u16(a,uint32(t)+8))
Fn27484(m,l3,128,4,(ex+b8)&b9,(ey+b8)&b9)
a=m.M
bo:ez= *_i32(a,uint32(t)+8)
*_i32(a,uint32(n)+8)=ez
fB= *_i64(a,uint32(t))
*_i64(a,uint32(n))=fB
goto d
bh:h=B+16
bV=base.B2i32(aD!=7)
if bV==0{goto bp
}
bq:eh=int32(*_u16(a,uint32(c)+2))
bY=23
N=65535
ei=int32(*_u16(a,uint32(h)+2))
Fn27484(m,l3,32,2,(eh+bY)&N,(ei+bY)&N)
a=m.M
ej=int32(*_u16(a,uint32(c)+4))
bZ=17
ek=int32(*_u16(a,uint32(h)+4))
Fn27484(m,l3,64,3,(ej+bZ)&N,(ek+bZ)&N)
a=m.M
if bV==0{goto br
}
bs:en=int32(*_u16(a,uint32(c)+18))
b2=23
O=65535
eo=int32(*_u16(a,uint32(h)+18))
Fn27484(m,l3,32,2,(en+b2)&O,(eo+b2)&O)
a=m.M
ep=int32(*_u16(a,uint32(c)+20))
b3=17
eq=int32(*_u16(a,uint32(h)+20))
Fn27484(m,l3,64,3,(ep+b3)&O,(eq+b3)&O)
a=m.M
fx= *_i64(a,uint32(h)+24)
*_i64(a,uint32(c)+24)=fx
fy= *_i64(a,uint32(h)+16)
*_i64(a,uint32(c)+16)=fy
fz= *_i64(a,uint32(h)+8)
*_i64(a,uint32(c)+8)=fz
fA= *_i64(a,uint32(h))
*_i64(a,uint32(c))=fA
goto d
bp:ef=int32(*_u16(a,uint32(c)))
bW=5
bX=65535
eg=int32(*_u16(a,uint32(h)))
Fn27484(m,l3,16,1,(ef+bW)&bX,(eg+bW)&bX)
a=m.M
goto bq
br:el=int32(*_u16(a,uint32(c)+16))
b0=5
b1=65535
em=int32(*_u16(a,uint32(h)+16))
Fn27484(m,l3,16,1,(el+b0)&b1,(em+b0)&b1)
a=m.M
goto bs
bm:eu=int32(*_u16(a,uint32(n)+4))
b6=96
b7=65535
ev=int32(*_u16(a,uint32(t)+4))
Fn27484(m,l3,128,4,(eu+b6)&b7,(ev+b6)&b7)
a=m.M
ew= *_i32(a,uint32(b5)+uint32(_consts[94]))
if ew==0{goto bo
}
goto bn
a9:cc=4
cd=int32(*_u16(a,uint32(P)+uint32(_consts[95])))
ce=int32(uint32(cd)>>(uint(cc)%32))+cc
Q=cb
aJ=0
bt:R=int32(*_u16(a,uint32(Q)))
if aJ<base.I32_extend8_s(ca){goto bu
}
cf=R-int32(uint32(R)>>(uint(ce)%32))
bv: *_u16(a,uint32(Q))=uint16(cf)
cg=aJ+1
if 1!=cg{Q=Q+2
aJ=cg
goto bt
}
eB=int32(*_u16(a,uint32(P)+uint32(_consts[95])))
eC=eB+base.B2i32(uint32(cd)<32)
*_u16(a,uint32(P)+uint32(_consts[95]))=uint16(eC)
goto ba
bu:cf=R+(32768-R)>>(uint(ce)%32)
goto bv
bb:eD=int32(*_u16(a,uint32(c)))
ci=5
cj=65535
eE=int32(*_u16(a,uint32(i)))
Fn27484(m,l3,16,1,(eD+ci)&cj,(eE+ci)&cj)
a=m.M
goto bc
bd:eJ=int32(*_u16(a,uint32(c)+16))
cm=5
cn=65535
eK=int32(*_u16(a,uint32(i)+16))
Fn27484(m,l3,16,1,(eJ+cm)&cn,(eK+cm)&cn)
a=m.M
goto be
a4:cs=4
ct=int32(*_u16(a,uint32(U)+uint32(_consts[96])))
cu=int32(uint32(ct)>>(uint(cs)%32))+cs
V=cr
aK=0
bw:W=int32(*_u16(a,uint32(V)))
if aK<base.I32_extend8_s(cq){goto bx
}
cv=W-int32(uint32(W)>>(uint(cu)%32))
by: *_u16(a,uint32(V))=uint16(cv)
cw=aK+1
if 1!=cw{V=V+2
aK=cw
goto bw
}
eQ=int32(*_u16(a,uint32(U)+uint32(_consts[96])))
eR=eQ+base.B2i32(uint32(ct)<32)
*_u16(a,uint32(U)+uint32(_consts[96]))=uint16(eR)
goto a5
bx:cv=W+(32768-W)>>(uint(cu)%32)
goto by
a6:eV=int32(*_u16(a,uint32(n)+4))
cz=96
cA=65535
eW=int32(*_u16(a,uint32(u)+4))
Fn27484(m,l3,128,4,(eV+cz)&cA,(eW+cz)&cA)
a=m.M
eX= *_i32(a,uint32(cy)+uint32(_consts[94]))
if eX==0{goto a8
}
goto a7
az:e3= *_i32(a,uint32(l0)+uint32(_consts[63]))
if e3<=Y{goto a
}
goto aA
av:e4= *_i32(a,uint32(l0)+uint32(_consts[64]))
if e4<=aa{goto a
}
goto aw
f:e5=int32(*_u8(a,uint32(v)+uint32(_consts[97])))
w=e5
goto l
am:v=5
goto f
al:v=4
goto f
ak:v=3
goto f
aj:v=2
goto f
ai:v=1
goto f
ar:c5=b<<1
c6=int32(*_u8(a,uint32(b)+uint32(_consts[62])))
if c6!=0{goto bz
}
bA:c7=int32(*_u8(a,uint32(b)+uint32(_consts[67])))
if c7!=0{goto bB
}
bC:c8=w<<1
c9=int32(*_u8(a,uint32(b)+uint32(_consts[62])))
if c9!=0{goto bD
}
bE:da=int32(*_u8(a,uint32(b)+uint32(_consts[67])))
if da!=0{goto bF
}
bG:goto c
aq:cZ=w<<1
c0=int32(*_u8(a,uint32(b)+uint32(_consts[62])))
if c0!=0{goto bH
}
bI:c1=int32(*_u8(a,uint32(b)+uint32(_consts[67])))
if c1!=0{goto bJ
}
bK:c2=b<<1
c3=int32(*_u8(a,uint32(b)+uint32(_consts[62])))
if c3!=0{goto bL
}
bM:c4=int32(*_u8(a,uint32(b)+uint32(_consts[67])))
if c4!=0{goto bN
}
bO:goto c
ap:cT=b<<1
cU=int32(*_u8(a,uint32(b)+uint32(_consts[62])))
if cU!=0{goto bP
}
bQ:cV=int32(*_u8(a,uint32(b)+uint32(_consts[67])))
if cV!=0{goto bR
}
bS:cW=w<<1
cX=int32(*_u8(a,uint32(b)+uint32(_consts[62])))
if cX!=0{goto bT
}
bU:cY=int32(*_u8(a,uint32(b)+uint32(_consts[67])))
if cY!=0{goto bV
}
bW:goto c
ao:cN=w<<1
cO=int32(*_u8(a,uint32(b)+uint32(_consts[62])))
if cO!=0{goto bX
}
bY:cP=int32(*_u8(a,uint32(b)+uint32(_consts[67])))
if cP!=0{goto bZ
}
b0:cQ=b<<1
cR=int32(*_u8(a,uint32(b)+uint32(_consts[62])))
if cR!=0{goto b1
}
b2:cS=int32(*_u8(a,uint32(b)+uint32(_consts[67])))
if cS!=0{goto b3
}
b4:goto c
m:cK=b<<1
cL=int32(*_u8(a,uint32(l7)+uint32(_consts[62])))
if cL!=0{goto b5
}
b6:cM=int32(*_u8(a,uint32(l7)+uint32(_consts[67])))
if cM!=0{goto b7
}
b8:goto c
an:if l7!=3{goto c
}
goto m
b5:e6= *_i32(a,uint32(l1)+uint32(_consts[79]))
e7=int32(*_u8(a,uint32(cK)+uint32(_consts[98])))
base.MemoryFill(m,e6+l6,e7,cL)
goto b6
b7:e8=int32(*_u8(a,uint32(cK)+uint32(_consts[99])))
base.MemoryFill(m,j+l5&31+4220,e8,cM)
goto b8
bX:e9= *_i32(a,uint32(l1)+uint32(_consts[79]))
fa=int32(*_u8(a,uint32(cN)+uint32(_consts[98])))
base.MemoryFill(m,e9+l6,fa,cO)
goto bY
bZ:fb=int32(*_u8(a,uint32(cN)+uint32(_consts[99])))
base.MemoryFill(m,j+l5&31+4220,fb,cP)
goto b0
b1:fc= *_i32(a,uint32(l1)+uint32(_consts[79]))
fd=int32(*_u8(a,uint32(cQ)+uint32(_consts[98])))
base.MemoryFill(m,fc+l6,fd,cR)
goto b2
b3:fe=int32(*_u8(a,uint32(cQ)+uint32(_consts[99])))
base.MemoryFill(m,j+(l5+ab)&31+4220,fe,cS)
goto b4
bP:ff= *_i32(a,uint32(l1)+uint32(_consts[79]))
fg=int32(*_u8(a,uint32(cT)+uint32(_consts[98])))
base.MemoryFill(m,ff+l6,fg,cU)
goto bQ
bR:fh=int32(*_u8(a,uint32(cT)+uint32(_consts[99])))
base.MemoryFill(m,j+l5&31+4220,fh,cV)
goto bS
bT:fi= *_i32(a,uint32(l1)+uint32(_consts[79]))
fj=int32(*_u8(a,uint32(cW)+uint32(_consts[98])))
base.MemoryFill(m,fi+l6,fj,cX)
goto bU
bV:fk=int32(*_u8(a,uint32(cW)+uint32(_consts[99])))
base.MemoryFill(m,j+(l5+ab)&31+4220,fk,cY)
goto bW
bH:fl= *_i32(a,uint32(l1)+uint32(_consts[79]))
fm=int32(*_u8(a,uint32(cZ)+uint32(_consts[98])))
base.MemoryFill(m,fl+l6,fm,c0)
goto bI
bJ:fn=int32(*_u8(a,uint32(cZ)+uint32(_consts[99])))
base.MemoryFill(m,j+l5&31+4220,fn,c1)
goto bK
bL:fo= *_i32(a,uint32(l1)+uint32(_consts[79]))
fp=int32(*_u8(a,uint32(c2)+uint32(_consts[98])))
base.MemoryFill(m,fo+(l6+ab),fp,c3)
goto bM
bN:fq=int32(*_u8(a,uint32(c2)+uint32(_consts[99])))
base.MemoryFill(m,j+l5&31+4220,fq,c4)
goto bO
bz:fr= *_i32(a,uint32(l1)+uint32(_consts[79]))
fs=int32(*_u8(a,uint32(c5)+uint32(_consts[98])))
base.MemoryFill(m,fr+l6,fs,c6)
goto bA
bB:ft=int32(*_u8(a,uint32(c5)+uint32(_consts[99])))
base.MemoryFill(m,j+l5&31+4220,ft,c7)
goto bC
bD:fu= *_i32(a,uint32(l1)+uint32(_consts[79]))
fv=int32(*_u8(a,uint32(c8)+uint32(_consts[98])))
base.MemoryFill(m,fu+(l6+ab),fv,c9)
goto bE
bF:fw=int32(*_u8(a,uint32(c8)+uint32(_consts[99])))
base.MemoryFill(m,j+l5&31+4220,fw,da)
goto bG
}
func Fn29458(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var aa,bH,b,L,N,e,bI,dc,p,dd,de,df,dg,dh,di,bJ int32
var bK,O,ab,bL,w,P,ac,Q,x,bM,bN,bO,ad,bP,bQ,bR int32
var bS,bT,bU,ae,af,ag,ah,ai,aj,bV,ak,dj,bW,bX,al,dk int32
var bY,bZ,b0,dl,c,R,am,dm,an,y,S,b1,b2,ao,ap,b3 int32
var dn,do,dp,dq,aq,b4,dr,b5,ar,as,b6,b7,T,at,b8,au int32
var b9,ca,av,cb,aw,cc,cd,ce,d,ds,dt,cf,cg,ch,ci,ax int32
var ay,U,V,W,az,f,cj,q,ck,r,z,g,h,du,dv,cl int32
var cm,cn,aA,aB,aC,aD,dw,co,aE,aF,aG,aH,dx,aI,aJ,aK int32
var aL,dy,cp,cq,aM,aN,aO,aP,dz,aQ,aR,aS,aT,dA,aU,aV int32
var aW,aX,dB,aY,cr,aZ,a0,a1,a2,dC,a3,cs,a4,a5,a6,a7 int32
var dD,ct,X,A,cu,Y,a8,a9,k,dE,ba,s,Z,cv,cw,bb int32
var l,bc,dF,dG,cx,dH,dI,cy,dJ,dK,dL,i,B,j,C,dM int32
var cz,D,E,cA,bd,cB,cC,cD,be,bf,bg,F,dN,dO,cE,dP int32
var dQ,cF,dR,bh,cG,cH,cI,bi,bj,bk,G,dS,dT,cJ,t,H int32
var cK,bl,cL,bm,cM,cN,cO,dU,dV,cP,cQ,dW,dX,n,cR,bn int32
var cS,cT,cU,bo,bp,bq,I,dY,dZ,cV,cW,d0,d1,cX,d2,u int32
var J,cY,br,cZ,bs,c0,c1,c2,d3,d4,c3,c4,d5,d6,o,c5 int32
var bt,c6,c7,c8,bu,bv,bw,K,d7,d8,c9,d9,ea,da,eb,ec int32
var ed,ee,ef,db,eg,eh int32
var ei,bx,by,bz,bA,bB,bC,bD,bE,bF,bG,ej,v,ek int64
aa=0
bH=m.G0
b=(bH-74944)& -32
m.G0=b
L= *_i32(a,uint32(l0)+4028)
N= *_i32(a,uint32(l0))
e= *_i32(a,uint32(l0)+4)
bI=1024
base.MemoryFill(m,b+1088,aa,bI)
base.MemoryFill(m,b- -64,aa,bI)
dc= *_i32(a,uint32(e)+36)
p=l1<<4
dd= *_i32(a,uint32(e)+44)
de= *_i32(a,uint32(dc+p*dd<<2+l2<<6))
df= *_i32(a,uint32(e)+16)
dg= *_i32(a,uint32(e)+12)
dh= *_i32(a,uint32(N)+40)
*_i32(a,uint32(b)+52)=dh
ei= *_i64(a,uint32(N)+44)
*_i64(a,uint32(b)+56)=ei
di= *_i32(a,uint32(N)+32)
*_i32(a,uint32(b)+40)=di
bJ= *_i32(a,uint32(N)+36)
*_i32(a,uint32(b)+48)=bJ
*_i32(a,uint32(b)+44)=bJ
bK=16
O=dg-p
if bK<=O{goto p
}
ab=O
q:bL=16
w=l2<<4
P=df-w
if bL<=P{goto r
}
ac=P
s:Q=b+4752
x=int32(*_u8(a,uint32(de)))
if 2<uint32((x-13)&255){goto t
}
bN=14
if x&bN!=bN{bR=1
bS=ac
goto h
}
bO=32
if bO<=P{goto u
}
ad=P
v:bP=2
bQ=13
if x&bQ==bQ{bR=bP
bS=ad
goto h
}
ae=x
af=bP
ag=ab
ah=ad
ai=1
i:aj=ae&255
bV=0
if aj&253==13{goto w
}
ak=16
x:dj= *_i32(a,uint32(e)+12)
bW=dj-p
if ak<bW{goto y
}
bX=bW
z:if aj&254==14{goto A
}
al=16
B:dk= *_i32(a,uint32(e)+16)
bY=dk-w
if al<bY{goto C
}
bZ=bY
D:b0=2
dl= *_i32(a,uint32(e)+36)
c=bV
R=bV
am=p<<(uint(b0)%32)
E:if R<bX{goto F
}
ar= *_i32(a,uint32(l0)+uint32(_consts[100]))
as= *_i32(a,uint32(l0)+uint32(_consts[101]))
b6=0
*_i32(a,uint32(b)+36)=b6
if l1!=0{goto G
}
b7=b6
H:if l2!=0{goto I
}
T=0
J:at=l2+af
b8=base.B2i32(ar==at)
au=l1+ai
b9=base.B2i32(as==au)
if ar==at{goto K
}
ca=8
L:if l1!=0{goto M
}
av=0
N:if as==au{goto O
}
cb=2
P:aw=0
cc=base.B2i32(l1==aw)|b8
cd=l0+4112
ce=l3<<9
d=aa
Q:ds= *_i32(a,uint32(l0)+4040)
if ds<=d{goto j
}
if l4<=aw{goto k
}
if d==0{goto k
}
dt= *_i32(a,uint32(cd+d<<2))
cf=dt+l3<<9
*_i64(a,uint32(cf))=0
cg=1
ch= *_i32(a,uint32(l0)+4024)
if ch<=cg{goto R
}
ci=ch
S:ax=ci-1
ay=cf+8
T:if ax==0{goto j
}
*_i64(a,uint32(ay))=1
ax=ax-1
ay=ay+8
goto T
p:ab=bK
goto q
r:ac=bL
goto s
t:bM=1
ae=12
af=bM
ag=ab
ah=ac
ai=bM
goto i
h:bT=32
if bT<=O{goto U
}
bU=O
V:ae=x
af=bR
ag=bU
ah=bS
ai=2
goto i
u:ad=bO
goto v
U:bU=bT
goto V
w:ak=32
goto x
y:bX=ak
goto z
A:al=32
goto B
C:bZ=al
goto D
F:dm=int32(uint32(R)>>1)
an=dl+w<<(uint(b0)%32)
y=c
S=0
W:if bZ<=S{goto X
}
b1=2
b2= *_i32(a,uint32(e)+44)
ao=b2*am
ap=b1
Y:if ap==0{b5=y
goto l
}
b3=ao+an
dn= *_i32(a,uint32(b3))
do=int32(*_u8(a,uint32(dn)+132))
if do==0{goto m
}
dp= *_i32(a,uint32(b3+4))
dq=int32(*_u8(a,uint32(dp)+132))
if dq==0{goto m
}
ao=ao+b2<<(uint(b1)%32)
ap=ap-1
goto Y
X:c=y
R=R+2
am=am+8
goto E
l:an=an+8
y=b5
S=S+2
goto W
Z:aq=1
b4=b+2112+y<<(uint(aq)%32)
dr=int32(uint32(S)>>(uint(aq)%32))
*_u8(a,uint32(b4)+1)=uint8(dr)
*_u8(a,uint32(b4))=uint8(dm)
b5=y+aq
goto l
m:goto Z
G:b7= -288
goto H
I:T=8
goto J
K:ca=0
goto L
M:av=2
goto N
O:cb=0
goto P
aa:eg= *_i32(a,uint32(l0)+uint32(_consts[102]))
eh= *_i32(a,uint32(e)+44)
*_i32(a,uint32(eg+l3<<2))=eh*p+w
m.G0=bH
return
j:goto aa
k:U=l0+8+d*1336
V= *_i32(a,uint32(U)+8)
W= *_i32(a,uint32(U)+4)
az= *_i32(a,uint32(U)+12)
f=d<<2
cj= *_i32(a,uint32(l0+4056+f))
q=p<<(uint(cj)%32)
ck= *_i32(a,uint32(f+(l0+4044)))
r=w<<(uint(ck)%32)
z= *_i32(a,uint32(U)+28)
g=ag<<(uint(cj)%32)
h=ah<<(uint(ck)%32)
du= *_i32(a,uint32(l0)+4016)
m.T0[du].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32))(m,Q+(b7-T)<<1,144,az,q-av,r-T,z,int32(int64(av+cb)+int64(g)),int32(int64(ca+T)+int64(h)))
a=m.M
dv=m.ExcPending
if dv!=0{goto ab
}
if base.B2i32(l2==aw)|(cc|b9)==0{goto e
}
if as==au{goto ac
}
if l2!=0{goto n
}
co=g*288
ad:aE=co+b+4736
aF=0
ae:if aF==2{goto n
}
aG=8
aH=aE
af:if aG!=0{goto ag
}
aE=aE+288
aF=aF+1
goto ae
R:ci=cg
goto S
ab:return
e:ct=3
X=ct-V
A=ct-W
cu=1
Y=cu<<(uint(X)%32)
a8=f+(l0+4080)
a9=f+(l0+4068)
k=0
ah:dE= *_i32(a,uint32(l0)+4024)
if dE<=k{goto ai
}
ba= *_i32(a,uint32(l0)+4036)
s=b+32
Z=b+28
cv=2
if uint32(cv)<uint32(ba){goto aj
}
cw=4
ak:if ba==5{goto al
}
bb=cw
am:l=base.I32_div_s(k,bb)
*_i32(a,uint32(s))=l
bc=k-l*bb
*_i32(a,uint32(Z))=bc
switch ba-1{case 0:goto an
case 1:goto ao
case 2:goto ap
case 3:goto aq
case 4:goto ar
default:}
a:i= *_i32(a,uint32(b+40+f))
B= *_i32(a,uint32(b+52+f))
j= *_i32(a,uint32(b)+28)
C= *_i32(a,uint32(b)+32)
dM=int32(*_u8(a,uint32(l0)+uint32(_consts[103])))
if dM==0{goto as
}
d9= *_i32(a,uint32(a9))
ea= *_i32(a,uint32(a8))
if j==3{goto at
}
da=j
au:eb= *_i32(a,uint32(l0)+4032)
Fn26880(m,0,b+42176,144,Q,d9,ea,b+1088,b+36,b- -64,d,b+2112,c,C,da,eb,L)
a=m.M
ec=int32(*_u8(a,uint32(f+(l0+4092))))
ed= *_i32(a,uint32(l0)+4020)
ej=m.T0[ed].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int64)(m,B,i,b+42176,b+2112,c,ec,L,q,r)
a=m.M
v=ej
d:if uint32(d)<=1{goto av
}
ef= *_i32(a,uint32(l0)+uint32(_consts[104]))
db=ef+ce+k<<3
ek= *_i64(a,uint32(db))
*_i64(a,uint32(db))=ek+v
aw:k=k+1
goto ah
n:if b8|b9!=0{goto ax
}
ay:if l1==0{goto az
}
if l2!=0{goto o
}
aA:aQ=b+4160
aR=0
aB:if aR==2{goto o
}
aS=8
aT=aQ
aC:if aS!=0{goto aD
}
aQ=aQ+288
aR=aR+1
goto aB
ac:cl=g*288
cm=0
if cm<h{goto aE
}
cn=cm
aF:aA=b+cl+4752
aB=0
aG:if aB==2{goto aH
}
aC=cn
aD=aA
aI:if aC!=0{goto aJ
}
aA=aA+288
aB=aB+1
goto aG
aH:co=cl
goto ad
aE:cn=h
goto aF
aJ:dw=16384
*_u16(a,uint32(aD))=uint16(dw)
aC=aC-1
aD=aD+2
goto aI
ag:dx=16384
*_u16(a,uint32(aH))=uint16(dx)
aG=aG-1
aH=aH+2
goto af
ax:aI=g*288+b+h<<1+4752
aJ=0
aK:if aJ==2{goto ay
}
aK=8
aL=aI
aL:if aK==0{aI=aI+288
aJ=aJ+1
goto aK
}
dy=16384
*_u16(a,uint32(aL))=uint16(dy)
aK=aK-1
aL=aL+2
goto aL
o:if cc!=0{goto aM
}
aN:if l2==0{goto aO
}
aP:if ar!=at{goto e
}
a3=0
if a3<g{goto aQ
}
cs=a3
aR:a4=h<<1+b+4752
a5=a3
aS:if a5==cs{goto e
}
a6=8
a7=a4
aT:if a6!=0{goto aU
}
a4=a4+288
a5=a5+1
goto aS
az:cp=0
if cp<h{goto aV
}
cq=cp
aW:aM=b+4160|16
aN=0
aX:if aN==2{goto aA
}
aO=cq
aP=aM
aY:if aO!=0{goto aZ
}
aM=aM+288
aN=aN+1
goto aX
aV:cq=h
goto aW
aZ:dz=16384
*_u16(a,uint32(aP))=uint16(dz)
aO=aO-1
aP=aP+2
goto aY
aD:dA=16384
*_u16(a,uint32(aT))=uint16(dA)
aS=aS-1
aT=aT+2
goto aC
aM:aU=h<<1+b+4176
aV=0
a0:if aV==2{goto aN
}
aW=8
aX=aU
a1:if aW==0{aU=aU+288
aV=aV+1
goto a0
}
dB=16384
*_u16(a,uint32(aX))=uint16(dB)
aW=aW-1
aX=aX+2
goto a1
aO:aY=0
if aY<g{goto a2
}
cr=aY
a3:aZ=b+4736
a0=aY
a4:if a0==cr{goto aP
}
a1=8
a2=aZ
a5:if a1!=0{goto a6
}
aZ=aZ+288
a0=a0+1
goto a4
a2:cr=g
goto a3
a6:dC=16384
*_u16(a,uint32(a2))=uint16(dC)
a1=a1-1
a2=a2+2
goto a5
aQ:cs=g
goto aR
aU:dD=16384
*_u16(a,uint32(a7))=uint16(dD)
a6=a6-1
a7=a7+2
goto aT
ai:d=d+1
goto Q
aj:cw=cv
goto ak
al:bb=1
goto am
ar:dL= *_i32(a,uint32(l<<2)+uint32(_consts[105]))
*_i32(a,uint32(s))=dL
*_i32(a,uint32(Z))=0
goto a
aq:cy=2
dJ= *_i32(a,uint32(l<<(uint(cy)%32))+uint32(_consts[106]))
*_i32(a,uint32(s))=dJ
dK= *_i32(a,uint32(bc<<(uint(cy)%32))+uint32(_consts[107]))
*_i32(a,uint32(Z))=dK
goto a
ap:cx=2
dH= *_i32(a,uint32(l<<(uint(cx)%32))+uint32(_consts[108]))
*_i32(a,uint32(s))=dH
dI= *_i32(a,uint32(bc<<(uint(cx)%32))+uint32(_consts[107]))
*_i32(a,uint32(Z))=dI
goto a
ao:dG= *_i32(a,uint32(l<<2)+uint32(_consts[108]))
*_i32(a,uint32(s))=dG
goto a
an:dF= *_i32(a,uint32(l<<2)+uint32(_consts[109]))
*_i32(a,uint32(s))=dF
goto a
as:cz=int32(*_u8(a,uint32(W<<(uint(cu)%32)+24791040+V+aj<<2)))
D=int32(*_u8(a,uint32(cz)+uint32(_consts[110])))
E=int32(*_u8(a,uint32(cz)+uint32(_consts[111])))
if int32(uint32(D*E)>>(uint(X+A)%32))==c{goto a7
}
if j|C==0{goto a8
}
cW=0
d0= *_i32(a,uint32(a9))
d1= *_i32(a,uint32(a8))
if j==3{goto a9
}
cX=j
ba:d2= *_i32(a,uint32(l0)+4032)
Fn26880(m,b+42176,cW,128,Q,d0,d1,b+1088,b+36,b- -64,d,b+2112,c,C,cX,d2,L)
a=m.M
u=cW
bE=0
bb:if c<=u{v=bE
goto d
}
J=1
cY=b+2112+u<<(uint(J)%32)
br=int32(*_u8(a,uint32(cY)+1))
cZ=br<<(uint(A)%32)
bs=int32(*_u8(a,uint32(cY)))
c0=bs<<(uint(X)%32)
if V!=W{o=J
goto b
}
c1=u+3
if c<=c1{goto f
}
c2=b+2112+c1<<1
d3=int32(*_u8(a,uint32(c2)))
if bs!=d3{goto f
}
d4=int32(*_u8(a,uint32(c2)+1))
if d4!=br+3{goto f
}
o=4
b:c5=o<<(uint(A)%32)
bt=0
if bt<Y{goto bc
}
c6=bt
bd:c7=0
if c7<c5{goto be
}
c8=c7
bf:bu=int32(int64(int32(int64(c0)+int64(q))*i+int32(int64(B)+int64(r)))+int64(cZ))
bv=int32(int64(b+42176+c0<<7)+int64(cZ))
bw=bt
bF=0
bg:if base.B2i32(bw==c6)==0{goto bh
}
u=o+u
bE=bF+bE
goto bb
a7:cA=int32(int64(i*q)+int64(r))
if j|C==0{goto bi
}
dP= *_i32(a,uint32(a9))
dQ= *_i32(a,uint32(a8))
if j==3{goto bj
}
cF=j
bk:dR= *_i32(a,uint32(l0)+4032)
Fn26880(m,b+42176,0,128,Q,dP,dQ,b+1088,b+36,b- -64,d,b+2112,c,C,cF,dR,L)
a=m.M
bh=0
if bh<D{goto bl
}
cG=bh
bm:cH=0
if cH<E{goto bn
}
cI=cH
bo:bi=B+cA
bj=b+42176
bk=bh
bz=0
bp:if base.B2i32(bk==cG)==0{goto bq
}
v=bz
goto d
bi:bd=0
if bd<D{goto br
}
cB=bd
bs:cC=0
if cC<E{goto bt
}
cD=cC
bu:be=B+cA
bf=int32(int64(r)+int64(az))+q*z
bg=bd
bx=0
bv:if base.B2i32(bg==cB)==0{goto bw
}
v=bx
goto d
br:cB=D
goto bs
bt:cD=E
goto bu
bw:F=0
by=bx
bx:if base.B2i32(F==cD)!=0{be=be+i
bf=bf+z
bg=bg+1
bx=by
goto bv
}
dN=int32(*_u8(a,uint32(be+F)))
dO=int32(*_u8(a,uint32(bf+F)))
cE=dN-dO
F=F+1
by=by+base.I64_extend_i32_u(cE*cE)
goto bx
bj:cF=4
goto bk
bl:cG=D
goto bm
bn:cI=E
goto bo
bq:G=0
bA=bz
by:if base.B2i32(G==cI)!=0{bi=bi+i
bj=bj+128
bk=bk+1
bz=bA
goto bp
}
dS=int32(*_u8(a,uint32(bi+G)))
dT=int32(*_u8(a,uint32(bj+G)))
cJ=dS-dT
G=G+1
bA=bA+base.I64_extend_i32_u(cJ*cJ)
goto by
a8:t=0
bB=0
bz:if c<=t{v=bB
goto d
}
H=1
cK=b+2112+t<<(uint(H)%32)
bl=int32(*_u8(a,uint32(cK)+1))
cL=int32(int64(bl<<(uint(A)%32))+int64(r))
bm=int32(*_u8(a,uint32(cK)))
cM=int32(int64(bm<<(uint(X)%32))+int64(q))
if V!=W{n=H
goto c
}
cN=t+3
if c<=cN{goto g
}
cO=b+2112+cN<<1
dU=int32(*_u8(a,uint32(cO)))
if bm!=dU{goto g
}
dV=int32(*_u8(a,uint32(cO)+1))
if dV!=bl+3{goto g
}
n=4
c:cR=n<<(uint(A)%32)
bn=0
if bn<Y{goto bA
}
cS=bn
bB:cT=0
if cT<cR{goto bC
}
cU=cT
bD:bo=i*cM+B+cL
bp=cM*z+az+cL
bq=bn
bC=0
bE:if base.B2i32(bq==cS)==0{goto bF
}
t=n+t
bB=bC+bB
goto bz
g:cP=t+1
if c<=cP{n=H
goto c
}
cQ=b+2112+cP<<1
dW=int32(*_u8(a,uint32(cQ)))
if bm!=dW{n=H
goto c
}
dX=int32(*_u8(a,uint32(cQ)+1))
if dX!=bl+1{n=H
goto c
}
n=2
goto c
bA:cS=Y
goto bB
bC:cU=cR
goto bD
bF:I=0
bD=bC
bG:if base.B2i32(I==cU)!=0{bo=bo+i
bp=bp+z
bq=bq+1
bC=bD
goto bE
}
dY=int32(*_u8(a,uint32(bo+I)))
dZ=int32(*_u8(a,uint32(bp+I)))
cV=dY-dZ
I=I+1
bD=bD+base.I64_extend_i32_u(cV*cV)
goto bG
a9:cX=4
goto ba
f:c3=u+1
if c<=c3{o=J
goto b
}
c4=b+2112+c3<<1
d5=int32(*_u8(a,uint32(c4)))
if bs!=d5{o=J
goto b
}
d6=int32(*_u8(a,uint32(c4)+1))
if d6!=br+1{o=J
goto b
}
o=2
goto b
bc:c6=Y
goto bd
be:c8=c5
goto bf
bh:K=0
bG=bF
bH:if base.B2i32(K==c8)!=0{bu=bu+i
bv=bv+128
bw=bw+1
bF=bG
goto bg
}
d7=int32(*_u8(a,uint32(bu+K)))
d8=int32(*_u8(a,uint32(bv+K)))
c9=d7-d8
K=K+1
bG=bG+base.I64_extend_i32_u(c9*c9)
goto bH
at:da=4
goto au
av:ee= *_i32(a,uint32(f+cd))
*_i64(a,uint32(ee+ce+k<<3))=v
goto aw
}
func Fn29740(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int64){a:=m.M
var c,bW,b,bX,G,bY,bZ,au,av,aw,ax,b0,i,b1,b2,b3 int32
var b4,b5,b6,b7,b8,b9,ca,cb,cc,ay,y,az,aA,aB,H,cd int32
var aC,ce,T,cf,U,z,cg,ch,f,g,ci,cj,ck,cl,cm,cn int32
var co,o,cp,V,cq,aD,cr,A,cs,ct,cu,W,cv,aE,aF,aG int32
var cw,cx,cy,cz,aH,cA,cB,cC,p,q,aI,cD,cE,cF,cG,X int32
var cH,aJ,cI,I,cJ,aK,aL,cK,aM,r,aN,cL,Y,aO,aP,aQ int32
var aR,aS,cM,aT,cN,aU,aV,cO,cP,cQ,cR,B,J,cS,Z,aW int32
var K,L,cT,cU,aX,N,cV,cW,aY,aZ,a0,cX,C,cY,cZ,a1 int32
var a2,c0,a3,a4,aa,s,O,c1,a5,a6,d,j,n,c2,a7,a8 int32
var c3,a9,c4,c5,c6,c7,c8,c9,D,da,db,E,dc,ab,dd,P int32
var ba,bb,bc,de,df,dg,dh,bd,be,bf,ac,ad,di,bg,bh,ae int32
var bi,dj,dk,bj,af,bk,dl,bl,bm,ag,ah,dm,dn,do,dp,ai int32
var dq,dr,bn,bo,bp,aj,ds,dt,du,dv,ak,bq,br,bs,bt,bu int32
var dw,t,bv,bw,bx,dx,by,dy,bz,bA,al,dz,bB,dA,am,bC int32
var dB,dC,dD,dE,k,dF,u,dG,Q,dH,dI,dJ,h,R,an,ao int32
var dK,dL,bD,v,dM,ap,dN,dO int32
var S,dP,dQ,bE,bF,bG,bH,dR,dS,dT,bI,bJ,aq,bK,bL,ar int64
var dU,dV,dW,l,bM,bN,dX,bO,bP,as,bQ,bR,bS,dY,dZ,d0 int64
var bT,F,bU,bV,e,at,w,d1,x,d2,d3 int64
_=cW
c=0
bW=m.G0
b=bW-1104
m.G0=b
bX= *_i32(a,uint32(l1)+uint32(_consts[112]))
G= *_i32(a,uint32(bX))
bY=int32(*_u8(a,uint32(G)+155))
if bY&128==c{goto v
}
au=1
w:av=1
*_u8(a,uint32(l2)+32)=uint8(av)
S=0
*_i64(a,uint32(l2))=S
aw= *_i32(a,uint32(l1)+228)
ax= *_i32(a,uint32(l1)+224)
*_i64(a,uint32(l2)+8)=S
*_i64(a,uint32(l2)+16)=S
*_i64(a,uint32(l2)+24)=S
b0=int32(*_u8(a,uint32(l3)+uint32(_consts[113])))
i=av<<(uint(b0-4)%32)
if au==0{goto x
}
b1= *_i32(a,uint32(l0)+uint32(_consts[114]))
if b1==0{goto y
}
b2= *_i32(a,uint32(l1)+uint32(_consts[115]))
if ax<b2{f=c
g=c
goto a
}
b3= *_i32(a,uint32(l1)+uint32(_consts[116]))
b4=int32(*_u8(a,uint32(l3)+uint32(_consts[117])))
if b3<=ax+b4{f=c
g=c
goto a
}
b5= *_i32(a,uint32(l1)+uint32(_consts[118]))
if aw<b5{f=c
g=c
goto a
}
b6= *_i32(a,uint32(l1)+uint32(_consts[119]))
b7=int32(*_u8(a,uint32(l3)+uint32(_consts[120])))
if b6<=aw+b7{f=c
g=c
goto a
}
b8= *_i32(a,uint32(l1)+uint32(_consts[121]))
b9= *_i32(a,uint32(l1))
ca=int32(*_u8(a,uint32(l3)+uint32(_consts[122])))
cb=int32(*_u8(a,uint32(l3)+uint32(_consts[123])))
cc=Fn29215(m,b8+16968,b9,ca*cb<<1)
a=m.M
ay=cc<<5+l3
y= *_i32(a,uint32(l1)+uint32(_consts[121]))
if l4==9223372036854775807{goto k
}
az= *_i32(a,uint32(y)+uint32(_consts[124]))
aA=0
if aA<az{goto z
}
aB=aA
A:H=0
B:if H==aB{goto k
}
cd= *_i32(a,uint32(y)+uint32(_consts[125]))
aC=base.I32_rem_s(H+cd,int32(8))
ce= *_i32(a,uint32(y+aC*2120)+2112)
if ce!=ay{H=H+1
goto B
}
T=aC
C:if T== -1{f=y
g=ay
goto a
}
cf= *_i32(a,uint32(l1)+uint32(_consts[112]))
U= *_i32(a,uint32(cf))
z=y+T*2120
cg=int32(*_u8(a,uint32(z)))
*_u8(a,uint32(U)+133)=uint8(cg)
dP= *_i64(a,uint32(z)+1)
*_i64(a,uint32(U)+134)=dP
dQ= *_i64(a,uint32(z)+9)
*_i64(a,uint32(U)+142)=dQ
if i!=0{goto D
}
E:base.MemoryCopy(m,l2,z+2072,int32(40))
l:m.G0=b+1104
return
v:bZ=int32(*_i8(a,uint32(G)+16))
au=base.B2i32(0<bZ)
goto w
d:if h==0{goto l
}
an= *_i32(a,uint32(h)+uint32(_consts[125]))
ao= *_i32(a,uint32(h)+uint32(_consts[124]))
if ao<=7{goto F
}
dL=base.I32_rem_s(an+1,int32(8))
*_i32(a,uint32(h)+uint32(_consts[125]))=dL
bD=an
G:v=h+bD*2120
*_i32(a,uint32(v)+2112)=R
dM= *_i32(a,uint32(l1)+uint32(_consts[112]))
ap= *_i32(a,uint32(dM))
dN=int32(*_u8(a,uint32(ap)+133))
*_u8(a,uint32(v))=uint8(dN)
d2= *_i64(a,uint32(ap)+142)
*_i64(a,uint32(v)+9)=d2
d3= *_i64(a,uint32(ap)+134)
*_i64(a,uint32(v)+1)=d3
if i!=0{goto H
}
I:base.MemoryCopy(m,v+2072,l2,int32(40))
goto l
e:aI=l1+7036
cD=int32(*_u16(a,uint32(G)+155))
cE= *_i32(a,uint32(aI+cD&7<<2))
if cE!=0{goto J
}
aJ=int32(*_u8(a,uint32(l1)+uint32(_consts[126])))
if aJ==2{goto K
}
cR=0
*_u8(a,uint32(l2)+32)=uint8(cR)
ar=9223372036854775807
*_i64(a,uint32(l2)+24)=ar
*_i64(a,uint32(l2)+16)=ar
*_i64(a,uint32(l2)+8)=ar
*_i64(a,uint32(l2))=2147483647
B=2
J=int32(*_u8(a,uint32(l3)+uint32(_consts[127])))
cS= *_i32(a,uint32(l1)+uint32(_consts[112]))
Z= *_i32(a,uint32(cS))
aW=int32(*_u8(a,uint32(l1)+uint32(_consts[128])))
if aW==B{goto L
}
if l3==0{goto M
}
a1=int32(*_u8(a,uint32(aW)+uint32(_consts[129])))
a2=int32(*_u8(a,uint32(l3)+uint32(_consts[127])))
c0=int32(*_u8(a,uint32(a2)+uint32(_consts[130])))
if uint32(a1)<uint32(c0){goto N
}
a3=a2
O:a4=a3
P:s=B
O=a4
m:c1=0
*_u8(a,uint32(l1)+uint32(_consts[131]))=uint8(c1)
dU= *(*int64)(unsafe.Add(a,_consts[132]))
*_i64(a,uint32(b)+64)=dU
dV= *(*int64)(unsafe.Add(a,_consts[133]))
*_i64(a,uint32(b)+56)=dV
dW= *(*int64)(unsafe.Add(a,_consts[134]))
*_i64(a,uint32(b)+48)=dW
a5=3
if s<=a5{goto Q
}
a6=s
R:d=O
j=s
l=9223372036854775807
n=J
S:if j==a6{Q=n
goto f
}
c2=int32(*_u8(a,uint32(l0)+uint32(_consts[135])))
a7=1
if a7<<(uint(d)%32)&399376!=0{goto T
}
a8=a7
U:if a8==0{x=l
u=n
goto b
}
c3=int32(*_u8(a,uint32(l0)+uint32(_consts[136])))
if c3==0{goto V
}
W:c6=int32(*_u8(a,uint32(l1)+uint32(_consts[137])))
if c6==2{Q=n
goto f
}
c7=int32(*_u8(a,uint32(l0)+uint32(_consts[138])))
c8=c7&base.B2i32(d==O)
*_u8(a,uint32(l1)+uint32(_consts[139]))=uint8(c8)
c9= *_i32(a,uint32(l1)+uint32(_consts[112]))
D= *_i32(a,uint32(c9))
da=int32(*_u8(a,uint32(D)+155))
if da&128==0{goto X
}
E=1
Y:if l4<l{goto Z
}
bM=l
aa:dc=int32(*_u8(a,uint32(l0)+uint32(_consts[140])))
ab=0
dd=int32(*_u8(a,uint32(l1)+uint32(_consts[128])))
if dd!=2{t=ab
goto g
}
P=int32(*_u8(a,uint32(D)))
if P==0{t=ab
goto g
}
ba= *_i32(a,uint32(l1)+uint32(_consts[141]))
bb= *_i32(a,uint32(l1)+uint32(_consts[142]))
if E!=0{goto ab
}
if l3==0{t=ab
goto g
}
dk=int32(*_u8(a,uint32(l3)+uint32(_consts[143])))
bj=l3+25586448
af=l1+31764+dk*60
ac:bk=int32(*_u8(a,uint32(bj)))
if base.B2i32(bk==d&255)==0{goto ad
}
dl=int32(*_u8(a,uint32(P)+uint32(_consts[127])))
bl=dl<<2
bm=int32(*_u8(a,uint32(bb)))
ag=int32(*_u8(a,uint32(l1)+uint32(_consts[144])))
if ag!=1{ai=bm
goto n
}
ah= *_i32(a,uint32(l1)+uint32(_consts[145]))
dm=int32(*_u8(a,uint32(ah)+155))
if dm&128==0{goto ae
}
af:do=int32(*_u8(a,uint32(ah)))
dp=int32(*_u8(a,uint32(do)+uint32(_consts[123])))
ai=dp
n:dq= *_i32(a,uint32(bl)+uint32(_consts[146]))
dr= *_i32(a,uint32(bl)+uint32(_consts[147]))
bn=int32(*_u8(a,uint32(ba)))
bo=int32(*_u8(a,uint32(l1)+uint32(_consts[148])))
bp=bo&1
if bp==0{ak=bn
goto o
}
aj= *_i32(a,uint32(l1)+uint32(_consts[149]))
ds=int32(*_u8(a,uint32(aj)+155))
if ds&128==0{goto ag
}
ah:du=int32(*_u8(a,uint32(aj)))
dv=int32(*_u8(a,uint32(du)+uint32(_consts[122])))
ak=dv
o:bq=base.B2i32(dq<=ak&255)
br=base.B2i32(dr<=ai)
if bp!=0{goto ai
}
bs=0
aj:if ag!=0{goto ak
}
bt=bs
al:if ag&bo!=0{goto am
}
bu=bt
an:dw= *_i32(a,uint32(af+bu*20))
t=dw
g:if dc!=0{goto ao
}
bN=l4
ap:bv=0
bw= *_i32(a,uint32(l1)+uint32(_consts[149]))
bx= *_i32(a,uint32(l1)+uint32(_consts[145]))
if bx!=0{goto aq
}
by=bv
ar:if bw!=0{goto as
}
bz=bv
at:bA=l1+31800+(bz+by)<<3
al= *_i32(a,uint32(bA)+4)
dz= *_i32(a,uint32(bA))
if E==0{goto au
}
bO=int64(*_i32(a,uint32(l1)+uint32(_consts[150])))
bP=bO
as=(bO*base.I64_extend_i32_s(al)+256)>>9
av: *_u8(a,uint32(D)+133)=uint8(d)
bB=dz+t
bQ=(bP*base.I64_extend_i32_s(bB)+256)>>9
if bQ<as{goto aw
}
bR=as
ax:Fn29741(m,l1,l0,b+8,bN,bR,0,l3,d)
a=m.M
dA=m.ExcPending
if dA!=0{goto h
}
am= *_i32(a,uint32(b)+8)
if am==2147483647{goto ay
}
bC=int32(*_u8(a,uint32(b)+40))
if E==0{goto p
}
if bC==0{goto p
}
dY= *_i64(a,uint32(b)+32)
dZ=int64(*_i32(a,uint32(l1)+uint32(_consts[150])))
e=dY<<7+(dZ*base.I64_extend_i32_s(al)+256)>>9
c: *_i64(a,uint32(b+48+j<<3))=e
if l<=e{at=e
w=l
k=n
goto q
}
if i!=0{goto az
}
aA:base.MemoryCopy(m,l2,b+8,int32(40))
at=e
w=e
k=d
q:if d==0{Q=k
goto f
}
if j<=s{x=w
u=k
goto b
}
if j==2{x=w
u=k
goto b
}
dF= *_i32(a,uint32(l1)+uint32(_consts[151]))
if 255<uint32(dF){x=w
u=k
goto b
}
d1= *_i64(a,uint32(j<<3+b+40))
if d1<at{Q=k
goto f
}
x=w
u=k
b:dG=int32(*_u8(a,uint32(d)+uint32(_consts[152])))
d=dG
j=j+1
l=x
n=u
goto S
x:p=c
q=c
goto e
a:ci= *_i32(a,uint32(l1)+uint32(_consts[153]))
if ci==0{p=f
q=g
goto e
}
cj=int32(*_u16(a,uint32(G)+155))
ck= *_i32(a,uint32(l1+cj&7<<2)+uint32(_consts[154]))
if ck!=0{p=f
q=g
goto e
}
cl=int32(*_u8(a,uint32(l0)+uint32(_consts[155])))
cm=Fn29732(m,l1,l3,b,cl)
a=m.M
cn=m.ExcPending
if cn!=0{goto h
}
if cm==0{p=f
q=g
goto e
}
bE= *_i64(a,uint32(b))
co=m.G0
o=co-80
m.G0=o
cp= *_i32(a,uint32(l1)+uint32(_consts[112]))
V= *_i32(a,uint32(cp))
cq=int32(*_u8(a,uint32(l3)+uint32(_consts[113])))
aD=int32(1)<<(uint(cq-4)%32)
if aD!=0{goto aB
}
aC:A=int32(*_u8(a,uint32(l3)+uint32(_consts[127])))
*_u8(a,uint32(V)+149)=uint8(A)
bF=base.I64_extend_i32_u(A)*72340172838076673
*_i64(a,uint32(V)+141)=bF
*_i64(a,uint32(V)+133)=bF
cs=1
*_u8(a,uint32(l2)+32)=uint8(cs)
ct= *_i32(a,uint32(l1)+uint32(_consts[156]))
cu=int32(*_u8(a,uint32(ct)+140))
if cu&8!=0{goto aD
}
bG=bE
aE:bH=bG<<4
*_i64(a,uint32(l2)+8)=bH
*_i64(a,uint32(l2)+24)=bH
aF=o+48
aG=o+16
Fn29536(m,l3,l1+240,aF,aG)
a=m.M
cw=Fn29739(m,A)
a=m.M
Fn29725(m,l3,A,0,aF,aG,o+8)
a=m.M
cx= *_i32(a,uint32(o)+8)
cy= *_i32(a,uint32(l1+cw*7552+cx<<3)+uint32(_consts[157]))
cz=int32(*_u8(a,uint32(l3)+uint32(_consts[123])))
aH=A<<2
cA= *_i32(a,uint32(aH)+uint32(_consts[158]))
cB=int32(*_u8(a,uint32(l3)+uint32(_consts[122])))
cC= *_i32(a,uint32(aH)+uint32(_consts[159]))
*_i32(a,uint32(l2))=cy*int32(uint32(cz)>>(uint(cA)%32))*int32(uint32(cB)>>(uint(cC)%32))
m.G0=o+80
h=f
R=g
goto d
y:f=c
g=c
goto a
k:T= -1
goto C
z:aB=az
goto A
D:ch= *_i32(a,uint32(l1)+uint32(_consts[160]))
base.MemoryCopy(m,ch,z+1041,i)
goto E
h:return
aB:cr= *_i32(a,uint32(l1)+uint32(_consts[160]))
base.MemoryFill(m,cr,int32(0),aD)
goto aC
aD:W=1
cv= *_i32(a,uint32(l1)+uint32(_consts[161]))
aE=cv<<(uint(W)%32)-16
bG=(bE+base.I64_extend_i32_u(int32(uint32(W<<(uint(aE)%32))>>(uint(W)%32))))>>(uint(base.I64_extend_i32_u(aE))%64)
goto aE
J:cF= *_i32(a,uint32(l1)+uint32(_consts[112]))
cG= *_i32(a,uint32(cF))
X=0
*_u8(a,uint32(cG)+133)=uint8(X)
Fn29741(m,l1,l0,l2,l4,0,X,l3,X)
a=m.M
cH=m.ExcPending
if cH!=0{goto h
}
h=p
R=q
goto d
K:cI= *_i32(a,uint32(l1)+uint32(_consts[112]))
I= *_i32(a,uint32(cI))
cJ=int32(*_u8(a,uint32(l1)+uint32(_consts[128])))
if l3==0{goto aF
}
aK=int32(*_u8(a,uint32(cJ)+uint32(_consts[129])))
aL=int32(*_u8(a,uint32(l3)+uint32(_consts[127])))
cK=int32(*_u8(a,uint32(aL)+uint32(_consts[130])))
if uint32(aK)<uint32(cK){goto aG
}
aM=aL
aH:r=aM
aI: *_u8(a,uint32(I)+133)=uint8(r)
aN=int32(*_u8(a,uint32(l0)+uint32(_consts[136])))
cL=int32(*_u8(a,uint32(l0)+uint32(_consts[135])))
if cL==0{goto aJ
}
if aN&1!=0{aP=r
goto aK
}
Y=r+25617152
r:aO=int32(*_u8(a,uint32(Y)))
*_u8(a,uint32(I)+133)=uint8(aO)
aP=aO
aK:aQ=0
aR= *_i32(a,uint32(l1)+uint32(_consts[149]))
aS= *_i32(a,uint32(l1)+uint32(_consts[145]))
if aS!=0{goto aL
}
aT=aQ
aM:if aR!=0{goto aN
}
aU=aQ
aO:aV=l1+(aU+aT)<<3
dR=int64(*_i32(a,uint32(aV)+uint32(_consts[162])))
dS=int64(*_i32(a,uint32(aV)+uint32(_consts[163])))
cO=int32(*_u8(a,uint32(I)+155))
if cO&128!=0{goto s
}
cP=int32(*_i8(a,uint32(I)+16))
if 0<cP{goto s
}
dT=int64(*_i32(a,uint32(l1)+uint32(_consts[150])))
bJ=dT
aq=9223372036854775807
aP:bK=(dS*bJ+256)>>9
if bK<aq{goto aQ
}
bL=aq
aR:Fn29741(m,l1,l0,l2,l4,bL,0,l3,aP&255)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto h
}
h=p
R=q
goto d
aF:r=0
goto aI
aG:aM=aK
goto aH
aS:Y=r+25617184
goto r
aJ:if aN&1==0{goto aS
}
Y=r+25617120
goto r
aL:cM=int32(*_u8(a,uint32(aS)+132))
aT=cM
goto aM
aN:cN=int32(*_u8(a,uint32(aR)+132))
aU=cN
goto aO
s:bI=int64(*_i32(a,uint32(l1)+uint32(_consts[150])))
bJ=bI
aq=(bI*dR+256)>>9
goto aP
aQ:bL=bK
goto aR
i:s=aa
O=J
goto m
L:K=int32(*_u8(a,uint32(l3)+uint32(_consts[120])))
L=int32(*_u8(a,uint32(l3)+uint32(_consts[117])))
cT=int32(*_u8(a,uint32(Z)+155))
if cT&128!=0{goto aT
}
cU=int32(*_i8(a,uint32(Z)+16))
aX=base.B2i32(0<cU)
aU:N=2
if aJ==N{C=N
goto j
}
cV= *_i32(a,uint32(l0)+uint32(_consts[164]))
if cV!=0{goto aV
}
aW:cW=base.B2i32(K==L)
if K==L{goto aX
}
aY=844
aY:if K==L{goto aZ
}
aZ=852
a0:if aX!=0{goto a1
}
a0=aZ
a2:cX= *_i32(a,uint32(l0+384152+a0))
C=cX
j:if C!=2{goto a3
}
cY=int32(*_u8(a,uint32(l0)+uint32(_consts[135])))
if cY!=0{aa=B
goto i
}
if int32(1)<<(uint(J)%32)&399376==0{aa=B
goto i
}
cZ=int32(*_u8(a,uint32(J)+uint32(_consts[152])))
s=B
O=cZ
goto m
aT:aX=1
goto aU
aV:if 16<uint32(K){C=N
goto j
}
if 16<uint32(L){C=N
goto j
}
goto aW
aX:aY=840
goto aY
aZ:aZ=848
goto a0
a1:a0=aY
goto a2
a3:aa=C
goto i
M:a4=0
goto P
N:a3=a1
goto O
Q:a6=a5
goto R
a4:dH= *_i32(a,uint32(l2))
if dH==2147483647{goto t
}
*_u8(a,uint32(Z)+133)=uint8(Q)
if i==0{goto t
}
dI= *_i32(a,uint32(l1)+uint32(_consts[160]))
base.MemoryCopy(m,dI,b+80,i)
t:dJ=0
*_u16(a,uint32(l1)+uint32(_consts[137]))=uint16(dJ)
h=p
R=q
goto d
f:goto a4
T:a8=c2
goto U
V:a9=d<<2
c4= *_i32(a,uint32(a9)+uint32(_consts[147]))
c5= *_i32(a,uint32(a9)+uint32(_consts[146]))
if c4!=c5{x=l
u=n
goto b
}
goto W
X:db=int32(*_i8(a,uint32(D)+16))
E=base.B2i32(0<db)
goto Y
Z:bM=l4
goto aa
ab:if d==0{goto a5
}
bc=d<<2
de=int32(*_u8(a,uint32(bc)+uint32(_consts[146])))
df=int32(*_u8(a,uint32(ba)))
dg=int32(*_u8(a,uint32(bc)+uint32(_consts[147])))
dh=int32(*_u8(a,uint32(bb)))
bd=63
be=int32(*_u8(a,uint32(P)+uint32(_consts[123])))
bf=int32(*_u8(a,uint32(P)+uint32(_consts[122])))
if uint32(bf)<uint32(be){goto a6
}
ac=bf
a7:if base.I32_popcnt(ac)!=1{ae=bd
goto u
}
ad=base.I32_ctz(ac)-3
if 4<uint32(ad){ae=bd
goto u
}
di=int32(*_u8(a,uint32(d)+uint32(_consts[165])))
bg=3
bh=base.I32_wrap_i64(int64(base.Ui64(int64(17247175169))>>(uint(base.I64_extend_i32_u(ad<<(uint(bg)%32)))%64)))
ae=((base.B2i32(ad!=0)&base.B2i32(di!=bh&7)-bh<<1)*bg+24)&255
u:bi=base.B2i32(uint32(dh)<uint32(dg))+base.B2i32(uint32(df)<uint32(de))+ae
a8:dj= *_i32(a,uint32(l1+32064+bi<<3))
t=dj
goto g
a5:bi=0
goto a8
a6:ac=be
goto a7
ad:bj=bk+25616992
af=af+4
goto ac
ae:dn=int32(*_i8(a,uint32(ah)+16))
if dn<=0{ai=bm
goto n
}
goto af
ag:dt=int32(*_i8(a,uint32(aj)+16))
if dt<=0{ak=bn
goto o
}
goto ah
ai:bs=bq
goto aj
ak:bt=br
goto al
am:bu=bq+br
goto an
ao:bN=bM
goto ap
aq:dx=int32(*_u8(a,uint32(bx)+132))
by=dx
goto ar
as:dy=int32(*_u8(a,uint32(bw)+132))
bz=dy
goto at
au:dX=int64(*_i32(a,uint32(l1)+uint32(_consts[150])))
bP=dX
as=9223372036854775807
goto av
aw:bR=bQ
goto ax
ay:bS=9223372036854775807
*_i64(a,uint32(b+48+j<<3))=bS
at=bS
w=l
k=n
goto q
p: *_i32(a,uint32(b)+8)=am+t
d0= *_i64(a,uint32(b)+16)
bT=int64(*_i32(a,uint32(l1)+uint32(_consts[150])))
F=d0<<7+(bT*base.I64_extend_i32_s(am+bB)+256)>>9
if E==0{e=F
goto c
}
if bC!=0{e=F
goto c
}
dB=int32(*_u16(a,uint32(D)+155))
dC= *_i32(a,uint32(aI+dB&7<<2))
if dC!=0{e=F
goto c
}
bU= *_i64(a,uint32(b)+32)
bV=bU<<7+(bT*base.I64_extend_i32_s(al)+256)>>9
if F<bV{e=F
goto c
}
dD=1
*_u8(a,uint32(b)+40)=uint8(dD)
*_i64(a,uint32(b)+16)=bU
*_i32(a,uint32(b)+8)=0
e=bV
goto c
az:dE= *_i32(a,uint32(l1)+uint32(_consts[160]))
base.MemoryCopy(m,b+80,dE,i)
goto aA
F: *_i32(a,uint32(h)+uint32(_consts[124]))=ao+1
dK=base.I32_rem_s(an+ao,int32(8))
bD=dK
goto G
H:dO= *_i32(a,uint32(l1)+uint32(_consts[160]))
base.MemoryCopy(m,v+1041,dO,i)
goto I
}
func Fn31374(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aI,cx,g,bl,cy,al,bm,cz,aJ,aK,aL,bn,bo,bp,J,cA int32
var cB,bq,K,cC,cD,br,e,am,bs,T,bt,aM,bu,x,cE,cF int32
var bv,bw,bx,by,bz,U,bA,bB,cG,F,G,L,N,y,c,b int32
var O,d,P,H,I,z,an,r,s,V,W,j,k,v,w,A int32
var B,aN,X,l,bC,ao,bD,n,bE,o,cH,t,h,cI,u,i int32
var ap,p,q,cJ,bF,cK,bG,cL,cM,cN,cO,cP,aO,cQ,cR,cS int32
var aq,cT,ar,cU,as,at,bH,cV,cW,cX,aP,aQ,aR,aS,cY,C int32
var D,bI,bJ,bK,aT,bL,bM,cZ,c0,bN,c1,c2,c3,c4,c5,aU int32
var aV,aW,aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8,a9,c6 int32
var bO,bP,bQ,bR,bS,bT,bU,bV,bW,bX,bY,bZ,b0,b1,b2,b3 int32
var b4,b5,au,av,Y,aw,ax,ay,az,ba,Z,aa,ab,aA,aB,ac int32
var ad,ae,af,ag,ah,bb,aC,c7,c8,aD,b6,c9,da,Q,b7,b8 int32
var bc,aE,bd,b9,ca,db,cb,dc,cc,dd,cd,ce,de,aF,ai,cf int32
var cg,f,ch,df,ci,R,be,bf,cj,ck,bg,dg,dh,bh,cl,cm int32
var di,cn,aG,bi,co,E,cp,dj,aH,aj,bj,ak,cq,dk,dl,dm int32
var cr,cs,dn,do,ct,dp,dq,dr,cu,cv,ds,dt,cw,S int32
var bk,du,dv,dw,dx,dy,dz,dA,dB int64
_,_,_,_=cH,cI,cS,cT
aI=0
cx=m.G0
g=cx-32
m.G0=g
bl= *_i32(a,uint32(l0))
cy= *_i32(a,uint32(l0)+2756)
al=l0+l1*1348
*_i32(a,uint32(al)+52)=aI
bk=0
*_i64(a,uint32(g))=bk
*_i64(a,uint32(g)+8)=bk
*_i64(a,uint32(g)+16)=bk
*_i32(a,uint32(g)+23)=aI
bm= *_i32(a,uint32(al)+76)
cz= *_i32(a,uint32(cy)+44)
aJ=base.I32_div_u_s(cz,int32(14))
aK= *_i32(a,uint32(l0)+28)
aL= *_i32(a,uint32(l0)+24)
bn=aK+aL*40
bo= *_i32(a,uint32(l0)+36)
bp= *_i32(a,uint32(l0)+40)
if l1==aI{goto o
}
if aL<=0{goto c
}
K=aK
p:cC=int32(*_i16(a,uint32(K+14)))
*_i32(a,uint32(K+24))=cC
cD=int32(*_i16(a,uint32(K+12)))
*_i32(a,uint32(K+28))=cD
br=K+40
if uint32(br)<uint32(bn){K=br
goto p
}
c:e=al+52
if 0<bo{goto q
}
r:aG=0
bi= *_i32(a,uint32(e)+8)
if bi==aG{S=aG
goto a
}
co= *_i32(a,uint32(e))
if co==0{S=aG
goto a
}
E=bi
s:cp= *_i32(a,uint32(E+36))
dj= *_i32(a,uint32(cp)+36)
aH= *_i32(a,uint32(dj)+28)
aj= *_i32(a,uint32(cp)+28)
bj= *_i32(a,uint32(E+40))
ak= *_i32(a,uint32(bj)+28)
if aj<ak{goto t
}
if aj<aH{goto u
}
v:dr= *_i32(a,uint32(bj)+32)
cu= *_i32(a,uint32(dr)+28)
if ak<=cu{goto d
}
cv=E+10
ds=int32(*_u16(a,uint32(cv)))
dt=ds+int32(uint32(ak-cu)>>1)
*_u16(a,uint32(cv))=uint16(dt)
d:cw=E+44
if uint32(cw)<uint32(bi+co*44){E=cw
goto s
}
S=aG
a:m.G0=g+32
return S
o:if aL<=0{goto c
}
J=aK
w:cA=int32(*_i16(a,uint32(J+12)))
*_i32(a,uint32(J+24))=cA
cB=int32(*_i16(a,uint32(J+14)))
*_i32(a,uint32(J+28))=cB
bq=J+40
if uint32(bq)<uint32(bn){J=bq
goto w
}
goto c
q:am=al+80
bs=bm>>31
T=bm^bs-bs
bt=0
aM=bp
bu=T
x:x= *_i32(a,uint32(aM))
cE=int32(*_u8(a,uint32(x)))
if cE&64!=0{goto y
}
cF= *_i32(a,uint32(x)+36)
bv=int32(*_i8(a,uint32(cF)+3))
bw=bv>>31
if bv^bw-bw!=T{goto z
}
bx=int32(*_i8(a,uint32(x)+3))
by=bx>>31
if bx^by-by!=T{goto A
}
bz=x
B:U= *_i32(a,uint32(bz)+36)
bA=int32(*_i8(a,uint32(U)+3))
bB=bA>>31
if bA^bB-bB!=T{goto C
}
if x!=U{bz=U
goto B
}
F=U
b:G=0
L= -32000
N=32000
y=N
c=F
b=bt
O=N
d=G
P=L
H=N
I=L
z=L
an=G
r=N
s=L
V=G
W=G
j=N
k=L
v=N
w=L
A=G
B=G
aN=bu
X=G
e:if an!=0{goto D
}
bO=y
bP=O
bQ=P
bR=H
bS=I
bT=z
bU=r
bV=s
bW=V
bX=W
bY=j
bZ=k
b0=v
b1=w
b2=A
b3=B
b4=b
E:b5=0
au=bO
av=bP
Y=d
aw=bQ
ax=bR
ay=bS
az=bT
ba=b5
Z=bU
aa=bV
ab=b4
aA=bW
aB=bX
ac=bY
ad=bZ
ae=b0
af=b1
ag=b2
ah=b3
bb=b5
h:if c==F{goto F
}
aC=X
G:c7=int32(*_u8(a,uint32(c)))
if bb|int32(uint32(c7&64)>>6)!=0{goto H
}
aD=int32(*_i8(a,uint32(c)+3))
b6=aD>>31
if aD^b6-b6==T{goto i
}
c9= *_i32(a,uint32(c)+36)
if c==c9{goto i
}
da= *_i32(a,uint32(c)+32)
y=au
c=da
b=ab
O=av
d=Y
P=aw
H=ax
I=ay
z=az
an=0
r=Z
s=aa
V=aA
W=aB
j=ac
k=ad
v=ae
w=af
A=ag
B=ah
X=aC
goto e
y:F=x
goto b
z:F=x
goto b
A:F=x
goto b
C:cG= *_i32(a,uint32(U)+32)
F=cG
goto b
I:cn=aM+4
if uint32(cn)<uint32(bp+bo<<2){bt=ab
aM=cn
bu=aN
goto x
}
goto r
D:l= *_i32(a,uint32(c)+28)
if I<l{goto J
}
bC=I
K:ao=int32(*_u16(a,uint32(c)))
bD=ao&3
if bD!=0{goto L
}
n=bC
M:if l<H{goto N
}
bE=H
O:if bD!=0{goto P
}
o=bE
Q:cH=base.B2i32(z<l)
if z<l{goto R
}
t=W
S:if z<l{goto T
}
h=z
U:cI=base.B2i32(l<y)
if l<y{goto V
}
u=V
W:if l<y{goto X
}
i=y
Y:ap= *_i32(a,uint32(c)+24)
if P<ap{goto Z
}
p=P
aa:if ap<O{goto ab
}
q=O
ac:if ao&64!=0{goto f
}
cJ=int32(*_i8(a,uint32(c)+3))
if aN!=cJ{goto j
}
if c==F{goto j
}
au=i
av=q
Y=d
aw=p
ax=o
ay=n
az=h
ba=1
Z=r
aa=s
ab=b
aA=u
aB=t
ac=j
ad=k
ae=v
af=w
ag=A
ah=B
bb=1
goto h
J:bC=l
goto K
L:n=I
goto M
N:bE=l
goto O
P:o=H
goto Q
R:t=ao
goto S
T:h=l
goto U
V:u=ao
goto W
X:i=l
goto Y
Z:p=ap
goto aa
ab:q=ap
goto ac
ad:cQ=int32(*_u8(a,uint32(bF)+2))
cR=int32(*_u8(a,uint32(c)+2))
if cQ==cR{goto ae
}
if s<p{goto af
}
C=s
ag:if q<r{goto ah
}
D=r
ai:bI=k-j
bJ=31
bK=bI>>(uint(bJ)%32)
aT=h-i
bL=aT>>(uint(bJ)%32)
if uint32(aT^bL-bL)<uint32(bI^bK-bK){goto aj
}
*_i32(a,uint32(b)+40)=c
bN=1
c1=int32(uint32(C-D)>>(uint(bN)%32))
*_u16(a,uint32(b)+4)=uint16(c1)
c2=int32(uint32(D+C)>>(uint(bN)%32))
*_u16(a,uint32(b)+2)=uint16(c2)
if(u|t)&3==0{goto k
}
if aJ<=n-o{goto k
}
c3=int32(*_u8(a,uint32(b)))
c4=c3|1
*_u8(a,uint32(b))=uint8(c4)
k: *_u16(a,uint32(b)+8)=uint16(h)
*_u16(a,uint32(b)+6)=uint16(i)
*_u16(a,uint32(b)+10)=uint16(aT)
c5= *_i32(a,uint32(b)+40)
*_i32(a,uint32(d)+40)=c5
du= *_i64(a,uint32(b)+32)
*_i64(a,uint32(d)+32)=du
dv= *_i64(a,uint32(b)+24)
*_i64(a,uint32(d)+24)=dv
dw= *_i64(a,uint32(b)+16)
*_i64(a,uint32(d)+16)=dw
dx= *_i64(a,uint32(b))
*_i64(a,uint32(d))=dx
dy= *_i64(a,uint32(b)+8)
*_i64(a,uint32(d)+8)=dy
aU=i
aV=D
aW=C
aX=o
aY=n
aZ=h
a0=D
a1=C
a2=u
a3=t
a4=i
a5=h
a6=o
a7=n
a8=u
a9=t
l:c6= *_i32(a,uint32(e))
*_i32(a,uint32(e))=c6-1
bO=aU
bP=aV
bQ=aW
bR=aX
bS=aY
bT=aZ
bU=a0
bV=a1
bW=a2
bX=a3
bY=a4
bZ=a5
b0=a6
b1=a7
b2=a8
b3=a9
b4=0
goto E
f: *_i32(a,uint32(b)+40)=c
bG=1
cL=int32(uint32(p-q)>>(uint(bG)%32))
*_u16(a,uint32(b)+4)=uint16(cL)
cM=int32(uint32(q+p)>>(uint(bG)%32))
*_u16(a,uint32(b)+2)=uint16(cM)
if(u|t)&3==0{goto m
}
if aJ<=n-o{goto m
}
cN=int32(*_u8(a,uint32(b)))
cO=cN|1
*_u8(a,uint32(b))=uint8(cO)
m: *_u16(a,uint32(b)+8)=uint16(h)
*_u16(a,uint32(b)+6)=uint16(i)
cP=h-i
*_u16(a,uint32(b)+10)=uint16(cP)
aO=0
au=i
av=q
Y=b
aw=p
ax=o
ay=n
az=h
ba=aO
Z=q
aa=p
ab=aO
aA=u
aB=t
ac=i
ad=h
ae=o
af=n
ag=u
ah=t
bb=aO
goto h
j:if d==0{goto f
}
bF= *_i32(a,uint32(d)+40)
cK= *_i32(a,uint32(b)+36)
if bF==cK{goto ad
}
goto f
ae: *_i32(a,uint32(d)+40)=c
cS=base.B2i32(h<k)
if h<k{goto ak
}
aq=h
al: *_u16(a,uint32(d)+8)=uint16(aq)
cT=base.B2i32(j<i)
if j<i{goto am
}
ar=i
an: *_u16(a,uint32(d)+6)=uint16(ar)
cU=aq-ar
*_u16(a,uint32(d)+10)=uint16(cU)
if p<s{goto ao
}
as=p
ap:if r<q{goto aq
}
at=q
ar:bH=1
cV=int32(uint32(as-at)>>(uint(bH)%32))
*_u16(a,uint32(d)+4)=uint16(cV)
cW=int32(uint32(at+as)>>(uint(bH)%32))
*_u16(a,uint32(d)+2)=uint16(cW)
cX=int32(*_u8(a,uint32(d)))
if h<k{goto as
}
aP=t
at:if j<i{goto au
}
aQ=u
av:if n<w{goto aw
}
aR=n
ax:if v<o{goto ay
}
aS=o
az:cY=cX&254|base.B2i32((aP|aQ)&3!=0)&base.B2i32(aR-aS<aJ)
*_u8(a,uint32(d))=uint8(cY)
aU=ar
aV=at
aW=as
aX=aS
aY=aR
aZ=aq
a0=r
a1=s
a2=aQ
a3=aP
a4=j
a5=k
a6=v
a7=w
a8=A
a9=B
goto l
ak:aq=k
goto al
am:ar=j
goto an
ao:as=s
goto ap
aq:at=r
goto ar
as:aP=B
goto at
au:aQ=A
goto av
aw:aR=w
goto ax
ay:aS=v
goto az
af:C=p
goto ag
ah:D=q
goto ai
aj: *_i32(a,uint32(d)+40)=c
bM=1
cZ=int32(uint32(C-D)>>(uint(bM)%32))
*_u16(a,uint32(d)+4)=uint16(cZ)
c0=int32(uint32(D+C)>>(uint(bM)%32))
*_u16(a,uint32(d)+2)=uint16(c0)
aU=i
aV=q
aW=p
aX=o
aY=n
aZ=h
a0=D
a1=C
a2=u
a3=t
a4=j
a5=k
a6=v
a7=w
a8=A
a9=B
goto l
F:if X!=0{goto I
}
aC=1
goto G
H:c8= *_i32(a,uint32(c)+32)
y=au
c=c8
b=ab
O=av
d=Y
P=aw
H=ax
I=ay
z=az
an=ba
r=Z
s=aa
V=aA
W=aB
j=ac
k=ad
v=ae
w=af
A=ag
B=ah
X=aC
goto e
i:Q= *_i32(a,uint32(e))
if 1001<=uint32(Q){goto aA
}
*_i32(a,uint32(g)+28)=0
if uint32(Q)<=17{goto aB
}
bc= *_i32(a,uint32(e)+8)
aE= *_i32(a,uint32(e)+4)
if uint32(Q)<uint32(aE){aF=bc
ai=Q
goto g
}
bd=aE+int32(uint32(aE)>>2)+4
if bc==am{goto aC
}
cc=Fn30732(m,bl,44,aE,bd,bc,g+28)
a=m.M
dd=m.ExcPending
if dd!=0{goto n
}
*_i32(a,uint32(e)+8)=cc
cd= *_i32(a,uint32(g)+28)
if cd!=0{S=cd
goto a
}
ce=cc
aD: *_i32(a,uint32(e)+4)=bd
de= *_i32(a,uint32(e))
aF=ce
ai=de
g:cf=1
*_i32(a,uint32(e))=ai+cf
cg=44
f=aF+ai*cg
ch=0
*_u8(a,uint32(f))=uint8(ch)
dz= *_i64(a,uint32(g))
*_i64(a,uint32(f)+1)=dz
df= *_i32(a,uint32(g)+23)
*_i32(a,uint32(f)+24)=df
dA= *_i64(a,uint32(g)+16)
*_i64(a,uint32(f)+17)=dA
dB= *_i64(a,uint32(g)+8)
*_i64(a,uint32(f)+9)=dB
*_i64(a,uint32(f)+28)=32000
*_i32(a,uint32(f)+40)=c
*_i32(a,uint32(f)+36)=c
*_u8(a,uint32(f)+1)=uint8(aD)
if Y!=0{goto aE
}
ci=ch
aF:R= *_i32(a,uint32(c)+28)
be=int32(*_u16(a,uint32(c)))
bf=be&3
if bf!=0{goto aG
}
cj=R
aH:if bf!=0{goto aI
}
ck=R
aJ:bg= *_i32(a,uint32(c)+24)
dg= *_i32(a,uint32(c)+36)
if dg!=c{goto aK
}
*_u16(a,uint32(f)+2)=uint16(bg)
if bf!=0{goto aL
}
aM:bh=0
*_u16(a,uint32(f)+10)=uint16(bh)
*_u16(a,uint32(f)+8)=uint16(R)
*_u16(a,uint32(f)+6)=uint16(R)
cl=bh
cm=bh
aN:di= *_i32(a,uint32(c)+32)
y=R
c=di
b=cm
O=bg
d=ci
P=bg
H=ck
I=cj
z=R
an=cl
r=Z
s=aa
V=be
W=be
j=ac
k=ad
v=ae
w=af
A=ag
B=ah
aN=aD
X=aC
goto e
aA:b7=0
*_i32(a,uint32(e))=b7
S=b7
goto a
aB:b8= *_i32(a,uint32(e)+8)
if b8!=0{aF=b8
ai=Q
goto g
}
*_i32(a,uint32(e)+4)=18
*_i32(a,uint32(e)+8)=am
aF=am
ai=Q
goto g
aC:b9=0
ca=Fn30732(m,bl,44,b9,bd,b9,g+28)
a=m.M
db=m.ExcPending
if db!=0{goto n
}
*_i32(a,uint32(e)+8)=ca
cb= *_i32(a,uint32(g)+28)
if cb!=0{S=cb
goto a
}
base.MemoryCopy(m,ca,am,int32(792))
dc= *_i32(a,uint32(e)+8)
ce=dc
goto aD
n:return 0
aE:ci=f-cg
goto aF
aG:cj= -32000
goto aH
aI:ck=32000
goto aJ
aK:cl=cf
cm=f
goto aN
aL:dh=1
*_u8(a,uint32(f))=uint8(dh)
goto aM
t:if aH<aj{goto aO
}
aP:dm= *_i32(a,uint32(bj)+32)
cr= *_i32(a,uint32(dm)+28)
if cr<=ak{goto d
}
cs=E+10
dn=int32(*_u16(a,uint32(cs)))
do=dn+int32(uint32(cr-ak)>>1)
*_u16(a,uint32(cs))=uint16(do)
goto d
aO:cq=E+10
dk=int32(*_u16(a,uint32(cq)))
dl=dk+int32(uint32(aj-aH)>>1)
*_u16(a,uint32(cq))=uint16(dl)
goto aP
u:ct=E+10
dp=int32(*_u16(a,uint32(ct)))
dq=dp+int32(uint32(aH-aj)>>1)
*_u16(a,uint32(ct))=uint16(dq)
goto v
}
func Fn32352(m*base.Module,l0 int32,l1 int32,l2 int32,l3 float64,l4 int32){a:=m.M
var Y,cm,d,cn,co,aU,cp,cq,cr,cs,ct,cu,cv,cw,cx,cy int32
var aV,cz,cA,cB,p,aW,cC,n,cD,cE,cF,j,cG,aX,cH,cI int32
var cJ,Z,cK,aY,F,aa,cL,aZ,cM,ab,ac,cN,ad,ae,cO,t int32
var a0,af,a1,cP,ag,G,a2,a3,ah,a4,a5,a6,q,cQ,a7,ai int32
var cR,u,cS,aj,ak,a8,a9,al,ba,am,bb,bc,bd,be,bf,v int32
var bg,bh,an,ao,cT,H,bi,bj,bk,ap,cU,cV,I,w,aq,cW int32
var ar,x,bl,as,bm,at,bn,J,cX,au,cY,K,cZ,av,aw,c0 int32
var ax,c1,bo,y,bp,ay,bq,c2,az,L,br,bs,aA,bt,bu,bv int32
var r,c3,bw,aB,c4,z,c5,aC,aD,bx,by,aE,bz,aF,bA,bB int32
var bC,bD,bE,A,bF,bG,c6,N,bH,bI,bJ,O,c7,bK,c8,c9 int32
var da,P,bL,s,db,dc,dd,de,df,bM,Q,dg,aG,dh,di,bN int32
var dj,dk,dl,dm,dn,do,bO,aH,dp,b,aI,dq,f,dr,ds,dt int32
var aJ,c,aK,R,du,bP,dv,dw,dx,dy,dz,dA,dB,aL,dC,dD int32
var dE,dF,bQ,dG,dH,dI,dJ,dK,dL,dM,dN,bR,dO,dP,dQ,dR int32
var dS,dT,dU,dV,dW,dX,dY,o,e,dZ,h,d0,d1,S,B,aM int32
var bS,bT,bU,d2,bV,bW,bX,bY,bZ,aN,b0,b1,b2,b3,d3,b4 int32
var aO,b5,b6,d4,aP,b7,d5,b8,i,l,d6,b9,ca,d7,cb,d8 int32
var cc,d9,aQ,ea,T,cd,ce,eb,ec int32
var C,D,E,aR,ed,ee,ef,U,cf,g,aS,eg,cg,ch,aT,eh int64
var V int64
var ei,ej,k,ci,cj,ck,W,ek,cl,el,X float64
_,_,_,_,_,_,_=cU,dn,dt,dK,dR,dV,d0
Y=0
C=0
cm=m.G0
d=cm-112
m.G0=d
cn= *_i32(a,uint32(l4))
if Y<cn{goto s
}
cs= *_i32(a,uint32(l1)+8)
if cs!=0{goto i
}
ct= *_i32(a,uint32(l1)+4)
cu= *_i32(a,uint32(l1)+12)
cv=Fn33115(m,ct+76,cu,l4)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
*_i32(a,uint32(l1)+8)=cv
cx= *_i32(a,uint32(l4))
if cx<=0{goto i
}
*_i32(a,uint32(d)+104)=25852464
cy=8
*_u16(a,uint32(l0)+4)=uint16(cy)
*_i32(a,uint32(l0))=26254004
aV= *_i32(a,uint32(d+104))
if aV==0{goto t
}
cA=168
*_i32(a,uint32(l0)+16)=aV
*_u16(a,uint32(l0)+4)=uint16(cA)
*_i32(a,uint32(l0)+12)=5
u:cB= *_i32(a,uint32(d)+104)
*_i32(a,uint32(d)+20)=cB
c:m.G0=d+112
return
s: *_i32(a,uint32(d)+108)=25852464
co=8
*_u16(a,uint32(l0)+4)=uint16(co)
*_i32(a,uint32(l0))=26254004
aU= *_i32(a,uint32(d+108))
if aU==0{goto v
}
cq=168
*_i32(a,uint32(l0)+16)=aU
*_u16(a,uint32(l0)+4)=uint16(cq)
*_i32(a,uint32(l0)+12)=5
w:cr= *_i32(a,uint32(d)+108)
*_i32(a,uint32(d)+24)=cr
goto c
v:cp=2
*_u16(a,uint32(l0)+4)=uint16(cp)
goto w
i:p= *_i32(a,uint32(l1)+4)
aW= *_i32(a,uint32(l2))
cC=m.G0
n=cC-80
m.G0=n
*_i32(a,uint32(n)+12)=25852464
cD= *_i32(a,uint32(p)+188)
cE= *_i32(a,uint32(cD+aW<<4))
cF= *_i32(a,uint32(p)+192)
j=n+16
cG=8
*_u16(a,uint32(j)+4)=uint16(cG)
*_i32(a,uint32(j))=26254004
aX= *_i32(a,uint32(n+12))
if aX==0{goto x
}
cI=168
*_i32(a,uint32(j)+16)=aX
*_u16(a,uint32(j)+4)=uint16(cI)
*_i32(a,uint32(j)+12)=5
y:cJ= *_i32(a,uint32(n)+12)
*_i32(a,uint32(n)+8)=cJ
Z=p+120
cK= *_i32(a,uint32(p)+188)
aY=cK
F=aW+base.B2i32(cE&-2==12)
z:aa=aY+F<<4
cL= *_i32(a,uint32(aa))
if cL==6{ap=Y
goto j
}
aZ=int32(*_u16(a,uint32(j)+4))
if aZ&1!=0{goto A
}
ab= *_i32(a,uint32(aa)+4)
ac=int32(*_u16(a,uint32(aa)+8))
cN= *_i32(a,uint32(j)+16)
ad=base.I32_extend16_s(aZ)
if ad&2!=0{goto B
}
ae=cN
C:cO= *_i32(a,uint32(j)+8)
if ad<0{goto D
}
t=ad>>5
E:a0=0
if a0<t{goto F
}
af=a0
G:a1=int32(*_u16(a,uint32(Z)+4))
if a1&1!=0{v=255
goto d
}
cP= *_i32(a,uint32(Z)+8)
ag=base.I32_extend16_s(a1)
if ag<0{goto H
}
G=ag>>5
I:if ab<G{goto J
}
a2=G
K:a3=0
if a3<=ab{goto L
}
ah=a3
M:a4=G-ah
if ac<a4{goto N
}
a5=a4
O:a6=0
if a6<=ac{goto P
}
q=a6
Q:if ae==0{goto R
}
cQ= *_i32(a,uint32(Z)+16)
a7=t&(t>>31)<<1
ai=ae+a7
if af<0{goto S
}
u=af
T:cS=base.B2i32(q<u)
aj=base.B2i32(u<q)-cS
if q<u{goto U
}
ak=u
V:if ak<=0{v=aj
goto d
}
if ag&2!=0{goto W
}
a8=cQ
X:a9=ah<<1+a8
if a9==ai{v=aj
goto d
}
al=a9
ba=ak+1
am=ai
Y:bb=int32(*_u16(a,uint32(al)))
bc=int32(*_u16(a,uint32(am)))
if bb==bc{goto Z
}
v=int32(uint32(bb-bc)>>15)|1
d:bg=base.I32_extend8_s(v)
aa:bh=bg
ab:an=F+1
if bh==0{goto ac
}
ao= *_i32(a,uint32(p)+188)
cT= *_i32(a,uint32(ao+an<<4))
if cT&-2==12{goto ad
}
H=an
ae:bi= *_i32(a,uint32(ao+H<<4)+12)
if H<bi{goto af
}
bj=H
ag:bk=bj+1
if bk<cF{aY=ao
F=bk
goto z
}
ap=Y
j:cU=Fn35521(m,j)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
m.G0=n+80
I= *_i32(a,uint32(l2)+4)
w= *_i32(a,uint32(l1)+4)
aq=w+120
cW= *_i32(a,uint32(w)+188)
ar=ap
x=cW
ah:bl=ar
as=ar<<4
ai:bm=16
at=as+bm
bn=1
J=bl+bn
cX= *_i32(a,uint32(as+x+bm))
switch cX-bn{case 0:goto aj
default:bl=J
as=at
goto ai
case 3:goto ak
case 4:goto al
}
a:return
t:cz=2
*_u16(a,uint32(l0)+4)=uint16(cz)
goto u
k: *_i32(a,uint32(l2)+112)=O
if O<=0{goto l
}
c7= *_i32(a,uint32(l1)+4)
bK= *_i32(a,uint32(c7)+244)
if bK==0{goto l
}
c8=Fn35250(m,bK,O)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
*_i32(a,uint32(l2)+116)=c8
l:da= *_i32(a,uint32(l2)+116)
if da==0{goto am
}
an:aG=l2+8
ei=Fn32048(m,aG,l4)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
if base.F64_ne(ei,l3)!=0{goto ao
}
dm= *_i32(a,uint32(l2)+116)
dn=Fn32064(m,dm,aG,l2+120,l4)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
bO= *_i32(a,uint32(l2)+116)
if bO==0{goto m
}
aH=Fn15043(m,bO,25842296,25838992,0)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
if aH==0{goto m
}
b=d+32
D=0
*_i64(a,uint32(b)+8)=D
aI=0
*_u8(a,uint32(b)+4)=uint8(aI)
*_u16(a,uint32(b)+16)=uint16(aI)
*_i64(a,uint32(b)+24)=D
*_i64(a,uint32(b)+32)=D
*_i64(a,uint32(b)+40)=D
*_i64(a,uint32(b)+48)=D
*_u16(a,uint32(b)+56)=uint16(aI)
*_i32(a,uint32(b))=25855028
dq=m.G0
f=dq-368
m.G0=f
dr= *_i32(a,uint32(l4))
if 0<dr{goto n
}
ds= *_i32(a,uint32(aH)+112)
if ds==0{goto ap
}
*_i32(a,uint32(f))=25842336
dt=Fn32068(m,f+4)
a=m.M
aJ=0
*_i32(a,uint32(f)+280)=aJ
*_u8(a,uint32(f)+148)=uint8(aJ)
*_i32(a,uint32(f)+144)=8
*_i32(a,uint32(f)+140)=f+152
*_u8(a,uint32(f)+136)=uint8(aJ)
*_i32(a,uint32(f))=25858020
c=f+288
E=0
*_i64(a,uint32(c)+8)=E
aK=0
*_u8(a,uint32(c)+4)=uint8(aK)
*_u16(a,uint32(c)+16)=uint16(aK)
*_i64(a,uint32(c)+24)=E
*_i64(a,uint32(c)+32)=E
*_i64(a,uint32(c)+40)=E
*_i64(a,uint32(c)+48)=E
*_u16(a,uint32(c)+56)=uint16(aK)
*_i32(a,uint32(c))=25855028
R=f+352
du=17
*_u8(a,uint32(R)+10)=uint8(du)
bP=0
*_u16(a,uint32(R)+8)=uint16(bP)
*_i32(a,uint32(R)+4)=bP
*_i32(a,uint32(R))=25849780
*_i32(a,uint32(f)+364)=9844351
Fn32057(m,aG,c,l4)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
dw= *_i32(a,uint32(aH)+112)
Fn32450(m,dw+752,f,l4)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
if b!=c{goto aq
}
ar:dK=Fn32623(m,f)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
n:m.G0=f+368
dM= *_i32(a,uint32(l4))
if 0<dM{goto as
}
dT= *_i32(a,uint32(l1)+8)
Fn33117(m,l0,dT,b)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
dV=Fn32393(m,b)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
goto c
x:cH=2
*_u16(a,uint32(j)+4)=uint16(cH)
goto y
A:cM=int32(*_u8(a,uint32(p)+124))
bh=(cM^ -1)&1
goto ab
B:ae=n+22
goto C
D:t=cO
goto E
F:af=t
goto G
H:G=cP
goto I
J:a2=ab
goto K
L:ah=a2
goto M
N:a5=ac
goto O
P:q=a5
goto Q
R:bg=base.I32_extend8_s(base.B2i32(q!=0))
goto aa
S:cR=Fn35766(m,ai+a7)
a=m.M
u=cR
goto T
U:ak=q
goto V
W:a8=p+126
goto X
Z:bd=2
be=1
bf=ba-be
if be<bf{al=al+bd
ba=bf
am=am+bd
goto Y
}
v=aj
goto d
ac:ap=an
goto j
ad:H=F+2
goto ae
af:bj=bi
goto ag
o:O=bJ
goto k
ak:bJ= -1
goto o
aj:O=0
goto k
al:au=at+x
cY=int32(*_u16(a,uint32(au+10)))
if 1<uint32(cY){N=x
goto p
}
K=int32(*_u16(a,uint32(I)+4))
if uint32(K)<32{N=x
goto p
}
if K&1!=0{goto at
}
av= *_i32(a,uint32(au+20))
aw=int32(*_u16(a,uint32(au+24)))
c0= *_i32(a,uint32(I)+16)
if K&2!=0{goto au
}
ax=c0
av:c1= *_i32(a,uint32(I)+8)
bo=base.I32_extend16_s(K)
if bo<0{goto aw
}
y=bo>>5
ax:bp=0
if bp<y{goto ay
}
ay=bp
az:bq=int32(*_u16(a,uint32(aq)+4))
if bq&1!=0{A=255
goto e
}
c2= *_i32(a,uint32(aq)+8)
az=base.I32_extend16_s(bq)
if az<0{goto aA
}
L=az>>5
aB:if av<L{goto aC
}
br=L
aD:bs=0
if bs<=av{goto aE
}
aA=bs
aF:bt=L-aA
if aw<bt{goto aG
}
bu=bt
aH:bv=0
if bv<=aw{goto aI
}
r=bv
aJ:if ax==0{goto aK
}
c3= *_i32(a,uint32(aq)+16)
bw=y&(y>>31)<<1
aB=ax+bw
if ay<0{goto aL
}
z=ay
aM:c5=base.B2i32(r<z)
aC=base.B2i32(z<r)-c5
if r<z{goto aN
}
aD=z
aO:if aD<=0{A=aC
goto e
}
if az&2!=0{goto aP
}
bx=c3
aQ:by=aA<<1+bx
if by==aB{A=aC
goto e
}
aE=by
bz=aD+1
aF=aB
aR:bA=int32(*_u16(a,uint32(aE)))
bB=int32(*_u16(a,uint32(aF)))
if bA==bB{goto aS
}
A=int32(uint32(bA-bB)>>15)|1
e:bF=base.I32_extend8_s(A)
aT:bG=bF
aU:if bG==0{bJ=J
goto o
}
c6= *_i32(a,uint32(w)+188)
N=c6
p:bH= *_i32(a,uint32(at+N+12))
if J<bH{goto aV
}
bI=J
aW:ar=bI
x=N
goto ah
at:cZ=int32(*_u8(a,uint32(w)+124))
bG=(cZ^ -1)&1
goto aU
au:ax=I+6
goto av
aw:y=c1
goto ax
ay:ay=y
goto az
aA:L=c2
goto aB
aC:br=av
goto aD
aE:aA=br
goto aF
aG:bu=aw
goto aH
aI:r=bu
goto aJ
aK:bF=base.I32_extend8_s(base.B2i32(r!=0))
goto aT
aL:c4=Fn35766(m,aB+bw)
a=m.M
z=c4
goto aM
aN:aD=r
goto aO
aP:bx=w+126
goto aQ
aS:bC=2
bD=1
bE=bz-bD
if bD<bE{aE=aE+bC
bz=bE
aF=aF+bC
goto aR
}
A=aC
goto e
aV:bI=bH
goto aW
am:P= *_i32(a,uint32(l1)+4)
bL= *_i32(a,uint32(P)+236)
if bL!=0{Q=bL
goto f
}
s=Fn32781(m,P+76,l4)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
*_i32(a,uint32(P)+236)=s
dc= *_i32(a,uint32(l4))
if 0<dc{goto aX
}
if s!=0{Q=s
goto f
}
*_i32(a,uint32(l4))=7
Q=0
f:dg=1
*_u8(a,uint32(l2)+184)=uint8(dg)
*_i32(a,uint32(l2)+116)=Q
goto an
aX:if s!=0{goto aY
}
aZ:bM=0
*_i32(a,uint32(P)+236)=bM
Q=bM
goto f
aY:dd= *_i32(a,uint32(s))
de= *_i32(a,uint32(dd)+4)
m.T0[de].(func(*base.Module,int32))(m,s)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
goto aZ
ao: *_i32(a,uint32(l4))=5
*_i32(a,uint32(d)+100)=25852464
di=8
*_u16(a,uint32(l0)+4)=uint16(di)
*_i32(a,uint32(l0))=26254004
bN= *_i32(a,uint32(d+100))
if bN==0{goto a0
}
dk=168
*_i32(a,uint32(l0)+16)=bN
*_u16(a,uint32(l0)+4)=uint16(dk)
*_i32(a,uint32(l0)+12)=5
a1:dl= *_i32(a,uint32(d)+100)
*_i32(a,uint32(d)+12)=dl
goto c
a0:dj=2
*_u16(a,uint32(l0)+4)=uint16(dj)
goto a1
m:dX= *_i32(a,uint32(l1)+8)
dY=m.G0
o=dY-80
m.G0=o
e=o+16
*_i32(a,uint32(e)+4)=25874604
*_i32(a,uint32(e))=25874572
dZ=m.G0
h=dZ-48
m.G0=h
k=base.F64_abs(l3)
if base.F64_eq(base.F64_trunc(k),k)!=0{l=0
g=C
goto b
}
ci=base.F64_mul(k,float64(10))
if base.F64_eq(base.F64_trunc(ci),ci)!=0{i=1
goto g
}
cj=base.F64_mul(k,float64(100))
if base.F64_eq(base.F64_trunc(cj),cj)!=0{i=2
goto g
}
ck=base.F64_mul(k,float64(1000))
if base.F64_eq(base.F64_trunc(ck),ck)!=0{i=3
goto g
}
U=0
*_i64(a,uint32(h)+38)=U
*_i64(a,uint32(h)+32)=U
*_i64(a,uint32(h)+24)=U
*_i64(a,uint32(h)+16)=U
*_f64(a,uint32(h))=k
d0=Fn37958(m,h+16,30,8996405,h)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
S=h+34
q:B=S+1
aM=int32(*_i8(a,uint32(S)))
bS=aM&255
if bS==32{S=B
goto q
}
if 4294967290<uint32(aM-14){S=B
goto q
}
bT=1
switch bS-43{case 0:bU=bT
goto r
default:case 2:goto a2
}
bV=B-1
bW=aM
bX=bT
a3:bY=0
bZ=bW-48
if uint32(bZ)<=9{goto a4
}
aO=bY
a5:if bX!=0{goto a6
}
b5=aO
a7:b6=15
d4=int32(*_u8(a,uint32(h)+32))
if d4==48{goto a8
}
b8=b6
a9:i=b8-b5
g:if base.F64_eq(base.F64_trunc(l3),l3)!=0{l=i
g=C
goto b
}
if i==0{l=i
g=C
goto b
}
if 9218868437227405312<uint64(base.I64_reinterpret_f64(l3)&9223372036854775807){l=i
g=C
goto b
}
if base.F64_eq(l3,math.Float64frombits(uint64(0x7ff0000000000000)))!=0{l=i
g=C
goto b
}
W=base.F64_sub(k,base.F64_floor(k))
switch i-1{case 0:goto ba
case 1:goto bb
case 2:goto bc
default:}
ek=Fn37887(m,float64(10),base.F64_convert_i32_s(i))
a=m.M
cl=base.F64_floor(base.F64_add(base.F64_mul(W,ek),float64(0.5)))
if base.F64_ge(cl,float64(9.223372036854776e+18))!=0{goto bd
}
cf=base.I64_trunc_sat_f64_s(cl)
be:l=i
g=cf
b: *_f64(a,uint32(e)+8)=k
d6=base.F64_lt(l3,float64(0))
*_u8(a,uint32(e)+53)=uint8(d6)
*_u8(a,uint32(e)+54)=uint8(base.B2i32(9218868437227405312<uint64(base.I64_reinterpret_f64(k)&9223372036854775807)))
el= *_f64(a,uint32(e)+8)
b9=base.F64_eq(base.F64_abs(el),math.Float64frombits(uint64(0x7ff0000000000000)))
ca=0
*_i32(a,uint32(e)+48)=ca
*_u8(a,uint32(e)+55)=uint8(b9)
d7=int32(*_u8(a,uint32(e)+54))
if(b9|d7)&255==ca{goto bf
}
bg:cb=0
*_u8(a,uint32(e)+52)=uint8(cb)
aS=0
*_i64(a,uint32(e)+40)=aS
*_i64(a,uint32(e)+24)=aS
*_i32(a,uint32(e)+16)=cb
V=aS
h: *_i64(a,uint32(e)+32)=V
m.G0=h+48
cc= *_i32(a,uint32(dX)+4)
if cc==0{goto bh
}
Fn33116(m,l0,cc,o+16)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
bi:m.G0=o+80
goto c
ap: *_i32(a,uint32(l4))=7
goto n
aq:dy=int32(*_u8(a,uint32(b)+56))
if dy==1{goto bj
}
bk:aR=0
*_i64(a,uint32(b)+48)=aR
aL=0
*_i32(a,uint32(b)+44)=aL
*_i32(a,uint32(b)+32)=aL
*_i64(a,uint32(b)+24)=aR
*_u8(a,uint32(b)+17)=uint8(aL)
*_i64(a,uint32(b)+8)=aR
dC=int32(*_u8(a,uint32(c)+56))
if dC==1{goto bl
}
ed= *_i64(a,uint32(c)+48)
*_i64(a,uint32(b)+48)=ed
bm:dG=int32(*_u8(a,uint32(c)+4))
*_u8(a,uint32(b)+4)=uint8(dG)
dH= *_i32(a,uint32(c)+40)
*_i32(a,uint32(b)+40)=dH
ee= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=ee
ej= *_f64(a,uint32(c)+24)
*_f64(a,uint32(b)+24)=ej
ef= *_i64(a,uint32(c)+32)
*_i64(a,uint32(b)+32)=ef
dI=int32(*_u16(a,uint32(c)+16))
*_u16(a,uint32(b)+16)=uint16(dI)
dJ= *_i32(a,uint32(c)+44)
*_i32(a,uint32(b)+44)=dJ
goto ar
bj:dz= *_i32(a,uint32(b)+48)
Fn34280(m,dz)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
dB=0
*_u8(a,uint32(b)+56)=uint8(dB)
goto bk
bl:dD=1
*_u8(a,uint32(b)+56)=uint8(dD)
dE= *_i32(a,uint32(c)+48)
*_i32(a,uint32(b)+48)=dE
dF= *_i32(a,uint32(c)+52)
*_i32(a,uint32(b)+52)=dF
bQ=0
*_u8(a,uint32(c)+56)=uint8(bQ)
*_i32(a,uint32(c)+48)=bQ
goto bm
as: *_i32(a,uint32(d)+28)=25852464
dN=8
*_u16(a,uint32(l0)+4)=uint16(dN)
*_i32(a,uint32(l0))=26254004
bR= *_i32(a,uint32(d+28))
if bR==0{goto bn
}
dP=168
*_i32(a,uint32(l0)+16)=bR
*_u16(a,uint32(l0)+4)=uint16(dP)
*_i32(a,uint32(l0)+12)=5
bo:dQ= *_i32(a,uint32(d)+28)
*_i32(a,uint32(d)+16)=dQ
dR=Fn32393(m,b)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
goto c
bn:dO=2
*_u16(a,uint32(l0)+4)=uint16(dO)
goto bo
r:d2=int32(*_i8(a,uint32(B)))
bV=B
bW=d2
bX=bU
goto a3
a2:bU=0
goto r
a4:aN=bV+1
b0=bZ
b1=bY
bp:b2=10
b3=b1*b2-b0
d3=int32(*_i8(a,uint32(aN)))
b4=d3-48
if uint32(b4)<uint32(b2){aN=aN+1
b0=b4
b1=b3
goto bp
}
aO=b3
goto a5
a6:b5=0-aO
goto a7
a8:aP=b6
bq:b7=aP-1
d5=int32(*_u8(a,uint32(aP+(h+16))))
if d5==48{aP=b7
goto bq
}
b8=b7
goto a9
bc:l=3
g=base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(W,float64(1000)),float64(0.5)))
goto b
bb:l=2
g=base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(W,float64(100)),float64(0.5)))
goto b
ba:l=1
g=base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(W,float64(10)),float64(0.5)))
goto b
bd:cf=9223372036854775807
goto be
br: *_i64(a,uint32(e)+24)=g
*_i32(a,uint32(e)+16)=l
*_i64(a,uint32(e)+40)=base.I64_trunc_sat_f64_s(X)
d8=base.F64_eq(X,base.F64_trunc(X))
*_u8(a,uint32(e)+52)=uint8(d8)
if g==0{goto bs
}
eg=base.I64_rem_s(g,int64(10))
if eg!=0{V=g
goto h
}
cg=g
bt:ch=10
aT=base.I64_div_s(cg,ch)
eh=base.I64_rem_s(aT,ch)
if eh==0{cg=aT
goto bt
}
V=aT
goto h
bf:X= *_f64(a,uint32(e)+8)
if base.F64_gt(base.F64_abs(X),float64(9.223372036854776e+18))==0{goto br
}
goto bg
bs:V=0
goto h
bh: *_i32(a,uint32(o)+76)=25874288
d9=8
*_u16(a,uint32(l0)+4)=uint16(d9)
*_i32(a,uint32(l0))=26254004
aQ= *_i32(a,uint32(o+76))
if aQ==0{goto bu
}
T=Fn35766(m,aQ)
a=m.M
cd=int32(*_u16(a,uint32(l0)+4))
if T<=1023{goto bv
}
*_i32(a,uint32(l0)+8)=T
ce=cd| -32
bw: *_i32(a,uint32(l0)+16)=aQ
*_u16(a,uint32(l0)+4)=uint16(ce)
*_i32(a,uint32(l0)+12)=T+1
bx:eb= *_i32(a,uint32(o)+76)
*_i32(a,uint32(o)+12)=eb
goto bi
bu:ea=2
*_u16(a,uint32(l0)+4)=uint16(ea)
goto bx
bv:ce=cd&31|T<<5
goto bw
}
func Fn34367(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var aY,h1,h2,h3,d,ej,h4,cE,ek,el,cF,cG,em,l,en,aZ int32
var a0,cH,a1,cI,cJ,eo,E,a2,a3,a4,h5,ep,eq,er,es,F int32
var et,cK,eu,ev,h6,ew,ap,aq,ex,ey,h7,h8,h9,ez,n,a5 int32
var a6,cL,a7,cM,cN,eA,G,a8,a9,ba,ia,eB,eC,eD,eE,H int32
var eF,cO,eG,eH,ib,eI,ar,as,bb,bc,eJ,eK,eL,e,i,f int32
var o,g,ic,eM,eN,cP,cQ,eO,p,eP,bd,be,cR,bf,cS,cT int32
var eQ,I,bg,bh,bi,id,eR,eS,eT,eU,J,eV,cU,eW,eX,ie int32
var eY,at,K,eZ,e0,s,ig,t,ih,ii,ij,e1,e2,e3,ik,L int32
var e4,e5,q,bj,bk,cV,bl,cW,cX,e6,N,bm,bn,bo,il,e7 int32
var e8,e9,fa,O,fb,cY,fc,fd,im,fe,au,av,bp,cZ,ff,in int32
var io,ip,iq,bq,aw,c0,c1,c2,fg,fh,fi,ir,is,it,iu,c int32
var iv,iw,ix,c3,c4,fj,c5,c6,fk,fl,br,bs,c7,bt,c8,c9 int32
var fm,P,bu,bv,bw,iy,fn,fo,fp,fq,Q,fr,da,fs,ft,iz int32
var fu,ax,ay,fv,db,dc,fw,fx,bx,by,dd,bz,de,df,fy,R int32
var bA,bB,bC,iA,fz,fA,fB,fC,S,fD,dg,fE,fF,iB,fG,az int32
var T,fH,fI,u,iC,v,iD,iE,iF,fJ,fK,fL,iG,U,dh,fM int32
var bD,bE,di,bF,dj,dk,fN,V,bG,bH,bI,iH,fO,fP,fQ,fR int32
var W,fS,dl,fT,fU,iI,fV,aA,aB,fW,bJ,bK,dm,bL,dn,do int32
var fX,X,bM,bN,bO,iJ,fY,fZ,f0,f1,Y,f2,dp,f3,f4,iK int32
var f5,aC,aD,iL,aE,bP,dq,bQ,dr,ds,f6,Z,bR,bS,bT,iM int32
var f7,f8,f9,ga,aa,gb,dt,gc,gd,iN,ge,aF,aG,iO,gf,gg int32
var w,iP,x,iQ,iR,iS,gh,gi,gj,iT,aH,du,gk,dv,dw,dx int32
var aI,iU,iV,iW,gl,iX,dy,iY,b,iZ,i0,i1,dz,gm,gn,i2 int32
var i3,dA,i4,i5,bU,gp,gq,gr,i6,gs,dB,dC,gt,bV,bW,dD int32
var bX,dE,dF,gu,ab,bY,bZ,b0,i7,gv,gw,gx,gy,ac,gz,dG int32
var gA,gB,i8,gC,aJ,aK,gD,b1,b2,dH,b3,dI,dJ,gE,ad,b4 int32
var b5,b6,i9,gF,gG,gH,gI,ae,gJ,dK,gK,gL,ja,gM,aL,aM int32
var dL,gN,gO,aN,dM,gP,b7,b8,dN,b9,dO,dP,gQ,af,ca,cb int32
var cc,jb,gR,gS,gT,gU,ag,gV,dQ,gW,gX,jc,gY,aO,aP,jd int32
var je,jf,dR,gZ,dS,dT,g0,cd,ce,dU,cf,dV,dW,g1,ah,cg int32
var ch,ci,jg,g2,g3,g4,g5,ai,g6,dX,g7,g8,jh,g9,aQ,aR int32
var ha,ji,aS,cj,dY,ck,dZ,jj,aj,cl,cm,cn,jk,hb,jl,hc int32
var ak,hd,d0,he,hf,jm,hg,hh,hi,y,jn,z,jo,jp,jq,hj int32
var hk,hl,jr,aT,d1,aU,d2,hm,js,jt,aV,co,d3,cp,d4,ju int32
var al,cq,cr,cs,jv,hn,jw,ho,am,hp,d5,hq,hr,jx,d6,hs int32
var A,jy,B,jz,jA,jB,ht,hu,hv,jC,r,hw,d7,ct,hx,jD int32
var jE,jF,aW,cu,d8,cv,d9,jG,an,cw,cx,cy,jH,hy,jI,hz int32
var ao,hA,ea,hB,hC,jJ,hD,hE,hF,C,jK,D,jL,jM,jN,hG int32
var hH,hI,jO,aX,eb,hJ,ec,cz,hK,hL,hM,jP,jQ,jR,jS,jT int32
var jU,cA,ed,ee,jV,jW,hN,jX,jY,hO,jZ,j0,hP,hQ,ef,j1 int32
var j2,j3,hR,eg,j4,j5,hS,j6,hT,j7,hU,hV,hW,j8,j9,ka int32
var hX,cB,hY,j,h,k,hZ,cC,kb,kc int32
var kd,eh,h0,cD,ei int64
_,_,_,_=jm,jx,jJ,kb
aY=0
h1=m.G0
h2=m.G4
if h1-h2<65536{goto aH
}
h3=m.G0
d=h3-32
m.G0=d
ej=0
*_i32(a,uint32(d)+12)=ej
h4= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(d)+16)=h4
kd= *_i64(a,uint32(l0)+12)
*_i64(a,uint32(d)+20)=kd
cE= -1
ek= *_i32(a,uint32(l1))
el=int32(*_u8(a,uint32(ek)))
if el==ej{bb=cE
bc=aY
goto P
}
cF=ek+1
cG=el
aI:em=int32(*_u8(a,uint32(cF)))
if em==0{goto aJ
}
ez=cG&255
n=d+12
a5= *_i32(a,uint32(n)+8)
if a5==0{goto aK
}
a6=a5+1
cL=int32(uint32(ez)>>23)&256+ez
a7=int32(*_u8(a,uint32(a5)))
cM= *_i32(a,uint32(n)+12)
if 0<=cM{goto aL
}
if 16<=uint32(a7){goto aM
}
eG=a7
eH=a6
aN:ib=Fn34231(m,n,eH,eG,cL)
a=m.M
as=ib
t:if as&1!=0{cF=cF+1
cG=em
goto aI
}
bb=cE
bc=aY
P:if 0<l3{eh=0
eJ=bb
eK=bc
goto ay
}
cC= -224
Q:kb=Fn32234(m,d+12)
a=m.M
kc=m.ExcPending
if kc!=0{goto b
}
m.G0=d+32
return cC
aH:base.Wasm_trap_unreachable()
for{}
ay:eL= -1
e=l4
i=eL
f=eL
o=aY
aO:g= *_i32(a,uint32(l2+o<<2))
if eK==0{bp=eJ
goto az
}
if o!=0{goto aP
}
aQ:eM= *_i32(a,uint32(g))
eN=int32(*_u8(a,uint32(eM)))
if eN==0{goto R
}
cP=eM+1
cQ=eN
aR:eO=int32(*_u8(a,uint32(cP)))
if eO==0{goto aS
}
e5=cQ&255
q=d+12
bj= *_i32(a,uint32(q)+8)
if bj==0{goto aT
}
bk=bj+1
cV=int32(uint32(e5)>>23)&256+e5
bl=int32(*_u8(a,uint32(bj)))
cW= *_i32(a,uint32(q)+12)
if 0<=cW{goto aU
}
if 16<=uint32(bl){goto aV
}
fc=bl
fd=bk
aW:im=Fn34231(m,q,fd,fc,cV)
a=m.M
av=im
u:if av&1!=0{cP=cP+1
cQ=eO
goto aR
}
R:cZ=0
ff=1
in= *_i32(a,uint32(l1))
io= *_i32(a,uint32(g))
ip=Fn37990(m,in,io)
a=m.M
if ip==cZ{goto aX
}
iq= *_i32(a,uint32(l0)+36)
bq=iq
aw=cZ
c0=ff
aA:if l5==1{goto aY
}
c1=bq
aZ:c2=(e+7)>>3
if c2<c1{j=e
h=i
k=f
goto a
}
fg=c0^ -1
fh=0
if fg&base.B2i32(aw==fh)==fh{goto a0
}
c=d+12
iv= *_i32(a,uint32(d)+20)
iw= *_i32(a,uint32(d)+16)
ix= *_i32(a,uint32(d)+24)
h0=base.I64_extend_i32_s(iv-iw)|base.I64_extend_i32_u(ix+2)<<59
c3= *_i32(a,uint32(g)+4)
c4= *_i32(a,uint32(l1)+4)
fj=int32(*_u8(a,uint32(c4)))
if fj==0{goto c
}
c5=fj
c6=c4+1
a1:fk=int32(*_u8(a,uint32(c6)))
if fk==0{goto a2
}
fW=c5&255
bJ= *_i32(a,uint32(c)+8)
if bJ==0{goto a3
}
bK=bJ+1
dm=int32(uint32(fW)>>23)&256+fW
bL=int32(*_u8(a,uint32(bJ)))
dn= *_i32(a,uint32(c)+12)
if 0<=dn{goto a4
}
if 16<=uint32(bL){goto a5
}
f3=bL
f4=bK
a6:iK=Fn34231(m,c,f4,f3,dm)
a=m.M
aD=iK
v:if aD&1!=0{c5=fk
c6=c6+1
goto a1
}
c:iL= *_i32(a,uint32(c)+4)
aE=iL+base.I32_wrap_i64(h0)
*_i32(a,uint32(c)+8)=aE
*_i32(a,uint32(c)+12)=base.I32_wrap_i64(int64(uint64(h0)>>59))-2
if aE==0{goto a7
}
bP=aE+1
dq=42
bQ=int32(*_u8(a,uint32(aE)))
dr= *_i32(a,uint32(c)+12)
if 0<=dr{goto a8
}
if 16<=uint32(bQ){goto a9
}
gc=bQ
gd=bP
ba:iN=Fn34231(m,c,gd,gc,dq)
a=m.M
aG=iN
w:iO=Fn37990(m,c4,c3)
a=m.M
if iO!=0{goto bb
}
du=0
bc:if aG==2{goto bd
}
gk=du
be:dv=gk
bf:dw=dv
dx=dv& -257
aB:aI=dx+c1
if c2<aI{j=e
h=i
k=f
goto a
}
iU= *_i32(a,uint32(l1)+8)
iV= *_i32(a,uint32(g)+8)
iW=Fn37990(m,iU,iV)
a=m.M
if iW==0{ec=aI
goto aC
}
gl=0
if fg&base.B2i32(dw&256==gl)==gl{goto bg
}
dy=c2-aI
iY= *_i32(a,uint32(l0)+48)
if dy<iY{j=e
h=i
k=f
goto a
}
b=d+12
iZ= *_i32(a,uint32(d)+20)
i0= *_i32(a,uint32(d)+16)
i1= *_i32(a,uint32(d)+24)
dz=2
cD=base.I64_extend_i32_s(iZ-i0)|base.I64_extend_i32_u(i1+dz)<<59
gm= *_i32(a,uint32(l0)+24)
gn= *_i32(a,uint32(l0)+20)
i2= *_i32(a,uint32(l1)+16)
i3=int32(*_u8(a,uint32(gn+i2)))
dA= *_i32(a,uint32(gm+i3<<(uint(dz)%32)))
i4= *_i32(a,uint32(g)+16)
i5=int32(*_u8(a,uint32(gn+i4)))
bU= *_i32(a,uint32(gm+i5<<(uint(dz)%32)))
gp=int32(*_i8(a,uint32(bU)))
gq=int32(*_i8(a,uint32(dA)))
gr=int32(*_u8(a,uint32(bU)+1))
i6=int32(*_u8(a,uint32(dA)+1))
if gr|i6!=0{goto bh
}
gt=gq|128
bV= *_i32(a,uint32(b)+8)
if bV==0{goto bi
}
bW=bV+1
dD=int32(uint32(gt)>>23)&256+gt
bX=int32(*_u8(a,uint32(bV)))
dE= *_i32(a,uint32(b)+12)
if 0<=dE{goto bj
}
if 16<=uint32(bX){goto bk
}
gA=bX
gB=bW
bl:i8=Fn34231(m,b,gB,gA,dD)
a=m.M
aK=i8
x:if aK&1==0{goto aD
}
gD=gp|128
b1= *_i32(a,uint32(b)+8)
if b1==0{goto bm
}
b2=b1+1
dH=int32(uint32(gD)>>23)&256+gD
b3=int32(*_u8(a,uint32(b1)))
dI= *_i32(a,uint32(b)+12)
if 0<=dI{goto bn
}
if 16<=uint32(b3){goto bo
}
gK=b3
gL=b2
bp:ja=Fn34231(m,b,gL,gK,dH)
a=m.M
aM=ja
y:if aM<2{goto aD
}
hD=d+20
bq:hE= *_i32(a,uint32(hD))
hF=1
C=hE+hF
jK=int32(*_u8(a,uint32(hE)))
D=int32(uint32(jK)>>(uint(hF)%32))
if D<=80{goto br
}
if uint32(D)<=107{goto bs
}
if uint32(D)<=125{goto bt
}
hG=int32(*_u8(a,uint32(C)+2))
hH=int32(*_u8(a,uint32(C)+1))
hI=int32(*_u8(a,uint32(C)))
if D==126{goto bu
}
jO=int32(*_u8(a,uint32(C)+3))
aX=jO|(hH<<16|hI<<24|hG<<8)
z:eb=aX
aE:hJ=eb
bv:ec=hJ+aI
aC:cz=ec<<3
if cz==0{goto bw
}
if cz<e{goto bx
}
if e!=cz{j=e
h=i
k=f
goto a
}
if i<0{j=e
h=i
k=f
goto a
}
if l6==1{goto by
}
bz:cA= *_i32(a,uint32(l0))
ed= *_i32(a,uint32(g))
ee= *_i32(a,uint32(l2+i<<2))
jV= *_i32(a,uint32(ee))
jW=Fn37990(m,ed,jV)
a=m.M
if jW!=0{goto bA
}
hN= *_i32(a,uint32(g)+4)
jX= *_i32(a,uint32(ee)+4)
jY=Fn37990(m,hN,jX)
a=m.M
if jY!=0{goto bB
}
eg= *_i32(a,uint32(g)+8)
j4= *_i32(a,uint32(ee)+8)
j5=Fn37990(m,eg,j4)
a=m.M
if j5!=0{goto bC
}
hX=f& -2
bD:cB=hX
aF:if cB&1!=0{goto bE
}
hY=i
bF:j=e
h=hY
k=cB
a:hZ=o+1
if hZ!=l3{e=j
i=h
f=k
o=hZ
goto aO
}
if h<0{cC= -224
goto Q
}
cC=h<<10|j
goto Q
aJ:l=d+12
en=(cG|128)&255
aZ= *_i32(a,uint32(l)+8)
if aZ==0{goto bG
}
a0=aZ+1
cH=int32(uint32(en)>>23)&256+en
a1=int32(*_u8(a,uint32(aZ)))
cI= *_i32(a,uint32(l)+12)
if 0<=cI{goto bH
}
if 16<=uint32(a1){goto bI
}
eu=a1
ev=a0
bJ:h6=Fn34231(m,l,ev,eu,cH)
a=m.M
aq=h6
A:if aq&1==0{bb=cE
bc=aY
goto P
}
ex=0
ey=1
if l3<2{bb=ex
bc=ey
goto P
}
h7= *_i32(a,uint32(d)+20)
h8= *_i32(a,uint32(d)+16)
h9= *_i32(a,uint32(d)+24)
eh=base.I64_extend_i32_s(h7-h8)|base.I64_extend_i32_u(h9+2)<<59
eJ=ex
eK=ey
goto ay
bG:aq=0
goto A
d:aq=ap
goto A
S:ew=0
*_i32(a,uint32(l)+8)=ew
ap=ew
goto d
bH:if a1!=cH{goto S
}
*_i32(a,uint32(l)+8)=a0
cJ=1
*_i32(a,uint32(l)+12)=cI-cJ
if cI!=0{ap=cJ
goto d
}
eo=int32(*_u8(a,uint32(a0)))
if uint32(eo)<32{ap=cJ
goto d
}
aq=eo&1^3
goto A
bI:E=a1
a2=aZ
a3=a0
bK:a4=E&255
if uint32(a4)<=31{goto bL
}
if E&1!=0{goto S
}
if uint32(a4)<162{F=a3
goto T
}
if uint32(a4)<=215{F=a2+2
goto T
}
if uint32(a4)<=251{F=a2+3
goto T
}
es=1
F=a3+int32(uint32(E)>>(uint(es)%32))&es+3
T:et=F+1
cK=int32(*_u8(a,uint32(F)))
if 16<=uint32(cK){E=cK
a2=F
a3=et
goto bK
}
eu=cK
ev=et
goto bJ
bL:h5=int32(*_u8(a,uint32(a3)))
if cH!=h5{goto S
}
ep=a2+2
*_i32(a,uint32(l)+8)=ep
*_i32(a,uint32(l)+12)=E-17
eq=1
if E&255!=16{ap=eq
goto d
}
er=int32(*_u8(a,uint32(ep)))
if uint32(er)<32{ap=eq
goto d
}
aq=er&1^3
goto A
aK:as=0
goto t
e:as=ar
goto t
U:eI=0
*_i32(a,uint32(n)+8)=eI
ar=eI
goto e
aL:if a7!=cL{goto U
}
*_i32(a,uint32(n)+8)=a6
cN=1
*_i32(a,uint32(n)+12)=cM-cN
if cM!=0{ar=cN
goto e
}
eA=int32(*_u8(a,uint32(a6)))
if uint32(eA)<32{ar=cN
goto e
}
as=eA&1^3
goto t
aM:G=a7
a8=a5
a9=a6
bM:ba=G&255
if uint32(ba)<=31{goto bN
}
if G&1!=0{goto U
}
if uint32(ba)<162{H=a9
goto V
}
if uint32(ba)<=215{H=a8+2
goto V
}
if uint32(ba)<=251{H=a8+3
goto V
}
eE=1
H=a9+int32(uint32(G)>>(uint(eE)%32))&eE+3
V:eF=H+1
cO=int32(*_u8(a,uint32(H)))
if 16<=uint32(cO){G=cO
a8=H
a9=eF
goto bM
}
eG=cO
eH=eF
goto aN
bN:ia=int32(*_u8(a,uint32(a9)))
if cL!=ia{goto U
}
eB=a8+2
*_i32(a,uint32(n)+8)=eB
*_i32(a,uint32(n)+12)=G-17
eC=1
if G&255!=16{ar=eC
goto e
}
eD=int32(*_u8(a,uint32(eB)))
if uint32(eD)<32{ar=eC
goto e
}
as=eD&1^3
goto t
az:if bp<0{goto R
}
bq=bp&2147483263
aw=bp&384
c0=0
goto aA
aP: *_i32(a,uint32(d)+24)=base.I32_wrap_i64(int64(uint64(eh)>>59))-2
ic= *_i32(a,uint32(d)+16)
*_i32(a,uint32(d)+20)=ic+base.I32_wrap_i64(eh)
goto aQ
aS:p=d+12
eP=(cQ|128)&255
bd= *_i32(a,uint32(p)+8)
if bd==0{goto bO
}
be=bd+1
cR=int32(uint32(eP)>>23)&256+eP
bf=int32(*_u8(a,uint32(bd)))
cS= *_i32(a,uint32(p)+12)
if 0<=cS{goto bP
}
if 16<=uint32(bf){goto bQ
}
eW=bf
eX=be
bR:ie=Fn34231(m,p,eX,eW,cR)
a=m.M
K=ie
B:if K<2{goto R
}
eZ= *_i32(a,uint32(d)+20)
e0=1
s=eZ+e0
ig=int32(*_u8(a,uint32(eZ)))
t=int32(uint32(ig)>>(uint(e0)%32))
if t<=80{goto bS
}
if uint32(t)<=107{goto bT
}
if uint32(t)<=125{goto bU
}
e1=int32(*_u8(a,uint32(s)+2))
e2=int32(*_u8(a,uint32(s)+1))
e3=int32(*_u8(a,uint32(s)))
if t==126{goto bV
}
ik=int32(*_u8(a,uint32(s)+3))
L=ik|(e2<<16|e3<<24|e1<<8)
C:if K==2{goto bW
}
e4=L
bX:bp=e4
goto az
bO:K=0
goto B
f:K=at
goto B
W:eY=0
*_i32(a,uint32(p)+8)=eY
at=eY
goto f
bP:if bf!=cR{goto W
}
*_i32(a,uint32(p)+8)=be
cT=1
*_i32(a,uint32(p)+12)=cS-cT
if cS!=0{at=cT
goto f
}
eQ=int32(*_u8(a,uint32(be)))
if uint32(eQ)<32{at=cT
goto f
}
K=eQ&1^3
goto B
bQ:I=bf
bg=bd
bh=be
bY:bi=I&255
if uint32(bi)<=31{goto bZ
}
if I&1!=0{goto W
}
if uint32(bi)<162{J=bh
goto X
}
if uint32(bi)<=215{J=bg+2
goto X
}
if uint32(bi)<=251{J=bg+3
goto X
}
eU=1
J=bh+int32(uint32(I)>>(uint(eU)%32))&eU+3
X:eV=J+1
cU=int32(*_u8(a,uint32(J)))
if 16<=uint32(cU){I=cU
bg=J
bh=eV
goto bY
}
eW=cU
eX=eV
goto bR
bZ:id=int32(*_u8(a,uint32(bh)))
if cR!=id{goto W
}
eR=bg+2
*_i32(a,uint32(p)+8)=eR
*_i32(a,uint32(p)+12)=I-17
eS=1
if I&255!=16{at=eS
goto f
}
eT=int32(*_u8(a,uint32(eR)))
if uint32(eT)<32{at=eS
goto f
}
K=eT&1^3
goto B
bS:L=t-16
goto C
bT:ih=int32(*_u8(a,uint32(s)))
L=ih|t<<8-20736
goto C
bU:ii=int32(*_u8(a,uint32(s)+1))
ij=int32(*_u8(a,uint32(s)))
L=ii|(t<<16|ij<<8)-7077888
goto C
bV:L=e2<<8|e3<<16|e1
goto C
bW:e4=L|256
goto bX
aT:av=0
goto u
g:av=au
goto u
Y:fe=0
*_i32(a,uint32(q)+8)=fe
au=fe
goto g
aU:if bl!=cV{goto Y
}
*_i32(a,uint32(q)+8)=bk
cX=1
*_i32(a,uint32(q)+12)=cW-cX
if cW!=0{au=cX
goto g
}
e6=int32(*_u8(a,uint32(bk)))
if uint32(e6)<32{au=cX
goto g
}
av=e6&1^3
goto u
aV:N=bl
bm=bj
bn=bk
b0:bo=N&255
if uint32(bo)<=31{goto b1
}
if N&1!=0{goto Y
}
if uint32(bo)<162{O=bn
goto Z
}
if uint32(bo)<=215{O=bm+2
goto Z
}
if uint32(bo)<=251{O=bm+3
goto Z
}
fa=1
O=bn+int32(uint32(N)>>(uint(fa)%32))&fa+3
Z:fb=O+1
cY=int32(*_u8(a,uint32(O)))
if 16<=uint32(cY){N=cY
bm=O
bn=fb
goto b0
}
fc=cY
fd=fb
goto aW
b1:il=int32(*_u8(a,uint32(bn)))
if cV!=il{goto Y
}
e7=bm+2
*_i32(a,uint32(q)+8)=e7
*_i32(a,uint32(q)+12)=N-17
e8=1
if N&255!=16{au=e8
goto g
}
e9=int32(*_u8(a,uint32(e7)))
if uint32(e9)<32{au=e8
goto g
}
av=e9&1^3
goto u
aX:bq=0
aw=cZ
c0=ff
goto aA
aY:c1=bq>>2
goto aZ
a0:fi=0
ir= *_i32(a,uint32(l1)+4)
is= *_i32(a,uint32(g)+4)
it=Fn37990(m,ir,is)
a=m.M
if it==fi{dw=aw
dx=fi
goto aB
}
iu= *_i32(a,uint32(l0)+40)
dw=aw
dx=iu
goto aB
a2:fl=(c5|128)&255
br= *_i32(a,uint32(c)+8)
if br==0{goto b2
}
bs=br+1
c7=int32(uint32(fl)>>23)&256+fl
bt=int32(*_u8(a,uint32(br)))
c8= *_i32(a,uint32(c)+12)
if 0<=c8{goto b3
}
if 16<=uint32(bt){goto b4
}
fs=bt
ft=bs
b5:iz=Fn34231(m,c,ft,fs,c7)
a=m.M
ay=iz
D:if ay&1==0{goto c
}
fv=int32(*_u8(a,uint32(c3)))
if fv==0{goto c
}
db=fv
dc=c3+1
b6:fw=int32(*_u8(a,uint32(dc)))
if fw==0{goto b7
}
fM=db&255
bD= *_i32(a,uint32(c)+8)
if bD==0{goto b8
}
bE=bD+1
di=int32(uint32(fM)>>23)&256+fM
bF=int32(*_u8(a,uint32(bD)))
dj= *_i32(a,uint32(c)+12)
if 0<=dj{goto b9
}
if 16<=uint32(bF){goto ca
}
fT=bF
fU=bE
cb:iI=Fn34231(m,c,fU,fT,di)
a=m.M
aB=iI
E:if aB&1!=0{db=fw
dc=dc+1
goto b6
}
goto c
b2:ay=0
goto D
h:ay=ax
goto D
aa:fu=0
*_i32(a,uint32(c)+8)=fu
ax=fu
goto h
b3:if bt!=c7{goto aa
}
*_i32(a,uint32(c)+8)=bs
c9=1
*_i32(a,uint32(c)+12)=c8-c9
if c8!=0{ax=c9
goto h
}
fm=int32(*_u8(a,uint32(bs)))
if uint32(fm)<32{ax=c9
goto h
}
ay=fm&1^3
goto D
b4:P=bt
bu=br
bv=bs
cc:bw=P&255
if uint32(bw)<=31{goto cd
}
if P&1!=0{goto aa
}
if uint32(bw)<162{Q=bv
goto ab
}
if uint32(bw)<=215{Q=bu+2
goto ab
}
if uint32(bw)<=251{Q=bu+3
goto ab
}
fq=1
Q=bv+int32(uint32(P)>>(uint(fq)%32))&fq+3
ab:fr=Q+1
da=int32(*_u8(a,uint32(Q)))
if 16<=uint32(da){P=da
bu=Q
bv=fr
goto cc
}
fs=da
ft=fr
goto b5
cd:iy=int32(*_u8(a,uint32(bv)))
if c7!=iy{goto aa
}
fn=bu+2
*_i32(a,uint32(c)+8)=fn
*_i32(a,uint32(c)+12)=P-17
fo=1
if P&255!=16{ax=fo
goto h
}
fp=int32(*_u8(a,uint32(fn)))
if uint32(fp)<32{ax=fo
goto h
}
ay=fp&1^3
goto D
b7:fx=(db|128)&255
bx= *_i32(a,uint32(c)+8)
if bx==0{goto ce
}
by=bx+1
dd=int32(uint32(fx)>>23)&256+fx
bz=int32(*_u8(a,uint32(bx)))
de= *_i32(a,uint32(c)+12)
if 0<=de{goto cf
}
if 16<=uint32(bz){goto cg
}
fE=bz
fF=by
ch:iB=Fn34231(m,c,fF,fE,dd)
a=m.M
T=iB
F:if T<=1{goto c
}
fH= *_i32(a,uint32(c)+8)
fI=1
u=fH+fI
iC=int32(*_u8(a,uint32(fH)))
v=int32(uint32(iC)>>(uint(fI)%32))
if v<=80{goto ci
}
if uint32(v)<=107{goto cj
}
if uint32(v)<=125{goto ck
}
fJ=int32(*_u8(a,uint32(u)+2))
fK=int32(*_u8(a,uint32(u)+1))
fL=int32(*_u8(a,uint32(u)))
if v==126{goto cl
}
iG=int32(*_u8(a,uint32(u)+3))
U=iG|(fK<<16|fL<<24|fJ<<8)
G:if T==2{goto cm
}
dh=U
cn:if 0<=dh{dv=dh
goto bf
}
goto c
ce:T=0
goto F
i:T=az
goto F
ac:fG=0
*_i32(a,uint32(c)+8)=fG
az=fG
goto i
cf:if bz!=dd{goto ac
}
*_i32(a,uint32(c)+8)=by
df=1
*_i32(a,uint32(c)+12)=de-df
if de!=0{az=df
goto i
}
fy=int32(*_u8(a,uint32(by)))
if uint32(fy)<32{az=df
goto i
}
T=fy&1^3
goto F
cg:R=bz
bA=bx
bB=by
co:bC=R&255
if uint32(bC)<=31{goto cp
}
if R&1!=0{goto ac
}
if uint32(bC)<162{S=bB
goto ad
}
if uint32(bC)<=215{S=bA+2
goto ad
}
if uint32(bC)<=251{S=bA+3
goto ad
}
fC=1
S=bB+int32(uint32(R)>>(uint(fC)%32))&fC+3
ad:fD=S+1
dg=int32(*_u8(a,uint32(S)))
if 16<=uint32(dg){R=dg
bA=S
bB=fD
goto co
}
fE=dg
fF=fD
goto ch
cp:iA=int32(*_u8(a,uint32(bB)))
if dd!=iA{goto ac
}
fz=bA+2
*_i32(a,uint32(c)+8)=fz
*_i32(a,uint32(c)+12)=R-17
fA=1
if R&255!=16{az=fA
goto i
}
fB=int32(*_u8(a,uint32(fz)))
if uint32(fB)<32{az=fA
goto i
}
T=fB&1^3
goto F
ci:U=v-16
goto G
cj:iD=int32(*_u8(a,uint32(u)))
U=iD|v<<8-20736
goto G
ck:iE=int32(*_u8(a,uint32(u)+1))
iF=int32(*_u8(a,uint32(u)))
U=iE|(v<<16|iF<<8)-7077888
goto G
cl:U=fK<<8|fL<<16|fJ
goto G
cm:dh=U|256
goto cn
b8:aB=0
goto E
j:aB=aA
goto E
ae:fV=0
*_i32(a,uint32(c)+8)=fV
aA=fV
goto j
b9:if bF!=di{goto ae
}
*_i32(a,uint32(c)+8)=bE
dk=1
*_i32(a,uint32(c)+12)=dj-dk
if dj!=0{aA=dk
goto j
}
fN=int32(*_u8(a,uint32(bE)))
if uint32(fN)<32{aA=dk
goto j
}
aB=fN&1^3
goto E
ca:V=bF
bG=bD
bH=bE
cq:bI=V&255
if uint32(bI)<=31{goto cr
}
if V&1!=0{goto ae
}
if uint32(bI)<162{W=bH
goto af
}
if uint32(bI)<=215{W=bG+2
goto af
}
if uint32(bI)<=251{W=bG+3
goto af
}
fR=1
W=bH+int32(uint32(V)>>(uint(fR)%32))&fR+3
af:fS=W+1
dl=int32(*_u8(a,uint32(W)))
if 16<=uint32(dl){V=dl
bG=W
bH=fS
goto cq
}
fT=dl
fU=fS
goto cb
cr:iH=int32(*_u8(a,uint32(bH)))
if di!=iH{goto ae
}
fO=bG+2
*_i32(a,uint32(c)+8)=fO
*_i32(a,uint32(c)+12)=V-17
fP=1
if V&255!=16{aA=fP
goto j
}
fQ=int32(*_u8(a,uint32(fO)))
if uint32(fQ)<32{aA=fP
goto j
}
aB=fQ&1^3
goto E
a3:aD=0
goto v
k:aD=aC
goto v
ag:f5=0
*_i32(a,uint32(c)+8)=f5
aC=f5
goto k
a4:if bL!=dm{goto ag
}
*_i32(a,uint32(c)+8)=bK
do=1
*_i32(a,uint32(c)+12)=dn-do
if dn!=0{aC=do
goto k
}
fX=int32(*_u8(a,uint32(bK)))
if uint32(fX)<32{aC=do
goto k
}
aD=fX&1^3
goto v
a5:X=bL
bM=bJ
bN=bK
cs:bO=X&255
if uint32(bO)<=31{goto ct
}
if X&1!=0{goto ag
}
if uint32(bO)<162{Y=bN
goto ah
}
if uint32(bO)<=215{Y=bM+2
goto ah
}
if uint32(bO)<=251{Y=bM+3
goto ah
}
f1=1
Y=bN+int32(uint32(X)>>(uint(f1)%32))&f1+3
ah:f2=Y+1
dp=int32(*_u8(a,uint32(Y)))
if 16<=uint32(dp){X=dp
bM=Y
bN=f2
goto cs
}
f3=dp
f4=f2
goto a6
ct:iJ=int32(*_u8(a,uint32(bN)))
if dm!=iJ{goto ag
}
fY=bM+2
*_i32(a,uint32(c)+8)=fY
*_i32(a,uint32(c)+12)=X-17
fZ=1
if X&255!=16{aC=fZ
goto k
}
f0=int32(*_u8(a,uint32(fY)))
if uint32(f0)<32{aC=fZ
goto k
}
aD=f0&1^3
goto v
a7:aG=0
goto w
l:aG=aF
goto w
ai:ge=0
*_i32(a,uint32(c)+8)=ge
aF=ge
goto l
a8:if bQ!=dq{goto ai
}
*_i32(a,uint32(c)+8)=bP
ds=1
*_i32(a,uint32(c)+12)=dr-ds
if dr!=0{aF=ds
goto l
}
f6=int32(*_u8(a,uint32(bP)))
if uint32(f6)<32{aF=ds
goto l
}
aG=f6&1^3
goto w
a9:Z=bQ
bR=aE
bS=bP
cu:bT=Z&255
if uint32(bT)<=31{goto cv
}
if Z&1!=0{goto ai
}
if uint32(bT)<162{aa=bS
goto aj
}
if uint32(bT)<=215{aa=bR+2
goto aj
}
if uint32(bT)<=251{aa=bR+3
goto aj
}
ga=1
aa=bS+int32(uint32(Z)>>(uint(ga)%32))&ga+3
aj:gb=aa+1
dt=int32(*_u8(a,uint32(aa)))
if 16<=uint32(dt){Z=dt
bR=aa
bS=gb
goto cu
}
gc=dt
gd=gb
goto ba
cv:iM=int32(*_u8(a,uint32(bS)))
if dq!=iM{goto ai
}
f7=bR+2
*_i32(a,uint32(c)+8)=f7
*_i32(a,uint32(c)+12)=Z-17
f8=1
if Z&255!=16{aF=f8
goto l
}
f9=int32(*_u8(a,uint32(f7)))
if uint32(f9)<32{aF=f8
goto l
}
aG=f9&1^3
goto w
bb:gf= *_i32(a,uint32(c)+8)
gg=1
w=gf+gg
iP=int32(*_u8(a,uint32(gf)))
x=int32(uint32(iP)>>(uint(gg)%32))
if x<=80{goto cw
}
if uint32(x)<=107{goto cx
}
if uint32(x)<=125{goto cy
}
gh=int32(*_u8(a,uint32(w)+2))
gi=int32(*_u8(a,uint32(w)+1))
gj=int32(*_u8(a,uint32(w)))
if x==126{goto cz
}
iT=int32(*_u8(a,uint32(w)+3))
aH=iT|(gi<<16|gj<<24|gh<<8)
H:du=aH
goto bc
cw:aH=x-16
goto H
cx:iQ=int32(*_u8(a,uint32(w)))
aH=iQ|x<<8-20736
goto H
cy:iR=int32(*_u8(a,uint32(w)+1))
iS=int32(*_u8(a,uint32(w)))
aH=iR|(x<<16|iS<<8)-7077888
goto H
cz:aH=gi<<8|gj<<16|gh
goto H
bd:gk=du|256
goto be
bg:iX= *_i32(a,uint32(l0)+44)
ec=iX+aI
goto aC
aD:jF= *_i32(a,uint32(b)+4)
aW=jF+base.I32_wrap_i64(cD)
*_i32(a,uint32(b)+8)=aW
*_i32(a,uint32(b)+12)=base.I32_wrap_i64(int64(uint64(cD)>>59))-2
if aW==0{goto I
}
cu=aW+1
d8=42
cv=int32(*_u8(a,uint32(aW)))
d9= *_i32(a,uint32(b)+12)
if 0<=d9{goto cA
}
if 16<=uint32(cv){goto cB
}
hB=cv
hC=cu
cC:jJ=Fn34231(m,b,hC,hB,d8)
a=m.M
I:hD=d+20
goto bq
cD:dL=0
gN=gp
gO=gq
aN=0
dM=dA+gs
cE:gP=base.I32_extend8_s(gO)|128
b7= *_i32(a,uint32(b)+8)
if b7==0{goto cF
}
b8=b7+1
dN=int32(uint32(gP)>>23)&256+gP
b9=int32(*_u8(a,uint32(b7)))
dO= *_i32(a,uint32(b)+12)
if 0<=dO{goto cG
}
if 16<=uint32(b9){goto cH
}
gW=b9
gX=b8
cI:jc=Fn34231(m,b,gX,gW,dN)
a=m.M
aP=jc
J:if aP&1!=0{goto cJ
}
if dL&1!=0{goto cK
}
*_i32(a,uint32(b)+12)=dB
jt= *_i32(a,uint32(b)+4)
aV=jt+dC
*_i32(a,uint32(b)+8)=aV
if aV==0{goto K
}
co=aV+1
d3=42
cp=int32(*_u8(a,uint32(aV)))
d4= *_i32(a,uint32(b)+12)
if 0<=d4{goto cL
}
if 16<=uint32(cp){goto cM
}
hq=cp
hr=co
cN:jx=Fn34231(m,b,hr,hq,d3)
a=m.M
K:d6=1
hs= *_i32(a,uint32(b)+8)
A=hs+d6
jy=int32(*_u8(a,uint32(hs)))
B=int32(uint32(jy)>>(uint(d6)%32))
if B<=80{goto cO
}
if uint32(B)<=107{goto cP
}
if uint32(B)<=125{goto cQ
}
ht=int32(*_u8(a,uint32(A)+2))
hu=int32(*_u8(a,uint32(A)+1))
hv=int32(*_u8(a,uint32(A)))
if B==126{goto cR
}
jC=int32(*_u8(a,uint32(A)+3))
r=jC|(hu<<16|hv<<24|ht<<8)
L:if dy<r{eb=r
goto aE
}
if r<aN{goto cS
}
hw=r
cT:d7=d6
ct=hw
aG:hx=int32(*_u8(a,uint32(dM)))
if hx!=0{goto cU
}
hJ=ct
goto bv
bh:gs=1
dB=base.I32_wrap_i64(int64(uint64(cD)>>59))-2
dC=base.I32_wrap_i64(cD)
goto cD
bi:aK=0
goto x
m:aK=aJ
goto x
ak:gC=0
*_i32(a,uint32(b)+8)=gC
aJ=gC
goto m
bj:if bX!=dD{goto ak
}
*_i32(a,uint32(b)+8)=bW
dF=1
*_i32(a,uint32(b)+12)=dE-dF
if dE!=0{aJ=dF
goto m
}
gu=int32(*_u8(a,uint32(bW)))
if uint32(gu)<32{aJ=dF
goto m
}
aK=gu&1^3
goto x
bk:ab=bX
bY=bV
bZ=bW
cV:b0=ab&255
if uint32(b0)<=31{goto cW
}
if ab&1!=0{goto ak
}
if uint32(b0)<162{ac=bZ
goto al
}
if uint32(b0)<=215{ac=bY+2
goto al
}
if uint32(b0)<=251{ac=bY+3
goto al
}
gy=1
ac=bZ+int32(uint32(ab)>>(uint(gy)%32))&gy+3
al:gz=ac+1
dG=int32(*_u8(a,uint32(ac)))
if 16<=uint32(dG){ab=dG
bY=ac
bZ=gz
goto cV
}
gA=dG
gB=gz
goto bl
cW:i7=int32(*_u8(a,uint32(bZ)))
if dD!=i7{goto ak
}
gv=bY+2
*_i32(a,uint32(b)+8)=gv
*_i32(a,uint32(b)+12)=ab-17
gw=1
if ab&255!=16{aJ=gw
goto m
}
gx=int32(*_u8(a,uint32(gv)))
if uint32(gx)<32{aJ=gw
goto m
}
aK=gx&1^3
goto x
bm:aM=0
goto y
n:aM=aL
goto y
am:gM=0
*_i32(a,uint32(b)+8)=gM
aL=gM
goto n
bn:if b3!=dH{goto am
}
*_i32(a,uint32(b)+8)=b2
dJ=1
*_i32(a,uint32(b)+12)=dI-dJ
if dI!=0{aL=dJ
goto n
}
gE=int32(*_u8(a,uint32(b2)))
if uint32(gE)<32{aL=dJ
goto n
}
aM=gE&1^3
goto y
bo:ad=b3
b4=b1
b5=b2
cX:b6=ad&255
if uint32(b6)<=31{goto cY
}
if ad&1!=0{goto am
}
if uint32(b6)<162{ae=b5
goto an
}
if uint32(b6)<=215{ae=b4+2
goto an
}
if uint32(b6)<=251{ae=b4+3
goto an
}
gI=1
ae=b5+int32(uint32(ad)>>(uint(gI)%32))&gI+3
an:gJ=ae+1
dK=int32(*_u8(a,uint32(ae)))
if 16<=uint32(dK){ad=dK
b4=ae
b5=gJ
goto cX
}
gK=dK
gL=gJ
goto bp
cY:i9=int32(*_u8(a,uint32(b5)))
if dH!=i9{goto am
}
gF=b4+2
*_i32(a,uint32(b)+8)=gF
*_i32(a,uint32(b)+12)=ad-17
gG=1
if ad&255!=16{aL=gG
goto n
}
gH=int32(*_u8(a,uint32(gF)))
if uint32(gH)<32{aL=gG
goto n
}
aM=gH&1^3
goto y
cF:aP=0
goto J
o:aP=aO
goto J
ao:gY=0
*_i32(a,uint32(b)+8)=gY
aO=gY
goto o
cG:if b9!=dN{goto ao
}
*_i32(a,uint32(b)+8)=b8
dP=1
*_i32(a,uint32(b)+12)=dO-dP
if dO!=0{aO=dP
goto o
}
gQ=int32(*_u8(a,uint32(b8)))
if uint32(gQ)<32{aO=dP
goto o
}
aP=gQ&1^3
goto J
cH:af=b9
ca=b7
cb=b8
cZ:cc=af&255
if uint32(cc)<=31{goto c0
}
if af&1!=0{goto ao
}
if uint32(cc)<162{ag=cb
goto ap
}
if uint32(cc)<=215{ag=ca+2
goto ap
}
if uint32(cc)<=251{ag=ca+3
goto ap
}
gU=1
ag=cb+int32(uint32(af)>>(uint(gU)%32))&gU+3
ap:gV=ag+1
dQ=int32(*_u8(a,uint32(ag)))
if 16<=uint32(dQ){af=dQ
ca=ag
cb=gV
goto cZ
}
gW=dQ
gX=gV
goto cI
c0:jb=int32(*_u8(a,uint32(cb)))
if dN!=jb{goto ao
}
gR=ca+2
*_i32(a,uint32(b)+8)=gR
*_i32(a,uint32(b)+12)=af-17
gS=1
if af&255!=16{aO=gS
goto o
}
gT=int32(*_u8(a,uint32(gR)))
if uint32(gT)<32{aO=gS
goto o
}
aP=gT&1^3
goto J
cJ:if gr&255!=0{goto c1
}
ei=0
c2:dR=dL
gZ=gN
dS=bU+gs
dT=aN
c3:g0=base.I32_extend8_s(gZ)|128
cd= *_i32(a,uint32(b)+8)
if cd==0{goto c4
}
ce=cd+1
dU=int32(uint32(g0)>>23)&256+g0
cf=int32(*_u8(a,uint32(cd)))
dV= *_i32(a,uint32(b)+12)
if 0<=dV{goto c5
}
if 16<=uint32(cf){goto c6
}
g7=cf
g8=ce
c7:jh=Fn34231(m,b,g8,g7,dU)
a=m.M
aR=jh
M:if 1<aR{goto c8
}
ha=1
if dR&ha!=0{d1=ha
aU=0
goto c9
}
*_i32(a,uint32(b)+12)=dB
ji= *_i32(a,uint32(b)+4)
aS=ji+dC
*_i32(a,uint32(b)+8)=aS
if aS==0{goto N
}
cj=aS+1
dY=42
ck=int32(*_u8(a,uint32(aS)))
dZ= *_i32(a,uint32(b)+12)
if 0<=dZ{goto da
}
if 16<=uint32(ck){goto db
}
he=ck
hf=cj
dc:jm=Fn34231(m,b,hf,he,dY)
a=m.M
N:hg=1
dd:hh= *_i32(a,uint32(b)+8)
hi=1
y=hh+hi
jn=int32(*_u8(a,uint32(hh)))
z=int32(uint32(jn)>>(uint(hi)%32))
if z<=80{goto de
}
if uint32(z)<=107{goto df
}
if uint32(z)<=125{goto dg
}
hj=int32(*_u8(a,uint32(y)+2))
hk=int32(*_u8(a,uint32(y)+1))
hl=int32(*_u8(a,uint32(y)))
if z==126{goto dh
}
jr=int32(*_u8(a,uint32(y)+3))
aT=jr|(hk<<16|hl<<24|hj<<8)
O:d1=hg
aU=aT
c9:if dy<aU{eb=aU
goto aE
}
if aU<dT{goto di
}
d2=aU
dj:hm=int32(*_u8(a,uint32(dS)))
if hm!=0{goto dk
}
d7=d1
ct=d2
goto aG
c1:jd= *_i32(a,uint32(b)+8)
je= *_i32(a,uint32(b)+4)
jf= *_i32(a,uint32(b)+12)
ei=base.I64_extend_i32_s(jd-je)|base.I64_extend_i32_u(jf+2)<<59
goto c2
c4:aR=0
goto M
p:aR=aQ
goto M
aq:g9=0
*_i32(a,uint32(b)+8)=g9
aQ=g9
goto p
c5:if cf!=dU{goto aq
}
*_i32(a,uint32(b)+8)=ce
dW=1
*_i32(a,uint32(b)+12)=dV-dW
if dV!=0{aQ=dW
goto p
}
g1=int32(*_u8(a,uint32(ce)))
if uint32(g1)<32{aQ=dW
goto p
}
aR=g1&1^3
goto M
c6:ah=cf
cg=cd
ch=ce
dl:ci=ah&255
if uint32(ci)<=31{goto dm
}
if ah&1!=0{goto aq
}
if uint32(ci)<162{ai=ch
goto ar
}
if uint32(ci)<=215{ai=cg+2
goto ar
}
if uint32(ci)<=251{ai=cg+3
goto ar
}
g5=1
ai=ch+int32(uint32(ah)>>(uint(g5)%32))&g5+3
ar:g6=ai+1
dX=int32(*_u8(a,uint32(ai)))
if 16<=uint32(dX){ah=dX
cg=ai
ch=g6
goto dl
}
g7=dX
g8=g6
goto c7
dm:jg=int32(*_u8(a,uint32(ch)))
if dU!=jg{goto aq
}
g2=cg+2
*_i32(a,uint32(b)+8)=g2
*_i32(a,uint32(b)+12)=ah-17
g3=1
if ah&255!=16{aQ=g3
goto p
}
g4=int32(*_u8(a,uint32(g2)))
if uint32(g4)<32{aQ=g3
goto p
}
aR=g4&1^3
goto M
c8:hg=dR
goto dd
q:goto N
as: *_i32(a,uint32(b)+8)=0
goto q
da:if ck!=dY{goto as
}
*_i32(a,uint32(b)+8)=cj
*_i32(a,uint32(b)+12)=dZ-1
if dZ!=0{goto q
}
jj=int32(*_u8(a,uint32(cj)))
if uint32(jj)<32{goto q
}
goto N
db:aj=ck
cl=aS
cm=cj
dn:cn=aj&255
if uint32(cn)<=31{goto do
}
if aj&1!=0{goto as
}
if uint32(cn)<162{ak=cm
goto at
}
if uint32(cn)<=215{ak=cl+2
goto at
}
if uint32(cn)<=251{ak=cl+3
goto at
}
hc=1
ak=cm+int32(uint32(aj)>>(uint(hc)%32))&hc+3
at:hd=ak+1
d0=int32(*_u8(a,uint32(ak)))
if 16<=uint32(d0){aj=d0
cl=ak
cm=hd
goto dn
}
he=d0
hf=hd
goto dc
do:jk=int32(*_u8(a,uint32(cm)))
if dY!=jk{goto as
}
hb=cl+2
*_i32(a,uint32(b)+8)=hb
*_i32(a,uint32(b)+12)=aj-17
if aj&255!=16{goto q
}
jl=int32(*_u8(a,uint32(hb)))
if uint32(jl)<32{goto q
}
goto N
de:aT=z-16
goto O
df:jo=int32(*_u8(a,uint32(y)))
aT=jo|z<<8-20736
goto O
dg:jp=int32(*_u8(a,uint32(y)+1))
jq=int32(*_u8(a,uint32(y)))
aT=jp|(z<<16|jq<<8)-7077888
goto O
dh:aT=hk<<8|hl<<16|hj
goto O
di:d2=dT
goto dj
dk: *_i32(a,uint32(b)+12)=base.I32_wrap_i64(int64(uint64(ei)>>59))-2
js= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+8)=js+base.I32_wrap_i64(ei)
dR=d1
gZ=hm
dS=dS+1
dT=d2
goto c3
cK:d7=1
ct=aN
goto aG
r:goto K
au: *_i32(a,uint32(b)+8)=0
goto r
cL:if cp!=d3{goto au
}
*_i32(a,uint32(b)+8)=co
*_i32(a,uint32(b)+12)=d4-1
if d4!=0{goto r
}
ju=int32(*_u8(a,uint32(co)))
if uint32(ju)<32{goto r
}
goto K
cM:al=cp
cq=aV
cr=co
dp:cs=al&255
if uint32(cs)<=31{goto dq
}
if al&1!=0{goto au
}
if uint32(cs)<162{am=cr
goto av
}
if uint32(cs)<=215{am=cq+2
goto av
}
if uint32(cs)<=251{am=cq+3
goto av
}
ho=1
am=cr+int32(uint32(al)>>(uint(ho)%32))&ho+3
av:hp=am+1
d5=int32(*_u8(a,uint32(am)))
if 16<=uint32(d5){al=d5
cq=am
cr=hp
goto dp
}
hq=d5
hr=hp
goto cN
dq:jv=int32(*_u8(a,uint32(cr)))
if d3!=jv{goto au
}
hn=cq+2
*_i32(a,uint32(b)+8)=hn
*_i32(a,uint32(b)+12)=al-17
if al&255!=16{goto r
}
jw=int32(*_u8(a,uint32(hn)))
if uint32(jw)<32{goto r
}
goto K
cO:r=B-16
goto L
cP:jz=int32(*_u8(a,uint32(A)))
r=jz|B<<8-20736
goto L
cQ:jA=int32(*_u8(a,uint32(A)+1))
jB=int32(*_u8(a,uint32(A)))
r=jA|(B<<16|jB<<8)-7077888
goto L
cR:r=hu<<8|hv<<16|ht
goto L
cS:hw=aN
goto cT
cU: *_i32(a,uint32(b)+12)=dB
jD= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+8)=jD+dC
jE=int32(*_u8(a,uint32(bU)))
dL=d7
gN=jE
gO=hx
aN=ct
dM=dM+1
goto cE
s:goto I
aw: *_i32(a,uint32(b)+8)=0
goto s
cA:if cv!=d8{goto aw
}
*_i32(a,uint32(b)+8)=cu
*_i32(a,uint32(b)+12)=d9-1
if d9!=0{goto s
}
jG=int32(*_u8(a,uint32(cu)))
if uint32(jG)<32{goto s
}
goto I
cB:an=cv
cw=aW
cx=cu
dr:cy=an&255
if uint32(cy)<=31{goto ds
}
if an&1!=0{goto aw
}
if uint32(cy)<162{ao=cx
goto ax
}
if uint32(cy)<=215{ao=cw+2
goto ax
}
if uint32(cy)<=251{ao=cw+3
goto ax
}
hz=1
ao=cx+int32(uint32(an)>>(uint(hz)%32))&hz+3
ax:hA=ao+1
ea=int32(*_u8(a,uint32(ao)))
if 16<=uint32(ea){an=ea
cw=ao
cx=hA
goto dr
}
hB=ea
hC=hA
goto cC
ds:jH=int32(*_u8(a,uint32(cx)))
if d8!=jH{goto aw
}
hy=cw+2
*_i32(a,uint32(b)+8)=hy
*_i32(a,uint32(b)+12)=an-17
if an&255!=16{goto s
}
jI=int32(*_u8(a,uint32(hy)))
if uint32(jI)<32{goto s
}
goto I
br:aX=D-16
goto z
bs:jL=int32(*_u8(a,uint32(C)))
aX=jL|D<<8-20736
goto z
bt:jM=int32(*_u8(a,uint32(C)+1))
jN=int32(*_u8(a,uint32(C)))
aX=jM|(D<<16|jN<<8)-7077888
goto z
bu:aX=hH<<8|hI<<16|hG
goto z
bw:hK= *_i32(a,uint32(g)+20)
hL= *_i32(a,uint32(l1)+20)
hM=hK^hL
if e<=hM{j=e
h=i
k=f
goto a
}
if l6==1{goto dt
}
du:if hK!=hL{j=hM
h=o
k= -1
goto a
}
cC=o<<10
goto Q
dt: *_i32(a,uint32(d)+28)=l1
jP=Fn34367(m,l0,g,d+28,1,e,l5,0)
a=m.M
jQ=m.ExcPending
if jQ!=0{goto b
}
if jP<0{j=e
h=i
k=f
goto a
}
goto du
b:return 0
bx:if l6==1{goto dv
}
dw:j=cz
h=o
k= -1
goto a
dv: *_i32(a,uint32(d)+28)=l1
jR=Fn34367(m,l0,g,d+28,1,e,l5,0)
a=m.M
jS=m.ExcPending
if jS!=0{goto b
}
if jR<0{j=e
h=i
k=f
goto a
}
goto dw
by: *_i32(a,uint32(d)+28)=l1
jT=Fn34367(m,l0,g,d+28,1,e,l5,0)
a=m.M
jU=m.ExcPending
if jU!=0{goto b
}
if jT<0{j=e
h=i
k=f
goto a
}
goto bz
bA:hX= -4
goto bD
bB:if f&-2147483646==0{goto dx
}
hO=Fn34458(m,cA,ed,9844351)
a=m.M
jZ=m.ExcPending
if jZ!=0{goto b
}
j0= *_i32(a,uint32(g)+4)
hP=hO
hQ=j0
ef=hO<<2
dy:j1= *_i32(a,uint32(cA)+264)
j2= *_i32(a,uint32(j1+hP*28)+4)
j3=Fn37990(m,hQ,j2)
a=m.M
if j3!=0{goto dz
}
hR=ef|1
dA:cB=hR
goto aF
dx:hP=int32(uint32(f)>>2)
hQ=hN
ef=f
goto dy
dz:hR=ef& -4
goto dA
bC:if f&-2147483646==2{goto dB
}
hS=Fn34458(m,cA,ed,eg)
a=m.M
j6=m.ExcPending
if j6!=0{goto b
}
hT=2
j7= *_i32(a,uint32(g)+8)
hU=hS<<(uint(hT)%32)|hT
hV=j7
hW=hS
dC:j8= *_i32(a,uint32(cA)+264)
j9= *_i32(a,uint32(j8+hW*28)+8)
ka=Fn37990(m,hV,j9)
a=m.M
cB=hU|base.B2i32(ka==0)
goto aF
dB:hU=f&2147483646
hV=eg
hW=int32(uint32(f)>>2)
goto dC
bE:hY=o
goto bF
}
func Fn34626(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var o,bd,be,bf,b,bg,bh,bi,bj,bk,bl,bm,z,bn,p,bo int32
var bp,ae,bq,br,bs,af,bt,i,ag,bu,bv,c,A,q,bw,r int32
var bx,s,by,bz,j,bA,bB,B,e,bC,bD,C,f,bE,D,bF int32
var ah,d,t,E,F,bG,bH,bI,ai,bJ,bK,bL,bM,bN,aj,bO int32
var k,ak,bP,al,bQ,am,an,bR,bS,bT,bU,G,ao,ap,aq,bV int32
var ar,bW,l,n,as,at,bX,au,bY,bZ,b0,b1,b2,b3,av,H int32
var I,b4,b5,b6,aw,b7,b8,b9,ca,cb,cc,cd,ce,cf,cg,ch int32
var ax,ay,J,K,ci,cj,ck,az,cl,cm,cn,co,cp,cq,cr,cs int32
var ct,aA,u,cu,cv,cw,cx,v,aB,cy,cz,cA,cB,cC,aC,aD int32
var cD,cE,cF,cG,aE,cH,cI,cJ,cK,L,aF,aG,aH,N,g,aI int32
var h,aJ,aK,aL,aM,aN,aO,aP,aQ,w,aR,O,aS,P,aT,aU int32
var Q,aV,R,aW,aX,x,aY,cL,y,cM,cN,cO,cP,aZ,cQ,cR int32
var a0,cS,a1,cT,a2,cU,cV,cW,cX,cY,S,T,cZ,c0,c1,c2 int32
var c3,c4,c5,c6,U,V,c7,c8,c9,da,W,X int32
var a3,db,a4 int64
var dc,dd,de,df,dg,dh,a5,Y,a6,a7,a8,a9,Z,aa,ab,ac float32
var ba,ad,bb,bc float32
_,_,_=bj,c7,c9
o=0
bd=m.G0
be=m.G4
if bd-be<65536{goto l
}
bf=m.G0
b=bf-160
m.G0=b
bg= *_i32(a,uint32(l6))
if 0<bg{W=b
X=o
goto e
}
bh= *_i32(a,uint32(l4)+4)
a3=base.I64_extend_i32_s(l2)
Fn35793(m,l1,a3)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
bj=Fn35788(m,l1,4)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
db=Fn35792(m,l1)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
if base.I64_extend_i32_s(l3)<=db{W=b
X=o
goto e
}
Fn35793(m,l1,a3)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
z=Fn35894(m,b+140,l6)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
p=Fn35894(m,b+120,l6)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
bp= *_i32(a,uint32(l6))
if 0<bp{U=b
V=o
goto f
}
ae= *_i32(a,uint32(l0)+160)
bq= *_i32(a,uint32(ae))
br= *_i32(a,uint32(bq)+8)
m.T0[br].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,ae,l1,l2,l3,z,p,l6)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
af=0
bt= *_i32(a,uint32(l6))
if af<bt{U=b
V=af
goto f
}
i= *_i32(a,uint32(p)+4)
ag= *_i32(a,uint32(p)+16)
bu= *_i32(a,uint32(z)+16)
bv= *_i32(a,uint32(l0)+156)
c= *_i32(a,uint32(bv)+52)
*_i32(a,uint32(b)+104)=25984444
A=c<<4
q=Fn34278(m,A)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
r=c<<2
*_i32(a,uint32(b)+116)=r
*_i32(a,uint32(b)+112)=q
*_i32(a,uint32(b)+108)=q
bx= *_i32(a,uint32(l6))
if 0<bx{goto b
}
if q==0{goto m
}
if A==0{goto b
}
base.MemoryFill(m,q,int32(0),A)
b: *_i32(a,uint32(b)+88)=25984444
s=Fn34278(m,r)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
*_i32(a,uint32(b)+100)=c
*_i32(a,uint32(b)+96)=s
*_i32(a,uint32(b)+92)=s
bz= *_i32(a,uint32(l6))
if 0<bz{goto c
}
if s==0{goto n
}
if r==0{goto c
}
base.MemoryFill(m,s,int32(0),r)
c: *_i32(a,uint32(b)+72)=25984444
j=Fn34278(m,16)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
*_i32(a,uint32(b)+84)=4
*_i32(a,uint32(b)+80)=j
*_i32(a,uint32(b)+76)=j
bB= *_i32(a,uint32(l6))
if 0<bB{goto g
}
if j==0{goto o
}
a4=0
*_i64(a,uint32(j)+8)=a4
*_i64(a,uint32(j))=a4
g:B=c*i<<2
e=Fn34278(m,B)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
bD= *_i32(a,uint32(l6))
if 0<bD{goto d
}
if e==0{goto p
}
if B==0{goto d
}
base.MemoryFill(m,e,int32(0),B)
d: *_i32(a,uint32(b)+56)=25984444
C=c<<3
f=Fn34278(m,C)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
*_i32(a,uint32(b)+68)=c<<1
*_i32(a,uint32(b)+64)=f
*_i32(a,uint32(b)+60)=f
D=0
bF= *_i32(a,uint32(l6))
if D<bF{S=f
T=D
goto h
}
if f==0{goto q
}
if C!=0{goto r
}
s:if 0<i{goto t
}
G=f
u: *_i32(a,uint32(b)+52)=c
ao=0
*_i32(a,uint32(b)+44)=ao
ap=25984444
*_i32(a,uint32(b)+40)=ap
*_i32(a,uint32(b)+48)=G
*_i32(a,uint32(b)+36)=c
aq=2
*_i32(a,uint32(b)+32)=G+c<<(uint(aq)%32)
*_i32(a,uint32(b)+28)=ao
*_i32(a,uint32(b)+24)=ap
bV= *_i32(a,uint32(b)+100)
ar=bV<<(uint(aq)%32)
if ar!=0{goto v
}
w:if 0<i{goto x
}
y:cT= *_i32(a,uint32(l4)+4)
a2=cT-bh
z: *_i32(a,uint32(b)+24)=25984444
cU= *_i32(a,uint32(b)+28)
Fn34280(m,cU)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
*_i32(a,uint32(b)+40)=25984444
cW= *_i32(a,uint32(b)+44)
Fn34280(m,cW)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
cY= *_i32(a,uint32(b)+60)
S=cY
T=a2
h: *_i32(a,uint32(b)+56)=25984444
Fn34280(m,S)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
Fn34280(m,e)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
*_i32(a,uint32(b)+72)=25984444
c1= *_i32(a,uint32(b)+76)
Fn34280(m,c1)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
*_i32(a,uint32(b)+88)=25984444
c3= *_i32(a,uint32(b)+92)
Fn34280(m,c3)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
*_i32(a,uint32(b)+104)=25984444
c5= *_i32(a,uint32(b)+108)
Fn34280(m,c5)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
U=b
V=T
f:c7=Fn35896(m,p)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
c9=Fn35896(m,z)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
W=U
X=V
e:m.G0=W+160
return X
l:base.Wasm_trap_unreachable()
for{}
a:return 0
m: *_i32(a,uint32(l6))=7
goto b
n: *_i32(a,uint32(l6))=7
goto c
o: *_i32(a,uint32(l6))=7
goto g
p: *_i32(a,uint32(l6))=7
goto d
q: *_i32(a,uint32(l6))=7
S=0
T=D
goto h
r:base.MemoryFill(m,f,int32(0),C)
goto s
t:ah=i-1
d=ah
A: *_i32(a,uint32(b)+44)=0
*_i32(a,uint32(b)+40)=25984444
*_i32(a,uint32(b)+52)=c
*_i32(a,uint32(b)+48)=e+d*c<<2
if d!=ah{goto B
}
C:k= *_i32(a,uint32(l0)+156)
*_i32(a,uint32(b)+24)=25984728
ak=2
bP= *_i32(a,uint32(ag+d<<(uint(ak)%32)))
al= *_i32(a,uint32(k)+24)
*_i32(a,uint32(b)+32)=al
bQ= *_i32(a,uint32(k)+16)
*_i32(a,uint32(b)+28)=bQ+al*bP<<(uint(ak)%32)
am=88
an=104
Fn34625(m,c,k+72,k+am,k+an,b+24,b+40,b+am,b+an)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
*_i32(a,uint32(b)+40)=25984444
bS= *_i32(a,uint32(b)+44)
Fn34280(m,bS)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
if 0<d{d=d-1
goto A
}
bU= *_i32(a,uint32(b)+64)
G=bU
goto u
B:t=0
*_i32(a,uint32(b)+28)=t
*_i32(a,uint32(b)+24)=25984444
*_i32(a,uint32(b)+36)=c
*_i32(a,uint32(b)+32)=e+(d+1)*c<<2
if t<c{goto D
}
aj=t
E: *_i32(a,uint32(b)+24)=25984444
Fn34280(m,aj)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
goto C
D:E=t
F=0
F:bG= *_i32(a,uint32(b)+24)
bH= *_i32(a,uint32(bG)+12)
dc=m.T0[bH].(func(*base.Module,int32,int32)float32)(m,b+24,F)
a=m.M
bI= *_i32(a,uint32(b)+48)
*_f32(a,uint32(bI+E))=dc
ai=F+1
bJ= *_i32(a,uint32(b)+40)
bK= *_i32(a,uint32(bJ)+8)
bL=m.T0[bK].(func(*base.Module,int32)int32)(m,b+40)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
if ai<bL{E=E+4
F=ai
goto F
}
bN= *_i32(a,uint32(b)+28)
aj=bN
goto E
v:bW= *_i32(a,uint32(b)+96)
base.MemoryFill(m,bW,int32(0),ar)
goto w
x:l=o
G:n= *_i32(a,uint32(l0)+156)
*_i32(a,uint32(b)+8)=25984728
as=2
at=l<<(uint(as)%32)
bX= *_i32(a,uint32(ag+at))
au= *_i32(a,uint32(n)+24)
*_i32(a,uint32(b)+16)=au
bY= *_i32(a,uint32(n)+16)
*_i32(a,uint32(b)+12)=bY+au*bX<<(uint(as)%32)
Fn34625(m,c,n+28,n+44,n+60,b+8,b+40,b+88,b+104)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
*_i32(a,uint32(b)+20)=c
*_i32(a,uint32(b)+16)=e+c*l<<2
*_i32(a,uint32(b)+12)=0
*_i32(a,uint32(b)+8)=25984444
b0= *_i32(a,uint32(b)+24)
b1= *_i32(a,uint32(b0)+8)
b2=m.T0[b1].(func(*base.Module,int32)int32)(m,b+24)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
if 0<b2{goto H
}
I: *_i32(a,uint32(b)+8)=25984444
cb= *_i32(a,uint32(b)+12)
Fn34280(m,cb)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
cd= *_i32(a,uint32(l0)+156)
ce= *_i32(a,uint32(b)+72)
cf= *_i32(a,uint32(ce)+8)
cg=m.T0[cf].(func(*base.Module,int32)int32)(m,b+72)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
if 0<cg{goto J
}
K:cp= *_i32(a,uint32(l0)+156)
cq= *_i32(a,uint32(b)+72)
cr= *_i32(a,uint32(cq)+8)
cs=m.T0[cr].(func(*base.Module,int32)int32)(m,b+72)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
if 0<cs{goto L
}
M:L= *_i32(a,uint32(b)+84)
if L<2{x=0
goto i
}
aF=L-1
aG=3
aH=aF&aG
N= *_i32(a,uint32(b)+80)
a5= *_f32(a,uint32(N))
if uint32(L-2)<uint32(aG){goto N
}
g=1
aI=0
h=N+16
Y=a5
O:a6= *_f32(a,uint32(h))
a7= *_f32(a,uint32(h-4))
a8= *_f32(a,uint32(h-8))
a9= *_f32(a,uint32(h-12))
aJ=base.F32_lt(Y,a9)
if aJ!=0{goto P
}
Z=Y
Q:aK=base.F32_lt(Z,a8)
if aK!=0{goto R
}
aa=Z
S:aL=base.F32_lt(aa,a7)
if aL!=0{goto T
}
ab=aa
U:aM=base.F32_lt(ab,a6)
if aM!=0{goto V
}
ac=ab
W:aN=g+3
if aJ!=0{goto X
}
aO=aI
Y:if aK!=0{goto Z
}
aP=aO
aa:if aL!=0{goto ab
}
aQ=aP
ac:if aM!=0{goto ad
}
w=aQ
ae:aR=g+4
if aF&-4!=aN{g=aR
aI=w
h=h+16
Y=ac
goto O
}
if aH==0{x=w
goto i
}
O=aR
aS=w
ba=ac
af:P=O
aT=aH
aU=aS
Q=N+O<<2
ad=ba
ag:bb= *_f32(a,uint32(Q))
aV=base.F32_lt(ad,bb)
if aV!=0{goto ah
}
bc=ad
ai:if aV!=0{goto aj
}
R=aU
ak:aW=1
aX=aT-aW
if aX!=0{P=P+aW
aT=aX
aU=R
Q=Q+4
ad=bc
goto ag
}
x=R
i:if l==0{goto j
}
aY=0
if base.B2i32(x==aY)|base.B2i32(x==3)==aY{goto j
}
cL= *_i32(a,uint32(bu+at))
y= *_i32(a,uint32(l4)+4)
if-1<=y{goto al
}
k:cN=Fn35902(m,l4,y+1,l6)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
if cN==0{goto am
}
cP= *_i32(a,uint32(l4)+4)
aZ=cP
an:cQ= *_i32(a,uint32(l4)+16)
*_i32(a,uint32(cQ+aZ<<2))=cL
cR= *_i32(a,uint32(l4)+4)
*_i32(a,uint32(l4)+4)=cR+1
am:a0=0
cS= *_i32(a,uint32(l6))
if a0<cS{a2=a0
goto z
}
j:a1=l+1
if a1!=i{l=a1
goto G
}
goto y
H:av=0
H=av
I=av
ao:b4= *_i32(a,uint32(b)+8)
b5= *_i32(a,uint32(b4)+12)
dd=m.T0[b5].(func(*base.Module,int32,int32)float32)(m,b+8,I)
a=m.M
b6= *_i32(a,uint32(b)+32)
*_f32(a,uint32(b6+H))=dd
aw=I+1
b7= *_i32(a,uint32(b)+24)
b8= *_i32(a,uint32(b7)+8)
b9=m.T0[b8].(func(*base.Module,int32)int32)(m,b+24)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
if aw<b9{H=H+4
I=aw
goto ao
}
goto I
J:ax=cd+132
ay=0
J=ay
K=ay
ap:ci= *_i32(a,uint32(ax))
cj= *_i32(a,uint32(ci)+12)
de=m.T0[cj].(func(*base.Module,int32,int32)float32)(m,ax,K)
a=m.M
ck= *_i32(a,uint32(b)+80)
*_f32(a,uint32(ck+J))=de
az=K+1
cl= *_i32(a,uint32(b)+72)
cm= *_i32(a,uint32(cl)+8)
cn=m.T0[cm].(func(*base.Module,int32)int32)(m,b+72)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
if az<cn{J=J+4
K=az
goto ap
}
goto K
L:aA=cp+116
u=0
aq:cu= *_i32(a,uint32(b)+56)
cv= *_i32(a,uint32(cu)+8)
cw=m.T0[cv].(func(*base.Module,int32)int32)(m,b+56)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
if 0<cw{goto ar
}
as:aE=u+1
cH= *_i32(a,uint32(b)+72)
cI= *_i32(a,uint32(cH)+8)
cJ=m.T0[cI].(func(*base.Module,int32)int32)(m,b+72)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
if aE<cJ{u=aE
goto aq
}
goto M
ar:v=0
at:aB=b+56
cy= *_i32(a,uint32(b)+56)
cz= *_i32(a,uint32(cy)+12)
df=m.T0[cz].(func(*base.Module,int32,int32)float32)(m,aB,v)
a=m.M
cA= *_i32(a,uint32(aA))
cB= *_i32(a,uint32(cA)+16)
dg=m.T0[cB].(func(*base.Module,int32,int32,int32)float32)(m,aA,v,u)
a=m.M
cC= *_i32(a,uint32(b)+80)
aC=cC+u<<2
dh= *_f32(a,uint32(aC))
*_f32(a,uint32(aC))=base.F32_add(base.F32_mul(df,dg),dh)
aD=v+1
cD= *_i32(a,uint32(b)+56)
cE= *_i32(a,uint32(cD)+8)
cF=m.T0[cE].(func(*base.Module,int32)int32)(m,aB)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
if aD<cF{v=aD
goto at
}
goto as
N:O=1
aS=0
ba=a5
goto af
P:Z=a9
goto Q
R:aa=a8
goto S
T:ab=a7
goto U
V:ac=a6
goto W
X:aO=g
goto Y
Z:aP=g+1
goto aa
ab:aQ=g+2
goto ac
ad:w=aN
goto ae
ah:bc=bb
goto ai
aj:R=P
goto ak
al:cM= *_i32(a,uint32(l4)+8)
if y<cM{aZ=y
goto an
}
goto k
goto k
}
func Fn35048(m*base.Module,l0 int32,l1 int32){a:=m.M
var eu,e,bI,ev,n,d,f,ew,bJ,aa,bK,bL,bM,J,aJ,h int32
var o,s,aK,K,bN,b,bO,aL,bP,k,bQ,bR,p,bS,aM,bT int32
var bU,bV,bW,ab,bX,bY,ac,aN,bZ,L,b0,b1,aO,q,b2,b3 int32
var b4,aP,b5,b6,b7,t,aQ,ex,ad,ey,ez,ae,eA,eB,aR,eC int32
var b8,b9,eD,ca,cb,aS,cc,cd,ce,cf,cg,N,c,ch,eE,af int32
var ci,cj,ck,u,r,v,aT,eF,ag,eG,eH,ah,eI,eJ,aU,eK int32
var cl,cm,eL,cn,co,aV,cp,cq,cr,cs,ct,O,w,aW,eM,ai int32
var eN,eO,aj,eP,eQ,aX,eR,cu,cv,eS,cw,cx,aY,cy,cz,cA int32
var cB,cC,P,cD,x,aZ,eT,ak,eU,eV,al,eW,eX,a0,eY,cE int32
var cF,eZ,cG,cH,a1,cI,cJ,cK,cL,cM,Q,y,a2,e0,am,e1 int32
var e2,an,e3,e4,a3,e5,cN,cO,e6,cP,cQ,a4,cR,cS,cT,cU int32
var cV,R,z,a5,e7,ao,e8,e9,ap,fa,fb,a6,fc,cW,cX,fd int32
var cY,cZ,a7,c0,c1,c2,c3,c4,S,A,a8,fe,aq,ff,fg,ar int32
var fh,fi,a9,fj,c5,c6,fk,c7,c8,ba,c9,da,db,dc,dd,T int32
var B,bb,fl,as,fm,fn,at,fo,fp,bc,fq,de,df,fr,dg,dh int32
var bd,di,dj,dk,dl,dm,U,C,be,fs,au,ft,fu,av,fv,fw int32
var bf,fx,dn,do,fy,dp,dq,bg,dr,ds,dt,du,dv,V,D,bh int32
var fz,aw,fA,fB,ax,fC,fD,bi,fE,dw,dx,fF,dy,dz,bj,dA int32
var dB,dC,dD,dE,W,E,bk,fG,ay,fH,fI,az,fJ,fK,bl,fL int32
var dF,dG,fM,dH,dI,bm,dJ,dK,dL,dM,dN,X,i,g,dO,fN int32
var aA,dP,dQ,dR,dS,dT,fO,bn,bo,dU,fP,bp,dV,dW,F,bq int32
var fQ,aB,fR,fS,aC,fT,fU,br,fV,dX,dY,fW,dZ,d0,bs,d1 int32
var d2,d3,d4,d5,l,Y,d6,bt,bu,d7,fX,d8,d9,ea,bv,bw int32
var bx,eb,G,aD,fY,ec,fZ,f0,f1,by,ed,ee,j,H,ef,eg int32
var bz,bA,bB,eh,aE,f2,aF,ei,ej,ek,bC,f3,I,aG,el,em int32
var bD,en,f4,f5,bE,aH,eo,bF,ep,bG,f6,eq,f7,bH,er,f8 int32
var f9,es,et,Z,aI int32
eu=m.G0
e=eu-16
m.G0=e
bI= *_i32(a,uint32(l0)+12)
ev= *_i32(a,uint32(l0)+8)
n= *_i32(a,uint32(l0)+4)
d=int32(*_i8(a,uint32(n)+35))
f= *_i32(a,uint32(n)+8)
ew= *_i32(a,uint32(f)+80)
bJ= *_i32(a,uint32(n)+56)
aa= *_i32(a,uint32(l0)+20)
bK= *_i32(a,uint32(l0)+16)
if uint32(bK)<uint32(aa){goto R
}
bL=0
S:if bL!=0{goto T
}
bM=0
U:J=bJ
aJ=bM
h=ev
o=ew
s=bK
D:if aJ==0{goto V
}
if uint32(h)<uint32(bI){goto W
}
*_i32(a,uint32(n)+56)=J
Z=h
p: *_i32(a,uint32(l0)+16)=s
*_i32(a,uint32(l0)+8)=Z
*_i32(a,uint32(f)+80)=o
m.G0=e+16
return
R:bL=bJ
goto S
T:bM=1
goto U
q:J=b
aJ=0
h=bO
o=H
s=aI
goto D
X: *_i32(a,uint32(l1))=15
Z=h
goto p
E:aL=0
if int32(1)<<(uint(b)%32)&1537!=0{goto Y
}
bP=aL
Z:if bP!=0{c=aL
goto a
}
if uint32(b&-160-32)<96{c=aL
goto a
}
k=16
bQ=b-258
if base.B2i32(uint32(bQ)<=15)&(int32(base.Ui32(int32(64575))>>(uint(bQ)%32))&1)!=0{c=k
goto a
}
bR=b& -6
if bR==336{c=k
goto a
}
p=b& -4
if p==280{c=k
goto a
}
if uint32(b&-5-313)<2{c=k
goto a
}
bS=b-321
if base.B2i32(uint32(bS)<=6)&(int32(base.Ui32(int32(79))>>(uint(bS)%32))&1)!=0{c=k
goto a
}
if p==344{c=k
goto a
}
aM=b& -2
if aM==350{c=k
goto a
}
bT=b-352
if int32(1)<<(uint(bT)%32)&2114175039!=0{goto aa
}
bU=0
ab:if bU!=0{c=k
goto a
}
bV=b-711
if int32(1)<<(uint(bV)%32)&5636097!=0{goto ac
}
bW=0
ad:if bW!=0{c=k
goto a
}
ab=17
if p==264{c=ab
goto a
}
bX=b-284
if base.B2i32(uint32(bX)<6)&int32(base.Ui32(int32(51))>>(uint(bX)%32))!=0{c=ab
goto a
}
if p==292{c=ab
goto a
}
bY=b-308
if uint32(bY)<58{goto ae
}
af:ac=18
if p==372{c=ac
goto a
}
switch b-7690{case 0,1,20,21,54,55,76,77,86,87,96,97:c=ac
goto a
case 2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,56,57,58,59,60,61,62,63,64,65,66,67,68,69,70,71,72,73,74,75,78,79,80,81,82,83,84,85,88,89,90,91,92,93,94,95:goto ag
default:}
if uint32(b-7922)<2{c=ac
goto a
}
ag:if uint32(b-7808)<6{c=ac
goto a
}
aN=19
if uint32(b-338)<2{c=aN
goto a
}
if b==376{c=aN
goto a
}
if b==8364{c=aN
goto a
}
bZ=15
if uint32(b-3585)<58{c=bZ
goto a
}
if uint32(b-3647)<29{c=bZ
goto a
}
L=14
if bR==274{c=L
goto a
}
b0=b-256
if uint32(b0)<36{goto ah
}
ai:if p==296{c=L
goto a
}
if aM==302{c=L
goto a
}
b1=b-310
if uint32(b1)<62{goto aj
}
ak:aO=2
if aM==700{c=aO
goto a
}
if b==8213{c=aO
goto a
}
if uint32(b-900)<75{c=aO
goto a
}
q=3
b2=b-1548
if int32(1)<<(uint(b2)%32)&557057!=0{goto al
}
b3=0
am:if b3!=0{c=q
goto a
}
if uint32(b-1569)<26{c=q
goto a
}
if uint32(b-1600)<19{c=q
goto a
}
if b==8203{c=q
goto a
}
if uint32(b-1632)<14{c=q
goto a
}
b4=b-65136
if base.B2i32(uint32(b4)<5)&int32(base.Ui32(int32(23))>>(uint(b4)%32))!=0{c=q
goto a
}
if uint32(b-65142)<73{c=q
goto a
}
aP=13
if uint32(b-1488)<27{c=aP
goto a
}
if b==8215{c=aP
goto a
}
if b==8254{c=aP
goto a
}
b5=12
if b==8470{c=b5
goto a
}
if uint32(b-1025)<95{c=b5
goto a
}
b6=1
b7=b-286
if base.B2i32(uint32(b7)<20)&int32(base.Ui32(int32(786435))>>(uint(b7)%32))!=0{c=b6
goto a
}
if p==536{c=b6
goto a
}
t= *_i32(a,uint32(f)+4)
aQ=e+4
if 65536<=b{goto an
}
ao:ad= *_i32(a,uint32(t)+52)
ey=int32(*_u8(a,uint32(t)+200))
switch ey{case 0:goto ap
case 1:goto aq
default:cg= -1
}
ar:N=cg
r:if N<=0{goto as
}
i=N
g=1
b:if g!=o{goto at
}
dS=0
dT=o
au:fO= *_i32(a,uint32(e)+4)
bn=dS
bo=i<<3-8
dU=i+1
av:fP=int32(uint32(fO)>>(uint(bo)%32))
*_u8(a,uint32(e+9+bn))=uint8(fP)
bp=1
dV=bn+bp
dW=dU-bp
if uint32(bp)<uint32(dW){bn=dV
bo=bo-8
dU=dW
goto av
}
j=dV
H=dT
c:ef=0
if ef<j{goto aw
}
ek=ef
bC=s
ax:f3= *_i32(a,uint32(l1))
if f3!=15{aI=bC
goto q
}
I=ek
aG=bC
ay:if j<=I{aI=aG
goto q
}
el=1
em=I+el
if(j-I)&el!=0{goto az
}
bE=I
aA:if j==em{aI=aG
goto q
}
aH=e+9+bE
eo=j-bE
aB:bF= *_i32(a,uint32(l0)+4)
ep=int32(*_i8(a,uint32(bF)+63))
bG=1
f6=ep+bG
*_u8(a,uint32(bF)+63)=uint8(f6)
eq=76
f7=int32(*_u8(a,uint32(aH)))
*_u8(a,uint32(bF+ep+eq))=uint8(f7)
bH= *_i32(a,uint32(l0)+4)
er=int32(*_i8(a,uint32(bH)+63))
f8=er+bG
*_u8(a,uint32(bH)+63)=uint8(f8)
f9=int32(*_u8(a,uint32(aH+bG)))
*_u8(a,uint32(bH+er+eq))=uint8(f9)
es=2
et=eo-es
if et!=0{aH=aH+es
eo=et
goto aB
}
aI=aG
goto q
aC: *_i32(a,uint32(n)+56)=0
b=J<<10+bN-56613888
bO=h+2
goto E
aD: *_i32(a,uint32(n)+56)=K
*_i32(a,uint32(l1))=12
Z=aK
goto p
V:if uint32(bI)<=uint32(h){Z=h
goto p
}
if uint32(aa)<=uint32(s){goto X
}
aK=h+2
K=int32(*_u16(a,uint32(h)))
if K&63488!=55296{b=K
bO=aK
goto E
}
if K&1024!=0{goto aD
}
J=K
aJ=1
h=aK
goto D
W:bN=int32(*_u16(a,uint32(h)))
if bN&64512==56320{goto aC
}
*_i32(a,uint32(n)+56)=J
*_i32(a,uint32(l1))=12
Z=h
goto p
aE:F= *_i32(a,uint32(f+r<<2))
bq=e+4
if 65536<=b{goto aF
}
aG:aB= *_i32(a,uint32(F)+52)
fR=int32(*_u8(a,uint32(F)+200))
switch fR{case 0:goto aH
case 1:goto aI
default:d5= -1
}
aJ:l=d5
s:if l<=0{j=u
H=r
goto c
}
Y= *_i32(a,uint32(e)+4)
d6=l&3
if d6==0{goto aK
}
bt=u
bu=l<<3-8
d7=d6
aL:fX=int32(uint32(Y)>>(uint(bu)%32))
*_u8(a,uint32(e+9+bt))=uint8(fX)
d8=1
d9=bt+d8
ea=d7-d8
if ea!=0{bt=d9
bu=bu-8
d7=ea
goto aL
}
bv=d9
bw=l& -4
aM:if uint32(l)<4{j=bv
H=r
goto c
}
bx=bv
eb=bw+4
G=bw<<3-16
aN:aD=e+9+bx
fY=int32(uint32(Y)>>(uint(G-16)%32))
*_u8(a,uint32(aD+3))=uint8(fY)
ec=8
fZ=int32(uint32(Y)>>(uint(G-ec)%32))
*_u8(a,uint32(aD+2))=uint8(fZ)
f0=int32(uint32(Y)>>(uint(G)%32))
*_u8(a,uint32(aD+1))=uint8(f0)
f1=int32(uint32(Y)>>(uint(G+ec)%32))
*_u8(a,uint32(aD))=uint8(f1)
by=4
ed=bx+by
ee=eb-by
if by<ee{bx=ed
eb=ee
G=G-32
goto aN
}
j=ed
H=r
goto c
as:v= *_i32(a,uint32(f)+8)
aT=e+4
if 65536<=b{goto aO
}
aP:ag= *_i32(a,uint32(v)+52)
eG=int32(*_u8(a,uint32(v)+200))
switch eG{case 0:goto aQ
case 1:goto aR
default:ct= -1
}
aS:O=ct
t:if 0<O{i=O
g=2
goto b
}
w= *_i32(a,uint32(f)+12)
aW=e+4
if 65536<=b{goto aT
}
aU:ai= *_i32(a,uint32(w)+52)
eN=int32(*_u8(a,uint32(w)+200))
switch eN{case 0:goto aV
case 1:goto aW
default:cC= -1
}
aX:P=cC
u:if 0<P{i=P
g=3
goto b
}
cD=4
x= *_i32(a,uint32(f)+16)
aZ=e+cD
if 65536<=b{goto aY
}
aZ:ak= *_i32(a,uint32(x)+52)
eU=int32(*_u8(a,uint32(x)+200))
switch eU{case 0:goto a0
case 1:goto a1
default:cM= -1
}
a2:Q=cM
v:if 0<Q{i=Q
g=cD
goto b
}
y= *_i32(a,uint32(f)+20)
a2=e+4
if 65536<=b{goto a3
}
a4:am= *_i32(a,uint32(y)+52)
e1=int32(*_u8(a,uint32(y)+200))
switch e1{case 0:goto a5
case 1:goto a6
default:cV= -1
}
a7:R=cV
w:if 0<R{i=R
g=5
goto b
}
z= *_i32(a,uint32(f)+24)
a5=e+4
if 65536<=b{goto a8
}
a9:ao= *_i32(a,uint32(z)+52)
e8=int32(*_u8(a,uint32(z)+200))
switch e8{case 0:goto ba
case 1:goto bb
default:c4= -1
}
bc:S=c4
x:if 0<S{i=S
g=6
goto b
}
A= *_i32(a,uint32(f)+28)
a8=e+4
if 65536<=b{goto bd
}
be:aq= *_i32(a,uint32(A)+52)
ff=int32(*_u8(a,uint32(A)+200))
switch ff{case 0:goto bf
case 1:goto bg
default:dd= -1
}
bh:T=dd
y:if 0<T{i=T
g=7
goto b
}
B= *_i32(a,uint32(f)+32)
bb=e+4
if 65536<=b{goto bi
}
bj:as= *_i32(a,uint32(B)+52)
fm=int32(*_u8(a,uint32(B)+200))
switch fm{case 0:goto bk
case 1:goto bl
default:dm= -1
}
bm:U=dm
z:if 0<U{i=U
g=8
goto b
}
C= *_i32(a,uint32(f)+36)
be=e+4
if 65536<=b{goto bn
}
bo:au= *_i32(a,uint32(C)+52)
ft=int32(*_u8(a,uint32(C)+200))
switch ft{case 0:goto bp
case 1:goto bq
default:dv= -1
}
br:V=dv
A:if 0<V{i=V
g=9
goto b
}
D= *_i32(a,uint32(f)+40)
bh=e+4
if 65536<=b{goto bs
}
bt:aw= *_i32(a,uint32(D)+52)
fA=int32(*_u8(a,uint32(D)+200))
switch fA{case 0:goto bu
case 1:goto bv
default:dE= -1
}
bw:W=dE
B:if 0<W{i=W
g=10
goto b
}
E= *_i32(a,uint32(f)+44)
bk=e+4
if 65536<=b{goto bx
}
by:ay= *_i32(a,uint32(E)+52)
fH=int32(*_u8(a,uint32(E)+200))
switch fH{case 0:goto bz
case 1:goto bA
default:dN= -1
}
bB:X=dN
C:if X<=0{j=0
H=o
goto c
}
i=X
g=11
goto b
a:if c!=o{goto bC
}
u=0
r=o
bD:if r!=0{goto aE
}
*_u8(a,uint32(e+9+u))=uint8(b)
j=u+1
H=r
goto c
Y:bP=base.B2i32(uint32(b)<=10)
goto Z
aa:bU=base.B2i32(uint32(bT)<=30)
goto ab
ac:bW=base.B2i32(uint32(bV)<=22)
goto ad
ae:if base.I32_wrap_i64(int64(base.Ui64(int64(216176080648667139))>>(uint(base.I64_extend_i32_u(bY))%64)))&1!=0{c=ab
goto a
}
goto af
ah:if base.I32_wrap_i64(int64(base.Ui64(int64(51539607555))>>(uint(base.I64_extend_i32_u(b0))%64)))&1!=0{c=L
goto a
}
goto ai
aj:if base.I32_wrap_i64(int64(base.Ui64(int64(3476497450254041191))>>(uint(base.I64_extend_i32_u(b1))%64)))&1!=0{c=L
goto a
}
goto ak
al:b3=base.B2i32(uint32(b2)<=19)
goto am
d:cd= *_i32(a,uint32(t)+224)
if cd==0{goto bE
}
ce=Fn35056(m,cd,b,aQ,d)
a=m.M
cf=ce>>31
cg=ce^cf-cf
goto ar
an:ex=int32(*_u8(a,uint32(t)+201))
if ex&1==0{goto d
}
goto ao
aq:eC= *_i32(a,uint32(t)+188)
b8=2
b9=1
eD=int32(*_u16(a,uint32(ad+b>>10<<(uint(b9)%32))))
ca= *_i32(a,uint32(ad+int32(uint32(b)>>(uint(b8)%32))&252+eD<<(uint(b8)%32)))
cb=b&15
aS=int32(*_u16(a,uint32(eC+ca<<5&2097120+cb<<(uint(b9)%32))))
if int32(uint32(ca)>>(uint(cb)%32))&65536==0{goto bF
}
bG: *_i32(a,uint32(aQ))=aS
if uint32(aS)<256{goto bH
}
cc=2
bI:N=cc
goto r
ap:ez= *_i32(a,uint32(t)+188)
ae=1
eA=int32(*_u16(a,uint32(ad+b>>10<<(uint(ae)%32))))
eB=int32(*_u16(a,uint32(ad+int32(uint32(b)>>3)&126+eA<<(uint(ae)%32))))
aR=int32(*_u16(a,uint32(ez+b&15<<(uint(ae)%32)+eB<<(uint(ae)%32))))
if d!=0{goto bJ
}
if uint32(aR&65535)<3072{goto d
}
bK: *_i32(a,uint32(aQ))=aR&255
N=1
goto r
bJ:if 2047<uint32(aR&65535){goto bK
}
goto d
bF:if d!=0{goto F
}
if uint32(b-57344)<6400{goto F
}
if 131071<uint32(b-983040){goto d
}
F:if aS==0{goto d
}
goto bG
bH:cc=1
goto bI
bE:N=0
goto r
bC:ch=c*5
eE=int32(*_u8(a,uint32(ch)+uint32(_consts[166])))
af=0
ci=eE
bL: *_u8(a,uint32(af+(e+9)))=uint8(ci)
cj=af+1
ck=int32(*_u8(a,uint32(af+(ch+26228401))))
if ck!=0{af=cj
ci=ck
goto bL
}
u=cj
r=c
goto bD
e:cq= *_i32(a,uint32(v)+224)
if cq==0{goto bM
}
cr=Fn35056(m,cq,b,aT,d)
a=m.M
cs=cr>>31
ct=cr^cs-cs
goto aS
aO:eF=int32(*_u8(a,uint32(v)+201))
if eF&1==0{goto e
}
goto aP
aR:eK= *_i32(a,uint32(v)+188)
cl=2
cm=1
eL=int32(*_u16(a,uint32(ag+b>>10<<(uint(cm)%32))))
cn= *_i32(a,uint32(ag+int32(uint32(b)>>(uint(cl)%32))&252+eL<<(uint(cl)%32)))
co=b&15
aV=int32(*_u16(a,uint32(eK+cn<<5&2097120+co<<(uint(cm)%32))))
if int32(uint32(cn)>>(uint(co)%32))&65536==0{goto bN
}
bO: *_i32(a,uint32(aT))=aV
if uint32(aV)<256{goto bP
}
cp=2
bQ:O=cp
goto t
aQ:eH= *_i32(a,uint32(v)+188)
ah=1
eI=int32(*_u16(a,uint32(ag+b>>10<<(uint(ah)%32))))
eJ=int32(*_u16(a,uint32(ag+int32(uint32(b)>>3)&126+eI<<(uint(ah)%32))))
aU=int32(*_u16(a,uint32(eH+b&15<<(uint(ah)%32)+eJ<<(uint(ah)%32))))
if d!=0{goto bR
}
if uint32(aU&65535)<3072{goto e
}
bS: *_i32(a,uint32(aT))=aU&255
O=1
goto t
bR:if 2047<uint32(aU&65535){goto bS
}
goto e
bN:if d!=0{goto G
}
if uint32(b-57344)<6400{goto G
}
if 131071<uint32(b-983040){goto e
}
G:if aV==0{goto e
}
goto bO
bP:cp=1
goto bQ
bM:O=0
goto t
f:cz= *_i32(a,uint32(w)+224)
if cz==0{goto bT
}
cA=Fn35056(m,cz,b,aW,d)
a=m.M
cB=cA>>31
cC=cA^cB-cB
goto aX
aT:eM=int32(*_u8(a,uint32(w)+201))
if eM&1==0{goto f
}
goto aU
aW:eR= *_i32(a,uint32(w)+188)
cu=2
cv=1
eS=int32(*_u16(a,uint32(ai+b>>10<<(uint(cv)%32))))
cw= *_i32(a,uint32(ai+int32(uint32(b)>>(uint(cu)%32))&252+eS<<(uint(cu)%32)))
cx=b&15
aY=int32(*_u16(a,uint32(eR+cw<<5&2097120+cx<<(uint(cv)%32))))
if int32(uint32(cw)>>(uint(cx)%32))&65536==0{goto bU
}
bV: *_i32(a,uint32(aW))=aY
if uint32(aY)<256{goto bW
}
cy=2
bX:P=cy
goto u
aV:eO= *_i32(a,uint32(w)+188)
aj=1
eP=int32(*_u16(a,uint32(ai+b>>10<<(uint(aj)%32))))
eQ=int32(*_u16(a,uint32(ai+int32(uint32(b)>>3)&126+eP<<(uint(aj)%32))))
aX=int32(*_u16(a,uint32(eO+b&15<<(uint(aj)%32)+eQ<<(uint(aj)%32))))
if d!=0{goto bY
}
if uint32(aX&65535)<3072{goto f
}
bZ: *_i32(a,uint32(aW))=aX&255
P=1
goto u
bY:if 2047<uint32(aX&65535){goto bZ
}
goto f
bU:if d!=0{goto H
}
if uint32(b-57344)<6400{goto H
}
if 131071<uint32(b-983040){goto f
}
H:if aY==0{goto f
}
goto bV
bW:cy=1
goto bX
bT:P=0
goto u
g:cJ= *_i32(a,uint32(x)+224)
if cJ==0{goto b0
}
cK=Fn35056(m,cJ,b,aZ,d)
a=m.M
cL=cK>>31
cM=cK^cL-cL
goto a2
aY:eT=int32(*_u8(a,uint32(x)+201))
if eT&1==0{goto g
}
goto aZ
a1:eY= *_i32(a,uint32(x)+188)
cE=2
cF=1
eZ=int32(*_u16(a,uint32(ak+b>>10<<(uint(cF)%32))))
cG= *_i32(a,uint32(ak+int32(uint32(b)>>(uint(cE)%32))&252+eZ<<(uint(cE)%32)))
cH=b&15
a1=int32(*_u16(a,uint32(eY+cG<<5&2097120+cH<<(uint(cF)%32))))
if int32(uint32(cG)>>(uint(cH)%32))&65536==0{goto b1
}
b2: *_i32(a,uint32(aZ))=a1
if uint32(a1)<256{goto b3
}
cI=2
b4:Q=cI
goto v
a0:eV= *_i32(a,uint32(x)+188)
al=1
eW=int32(*_u16(a,uint32(ak+b>>10<<(uint(al)%32))))
eX=int32(*_u16(a,uint32(ak+int32(uint32(b)>>3)&126+eW<<(uint(al)%32))))
a0=int32(*_u16(a,uint32(eV+b&15<<(uint(al)%32)+eX<<(uint(al)%32))))
if d!=0{goto b5
}
if uint32(a0&65535)<3072{goto g
}
b6: *_i32(a,uint32(aZ))=a0&255
Q=1
goto v
b5:if 2047<uint32(a0&65535){goto b6
}
goto g
b1:if d!=0{goto I
}
if uint32(b-57344)<6400{goto I
}
if 131071<uint32(b-983040){goto g
}
I:if a1==0{goto g
}
goto b2
b3:cI=1
goto b4
b0:Q=0
goto v
h:cS= *_i32(a,uint32(y)+224)
if cS==0{goto b7
}
cT=Fn35056(m,cS,b,a2,d)
a=m.M
cU=cT>>31
cV=cT^cU-cU
goto a7
a3:e0=int32(*_u8(a,uint32(y)+201))
if e0&1==0{goto h
}
goto a4
a6:e5= *_i32(a,uint32(y)+188)
cN=2
cO=1
e6=int32(*_u16(a,uint32(am+b>>10<<(uint(cO)%32))))
cP= *_i32(a,uint32(am+int32(uint32(b)>>(uint(cN)%32))&252+e6<<(uint(cN)%32)))
cQ=b&15
a4=int32(*_u16(a,uint32(e5+cP<<5&2097120+cQ<<(uint(cO)%32))))
if int32(uint32(cP)>>(uint(cQ)%32))&65536==0{goto b8
}
b9: *_i32(a,uint32(a2))=a4
if uint32(a4)<256{goto ca
}
cR=2
cb:R=cR
goto w
a5:e2= *_i32(a,uint32(y)+188)
an=1
e3=int32(*_u16(a,uint32(am+b>>10<<(uint(an)%32))))
e4=int32(*_u16(a,uint32(am+int32(uint32(b)>>3)&126+e3<<(uint(an)%32))))
a3=int32(*_u16(a,uint32(e2+b&15<<(uint(an)%32)+e4<<(uint(an)%32))))
if d!=0{goto cc
}
if uint32(a3&65535)<3072{goto h
}
cd: *_i32(a,uint32(a2))=a3&255
R=1
goto w
cc:if 2047<uint32(a3&65535){goto cd
}
goto h
b8:if d!=0{goto J
}
if uint32(b-57344)<6400{goto J
}
if 131071<uint32(b-983040){goto h
}
J:if a4==0{goto h
}
goto b9
ca:cR=1
goto cb
b7:R=0
goto w
i:c1= *_i32(a,uint32(z)+224)
if c1==0{goto ce
}
c2=Fn35056(m,c1,b,a5,d)
a=m.M
c3=c2>>31
c4=c2^c3-c3
goto bc
a8:e7=int32(*_u8(a,uint32(z)+201))
if e7&1==0{goto i
}
goto a9
bb:fc= *_i32(a,uint32(z)+188)
cW=2
cX=1
fd=int32(*_u16(a,uint32(ao+b>>10<<(uint(cX)%32))))
cY= *_i32(a,uint32(ao+int32(uint32(b)>>(uint(cW)%32))&252+fd<<(uint(cW)%32)))
cZ=b&15
a7=int32(*_u16(a,uint32(fc+cY<<5&2097120+cZ<<(uint(cX)%32))))
if int32(uint32(cY)>>(uint(cZ)%32))&65536==0{goto cf
}
cg: *_i32(a,uint32(a5))=a7
if uint32(a7)<256{goto ch
}
c0=2
ci:S=c0
goto x
ba:e9= *_i32(a,uint32(z)+188)
ap=1
fa=int32(*_u16(a,uint32(ao+b>>10<<(uint(ap)%32))))
fb=int32(*_u16(a,uint32(ao+int32(uint32(b)>>3)&126+fa<<(uint(ap)%32))))
a6=int32(*_u16(a,uint32(e9+b&15<<(uint(ap)%32)+fb<<(uint(ap)%32))))
if d!=0{goto cj
}
if uint32(a6&65535)<3072{goto i
}
ck: *_i32(a,uint32(a5))=a6&255
S=1
goto x
cj:if 2047<uint32(a6&65535){goto ck
}
goto i
cf:if d!=0{goto K
}
if uint32(b-57344)<6400{goto K
}
if 131071<uint32(b-983040){goto i
}
K:if a7==0{goto i
}
goto cg
ch:c0=1
goto ci
ce:S=0
goto x
j:da= *_i32(a,uint32(A)+224)
if da==0{goto cl
}
db=Fn35056(m,da,b,a8,d)
a=m.M
dc=db>>31
dd=db^dc-dc
goto bh
bd:fe=int32(*_u8(a,uint32(A)+201))
if fe&1==0{goto j
}
goto be
bg:fj= *_i32(a,uint32(A)+188)
c5=2
c6=1
fk=int32(*_u16(a,uint32(aq+b>>10<<(uint(c6)%32))))
c7= *_i32(a,uint32(aq+int32(uint32(b)>>(uint(c5)%32))&252+fk<<(uint(c5)%32)))
c8=b&15
ba=int32(*_u16(a,uint32(fj+c7<<5&2097120+c8<<(uint(c6)%32))))
if int32(uint32(c7)>>(uint(c8)%32))&65536==0{goto cm
}
cn: *_i32(a,uint32(a8))=ba
if uint32(ba)<256{goto co
}
c9=2
cp:T=c9
goto y
bf:fg= *_i32(a,uint32(A)+188)
ar=1
fh=int32(*_u16(a,uint32(aq+b>>10<<(uint(ar)%32))))
fi=int32(*_u16(a,uint32(aq+int32(uint32(b)>>3)&126+fh<<(uint(ar)%32))))
a9=int32(*_u16(a,uint32(fg+b&15<<(uint(ar)%32)+fi<<(uint(ar)%32))))
if d!=0{goto cq
}
if uint32(a9&65535)<3072{goto j
}
cr: *_i32(a,uint32(a8))=a9&255
T=1
goto y
cq:if 2047<uint32(a9&65535){goto cr
}
goto j
cm:if d!=0{goto L
}
if uint32(b-57344)<6400{goto L
}
if 131071<uint32(b-983040){goto j
}
L:if ba==0{goto j
}
goto cn
co:c9=1
goto cp
cl:T=0
goto y
k:dj= *_i32(a,uint32(B)+224)
if dj==0{goto cs
}
dk=Fn35056(m,dj,b,bb,d)
a=m.M
dl=dk>>31
dm=dk^dl-dl
goto bm
bi:fl=int32(*_u8(a,uint32(B)+201))
if fl&1==0{goto k
}
goto bj
bl:fq= *_i32(a,uint32(B)+188)
de=2
df=1
fr=int32(*_u16(a,uint32(as+b>>10<<(uint(df)%32))))
dg= *_i32(a,uint32(as+int32(uint32(b)>>(uint(de)%32))&252+fr<<(uint(de)%32)))
dh=b&15
bd=int32(*_u16(a,uint32(fq+dg<<5&2097120+dh<<(uint(df)%32))))
if int32(uint32(dg)>>(uint(dh)%32))&65536==0{goto ct
}
cu: *_i32(a,uint32(bb))=bd
if uint32(bd)<256{goto cv
}
di=2
cw:U=di
goto z
bk:fn= *_i32(a,uint32(B)+188)
at=1
fo=int32(*_u16(a,uint32(as+b>>10<<(uint(at)%32))))
fp=int32(*_u16(a,uint32(as+int32(uint32(b)>>3)&126+fo<<(uint(at)%32))))
bc=int32(*_u16(a,uint32(fn+b&15<<(uint(at)%32)+fp<<(uint(at)%32))))
if d!=0{goto cx
}
if uint32(bc&65535)<3072{goto k
}
cy: *_i32(a,uint32(bb))=bc&255
U=1
goto z
cx:if 2047<uint32(bc&65535){goto cy
}
goto k
ct:if d!=0{goto M
}
if uint32(b-57344)<6400{goto M
}
if 131071<uint32(b-983040){goto k
}
M:if bd==0{goto k
}
goto cu
cv:di=1
goto cw
cs:U=0
goto z
l:ds= *_i32(a,uint32(C)+224)
if ds==0{goto cz
}
dt=Fn35056(m,ds,b,be,d)
a=m.M
du=dt>>31
dv=dt^du-du
goto br
bn:fs=int32(*_u8(a,uint32(C)+201))
if fs&1==0{goto l
}
goto bo
bq:fx= *_i32(a,uint32(C)+188)
dn=2
do=1
fy=int32(*_u16(a,uint32(au+b>>10<<(uint(do)%32))))
dp= *_i32(a,uint32(au+int32(uint32(b)>>(uint(dn)%32))&252+fy<<(uint(dn)%32)))
dq=b&15
bg=int32(*_u16(a,uint32(fx+dp<<5&2097120+dq<<(uint(do)%32))))
if int32(uint32(dp)>>(uint(dq)%32))&65536==0{goto cA
}
cB: *_i32(a,uint32(be))=bg
if uint32(bg)<256{goto cC
}
dr=2
cD:V=dr
goto A
bp:fu= *_i32(a,uint32(C)+188)
av=1
fv=int32(*_u16(a,uint32(au+b>>10<<(uint(av)%32))))
fw=int32(*_u16(a,uint32(au+int32(uint32(b)>>3)&126+fv<<(uint(av)%32))))
bf=int32(*_u16(a,uint32(fu+b&15<<(uint(av)%32)+fw<<(uint(av)%32))))
if d!=0{goto cE
}
if uint32(bf&65535)<3072{goto l
}
cF: *_i32(a,uint32(be))=bf&255
V=1
goto A
cE:if 2047<uint32(bf&65535){goto cF
}
goto l
cA:if d!=0{goto N
}
if uint32(b-57344)<6400{goto N
}
if 131071<uint32(b-983040){goto l
}
N:if bg==0{goto l
}
goto cB
cC:dr=1
goto cD
cz:V=0
goto A
m:dB= *_i32(a,uint32(D)+224)
if dB==0{goto cG
}
dC=Fn35056(m,dB,b,bh,d)
a=m.M
dD=dC>>31
dE=dC^dD-dD
goto bw
bs:fz=int32(*_u8(a,uint32(D)+201))
if fz&1==0{goto m
}
goto bt
bv:fE= *_i32(a,uint32(D)+188)
dw=2
dx=1
fF=int32(*_u16(a,uint32(aw+b>>10<<(uint(dx)%32))))
dy= *_i32(a,uint32(aw+int32(uint32(b)>>(uint(dw)%32))&252+fF<<(uint(dw)%32)))
dz=b&15
bj=int32(*_u16(a,uint32(fE+dy<<5&2097120+dz<<(uint(dx)%32))))
if int32(uint32(dy)>>(uint(dz)%32))&65536==0{goto cH
}
cI: *_i32(a,uint32(bh))=bj
if uint32(bj)<256{goto cJ
}
dA=2
cK:W=dA
goto B
bu:fB= *_i32(a,uint32(D)+188)
ax=1
fC=int32(*_u16(a,uint32(aw+b>>10<<(uint(ax)%32))))
fD=int32(*_u16(a,uint32(aw+int32(uint32(b)>>3)&126+fC<<(uint(ax)%32))))
bi=int32(*_u16(a,uint32(fB+b&15<<(uint(ax)%32)+fD<<(uint(ax)%32))))
if d!=0{goto cL
}
if uint32(bi&65535)<3072{goto m
}
cM: *_i32(a,uint32(bh))=bi&255
W=1
goto B
cL:if 2047<uint32(bi&65535){goto cM
}
goto m
cH:if d!=0{goto O
}
if uint32(b-57344)<6400{goto O
}
if 131071<uint32(b-983040){goto m
}
O:if bj==0{goto m
}
goto cI
cJ:dA=1
goto cK
cG:W=0
goto B
n:dK= *_i32(a,uint32(E)+224)
if dK==0{goto cN
}
dL=Fn35056(m,dK,b,bk,d)
a=m.M
dM=dL>>31
dN=dL^dM-dM
goto bB
bx:fG=int32(*_u8(a,uint32(E)+201))
if fG&1==0{goto n
}
goto by
bA:fL= *_i32(a,uint32(E)+188)
dF=2
dG=1
fM=int32(*_u16(a,uint32(ay+b>>10<<(uint(dG)%32))))
dH= *_i32(a,uint32(ay+int32(uint32(b)>>(uint(dF)%32))&252+fM<<(uint(dF)%32)))
dI=b&15
bm=int32(*_u16(a,uint32(fL+dH<<5&2097120+dI<<(uint(dG)%32))))
if int32(uint32(dH)>>(uint(dI)%32))&65536==0{goto cO
}
cP: *_i32(a,uint32(bk))=bm
if uint32(bm)<256{goto cQ
}
dJ=2
cR:X=dJ
goto C
bz:fI= *_i32(a,uint32(E)+188)
az=1
fJ=int32(*_u16(a,uint32(ay+b>>10<<(uint(az)%32))))
fK=int32(*_u16(a,uint32(ay+int32(uint32(b)>>3)&126+fJ<<(uint(az)%32))))
bl=int32(*_u16(a,uint32(fI+b&15<<(uint(az)%32)+fK<<(uint(az)%32))))
if d!=0{goto cS
}
if uint32(bl&65535)<3072{goto n
}
cT: *_i32(a,uint32(bk))=bl&255
X=1
goto C
cS:if 2047<uint32(bl&65535){goto cT
}
goto n
cO:if d!=0{goto P
}
if uint32(b-57344)<6400{goto P
}
if 131071<uint32(b-983040){goto n
}
P:if bm==0{goto n
}
goto cP
cQ:dJ=1
goto cR
cN:X=0
goto C
at:dO=g*5
fN=int32(*_u8(a,uint32(dO)+uint32(_consts[166])))
aA=0
dP=fN
cU: *_u8(a,uint32(aA+(e+9)))=uint8(dP)
dQ=aA+1
dR=int32(*_u8(a,uint32(aA+(dO+26228401))))
if dR!=0{aA=dQ
dP=dR
goto cU
}
dS=dQ
dT=g
goto au
o:d2= *_i32(a,uint32(F)+224)
if d2==0{goto cV
}
d3=Fn35056(m,d2,b,bq,d)
a=m.M
d4=d3>>31
d5=d3^d4-d4
goto aJ
aF:fQ=int32(*_u8(a,uint32(F)+201))
if fQ&1==0{goto o
}
goto aG
aI:fV= *_i32(a,uint32(F)+188)
dX=2
dY=1
fW=int32(*_u16(a,uint32(aB+b>>10<<(uint(dY)%32))))
dZ= *_i32(a,uint32(aB+int32(uint32(b)>>(uint(dX)%32))&252+fW<<(uint(dX)%32)))
d0=b&15
bs=int32(*_u16(a,uint32(fV+dZ<<5&2097120+d0<<(uint(dY)%32))))
if int32(uint32(dZ)>>(uint(d0)%32))&65536==0{goto cW
}
cX: *_i32(a,uint32(bq))=bs
if uint32(bs)<256{goto cY
}
d1=2
cZ:l=d1
goto s
aH:fS= *_i32(a,uint32(F)+188)
aC=1
fT=int32(*_u16(a,uint32(aB+b>>10<<(uint(aC)%32))))
fU=int32(*_u16(a,uint32(aB+int32(uint32(b)>>3)&126+fT<<(uint(aC)%32))))
br=int32(*_u16(a,uint32(fS+b&15<<(uint(aC)%32)+fU<<(uint(aC)%32))))
if d!=0{goto c0
}
if uint32(br&65535)<3072{goto o
}
c1: *_i32(a,uint32(bq))=br&255
l=1
goto s
c0:if 2047<uint32(br&65535){goto c1
}
goto o
cW:if d!=0{goto Q
}
if uint32(b-57344)<6400{goto Q
}
if 131071<uint32(b-983040){goto o
}
Q:if bs==0{goto o
}
goto cX
cY:d1=1
goto cZ
cV:l=0
goto s
aK:bv=u
bw=l
goto aM
c2: *_i32(a,uint32(l1))=15
I=bz
aG=aE
goto ay
aw:eg=aa-s
if uint32(eg)<=uint32(aa){goto c3
}
bz=0
c4:bA=bz
bB=e+9
eh=j
aE=s
c5:if bA==0{goto c2
}
f2=int32(*_u8(a,uint32(bB)))
*_u8(a,uint32(aE))=uint8(f2)
aF=1
ei=aE+aF
ej=eh-aF
if ej!=0{bA=bA-aF
bB=bB+aF
eh=ej
aE=ei
goto c5
}
ek=j
bC=ei
goto ax
c3:bz=eg
goto c4
az:bD= *_i32(a,uint32(l0)+4)
en=int32(*_i8(a,uint32(bD)+63))
f4=en+1
*_u8(a,uint32(bD)+63)=uint8(f4)
f5=int32(*_u8(a,uint32(e+9+I)))
*_u8(a,uint32(bD+en+76))=uint8(f5)
bE=em
goto aA
}
func Fn35744(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var E,bI,d,aO,bJ,Y,aP,k,Z,l,aQ,n,aR,F,aS,b int32
var h,aT,bK,aU,bL,bM,bN,G,bO,aV,au,aW,aX,aY,aZ,bP int32
var bQ,bR,a0,bS,s,H,a1,t,a2,aa,av,aw,ax,ay,bT,a3 int32
var bU,ab,a4,a5,a6,a7,i,o,u,a8,a9,I,ba,J,K,bb int32
var c,ac,bV,bc,bW,bX,bY,L,bZ,bd,be,ad,az,bf,bg,N int32
var ae,O,af,aA,b0,bh,b1,bi,aB,P,b2,bj,bk,bl,aC,bm int32
var b3,b4,ag,b5,w,b6,x,bn,bo,ah,aD,b7,aE,bp,bq,Q int32
var ai,R,aj,br,aF,S,ak,al,v,e,j,f,aG,bs,bt,b8 int32
var aH,aI,bu,am,bv,y,b9,aJ,bw,bx,p,by,aK,bz,ca,z int32
var an,T,U,ao,ap,aq,ar,A,g,B,q,V,bA,r,as,bB int32
var cb,C,cc,aL,bC,bD,W,cd,bE,ce,D,cf,aM,bF,bG,X int32
var at,cg,ch,bH int32
var aN int64
E=0
bI=m.G0
d=bI-32
m.G0=d
if l0==4{goto G
}
aN=0
*_i64(a,uint32(d)+12)=aN
*_i64(a,uint32(d)+20)=aN
*_i64(a,uint32(d)+4)=aN
*_i32(a,uint32(d))=l5
*_i32(a,uint32(d)+12)=l6
if l0==2{goto H
}
br=26021040
I:aF=l1&16384
S=0
ak=E
al=E
u:if l6<=S{goto J
}
v=S
e=ak
j=al
K:f=int32(*_u16(a,uint32(l5+v<<1)))
if uint32(f)<=382{goto L
}
if 55295<uint32(f){ao=v
ap=f
aq=e
ar=j
goto e
}
bt= *(*int32)(unsafe.Add(a,_consts[167]))
b8=int32(*_u16(a,uint32(bt+int32(uint32(f)>>4)&4094)))
aH=int32(*_u16(a,uint32(bt+b8<<3+f&31<<1)))
if aH&8!=0{ao=v
ap=f
aq=e
ar=j
goto e
}
aI=v+1
bu=base.I32_extend16_s(aH)>>7
if bu==0{z=aI
an=f
T=e
U=j
goto f
}
if aH&3!=1{z=aI
an=f
T=e
U=j
goto f
}
am=aI
bv=bu
M:y=am+(j^ -1)
if y<=0{goto N
}
if l7!=0{goto O
}
P:if aF!=0{goto Q
}
if uint32(e^2147483647)<uint32(y){goto v
}
aJ=e+y
if l4<aJ{p=aJ
goto k
}
bw=1
if y<=0{goto w
}
bx=y<<1
if bx==0{goto w
}
base.MemoryCopy(m,l3+e<<(uint(bw)%32),l5+j<<(uint(bw)%32),bx)
w:p=aJ
k:if p<0{goto v
}
by=f+bv
if p<l4{goto R
}
if p==2147483647{aK= -1
goto S
}
T:aK=p+1
S:if l7!=0{goto U
}
V:if 0<=aK{z=am
an=by
T=aK
U=am
goto f
}
v: *_i32(a,uint32(l8))=8
x:at=0
y:cg= *_i32(a,uint32(l8))
if 0<cg{goto b
}
if l4<at{goto W
}
if l7==0{goto b
}
ch= *_i32(a,uint32(l8))
if 0<ch{goto b
}
bH= *_i32(a,uint32(l7)+20)
if bH<=0{goto b
}
*_i32(a,uint32(l8))=bH
b:m.G0=d+32
return at
G:aO=0
bJ=m.G0
Y=bJ-16
m.G0=Y
if l6<=aO{aj=E
goto l
}
aP=l1&16384
k=aO
Z=E
l=E
X:aQ=1
n=k+aQ
aR=l5+k<<(uint(aQ)%32)
F=int32(*_u16(a,uint32(aR)))
if F&64512!=55296{b=F
h=n
goto m
}
if l6==n{b=F
h=n
goto m
}
aS=int32(*_u16(a,uint32(l5+n<<1)))
if aS&64512!=56320{b=F
h=n
goto m
}
b=F<<10+aS-56613888
h=k+2
m:aT=Z&1
if uint32(b)<=55295{goto Y
}
if uint32(b)<=65535{goto Z
}
if 1114111<uint32(b){G=3596
goto g
}
if 919551<uint32(b){G=13540
goto g
}
bM=int32(*_u16(a,uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[168])))
bN=int32(*_u16(a,uint32(int32(uint32(b)>>4)&126+bM<<1)+uint32(_consts[169])))
G=b&31+bN<<2
g:bO=int32(*_u16(a,uint32(G<<1)+uint32(_consts[169])))
aV=bO&7
if aV&4!=0{goto aa
}
au=base.B2i32(aV!=0)
ab:if uint32(b-8487)<4294959689{goto h
}
if uint32(b-1024)<6912{goto h
}
if uint32(b)<1024{goto ac
}
if 8192<=uint32(b){goto ad
}
aW=26273920
aX= -15872
ae:aY=int32(*_u16(a,uint32(aX+(aW+b<<1))))
if aY==0{goto h
}
s=aY
af:H=s&1023
if s&4096==0{t=s
goto n
}
if Z&6==0{t=s
goto n
}
switch H-921{case 0,12:goto ag
default:t=s
}
n:a2=int32(uint32(t)>>13)&1
aa=t&16384
if l6<=h{i=h
o=t
u=a2
goto z
}
av=h
aw=l5+h<<1
ax=t
ay=a2
ah:bT=int32(*_u16(a,uint32(aw)))
a3=bT-768
if uint32(a3)<=69{goto ai
}
ab=0
aj:if ab==0{i=av
o=ax
u=ay
goto z
}
a4=ab|ax
a5=1
a6=int32(uint32(ab)>>13)&a5+ay
a7=av+a5
if l6!=a7{av=a7
aw=aw+2
ax=a4
ay=a6
goto ah
}
i=l6
o=a4
u=a6
z:if aa!=0{goto ak
}
a8=2
al:if o&53248==20480{goto am
}
a9=0
an:if H!=919{goto c
}
if o&16384==0{goto c
}
if u!=0{goto c
}
if aT!=0{goto c
}
I=i
ao:if l6<=I{goto ap
}
ba=1
J=I+ba
K=int32(*_u16(a,uint32(l5+I<<(uint(ba)%32))))
if K&64512!=55296{c=K
ac=J
goto o
}
if l6==J{c=K
ac=J
goto o
}
bb=int32(*_u16(a,uint32(l5+J<<1)))
if bb&64512!=56320{c=K
ac=J
goto o
}
c=K<<10+bb-56613888
ac=I+2
o:if uint32(c)<=55295{goto aq
}
if uint32(c)<=65535{goto ar
}
if 1114111<uint32(c){L=3596
goto i
}
if 919551<uint32(c){L=13540
goto i
}
bX=int32(*_u16(a,uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[168])))
bY=int32(*_u16(a,uint32(int32(uint32(c)>>4)&126+bX<<1)+uint32(_consts[169])))
L=c&31+bY<<2
i:bZ=int32(*_u16(a,uint32(L<<1)+uint32(_consts[169])))
bd=bZ&7
if bd&4!=0{I=ac
goto ao
}
if bd!=0{goto c
}
ap:if aa!=0{goto as
}
be=919
at:N=o
ae=base.B2i32(aa!=0)
O=be
af=base.B2i32(aa==0)
p:aA=au|a9
if aP|l7==0{goto j
}
b0=int32(*_u16(a,uint32(aR)))
bh=base.B2i32(O!=b0)|base.B2i32(u!=0)
if N&98304!=0{goto au
}
aB=bh
P=n
av:if ae==0{goto aw
}
bk=aB
bl=P
ax:aC=i-k
bm=bl-k+u
if bk|base.B2i32(aC!=bm)!=0{goto ay
}
if l7!=0{goto az
}
aA:if aP==0{goto j
}
Q=i
ai=aA
R=l
q:if Q<l6{k=Q
Z=ai
l=R
goto X
}
aj=R
l:m.G0=Y+16
at=aj
goto y
Y:bK=int32(*_u16(a,uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[169])))
G=b&31+bK<<2
goto g
Z:if uint32(b)<56320{goto aB
}
aU=0
aC:bL=int32(*_u16(a,uint32(int32(uint32(b)>>4)&268435454+aU)+uint32(_consts[169])))
G=b&31+bL<<2
goto g
aB:aU=640
goto aC
aa:au=aT
goto ab
h:aZ=0
bP=Fn34910(m,b,aZ,aZ,Y+12,4)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
bR= *_i32(a,uint32(Y)+12)
a0=Fn35741(m,l3,l,l4,bP,bR,h-k,l1,l7)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
if a0<0{goto aD
}
Q=h
ai=au
R=a0
goto q
ad:if b==8486{s=5033
goto af
}
goto h
ac:aW=26273632
aX= -1760
goto ae
a:return 0
aD: *_i32(a,uint32(l8))=8
aj=0
goto l
ag:if Z&4!=0{goto aE
}
a1=65536
aF:t=a1|s
goto n
aE:a1=32768
goto aF
ai:bU= *_i32(a,uint32(a3<<2)+uint32(_consts[170]))
ab=bU
goto aj
ak:a8=4
goto al
am:a9=a8
goto an
c:ad=0
az=1
if o&32768==ad{N=o
ae=az
O=H
af=ad
goto p
}
switch H-921{case 0:goto aG
default:N=o
ae=az
O=H
af=ad
goto p
case 12:goto aH
}
aq:bV=int32(*_u16(a,uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[169])))
L=c&31+bV<<2
goto i
ar:if uint32(c)<56320{goto aI
}
bc=0
aJ:bW=int32(*_u16(a,uint32(int32(uint32(c)>>4)&268435454+bc)+uint32(_consts[169])))
L=c&31+bW<<2
goto i
aI:bc=640
goto aJ
as:be=905
goto at
A:N=bg
ae=az
O=bf
af=ad
goto p
aH:bf=939
bg=0
goto A
aG:bf=938
bg=0
goto A
j:if l<l4{goto aK
}
if l==2147483647{goto d
}
aL:ag=l+1
if N&98304!=0{goto aM
}
w=ag
aN:if af!=0{goto aO
}
x=w
aP:if x<0{goto B
}
if u<=0{goto B
}
bn=1
bo=u+bn
ah=x
aD=l3+x<<(uint(bn)%32)
aQ:if ah<l4{goto aR
}
if ah==2147483647{goto d
}
aS:aE=1
bp=ah+aE
bq=bo-aE
if uint32(aE)<uint32(bq){bo=bq
ah=bp
aD=aD+2
goto aQ
}
Q=i
ai=aA
R=bp
goto q
au:if n<i{goto aT
}
bi=1
aU:aB=bh|bi
P=k+2
goto av
aT:b1=int32(*_u16(a,uint32(l5+n<<1)))
bi=base.B2i32(b1!=776)
goto aU
aw:if P<i{goto aV
}
bj=1
aW:bk=aB|bj
bl=P+1
goto ax
aV:b2=int32(*_u16(a,uint32(l5+P<<1)))
bj=base.B2i32(b2!=769)
goto aW
ay:if l7==0{goto j
}
Fn34293(m,l7,aC,bm)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
goto j
az:Fn34292(m,l7,aC)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
goto aA
d: *_i32(a,uint32(l8))=8
aj=0
goto l
aK: *_u16(a,uint32(l3+l<<1))=uint16(O)
goto aL
aM:if ag<l4{goto aX
}
if ag==2147483647{goto d
}
aY:w=l+2
goto aN
aX:b5=776
*_u16(a,uint32(l3+ag<<1))=uint16(b5)
goto aY
B:if 0<=x{Q=i
ai=aA
R=x
goto q
}
goto d
aO:if w<l4{goto aZ
}
if w==2147483647{goto d
}
a0:x=w+1
goto aP
aZ:b6=769
*_u16(a,uint32(l3+w<<1))=uint16(b6)
goto a0
aR:b7=921
*_u16(a,uint32(aD))=uint16(b7)
goto aS
H:br=26021424
goto I
a1:D=q-B
if D<=0{goto a2
}
if l7!=0{goto a3
}
a4:if aF!=0{goto a5
}
if uint32(g^2147483647)<uint32(D){goto a6
}
aM=D+g
if l4<aM{X=aM
goto r
}
bF=1
if D<=0{goto C
}
bG=D<<1
if bG==0{goto C
}
base.MemoryCopy(m,l3+g<<(uint(bF)%32),l5+B<<(uint(bF)%32),bG)
C:X=aM
r:if 0<=X{at=X
goto y
}
a6: *_i32(a,uint32(l8))=8
goto x
a7: *_i32(a,uint32(l8))=8
goto x
D:if l6<=q{goto a1
}
*_i32(a,uint32(d)+16)=q
V=q+1
if A&64512!=55296{r=V
as=A
goto s
}
if l6<=V{r=V
as=A
goto s
}
bA=int32(*_u16(a,uint32(l5+V<<1)))
if bA&64512!=56320{r=V
as=A
goto s
}
r=q+2
as=A<<10+bA-56613888
s: *_i32(a,uint32(d)+20)=r
*_i32(a,uint32(d)+28)=0
bB=Fn34910(m,as,23035,d,d+28,l0)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
if bB<0{S=r
ak=g
al=B
goto u
}
C=q-B
if C<=0{goto a8
}
if l7!=0{goto a9
}
ba:if aF!=0{goto bb
}
if uint32(g^2147483647)<uint32(C){goto E
}
aL=g+C
if l4<aL{W=aL
goto t
}
bC=1
if C<=0{goto F
}
bD=C<<1
if bD==0{goto F
}
base.MemoryCopy(m,l3+g<<(uint(bC)%32),l5+B<<(uint(bC)%32),bD)
F:W=aL
t:if W<0{goto E
}
cd= *_i32(a,uint32(d)+28)
bE=Fn35741(m,l3,W,l4,bB,cd,r-q,l1,l7)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
if 0<=bE{S=r
ak=bE
al=r
goto u
}
E:goto a7
J:A=0
g=ak
B=al
q=S
goto D
e:A=ap
g=aq
B=ar
q=ao
goto D
bc:ao=z
ap=an&65535
aq=T
ar=U
goto e
f:if z<l6{v=z
e=T
j=U
goto K
}
goto bc
L:aG=int32(*_u8(a,uint32(f+br)))
if aG==128{ao=v
ap=f
aq=e
ar=j
goto e
}
bs=v+1
if aG==0{z=bs
an=f
T=e
U=j
goto f
}
am=bs
bv=base.I32_extend8_s(aG)
goto M
N:p=e
goto k
O:Fn34292(m,l7,y)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
goto P
Q:p=e
goto k
R: *_u16(a,uint32(l3+p<<1))=uint16(by)
goto T
U:bz=1
Fn34293(m,l7,bz,bz)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
goto V
a8:W=g
goto t
a9:Fn34292(m,l7,C)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
goto ba
bb:W=g
goto t
a2:X=g
goto r
a3:Fn34292(m,l7,D)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
goto a4
a5:X=g
goto r
W: *_i32(a,uint32(l8))=15
goto b
}
func Fn36978(m*base.Module,l0 int32,l1 int32){a:=m.M
var fb,b,bm,bn,bo,x,bp,bq,br,bs,bt,aD,bu,bv,aE,bw int32
var bx,by,bz,bA,bB,aF,bC,aG,aH,bD,bE,y,bF,bG,aI,bH int32
var aJ,bI,bJ,bK,bL,aK,aL,aM,bM,bN,bO,c,bP,bQ,bR,bS int32
var bT,bU,bV,bW,aN,U,bX,bY,at,aO,bZ,b0,b1,aP,fc,b2 int32
var fd,fe,b3,ff,fg,b4,fh,fi,b5,fj,fk,b6,fl,fm,b7,fn int32
var fo,b8,fp,fq,b9,fr,fs,ft,ca,aQ,fu,fv,aR,aS,cb,aT int32
var aU,aV,aW,aX,cc,aY,cd,ce,cf,aZ,cg,a0,ch,ci,a1,cj int32
var ck,cl,cm,cn,co,cp,cq,cr,cs,ct,cu,cv,cw,cx,cy,cz int32
var cA,cB,cC,cD,cE,cF,cG,cH,cI,cJ,cK,cL,cM,cN,cO,cP int32
var cQ,cR,cS,cT,cU,cV,cW,cX,cY,cZ,c0,c1,c2,c3,c4,c5 int32
var c6,c7,c8,c9,da,db,dc,dd,de,fw,fx,fy,fz,fA,fB,fC int32
var fD,fE,fF,fG,df,fH,dg,fI,dh,fJ,di,fK,dj,fL,dk,fM int32
var dl,fN,dm,fO,dn,fP int32
var z,a2,A,V,W,k,H,l,I,au,n,a3,av,ad,ae,a4 int64
var do,J,dp,K,dq,af,dr,ag,ds,dt,ah,fQ,du,a5,a6,dv int64
var dw,dx,dy,dz,dA,dB,fR,dC,dD,ai,fS,dE,dF,fT,dG,dH int64
var dI,fU,dJ,dK,dL,fV,fW,dM,dN,fX,dO,dP,fY,fZ,B,a7 int64
var C,X,Y,o,L,p,N,aw,q,a8,ax,aj,ak,a9,dQ,O int64
var dR,P,dS,al,dT,am,dU,dV,an,f0,dW,ba,bb,dX,dY,dZ int64
var d0,d1,d2,d3,f1,d4,d5,ao,f2,d6,d7,f3,d8,d9,ea,f4 int64
var eb,ec,ed,f5,f6,ee,ef,f7,eg,eh,f8,f9,D,r,ap,E int64
var s,aq,bc,Q,t,Z,f,ei,d,ej,e,aa,bd,ay,be,R int64
var ek,g,el,h,az,em,en,i,ga,eo,bf,bg,ep,eq,er,es int64
var et,eu,ev,gb,ew,ex,j,gc,ey,ez,gd,eA,eB,eC,ge,aA int64
var eD,eE,gf,gg,eF,eG,gh,eH,eI,eJ,gi,gj,F,bh,G,ab int64
var ac,u,S,v,T,aB,w,bi,aC,ar,as,bj,eK,eL,eM,eN int64
var eO,eP,gk,eQ,bk,bl,eR,eS,eT,eU,eV,eW,eX,gl,eY,eZ int64
var gm,e0,e1,gn,e2,e3,e4,gp,e5,e6,gq,gr,e7,e8,gs,e9 int64
var fa,gt,gu int64
fb=m.G0
b=fb-48
m.G0=b
bm=24
bn=12
bo= *_i32(a,uint32(l1+bn))
x=1
z=base.I64_extend_i32_s(bo<<(uint(x)%32))
a2=base.I64_extend_i32_s(bo)
bp=16
bq= *_i32(a,uint32(l1+bp))
A=base.I64_extend_i32_s(bq)
br=8
bs= *_i32(a,uint32(l1+br))
V=base.I64_extend_i32_s(bs<<(uint(x)%32))
bt=20
aD= *_i32(a,uint32(l1+bt))
W=base.I64_extend_i32_s(aD<<(uint(x)%32))
bu=4
bv= *_i32(a,uint32(l1+bu))
k=base.I64_extend_i32_s(bv<<(uint(x)%32))
aE= *_i32(a,uint32(l1+bm))
H=base.I64_extend_i32_s(aE)
bw= *_i32(a,uint32(l1))
l=base.I64_extend_i32_s(bw<<(uint(x)%32))
bx=32
by= *_i32(a,uint32(l1+bx))
bz=19
I=base.I64_extend_i32_s(by*bz)
au=base.I64_extend_i32_s(by)
bA=36
bB= *_i32(a,uint32(l1+bA))
aF=38
n=base.I64_extend_i32_s(bB*aF)
bC=28
aG= *_i32(a,uint32(l1+bC))
a3=base.I64_extend_i32_s(aG<<(uint(x)%32))
av=base.I64_extend_i32_s(aD)
ad=base.I64_extend_i32_s(bs)
ae=base.I64_extend_i32_s(aG*aF)
a4=base.I64_extend_i32_s(aG)
do=k*z+ad*ad+l*A+ae*a4+I*base.I64_extend_i32_s(aE<<(uint(x)%32))+n*W
J=33554432
dp=do+J
K=26
dq=k*A+V*a2+av*l+I*a3+n*H+dp>>(uint(K)%64)
af=16777216
dr=dq+af
ag=25
ds=z*a2+A*V+W*k+H*l+I*au+n*a3+dr>>(uint(ag)%64)
dt=ds+J
ah=4227858432
fQ=ds-dt&ah
*_u32(a,uint32(l0+bm))=uint32(fQ)
du=base.I64_extend_i32_s(bv)
a5=base.I64_extend_i32_s(aE*bz)
a6=base.I64_extend_i32_s(bq<<(uint(x)%32))
dv=base.I64_extend_i32_s(bw)
dw=base.I64_extend_i32_s(aD*aF)*av+dv*dv+a5*a6+z*ae+I*V+k*n
dx=dw+J
dy=W*a5+l*du+A*ae+I*z+n*ad+dx>>(uint(K)%64)
dz=dy+af
dA=l*ad+k*du+a5*H+W*ae+I*a6+n*z+dz>>(uint(ag)%64)
dB=dA+J
fR=dA-dB&ah
*_u32(a,uint32(l0+br))=uint32(fR)
dC=V*av+A*z+k*H+l*a4+n*au+dt>>(uint(K)%64)
dD=dC+af
ai=4261412864
fS=dC-dD&ai
*_u32(a,uint32(l0+bC))=uint32(fS)
dE=l*a2+k*ad+H*ae+I*W+n*A+dB>>(uint(K)%64)
dF=dE+af
fT=dE-dF&ai
*_u32(a,uint32(l0+bn))=uint32(fT)
dG=base.I64_extend_i32_s(bB)
dH=H*V+A*A+z*W+k*a3+l*au+n*dG+dD>>(uint(ag)%64)
dI=dH+J
fU=dH-dI&ah
*_u32(a,uint32(l0+bx))=uint32(fU)
dJ= -67108864
dK=do-dp&dJ+dF>>(uint(ag)%64)
dL=dK+J
fV=dq-dr&ai+int64(uint64(dL)>>(uint(K)%64))
*_u32(a,uint32(l0+bt))=uint32(fV)
fW=dK-dL&ah
*_u32(a,uint32(l0+bp))=uint32(fW)
dM=z*H+av*a6+V*a4+k*au+l*dG+dI>>(uint(K)%64)
dN=dM+af
fX=dM-dN&ai
*_u32(a,uint32(l0+bA))=uint32(fX)
dO=dw-dx&dJ+dN>>(uint(ag)%64)*19
dP=dO+J
fY=dy-dz&ai+int64(uint64(dP)>>(uint(K)%64))
*_u32(a,uint32(l0+bu))=uint32(fY)
fZ=dO-dP&ah
*_u32(a,uint32(l0))=uint32(fZ)
aH=l0+80
bD=l1+40
bE= *_i32(a,uint32(l1+52))
y=1
B=base.I64_extend_i32_s(bE<<(uint(y)%32))
a7=base.I64_extend_i32_s(bE)
bF= *_i32(a,uint32(l1+56))
C=base.I64_extend_i32_s(bF)
bG= *_i32(a,uint32(l1+48))
X=base.I64_extend_i32_s(bG<<(uint(y)%32))
aI= *_i32(a,uint32(l1+60))
Y=base.I64_extend_i32_s(aI<<(uint(y)%32))
bH= *_i32(a,uint32(l1+44))
o=base.I64_extend_i32_s(bH<<(uint(y)%32))
aJ= *_i32(a,uint32(l1+64))
L=base.I64_extend_i32_s(aJ)
bI= *_i32(a,uint32(bD))
p=base.I64_extend_i32_s(bI<<(uint(y)%32))
bJ= *_i32(a,uint32(l1+72))
bK=19
N=base.I64_extend_i32_s(bJ*bK)
aw=base.I64_extend_i32_s(bJ)
bL= *_i32(a,uint32(l1+76))
aK=38
q=base.I64_extend_i32_s(bL*aK)
aL= *_i32(a,uint32(l1+68))
a8=base.I64_extend_i32_s(aL<<(uint(y)%32))
ax=base.I64_extend_i32_s(aI)
aj=base.I64_extend_i32_s(bG)
ak=base.I64_extend_i32_s(aL*aK)
a9=base.I64_extend_i32_s(aL)
dQ=o*B+aj*aj+p*C+ak*a9+N*base.I64_extend_i32_s(aJ<<(uint(y)%32))+q*Y
O=33554432
dR=dQ+O
P=26
dS=o*C+X*a7+ax*p+N*a8+q*L+dR>>(uint(P)%64)
al=16777216
dT=dS+al
am=25
dU=B*a7+C*X+Y*o+L*p+N*aw+q*a8+dT>>(uint(am)%64)
dV=dU+O
an=4227858432
f0=dU-dV&an
*_u32(a,uint32(l0+104))=uint32(f0)
dW=base.I64_extend_i32_s(bH)
ba=base.I64_extend_i32_s(aJ*bK)
bb=base.I64_extend_i32_s(bF<<(uint(y)%32))
dX=base.I64_extend_i32_s(bI)
dY=base.I64_extend_i32_s(aI*aK)*ax+dX*dX+ba*bb+B*ak+N*X+o*q
dZ=dY+O
d0=Y*ba+p*dW+C*ak+N*B+q*aj+dZ>>(uint(P)%64)
d1=d0+al
d2=p*aj+o*dW+ba*L+Y*ak+N*bb+q*B+d1>>(uint(am)%64)
d3=d2+O
f1=d2-d3&an
*_u32(a,uint32(l0+88))=uint32(f1)
d4=X*ax+C*B+o*L+p*a9+q*aw+dV>>(uint(P)%64)
d5=d4+al
ao=4261412864
f2=d4-d5&ao
*_u32(a,uint32(l0+108))=uint32(f2)
d6=p*a7+o*aj+L*ak+N*Y+q*C+d3>>(uint(P)%64)
d7=d6+al
f3=d6-d7&ao
*_u32(a,uint32(l0+92))=uint32(f3)
d8=base.I64_extend_i32_s(bL)
d9=L*X+C*C+B*Y+o*a8+p*aw+q*d8+d5>>(uint(am)%64)
ea=d9+O
f4=d9-ea&an
*_u32(a,uint32(l0+112))=uint32(f4)
eb= -67108864
ec=dQ-dR&eb+d7>>(uint(am)%64)
ed=ec+O
f5=dS-dT&ao+int64(uint64(ed)>>(uint(P)%64))
*_u32(a,uint32(l0+100))=uint32(f5)
f6=ec-ed&an
*_u32(a,uint32(l0+96))=uint32(f6)
ee=B*L+ax*bb+X*a9+o*aw+p*d8+ea>>(uint(P)%64)
ef=ee+al
f7=ee-ef&ao
*_u32(a,uint32(l0+116))=uint32(f7)
eg=dY-dZ&eb+ef>>(uint(am)%64)*19
eh=eg+O
f8=d0-d1&ao+int64(uint64(eh)>>(uint(P)%64))
*_u32(a,uint32(l0+84))=uint32(f8)
f9=eg-eh&an
*_u32(a,uint32(aH))=uint32(f9)
aM=l0+120
bM=24
bN=12
bO= *_i32(a,uint32(l1+92))
c=1
D=base.I64_extend_i32_s(bO<<(uint(c)%32))
bP=4
bQ= *_i32(a,uint32(l1+84))
r=base.I64_extend_i32_s(bQ<<(uint(c)%32))
bR=8
bS= *_i32(a,uint32(l1+88))
ap=base.I64_extend_i32_s(bS)
bT=16
bU= *_i32(a,uint32(l1+96))
E=base.I64_extend_i32_s(bU)
bV= *_i32(a,uint32(l1+80))
s=base.I64_extend_i32_s(bV<<(uint(c)%32))
bW=28
aN= *_i32(a,uint32(l1+108))
U=38
aq=base.I64_extend_i32_s(aN*U)
bc=base.I64_extend_i32_s(aN)
bX=32
bY= *_i32(a,uint32(l1+112))
at=19
Q=base.I64_extend_i32_s(bY*at)
aO= *_i32(a,uint32(l1+104))
bZ=36
b0= *_i32(a,uint32(l1+116))
t=base.I64_extend_i32_s(b0*U)
b1=20
aP= *_i32(a,uint32(l1+100))
Z=base.I64_extend_i32_s(aP<<(uint(c)%32))
f=1
ei=(D*r+ap*ap+E*s+aq*bc+Q*base.I64_extend_i32_s(aO<<(uint(c)%32))+t*Z)<<(uint(f)%64)
d=33554432
ej=ei+d
e=26
aa=base.I64_extend_i32_s(bS<<(uint(c)%32))
bd=base.I64_extend_i32_s(bO)
ay=base.I64_extend_i32_s(aP)
be=base.I64_extend_i32_s(aN<<(uint(c)%32))
R=base.I64_extend_i32_s(aO)
ek=ej>>(uint(e)%64)+(r*E+aa*bd+ay*s+Q*be+t*R)<<(uint(f)%64)
g=16777216
el=ek+g
h=25
az=base.I64_extend_i32_s(bY)
em=el>>(uint(h)%64)+(D*bd+E*aa+r*Z+s*R+Q*az+t*be)<<(uint(f)%64)
en=em+d
i=4227858432
ga=em-en&i
*_u32(a,uint32(l0+144))=uint32(ga)
eo=base.I64_extend_i32_s(bV)
bf=base.I64_extend_i32_s(aO*at)
bg=base.I64_extend_i32_s(bU<<(uint(c)%32))
ep=(base.I64_extend_i32_s(aP*U)*ay+eo*eo+bf*bg+D*aq+Q*aa+r*t)<<(uint(f)%64)
eq=ep+d
er=base.I64_extend_i32_s(bQ)
es=eq>>(uint(e)%64)+(bf*Z+s*er+E*aq+Q*D+t*ap)<<(uint(f)%64)
et=es+g
eu=et>>(uint(h)%64)+(s*ap+r*er+bf*R+Z*aq+Q*bg+t*D)<<(uint(f)%64)
ev=eu+d
gb=eu-ev&i
*_u32(a,uint32(l0+128))=uint32(gb)
ew=(aa*ay+E*D+r*R+s*bc+t*az)<<(uint(f)%64)+en>>(uint(e)%64)
ex=ew+g
j=4261412864
gc=ew-ex&j
*_u32(a,uint32(l0+148))=uint32(gc)
ey=(s*bd+r*ap+R*aq+Q*Z+t*E)<<(uint(f)%64)+ev>>(uint(e)%64)
ez=ey+g
gd=ey-ez&j
*_u32(a,uint32(l0+132))=uint32(gd)
eA=base.I64_extend_i32_s(b0)
eB=(R*aa+E*E+D*Z+r*be+s*az+t*eA)<<(uint(f)%64)+ex>>(uint(h)%64)
eC=eB+d
ge=eB-eC&i
*_u32(a,uint32(l0+152))=uint32(ge)
aA= -67108864
eD=ei-ej&aA+ez>>(uint(h)%64)
eE=eD+d
gf=ek-el&j+int64(uint64(eE)>>(uint(e)%64))
*_u32(a,uint32(l0+140))=uint32(gf)
gg=eD-eE&i
*_u32(a,uint32(l0+136))=uint32(gg)
eF=(D*R+ay*bg+aa*bc+r*az+s*eA)<<(uint(f)%64)+eC>>(uint(e)%64)
eG=eF+g
gh=eF-eG&j
*_u32(a,uint32(l0+156))=uint32(gh)
eH=19
eI=ep-eq&aA+eG>>(uint(h)%64)*eH
eJ=eI+d
gi=es-et&j+int64(uint64(eJ)>>(uint(e)%64))
*_u32(a,uint32(l0+124))=uint32(gi)
gj=eI-eJ&i
*_u32(a,uint32(aM))=uint32(gj)
fc= *_i32(a,uint32(bD))
b2=44
fd= *_i32(a,uint32(l1+b2))
fe= *_i32(a,uint32(l1+bP))
b3=48
ff= *_i32(a,uint32(l1+b3))
fg= *_i32(a,uint32(l1+bR))
b4=52
fh= *_i32(a,uint32(l1+b4))
fi= *_i32(a,uint32(l1+bN))
b5=56
fj= *_i32(a,uint32(l1+b5))
fk= *_i32(a,uint32(l1+bT))
b6=60
fl= *_i32(a,uint32(l1+b6))
fm= *_i32(a,uint32(l1+b1))
b7= -64
fn= *_i32(a,uint32(l1-b7))
fo= *_i32(a,uint32(l1+bM))
b8=68
fp= *_i32(a,uint32(l1+b8))
fq= *_i32(a,uint32(l1+bW))
b9=72
fr= *_i32(a,uint32(l1+b9))
fs= *_i32(a,uint32(l1+bX))
ft= *_i32(a,uint32(l1))
ca=76
aQ=l0+ca
fu= *_i32(a,uint32(l1+ca))
fv= *_i32(a,uint32(l1+bZ))
*_i32(a,uint32(aQ))=fu+fv
aR=l0+b9
*_i32(a,uint32(aR))=fr+fs
aS=l0+b8
*_i32(a,uint32(aS))=fp+fq
cb=l0-b7
*_i32(a,uint32(cb))=fn+fo
aT=l0+b6
*_i32(a,uint32(aT))=fl+fm
aU=l0+b5
*_i32(a,uint32(aU))=fj+fk
aV=l0+b4
*_i32(a,uint32(aV))=fh+fi
aW=l0+b3
*_i32(a,uint32(aW))=ff+fg
aX=l0+b2
*_i32(a,uint32(aX))=fd+fe
cc=l0+40
aY=fc+ft
*_i32(a,uint32(cc))=aY
cd= *_i32(a,uint32(aV))
F=base.I64_extend_i32_s(cd<<(uint(c)%32))
bh=base.I64_extend_i32_s(cd)
ce= *_i32(a,uint32(aU))
G=base.I64_extend_i32_s(ce)
cf= *_i32(a,uint32(aW))
ab=base.I64_extend_i32_s(cf<<(uint(c)%32))
aZ= *_i32(a,uint32(aT))
ac=base.I64_extend_i32_s(aZ<<(uint(c)%32))
cg= *_i32(a,uint32(aX))
u=base.I64_extend_i32_s(cg<<(uint(c)%32))
a0= *_i32(a,uint32(l0+64))
S=base.I64_extend_i32_s(a0)
v=base.I64_extend_i32_s(aY<<(uint(c)%32))
ch= *_i32(a,uint32(aR))
T=base.I64_extend_i32_s(ch*at)
aB=base.I64_extend_i32_s(ch)
ci= *_i32(a,uint32(aQ))
w=base.I64_extend_i32_s(ci*U)
a1= *_i32(a,uint32(aS))
bi=base.I64_extend_i32_s(a1<<(uint(c)%32))
aC=base.I64_extend_i32_s(aZ)
ar=base.I64_extend_i32_s(cf)
as=base.I64_extend_i32_s(a1*U)
bj=base.I64_extend_i32_s(a1)
eK=u*F+ar*ar+v*G+as*bj+T*base.I64_extend_i32_s(a0<<(uint(c)%32))+w*ac
eL=eK+d
eM=u*G+ab*bh+aC*v+T*bi+w*S+eL>>(uint(e)%64)
eN=eM+g
eO=F*bh+G*ab+ac*u+S*v+T*aB+w*bi+eN>>(uint(h)%64)
eP=eO+d
gk=eO-eP&i
*_u32(a,uint32(b+bM))=uint32(gk)
eQ=base.I64_extend_i32_s(cg)
bk=base.I64_extend_i32_s(a0*at)
bl=base.I64_extend_i32_s(ce<<(uint(c)%32))
eR=base.I64_extend_i32_s(aY)
eS=base.I64_extend_i32_s(aZ*U)*aC+eR*eR+bk*bl+F*as+T*ab+u*w
eT=eS+d
eU=ac*bk+v*eQ+G*as+T*F+w*ar+eT>>(uint(e)%64)
eV=eU+g
eW=v*ar+u*eQ+bk*S+ac*as+T*bl+w*F+eV>>(uint(h)%64)
eX=eW+d
gl=eW-eX&i
*_u32(a,uint32(b+bR))=uint32(gl)
eY=ab*aC+G*F+u*S+v*bj+w*aB+eP>>(uint(e)%64)
eZ=eY+g
gm=eY-eZ&j
*_u32(a,uint32(b+bW))=uint32(gm)
e0=v*bh+u*ar+S*as+T*ac+w*G+eX>>(uint(e)%64)
e1=e0+g
gn=e0-e1&j
*_u32(a,uint32(b+bN))=uint32(gn)
e2=base.I64_extend_i32_s(ci)
e3=S*ab+G*G+F*ac+u*bi+v*aB+w*e2+eZ>>(uint(h)%64)
e4=e3+d
gp=e3-e4&i
*_u32(a,uint32(b+bX))=uint32(gp)
e5=eK-eL&aA+e1>>(uint(h)%64)
e6=e5+d
gq=eM-eN&j+int64(uint64(e6)>>(uint(e)%64))
*_u32(a,uint32(b+b1))=uint32(gq)
gr=e5-e6&i
*_u32(a,uint32(b+bT))=uint32(gr)
e7=F*S+aC*bl+ab*bj+u*aB+v*e2+e4>>(uint(e)%64)
e8=e7+g
gs=e7-e8&j
*_u32(a,uint32(b+bZ))=uint32(gs)
e9=eS-eT&aA+e8>>(uint(h)%64)*eH
fa=e9+d
gt=eU-eV&j+int64(uint64(fa)>>(uint(e)%64))
*_u32(a,uint32(b+bP))=uint32(gt)
gu=e9-fa&i
*_u32(a,uint32(b))=uint32(gu)
cj= *_i32(a,uint32(aH))
ck=l0+4
cl= *_i32(a,uint32(ck))
cm=l0+84
cn= *_i32(a,uint32(cm))
co=l0+8
cp= *_i32(a,uint32(co))
cq=l0+88
cr= *_i32(a,uint32(cq))
cs=l0+12
ct= *_i32(a,uint32(cs))
cu=l0+92
cv= *_i32(a,uint32(cu))
cw=l0+16
cx= *_i32(a,uint32(cw))
cy=l0+96
cz= *_i32(a,uint32(cy))
cA=l0+20
cB= *_i32(a,uint32(cA))
cC=l0+100
cD= *_i32(a,uint32(cC))
cE=l0+24
cF= *_i32(a,uint32(cE))
cG=l0+104
cH= *_i32(a,uint32(cG))
cI=l0+28
cJ= *_i32(a,uint32(cI))
cK=l0+108
cL= *_i32(a,uint32(cK))
cM=l0+32
cN= *_i32(a,uint32(cM))
cO=l0+112
cP= *_i32(a,uint32(cO))
cQ= *_i32(a,uint32(l0))
cR=l0+116
cS= *_i32(a,uint32(cR))
cT=l0+36
cU= *_i32(a,uint32(cT))
cV=cS-cU
*_i32(a,uint32(cR))=cV
cW=cP-cN
*_i32(a,uint32(cO))=cW
cX=cL-cJ
*_i32(a,uint32(cK))=cX
cY=cH-cF
*_i32(a,uint32(cG))=cY
cZ=cD-cB
*_i32(a,uint32(cC))=cZ
c0=cz-cx
*_i32(a,uint32(cy))=c0
c1=cv-ct
*_i32(a,uint32(cu))=c1
c2=cr-cp
*_i32(a,uint32(cq))=c2
c3=cn-cl
*_i32(a,uint32(cm))=c3
c4=cj-cQ
*_i32(a,uint32(aH))=c4
c5=cS+cU
*_i32(a,uint32(aQ))=c5
c6=cN+cP
*_i32(a,uint32(aR))=c6
c7=cJ+cL
*_i32(a,uint32(aS))=c7
c8=cF+cH
*_i32(a,uint32(cb))=c8
c9=cB+cD
*_i32(a,uint32(aT))=c9
da=cx+cz
*_i32(a,uint32(aU))=da
db=ct+cv
*_i32(a,uint32(aV))=db
dc=cp+cr
*_i32(a,uint32(aW))=dc
dd=cl+cn
*_i32(a,uint32(aX))=dd
de=cj+cQ
*_i32(a,uint32(cc))=de
fw= *_i32(a,uint32(b)+32)
*_i32(a,uint32(cM))=fw-c6
fx= *_i32(a,uint32(b)+28)
*_i32(a,uint32(cI))=fx-c7
fy= *_i32(a,uint32(b)+24)
*_i32(a,uint32(cE))=fy-c8
fz= *_i32(a,uint32(b)+20)
*_i32(a,uint32(cA))=fz-c9
fA= *_i32(a,uint32(b)+16)
*_i32(a,uint32(cw))=fA-da
fB= *_i32(a,uint32(b)+12)
*_i32(a,uint32(cs))=fB-db
fC= *_i32(a,uint32(b)+8)
*_i32(a,uint32(co))=fC-dc
fD= *_i32(a,uint32(b)+4)
*_i32(a,uint32(ck))=fD-dd
fE= *_i32(a,uint32(b))
*_i32(a,uint32(l0))=fE-de
fF= *_i32(a,uint32(b)+36)
*_i32(a,uint32(cT))=fF-c5
fG= *_i32(a,uint32(aM))
df=l0+124
fH= *_i32(a,uint32(df))
dg=l0+128
fI= *_i32(a,uint32(dg))
dh=l0+132
fJ= *_i32(a,uint32(dh))
di=l0+136
fK= *_i32(a,uint32(di))
dj=l0+140
fL= *_i32(a,uint32(dj))
dk=l0+144
fM= *_i32(a,uint32(dk))
dl=l0+148
fN= *_i32(a,uint32(dl))
dm=l0+152
fO= *_i32(a,uint32(dm))
dn=l0+156
fP= *_i32(a,uint32(dn))
*_i32(a,uint32(dn))=fP-cV
*_i32(a,uint32(dm))=fO-cW
*_i32(a,uint32(dl))=fN-cX
*_i32(a,uint32(dk))=fM-cY
*_i32(a,uint32(dj))=fL-cZ
*_i32(a,uint32(di))=fK-c0
*_i32(a,uint32(dh))=fJ-c1
*_i32(a,uint32(dg))=fI-c2
*_i32(a,uint32(df))=fH-c3
*_i32(a,uint32(aM))=fG-c4
m.G0=b+48
return
}
func Fn37062(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var a5,fl,fm,fn,t,fo,fp,fq,fr,cO,fs,cP,ft,fu,fv,fw int32
var cQ,a6,a7,fx,cR,cS,fy,a8,d,fz,E,fA,cT,cU,cV,cW int32
var cX,cY,a9,fB,w,cZ,u,c0,c1,c2,c3,fC,fD,fE,c4,c5 int32
var fF,fG,b,x,fH,e,ad,ba,ae,c6,af,c7,c8,bb,bc,c9 int32
var bd,da,be,fI,bf,F,bg,fJ,fK,f,ag,bh,ah,db,ai,dc int32
var dd,bi,bj,de,bk,df,bl,fL,bm,G,bn,fM,fN,g,aj,bo int32
var ak,dg,al,dh,di,bp,bq,dj,br,dk,bs,fO,bt,H,bu,fP int32
var fQ,h,am,bv,an,dl,ao,dm,dn,bw,bx,do,by,dp,bz,fR int32
var bA,I,bB,fS,fT,i,ap,bC,aq,dq,ar,dr,ds,bD,bE,dt int32
var bF,du,bG,fU,bH,J,bI,fV,j,as,bJ,at,dv,au,dw,dx int32
var bK,bL,dy,bM,dz,bN,fW,bO,K,bP,fX,fY,k,av,bQ,aw int32
var dA,ax,dB,dC,bR,bS,dD,bT,dE,bU,fZ,bV,L,bW,f0,N int32
var l,ay,az,dF,aA,dG,dH,bX,bY,dI,bZ,dJ,b0,f1,b1,O int32
var b2,f2,f3,f4,f5,f6,f7,n,aB,b3,aC,dK,aD,dL,dM,b4 int32
var b5,dN,b6,dO,b7,f8,b8,P,b9,f9,Q,o,aE,aF,dP,aG int32
var dQ,dR,ca,cb,dS,cc,dT,cd,ga,ce,R,cf,gb,gc,p,aH int32
var cg,aI,dU,aJ,dV,dW,ch,ci,dX,cj,dY,ck,gd,cl,S,cm int32
var ge,T,q,aK,aL,dZ,aM,d0,d1,cn,co,d2,cp,d3,cq,gf int32
var cr,U,cs,gg,gh,gi,gj,gk,gl,r,aN,ct,aO,d4,aP,d5 int32
var d6,cu,cv,d7,cw,d8,cx,gm,cy,V,cz,gn,W,s,aQ,aR int32
var d9,aS,ea,eb,cA,cB,ec,cC,ed,cD,gp,cE,X,cF,gq,gr int32
var gs,ee,gt,gu,gv,A,gw,aT,cG,gx,gy,gz,aU,aV,ef,aW int32
var eg,eh,ei,ej,gA,gB,gC,aX,aY,aZ,ek,el,gD,gE,gF,gG int32
var gH,B,gI,c,em,v,gJ,gK,C,en,D,eo,cH,ep,eq,cI int32
var er,es,et,eu,cJ,ev,gL,ew,ex,cK,ey,gM,ez,eA,Y,eB int32
var gN,a0,z,gO,y,cL,eC,eD,eE,eF,eG,cM,a1,eH,Z,a2 int32
var eI,eJ,eK,eL,eM,eN,eO,eP,cN,gP,gQ,gR,gS,eQ,gT,gU int32
var gV,gW,gX,gY,a3,aa,gZ,g0,ab,a4,eR,g1,ac int32
var g2,eS,g3,eT,g4,g5,eU,g6,eV,g7,g8,eW,g9,eX,ha,hb int64
var eY,hc,eZ,hd,he,e0,hf,e1,hg,hh,e2,hi,e3,hj,hk,e4 int64
var hl,e5,hm,hn,e6,ho,e7,hp,hq,e8,hr,e9,hs,ht,fa,hu int64
var fb,hv,hw,fc,hx,fd,hy,hz,fe,hA,ff,hB,hC,fg,hD,fh int64
var hE,hF,fi,hG,fj,hH,hI,hJ,hK,hL,hM,hN,hO,hP,fk,hQ int64
var hR,hS,hT,hU,hV,hW,hX,hY,hZ,h0,h1,h2,h3,h4 int64
_,_=fC,gr
a5=0
fl=m.G0
fm=m.G4
if fl-fm<65536{goto R
}
fn=m.G0
t=fn-48
m.G0=t
if l0==0{goto S
}
fo= *_i32(a,uint32(l0))
if fo==0{goto T
}
fp= *_i32(a,uint32(l0)+4)
if uint32(fp)<4{goto U
}
fq= *_i32(a,uint32(l0)+8)
if fq!=0{goto w
}
fr= *_i32(a,uint32(l0)+12)
if fr==0{goto w
}
d= -18
a:if d!=0{ac=d
goto d
}
if 2<uint32(l1){ac= -26
goto d
}
*_i32(a,uint32(t)+4)=0
*_i32(a,uint32(t)+36)=l1
fz= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(t)+8)=fz
E= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(t)+28)=E
fA= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(t)+12)=fA
cT= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(t)+32)=cT
cU= *_i32(a,uint32(l0)+44)
cV=E<<3
if uint32(cV)<uint32(cU){goto V
}
cW=cV
W:cX=2
cY=E<<(uint(cX)%32)
a9=base.I32_div_u_s(cW,cY)
*_i32(a,uint32(t)+20)=a9
*_i32(a,uint32(t)+24)=a9<<(uint(cX)%32)
*_i32(a,uint32(t)+16)=a9*cY
if uint32(E)<uint32(cT){goto X
}
Y:fB=m.G0
w=fB-80
m.G0=w
cZ= -25
u=t+4
if u==0{B=cZ
goto c
}
if l0==0{B=cZ
goto c
}
*_i32(a,uint32(u)+40)=l0
c0= -22
c1= *_i32(a,uint32(u)+12)
if 4194303<uint32(c1){B=c0
goto c
}
c2=c1<<10
c3= *_i32(a,uint32(l0)+60)
if c3!=0{goto Z
}
c4=Fn38022(m,c2)
a=m.M
*_i32(a,uint32(u))=c4
c5=c4
aa:if c5==0{B=c0
goto c
}
fF= *_i32(a,uint32(u)+32)
fG=m.G0
b=fG-256
m.G0=b
if w==0{goto x
}
if l0==0{goto x
}
x=b+16
if x!=0{goto ab
}
ac:fH= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(b)+12)=fH
e=b+16
ad=b+12
ba=4
if e==0{goto k
}
if ad==0{goto k
}
g2= *_i64(a,uint32(e)+80)
if g2!=0{goto k
}
ae= *_i32(a,uint32(e)+224)
if uint32(ae+ba)<129{bf=ad
F=ba
bg=ae
goto y
}
c6=b+112
af=128-ae
if af!=0{goto ad
}
ae:eS= *_i64(a,uint32(e)+64)
*_i64(a,uint32(e)+64)=eS+128
g3= *_i64(a,uint32(e)+72)
*_i64(a,uint32(e)+72)=g3+base.I64_extend_i32_u(base.B2i32(18446744073709551487<uint64(eS)))
Fn37071(m,e,c6)
a=m.M
c7=0
*_i32(a,uint32(e)+224)=c7
c8=ad+af
bb=ba-af
if uint32(bb)<129{bf=c8
F=bb
bg=c7
goto y
}
bc=c8
c9=bb
af:eT= *_i64(a,uint32(e)+64)
*_i64(a,uint32(e)+64)=eT+128
g4= *_i64(a,uint32(e)+72)
*_i64(a,uint32(e)+72)=g4+base.I64_extend_i32_u(base.B2i32(18446744073709551487<uint64(eT)))
Fn37071(m,e,bc)
a=m.M
bd=128
da=bc+bd
be=c9-bd
if uint32(bd)<uint32(be){bc=da
c9=be
goto af
}
fI= *_i32(a,uint32(e)+224)
bf=da
F=be
bg=fI
y:if F!=0{goto ag
}
ah:fJ= *_i32(a,uint32(e)+224)
*_i32(a,uint32(e)+224)=fJ+F
k:fK= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+12)=fK
f=b+16
ag=b+12
bh=4
if f==0{goto l
}
if ag==0{goto l
}
g5= *_i64(a,uint32(f)+80)
if g5!=0{goto l
}
ah= *_i32(a,uint32(f)+224)
if uint32(ah+bh)<129{bm=ag
G=bh
bn=ah
goto z
}
db=b+112
ai=128-ah
if ai!=0{goto ai
}
aj:eU= *_i64(a,uint32(f)+64)
*_i64(a,uint32(f)+64)=eU+128
g6= *_i64(a,uint32(f)+72)
*_i64(a,uint32(f)+72)=g6+base.I64_extend_i32_u(base.B2i32(18446744073709551487<uint64(eU)))
Fn37071(m,f,db)
a=m.M
dc=0
*_i32(a,uint32(f)+224)=dc
dd=ag+ai
bi=bh-ai
if uint32(bi)<129{bm=dd
G=bi
bn=dc
goto z
}
bj=dd
de=bi
ak:eV= *_i64(a,uint32(f)+64)
*_i64(a,uint32(f)+64)=eV+128
g7= *_i64(a,uint32(f)+72)
*_i64(a,uint32(f)+72)=g7+base.I64_extend_i32_u(base.B2i32(18446744073709551487<uint64(eV)))
Fn37071(m,f,bj)
a=m.M
bk=128
df=bj+bk
bl=de-bk
if uint32(bk)<uint32(bl){bj=df
de=bl
goto ak
}
fL= *_i32(a,uint32(f)+224)
bm=df
G=bl
bn=fL
z:if G!=0{goto al
}
am:fM= *_i32(a,uint32(f)+224)
*_i32(a,uint32(f)+224)=fM+G
l:fN= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(b)+12)=fN
g=b+16
aj=b+12
bo=4
if g==0{goto m
}
if aj==0{goto m
}
g8= *_i64(a,uint32(g)+80)
if g8!=0{goto m
}
ak= *_i32(a,uint32(g)+224)
if uint32(ak+bo)<129{bt=aj
H=bo
bu=ak
goto A
}
dg=b+112
al=128-ak
if al!=0{goto an
}
ao:eW= *_i64(a,uint32(g)+64)
*_i64(a,uint32(g)+64)=eW+128
g9= *_i64(a,uint32(g)+72)
*_i64(a,uint32(g)+72)=g9+base.I64_extend_i32_u(base.B2i32(18446744073709551487<uint64(eW)))
Fn37071(m,g,dg)
a=m.M
dh=0
*_i32(a,uint32(g)+224)=dh
di=aj+al
bp=bo-al
if uint32(bp)<129{bt=di
H=bp
bu=dh
goto A
}
bq=di
dj=bp
ap:eX= *_i64(a,uint32(g)+64)
*_i64(a,uint32(g)+64)=eX+128
ha= *_i64(a,uint32(g)+72)
*_i64(a,uint32(g)+72)=ha+base.I64_extend_i32_u(base.B2i32(18446744073709551487<uint64(eX)))
Fn37071(m,g,bq)
a=m.M
br=128
dk=bq+br
bs=dj-br
if uint32(br)<uint32(bs){bq=dk
dj=bs
goto ap
}
fO= *_i32(a,uint32(g)+224)
bt=dk
H=bs
bu=fO
A:if H!=0{goto aq
}
ar:fP= *_i32(a,uint32(g)+224)
*_i32(a,uint32(g)+224)=fP+H
m:fQ= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(b)+12)=fQ
h=b+16
am=b+12
bv=4
if h==0{goto n
}
if am==0{goto n
}
hb= *_i64(a,uint32(h)+80)
if hb!=0{goto n
}
an= *_i32(a,uint32(h)+224)
if uint32(an+bv)<129{bA=am
I=bv
bB=an
goto B
}
dl=b+112
ao=128-an
if ao!=0{goto as
}
at:eY= *_i64(a,uint32(h)+64)
*_i64(a,uint32(h)+64)=eY+128
hc= *_i64(a,uint32(h)+72)
*_i64(a,uint32(h)+72)=hc+base.I64_extend_i32_u(base.B2i32(18446744073709551487<uint64(eY)))
Fn37071(m,h,dl)
a=m.M
dm=0
*_i32(a,uint32(h)+224)=dm
dn=am+ao
bw=bv-ao
if uint32(bw)<129{bA=dn
I=bw
bB=dm
goto B
}
bx=dn
do=bw
au:eZ= *_i64(a,uint32(h)+64)
*_i64(a,uint32(h)+64)=eZ+128
hd= *_i64(a,uint32(h)+72)
*_i64(a,uint32(h)+72)=hd+base.I64_extend_i32_u(base.B2i32(18446744073709551487<uint64(eZ)))
Fn37071(m,h,bx)
a=m.M
by=128
dp=bx+by
bz=do-by
if uint32(by)<uint32(bz){bx=dp
do=bz
goto au
}
fR= *_i32(a,uint32(h)+224)
bA=dp
I=bz
bB=fR
B:if I!=0{goto av
}
aw:fS= *_i32(a,uint32(h)+224)
*_i32(a,uint32(h)+224)=fS+I
n:fT= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(b)+12)=fT
i=b+16
ap=b+12
bC=4
if i==0{goto o
}
if ap==0{goto o
}
he= *_i64(a,uint32(i)+80)
if he!=0{goto o
}
aq= *_i32(a,uint32(i)+224)
if uint32(aq+bC)<129{bH=ap
J=bC
bI=aq
goto C
}
dq=b+112
ar=128-aq
if ar!=0{goto ax
}
ay:e0= *_i64(a,uint32(i)+64)
*_i64(a,uint32(i)+64)=e0+128
hf= *_i64(a,uint32(i)+72)
*_i64(a,uint32(i)+72)=hf+base.I64_extend_i32_u(base.B2i32(18446744073709551487<uint64(e0)))
Fn37071(m,i,dq)
a=m.M
dr=0
*_i32(a,uint32(i)+224)=dr
ds=ap+ar
bD=bC-ar
if uint32(bD)<129{bH=ds
J=bD
bI=dr
goto C
}
bE=ds
dt=bD
az:e1= *_i64(a,uint32(i)+64)
*_i64(a,uint32(i)+64)=e1+128
hg= *_i64(a,uint32(i)+72)
*_i64(a,uint32(i)+72)=hg+base.I64_extend_i32_u(base.B2i32(18446744073709551487<uint64(e1)))
Fn37071(m,i,bE)
a=m.M
bF=128
du=bE+bF
bG=dt-bF
if uint32(bF)<uint32(bG){bE=du
dt=bG
goto az
}
fU= *_i32(a,uint32(i)+224)
bH=du
J=bG
bI=fU
C:if J!=0{goto aA
}
aB:fV= *_i32(a,uint32(i)+224)
*_i32(a,uint32(i)+224)=fV+J
o: *_i32(a,uint32(b)+12)=fF
j=b+16
as=b+12
bJ=4
if j==0{goto p
}
if as==0{goto p
}
hh= *_i64(a,uint32(j)+80)
if hh!=0{goto p
}
at= *_i32(a,uint32(j)+224)
if uint32(at+bJ)<129{bO=as
K=bJ
bP=at
goto D
}
dv=b+112
au=128-at
if au!=0{goto aC
}
aD:e2= *_i64(a,uint32(j)+64)
*_i64(a,uint32(j)+64)=e2+128
hi= *_i64(a,uint32(j)+72)
*_i64(a,uint32(j)+72)=hi+base.I64_extend_i32_u(base.B2i32(18446744073709551487<uint64(e2)))
Fn37071(m,j,dv)
a=m.M
dw=0
*_i32(a,uint32(j)+224)=dw
dx=as+au
bK=bJ-au
if uint32(bK)<129{bO=dx
K=bK
bP=dw
goto D
}
bL=dx
dy=bK
aE:e3= *_i64(a,uint32(j)+64)
*_i64(a,uint32(j)+64)=e3+128
hj= *_i64(a,uint32(j)+72)
*_i64(a,uint32(j)+72)=hj+base.I64_extend_i32_u(base.B2i32(18446744073709551487<uint64(e3)))
Fn37071(m,j,bL)
a=m.M
bM=128
dz=bL+bM
bN=dy-bM
if uint32(bM)<uint32(bN){bL=dz
dy=bN
goto aE
}
fW= *_i32(a,uint32(j)+224)
bO=dz
K=bN
bP=fW
D:if K!=0{goto aF
}
aG:fX= *_i32(a,uint32(j)+224)
*_i32(a,uint32(j)+224)=fX+K
p:fY= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(b)+12)=fY
k=b+16
av=b+12
bQ=4
if k==0{goto q
}
if av==0{goto q
}
hk= *_i64(a,uint32(k)+80)
if hk!=0{goto q
}
aw= *_i32(a,uint32(k)+224)
if uint32(aw+bQ)<129{bV=av
L=bQ
bW=aw
goto E
}
dA=b+112
ax=128-aw
if ax!=0{goto aH
}
aI:e4= *_i64(a,uint32(k)+64)
*_i64(a,uint32(k)+64)=e4+128
hl= *_i64(a,uint32(k)+72)
*_i64(a,uint32(k)+72)=hl+base.I64_extend_i32_u(base.B2i32(18446744073709551487<uint64(e4)))
Fn37071(m,k,dA)
a=m.M
dB=0
*_i32(a,uint32(k)+224)=dB
dC=av+ax
bR=bQ-ax
if uint32(bR)<129{bV=dC
L=bR
bW=dB
goto E
}
bS=dC
dD=bR
aJ:e5= *_i64(a,uint32(k)+64)
*_i64(a,uint32(k)+64)=e5+128
hm= *_i64(a,uint32(k)+72)
*_i64(a,uint32(k)+72)=hm+base.I64_extend_i32_u(base.B2i32(18446744073709551487<uint64(e5)))
Fn37071(m,k,bS)
a=m.M
bT=128
dE=bS+bT
bU=dD-bT
if uint32(bT)<uint32(bU){bS=dE
dD=bU
goto aJ
}
fZ= *_i32(a,uint32(k)+224)
bV=dE
L=bU
bW=fZ
E:if L!=0{goto aK
}
aL:f0= *_i32(a,uint32(k)+224)
*_i32(a,uint32(k)+224)=f0+L
q:N= *_i32(a,uint32(l0)+8)
if N==0{goto F
}
l=b+16
ay= *_i32(a,uint32(l0)+12)
if ay==0{goto e
}
if l==0{goto e
}
if N==0{goto e
}
hn= *_i64(a,uint32(l)+80)
if hn!=0{goto e
}
az= *_i32(a,uint32(l)+224)
if uint32(az+ay)<129{b1=N
O=ay
b2=az
goto G
}
dF=b+112
aA=128-az
if aA!=0{goto aM
}
aN:e6= *_i64(a,uint32(l)+64)
*_i64(a,uint32(l)+64)=e6+128
ho= *_i64(a,uint32(l)+72)
*_i64(a,uint32(l)+72)=ho+base.I64_extend_i32_u(base.B2i32(18446744073709551487<uint64(e6)))
Fn37071(m,l,dF)
a=m.M
dG=0
*_i32(a,uint32(l)+224)=dG
dH=N+aA
bX=ay-aA
if uint32(bX)<129{b1=dH
O=bX
b2=dG
goto G
}
bY=dH
dI=bX
aO:e7= *_i64(a,uint32(l)+64)
*_i64(a,uint32(l)+64)=e7+128
hp= *_i64(a,uint32(l)+72)
*_i64(a,uint32(l)+72)=hp+base.I64_extend_i32_u(base.B2i32(18446744073709551487<uint64(e7)))
Fn37071(m,l,bY)
a=m.M
bZ=128
dJ=bY+bZ
b0=dI-bZ
if uint32(bZ)<uint32(b0){bY=dJ
dI=b0
goto aO
}
f1= *_i32(a,uint32(l)+224)
b1=dJ
O=b0
b2=f1
G:if O!=0{goto aP
}
aQ:f2= *_i32(a,uint32(l)+224)
*_i32(a,uint32(l)+224)=f2+O
e:f3=int32(*_u8(a,uint32(l0)+68))
if f3&1==0{goto F
}
f4= *_i32(a,uint32(l0)+8)
f5= *_i32(a,uint32(l0)+12)
Fn37067(m,f4,f5)
a=m.M
f6=m.ExcPending
if f6!=0{goto b
}
*_i32(a,uint32(l0)+12)=0
F:f7= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(b)+12)=f7
n=b+16
aB=b+12
b3=4
if n==0{goto r
}
if aB==0{goto r
}
hq= *_i64(a,uint32(n)+80)
if hq!=0{goto r
}
aC= *_i32(a,uint32(n)+224)
if uint32(aC+b3)<129{b8=aB
P=b3
b9=aC
goto H
}
dK=b+112
aD=128-aC
if aD!=0{goto aR
}
aS:e8= *_i64(a,uint32(n)+64)
*_i64(a,uint32(n)+64)=e8+128
hr= *_i64(a,uint32(n)+72)
*_i64(a,uint32(n)+72)=hr+base.I64_extend_i32_u(base.B2i32(18446744073709551487<uint64(e8)))
Fn37071(m,n,dK)
a=m.M
dL=0
*_i32(a,uint32(n)+224)=dL
dM=aB+aD
b4=b3-aD
if uint32(b4)<129{b8=dM
P=b4
b9=dL
goto H
}
b5=dM
dN=b4
aT:e9= *_i64(a,uint32(n)+64)
*_i64(a,uint32(n)+64)=e9+128
hs= *_i64(a,uint32(n)+72)
*_i64(a,uint32(n)+72)=hs+base.I64_extend_i32_u(base.B2i32(18446744073709551487<uint64(e9)))
Fn37071(m,n,b5)
a=m.M
b6=128
dO=b5+b6
b7=dN-b6
if uint32(b6)<uint32(b7){b5=dO
dN=b7
goto aT
}
f8= *_i32(a,uint32(n)+224)
b8=dO
P=b7
b9=f8
H:if P!=0{goto aU
}
aV:f9= *_i32(a,uint32(n)+224)
*_i32(a,uint32(n)+224)=f9+P
r:Q= *_i32(a,uint32(l0)+16)
if Q!=0{goto aW
}
aX:gc= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+12)=gc
p=b+16
aH=b+12
cg=4
if p==0{goto s
}
if aH==0{goto s
}
hw= *_i64(a,uint32(p)+80)
if hw!=0{goto s
}
aI= *_i32(a,uint32(p)+224)
if uint32(aI+cg)<129{cl=aH
S=cg
cm=aI
goto I
}
dU=b+112
aJ=128-aI
if aJ!=0{goto aY
}
aZ:fc= *_i64(a,uint32(p)+64)
*_i64(a,uint32(p)+64)=fc+128
hx= *_i64(a,uint32(p)+72)
*_i64(a,uint32(p)+72)=hx+base.I64_extend_i32_u(base.B2i32(18446744073709551487<uint64(fc)))
Fn37071(m,p,dU)
a=m.M
dV=0
*_i32(a,uint32(p)+224)=dV
dW=aH+aJ
ch=cg-aJ
if uint32(ch)<129{cl=dW
S=ch
cm=dV
goto I
}
ci=dW
dX=ch
a0:fd= *_i64(a,uint32(p)+64)
*_i64(a,uint32(p)+64)=fd+128
hy= *_i64(a,uint32(p)+72)
*_i64(a,uint32(p)+72)=hy+base.I64_extend_i32_u(base.B2i32(18446744073709551487<uint64(fd)))
Fn37071(m,p,ci)
a=m.M
cj=128
dY=ci+cj
ck=dX-cj
if uint32(cj)<uint32(ck){ci=dY
dX=ck
goto a0
}
gd= *_i32(a,uint32(p)+224)
cl=dY
S=ck
cm=gd
I:if S!=0{goto a1
}
a2:ge= *_i32(a,uint32(p)+224)
*_i32(a,uint32(p)+224)=ge+S
s:T= *_i32(a,uint32(l0)+24)
if T==0{goto J
}
q=b+16
aK= *_i32(a,uint32(l0)+28)
if aK==0{goto f
}
if q==0{goto f
}
if T==0{goto f
}
hz= *_i64(a,uint32(q)+80)
if hz!=0{goto f
}
aL= *_i32(a,uint32(q)+224)
if uint32(aL+aK)<129{cr=T
U=aK
cs=aL
goto K
}
dZ=b+112
aM=128-aL
if aM!=0{goto a3
}
a4:fe= *_i64(a,uint32(q)+64)
*_i64(a,uint32(q)+64)=fe+128
hA= *_i64(a,uint32(q)+72)
*_i64(a,uint32(q)+72)=hA+base.I64_extend_i32_u(base.B2i32(18446744073709551487<uint64(fe)))
Fn37071(m,q,dZ)
a=m.M
d0=0
*_i32(a,uint32(q)+224)=d0
d1=T+aM
cn=aK-aM
if uint32(cn)<129{cr=d1
U=cn
cs=d0
goto K
}
co=d1
d2=cn
a5:ff= *_i64(a,uint32(q)+64)
*_i64(a,uint32(q)+64)=ff+128
hB= *_i64(a,uint32(q)+72)
*_i64(a,uint32(q)+72)=hB+base.I64_extend_i32_u(base.B2i32(18446744073709551487<uint64(ff)))
Fn37071(m,q,co)
a=m.M
cp=128
d3=co+cp
cq=d2-cp
if uint32(cp)<uint32(cq){co=d3
d2=cq
goto a5
}
gf= *_i32(a,uint32(q)+224)
cr=d3
U=cq
cs=gf
K:if U!=0{goto a6
}
a7:gg= *_i32(a,uint32(q)+224)
*_i32(a,uint32(q)+224)=gg+U
f:gh=int32(*_u8(a,uint32(l0)+68))
if gh&2==0{goto J
}
gi= *_i32(a,uint32(l0)+24)
gj= *_i32(a,uint32(l0)+28)
Fn37067(m,gi,gj)
a=m.M
gk=m.ExcPending
if gk!=0{goto b
}
*_i32(a,uint32(l0)+28)=0
J:gl= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(b)+12)=gl
r=b+16
aN=b+12
ct=4
if r==0{goto t
}
if aN==0{goto t
}
hC= *_i64(a,uint32(r)+80)
if hC!=0{goto t
}
aO= *_i32(a,uint32(r)+224)
if uint32(aO+ct)<129{cy=aN
V=ct
cz=aO
goto L
}
d4=b+112
aP=128-aO
if aP!=0{goto a8
}
a9:fg= *_i64(a,uint32(r)+64)
*_i64(a,uint32(r)+64)=fg+128
hD= *_i64(a,uint32(r)+72)
*_i64(a,uint32(r)+72)=hD+base.I64_extend_i32_u(base.B2i32(18446744073709551487<uint64(fg)))
Fn37071(m,r,d4)
a=m.M
d5=0
*_i32(a,uint32(r)+224)=d5
d6=aN+aP
cu=ct-aP
if uint32(cu)<129{cy=d6
V=cu
cz=d5
goto L
}
cv=d6
d7=cu
ba:fh= *_i64(a,uint32(r)+64)
*_i64(a,uint32(r)+64)=fh+128
hE= *_i64(a,uint32(r)+72)
*_i64(a,uint32(r)+72)=hE+base.I64_extend_i32_u(base.B2i32(18446744073709551487<uint64(fh)))
Fn37071(m,r,cv)
a=m.M
cw=128
d8=cv+cw
cx=d7-cw
if uint32(cw)<uint32(cx){cv=d8
d7=cx
goto ba
}
gm= *_i32(a,uint32(r)+224)
cy=d8
V=cx
cz=gm
L:if V!=0{goto bb
}
bc:gn= *_i32(a,uint32(r)+224)
*_i32(a,uint32(r)+224)=gn+V
t:W= *_i32(a,uint32(l0)+32)
if W!=0{goto bd
}
be:gr=Fn37072(m,b+16,w,64)
a=m.M
gs=m.ExcPending
if gs!=0{goto b
}
x:m.G0=b+256
ee=0
gt= *(*int32)(unsafe.Add(a,_consts[171]))
if gt!=0{goto bf
}
bg:gv=m.G0
A=gv-1024
m.G0=A
gw= *_i32(a,uint32(u)+24)
if gw!=0{goto bh
}
bi:gE= *(*int32)(unsafe.Add(a,_consts[171]))
if gE!=0{goto bj
}
bk:m.G0=A+1024
gG= *(*int32)(unsafe.Add(a,_consts[171]))
if gG==0{B=ee
goto c
}
Fn37067(m,w,72)
a=m.M
gH=m.ExcPending
if gH!=0{goto b
}
B=ee
c:m.G0=w+80
if B!=0{ac=B
goto d
}
gI=m.G0
c=gI-80
m.G0=c
em= -25
v=t+4
if v==0{a0=em
goto M
}
gJ= *_i32(a,uint32(v)+24)
if gJ==0{a0=em
goto M
}
gK= *_i32(a,uint32(v)+8)
if gK!=0{goto bl
}
bm:a0=0
M:m.G0=c+80
if a0!=0{ac=a0
goto d
}
z=t+4
gO=m.G0
y=gO-2048
m.G0=y
if l0==0{goto g
}
if z==0{goto g
}
cL=1024
eC= *_i32(a,uint32(z))
eD= *_i32(a,uint32(z)+20)
eE=eD<<10
base.MemoryCopy(m,y+cL,eC+eE-cL,cL)
eF= *_i32(a,uint32(z)+24)
if 2<=uint32(eF){goto bn
}
bo:cN=1024
base.MemoryCopy(m,y,y+cN,cN)
gP= *_i32(a,uint32(l0))
gQ= *_i32(a,uint32(l0)+4)
Fn37073(m,gP,gQ,y,cN)
a=m.M
gR=m.ExcPending
if gR!=0{goto b
}
gS= *(*int32)(unsafe.Add(a,_consts[171]))
if gS!=0{goto bp
}
bq:gV= *_i32(a,uint32(z)+12)
gW= *_i32(a,uint32(z))
ab=gW
a4=gV<<10
u:eR= *_i32(a,uint32(l0)+64)
if eR!=0{goto br
}
Fn38023(m,ab)
a=m.M
g:m.G0=y+2048
ac=0
d:m.G0=t+48
return ac
R:base.Wasm_trap_unreachable()
for{}
S:d= -25
goto a
T:d= -1
goto a
U:d= -2
goto a
w:cO= *_i32(a,uint32(l0)+20)
fs= *_i32(a,uint32(l0)+16)
if fs==0{goto bs
}
if uint32(cO)<8{goto bt
}
ft= *_i32(a,uint32(l0)+24)
if ft!=0{goto N
}
fu= *_i32(a,uint32(l0)+28)
if fu==0{goto N
}
d= -20
goto a
bs:if cO!=0{goto bu
}
cP= -6
bv:d=cP
goto a
bu:cP= -19
goto bv
bt:d= -6
goto a
N:fv= *_i32(a,uint32(l0)+32)
if fv!=0{goto bw
}
fw= *_i32(a,uint32(l0)+36)
if fw!=0{d= -21
goto a
}
bw:cQ= -14
a6= *_i32(a,uint32(l0)+44)
if uint32(a6)<8{a8=cQ
goto v
}
if 2097152<uint32(a6){goto bx
}
a7= *_i32(a,uint32(l0)+48)
if uint32(a6)<uint32(a7<<3){a8=cQ
goto v
}
fx= *_i32(a,uint32(l0)+40)
if fx==0{goto by
}
if a7==0{goto bz
}
if 16777215<uint32(a7){goto bA
}
cR= *_i32(a,uint32(l0)+52)
if cR==0{goto bB
}
if 16777215<uint32(cR){goto bC
}
cS= *_i32(a,uint32(l0)+64)
fy= *_i32(a,uint32(l0)+60)
if fy!=0{goto bD
}
if cS==0{goto O
}
d= -24
goto a
v:d=a8
goto a
bx:d= -15
goto a
by:d= -12
goto a
bz:d= -16
goto a
bA:d= -17
goto a
bB:d= -28
goto a
bC:d= -29
goto a
O:a8=0
goto v
bD:if cS!=0{goto O
}
d= -23
goto a
V:cW=cU
goto W
X: *_i32(a,uint32(t)+32)=E
goto Y
Z:fC=m.T0[c3].(func(*base.Module,int32,int32)int32)(m,u,c2)
a=m.M
fD=m.ExcPending
if fD==0{fE= *_i32(a,uint32(u))
c5=fE
goto aa
}
b:return 0
ab:base.MemoryFill(m,x- -64,int32(0),int32(176))
*_i32(a,uint32(x)+228)=64
*_i64(a,uint32(x)+56)=6620516959819538809
*_i64(a,uint32(x)+48)=2270897969802886507
*_i64(a,uint32(x)+40)= -7276294671716946913
*_i64(a,uint32(x)+32)=5840696475078001361
*_i64(a,uint32(x)+24)= -6534734903238641935
*_i64(a,uint32(x)+16)=4354685564936845355
*_i64(a,uint32(x)+8)= -4942790177534073029
*_i64(a,uint32(x))=7640891576939301192
goto ac
ad:base.MemoryCopy(m,ae+c6,ad,af)
goto ae
ag:base.MemoryCopy(m,e+bg+96,bf,F)
goto ah
ai:base.MemoryCopy(m,ah+db,ag,ai)
goto aj
al:base.MemoryCopy(m,f+bn+96,bm,G)
goto am
an:base.MemoryCopy(m,ak+dg,aj,al)
goto ao
aq:base.MemoryCopy(m,g+bu+96,bt,H)
goto ar
as:base.MemoryCopy(m,an+dl,am,ao)
goto at
av:base.MemoryCopy(m,h+bB+96,bA,I)
goto aw
ax:base.MemoryCopy(m,aq+dq,ap,ar)
goto ay
aA:base.MemoryCopy(m,i+bI+96,bH,J)
goto aB
aC:base.MemoryCopy(m,at+dv,as,au)
goto aD
aF:base.MemoryCopy(m,j+bP+96,bO,K)
goto aG
aH:base.MemoryCopy(m,aw+dA,av,ax)
goto aI
aK:base.MemoryCopy(m,k+bW+96,bV,L)
goto aL
aM:base.MemoryCopy(m,az+dF,N,aA)
goto aN
aP:base.MemoryCopy(m,l+b2+96,b1,O)
goto aQ
aR:base.MemoryCopy(m,aC+dK,aB,aD)
goto aS
aU:base.MemoryCopy(m,n+b9+96,b8,P)
goto aV
aW:o=b+16
aE= *_i32(a,uint32(l0)+20)
if aE==0{goto h
}
if o==0{goto h
}
if Q==0{goto h
}
ht= *_i64(a,uint32(o)+80)
if ht!=0{goto h
}
aF= *_i32(a,uint32(o)+224)
if uint32(aF+aE)<129{ce=Q
R=aE
cf=aF
goto P
}
dP=b+112
aG=128-aF
if aG!=0{goto bE
}
bF:fa= *_i64(a,uint32(o)+64)
*_i64(a,uint32(o)+64)=fa+128
hu= *_i64(a,uint32(o)+72)
*_i64(a,uint32(o)+72)=hu+base.I64_extend_i32_u(base.B2i32(18446744073709551487<uint64(fa)))
Fn37071(m,o,dP)
a=m.M
dQ=0
*_i32(a,uint32(o)+224)=dQ
dR=Q+aG
ca=aE-aG
if uint32(ca)<129{ce=dR
R=ca
cf=dQ
goto P
}
cb=dR
dS=ca
bG:fb= *_i64(a,uint32(o)+64)
*_i64(a,uint32(o)+64)=fb+128
hv= *_i64(a,uint32(o)+72)
*_i64(a,uint32(o)+72)=hv+base.I64_extend_i32_u(base.B2i32(18446744073709551487<uint64(fb)))
Fn37071(m,o,cb)
a=m.M
cc=128
dT=cb+cc
cd=dS-cc
if uint32(cc)<uint32(cd){cb=dT
dS=cd
goto bG
}
ga= *_i32(a,uint32(o)+224)
ce=dT
R=cd
cf=ga
P:if R!=0{goto bH
}
bI:gb= *_i32(a,uint32(o)+224)
*_i32(a,uint32(o)+224)=gb+R
h:goto aX
bE:base.MemoryCopy(m,aF+dP,Q,aG)
goto bF
bH:base.MemoryCopy(m,o+cf+96,ce,R)
goto bI
aY:base.MemoryCopy(m,aI+dU,aH,aJ)
goto aZ
a1:base.MemoryCopy(m,p+cm+96,cl,S)
goto a2
a3:base.MemoryCopy(m,aL+dZ,T,aM)
goto a4
a6:base.MemoryCopy(m,q+cs+96,cr,U)
goto a7
a8:base.MemoryCopy(m,aO+d4,aN,aP)
goto a9
bb:base.MemoryCopy(m,r+cz+96,cy,V)
goto bc
bd:s=b+16
aQ= *_i32(a,uint32(l0)+36)
if aQ==0{goto i
}
if s==0{goto i
}
if W==0{goto i
}
hF= *_i64(a,uint32(s)+80)
if hF!=0{goto i
}
aR= *_i32(a,uint32(s)+224)
if uint32(aR+aQ)<129{cE=W
X=aQ
cF=aR
goto Q
}
d9=b+112
aS=128-aR
if aS!=0{goto bJ
}
bK:fi= *_i64(a,uint32(s)+64)
*_i64(a,uint32(s)+64)=fi+128
hG= *_i64(a,uint32(s)+72)
*_i64(a,uint32(s)+72)=hG+base.I64_extend_i32_u(base.B2i32(18446744073709551487<uint64(fi)))
Fn37071(m,s,d9)
a=m.M
ea=0
*_i32(a,uint32(s)+224)=ea
eb=W+aS
cA=aQ-aS
if uint32(cA)<129{cE=eb
X=cA
cF=ea
goto Q
}
cB=eb
ec=cA
bL:fj= *_i64(a,uint32(s)+64)
*_i64(a,uint32(s)+64)=fj+128
hH= *_i64(a,uint32(s)+72)
*_i64(a,uint32(s)+72)=hH+base.I64_extend_i32_u(base.B2i32(18446744073709551487<uint64(fj)))
Fn37071(m,s,cB)
a=m.M
cC=128
ed=cB+cC
cD=ec-cC
if uint32(cC)<uint32(cD){cB=ed
ec=cD
goto bL
}
gp= *_i32(a,uint32(s)+224)
cE=ed
X=cD
cF=gp
Q:if X!=0{goto bM
}
bN:gq= *_i32(a,uint32(s)+224)
*_i32(a,uint32(s)+224)=gq+X
i:goto be
bJ:base.MemoryCopy(m,aR+d9,W,aS)
goto bK
bM:base.MemoryCopy(m,s+cF+96,cE,X)
goto bN
bf:Fn37067(m,w- -64,8)
a=m.M
gu=m.ExcPending
if gu!=0{goto b
}
goto bg
bh:aT=a5
cG=a5
bO: *_i32(a,uint32(w)+68)=cG
*_i32(a,uint32(w)+64)=0
Fn37073(m,A,1024,w,72)
a=m.M
gx=m.ExcPending
if gx!=0{goto b
}
gy= *_i32(a,uint32(u))
gz= *_i32(a,uint32(u)+20)
aU= -1024
bP:aV=aU+(gy+gz*aT)
ef=1024
aW=aU+A
hI= *_i64(a,uint32(aW+ef))
*_i64(a,uint32(aV+ef))=hI
eg=1032
hJ= *_i64(a,uint32(aW+eg))
*_i64(a,uint32(aV+eg))=hJ
eh=1040
hK= *_i64(a,uint32(aW+eh))
*_i64(a,uint32(aV+eh))=hK
ei=1048
hL= *_i64(a,uint32(aW+ei))
*_i64(a,uint32(aV+ei))=hL
ej=aU+32
if ej!=0{aU=ej
goto bP
}
*_i32(a,uint32(w)+64)=1
Fn37073(m,A,1024,w,72)
a=m.M
gA=m.ExcPending
if gA!=0{goto b
}
gB= *_i32(a,uint32(u))
gC= *_i32(a,uint32(u)+20)
aX= -1024
bQ:aY=aX+(gB+gC*aT)
aZ=aX+A
hM= *_i64(a,uint32(aZ+1024))
*_i64(a,uint32(aY+2048))=hM
hN= *_i64(a,uint32(aZ+1032))
*_i64(a,uint32(aY+2056))=hN
hO= *_i64(a,uint32(aZ+1040))
*_i64(a,uint32(aY+2064))=hO
hP= *_i64(a,uint32(aZ+1048))
*_i64(a,uint32(aY+2072))=hP
ek=aX+32
if ek!=0{aX=ek
goto bQ
}
el=cG+1
gD= *_i32(a,uint32(u)+24)
if uint32(el)<uint32(gD){aT=aT+1024
cG=el
goto bO
}
goto bi
bj:Fn37067(m,A,1024)
a=m.M
gF=m.ExcPending
if gF!=0{goto b
}
goto bk
bl:C=c+73
en=1
D=a5
bR:eo=0
if en==eo{Y=eo
goto j
}
cH=0
bS: *_i32(a,uint32(c)+64)=D
fk=0
*_i64(a,uint32(c)+72)=fk
*_i64(a,uint32(c)+56)=fk
*_i32(a,uint32(c)+68)=cH
hQ= *_i64(a,uint32(c)+64)
*_i64(a,uint32(c)+48)=hQ
Fn37079(m,v,c+48)
a=m.M
ep=cH+1
eq= *_i32(a,uint32(v)+24)
if uint32(ep)<uint32(eq){cH=ep
goto bS
}
if eq==0{goto bT
}
cI=0
bU:er=0
*_i32(a,uint32(C))=er
*_i32(a,uint32(C)+3)=er
*_i32(a,uint32(c)+64)=D
es=1
*_u8(a,uint32(c)+72)=uint8(es)
hR= *_i64(a,uint32(c)+72)
*_i64(a,uint32(c)+40)=hR
*_i32(a,uint32(c)+68)=cI
hS= *_i64(a,uint32(c)+64)
*_i64(a,uint32(c)+32)=hS
Fn37079(m,v,c+32)
a=m.M
et=cI+es
eu= *_i32(a,uint32(v)+24)
if uint32(et)<uint32(eu){cI=et
goto bU
}
if eu==0{goto bV
}
cJ=0
bW:ev=0
*_i32(a,uint32(C))=ev
*_i32(a,uint32(C)+3)=ev
gL=2
*_u8(a,uint32(c)+72)=uint8(gL)
*_i32(a,uint32(c)+64)=D
hT= *_i64(a,uint32(c)+72)
*_i64(a,uint32(c)+24)=hT
*_i32(a,uint32(c)+68)=cJ
hU= *_i64(a,uint32(c)+64)
*_i64(a,uint32(c)+16)=hU
Fn37079(m,v,c+16)
a=m.M
ew=cJ+1
ex= *_i32(a,uint32(v)+24)
if uint32(ew)<uint32(ex){cJ=ew
goto bW
}
if ex==0{goto bX
}
cK=0
bY:ey=0
*_i32(a,uint32(C))=ey
*_i32(a,uint32(C)+3)=ey
gM=3
*_u8(a,uint32(c)+72)=uint8(gM)
*_i32(a,uint32(c)+64)=D
hV= *_i64(a,uint32(c)+72)
*_i64(a,uint32(c)+8)=hV
*_i32(a,uint32(c)+68)=cK
hW= *_i64(a,uint32(c)+64)
*_i64(a,uint32(c))=hW
Fn37079(m,v,c)
a=m.M
ez=cK+1
eA= *_i32(a,uint32(v)+24)
if uint32(ez)<uint32(eA){cK=ez
goto bY
}
Y=eA
j:eB=D+1
gN= *_i32(a,uint32(v)+8)
if uint32(eB)<uint32(gN){en=Y
D=eB
goto bR
}
goto bm
bT:Y=0
goto j
bV:Y=0
goto j
bX:Y=0
goto j
bn:eG=1
cM=eD<<11+eC-1024
bZ:a1=0
b0:eH=1024
Z=y+eH+a1
hX= *_i64(a,uint32(Z))
a2=a1+cM
hY= *_i64(a,uint32(a2))
*_i64(a,uint32(Z))=hX^hY
eI=8
eJ=Z+eI
hZ= *_i64(a,uint32(eJ))
h0= *_i64(a,uint32(a2+eI))
*_i64(a,uint32(eJ))=hZ^h0
eK=16
eL=Z+eK
h1= *_i64(a,uint32(eL))
h2= *_i64(a,uint32(a2+eK))
*_i64(a,uint32(eL))=h1^h2
eM=24
eN=Z+eM
h3= *_i64(a,uint32(eN))
h4= *_i64(a,uint32(a2+eM))
*_i64(a,uint32(eN))=h3^h4
eO=a1+32
if eO!=eH{a1=eO
goto b0
}
eP=eG+1
if eP!=eF{eG=eP
cM=cM+eE
goto bZ
}
goto bo
b1:Fn37067(m,y,1024)
a=m.M
gX=m.ExcPending
if gX!=0{goto b
}
gY= *_i32(a,uint32(z)+12)
a3=gY<<10
aa= *_i32(a,uint32(z))
if aa==0{ab=aa
a4=a3
goto u
}
gZ= *(*int32)(unsafe.Add(a,_consts[171]))
if gZ==0{ab=aa
a4=a3
goto u
}
Fn37067(m,aa,a3)
a=m.M
g0=m.ExcPending
if g0!=0{goto b
}
ab=aa
a4=a3
goto u
bp:eQ=1024
Fn37067(m,y+eQ,eQ)
a=m.M
gT=m.ExcPending
if gT!=0{goto b
}
gU= *(*int32)(unsafe.Add(a,_consts[171]))
if gU!=0{goto b1
}
goto bq
br:m.T0[eR].(func(*base.Module,int32,int32))(m,ab,a4)
a=m.M
g1=m.ExcPending
if g1!=0{goto b
}
goto g
goto g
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
