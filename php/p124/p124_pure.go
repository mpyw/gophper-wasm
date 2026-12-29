//go:build !arm64 && !amd64

package p124
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p123"
"math"
"unsafe"
)
func Fn742(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var w,as,b,g,L,N,h,c,x,O,at,B,au,P,Q,C int32
var k,D,l,R,E,S,T,y,z,U,V,av,aw,ax,ay,j int32
var W,n,o,az,X,aA,Y,p,q,aB,Z,aC,aa,ab,r,s int32
var aD,ac,aE,ad,t,u,aF,ae,aG,af,aH,aI,aJ,ag,ah,d int32
var F,f,e,ai,aK,A,aL,aM,G,aN,aO,aj,H,aP,aQ,ak int32
var aR,i,aS,aT,al,aU,am,aV,I,aW,an,aX,aY,aZ,a0,a1 int32
var a2,a3,ao,ap,J,aq,ar,a4,K,a5,a6,a7,a8,a9,v int32
var ba,bb,bc int64
_=aI
w=0
as=m.G0
b=as-304
m.G0=b
g=l1
L= -1
N=w
h=w
c=w
x=w
g:if L!=1{goto h
}
d=g
F=N
f=h
e=x
i:if F==0{goto j
}
i=c
k: *(*int32)(unsafe.Add(a,_consts[0]))=f
aS= *_i32(a,uint32(d))
*_i32(a,uint32(d))=aS-1
aT=int32(*_u8(a,uint32(b)+280))
switch aT{case 0:goto l
default:case 4:goto m
}
*_i32(a,uint32(b)+292)=f
*_i32(a,uint32(b)+288)=i
*_i32(a,uint32(b)+296)=d
*_i32(a,uint32(b)+300)=e
am=0
Fn743(m,l0,am,8482229,am)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
e:an=1
n: *_i32(a,uint32(b)+292)=f
*_i32(a,uint32(b)+288)=i
*_i32(a,uint32(b)+296)=d
*_i32(a,uint32(b)+300)=e
Fn13803(m,b+272)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
*_i32(a,uint32(b)+292)=f
*_i32(a,uint32(b)+288)=i
*_i32(a,uint32(b)+296)=d
*_i32(a,uint32(b)+300)=e
Fn13803(m,b+208)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
*_i32(a,uint32(b)+292)=f
*_i32(a,uint32(b)+288)=i
*_i32(a,uint32(b)+296)=d
*_i32(a,uint32(b)+300)=e
Fn13803(m,b+224)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
*_i32(a,uint32(b)+292)=f
*_i32(a,uint32(b)+288)=i
*_i32(a,uint32(b)+296)=d
*_i32(a,uint32(b)+300)=e
Fn13803(m,b+240)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
*_i32(a,uint32(b)+292)=f
*_i32(a,uint32(b)+288)=i
*_i32(a,uint32(b)+296)=d
*_i32(a,uint32(b)+300)=e
Fn13803(m,b+256)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if F==0{v=an
goto b
}
*_i32(a,uint32(b)+292)=f
*_i32(a,uint32(b)+288)=i
*_i32(a,uint32(b)+296)=d
*_i32(a,uint32(b)+300)=e
Fn13860(m)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:m.G0=b+304
return v
a:a3=int32(m.ExcTag)
bc=int64(m.ExcVals[0])
m.ExcPending=0
if a3==0{goto o
}
m.ExcPending=1
p:return 0
h:O= *(*int32)(unsafe.Add(a,_consts[1]))
if O==0{goto c
}
if l1!=24{goto c
}
at=int32(*_u8(a,uint32(O)))
if at==0{goto c
}
B=1
if l2==0{v=B
goto b
}
ba=int64(*_u8(a,uint32(l2+8)))
bb= *_i64(a,uint32(l2))
if ba|(bb^4213524749284109626)==0{goto c
}
au=int32(*_u8(a,uint32(l2)))
if au==0{goto c
}
*_i32(a,uint32(b)+292)=h
*_i32(a,uint32(b)+288)=c
*_i32(a,uint32(b)+296)=g
*_i32(a,uint32(b)+300)=x
P=9361858
Q=int32(*_u8(a,uint32(l2)))
if Q==0{goto q
}
C=l2+1
k=P
D=4
l=Q
r:R=int32(*_u8(a,uint32(k)))
if l!=R{y=k
z=l
goto d
}
if R==0{y=k
z=l
goto d
}
if D==0{y=k
z=l
goto d
}
E=1
S=k+E
T=int32(*_u8(a,uint32(C)))
if T!=0{C=C+E
k=S
D=D-E
l=T
goto r
}
y=S
z=0
d:U=y
V=z
s:av=int32(*_u8(a,uint32(U)))
if V-av==0{v=B
goto b
}
*_i32(a,uint32(b)+292)=h
*_i32(a,uint32(b)+288)=c
*_i32(a,uint32(b)+296)=g
*_i32(a,uint32(b)+300)=x
aw=Fn10881(m,l2)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if aw!=0{v=B
goto b
}
c:ay= *_i32(a,uint32(l0)+16)
if ay==0{goto t
}
j=l0+16
*_i32(a,uint32(b)+200)=4
*_i64(a,uint32(b)+192)=base.I64_extend_i32_s(l1)
W=1
if l2!=0{goto u
}
Y=W
v: *_i32(a,uint32(b)+216)=Y
if l3!=0{goto w
}
aa=W
x: *_i32(a,uint32(b)+232)=aa
ab=1
if l4!=0{goto y
}
ad=ab
z: *_i32(a,uint32(b)+248)=ad
if l5!=0{goto A
}
af=ab
B:aH= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=aH+1
*_i32(a,uint32(b)+264)=af
aI=28089328
aJ= *(*int32)(unsafe.Add(a,_consts[0]))
*(*int32)(unsafe.Add(a,_consts[0]))=b+16
ag=b+16
ah=b+12
if ah==0{goto C
}
*_i32(a,uint32(ag)+4)=1
*_i32(a,uint32(ag))=ah
d=l0+36
F=0
f=aJ
e=j
goto i
q:U=P
V=0
goto s
t:v=0
goto b
u: *_i32(a,uint32(b)+292)=h
*_i32(a,uint32(b)+288)=c
*_i32(a,uint32(b)+296)=g
*_i32(a,uint32(b)+300)=j
n=Fn37997(m,l2)
a=m.M
*_i32(a,uint32(b)+292)=h
*_i32(a,uint32(b)+288)=c
*_i32(a,uint32(b)+296)=g
*_i32(a,uint32(b)+300)=j
o=Fn11462(m,(n+28)&-8)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
*_i32(a,uint32(o)+16)=n
*_i64(a,uint32(o)+8)=0
*_i64(a,uint32(o))=94489280513
X=o+20
if n!=0{goto D
}
E:aA=0
*_u8(a,uint32(n+X))=uint8(aA)
*_i32(a,uint32(b)+208)=o
Y=262
goto v
D:base.MemoryCopy(m,X,l2,n)
goto E
w: *_i32(a,uint32(b)+292)=h
*_i32(a,uint32(b)+288)=c
*_i32(a,uint32(b)+296)=g
*_i32(a,uint32(b)+300)=j
p=Fn37997(m,l3)
a=m.M
*_i32(a,uint32(b)+292)=h
*_i32(a,uint32(b)+288)=c
*_i32(a,uint32(b)+296)=g
*_i32(a,uint32(b)+300)=j
q=Fn11462(m,(p+28)&-8)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
*_i32(a,uint32(q)+16)=p
*_i64(a,uint32(q)+8)=0
*_i64(a,uint32(q))=94489280513
Z=q+20
if p!=0{goto F
}
G:aC=0
*_u8(a,uint32(p+Z))=uint8(aC)
*_i32(a,uint32(b)+224)=q
aa=262
goto x
F:base.MemoryCopy(m,Z,l3,p)
goto G
y: *_i32(a,uint32(b)+292)=h
*_i32(a,uint32(b)+288)=c
*_i32(a,uint32(b)+296)=g
*_i32(a,uint32(b)+300)=j
r=Fn37997(m,l4)
a=m.M
*_i32(a,uint32(b)+292)=h
*_i32(a,uint32(b)+288)=c
*_i32(a,uint32(b)+296)=g
*_i32(a,uint32(b)+300)=j
s=Fn11462(m,(r+28)&-8)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
*_i32(a,uint32(s)+16)=r
*_i64(a,uint32(s)+8)=0
*_i64(a,uint32(s))=94489280513
ac=s+20
if r!=0{goto H
}
I:aE=0
*_u8(a,uint32(r+ac))=uint8(aE)
*_i32(a,uint32(b)+240)=s
ad=262
goto z
H:base.MemoryCopy(m,ac,l4,r)
goto I
A: *_i32(a,uint32(b)+292)=h
*_i32(a,uint32(b)+288)=c
*_i32(a,uint32(b)+296)=g
*_i32(a,uint32(b)+300)=j
t=Fn37997(m,l5)
a=m.M
*_i32(a,uint32(b)+292)=h
*_i32(a,uint32(b)+288)=c
*_i32(a,uint32(b)+296)=g
*_i32(a,uint32(b)+300)=j
u=Fn11462(m,(t+28)&-8)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
*_i32(a,uint32(u)+16)=t
*_i64(a,uint32(u)+8)=0
*_i64(a,uint32(u))=94489280513
ae=u+20
if t!=0{goto J
}
K:aG=0
*_u8(a,uint32(t+ae))=uint8(aG)
*_i32(a,uint32(b)+256)=u
af=262
goto B
J:base.MemoryCopy(m,ae,l5,t)
goto K
C:base.Wasm_trap_unreachable()
for{}
j:ai= *_i32(a,uint32(e))
aK=int32(*_u8(a,uint32(ai)+6))
if aK&4!=0{goto L
}
aj=ai
H=c
M: *_i32(a,uint32(b)+288)=H
*_i32(a,uint32(b)+292)=f
*_i32(a,uint32(b)+296)=d
*_i32(a,uint32(b)+300)=e
aP= *_i32(a,uint32(l0)+28)
aQ= *_i32(a,uint32(l0)+24)
ak=0
Fn12023(m,aj,aP,aQ,b+272,5,b+192,ak,ak)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
i=H
goto k
L: *_i32(a,uint32(b)+292)=f
*_i32(a,uint32(b)+288)=c
*_i32(a,uint32(b)+296)=d
*_i32(a,uint32(b)+300)=e
A=Fn11446(m)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM= *_i32(a,uint32(e))
base.MemoryCopy(m,A,aM,int32(156))
G= *_i32(a,uint32(A)+8)
aN=int32(*_u8(a,uint32(G)+4))
if aN&64==0{goto N
}
O:aj=A
H=A
goto M
N:aO= *_i32(a,uint32(G))
*_i32(a,uint32(G))=aO+1
goto O
m:I= *_i32(a,uint32(b)+272)
if uint32(I)<3{an=I
goto n
}
*_i32(a,uint32(b)+292)=f
*_i32(a,uint32(b)+288)=i
*_i32(a,uint32(b)+296)=d
*_i32(a,uint32(b)+300)=e
*_i32(a,uint32(b))=I
Fn743(m,l0,0,9105182,b)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
goto e
l: *_i32(a,uint32(b)+292)=f
*_i32(a,uint32(b)+288)=i
*_i32(a,uint32(b)+296)=d
*_i32(a,uint32(b)+300)=e
al=0
Fn743(m,l0,al,8811888,al)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto e
o:ao=int32(bc)
m.G0=b
ap= *_i32(a,uint32(ao+4))
J= *_i32(a,uint32(ao))
aq=b+12
ar= *_i32(a,uint32(J)+4)
if ar==0{goto f
}
if aq==0{goto f
}
a4= *_i32(a,uint32(J))
if a4==aq{goto P
}
K=0
Q:if K!=0{goto R
}
Fn14365(m,J,ap)
a=m.M
a9=m.ExcPending
if a9!=0{goto p
}
base.Wasm_trap_unreachable()
for{}
f:base.Wasm_trap_unreachable()
for{}
P:K=ar
goto Q
R:a5= *_i32(a,uint32(b)+300)
a6= *_i32(a,uint32(b)+296)
a7= *_i32(a,uint32(b)+292)
a8= *_i32(a,uint32(b)+288)
g=a6
L=K
N=ap
h=a7
c=a8
x=a5
goto g
}
func Fn1182(m*base.Module,l0 int32,l1 int32){a:=m.M
var aW,B,aX,ag,aY,C,aZ,D,d,a0,L,E,a1,ah,a2,N int32
var O,ai,aj,ak,F,al,G,am,a3,c,a4,P,Q,R,an,ao int32
var a5,a6,a7,ap,a8,S,aq,ar,as,at,a9,T,au,ba,bb,U int32
var bc,bd,be,av,b,bf,H,bg,bh,bi,aw,bj,bk,bl,t,bm int32
var bn,bo,bp,I,bq,br,bs,bt,bu,bv,bw,bx,by,bz,ax,V int32
var J,bA,bB,bC,W,X,bD,bE,bF,bG,Y,ay,Z,aa,bH,bI int32
var bJ,bK,ab,ac,ad,bL,bM,bN,bO,ae,az,bP,bQ,u,bR,e int32
var bS,aA,bT,bU,bV,bW,f,bX,aB,bY,bZ,b0,v,b1,g,b2 int32
var aC,b3,b4,b5,b6,h,b7,aD,b8,b9,ca,w,cb,i,cc,aE int32
var cd,ce,cf,cg,j,ch,aF,ci,cj,ck,x,cl,k,cm,aG,cn int32
var co,cp,cq,l,cr,aH,cs,ct,cu,y,cv,n,cw,aI,cx,cy int32
var cz,cA,o,cB,aJ,cC,cD,cE,z,cF,p,cG,aK,cH,cI,cJ int32
var cK,q,cL,aL,cM,cN,cO,A,cP,r,cQ,aM,cR,cS,cT,cU int32
var s,cV,aN,cW,cX,cY,cZ int32
var af,aO,K,aP,aQ,aR,aS,aT,aU,aV int64
aW=m.G0
B=aW-16
m.G0=B
aX= *_i32(a,uint32(l0)+28)
if aX!=1{goto w
}
D=l0+48
d= *(*int32)(unsafe.Add(a,_consts[2]))
a0=int32(*_u8(a,uint32(l0)+56))
if a0==8{goto x
}
U=d
y:if U==0{goto z
}
bd= *_i32(a,uint32(U)+4)
Fn11503(m,3,1,bd+20,0,D)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
b:m.G0=B+16
return
w:ag=1
Fn11502(m,ag,ag)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
C=0
Fn11503(m,1,C,C,C,C)
a=m.M
aZ=m.ExcPending
if aZ==0{goto b
}
a:return
A:av=c-504
b= *_i32(a,uint32(av))
bf=m.G0
H=bf-16
m.G0=H
bg=Fn24343(m,H+8,b,9,0)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if b==0{goto s
}
if bg==0{goto s
}
*_i64(a,uint32(b)+1568)= -1
Fn24971(m,b+120,b)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
aw=b+96
Fn24537(m,aw)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
Fn24537(m,aw)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
Fn25179(m,b)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
t=0
base.MemoryFill(m,b+280,t,int32(800))
bm= *(*int32)(unsafe.Add(a,_consts[3]))
*_i32(a,uint32(b)+296)=bm
bn= *(*int32)(unsafe.Add(a,_consts[4]))
*_i32(a,uint32(b)+292)=bn
bo= *(*int32)(unsafe.Add(a,_consts[5]))
*_i32(a,uint32(b)+280)=bo
Fn25162(m,b+804)
a=m.M
*_i32(a,uint32(b)+348)=16193
*_i32(a,uint32(b)+336)=16413
af= -1
*_i64(a,uint32(b)+448)=af
*_i32(a,uint32(b)+400)=t
*_u8(a,uint32(b)+1067)=uint8(t)
bp=30
*_u16(a,uint32(b)+1044)=uint16(bp)
*_i64(a,uint32(b)+328)=af
I=1
*_u8(a,uint32(b)+1061)=uint8(I)
*_u8(a,uint32(b)+1058)=uint8(I)
aO=60000
*_i64(a,uint32(b)+728)=aO
*_i32(a,uint32(b)+720)=86400
*_i32(a,uint32(b)+304)=I
bq= *_i32(a,uint32(b)+1072)
*_i32(a,uint32(b)+1072)=bq&-1966097|1441792
Fn25340(m,b+520)
a=m.M
Fn25340(m,b+616)
a=m.M
*_i32(a,uint32(b)+308)=I
*_i32(a,uint32(b)+716)=83886080
*_i64(a,uint32(b)+920)=15
*_i64(a,uint32(b)+912)=af
*_i32(a,uint32(b)+900)=420
*_i64(a,uint32(b)+796)=2121713844223
br= *_i32(a,uint32(b)+1076)
*_i32(a,uint32(b)+1076)=br|1572864
Fn25060(m,b,32)
a=m.M
Fn25060(m,b,250)
a=m.M
*_i32(a,uint32(b)+940)=t
*_i64(a,uint32(b)+932)=0
bs=1000
*_u16(a,uint32(b)+1046)=uint16(bs)
*_i32(a,uint32(b)+1032)=9
*_i64(a,uint32(b)+1024)=257698037820
bt=16
*_u8(a,uint32(b)+1070)=uint8(bt)
*_i64(a,uint32(b)+736)=281474976727040
*_i64(a,uint32(b)+1000)=aO
*_i64(a,uint32(b)+968)=200
*_u8(a,uint32(b)+1068)=uint8(t)
*_i64(a,uint32(b)+440)=86400000
*_i64(a,uint32(b)+432)=118000
*_i64(a,uint32(b)+1036)=5
bu= *_i32(a,uint32(b)+1076)
*_i32(a,uint32(b)+1076)=bu&-29361925|1028
bv= *_i32(a,uint32(b)+1072)
*_i32(a,uint32(b)+1072)=bv&-2098241|64
base.MemoryFill(m,b+1096,int32(0),int32(472))
Fn24530(m,b)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
K=0
*_i64(a,uint32(b)+1712)=K
*_i64(a,uint32(b)+1720)=K
*_i64(a,uint32(b)+1728)=K
*_i64(a,uint32(b)+1736)=K
bx=int32(*_u8(a,uint32(b)+1564))
by=bx|1
*_u8(a,uint32(b)+1564)=uint8(by)
Fn24668(m,b)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
*_i32(a,uint32(b)+88)= -1
s:ax=H+8
V=int32(*_u16(a,uint32(ax)+4))
if V==0{goto c
}
J= *_i32(a,uint32(ax))
if J==0{goto c
}
bA= *_i32(a,uint32(J))
if bA!= -1059136595{goto c
}
bB=int32(*_u16(a,uint32(J)+24))
if uint32(bB)<uint32(V){goto c
}
bC=V-1
*_u16(a,uint32(J)+24)=uint16(bC)
c:m.G0=H+16
W=c-496
X= *_i32(a,uint32(W))
bD=int32(*_u8(a,uint32(X)+48))
if bD!=0{goto B
}
Y=X
C:ay=0
*_i32(a,uint32(Y)+32)=ay
*_i32(a,uint32(Y)+20)=ay
Z=c-492
aa= *_i32(a,uint32(Z))
bH=int32(*_u8(a,uint32(aa)+48))
if bH!=0{goto D
}
ab=aa
E: *_i32(a,uint32(ab)+32)=7
*_i32(a,uint32(ab)+20)=0
ac=c-488
ad= *_i32(a,uint32(ac))
bL=int32(*_u8(a,uint32(ad)+40))
if bL!=0{goto F
}
ae=ad
G: *_i32(a,uint32(ae)+28)=3
*_i64(a,uint32(ae)+20)=0
az=c-472
bP=int32(*_u8(a,uint32(az)))
if bP!=0{goto H
}
I:u=c-464
bR= *_i32(a,uint32(u))
if bR!=0{goto J
}
K:v=c-444
b1= *_i32(a,uint32(v))
if b1!=0{goto L
}
M:w=c-424
cb= *_i32(a,uint32(w))
if cb!=0{goto N
}
O:x=c-404
cl= *_i32(a,uint32(x))
if cl!=0{goto P
}
Q:y=c-384
cv= *_i32(a,uint32(y))
if cv!=0{goto R
}
S:z=c-364
cF= *_i32(a,uint32(z))
if cF!=0{goto T
}
U:A=c-344
cP= *_i32(a,uint32(A))
if cP!=0{goto V
}
W:Fn1156(m,av)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
goto b
x:L= *_i32(a,uint32(D))
if d==0{c=L
goto t
}
E= *_i32(a,uint32(L)+16)
if E==d{c=L
goto t
}
a1=int32(*_u8(a,uint32(d)+16))
if a1&1!=0{goto X
}
ak=E
Y:F= *_i32(a,uint32(ak)+8)
al=base.B2i32(F==d)
if F==d{G=al
goto e
}
if F!=0{ak=F
goto Y
}
G=al
e:am=G
Z:if am==0{goto aa
}
a3= *_i32(a,uint32(D))
c=a3
t:a4=int32(*_u8(a,uint32(c-48)))
if a4!=1{goto A
}
P=0
Q= *(*int32)(unsafe.Add(a,_consts[6]))
if Q==P{T=P
goto u
}
R= *_i32(a,uint32(Q)+12)
an=int32(*_u8(a,uint32(R)))
if an==1{at=R
goto v
}
ao= *_i32(a,uint32(Q))
a5=int32(*_u8(a,uint32(ao)+24))
if a5&252==204{goto ab
}
S=R
aq=an
ac:switch aq-1{case 0:at=S
goto v
case 1:goto ad
default:T=P
}
u:au=T
ae: *_i32(a,uint32(B))=au
Fn13876(m,0,8812554,B)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
goto b
aa:bb= *(*int32)(unsafe.Add(a,_consts[2]))
U=bb
goto y
X:ah= *_i32(a,uint32(E)+312)
if ah==0{goto af
}
a2= *_i32(a,uint32(E)+328)
N=a2
O=ah-1
ag:ai= *_i32(a,uint32(N))
aj=base.B2i32(ai==d)
if ai==d{G=aj
goto e
}
if O!=0{N=N+4
O=O-1
goto ag
}
G=aj
goto e
af:am=0
goto Z
v:a9= *_i32(a,uint32(at)+8)
T=a9+20
goto u
ad:ar= *_i32(a,uint32(S)+8)
if ar!=0{goto ah
}
as=8749315
ai:au=as
goto ae
ab:a6= *(*int32)(unsafe.Add(a,_consts[7]))
a7= *_i32(a,uint32(ao)+16)
ap= *_i32(a,uint32(a6+a7<<2))
a8=int32(*_u8(a,uint32(ap)))
S=ap
aq=a8
goto ac
ah:as=ar+20
goto ai
z:Fn11503(m,9,1,0,18,D)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
goto b
B:Fn13803(m,X+40)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
bF= *_i32(a,uint32(W))
*_i32(a,uint32(bF)+48)=0
bG= *_i32(a,uint32(W))
Y=bG
goto C
D:Fn13803(m,aa+40)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
bJ= *_i32(a,uint32(Z))
*_i32(a,uint32(bJ)+48)=0
bK= *_i32(a,uint32(Z))
ab=bK
goto E
F:Fn13803(m,ad+32)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
bN= *_i32(a,uint32(ac))
*_i32(a,uint32(bN)+40)=0
bO= *_i32(a,uint32(ac))
ae=bO
goto G
H:Fn13803(m,c-480)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
*_i32(a,uint32(az))=0
goto I
J:e= *_i32(a,uint32(c-452))
if e==0{goto f
}
bS= *_i32(a,uint32(e))
aA=bS-1
*_i32(a,uint32(e))=aA
if aA==0{goto aj
}
bU= *_i32(a,uint32(e)+4)
if bU&-1008!=0{goto f
}
Fn13207(m,e)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
f:Fn11603(m,u)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
f= *_i32(a,uint32(c-448))
if f==0{goto g
}
bX= *_i32(a,uint32(f))
aB=bX-1
*_i32(a,uint32(f))=aB
if aB==0{goto ak
}
bZ= *_i32(a,uint32(f)+4)
if bZ&-1008!=0{goto g
}
Fn13207(m,f)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
g: *_i32(a,uint32(u)+16)=0
aP=0
*_i64(a,uint32(u)+8)=aP
*_i64(a,uint32(u))=aP
goto K
aj:Fn13596(m,e)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
goto f
ak:Fn13596(m,f)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
goto g
L:g= *_i32(a,uint32(c-432))
if g==0{goto h
}
b2= *_i32(a,uint32(g))
aC=b2-1
*_i32(a,uint32(g))=aC
if aC==0{goto al
}
b4= *_i32(a,uint32(g)+4)
if b4&-1008!=0{goto h
}
Fn13207(m,g)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
h:Fn11603(m,v)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
h= *_i32(a,uint32(c-428))
if h==0{goto i
}
b7= *_i32(a,uint32(h))
aD=b7-1
*_i32(a,uint32(h))=aD
if aD==0{goto am
}
b9= *_i32(a,uint32(h)+4)
if b9&-1008!=0{goto i
}
Fn13207(m,h)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
i: *_i32(a,uint32(v)+16)=0
aQ=0
*_i64(a,uint32(v)+8)=aQ
*_i64(a,uint32(v))=aQ
goto M
al:Fn13596(m,g)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
goto h
am:Fn13596(m,h)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
goto i
N:i= *_i32(a,uint32(c-412))
if i==0{goto j
}
cc= *_i32(a,uint32(i))
aE=cc-1
*_i32(a,uint32(i))=aE
if aE==0{goto an
}
ce= *_i32(a,uint32(i)+4)
if ce&-1008!=0{goto j
}
Fn13207(m,i)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
j:Fn11603(m,w)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
j= *_i32(a,uint32(c-408))
if j==0{goto k
}
ch= *_i32(a,uint32(j))
aF=ch-1
*_i32(a,uint32(j))=aF
if aF==0{goto ao
}
cj= *_i32(a,uint32(j)+4)
if cj&-1008!=0{goto k
}
Fn13207(m,j)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
k: *_i32(a,uint32(w)+16)=0
aR=0
*_i64(a,uint32(w)+8)=aR
*_i64(a,uint32(w))=aR
goto O
an:Fn13596(m,i)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
goto j
ao:Fn13596(m,j)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
goto k
P:k= *_i32(a,uint32(c-392))
if k==0{goto l
}
cm= *_i32(a,uint32(k))
aG=cm-1
*_i32(a,uint32(k))=aG
if aG==0{goto ap
}
co= *_i32(a,uint32(k)+4)
if co&-1008!=0{goto l
}
Fn13207(m,k)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
l:Fn11603(m,x)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
l= *_i32(a,uint32(c-388))
if l==0{goto m
}
cr= *_i32(a,uint32(l))
aH=cr-1
*_i32(a,uint32(l))=aH
if aH==0{goto aq
}
ct= *_i32(a,uint32(l)+4)
if ct&-1008!=0{goto m
}
Fn13207(m,l)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
m: *_i32(a,uint32(x)+16)=0
aS=0
*_i64(a,uint32(x)+8)=aS
*_i64(a,uint32(x))=aS
goto Q
ap:Fn13596(m,k)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
goto l
aq:Fn13596(m,l)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
goto m
R:n= *_i32(a,uint32(c-372))
if n==0{goto n
}
cw= *_i32(a,uint32(n))
aI=cw-1
*_i32(a,uint32(n))=aI
if aI==0{goto ar
}
cy= *_i32(a,uint32(n)+4)
if cy&-1008!=0{goto n
}
Fn13207(m,n)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
n:Fn11603(m,y)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
o= *_i32(a,uint32(c-368))
if o==0{goto o
}
cB= *_i32(a,uint32(o))
aJ=cB-1
*_i32(a,uint32(o))=aJ
if aJ==0{goto as
}
cD= *_i32(a,uint32(o)+4)
if cD&-1008!=0{goto o
}
Fn13207(m,o)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
o: *_i32(a,uint32(y)+16)=0
aT=0
*_i64(a,uint32(y)+8)=aT
*_i64(a,uint32(y))=aT
goto S
ar:Fn13596(m,n)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
goto n
as:Fn13596(m,o)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
goto o
T:p= *_i32(a,uint32(c-352))
if p==0{goto p
}
cG= *_i32(a,uint32(p))
aK=cG-1
*_i32(a,uint32(p))=aK
if aK==0{goto at
}
cI= *_i32(a,uint32(p)+4)
if cI&-1008!=0{goto p
}
Fn13207(m,p)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
p:Fn11603(m,z)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
q= *_i32(a,uint32(c-348))
if q==0{goto q
}
cL= *_i32(a,uint32(q))
aL=cL-1
*_i32(a,uint32(q))=aL
if aL==0{goto au
}
cN= *_i32(a,uint32(q)+4)
if cN&-1008!=0{goto q
}
Fn13207(m,q)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
q: *_i32(a,uint32(z)+16)=0
aU=0
*_i64(a,uint32(z)+8)=aU
*_i64(a,uint32(z))=aU
goto U
at:Fn13596(m,p)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
goto p
au:Fn13596(m,q)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
goto q
V:r= *_i32(a,uint32(c-332))
if r==0{goto r
}
cQ= *_i32(a,uint32(r))
aM=cQ-1
*_i32(a,uint32(r))=aM
if aM==0{goto av
}
cS= *_i32(a,uint32(r)+4)
if cS&-1008!=0{goto r
}
Fn13207(m,r)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
r:Fn11603(m,A)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
s= *_i32(a,uint32(c-328))
if s==0{goto d
}
cV= *_i32(a,uint32(s))
aN=cV-1
*_i32(a,uint32(s))=aN
if aN==0{goto aw
}
cX= *_i32(a,uint32(s)+4)
if cX&-1008!=0{goto d
}
Fn13207(m,s)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
d: *_i32(a,uint32(A)+16)=0
aV=0
*_i64(a,uint32(A)+8)=aV
*_i64(a,uint32(A))=aV
goto W
av:Fn13596(m,r)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
goto r
aw:Fn13596(m,s)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
goto d
goto d
}
func Fn1647(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,bm,b,ab,bn,bo,bp,bq,ac,ad,br,bs,bt,h,i,ae int32
var bu,af,bv,L,ag,bw,N,bx,ah,ai,B,by,aj,O,bz,bA int32
var ak,bB,P,al,bC,Q,bD,g,R,bE,am,S,an,C,D,ao int32
var bF,bG,ap,T,aq,U,j,ar,as,bH,t,at,au,av,bI,aw int32
var ax,bJ,bK,bL,ay,e,bM,bN,k,bO,E,az,aA,bP,aB,aC int32
var V,bQ,aD,bR,l,aE,W,aF,bS,aG,aH,aI,aJ,bT,bU,bV int32
var aK,aL,u,bW,bX,bY,bZ,aM,b0,b1,F,G,X,Y,aN,b2 int32
var b3,b4,v,b5,H,b6,Z,I,aO,b7,aP,aQ,n,w,aR,aS int32
var aT,b8,aU,aV,b9,o,aW,aX,aY,aZ,ca,a0,a1,cb,x,a2 int32
var a3,J,y,a4,a5,cc,a6,a7,cd,z,a8,ce,p,cf,a9,cg int32
var ch,ci,cj,c,ba,bb,ck,cl,cm,cn,K,co,cp,cq,q,bc int32
var cr,bd,cs,ct,be,cu,f,r,bf,cv,bg,cw,cx,bh,cy,s int32
var A,cz,bi,cA,cB,bj,bk,cC,cD,cE,cF,cG,cH,cI int32
var bl,cJ,cK,aa,cL int64
_,_,_=bU,cC,cJ
d=0
bm=m.G0
b=bm-160
m.G0=b
*_i32(a,uint32(b)+156)=d
*_i32(a,uint32(b)+152)=d
*_u8(a,uint32(b)+151)=uint8(d)
*_u8(a,uint32(b)+150)=uint8(d)
*_i32(a,uint32(b)+144)=d
*_i32(a,uint32(b)+140)=d
ab= *_i32(a,uint32(l0)+28)
if l2==d{goto w
}
*_i32(a,uint32(b+68))=b+152
*_i32(a,uint32(b- -64))=b+156
*_i32(a,uint32(b)+60)=b+150
*_i32(a,uint32(b)+56)=b+151
*_i32(a,uint32(b)+52)=b+140
*_i32(a,uint32(b)+48)=b+144
bp=Fn11538(m,ab,9602870,b+48)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if bp== -1{goto c
}
x:ac= *_i32(a,uint32(l0)+16)
ad= *_i32(a,uint32(ac-16))
if ad==0{goto y
}
h= *_i32(a,uint32(ad))
i= *_i32(a,uint32(h)+32)
ae= *_i32(a,uint32(h))
if ae==0{goto i
}
bu= *_i32(a,uint32(ae)+8)
af= *_i32(a,uint32(bu)+4)
if af==0{goto i
}
bv=int32(*_u8(a,uint32(af)+24))
if bv!=2{goto i
}
L=h
z:ag= *_i32(a,uint32(L)+20)
if ag!=0{L=ag
goto z
}
bw= *_i32(a,uint32(L)+4)
if bw&-5==9{goto A
}
Fn1427(m,3,9447075,1)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
c:m.G0=b+160
return
w: *_i32(a,uint32(b)+44)=b+152
*_i32(a,uint32(b)+40)=b+156
*_i32(a,uint32(b)+36)=b+150
*_i32(a,uint32(b)+32)=b+151
bn=Fn11538(m,ab,9602871,b+32)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if bn!= -1{goto x
}
goto c
a:return
y:br= *_i32(a,uint32(ac)+16)
bs= *_i32(a,uint32(br)+4)
*_i32(a,uint32(b))=bs
Fn13876(m,0,9202913,b)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
goto c
j:al= *_i32(a,uint32(b)+156)
if al==0{goto B
}
Q= *_i32(a,uint32(al))
bD= *(*int32)(unsafe.Add(a,_consts[8]))
g= *_i32(a,uint32(bD)+160)
bl= *_i64(a,uint32(g)+8)
if bl==0{goto C
}
aa=bl
D:R= *_i32(a,uint32(Q)+16)
bE= *_i32(a,uint32(Q)+12)
am= *_i32(a,uint32(R+(bE|base.I32_wrap_i64(aa))<<2))
if am== -1{goto E
}
S=am+R
an= *_i32(a,uint32(S)+24)
if an==g{U=S
goto n
}
C=S
D=an
F:cL= *_i64(a,uint32(C)+16)
if cL!=aa{goto k
}
if D==0{goto k
}
ao= *_i32(a,uint32(D)+16)
bF= *_i32(a,uint32(g)+16)
if ao!=bF{goto k
}
bG=Fn37983(m,D+20,g+20,ao)
a=m.M
if bG==0{U=C
goto n
}
k:ap= *_i32(a,uint32(C)+12)
if ap== -1{goto G
}
T=ap+R
aq= *_i32(a,uint32(T)+24)
if aq!=g{C=T
D=aq
goto F
}
U=T
n:j=U
o:if j==0{goto H
}
ar=int32(*_u8(a,uint32(j)+8))
if ar==10{goto I
}
t=j
at=ar
J:if at&255!=6{goto K
}
bN= *_i32(a,uint32(t))
k=Fn16179(m,i)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
*_i32(a,uint32(k)+4)=h
E=Fn13251(m,Q,8598470,10)
a=m.M
if E==0{goto g
}
az=int32(*_u8(a,uint32(E)+8))
if az==10{goto L
}
aB=E
aC=az
M:if aC&255!=7{goto g
}
V= *_i32(a,uint32(aB))
bQ=int32(*_u8(a,uint32(V)+8))
if bQ&4!=0{goto g
}
aD= *_i32(a,uint32(V)+20)
if aD==0{goto g
}
bR= *_i32(a,uint32(V)+16)
l=bR
aE=aD<<5
N:W=int32(*_u8(a,uint32(l+8)))
if W==0{goto l
}
if W==10{goto O
}
aG=l
aH=W
P:if aH&255!=6{goto l
}
aI= *_i32(a,uint32(l+24))
if aI==0{goto l
}
aJ=20
bT= *_i32(a,uint32(aG))
bU=Fn16171(m,k,aI+aJ,bT+aJ)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
l:aK=32
aL=aE-aK
if aL!=0{l=l+aK
aE=aL
goto N
}
g:u=Fn16251(m,bN+20,k)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
*_i32(a,uint32(k)+4)=0
if u!=0{goto Q
}
R:Fn16180(m,k)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
aM=0
Fn13876(m,aM,8507747,aM)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
d:if P==0{goto c
}
Fn1588(m,b+80)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
Fn13313(m,b+80)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
goto c
i:if i!=0{P=d
goto j
}
ak=0
Fn13876(m,ak,8488294,ak)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
goto c
A:N=0
Fn13253(m,b+80,N,N,N)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
ah=1
if i==0{goto p
}
ai= *_i32(a,uint32(i)+12)
if ai==0{goto p
}
B=ai
S:by= *_i32(a,uint32(B)+4)
if by==1{goto T
}
aj= *_i32(a,uint32(B)+24)
if aj!=0{B=aj
goto S
}
p:O=0
U:if O==0{P=ah
goto j
}
Fn1586(m,b+80,O)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
P=ah
goto j
T:O=B
goto U
H:Fn11511(m,l2+3,8417817,0)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
goto d
m:aN= *_i32(a,uint32(b)+152)
if aN==0{p=d
goto q
}
b2=int32(*_u8(a,uint32(b)+151))
if b2==1{goto V
}
a8=0
Fn10898(m,a8,8,9475338,a8)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
p=d
q:if l2!=0{goto W
}
ci=Fn15549(m,0)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
c=ci
X:if c==0{K= -1
goto r
}
ba=int32(*_u8(a,uint32(b)+150))
bb=int32(*_u8(a,uint32(b)+151))
if X!=0{goto Y
}
cm=Fn15603(m,i,10389,Y,bb,p,ba,c)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
K=cm
r:if p!=0{goto Z
}
aa:if G!=0{goto ab
}
ac:if F!=0{goto ad
}
ae:if c==0{goto s
}
if K<0{goto s
}
if l2!=0{goto t
}
q=0
if c==q{f=q
goto e
}
bc= *_i32(a,uint32(c)+16)
if bc==0{f=q
goto e
}
cr= *_i32(a,uint32(c)+12)
if cr!=0{goto af
}
ct= *_i32(a,uint32(c)+28)
if ct!=0{f=q
goto e
}
be=bc
ag:cu=Fn15080(m,be)
a=m.M
f=cu
e:if f!=0{goto ah
}
cB= *(*int32)(unsafe.Add(a,_consts[9]))
bj=cB
bk=6
ai: *_i32(a,uint32(l1)+8)=bk
*_i32(a,uint32(l1))=bj
cC=Fn15550(m,c)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
goto d
B:bC= *_i32(a,uint32(h)+4)
switch bC-9{case 0,4:F=d
G=d
X=d
Y=d
goto m
default:}
F=d
G=d
X=1
Y=d
goto m
C:cJ=Fn13772(m,g)
a=m.M
cK= *_i64(a,uint32(g)+8)
aa=cK
goto D
E:j=0
goto o
G:j=0
goto o
I:as= *_i32(a,uint32(j))
bH=int32(*_u8(a,uint32(as)+16))
t=as+8
at=bH
goto J
K:au=int32(*_u8(a,uint32(t)+8))
if au==10{goto aj
}
aw=t
ax=au
ak:switch ax&255-2{case 0:goto al
case 1:goto am
case 2:goto an
case 3:goto ao
case 4:goto ap
case 5:goto aq
case 6:goto ar
case 7:goto as
case 8,9,13,15:goto at
case 10:goto au
case 11:goto av
case 12:goto aw
case 14:goto ax
case 16:goto ay
case 17:goto az
default:ay=8793884
}
aA:e=ay
b: *_i32(a,uint32(b)+16)=e
Fn11510(m,l2+3,8756825,b+16)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
goto d
ay:ay=8787396
goto aA
am:e=8879606
goto b
al:e=8905609
goto b
at:base.Wasm_trap_unreachable()
for{}
az:e=8524527
goto b
ax:e=9023364
goto b
aw:e=9017202
goto b
aq:e=8423666
goto b
av:e=8952703
goto b
au:e=8952984
goto b
as:e=8987399
goto b
ap:e=8850815
goto b
ao:e=8524692
goto b
an:e=8482294
goto b
ar:bJ= *_i32(a,uint32(aw))
bK= *_i32(a,uint32(bJ)+16)
bL= *_i32(a,uint32(bK)+4)
e=bL+20
goto b
aj:av= *_i32(a,uint32(t))
bI=int32(*_u8(a,uint32(av)+16))
aw=av+8
ax=bI
goto ak
L:aA= *_i32(a,uint32(E))
bP=int32(*_u8(a,uint32(aA)+16))
aB=aA+8
aC=bP
goto M
O:aF= *_i32(a,uint32(l))
bS=int32(*_u8(a,uint32(aF)+16))
aG=aF+8
aH=bS
goto P
aB:b1= *_i32(a,uint32(u)+4)
F=k
G=u
X=d
Y=b1
goto m
Q:bX= *_i32(a,uint32(u))
if bX==1{goto aB
}
Fn16142(m,u)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
goto R
V:b3= *_i32(a,uint32(aN))
b4= *_i32(a,uint32(b3)+24)
v=Fn11465(m,b4+1,4,0)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
H=0
b6= *_i32(a,uint32(b)+152)
Z= *_i32(a,uint32(b6))
I= *_i32(a,uint32(Z)+20)
if I==H{z=H
goto h
}
aO= *_i32(a,uint32(Z)+16)
if I!=1{goto aC
}
J=aO
y=H
aD:a4=int32(*_u8(a,uint32(J)+8))
switch a4{case 0:z=y
goto h
default:a6=J
a7=a4
case 10:goto aE
}
aF:if a7&255!=6{z=y
goto h
}
cd= *_i32(a,uint32(a6))
*_i32(a,uint32(v+y<<2))=cd+20
z=y+1
h: *_i32(a,uint32(v+z<<2))=0
p=v
goto q
aC:b7= *_i32(a,uint32(Z)+8)
aP=b7<<2&16
aQ=32-aP
n=aO
w=H
aR=I& -2
aG:aS=int32(*_u8(a,uint32(n+8)))
switch aS{case 0:o=w
goto u
default:aU=aS
aV=n
case 10:goto aH
}
aI:if aU&255!=6{o=w
goto u
}
b9= *_i32(a,uint32(aV))
*_i32(a,uint32(v+w<<2))=b9+20
o=w+1
u:aW=n+(0-aP)
aX=aW+32
aY=int32(*_u8(a,uint32(aW+40)))
switch aY{case 0:x=o
goto v
default:a0=aY
a1=aX
case 10:goto aJ
}
aK:if a0&255!=6{x=o
goto v
}
cb= *_i32(a,uint32(a1))
*_i32(a,uint32(v+o<<2))=cb+20
x=o+1
v:a2=n+aQ+aQ
a3=aR-2
if a3!=0{n=a2
w=x
aR=a3
goto aG
}
if I&1==0{z=x
goto h
}
J=a2
y=x
goto aD
aH:aT= *_i32(a,uint32(n))
b8=int32(*_u8(a,uint32(aT)+16))
aU=b8
aV=aT+8
goto aI
aJ:aZ= *_i32(a,uint32(aX))
ca=int32(*_u8(a,uint32(aZ)+16))
a0=ca
a1=aZ+8
goto aK
aE:a5= *_i32(a,uint32(J))
cc=int32(*_u8(a,uint32(a5)+16))
a6=a5+8
a7=cc
goto aF
W:cf= *_i32(a,uint32(b)+144)
a9=0
cg=Fn15558(m,cf,a9,a9)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
c=cg
goto X
Y:ck=Fn15603(m,i,845,h,bb,p,ba,c)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
K=ck
goto r
Z:Fn11415(m,p)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
goto aa
ab:Fn16142(m,G)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
goto ac
ad:Fn16180(m,F)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
goto ae
t:cE=Fn15550(m,c)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
if l2==0{goto d
}
if K<0{goto d
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(cE)
goto c
s: *_i32(a,uint32(l1)+8)=2
if c==0{goto d
}
goto t
af:bd= *_i32(a,uint32(c)+20)
if bd==0{f=q
goto e
}
cs= *_i32(a,uint32(c)+28)
if cs!=0{f=q
goto e
}
be=bd
goto ag
ah:r=0
if c==r{s=r
goto f
}
bf= *_i32(a,uint32(c)+16)
if bf==0{s=r
goto f
}
cv= *_i32(a,uint32(c)+12)
if cv!=0{goto aL
}
cx= *_i32(a,uint32(c)+28)
if cx!=0{s=r
goto f
}
bh=bf
aM:cy=Fn15077(m,bh)
a=m.M
s=cy
f:A=Fn11462(m,(f+28)&-8)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
*_i32(a,uint32(A)+16)=f
*_i64(a,uint32(A)+8)=0
*_i64(a,uint32(A))=94489280513
bi=A+20
if f!=0{goto aN
}
aO:cA=0
*_u8(a,uint32(f+bi))=uint8(cA)
bj=A
bk=262
goto ai
aL:bg= *_i32(a,uint32(c)+20)
if bg==0{s=r
goto f
}
cw= *_i32(a,uint32(c)+28)
if cw!=0{s=r
goto f
}
bh=bg
goto aM
aN:base.MemoryCopy(m,bi,s,f)
goto aO
}
func Fn4250(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aE,aF,aG,aH,V,aI,aJ,aK,c,A,b,aL,B,C,g,p int32
var q,aM,W,aN,D,X,Y,Z,aO,h,aP,aa,aQ,E,aR,ab int32
var aS,aT,aU,aV,F,ac,G,i,r,s,aW,ad,aX,H,ae,af int32
var I,J,j,t,u,aY,ag,aZ,K,ah,ai,aj,a0,k,a1,ak int32
var a2,L,a3,al,a4,a5,a6,am,a7,a8,an,a9,ba,bb,ao,bc int32
var bd,e,be,bf,bg,bh,ap,bi,aq,bj,bk,bl,N,O,f,v int32
var w,bm,ar,bn,n,as,at,au,av,P,aw,x,bo,y,bp,bq int32
var br,bs,bt,bu,bv,bw,ax,ay,az,bx,Q,R,aA,S,o,T int32
var aB,z,by,aC,bz,aD,U,d,bA int32
var l int64
aE=m.G0
aF=m.G4
if aE-aF<65536{goto e
}
aG=m.G0
m.G0=aG-32
aH= *_i32(a,uint32(l0)+32)
V= *_i32(a,uint32(aH)+28)
aI= *_i32(a,uint32(V)+8)
if aI!=0{goto c
}
aJ=int32(*_u8(a,uint32(l0)+128))
if aJ!=0{goto c
}
*_i32(a,uint32(V)+8)=l1
aK= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=aK
c: *_i32(a,uint32(l0)+76)=l1
if l1==l2{goto f
}
c=0
A=l1
g:b=l1+c
aL=int32(*_u8(a,uint32(b)))
switch aL{case 0:goto h
default:case 9,10,12,13,32:goto i
case 34,39,60,61,96:goto j
case 38:goto k
case 62:goto l
}
d:ax=1
ay=c+ax
az=l1+ay
if az!=l2{c=ay
A=A+ax
goto g
}
bx= *_i32(a,uint32(l0)+76)
Q=bx
R=az
m:aA= *_i32(a,uint32(l0)+72)
S= *_i32(a,uint32(l0)+68)
o=R-Q
if uint32(aA)<uint32(S+o){goto n
}
aD=Q
U=S
o:if o!=0{goto p
}
q: *_i32(a,uint32(l0)+68)=o+U
d=R
a:bA=m.G0
m.G0=bA+32
return d
e:base.Wasm_trap_unreachable()
for{}
r: *_i32(a,uint32(l0)+124)=2
d=l2
goto a
s: *_i32(a,uint32(l0)+124)=2
d=l2
goto a
t: *_i32(a,uint32(l0)+124)=2
d=l2
goto a
u: *_i32(a,uint32(l0)+124)=2
d=l2
goto a
v: *_i32(a,uint32(l0)+124)=2
d=l2
goto a
w: *_i32(a,uint32(l0)+124)=2
d=l2
goto a
f:Q=l1
R=l1
goto m
j:bt= *_i32(a,uint32(l0)+44)
bu= *_i32(a,uint32(l0)+32)
bv= *_i32(a,uint32(bu)+4)
Fn3912(m,bt,bv,43)
a=m.M
bw=m.ExcPending
if bw!=0{goto b
}
goto d
h:bh=int32(*_u8(a,uint32(l0)+128))
if bh==1{goto x
}
N= *_i32(a,uint32(l0)+72)
O= *_i32(a,uint32(l0)+68)
f= *_i32(a,uint32(l0)+76)
if uint32(b+(O-f))<=uint32(N){goto y
}
v= *_i32(a,uint32(l0)+64)
w=Fn4328(m,v,b+(N-f-v)+4096)
a=m.M
bm=m.ExcPending
if bm!=0{goto b
}
*_i32(a,uint32(l0)+64)=w
if w==0{goto t
}
ar=w+(O-v)
*_i32(a,uint32(l0)+68)=ar
*_i32(a,uint32(l0)+72)=w+(N-v-f)+l1+c+4096
bn= *_i32(a,uint32(l0)+76)
n=ar
as=bn
z:at=b-f
if at!=0{goto A
}
B: *_i32(a,uint32(l0)+76)=b+1
au=b+(n-f)
*_i32(a,uint32(l0)+68)=au
av= *_i32(a,uint32(l0)+72)
if uint32(au+3)<=uint32(av){goto C
}
P= *_i32(a,uint32(l0)+64)
aw=av-P+4099
x=Fn4328(m,P,aw)
a=m.M
bo=m.ExcPending
if bo!=0{goto b
}
*_i32(a,uint32(l0)+64)=x
if x==0{goto s
}
*_i32(a,uint32(l0)+72)=x+aw
y=x+(n-P-f)+l1+c
D:bp=int32(*(*uint8)(unsafe.Add(a,_consts[10])))
*_u8(a,uint32(y)+2)=uint8(bp)
bq=int32(*(*uint16)(unsafe.Add(a,_consts[11])))
*_u16(a,uint32(y))=uint16(bq)
*_i32(a,uint32(l0)+68)=y+3
br= *_i32(a,uint32(l0)+44)
Fn3912(m,br,b,45)
a=m.M
bs=m.ExcPending
if bs!=0{goto b
}
goto d
l: *_i32(a,uint32(l0))=3087
I= *_i32(a,uint32(l0)+72)
J= *_i32(a,uint32(l0)+68)
j= *_i32(a,uint32(l0)+76)
if uint32(b+(J-j))<=uint32(I){goto E
}
t= *_i32(a,uint32(l0)+64)
u=Fn4328(m,t,l1+(I-j-t)+c+4096)
a=m.M
aY=m.ExcPending
if aY!=0{goto b
}
*_i32(a,uint32(l0)+64)=u
if u==0{goto u
}
ag=u+(J-t)
*_i32(a,uint32(l0)+68)=ag
*_i32(a,uint32(l0)+72)=u+(I-t-j)+l1+c+4096
aZ= *_i32(a,uint32(l0)+76)
K=ag
ah=aZ
F:ai=b-j
if ai!=0{goto G
}
H:aj=K-j
*_i32(a,uint32(l0)+68)=aj+l1+c
a0= *_i32(a,uint32(l0)+32)
k= *_i32(a,uint32(a0)+28)
*_i32(a,uint32(k)+12)=b
a1= *_i32(a,uint32(l0)+64)
ak=l1+(aj-a1)+c
*_i32(a,uint32(k)+24)=ak
a2= *_i32(a,uint32(l0)+24)
L=Fn3779(m,a2,ak+1)
a=m.M
a3=m.ExcPending
if a3!=0{goto b
}
*_i32(a,uint32(k)+20)=L
if L==0{goto I
}
al= *_i32(a,uint32(k)+24)
if al!=0{goto J
}
K:a5= *_i32(a,uint32(k)+20)
a6= *_i32(a,uint32(k)+24)
am=0
*_u8(a,uint32(a5+a6))=uint8(am)
a7=int32(*_u8(a,uint32(l0)+120))
if a7&16==am{goto L
}
M:an= *_i32(a,uint32(l0)+32)
a9=int32(*_u8(a,uint32(an)+44))
if a9&1!=0{goto N
}
ao=an
O:bc= *_i32(a,uint32(l0)+12)
bd= *_i32(a,uint32(l0)+8)
e=m.T0[bd].(func(*base.Module,int32,int32,int32)int32)(m,l0,ao,bc)
a=m.M
be=m.ExcPending
if be!=0{goto b
}
*_i32(a,uint32(l0)+32)=e
if e==0{goto P
}
l=0
*_i64(a,uint32(e)+40)=l
*_i64(a,uint32(e)+32)=l
*_i64(a,uint32(e)+24)=l
*_i64(a,uint32(e)+16)=l
*_i64(a,uint32(e)+8)=l
*_i64(a,uint32(e))=l
bg= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=bg
d=b+1
goto a
k:F= *_i32(a,uint32(l0)+72)
ac=b+1
G= *_i32(a,uint32(l0)+68)
i= *_i32(a,uint32(l0)+76)
if uint32(ac+(G-i))<=uint32(F){goto Q
}
r= *_i32(a,uint32(l0)+64)
s=Fn4328(m,r,l1+(F-i-r)+c+4097)
a=m.M
aW=m.ExcPending
if aW!=0{goto b
}
*_i32(a,uint32(l0)+64)=s
if s==0{goto v
}
ad=s+(G-r)
*_i32(a,uint32(l0)+68)=ad
*_i32(a,uint32(l0)+72)=s+(F-r-i)+l1+c+4097
aX= *_i32(a,uint32(l0)+76)
H=ad
ae=aX
R:af=b-i+1
if af!=0{goto S
}
T: *_i32(a,uint32(l0)+4)=3163
*_i32(a,uint32(l0))=3178
*_i32(a,uint32(l0)+68)=H-i+l1+c+1
d=ac
goto a
i:B= *_i32(a,uint32(l0)+72)
C= *_i32(a,uint32(l0)+68)
g= *_i32(a,uint32(l0)+76)
if uint32(b+(C-g))<=uint32(B){goto U
}
p= *_i32(a,uint32(l0)+64)
q=Fn4328(m,p,l1+(B-g-p)+c+4096)
a=m.M
aM=m.ExcPending
if aM!=0{goto b
}
*_i32(a,uint32(l0)+64)=q
if q==0{goto w
}
W=q+(C-p)
*_i32(a,uint32(l0)+68)=W
*_i32(a,uint32(l0)+72)=q+(B-p-g)+l1+c+4096
aN= *_i32(a,uint32(l0)+76)
D=W
X=aN
V:Y=b-g
if Y!=0{goto W
}
X:Z=D-g
*_i32(a,uint32(l0)+68)=Z+l1+c
aO= *_i32(a,uint32(l0)+32)
h= *_i32(a,uint32(aO)+28)
*_i32(a,uint32(h)+12)=b
aP= *_i32(a,uint32(l0)+64)
aa=l1+(Z-aP)+c
*_i32(a,uint32(h)+24)=aa
aQ= *_i32(a,uint32(l0)+24)
E=Fn3779(m,aQ,aa+1)
a=m.M
aR=m.ExcPending
if aR!=0{goto b
}
*_i32(a,uint32(h)+20)=E
if E==0{goto Y
}
ab= *_i32(a,uint32(h)+24)
if ab!=0{goto Z
}
aa:aT= *_i32(a,uint32(h)+20)
aU= *_i32(a,uint32(h)+24)
aV=0
*_u8(a,uint32(aT+aU))=uint8(aV)
*_i32(a,uint32(l0))=3123
d=b+1
goto a
U:D=C
X=g
goto V
b:return 0
W:base.MemoryCopy(m,D,X,Y)
goto X
Y: *_i32(a,uint32(l0)+124)=2
d=l2
goto a
Z:aS= *_i32(a,uint32(l0)+64)
base.MemoryCopy(m,E,aS,ab)
goto aa
Q:H=G
ae=i
goto R
S:base.MemoryCopy(m,H,ae,af)
goto T
E:K=J
ah=j
goto F
G:base.MemoryCopy(m,K,ah,ai)
goto H
I: *_i32(a,uint32(l0)+124)=2
d=l2
goto a
J:a4= *_i32(a,uint32(l0)+64)
base.MemoryCopy(m,L,a4,al)
goto K
L:Fn4163(m,l0)
a=m.M
a8=m.ExcPending
if a8!=0{goto b
}
goto M
N:Fn4164(m,l0)
a=m.M
ba=m.ExcPending
if ba!=0{goto b
}
bb= *_i32(a,uint32(l0)+32)
ao=bb
goto O
P:bf= *_i32(a,uint32(l0)+124)
if bf==0{*_i32(a,uint32(l0)+124)=1
d=l2
goto a
}
d=l2
goto a
x:ap= *_i32(a,uint32(l0)+80)
bi= *_i32(a,uint32(l0)+32)
aq= *_i32(a,uint32(bi)+28)
bj= *_i32(a,uint32(aq)+8)
if bj!=0{goto ab
}
ac:bk= *_i32(a,uint32(l0)+44)
Fn3912(m,bk,ap,16)
a=m.M
bl=m.ExcPending
if bl!=0{goto b
}
d=l2
goto a
ab: *_i32(a,uint32(aq)+12)=ap
goto ac
y:n=O
as=f
goto z
A:base.MemoryCopy(m,n,as,at)
goto B
C:y=n+(A-f)
goto D
n:T= *_i32(a,uint32(l0)+64)
aB=o+aA-T+4096
z=Fn4328(m,T,aB)
a=m.M
by=m.ExcPending
if by!=0{goto b
}
*_i32(a,uint32(l0)+64)=z
if z==0{goto r
}
*_i32(a,uint32(l0)+72)=z+aB
aC=z+(S-T)
*_i32(a,uint32(l0)+68)=aC
bz= *_i32(a,uint32(l0)+76)
aD=bz
U=aC
goto o
p:base.MemoryCopy(m,U,aD,o)
goto q
}
func Fn4260(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aI,aJ,aK,R,S,u,T,aL,U,n,aM,aN,aO,aP,V,W int32
var aQ,aR,aS,aT,aU,aV,aW,aX,aY,aZ,a0,a1,a2,a3,a4,a5 int32
var X,a6,a7,a8,Y,a9,ba,bb,j,bc,o,v,k,w,bd,be int32
var Z,bf,bg,bh,aa,ab,ac,x,y,z,bi,p,A,bj,B,C int32
var bk,D,ad,bl,bm,bn,bo,ae,af,q,bp,bq,br,ag,ah,ai int32
var aj,bs,bt,bu,bv,ak,al,am,E,F,G,bw,r,H,bx,I int32
var J,by,K,an,bz,bA,bB,bC,bD,c,bE,bF,s,bG,bH,l int32
var ao,e,L,bI,bJ,d,ap,aq,bK,bL,N,O,t,g,ar,bM int32
var bN,h,as,bO,bP,at,au,bQ,av,aw,ax,bR,bS,bT,bU,P int32
var ay,bV,bW,bX,az,bY,aA,aB,bZ,i,aC,b0,b1,b2,b3,b4 int32
var b5,aD,aE,aF,b6,b7,b8,b9,Q,ca,cb,cc,cd,ce,cf,cg int32
var ch,ci,b,f,aG,aH,cj int32
_=bI
aI=m.G0
aJ=m.G4
if aI-aJ<65536{goto p
}
aK=m.G0
m.G0=aK-32
q:R= *_i32(a,uint32(l2)+8)
S= *_i32(a,uint32(l2)+16)
u= *_i32(a,uint32(S)+8)
if u==1{goto r
}
T=0
s:if T==0{goto t
}
n=R
u:aM= *_i32(a,uint32(n)+12)
switch aM-2{case 0:goto e
case 1:goto v
default:}
d:a2=Fn4266(m,n)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if a2==0{goto w
}
a5=int32(*_u8(a,uint32(l1)+44))
if a5&1!=0{goto x
}
y:a6= *_i32(a,uint32(l2)+48)
a7=m.T0[a6].(func(*base.Module,int32,int32)int32)(m,l2,l1)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
f=a7
c:if f==0{goto q
}
aG= *_i32(a,uint32(l2)+60)
if aG!=0{goto z
}
aH=l1
A:cj=m.G0
m.G0=cj+32
return aH
p:base.Wasm_trap_unreachable()
for{}
v:V= *_i32(a,uint32(n)+4)
if uint32(V-128)<=4{goto B
}
if V!=16{goto d
}
aX=int32(*_u8(a,uint32(l1)+44))
if aX&1!=0{goto d
}
aY= *_i32(a,uint32(l1)+40)
if aY!=177{goto d
}
aZ= *_i32(a,uint32(l2)+48)
a0=m.T0[aZ].(func(*base.Module,int32,int32)int32)(m,l2,l1)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
f=a0
goto c
e:aN= *_i32(a,uint32(l2)+48)
aO=m.T0[aN].(func(*base.Module,int32,int32)int32)(m,l2,l1)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
f=aO
goto c
r:T=R
goto s
t:if u==0{goto e
}
aL= *_i32(a,uint32(S))
U= *_i32(a,uint32(aL+u<<2-4))
if U==0{goto e
}
n=U
goto u
a:return 0
B:W= *_i32(a,uint32(l1)+40)
aQ=int32(*_u8(a,uint32(l1)+44))
if aQ&1==0{goto C
}
if W!=2{goto d
}
aU= *_i32(a,uint32(l2)+48)
aV=m.T0[aU].(func(*base.Module,int32,int32)int32)(m,l2,l1)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
f=aV
goto c
C:switch W-118{case 0,9:goto d
default:}
aR= *_i32(a,uint32(l2)+48)
aS=m.T0[aR].(func(*base.Module,int32,int32)int32)(m,l2,l1)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
f=aS
goto c
h:if Y==1{goto D
}
j= *_i32(a,uint32(l1)+40)
bc=int32(*_u8(a,uint32(l1)+44))
if bc&1!=0{goto E
}
switch j-2{case 0:goto F
default:case 2:goto G
case 3:goto H
case 20,26,28,29,30,34,37,42,49,50,51,52,53,82,89,90,91,92,93,94,95,98,100,103,111,114,121,122,134,139,143,148,156,157,165,168,169,170,172,176,189,190,191,192:goto I
}
cf=Fn4301(m,l2,l1)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
b=cf
b:f=b
goto c
w:a4= *_i32(a,uint32(l1)+40)
Y=a4
goto h
x:X= *_i32(a,uint32(l1)+40)
if X!=2{Y=X
goto h
}
goto y
D:a9= *_i32(a,uint32(l2)+48)
ba=m.T0[a9].(func(*base.Module,int32,int32)int32)(m,l2,l1)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
f=ba
goto c
i:ch=Fn4300(m,l2,l1)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
b=ch
goto b
E:switch j-145{case 0:goto i
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15:goto J
case 16:goto K
default:}
if j==32{goto i
}
J:af= *_i32(a,uint32(l2)+16)
q= *_i32(a,uint32(af)+8)
if q==0{goto L
}
ag=q-1
if ag==0{goto j
}
ah= *_i32(a,uint32(af))
ai=ah+ag<<2
aj= *_i32(a,uint32(ai))
bs= *_i32(a,uint32(aj)+4)
if j!=bs{goto M
}
ak=j
al=aj
N:am=2
E=q-am
F=al
G=q<<(uint(am)%32)+ah-8
O:bw= *_i32(a,uint32(F)+4)
if ak==bw{goto P
}
if E==0{goto j
}
an= *_i32(a,uint32(G))
bz= *_i32(a,uint32(an)+12)
if bz!=2{E=E-1
F=an
G=G-4
goto O
}
j:bA= *_i32(a,uint32(l2)+48)
bB=m.T0[bA].(func(*base.Module,int32,int32)int32)(m,l2,l1)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
b=bB
goto b
K:o= *_i32(a,uint32(l2)+16)
v= *_i32(a,uint32(o))
k= *_i32(a,uint32(o)+8)
w= *_i32(a,uint32(v+k<<2-4))
bd= *_i32(a,uint32(w)+4)
if bd==161{goto Q
}
Z=k-1
if Z==0{goto f
}
Fn4265(m,l2,l1,22)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
bg= *_i32(a,uint32(v+Z<<2))
bh= *_i32(a,uint32(l1)+40)
aa=bg
ab=bh
R:ac=2
x=k<<(uint(ac)%32)+v-8
y=aa
z=k-ac
S:bi= *_i32(a,uint32(y)+4)
if ab==bi{goto T
}
if z==0{goto f
}
ad= *_i32(a,uint32(x))
bl= *_i32(a,uint32(ad)+12)
if bl!=2{x=x-4
y=ad
z=z-1
goto S
}
f:bm= *_i32(a,uint32(l2)+48)
bn=m.T0[bm].(func(*base.Module,int32,int32)int32)(m,l2,l1)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
b=bn
goto b
U:ae= *_i32(a,uint32(o)+8)
if ae==0{goto V
}
*_i32(a,uint32(o)+8)=ae-1
V:b=1
goto b
Q:be= *_i32(a,uint32(w)+12)
if be==4{goto U
}
if k!=1{aa=w
ab=161
goto R
}
goto f
T:p= *_i32(a,uint32(l2)+16)
A= *_i32(a,uint32(p)+8)
if A!=0{goto W
}
k:b=1
goto b
W:bj= *_i32(a,uint32(p))
B=bj+A<<2-4
C=A
X:bk= *_i32(a,uint32(B))
if y!=bk{goto Y
}
*_i32(a,uint32(p)+8)=C-1
goto k
Z: *_i32(a,uint32(p)+8)=D
goto k
Y:D=C-1
if D!=0{B=B-4
C=D
goto X
}
goto Z
L:bp= *_i32(a,uint32(l2)+48)
bq=m.T0[bp].(func(*base.Module,int32,int32)int32)(m,l2,l1)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
b=bq
goto b
M:Fn4265(m,l2,l1,22)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
bu= *_i32(a,uint32(l1)+40)
bv= *_i32(a,uint32(ai))
ak=bu
al=bv
goto N
P:r= *_i32(a,uint32(l2)+16)
H= *_i32(a,uint32(r)+8)
if H!=0{goto aa
}
l:b=1
goto b
aa:bx= *_i32(a,uint32(r))
I=bx+H<<2-4
J=H
ab:by= *_i32(a,uint32(I))
if F!=by{goto ac
}
*_i32(a,uint32(r)+8)=J-1
goto l
ad: *_i32(a,uint32(r)+8)=K
goto l
ac:K=J-1
if K!=0{I=I-4
J=K
goto ab
}
goto ad
I:cd=Fn4300(m,l2,l1)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
b=cd
goto b
H:Fn4265(m,l2,l1,35)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
b=1
goto b
G:ca=Fn4299(m,l2,l1)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
b=ca
goto b
F:bD=m.G0
c=bD-16
m.G0=c
bE= *_i32(a,uint32(l1)+36)
if bE!=0{goto ae
}
bR= *_i32(a,uint32(l2)+4)
bS= *_i32(a,uint32(bR)+88)
bT=Fn4152(m,l1,c+8,bS)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
P=bT
af: *_i32(a,uint32(l2)+60)=P
if P==0{goto ag
}
ah:b7= *_i32(a,uint32(l2)+60)
if b7==0{goto ai
}
aj:b8= *_i32(a,uint32(l2)+16)
*_i32(a,uint32(b8)+8)=0
b9= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(b9)+144)=3
Q=1
m:m.G0=c+16
b=Q
goto b
ae:Fn4265(m,l2,l1,2)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
s=c+8
bG= *_i32(a,uint32(l2)+4)
bH= *_i32(a,uint32(bG)+88)
l= *_i32(a,uint32(l1)+20)
ao= *_i32(a,uint32(l1)+36)
e= *_i32(a,uint32(l1)+16)
L=l-(ao+e)+ao*3
bI=Fn3788(m,s,bH,L)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
d= *_i32(a,uint32(s))
if d==0{ax=2
goto ak
}
if uint32(e)<uint32(l){goto al
}
av=d
am:aw=0
*_u8(a,uint32(av+L))=uint8(aw)
*_i32(a,uint32(s)+4)=L
ax=aw
ak:P=ax
goto af
al:if(l-e)&1==0{goto an
}
ap=e+1
aq=int32(*_u8(a,uint32(e)))
if aq!=0{goto ao
}
bK=int32(*(*uint8)(unsafe.Add(a,_consts[10])))
*_u8(a,uint32(d)+2)=uint8(bK)
bL=int32(*(*uint16)(unsafe.Add(a,_consts[11])))
*_u16(a,uint32(d))=uint16(bL)
N=ap
O=d+3
n:if e!=l-1{goto ap
}
aq:bQ= *_i32(a,uint32(s))
av=bQ
goto am
an:N=e
O=d
goto n
ao: *_u8(a,uint32(d))=uint8(aq)
N=ap
O=d+1
goto n
ap:t=N
g=O
ar:ar=int32(*_u8(a,uint32(t)))
if ar==0{goto as
}
*_u8(a,uint32(g))=uint8(ar)
h=g+1
at:as=int32(*_u8(a,uint32(t+1)))
if as!=0{goto au
}
bO=int32(*(*uint8)(unsafe.Add(a,_consts[10])))
*_u8(a,uint32(h)+2)=uint8(bO)
bP=int32(*(*uint16)(unsafe.Add(a,_consts[11])))
*_u16(a,uint32(h))=uint16(bP)
at=h+3
av:au=t+2
if au!=l{t=au
g=at
goto ar
}
goto aq
as:bM=int32(*(*uint8)(unsafe.Add(a,_consts[10])))
*_u8(a,uint32(g)+2)=uint8(bM)
bN=int32(*(*uint16)(unsafe.Add(a,_consts[11])))
*_u16(a,uint32(g))=uint16(bN)
h=g+3
goto at
au: *_u8(a,uint32(h))=uint8(as)
at=h+1
goto av
ag:ay= *_i32(a,uint32(c)+12)
if ay==0{goto aw
}
az=1
bY=int32(*_u8(a,uint32(l2)+41))
if bY!=az{goto o
}
aA= *_i32(a,uint32(c)+8)
aB=aA+ay
bZ=int32(*(*uint8)(unsafe.Add(a,_consts[11])))
i=aA
ax:aC=int32(*_u8(a,uint32(i)))
if bZ==aC{goto ay
}
b4=int32(*_u8(a,uint32(aC)+uint32(_consts[12])))
if b4!=2{goto g
}
aD=1
az:aE=i+aD
if aE!=aB{i=aE
goto ax
}
o:aF=Fn4273(m,l2,c+8)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
*_i32(a,uint32(l2)+60)=aF
if aF==0{Q=az
goto m
}
goto ah
aw:bV= *_i32(a,uint32(l2)+4)
bW= *_i32(a,uint32(bV)+88)
Fn3790(m,c+8,bW)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
Q=1
goto m
g:b5=0
*_u8(a,uint32(l2)+41)=uint8(b5)
goto o
ay:if uint32(aB-i)<3{goto g
}
b0=int32(*_u16(a,uint32(i)))
b1=int32(*(*uint16)(unsafe.Add(a,_consts[11])))
b2=int32(*_u8(a,uint32(i+2)))
b3=int32(*(*uint8)(unsafe.Add(a,_consts[10])))
if b0^b1|(b2^b3)!=0{goto g
}
aD=3
goto az
ai: *_i32(a,uint32(l2)+60)=16
goto aj
z: *_i32(a,uint32(l0)+124)=aG
aH=0
goto A
}
func Fn4573(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var D,E,ap,aq,ar,as,at,au,L,bs,bt,av,aw,ax,ay,az int32
var aA,g,h,N,b,c,d,aB,bu,p,k,bv,bw,bx,by,w int32
var aC,aD,O,bz,aE,aF,P,Q,aG,aH,i,e,aI,R,x,y int32
var bA,aJ,bB,z,S,T,U,aK,A,bC,bD,V,W,aL,bE,bF int32
var q,aM,X,Y,aN,Z,aO,aa,ab,bG,r,ac,ad,aP,ae,aQ int32
var af,ag,bH,B,l,j,f,bI,F,G,aR,aS,aT,aU,aV,aW int32
var ah,bJ,bK,aX,aY,ai,aZ,a0,a1,a2,a3,a4,aj,bL,bM,a5 int32
var a6,H,a7,bN,ak,I,J,al,a8,a9,ba,bb,bc,bd,am,bO int32
var bP,be,bf,K,bg,bh,bQ,bR,bS,an,bi,bj,bk,bl,bm,bn int32
var ao,bT,bU,bo,bp,C,bq,bV,br,bW,bX,s,t,u,v,n int32
var o int32
D= *_i32(a,uint32(l2)+4)
E= *_i32(a,uint32(l2))
if uint32(D-E)<uint32(l1){goto p
}
ax=E
ay=D
q:az= *_i32(a,uint32(l2)+8)
if az!=0{goto r
}
aA=0
s:g=l0
h=l1
N=aA
b=az
c=ax
d=ay
k:if N==0{goto t
}
if uint32(b-12363)<9{goto e
}
if b==230{goto e
}
if uint32(b-596)<150{goto e
}
if b==12791{goto e
}
if 29<uint32(b-12459){i=g
e=h
goto l
}
e:p=22927152
k=3
u:bv=int32(*_u16(a,uint32(p)))
if bv==b{goto v
}
if k==27{i=g
e=h
goto l
}
bw=int32(*_u16(a,uint32(p+4)))
if b==bw{goto w
}
bx=int32(*_u16(a,uint32(p+8)))
if bx!=b{goto x
}
w=k-1
g:if h==0{goto y
}
aC= *_i32(a,uint32(g))
aD=2
O=w+(base.B2i32(b==596)|base.B2i32(b==652)|base.B2i32(uint32(b-601)<uint32(aD)))&base.B2i32(aC==769)
bz=int32(*_u16(a,uint32(O<<(uint(aD)%32))+uint32(_consts[13])))
if aC==bz{goto z
}
aE=O
A:P=g
Q=h
aG=aE<<1+22951104
B:aH=int32(*_u16(a,uint32(aG)))
if aH!=0{l=P
j=Q
f=aH
goto h
}
i=P
e=Q
l:aI=0
if uint32(b)<=1119{x=aI
y=aI
goto f
}
R=0
if uint32(b)<12288{z=R
goto m
}
if uint32(b)<12544{x=1
y= -12288
goto f
}
if uint32(b)<19968{z=R
goto m
}
if uint32(b)<40960{x=2
y= -19968
goto f
}
if 65280<=uint32(b){goto C
}
if uint32(b-64107)<4294967204{goto n
}
x=4
y= -64015
f:bA= *_i32(a,uint32(x<<2)+uint32(_consts[14]))
aJ=1
bB=int32(*_u16(a,uint32(bA+y<<(uint(aJ)%32)+b<<(uint(aJ)%32))))
z=bB
m:if 12287<uint32(b-7680){r=z
goto c
}
if z!=0{r=z
goto c
}
S=408
T=0
D:U=S+T
aK=1
A=U>>(uint(aK)%32)
bC=int32(*_u16(a,uint32(U&2147483646<<(uint(aK)%32))+uint32(_consts[15])))
if uint32(b)<uint32(bC){goto E
}
bD=int32(*_u16(a,uint32(U<<1|2)+uint32(_consts[15])))
if uint32(b&65535)<=uint32(bD){goto F
}
V=S
W=A+1
G:if W<=V{S=V
T=W
goto D
}
q=0
i:if 42663<uint32(b-131083){r=q
goto c
}
if q!=0{r=q
goto c
}
aM=b-131072
X=302
Y=0
H:aN=X+Y
Z=int32(uint32(aN)>>1)
aO=int32(*_u16(a,uint32(aN&-2)+uint32(_consts[16])))
if aM<aO{goto I
}
if uint32(aM)<=uint32(aO){goto J
}
aa=X
ab=Z+1
K:if ab<=aa{X=aa
Y=ab
goto H
}
n:switch b-65093{case 0:ak=i
I=e
J=9022
goto j
case 1:goto L
default:}
if 191<uint32(b-63773){B=0
goto o
}
ac=6
ad=0
M:aP=ac+ad
ae=int32(uint32(aP)>>1)
aQ=int32(*_u16(a,uint32(aP&-2)+uint32(_consts[17])))
if b<aQ{goto N
}
if uint32(b)<=uint32(aQ){goto O
}
af=ac
ag=ae+1
P:if ag<=af{ac=af
ad=ag
goto M
}
B=0
o:if b==0{l=i
j=e
f=B
goto h
}
if B==0{goto Q
}
l=i
j=e
f=B
h:if 127<uint32(f){goto R
}
*_u8(a,uint32(c))=uint8(f)
s=l
t=j
u=c+1
v=d
d:g=s
h=t
N=0
c=u
d=v
goto k
a: *_i32(a,uint32(l2)+4)=o
*_i32(a,uint32(l2))=n
return
p:ap= *_i32(a,uint32(l2)+24)
aq=1
ar=D-ap-20
as=int32(uint32(ar)>>(uint(aq)%32))
if uint32(l1)<uint32(as){goto S
}
at=l1
T:au=at+ar
L=Fn11479(m,ap,aq,au,21)
a=m.M
bs=m.ExcPending
if bs!=0{goto b
}
if L==0{n=E
o=D
goto a
}
bt= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=L
av=20
aw=L+av
ax=aw+(E-bt)-av
ay=au+aw
goto q
S:at=as
goto T
b:return
U:aA=1
goto s
r: *_i32(a,uint32(l2)+8)=0
goto U
t:if h==0{n=c
o=d
goto a
}
aB=1
bu= *_i32(a,uint32(g))
g=g+4
h=h-aB
N=aB
b=bu
goto k
V: *_i32(a,uint32(l2)+8)=b
n=c
o=d
goto a
W:bS=int32(*_u16(a,uint32(int32(uint32(f)>>7)&510)+uint32(_consts[18])))
an=j+3
if uint32(d-c)<uint32(an){goto X
}
C=c
bq=d
Y:bV=143
*_u8(a,uint32(C))=uint8(bV)
br=128
bW=f|br
*_u8(a,uint32(C)+2)=uint8(bW)
bX=bS+33|br
*_u8(a,uint32(C)+1)=uint8(bX)
s=l
t=j
u=C+3
v=bq
goto d
j:al=I+2
if uint32(d-c)<uint32(al){goto Z
}
K=c
bg=d
aa:bh=128
bQ=J^bh
*_u8(a,uint32(K)+1)=uint8(bQ)
bR=int32(uint32(J)>>8)|bh
*_u8(a,uint32(K))=uint8(bR)
s=ak
t=I
u=K+2
v=bg
goto d
R:if uint32(f)<=255{goto ab
}
if 32511<uint32(f){goto W
}
ak=l
I=j
J=f
goto j
Q: *_i32(a,uint32(l2)+4)=d
*_i32(a,uint32(l2))=c
Fn4757(m,b,3350,l2)
a=m.M
bI=m.ExcPending
if bI!=0{goto b
}
F= *_i32(a,uint32(l2)+4)
G= *_i32(a,uint32(l2))
if uint32(e)<=uint32(F-G){s=i
t=e
u=G
v=F
goto d
}
aR= *_i32(a,uint32(l2)+24)
aS=1
aT=F-aR-20
aU=int32(uint32(aT)>>(uint(aS)%32))
if uint32(e)<uint32(aU){goto ac
}
aV=e
ad:aW=aV+aT
ah=Fn11479(m,aR,aS,aW,21)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto b
}
if ah==0{n=G
o=F
goto a
}
bK= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=ah
aX=20
aY=ah+aX
s=i
t=e
u=aY+(G-bK)-aX
v=aY+aW
goto d
w:w=k-2
goto g
v:w=k-3
goto g
x:by=int32(*_u16(a,uint32(p+12)))
if b==by{w=k
goto g
}
p=p+16
k=k+4
goto u
z:aF=1
P=g+4
Q=h-aF
aG=O<<(uint(aF)%32)+22927088
goto B
y:if l3==0{goto V
}
aE=w
goto A
c:if r!=0{l=i
j=e
f=r
goto h
}
goto n
C:if uint32(b)<=65509{x=3
y= -65280
goto f
}
q=R
goto i
F:aL=0
if A<aL{q=aL
goto i
}
bE=int32(*_u16(a,uint32(A<<1)+uint32(_consts[19])))
bF=int32(*_u16(a,uint32(A<<2)+uint32(_consts[15])))
q=b+bE-bF
goto i
E:V=A-1
W=T
goto G
J:bG=int32(*_u16(a,uint32(Z<<1)+uint32(_consts[20])))
r=bG
goto c
I:aa=Z-1
ab=Y
goto K
L:ak=i
I=e
J=9021
goto j
O:bH=int32(*_u16(a,uint32(ae<<1)+uint32(_consts[21])))
B=bH
goto o
N:af=ae-1
ag=ad
goto P
ac:aV=aU
goto ad
ab:ai=j+2
if uint32(d-c)<uint32(ai){goto ae
}
H=c
a7=d
af: *_u8(a,uint32(H)+1)=uint8(f)
bN=142
*_u8(a,uint32(H))=uint8(bN)
s=l
t=j
u=H+2
v=a7
goto d
ae:aZ= *_i32(a,uint32(l2)+24)
a0=1
a1=d-aZ-20
a2=int32(uint32(a1)>>(uint(a0)%32))
if uint32(ai)<uint32(a2){goto ag
}
a3=ai
ah:a4=a3+a1
aj=Fn11479(m,aZ,a0,a4,21)
a=m.M
bL=m.ExcPending
if bL!=0{goto b
}
if aj==0{n=c
o=d
goto a
}
bM= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=aj
a5=20
a6=aj+a5
H=a6+(c-bM)-a5
a7=a6+a4
goto af
ag:a3=a2
goto ah
Z:a8= *_i32(a,uint32(l2)+24)
a9=1
ba=d-a8-20
bb=int32(uint32(ba)>>(uint(a9)%32))
if uint32(al)<uint32(bb){goto ai
}
bc=al
aj:bd=bc+ba
am=Fn11479(m,a8,a9,bd,21)
a=m.M
bO=m.ExcPending
if bO!=0{goto b
}
if am==0{n=c
o=d
goto a
}
bP= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=am
be=20
bf=am+be
K=bf+(c-bP)-be
bg=bf+bd
goto aa
ai:bc=bb
goto aj
X:bi= *_i32(a,uint32(l2)+24)
bj=1
bk=d-bi-20
bl=int32(uint32(bk)>>(uint(bj)%32))
if uint32(an)<uint32(bl){goto ak
}
bm=an
al:bn=bm+bk
ao=Fn11479(m,bi,bj,bn,21)
a=m.M
bT=m.ExcPending
if bT!=0{goto b
}
if ao==0{n=c
o=d
goto a
}
bU= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=ao
bo=20
bp=ao+bo
C=bp+(c-bU)-bo
bq=bp+bn
goto Y
ak:bm=bl
goto al
}
func Fn4598(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){b:=m.M
var q,r,Q,R,S,T,U,V,z,bc,bd,W,X,Y,Z,A int32
var e,f,g,a,s,be,d,aa,ab,j,bf,bg,ac,ad,ae,bh int32
var bi,c,o,w,bj,B,x,y,af,ag,ah,ai,aj,ak,C,bk int32
var bl,al,am,an,D,ao,ap,aq,ar,as,at,E,bm,bn,au,av int32
var F,aw,bo,k,p,ax,ay,az,aA,aB,aC,G,bp,bq,aD,aE int32
var H,aF,br,aG,I,aH,aI,aJ,aK,aL,aM,J,bs,bt,aN,aO int32
var K,aP,bu,aQ,aR,aS,aT,aU,aV,L,bv,bw,aW,aX,t,N int32
var bx,by,aY,aZ,u,v,a0,a1,l,n,bz,a2,a3,a4,a5,a6 int32
var a7,a8,O,bA,bB,a9,ba,P,bb,bC,h,i int32
q= *(*int32)(unsafe.Add(b,uint32(l2)+4))
r= *(*int32)(unsafe.Add(b,uint32(l2)))
if uint32(q-r)<uint32(l1){goto i
}
if l1==0{l=r
n=q
goto j
}
Y=r
Z=q
k:A=l0
e=Y
f=Z
g=l1+1
l:a= *(*int32)(unsafe.Add(b,uint32(A)))
if uint32(a)<=1105{goto m
}
if uint32(a+-8192)<=1602{goto n
}
if uint32(a-12288)<=981{goto o
}
if uint32(a-19968)<=20903{goto p
}
if 254<uint32(a-65280){goto q
}
ac=a&255
if ac==4{goto r
}
if ac==94{goto s
}
if uint32(a-65281)<=92{goto t
}
if a&65534!=65504{goto u
}
bh=int32(*(*uint16)(unsafe.Add(b,uint32(a<<1)+uint32(_consts[22]))))
c=bh
a:o=c& -32897
w=0
if base.B2i32(base.B2i32(o==w)&base.B2i32(a!=w)==w)&base.B2i32(8352<uint32(o-128))==w{goto v
}
an= *(*int32)(unsafe.Add(b,uint32(l2)+8))
if uint32(o)<=127{goto w
}
aG=f-e
if an!=1{goto x
}
if uint32(g)<=uint32(aG){t=e
N=f
goto f
}
aQ= *(*int32)(unsafe.Add(b,uint32(l2)+24))
aR=1
aS=f-aQ-20
aT=int32(uint32(aS)>>(uint(aR)%32))
if uint32(g)<uint32(aT){goto y
}
aU=g
z:aV=aU+aS
L=Fn11479(m,aQ,aR,aV,21)
b=m.M
bv=m.ExcPending
if bv!=0{goto c
}
if L==0{h=e
i=f
goto b
}
bw= *(*int32)(unsafe.Add(b,uint32(l2)+24))
*(*int32)(unsafe.Add(b,uint32(l2)+24))=L
aW=20
aX=L+aW
t=aX+(e-bw)-aW
N=aX+aV
f:bx=c&127
*(*uint8)(unsafe.Add(b,uint32(t)+1))=uint8(bx)
by=int32(uint32(o)>>8)
*(*uint8)(unsafe.Add(b,uint32(t)))=uint8(by)
aY=t
aZ=N
A:u=aY+2
v=aZ
d:a0=1
a1=g-a0
if a1!=a0{A=A+4
e=u
f=v
g=a1
goto l
}
l=u
n=v
j:if l3==0{h=l
i=n
goto b
}
bz= *(*int32)(unsafe.Add(b,uint32(l2)+8))
if bz==0{h=l
i=n
goto b
}
if uint32(n-l)<=1{goto B
}
P=l
bb=n
C:bC=32126
*(*uint16)(unsafe.Add(b,uint32(P)))=uint16(bC)
h=P+2
i=bb
b: *(*int32)(unsafe.Add(b,uint32(l2)+4))=i
*(*int32)(unsafe.Add(b,uint32(l2)))=h
return
i:Q= *(*int32)(unsafe.Add(b,uint32(l2)+24))
R=1
S=q-Q-20
T=int32(uint32(S)>>(uint(R)%32))
if uint32(l1)<uint32(T){goto D
}
U=l1
E:V=U+S
z=Fn11479(m,Q,R,V,21)
b=m.M
bc=m.ExcPending
if bc!=0{goto c
}
if z==0{h=r
i=q
goto b
}
bd= *(*int32)(unsafe.Add(b,uint32(l2)+24))
*(*int32)(unsafe.Add(b,uint32(l2)+24))=z
W=20
X=z+W
Y=X+(r-bd)-W
Z=X+V
goto k
D:U=T
goto E
c:return
m:s=0
if a&2046==714{c=s
goto a
}
if a<=592{goto F
}
switch a-593{case 0,16:c=s
goto a
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15:goto e
default:}
if a==729{c=s
goto a
}
e:be=int32(*(*uint16)(unsafe.Add(b,uint32(a<<1)+uint32(_consts[23]))))
c=be
goto a
F:switch a-324{case 0,4:c=s
goto a
case 1,2,3:goto e
default:}
if a!=183{goto e
}
c=s
goto a
g:if uint32(a-9552)<36{c=d
goto a
}
if a==8895{c=d
goto a
}
if a==9737{c=d
goto a
}
if uint32(a-9601)<15{c=d
goto a
}
if aa==9660{c=d
goto a
}
if uint32(a-9698)<4{c=d
goto a
}
if uint32(a-9619)<3{c=d
goto a
}
bi=int32(*(*uint16)(unsafe.Add(b,uint32(a<<1)+uint32(_consts[24]))))
c=bi
goto a
h:if a==8786{c=d
goto a
}
if a==8853{c=d
goto a
}
goto g
n:if a==8213{goto G
}
d=0
if a==8481{c=d
goto a
}
if a==8457{c=d
goto a
}
if a==8453{c=d
goto a
}
if a&10223==8229{c=d
goto a
}
if a==8214{c=d
goto a
}
if a==8211{c=d
goto a
}
if a&10235==8208{c=d
goto a
}
if uint32(a-8560)<10{c=d
goto a
}
aa=a&10238
if aa==8806{c=d
goto a
}
if a<=8724{goto H
}
ab=a-8725
if 14<uint32(ab){goto h
}
if int32(1)<<(uint(ab)%32)&17409==0{goto h
}
c=d
goto a
G:c=41386
goto a
H:if 4<=uint32(a-8598){goto g
}
c=d
goto a
o:if a==12539{goto I
}
j=0
if 13055<uint32(a){c=j
goto a
}
if a==12963{c=j
goto a
}
if a==12849{c=j
goto a
}
if a==12306{c=j
goto a
}
if a&13310==12294{c=j
goto a
}
if uint32(a-12312)<41{c=j
goto a
}
if uint32(a-12443)<4{c=j
goto a
}
if uint32(a-12540)<3{c=j
goto a
}
bf=int32(*(*uint16)(unsafe.Add(b,uint32(a<<1)+uint32(_consts[25]))))
c=bf
goto a
I:c=41380
goto a
p:bg=int32(*(*uint16)(unsafe.Add(b,uint32(a<<1)+uint32(_consts[26]))))
c=bg
goto a
q:c=0
goto a
r:c=41447
goto a
s:c=41387
goto a
t:c=a-23392
goto a
u:if a==65507{goto J
}
ad=0
K:if a==65509{goto L
}
ae=ad
M:c=ae
goto a
J:ad=41982
goto K
L:ae=41892
goto M
v: *(*int32)(unsafe.Add(b,uint32(l2)+4))=f
*(*int32)(unsafe.Add(b,uint32(l2)))=e
Fn4757(m,a,3360,l2)
b=m.M
bj=m.ExcPending
if bj!=0{goto c
}
B=g-2
x= *(*int32)(unsafe.Add(b,uint32(l2)+4))
y= *(*int32)(unsafe.Add(b,uint32(l2)))
if uint32(B)<=uint32(x-y){u=y
v=x
goto d
}
af= *(*int32)(unsafe.Add(b,uint32(l2)+24))
ag=1
ah=x-af-20
ai=int32(uint32(ah)>>(uint(ag)%32))
if uint32(B)<uint32(ai){goto N
}
aj=B
O:ak=aj+ah
C=Fn11479(m,af,ag,ak,21)
b=m.M
bk=m.ExcPending
if bk!=0{goto c
}
if C==0{h=y
i=x
goto b
}
bl= *(*int32)(unsafe.Add(b,uint32(l2)+24))
*(*int32)(unsafe.Add(b,uint32(l2)+24))=C
al=20
am=C+al
u=am+(y-bl)-al
v=am+ak
goto d
N:aj=ai
goto O
w:if an!=0{goto P
}
k=e
p=f
Q:if o==126{goto R
}
*(*uint8)(unsafe.Add(b,uint32(k)))=uint8(o)
u=k+1
v=p
goto d
P:D=g+1
if uint32(f-e)<uint32(D){goto S
}
F=e
aw=f
T:bo=32126
*(*uint16)(unsafe.Add(b,uint32(F)))=uint16(bo)
*(*int32)(unsafe.Add(b,uint32(l2)+8))=0
k=F+2
p=aw
goto Q
S:ao= *(*int32)(unsafe.Add(b,uint32(l2)+24))
ap=1
aq=f-ao-20
ar=int32(uint32(aq)>>(uint(ap)%32))
if uint32(D)<uint32(ar){goto U
}
as=D
V:at=as+aq
E=Fn11479(m,ao,ap,at,21)
b=m.M
bm=m.ExcPending
if bm!=0{goto c
}
if E==0{h=e
i=f
goto b
}
bn= *(*int32)(unsafe.Add(b,uint32(l2)+24))
*(*int32)(unsafe.Add(b,uint32(l2)+24))=E
au=20
av=E+au
F=av+(e-bn)-au
aw=av+at
goto T
U:as=ar
goto V
R:if uint32(p-k)<uint32(g){goto W
}
H=k
aF=p
X:br=32382
*(*uint16)(unsafe.Add(b,uint32(H)))=uint16(br)
aY=H
aZ=aF
goto A
W:ax= *(*int32)(unsafe.Add(b,uint32(l2)+24))
ay=1
az=p-ax-20
aA=int32(uint32(az)>>(uint(ay)%32))
if uint32(g)<uint32(aA){goto Y
}
aB=g
Z:aC=aB+az
G=Fn11479(m,ax,ay,aC,21)
b=m.M
bp=m.ExcPending
if bp!=0{goto c
}
if G==0{h=k
i=p
goto b
}
bq= *(*int32)(unsafe.Add(b,uint32(l2)+24))
*(*int32)(unsafe.Add(b,uint32(l2)+24))=G
aD=20
aE=G+aD
H=aE+(k-bq)-aD
aF=aE+aC
goto X
Y:aB=aA
goto Z
x:I=g+2
if uint32(aG)<uint32(I){goto aa
}
K=e
aP=f
ab:bu=31614
*(*uint16)(unsafe.Add(b,uint32(K)))=uint16(bu)
*(*int32)(unsafe.Add(b,uint32(l2)+8))=1
t=K+2
N=aP
goto f
aa:aH= *(*int32)(unsafe.Add(b,uint32(l2)+24))
aI=1
aJ=f-aH-20
aK=int32(uint32(aJ)>>(uint(aI)%32))
if uint32(I)<uint32(aK){goto ac
}
aL=I
ad:aM=aL+aJ
J=Fn11479(m,aH,aI,aM,21)
b=m.M
bs=m.ExcPending
if bs!=0{goto c
}
if J==0{h=e
i=f
goto b
}
bt= *(*int32)(unsafe.Add(b,uint32(l2)+24))
*(*int32)(unsafe.Add(b,uint32(l2)+24))=J
aN=20
aO=J+aN
K=aO+(e-bt)-aN
aP=aO+aM
goto ab
ac:aL=aK
goto ad
y:aU=aT
goto z
B:a2= *(*int32)(unsafe.Add(b,uint32(l2)+24))
a3=1
a4=2
a5=n-a2-20
a6=int32(uint32(a5)>>(uint(a3)%32))
if uint32(a6)<=uint32(a4){goto ae
}
a7=a6
af:a8=a7+a5
O=Fn11479(m,a2,a3,a8,21)
b=m.M
bA=m.ExcPending
if bA!=0{goto c
}
if O==0{h=l
i=n
goto b
}
bB= *(*int32)(unsafe.Add(b,uint32(l2)+24))
*(*int32)(unsafe.Add(b,uint32(l2)+24))=O
a9=20
ba=O+a9
P=ba+(l-bB)-a9
bb=ba+a8
goto C
ae:a7=a4
goto af
}
func Fn4742(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var E,F,aA,aB,aC,aD,aE,aF,V,bL,bM,aG,aH,aI,aJ,v int32
var G,e,g,f,c,b,bN,aK,aL,bO,aM,j,k,aN,bP,bQ int32
var J,K,aO,aP,aQ,aR,aS,aT,W,bR,bS,aU,aV,aW,aX,X int32
var Y,aY,Z,aZ,aa,ab,ac,bT,a0,ad,ae,a1,af,a2,ag,ah int32
var ai,bU,a3,aj,ak,a4,al,a5,am,an,ao,bV,h,i,d,a6 int32
var a7,a8,l,n,o,p,q,bW,L,H,B,N,O,P,ap,a9 int32
var ba,bb,bc,bd,be,aq,bX,bY,bf,bg,Q,bh,bZ,b0,w,x int32
var r,bi,ar,R,as,bj,bk,bl,bm,bn,bo,at,b1,b2,bp,bq int32
var I,br,bs,bt,b3,b4,b5,au,S,C,av,bu,bv,bw,bx,by int32
var bz,aw,b6,b7,bA,bB,D,bC,ax,ay,b8,b9,ca,cb,cc,T int32
var U,bD,bE,bF,bG,bH,bI,az,cd,ce,bJ,bK,y,s,t,u int32
var z,A int32
E= *_i32(a,uint32(l2)+4)
F= *_i32(a,uint32(l2))
if uint32(E-F)<uint32(l1){goto n
}
if l1==0{z=F
A=E
goto e
}
aI=F
aJ=E
o:v=l0
G=l1
e=aI
g=aJ
p:f=v+4
c=G-1
b= *_i32(a,uint32(v))
if uint32(b)<=1114111{goto q
}
*_i32(a,uint32(l2)+4)=g
*_i32(a,uint32(l2))=e
Fn4757(m,b,3533,l2)
a=m.M
cc=m.ExcPending
if cc!=0{goto c
}
T= *_i32(a,uint32(l2)+4)
U= *_i32(a,uint32(l2))
if uint32(c)<=uint32(T-U){y=f
s=c
t=U
u=T
goto f
}
bD= *_i32(a,uint32(l2)+24)
bE=1
bF=T-bD-20
bG=int32(uint32(bF)>>(uint(bE)%32))
if uint32(c)<uint32(bG){goto r
}
bH=c
s:bI=bH+bF
az=Fn11479(m,bD,bE,bI,21)
a=m.M
cd=m.ExcPending
if cd!=0{goto c
}
if az==0{z=U
A=T
goto e
}
ce= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=az
bJ=20
bK=az+bJ
y=f
s=c
t=bK+(U-ce)-bJ
u=bI+bK
f:if s!=0{v=y
G=s
e=t
g=u
goto p
}
z=t
A=u
e: *_i32(a,uint32(l2)+4)=A
*_i32(a,uint32(l2))=z
return
n:aA= *_i32(a,uint32(l2)+24)
aB=1
aC=E-aA-20
aD=int32(uint32(aC)>>(uint(aB)%32))
if uint32(l1)<uint32(aD){goto t
}
aE=l1
u:aF=aE+aC
V=Fn11479(m,aA,aB,aF,21)
a=m.M
bL=m.ExcPending
if bL!=0{goto c
}
if V==0{z=F
A=E
goto e
}
bM= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=V
aG=20
aH=V+aG
aI=aH+(F-bM)-aG
aJ=aF+aH
goto o
t:aE=aD
goto u
c:return
q:if b!=35{goto v
}
aL=35
if c==0{goto w
}
bO= *_i32(a,uint32(v)+4)
if bO!=8419{N=f
O=c
P=aL
goto h
}
l=v+8
n=G-2
o= -10248
p=23252358
q=10263
d:bW=int32(*_u16(a,uint32(p)+4))
L=l
H=n
B=bW+(o+q)
x:if 127<uint32(B){goto y
}
N=L
O=H
P=B
h: *_u8(a,uint32(e))=uint8(P)
y=N
s=O
t=e+1
u=g
goto f
i:av=S+4
if uint32(g-e)<uint32(av){goto z
}
D=e
bC=g
A:ax=63
ay=128
b8=C&ax|ay
*_u8(a,uint32(D)+3)=uint8(b8)
b9=int32(uint32(C)>>6)&ax|ay
*_u8(a,uint32(D)+2)=uint8(b9)
ca=int32(uint32(C)>>12)&ax|ay
*_u8(a,uint32(D)+1)=uint8(ca)
cb=int32(uint32(C)>>18)&7|240
*_u8(a,uint32(D))=uint8(cb)
y=au
s=S
t=D+4
u=bC
goto f
k:as=ar+3
if uint32(g-e)<uint32(as){goto B
}
I=e
br=g
C:bs=63
bt=128
b3=R&bs|bt
*_u8(a,uint32(I)+2)=uint8(b3)
b4=int32(uint32(R)>>12)|224
*_u8(a,uint32(I))=uint8(b4)
b5=int32(uint32(R)>>6)&bs|bt
*_u8(a,uint32(I)+1)=uint8(b5)
y=bi
s=ar
t=I+3
u=br
goto f
g:if 65535<uint32(r){au=w
S=x
C=r
goto i
}
bi=w
ar=x
R=r
goto k
y:if 2047<uint32(B){w=L
x=H
r=B
goto g
}
ap=H+2
if uint32(g-e)<uint32(ap){goto D
}
Q=e
bh=g
E:bZ=B&63|128
*_u8(a,uint32(Q)+1)=uint8(bZ)
b0=int32(uint32(B)>>6)|192
*_u8(a,uint32(Q))=uint8(b0)
y=L
s=H
t=Q+2
u=bh
goto f
F:if uint32(d)<10529{w=h
x=i
r=b
goto g
}
if uint32(d)<10619{goto G
}
if uint32(d)<10624{w=h
x=i
r=b
goto g
}
if uint32(d)<10701{goto H
}
if uint32(d)<10905{w=h
x=i
r=b
goto g
}
if uint32(d)<10981{goto I
}
if uint32(d-11062)<4294967234{w=h
x=i
r=b
goto g
}
l=h
n=i
o= -11000
p=23252382
q=d
goto d
l:l=a6
n=a7
o= -10248
p=23252358
q=a8
goto d
m:aM=b-127464
if uint32(aM)<=18{goto J
}
aW= -10248
aX=23252358
switch b-169{case 0:l=f
n=c
o=aW
p=aX
q=10325
goto d
default:case 5:goto K
}
if uint32(b-8482)<=4471{goto L
}
if uint32(b-126980)<=1724{goto M
}
if 2488<uint32(b-1041605){L=f
H=c
B=b
goto x
}
a3=b-983040
aj=14
ak=0
N:a4=aj+ak
al=int32(uint32(a4)>>1)
a5=int32(*_u16(a,uint32(a4&-2)+uint32(_consts[27])))
if a3<a5{goto O
}
if uint32(a3)<=uint32(a5){ao=al
goto P
}
am=aj
an=al+1
Q:if an<=am{aj=am
ak=an
goto N
}
ao= -1
P:if ao<0{au=f
S=c
C=b
goto i
}
bV=int32(*_u16(a,uint32(ao<<1)+uint32(_consts[28])))
h=f
i=c
d=bV
j:if d<10153{w=h
x=i
r=b
goto g
}
if uint32(d)<10243{goto R
}
if uint32(d)<10248{w=h
x=i
r=b
goto g
}
if 10338<=uint32(d){goto F
}
a6=h
a7=i
a8=d
goto l
v:if c==0{goto m
}
if 10<=uint32(b-48){goto m
}
bN= *_i32(a,uint32(f))
if bN!=8419{N=f
O=c
P=b
goto h
}
if b==48{goto S
}
aK=b+10226
T:a6=v+8
a7=G-2
a8=aK
goto l
S:aK=10284
goto T
w:N=f
O=0
P=aL
goto h
J:if c==0{goto a
}
j= *_i32(a,uint32(v)+4)
if 19<uint32(j-127463){goto a
}
switch aM{case 0:goto U
case 1:goto V
case 2:goto W
case 3:goto X
case 4:goto Y
default:case 6:goto Z
case 7:goto aa
case 8:goto ab
case 15:goto ac
case 18:goto ad
}
a: *_i32(a,uint32(l2)+4)=g
*_i32(a,uint32(l2))=e
Fn4757(m,b,3533,l2)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto c
}
J= *_i32(a,uint32(l2)+4)
K= *_i32(a,uint32(l2))
if uint32(c)<=uint32(J-K){y=f
s=c
t=K
u=J
goto f
}
aO= *_i32(a,uint32(l2)+24)
aP=1
aQ=J-aO-20
aR=int32(uint32(aQ)>>(uint(aP)%32))
if uint32(c)<uint32(aR){goto ae
}
aS=c
af:aT=aS+aQ
W=Fn11479(m,aO,aP,aT,21)
a=m.M
bR=m.ExcPending
if bR!=0{goto c
}
if W==0{z=K
A=J
goto e
}
bS= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=W
aU=20
aV=W+aU
y=f
s=c
t=aV+(K-bS)-aU
u=aT+aV
goto f
b:aN=2
bP= *_i32(a,uint32(k<<(uint(aN)%32))+uint32(_consts[29]))
h=v+8
i=G-aN
d=bP
goto j
ad:if j!=127480{goto a
}
k=9
goto b
ac:if j!=127482{goto a
}
k=8
goto b
ab:if j!=127479{goto a
}
k=7
goto b
aa:if j!=127477{goto a
}
k=6
goto b
Z:if j!=127481{goto a
}
k=5
goto b
Y:if j!=127463{goto a
}
k=4
goto b
X:if j!=127479{goto a
}
k=3
goto b
W:if j!=127480{goto a
}
k=2
goto b
V:if j!=127466{goto a
}
k=1
goto b
U:if j!=127475{goto a
}
k=0
goto b
ae:aS=aR
goto af
K:l=f
n=c
o=aW
p=aX
q=10326
goto d
L:X=69
Y=0
ag:aY=X+Y
Z=int32(uint32(aY)>>1)
aZ=int32(*_u16(a,uint32(aY&-2)+uint32(_consts[30])))
if b<aZ{goto ah
}
if uint32(b)<=uint32(aZ){ac=Z
goto ai
}
aa=X
ab=Z+1
aj:if ab<=aa{X=aa
Y=ab
goto ag
}
ac= -1
ai:if ac<0{bi=f
ar=c
R=b
goto k
}
bT=int32(*_u16(a,uint32(ac<<1)+uint32(_consts[31])))
h=f
i=c
d=bT
goto j
ah:aa=Z-1
ab=Y
goto aj
M:a0=b-65536
ad=386
ae=0
ak:a1=ad+ae
af=int32(uint32(a1)>>1)
a2=int32(*_u16(a,uint32(a1&-2)+uint32(_consts[32])))
if a0<a2{goto al
}
if uint32(a0)<=uint32(a2){ai=af
goto am
}
ag=ad
ah=af+1
an:if ah<=ag{ad=ag
ae=ah
goto ak
}
ai= -1
am:if ai<0{au=f
S=c
C=b
goto i
}
bU=int32(*_u16(a,uint32(ai<<1)+uint32(_consts[33])))
h=f
i=c
d=bU
goto j
al:ag=af-1
ah=ae
goto an
O:am=al-1
an=ak
goto Q
R:l=h
n=i
o= -10153
p=23252352
q=d
goto d
G:l=h
n=i
o= -10529
p=23252364
q=d
goto d
H:l=h
n=i
o= -10624
p=23252370
q=d
goto d
I:l=h
n=i
o= -10905
p=23252376
q=d
goto d
D:a9= *_i32(a,uint32(l2)+24)
ba=1
bb=g-a9-20
bc=int32(uint32(bb)>>(uint(ba)%32))
if uint32(ap)<uint32(bc){goto ao
}
bd=ap
ap:be=bd+bb
aq=Fn11479(m,a9,ba,be,21)
a=m.M
bX=m.ExcPending
if bX!=0{goto c
}
if aq==0{z=e
A=g
goto e
}
bY= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=aq
bf=20
bg=aq+bf
Q=bg+(e-bY)-bf
bh=bg+be
goto E
ao:bd=bc
goto ap
B:bj= *_i32(a,uint32(l2)+24)
bk=1
bl=g-bj-20
bm=int32(uint32(bl)>>(uint(bk)%32))
if uint32(as)<uint32(bm){goto aq
}
bn=as
ar:bo=bn+bl
at=Fn11479(m,bj,bk,bo,21)
a=m.M
b1=m.ExcPending
if b1!=0{goto c
}
if at==0{z=e
A=g
goto e
}
b2= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=at
bp=20
bq=at+bp
I=bq+(e-b2)-bp
br=bq+bo
goto C
aq:bn=bm
goto ar
z:bu= *_i32(a,uint32(l2)+24)
bv=1
bw=g-bu-20
bx=int32(uint32(bw)>>(uint(bv)%32))
if uint32(av)<uint32(bx){goto as
}
by=av
at:bz=by+bw
aw=Fn11479(m,bu,bv,bz,21)
a=m.M
b6=m.ExcPending
if b6!=0{goto c
}
if aw==0{z=e
A=g
goto e
}
b7= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=aw
bA=20
bB=aw+bA
D=bB+(e-b7)-bA
bC=bB+bz
goto A
as:by=bx
goto at
r:bH=bG
goto s
}
func Fn5517(m*base.Module,l0 int32)int32{c:=m.M
var d,e,ab,ac,ad,z,k,ae,A,af,aJ,i,B,l,C,ag int32
var n,D,h,aK,o,aL,E,F,G,aM,ah,ai,aN,aj,H,ak int32
var I,p,aO,al,q,aP,J,aQ,r,K,s,aR,L,j,am,N int32
var an,ao,O,aS,ap,P,t,aT,Q,R,aq,S,T,U,ar,as int32
var f,aU,at,au,av,u,aV,aw,ax,V,v,ay,W,az,X,aA int32
var Y,Z,aa,aB,aC,g,aD,aW,aE,aF,aG,w,aX,x,y,aH int32
var a,b,aI int32
_=aM
d= *(*int32)(unsafe.Add(c,uint32(l0)+4))
*(*int32)(unsafe.Add(c,uint32(l0)+8))=d
e= *(*int32)(unsafe.Add(c,uint32(l0)+12))
ab=e-d
if ab<=1{goto j
}
k:ac=int32(*(*uint8)(unsafe.Add(c,uint32(d))))
switch ac-34{case 0:goto l
case 1,3,4,6,7,8,9,10,12,14,15,16,17,18,19,20,21,22,23,25,26,27,28,30,31,32,33,34,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66:goto m
case 2:goto n
case 5:goto o
case 11:goto p
case 13:goto q
case 24:goto r
case 29:goto s
case 35,67:goto t
default:}
if ac==0{goto b
}
m:ad=6
z=d+1
if uint32(e)<=uint32(z){a=z
b=ad
goto a
}
k=z
u:ae=int32(*(*uint8)(unsafe.Add(c,uint32(k))))
switch ae-34{case 0,2,5,11,13,24,29,35,67:goto d
case 1,3,4,6,7,8,9,10,12,14,15,16,17,18,19,20,21,22,23,25,26,27,28,30,31,32,33,34,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66:goto v
default:}
if ae==0{goto d
}
v:A=k+1
if uint32(A)<uint32(e){k=A
goto u
}
a=A
b=ad
a: *(*int32)(unsafe.Add(c,uint32(l0)+4))=a
aI=b
w:return aI
j:if uint32(e-1)<=uint32(d){aI=6
goto w
}
goto k
b:aH=1
a=d+aH
b=aH
goto a
c:if y==0{goto b
}
a=x
b=1
goto a
l:X=d+1
*(*int32)(unsafe.Add(c,uint32(l0)))=X
aA=int32(*(*uint8)(unsafe.Add(c,uint32(d)+1)))
if aA==0{goto b
}
Y=X
Z=0
aa=X
aB=aA
x:aC=aB&255
if aC!=34{goto y
}
g=aa+1
*(*int32)(unsafe.Add(c,uint32(l0)))=g
if uint32(e)<=uint32(g){goto z
}
aD=1
aW=int32(*(*uint8)(unsafe.Add(c,uint32(g))))
if aW!=34{a=g
b=aD
goto a
}
aE=g
aF=aD
aG=g
A:w=aG+1
if uint32(e)<=uint32(w){goto B
}
aX=int32(*(*uint8)(unsafe.Add(c,uint32(w))))
Y=aE
Z=aF
aa=w
aB=aX
goto x
n: *(*int32)(unsafe.Add(c,uint32(l0)))=d+1
aw=int32(*(*int8)(unsafe.Add(c,uint32(d)+1)))
if aw<0{goto e
}
switch aw&255-36{case 0:az=d
goto f
default:goto b
case 29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,59,61,62,63,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86:goto e
}
o:R=d+1
*(*int32)(unsafe.Add(c,uint32(l0)))=R
aq=int32(*(*uint8)(unsafe.Add(c,uint32(d)+1)))
if aq==0{goto b
}
S=R
T=0
U=R
ar=aq
C:as=ar&255
if as!=39{goto D
}
f=U+1
*(*int32)(unsafe.Add(c,uint32(l0)))=f
if uint32(e)<=uint32(f){goto E
}
aU=int32(*(*uint8)(unsafe.Add(c,uint32(f))))
if aU!=39{goto F
}
at=f
au=2
av=f
G:u=av+1
if uint32(e)<=uint32(u){goto H
}
aV=int32(*(*uint8)(unsafe.Add(c,uint32(u))))
S=at
T=au
U=u
ar=aV
goto C
p:aS=int32(*(*uint8)(unsafe.Add(c,uint32(d)+1)))
if aS!=45{goto b
}
ap=6
P=d+2
if uint32(e)<=uint32(P){a=P
b=ap
goto a
}
t=P
I:aT=int32(*(*uint8)(unsafe.Add(c,uint32(t))))
if aT!=10{goto J
}
a=t
b=1
goto a
q:aQ=int32(*(*uint8)(unsafe.Add(c,uint32(d)+1)))
if aQ!=42{goto b
}
r=6
K=d+2
if uint32(e)<=uint32(K){a=K
b=r
goto a
}
s=K
K:aR=int32(*(*uint8)(unsafe.Add(c,uint32(s))))
if aR!=42{ao=s
goto g
}
L=s+1
if uint32(e)<=uint32(L){a=L
b=r
goto a
}
j=L
L:am=int32(*(*uint8)(unsafe.Add(c,uint32(j))))
if am==42{goto M
}
if am!=47{ao=j
goto g
}
an=1
a=j+an
b=an
goto a
r:aN=int32(*(*uint8)(unsafe.Add(c,uint32(d)+1)))
switch aN-48{case 0,1,2,3,4,5,6,7,8,9,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,47,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66,67,68,69,70,71,72,73,74:goto N
case 10:goto O
default:goto b
}
s:G=int32(*(*uint8)(unsafe.Add(c,uint32(d)+1)))
aM=base.B2i32(G==63)
if G==63{goto P
}
ah=d+1
Q:if G==63{goto R
}
ai=3
S:a=ah
b=ai
goto a
t:af=d+1
*(*int32)(unsafe.Add(c,uint32(l0)))=af
aJ=int32(*(*uint8)(unsafe.Add(c,uint32(d)+1)))
if aJ!=39{goto b
}
i=af
B=0
T:l=6
C=i+1
if uint32(e)<=uint32(C){goto U
}
ag=C
n=i
V:D=int32(*(*uint8)(unsafe.Add(c,uint32(n)+1)))
if D!=92{goto W
}
o=n+2
if uint32(e)<=uint32(o){goto X
}
aL=int32(*(*uint8)(unsafe.Add(c,uint32(o))))
if aL!=0{E=o
goto h
}
x=i
y=B
goto c
Y:a=k
b=1
goto a
d:goto Y
U:a=C
b=l
goto a
Z:a=F
b=l
goto a
h:F=E+1
if uint32(F)<uint32(e){ag=F
n=E
goto V
}
goto Z
W:if D==0{goto aa
}
if D!=39{E=ag
goto h
}
h=n+2
*(*int32)(unsafe.Add(c,uint32(l0)))=h
if uint32(e)<=uint32(h){a=h
b=l
goto a
}
aK=int32(*(*uint8)(unsafe.Add(c,uint32(h))))
if aK!=39{a=h
b=1
goto a
}
i=h
B=3
goto T
aa:x=i
y=B
goto c
X:a=o
b=l
goto a
P:ah=d+2
goto Q
R:ai=4
goto S
ab:a=p
b=2
goto a
ac:q=H
ad:aP=int32(*(*uint8)(unsafe.Add(c,uint32(q))))
if aP==58{goto ae
}
a=q
b=1
goto a
N:ak=6
I=d+2
if uint32(e)<=uint32(I){a=I
b=ak
goto a
}
p=I
af:aO=int32(*(*uint8)(unsafe.Add(c,uint32(p))))
switch aO-48{case 0,1,2,3,4,5,6,7,8,9,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,47,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66,67,68,69,70,71,72,73,74:goto ag
default:goto ab
}
O:aj=6
H=d+2
if uint32(e)<=uint32(H){a=H
b=aj
goto a
}
goto ac
ah:a=d+ab
b=ak
goto a
ag:al=p+1
if al!=e{p=al
goto af
}
goto ah
ae:J=q+1
if uint32(J)<uint32(e){q=J
goto ad
}
a=J
b=aj
goto a
ai:a=O
b=r
goto a
g:O=ao+1
if uint32(O)<uint32(e){s=O
goto K
}
goto ai
M:N=j+1
if uint32(N)<uint32(e){j=N
goto L
}
a=N
b=r
goto a
J:Q=t+1
if uint32(Q)<uint32(e){t=Q
goto I
}
a=Q
b=ap
goto a
F:a=f
b=1
goto a
D:if as==0{x=S
y=T
goto c
}
at=S
au=T
av=U
goto G
E:a=f
b=6
goto a
H:a=u
b=6
goto a
f:a=az+2
b=5
goto a
e:ax=6
V=d+2
if uint32(e)<=uint32(V){a=V
b=ax
goto a
}
v=V
aj:ay=int32(*(*int8)(unsafe.Add(c,uint32(v))))
if ay<0{goto i
}
switch ay&255-36{case 0:default:goto b
case 12,13,14,15,16,17,18,19,20,21,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,59,61,62,63,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86:goto i
}
az=v-1
goto f
i:W=v+1
if uint32(W)<uint32(e){v=W
goto aj
}
a=W
b=ax
goto a
z:a=g
b=6
goto a
y:if aC==0{x=Y
y=Z
goto c
}
aE=Y
aF=Z
aG=aa
goto A
B:a=w
b=6
goto a
}
func Fn6433(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var k,bw,b,bx,s,by,bz,aj,bA,bB,l,t,u,bC,ak,bD int32
var bE,bF,al,am,bG,bH,an,bI,ao,v,w,n,x,ap,y,f int32
var z,aq,bJ,ar,as,d,bK,bL,g,at,bM,bN,o,bO,au,av int32
var A,B,aw,bP,ax,bQ,ay,C,az,D,bR,bS,bT,c,aA,aB int32
var aC,E,F,aD,bU,aE,bV,aF,G,aG,H,bW,I,p,aH,J int32
var K,aI,bX,aJ,bY,aK,L,aL,N,aM,aN,O,P,aO,bZ,aP int32
var b0,aQ,Q,aR,R,b1,q,aS,aT,S,T,aU,b2,aV,b3,aW int32
var U,aX,V,b4,aY,aZ,a0,W,X,a1,b5,a2,b6,a3,Y,a4 int32
var Z,a5,b7,a6,b8,b9,ca,cb,aa,ab,ac,ad,ae,cc,cd,ce int32
var cf,cg,ch,ci,cj,af,a7,ck,cl,h,a8,a9,ba,cm,ag,bb int32
var cn,co,bc,bd,cp,be,cq,bf,cr,cs,ct,cu,cv,bg,cw,cx int32
var bh,cy,bi,cz,cA,r,bj,cB,cC,i,bk,bl,bm,cD,ah,bn int32
var cE,cF,bo,cG,ai,cH,cI,cJ,cK,cL,cM,bp,cN,bq,cO,br int32
var cP,cQ,cR,cS,cT,cU,cV,cW,cX,cY,j int32
var e,cZ,bs int64
var c0,c1,bt,c2,c3,bu,c4,c5,bv float64
k=0
e=0
bw=m.G0
b=bw-112
m.G0=b
*_i64(a,uint32(b)+88)=e
*_i64(a,uint32(b)+80)=e
*_i64(a,uint32(b)+72)=e
*_i64(a,uint32(b)+64)=e
*_i64(a,uint32(b)+56)=e
*_i32(a,uint32(b)+48)=k
*_i64(a,uint32(b)+40)=e
*_i32(a,uint32(b)+28)=k
bx= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+24))=b+28
*_i32(a,uint32(b+20))=b+96
*_i32(a,uint32(b+16))=b+104
*_i32(a,uint32(b)+12)=b+32
*_i32(a,uint32(b)+8)=b+36
*_i32(a,uint32(b)+4)=b+100
*_i32(a,uint32(b))=b+108
s= -1
by=Fn11538(m,bx,9140563,b)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
if by== -1{j=s
goto c
}
aj= *_i32(a,uint32(b)+32)
bA=int32(*_u8(a,uint32(aj)+8))
switch bA-4{case 0,1:t=2
goto i
default:case 3:goto v
}
j:ak=0
Fn10898(m,ak,2,8565138,ak)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
j=s
c:m.G0=b+112
return j
a:return 0
d:x=0
ap= *_i32(a,uint32(b)+28)
if ap==x{goto w
}
f=0
z= *_i32(a,uint32(ap))
aq= *_i32(a,uint32(z)+20)
if aq==f{aa=x
ab=f
ac=f
ad=k
ae=f
goto e
}
bJ= *_i32(a,uint32(z)+16)
ar=f
as=aq
d=bJ
x:bK=int32(*_u8(a,uint32(z)+8))
if bK&4!=0{goto y
}
bL= *_i32(a,uint32(d)+24)
g=bL
at=d+32
z:bM=int32(*_u8(a,uint32(d)+8))
switch bM{case 0:goto b
default:o=d
case 10:goto A
}
B:if g==0{goto f
}
bO= *_i32(a,uint32(g)+16)
if bO!=5{goto f
}
au=g+20
av=9187542
if au==av{goto C
}
A=au
B=av
aw=5
D:bP=int32(*_u8(a,uint32(A)))
ax=int32(*_u8(a,uint32(bP)+uint32(_consts[34])))
bQ=int32(*_u8(a,uint32(B)))
ay=int32(*_u8(a,uint32(bQ)+uint32(_consts[34])))
if ax==ay{goto E
}
D=ax-ay
k:if D!=0{goto f
}
bR=Fn6431(m,o,b+56)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
if bR!= -1{goto b
}
j= -1
goto c
F:ao=1
v=ao
w=l+2
n=ao
goto d
g:an=0
Fn10898(m,an,2,8717526,an)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
j=s
goto c
G:am=2
bG= *_i32(a,uint32(u))
bH= *_i32(a,uint32(bG)+24)
if bH!=am{goto g
}
v=am
w=t+3
n=0
goto d
H:bE= *_i32(a,uint32(u))
bF= *_i32(a,uint32(bE)+16)
if bF==0{goto g
}
al=2
v=al
w=t+al
n=0
goto d
I:if uint32(l)<6{goto j
}
if l&1==0{goto F
}
goto j
i:u= *_i32(a,uint32(b)+36)
bC=int32(*_u8(a,uint32(u)+8))
switch bC-6{case 0:goto H
case 1:goto G
default:goto g
}
v:bB= *_i32(a,uint32(aj))
l= *_i32(a,uint32(bB)+24)
if l!=2{goto I
}
t=3
goto i
e:Fn6483(m,b+40,v+w+ad+ab+ae+ac+aa,9277128,9)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
cd= *_i32(a,uint32(b)+108)
ce= *_i32(a,uint32(b)+100)
Fn6525(m,b+40,cd,ce,l1,l4)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
if n==0{goto J
}
be= *_i32(a,uint32(b)+32)
cq=int32(*_u8(a,uint32(be)+8))
if cq!=7{goto h
}
bf= *_i32(a,uint32(be))
Fn6484(m,b+40,9248596,9)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
cs= *_i32(a,uint32(bf)+24)
Fn6521(m,b+40,base.I64_extend_i32_u(int32(uint32(cs)>>1)))
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
r=bf
K:bj= *_i32(a,uint32(r)+20)
if bj==0{goto l
}
cB= *_i32(a,uint32(r)+8)
cC= *_i32(a,uint32(r)+16)
i=cC
bk=bj
L:bl=int32(*_u8(a,uint32(i+8)))
switch bl{case 0:goto M
default:ah=i
bn=bl
case 10:goto N
}
O:if bn&255==5{goto P
}
c3=Fn13654(m,ah)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
bu=c3
Q:Fn6519(m,b+40,bu)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
M:bo=bk-1
if bo!=0{i=i+(32-cB<<2&16)
bk=bo
goto L
}
l:if n==0{goto R
}
S:bp= *_i32(a,uint32(b)+56)
if bp!=0{goto T
}
U:bq= *_i32(a,uint32(b)+60)
if bq!=0{goto V
}
W:br= *_i32(a,uint32(b)+64)
if br!=0{goto X
}
Y:cQ= *_i32(a,uint32(b)+84)
switch cQ-1{case 0:goto Z
case 1:goto aa
default:}
m:bs= *_i64(a,uint32(b)+72)
if bs==0{goto n
}
Fn6484(m,b+40,9187542,5)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
Fn6521(m,b+40,bs)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
cV=int32(*_u8(a,uint32(b)+80))
if cV!=1{goto n
}
Fn6484(m,b+40,9168895,3)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
n:if 0<bp+bq+br{goto ab
}
ac:cX= *_i32(a,uint32(b)+40)
*_i32(a,uint32(l2))=cX
cY= *_i32(a,uint32(b)+44)
*_i32(a,uint32(l3))=cY
j=0
goto c
w:y=0
aa=x
ab=y
ac=y
ad=k
ae=y
goto e
ad:b7=int32(*_u8(a,uint32(b)+80))
cZ= *_i64(a,uint32(b)+72)
if cZ==0{goto ae
}
a6=b7|2
af:b8= *_i32(a,uint32(b)+84)
b9= *_i32(a,uint32(b)+60)
ca= *_i32(a,uint32(b)+56)
cb= *_i32(a,uint32(b)+64)
aa=a6
ab=b9
ac=base.B2i32(b8!=0)
ad=ca
ae=cb
goto e
y:g=ar
at=d+16
goto z
b:a5=as-1
if a5!=0{ar=g
as=a5
d=at
goto x
}
goto ad
A:bN= *_i32(a,uint32(d))
o=bN+8
goto B
f:bT=int32(*_u8(a,uint32(o)+8))
if bT!=6{goto b
}
c= *_i32(a,uint32(o))
aA= *_i32(a,uint32(c)+16)
if aA==9{goto ag
}
I=aA
ah:if I!=8{q=I
goto o
}
p=c+20
aH=9183190
if p==aH{goto ai
}
J=p
K=aH
aI=8
aj:bX=int32(*_u8(a,uint32(J)))
aJ=int32(*_u8(a,uint32(bX)+uint32(_consts[34])))
bY=int32(*_u8(a,uint32(K)))
aK=int32(*_u8(a,uint32(bY)+uint32(_consts[34])))
if aJ==aK{goto ak
}
N=aJ-aK
p:if N==0{goto al
}
aM= *_i32(a,uint32(c)+16)
if aM!=8{q=aM
goto o
}
aN=9275058
if p==aN{goto am
}
O=p
P=aN
aO=8
an:bZ=int32(*_u8(a,uint32(O)))
aP=int32(*_u8(a,uint32(bZ)+uint32(_consts[34])))
b0=int32(*_u8(a,uint32(P)))
aQ=int32(*_u8(a,uint32(b0)+uint32(_consts[34])))
if aP==aQ{goto ao
}
R=aP-aQ
q:if R==0{goto ap
}
b1= *_i32(a,uint32(c)+16)
q=b1
o:if q==3{goto aq
}
aY=q
ar:if aY!=4{goto b
}
aZ=c+20
a0=9320840
if aZ==a0{goto as
}
W=aZ
X=a0
a1=4
at:b5=int32(*_u8(a,uint32(W)))
a2=int32(*_u8(a,uint32(b5)+uint32(_consts[34])))
b6=int32(*_u8(a,uint32(X)))
a3=int32(*_u8(a,uint32(b6)+uint32(_consts[34])))
if a2==a3{goto au
}
Z=a2-a3
r:if Z!=0{goto b
}
*_i32(a,uint32(b)+84)=2
goto b
C:D=0
goto k
av:D=0
goto k
E:C=1
az=aw-C
if az!=0{A=A+C
B=B+C
aw=az
goto D
}
goto av
ag:aB=c+20
aC=9310656
if aB==aC{goto aw
}
E=aB
F=aC
aD=9
ax:bU=int32(*_u8(a,uint32(E)))
aE=int32(*_u8(a,uint32(bU)+uint32(_consts[34])))
bV=int32(*_u8(a,uint32(F)))
aF=int32(*_u8(a,uint32(bV)+uint32(_consts[34])))
if aE==aF{goto ay
}
H=aE-aF
s:if H==0{goto az
}
bW= *_i32(a,uint32(c)+16)
I=bW
goto ah
aw:H=0
goto s
aA:H=0
goto s
ay:G=1
aG=aD-G
if aG!=0{E=E+G
F=F+G
aD=aG
goto ax
}
goto aA
az: *_i32(a,uint32(b)+56)=1
goto b
ai:N=0
goto p
aB:N=0
goto p
ak:L=1
aL=aI-L
if aL!=0{J=J+L
K=K+L
aI=aL
goto aj
}
goto aB
al: *_i32(a,uint32(b)+60)=1
goto b
am:R=0
goto q
aC:R=0
goto q
ao:Q=1
aR=aO-Q
if aR!=0{O=O+Q
P=P+Q
aO=aR
goto an
}
goto aC
ap: *_i32(a,uint32(b)+64)=1
goto b
aD: *_i32(a,uint32(b)+84)=1
goto b
aq:aS=c+20
aT=9320918
if aS==aT{goto aE
}
S=aS
T=aT
aU=3
aF:b2=int32(*_u8(a,uint32(S)))
aV=int32(*_u8(a,uint32(b2)+uint32(_consts[34])))
b3=int32(*_u8(a,uint32(T)))
aW=int32(*_u8(a,uint32(b3)+uint32(_consts[34])))
if aV==aW{goto aG
}
V=aV-aW
t:if V==0{goto aD
}
b4= *_i32(a,uint32(c)+16)
aY=b4
goto ar
aE:V=0
goto t
aH:V=0
goto t
aG:U=1
aX=aU-U
if aX!=0{S=S+U
T=T+U
aU=aX
goto aF
}
goto aH
as:Z=0
goto r
aI:Z=0
goto r
au:Y=1
a4=a1-Y
if a4!=0{W=W+Y
X=X+Y
a1=a4
goto at
}
goto aI
ae:a6=0
goto af
h:Fn6484(m,b+40,9205742,8)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
ai= *_i32(a,uint32(b)+32)
cH=int32(*_u8(a,uint32(ai)+8))
if cH==5{goto aJ
}
c5=Fn13654(m,ai)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
bv=c5
aK:Fn6519(m,b+40,bv)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
goto l
u:cz= *_i32(a,uint32(bi))
Fn6484(m,b+40,9174023,5)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
r=cz
goto K
aL:Fn6484(m,b+40,9234384,10)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
cv= *_i32(a,uint32(b)+36)
bg= *_i32(a,uint32(cv))
cw= *_i32(a,uint32(bg)+16)
Fn6484(m,b+40,bg+20,cw)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
bh= *_i32(a,uint32(b)+32)
cy=int32(*_u8(a,uint32(bh)+8))
if cy!=7{goto h
}
bi=bh
goto u
J:cg= *_i32(a,uint32(b)+36)
ch=int32(*_u8(a,uint32(cg)+8))
if ch!=7{goto aL
}
Fn6484(m,b+40,9197944,10)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
cj= *_i32(a,uint32(b)+36)
af= *_i32(a,uint32(cj))
a7= *_i32(a,uint32(af)+20)
if a7!=0{goto aM
}
aN:bd= *_i32(a,uint32(b)+32)
cp=int32(*_u8(a,uint32(bd)+8))
if cp==7{bi=bd
goto u
}
goto h
aM:ck= *_i32(a,uint32(af)+8)
cl= *_i32(a,uint32(af)+16)
h=cl
a8=a7
aO:a9=int32(*_u8(a,uint32(h+8)))
switch a9{case 0:goto aP
default:ag=h
bb=a9
case 10:goto aQ
}
aR:if bb&255==5{goto aS
}
c1=Fn13654(m,ag)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
bt=c1
aT:Fn6519(m,b+40,bt)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
aP:bc=a8-1
if bc!=0{h=h+(32-ck<<2&16)
a8=bc
goto aO
}
goto aN
aQ:ba= *_i32(a,uint32(h))
cm=int32(*_u8(a,uint32(ba)+16))
ag=ba+8
bb=cm
goto aR
aS:c0= *_f64(a,uint32(ag))
bt=c0
goto aT
N:bm= *_i32(a,uint32(i))
cD=int32(*_u8(a,uint32(bm)+16))
ah=bm+8
bn=cD
goto O
P:c2= *_f64(a,uint32(ah))
bu=c2
goto Q
aJ:c4= *_f64(a,uint32(ai))
bv=c4
goto aK
R:cK= *_i32(a,uint32(b)+104)
cL= *_i32(a,uint32(b)+96)
Fn6484(m,b+40,cK,cL)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
goto S
T:Fn6484(m,b+40,9310656,9)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
goto U
V:Fn6484(m,b+40,9183190,8)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
goto W
X:Fn6484(m,b+40,9275058,8)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
goto Y
aa:Fn6484(m,b+40,9320840,4)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
goto m
Z:Fn6484(m,b+40,9320918,3)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
goto m
ab: *_i32(a,uint32(l5))= -559038242
goto ac
}
func Fn7603(m*base.Module,l0 int32,l1 int32){a:=m.M
var al,am,an,f,ao,ap,B,aq,ar,C,as,at,D,au,E,av int32
var aw,F,ax,G,ay,H,i,I,az,aA,J,q,aB,aC,aD,aE int32
var c,K,d,aF,aG,L,j,N,aH,aI,O,g,aJ,aK,aL,r int32
var aM,aN,P,aO,aP,aQ,aR,aS,aT,aU,aV,s,Q,aW,aX,aY int32
var aZ,a0,R,k,S,a1,a2,T,h,a3,a4,a5,t,a6,a7,U int32
var a8,a9,ba,bb,bc,bd,be,bf,u,V,bg,bh,bi,bj,bk,W int32
var l,X,bl,bm,Y,n,Z,o,aa,bn,bo,ab,e,bp,v,bq int32
var w,x,y,br,ac,ad,ae,af,z,bs,bt,bu,bv,bw,A,bx int32
var by,ag,bz,bA,bB,bC,bD,bE,bF,bG,bH,bI,p,bJ,bK,bL int32
var bM,bN,b,bO,bP,bQ,bR,bS,bT,bU,bV,bW,bX,bY,ah,bZ int32
var b0,b1,b2,b3,b4,b5,b6,ai,b7,b8,b9,ca,cb,cc,cd,ce int32
var cf,cg,ch,aj,ak int32
_=aD
al=m.G0
am=m.G4
if al-am<65536{goto m
}
an=m.G0
f=an-32
m.G0=f
ao= *_i32(a,uint32(l0))
ap= *_i32(a,uint32(ao)+56)
if ap==0{goto n
}
o:at= *_i32(a,uint32(l0)+288)
if at==0{goto p
}
q:aw= *_i32(a,uint32(l0)+292)
if aw==0{goto r
}
s:H= *_i32(a,uint32(l1)+44)
if H!=0{goto t
}
u:q=0
v:if q==0{goto w
}
c=q
x:K= *_i32(a,uint32(l1)+12)
if K==0{goto e
}
d=K
y:aF=Fn7687(m,d,8968106)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if aF!=0{goto z
}
aZ=Fn7687(m,d,8928852)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if aZ!=0{goto A
}
bj=Fn7687(m,d,8468098)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if bj!=0{goto B
}
bM=Fn7687(m,d,8727185)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
if bM!=0{goto c
}
b=d
C:bO=Fn7687(m,b,8924213)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
if bO!=0{goto D
}
bS=Fn7687(m,b,8922949)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
if bS!=0{goto E
}
bW=Fn7687(m,b,8687675)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
if bW!=0{goto F
}
b0=Fn7687(m,b,8687779)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
if b0!=0{goto G
}
b4=Fn7687(m,b,8492641)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
if b4!=0{goto H
}
b8=Fn7687(m,b,8888280)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
if b8!=0{goto I
}
cc=Fn7687(m,b,8727187)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
if cc!=0{goto b
}
ce=Fn7687(m,b,8727185)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
if ce!=0{goto b
}
cg= *_i32(a,uint32(b)+8)
*_i32(a,uint32(f)+16)=cg
Fn13870(m,1,9151453,f+16)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
b:aj= *_i32(a,uint32(b)+24)
if aj!=0{b=aj
goto C
}
e:m.G0=f+32
return
m:base.Wasm_trap_unreachable()
for{}
n:B=Fn11440(m)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar= *_i32(a,uint32(l0))
*_i32(a,uint32(ar)+56)=B
C=0
Fn13253(m,B,C,5777,C)
a=m.M
as=m.ExcPending
if as==0{goto o
}
a:return
p:D=Fn11440(m)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
*_i32(a,uint32(l0)+288)=D
E=0
Fn13253(m,D,E,5778,E)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto q
r:F=Fn11440(m)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
*_i32(a,uint32(l0)+292)=F
G=0
Fn13253(m,F,G,5777,G)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto s
t:i=H
J:I= *_i32(a,uint32(i)+8)
if I==0{goto f
}
az=Fn37990(m,I,8994394)
a=m.M
if az!=0{goto f
}
aA= *_i32(a,uint32(i)+36)
if 0|aA==0{q=i
goto v
}
f:J= *_i32(a,uint32(i)+24)
if J!=0{i=J
goto J
}
goto u
w:aB=Fn15442(m,l1,8994394,9844351)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD=Fn15353(m,l1,9844351,0)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
c=aB
goto x
c:ak= *_i32(a,uint32(d)+24)
if ak!=0{d=ak
goto y
}
goto e
z:L= *_i32(a,uint32(d)+44)
if L!=0{goto K
}
L:g=0
M:if g==0{goto N
}
aK= *_i32(a,uint32(g)+32)
aL= *_i32(a,uint32(g)+20)
r=Fn15426(m,aK,aL)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
aN= *_i32(a,uint32(g)+12)
P= *_i32(a,uint32(aN)+40)
if r==0{goto O
}
aS=Fn15468(m,P,r)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aU= *(*int32)(unsafe.Add(a,_consts[35]))
m.T0[aU].(func(*base.Module,int32))(m,r)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
s=aS
P:Q=0
Fn7606(m,l0,Q,s,c,Q)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
aX= *(*int32)(unsafe.Add(a,_consts[35]))
m.T0[aX].(func(*base.Module,int32))(m,s)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
goto c
K:j=L
Q:N= *_i32(a,uint32(j)+8)
if N==0{goto g
}
aH=Fn37990(m,N,8734739)
a=m.M
if aH!=0{goto g
}
aI= *_i32(a,uint32(j)+36)
if 0|aI==0{g=j
goto M
}
g:O= *_i32(a,uint32(j)+24)
if O!=0{j=O
goto Q
}
goto L
N:Fn13870(m,1,8887943,0)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto c
O:aO= *_i32(a,uint32(g)+32)
aP= *_i32(a,uint32(aO)+72)
aQ=Fn15468(m,P,aP)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
s=aQ
goto P
A:R= *_i32(a,uint32(d)+44)
if R!=0{goto R
}
S:h=0
T:if h==0{goto U
}
a4= *_i32(a,uint32(h)+32)
a5= *_i32(a,uint32(h)+20)
t=Fn15426(m,a4,a5)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
a7= *_i32(a,uint32(h)+12)
U= *_i32(a,uint32(a7)+40)
if t==0{goto V
}
bc=Fn15468(m,U,t)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
be= *(*int32)(unsafe.Add(a,_consts[35]))
m.T0[be].(func(*base.Module,int32))(m,t)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
u=bc
W:V=0
Fn7606(m,l0,V,u,c,V)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
bh= *(*int32)(unsafe.Add(a,_consts[35]))
m.T0[bh].(func(*base.Module,int32))(m,u)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
goto c
R:k=R
X:S= *_i32(a,uint32(k)+8)
if S==0{goto h
}
a1=Fn37990(m,S,8734739)
a=m.M
if a1!=0{goto h
}
a2= *_i32(a,uint32(k)+36)
if 0|a2==0{h=k
goto T
}
h:T= *_i32(a,uint32(k)+24)
if T!=0{k=T
goto X
}
goto S
U:Fn13870(m,1,8887872,0)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
goto c
V:a8= *_i32(a,uint32(h)+32)
a9= *_i32(a,uint32(a8)+72)
ba=Fn15468(m,U,a9)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
u=ba
goto W
B:W= *_i32(a,uint32(d)+44)
if W!=0{goto Y
}
Z:n=0
aa:Z= *_i32(a,uint32(d)+44)
if Z!=0{goto ab
}
ac:e=0
ad:if n==0{goto d
}
if c==0{goto d
}
bp= *_i32(a,uint32(n)+12)
v= *_i32(a,uint32(bp)+40)
bq= *_i32(a,uint32(c)+12)
w= *_i32(a,uint32(bq)+40)
if v!=w{goto ae
}
af:af=0
ag:z=af
i:if z!=0{goto d
}
if e==0{goto ah
}
bs= *_i32(a,uint32(e)+12)
bt= *_i32(a,uint32(bs)+40)
*_i32(a,uint32(f))=bt
Fn13870(m,1,9574285,f)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
ai:bv= *_i32(a,uint32(e)+32)
bw= *_i32(a,uint32(e)+20)
A=Fn15426(m,bv,bw)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
by= *_i32(a,uint32(e)+12)
ag= *_i32(a,uint32(by)+40)
if A!=0{goto aj
}
bz= *_i32(a,uint32(e)+32)
bA= *_i32(a,uint32(bz)+72)
bB=Fn15468(m,ag,bA)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
p=bB
ak:Fn7606(m,l0,n,p,c,1)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
if p==0{goto c
}
bK= *(*int32)(unsafe.Add(a,_consts[35]))
m.T0[bK].(func(*base.Module,int32))(m,p)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
goto c
Y:l=W
al:X= *_i32(a,uint32(l)+8)
if X==0{goto j
}
bl=Fn37990(m,X,8994363)
a=m.M
if bl!=0{goto j
}
bm= *_i32(a,uint32(l)+36)
if 0|bm==0{n=l
goto aa
}
j:Y= *_i32(a,uint32(l)+24)
if Y!=0{l=Y
goto al
}
goto Z
ab:o=Z
am:aa= *_i32(a,uint32(o)+8)
if aa==0{goto k
}
bn=Fn37990(m,aa,8734739)
a=m.M
if bn!=0{goto k
}
bo= *_i32(a,uint32(o)+36)
if 0|bo==0{e=o
goto ad
}
k:ab= *_i32(a,uint32(o)+24)
if ab!=0{o=ab
goto am
}
goto ac
aj:bF=Fn15468(m,ag,A)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
bH= *(*int32)(unsafe.Add(a,_consts[35]))
m.T0[bH].(func(*base.Module,int32))(m,A)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
p=bF
goto ak
l:Fn7606(m,l0,n,0,c,1)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
goto c
ah:Fn13870(m,1,9574408,0)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
goto l
d:if e==0{goto l
}
goto ai
ae:if v==0{goto an
}
if w==0{goto ao
}
x=v
y=w
ap:br=int32(*_u8(a,uint32(x)))
ac=int32(*_u8(a,uint32(y)))
ad=br-ac
if ad!=0{af=ad
goto ag
}
ae=1
if ac!=0{x=x+ae
y=y+ae
goto ap
}
goto af
an:z= -1
goto i
ao:z=1
goto i
D:bQ= *_i32(a,uint32(l0))
Fn7607(m,bQ,c,b,0)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
goto b
E:bU= *_i32(a,uint32(l0))
Fn7608(m,bU,c,b,0)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
goto b
F:bY= *_i32(a,uint32(l0))
ah=0
Fn7609(m,bY,c,b,ah,ah)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
goto b
G:b2= *_i32(a,uint32(l0))
Fn7610(m,b2,c,b,0,l0)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
goto b
H:b6= *_i32(a,uint32(l0))
ai=0
Fn7611(m,b6,c,b,ai,ai)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
goto b
I:ca= *_i32(a,uint32(l0))
Fn7612(m,ca,c,b,0,l0)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
goto b
goto b
}
func Fn7606(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var ab,b,w,x,y,z,A,ac,ad,e,ae,af,ag,B,ah,ai int32
var C,aj,ak,al,am,j,an,g,ao,D,ap,aq,ar,as,at,c int32
var E,h,F,au,av,G,f,aw,k,ax,l,n,o,ay,H,I int32
var J,K,p,L,az,aA,aB,aC,aD,aE,aF,N,aG,aH,aI,aJ int32
var aK,aL,aM,aN,aO,aP,aQ,O,aR,aS,aT,aU,aV,aW,aX,aY int32
var aZ,P,i,Q,a0,a1,R,q,a2,a3,a4,a5,a6,r,a7,s int32
var t,u,a8,S,T,U,V,v,W,a9,ba,bb,bc,bd,d,X int32
var Y,Z,aa,be,bf,bg int32
_,_=a4,be
ab=m.G0
b=ab-112
m.G0=b
if l2==0{goto c
}
w=l0+8
if l2==0{goto h
}
x=Fn37997(m,l2)
a=m.M
y=0
if y<x{goto i
}
z=y
j:A=z
k:ac=Fn13251(m,w,l2,A)
a=m.M
if ac!=0{goto c
}
Fn7638(m,l0,l2)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
e=Fn7681(m,l2)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af=int32(*_u8(a,uint32(l0)+368))
if af!=0{goto l
}
m: *_i32(a,uint32(l0)+352)=0
if e!=0{goto n
}
C=Fn11471(m,l2)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak= *(*int32)(unsafe.Add(a,_consts[35]))
m.T0[ak].(func(*base.Module,int32))(m,l2)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i32(a,uint32(b)+80)=C
Fn13870(m,1,9566999,b+80)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
j=C
o:an= *_i32(a,uint32(e)+12)
g=Fn7689(m,an,9151881,0)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if g!=0{goto p
}
D=Fn11471(m,j)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *(*int32)(unsafe.Add(a,_consts[35]))
m.T0[aq].(func(*base.Module,int32))(m,j)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
Fn15366(m,e)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
*_i32(a,uint32(b)+64)=D
Fn13870(m,1,9566999,b- -64)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
c=D
q:E= *_i32(a,uint32(g)+44)
if E!=0{goto r
}
s:f=0
t:if l4!=0{goto u
}
P= *_i32(a,uint32(g)+44)
if P!=0{goto v
}
w:q=0
x:if q==0{goto y
}
if l3==0{goto z
}
a6= *_i32(a,uint32(l3)+12)
r= *_i32(a,uint32(a6)+40)
a7= *_i32(a,uint32(q)+12)
s= *_i32(a,uint32(a7)+40)
if r!=s{goto A
}
B:V=0
C:v=V
d:if v==0{goto D
}
W=Fn11471(m,c)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ba= *(*int32)(unsafe.Add(a,_consts[35]))
m.T0[ba].(func(*base.Module,int32))(m,c)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
Fn15366(m,e)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
*_i32(a,uint32(b))=W
Fn13870(m,1,9574073,b)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
d=W
b:if d==0{goto E
}
X=Fn37997(m,d)
a=m.M
Y=0
if Y<X{goto F
}
Z=Y
G:aa=Z
H: *_i32(a,uint32(b)+104)=13
*_i32(a,uint32(b)+96)=e
be=Fn13291(m,w,d,aa,b+96)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
Fn7603(m,l0,g)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
c:m.G0=b+112
return
h:A=0
goto k
i:z=x
goto j
a:return
l:ag= *_i32(a,uint32(l0)+352)
B=l0+360
Fn11245(m,ag,8688729,8678763,B)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
Fn13803(m,B)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
*_i32(a,uint32(l0)+368)=0
goto m
n:j=l2
goto o
p:c=j
goto q
r:h=E
I:F= *_i32(a,uint32(h)+8)
if F==0{goto e
}
au=Fn37990(m,F,8994394)
a=m.M
if au!=0{goto e
}
av= *_i32(a,uint32(h)+36)
if 0|av==0{f=h
goto t
}
e:G= *_i32(a,uint32(h)+24)
if G!=0{h=G
goto I
}
goto s
u:if l1!=0{goto J
}
if f==0{goto K
}
O=Fn11471(m,c)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS= *(*int32)(unsafe.Add(a,_consts[35]))
m.T0[aS].(func(*base.Module,int32))(m,c)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aU= *_i32(a,uint32(f)+12)
aV= *_i32(a,uint32(aU)+40)
aW=Fn11471(m,aV)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
Fn15366(m,e)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
*_i32(a,uint32(b)+20)=aW
*_i32(a,uint32(b)+16)=O
Fn13870(m,1,9574161,b+16)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
d=O
goto b
J:if f!=0{goto L
}
L=Fn11471(m,c)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA= *(*int32)(unsafe.Add(a,_consts[35]))
m.T0[aA].(func(*base.Module,int32))(m,c)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
Fn15366(m,e)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD= *_i32(a,uint32(l1)+12)
aE= *_i32(a,uint32(aD)+40)
*_i32(a,uint32(b)+36)=aE
*_i32(a,uint32(b)+32)=L
Fn13870(m,1,9570393,b+32)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
d=L
goto b
M:N=Fn11471(m,c)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH= *(*int32)(unsafe.Add(a,_consts[35]))
m.T0[aH].(func(*base.Module,int32))(m,c)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ= *_i32(a,uint32(f)+12)
aK= *_i32(a,uint32(aJ)+40)
aL=Fn11471(m,aK)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
Fn15366(m,e)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO= *_i32(a,uint32(l1)+12)
aP= *_i32(a,uint32(aO)+40)
*_i32(a,uint32(b)+56)=aP
*_i32(a,uint32(b)+52)=aL
*_i32(a,uint32(b)+48)=N
Fn13870(m,1,9570285,b+48)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
d=N
goto b
L:aw= *_i32(a,uint32(l1)+12)
k= *_i32(a,uint32(aw)+40)
ax= *_i32(a,uint32(f)+12)
l= *_i32(a,uint32(ax)+40)
if k!=l{goto N
}
O:K=0
P:p=K
f:if p!=0{goto M
}
d=c
goto b
N:if k==0{goto Q
}
if l==0{goto R
}
n=k
o=l
S:ay=int32(*_u8(a,uint32(n)))
H=int32(*_u8(a,uint32(o)))
I=ay-H
if I!=0{K=I
goto P
}
J=1
if H!=0{n=n+J
o=o+J
goto S
}
goto O
Q:p= -1
goto f
R:p=1
goto f
K:d=c
goto b
v:i=P
T:Q= *_i32(a,uint32(i)+8)
if Q==0{goto g
}
a0=Fn37990(m,Q,8994394)
a=m.M
if a0!=0{goto g
}
a1= *_i32(a,uint32(i)+36)
if 0|a1==0{q=i
goto x
}
g:R= *_i32(a,uint32(i)+24)
if R!=0{i=R
goto T
}
goto w
y:if l3==0{goto U
}
a2= *_i32(a,uint32(l3)+12)
a3= *_i32(a,uint32(a2)+40)
a4=Fn15442(m,g,8994394,a3)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
d=c
goto b
U:d=c
goto b
z:d=c
goto b
A:if r==0{goto V
}
if s==0{goto W
}
t=r
u=s
X:a8=int32(*_u8(a,uint32(t)))
S=int32(*_u8(a,uint32(u)))
T=a8-S
if T!=0{V=T
goto C
}
U=1
if S!=0{t=t+U
u=u+U
goto X
}
goto B
V:v= -1
goto d
W:v=1
goto d
D:d=c
goto b
E:aa=0
goto H
F:Z=X
goto G
}
func Fn8792(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,a8,b,s,ac,a9,E,ba,ad,ae,bb,af,F,bc,bd,ag int32
var O,be,ah,bf,bg,P,G,ai,aj,ak,al,am,bh,t,u,v int32
var w,bi,x,i,an,ao,bj,bk,H,bl,y,bm,bn,bo,Q,ap int32
var bp,bq,I,br,z,bs,bt,bu,J,R,S,aq,bv,bw,k,l int32
var o,bx,by,ar,as,at,au,av,A,K,bz,bA,aw,bB,ax,bC int32
var ay,bD,az,bE,aA,bF,bG,T,bH,aB,bI,aC,bJ,aD,bK,aE int32
var bL,bM,B,C,e,c,aF,bN,U,bO,bP,bQ,aG,aH,aI,aJ int32
var aK,aL,aM,aN,f,aO,aP,aQ,aR,aS,aT,aU,aV,p,aW,n int32
var L,aX,aY,N,aZ,a0,a1,a2,bR,bS,bT,D,a3,V,q,bU int32
var bV,bW,bX,bY,h,a4,W,r,bZ,b0,b1,b2,b3,j,a5,X int32
var Y,b4,b5,b6,b7,b8,d,Z,aa,a6 int32
var b9,ca,a7,ab,cb int64
_,_,_=bX,b2,b7
g=0
a8=m.G0
b=a8-65568
m.G0=b
*_i64(a,uint32(b)+uint32(_consts[36]))=268435456
base.MemoryFill(m,b+24,g,int32(65536))
s= *_i32(a,uint32(l0)+28)
if uint32(s-6)<=4294967290{goto v
}
E=l0+48
ba=int32(*_u8(a,uint32(l0)+56))
if ba!=6{goto w
}
af= *_i32(a,uint32(E))
if af!=0{F=af
goto l
}
ag=0
x:if s==1{k=g
l=g
o=g
goto g
}
O=l0- -64
be=int32(*_u8(a,uint32(l0)+72))
if be==4{goto y
}
ah=2
bf=Fn11526(m,O,b+65560,ah)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if bf!=0{goto m
}
t=9
u=O
v=ah
w=g
h:Fn11503(m,t,v,0,w,u)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
d:m.G0=b+65568
return
g:bx=Fn13254(m)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=bx
if k!=0{goto z
}
ar=13
A:cb= *_i64(a,uint32(b)+uint32(_consts[36]))
if cb==268435456{goto B
}
as=0
C:if l!=0{goto D
}
at=as
E:au=0
av=b+36
A=1
K=at
F:switch K+1{case 0:goto G
case 1:goto H
case 2:goto I
case 3:goto J
case 4:goto K
case 5:goto L
case 6:goto M
case 7:goto N
case 8:goto O
case 9:goto P
case 10:goto Q
case 11:goto R
case 12:goto S
case 13:goto T
case 14:Z=0
aa=K
goto k
default:e=255
c=K
}
c:aF=Fn14112(m,ag+20,e,b+24)
a=m.M
if aF<0{goto U
}
aG= *_i32(a,uint32(b)+28)
aH=65535
aI=aG&aH
aJ=8
aK=(aI<<(uint(aJ)%32)|int32(uint32(aI)>>(uint(aJ)%32)))&aH
aL=int32(uint32(aG)>>16)
aM=8
aN=(aL<<(uint(aM)%32)|int32(uint32(aL)>>(uint(aM)%32)))&65535
f=b+24+aF
aO= *_i32(a,uint32(b)+32)
aP=65535
aQ=aO&aP
aR=8
aS=(aQ<<(uint(aR)%32)|int32(uint32(aQ)>>(uint(aR)%32)))&aP
aT=int32(uint32(aO)>>16)
aU=8
aV=(aT<<(uint(aU)%32)|int32(uint32(aT)>>(uint(aU)%32)))&65535
if aK==0{D=av
goto n
}
p=av
aW=aK+1
V:if uint32(f)<=uint32(p){goto o
}
n=p
W:L=int32(*_u8(a,uint32(n)))
if L==0{goto X
}
if 192<=uint32(L){goto Y
}
if f-n<=L{goto o
}
aY=n+L+1
if uint32(aY)<uint32(f){n=aY
goto W
}
o:N= -1
p:if 0<=N{goto Z
}
a2=0
Fn10898(m,a2,2,9026870,a2)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
bS= *_i32(a,uint32(l1))
Fn13315(m,bS)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto d
aa:if 18446744073709486080<uint64(a7-65536){k=J
l=1
o=Q
goto g
}
Fn11511(m,2,8879551,0)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
goto d
q:aq=0
if ab==268435456{k=R
l=aq
o=S
goto g
}
if ab&-251721780==0{k=R
l=aq
o=S
goto g
}
Fn11511(m,2,8494592,0)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
goto d
e:an=l0+80
ao=Fn13254(m)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
bk=int32(*_u8(a,uint32(l0)+88))
if bk==10{goto ab
}
y=an
ac:Fn13804(m,y)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
*_i32(a,uint32(y)+8)=775
*_i32(a,uint32(y))=ao
Q=y
ad:if i==0{goto ae
}
ap=Fn13254(m)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
bq=int32(*_u8(a,uint32(i)+8))
if bq==10{goto af
}
z=i
ag:Fn13804(m,z)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
*_i32(a,uint32(z)+8)=775
*_i32(a,uint32(z))=ap
J=z
r:a7= *_i64(a,uint32(b)+uint32(_consts[36]))
if x!=0{goto aa
}
R=J
S=Q
ab=a7
goto q
ah:x=base.B2i32(am!=0)
i=G
goto e
v:ac=1
Fn11502(m,ac,5)
a=m.M
a9=m.ExcPending
if a9==0{t=ac
u=g
v=g
w=g
goto h
}
a:return
l:bc= *_i32(a,uint32(F)+16)
bd=Fn37997(m,F+20)
a=m.M
if bc==bd{ag=F
goto x
}
t=9
u=E
v=1
w=16
goto h
w:ad=1
ae=Fn11520(m,E,ad)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if ae!=0{F=ae
goto l
}
t=9
u=E
v=ad
w=16
goto h
m:if uint32(s)<=2{goto ai
}
P=0
if s==3{x=P
i=g
goto e
}
G=l0+96
if s!=5{x=P
i=G
goto e
}
ai=int32(*_u8(a,uint32(l0)+120))
if ai==3{goto aj
}
aj=2
if ai==aj{x=P
i=G
goto e
}
ak=5
al=l0+112
am=Fn11523(m,al,ak)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if am!=2{goto ah
}
t=9
u=al
v=ak
w=aj
goto h
y:b9= *_i64(a,uint32(O))
*_i64(a,uint32(b)+uint32(_consts[36]))=b9
goto m
ai:ca= *_i64(a,uint32(b)+uint32(_consts[36]))
R=g
S=g
ab=ca
goto q
aj:x=1
i=G
goto e
ak:bn=Fn11622(m,H,ao)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if bn== -1{goto d
}
Q=H+8
goto ad
ab:H= *_i32(a,uint32(an))
bl= *_i32(a,uint32(H)+24)
if bl!=0{goto ak
}
y=H+8
goto ac
ae:J=0
goto r
al:bt=Fn11622(m,I,ap)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
if bt== -1{goto d
}
J=I+8
goto r
af:I= *_i32(a,uint32(i))
br= *_i32(a,uint32(I)+24)
if br!=0{goto al
}
z=I+8
goto ag
z:ar=15
goto A
B:as=14
goto C
D:at= -1
goto E
k:a6=aa+1
if a6<ar{A=Z
K=a6
goto F
}
goto d
b:Z=A
aa=d
goto k
i:if B==0{d=C
goto b
}
e=B
c=C
goto c
G:bM= *_i32(a,uint32(b)+uint32(_consts[36]))
B=bM
C=12
goto i
T:aE=12
bL=int32(*_u8(a,uint32(b)+uint32(_consts[37])))
if bL&32==0{d=aE
goto b
}
e=257
c=aE
goto c
S:aD=11
bK=int32(*_u8(a,uint32(b)+uint32(_consts[38])))
if bK&1==0{d=aD
goto b
}
e=38
c=aD
goto c
R:aC=10
bJ=int32(*_u8(a,uint32(b)+uint32(_consts[38])))
if bJ&4==0{d=aC
goto b
}
e=35
c=aC
goto c
Q:aB=9
bI=int32(*_u8(a,uint32(b)+uint32(_consts[38])))
if bI&2==0{d=aB
goto b
}
e=33
c=aB
goto c
P:T=8
bH=int32(*_u8(a,uint32(b)+uint32(_consts[38])))
if bH&T==0{d=T
goto b
}
e=28
c=T
goto c
O:bG= *_i32(a,uint32(b)+uint32(_consts[36]))
B=int32(uint32(bG)>>11)&16
C=7
goto i
N:aA=6
bF=int32(*_u8(a,uint32(b)+uint32(_consts[37])))
if bF&64==0{d=aA
goto b
}
e=15
c=aA
goto c
M:az=5
bE=int32(*_u8(a,uint32(b)+uint32(_consts[37])))
if bE&16==0{d=az
goto b
}
e=13
c=az
goto c
L:ay=4
bD=int32(*_u8(a,uint32(b)+uint32(_consts[37])))
if bD&8==0{d=ay
goto b
}
e=12
c=ay
goto c
K:ax=3
bC=int32(*_u8(a,uint32(b)+uint32(_consts[36])))
if bC&32==0{d=ax
goto b
}
e=6
c=ax
goto c
J:aw=2
bB=int32(*_u8(a,uint32(b)+uint32(_consts[36])))
if bB&16==0{d=aw
goto b
}
e=5
c=aw
goto c
I:bA= *_i32(a,uint32(b)+uint32(_consts[36]))
B=bA&2
C=1
goto i
H:bz= *_i32(a,uint32(b)+uint32(_consts[36]))
B=bz&1
C=0
goto i
U:bN= *(*int32)(unsafe.Add(a,_consts[39]))
switch bN-1{case 0,3:Z=A
aa=c
goto k
case 1:goto am
case 2:goto an
default:}
U=9058244
s:Fn10898(m,0,2,U,0)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
bP= *_i32(a,uint32(l1))
Fn13315(m,bP)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto d
am:U=9477806
goto s
an:U=9477841
goto s
n:if aN==0{h=D
goto j
}
if uint32(f)<=uint32(D){h=D
goto j
}
a3=D
V=aN-1
ao:q=Fn8793(m,a3,f,b+24,e,A,l,b+8)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
bV=int32(*_u8(a,uint32(b)+16))
if bV==0{goto t
}
if A==0{goto t
}
bW= *_i32(a,uint32(l1))
bX=Fn13301(m,bW,b+8)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
t:if V==0{h=q
goto j
}
if q==0{h=q
goto j
}
if uint32(q)<uint32(f){a3=q
V=V-1
goto ao
}
h=q
j:if base.B2i32(k|o!=au)==0{d=c
goto b
}
if aS==0{j=h
goto f
}
if h==0{j=h
goto f
}
if uint32(f)<=uint32(h){j=h
goto f
}
a4=h
W=aS
ap:r=Fn8793(m,a4,f,b+24,255,base.B2i32(o!=au),l,b+8)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
b0=int32(*_u8(a,uint32(b)+16))
if b0!=0{goto aq
}
ar:if uint32(W)<2{j=r
goto f
}
if r==0{j=r
goto f
}
if uint32(r)<uint32(f){a4=r
W=W-1
goto ap
}
j=r
f:if k==0{d=c
goto b
}
if aV==0{d=c
goto b
}
if j==0{d=c
goto b
}
if uint32(f)<=uint32(j){d=c
goto b
}
a5=j
X=aV
as:Y=Fn8793(m,a5,f,b+24,255,1,l,b+8)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
b5=int32(*_u8(a,uint32(b)+16))
if b5!=0{goto at
}
u:if uint32(X)<2{d=c
goto b
}
if Y==0{d=c
goto b
}
if uint32(Y)<uint32(f){a5=Y
X=X-1
goto as
}
d=c
goto b
X:N=n-p+1
goto p
Y:if uint32(f)<=uint32(n+1){goto au
}
aX=n-p+2
av:N=aX
goto p
au:aX= -1
goto av
Z:aZ=p+N+4
a0=1
a1=aW-a0
if a0<a1{p=aZ
aW=a1
goto V
}
D=aZ
goto n
aq:b1= *_i32(a,uint32(o))
b2=Fn13301(m,b1,b+8)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
goto ar
at:b6= *_i32(a,uint32(k))
b7=Fn13301(m,b6,b+8)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
goto u
goto u
}
func Fn10105(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var dK,b,bJ,d,e,dL,dM,bK,dN,bL,f,dO,aP,bM,dP,dQ int32
var bN,dR,bO,g,dS,aQ,bP,aR,dT,dU,bQ,h,dV,aS,bR,bS int32
var dW,aT,H,dX,I,as,dY,bT,dZ,aU,bU,d0,aV,bV,J,bW int32
var d1,aW,K,d2,d3,bX,i,d4,aX,bY,d5,c,d6,d7,bZ,j int32
var d8,aY,b0,d9,b1,b2,ea,aZ,L,eb,N,at,ec,b3,ed,ee int32
var b4,k,ef,a0,b5,eg,eh,b6,l,ei,a1,b7,ej,b8,b9,ek int32
var a2,O,el,P,au,em,ca,en,eo,cb,n,ep,a3,cc,eq,cd int32
var ce,er,a4,Q,es,R,av,et,cf,eu,ev,cg,o,ew,a5,ch int32
var ex,ci,cj,ey,a6,S,ez,T,aw,eA,ck,eB,eC,cl,p,eD int32
var a7,cm,eE,cn,co,eF,a8,U,eG,V,ax,eH,cp,eI,eJ,cq int32
var q,eK,a9,cr,eL,cs,ct,eM,ba,W,eN,X,ay,eO,cu,eP int32
var eQ,cv,r,eR,bb,cw,eS,cx,eT,bc,eU,eV,Y,az,eW,cy int32
var eX,eY,cz,s,eZ,bd,cA,e0,cB,e1,be,e2,e3,Z,aA,e4 int32
var cC,e5,e6,cD,t,e7,bf,cE,e8,cF,e9,bg,fa,fb,aa,aB int32
var fc,cG,fd,fe,cH,u,ff,bh,cI,fg,cJ,cK,fh,bi,ab,fi int32
var ac,aC,fj,cL,fk,fl,cM,v,fm,bj,cN,fn,cO,cP,fo,bk int32
var ad,fp,ae,aD,fq,cQ,fr,fs,cR,w,ft,bl,cS,fu,cT,cU int32
var fv,bm,af,fw,ag,aE,fx,cV,fy,fz,cW,x,fA,bn,cX,fB int32
var cY,cZ,fC,bo,ah,fD,ai,aF,fE,c0,fF,fG,c1,y,fH,bp int32
var c2,fI,c3,fJ,bq,fK,fL,aj,aG,fM,c4,fN,fO,c5,z,fP int32
var br,c6,fQ,c7,fR,bs,fS,fT,ak,aH,fU,c8,fV,fW,c9,A int32
var fX,bt,da,fY,db,fZ,bu,f0,f1,al,aI,f2,dc,f3,f4,dd int32
var B,f5,bv,de,f6,df,f7,bw,f8,f9,am,aJ,ga,dg,gb,gc int32
var dh,C,gd,bx,di,ge,dj,gf,by,gg,gh,an,aK,gi,dk,gj int32
var gk,dl,D,gl,bz,dm,gm,dn,gn,bA,gp,gq,ao,aL,gr,do int32
var gs,gt,dp,E,gu,bB,dq,aM,gv,gw,bC,gx,gy,ap,aN,gz int32
var dr,gA,gB,ds,F,gC,bD,dt,du,bE,dv,gD,dw,dx,dy,bF int32
var gE,bG,aq,gF,ar,aO,gG,dz,gH,gI,gJ,gK,dA,bH,dB,gL int32
var dC,dD,dE,dF,dG,G,gM,bI,dH int32
var dI,dJ int64
dK=m.G0
b=dK-176
m.G0=b
bJ= *_i32(a,uint32(l2)+52)
if bJ==0{goto L
}
J= *_i32(a,uint32(l1)+8)
bW= *_i32(a,uint32(bJ)+8)
d1=Fn37997(m,bW)
a=m.M
aW=d1+1
K=Fn38022(m,aW)
a=m.M
if K==0{goto c
}
if aW==0{goto c
}
base.MemoryCopy(m,K,bW,aW)
c:d2= *_i32(a,uint32(l0))
d3=Fn37997(m,K)
a=m.M
bX=0
i=Fn38022(m,20)
a=m.M
*_i32(a,uint32(i)+4)=12
*_i32(a,uint32(i))=8935998
d4=Fn9952(m,K,d3)
a=m.M
*_i32(a,uint32(i)+16)=bX
*_i32(a,uint32(i)+12)=bX
*_i32(a,uint32(i)+8)=d4
Fn38023(m,K)
a=m.M
aX=d2+8
M:bY= *_i32(a,uint32(aX))
if bY!=0{aX=bY+12
goto M
}
*_i32(a,uint32(aX))=i
d5= *_i32(a,uint32(l2)+52)
c= *_i32(a,uint32(d5)+8)
d6=Fn37990(m,c,8596713)
a=m.M
if d6==0{goto N
}
d9=Fn37990(m,c,8588080)
a=m.M
if d9==0{goto O
}
eg=Fn37990(m,c,8856037)
a=m.M
if eg==0{goto P
}
ej=Fn37990(m,c,8857443)
a=m.M
if ej==0{goto Q
}
eq=Fn37990(m,c,8936119)
a=m.M
if eq==0{goto R
}
ex=Fn37990(m,c,8600428)
a=m.M
if ex==0{goto S
}
eE=Fn37990(m,c,8564021)
a=m.M
if eE==0{goto T
}
eL=Fn37990(m,c,8740679)
a=m.M
if eL==0{goto U
}
eS=Fn37990(m,c,8761203)
a=m.M
if eS==0{goto V
}
e0=Fn37990(m,c,9143167)
a=m.M
if e0==0{goto W
}
e8=Fn37990(m,c,8822256)
a=m.M
if e8==0{goto X
}
fg=Fn37990(m,c,8740599)
a=m.M
if fg==0{goto Y
}
fn=Fn37990(m,c,8576643)
a=m.M
if fn==0{goto Z
}
fu=Fn37990(m,c,9108416)
a=m.M
if fu==0{goto aa
}
fB=Fn37990(m,c,8778424)
a=m.M
if fB==0{goto ab
}
fI=Fn37990(m,c,8765447)
a=m.M
if fI==0{goto ac
}
fQ=Fn37990(m,c,8593720)
a=m.M
if fQ==0{goto ad
}
fY=Fn37990(m,c,8807073)
a=m.M
if fY==0{goto ae
}
f6=Fn37990(m,c,8534818)
a=m.M
if f6==0{goto af
}
ge=Fn37990(m,c,8571153)
a=m.M
if ge==0{goto ag
}
gm=Fn37990(m,c,8880439)
a=m.M
if gm==0{goto ah
}
aM= *_i32(a,uint32(l0))
gv=Fn37990(m,c,8880491)
a=m.M
if gv==0{goto ai
}
du= *(*int32)(unsafe.Add(a,_consts[40]))
if du!=0{goto aj
}
ak:dy=0
al:if dy!=0{goto am
}
bF=9436744
an:gE=Fn37997(m,bF)
a=m.M
bG=gE+1
aq=Fn38022(m,bG)
a=m.M
if aq==0{goto d
}
if bG==0{goto d
}
base.MemoryCopy(m,aq,bF,bG)
d:gF=Fn37997(m,aq)
a=m.M
ar=Fn38022(m,16)
a=m.M
*_i64(a,uint32(ar)+4)=1
aO= *_i32(a,uint32(aM)+4)
if aO!=0{goto ao
}
ap: *_i32(a,uint32(ar)+12)=gF
*_i32(a,uint32(ar))=aq
*_i32(a,uint32(aM)+4)=ar
gH=Fn38006(m,aq,9357596)
a=m.M
if gH!=0{goto aq
}
ar:gI= *_i32(a,uint32(l0))
gJ= *_i32(a,uint32(l2)+52)
gK= *_i32(a,uint32(gJ)+8)
dA= *(*int32)(unsafe.Add(a,_consts[40]))
if dA!=0{goto as
}
at:dE=0
au:if dE!=0{goto av
}
dF=9436744
aw:dG=0
G=Fn38022(m,20)
a=m.M
*_i32(a,uint32(G)+4)=9
*_i32(a,uint32(G))=9033076
gM=Fn9952(m,dF,1)
a=m.M
*_i32(a,uint32(G)+16)=dG
*_i32(a,uint32(G)+12)=dG
*_i32(a,uint32(G)+8)=gM
bI=gI+8
ax:dH= *_i32(a,uint32(bI))
if dH!=0{bI=dH+12
goto ax
}
*_i32(a,uint32(bI))=G
a:m.G0=b+176
return
L:d=Fn38022(m,24)
a=m.M
dI=0
*_i64(a,uint32(d)+4)=dI
*_i32(a,uint32(d))=8649546
*_i64(a,uint32(d)+12)=dI
*_i32(a,uint32(d)+20)=0
e=Fn38022(m,24)
a=m.M
dJ=0
*_i64(a,uint32(e)+4)=dJ
*_i32(a,uint32(e))=8965495
*_i64(a,uint32(e)+12)=dJ
*_i32(a,uint32(e)+20)=0
dL= *_i32(a,uint32(l0))
dM= *(*int32)(unsafe.Add(a,_consts[41]))
bK= *_i32(a,uint32(dM<<2)+uint32(_consts[42]))
dN=Fn37997(m,bK)
a=m.M
bL=0
f=Fn38022(m,20)
a=m.M
*_i32(a,uint32(f)+4)=6
*_i32(a,uint32(f))=8530283
dO=Fn9952(m,bK,dN)
a=m.M
*_i32(a,uint32(f)+16)=bL
*_i32(a,uint32(f)+12)=bL
*_i32(a,uint32(f)+8)=dO
aP=dL+8
ay:bM= *_i32(a,uint32(aP))
if bM!=0{aP=bM+12
goto ay
}
*_i32(a,uint32(aP))=f
dP= *_i32(a,uint32(l0))
dQ= *(*int32)(unsafe.Add(a,_consts[43]))
bN= *_i32(a,uint32(dQ<<2)+uint32(_consts[44]))
dR=Fn37997(m,bN)
a=m.M
bO=0
g=Fn38022(m,20)
a=m.M
*_i32(a,uint32(g)+4)=6
*_i32(a,uint32(g))=8711517
dS=Fn9952(m,bN,dR)
a=m.M
*_i32(a,uint32(g)+16)=bO
*_i32(a,uint32(g)+12)=bO
*_i32(a,uint32(g)+8)=dS
aQ=dP+8
az:bP= *_i32(a,uint32(aQ))
if bP!=0{aQ=bP+12
goto az
}
*_i32(a,uint32(aQ))=g
*_i32(a,uint32(b))=3
aR=Fn9949(m,8447544,b)
a=m.M
dT=m.ExcPending
if dT!=0{goto b
}
dU=Fn37997(m,aR)
a=m.M
bQ=0
h=Fn38022(m,20)
a=m.M
*_i32(a,uint32(h)+4)=4
*_i32(a,uint32(h))=8984818
dV=Fn9952(m,aR,dU)
a=m.M
*_i32(a,uint32(h)+16)=bQ
*_i32(a,uint32(h)+12)=bQ
*_i32(a,uint32(h)+8)=dV
Fn38023(m,aR)
a=m.M
aS=d+8
aA:bR= *_i32(a,uint32(aS))
if bR!=0{aS=bR+12
goto aA
}
*_i32(a,uint32(aS))=h
bS=8561648
dW=Fn37997(m,bS)
a=m.M
aT=dW+1
H=Fn38022(m,aT)
a=m.M
if H==0{goto e
}
if aT==0{goto e
}
base.MemoryCopy(m,H,bS,aT)
e:dX=Fn37997(m,H)
a=m.M
I=Fn38022(m,16)
a=m.M
*_i64(a,uint32(I)+4)=1
as= *_i32(a,uint32(e)+4)
if as!=0{goto aB
}
aC: *_i32(a,uint32(I)+12)=dX
*_i32(a,uint32(I))=H
*_i32(a,uint32(e)+4)=I
dZ=Fn38006(m,H,9357596)
a=m.M
if dZ!=0{goto aD
}
aE:aU=d+12
aF:bU= *_i32(a,uint32(aU))
if bU!=0{aU=bU+16
goto aF
}
*_i32(a,uint32(aU))=e
d0= *_i32(a,uint32(l0))
aV=d0+12
aG:bV= *_i32(a,uint32(aV))
if bV!=0{aV=bV+16
goto aG
}
*_i32(a,uint32(aV))=d
goto a
b:return
aB:dY= *_i32(a,uint32(as)+4)
if dY==0{goto f
}
bT= *_i32(a,uint32(as))
if bT==0{goto f
}
Fn38023(m,bT)
a=m.M
f:Fn38023(m,as)
a=m.M
goto aC
aD: *_i32(a,uint32(I)+8)=1
goto aE
N:d7= *_i32(a,uint32(l0))
bZ=0
j=Fn38022(m,20)
a=m.M
*_i32(a,uint32(j)+4)=9
*_i32(a,uint32(j))=9033076
d8=Fn9952(m,9436744,1)
a=m.M
*_i32(a,uint32(j)+16)=bZ
*_i32(a,uint32(j)+12)=bZ
*_i32(a,uint32(j)+8)=d8
aY=d7+8
aH:b0= *_i32(a,uint32(aY))
if b0!=0{aY=b0+12
goto aH
}
*_i32(a,uint32(aY))=j
goto a
O:b1= *_i32(a,uint32(l0))
b2=8715397
ea=Fn37997(m,b2)
a=m.M
aZ=ea+1
L=Fn38022(m,aZ)
a=m.M
if L==0{goto g
}
if aZ==0{goto g
}
base.MemoryCopy(m,L,b2,aZ)
g:eb=Fn37997(m,L)
a=m.M
N=Fn38022(m,16)
a=m.M
*_i64(a,uint32(N)+4)=1
at= *_i32(a,uint32(b1)+4)
if at!=0{goto aI
}
aJ: *_i32(a,uint32(N)+12)=eb
*_i32(a,uint32(N))=L
*_i32(a,uint32(b1)+4)=N
ed=Fn38006(m,L,9357596)
a=m.M
if ed!=0{goto aK
}
aL:ee= *_i32(a,uint32(l0))
b4=0
k=Fn38022(m,20)
a=m.M
*_i32(a,uint32(k)+4)=9
*_i32(a,uint32(k))=9033076
ef=Fn9952(m,9426750,1)
a=m.M
*_i32(a,uint32(k)+16)=b4
*_i32(a,uint32(k)+12)=b4
*_i32(a,uint32(k)+8)=ef
a0=ee+8
aM:b5= *_i32(a,uint32(a0))
if b5!=0{a0=b5+12
goto aM
}
*_i32(a,uint32(a0))=k
goto a
aI:ec= *_i32(a,uint32(at)+4)
if ec==0{goto h
}
b3= *_i32(a,uint32(at))
if b3==0{goto h
}
Fn38023(m,b3)
a=m.M
h:Fn38023(m,at)
a=m.M
goto aJ
aK: *_i32(a,uint32(N)+8)=1
goto aL
P:eh= *_i32(a,uint32(l0))
b6=0
l=Fn38022(m,20)
a=m.M
*_i32(a,uint32(l)+4)=9
*_i32(a,uint32(l))=9033076
ei=Fn9952(m,9436744,1)
a=m.M
*_i32(a,uint32(l)+16)=b6
*_i32(a,uint32(l)+12)=b6
*_i32(a,uint32(l)+8)=ei
a1=eh+8
aN:b7= *_i32(a,uint32(a1))
if b7!=0{a1=b7+12
goto aN
}
*_i32(a,uint32(a1))=l
goto a
Q:b8= *_i32(a,uint32(l0))
b9=9425708
ek=Fn37997(m,b9)
a=m.M
a2=ek+1
O=Fn38022(m,a2)
a=m.M
if O==0{goto i
}
if a2==0{goto i
}
base.MemoryCopy(m,O,b9,a2)
i:el=Fn37997(m,O)
a=m.M
P=Fn38022(m,16)
a=m.M
*_i64(a,uint32(P)+4)=1
au= *_i32(a,uint32(b8)+4)
if au!=0{goto aO
}
aP: *_i32(a,uint32(P)+12)=el
*_i32(a,uint32(P))=O
*_i32(a,uint32(b8)+4)=P
en=Fn38006(m,O,9357596)
a=m.M
if en!=0{goto aQ
}
aR:eo= *_i32(a,uint32(l0))
cb=0
n=Fn38022(m,20)
a=m.M
*_i32(a,uint32(n)+4)=9
*_i32(a,uint32(n))=9033076
ep=Fn9952(m,9426750,1)
a=m.M
*_i32(a,uint32(n)+16)=cb
*_i32(a,uint32(n)+12)=cb
*_i32(a,uint32(n)+8)=ep
a3=eo+8
aS:cc= *_i32(a,uint32(a3))
if cc!=0{a3=cc+12
goto aS
}
*_i32(a,uint32(a3))=n
goto a
aO:em= *_i32(a,uint32(au)+4)
if em==0{goto j
}
ca= *_i32(a,uint32(au))
if ca==0{goto j
}
Fn38023(m,ca)
a=m.M
j:Fn38023(m,au)
a=m.M
goto aP
aQ: *_i32(a,uint32(P)+8)=1
goto aR
R:cd= *_i32(a,uint32(l0))
ce=9240020
er=Fn37997(m,ce)
a=m.M
a4=er+1
Q=Fn38022(m,a4)
a=m.M
if Q==0{goto k
}
if a4==0{goto k
}
base.MemoryCopy(m,Q,ce,a4)
k:es=Fn37997(m,Q)
a=m.M
R=Fn38022(m,16)
a=m.M
*_i64(a,uint32(R)+4)=1
av= *_i32(a,uint32(cd)+4)
if av!=0{goto aT
}
aU: *_i32(a,uint32(R)+12)=es
*_i32(a,uint32(R))=Q
*_i32(a,uint32(cd)+4)=R
eu=Fn38006(m,Q,9357596)
a=m.M
if eu!=0{goto aV
}
aW:ev= *_i32(a,uint32(l0))
cg=0
o=Fn38022(m,20)
a=m.M
*_i32(a,uint32(o)+4)=9
*_i32(a,uint32(o))=9033076
ew=Fn9952(m,9426750,1)
a=m.M
*_i32(a,uint32(o)+16)=cg
*_i32(a,uint32(o)+12)=cg
*_i32(a,uint32(o)+8)=ew
a5=ev+8
aX:ch= *_i32(a,uint32(a5))
if ch!=0{a5=ch+12
goto aX
}
*_i32(a,uint32(a5))=o
goto a
aT:et= *_i32(a,uint32(av)+4)
if et==0{goto l
}
cf= *_i32(a,uint32(av))
if cf==0{goto l
}
Fn38023(m,cf)
a=m.M
l:Fn38023(m,av)
a=m.M
goto aU
aV: *_i32(a,uint32(R)+8)=1
goto aW
S:ci= *_i32(a,uint32(l0))
cj=9436744
ey=Fn37997(m,cj)
a=m.M
a6=ey+1
S=Fn38022(m,a6)
a=m.M
if S==0{goto m
}
if a6==0{goto m
}
base.MemoryCopy(m,S,cj,a6)
m:ez=Fn37997(m,S)
a=m.M
T=Fn38022(m,16)
a=m.M
*_i64(a,uint32(T)+4)=1
aw= *_i32(a,uint32(ci)+4)
if aw!=0{goto aY
}
aZ: *_i32(a,uint32(T)+12)=ez
*_i32(a,uint32(T))=S
*_i32(a,uint32(ci)+4)=T
eB=Fn38006(m,S,9357596)
a=m.M
if eB!=0{goto a0
}
a1:eC= *_i32(a,uint32(l0))
cl=0
p=Fn38022(m,20)
a=m.M
*_i32(a,uint32(p)+4)=9
*_i32(a,uint32(p))=9033076
eD=Fn9952(m,9426750,1)
a=m.M
*_i32(a,uint32(p)+16)=cl
*_i32(a,uint32(p)+12)=cl
*_i32(a,uint32(p)+8)=eD
a7=eC+8
a2:cm= *_i32(a,uint32(a7))
if cm!=0{a7=cm+12
goto a2
}
*_i32(a,uint32(a7))=p
goto a
aY:eA= *_i32(a,uint32(aw)+4)
if eA==0{goto n
}
ck= *_i32(a,uint32(aw))
if ck==0{goto n
}
Fn38023(m,ck)
a=m.M
n:Fn38023(m,aw)
a=m.M
goto aZ
a0: *_i32(a,uint32(T)+8)=1
goto a1
T:cn= *_i32(a,uint32(l0))
co=9436744
eF=Fn37997(m,co)
a=m.M
a8=eF+1
U=Fn38022(m,a8)
a=m.M
if U==0{goto o
}
if a8==0{goto o
}
base.MemoryCopy(m,U,co,a8)
o:eG=Fn37997(m,U)
a=m.M
V=Fn38022(m,16)
a=m.M
*_i64(a,uint32(V)+4)=1
ax= *_i32(a,uint32(cn)+4)
if ax!=0{goto a3
}
a4: *_i32(a,uint32(V)+12)=eG
*_i32(a,uint32(V))=U
*_i32(a,uint32(cn)+4)=V
eI=Fn38006(m,U,9357596)
a=m.M
if eI!=0{goto a5
}
a6:eJ= *_i32(a,uint32(l0))
cq=0
q=Fn38022(m,20)
a=m.M
*_i32(a,uint32(q)+4)=9
*_i32(a,uint32(q))=9033076
eK=Fn9952(m,9426750,1)
a=m.M
*_i32(a,uint32(q)+16)=cq
*_i32(a,uint32(q)+12)=cq
*_i32(a,uint32(q)+8)=eK
a9=eJ+8
a7:cr= *_i32(a,uint32(a9))
if cr!=0{a9=cr+12
goto a7
}
*_i32(a,uint32(a9))=q
goto a
a3:eH= *_i32(a,uint32(ax)+4)
if eH==0{goto p
}
cp= *_i32(a,uint32(ax))
if cp==0{goto p
}
Fn38023(m,cp)
a=m.M
p:Fn38023(m,ax)
a=m.M
goto a4
a5: *_i32(a,uint32(V)+8)=1
goto a6
U:cs= *_i32(a,uint32(l0))
ct= *(*int32)(unsafe.Add(a,_consts[45]))
eM=Fn37997(m,ct)
a=m.M
ba=eM+1
W=Fn38022(m,ba)
a=m.M
if W==0{goto q
}
if ba==0{goto q
}
base.MemoryCopy(m,W,ct,ba)
q:eN=Fn37997(m,W)
a=m.M
X=Fn38022(m,16)
a=m.M
*_i64(a,uint32(X)+4)=1
ay= *_i32(a,uint32(cs)+4)
if ay!=0{goto a8
}
a9: *_i32(a,uint32(X)+12)=eN
*_i32(a,uint32(X))=W
*_i32(a,uint32(cs)+4)=X
eP=Fn38006(m,W,9357596)
a=m.M
if eP!=0{goto ba
}
bb:eQ= *_i32(a,uint32(l0))
cv=0
r=Fn38022(m,20)
a=m.M
*_i32(a,uint32(r)+4)=9
*_i32(a,uint32(r))=9033076
eR=Fn9952(m,9426750,1)
a=m.M
*_i32(a,uint32(r)+16)=cv
*_i32(a,uint32(r)+12)=cv
*_i32(a,uint32(r)+8)=eR
bb=eQ+8
bc:cw= *_i32(a,uint32(bb))
if cw!=0{bb=cw+12
goto bc
}
*_i32(a,uint32(bb))=r
goto a
a8:eO= *_i32(a,uint32(ay)+4)
if eO==0{goto r
}
cu= *_i32(a,uint32(ay))
if cu==0{goto r
}
Fn38023(m,cu)
a=m.M
r:Fn38023(m,ay)
a=m.M
goto a9
ba: *_i32(a,uint32(X)+8)=1
goto bb
V:cx= *_i32(a,uint32(l0))
eT= *_i32(a,uint32(J))
*_i32(a,uint32(b)+16)=eT
bc=Fn9949(m,9016350,b+16)
a=m.M
eU=m.ExcPending
if eU!=0{goto b
}
eV=Fn37997(m,bc)
a=m.M
Y=Fn38022(m,16)
a=m.M
*_i64(a,uint32(Y)+4)=1
az= *_i32(a,uint32(cx)+4)
if az!=0{goto bd
}
be: *_i32(a,uint32(Y)+12)=eV
*_i32(a,uint32(Y))=bc
*_i32(a,uint32(cx)+4)=Y
eX=Fn38006(m,bc,9357596)
a=m.M
if eX!=0{goto bf
}
bg:eY= *_i32(a,uint32(l0))
cz=0
s=Fn38022(m,20)
a=m.M
*_i32(a,uint32(s)+4)=9
*_i32(a,uint32(s))=9033076
eZ=Fn9952(m,9426750,1)
a=m.M
*_i32(a,uint32(s)+16)=cz
*_i32(a,uint32(s)+12)=cz
*_i32(a,uint32(s)+8)=eZ
bd=eY+8
bh:cA= *_i32(a,uint32(bd))
if cA!=0{bd=cA+12
goto bh
}
*_i32(a,uint32(bd))=s
goto a
bd:eW= *_i32(a,uint32(az)+4)
if eW==0{goto s
}
cy= *_i32(a,uint32(az))
if cy==0{goto s
}
Fn38023(m,cy)
a=m.M
s:Fn38023(m,az)
a=m.M
goto be
bf: *_i32(a,uint32(Y)+8)=1
goto bg
W:cB= *_i32(a,uint32(l0))
e1= *_i32(a,uint32(J)+4)
*_i32(a,uint32(b)+32)=e1
be=Fn9949(m,9016350,b+32)
a=m.M
e2=m.ExcPending
if e2!=0{goto b
}
e3=Fn37997(m,be)
a=m.M
Z=Fn38022(m,16)
a=m.M
*_i64(a,uint32(Z)+4)=1
aA= *_i32(a,uint32(cB)+4)
if aA!=0{goto bi
}
bj: *_i32(a,uint32(Z)+12)=e3
*_i32(a,uint32(Z))=be
*_i32(a,uint32(cB)+4)=Z
e5=Fn38006(m,be,9357596)
a=m.M
if e5!=0{goto bk
}
bl:e6= *_i32(a,uint32(l0))
cD=0
t=Fn38022(m,20)
a=m.M
*_i32(a,uint32(t)+4)=9
*_i32(a,uint32(t))=9033076
e7=Fn9952(m,9426750,1)
a=m.M
*_i32(a,uint32(t)+16)=cD
*_i32(a,uint32(t)+12)=cD
*_i32(a,uint32(t)+8)=e7
bf=e6+8
bm:cE= *_i32(a,uint32(bf))
if cE!=0{bf=cE+12
goto bm
}
*_i32(a,uint32(bf))=t
goto a
bi:e4= *_i32(a,uint32(aA)+4)
if e4==0{goto t
}
cC= *_i32(a,uint32(aA))
if cC==0{goto t
}
Fn38023(m,cC)
a=m.M
t:Fn38023(m,aA)
a=m.M
goto bj
bk: *_i32(a,uint32(Z)+8)=1
goto bl
X:cF= *_i32(a,uint32(l0))
e9= *_i32(a,uint32(J)+8)
*_i32(a,uint32(b)+48)=e9
bg=Fn9949(m,9016350,b+48)
a=m.M
fa=m.ExcPending
if fa!=0{goto b
}
fb=Fn37997(m,bg)
a=m.M
aa=Fn38022(m,16)
a=m.M
*_i64(a,uint32(aa)+4)=1
aB= *_i32(a,uint32(cF)+4)
if aB!=0{goto bn
}
bo: *_i32(a,uint32(aa)+12)=fb
*_i32(a,uint32(aa))=bg
*_i32(a,uint32(cF)+4)=aa
fd=Fn38006(m,bg,9357596)
a=m.M
if fd!=0{goto bp
}
bq:fe= *_i32(a,uint32(l0))
cH=0
u=Fn38022(m,20)
a=m.M
*_i32(a,uint32(u)+4)=9
*_i32(a,uint32(u))=9033076
ff=Fn9952(m,9426750,1)
a=m.M
*_i32(a,uint32(u)+16)=cH
*_i32(a,uint32(u)+12)=cH
*_i32(a,uint32(u)+8)=ff
bh=fe+8
br:cI= *_i32(a,uint32(bh))
if cI!=0{bh=cI+12
goto br
}
*_i32(a,uint32(bh))=u
goto a
bn:fc= *_i32(a,uint32(aB)+4)
if fc==0{goto u
}
cG= *_i32(a,uint32(aB))
if cG==0{goto u
}
Fn38023(m,cG)
a=m.M
u:Fn38023(m,aB)
a=m.M
goto bo
bp: *_i32(a,uint32(aa)+8)=1
goto bq
Y:cJ= *_i32(a,uint32(l0))
cK=9433393
fh=Fn37997(m,cK)
a=m.M
bi=fh+1
ab=Fn38022(m,bi)
a=m.M
if ab==0{goto v
}
if bi==0{goto v
}
base.MemoryCopy(m,ab,cK,bi)
v:fi=Fn37997(m,ab)
a=m.M
ac=Fn38022(m,16)
a=m.M
*_i64(a,uint32(ac)+4)=1
aC= *_i32(a,uint32(cJ)+4)
if aC!=0{goto bs
}
bt: *_i32(a,uint32(ac)+12)=fi
*_i32(a,uint32(ac))=ab
*_i32(a,uint32(cJ)+4)=ac
fk=Fn38006(m,ab,9357596)
a=m.M
if fk!=0{goto bu
}
bv:fl= *_i32(a,uint32(l0))
cM=0
v=Fn38022(m,20)
a=m.M
*_i32(a,uint32(v)+4)=9
*_i32(a,uint32(v))=9033076
fm=Fn9952(m,9426750,1)
a=m.M
*_i32(a,uint32(v)+16)=cM
*_i32(a,uint32(v)+12)=cM
*_i32(a,uint32(v)+8)=fm
bj=fl+8
bw:cN= *_i32(a,uint32(bj))
if cN!=0{bj=cN+12
goto bw
}
*_i32(a,uint32(bj))=v
goto a
bs:fj= *_i32(a,uint32(aC)+4)
if fj==0{goto w
}
cL= *_i32(a,uint32(aC))
if cL==0{goto w
}
Fn38023(m,cL)
a=m.M
w:Fn38023(m,aC)
a=m.M
goto bt
bu: *_i32(a,uint32(ac)+8)=1
goto bv
Z:cO= *_i32(a,uint32(l0))
cP=9425708
fo=Fn37997(m,cP)
a=m.M
bk=fo+1
ad=Fn38022(m,bk)
a=m.M
if ad==0{goto x
}
if bk==0{goto x
}
base.MemoryCopy(m,ad,cP,bk)
x:fp=Fn37997(m,ad)
a=m.M
ae=Fn38022(m,16)
a=m.M
*_i64(a,uint32(ae)+4)=1
aD= *_i32(a,uint32(cO)+4)
if aD!=0{goto bx
}
by: *_i32(a,uint32(ae)+12)=fp
*_i32(a,uint32(ae))=ad
*_i32(a,uint32(cO)+4)=ae
fr=Fn38006(m,ad,9357596)
a=m.M
if fr!=0{goto bz
}
bA:fs= *_i32(a,uint32(l0))
cR=0
w=Fn38022(m,20)
a=m.M
*_i32(a,uint32(w)+4)=9
*_i32(a,uint32(w))=9033076
ft=Fn9952(m,9426750,1)
a=m.M
*_i32(a,uint32(w)+16)=cR
*_i32(a,uint32(w)+12)=cR
*_i32(a,uint32(w)+8)=ft
bl=fs+8
bB:cS= *_i32(a,uint32(bl))
if cS!=0{bl=cS+12
goto bB
}
*_i32(a,uint32(bl))=w
goto a
bx:fq= *_i32(a,uint32(aD)+4)
if fq==0{goto y
}
cQ= *_i32(a,uint32(aD))
if cQ==0{goto y
}
Fn38023(m,cQ)
a=m.M
y:Fn38023(m,aD)
a=m.M
goto by
bz: *_i32(a,uint32(ae)+8)=1
goto bA
aa:cT= *_i32(a,uint32(l0))
cU=9436744
fv=Fn37997(m,cU)
a=m.M
bm=fv+1
af=Fn38022(m,bm)
a=m.M
if af==0{goto z
}
if bm==0{goto z
}
base.MemoryCopy(m,af,cU,bm)
z:fw=Fn37997(m,af)
a=m.M
ag=Fn38022(m,16)
a=m.M
*_i64(a,uint32(ag)+4)=1
aE= *_i32(a,uint32(cT)+4)
if aE!=0{goto bC
}
bD: *_i32(a,uint32(ag)+12)=fw
*_i32(a,uint32(ag))=af
*_i32(a,uint32(cT)+4)=ag
fy=Fn38006(m,af,9357596)
a=m.M
if fy!=0{goto bE
}
bF:fz= *_i32(a,uint32(l0))
cW=0
x=Fn38022(m,20)
a=m.M
*_i32(a,uint32(x)+4)=9
*_i32(a,uint32(x))=9033076
fA=Fn9952(m,9426750,1)
a=m.M
*_i32(a,uint32(x)+16)=cW
*_i32(a,uint32(x)+12)=cW
*_i32(a,uint32(x)+8)=fA
bn=fz+8
bG:cX= *_i32(a,uint32(bn))
if cX!=0{bn=cX+12
goto bG
}
*_i32(a,uint32(bn))=x
goto a
bC:fx= *_i32(a,uint32(aE)+4)
if fx==0{goto A
}
cV= *_i32(a,uint32(aE))
if cV==0{goto A
}
Fn38023(m,cV)
a=m.M
A:Fn38023(m,aE)
a=m.M
goto bD
bE: *_i32(a,uint32(ag)+8)=1
goto bF
ab:cY= *_i32(a,uint32(l0))
cZ=9426750
fC=Fn37997(m,cZ)
a=m.M
bo=fC+1
ah=Fn38022(m,bo)
a=m.M
if ah==0{goto B
}
if bo==0{goto B
}
base.MemoryCopy(m,ah,cZ,bo)
B:fD=Fn37997(m,ah)
a=m.M
ai=Fn38022(m,16)
a=m.M
*_i64(a,uint32(ai)+4)=1
aF= *_i32(a,uint32(cY)+4)
if aF!=0{goto bH
}
bI: *_i32(a,uint32(ai)+12)=fD
*_i32(a,uint32(ai))=ah
*_i32(a,uint32(cY)+4)=ai
fF=Fn38006(m,ah,9357596)
a=m.M
if fF!=0{goto bJ
}
bK:fG= *_i32(a,uint32(l0))
c1=0
y=Fn38022(m,20)
a=m.M
*_i32(a,uint32(y)+4)=9
*_i32(a,uint32(y))=9033076
fH=Fn9952(m,9426750,1)
a=m.M
*_i32(a,uint32(y)+16)=c1
*_i32(a,uint32(y)+12)=c1
*_i32(a,uint32(y)+8)=fH
bp=fG+8
bL:c2= *_i32(a,uint32(bp))
if c2!=0{bp=c2+12
goto bL
}
*_i32(a,uint32(bp))=y
goto a
bH:fE= *_i32(a,uint32(aF)+4)
if fE==0{goto C
}
c0= *_i32(a,uint32(aF))
if c0==0{goto C
}
Fn38023(m,c0)
a=m.M
C:Fn38023(m,aF)
a=m.M
goto bI
bJ: *_i32(a,uint32(ai)+8)=1
goto bK
ac:c3= *_i32(a,uint32(l0))
fJ= *_i32(a,uint32(J)+12)
*_i32(a,uint32(b)+64)=fJ
bq=Fn9949(m,9016350,b- -64)
a=m.M
fK=m.ExcPending
if fK!=0{goto b
}
fL=Fn37997(m,bq)
a=m.M
aj=Fn38022(m,16)
a=m.M
*_i64(a,uint32(aj)+4)=1
aG= *_i32(a,uint32(c3)+4)
if aG!=0{goto bM
}
bN: *_i32(a,uint32(aj)+12)=fL
*_i32(a,uint32(aj))=bq
*_i32(a,uint32(c3)+4)=aj
fN=Fn38006(m,bq,9357596)
a=m.M
if fN!=0{goto bO
}
bP:fO= *_i32(a,uint32(l0))
c5=0
z=Fn38022(m,20)
a=m.M
*_i32(a,uint32(z)+4)=9
*_i32(a,uint32(z))=9033076
fP=Fn9952(m,9426750,1)
a=m.M
*_i32(a,uint32(z)+16)=c5
*_i32(a,uint32(z)+12)=c5
*_i32(a,uint32(z)+8)=fP
br=fO+8
bQ:c6= *_i32(a,uint32(br))
if c6!=0{br=c6+12
goto bQ
}
*_i32(a,uint32(br))=z
goto a
bM:fM= *_i32(a,uint32(aG)+4)
if fM==0{goto D
}
c4= *_i32(a,uint32(aG))
if c4==0{goto D
}
Fn38023(m,c4)
a=m.M
D:Fn38023(m,aG)
a=m.M
goto bN
bO: *_i32(a,uint32(aj)+8)=1
goto bP
ad:c7= *_i32(a,uint32(l0))
fR= *_i32(a,uint32(J)+16)
*_i32(a,uint32(b)+80)=fR
bs=Fn9949(m,9016350,b+80)
a=m.M
fS=m.ExcPending
if fS!=0{goto b
}
fT=Fn37997(m,bs)
a=m.M
ak=Fn38022(m,16)
a=m.M
*_i64(a,uint32(ak)+4)=1
aH= *_i32(a,uint32(c7)+4)
if aH!=0{goto bR
}
bS: *_i32(a,uint32(ak)+12)=fT
*_i32(a,uint32(ak))=bs
*_i32(a,uint32(c7)+4)=ak
fV=Fn38006(m,bs,9357596)
a=m.M
if fV!=0{goto bT
}
bU:fW= *_i32(a,uint32(l0))
c9=0
A=Fn38022(m,20)
a=m.M
*_i32(a,uint32(A)+4)=9
*_i32(a,uint32(A))=9033076
fX=Fn9952(m,9426750,1)
a=m.M
*_i32(a,uint32(A)+16)=c9
*_i32(a,uint32(A)+12)=c9
*_i32(a,uint32(A)+8)=fX
bt=fW+8
bV:da= *_i32(a,uint32(bt))
if da!=0{bt=da+12
goto bV
}
*_i32(a,uint32(bt))=A
goto a
bR:fU= *_i32(a,uint32(aH)+4)
if fU==0{goto E
}
c8= *_i32(a,uint32(aH))
if c8==0{goto E
}
Fn38023(m,c8)
a=m.M
E:Fn38023(m,aH)
a=m.M
goto bS
bT: *_i32(a,uint32(ak)+8)=1
goto bU
ae:db= *_i32(a,uint32(l0))
fZ= *(*int32)(unsafe.Add(a,_consts[46]))
*_i32(a,uint32(b)+96)=fZ
bu=Fn9949(m,9016350,b+96)
a=m.M
f0=m.ExcPending
if f0!=0{goto b
}
f1=Fn37997(m,bu)
a=m.M
al=Fn38022(m,16)
a=m.M
*_i64(a,uint32(al)+4)=1
aI= *_i32(a,uint32(db)+4)
if aI!=0{goto bW
}
bX: *_i32(a,uint32(al)+12)=f1
*_i32(a,uint32(al))=bu
*_i32(a,uint32(db)+4)=al
f3=Fn38006(m,bu,9357596)
a=m.M
if f3!=0{goto bY
}
bZ:f4= *_i32(a,uint32(l0))
dd=0
B=Fn38022(m,20)
a=m.M
*_i32(a,uint32(B)+4)=9
*_i32(a,uint32(B))=9033076
f5=Fn9952(m,9426750,1)
a=m.M
*_i32(a,uint32(B)+16)=dd
*_i32(a,uint32(B)+12)=dd
*_i32(a,uint32(B)+8)=f5
bv=f4+8
b0:de= *_i32(a,uint32(bv))
if de!=0{bv=de+12
goto b0
}
*_i32(a,uint32(bv))=B
goto a
bW:f2= *_i32(a,uint32(aI)+4)
if f2==0{goto F
}
dc= *_i32(a,uint32(aI))
if dc==0{goto F
}
Fn38023(m,dc)
a=m.M
F:Fn38023(m,aI)
a=m.M
goto bX
bY: *_i32(a,uint32(al)+8)=1
goto bZ
af:df= *_i32(a,uint32(l0))
f7= *(*int32)(unsafe.Add(a,_consts[47]))
*_i32(a,uint32(b)+112)=f7
bw=Fn9949(m,9016350,b+112)
a=m.M
f8=m.ExcPending
if f8!=0{goto b
}
f9=Fn37997(m,bw)
a=m.M
am=Fn38022(m,16)
a=m.M
*_i64(a,uint32(am)+4)=1
aJ= *_i32(a,uint32(df)+4)
if aJ!=0{goto b1
}
b2: *_i32(a,uint32(am)+12)=f9
*_i32(a,uint32(am))=bw
*_i32(a,uint32(df)+4)=am
gb=Fn38006(m,bw,9357596)
a=m.M
if gb!=0{goto b3
}
b4:gc= *_i32(a,uint32(l0))
dh=0
C=Fn38022(m,20)
a=m.M
*_i32(a,uint32(C)+4)=9
*_i32(a,uint32(C))=9033076
gd=Fn9952(m,9426750,1)
a=m.M
*_i32(a,uint32(C)+16)=dh
*_i32(a,uint32(C)+12)=dh
*_i32(a,uint32(C)+8)=gd
bx=gc+8
b5:di= *_i32(a,uint32(bx))
if di!=0{bx=di+12
goto b5
}
*_i32(a,uint32(bx))=C
goto a
b1:ga= *_i32(a,uint32(aJ)+4)
if ga==0{goto G
}
dg= *_i32(a,uint32(aJ))
if dg==0{goto G
}
Fn38023(m,dg)
a=m.M
G:Fn38023(m,aJ)
a=m.M
goto b2
b3: *_i32(a,uint32(am)+8)=1
goto b4
ag:dj= *_i32(a,uint32(l0))
gf= *(*int32)(unsafe.Add(a,_consts[48]))
*_i32(a,uint32(b)+128)=gf
by=Fn9949(m,9016350,b+128)
a=m.M
gg=m.ExcPending
if gg!=0{goto b
}
gh=Fn37997(m,by)
a=m.M
an=Fn38022(m,16)
a=m.M
*_i64(a,uint32(an)+4)=1
aK= *_i32(a,uint32(dj)+4)
if aK!=0{goto b6
}
b7: *_i32(a,uint32(an)+12)=gh
*_i32(a,uint32(an))=by
*_i32(a,uint32(dj)+4)=an
gj=Fn38006(m,by,9357596)
a=m.M
if gj!=0{goto b8
}
b9:gk= *_i32(a,uint32(l0))
dl=0
D=Fn38022(m,20)
a=m.M
*_i32(a,uint32(D)+4)=9
*_i32(a,uint32(D))=9033076
gl=Fn9952(m,9426750,1)
a=m.M
*_i32(a,uint32(D)+16)=dl
*_i32(a,uint32(D)+12)=dl
*_i32(a,uint32(D)+8)=gl
bz=gk+8
ca:dm= *_i32(a,uint32(bz))
if dm!=0{bz=dm+12
goto ca
}
*_i32(a,uint32(bz))=D
goto a
b6:gi= *_i32(a,uint32(aK)+4)
if gi==0{goto H
}
dk= *_i32(a,uint32(aK))
if dk==0{goto H
}
Fn38023(m,dk)
a=m.M
H:Fn38023(m,aK)
a=m.M
goto b7
b8: *_i32(a,uint32(an)+8)=1
goto b9
ah:dn= *_i32(a,uint32(l0))
gn= *(*int32)(unsafe.Add(a,_consts[49]))
*_i32(a,uint32(b)+144)=gn
bA=Fn9949(m,9016350,b+144)
a=m.M
gp=m.ExcPending
if gp!=0{goto b
}
gq=Fn37997(m,bA)
a=m.M
ao=Fn38022(m,16)
a=m.M
*_i64(a,uint32(ao)+4)=1
aL= *_i32(a,uint32(dn)+4)
if aL!=0{goto cb
}
cc: *_i32(a,uint32(ao)+12)=gq
*_i32(a,uint32(ao))=bA
*_i32(a,uint32(dn)+4)=ao
gs=Fn38006(m,bA,9357596)
a=m.M
if gs!=0{goto cd
}
ce:gt= *_i32(a,uint32(l0))
dp=0
E=Fn38022(m,20)
a=m.M
*_i32(a,uint32(E)+4)=9
*_i32(a,uint32(E))=9033076
gu=Fn9952(m,9426750,1)
a=m.M
*_i32(a,uint32(E)+16)=dp
*_i32(a,uint32(E)+12)=dp
*_i32(a,uint32(E)+8)=gu
bB=gt+8
cf:dq= *_i32(a,uint32(bB))
if dq!=0{bB=dq+12
goto cf
}
*_i32(a,uint32(bB))=E
goto a
cb:gr= *_i32(a,uint32(aL)+4)
if gr==0{goto I
}
do= *_i32(a,uint32(aL))
if do==0{goto I
}
Fn38023(m,do)
a=m.M
I:Fn38023(m,aL)
a=m.M
goto cc
cd: *_i32(a,uint32(ao)+8)=1
goto ce
ai:gw= *(*int32)(unsafe.Add(a,_consts[50]))
*_i32(a,uint32(b)+160)=gw
bC=Fn9949(m,9016350,b+160)
a=m.M
gx=m.ExcPending
if gx!=0{goto b
}
gy=Fn37997(m,bC)
a=m.M
ap=Fn38022(m,16)
a=m.M
*_i64(a,uint32(ap)+4)=1
aN= *_i32(a,uint32(aM)+4)
if aN!=0{goto cg
}
ch: *_i32(a,uint32(ap)+12)=gy
*_i32(a,uint32(ap))=bC
*_i32(a,uint32(aM)+4)=ap
gA=Fn38006(m,bC,9357596)
a=m.M
if gA!=0{goto ci
}
cj:gB= *_i32(a,uint32(l0))
ds=0
F=Fn38022(m,20)
a=m.M
*_i32(a,uint32(F)+4)=9
*_i32(a,uint32(F))=9033076
gC=Fn9952(m,9426750,1)
a=m.M
*_i32(a,uint32(F)+16)=ds
*_i32(a,uint32(F)+12)=ds
*_i32(a,uint32(F)+8)=gC
bD=gB+8
ck:dt= *_i32(a,uint32(bD))
if dt!=0{bD=dt+12
goto ck
}
*_i32(a,uint32(bD))=F
goto a
cg:gz= *_i32(a,uint32(aN)+4)
if gz==0{goto J
}
dr= *_i32(a,uint32(aN))
if dr==0{goto J
}
Fn38023(m,dr)
a=m.M
J:Fn38023(m,aN)
a=m.M
goto ch
ci: *_i32(a,uint32(ap)+8)=1
goto cj
aj:bE=27827472
dv=du
cl:gD=Fn37990(m,dv,c)
a=m.M
if gD==0{goto cm
}
dw=bE+16
dx= *_i32(a,uint32(dw))
if dx!=0{bE=dw
dv=dx
goto cl
}
goto ak
cm:dy=bE
goto al
am:bF=9426750
goto an
ao:gG= *_i32(a,uint32(aO)+4)
if gG==0{goto K
}
dz= *_i32(a,uint32(aO))
if dz==0{goto K
}
Fn38023(m,dz)
a=m.M
K:Fn38023(m,aO)
a=m.M
goto ap
aq: *_i32(a,uint32(ar)+8)=1
goto ar
as:bH=27827472
dB=dA
cn:gL=Fn37990(m,dB,gK)
a=m.M
if gL==0{goto co
}
dC=bH+16
dD= *_i32(a,uint32(dC))
if dD!=0{bH=dC
dB=dD
goto cn
}
goto at
co:dE=bH
goto au
av:dF=9426750
goto aw
}
func Fn10216(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var hh,b,aA,hi,aw,hj,bv,e,hk,bw,bx,eh,hl,hm,ei,aB int32
var hn,ej,ek,by,bz,ho,hp,el,hq,hr,f,hs,ht,hu,em,T int32
var bA,bB,hv,hw,en,aC,hx,eo,ep,bC,bD,hy,hz,hA,hB,aD int32
var aE,eq,hC,er,U,bE,es,c,bF,bG,ax,et,eu,ev,ew,ex int32
var aF,ey,hD,hE,g,hF,bH,bI,ez,hG,hH,eA,aG,hI,eB,eC int32
var bJ,bK,hJ,hK,eD,hL,hM,h,hN,hO,hP,eE,V,bL,bM,hQ int32
var hR,eF,aH,hS,eG,eH,bN,bO,hT,hU,hV,hW,hX,hY,i,aI int32
var bP,bQ,hZ,h0,eI,aJ,h1,eJ,eK,bR,bS,h2,h3,h4,h5,h6 int32
var h7,W,h8,j,h9,bT,bU,eL,ia,ib,eM,aK,ic,eN,eO,bV int32
var bW,id,ie,eP,ig,ih,k,X,ii,bX,bY,ij,ik,eQ,aL,il int32
var eR,eS,bZ,b0,im,in,io,ip,iq,eT,eU,l,aM,b1,b2,ir int32
var is,eV,aN,it,eW,eX,b3,b4,iu,iv,iw,ix,eY,iy,iz,Y int32
var iA,n,aO,b5,b6,iB,iC,eZ,aP,iD,e0,e1,b7,b8,iE,iF int32
var iG,iH,o,Z,iI,b9,ca,iJ,iK,e2,aQ,iL,e3,e4,cb,cc int32
var iM,iN,iO,iP,iQ,e5,e6,iR,e7,p,iS,iT,aa,iU,ab,iV int32
var cd,ce,iW,iX,e8,aR,iY,e9,fa,cf,cg,iZ,i0,i1,i2,i3 int32
var fb,fc,i4,ch,aS,i5,ci,cj,ck,d,ay,fd,i6,q,aT,cl int32
var cm,i7,i8,fe,aU,i9,ff,fg,cn,co,ja,jb,jc,jd,je,fh int32
var r,jf,cp,cq,fi,jg,jh,fj,aV,ji,fk,fl,cr,cs,jj,jk int32
var fm,jl,jm,s,jn,jo,jp,fn,ac,ct,cu,jq,jr,fo,aW,js int32
var fp,fq,cv,cw,jt,ju,jv,jw,aX,fr,t,jx,jy,ad,jz,ae int32
var jA,cx,cy,jB,jC,fs,aY,jD,ft,fu,cz,cA,jE,jF,jG,jH int32
var jI,fv,fw,jJ,cB,u,jK,jL,af,jM,ag,jN,cC,cD,jO,jP int32
var fx,aZ,jQ,fy,fz,cE,cF,jR,jS,jT,jU,jV,fA,fB,jW,cG int32
var v,jX,jY,ah,jZ,ai,j0,cH,cI,j1,j2,fC,a0,j3,fD,fE int32
var cJ,cK,j4,j5,j6,j7,j8,fF,fG,j9,fH,ka,kb,fI,a1,kc int32
var w,kd,cL,cM,fJ,ke,kf,fK,a2,kg,fL,fM,cN,cO,kh,ki int32
var fN,kj,kk,x,aj,kl,cP,cQ,km,kn,fO,a3,ko,fP,fQ,cR int32
var cS,kp,kq,kr,ks,y,kt,cT,cU,fR,ku,kv,fS,a4,kw,fT int32
var fU,cV,cW,kx,ky,fV,kz,kA,kB,kC,cX,kD,z,a5,cY,cZ int32
var kE,kF,fW,a6,kG,fX,fY,c0,c1,kH,kI,kJ,kK,A,ak,kL int32
var c2,c3,kM,kN,fZ,a7,kO,f0,f1,c4,c5,kP,kQ,kR,kS,az int32
var kT,f2,f3,kU,kV,c6,f4,kW,B,a8,c7,c8,kX,kY,f5,a9 int32
var kZ,f6,f7,c9,da,k0,k1,k2,k3,k4,k5,C,ba,db,dc,k6 int32
var k7,f8,bb,k8,f9,ga,dd,de,k9,la,lb,lc,D,ld,gb,al int32
var df,dg,le,lf,gc,bc,lg,gd,ge,dh,di,lh,li,lj,lk,ll int32
var dj,E,lm,ln,lo,gf,am,dk,dl,lp,lq,gg,bd,lr,gh,gi int32
var dm,dn,ls,lt,lu,lv,lw,do,lx,ly,gj,an,lz,F,lA,dp int32
var dq,gk,lB,lC,gl,be,lD,gm,gn,dr,ds,lE,lF,gp,lG,lH int32
var G,ao,lI,dt,du,lJ,lK,gq,bf,lL,gr,gs,dv,dw,lM,lN int32
var lO,lP,H,lQ,dx,dy,gt,lR,lS,gu,bg,lT,gv,gw,dz,dA int32
var lU,lV,gx,lW,lX,lY,gy,gz,lZ,dB,l2,l3,ap,l4,l5,I int32
var bh,dC,dD,l6,l7,gA,bi,l8,gB,gC,dE,dF,l9,ma,mb,mc int32
var J,bj,dG,dH,md,me,gD,bk,mf,gE,gF,dI,dJ,mg,mh,mi int32
var mj,K,aq,mk,dK,dL,ml,mm,gG,bl,mn,gH,gI,dM,dN,mo int32
var mp,mq,mr,ms,gJ,gK,mt,dO,mu,mv,ar,mw,L,bm,dP,dQ int32
var mx,my,gL,bn,mz,gM,gN,dR,dS,mA,mB,mC,mD,N,as,mE int32
var dT,dU,mF,mG,gO,bo,mH,gP,gQ,dV,dW,mI,mJ,mK,mL,mM int32
var gR,gS,mN,gT,mO,mP,O,bp,dX,dY,mQ,mR,gU,bq,mS,gV int32
var gW,dZ,d0,mT,mU,mV,mW,mX,mY,gX,at,mZ,P,m0,d1,d2 int32
var gY,m1,m2,gZ,br,m3,g0,g1,d3,d4,m4,m5,g2,m6,m7,Q int32
var au,m8,d5,d6,m9,na,g3,bs,nb,g4,g5,d7,d8,nc,nd,ne int32
var nf,R,ng,d9,ea,g6,nh,ni,g7,bt,nj,g8,g9,eb,ec,nk int32
var nl,ha,nm,nn,no,hb,hc,np,S,nq,nr,ns,hd,av,ed,ee int32
var nt,nu,he,bu,nv,hf,hg,ef,eg,nw,nx,ny,nz,nA,nB int32
var nC,nD int64
hh=m.G0
b=hh-32
m.G0=b
aA= *_i32(a,uint32(l0)+12)
hi= *(*int32)(unsafe.Add(a,_consts[51]))
*_i32(a,uint32(b)+24)=hi
nC= *(*int64)(unsafe.Add(a,_consts[52]))
*_i64(a,uint32(b)+16)=nC
nD= *(*int64)(unsafe.Add(a,_consts[53]))
*_i64(a,uint32(b)+8)=nD
aw= *_i32(a,uint32(aA)+68)
hj=int32(*_u8(a,uint32(l1)+24))
bv=hj-25
if 16<uint32(bv){goto Q
}
if int32(1)<<(uint(bv)%32)&123137!=0{U=0
bE=l1
goto c
}
if bv!=6{goto Q
}
e=b+8
hk=36
bw= *_i32(a,uint32(e)+4)
if bw==0{goto d
}
bx= *_i32(a,uint32(e))
if bx==0{goto d
}
eh=1
if uint32(bw-eh)<uint32(bx+eh){goto d
}
hl= *_i32(a,uint32(e)+8)
by=hl
bz=bx
R: *_u8(a,uint32(by+bz))=uint8(hk)
ho= *_i32(a,uint32(e)+8)
hp= *_i32(a,uint32(e))
el=1
hq=0
*_u8(a,uint32(ho+hp+el))=uint8(hq)
hr= *_i32(a,uint32(e))
*_i32(a,uint32(e))=hr+el
f=b+8
hs= *_i32(a,uint32(l1)+12)
ht= *_i32(a,uint32(aA)+80)
hu= *_i32(a,uint32(ht+int32(uint32(hs)>>2)&1073741820-12))
em=hu+20
T=Fn37997(m,em)
a=m.M
bA= *_i32(a,uint32(f)+4)
if bA==0{goto e
}
bB= *_i32(a,uint32(f))
if bB==0{goto e
}
if uint32(bA-1)<uint32(T+bB){goto e
}
hv= *_i32(a,uint32(f)+8)
bC=hv
bD=bB
S:if T!=0{goto aO
}
aP:hy= *_i32(a,uint32(f)+8)
hz= *_i32(a,uint32(f))
hA=0
*_u8(a,uint32(hy+hz+T))=uint8(hA)
hB= *_i32(a,uint32(f))
*_i32(a,uint32(f))=hB+T
aQ:nB= *_i32(a,uint32(b)+16)
m.G0=b+32
return nB
c:es=0
c=Fn38022(m,36)
a=m.M
*_i32(a,uint32(c)+24)=1
*_i32(a,uint32(c)+12)=es
*_i64(a,uint32(c)+16)=0
bF= *(*int32)(unsafe.Add(a,_consts[54]))
*_i32(a,uint32(c))=bF
bG= *(*int32)(unsafe.Add(a,_consts[55]))
*_i32(a,uint32(c)+4)=bG
ax= *(*int32)(unsafe.Add(a,_consts[56]))
*_i32(a,uint32(c)+8)=ax
if bF== -1{goto aR
}
if 0<bF{goto aS
}
et=es
aT: *_i32(a,uint32(c))=et
aS:if bG== -1{goto aU
}
eu=0
if eu<bG{goto aV
}
ev=eu
aW: *_i32(a,uint32(c)+4)=ev
aV:ew=1023
if ax== -1{aF=ew
goto T
}
if 1023<ax{aF=ew
goto T
}
ex=0
if ex<ax{ey=ax
goto aX
}
aF=ex
T: *_i32(a,uint32(c)+8)=aF
ey=aF
aX:hD=Fn38024(m,ey+1,16)
a=m.M
*_i32(a,uint32(c)+32)=0
*_i32(a,uint32(c)+28)=hD
*_i32(a,uint32(c)+32)=1
hE=int32(*_u8(a,uint32(l1)+25))
switch hE-4{case 0:goto aY
default:case 4:goto aZ
}
U:if U!=0{goto b
}
l=b+8
aM=6
b1= *_i32(a,uint32(l)+4)
if b1==0{goto f
}
b2= *_i32(a,uint32(l))
if b2==0{goto f
}
if uint32(b1-1)<uint32(aM+b2){goto f
}
ir= *_i32(a,uint32(l)+8)
b3=ir
b4=b2
V:base.MemoryCopy(m,b3+b4,int32(9362323),aM)
iu= *_i32(a,uint32(l)+8)
iv= *_i32(a,uint32(l))
iw=0
*_u8(a,uint32(iu+iv+aM))=uint8(iw)
ix= *_i32(a,uint32(l))
*_i32(a,uint32(l))=ix+aM
b:eY=int32(*_u8(a,uint32(l1)+24))
if eY&252==132{goto a0
}
e7=eY
a1:if uint32((e7-38)&255)<=3{goto a2
}
a3:if U==0{ck=bE
goto W
}
if uint32(l1-28)<uint32(aw){goto X
}
i4=int32(*_u8(a,uint32(l1-4)))
if 5<uint32((i4-83)&255){goto X
}
ch=l1-56
if uint32(ch)<uint32(aw){cj=ch
goto Y
}
aS=ch
a4:i5=int32(*_u8(a,uint32(aS+24)))
if 5<uint32((i5-83)&255){cj=aS
goto Y
}
ci=aS-28
if uint32(aw)<=uint32(ci){aS=ci
goto a4
}
cj=ci
Y:ck=cj+28
W:d=ck
a5:ay=d+25
fd=int32(*_u8(a,uint32(ay)))
if fd!=0{goto a6
}
i6=int32(*_u8(a,uint32(d+24)))
switch i6-85{case 0,3:goto a7
default:}
Z:aX=d+24
fr=int32(*_u8(a,uint32(aX)))
if uint32((fr+83)&255)<=2{goto a8
}
cB=fr
a9:if cB&255==83{goto ba
}
cG=cB
bb:if U|base.B2i32(cG&255!=86)!=0{goto bc
}
v=b+8
jX=int32(*_u8(a,uint32(ay)))
jY=Fn12065(m,jX,d+4,l0)
a=m.M
ah=Fn9978(m,jY,0,c)
a=m.M
jZ=m.ExcPending
if jZ!=0{goto a
}
ai= *_i32(a,uint32(ah))
j0= *_i32(a,uint32(ah)+8)
cH= *_i32(a,uint32(v)+4)
if cH==0{goto g
}
cI= *_i32(a,uint32(v))
if cI==0{goto g
}
if uint32(cH-1)<uint32(cI+ai){goto g
}
j1= *_i32(a,uint32(v)+8)
cJ=cI
cK=j1
aa:if ai!=0{goto bd
}
be:j4= *_i32(a,uint32(v)+8)
j5= *_i32(a,uint32(v))
j6=0
*_u8(a,uint32(j4+j5+ai))=uint8(j6)
j7= *_i32(a,uint32(v))
*_i32(a,uint32(v))=j7+ai
j8= *_i32(a,uint32(ah)+12)
fF=j8-1
*_i32(a,uint32(ah)+12)=fF
if fF==0{goto bf
}
bg:j9=int32(*_u8(a,uint32(aX)))
fH=j9
bh:switch fH&255-84{case 0,3:goto bi
case 1,4:goto bj
default:}
bk:kU=int32(*_u8(a,uint32(d+53)))
if kU!=8{goto bl
}
bm:c6=d+28
bn:f4=int32(*_u8(a,uint32(l1)+24))
switch f4-24{case 0,8:goto bo
default:dj=f4
}
bp:if dj&255==33{goto bq
}
do=dj
br:if do&255==27{goto bs
}
dB=do
bt:if dB&255==28{goto bu
}
dO=dB
bv:if dO&255==29{goto bw
}
gT=dO
bx:if gT&255!=23{goto ab
}
mO=int32(*_u8(a,uint32(l1)+52))
if mO!=137{goto ac
}
mP=int32(*_u8(a,uint32(l1)+26))
if mP!=0{goto ac
}
O=b+8
bp=2
dX= *_i32(a,uint32(O)+4)
if dX==0{goto h
}
dY= *_i32(a,uint32(O))
if dY==0{goto h
}
if uint32(dX-1)<uint32(bp+dY){goto h
}
mQ= *_i32(a,uint32(O)+8)
dZ=mQ
d0=dY
ad:base.MemoryCopy(m,dZ+d0,int32(9161161),bp)
mT= *_i32(a,uint32(O)+8)
mU= *_i32(a,uint32(O))
mV=0
*_u8(a,uint32(mT+mU+bp))=uint8(mV)
mW= *_i32(a,uint32(O))
*_i32(a,uint32(O))=mW+bp
ab:np=int32(*_u8(a,uint32(l1)+24))
if np==25{goto by
}
bz:nA= *_i32(a,uint32(c)+28)
Fn38023(m,nA)
a=m.M
Fn38023(m,c)
a=m.M
goto aQ
Q:aD=l1
bA:aE=int32(*_u8(a,uint32(aD+24)))
if uint32(aE-174)<2{goto ae
}
if aE==101{goto ae
}
eq=aD-28
if uint32(aw)<=uint32(eq){aD=eq
goto bA
}
U=1
bE=0
goto c
d:hm= *_i32(a,uint32(e)+8)
ei=1025
aB=Fn38025(m,hm,bw+ei)
a=m.M
*_i32(a,uint32(e)+8)=aB
hn= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=hn+ei
ej= *_i32(a,uint32(e))
if ej!=0{by=aB
bz=ej
goto R
}
ek=0
*_u8(a,uint32(aB))=uint8(ek)
by=aB
bz=ek
goto R
e:hw= *_i32(a,uint32(f)+8)
en=T+1024
aC=Fn38025(m,hw,bA+en)
a=m.M
*_i32(a,uint32(f)+8)=aC
hx= *_i32(a,uint32(f)+4)
*_i32(a,uint32(f)+4)=hx+en
eo= *_i32(a,uint32(f))
if eo!=0{bC=aC
bD=eo
goto S
}
ep=0
*_u8(a,uint32(aC))=uint8(ep)
bC=aC
bD=ep
goto S
aO:base.MemoryCopy(m,bC+bD,em,T)
goto aP
ae:hC=base.B2i32(aE&254!=174)
if aE&254!=174{goto bB
}
er=aD
bC:U=hC
bE=er
goto c
bB:er=0
goto bC
aR:et=2147483647
goto aT
aU:ev=2147483647
goto aW
aY:hX=int32(*_u8(a,uint32(l1)+24))
if hX!=22{goto U
}
hY=int32(*_u8(a,uint32(l1-4)))
switch hY-83{case 0,3:goto bD
default:goto U
}
aZ:g=b+8
hF=36
bH= *_i32(a,uint32(g)+4)
if bH==0{goto i
}
bI= *_i32(a,uint32(g))
if bI==0{goto i
}
ez=1
if uint32(bH-ez)<uint32(bI+ez){goto i
}
hG= *_i32(a,uint32(g)+8)
bJ=hG
bK=bI
af: *_u8(a,uint32(bJ+bK))=uint8(hF)
hJ= *_i32(a,uint32(g)+8)
hK= *_i32(a,uint32(g))
eD=1
hL=0
*_u8(a,uint32(hJ+hK+eD))=uint8(hL)
hM= *_i32(a,uint32(g))
*_i32(a,uint32(g))=hM+eD
h=b+8
hN= *_i32(a,uint32(l1)+4)
hO= *_i32(a,uint32(aA)+80)
hP= *_i32(a,uint32(hO+int32(uint32(hN)>>2)&1073741820-12))
eE=hP+20
V=Fn37997(m,eE)
a=m.M
bL= *_i32(a,uint32(h)+4)
if bL==0{goto j
}
bM= *_i32(a,uint32(h))
if bM==0{goto j
}
if uint32(bL-1)<uint32(V+bM){goto j
}
hQ= *_i32(a,uint32(h)+8)
bN=hQ
bO=bM
ag:if V!=0{goto bE
}
bF:hT= *_i32(a,uint32(h)+8)
hU= *_i32(a,uint32(h))
hV=0
*_u8(a,uint32(hT+hU+V))=uint8(hV)
hW= *_i32(a,uint32(h))
*_i32(a,uint32(h))=hW+V
goto b
i:hH= *_i32(a,uint32(g)+8)
eA=1025
aG=Fn38025(m,hH,bH+eA)
a=m.M
*_i32(a,uint32(g)+8)=aG
hI= *_i32(a,uint32(g)+4)
*_i32(a,uint32(g)+4)=hI+eA
eB= *_i32(a,uint32(g))
if eB!=0{bJ=aG
bK=eB
goto af
}
eC=0
*_u8(a,uint32(aG))=uint8(eC)
bJ=aG
bK=eC
goto af
j:hR= *_i32(a,uint32(h)+8)
eF=V+1024
aH=Fn38025(m,hR,bL+eF)
a=m.M
*_i32(a,uint32(h)+8)=aH
hS= *_i32(a,uint32(h)+4)
*_i32(a,uint32(h)+4)=hS+eF
eG= *_i32(a,uint32(h))
if eG!=0{bN=aH
bO=eG
goto ag
}
eH=0
*_u8(a,uint32(aH))=uint8(eH)
bN=aH
bO=eH
goto ag
bE:base.MemoryCopy(m,bN+bO,eE,V)
goto bF
bD:if U==0{goto bG
}
h6=int32(*_u8(a,uint32(l1-3)))
h7=Fn12065(m,h6,l1-24,l0)
a=m.M
W=Fn9978(m,h7,0,c)
a=m.M
h8=m.ExcPending
if h8!=0{goto a
}
j=b+8
h9=36
bT= *_i32(a,uint32(j)+4)
if bT==0{goto k
}
bU= *_i32(a,uint32(j))
if bU==0{goto k
}
eL=1
if uint32(bT-eL)<uint32(bU+eL){goto k
}
ia= *_i32(a,uint32(j)+8)
bV=ia
bW=bU
ah: *_u8(a,uint32(bV+bW))=uint8(h9)
id= *_i32(a,uint32(j)+8)
ie= *_i32(a,uint32(j))
eP=1
ig=0
*_u8(a,uint32(id+ie+eP))=uint8(ig)
ih= *_i32(a,uint32(j))
*_i32(a,uint32(j))=ih+eP
k=b+8
X= *_i32(a,uint32(W))
ii= *_i32(a,uint32(W)+8)
bX= *_i32(a,uint32(k)+4)
if bX==0{goto l
}
bY= *_i32(a,uint32(k))
if bY==0{goto l
}
if uint32(bX-1)<uint32(bY+X){goto l
}
ij= *_i32(a,uint32(k)+8)
bZ=bY
b0=ij
ai:if X!=0{goto bH
}
bI:im= *_i32(a,uint32(k)+8)
in= *_i32(a,uint32(k))
io=0
*_u8(a,uint32(im+in+X))=uint8(io)
ip= *_i32(a,uint32(k))
*_i32(a,uint32(k))=ip+X
iq= *_i32(a,uint32(W)+12)
eT=iq-1
*_i32(a,uint32(W)+12)=eT
if eT==0{goto bJ
}
bK:goto b
bG:i=b+8
aI=6
bP= *_i32(a,uint32(i)+4)
if bP==0{goto m
}
bQ= *_i32(a,uint32(i))
if bQ==0{goto m
}
if uint32(bP-1)<uint32(aI+bQ){goto m
}
hZ= *_i32(a,uint32(i)+8)
bR=hZ
bS=bQ
aj:base.MemoryCopy(m,bR+bS,int32(9362323),aI)
h2= *_i32(a,uint32(i)+8)
h3= *_i32(a,uint32(i))
h4=0
*_u8(a,uint32(h2+h3+aI))=uint8(h4)
h5= *_i32(a,uint32(i))
*_i32(a,uint32(i))=h5+aI
goto b
m:h0= *_i32(a,uint32(i)+8)
eI=1030
aJ=Fn38025(m,h0,bP+eI)
a=m.M
*_i32(a,uint32(i)+8)=aJ
h1= *_i32(a,uint32(i)+4)
*_i32(a,uint32(i)+4)=h1+eI
eJ= *_i32(a,uint32(i))
if eJ!=0{bR=aJ
bS=eJ
goto aj
}
eK=0
*_u8(a,uint32(aJ))=uint8(eK)
bR=aJ
bS=eK
goto aj
a:return 0
k:ib= *_i32(a,uint32(j)+8)
eM=1025
aK=Fn38025(m,ib,bT+eM)
a=m.M
*_i32(a,uint32(j)+8)=aK
ic= *_i32(a,uint32(j)+4)
*_i32(a,uint32(j)+4)=ic+eM
eN= *_i32(a,uint32(j))
if eN!=0{bV=aK
bW=eN
goto ah
}
eO=0
*_u8(a,uint32(aK))=uint8(eO)
bV=aK
bW=eO
goto ah
l:ik= *_i32(a,uint32(k)+8)
eQ=X+1024
aL=Fn38025(m,ik,bX+eQ)
a=m.M
*_i32(a,uint32(k)+8)=aL
il= *_i32(a,uint32(k)+4)
*_i32(a,uint32(k)+4)=il+eQ
eR= *_i32(a,uint32(k))
if eR!=0{bZ=eR
b0=aL
goto ai
}
eS=0
*_u8(a,uint32(aL))=uint8(eS)
bZ=eS
b0=aL
goto ai
bH:base.MemoryCopy(m,bZ+b0,ii,X)
goto bI
bJ:eU= *_i32(a,uint32(W)+8)
if eU!=0{goto bL
}
bM:Fn38023(m,W)
a=m.M
goto bK
bL:Fn38023(m,eU)
a=m.M
goto bM
f:is= *_i32(a,uint32(l)+8)
eV=1030
aN=Fn38025(m,is,b1+eV)
a=m.M
*_i32(a,uint32(l)+8)=aN
it= *_i32(a,uint32(l)+4)
*_i32(a,uint32(l)+4)=it+eV
eW= *_i32(a,uint32(l))
if eW!=0{b3=aN
b4=eW
goto V
}
eX=0
*_u8(a,uint32(aN))=uint8(eX)
b3=aN
b4=eX
goto V
a0:iy=int32(*_u8(a,uint32(l1)+26))
iz=Fn12065(m,iy,l1+8,l0)
a=m.M
Y=Fn9978(m,iz,0,c)
a=m.M
iA=m.ExcPending
if iA!=0{goto a
}
n=b+8
aO=7
b5= *_i32(a,uint32(n)+4)
if b5==0{goto n
}
b6= *_i32(a,uint32(n))
if b6==0{goto n
}
if uint32(b5-1)<uint32(aO+b6){goto n
}
iB= *_i32(a,uint32(n)+8)
b7=iB
b8=b6
ak:base.MemoryCopy(m,b7+b8,int32(9357922),aO)
iE= *_i32(a,uint32(n)+8)
iF= *_i32(a,uint32(n))
iG=0
*_u8(a,uint32(iE+iF+aO))=uint8(iG)
iH= *_i32(a,uint32(n))
*_i32(a,uint32(n))=iH+aO
o=b+8
Z= *_i32(a,uint32(Y))
iI= *_i32(a,uint32(Y)+8)
b9= *_i32(a,uint32(o)+4)
if b9==0{goto o
}
ca= *_i32(a,uint32(o))
if ca==0{goto o
}
if uint32(b9-1)<uint32(ca+Z){goto o
}
iJ= *_i32(a,uint32(o)+8)
cb=ca
cc=iJ
al:if Z!=0{goto bN
}
bO:iM= *_i32(a,uint32(o)+8)
iN= *_i32(a,uint32(o))
iO=0
*_u8(a,uint32(iM+iN+Z))=uint8(iO)
iP= *_i32(a,uint32(o))
*_i32(a,uint32(o))=iP+Z
iQ= *_i32(a,uint32(Y)+12)
e5=iQ-1
*_i32(a,uint32(Y)+12)=e5
if e5==0{goto bP
}
bQ:iR=int32(*_u8(a,uint32(l1)+24))
e7=iR
goto a1
n:iC= *_i32(a,uint32(n)+8)
eZ=1031
aP=Fn38025(m,iC,b5+eZ)
a=m.M
*_i32(a,uint32(n)+8)=aP
iD= *_i32(a,uint32(n)+4)
*_i32(a,uint32(n)+4)=iD+eZ
e0= *_i32(a,uint32(n))
if e0!=0{b7=aP
b8=e0
goto ak
}
e1=0
*_u8(a,uint32(aP))=uint8(e1)
b7=aP
b8=e1
goto ak
o:iK= *_i32(a,uint32(o)+8)
e2=Z+1024
aQ=Fn38025(m,iK,b9+e2)
a=m.M
*_i32(a,uint32(o)+8)=aQ
iL= *_i32(a,uint32(o)+4)
*_i32(a,uint32(o)+4)=iL+e2
e3= *_i32(a,uint32(o))
if e3!=0{cb=e3
cc=aQ
goto al
}
e4=0
*_u8(a,uint32(aQ))=uint8(e4)
cb=e4
cc=aQ
goto al
bN:base.MemoryCopy(m,cb+cc,iI,Z)
goto bO
bP:e6= *_i32(a,uint32(Y)+8)
if e6!=0{goto bR
}
bS:Fn38023(m,Y)
a=m.M
goto bQ
bR:Fn38023(m,e6)
a=m.M
goto bS
a2:p=b+8
iS=int32(*_u8(a,uint32(l1)+25))
iT=Fn12065(m,iS,l1+4,l0)
a=m.M
aa=Fn9978(m,iT,0,c)
a=m.M
iU=m.ExcPending
if iU!=0{goto a
}
ab= *_i32(a,uint32(aa))
iV= *_i32(a,uint32(aa)+8)
cd= *_i32(a,uint32(p)+4)
if cd==0{goto p
}
ce= *_i32(a,uint32(p))
if ce==0{goto p
}
if uint32(cd-1)<uint32(ce+ab){goto p
}
iW= *_i32(a,uint32(p)+8)
cf=ce
cg=iW
am:if ab!=0{goto bT
}
bU:iZ= *_i32(a,uint32(p)+8)
i0= *_i32(a,uint32(p))
i1=0
*_u8(a,uint32(iZ+i0+ab))=uint8(i1)
i2= *_i32(a,uint32(p))
*_i32(a,uint32(p))=i2+ab
i3= *_i32(a,uint32(aa)+12)
fb=i3-1
*_i32(a,uint32(aa)+12)=fb
if fb==0{goto bV
}
bW:goto a3
p:iX= *_i32(a,uint32(p)+8)
e8=ab+1024
aR=Fn38025(m,iX,cd+e8)
a=m.M
*_i32(a,uint32(p)+8)=aR
iY= *_i32(a,uint32(p)+4)
*_i32(a,uint32(p)+4)=iY+e8
e9= *_i32(a,uint32(p))
if e9!=0{cf=e9
cg=aR
goto am
}
fa=0
*_u8(a,uint32(aR))=uint8(fa)
cf=fa
cg=aR
goto am
bT:base.MemoryCopy(m,cf+cg,iV,ab)
goto bU
bV:fc= *_i32(a,uint32(aa)+8)
if fc!=0{goto bX
}
bY:Fn38023(m,aa)
a=m.M
goto bW
bX:Fn38023(m,fc)
a=m.M
goto bY
X:if l1!=aw{c6=l1
goto bn
}
ck=l1
goto W
a6:fh=fd
bZ:if fh&255!=8{goto Z
}
r=b+8
jf=36
cp= *_i32(a,uint32(r)+4)
if cp==0{goto q
}
cq= *_i32(a,uint32(r))
if cq==0{goto q
}
fi=1
if uint32(cp-fi)<uint32(cq+fi){goto q
}
jg= *_i32(a,uint32(r)+8)
cr=jg
cs=cq
an: *_u8(a,uint32(cr+cs))=uint8(jf)
jj= *_i32(a,uint32(r)+8)
jk= *_i32(a,uint32(r))
fm=1
jl=0
*_u8(a,uint32(jj+jk+fm))=uint8(jl)
jm= *_i32(a,uint32(r))
*_i32(a,uint32(r))=jm+fm
s=b+8
jn= *_i32(a,uint32(d+4))
jo= *_i32(a,uint32(aA)+80)
jp= *_i32(a,uint32(jo+int32(uint32(jn)>>2)&1073741820-12))
fn=jp+20
ac=Fn37997(m,fn)
a=m.M
ct= *_i32(a,uint32(s)+4)
if ct==0{goto r
}
cu= *_i32(a,uint32(s))
if cu==0{goto r
}
if uint32(ct-1)<uint32(ac+cu){goto r
}
jq= *_i32(a,uint32(s)+8)
cv=jq
cw=cu
ao:if ac!=0{goto b0
}
b1:jt= *_i32(a,uint32(s)+8)
ju= *_i32(a,uint32(s))
jv=0
*_u8(a,uint32(jt+ju+ac))=uint8(jv)
jw= *_i32(a,uint32(s))
*_i32(a,uint32(s))=jw+ac
goto Z
a7:q=b+8
aT=5
cl= *_i32(a,uint32(q)+4)
if cl==0{goto s
}
cm= *_i32(a,uint32(q))
if cm==0{goto s
}
if uint32(cl-1)<uint32(aT+cm){goto s
}
i7= *_i32(a,uint32(q)+8)
cn=i7
co=cm
ap:base.MemoryCopy(m,cn+co,int32(8574055),aT)
ja= *_i32(a,uint32(q)+8)
jb= *_i32(a,uint32(q))
jc=0
*_u8(a,uint32(ja+jb+aT))=uint8(jc)
jd= *_i32(a,uint32(q))
*_i32(a,uint32(q))=jd+aT
je=int32(*_u8(a,uint32(ay)))
fh=je
goto bZ
s:i8= *_i32(a,uint32(q)+8)
fe=1029
aU=Fn38025(m,i8,cl+fe)
a=m.M
*_i32(a,uint32(q)+8)=aU
i9= *_i32(a,uint32(q)+4)
*_i32(a,uint32(q)+4)=i9+fe
ff= *_i32(a,uint32(q))
if ff!=0{cn=aU
co=ff
goto ap
}
fg=0
*_u8(a,uint32(aU))=uint8(fg)
cn=aU
co=fg
goto ap
q:jh= *_i32(a,uint32(r)+8)
fj=1025
aV=Fn38025(m,jh,cp+fj)
a=m.M
*_i32(a,uint32(r)+8)=aV
ji= *_i32(a,uint32(r)+4)
*_i32(a,uint32(r)+4)=ji+fj
fk= *_i32(a,uint32(r))
if fk!=0{cr=aV
cs=fk
goto an
}
fl=0
*_u8(a,uint32(aV))=uint8(fl)
cr=aV
cs=fl
goto an
r:jr= *_i32(a,uint32(s)+8)
fo=ac+1024
aW=Fn38025(m,jr,ct+fo)
a=m.M
*_i32(a,uint32(s)+8)=aW
js= *_i32(a,uint32(s)+4)
*_i32(a,uint32(s)+4)=js+fo
fp= *_i32(a,uint32(s))
if fp!=0{cv=aW
cw=fp
goto ao
}
fq=0
*_u8(a,uint32(aW))=uint8(fq)
cv=aW
cw=fq
goto ao
b0:base.MemoryCopy(m,cv+cw,fn,ac)
goto b1
a8:t=b+8
jx=int32(*_u8(a,uint32(ay)))
jy=Fn12065(m,jx,d+4,l0)
a=m.M
ad=Fn9978(m,jy,0,c)
a=m.M
jz=m.ExcPending
if jz!=0{goto a
}
ae= *_i32(a,uint32(ad))
jA= *_i32(a,uint32(ad)+8)
cx= *_i32(a,uint32(t)+4)
if cx==0{goto t
}
cy= *_i32(a,uint32(t))
if cy==0{goto t
}
if uint32(cx-1)<uint32(cy+ae){goto t
}
jB= *_i32(a,uint32(t)+8)
cz=cy
cA=jB
aq:if ae!=0{goto b2
}
b3:jE= *_i32(a,uint32(t)+8)
jF= *_i32(a,uint32(t))
jG=0
*_u8(a,uint32(jE+jF+ae))=uint8(jG)
jH= *_i32(a,uint32(t))
*_i32(a,uint32(t))=jH+ae
jI= *_i32(a,uint32(ad)+12)
fv=jI-1
*_i32(a,uint32(ad)+12)=fv
if fv==0{goto b4
}
b5:jJ=int32(*_u8(a,uint32(aX)))
cB=jJ
goto a9
t:jC= *_i32(a,uint32(t)+8)
fs=ae+1024
aY=Fn38025(m,jC,cx+fs)
a=m.M
*_i32(a,uint32(t)+8)=aY
jD= *_i32(a,uint32(t)+4)
*_i32(a,uint32(t)+4)=jD+fs
ft= *_i32(a,uint32(t))
if ft!=0{cz=ft
cA=aY
goto aq
}
fu=0
*_u8(a,uint32(aY))=uint8(fu)
cz=fu
cA=aY
goto aq
b2:base.MemoryCopy(m,cz+cA,jA,ae)
goto b3
b4:fw= *_i32(a,uint32(ad)+8)
if fw!=0{goto b6
}
b7:Fn38023(m,ad)
a=m.M
goto b5
b6:Fn38023(m,fw)
a=m.M
goto b7
ba:u=b+8
jK=int32(*_u8(a,uint32(ay)))
jL=Fn12065(m,jK,d+4,l0)
a=m.M
af=Fn9978(m,jL,0,c)
a=m.M
jM=m.ExcPending
if jM!=0{goto a
}
ag= *_i32(a,uint32(af))
jN= *_i32(a,uint32(af)+8)
cC= *_i32(a,uint32(u)+4)
if cC==0{goto u
}
cD= *_i32(a,uint32(u))
if cD==0{goto u
}
if uint32(cC-1)<uint32(cD+ag){goto u
}
jO= *_i32(a,uint32(u)+8)
cE=cD
cF=jO
ar:if ag!=0{goto b8
}
b9:jR= *_i32(a,uint32(u)+8)
jS= *_i32(a,uint32(u))
jT=0
*_u8(a,uint32(jR+jS+ag))=uint8(jT)
jU= *_i32(a,uint32(u))
*_i32(a,uint32(u))=jU+ag
jV= *_i32(a,uint32(af)+12)
fA=jV-1
*_i32(a,uint32(af)+12)=fA
if fA==0{goto ca
}
cb:jW=int32(*_u8(a,uint32(aX)))
cG=jW
goto bb
u:jP= *_i32(a,uint32(u)+8)
fx=ag+1024
aZ=Fn38025(m,jP,cC+fx)
a=m.M
*_i32(a,uint32(u)+8)=aZ
jQ= *_i32(a,uint32(u)+4)
*_i32(a,uint32(u)+4)=jQ+fx
fy= *_i32(a,uint32(u))
if fy!=0{cE=fy
cF=aZ
goto ar
}
fz=0
*_u8(a,uint32(aZ))=uint8(fz)
cE=fz
cF=aZ
goto ar
b8:base.MemoryCopy(m,cE+cF,jN,ag)
goto b9
ca:fB= *_i32(a,uint32(af)+8)
if fB!=0{goto cc
}
cd:Fn38023(m,af)
a=m.M
goto cb
cc:Fn38023(m,fB)
a=m.M
goto cd
as:kT= *_i32(a,uint32(az)+12)
f2=kT-1
*_i32(a,uint32(az)+12)=f2
if f2==0{goto ce
}
cf:goto bk
bj:kB=int32(*_u8(a,uint32(d+26)))
kC=Fn12065(m,kB,d+8,l0)
a=m.M
cX=Fn9978(m,kC,0,c)
a=m.M
kD=m.ExcPending
if kD!=0{goto a
}
z=b+8
a5=2
cY= *_i32(a,uint32(z)+4)
if cY==0{goto v
}
cZ= *_i32(a,uint32(z))
if cZ==0{goto v
}
if uint32(cY-1)<uint32(a5+cZ){goto v
}
kE= *_i32(a,uint32(z)+8)
c0=kE
c1=cZ
at:base.MemoryCopy(m,c0+c1,int32(9357935),a5)
kH= *_i32(a,uint32(z)+8)
kI= *_i32(a,uint32(z))
kJ=0
*_u8(a,uint32(kH+kI+a5))=uint8(kJ)
kK= *_i32(a,uint32(z))
*_i32(a,uint32(z))=kK+a5
A=b+8
ak= *_i32(a,uint32(cX))
kL= *_i32(a,uint32(cX)+8)
c2= *_i32(a,uint32(A)+4)
if c2==0{goto w
}
c3= *_i32(a,uint32(A))
if c3==0{goto w
}
if uint32(c2-1)<uint32(c3+ak){goto w
}
kM= *_i32(a,uint32(A)+8)
c4=c3
c5=kM
au:if ak!=0{goto cg
}
ch:kP= *_i32(a,uint32(A)+8)
kQ= *_i32(a,uint32(A))
kR=0
*_u8(a,uint32(kP+kQ+ak))=uint8(kR)
kS= *_i32(a,uint32(A))
*_i32(a,uint32(A))=kS+ak
az=cX
goto as
bi:ka=int32(*_u8(a,uint32(d+26)))
kb=Fn12065(m,ka,d+8,l0)
a=m.M
fI=0
a1=Fn9978(m,kb,fI,fI)
a=m.M
kc=m.ExcPending
if kc!=0{goto a
}
w=b+8
kd=91
cL= *_i32(a,uint32(w)+4)
if cL==0{goto x
}
cM= *_i32(a,uint32(w))
if cM==0{goto x
}
fJ=1
if uint32(cL-fJ)<uint32(cM+fJ){goto x
}
ke= *_i32(a,uint32(w)+8)
cN=ke
cO=cM
av: *_u8(a,uint32(cN+cO))=uint8(kd)
kh= *_i32(a,uint32(w)+8)
ki= *_i32(a,uint32(w))
fN=1
kj=0
*_u8(a,uint32(kh+ki+fN))=uint8(kj)
kk= *_i32(a,uint32(w))
*_i32(a,uint32(w))=kk+fN
if a1!=0{goto ci
}
cj:y=b+8
kt=93
cT= *_i32(a,uint32(y)+4)
if cT==0{goto y
}
cU= *_i32(a,uint32(y))
if cU==0{goto y
}
fR=1
if uint32(cT-fR)<uint32(cU+fR){goto y
}
ku= *_i32(a,uint32(y)+8)
cV=ku
cW=cU
aw: *_u8(a,uint32(cV+cW))=uint8(kt)
kx= *_i32(a,uint32(y)+8)
ky= *_i32(a,uint32(y))
fV=1
kz=0
*_u8(a,uint32(kx+ky+fV))=uint8(kz)
kA= *_i32(a,uint32(y))
*_i32(a,uint32(y))=kA+fV
az=a1
goto as
bc:fH=cG
goto bh
g:j2= *_i32(a,uint32(v)+8)
fC=ai+1024
a0=Fn38025(m,j2,cH+fC)
a=m.M
*_i32(a,uint32(v)+8)=a0
j3= *_i32(a,uint32(v)+4)
*_i32(a,uint32(v)+4)=j3+fC
fD= *_i32(a,uint32(v))
if fD!=0{cJ=fD
cK=a0
goto aa
}
fE=0
*_u8(a,uint32(a0))=uint8(fE)
cJ=fE
cK=a0
goto aa
bd:base.MemoryCopy(m,cJ+cK,j0,ai)
goto be
bf:fG= *_i32(a,uint32(ah)+8)
if fG!=0{goto ck
}
cl:Fn38023(m,ah)
a=m.M
goto bg
ck:Fn38023(m,fG)
a=m.M
goto cl
x:kf= *_i32(a,uint32(w)+8)
fK=1025
a2=Fn38025(m,kf,cL+fK)
a=m.M
*_i32(a,uint32(w)+8)=a2
kg= *_i32(a,uint32(w)+4)
*_i32(a,uint32(w)+4)=kg+fK
fL= *_i32(a,uint32(w))
if fL!=0{cN=a2
cO=fL
goto av
}
fM=0
*_u8(a,uint32(a2))=uint8(fM)
cN=a2
cO=fM
goto av
ci:x=b+8
aj= *_i32(a,uint32(a1))
kl= *_i32(a,uint32(a1)+8)
cP= *_i32(a,uint32(x)+4)
if cP==0{goto z
}
cQ= *_i32(a,uint32(x))
if cQ==0{goto z
}
if uint32(cP-1)<uint32(cQ+aj){goto z
}
km= *_i32(a,uint32(x)+8)
cR=cQ
cS=km
ax:if aj!=0{goto cm
}
cn:kp= *_i32(a,uint32(x)+8)
kq= *_i32(a,uint32(x))
kr=0
*_u8(a,uint32(kp+kq+aj))=uint8(kr)
ks= *_i32(a,uint32(x))
*_i32(a,uint32(x))=ks+aj
goto cj
z:kn= *_i32(a,uint32(x)+8)
fO=aj+1024
a3=Fn38025(m,kn,cP+fO)
a=m.M
*_i32(a,uint32(x)+8)=a3
ko= *_i32(a,uint32(x)+4)
*_i32(a,uint32(x)+4)=ko+fO
fP= *_i32(a,uint32(x))
if fP!=0{cR=fP
cS=a3
goto ax
}
fQ=0
*_u8(a,uint32(a3))=uint8(fQ)
cR=fQ
cS=a3
goto ax
cm:base.MemoryCopy(m,cR+cS,kl,aj)
goto cn
y:kv= *_i32(a,uint32(y)+8)
fS=1025
a4=Fn38025(m,kv,cT+fS)
a=m.M
*_i32(a,uint32(y)+8)=a4
kw= *_i32(a,uint32(y)+4)
*_i32(a,uint32(y)+4)=kw+fS
fT= *_i32(a,uint32(y))
if fT!=0{cV=a4
cW=fT
goto aw
}
fU=0
*_u8(a,uint32(a4))=uint8(fU)
cV=a4
cW=fU
goto aw
v:kF= *_i32(a,uint32(z)+8)
fW=1026
a6=Fn38025(m,kF,cY+fW)
a=m.M
*_i32(a,uint32(z)+8)=a6
kG= *_i32(a,uint32(z)+4)
*_i32(a,uint32(z)+4)=kG+fW
fX= *_i32(a,uint32(z))
if fX!=0{c0=a6
c1=fX
goto at
}
fY=0
*_u8(a,uint32(a6))=uint8(fY)
c0=a6
c1=fY
goto at
w:kN= *_i32(a,uint32(A)+8)
fZ=ak+1024
a7=Fn38025(m,kN,c2+fZ)
a=m.M
*_i32(a,uint32(A)+8)=a7
kO= *_i32(a,uint32(A)+4)
*_i32(a,uint32(A)+4)=kO+fZ
f0= *_i32(a,uint32(A))
if f0!=0{c4=f0
c5=a7
goto au
}
f1=0
*_u8(a,uint32(a7))=uint8(f1)
c4=f1
c5=a7
goto au
cg:base.MemoryCopy(m,c4+c5,kL,ak)
goto ch
ce:f3= *_i32(a,uint32(az)+8)
if f3!=0{goto co
}
cp:Fn38023(m,az)
a=m.M
goto cf
co:Fn38023(m,f3)
a=m.M
goto cp
bl:kV=int32(*_u8(a,uint32(d+52)))
if uint32((kV-83)&255)<6{d=d+28
goto a5
}
goto bm
bo:kW=int32(*_u8(a,uint32(l1)+25))
if kW==0{goto cq
}
cr:k4=int32(*_u8(a,uint32(l1)+26))
k5=Fn12065(m,k4,l1+8,l0)
a=m.M
C=b+8
ba=2
db= *_i32(a,uint32(C)+4)
if db==0{goto A
}
dc= *_i32(a,uint32(C))
if dc==0{goto A
}
if uint32(db-1)<uint32(ba+dc){goto A
}
k6= *_i32(a,uint32(C)+8)
dd=k6
de=dc
ay:base.MemoryCopy(m,dd+de,int32(9357935),ba)
k9= *_i32(a,uint32(C)+8)
la= *_i32(a,uint32(C))
lb=0
*_u8(a,uint32(k9+la+ba))=uint8(lb)
lc= *_i32(a,uint32(C))
*_i32(a,uint32(C))=lc+ba
D=b+8
ld= *_i32(a,uint32(k5))
gb=ld+20
al=Fn37997(m,gb)
a=m.M
df= *_i32(a,uint32(D)+4)
if df==0{goto B
}
dg= *_i32(a,uint32(D))
if dg==0{goto B
}
if uint32(df-1)<uint32(al+dg){goto B
}
le= *_i32(a,uint32(D)+8)
dh=le
di=dg
az:if al!=0{goto cs
}
ct:lh= *_i32(a,uint32(D)+8)
li= *_i32(a,uint32(D))
lj=0
*_u8(a,uint32(lh+li+al))=uint8(lj)
lk= *_i32(a,uint32(D))
*_i32(a,uint32(D))=lk+al
ll=int32(*_u8(a,uint32(l1)+24))
dj=ll
goto bp
cq:B=b+8
a8=5
c7= *_i32(a,uint32(B)+4)
if c7==0{goto C
}
c8= *_i32(a,uint32(B))
if c8==0{goto C
}
if uint32(c7-1)<uint32(a8+c8){goto C
}
kX= *_i32(a,uint32(B)+8)
c9=kX
da=c8
aA:base.MemoryCopy(m,c9+da,int32(8574055),a8)
k0= *_i32(a,uint32(B)+8)
k1= *_i32(a,uint32(B))
k2=0
*_u8(a,uint32(k0+k1+a8))=uint8(k2)
k3= *_i32(a,uint32(B))
*_i32(a,uint32(B))=k3+a8
goto cr
C:kY= *_i32(a,uint32(B)+8)
f5=1029
a9=Fn38025(m,kY,c7+f5)
a=m.M
*_i32(a,uint32(B)+8)=a9
kZ= *_i32(a,uint32(B)+4)
*_i32(a,uint32(B)+4)=kZ+f5
f6= *_i32(a,uint32(B))
if f6!=0{c9=a9
da=f6
goto aA
}
f7=0
*_u8(a,uint32(a9))=uint8(f7)
c9=a9
da=f7
goto aA
A:k7= *_i32(a,uint32(C)+8)
f8=1026
bb=Fn38025(m,k7,db+f8)
a=m.M
*_i32(a,uint32(C)+8)=bb
k8= *_i32(a,uint32(C)+4)
*_i32(a,uint32(C)+4)=k8+f8
f9= *_i32(a,uint32(C))
if f9!=0{dd=bb
de=f9
goto ay
}
ga=0
*_u8(a,uint32(bb))=uint8(ga)
dd=bb
de=ga
goto ay
B:lf= *_i32(a,uint32(D)+8)
gc=al+1024
bc=Fn38025(m,lf,df+gc)
a=m.M
*_i32(a,uint32(D)+8)=bc
lg= *_i32(a,uint32(D)+4)
*_i32(a,uint32(D)+4)=lg+gc
gd= *_i32(a,uint32(D))
if gd!=0{dh=bc
di=gd
goto az
}
ge=0
*_u8(a,uint32(bc))=uint8(ge)
dh=bc
di=ge
goto az
cs:base.MemoryCopy(m,dh+di,gb,al)
goto ct
bq:E=b+8
lm=int32(*_u8(a,uint32(l1)+25))
ln=Fn12065(m,lm,l1+4,l0)
a=m.M
lo= *_i32(a,uint32(ln))
gf=lo+20
am=Fn37997(m,gf)
a=m.M
dk= *_i32(a,uint32(E)+4)
if dk==0{goto D
}
dl= *_i32(a,uint32(E))
if dl==0{goto D
}
if uint32(dk-1)<uint32(am+dl){goto D
}
lp= *_i32(a,uint32(E)+8)
dm=lp
dn=dl
aB:if am!=0{goto cu
}
cv:ls= *_i32(a,uint32(E)+8)
lt= *_i32(a,uint32(E))
lu=0
*_u8(a,uint32(ls+lt+am))=uint8(lu)
lv= *_i32(a,uint32(E))
*_i32(a,uint32(E))=lv+am
lw=int32(*_u8(a,uint32(l1)+24))
do=lw
goto br
D:lq= *_i32(a,uint32(E)+8)
gg=am+1024
bd=Fn38025(m,lq,dk+gg)
a=m.M
*_i32(a,uint32(E)+8)=bd
lr= *_i32(a,uint32(E)+4)
*_i32(a,uint32(E)+4)=lr+gg
gh= *_i32(a,uint32(E))
if gh!=0{dm=bd
dn=gh
goto aB
}
gi=0
*_u8(a,uint32(bd))=uint8(gi)
dm=bd
dn=gi
goto aB
cu:base.MemoryCopy(m,dm+dn,gf,am)
goto cv
bs:lx=int32(*_u8(a,uint32(l1)+26))
ly=Fn12065(m,lx,l1+8,l0)
a=m.M
gj=0
an=Fn9978(m,ly,gj,gj)
a=m.M
lz=m.ExcPending
if lz!=0{goto a
}
F=b+8
lA=91
dp= *_i32(a,uint32(F)+4)
if dp==0{goto E
}
dq= *_i32(a,uint32(F))
if dq==0{goto E
}
gk=1
if uint32(dp-gk)<uint32(dq+gk){goto E
}
lB= *_i32(a,uint32(F)+8)
dr=lB
ds=dq
aC: *_u8(a,uint32(dr+ds))=uint8(lA)
lE= *_i32(a,uint32(F)+8)
lF= *_i32(a,uint32(F))
gp=1
lG=0
*_u8(a,uint32(lE+lF+gp))=uint8(lG)
lH= *_i32(a,uint32(F))
*_i32(a,uint32(F))=lH+gp
G=b+8
ao= *_i32(a,uint32(an))
lI= *_i32(a,uint32(an)+8)
dt= *_i32(a,uint32(G)+4)
if dt==0{goto F
}
du= *_i32(a,uint32(G))
if du==0{goto F
}
if uint32(dt-1)<uint32(du+ao){goto F
}
lJ= *_i32(a,uint32(G)+8)
dv=du
dw=lJ
aD:if ao!=0{goto cw
}
cx:lM= *_i32(a,uint32(G)+8)
lN= *_i32(a,uint32(G))
lO=0
*_u8(a,uint32(lM+lN+ao))=uint8(lO)
lP= *_i32(a,uint32(G))
*_i32(a,uint32(G))=lP+ao
H=b+8
lQ=93
dx= *_i32(a,uint32(H)+4)
if dx==0{goto G
}
dy= *_i32(a,uint32(H))
if dy==0{goto G
}
gt=1
if uint32(dx-gt)<uint32(dy+gt){goto G
}
lR= *_i32(a,uint32(H)+8)
dz=lR
dA=dy
aE: *_u8(a,uint32(dz+dA))=uint8(lQ)
lU= *_i32(a,uint32(H)+8)
lV= *_i32(a,uint32(H))
gx=1
lW=0
*_u8(a,uint32(lU+lV+gx))=uint8(lW)
lX= *_i32(a,uint32(H))
*_i32(a,uint32(H))=lX+gx
lY= *_i32(a,uint32(an)+12)
gy=lY-1
*_i32(a,uint32(an)+12)=gy
if gy==0{goto cy
}
cz:lZ=int32(*_u8(a,uint32(l1)+24))
dB=lZ
goto bt
E:lC= *_i32(a,uint32(F)+8)
gl=1025
be=Fn38025(m,lC,dp+gl)
a=m.M
*_i32(a,uint32(F)+8)=be
lD= *_i32(a,uint32(F)+4)
*_i32(a,uint32(F)+4)=lD+gl
gm= *_i32(a,uint32(F))
if gm!=0{dr=be
ds=gm
goto aC
}
gn=0
*_u8(a,uint32(be))=uint8(gn)
dr=be
ds=gn
goto aC
F:lK= *_i32(a,uint32(G)+8)
gq=ao+1024
bf=Fn38025(m,lK,dt+gq)
a=m.M
*_i32(a,uint32(G)+8)=bf
lL= *_i32(a,uint32(G)+4)
*_i32(a,uint32(G)+4)=lL+gq
gr= *_i32(a,uint32(G))
if gr!=0{dv=gr
dw=bf
goto aD
}
gs=0
*_u8(a,uint32(bf))=uint8(gs)
dv=gs
dw=bf
goto aD
cw:base.MemoryCopy(m,dv+dw,lI,ao)
goto cx
G:lS= *_i32(a,uint32(H)+8)
gu=1025
bg=Fn38025(m,lS,dx+gu)
a=m.M
*_i32(a,uint32(H)+8)=bg
lT= *_i32(a,uint32(H)+4)
*_i32(a,uint32(H)+4)=lT+gu
gv= *_i32(a,uint32(H))
if gv!=0{dz=bg
dA=gv
goto aE
}
gw=0
*_u8(a,uint32(bg))=uint8(gw)
dz=bg
dA=gw
goto aE
cy:gz= *_i32(a,uint32(an)+8)
if gz!=0{goto cA
}
cB:Fn38023(m,an)
a=m.M
goto cz
cA:Fn38023(m,gz)
a=m.M
goto cB
bu:l2=int32(*_u8(a,uint32(l1)+26))
l3=Fn12065(m,l2,l1+8,l0)
a=m.M
ap=Fn9978(m,l3,0,c)
a=m.M
l4=m.ExcPending
if l4!=0{goto a
}
l5=int32(*_u8(a,uint32(l1)+25))
if l5==0{goto cC
}
J=b+8
bj=2
dG= *_i32(a,uint32(J)+4)
if dG==0{goto H
}
dH= *_i32(a,uint32(J))
if dH==0{goto H
}
if uint32(dG-1)<uint32(bj+dH){goto H
}
md= *_i32(a,uint32(J)+8)
dI=md
dJ=dH
aF:base.MemoryCopy(m,dI+dJ,int32(9357935),bj)
mg= *_i32(a,uint32(J)+8)
mh= *_i32(a,uint32(J))
mi=0
*_u8(a,uint32(mg+mh+bj))=uint8(mi)
mj= *_i32(a,uint32(J))
*_i32(a,uint32(J))=mj+bj
cD:K=b+8
aq= *_i32(a,uint32(ap))
mk= *_i32(a,uint32(ap)+8)
dK= *_i32(a,uint32(K)+4)
if dK==0{goto I
}
dL= *_i32(a,uint32(K))
if dL==0{goto I
}
if uint32(dK-1)<uint32(dL+aq){goto I
}
ml= *_i32(a,uint32(K)+8)
dM=dL
dN=ml
aG:if aq!=0{goto cE
}
cF:mo= *_i32(a,uint32(K)+8)
mp= *_i32(a,uint32(K))
mq=0
*_u8(a,uint32(mo+mp+aq))=uint8(mq)
mr= *_i32(a,uint32(K))
*_i32(a,uint32(K))=mr+aq
ms= *_i32(a,uint32(ap)+12)
gJ=ms-1
*_i32(a,uint32(ap)+12)=gJ
if gJ==0{goto cG
}
cH:mt=int32(*_u8(a,uint32(l1)+24))
dO=mt
goto bv
cC:I=b+8
bh=7
dC= *_i32(a,uint32(I)+4)
if dC==0{goto J
}
dD= *_i32(a,uint32(I))
if dD==0{goto J
}
if uint32(dC-1)<uint32(bh+dD){goto J
}
l6= *_i32(a,uint32(I)+8)
dE=l6
dF=dD
aH:base.MemoryCopy(m,dE+dF,int32(9357922),bh)
l9= *_i32(a,uint32(I)+8)
ma= *_i32(a,uint32(I))
mb=0
*_u8(a,uint32(l9+ma+bh))=uint8(mb)
mc= *_i32(a,uint32(I))
*_i32(a,uint32(I))=mc+bh
goto cD
J:l7= *_i32(a,uint32(I)+8)
gA=1031
bi=Fn38025(m,l7,dC+gA)
a=m.M
*_i32(a,uint32(I)+8)=bi
l8= *_i32(a,uint32(I)+4)
*_i32(a,uint32(I)+4)=l8+gA
gB= *_i32(a,uint32(I))
if gB!=0{dE=bi
dF=gB
goto aH
}
gC=0
*_u8(a,uint32(bi))=uint8(gC)
dE=bi
dF=gC
goto aH
H:me= *_i32(a,uint32(J)+8)
gD=1026
bk=Fn38025(m,me,dG+gD)
a=m.M
*_i32(a,uint32(J)+8)=bk
mf= *_i32(a,uint32(J)+4)
*_i32(a,uint32(J)+4)=mf+gD
gE= *_i32(a,uint32(J))
if gE!=0{dI=bk
dJ=gE
goto aF
}
gF=0
*_u8(a,uint32(bk))=uint8(gF)
dI=bk
dJ=gF
goto aF
I:mm= *_i32(a,uint32(K)+8)
gG=aq+1024
bl=Fn38025(m,mm,dK+gG)
a=m.M
*_i32(a,uint32(K)+8)=bl
mn= *_i32(a,uint32(K)+4)
*_i32(a,uint32(K)+4)=mn+gG
gH= *_i32(a,uint32(K))
if gH!=0{dM=gH
dN=bl
goto aG
}
gI=0
*_u8(a,uint32(bl))=uint8(gI)
dM=gI
dN=bl
goto aG
cE:base.MemoryCopy(m,dM+dN,mk,aq)
goto cF
cG:gK= *_i32(a,uint32(ap)+8)
if gK!=0{goto cI
}
cJ:Fn38023(m,ap)
a=m.M
goto cH
cI:Fn38023(m,gK)
a=m.M
goto cJ
bw:mu=int32(*_u8(a,uint32(l1)+25))
mv=Fn12065(m,mu,l1+4,l0)
a=m.M
ar=Fn9978(m,mv,0,c)
a=m.M
mw=m.ExcPending
if mw!=0{goto a
}
L=b+8
bm=6
dP= *_i32(a,uint32(L)+4)
if dP==0{goto K
}
dQ= *_i32(a,uint32(L))
if dQ==0{goto K
}
if uint32(dP-1)<uint32(bm+dQ){goto K
}
mx= *_i32(a,uint32(L)+8)
dR=mx
dS=dQ
aI:base.MemoryCopy(m,dR+dS,int32(9362323),bm)
mA= *_i32(a,uint32(L)+8)
mB= *_i32(a,uint32(L))
mC=0
*_u8(a,uint32(mA+mB+bm))=uint8(mC)
mD= *_i32(a,uint32(L))
*_i32(a,uint32(L))=mD+bm
N=b+8
as= *_i32(a,uint32(ar))
mE= *_i32(a,uint32(ar)+8)
dT= *_i32(a,uint32(N)+4)
if dT==0{goto L
}
dU= *_i32(a,uint32(N))
if dU==0{goto L
}
if uint32(dT-1)<uint32(dU+as){goto L
}
mF= *_i32(a,uint32(N)+8)
dV=dU
dW=mF
aJ:if as!=0{goto cK
}
cL:mI= *_i32(a,uint32(N)+8)
mJ= *_i32(a,uint32(N))
mK=0
*_u8(a,uint32(mI+mJ+as))=uint8(mK)
mL= *_i32(a,uint32(N))
*_i32(a,uint32(N))=mL+as
mM= *_i32(a,uint32(ar)+12)
gR=mM-1
*_i32(a,uint32(ar)+12)=gR
if gR==0{goto cM
}
cN:mN=int32(*_u8(a,uint32(l1)+24))
gT=mN
goto bx
K:my= *_i32(a,uint32(L)+8)
gL=1030
bn=Fn38025(m,my,dP+gL)
a=m.M
*_i32(a,uint32(L)+8)=bn
mz= *_i32(a,uint32(L)+4)
*_i32(a,uint32(L)+4)=mz+gL
gM= *_i32(a,uint32(L))
if gM!=0{dR=bn
dS=gM
goto aI
}
gN=0
*_u8(a,uint32(bn))=uint8(gN)
dR=bn
dS=gN
goto aI
L:mG= *_i32(a,uint32(N)+8)
gO=as+1024
bo=Fn38025(m,mG,dT+gO)
a=m.M
*_i32(a,uint32(N)+8)=bo
mH= *_i32(a,uint32(N)+4)
*_i32(a,uint32(N)+4)=mH+gO
gP= *_i32(a,uint32(N))
if gP!=0{dV=gP
dW=bo
goto aJ
}
gQ=0
*_u8(a,uint32(bo))=uint8(gQ)
dV=gQ
dW=bo
goto aJ
cK:base.MemoryCopy(m,dV+dW,mE,as)
goto cL
cM:gS= *_i32(a,uint32(ar)+8)
if gS!=0{goto cO
}
cP:Fn38023(m,ar)
a=m.M
goto cN
cO:Fn38023(m,gS)
a=m.M
goto cP
ac:mX=int32(*_u8(a,uint32(c6)+26))
mY=Fn12065(m,mX,c6+8,l0)
a=m.M
gX=0
at=Fn9978(m,mY,gX,gX)
a=m.M
mZ=m.ExcPending
if mZ!=0{goto a
}
P=b+8
m0=91
d1= *_i32(a,uint32(P)+4)
if d1==0{goto M
}
d2= *_i32(a,uint32(P))
if d2==0{goto M
}
gY=1
if uint32(d1-gY)<uint32(d2+gY){goto M
}
m1= *_i32(a,uint32(P)+8)
d3=m1
d4=d2
aK: *_u8(a,uint32(d3+d4))=uint8(m0)
m4= *_i32(a,uint32(P)+8)
m5= *_i32(a,uint32(P))
g2=1
m6=0
*_u8(a,uint32(m4+m5+g2))=uint8(m6)
m7= *_i32(a,uint32(P))
*_i32(a,uint32(P))=m7+g2
Q=b+8
au= *_i32(a,uint32(at))
m8= *_i32(a,uint32(at)+8)
d5= *_i32(a,uint32(Q)+4)
if d5==0{goto N
}
d6= *_i32(a,uint32(Q))
if d6==0{goto N
}
if uint32(d5-1)<uint32(d6+au){goto N
}
m9= *_i32(a,uint32(Q)+8)
d7=d6
d8=m9
aL:if au!=0{goto cQ
}
cR:nc= *_i32(a,uint32(Q)+8)
nd= *_i32(a,uint32(Q))
ne=0
*_u8(a,uint32(nc+nd+au))=uint8(ne)
nf= *_i32(a,uint32(Q))
*_i32(a,uint32(Q))=nf+au
R=b+8
ng=93
d9= *_i32(a,uint32(R)+4)
if d9==0{goto O
}
ea= *_i32(a,uint32(R))
if ea==0{goto O
}
g6=1
if uint32(d9-g6)<uint32(ea+g6){goto O
}
nh= *_i32(a,uint32(R)+8)
eb=nh
ec=ea
aM: *_u8(a,uint32(eb+ec))=uint8(ng)
nk= *_i32(a,uint32(R)+8)
nl= *_i32(a,uint32(R))
ha=1
nm=0
*_u8(a,uint32(nk+nl+ha))=uint8(nm)
nn= *_i32(a,uint32(R))
*_i32(a,uint32(R))=nn+ha
no= *_i32(a,uint32(at)+12)
hb=no-1
*_i32(a,uint32(at)+12)=hb
if hb==0{goto cS
}
cT:goto ab
h:mR= *_i32(a,uint32(O)+8)
gU=1026
bq=Fn38025(m,mR,dX+gU)
a=m.M
*_i32(a,uint32(O)+8)=bq
mS= *_i32(a,uint32(O)+4)
*_i32(a,uint32(O)+4)=mS+gU
gV= *_i32(a,uint32(O))
if gV!=0{dZ=bq
d0=gV
goto ad
}
gW=0
*_u8(a,uint32(bq))=uint8(gW)
dZ=bq
d0=gW
goto ad
M:m2= *_i32(a,uint32(P)+8)
gZ=1025
br=Fn38025(m,m2,d1+gZ)
a=m.M
*_i32(a,uint32(P)+8)=br
m3= *_i32(a,uint32(P)+4)
*_i32(a,uint32(P)+4)=m3+gZ
g0= *_i32(a,uint32(P))
if g0!=0{d3=br
d4=g0
goto aK
}
g1=0
*_u8(a,uint32(br))=uint8(g1)
d3=br
d4=g1
goto aK
N:na= *_i32(a,uint32(Q)+8)
g3=au+1024
bs=Fn38025(m,na,d5+g3)
a=m.M
*_i32(a,uint32(Q)+8)=bs
nb= *_i32(a,uint32(Q)+4)
*_i32(a,uint32(Q)+4)=nb+g3
g4= *_i32(a,uint32(Q))
if g4!=0{d7=g4
d8=bs
goto aL
}
g5=0
*_u8(a,uint32(bs))=uint8(g5)
d7=g5
d8=bs
goto aL
cQ:base.MemoryCopy(m,d7+d8,m8,au)
goto cR
O:ni= *_i32(a,uint32(R)+8)
g7=1025
bt=Fn38025(m,ni,d9+g7)
a=m.M
*_i32(a,uint32(R)+8)=bt
nj= *_i32(a,uint32(R)+4)
*_i32(a,uint32(R)+4)=nj+g7
g8= *_i32(a,uint32(R))
if g8!=0{eb=bt
ec=g8
goto aM
}
g9=0
*_u8(a,uint32(bt))=uint8(g9)
eb=bt
ec=g9
goto aM
cS:hc= *_i32(a,uint32(at)+8)
if hc!=0{goto cU
}
cV:Fn38023(m,at)
a=m.M
goto cT
cU:Fn38023(m,hc)
a=m.M
goto cV
by:S=b+8
nq=int32(*_u8(a,uint32(l1)+25))
nr=Fn12065(m,nq,l1+4,l0)
a=m.M
ns= *_i32(a,uint32(nr))
hd=ns+20
av=Fn37997(m,hd)
a=m.M
ed= *_i32(a,uint32(S)+4)
if ed==0{goto P
}
ee= *_i32(a,uint32(S))
if ee==0{goto P
}
if uint32(ed-1)<uint32(av+ee){goto P
}
nt= *_i32(a,uint32(S)+8)
ef=nt
eg=ee
aN:if av!=0{goto cW
}
cX:nw= *_i32(a,uint32(S)+8)
nx= *_i32(a,uint32(S))
ny=0
*_u8(a,uint32(nw+nx+av))=uint8(ny)
nz= *_i32(a,uint32(S))
*_i32(a,uint32(S))=nz+av
goto bz
P:nu= *_i32(a,uint32(S)+8)
he=av+1024
bu=Fn38025(m,nu,ed+he)
a=m.M
*_i32(a,uint32(S)+8)=bu
nv= *_i32(a,uint32(S)+4)
*_i32(a,uint32(S)+4)=nv+he
hf= *_i32(a,uint32(S))
if hf!=0{ef=bu
eg=hf
goto aN
}
hg=0
*_u8(a,uint32(bu))=uint8(hg)
ef=bu
eg=hg
goto aN
cW:base.MemoryCopy(m,ef+eg,hd,av)
goto cX
}
func Fn13677(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var T,aR,aS,aT,J,U,K,V,aU,W,k,aV,aW,X,aX,aY int32
var aZ,a0,a1,Y,a2,a3,z,a4,L,a5,u,A,f,Z,aa,ab int32
var a6,N,a7,v,a8,a9,ba,bb,bc,ac,bd,be,ad,bf,ae,bg int32
var bh,af,bi,O,c,b,G,e,d,w,bj,bk,o,bl,ag,bm int32
var ah,bn,ai,bo,aj,ak,bp,bq,al,am,br,B,bs,bt,p,bu int32
var an,bv,ao,bw,ap,bx,aq,ar,by,bz,as,at,bA,P,Q,au int32
var bB,av,bC,bD,bE,aw,bF,ax,bG,q,bH,bI,r,bJ,ay,bK int32
var az,bL,aA,bM,aB,aC,bN,bO,aD,bP,C,bQ,bR,x,bS,bT int32
var aE,aF,bU,bV,D,aG,bW,bX,aH,bY,h,bZ,aI,b0,s,b1 int32
var aJ,b2,aK,b3,aL,b4,aM,aN,b5,g,i,l,n,b6,aO,b7 int32
var R,E,F,b8,b9,aP,ca,H,I,y,S,cb,cc,aQ,cd,t int32
var j,ce int32
T=0
aR=m.G0
aS=m.G4
if aR-aS<65536{goto B
}
aT=m.G0
m.G0=aT-32
J=int32(*_u8(a,uint32(l1)+8))
if J!=6{goto C
}
a5= *_i32(a,uint32(l1))
u=l1
A=T
f=a5
i:Z=int32(*_u8(a,uint32(l2)+8))
if Z!=6{goto D
}
N=l2
E:a7= *_i32(a,uint32(N))
O=N
c=f
b=a7
G=u
e=A
d=0
q:w= *_i32(a,uint32(c)+16)
if w==0{goto F
}
B= *_i32(a,uint32(b)+16)
if B==0{goto G
}
Q= *_i32(a,uint32(c)+4)
if uint32(-25-B)<uint32(w){goto H
}
q=w+B
bH= *_i32(a,uint32(b)+4)
if l0==G{goto I
}
h=Fn11462(m,(q+28)&-8)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
*_i32(a,uint32(h)+16)=q
*_i64(a,uint32(h)+8)=0
*_i64(a,uint32(h))=94489280513
if w!=0{goto J
}
K:if l0!=l1{g=h
i=b
l=d
n=e
goto c
}
b0=int32(*_u8(a,uint32(l0)+9))
if b0==0{g=h
i=b
l=d
n=e
goto c
}
s= *_i32(a,uint32(l0))
b1= *_i32(a,uint32(s))
aJ=b1-1
*_i32(a,uint32(s))=aJ
if aJ==0{goto L
}
aK= *_i32(a,uint32(s)+4)
if aK==26{goto M
}
aM=s
aN=aK
N:if aN&-1008!=0{g=h
i=b
l=d
n=e
goto c
}
Fn13207(m,aM)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
g=h
i=b
l=d
n=e
c:b6= *_i32(a,uint32(g)+4)
*_i32(a,uint32(g)+4)=b6|Q&bH&512
*_i32(a,uint32(l0)+8)=262
*_i32(a,uint32(l0))=g
aO=g+20
if B!=0{goto O
}
P:b7=0
*_u8(a,uint32(aO+q))=uint8(b7)
if n!=0{E=i
F=l
goto j
}
H=i
I=l
k:if I!=0{y=H
goto l
}
j=0
b:ce=m.G0
m.G0=ce+32
return j
B:base.Wasm_trap_unreachable()
for{}
d:j=t
goto b
Q:O=l2
c=z
b=z
G=l2
e=L
d=0
goto q
C:if J!=10{W=J
k=l1
goto r
}
U= *_i32(a,uint32(l1))
K=U+8
V=int32(*_u8(a,uint32(U)+16))
if V!=6{W=V
k=K
goto r
}
aU= *_i32(a,uint32(K))
u=K
A=T
f=aU
goto i
r:if W!=8{goto s
}
aV= *_i32(a,uint32(k))
aW= *_i32(a,uint32(aV)+20)
X= *_i32(a,uint32(aW)+92)
if X==0{goto s
}
aX=m.T0[X].(func(*base.Module,int32,int32,int32,int32)int32)(m,8,l0,k,l2)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if aX==0{j=0
goto b
}
m:z=Fn13649(m,k)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if z==0{goto R
}
L=1
if l0!=k{u=k
A=L
f=z
goto i
}
if l2==k{goto Q
}
u=k
A=L
f=z
goto i
s:aZ=int32(*_u8(a,uint32(l2)+8))
if aZ!=8{goto m
}
a0= *_i32(a,uint32(l2))
a1= *_i32(a,uint32(a0)+20)
Y= *_i32(a,uint32(a1)+92)
if Y==0{goto m
}
a2=m.T0[Y].(func(*base.Module,int32,int32,int32,int32)int32)(m,8,l0,k,l2)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if a2!=0{goto m
}
j=0
goto b
a:return 0
R:if l0==l1{t= -1
goto d
}
*_i32(a,uint32(l0)+8)=0
j= -1
goto b
t:if A!=0{goto u
}
a8=int32(*_u8(a,uint32(f)+4))
if a8&64!=0{goto u
}
a9= *_i32(a,uint32(f))
*_i32(a,uint32(f))=a9+1
u:ba=int32(*_u8(a,uint32(v)+8))
if ba!=8{goto n
}
bb= *_i32(a,uint32(v))
bc= *_i32(a,uint32(bb)+20)
ac= *_i32(a,uint32(bc)+92)
if ac==0{goto n
}
bd=m.T0[ac].(func(*base.Module,int32,int32,int32,int32)int32)(m,8,l0,u,v)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if bd!=0{goto n
}
j=0
goto b
D:if Z!=10{v=l2
goto t
}
aa= *_i32(a,uint32(l2))
ab=aa+8
a6=int32(*_u8(a,uint32(aa)+16))
if a6!=6{v=ab
goto t
}
N=ab
goto E
n:ad=Fn13649(m,v)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if ad!=0{goto S
}
bg=int32(*_u8(a,uint32(f)+4))
if bg&64!=0{goto v
}
bh= *_i32(a,uint32(f))
af=bh-1
*_i32(a,uint32(f))=af
if af!=0{goto v
}
Fn11415(m,f)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
v:if l0==l1{t= -1
goto d
}
*_i32(a,uint32(l0)+8)=0
j= -1
goto b
S:ae=1
O=v
c=f
b=ad
G=u
e=ae
d=ae
goto q
l:S=0
cb=int32(*_u8(a,uint32(y)+4))
if cb&64!=0{t=S
goto d
}
cc= *_i32(a,uint32(y))
aQ=cc-1
*_i32(a,uint32(y))=aQ
if aQ!=0{t=S
goto d
}
Fn11415(m,y)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
t=S
goto d
j:b8=int32(*_u8(a,uint32(c)+4))
if b8&64!=0{H=E
I=F
goto k
}
b9= *_i32(a,uint32(c))
aP=b9-1
*_i32(a,uint32(c))=aP
if aP!=0{H=E
I=F
goto k
}
Fn11415(m,c)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
if F!=0{y=E
goto l
}
j=0
goto b
o:R=0
if e==R{t=R
goto d
}
E=b
F=R
goto j
g:g=D
i=D
l=0
n=aG
goto c
w:if e==0{H=b
I=d
goto k
}
E=b
F=d
goto j
F:if l0==O{goto T
}
U:if l0!=l1{goto e
}
bk=int32(*_u8(a,uint32(l0)+9))
if bk==0{goto e
}
o= *_i32(a,uint32(l0))
bl= *_i32(a,uint32(o))
ag=bl-1
*_i32(a,uint32(o))=ag
if ag==0{goto V
}
ah= *_i32(a,uint32(o)+4)
if ah==26{goto W
}
aj=o
ak=ah
X:if ak&-1008!=0{goto e
}
Fn13207(m,aj)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
e: *_i32(a,uint32(l0))=b
bq= *_i32(a,uint32(b)+4)
al=bq&64
if d!=0{goto Y
}
if al!=0{goto Z
}
br= *_i32(a,uint32(b))
*_i32(a,uint32(b))=br+1
*_i32(a,uint32(l0)+8)=262
goto o
T:bj=int32(*_u8(a,uint32(l0)+8))
if bj==6{goto w
}
goto U
V:Fn13802(m,o)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
goto e
W:bn=int32(*_u8(a,uint32(o)+17))
if bn&2==0{goto e
}
ai= *_i32(a,uint32(o)+8)
bo= *_i32(a,uint32(ai)+4)
aj=ai
ak=bo
goto X
Y:if al!=0{goto aa
}
am=262
ab: *_i32(a,uint32(l0)+8)=am
goto o
aa:am=6
goto ab
Z: *_i32(a,uint32(l0)+8)=6
goto o
G:if l0==G{goto ac
}
ad:if l0!=l1{goto f
}
bt=int32(*_u8(a,uint32(l0)+9))
if bt==0{goto f
}
p= *_i32(a,uint32(l0))
bu= *_i32(a,uint32(p))
an=bu-1
*_i32(a,uint32(p))=an
if an==0{goto ae
}
ao= *_i32(a,uint32(p)+4)
if ao==26{goto af
}
aq=p
ar=ao
ag:if ar&-1008!=0{goto f
}
Fn13207(m,aq)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
f: *_i32(a,uint32(l0))=c
bz= *_i32(a,uint32(c)+4)
as=bz&64
if as!=0{goto ah
}
at=262
ai:if e!=0{P=at
goto x
}
if as!=0{P=6
goto x
}
bA= *_i32(a,uint32(c))
*_i32(a,uint32(c))=bA+1
P=262
x: *_i32(a,uint32(l0)+8)=P
if d!=0{y=b
goto l
}
j=0
goto b
ac:bs=int32(*_u8(a,uint32(l0)+8))
if bs==6{goto w
}
goto ad
ae:Fn13802(m,p)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
goto f
af:bw=int32(*_u8(a,uint32(p)+17))
if bw&2==0{goto f
}
ap= *_i32(a,uint32(p)+8)
bx= *_i32(a,uint32(ap)+4)
aq=ap
ar=bx
goto ag
ah:at=6
goto ai
H:au=0
if e&base.B2i32(Q&64==au)==au{goto y
}
bB= *_i32(a,uint32(c))
av=bB-1
*_i32(a,uint32(c))=av
if av!=0{goto y
}
Fn11415(m,c)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
y:if d==0{goto p
}
bD=int32(*_u8(a,uint32(b)+4))
if bD&64!=0{goto p
}
bE= *_i32(a,uint32(b))
aw=bE-1
*_i32(a,uint32(b))=aw
if aw!=0{goto p
}
Fn11415(m,b)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
p:ax=0
Fn13876(m,ax,8435332,ax)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
if l0==l1{t= -1
goto d
}
*_i32(a,uint32(l0)+8)=0
j= -1
goto b
I:if e!=0{goto aj
}
aD=Q
ak:if aD&64!=0{goto z
}
bP= *_i32(a,uint32(c))
if bP!=1{goto z
}
C=Fn11467(m,c,1,q,24)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
*_i64(a,uint32(C)+8)=0
*_i32(a,uint32(C)+16)=q
bR= *_i32(a,uint32(C)+4)
*_i32(a,uint32(C)+4)=bR& -513
D=C
A:aG=0
if c!=b{g=D
i=b
l=d
n=aG
goto c
}
if d==0{goto g
}
bW=int32(*_u8(a,uint32(b)+4))
if bW&64!=0{goto g
}
bX= *_i32(a,uint32(b))
aH=bX-1
*_i32(a,uint32(b))=aH
if aH!=0{goto g
}
Fn11415(m,b)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
goto g
z:x=Fn11462(m,(q+28)&-8)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
*_i32(a,uint32(x)+16)=q
*_i64(a,uint32(x))=94489280513
*_i64(a,uint32(x)+8)=0
bT= *_i32(a,uint32(c)+16)
aE=bT+1
if aE!=0{goto al
}
am:bU=int32(*_u8(a,uint32(c)+4))
if bU&64!=0{D=x
goto A
}
bV= *_i32(a,uint32(c))
*_i32(a,uint32(c))=bV-1
D=x
goto A
aj:bI=int32(*_u8(a,uint32(l0)+9))
if bI==0{goto h
}
r= *_i32(a,uint32(l0))
bJ= *_i32(a,uint32(r))
ay=bJ-1
*_i32(a,uint32(r))=ay
if ay==0{goto an
}
az= *_i32(a,uint32(r)+4)
if az==26{goto ao
}
aB=r
aC=az
ap:if aC&-1008!=0{goto h
}
Fn13207(m,aB)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
h: *_i32(a,uint32(l0)+8)=1
bO= *_i32(a,uint32(c)+4)
aD=bO
goto ak
an:Fn13802(m,r)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
goto h
ao:bL=int32(*_u8(a,uint32(r)+17))
if bL&2==0{goto h
}
aA= *_i32(a,uint32(r)+8)
bM= *_i32(a,uint32(aA)+4)
aB=aA
aC=bM
goto ap
al:aF=20
base.MemoryCopy(m,x+aF,c+aF,aE)
goto am
J:aI=20
base.MemoryCopy(m,h+aI,c+aI,w)
goto K
L:Fn13802(m,s)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
g=h
i=b
l=d
n=e
goto c
M:b3=int32(*_u8(a,uint32(s)+17))
if b3&2==0{g=h
i=b
l=d
n=e
goto c
}
aL= *_i32(a,uint32(s)+8)
b4= *_i32(a,uint32(aL)+4)
aM=aL
aN=b4
goto N
O:base.MemoryCopy(m,aO+w,i+20,B)
goto P
}
func Fn15331(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var aM,b,c,aN,aO,f,aP,aQ,aR,aS,aT,aU,aV,X,aW,aX int32
var g,aY,aZ,a0,a1,w,Y,a2,a3,Z,a4,a5,aa,a6,a7,ab int32
var a8,a9,ba,bb,x,bc,bd,be,bf,bg,bh,bi,bj,bk,bl,bm int32
var bn,bo,bp,ac,bq,br,bs,bt,bu,h,bv,q,bw,bx,by,bz int32
var bA,bB,y,ad,bC,bD,ae,bE,bF,af,bG,bH,ag,bI,bJ,bK int32
var bL,bM,bN,bO,z,bP,bQ,bR,bS,bT,bU,bV,bW,bX,bY,bZ int32
var b0,ah,ai,b1,b2,aj,k,b3,A,B,C,ak,b4,al,l,D int32
var am,E,F,G,H,an,b5,ao,n,b6,ap,b7,I,b8,aq,b9 int32
var ca,d,cb,cc,cd,ce,cf,cg,ch,ci,r,cj,ck,cl,cm,J int32
var cn,co,K,s,cp,ar,as,cq,cr,cs,at,ct,cu,cv,L,cw int32
var cx,cy,cz,cA,cB,cC,cD,cE,cF,cG,cH,cI,cJ,cK,cL,cM int32
var cN,t,cO,cP,i,au,N,O,av,cQ,aw,u,o,cR,ax,P int32
var Q,R,ay,az,S,aA,T,cS,cT,cU,cV,cW,cX,aB,cY,cZ int32
var c0,c1,c2,aC,U,j,aD,p,V,c3,c4,aE,c5,W,aF,c6 int32
var c7,aG,v,aH,aI,c8,c9,aJ,aK,da,e,db,dc,dd,aL,de int32
var df int32
_,_,_=cU,c1,dc
aM=m.G0
b=aM-128
m.G0=b
c=Fn15349(m,l1,b+124)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if c==0{goto y
}
f= *_i32(a,uint32(b)+124)
if f==0{goto z
}
bj=int32(*_u8(a,uint32(f)))
if bj!=120{goto e
}
bk=int32(*_u8(a,uint32(f)+1))
if bk!=109{goto e
}
bl=int32(*_u8(a,uint32(f)+2))
if bl!=108{goto e
}
bm=int32(*_u8(a,uint32(f)+3))
if bm!=110{goto e
}
bn=int32(*_u8(a,uint32(f)+4))
if bn!=115{goto e
}
bo=int32(*_u8(a,uint32(f)+5))
if bo!=0{goto e
}
bp= *_i32(a,uint32(l0)+16)
if bp!=0{h=l2
goto r
}
ac=Fn15202(m,l0,l2)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if ac!=0{h=ac
goto r
}
Fn15273(m,l0)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
bs= *_i32(a,uint32(b)+124)
bt= *(*int32)(unsafe.Add(a,_consts[35]))
m.T0[bt].(func(*base.Module,int32))(m,bs)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
c:m.G0=b+128
return
a:return
y:Fn15273(m,l0)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto c
b:aL= *_i32(a,uint32(b)+124)
if aL==0{goto c
}
de= *(*int32)(unsafe.Add(a,_consts[35]))
m.T0[de].(func(*base.Module,int32))(m,aL)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
goto c
i:b9= *_i32(a,uint32(l0)+52)
ca= *_i32(a,uint32(b)+120)
d=Fn15374(m,b9,ca,c,0)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
if d==0{goto A
}
cd= *_i32(a,uint32(l0)+16)
if cd==0{goto B
}
if l2==0{goto j
}
ci= *_i32(a,uint32(l0)+8)
r=Fn15368(m,ci,l2)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
*_i32(a,uint32(d)+12)=r
if r==0{goto C
}
*_i32(a,uint32(r)+20)=d
*_i32(a,uint32(d)+16)=r
j:cl= *_i32(a,uint32(l0)+104)
if cl==0{goto k
}
cm= *_i32(a,uint32(l0)+12)
if cm==0{goto k
}
J= *_i32(a,uint32(l0)+8)
if J==0{goto k
}
cn= *_i32(a,uint32(J)+44)
if cn==0{goto k
}
co= *_i32(a,uint32(l0)+16)
if co==0{goto D
}
cD= *_i32(a,uint32(l0)+36)
cE= *_i32(a,uint32(cD)+64)
if cE!=0{goto E
}
F:cG= *_i32(a,uint32(l0)+52)
cH=Fn15521(m,l0+108,J,cG,d,l2)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
cJ= *_i32(a,uint32(l0)+100)
*_i32(a,uint32(l0)+100)=cH&cJ
cK= *_i32(a,uint32(l0)+136)
*_i32(a,uint32(l0)+136)=cK& -9
goto b
f: *_i32(a,uint32(b)+120)=0
goto i
z:aP=int32(*_u8(a,uint32(c)))
if aP!=120{goto f
}
aQ=int32(*_u8(a,uint32(c)+1))
if aQ!=109{goto f
}
aR=int32(*_u8(a,uint32(c)+2))
if aR!=108{goto f
}
aS=int32(*_u8(a,uint32(c)+3))
if aS!=110{goto f
}
aT=int32(*_u8(a,uint32(c)+4))
if aT!=115{goto f
}
aU=int32(*_u8(a,uint32(c)+5))
if aU!=0{goto f
}
aV= *_i32(a,uint32(l0)+16)
if aV!=0{g=l2
goto s
}
X=Fn15202(m,l0,l2)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if X!=0{g=X
goto s
}
Fn15273(m,l0)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
goto c
s:aY=int32(*_u8(a,uint32(g)))
if aY==0{goto t
}
aZ=Fn15448(m,g,b+120)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if aZ<0{goto G
}
H:w= *_i32(a,uint32(b)+120)
if w==0{goto I
}
a3= *_i32(a,uint32(w))
if a3!=0{goto J
}
*_i32(a,uint32(b)+20)=l2
*_i32(a,uint32(b)+16)=c
Z=0
Fn15275(m,l0,3,100,1,c,l2,Z,Z,9758212,b+16)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
a5= *_i32(a,uint32(b)+120)
aa=a5
K:Fn15450(m,aa)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
t:a7= *_i32(a,uint32(l0)+52)
ab=Fn15353(m,a7,g,0)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if ab==0{goto L
}
ba= *_i32(a,uint32(l0)+104)
if ba==0{goto g
}
bb= *_i32(a,uint32(l0)+12)
if bb==0{goto g
}
x= *_i32(a,uint32(l0)+8)
if x==0{goto g
}
bc= *_i32(a,uint32(x)+44)
if bc==0{goto g
}
bd= *_i32(a,uint32(l0)+52)
be=Fn15523(m,l0+108,x,bd,l3,ab,g)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
bg= *_i32(a,uint32(l0)+100)
*_i32(a,uint32(l0)+100)=be&bg
g:if l2==g{goto c
}
bh= *(*int32)(unsafe.Add(a,_consts[35]))
m.T0[bh].(func(*base.Module,int32))(m,g)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
goto c
G:Fn15273(m,l0)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
goto H
I: *_i32(a,uint32(b)+4)=l2
*_i32(a,uint32(b))=c
Y=0
Fn15275(m,l0,3,99,1,c,l2,Y,Y,9776478,b)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
goto t
J:aa=w
goto K
L:Fn15273(m,l0)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
goto g
e:bW= *_i32(a,uint32(l0)+52)
bX=Fn15405(m,bW,f,b+120)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
if bX<0{goto M
}
N:b0= *_i32(a,uint32(b)+120)
if b0==0{goto O
}
b2= *_i32(a,uint32(l0)+52)
aj= *_i32(a,uint32(b2)+44)
if aj==0{goto i
}
k=aj
P:b3= *_i32(a,uint32(k)+36)
if b3==0{goto n
}
A= *_i32(a,uint32(k)+8)
if c==A{goto Q
}
if c==0{goto R
}
if A==0{goto S
}
B=c
C=A
T:ak=int32(*_u8(a,uint32(B)))
b4=int32(*_u8(a,uint32(C)))
if ak!=b4{goto U
}
al=1
if ak!=0{B=B+al
C=C+al
goto T
}
l=1
l:if l==0{goto n
}
D= *_i32(a,uint32(b)+120)
am= *_i32(a,uint32(k)+36)
if D!=am{goto V
}
ap=D
W:b7= *_i32(a,uint32(ap)+8)
*_i32(a,uint32(b)+116)=b7
*_i32(a,uint32(b)+112)=c
I=0
Fn15275(m,l0,1,42,3,c,I,I,I,9766392,b+112)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
goto b
r:bv=int32(*_u8(a,uint32(h)))
if bv==0{goto X
}
Y:bx= *_i32(a,uint32(l0)+268)
if bx==0{goto o
}
by=int32(*_u8(a,uint32(h)))
if by==0{goto o
}
bz=Fn15448(m,h,b+120)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
if bz<0{goto Z
}
aa:y= *_i32(a,uint32(b)+120)
if y==0{goto ab
}
bD= *_i32(a,uint32(y))
if bD!=0{goto ac
}
*_i32(a,uint32(b)+68)=l2
*_i32(a,uint32(b)+64)=c
ae=0
Fn15275(m,l0,3,100,1,c,l2,ae,ae,9758212,b- -64)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
bF= *_i32(a,uint32(b)+120)
af=bF
ad:Fn15450(m,af)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
o:bH= *_i32(a,uint32(l0)+52)
ag=Fn15353(m,bH,h,c)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
bJ= *_i32(a,uint32(b)+124)
bK= *(*int32)(unsafe.Add(a,_consts[35]))
m.T0[bK].(func(*base.Module,int32))(m,bJ)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
if ag==0{goto ae
}
bN= *_i32(a,uint32(l0)+104)
if bN==0{goto h
}
bO= *_i32(a,uint32(l0)+12)
if bO==0{goto h
}
z= *_i32(a,uint32(l0)+8)
if z==0{goto h
}
bP= *_i32(a,uint32(z)+44)
if bP==0{goto h
}
bQ= *_i32(a,uint32(l0)+52)
bR=Fn15523(m,l0+108,z,bQ,l3,ag,l2)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
bT= *_i32(a,uint32(l0)+100)
*_i32(a,uint32(l0)+100)=bR&bT
h:if l2==h{goto c
}
bU= *(*int32)(unsafe.Add(a,_consts[35]))
m.T0[bU].(func(*base.Module,int32))(m,h)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
goto c
X:q=0
*_i32(a,uint32(b)+84)=q
*_i32(a,uint32(b)+80)=c
Fn15275(m,l0,3,204,2,c,q,q,q,9734234,b+80)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
goto Y
Z:Fn15273(m,l0)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
goto aa
ab: *_i32(a,uint32(b)+52)=l2
*_i32(a,uint32(b)+48)=c
ad=0
Fn15275(m,l0,3,99,1,c,l2,ad,ad,9776478,b+48)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
goto o
ac:af=y
goto ad
ae:Fn15273(m,l0)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
goto h
M:Fn15273(m,l0)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
goto N
O:ah= *_i32(a,uint32(b)+124)
*_i32(a,uint32(b)+96)=ah
*_i32(a,uint32(b)+100)=c
ai=0
Fn15275(m,l0,3,201,2,ah,c,ai,ai,9766876,b+96)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
goto i
n:aq= *_i32(a,uint32(k)+24)
if aq!=0{k=aq
goto P
}
goto i
Q:l=1
goto l
R:l=0
goto l
S:l=0
goto l
U:l=0
goto l
V:E= *_i32(a,uint32(D)+8)
F= *_i32(a,uint32(am)+8)
if E==F{goto af
}
if E==0{goto ag
}
if F==0{goto ah
}
G=E
H=F
ai:an=int32(*_u8(a,uint32(G)))
b5=int32(*_u8(a,uint32(H)))
if an!=b5{goto aj
}
ao=1
if an!=0{G=G+ao
H=H+ao
goto ai
}
n=1
m:if n==0{goto n
}
b6= *_i32(a,uint32(b)+120)
ap=b6
goto W
af:n=1
goto m
ag:n=0
goto m
ah:n=0
goto m
aj:n=0
goto m
A:Fn15273(m,l0)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
goto b
B:ce= *_i32(a,uint32(d)+32)
cf=Fn15367(m,ce,d,l2,-1)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
if 0<=cf{goto j
}
Fn15273(m,l0)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
goto j
C:Fn15273(m,l0)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
goto j
k:cL=int32(*_u8(a,uint32(l0)+276))
if cL&8!=0{goto b
}
cM= *_i32(a,uint32(l0)+36)
cN= *_i32(a,uint32(cM)+64)
if cN!=0{goto b
}
t= *_i32(a,uint32(d)+12)
if t==0{goto b
}
cO= *_i32(a,uint32(t)+4)
if cO!=3{goto b
}
cP= *_i32(a,uint32(t)+24)
if cP!=0{goto b
}
i= *_i32(a,uint32(t)+40)
au=9021116
if l1==au{goto ak
}
if l1==0{goto al
}
N=l1
O=au
am:av=int32(*_u8(a,uint32(N)))
cQ=int32(*_u8(a,uint32(O)))
if av!=cQ{goto an
}
aw=1
if av!=0{N=N+aw
O=O+aw
goto am
}
u=1
p:if u!=0{goto ao
}
cW= *_i32(a,uint32(l0)+8)
cX= *_i32(a,uint32(l0)+52)
aB=Fn15507(m,cW,cX,d)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
if aB<0{goto ap
}
if aB!=0{goto aq
}
aC= *_i32(a,uint32(l0)+8)
U= *_i32(a,uint32(l0)+52)
j=0
if d==j{e=j
goto d
}
if aC==0{goto ar
}
p=aC
as:V= *_i32(a,uint32(p)+44)
if V==0{goto at
}
au:if U==0{e=j
goto d
}
c4= *_i32(a,uint32(p)+4)
if c4==13{e=j
goto d
}
aE= *_i32(a,uint32(d)+36)
if aE!=0{goto av
}
W=0
aw:if V==0{goto u
}
aF= *_i32(a,uint32(V)+44)
if aF==0{goto u
}
c6= *_i32(a,uint32(d)+8)
c7= *_i32(a,uint32(U)+8)
aG=Fn15178(m,aF,c6,W,c7)
a=m.M
if aG!=0{aK=aG
goto ax
}
u:v=0
aH= *_i32(a,uint32(p)+48)
if aH==v{e=v
goto d
}
aI= *_i32(a,uint32(aH)+44)
if aI==0{e=v
goto d
}
c8= *_i32(a,uint32(d)+8)
c9= *_i32(a,uint32(U)+8)
aJ=Fn15178(m,aI,c8,W,c9)
a=m.M
if aJ==0{e=v
goto d
}
aK=aJ
ax:da= *_i32(a,uint32(aK)+40)
e=base.B2i32(uint32(da-3)<2)
d:if e==0{goto b
}
db= *_i32(a,uint32(l0)+8)
dc=Fn15511(m,l0+108,db,i,d)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
goto b
D:K=l0+108
s=Fn15202(m,l0,l2)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
ar= *_i32(a,uint32(l0)+52)
as= *_i32(a,uint32(l0)+8)
if s==0{goto ay
}
at=Fn15519(m,K,as,ar,l1,s)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
if at==0{goto az
}
cu= *(*int32)(unsafe.Add(a,_consts[35]))
m.T0[cu].(func(*base.Module,int32))(m,s)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
L=at
aA:cw= *_i32(a,uint32(l0)+8)
cx= *_i32(a,uint32(l0)+52)
cy=Fn15521(m,K,cw,cx,d,L)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
cA= *_i32(a,uint32(l0)+100)
*_i32(a,uint32(l0)+100)=cy&cA
cB= *(*int32)(unsafe.Add(a,_consts[35]))
m.T0[cB].(func(*base.Module,int32))(m,L)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
goto b
ay:cq=Fn15521(m,K,as,ar,d,l2)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
cs= *_i32(a,uint32(l0)+100)
*_i32(a,uint32(l0)+100)=cq&cs
goto b
az:L=s
goto aA
E:cF= *_i32(a,uint32(l0)+136)
*_i32(a,uint32(l0)+136)=cF|8
goto F
ak:u=1
goto p
al:u=0
goto p
an:u=0
goto p
ao:if i==0{goto aB
}
o=i
aC:cR=int32(*_u8(a,uint32(o)))
ax=cR-9
if 23<uint32(ax){goto v
}
if int32(1)<<(uint(ax)%32)&8388627==0{goto v
}
o=o+1
goto aC
w:if aA!=0{goto aD
}
aE:cT= *_i32(a,uint32(l0)+8)
cU=Fn15505(m,l0+108,cT,i,d)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
goto b
aB:aA= -1
goto w
v:P=1
Q=Fn15204(m,o,-1,P)
a=m.M
if Q==0{S=P
goto q
}
if o==Q{S=P
goto q
}
R=Q
aF:ay=int32(*_u8(a,uint32(R)))
az=ay-9
if 23<uint32(az){goto x
}
if int32(1)<<(uint(az)%32)&8388627==0{goto x
}
R=R+1
goto aF
q:aA=S
goto w
x:S=base.B2i32(ay&255!=0)
goto q
aD: *_i32(a,uint32(b)+32)=i
T=0
Fn15275(m,l0,1,539,2,i,T,T,T,9761384,b+32)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
goto aE
ap:Fn15273(m,l0)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
goto b
aq:c0= *_i32(a,uint32(l0)+8)
c1=Fn15505(m,l0+108,c0,i,d)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
goto b
ar:aD= *_i32(a,uint32(d)+32)
if aD==0{e=j
goto d
}
p=aD
goto as
at:c3= *_i32(a,uint32(p)+48)
if c3==0{e=j
goto d
}
goto au
av:c5= *_i32(a,uint32(aE)+12)
W=c5
goto aw
}
func Fn16640(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var N,aS,k,O,aT,P,Q,R,S,aU,aV,aW,T,aX,e,aY int32
var aZ,a0,U,a1,t,l,a2,a3,V,a4,a5,a6,a7,a8,a9,W int32
var ba,bb,bc,bd,be,bf,bg,n,bh,X,Y,u,v,bi,f,bj int32
var bk,bl,w,g,Z,bm,bn,aa,o,ab,bo,bp,bq,br,ac,bs int32
var bt,bu,bv,ad,bw,bx,ae,by,bz,af,ag,ah,ai,x,bA,bB int32
var c,y,bC,aj,ak,bD,al,am,bE,bF,bG,an,ao,bH,ap,aq int32
var ar,as,bI,bJ,bK,bL,bM,bN,at,bO,bP,au,bQ,p,bR,bS int32
var bT,bU,bV,bW,bX,b,z,bY,av,aw,bZ,b0,b1,A,b2,b3 int32
var b4,B,b5,b6,b7,C,D,b8,b9,E,ca,ax,cb,cc,cd,F int32
var ce,h,cf,cg,ch,G,ci,ay,i,cj,ck,az,aA,aB,cl,H int32
var I,aC,q,r,J,K,cm,cn,s,co,aD,aE,aF,cp,aG,aH int32
var cq,cr,cs,aI,aJ,ct,aK,aL,aM,cu,cv,cw,aN,cx,cy,L int32
var cz,j,cA,aO,aP,aQ,cB,aR,d int32
N=0
aS=m.G0
k=aS+ -64
m.G0=k
*_i64(a,uint32(l0)+716)=0
O= *_i32(a,uint32(l0)+12)
aT= *_i32(a,uint32(O)+116)
P= *_i32(a,uint32(aT)+40)
if P&8!=0{goto g
}
Q= *_i32(a,uint32(O))
if Q<772{goto g
}
if Q==65536{goto g
}
R=0
S=Fn16634(m,l0,R,R)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if S!=0{j=S
goto e
}
if l1==0{goto i
}
Fn17928(m)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
Fn17929(m,9134275,4828,8859855)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
T=0
Fn16899(m,l0,40,118,T,T)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
d=N
c:m.G0=k- -64
return d
i:d=1
goto c
j: *_i32(a,uint32(l0)+716)=aP
aQ= *_i32(a,uint32(l0)+1784)
cB= *_i32(a,uint32(aQ)+20)
aR=cB+aO*20
*_i32(a,uint32(l0)+720)=aR
*_i32(a,uint32(aQ))=aR
goto i
e:cA= *_i32(a,uint32(j)+24)
aO=cA
aP=j
goto j
g:e=1
aY= *_i32(a,uint32(l0)+608)
aZ=int32(*_u8(a,uint32(aY)+20))
if aZ&171==0{d=e
goto c
}
a0= *_i32(a,uint32(l0)+60)
if a0==0{goto t
}
u:if P&2!=0{goto v
}
ax=Fn16608(m,l0,-1)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
if ax!=0{j=ax
goto e
}
if l1==0{d=e
goto c
}
Fn17928(m)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
Fn17929(m,9134275,4945,8859855)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
F=0
Fn16899(m,l0,80,118,F,F)
a=m.M
ce=m.ExcPending
if ce==0{d=F
goto c
}
a:return 0
t:U= *_i32(a,uint32(l0)+1784)
a1= *_i32(a,uint32(U))
t= *_i32(a,uint32(U)+20)
l=a1-t
if l<0{d=e
goto c
}
a2= *_i32(a,uint32(l0)+188)
a3=base.I32_div_u_s(l,int32(20))
if a2<=a3{d=e
goto c
}
V= *_i32(a,uint32(l0)+uint32(_consts[57]))
if V!=0{goto w
}
x:a6= *_i32(a,uint32(l+t))
if a6==0{d=e
goto c
}
y:a7= *_i32(a,uint32(l+t)+4)
if a7==0{d=e
goto c
}
goto u
w:a4= *_i32(a,uint32(l0)+uint32(_consts[58]))
a5=Fn37982(m,V,2,a4)
a=m.M
if a5!=0{goto y
}
goto x
z:h=Fn16608(m,l0,-1)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
if h==0{goto A
}
ay=24119700
i= *_i32(a,uint32(l0)+1784)
cj=int32(*_u16(a,uint32(i)+18))
switch cj&3-1{case 0:goto B
case 1:goto C
case 2:q=ay
r=2
goto h
default:}
ck= *_i32(a,uint32(l0)+60)
if ck!=1{goto k
}
az= *_i32(a,uint32(i)+44)
if az==0{goto k
}
H=az
I=i+48
l:aC= *_i32(a,uint32(I))
if aC==0{goto m
}
q=H
r=aC
h:J=q
K=r
D:cm=int32(*_u16(a,uint32(h)+8))
cn=int32(*_u16(a,uint32(J)))
if cm!=cn{goto d
}
s= *_i32(a,uint32(h)+24)
if s<0{goto d
}
co= *_i32(a,uint32(l0)+188)
if co<=s{goto d
}
aD= *_i32(a,uint32(l0)+60)
if aD!=0{goto E
}
aE=4160
F:aF= *_i32(a,uint32(l0+aE))
if aF==0{goto G
}
aG= *_i32(a,uint32(l0)+1784)
if aD!=0{goto H
}
aH=4164
I:cq= *_i32(a,uint32(l0+aH))
cr=Fn37982(m,aF,2,cq)
a=m.M
if cr==0{aI=aG
goto n
}
cs= *_i32(a,uint32(aG)+20)
aK=cs
J:aL=aK+s*20
aM= *_i32(a,uint32(aL)+4)
if aM==0{goto d
}
cu= *_i32(a,uint32(aL))
cv=Fn16637(m,l0,h,cu,aM)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
if cv!=0{goto K
}
d:aN=K-1
if aN!=0{J=J+2
K=aN
goto D
}
m:if l1==0{d=e
goto c
}
Fn17928(m)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
Fn17929(m,9134275,4936,8859855)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
L=0
Fn16899(m,l0,40,370,L,L)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
d=L
goto c
v:a8= *_i32(a,uint32(l0)+724)
if a8==0{goto z
}
a9= *_i32(a,uint32(l0)+4)
W= *_i32(a,uint32(l0)+1784)
ba=int32(*_u8(a,uint32(W)+18))
if ba&3==0{goto L
}
bb= *_i32(a,uint32(W)+20)
bc= *_i32(a,uint32(bb)+64)
bd=Fn18592(m,bc,k,50,0)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if bd<=0{n=N
goto o
}
bf=Fn19066(m,k)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
n=bf
o:bh= *_i32(a,uint32(l0)+uint32(_consts[59]))
if bh!=0{goto M
}
N:b0= *_i32(a,uint32(l0)+608)
b1=int32(*_u8(a,uint32(b0)+20))
if b1&160==0{goto p
}
A=Fn16608(m,l0,-1)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
if A==0{goto O
}
b6= *_i32(a,uint32(l0)+uint32(_consts[59]))
if b6==0{goto p
}
b7= *_i32(a,uint32(A)+24)
C=b7
D=A
P:if C!= -1{aO=C
aP=D
goto j
}
j=D
goto e
L:n= -1
goto o
p:if l1==0{d=e
goto c
}
Fn17928(m)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
Fn17929(m,9134275,4907,8859855)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
E=0
Fn16899(m,l0,40,118,E,E)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
d=E
goto c
M:X=0
Y= -1
u=X
v=X
Q:bi= *_i32(a,uint32(l0)+uint32(_consts[60]))
f= *_i32(a,uint32(bi+u))
bj=Fn16612(m,l0,f)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if bj==0{b=Y
goto b
}
bl= *_i32(a,uint32(l0)+60)
if bl!=0{goto R
}
ae= *_i32(a,uint32(l0)+1784)
by= *_i32(a,uint32(ae))
bz= *_i32(a,uint32(ae)+20)
af=by-bz
ag=base.I32_div_s(af,int32(20))
ah= *_i32(a,uint32(f)+24)
if ag!=ah{b=ah
goto b
}
if af== -20{b= -1
goto b
}
c=ag
y=0
S:if c<0{goto T
}
bC= *_i32(a,uint32(l0)+188)
if bC<=c{goto U
}
if y!=0{goto V
}
aj=4160
W:ak= *_i32(a,uint32(l0+aj))
if ak==0{goto X
}
al= *_i32(a,uint32(l0)+1784)
if y!=0{goto Y
}
am=4164
Z:bE= *_i32(a,uint32(l0+am))
bF=Fn37982(m,ak,2,bE)
a=m.M
if bF==0{an=al
goto q
}
bG= *_i32(a,uint32(al)+20)
ap=bG
aa:aq=c*20
ar=ap+aq
as= *_i32(a,uint32(ar)+4)
if as==0{goto ab
}
bI= *_i32(a,uint32(ar))
bJ=Fn16637(m,l0,f,bI,as)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if bJ==0{goto ac
}
bL= *_i32(a,uint32(f)+20)
if bL!=912{goto r
}
bM= *_i32(a,uint32(l0)+1784)
bN= *_i32(a,uint32(bM)+20)
at= *_i32(a,uint32(bN+aq)+4)
if at==0{goto ad
}
bO= *_i32(a,uint32(f)+12)
if bO==0{goto ae
}
bP= *_i32(a,uint32(f)+16)
au=bP&255
if uint32(au)<=14{goto af
}
p=0
ag:if p==0{goto ah
}
bR=Fn18082(m,p)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
if bR<=0{goto ai
}
bT=Fn18600(m,at)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
bV=Fn18082(m,p)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
if bV<<1+2<=bT{goto r
}
b=c
b:z=v+1
bY= *_i32(a,uint32(l0)+uint32(_consts[59]))
if uint32(z)<uint32(bY){Y=b
u=u+4
v=z
goto Q
}
av=b
aw=z
aj:bZ= *_i32(a,uint32(l0)+uint32(_consts[59]))
if aw!=bZ{C=av
D=f
goto P
}
goto N
s:x= -1
if g==x{b=x
goto b
}
bA= *_i32(a,uint32(l0)+744)
bB= *_i32(a,uint32(bA+g<<2))
if bB&ai==0{b=x
goto b
}
c=g
y=ac
goto S
f:ai=1
goto s
R:w= -1
g= *_i32(a,uint32(f)+24)
Z= *_i32(a,uint32(l0)+4)
bm= *_i32(a,uint32(Z)+992)
if uint32(g)<uint32(bm+9){goto ak
}
aa=0
al:o=aa
am:if o==0{b=w
goto b
}
ab= *_i32(a,uint32(l0)+608)
bo= *_i32(a,uint32(ab)+20)
bp= *_i32(a,uint32(o)+4)
if bo&bp==0{b=w
goto b
}
bq= *_i32(a,uint32(o))
if bq==912{goto an
}
ao:ac= *_i32(a,uint32(l0)+60)
if ac!=0{goto ap
}
bt=int32(*_u8(a,uint32(l0)+2280))
if bt!=2{goto f
}
aq:bu= *_i32(a,uint32(l0)+1784)
bv= *_i32(a,uint32(bu)+20)
ad=bv+g*20
bw= *_i32(a,uint32(ad)+4)
if bw==0{goto f
}
bx= *_i32(a,uint32(ad))
if bx!=0{goto f
}
ai=4096
goto s
ak:if!(9<=uint32(g)){aa=g<<3+24110704
goto al
}
bn= *_i32(a,uint32(Z)+220)
o=bn+g<<3-72
goto am
an:br=int32(*_u8(a,uint32(ab)+16))
if br&1!=0{b=w
goto b
}
goto ao
ap:bs=int32(*_u8(a,uint32(l0)+2282))
if bs==2{goto aq
}
goto f
T:b=c
goto b
U:b=c
goto b
q:ao= *_i32(a,uint32(an)+20)
bH= *_i32(a,uint32(ao+c*20))
if bH!=0{ap=ao
goto aa
}
b=c
goto b
V:aj=4168
goto W
X:bD= *_i32(a,uint32(l0)+1784)
an=bD
goto q
Y:am=4172
goto Z
ab:b=c
goto b
ac:b=c
goto b
r:if n!= -1{goto ar
}
as:av=c
aw=v
goto aj
ad:b=c
goto b
ae:b=c
goto b
af:bQ= *_i32(a,uint32(a9+au<<2)+840)
p=bQ
goto ag
ah:b=c
goto b
ai:b=c
goto b
ar:bX= *_i32(a,uint32(f)+32)
if bX!=n{b=c
goto b
}
goto as
O:if l1==0{d=e
goto c
}
Fn17928(m)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
Fn17929(m,9134275,4895,8859855)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
B=0
Fn16899(m,l0,40,118,B,B)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
d=B
goto c
A:if l1==0{d=e
goto c
}
Fn17928(m)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
Fn17929(m,9134275,4921,8859855)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
G=0
Fn16899(m,l0,40,118,G,G)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
d=G
goto c
C:q=24119702
r=1
goto h
B:q=ay
r=1
goto h
k:aA= *_i32(a,uint32(i)+36)
if aA==0{aB= *_i32(a,uint32(l0)+4)
cl= *_i32(a,uint32(aB)+972)
H=cl
I=aB+964
goto l
}
H=aA
I=i+40
goto l
K:if K!=0{j=h
goto e
}
goto m
n:aJ= *_i32(a,uint32(aI)+20)
ct= *_i32(a,uint32(aJ+s*20))
if ct==0{goto d
}
aK=aJ
goto J
E:aE=4168
goto F
G:cp= *_i32(a,uint32(l0)+1784)
aI=cp
goto n
H:aH=4172
goto I
}
func Fn17516(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,t,c,aA,f,aB,N,o,aC,B,aD,C,aE,O,aF,P int32
var Q,aG,aH,R,aI,S,aJ,T,aK,g,aL,aM,aN,D,aO,aP int32
var U,aQ,aR,V,aS,aT,aU,aV,aW,E,aX,aY,aZ,a0,a1,a2 int32
var W,a3,a4,a5,a6,a7,F,a8,X,a9,ba,bb,bc,G,H,bd int32
var be,bf,bg,bh,bi,Y,bj,bk,bl,bm,bn,bo,bp,bq,br,bs int32
var bt,bu,bv,Z,bw,bx,aa,p,by,ab,bz,ac,ad,bA,bB,ae int32
var bC,af,q,h,bD,bE,bF,ag,bG,bH,bI,bJ,bK,ah,ai,I int32
var bL,bM,bN,aj,bO,bP,bQ,bR,bS,J,bT,K,bU,ak,bV,al int32
var i,bW,bX,bY,am,bZ,b0,b1,u,j,b2,an,k,b3,b4,b5 int32
var L,b6,b7,b8,b9,ao,ca,cb,cc,cd,ce,cf,cg,ch,ci,ap int32
var cj,ck,cl,cm,e,aq,cn,co,cp,ar,cq,cr,l,cs,ct,cu int32
var cv,cw,as,cx,cy,cz,cA,at,au,av,cB,cC,cD,n,cE,cF int32
var cG,cH,cI,aw,cJ,cK,cL,cM,v,cN,cO,cP,cQ,cR,cS,r int32
var s,cT,cU,w,cV,cW,ax,cX,cY,cZ,c0,c1,c2,c3,c4,c5 int32
var ay,az,x,y,z,A,c6,c7,c8,d int32
_,_,_,_,_=aT,aV,a4,a9,cs
b=0
t=m.G0
c=t+ -64
m.G0=c
aA= *_i32(a,uint32(l1)+8)
switch aA{case 0:goto m
default:case 2:goto n
case 3:goto o
case 5:goto p
}
Fn17928(m)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
Fn17929(m,9120591,1046,8473521)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
ax=0
Fn17930(m,46,155,ax,ax)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
d=b
b:m.G0=c- -64
return d
c:Fn18028(m,x)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
Fn18831(m,z,A,9120591,1024)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
Fn18030(m,y)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
d=0
goto b
j:az=0
x=az
y=az
z=ay
A=b
goto c
q:cY= *_i32(a,uint32(c))
cZ= *_i32(a,uint32(c)+60)
*_i32(a,uint32(c))=cY+cZ
c0= *_i32(a,uint32(q)+16)
c1= *_i32(a,uint32(q)+20)
Fn18831(m,c0,c1,9120591,1015)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
*_i32(a,uint32(q)+16)=j
c3= *_i32(a,uint32(c))
*_i32(a,uint32(q)+20)=c3
Fn18028(m,i)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
Fn18030(m,k)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
d=1
goto b
p:cm=m.G0
e=cm-16
m.G0=e
aq=0
*_i32(a,uint32(e)+12)=aq
*_i32(a,uint32(e)+8)=aq
cn= *_i32(a,uint32(l1)+8)
if cn!=5{goto r
}
cr= *_i32(a,uint32(l1)+4)
l= *_i32(a,uint32(cr)+4)
cs=Fn17511(m,l0)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
cu= *_i32(a,uint32(l)+36)
if cu==0{goto s
}
cy=Fn17510(m,l1,1)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
if cy==0{goto t
}
cA= *_i32(a,uint32(l)+36)
at= *_i32(a,uint32(l)+12)
au= *_i32(a,uint32(at)+8)
av= *_i32(a,uint32(at))
cB=Fn18416(m,cA,0,e+12,au,av)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
if cB<=0{w=b
goto g
}
cD= *_i32(a,uint32(e)+12)
n=Fn18826(m,cD,9128453,405)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
if n==0{goto u
}
cF= *_i32(a,uint32(l)+36)
cG=Fn18416(m,cF,n,e+12,au,av)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
if cG<=0{r=n
s=b
goto d
}
cI= *_i32(a,uint32(e)+12)
aw= *_i32(a,uint32(l)+32)
cJ= *_i32(a,uint32(aw)+8)
cK= *_i32(a,uint32(aw))
cL=Fn17502(m,e+8,e+4,n,cI,cJ,cK,l,0)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
if cL==0{r=n
s=b
goto d
}
v=Fn17511(m,l0)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
cO= *_i32(a,uint32(v)+16)
cP= *_i32(a,uint32(v)+20)
Fn18831(m,cO,cP,9128453,418)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
cR= *_i32(a,uint32(e)+8)
*_i32(a,uint32(v)+16)=cR
cS= *_i32(a,uint32(e)+4)
*_i32(a,uint32(v)+20)=cS
r=n
s=1
d:cT= *_i32(a,uint32(e)+12)
Fn18831(m,r,cT,9128453,424)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
w=s
g:m.G0=e+16
d=w
goto b
o:ck=Fn17543(m,l0,l1,0)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
d=ck
goto b
n:aa=0
*_i32(a,uint32(c)+60)=aa
if l0!=0{goto v
}
p=aa
w:by= *_i32(a,uint32(l0))
ab=Fn19065(m,by)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
if ab==1059{goto x
}
ac=0
y:if ab==23{goto z
}
ad=ac
A:switch ad-1{case 0,1:goto B
default:}
Fn17928(m)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
Fn17929(m,9120591,57,8916501)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
ae=0
Fn17930(m,46,107,ae,ae)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
d=b
goto b
m:f= *_i32(a,uint32(l1)+4)
aB= *_i32(a,uint32(f)+20)
N=0
*_i32(a,uint32(c)+60)=N
if l0!=0{goto C
}
o=N
D:if o==0{goto E
}
aC= *_i32(a,uint32(o))
B=aC
F:if o==0{goto G
}
aD= *_i32(a,uint32(o)+4)
C=aD
H:aE= *_i32(a,uint32(l0))
O=Fn19065(m,aE)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if O==1059{goto I
}
P=0
J:if O==23{goto K
}
Q=P
L:switch Q-1{case 0:goto M
case 1:goto N
default:}
Fn17928(m)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
Fn17929(m,9120591,57,8916501)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
R=0
Fn17930(m,46,107,R,R)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
g=b
e:aL= *_i32(a,uint32(f)+20)
if aL==0{goto O
}
aP= *_i32(a,uint32(l0)+4)
U= *_i32(a,uint32(aP)+12)
aQ= *_i32(a,uint32(U)+36)
if aQ==0{G=b
goto h
}
aR= *_i32(a,uint32(U)+32)
if aR!=0{G=b
goto h
}
V= *_i32(a,uint32(g)+4)
aS= *_i32(a,uint32(V))
aT=Fn19064(m,c,50,aS,0)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
aV=Fn17932(m)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
E=Fn18049(m,B,c,C)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if E!=0{X=E
goto k
}
aY= *_i32(a,uint32(V))
aZ=Fn19065(m,aY)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
a1=Fn19057(m,aZ)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
W=Fn18474(m,a1)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if W!=0{X=W
goto k
}
a4=Fn17935(m)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
Fn17928(m)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
Fn17929(m,9120591,628,8473600)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
F=0
Fn17930(m,46,148,F,F)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
d=F
goto b
C:o=l0+8
goto D
E:B=0
goto F
G:C=0
goto H
N:T= *_i32(a,uint32(l0)+4)
if T==0{g=b
goto e
}
aK= *_i32(a,uint32(T)+12)
g=aK
goto e
M:S= *_i32(a,uint32(l0)+4)
if S==0{g=b
goto e
}
aJ= *_i32(a,uint32(S)+12)
g=aJ
goto e
a:return 0
I:P=2
goto J
K:Q=1
goto L
O:Fn17928(m)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
Fn17929(m,9120591,608,8473600)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
D=0
Fn17930(m,46,133,D,D)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
d=D
goto b
h:H=Fn18623(m,B,aB,C)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
*_i32(a,uint32(f)+24)=H
if H==0{goto f
}
be=Fn17954(m,H)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if be<=0{goto f
}
bg=Fn17510(m,l1,1)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if bg==0{goto f
}
bi= *_i32(a,uint32(f)+24)
Y= *_i32(a,uint32(f)+12)
bj= *_i32(a,uint32(Y)+8)
bk= *_i32(a,uint32(Y))
bl=Fn17956(m,bi,t+-4,t+-8,G,bj,bk)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if bl<=0{goto f
}
bn= *_i32(a,uint32(g)+16)
bo= *_i32(a,uint32(g)+20)
Fn18831(m,bn,bo,9120591,655)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
bq= *_i32(a,uint32(c)+60)
*_i32(a,uint32(g)+16)=bq
br= *_i32(a,uint32(c)+56)
*_i32(a,uint32(g)+20)=br
bs= *_i32(a,uint32(f)+24)
Fn18622(m,bs)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
*_i32(a,uint32(f)+24)=0
d=1
goto b
k:a9=Fn17933(m)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
bb= *_i32(a,uint32(X)+8)
Fn18028(m,E)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
G=bb
goto h
f:bu= *_i32(a,uint32(f)+24)
Fn18622(m,bu)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
Z=0
*_i32(a,uint32(f)+24)=Z
bw= *_i32(a,uint32(c)+60)
Fn18829(m,bw,9120591,663)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
d=Z
goto b
v:p=l0+8
goto w
B:af= *_i32(a,uint32(l0)+4)
if af==0{d=b
goto b
}
q= *_i32(a,uint32(af)+12)
if q==0{d=b
goto b
}
h= *_i32(a,uint32(l1)+4)
bD= *_i32(a,uint32(h)+16)
if bD==0{goto P
}
bH= *_i32(a,uint32(h)+8)
bI= *_i32(a,uint32(bH))
bJ=Fn19065(m,bI)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
ah=bJ-788
ai=3
if uint32(ah)<uint32(ai){goto Q
}
I=0
R:bL= *_i32(a,uint32(h)+20)
if I!=bL{goto S
}
bP= *_i32(a,uint32(h)+12)
bQ= *_i32(a,uint32(bP))
if bQ<=15{goto T
}
switch I-16{case 0:K=9240362
goto i
default:case 8:goto U
case 16:goto V
}
W:Fn17928(m)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
Fn17929(m,9120591,990,8473668)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
am=0
Fn17930(m,46,118,am,am)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
ay=0
goto j
x:ac=2
goto y
z:ad=1
goto A
P:Fn17928(m)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
Fn17929(m,9120591,971,8473668)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
ag=0
Fn17930(m,46,130,ag,ag)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
d=b
goto b
Q:I=ah<<(uint(ai)%32)+16
goto R
S:Fn17928(m)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
Fn17929(m,9120591,977,8473668)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
aj=0
Fn17930(m,46,118,aj,aj)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
d=b
goto b
T:Fn17928(m)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
Fn17929(m,9120591,984,8473668)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
J=0
Fn17930(m,46,117,J,J)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
ay=J
goto j
X:b0= *_i32(a,uint32(h)+12)
b1= *_i32(a,uint32(b0))
u=b1-8
j=Fn18826(m,u,9120591,995)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
if j==0{goto Y
}
k=Fn18029(m)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
if k==0{goto Z
}
b7= *_i32(a,uint32(h)+16)
b8=Fn18042(m,k,i,b7,0)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
if b8==0{goto l
}
ao= *_i32(a,uint32(h)+12)
ca= *_i32(a,uint32(ao)+8)
cb= *_i32(a,uint32(ao))
cc=Fn18037(m,k,j,c,ca,cb)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
if cc==0{goto l
}
ce= *_i32(a,uint32(c))
cf=Fn18040(m,k,j+ce,t+-4)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
if cf!=0{goto q
}
l:Fn17928(m)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
Fn17929(m,9120591,1010,8473668)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
ap=0
Fn17930(m,46,157,ap,ap)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
x=i
y=k
z=j
A=u
goto c
i:if p==0{goto aa
}
bU= *_i32(a,uint32(p))
ak=bU
ab:if p==0{goto ac
}
bV= *_i32(a,uint32(p)+4)
al=bV
ad:i=Fn18049(m,ak,K,al)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
if i!=0{goto X
}
goto W
V:K=9240375
goto i
U:K=9240398
goto i
aa:ak=0
goto ab
ac:al=0
goto ad
Y:an=0
x=i
y=an
z=an
A=u
goto c
Z:Fn17928(m)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
Fn17929(m,9120591,1001,8473668)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
L=0
Fn17930(m,46,524294,L,L)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
x=i
y=L
z=j
A=u
goto c
r:Fn17928(m)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
Fn17929(m,9128453,383,8473631)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
ar=0
Fn17930(m,46,197,ar,ar)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
w=b
goto g
s:Fn17928(m)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
Fn17929(m,9128453,392,8473631)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
as=0
Fn17930(m,46,133,as,as)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
w=b
goto g
t:r=0
s=b
goto d
u:r=0
s=b
goto d
}
func Fn18954(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aV,b,aW,g,aX,aY,ag,ah,aZ,a0,O,a1,l,B,a2,a3 int32
var a4,n,o,C,ai,P,aj,ak,a5,Q,h,a6,R,a7,al,am int32
var p,q,r,D,a8,a9,ba,s,E,an,ao,ap,bb,S,i,bc int32
var bd,be,bf,bg,bh,bi,bj,d,e,aq,bk,ar,bl,as,t,bm int32
var bn,bo,bp,bq,j,br,T,at,u,F,bs,bt,bu,G,bv,bw int32
var au,H,bx,by,bz,av,bA,bB,bC,bD,bE,U,bF,bG,aw,bH int32
var ax,bI,bJ,ay,f,bK,bL,az,bM,bN,v,bO,aA,I,bP,bQ int32
var J,bR,bS,bT,bU,bV,bW,aB,bX,bY,bZ,b0,aC,w,b1,aD int32
var b2,b3,b4,b5,b6,b7,b8,b9,k,ca,K,cb,cc,cd,aE,ce int32
var V,aF,W,cf,aG,aH,aI,cg,x,ch,aJ,X,ci,cj,ck,cl int32
var y,c,cm,cn,co,aK,cp,cq,cr,cs,aL,ct,cu,cv,cw,aM int32
var cx,cy,cz,Y,Z,cA,aN,cB,cC,cD,aO,aa,cE,ab,cF,ac int32
var cG,cH,aP,ad,z,L,ae,cI,cJ,cK,cL,af,cM,A,aQ,aR int32
var cN,aS,N int32
var aT,aU,cO,cP int64
_,_=bV,b6
aV=m.G0
b=aV-48
m.G0=b
aW= *_i32(a,uint32(l0)+12)
g=Fn17591(m,l1,aW)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if g!=0{goto x
}
Fn17928(m)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
Fn17929(m,9130436,412,8499409)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
O=0
Fn17930(m,15,105,O,O)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
N=O
g:m.G0=b+48
return N
y:l=0
z:B=0
if g==B{n=B
goto h
}
if l<0{n=B
goto h
}
a2= *_i32(a,uint32(g))
if a2<=l{n=B
goto h
}
a3= *_i32(a,uint32(g)+4)
a4= *_i32(a,uint32(a3+l<<2))
n=a4
h:o= *_i32(a,uint32(l1)+24)
C= *_i32(a,uint32(n)+8)
ai= *_i32(a,uint32(n)+4)
P=0
*_i32(a,uint32(b)+44)=P
*_i32(a,uint32(b)+40)=P
aj=46
ak=Fn37989(m,ai,aj)
a=m.M
a5=int32(*_u8(a,uint32(ak)))
if a5==aj{goto A
}
Q=P
B:h=Fn17591(m,l1,C)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if h!=0{goto C
}
Fn17928(m)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
Fn17929(m,9130436,328,9077742)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
*_i32(a,uint32(b))=C
Fn17930(m,15,105,9002111,b)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
i:N=0
goto g
a:return 0
x:if g==0{goto D
}
aY= *_i32(a,uint32(g))
ag=aY
E:if ag<=0{N=1
goto g
}
ah=b+20
goto y
D:ag= -1
goto E
A:Q=ak
goto B
b:if A<0{goto i
}
aQ=1
aR=l+aQ
if g==0{goto F
}
cN= *_i32(a,uint32(g))
aS=cN
G:if aR<aS{l=aR
goto z
}
N=aQ
goto g
d:ae=b+16
cI= *_i32(a,uint32(ae))
Fn18829(m,cI,9131519,282)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
cK= *_i32(a,uint32(ae)+4)
Fn18829(m,cK,9131519,283)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
af= *_i32(a,uint32(ae)+12)
if af!=0{goto H
}
I:Fn19451(m,af,11658)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
A=L
goto b
j:L=0
goto d
k:x=Fn19435(m)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
if x!=0{goto J
}
K:if x==0{goto L
}
aJ=0
X=Fn18956(m,aJ,b+16,aJ,C,l1,x)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
Fn19439(m,x)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
if X<=0{L=X
goto d
}
ck= *_i32(a,uint32(b)+20)
cl= *_i32(a,uint32(b)+28)
if ck|cl==0{L=X
goto d
}
y=b+16
c=Fn18739(m,o,1)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
if c==0{goto M
}
cu= *_i32(a,uint32(y))
if cu!=0{goto N
}
O:Fn17928(m)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
Fn17929(m,9131519,362,8912475)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
aM=0
Fn17930(m,15,786690,aM,aM)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
z=0
l:if z!=0{A=z
goto b
}
goto j
o:aI=Fn18840(m,aH,9130436,374)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
*_i32(a,uint32(b)+20)=aI
if aI==0{goto j
}
goto k
p:W=Fn18840(m,aF,9130436,369)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
*_i32(a,uint32(b)+16)=W
if V!=0{goto P
}
aG=0
Q:if aG!=0{aH=V
goto o
}
if W!=0{goto k
}
goto j
R:aU=0
*_i64(a,uint32(ah)+8)=aU
*_i64(a,uint32(ah))=aU
V=0
aF=R
goto p
q:aE=0
Fn17930(m,15,786691,aE,aE)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
A= -1
goto b
C:if Q!=0{goto S
}
R=ai
T:if h==0{goto U
}
a7= *_i32(a,uint32(h))
al=a7
V:if al<=0{goto R
}
am=0
p=am
q=am
r=R
W:D=0
if h==D{s=D
goto m
}
if p<0{s=D
goto m
}
a8= *_i32(a,uint32(h))
if a8<=p{s=D
goto m
}
a9= *_i32(a,uint32(h)+4)
ba= *_i32(a,uint32(a9+p<<2))
s=ba
m:E= *_i32(a,uint32(s)+8)
an= *_i32(a,uint32(s)+4)
ao=46
ap=Fn37989(m,an,ao)
a=m.M
bb=int32(*_u8(a,uint32(ap)))
if bb==ao{goto X
}
S=0
Y:if S!=0{goto Z
}
i=an
aa:bc=Fn37990(m,i,8396244)
a=m.M
if bc==0{goto ab
}
bd=Fn37990(m,i,9077702)
a=m.M
if bd==0{goto ac
}
bg=Fn37990(m,i,8941600)
a=m.M
if bg==0{goto ad
}
bh=Fn37990(m,i,8890799)
a=m.M
if bh!=0{d=q
e=r
goto e
}
bi=Fn18955(m,i,E,b+40)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if bi==0{goto i
}
d=q
e=r
e:aq=p+1
if h==0{goto ae
}
bk= *_i32(a,uint32(h))
ar=bk
af:if aq<ar{p=aq
q=d
r=e
goto W
}
bl= *_i32(a,uint32(b)+40)
if bl!=0{goto ag
}
*_i32(a,uint32(b)+32)=0
aT=0
*_i64(a,uint32(b)+24)=aT
*_i64(a,uint32(b)+16)=aT
if e!=0{V=d
aF=e
goto p
}
if d==0{goto k
}
aH=d
goto o
S:R=Q+1
goto T
U:al= -1
goto V
X:S=ap
goto Y
Z:i=S+1
goto aa
ab:d=q
e=E
goto e
ac:be=Fn18955(m,i,E,b+44)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if be!=0{d=q
e=r
goto e
}
goto i
ad:d=E
e=r
goto e
ae:ar= -1
goto af
ag:as= *_i32(a,uint32(b)+44)
t=Fn18739(m,o,16)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
*_i32(a,uint32(b)+16)=0
if t!=0{goto ah
}
ai:Fn17928(m)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
Fn17929(m,9130436,211,8890785)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
goto q
aj:j= *_i32(a,uint32(t)+4)
if j==0{goto r
}
if j==0{goto ak
}
br= *_i32(a,uint32(j))
T=br
al:if T<=0{goto r
}
at=0
u=at
am:F=0
if j==F{G=F
goto n
}
if u<0{G=F
goto n
}
bs= *_i32(a,uint32(j))
if bs<=u{G=F
goto n
}
bt= *_i32(a,uint32(j)+4)
bu= *_i32(a,uint32(bt+u<<2))
G=bu
n:bv= *_i32(a,uint32(G)+20)
bw=Fn37990(m,bv,e)
a=m.M
if bw==0{K=at
goto f
}
au=u+1
if T!=au{u=au
goto am
}
r:H=Fn18739(m,o,1)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
if H==0{goto an
}
bB= *_i32(a,uint32(H)+16)
bC= *_i32(a,uint32(bB))
if base.B2i32(bC==1)==0{U=0
goto s
}
bD=int32(*_u8(a,uint32(H)+36))
bE=bD&254
*_u8(a,uint32(H)+36)=uint8(bE)
U=1
s:if U==0{goto ao
}
aw=Fn18965(m,o,e,1)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if aw!=0{f=aw
goto t
}
ax=Fn18967(m,o,e,0)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
if ax!=0{f=ax
goto t
}
if as!=0{goto ap
}
aq:if as!=0{goto ar
}
ay= -1
as:A=ay
goto b
ah:bn= *_i32(a,uint32(t))
bo= *_i32(a,uint32(bn))
if bo==1{goto aj
}
goto ai
f:A=K
goto b
ak:T= -1
goto al
an:Fn17928(m)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
Fn17929(m,9131519,335,8912418)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
av=0
Fn17930(m,15,786691,av,av)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
U=0
goto s
ao:Fn17928(m)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
Fn17929(m,9130436,224,8890785)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
goto q
t:if d!=0{goto at
}
au:v=Fn19435(m)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
if v!=0{goto av
}
aw:if v==0{goto ax
}
aA=0
I=Fn18956(m,f,aA,aA,C,l1,v)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
Fn19439(m,v)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
if I==1{goto ay
}
if 0<I{K=I
goto f
}
k=I
c:Fn18963(m,f)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
K=k
goto f
ap:Fn17914(m)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
goto aq
ar:ay=0
goto as
at:bK= *_i32(a,uint32(f)+24)
Fn18829(m,bK,9131519,800)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
az=0
*_i32(a,uint32(f)+24)=az
if d==az{goto az
}
bM=Fn18840(m,d,9131519,804)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
*_i32(a,uint32(f)+24)=bM
az:goto au
av: *_i32(a,uint32(v)+24)=11656
goto aw
ax:k= -1
goto c
ay:J=0
bR=Fn18973(m,f,1,J)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
if bR==0{k=J
goto c
}
bT=Fn18971(m,f,b+16)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
if bT==0{goto aA
}
aB= *_i32(a,uint32(b)+16)
if aB==f{goto u
}
bX=Fn18973(m,aB,1,0)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
if bX!=0{goto u
}
bZ= *_i32(a,uint32(b)+16)
Fn18963(m,bZ)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
k=J
goto c
aA:bV=Fn18972(m,f,1)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
k=J
goto c
u:aC= *_i32(a,uint32(t)+4)
if aC==0{goto aB
}
aD=aC
aC:b2= *_i32(a,uint32(b)+16)
b3=Fn19448(m,aD,b2)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
if b3!=0{K=1
goto f
}
aD:b5= *_i32(a,uint32(b)+16)
b6=Fn18972(m,b5,1)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
b8= *_i32(a,uint32(b)+16)
Fn18963(m,b8)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
k=0
goto c
aB:w=Fn19435(m)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
if w!=0{goto aE
}
aF: *_i32(a,uint32(t)+4)=w
if w==0{goto aD
}
aD=w
goto aC
aE: *_i32(a,uint32(w)+24)=11653
goto aF
P:aG=W
goto Q
J: *_i32(a,uint32(x)+24)=11656
goto K
L:L= -1
goto d
N:cy= *_i32(a,uint32(c)+16)
cz= *_i32(a,uint32(cy))
if base.B2i32(cz==1)==0{z=0
goto l
}
Y= *_i32(a,uint32(c)+32)
if Y==0{goto aG
}
cB= *_i32(a,uint32(c)+28)
if Y!=cB{goto aH
}
cD= *_i32(a,uint32(c)+24)
aO=Y+10
aa=Fn18723(m,cD,aO,20,9131519,384)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
if aa==0{ad=0
goto v
}
*_i32(a,uint32(c)+32)=aO
*_i32(a,uint32(c)+24)=aa
ab=aa
w:cF= *_i32(a,uint32(c)+28)
ac=ab+cF*20
cG= *_i32(a,uint32(y)+16)
*_i32(a,uint32(ac)+16)=cG
cO= *_i64(a,uint32(y)+8)
*_i64(a,uint32(ac)+8)=cO
cP= *_i64(a,uint32(y))
*_i64(a,uint32(ac))=cP
cH= *_i32(a,uint32(c)+28)
aP=1
*_i32(a,uint32(c)+28)=cH+aP
ad=aP
v:z=ad
goto l
M:Fn17928(m)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
Fn17929(m,9131519,335,8912418)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
aK=0
Fn17930(m,15,786691,aK,aK)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
cq= *_i32(a,uint32(y))
if cq==0{goto O
}
Fn17928(m)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
Fn17929(m,9131519,367,8912475)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
aL=0
Fn17930(m,15,786691,aL,aL)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
z=0
goto l
aG:Z=Fn18721(m,10,20,9131519,375)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
*_i32(a,uint32(c)+24)=Z
aN=0
if Z==aN{ad=aN
goto v
}
*_i32(a,uint32(c)+32)=10
ab=Z
goto w
aH:cC= *_i32(a,uint32(c)+24)
ab=cC
goto w
H: *_i32(a,uint32(af)+24)=11657
goto I
F:aS= -1
goto G
}
func Fn20417(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var mG,mH,mI,e,b,c,dO,d,l,L,mJ,g,dP,dQ,dR,dS int32
var dT,dU,dV,dW,dX,dY,dZ,mK,aE,aF,aa,aG,b4,b5,d0,b6 int32
var b7,d1,d2,d3,d4,d5,d6,d7,d8,d9,ea,eb,ec,ed,o,ee int32
var ef,p,eg,eh,ei,ej,ek,el,em,q,en,eo,r,ep,eq,er int32
var es,et,eu,ev,ew,ex,ey,ez,eA,eB,eC,eD,eE,eF,eG,b8 int32
var b9,ca,eH,eI,eJ,eK,eL,eM,eN,eO,cb,cc,cd,eP,eQ,eR int32
var eS,eT,eU,eV,ce,cf,cg,eW,eX,eY,eZ,e0,e1,ch,ci,cj int32
var e2,e3,e4,e5,N,e6,ab,e7,e8,mL,e9,mM,mN,ck,mO,mP int32
var mQ,cl,aH,mR,mS,mT,fa,fb,mU,mV,mW,mX,mY,mZ,cm,m0 int32
var m1,cn,m2,fc,ac,fd,fe,ff,m3,fg,m4,fh,fi,fj,m5,m6 int32
var fk,co,aI,fl,m7,m8,fm,fn,ad,fo,fp,fq,fr,fs,m9,na int32
var ft,nb,fu,fv,nc,cp,aJ,fw,nd,fx,ne,cq,fy,nf,h,fz int32
var fA,fB,fC,fD,fE,fF,fG,fH,fI,fJ,ng,aK,aL,ae,aM,cr int32
var cs,fK,ct,cu,fL,fM,fN,fO,fP,fQ,fR,fS,fT,fU,fV,fW int32
var fX,s,fY,fZ,t,f0,f1,f2,f3,f4,f5,f6,u,f7,f8,v int32
var f9,ga,gb,gc,gd,ge,gf,gg,gh,gi,gj,gk,gl,gm,gn,gp int32
var gq,gr,cv,cw,cx,gs,gt,gu,gv,gw,gx,gy,gz,cy,cz,cA int32
var gA,gB,gC,gD,gE,gF,gG,cB,cC,cD,gH,gI,gJ,gK,gL,gM int32
var cE,cF,cG,gN,gO,gP,gQ,O,gR,af,gS,gT,nh,gU,ni,nj int32
var cH,nk,nl,nm,cI,aN,nn,no,np,gV,gW,nq,nr,ns,nt,nu int32
var nv,cJ,nw,nx,aO,ag,aP,gX,gY,ah,aQ,aR,aS,gZ,g0,ny int32
var nz,i,g1,g2,g3,g4,g5,g6,g7,g8,g9,ha,hb,nA,aT,aU int32
var ai,aV,cK,cL,hc,cM,cN,hd,he,hf,hg,hh,hi,hj,hk,hl int32
var hm,hn,ho,hp,w,hq,hr,x,hs,ht,hu,hv,hw,hx,hy,y int32
var hz,hA,z,hB,hC,hD,hE,hF,hG,hH,hI,hJ,hK,hL,hM,hN int32
var hO,hP,hQ,hR,hS,cO,cP,cQ,hT,hU,hV,hW,hX,hY,hZ,h0 int32
var cR,cS,cT,h1,h2,h3,h4,h5,h6,h7,cU,cV,cW,h8,h9,ia int32
var ib,ic,id,cX,cY,cZ,ie,ig,ih,ii,P,ij,aj,ik,il,nB int32
var im,nC,nD,c0,nE,nF,nG,c1,aW,nH,nI,nJ,in,aX,io,ip int32
var ak,aY,aZ,a0,iq,ir,a1,is,it,al,a2,a3,a4,iu,iv,nK int32
var j,iw,ix,iy,iz,iA,iB,iC,iD,iE,iF,iG,nL,a5,a6,am int32
var a7,c2,c3,iH,c4,c5,iI,iJ,iK,iL,iM,iN,iO,iP,iQ,iR int32
var iS,iT,iU,A,iV,iW,B,iX,iY,iZ,i0,i1,i2,i3,C,i4 int32
var i5,D,i6,i7,i8,i9,ja,jb,jc,jd,je,jf,jg,jh,ji,jj int32
var jk,jl,jm,jn,c6,c7,c8,jo,jp,jq,jr,js,jt,ju,jv,c9 int32
var da,db,jw,jx,jy,jz,jA,jB,jC,dc,dd,de,jD,jE,jF,jG int32
var jH,jI,df,dg,dh,jJ,jK,jL,jM,Q,jN,an,jO,jP,nM,jQ int32
var nN,nO,di,nP,nQ,nR,dj,a8,nS,nT,nU,jR,a9,R,ba,jS int32
var jT,ao,bb,bc,bd,jU,jV,J,dk,K,jW,be,jX,jY,ap,bf int32
var bg,bh,jZ,j0,nV,dl,nW,j1,nX,dm,nY,j2,bi,j3,j4,nZ int32
var j5,n0,j6,n1,n2,j7,j8,dn,j9,ka,n,E,bj,n3,k,kb int32
var kc,kd,ke,kf,kg,kh,ki,kj,kk,kl,n4,bk,bl,aq,bm,do int32
var dp,km,dq,dr,kn,ko,kp,kq,kr,ks,kt,ku,kv,kw,kx,ky int32
var kz,F,kA,kB,G,kC,kD,kE,kF,kG,kH,kI,H,kJ,kK,I int32
var kL,kM,kN,kO,kP,kQ,kR,kS,kT,kU,kV,kW,kX,kY,kZ,k0 int32
var k1,k2,ds,dt,du,k3,k4,k5,k6,k7,k8,k9,la,dv,dw,dx int32
var lb,lc,ld,le,lf,lg,lh,dy,dz,dA,li,lj,lk,ll,lm,ln int32
var dB,dC,dD,lo,lp,lq,lr,S,ls,ar,lt,lu,n5,lv,n6,n7 int32
var dE,n8,n9,oa,dF,bn,ob,oc,od,lw,lx,oe,of,og,oh,oi int32
var oj,dG,ok,ol,om,ly,bo,as,bp,lz,lA,at,bq,br,bs,lB int32
var lC,on,lD,au,bt,lE,lF,av,bu,bv,bw,lG,lH,lI,oo,op int32
var oq,lJ,bx,T,by,lK,lL,aw,bz,bA,bB,lM,lN,or,lO,os int32
var lP,f,ot,ou,ov,ow,ox,bC,lQ,lR,ax,bD,bE,bF,lS,lT int32
var bG,lU,lV,ay,bH,bI,bJ,lW,lX,oy,oz,oA,oB,oC,bK,dH int32
var bL,lY,dI,oD,lZ,bM,U,bN,l5,l6,az,bO,bP,bQ,l7,l8 int32
var oE,l9,oF,bR,oG,ma,bS,V,bT,mb,mc,aA,bU,bV,bW,md int32
var me,aB,bX,mf,mg,aC,bY,bZ,b0,mh,mi,aD,oH,mj,oI,oJ int32
var oK,oL,mk,ml,mm,mn,b1,mo,mp,oM,mq,oN,mr,oO,oP,ms int32
var mt,W,b2,b3,mu,mv,oQ,mw,oR,mx,oS,oT,dJ,dK,dL,my int32
var oU,oV,mz,dM,mA,dN,mB,X,Y,Z int32
var mC,oW,oX,mD,oY,oZ,o0,o1,mE,mF,o2,o3,o4,o5,o6 int64
_,_=ow,oA
mG=m.G0
mH=m.G4
if mG-mH<65536{goto w
}
mI=m.G0
e=mI-160
m.G0=e
b=l0+376
c= *_i32(a,uint32(l0)+688)
dO=int32(*_u8(a,uint32(l0)+680))
if dO&2!=0{au=dO
goto e
}
if l1==0{goto g
}
if c== -1{goto g
}
if l4!=c+16{Z=0
goto a
}
*_i32(a,uint32(l0)+288)=0
d=l0+256
l=l0+288
L=e- -64
if uint32(c)<=64{goto x
}
nf=m.G0
h=nf+ -64
fz= *_i32(a,uint32(l)+12)
fA= *_i32(a,uint32(l)+8)
fB= *_i32(a,uint32(l)+4)
fC= *_i32(a,uint32(d)+28)
fD= *_i32(a,uint32(d)+24)
fE= *_i32(a,uint32(d)+20)
fF= *_i32(a,uint32(d)+16)
fG= *_i32(a,uint32(d)+12)
fH= *_i32(a,uint32(d)+8)
fI= *_i32(a,uint32(d)+4)
fJ= *_i32(a,uint32(d))
ng= *_i32(a,uint32(l))
aK=e
aL=24424272
ae=64
aM=ng
y:cr=fJ
cs=fI
fK=aM
ct=fH
cu=fG
fL=1634760805
fM=fF
fN=857760878
fO=fB
fP=2036477234
fQ=fD
fR=fz
fS=fC
fT=fE
fU=fA
fV=1797285236
fW=22
z:fX=cu+fV
s=16
fY=base.I32_rotl(fR^fX,s)
fZ=fY+fS
t=12
f0=base.I32_rotl(fZ^cu,t)
f1=f0+fX
f2=cr+fL
f3=base.I32_rotl(fK^f2,s)
f4=f3+fM
f5=base.I32_rotl(f4^cr,t)
f6=f5+f2
u=8
f7=base.I32_rotl(f6^f3,u)
f8=f7+f4
v=7
f9=base.I32_rotl(f8^f5,v)
ga=f1+f9
gb=ct+fP
gc=base.I32_rotl(fU^gb,s)
gd=gc+fQ
ge=base.I32_rotl(gd^ct,t)
gf=ge+gb
gg=base.I32_rotl(gf^gc,u)
gh=base.I32_rotl(ga^gg,s)
gi=cs+fN
gj=base.I32_rotl(fO^gi,s)
gk=gj+fT
gl=base.I32_rotl(gk^cs,t)
gm=gl+gi
gn=base.I32_rotl(gm^gj,u)
gp=gn+gk
gq=gh+gp
gr=base.I32_rotl(gq^f9,t)
cv=gr+ga
cw=base.I32_rotl(cv^gh,u)
cx=cw+gq
gs=base.I32_rotl(cx^gr,v)
gt=base.I32_rotl(fY^f1,u)
gu=gt+fZ
gv=base.I32_rotl(gu^f0,v)
gw=gv+gf
gx=base.I32_rotl(gw^gn,s)
gy=gx+f8
gz=base.I32_rotl(gy^gv,t)
cy=gz+gw
cz=base.I32_rotl(cy^gx,u)
cA=cz+gy
gA=base.I32_rotl(cA^gz,v)
gB=gd+gg
gC=base.I32_rotl(gB^ge,v)
gD=gC+gm
gE=base.I32_rotl(gD^f7,s)
gF=gE+gu
gG=base.I32_rotl(gF^gC,t)
cB=gG+gD
cC=base.I32_rotl(cB^gE,u)
cD=cC+gF
gH=base.I32_rotl(cD^gG,v)
gI=base.I32_rotl(gl^gp,v)
gJ=gI+f6
gK=base.I32_rotl(gt^gJ,s)
gL=gK+gB
gM=base.I32_rotl(gL^gI,t)
cE=gM+gJ
cF=base.I32_rotl(cE^gK,u)
cG=cF+gL
gN=base.I32_rotl(cG^gM,v)
gO=2
gP=fW-gO
if uint32(gO)<uint32(gP){cr=gs
cs=gN
fK=cC
ct=gH
cu=gA
fL=cE
fM=cA
fN=cB
fO=cz
fP=cy
fQ=cG
fR=cF
fS=cD
fT=cx
fU=cw
fV=cv
fW=gP
goto z
}
*_i32(a,uint32(h)+60)=cF+fz
*_i32(a,uint32(h)+56)=cw+fA
*_i32(a,uint32(h)+52)=cz+fB
*_i32(a,uint32(h)+48)=cC+aM
*_i32(a,uint32(h)+44)=cD+fC
*_i32(a,uint32(h)+40)=cG+fD
*_i32(a,uint32(h)+36)=cx+fE
*_i32(a,uint32(h)+32)=cA+fF
*_i32(a,uint32(h)+28)=gA+fG
*_i32(a,uint32(h)+24)=gH+fH
*_i32(a,uint32(h)+20)=gN+fI
*_i32(a,uint32(h)+16)=gs+fJ
*_i32(a,uint32(h)+12)=cv+1797285236
*_i32(a,uint32(h)+8)=cy+2036477234
*_i32(a,uint32(h)+4)=cB+857760878
*_i32(a,uint32(h))=cE+1634760805
gQ=64
if uint32(gQ)<=uint32(ae){goto A
}
O=ae
B:gR=0
if ae!=1{goto C
}
aN=gR
D:nn=int32(*_u8(a,uint32(aN+h)))
no=int32(*_u8(a,uint32(aL+aN)))
np=nn^no
*_u8(a,uint32(aK+aN))=uint8(np)
E:gV=ae-O
if gV!=0{aK=aK+O
aL=aL+O
ae=gV
aM=aM+1
goto y
}
gW=0
nq= *_i32(a,uint32(e)+16)
*_i32(a,uint32(b)+192)=nq
nr= *_i32(a,uint32(e)+20)
*_i32(a,uint32(b)+196)=nr
ns= *_i32(a,uint32(e)+24)
*_i32(a,uint32(b)+200)=ns
nt= *_i32(a,uint32(e)+28)
mD=0
*_i64(a,uint32(b))=mD
*_i32(a,uint32(b)+204)=nt
*_i64(a,uint32(b)+8)=mD
*_i32(a,uint32(b)+16)=gW
nu= *_i32(a,uint32(e))
*_i32(a,uint32(b)+20)=nu&268435455
nv= *_i32(a,uint32(e)+4)
cJ=268435452
*_i32(a,uint32(b)+24)=nv&cJ
nw= *_i32(a,uint32(e)+8)
*_i32(a,uint32(b)+28)=nw&cJ
nx= *_i32(a,uint32(e)+12)
*_i32(a,uint32(b)+224)=gW
*_i32(a,uint32(b)+32)=nx&cJ
*_i32(a,uint32(l0)+368)=0
*_i32(a,uint32(l0)+288)=1
aO=l0+644
ag=16
aP= *_i32(a,uint32(b)+224)
if aP!=0{goto F
}
aQ=aO
aR=ag
G:aS=aR&15
if 16<=uint32(aR){goto H
}
g0=aQ
I:if aS!=0{goto J
}
*_i32(a,uint32(b)+224)=0
h: *_i64(a,uint32(l0)+672)=base.I64_extend_i32_u(c)
*_i64(a,uint32(l0)+664)=13
ny=int32(*_u8(a,uint32(l0)+80))
if ny&2!=0{goto K
}
a1= *_i32(a,uint32(b)+224)
if a1!=0{goto L
}
a2=l3
a3=c
M:a4=a3&15
if 16<=uint32(a3){goto N
}
iv=a2
O:if a4!=0{goto P
}
*_i32(a,uint32(b)+224)=0
i:if c!=0{goto Q
}
j:a9=24424272
R=(0-c)&15
ba= *_i32(a,uint32(b)+224)
if ba!=0{goto R
}
bb=a9
bc=R
S:bd=bc&15
if 16<=uint32(bc){goto T
}
jV=bb
U:if bd!=0{goto V
}
*_i32(a,uint32(b)+224)=0
k:J=16
dk=L
K=L
jW=64
W:oY= *_i64(a,uint32(l0)+672)
*_i64(a,uint32(dk)+8)=oY
oZ= *_i64(a,uint32(l0)+664)
*_i64(a,uint32(dk))=oZ
be= *_i32(a,uint32(b)+224)
if be!=0{goto X
}
bf=K
bg=J
Y:bh=bg&15
if 16<=uint32(bg){goto Z
}
j0=bf
aa:if bh!=0{goto ab
}
*_i32(a,uint32(b)+224)=0
l:Fn18832(m,e,jW)
a=m.M
nV=m.ExcPending
if nV!=0{goto b
}
dl=l0+628
nW=int32(*_u8(a,uint32(l0)+80))
if nW&2!=0{goto ac
}
j1=K
ad:Fn20415(m,b,j1)
a=m.M
nX=m.ExcPending
if nX!=0{goto b
}
*_i32(a,uint32(l0)+688)= -1
dm=l1+c
nY=int32(*_u8(a,uint32(l0)+80))
if nY&2!=0{goto ae
}
j2=0
bi=j2
j3=j2
af:j4=K+bi
nZ=int32(*_u8(a,uint32(j4)))
j5=l3+c+bi
n0=int32(*_u8(a,uint32(j5)))
j6=1
n1=int32(*_u8(a,uint32(j4+j6)))
n2=int32(*_u8(a,uint32(j5+j6)))
j7=j3|(nZ^n0)|(n1^n2)
j8=bi+2
if 16!=j8{bi=j8
j3=j7
goto af
}
if j7!=0{goto ag
}
ka=l4-16
ah: *_i32(a,uint32(l2))=ka
Z=1
a:m.G0=e+160
return Z
w:base.Wasm_trap_unreachable()
for{}
e:if l3==0{goto ai
}
if l1==0{goto aj
}
if au&1!=0{goto ak
}
al:lP= -1
*_i32(a,uint32(l0)+688)=lP
if c!=lP{goto am
}
f=l4
an:ot=int32(*_u8(a,uint32(l0)+80))
if ot&2!=0{goto ao
}
bG= *_i32(a,uint32(b)+224)
if bG!=0{goto ap
}
bH=l3
bI=f
aq:bJ=bI&15
if 16<=uint32(bI){goto ar
}
lX=bH
as:if bJ!=0{goto at
}
*_i32(a,uint32(b)+224)=0
m:oy= *_i32(a,uint32(l0)+240)
oz= *_i32(a,uint32(oy)+4)
oA=m.T0[oz].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0+128,l1,l3,f)
a=m.M
oB=m.ExcPending
if oB!=0{goto b
}
au:o4= *_i64(a,uint32(l0)+672)
*_i64(a,uint32(l0)+672)=o4+base.I64_extend_i32_u(f)
if l4==f{dN=l4
goto f
}
oC=int32(*_u8(a,uint32(l0)+680))
bK=l1+f
dH=oC
bL=f
lY=0
dI=f+l3
av:if dH&1!=0{goto aw
}
ax:bR=l0+664
oG= *_i32(a,uint32(l0)+672)
ma=oG&15
if ma!=0{goto ay
}
az:aB=16
bX= *_i32(a,uint32(b)+224)
if bX!=0{goto aA
}
bY=bR
bZ=aB
aB:b0=bZ&15
if 16<=uint32(bZ){goto aC
}
mi=bY
aD:if b0!=0{goto aE
}
*_i32(a,uint32(b)+224)=0
n:aD=l0+628
oH=int32(*_u8(a,uint32(l0)+80))
if oH&2!=0{goto aF
}
mj=e
aG:Fn20415(m,b,mj)
a=m.M
oI=m.ExcPending
if oI!=0{goto b
}
oJ=int32(*_u8(a,uint32(l0)+680))
oK=oJ&253
*_u8(a,uint32(l0)+680)=uint8(oK)
oL=int32(*_u8(a,uint32(l0)+80))
mk=oL&2
ml=1
mm=0
if(base.B2i32(dI==mm)|lY)&ml==mm{goto aH
}
if mk!=0{X=l4
Y=ml
goto c
}
W=0
b2= *_i32(a,uint32(l0)+684)
if b2==W{goto aI
}
if b2!=1{goto aJ
}
dL=W
my=W
aK:oU=int32(*_u8(a,uint32(e+dL)))
oV=int32(*_u8(a,uint32(aD+dL)))
mz=my|(oU^oV)
aL:dM=mz
aM:if dM!=0{goto aN
}
mA=l4
aO:X=mA
Y=base.B2i32(dM==0)
c: *_i32(a,uint32(l2))=X
Z=Y
goto a
g: *_i32(a,uint32(l0)+288)=0
n=l0+304
E=l0+256
bj=l0+288
n3=m.G0
k=n3+ -64
kb= *_i32(a,uint32(bj)+12)
kc= *_i32(a,uint32(bj)+8)
kd= *_i32(a,uint32(bj)+4)
ke= *_i32(a,uint32(E)+28)
kf= *_i32(a,uint32(E)+24)
kg= *_i32(a,uint32(E)+20)
kh= *_i32(a,uint32(E)+16)
ki= *_i32(a,uint32(E)+12)
kj= *_i32(a,uint32(E)+8)
kk= *_i32(a,uint32(E)+4)
kl= *_i32(a,uint32(E))
n4= *_i32(a,uint32(bj))
bk=n
bl=24424272
aq=64
bm=n4
aP:do=kl
dp=kk
km=bm
dq=kj
dr=ki
kn=1634760805
ko=kh
kp=857760878
kq=kd
kr=2036477234
ks=kf
kt=kb
ku=ke
kv=kg
kw=kc
kx=1797285236
ky=22
aQ:kz=dr+kx
F=16
kA=base.I32_rotl(kt^kz,F)
kB=kA+ku
G=12
kC=base.I32_rotl(kB^dr,G)
kD=kC+kz
kE=do+kn
kF=base.I32_rotl(km^kE,F)
kG=kF+ko
kH=base.I32_rotl(kG^do,G)
kI=kH+kE
H=8
kJ=base.I32_rotl(kI^kF,H)
kK=kJ+kG
I=7
kL=base.I32_rotl(kK^kH,I)
kM=kD+kL
kN=dq+kr
kO=base.I32_rotl(kw^kN,F)
kP=kO+ks
kQ=base.I32_rotl(kP^dq,G)
kR=kQ+kN
kS=base.I32_rotl(kR^kO,H)
kT=base.I32_rotl(kM^kS,F)
kU=dp+kp
kV=base.I32_rotl(kq^kU,F)
kW=kV+kv
kX=base.I32_rotl(kW^dp,G)
kY=kX+kU
kZ=base.I32_rotl(kY^kV,H)
k0=kZ+kW
k1=kT+k0
k2=base.I32_rotl(k1^kL,G)
ds=k2+kM
dt=base.I32_rotl(ds^kT,H)
du=dt+k1
k3=base.I32_rotl(du^k2,I)
k4=base.I32_rotl(kA^kD,H)
k5=k4+kB
k6=base.I32_rotl(k5^kC,I)
k7=k6+kR
k8=base.I32_rotl(k7^kZ,F)
k9=k8+kK
la=base.I32_rotl(k9^k6,G)
dv=la+k7
dw=base.I32_rotl(dv^k8,H)
dx=dw+k9
lb=base.I32_rotl(dx^la,I)
lc=kP+kS
ld=base.I32_rotl(lc^kQ,I)
le=ld+kY
lf=base.I32_rotl(le^kJ,F)
lg=lf+k5
lh=base.I32_rotl(lg^ld,G)
dy=lh+le
dz=base.I32_rotl(dy^lf,H)
dA=dz+lg
li=base.I32_rotl(dA^lh,I)
lj=base.I32_rotl(kX^k0,I)
lk=lj+kI
ll=base.I32_rotl(k4^lk,F)
lm=ll+lc
ln=base.I32_rotl(lm^lj,G)
dB=ln+lk
dC=base.I32_rotl(dB^ll,H)
dD=dC+lm
lo=base.I32_rotl(dD^ln,I)
lp=2
lq=ky-lp
if uint32(lp)<uint32(lq){do=k3
dp=lo
km=dz
dq=li
dr=lb
kn=dB
ko=dx
kp=dy
kq=dw
kr=dv
ks=dD
kt=dC
ku=dA
kv=du
kw=dt
kx=ds
ky=lq
goto aQ
}
*_i32(a,uint32(k)+60)=dC+kb
*_i32(a,uint32(k)+56)=dt+kc
*_i32(a,uint32(k)+52)=dw+kd
*_i32(a,uint32(k)+48)=dz+bm
*_i32(a,uint32(k)+44)=dA+ke
*_i32(a,uint32(k)+40)=dD+kf
*_i32(a,uint32(k)+36)=du+kg
*_i32(a,uint32(k)+32)=dx+kh
*_i32(a,uint32(k)+28)=lb+ki
*_i32(a,uint32(k)+24)=li+kj
*_i32(a,uint32(k)+20)=lo+kk
*_i32(a,uint32(k)+16)=k3+kl
*_i32(a,uint32(k)+12)=ds+1797285236
*_i32(a,uint32(k)+8)=dv+2036477234
*_i32(a,uint32(k)+4)=dy+857760878
*_i32(a,uint32(k))=dB+1634760805
lr=64
if uint32(lr)<=uint32(aq){goto aR
}
S=aq
aS:ls=0
if aq!=1{goto aT
}
bn=ls
aU:ob=int32(*_u8(a,uint32(bn+k)))
oc=int32(*_u8(a,uint32(bl+bn)))
od=ob^oc
*_u8(a,uint32(bk+bn))=uint8(od)
aV:lw=aq-S
if lw!=0{bk=bk+S
bl=bl+S
aq=lw
bm=bm+1
goto aP
}
lx=0
oe= *_i32(a,uint32(n)+16)
*_i32(a,uint32(b)+192)=oe
of= *_i32(a,uint32(n)+20)
*_i32(a,uint32(b)+196)=of
og= *_i32(a,uint32(n)+24)
*_i32(a,uint32(b)+200)=og
oh= *_i32(a,uint32(n)+28)
mE=0
*_i64(a,uint32(b))=mE
*_i32(a,uint32(b)+204)=oh
*_i64(a,uint32(b)+8)=mE
*_i32(a,uint32(b)+16)=lx
oi= *_i32(a,uint32(n))
*_i32(a,uint32(b)+20)=oi&268435455
oj= *_i32(a,uint32(n)+4)
dG=268435452
*_i32(a,uint32(b)+24)=oj&dG
ok= *_i32(a,uint32(n)+8)
*_i32(a,uint32(b)+28)=ok&dG
ol= *_i32(a,uint32(n)+12)
*_i32(a,uint32(b)+224)=lx
*_i32(a,uint32(b)+32)=ol&dG
mF=0
*_i64(a,uint32(l0)+664)=mF
*_i32(a,uint32(l0)+368)=0
*_i32(a,uint32(l0)+288)=1
*_i64(a,uint32(l0)+672)=mF
om=int32(*_u8(a,uint32(l0)+680))
ly=om|2
*_u8(a,uint32(l0)+680)=uint8(ly)
if c== -1{au=ly
goto e
}
bo=l0+644
as=13
bp= *_i32(a,uint32(b)+224)
if bp!=0{goto aW
}
bq=bo
br=as
aX:bs=br&15
if 16<=uint32(br){goto aY
}
lC=bq
aZ:if bs!=0{goto a0
}
*_i32(a,uint32(b)+224)=0
o: *_i64(a,uint32(l0)+664)=13
on=int32(*_u8(a,uint32(l0)+680))
lD=on|1
*_u8(a,uint32(l0)+680)=uint8(lD)
au=lD
goto e
x:mJ=m.G0
g=mJ+ -64
dP= *_i32(a,uint32(l)+12)
dQ= *_i32(a,uint32(l)+8)
dR= *_i32(a,uint32(l)+4)
dS= *_i32(a,uint32(d)+28)
dT= *_i32(a,uint32(d)+24)
dU= *_i32(a,uint32(d)+20)
dV= *_i32(a,uint32(d)+16)
dW= *_i32(a,uint32(d)+12)
dX= *_i32(a,uint32(d)+8)
dY= *_i32(a,uint32(d)+4)
dZ= *_i32(a,uint32(d))
mK= *_i32(a,uint32(l))
aE=e
aF=24424272
aa=128
aG=mK
a1:b4=dZ
b5=dY
d0=aG
b6=dX
b7=dW
d1=1634760805
d2=dV
d3=857760878
d4=dR
d5=2036477234
d6=dT
d7=dP
d8=dS
d9=dU
ea=dQ
eb=1797285236
ec=22
a2:ed=b7+eb
o=16
ee=base.I32_rotl(d7^ed,o)
ef=ee+d8
p=12
eg=base.I32_rotl(ef^b7,p)
eh=eg+ed
ei=b4+d1
ej=base.I32_rotl(d0^ei,o)
ek=ej+d2
el=base.I32_rotl(ek^b4,p)
em=el+ei
q=8
en=base.I32_rotl(em^ej,q)
eo=en+ek
r=7
ep=base.I32_rotl(eo^el,r)
eq=eh+ep
er=b6+d5
es=base.I32_rotl(ea^er,o)
et=es+d6
eu=base.I32_rotl(et^b6,p)
ev=eu+er
ew=base.I32_rotl(ev^es,q)
ex=base.I32_rotl(eq^ew,o)
ey=b5+d3
ez=base.I32_rotl(d4^ey,o)
eA=ez+d9
eB=base.I32_rotl(eA^b5,p)
eC=eB+ey
eD=base.I32_rotl(eC^ez,q)
eE=eD+eA
eF=ex+eE
eG=base.I32_rotl(eF^ep,p)
b8=eG+eq
b9=base.I32_rotl(b8^ex,q)
ca=b9+eF
eH=base.I32_rotl(ca^eG,r)
eI=base.I32_rotl(ee^eh,q)
eJ=eI+ef
eK=base.I32_rotl(eJ^eg,r)
eL=eK+ev
eM=base.I32_rotl(eL^eD,o)
eN=eM+eo
eO=base.I32_rotl(eN^eK,p)
cb=eO+eL
cc=base.I32_rotl(cb^eM,q)
cd=cc+eN
eP=base.I32_rotl(cd^eO,r)
eQ=et+ew
eR=base.I32_rotl(eQ^eu,r)
eS=eR+eC
eT=base.I32_rotl(eS^en,o)
eU=eT+eJ
eV=base.I32_rotl(eU^eR,p)
ce=eV+eS
cf=base.I32_rotl(ce^eT,q)
cg=cf+eU
eW=base.I32_rotl(cg^eV,r)
eX=base.I32_rotl(eB^eE,r)
eY=eX+em
eZ=base.I32_rotl(eI^eY,o)
e0=eZ+eQ
e1=base.I32_rotl(e0^eX,p)
ch=e1+eY
ci=base.I32_rotl(ch^eZ,q)
cj=ci+e0
e2=base.I32_rotl(cj^e1,r)
e3=2
e4=ec-e3
if uint32(e3)<uint32(e4){b4=eH
b5=e2
d0=cf
b6=eW
b7=eP
d1=ch
d2=cd
d3=ce
d4=cc
d5=cb
d6=cj
d7=ci
d8=cg
d9=ca
ea=b9
eb=b8
ec=e4
goto a2
}
*_i32(a,uint32(g)+60)=ci+dP
*_i32(a,uint32(g)+56)=b9+dQ
*_i32(a,uint32(g)+52)=cc+dR
*_i32(a,uint32(g)+48)=cf+aG
*_i32(a,uint32(g)+44)=cg+dS
*_i32(a,uint32(g)+40)=cj+dT
*_i32(a,uint32(g)+36)=ca+dU
*_i32(a,uint32(g)+32)=cd+dV
*_i32(a,uint32(g)+28)=eP+dW
*_i32(a,uint32(g)+24)=eW+dX
*_i32(a,uint32(g)+20)=e2+dY
*_i32(a,uint32(g)+16)=eH+dZ
*_i32(a,uint32(g)+12)=b8+1797285236
*_i32(a,uint32(g)+8)=cb+2036477234
*_i32(a,uint32(g)+4)=ce+857760878
*_i32(a,uint32(g))=ch+1634760805
e5=64
if uint32(e5)<=uint32(aa){goto a3
}
N=aa
a4:e6=0
if aa!=1{goto a5
}
aH=e6
a6:mR=int32(*_u8(a,uint32(aH+g)))
mS=int32(*_u8(a,uint32(aF+aH)))
mT=mR^mS
*_u8(a,uint32(aE+aH))=uint8(mT)
a7:fa=aa-N
if fa!=0{aE=aE+N
aF=aF+N
aa=fa
aG=aG+1
goto a1
}
fb=0
mU= *_i32(a,uint32(e)+16)
*_i32(a,uint32(b)+192)=mU
mV= *_i32(a,uint32(e)+20)
*_i32(a,uint32(b)+196)=mV
mW= *_i32(a,uint32(e)+24)
*_i32(a,uint32(b)+200)=mW
mX= *_i32(a,uint32(e)+28)
mC=0
*_i64(a,uint32(b))=mC
*_i32(a,uint32(b)+204)=mX
*_i64(a,uint32(b)+8)=mC
*_i32(a,uint32(b)+16)=fb
mY= *_i32(a,uint32(e))
*_i32(a,uint32(b)+20)=mY&268435455
mZ= *_i32(a,uint32(e)+4)
cm=268435452
*_i32(a,uint32(b)+24)=mZ&cm
m0= *_i32(a,uint32(e)+8)
*_i32(a,uint32(b)+28)=m0&cm
m1= *_i32(a,uint32(e)+12)
*_i32(a,uint32(b)+224)=fb
*_i32(a,uint32(b)+32)=m1&cm
*_i32(a,uint32(l0)+368)=0
*_i64(a,uint32(l0)+672)=base.I64_extend_i32_u(c)
*_i64(a,uint32(l0)+664)=13
cn=e+48
oW= *_i64(a,uint32(l0)+644)
*_i64(a,uint32(cn))=oW
oX= *_i64(a,uint32(l0)+652)
*_i64(a,uint32(cn)+8)=oX
m2=int32(*_u8(a,uint32(l0)+80))
if m2&2!=0{goto a8
}
if c==0{goto d
}
fn=0
if c!=1{goto a9
}
aJ=fn
ba:fw=aJ+L
nd=int32(*_u8(a,uint32(fw)))
fx=int32(*_u8(a,uint32(l3+aJ)))
*_u8(a,uint32(fw))=uint8(fx)
ne=nd^fx
*_u8(a,uint32(l1+aJ))=uint8(ne)
d:cq=(0-c)&15
if cq!=0{goto bb
}
bc:fy=cq+c
J=fy+32
dk=fy+L
K=cn
jW=128
goto W
a3:N=e5
goto a4
a5:ab=e6
bd:e7=aE+ab
e8=ab+g
mL=int32(*_u8(a,uint32(e8)))
e9=aF+ab
mM=int32(*_u8(a,uint32(e9)))
mN=mL^mM
*_u8(a,uint32(e7))=uint8(mN)
ck=1
mO=int32(*_u8(a,uint32(e8+ck)))
mP=int32(*_u8(a,uint32(e9+ck)))
mQ=mO^mP
*_u8(a,uint32(e7+ck))=uint8(mQ)
cl=ab+2
if N&126!=cl{ab=cl
goto bd
}
if N&1==0{goto a7
}
aH=cl
goto a6
a8:if c==0{goto d
}
fc=0
if c!=1{goto be
}
aI=fc
bf:fl=aI+L
m7=int32(*_u8(a,uint32(fl)))
m8=int32(*_u8(a,uint32(l3+aI)))
fm=m7^m8
*_u8(a,uint32(fl))=uint8(fm)
*_u8(a,uint32(l1+aI))=uint8(fm)
goto d
be:ac=fc
bg:fd=l1+ac
fe=ac+e
ff=fe- -64
m3=int32(*_u8(a,uint32(ff)))
fg=l3+ac
m4=int32(*_u8(a,uint32(fg)))
fh=m3^m4
*_u8(a,uint32(fd))=uint8(fh)
*_u8(a,uint32(ff))=uint8(fh)
fi=1
fj=fe+65
m5=int32(*_u8(a,uint32(fj)))
m6=int32(*_u8(a,uint32(fg+fi)))
fk=m5^m6
*_u8(a,uint32(fd+fi))=uint8(fk)
*_u8(a,uint32(fj))=uint8(fk)
co=ac+2
if c&126!=co{ac=co
goto bg
}
if c&1==0{goto d
}
aI=co
goto bf
a9:ad=fn
bh:fo=l1+ad
fp=l3+ad
fq=int32(*_u8(a,uint32(fp)))
fr=ad+e
fs=fr- -64
m9=int32(*_u8(a,uint32(fs)))
na=fq^m9
*_u8(a,uint32(fo))=uint8(na)
*_u8(a,uint32(fs))=uint8(fq)
ft=fr+65
nb=int32(*_u8(a,uint32(ft)))
fu=1
fv=int32(*_u8(a,uint32(fp+fu)))
*_u8(a,uint32(ft))=uint8(fv)
nc=nb^fv
*_u8(a,uint32(fo+fu))=uint8(nc)
cp=ad+2
if c&126!=cp{ad=cp
goto bh
}
if c&1==0{goto d
}
aJ=cp
goto ba
bb:base.MemoryFill(m,c+L,int32(0),cq)
goto bc
A:O=gQ
goto B
C:af=gR
bi:gS=aK+af
gT=af+h
nh=int32(*_u8(a,uint32(gT)))
gU=aL+af
ni=int32(*_u8(a,uint32(gU)))
nj=nh^ni
*_u8(a,uint32(gS))=uint8(nj)
cH=1
nk=int32(*_u8(a,uint32(gT+cH)))
nl=int32(*_u8(a,uint32(gU+cH)))
nm=nk^nl
*_u8(a,uint32(gS+cH))=uint8(nm)
cI=af+2
if O&126!=cI{af=cI
goto bi
}
if O&1==0{goto E
}
aN=cI
goto D
J:if aS!=0{goto bj
}
bk: *_i32(a,uint32(b)+224)=aS
goto h
bl:base.MemoryCopy(m,gY,aO,ag)
*_i32(a,uint32(b)+224)=ag+aP
goto h
F:gX=l0+584
gY=gX+aP
ah=16-aP
if uint32(ag)<uint32(ah){goto bl
}
if ah!=0{goto bm
}
bn:Fn20414(m,b,gX,16,1)
a=m.M
aQ=aO+ah
aR=ag-ah
goto G
bm:base.MemoryCopy(m,gY,aO,ah)
goto bn
H:gZ=aR& -16
Fn20414(m,b,aQ,gZ,1)
a=m.M
g0=aQ+gZ
goto I
bj:base.MemoryCopy(m,l0+584,g0,aS)
goto bk
K:if c!=0{goto bo
}
bp:aX= *_i32(a,uint32(b)+224)
if aX!=0{goto bq
}
aY=l1
aZ=c
br:a0=aZ&15
if 16<=uint32(aZ){goto bs
}
ir=aY
bt:if a0!=0{goto bu
}
*_i32(a,uint32(b)+224)=0
p:goto j
bo:nz=m.G0
i=nz+ -64
g1= *_i32(a,uint32(l)+12)
g2= *_i32(a,uint32(l)+8)
g3= *_i32(a,uint32(l)+4)
g4= *_i32(a,uint32(d)+28)
g5= *_i32(a,uint32(d)+24)
g6= *_i32(a,uint32(d)+20)
g7= *_i32(a,uint32(d)+16)
g8= *_i32(a,uint32(d)+12)
g9= *_i32(a,uint32(d)+8)
ha= *_i32(a,uint32(d)+4)
hb= *_i32(a,uint32(d))
nA= *_i32(a,uint32(l))
aT=l1
aU=l3
ai=c
aV=nA
bv:cK=hb
cL=ha
hc=aV
cM=g9
cN=g8
hd=1634760805
he=g7
hf=857760878
hg=g3
hh=2036477234
hi=g5
hj=g1
hk=g4
hl=g6
hm=g2
hn=1797285236
ho=22
bw:hp=cN+hn
w=16
hq=base.I32_rotl(hj^hp,w)
hr=hq+hk
x=12
hs=base.I32_rotl(hr^cN,x)
ht=hs+hp
hu=cK+hd
hv=base.I32_rotl(hc^hu,w)
hw=hv+he
hx=base.I32_rotl(hw^cK,x)
hy=hx+hu
y=8
hz=base.I32_rotl(hy^hv,y)
hA=hz+hw
z=7
hB=base.I32_rotl(hA^hx,z)
hC=ht+hB
hD=cM+hh
hE=base.I32_rotl(hm^hD,w)
hF=hE+hi
hG=base.I32_rotl(hF^cM,x)
hH=hG+hD
hI=base.I32_rotl(hH^hE,y)
hJ=base.I32_rotl(hC^hI,w)
hK=cL+hf
hL=base.I32_rotl(hg^hK,w)
hM=hL+hl
hN=base.I32_rotl(hM^cL,x)
hO=hN+hK
hP=base.I32_rotl(hO^hL,y)
hQ=hP+hM
hR=hJ+hQ
hS=base.I32_rotl(hR^hB,x)
cO=hS+hC
cP=base.I32_rotl(cO^hJ,y)
cQ=cP+hR
hT=base.I32_rotl(cQ^hS,z)
hU=base.I32_rotl(hq^ht,y)
hV=hU+hr
hW=base.I32_rotl(hV^hs,z)
hX=hW+hH
hY=base.I32_rotl(hX^hP,w)
hZ=hY+hA
h0=base.I32_rotl(hZ^hW,x)
cR=h0+hX
cS=base.I32_rotl(cR^hY,y)
cT=cS+hZ
h1=base.I32_rotl(cT^h0,z)
h2=hF+hI
h3=base.I32_rotl(h2^hG,z)
h4=h3+hO
h5=base.I32_rotl(h4^hz,w)
h6=h5+hV
h7=base.I32_rotl(h6^h3,x)
cU=h7+h4
cV=base.I32_rotl(cU^h5,y)
cW=cV+h6
h8=base.I32_rotl(cW^h7,z)
h9=base.I32_rotl(hN^hQ,z)
ia=h9+hy
ib=base.I32_rotl(hU^ia,w)
ic=ib+h2
id=base.I32_rotl(ic^h9,x)
cX=id+ia
cY=base.I32_rotl(cX^ib,y)
cZ=cY+ic
ie=base.I32_rotl(cZ^id,z)
ig=2
ih=ho-ig
if uint32(ig)<uint32(ih){cK=hT
cL=ie
hc=cV
cM=h8
cN=h1
hd=cX
he=cT
hf=cU
hg=cS
hh=cR
hi=cZ
hj=cY
hk=cW
hl=cQ
hm=cP
hn=cO
ho=ih
goto bw
}
*_i32(a,uint32(i)+60)=cY+g1
*_i32(a,uint32(i)+56)=cP+g2
*_i32(a,uint32(i)+52)=cS+g3
*_i32(a,uint32(i)+48)=cV+aV
*_i32(a,uint32(i)+44)=cW+g4
*_i32(a,uint32(i)+40)=cZ+g5
*_i32(a,uint32(i)+36)=cQ+g6
*_i32(a,uint32(i)+32)=cT+g7
*_i32(a,uint32(i)+28)=h1+g8
*_i32(a,uint32(i)+24)=h8+g9
*_i32(a,uint32(i)+20)=ie+ha
*_i32(a,uint32(i)+16)=hT+hb
*_i32(a,uint32(i)+12)=cO+1797285236
*_i32(a,uint32(i)+8)=cR+2036477234
*_i32(a,uint32(i)+4)=cU+857760878
*_i32(a,uint32(i))=cX+1634760805
ii=64
if uint32(ii)<=uint32(ai){goto bx
}
P=ai
by:ij=0
if ai!=1{goto bz
}
aW=ij
bA:nH=int32(*_u8(a,uint32(aW+i)))
nI=int32(*_u8(a,uint32(aU+aW)))
nJ=nH^nI
*_u8(a,uint32(aT+aW))=uint8(nJ)
bB:in=ai-P
if in!=0{aT=aT+P
aU=aU+P
ai=in
aV=aV+1
goto bv
}
goto bp
bx:P=ii
goto by
bz:aj=ij
bC:ik=aT+aj
il=aj+i
nB=int32(*_u8(a,uint32(il)))
im=aU+aj
nC=int32(*_u8(a,uint32(im)))
nD=nB^nC
*_u8(a,uint32(ik))=uint8(nD)
c0=1
nE=int32(*_u8(a,uint32(il+c0)))
nF=int32(*_u8(a,uint32(im+c0)))
nG=nE^nF
*_u8(a,uint32(ik+c0))=uint8(nG)
c1=aj+2
if P&126!=c1{aj=c1
goto bC
}
if P&1==0{goto bB
}
aW=c1
goto bA
bu:if a0!=0{goto bD
}
bE: *_i32(a,uint32(b)+224)=a0
goto p
bF:if c!=0{goto bG
}
bH: *_i32(a,uint32(b)+224)=c+aX
goto p
bq:io=l0+584
ip=io+aX
ak=16-aX
if uint32(c)<uint32(ak){goto bF
}
if ak!=0{goto bI
}
bJ:Fn20414(m,b,io,16,1)
a=m.M
aY=l1+ak
aZ=c-ak
goto br
bI:base.MemoryCopy(m,ip,l1,ak)
goto bJ
bs:iq=aZ& -16
Fn20414(m,b,aY,iq,1)
a=m.M
ir=aY+iq
goto bt
bG:base.MemoryCopy(m,ip,l1,c)
goto bH
bD:base.MemoryCopy(m,l0+584,ir,a0)
goto bE
P:if a4!=0{goto bK
}
bL: *_i32(a,uint32(b)+224)=a4
goto i
bM:if c!=0{goto bN
}
bO: *_i32(a,uint32(b)+224)=c+a1
goto i
L:is=l0+584
it=is+a1
al=16-a1
if uint32(c)<uint32(al){goto bM
}
if al!=0{goto bP
}
bQ:Fn20414(m,b,is,16,1)
a=m.M
a2=l3+al
a3=c-al
goto M
bP:base.MemoryCopy(m,it,l3,al)
goto bQ
N:iu=a3& -16
Fn20414(m,b,a2,iu,1)
a=m.M
iv=a2+iu
goto O
bN:base.MemoryCopy(m,it,l3,c)
goto bO
bK:base.MemoryCopy(m,l0+584,iv,a4)
goto bL
Q:nK=m.G0
j=nK+ -64
iw= *_i32(a,uint32(l)+12)
ix= *_i32(a,uint32(l)+8)
iy= *_i32(a,uint32(l)+4)
iz= *_i32(a,uint32(d)+28)
iA= *_i32(a,uint32(d)+24)
iB= *_i32(a,uint32(d)+20)
iC= *_i32(a,uint32(d)+16)
iD= *_i32(a,uint32(d)+12)
iE= *_i32(a,uint32(d)+8)
iF= *_i32(a,uint32(d)+4)
iG= *_i32(a,uint32(d))
nL= *_i32(a,uint32(l))
a5=l1
a6=l3
am=c
a7=nL
bR:c2=iG
c3=iF
iH=a7
c4=iE
c5=iD
iI=1634760805
iJ=iC
iK=857760878
iL=iy
iM=2036477234
iN=iA
iO=iw
iP=iz
iQ=iB
iR=ix
iS=1797285236
iT=22
bS:iU=c5+iS
A=16
iV=base.I32_rotl(iO^iU,A)
iW=iV+iP
B=12
iX=base.I32_rotl(iW^c5,B)
iY=iX+iU
iZ=c2+iI
i0=base.I32_rotl(iH^iZ,A)
i1=i0+iJ
i2=base.I32_rotl(i1^c2,B)
i3=i2+iZ
C=8
i4=base.I32_rotl(i3^i0,C)
i5=i4+i1
D=7
i6=base.I32_rotl(i5^i2,D)
i7=iY+i6
i8=c4+iM
i9=base.I32_rotl(iR^i8,A)
ja=i9+iN
jb=base.I32_rotl(ja^c4,B)
jc=jb+i8
jd=base.I32_rotl(jc^i9,C)
je=base.I32_rotl(i7^jd,A)
jf=c3+iK
jg=base.I32_rotl(iL^jf,A)
jh=jg+iQ
ji=base.I32_rotl(jh^c3,B)
jj=ji+jf
jk=base.I32_rotl(jj^jg,C)
jl=jk+jh
jm=je+jl
jn=base.I32_rotl(jm^i6,B)
c6=jn+i7
c7=base.I32_rotl(c6^je,C)
c8=c7+jm
jo=base.I32_rotl(c8^jn,D)
jp=base.I32_rotl(iV^iY,C)
jq=jp+iW
jr=base.I32_rotl(jq^iX,D)
js=jr+jc
jt=base.I32_rotl(js^jk,A)
ju=jt+i5
jv=base.I32_rotl(ju^jr,B)
c9=jv+js
da=base.I32_rotl(c9^jt,C)
db=da+ju
jw=base.I32_rotl(db^jv,D)
jx=ja+jd
jy=base.I32_rotl(jx^jb,D)
jz=jy+jj
jA=base.I32_rotl(jz^i4,A)
jB=jA+jq
jC=base.I32_rotl(jB^jy,B)
dc=jC+jz
dd=base.I32_rotl(dc^jA,C)
de=dd+jB
jD=base.I32_rotl(de^jC,D)
jE=base.I32_rotl(ji^jl,D)
jF=jE+i3
jG=base.I32_rotl(jp^jF,A)
jH=jG+jx
jI=base.I32_rotl(jH^jE,B)
df=jI+jF
dg=base.I32_rotl(df^jG,C)
dh=dg+jH
jJ=base.I32_rotl(dh^jI,D)
jK=2
jL=iT-jK
if uint32(jK)<uint32(jL){c2=jo
c3=jJ
iH=dd
c4=jD
c5=jw
iI=df
iJ=db
iK=dc
iL=da
iM=c9
iN=dh
iO=dg
iP=de
iQ=c8
iR=c7
iS=c6
iT=jL
goto bS
}
*_i32(a,uint32(j)+60)=dg+iw
*_i32(a,uint32(j)+56)=c7+ix
*_i32(a,uint32(j)+52)=da+iy
*_i32(a,uint32(j)+48)=dd+a7
*_i32(a,uint32(j)+44)=de+iz
*_i32(a,uint32(j)+40)=dh+iA
*_i32(a,uint32(j)+36)=c8+iB
*_i32(a,uint32(j)+32)=db+iC
*_i32(a,uint32(j)+28)=jw+iD
*_i32(a,uint32(j)+24)=jD+iE
*_i32(a,uint32(j)+20)=jJ+iF
*_i32(a,uint32(j)+16)=jo+iG
*_i32(a,uint32(j)+12)=c6+1797285236
*_i32(a,uint32(j)+8)=c9+2036477234
*_i32(a,uint32(j)+4)=dc+857760878
*_i32(a,uint32(j))=df+1634760805
jM=64
if uint32(jM)<=uint32(am){goto bT
}
Q=am
bU:jN=0
if am!=1{goto bV
}
a8=jN
bW:nS=int32(*_u8(a,uint32(a8+j)))
nT=int32(*_u8(a,uint32(a6+a8)))
nU=nS^nT
*_u8(a,uint32(a5+a8))=uint8(nU)
bX:jR=am-Q
if jR!=0{a5=a5+Q
a6=a6+Q
am=jR
a7=a7+1
goto bR
}
goto j
bT:Q=jM
goto bU
bV:an=jN
bY:jO=a5+an
jP=an+j
nM=int32(*_u8(a,uint32(jP)))
jQ=a6+an
nN=int32(*_u8(a,uint32(jQ)))
nO=nM^nN
*_u8(a,uint32(jO))=uint8(nO)
di=1
nP=int32(*_u8(a,uint32(jP+di)))
nQ=int32(*_u8(a,uint32(jQ+di)))
nR=nP^nQ
*_u8(a,uint32(jO+di))=uint8(nR)
dj=an+2
if Q&126!=dj{an=dj
goto bY
}
if Q&1==0{goto bX
}
a8=dj
goto bW
V:if bd!=0{goto bZ
}
b0: *_i32(a,uint32(b)+224)=bd
goto k
b1:if R!=0{goto b2
}
b3: *_i32(a,uint32(b)+224)=R+ba
goto k
R:jS=l0+584
jT=jS+ba
ao=16-ba
if uint32(R)<uint32(ao){goto b1
}
if ao!=0{goto b4
}
b5:Fn20414(m,b,jS,16,1)
a=m.M
bb=a9+ao
bc=R-ao
goto S
b4:base.MemoryCopy(m,jT,a9,ao)
goto b5
T:jU=bc& -16
Fn20414(m,b,bb,jU,1)
a=m.M
jV=bb+jU
goto U
b2:base.MemoryCopy(m,jT,a9,R)
goto b3
bZ:base.MemoryCopy(m,l0+584,jV,bd)
goto b0
ab:if bh!=0{goto b6
}
b7: *_i32(a,uint32(b)+224)=bh
goto l
b8:if J!=0{goto b9
}
ca: *_i32(a,uint32(b)+224)=J+be
goto l
X:jX=l0+584
jY=jX+be
ap=16-be
if uint32(J)<uint32(ap){goto b8
}
if ap!=0{goto cb
}
cc:Fn20414(m,b,jX,16,1)
a=m.M
bf=K+ap
bg=J-ap
goto Y
cb:base.MemoryCopy(m,jY,K,ap)
goto cc
Z:jZ=bg& -16
Fn20414(m,b,bf,jZ,1)
a=m.M
j0=bf+jZ
goto aa
b9:base.MemoryCopy(m,jY,K,J)
goto ca
b6:base.MemoryCopy(m,l0+584,j0,bh)
goto b7
b:return 0
ac:j1=dl
goto ad
ae:o0= *_i64(a,uint32(dl)+8)
*_i64(a,uint32(dm)+8)=o0
o1= *_i64(a,uint32(dl))
*_i64(a,uint32(dm))=o1
ka=l4
goto ah
ag:dn=0
if uint32(l4)<17{Z=dn
goto a
}
j9=l4-16
if j9==0{Z=dn
goto a
}
base.MemoryFill(m,dm-l4+16,int32(0),j9)
Z=dn
goto a
aR:S=lr
goto aS
aT:ar=ls
cd:lt=bk+ar
lu=ar+k
n5=int32(*_u8(a,uint32(lu)))
lv=bl+ar
n6=int32(*_u8(a,uint32(lv)))
n7=n5^n6
*_u8(a,uint32(lt))=uint8(n7)
dE=1
n8=int32(*_u8(a,uint32(lu+dE)))
n9=int32(*_u8(a,uint32(lv+dE)))
oa=n8^n9
*_u8(a,uint32(lt+dE))=uint8(oa)
dF=ar+2
if S&126!=dF{ar=dF
goto cd
}
if S&1==0{goto aV
}
bn=dF
goto aU
a0:if bs!=0{goto ce
}
cf: *_i32(a,uint32(b)+224)=bs
goto o
cg:base.MemoryCopy(m,lA,bo,as)
*_i32(a,uint32(b)+224)=as+bp
goto o
aW:lz=l0+584
lA=lz+bp
at=16-bp
if uint32(as)<uint32(at){goto cg
}
if at!=0{goto ch
}
ci:Fn20414(m,b,lz,16,1)
a=m.M
bq=bo+at
br=as-at
goto aX
ch:base.MemoryCopy(m,lA,bo,at)
goto ci
aY:lB=br& -16
Fn20414(m,b,bq,lB,1)
a=m.M
lC=bq+lB
goto aZ
ce:base.MemoryCopy(m,l0+584,lC,bs)
goto cf
q:mB=0
X=mB
Y=mB
goto c
f:X=dN
Y=1
goto c
ai:bK=l1
dH=au
bL=c
lY=base.B2i32(l4==c)
dI=0
goto av
aj:o2= *_i64(a,uint32(l0)+672)
if o2!=0{goto q
}
bt= *_i32(a,uint32(b)+224)
if bt!=0{goto cj
}
bu=l3
bv=l4
ck:bw=bv&15
if 16<=uint32(bv){goto cl
}
lH=bu
cm:if bw!=0{goto cn
}
*_i32(a,uint32(b)+224)=0
r:o3= *_i64(a,uint32(l0)+664)
*_i64(a,uint32(l0)+664)=o3+base.I64_extend_i32_u(l4)
lI=1
oo=int32(*_u8(a,uint32(l0)+680))
op=oo|lI
*_u8(a,uint32(l0)+680)=uint8(op)
X=l4
Y=lI
goto c
cn:if bw!=0{goto co
}
cp: *_i32(a,uint32(b)+224)=bw
goto r
cq:if l4!=0{goto cr
}
cs: *_i32(a,uint32(b)+224)=l4+bt
goto r
cj:lE=l0+584
lF=lE+bt
av=16-bt
if uint32(l4)<uint32(av){goto cq
}
if av!=0{goto ct
}
cu:Fn20414(m,b,lE,16,1)
a=m.M
bu=l3+av
bv=l4-av
goto ck
ct:base.MemoryCopy(m,lF,l3,av)
goto cu
cl:lG=bv& -16
Fn20414(m,b,bu,lG,1)
a=m.M
lH=bu+lG
goto cm
cr:base.MemoryCopy(m,lF,l3,l4)
goto cs
co:base.MemoryCopy(m,l0+584,lH,bw)
goto cp
ak:oq= *_i32(a,uint32(l0)+664)
lJ=oq&15
if lJ!=0{goto cv
}
lO=au
cw:os=lO&254
*_u8(a,uint32(l0)+680)=uint8(os)
goto al
cv:bx=24424272
T=16-lJ
by= *_i32(a,uint32(b)+224)
if by!=0{goto cx
}
bz=bx
bA=T
cy:bB=bA&15
if 16<=uint32(bA){goto cz
}
lN=bz
cA:if bB!=0{goto cB
}
*_i32(a,uint32(b)+224)=0
s:or=int32(*_u8(a,uint32(l0)+680))
lO=or
goto cw
cB:if bB!=0{goto cC
}
cD: *_i32(a,uint32(b)+224)=bB
goto s
cE:if T!=0{goto cF
}
cG: *_i32(a,uint32(b)+224)=T+by
goto s
cx:lK=l0+584
lL=lK+by
aw=16-by
if uint32(T)<uint32(aw){goto cE
}
if aw!=0{goto cH
}
cI:Fn20414(m,b,lK,16,1)
a=m.M
bz=bx+aw
bA=T-aw
goto cy
cH:base.MemoryCopy(m,lL,bx,aw)
goto cI
cz:lM=bA& -16
Fn20414(m,b,bz,lM,1)
a=m.M
lN=bz+lM
goto cA
cF:base.MemoryCopy(m,lL,bx,T)
goto cG
cC:base.MemoryCopy(m,l0+584,lN,bB)
goto cD
am:if l4!=c+16{goto q
}
f=c
goto an
ao:ou= *_i32(a,uint32(l0)+240)
ov= *_i32(a,uint32(ou)+4)
ow=m.T0[ov].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0+128,l1,l3,f)
a=m.M
ox=m.ExcPending
if ox!=0{goto b
}
bC= *_i32(a,uint32(b)+224)
if bC!=0{goto cJ
}
bD=l1
bE=f
cK:bF=bE&15
if 16<=uint32(bE){goto cL
}
lT=bD
cM:if bF!=0{goto cN
}
*_i32(a,uint32(b)+224)=0
t:goto au
cN:if bF!=0{goto cO
}
cP: *_i32(a,uint32(b)+224)=bF
goto t
cQ:if f!=0{goto cR
}
cS: *_i32(a,uint32(b)+224)=f+bC
goto t
cJ:lQ=l0+584
lR=lQ+bC
ax=16-bC
if uint32(f)<uint32(ax){goto cQ
}
if ax!=0{goto cT
}
cU:Fn20414(m,b,lQ,16,1)
a=m.M
bD=l1+ax
bE=f-ax
goto cK
cT:base.MemoryCopy(m,lR,l1,ax)
goto cU
cL:lS=bE& -16
Fn20414(m,b,bD,lS,1)
a=m.M
lT=bD+lS
goto cM
cR:base.MemoryCopy(m,lR,l1,f)
goto cS
cO:base.MemoryCopy(m,l0+584,lT,bF)
goto cP
at:if bJ!=0{goto cV
}
cW: *_i32(a,uint32(b)+224)=bJ
goto m
cX:if f!=0{goto cY
}
cZ: *_i32(a,uint32(b)+224)=f+bG
goto m
ap:lU=l0+584
lV=lU+bG
ay=16-bG
if uint32(f)<uint32(ay){goto cX
}
if ay!=0{goto c0
}
c1:Fn20414(m,b,lU,16,1)
a=m.M
bH=l3+ay
bI=f-ay
goto aq
c0:base.MemoryCopy(m,lV,l3,ay)
goto c1
ar:lW=bI& -16
Fn20414(m,b,bH,lW,1)
a=m.M
lX=bH+lW
goto as
cY:base.MemoryCopy(m,lV,l3,f)
goto cZ
cV:base.MemoryCopy(m,l0+584,lX,bJ)
goto cW
aw:oD= *_i32(a,uint32(l0)+664)
lZ=oD&15
if lZ!=0{goto c2
}
l9=dH
c3:oF=l9&254
*_u8(a,uint32(l0)+680)=uint8(oF)
goto ax
c2:bM=24424272
U=16-lZ
bN= *_i32(a,uint32(b)+224)
if bN!=0{goto c4
}
bO=bM
bP=U
c5:bQ=bP&15
if 16<=uint32(bP){goto c6
}
l8=bO
c7:if bQ!=0{goto c8
}
*_i32(a,uint32(b)+224)=0
u:oE=int32(*_u8(a,uint32(l0)+680))
l9=oE
goto c3
c8:if bQ!=0{goto c9
}
da: *_i32(a,uint32(b)+224)=bQ
goto u
db:if U!=0{goto dc
}
dd: *_i32(a,uint32(b)+224)=U+bN
goto u
c4:l5=l0+584
l6=l5+bN
az=16-bN
if uint32(U)<uint32(az){goto db
}
if az!=0{goto de
}
df:Fn20414(m,b,l5,16,1)
a=m.M
bO=bM+az
bP=U-az
goto c5
de:base.MemoryCopy(m,l6,bM,az)
goto df
c6:l7=bP& -16
Fn20414(m,b,bO,l7,1)
a=m.M
l8=bO+l7
goto c7
dc:base.MemoryCopy(m,l6,bM,U)
goto dd
c9:base.MemoryCopy(m,l0+584,l8,bQ)
goto da
ay:bS=24424272
V=16-ma
bT= *_i32(a,uint32(b)+224)
if bT!=0{goto dg
}
bU=bS
bV=V
dh:bW=bV&15
if 16<=uint32(bV){goto di
}
me=bU
dj:if bW!=0{goto dk
}
*_i32(a,uint32(b)+224)=0
v:goto az
dk:if bW!=0{goto dl
}
dm: *_i32(a,uint32(b)+224)=bW
goto v
dn:if V!=0{goto do
}
dp: *_i32(a,uint32(b)+224)=V+bT
goto v
dg:mb=l0+584
mc=mb+bT
aA=16-bT
if uint32(V)<uint32(aA){goto dn
}
if aA!=0{goto dq
}
dr:Fn20414(m,b,mb,16,1)
a=m.M
bU=bS+aA
bV=V-aA
goto dh
dq:base.MemoryCopy(m,mc,bS,aA)
goto dr
di:md=bV& -16
Fn20414(m,b,bU,md,1)
a=m.M
me=bU+md
goto dj
do:base.MemoryCopy(m,mc,bS,V)
goto dp
dl:base.MemoryCopy(m,l0+584,me,bW)
goto dm
aE:if b0!=0{goto ds
}
dt: *_i32(a,uint32(b)+224)=b0
goto n
du:base.MemoryCopy(m,mg,bR,aB)
*_i32(a,uint32(b)+224)=aB+bX
goto n
aA:mf=l0+584
mg=mf+bX
aC=16-bX
if uint32(aB)<uint32(aC){goto du
}
if aC!=0{goto dv
}
dw:Fn20414(m,b,mf,16,1)
a=m.M
bY=bR+aC
bZ=aB-aC
goto aB
dv:base.MemoryCopy(m,mg,bR,aC)
goto dw
aC:mh=bZ& -16
Fn20414(m,b,bY,mh,1)
a=m.M
mi=bY+mh
goto aD
ds:base.MemoryCopy(m,l0+584,mi,b0)
goto dt
aF:mj=aD
goto aG
dx:dN=l4-16
goto f
aH:if mk!=0{goto dy
}
mn=0
b1=mn
mo=mn
dz:mp=e+b1
oM=int32(*_u8(a,uint32(mp)))
mq=dI+b1
oN=int32(*_u8(a,uint32(mq)))
mr=1
oO=int32(*_u8(a,uint32(mp+mr)))
oP=int32(*_u8(a,uint32(mq+mr)))
ms=mo|(oM^oN)|(oO^oP)
mt=b1+2
if 16!=mt{b1=mt
mo=ms
goto dz
}
if ms==0{goto dx
}
if bL!=0{goto dA
}
dB:X=0
Y=0
goto c
dy:o5= *_i64(a,uint32(aD)+8)
*_i64(a,uint32(bK)+8)=o5
o6= *_i64(a,uint32(aD))
*_i64(a,uint32(bK))=o6
dN=l4
goto f
dA:base.MemoryFill(m,bK-bL,int32(0),bL)
goto dB
aI:dM=0
goto aM
aJ:b3=W
mu=W
dC:mv=e+b3
oQ=int32(*_u8(a,uint32(mv)))
mw=aD+b3
oR=int32(*_u8(a,uint32(mw)))
mx=1
oS=int32(*_u8(a,uint32(mv+mx)))
oT=int32(*_u8(a,uint32(mw+mx)))
dJ=mu|(oQ^oR)|(oS^oT)
dK=b3+2
if b2&-2!=dK{b3=dK
mu=dJ
goto dC
}
if b2&1==0{mz=dJ
goto aL
}
dL=dK
my=dJ
goto aK
aN:mA=W
goto aO
}
func Fn22933(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var v,a7,b,E,V,a8,F,G,a9,ba,bb,ak,bc,bd,W,w int32
var al,am,be,an,bf,e,bg,g,ao,bh,bi,bj,ap,bk,bl,bm int32
var aq,bn,ar,bo,bp,bq,br,as,bs,bt,X,at,bu,au,Y,bv int32
var bw,bx,by,Z,av,aw,x,bz,bA,i,bB,bC,ax,aa,bD,bE int32
var ay,H,I,n,h,c,f,y,bF,bG,o,bH,j,z,J,bI int32
var bJ,bK,bL,bM,bN,az,bO,bP,bQ,ab,bR,p,bS,K,bT,bU int32
var bV,L,bW,N,aA,aB,ac,aC,q,aD,aE,bX,bY,bZ,aF,b0 int32
var aG,ad,b1,aH,ae,b2,A,b3,aI,b4,aJ,b5,aK,b6,b7,aL int32
var b8,r,aM,aN,aO,b9,ca,cb,cc,cd,aP,aQ,O,ce,cf,cg int32
var ch,ci,cj,aR,ck,s,B,cl,cm,cn,co,cp,cq,aS,cr,cs int32
var ct,cu,cv,cw,k,t,cx,P,cy,cz,cA,l,aT,cB,cC,C int32
var aU,aV,aW,cD,aX,cE,cF,cG,cH,cI,cJ,cK,D,u,cL,Q int32
var cM,cN,cO,aY,R,S,cP,cQ,aZ,cR,cS,cT,a0,cU,cV,cW int32
var cX,a1,cY,cZ,af,c0,a2,c1,a3,d,c2,c3,c4,c5,c6,c7 int32
var ag,ah int32
var ai,T,a4,aj,a5,U,c8,a6,c9 int64
_,_=c3,c6
v=0
a7=m.G0
b=a7-16
m.G0=b
E= *_i32(a,uint32(l0)+28)
V= *_i32(a,uint32(E)+4)
a8= *_i32(a,uint32(E))
*_i32(a,uint32(V)+4)=a8
F= *_i32(a,uint32(l0)+32)
if 6<uint32(F){ah=F
goto j
}
if int32(1)<<(uint(F)%32)&97==0{ah=F
goto j
}
G= *_i32(a,uint32(V))
a9= *_i32(a,uint32(l0))
if a9==0{goto k
}
ba=int32(*_u8(a,uint32(V)+20))
if ba!=2{goto k
}
W=1
w=5
l:al= *_i32(a,uint32(l0)+8)
if al!=0{e=al
goto m
}
am= *_i32(a,uint32(l0))
be= *_i32(a,uint32(l0)+4)
an=Fn22927(m,am,am,be)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if an!=0{e=an
goto m
}
H=1
I=v
f:n=H
h=v
c=I
f=v
y=v
c:bF= *_i32(a,uint32(l0)+28)
bG= *_i32(a,uint32(bF)+4)
o= *_i32(a,uint32(bG)+48)
if l1==0{q=n
goto g
}
bH= *_i32(a,uint32(l0)+20)
j=bH
z=n
J=1
n:if uint32(o)<uint32(j){q=z
goto g
}
if z!=0{q=z
goto g
}
bI= *(*int32)(unsafe.Add(a,_consts[61]))
bJ= *_i32(a,uint32(l0)+28)
bK= *_i32(a,uint32(bJ)+4)
bL= *_i32(a,uint32(bK)+36)
bM=base.I32_div_u_s(bI,bL)
if bM+1!=j{goto u
}
N=0
aA=j
v:aB=1
ac=aA+aB
*_i32(a,uint32(l0)+20)=ac
aC=J+aB
if l1<0{j=ac
z=N
J=aC
goto n
}
if J<l1{j=ac
z=N
J=aC
goto n
}
q=N
g:if q==101{goto o
}
if q!=0{d=q
goto b
}
*_i32(a,uint32(l0)+40)=o
aD= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+36)=o-aD+1
if uint32(o)<uint32(aD){goto o
}
aE=0
bX= *_i32(a,uint32(l0)+44)
if bX!=0{d=aE
goto b
}
bY= *_i32(a,uint32(l0)+28)
bZ= *_i32(a,uint32(bY)+4)
aF= *_i32(a,uint32(bZ))
b0= *_i32(a,uint32(aF)+96)
*_i32(a,uint32(l0)+48)=b0
*_i32(a,uint32(l0)+44)=1
*_i32(a,uint32(aF)+96)=l0
d=aE
b:if W==0{goto w
}
x:if d==3082{goto y
}
ag=d
z: *_i32(a,uint32(l0)+32)=ag
ah=ag
j:m.G0=b+16
return ah
k:bb=int32(*_u8(a,uint32(E)+8))
if bb!=0{goto A
}
ak=0
bc=Fn22934(m,E,ak,ak)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
W=v
w=bc
goto l
A:W=1
w=0
goto l
a:return 0
m:bg= *_i32(a,uint32(e)+4)
g= *_i32(a,uint32(bg))
ao= *_i32(a,uint32(l0)+16)
if ao|w==0{goto B
}
if w!=0{H=w
I=g
goto f
}
aq=ao
C:if aq!=0{goto D
}
ar=l0+12
bo=int32(*_u8(a,uint32(e)+9))
if bo==0{goto E
}
F:bq=Fn22934(m,e,2,ar)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
Z=bq
G:if Z!=0{H=Z
I=g
goto f
}
p: *_i32(a,uint32(l0)+8)=e
*_i32(a,uint32(l0)+16)=1
av=e
H:aw= *_i32(a,uint32(av)+4)
x= *_i32(a,uint32(aw)+36)
bz= *_i32(a,uint32(l0)+28)
bA= *_i32(a,uint32(bz)+4)
i= *_i32(a,uint32(bA)+36)
bB= *_i32(a,uint32(aw))
bC=int32(*_u8(a,uint32(bB)+5))
ax=base.B2i32(bC==5)
if ax==0{goto I
}
if x!=i{goto q
}
n=0
h=i
c=g
f=i
y=1
goto c
B:bh= *_i32(a,uint32(l0)+28)
bi= *_i32(a,uint32(bh)+4)
bj= *_i32(a,uint32(bi)+36)
ap=0
bk=Fn22935(m,e,bj,ap,ap)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
if bk==7{H=7
I=g
goto f
}
bm= *_i32(a,uint32(l0)+16)
aq=bm
goto C
D:bn= *_i32(a,uint32(l0)+8)
av=bn
goto H
J:as= *_i32(a,uint32(e)+4)
bs= *_i32(a,uint32(as)+12)
bt= *_i32(a,uint32(bs)+56)
X= *_i32(a,uint32(bt)+40)
at=8
*_i32(a,uint32(ar))=int32(uint32((X^base.I32_rotr(X,int32(16)))&-16711936)>>(uint(at)%32))^base.I32_rotr(X,at)
bu= *_i32(a,uint32(e))
au= *_i32(a,uint32(bu)+504)
Y= *_i32(a,uint32(as))
bv= *_i32(a,uint32(Y)+104)
if au<=bv{goto p
}
bw=int32(*_u8(a,uint32(Y)+6))
if bw==0{goto p
}
bx=Fn22936(m,Y,au)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
Z=bx
goto G
E:bp=int32(*_u8(a,uint32(e)+8))
if 1<uint32(bp){goto J
}
goto F
q:n=8
h=x
c=g
f=i
y=ax
goto c
I:aa=0
bD=int32(*_u8(a,uint32(g)+12))
if bD!=0{goto K
}
bE=int32(*_u8(a,uint32(g)+16))
ay=base.B2i32(bE==0)
L:if ay!=0{goto M
}
if x!=i{goto q
}
n=aa
h=x
c=g
f=i
y=0
goto c
K:ay=aa
goto L
M:n=aa
h=x
c=g
f=i
y=0
goto c
u:bN= *_i32(a,uint32(G)+220)
az=m.T0[bN].(func(*base.Module,int32,int32,int32,int32)int32)(m,G,j,b+8,2)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
if az!=0{L=az
goto h
}
bP= *_i32(a,uint32(b)+8)
bQ= *_i32(a,uint32(bP)+4)
ab=Fn22937(m,l0,j,bQ,0)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
p= *_i32(a,uint32(b)+8)
if p==0{L=ab
goto h
}
bS=int32(*_u8(a,uint32(p)+28))
if bS&32!=0{goto N
}
Fn22906(m,p)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
L=ab
h:bW= *_i32(a,uint32(l0)+20)
N=L
aA=bW
goto v
N:K= *_i32(a,uint32(p)+20)
bT= *_i32(a,uint32(K)+144)
*_i32(a,uint32(K)+144)=p
*_i32(a,uint32(p)+16)=bT
bU= *_i32(a,uint32(K)+128)
*_i32(a,uint32(K)+128)=bU-1
L=ab
goto h
o:if o!=0{A=o
goto r
}
aG= *_i32(a,uint32(l0)+8)
ad= *_i32(a,uint32(aG)+4)
*_i32(a,uint32(ad)+48)=0
b1= *_i32(a,uint32(aG))
*_i32(a,uint32(ad)+4)=b1
aH=1
ae=Fn22938(m,ad)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
if ae==101{A=aH
goto r
}
if ae!=0{d=ae
goto b
}
A=aH
r:b3= *_i32(a,uint32(l0)+8)
aI=1
b4= *_i32(a,uint32(l0)+12)
aJ=Fn22939(m,b3,aI,b4+aI)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
if aJ!=0{d=aJ
goto b
}
aK= *_i32(a,uint32(l0))
if aK!=0{goto O
}
P:if y!=0{goto Q
}
R:if f<h{goto S
}
cX=base.I32_div_s(f,h)
*_i32(a,uint32(c)+28)=cX*A
a1=0
cY=Fn22945(m,c,a1,a1)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
af=cY
T:if af!=0{d=af
goto b
}
c0= *_i32(a,uint32(l0)+8)
a2=Fn22947(m,c0,0)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
if a2!=0{goto U
}
a3=101
V:d=a3
goto b
O:Fn22940(m,aK)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
goto P
Q:b7= *_i32(a,uint32(l0)+8)
aL=Fn22941(m,b7,2)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
if aL!=0{d=aL
goto b
}
goto R
S:ai=base.I64_extend_i32_s(f)
r= *_i32(a,uint32(c)+64)
aM=base.I32_div_s(h,f)
aN=1
aO=base.I32_div_s(A+aM-aN,aM)
b9= *(*int32)(unsafe.Add(a,_consts[61]))
ca= *_i32(a,uint32(l0)+8)
cb= *_i32(a,uint32(ca)+4)
cc= *_i32(a,uint32(cb)+36)
cd=base.I32_div_u_s(b9,cc)
aP=aO-base.B2i32(aO==cd+aN)
aQ= *_i32(a,uint32(c)+28)
if uint32(aP)<=uint32(aQ){goto W
}
X:cB=Fn22945(m,c,0,1)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
C=cB
Y:T=base.I64_extend_i32_s(A)*ai
aU=base.B2i32(C==0)
if C!=0{R=aU
S=C
goto i
}
aV= *(*int32)(unsafe.Add(a,_consts[61]))
a4=base.I64_extend_i32_s(aV+h)
if T<a4{goto Z
}
aj=a4
aa:a5=base.I64_extend_i32_s(aV+f)
if aj<=a5{R=aU
S=C
goto i
}
U=a5
ab:aW=0
*_i32(a,uint32(b)+8)=aW
c8=base.I64_div_s(U,ai)
cD= *_i32(a,uint32(G)+220)
aX=m.T0[cD].(func(*base.Module,int32,int32,int32,int32)int32)(m,G,base.I32_wrap_i64(c8)+1,b+8,aW)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
if aX==0{goto ac
}
D=aX
ad:u= *_i32(a,uint32(b)+8)
if u==0{goto s
}
cL=int32(*_u8(a,uint32(u)+28))
if cL&32!=0{goto ae
}
Fn22906(m,u)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
s:aY=base.B2i32(D==0)
if D!=0{R=aY
S=D
goto i
}
a6=U+ai
if a6<aj{U=a6
goto ab
}
R=aY
S=D
i:if R==0{d=S
goto b
}
cP= *_i32(a,uint32(r))
cQ= *_i32(a,uint32(cP)+24)
aZ=m.T0[cQ].(func(*base.Module,int32,int32)int32)(m,r,b+8)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
if aZ!=0{d=aZ
goto b
}
c9= *_i64(a,uint32(b)+8)
if T<c9{goto af
}
ag:cV=Fn22946(m,c,0)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
af=cV
goto T
W:O=aP
ah:ce= *(*int32)(unsafe.Add(a,_consts[61]))
cf= *_i32(a,uint32(l0)+8)
cg= *_i32(a,uint32(cf)+4)
ch= *_i32(a,uint32(cg)+36)
ci=base.I32_div_u_s(ce,ch)
if O==ci+1{l=0
goto d
}
cj= *_i32(a,uint32(c)+220)
aR=m.T0[cj].(func(*base.Module,int32,int32,int32,int32)int32)(m,c,O,b+8,0)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
if aR!=0{l=aR
goto d
}
s= *_i32(a,uint32(b)+8)
B= *_i32(a,uint32(s)+20)
cl=int32(*_u8(a,uint32(s)+28))
if cl&4==0{goto t
}
cm= *_i32(a,uint32(B)+28)
cn= *_i32(a,uint32(s)+24)
if uint32(cm)<uint32(cn){goto t
}
co= *_i32(a,uint32(B)+104)
if co==0{goto ai
}
cp=Fn22942(m,s)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
k=cp
e:t= *_i32(a,uint32(b)+8)
if t==0{l=k
goto d
}
cx=int32(*_u8(a,uint32(t)+28))
if cx&32!=0{goto aj
}
Fn22906(m,t)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
l=k
d:if l==0{goto ak
}
al:if l!=0{C=l
goto Y
}
goto X
t:aS= *_i32(a,uint32(B)+44)
if aS!=0{k=aS
goto e
}
cr= *_i32(a,uint32(B)+156)
cs= *_i32(a,uint32(B)+168)
if uint32(cs)<uint32(cr){goto am
}
cv=Fn22944(m,s)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
k=cv
goto e
ai:k=0
goto e
am:ct=Fn22943(m,s)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
k=ct
goto e
aj:P= *_i32(a,uint32(t)+20)
cy= *_i32(a,uint32(P)+144)
*_i32(a,uint32(P)+144)=t
*_i32(a,uint32(t)+16)=cy
cz= *_i32(a,uint32(P)+128)
*_i32(a,uint32(P)+128)=cz-1
l=k
goto d
ak:aT=O+1
if uint32(aT)<=uint32(aQ){O=aT
goto ah
}
goto al
Z:aj=T
goto aa
ac:cF= *_i32(a,uint32(b)+8)
cG= *_i32(a,uint32(cF)+4)
cH= *_i32(a,uint32(r))
cI= *_i32(a,uint32(cH)+12)
cJ=m.T0[cI].(func(*base.Module,int32,int32,int32,int64)int32)(m,r,cG,f,U)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
D=cJ
goto ad
ae:Q= *_i32(a,uint32(u)+20)
cM= *_i32(a,uint32(Q)+144)
*_i32(a,uint32(Q)+144)=u
*_i32(a,uint32(u)+16)=cM
cN= *_i32(a,uint32(Q)+128)
*_i32(a,uint32(Q)+128)=cN-1
goto s
af:cS= *_i32(a,uint32(r))
cT= *_i32(a,uint32(cS)+16)
a0=m.T0[cT].(func(*base.Module,int32,int64)int32)(m,r,T)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
if a0!=0{d=a0
goto b
}
goto ag
U:a3=a2
goto V
w:c2= *_i32(a,uint32(l0)+28)
c3=Fn22948(m,c2,0)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
c5= *_i32(a,uint32(l0)+28)
c6=Fn22947(m,c5,0)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
goto x
y:ag=7
goto z
}
func Fn23191(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aP,cb,f,aQ,n,aR,aS,o,aT,X,cc,cd,ce,aU,cf,cg int32
var Y,ch,aV,aW,ci,cj,aX,ck,b,cl,cm,cn,aY,Z,z,aZ int32
var co,A,cp,cq,cr,a0,cs,ct,u,aa,J,ab,B,a1,a2,cu int32
var cv,a3,cw,cx,a4,a5,cy,cz,C,a6,a7,v,cA,cB,a8,a9 int32
var cC,cD,ba,cE,bb,bc,ac,bd,be,D,ad,h,cF,cG,cH,cI int32
var cJ,cK,cL,cM,bf,bg,bh,K,cN,cO,c,ae,af,ag,L,bi int32
var bj,ah,ai,aj,bk,p,ak,bl,al,bm,am,cP,an,ao,i,ap int32
var cQ,bn,bo,bp,bq,br,bs,cR,q,aq,bt,ar,bu,as,cS,at int32
var au,j,av,cT,bv,bw,bx,by,cU,cV,bz,bA,N,aw,ax,r int32
var ay,bB,az,bC,aA,cW,aB,aC,k,aD,cX,bD,bE,bF,bG,cY int32
var E,bH,aE,bI,cZ,aF,c0,c1,c2,w,c3,bJ,bK,c4,aG,bL int32
var bM,bN,x,bO,O,bP,bQ,P,c5,bR,aH,aI,bS,aJ,c6,s int32
var aK,Q,aL,F,g,d,c7,c8,bT,c9,da,y,db,dc,dd,bU int32
var G,de,df,bV,dg,dh,aM,bW,bX,aN,bY,H,aO,l,di,dj int32
var dk,dl,dm,dn,do,dp,bZ,b0,b1,b2,dq,R,dr,ds,b3,b4 int32
var dt,b5,du,S,I,T,dv,e int32
var dw,dx,dy,dz,dA,b6,dB,dC,dD,U,dE,b7,b8,dF,b9,t int64
var dG,dH,dI,ca,dJ,dK,dL,dM,V,dN,dO,W int64
aP=0
cb=m.G0
f=cb-32
m.G0=f
aQ= *_i32(a,uint32(l0)+44)
if aQ!=0{e=aQ
goto a
}
n=0
aR= *_i32(a,uint32(l0)+104)
if aR<=l2{e=n
goto a
}
aS=base.B2i32(l1!=1)
o=l2+aS
if o<aR{goto o
}
p: *_i32(a,uint32(l0)+104)=o
if aS==0{goto q
}
b= *_i32(a,uint32(l0)+232)
if b==0{goto r
}
s:if o==0{goto i
}
cn= *_i32(a,uint32(l0)+100)
aY=48
Z=cn+o*aY
z=Z-aY
if z==0{goto i
}
aZ=Z-28
co= *_i32(a,uint32(aZ))
A=Fn23114(m,co)
a=m.M
cp=m.ExcPending
if cp!=0{goto b
}
if A!=0{goto t
}
e=7
a:m.G0=f+32
return e
o:aT=o
X=o*48+16
u:cc= *_i32(a,uint32(l0)+100)
cd= *_i32(a,uint32(cc+X))
Fn22962(m,cd)
a=m.M
ce=m.ExcPending
if ce!=0{goto b
}
aU=aT+1
cf= *_i32(a,uint32(l0)+104)
if aU<cf{aT=aU
X=X+48
goto u
}
goto p
b:return 0
q:cg= *_i32(a,uint32(l0)+100)
Y=cg+o*48
ch= *_i32(a,uint32(Y)+28)
if ch==0{e=n
goto a
}
aV= *_i32(a,uint32(l0)+72)
aW= *_i32(a,uint32(aV))
if aW==0{e=n
goto a
}
if aW==24563448{goto v
}
aX=n
w:ck= *_i32(a,uint32(Y)+24)
*_i32(a,uint32(l0)+56)=ck
e=aX
goto a
v:dw=int64(*_u32(a,uint32(Y)+24))
dx= *_i64(a,uint32(l0)+168)
ci=Fn23186(m,aV,dw*(dx+4))
a=m.M
cj=m.ExcPending
if cj!=0{goto b
}
aX=ci
goto w
r:cl= *_i32(a,uint32(l0)+68)
cm= *_i32(a,uint32(cl))
if cm==0{e=n
goto a
}
goto s
e:Fn22962(m,T)
a=m.M
dv=m.ExcPending
if dv!=0{goto b
}
if I!=0{e=I
goto a
}
*_i64(a,uint32(S))=W
e=0
goto a
j:dN=int64(*_u32(a,uint32(g)+24))
dO= *_i64(a,uint32(l0)+168)
*_i64(a,uint32(f)+8)=dN*(dO+4)
d= *_i32(a,uint32(l0)+232)
if d!=0{goto x
}
if aL!=0{S=Q
I=aL
T=F
W=V
goto e
}
f:ds= *_i32(a,uint32(g)+24)
b3=ds-1
y:b4=b3+1
dt= *_i32(a,uint32(l0)+56)
if uint32(dt)<=uint32(b4){goto z
}
b5=Fn23179(m,l0,f+8,F,0,1)
a=m.M
du=m.ExcPending
if du!=0{goto b
}
if b5==0{b3=b4
goto y
}
S=Q
I=b5
T=F
W=V
goto e
g:dG= *_i64(a,uint32(x))
if t<=dG{goto A
}
bQ=0
*_i32(a,uint32(f)+20)=bQ
P=Fn23178(m,l0,bQ,t,f+20,f+8)
a=m.M
c5=m.ExcPending
if c5!=0{goto b
}
bR= *_i32(a,uint32(f)+20)
if bR==0{goto B
}
aH=bR
C:if P!=0{s=P
goto c
}
if aH==0{s=P
goto c
}
aI=1
D:dM= *_i64(a,uint32(x))
if t<=dM{goto E
}
bS=1
aJ=Fn23179(m,l0,x,O,bS,bS)
a=m.M
c6=m.ExcPending
if c6!=0{goto b
}
if aJ!=0{s=aJ
goto c
}
if uint32(aI)<uint32(aH){aI=aI+1
goto D
}
s=aJ
c:if s==0{goto g
}
aK=s
F:if bO!=0{S=x
I=aK
T=O
W=t
goto e
}
Q=x
aL=aK
F=O
g=bP
V=t
goto j
k: *_i64(a,uint32(aG))=0
x=aG
bO=bL
O=bM
bP=bN
t=b9
goto g
t:c1= *_i32(a,uint32(aZ))
*_i32(a,uint32(l0)+28)=c1
c2=int32(*_u8(a,uint32(l0)+12))
*_u8(a,uint32(l0)+19)=uint8(c2)
w=l0+80
U= *_i64(a,uint32(l0)+80)
c3= *_i32(a,uint32(l0)+232)
if c3!=0{aG=w
bL=aP
bM=A
bN=z
b9=U
goto k
}
dE= *_i64(a,uint32(z))
*_i64(a,uint32(w))=dE
b7= *_i64(a,uint32(Z-40))
if b7==0{goto G
}
b8=b7
l:dF= *_i64(a,uint32(w))
if b8<=dF{goto H
}
bJ=1
bK=Fn23179(m,l0,w,A,bJ,bJ)
a=m.M
c4=m.ExcPending
if c4!=0{goto b
}
if bK==0{goto l
}
Q=w
aL=bK
F=A
g=z
V=U
goto j
i:cq= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l0)+28)=cq
cr=int32(*_u8(a,uint32(l0)+12))
*_u8(a,uint32(l0)+19)=uint8(cr)
if b==0{goto I
}
cs=int32(*_u8(a,uint32(b)+44))
if cs==0{goto J
}
ct= *_i32(a,uint32(b)+32)
u= *_i32(a,uint32(ct))
dz= *_i64(a,uint32(u))
*_i64(a,uint32(b)+52)=dz
dA= *_i64(a,uint32(u)+8)
*_i64(a,uint32(b)+60)=dA
aa= *_i32(a,uint32(b)+68)
b6= *_i64(a,uint32(u)+16)
*_i64(a,uint32(b)+68)=b6
dB= *_i64(a,uint32(u)+24)
*_i64(a,uint32(b)+76)=dB
dC= *_i64(a,uint32(u)+32)
*_i64(a,uint32(b)+84)=dC
dD= *_i64(a,uint32(u)+40)
*_i64(a,uint32(b)+92)=dD
J=base.I32_wrap_i64(b6)
if uint32(J+1)<=uint32(aa){goto K
}
C=J
a6=n
L:if C==aa{goto d
}
if C==0{goto d
}
a7=C+33
v=int32(uint32(a7)>>12)
cA= *_i32(a,uint32(b)+24)
if cA<=v{goto m
}
cB= *_i32(a,uint32(b)+32)
a8= *_i32(a,uint32(cB+v<<2))
if a8==0{goto m
}
if v!=0{goto M
}
a9=136
N:bc=C
ac=a8
bd=a9
O:if v!=0{goto P
}
be=0
Q:D=bc-be
ad=0
R:h=ad+ac
cF=int32(*_u16(a,uint32(h)+uint32(_consts[62])))
if D<cF{goto S
}
T:cH=int32(*_u16(a,uint32(h)+uint32(_consts[63])))
if D<cH{goto U
}
V:cJ=int32(*_u16(a,uint32(h)+uint32(_consts[64])))
if D<cJ{goto W
}
X:cL=int32(*_u16(a,uint32(h)+uint32(_consts[65])))
if D<cL{goto Y
}
Z:bf=ad+8
if bf!=16384{ad=bf
goto R
}
bg=D<<2+bd
bh=16384-bg
if bh==0{goto d
}
base.MemoryFill(m,bg+ac,int32(0),bh)
d: *_i32(a,uint32(b)+104)=0
K=a6
aa:cN= *_i32(a,uint32(l0)+228)
cO=m.G0
c=cO-176
m.G0=c
ae= *_i32(a,uint32(cN))
if ae!=0{goto ab
}
bz=0
base.MemoryFill(m,c,bz,int32(128))
bA=bz
ac:N=bA
aw=1
ad:ax= *_i32(a,uint32(c+aw<<2))
if ax==0{E=N
goto n
}
if N==0{goto ae
}
ay=N
az=c+128
aA=ax
r=ay
bB=az
bC=aA
af:cW= *_i32(a,uint32(r)+24)
aC=bB
aD=bC
aB=aC
k=aD
ag:cX= *_i32(a,uint32(k)+24)
if uint32(cW)<uint32(cX){goto ah
}
*_i32(a,uint32(aB)+16)=k
bE= *_i32(a,uint32(k)+16)
if bE!=0{aC=k
aD=bE
aB=aC
k=aD
goto ag
}
bF=r
bG=k
ai: *_i32(a,uint32(bG)+16)=bF
cY= *_i32(a,uint32(c)+144)
E=cY
n:bH=aw+1
if bH!=32{N=E
aw=bH
goto ad
}
m.G0=c+176
if K!=0{e=K
goto a
}
if E==0{e=K
goto a
}
aE=E
aj:bI= *_i32(a,uint32(aE)+16)
cZ= *_i32(a,uint32(aE)+24)
aF=Fn23192(m,l0,cZ)
a=m.M
c0=m.ExcPending
if c0!=0{goto b
}
if bI==0{e=aF
goto a
}
if aF==0{aE=bI
goto aj
}
e=aF
goto a
I:dy= *_i64(a,uint32(l0)+80)
a0=0
aG=l0+80
bL=1
bM=a0
bN=a0
b9=dy
goto k
J:K=n
goto aa
K:ab=J<<2+136
B=J+34
ak:a1= *_i32(a,uint32(b)+32)
a2=int32(uint32(B)>>12)
if a2==0{goto al
}
a3=2
cw= *_i32(a,uint32(a1+a2<<(uint(a3)%32)))
cx= *_i32(a,uint32(cw+B&4095<<(uint(a3)%32)))
a4=cx
am:a5=Fn23192(m,l0,a4)
a=m.M
cy=m.ExcPending
if cy!=0{goto b
}
if a5==0{goto an
}
ao:cz= *_i32(a,uint32(b)+68)
C=cz
a6=a5
goto L
al:cu= *_i32(a,uint32(a1))
cv= *_i32(a,uint32(cu+ab))
a4=cv
goto am
an:if uint32(B-32)<=uint32(aa){ab=ab+4
B=B+1
goto ak
}
goto ao
m:cC=Fn23190(m,b,v,f+24)
a=m.M
cD=m.ExcPending
if cD!=0{goto b
}
ba= *_i32(a,uint32(f)+24)
if ba==0{goto d
}
if cC!=0{goto d
}
cE= *_i32(a,uint32(b)+68)
if v!=0{goto ap
}
bb=136
aq:bc=cE
ac=ba
bd=bb
goto O
M:a9=0
goto N
ap:bb=0
goto aq
P:be=a7&-4096-34
goto Q
S:cG=0
*_u16(a,uint32(h)+uint32(_consts[62]))=uint16(cG)
goto T
U:cI=0
*_u16(a,uint32(h)+uint32(_consts[63]))=uint16(cI)
goto V
W:cK=0
*_u16(a,uint32(h)+uint32(_consts[64]))=uint16(cK)
goto X
Y:cM=0
*_u16(a,uint32(h)+uint32(_consts[65]))=uint16(cM)
goto Z
ab:af=ae
ar:ag= *_i32(a,uint32(af)+40)
*_i32(a,uint32(af)+16)=ag
if ag!=0{af=ag
goto ar
}
base.MemoryFill(m,c,int32(0),int32(128))
L=ae
as:bi= *_i32(a,uint32(L)+16)
bj=0
*_i32(a,uint32(L)+16)=bj
ah=L
ai=bj
at:aj=c+ai<<2
bk= *_i32(a,uint32(aj))
if bk==0{goto au
}
ak=bk
al=c+128
am=ah
p=ak
bl=al
bm=am
av:cP= *_i32(a,uint32(p)+24)
ao=bl
ap=bm
an=ao
i=ap
aw:cQ= *_i32(a,uint32(i)+24)
if uint32(cP)<uint32(cQ){goto ax
}
*_i32(a,uint32(an)+16)=i
bo= *_i32(a,uint32(i)+16)
if bo!=0{ao=i
ap=bo
an=ao
i=ap
goto aw
}
bp=p
bq=i
ay: *_i32(a,uint32(bq)+16)=bp
br= *_i32(a,uint32(c)+144)
*_i32(a,uint32(aj))=0
bs=ai+1
if bs!=31{ah=br
ai=bs
goto at
}
cR= *_i32(a,uint32(c)+124)
aq=cR
ar=c+128
as=br
q=aq
bt=ar
bu=as
az:cS= *_i32(a,uint32(q)+24)
au=bt
av=bu
at=au
j=av
aA:cT= *_i32(a,uint32(j)+24)
if uint32(cS)<uint32(cT){goto aB
}
*_i32(a,uint32(at)+16)=j
bw= *_i32(a,uint32(j)+16)
if bw!=0{au=j
av=bw
at=au
j=av
goto aA
}
bx=q
by=j
aC: *_i32(a,uint32(by)+16)=bx
cU= *_i32(a,uint32(c)+144)
*_i32(a,uint32(c)+124)=cU
aD:if bi!=0{L=bi
goto as
}
cV= *_i32(a,uint32(c))
bA=cV
goto ac
au: *_i32(a,uint32(aj))=ah
goto aD
ax: *_i32(a,uint32(an)+16)=p
bn= *_i32(a,uint32(p)+16)
if bn!=0{ak=bn
al=p
am=i
p=ak
bl=al
bm=am
goto av
}
bp=i
bq=p
goto ay
aB: *_i32(a,uint32(at)+16)=q
bv= *_i32(a,uint32(q)+16)
if bv!=0{aq=bv
ar=q
as=j
q=aq
bt=ar
bu=as
goto az
}
bx=j
by=q
goto aC
ae:E=ax
goto n
ah: *_i32(a,uint32(aB)+16)=r
bD= *_i32(a,uint32(r)+16)
if bD!=0{ay=bD
az=r
aA=k
r=ay
bB=az
bC=aA
goto af
}
bF=k
bG=r
goto ai
G:b8=U
goto l
H:x=w
bO=aP
O=A
bP=z
t=U
goto g
A:aK=0
goto F
B:dH= *_i64(a,uint32(l0)+88)
dI=int64(*_u32(a,uint32(l0)+156))
ca=dH+dI
dJ= *_i64(a,uint32(l0)+80)
if ca!=dJ{s=P
goto c
}
dK= *_i64(a,uint32(l0)+168)
dL=base.I64_div_s(t-ca,dK+8)
aH=base.I32_wrap_i64(dL)
goto C
E:s=0
goto c
x:c7= *_i32(a,uint32(g)+44)
c8= *_i32(a,uint32(d)+112)
if c7!=c8{goto aE
}
da= *_i32(a,uint32(g)+32)
y=da
aF:db= *_i32(a,uint32(d)+68)
if uint32(db)<=uint32(y){goto f
}
*_i32(a,uint32(d)+68)=y
dc= *_i32(a,uint32(g)+36)
*_i32(a,uint32(d)+76)=dc
dd= *_i32(a,uint32(g)+40)
*_i32(a,uint32(d)+80)=dd
if y==0{goto aG
}
bU=y+33
G=int32(uint32(bU)>>12)
de= *_i32(a,uint32(d)+24)
if G<de{goto aH
}
aI:dg=Fn23190(m,d,G,f+24)
a=m.M
dh=m.ExcPending
if dh!=0{goto b
}
aM= *_i32(a,uint32(d)+68)
bW= *_i32(a,uint32(f)+24)
if bW==0{R=aM
goto h
}
if dg!=0{R=aM
goto h
}
bX=aM
aN=bW
aJ:if G!=0{goto aK
}
bY=0
aL:H=bX-bY
aO=0
aM:l=aO+aN
di=int32(*_u16(a,uint32(l)+uint32(_consts[62])))
if H<di{goto aN
}
aO:dk=int32(*_u16(a,uint32(l)+uint32(_consts[63])))
if H<dk{goto aP
}
aQ:dm=int32(*_u16(a,uint32(l)+uint32(_consts[64])))
if H<dm{goto aR
}
aS:do=int32(*_u16(a,uint32(l)+uint32(_consts[65])))
if H<do{goto aT
}
aU:bZ=aO+8
if bZ!=16384{aO=bZ
goto aM
}
if G!=0{goto aV
}
b0=136
aW:b1=H<<2+b0
b2=16384-b1
if b2!=0{goto aX
}
aY:dq= *_i32(a,uint32(d)+68)
R=dq
h:dr= *_i32(a,uint32(d)+104)
if uint32(dr)<=uint32(R){goto f
}
*_i32(a,uint32(d)+104)=0
goto f
aE:bT=0
*_i32(a,uint32(g)+32)=bT
c9= *_i32(a,uint32(d)+112)
*_i32(a,uint32(g)+44)=c9
y=bT
goto aF
aG:R=0
goto h
aH:df= *_i32(a,uint32(d)+32)
bV= *_i32(a,uint32(df+G<<2))
if bV!=0{bX=y
aN=bV
goto aJ
}
goto aI
aK:bY=bU&-4096-34
goto aL
aN:dj=0
*_u16(a,uint32(l)+uint32(_consts[62]))=uint16(dj)
goto aO
aP:dl=0
*_u16(a,uint32(l)+uint32(_consts[63]))=uint16(dl)
goto aQ
aR:dn=0
*_u16(a,uint32(l)+uint32(_consts[64]))=uint16(dn)
goto aS
aT:dp=0
*_u16(a,uint32(l)+uint32(_consts[65]))=uint16(dp)
goto aU
aV:b0=0
goto aW
aX:base.MemoryFill(m,b1+aN,int32(0),b2)
goto aY
z:S=Q
I=0
T=F
W=V
goto e
}
func Fn23772(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var t,aL,b,aM,h,u,j,al,aN,aO,aP,aQ,aR,aS,aT,am int32
var aU,F,aV,o,g,G,H,v,an,aW,aX,aY,aZ,ao,i,ap int32
var w,a0,aq,a1,I,a2,p,d,a3,ar,a4,a5,J,a6,a7,a8 int32
var a9,K,ba,bb,bc,bd,L,q,be,bf,N,O,bg,P,bh,Q int32
var R,bi,S,bj,bk,x,as,bl,at,T,bm,bn,bo,bp,U,bq int32
var br,bs,bt,V,k,bu,W,bv,X,bw,Y,Z,bx,by,bz,bA int32
var l,au,bB,f,bC,av,bD,bE,aw,bF,bG,bH,bI,y,bJ,bK int32
var e,ax,z,aa,ay,bL,bM,bN,az,A,ab,aA,bO,bP,B,bQ int32
var aB,s,ac,aC,bR,c,bS,C,bT,aD,ad,aE,ae,bU,bV,bW int32
var bX,bY,bZ,b0,b1,b2,b3,b4,b5,b6,b7,b8,b9,aF,ca,af int32
var cb,cc,ag,ah,cd,aG,ce,cf,cg,D,aH,aI,ai,aj,ch,ci int32
var cj,aJ,ck,cl,cm,cn,co,cp,aK int32
var n,r,E,ak int64
_,_,_,_=ce,ch,ck,cn
t=0
aL=m.G0
b=aL-176
m.G0=b
aM=int32(*_u8(a,uint32(l0)+27))
if aM&8==t{goto f
}
h= *_i32(a,uint32(l0)+188)
if l1!=h+8{goto f
}
u= *_i32(a,uint32(l0))
j= *_i32(a,uint32(l0)+8)
al=0
base.MemoryFill(m,b+108,al,int32(68))
n=0
*_i64(a,uint32(b)+96)=n
*_i64(a,uint32(b)+88)=n
*_i64(a,uint32(b)+80)=n
*_i64(a,uint32(b)+72)=n
*_i64(a,uint32(b)+64)=n
*_i64(a,uint32(b)+56)=n
*_i64(a,uint32(b)+48)=n
aN= *_i32(a,uint32(h)+4)
aO=Fn23514(m,u,aN,al)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
*_i32(a,uint32(b)+128)=aO
*_i32(a,uint32(b)+48)=1
*_i32(a,uint32(b)+72)= -1
*_i32(a,uint32(b)+64)=l2
aQ= *_i32(a,uint32(l2))
*_i32(a,uint32(b)+56)=aQ
*_i32(a,uint32(b)+132)=b+48
Fn23517(m,l0,b+108,0)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS= *_i32(a,uint32(l0)+40)
if aS==0{goto v
}
w:am= *_i32(a,uint32(b)+128)
if am!=0{goto x
}
y:F= *_i32(a,uint32(h)+4)
aV= *_i32(a,uint32(F))
if 0<aV{goto z
}
f=t
A:bC= *_i32(a,uint32(l0)+40)
if bC!=0{goto d
}
av=0
*_i32(a,uint32(b)+40)=av
E=0
*_i64(a,uint32(b)+32)=E
*_i64(a,uint32(b)+24)=E
*_i64(a,uint32(b)+16)=E
*_i64(a,uint32(b)+8)=E
bD= *_i32(a,uint32(h)+92)
if bD==av{goto B
}
C: *_i32(a,uint32(l0)+124)=l2
bF=int32(*_u8(a,uint32(l1)+8))
*_u8(a,uint32(l0)+25)=uint8(bF)
*_i32(a,uint32(b)+32)=1024
*_i32(a,uint32(b)+16)=l3
*_i32(a,uint32(b)+8)=l0
bG=Fn23489(m,b+8,f)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if bG!=0{goto d
}
bI=int32(*_u8(a,uint32(u)+87))
if bI!=0{goto d
}
y= *_i32(a,uint32(f))
bJ= *_i32(a,uint32(l0)+48)
bK=m.G0
e=bK-32
m.G0=e
ak=0
*_i64(a,uint32(e)+8)=ak
*_i64(a,uint32(e))=ak
*_i64(a,uint32(e)+16)=ak
*_i32(a,uint32(e)+24)=l2
*_i32(a,uint32(e)+8)=15678
*_i32(a,uint32(e)+4)=15648
if f==0{goto b
}
ax= *_i32(a,uint32(f))
if ax<=0{goto b
}
z=ax
aa=f+8
D:ay= *_i32(a,uint32(aa))
if ay!=0{goto E
}
if z<2{goto g
}
F:z=z-1
aa=aa+16
goto D
f:m.G0=b+176
return
a:return
v:Fn23519(m,l0,b+108)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
goto w
x:Fn23061(m,u,am)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto y
z:o= *_i32(a,uint32(l0))
g=t
G=t
G:H=F+8+G<<4
v= *_i32(a,uint32(H))
if v==0{l=g
goto c
}
an=int32(*_u8(a,uint32(v)))
if an!=180{goto H
}
I:aZ=int32(*_i16(a,uint32(l2)+34))
if aZ<=0{l=g
goto c
}
ao=0
i=g
ap=ao
w=ao
J:a0= *_i32(a,uint32(l2)+4)
aq=a0+w
a1=int32(*_u8(a,uint32(aq+10)))
if a1&2!=0{x=i
goto i
}
I= *_i32(a,uint32(aq))
if I!=0{goto K
}
p=0
L:d=Fn22872(m,o,base.I64_extend_i32_u(p+53))
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if d!=0{goto M
}
N:if i==0{goto O
}
K= *_i32(a,uint32(i))
ba= *_i32(a,uint32(i)+4)
if ba<=K{goto P
}
*_i32(a,uint32(i))=K+1
L=i+K<<4
*_i32(a,uint32(L+20))=0
*_i64(a,uint32(L+12))=0
*_i32(a,uint32(L+8))=d
q=i
j:be=int32(*_u8(a,uint32(o)+87))
if be!=0{x=q
goto i
}
bf= *_i32(a,uint32(q))
N=q+bf<<4-8
O=0
bg= *_i32(a,uint32(l2)+4)
P= *_i32(a,uint32(bg+w))
if P==O{S=O
goto k
}
bh=Fn37997(m,P)
a=m.M
Q=bh+1
R=Fn22872(m,o,base.I64_extend_i32_u(Q))
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if R==0{S=O
goto k
}
if Q!=0{goto Q
}
R:S=R
k: *_i32(a,uint32(N)+4)=S
bj=int32(*_u16(a,uint32(N)+9))
bk=bj&65532
*_u16(a,uint32(N)+9)=uint16(bk)
x=q
i:as=ap+1
bl=int32(*_i16(a,uint32(l2)+34))
if as<bl{i=x
ap=as
w=w+12
goto J
}
l=x
c:au=G+1
bB= *_i32(a,uint32(F))
if au<bB{g=l
G=au
goto G
}
f=l
goto A
l:at=0
T=Fn23499(m,o,v,at,at)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if g==0{goto S
}
U= *_i32(a,uint32(g))
bq= *_i32(a,uint32(g)+4)
if bq<=U{goto T
}
*_i32(a,uint32(g))=U+1
V=g+U<<4
*_i32(a,uint32(V+20))=0
*_i64(a,uint32(V+12))=0
*_i32(a,uint32(V+8))=T
k=g
m:bu=int32(*_u8(a,uint32(o)+87))
if bu!=0{l=k
goto c
}
W= *_i32(a,uint32(H)+4)
if W==0{l=k
goto c
}
bv= *_i32(a,uint32(k))
X=k+bv<<4-8
bw=Fn37997(m,W)
a=m.M
Y=bw+1
Z=Fn22872(m,o,base.I64_extend_i32_u(Y))
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
if Z==0{goto n
}
if Y==0{goto n
}
base.MemoryCopy(m,Z,W,Y)
n: *_i32(a,uint32(X)+4)=Z
by=int32(*_u16(a,uint32(X)+9))
bz=int32(*_u16(a,uint32(H)+9))
bA=by&65532|bz&3
*_u16(a,uint32(X)+9)=uint16(bA)
l=k
goto c
H:if an!=142{goto l
}
aW= *_i32(a,uint32(v)+16)
aX=int32(*_u8(a,uint32(aW)))
if aX!=180{goto l
}
Fn22913(m,l0,8599091,0)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
goto I
K:a2=Fn37997(m,I)
a=m.M
p=a2&1073741823
goto L
M:r=0
*_i64(a,uint32(d)+32)=r
*_i64(a,uint32(d))=r
*_i64(a,uint32(d)+8)=r
ar=0
*_i32(a,uint32(d)+48)=ar
*_i64(a,uint32(d)+40)=r
*_i64(a,uint32(d)+24)=r
*_i64(a,uint32(d)+16)=r
a4=65535
*_u16(a,uint32(d)+34)=uint16(a4)
a5=60
*_u8(a,uint32(d))=uint8(a5)
J=d+52
*_i32(a,uint32(d)+8)=J
if p==ar{goto o
}
if p==0{goto o
}
base.MemoryCopy(m,J,I,p)
o: *_i32(a,uint32(d)+24)=1
a6=0
*_u8(a,uint32(p+J))=uint8(a6)
goto N
O:a7= *_i32(a,uint32(l0))
a8=Fn23443(m,a7,d)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
q=a8
goto j
P:bb= *_i32(a,uint32(l0))
bc=Fn23509(m,bb,i,d)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
q=bc
goto j
Q:base.MemoryCopy(m,R,P,Q)
goto R
S:bn= *_i32(a,uint32(l0))
bo=Fn23443(m,bn,T)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
k=bo
goto m
T:br= *_i32(a,uint32(l0))
bs=Fn23509(m,br,g,T)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
k=bs
goto m
d:if f!=0{goto U
}
p:aK=0
*_i32(a,uint32(l0)+124)=aK
*_u8(a,uint32(l0)+25)=uint8(aK)
goto f
B:bE= *_i32(a,uint32(f))
*_i32(a,uint32(h)+92)=bE
aw= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(h)+88)=aw
*_i32(a,uint32(l0)+44)=aw+1
goto C
b:m.G0=e+32
B=bJ+1
*_i32(a,uint32(h)+96)=B
bQ= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(l0)+48)=y+bQ+2
if y<=0{goto V
}
aB=y
s=B
ac=f+8
W:aC= *_i32(a,uint32(ac))
Fn23600(m,l0,aC,s)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
c=aC
e:bS=int32(*_u8(a,uint32(c)))
C=bS
X:switch C-139{case 0:goto Y
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,30,32,34,35,36,37:goto h
case 29:goto Z
case 31:goto aa
case 33:goto ab
case 38:goto q
case 39:goto ac
default:}
if C==36{goto ad
}
h:b8=int32(*_u16(a,uint32(c)+5))
if b8&1056!=0{goto ae
}
if C==176{goto af
}
ag:ca=int32(*_u8(a,uint32(c)+1))
af=ca
r:ag=base.I32_extend8_s(af)
s:if ag!=69{goto t
}
ah= *_i32(a,uint32(j)+108)
cd= *_i32(a,uint32(j)+112)
if cd<=ah{goto ah
}
*_i32(a,uint32(j)+108)=ah+1
cg= *_i32(a,uint32(j)+104)
D=cg+ah*20
*_i32(a,uint32(D)+16)=0
*_i64(a,uint32(D)+8)=0
*_i32(a,uint32(D)+4)=s
*_i32(a,uint32(D))=89
t:aH=1
aI=aB-aH
if aI!=0{aB=aI
s=s+aH
ac=ac+16
goto W
}
ai=y
ai:aj=ai+B
ch=Fn23356(m,j,99,B,ai,aj)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
cj= *_i32(a,uint32(h)+88)
aJ=aj+1
ck=Fn23355(m,j,129,cj,aJ)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
cm= *_i32(a,uint32(h)+88)
cn=Fn23356(m,j,130,cm,aj,aJ)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
goto d
aj:bN=int32(*_u16(a,uint32(e)+20))
if bN==0{goto b
}
*_i32(a,uint32(e)+8)=15626
*_i32(a,uint32(e)+4)=15679
az= *_i32(a,uint32(f))
if az<=0{goto b
}
A=az
ab=f+8
ak:aA= *_i32(a,uint32(ab))
if aA!=0{goto al
}
if A<2{goto b
}
am:A=A-1
ab=ab+16
goto ak
g:goto aj
E:bL=Fn23462(m,e,ay)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
if bL!=0{goto g
}
if 1<z{goto F
}
goto g
al:bO=Fn23462(m,e,aA)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
if bO!=0{goto b
}
if 1<A{goto am
}
goto b
V:ai=0
goto ai
ad:cb= *_i32(a,uint32(c)+8)
cc=Fn23415(m,cb,0)
a=m.M
ag=base.I32_extend8_s(cc)
goto s
q:b6= *_i32(a,uint32(c)+20)
b7= *_i32(a,uint32(b6+8))
c=b7
goto e
ab:b5=int32(*_u8(a,uint32(c)+1))
if b5!=88{goto h
}
goto q
ac:b0= *_i32(a,uint32(c)+12)
b1= *_i32(a,uint32(b0)+20)
b2= *_i32(a,uint32(b1)+20)
b3=int32(*_i16(a,uint32(c)+32))
b4= *_i32(a,uint32(b2+b3<<4+8))
c=b4
goto e
Y:bX= *_i32(a,uint32(c)+20)
bY= *_i32(a,uint32(bX)+20)
bZ= *_i32(a,uint32(bY+8))
c=bZ
goto e
u:aE=68
ae=int32(*_i16(a,uint32(c)+32))
if ae<0{af=aE
goto r
}
bU=int32(*_i16(a,uint32(ad)+34))
if bU<=ae{af=aE
goto r
}
bV= *_i32(a,uint32(ad)+4)
bW=int32(*_u8(a,uint32(bV+ae*12)+5))
ag=base.I32_extend8_s(bW)
goto s
aa:aD= *_i32(a,uint32(c)+44)
if aD==0{goto h
}
ad=aD
goto u
Z:bT= *_i32(a,uint32(c)+44)
ad=bT
goto u
ae:b9= *_i32(a,uint32(c+12))
c=b9
goto e
af:aF=int32(*_u8(a,uint32(c)+2))
if aF!=176{C=aF
goto X
}
goto ag
ah:aG=0
ce=Fn23055(m,j,89,s,aG,aG)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
goto t
U:Fn23061(m,u,f)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
goto p
goto p
}
func Fn23915(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,aJ,aK,aL,C,W,aM,aN,aO,aP,w,x,aQ,aR,X,aS int32
var aT,aU,i,aV,Y,y,aW,Z,r,D,j,aa,E,F,aX,aY int32
var ab,G,H,ac,aZ,a0,I,J,K,ad,ae,af,L,ag,N,ah int32
var k,ai,aj,ak,O,a1,al,am,an,s,a2,ao,e,ap,aq,a3 int32
var l,h,a4,a5,a6,a7,ar,a8,a9,ba,d,bb,bc,bd,be,bf int32
var P,bg,bh,bi,Q,bj,as,bk,bl,bm,c,R,bn,bo,b,bp int32
var bq,br,bs,z,at,bt,bu,bv,bw,bx,t,S,by,bz,au,av int32
var bA,bB,bC,u,bD,aw,bE,bF,bG,bH,bI,ax,bJ,bK,bL,T int32
var bM,U,ay,bN,bO,bP,bQ,az,bR,bS,bT,bU,bV,aA,bW,bX int32
var bY,aB,aC,bZ,b0,n,v,A,b1,b2,b3,f,b4,b5,b6,q int32
var B,b7 int32
var V,aD,aE,aF,aG,o,p,aH,b8,b9,aI int64
_,_=bh,bX
g=0
aJ=m.G0
aK=m.G4
if aJ-aK<65536{goto v
}
aL=m.G0
m.G0=aL-32
C=int32(*_u16(a,uint32(l1)+16))
V=int64(1)<<(uint(base.I64_extend_i32_u(C))%64)
if V&-6148914691236517206!=0{q=g
goto d
}
if V&1125899907104772==0{e=g
goto c
}
W=514
if C&W!=W{goto k
}
aM=int32(*_u8(a,uint32(l1)+18))
if aM!=1{goto k
}
aN= *_i32(a,uint32(l1)+8)
w=aN
w:if w==0{e=g
goto c
}
x=int32(*_u16(a,uint32(l1)+16))
if x&2==0{goto l
}
aQ=int32(*_u8(a,uint32(l1)+18))
if aQ!=1{goto l
}
aR= *_i32(a,uint32(l1)+12)
i=aR
e:aV= *_i32(a,uint32(l0)+12)
Y= *_i32(a,uint32(aV)+228)
if Y==0{e=g
goto c
}
y=Y
x:aW= *_i32(a,uint32(y)+4)
if aW== -429938{goto y
}
Z= *_i32(a,uint32(y)+16)
if Z!=0{y=Z
goto x
}
e=g
c:if uint32(l2)<2{goto z
}
ap=0
A:aq=l2&1
a3= *_i32(a,uint32(l0))
l= *_i32(a,uint32(a3)+20)
h=e
B:if l!=0{goto C
}
a6= *(*int32)(unsafe.Add(a,_consts[66]))
if a6!=0{goto D
}
bk= *(*int32)(unsafe.Add(a,_consts[67]))
bl=m.T0[bk].(func(*base.Module,int32)int32)(m,56)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
c=bl
E:if c==0{goto F
}
p=0
*_i64(a,uint32(c)+24)=p
*_i64(a,uint32(c)+16)=p
*_i64(a,uint32(c)+48)=p
*_i64(a,uint32(c)+40)=p
*_i64(a,uint32(c)+32)=p
*_i64(a,uint32(c)+8)=p
*_i64(a,uint32(c))=p
*_i32(a,uint32(c)+24)=1
*_i32(a,uint32(c)+16)=l
if h==0{b=c
goto m
}
R= *_i32(a,uint32(h)+4)
aH=base.I64_extend_i32_u(R)
if l==0{aB=c
aC=R
aI=aH
goto n
}
bn=Fn22872(m,l,aH)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
n=c
v=R
A=bn
G: *_i32(a,uint32(n))=A
if A==0{goto H
}
if v!=0{goto I
}
J: *_i32(a,uint32(n)+8)=v
*_i32(a,uint32(n)+4)=v
b2=int32(*_u8(a,uint32(h)+37))
*_u8(a,uint32(n)+37)=uint8(b2)
Fn23411(m,h)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
B=n
f:b7=m.G0
m.G0=b7+32
return B
v:base.Wasm_trap_unreachable()
for{}
d:B=q
goto f
k:if C&1!=0{e=g
goto c
}
aO=Fn22866(m,l1,1)
a=m.M
aP=m.ExcPending
if aP==0{w=aO
goto w
}
a:return 0
l:if x&16!=0{goto K
}
if x&1!=0{i=0
goto e
}
aT=Fn22983(m,l1,1)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
i=aT
goto e
K:X= *_i32(a,uint32(l1)+12)
if x&1024==0{i=X
goto e
}
aS= *_i32(a,uint32(l1))
i=aS+X
goto e
y:r= *_i32(a,uint32(y)+8)
if r==0{e=g
goto c
}
D=0
j= *_i32(a,uint32(r)+4)
if j<=D{k=D
goto g
}
aa=r+8
E=D
F=aa
L:aX= *_i32(a,uint32(F))
aY= *_i32(a,uint32(aX)+12)
if aY==w{k=E
goto g
}
ab=E+1
if j!=ab{E=ab
F=F+4
goto L
}
G=0
H=aa
M:ac= *_i32(a,uint32(H))
aZ= *_i32(a,uint32(ac)+20)
if i==aZ{goto N
}
O:ah=G+1
if j!=ah{G=ah
H=H+4
goto M
}
e=g
goto c
g:if j<=k{goto P
}
ai=j-1
if ai<=k{goto Q
}
aj=r+8
ak=2
O=aj+k<<(uint(ak)%32)
a1= *_i32(a,uint32(O))
al=(j+(k^ -1))<<(uint(ak)%32)
if al!=0{goto R
}
S: *_i32(a,uint32(aj+j<<2-4))=a1
am=ai
T:an=0
s= *_i32(a,uint32(r+am<<2+8))
if s==an{e=an
goto c
}
a2= *_i32(a,uint32(s)+24)
ao=1
*_i32(a,uint32(s)+24)=a2+ao
if l2&ao==0{q=s
goto d
}
e=s
goto c
N:a0= *_i32(a,uint32(ac)+12)
I=0
if i==I{N=I
goto o
}
J=a0
K=w
ad=i
U:ae=int32(*_u8(a,uint32(J)))
af=int32(*_u8(a,uint32(K)))
if ae==af{goto V
}
N=ae-af
o:if N==0{k=G
goto g
}
goto O
V:L=1
ag=ad-L
if ag!=0{J=J+L
K=K+L
ad=ag
goto U
}
N=I
goto o
P:e=g
goto c
Q:am=k
goto T
R:base.MemoryCopy(m,O,O+4,al)
goto S
z:ap=l0
goto A
h:q=0
goto d
b:Fn23411(m,h)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
Fn23411(m,f)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
Fn22993(m,l0)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
goto h
n:bZ=Fn22859(m,aI)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
n=aB
v=aC
A=bZ
goto G
W:if 2<=uint32(l2){goto X
}
Fn23411(m,b)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
aA=1
*_i32(a,uint32(l0)+20)=aA
bW= *_i32(a,uint32(l0))
bX=Fn22917(m,bW,9243949,-1,aA,-1)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
goto h
m:if V&281474976776193==0{goto p
}
bp=Fn23374(m,l1,b)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if bp==0{goto p
}
if aq==0{q=b
goto d
}
br=Fn23393(m,b,0)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
if br==0{f=b
goto b
}
q=b
goto d
C:a4=Fn22872(m,l,56)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
c=a4
goto E
D:a7= *(*int32)(unsafe.Add(a,_consts[68]))
ar=m.T0[a7].(func(*base.Module,int32)int32)(m,56)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
a9= *(*int32)(unsafe.Add(a,_consts[69]))
if uint32(a9)<=55{goto Y
}
Z:aD= *(*int64)(unsafe.Add(a,_consts[70]))
if aD<=0{goto i
}
aE=base.I64_extend_i32_s(ar)
aF=int64(*(*uint32)(unsafe.Add(a,_consts[71])))
if aD-aE<=aF{goto aa
}
*(*int32)(unsafe.Add(a,_consts[72]))=0
i:ba= *(*int32)(unsafe.Add(a,_consts[67]))
d=m.T0[ba].(func(*base.Module,int32)int32)(m,ar)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if d==0{f=0
goto b
}
bc= *(*int32)(unsafe.Add(a,_consts[73]))
bd=m.T0[bc].(func(*base.Module,int32)int32)(m,d)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
bf= *(*int32)(unsafe.Add(a,_consts[71]))
P=bd+bf
*(*int32)(unsafe.Add(a,_consts[71]))=P
bg= *(*int32)(unsafe.Add(a,_consts[74]))
if uint32(bg)<uint32(P){goto ab
}
ac:bh=28166884
bi= *(*int32)(unsafe.Add(a,_consts[75]))
Q=bi+1
*(*int32)(unsafe.Add(a,_consts[75]))=Q
bj= *(*int32)(unsafe.Add(a,_consts[76]))
if uint32(bj)<uint32(Q){goto ad
}
ae:o=0
*_i64(a,uint32(d)+24)=o
*_i64(a,uint32(d)+48)=o
*_i64(a,uint32(d)+40)=o
*_i64(a,uint32(d)+32)=o
*_i64(a,uint32(d)+16)=o
*_i64(a,uint32(d)+8)=o
*_i64(a,uint32(d))=o
*_i32(a,uint32(d)+24)=1
if h==0{b=d
goto m
}
as= *_i32(a,uint32(h)+4)
aB=d
aC=as
aI=base.I64_extend_i32_u(as)
goto n
Y: *(*int32)(unsafe.Add(a,_consts[69]))=56
goto Z
aa: *(*int32)(unsafe.Add(a,_consts[72]))=1
aG= *(*int64)(unsafe.Add(a,_consts[77]))
if aG==0{goto i
}
if aF<aG-aE{goto i
}
f=0
goto b
ab: *(*int32)(unsafe.Add(a,_consts[74]))=P
goto ac
ad: *(*int32)(unsafe.Add(a,_consts[76]))=Q
goto ae
F:f=0
goto b
p:z=int32(*_u16(a,uint32(l1)+16))
at=514
if z&at!=at{goto q
}
bt=int32(*_u8(a,uint32(l1)+18))
if bt!=1{goto q
}
bu= *_i32(a,uint32(l1)+8)
t=z
S=bu
r: *_i32(a,uint32(b)+12)=S
if t&2==0{goto s
}
by=int32(*_u8(a,uint32(l1)+18))
if by!=1{goto s
}
bz= *_i32(a,uint32(l1)+12)
u=bz
j: *_i32(a,uint32(b)+20)=u
bD=int32(*_u8(a,uint32(l)+87))
if bD==0{goto af
}
f=b
goto b
q:if z&1!=0{t=z
S=0
goto r
}
bv=Fn22866(m,l1,1)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
bx=int32(*_u16(a,uint32(l1)+16))
t=bx
S=bv
goto r
t:goto W
af:if u==0{goto t
}
bF=Fn23387(m,b,ap)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
if bF!=0{goto ag
}
ax=int32(*_u16(a,uint32(l1)+16))
if ax&18==0{goto u
}
if ax&4096==0{goto u
}
bJ= *_i32(a,uint32(l1)+36)
if bJ==15566{goto ah
}
u:b8=int64(*_i32(a,uint32(b)+20))
bK=Fn22857(m)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
if bK!=0{goto ai
}
T=Fn22859(m,b8+9)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
if T==0{goto aj
}
*_i64(a,uint32(T))=1
U=T+8
ay= *_i32(a,uint32(b)+20)
if ay!=0{goto ak
}
al: *_i32(a,uint32(b)+12)=U
bO= *_i32(a,uint32(b)+20)
bP=0
*_u8(a,uint32(U+bO))=uint8(bP)
am:bR=1
*_u8(a,uint32(b)+36)=uint8(bR)
bS=Fn23409(m,l0,b)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
if bS==7{goto an
}
if aq!=0{h=b
goto B
}
q=b
goto d
ao:aw=0
*_i32(a,uint32(b)+20)=aw
bE=int32(*_u8(a,uint32(l)+87))
if bE==aw{goto t
}
f=b
goto b
s:au=t&65535
if t&16!=0{goto ap
}
if au&1!=0{goto ao
}
bB=Fn22983(m,l1,1)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
u=bB
goto j
ap:av= *_i32(a,uint32(l1)+12)
if au&1024==0{u=av
goto j
}
bA= *_i32(a,uint32(l1))
u=bA+av
goto j
ag:if 2<=uint32(l2){goto aq
}
Fn23411(m,b)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
goto h
aq:bH=1
*_u8(a,uint32(b)+34)=uint8(bH)
B=b
goto f
ah:bQ= *_i32(a,uint32(b)+12)
az=bQ-8
b9= *_i64(a,uint32(az))
*_i64(a,uint32(az))=b9+1
goto am
ai:f=b
goto b
aj:f=b
goto b
ak:bN= *_i32(a,uint32(b)+12)
base.MemoryCopy(m,U,bN,ay)
goto al
an:f=b
goto b
X:bU=1
*_u8(a,uint32(b)+34)=uint8(bU)
B=b
goto f
H:f=n
goto b
I:b1= *_i32(a,uint32(h))
base.MemoryCopy(m,A,b1,v)
goto J
}
func Fn24033(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var ag,aO,c,l,y,ah,aP,aQ,n,z,ai,aR,aS,o,A,aj int32
var aT,aU,p,B,ak,aV,aW,q,C,al,aX,aY,r,D,am,aZ int32
var a0,s,E,an,a1,a2,t,F,ao,a3,a4,u,G,ap,a5,a6 int32
var H,a7,d,a8,a9,aq,ba,bb,I,bc,e,ar,J,as,at,bd int32
var be,bf,bg,v,au,bh,bi,bj,bk,bl,bm,bn,bo,bp,K,bq int32
var b,av,br,bs,L,bt,bu,aw,f,bv,bw,bx,by,w,ax,ay int32
var bz,bA,N,bB,bC,az,g,bD,bE,bF,bG,aA,bH,bI,O,P int32
var bJ,bK,aB,h,bL,bM,bN,bO,Q,aC,x,bP,bQ,R,bR,bS int32
var aD,i,bT,bU,bV,bW,aE,aF,bX,bY,S,bZ,b0,aG,j,b1 int32
var b2,b3,b4,aH,k int32
var aI,b5,b6,T,aJ,b7,b8,U,aK,b9,ca,V,cb,cc,W,cd int64
var ce,X,cf,cg,Y,ch,ci,Z,cj,ck,aa int64
var ab,ac,ad,ae,aL,af,aM,aN float64
_,_,_,_,_=by,bG,bO,bW,b4
ag=0
aO=m.G0
c=aO-16
m.G0=c
if l1==ag{goto m
}
l=ag
G:y=int32(*_u8(a,uint32(l1+l)))
ah=int32(*_u8(a,uint32(l)+uint32(_consts[78])))
if y==ah{goto H
}
aP=int32(*_u8(a,uint32(y)+uint32(_consts[79])))
aQ=int32(*_u8(a,uint32(ah)+uint32(_consts[79])))
if aP==aQ{goto n
}
n=0
I:z=int32(*_u8(a,uint32(l1+n)))
ai=int32(*_u8(a,uint32(n)+uint32(_consts[80])))
if z==ai{goto J
}
aR=int32(*_u8(a,uint32(z)+uint32(_consts[79])))
aS=int32(*_u8(a,uint32(ai)+uint32(_consts[79])))
if aR==aS{goto o
}
o=0
K:A=int32(*_u8(a,uint32(l1+o)))
aj=int32(*_u8(a,uint32(o)+uint32(_consts[81])))
if A==aj{goto L
}
aT=int32(*_u8(a,uint32(A)+uint32(_consts[79])))
aU=int32(*_u8(a,uint32(aj)+uint32(_consts[79])))
if aT==aU{goto p
}
p=0
M:B=int32(*_u8(a,uint32(l1+p)))
ak=int32(*_u8(a,uint32(p)+uint32(_consts[82])))
if B==ak{goto N
}
aV=int32(*_u8(a,uint32(B)+uint32(_consts[79])))
aW=int32(*_u8(a,uint32(ak)+uint32(_consts[79])))
if aV==aW{goto q
}
q=0
O:C=int32(*_u8(a,uint32(l1+q)))
al=int32(*_u8(a,uint32(q)+uint32(_consts[83])))
if C==al{goto P
}
aX=int32(*_u8(a,uint32(C)+uint32(_consts[79])))
aY=int32(*_u8(a,uint32(al)+uint32(_consts[79])))
if aX==aY{goto r
}
r=0
Q:D=int32(*_u8(a,uint32(l1+r)))
am=int32(*_u8(a,uint32(r)+uint32(_consts[84])))
if D==am{goto R
}
aZ=int32(*_u8(a,uint32(D)+uint32(_consts[79])))
a0=int32(*_u8(a,uint32(am)+uint32(_consts[79])))
if aZ==a0{goto s
}
s=0
S:E=int32(*_u8(a,uint32(l1+s)))
an=int32(*_u8(a,uint32(s)+uint32(_consts[85])))
if E==an{goto T
}
a1=int32(*_u8(a,uint32(E)+uint32(_consts[79])))
a2=int32(*_u8(a,uint32(an)+uint32(_consts[79])))
if a1==a2{goto t
}
t=0
U:F=int32(*_u8(a,uint32(l1+t)))
ao=int32(*_u8(a,uint32(t)+uint32(_consts[86])))
if F==ao{goto V
}
a3=int32(*_u8(a,uint32(F)+uint32(_consts[79])))
a4=int32(*_u8(a,uint32(ao)+uint32(_consts[79])))
if a3==a4{goto u
}
u=0
W:G=int32(*_u8(a,uint32(l1+u)))
ap=int32(*_u8(a,uint32(u)+uint32(_consts[87])))
if G==ap{goto X
}
a8=int32(*_u8(a,uint32(G)+uint32(_consts[79])))
a9=int32(*_u8(a,uint32(ap)+uint32(_consts[79])))
if a8!=a9{goto m
}
Y:u=u+1
goto W
c:m.G0=c+16
return k
a:k=0
goto c
m: *_i32(a,uint32(l3))=1
goto a
n:l=l+1
goto G
Z:bX=Fn23035(m,l2)
a=m.M
bY=m.ExcPending
if bY!=0{goto b
}
if bX!=1{goto d
}
S=int32(*_u16(a,uint32(l2)+16))
if S&36!=0{goto aa
}
if S&8!=0{goto ab
}
if S&18==0{goto d
}
bZ= *_i32(a,uint32(l2)+8)
if bZ==0{goto d
}
b0=m.G0
aG=16
j=b0-aG
m.G0=j
*_i64(a,uint32(j)+8)=0
b1= *_i32(a,uint32(l2)+8)
b2= *_i32(a,uint32(l2)+12)
b3=int32(*_u8(a,uint32(l2)+18))
b4=Fn23037(m,b1,j+8,b2,b3)
a=m.M
ck= *_i64(a,uint32(j)+8)
m.G0=j+aG
aa=ck
v:aH=base.I32_wrap_i64(aa)
if 4294901790<uint32(aH-65537){goto ac
}
d: *_i32(a,uint32(l3))=1
goto a
H:if y==0{goto Z
}
goto n
o:n=n+1
goto I
ad:bP=Fn23035(m,l2)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto b
}
if bP!=1{goto e
}
R=int32(*_u16(a,uint32(l2)+16))
if R&36!=0{goto ae
}
if R&8!=0{goto af
}
if R&18==0{goto e
}
bR= *_i32(a,uint32(l2)+8)
if bR==0{goto e
}
bS=m.G0
aD=16
i=bS-aD
m.G0=i
*_i64(a,uint32(i)+8)=0
bT= *_i32(a,uint32(l2)+8)
bU= *_i32(a,uint32(l2)+12)
bV=int32(*_u8(a,uint32(l2)+18))
bW=Fn23037(m,bT,i+8,bU,bV)
a=m.M
ci= *_i64(a,uint32(i)+8)
m.G0=i+aD
Z=ci
w:aE=0
aF=base.I32_wrap_i64(Z)
if aE<aF{goto ag
}
e: *_i32(a,uint32(l3))=1
goto a
J:if z==0{goto ad
}
goto o
p:o=o+1
goto K
ah:bH=Fn23035(m,l2)
a=m.M
bI=m.ExcPending
if bI!=0{goto b
}
if bH!=1{goto x
}
O=int32(*_u16(a,uint32(l2)+16))
if O&36!=0{goto ai
}
if O&8!=0{goto aj
}
P=0
if O&18==P{x=P
goto f
}
bJ= *_i32(a,uint32(l2)+8)
if bJ==0{x=P
goto f
}
bK=m.G0
aB=16
h=bK-aB
m.G0=h
*_i64(a,uint32(h)+8)=0
bL= *_i32(a,uint32(l2)+8)
bM= *_i32(a,uint32(l2)+12)
bN=int32(*_u8(a,uint32(l2)+18))
bO=Fn23037(m,bL,h+8,bM,bN)
a=m.M
cg= *_i64(a,uint32(h)+8)
m.G0=h+aB
Y=cg
y:Q=base.I32_wrap_i64(Y)
if uint32(Q)<65{goto ak
}
x: *_i32(a,uint32(l3))=1
goto a
L:if A==0{goto ah
}
goto p
q:p=p+1
goto M
al:bz=Fn23035(m,l2)
a=m.M
bA=m.ExcPending
if bA!=0{goto b
}
if bz!=1{goto g
}
N=int32(*_u16(a,uint32(l2)+16))
if N&36!=0{goto am
}
if N&8!=0{goto an
}
if N&18==0{goto g
}
bB= *_i32(a,uint32(l2)+8)
if bB==0{goto g
}
bC=m.G0
az=16
g=bC-az
m.G0=g
*_i64(a,uint32(g)+8)=0
bD= *_i32(a,uint32(l2)+8)
bE= *_i32(a,uint32(l2)+12)
bF=int32(*_u8(a,uint32(l2)+18))
bG=Fn23037(m,bD,g+8,bE,bF)
a=m.M
ce= *_i64(a,uint32(g)+8)
m.G0=g+az
X=ce
z:aA=base.I32_wrap_i64(X)
if 4294967280<uint32(aA-17){goto ao
}
g: *_i32(a,uint32(l3))=1
goto a
N:if B==0{goto al
}
goto q
r:q=q+1
goto O
ap:br=Fn23035(m,l2)
a=m.M
bs=m.ExcPending
if bs!=0{goto b
}
if br!=1{goto A
}
L=int32(*_u16(a,uint32(l2)+16))
if L&36!=0{goto aq
}
if L&8!=0{goto ar
}
if L&18==0{goto h
}
bt= *_i32(a,uint32(l2)+8)
if bt==0{goto h
}
bu=m.G0
aw=16
f=bu-aw
m.G0=f
*_i64(a,uint32(f)+8)=0
bv= *_i32(a,uint32(l2)+8)
bw= *_i32(a,uint32(l2)+12)
bx=int32(*_u8(a,uint32(l2)+18))
by=Fn23037(m,bv,f+8,bw,bx)
a=m.M
cc= *_i64(a,uint32(f)+8)
m.G0=f+aw
W=cc
B:w=base.I32_wrap_i64(W)
if 0<=w{goto as
}
A: *_i32(a,uint32(l3))=1
goto a
P:if C==0{goto ap
}
goto r
s:r=r+1
goto Q
at:bo=Fn23035(m,l2)
a=m.M
bp=m.ExcPending
if bp!=0{goto b
}
if bo!=1{goto au
}
aK=0
K=int32(*_u16(a,uint32(l2)+16))
if K&36!=0{goto av
}
if K&8!=0{goto aw
}
if K&18==0{V=aK
goto C
}
bq= *_i32(a,uint32(l2)+8)
if bq==0{V=aK
goto C
}
ca=Fn22864(m,l2)
a=m.M
V=ca
C:b=base.I32_wrap_i64(V)
i:if b<0{goto ax
}
if uint32(b)<=100{goto ay
}
av=0
az: *_i32(a,uint32(l0)+152)=av
goto a
R:if D==0{goto at
}
goto s
t:s=s+1
goto S
aA:J=0
if l2==J{v=J
goto l
}
as=int32(*_u16(a,uint32(l2)+16))
at=514
if as&at!=at{goto D
}
bd=int32(*_u8(a,uint32(l2)+18))
if bd!=1{goto D
}
be= *_i32(a,uint32(l2)+8)
v=be
l:au=Fn23997(m,v,c+12,c+8)
a=m.M
bh=m.ExcPending
if bh!=0{goto b
}
switch au{case 0:goto aB
case 1:goto aC
default:k=au
goto c
}
T:if E==0{goto aA
}
goto t
u:t=t+1
goto U
aD:ba=Fn23035(m,l2)
a=m.M
bb=m.ExcPending
if bb!=0{goto b
}
if ba==1{goto aE
}
aF: *_i32(a,uint32(l3))=1
goto a
V:if F==0{goto aD
}
goto u
aG:aq=0
*_i32(a,uint32(l0)+156)=base.B2i32(d!=aq)
k=aq
goto c
X:if G!=0{goto Y
}
a5=Fn23035(m,l2)
a=m.M
a6=m.ExcPending
if a6!=0{goto b
}
if a5==1{goto aH
}
aI: *_i32(a,uint32(l3))=1
goto a
b:return 0
aH:aI=0
H=int32(*_u16(a,uint32(l2)+16))
if H&36!=0{goto aJ
}
if H&8!=0{goto aK
}
if H&18==0{T=aI
goto E
}
a7= *_i32(a,uint32(l2)+8)
if a7==0{T=aI
goto E
}
b6=Fn22864(m,l2)
a=m.M
T=b6
E:d=base.I32_wrap_i64(T)
j:if 0<=d{goto aG
}
goto aI
aJ:b5= *_i64(a,uint32(l2))
d=base.I32_wrap_i64(b5)
goto j
aK:ab= *_f64(a,uint32(l2))
if base.F64_lt(ab,float64(-9.223372036854775e+18))!=0{goto aL
}
if base.F64_gt(ab,float64(9.223372036854775e+18))!=0{goto aM
}
d=base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ab))
goto j
aL:d=0
goto j
aM:d= -1
goto j
aN:ar=0
*_i32(a,uint32(l0)+148)=base.B2i32(e!=ar)
k=ar
goto c
aE:aJ=0
I=int32(*_u16(a,uint32(l2)+16))
if I&36!=0{goto aO
}
if I&8!=0{goto aP
}
if I&18==0{U=aJ
goto F
}
bc= *_i32(a,uint32(l2)+8)
if bc==0{U=aJ
goto F
}
b8=Fn22864(m,l2)
a=m.M
U=b8
F:e=base.I32_wrap_i64(U)
k:if 0<=e{goto aN
}
goto aF
aO:b7= *_i64(a,uint32(l2))
e=base.I32_wrap_i64(b7)
goto k
aP:ac= *_f64(a,uint32(l2))
if base.F64_lt(ac,float64(-9.223372036854775e+18))!=0{goto aQ
}
if base.F64_gt(ac,float64(9.223372036854775e+18))!=0{goto aR
}
e=base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ac))
goto k
aQ:e=0
goto k
aR:e= -1
goto k
D:if as&1!=0{v=J
goto l
}
bf=Fn22866(m,l2,1)
a=m.M
bg=m.ExcPending
if bg!=0{goto b
}
v=bf
goto l
aC: *_i32(a,uint32(l3))=1
goto a
aB:bi= *_i32(a,uint32(l0)+140)
Fn22860(m,bi)
a=m.M
bj=m.ExcPending
if bj!=0{goto b
}
bk= *_i32(a,uint32(l0)+144)
Fn22860(m,bk)
a=m.M
bl=m.ExcPending
if bl!=0{goto b
}
bm= *_i32(a,uint32(c)+12)
*_i32(a,uint32(l0)+140)=bm
bn= *_i32(a,uint32(c)+8)
*_i32(a,uint32(l0)+144)=bn
goto a
au: *_i32(a,uint32(l3))=1
*_i32(a,uint32(l0)+152)=10
goto a
av:b9= *_i64(a,uint32(l2))
b=base.I32_wrap_i64(b9)
goto i
aw:ad= *_f64(a,uint32(l2))
if base.F64_lt(ad,float64(-9.223372036854775e+18))!=0{goto aS
}
if base.F64_gt(ad,float64(9.223372036854775e+18))!=0{goto aT
}
b=base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ad))
goto i
aS:b=0
goto i
aT:b= -1
goto i
ax: *_i32(a,uint32(l0)+152)=10
goto a
ay:av=b
goto az
h: *_i32(a,uint32(l0)+128)=16
goto a
as:if uint32(w)<=1{goto h
}
ax=1999
if uint32(ax)<=uint32(w){goto aU
}
ay=w
aV: *_i32(a,uint32(l0)+128)=ay
goto a
aq:cb= *_i64(a,uint32(l2))
W=cb
goto B
ar:ae= *_f64(a,uint32(l2))
if base.F64_lt(ae,float64(-9.223372036854775e+18))!=0{goto h
}
if base.F64_gt(ae,float64(9.223372036854775e+18))!=0{goto A
}
W=base.I64_trunc_sat_f64_s(ae)
goto B
aU:ay=ax
goto aV
ao: *_i32(a,uint32(l0)+132)=aA
goto a
am:cd= *_i64(a,uint32(l2))
X=cd
goto z
an:aL= *_f64(a,uint32(l2))
if base.F64_gt(base.F64_abs(aL),float64(9.223372036854775e+18))!=0{goto g
}
X=base.I64_trunc_sat_f64_s(aL)
goto z
f: *_i32(a,uint32(l0)+124)=x
goto a
ak:if Q==1{goto aW
}
aC=Q
aX:x=aC
goto f
ai:cf= *_i64(a,uint32(l2))
Y=cf
goto y
aj:af= *_f64(a,uint32(l2))
if base.F64_lt(af,float64(-9.223372036854775e+18))!=0{x=0
goto f
}
if base.F64_gt(af,float64(9.223372036854775e+18))!=0{goto x
}
Y=base.I64_trunc_sat_f64_s(af)
goto y
aW:aC=4
goto aX
ag: *_i32(a,uint32(l0)+136)=aF
k=aE
goto c
ae:ch= *_i64(a,uint32(l2))
Z=ch
goto w
af:aM= *_f64(a,uint32(l2))
if base.F64_gt(base.F64_abs(aM),float64(9.223372036854775e+18))!=0{goto e
}
Z=base.I64_trunc_sat_f64_s(aM)
goto w
ac: *_i32(a,uint32(l0)+120)=aH
goto a
aa:cj= *_i64(a,uint32(l2))
aa=cj
goto v
ab:aN= *_f64(a,uint32(l2))
if base.F64_gt(base.F64_abs(aN),float64(9.223372036854775e+18))!=0{goto d
}
aa=base.I64_trunc_sat_f64_s(aN)
goto v
}
func Fn25994(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var F,n,af,bI,o,s,ag,t,bJ,u,ah,ai,aj,bK,bL,v int32
var ak,w,bM,bN,bO,bP,al,am,bQ,G,bR,an,ao,bS,H,bT int32
var ap,x,aq,ar,as,bU,I,bV,at,au,av,bW,J,bX,aw,ax int32
var bY,bZ,ay,b0,K,b1,az,aA,b2,L,b3,aB,y,aC,aD,aE int32
var aF,b4,N,b5,aG,aH,aI,b6,O,b7,aJ,aK,aL,b8,b9,aM int32
var ca,cb,aN,aO,z,aP,aQ,cc,cd,aR,aS,ce,cf,aT,aU,cg int32
var P,aV,ch,h,aW,ci,aX,b,aY,A,cj,Q,ck,cl,cm,B int32
var R,C,cn,S,co,cp,cq,D,T,E,p,k,cr,aZ,U,e int32
var cs,V,W,a0,ct,cu,a1,r,cv,cw,a2,X,cx,cy,a3,a4 int32
var a5,cz,cA,cB,a6,q,l,a7,a8,a9,ba,f,bb,c,bc,bd int32
var be,bf,bg,bh,bi,bj,bk,bl,bm,bn,bo,bp,bq,br,bs,d int32
var i,bt,cC,Y,bu,bv,bw,cD,cE,bx,Z,cF,cG,by,bz,bA int32
var cH,bB,bC,bD,bE,j,g int32
var bF,aa,ab,ac,ad,bG,bH,ae int64
F=0
n=29
af= *_i32(a,uint32(l1)+8)
if af==F{g=n
goto b
}
bI= *_i32(a,uint32(l1))
o=F
s=bI
ag=af
l:t= *_i32(a,uint32(s))
if 137<uint32(t){g=n
goto b
}
if t==1{goto m
}
if 63<uint32(t){goto n
}
o:u=o+1
h:ah=ag-1
if ah!=0{o=u
s=s+12
ag=ah
goto l
}
if u!=1{g=n
goto b
}
ai=1
aj=l4^ai
if aj&ai!=0{goto i
}
bK= *_i32(a,uint32(l0))
bL= *_i32(a,uint32(l0)+4)
if l2!=0{goto p
}
bY= *_i32(a,uint32(l0)+12)
switch bY-2{case 0,1:case 2:default:}
bZ= *_i32(a,uint32(l0)+12)
switch bZ-3{case 0:case 1:default:}
q:ay=0
b0= *_i32(a,uint32(l0)+12)
switch b0-2{case 0,1:goto r
case 2:goto s
default:K=ay
}
t:b1= *_i32(a,uint32(l0))
az=int32(uint32(K+b1)>>(uint(K)%32))
u:aA=0
b2= *_i32(a,uint32(l0)+12)
switch b2-3{case 0:goto v
case 1:goto w
default:L=aA
}
x:b3= *_i32(a,uint32(l0)+4)
aB=int32(uint32(L+b3)>>(uint(L)%32))
y:if l2==0{goto i
}
y=l3
aC=l2
z:aD=9
aE= *_i32(a,uint32(y))
aF=0
b4= *_i32(a,uint32(aE)+12)
switch b4-2{case 0,1:goto A
case 2:goto B
default:N=aF
}
C:b5= *_i32(a,uint32(aE))
aG=int32(uint32(N+b5)>>(uint(N)%32))
D:if aG!=az{g=aD
goto b
}
aH= *_i32(a,uint32(y))
aI=0
b6= *_i32(a,uint32(aH)+12)
switch b6-3{case 0:goto E
case 1:goto F
default:O=aI
}
G:b7= *_i32(a,uint32(aH)+4)
aJ=int32(uint32(O+b7)>>(uint(O)%32))
H:if aJ!=aB{g=aD
goto b
}
aK=aC-1
if aK!=0{y=y+4
aC=aK
goto z
}
i:aL=l4&2
if aL==0{goto j
}
b8= *_i32(a,uint32(l0)+52)
if b8==0{aM=0
goto I
}
b9= *_i32(a,uint32(l0))
aM=b9
I:ca= *_i32(a,uint32(l0)+52)
if ca==0{aN=0
goto J
}
cb= *_i32(a,uint32(l0)+4)
aN=cb
J:if l2==0{goto j
}
aO=l2
z=l3
K:aP=9
aQ= *_i32(a,uint32(z))
cc= *_i32(a,uint32(aQ)+52)
if cc==0{aR=0
goto L
}
cd= *_i32(a,uint32(aQ))
aR=cd
L:if aR!=aM{g=aP
goto b
}
aS= *_i32(a,uint32(z))
ce= *_i32(a,uint32(aS)+52)
if ce==0{aT=0
goto M
}
cf= *_i32(a,uint32(aS)+4)
aT=cf
M:if aT!=aN{g=aP
goto b
}
aU=aO-1
if aU!=0{aO=aU
z=z+4
goto K
}
j:cg= *_i32(a,uint32(l1)+8)
P=int32(uint32(cg)>>1)
aV=P<<2+4
if aV==0{goto N
}
ch=Fn38022(m,aV)
a=m.M
h=ch
O:if h==0{goto P
}
aW= -1
ci= *_i32(a,uint32(l0)+8)
aX=int32(int64(aW<<(uint(ci)%32))^int64(aW))
b=F
Q:if b==3{goto R
}
aY=aj
S:if aY&1!=0{goto e
}
A=0
if b!=0{goto T
}
U:cm= *_i32(a,uint32(l0))
B=cm
f:R=B
V:C=0
if b!=0{goto W
}
X:cq= *_i32(a,uint32(l0)+4)
D=cq
g:T=D
Y:if T==0{goto e
}
if R==0{goto e
}
E=0
Z:p=0
aa:k=29
cr= *_i32(a,uint32(l1)+8)
if cr==0{j=k
goto c
}
aZ=0
U=aZ
e=aZ
ab:cs= *_i32(a,uint32(l1))
V=cs+U*12
W= *_i32(a,uint32(V))
a0=W+ -64
if 4<=uint32(a0){goto ac
}
if e==0{j=k
goto c
}
q=h+e<<2-4
l= *_i32(a,uint32(q))
switch a0-1{case 0:goto ad
case 1:goto ae
case 2:goto af
default:}
if l< -2147483646{goto ag
}
a7=0-l
ah: *_i32(a,uint32(q))=a7
i=e
d:bt=U+1
cC= *_i32(a,uint32(l1)+8)
if uint32(bt)<uint32(cC){U=bt
e=i
goto ab
}
if i!=1{j=k
goto c
}
Y= *_i32(a,uint32(h))
if Y<aX{goto ai
}
bu=aX
aj:bv=0
if bv<=Y{goto ak
}
bw=bv
al: *_i32(a,uint32(h))=bw
if uint32(b)<=2{goto am
}
if b==3{goto an
}
bx=0
ao:Z=bx
ap:if Z==0{j=k
goto c
}
if uint32(b)<=2{goto aq
}
if b==3{goto ar
}
by=0
as:bz=by
at:bA=Z+bz*E
cH= *_i32(a,uint32(l0)+8)
bB= *_i32(a,uint32(h))
if 8<uint32(cH){goto au
}
*_u8(a,uint32(bA+p))=uint8(bB)
av:bC=p+1
if bC!=R{p=bC
goto aa
}
bD=E+1
if bD!=T{E=bD
goto Z
}
e:bE=b+1
if bE!=4{b=bE
goto Q
}
j=0
c:Fn38023(m,h)
a=m.M
g=j
b:return g
n:if uint32(t)<=127{goto aw
}
if uint32(o)<2{g=n
goto b
}
u=o-1
goto h
m:bJ=int32(*_u8(a,uint32(s+8)))
if uint32((bJ-1)&255)<uint32(l2){goto o
}
g=n
goto b
aw:if o!=0{u=o
goto h
}
g=n
goto b
p:v=l3
ak=l2
ax:w=9
bM= *_i32(a,uint32(v))
bN= *_i32(a,uint32(bM))
if bN!=bK{g=w
goto b
}
bO= *_i32(a,uint32(v))
bP= *_i32(a,uint32(bO)+4)
if bP!=bL{g=w
goto b
}
al=ak-1
if al!=0{v=v+4
ak=al
goto ax
}
am=0
bQ= *_i32(a,uint32(l0)+12)
switch bQ-2{case 0,1:goto ay
case 2:goto az
default:G=am
}
aA:bR= *_i32(a,uint32(l0))
an=int32(uint32(G+bR)>>(uint(G)%32))
aB:ao=0
bS= *_i32(a,uint32(l0)+12)
switch bS-3{case 0:goto aC
case 1:goto aD
default:H=ao
}
aE:bT= *_i32(a,uint32(l0)+4)
ap=int32(uint32(H+bT)>>(uint(H)%32))
aF:x=l3
aq=l2
aG:ar= *_i32(a,uint32(x))
as=0
bU= *_i32(a,uint32(ar)+12)
switch bU-2{case 0,1:goto aH
case 2:goto aI
default:I=as
}
aJ:bV= *_i32(a,uint32(ar))
at=int32(uint32(I+bV)>>(uint(I)%32))
aK:if at!=an{g=w
goto b
}
au= *_i32(a,uint32(x))
av=0
bW= *_i32(a,uint32(au)+12)
switch bW-3{case 0:goto aL
case 1:goto aM
default:J=av
}
aN:bX= *_i32(a,uint32(au)+4)
aw=int32(uint32(J+bX)>>(uint(J)%32))
aO:if aw!=ap{g=w
goto b
}
ax=aq-1
if ax!=0{x=x+4
aq=ax
goto aG
}
goto q
az:an=am
goto aB
ay:G=1
goto aA
aD:ap=ao
goto aF
aC:H=1
goto aE
aI:at=as
goto aK
aH:I=1
goto aJ
aM:aw=av
goto aO
aL:J=1
goto aN
s:az=ay
goto u
r:K=1
goto t
w:aB=aA
goto y
v:L=1
goto x
B:aG=aF
goto D
A:N=1
goto C
F:aJ=aI
goto H
E:O=1
goto G
N:h=0
goto O
P:return 26
R:aY=base.B2i32(aL==0)
goto S
T:if uint32(b)<=2{goto aP
}
if b!=3{B=A
goto f
}
cl= *_i32(a,uint32(l0)+52)
if cl==0{B=A
goto f
}
goto U
aP:cj= *_i32(a,uint32(l0)+12)
switch cj-2{case 0,1:goto aQ
case 2:B=A
goto f
default:Q=A
}
aR:ck= *_i32(a,uint32(l0))
R=int32(uint32(Q+ck)>>(uint(Q)%32))
goto V
aQ:Q=1
goto aR
W:if uint32(b)<=2{goto aS
}
if b!=3{D=C
goto g
}
cp= *_i32(a,uint32(l0)+52)
if cp==0{D=C
goto g
}
goto X
aS:cn= *_i32(a,uint32(l0)+12)
switch cn-3{case 0:goto aT
case 1:D=C
goto g
default:S=C
}
aU:co= *_i32(a,uint32(l0)+4)
T=int32(uint32(S+co)>>(uint(S)%32))
goto Y
aT:S=1
goto aU
aV:if uint32(e)<2{j=k
goto c
}
ba=h+e<<2
f= *_i32(a,uint32(ba-4))
bb=ba-8
c= *_i32(a,uint32(bb))
switch W&255-128{case 0:goto aW
case 1:goto aX
case 2:goto aY
case 3:goto aZ
case 4:goto a0
case 5:goto a1
case 6:goto a2
case 7:goto a3
case 8:goto a4
case 9:goto a5
default:d=0
}
a: *_i32(a,uint32(bb))=d
i=e-1
goto d
ac:switch W{case 0:goto a6
case 1:default:goto aV
}
cu=int32(*_u8(a,uint32(V)+8))
a1=2
r= *_i32(a,uint32(l3+cu<<(uint(a1)%32)-4))
if uint32(b)<=uint32(a1){goto a7
}
if b==3{goto a8
}
a2=0
a9:X=a2
ba:if X==0{j=k
goto c
}
if uint32(b)<=2{goto bb
}
if b==3{goto bc
}
a3=0
bd:a4=a3
be:if uint32(P)<uint32(e){j=k
goto c
}
a5=X+a4*E
cz= *_i32(a,uint32(r)+8)
if 8<uint32(cz){goto bf
}
cB=int32(*_u8(a,uint32(a5+p)))
a6=cB
bg: *_i32(a,uint32(h+e<<2))=a6
i=e+1
goto d
a6:if uint32(P)<uint32(e){j=k
goto c
}
ct= *_i32(a,uint32(V)+4)
*_i32(a,uint32(h+e<<2))=ct
i=e+1
goto d
a7:cv= *_i32(a,uint32(r+b<<2)+24)
X=cv
goto ba
a8:cw= *_i32(a,uint32(r)+52)
a2=cw
goto a9
bb:cx= *_i32(a,uint32(r+b<<2)+36)
a4=cx
goto be
bc:cy= *_i32(a,uint32(r)+56)
a3=cy
goto bd
bf:cA=int32(*_u16(a,uint32(a5+p<<1)))
a6=cA
goto bg
k: *_i32(a,uint32(q))=a9
i=e
goto d
af:if l<=0{goto bh
}
a9=32-base.I32_clz(int32(uint32(l)>>1))
goto k
ae: *_i32(a,uint32(q))=l^ -1
i=e
goto d
ad:if 0<=l{a9=l
goto k
}
bF=0-base.I64_extend_i32_s(l)
if 2147483646<uint64(bF){goto bi
}
a8=base.I32_wrap_i64(bF)
bj: *_i32(a,uint32(q))=a8
i=e
goto d
ag:a7=2147483647
goto ah
bi:a8=2147483647
goto bj
bh: *_i32(a,uint32(q))=0
i=e
goto d
bk:d=base.I32_wrap_i64(ae)
goto a
a5:if f<c{goto bl
}
bs=f
bm:d=bs
goto a
a4:if c<f{goto bn
}
br=f
bo:d=br
goto a
a3:if uint32(c)<2{goto bp
}
if c== -1{goto bq
}
switch f{case 0:d=1
goto a
case 1:goto br
default:}
bm=0
if f<bm{d=bm
goto a
}
bG=base.I64_extend_i32_s(c)
bn=f-1
bH=bG
bs:ae=bH*bG
if 18446744069414584320<=uint64(ae-2147483648){goto bt
}
bp=2147483647
if 0<c{goto bu
}
bq=f&1+bp
bv:d=bq
goto a
a2:d=c^f
goto a
a1:d=c|f
goto a
a0:d=c&f
goto a
aZ:if f==0{goto bw
}
ad=base.I64_div_s(base.I64_extend_i32_s(c),base.I64_extend_i32_s(f))
if 2147483646<ad{goto bx
}
bi=base.I32_wrap_i64(ad)
by:if ad< -2147483647{goto bz
}
bj=bi
bA:d=bj
goto a
aY:ac=base.I64_extend_i32_s(f)*base.I64_extend_i32_s(c)
if 2147483646<ac{goto bB
}
bg=base.I32_wrap_i64(ac)
bC:if ac< -2147483647{goto bD
}
bh=bg
bE:d=bh
goto a
aX:ab=base.I64_extend_i32_s(c)-base.I64_extend_i32_s(f)
if 2147483646<ab{goto bF
}
be=base.I32_wrap_i64(ab)
bG:if ab< -2147483647{goto bH
}
bf=be
bI:d=bf
goto a
aW:aa=base.I64_extend_i32_s(f)+base.I64_extend_i32_s(c)
if 2147483646<aa{goto bJ
}
bc=base.I32_wrap_i64(aa)
bK:if aa< -2147483647{goto bL
}
bd=bc
bM:d=bd
goto a
bJ:bc=2147483647
goto bK
bL:bd= -2147483648
goto bM
bF:be=2147483647
goto bG
bH:bf= -2147483648
goto bI
bB:bg=2147483647
goto bC
bD:bh= -2147483648
goto bE
bw:d=c
goto a
bx:bi=2147483647
goto by
bz:bj= -2147483648
goto bA
bp:d=c
goto a
bq:bk=1
if f&bk!=0{goto bN
}
bl=bk
bO:d=bl
goto a
bN:bl= -1
goto bO
br:d=c
goto a
bt:bo=bn-1
if bo!=0{bn=bo
bH=ae
goto bs
}
goto bk
bu:bq=bp
goto bv
bn:br=c
goto bo
bl:bs=c
goto bm
ai:bu=Y
goto aj
ak:bw=bu
goto al
am:cD= *_i32(a,uint32(l0+b<<2)+24)
Z=cD
goto ap
an:cE= *_i32(a,uint32(l0)+52)
bx=cE
goto ao
aq:cF= *_i32(a,uint32(l0+b<<2)+36)
bz=cF
goto at
ar:cG= *_i32(a,uint32(l0)+56)
by=cG
goto as
au: *_u16(a,uint32(bA+p<<1))=uint16(bB)
goto av
}
func Fn26166(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var Q,bp,h,bq,br,i,aw,ax,bs,ay,bt,g,az,bu,aA,s int32
var bv,aB,c,aC,t,aD,aE,aF,aG,b,u,bw,R,aH,bx,by int32
var bz,aI,aJ,aK,aL,bA,S,aM,bB,v,aN,bC,d,bD,aO,j int32
var aP,T,aQ,bE,k,aR,bF,aS,U,V,l,aT,aU,aV,bG,bH int32
var w,n,W,bI,X,Y,o,aW,Z,bJ,bK,x,y,aa,aX,aY int32
var aZ,a0,ab,ac,ad,z,A,a1,p,ae,a2,a3,e,a4,a5,a6 int32
var a7,a8,a9,af,bL,bM,ag,B,C,bN,bO,ba,bb,ah,f,D int32
var ai,bP,bQ,bc,bd,q,bR,aj,r,E,ak,be,bf,bS,bg,bh int32
var bT,bi,F,al,bj,bk,bl,am,an,ao,G,H,I,ap,aq,bm int32
var bn,ar,bo,bU,bV,J,K,as,bW,bX,bY,at,bZ,b0,b1,L int32
var N,au,b2,b3,b4,av,O,P,b5,b6 int32
var b7,b8,b9,ca int64
_,_=bI,bR
Q=0
bp=m.G0
h=bp-32
m.G0=h
if Q<l5{goto k
}
i=Q
l:aw=1
ax=int32(uint32(aw<<(uint(i)%32))>>(uint(aw)%32))
bs= *_i32(a,uint32(l0)+48)
ay=(ax+bs)>>(uint(i)%32)
bt= *_i32(a,uint32(l0)+64)
g=(bt+ax)>>(uint(i)%32)
az=base.I32_div_s(g,int32(2))
bu=base.I32_div_s((ay-g)<<13+az,g)
aA=ay<<14
s=base.I32_div_s(az+aA,g)
bv=base.I32_div_s(s*g-aA,int32(-2))
aB=0
if aB<l6{goto m
}
c=aB
n:aC=1
t=l2<<(uint(aC)%32)
aD=l6*5
aE=l6*10
aF=2-i
aG=int32(*_u8(a,uint32(l0)+72))
b=Q
u=(bu+bv+128)&16383
o:bw= *_i32(a,uint32(l0)+uint32(_consts[88]))
if b<bw{goto p
}
m.G0=h+32
return
k:bq= *_i32(a,uint32(l0)+uint32(_consts[89]))
br= *_i32(a,uint32(bq)+96)
i=base.B2i32(br!=0)
goto l
m:c=l6
goto n
a:b=b+1
u=u-aN<<14+j*s
goto o
c:if b!=d{goto a
}
av=c
O=y
P=W
q:if av!=0{goto r
}
if y!=0{goto s
}
t:goto a
d:if b!=d{goto a
}
L=F
N=int32(int64(l1)+int64(v))
au=c
u:if au!=0{goto v
}
if F!=0{goto w
}
x:goto a
b:b0= *_i32(a,uint32(l0)+44)
Fn26098(m,b0,2,8932812,0)
a=m.M
b1=m.ExcPending
if b1!=0{goto y
}
goto a
e:if at!=0{goto z
}
A:goto b
B:ba=T-5
bb=0
if b!=0{q=bb
goto f
}
ah=Fn26111(m,8,aD)
a=m.M
if ah==0{goto b
}
f=ba
D=ah
ai=c
C:if ai==0{q=ah
goto f
}
bP=int32(*_u8(a,uint32(f)+4))
*_u8(a,uint32(D)+4)=uint8(bP)
bQ= *_i32(a,uint32(f))
*_i32(a,uint32(D))=bQ
bc=5
bd=int32(*_u8(a,uint32(f+bc)))
*_u8(a,uint32(f)+4)=uint8(bd)
*_i32(a,uint32(f))=bd*16843009
f=l2+f
D=D+bc
ai=ai-1
goto C
p:R=h+8
aH=l0+b<<2
bx= *_i32(a,uint32(aH)+uint32(_consts[90]))
by= *_i32(a,uint32(aH)+uint32(_consts[91]))
*_i32(a,uint32(R)+20)=b
bz= *_i32(a,uint32(l0)+uint32(_consts[89]))
aI= *_i32(a,uint32(bz)+36)
*_i32(a,uint32(R)+8)=by<<(uint(aI)%32)
aJ=bx<<(uint(aI)%32)
aK= *_i32(a,uint32(l0)+484)
if aJ<aK{goto D
}
aL=aK
E: *_i32(a,uint32(R)+12)=aL
bA= *_i32(a,uint32(h)+16)
S=bA<<(uint(aF)%32)
aM=base.I32_div_s(S*aG,int32(8))
bB= *_i32(a,uint32(h)+20)
v=bB<<(uint(aF)%32)
aN=v-S
bC= *_i32(a,uint32(l0)+uint32(_consts[88]))
d=bC-1
if d!=b{goto F
}
aO=g
G:j=aO-aM
aP=l3+aM
T=int32(int64(l1)+int64(S))
aQ= *_i32(a,uint32(l0)+uint32(_consts[89]))
bE=int32(*_u8(a,uint32(aQ)+76))
if bE==0{goto B
}
k=T<<1
aR=k-10
bF= *_i32(a,uint32(aQ)+72)
aS=0
if b!=0{n=aS
goto g
}
U=Fn26111(m,8,aE)
a=m.M
if U==0{goto b
}
V=k
l=0
H:if l==c{n=U
goto g
}
aT=U+l*10
aU=l2*l<<1
aV=aR+aU
bG=int32(*_u16(a,uint32(aV)+8))
*_u16(a,uint32(aT)+8)=uint16(bG)
b7= *_i64(a,uint32(aV))
*_i64(a,uint32(aT))=b7
bH=int32(*_u16(a,uint32(aU+k)))
w= -10
I:if w!=0{goto J
}
V=V+t
l=l+1
goto H
D:aL=aJ
goto E
F:bD=base.I32_div_s(v*aG,int32(8))
aO=bD
goto G
g:W=k+aN<<1
bI=base.B2i32(b!=d)
if b!=d{y=aS
goto h
}
X=Fn26111(m,8,aE)
a=m.M
if X==0{at=n
goto e
}
Y=W
o=0
K:if o==c{y=X
goto h
}
aW=X+o*10
Z=W+l2*o<<1
bJ=int32(*_u16(a,uint32(Z)+8))
*_u16(a,uint32(aW)+8)=uint16(bJ)
b8= *_i64(a,uint32(Z))
*_i64(a,uint32(aW))=b8
bK=int32(*_u16(a,uint32(Z-2)))
x=0
L:if x!=10{goto M
}
Y=Y+t
o=o+1
goto K
J: *_u16(a,uint32(V+w))=uint16(bH)
w=w+2
goto I
h:aa=0
if aa<l6{goto N
}
aX=aa
O:aY=0
if aY<j{goto P
}
aZ=aY
Q:a0=1
ab=aa
ac=aP<<1
ad=k-8
R:if ab!=aX{goto S
}
if b!=0{goto c
}
ag=c
B=n
C=aR
T:if ag!=0{goto U
}
if n!=0{goto V
}
W:goto c
M: *_u16(a,uint32(Y+x))=uint16(bK)
x=x+2
goto L
N:aX=l6
goto O
P:aZ=j
goto Q
S:z=0
A=u
X:if z==aZ{goto Y
}
a1=0
p=a1
ae=a1
Z:if p==16{goto aa
}
bL=int32(*_i16(a,uint32(p+(int32(uint32(A)>>4)&1008+24780560))))
bM=int32(*_u16(a,uint32(p+(ad+A>>14<<1))))
p=p+2
ae=bL*bM+ae
goto Z
Y:ab=ab+1
ac=ac+l4<<(uint(a0)%32)
ad=ad+l2<<(uint(a0)%32)
goto R
aa:a2=(ae- -64)>>7
a3=0
if a3<a2{goto ab
}
e=a3
ac:switch bF-10{case 0:goto ad
default:case 2:goto ae
}
a4=255
if uint32(a4)<=uint32(e){goto af
}
a5=e
ag:af=a5
i: *_u16(a,uint32(ac+z<<1))=uint16(af)
z=z+1
A=A+s
goto X
ab:e=a2
goto ac
ae:a8=4095
if uint32(a8)<=uint32(e){goto ah
}
a9=e
ai:af=a9
goto i
ad:a6=1023
if uint32(a6)<=uint32(e){goto aj
}
a7=e
ak:af=a7
goto i
af:a5=a4
goto ag
aj:a7=a6
goto ak
ah:a9=a8
goto ai
U:bN=int32(*_u16(a,uint32(B)+8))
*_u16(a,uint32(C)+8)=uint16(bN)
b9= *_i64(a,uint32(B))
*_i64(a,uint32(C))=b9
ag=ag-1
B=B+10
C=C+t
goto T
V:bO= *_i32(a,uint32(n-4))
Fn38023(m,bO)
a=m.M
goto W
f:bR=base.B2i32(b!=d)
if b!=d{F=bb
goto j
}
aj=Fn26111(m,8,aD)
a=m.M
if aj==0{at=q
goto e
}
r=int32(int64(v)+int64(l1-aC))
E=aj
ak=c
al:if ak==0{F=aj
goto j
}
be=5
bf=r+be
bS=int32(*_u8(a,uint32(bf)))
*_u8(a,uint32(E)+4)=uint8(bS)
bg=1
bh=r+bg
bT= *_i32(a,uint32(bh))
*_i32(a,uint32(E))=bT
bi=int32(*_u8(a,uint32(r)))
*_u8(a,uint32(bf))=uint8(bi)
*_i32(a,uint32(bh))=bi*16843009
r=l2+r
E=E+be
ak=ak-bg
goto al
j:al=0
if al<l6{goto am
}
bj=al
an:bk=0
if bk<j{goto ao
}
bl=bk
ap:am=T-1
an=al
ao=aP
aq:if an!=bj{goto ar
}
if b!=0{goto d
}
J=ba
K=q
as=c
as:if as!=0{goto at
}
if q!=0{goto au
}
av:goto d
am:bj=l6
goto an
ao:bl=j
goto ap
ar:G=u
H=0
aw:if H==bl{goto ax
}
I= -3
ap=int32(uint32(G)>>4)&1008+24780560
aq=0
ay:if I==5{goto az
}
bU=int32(*_i16(a,uint32(ap)))
bV=int32(*_u8(a,uint32(I+(am+G>>14))))
I=I+1
ap=ap+2
aq=bU*bV+aq
goto ay
ax:am=l2+am
an=an+1
ao=l4+ao
goto aq
az:bm=(aq- -64)>>7
bn=0
if bn<bm{goto aA
}
ar=bn
aB:if 255<=ar{goto aC
}
bo=ar
aD: *_u8(a,uint32(H+ao))=uint8(bo)
G=G+s
H=H+1
goto aw
aA:ar=bm
goto aB
aC:bo=255
goto aD
at:bW=int32(*_u8(a,uint32(K)+4))
*_u8(a,uint32(J)+4)=uint8(bW)
bX= *_i32(a,uint32(K))
*_i32(a,uint32(J))=bX
J=l2+J
K=K+5
as=as-1
goto as
au:bY= *_i32(a,uint32(q-4))
Fn38023(m,bY)
a=m.M
goto av
z:bZ= *_i32(a,uint32(at-4))
Fn38023(m,bZ)
a=m.M
goto A
y:return
v:b2=int32(*_u8(a,uint32(L)+4))
*_u8(a,uint32(N)+4)=uint8(b2)
b3= *_i32(a,uint32(L))
*_i32(a,uint32(N))=b3
L=L+5
N=l2+N
au=au-1
goto u
w:b4= *_i32(a,uint32(F-4))
Fn38023(m,b4)
a=m.M
goto x
r:b5=int32(*_u16(a,uint32(O)+8))
*_u16(a,uint32(P)+8)=uint16(b5)
ca= *_i64(a,uint32(O))
*_i64(a,uint32(P))=ca
av=av-1
O=O+10
P=P+t
goto q
s:b6= *_i32(a,uint32(y-4))
Fn38023(m,b6)
a=m.M
goto t
}
func Fn29066(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,U,V,W,X,aY,aZ,v,a0,f,g,h,a1,w,x,y int64
var Y,z,A,B,a2,a3,a4,C int64
var bZ,b,Z,a5,a6,b0,a7,b1,b2,a8,b3,b4,b5,b6,b7,b8 int32
var aa,a9,ba,b9,bb,k,D,ca,ab,bc,bd,cb,E,be,ac,bf int32
var ad,bg,F,ae,bh,af,ag,ah,bi,G,ai,cc,cd,l,n,bj int32
var H,ce,bk,I,aj,J,bl,ak,al,o,cf,bm,cg,bn,bo,bp int32
var bq,am,ch,ci,an,p,cj,br,K,ao,ap,aq,bs,ar,as,at int32
var i,bt,bu,ck,q,cl,bv,bw,bx,d,au,av,aw,by,ax,ay int32
var az,cm,aA,r,s,e,aB,L,bz,bA,c,cn,aC,aD,bB,N int32
var co,bC,O,aE,P,bD,aF,aG,t,cp,bE,cq,bF,bG,bH,bI int32
var cr,cs,u,Q,ct,bJ,cu,bK,bL,cv,aH,bM,bN,R,aI,bO int32
var bP,aJ,aK,aL,bQ,aM,aN,cw,bR,bS,cx,aO,S,cy,bT,aP int32
var bU,aQ,aR,bV,aS,aT,cz,bW,cA,aU,T,aV,cB,cC,bX,cD int32
var cE,aW,bY,aX int32
_=cl
j=0
bZ=m.G0
b=bZ-1312
m.G0=b
Z= *_i32(a,uint32(l0)+uint32(_consts[92]))
a5=int32(*_u8(a,uint32(Z)+56))
if a5!=2{goto o
}
b0= *_i32(a,uint32(l0)+uint32(_consts[93]))
if b0==1{goto p
}
b3=int32(*_u8(a,uint32(l0)+uint32(_consts[94])))
if b3==1{goto q
}
b5= *_i32(a,uint32(l0)+uint32(_consts[95]))
if b5==0{goto c
}
b6= *_i32(a,uint32(l0)+uint32(_consts[96]))
if b6!=0{goto c
}
b7=0
*_u16(a,uint32(l1)+3)=uint16(b7)
a:m.G0=b+1312
return
o:a6=base.B2i32(a5!=0)
*_u8(a,uint32(l1)+3)=uint8(a6)
*_u8(a,uint32(l1)+4)=uint8(a6)
goto a
p:a7=1
*_u8(a,uint32(l1)+3)=uint8(a7)
b1=int32(*_u8(a,uint32(l0)+uint32(_consts[94])))
if b1==a7{goto r
}
a8=1
s: *_u8(a,uint32(l1)+4)=uint8(a8)
*_i64(a,uint32(l0)+uint32(_consts[97]))=4294967297
goto a
r:b2= *_i32(a,uint32(l0)+uint32(_consts[98]))
a8=base.B2i32(b2!=0)
goto s
q:b4=0
*_u16(a,uint32(l1)+3)=uint16(b4)
goto a
c:b8= *_i32(a,uint32(l0)+uint32(_consts[99]))
if b8==2{goto t
}
u= *_i32(a,uint32(l0)+uint32(_consts[100]))
Q= *_i32(a,uint32(u)+32)
ct= *_i32(a,uint32(u)+140)
bJ=ct&8
cu= *_i32(a,uint32(Z)+72)
bK= *_i32(a,uint32(u)+8)
bL= *_i32(a,uint32(u))
cv= *_i32(a,uint32(u)+40)
aH=cv
Y=j
z=j
bM=0
u:bN=bM+16
if bN<=bK{goto v
}
a4=Y*2560
C=base.I64_extend_i32_s(bK)*base.I64_extend_i32_s(bL)
aW=base.B2i32(C<a4)
*_u8(a,uint32(l1)+3)=uint8(aW)
*_i32(a,uint32(l0)+uint32(_consts[97]))=aW
bY=aW&base.B2i32(C<z*3072)
*_u8(a,uint32(l1)+4)=uint8(bY)
if bY!=0{aX=1
goto d
}
if a4<=C<<2{aX=0
goto d
}
aX=base.B2i32(C<z*7680)
d: *_i32(a,uint32(l0)+uint32(_consts[101]))=aX
goto a
t:aa= *_i32(a,uint32(l0)+uint32(_consts[102]))
if aa!=0{goto w
}
a9=16
x:ba=l0+86288
b9= *_i32(a,uint32(Z)+72)
bb=8
k= *_i32(a,uint32(l0)+uint32(_consts[100]))
D= *_i32(a,uint32(k)+32)
ca= *_i32(a,uint32(k)+140)
ab=ca&bb
bc= *_i32(a,uint32(k)+8)
bd= *_i32(a,uint32(k))
cb= *_i32(a,uint32(k)+40)
E=0
U=j
V=j
W=j
y:be=E+16
if bc<be{goto z
}
if aa!=0{goto A
}
bg=0
B:f=U
g=V
h=W
F=bg
C:if bd<F+16{goto D
}
ae=F+(cb+E*D)
if ab==0{l=D
n=ae
goto e
}
bh=b+288
af=bh
ag=0
ah=ae<<1
E:bi=16
if ag==bi{l=bi
n=bh
goto e
}
G=0
ai=ah
F:if G==16{goto G
}
cc=int32(*_u16(a,uint32(ai)))
cd=int32(uint32(cc)>>(uint(b9-bb)%32))
*_u8(a,uint32(G+af))=uint8(cd)
G=G+1
ai=ai+2
goto F
w:a9=32
goto x
z:X=base.I64_extend_i32_u(base.B2i32(aa!=0))
aY=W<<(uint(X)%64)
aZ=base.I64_div_s(V<<(uint(X)%64),int64(16))
v=base.I64_extend_i32_s(bc)*base.I64_extend_i32_s(bd)
ac=base.B2i32(v<(aY-aZ)*2560)
*_u8(a,uint32(l1)+3)=uint8(ac)
*_i32(a,uint32(l0)+uint32(_consts[97]))=ac
a0=U<<(uint(X)%64)
bf=ac&base.B2i32(v<(a0-aZ)*3072)
*_u8(a,uint32(l1)+4)=uint8(bf)
if bf!=0{ad=1
goto f
}
if aY*3840<=v<<2{ad=0
goto f
}
ad=base.B2i32(v<a0*7680)
f: *_i32(a,uint32(l0)+uint32(_consts[101]))=ad
goto a
A:bg=E&16
goto B
D:E=be
U=f
V=g
W=h
goto y
e:bj=b+28
H=0
ce=m.G0
bk=256
I=ce-bk
m.G0=I
base.MemoryFill(m,I,H,bk)
*_i32(a,uint32(bj))=H
aj=n
J=H
bl=H
H:if J==16{goto g
}
ak=16
al=aj
o=bl
I:if ak!=0{goto J
}
aj=aj+l
J=J+1
bl=o
goto H
G:af=af+16
ag=ag+1
ah=ah+D<<1
goto E
K:am= *_i32(a,uint32(b)+28)
if am<2{goto h
}
if base.B2i32(16<=J)==0{goto h
}
*_i32(a,uint32(b)+8)=ae
*_i32(a,uint32(b)+24)=D
if uint32(am)<=4{goto L
}
an=b+32
p=0
cj=m.G0
br=1024
K=cj-br
m.G0=K
base.MemoryFill(m,K,p,br)
ao=n
ap=p
aq=p
bs=p
M:if aq!=16{goto N
}
m.G0=K+1024
d=ap&255
au=an
av=n
aw=p
O:by=16
if aw==by{goto P
}
ax=by
ay=au
az=av
Q:if ax!=0{goto R
}
au=au+16
av=av+l
aw=aw+1
goto O
S:m.G0=I+256
goto K
g:goto S
J:cf=int32(*_u8(a,uint32(al)))
bm=I+cf
cg=int32(*_u8(a,uint32(bm)))
if cg!=0{goto T
}
bn=1
*_u8(a,uint32(bm))=uint8(bn)
bo=o+bn
*_i32(a,uint32(bj))=bo
if 40<=o{goto g
}
bp=bo
U:bq=1
ak=ak-bq
al=al+bq
o=bp
goto I
T:bp=o
goto U
b:f=w
g=x
h=y
F=F+a9
goto C
h:w=f
x=g+base.I64_extend_i32_u(base.B2i32(40<am))
y=h
goto b
L:ch=Fn27556(m,l0,ba,b+8,6,0,ab)
a=m.M
ci=m.ExcPending
if ci==0{w=f+base.I64_extend_i32_u(base.B2i32(5<ch))
x=g
y=h+1
goto b
}
i:return
N:ar=ao
as=16
at=ap
i=bs
V:if as==0{ao=ao+l
ap=at
aq=aq+1
bs=i
goto M
}
bt=int32(*_u8(a,uint32(ar)))
bu=K+bt<<2
ck= *_i32(a,uint32(bu))
q=ck+1
*_i32(a,uint32(bu))=q
cl=base.B2i32(uint32(i)<uint32(q))
if uint32(i)<uint32(q){goto W
}
bv=i
X:if uint32(i)<uint32(q){goto Y
}
bw=at
Z:bx=1
ar=ar+bx
as=as-bx
at=bw
i=bv
goto V
W:bv=q
goto X
Y:bw=bt
goto Z
P:r=an-17
s=b+47
e=0
aB=n
L=an
aa:if e!=16{goto ab
}
bB=b+28
N=0
co=m.G0
bC=256
O=co-bC
m.G0=O
base.MemoryFill(m,O,N,bC)
*_i32(a,uint32(bB))=N
aE=b+32
P=N
bD=N
ac:if P==16{goto j
}
aF=16
aG=aE
t=bD
ad:if aF!=0{goto ae
}
aE=aE+16
P=P+1
bD=t
goto ac
R:cm=int32(*_u8(a,uint32(az)))
*_u8(a,uint32(ay))=uint8(cm)
aA=1
ax=ax-aA
ay=ay+aA
az=az+aA
goto Q
af:aD=16
r=r+aD
s=s+aD
e=e+1
aB=aB+l
L=L+aD
goto aa
ab:bz=base.B2i32(e==15)
bA=0
c=bA
ag:if c==16{goto af
}
cn=int32(*_u8(a,uint32(c+aB)))
if cn!=d{goto k
}
if e!=0{goto ah
}
ai:if bz==0{goto aj
}
ak:if c!=0{goto al
}
am:aC=base.B2i32(c==15)
if aC==0{goto an
}
ao:if e==0{goto l
}
if c==0{goto l
}
*_u8(a,uint32(r+c))=uint8(d)
l:if aC|base.B2i32(e==bA)==0{goto ap
}
aq:if e==15{goto m
}
if c==0{goto m
}
*_u8(a,uint32(s+c))=uint8(d)
m:if bz|aC!=0{goto k
}
*_u8(a,uint32(s+c+2))=uint8(d)
k:c=c+1
goto ag
ah: *_u8(a,uint32(r+c+1))=uint8(d)
goto ai
aj: *_u8(a,uint32(s+c+1))=uint8(d)
goto ak
al: *_u8(a,uint32(c+L-1))=uint8(d)
goto am
an: *_u8(a,uint32(c+L+1))=uint8(d)
goto ao
ap: *_u8(a,uint32(r+c+2))=uint8(d)
goto aq
ar:if base.B2i32(16<=P)==0{w=f
x=g
y=h
goto b
}
cr=Fn27556(m,l0,ba,b+8,6,0,ab)
a=m.M
cs=m.ExcPending
if cs!=0{goto i
}
a1=base.I64_extend_i32_u(base.B2i32(5<cr))
w=f+a1
x=g
y=h+a1
goto b
as:m.G0=O+256
goto ar
j:goto as
ae:cp=int32(*_u8(a,uint32(aG)))
bE=O+cp
cq=int32(*_u8(a,uint32(bE)))
if cq!=0{goto at
}
bF=1
*_u8(a,uint32(bE))=uint8(bF)
bG=t+bF
*_i32(a,uint32(bB))=bG
if 6<=t{goto j
}
bH=bG
au:bI=1
aF=aF-bI
aG=aG+bI
t=bH
goto ad
at:bH=t
goto au
av:aH=aH+Q<<4
Y=A
z=B
bM=bN
goto u
v:R=16
A=Y
B=z
aw:if bL<R{goto av
}
aI=R+aH-16
if bJ!=0{goto ax
}
bT=16
aP=b+288
bU=0
base.MemoryFill(m,aP,bU,int32(1024))
aQ=aI
aR=bU
ay:if aR==bT{goto az
}
aS=bT
aT=aQ
aA:if aS!=0{goto aB
}
aQ=aQ+Q
aR=aR+1
goto ay
n:cC= *_i32(a,uint32(b)+8)
bX=2
if uint32(cC-bX)<=uint32(bX){goto aC
}
a2=A
a3=B
aD:R=R+16
A=a2
B=a3
goto aw
ax:bO=16
bP=0
aJ=b+288
base.MemoryFill(m,aJ,bP,int32(1024))
aK=bP
aL=aI<<1
aE:if aK==bO{goto aF
}
aM=aL
aN=bO
aG:if aN!=0{goto aH
}
aK=aK+1
aL=aL+Q<<1
goto aE
aI:aO=bQ
S=bQ
aJ:if base.B2i32(S==1024)==0{goto aK
}
*_i32(a,uint32(b+8))=aO
goto n
aF:bQ=0
goto aI
aH:cw=int32(*_u16(a,uint32(aM)))
bR=int32(uint32(cw)>>(uint(cu-8)%32))
if 255<uint32(bR){goto aL
}
bS=aJ+bR<<2
cx= *_i32(a,uint32(bS))
*_i32(a,uint32(bS))=cx+1
aL:aM=aM+2
aN=aN-1
goto aG
aK:cy= *_i32(a,uint32(S+aJ))
aO=aO+base.B2i32(cy!=0)
S=S+4
goto aJ
aM:T=bV
aV=bV
aN:if base.B2i32(T==1024)==0{goto aO
}
*_i32(a,uint32(b+8))=aV
goto n
az:bV=0
goto aM
aB:cz=int32(*_u8(a,uint32(aT)))
bW=aP+cz<<2
cA= *_i32(a,uint32(bW))
aU=1
*_i32(a,uint32(bW))=cA+aU
aS=aS-aU
aT=aT+aU
goto aA
aO:cB= *_i32(a,uint32(T+aP))
T=T+4
aV=aV+base.B2i32(cB!=0)
goto aN
aC: *_i32(a,uint32(b)+32)=aI
*_i32(a,uint32(b)+48)=Q
cD=Fn27556(m,l0,l0+86288,b+32,6,0,bJ)
a=m.M
cE=m.ExcPending
if cE!=0{goto i
}
a2=A+1
a3=B+base.I64_extend_i32_u(base.B2i32(cD!=0))
goto aD
}
func Fn29492(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var K,aA,u,B,v,aB,L,bQ,bR,aC,ab,aD,bS,bT,bU,bV int32
var bW,bX,bY,bZ,b0,b1,b2,b3,b4,b5,N,w,h,O,aE,x int32
var C,aF,b6,b7,b8,b9,ca,cb,cc,cd,aG,ce,cf,aH,cg,ch int32
var ci,cj,ck,cl,P,cm,aI,aJ,D,aK,cn,co,cp,cq,cr,cs int32
var ct,cu,aL,cv,cw,aM,cx,cy,cz,cA,cB,cC,ac,ad,E,F int32
var aN,cD,cE,cF,cG,cH,cI,cJ,cK,aO,cL,cM,aP,cN,cO,cP int32
var cQ,cR,cS,aQ,aR,k,cT,cU,cV,cW,cX,ae,e,af,Q,aS int32
var cY,aT,p,G,cZ,aU,aV,ag,c0,aW,c1,c2,aX,R,aY,ah int32
var S,c3,aZ,ai,a0,aj,ak,c4,t,al,a1,a2,a3,a4,a5,T int32
var c5,a6,a7,am,a8,a9,ba,an,bb,i,b,j,c6,c7,c8,c9 int32
var da,db,bc,bd,be,c,q,r,bf,ao,dc,dd,bg,bh,H,de int32
var ap,y,df,dg,dh,di,dj,dk,dl,dm,aq,ar,bi,U,f,dn int32
var do,dp,V,dq,dr,ds,dt,du,dv,dw,dx,n,l,bj,d,as int32
var dy,dz,dA,bk,dB,bl,dC,dD,bm,dE,bn,bo,dF,bp,g,bq int32
var dG,at,dH,dI,I,dJ,au,dK,br,dL,W,z,bs,dM,dN,dO int32
var bt,bu,bv,bw,X,bx,by,bz,bA,av int32
var dP,dQ,dR,dS,dT,dU,dV,Y,Z,bB,dW,dX,dY,dZ,aa,d0 int64
var bC,d1,bD,bE,d2,d3,d4 int64
var d5,d6,bF,d7,J,bG,aw,bH,o,d8,bI,d9,ea,bJ,eb,ec float64
var bK,ed,ax,bL,s,bM,ee,bN,bO,A,bP,ay,az float64
_,_,_=bQ,cm,db
K=0
aA=7
u=2
dP=base.I64_div_u_s(base.I64_extend_i32_s(l1)<<9,base.I64_extend_i32_s(((l5+aA)>>(uint(u)%32)+u)>>(uint(u)%32)*(((l4+aA)>>(uint(u)%32)+u)>>(uint(u)%32))))
B=0
v= *_i32(a,uint32(l0))
aB=int32(*_u8(a,uint32(l0)+uint32(_consts[103])))
L= *_i32(a,uint32(v+aB<<2)+uint32(_consts[104]))
bQ=base.B2i32(B<L)
bR=int32(*_u8(a,uint32(l0)+uint32(_consts[105])))
if bR==B{goto u
}
if B<L{goto v
}
ab=v+45208
w:d6= *_f64(a,uint32(ab))
if B<L{goto x
}
aD=v+45224
y:bF= *_f64(a,uint32(aD))
bS=Fn27238(m,l0)
a=m.M
if bS!=0{goto z
}
bV=int32(*_u8(a,uint32(l0)+uint32(_consts[107])))
if bV==0{goto A
}
B:bX= *_i32(a,uint32(l0)+uint32(_consts[109]))
if bX!=0{goto h
}
bY= *_i32(a,uint32(v)+uint32(_consts[110]))
if bY!=0{goto h
}
bZ= *_i32(a,uint32(l0)+uint32(_consts[111]))
if bZ!=1{J=bF
goto f
}
b0= *_i32(a,uint32(l0)+uint32(_consts[112]))
if 20<uint32(b0){J=bF
goto f
}
h:J=d6
f:bG=float64(50)
b1= *_i32(a,uint32(l0)+uint32(_consts[113]))
b2= *_i32(a,uint32(l0)+uint32(_consts[114]))
aw=base.F64_mul(J,base.F64_div(base.F64_convert_i32_s(b1*b2),base.F64_convert_i32_s(l4*l5)))
if base.F64_gt(aw,bG)!=0{goto C
}
bH=aw
D:if base.F64_lt(aw,float64(0.005))!=0{goto E
}
o=bH
F:b3=int32(*_u8(a,uint32(l0)+uint32(_consts[115])))
if b3==3{goto G
}
N=K
H:w=base.I32_wrap_i64(dP)
h=l2
O=l3
I:if h<O{goto J
}
if N!=0{goto K
}
cA=int32(*_u8(a,uint32(l0)+uint32(_consts[105])))
cB= *_i32(a,uint32(l0)+uint32(_consts[116]))
cC=Fn29486(m,l0,cA,h,o,cB)
a=m.M
ac=cC
L:if h==l2{k=h
goto n
}
if w<ac{goto M
}
ad=w-ac
N:if ad==2147483647{k=h
goto n
}
E=h-1
if N!=0{goto O
}
cQ=int32(*_u8(a,uint32(l0)+uint32(_consts[105])))
cR= *_i32(a,uint32(l0)+uint32(_consts[116]))
cS=Fn29486(m,l0,cQ,E,o,cR)
a=m.M
aQ=cS
P:if aQ-w<ad{goto Q
}
aR=h
R:k=aR
n:cT= *_i32(a,uint32(l0)+uint32(_consts[111]))
if cT!=1{av=k
goto o
}
cU= *_i32(a,uint32(l0)+uint32(_consts[117]))
if cU!=0{goto S
}
cV= *_i32(a,uint32(l0))
cW= *_i32(a,uint32(cV)+uint32(_consts[118]))
if cW==0{goto T
}
cX=int32(*_u8(a,uint32(l0)+uint32(_consts[94])))
ae=base.B2i32(cX==1)
p:if ae==0{av=k
goto o
}
e= *_i32(a,uint32(l0))
af=20
Q= *_i32(a,uint32(l0)+uint32(_consts[119]))
if Q!= -1{p=af
G=K
goto i
}
dQ= *_i64(a,uint32(l0)+uint32(_consts[120]))
if uint64(dQ)<1001{p=af
G=K
goto i
}
dR= *_i64(a,uint32(e)+uint32(_consts[121]))
dS= *_i64(a,uint32(e)+uint32(_consts[122]))
if dS>>1<=dR{p=af
G=K
goto i
}
aS= *_i32(a,uint32(l0)+uint32(_consts[123]))
cY=base.B2i32(4<aS)
if 4<aS{goto U
}
aT=20
V:p=aT
G=cY
i:cZ= *_i32(a,uint32(l0)+uint32(_consts[124]))
aU= *_i32(a,uint32(l0)+uint32(_consts[125]))
aV=int32(*_u8(a,uint32(l0)+uint32(_consts[115])))
if aV!=3{goto q
}
ag= *_i32(a,uint32(l0)+uint32(_consts[126]))
c0= *_i32(a,uint32(ag)+104)
if c0==0{goto q
}
aW= *_i32(a,uint32(l0)+uint32(_consts[101]))
if aW!=0{goto W
}
X:aX=1
R= *_i32(a,uint32(l0)+uint32(_consts[127]))
aY=base.I32_div_s(R,int32(8))
if aY<=aX{goto Y
}
ah=aY
Z:if 16<=ah{goto aa
}
S=ah
ab:if aW==0{i=S
b=R
j=p
goto e
}
c3= *_i32(a,uint32(e)+uint32(_consts[110]))
if c3==0{t=S
al=R
goto r
}
i=S
b=R
j=p
e:c6= *_i32(a,uint32(l0)+uint32(_consts[128]))
if c6!=1{c=k
q=i
r=j
goto d
}
c7= *_i32(a,uint32(l0)+uint32(_consts[129]))
if c7==0{c=k
q=i
r=j
goto d
}
dV= *_i64(a,uint32(l0)+uint32(_consts[120]))
if dV!=0{c=k
q=i
r=j
goto d
}
c8= *_i32(a,uint32(l0)+uint32(_consts[130]))
if c8==0{c=k
q=i
r=j
goto d
}
if aV!=3{c=k
q=i
r=j
goto d
}
Y= *_i64(a,uint32(e)+uint32(_consts[121]))
Z= *_i64(a,uint32(e)+uint32(_consts[122]))
if Y<=Z>>1{c=k
q=i
r=j
goto d
}
c9= *_i32(a,uint32(l0)+uint32(_consts[126]))
da= *_i32(a,uint32(c9)+112)
if da<5{c=k
q=i
r=j
goto d
}
db=base.B2i32(Z<Y)
if Z<Y{goto ac
}
bc= -16
ad:if Q==1{goto ae
}
bd=0
af:if Z<Y{goto ag
}
be=32
ah:c=bd+k
q=be
r=4
d:bf=0
ao= *_i32(a,uint32(l0)+uint32(_consts[131]))
if ao==bf{H=bf
goto s
}
dc= *_i32(a,uint32(ao)+264)
if dc!=l4{H=1
goto s
}
dd= *_i32(a,uint32(ao)+268)
bg=aU-cZ
bh=bg>>31
H=base.B2i32(l5!=dd)|base.F64_gt(base.F64_convert_i32_u(bg^bh-bh),base.F64_mul(base.F64_convert_i32_s(aU),float64(0.1)))
s:de=int32(*_u8(a,uint32(l0)+uint32(_consts[105])))
if de&253==0{d=c
goto a
}
ap= *_i32(a,uint32(l0)+uint32(_consts[123]))
if ap<2{d=c
goto a
}
if b<=0{d=c
goto a
}
y= *_i32(a,uint32(l0)+uint32(_consts[132]))
if y<=0{d=c
goto a
}
df= *_i32(a,uint32(e)+uint32(_consts[110]))
if df!=0{goto ai
}
if H!=0{d=c
goto a
}
aj:di= *_i32(a,uint32(l0)+uint32(_consts[133]))
if di!=0{d=c
goto a
}
dj= *_i32(a,uint32(l0)+uint32(_consts[112]))
if dj!=0{goto ak
}
al:dm= *_i32(a,uint32(l0)+uint32(_consts[134]))
if G|(base.B2i32(b==y)|base.B2i32(dm*Q!= -1))!=0{f=c
goto t
}
if uint32(b)<uint32(y){goto am
}
aq=y
an:if uint32(y)<uint32(b){goto ao
}
ar=y
ap:if c<ar{goto aq
}
bi=ar
ar:if c<aq{goto as
}
U=bi
at:if Q!= -1{goto j
}
if c<=U{goto j
}
if uint32(ap)<11{goto j
}
f=(c+U)>>1
t:dn= *_i32(a,uint32(l0)+uint32(_consts[129]))
if dn==0{n=f
l=b
goto c
}
bB= *_i64(a,uint32(l0)+uint32(_consts[135]))
if bB==0{n=f
l=b
goto c
}
if uint32(ap)<11{n=f
l=b
goto c
}
dW= *_i64(a,uint32(l0)+uint32(_consts[120]))
if dW==0{n=f
l=b
goto c
}
dX= *_i64(a,uint32(l0)+uint32(_consts[136]))
ax=base.F64_add(base.F64_div(base.F64_convert_i64_u(dX),base.F64_convert_i64_u(bB)),float64(-1))
if base.F64_lt(ax,float64(0))==0{goto k
}
dY= *_i64(a,uint32(e)+uint32(_consts[121]))
dZ= *_i64(a,uint32(e)+uint32(_consts[122]))
if dY<=dZ>>2{goto k
}
do= *_i32(a,uint32(l0)+uint32(_consts[137]))
if f<=do>>1{goto k
}
dp= *_i32(a,uint32(l0)+uint32(_consts[92]))
V= *_i32(a,uint32(dp)+72)
bL=base.F64_mul(ax,float64(4))
s=base.F64_abs(bL)
aa=base.I64_reinterpret_f64(s)
if 4603122931675955200<=uint64(aa){goto au
}
if 4598272728187797504<=uint64(aa){goto av
}
if uint64(aa)<4503599627370496{A=s
goto g
}
bO=Fn37876(m,base.F64_mul(s,float64(-2)))
a=m.M
A=base.F64_div(base.F64_neg(bO),base.F64_add(bO,float64(2)))
g:if base.I64_reinterpret_f64(bL)<0{goto aw
}
bP=A
ax:switch V-8{case 0:ay=float64(0.25)
goto l
default:az=float64(-1)
case 2:goto ay
case 4:goto az
}
aA:dr= *_i32(a,uint32(l0)+uint32(_consts[138]))
ds= *_i32(a,uint32(l0)+uint32(_consts[137]))
dt=Fn29508(m,az,V,dr,ds)
a=m.M
du= *_i32(a,uint32(l0)+uint32(_consts[138]))
dv= *_i32(a,uint32(l0)+uint32(_consts[137]))
dw=Fn29508(m,base.F64_mul(az,base.F64_add(base.F64_mul(bP,float64(0.5)),float64(1))),V,du,dv)
a=m.M
dx= *_i32(a,uint32(l0)+uint32(_consts[127]))
n=dw-dt+f
l=dx
c:if q<l-n{goto aB
}
if r<n-l{goto aC
}
bj=n
aD:d=bj
a:as= *_i32(a,uint32(l0)+uint32(_consts[139]))
if as<2{g=d
goto b
}
dy= *_i32(a,uint32(l0)+uint32(_consts[140]))
if(base.B2i32(dy!=0)|H)&1!=0{g=d
goto b
}
dz= *_i32(a,uint32(l0)+uint32(_consts[133]))
if dz!=0{g=d
goto b
}
dA=int32(*_u8(a,uint32(l0)+uint32(_consts[141])))
if dA==3{g=d
goto b
}
bk= *_i32(a,uint32(l0)+uint32(_consts[142]))
if 0<bk{goto aE
}
if bk!=0{g=d
goto b
}
dF=int32(*_u8(a,uint32(l0)+uint32(_consts[105])))
if dF&253==0{g=d
goto b
}
d2= *_i64(a,uint32(e)+uint32(_consts[121]))
d3= *_i64(a,uint32(e)+uint32(_consts[122]))
if d2<=d3>>2{g=d
goto b
}
d4= *_i64(a,uint32(l0)+uint32(_consts[120]))
if 99999<uint64(d4){g=d
goto b
}
if as==2{goto aF
}
bp= -10
aG:g=bp+d
b:bq= *_i32(a,uint32(l0))
dG= *_i32(a,uint32(bq)+uint32(_consts[110]))
if dG!=0{I=g
goto m
}
at= *_i32(a,uint32(l0)+uint32(_consts[131]))
if at==0{I=g
goto m
}
dH= *_i32(a,uint32(at)+264)
dI= *_i32(a,uint32(at)+268)
if base.F64_gt(base.F64_convert_i32_s(l4*l5),base.F64_mul(base.F64_mul(base.F64_convert_i32_s(dH),float64(1.5)),base.F64_convert_i32_s(dI)))==0{I=g
goto m
}
I=(g+l3)>>1
m:dJ=int32(*_u8(a,uint32(bq)+uint32(_consts[143])))
if dJ==1{goto aH
}
X=I
aI:bx= *_i32(a,uint32(l0)+uint32(_consts[138]))
by= *_i32(a,uint32(l0)+uint32(_consts[137]))
if X<by{goto aJ
}
bz=by
aK:if X<bx{goto aL
}
bA=bz
aM:av=bA
o:return av
u:if B<L{goto aN
}
aC=v+45232
aO:d5= *_f64(a,uint32(aC))
J=d5
goto f
aN:aC=l0+384104
goto aO
v:ab=l0+384080
goto w
x:aD=l0+384096
goto y
z:bT=int32(*_u8(a,uint32(v+aB)+256))
bU=int32(*_u8(a,uint32(bT)+uint32(_consts[106])))
d7= *_f64(a,uint32(ab+bU<<3))
J=d7
goto f
A:bW=int32(*_u8(a,uint32(l0)+uint32(_consts[108])))
if bW!=1{goto h
}
goto B
C:bH=bG
goto D
E:o=float64(0.005)
goto F
G:b4= *_i32(a,uint32(l0)+uint32(_consts[126]))
b5= *_i32(a,uint32(b4)+104)
N=base.B2i32(b5!=0)
goto H
J:aE=1
x=(h+O)>>(uint(aE)%32)
if N!=0{goto aP
}
cj=int32(*_u8(a,uint32(l0)+uint32(_consts[105])))
ck= *_i32(a,uint32(l0)+uint32(_consts[116]))
cl=Fn29486(m,l0,cj,x,o,ck)
a=m.M
P=cl
aQ:cm=base.B2i32(w<P)
if w<P{goto aR
}
aI=h
aS:if w<P{goto aT
}
aJ=x
aU:h=aI
O=aJ
goto I
aP:C= *_i32(a,uint32(l0)+uint32(_consts[126]))
aF= *_i32(a,uint32(C)+24)
b6= *_i32(a,uint32(l0)+uint32(_consts[144]))
b7= *_i32(a,uint32(l0)+uint32(_consts[133]))
if b7==0{goto aV
}
ca= *_i32(a,uint32(l0)+uint32(_consts[145]))
cb= *_i32(a,uint32(l0)+uint32(_consts[146]))
cc= *_i32(a,uint32(C))
cd=base.I32_div_s(ca*(cb*cc),int32(100))
aG=cd+aF
aW:d8= *_f64(a,uint32(C)+72)
ce=Fn27553(m,l0,x,d8)
a=m.M
bI=base.F64_div(base.F64_convert_i32_s(aG>>1),base.F64_convert_i32_s(b6<<4))
cf=int32(*_u8(a,uint32(l0)+uint32(_consts[105])))
aH= *_i32(a,uint32(l0)+uint32(_consts[116]))
cg=Fn29486(m,l0,cf,x,o,aH)
a=m.M
ch=int32(*_u8(a,uint32(l0)+uint32(_consts[105])))
ci=Fn29486(m,l0,ch,ce+x,o,aH)
a=m.M
d9=Fn37889(m,base.F64_add(base.F64_mul(base.F64_sub(float64(1),bI),base.F64_convert_i32_s(cg)),base.F64_mul(bI,base.F64_convert_i32_s(ci))))
a=m.M
P=base.I32_trunc_sat_f64_s(d9)
goto aQ
aV:b8= *_i32(a,uint32(C)+32)
b9= *_i32(a,uint32(C)+28)
aG=b8+(b9+aF)
goto aW
aR:aI=x+aE
goto aS
aT:aJ=O
goto aU
K:D= *_i32(a,uint32(l0)+uint32(_consts[126]))
aK= *_i32(a,uint32(D)+24)
cn= *_i32(a,uint32(l0)+uint32(_consts[144]))
co= *_i32(a,uint32(l0)+uint32(_consts[133]))
if co==0{goto aX
}
cr= *_i32(a,uint32(l0)+uint32(_consts[145]))
cs= *_i32(a,uint32(l0)+uint32(_consts[146]))
ct= *_i32(a,uint32(D))
cu=base.I32_div_s(cr*(cs*ct),int32(100))
aL=cu+aK
aY:ea= *_f64(a,uint32(D)+72)
cv=Fn27553(m,l0,h,ea)
a=m.M
bJ=base.F64_div(base.F64_convert_i32_s(aL>>1),base.F64_convert_i32_s(cn<<4))
cw=int32(*_u8(a,uint32(l0)+uint32(_consts[105])))
aM= *_i32(a,uint32(l0)+uint32(_consts[116]))
cx=Fn29486(m,l0,cw,h,o,aM)
a=m.M
cy=int32(*_u8(a,uint32(l0)+uint32(_consts[105])))
cz=Fn29486(m,l0,cy,cv+h,o,aM)
a=m.M
eb=Fn37889(m,base.F64_add(base.F64_mul(base.F64_sub(float64(1),bJ),base.F64_convert_i32_s(cx)),base.F64_mul(bJ,base.F64_convert_i32_s(cz))))
a=m.M
ac=base.I32_trunc_sat_f64_s(eb)
goto L
aX:cp= *_i32(a,uint32(D)+32)
cq= *_i32(a,uint32(D)+28)
aL=cp+(cq+aK)
goto aY
M:ad=2147483647
goto N
O:F= *_i32(a,uint32(l0)+uint32(_consts[126]))
aN= *_i32(a,uint32(F)+24)
cD= *_i32(a,uint32(l0)+uint32(_consts[144]))
cE= *_i32(a,uint32(l0)+uint32(_consts[133]))
if cE==0{goto aZ
}
cH= *_i32(a,uint32(l0)+uint32(_consts[145]))
cI= *_i32(a,uint32(l0)+uint32(_consts[146]))
cJ= *_i32(a,uint32(F))
cK=base.I32_div_s(cH*(cI*cJ),int32(100))
aO=cK+aN
a0:ec= *_f64(a,uint32(F)+72)
cL=Fn27553(m,l0,E,ec)
a=m.M
bK=base.F64_div(base.F64_convert_i32_s(aO>>1),base.F64_convert_i32_s(cD<<4))
cM=int32(*_u8(a,uint32(l0)+uint32(_consts[105])))
aP= *_i32(a,uint32(l0)+uint32(_consts[116]))
cN=Fn29486(m,l0,cM,E,o,aP)
a=m.M
cO=int32(*_u8(a,uint32(l0)+uint32(_consts[105])))
cP=Fn29486(m,l0,cO,cL+E,o,aP)
a=m.M
ed=Fn37889(m,base.F64_add(base.F64_mul(base.F64_sub(float64(1),bK),base.F64_convert_i32_s(cN)),base.F64_mul(bK,base.F64_convert_i32_s(cP))))
a=m.M
aQ=base.I32_trunc_sat_f64_s(ed)
goto P
aZ:cF= *_i32(a,uint32(F)+32)
cG= *_i32(a,uint32(F)+28)
aO=cF+(cG+aN)
goto a0
Q:aR=E
goto R
S:ae=0
goto p
T:ae=1
goto p
U:aT=120
goto V
q:T= *_i32(a,uint32(l0)+uint32(_consts[127]))
c5= *_i32(a,uint32(l0)+uint32(_consts[101]))
if c5!=0{goto a1
}
a9=1
ba=base.I32_div_s(T,int32(8))
if ba<=a9{goto a2
}
an=ba
a3:if 16<=an{goto a4
}
bb=an
a5:i=bb
b=T
j=p
goto e
r:dT= *_i64(a,uint32(e)+uint32(_consts[121]))
dU= *_i64(a,uint32(e)+uint32(_consts[122]))
if dU<dT{goto a6
}
a3=8
if uint32(t)<=uint32(a3){goto a7
}
a4=t
a8:if G!=0{goto a9
}
a5=a4
ba:i=t
b=al
j=a5
goto e
bb:aZ=1
ai= *_i32(a,uint32(l0)+uint32(_consts[127]))
a0=base.I32_div_s(ai,int32(32))
if a0<=aZ{goto bc
}
aj=a0
bd:if 8<=aj{goto be
}
ak=aj
bf:c4= *_i32(a,uint32(e)+uint32(_consts[110]))
if c4!=0{i=ak
b=ai
j=p
goto e
}
t=ak
al=ai
goto r
W:c1= *_i32(a,uint32(ag)+12)
c2= *_i32(a,uint32(ag)+16)
if c2<c1{goto bb
}
goto X
Y:ah=aX
goto Z
aa:S=16
goto ab
bc:aj=aZ
goto bd
be:ak=8
goto bf
a6:a1=4
if uint32(t)<=uint32(a1){goto bg
}
a2=t
bh:i=t
b=al
j=a2
goto e
bg:a2=a1
goto bh
a7:a4=a3
goto a8
a9:a5=p
goto ba
a1:a6=1
a7=base.I32_div_s(T,int32(16))
if a7<=a6{goto bi
}
am=a7
bj:if 8<=am{goto bk
}
a8=am
bl:i=a8
b=T
j=p
goto e
bi:am=a6
goto bj
bk:a8=8
goto bl
a2:an=a9
goto a3
a4:bb=16
goto a5
ac:bc= -32
goto ad
ae:bd=bc
goto af
ag:be=60
goto ah
ai:dg= *_i32(a,uint32(l0)+uint32(_consts[147]))
dh= *_i32(a,uint32(l0)+uint32(_consts[139]))
if(base.B2i32(uint32(dg)<=uint32(dh))|H)&1==0{goto aj
}
d=c
goto a
ak:dk=int32(*_u8(a,uint32(l0)+uint32(_consts[107])))
if dk!=0{d=c
goto a
}
dl=int32(*_u8(a,uint32(l0)+uint32(_consts[108])))
if dl!=0{d=c
goto a
}
goto al
am:aq=b
goto an
ao:ar=b
goto ap
aq:bi=c
goto ar
as:U=aq
goto at
j:f=U
goto t
k:if b<=f{n=f
l=b
goto c
}
if base.F64_gt(ax,float64(0.1))==0{n=f
l=b
goto c
}
d0= *_i64(a,uint32(e)+uint32(_consts[121]))
bC= *_i64(a,uint32(e)+uint32(_consts[148]))
d1= *_i64(a,uint32(e)+uint32(_consts[122]))
bD=d1<<1
if bC<bD{goto bm
}
bE=bD
bn:if bE<=d0{n=f
l=b
goto c
}
n=(f*3+b)>>2
l=b
goto c
au:if!(4626322721511309312<=uint64(aa)){bM=float64(2)
ee=Fn37876(m,base.F64_add(s,s))
a=m.M
A=base.F64_sub(float64(1),base.F64_div(bM,base.F64_add(ee,bM)))
goto g
}
A=base.F64_add(base.F64_div(math.Float64frombits(uint64(0x8000000000000000)),s),float64(1))
goto g
av:bN=Fn37876(m,base.F64_add(s,s))
a=m.M
A=base.F64_div(bN,base.F64_add(bN,float64(2)))
goto g
aw:bP=base.F64_neg(A)
goto ax
l:dq=Fn27029(m,f,0,V)
a=m.M
az=base.F64_mul(ay,base.F64_convert_i32_s(dq))
goto aA
az:ay=float64(0.015625)
goto l
ay:ay=float64(0.0625)
goto l
bm:bE=bC
goto bn
aB:d=l-q
goto a
aC:bj=l+r
goto aD
aE:dB= *_i32(a,uint32(l0)+uint32(_consts[125]))
bl= *_i32(a,uint32(l0)+uint32(_consts[149]))
dC= *_i32(a,uint32(bl)+524)
if dC<=dB{g=d
goto b
}
dD= *_i32(a,uint32(l0)+uint32(_consts[123]))
if dD<as{goto bo
}
bm=9364
bp:dE= *_i32(a,uint32(bl+bm))
bn=dE-4
if bn<d{goto bq
}
bo=bn
br:g=bo
goto b
bo:bm=9360
goto bp
bq:bo=d
goto br
aF:bp= -4
goto aG
aH:au= *_i32(a,uint32(l0))
dK= *_i32(a,uint32(au)+uint32(_consts[110]))
if dK!=0{goto bs
}
br=243760
bt:dL= *_i32(a,uint32(l0+br))
W=0
z=2147483647
bu:if base.B2i32(W==28)==0{goto bv
}
if 20<=z{goto bw
}
bw=z
bx:X=I-bw
goto aI
bs:br=590000
goto bt
bv:bs=W+au
dM= *_i32(a,uint32(bs)+uint32(_consts[150]))
if dM!=0{goto by
}
bv=z
bz:W=W+4
z=bv
goto bu
by:dN= *_i32(a,uint32(bs)+uint32(_consts[151]))
dO= *_i32(a,uint32(au+80348+dN<<2))
bt=dL+1-dO
if bt<z{goto bA
}
bu=z
bB:bv=bu
goto bz
bA:bu=bt
goto bB
bw:bw=20
goto bx
aJ:bz=X
goto aK
aL:bA=bx
goto aM
}
func Fn29852(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var O,f,c,cu,ag,ah,aJ,aK,aL,P,aM,cv,Q,aN,aO,ai int32
var j,R,r,aj,aP,aQ,aR,s,cw,cx,cy,aS,aT,aU,cz,cA int32
var aV,aW,aX,aY,aZ,a0,a1,a2,S,ak,al,a3,T,cB,am,an int32
var a4,a5,ao,a6,a7,p,ap,a8,a9,aq,U,ba,bb,bc,cC,cD int32
var cE,ar,bd,be,t,V,cF,u,bf,bg,as,v,at,au,bh,cG int32
var bi,cH,cI,av,cJ,w,x,bj,bk,bl,e,bm,bn,k,h,cK int32
var cL,cM,bo,cN,cO,cP,cQ,bp,cR,cS,bq,br,i,g,bs,bt int32
var q,cT,b,cU,cV,bu,bv,cW,bw,aw,cX,y,z,ax,bx,W int32
var X,by,cY,bz,bA,bB,A,cZ,bC,ay,c0,B,C,az,bD,Y int32
var Z,bE,c1,bF,bG,bH,D,c2,bI,aA,c3,E,F,aB,bJ,aa int32
var ab,bK,c4,bL,bM,bN,G,c5,bO,aC,c6,H,I,aD,bP,ac int32
var ad,bQ,c7,bR,bS,bT,J,c8,bU,aE,c9,K,L,aF,bV,ae int32
var af,bW,da,bX,bY,bZ,N,db,b0,n,b1,dc,dd,de,o,df int32
var dg,dh,aG,di,d int32
var aH,aI,b2,dj,b3,dk,b4,dl,b5,dm,b6,dn,b7,do,b8,dp int64
var l,b9,ca,cb,dq,cc,cd,ce,cf,dr,cg,ch,ci,cj,ds,ck int64
var cl,cm,cn,dt,co,cp,cq,cr,du,cs,dv,dw,dx,ct int64
O=0
f=m.G0
c=f+ -64
m.G0=c
*_i32(a,uint32(c)+56)=l1
*_i32(a,uint32(c)+60)=l0
if l7!=0{goto t
}
ag=0
u:if l0==0{goto v
}
if uint32(l1)<12{goto w
}
*_i32(a,uint32(c)+44)=0
aH=0
*_i64(a,uint32(c)+36)=aH
*_i64(a,uint32(c)+28)=aH
*_i64(a,uint32(c)+20)=aH
*_i32(a,uint32(c)+16)=l1
*_i32(a,uint32(c)+12)=l0
ah= *_i32(a,uint32(l0))
aJ=8
aK=int32(uint32((ah^base.I32_rotr(ah,int32(16)))&-16711936)>>(uint(aJ)%32))^base.I32_rotr(ah,aJ)
aL=1380533830
P=base.B2i32(uint32(aL)<uint32(aK))-base.B2i32(uint32(aK)<uint32(aL))
if P!=0{j=l0
R=l1
r=O
goto o
}
aM=3
cv= *_i32(a,uint32(l0)+8)
if cv!=1346520407{d=aM
goto a
}
Q= *_i32(a,uint32(l0)+4)
if uint32(Q+9)<21{d=aM
goto a
}
if ag==0{goto p
}
if uint32(Q)<=uint32(l1-8){goto p
}
d=7
a:m.G0=c- -64
return d
t:cu= *_i32(a,uint32(l7)+8)
ag=cu
goto u
v:d=7
goto a
w:d=7
goto a
o:aj= *_i32(a,uint32(j))
aP=8
aQ=int32(uint32((aj^base.I32_rotr(aj,int32(16)))&-16711936)>>(uint(aP)%32))^base.I32_rotr(aj,aP)
aR=1448097880
s=base.B2i32(uint32(aR)<uint32(aQ))-base.B2i32(uint32(aQ)<uint32(aR))
if s!=0{goto x
}
cw= *_i32(a,uint32(j)+4)
if cw!=10{goto y
}
if uint32(R)<18{d=7
goto a
}
cx=int32(*_u16(a,uint32(j)+12))
cy=int32(*_u8(a,uint32(j)+14))
aS=16
aT=1
aU=cx|cy<<(uint(aS)%32)+aT
cz=int32(*_u16(a,uint32(j)+15))
cA=int32(*_u8(a,uint32(j)+17))
aV=cz|cA<<(uint(aS)%32)+aT
if int64(uint64(base.I64_extend_i32_u(aU)*base.I64_extend_i32_u(aV))>>32)!=0{goto z
}
aW=18
aX=j+aW
*_i32(a,uint32(c)+60)=aX
aY=R-aW
*_i32(a,uint32(c)+56)=aY
if P!=0{d=3
goto a
}
aZ= *_i32(a,uint32(j+8))
a0=aZ
a1=aY
a2=aX
S=int32(uint32(aZ&2)>>1)
ak=aU
al=aV
A:if l4!=0{goto B
}
C: *_i32(a,uint32(l5))=S
if l6!=0{goto D
}
E: *_i32(a,uint32(c)+48)=al
*_i32(a,uint32(c)+52)=ak
if base.B2i32(l7==0)&S!=0{goto l
}
if uint32(a1)<4{o=7
goto e
}
a3=f+ -4
T=f+ -8
if P|s!=0{goto F
}
G:am=f+ -8
an= *_i32(a,uint32(am))
a4=f+ -32
a5=0
*_i32(a,uint32(a4))=a5
ao=f+ -4
a6= *_i32(a,uint32(ao))
a7=f+ -36
*_i32(a,uint32(a7))=a5
*_i32(a,uint32(am))=an
*_i32(a,uint32(ao))=a6
if uint32(an)<8{V=7
goto q
}
p=a6
ap=an
a8=22
H:a9=3
aq= *_i32(a,uint32(p)+4)
if 4294967286<uint32(aq){t=a9
goto f
}
U=(aq+9)& -2
ba=U+a8
if uint32(r)<uint32(ba){goto I
}
bb=0
J:if bb!=0{t=a9
goto f
}
bc=0
cC= *_i32(a,uint32(p))
if cC==540561494{t=bc
goto f
}
cD= *_i32(a,uint32(p))
if cD==1278758998{t=bc
goto f
}
if uint32(ap)<uint32(U){V=7
goto q
}
cE= *_i32(a,uint32(p))
if cE==1213221953{goto K
}
L:ar=ap-U
*_i32(a,uint32(am))=ar
bd=p+U
*_i32(a,uint32(ao))=bd
be=7
if uint32(be)<uint32(ar){p=bd
ap=ar
a8=ba
goto H
}
t=be
f:V=t
q:if V!=0{o=V
goto e
}
cF= *_i32(a,uint32(c)+40)
u=cF
m:bf=f+ -28
bg=f+ -20
as= *_i32(a,uint32(T))
if uint32(as)<8{w=7
goto n
}
v= *_i32(a,uint32(a3))
at= *_i32(a,uint32(v))
if base.B2i32(at!=540561494)&base.B2i32(at!=1278758998)==0{goto M
}
bi=0
if uint32(as)<5{av=bi
goto r
}
cH=int32(*_u8(a,uint32(v)))
if cH!=47{av=bi
goto r
}
cI=int32(*_u8(a,uint32(v)+4))
av=base.B2i32(uint32(cI)<32)
r: *_i32(a,uint32(bg))=av
cJ= *_i32(a,uint32(T))
*_i32(a,uint32(bf))=cJ
N:w=0
n:if w!=0{o=w
goto e
}
x=3
bj= *_i32(a,uint32(c)+36)
if 4294967286<uint32(bj){d=x
goto a
}
bk= *_i32(a,uint32(c)+44)
if l6==0{goto s
}
if S!=0{goto s
}
if bk!=0{goto O
}
bl=1
P: *_i32(a,uint32(l6))=bl
s:e= *_i32(a,uint32(c)+56)
if bk==0{goto Q
}
if uint32(e)<5{o=7
goto e
}
g= *_i32(a,uint32(c)+60)
bs=f+ -12
bt=f+ -16
q=0
cT=m.G0
b=cT-32
m.G0=b
if g==q{n=q
goto d
}
if uint32(e)<5{n=q
goto d
}
cU=int32(*_u8(a,uint32(g)))
if cU!=47{n=q
goto d
}
cV=int32(*_u8(a,uint32(g)+4))
if 31<uint32(cV){n=q
goto d
}
aI=0
*_i64(a,uint32(b)+20)=aI
*_i64(a,uint32(b))=aI
*_i32(a,uint32(b)+12)=e
if e==0{l=aI
goto c
}
b2=int64(*_u8(a,uint32(g)))
if e==1{l=b2
goto c
}
dj=int64(*_u8(a,uint32(g)+1))
b3=dj<<8|b2
if e==2{l=b3
goto c
}
dk=int64(*_u8(a,uint32(g)+2))
b4=dk<<16|b3
if e==3{l=b4
goto c
}
dl=int64(*_u8(a,uint32(g)+3))
b5=dl<<24|b4
if e==4{l=b5
goto c
}
dm=int64(*_u8(a,uint32(g)+4))
b6=dm<<32|b5
if e==5{l=b6
goto c
}
dn=int64(*_u8(a,uint32(g)+5))
b7=dn<<40|b6
if e==6{l=b7
goto c
}
do=int64(*_u8(a,uint32(g)+6))
b8=do<<48|b7
if e==7{l=b8
goto c
}
dp=int64(*_u8(a,uint32(g)+7))
l=dp<<56|b8
c: *_i64(a,uint32(b))=l
*_i32(a,uint32(b)+8)=g
bu=8
if uint32(bu)<=uint32(e){goto R
}
bv=e
S: *_i32(a,uint32(b)+16)=bv
cW= *_i32(a,uint32(b)+24)
if cW!=0{bB=0
goto T
}
bw= *_i32(a,uint32(b)+20)
aw=bw+8
*_i32(a,uint32(b)+20)=aw
cX= *(*int32)(unsafe.Add(a,_consts[152]))
b9= *_i64(a,uint32(b))
y=cX&base.I32_wrap_i64(int64(uint64(b9)>>(uint(base.I64_extend_i32_u(bw))%64)))
if aw<8{A=y
goto g
}
z= *_i32(a,uint32(b)+16)
ax= *_i32(a,uint32(b)+12)
if uint32(ax)<uint32(z){goto U
}
bx=ax
V:W=0
X=aw
ca=b9
W:if W+(z-bx)!=0{goto X
}
if uint32(X)<65{A=y
goto g
}
if uint32(ax)<uint32(z){A=y
goto g
}
bB=y
T: *_i64(a,uint32(b)+20)=4294967296
A=bB
g:if A!=47{n=q
goto d
}
cZ= *_i32(a,uint32(b)+24)
if cZ!=0{bH=0
goto Y
}
bC= *_i32(a,uint32(b)+20)
ay=bC+14
*_i32(a,uint32(b)+20)=ay
c0= *(*int32)(unsafe.Add(a,_consts[153]))
cd= *_i64(a,uint32(b))
B=c0&base.I32_wrap_i64(int64(uint64(cd)>>(uint(base.I64_extend_i32_u(bC))%64)))
if ay<8{D=B
goto h
}
C= *_i32(a,uint32(b)+16)
az= *_i32(a,uint32(b)+12)
if uint32(az)<uint32(C){goto Z
}
bD=az
aa:Y=0
Z=ay
ce=cd
ab:if Y+(C-bD)!=0{goto ac
}
if uint32(Z)<65{D=B
goto h
}
if uint32(az)<uint32(C){D=B
goto h
}
bH=B
Y: *_i64(a,uint32(b)+20)=4294967296
D=bH
h:c2= *_i32(a,uint32(b)+24)
if c2!=0{bN=0
goto ad
}
bI= *_i32(a,uint32(b)+20)
aA=bI+14
*_i32(a,uint32(b)+20)=aA
c3= *(*int32)(unsafe.Add(a,_consts[153]))
ch= *_i64(a,uint32(b))
E=c3&base.I32_wrap_i64(int64(uint64(ch)>>(uint(base.I64_extend_i32_u(bI))%64)))
if aA<8{G=E
goto i
}
F= *_i32(a,uint32(b)+16)
aB= *_i32(a,uint32(b)+12)
if uint32(aB)<uint32(F){goto ae
}
bJ=aB
af:aa=0
ab=aA
ci=ch
ag:if aa+(F-bJ)!=0{goto ah
}
if uint32(ab)<65{G=E
goto i
}
if uint32(aB)<uint32(F){G=E
goto i
}
bN=E
ad: *_i64(a,uint32(b)+20)=4294967296
G=bN
i:c5= *_i32(a,uint32(b)+24)
if c5!=0{bT=0
goto ai
}
bO= *_i32(a,uint32(b)+20)
aC=bO+1
*_i32(a,uint32(b)+20)=aC
c6= *(*int32)(unsafe.Add(a,_consts[154]))
cl= *_i64(a,uint32(b))
H=c6&base.I32_wrap_i64(int64(uint64(cl)>>(uint(base.I64_extend_i32_u(bO))%64)))
if aC<8{J=H
goto j
}
I= *_i32(a,uint32(b)+16)
aD= *_i32(a,uint32(b)+12)
if uint32(aD)<uint32(I){goto aj
}
bP=aD
ak:ac=0
ad=aC
cm=cl
al:if ac+(I-bP)!=0{goto am
}
if uint32(ad)<65{J=H
goto j
}
if uint32(aD)<uint32(I){J=H
goto j
}
bT=H
ai: *_i64(a,uint32(b)+20)=4294967296
J=bT
j:c8= *_i32(a,uint32(b)+24)
if c8!=0{bZ=0
goto an
}
bU= *_i32(a,uint32(b)+20)
aE=bU+3
*_i32(a,uint32(b)+20)=aE
c9= *(*int32)(unsafe.Add(a,_consts[155]))
cp= *_i64(a,uint32(b))
K=c9&base.I32_wrap_i64(int64(uint64(cp)>>(uint(base.I64_extend_i32_u(bU))%64)))
if aE<8{N=K
goto k
}
L= *_i32(a,uint32(b)+16)
aF= *_i32(a,uint32(b)+12)
if uint32(aF)<uint32(L){goto ao
}
bV=aF
ap:ae=0
af=aE
cq=cp
aq:if ae+(L-bV)!=0{goto ar
}
if uint32(af)<65{N=K
goto k
}
if uint32(aF)<uint32(L){N=K
goto k
}
bZ=K
an: *_i64(a,uint32(b)+20)=4294967296
N=bZ
k:db= *_i32(a,uint32(b)+24)
if N|db!=0{n=q
goto d
}
if bs!=0{goto as
}
at:if bt!=0{goto au
}
av:b0=1
if l4==0{n=b0
goto d
}
*_i32(a,uint32(l4))=J
n=b0
d:m.G0=b+32
if n==0{d=x
goto a
}
b1=g
aw:if s==0{goto ax
}
ay:if l7==0{goto l
}
dv= *_i64(a,uint32(c)+20)
*_i64(a,uint32(l7)+8)=dv
de= *_i32(a,uint32(c)+44)
*_i32(a,uint32(l7)+32)=de
dw= *_i64(a,uint32(c)+36)
*_i64(a,uint32(l7)+24)=dw
dx= *_i64(a,uint32(c)+28)
*_i64(a,uint32(l7)+16)=dx
ct= *_i64(a,uint32(c)+12)
*_i64(a,uint32(l7))=ct
*_i32(a,uint32(l7)+12)=b1-base.I32_wrap_i64(ct)
l:if l4!=0{goto az
}
aA:if l2!=0{goto aB
}
aC:aG=0
if l3==aG{d=aG
goto a
}
di= *_i32(a,uint32(c)+48)
*_i32(a,uint32(l3))=di
d=aG
goto a
p: *_i32(a,uint32(c)+40)=Q
aN=12
aO=l0+aN
*_i32(a,uint32(c)+60)=aO
ai=l1-aN
*_i32(a,uint32(c)+56)=ai
if 8<=uint32(ai){j=aO
R=ai
r=Q
goto o
}
d=7
goto a
x:a0=0
a1=R
a2=j
S=O
ak=O
al=O
goto A
y:d=3
goto a
z:d=3
goto a
B: *_i32(a,uint32(l4))=int32(uint32(a0)>>4)&1
goto C
D: *_i32(a,uint32(l6))=0
goto E
e:if l7!=0{goto aD
}
if s!=0{goto aE
}
if o!=7{d=o
goto a
}
goto l
F:if P==0{u=r
goto m
}
if s==0{u=r
goto m
}
cB= *_i32(a,uint32(a2))
if cB!=1213221953{u=0
goto m
}
goto G
I:bb=r
goto J
K: *_i32(a,uint32(a4))=aq
*_i32(a,uint32(a7))=p+8
goto L
M:au= *_i32(a,uint32(v)+4)
if 12<=uint32(u){goto aF
}
aG:if ag!=0{goto aH
}
aI: *_i32(a,uint32(bf))=au
*_i32(a,uint32(bg))=base.B2i32(at==1278758998)
bh=8
*_i32(a,uint32(a3))=v+bh
cG= *_i32(a,uint32(T))
*_i32(a,uint32(T))=cG-bh
goto N
aF:if uint32(u-12)<uint32(au){w=3
goto n
}
goto aG
aH:if uint32(as-8)<uint32(au){w=7
goto n
}
goto aI
O:bl=2
goto P
Q:if uint32(e)<10{o=7
goto e
}
bm=f+ -12
bn=f+ -16
k=0
h= *_i32(a,uint32(c)+60)
if h==k{i=k
goto b
}
if uint32(e)<10{i=k
goto b
}
cK=int32(*_u8(a,uint32(h)+3))
if cK!=157{i=k
goto b
}
cL=int32(*_u8(a,uint32(h)+4))
if cL!=1{i=k
goto b
}
cM=int32(*_u8(a,uint32(h)+5))
if cM!=42{i=k
goto b
}
bo=int32(*_u8(a,uint32(h)))
if bo&25!=16{i=k
goto b
}
cN=int32(*_u8(a,uint32(h)+1))
cO=int32(*_u8(a,uint32(h)+2))
if uint32(bj)<=uint32(int32(uint32(cN<<8|cO<<16|bo)>>5)){i=k
goto b
}
cP=int32(*_u8(a,uint32(h)+6))
cQ=int32(*_u8(a,uint32(h)+7))
bp=cP|cQ<<8&16128
if bp==0{i=k
goto b
}
cR=int32(*_u8(a,uint32(h)+8))
cS=int32(*_u8(a,uint32(h)+9))
bq=cR|cS<<8&16128
if bq==0{i=k
goto b
}
if bm!=0{goto aJ
}
aK:br=1
if bn==0{i=br
goto b
}
*_i32(a,uint32(bn))=bq
i=br
b:if i!=0{b1=h
goto aw
}
d=x
goto a
aJ: *_i32(a,uint32(bm))=bp
goto aK
R:bv=bu
goto S
U:bx=z
goto V
X:cb=int64(uint64(ca)>>8)
*_i64(a,uint32(b))=cb
by=W+z
cY= *_i32(a,uint32(b)+8)
dq=int64(*_u8(a,uint32(by+cY)))
bz=X-8
*_i32(a,uint32(b)+20)=bz
bA=1
*_i32(a,uint32(b)+16)=by+bA
cc=dq<<56|cb
*_i64(a,uint32(b))=cc
if 15<X{W=W+bA
X=bz
ca=cc
goto W
}
A=y
goto g
Z:bD=C
goto aa
ac:cf=int64(uint64(ce)>>8)
*_i64(a,uint32(b))=cf
bE=Y+C
c1= *_i32(a,uint32(b)+8)
dr=int64(*_u8(a,uint32(bE+c1)))
bF=Z-8
*_i32(a,uint32(b)+20)=bF
bG=1
*_i32(a,uint32(b)+16)=bE+bG
cg=dr<<56|cf
*_i64(a,uint32(b))=cg
if 15<Z{Y=Y+bG
Z=bF
ce=cg
goto ab
}
D=B
goto h
ae:bJ=F
goto af
ah:cj=int64(uint64(ci)>>8)
*_i64(a,uint32(b))=cj
bK=aa+F
c4= *_i32(a,uint32(b)+8)
ds=int64(*_u8(a,uint32(bK+c4)))
bL=ab-8
*_i32(a,uint32(b)+20)=bL
bM=1
*_i32(a,uint32(b)+16)=bK+bM
ck=ds<<56|cj
*_i64(a,uint32(b))=ck
if 15<ab{aa=aa+bM
ab=bL
ci=ck
goto ag
}
G=E
goto i
aj:bP=I
goto ak
am:cn=int64(uint64(cm)>>8)
*_i64(a,uint32(b))=cn
bQ=ac+I
c7= *_i32(a,uint32(b)+8)
dt=int64(*_u8(a,uint32(bQ+c7)))
bR=ad-8
*_i32(a,uint32(b)+20)=bR
bS=1
*_i32(a,uint32(b)+16)=bQ+bS
co=dt<<56|cn
*_i64(a,uint32(b))=co
if 15<ad{ac=ac+bS
ad=bR
cm=co
goto al
}
J=H
goto j
ao:bV=L
goto ap
ar:cr=int64(uint64(cq)>>8)
*_i64(a,uint32(b))=cr
bW=ae+L
da= *_i32(a,uint32(b)+8)
du=int64(*_u8(a,uint32(bW+da)))
bX=af-8
*_i32(a,uint32(b)+20)=bX
bY=1
*_i32(a,uint32(b)+16)=bW+bY
cs=du<<56|cr
*_i64(a,uint32(b))=cs
if 15<af{ae=ae+bY
af=bX
cq=cs
goto aq
}
N=K
goto k
as: *_i32(a,uint32(bs))=D+1
goto at
au: *_i32(a,uint32(bt))=G+1
goto av
ax:dc= *_i32(a,uint32(c)+52)
if ak!=dc{d=x
goto a
}
dd= *_i32(a,uint32(c)+48)
if al!=dd{d=x
goto a
}
goto ay
aD:d=o
goto a
aE:d=o
goto a
az:df= *_i32(a,uint32(l4))
dg= *_i32(a,uint32(c)+28)
*_i32(a,uint32(l4))=df|base.B2i32(dg!=0)
goto aA
aB:dh= *_i32(a,uint32(c)+52)
*_i32(a,uint32(l2))=dh
goto aC
}
func Fn30031(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,l,x,c,n,y,g,al,d,am,h,J,o,i,T,p int32
var e,u,z,an,ao,A,ap,aq,ar,as,B,at,au,av,aw,U int32
var V,q,W,f,X,C,D,ax,ay,az,aA,E,j,Y,Z,v int32
var aa,w,ab,K,ac,ad,ae,r,k,s,af,L,F,N,O,ag int32
var P,ah,G,t,ai,H,Q,aB,aj,ak,R,I,S int32
b=1
l=int32(*_u8(a,uint32(l1-b)))
x=28239983-l
c=2
n=int32(*_u8(a,uint32(l1-c)))
y=x+n
g=int32(*_u8(a,uint32(l1)))
al=int32(*_u8(a,uint32(y+g)))
*_u8(a,uint32(l0)+1540)=uint8(al)
d=int32(*_u8(a,uint32(l1)+1))
am=int32(*_u8(a,uint32(y+d)))
*_u8(a,uint32(l0)+1541)=uint8(am)
h=int32(*_u8(a,uint32(l1)+3))
J=3
o=int32(*_u8(a,uint32(l1-J)))
i=int32(*_u8(a,uint32(l1)+2))
T=4
p=int32(*_u8(a,uint32(l1-T)))
e=int32(*_u8(a,uint32(l1-5)))
u=16843009
z=int32(uint32((n+(h+(o+(i+(p+(d+(g+e))))))+T)&65528)>>(uint(J)%32))*u
*_i32(a,uint32(l0)+1632)=z
*_i32(a,uint32(l0)+1600)=z
*_i32(a,uint32(l0)+1568)=z
*_i32(a,uint32(l0)+1536)=z
an=int32(*_u8(a,uint32(y+i)))
*_u8(a,uint32(l0)+1542)=uint8(an)
ao=int32(*_u8(a,uint32(y+h)))
*_u8(a,uint32(l0)+1543)=uint8(ao)
A=x+o
ap=int32(*_u8(a,uint32(g+A)))
*_u8(a,uint32(l0)+1572)=uint8(ap)
aq=int32(*_u8(a,uint32(A+d)))
*_u8(a,uint32(l0)+1573)=uint8(aq)
ar=int32(*_u8(a,uint32(A+i)))
*_u8(a,uint32(l0)+1574)=uint8(ar)
as=int32(*_u8(a,uint32(A+h)))
*_u8(a,uint32(l0)+1575)=uint8(as)
B=x+p
at=int32(*_u8(a,uint32(g+B)))
*_u8(a,uint32(l0)+1604)=uint8(at)
au=int32(*_u8(a,uint32(B+d)))
*_u8(a,uint32(l0)+1605)=uint8(au)
av=int32(*_u8(a,uint32(B+i)))
*_u8(a,uint32(l0)+1606)=uint8(av)
aw=int32(*_u8(a,uint32(B+h)))
*_u8(a,uint32(l0)+1607)=uint8(aw)
U=i<<(uint(b)%32)
V=d+c
q=int32(uint32(h+(U+V))>>(uint(c)%32))
*_u8(a,uint32(l0)+1642)=uint8(q)
W=i+c
f=int32(uint32(W+(g+d<<(uint(b)%32)))>>(uint(c)%32))
*_u8(a,uint32(l0)+1641)=uint8(f)
*_u8(a,uint32(l0)+1610)=uint8(q)
*_u8(a,uint32(l0)+1609)=uint8(f)
*_u8(a,uint32(l0)+1578)=uint8(q)
*_u8(a,uint32(l0)+1577)=uint8(f)
*_u8(a,uint32(l0)+1546)=uint8(q)
*_u8(a,uint32(l0)+1545)=uint8(f)
X=g<<(uint(b)%32)
C=int32(uint32(l+(V+X))>>(uint(c)%32))
*_u8(a,uint32(l0)+1544)=uint8(C)
*_u8(a,uint32(l0)+1576)=uint8(C)
*_u8(a,uint32(l0)+1608)=uint8(C)
*_u8(a,uint32(l0)+1640)=uint8(C)
D=x+e
ax=int32(*_u8(a,uint32(g+D)))
*_u8(a,uint32(l0)+1636)=uint8(ax)
ay=int32(*_u8(a,uint32(d+D)))
*_u8(a,uint32(l0)+1637)=uint8(ay)
az=int32(*_u8(a,uint32(D+i)))
*_u8(a,uint32(l0)+1638)=uint8(az)
aA=int32(*_u8(a,uint32(D+h)))
*_u8(a,uint32(l0)+1639)=uint8(aA)
E=int32(*_u8(a,uint32(l1)+4))
j=int32(uint32(E+(h<<(uint(b)%32)+W))>>(uint(c)%32))
*_u8(a,uint32(l0)+1643)=uint8(j)
*_u8(a,uint32(l0)+1611)=uint8(j)
*_u8(a,uint32(l0)+1579)=uint8(j)
*_u8(a,uint32(l0)+1547)=uint8(j)
Y=n+c
Z=o<<(uint(b)%32)
v=int32(uint32(Y+(p+Z))>>(uint(c)%32))
*_u8(a,uint32(l0)+1649)=uint8(v)
aa=o+c
w=int32(uint32(aa+(e+p<<(uint(b)%32)))>>(uint(c)%32))
*_u8(a,uint32(l0)+1648)=uint8(w)
ab=p+c
K=int32(uint32(ab+e*J)>>(uint(c)%32))
*_i32(a,uint32(l0)+1644)=K*u
*_i32(a,uint32(l0)+1612)=w*u
ac=int32(uint32(n+(Z+ab))>>(uint(c)%32))
*_i32(a,uint32(l0)+1580)=ac*u
ad=n<<(uint(b)%32)
*_i32(a,uint32(l0)+1548)=int32(uint32(l+(ad+aa))>>(uint(c)%32))*u
ae=l+c
r=int32(uint32(ae+(ad+o))>>(uint(c)%32))
*_u8(a,uint32(l0)+1650)=uint8(r)
*_u8(a,uint32(l0)+1616)=uint8(v)
*_u8(a,uint32(l0)+1617)=uint8(r)
k=int32(uint32(g+Y+l<<(uint(b)%32))>>(uint(c)%32))
*_u8(a,uint32(l0)+1651)=uint8(k)
*_u8(a,uint32(l0)+1584)=uint8(r)
*_u8(a,uint32(l0)+1618)=uint8(k)
*_u8(a,uint32(l0)+1585)=uint8(k)
s=int32(uint32(d+X+ae)>>(uint(c)%32))
*_u8(a,uint32(l0)+1619)=uint8(s)
*_u8(a,uint32(l0)+1552)=uint8(k)
*_u8(a,uint32(l0)+1586)=uint8(s)
*_u8(a,uint32(l0)+1587)=uint8(f)
*_u8(a,uint32(l0)+1553)=uint8(s)
af=int32(uint32(g+l+b)>>(uint(b)%32))
*_u8(a,uint32(l0)+1621)=uint8(af)
*_u8(a,uint32(l0)+1555)=uint8(q)
*_u8(a,uint32(l0)+1554)=uint8(f)
L=int32(uint32(g+d+b)>>(uint(b)%32))
*_u8(a,uint32(l0)+1622)=uint8(L)
*_u8(a,uint32(l0)+1556)=uint8(af)
F=int32(uint32(d+i+b)>>(uint(b)%32))
*_u8(a,uint32(l0)+1623)=uint8(F)
*_u8(a,uint32(l0)+1557)=uint8(L)
*_u8(a,uint32(l0)+1652)=uint8(v)
N=int32(uint32(i+h+b)>>(uint(b)%32))
*_u8(a,uint32(l0)+1559)=uint8(N)
*_u8(a,uint32(l0)+1558)=uint8(F)
*_u8(a,uint32(l0)+1653)=uint8(k)
*_u8(a,uint32(l0)+1620)=uint8(r)
*_u8(a,uint32(l0)+1654)=uint8(s)
*_u8(a,uint32(l0)+1588)=uint8(k)
*_u8(a,uint32(l0)+1655)=uint8(f)
*_u8(a,uint32(l0)+1589)=uint8(s)
*_u8(a,uint32(l0)+1591)=uint8(q)
*_u8(a,uint32(l0)+1590)=uint8(f)
O=int32(*_u8(a,uint32(l1)+7))
ag=int32(*_u8(a,uint32(l1)+6))
P=int32(*_u8(a,uint32(l1)+5))
ah=h+c
G=int32(uint32(ah+(d+U))>>(uint(c)%32))
*_u8(a,uint32(l0)+1592)=uint8(G)
*_u8(a,uint32(l0)+1560)=uint8(f)
*_u8(a,uint32(l0)+1624)=uint8(j)
*_u8(a,uint32(l0)+1561)=uint8(G)
*_u8(a,uint32(l0)+1593)=uint8(j)
t=int32(uint32(P+(E<<(uint(b)%32)+ah))>>(uint(c)%32))
*_u8(a,uint32(l0)+1656)=uint8(t)
*_u8(a,uint32(l0)+1562)=uint8(j)
*_u8(a,uint32(l0)+1625)=uint8(t)
*_u8(a,uint32(l0)+1594)=uint8(t)
ai=ag+c
H=int32(uint32(E+ai+P<<(uint(b)%32))>>(uint(c)%32))
*_u8(a,uint32(l0)+1657)=uint8(H)
*_u8(a,uint32(l0)+1563)=uint8(t)
*_u8(a,uint32(l0)+1626)=uint8(H)
Q=int32(uint32(O+P+ag<<(uint(b)%32)+c)>>(uint(c)%32))
*_u8(a,uint32(l0)+1658)=uint8(Q)
*_u8(a,uint32(l0)+1595)=uint8(H)
aB=int32(uint32(O+ai+O<<(uint(b)%32))>>(uint(c)%32))
*_u8(a,uint32(l0)+1659)=uint8(aB)
*_u8(a,uint32(l0)+1627)=uint8(Q)
*_u8(a,uint32(l0)+1628)=uint8(F)
*_u8(a,uint32(l0)+1564)=uint8(L)
*_u8(a,uint32(l0)+1629)=uint8(N)
*_u8(a,uint32(l0)+1565)=uint8(F)
aj=int32(uint32(h+E+b)>>(uint(b)%32))
*_u8(a,uint32(l0)+1630)=uint8(aj)
*_u8(a,uint32(l0)+1566)=uint8(N)
*_u8(a,uint32(l0)+1660)=uint8(G)
*_u8(a,uint32(l0)+1596)=uint8(f)
*_u8(a,uint32(l0)+1567)=uint8(aj)
*_u8(a,uint32(l0)+1661)=uint8(j)
*_u8(a,uint32(l0)+1597)=uint8(G)
*_u8(a,uint32(l0)+1662)=uint8(t)
*_u8(a,uint32(l0)+1598)=uint8(j)
ak=int32(uint32(l+n+b)>>(uint(b)%32))
*_u8(a,uint32(l0)+1698)=uint8(ak)
*_u8(a,uint32(l0)+1663)=uint8(Q)
*_u8(a,uint32(l0)+1631)=uint8(H)
*_u8(a,uint32(l0)+1599)=uint8(t)
R=int32(uint32(n+o+b)>>(uint(b)%32))
*_u8(a,uint32(l0)+1730)=uint8(R)
*_u8(a,uint32(l0)+1664)=uint8(ak)
I=int32(uint32(o+p+b)>>(uint(b)%32))
*_u8(a,uint32(l0)+1762)=uint8(I)
*_u8(a,uint32(l0)+1696)=uint8(R)
S=int32(uint32(e+p+b)>>(uint(b)%32))
*_u8(a,uint32(l0)+1760)=uint8(S)
*_u8(a,uint32(l0)+1728)=uint8(I)
*_u8(a,uint32(l0)+1667)=uint8(f)
*_u8(a,uint32(l0)+1699)=uint8(k)
*_u8(a,uint32(l0)+1666)=uint8(s)
*_u8(a,uint32(l0)+1731)=uint8(r)
*_u8(a,uint32(l0)+1665)=uint8(k)
*_u8(a,uint32(l0)+1763)=uint8(v)
*_u8(a,uint32(l0)+1697)=uint8(r)
*_u8(a,uint32(l0)+1761)=uint8(w)
*_u8(a,uint32(l0)+1729)=uint8(v)
*_u8(a,uint32(l0)+1700)=uint8(I)
*_u8(a,uint32(l0)+1668)=uint8(R)
*_u8(a,uint32(l0)+1732)=uint8(S)
*_u8(a,uint32(l0)+1670)=uint8(I)
*_u8(a,uint32(l0)+1702)=uint8(S)
*_u8(a,uint32(l0)+1701)=uint8(w)
*_u8(a,uint32(l0)+1669)=uint8(ac)
*_u8(a,uint32(l0)+1733)=uint8(K)
*_u8(a,uint32(l0)+1671)=uint8(w)
*_u8(a,uint32(l0)+1767)=uint8(e)
*_u8(a,uint32(l0)+1703)=uint8(K)
*_u8(a,uint32(l0)+1766)=uint8(e)
*_u8(a,uint32(l0)+1765)=uint8(e)
*_u8(a,uint32(l0)+1764)=uint8(e)
*_u8(a,uint32(l0)+1735)=uint8(e)
*_u8(a,uint32(l0)+1734)=uint8(e)
return
}
func Fn30733(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var Q,aY,aZ,a0,g,h,d,l,a1,C,D,a2,E,a3,a4,F int32
var r,a5,R,S,a6,T,U,a7,V,W,a8,X,a9,Y,b,ba int32
var bb,i,bc,j,Z,aa,ab,c,bd,be,s,ac,ad,bf,bg,bh int32
var ae,bi,af,ag,bj,G,bk,ah,ai,t,n,bl,aj,u,bm,ak int32
var bn,al,am,bo,H,bp,an,ao,o,k,ap,v,w,bq,aq,br int32
var I,bs,ar,as,at,J,bt,p,bu,au,K,av,L,bv,N,bw int32
var bx,aw,x,by,ax,ay,az,bz,aA,aB,bA,aC,aD,bB,aE,bC int32
var aF,bD,bE,y,z,aG,aH,aI,O,bF,bG,bH,aJ,P,aK,bI int32
var aL,aM,bJ,aN,aO,aP,bK,aQ,bL,bM,aR,bN,bO,e,f,aS int32
var bP,bQ,aT,bR,bS,aU,bT,bU,aV,bV,bW,q,aW,bX,bY,A int32
var bZ,B int32
var aX,b0,b1,b2,b3 int64
_,_=bc,bl
Q=0
aY=m.G0
aZ=m.G4
if aY-aZ<65536{goto n
}
a0=m.G0
g=a0-16
m.G0=g
h=l0+20
d= *_i32(a,uint32(l0))
l= *_i32(a,uint32(l0)+4)
if l==0{goto o
}
a1= *_i32(a,uint32(l0)+40)
if a1!=0{b=l
goto f
}
C=l<<1
if C<0{goto p
}
if C!=0{goto q
}
F=l
r=Q
r:a5=1
*_u8(a,uint32(l0)+16)=uint8(a5)
*_i32(a,uint32(l0)+40)=r
R=r+F<<3
*_i32(a,uint32(l0)+44)=R
S= *_i32(a,uint32(l0)+24)
if S!=0{goto s
}
T=Q
t: *_i32(a,uint32(l0)+60)=T
U= *_i32(a,uint32(l0)+28)
if U!=0{goto u
}
V=0
v: *_i32(a,uint32(l0)+64)=V
W= *_i32(a,uint32(l0)+32)
if W!=0{goto w
}
X=0
x: *_i32(a,uint32(l0)+68)=X
a9=int32(*_u16(a,uint32(l0)+22))
Y=a9<<3
*_i32(a,uint32(l0)+80)=R+Y
*_i32(a,uint32(l0)+76)=r+Y
b=F
f:ba=int32(*_u16(a,uint32(l0)+58))
bb=int32(*_u16(a,uint32(l0)+22))
i=ba+(l1+bb)
bc=base.B2i32(uint32(i)<=uint32(b))
if uint32(i)<=uint32(b){goto y
}
if 65535<uint32(i){goto z
}
j= *_i32(a,uint32(l0)+24)
Z=int32(uint32(b)>>1)+b
if uint32(Z)<uint32(i){goto A
}
aa=Z
B:ab=aa+7
if 65535<uint32(ab){goto C
}
c=ab& -8
D:if c|b<0{goto E
}
if c==0{goto F
}
if 268435455<c{goto G
}
if b==0{goto H
}
ag=3
bj= *_i32(a,uint32(d)+12)
G=m.T0[bj].(func(*base.Module,int32,int32,int32,int32)int32)(m,d,b<<(uint(ag)%32),c<<(uint(ag)%32),j)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if G!=0{goto I
}
ah=64
J:if G!=0{goto K
}
ai=j
L:t=ah
n=ai
M:bl=base.B2i32(c<=b)
if c<=b{goto g
}
if t!=0{goto g
}
if n!=0{goto N
}
g: *_i32(a,uint32(l0)+24)=n
if t==0{goto h
}
e=t
b:f= *_i32(a,uint32(l0))
aS= *_i32(a,uint32(l0)+24)
if aS!=0{goto O
}
P: *_i32(a,uint32(l0)+24)=0
aT= *_i32(a,uint32(l0)+28)
if aT!=0{goto Q
}
R: *_i32(a,uint32(l0)+28)=0
aU= *_i32(a,uint32(l0)+32)
if aU!=0{goto S
}
T: *_i32(a,uint32(l0)+32)=0
aV= *_i32(a,uint32(l0)+40)
if aV!=0{goto U
}
V:q=l0+56
*_i32(a,uint32(l0)+40)=0
aW= *_i32(a,uint32(l0)+52)
if aW!=0{goto W
}
i:A=0
*_i32(a,uint32(l0)+20)=A
*_i32(a,uint32(l0)+36)=A
*_i32(a,uint32(l0)+44)=A
aX=0
*_i64(a,uint32(l0)+48)=aX
*_i32(a,uint32(l0)+12)=A
*_i64(a,uint32(l0)+4)=aX
b0= *_i64(a,uint32(h))
*_i64(a,uint32(q))=b0
b1= *_i64(a,uint32(h)+8)
*_i64(a,uint32(q)+8)=b1
b2= *_i64(a,uint32(h)+16)
*_i64(a,uint32(q)+16)=b2
b3= *_i64(a,uint32(h)+24)
*_i64(a,uint32(q)+24)=b3
bZ= *_i32(a,uint32(h)+32)
*_i32(a,uint32(q)+32)=bZ
B=e
d:m.G0=g+16
return B
n:base.Wasm_trap_unreachable()
for{}
j:e=64
goto b
X: *_i32(a,uint32(l0)+40)=0
goto j
Y: *_i32(a,uint32(l0)+40)=0
goto j
o:b=0
goto f
p:e=6
goto b
q:if 268435455<uint32(C){goto Z
}
D=l<<4
a2= *_i32(a,uint32(d)+4)
E=m.T0[a2].(func(*base.Module,int32,int32)int32)(m,d,D)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if E==0{goto Y
}
if D!=0{goto aa
}
ab:a4= *_i32(a,uint32(l0)+4)
F=a4
r=E
goto r
Z:e=10
goto b
a:return 0
aa:base.MemoryFill(m,E,int32(0),D)
goto ab
s:a6=int32(*_u16(a,uint32(l0)+22))
T=S+a6<<3
goto t
u:a7=int32(*_u16(a,uint32(l0)+22))
V=U+a7
goto v
w:a8=int32(*_u16(a,uint32(h)))
X=W+a8<<1
goto x
k:if p==0{goto l
}
bu= *_i32(a,uint32(l0)+40)
if bu!=0{goto l
}
au=0
K=p<<1
if K<au{goto ac
}
if K!=0{goto ad
}
aw=p
x=au
ae:by=1
*_u8(a,uint32(l0)+16)=uint8(by)
*_i32(a,uint32(l0)+40)=x
ax=x+aw<<3
*_i32(a,uint32(l0)+44)=ax
ay=0
az= *_i32(a,uint32(l0)+24)
if az!=0{goto af
}
aA=ay
ag: *_i32(a,uint32(l0)+60)=aA
aB= *_i32(a,uint32(l0)+28)
if aB!=0{goto ah
}
aC=ay
ai: *_i32(a,uint32(l0)+64)=aC
aD= *_i32(a,uint32(l0)+32)
if aD!=0{goto aj
}
aE=0
ak: *_i32(a,uint32(l0)+68)=aE
bC=int32(*_u16(a,uint32(l0)+22))
aF=bC<<3
*_i32(a,uint32(l0)+80)=ax+aF
*_i32(a,uint32(l0)+76)=aF+x
l:bD=int32(*_u16(a,uint32(l0)+56))
bE=int32(*_u16(a,uint32(l0)+20))
y=bD+(l2+bE)
z= *_i32(a,uint32(l0)+8)
if uint32(z)<uint32(y){goto al
}
if uint32(i)<=uint32(b){B=0
goto d
}
am:P=0
aK= *_i32(a,uint32(l0)+24)
if aK!=0{goto an
}
aL=P
ao: *_i32(a,uint32(l0)+60)=aL
aM= *_i32(a,uint32(l0)+28)
if aM!=0{goto ap
}
aN=P
aq: *_i32(a,uint32(l0)+64)=aN
aO=0
aP= *_i32(a,uint32(l0)+32)
if aP!=0{goto ar
}
aQ=P
as: *_i32(a,uint32(l0)+68)=aQ
bL=int32(*_u8(a,uint32(l0)+16))
if bL==0{B=aO
goto d
}
bM=int32(*_u16(a,uint32(l0)+22))
aR=bM<<3
bN= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+76)=aR+bN
bO= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(l0)+80)=bO+aR
B=aO
goto d
y:p=b
goto k
z:e=10
goto b
A:aa=i
goto B
C:c=65535
goto D
E: *_i32(a,uint32(l0)+24)=j
e=6
goto b
m:bq=int32(*_u8(a,uint32(l0)+16))
if bq!=0{goto at
}
au: *_i32(a,uint32(l0)+4)=c
p=c
goto k
e: *_i32(a,uint32(u))=k
*_i32(a,uint32(g)+12)=o
if o!=0{e=o
goto b
}
goto m
c: *_i32(a,uint32(w))=v
*_i32(a,uint32(g)+12)=0
goto m
F:if j!=0{goto av
}
aw:s=0
*_i32(a,uint32(l0)+24)=s
ac=l0+28
ad= *_i32(a,uint32(l0)+28)
if ad==s{v=s
w=ac
goto c
}
bf= *_i32(a,uint32(d)+8)
m.T0[bf].(func(*base.Module,int32,int32))(m,d,ad)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
v=s
w=ac
goto c
av:bd= *_i32(a,uint32(d)+8)
m.T0[bd].(func(*base.Module,int32,int32))(m,d,j)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
goto aw
G: *_i32(a,uint32(l0)+24)=j
e=10
goto b
H:bh= *_i32(a,uint32(d)+4)
ae=m.T0[bh].(func(*base.Module,int32,int32)int32)(m,d,c<<3)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if ae!=0{goto ax
}
af=64
ay:t=af
n=ae
goto M
ax:af=0
goto ay
I:ah=0
goto J
K:ai=G
goto L
h:u=l0+28
if b==0{goto az
}
am= *_i32(a,uint32(u))
bo= *_i32(a,uint32(d)+12)
H=m.T0[bo].(func(*base.Module,int32,int32,int32,int32)int32)(m,d,b,c,am)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
if H!=0{goto aA
}
an=64
aB:if H!=0{goto aC
}
ao=am
aD:o=an
k=ao
aE:if c<=b{goto e
}
if o!=0{goto e
}
if k==0{goto e
}
ap=c-b
if ap==0{v=k
w=u
goto c
}
base.MemoryFill(m,b+k,int32(0),ap)
v=k
w=u
goto c
N:aj=(c-b)<<3
if aj!=0{goto aF
}
aG: *_i32(a,uint32(l0)+24)=n
goto h
aF:base.MemoryFill(m,n+b<<3,int32(0),aj)
goto aG
az:bm= *_i32(a,uint32(d)+4)
ak=m.T0[bm].(func(*base.Module,int32,int32)int32)(m,d,c)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if ak!=0{goto aH
}
al=64
aI:o=al
k=ak
goto aE
aH:al=0
goto aI
aA:an=0
goto aB
aC:ao=H
goto aD
at:aq=1
br= *_i32(a,uint32(l0)+40)
I=Fn30732(m,d,8,b<<(uint(aq)%32),c<<(uint(aq)%32),br,g+12)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
*_i32(a,uint32(l0)+40)=I
ar= *_i32(a,uint32(g)+12)
if ar!=0{e=ar
goto b
}
as=3
at=c<<(uint(as)%32)
J=b<<(uint(as)%32)
if J!=0{goto aJ
}
aK:bt= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+44)=bt+at
goto au
aJ:base.MemoryCopy(m,at+I,J+I,J)
goto aK
ac:e=6
goto b
ad:if 268435455<uint32(K){goto aL
}
av= *_i32(a,uint32(l0))
L=p<<4
bv= *_i32(a,uint32(av)+4)
N=m.T0[bv].(func(*base.Module,int32,int32)int32)(m,av,L)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
if N==0{goto X
}
if L!=0{goto aM
}
aN:bx= *_i32(a,uint32(l0)+4)
aw=bx
x=N
goto ae
aL:e=10
goto b
aM:base.MemoryFill(m,N,int32(0),L)
goto aN
af:bz=int32(*_u16(a,uint32(l0)+22))
aA=az+bz<<3
goto ag
ah:bA=int32(*_u16(a,uint32(l0)+22))
aC=aB+bA
goto ai
aj:bB=int32(*_u16(a,uint32(h)))
aE=aD+bB<<1
goto ak
al:if 65535<uint32(y){goto aO
}
aG=int32(uint32(z)>>1)+z
if uint32(aG)<uint32(y){goto aP
}
aH=aG
aQ:aI=aH+3
if 65535<uint32(aI){goto aR
}
O=aI& -4
aS:bF= *_i32(a,uint32(l0)+32)
bG=Fn30732(m,d,2,z,O,bF,g+12)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
*_i32(a,uint32(l0)+32)=bG
aJ= *_i32(a,uint32(g)+12)
if aJ!=0{e=aJ
goto b
}
*_i32(a,uint32(l0)+8)=O
goto am
aO:e=10
goto b
aP:aH=y
goto aQ
aR:O=65535
goto aS
an:bI=int32(*_u16(a,uint32(l0)+22))
aL=aK+bI<<3
goto ao
ap:bJ=int32(*_u16(a,uint32(l0)+22))
aN=aM+bJ
goto aq
ar:bK=int32(*_u16(a,uint32(h)))
aQ=aP+bK<<1
goto as
O:bP= *_i32(a,uint32(f)+8)
m.T0[bP].(func(*base.Module,int32,int32))(m,f,aS)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
goto P
Q:bR= *_i32(a,uint32(f)+8)
m.T0[bR].(func(*base.Module,int32,int32))(m,f,aT)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
goto R
S:bT= *_i32(a,uint32(f)+8)
m.T0[bT].(func(*base.Module,int32,int32))(m,f,aU)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
goto T
U:bV= *_i32(a,uint32(f)+8)
m.T0[bV].(func(*base.Module,int32,int32))(m,f,aV)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
goto V
W:bX= *_i32(a,uint32(f)+8)
m.T0[bX].(func(*base.Module,int32,int32))(m,f,aW)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
goto i
goto i
}
func Fn30970(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var I,a0,d,c,a1,a2,ac,ad,b,v,e,j,ae,a3,af,a4 int32
var ag,ah,J,k,K,r,ai,L,aj,ak,w,x,al,am,a5,a6 int32
var a7,a8,an,a9,ba,bb,ao,bc,bd,ap,be,bf,N,bg,bh,bi int32
var aq,bj,bk,bl,bm,ar,bn,bo,as,bp,bq,O,br,bs,bt,at int32
var au,bu,y,bv,bw,bx,l,P,z,h,av,aw,Q,R,S,ax int32
var ay,az,T,aA,U,by,aB,aC,bz,s,bA,aD,n,aE,bB,bC int32
var bD,bE,A,B,aF,aG,aH,aI,V,o,W,t,aJ,X,aK,aL int32
var C,D,aM,aN,bF,Y,bG,aO,bH,E,F,bI,bJ,bK,bL,bM int32
var bN,p,aP,aQ,bO,aR,aS,Z,q,aa,u,aT,ab,aU,aV,G int32
var H,aW,aX,bP,aY,bQ,bR,bS,f,g,bT,bU,aZ,bV,i int32
I=0
a0=m.G0
d=a0-16
m.G0=d
*_i32(a,uint32(l1)+12)=I
*_i32(a,uint32(l1))=l2
c=l2+l3
*_i32(a,uint32(l1)+8)=c
a1= *_i32(a,uint32(l1)+28)
m.T0[a1].(func(*base.Module,int32))(m,l1)
a=m.M
a2=m.ExcPending
if a2!=0{goto b
}
ac= *_i32(a,uint32(l1))
if uint32(c)<=uint32(ac){goto d
}
ad=l0+132
b=ac
v=I
e=I
y:j=int32(*_u8(a,uint32(b)))
switch j-99{case 0:goto z
case 1:goto A
case 2:goto B
default:}
if j==70{goto C
}
A:if uint32((j-48)&255)<=9{goto D
}
an=b+6
if j!=82{goto q
}
if uint32(c)<=uint32(an){goto q
}
a9=int32(*_u8(a,uint32(b)+1))
if a9!=68{goto a
}
if v&255==0{goto a
}
*_i32(a,uint32(l1))=e
ba= *_i32(a,uint32(l0)+128)
bb= *_i32(a,uint32(ba)+52)
ao= *_i32(a,uint32(l1)+8)
bc= *_i32(a,uint32(l1)+28)
m.T0[bc].(func(*base.Module,int32))(m,l1)
a=m.M
bd=m.ExcPending
if bd!=0{goto b
}
ap= *_i32(a,uint32(l1))
if uint32(ao)<=uint32(ap){goto g
}
be=int32(*_u8(a,uint32(ap)))
if 9<uint32((be-48)&255){goto g
}
bf= *_i32(a,uint32(l1)+36)
N=m.T0[bf].(func(*base.Module,int32)int32)(m,l1)
a=m.M
bg=m.ExcPending
if bg!=0{goto b
}
bh= *_i32(a,uint32(l1)+32)
m.T0[bh].(func(*base.Module,int32))(m,l1)
a=m.M
bi=m.ExcPending
if bi!=0{goto b
}
if N<0{goto g
}
aq= *_i32(a,uint32(l1))
if N<aq^-1+ao{goto E
}
g:if bb==0{goto r
}
i=3
e:m.G0=d+16
return i
b:return 0
d:bV= *_i32(a,uint32(l1)+12)
i=bV
goto e
c:bT= *_i32(a,uint32(l1)+28)
m.T0[bT].(func(*base.Module,int32))(m,l1)
a=m.M
bU=m.ExcPending
if bU!=0{goto b
}
aZ= *_i32(a,uint32(l1))
if uint32(aZ)<uint32(c){b=aZ
v=f
e=g
goto y
}
goto d
f:f=0
g=e
goto c
a:bQ= *_i32(a,uint32(l1)+32)
m.T0[bQ].(func(*base.Module,int32))(m,l1)
a=m.M
bR=m.ExcPending
if bR!=0{goto b
}
bS= *_i32(a,uint32(l1)+12)
if bS!=0{goto d
}
goto f
C:aQ=b+14
if aQ==c{goto s
}
if uint32(c)<=uint32(aQ){goto a
}
bO=int32(*_u8(a,uint32(b)+13))
switch bO{case 0,9,10,12,13,32,37,40,41,47,60,62,91,93,123,125:goto s
default:goto a
}
h: *_i32(a,uint32(l1)+12)=p
if p==0{goto f
}
if p&255!=162{i=p
goto e
}
aP=0
*_i32(a,uint32(l1)+12)=aP
f=aP
g=e
goto c
i:if uint32(aE-9)<=1{goto F
}
bL= *_i32(a,uint32(l1)+64)
bM=m.T0[bL].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l1,h,E,F,0)
a=m.M
bN=m.ExcPending
if bN!=0{goto b
}
p=bM
goto h
j:bG= *_i32(a,uint32(n))
aO=Y+n
bH= *_i32(a,uint32(aO))
if bH==0{goto f
}
E=aO
F=bG
goto i
t:aH=9115690
aI=int32(*_u8(a,uint32(b)))
if aI==0{goto G
}
V=b+1
o=aH
W=4
t=aI
H:aJ=int32(*_u8(a,uint32(o)))
if t!=aJ{C=o
D=t
goto k
}
if aJ==0{C=o
D=t
goto k
}
if W==0{C=o
D=t
goto k
}
X=1
aK=o+X
aL=int32(*_u8(a,uint32(V)))
if aL!=0{V=V+X
o=aK
W=W-X
t=aL
goto H
}
C=aK
D=0
k:aM=C
aN=D
I:bF=int32(*_u8(a,uint32(aM)))
if aN-bF==0{goto d
}
goto a
z:af=b+10
if af==c{goto u
}
if uint32(c)<=uint32(af){goto a
}
a4=int32(*_u8(a,uint32(b)+9))
switch a4{case 0,9,10,12,13,32,37,40,41,47,60,62,91,93,123,125:goto u
default:goto a
}
B:ae=b+6
if ae==c{goto t
}
if uint32(c)<=uint32(ae){goto a
}
a3=int32(*_u8(a,uint32(b)+5))
switch a3{case 0,9,10,12,13,32,37,40,41,47,60,62,91,93,123,125:goto t
default:goto a
}
u:ag=8942936
ah=int32(*_u8(a,uint32(b)))
if ah==0{goto J
}
J=b+1
k=ag
K=8
r=ah
K:ai=int32(*_u8(a,uint32(k)))
if r!=ai{w=k
x=r
goto l
}
if ai==0{w=k
x=r
goto l
}
if K==0{w=k
x=r
goto l
}
L=1
aj=k+L
ak=int32(*_u8(a,uint32(J)))
if ak!=0{J=J+L
k=aj
K=K-L
r=ak
goto K
}
w=aj
x=0
l:al=w
am=x
L:a5=int32(*_u8(a,uint32(al)))
if am-a5!=0{goto a
}
goto d
J:al=ag
am=0
goto L
D:a6= *_i32(a,uint32(l1)+32)
m.T0[a6].(func(*base.Module,int32))(m,l1)
a=m.M
a7=m.ExcPending
if a7!=0{goto b
}
a8= *_i32(a,uint32(l1)+12)
if a8!=0{goto d
}
f=1
g=b
goto c
v:if j!=47{goto a
}
if uint32(c)<=uint32(b+2){goto a
}
y=b+1
*_i32(a,uint32(l1))=y
bv= *_i32(a,uint32(l1)+32)
m.T0[bv].(func(*base.Module,int32))(m,l1)
a=m.M
bw=m.ExcPending
if bw!=0{goto b
}
bx= *_i32(a,uint32(l1)+12)
if bx!=0{goto d
}
l=0
P= *_i32(a,uint32(l1))
if P==y{f=l
g=e
goto c
}
z=P-y
if 21<uint32(z){f=l
g=e
goto c
}
if uint32(c)<=uint32(P){f=l
g=e
goto c
}
h=25726352
av=7
M:if av!=z{goto w
}
aw= *_i32(a,uint32(h+4))
Q=0
if z==Q{U=Q
goto x
}
R=y
S=aw
ax=z
N:ay=int32(*_u8(a,uint32(R)))
az=int32(*_u8(a,uint32(S)))
if ay==az{goto O
}
U=ay-az
x:if U!=0{goto w
}
by= *_i32(a,uint32(h+36))
aB= *_i32(a,uint32(l1)+356)
aC=1
if by&(aB&aC+aC)==0{f=l
g=e
goto c
}
if aB&2!=0{goto P
}
Q:s= *_i32(a,uint32(l0)+532)
if s!=0{goto R
}
n=0
S:aE= *_i32(a,uint32(h+12))
if aE==11{goto T
}
bE= *_i32(a,uint32(h+8))
switch bE-3{case 0:goto U
case 1:goto V
case 2:goto W
case 3:goto X
case 4:A=l1
goto m
case 5:goto Y
case 6:goto Z
default:}
A=ad
m: *_i32(a,uint32(d)+12)=A
B=d+12
n:E=B
F=0
goto i
aa: *_i32(a,uint32(l1))=O+at+1
bu= *_i32(a,uint32(l1)+12)
if bu==0{goto f
}
i=3
goto e
r:au=3
*_i32(a,uint32(l1)+12)=au
i=au
goto e
q:if j!=45{goto v
}
if uint32(c)<=uint32(an){goto v
}
bk=int32(*_u8(a,uint32(b)+1))
if bk!=124{goto a
}
if v&255==0{goto a
}
*_i32(a,uint32(l1))=e
bl= *_i32(a,uint32(l0)+128)
bm= *_i32(a,uint32(bl)+52)
ar= *_i32(a,uint32(l1)+8)
bn= *_i32(a,uint32(l1)+28)
m.T0[bn].(func(*base.Module,int32))(m,l1)
a=m.M
bo=m.ExcPending
if bo!=0{goto b
}
as= *_i32(a,uint32(l1))
if uint32(ar)<=uint32(as){goto o
}
bp=int32(*_u8(a,uint32(as)))
if 9<uint32((bp-48)&255){goto o
}
bq= *_i32(a,uint32(l1)+36)
O=m.T0[bq].(func(*base.Module,int32)int32)(m,l1)
a=m.M
br=m.ExcPending
if br!=0{goto b
}
bs= *_i32(a,uint32(l1)+32)
m.T0[bs].(func(*base.Module,int32))(m,l1)
a=m.M
bt=m.ExcPending
if bt!=0{goto b
}
if O<0{goto o
}
at= *_i32(a,uint32(l1))
if O<at^-1+ar{goto aa
}
o:if bm==0{goto r
}
i=3
goto e
E: *_i32(a,uint32(l1))=N+aq+1
bj= *_i32(a,uint32(l1)+12)
if bj==0{goto f
}
i=3
goto e
ab:f=l
g=e
goto c
w:aF=h+40
aG= *_i32(a,uint32(aF))
if aG!=0{h=aF
av=aG
goto M
}
goto ab
O:T=1
aA=ax-T
if aA!=0{R=R+T
S=S+T
ax=aA
goto N
}
U=Q
goto x
P:bz=Fn37990(m,aw,8576300)
a=m.M
if bz!=0{f=l
g=e
goto c
}
goto Q
R:bA= *_i32(a,uint32(s))
if bA!=0{goto ac
}
aD=0
ad:n=aD
goto S
ac:aD=s
goto ad
T:bB= *_i32(a,uint32(h+16))
m.T0[bB].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
bC=m.ExcPending
if bC!=0{goto b
}
bD= *_i32(a,uint32(l1)+12)
p=bD
goto h
U:A=l0+164
goto m
Z: *_i32(a,uint32(d)+12)=s
if s!=0{E=d+12
F=0
goto i
}
goto f
Y:A=l0
goto m
X: *_i32(a,uint32(d)+12)=l0+464
if n!=0{goto ae
}
B=d+12
goto n
W: *_i32(a,uint32(d)+12)=l0+168
if n!=0{goto af
}
B=d+12
goto n
V: *_i32(a,uint32(d)+12)=ad
if n==0{B=d+12
goto n
}
Y=144
goto j
af:Y=212
goto j
ae:Y=284
goto j
G:aM=aH
aN=0
goto I
F:bI= *_i32(a,uint32(l1)+68)
bJ=m.T0[bI].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l1,h,E,F,0)
a=m.M
bK=m.ExcPending
if bK!=0{goto b
}
p=bJ
goto h
s:aR=8401612
aS=int32(*_u8(a,uint32(b)))
if aS==0{goto ag
}
Z=b+1
q=aR
aa=12
u=aS
ah:aT=int32(*_u8(a,uint32(q)))
if u!=aT{G=q
H=u
goto p
}
if aT==0{G=q
H=u
goto p
}
if aa==0{G=q
H=u
goto p
}
ab=1
aU=q+ab
aV=int32(*_u8(a,uint32(Z)))
if aV!=0{Z=Z+ab
q=aU
aa=aa-ab
u=aV
goto ah
}
G=aU
H=0
p:aW=G
aX=H
ai:bP=int32(*_u8(a,uint32(aW)))
if aX-bP!=0{goto a
}
aY= *_i32(a,uint32(l1)+356)
if aY&1!=0{goto aj
}
ak: *_i32(a,uint32(l1))=b+13
f=v
g=e
goto c
ag:aW=aR
aX=0
goto ai
aj: *_i32(a,uint32(l1)+356)=aY|2
goto ak
}
func Fn34263(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var am,bv,bw,bx,d,by,L,bz,N,bA,bB,bC,bD,O,bE,bF int32
var bG,bH,f,bI,P,g,an,h,ao,ap,aq,i,bJ,bK,bL,b int32
var ar,bM,bN,bO,as,bP,bQ,at,bR,bS,bT,au,w,bU,av,bV int32
var aw,Q,bW,bX,bY,bZ,R,S,b0,b1,b2,b3,T,ax,k,ay int32
var b4,b5,b6,b7,U,x,b8,c,b9,e,ca,cb,az,aA,aB,cc int32
var aC,cd,aD,ce,cf,cg,ch,ci,aE,aF,V,aG,y,o,cj,z int32
var aH,aI,aJ,A,B,C,D,l,W,aK,p,q,aL,r,j,aM int32
var s,t,aN,ck,cl,u,v,X,aO,cm,cn,co,aP,aQ,cp,E int32
var cq,cr,cs,ct,cu,cv,aR,cw,cx,cy,cz,cA,Y,aS,cB,aT int32
var aU,cC,cD,cE,aV,Z,cF,aa,cG,aW,cH,cI,ab,cJ,cK,n int32
var cL,cM,cN,cO,aX,cP,F,cQ,cR,cS,aY,aZ,a0,a1,a2,cT int32
var a3,G,ac,cU,a4,H,a5,cV,ad,cW,a6,cX,cY,cZ,ae,c0 int32
var a7,c1,a8,a9,c2,c3,c4,af,c5,c6,c7,c8,ba,bb,bc,bd int32
var be,c9,bf,I,ag,da,bg,J,db,dc,dd,de,df,dg,bh,dh int32
var di,dj,dk,dl,bi,dm,K,dn,bj,do,bk,ah,dp,dq,dr,ds int32
var ai,aj,dt,du,dv,dw,ak,bl,dx,dy,bm,bn,bo,dz,bp,bq int32
var br,dA,dB,dC,dD,bs,bt int32
var al,bu int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=bB,bF,cg,ck,cm,ct,cy,cJ,cL,cN,cR,cY,c2,c6,db,df
_,_,_,_,_=di,dk,dx,dA,dC
am=0
bv=m.G0
bw=m.G4
if bv-bw<65536{goto p
}
bx=m.G0
d=bx-464
m.G0=d
by= *_i32(a,uint32(l4))
if by<=0{goto q
}
bs=am
bt=d
r:m.G0=bt+464
return bs
p:base.Wasm_trap_unreachable()
for{}
q:L=Fn35508(m,d+400,l2,l3)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
N=Fn34278(m,64)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
if N!=0{goto s
}
t:bD= *_i32(a,uint32(l1))
O=Fn34278(m,64)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
if O!=0{goto u
}
v:Fn35252(m,bD,O,N,l4)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
f=d+248
al=0
*_i64(a,uint32(f)+24)=al
bI=0
*_u8(a,uint32(f)+20)=uint8(bI)
*_i64(a,uint32(f)+12)=4294967321
*_i64(a,uint32(f)+32)=al
*_i64(a,uint32(f)+40)=al
*_i64(a,uint32(f)+48)=4785074604081152
*_i32(a,uint32(f)+8)=d+300
*_i32(a,uint32(f)+4)=26253776
*_i32(a,uint32(f))=26253720
if 0<l3{goto w
}
x:bo=0
dz= *_i32(a,uint32(l4))
if dz<=bo{goto y
}
bp=bo
z:bq=d
br=bp
A:dA=Fn35414(m,f)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
dC=Fn35521(m,L)
a=m.M
dD=m.ExcPending
if dD==0{bs=br
bt=bq
goto r
}
a:return 0
s:bB=Fn35514(m,N,L)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
goto t
u:bF=Fn35514(m,O,L)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
goto v
w:P=d+148
g=am
B:an=l2+g<<1
h=int32(*_u16(a,uint32(an)))
if h&63488!=55296{i=h
goto b
}
if h&1024==0{goto C
}
if g==0{i=h
goto b
}
aq=int32(*_u16(a,uint32(an-2)))
if aq&64512!=55296{i=h
goto b
}
i=h+aq<<10-56613888
b:bJ= *_i32(a,uint32(l0)+160)
bK=Fn34578(m,bJ,i,f)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
if bK!=0{goto D
}
E:if uint32(i)<65536{goto F
}
bm=2
G:bn=bm+g
if bn<l3{g=bn
goto B
}
goto x
C:ao=g+1
if ao==l3{i=h
goto b
}
ap=int32(*_u16(a,uint32(l2+ao<<1)))
if ap&64512!=56320{i=h
goto b
}
i=h<<10+ap-56613888
goto b
D:b=d+200
ar=0
*_i32(a,uint32(b)+44)=ar
*_i32(a,uint32(b)+16)=f
*_i32(a,uint32(b))=26273368
if f==ar{goto H
}
bM=Fn35421(m,f)
a=m.M
*_i32(a,uint32(b)+20)=bM-1
bN= *_i32(a,uint32(b)+16)
bO=Fn35401(m,bN)
a=m.M
*_i32(a,uint32(b)+40)=bO
as=0
*_i32(a,uint32(b)+32)=as
*_i64(a,uint32(b)+24)= -4294967296
bP= *_i32(a,uint32(b)+20)
if bP<as{goto g
}
bQ= *_i32(a,uint32(b)+16)
at=0
bR=Fn35423(m,bQ,at)
a=m.M
*_i32(a,uint32(b)+32)=bR
bS= *_i32(a,uint32(b)+16)
bT=Fn35422(m,bS,at)
a=m.M
*_i32(a,uint32(b)+28)=bT
g:au=0
*_i32(a,uint32(b)+12)=au
*_i32(a,uint32(b)+36)=au
w= *_i32(a,uint32(b)+32)
bU= *_i32(a,uint32(b)+28)
if w<=bU{goto I
}
av= *_i32(a,uint32(b)+24)
bV= *_i32(a,uint32(b)+20)
if av<bV{goto J
}
S= *_i32(a,uint32(b)+36)
b0= *_i32(a,uint32(b)+40)
if b0<=S{ax=0
goto K
}
*_i32(a,uint32(b)+4)= -1
*_i32(a,uint32(b)+36)=S+1
b1= *_i32(a,uint32(b)+16)
b2= *_i32(a,uint32(b1)+44)
b3=Fn35883(m,b2,S)
a=m.M
T=b3
h: *_i32(a,uint32(b)+12)=T
ax=1
K:if ax!=0{goto i
}
L:dx=Fn35724(m,b)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
goto E
H: *_i32(a,uint32(b)+40)=0
bu=4294967295
*_i64(a,uint32(b)+20)=bu
*_i64(a,uint32(b)+28)=bu
goto g
I: *_i32(a,uint32(b)+8)=w
*_i32(a,uint32(b)+4)=w
*_i32(a,uint32(b)+32)=w+1
T=0
goto h
J:aw=1
Q=av+aw
*_i32(a,uint32(b)+24)=Q
bW= *_i32(a,uint32(b)+16)
bX=Fn35423(m,bW,Q)
a=m.M
*_i32(a,uint32(b)+32)=bX
bY= *_i32(a,uint32(b)+16)
bZ=Fn35422(m,bY,Q)
a=m.M
*_i32(a,uint32(b)+28)=bZ
R= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+8)=R
*_i32(a,uint32(b)+4)=R
*_i32(a,uint32(b)+32)=R+aw
T=0
goto h
i:k= *_i32(a,uint32(d)+204)
ay=0
*_i32(a,uint32(d)+144)=ay
b4= *_i32(a,uint32(l4))
if ay<b4{goto M
}
Fn35243(m,P,20637,20638,0,l4)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
b6= *_i32(a,uint32(l4))
if!(0<b6){*_i32(a,uint32(d)+144)=P
*_i32(a,uint32(P)+16)=20621
}
M:b7= *_i32(a,uint32(d)+144)
*_i32(a,uint32(b7)+20)=20621
U=d+144
x=0
b8=m.G0
c=b8-208
m.G0=c
b9= *_i32(a,uint32(l4))
if b9<=x{goto N
}
aX=x
O:m.G0=c+208
if aX==0{goto P
}
F=Fn35508(m,d+80,l2,g)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
cR=Fn35532(m,F,k)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
*_i32(a,uint32(d)+76)= -1
aY= *_i32(a,uint32(d)+144)
aZ=d+76
a0= *_i32(a,uint32(aZ))
a1=a0+1
a2= *_i32(a,uint32(aY)+28)
if a2<=a1{goto Q
}
cT= *_i32(a,uint32(aY))
a3=12
G=cT+a0*a3+a3
ac=a1
R:cU= *_i32(a,uint32(G))
if 0<=cU{goto S
}
a4=ac+1
if a4<a2{G=G+12
ac=a4
goto R
}
H=0
j:if H!=0{goto T
}
U:dd= *_i32(a,uint32(l1))
de= *_i32(a,uint32(dd)+24)
if de<4097{goto V
}
*_i32(a,uint32(l4))=16
W:df=Fn35521(m,F)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
X:bh= *_i32(a,uint32(d)+144)
if bh!=0{goto Y
}
Z:di=Fn35724(m,b)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
bq=d
br=0
goto A
N:e=c+144
ca=2
*_u16(a,uint32(e)+4)=uint16(ca)
*_i32(a,uint32(e))=26254004
if uint32(k)<=65535{goto aa
}
if 1114111<uint32(k){goto ab
}
cb=int32(uint32(k)>>10)-10304
*_u16(a,uint32(e)+6)=uint16(cb)
az=k&1023| -9216
aA=8
aB=66
ac: *_u16(a,uint32(e+aA))=uint16(az)
*_u16(a,uint32(e)+4)=uint16(aB)
ab:cc= *_i32(a,uint32(e)+8)
aC=int32(*_i16(a,uint32(e)+4))
*_i32(a,uint32(c)+80)=26254004
cd=2
*_u16(a,uint32(c)+84)=uint16(cd)
aD= *_i32(a,uint32(l0)+156)
ce= *_i32(a,uint32(aD))
cf= *_i32(a,uint32(ce)+12)
cg=m.T0[cf].(func(*base.Module,int32,int32,int32,int32)int32)(m,aD,e,c+80,l4)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
ci= *_i32(a,uint32(l4))
if 0<ci{n=x
goto c
}
aE=int32(*_u16(a,uint32(c)+84))
if aE&1!=0{goto ad
}
aF= *_i32(a,uint32(c)+96)
V=base.I32_extend16_s(aE)
aG=V&2
if aG!=0{goto ae
}
y=aF
af:o=int32(*_u16(a,uint32(y)))
cj= *_i32(a,uint32(c)+88)
if V<0{goto ag
}
z=V>>5
ah:if z==1{goto ai
}
if o&64512!=55296{goto aj
}
aH=2
if aG!=0{goto ak
}
aI=aF+aH
al:aJ=int32(*_u16(a,uint32(aI)))
if aJ&64512!=56320{goto am
}
A=aH
B=o<<10+aJ-56613888
e:if l3<=g{goto an
}
if aC<0{goto ao
}
C=aC>>5
ap:D=g
l=A
W=B
aq:aK=1
p=D+aK
q=int32(*_u16(a,uint32(l2+D<<(uint(aK)%32))))
if q&64512!=55296{r=q
j=p
goto f
}
if p==l3{r=q
j=p
goto f
}
aL=int32(*_u16(a,uint32(l2+p<<1)))
if aL&64512!=56320{r=q
j=p
goto f
}
r=q<<10+aL-56613888
j=D+2
f:if r==W{goto ar
}
ck=Fn35532(m,e,r)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
u=l
v=W
d:if j<l3{D=j
l=u
W=v
goto aq
}
n=0
c:cL=Fn35521(m,c+80)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
cN=Fn35521(m,e)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
aX=n
goto O
aa:az=k
aA=6
aB=34
goto ac
ad: *_i32(a,uint32(l4))=7
n=x
goto c
ae:y=c+86
goto af
ag:z=cj
goto ah
ai:A=1
B=o
goto e
aj:A=1
B=o
goto e
ak:aI=c+88
goto al
am:A=1
B=o
goto e
an:n=0
goto c
ao:C=cc
goto ap
as:X=0
aO=l2+j<<1
cm=Fn35502(m,e,aO,X,l3-j)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
*_i32(a,uint32(c)+8)=aO
co= *_i32(a,uint32(e)+8)
aP=int32(*_i16(a,uint32(e)+4))
if aP<0{goto at
}
aQ=aP>>5
au:if aQ==C{goto av
}
*_i32(a,uint32(c)+16)=26254004
cv=2
*_u16(a,uint32(c)+20)=uint16(cv)
aR= *_i32(a,uint32(l0)+156)
cw= *_i32(a,uint32(aR))
cx= *_i32(a,uint32(cw)+12)
cy=m.T0[cx].(func(*base.Module,int32,int32,int32,int32)int32)(m,aR,e,c+16,l4)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
cA= *_i32(a,uint32(l4))
if 0<cA{ab=X
goto k
}
*_i32(a,uint32(c)+12)=l2+g<<1
Y=c+16
aS=0
cB= *_i32(a,uint32(Y)+8)
aT=int32(*_i16(a,uint32(Y)+4))
if aT<aS{goto aw
}
aU=aT>>5
ax:cC= *_i32(a,uint32(c+12))
cD=Fn35535(m,Y,aS,aU,cC,0,l3-g)
a=m.M
cE= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+4)=cE
if cD!=0{ab=X
goto k
}
aV=int32(*_u16(a,uint32(e)+4))
Z=base.I32_extend16_s(aV)
if aV&17!=0{aa=0
goto l
}
if Z&2!=0{aa=c+150
goto l
}
cF= *_i32(a,uint32(e)+16)
aa=cF
l:cG= *_i32(a,uint32(e)+8)
if Z<0{goto ay
}
aW=Z>>5
az:cH=Fn34263(m,l0,U,aa+C<<1,aW-C,l4)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
ab=cH
k:cJ=Fn35521(m,c+16)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
n=ab
goto c
ar:if l==z{goto as
}
aM=1
s=l+aM
t=int32(*_u16(a,uint32(y+l<<(uint(aM)%32))))
if t&64512!=55296{goto aA
}
if s==z{goto aB
}
aN=int32(*_u16(a,uint32(y+s<<1)))
if aN&64512!=56320{goto aC
}
u=l+2
v=t<<10+aN-56613888
goto d
aA:u=s
v=t
goto d
aB:u=s
v=t
goto d
aC:u=s
v=t
goto d
at:aQ=co
goto au
av:cp=2
*_u16(a,uint32(c)+20)=uint16(cp)
*_i32(a,uint32(c)+16)=26254004
E=Fn34278(m,64)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
if E!=0{goto aD
}
aE:Fn31904(m,U,c+16,E,l4)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
ct=Fn35521(m,c+16)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
n=U
goto c
aD:cr=2
*_u16(a,uint32(E)+4)=uint16(cr)
*_i32(a,uint32(E))=26254004
goto aE
aw:aU=cB
goto ax
ay:aW=cG
goto az
m:bi= *_i32(a,uint32(d)+144)
if bi!=0{goto aF
}
aG:K= *_i32(a,uint32(b)+32)
dn= *_i32(a,uint32(b)+28)
if K<=dn{goto aH
}
bj= *_i32(a,uint32(b)+24)
do= *_i32(a,uint32(b)+20)
if bj<do{goto aI
}
aj= *_i32(a,uint32(b)+36)
dt= *_i32(a,uint32(b)+40)
if dt<=aj{bl=0
goto aJ
}
*_i32(a,uint32(b)+4)= -1
*_i32(a,uint32(b)+36)=aj+1
du= *_i32(a,uint32(b)+16)
dv= *_i32(a,uint32(du)+44)
dw=Fn35883(m,dv,aj)
a=m.M
ak=dw
n: *_i32(a,uint32(b)+12)=ak
bl=1
aJ:if bl!=0{goto i
}
goto L
V:dk=Fn35521(m,F)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
goto m
P:cP= *_i32(a,uint32(l4))
if 0<cP{goto X
}
goto m
Q:H=0
goto j
S: *_i32(a,uint32(aZ))=ac
H=G
goto j
T:a5=H
aK:cV= *_i32(a,uint32(a5)+4)
ad=Fn35514(m,d+12,cV)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
a6=Fn34278(m,64)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
if a6==0{goto aL
}
ae=Fn35514(m,a6,F)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
a7=0
c1= *_i32(a,uint32(d)+20)
a8=int32(*_i16(a,uint32(d)+16))
if a8<a7{goto aM
}
a9=a8>>5
aN:c2=Fn35560(m,ae,ad,a7,a9)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
c4= *_i32(a,uint32(l1))
af=Fn34278(m,64)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
if af!=0{goto aO
}
aP:Fn35252(m,c4,af,ae,l4)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
ba= *_i32(a,uint32(d)+144)
bb=d+76
bc= *_i32(a,uint32(bb))
bd=bc+1
be= *_i32(a,uint32(ba)+28)
if be<=bd{goto aQ
}
c9= *_i32(a,uint32(ba))
bf=12
I=c9+bc*bf+bf
ag=bd
aR:da= *_i32(a,uint32(I))
if 0<=da{goto aS
}
bg=ag+1
if bg<be{I=I+12
ag=bg
goto aR
}
J=0
o:db=Fn35521(m,ad)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
if J!=0{a5=J
goto aK
}
goto U
aL: *_i32(a,uint32(l4))=7
cY=Fn35521(m,ad)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
goto W
aM:a9=c1
goto aN
aO:c6=Fn35514(m,af,ae)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
goto aP
aQ:J=0
goto o
aS: *_i32(a,uint32(bb))=ag
J=I
goto o
Y:Fn35245(m,bh)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
goto Z
aF:Fn35245(m,bi)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
goto aG
aH: *_i32(a,uint32(b)+8)=K
*_i32(a,uint32(b)+4)=K
*_i32(a,uint32(b)+32)=K+1
ak=0
goto n
aI:bk=1
ah=bj+bk
*_i32(a,uint32(b)+24)=ah
dp= *_i32(a,uint32(b)+16)
dq=Fn35423(m,dp,ah)
a=m.M
*_i32(a,uint32(b)+32)=dq
dr= *_i32(a,uint32(b)+16)
ds=Fn35422(m,dr,ah)
a=m.M
*_i32(a,uint32(b)+28)=ds
ai= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+8)=ai
*_i32(a,uint32(b)+4)=ai
*_i32(a,uint32(b)+32)=ai+bk
ak=0
goto n
F:bm=1
goto G
y:bp=l1
goto z
}
func Fn35938(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aG,aH,x,f,aI,aJ,z,aK,c,e,af,d,y,A,aL,aM int32
var l,aN,aO,ag,ah,n,B,C,D,ai,E,F,G,i,o,H int32
var aj,aP,aQ,aR,aS,aT,aU,ak,aV,aW,p,aX,aY,al,am,q int32
var I,J,K,an,L,N,O,j,r,P,ao,aZ,a0,a1,a2,a3 int32
var a4,ap,a5,a6,a7,Q,R,aq,s,S,ar,T,U,V,as,W int32
var at,au,g,t,av,a8,a9,ba,bb,aw,bc,bd,be,bf,X,ax int32
var bg,bh,bi,bj,bk,ay,bl,bm,u,bn,bo,az,aA,v,Y,Z int32
var aa,aB,ab,ac,ad,k,w,ae,aC,bp,bq,br,bs,bt,bu,aD int32
var h,bv,aE,b,bw,aF int32
aG=m.G0
aH=m.G4
if aG-aH<65536{goto j
}
x=m.G0
f=x+ -64
m.G0=f
aI=int32(*(*uint8)(unsafe.Add(a,_consts[156])))
if aI&1!=0{goto k
}
l:z=Fn36095(m,l1)
a=m.M
aK=m.ExcPending
if aK!=0{goto b
}
if z==0{goto m
}
c=z
e=0
c:af=int32(*_u8(a,uint32(c)))
switch af-32{case 0:X=e
goto i
case 1,2,3,4,5,6,7:goto n
case 8:goto o
case 9:goto p
default:}
if af==0{goto q
}
n:bg=int32(*(*uint8)(unsafe.Add(a,_consts[156])))
if bg&1!=0{goto r
}
s:bi=Fn37997(m,c)
a=m.M
bj=Fn35940(m,l0,c)
a=m.M
bk=m.ExcPending
if bk!=0{goto b
}
if bj== -1{b= -1
goto a
}
ay=c+bi
if e!=0{c=ay
goto c
}
h=ay
d:bv=int32(*_u8(a,uint32(h)))
if bv!=0{goto t
}
aE=0
u:b=aE
a:Fn36083(m,z,0)
a=m.M
bw=m.ExcPending
if bw!=0{goto b
}
aF=b
v:m.G0=f- -64
return aF
j:base.Wasm_trap_unreachable()
for{}
k: *_i32(a,uint32(f)+48)=l1
Fn36001(m,1,9830029,x+-16)
a=m.M
aJ=m.ExcPending
if aJ==0{goto l
}
b:return 0
m:aF= -10
goto v
w:bl=int32(*(*uint8)(unsafe.Add(a,_consts[156])))
if bl&1!=0{goto x
}
y: *_i32(a,uint32(f)+16)=161
u= -1
bn=Fn36067(m,l0,8390835,x+-48)
a=m.M
bo=m.ExcPending
if bo!=0{goto b
}
if bn== -1{b=u
goto a
}
az=int32(*_u8(a,uint32(d)))
if az==0{b=u
goto a
}
aA=1
Y=aA
aa=aA
ab=d
ad=az
v=Y
Z=aa
aB=ab
ac=ad
z:if Z&1==0{k=v
goto e
}
switch ac&255-40{case 0:goto A
case 1:goto B
default:k=v
}
e:w=aB+base.B2i32(k!=0)
ae=int32(*_u8(a,uint32(w)))
if k!=0{goto C
}
D:if ae&255==0{b=u
goto a
}
bp=0
*_u8(a,uint32(w))=uint8(bp)
bq=Fn35939(m,l0,d,161)
a=m.M
br=m.ExcPending
if br!=0{goto b
}
if bq== -1{b=u
goto a
}
bs=41
*_u8(a,uint32(w))=uint8(bs)
bt=Fn36067(m,l0,8390571,0)
a=m.M
bu=m.ExcPending
if bu!=0{goto b
}
if bt== -1{b=u
goto a
}
aD=w+1
if e!=0{c=aD
goto c
}
h=aD
goto d
E:b= -1
goto a
q:if e!=0{b= -1
goto a
}
h=c
goto d
i:ax=c+1
if X!=0{c=ax
e=X
goto c
}
h=ax
goto d
p:bc=int32(*(*uint8)(unsafe.Add(a,_consts[156])))
if bc&1!=0{goto F
}
G:be=Fn36067(m,l0,9165802,0)
a=m.M
bf=m.ExcPending
if bf!=0{goto b
}
if be== -1{b= -1
goto a
}
X=e-1
goto i
o:d=c+2
H:y=d-1
A=int32(*_u8(a,uint32(y)))
switch A-9{case 0,1,23:goto I
case 2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,25,26,27,28,30:goto J
case 24:goto K
case 29:goto L
case 31:goto E
default:}
if A==124{goto w
}
J:a5=int32(*(*uint8)(unsafe.Add(a,_consts[156])))
if a5&1!=0{goto M
}
Q=A
N:R= -1
if Q&255==0{b=R
goto a
}
aq=1
S=aq
T=y
V=Q
W=aq
s=S
ar=T
U=V
as=W
O:at=1
au=as^at
if au&at!=0{g=s
goto f
}
switch U&255-40{case 0:goto P
case 1:goto Q
default:g=s
}
f:t=ar+base.B2i32(g!=0)
av=int32(*_u8(a,uint32(t)))
if av!=0{goto R
}
S:if g!=0{b=R
goto a
}
a8=0
*_u8(a,uint32(t))=uint8(a8)
a9=Fn35940(m,l0,y)
a=m.M
ba=m.ExcPending
if ba!=0{goto b
}
if a9== -1{b=R
goto a
}
bb=41
*_u8(a,uint32(t))=uint8(bb)
aw=t+1
if e!=0{c=aw
goto c
}
h=aw
goto d
K:aV=int32(*(*uint8)(unsafe.Add(a,_consts[156])))
if aV&1!=0{goto T
}
U: *_i32(a,uint32(f)+32)=162
p= -1
aX=Fn36067(m,l0,8390835,x+-32)
a=m.M
aY=m.ExcPending
if aY!=0{goto b
}
if aX== -1{b=p
goto a
}
al=int32(*_u8(a,uint32(d)))
if al==0{b=p
goto a
}
am=1
I=am
K=am
L=d
O=al
q=I
J=K
an=L
N=O
V:if J&1==0{j=q
goto g
}
switch N&255-40{case 0:goto W
case 1:goto X
default:j=q
}
g:r=an+base.B2i32(j!=0)
P=int32(*_u8(a,uint32(r)))
if j!=0{goto Y
}
Z:if P&255==0{b=p
goto a
}
aZ=0
*_u8(a,uint32(r))=uint8(aZ)
a0=Fn35939(m,l0,d,162)
a=m.M
a1=m.ExcPending
if a1!=0{goto b
}
if a0== -1{b=p
goto a
}
a2=41
*_u8(a,uint32(r))=uint8(a2)
a3=Fn36067(m,l0,8390571,0)
a=m.M
a4=m.ExcPending
if a4!=0{goto b
}
if a3== -1{b=p
goto a
}
ap=r+1
if e!=0{c=ap
goto c
}
h=ap
goto d
L:aL=int32(*(*uint8)(unsafe.Add(a,_consts[156])))
if aL&1!=0{goto aa
}
ab: *_i32(a,uint32(f))=160
l= -1
aN=Fn36067(m,l0,8390835,f)
a=m.M
aO=m.ExcPending
if aO!=0{goto b
}
if aN== -1{b=l
goto a
}
ag=int32(*_u8(a,uint32(d)))
if ag==0{b=l
goto a
}
ah=1
B=ah
D=ah
E=d
G=ag
n=B
C=D
ai=E
F=G
ac:if C&1==0{i=n
goto h
}
switch F&255-40{case 0:goto ad
case 1:goto ae
default:i=n
}
h:o=ai+base.B2i32(i!=0)
H=int32(*_u8(a,uint32(o)))
if i!=0{goto af
}
ag:if H&255==0{b=l
goto a
}
aP=0
*_u8(a,uint32(o))=uint8(aP)
aQ=Fn35939(m,l0,d,160)
a=m.M
aR=m.ExcPending
if aR!=0{goto b
}
if aQ== -1{b=l
goto a
}
aS=41
*_u8(a,uint32(o))=uint8(aS)
aT=Fn36067(m,l0,8390571,0)
a=m.M
aU=m.ExcPending
if aU!=0{goto b
}
if aT== -1{b=l
goto a
}
ak=o+1
if e!=0{c=ak
goto c
}
h=ak
goto d
I:d=d+1
goto H
aa:Fn36001(m,1,9777089,0)
a=m.M
aM=m.ExcPending
if aM!=0{goto b
}
goto ab
ae:i=n-1
goto h
ad:i=n+1
goto h
af:aj=255
if H&aj!=0{B=i
D=C^1|base.B2i32(F&aj!=92)
E=o
G=H
n=B
C=D
ai=E
F=G
goto ac
}
goto ag
T:Fn36001(m,1,9774633,0)
a=m.M
aW=m.ExcPending
if aW!=0{goto b
}
goto U
X:j=q-1
goto g
W:j=q+1
goto g
Y:ao=255
if P&ao!=0{I=j
K=J^1|base.B2i32(N&ao!=92)
L=r
O=P
q=I
J=K
an=L
N=O
goto V
}
goto Z
M:Fn36001(m,1,9761641,0)
a=m.M
a6=m.ExcPending
if a6!=0{goto b
}
a7=int32(*_u8(a,uint32(y)))
Q=a7
goto N
Q:g=s-1
goto f
P:g=s+1
goto f
R:if g!=0{S=g
T=t
V=av
W=base.B2i32(U&255!=92)|au
s=S
ar=T
U=V
as=W
goto O
}
goto S
F:Fn36001(m,1,9763532,0)
a=m.M
bd=m.ExcPending
if bd!=0{goto b
}
goto G
r:Fn36001(m,1,9727511,0)
a=m.M
bh=m.ExcPending
if bh!=0{goto b
}
goto s
x:Fn36001(m,1,9774735,0)
a=m.M
bm=m.ExcPending
if bm!=0{goto b
}
goto y
B:k=v-1
goto e
A:k=v+1
goto e
C:aC=255
if ae&aC!=0{Y=k
aa=Z^1|base.B2i32(ac&aC!=92)
ab=w
ad=ae
v=Y
Z=aa
aB=ab
ac=ad
goto z
}
goto D
t:aE= -1
goto u
}
func Fn35939(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var A,g,B,C,D,t,i,u,b,v,E,h,w,j,x,k int32
var l,n,e,o,p,q,c,f,r,s,F,G,H,y,z,d int32
A=m.G0
g=A-16
m.G0=g
B=int32(*(*uint8)(unsafe.Add(a,_consts[156])))
if B&1!=0{goto e
}
f:D=int32(*_u8(a,uint32(l1)))
t=l1
i=D
u=base.B2i32(l2!=162)
g:if i&255==0{goto c
}
b=t+1
v=i
h:switch v&255{case 0:goto c
default:case 9,10,32:goto i
}
h= -1
w=int32(*_u8(a,uint32(b)))
if w==0{d=h
goto a
}
j=1
k=b
n=j
o=j
q=w
x=k
l=n
e=o
p=q
j:if l&1==0{c=e
goto b
}
switch p&255-40{case 0:goto k
case 1:goto l
default:c=e
}
b:f=x+base.B2i32(c!=0)
r=int32(*_u8(a,uint32(f)))
if c!=0{goto m
}
d:if r==0{d=h
goto a
}
s=int32(*_u8(a,uint32(f)+1))
F=0
*_u8(a,uint32(f)+1)=uint8(F)
G=Fn35938(m,l0,b-j)
a=m.M
H=m.ExcPending
if H!=0{goto n
}
if G== -1{d=h
goto a
}
y=1
z=f+y
*_u8(a,uint32(z))=uint8(s)
if l2!=162{t=z
i=s
u=y
goto g
}
if s&255!=0{d=h
goto a
}
o:d=0
a:m.G0=g+16
return d
e: *_i32(a,uint32(g))=l1
Fn36001(m,1,9829072,g)
a=m.M
C=m.ExcPending
if C==0{goto f
}
n:return 0
c:if u&1==0{d= -1
goto a
}
goto o
i:E=int32(*_u8(a,uint32(b)))
b=b+1
v=E
goto h
l:c=e-1
goto b
k:c=e+1
goto b
m:if r!=0{k=f
n=l^1|base.B2i32(p&255!=92)
o=c
q=r
x=k
l=n
e=o
p=q
goto j
}
goto d
goto d
}
func Fn36858(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var ae,bg,b,bh,J,af,bi,T,bj,U,bk,bl,bm,K,bn,V int32
var bo,bp,bq,L,br,W,bs,bt,bu,ag,bv,bw,N,X,ah,bx int32
var by,bz,ai,E,aj,bA,ak,al,am,an,ao,t,j,F,ap,O int32
var bB,Y,aq,ar,as,at,bC,au,av,u,k,e,v,bD,aw,ax int32
var ay,az,aA,bE,aB,aC,w,l,x,f,bF,aD,aE,aF,aG,aH int32
var bG,aI,aJ,y,n,z,g,bH,aK,aL,aM,aN,aO,bI,aP,aQ int32
var A,o,B,h,bJ,aR,aS,aT,aU,aV,bK,aW,aX,p,G,q int32
var i,bL,aY,aZ,a0,a1,bM,Z,a2,a3,a4,a5,H,r,a6,d int32
var aa,bN,bO,bP,ab,C,ac,c,bQ,bR,D,bS,bT,P,bU,a7 int32
var bV,bW,a8,a9,bX,bY,bZ,ba,b0,bb,bc,b1,b2,b3,bd,b4 int32
var be,b5,b6,b7,b8,b9,ca,cb,Q,bf,I,cc,s,cd,ce,cf int32
var ad,cg,R int32
var S int64
_,_,_,_,_,_,_,_,_=bv,bC,bE,bG,bI,bK,bM,b6,cg
ae=0
bg=m.G0
b=bg-288
m.G0=b
switch l0-1{case 0:goto t
case 1:goto u
default:}
*(*int32)(unsafe.Add(a,_consts[157]))=5
b:R=0
e:m.G0=b+288
return R
v: *(*int32)(unsafe.Add(a,_consts[157]))=28
goto b
u:if uint32(l2-129)<=4294967165{goto w
}
S=0
*_i64(a,uint32(b)+216)=S
*_i64(a,uint32(b)+208)=S
*_i64(a,uint32(b)+200)=S
*_i64(a,uint32(b)+192)=S
N=l1
X=ae
x:ah=b+192+X
bx=int32(*_u8(a,uint32(N+1)))
by= *_i32(a,uint32(ah))
bz=int32(*_u8(a,uint32(N)))
*_i32(a,uint32(ah))=bx|(by|bz<<8)
ai=X+4
if ai!=32{N=N+2
X=ai
goto x
}
E= *_i32(a,uint32(b)+192)
aj=base.B2i32(E!=0)
bA= *_i32(a,uint32(b)+196)
if bA!=0{goto y
}
if E!=0{goto z
}
ao=2
A:t=ao
j=aj
F=ae
ap=1
O= -1
B:bB= *_i32(a,uint32(b)+200)
if bB!=0{goto C
}
at=1
bC=base.B2i32(j== -1)
if j== -1{goto D
}
au=t+at
E:if j== -1{goto F
}
av=j
G:u=O
k=au
e=av
v=F
h:bD= *_i32(a,uint32(b)+204)
if bD!=0{goto H
}
aA=1
bE=base.B2i32(e== -1)
if e== -1{goto I
}
aB=k+aA
J:if e== -1{goto K
}
aC=e
L:w=u
l=aB
x=v
f=aC
i:bF= *_i32(a,uint32(b)+208)
if bF!=0{goto M
}
aH=1
bG=base.B2i32(f== -1)
if f== -1{goto N
}
aI=l+aH
O:if f== -1{goto P
}
aJ=f
Q:y=w
n=aI
z=x
g=aJ
j:bH= *_i32(a,uint32(b)+212)
if bH!=0{goto R
}
aO=1
bI=base.B2i32(g== -1)
if g== -1{goto S
}
aP=n+aO
T:if g== -1{goto U
}
aQ=g
V:A=y
o=aP
B=z
h=aQ
k:bJ= *_i32(a,uint32(b)+216)
if bJ!=0{goto W
}
aV=1
bK=base.B2i32(h== -1)
if h== -1{goto X
}
aW=o+aV
Y:if h== -1{goto Z
}
aX=h
aa:p=A
G=aW
q=B
i=aX
l:bL= *_i32(a,uint32(b)+220)
if bL!=0{goto ab
}
a1=1
bM=base.B2i32(i== -1)
if i== -1{goto ac
}
Z=G+a1
ad:a2=base.B2i32(p== -1)|base.B2i32(uint32(q)<uint32(Z))
if a2!=0{goto ae
}
a3=q
af:if i== -1{goto ag
}
a4=i
ah:if a2!=0{goto ai
}
a5=p
aj:H=a5
r=a3
m:if uint32(r)<2{goto ak
}
a6=H
al:if H!= -1{goto am
}
d=H
an:aa=d+r
if d== -1{goto n
}
if 0<d{goto n
}
if 0<aa{goto ao
}
n: *_i32(a,uint32(b)+176)=E
bN=Fn36869(m,b+224,8433090,b+176)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
ab=bN+(b+224)
o:C=1
ac=b+192|4
c=ab
ap:if d== -1{goto f
}
if C<d{goto f
}
if aa<=C{goto f
}
if C!=d{Q=c
goto p
}
bQ=58
*_u8(a,uint32(c))=uint8(bQ)
Q=c+1
p:bf=C+1
if bf!=8{C=bf
ac=ac+4
c=Q
goto ap
}
I=Q
aq:if d== -1{s=I
goto q
}
if aa!=8{s=I
goto q
}
cc=58
*_u8(a,uint32(I))=uint8(cc)
s=I+1
q:cd=0
*_u8(a,uint32(s))=uint8(cd)
if l2== -1{ad=s
goto r
}
if l2==128{ad=s
goto r
}
*_i32(a,uint32(b)+80)=l2
ce=Fn36869(m,s,8444724,b+80)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
ad=ce+s
r:if uint32(l4)<uint32(ad-(b+224)){goto ar
}
cg=Fn37985(m,l3,b+224)
a=m.M
R=l3
goto e
t:if 32<uint32(l2){goto v
}
if uint32(l4)<6{goto c
}
bh=int32(*_u8(a,uint32(l1)))
*_i32(a,uint32(b)+64)=bh
J=l3+l4
af=Fn36869(m,l3,8447544,b- -64)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
T=l3+af
if uint32(J-T)<6{goto c
}
if af!=0{goto as
}
U=l3
at:bk=int32(*_u8(a,uint32(l1)+1))
*_i32(a,uint32(b)+48)=bk
bl=Fn36869(m,U,8447544,b+48)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
K=bl+U
if uint32(J-K)<6{goto c
}
if K!=l3{goto au
}
V=l3
av:bo=int32(*_u8(a,uint32(l1)+2))
*_i32(a,uint32(b)+32)=bo
bp=Fn36869(m,V,8447544,b+32)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
L=bp+V
if uint32(J-L)<6{goto c
}
if L!=l3{goto aw
}
W=l3
ax:bs=int32(*_u8(a,uint32(l1)+3))
*_i32(a,uint32(b)+16)=bs
bt=Fn36869(m,W,8447544,b+16)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
if l2==32{R=l3
goto e
}
ag=bt+W
if uint32(J-ag)<5{goto c
}
*_i32(a,uint32(b))=l2
bv=Fn36869(m,ag,8444724,b)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
R=l3
goto e
c: *(*int32)(unsafe.Add(a,_consts[157]))=35
goto b
a:return 0
as:bj=46
*_u8(a,uint32(T))=uint8(bj)
U=T+1
goto at
au:bn=46
*_u8(a,uint32(K))=uint8(bn)
V=K+1
goto av
aw:br=46
*_u8(a,uint32(L))=uint8(br)
W=L+1
goto ax
w: *(*int32)(unsafe.Add(a,_consts[157]))=28
goto b
y:ak= -1
al=0
am=base.B2i32(E==al)
if E!=0{goto ay
}
an=al
az:t=am
j=ak
F=am
ap=aj
O=an
goto B
ay:an=ak
goto az
z:ao=1
goto A
C:Y= -1
if j==Y{u=O
k=t
e=Y
v=F
goto h
}
aq=ap|base.B2i32(uint32(F)<uint32(t))
if aq!=0{goto aA
}
ar=O
aB:if aq!=0{goto aC
}
as=F
aD:u=ar
k=t
e=Y
v=as
goto h
aA:ar=j
goto aB
aC:as=t
goto aD
D:au=at
goto E
F:av=2
goto G
H:aw= -1
if e==aw{w=u
l=k
x=v
f=aw
goto i
}
ax=base.B2i32(u== -1)|base.B2i32(uint32(v)<uint32(k))
if ax!=0{goto aE
}
ay=u
aF:if ax!=0{goto aG
}
az=v
aH:w=ay
l=k
x=az
f= -1
goto i
aE:ay=e
goto aF
aG:az=k
goto aH
I:aB=aA
goto J
K:aC=3
goto L
M:aD= -1
if f==aD{y=w
n=l
z=x
g=aD
goto j
}
aE=base.B2i32(w== -1)|base.B2i32(uint32(x)<uint32(l))
if aE!=0{goto aI
}
aF=w
aJ:if aE!=0{goto aK
}
aG=x
aL:y=aF
n=l
z=aG
g= -1
goto j
aI:aF=f
goto aJ
aK:aG=l
goto aL
N:aI=aH
goto O
P:aJ=4
goto Q
R:aK= -1
if g==aK{A=y
o=n
B=z
h=aK
goto k
}
aL=base.B2i32(y== -1)|base.B2i32(uint32(z)<uint32(n))
if aL!=0{goto aM
}
aM=y
aN:if aL!=0{goto aO
}
aN=z
aP:A=aM
o=n
B=aN
h= -1
goto k
aM:aM=g
goto aN
aO:aN=n
goto aP
S:aP=aO
goto T
U:aQ=5
goto V
W:aR= -1
if h==aR{p=A
G=o
q=B
i=aR
goto l
}
aS=base.B2i32(A== -1)|base.B2i32(uint32(B)<uint32(o))
if aS!=0{goto aQ
}
aT=A
aR:if aS!=0{goto aS
}
aU=B
aT:p=aT
G=o
q=aU
i= -1
goto l
aQ:aT=h
goto aR
aS:aU=o
goto aT
X:aW=aV
goto Y
Z:aX=6
goto aa
ab:if i== -1{H=p
r=q
goto m
}
aY=base.B2i32(p== -1)|base.B2i32(uint32(q)<uint32(G))
if aY!=0{goto aU
}
aZ=p
aV:if aY!=0{goto aW
}
a0=q
aX:H=aZ
r=a0
goto m
aU:aZ=i
goto aV
aW:a0=G
goto aX
ac:Z=a1
goto ad
ae:a3=Z
goto af
ag:a4=7
goto ah
ai:a5=a4
goto aj
ak:a6= -1
goto al
am:d=a6
goto an
ao:if d!=0{ab=b+224
goto o
}
bP=58
*_u8(a,uint32(b)+224)=uint8(bP)
ab=b+224|1
goto o
f:bR=58
*_u8(a,uint32(c))=uint8(bR)
D=c+1
if d!=0{goto d
}
if C!=6{goto d
}
if r==6{goto s
}
if base.B2i32(r!=7)==0{goto aY
}
aZ:if r!=5{goto d
}
bT= *_i32(a,uint32(b)+212)
if bT!=65535{goto d
}
s:P=b+274
if uint32(P-D)<6{goto g
}
bU=int32(*_u8(a,uint32(l1)+12))
*_i32(a,uint32(b)+144)=bU
a7=Fn36869(m,D,8447544,b+144)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
bW=46
*_u16(a,uint32(c+a7)+1)=uint16(bW)
a8=a7+2
a9=c+a8
if uint32(P-a9)<6{goto g
}
bX=int32(*_u8(a,uint32(l1)+13))
*_i32(a,uint32(b)+128)=bX
bY=Fn36869(m,a9,8447544,b+128)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
ba=bY+a8
b0=46
*_u16(a,uint32(c+ba))=uint16(b0)
bb=ba+1
bc=c+bb
if uint32(P-bc)<6{goto g
}
b1=int32(*_u8(a,uint32(l1)+14))
*_i32(a,uint32(b)+112)=b1
b2=Fn36869(m,bc,8447544,b+112)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
bd=b2+c+bb
b4=46
*_u16(a,uint32(bd))=uint16(b4)
be=bd+1
if 5<uint32(P-be){goto a0
}
g: *(*int32)(unsafe.Add(a,_consts[157]))=35
goto b
d:b9= *_i32(a,uint32(ac))
*_i32(a,uint32(b)+160)=b9
ca=Fn36869(m,D,8433090,b+160)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
Q=ca+D
goto p
aY:bS= *_i32(a,uint32(b)+220)
if bS!=1{goto s
}
goto aZ
a0:b5=int32(*_u8(a,uint32(l1)+15))
*_i32(a,uint32(b)+96)=b5
b6=Fn36869(m,be,8447544,b+96)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
b8=Fn37997(m,D)
a=m.M
I=b8+D
goto aq
ar: *(*int32)(unsafe.Add(a,_consts[157]))=35
goto b
}
func Fn37134(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var a0,b,a1,v,W,X,Y,J,K,g,L,a2,c,a3,h,a4 int32
var a5,a6,a7,Z,a8,a9,w,ba,bb,aa,bc,x,bd,be,bf,bg int32
var f,bh,bi,bj,ab,bk,ac,ad,bl,bm,ae,bn,bo,y,bp,af int32
var bq,br,bs,bt,n,bu,ag,ah,N,O,ai,bv,aj,z,ak,P int32
var Q,al,bw,am,A,o,bx,an,by,bz,bA,R,bB,ao,ap,aq int32
var bC,bD,ar,bE,bF,bG,bH,p,as,at,bI,bJ,bK,bL,au,bM int32
var av,B,bN,bO,C,bP,bQ,bR,D,aw,ax,ay,q,bS,r,s int32
var az,aA,S,t,E,d,k,aB,aC,aD,bT,aE,bU,bV,bW,aF int32
var aG,bX,e,aH,aI,aJ,aK,aL,aM,bY,aN,bZ,aO,aP,b0,F int32
var aQ,T,G,aR,U,H,b1,aS,I,V,aT,aU,aV,aW,u,l int32
var aX,aY,i,j,aZ,b2,b3,b4,b5,b6,b7 int32
var b8,b9,ca,cb,cc,cd,ce int64
a0=m.G0
b=a0-16
m.G0=b
*_i32(a,uint32(b)+12)=l1
a1= *_i32(a,uint32(l0)+8)
v=a1
v:W=int32(*_u8(a,uint32(v)))
X=W-9
if 23<uint32(X){goto k
}
if int32(1)<<(uint(X)%32)&8388627==0{goto k
}
Y=v+1
*_i32(a,uint32(l0)+8)=Y
v=Y
goto v
w:if l1!=0{J=0
goto l
}
if W!=64{J=0
goto l
}
*_i32(a,uint32(l0)+8)=v+1
J=2
l:K=l1
g=J
x:if K==0{goto y
}
c=K
z:a3= *_i32(a,uint32(l0)+8)
h=a3+1
A:a4=int32(*_u8(a,uint32(h-1)))
switch a4-9{case 0,1,4,23:goto B
default:case 31:goto C
case 49:goto D
}
bD= *_i32(a,uint32(l0)+20)
ar=Fn37105(m,bD,b+12)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
bF= *_i32(a,uint32(b)+12)
if bF==0{goto E
}
if ar!=0{goto F
}
p=0
G:as= *_i32(a,uint32(l0)+28)
at= *_i32(a,uint32(b)+12)
if g==2{goto H
}
bK=Fn37127(m,l0,as,2,at,p,l2)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
if bK!=0{s=p
goto d
}
h: *_i32(a,uint32(b)+12)=0
e:bR= *_i32(a,uint32(l0)+8)
D=bR
I:aw=int32(*_u8(a,uint32(D)))
ax=aw-9
if 23<uint32(ax){goto m
}
if int32(1)<<(uint(ax)%32)&8388627==0{goto m
}
ay=D+1
*_i32(a,uint32(l0)+8)=ay
D=ay
goto I
k:goto w
b:m.G0=b+16
return
c:aZ= *_i32(a,uint32(b)+12)
if aZ!=0{goto J
}
K:if i!=0{goto L
}
n:if j==0{goto b
}
b6= *(*int32)(unsafe.Add(a,_consts[35]))
m.T0[b6].(func(*base.Module,int32))(m,j)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
goto b
m:if aw!=91{goto b
}
az=D
M:aA=1
S=az+aA
t=aA
E=S
o: *_i32(a,uint32(l0)+8)=E
d=E
N:k=int32(*_u8(a,uint32(d)))
switch k-34{case 0:goto O
case 1,2,3,4:u=k
l=d
goto f
case 5:goto P
default:}
switch k-91{case 0:goto Q
case 1:u=k
l=d
goto f
case 2:goto R
default:}
if k!=0{u=k
l=d
goto f
}
H=0
Fn37099(m,H,H,H,9765623,H)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
*_i32(a,uint32(l0)+24)=1
goto b
d:i=s
j=0
goto c
g: *_i32(a,uint32(l0)+24)=1
s=r
goto d
S:q=0
Fn37099(m,q,q,q,9765231,q)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
r=q
goto g
T:au= *_i32(a,uint32(l0)+8)
bM=int32(*_u8(a,uint32(au)))
if bM!=42{goto S
}
*_i32(a,uint32(l0)+8)=au+1
av= *_i32(a,uint32(l0)+28)
if g==2{goto U
}
C=0
bP=Fn37127(m,l0,av,9,C,C,l2)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
if bP!=0{i=C
j=C
goto c
}
goto e
y:L=Fn37128(m,l0)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
*_i32(a,uint32(b)+12)=L
if L==0{goto T
}
c=L
goto z
a:return
D: *_i32(a,uint32(l0)+8)=h
a9=int32(*_u8(a,uint32(h)))
if a9!=58{goto V
}
if g!=0{goto W
}
ag=1
*_i32(a,uint32(l0)+8)=h+ag
ah=9013332
if c==ah{goto X
}
if c==0{goto Y
}
N=c
O=ah
Z:ai=int32(*_u8(a,uint32(N)))
bv=int32(*_u8(a,uint32(O)))
if ai!=bv{goto aa
}
aj=1
if ai!=0{N=N+aj
O=O+aj
goto Z
}
z=1
i:if z!=0{an=ag
goto p
}
ak=8888280
if c==ak{goto ab
}
if c==0{goto ac
}
P=c
Q=ak
ad:al=int32(*_u8(a,uint32(P)))
bw=int32(*_u8(a,uint32(Q)))
if al!=bw{goto ae
}
am=1
if al!=0{P=P+am
Q=Q+am
goto ad
}
A=1
j:if A!=0{an=2
goto p
}
o=0
Fn37099(m,o,o,o,9765513,o)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
r=o
goto g
C:Fn37129(m,l0,c,0,l2,g)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
a6= *(*int32)(unsafe.Add(a,_consts[35]))
m.T0[a6].(func(*base.Module,int32))(m,c)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
Z=0
*_i32(a,uint32(b)+12)=Z
a8= *_i32(a,uint32(l0)+24)
if a8==Z{goto e
}
goto b
B: *_i32(a,uint32(l0)+8)=h
h=h+1
goto A
V:w=Fn37128(m,l0)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
*_i32(a,uint32(b)+12)=w
bb= *_i32(a,uint32(l0)+20)
aa=Fn15433(m,bb,c)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if aa==0{goto af
}
bg= *_i32(a,uint32(aa)+8)
f=Fn15578(m,bg)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
bi= *(*int32)(unsafe.Add(a,_consts[35]))
m.T0[bi].(func(*base.Module,int32))(m,c)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if w==0{goto ag
}
af= *_i32(a,uint32(l0)+28)
if g==2{goto ah
}
bs=Fn37127(m,l0,af,2,w,f,l2)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if bs==0{goto h
}
s=f
goto d
af: *_i32(a,uint32(b))=c
x=0
Fn37099(m,x,x,x,9734356,b)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
be= *(*int32)(unsafe.Add(a,_consts[35]))
m.T0[be].(func(*base.Module,int32))(m,c)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
r=x
goto g
ag:ab= *_i32(a,uint32(l0)+8)
bk=int32(*_u8(a,uint32(ab)))
if bk==42{goto ai
}
y=0
Fn37099(m,y,y,y,9765231,y)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
r=f
goto g
ai: *_i32(a,uint32(l0)+8)=ab+1
ac= *_i32(a,uint32(l0)+28)
if g==2{goto aj
}
ae=0
bn=Fn37127(m,l0,ac,8,f,ae,l2)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if bn==0{goto e
}
i=f
j=ae
goto c
aj:ad=0
bl=Fn37127(m,l0,ac,3,ad,f,l2)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if bl==0{goto e
}
i=f
j=ad
goto c
ah:bq=Fn37127(m,l0,af,3,w,f,l2)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if bq==0{goto h
}
s=f
goto d
W:n=0
Fn37099(m,n,n,n,9765143,n)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
r=n
goto g
p:by= *(*int32)(unsafe.Add(a,_consts[35]))
m.T0[by].(func(*base.Module,int32))(m,c)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
bA= *_i32(a,uint32(l0)+8)
R=bA
ak:bB=int32(*_u8(a,uint32(R)))
ao=bB-9
if 23<uint32(ao){goto q
}
if int32(1)<<(uint(ao)%32)&8388627==0{goto q
}
ap=R+1
*_i32(a,uint32(l0)+8)=ap
R=ap
goto ak
X:z=1
goto i
Y:z=0
goto i
aa:z=0
goto i
ab:A=1
goto j
ac:A=0
goto j
ae:A=0
goto j
al:aq=Fn37128(m,l0)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
*_i32(a,uint32(b)+12)=aq
K=aq
g=an
goto x
q:goto al
E: *_i32(a,uint32(l0)+24)=1
goto b
F:bG=Fn15578(m,ar)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
p=bG
goto G
H:bI=Fn37127(m,l0,as,3,at,p,l2)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
if bI==0{goto h
}
s=p
goto d
U:B=0
bN=Fn37127(m,l0,av,3,B,B,l2)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
if bN==0{goto e
}
i=B
j=B
goto c
am:if aV==91{az=I
goto M
}
goto b
r:goto am
an:t=aX
E=aY+1
goto o
s:goto an
f:if u==0{d=l
goto N
}
aX=t
aY=l
goto s
t:I=aP
V=aS
u:if V==0{goto ao
}
aV=int32(*_u8(a,uint32(I)))
aW=aV-9
if 23<uint32(aW){goto r
}
if int32(1)<<(uint(aW)%32)&8388627==0{goto r
}
V=0
goto u
ap:aS=1
goto t
P:G=d+1
aq: *_i32(a,uint32(l0)+8)=G
aR=G+1
U=int32(*_u8(a,uint32(G)))
if U==0{goto ar
}
if U!=39{G=aR
goto aq
}
ar:u=U
l=aR-1
goto f
O:F=d+1
as: *_i32(a,uint32(l0)+8)=F
aQ=F+1
T=int32(*_u8(a,uint32(F)))
if T==0{goto at
}
if T!=34{F=aQ
goto as
}
at:u=T
l=aQ-1
goto f
R:aC=t-1
if aC!=0{aX=aC
aY=d
goto s
}
aD=Fn15577(m,S,d-S)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
aE=0
bU= *_i32(a,uint32(l0)+28)
bV=Fn37127(m,l0,bU,14,aD,aE,l2)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
if bV!=0{i=aE
j=aD
goto c
}
aF= *_i32(a,uint32(l0)+28)
aG= *_i32(a,uint32(aF)+32)
if 2<=aG{goto au
}
av:aP= *_i32(a,uint32(l0)+8)
b0=int32(*_u8(a,uint32(aP)))
if b0==0{goto ap
}
aS=0
goto t
Q:aB=1
t=t+aB
E=d+aB
goto o
au:bX= *_i32(a,uint32(aF)+48)
e=bX+aG<<5
aH=e-56
b8= *_i64(a,uint32(aH))
aI=e-24
b9= *_i64(a,uint32(aI))
*_i64(a,uint32(aH))=b9
*_i64(a,uint32(aI))=b8
aJ=e-32
ca= *_i64(a,uint32(aJ))
aK=e+ -64
cb= *_i64(a,uint32(aK))
*_i64(a,uint32(aJ))=cb
*_i64(a,uint32(aK))=ca
aL=e-48
cc= *_i64(a,uint32(aL))
aM=e-16
cd= *_i64(a,uint32(aM))
*_i64(a,uint32(aL))=cd
*_i64(a,uint32(aM))=cc
bY= *_i32(a,uint32(e-4))
aN=e-8
bZ= *_i32(a,uint32(aN))
aO=e-40
ce= *_i64(a,uint32(aO))
*_i64(a,uint32(aN))=ce
*_i32(a,uint32(aO))=bZ
*_i32(a,uint32(e-36))=bY
goto av
ao:aT=1
aU=I+aT
*_i32(a,uint32(l0)+8)=aU
I=aU
V=aT
goto u
J:b2= *(*int32)(unsafe.Add(a,_consts[35]))
m.T0[b2].(func(*base.Module,int32))(m,aZ)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
goto K
L:b4= *(*int32)(unsafe.Add(a,_consts[35]))
m.T0[b4].(func(*base.Module,int32))(m,i)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
goto n
goto n
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
