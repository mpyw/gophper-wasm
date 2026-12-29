//go:build !arm64 && !amd64

package p119
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p118"
"math"
"unsafe"
)
func Fn738(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int64)int32{a:=m.M
var r,o,d,a3,ad,ae,a4,af,L,ag,a5,a6,a7,a8,ah,a9 int32
var p,ba,s,bb,j,bc,bd,N,be,ai,aj,ak,O,al,am,an int32
var ao,bf,ap,t,b,aq,k,x,P,Q,bg,bh,y,bi,bj,ar int32
var bk,bl,as,at,au,bm,bn,bo,bp,bq,br,bs,av,bt,bu,bv int32
var aw,bw,c,bx,ax,ay,E,l,z,by,R,bz,bA,az,bB,bC int32
var bD,u,bE,bF,v,bG,bH,aA,aB,bI,bJ,bK,bL,aC,bM,aD int32
var bN,aE,bO,aF,bP,bQ,i,A,F,S,aG,aH,bR,bS,bT,aI int32
var bU,G,e,bV,aJ,aK,bW,bX,bY,H,bZ,aL,aM,aN,b0,T int32
var aO,b1,aP,b2,aQ,aR,aS,b3,b4,U,b5,aT,I,V,W,X int32
var Y,h,Z,J,aa,b6,b7,b8,ab,q,b9,ca,B,cb,cc,w int32
var cd,aU,aV,aW,aX,ce,cf,C,aY,cg,f,n,aZ,K,D,ch int32
var ci,a0,cj,g,ck,cl,ac,a1 int32
var a2 int64
_=bq
r=0
o=m.G0
d=o+ -64
m.G0=d
a3= *_i32(a,uint32(l0)+16)
ad= *_i32(a,uint32(l0)+12)
if ad==r{af=r
goto i
}
ae=Fn698(m,ad,l0)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if ae!=0{af=ae
goto i
}
a1=0
u:m.G0=d- -64
return a1
i:L=a3+1
*(*int32)(unsafe.Add(a,_consts[0]))=0
ag=int32(*(*uint8)(unsafe.Add(a,_consts[1])))
if ag!=0{goto j
}
if 32<uint32(L){goto j
}
a5=1
*(*uint8)(unsafe.Add(a,_consts[1]))=uint8(a5)
a6= *(*int32)(unsafe.Add(a,_consts[2]))
p=a6
v:ba= *_i32(a,uint32(l0)+20)
s=p+56
bb= *_i32(a,uint32(l0))
j=l1+20
bc= *_i32(a,uint32(l1)+16)
bd= *(*int32)(unsafe.Add(a,_consts[3]))
N=Fn675(m,bb,j,bc,0,(ba^-1)<<11&1073741824,p,bd)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if N<0{goto k
}
if l4==0{goto k
}
ai=l4
aj=r
ak=r
O=N
al=0
am=r
an=j
w:if O==0{goto x
}
ap=O
y:t=1-ai
b=aj
aq=ak
k=ap
x=al
P=am
Q=an
z:bg= *_i32(a,uint32(s)+4)
bh= *_i32(a,uint32(s))
if uint32(bg)<uint32(bh){goto A
}
bl= *_i32(a,uint32(l5))
*_i32(a,uint32(l5))=bl+1
as= *_i32(a,uint32(s))
at= *_i32(a,uint32(p)+20)
au=Fn13257(m,k+base.B2i32(at!=0))
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
*_i32(a,uint32(d)+40)=775
*_i32(a,uint32(d)+32)=au
bn=Fn700(m,au,j,s,af,L,k,at,l6)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if bn== -1{goto B
}
*_i64(a,uint32(l2)+36)=4294967297
*_i32(a,uint32(l2)+24)=o+ -16
*_i32(a,uint32(l2)+28)=o+ -32
bq=Fn12021(m,l2,l3)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
Fn13803(m,o+-32)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
av=int32(*_u8(a,uint32(d)+56))
if av!=6{goto C
}
bt= *_i32(a,uint32(d)+48)
c=bt
D:if c==0{f=b
n=k
goto c
}
bx= *_i32(a,uint32(c)+16)
ax=bx+24
ay=x-aq+as
a2=base.I64_extend_i32_u(ax)+base.I64_extend_i32_u(ay)
if uint64(a2)<4294967296{goto E
}
*_i32(a,uint32(d)+8)=ay
*_i32(a,uint32(d)+4)=ax
aF=1
*_i32(a,uint32(d))=aF
Fn13872(m,aF,9513995,d)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
a:return 0
e: *(*uint8)(unsafe.Add(a,_consts[1]))=uint8(ag)
a1=ac
goto u
j:a7= *_i32(a,uint32(l0))
a8= *(*int32)(unsafe.Add(a,_consts[4]))
ah=Fn672(m,a7,a8)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if ah!=0{p=ah
goto v
}
*(*int32)(unsafe.Add(a,_consts[0]))=1
ac=0
goto e
b:ck= *(*int32)(unsafe.Add(a,_consts[2]))
if p==ck{ac=g
goto e
}
Fn673(m,p)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
ac=g
goto e
c:switch n+53{case 0:goto F
default:case 6:K=2
goto f
case 17:goto G
}
if uint32(n+23)<21{goto H
}
aZ=1
I:K=aZ
f: *(*int32)(unsafe.Add(a,_consts[0]))=K
D=0
if f==D{g=D
goto b
}
ch=int32(*_u8(a,uint32(f)+4))
if ch&64!=0{g=D
goto b
}
ci= *_i32(a,uint32(f))
a0=ci-1
*_i32(a,uint32(f))=a0
if a0!=0{g=D
goto b
}
Fn11415(m,f)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
g=D
goto b
g:if h==0{goto J
}
b8= *_i32(a,uint32(l1)+16)
ab=b8-Z
q=ab+J
b9=int32(*_u8(a,uint32(h)+4))
if b9&64!=0{goto l
}
ca= *_i32(a,uint32(h))
if ca!=1{goto l
}
B=Fn11467(m,h,1,q,24)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
*_i64(a,uint32(B)+8)=0
*_i32(a,uint32(B)+16)=q
cc= *_i32(a,uint32(B)+4)
*_i32(a,uint32(B)+4)=cc& -513
C=B
m:aY=C+20
if ab!=0{goto K
}
L: *_i32(a,uint32(C)+16)=q
cg=0
*_u8(a,uint32(q+aY))=uint8(cg)
g=C
goto b
n:if W== -1{h=I
Z=V
J=X
aa=Y
goto g
}
if aT!=0{f=I
n=W
goto c
}
h=I
Z=V
J=X
aa=Y
goto g
k:aT=l4
I=r
V=r
W=N
X=0
Y=j
goto n
M:aT=0-t
I=i
V=e
W=U
X=G
Y=aS
goto n
x:ao=0
Fn10898(m,ao,8,8575773,ao)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
ap=L
goto y
o:aS=e+j
b3= *_i32(a,uint32(l0))
b4= *(*int32)(unsafe.Add(a,_consts[3]))
U=Fn675(m,b3,j,aQ,aR,1073741824,p,b4)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
if 0<=U{goto N
}
O:goto M
P:b2= *_i32(a,uint32(l1)+16)
aQ=b2
aR=e
goto o
Q:if base.B2i32(H!= -1)&base.B2i32(aJ!=1)!=0{f=i
n=H
goto c
}
aN= *_i32(a,uint32(l1)+16)
if uint32(aN)<=uint32(e){h=i
Z=e
J=G
aa=aK
goto g
}
b0=int32(*_u8(a,uint32(l0)+22))
if b0&8!=0{goto R
}
aP=1
S:aQ=aN
aR=aP+e
goto o
A: *(*int32)(unsafe.Add(a,_consts[0]))=1
y=0
if b==y{g=y
goto b
}
bi=int32(*_u8(a,uint32(b)+4))
if bi&64!=0{g=y
goto b
}
bj= *_i32(a,uint32(b))
ar=bj-1
*_i32(a,uint32(b))=ar
if ar!=0{g=y
goto b
}
Fn11415(m,b)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
g=y
goto b
B:Fn13803(m,o+-32)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
f=b
n=k
goto c
p:Fn13803(m,o+-16)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
c=aw
goto D
T:bu=Fn13649(m,o+-16)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
aw=bu
goto p
C:if av!=0{goto T
}
aw=0
goto p
d:F=j+as-Q
if 0<F{goto U
}
S=x
V:aG= *_i32(a,uint32(c)+16)
if aG!=0{goto W
}
X:bR= *_i32(a,uint32(c)+16)
bS=int32(*_u8(a,uint32(c)+4))
if bS&64!=0{goto q
}
bT= *_i32(a,uint32(c))
aI=bT-1
*_i32(a,uint32(c))=aI
if aI!=0{goto q
}
Fn11415(m,c)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
q:G=bR+S
e= *_i32(a,uint32(s)+4)
bV= *_i32(a,uint32(s))
if e!=bV{goto P
}
aJ=t+1
aK=e+j
bW= *_i32(a,uint32(l0))
bX= *_i32(a,uint32(l1)+16)
bY= *(*int32)(unsafe.Add(a,_consts[3]))
H=Fn675(m,bW,j,bX,e,-1073741816,p,bY)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
aL=0
if t!=0{goto Y
}
aM=aL
Z:if aM!=0{t=aJ
b=i
aq=e
k=H
x=G
P=A
Q=aK
goto z
}
goto Q
aa: *_i32(a,uint32(d)+24)=24
*_i32(a,uint32(d)+20)=E
*_i32(a,uint32(d)+16)=2
Fn13872(m,1,9513995,o+-48)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
E:E=base.I32_wrap_i64(a2)-24
if uint32(E)<uint32(P){i=b
A=P
goto d
}
if 2147483636<=uint32(E){goto aa
}
l=E<<1
if b==0{goto ab
}
bC=int32(*_u8(a,uint32(b)+4))
if bC&64!=0{goto r
}
bD= *_i32(a,uint32(b))
if bD!=1{goto r
}
u=Fn11479(m,b,1,l,24)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
if u==0{goto s
}
*_i64(a,uint32(u)+8)=0
*_i32(a,uint32(u)+16)=l
bF= *_i32(a,uint32(u)+4)
*_i32(a,uint32(u)+4)=bF& -513
i=u
A=l
goto d
ab:z=Fn11474(m,(l+28)&-8)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
if z!=0{goto ac
}
R=0
bz=int32(*_u8(a,uint32(c)+4))
if bz&64!=0{f=R
n=k
goto c
}
bA= *_i32(a,uint32(c))
az=bA-1
*_i32(a,uint32(c))=az
if az!=0{f=R
n=k
goto c
}
Fn11415(m,c)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
f=R
n=k
goto c
ac: *_i32(a,uint32(z)+16)=l
*_i64(a,uint32(z)+8)=0
*_i64(a,uint32(z))=94489280513
i=z
A=l
goto d
s:bK=int32(*_u8(a,uint32(c)+4))
if bK&64!=0{goto t
}
bL= *_i32(a,uint32(c))
aC=bL-1
*_i32(a,uint32(c))=aC
if aC!=0{goto t
}
Fn11415(m,c)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
t:aD= *_i32(a,uint32(b)+4)
if aD&64!=0{goto h
}
bN= *_i32(a,uint32(b))
aE=bN-1
*_i32(a,uint32(b))=aE
if aE!=0{goto h
}
if aD&128!=0{goto ad
}
Fn11415(m,b)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
h:f=0
n=k
goto c
r:v=Fn11474(m,(l+28)&-8)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
if v==0{goto s
}
*_i32(a,uint32(v)+16)=l
*_i64(a,uint32(v))=94489280513
*_i64(a,uint32(v)+8)=0
bH= *_i32(a,uint32(b)+16)
aA=bH+1
if aA!=0{goto ae
}
af:bI=int32(*_u8(a,uint32(b)+4))
if bI&64==0{goto ag
}
ah:i=v
A=l
goto d
ae:aB=20
base.MemoryCopy(m,v+aB,b+aB,aA)
goto af
ag:bJ= *_i32(a,uint32(b))
*_i32(a,uint32(b))=bJ-1
goto ah
ad:Fn38023(m,b)
a=m.M
goto h
U:if F!=0{goto ai
}
aj:S=F+x
goto V
ai:base.MemoryCopy(m,i+x+20,Q,F)
goto aj
W:aH=20
base.MemoryCopy(m,i+S+aH,c+aH,aG)
goto X
Y:aM=base.B2i32(aL<=H)
goto Z
R:T=0
ak:aO=T+1
b1=int32(*_i8(a,uint32(T+(e+(l1+21)))))
if b1< -64{T=aO
goto ak
}
aP=aO
goto S
N:if t!=0{ai=0-t
aj=i
ak=e
O=U
al=G
am=A
an=aS
goto w
}
goto O
J:b6=int32(*_u8(a,uint32(l1)+4))
if b6&64!=0{g=l1
goto b
}
b7= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=b7+1
g=l1
goto b
l:w=Fn11462(m,(q+28)&-8)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
*_i32(a,uint32(w)+16)=q
*_i64(a,uint32(w))=94489280513
*_i64(a,uint32(w)+8)=0
aU= *_i32(a,uint32(h)+16)
if uint32(q)<uint32(aU){goto al
}
aV=aU
am:aW=aV+1
if aW!=0{goto an
}
ao:ce=int32(*_u8(a,uint32(h)+4))
if ce&64!=0{C=w
goto m
}
cf= *_i32(a,uint32(h))
*_i32(a,uint32(h))=cf-1
C=w
goto m
al:aV=q
goto am
an:aX=20
base.MemoryCopy(m,w+aX,h+aX,aW)
goto ao
K:base.MemoryCopy(m,aY+J,aa,ab)
goto L
G:K=5
goto f
F:K=3
goto f
H:aZ=4
goto I
}
func Fn1150(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var r,bu,b,s,bv,bw,aa,bx,ab,ac,by,d,ad,t,ae,f int32
var bz,bA,j,af,ag,bB,bC,bD,bE,bF,c,ah,ai,bG,e,E int32
var aj,u,k,bH,ak,bI,F,G,al,am,an,v,ao,w,ap,bJ int32
var bK,aq,ar,bL,bM,H,bN,as,at,bO,au,av,bP,I,n,J int32
var bQ,bR,bS,bT,K,bU,aw,ax,bV,ay,az,aA,bW,aB,L,bX int32
var bY,N,bZ,aC,aD,b0,aE,aF,aG,b1,aH,O,b2,P,b3,aI int32
var b4,aJ,o,b5,b6,b7,b8,b9,aK,ca,cb,aL,cc,p,aM,Q int32
var cd,ce,cf,aN,cg,ch,aO,ci,aP,aQ,cj,aR,aS,ck,aT,x int32
var cl,cm,aU,cn,co,aV,cp,aW,aX,y,l,cq,aY,cr,R,S int32
var aZ,a0,a1,z,a2,A,a3,cs,ct,a4,a5,T,cu,B,cv,cw int32
var cx,a6,cy,cz,cA,U,cB,cC,cD,cE,a7,cF,cG,cH,V,cI int32
var cJ,cK,cL,a8,a9,cM,W,cN,ba,cO,cP,q,cQ,bb,cR,cS int32
var bc,cT,bd,cU,be,cV,bf,C,cW,cX,bg,cY,cZ,X,Y,bh int32
var c0,c1,D,bi,c2,c3,c4,bj,c5,c6,bk,c7,c8,c9,da,bl int32
var db,dc,dd,g,h,de,df,bm,dg,i,bn,dh,di,dj,dk,dl int32
var dm,dn,do,bo,dp,bp,dq,dr,bq int32
var ds,br,bs,dt,Z,bt int64
_=dc
r=0
bu=m.G0
b=bu-208
m.G0=b
s= *_i32(a,uint32(l1))
*_i32(a,uint32(b)+204)=r
bv= *_i32(a,uint32(s)+24)
if bv!=0{goto o
}
p:ab= *_i32(a,uint32(s)+20)
if ab==0{goto q
}
ac=l0+464
by= *_i32(a,uint32(s)+16)
d=r
ad=r
t=r
ae=ab
f=by
r:bz=int32(*_u8(a,uint32(s)+8))
if bz&4!=0{goto s
}
bA= *_i32(a,uint32(f)+24)
ds= *_i64(a,uint32(f)+16)
br=ds
j=bA
af=t
ag=f+32
t:bB=int32(*_u8(a,uint32(f)+8))
if bB==0{i=d
goto c
}
if j==0{goto u
}
bE=int32(*_u8(a,uint32(j)+4))
if bE&64!=0{c=j
goto j
}
bF= *_i32(a,uint32(j))
*_i32(a,uint32(j))=bF+1
c=j
j:ah=int32(*_u8(a,uint32(f)+8))
if ah==10{goto v
}
e=f
E=ah
w:if E&255!=8{X=E
goto d
}
aj= *_i32(a,uint32(e))
u= *_i32(a,uint32(aj)+16)
k= *(*int32)(unsafe.Add(a,_consts[5]))
if u!=k{goto x
}
aq=k
ar=aj
y:bL= *(*int32)(unsafe.Add(a,_consts[6]))
bM= *_i32(a,uint32(bL)+196)
H=Fn11639(m,aq,ar,bM,0,b+184)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
as=int32(*_u8(a,uint32(H)+8))
if as==10{goto z
}
au=H
av=as
A:if av&255!=6{goto B
}
I=11
n= *_i32(a,uint32(au))
J=n+20
bQ=Fn10881(m,J)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
if bQ!=0{g=I
h=d
goto b
}
bS= *(*int32)(unsafe.Add(a,_consts[5]))
bT= *_i32(a,uint32(e))
K=Fn11640(m,bS,bT,8931317,4,0,b+184)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
aw=int32(*_u8(a,uint32(K)+8))
if aw==10{goto C
}
ay=aw
az=K
D:if ay&255==6{goto E
}
L=0
F:bX= *(*int32)(unsafe.Add(a,_consts[5]))
bY= *_i32(a,uint32(e))
N=Fn11640(m,bX,bY,8933533,8,0,b+184)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
aC=int32(*_u8(a,uint32(N)+8))
if aC==10{goto G
}
aE=aC
aF=N
H:if aE&255==6{goto I
}
O=0
J:Fn13803(m,ac)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
P= *_i32(a,uint32(l1))
b3= *_i32(a,uint32(l1)+4)
aI= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l0)+472)=aI
*_i32(a,uint32(l0)+468)=b3
*_i32(a,uint32(l0)+464)=P
if aI&65280!=0{goto K
}
L:aJ=0
o=Fn11241(m,J,9137603,16,aJ,aJ)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
if o!=0{goto M
}
cb= *_i32(a,uint32(b)+204)
aL=Fn24696(m,cb)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
if aL==0{g=I
h=d
goto b
}
p=aL
bt=4294967295
aM=0
N:Q=Fn11434(m)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
*_i32(a,uint32(b)+180)=Q
ce=int32(*_u8(a,uint32(n)+4))
if ce&64==0{goto O
}
P: *_i32(a,uint32(Q)+4)=o
*_i32(a,uint32(Q))=n
aN=Fn24699(m,p,c+20)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
if aN!=0{x=aN
goto e
}
ch= *_i32(a,uint32(b)+180)
aO=Fn24693(m,p,bt,695,aM,696,ch)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
if aO!=0{x=aO
goto e
}
if O!=0{goto Q
}
aP=J
R:aQ=Fn24700(m,p,aP)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
if aQ!=0{x=aQ
goto e
}
if L!=0{goto S
}
aR=8781707
T:aS=Fn24698(m,p,aR)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
if aS!=0{goto U
}
aT=d
V:x=aT
e:cl= *_i32(a,uint32(l0)+184)
Fn13516(m,cl+28,b+180)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
aU=x
W:cn=int32(*_u8(a,uint32(c)+4))
if cn&64!=0{goto k
}
co= *_i32(a,uint32(c))
aV=co-1
*_i32(a,uint32(c))=aV
if aV!=0{goto k
}
Fn11415(m,c)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
k:g=6
h=aU
b:if g==6{i=h
goto c
}
de=int32(*_u8(a,uint32(c)+4))
if de&64!=0{goto f
}
df= *_i32(a,uint32(c))
bm=df-1
*_i32(a,uint32(c))=bm
if bm!=0{goto f
}
Fn11415(m,c)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
f:dq= *_i32(a,uint32(b)+204)
Fn24681(m,dq)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
X:bq= -1
Y:m.G0=b+208
return bq
o:bw= *_i32(a,uint32(l0))
aa=Fn24694(m,bw)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
*_i32(a,uint32(b)+204)=aa
if aa==0{goto X
}
goto p
a:return 0
l:dh= *_i32(a,uint32(l0)+460)
di= *_i32(a,uint32(dh))
if di==1{goto Z
}
aa:dl= *_i32(a,uint32(l0)+184)
Fn13516(m,dl,b+204)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
dn= *_i32(a,uint32(l0))
do= *_i32(a,uint32(b)+204)
*_i32(a,uint32(b))=do
bo=Fn25061(m,dn,10269,b)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
*_i32(a,uint32(l0)+452)=bo
if bo!=0{goto ab
}
bp=0
ac:bq=bp
goto Y
q: *_i32(a,uint32(l0)+452)=0
goto l
ad: *_i32(a,uint32(l0)+452)=i
if i!=0{goto f
}
goto l
s:br=base.I64_extend_i32_u(t)
j=ad
af=t+1
ag=f+16
goto t
c:bn=ae-1
if bn!=0{d=i
ad=j
t=af
ae=bn
f=ag
goto r
}
goto ad
u:bC=Fn13647(m,br)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
c=bC
goto j
v:ai= *_i32(a,uint32(f))
bG=int32(*_u8(a,uint32(ai)+16))
e=ai+8
E=bG
goto w
ae:dc=Fn11207(m,o,3)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
g=I
h=d
goto b
d:if X&255==7{goto af
}
c7= *_i32(a,uint32(b)+204)
Fn1190(m,c7,c,e)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
c9=int32(*_u8(a,uint32(c)+4))
if c9&64!=0{i=d
goto c
}
da= *_i32(a,uint32(c))
bl=da-1
*_i32(a,uint32(c))=bl
if bl!=0{i=d
goto c
}
ag:Fn11415(m,c)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
i=d
goto c
ah:aW=int32(*_u8(a,uint32(e)+8))
if aW!=8{X=aW
goto d
}
aX= *_i32(a,uint32(e))
y= *_i32(a,uint32(aX)+16)
l= *(*int32)(unsafe.Add(a,_consts[7]))
if y!=l{goto ai
}
a4=l
a5=aX
aj:T=Fn11640(m,a4,a5,8933533,8,0,b+32)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
B=11
cv= *(*int32)(unsafe.Add(a,_consts[8]))
if cv!=0{g=B
h=d
goto b
}
cw=int32(*_u8(a,uint32(T)+8))
if cw==10{goto ak
}
a6=T
al:cy= *_i32(a,uint32(a6))
cz= *(*int32)(unsafe.Add(a,_consts[7]))
cA= *_i32(a,uint32(e))
U=Fn11640(m,cz,cA,8931317,4,0,b+32)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
cC= *(*int32)(unsafe.Add(a,_consts[8]))
if cC!=0{g=B
h=d
goto b
}
cD=int32(*_u8(a,uint32(U)+8))
if cD==10{goto am
}
a7=U
an:cF= *_i32(a,uint32(a7))
cG= *(*int32)(unsafe.Add(a,_consts[7]))
cH= *_i32(a,uint32(e))
V=Fn11640(m,cG,cH,9147760,4,0,b+32)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
cJ= *(*int32)(unsafe.Add(a,_consts[8]))
if cJ!=0{g=B
h=d
goto b
}
cK=int32(*_u8(a,uint32(V)+8))
if cK==10{goto ao
}
a8=V
ap:a9= *_i32(a,uint32(a8))
Fn13803(m,ac)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
W= *_i32(a,uint32(l1))
cN= *_i32(a,uint32(l1)+4)
ba= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l0)+472)=ba
*_i32(a,uint32(l0)+468)=cN
*_i32(a,uint32(l0)+464)=W
if ba&65280!=0{goto aq
}
ar:cP= *_i32(a,uint32(b)+204)
q=Fn24696(m,cP)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
if q==0{g=B
h=d
goto b
}
bb=Fn24699(m,q,c+20)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
if bb!=0{C=bb
goto g
}
cS= *_i32(a,uint32(a9)+16)
bc=Fn24684(m,q,a9+20,cS)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
if bc!=0{C=bc
goto g
}
bd=Fn24700(m,q,cy+20)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
if bd!=0{C=bd
goto g
}
be=Fn24698(m,q,cF+20)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
if be!=0{goto as
}
bf=d
at:C=bf
g:cW=int32(*_u8(a,uint32(c)+4))
if cW&64!=0{goto m
}
cX= *_i32(a,uint32(c))
bg=cX-1
*_i32(a,uint32(c))=bg
if bg!=0{goto m
}
Fn11415(m,c)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
m:g=6
h=C
goto b
x:bH=int32(*_u8(a,uint32(k)+16))
if bH&1!=0{goto au
}
an=u
av:v= *_i32(a,uint32(an)+8)
ao=base.B2i32(v==k)
if v==k{w=ao
goto h
}
if v!=0{an=v
goto av
}
w=ao
h:ap=w
aw:if ap==0{goto ah
}
bJ= *(*int32)(unsafe.Add(a,_consts[5]))
bK= *_i32(a,uint32(e))
aq=bJ
ar=bK
goto y
au:ak= *_i32(a,uint32(u)+312)
if ak==0{goto ax
}
bI= *_i32(a,uint32(u)+328)
F=bI
G=ak-1
ay:al= *_i32(a,uint32(F))
am=base.B2i32(al==k)
if al==k{w=am
goto h
}
if G!=0{F=F+4
G=G-1
goto ay
}
w=am
goto h
ax:ap=0
goto aw
z:at= *_i32(a,uint32(H))
bO=int32(*_u8(a,uint32(at)+16))
au=at+8
av=bO
goto A
B: *_i32(a,uint32(b)+16)=c+20
Fn10898(m,0,2,8611297,b+16)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
aU=d
goto W
C:ax= *_i32(a,uint32(K))
bV=int32(*_u8(a,uint32(ax)+16))
ay=bV
az=ax+8
goto D
E:aA= *_i32(a,uint32(az))
bW= *_i32(a,uint32(aA)+16)
if bW!=0{goto az
}
aB=0
aA:L=aB
goto F
az:aB=aA+20
goto aA
G:aD= *_i32(a,uint32(N))
b0=int32(*_u8(a,uint32(aD)+16))
aE=b0
aF=aD+8
goto H
I:aG= *_i32(a,uint32(aF))
b1= *_i32(a,uint32(aG)+16)
if b1!=0{goto aB
}
aH=0
aC:O=aH
goto J
aB:aH=aG+20
goto aC
K:b4= *_i32(a,uint32(P))
*_i32(a,uint32(P))=b4+1
goto L
M:bs=4294967295
b6= *_i32(a,uint32(o)+8)
if b6!=0{Z=bs
goto n
}
b7=Fn11219(m,o,b+32)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
if b7!=0{Z=bs
goto n
}
dt=int64(*_u32(a,uint32(b)+80))
Z=dt
n:b9= *_i32(a,uint32(b)+204)
aK=Fn24696(m,b9)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
if aK==0{goto ae
}
p=aK
bt=Z
aM=694
goto N
O:cf= *_i32(a,uint32(n))
*_i32(a,uint32(n))=cf+1
goto P
Q:aP=O
goto R
S:aR=L
goto T
U:aT=aS
goto V
aD:cZ=int32(*_u8(a,uint32(e)+8))
X=cZ
goto d
ai:cq=int32(*_u8(a,uint32(l)+16))
if cq&1!=0{goto aE
}
a1=y
aF:z= *_i32(a,uint32(a1)+8)
a2=base.B2i32(z==l)
if z==l{A=a2
goto i
}
if z!=0{a1=z
goto aF
}
A=a2
i:a3=A
aG:if a3==0{goto aD
}
cs= *(*int32)(unsafe.Add(a,_consts[7]))
ct= *_i32(a,uint32(e))
a4=cs
a5=ct
goto aj
aE:aY= *_i32(a,uint32(y)+312)
if aY==0{goto aH
}
cr= *_i32(a,uint32(y)+328)
R=cr
S=aY-1
aI:aZ= *_i32(a,uint32(R))
a0=base.B2i32(aZ==l)
if aZ==l{A=a0
goto i
}
if S!=0{R=R+4
S=S-1
goto aI
}
A=a0
goto i
aH:a3=0
goto aG
ak:cx= *_i32(a,uint32(T))
a6=cx+8
goto al
am:cE= *_i32(a,uint32(U))
a7=cE+8
goto an
ao:cL= *_i32(a,uint32(V))
a8=cL+8
goto ap
aq:cO= *_i32(a,uint32(W))
*_i32(a,uint32(W))=cO+1
goto ar
as:bf=be
goto at
af:Y= *_i32(a,uint32(e))
bh= *_i32(a,uint32(Y)+20)
if bh!=0{goto aJ
}
aK:c5=int32(*_u8(a,uint32(c)+4))
if c5&64!=0{i=d
goto c
}
c6= *_i32(a,uint32(c))
bk=c6-1
*_i32(a,uint32(c))=bk
if bk==0{goto ag
}
i=d
goto c
aJ:c0= *_i32(a,uint32(Y)+8)
c1= *_i32(a,uint32(Y)+16)
D=c1
bi=bh
aL:c2=int32(*_u8(a,uint32(D+8)))
if c2!=0{goto aM
}
aN:bj=bi-1
if bj!=0{D=D+(32-c0<<2&16)
bi=bj
goto aL
}
goto aK
aM:c3= *_i32(a,uint32(b)+204)
Fn1190(m,c3,c,D)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
goto aN
Z:dj= *_i32(a,uint32(l0)+184)
Fn13518(m,dj)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
goto aa
ab:bp= -1
goto ac
}
func Fn2726(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var cp,cq,cr,b,cs,a2,af,w,E,j,h,n,a3,a4,ct,a5 int32
var cu,o,a6,cv,a7,cw,a8,cx,a9,cy,ba,ag,ah,ai,aj,x int32
var v,k,i,p,bb,bc,cz,bd,cA,q,be,cB,bf,cC,bg,cD int32
var bh,cE,bi,ak,al,am,f,c,d,g,an,bj,F,y,ao,bk int32
var ap,aq,cF,bl,ar,as,bm,at,au,cG,bn,av,P,aw,bo,bp int32
var bq,ax,br,ay,bs,G,z,az,bt,aA,aB,cH,bu,aC,aD,bv int32
var aE,aF,cI,bw,aG,Q,aH,bx,by,bz,aI,bA,R,bB,bC,A int32
var S,bD,B,aJ,bE,bF,T,H,U,cJ,I,aK,cK,bG,bH,bI int32
var r,cL,V,aL,C,aM,bJ,aN,bK,J,bL,bM,bN,bO,W,bP int32
var aO,cM,bQ,bR,bS,aP,bT,cN,K,aQ,cO,bU,bV,bW,s,cP int32
var X,aR,D,aS,bX,aT,bY,L,bZ,b0,b1,b2,Y,b3,aU,cQ int32
var b4,b5,b6,aV,b7,b8,Z,b9,aW,cR,ca,cb,cc,aX,cd,ce int32
var aa,cf,aY,cS,cg,ch,ci,aZ,cj int32
var ck,cl,cm,cn,l,N,cT,cU,cV,O,cW,a0,e,cX,ab,ac float64
var cY,cZ,c0,c1,t,c2,ad,ae,c3,c4,c5,c6,u float64
var co,a1 int64
_,_=cL,cP
cp=m.G0
cq=m.G4
if cp-cq<65536{goto o
}
cr=m.G0
b=cr-16
m.G0=b
*_i32(a,uint32(b)+8)=l2
*_i32(a,uint32(b)+12)=l1
*_i32(a,uint32(b)+4)=l3
*_i32(a,uint32(b))=l4
if l5== -7{goto p
}
a2= *_i32(a,uint32(l0)+uint32(_consts[10]))
af=b+12
w=b+8
E=b+4
j= *_i32(a,uint32(l0)+uint32(_consts[11]))
h= *_i32(a,uint32(l0)+uint32(_consts[12]))
n= *_i32(a,uint32(af))
if n<j{goto q
}
o= *_i32(a,uint32(E))
if h<n{goto r
}
if h<o{goto s
}
if j<=o{goto g
}
a9= *_i32(a,uint32(b))
cy= *_i32(a,uint32(w))
ba=a9-base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_div(base.F64_convert_i32_s(a9-cy),base.F64_convert_i32_s(o-n)),base.F64_convert_i32_s(o-j)))
t:ag=j
ah=ba
j: *_i32(a,uint32(b))=ah
*_i32(a,uint32(E))=ag
g:ai=1
k:if ai==0{goto a
}
aj=b+8
x=b+12
v=b+4
k= *_i32(a,uint32(l0)+uint32(_consts[13]))
i= *_i32(a,uint32(l0)+uint32(_consts[14]))
p= *_i32(a,uint32(aj))
if p<k{goto u
}
q= *_i32(a,uint32(b))
if i<p{goto v
}
if i<q{goto w
}
if k<=q{goto h
}
bh= *_i32(a,uint32(v))
cE= *_i32(a,uint32(x))
bi=bh-base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_div(base.F64_convert_i32_s(bh-cE),base.F64_convert_i32_s(q-p)),base.F64_convert_i32_s(q-k)))
x:ak=k
al=bi
l: *_i32(a,uint32(v))=al
*_i32(a,uint32(b))=ak
h:am=1
m:if am==0{goto a
}
f= *_i32(a,uint32(b)+8)
c= *_i32(a,uint32(b))
d= *_i32(a,uint32(b)+4)
g= *_i32(a,uint32(b)+12)
if d==g{goto y
}
if c==f{goto z
}
R=c-f
bB=31
bC=R>>(uint(bB)%32)
A=R^bC-bC
l=base.F64_convert_i32_u(A)
S=d-g
bD=S>>(uint(bB)%32)
B=S^bD-bD
N=base.F64_convert_i32_u(B)
if base.F64_eq(N,N)&base.F64_eq(l,l)==0{goto A
}
co=base.I64_reinterpret_f64(N)
aJ=base.I32_wrap_i64(int64(uint64(co)>>32))
bE=base.I32_wrap_i64(co)
if aJ-1072693248|bE==0{goto B
}
bF=int32(uint32(aJ)>>30)&2
a1=base.I64_reinterpret_f64(l)
T=bF|base.I32_wrap_i64(int64(uint64(a1)>>63))
H=base.I32_wrap_i64(int64(uint64(a1)>>32))&2147483647
if H|base.I32_wrap_i64(a1)==0{goto C
}
U=aJ&2147483647
if U|bE==0{goto D
}
if U!=2146435072{goto E
}
if H!=2146435072{goto F
}
cU= *_f64(a,uint32(T<<3)+uint32(_consts[15]))
e=cU
b:if uint32(A)<=uint32(B){goto G
}
cN=m.G0
K=cN-16
m.G0=K
aQ=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(e))>>32))&2147483647
if uint32(aQ)<=1072243195{goto H
}
if 2146435072<=uint32(aQ){goto I
}
cO=Fn37864(m,e,K)
a=m.M
ad= *_f64(a,uint32(K)+8)
ae= *_f64(a,uint32(K))
switch cO&3-1{case 0:goto J
case 1:goto K
case 2:goto L
default:}
c3=Fn37865(m,ae,ad,1)
a=m.M
u=c3
c:m.G0=K+16
if base.F64_ne(u,float64(0))!=0{goto M
}
s=1
N:cP=base.B2i32(c<f)
if c<f{goto O
}
X=g
P:aR=base.I32_div_s(s,int32(2))
if f<c{goto Q
}
D=c
R:aS=B<<1
if 0<s{goto S
}
T:if c<f{goto U
}
L=c
V:bZ=(B-A)<<1
b0=aS-A
if c<f{goto W
}
b1=S
X:if b1<=0{goto Y
}
if L<=D{goto a
}
b2=D
Y=b0
b3=X
Z:aU=b2+1
cQ=base.B2i32(0<=Y)
if 0<=Y{goto aa
}
b4=aS
ab:b5=cQ+b3
if 0<s{goto ac
}
ad:if aU!=L{b2=aU
Y=Y+b4
b3=b5
goto Z
}
a:m.G0=b+16
return
o:base.Wasm_trap_unreachable()
for{}
p:cs= *_i32(a,uint32(l0)+uint32(_consts[9]))
Fn2727(m,l0,l1,l2,l3,l4,cs)
a=m.M
goto a
q:a3= *_i32(a,uint32(E))
if a3<j{goto ae
}
a4= *_i32(a,uint32(w))
ct= *_i32(a,uint32(b))
ck=base.F64_div(base.F64_convert_i32_s(ct-a4),base.F64_convert_i32_s(a3-n))
*_i32(a,uint32(w))=a4-base.I32_trunc_sat_f64_s(base.F64_mul(ck,base.F64_convert_i32_s(n-j)))
*_i32(a,uint32(af))=j
a5= *_i32(a,uint32(E))
if a5<=h{goto g
}
cu= *_i32(a,uint32(b))
ag=h
ah=cu+base.I32_trunc_sat_f64_s(base.F64_mul(ck,base.F64_convert_i32_s(h-a5)))
goto j
ae:ai=0
goto k
r:if h<o{goto af
}
a6= *_i32(a,uint32(w))
cv= *_i32(a,uint32(b))
cl=base.F64_div(base.F64_convert_i32_s(cv-a6),base.F64_convert_i32_s(o-n))
*_i32(a,uint32(w))=a6+base.I32_trunc_sat_f64_s(base.F64_mul(cl,base.F64_convert_i32_s(h-n)))
*_i32(a,uint32(af))=h
a7= *_i32(a,uint32(E))
if j<=a7{goto g
}
cw= *_i32(a,uint32(b))
ba=cw-base.I32_trunc_sat_f64_s(base.F64_mul(cl,base.F64_convert_i32_s(a7-j)))
goto t
af:ai=0
goto k
s:a8= *_i32(a,uint32(b))
cx= *_i32(a,uint32(w))
ag=h
ah=a8+base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_div(base.F64_convert_i32_s(a8-cx),base.F64_convert_i32_s(o-n)),base.F64_convert_i32_s(h-o)))
goto j
u:bb= *_i32(a,uint32(b))
if bb<k{goto ag
}
bc= *_i32(a,uint32(x))
cz= *_i32(a,uint32(v))
cm=base.F64_div(base.F64_convert_i32_s(cz-bc),base.F64_convert_i32_s(bb-p))
*_i32(a,uint32(x))=bc-base.I32_trunc_sat_f64_s(base.F64_mul(cm,base.F64_convert_i32_s(p-k)))
*_i32(a,uint32(aj))=k
bd= *_i32(a,uint32(b))
if bd<=i{goto h
}
cA= *_i32(a,uint32(v))
ak=i
al=cA+base.I32_trunc_sat_f64_s(base.F64_mul(cm,base.F64_convert_i32_s(i-bd)))
goto l
ag:am=0
goto m
v:if i<q{goto ah
}
be= *_i32(a,uint32(x))
cB= *_i32(a,uint32(v))
cn=base.F64_div(base.F64_convert_i32_s(cB-be),base.F64_convert_i32_s(q-p))
*_i32(a,uint32(x))=be+base.I32_trunc_sat_f64_s(base.F64_mul(cn,base.F64_convert_i32_s(i-p)))
*_i32(a,uint32(aj))=i
bf= *_i32(a,uint32(b))
if k<=bf{goto h
}
cC= *_i32(a,uint32(v))
bi=cC-base.I32_trunc_sat_f64_s(base.F64_mul(cn,base.F64_convert_i32_s(bf-k)))
goto x
ah:am=0
goto m
w:bg= *_i32(a,uint32(v))
cD= *_i32(a,uint32(x))
ak=i
al=bg+base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_div(base.F64_convert_i32_s(bg-cD),base.F64_convert_i32_s(q-p)),base.F64_convert_i32_s(i-q)))
goto l
y:an= *_i32(a,uint32(l0)+uint32(_consts[10]))
if 2<=an{goto ai
}
if c<f{goto aj
}
bp=f
ak:if f<c{goto al
}
bq=f
am:ax=bp
an:Fn2721(m,l0,d,ax,l5)
a=m.M
br=ax+1
if bq+1!=br{ax=br
goto an
}
e:goto a
ai:bj=int32(uint32(an)>>1)
F=d+an+(bj^ -1)
y=d-bj
if f!=c{goto ao
}
if y==F{Fn2721(m,l0,y,c,l5)
a=m.M
goto e
}
ao:if f<c{goto ap
}
ao=c
aq:bk=0
if bk<ao{goto ar
}
ap=bk
as:if c<f{goto at
}
aq=c
au:cF= *_i32(a,uint32(l0)+8)
bl=cF-1
if aq<bl{goto av
}
ar=bl
aw:if ar<ap{goto e
}
if y<F{goto ax
}
as=F
ay:bm=0
if bm<as{goto az
}
at=bm
aA:if F<y{goto aB
}
au=F
aC:cG= *_i32(a,uint32(l0)+4)
bn=cG-1
if au<bn{goto aD
}
av=bn
aE:if av<at{goto e
}
P=ap
aF:aw=at
aG:Fn2721(m,l0,aw,P,l5)
a=m.M
bo=aw+1
if av+1!=bo{aw=bo
goto aG
}
if P<ar{P=P+1
goto aF
}
goto e
ap:ao=f
goto aq
ar:ap=ao
goto as
at:aq=f
goto au
av:ar=aq
goto aw
ax:as=y
goto ay
az:at=as
goto aA
aB:au=y
goto aC
aD:av=au
goto aE
aj:bp=c
goto ak
al:bq=c
goto am
z:ay= *_i32(a,uint32(l0)+uint32(_consts[10]))
if 2<=ay{goto aH
}
if d<g{goto aI
}
by=g
aJ:if g<d{goto aK
}
bz=g
aL:aI=by
aM:Fn2721(m,l0,aI,c,l5)
a=m.M
bA=aI+1
if bz+1!=bA{aI=bA
goto aM
}
f:goto a
aH:bs=int32(uint32(ay)>>1)
G=c+ay+(bs^ -1)
z=c-bs
if g!=d{goto aN
}
if z==G{Fn2721(m,l0,d,z,l5)
a=m.M
goto f
}
aN:if g<d{goto aO
}
az=d
aP:bt=0
if bt<az{goto aQ
}
aA=bt
aR:if d<g{goto aS
}
aB=d
aT:cH= *_i32(a,uint32(l0)+4)
bu=cH-1
if aB<bu{goto aU
}
aC=bu
aV:if aC<aA{goto f
}
if z<G{goto aW
}
aD=G
aX:bv=0
if bv<aD{goto aY
}
aE=bv
aZ:if G<z{goto a0
}
aF=G
a1:cI= *_i32(a,uint32(l0)+8)
bw=cI-1
if aF<bw{goto a2
}
aG=bw
a3:if aG<aE{goto f
}
Q=aA
a4:aH=aE
a5:Fn2721(m,l0,Q,aH,l5)
a=m.M
bx=aH+1
if aG+1!=bx{aH=bx
goto a5
}
if Q<aC{Q=Q+1
goto a4
}
goto f
aO:az=g
goto aP
aQ:aA=az
goto aR
aS:aB=g
goto aT
aU:aC=aB
goto aV
aW:aD=z
goto aX
aY:aE=aD
goto aZ
a0:aF=z
goto a1
a2:aG=aF
goto a3
aI:by=d
goto aJ
aK:bz=d
goto aL
A:e=base.F64_add(l,N)
goto b
B:cT=Fn37860(m,l)
a=m.M
e=cT
goto b
i:e=a0
goto b
F:cW= *_f64(a,uint32(T<<3)+uint32(_consts[16]))
a0=cW
goto i
E:if base.B2i32(H!=2146435072)&base.B2i32(uint32(H)<=uint32(U+67108864))==0{goto a6
}
if bF!=0{goto a7
}
a8:cV=Fn37860(m,base.F64_abs(base.F64_div(l,N)))
a=m.M
O=cV
a9:switch T-1{case 0:goto ba
case 1:goto bb
case 2:goto bc
default:a0=O
goto i
}
bd:e=float64(-3.141592653589793)
goto b
be:e=float64(3.141592653589793)
goto b
C:switch T-2{case 0:goto be
case 1:goto bd
default:a0=l
goto i
}
D:e=base.F64_copysign(float64(1.5707963267948966),l)
goto b
a6:e=base.F64_copysign(float64(1.5707963267948966),l)
goto b
a7:if uint32(H+67108864)<uint32(U){O=float64(0)
goto a9
}
goto a8
bc:e=base.F64_add(base.F64_add(O,float64(-1.2246467991473532e-16)),float64(-3.141592653589793))
goto b
bb:e=base.F64_sub(float64(3.141592653589793),base.F64_add(O,float64(-1.2246467991473532e-16)))
goto b
ba:e=base.F64_neg(O)
goto b
bf:ce=C
aa=bM
cf=V
bg:aY=ce+1
cS=base.B2i32(0<=aa)
if 0<=aa{goto bh
}
cg=aM
bi:ch=cf-cS
if 0<r{goto bj
}
n:if aY!=J{ce=aY
aa=aa+cg
cf=ch
goto bg
}
goto a
G:cJ=m.G0
I=cJ-16
m.G0=I
aK=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(e))>>32))&2147483647
if uint32(aK)<=1072243195{goto bk
}
if 2146435072<=uint32(aK){t=base.F64_sub(e,e)
goto d
}
cK=Fn37864(m,e,I)
a=m.M
ab= *_f64(a,uint32(I)+8)
ac= *_f64(a,uint32(I))
switch cK&3-1{case 0:goto bl
case 1:goto bm
case 2:goto bn
default:}
cY=Fn37863(m,ac,ab)
a=m.M
t=cY
d:m.G0=I+16
if base.F64_ne(t,float64(0))!=0{goto bo
}
r=1
bp:cL=base.B2i32(d<g)
if d<g{goto bq
}
V=f
br:aL=base.I32_div_s(r,int32(2))
if g<d{goto bs
}
C=d
bt:aM=A<<1
if 0<r{goto bu
}
bv:if d<g{goto bw
}
J=d
bx:bL=(A-B)<<1
bM=aM-B
if d<g{goto by
}
bN=R
bz:if bN<=0{goto bA
}
if J<=C{goto a
}
bO=C
W=bM
bP=V
bB:aO=bO+1
cM=base.B2i32(0<=W)
if 0<=W{goto bC
}
bQ=aM
bD:bR=cM+bP
if 0<r{goto bE
}
bF:if aO!=J{bO=aO
W=W+bQ
bP=bR
goto bB
}
goto a
bk:if uint32(aK)<1044816030{t=float64(1)
goto d
}
cX=Fn37863(m,e,float64(0))
a=m.M
t=cX
goto d
bn:c1=Fn37865(m,ac,ab,1)
a=m.M
t=c1
goto d
bm:c0=Fn37863(m,ac,ab)
a=m.M
t=base.F64_neg(c0)
goto d
bl:cZ=Fn37865(m,ac,ab,1)
a=m.M
t=base.F64_neg(cZ)
goto d
bo:bG=1
bH=base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(a2),t))
if uint32(bH)<=uint32(bG){goto bG
}
bI=bH
bH:r=bI
goto bp
bG:bI=bG
goto bH
bq:V=c
goto br
bs:C=g
goto bt
bu:bJ=V-aL
aN=bJ
bI:Fn2721(m,l0,C,aN,l5)
a=m.M
bK=aN+1
if bK<bJ+r{aN=bK
goto bI
}
goto bv
bw:J=g
goto bx
by:bN=0-R
goto bz
bA:if J<=C{goto a
}
goto bf
bC:bQ=bL
goto bD
bE:bS=bR-aL
aP=bS
bJ:Fn2721(m,l0,aO,aP,l5)
a=m.M
bT=aP+1
if bT<bS+r{aP=bT
goto bJ
}
goto bF
H:if uint32(aQ)<1045430272{u=e
goto c
}
c2=Fn37865(m,e,float64(0),0)
a=m.M
u=c2
goto c
I:u=base.F64_sub(e,e)
goto c
L:c6=Fn37863(m,ae,ad)
a=m.M
u=base.F64_neg(c6)
goto c
K:c5=Fn37865(m,ae,ad,1)
a=m.M
u=base.F64_neg(c5)
goto c
J:c4=Fn37863(m,ae,ad)
a=m.M
u=c4
goto c
M:bU=1
bV=base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(a2),u))
if uint32(bV)<=uint32(bU){goto bK
}
bW=bV
bL:s=bW
goto N
bK:bW=bU
goto bL
O:X=d
goto P
Q:D=f
goto R
S:bX=X-aR
aT=bX
bM:Fn2721(m,l0,aT,D,l5)
a=m.M
bY=aT+1
if bY<bX+s{aT=bY
goto bM
}
goto T
U:L=f
goto V
bN:b8=D
Z=b0
b9=X
bO:aW=b8+1
cR=base.B2i32(0<=Z)
if 0<=Z{goto bP
}
ca=aS
bQ:cb=b9-cR
if 0<s{goto bR
}
bS:if aW!=L{b8=aW
Z=Z+ca
b9=cb
goto bO
}
goto a
W:b1=0-S
goto X
Y:if L<=D{goto a
}
goto bN
aa:b4=bZ
goto ab
ac:b6=b5-aR
aV=b6
bT:Fn2721(m,l0,aV,aU,l5)
a=m.M
b7=aV+1
if b7<b6+s{aV=b7
goto bT
}
goto ad
bP:ca=bZ
goto bQ
bR:cc=cb-aR
aX=cc
bU:Fn2721(m,l0,aX,aW,l5)
a=m.M
cd=aX+1
if cd<cc+s{aX=cd
goto bU
}
goto bS
bh:cg=bL
goto bi
bj:ci=ch-aL
aZ=ci
bV:Fn2721(m,l0,aY,aZ,l5)
a=m.M
cj=aZ+1
if cj<ci+r{aZ=cj
goto bV
}
goto n
goto n
}
func Fn2727(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var cO,b,cP,cQ,as,H,U,l,j,p,bk,bl,cR,bm,cS,q int32
var bn,cT,bo,cU,bp,cV,bq,cW,br,at,au,av,aw,I,z,n int32
var k,r,bs,bt,cX,bu,cY,s,bv,cZ,bw,c0,bx,c1,by,c2 int32
var bz,ax,ay,az,f,d,t,g,e,u,aA,bA,bB,ai,V,aj int32
var bC,bD,bE,bF,c3,W,aB,c4,c5,X,aC,c6,bG,bH,bI,A int32
var aD,bJ,Y,J,aE,bK,aF,aG,c7,bL,aH,aI,bM,aJ,aK,c8 int32
var bN,aL,ak,aM,bO,bP,bQ,aN,bR,aO,bS,Z,K,aP,bT,aQ int32
var aR,c9,bU,aS,aT,bV,aU,aV,da,bW,aW,al,aX,bX,bY,bZ int32
var aY,b0,b1,b2,aZ,b3,a0,db,dc,b4,a1,h,aa,b5,b6,ab int32
var am,B,dd,de,df,dg,dh,di,b7,dj,dk,dl,dm,dn,L,do int32
var dp,b8,dq,N,b9,ca,v,a2,cb,cc,a3,cd,ce,C,dr,ds int32
var dt,du,dv,dw,cf,dx,dy,dz,dA,dB,O,dC,dD,cg,dE,P int32
var ch,ci,w,a4,cj,ck,a5,cl,cm,ac,a6,a7,cn,co,cp,a8 int32
var a9,dF,dG,cq,ba,ad,i,cr,cs,ae,an,D,dH,dI,dJ,dK int32
var dL,dM,ct,dN,dO,dP,dQ,dR,Q,dS,dT,cu,dU,R,cv,cw int32
var x,bb,cx,cy,bc,cz,cA,E,dV,dW,dX,dY,dZ,d0,cB,d1 int32
var d2,d3,d4,d5,S,d6,d7,cC,d8,T,cD,cE,y,bd,cF,cG int32
var be,cH,cI,af,bf,bg int32
var cJ,cK,cL,cM,o,ag,d9,ea,eb,ah,ec,bh,c,ed,ao,ap float64
var ee,ef,eg,eh,F,ei,aq,ar,ej,ek,el,em,G,bi float64
var cN,bj int64
cO=m.G0
b=cO-16
m.G0=b
*_i32(a,uint32(b)+8)=l2
*_i32(a,uint32(b)+12)=l1
*_i32(a,uint32(b)+4)=l3
*_i32(a,uint32(b))=l4
cP= *_i32(a,uint32(l0)+uint32(_consts[17]))
if cP==0{goto t
}
cQ= *_i32(a,uint32(l0)+uint32(_consts[10]))
as=b+12
H=b+8
U=b+4
l= *_i32(a,uint32(l0)+uint32(_consts[11]))
j= *_i32(a,uint32(l0)+uint32(_consts[12]))
p= *_i32(a,uint32(as))
if p<l{goto u
}
q= *_i32(a,uint32(U))
if j<p{goto v
}
if j<q{goto w
}
if l<=q{goto k
}
bq= *_i32(a,uint32(b))
cW= *_i32(a,uint32(H))
br=bq-base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_div(base.F64_convert_i32_s(bq-cW),base.F64_convert_i32_s(q-p)),base.F64_convert_i32_s(q-l)))
x:at=l
au=br
n: *_i32(a,uint32(b))=au
*_i32(a,uint32(U))=at
k:av=1
o:if av==0{goto b
}
aw=b+8
I=b+12
z=b+4
n= *_i32(a,uint32(l0)+uint32(_consts[13]))
k= *_i32(a,uint32(l0)+uint32(_consts[14]))
r= *_i32(a,uint32(aw))
if r<n{goto y
}
s= *_i32(a,uint32(b))
if k<r{goto z
}
if k<s{goto A
}
if n<=s{goto l
}
by= *_i32(a,uint32(z))
c2= *_i32(a,uint32(I))
bz=by-base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_div(base.F64_convert_i32_s(by-c2),base.F64_convert_i32_s(s-r)),base.F64_convert_i32_s(s-n)))
B:ax=n
ay=bz
p: *_i32(a,uint32(z))=ay
*_i32(a,uint32(b))=ax
l:az=1
q:if az==0{goto b
}
f= *_i32(a,uint32(b)+4)
d= *_i32(a,uint32(b)+12)
t=f-d
g= *_i32(a,uint32(b))
e= *_i32(a,uint32(b)+8)
u=g-e
if t|u==0{goto C
}
o=base.F64_convert_i32_s(u)
ag=base.F64_convert_i32_s(t)
if base.F64_eq(ag,ag)&base.F64_eq(o,o)==0{goto D
}
cN=base.I64_reinterpret_f64(ag)
aA=base.I32_wrap_i64(int64(uint64(cN)>>32))
bA=base.I32_wrap_i64(cN)
if aA-1072693248|bA==0{goto E
}
bB=int32(uint32(aA)>>30)&2
bj=base.I64_reinterpret_f64(o)
ai=bB|base.I32_wrap_i64(int64(uint64(bj)>>63))
V=base.I32_wrap_i64(int64(uint64(bj)>>32))&2147483647
if V|base.I32_wrap_i64(bj)==0{goto F
}
aj=aA&2147483647
if aj|bA==0{goto G
}
if aj!=2146435072{goto H
}
if V!=2146435072{goto I
}
ea= *_f64(a,uint32(ai<<3)+uint32(_consts[15]))
c=ea
a:bC=31
bD=u>>(uint(bC)%32)
bE=t>>(uint(bC)%32)
bF=base.B2i32(uint32(t^bE-bE)<=uint32(u^bD-bD))
if bF==0{goto J
}
c5=m.G0
X=c5-16
m.G0=X
aC=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c))>>32))&2147483647
if uint32(aC)<=1072243195{goto K
}
if 2146435072<=uint32(aC){goto L
}
c6=Fn37864(m,c,X)
a=m.M
aq= *_f64(a,uint32(X)+8)
ar= *_f64(a,uint32(X))
switch c6&3-1{case 0:goto M
case 1:goto N
case 2:goto O
default:}
ej=Fn37865(m,ar,aq,1)
a=m.M
G=ej
c:m.G0=X+16
bi=G
P:if base.F64_eq(bi,float64(0))!=0{goto Q
}
bG=1
bH=base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(cQ),base.F64_abs(bi)))
if uint32(bH)<=uint32(bG){goto R
}
bI=bH
S:A=bI
T:if t==0{goto U
}
if u==0{goto V
}
if bF==0{goto W
}
if 0<=u{goto X
}
cn=e-g
co=d-f
cp=f
a8=g
a9=e
Y:dF=base.I32_div_s(co<<16,cn)
if a9<a8{goto b
}
dG=base.I32_div_s(A,int32(-2))
cq=0
ba=cq
ad=cp
i=a8
Z:if base.B2i32(A<=cq)==0{goto aa
}
ab:af=ba+dF
if 65536<=af{goto ac
}
if 0<=af{bf=af
bg=ad
goto r
}
bf=af+65536
bg=ad-1
r:if i!=a9{ba=bf
ad=bg
i=i+1
goto Z
}
b:m.G0=b+16
return
t:Fn2726(m,l0,l1,l2,l3,l4,l5)
a=m.M
goto b
u:bk= *_i32(a,uint32(U))
if bk<l{goto ad
}
bl= *_i32(a,uint32(H))
cR= *_i32(a,uint32(b))
cJ=base.F64_div(base.F64_convert_i32_s(cR-bl),base.F64_convert_i32_s(bk-p))
*_i32(a,uint32(H))=bl-base.I32_trunc_sat_f64_s(base.F64_mul(cJ,base.F64_convert_i32_s(p-l)))
*_i32(a,uint32(as))=l
bm= *_i32(a,uint32(U))
if bm<=j{goto k
}
cS= *_i32(a,uint32(b))
at=j
au=cS+base.I32_trunc_sat_f64_s(base.F64_mul(cJ,base.F64_convert_i32_s(j-bm)))
goto n
ad:av=0
goto o
v:if j<q{goto ae
}
bn= *_i32(a,uint32(H))
cT= *_i32(a,uint32(b))
cK=base.F64_div(base.F64_convert_i32_s(cT-bn),base.F64_convert_i32_s(q-p))
*_i32(a,uint32(H))=bn+base.I32_trunc_sat_f64_s(base.F64_mul(cK,base.F64_convert_i32_s(j-p)))
*_i32(a,uint32(as))=j
bo= *_i32(a,uint32(U))
if l<=bo{goto k
}
cU= *_i32(a,uint32(b))
br=cU-base.I32_trunc_sat_f64_s(base.F64_mul(cK,base.F64_convert_i32_s(bo-l)))
goto x
ae:av=0
goto o
w:bp= *_i32(a,uint32(b))
cV= *_i32(a,uint32(H))
at=j
au=bp+base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_div(base.F64_convert_i32_s(bp-cV),base.F64_convert_i32_s(q-p)),base.F64_convert_i32_s(j-q)))
goto n
y:bs= *_i32(a,uint32(b))
if bs<n{goto af
}
bt= *_i32(a,uint32(I))
cX= *_i32(a,uint32(z))
cL=base.F64_div(base.F64_convert_i32_s(cX-bt),base.F64_convert_i32_s(bs-r))
*_i32(a,uint32(I))=bt-base.I32_trunc_sat_f64_s(base.F64_mul(cL,base.F64_convert_i32_s(r-n)))
*_i32(a,uint32(aw))=n
bu= *_i32(a,uint32(b))
if bu<=k{goto l
}
cY= *_i32(a,uint32(z))
ax=k
ay=cY+base.I32_trunc_sat_f64_s(base.F64_mul(cL,base.F64_convert_i32_s(k-bu)))
goto p
af:az=0
goto q
z:if k<s{goto ag
}
bv= *_i32(a,uint32(I))
cZ= *_i32(a,uint32(z))
cM=base.F64_div(base.F64_convert_i32_s(cZ-bv),base.F64_convert_i32_s(s-r))
*_i32(a,uint32(I))=bv+base.I32_trunc_sat_f64_s(base.F64_mul(cM,base.F64_convert_i32_s(k-r)))
*_i32(a,uint32(aw))=k
bw= *_i32(a,uint32(b))
if n<=bw{goto l
}
c0= *_i32(a,uint32(z))
bz=c0-base.I32_trunc_sat_f64_s(base.F64_mul(cM,base.F64_convert_i32_s(bw-n)))
goto B
ag:az=0
goto q
A:bx= *_i32(a,uint32(z))
c1= *_i32(a,uint32(I))
ax=k
ay=bx+base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_div(base.F64_convert_i32_s(bx-c1),base.F64_convert_i32_s(s-r)),base.F64_convert_i32_s(k-s)))
goto p
C:Fn2721(m,l0,d,e,l5)
a=m.M
goto b
D:c=base.F64_add(o,ag)
goto a
E:d9=Fn37860(m,o)
a=m.M
c=d9
goto a
m:c=bh
goto a
I:ec= *_f64(a,uint32(ai<<3)+uint32(_consts[16]))
bh=ec
goto m
H:if base.B2i32(V!=2146435072)&base.B2i32(uint32(V)<=uint32(aj+67108864))==0{goto ah
}
if bB!=0{goto ai
}
aj:eb=Fn37860(m,base.F64_abs(base.F64_div(o,ag)))
a=m.M
ah=eb
ak:switch ai-1{case 0:goto al
case 1:goto am
case 2:goto an
default:bh=ah
goto m
}
ao:c=float64(-3.141592653589793)
goto a
ap:c=float64(3.141592653589793)
goto a
F:switch ai-2{case 0:goto ap
case 1:goto ao
default:bh=o
goto m
}
G:c=base.F64_copysign(float64(1.5707963267948966),o)
goto a
ah:c=base.F64_copysign(float64(1.5707963267948966),o)
goto a
ai:if uint32(V+67108864)<uint32(aj){ah=float64(0)
goto ak
}
goto aj
an:c=base.F64_add(base.F64_add(ah,float64(-1.2246467991473532e-16)),float64(-3.141592653589793))
goto a
am:c=base.F64_sub(float64(3.141592653589793),base.F64_add(ah,float64(-1.2246467991473532e-16)))
goto a
al:c=base.F64_neg(ah)
goto a
J:c3=m.G0
W=c3-16
m.G0=W
aB=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c))>>32))&2147483647
if uint32(aB)<=1072243195{goto aq
}
if 2146435072<=uint32(aB){F=base.F64_sub(c,c)
goto d
}
c4=Fn37864(m,c,W)
a=m.M
ao= *_f64(a,uint32(W)+8)
ap= *_f64(a,uint32(W))
switch c4&3-1{case 0:goto ar
case 1:goto as
case 2:goto at
default:}
ee=Fn37863(m,ap,ao)
a=m.M
F=ee
d:m.G0=W+16
bi=F
goto P
aq:if uint32(aB)<1044816030{F=float64(1)
goto d
}
ed=Fn37863(m,c,float64(0))
a=m.M
F=ed
goto d
at:eh=Fn37865(m,ap,ao,1)
a=m.M
F=eh
goto d
as:eg=Fn37863(m,ap,ao)
a=m.M
F=base.F64_neg(eg)
goto d
ar:ef=Fn37865(m,ap,ao,1)
a=m.M
F=base.F64_neg(ef)
goto d
K:if uint32(aC)<1045430272{G=c
goto c
}
ei=Fn37865(m,c,float64(0),0)
a=m.M
G=ei
goto c
L:G=base.F64_sub(c,c)
goto c
O:em=Fn37863(m,ar,aq)
a=m.M
G=base.F64_neg(em)
goto c
N:el=Fn37865(m,ar,aq,1)
a=m.M
G=base.F64_neg(el)
goto c
M:ek=Fn37863(m,ar,aq)
a=m.M
G=ek
goto c
Q:A=1
goto T
R:bI=bG
goto S
U:aD= *_i32(a,uint32(l0)+uint32(_consts[10]))
if 2<=aD{goto au
}
if g<e{goto av
}
bP=e
aw:if e<g{goto ax
}
bQ=e
ay:aN=bP
az:Fn2721(m,l0,d,aN,l5)
a=m.M
bR=aN+1
if bQ+1!=bR{aN=bR
goto az
}
i:goto b
au:bJ=int32(uint32(aD)>>1)
Y=d+aD+(bJ^ -1)
J=d-bJ
if e!=g{goto aA
}
if J==Y{Fn2721(m,l0,J,g,l5)
a=m.M
goto i
}
aA:if e<g{goto aB
}
aE=g
aC:bK=0
if bK<aE{goto aD
}
aF=bK
aE:if g<e{goto aF
}
aG=g
aG:c7= *_i32(a,uint32(l0)+8)
bL=c7-1
if aG<bL{goto aH
}
aH=bL
aI:if aH<aF{goto i
}
if J<Y{goto aJ
}
aI=Y
aK:bM=0
if bM<aI{goto aL
}
aJ=bM
aM:if Y<J{goto aN
}
aK=Y
aO:c8= *_i32(a,uint32(l0)+4)
bN=c8-1
if aK<bN{goto aP
}
aL=bN
aQ:if aL<aJ{goto i
}
ak=aF
aR:aM=aJ
aS:Fn2721(m,l0,aM,ak,l5)
a=m.M
bO=aM+1
if aL+1!=bO{aM=bO
goto aS
}
if ak<aH{ak=ak+1
goto aR
}
goto i
aB:aE=e
goto aC
aD:aF=aE
goto aE
aF:aG=e
goto aG
aH:aH=aG
goto aI
aJ:aI=J
goto aK
aL:aJ=aI
goto aM
aN:aK=J
goto aO
aP:aL=aK
goto aQ
av:bP=g
goto aw
ax:bQ=g
goto ay
V:aO= *_i32(a,uint32(l0)+uint32(_consts[10]))
if 2<=aO{goto aT
}
if f<d{goto aU
}
bY=d
aV:if d<f{goto aW
}
bZ=d
aX:aY=bY
aY:Fn2721(m,l0,aY,e,l5)
a=m.M
b0=aY+1
if bZ+1!=b0{aY=b0
goto aY
}
j:goto b
aT:bS=int32(uint32(aO)>>1)
Z=e+aO+(bS^ -1)
K=e-bS
if d!=f{goto aZ
}
if K==Z{Fn2721(m,l0,f,K,l5)
a=m.M
goto j
}
aZ:if d<f{goto a0
}
aP=f
a1:bT=0
if bT<aP{goto a2
}
aQ=bT
a3:if f<d{goto a4
}
aR=f
a5:c9= *_i32(a,uint32(l0)+4)
bU=c9-1
if aR<bU{goto a6
}
aS=bU
a7:if aS<aQ{goto j
}
if K<Z{goto a8
}
aT=Z
a9:bV=0
if bV<aT{goto ba
}
aU=bV
bb:if Z<K{goto bc
}
aV=Z
bd:da= *_i32(a,uint32(l0)+8)
bW=da-1
if aV<bW{goto be
}
aW=bW
bf:if aW<aU{goto j
}
al=aQ
bg:aX=aU
bh:Fn2721(m,l0,al,aX,l5)
a=m.M
bX=aX+1
if aW+1!=bX{aX=bX
goto bh
}
if al<aS{al=al+1
goto bg
}
goto j
a0:aP=d
goto a1
a2:aQ=aP
goto a3
a4:aR=d
goto a5
a6:aS=aR
goto a7
a8:aT=K
goto a9
ba:aU=aT
goto bb
bc:aV=K
goto bd
be:aW=aV
goto bf
aU:bY=f
goto aV
aW:bZ=f
goto aX
W:if 0<=t{goto bi
}
b1=e-g
b2=d-f
aZ=f
b3=g
a0=d
bj:db=base.I32_div_s(b1<<16,b2)
if a0<aZ{goto b
}
dc=base.I32_div_s(A,int32(-2))
b4=0
a1=b4
h=aZ
aa=b3
bk:if base.B2i32(A<=b4)==0{goto bl
}
bm:ac=a1+db
if 65536<=ac{goto bn
}
if 0<=ac{a6=ac
a7=aa
goto s
}
a6=ac+65536
a7=aa-1
s:if h!=a0{a1=a6
h=h+1
aa=a7
goto bk
}
goto b
bi:b1=u
b2=t
aZ=d
b3=e
a0=f
goto bj
bl:b5=aa+dc
b6=255
ab=int32(uint32(a1)>>8)&b6
am=ab^b6
B=b5
bo:dd= *_i32(a,uint32(l0)+uint32(_consts[13]))
if B<dd{goto e
}
de= *_i32(a,uint32(l0)+uint32(_consts[14]))
if de<B{goto e
}
df= *_i32(a,uint32(l0)+uint32(_consts[11]))
if h<df{goto e
}
dg= *_i32(a,uint32(l0)+uint32(_consts[12]))
if dg<h{goto e
}
dh= *_i32(a,uint32(l0)+uint32(_consts[17]))
if dh!=0{goto bp
}
dl= *_i32(a,uint32(l0))
dm= *_i32(a,uint32(dl+B<<2))
dn=int32(*_u8(a,uint32(dm+h)))
L=dn
bq:if L==l5{goto e
}
if ab!=0{goto br
}
bs:dp= *_i32(a,uint32(l0)+uint32(_consts[18]))
b8=2
dq= *_i32(a,uint32(dp+B<<(uint(b8)%32)))
N=255
b9=l5&N
ca=(L&N-b9)*ab
v=8
a2=128
cb=int32(uint32(l5)>>(uint(v)%32))&N
cc=(int32(uint32(L)>>(uint(v)%32))&N-cb)*ab
a3=16
cd=int32(uint32(l5)>>(uint(a3)%32))&N
ce=(int32(uint32(L)>>(uint(a3)%32))&N-cd)*ab
*_i32(a,uint32(dq+h<<(uint(b8)%32)))=(ca+ca>>(uint(v)%32)+a2)>>(uint(v)%32)+b9+(cc+cb<<(uint(v)%32)+cc>>(uint(v)%32)+a2)&-256+(int32(uint32(ce+int32(uint32(ce)>>(uint(v)%32))+a2)>>(uint(v)%32))+cd)<<(uint(a3)%32)
e:C=B+1
dr= *_i32(a,uint32(l0)+uint32(_consts[13]))
if C<dr{goto f
}
ds= *_i32(a,uint32(l0)+uint32(_consts[14]))
if ds<C{goto f
}
dt= *_i32(a,uint32(l0)+uint32(_consts[11]))
if h<dt{goto f
}
du= *_i32(a,uint32(l0)+uint32(_consts[12]))
if du<h{goto f
}
dv= *_i32(a,uint32(l0)+uint32(_consts[17]))
if dv!=0{goto bt
}
dz= *_i32(a,uint32(l0))
dA= *_i32(a,uint32(dz+C<<2))
dB=int32(*_u8(a,uint32(dA+h)))
O=dB
bu:if O==l5{goto f
}
if am!=0{goto bv
}
bw:dD= *_i32(a,uint32(l0)+uint32(_consts[18]))
cg=2
dE= *_i32(a,uint32(dD+C<<(uint(cg)%32)))
P=255
ch=l5&P
ci=(O&P-ch)*am
w=8
a4=128
cj=int32(uint32(l5)>>(uint(w)%32))&P
ck=(int32(uint32(O)>>(uint(w)%32))&P-cj)*am
a5=16
cl=int32(uint32(l5)>>(uint(a5)%32))&P
cm=(int32(uint32(O)>>(uint(a5)%32))&P-cl)*am
*_i32(a,uint32(dE+h<<(uint(cg)%32)))=(ci+ci>>(uint(w)%32)+a4)>>(uint(w)%32)+ch+(ck+cj<<(uint(w)%32)+ck>>(uint(w)%32)+a4)&-256+(int32(uint32(cm+int32(uint32(cm)>>(uint(w)%32))+a4)>>(uint(w)%32))+cl)<<(uint(a5)%32)
f:if C<b5+A{B=C
goto bo
}
goto bm
bp:di= *_i32(a,uint32(l0)+uint32(_consts[18]))
b7=2
dj= *_i32(a,uint32(di+B<<(uint(b7)%32)))
dk= *_i32(a,uint32(dj+h<<(uint(b7)%32)))
L=dk
goto bq
br:do= *_i32(a,uint32(l0)+uint32(_consts[19]))
if L==do{goto e
}
goto bs
bt:dw= *_i32(a,uint32(l0)+uint32(_consts[18]))
cf=2
dx= *_i32(a,uint32(dw+C<<(uint(cf)%32)))
dy= *_i32(a,uint32(dx+h<<(uint(cf)%32)))
O=dy
goto bu
bv:dC= *_i32(a,uint32(l0)+uint32(_consts[19]))
if O==dC{goto f
}
goto bw
bn:a6=ac-65536
a7=aa+1
goto s
X:cn=u
co=t
cp=d
a8=e
a9=g
goto Y
aa:cr=ad+dG
cs=255
ae=int32(uint32(ba)>>8)&cs
an=ae^cs
D=cr
bx:dH= *_i32(a,uint32(l0)+uint32(_consts[13]))
if i<dH{goto g
}
dI= *_i32(a,uint32(l0)+uint32(_consts[14]))
if dI<i{goto g
}
dJ= *_i32(a,uint32(l0)+uint32(_consts[11]))
if D<dJ{goto g
}
dK= *_i32(a,uint32(l0)+uint32(_consts[12]))
if dK<D{goto g
}
dL= *_i32(a,uint32(l0)+uint32(_consts[17]))
if dL!=0{goto by
}
dP= *_i32(a,uint32(l0))
dQ= *_i32(a,uint32(dP+i<<2))
dR=int32(*_u8(a,uint32(dQ+D)))
Q=dR
bz:if Q==l5{goto g
}
if ae!=0{goto bA
}
bB:dT= *_i32(a,uint32(l0)+uint32(_consts[18]))
cu=2
dU= *_i32(a,uint32(dT+i<<(uint(cu)%32)))
R=255
cv=l5&R
cw=(Q&R-cv)*ae
x=8
bb=128
cx=int32(uint32(l5)>>(uint(x)%32))&R
cy=(int32(uint32(Q)>>(uint(x)%32))&R-cx)*ae
bc=16
cz=int32(uint32(l5)>>(uint(bc)%32))&R
cA=(int32(uint32(Q)>>(uint(bc)%32))&R-cz)*ae
*_i32(a,uint32(dU+D<<(uint(cu)%32)))=(cw+cw>>(uint(x)%32)+bb)>>(uint(x)%32)+cv+(cy+cx<<(uint(x)%32)+cy>>(uint(x)%32)+bb)&-256+(int32(uint32(cA+int32(uint32(cA)>>(uint(x)%32))+bb)>>(uint(x)%32))+cz)<<(uint(bc)%32)
g:E=D+1
dV= *_i32(a,uint32(l0)+uint32(_consts[13]))
if i<dV{goto h
}
dW= *_i32(a,uint32(l0)+uint32(_consts[14]))
if dW<i{goto h
}
dX= *_i32(a,uint32(l0)+uint32(_consts[11]))
if E<dX{goto h
}
dY= *_i32(a,uint32(l0)+uint32(_consts[12]))
if dY<E{goto h
}
dZ= *_i32(a,uint32(l0)+uint32(_consts[17]))
if dZ!=0{goto bC
}
d3= *_i32(a,uint32(l0))
d4= *_i32(a,uint32(d3+i<<2))
d5=int32(*_u8(a,uint32(d4+E)))
S=d5
bD:if S==l5{goto h
}
if an!=0{goto bE
}
bF:d7= *_i32(a,uint32(l0)+uint32(_consts[18]))
cC=2
d8= *_i32(a,uint32(d7+i<<(uint(cC)%32)))
T=255
cD=l5&T
cE=(S&T-cD)*an
y=8
bd=128
cF=int32(uint32(l5)>>(uint(y)%32))&T
cG=(int32(uint32(S)>>(uint(y)%32))&T-cF)*an
be=16
cH=int32(uint32(l5)>>(uint(be)%32))&T
cI=(int32(uint32(S)>>(uint(be)%32))&T-cH)*an
*_i32(a,uint32(d8+E<<(uint(cC)%32)))=(cE+cE>>(uint(y)%32)+bd)>>(uint(y)%32)+cD+(cG+cF<<(uint(y)%32)+cG>>(uint(y)%32)+bd)&-256+(int32(uint32(cI+int32(uint32(cI)>>(uint(y)%32))+bd)>>(uint(y)%32))+cH)<<(uint(be)%32)
h:if E<cr+A{D=E
goto bx
}
goto ab
by:dM= *_i32(a,uint32(l0)+uint32(_consts[18]))
ct=2
dN= *_i32(a,uint32(dM+i<<(uint(ct)%32)))
dO= *_i32(a,uint32(dN+D<<(uint(ct)%32)))
Q=dO
goto bz
bA:dS= *_i32(a,uint32(l0)+uint32(_consts[19]))
if Q==dS{goto g
}
goto bB
bC:d0= *_i32(a,uint32(l0)+uint32(_consts[18]))
cB=2
d1= *_i32(a,uint32(d0+i<<(uint(cB)%32)))
d2= *_i32(a,uint32(d1+E<<(uint(cB)%32)))
S=d2
goto bD
bE:d6= *_i32(a,uint32(l0)+uint32(_consts[19]))
if S==d6{goto h
}
goto bF
ac:bf=af-65536
bg=ad+1
goto r
}
func Fn3018(m*base.Module,l0 int32,l1 int32){a:=m.M
var a4,a5,f,d,W,a6,a7,a8,a9,b,ba,bb,bc,bd,be,bf int32
var bg,X,Y,bh,Z,q,aa,bi,ab,ac,ad,bj,bk,c,F,bl int32
var bm,bn,e,bo,r,ae,af,G,ag,bp,s,ah,bq,br,bs,bt int32
var bu,bv,t,ai,aj,H,k,bw,u,bx,ak,by,bz,al,bA,bB int32
var am,bC,bD,I,an,v,ao,bE,bF,ap,aq,bG,g,bH,ar,bI int32
var J,bJ,bK,bL,bM,bN,bO,bP,bQ,bR,w,as,K,l,bS,x int32
var bT,at,bU,bV,au,bW,bX,av,bY,bZ,L,aw,y,ax,b0,b1 int32
var ay,az,b2,b3,b4,b5,b6,b7,b8,b9,ca,cb,aA,aB,h,cc int32
var cd,i,ce,aC,N,n,j,aD,cf,cg,ch,ci,cj,ck,cl,z int32
var aE,aF,O,o,cm,A,cn,aG,co,cp,aH,cq,cr,aI,cs,ct int32
var P,aJ,B,aK,cu,cv,aL,aM,cw,cx,cy,cz,cA,cB,cC,cD int32
var Q,aN,cE,cF,cG,cH,cI,cJ,C,aO,aP,R,p,cK,D,cL int32
var aQ,cM,cN,aR,cO,cP,aS,cQ,cR,S,aT,E,aU,cS,cT,aV int32
var aW,cU,cV,cW,cX,cY,cZ,c0,c1,c2,c3,c4,T,aX,U,aY int32
var aZ,a0,a1,c5,c6,c7,a2,c8,c9,da,db,dc,dd,a3 int32
var V,de,df int64
a4=m.G0
a5=m.G4
if a4-a5<65536{goto l
}
f=m.G0
d=f+ -64
m.G0=d
W=0
*_i32(a,uint32(d)+52)=W
*_i32(a,uint32(d)+48)=W
*_i64(a,uint32(d)+40)=0
a6= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(f+-32))=f+ -16
*_i32(a,uint32(d)+16)=f+ -8
*_i32(a,uint32(d)+20)=f+ -4
*_i32(a,uint32(d)+24)=f+ -24
*_i32(a,uint32(d)+28)=f+ -12
a7=Fn11538(m,a6,9207458,f+-48)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if a7== -1{goto b
}
a9= *_i32(a,uint32(d)+56)
b=Fn13252(m,27981064,a9)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if b!=0{goto m
}
n:Fn11511(m,1,8776617,0)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
b:m.G0=d- -64
return
l:base.Wasm_trap_unreachable()
for{}
a:return
o:bd= *_i32(a,uint32(d)+60)
be= *_i32(a,uint32(bd)+16)
if be==0{goto p
}
V= *_i64(a,uint32(d)+40)
if V<0{goto q
}
X= *_i32(a,uint32(b)+32)
if V==0{goto r
}
Y=X*255
if uint64(V)<=uint64(base.I64_extend_i32_u(Y)){goto c
}
*_i32(a,uint32(d))=Y
Fn11511(m,3,8996589,d)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
goto b
m:bb=int32(*_u8(a,uint32(b)+44))
if bb&1!=0{goto o
}
goto n
p:Fn11516(m,2)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
goto b
q:Fn11511(m,3,9434711,0)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
goto b
c:Z= *_i32(a,uint32(b)+40)
q= *_i32(a,uint32(b)+48)
if q!=0{goto s
}
bj=Fn11470(m,1,Z)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
c=bj
t:F=0
bl= *_i32(a,uint32(b)+4)
m.T0[bl].(func(*base.Module,int32,int32))(m,c,F)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
bn= *_i32(a,uint32(b)+36)
e=Fn11462(m,bn)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
r= *_i32(a,uint32(d)+48)
ae=r+20
if r==0{goto u
}
G= *_i32(a,uint32(r)+16)
ag= *_i32(a,uint32(b)+36)
if ag!=0{goto v
}
w:bp= *_i32(a,uint32(b)+36)
if uint32(bp)<uint32(G){goto x
}
s=G
d:if s==0{goto e
}
if r!=0{goto y
}
ah=9844351
z:base.MemoryCopy(m,e,ah,s)
e:t= *_i32(a,uint32(b)+36)
if t==0{goto f
}
ai=t&3
aj=0
if 4<=uint32(t){goto A
}
an=aj
B:v=an+e
ao=ai
C:bE=int32(*_u8(a,uint32(v)))
bF=bE^54
*_u8(a,uint32(v))=uint8(bF)
ap=1
aq=ao-ap
if aq!=0{v=v+ap
ao=aq
goto C
}
f:bG= *_i32(a,uint32(b)+32)
g=Fn11462(m,bG)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
ar= *_i32(a,uint32(d)+60)
bI= *_i32(a,uint32(ar)+16)
J=0
bJ= *_i32(a,uint32(b)+4)
m.T0[bJ].(func(*base.Module,int32,int32))(m,c,J)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
bL= *_i32(a,uint32(b)+36)
bM= *_i32(a,uint32(b)+8)
m.T0[bM].(func(*base.Module,int32,int32,int32))(m,c,e,bL)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
bO= *_i32(a,uint32(b)+8)
m.T0[bO].(func(*base.Module,int32,int32,int32))(m,c,ar+20,bI)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
bQ= *_i32(a,uint32(b)+12)
m.T0[bQ].(func(*base.Module,int32,int32))(m,g,c)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
w= *_i32(a,uint32(b)+36)
if w==0{goto g
}
as=w&3
if 4<=uint32(w){goto D
}
aw=J
E:y=aw+e
ax=as
F:b0=int32(*_u8(a,uint32(y)))
b1=b0^106
*_u8(a,uint32(y))=uint8(b1)
ay=1
az=ax-ay
if az!=0{y=y+ay
ax=az
goto F
}
g:b2= *_i32(a,uint32(b)+32)
b3= *_i32(a,uint32(b)+4)
m.T0[b3].(func(*base.Module,int32,int32))(m,c,0)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
b5= *_i32(a,uint32(b)+36)
b6= *_i32(a,uint32(b)+8)
m.T0[b6].(func(*base.Module,int32,int32,int32))(m,c,e,b5)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
b8= *_i32(a,uint32(b)+8)
m.T0[b8].(func(*base.Module,int32,int32,int32))(m,c,g,b2)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
ca= *_i32(a,uint32(b)+12)
m.T0[ca].(func(*base.Module,int32,int32))(m,g,c)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
aA= *_i32(a,uint32(b)+36)
if aA!=0{goto G
}
H:aB= *_i32(a,uint32(d)+40)
h=Fn11462(m,(aB+28)&-8)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
*_i64(a,uint32(h))=94489280513
*_i32(a,uint32(h)+16)=aB
*_i64(a,uint32(h)+8)=0
cd= *_i32(a,uint32(b)+32)
i=Fn11462(m,cd)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
de= *_i64(a,uint32(d)+40)
aC= *_i32(a,uint32(b)+32)
df=base.I64_div_s(de-1,base.I64_extend_i32_u(aC))
N=base.I32_wrap_i64(df)+1
if N!=0{goto I
}
J:aZ= *_i32(a,uint32(b)+36)
if aZ!=0{goto K
}
L:a0= *_i32(a,uint32(b)+32)
if a0!=0{goto M
}
N:a1= *_i32(a,uint32(b)+32)
if a1!=0{goto O
}
P:Fn11415(m,e)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
c6= *_i32(a,uint32(b)+48)
if c6!=0{goto Q
}
a2=c
R:Fn11415(m,a2)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
Fn11415(m,g)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
Fn11415(m,i)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
db= *_i32(a,uint32(d)+40)
dc=0
*_u8(a,uint32(h+db+20))=uint8(dc)
*_i32(a,uint32(l1))=h
dd= *_i32(a,uint32(h)+4)
if dd&64!=0{goto S
}
a3=262
T: *_i32(a,uint32(l1)+8)=a3
goto b
r: *_i64(a,uint32(d)+40)=base.I64_extend_i32_u(X)
goto c
s:aa=Fn11470(m,1,q+Z)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
ab=1
ac=q-aa&(q-ab)
ad=aa+ac
*_u8(a,uint32(ad-ab))=uint8(ac)
c=ad
goto t
x:bq= *_i32(a,uint32(b)+4)
m.T0[bq].(func(*base.Module,int32,int32))(m,c,0)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
bs= *_i32(a,uint32(b)+8)
m.T0[bs].(func(*base.Module,int32,int32,int32))(m,c,ae,G)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
bu= *_i32(a,uint32(b)+12)
m.T0[bu].(func(*base.Module,int32,int32))(m,e,c)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
goto e
u:af= *_i32(a,uint32(b)+36)
if af==0{s=F
goto d
}
base.MemoryFill(m,e,int32(0),af)
s=F
goto d
v:base.MemoryFill(m,e,int32(0),ag)
goto w
y:ah=ae
goto z
A:H=aj
U:k=H+e
bw=int32(*_u8(a,uint32(k)))
u=54
bx=bw^u
*_u8(a,uint32(k))=uint8(bx)
ak=k+1
by=int32(*_u8(a,uint32(ak)))
bz=by^u
*_u8(a,uint32(ak))=uint8(bz)
al=k+2
bA=int32(*_u8(a,uint32(al)))
bB=bA^u
*_u8(a,uint32(al))=uint8(bB)
am=k+3
bC=int32(*_u8(a,uint32(am)))
bD=bC^u
*_u8(a,uint32(am))=uint8(bD)
I=H+4
if t&-4!=I{H=I
goto U
}
if ai==0{goto f
}
an=I
goto B
D:K=J
V:l=K+e
bS=int32(*_u8(a,uint32(l)))
x=106
bT=bS^x
*_u8(a,uint32(l))=uint8(bT)
at=l+1
bU=int32(*_u8(a,uint32(at)))
bV=bU^x
*_u8(a,uint32(at))=uint8(bV)
au=l+2
bW=int32(*_u8(a,uint32(au)))
bX=bW^x
*_u8(a,uint32(au))=uint8(bX)
av=l+3
bY=int32(*_u8(a,uint32(av)))
bZ=bY^x
*_u8(a,uint32(av))=uint8(bZ)
L=K+4
if w&-4!=L{K=L
goto V
}
if as==0{goto g
}
aw=L
goto E
G:base.MemoryFill(m,e,int32(0),aA)
goto H
I:n=aC
j=1
W: *_u8(a,uint32(d)+39)=uint8(j)
aD= *_i32(a,uint32(b)+36)
if aD!=0{goto X
}
Y:cf= *_i32(a,uint32(b)+36)
if uint32(cf)<uint32(n){goto Z
}
if n==0{goto h
}
base.MemoryCopy(m,e,g,n)
h:z= *_i32(a,uint32(b)+36)
if z==0{goto i
}
aE=z&3
aF=0
if 4<=uint32(z){goto aa
}
aJ=aF
ab:B=aJ+e
aK=aE
ac:cu=int32(*_u8(a,uint32(B)))
cv=cu^54
*_u8(a,uint32(B))=uint8(cv)
aL=1
aM=aK-aL
if aM!=0{B=B+aL
aK=aM
goto ac
}
i:cw= *_i32(a,uint32(b)+4)
m.T0[cw].(func(*base.Module,int32,int32))(m,c,0)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
cy= *_i32(a,uint32(b)+36)
cz= *_i32(a,uint32(b)+8)
m.T0[cz].(func(*base.Module,int32,int32,int32))(m,c,e,cy)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
if 2<=uint32(j){goto ad
}
ae:Q= *_i32(a,uint32(d)+52)
if Q==0{goto j
}
aN= *_i32(a,uint32(Q)+16)
if aN==0{goto j
}
cE= *_i32(a,uint32(b)+8)
m.T0[cE].(func(*base.Module,int32,int32,int32))(m,c,Q+20,aN)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
j:cG= *_i32(a,uint32(b)+8)
m.T0[cG].(func(*base.Module,int32,int32,int32))(m,c,f+-25,1)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
cI= *_i32(a,uint32(b)+12)
m.T0[cI].(func(*base.Module,int32,int32))(m,i,c)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
C= *_i32(a,uint32(b)+36)
if C==0{goto k
}
aO=C&3
aP=0
if 4<=uint32(C){goto af
}
aT=aP
ag:E=aT+e
aU=aO
ah:cS=int32(*_u8(a,uint32(E)))
cT=cS^106
*_u8(a,uint32(E))=uint8(cT)
aV=1
aW=aU-aV
if aW!=0{E=E+aV
aU=aW
goto ah
}
k:cU= *_i32(a,uint32(b)+32)
cV= *_i32(a,uint32(b)+4)
m.T0[cV].(func(*base.Module,int32,int32))(m,c,0)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
cX= *_i32(a,uint32(b)+36)
cY= *_i32(a,uint32(b)+8)
m.T0[cY].(func(*base.Module,int32,int32,int32))(m,c,e,cX)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
c0= *_i32(a,uint32(b)+8)
m.T0[c0].(func(*base.Module,int32,int32,int32))(m,c,i,cU)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
c2= *_i32(a,uint32(b)+12)
m.T0[c2].(func(*base.Module,int32,int32))(m,i,c)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
c4= *_i32(a,uint32(d)+40)
T= *_i32(a,uint32(b)+32)
aX=T*(j-1)
if j==N{goto ai
}
U=T
aj:if U!=0{goto ak
}
al:aY=j+1
if uint32(aY)<=uint32(N){n=T
j=aY
goto W
}
goto J
X:base.MemoryFill(m,e,int32(0),aD)
goto Y
Z:cg= *_i32(a,uint32(b)+4)
m.T0[cg].(func(*base.Module,int32,int32))(m,c,0)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
ci= *_i32(a,uint32(b)+8)
m.T0[ci].(func(*base.Module,int32,int32,int32))(m,c,g,n)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
ck= *_i32(a,uint32(b)+12)
m.T0[ck].(func(*base.Module,int32,int32))(m,e,c)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
goto h
aa:O=aF
am:o=O+e
cm=int32(*_u8(a,uint32(o)))
A=54
cn=cm^A
*_u8(a,uint32(o))=uint8(cn)
aG=o+1
co=int32(*_u8(a,uint32(aG)))
cp=co^A
*_u8(a,uint32(aG))=uint8(cp)
aH=o+2
cq=int32(*_u8(a,uint32(aH)))
cr=cq^A
*_u8(a,uint32(aH))=uint8(cr)
aI=o+3
cs=int32(*_u8(a,uint32(aI)))
ct=cs^A
*_u8(a,uint32(aI))=uint8(ct)
P=O+4
if z&-4!=P{O=P
goto am
}
if aE==0{goto i
}
aJ=P
goto ab
ad:cB= *_i32(a,uint32(b)+32)
cC= *_i32(a,uint32(b)+8)
m.T0[cC].(func(*base.Module,int32,int32,int32))(m,c,i,cB)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
goto ae
af:R=aP
an:p=R+e
cK=int32(*_u8(a,uint32(p)))
D=106
cL=cK^D
*_u8(a,uint32(p))=uint8(cL)
aQ=p+1
cM=int32(*_u8(a,uint32(aQ)))
cN=cM^D
*_u8(a,uint32(aQ))=uint8(cN)
aR=p+2
cO=int32(*_u8(a,uint32(aR)))
cP=cO^D
*_u8(a,uint32(aR))=uint8(cP)
aS=p+3
cQ=int32(*_u8(a,uint32(aS)))
cR=cQ^D
*_u8(a,uint32(aS))=uint8(cR)
S=R+4
if C&-4!=S{R=S
goto an
}
if aO==0{goto k
}
aT=S
goto ag
ai:U=c4-aX
goto aj
ak:base.MemoryCopy(m,aX+(h+20),i,U)
goto al
K:base.MemoryFill(m,e,int32(0),aZ)
goto L
M:base.MemoryFill(m,i,int32(0),a0)
goto N
O:base.MemoryFill(m,g,int32(0),a1)
goto P
Q:c7=int32(*_u8(a,uint32(c-1)))
a2=c-c7
goto R
S:a3=6
goto T
}
func Fn4556(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{c:=m.M
var y,C,v,w,k,b,j,h,z,d,Q,D,R,S,a,p int32
var q,T,E,F,G,H,I,J,K,l,n,U,L,N,O,e int32
var x,P,A,B,i,s,t,u,V,W,X,Y,Z,f,g,r int32
var o int32
y= *(*int32)(unsafe.Add(c,uint32(l0)))
C= *(*int32)(unsafe.Add(c,uint32(l1)))
v=y+C
if C==0{goto y
}
w=l2+l3<<2
k=y
b=l2
z:j=k+1
h=int32(*(*uint8)(unsafe.Add(c,uint32(k))))
if base.B2i32(129<=uint32(h))&base.B2i32(h!=160)==0{goto A
}
if uint32((h+95)&255)<=62{goto B
}
if uint32(h)<=237{goto C
}
switch h-253{case 0:goto D
case 1:goto E
case 2:goto F
default:O=j
}
G: *(*int32)(unsafe.Add(c,uint32(b)))= -1
e=O
a:f=e
g=b+4
b:if uint32(v)<=uint32(f){r=g
o=f
goto f
}
if uint32(g)<uint32(w){k=f
b=g
goto z
}
r=g
o=f
f: *(*int32)(unsafe.Add(c,uint32(l0)))=o
*(*int32)(unsafe.Add(c,uint32(l1)))=v-o
return(r-l2)>>2
y:r=l2
o=y
goto f
A:z=b+4
if h!=128{goto H
}
*(*int32)(unsafe.Add(c,uint32(b)))=92
f=j
g=z
goto b
I: *(*int32)(unsafe.Add(c,uint32(b)))=h
f=j
g=z
goto b
H:if h!=92{goto I
}
*(*int32)(unsafe.Add(c,uint32(b)))=165
f=j
g=z
goto b
g:if(w-b)>>2<s{goto J
}
V=int32(*(*uint16)(unsafe.Add(c,uint32(i)+2)))
*(*int32)(unsafe.Add(c,uint32(b)))=V
W=int32(*(*uint16)(unsafe.Add(c,uint32(i)+4)))
*(*int32)(unsafe.Add(c,uint32(b)+4))=W
X=int32(*(*uint16)(unsafe.Add(c,uint32(i)+6)))
*(*int32)(unsafe.Add(c,uint32(b)+8))=X
if u!=0{f=d
g=b+12
goto b
}
Y=int32(*(*uint16)(unsafe.Add(c,uint32(i)+8)))
*(*int32)(unsafe.Add(c,uint32(b)+12))=Y
if t!=0{f=d
g=b+16
goto b
}
Z=int32(*(*uint16)(unsafe.Add(c,uint32(i)+10)))
*(*int32)(unsafe.Add(c,uint32(b)+16))=Z
f=d
g=b+20
goto b
K:i=23001404
s=F
t=G
u=H
goto g
j:i=B
s=3
t=0
u=1
goto g
u:B=23001416
goto j
v:B=23001428
goto j
k:i=A
s=4
t=1
u=0
goto g
l:A=23001452
goto k
m:A=23001464
goto k
n:A=23001476
goto k
i:P=0
i=x
s=5
t=P
u=P
goto g
o:x=23001488
goto i
p:x=23001500
goto i
q:x=23001512
goto i
r:x=23001524
goto i
s:B=23001440
goto j
B: *(*int32)(unsafe.Add(c,uint32(b)))=h+65216
e=j
goto a
d:U= *(*int32)(unsafe.Add(c,uint32(n<<2)+uint32(_consts[20])))
L=1
N=int32(*(*uint16)(unsafe.Add(c,uint32(U+l<<(uint(L)%32)+a<<(uint(L)%32)))))
if N==0{O=d
goto G
}
if w-b<5{goto L
}
*(*int32)(unsafe.Add(c,uint32(b)))=N
if uint32(a-1086)<=3{goto M
}
switch a-945{case 0,6:goto N
default:}
if base.B2i32(a!=1220)&base.B2i32(a&16382!=1208)==0{goto O
}
switch a-7897{case 0,1,15,26,28,29,30,31,32,33,34,44,45,63:goto P
default:}
if uint32(a)<8178{e=d
goto a
}
P: *(*int32)(unsafe.Add(c,uint32(b)+4))=63614
f=d
g=b+8
goto b
C:if j==v{goto Q
}
d=k+2
Q=int32(*(*uint8)(unsafe.Add(c,uint32(k)+1)))
D=1
R=int32(*(*uint16)(unsafe.Add(c,uint32(Q<<(uint(D)%32))+uint32(_consts[21]))))
S=int32(*(*uint16)(unsafe.Add(c,uint32(h<<(uint(D)%32))+uint32(_consts[22]))))
a=R+S
if uint32(a)<=137{goto R
}
if 179<uint32(a-752){goto w
}
if uint32(a)<772{goto S
}
if uint32(a)<782{goto c
}
if uint32(a)<802{goto T
}
if uint32(a)<812{goto c
}
if uint32(a)<821{goto U
}
if uint32(a)<833{goto w
}
if uint32(a)<842{goto V
}
if uint32(a)<846{goto c
}
if uint32(a)<858{goto W
}
if uint32(a)<866{goto X
}
if uint32(a)<878{goto Y
}
if uint32(a)<906{goto Z
}
p=23001380
q= -906
h:T=int32(*(*uint16)(unsafe.Add(c,uint32(p)+4)))
*(*int32)(unsafe.Add(c,uint32(b)))=T+(a+q)
e=d
goto a
Q: *(*int32)(unsafe.Add(c,uint32(b)))= -1
r=b+4
o=v
goto f
x: *(*int32)(unsafe.Add(c,uint32(b)))=K
e=d
goto a
c:I=int32(*(*uint16)(unsafe.Add(c,uint32(a<<1)+uint32(_consts[23]))))
if I!=0{goto aa
}
J= -1
ab:K=J
goto x
R:switch a-28{case 0:goto ac
case 1,2,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51:goto c
case 3:goto ad
case 4:goto ae
case 5:goto af
case 32:goto ag
case 52:goto ah
case 53:goto ai
default:}
if a!=137{goto c
}
*(*int32)(unsafe.Add(c,uint32(b)))=172
e=d
goto a
ai: *(*int32)(unsafe.Add(c,uint32(b)))=163
e=d
goto a
ah: *(*int32)(unsafe.Add(c,uint32(b)))=162
e=d
goto a
ag: *(*int32)(unsafe.Add(c,uint32(b)))=8722
e=d
goto a
af: *(*int32)(unsafe.Add(c,uint32(b)))=8214
e=d
goto a
ae: *(*int32)(unsafe.Add(c,uint32(b)))=12316
e=d
goto a
ad: *(*int32)(unsafe.Add(c,uint32(b)))=65340
e=d
goto a
ac: *(*int32)(unsafe.Add(c,uint32(b)))=8212
e=d
goto a
e:if 7417<uint32(a-940){goto t
}
if uint32(a)<=969{goto aj
}
if uint32(a)<1030{goto c
}
if uint32(a)<1057{goto ak
}
if uint32(a)<1074{goto c
}
if uint32(a)<1090{goto al
}
if uint32(a)<1128{goto c
}
if uint32(a)<1153{goto am
}
if uint32(a)<1208{goto c
}
if uint32(a)<1257{goto an
}
if uint32(a)<1292{goto c
}
if uint32(a)<1362{goto ao
}
if uint32(a)<7897{goto t
}
if uint32(a)<7961{goto ap
}
if uint32(a)<=8177{goto t
}
l= -8178
n=7
goto d
aq:if a==969{goto K
}
goto e
Z:if a<=1032{goto ar
}
switch a-1314{case 0:goto q
case 1:goto r
default:}
if a==1033{goto l
}
if a==1081{goto s
}
goto e
X:if a<=1032{goto as
}
switch a-1314{case 0:goto q
case 1:goto r
default:}
if a==1033{goto l
}
if a!=1081{goto e
}
goto s
w:E=a-832
if 483<uint32(E){goto e
}
if a<=1032{goto at
}
switch a-1314{case 0:goto q
case 1:goto r
default:}
if a==1033{goto l
}
if a==1081{goto s
}
goto e
S:p=23001344
q= -752
goto h
T:p=23001350
q= -782
goto h
U:p=23001356
q= -812
goto h
V:p=23001362
q= -833
goto h
W:p=23001368
q= -846
goto h
Y:p=23001374
q= -866
goto h
at:F=3
G=0
H=1
switch E{case 0:i=23001392
s=F
t=G
u=H
goto g
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45:goto e
case 26:goto o
case 27:goto m
case 28:goto u
case 46:goto p
case 47:goto n
case 48:goto v
default:goto aq
}
as:switch a-858{case 0:goto o
case 1:goto m
case 2:goto u
default:goto e
case 20:goto p
case 21:goto n
case 22:i=23001428
s=3
t=0
u=1
goto g
}
ar:switch a-858{case 0:goto o
case 1:goto m
default:goto e
case 20:goto p
case 21:goto n
case 22:goto v
}
t:if 7807<uint32(a){K= -1
goto x
}
goto c
aj:l= -940
n=0
goto d
ak:l= -1030
n=1
goto d
al:l= -1074
n=2
goto d
am:l= -1128
n=3
goto d
an:l= -1208
n=4
goto d
ao:l= -1292
n=5
goto d
ap:l= -7897
n=6
goto d
aa:J=I
goto ab
F:if w-b<5{goto au
}
*(*int64)(unsafe.Add(c,uint32(b)))=273224344543270
f=j
g=b+8
goto b
E: *(*int32)(unsafe.Add(c,uint32(b)))=8482
e=j
goto a
D: *(*int32)(unsafe.Add(c,uint32(b)))=169
e=j
goto a
au:r=b
o=k
goto f
L:r=b
o=k
goto f
M: *(*int32)(unsafe.Add(c,uint32(b)+4))=63610
f=d
g=b+8
goto b
N: *(*int32)(unsafe.Add(c,uint32(b)+4))=63615
f=d
g=b+8
goto b
O: *(*int32)(unsafe.Add(c,uint32(b)+4))=8413
f=d
g=b+8
goto b
J:r=b
o=k
goto f
}
func Fn5869(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var k,ay,b,c,az,s,aA,aB,aC,aD,aE,E,F,t,u,G int32
var aF,H,aG,I,v,J,w,aH,aI,aJ,K,aK,d,aL,aM,aN int32
var aO,aP,L,aQ,h,aR,x,aS,N,aT,aU,aV,aW,aX,O,aY int32
var aZ,a0,a1,a2,P,Q,a3,R,a4,a5,l,S,T,U,V,y int32
var a6,z,a7,W,a8,n,a9,X,ba,i,bb,bc,bd,Y,Z,aa int32
var be,A,ab,bf,o,ac,ad,bg,ae,bh,bi,af,bj,bk,bl,bm int32
var bn,bo,B,ag,bp,bq,C,e,br,bs,bt,ah,bu,ai,bv,bw int32
var bx,by,p,bz,bA,bB,bC,bD,aj,ak,al,bE,bF,bG,am,f int32
var bH,bI,an,bJ,bK,q,bL,bM,bN,bO,bP,r,bQ,bR,bS,ao int32
var bT,bU,bV,ap,bW,bX,bY,bZ,b0,b1,b2,b3,aq,ar,b4,b5 int32
var b6,b7,b8,b9,ca,cb,cc,cd,ce,cf,cg,as,ch,D,j,ci int32
var cj,ck,cl,cm,at,au,cn,co,av,cp,cq,cr,cs,ct,cu,cv int32
var cw,cx,cy,cz,cA,g int32
var aw,cB,cC,cD,cE,ax,cF,cG int64
_=aR
k=0
ay=m.G0
b=ay-176
m.G0=b
c=Fn5868(m,l0,l5,l1,l2,l3)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if c==0{g=k
goto b
}
s= *_i32(a,uint32(c))
if s==0{goto j
}
aA= *_i32(a,uint32(c)+12)
if aA==0{goto j
}
aB= *_i32(a,uint32(c)+20)
if aB!=0{goto r
}
j:Fn9400(m,c)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
*_i32(a,uint32(b))=l1
Fn11194(m,l0,l5,l3,61,9590796,b)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
g=k
b:m.G0=b+176
return g
a:return 0
r:aE= *_i32(a,uint32(s)+16)
if aE==4{goto s
}
t:Fn9400(m,c)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
*_i32(a,uint32(b)+160)=l1
Fn11194(m,l0,l5,l3,44,9590617,b+160)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
g=k
goto b
u:Fn5844(m)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
K= *_i32(a,uint32(c)+20)
aK= *_i32(a,uint32(K)+16)
d=Fn11472(m,K+21,aK-1)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM=int32(*_u8(a,uint32(l2)))
switch aM-114{case 0:goto v
default:case 5:goto k
}
w:B= *_i32(a,uint32(c)+12)
ag=l3&128
if ag==0{goto l
}
bp=int32(*_u8(a,uint32(d)))
if bp!=0{goto l
}
bq= *_i32(a,uint32(B)+16)
C=0
e=Fn5892(m,B+20,bq,C,C,C)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if e==0{goto x
}
ah=int32(*_u16(a,uint32(e)+268))
if ah&96!=0{goto y
}
if ah&256!=0{goto z
}
aj=e+220
A:ak= *_i32(a,uint32(aj))
if ak!=0{am=ak
goto m
}
al=Fn5887(m,e)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
if al!=0{am=al
goto m
}
bF= *_i32(a,uint32(c)+12)
*_i32(a,uint32(b)+96)=bF
Fn11194(m,l0,l5,l3,21,9596191,b+96)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
h:Fn11415(m,d)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
Fn9400(m,c)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
g=0
goto b
s:E=s+20
F=8683553
if E==F{goto B
}
t=E
u=F
G=4
C:aF=int32(*_u8(a,uint32(t)))
H=int32(*_u8(a,uint32(aF)+uint32(_consts[24])))
aG=int32(*_u8(a,uint32(u)))
I=int32(*_u8(a,uint32(aG)+uint32(_consts[24])))
if H==I{goto D
}
w=H-I
n:if w==0{goto u
}
goto t
B:w=0
goto n
E:w=0
goto n
D:v=1
J=G-v
if J!=0{t=t+v
u=u+v
G=J
goto C
}
goto E
k:aO= *_i32(a,uint32(c)+12)
aP=Fn37997(m,d)
a=m.M
L=0
aQ=m.G0
h=aQ-16
m.G0=h
*_i64(a,uint32(h)+8)=0
aw=1000000000
aR=Fn37745(m,L,aw,h+8)
a=m.M
cB= *_i64(a,uint32(h)+8)
cC=base.I64_div_u_s(cB,aw)
m.G0=h+16
x=Fn5901(m,aO,d,aP,l2,L,b+168,base.I32_wrap_i64(cC))
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
*_i32(a,uint32(b)+172)=x
if x==0{goto F
}
O=Fn11205(m,23309352,x,0,l2)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
Fn9400(m,c)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
Fn11415(m,d)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if l5==0{goto d
}
a1=int32(*_u8(a,uint32(l5)+16))
if a1==0{goto d
}
a2= *_i32(a,uint32(l5)+8)
P=Fn13251(m,a2,8683553,4)
a=m.M
if P==0{goto d
}
Q= *_i32(a,uint32(P))
a3= *_i32(a,uint32(b)+172)
R= *_i32(a,uint32(a3)+24)
a4= *_i32(a,uint32(R))
if a4!=0{goto c
}
a5= *_i32(a,uint32(R)+8)
if a5!=0{goto c
}
l=Fn13251(m,Q,8544346,8)
a=m.M
if l==0{goto c
}
S=int32(*_u8(a,uint32(l)+8))
if S==12{goto G
}
V=S
y=l
H:if V!=4{goto c
}
cD= *_i64(a,uint32(y))
if cD&-61441!=0{goto c
}
a6= *_i32(a,uint32(b)+172)
z= *_i32(a,uint32(a6)+24)
a7= *_i32(a,uint32(z)+16)
W=a7& -61441
*_i32(a,uint32(z)+16)=W
a8= *_i32(a,uint32(y))
*_i32(a,uint32(z)+16)=W|a8
c:n=Fn13251(m,Q,9142746,8)
a=m.M
if n==0{goto d
}
a9=int32(*_u8(a,uint32(n)+8))
if a9==12{goto I
}
i=n
J:bb= *_i32(a,uint32(b)+172)
bc= *_i32(a,uint32(bb)+24)
Fn5827(m,bc+24)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
Y= *_i32(a,uint32(i)+8)
if Y&65280==0{o=i
goto o
}
if Y&255==10{goto K
}
A=i
L:ab= *_i32(a,uint32(A))
bf= *_i32(a,uint32(ab))
*_i32(a,uint32(ab))=bf+1
o=A
o:cE= *_i64(a,uint32(o))
ac= *_i32(a,uint32(b)+172)
ad= *_i32(a,uint32(ac)+24)
bg= *_i32(a,uint32(o)+8)
*_i32(a,uint32(ad)+32)=bg
*_i64(a,uint32(ad)+24)=cE
ae= *_i32(a,uint32(ac))
bh=int32(*_u16(a,uint32(ae)+268))
bi=bh|2
*_u16(a,uint32(ae)+268)=uint16(bi)
d:if l4==0{g=O
goto b
}
af= *_i32(a,uint32(b)+172)
bj= *_i32(a,uint32(af)+24)
bk= *_i32(a,uint32(bj)+48)
bl= *_i32(a,uint32(af))
bm= *_i32(a,uint32(bl))
*_i32(a,uint32(b)+144)=bm
*_i32(a,uint32(b)+148)=bk
bn=Fn13852(m,4096,9199108,b+144)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
*_i32(a,uint32(l4))=bn
g=O
goto b
v:aN=int32(*_u8(a,uint32(l2)+1))
if aN!=43{goto w
}
goto k
F:N= *_i32(a,uint32(b)+168)
if N!=0{goto M
}
aW= *_i32(a,uint32(c)+12)
*_i32(a,uint32(b)+116)=aW
*_i32(a,uint32(b)+112)=d
Fn11194(m,l0,l5,l3,22,9596008,b+112)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
goto h
M: *_i32(a,uint32(b)+128)=N
Fn11194(m,l0,l5,l3,22,8635152,b+128)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aU= *_i32(a,uint32(b)+168)
Fn11415(m,aU)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
goto h
G:T= *_i32(a,uint32(l))
U=int32(*_u8(a,uint32(T)+8))
if U==0{goto c
}
V=U
y=T
goto H
I:X= *_i32(a,uint32(n))
ba=int32(*_u8(a,uint32(X)+8))
if ba==0{goto d
}
i=X
goto J
K:Z= *_i32(a,uint32(i))
aa=Z+8
be=int32(*_u8(a,uint32(Z)+17))
if be==0{o=aa
goto o
}
A=aa
goto L
p:cw= *_i32(a,uint32(b)+172)
cx=Fn11205(m,23309352,cw,0,l2)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
g=cx
goto b
e:Fn11415(m,d)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
goto p
N:Fn9400(m,c)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
aq= *_i32(a,uint32(b)+172)
ar= *_i32(a,uint32(aq)+24)
b4=int32(*_u16(a,uint32(ar)+122))
if b4&1!=0{goto q
}
b5= *_i32(a,uint32(ar)+12)
b6=Fn5853(m,aq,b5,b+168,2)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
if b6==0{goto q
}
b8= *_i32(a,uint32(b)+168)
*_i32(a,uint32(b)+32)=b8
Fn11194(m,l0,l5,l3,68,8635152,b+32)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
ca= *_i32(a,uint32(b)+168)
Fn11415(m,ca)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
cc= *_i32(a,uint32(b)+172)
Fn5831(m,cc)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
Fn11415(m,d)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
g=0
goto b
f:ap= *_i32(a,uint32(b)+168)
if ap!=0{goto O
}
bZ= *_i32(a,uint32(c)+12)
*_i32(a,uint32(b)+52)=bZ
*_i32(a,uint32(b)+48)=d
Fn11194(m,l0,l5,l3,16,9595963,b+48)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
P:Fn11415(m,d)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
Fn9400(m,c)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
g=k
goto b
l:bS=Fn37997(m,d)
a=m.M
ao=0
bT=Fn5893(m,b+172,B,d,bS,8685424,ao,b+168,ao)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
if bT== -1{goto f
}
bV= *_i32(a,uint32(b)+172)
if bV!=0{goto N
}
goto f
x:bs= *_i32(a,uint32(c)+12)
*_i32(a,uint32(b)+80)=bs
Fn11194(m,l0,l5,l3,71,8878660,b+80)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
goto h
y:bu= *_i32(a,uint32(c)+12)
ai=0
bv=Fn5893(m,b+172,bu,8693447,14,8685424,ai,b+168,ai)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
if bv== -1{goto f
}
bx= *_i32(a,uint32(b)+172)
if bx==0{goto f
}
Fn11415(m,d)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
if l4!=0{goto Q
}
R:Fn9400(m,c)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
goto p
Q:p= *_i32(a,uint32(e))
bz=int32(*_u8(a,uint32(p)+4))
if bz&64==0{goto S
}
T: *_i32(a,uint32(l4))=p
goto R
S:bA= *_i32(a,uint32(p))
*_i32(a,uint32(p))=bA+1
goto T
m:f=Fn11470(m,1,128)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
ax=0
*_i64(a,uint32(f)+56)=ax
*_i64(a,uint32(f)+64)=ax
*_i32(a,uint32(f)+104)=e
bI= *(*int32)(unsafe.Add(a,_consts[25]))
*_i32(a,uint32(f)+48)=bI
an= *_i32(a,uint32(e)+32)
bJ=int32(*_u16(a,uint32(f)+122))
bK=bJ|33
*_u16(a,uint32(f)+122)=uint16(bK)
*_i32(a,uint32(f)+8)=an
*_i32(a,uint32(f))=an
q=Fn11470(m,1,32)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
*_i32(a,uint32(q)+4)=am
*_i32(a,uint32(q)+24)=f
*_i32(a,uint32(q))=e
*_i32(a,uint32(b)+172)=q
bM=int32(*_u8(a,uint32(e)+269))
if bM&1==0{goto U
}
V:bO= *_i32(a,uint32(f)+92)
*_i32(a,uint32(f)+92)=bO+1
Fn9400(m,c)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
if l4==0{goto e
}
r= *_i32(a,uint32(e))
bQ=int32(*_u8(a,uint32(r)+4))
if bQ&64==0{goto W
}
X: *_i32(a,uint32(l4))=r
goto e
z:bC= *(*int32)(unsafe.Add(a,_consts[26]))
bD= *_i32(a,uint32(e)+264)
aj=bC+bD*12
goto A
U:bN= *_i32(a,uint32(e)+216)
*_i32(a,uint32(e)+216)=bN+1
goto V
W:bR= *_i32(a,uint32(r))
*_i32(a,uint32(r))=bR+1
goto X
O: *_i32(a,uint32(b)+64)=ap
Fn11194(m,l0,l5,l3,16,8635152,b- -64)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
bX= *_i32(a,uint32(b)+168)
Fn11415(m,bX)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
goto P
q:if ag==0{goto g
}
cf=int32(*(*uint8)(unsafe.Add(a,_consts[27])))
if cf&1!=0{goto g
}
cg=1
*(*uint8)(unsafe.Add(a,_consts[27]))=uint8(cg)
as= *_i32(a,uint32(b)+172)
ch= *_i32(a,uint32(as)+24)
D= *_i32(a,uint32(ch)+48)
j=D+20
ci= *_i32(a,uint32(as))
cj=int32(*_u8(a,uint32(ci)+268))
if cj&96==0{goto i
}
ck= *_i32(a,uint32(D)+16)
if ck!=14{goto i
}
cF= *_i64(a,uint32(j))
cG= *_i64(a,uint32(D+26))
if cF^8391102699028377646|(cG^8099847274348508275)!=0{goto i
}
cl=0
*(*uint8)(unsafe.Add(a,_consts[27]))=uint8(cl)
g:if l4==0{goto e
}
av= *_i32(a,uint32(b)+172)
cp= *_i32(a,uint32(av)+24)
cq= *_i32(a,uint32(cp)+48)
cr= *_i32(a,uint32(av))
cs= *_i32(a,uint32(cr))
*_i32(a,uint32(b)+16)=cs
*_i32(a,uint32(b)+20)=cq
ct=Fn13852(m,4096,9199108,b+16)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
*_i32(a,uint32(l4))=ct
goto e
i:cm=Fn37997(m,j)
a=m.M
at=Fn37984(m,j,47,cm+1)
a=m.M
if at==0{*(*int64)(unsafe.Add(a,_consts[28]))=0
goto g
}
au=at-j
*(*int32)(unsafe.Add(a,_consts[29]))=au
cn=Fn11472(m,j,au)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[28]))=cn
goto g
}
func Fn6011(m*base.Module,l0 int32,l1 int32){a:=m.M
var b2,d,aC,b3,F,b4,b5,ad,b6,aD,b7,ae,b8,aE,b9,G int32
var e,ca,af,H,cb,aF,cc,ag,ah,aG,aH,aI,I,aJ,J,aK int32
var cd,ai,ce,aL,cf,cg,aj,ch,aM,ci,cj,ck,K,cl,cm,L int32
var aN,cn,co,cp,N,aO,cq,cr,aP,cs,O,aQ,ct,cu,cv,P int32
var aR,cw,cx,aS,aT,cy int32
var cz,ak,b,cA,al,c,aU,aV,i,aW,aX,Q,j,aY,aZ,R float64
var f,am,a0,S,a1,a2,a3,u,a4,a5,k,a6,a7,T,l,a8 float64
var a9,U,g,an,ba,V,bb,bc,v,bd,be,n,bf,bg,W,o float64
var bh,bi,X,h,ao,bj,Y,bk,bl,bm,w,bn,bo,p,bp,bq float64
var Z,q,br,bs,aa,r,ap,bt,ab,bu,bv,bw,bx,by,s float64
var cB,x,aq,bz,bA,bB,y,ar,bC,bD,bE,as,cC,at,au,cD int64
var z,av,bF,bG,bH,A,aw,bI,bJ,bK,cE,ax,t,cF,B,ay int64
var bL,bM,bN,C,az,bO,bP,bQ,bR,cG,bS,ac,bT,cH,D,aA int64
var bU,bV,bW,E,aB,bX,bY,bZ,b0,cI,cJ,b1 int64
b2=m.G0
d=b2-32
m.G0=d
aC= *_i32(a,uint32(l0)+28)
if aC&-2!=2{goto s
}
b5= *_i32(a,uint32(l0)+16)
ad=l0+48
b6=int32(*_u8(a,uint32(l0)+56))
if b6==5{goto t
}
aD=1
ak=Fn11529(m,ad,aD)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
if base.F64_ne(ak,ak)!=0{aS=ad
aT=aD
goto p
}
b=ak
u:ae=l0- -64
b8=int32(*_u8(a,uint32(l0)+72))
if b8==5{goto v
}
aE=2
al=Fn11529(m,ae,aE)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
if base.F64_ne(al,al)!=0{aS=ae
aT=aE
goto p
}
c=al
w:if aC==2{goto x
}
G=l0+80
e= *(*int32)(unsafe.Add(a,_consts[30]))
ca=int32(*_u8(a,uint32(l0)+88))
if ca!=8{aj=e
goto q
}
af= *_i32(a,uint32(G))
if e==0{ai=af
goto r
}
H= *_i32(a,uint32(af)+16)
if H==e{ai=af
goto r
}
cb=int32(*_u8(a,uint32(e)+16))
if cb&1!=0{goto y
}
aI=H
z:I= *_i32(a,uint32(aI)+8)
aJ=base.B2i32(I==e)
if I==e{J=aJ
goto f
}
if I!=0{aI=I
goto z
}
J=aJ
f:aK=J
A:if aK==0{goto B
}
cd= *_i32(a,uint32(G))
ai=cd
r:ce= *_i32(a,uint32(ai-8))
aL=ce
C:if uint64(base.I64_reinterpret_f64(b)<<1)<18437736874454810624{goto D
}
Fn11511(m,1,8890024,0)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
b:m.G0=d+32
return
s:Fn11502(m,2,3)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
F=0
Fn11503(m,1,F,F,F,F)
a=m.M
b4=m.ExcPending
if b4==0{goto b
}
a:return
p:Fn11503(m,9,aT,0,20,aS)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
goto b
t:cz= *_f64(a,uint32(ad))
b=cz
goto u
v:cA= *_f64(a,uint32(ae))
c=cA
goto w
D:if 18437736874454810624<=uint64(base.I64_reinterpret_f64(c)<<1){goto E
}
K=b5-16
switch aL-1{case 0:goto F
case 1:goto G
case 2:goto H
case 3:goto I
default:goto b
}
q:if aj==0{goto J
}
aM=3
ci= *_i32(a,uint32(aj)+4)
Fn11503(m,aM,aM,ci+20,0,G)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
goto b
B:cg= *(*int32)(unsafe.Add(a,_consts[30]))
aj=cg
goto q
x:aL=1
goto C
y:aF= *_i32(a,uint32(H)+312)
if aF==0{goto K
}
cc= *_i32(a,uint32(H)+328)
ag=cc
ah=aF-1
L:aG= *_i32(a,uint32(ag))
aH=base.B2i32(aG==e)
if aG==e{J=aH
goto f
}
if ah!=0{ag=ag+4
ah=ah-1
goto L
}
J=aH
goto f
K:aK=0
goto A
J:Fn11503(m,9,3,0,18,G)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
goto b
E:Fn11511(m,2,8890024,0)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
goto b
I:if base.F64_ge(b,c)!=0{goto M
}
cH= *_i64(a,uint32(K))
*_i64(a,uint32(d)+24)=cH
cv=m.G0
P=cv-16
m.G0=P
bn=base.F64_abs(b)
bo=base.F64_abs(c)
if base.F64_gt(bn,bo)!=0{goto N
}
q=float64(-1.7976931348623157e+308)
if base.F64_eq(c,c)&base.F64_eq(q,q)==0{goto O
}
E=base.I64_reinterpret_f64(c)
aB=base.I64_reinterpret_f64(q)
if E!=aB{goto P
}
bs=q
Q:aa=bs
g:r=base.F64_sub(c,aa)
R:ap=base.F64_div(c,r)
bt=base.F64_div(b,r)
ab=base.F64_sub(ap,bt)
aR=base.F64_le(bn,bo)
if aR!=0{goto S
}
bu=base.F64_sub(ap,base.F64_add(bt,ab))
T:bv=math.Float64frombits(uint64(0x7ff8000000000000))
if base.F64_ge(b,c)!=0{s=bv
goto h
}
bw=base.F64_ceil(ab)
b0=base.I64_extend_i32_u(base.F64_eq(ab,bw)&base.F64_gt(bu,float64(0)))+base.I64_trunc_sat_f64_u(bw)
if uint64(b0)<2{s=bv
goto h
}
cI= *_i64(a,uint32(d+24))
*_i64(a,uint32(P)+8)=cI
cJ=Fn5982(m,P+8,b0-2)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
b1=cJ+1
bx=base.F64_mul(r,base.F64_convert_i64_u(b1&3))
by=base.F64_mul(r,base.F64_convert_i64_u(int64(uint64(b1)>>2)))
if aR!=0{goto U
}
s=base.F64_add(bx,base.F64_mul(base.F64_add(base.F64_mul(b,float64(0.25)),by),float64(4)))
h:m.G0=P+16
*_i32(a,uint32(l1)+8)=5
*_f64(a,uint32(l1))=s
if base.F64_eq(s,s)!=0{goto b
}
Fn13880(m,9512745,0)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
goto b
H:if base.F64_ge(b,c)!=0{goto V
}
cF= *_i64(a,uint32(K))
*_i64(a,uint32(d)+16)=cF
aP=16
cs=m.G0
O=cs-aP
m.G0=O
bd=base.F64_abs(b)
be=base.F64_abs(c)
if base.F64_gt(bd,be)!=0{goto W
}
o=float64(-1.7976931348623157e+308)
if base.F64_eq(c,c)&base.F64_eq(o,o)==0{goto X
}
C=base.I64_reinterpret_f64(c)
az=base.I64_reinterpret_f64(o)
if C!=az{goto Y
}
bi=o
Z:X=bi
i:h=base.F64_sub(c,X)
aa:ao=base.F64_div(c,h)
bj=base.F64_div(b,h)
Y=base.F64_sub(ao,bj)
aQ=base.F64_le(bd,be)
if aQ!=0{goto ab
}
bk=base.F64_sub(ao,base.F64_add(bj,Y))
ac:bl=math.Float64frombits(uint64(0x7ff8000000000000))
if base.F64_ge(b,c)!=0{w=bl
goto c
}
bm=base.F64_ceil(Y)
bR=base.I64_extend_i32_u(base.F64_eq(Y,bm)&base.F64_gt(bk,float64(0)))+base.I64_trunc_sat_f64_u(bm)
if bR==0{w=bl
goto c
}
cG= *_i64(a,uint32(d+aP))
*_i64(a,uint32(O)+8)=cG
bS=bR-1
ac=Fn5982(m,O+8,bS)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
if aQ!=0{goto ad
}
if ac==bS{w=c
goto c
}
bT=ac+1
w=base.F64_add(base.F64_mul(h,base.F64_convert_i64_u(bT&3)),base.F64_mul(base.F64_add(base.F64_mul(b,float64(0.25)),base.F64_mul(h,base.F64_convert_i64_u(int64(uint64(bT)>>2)))),float64(4)))
c:m.G0=O+16
*_i32(a,uint32(l1)+8)=5
*_f64(a,uint32(l1))=w
goto b
G:if base.F64_gt(b,c)!=0{goto ae
}
cD= *_i64(a,uint32(K))
*_i64(a,uint32(d)+8)=cD
cp=m.G0
N=cp-16
m.G0=N
a4=base.F64_abs(b)
a5=base.F64_abs(c)
if base.F64_gt(a4,a5)!=0{goto af
}
l=float64(-1.7976931348623157e+308)
if base.F64_eq(c,c)&base.F64_eq(l,l)==0{goto ag
}
A=base.I64_reinterpret_f64(c)
aw=base.I64_reinterpret_f64(l)
if A!=aw{goto ah
}
a9=l
ai:U=a9
j:g=base.F64_sub(c,U)
aj:an=base.F64_div(c,g)
ba=base.F64_div(b,g)
V=base.F64_sub(an,ba)
aO=base.F64_le(a4,a5)
if aO!=0{goto ak
}
bb=base.F64_sub(an,base.F64_add(ba,V))
al:if base.F64_gt(b,c)!=0{v=math.Float64frombits(uint64(0x7ff8000000000000))
goto d
}
cE= *_i64(a,uint32(d+8))
*_i64(a,uint32(N)+8)=cE
bc=base.F64_ceil(V)
ax=base.I64_extend_i32_u(base.F64_eq(V,bc)&base.F64_gt(bb,float64(0)))+base.I64_trunc_sat_f64_u(bc)
t=Fn5982(m,N+8,ax)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
if aO!=0{goto am
}
if t==ax{v=c
goto d
}
v=base.F64_add(base.F64_mul(g,base.F64_convert_i64_u(t&3)),base.F64_mul(base.F64_add(base.F64_mul(b,float64(0.25)),base.F64_mul(g,base.F64_convert_i64_u(int64(uint64(t)>>2)))),float64(4)))
d:m.G0=N+16
*_i32(a,uint32(l1)+8)=5
*_f64(a,uint32(l1))=v
goto b
F:if base.F64_ge(b,c)!=0{goto an
}
cB= *_i64(a,uint32(K))
*_i64(a,uint32(d))=cB
cm=m.G0
L=cm-16
m.G0=L
aU=base.F64_abs(b)
aV=base.F64_abs(c)
if base.F64_gt(aU,aV)!=0{goto ao
}
j=float64(-1.7976931348623157e+308)
if base.F64_eq(c,c)&base.F64_eq(j,j)==0{goto ap
}
y=base.I64_reinterpret_f64(c)
ar=base.I64_reinterpret_f64(j)
if y!=ar{goto aq
}
aZ=j
ar:R=aZ
k:f=base.F64_sub(c,R)
as:am=base.F64_div(c,f)
a0=base.F64_div(b,f)
S=base.F64_sub(am,a0)
aN=base.F64_le(aU,aV)
if aN!=0{goto at
}
a1=base.F64_sub(am,base.F64_add(a0,S))
au:a2=math.Float64frombits(uint64(0x7ff8000000000000))
if base.F64_ge(b,c)!=0{u=a2
goto e
}
a3=base.F64_ceil(S)
as=base.I64_extend_i32_u(base.F64_eq(S,a3)&base.F64_gt(a1,float64(0)))+base.I64_trunc_sat_f64_u(a3)
if as==0{u=a2
goto e
}
cC= *_i64(a,uint32(d))
*_i64(a,uint32(L)+8)=cC
at=Fn5982(m,L+8,as-1)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
if aN!=0{goto av
}
u=base.F64_add(base.F64_mul(f,base.F64_convert_i64_u(at&3)),base.F64_mul(base.F64_add(base.F64_mul(b,float64(0.25)),base.F64_mul(f,base.F64_convert_i64_u(int64(uint64(at)>>2)))),float64(4)))
e:m.G0=L+16
*_i32(a,uint32(l1)+8)=5
*_f64(a,uint32(l1))=u
goto b
an:Fn11511(m,2,9525698,0)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
goto b
ao:i=float64(1.7976931348623157e+308)
if base.F64_eq(b,b)&base.F64_eq(i,i)==0{goto aw
}
x=base.I64_reinterpret_f64(b)
aq=base.I64_reinterpret_f64(i)
if x!=aq{goto ax
}
aX=i
ay:Q=aX
l:f=base.F64_sub(Q,b)
goto as
aw:Q=base.F64_add(b,i)
goto l
ax:bz=9223372036854775807
bA=aq&bz
bB=x&bz
if bB==0{goto az
}
if base.B2i32(0<=x^aq)&base.B2i32(uint64(bB)<=uint64(bA))==0{goto aA
}
aX=base.F64_reinterpret_i64(x+1)
goto ay
az:if bA==0{goto aB
}
aW=base.F64_copysign(float64(5e-324),i)
aC:Q=aW
goto l
aB:aW=i
goto aC
aA:Q=base.F64_reinterpret_i64(x-1)
goto l
ap:R=base.F64_add(c,j)
goto k
aq:bC=9223372036854775807
bD=ar&bC
bE=y&bC
if bE==0{goto aD
}
if base.B2i32(0<=y^ar)&base.B2i32(uint64(bE)<=uint64(bD))==0{goto aE
}
aZ=base.F64_reinterpret_i64(y+1)
goto ar
aD:if bD==0{goto aF
}
aY=base.F64_copysign(float64(5e-324),j)
aG:R=aY
goto k
aF:aY=j
goto aG
aE:R=base.F64_reinterpret_i64(y-1)
goto k
at:a1=base.F64_sub(base.F64_div(base.F64_neg(b),f),base.F64_sub(S,am))
goto au
av:au=at+1
if au==as{u=b
goto e
}
u=base.F64_sub(base.F64_mul(base.F64_sub(base.F64_mul(c,float64(0.25)),base.F64_mul(f,base.F64_convert_i64_u(int64(uint64(au)>>2)))),float64(4)),base.F64_mul(f,base.F64_convert_i64_u(au&3)))
goto e
ae:Fn11511(m,2,9525646,0)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
goto b
af:k=float64(1.7976931348623157e+308)
if base.F64_eq(b,b)&base.F64_eq(k,k)==0{goto aH
}
z=base.I64_reinterpret_f64(b)
av=base.I64_reinterpret_f64(k)
if z!=av{goto aI
}
a7=k
aJ:T=a7
m:g=base.F64_sub(T,b)
goto aj
aH:T=base.F64_add(b,k)
goto m
aI:bF=9223372036854775807
bG=av&bF
bH=z&bF
if bH==0{goto aK
}
if base.B2i32(0<=z^av)&base.B2i32(uint64(bH)<=uint64(bG))==0{goto aL
}
a7=base.F64_reinterpret_i64(z+1)
goto aJ
aK:if bG==0{goto aM
}
a6=base.F64_copysign(float64(5e-324),k)
aN:T=a6
goto m
aM:a6=k
goto aN
aL:T=base.F64_reinterpret_i64(z-1)
goto m
ag:U=base.F64_add(c,l)
goto j
ah:bI=9223372036854775807
bJ=aw&bI
bK=A&bI
if bK==0{goto aO
}
if base.B2i32(0<=A^aw)&base.B2i32(uint64(bK)<=uint64(bJ))==0{goto aP
}
a9=base.F64_reinterpret_i64(A+1)
goto ai
aO:if bJ==0{goto aQ
}
a8=base.F64_copysign(float64(5e-324),l)
aR:U=a8
goto j
aQ:a8=l
goto aR
aP:U=base.F64_reinterpret_i64(A-1)
goto j
ak:bb=base.F64_sub(base.F64_div(base.F64_neg(b),g),base.F64_sub(V,an))
goto al
am:if t==ax{v=b
goto d
}
v=base.F64_sub(base.F64_mul(base.F64_sub(base.F64_mul(c,float64(0.25)),base.F64_mul(g,base.F64_convert_i64_u(int64(uint64(t)>>2)))),float64(4)),base.F64_mul(g,base.F64_convert_i64_u(t&3)))
goto d
V:Fn11511(m,2,9525698,0)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
goto b
W:n=float64(1.7976931348623157e+308)
if base.F64_eq(b,b)&base.F64_eq(n,n)==0{goto aS
}
B=base.I64_reinterpret_f64(b)
ay=base.I64_reinterpret_f64(n)
if B!=ay{goto aT
}
bg=n
aU:W=bg
n:h=base.F64_sub(W,b)
goto aa
aS:W=base.F64_add(b,n)
goto n
aT:bL=9223372036854775807
bM=ay&bL
bN=B&bL
if bN==0{goto aV
}
if base.B2i32(0<=B^ay)&base.B2i32(uint64(bN)<=uint64(bM))==0{goto aW
}
bg=base.F64_reinterpret_i64(B+1)
goto aU
aV:if bM==0{goto aX
}
bf=base.F64_copysign(float64(5e-324),n)
aY:W=bf
goto n
aX:bf=n
goto aY
aW:W=base.F64_reinterpret_i64(B-1)
goto n
X:X=base.F64_add(c,o)
goto i
Y:bO=9223372036854775807
bP=az&bO
bQ=C&bO
if bQ==0{goto aZ
}
if base.B2i32(0<=C^az)&base.B2i32(uint64(bQ)<=uint64(bP))==0{goto a0
}
bi=base.F64_reinterpret_i64(C+1)
goto Z
aZ:if bP==0{goto a1
}
bh=base.F64_copysign(float64(5e-324),o)
a2:X=bh
goto i
a1:bh=o
goto a2
a0:X=base.F64_reinterpret_i64(C-1)
goto i
ab:bk=base.F64_sub(base.F64_div(base.F64_neg(b),h),base.F64_sub(Y,ao))
goto ac
ad:w=base.F64_sub(base.F64_mul(base.F64_sub(base.F64_mul(c,float64(0.25)),base.F64_mul(h,base.F64_convert_i64_u(int64(uint64(ac)>>2)))),float64(4)),base.F64_mul(h,base.F64_convert_i64_u(ac&3)))
goto c
M:Fn11511(m,2,9525698,0)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
goto b
N:p=float64(1.7976931348623157e+308)
if base.F64_eq(b,b)&base.F64_eq(p,p)==0{goto a3
}
D=base.I64_reinterpret_f64(b)
aA=base.I64_reinterpret_f64(p)
if D!=aA{goto a4
}
bq=p
a5:Z=bq
o:r=base.F64_sub(Z,b)
goto R
a3:Z=base.F64_add(b,p)
goto o
a4:bU=9223372036854775807
bV=aA&bU
bW=D&bU
if bW==0{goto a6
}
if base.B2i32(0<=D^aA)&base.B2i32(uint64(bW)<=uint64(bV))==0{goto a7
}
bq=base.F64_reinterpret_i64(D+1)
goto a5
a6:if bV==0{goto a8
}
bp=base.F64_copysign(float64(5e-324),p)
a9:Z=bp
goto o
a8:bp=p
goto a9
a7:Z=base.F64_reinterpret_i64(D-1)
goto o
O:aa=base.F64_add(c,q)
goto g
P:bX=9223372036854775807
bY=aB&bX
bZ=E&bX
if bZ==0{goto ba
}
if base.B2i32(0<=E^aB)&base.B2i32(uint64(bZ)<=uint64(bY))==0{goto bb
}
bs=base.F64_reinterpret_i64(E+1)
goto Q
ba:if bY==0{goto bc
}
br=base.F64_copysign(float64(5e-324),q)
bd:aa=br
goto g
bc:br=q
goto bd
bb:aa=base.F64_reinterpret_i64(E-1)
goto g
S:bu=base.F64_sub(base.F64_div(base.F64_neg(b),r),base.F64_sub(ab,ap))
goto T
U:s=base.F64_sub(base.F64_mul(base.F64_sub(base.F64_mul(c,float64(0.25)),by),float64(4)),bx)
goto h
}
func Fn6465(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var u,b,q,a2,cR,K,cS,cT,a3,a4,cU,L,A,a5,a6,a7 int32
var N,O,P,Q,cV,I,a8,cW,a9,o,p,ba,n,cX,cY,r int32
var bb,bc,bd,R,be,S,T,bf,cZ,bg,c0,bh,U,bi,V,c1 int32
var c2,c3,W,bj,bk,X,Y,bl,c4,bm,c5,bn,Z,bo,aa,c6 int32
var ab,ac,bp,ad,ae,bq,c7,br,c8,bs,af,bt,ag,c9,da,G int32
var db,dc,dd,de,df,dg,ah,ai,bu,aj,ak,bv,dh,bw,di,bx int32
var al,by,am,dj,bz,bA,bB,an,ao,bC,dk,bD,dl,bE,ap,bF int32
var aq,dm,dn,do,dp,ar,bG,bH,bI,as,at,bJ,dq,bK,dr,bL int32
var au,bM,av,bN,ds,aw,ax,bO,bP,ay,az,bQ,dt,bR,du,bS int32
var aA,bT,aB,bU,dv,aC,aD,bV,bW,aE,aF,bX,dw,bY,dx,bZ int32
var aG,b0,aH,b1,dy,aI,aJ,b2,b3,aK,aL,b4,dz,b5,dA,b6 int32
var aM,b7,aN,b8,dB,aO,aP,b9,ca,aQ,aR,cb,dC,cc,dD,cd int32
var aS,ce,aT,cf,dE,cg,ch,ci,cj,aU,aV,ck,dF,cl,dG,cm int32
var aW,cn,aX,c,d,co,dH,cp,dI,B,cq,dJ,aY,cr,dK,dL int32
var aZ,cs,ct,cu,cv,s,v,cw,cx,cy,cz,cA,cB,cC,cD,cE int32
var dM,dN,dO,dP,dQ,dR,dS,dT,dU,dV,dW,dX,dY,dZ,d0,a0 int32
var cF,d1,d2,H,cG,cH,d3,d4,cI,d5,d6,d7,d8,d9,ea,eb int32
var ec,ed,ee,ef,cJ,eg,cK,eh,ei,ej,a1 int32
var t,J,cL,i,j,k,l,cM,cN,cO,cP,e,f,g,h,C int64
var D,E,F,w,x,y,z,ek int64
var el,em,cQ float64
u=0
t=0
b=m.G0
q=b+ -64
m.G0=q
*_i32(a,uint32(q)+56)=u
*_i64(a,uint32(q)+48)=t
a2= *_i32(a,uint32(l0)+28)
if a2&-2!=2{goto z
}
K=l0+48
cS=int32(*_u8(a,uint32(l0)+56))
if cS==6{goto A
}
a3=1
a4=Fn11520(m,K,a3)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
if a4!=0{L=a4
goto g
}
N=K
O=a3
P=4
Q=9
h:Fn11503(m,Q,O,0,P,N)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
a1= -1
i:m.G0=q- -64
return a1
c:cw=base.I32_wrap_i64(w)
if 0<x{goto B
}
cx=0
C:cy=base.I32_wrap_i64(int64(uint64(w)>>8))
cz=255
cA=base.I32_wrap_i64(int64(uint64(w)>>16))
if s!=0{goto D
}
cB=0
E:if 0<y{goto F
}
cC=0
G:if 0<z{goto H
}
cD=1
I:cE=cw&255+cx+cy&cz+cA&cz+cB+cC+cD
if v&-3!=1{goto J
}
Fn6483(m,b+-16,cE+2,9254080,4)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
Fn6526(m,b+-16,L,l1,l4)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
switch v-1{case 0:goto K
case 1:goto j
default:}
Fn6484(m,b+-16,9303118,3)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
Fn6523(m,b+-16,A,l1)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
f:if cA&1!=0{goto L
}
M:if 0<z{goto N
}
O:if 0<y{goto P
}
Q:if s!=0{goto R
}
S:if 0<x{goto T
}
U:if cw&1!=0{goto V
}
W:if cy&1!=0{goto X
}
Y:if s==0{goto d
}
cJ= *_i32(a,uint32(s)+4)
if cJ&64!=0{goto d
}
eg= *_i32(a,uint32(s))
cK=eg-1
*_i32(a,uint32(s))=cK
if cK!=0{goto d
}
if cJ&128!=0{goto Z
}
Fn11415(m,s)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
d:ei= *_i32(a,uint32(q)+48)
*_i32(a,uint32(l2))=ei
ej= *_i32(a,uint32(q)+52)
*_i32(a,uint32(l3))=ej
a1=0
goto i
e:cq=3
dJ=int32(*_u8(a,uint32(l0)+72))
if dJ!=7{s=B
w=C
v=cq
x=D
y=E
z=F
goto c
}
aY= *_i32(a,uint32(A))
cr= *_i32(a,uint32(aY)+20)
if cr!=0{goto aa
}
ab:s=B
w=C
v=1
x=D
y=E
z=F
goto c
k:B=u
C=t
D= -1
E=J
F=t
goto e
ac:I= *_i32(a,uint32(a5))
if I==0{goto k
}
cL= -1
a8= *_i32(a,uint32(I)+20)
if a8==0{B=u
C=t
D=cL
E=J
F=t
goto e
}
cW= *_i32(a,uint32(I)+16)
a9=0
o=u
i=t
p=u
j=cL
ba=a8
k=J
n=cW
l=t
ad:cX=int32(*_u8(a,uint32(I)+8))
if cX&4!=0{goto ae
}
cY= *_i32(a,uint32(n)+24)
r=cY
bb=n+32
af:bc=int32(*_u8(a,uint32(n)+8))
if bc==0{c=o
e=i
d=p
f=j
g=k
h=l
goto b
}
if r!=0{goto ag
}
if bc!=6{c=o
e=i
d=p
f=j
g=k
h=l
goto b
}
ar= *_i32(a,uint32(n))
bG= *_i32(a,uint32(ar)+16)
if bG==4{goto ah
}
aw=bG
ax=ar
ai:if aw==6{goto aj
}
aC=aw
aD=ax
ak:if aC==3{goto al
}
aI=aC
aJ=aD
am:if aI==8{goto an
}
aO=aI
aP=aJ
ao:if aO==5{goto ap
}
cg=aP
ch=aO
aq:if ch!=10{c=o
e=i
d=p
f=j
g=k
h=l
goto b
}
ci=cg+20
cj=9220026
if ci==cj{goto ar
}
aU=ci
aV=cj
ck=10
as:dF=int32(*_u8(a,uint32(aU)))
cl=int32(*_u8(a,uint32(dF)+uint32(_consts[24])))
dG=int32(*_u8(a,uint32(aV)))
cm=int32(*_u8(a,uint32(dG)+uint32(_consts[24])))
if cl==cm{goto at
}
aX=cl-cm
l:if aX!=0{c=o
e=i
d=p
f=j
g=k
h=l
goto b
}
c=o
e=i&-16711681|65536
d=p
f=j
g=k
h=l
b:co=ba-1
if co!=0{a9=r
o=c
i=e
p=d
j=f
ba=co
k=g
n=bb
l=h
goto ad
}
switch d{case 0:B=c
C=e
D=f
E=g
F=h
goto e
default:case 3:s=c
w=e
v=d
x=f
y=g
z=h
goto c
}
dH=int32(*_u8(a,uint32(l0)+72))
if dH==7{s=c
w=e
v=d
x=f
y=g
z=h
goto c
}
cp=0
Fn10898(m,cp,2,8972615,cp)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
a1= -1
goto i
z:Fn11502(m,2,3)
a=m.M
cR=m.ExcPending
if cR==0{N=u
O=u
P=0
Q=1
goto h
}
a:return 0
g:A=l0- -64
J= -1
if a2==2{goto k
}
a5=l0+80
a6=7
a7=int32(*_u8(a,uint32(l0)+88))
if a7==a6{goto ac
}
if a7==1{B=u
C=t
D= -1
E=J
F=t
goto e
}
N=a5
O=3
P=a6
Q=9
goto h
A:cT= *_i32(a,uint32(K))
L=cT
goto g
ae:r=a9
bb=n+16
goto af
ag:bd= *_i32(a,uint32(r)+16)
if bd==2{goto au
}
W=bd
av:if W==6{goto aw
}
ab=W
ax:if ab!=9{ah=ab
goto m
}
ac=r+20
bp=9286528
if ac==bp{goto ay
}
ad=ac
ae=bp
bq=9
az:c7=int32(*_u8(a,uint32(ad)))
br=int32(*_u8(a,uint32(c7)+uint32(_consts[24])))
c8=int32(*_u8(a,uint32(ae)))
bs=int32(*_u8(a,uint32(c8)+uint32(_consts[24])))
if br==bs{goto aA
}
ag=br-bs
n:if ag!=0{goto aB
}
c9=int32(*_u8(a,uint32(n)+8))
if c9!=4{goto o
}
cN= *_i64(a,uint32(n))
if cN<=0{goto o
}
c=o
e=i
d=p
f=cN
g=k
h=l
goto b
au:R=r+20
be=9286535
if R==be{goto aC
}
S=R
T=be
bf=2
aD:cZ=int32(*_u8(a,uint32(S)))
bg=int32(*_u8(a,uint32(cZ)+uint32(_consts[24])))
c0=int32(*_u8(a,uint32(T)))
bh=int32(*_u8(a,uint32(c0)+uint32(_consts[24])))
if bg==bh{goto aE
}
V=bg-bh
p:if V==0{goto aF
}
c3= *_i32(a,uint32(r)+16)
W=c3
goto av
aC:V=0
goto p
aG:V=0
goto p
aE:U=1
bi=bf-U
if bi!=0{S=S+U
T=T+U
bf=bi
goto aD
}
goto aG
aF:c1=int32(*_u8(a,uint32(n)+8))
if c1!=4{goto aH
}
cM= *_i64(a,uint32(n))
if!(cM<=0){c=o
e=i
d=p
f=j
g=cM
h=l
goto b
}
aH: *_i64(a,uint32(q)+8)=1
*_i32(a,uint32(q))=R
Fn10898(m,0,2,9012640,q)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
c=o
e=i
d=p
f=j
g=k
h=l
goto b
m:if ah==5{goto aI
}
bz=ah
aJ:if bz!=10{c=o
e=i
d=p
f=j
g=k
h=l
goto b
}
bA=r+20
bB=9220026
if bA==bB{goto aK
}
an=bA
ao=bB
bC=10
aL:dk=int32(*_u8(a,uint32(an)))
bD=int32(*_u8(a,uint32(dk)+uint32(_consts[24])))
dl=int32(*_u8(a,uint32(ao)))
bE=int32(*_u8(a,uint32(dl)+uint32(_consts[24])))
if bD==bE{goto aM
}
aq=bD-bE
q:if aq!=0{c=o
e=i
d=p
f=j
g=k
h=l
goto b
}
dm=Fn13668(m,n)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
if dm!=0{goto aN
}
cO=0
aO:c=o
e=i&-16711681|cO
d=p
f=j
g=k
h=l
goto b
aB:dg= *_i32(a,uint32(r)+16)
ah=dg
goto m
o: *_i64(a,uint32(q)+24)=1
*_i32(a,uint32(q)+16)=ac
Fn10898(m,0,2,9012640,b+-48)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
c=o
e=i
d=p
f=j
g=k
h=l
goto b
aP:da=int32(*_u8(a,uint32(n)+8))
if da==6{goto aQ
}
dd=Fn13655(m,n)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
c=dd
e=i
d=p
f=j
g=k
h=l
goto b
aw:bj=r+20
bk=9231385
if bj==bk{goto aR
}
X=bj
Y=bk
bl=6
aS:c4=int32(*_u8(a,uint32(X)))
bm=int32(*_u8(a,uint32(c4)+uint32(_consts[24])))
c5=int32(*_u8(a,uint32(Y)))
bn=int32(*_u8(a,uint32(c5)+uint32(_consts[24])))
if bm==bn{goto aT
}
aa=bm-bn
r:if aa==0{goto aP
}
c6= *_i32(a,uint32(r)+16)
ab=c6
goto ax
aR:aa=0
goto r
aU:aa=0
goto r
aT:Z=1
bo=bl-Z
if bo!=0{X=X+Z
Y=Y+Z
bl=bo
goto aS
}
goto aU
ay:ag=0
goto n
aV:ag=0
goto n
aA:af=1
bt=bq-af
if bt!=0{ad=ad+af
ae=ae+af
bq=bt
goto az
}
goto aV
aQ:G= *_i32(a,uint32(n))
db=int32(*_u8(a,uint32(G)+4))
if db&64!=0{c=G
e=i
d=p
f=j
g=k
h=l
goto b
}
dc= *_i32(a,uint32(G))
*_i32(a,uint32(G))=dc+1
c=G
e=i
d=p
f=j
g=k
h=l
goto b
aW:do=int32(*_u8(a,uint32(n)+8))
if do!=4{goto s
}
cP= *_i64(a,uint32(n))
if cP<=0{goto s
}
c=o
e=i
d=p
f=j
g=k
h=cP
goto b
aI:ai=r+20
bu=9187542
if ai==bu{goto aX
}
aj=ai
ak=bu
bv=5
aY:dh=int32(*_u8(a,uint32(aj)))
bw=int32(*_u8(a,uint32(dh)+uint32(_consts[24])))
di=int32(*_u8(a,uint32(ak)))
bx=int32(*_u8(a,uint32(di)+uint32(_consts[24])))
if bw==bx{goto aZ
}
am=bw-bx
t:if am==0{goto aW
}
dj= *_i32(a,uint32(r)+16)
bz=dj
goto aJ
aX:am=0
goto t
a0:am=0
goto t
aZ:al=1
by=bv-al
if by!=0{aj=aj+al
ak=ak+al
bv=by
goto aY
}
goto a0
aK:aq=0
goto q
a1:aq=0
goto q
aM:ap=1
bF=bC-ap
if bF!=0{an=an+ap
ao=ao+ap
bC=bF
goto aL
}
goto a1
aN:cO=65536
goto aO
s: *_i64(a,uint32(q)+40)=1
*_i32(a,uint32(q)+32)=ai
Fn10898(m,0,2,9012640,b+-32)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
c=o
e=i
d=p
f=j
g=k
h=l
goto b
ah:bH=ar+20
bI=9407779
if bH==bI{goto a2
}
as=bH
at=bI
bJ=4
a3:dq=int32(*_u8(a,uint32(as)))
bK=int32(*_u8(a,uint32(dq)+uint32(_consts[24])))
dr=int32(*_u8(a,uint32(at)))
bL=int32(*_u8(a,uint32(dr)+uint32(_consts[24])))
if bK==bL{goto a4
}
av=bK-bL
u:if av==0{goto a5
}
bN= *_i32(a,uint32(n))
ds= *_i32(a,uint32(bN)+16)
aw=ds
ax=bN
goto ai
a2:av=0
goto u
a6:av=0
goto u
a4:au=1
bM=bJ-au
if bM!=0{as=as+au
at=at+au
bJ=bM
goto a3
}
goto a6
a5:c=o
e=i
d=1
f=j
g=k
h=l
goto b
aj:bO=ax+20
bP=9216005
if bO==bP{goto a7
}
ay=bO
az=bP
bQ=6
a8:dt=int32(*_u8(a,uint32(ay)))
bR=int32(*_u8(a,uint32(dt)+uint32(_consts[24])))
du=int32(*_u8(a,uint32(az)))
bS=int32(*_u8(a,uint32(du)+uint32(_consts[24])))
if bR==bS{goto a9
}
aB=bR-bS
v:if aB==0{goto ba
}
bU= *_i32(a,uint32(n))
dv= *_i32(a,uint32(bU)+16)
aC=dv
aD=bU
goto ak
a7:aB=0
goto v
bb:aB=0
goto v
a9:aA=1
bT=bQ-aA
if bT!=0{ay=ay+aA
az=az+aA
bQ=bT
goto a8
}
goto bb
ba:c=o
e=i
d=2
f=j
g=k
h=l
goto b
al:bV=aD+20
bW=9303118
if bV==bW{goto bc
}
aE=bV
aF=bW
bX=3
bd:dw=int32(*_u8(a,uint32(aE)))
bY=int32(*_u8(a,uint32(dw)+uint32(_consts[24])))
dx=int32(*_u8(a,uint32(aF)))
bZ=int32(*_u8(a,uint32(dx)+uint32(_consts[24])))
if bY==bZ{goto be
}
aH=bY-bZ
w:if aH==0{goto bf
}
b1= *_i32(a,uint32(n))
dy= *_i32(a,uint32(b1)+16)
aI=dy
aJ=b1
goto am
bc:aH=0
goto w
bg:aH=0
goto w
be:aG=1
b0=bX-aG
if b0!=0{aE=aE+aG
aF=aF+aG
bX=b0
goto bd
}
goto bg
bf:c=o
e=i
d=3
f=j
g=k
h=l
goto b
bh:c=o
e=i&-256|1
d=p
f=j
g=k
h=l
goto b
bi:c=o
e=i&-65281|256
d=p
f=j
g=k
h=l
goto b
an:b2=aJ+20
b3=9319782
if b2==b3{goto bj
}
aK=b2
aL=b3
b4=8
bk:dz=int32(*_u8(a,uint32(aK)))
b5=int32(*_u8(a,uint32(dz)+uint32(_consts[24])))
dA=int32(*_u8(a,uint32(aL)))
b6=int32(*_u8(a,uint32(dA)+uint32(_consts[24])))
if b5==b6{goto bl
}
aN=b5-b6
x:if aN==0{goto bi
}
b8= *_i32(a,uint32(n))
dB= *_i32(a,uint32(b8)+16)
aO=dB
aP=b8
goto ao
bj:aN=0
goto x
bm:aN=0
goto x
bl:aM=1
b7=b4-aM
if b7!=0{aK=aK+aM
aL=aL+aM
b4=b7
goto bk
}
goto bm
ap:b9=aP+20
ca=9272624
if b9==ca{goto bn
}
aQ=b9
aR=ca
cb=5
bo:dC=int32(*_u8(a,uint32(aQ)))
cc=int32(*_u8(a,uint32(dC)+uint32(_consts[24])))
dD=int32(*_u8(a,uint32(aR)))
cd=int32(*_u8(a,uint32(dD)+uint32(_consts[24])))
if cc==cd{goto bp
}
aT=cc-cd
y:if aT==0{goto bh
}
cf= *_i32(a,uint32(n))
dE= *_i32(a,uint32(cf)+16)
cg=cf
ch=dE
goto aq
bn:aT=0
goto y
bq:aT=0
goto y
bp:aS=1
ce=cb-aS
if ce!=0{aQ=aQ+aS
aR=aR+aS
cb=ce
goto bo
}
goto bq
ar:aX=0
goto l
br:aX=0
goto l
at:aW=1
cn=ck-aW
if cn!=0{aU=aU+aW
aV=aV+aW
ck=cn
goto as
}
goto br
aa:dK= *_i32(a,uint32(aY)+8)
dL= *_i32(a,uint32(aY)+16)
aZ=dL+8
cs=cr
bs:ct=int32(*_u8(a,uint32(aZ)))
if ct!=0{goto bt
}
cu=0
bu:if cu!=0{s=B
w=C
v=cq
x=D
y=E
z=F
goto c
}
cv=cs-1
if cv!=0{aZ=aZ+(32-dK<<2&16)
cs=cv
goto bs
}
goto ab
bt:cu=base.B2i32(2<=uint32(ct-4))
goto bu
B:cx=2
goto C
D:cB=2
goto E
F:cC=2
goto G
H:cD=3
goto I
j:Fn6484(m,b+-16,9216005,6)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
dZ= *_i32(a,uint32(A))
ek=int64(*_u32(a,uint32(dZ)+24))
Fn6521(m,b+-16,ek)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
a0= *_i32(a,uint32(A))
cF= *_i32(a,uint32(a0)+20)
if cF==0{goto f
}
d1= *_i32(a,uint32(a0)+8)
d2= *_i32(a,uint32(a0)+16)
H=d2
cG=cF
bv:cH=int32(*_u8(a,uint32(H+8)))
if cH!=5{goto bw
}
em= *_f64(a,uint32(H))
cQ=em
bx:Fn6519(m,b+-16,cQ)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
by:cI=cG-1
if cI!=0{H=H+(32-d1<<2&16)
cG=cI
goto bv
}
goto f
J:if v==2{goto bz
}
Fn13872(m,1,9602995,0)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
bz:dM= *_i32(a,uint32(A))
dN= *_i32(a,uint32(dM)+24)
Fn6483(m,b+-16,cE+dN+2,9254080,4)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
Fn6526(m,b+-16,L,l1,l4)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
goto j
K:Fn6484(m,b+-16,9407779,4)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
dU= *_i32(a,uint32(A))
Fn6464(m,b+-16,dU)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
goto f
bw:if cH==0{goto by
}
el=Fn13654(m,H)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
cQ=el
goto bx
L:Fn6484(m,b+-16,9220026,10)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
*_i32(a,uint32(l5))= -559038242
goto M
N:Fn6484(m,b+-16,9187542,5)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
Fn6521(m,b+-16,z)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
goto O
P:Fn6484(m,b+-16,9286535,2)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
Fn6521(m,b+-16,y)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
goto Q
R:Fn6484(m,b+-16,9231385,6)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
Fn6524(m,b+-16,s)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
goto S
T:Fn6484(m,b+-16,9286528,9)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
Fn6521(m,b+-16,x)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
goto U
V:Fn6484(m,b+-16,9272624,5)
a=m.M
ee=m.ExcPending
if ee!=0{goto a
}
goto W
X:Fn6484(m,b+-16,9319782,8)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
goto Y
Z:Fn38023(m,s)
a=m.M
goto d
}
func Fn6657(m*base.Module,l0 int32,l1 int32){a:=m.M
var S,a3,b,a4,C,a5,d,a6,a7,a8,a9,ba,j,bb,bc,D int32
var T,bd,s,k,be,bf,U,V,W,bg,E,bh,bi,bj,X,bk int32
var bl,bm,Y,bn,bo,bp,bq,br,bs,t,e,F,bt,u,bu,bv int32
var G,bw,Z,bx,by,l,v,aa,H,ab,bz,w,ac,ad,bA,bB int32
var ae,bC,af,ag,ah,ai,bD,bE,bF,aj,bG,ak,al,am,c,bH int32
var n,bI,an,bJ,h,bK,bL,bM,ao,ap,I,J,aq,bN,x,o int32
var bO,bP,ar,as,at,bQ,K,bR,bS,bT,bU,au,av,bV,bW,bX int32
var bY,aw,bZ,ax,b0,b1,b2,L,y,b3,p,ay,b4,b5,az,b6 int32
var aA,b7,aB,aC,z,b8,aD,N,f,q,b9,ca,aE,aF,aG,cb int32
var O,cc,cd,ce,aH,cf,aI,cg,aJ,ch,ci,aK,cj,ck,aL,cl int32
var aM,cm,cn,co,cp,aN,cq,cr,aO,cs,aP,ct,aQ,aR,A,cu int32
var aS,P,g,r,cv,cw,aT,aU,aV,cx,Q,cy,cz,cA,cB,cC int32
var aW,cD,cE,aX,cF,aY,cG,cH,cI,aZ,cJ,a0,cK,cL,cM,cN int32
var cO,R,B,cP,cQ,a1,i,cR,cS,a2 int64
_,_,_,_,_=bi,bT,bW,cd,cA
S=0
a3=m.G0
b=a3-128
m.G0=b
a4=int32(*_u8(a,uint32(l0)+24))
if a4==8{goto u
}
v: *_i32(a,uint32(l1)+8)=2
b:m.G0=b+128
return
w:a6= *_i32(a,uint32(d)+12)
if a6!=0{goto x
}
bo= *_i32(a,uint32(l0)+28)
bp= *(*int32)(unsafe.Add(a,_consts[31]))
*_i32(a,uint32(b)+20)=bp
*_i32(a,uint32(b)+16)=b+124
*_i32(a,uint32(b)+24)=b+120
bq=Fn11539(m,bo,C,9154809,b+16)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if bq== -1{goto y
}
bs= *_i32(a,uint32(b)+120)
t= *_i32(a,uint32(bs))
e= *_i32(a,uint32(t)+24)
if e==0{goto z
}
F=Fn11470(m,e,4)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
u=Fn11470(m,e,4)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
bv= *_i32(a,uint32(d))
G=Fn11470(m,bv,4)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
Z= *_i32(a,uint32(t)+20)
if Z!=0{goto A
}
B:c=Fn13254(m)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
n=Fn11437(m)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
an=0
*_u8(a,uint32(n)+24)=uint8(an)
*_i64(a,uint32(n)+16)=6072338068617035780
*_i64(a,uint32(n))=94489280513
*_i64(a,uint32(n)+8)=0
*_i32(a,uint32(b)+112)=262
*_i32(a,uint32(b)+104)=n
bJ= *_i32(a,uint32(d))
if an<bJ{goto C
}
D:aL= *_i32(a,uint32(b)+104)
cl= *_i32(a,uint32(aL))
aM=cl-1
*_i32(a,uint32(aL))=aM
if aM!=0{goto g
}
cm= *_i32(a,uint32(b)+104)
Fn13802(m,cm)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
g:co=Fn13254(m)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=co
if 0<e{goto E
}
F:cC= *_i32(a,uint32(c))
aW=cC-1
*_i32(a,uint32(c))=aW
if aW!=0{goto c
}
Fn13802(m,c)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
c:Fn11415(m,F)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
Fn11415(m,u)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
Fn11415(m,G)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
goto b
u:C=l0+16
a5= *_i32(a,uint32(C))
d= *_i32(a,uint32(a5-8))
if d!=0{goto w
}
goto v
x: *_i32(a,uint32(b)+120)=0
a7= *_i32(a,uint32(l0)+28)
a8= *(*int32)(unsafe.Add(a,_consts[31]))
*_i32(a,uint32(b)+36)=a8
*_i32(a,uint32(b)+32)=b+124
*_i32(a,uint32(b)+40)=b+120
*_i32(a,uint32(b)+44)=b+88
a9=Fn11539(m,a7,C,9511120,b+32)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if a9== -1{goto G
}
j=Fn13254(m)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
*_i32(a,uint32(b)+56)=775
*_i32(a,uint32(b)+48)=j
bc= *_i32(a,uint32(b)+88)
if 0<bc{goto H
}
I:Fn6637(m,l0,l1,d,9195952,4,b+48,0)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
bm= *_i32(a,uint32(j))
Y=bm-1
*_i32(a,uint32(j))=Y
if Y!=0{goto b
}
Fn13802(m,j)
a=m.M
bn=m.ExcPending
if bn==0{goto b
}
a:return
G: *_i32(a,uint32(l1)+8)=2
goto b
H:D=8
T=S
J:bd= *_i32(a,uint32(b)+120)
s=bd+D
k= *_i32(a,uint32(s-8))
be=int32(*_u8(a,uint32(s)))
if be!=10{goto K
}
V= *_i32(a,uint32(k)+8)
W= *_i32(a,uint32(k)+16)
*_i32(a,uint32(b)+112)=W
bg= *_i32(a,uint32(k)+12)
*_i32(a,uint32(b)+108)=bg
*_i32(a,uint32(b)+104)=V
if W&65280==0{goto h
}
E=V
L:bh= *_i32(a,uint32(E))
*_i32(a,uint32(E))=bh+1
h:bi=Fn13301(m,j,b+104)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
X=T+1
bk= *_i32(a,uint32(b)+88)
if X<bk{D=D+16
T=X
goto J
}
goto I
K:bf= *_i32(a,uint32(s-4))
U= *_i32(a,uint32(s))
*_i32(a,uint32(b)+112)=U
*_i32(a,uint32(b)+108)=bf
*_i32(a,uint32(b)+104)=k
if U&65280!=0{E=k
goto L
}
goto h
y: *_i32(a,uint32(l1)+8)=2
goto b
z: *_i32(a,uint32(l1)+8)=2
goto b
i: *_i32(a,uint32(l1)+8)=2
goto c
M:a0=0
Fn10898(m,a0,1,8575341,a0)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
goto i
A:bx= *_i32(a,uint32(t)+8)
by= *_i32(a,uint32(t)+16)
l=by
v=S
aa=Z
N:H=int32(*_u8(a,uint32(l+8)))
if H!=0{goto O
}
al=v
P:am=aa-1
if am!=0{l=l+(32-bx<<2&16)
v=al
aa=am
goto N
}
goto B
O:if H==10{goto Q
}
w=l
ac=H
R:switch ac&255-4{case 0:goto S
default:goto M
case 2:goto T
}
j:ah=v<<2
ai=u+ah
bD=Fn6673(m,d,af,ag,ai)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
if bD==0{goto i
}
*_i32(a,uint32(ah+F))=w
bF= *_i32(a,uint32(ai))
aj=G+bF<<2
bG= *_i32(a,uint32(aj))
ak=1
*_i32(a,uint32(aj))=bG+ak
al=v+ak
goto P
T:ae= *_i32(a,uint32(w))
bC= *_i32(a,uint32(ae)+16)
af=ae+20
ag=bC
goto j
S:cO= *_i64(a,uint32(w))
*_i64(a,uint32(b))=cO
ad=b+48
bA=Fn11088(m,ad,40,9012999,b)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
af=ad
ag=bA
goto j
Q:ab= *_i32(a,uint32(l))
bz=int32(*_u8(a,uint32(ab)+16))
w=ab+8
ac=bz
goto R
U:cE=int32(*_u8(a,uint32(b)+57))
if cE==0{goto k
}
aX= *_i32(a,uint32(b)+48)
cF= *_i32(a,uint32(aX))
aY=cF-1
*_i32(a,uint32(aX))=aY
if aY!=0{goto k
}
cG= *_i32(a,uint32(b)+48)
Fn13802(m,cG)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
k:cI= *_i32(a,uint32(c))
aZ=cI-1
*_i32(a,uint32(c))=aZ
if aZ==0{goto V
}
l: *_i32(a,uint32(l1)+8)=2
goto c
C:h=0
W:bK= *_i32(a,uint32(G+h<<2))
if bK==0{goto d
}
bL=Fn13254(m)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
*_i32(a,uint32(b)+96)=775
*_i32(a,uint32(b)+88)=bL
ao=0
ap=base.B2i32(e<=ao)
if ap==ao{goto X
}
Y:bV= *_i32(a,uint32(d)+8)
bW=Fn12020(m,bV+h<<4,b+104,b+48,1,b+88)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
bY=int32(*_u8(a,uint32(b)+97))
if bY==0{goto m
}
aw= *_i32(a,uint32(b)+88)
bZ= *_i32(a,uint32(aw))
ax=bZ-1
*_i32(a,uint32(aw))=ax
if ax!=0{goto m
}
b0= *_i32(a,uint32(b)+88)
Fn13802(m,b0)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
m:b2=int32(*_u8(a,uint32(b)+56))
if b2!=7{goto U
}
if ap==0{goto Z
}
aa:cf=int32(*_u8(a,uint32(b)+57))
if cf==0{goto d
}
aI= *_i32(a,uint32(b)+48)
cg= *_i32(a,uint32(aI))
aJ=cg-1
*_i32(a,uint32(aI))=aJ
if aJ!=0{goto d
}
ch= *_i32(a,uint32(b)+48)
Fn13802(m,ch)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
d:aK=h+1
cj= *_i32(a,uint32(d))
if aK<cj{h=aK
goto W
}
ck=int32(*_u8(a,uint32(b)+113))
if ck==0{goto g
}
goto D
X:I=u
J=F
aq=e
ab:bN= *_i32(a,uint32(I))
if h==bN{goto ac
}
ad:au=4
av=aq-1
if av!=0{I=I+au
J=J+au
aq=av
goto ab
}
goto Y
ac:x= *_i32(a,uint32(J))
o= *_i32(a,uint32(x))
bO=int32(*_u8(a,uint32(x)+8))
if bO!=10{goto ae
}
as= *_i32(a,uint32(o)+8)
at= *_i32(a,uint32(o)+16)
*_i32(a,uint32(b)+56)=at
bQ= *_i32(a,uint32(o)+12)
*_i32(a,uint32(b)+52)=bQ
*_i32(a,uint32(b)+48)=as
if at&65280==0{goto n
}
K=as
af:bR= *_i32(a,uint32(K))
*_i32(a,uint32(K))=bR+1
n:bS= *_i32(a,uint32(b)+88)
bT=Fn13301(m,bS,b+48)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
goto ad
ae: *_i32(a,uint32(b)+48)=o
bP= *_i32(a,uint32(x)+4)
ar= *_i32(a,uint32(x)+8)
*_i32(a,uint32(b)+56)=ar
*_i32(a,uint32(b)+52)=bP
if ar&65280!=0{K=o
goto af
}
goto n
Z:L=u
y=0
R=0
ag:b3= *_i32(a,uint32(L))
if h==b3{goto ah
}
aH=y
ai:a1=R+1
if base.I64_extend_i32_u(e)!=a1{L=L+4
y=aH
R=a1
goto ag
}
goto aa
ah:p= *_i32(a,uint32(b)+48)
B=base.I64_extend_i32_s(y)
ay=0
b4=int32(*_u8(a,uint32(p)+8))
if b4&4!=0{goto aj
}
aA= *_i32(a,uint32(p)+16)
b7= *_i32(a,uint32(p)+12)
aB= *_i32(a,uint32(aA+(b7|base.I32_wrap_i64(B))<<2))
if aB== -1{N=ay
goto e
}
aC=aB
ak:z=aC+aA
cQ= *_i64(a,uint32(z)+16)
if cQ!=B{goto o
}
b8= *_i32(a,uint32(z)+24)
if b8!=0{goto o
}
f=z
p:if f!=0{goto al
}
am:aH=y+1
goto ai
e:f=N
goto p
aj:cP=int64(*_u32(a,uint32(p)+20))
if uint64(B)<uint64(cP){goto an
}
ao:f=0
goto p
an:b5= *_i32(a,uint32(p)+16)
az=b5+base.I32_wrap_i64(B)<<4
b6=int32(*_u8(a,uint32(az)+8))
if b6!=0{N=az
goto e
}
goto ao
ap:N=ay
goto e
o:aD= *_i32(a,uint32(z)+12)
if aD!= -1{aC=aD
goto ak
}
goto ap
al:q= *_i32(a,uint32(f))
b9=int32(*_u8(a,uint32(f)+8))
if b9!=10{goto aq
}
aF= *_i32(a,uint32(q)+8)
aG= *_i32(a,uint32(q)+16)
*_i32(a,uint32(b)+96)=aG
cb= *_i32(a,uint32(q)+12)
*_i32(a,uint32(b)+92)=cb
*_i32(a,uint32(b)+88)=aF
if aG&65280==0{goto q
}
O=aF
ar:cc= *_i32(a,uint32(O))
*_i32(a,uint32(O))=cc+1
q:cd=Fn13303(m,c,R,b+88)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
goto am
aq: *_i32(a,uint32(b)+88)=q
ca= *_i32(a,uint32(f)+4)
aE= *_i32(a,uint32(f)+8)
*_i32(a,uint32(b)+96)=aE
*_i32(a,uint32(b)+92)=ca
if aE&65280!=0{O=q
goto ar
}
goto q
E:i=0
as:aN=0
cq=int32(*_u8(a,uint32(c)+8))
if cq&4!=0{goto at
}
aP= *_i32(a,uint32(c)+16)
ct= *_i32(a,uint32(c)+12)
aQ= *_i32(a,uint32(aP+(ct|base.I32_wrap_i64(i))<<2))
if aQ== -1{P=aN
goto f
}
aR=aQ
au:A=aR+aP
cS= *_i64(a,uint32(A)+16)
if cS!=i{goto r
}
cu= *_i32(a,uint32(A)+24)
if cu!=0{goto r
}
g=A
s:if g!=0{goto av
}
aw:a2=i+1
if base.I64_extend_i32_u(e)!=a2{i=a2
goto as
}
goto F
f:g=P
goto s
at:cR=int64(*_u32(a,uint32(c)+20))
if uint64(i)<uint64(cR){goto ax
}
ay:g=0
goto s
ax:cr= *_i32(a,uint32(c)+16)
aO=cr+base.I32_wrap_i64(i)<<4
cs=int32(*_u8(a,uint32(aO)+8))
if cs!=0{P=aO
goto f
}
goto ay
az:P=aN
goto f
r:aS= *_i32(a,uint32(A)+12)
if aS!= -1{aR=aS
goto au
}
goto az
av:r= *_i32(a,uint32(g))
cv=int32(*_u8(a,uint32(g)+8))
if cv!=10{goto aA
}
aU= *_i32(a,uint32(r)+8)
aV= *_i32(a,uint32(r)+16)
*_i32(a,uint32(b)+96)=aV
cx= *_i32(a,uint32(r)+12)
*_i32(a,uint32(b)+92)=cx
*_i32(a,uint32(b)+88)=aU
if aV&65280==0{goto t
}
Q=aU
aB:cy= *_i32(a,uint32(Q))
*_i32(a,uint32(Q))=cy+1
t:cz= *_i32(a,uint32(l1))
cA=Fn13301(m,cz,b+88)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
goto aw
aA: *_i32(a,uint32(b)+88)=r
cw= *_i32(a,uint32(g)+4)
aT= *_i32(a,uint32(g)+8)
*_i32(a,uint32(b)+96)=aT
*_i32(a,uint32(b)+92)=cw
if aT&65280!=0{Q=r
goto aB
}
goto t
V:Fn13802(m,c)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
goto l
goto l
}
func Fn6671(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int64,l7 int32,l8 float64,l9 float64,l10 int32,l11 int32,l12 int32,l13 int32)int32{a:=m.M
var ak,al,J,bm,bn,bo,d,K,b,bp,L,bq,N,br,j,am int32
var bs,bt,z,g,A,an,bu,ao,k,o,bv,ap,l,aq,bw,bx int32
var O,B,p,P,ar,as,at,by,au,av,aw,ax,ay,Q,az,aA int32
var aB,aC,bz,aD,R,aE,aF,aG,bA,aH,aI,aJ,aK,aL,bB,bC int32
var bD,S,bE,aM,bF,aN,bG,bH,bI,bJ,bK,aO,aP,C,D,aQ int32
var bL,bM,aR,aS,bN,T,bO,bP,bQ,bR,bS,bT,bU,bV,bW,bX int32
var bY,bZ,b0,b1,b2,b3,b4,b5,b6,b7,b8,b9,ca,cb,cc,cd int32
var ce,cf,cg,ch,ci,cj,ck,cl,cm,cn,co,cp,cq,cr,cs,ct int32
var cu,cv,cw,cx,cy,cz,cA,cB,cC,cD,cE,cF,cG,cH,cI,cJ int32
var cK,cL,cM,cN,cO,cP,cQ,q,cR,aT,cS,aU,cT,aV,U,cU int32
var r,cV,aW,cW,aX,cX,aY,V,cY,cZ,c0,W,c1,X,c2,Y int32
var Z,c3,aZ,aa,h,ab,ac,a0,c4,i,c5,ad,n,E,ae,a1 int32
var c6,af,a2,a3,s,c7,ag,t,c8,a4,ah,e,c,u,a5,a6 int32
var ai,c9,a7,F,a8,da,db,a9,ba,bb,bc,bd,dc,dd,de,df int32
var G,dg,dh,di,dj,dk,dl,dm,dn,do,dp,dq,dr,ds,dt,du int32
var dv,dw,dx,f,dy,dz,dA,dB,be,bf,dC,H,v,w,aj,bg int32
var dD,bh,dE,bi,dF,dG,x,bj,dH,bk,dI,bl,I,dJ,dK,dL int32
var dM,y int32
var dN,dO float64
_,_,_,_=bC,c7,da,dd
ak=l4
al=l5
J=0
bm=m.G0
bn=m.G4
if bm-bn<65536{goto n
}
bo=m.G0
d=bo-448
m.G0=d
if l0==0{y=J
goto b
}
K= *_i32(a,uint32(l0)+24)
if K==0{y=J
goto b
}
b=Fn11443(m)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
L=Fn11470(m,K,4)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
*_i32(a,uint32(b)+4)=L
N=Fn11470(m,K,16)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
j=0
*_i32(a,uint32(b)+80)=j
*_f64(a,uint32(b)+72)=l9
*_f64(a,uint32(b)+64)=l8
*_u8(a,uint32(b)+18)=uint8(al)
*_u8(a,uint32(b)+17)=uint8(j)
*_u8(a,uint32(b)+16)=uint8(ak)
*_i32(a,uint32(b)+12)=j
*_i32(a,uint32(b))=j
*_i32(a,uint32(b)+8)=N
*_i32(a,uint32(b)+56)=j
am= *_i32(a,uint32(l0)+20)
if am==j{I=N
goto c
}
bs= *_i32(a,uint32(l0)+8)
bt= *_i32(a,uint32(l0)+16)
z=bt
g=J
A=N
an=am
o:bu=int32(*_u8(a,uint32(z+8)))
switch bu{case 0:C=g
D=A
goto f
default:H=g
v=A
case 6:goto p
}
g:if H<=0{I=v
goto c
}
w=v
aj=L
bg=0
q:dD=int32(*_u8(a,uint32(w+9)))
if dD==0{goto h
}
bh= *_i32(a,uint32(w))
dE= *_i32(a,uint32(bh))
bi=dE-1
*_i32(a,uint32(bh))=bi
if bi!=0{goto h
}
dF= *_i32(a,uint32(w))
Fn13802(m,dF)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
h:x= *_i32(a,uint32(aj))
bj= *_i32(a,uint32(x)+4)
if bj&64!=0{goto d
}
dH= *_i32(a,uint32(x))
bk=dH-1
*_i32(a,uint32(x))=bk
if bk!=0{goto d
}
if bj&128!=0{goto r
}
Fn11415(m,x)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
d:bl=bg+1
if bl<H{w=w+16
aj=aj+4
bg=bl
goto q
}
I=v
c:Fn11415(m,I)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
dK= *_i32(a,uint32(b)+4)
Fn11415(m,dK)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
Fn11415(m,b)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
y=0
b:m.G0=d+448
return y
n:base.Wasm_trap_unreachable()
for{}
a:return 0
s:if b==0{H=C
v=D
goto g
}
if C==0{I=D
goto c
}
if l3!=0{goto t
}
aR=0
u: *_i32(a,uint32(b)+84)=aR
aS=Fn11440(m)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
*_i32(a,uint32(b)+60)=aS
T=0
Fn13253(m,aS,T,T,T)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
bP= *_i32(a,uint32(b)+60)
Fn13299(m,bP,9206186,6)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
bR= *_i32(a,uint32(b)+60)
Fn13299(m,bR,9196094,3)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
bT= *_i32(a,uint32(b)+60)
Fn13299(m,bT,9193536,6)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
bV= *_i32(a,uint32(b)+60)
Fn13299(m,bV,9305522,8)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
bX= *_i32(a,uint32(b)+60)
Fn13299(m,bX,9206162,7)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
bZ= *_i32(a,uint32(b)+60)
Fn13299(m,bZ,9195957,4)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
b1= *_i32(a,uint32(b)+60)
Fn13299(m,b1,9262213,7)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
b3= *_i32(a,uint32(b)+60)
Fn13299(m,b3,9205103,5)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
b5= *_i32(a,uint32(b)+60)
Fn13299(m,b5,9250507,4)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
b7= *_i32(a,uint32(b)+60)
Fn13299(m,b7,9195951,5)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
b9= *_i32(a,uint32(b)+60)
Fn13299(m,b9,9214125,5)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
cb= *_i32(a,uint32(b)+60)
Fn13299(m,cb,9174936,6)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
cd= *_i32(a,uint32(b)+60)
Fn13299(m,cd,9250467,4)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
cf= *_i32(a,uint32(b)+60)
Fn13299(m,cf,9305531,6)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
ch= *_i32(a,uint32(b)+60)
Fn13299(m,ch,9197299,6)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
cj= *_i32(a,uint32(b)+60)
Fn13299(m,cj,9310850,5)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
cl= *_i32(a,uint32(b)+60)
Fn13299(m,cl,9285715,5)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
cn= *_i32(a,uint32(b)+60)
Fn13299(m,cn,9231148,6)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
cp= *_i32(a,uint32(b)+60)
Fn13299(m,cp,9234363,9)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
cr= *_i32(a,uint32(b)+60)
Fn13299(m,cr,9210164,8)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
ct= *_i32(a,uint32(b)+60)
Fn13299(m,ct,9234432,11)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
cv= *_i32(a,uint32(b)+60)
Fn13299(m,cv,9250460,6)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
cx= *_i32(a,uint32(b)+60)
Fn13299(m,cx,9248589,6)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
cz= *_i32(a,uint32(b)+60)
Fn13299(m,cz,9297061,4)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
cB= *_i32(a,uint32(b)+60)
Fn13299(m,cB,9310836,5)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
cD= *_i32(a,uint32(b)+60)
Fn13299(m,cD,9187465,6)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
cF= *_i32(a,uint32(b)+60)
Fn13299(m,cF,9305456,6)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
cH= *_i32(a,uint32(b)+60)
Fn13299(m,cH,9267666,5)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
cJ= *_i32(a,uint32(b)+60)
Fn13299(m,cJ,9305470,9)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
cL= *_i32(a,uint32(b)+60)
Fn13299(m,cL,9295658,16)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
cN= *_i32(a,uint32(b)+60)
Fn13299(m,cN,9267688,8)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
cP= *_i32(a,uint32(b)+60)
Fn13299(m,cP,9295637,6)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
q= *_i32(a,uint32(l1))
cR=int32(*_u8(a,uint32(l1)+8))
if cR!=10{goto v
}
aU= *_i32(a,uint32(q)+8)
cT= *_i32(a,uint32(q)+12)
aV= *_i32(a,uint32(q)+16)
*_i32(a,uint32(b)+32)=aV
*_i32(a,uint32(b)+28)=cT
*_i32(a,uint32(b)+24)=aU
if aV&65280==0{goto i
}
U=aU
w:cU= *_i32(a,uint32(U))
*_i32(a,uint32(U))=cU+1
i:r= *_i32(a,uint32(l2))
cV=int32(*_u8(a,uint32(l2)+8))
if cV!=10{goto x
}
aX= *_i32(a,uint32(r)+8)
cX= *_i32(a,uint32(r)+12)
aY= *_i32(a,uint32(r)+16)
*_i32(a,uint32(b)+48)=aY
*_i32(a,uint32(b)+44)=cX
*_i32(a,uint32(b)+40)=aX
if aY&65280==0{goto j
}
V=aX
y:cY= *_i32(a,uint32(V))
*_i32(a,uint32(V))=cY+1
j:if l11!=0{goto z
}
A:if l10==0{y=b
goto b
}
W= *_i32(a,uint32(b))
c1= *_i32(a,uint32(b)+4)
X=Fn11470(m,1,8)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
Y=W*160
*_i32(a,uint32(X))=Y
Z=Fn11470(m,Y,8)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
*_i32(a,uint32(X)+4)=Z
if 0<W{goto B
}
C:Fn37972(m,Z,Y,8,4972)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
*_i32(a,uint32(b)+80)=X
y=b
goto b
f:aQ=an-1
if aQ!=0{z=z+(32-bs<<2&16)
g=C
A=D
an=aQ
goto o
}
goto s
p:ao= *_i32(a,uint32(z))
k= *_i32(a,uint32(ao)+16)
o=Fn11462(m,(k+28)&-8)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
*_i32(a,uint32(o)+16)=k
*_i64(a,uint32(o)+8)=0
*_i64(a,uint32(o))=94489280513
ap=20
l=ao+ap
aq=o+ap
if k!=0{goto D
}
E: *_i32(a,uint32(L+g<<2))=o
bw=0
*_u8(a,uint32(k+aq))=uint8(bw)
bx=Fn37997(m,l)
a=m.M
O=Fn37984(m,l,58,bx+1)
a=m.M
if O!=0{goto F
}
aF=47
aG=Fn37989(m,l,aF)
a=m.M
bA=int32(*_u8(a,uint32(aG)))
if bA==aF{goto G
}
aH=0
H:if aH!=0{goto I
}
aI=6379
J:aJ=k
aK=aI
K:aL=g<<4
bB= *(*int32)(unsafe.Add(a,_consts[32]))
bC=Fn11547(m,A+aL,bB)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
S= *_i32(a,uint32(b)+8)
bE= *_i32(a,uint32(S+aL))
aM=bE-8
dN= *_f64(a,uint32(b)+64)
dO= *_f64(a,uint32(b)+72)
bF=int32(*_u8(a,uint32(b)+18))
aN=Fn6589(m,l,aJ,aK,dN,dO,bF,0,l6)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
*_i32(a,uint32(aM))=aN
Fn6479(m,aN,l12,l13)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if l7!=0{goto k
}
bI= *_i32(a,uint32(aM))
bJ=Fn6590(m,bI)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if 0<=bJ{goto k
}
aO=g+1
*_i32(a,uint32(b))=aO
H=aO
v=S
goto g
D:base.MemoryCopy(m,aq,l,k)
goto E
F:B=O+1
l:p=B+1
P=int32(*_i8(a,uint32(B)))
ar=P&255
if ar==32{B=p
goto l
}
if 4294967290<uint32(P-14){B=p
goto l
}
as=1
switch ar-43{case 0:at=as
goto m
default:case 2:goto L
}
au=p-1
av=P
aw=as
M:ax=0
ay=av-48
if uint32(ay)<=9{goto N
}
R=ax
O:if aw!=0{goto P
}
aE=R
Q:aJ=O-l
aK=base.I32_extend16_s(aE)
goto K
m:by=int32(*_i8(a,uint32(p)))
au=p
av=by
aw=at
goto M
L:at=0
goto m
N:Q=au+1
az=ay
aA=ax
R:aB=10
aC=aA*aB-az
bz=int32(*_i8(a,uint32(Q)))
aD=bz-48
if uint32(aD)<uint32(aB){Q=Q+1
az=aD
aA=aC
goto R
}
R=aC
goto O
P:aE=0-R
goto Q
G:aH=aG
goto H
I:aI= -1
goto J
k:aP=g+1
*_i32(a,uint32(b))=aP
C=aP
D=S
goto f
t:bL=Fn6671(m,l3,l1,l2,0,ak,al,l6,l7,l8,l9,l10,l11,l12,l13)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
aR=bL
goto u
v: *_i32(a,uint32(b)+24)=q
aT= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+32)=aT
cS= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b)+28)=cS
if aT&65280!=0{U=q
goto w
}
goto i
x: *_i32(a,uint32(b)+40)=r
aW= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(b)+48)=aW
cW= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(b)+44)=cW
if aW&65280!=0{V=r
goto y
}
goto j
z:cZ=int32(*_u8(a,uint32(l11)+4))
if cZ&64==0{goto S
}
T: *_i32(a,uint32(b)+56)=l11
goto A
S:c0= *_i32(a,uint32(l11))
*_i32(a,uint32(l11))=c0+1
goto T
B:aZ=0
aa=aZ
h=aZ
U:ab= -1280
ac=0
V:a0= *_i32(a,uint32(c1+h<<2))
c4= *_i32(a,uint32(a0)+16)
*_i32(a,uint32(d)+4)=a0+20
*_i32(a,uint32(d))=c4
*_i32(a,uint32(d)+8)=ac
i=Fn11088(m,d+192,255,8444810,d)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
ad=d+24
*_i64(a,uint32(ad)+16)=1167088121787636990
*_i64(a,uint32(ad)+8)= -1167088121787636991
*_i64(a,uint32(ad))=0
n=d+24
E=d+192
ae= *_i32(a,uint32(n))
a1=(ae+i)&536870911
*_i32(a,uint32(n))=a1
c6= *_i32(a,uint32(n)+4)
*_i32(a,uint32(n)+4)=c6+base.B2i32(uint32(a1)<uint32(ae))+int32(uint32(i)>>29)
af=ae&63
if af!=0{goto W
}
ag=E
t=i
X:if uint32(t)<64{goto Y
}
c8=Fn9135(m,n,ag,t&-64)
a=m.M
a4=c8
ah=t&63
Z:if ah==0{goto e
}
base.MemoryCopy(m,d+48,a4,ah)
e:e=d+176
c=d+24
u=d+48
a5= *_i32(a,uint32(c))
a6=63
ai=a5&a6
c9=128
*_u8(a,uint32(u+ai))=uint8(c9)
a7=ai+1
F=ai^a6
if 7<uint32(F){goto aa
}
if F!=0{goto ab
}
ac:a8=64
da=Fn9135(m,c,u,a8)
a=m.M
db= *_i32(a,uint32(c))
a9=a8
ba=db
bb=0
ad:bc=a9-8
if bc!=0{goto ae
}
af:bd=ba<<3
*_i32(a,uint32(c)+80)=bd
*_i32(a,uint32(c))=bd
dc= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+84)=dc
dd=Fn9135(m,c,u,64)
a=m.M
de= *_i32(a,uint32(c)+8)
*_u8(a,uint32(e))=uint8(de)
df= *_i32(a,uint32(c)+8)
G=8
dg=int32(uint32(df)>>(uint(G)%32))
*_u8(a,uint32(e)+1)=uint8(dg)
dh=int32(*_u16(a,uint32(c)+10))
*_u8(a,uint32(e)+2)=uint8(dh)
di=int32(*_u8(a,uint32(c)+11))
*_u8(a,uint32(e)+3)=uint8(di)
dj= *_i32(a,uint32(c)+12)
*_u8(a,uint32(e)+4)=uint8(dj)
dk= *_i32(a,uint32(c)+12)
dl=int32(uint32(dk)>>(uint(G)%32))
*_u8(a,uint32(e)+5)=uint8(dl)
dm=int32(*_u16(a,uint32(c)+14))
*_u8(a,uint32(e)+6)=uint8(dm)
dn=int32(*_u8(a,uint32(c)+15))
*_u8(a,uint32(e)+7)=uint8(dn)
do= *_i32(a,uint32(c)+16)
*_u8(a,uint32(e)+8)=uint8(do)
dp= *_i32(a,uint32(c)+16)
dq=int32(uint32(dp)>>(uint(G)%32))
*_u8(a,uint32(e)+9)=uint8(dq)
dr=int32(*_u16(a,uint32(c)+18))
*_u8(a,uint32(e)+10)=uint8(dr)
ds=int32(*_u8(a,uint32(c)+19))
*_u8(a,uint32(e)+11)=uint8(ds)
dt= *_i32(a,uint32(c)+20)
*_u8(a,uint32(e)+12)=uint8(dt)
du= *_i32(a,uint32(c)+20)
dv=int32(uint32(du)>>(uint(G)%32))
*_u8(a,uint32(e)+13)=uint8(dv)
dw=int32(*_u16(a,uint32(c)+22))
*_u8(a,uint32(e)+14)=uint8(dw)
dx=int32(*_u8(a,uint32(c)+23))
*_u8(a,uint32(e)+15)=uint8(dx)
Fn30705(m,c,152)
a=m.M
f=ab+(Z+aa<<3)
*_i32(a,uint32(f+1284))=h
*_i32(a,uint32(f+1292))=h
*_i32(a,uint32(f+1300))=h
*_i32(a,uint32(f+1308))=h
dy= *_i32(a,uint32(d)+176)
*_i32(a,uint32(f+1280))=dy
dz= *_i32(a,uint32(d)+180)
*_i32(a,uint32(f+1288))=dz
dA= *_i32(a,uint32(d)+184)
*_i32(a,uint32(f+1296))=dA
dB= *_i32(a,uint32(d)+188)
*_i32(a,uint32(f+1304))=dB
be=ab+32
if be!=0{ab=be
ac=ac+1
goto V
}
bf=h+1
if bf!=W{aa=aa+160
h=bf
goto U
}
goto C
W:a2=d+48
a3=a2+af
s=64-af
if uint32(i)<uint32(s){goto ag
}
if s!=0{goto ah
}
ai:c7=Fn9135(m,n,a2,64)
a=m.M
ag=E+s
t=i-s
goto X
ag:if i==0{goto e
}
base.MemoryCopy(m,a3,E,i)
goto e
ah:base.MemoryCopy(m,a3,E,s)
goto ai
Y:a4=ag
ah=t
goto Z
aa:a9=F
ba=a5
bb=a7
goto ad
ab:base.MemoryFill(m,u+a7,int32(0),F)
goto ac
ae:base.MemoryFill(m,u+bb,int32(0),bc)
goto af
r:Fn38023(m,x)
a=m.M
goto d
}
func Fn7460(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var bX,b,j,bY,bZ,X,ay,b0,b1,az,b2,g,aA,Y,aB,b3 int32
var aC,aD,b4,aE,b5,Z,b6,aF,aG,b7,b8,aH,k,aa,b9,ab int32
var ac,ad,aI,ca,aJ,t,D,cb,ae,cc,aK,af,E,ag,ah,aL int32
var cd,aM,u,ce,cf,cg,F,ch,v,l,ci,aN,cj,ck,cl,cm int32
var G,cn,aO,aP,aQ,aR,aS,aT,co,cp,cq,cr,cs,ct,cu,aU int32
var aV,aW,ai,cv,aX,aY,aj,aZ,ak,a0,cw,cx,cy,a1,cz,cA int32
var d,a2,cB,cC,cD,H,cE,w,n,cF,a3,cG,cH,cI,cJ,I int32
var cK,a4,cL,cM,J,cN,x,al,cO,cP,cQ,cR,cS,cT,cU,a5 int32
var am,K,y,a6,a7,c,cV,cW,cX,a8,cY,a9,an,cZ,ba,bb int32
var bc,bd,c0,c1,c2,L,c3,z,o,c4,be,c5,c6,c7,c8,N int32
var c9,bf,da,db,dc,bg,O,dd,ao,de,bh,ap,P,aq,ar,bi int32
var df,bj,A,Q,bk,bl,bm,bn,dg,p,B,dh,bo,di,bp,as int32
var dj,bq,br,dk,dl,R,dm,C,q,dn,bs,do,dp,dq,dr,S int32
var ds,bt,dt,h,du,dv,i,dw,bu,at,dx,bv,T,au,dy,bw int32
var dz,dA,bx,U,by,dB,r,s,bz,dC,av,bA,bB,dD,bC,dE int32
var bD,bE,bF,V,bG,W,bH,bI,bJ,bK,bL,bM,e,f,bN,bO int32
var bP,bQ,bR,bS,bT,bU,aw,dF,dG,dH,dI,dJ,bV,dK,dL,dM int32
var dN,dO,bW,dP,dQ,ax,dR int32
var dS,dT,dU,dV,dW,dX,dY,dZ,d0,d1 int64
_,_,_=cL,da,dK
bX=m.G0
b=bX-32
m.G0=b
j=l0-72
if l1!=0{goto v
}
X=l0+ -64
ay= *_i32(a,uint32(X))
if ay!=0{goto w
}
az=Fn13254(m)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
*_i32(a,uint32(X))=az
g=az
p:aA= *_i32(a,uint32(j))
if aA!=0{goto x
}
y:aB=0
Fn13876(m,aB,9022258,aB)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
b:m.G0=b+32
return g
v:bY=Fn13254(m)
a=m.M
bZ=m.ExcPending
if bZ==0{g=bY
goto p
}
a:return 0
w:Fn13316(m,ay)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
b1= *_i32(a,uint32(X))
g=b1
goto p
z:aC=l0-44
aD= *_i32(a,uint32(aC))
if base.B2i32(l1==0)&base.B2i32(aD==2)!=0{goto e
}
if aD==1{goto A
}
Z=Y
B:b6= *_i32(a,uint32(Z)+4)
if b6==17{goto e
}
*_i32(a,uint32(b)+8)=0
aF= *_i32(a,uint32(Z)+44)
aG=l0-56
b7= *_i32(a,uint32(aG))
if b7!=0{goto C
}
aH=0
D:if aF==0{goto e
}
k=aF
E:if aH!=0{goto F
}
G:D= *_i32(a,uint32(k)+36)
cb= *_i32(a,uint32(l0-48))
ae= *_i32(a,uint32(l0-52))
if ae==0{goto H
}
if D==0{goto j
}
I:if cb!=0{goto J
}
aK=8
K:af= *_i32(a,uint32(D+aK))
if ae!=0{goto L
}
E=0
M:if af==E{goto N
}
if af==0{goto O
}
if E==0{goto P
}
ag=af
ah=E
Q:aL=int32(*_u8(a,uint32(ag)))
cd=int32(*_u8(a,uint32(ah)))
if aL!=cd{goto R
}
aM=1
if aL!=0{ag=ag+aM
ah=ah+aM
goto Q
}
u=1
f:if u==0{goto j
}
q:ce= *_i32(a,uint32(l0-68))
cf= *_i32(a,uint32(ce))
cg= *_i32(a,uint32(k)+12)
F=Fn15371(m,cf,cg,1)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
if F!=0{goto S
}
cm= *(*int32)(unsafe.Add(a,_consts[25]))
G=cm
T:if G==0{goto c
}
*_i32(a,uint32(b)+16)=G
cn= *_i32(a,uint32(G)+4)
if cn&64!=0{goto U
}
aO=262
V: *_i32(a,uint32(b)+24)=aO
aP= *_i32(a,uint32(k)+8)
if aP==0{goto W
}
aQ=Fn37997(m,aP)
a=m.M
aR=0
if aR<aQ{goto X
}
aS=aR
Y:aT=aS
Z:co=int32(*_u8(a,uint32(b)+8))
if co==0{goto aa
}
ab:cs= *_i32(a,uint32(k)+8)
Fn11557(m,b,cs,aT,b+16)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
cu= *(*int32)(unsafe.Add(a,_consts[33]))
if cu!=0{goto c
}
j:aU= *_i32(a,uint32(k)+24)
if aU!=0{k=aU
goto E
}
e:aV= *_i32(a,uint32(j))
if aV!=0{goto ac
}
ad:ai=0
Fn13876(m,ai,9022258,ai)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
aX=ai
ae:aY=l0-44
aj= *_i32(a,uint32(aY))
if aj!=0{goto af
}
d=aX
ag:if d==0{goto b
}
a2= *_i32(a,uint32(aY))
if a2==3{goto b
}
cB= *_i32(a,uint32(d)+4)
if cB==2{goto ah
}
J=0
switch a2{case 0:goto ai
default:case 2:K=d
y=J
goto k
}
x= *_i32(a,uint32(d)+12)
if x==0{goto b
}
al= *_i32(a,uint32(d)+20)
if al==0{goto g
}
cO= *_i32(a,uint32(d)+24)
if cO==0{goto g
}
cP= *_i32(a,uint32(x)+24)
if cP!=0{goto g
}
cQ= *_i32(a,uint32(x)+12)
if cQ!=0{goto g
}
cR= *_i32(a,uint32(al)+12)
cS= *_i32(a,uint32(al)+16)
if cR==cS{K=x
y=J
goto k
}
cT=Fn7463(m,j)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
a5=1
am=cT
aj:if am==0{goto b
}
K=am
y=a5
k:a6=l0-48
a7=l0-52
c=K
ak:cV= *_i32(a,uint32(c)+12)
if cV!=0{goto l
}
cW= *_i32(a,uint32(c)+28)
if cW!=0{goto l
}
cX= *_i32(a,uint32(c)+24)
if cX!=0{goto l
}
if c==0{goto r
}
a8=1
cY= *_i32(a,uint32(c)+4)
if uint32(a8)<uint32(cY-3){goto r
}
a9= *_i32(a,uint32(c)+40)
if a9==0{ba=a8
goto al
}
an=a9
am:cZ=int32(*_u8(a,uint32(an)))
switch cZ{case 0:goto an
default:case 9,10,13,32:goto ao
}
r:ba=0
al:bb=ba
ap:if bb==0{goto aq
}
l:bc= *_i32(a,uint32(c)+4)
if bc==3{goto d
}
bg=bc
ar:if bg!=1{goto m
}
O= *_i32(a,uint32(c)+36)
dd= *_i32(a,uint32(a6))
ao= *_i32(a,uint32(a7))
if ao==0{goto as
}
if O==0{goto d
}
at:if dd!=0{goto au
}
bh=8
av:ap= *_i32(a,uint32(O+bh))
if ao!=0{goto aw
}
P=0
ax:if ap==P{goto ay
}
if ap==0{goto az
}
if P==0{goto aA
}
aq=ap
ar=P
aB:bi=int32(*_u8(a,uint32(aq)))
df=int32(*_u8(a,uint32(ar)))
if bi!=df{goto aC
}
bj=1
if bi!=0{aq=aq+bj
ar=ar+bj
goto aB
}
A=1
h:if A==0{goto d
}
m:Q= *_i32(a,uint32(c)+8)
if Q==0{goto d
}
if Q==0{goto aD
}
bk=Fn37997(m,Q)
a=m.M
bl=0
if bl<bk{goto aE
}
bm=bl
aF:bn=bm
aG:dg= *_i32(a,uint32(a6))
p= *_i32(a,uint32(a7))
B= *_i32(a,uint32(c)+12)
if B==0{goto n
}
dh= *_i32(a,uint32(B)+4)
if dh!=3{goto n
}
if B==0{goto s
}
bo=1
di= *_i32(a,uint32(B)+4)
if uint32(bo)<uint32(di-3){goto s
}
bp= *_i32(a,uint32(B)+40)
if bp==0{bq=bo
goto aH
}
as=bp
aI:dj=int32(*_u8(a,uint32(as)))
switch dj{case 0:goto aJ
default:case 9,10,13,32:goto aK
}
s:bq=0
aH:br=bq
aL:if br!=0{goto n
}
dk= *_i32(a,uint32(c)+32)
dl= *_i32(a,uint32(c)+12)
R=Fn15371(m,dk,dl,1)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
if R!=0{goto aM
}
dr= *(*int32)(unsafe.Add(a,_consts[25]))
S=dr
aN:if S==0{goto c
}
*_i32(a,uint32(b)+16)=S
ds=int32(*_u8(a,uint32(S)+4))
if ds&64!=0{goto aO
}
bt=262
aP:bV=bt
aQ: *_i32(a,uint32(b)+24)=bV
if y!=0{goto aR
}
Fn7462(m,g,Q,bn,b+16)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
aS:dN= *(*int32)(unsafe.Add(a,_consts[33]))
if dN!=0{goto c
}
d:dO= *_i32(a,uint32(c)+4)
if dO==17{goto b
}
bW= *_i32(a,uint32(c)+24)
if y!=0{goto aT
}
ax=bW
aU:if ax!=0{c=ax
goto ak
}
goto b
x:Y= *_i32(a,uint32(aA))
if Y!=0{goto z
}
goto y
c:Fn13316(m,g)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
goto b
A:b4= *_i32(a,uint32(Y)+12)
aE=Fn7461(m,j,b4,0)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
if aE==0{goto e
}
Z=aE
goto B
C:b8= *_i32(a,uint32(aC))
aH=base.B2i32(b8==3)
goto D
F:aa= *_i32(a,uint32(k)+8)
b9= *_i32(a,uint32(aG))
ab=b9+20
if aa==ab{goto aV
}
if aa==0{goto aW
}
if ab==0{goto aX
}
ac=aa
ad=ab
aY:aI=int32(*_u8(a,uint32(ac)))
ca=int32(*_u8(a,uint32(ad)))
if aI!=ca{goto aZ
}
aJ=1
if aI!=0{ac=ac+aJ
ad=ad+aJ
goto aY
}
t=1
i:if t==0{goto j
}
goto G
aV:t=1
goto i
aW:t=0
goto i
aX:t=0
goto i
aZ:t=0
goto i
H:if D==0{goto q
}
cc= *_i32(a,uint32(D)+12)
if cc!=0{goto I
}
goto q
J:aK=12
goto K
L:E=ae+20
goto M
N:u=1
goto f
O:u=0
goto f
P:u=0
goto f
R:u=0
goto f
S:v=Fn37997(m,F)
a=m.M
l=Fn11476(m,v,1,24)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
if l!=0{goto a0
}
a1:ck= *(*int32)(unsafe.Add(a,_consts[34]))
m.T0[ck].(func(*base.Module,int32))(m,F)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
G=l
goto T
a0: *_i32(a,uint32(l)+16)=v
*_i64(a,uint32(l)+8)=0
*_i64(a,uint32(l))=94489280513
aN=l+20
if v!=0{goto a2
}
a3:cj=0
*_u8(a,uint32(v+aN))=uint8(cj)
goto a1
a2:base.MemoryCopy(m,aN,F,v)
goto a3
U:aO=6
goto V
W:aT=0
goto Z
X:aS=aQ
goto Y
aa:cp=Fn13254(m)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=cp
Fn7462(m,g,8584089,11,b)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
goto ab
ac:aW= *_i32(a,uint32(aV))
if aW!=0{aX=aW
goto ae
}
goto ad
af:aZ= *_i32(a,uint32(j))
if aZ!=0{goto a4
}
a5:a0=0
Fn13876(m,a0,9022258,a0)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
goto b
a6:if uint32(aj)<=3{goto a7
}
a1=ak
a8:cz=Fn7461(m,j,a1,0)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
d=cz
goto ag
a4:ak= *_i32(a,uint32(aZ))
if ak!=0{goto a6
}
goto a5
a7:cx=int32(*_u8(a,uint32(aj)+uint32(_consts[35])))
cy= *_i32(a,uint32(ak+cx))
a1=cy
goto a8
ah:cC= *_i32(a,uint32(d)+32)
cD= *_i32(a,uint32(d)+12)
H=Fn15371(m,cC,cD,1)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
if H!=0{goto a9
}
cJ= *(*int32)(unsafe.Add(a,_consts[25]))
I=cJ
ba:if I==0{goto c
}
*_i32(a,uint32(b)+16)=I
cK= *_i32(a,uint32(I)+4)
if cK&64!=0{goto bb
}
a4=262
bc: *_i32(a,uint32(b)+24)=a4
cL=Fn13301(m,g,b+16)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
goto b
a9:w=Fn37997(m,H)
a=m.M
n=Fn11476(m,w,1,24)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
if n!=0{goto bd
}
be:cH= *(*int32)(unsafe.Add(a,_consts[34]))
m.T0[cH].(func(*base.Module,int32))(m,H)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
I=n
goto ba
bd: *_i32(a,uint32(n)+16)=w
*_i64(a,uint32(n)+8)=0
*_i64(a,uint32(n))=94489280513
a3=n+20
if w!=0{goto bf
}
bg:cG=0
*_u8(a,uint32(a3+w))=uint8(cG)
goto be
bf:base.MemoryCopy(m,a3,H,w)
goto bg
bb:a4=6
goto bc
g:K=x
y=J
goto k
ai:cN= *_i32(a,uint32(d)+12)
a5=J
am=cN
goto aj
aq:bd= *_i32(a,uint32(c)+4)
if bd!=3{bg=bd
goto ar
}
c0= *_i32(a,uint32(c)+40)
c1=int32(*_u8(a,uint32(c0)))
if c1==0{goto d
}
c2= *_i32(a,uint32(c)+32)
L=Fn15371(m,c2,c,1)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
if L!=0{goto bh
}
c8= *(*int32)(unsafe.Add(a,_consts[25]))
N=c8
bi:if N==0{goto c
}
*_i32(a,uint32(b)+16)=N
c9= *_i32(a,uint32(N)+4)
if c9&64!=0{goto bj
}
bf=262
bk: *_i32(a,uint32(b)+24)=bf
da=Fn13301(m,g,b+16)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
dc= *(*int32)(unsafe.Add(a,_consts[33]))
if dc==0{goto d
}
goto c
an:bb=1
goto ap
ao:an=an+1
goto am
bh:z=Fn37997(m,L)
a=m.M
o=Fn11476(m,z,1,24)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
if o!=0{goto bl
}
bm:c6= *(*int32)(unsafe.Add(a,_consts[34]))
m.T0[c6].(func(*base.Module,int32))(m,L)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
N=o
goto bi
bl: *_i32(a,uint32(o)+16)=z
*_i64(a,uint32(o)+8)=0
*_i64(a,uint32(o))=94489280513
be=o+20
if z!=0{goto bn
}
bo:c5=0
*_u8(a,uint32(z+be))=uint8(c5)
goto bm
bn:base.MemoryCopy(m,be,L,z)
goto bo
bj:bf=6
goto bk
as:if O==0{goto m
}
de= *_i32(a,uint32(O)+12)
if de!=0{goto at
}
goto m
au:bh=12
goto av
aw:P=ao+20
goto ax
ay:A=1
goto h
az:A=0
goto h
aA:A=0
goto h
aC:A=0
goto h
aD:bn=0
goto aG
aE:bm=bk
goto aF
n:dt= *_i32(a,uint32(l0-8))
h= *_i32(a,uint32(l0)+16)
du= *_i32(a,uint32(h)+24)
dv= *_i32(a,uint32(h)+16)
i=Fn11462(m,(du-int32(uint32(dv^-1)>>30)&1)<<4+120)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
bu=72
base.MemoryFill(m,i,int32(0),bu)
*_i32(a,uint32(i)+64)=dt
at=i+bu
Fn13598(m,at,h)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
bv=0
*_i32(a,uint32(at)+24)=bv
T= *_i32(a,uint32(h)+24)
if T==bv{goto o
}
au=i+104
dy=int32(*_u8(a,uint32(h)+19))
if dy&2==0{goto t
}
bw= *_i32(a,uint32(h)+216)
if bw==0{goto t
}
dz= *(*int32)(unsafe.Add(a,_consts[36]))
dA= *_i32(a,uint32(dz+bw))
bx=dA
bp:U= *_i32(a,uint32(bx))
by=U+T<<4
dB=int32(*_u8(a,uint32(h)))
if dB!=1{goto bq
}
bF=T&3
if bF!=0{goto br
}
bL=au
bM=U
bs:if uint32((T-1)&268435455)<3{goto o
}
e=bL
f=bM
bt:dU= *_i64(a,uint32(f)+8)
*_i64(a,uint32(e)+8)=dU
dV= *_i64(a,uint32(f))
*_i64(a,uint32(e))=dV
bN=24
dW= *_i64(a,uint32(f+bN))
*_i64(a,uint32(e+bN))=dW
bO=16
dX= *_i64(a,uint32(f+bO))
*_i64(a,uint32(e+bO))=dX
bP=40
dY= *_i64(a,uint32(f+bP))
*_i64(a,uint32(e+bP))=dY
bQ=32
dZ= *_i64(a,uint32(f+bQ))
*_i64(a,uint32(e+bQ))=dZ
bR=48
d0= *_i64(a,uint32(f+bR))
*_i64(a,uint32(e+bR))=d0
bS=56
d1= *_i64(a,uint32(f+bS))
*_i64(a,uint32(e+bS))=d1
bT= -64
bU=f-bT
if bU!=by{e=e-bT
f=bU
goto bt
}
o:aw= *_i32(a,uint32(l0-68))
*_i32(a,uint32(i)+4)=aw
dF= *_i32(a,uint32(aw)+20)
*_i32(a,uint32(aw)+20)=dF+1
if p==0{goto u
}
dG=int32(*_u8(a,uint32(p)+20))
if dG==0{goto u
}
dH=int32(*_u8(a,uint32(p)+4))
if dH&64==0{goto bu
}
bv: *_i32(a,uint32(i)+24)=dg
*_i32(a,uint32(i)+20)=p
u:Fn443(m,i,c,0)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
*_i32(a,uint32(b)+16)=at
bV=776
goto aQ
aJ:br=1
goto aL
aK:as=as+1
goto aI
aM:C=Fn37997(m,R)
a=m.M
q=Fn11476(m,C,1,24)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
if q!=0{goto bw
}
bx:dp= *(*int32)(unsafe.Add(a,_consts[34]))
m.T0[dp].(func(*base.Module,int32))(m,R)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
S=q
goto aN
bw: *_i32(a,uint32(q)+16)=C
*_i64(a,uint32(q)+8)=0
*_i64(a,uint32(q))=94489280513
bs=q+20
if C!=0{goto by
}
bz:do=0
*_u8(a,uint32(C+bs))=uint8(do)
goto bx
by:base.MemoryCopy(m,bs,R,C)
goto bz
aO:bt=6
goto aP
t:bx=h+32
goto bp
bq:r=au
s=U
bA:bz=4
dC= *_i32(a,uint32(s+bz))
av= *_i32(a,uint32(s))
bA=8
bB= *_i32(a,uint32(s+bA))
*_i32(a,uint32(r+bA))=bB
*_i32(a,uint32(r+bz))=dC
*_i32(a,uint32(r))=av
if bB&65280!=0{goto bB
}
bC:bC=12
dE= *_i32(a,uint32(s+bC))
*_i32(a,uint32(r+bC))=dE
bD=16
bE=s+bD
if bE!=by{r=r+bD
s=bE
goto bA
}
goto o
bB:dD= *_i32(a,uint32(av))
*_i32(a,uint32(av))=dD+1
goto bC
br:V=au
bG=bF
W=U
bD:dS= *_i64(a,uint32(W)+8)
*_i64(a,uint32(V)+8)=dS
dT= *_i64(a,uint32(W))
*_i64(a,uint32(V))=dT
bH=16
bI=V+bH
bJ=W+bH
bK=bG-1
if bK!=0{V=bI
bG=bK
W=bJ
goto bD
}
bL=bI
bM=bJ
goto bs
bu:dI= *_i32(a,uint32(p))
*_i32(a,uint32(p))=dI+1
goto bv
aR:dK=Fn13301(m,g,b+16)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
goto aS
aT:dP=Fn7461(m,j,bW,0)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
ax=dP
goto aU
}
func Fn10232(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var T,c1,c,c2,c3,bn,c4,c5,bo,bp,c6,c7,bq,c8,aw,br int32
var c9,U,da,db,ax,dc,dd,ay,de,df,az,dg,dh,bs,di,bt int32
var dj,dk,dl,bu,dm,dn,b,do,dp,bv,aA,bw,dq,bx,by,bz int32
var w,dr,aB,ds,dt,du,bA,bB,dv,r,aC,dw,bC,aD,bD,V int32
var W,bE,dx,dy,bF,aE,bG,aF,x,dz,X,f,Y,dA,dB,H int32
var dC,dD,y,dE,aG,bH,bI,bJ,bK,dF,dG,I,dH,bL,J,bM int32
var z,A,d,bN,bO,bP,aH,Z,bQ,aI,bR,aJ,aa,bS,aK,bT int32
var bU,aL,ab,bV,aM,bW,bX,g,h,l,B,dI,aN,ac,ad,aO int32
var bY,aP,bZ,b0,aQ,ae,af,aR,b1,b2,b3,aS,ag,aT,b4,aU int32
var b5,b6,aV,n,s,dJ,dK,b7,dL,dM,dN,dO,b8,ah,dP,K int32
var dQ,dR,dS,dT,dU,b9,aW,aX,dV,aY,dW,ca,o,cb,cc,cd int32
var dX,dY,ce,dZ,aZ,d0,a0,d1,d2,d3,C,d4,cf,d5,d6,d7 int32
var d8,ai,d9,t,a1,ea,cg,a2,ch,aj,ak,ci,eb,ec,cj,a3 int32
var ck,a4,L,al,i,am,ed,ee,N,ef,eg,D,eh,a5,cl,cm int32
var cn,co,ei,ej,O,ek,cp,P,cq,E,F,e,cr,cs,ct,a6 int32
var an,cu,a7,cv,a8,ao,cw,a9,cx,cy,ba,ap,cz,bb,cA,cB int32
var j,k,p,G,el,bc,aq,ar,bd,cC,be,cD,cE,bf,as,at int32
var bg,cF,cG,cH,bh,au,bi,cI,bj,cJ,cK,bk,q,u,em,en int32
var cL,cM,eo,ep,eq,er,es,v,av,et,eu,cN,ev,Q,R,ew int32
var cO,ex,S,ey,ez,eA,eB,eC,eD,eE,eF,cP,eG,eH,eI,cQ int32
var eJ,cR,cS,cT,cU,cV,cW,cX,cY int32
var cZ,eK,eL,bl,eM,c0,eN,eO,bm,eP,eQ int64
_,_,_=eE,eK,eN
T=0
c1=m.G0
c=c1-32
m.G0=c
if l0==T{goto b
}
c2= *(*int32)(unsafe.Add(a,_consts[8]))
if c2!=0{goto b
}
c3= *(*int32)(unsafe.Add(a,_consts[33]))
if c3!=0{goto b
}
bn= *_i32(a,uint32(l0)+52)
if bn!=0{goto K
}
bu=0
L:dm=int32(*_u8(a,uint32(l0)+224))
if dm==0{goto b
}
if bu!=0{goto b
}
dn= *_i32(a,uint32(l0)+4)
b=Fn10228(m,l1,l2,dn)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
dp=int32(*_u8(a,uint32(l0)+277))
if dp!=1{w=T
goto i
}
bv= *_i32(a,uint32(b)+16)
if bv==0{w=T
goto i
}
aA=b+20
bw=bv
M:dq=int32(*_u8(a,uint32(aA)))
bx=dq-9
if 23<uint32(bx){goto N
}
if int32(1)<<(uint(bx)%32)&8388611==0{goto O
}
by=1
bz=bw-by
if bz!=0{aA=aA+by
bw=bz
goto M
}
w=T
i:dr=int32(*_u8(a,uint32(l0)+276))
if dr==1{goto P
}
ah= *_i32(a,uint32(l0)+216)
dP=int32(*_u8(a,uint32(ah)+16))
if dP==7{goto Q
}
dX=int32(*_u8(a,uint32(b)+4))
if dX&64!=0{goto b
}
dY= *_i32(a,uint32(b))
ce=dY-1
*_i32(a,uint32(b))=ce
if ce==0{goto d
}
b:m.G0=c+32
return
K: *_i32(a,uint32(c)+8)=776
*_i32(a,uint32(c))=l0+288
if l1==0{goto R
}
c4= *_i32(a,uint32(l0)+4)
if l2!=0{goto S
}
c5=Fn37997(m,l1)
a=m.M
bo=c5
T:bp=Fn10228(m,l1,bo,c4)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
*_i32(a,uint32(c)+16)=bp
c7=int32(*_u8(a,uint32(bp)+4))
if c7&64!=0{goto U
}
bq=262
V:c8= *_i32(a,uint32(l0)+52)
aw=c8
br=bq
W: *_i32(a,uint32(c)+24)=br
c9=int32(*_u8(a,uint32(aw)+6))
if c9&4==0{ay=aw
goto m
}
U=Fn11446(m)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
db= *_i32(a,uint32(l0)+52)
base.MemoryCopy(m,U,db,int32(156))
ax= *_i32(a,uint32(U)+8)
dc=int32(*_u8(a,uint32(ax)+4))
if dc&64!=0{ay=U
goto m
}
dd= *_i32(a,uint32(ax))
*_i32(a,uint32(ax))=dd+1
ay=U
m:de= *_i32(a,uint32(l0)+64)
df= *_i32(a,uint32(l0)+60)
az=0
Fn12023(m,ay,de,df,az,2,c,az,az)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
dh=int32(*_u8(a,uint32(c)+25))
if dh==0{goto n
}
bs= *_i32(a,uint32(c)+16)
di= *_i32(a,uint32(bs))
bt=di-1
*_i32(a,uint32(bs))=bt
if bt!=0{goto n
}
dj= *_i32(a,uint32(c)+16)
Fn11415(m,dj)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
n:dl= *(*int32)(unsafe.Add(a,_consts[8]))
bu=base.B2i32(dl!=0)
goto L
R:aw=bn
br=2
goto W
S:bo=l2
goto T
a:return
U:bq=6
goto V
N:w=1
goto i
O:w=1
goto i
d:Fn11415(m,b)
a=m.M
eJ=m.ExcPending
if eJ!=0{goto a
}
goto b
P:aB=Fn10231(m,l0)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
if aB==0{goto X
}
bB= *_i32(a,uint32(aB))
dv= *(*int32)(unsafe.Add(a,_consts[6]))
r= *_i32(a,uint32(dv)+92)
cZ= *_i64(a,uint32(r)+8)
if cZ==0{goto Y
}
bl=cZ
Z:aC= *_i32(a,uint32(bB)+16)
dw= *_i32(a,uint32(bB)+12)
bC= *_i32(a,uint32(aC+(dw|base.I32_wrap_i64(bl))<<2))
if bC== -1{goto aa
}
aD=bC+aC
bD= *_i32(a,uint32(aD)+24)
if bD==r{aF=aD
goto o
}
V=aD
W=bD
ab:eM= *_i64(a,uint32(V)+16)
if eM!=bl{goto j
}
if W==0{goto j
}
bE= *_i32(a,uint32(W)+16)
dx= *_i32(a,uint32(r)+16)
if bE!=dx{goto j
}
dy=Fn37983(m,W+20,r+20,bE)
a=m.M
if dy==0{aF=V
goto o
}
j:bF= *_i32(a,uint32(V)+12)
if bF== -1{goto ac
}
aE=bF+aC
bG= *_i32(a,uint32(aE)+24)
if bG!=r{V=aE
W=bG
goto ab
}
aF=aE
o:x=aF
p:if x==0{goto q
}
dz=int32(*_u8(a,uint32(x)+8))
if dz!=6{goto q
}
X= *_i32(a,uint32(b)+16)
f= *_i32(a,uint32(x))
Y= *_i32(a,uint32(f)+16)
dA=int32(*_u8(a,uint32(f)+4))
if dA&64!=0{goto r
}
dB= *_i32(a,uint32(f))
if dB!=1{goto r
}
H=Fn11467(m,f,1,Y,(X+28)&-8)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
*_i64(a,uint32(H)+8)=0
*_i32(a,uint32(H)+16)=Y+X
dD= *_i32(a,uint32(H)+4)
*_i32(a,uint32(H)+4)=dD& -513
I=H
s: *_i32(a,uint32(x))=I
dH= *_i32(a,uint32(I)+16)
bL= *_i32(a,uint32(b)+16)
J=I+dH-bL
bM=20
z=J+bM
A=b+bM
d=bL+1
if(z^A)&3!=0{goto ad
}
bN=0
bO=base.B2i32(d!=bN)
if A&3==bN{goto ae
}
if d==0{goto af
}
bP=int32(*_u8(a,uint32(A)))
*_u8(a,uint32(z))=uint8(bP)
if bP==0{goto ag
}
cR=21
aH=J+cR
Z=d-1
bQ=0
aI=b+cR
if aI&3==bQ{goto t
}
if Z==0{goto t
}
bR=int32(*_u8(a,uint32(aI)))
*_u8(a,uint32(aH))=uint8(bR)
if bR==0{n=Z
s=aH
goto e
}
cS=22
aJ=J+cS
aa=d-2
bS=0
aK=b+cS
if aK&3==bS{goto u
}
if aa==0{goto u
}
bT=int32(*_u8(a,uint32(aK)))
*_u8(a,uint32(aJ))=uint8(bT)
if bT==0{n=aa
s=aJ
goto e
}
bU=3
cT=23
aL=J+cT
ab=d-bU
bV=0
aM=b+cT
if aM&bU==bV{goto v
}
if ab==0{goto v
}
bW=int32(*_u8(a,uint32(aM)))
*_u8(a,uint32(aL))=uint8(bW)
if bW==0{n=ab
s=aL
goto e
}
cU=24
bX=d-4
g=bX
h=J+cU
l=b+cU
B=base.B2i32(bX!=0)
g:if B==0{aV=h
goto w
}
dI=int32(*_u8(a,uint32(l)))
if dI==0{goto ah
}
if uint32(g)<4{ae=g
af=h
aR=l
goto x
}
aN=g
ac=h
ad=l
ai:aO= *_i32(a,uint32(ad))
bY= -2139062144
if(16843008-aO|aO)&bY!=bY{b1=aN
b2=ac
b3=ad
goto aj
}
*_i32(a,uint32(ac))=aO
aP=4
bZ=ac+aP
b0=ad+aP
aQ=aN-aP
if 3<uint32(aQ){aN=aQ
ac=bZ
ad=b0
goto ai
}
ae=aQ
af=bZ
aR=b0
x:if ae==0{aV=af
goto w
}
b1=ae
b2=af
b3=aR
aj:aS=b1
ag=b2
aT=b3
ak:b4=int32(*_u8(a,uint32(aT)))
*_u8(a,uint32(ag))=uint8(b4)
if b4==0{goto al
}
aU=1
b5=ag+aU
b6=aS-aU
if b6!=0{aS=b6
ag=b5
aT=aT+aU
goto ak
}
aV=b5
w:n=0
s=aV
e:if n!=0{goto am
}
an:dJ=int32(*_u8(a,uint32(b)+4))
if dJ&64!=0{goto b
}
dK= *_i32(a,uint32(b))
b7=dK-1
*_i32(a,uint32(b))=b7
if b7==0{goto d
}
goto b
X:dt=int32(*_u8(a,uint32(b)+4))
if dt&64!=0{goto b
}
du= *_i32(a,uint32(b))
bA=du-1
*_i32(a,uint32(b))=bA
if bA==0{goto d
}
goto b
q:if w==0{goto ao
}
ap:Fn11554(m,aB,8884994,5,b)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
goto b
Y:eK=Fn13772(m,r)
a=m.M
eL= *_i64(a,uint32(r)+8)
bl=eL
goto Z
aa:x=0
goto p
ac:x=0
goto p
r:y=Fn11465(m,1,Y,(X+28)&-8)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
aG=Y+X
*_i32(a,uint32(y)+16)=aG
*_i64(a,uint32(y))=94489280513
*_i64(a,uint32(y)+8)=0
bH= *_i32(a,uint32(f)+16)
if uint32(aG)<uint32(bH){goto aq
}
bI=bH
ar:bJ=bI+1
if bJ!=0{goto as
}
at:dF=int32(*_u8(a,uint32(f)+4))
if dF&64!=0{I=y
goto s
}
dG= *_i32(a,uint32(f))
*_i32(a,uint32(f))=dG-1
I=y
goto s
aq:bI=aG
goto ar
as:bK=20
base.MemoryCopy(m,y+bK,f+bK,bJ)
goto at
ad:ae=d
af=z
aR=A
goto x
ae:g=d
h=z
l=A
B=bO
goto g
af:g=d
h=z
l=A
B=bO
goto g
ag:n=d
s=z
goto e
t:g=Z
h=aH
l=aI
B=base.B2i32(Z!=bQ)
goto g
u:g=aa
h=aJ
l=aK
B=base.B2i32(aa!=bS)
goto g
v:g=ab
h=aL
l=aM
B=base.B2i32(ab!=bV)
goto g
ah:n=g
s=h
goto e
al:n=aS
s=ag
goto e
am:base.MemoryFill(m,s,int32(0),n)
goto an
au:dN=int32(*_u8(a,uint32(b)+4))
if dN&64!=0{goto b
}
dO= *_i32(a,uint32(b))
b8=dO-1
*_i32(a,uint32(b))=b8
if b8==0{goto d
}
goto b
ao:dL=int32(*_u8(a,uint32(l0)+277))
if dL!=0{goto au
}
goto ap
c:cM= *_i32(a,uint32(l0)+248)
if uint32(cM-1)<=254{goto av
}
if cM!=256{goto y
}
cP=0
Fn10898(m,cP,2,9040622,cP)
a=m.M
eG=m.ExcPending
if eG!=0{goto a
}
goto b
aw:dZ= *_i32(a,uint32(o))
aZ=Fn13251(m,dZ,8922776,4)
a=m.M
if aZ==0{goto c
}
d0=int32(*_u8(a,uint32(aZ)+8))
if d0!=6{goto c
}
a0= *_i32(a,uint32(aZ))
d1= *_i32(a,uint32(a0)+16)
if d1!=5{goto c
}
d2= *_i32(a,uint32(a0)+20)
d3=int32(*_u8(a,uint32(a0+24)))
if d2^1952539747|(d3^97)!=0{goto c
}
C= *_i32(a,uint32(o))
d4= *_i32(a,uint32(C))
if uint32(d4)<2{goto ax
}
cf=Fn13279(m,C)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
*_i32(a,uint32(o+8))=775
*_i32(a,uint32(o))=cf
d6=int32(*_u8(a,uint32(C)+4))
if d6&64!=0{ai=cf
goto z
}
d7= *_i32(a,uint32(C))
*_i32(a,uint32(C))=d7-1
d8= *_i32(a,uint32(o))
ai=d8
z:d9= *(*int32)(unsafe.Add(a,_consts[6]))
t= *_i32(a,uint32(d9)+92)
c0= *_i64(a,uint32(t)+8)
if c0==0{goto ay
}
bm=c0
az:a1= *_i32(a,uint32(ai)+16)
ea= *_i32(a,uint32(ai)+12)
cg= *_i32(a,uint32(a1+(ea|base.I32_wrap_i64(bm))<<2))
if cg== -1{goto aA
}
a2=cg+a1
ch= *_i32(a,uint32(a2)+24)
if ch==t{a4=a2
goto A
}
aj=a2
ak=ch
aB:eP= *_i64(a,uint32(aj)+16)
if eP!=bm{goto k
}
if ak==0{goto k
}
ci= *_i32(a,uint32(ak)+16)
eb= *_i32(a,uint32(t)+16)
if ci!=eb{goto k
}
ec=Fn37983(m,ak+20,t+20,ci)
a=m.M
if ec==0{a4=aj
goto A
}
k:cj= *_i32(a,uint32(aj)+12)
if cj== -1{goto aC
}
a3=cj+a1
ck= *_i32(a,uint32(a3)+24)
if ck!=t{aj=a3
ak=ck
goto aB
}
a4=a3
A:L=a4
B:if L==0{goto c
}
al= *_i32(a,uint32(b)+16)
i= *_i32(a,uint32(L))
am= *_i32(a,uint32(i)+16)
ed=int32(*_u8(a,uint32(i)+4))
if ed&64!=0{goto C
}
ee= *_i32(a,uint32(i))
if ee!=1{goto C
}
N=Fn11467(m,i,1,am,(al+28)&-8)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
*_i64(a,uint32(N)+8)=0
*_i32(a,uint32(N)+16)=al+am
eg= *_i32(a,uint32(N)+4)
*_i32(a,uint32(N)+4)=eg& -513
O=N
D: *_i32(a,uint32(L))=O
ek= *_i32(a,uint32(O)+16)
cp= *_i32(a,uint32(b)+16)
P=O+ek-cp
cq=20
E=P+cq
F=b+cq
e=cp+1
if(E^F)&3!=0{goto aD
}
cr=0
cs=base.B2i32(e!=cr)
if F&3==cr{goto aE
}
if e==0{goto aF
}
ct=int32(*_u8(a,uint32(F)))
*_u8(a,uint32(E))=uint8(ct)
if ct==0{goto aG
}
cV=21
a6=P+cV
an=e-1
cu=0
a7=b+cV
if a7&3==cu{goto E
}
if an==0{goto E
}
cv=int32(*_u8(a,uint32(a7)))
*_u8(a,uint32(a6))=uint8(cv)
if cv==0{q=an
u=a6
goto f
}
cW=22
a8=P+cW
ao=e-2
cw=0
a9=b+cW
if a9&3==cw{goto F
}
if ao==0{goto F
}
cx=int32(*_u8(a,uint32(a9)))
*_u8(a,uint32(a8))=uint8(cx)
if cx==0{q=ao
u=a8
goto f
}
cy=3
cX=23
ba=P+cX
ap=e-cy
cz=0
bb=b+cX
if bb&cy==cz{goto G
}
if ap==0{goto G
}
cA=int32(*_u8(a,uint32(bb)))
*_u8(a,uint32(ba))=uint8(cA)
if cA==0{q=ap
u=ba
goto f
}
cY=24
cB=e-4
j=cB
k=P+cY
p=b+cY
G=base.B2i32(cB!=0)
h:if G==0{bk=k
goto H
}
el=int32(*_u8(a,uint32(p)))
if el==0{goto aH
}
if uint32(j)<4{as=j
at=k
bg=p
goto I
}
bc=j
aq=k
ar=p
aI:bd= *_i32(a,uint32(ar))
cC= -2139062144
if(16843008-bd|bd)&cC!=cC{cF=bc
cG=aq
cH=ar
goto aJ
}
*_i32(a,uint32(aq))=bd
be=4
cD=aq+be
cE=ar+be
bf=bc-be
if 3<uint32(bf){bc=bf
aq=cD
ar=cE
goto aI
}
as=bf
at=cD
bg=cE
I:if as==0{bk=at
goto H
}
cF=as
cG=at
cH=bg
aJ:bh=cF
au=cG
bi=cH
aK:cI=int32(*_u8(a,uint32(bi)))
*_u8(a,uint32(au))=uint8(cI)
if cI==0{goto aL
}
bj=1
cJ=au+bj
cK=bh-bj
if cK!=0{bh=cK
au=cJ
bi=bi+bj
goto aK
}
bk=cJ
H:q=0
u=bk
f:if q!=0{goto aM
}
aN:em=int32(*_u8(a,uint32(b)+4))
if em&64!=0{goto b
}
en= *_i32(a,uint32(b))
cL=en-1
*_i32(a,uint32(b))=cL
if cL==0{goto d
}
goto b
Q:K= *_i32(a,uint32(ah)+8)
dQ= *_i32(a,uint32(K))
if uint32(dQ)<2{goto J
}
dR=Fn13279(m,K)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
*_i32(a,uint32(ah)+16)=775
*_i32(a,uint32(ah)+8)=dR
dT=int32(*_u8(a,uint32(K)+4))
if dT&64!=0{goto J
}
dU= *_i32(a,uint32(K))
*_i32(a,uint32(K))=dU-1
J:b9= *_i32(a,uint32(l0)+216)
aW= *_i32(a,uint32(b9)+8)
aX= *_i32(a,uint32(aW)+20)
if aX==0{goto c
}
dV= *_i32(a,uint32(aW)+8)
aY=dV<<2&16
dW= *_i32(a,uint32(aW)+16)
ca=32
o=dW+((ca-aY)*aX+aY)-ca
cb=aX
aO:cc=int32(*_u8(a,uint32(o+8)))
if cc==7{goto aw
}
if cc!=0{goto c
}
cd=cb-1
if cd!=0{o=o+(aY| -32)
cb=cd
goto aO
}
goto c
ax:ai=C
goto z
ay:eN=Fn13772(m,t)
a=m.M
eO= *_i64(a,uint32(t)+8)
bm=eO
goto az
aA:L=0
goto B
aC:L=0
goto B
C:D=Fn11465(m,1,am,(al+28)&-8)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
a5=al+am
*_i32(a,uint32(D)+16)=a5
*_i64(a,uint32(D))=94489280513
*_i64(a,uint32(D)+8)=0
cl= *_i32(a,uint32(i)+16)
if uint32(a5)<uint32(cl){goto aP
}
cm=cl
aQ:cn=cm+1
if cn!=0{goto aR
}
aS:ei=int32(*_u8(a,uint32(i)+4))
if ei&64!=0{O=D
goto D
}
ej= *_i32(a,uint32(i))
*_i32(a,uint32(i))=ej-1
O=D
goto D
aP:cm=a5
goto aQ
aR:co=20
base.MemoryCopy(m,D+co,i+co,cn)
goto aS
aD:as=e
at=E
bg=F
goto I
aE:j=e
k=E
p=F
G=cs
goto h
aF:j=e
k=E
p=F
G=cs
goto h
aG:q=e
u=E
goto f
E:j=an
k=a6
p=a7
G=base.B2i32(an!=cu)
goto h
F:j=ao
k=a8
p=a9
G=base.B2i32(ao!=cw)
goto h
G:j=ap
k=ba
p=bb
G=base.B2i32(ap!=cz)
goto h
aH:q=j
u=k
goto f
aL:q=bh
u=au
goto f
aM:base.MemoryFill(m,u,int32(0),q)
goto aN
y:eH=int32(*_u8(a,uint32(b)+4))
if eH&64!=0{goto b
}
eI= *_i32(a,uint32(b))
cQ=eI-1
*_i32(a,uint32(b))=cQ
if cQ!=0{goto b
}
goto d
av:if w==0{goto aT
}
aU:ep=Fn13254(m)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=ep
er= *_i32(a,uint32(l0)+272)
es= *_i32(a,uint32(l0)+248)
v= *_i32(a,uint32(er+es<<2-4))
av= *_i32(a,uint32(l0)+252)
if av==0{goto aV
}
cN= *_i32(a,uint32(v)+16)
if uint32(cN)<=uint32(av){goto aW
}
Q=cN-av
R=Fn11462(m,(Q+28)&-8)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
*_i32(a,uint32(R)+16)=Q
*_i64(a,uint32(R)+8)=0
*_i64(a,uint32(R))=94489280513
cO=R+20
if Q!=0{goto aX
}
aY:ex=0
*_u8(a,uint32(Q+cO))=uint8(ex)
S=R
l:Fn10229(m,l0,S)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
Fn11554(m,c,8862253,3,S)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
Fn11554(m,c,8884994,5,b)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
Fn11555(m,c,8922776,4,9142092)
a=m.M
eB=m.ExcPending
if eB!=0{goto a
}
eQ=int64(*_i32(a,uint32(l0)+248))
Fn11550(m,c,8798479,5,eQ)
a=m.M
eC=m.ExcPending
if eC!=0{goto a
}
eD= *_i32(a,uint32(b9)+8)
eE=Fn13301(m,eD,c)
a=m.M
eF=m.ExcPending
if eF!=0{goto a
}
goto b
aT:eo=int32(*_u8(a,uint32(l0)+277))
if eo!=0{goto y
}
goto aU
aV:et=int32(*_u8(a,uint32(v)+4))
if et&64==0{eu= *_i32(a,uint32(v))
*_i32(a,uint32(v))=eu+1
S=v
goto l
}
S=v
goto l
aW:ev= *(*int32)(unsafe.Add(a,_consts[25]))
S=ev
goto l
aX:base.MemoryCopy(m,cO,v+av+20,Q)
goto aY
}
func Fn11611(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var aO,d,aP,I,J,aQ,aR,aS,k,K,t,L,N,u,e,aT int32
var p,aU,aV,v,b,aW,aX,aY,aZ,f,O,a0,w,P,Q,R int32
var S,T,x,g,a1,q,y,a2,U,z,V,r,s,W,a3,a4 int32
var X,A,Y,B,h,C,Z,a5,a6,i,a7,aa,a8,ab,a9,ba int32
var bb,bc,ac,ad,ae,af,ag,bd,be,bf,bg,bh,D,ah,bi,ai int32
var bj,bk,bl,bm,bn,bo,bp,E,aj,bq,br,l,bs,bt,bu,ak int32
var bv,bw,bx,by,al,am,an,ao,ap,aq,bz,bA,bB,bC,bD,ar int32
var bE,bF,bG,as,bH,bI,bJ,bK,F,bL,bM,bN,bO,bP,bQ,bR int32
var bS,bT,bU,at,bV,c,bW,bX,au,av,bY,bZ,b0,b1,b2,aw int32
var b3,b4,ax,b5,b6,b7,b8,ay,b9,ca,n,cb,cc,cd,az,ce int32
var cf,cg,aA,aB,ch,aC,aD,j,aE,ci,cj,aF,ck,cl,aG,aH int32
var cm,o,cn,co,cp,aI,cq,cr,aJ,aK,cs,ct,cu,cv,aL,cw int32
var cx,cy,aM,cz,cA int32
var aN,cB,cC,G,cD,cE,cF,H int64
_,_,_,_=ba,bv,cs,cB
aO=m.G0
d=aO-48
m.G0=d
aP= *_i32(a,uint32(l5)+4)
I=aP&33554431
if I==0{goto h
}
J= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=J|256
if l3&128==0{goto h
}
*_i32(a,uint32(l0)+16)=J|2097408
h:aQ=int32(*_u8(a,uint32(l0)))
if aQ==1{goto r
}
k= *(*int32)(unsafe.Add(a,_consts[37]))
K= *_i32(a,uint32(k)+4)
t= *_i32(a,uint32(k))
if 40<=uint32(K-t){goto s
}
L=56
N=K-k
if uint32(N)<=uint32(L){goto t
}
u=N
u:e=Fn11462(m,u)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
*_i32(a,uint32(e)+8)=k
*(*int32)(unsafe.Add(a,_consts[37]))=e
*_i32(a,uint32(e)+4)=e+u
*_i32(a,uint32(e))=e+56
p=e+16
v:aU=int32(*_u8(a,uint32(l2)+8))
if aU!=11{b=p
goto e
}
aV= *_i32(a,uint32(l0)+16)
v=aV& -4097
*_i32(a,uint32(l0)+16)=v
if l3&16!=0{goto w
}
*_i32(a,uint32(l0)+16)=v|33554432
b=p
e:aW=int32(*_u8(a,uint32(l2)+8))
if aW!=6{goto i
}
aX= *_i32(a,uint32(l2))
aY=int32(*_u8(a,uint32(aX)+4))
if aY&64!=0{goto i
}
Fn11823(m,l2)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
i:f=l3|base.B2i32(l3&7==0)
if f&7297==129{goto x
}
O=l3&7168
if O==0{g=f
goto j
}
if I==0{goto y
}
a0=int32(*_u16(a,uint32(f&7<<1)+uint32(_consts[38])))
if uint32(O)<uint32(a0){goto z
}
w=f& -7169
P=1025
if f&P==P{goto A
}
Q=f
B:R=2050
if l3&R==R{goto C
}
S=Q
D:T=4100
if l3&T==T{goto E
}
x=S
F:g=int32(uint32(x)>>7)&32|x
j:if g&512==0{goto k
}
a1=int32(*_u8(a,uint32(l2)+8))
if a1!=0{goto k
}
*_i32(a,uint32(b))= -1
c:bN=int32(*_u8(a,uint32(l0)))
if bN!=1{c=l1
goto l
}
bO= *_i32(a,uint32(l0)+364)
bP=int32(*_u8(a,uint32(bO)+76))
if bP==1{goto G
}
at=l1
H:bV=int32(*_u8(a,uint32(l2)+9))
if bV!=0{goto I
}
c=at
l:if g&1!=0{goto J
}
if g&4!=0{goto K
}
ax=1
b5= *_i32(a,uint32(c)+16)
b6=int32(*_u8(a,uint32(l0)))
if b6==ax{goto L
}
ay=0
M:b9=Fn11836(m,9511338,ax,c+20,b5,ay)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
n=b9
f: *_i32(a,uint32(b)+8)=n
cb= *(*int32)(unsafe.Add(a,_consts[39]))
cc=m.T0[cb].(func(*base.Module,int32)int32)(m,n)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
az=0
*_i32(a,uint32(b)+36)=az
*_i32(a,uint32(b)+16)=az
*_i32(a,uint32(b)+12)=l4
*_i32(a,uint32(b)+4)=g
*_i32(a,uint32(b)+8)=cc
*_i32(a,uint32(b)+20)=l0
*_i32(a,uint32(b)+32)=b
H= *_i64(a,uint32(l5))
*_i64(a,uint32(b)+24)=H
ce=int32(*_u8(a,uint32(l0)))
if ce!=1{goto m
}
cf= *_i32(a,uint32(l0)+364)
cg=int32(*_u8(a,uint32(cf)+76))
if cg!=1{goto m
}
if base.I32_wrap_i64(int64(uint64(H)>>32))&4194304==0{goto N
}
aA=base.I32_wrap_i64(H)
aB=aA+4
ch= *_i32(a,uint32(aA))
aC=aB
aD=aB+ch<<3
O:j=aC
P:aE= *_i32(a,uint32(j)+4)
if aE&16777216!=0{goto Q
}
if aE&4194304==0{goto n
}
aG= *_i32(a,uint32(j))
aH=aG+4
cm= *_i32(a,uint32(aG))
o=aH
R:cn=int32(*_u8(a,uint32(o+7)))
if cn&1!=0{goto S
}
T:aJ=o+8
if uint32(aJ)<uint32(aH+cm<<3){o=aJ
goto R
}
n:aK=j+8
if uint32(aK)<uint32(aD){j=aK
goto P
}
m: *_i32(a,uint32(d)+40)=13
*_i32(a,uint32(d)+32)=b
cs=Fn13286(m,l0+104,c,d+32)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
m.G0=d+48
return b
r:aR=Fn11413(m,40)
a=m.M
aS=m.ExcPending
if aS==0{b=aR
goto e
}
a:return 0
s: *_i32(a,uint32(k))=t+40
p=t
goto v
t:u=L
goto u
w: *_i32(a,uint32(l0)+16)=v|67108864
b=p
goto e
I:Fn13872(m,16,9034909,0)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
z:cx=int32(*_u8(a,uint32(l0)))
cy= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(d)+20)=l1
*_i32(a,uint32(d)+16)=cy
if cx==1{goto U
}
aM=64
V:Fn13872(m,aM,8397834,d+16)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
y:cu=int32(*_u8(a,uint32(l0)))
cv= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(d)+4)=l1
*_i32(a,uint32(d))=cv
if cu==1{goto W
}
aL=64
X:Fn13872(m,aL,8920379,d)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
x:g=f|2048
goto j
A:Q=w
goto B
C:S=w
goto D
E:x=w
goto F
k:q=l0+104
aN= *_i64(a,uint32(l1)+8)
if aN==0{goto Y
}
G=aN
Z:y= *_i32(a,uint32(q)+16)
a2= *_i32(a,uint32(q)+12)
U= *_i32(a,uint32(y+(a2|base.I32_wrap_i64(G))<<2))
if U== -1{goto aa
}
z=U+y
V= *_i32(a,uint32(z)+24)
if V==l1{B=z
goto o
}
r=z
s=V
ab:cD= *_i64(a,uint32(r)+16)
if cD!=G{goto g
}
if s==0{goto g
}
W= *_i32(a,uint32(s)+16)
a3= *_i32(a,uint32(l1)+16)
if W!=a3{goto g
}
a4=Fn37983(m,s+20,l1+20,W)
a=m.M
if a4==0{B=r
goto o
}
g:X= *_i32(a,uint32(r)+12)
if X== -1{goto ac
}
A=X+y
Y= *_i32(a,uint32(A)+24)
if Y!=l1{r=A
s=Y
goto ab
}
B=A
o:h=B
p:if g&16!=0{goto ad
}
if h!=0{goto ae
}
al= *_i32(a,uint32(l0)+24)
am=1
an=al+am
*_i32(a,uint32(l0)+24)=an
ao=4
*_i32(a,uint32(b))=al<<(uint(ao)%32)+32
ap=an<<(uint(ao)%32)
aq= *_i32(a,uint32(l0)+32)
bz=int32(*_u8(a,uint32(l0)))
if bz==am{goto af
}
bC=Fn11463(m,aq,ap)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
ar=bC
ag: *_i32(a,uint32(l0)+32)=ar
bE=int32(*_u8(a,uint32(l0)))
if bE!=1{goto q
}
bF= *_i32(a,uint32(l0)+224)
bG= *_i32(a,uint32(l0)+24)
as=Fn11469(m,bF,bG<<2)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
*_i32(a,uint32(l0)+224)=as
bI= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(as+bI<<2-4))=b
q:cF= *_i64(a,uint32(l2))
bJ= *_i32(a,uint32(l0)+32)
bK= *_i32(a,uint32(b))
F=bJ+(bK-32)&-16
bL= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(F)+8)=bL
*_i64(a,uint32(F))=cF
bM=int32(*_u8(a,uint32(l2)+8))
*_i32(a,uint32(F)+12)=base.B2i32(bM==0)
goto c
Y:cB=Fn13772(m,l1)
a=m.M
cC= *_i64(a,uint32(l1)+8)
G=cC
goto Z
aa:h=0
goto p
ac:h=0
goto p
ad:if h!=0{goto ah
}
ac= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=ac
ad=1
ae=ac+ad
*_i32(a,uint32(l0)+28)=ae
af=ae<<4
ag= *_i32(a,uint32(l0)+36)
bd=int32(*_u8(a,uint32(l0)))
if bd==ad{goto ai
}
bg=Fn11463(m,ag,af)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
D=bg
aj: *_i32(a,uint32(l0)+36)=D
ah=D
ak:cE= *_i64(a,uint32(l2))
bi= *_i32(a,uint32(b))
ai=ah+bi<<4
bj= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(ai)+8)=bj
*_i64(a,uint32(ai))=cE
bk= *_i32(a,uint32(l0)+40)
if bk!=0{goto c
}
bl=int32(*_u8(a,uint32(l0)))
if bl!=1{c=l1
goto l
}
bm= *_i32(a,uint32(l0)+364)
bn=int32(*_u8(a,uint32(bm)+76))
if bn!=1{goto c
}
bo=Fn13884(m)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
*_i32(a,uint32(l0)+40)=bo
goto c
ah:C= *_i32(a,uint32(h))
Z= *_i32(a,uint32(C))
*_i32(a,uint32(b))=Z
a5= *_i32(a,uint32(l0)+36)
Fn13803(m,a5+Z<<4)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
i= *_i32(a,uint32(C)+12)
if i==0{goto b
}
a7= *_i32(a,uint32(C)+20)
if a7!=l0{goto b
}
aa= *_i32(a,uint32(i)+4)
if aa&64!=0{goto b
}
a8= *_i32(a,uint32(i))
ab=a8-1
*_i32(a,uint32(i))=ab
if ab!=0{goto b
}
if aa&128!=0{goto al
}
Fn11415(m,i)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
b:ba=Fn13309(m,q,l1)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
bc= *_i32(a,uint32(l0)+36)
ah=bc
goto ak
al:Fn38023(m,i)
a=m.M
goto b
ai:be=Fn11469(m,ag,af)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
D=be
goto aj
ae:E= *_i32(a,uint32(h))
aj= *_i32(a,uint32(E))
*_i32(a,uint32(b))=aj
bq= *_i32(a,uint32(l0)+32)
Fn13803(m,bq+(aj-32)&-16)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
l= *_i32(a,uint32(E)+12)
if l==0{goto d
}
bs= *_i32(a,uint32(E)+20)
if bs!=l0{goto d
}
bt=int32(*_u8(a,uint32(l)+4))
if bt&64!=0{goto d
}
bu= *_i32(a,uint32(l))
ak=bu-1
*_i32(a,uint32(l))=ak
if ak!=0{goto d
}
Fn38023(m,l)
a=m.M
d:bv=Fn13309(m,q,l1)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
bx= *_i32(a,uint32(l0)+224)
by= *_i32(a,uint32(b))
*_i32(a,uint32(bx+int32(uint32(by-32)>>2)&1073741820))=b
goto q
af:bA=Fn11469(m,aq,ap)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
ar=bA
goto ag
G:bQ= *(*int32)(unsafe.Add(a,_consts[39]))
bR=int32(*_u8(a,uint32(l1)+4))
if bR&64==0{goto am
}
an:bT=m.T0[bQ].(func(*base.Module,int32)int32)(m,l1)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
at=bT
goto H
am:bS= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=bS+1
goto an
J:bW=int32(*_u8(a,uint32(c)+4))
if bW&64!=0{n=c
goto f
}
bX= *_i32(a,uint32(c))
*_i32(a,uint32(c))=bX+1
n=c
goto f
K:au= *_i32(a,uint32(l0)+4)
av=20
bY= *_i32(a,uint32(au)+16)
bZ= *_i32(a,uint32(c)+16)
b0=int32(*_u8(a,uint32(l0)))
if b0==1{goto ao
}
aw=0
ap:b3=Fn11836(m,au+av,bY,c+av,bZ,aw)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
n=b3
goto f
ao:b1= *_i32(a,uint32(l0)+364)
b2=int32(*_u8(a,uint32(b1)+76))
aw=base.B2i32(b2==1)
goto ap
L:b7= *_i32(a,uint32(l0)+364)
b8=int32(*_u8(a,uint32(b7)+76))
ay=base.B2i32(b8==1)
goto M
N:aC=b+24
aD=b+32
goto O
Q:ci= *_i32(a,uint32(j))
cj= *(*int32)(unsafe.Add(a,_consts[39]))
aF=m.T0[cj].(func(*base.Module,int32)int32)(m,ci)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
Fn13886(m,aF)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
*_i32(a,uint32(j))=aF
goto n
S:co= *_i32(a,uint32(o))
cp= *(*int32)(unsafe.Add(a,_consts[39]))
aI=m.T0[cp].(func(*base.Module,int32)int32)(m,co)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
Fn13886(m,aI)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
*_i32(a,uint32(o))=aI
goto T
W:aL=16
goto X
U:aM=16
goto V
}
func Fn14191(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var aM,cx,b,aN,aO,cy,aP,aQ,cz,cA,cB,cC,aR,cD,cE,aS int32
var cF,cG,C,aT,cH,cI,cJ,o,aU,aV,aW,aX,cK,aY,aZ,ab int32
var a0,D,a1,a2,a3,a4,cL,a5,a6,a7,a8,ac,a9,ba,ad,bb int32
var bc,bd,be,bf,bg,bh,cM,cN,e,bi,cO,bj,p,ae,af,ag int32
var bk,bl,cP,bm,q,ah,ai,aj,bn,bo,bp,r,bq,br,cQ,cR int32
var ak,al,bs,bt,bu,bv,bw,s,am,an,ao,ap,cS,E,F,G int32
var H,bx,cT,cU,by,cV,I,J,K,L,N,f,g,cW,bz,cX int32
var cY,cZ,d,c0,c1,O,P,bA,bB,bC,bD,c2,c3,aq,bE,bF int32
var c4,c5,c6,ar,bG,bH,c7,bI,bJ,as,c,c8,bK,c9,da,db int32
var bL,dc,dd,h,i,de,df,Q,R,bM,bN,bO,bP,dg,dh,at int32
var bQ,bR,di,dj,dk,au,bS,bT,dl,t,dm,bU,dn,S,T,do int32
var dp,dq,dr,ds,dt,du,dv int32
var bV,dw,bW,dx,j,bX,dy,bY,dz,U,bZ,av,V,aw,b0,u int64
var b1,W,b2,b3,b4,ax,ay,b5,b6,b7,az,v,dA,dB,aA,aB int64
var b8,b9,aC,X,aD,aE,aF,k,aG,l,aH,Y,aI,Z,aJ,ca int64
var aK,dC,w,x,y,aL,cb,cc,z,A,n,B,dD,dE,dF,dG int64
var dH,dI,dJ,dK,dL,dM,dN,dO,dP,dQ,dR,dS,dT,dU,cd,dV int64
var dW,dX,dY,ce,cf,cg,ch,ci,cj,ck,aa,cl,cm,cn,co,cp int64
var dZ,d0,d1,d2,cq,cr,cs,ct,cu,cv,cw,d3,d4,d5,d6,d7 int64
var d8,d9,ea int64
aM=0
cx=m.G0
b=cx-144
m.G0=b
aN= *_i32(a,uint32(l2))
if 76695842<=aN{goto b
}
aO=Fn31610(m,b+116,aN+1)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
if aO!=0{goto p
}
aP= *_i32(a,uint32(l3))
if 76695842<=aP{goto b
}
aQ=Fn31610(m,b+100,aP+1)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
if aQ!=0{goto q
}
Fn14153(m,b+84,b+68)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
Fn14153(m,b+52,b+36)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
aR=Fn31601(m,l2,b+116)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
if aR!=0{goto r
}
aS=Fn31601(m,l3,b+100)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
if aS!=0{goto s
}
C=0
*_i32(a,uint32(b)+124)=C
*_i32(a,uint32(b)+108)=C
*_i32(a,uint32(b)+140)=C
*_i64(a,uint32(b)+132)=1
*_i32(a,uint32(b)+8)=C
*_i64(a,uint32(b))=12884901889
*_i32(a,uint32(b)+12)=b+132
aT=Fn31601(m,b,b+84)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
if aT!=0{goto t
}
cJ= *_i32(a,uint32(b)+100)
if cJ!=0{goto u
}
bU=aM
v:if l1!=0{dn= *_i32(a,uint32(b)+84)
*_i32(a,uint32(b)+92)=bU&base.B2i32(dn!=0)
S=b+84
d3= *_i64(a,uint32(l1)+8)
d4= *_i64(a,uint32(S)+8)
*_i64(a,uint32(l1)+8)=d4
d5= *_i64(a,uint32(l1))
d6= *_i64(a,uint32(S))
*_i64(a,uint32(l1))=d6
*_i64(a,uint32(S))=d5
*_i64(a,uint32(S)+8)=d3
}
w:T=b+116
d7= *_i64(a,uint32(l0)+8)
d8= *_i64(a,uint32(T)+8)
*_i64(a,uint32(l0)+8)=d8
d9= *_i64(a,uint32(l0))
ea= *_i64(a,uint32(T))
*_i64(a,uint32(l0))=ea
*_i64(a,uint32(T))=d9
*_i64(a,uint32(T)+8)=d7
Fn31597(m,b+116)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
Fn31597(m,b+100)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
Fn31597(m,b+84)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
Fn31597(m,b+68)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
Fn31597(m,b+52)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
Fn31597(m,b+36)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
m.G0=b+144
return
b:Fn14151(m)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
x:Fn14149(m,9722699)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
a:return
p:if aO== -2{goto x
}
goto b
q:if aQ!= -2{goto b
}
Fn14149(m,9722699)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
r:if aR!= -2{goto b
}
Fn14149(m,9722699)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
s:if aS!= -2{goto b
}
Fn14149(m,9722699)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
t:if aT!= -2{goto b
}
Fn14149(m,9722699)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
u:o=aM
y:aU=b+116
aV= *_i32(a,uint32(aU))
if aV==0{goto z
}
aW=aV-1
aX=aW*28
cK= *_i32(a,uint32(aU)+12)
aY= *_i32(a,uint32(cK+aW<<2))
if aY!=0{goto A
}
aZ=aX
B:ab=aZ
C:if ab<=62{goto D
}
a0=ab
E:D=a0-62
if l1!=0{goto e
}
if D!=0{goto e
}
a1=b+100
a2= *_i32(a,uint32(a1))
if a2==0{goto F
}
a3=a2-1
a4=a3*28
cL= *_i32(a,uint32(a1)+12)
a5= *_i32(a,uint32(cL+a3<<2))
if a5!=0{goto G
}
a6=a4
H:a7=a6
I:if 62<a7{goto e
}
a8= *_i32(a,uint32(b)+116)
if a8<=0{j=0
goto f
}
ac= *_i32(a,uint32(b)+128)
bV=int64(*_u32(a,uint32(ac)))
a9=a8-1
if a9==0{j=bV
goto f
}
dw=int64(*_u32(a,uint32(ac)+4))
bW=dw<<28|bV
if a9==1{j=bW
goto f
}
dx=int64(*_u32(a,uint32(ac)+8))
j=dx<<56|bW
f:ba= *_i32(a,uint32(b)+100)
if ba<=0{goto J
}
ad= *_i32(a,uint32(b)+112)
bX=int64(*_u32(a,uint32(ad)))
bb=ba-1
if bb==0{U=bX
goto h
}
dy=int64(*_u32(a,uint32(ad)+4))
bY=dy<<28|bX
if bb==1{U=bY
goto h
}
dz=int64(*_u32(a,uint32(ad)+8))
U=dz<<56|bY
h:if U==0{goto K
}
av=j
aw=U
bZ=av
V=aw
L:b0=base.I64_rem_u_s(bZ,V)
if b0!=0{av=V
aw=b0
bZ=av
V=aw
goto L
}
u=V
i: *_i64(a,uint32(b)+4)=3
bc=268435455
bd=base.I32_wrap_i64(u)&bc
*_i32(a,uint32(b)+132)=bd
be=base.I32_wrap_i64(int64(uint64(u)>>28))&bc
*_i32(a,uint32(b)+136)=be
b1=int64(uint64(u)>>56)
*_u32(a,uint32(b)+140)=uint32(b1)
if be!=0{goto M
}
bf=base.B2i32(bd!=0)
N:if b1==0{goto O
}
bg=3
P: *_i32(a,uint32(b))=bg
*_i32(a,uint32(b)+12)=b+132
bh=Fn31601(m,b,b+116)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
if bh==0{goto w
}
if bh!= -2{goto b
}
Fn14149(m,9722699)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
Q:bU=t
goto v
z:ab=0
goto C
A:aZ=aX-base.I32_clz(aY)+32
goto B
D:a0=62
goto E
e:W=0
e=base.I32_div_u_s(D,int32(28))
bi= *_i32(a,uint32(b)+116)
if bi<=e{ay=W
goto j
}
cO= *_i32(a,uint32(b)+128)
bj=base.I32_rem_u_s(D,int32(28))
p=0-bj
ae=cO+e<<2
b2=W
af=e+1
ag=bj
R:b3=int64(*_u32(a,uint32(ae)))
if p<0{goto S
}
b4=b3<<(uint(base.I64_extend_i32_u(p))%64)
T:ax=b4|b2
if 35<p{ay=ax
goto j
}
bk=28
if af<bi{p=p+bk
ae=ae+4
b2=ax
af=af+1
ag=ag-bk
goto R
}
ay=ax
j:bl= *_i32(a,uint32(b)+100)
if bl<=e{v=W
goto k
}
cP= *_i32(a,uint32(b)+112)
bm=D-e*28
q=0-bm
ah=cP+e<<2
ai=e+1
b5=W
aj=bm
U:b6=int64(*_u32(a,uint32(ah)))
if q<0{goto V
}
b7=b6<<(uint(base.I64_extend_i32_u(q))%64)
W:az=b7|b5
if 35<q{v=az
goto k
}
bn=28
if ai<bl{q=q+bn
ah=ah+4
ai=ai+1
b5=az
aj=aj-bn
goto U
}
v=az
k:dA= *(*int64)(unsafe.Add(a,_consts[40]))
*_i64(a,uint32(b)+8)=dA
dB= *(*int64)(unsafe.Add(a,_consts[41]))
*_i64(a,uint32(b))=dB
bo=b+116
bp=b+100
r= *_i32(a,uint32(bo))
bq= *_i32(a,uint32(bp))
if bq<r{goto X
}
if r<bq{goto Y
}
if 0<r{goto Z
}
aa:s=0
c:if s!= -1{goto ab
}
aA=0
ac:if aA<=0{goto ad
}
aB=1
b8=0
an=0
aC=aA+aB
aD=ay
aF=v
aG=b8
aH=aB
aI=b8
aJ=aB
aK=v
am=an
b9=aC
X=aD
aE=aF
k=aG
l=aH
Y=aI
Z=aJ
ca=aK
ae:dC=base.I64_div_s(X+Y,b9)
w=base.I64_div_s(X+Z,ca)
if 268435455<w{goto d
}
if w!=dC{goto d
}
x=Z-w*k
if uint64(x-268435456)<18446744073172680705{goto d
}
y=Y-w*l
if uint64(y-268435456)<18446744073172680705{goto d
}
ao=am^1
aL=X-w*aE
cb=x+aL
if cb<=0{goto af
}
cc=aL+y
if 0<cc{an=ao
aC=cc
aD=aE
aF=aL
aG=x
aH=y
aI=l
aJ=k
aK=cb
am=an
b9=aC
X=aD
aE=aF
k=aG
l=aH
Y=aI
Z=aJ
ca=aK
goto ae
}
ap=ao
z=x
A=y
n=l
B=k
l: *_i64(a,uint32(b)+24)=A
*_i64(a,uint32(b)+16)=z
*_i64(a,uint32(b))=B
*_i64(a,uint32(b)+8)=n
if n!=0{goto ag
}
ah:Fn14154(m,b+52,b+36,b+116,b+100)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
E=b+116
F=b+100
dD= *_i64(a,uint32(E)+8)
dE= *_i64(a,uint32(F)+8)
*_i64(a,uint32(E)+8)=dE
dF= *_i64(a,uint32(E))
dG= *_i64(a,uint32(F))
*_i64(a,uint32(E))=dG
*_i64(a,uint32(F))=dF
*_i64(a,uint32(F)+8)=dD
G=b+100
H=b+36
dH= *_i64(a,uint32(G)+8)
dI= *_i64(a,uint32(H)+8)
*_i64(a,uint32(G)+8)=dI
dJ= *_i64(a,uint32(G))
dK= *_i64(a,uint32(H))
*_i64(a,uint32(G))=dK
*_i64(a,uint32(H))=dJ
*_i64(a,uint32(H)+8)=dH
if l1==0{t=o
goto g
}
dL=int64(*_i32(a,uint32(b)+68))
dM=int64(*_i32(a,uint32(b)+52))
if 76695843<=dL+dM{goto b
}
bx=Fn31618(m,b+52,b+68,b+36)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
if bx!=0{goto ai
}
by=b+36
Fn14156(m,by,by,b+84)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
I=b+84
J=b+68
dN= *_i64(a,uint32(I)+8)
dO= *_i64(a,uint32(J)+8)
*_i64(a,uint32(I)+8)=dO
dP= *_i64(a,uint32(I))
dQ= *_i64(a,uint32(J))
*_i64(a,uint32(I))=dQ
*_i64(a,uint32(J))=dP
*_i64(a,uint32(J)+8)=dN
K=b+68
L=b+36
dR= *_i64(a,uint32(K)+8)
dS= *_i64(a,uint32(L)+8)
*_i64(a,uint32(K)+8)=dS
dT= *_i64(a,uint32(K))
dU= *_i64(a,uint32(L))
*_i64(a,uint32(K))=dU
*_i64(a,uint32(L))=dT
*_i64(a,uint32(L)+8)=dR
t=o^1
g:dm= *_i32(a,uint32(b)+100)
if dm!=0{o=t
goto y
}
goto Q
F:a7=0
goto I
G:a6=a4-base.I32_clz(a5)+32
goto H
J:u=j
goto i
K:u=j
goto i
M:bf=2
goto N
O:bg=bf
goto P
S:b4=int64(uint64(b3)>>(uint(base.I64_extend_i32_u(ag))%64))
goto T
V:b7=int64(uint64(b6)>>(uint(base.I64_extend_i32_u(aj))%64))
goto W
ag:N= *_i32(a,uint32(b)+116)
if 76695843<=N{goto b
}
f=b+116
g=b+100
cW= *_i32(a,uint32(b)+104)
if cW<N{goto aj
}
d=N
ak:cd=0
if 0<d{goto al
}
am:c2= *_i32(a,uint32(f))
if d<c2{goto an
}
ao: *_i32(a,uint32(f)+8)=0
*_i32(a,uint32(f))=d
Fn31596(m,f)
a=m.M
c5= *_i32(a,uint32(g))
if d<c5{goto ap
}
aq: *_i32(a,uint32(g)+8)=0
*_i32(a,uint32(g))=d
Fn31596(m,g)
a=m.M
if l1==0{t=o
goto g
}
aa=63
cl=A>>(uint(aa)%64)
*_i64(a,uint32(b)+24)=A^cl-cl
cm=z>>(uint(aa)%64)
*_i64(a,uint32(b)+16)=z^cm-cm
cn=n>>(uint(aa)%64)
*_i64(a,uint32(b)+8)=n^cn-cn
co=B>>(uint(aa)%64)
*_i64(a,uint32(b))=B^co-co
bI= *_i32(a,uint32(b)+84)
bJ= *_i32(a,uint32(b)+68)
if bJ<bI{goto ar
}
as=bJ
as:if 76695841<=as{goto b
}
c=as+2
c8= *_i32(a,uint32(b)+88)
if c<=c8{goto m
}
bK=Fn31607(m,b+84,c)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
if bK==0{goto m
}
if bK!= -2{goto b
}
Fn14149(m,9722699)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
X:s=1
goto c
Y:s= -1
goto c
Z:br=r<<2-4
cQ= *_i32(a,uint32(bo)+12)
cR= *_i32(a,uint32(bp)+12)
ak=br+cQ
al=cR+br
bs=r
at:bt= *_i32(a,uint32(ak))
bu= *_i32(a,uint32(al))
if uint32(bu)<uint32(bt){goto au
}
if uint32(bt)<uint32(bu){goto av
}
bv=4
bw=bs-1
if bw!=0{ak=ak-bv
al=al-bv
bs=bw
goto at
}
goto aa
au:s=1
goto c
av:s= -1
goto c
ab:aA=v
goto ac
ad: *_i64(a,uint32(b)+16)=0
goto ah
aw:ap=am
z=k
A=l
n=Y
B=Z
goto l
d:goto aw
af:ap=ao
z=x
A=y
n=l
B=k
goto l
ai:if bx!= -2{goto b
}
Fn14149(m,9722699)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
aj:bz=Fn31607(m,b+100,N)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
if bz==0{cZ= *_i32(a,uint32(b)+116)
d=cZ
goto ak
}
if bz!= -2{goto b
}
Fn14149(m,9722699)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
al:dV= *_i64(a,uint32(b)+24)
dW= *_i64(a,uint32(b)+16)
dX= *_i64(a,uint32(b)+8)
dY= *_i64(a,uint32(b))
c0= *_i32(a,uint32(g)+12)
c1= *_i32(a,uint32(f)+12)
O=c0
P=c1
ce=cd
bA=d
cf=cd
ax:cg=int64(*_u32(a,uint32(P)))
ch=int64(*_u32(a,uint32(O)))
ci=dY*cg+ce+dX*ch
bB=268435455
*_i32(a,uint32(P))=base.I32_wrap_i64(ci)&bB
cj=dW*cg+cf+ch*dV
*_i32(a,uint32(O))=base.I32_wrap_i64(cj)&bB
ck=28
bC=4
bD=bA-1
if bD!=0{O=O+bC
P=P+bC
ce=ci>>(uint(ck)%64)
bA=bD
cf=cj>>(uint(ck)%64)
goto ax
}
goto am
an:c3= *_i32(a,uint32(f)+12)
aq=c3+d<<2
bE=d
ay: *_i32(a,uint32(aq))=0
bF=bE+1
c4= *_i32(a,uint32(f))
if bF<c4{aq=aq+4
bE=bF
goto ay
}
goto ao
ap:c6= *_i32(a,uint32(g)+12)
ar=c6+d<<2
bG=d
az: *_i32(a,uint32(ar))=0
bH=bG+1
c7= *_i32(a,uint32(g))
if bH<c7{ar=ar+4
bG=bH
goto az
}
goto aq
ar:as=bI
goto as
m:db= *_i32(a,uint32(b)+72)
if c<=db{goto n
}
bL=Fn31607(m,b+68,c)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
if bL==0{goto n
}
if bL!= -2{goto b
}
Fn14149(m,9722699)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
n:h=b+84
i=b+68
cp=0
if 0<c{goto aA
}
aB:dg= *_i32(a,uint32(h))
if c<dg{goto aC
}
aD: *_i32(a,uint32(h)+8)=0
*_i32(a,uint32(h))=c
Fn31596(m,h)
a=m.M
dj= *_i32(a,uint32(i))
if c<dj{goto aE
}
o: *_i32(a,uint32(i)+8)=0
*_i32(a,uint32(i))=c
Fn31596(m,i)
a=m.M
t=ap^o
goto g
aA:dZ= *_i64(a,uint32(b)+24)
d0= *_i64(a,uint32(b)+16)
d1= *_i64(a,uint32(b)+8)
d2= *_i64(a,uint32(b))
de= *_i32(a,uint32(i)+12)
df= *_i32(a,uint32(h)+12)
Q=de
R=df
cq=cp
bM=c
cr=cp
aF:cs=int64(*_u32(a,uint32(R)))
ct=int64(*_u32(a,uint32(Q)))
cu=d2*cs+cq+d1*ct
bN=268435455
*_i32(a,uint32(R))=base.I32_wrap_i64(cu)&bN
cv=d0*cs+cr+ct*dZ
*_i32(a,uint32(Q))=base.I32_wrap_i64(cv)&bN
cw=28
bO=4
bP=bM-1
if bP!=0{Q=Q+bO
R=R+bO
cq=cu>>(uint(cw)%64)
bM=bP
cr=cv>>(uint(cw)%64)
goto aF
}
goto aB
aC:dh= *_i32(a,uint32(h)+12)
at=dh+c<<2
bQ=c
aG: *_i32(a,uint32(at))=0
bR=bQ+1
di= *_i32(a,uint32(h))
if bR<di{at=at+4
bQ=bR
goto aG
}
goto aD
aE:dk= *_i32(a,uint32(i)+12)
au=dk+c<<2
bS=c
aH: *_i32(a,uint32(au))=0
bT=bS+1
dl= *_i32(a,uint32(i))
if bT<dl{au=au+4
bS=bT
goto aH
}
goto o
goto o
}
func Fn16189(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,ao,ap,aq,l,z,k,A,n,u,B,C,ar,v,as,D int32
var E,F,f,G,at,H,I,d,J,K,L,w,au,av,x,N int32
var O,aw,ax,P,ay,az,aA,aB,aC,aD,o,Q,R,S,aE,T int32
var U,aF,V,aG,y,W,aH,aI,p,X,Y,Z,aJ,aa,ab,aK int32
var q,r,aL,ac,s,ad,ae,af,ag,t,ah,ai,aj,ak,b,aM int32
var aN,aO,aP,h int32
var e,c,i,g,al,am,an float64
j=0
ao=m.G0
ap=m.G4
if ao-ap<65536{goto n
}
aq=m.G0
l=aq-16
m.G0=l
if l0==0{h=j
goto c
}
z= *_i32(a,uint32(l0)+12)
if z==0{h=j
goto c
}
k= *_i32(a,uint32(l0)+20)
if k<=0{w=j
goto d
}
A=1
n=k-A
*_i32(a,uint32(l0)+20)=n
u= *_i32(a,uint32(l0)+28)
if k==A{goto o
}
v=2
as= *_i32(a,uint32(u+k<<(uint(v)%32)-8))
*_i32(a,uint32(l0)+16)=as
D=k-v
*_i32(a,uint32(l0)+20)=D
E=n<<(uint(v)%32)
F=u+E
f= *_i32(a,uint32(F))
*_i32(a,uint32(F))=0
G= *_i32(a,uint32(l0)+28)
if n!=1{goto p
}
H=j
q: *_i32(a,uint32(l0)+16)=H
I=G+D<<2
d= *_i32(a,uint32(I))
J=0
*_i32(a,uint32(I))=J
if f!=0{goto r
}
K=J
s:if K!=0{goto t
}
if d!=0{goto u
}
L=f
v:w=L
d:Fn16146(m,z,w)
a=m.M
au=m.ExcPending
if au!=0{goto b
}
*_i32(a,uint32(l))=9007568
Fn16140(m,l0,10,9742251,l)
a=m.M
av=m.ExcPending
if av!=0{goto b
}
h=j
c:m.G0=l+16
return h
n:base.Wasm_trap_unreachable()
for{}
t:x= *_i32(a,uint32(f))
switch x-1{case 0,8:goto e
default:}
N= *_i32(a,uint32(d))
switch N-1{case 0,8:goto w
default:case 2:y=d
W=x
goto x
}
Fn16145(m,l0,d)
a=m.M
aC=m.ExcPending
if aC!=0{goto b
}
Fn16188(m,l0,1)
a=m.M
aD=m.ExcPending
if aD!=0{goto b
}
o= *_i32(a,uint32(l0)+20)
if o<=0{goto y
}
Q=1
R=o-Q
*_i32(a,uint32(l0)+20)=R
S= *_i32(a,uint32(l0)+28)
if o!=Q{goto z
}
T=0
A: *_i32(a,uint32(l0)+16)=T
U=S+R<<2
aF= *_i32(a,uint32(U))
*_i32(a,uint32(U))=0
V=aF
B:aG= *_i32(a,uint32(f))
y=V
W=aG
x:if W==3{q=f
goto f
}
Fn16145(m,l0,f)
a=m.M
aH=m.ExcPending
if aH!=0{goto b
}
Fn16188(m,l0,1)
a=m.M
aI=m.ExcPending
if aI!=0{goto b
}
p= *_i32(a,uint32(l0)+20)
if p<=0{goto C
}
X=1
Y=p-X
*_i32(a,uint32(l0)+20)=Y
Z= *_i32(a,uint32(l0)+28)
if p!=X{goto D
}
aa=0
E: *_i32(a,uint32(l0)+16)=aa
ab=Z+Y<<2
aK= *_i32(a,uint32(ab))
*_i32(a,uint32(ab))=0
q=aK
f:r=0
aL= *_i32(a,uint32(l0)+8)
if aL!=0{b=r
goto a
}
e= *_f64(a,uint32(y)+16)
if base.F64_ne(e,e)!=0{b=r
goto a
}
c= *_f64(a,uint32(q)+16)
if base.F64_ne(c,c)!=0{b=r
goto a
}
i=base.F64_abs(c)
if base.F64_gt(e,float64(0))!=0{goto F
}
ac= -1
G:g=base.F64_abs(e)
if base.F64_eq(g,math.Float64frombits(uint64(0x7ff0000000000000)))!=0{goto H
}
s=0
I:if l1==0{goto g
}
if l2==0{goto g
}
ad=base.F64_ne(i,math.Float64frombits(uint64(0x7ff0000000000000)))
if s!= -1{goto h
}
if base.F64_gt(c,float64(0))|ad==0{goto h
}
b=1
a:aM= *_i32(a,uint32(l0)+12)
Fn16146(m,aM,y)
a=m.M
aN=m.ExcPending
if aN!=0{goto b
}
aO= *_i32(a,uint32(l0)+12)
Fn16146(m,aO,q)
a=m.M
aP=m.ExcPending
if aP!=0{goto b
}
h=b
goto c
o:B=0
*_i32(a,uint32(l0)+16)=B
C=u+n<<2
ar= *_i32(a,uint32(C))
*_i32(a,uint32(C))=B
w=ar
goto d
p:at= *_i32(a,uint32(G+E-8))
H=at
goto q
r:K=d
goto s
u:L=d
goto v
b:return 0
i:switch P-1{case 0,8:goto J
default:}
aA=Fn16191(m,l0,base.B2i32(l1==0),l2,f,d)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
h=aA
goto c
e:O= *_i32(a,uint32(d))
switch O-1{case 0,8:goto K
default:P=O
goto i
}
w:if x!=1{P=N
goto i
}
goto e
K:aw=Fn16190(m,l0,l1,l2,d,f)
a=m.M
ax=m.ExcPending
if ax!=0{goto b
}
h=aw
goto c
J:ay=Fn16191(m,l0,l1,l2,d,f)
a=m.M
az=m.ExcPending
if az!=0{goto b
}
h=ay
goto c
y:V=0
goto B
z:aE= *_i32(a,uint32(S+o<<2-8))
T=aE
goto A
C:q=0
goto f
D:aJ= *_i32(a,uint32(Z+p<<2-8))
aa=aJ
goto E
F:ac=1
goto G
H:s=ac
goto I
g:if l1==0{goto j
}
if l2!=0{goto j
}
af=1
if s== -1{b=af
goto a
}
if base.F64_eq(i,math.Float64frombits(uint64(0x7ff0000000000000)))&base.F64_gt(c,float64(0))!=0{b=af
goto a
}
al=math.Float64frombits(uint64(0x7ff0000000000000))
b=base.F64_ne(i,al)&base.F64_ne(g,al)&base.F64_ge(c,e)
goto a
h:ae=1
if s==ae{goto k
}
if base.F64_gt(c,float64(0))==0{goto k
}
if base.F64_eq(i,math.Float64frombits(uint64(0x7ff0000000000000)))!=0{b=ae
goto a
}
k:b=base.F64_gt(c,e)&ad&base.F64_ne(g,math.Float64frombits(uint64(0x7ff0000000000000)))
goto a
j:if base.F64_gt(c,float64(0))!=0{goto L
}
ag= -1
M:if base.F64_eq(i,math.Float64frombits(uint64(0x7ff0000000000000)))!=0{goto N
}
t=0
O:if l1!=0{goto l
}
if l2==0{goto l
}
ah=1
ai=base.F64_gt(e,float64(0))
if ai==0{goto m
}
if t==1{goto m
}
if base.F64_eq(g,math.Float64frombits(uint64(0x7ff0000000000000)))!=0{b=ah
goto a
}
m:aj= -1
if base.B2i32((ai^aj)&base.F64_eq(g,math.Float64frombits(uint64(0x7ff0000000000000)))==0)&base.B2i32(t==aj)!=0{b=ah
goto a
}
am=math.Float64frombits(uint64(0x7ff0000000000000))
b=base.F64_ne(i,am)&base.F64_ne(g,am)&base.F64_lt(c,e)
goto a
L:ag=1
goto M
N:t=ag
goto O
l:if l1|l2!=0{goto P
}
ak=1
if base.F64_eq(g,math.Float64frombits(uint64(0x7ff0000000000000)))&base.F64_gt(e,float64(0))!=0{b=ak
goto a
}
if t== -1{b=ak
goto a
}
an=math.Float64frombits(uint64(0x7ff0000000000000))
b=base.F64_ne(i,an)&base.F64_ne(g,an)&base.F64_le(c,e)
goto a
P:b=r
goto a
}
func Fn16191(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,v,d,k,w,x,y,z,A,e,B,l,q,C,D,n int32
var E,F,G,H,I,J,r,K,L,N,O,P,Q,f,R,S int32
var T,s,U,g,V,W,X,Y,Z,aa,ab,ac,ad,ae,h,af int32
var o,t,ag,ah,p,ai,aj,ak,al,am,an,ao,ap,aq,ar,as int32
var i,at,au,av,u,aw,j,ax,ay,az,aA,aB,aC,aD,aE,aF int32
var aG,aH,aI,aJ,aK,c int32
b=0
v=m.G0
d=v-16
m.G0=d
k= *_i32(a,uint32(l3))
switch k-1{case 0,8:goto g
default:c=b
}
b:m.G0=d+16
return c
g:w= *_i32(a,uint32(l4))
switch w-1{case 0,8:goto h
case 1:goto i
case 2:goto j
case 3:goto k
default:}
aG= *_i32(a,uint32(l0)+12)
Fn16146(m,aG,l3)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
aI= *_i32(a,uint32(l0)+12)
Fn16146(m,aI,l4)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
*_i32(a,uint32(d))=8922361
Fn16140(m,l0,11,9742251,d)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
c=b
goto b
i:Fn16145(m,l0,l3)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
Fn16193(m,l0,1)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
Fn16145(m,l0,l4)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aE=Fn16189(m,l0,l1,l2)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
c=aE
goto b
k:switch k-1{case 0,8:goto l
default:}
ab= *_i32(a,uint32(l0)+12)
Fn16146(m,ab,l3)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *_i32(a,uint32(l0)+12)
Fn16146(m,ad,l4)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
c=b
goto b
h:Z=Fn16190(m,l0,l1,l2,l3,l4)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
c=Z
goto b
j:switch k-1{case 0,8:goto m
default:}
x= *_i32(a,uint32(l0)+12)
Fn16146(m,x,l3)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(l0)+12)
Fn16146(m,z,l4)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
c=b
goto b
m:e= *_i32(a,uint32(l3)+4)
if e==0{g=b
goto c
}
B= *_i32(a,uint32(e))
if B<=0{g=b
goto c
}
l=0
q=b
n:C= *_i32(a,uint32(e)+8)
D= *_i32(a,uint32(C+l))
n=Fn15408(m,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if n!=0{goto o
}
*_i32(a,uint32(l0)+8)=15
f= *_i32(a,uint32(l0)+12)
if f==0{goto e
}
R= *_i32(a,uint32(f)+132)
S= *_i32(a,uint32(f)+128)
Fn15147(m,R,0,S,12,f+136)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
e:s=q+1
U= *_i32(a,uint32(e))
if s<U{l=l+4
q=s
goto n
}
g=0
c:V= *_i32(a,uint32(l0)+12)
Fn16146(m,V,l3)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *_i32(a,uint32(l0)+12)
Fn16146(m,X,l4)
a=m.M
Y=m.ExcPending
if Y==0{c=g
goto b
}
a:return 0
o:F=Fn16187(m,l0,n)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn16145(m,l0,F)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *(*int32)(unsafe.Add(a,_consts[34]))
m.T0[I].(func(*base.Module,int32))(m,n)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
r=1
Fn16188(m,l0,r)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L=Fn16192(m,l0,l4)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn16145(m,l0,L)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P=Fn16189(m,l0,l1,l2)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P==0{goto e
}
g=r
goto c
l:h= *_i32(a,uint32(l3)+4)
if h==0{j=b
goto d
}
af= *_i32(a,uint32(h))
if af<=0{j=b
goto d
}
o=b
t=b
p:ag= *_i32(a,uint32(h)+8)
ah= *_i32(a,uint32(ag+o))
p=Fn15408(m,ah)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if p!=0{goto q
}
*_i32(a,uint32(l0)+8)=15
i= *_i32(a,uint32(l0)+12)
if i==0{goto f
}
at= *_i32(a,uint32(i)+132)
au= *_i32(a,uint32(i)+128)
Fn15147(m,at,0,au,12,i+136)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
f:u=t+1
aw= *_i32(a,uint32(h))
if u<aw{o=o+4
t=u
goto p
}
j=0
d:ax= *_i32(a,uint32(l0)+12)
Fn16146(m,ax,l3)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az= *_i32(a,uint32(l0)+12)
Fn16146(m,az,l4)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
c=j
goto b
q:aj=Fn16187(m,l0,p)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
Fn16145(m,l0,aj)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am= *(*int32)(unsafe.Add(a,_consts[34]))
m.T0[am].(func(*base.Module,int32))(m,p)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao=Fn16192(m,l0,l4)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
Fn16145(m,l0,ao)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar=Fn16189(m,l0,l1,l2)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar==0{goto f
}
j=1
goto d
}
func Fn16753(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,a0,a1,a2,f,u,a3,a4,N,O,a5,a6,P,a7,v,Q int32
var a8,a9,ba,R,bb,bc,bd,S,o,T,U,h,V,W,be,p int32
var X,bf,Y,bg,Z,bh,aa,ab,ac,q,ad,bi,ae,bj,bk,c int32
var w,bl,x,af,y,r,bm,b,i,z,ag,bn,bo,A,ah,ai int32
var s,j,aj,B,ak,bp,bq,C,g,br,bs,bt,D,bu,bv,al int32
var bw,am,bx,E,an,ao,ap,F,G,by,aq,bz,bA,ar,bB,bC int32
var bD,bE,bF,as,bG,bH,at,au,bI,bJ,av,bK,bL,bM,bN,aw int32
var bO,bP,ax,bQ,bR,bS,bT,ay,bU,bV,bW,bX,bY,az,bZ,b0 int32
var b1,b2,b3,b4,b5,aA,b6,aB,aC,b7,b8,b9,ca,cb,cc,cd int32
var aD,ce,aE,cf,cg,ch,ci,cj,aF,aG,ck,cl,cm,aH,cn,H int32
var I,aI,aJ,aK,k,t,l,co,aL,cp,cq,J,aM,K,n,aN int32
var L,aO,aP,aQ,aR,cr,aS,aT,aU,cs,aV,ct,cu,aW,cv,cw int32
var aX,cx,cy,aY,cz,cA,cB,aZ,cC,d int32
e=0
a0=m.G0
a1=m.G4
if a0-a1<65536{goto t
}
a2=m.G0
f=a2-16
m.G0=f
*_i32(a,uint32(f)+8)=0
u=l2&32768
a3=Fn18859(m,l1,2)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if a3!=0{goto u
}
v:if u!=0{d=e
goto d
}
Fn17928(m)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
Fn17929(m,9123030,1064,8564453)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
P=0
Fn16899(m,l0,80,786691,P,P)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
d=e
d:m.G0=f+16
return d
t:base.Wasm_trap_unreachable()
for{}
l:v=l2&128
if v==0{goto g
}
Q=Fn16940(m,l0,f+12,f+8)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if Q!=0{goto w
}
bc= *_i32(a,uint32(l0)+2400)
if bc!=0{goto g
}
bd= *_i32(a,uint32(l0)+1784)
S=bd+68
o= *_i32(a,uint32(S)+4)
if o==0{goto g
}
T=o&3
U= *_i32(a,uint32(S))
if 4<=uint32(o){goto x
}
ac=U
y:q=ac+12
ad=T
z:bi= *_i32(a,uint32(q))
*_i32(a,uint32(q))=bi& -4
ae=ad-1
if ae!=0{q=q+36
ad=ae
goto z
}
g:bj= *_i32(a,uint32(f)+8)
bk=m.G0
c=bk-16
m.G0=c
w= *_i32(a,uint32(l0)+1784)
bl= *_i32(a,uint32(w)+72)
if bl==0{goto A
}
x=l2&32768
af=l2&128
y=e
B:r=0
*_i32(a,uint32(c)+8)=r
*_i32(a,uint32(c)+4)=r
bm= *_i32(a,uint32(w)+68)
b=bm+y*36
i= *_i32(a,uint32(b)+8)
if i&l2==r{g=r
goto f
}
z=l2&2048
ag= *_i32(a,uint32(l0)+12)
bn= *_i32(a,uint32(ag)+116)
bo= *_i32(a,uint32(bn)+40)
A=bo&8
if z|A==0{goto C
}
ai=int32(uint32(z)>>11)
if i&4==0{j=ai
goto m
}
s=0
if base.B2i32(A==s)&base.B2i32(z!=s)==s{C=s
goto i
}
j=ai
m:if i&16==0{goto n
}
if j==0{goto n
}
g=0
f:if g==0{goto e
}
if l2&73472!=0{goto D
}
E:if af!=0{goto F
}
bH= *_i32(a,uint32(b)+16)
if bH==0{goto e
}
j:at=int32(*_u16(a,uint32(b)))
au= *_i32(a,uint32(b)+16)
if au!=0{goto G
}
ax=at
H:bQ=Fn18870(m,l1,base.I64_extend_i32_u(ax)&65535,2)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
if bQ==0{goto k
}
bS=Fn18859(m,l1,2)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
if bS==0{goto k
}
ay= *_i32(a,uint32(c)+4)
if ay!=0{goto I
}
J:bX=Fn18860(m,l1)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
if bX!=0{goto K
}
k:az= *_i32(a,uint32(b)+20)
if az!=0{goto L
}
M:if x!=0{goto c
}
Fn17928(m)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
Fn17929(m,9120936,294,9076482)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
aA=0
Fn16899(m,l0,80,786691,aA,aA)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
c:H=0
o:m.G0=c+16
if H==0{d=e
goto d
}
I=l2&2048
aI=int32(uint32(I)>>11)
aJ=1
aK=e
N:k=0
t=24122912
O:if int32(base.Ui32(int32(100466173))>>(uint(k)%32))&1==aK{goto b
}
*_i32(a,uint32(l0)+2392)=k
l= *_i32(a,uint32(t+4))
if l&l2==0{goto b
}
co= *_i32(a,uint32(f)+8)
aL= *_i32(a,uint32(l0)+12)
cp= *_i32(a,uint32(aL)+116)
cq= *_i32(a,uint32(cp)+40)
J=cq&8
if I|J==0{goto P
}
if l&4==0{n=aI
goto p
}
K=0
if base.B2i32(J==K)&base.B2i32(I!=K)==K{goto b
}
n=aI
p:if n!=0{goto Q
}
aN=0
R:if aN!=0{goto b
}
L=l&32
aO=0
if base.B2i32(L==aO)|base.B2i32(v!=aO)|n!=1{goto b
}
aP=0
aQ= *_i32(a,uint32(l0)+60)
if n|base.B2i32(aQ==aP)!=0{goto S
}
aR=L
T:if aR!=0{goto b
}
if l&64!=0{goto U
}
V:if v==0{goto q
}
if L==0{goto q
}
if co<772{goto b
}
if J!=0{goto b
}
q:if aQ!=0{goto W
}
aS=28
X:aT= *_i32(a,uint32(t+aS))
if aT==0{goto b
}
aU=m.T0[aT].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3,l4)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
switch aU{case 0:d=aU
goto d
case 1:goto Y
default:}
b:aW=k+1
if aW!=31{k=aW
t=t+36
goto O
}
if aJ!=0{aJ=0
aK=1
goto N
}
if l2!=128{goto h
}
cv= *_i32(a,uint32(l0)+60)
if cv!=0{goto h
}
cw= *_i32(a,uint32(l0)+2400)
if cw==0{goto h
}
aX=1
cx= *_i32(a,uint32(l0)+2396)
if cx==aX{goto h
}
cy= *_i32(a,uint32(l0)+2436)
if cy!=1{d=aX
goto d
}
h:aY=Fn18860(m,l1)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
if aY|u!=0{goto Z
}
Fn17928(m)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
Fn17929(m,9123030,1151,8564453)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
aZ=0
Fn16899(m,l0,80,786691,aZ,aZ)
a=m.M
cC=m.ExcPending
if cC==0{d=0
goto d
}
a:return 0
u:if l2&384==0{goto l
}
N= *_i32(a,uint32(l1)+20)
if N==0{goto aa
}
*_i32(a,uint32(N)+16)=2
O=1
ab:if O!=0{goto l
}
goto v
aa:O=0
goto ab
w:if u!=0{d=e
goto d
}
Fn17928(m)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
Fn17929(m,9123030,1072,8564453)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
R=0
Fn16899(m,l0,80,Q,R,R)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
d=e
goto d
x:h=U
V=o& -4
ac:W=h+12
be= *_i32(a,uint32(W))
p= -4
*_i32(a,uint32(W))=be&p
X=h+48
bf= *_i32(a,uint32(X))
*_i32(a,uint32(X))=bf&p
Y=h+84
bg= *_i32(a,uint32(Y))
*_i32(a,uint32(Y))=bg&p
Z=h+120
bh= *_i32(a,uint32(Z))
*_i32(a,uint32(Z))=bh&p
aa=h+144
ab=V-4
if ab!=0{h=aa
V=ab
goto ac
}
if T==0{goto g
}
ac=aa
goto y
A:H=1
goto o
ad:Fn17928(m)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
Fn17929(m,9120936,237,9076482)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
aH=0
Fn16899(m,l0,80,110,aH,aH)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
goto c
r:goto ad
e:aF=1
aG=y+aF
ck= *_i32(a,uint32(w)+72)
if uint32(aG)<uint32(ck){y=aG
goto B
}
H=aF
goto o
i:g=C
goto f
C:ah= *_i32(a,uint32(ag))
j=base.B2i32(771<ah)&base.B2i32(ah!=65536)
goto m
n:aj=0
B=i&32
ak=l2&128
if base.B2i32(B==aj)|int32(uint32(ak)>>7)|j!=1{g=aj
goto f
}
if B==0{goto ae
}
bp= *_i32(a,uint32(l0)+60)
if j|base.B2i32(bp==0)==0{g=0
goto f
}
ae:if i&64==0{goto af
}
bq= *_i32(a,uint32(l0)+952)
if bq!=0{g=0
goto f
}
af:if B==0{goto s
}
if ak==0{goto s
}
if bj<772{g=0
goto f
}
if A!=0{C=0
goto i
}
s:C=1
goto i
D:br=int32(*_u8(a,uint32(b)+12))
if br&1==0{goto e
}
goto E
F:bs= *_i32(a,uint32(l0)+2400)
if bs!=1{goto j
}
bt= *_i32(a,uint32(l0)+2396)
switch bt{case 0:case 1:goto ag
default:goto j
}
E= *_i32(a,uint32(l0)+2572)
if E==0{goto r
}
an= *_i32(a,uint32(E)+620)
if an==0{goto r
}
ao= *_i32(a,uint32(E)+616)
if ao!=0{goto ah
}
ai:Fn17928(m)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
Fn17929(m,9120936,248,9076482)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
ar=0
Fn16899(m,l0,80,110,ar,ar)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
goto c
ag:D= *_i32(a,uint32(l0)+2388)
if!(20<=uint32(D)){am=1
*_i32(a,uint32(l0)+2388)=D+am
bx=int32(*_u16(a,uint32(b)))
*_u16(a,uint32(l0+2348+D<<(uint(am)%32)))=uint16(bx)
goto j
}
Fn17928(m)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
Fn17929(m,9120936,210,9076482)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
al=0
Fn16899(m,l0,80,110,al,al)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
goto c
aj:bC=Fn16748(m,l0,ap,F,l1)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
if bC==1{goto e
}
Fn17928(m)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
Fn17929(m,9120936,255,9076482)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
as=0
Fn16899(m,l0,80,110,as,as)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
goto c
ah:ap=int32(*_u16(a,uint32(b)))
F=0
G=an+20
ak:by= *_i32(a,uint32(G))
if by==ap{goto aj
}
aq=F+1
if ao!=aq{F=aq
G=G+28
goto ak
}
goto ai
K:if af!=0{goto al
}
am:aE= *_i32(a,uint32(b)+20)
if aE==0{goto e
}
cf= *_i32(a,uint32(l0)+32)
cg=int32(*_u16(a,uint32(b)))
ch= *_i32(a,uint32(c)+8)
ci= *_i32(a,uint32(b)+24)
m.T0[aE].(func(*base.Module,int32,int32,int32,int32,int32))(m,cf,cg,l2,ch,ci)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
goto e
G:bI= *_i32(a,uint32(l0)+32)
bJ= *_i32(a,uint32(b)+24)
av=m.T0[au].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,bI,at,l2,c+8,c+4,l3,l4,c+12,bJ)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if av<0{goto an
}
if av==0{goto e
}
bP=int32(*_u16(a,uint32(b)))
ax=bP
goto H
an:if x!=0{goto c
}
Fn17928(m)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
Fn17929(m,9120936,279,9076482)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
bN= *_i32(a,uint32(c)+12)
aw=0
Fn16899(m,l0,bN,234,aw,aw)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
goto c
I:bU= *_i32(a,uint32(c)+8)
bV=Fn18872(m,l1,bU,ay)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
if bV==0{goto k
}
goto J
L:bZ= *_i32(a,uint32(l0)+32)
b0=int32(*_u16(a,uint32(b)))
b1= *_i32(a,uint32(c)+8)
b2= *_i32(a,uint32(b)+24)
m.T0[az].(func(*base.Module,int32,int32,int32,int32,int32))(m,bZ,b0,l2,b1,b2)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
goto M
al:aB= *_i32(a,uint32(b)+12)
if aB&2==0{*_i32(a,uint32(b)+12)=aB|2
goto am
}
aC= *_i32(a,uint32(b)+20)
if aC!=0{goto ao
}
ap:if x!=0{goto c
}
Fn17928(m)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
Fn17929(m,9120936,306,9076482)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
aD=0
Fn16899(m,l0,80,786691,aD,aD)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
goto c
ao:b7= *_i32(a,uint32(l0)+32)
b8=int32(*_u16(a,uint32(b)))
b9= *_i32(a,uint32(c)+8)
ca= *_i32(a,uint32(b)+24)
m.T0[aC].(func(*base.Module,int32,int32,int32,int32,int32))(m,b7,b8,l2,b9,ca)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
goto ap
P:aM= *_i32(a,uint32(aL))
n=base.B2i32(771<aM)&base.B2i32(aM!=65536)
goto p
Q:aN=l&16
goto R
S:aR=aP
goto T
U:cr= *_i32(a,uint32(l0)+952)
if cr!=0{goto b
}
goto V
W:aS=24
goto X
Y:if l2&24704==0{goto b
}
aV=l0+k+2052
ct=int32(*_u8(a,uint32(aV)))
cu=ct|2
*_u8(a,uint32(aV))=uint8(cu)
goto b
Z:d=base.B2i32(aY!=0)
goto d
}
func Fn18222(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var i,kZ,k0,k1,e,k2,X,k3,k4,k5,fb,k6,b5,b6,b7,k7 int32
var fc,k8,b8,aS,fd,fe,ff,b9,fg,fh,ca,cb,fi,fj,cc,cd int32
var fk,ce,cf,fl,cg,ch,fm,fn,fo,fp,fq,fr,fs,ft,k9,ci int32
var fu,fv,cj,fw,ck,cl,fx,cm,cn,fy,co,cp,fz,fA,Y,la int32
var lb,fB,lc,at,cq,cr,cs,ld,fC,le,ct,aT,fD,fE,fF,cu int32
var fG,fH,cv,cw,fI,fJ,cx,cy,fK,cz,cA,fL,cB,cC,fM,fN int32
var fO,fP,fQ,fR,fS,fT,lf,cD,fU,fV,cE,fW,cF,cG,fX,cH int32
var cI,fY,cJ,cK,fZ,f0,cL,lg,lh,f1,li,d,lj,c,lk,g int32
var ll,b,lm,f2,f3,ln,lo,Q,lp,lq,lr,ls,Z,aa,cM,lt int32
var j,f4,f5,aU,aV,lu,lv,ab,ac,w,cN,f6,cO,f7,au,av int32
var f8,f9,cP,ga,gb,cQ,gc,gd,ge,gf,gg,aW,lw,gh,cR,gi int32
var cS,gj,cT,gk,gl,gm,gn,gp,aX,gq,lx,aY,gr,gs,cU,cV int32
var aZ,gt,gu,ly,a0,gv,gw,lz,a1,gx,gy,gz,gA,aw,gB,lA int32
var a2,gC,cW,cX,a3,gD,gE,lB,a4,gF,gG,lC,a5,gH,gI,gJ int32
var R,gK,lD,lE,lF,lG,ad,ae,cY,lH,k,gL,gM,a6,a7,lI int32
var lJ,af,ag,x,cZ,gN,c0,gO,ax,ay,gP,gQ,c1,gR,gS,c2 int32
var gT,gU,gV,gW,gX,a8,lK,gY,c3,gZ,c4,g0,c5,g1,g2,g3 int32
var g4,g5,a9,g6,lL,ba,g7,g8,c6,c7,bb,g9,ha,lM,bc,hb int32
var hc,lN,bd,hd,he,hf,hg,az,hh,lO,be,hi,c8,c9,bf,hj int32
var hk,lP,bg,hl,hm,lQ,bh,hn,ho,hp,S,hq,lR,lS,lT,lU int32
var hr,hs,lV,lW,lX,lY,lZ,l4,l5,l6,l7,l8,l9,ma,ht,mb int32
var aA,h,B,C,mc,hu,md,me,mf,I,mg,mh,mi,hv,mj,mk int32
var hw,ml,da,db,dc,mm,hx,mn,dd,bi,hy,hz,hA,de,hB,hC int32
var df,dg,hD,hE,dh,di,hF,dj,dk,hG,dl,dm,hH,hI,hJ,hK int32
var hL,hM,hN,hO,mo,dn,hP,hQ,do,hR,dp,dq,hS,dr,ds,hT int32
var dt,du,hU,hV,E,dv,dw,dx,mp,hW,mq,dy,bj,hX,hY,hZ int32
var dz,h0,h1,dA,dB,h2,h3,dC,dD,h4,dE,dF,h5,dG,dH,h6 int32
var h7,h8,h9,ia,ib,ic,id,mr,dI,ie,ig,dJ,ih,dK,dL,ii int32
var dM,dN,ij,dO,dP,ik,il,F,ms,mt,mu,bk,mv,G,mw,ah int32
var mx,T,my,bl,mz,mA,mB,f,im,in,ai,io,aj,mC,dQ,mD int32
var l,ip,iq,bm,bn,mE,mF,ak,al,y,dR,ir,dS,is,aB,aC int32
var it,iu,dT,iv,iw,dU,ix,iy,iz,iA,iB,bo,mG,iC,dV,iD int32
var dW,iE,dX,iF,iG,iH,iI,iJ,bp,iK,mH,bq,iL,iM,dY,dZ int32
var br,iN,iO,mI,bs,iP,iQ,mJ,bt,iR,iS,iT,iU,aD,iV,mK int32
var bu,iW,d0,d1,bv,iX,iY,mL,bw,iZ,i0,mM,bx,i1,i2,i3 int32
var U,i4,mN,mO,d2,mP,mQ,mR,mS,mT,d3,d4,i5,d5,mU,mV int32
var mW,mX,mY,d6,mZ,n,i6,i7,by,bz,m0,m1,am,an,z,d7 int32
var i8,d8,i9,aE,aF,ja,jb,d9,jc,jd,ea,je,jf,jg,jh,ji int32
var bA,m2,jj,eb,jk,ec,jl,ed,jm,jn,jo,jp,jq,bB,jr,m3 int32
var bC,js,jt,ee,ef,bD,ju,jv,m4,bE,jw,jx,m5,bF,jy,jz int32
var jA,jB,aG,jC,m6,bG,jD,eg,eh,bH,jE,jF,m7,bI,jG,jH int32
var m8,bJ,jI,jJ,jK,V,jL,m9,na,ei,nb,nc,nd,ne,nf,ej int32
var ek,jM,el,ng,nh,ni,nj,nk,nl,aH,em,en,eo,ep,eq,aI int32
var bK,er,es,nm,nn,H,et,jN,no,np,nq,eu,aJ,ev,jO,nr int32
var ns,nt,ew,ex,ey,jP,jQ,jR,jS,aK,jT,ez,jU,nu,nv,nw int32
var eA,jV,jW,ao,aL,eB,jX,nx,ny,nz,eC,aM,eD,jY,nA,nB int32
var nC,eE,eF,eG,jZ,j0,j1,j2,aN,j3,eH,j4,nD,nE,nF,eI int32
var j5,j6,ap,aO,eJ,nG,nH,nI,eK,bL,j7,nJ,nK,nL,eL,eM int32
var eN,nM,nN,j8,o,q,eO,eP,nO,j9,ka,nP,kb,eQ,nQ,bM int32
var kc,bN,eR,eS,kd,ke,nR,nS,eT,eU,eV,kf,nT,nU,eW,nV int32
var nW,kg,kh,eX,bO,bP,D,eY,bQ,nX,nY,nZ,aq,eZ,n0,p int32
var ki,kj,bR,bS,n1,n2,ar,as,A,e0,kk,e1,kl,aP,aQ,km int32
var kn,e2,ko,kp,e3,kq,kr,ks,kt,ku,bT,n3,kv,e4,kw,e5 int32
var kx,e6,ky,kz,kA,kB,kC,bU,kD,n4,bV,kE,kF,e7,e8,bW int32
var kG,kH,n5,bX,kI,kJ,n6,bY,kK,kL,kM,kN,aR,kO,n7,bZ int32
var kP,e9,fa,b0,kQ,kR,n8,b1,kS,kT,n9,b2,kU,kV,kW,W int32
var kX,r,s,t,u,v,oa,ob,kY,oc,J,K,L,N,O,P int32
var od,oe,of,og,b3,b4 int32
i=0
kZ=m.G0
k0=m.G4
if kZ-k0<65536{goto O
}
k1=m.G0
e=k1-16
m.G0=e
k2= *_i32(a,uint32(l3)+8)
if k2==0{goto q
}
X= *_i32(a,uint32(l3)+12)
if X==0{goto q
}
k3= *_i32(a,uint32(l3)+16)
if k3!=0{goto P
}
q:Fn17928(m)
a=m.M
k4=m.ExcPending
if k4!=0{goto a
}
Fn17929(m,9127238,367,8410655)
a=m.M
k5=m.ExcPending
if k5!=0{goto a
}
fb=0
Fn17930(m,10,101,fb,fb)
a=m.M
k6=m.ExcPending
if k6!=0{goto a
}
b3= -1
b4=e
j:m.G0=b4+16
return b3
O:base.Wasm_trap_unreachable()
for{}
P:b5=0
b6= *_i32(a,uint32(X)+4)
b7=b6-1
k7=int32(*_u8(a,uint32(X)+16))
if k7&4!=0{goto Q
}
if b6==0{goto R
}
k9= *_i32(a,uint32(X))
ci= *_i32(a,uint32(k9+b7<<2))
fu=0
fv=16
cj=int32(uint32(ci)>>(uint(fv)%32))
if cj!=0{goto S
}
fw=fu
T:if cj!=0{goto U
}
ck=ci
V:cl=int32(uint32(ck)>>8)
if cl!=0{goto W
}
fx=0
X:if cl!=0{goto Y
}
cm=ck
Z:cn=int32(uint32(cm)>>4)
if cn!=0{goto aa
}
fy=0
ab:if cn!=0{goto ac
}
co=cm
ad:cp=int32(uint32(co)>>2)
if cp!=0{goto ae
}
fz=0
af:if cp!=0{goto ag
}
fA=co
ah:Y=b7<<5|base.B2i32(ci!=fu)|fw|fx|fy|fz+base.B2i32(1<uint32(fA))
r:if Y==160{goto k
}
if Y==224{goto k
}
if Y==256{goto k
}
Fn17928(m)
a=m.M
la=m.ExcPending
if la!=0{goto a
}
Fn17929(m,9127238,374,8410655)
a=m.M
lb=m.ExcPending
if lb!=0{goto a
}
fB=0
Fn17930(m,10,102,fB,fB)
a=m.M
lc=m.ExcPending
if lc==0{b3= -1
b4=e
goto j
}
a:return 0
k:at= *_i32(a,uint32(l3)+8)
cq=0
cr= *_i32(a,uint32(at)+4)
cs=cr-1
ld=int32(*_u8(a,uint32(at)+16))
if ld&4!=0{goto ai
}
if cr==0{goto aj
}
lf= *_i32(a,uint32(at))
cD= *_i32(a,uint32(lf+cs<<2))
fU=0
fV=16
cE=int32(uint32(cD)>>(uint(fV)%32))
if cE!=0{goto ak
}
fW=fU
al:if cE!=0{goto am
}
cF=cD
an:cG=int32(uint32(cF)>>8)
if cG!=0{goto ao
}
fX=0
ap:if cG!=0{goto aq
}
cH=cF
ar:cI=int32(uint32(cH)>>4)
if cI!=0{goto as
}
fY=0
at:if cI!=0{goto au
}
cJ=cH
av:cK=int32(uint32(cJ)>>2)
if cK!=0{goto aw
}
fZ=0
ax:if cK!=0{goto ay
}
f0=cJ
az:cL=cs<<5|base.B2i32(cD!=fU)|fW|fX|fY|fZ+base.B2i32(1<uint32(f0))
s:if 10001<=cL{goto aA
}
d=Fn17308(m)
a=m.M
lj=m.ExcPending
if lj!=0{goto a
}
c=Fn17308(m)
a=m.M
lk=m.ExcPending
if lk!=0{goto a
}
g=Fn17308(m)
a=m.M
ll=m.ExcPending
if ll!=0{goto a
}
b=Fn17281(m,0)
a=m.M
lm=m.ExcPending
if lm!=0{goto a
}
if d==0{r=b
s=e
t=d
u=c
v=g
goto c
}
if c==0{r=b
s=e
t=d
u=c
v=g
goto c
}
if g==0{r=b
s=e
t=d
u=c
v=g
goto c
}
if b==0{r=b
s=e
t=d
u=c
v=g
goto c
}
f2=e+12
f3=e+8
if f2!=0{goto aB
}
aC:if f3!=0{goto aD
}
aE:Q=0
lp= *_i32(a,uint32(e)+12)
lq= *_i32(a,uint32(lp)+4)
if lq==Q{J=Q
K=b
L=e
N=d
O=c
P=g
goto d
}
lr= *_i32(a,uint32(e)+12)
ls= *_i32(a,uint32(lr)+12)
if ls!=0{J=Q
K=b
L=e
N=d
O=c
P=g
goto d
}
Z= *_i32(a,uint32(e)+12)
aa= *_i32(a,uint32(l3)+12)
cM=0
lt=m.G0
j=lt-16
if aa!=0{goto aF
}
f4=cM
aG:if f4==0{goto aH
}
aU= *_i32(a,uint32(aa))
aV= *_i32(a,uint32(Z))
lu=int32(*_u8(a,uint32(Z)+16))
if lu&4==0{goto aI
}
aJ:ab= *_i32(a,uint32(Z)+4)
ac= *_i32(a,uint32(aa)+4)
if ab<ac{goto aK
}
w=ac
aL:if w<=0{aX=cM
goto aM
}
cN=aV
f6=cM
cO=aU
f7=w
aN:au= *_i32(a,uint32(cN))
av= *_i32(a,uint32(cO))
f8=au^av
f9=31
cP=(au-av^av|f8^au)>>(uint(f9)%32)
*_i32(a,uint32(j)+12)=cP
ga= -1
gb=cP^ga
*_i32(a,uint32(j)+12)=gb
cQ=(av^(au^(av-au)|f8))>>(uint(f9)%32)
*_i32(a,uint32(j)+12)=cQ
gc=cQ^ga
*_i32(a,uint32(j)+12)=gc
gd=1
ge=gc&(cP|f6&gb)|cQ&gd
gf=4
gg=f7-gd
if gg!=0{cN=cN+gf
f6=ge
cO=cO+gf
f7=gg
goto aN
}
aX=ge
aM:if ab<=ac{aw=aX
goto t
}
gq=ab-w
if gq&1!=0{goto aO
}
cU=aX
cV=w
aP:if gq==1{aw=cU
goto t
}
aZ=aV+cV<<2
gt=ab-cV
gu=cU
aQ:ly= *_i32(a,uint32(aZ))
if ly!=0{goto aR
}
a0= -1
aS: *_i32(a,uint32(j)+12)=a0
gv= -1
gw=a0^gv
*_i32(a,uint32(j)+12)=gw
lz= *_i32(a,uint32(aZ+4))
if lz!=0{goto aT
}
a1=gv
aU: *_i32(a,uint32(j)+12)=a1
gx=a1^ -1
*_i32(a,uint32(j)+12)=gx
gy=1
gz=gx&gy|a1&(gw&gy|gu&a0)
gA=gt-2
if gA!=0{aZ=aZ+8
gt=gA
gu=gz
goto aQ
}
aw=gz
t:if ac<=ab{R=aw
goto e
}
gB=ac-w
if gB&1!=0{goto aV
}
cW=aw
cX=w
aW:if gB==1{R=cW
goto e
}
a3=aU+cX<<2
gD=ac-cX
gE=cW
aX:lB= *_i32(a,uint32(a3))
if lB!=0{goto aY
}
a4= -1
aZ: *_i32(a,uint32(j)+12)=a4
gF= -1
gG=a4^gF
*_i32(a,uint32(j)+12)=gG
lC= *_i32(a,uint32(a3+4))
if lC!=0{goto a0
}
a5=gF
a1: *_i32(a,uint32(j)+12)=a5
gH=a5^ -1
*_i32(a,uint32(j)+12)=gH
gI=gH|a5&(gG|gE&a4)
gJ=gD-2
if gJ!=0{a3=a3+8
gD=gJ
gE=gI
goto aX
}
R=gI
e:gK=R
a2:if 0<=gK{J=Q
K=b
L=e
N=d
O=c
P=g
goto d
}
lD= *_i32(a,uint32(e)+8)
lE= *_i32(a,uint32(lD)+4)
if lE==0{J=Q
K=b
L=e
N=d
O=c
P=g
goto d
}
lF= *_i32(a,uint32(e)+8)
lG= *_i32(a,uint32(lF)+12)
if lG!=0{J=Q
K=b
L=e
N=d
O=c
P=g
goto d
}
ad= *_i32(a,uint32(e)+8)
ae= *_i32(a,uint32(l3)+12)
cY=0
lH=m.G0
k=lH-16
if ae!=0{goto a3
}
gL=cY
a4:if gL==0{goto a5
}
a6= *_i32(a,uint32(ae))
a7= *_i32(a,uint32(ad))
lI=int32(*_u8(a,uint32(ad)+16))
if lI&4==0{goto a6
}
a7:af= *_i32(a,uint32(ad)+4)
ag= *_i32(a,uint32(ae)+4)
if af<ag{goto a8
}
x=ag
a9:if x<=0{a9=cY
goto ba
}
cZ=a7
gN=cY
c0=a6
gO=x
bb:ax= *_i32(a,uint32(cZ))
ay= *_i32(a,uint32(c0))
gP=ax^ay
gQ=31
c1=(ax-ay^ay|gP^ax)>>(uint(gQ)%32)
*_i32(a,uint32(k)+12)=c1
gR= -1
gS=c1^gR
*_i32(a,uint32(k)+12)=gS
c2=(ay^(ax^(ay-ax)|gP))>>(uint(gQ)%32)
*_i32(a,uint32(k)+12)=c2
gT=c2^gR
*_i32(a,uint32(k)+12)=gT
gU=1
gV=gT&(c1|gN&gS)|c2&gU
gW=4
gX=gO-gU
if gX!=0{cZ=cZ+gW
gN=gV
c0=c0+gW
gO=gX
goto bb
}
a9=gV
ba:if af<=ag{az=a9
goto u
}
g6=af-x
if g6&1!=0{goto bc
}
c6=a9
c7=x
bd:if g6==1{az=c6
goto u
}
bb=a7+c7<<2
g9=af-c7
ha=c6
be:lM= *_i32(a,uint32(bb))
if lM!=0{goto bf
}
bc= -1
bg: *_i32(a,uint32(k)+12)=bc
hb= -1
hc=bc^hb
*_i32(a,uint32(k)+12)=hc
lN= *_i32(a,uint32(bb+4))
if lN!=0{goto bh
}
bd=hb
bi: *_i32(a,uint32(k)+12)=bd
hd=bd^ -1
*_i32(a,uint32(k)+12)=hd
he=1
hf=hd&he|bd&(hc&he|ha&bc)
hg=g9-2
if hg!=0{bb=bb+8
g9=hg
ha=hf
goto be
}
az=hf
u:if ag<=af{S=az
goto f
}
hh=ag-x
if hh&1!=0{goto bj
}
c8=az
c9=x
bk:if hh==1{S=c8
goto f
}
bf=a6+c9<<2
hj=ag-c9
hk=c8
bl:lP= *_i32(a,uint32(bf))
if lP!=0{goto bm
}
bg= -1
bn: *_i32(a,uint32(k)+12)=bg
hl= -1
hm=bg^hl
*_i32(a,uint32(k)+12)=hm
lQ= *_i32(a,uint32(bf+4))
if lQ!=0{goto bo
}
bh=hl
bp: *_i32(a,uint32(k)+12)=bh
hn=bh^ -1
*_i32(a,uint32(k)+12)=hn
ho=hn|bh&(hm|hk&bg)
hp=hj-2
if hp!=0{bf=bf+8
hj=hp
hk=ho
goto bl
}
S=ho
f:hq=S
bq:if 0<=hq{J=Q
K=b
L=e
N=d
O=c
P=g
goto d
}
lR= *_i32(a,uint32(e)+8)
lS= *_i32(a,uint32(l3)+12)
lT=Fn17364(m,c,lR,lS,b)
a=m.M
lU=m.ExcPending
if lU!=0{goto a
}
if lT==0{r=b
s=e
t=d
u=c
v=g
goto c
}
hr=int32(uint32(Y)>>3)
if l1<hr{goto br
}
hs=hr
bs:lV=Fn17317(m,l0,hs,d)
a=m.M
lW=m.ExcPending
if lW!=0{goto a
}
if lV==0{r=b
s=e
t=d
u=c
v=g
goto c
}
lX= *_i32(a,uint32(l3)+12)
lY=Fn17359(m,d,d,c,lX,b)
a=m.M
lZ=m.ExcPending
if lZ!=0{goto a
}
if lY==0{r=b
s=e
t=d
u=c
v=g
goto c
}
l4= *_i32(a,uint32(e)+12)
l5= *_i32(a,uint32(l3)+12)
l6=Fn17359(m,c,l4,c,l5,b)
a=m.M
l7=m.ExcPending
if l7!=0{goto a
}
if l6==0{r=b
s=e
t=d
u=c
v=g
goto c
}
l8=int32(*_u8(a,uint32(l3)+72))
if l8&1!=0{goto bt
}
aA=0
bu:h= *_i32(a,uint32(l3)+8)
B= *_i32(a,uint32(l3)+64)
C= *_i32(a,uint32(l3)+16)
mc= *_i32(a,uint32(l3)+92)
hu= *_i32(a,uint32(mc)+16)
if hu!=0{goto bv
}
mf=m.G0
I=mf-256
m.G0=I
mg= *_i32(a,uint32(h)+4)
if mg<=0{goto bw
}
mh= *_i32(a,uint32(h))
mi= *_i32(a,uint32(mh))
hv=mi&1
bx:if hv==0{goto by
}
da=0
db= *_i32(a,uint32(d)+4)
dc=db-1
mm=int32(*_u8(a,uint32(d)+16))
if mm&4!=0{goto bz
}
if db==0{goto bA
}
mo= *_i32(a,uint32(d))
dn= *_i32(a,uint32(mo+dc<<2))
hP=0
hQ=16
do=int32(uint32(dn)>>(uint(hQ)%32))
if do!=0{goto bB
}
hR=hP
bC:if do!=0{goto bD
}
dp=dn
bE:dq=int32(uint32(dp)>>8)
if dq!=0{goto bF
}
hS=0
bG:if dq!=0{goto bH
}
dr=dp
bI:ds=int32(uint32(dr)>>4)
if ds!=0{goto bJ
}
hT=0
bK:if ds!=0{goto bL
}
dt=dr
bM:du=int32(uint32(dt)>>2)
if du!=0{goto bN
}
hU=0
bO:if du!=0{goto bP
}
hV=dt
bQ:E=dc<<5|base.B2i32(dn!=hP)|hR|hS|hT|hU+base.B2i32(1<uint32(hV))
v:dv=0
dw= *_i32(a,uint32(c)+4)
dx=dw-1
mp=int32(*_u8(a,uint32(c)+16))
if mp&4!=0{goto bR
}
if dw==0{goto bS
}
mr= *_i32(a,uint32(c))
dI= *_i32(a,uint32(mr+dx<<2))
ie=0
ig=16
dJ=int32(uint32(dI)>>(uint(ig)%32))
if dJ!=0{goto bT
}
ih=ie
bU:if dJ!=0{goto bV
}
dK=dI
bW:dL=int32(uint32(dK)>>8)
if dL!=0{goto bX
}
ii=0
bY:if dL!=0{goto bZ
}
dM=dK
b0:dN=int32(uint32(dM)>>4)
if dN!=0{goto b1
}
ij=0
b2:if dN!=0{goto b3
}
dO=dM
b4:dP=int32(uint32(dO)>>2)
if dP!=0{goto b5
}
ik=0
b6:if dP!=0{goto b7
}
il=dO
b8:F=dx<<5|base.B2i32(dI!=ie)|ih|ii|ij|ik+base.B2i32(1<uint32(il))
w:if E|F==0{goto b9
}
Fn17286(m,b)
a=m.M
mu=m.ExcPending
if mu!=0{goto a
}
bk=Fn17288(m,b)
a=m.M
mv=m.ExcPending
if mv!=0{goto a
}
G=Fn17288(m,b)
a=m.M
mw=m.ExcPending
if mw!=0{goto a
}
ah=Fn17288(m,b)
a=m.M
mx=m.ExcPending
if mx!=0{goto a
}
*_i32(a,uint32(I)+128)=ah
T=Fn17288(m,b)
a=m.M
my=m.ExcPending
if my!=0{goto a
}
*_i32(a,uint32(I))=T
if T==0{o=i
q=i
goto b
}
if aA==0{goto ca
}
f=aA
cb:im=6
if 671<E{ai=im
goto l
}
if 239<E{ai=5
goto l
}
if 79<E{ai=4
goto l
}
if 23<E{goto cc
}
in=1
cd:ai=in
l:if 671<F{aj=im
goto m
}
if 239<F{goto ce
}
if 79<F{goto cf
}
if 23<F{goto cg
}
io=1
ch:aj=io
m:mC= *_i32(a,uint32(C)+12)
if mC==0{goto ci
}
cj:mN=Fn17297(m,0,ah,C,h,b)
a=m.M
mO=m.ExcPending
if mO!=0{goto a
}
if mN==0{o=i
q=f
goto b
}
d2=ah
ck:mP= *_i32(a,uint32(d2)+4)
if mP==0{goto x
}
mQ=Fn17342(m,ah,d2,f,b)
a=m.M
mR=m.ExcPending
if mR!=0{goto a
}
if mQ==0{o=i
q=f
goto b
}
if 2<=uint32(ai){goto cl
}
cm:mY= *_i32(a,uint32(B)+12)
if mY==0{goto cn
}
co:m9=Fn17297(m,0,T,B,h,b)
a=m.M
na=m.ExcPending
if na!=0{goto a
}
if m9==0{goto n
}
ei=T
cp:nb= *_i32(a,uint32(ei)+4)
if nb==0{goto x
}
nc=Fn17342(m,T,ei,f,b)
a=m.M
nd=m.ExcPending
if nd!=0{goto a
}
if nc==0{o=i
q=f
goto b
}
if 2<=uint32(aj){goto cq
}
cr:nk=Fn17342(m,G,24142280,f,b)
a=m.M
nl=m.ExcPending
if nl!=0{goto a
}
if nk==0{o=i
q=f
goto b
}
if F<E{goto cs
}
aH=F
ct:if 0<aH{goto cu
}
cv:nM=Fn17369(m,g,G,f,b)
a=m.M
nN=m.ExcPending
if nN!=0{goto a
}
o=base.B2i32(nM!=0)
q=f
b:if aA!=0{j9=o
goto cw
}
eO=o
eP=q
y:Fn17373(m,eP)
a=m.M
nO=m.ExcPending
if nO!=0{goto a
}
j9=eO
cw:if b!=0{goto cx
}
z:eX=j9
A:m.G0=I+256
if eX==0{r=b
s=e
t=d
u=c
v=g
goto c
}
bO=b
bP=e
D=d
eY=c
bQ=g
cy:nX= *_i32(a,uint32(l3)+12)
nY=Fn17297(m,0,D,bQ,nX,bO)
a=m.M
nZ=m.ExcPending
if nZ!=0{goto a
}
if nY==0{r=bO
s=bP
t=D
u=eY
v=bQ
goto c
}
aq= *_i32(a,uint32(bP)+12)
eZ=0
n0=m.G0
p=n0-16
if aq!=0{goto cz
}
ki=eZ
cA:if ki==0{goto cB
}
bR= *_i32(a,uint32(aq))
bS= *_i32(a,uint32(D))
n1=int32(*_u8(a,uint32(D)+16))
if n1&4==0{goto cC
}
cD:ar= *_i32(a,uint32(D)+4)
as= *_i32(a,uint32(aq)+4)
if ar<as{goto cE
}
A=as
cF:if A<=0{bU=eZ
goto cG
}
e0=bS
kk=eZ
e1=bR
kl=A
cH:aP= *_i32(a,uint32(e0))
aQ= *_i32(a,uint32(e1))
km=aP^aQ
kn=31
e2=(aP-aQ^aQ|km^aP)>>(uint(kn)%32)
*_i32(a,uint32(p)+12)=e2
ko= -1
kp=e2^ko
*_i32(a,uint32(p)+12)=kp
e3=(aQ^(aP^(aQ-aP)|km))>>(uint(kn)%32)
*_i32(a,uint32(p)+12)=e3
kq=e3^ko
*_i32(a,uint32(p)+12)=kq
kr=1
ks=kq&(e2|kk&kp)|e3&kr
kt=4
ku=kl-kr
if ku!=0{e0=e0+kt
kk=ks
e1=e1+kt
kl=ku
goto cH
}
bU=ks
cG:if ar<=as{aR=bU
goto B
}
kD=ar-A
if kD&1!=0{goto cI
}
e7=bU
e8=A
cJ:if kD==1{aR=e7
goto B
}
bW=bS+e8<<2
kG=ar-e8
kH=e7
cK:n5= *_i32(a,uint32(bW))
if n5!=0{goto cL
}
bX= -1
cM: *_i32(a,uint32(p)+12)=bX
kI= -1
kJ=bX^kI
*_i32(a,uint32(p)+12)=kJ
n6= *_i32(a,uint32(bW+4))
if n6!=0{goto cN
}
bY=kI
cO: *_i32(a,uint32(p)+12)=bY
kK=bY^ -1
*_i32(a,uint32(p)+12)=kK
kL=1
kM=kK&kL|bY&(kJ&kL|kH&bX)
kN=kG-2
if kN!=0{bW=bW+8
kG=kN
kH=kM
goto cK
}
aR=kM
B:if as<=ar{W=aR
goto g
}
kO=as-A
if kO&1!=0{goto cP
}
e9=aR
fa=A
cQ:if kO==1{W=e9
goto g
}
b0=bR+fa<<2
kQ=as-fa
kR=e9
cR:n8= *_i32(a,uint32(b0))
if n8!=0{goto cS
}
b1= -1
cT: *_i32(a,uint32(p)+12)=b1
kS= -1
kT=b1^kS
*_i32(a,uint32(p)+12)=kT
n9= *_i32(a,uint32(b0+4))
if n9!=0{goto cU
}
b2=kS
cV: *_i32(a,uint32(p)+12)=b2
kU=b2^ -1
*_i32(a,uint32(p)+12)=kU
kV=kU|b2&(kT|kR&b1)
kW=kQ-2
if kW!=0{b0=b0+8
kQ=kW
kR=kV
goto cR
}
W=kV
g:kX=W
cW:J=base.B2i32(kX==0)
K=bO
L=bP
N=D
O=eY
P=bQ
d:Fn17285(m,K)
a=m.M
od=m.ExcPending
if od!=0{goto a
}
Fn17307(m,N)
a=m.M
oe=m.ExcPending
if oe!=0{goto a
}
Fn17307(m,O)
a=m.M
of=m.ExcPending
if of!=0{goto a
}
Fn17307(m,P)
a=m.M
og=m.ExcPending
if og!=0{goto a
}
b3=J
b4=L
goto j
Q:fc= *_i32(a,uint32(X)+8)
if 0<fc{goto cX
}
fs=b5
cY:if b6!=0{goto cZ
}
ft=0
c0:Y=ft
goto r
cX:k8= *_i32(a,uint32(X))
b8=k8
aS=b7
fd=b5
fe=fc
ff=b5
c1:if aS!=0{goto c2
}
b9= -1
c3:fg=0
fh=16
ca= *_i32(a,uint32(b8))
cb=int32(uint32(ca)>>(uint(fh)%32))
if cb!=0{goto c4
}
fi=fg
c5:fj=0
if cb!=0{goto c6
}
cc=ca
c7:cd=int32(uint32(cc)>>8)
if cd!=0{goto c8
}
fk=fj
c9:if cd!=0{goto da
}
ce=cc
db:cf=int32(uint32(ce)>>4)
if cf!=0{goto dc
}
fl=0
dd:if cf!=0{goto de
}
cg=ce
df:ch=int32(uint32(cg)>>2)
if ch!=0{goto dg
}
fm=0
dh:if ch!=0{goto di
}
fn=cg
dj:if aS!=0{goto dk
}
fo=fi|base.B2i32(ca!=fj)|fk|fl|fm+base.B2i32(1<uint32(fn))
dl:fp=(b9^-1)&32+fd+fo
fq=1
fr=fe-fq
if fr!=0{b8=b8+4
aS=aS-fq
fd=fp
fe=fr
ff=b9
goto c1
}
fs=fp
goto cY
c2:b9=ff
goto c3
c4:fi=fh
goto c5
c6:cc=cb
goto c7
c8:fk=8
goto c9
da:ce=cd
goto db
dc:fl=4
goto dd
de:cg=cf
goto df
dg:fm=2
goto dh
di:fn=ch
goto dj
dk:fo=fg
goto dl
cZ:ft=fs
goto c0
R:Y=0
goto r
S:fw=fv
goto T
U:ck=cj
goto V
W:fx=8
goto X
Y:cm=cl
goto Z
aa:fy=4
goto ab
ac:co=cn
goto ad
ae:fz=2
goto af
ag:fA=cp
goto ah
ai:fC= *_i32(a,uint32(at)+8)
if 0<fC{goto dm
}
fS=cq
dn:if cr!=0{goto do
}
fT=0
dp:cL=fT
goto s
dm:le= *_i32(a,uint32(at))
ct=le
aT=cs
fD=cq
fE=fC
fF=cq
dq:if aT!=0{goto dr
}
cu= -1
ds:fG=0
fH=16
cv= *_i32(a,uint32(ct))
cw=int32(uint32(cv)>>(uint(fH)%32))
if cw!=0{goto dt
}
fI=fG
du:fJ=0
if cw!=0{goto dv
}
cx=cv
dw:cy=int32(uint32(cx)>>8)
if cy!=0{goto dx
}
fK=fJ
dy:if cy!=0{goto dz
}
cz=cx
dA:cA=int32(uint32(cz)>>4)
if cA!=0{goto dB
}
fL=0
dC:if cA!=0{goto dD
}
cB=cz
dE:cC=int32(uint32(cB)>>2)
if cC!=0{goto dF
}
fM=0
dG:if cC!=0{goto dH
}
fN=cB
dI:if aT!=0{goto dJ
}
fO=fI|base.B2i32(cv!=fJ)|fK|fL|fM+base.B2i32(1<uint32(fN))
dK:fP=(cu^-1)&32+fD+fO
fQ=1
fR=fE-fQ
if fR!=0{ct=ct+4
aT=aT-fQ
fD=fP
fE=fR
fF=cu
goto dq
}
fS=fP
goto dn
dr:cu=fF
goto ds
dt:fI=fH
goto du
dv:cx=cw
goto dw
dx:fK=8
goto dy
dz:cz=cy
goto dA
dB:fL=4
goto dC
dD:cB=cA
goto dE
dF:fM=2
goto dG
dH:fN=cC
goto dI
dJ:fO=fG
goto dK
do:fT=fS
goto dp
aj:cL=0
goto s
ak:fW=fV
goto al
am:cF=cE
goto an
ao:fX=8
goto ap
aq:cH=cG
goto ar
as:fY=4
goto at
au:cJ=cI
goto av
aw:fZ=2
goto ax
ay:f0=cK
goto az
aA:Fn17928(m)
a=m.M
lg=m.ExcPending
if lg!=0{goto a
}
Fn17929(m,9127238,379,8410655)
a=m.M
lh=m.ExcPending
if lh!=0{goto a
}
f1=0
Fn17930(m,10,103,f1,f1)
a=m.M
li=m.ExcPending
if li!=0{goto a
}
b3= -1
b4=e
goto j
c:Fn17928(m)
a=m.M
oa=m.ExcPending
if oa!=0{goto a
}
Fn17929(m,9127238,453,8410655)
a=m.M
ob=m.ExcPending
if ob!=0{goto a
}
kY=0
Fn17930(m,10,524291,kY,kY)
a=m.M
oc=m.ExcPending
if oc!=0{goto a
}
J= -1
K=r
L=s
N=t
O=u
P=v
goto d
aB:ln= *_i32(a,uint32(l2))
*_i32(a,uint32(f2))=ln
goto aC
aD:lo= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(f3))=lo
goto aE
aF:f4=Z
goto aG
aH:f5=0
gK=base.B2i32(aa==f5)-base.B2i32(Z==f5)
goto a2
dL:aW= *_i32(a,uint32(Z)+4)
lw= *_i32(a,uint32(aa)+4)
gh=aW-lw
if gh!=0{R=gh
goto e
}
cR=0
if aW<=cR{R=cR
goto e
}
gi=aW<<2-4
cS=gi+aU
gj=aW+1
cT=aV+gi
dM:gk= *_i32(a,uint32(cT))
gl= *_i32(a,uint32(cS))
if gk==gl{goto dN
}
if uint32(gl)<uint32(gk){goto dO
}
gp= -1
dP:R=gp
goto e
aI:lv=int32(*_u8(a,uint32(aa)+16))
if lv&4==0{goto dL
}
goto aJ
aK:w=ab
goto aL
dN:gm=4
gn=gj-1
if 2<=gn{cS=cS-gm
gj=gn
cT=cT-gm
goto dM
}
R=cR
goto e
dO:gp=1
goto dP
aO:lx= *_i32(a,uint32(aV+w<<2))
if lx!=0{goto dQ
}
aY= -1
dR: *_i32(a,uint32(j)+12)=aY
gr=aY^ -1
*_i32(a,uint32(j)+12)=gr
gs=1
cU=gr&gs|aY&aX
cV=w+gs
goto aP
dQ:aY=0
goto dR
aR:a0=0
goto aS
aT:a1=0
goto aU
aV:lA= *_i32(a,uint32(aU+w<<2))
if lA!=0{goto dS
}
a2= -1
dT: *_i32(a,uint32(j)+12)=a2
gC=a2^ -1
*_i32(a,uint32(j)+12)=gC
cW=gC|a2&aw
cX=w+1
goto aW
dS:a2=0
goto dT
aY:a4=0
goto aZ
a0:a5=0
goto a1
a3:gL=ad
goto a4
a5:gM=0
hq=base.B2i32(ae==gM)-base.B2i32(ad==gM)
goto bq
dU:a8= *_i32(a,uint32(ad)+4)
lK= *_i32(a,uint32(ae)+4)
gY=a8-lK
if gY!=0{S=gY
goto f
}
c3=0
if a8<=c3{S=c3
goto f
}
gZ=a8<<2-4
c4=gZ+a6
g0=a8+1
c5=a7+gZ
dV:g1= *_i32(a,uint32(c5))
g2= *_i32(a,uint32(c4))
if g1==g2{goto dW
}
if uint32(g2)<uint32(g1){goto dX
}
g5= -1
dY:S=g5
goto f
a6:lJ=int32(*_u8(a,uint32(ae)+16))
if lJ&4==0{goto dU
}
goto a7
a8:x=af
goto a9
dW:g3=4
g4=g0-1
if 2<=g4{c4=c4-g3
g0=g4
c5=c5-g3
goto dV
}
S=c3
goto f
dX:g5=1
goto dY
bc:lL= *_i32(a,uint32(a7+x<<2))
if lL!=0{goto dZ
}
ba= -1
d0: *_i32(a,uint32(k)+12)=ba
g7=ba^ -1
*_i32(a,uint32(k)+12)=g7
g8=1
c6=g7&g8|ba&a9
c7=x+g8
goto bd
dZ:ba=0
goto d0
bf:bc=0
goto bg
bh:bd=0
goto bi
bj:lO= *_i32(a,uint32(a6+x<<2))
if lO!=0{goto d1
}
be= -1
d2: *_i32(a,uint32(k)+12)=be
hi=be^ -1
*_i32(a,uint32(k)+12)=hi
c8=hi|be&az
c9=x+1
goto bk
d1:be=0
goto d2
bm:bg=0
goto bn
bo:bh=0
goto bp
br:hs=l1
goto bs
bt:l9= *_i32(a,uint32(l3)+96)
ma= *_i32(a,uint32(l3)+8)
ht=Fn17376(m,l3+76,l9,ma,b)
a=m.M
mb=m.ExcPending
if mb!=0{goto a
}
if ht==0{r=b
s=e
t=d
u=c
v=g
goto c
}
aA=ht
goto bu
bv:md=m.T0[hu].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,l3,g,C,d,B,c,h,b,aA)
a=m.M
me=m.ExcPending
if me!=0{goto a
}
if md!=0{bO=b
bP=e
D=d
eY=c
bQ=g
goto cy
}
r=b
s=e
t=d
u=c
v=g
goto c
bw:hv=0
goto bx
by:Fn17928(m)
a=m.M
mj=m.ExcPending
if mj!=0{goto a
}
Fn17929(m,9135305,35,8478749)
a=m.M
mk=m.ExcPending
if mk!=0{goto a
}
hw=0
Fn17930(m,3,102,hw,hw)
a=m.M
ml=m.ExcPending
if ml!=0{goto a
}
eX=i
goto A
bz:hx= *_i32(a,uint32(d)+8)
if 0<hx{goto d3
}
hN=da
d4:if db!=0{goto d5
}
hO=0
d6:E=hO
goto v
d3:mn= *_i32(a,uint32(d))
dd=mn
bi=dc
hy=da
hz=hx
hA=da
d7:if bi!=0{goto d8
}
de= -1
d9:hB=0
hC=16
df= *_i32(a,uint32(dd))
dg=int32(uint32(df)>>(uint(hC)%32))
if dg!=0{goto ea
}
hD=hB
eb:hE=0
if dg!=0{goto ec
}
dh=df
ed:di=int32(uint32(dh)>>8)
if di!=0{goto ee
}
hF=hE
ef:if di!=0{goto eg
}
dj=dh
eh:dk=int32(uint32(dj)>>4)
if dk!=0{goto ei
}
hG=0
ej:if dk!=0{goto ek
}
dl=dj
el:dm=int32(uint32(dl)>>2)
if dm!=0{goto em
}
hH=0
en:if dm!=0{goto eo
}
hI=dl
ep:if bi!=0{goto eq
}
hJ=hD|base.B2i32(df!=hE)|hF|hG|hH+base.B2i32(1<uint32(hI))
er:hK=(de^-1)&32+hy+hJ
hL=1
hM=hz-hL
if hM!=0{dd=dd+4
bi=bi-hL
hy=hK
hz=hM
hA=de
goto d7
}
hN=hK
goto d4
d8:de=hA
goto d9
ea:hD=hC
goto eb
ec:dh=dg
goto ed
ee:hF=8
goto ef
eg:dj=di
goto eh
ei:hG=4
goto ej
ek:dl=dk
goto el
em:hH=2
goto en
eo:hI=dm
goto ep
eq:hJ=hB
goto er
d5:hO=hN
goto d6
bA:E=0
goto v
bB:hR=hQ
goto bC
bD:dp=do
goto bE
bF:hS=8
goto bG
bH:dr=dq
goto bI
bJ:hT=4
goto bK
bL:dt=ds
goto bM
bN:hU=2
goto bO
bP:hV=du
goto bQ
bR:hW= *_i32(a,uint32(c)+8)
if 0<hW{goto es
}
ic=dv
et:if dw!=0{goto eu
}
id=0
ev:F=id
goto w
es:mq= *_i32(a,uint32(c))
dy=mq
bj=dx
hX=dv
hY=hW
hZ=dv
ew:if bj!=0{goto ex
}
dz= -1
ey:h0=0
h1=16
dA= *_i32(a,uint32(dy))
dB=int32(uint32(dA)>>(uint(h1)%32))
if dB!=0{goto ez
}
h2=h0
eA:h3=0
if dB!=0{goto eB
}
dC=dA
eC:dD=int32(uint32(dC)>>8)
if dD!=0{goto eD
}
h4=h3
eE:if dD!=0{goto eF
}
dE=dC
eG:dF=int32(uint32(dE)>>4)
if dF!=0{goto eH
}
h5=0
eI:if dF!=0{goto eJ
}
dG=dE
eK:dH=int32(uint32(dG)>>2)
if dH!=0{goto eL
}
h6=0
eM:if dH!=0{goto eN
}
h7=dG
eO:if bj!=0{goto eP
}
h8=h2|base.B2i32(dA!=h3)|h4|h5|h6+base.B2i32(1<uint32(h7))
eQ:h9=(dz^-1)&32+hX+h8
ia=1
ib=hY-ia
if ib!=0{dy=dy+4
bj=bj-ia
hX=h9
hY=ib
hZ=dz
goto ew
}
ic=h9
goto et
ex:dz=hZ
goto ey
ez:h2=h1
goto eA
eB:dC=dB
goto eC
eD:h4=8
goto eE
eF:dE=dD
goto eG
eH:h5=4
goto eI
eJ:dG=dF
goto eK
eL:h6=2
goto eM
eN:h7=dH
goto eO
eP:h8=h0
goto eQ
eu:id=ic
goto ev
bS:F=0
goto w
bT:ih=ig
goto bU
bV:dK=dJ
goto bW
bX:ii=8
goto bY
bZ:dM=dL
goto b0
b1:ij=4
goto b2
b3:dO=dN
goto b4
b5:ik=2
goto b6
b7:il=dP
goto b8
b9:ms=Fn17316(m,g,1)
a=m.M
mt=m.ExcPending
if mt!=0{goto a
}
eX=ms
goto A
ca:bl=Fn17372(m)
a=m.M
mz=m.ExcPending
if mz!=0{goto a
}
if bl==0{goto eR
}
mA=Fn17374(m,bl,h,b)
a=m.M
mB=m.ExcPending
if mB!=0{goto a
}
if mA==0{eO=i
eP=bl
goto y
}
f=bl
goto cb
eR:eO=i
eP=0
goto y
cc:in=3
goto cd
ce:aj=5
goto m
cf:aj=4
goto m
cg:io=3
goto ch
ci:dQ=0
mD=m.G0
l=mD-16
if h!=0{goto eS
}
ip=dQ
eT:if ip==0{goto eU
}
bm= *_i32(a,uint32(h))
bn= *_i32(a,uint32(C))
mE=int32(*_u8(a,uint32(C)+16))
if mE&4==0{goto eV
}
eW:ak= *_i32(a,uint32(C)+4)
al= *_i32(a,uint32(h)+4)
if ak<al{goto eX
}
y=al
eY:if y<=0{bp=dQ
goto eZ
}
dR=bn
ir=dQ
dS=bm
is=y
e0:aB= *_i32(a,uint32(dR))
aC= *_i32(a,uint32(dS))
it=aB^aC
iu=31
dT=(aB-aC^aC|it^aB)>>(uint(iu)%32)
*_i32(a,uint32(l)+12)=dT
iv= -1
iw=dT^iv
*_i32(a,uint32(l)+12)=iw
dU=(aC^(aB^(aC-aB)|it))>>(uint(iu)%32)
*_i32(a,uint32(l)+12)=dU
ix=dU^iv
*_i32(a,uint32(l)+12)=ix
iy=1
iz=ix&(dT|ir&iw)|dU&iy
iA=4
iB=is-iy
if iB!=0{dR=dR+iA
ir=iz
dS=dS+iA
is=iB
goto e0
}
bp=iz
eZ:if ak<=al{aD=bp
goto C
}
iK=ak-y
if iK&1!=0{goto e1
}
dY=bp
dZ=y
e2:if iK==1{aD=dY
goto C
}
br=bn+dZ<<2
iN=ak-dZ
iO=dY
e3:mI= *_i32(a,uint32(br))
if mI!=0{goto e4
}
bs= -1
e5: *_i32(a,uint32(l)+12)=bs
iP= -1
iQ=bs^iP
*_i32(a,uint32(l)+12)=iQ
mJ= *_i32(a,uint32(br+4))
if mJ!=0{goto e6
}
bt=iP
e7: *_i32(a,uint32(l)+12)=bt
iR=bt^ -1
*_i32(a,uint32(l)+12)=iR
iS=1
iT=iR&iS|bt&(iQ&iS|iO&bs)
iU=iN-2
if iU!=0{br=br+8
iN=iU
iO=iT
goto e3
}
aD=iT
C:if al<=ak{U=aD
goto h
}
iV=al-y
if iV&1!=0{goto e8
}
d0=aD
d1=y
e9:if iV==1{U=d0
goto h
}
bv=bm+d1<<2
iX=al-d1
iY=d0
fa:mL= *_i32(a,uint32(bv))
if mL!=0{goto fb
}
bw= -1
fc: *_i32(a,uint32(l)+12)=bw
iZ= -1
i0=bw^iZ
*_i32(a,uint32(l)+12)=i0
mM= *_i32(a,uint32(bv+4))
if mM!=0{goto fd
}
bx=iZ
fe: *_i32(a,uint32(l)+12)=bx
i1=bx^ -1
*_i32(a,uint32(l)+12)=i1
i2=i1|bx&(i0|iY&bw)
i3=iX-2
if i3!=0{bv=bv+8
iX=i3
iY=i2
goto fa
}
U=i2
h:i4=U
ff:if i4<0{d2=C
goto ck
}
goto cj
eS:ip=C
goto eT
eU:iq=0
i4=base.B2i32(h==iq)-base.B2i32(C==iq)
goto ff
fg:bo= *_i32(a,uint32(C)+4)
mG= *_i32(a,uint32(h)+4)
iC=bo-mG
if iC!=0{U=iC
goto h
}
dV=0
if bo<=dV{U=dV
goto h
}
iD=bo<<2-4
dW=iD+bm
iE=bo+1
dX=bn+iD
fh:iF= *_i32(a,uint32(dX))
iG= *_i32(a,uint32(dW))
if iF==iG{goto fi
}
if uint32(iG)<uint32(iF){goto fj
}
iJ= -1
fk:U=iJ
goto h
eV:mF=int32(*_u8(a,uint32(h)+16))
if mF&4==0{goto fg
}
goto eW
eX:y=ak
goto eY
fi:iH=4
iI=iE-1
if 2<=iI{dW=dW-iH
iE=iI
dX=dX-iH
goto fh
}
U=dV
goto h
fj:iJ=1
goto fk
e1:mH= *_i32(a,uint32(bn+y<<2))
if mH!=0{goto fl
}
bq= -1
fm: *_i32(a,uint32(l)+12)=bq
iL=bq^ -1
*_i32(a,uint32(l)+12)=iL
iM=1
dY=iL&iM|bq&bp
dZ=y+iM
goto e2
fl:bq=0
goto fm
e4:bs=0
goto e5
e6:bt=0
goto e7
e8:mK= *_i32(a,uint32(bm+y<<2))
if mK!=0{goto fn
}
bu= -1
fo: *_i32(a,uint32(l)+12)=bu
iW=bu^ -1
*_i32(a,uint32(l)+12)=iW
d0=iW|bu&aD
d1=y+1
goto e9
fn:bu=0
goto fo
fb:bw=0
goto fc
fd:bx=0
goto fe
x:j8=0
*_i32(a,uint32(g)+4)=j8
*_i32(a,uint32(g)+12)=j8
o=1
q=f
goto b
cl:mS=Fn17366(m,bk,ah,ah,f,b)
a=m.M
mT=m.ExcPending
if mT!=0{goto a
}
if mS==0{o=i
q=f
goto b
}
d3=I+128
d4=2
fp:i5=d3+4
d5=Fn17288(m,b)
a=m.M
mU=m.ExcPending
if mU!=0{goto a
}
*_i32(a,uint32(i5))=d5
if d5==0{o=i
q=f
goto b
}
mV= *_i32(a,uint32(d3))
mW=Fn17366(m,d5,mV,bk,f,b)
a=m.M
mX=m.ExcPending
if mX!=0{goto a
}
if mW==0{o=i
q=f
goto b
}
if int32(uint32(d4)>>(uint(ai-1)%32))==0{d3=i5
d4=d4+1
goto fp
}
goto cm
n:o=0
q=f
goto b
cn:d6=0
mZ=m.G0
n=mZ-16
if h!=0{goto fq
}
i6=d6
fr:if i6==0{goto fs
}
by= *_i32(a,uint32(h))
bz= *_i32(a,uint32(B))
m0=int32(*_u8(a,uint32(B)+16))
if m0&4==0{goto ft
}
fu:am= *_i32(a,uint32(B)+4)
an= *_i32(a,uint32(h)+4)
if am<an{goto fv
}
z=an
fw:if z<=0{bB=d6
goto fx
}
d7=bz
i8=d6
d8=by
i9=z
fy:aE= *_i32(a,uint32(d7))
aF= *_i32(a,uint32(d8))
ja=aE^aF
jb=31
d9=(aE-aF^aF|ja^aE)>>(uint(jb)%32)
*_i32(a,uint32(n)+12)=d9
jc= -1
jd=d9^jc
*_i32(a,uint32(n)+12)=jd
ea=(aF^(aE^(aF-aE)|ja))>>(uint(jb)%32)
*_i32(a,uint32(n)+12)=ea
je=ea^jc
*_i32(a,uint32(n)+12)=je
jf=1
jg=je&(d9|i8&jd)|ea&jf
jh=4
ji=i9-jf
if ji!=0{d7=d7+jh
i8=jg
d8=d8+jh
i9=ji
goto fy
}
bB=jg
fx:if am<=an{aG=bB
goto D
}
jr=am-z
if jr&1!=0{goto fz
}
ee=bB
ef=z
fA:if jr==1{aG=ee
goto D
}
bD=bz+ef<<2
ju=am-ef
jv=ee
fB:m4= *_i32(a,uint32(bD))
if m4!=0{goto fC
}
bE= -1
fD: *_i32(a,uint32(n)+12)=bE
jw= -1
jx=bE^jw
*_i32(a,uint32(n)+12)=jx
m5= *_i32(a,uint32(bD+4))
if m5!=0{goto fE
}
bF=jw
fF: *_i32(a,uint32(n)+12)=bF
jy=bF^ -1
*_i32(a,uint32(n)+12)=jy
jz=1
jA=jy&jz|bF&(jx&jz|jv&bE)
jB=ju-2
if jB!=0{bD=bD+8
ju=jB
jv=jA
goto fB
}
aG=jA
D:if an<=am{V=aG
goto i
}
jC=an-z
if jC&1!=0{goto fG
}
eg=aG
eh=z
fH:if jC==1{V=eg
goto i
}
bH=by+eh<<2
jE=an-eh
jF=eg
fI:m7= *_i32(a,uint32(bH))
if m7!=0{goto fJ
}
bI= -1
fK: *_i32(a,uint32(n)+12)=bI
jG= -1
jH=bI^jG
*_i32(a,uint32(n)+12)=jH
m8= *_i32(a,uint32(bH+4))
if m8!=0{goto fL
}
bJ=jG
fM: *_i32(a,uint32(n)+12)=bJ
jI=bJ^ -1
*_i32(a,uint32(n)+12)=jI
jJ=jI|bJ&(jH|jF&bI)
jK=jE-2
if jK!=0{bH=bH+8
jE=jK
jF=jJ
goto fI
}
V=jJ
i:jL=V
fN:if jL<0{ei=B
goto cp
}
goto co
fq:i6=B
goto fr
fs:i7=0
jL=base.B2i32(h==i7)-base.B2i32(B==i7)
goto fN
fO:bA= *_i32(a,uint32(B)+4)
m2= *_i32(a,uint32(h)+4)
jj=bA-m2
if jj!=0{V=jj
goto i
}
eb=0
if bA<=eb{V=eb
goto i
}
jk=bA<<2-4
ec=jk+by
jl=bA+1
ed=bz+jk
fP:jm= *_i32(a,uint32(ed))
jn= *_i32(a,uint32(ec))
if jm==jn{goto fQ
}
if uint32(jn)<uint32(jm){goto fR
}
jq= -1
fS:V=jq
goto i
ft:m1=int32(*_u8(a,uint32(h)+16))
if m1&4==0{goto fO
}
goto fu
fv:z=am
goto fw
fQ:jo=4
jp=jl-1
if 2<=jp{ec=ec-jo
jl=jp
ed=ed-jo
goto fP
}
V=eb
goto i
fR:jq=1
goto fS
fz:m3= *_i32(a,uint32(bz+z<<2))
if m3!=0{goto fT
}
bC= -1
fU: *_i32(a,uint32(n)+12)=bC
js=bC^ -1
*_i32(a,uint32(n)+12)=js
jt=1
ee=js&jt|bC&bB
ef=z+jt
goto fA
fT:bC=0
goto fU
fC:bE=0
goto fD
fE:bF=0
goto fF
fG:m6= *_i32(a,uint32(by+z<<2))
if m6!=0{goto fV
}
bG= -1
fW: *_i32(a,uint32(n)+12)=bG
jD=bG^ -1
*_i32(a,uint32(n)+12)=jD
eg=jD|bG&aG
eh=z+1
goto fH
fV:bG=0
goto fW
fJ:bI=0
goto fK
fL:bJ=0
goto fM
cq:ne=Fn17366(m,bk,T,T,f,b)
a=m.M
nf=m.ExcPending
if nf!=0{goto a
}
if ne==0{o=i
q=f
goto b
}
ej=I
ek=2
fX:jM=ej+4
el=Fn17288(m,b)
a=m.M
ng=m.ExcPending
if ng!=0{goto a
}
*_i32(a,uint32(jM))=el
if el==0{o=i
q=f
goto b
}
nh= *_i32(a,uint32(ej))
ni=Fn17366(m,el,nh,bk,f,b)
a=m.M
nj=m.ExcPending
if nj!=0{goto a
}
if ni==0{o=i
q=f
goto b
}
if int32(uint32(ek)>>(uint(aj-1)%32))==0{ej=jM
ek=ek+1
goto fX
}
goto cr
cs:aH=E
goto ct
cu:em=0
en=aH-aj
eo=em
ep=aH-ai
eq=i
aI=aH
bK=1
er=em
es=em
fY:if bK==0{goto fZ
}
f0:H=aI-1
if eq!=0{ao=eq
aL=er
goto o
}
et=0
if H<et{eu=et
goto E
}
jN=int32(uint32(H)>>5)
no= *_i32(a,uint32(d)+4)
if no<=jN{eu=et
goto E
}
np= *_i32(a,uint32(d))
nq= *_i32(a,uint32(np+jN<<2))
eu=int32(uint32(nq)>>(uint(H)%32))&1
E:if eu==0{goto f1
}
aJ=ep
f2:ev=0
if aJ<ev{ew=ev
goto F
}
jO=int32(uint32(aJ)>>5)
nr= *_i32(a,uint32(d)+4)
if nr<=jO{ew=ev
goto F
}
ns= *_i32(a,uint32(d))
nt= *_i32(a,uint32(ns+jO<<2))
ew=int32(uint32(nt)>>(uint(aJ)%32))&1
F:ex=aJ+1
if ew==0{aJ=ex
goto f2
}
ey=1
jP=ex-ey
jQ=2
jR=aI-jQ
jS=ex-jQ
if jR<=jS{ao=ey
aL=jP
goto o
}
aK=jR
jT=ey
f3:ez=0
if aK<ez{eA=ez
goto G
}
jU=int32(uint32(aK)>>5)
nu= *_i32(a,uint32(d)+4)
if nu<=jU{eA=ez
goto G
}
nv= *_i32(a,uint32(d))
nw= *_i32(a,uint32(nv+jU<<2))
eA=int32(uint32(nw)>>(uint(aK)%32))&1
G:jV=jT<<1|base.B2i32(eA!=0)
jW=aK-1
if jS<jW{aK=jW
jT=jV
goto f3
}
ao=jV
aL=jP
o:if eo!=0{ap=eo
aO=es
goto p
}
eB=0
if H<eB{eC=eB
goto H
}
jX=int32(uint32(H)>>5)
nx= *_i32(a,uint32(c)+4)
if nx<=jX{eC=eB
goto H
}
ny= *_i32(a,uint32(c))
nz= *_i32(a,uint32(ny+jX<<2))
eC=int32(uint32(nz)>>(uint(H)%32))&1
H:if eC==0{goto f4
}
aM=en
f5:eD=0
if aM<eD{eE=eD
goto I
}
jY=int32(uint32(aM)>>5)
nA= *_i32(a,uint32(c)+4)
if nA<=jY{eE=eD
goto I
}
nB= *_i32(a,uint32(c))
nC= *_i32(a,uint32(nB+jY<<2))
eE=int32(uint32(nC)>>(uint(aM)%32))&1
I:eF=aM+1
if eE==0{aM=eF
goto f5
}
eG=1
jZ=eF-eG
j0=2
j1=aI-j0
j2=eF-j0
if j1<=j2{ap=eG
aO=jZ
goto p
}
aN=j1
j3=eG
f6:eH=0
if aN<eH{eI=eH
goto J
}
j4=int32(uint32(aN)>>5)
nD= *_i32(a,uint32(c)+4)
if nD<=j4{eI=eH
goto J
}
nE= *_i32(a,uint32(c))
nF= *_i32(a,uint32(nE+j4<<2))
eI=int32(uint32(nF)>>(uint(aN)%32))&1
J:j5=j3<<1|base.B2i32(eI!=0)
j6=aN-1
if j2<j6{aN=j6
j3=j5
goto f6
}
ap=j5
aO=jZ
p:if ao==0{goto f7
}
if H!=aL{eK=ao
bL=bK
goto K
}
eJ=0
nG= *_i32(a,uint32(I+128+ao<<1&-4))
nH=Fn17366(m,G,G,nG,f,b)
a=m.M
nI=m.ExcPending
if nI!=0{goto a
}
if nH==0{o=eJ
q=f
goto b
}
eK=eJ
bL=eJ
K:if ap==0{goto f8
}
if H!=aO{eL=ap
eM=bL
goto L
}
j7=0
nJ= *_i32(a,uint32(I+ap<<1&-4))
nK=Fn17366(m,G,G,nJ,f,b)
a=m.M
nL=m.ExcPending
if nL!=0{goto a
}
if nK==0{goto n
}
eL=j7
eM=j7
L:eN=1
if uint32(eN)<uint32(aI){en=en-eN
eo=eL
ep=ep-eN
eq=eK
aI=H
bK=eM
er=aL
es=aO
goto fY
}
goto cv
fZ:nm=Fn17366(m,G,G,G,f,b)
a=m.M
nn=m.ExcPending
if nn!=0{goto a
}
if nm==0{goto n
}
goto f0
f1:ao=0
aL=er
goto o
f4:ap=0
aO=es
goto p
f7:eK=0
bL=bK
goto K
f8:eL=0
eM=bL
goto L
cx:ka= *_i32(a,uint32(b)+36)
if ka!=0{goto f9
}
nP= *_i32(a,uint32(b)+24)
kb=nP-1
*_i32(a,uint32(b)+24)=kb
eQ= *_i32(a,uint32(b)+32)
nQ= *_i32(a,uint32(b)+20)
bM= *_i32(a,uint32(nQ+kb<<2))
if uint32(eQ)<=uint32(bM){goto M
}
kc= *_i32(a,uint32(b)+12)
bN=eQ-bM
*_i32(a,uint32(b)+12)=kc-bN
eR=1
eS=(kc-eR)&15
if bN&eR==0{eT=bN
eU=eS
goto N
}
kd=1
ke=bN-kd
if eS!=0{eT=ke
eU=eS-kd
goto N
}
nR= *_i32(a,uint32(b)+4)
nS= *_i32(a,uint32(nR)+320)
*_i32(a,uint32(b)+4)=nS
eT=ke
eU=15
N:if eQ==bM+eR{goto M
}
eV=eU
kf=eT
ga:if eV==0{goto gb
}
eW=eV-1
gc:if eW!=0{goto gd
}
nV= *_i32(a,uint32(b)+4)
nW= *_i32(a,uint32(nV)+320)
*_i32(a,uint32(b)+4)=nW
kg=15
ge:kh=kf-2
if kh!=0{eV=kg
kf=kh
goto ga
}
M: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=bM
goto z
f9: *_i32(a,uint32(b)+36)=ka-1
goto z
gb:nT= *_i32(a,uint32(b)+4)
nU= *_i32(a,uint32(nT)+320)
*_i32(a,uint32(b)+4)=nU
eW=15
goto gc
gd:kg=eW-1
goto ge
cz:ki=D
goto cA
cB:kj=0
kX=base.B2i32(aq==kj)-base.B2i32(D==kj)
goto cW
gf:bT= *_i32(a,uint32(D)+4)
n3= *_i32(a,uint32(aq)+4)
kv=bT-n3
if kv!=0{W=kv
goto g
}
e4=0
if bT<=e4{W=e4
goto g
}
kw=bT<<2-4
e5=kw+bR
kx=bT+1
e6=bS+kw
gg:ky= *_i32(a,uint32(e6))
kz= *_i32(a,uint32(e5))
if ky==kz{goto gh
}
if uint32(kz)<uint32(ky){goto gi
}
kC= -1
gj:W=kC
goto g
cC:n2=int32(*_u8(a,uint32(aq)+16))
if n2&4==0{goto gf
}
goto cD
cE:A=ar
goto cF
gh:kA=4
kB=kx-1
if 2<=kB{e5=e5-kA
kx=kB
e6=e6-kA
goto gg
}
W=e4
goto g
gi:kC=1
goto gj
cI:n4= *_i32(a,uint32(bS+A<<2))
if n4!=0{goto gk
}
bV= -1
gl: *_i32(a,uint32(p)+12)=bV
kE=bV^ -1
*_i32(a,uint32(p)+12)=kE
kF=1
e7=kE&kF|bV&bU
e8=A+kF
goto cJ
gk:bV=0
goto gl
cL:bX=0
goto cM
cN:bY=0
goto cO
cP:n7= *_i32(a,uint32(bR+A<<2))
if n7!=0{goto gm
}
bZ= -1
gn: *_i32(a,uint32(p)+12)=bZ
kP=bZ^ -1
*_i32(a,uint32(p)+12)=kP
e9=kP|bZ&aR
fa=A+1
goto cQ
gm:bZ=0
goto gn
cS:b1=0
goto cT
cU:b2=0
goto cV
}
func Fn20341(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var ac,a1,ad,p,q,d,C,D,e,a2,E,a3,F,a4,G,r int32
var a5,ao,a6,ae,H,a7,a8,a9,ba,ap,aq,bb,af,I,bc,bd int32
var be,bf,ar,bg,ag,J,bh,bi,bj,bk,as,ah,at,ai,au,av int32
var bl,aw,ax,ay,bm,bn,bo,s,i,t,u,v,az,j,h,bp int32
var k,b,bq,l,br,n,bs,aA,bt,bu,bv,bw,aB,aC,bx,by int32
var bz,bA,aD,aj,w,K,g,bB,bC,bD,bE,aE,aF,aG,aH,bF int32
var aI,aJ,aK,L,bG,bH,bI,bJ,aL,aM,aN,aO,aP,ak,bK,N int32
var bL,bM,bN,bO,aQ,aR,al,bP,O,bQ,bR,bS,bT,aS,bU,P int32
var bV,bW,bX,bY,aT,am,aU,an,aV,aW,bZ,aX,aY,aZ,x,b0 int32
var y,b1,z,b2,A,B,a0,b3,c,b4,b5,b6,Q,R,b7,S int32
var f,b8,T,U,b9,V,W,ca,o,X,cb,cc,cd,ce,Y,cf int32
var cg,ch,ci,Z,cj,ck,cl,cm,aa,cn,ab,co,cp,cq,cr,cs int32
var ct,cu,cv,cw,cx,cy int32
if l0==0{}else{if l1==0{}else{if l2==0{}else{ac= *_i32(a,uint32(l2)+272)
if 16<uint32(ac){}else{if int32(1)<<(uint(ac)%32)&86016==0{}else{a1= *_i32(a,uint32(l2)+12)
ad= *_i32(a,uint32(l0)+12)
p=16
q= -16711936
d=8
C=a1^(int32(uint32((ad^base.I32_rotr(ad,p))&q)>>(uint(d)%32))^base.I32_rotr(ad,d))
D=14
e=1020
a2= *_i32(a,uint32(int32(uint32(C)>>(uint(D)%32))&e)+uint32(_consts[42]))
E=22
a3= *_i32(a,uint32(int32(uint32(C)>>(uint(E)%32))&e)+uint32(_consts[43]))
F=6
a4= *_i32(a,uint32(int32(uint32(C)>>(uint(F)%32))&e)+uint32(_consts[44]))
G=255
r=2
a5= *_i32(a,uint32(C&G<<(uint(r)%32))+uint32(_consts[45]))
ao=a2^a3^a4^a5
a6= *_i32(a,uint32(l2)+8)
ae= *_i32(a,uint32(l0)+8)
H=a6^(int32(uint32((ae^base.I32_rotr(ae,p))&q)>>(uint(d)%32))^base.I32_rotr(ae,d))
a7= *_i32(a,uint32(int32(uint32(H)>>(uint(D)%32))&e)+uint32(_consts[42]))
a8= *_i32(a,uint32(int32(uint32(H)>>(uint(E)%32))&e)+uint32(_consts[43]))
a9= *_i32(a,uint32(int32(uint32(H)>>(uint(F)%32))&e)+uint32(_consts[44]))
ba= *_i32(a,uint32(H&G<<(uint(r)%32))+uint32(_consts[45]))
ap=a7^a8^a9^ba
aq=ao^ap
bb= *_i32(a,uint32(l2)+4)
af= *_i32(a,uint32(l0)+4)
I=bb^(int32(uint32((af^base.I32_rotr(af,p))&q)>>(uint(d)%32))^base.I32_rotr(af,d))
bc= *_i32(a,uint32(int32(uint32(I)>>(uint(D)%32))&e)+uint32(_consts[42]))
bd= *_i32(a,uint32(int32(uint32(I)>>(uint(E)%32))&e)+uint32(_consts[43]))
be= *_i32(a,uint32(int32(uint32(I)>>(uint(F)%32))&e)+uint32(_consts[44]))
bf= *_i32(a,uint32(I&G<<(uint(r)%32))+uint32(_consts[45]))
ar=bc^bd^be^bf^ap
bg= *_i32(a,uint32(l2))
ag= *_i32(a,uint32(l0))
J=bg^(int32(uint32((ag^base.I32_rotr(ag,p))&q)>>(uint(d)%32))^base.I32_rotr(ag,d))
bh= *_i32(a,uint32(int32(uint32(J)>>(uint(D)%32))&e)+uint32(_consts[42]))
bi= *_i32(a,uint32(int32(uint32(J)>>(uint(E)%32))&e)+uint32(_consts[43]))
bj= *_i32(a,uint32(int32(uint32(J)>>(uint(F)%32))&e)+uint32(_consts[44]))
bk= *_i32(a,uint32(J&G<<(uint(r)%32))+uint32(_consts[45]))
as=bh^bi^bj^bk
ah=ar^as
at=base.I32_rotl(aq^ah,p)
ai=ar^ao
au=int32(uint32((ai^base.I32_rotr(ai,p))&q)>>(uint(d)%32))^base.I32_rotr(ai,d)
av=at^au
bl= *_i32(a,uint32(l2)+24)
aw=aq^as
ax=aw<<(uint(d)%32)&q|int32(uint32(aw)>>(uint(d)%32))&16711935^at
ay=ax^ah
bm= *_i32(a,uint32(l2)+16)
bn= *_i32(a,uint32(l2)+28)
bo= *_i32(a,uint32(l2)+20)
s=av^bl^ay
i=l2+44
t=ay^bm
u=bn^au^ax
v=bo^ah^av
az=ac+r
for{j=255
h=2
bp= *_i32(a,uint32(u&j<<(uint(h)%32))+uint32(_consts[42]))
k=6
b=1020
bq= *_i32(a,uint32(int32(uint32(u)>>(uint(k)%32))&b)+uint32(_consts[43]))
l=14
br= *_i32(a,uint32(int32(uint32(u)>>(uint(l)%32))&b)+uint32(_consts[45]))
n=22
bs= *_i32(a,uint32(int32(uint32(u)>>(uint(n)%32))&b)+uint32(_consts[44]))
aA=bp^(bq^(br^bs))
bt= *_i32(a,uint32(s&j<<(uint(h)%32))+uint32(_consts[42]))
bu= *_i32(a,uint32(int32(uint32(s)>>(uint(k)%32))&b)+uint32(_consts[43]))
bv= *_i32(a,uint32(int32(uint32(s)>>(uint(l)%32))&b)+uint32(_consts[45]))
bw= *_i32(a,uint32(int32(uint32(s)>>(uint(n)%32))&b)+uint32(_consts[44]))
aB=bt^(bu^(bv^bw))
aC=aA^aB
bx= *_i32(a,uint32(t&j<<(uint(h)%32))+uint32(_consts[42]))
by= *_i32(a,uint32(int32(uint32(t)>>(uint(k)%32))&b)+uint32(_consts[43]))
bz= *_i32(a,uint32(int32(uint32(t)>>(uint(l)%32))&b)+uint32(_consts[45]))
bA= *_i32(a,uint32(int32(uint32(t)>>(uint(n)%32))&b)+uint32(_consts[44]))
aD=bx^(by^(bz^bA))
aj=aC^aD
w=16
K= -16711936
g=8
bB= *_i32(a,uint32(v&j<<(uint(h)%32))+uint32(_consts[42]))
bC= *_i32(a,uint32(int32(uint32(v)>>(uint(k)%32))&b)+uint32(_consts[43]))
bD= *_i32(a,uint32(int32(uint32(v)>>(uint(l)%32))&b)+uint32(_consts[45]))
bE= *_i32(a,uint32(int32(uint32(v)>>(uint(n)%32))&b)+uint32(_consts[44]))
aE=bB^(bC^(bD^bE))^aB
aF=aE^aD
aG=aC^aF
aH=int32(uint32((aj^base.I32_rotr(aj,w))&K)>>(uint(g)%32))^base.I32_rotr(aj,g)^aG
bF= *_i32(a,uint32(i))
aI=aE^aA
aJ=16711935
aK=aI<<(uint(g)%32)&K|int32(uint32(aI)>>(uint(g)%32))&aJ
L=aH^bF^aK
bG= *_i32(a,uint32(int32(uint32(L)>>(uint(l)%32))&b)+uint32(_consts[42]))
bH= *_i32(a,uint32(int32(uint32(L)>>(uint(n)%32))&b)+uint32(_consts[43]))
bI= *_i32(a,uint32(int32(uint32(L)>>(uint(k)%32))&b)+uint32(_consts[44]))
bJ= *_i32(a,uint32(L&j<<(uint(h)%32))+uint32(_consts[45]))
aL=bG^bH^bI^bJ
aM=aK^aG
aN=base.I32_rotl(aF,w)
aO=aH^aN
aP=12
ak=i-aP
bK= *_i32(a,uint32(ak+g))
N=aM^(aO^bK)
bL= *_i32(a,uint32(int32(uint32(N)>>(uint(l)%32))&b)+uint32(_consts[42]))
bM= *_i32(a,uint32(int32(uint32(N)>>(uint(n)%32))&b)+uint32(_consts[43]))
bN= *_i32(a,uint32(int32(uint32(N)>>(uint(k)%32))&b)+uint32(_consts[44]))
bO= *_i32(a,uint32(N&j<<(uint(h)%32))+uint32(_consts[45]))
aQ=bL^bM^bN^bO
aR=aL^aQ
al=4
bP= *_i32(a,uint32(ak+al))
O=bP^aN^aM
bQ= *_i32(a,uint32(int32(uint32(O)>>(uint(l)%32))&b)+uint32(_consts[42]))
bR= *_i32(a,uint32(int32(uint32(O)>>(uint(n)%32))&b)+uint32(_consts[43]))
bS= *_i32(a,uint32(int32(uint32(O)>>(uint(k)%32))&b)+uint32(_consts[44]))
bT= *_i32(a,uint32(O&j<<(uint(h)%32))+uint32(_consts[45]))
aS=bQ^bR^bS^bT^aQ
bU= *_i32(a,uint32(ak))
P=aO^bU
bV= *_i32(a,uint32(int32(uint32(P)>>(uint(l)%32))&b)+uint32(_consts[42]))
bW= *_i32(a,uint32(int32(uint32(P)>>(uint(n)%32))&b)+uint32(_consts[43]))
bX= *_i32(a,uint32(int32(uint32(P)>>(uint(k)%32))&b)+uint32(_consts[44]))
bY= *_i32(a,uint32(P&j<<(uint(h)%32))+uint32(_consts[45]))
aT=bV^bW^bX^bY
am=aS^aT
aU=base.I32_rotl(aR^am,w)
an=aS^aL
aV=int32(uint32((an^base.I32_rotr(an,w))&K)>>(uint(g)%32))^base.I32_rotr(an,g)
aW=aU^aV
bZ= *_i32(a,uint32(i+aP))
aX=aT^aR
aY=aX<<(uint(g)%32)&K|int32(uint32(aX)>>(uint(g)%32))&aJ^aU
aZ=aY^am
x=aW^bZ^aZ
b0= *_i32(a,uint32(i+al))
y=aZ^b0
b1= *_i32(a,uint32(i+w))
z=b1^aV^aY
b2= *_i32(a,uint32(i+g))
A=b2^am^aW
B=i+32
a0=az-h
if uint32(al)<uint32(a0){s=x
i=B
t=y
u=z
v=A
az=a0
continue
}
break
break
}
b3= *_i32(a,uint32(B-12))
c=8
b4= *_i32(a,uint32(B-c))
b5= *_i32(a,uint32(B-4))
b6= *_i32(a,uint32(B))
Q=255
R=2
b7=int32(*_u8(a,uint32(z&Q<<(uint(R)%32))+uint32(_consts[42])))
S=6
f=1020
b8= *_i32(a,uint32(int32(uint32(z)>>(uint(S)%32))&f)+uint32(_consts[43]))
T=65280
U=14
b9= *_i32(a,uint32(int32(uint32(z)>>(uint(U)%32))&f)+uint32(_consts[45]))
V=16711680
W=22
ca= *_i32(a,uint32(int32(uint32(z)>>(uint(W)%32))&f)+uint32(_consts[44]))
o=24
X=b6^(b7|(b8<<(uint(c)%32)&T|(b9<<(uint(c)%32)&V|ca<<(uint(o)%32))))
*_u8(a,uint32(l1)+15)=uint8(X)
cb=int32(*_u8(a,uint32(x&Q<<(uint(R)%32))+uint32(_consts[42])))
cc= *_i32(a,uint32(int32(uint32(x)>>(uint(S)%32))&f)+uint32(_consts[43]))
cd= *_i32(a,uint32(int32(uint32(x)>>(uint(U)%32))&f)+uint32(_consts[45]))
ce= *_i32(a,uint32(int32(uint32(x)>>(uint(W)%32))&f)+uint32(_consts[44]))
Y=b5^(cb|(cc<<(uint(c)%32)&T|(cd<<(uint(c)%32)&V|ce<<(uint(o)%32))))
*_u8(a,uint32(l1)+11)=uint8(Y)
cf=int32(*_u8(a,uint32(A&Q<<(uint(R)%32))+uint32(_consts[42])))
cg= *_i32(a,uint32(int32(uint32(A)>>(uint(S)%32))&f)+uint32(_consts[43]))
ch= *_i32(a,uint32(int32(uint32(A)>>(uint(U)%32))&f)+uint32(_consts[45]))
ci= *_i32(a,uint32(int32(uint32(A)>>(uint(W)%32))&f)+uint32(_consts[44]))
Z=b4^(cf|(cg<<(uint(c)%32)&T|(ch<<(uint(c)%32)&V|ci<<(uint(o)%32))))
*_u8(a,uint32(l1)+7)=uint8(Z)
cj=int32(*_u8(a,uint32(y&Q<<(uint(R)%32))+uint32(_consts[42])))
ck= *_i32(a,uint32(int32(uint32(y)>>(uint(S)%32))&f)+uint32(_consts[43]))
cl= *_i32(a,uint32(int32(uint32(y)>>(uint(U)%32))&f)+uint32(_consts[45]))
cm= *_i32(a,uint32(int32(uint32(y)>>(uint(W)%32))&f)+uint32(_consts[44]))
aa=b3^(cj|(ck<<(uint(c)%32)&T|(cl<<(uint(c)%32)&V|cm<<(uint(o)%32))))
*_u8(a,uint32(l1)+3)=uint8(aa)
cn=int32(uint32(X)>>(uint(c)%32))
*_u8(a,uint32(l1)+14)=uint8(cn)
ab=16
co=int32(uint32(X)>>(uint(ab)%32))
*_u8(a,uint32(l1)+13)=uint8(co)
cp=int32(uint32(X)>>(uint(o)%32))
*_u8(a,uint32(l1)+12)=uint8(cp)
cq=int32(uint32(Y)>>(uint(c)%32))
*_u8(a,uint32(l1)+10)=uint8(cq)
cr=int32(uint32(Y)>>(uint(ab)%32))
*_u8(a,uint32(l1)+9)=uint8(cr)
cs=int32(uint32(Y)>>(uint(o)%32))
*_u8(a,uint32(l1)+8)=uint8(cs)
ct=int32(uint32(Z)>>(uint(c)%32))
*_u8(a,uint32(l1)+6)=uint8(ct)
cu=int32(uint32(Z)>>(uint(ab)%32))
*_u8(a,uint32(l1)+5)=uint8(cu)
cv=int32(uint32(Z)>>(uint(o)%32))
*_u8(a,uint32(l1)+4)=uint8(cv)
cw=int32(uint32(aa)>>(uint(c)%32))
*_u8(a,uint32(l1)+2)=uint8(cw)
cx=int32(uint32(aa)>>(uint(ab)%32))
*_u8(a,uint32(l1)+1)=uint8(cx)
cy=int32(uint32(aa)>>(uint(o)%32))
*_u8(a,uint32(l1))=uint8(cy)
}
}
}
}
}
return
}
func Fn20459(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var i,bj,bk,bl,ae,af,ag,bm,bn,ah,bo,c,p,ai,q,bp int32
var aj,bq,br,ak,bs,b,al,bt,bu,bv,am,r,E,s,t,bw int32
var bx,by,F,an,ao,G,e,j,k,ap,l,aq,bz,ar,H,bA int32
var I,bB,as,bC,J,u,bD,at,bE,bF,bG,bH,au,av,v,aw int32
var ax,bI,bJ,bK,ay,n,az,aA,bL,aB,K,bM,aC,bN,aD,bO int32
var L,N,aE,bP,aF,bQ,bR,bS,bT,O,aG,aH,bU,f,aI,bV int32
var aJ,bW,bX,bY,bZ,aK,aL,b0,b1,g,b2,P,d,b3,Q,aM int64
var aN,w,aO,aP,x,aQ,y,aR,aS,z,aT,aU,aV,aW,aX,R int64
var A,aY,aZ,B,C,S,T,a0,a1,U,a2,a3,a4,a5,a6,b4 int64
var b5,a7,a8,b6,b7,b8,b9,ca,cb,a9,cc,D,cd,V,ce,cf int64
var cg,ch,W,ba,ci,bb,o,cj,ck,cl,cm,cn,co,bc,h,X int64
var Y,Z,aa,ab,ac,ad,bd,cp,be,cq,cr,bf,cs,bg,ct,cu int64
var bh,bi,cv,cw,cx,cy,cz,cA,cB,cC int64
i=0
aJ=0
bj=m.G0
bk=m.G4
if bj-bk<65536{goto e
}
bl=m.G0
m.G0=bl-32
ae= *_i32(a,uint32(l0)+388)
if ae==0{f=i
goto b
}
af= *_i32(a,uint32(l0)+392)
if af==0{f=i
goto b
}
if uint32(l5)<16{f=i
goto b
}
if l4==0{f=i
goto b
}
if l1==0{f=i
goto b
}
ag=int32(*_u8(a,uint32(l0)+80))
if ag&4==0{f=i
goto b
}
if 16777217<=uint32(l5){goto f
}
c=l0+388
p=l0+32
ai=1
q=int32(uint32(ag)>>(uint(ai)%32))&ai
bp= *_i32(a,uint32(l0)+384)
if bp!=0{goto g
}
ak= *_i32(a,uint32(l0)+404)
if ak!=0{aH=ak
goto d
}
bs=m.G0
b=bs-32
m.G0=b
if uint32(l5)<16{goto h
}
bW= *_i64(a,uint32(p)+8)
*_i64(a,uint32(b)+24)=bW
bX= *_i64(a,uint32(p))
*_i64(a,uint32(b)+16)=bX
al=b+16
bt= *_i32(a,uint32(c)+4)
bu= *_i32(a,uint32(c)+12)
m.T0[bu].(func(*base.Module,int32,int32,int32))(m,al,al,bt)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
if l5&15!=0{goto i
}
am=l5
j:if q!=0{goto k
}
r=am
l:if 16<=uint32(r){goto m
}
e=r
j=l1
k=l4
a5=aJ
a6=aJ
n:if q!=0{goto o
}
a9=int64(*_u8(a,uint32(b)+23))
au=int32(*_u8(a,uint32(b)+31))
cc=int64(*_u8(a,uint32(b)+29))
D=16
cd=int64(*_u8(a,uint32(b)+28))
V=24
ce=int64(*_u8(a,uint32(b)+27))
cf=int64(*_u8(a,uint32(b)+25))
cg=int64(*_u8(a,uint32(b)+24))
ch=int64(*_u8(a,uint32(b)+26))
W=8
ba=32
ci=int64(*_u8(a,uint32(b)+30))
bb=1
o=a9<<63|int64(uint64(base.I64_extend_i32_u(au)|(cc<<(uint(D)%64)|cd<<(uint(V)%64)|(ce|(cf<<(uint(D)%64)|cg<<(uint(V)%64)|ch<<(uint(W)%64)))<<(uint(ba)%64)|ci<<(uint(W)%64)))>>(uint(bb)%64))
cj=int64(*_u8(a,uint32(b)+18))
ck=int64(*_u8(a,uint32(b)+19))
av=int32(*_u8(a,uint32(b)+16))
cl=int64(*_u8(a,uint32(b)+17))
cm=int64(*_u8(a,uint32(b)+20))
cn=int64(*_u8(a,uint32(b)+21))
co=int64(*_u8(a,uint32(b)+22))
bc=int64(uint64(cj<<40|(ck|(base.I64_extend_i32_u(av<<24)|cl<<(uint(D)%64)))<<(uint(ba)%64)|cm<<(uint(V)%64)|cn<<(uint(D)%64)|co<<(uint(W)%64)|a9)>>(uint(bb)%64))
if au&1!=0{goto p
}
h=bc
q:X=56
Y=65280
Z=40
aa=16711680
ab=24
ac=4278190080
ad=8
bd=h<<(uint(X)%64)|h&Y<<(uint(Z)%64)|(h&aa<<(uint(ab)%64)|h&ac<<(uint(ad)%64))|(int64(uint64(h)>>(uint(ad)%64))&ac|int64(uint64(h)>>(uint(ab)%64))&aa|(int64(uint64(h)>>(uint(Z)%64))&Y|int64(uint64(h)>>(uint(X)%64))))
cp= *_i64(a,uint32(k))
*_i64(a,uint32(b))=bd^cp
v=base.I32_wrap_i64(o)
aw=8
ax=24
be=int64(uint64(o)>>(uint(Z)%64))&Y|(int64(uint64(o)>>(uint(ad)%64))&ac|(int64(uint64(o)>>(uint(ab)%64))&aa|int64(uint64(o)>>(uint(X)%64))))|base.I64_extend_i32_u(v<<(uint(aw)%32)&16711680|v<<(uint(ax)%32)|int32(uint32(v)>>(uint(aw)%32))&65280|int32(uint32(v)>>(uint(ax)%32)))<<32
cq= *_i64(a,uint32(k)+8)
*_i64(a,uint32(b)+8)=be^cq
bI= *_i32(a,uint32(c))
bJ= *_i32(a,uint32(c)+8)
m.T0[bJ].(func(*base.Module,int32,int32,int32))(m,b,b,bI)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
cr= *_i64(a,uint32(b))
bf=cr^bd
*_i64(a,uint32(b))=bf
cs= *_i64(a,uint32(b)+8)
bg=cs^be
*_i64(a,uint32(b)+8)=bg
if e!=0{goto r
}
bh=bf
bi=bg
s:cv= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b))=bh^cv
cw= *_i64(a,uint32(b)+24)
*_i64(a,uint32(b)+8)=bi^cw
bR= *_i32(a,uint32(c))
bS= *_i32(a,uint32(c)+8)
m.T0[bS].(func(*base.Module,int32,int32,int32))(m,b,b,bR)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
cx= *_i64(a,uint32(b))
cy= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b))=cx^cy
cz= *_i64(a,uint32(b)+8)
cA= *_i64(a,uint32(b)+24)
*_i64(a,uint32(b)+8)=cz^cA
O=j
t:cB= *_i64(a,uint32(b)+8)
*_i64(a,uint32(O)+8)=cB
cC= *_i64(a,uint32(b))
*_i64(a,uint32(O))=cC
u:aG=0
v:m.G0=b+32
if aG==0{goto c
}
f=i
b:aI=f
w:bV=m.G0
m.G0=bV+32
return aI
e:base.Wasm_trap_unreachable()
for{}
f:Fn17928(m)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
Fn17929(m,9122646,142,8667006)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
ah=0
Fn17930(m,57,148,ah,ah)
a=m.M
bo=m.ExcPending
if bo==0{aI=0
goto w
}
a:return 0
c: *_i32(a,uint32(l2))=l5
f=1
goto b
d:m.T0[aH].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,l4,l1,l5,ae,af,p,q)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
goto c
g:aj= *_i32(a,uint32(l0)+408)
if aj!=0{aH=aj
goto d
}
bq=Fn20297(m,c,p,l4,l1,l5,q)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if bq==0{goto c
}
f=i
goto b
h:aG= -1
goto v
i:am=l5-16
goto j
k:r=l5
goto l
m:bY= *_i64(a,uint32(b)+24)
bZ= *_i64(a,uint32(b)+16)
E=r
s=l1
t=l4
aK=bY
aL=bZ
x:b0= *_i64(a,uint32(t))
*_i64(a,uint32(b))=b0^aL
b1= *_i64(a,uint32(t)+8)
*_i64(a,uint32(b)+8)=b1^aK
bw= *_i32(a,uint32(c))
bx= *_i32(a,uint32(c)+8)
m.T0[bx].(func(*base.Module,int32,int32,int32))(m,b,b,bw)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
g= *_i64(a,uint32(b)+16)
b2= *_i64(a,uint32(b))
P=g^b2
*_i64(a,uint32(s))=P
d= *_i64(a,uint32(b)+24)
b3= *_i64(a,uint32(b)+8)
Q=d^b3
*_i64(a,uint32(s)+8)=Q
*_i64(a,uint32(b))=P
*_i64(a,uint32(b)+8)=Q
if E==16{goto u
}
aM=56
aN=g<<(uint(aM)%64)
w=65280
aO=40
aP=aN|g&w<<(uint(aO)%64)
x=16711680
aQ=24
y=4278190080
aR=8
aS=int64(uint64(g)>>(uint(aM)%64))
z=aP|(g&x<<(uint(aQ)%64)|g&y<<(uint(aR)%64))|(int64(uint64(g)>>(uint(aR)%64))&y|int64(uint64(g)>>(uint(aQ)%64))&x|(aS|int64(uint64(g)>>(uint(aO)%64))&w))
aT=int64(uint64(z)>>25)
aU=int64(uint64(z)>>9)
aV=int64(uint64(aN)>>57)
if d&72057594037927936==0{goto y
}
aW=aV^225
z:aX=aT&x|aU&y|(aT&255|(aU&w|(z<<7&x|z<<23&y)))<<32|int64(uint64(aP)>>41)&w|aW
*_i64(a,uint32(b)+16)=aX
R=56
A=65280
aY=40
aZ=d<<(uint(R)%64)|d&A<<(uint(aY)%64)
B=16711680
C=24
S=4278190080
T=8
a0=aZ|(d&B<<(uint(C)%64)|d&S<<(uint(T)%64))|(int64(uint64(d)>>(uint(T)%64))&S|int64(uint64(d)>>(uint(C)%64))&B|(int64(uint64(d)>>(uint(aY)%64))&A|int64(uint64(d)>>(uint(R)%64))))
a1=int64(uint64(a0)>>1)
U=aS<<63|a1
a2=int64(uint64(U)>>(uint(C)%64))
a3=int64(uint64(U)>>(uint(T)%64))
a4=a2&B|a3&S|(a2&255|(a3&A|(a0<<7&B|a1<<(uint(C)%64))))<<32|int64(uint64(aZ)>>41)&A|int64(uint64(U)>>(uint(R)%64))
*_i64(a,uint32(b)+24)=a4
F=16
an=t+F
ao=s+F
G=E-F
if 15<uint32(G){E=G
s=ao
t=an
aK=a4
aL=aX
goto x
}
e=G
j=ao
k=an
a5=P
a6=Q
goto n
y:aW=aV
goto z
o:if e!=0{goto A
}
a7=a5
a8=a6
B:b6= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b))=a7^b6
b7= *_i64(a,uint32(b)+24)
*_i64(a,uint32(b)+8)=a8^b7
bF= *_i32(a,uint32(c))
bG= *_i32(a,uint32(c)+8)
m.T0[bG].(func(*base.Module,int32,int32,int32))(m,b,b,bF)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
b8= *_i64(a,uint32(b))
b9= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b))=b8^b9
ca= *_i64(a,uint32(b)+8)
cb= *_i64(a,uint32(b)+24)
*_i64(a,uint32(b)+8)=ca^cb
O=j-16
goto t
A:ap=0
if e!=1{goto C
}
u=ap
D:bD=int32(*_u8(a,uint32(k+u)))
at=b+u
bE=int32(*_u8(a,uint32(at)))
*_u8(a,uint32(j+u))=uint8(bE)
*_u8(a,uint32(at))=uint8(bD)
E:b4= *_i64(a,uint32(b)+8)
b5= *_i64(a,uint32(b))
a7=b5
a8=b4
goto B
C:l=ap
F:aq=k+l
bz=int32(*_u8(a,uint32(aq)))
ar=j+l
H=b+l
bA=int32(*_u8(a,uint32(H)))
*_u8(a,uint32(ar))=uint8(bA)
*_u8(a,uint32(H))=uint8(bz)
I=1
bB=int32(*_u8(a,uint32(aq+I)))
as=H+I
bC=int32(*_u8(a,uint32(as)))
*_u8(a,uint32(ar+I))=uint8(bC)
*_u8(a,uint32(as))=uint8(bB)
J=l+2
if e&14!=J{l=J
goto F
}
if e&1==0{goto E
}
u=J
goto D
p:h=bc&72057594037927935|base.I64_extend_i32_u(int32(uint32(av&254)>>1)^225)<<56
goto q
r:ay=0
if e!=1{goto G
}
N=ay
H:aE=N+16
bP=int32(*_u8(a,uint32(k+aE)))
aF=b+N
bQ=int32(*_u8(a,uint32(aF)))
*_u8(a,uint32(aE+j))=uint8(bQ)
*_u8(a,uint32(aF))=uint8(bP)
I:ct= *_i64(a,uint32(b)+8)
cu= *_i64(a,uint32(b))
bh=cu
bi=ct
goto s
G:n=ay
J:az=k+n
aA=16
bL=int32(*_u8(a,uint32(az+aA)))
aB=j+n
K=b+n
bM=int32(*_u8(a,uint32(K)))
*_u8(a,uint32(aB+aA))=uint8(bM)
*_u8(a,uint32(K))=uint8(bL)
aC=17
bN=int32(*_u8(a,uint32(az+aC)))
aD=K+1
bO=int32(*_u8(a,uint32(aD)))
*_u8(a,uint32(aB+aC))=uint8(bO)
*_u8(a,uint32(aD))=uint8(bN)
L=n+2
if e&14!=L{n=L
goto J
}
if e&1==0{goto I
}
N=L
goto H
}
func Fn20649(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,a0,a1,a2,b,y,V,z,a3,a4,W,X,Y,a5,a6,a7 int32
var a8,Z,A,r,B,a9,aa,ab,C,ba,D,ac,E,ad,bb,bc int32
var bd,ae,F,af,be,bf,bg,ag,bh,bi,ah,G,bj,e,H,I int32
var s,J,t,K,bk,ai,u,h,aj,l,ak,al,i,L,j,am int32
var k,an,ao,N,ap,aq,ar,O,as,at,au,P,av,aw,ax,Q int32
var ay,az,aA,R,aB,aC,aD,S,aE,aF,aG,T,aH,aI,aJ,bl int32
var bm,U,bn,f,bo,p,bp,n,q,bq,o,br,bs,bt,aK,aL int32
var bu,bv,bw,bx,aM,v,by,aN,w,aO,aP,bz,aQ,bA,aR,bB int32
var bC,aS,aT,aU,bD,bE,bF,bG,bH,bI,bJ,bK,bL,bM,bN,bO int32
var g,aV,bP,bQ,aW,aX,aY,aZ,bR,bS,bT,bU,bV,bW,d int32
var bX,bY,bZ,b0,b1,b2,b3,b4,b5,b6,b7,b8,b9,ca,cb,cc int64
var x,cd,ce,cf,cg,ch,ci,cj,ck,cl,cm,cn,co,cp,cq,cr int64
var cs int64
c=0
a0=m.G0
a1=m.G4
if a0-a1<65536{goto h
}
a2=m.G0
b=a2-96
m.G0=b
y= *_i32(a,uint32(l0)+4)
V= *_i32(a,uint32(y)+28)
z= *_i32(a,uint32(y)+24)
a3= *_i32(a,uint32(l0)+152)
Fn18836(m,a3,32,9122885,773)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
W=0
*_i32(a,uint32(l0)+152)=W
X= *_i32(a,uint32(l0)+148)
if l1!=X{goto i
}
Y=W
j:if Y!=0{d=c
goto b
}
a5= *_i32(a,uint32(l0)+144)
if a5!=0{d=c
goto b
}
a6= *_i32(a,uint32(l0)+4)
a7= *_i32(a,uint32(a6)+48)
if l2!=a7{d=c
goto b
}
a8= *_i32(a,uint32(l0)+184)
if a8!=0{C=c
goto e
}
Z= *_i32(a,uint32(l0)+4)
A= *_i32(a,uint32(Z)+28)
r= *_i32(a,uint32(Z)+24)
B=Fn18724(m,A+r<<1)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
*_i32(a,uint32(l0)+184)=B
if B==0{C=c
goto e
}
*_i32(a,uint32(l0)+180)=r
*_i32(a,uint32(l0)+188)=A
*_i32(a,uint32(l0)+172)=r
aa=10
ab=B+A<<(uint(aa)%32)
*_i32(a,uint32(l0)+176)=ab
*_i32(a,uint32(l0)+168)=ab+r<<(uint(aa)%32)
C=1
e:if C==0{d=c
goto b
}
if l2<0{d=c
goto b
}
ba= *_i32(a,uint32(y)+32)
*_i32(a,uint32(b)+8)=l1
if uint32(l2)<32{d=c
goto b
}
bX= *_i64(a,uint32(l1)+24)
*_i64(a,uint32(l0)+40)=bX
bY= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(l0)+32)=bY
bZ= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(l0)+24)=bZ
b0= *_i64(a,uint32(l1))
*_i64(a,uint32(l0)+16)=b0
if l2<64{d=c
goto b
}
b1= *_i64(a,uint32(l1)+56)
*_i64(a,uint32(l0)+136)=b1
b2= *_i64(a,uint32(l1)+48)
*_i64(a,uint32(l0)+128)=b2
b3= *_i64(a,uint32(l1)+40)
*_i64(a,uint32(l0)+120)=b3
b4= *_i64(a,uint32(l1)+32)
*_i64(a,uint32(l0)+112)=b4
if l2<128{d=c
goto b
}
if ba==4{goto k
}
D=12906
l:b5= *_i64(a,uint32(l1)+120)
*_i64(a,uint32(b)+72)=b5
b6= *_i64(a,uint32(l1)+112)
*_i64(a,uint32(b)+64)=b6
b7= *_i64(a,uint32(l1)+104)
*_i64(a,uint32(b)+56)=b7
b8= *_i64(a,uint32(l1)+96)
*_i64(a,uint32(b)+48)=b8
b9= *_i64(a,uint32(l1)+88)
*_i64(a,uint32(b)+40)=b9
ca= *_i64(a,uint32(l1)+80)
*_i64(a,uint32(b)+32)=ca
cb= *_i64(a,uint32(l1)+72)
*_i64(a,uint32(b)+24)=cb
cc= *_i64(a,uint32(l1)+64)
*_i64(a,uint32(b)+16)=cc
ac=128
*_i32(a,uint32(b)+12)=l2-ac
*_i32(a,uint32(b)+4)=l1+ac
if V!=0{goto m
}
n:if z!=0{goto o
}
p:bl= *_i32(a,uint32(b)+12)
if bl!=0{d=c
goto b
}
bm= *_i32(a,uint32(l0)+148)
if bm!=0{goto f
}
U=Fn18826(m,l2,9122885,809)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
*_i32(a,uint32(l0)+148)=U
if U==0{d=c
goto b
}
if l2==0{goto f
}
base.MemoryCopy(m,U,l1,l2)
f:f=0
bo=m.G0
p=bo-16
m.G0=p
bp= *_i32(a,uint32(l0)+4)
n= *_i32(a,uint32(bp)+24)
q=Fn18720(m,n,1024,8835436,35)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
*_i32(a,uint32(p)+8)=q
if q!=0{goto q
}
aW=f
r:m.G0=p+16
if aW==0{goto g
}
cd= *_i64(a,uint32(b)+16)
ce= *_i64(a,uint32(l0)+48)
cf= *_i64(a,uint32(b)+24)
aX=56
cg= *_i64(a,uint32(l0+aX))
ch= *_i64(a,uint32(b+32))
aY= -64
ci= *_i64(a,uint32(l0-aY))
cj= *_i64(a,uint32(b+40))
aZ=72
ck= *_i64(a,uint32(l0+aZ))
cl= *_i64(a,uint32(b+48))
cm= *_i64(a,uint32(l0+80))
cn= *_i64(a,uint32(b+aX))
co= *_i64(a,uint32(l0+88))
cp= *_i64(a,uint32(b-aY))
cq= *_i64(a,uint32(l0+96))
cr= *_i64(a,uint32(b+aZ))
cs= *_i64(a,uint32(l0+104))
if cd^ce|(cf^cg)|(ch^ci|(cj^ck))|(cl^cm|(cn^co)|(cp^cq|(cr^cs)))!=0{goto g
}
d=1
b:m.G0=b+96
return d
h:base.Wasm_trap_unreachable()
for{}
a:return 0
i:Y=X
goto j
k:D=12905
goto l
d:d=c
goto b
m:E=0
ad=V
s:bb= *_i32(a,uint32(l0)+184)
bc=m.T0[D].(func(*base.Module,int32,int32)int32)(m,bb+E,b+4)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if bc==0{goto d
}
ae=ad-1
if ae!=0{E=E+1024
ad=ae
goto s
}
goto n
o:F=0
af=z
t:be= *_i32(a,uint32(l0)+176)
bf=m.T0[D].(func(*base.Module,int32,int32)int32)(m,be+F,b+4)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if bf==0{goto d
}
ag=af-1
if ag!=0{F=F+1024
af=ag
goto t
}
bh= *_i32(a,uint32(l0)+168)
bi= *_i32(a,uint32(b)+12)
ah=bi
G=c
u:bj= *_i32(a,uint32(b)+4)
e=bh+G<<10
H=ah
I=0
v:if uint32(H)<13{d=c
goto b
}
s=13
J=H-s
*_i32(a,uint32(b)+12)=J
t=I+bj
*_i32(a,uint32(b)+4)=t+s
K=12
bk=int32(*_u8(a,uint32(t+K)))
ai=8
u= *_i32(a,uint32(t+ai))
h=4096
x= *_i64(a,uint32(t))
aj=base.I32_wrap_i64(x)
l=8191
ak=aj&l
al=h-ak
i=31
L=al>>(uint(i)%32)
*_i32(a,uint32(b)+92)=L
j= -1
am=L^j
*_i32(a,uint32(b)+92)=am
k=8384513
*_i32(a,uint32(e))=am&al|L&(k-ak)
an=int32(uint32(aj)>>(uint(s)%32))&l
ao=h-an
N=ao>>(uint(i)%32)
*_i32(a,uint32(b)+92)=N
ap=N^j
*_i32(a,uint32(b)+92)=ap
*_i32(a,uint32(e+4))=ap&ao|N&(k-an)
aq=base.I32_wrap_i64(int64(uint64(x)>>26))&l
ar=h-aq
O=ar>>(uint(i)%32)
*_i32(a,uint32(b)+92)=O
as=O^j
*_i32(a,uint32(b)+92)=as
*_i32(a,uint32(e+ai))=as&ar|O&(k-aq)
at=base.I32_wrap_i64(int64(uint64(x)>>39))&l
au=h-at
P=au>>(uint(i)%32)
*_i32(a,uint32(b)+92)=P
av=P^j
*_i32(a,uint32(b)+92)=av
*_i32(a,uint32(e+K))=av&au|P&(k-at)
aw=base.I32_wrap_i64(int64(uint64(x)>>52))|u<<(uint(K)%32)&h
ax=h-aw
Q=ax>>(uint(i)%32)
*_i32(a,uint32(b)+92)=Q
ay=Q^j
*_i32(a,uint32(b)+92)=ay
*_i32(a,uint32(e+16))=ay&ax|Q&(k-aw)
az=int32(uint32(u)>>1)&l
aA=h-az
R=aA>>(uint(i)%32)
*_i32(a,uint32(b)+92)=R
aB=R^j
*_i32(a,uint32(b)+92)=aB
*_i32(a,uint32(e+20))=aB&aA|R&(k-az)
aC=int32(uint32(u)>>14)&l
aD=h-aC
S=aD>>(uint(i)%32)
*_i32(a,uint32(b)+92)=S
aE=S^j
*_i32(a,uint32(b)+92)=aE
*_i32(a,uint32(e+24))=aE&aD|S&(k-aC)
aF=bk<<5|int32(uint32(u)>>27)
aG=h-aF
T=aG>>(uint(i)%32)
*_i32(a,uint32(b)+92)=T
aH=T^j
*_i32(a,uint32(b)+92)=aH
*_i32(a,uint32(e+28))=aH&aG|T&(k-aF)
aI=I+s
if aI!=416{e=e+32
H=J
I=aI
goto v
}
aJ=G+1
if aJ!=z{ah=J
G=aJ
goto u
}
goto p
q: *_i32(a,uint32(p)+12)=n
o=Fn17984(m)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if o==0{g=f
goto c
}
bs= *_i32(a,uint32(l0)+160)
if bs!=0{g=f
goto c
}
bt= *_i32(a,uint32(l0)+4)
aK= *_i32(a,uint32(bt)+24)
aL=Fn18720(m,aK,1024,8835436,35)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
*_i32(a,uint32(l0)+160)=aL
if aL==0{g=f
goto c
}
*_i32(a,uint32(l0)+164)=aK
bv=Fn20673(m,l0,o,l0+160,p+8)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
if bv==0{g=f
goto c
}
bx= *_i32(a,uint32(l0)+172)
if n!=bx{g=f
goto c
}
if n!=0{goto w
}
x:bD=Fn20645(m,l0)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
if bD==0{g=f
goto c
}
bF= *_i32(a,uint32(l0)+144)
bG= *_i32(a,uint32(l0)+4)
bH= *_i32(a,uint32(bG)+52)
bI= *_i32(a,uint32(l0)+12)
bJ=Fn17987(m,o,bI,0)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if bJ!=1{g=f
goto c
}
bL=Fn17992(m,o,bF,bH)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
if bL!=1{g=f
goto c
}
bN=Fn17997(m,o,l0+48,64)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
g=base.B2i32(bN==1)
c:aV=n<<10
if aV!=0{goto y
}
z:Fn18829(m,q,8835436,53)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
Fn17985(m,o)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
aW=g
goto r
w:aM=n
v=0
A:by= *_i32(a,uint32(l0)+168)
aN=0
w=aN
aO=aN
B:aP=q+v+w
bz=int32(*_u8(a,uint32(aP)))
aQ=by+v+w
bA=int32(*_u8(a,uint32(aQ)))
aR=1
bB=int32(*_u8(a,uint32(aP+aR)))
bC=int32(*_u8(a,uint32(aQ+aR)))
aS=aO|(bz^bA)|(bB^bC)
aT=w+2
if 1024!=aT{w=aT
aO=aS
goto B
}
if aS!=0{g=f
goto c
}
aU=aM-1
if aU!=0{aM=aU
v=v+1024
goto A
}
goto x
y:base.MemoryFill(m,q,int32(0),aV)
goto z
g:Fn17928(m)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
Fn17929(m,9122885,820,8983448)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
bT= *_i32(a,uint32(l0)+4)
bU= *_i32(a,uint32(bT))
*_i32(a,uint32(b))=bU
Fn17930(m,57,158,8471850,b)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
Fn20670(m,l0)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
goto d
goto d
}
func Fn20916(m*base.Module,l0 int32)int32{a:=m.M
var d,a1,b,a2,a3,A,a4,o,q,a5,a6,a7,a8,a9,e,ba int32
var bb,r,bc,bd,s,be,ac,t,bf,ad,bg,c,bh,f,u,bi int32
var bj,v,bk,bl,bm,B,ae,bn,bo,bp,bq,br,C,af,ag,ah int32
var D,w,E,F,l,G,H,I,ai,bs,aj,ak,al,am,an,ao int32
var ap,aq,J,ar,as,bt,bu,bv,at,au,K,av,aw,ax,ay,L int32
var az,aA,bw,N,O,P,n,Q,R,aB,aC,bx,aD,aE,aF,aG int32
var aH,aI,aJ,aK,S,aL,aM,by,bz,bA,aN,aO,T,aP,aQ,aR int32
var aS,U,aT,aU,bB,V,aV,bC,bD,bE,bF,bG,bH,W,aW,k int32
var x,y,aX,aY,X,Y,bI,bJ,aZ,bK,bL,bM,a0,bN,bO,bP int32
var z,p,g,h,bQ,bR,bS,bT,bU,bV,bW,bX,bY,bZ,b0,b1 int32
var b2,i int32
var b3,b4,b5,b6,b7,b8,b9,ca,j,cb,cc,cd,ce,cf,cg,ch int64
var ci,Z,aa,ab,cj,ck,cl,cm,cn,co,cp,cq int64
d=0
a1=m.G0
b=a1+ -64
m.G0=b
if l0==d{i=d
goto b
}
a2= *_i32(a,uint32(l0)+32)
if a2!=0{i=d
goto b
}
a3= *_i32(a,uint32(l0)+124)
if a3!=0{i=d
goto b
}
A= *_i32(a,uint32(l0))
a4= *_i32(a,uint32(l0)+120)
if a4!=0{goto i
}
a6= *_i32(a,uint32(l0)+4)
a7= *_i32(a,uint32(A)+52)
a8=Fn19278(m,a6,b,64,a7)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if a8<=0{i=d
goto b
}
j:e=Fn17984(m)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if e==0{i=d
goto b
}
bb= *_i32(a,uint32(A)+16)
r=Fn18826(m,bb,9126479,1944)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
bd= *_i32(a,uint32(A)+8)
s=Fn18826(m,bd,9126479,1945)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if r==0{goto d
}
if s==0{goto d
}
ac=0
*_i32(a,uint32(l0)+48)=ac
*_i32(a,uint32(l0)+40)=s
*_i32(a,uint32(l0)+32)=r
*_i32(a,uint32(l0)+28)=l0+88
*_i32(a,uint32(l0)+24)=l0+56
t= *_i32(a,uint32(l0))
bf= *_i32(a,uint32(t)+40)
j=0
*_i64(a,uint32(l0)+56)=j
*_i64(a,uint32(l0)+64)=j
*_i64(a,uint32(l0)+72)=j
*_i64(a,uint32(l0)+80)=j
*_i64(a,uint32(l0)+88)=j
*_i64(a,uint32(l0)+96)=j
*_i64(a,uint32(l0)+104)=j
*_i64(a,uint32(l0)+112)=j
ad=bf<<9
*_i32(a,uint32(l0)+44)=s+ad
*_i32(a,uint32(l0)+36)=ad+r
bg=m.G0
c=bg-528
m.G0=c
bh= *_i32(a,uint32(t)+32)
f= *_i32(a,uint32(t)+40)
*_u8(a,uint32(c)+48)=uint8(f)
*_u8(a,uint32(c)+15)=uint8(ac)
cb= *_i64(a,uint32(b))
*_i64(a,uint32(c)+16)=cb
cc= *_i64(a,uint32(b)+8)
*_i64(a,uint32(c)+24)=cc
cd= *_i64(a,uint32(b)+16)
*_i64(a,uint32(c)+32)=cd
ce= *_i64(a,uint32(b)+24)
*_i64(a,uint32(c)+40)=ce
u=1
bi=Fn20917(m,c- -64,c+16,33,e,l0)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if bi==0{g=u
h=d
goto c
}
v= *_i32(a,uint32(l0)+24)
cf= *_i64(a,uint32(c)+88)
*_i64(a,uint32(v)+24)=cf
cg= *_i64(a,uint32(c)+80)
*_i64(a,uint32(v)+16)=cg
ch= *_i64(a,uint32(c)+72)
*_i64(a,uint32(v)+8)=ch
ci= *_i64(a,uint32(c)+64)
*_i64(a,uint32(v))=ci
bk=Fn20914(m,e,l0)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
if bk==0{g=u
h=d
goto c
}
bm= *_i32(a,uint32(l0)+40)
if bh==1454{goto k
}
B=13117
l:ae=c+96
bn=Fn20920(m,bm,B,c+15,ae,f,e,l0)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if bn==0{g=u
h=d
goto c
}
bp= *_i32(a,uint32(l0)+32)
bq=Fn20920(m,bp,B,c+15,ae,f,e,l0)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if bq==0{g=u
h=d
goto c
}
C= *_i32(a,uint32(l0)+32)
if 0<f{goto m
}
n:bC= *_i32(a,uint32(l0))
bD= *_i32(a,uint32(bC)+40)
bE= *_i32(a,uint32(l0)+28)
bF= *_i32(a,uint32(l0)+16)
bG=Fn17991(m,e,bF)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if bG==0{goto e
}
W=C
o:aW=0
k=aW
x=c+128
y=aW
Z=0
p:aX=k+12
aa=int64(*_u16(a,uint32(W+y)))
if k<=51{goto q
}
*_i64(a,uint32(x))=aa<<(uint(base.I64_extend_i32_u(k))%64)|Z
aY=x+8
if aX==64{goto r
}
X=aY
ab=int64(uint64(aa)>>(uint(base.I64_extend_i32_u(64-k))%64))
Y=k-52
f:if uint32(y)<510{k=Y
x=X
y=y+2
Z=ab
goto p
}
bI=Fn17992(m,e,c+128,384)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
if bI==0{goto e
}
aZ=W+512
if uint32(aZ)<uint32(C+bD<<9){W=aZ
goto o
}
bK= *_i32(a,uint32(l0)+24)
bL=Fn17992(m,e,bK,32)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
if bL!=0{goto s
}
e:g=1
h=d
c:Fn18832(m,c+16,33)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
Fn18832(m,c- -64,64)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
if g!=0{goto t
}
g:m.G0=c+528
Fn18832(m,b,64)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
Fn17985(m,e)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
if h==0{goto h
}
i=1
b:m.G0=b- -64
return i
i:o= *_i32(a,uint32(l0)+48)
if o==0{i=d
goto b
}
b3= *_i64(a,uint32(o)+24)
*_i64(a,uint32(b)+24)=b3
b4= *_i64(a,uint32(o)+16)
*_i64(a,uint32(b)+16)=b4
b5= *_i64(a,uint32(o)+8)
*_i64(a,uint32(b)+8)=b5
b6= *_i64(a,uint32(o))
*_i64(a,uint32(b))=b6
q= *_i32(a,uint32(l0)+44)
b7= *_i64(a,uint32(q))
*_i64(a,uint32(b)+32)=b7
b8= *_i64(a,uint32(q)+8)
*_i64(a,uint32(b)+40)=b8
b9= *_i64(a,uint32(q)+16)
*_i64(a,uint32(b)+48)=b9
ca= *_i64(a,uint32(q)+24)
*_i64(a,uint32(b)+56)=ca
Fn20904(m,l0)
a=m.M
a5=m.ExcPending
if a5==0{goto j
}
a:return 0
h:Fn20904(m,l0)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
i=0
goto b
d:Fn18829(m,r,9126479,1587)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
Fn18829(m,s,9126479,1588)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
Fn18832(m,b,64)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
Fn17985(m,e)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
goto h
k:B=13116
goto l
m:af= *_i32(a,uint32(l0)+40)
ag= *_i32(a,uint32(l0)+36)
ah=f<<9
D=f
w=C
E=ag
F=ag+ah
u:l=0
G=24445840
v:H=l+w
I=2
ai=H+I
bs=int32(*_u16(a,uint32(ai)))
aj=l+af
ak=int32(*_u16(a,uint32(aj+I)))
al=l+E
am=int32(*_u16(a,uint32(al)))
an=int32(*_u16(a,uint32(al+I)))
ao=int32(*_u16(a,uint32(aj)))
ap=bs+(ak*am+an*ao)
aq=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(ap)*5039)>>24))*62207+ap
J=base.I32_extend16_s(aq-3329)
ar=0
if ar<J{goto w
}
as=ar
x:bt=int32(uint32(J)>>15)&aq|as
*_u16(a,uint32(ai))=uint16(bt)
bu=int32(*_u16(a,uint32(H)))
bv=int32(*_u16(a,uint32(G)))
at=an*ak
au=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(at)*5039)>>24))*62207+at
K=base.I32_extend16_s(au-3329)
av=0
if av<K{goto y
}
aw=av
z:ax=bu+ao*am+bv*((int32(uint32(K)>>15)&au|aw)&65535)
ay=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(ax)*5039)>>24))*62207+ax
L=base.I32_extend16_s(ay-3329)
az=0
if az<L{goto A
}
aA=az
B:bw=int32(uint32(L)>>15)&ay|aA
*_u16(a,uint32(H))=uint16(bw)
if uint32(l)<508{l=l+4
G=G+2
goto v
}
if base.B2i32(f==1)==0{goto C
}
D:V=512
aV=1
if aV<D{D=D-aV
w=w+V
E=E+V
F=F+V
goto u
}
goto n
w:as=J
goto x
y:aw=K
goto z
A:aA=L
goto B
C:N=af
O=F
P=f
E:n=0
Q=24445840
F:R=n+w
aB=2
aC=R+aB
bx=int32(*_u16(a,uint32(aC)))
aD=n+N
aE=int32(*_u16(a,uint32(aD+514)))
aF=n+O
aG=int32(*_u16(a,uint32(aF)))
aH=int32(*_u16(a,uint32(aF+aB)))
aI=int32(*_u16(a,uint32(aD+512)))
aJ=bx+(aE*aG+aH*aI)
aK=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(aJ)*5039)>>24))*62207+aJ
S=base.I32_extend16_s(aK-3329)
aL=0
if aL<S{goto G
}
aM=aL
H:by=int32(uint32(S)>>15)&aK|aM
*_u16(a,uint32(aC))=uint16(by)
bz=int32(*_u16(a,uint32(R)))
bA=int32(*_u16(a,uint32(Q)))
aN=aH*aE
aO=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(aN)*5039)>>24))*62207+aN
T=base.I32_extend16_s(aO-3329)
aP=0
if aP<T{goto I
}
aQ=aP
J:aR=bz+aI*aG+bA*((int32(uint32(T)>>15)&aO|aQ)&65535)
aS=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(aR)*5039)>>24))*62207+aR
U=base.I32_extend16_s(aS-3329)
aT=0
if aT<U{goto K
}
aU=aT
L:bB=int32(uint32(U)>>15)&aS|aU
*_u16(a,uint32(R))=uint16(bB)
if uint32(n)<508{n=n+4
Q=Q+2
goto F
}
if 2<P{N=N+512
O=O+ah
P=P-1
goto E
}
goto D
G:aM=S
goto H
I:aQ=T
goto J
K:aU=U
goto L
s:a0=1
bN=Fn17994(m,e,bE,c+524)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
if bN==0{g=a0
h=d
goto c
}
bP= *_i32(a,uint32(c)+524)
if bP!=32{g=a0
h=d
goto c
}
z= *_i32(a,uint32(l0)+44)
cj= *_i64(a,uint32(b)+56)
*_i64(a,uint32(z)+24)=cj
ck= *_i64(a,uint32(b)+48)
*_i64(a,uint32(z)+16)=ck
cl= *_i64(a,uint32(b)+40)
*_i64(a,uint32(z)+8)=cl
cm= *_i64(a,uint32(b)+32)
*_i64(a,uint32(z))=cm
p= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(l0)+48)=p+32
cn= *_i64(a,uint32(b)+24)
*_i64(a,uint32(p)+56)=cn
co= *_i64(a,uint32(b)+16)
*_i64(a,uint32(p)+48)=co
cp= *_i64(a,uint32(b)+8)
*_i64(a,uint32(p)+40)=cp
cq= *_i64(a,uint32(b))
*_i64(a,uint32(p)+32)=cq
g=0
h=1
goto c
q:X=x
ab=aa<<(uint(base.I64_extend_i32_u(k))%64)|Z
Y=aX
goto f
r:X=aY
ab=0
Y=0
goto f
t:Fn17928(m)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
Fn17929(m,9126479,1445,8412494)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
bU= *_i32(a,uint32(t))
*_i32(a,uint32(c))=bU
Fn17930(m,15,786691,8415083,c)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
goto g
goto g
}
func Fn21764(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,at,b,ag,f,d,g,h,i,j,k,l,n,o,p,q int32
var r,D,E,F,G,H,I,J,K,L,N,O,au,av,aw,ax int32
var ay,az,aA,aB,aC,aD,aE,aF,aG,aH,aI,aJ,aK,aL,aM,aN int32
var aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX,aY,aZ,a0,a1,a2,a3 int32
var a4,a5,a6,a7,a8,a9,ba,bb,bc,ah,ai,bd,ac,be,bf,bg int32
var bh,bi,bj,bk,P,Q,R,S,T,U,V,W,X,Y,Z,s int32
var t,u,v,w,x,y,z,A,B,C,aj,ak,bl,bm,al,bn int32
var bo,am,bp,bq,an,br,bs,ab,bt,ad,ao,bu,bv,bw,ap,bx int32
var aq,by,bz,ae,bA,bB,bC,bD,ar,bE,af,bF,bG,bH,bI,as int32
var bJ,e int32
var aa int64
c=0
at=m.G0
b=at-240
m.G0=b
if l0==c{e=c
goto b
}
aa=0
*_i64(a,uint32(b)+232)=aa
*_i64(a,uint32(b)+224)=aa
*_i64(a,uint32(b)+216)=aa
*_i64(a,uint32(b)+208)=aa
*_i64(a,uint32(b)+200)=aa
*_i64(a,uint32(b)+192)=aa
if l1==0{goto f
}
ag= *_i32(a,uint32(l1))
if ag==0{goto f
}
f=l1
d=ag
g=c
h=c
i=c
j=c
k=c
l=c
n=c
o=c
p=c
q=c
r=c
D=c
E=c
F=c
G=c
H=c
I=c
J=c
K=c
L=c
N=c
O=c
i:au=int32(*_u8(a,uint32(d)))
switch au-100{case 0:goto j
default:P=g
Q=h
R=i
S=j
T=k
U=l
V=n
W=o
X=p
Y=q
Z=r
s=D
t=E
u=F
v=G
w=H
x=I
y=J
z=K
A=L
B=N
C=O
case 3:goto k
case 4:goto l
case 12:goto m
case 13:goto n
case 15:goto o
case 16:goto p
}
c:aj=f+20
ak= *_i32(a,uint32(aj))
if ak!=0{f=aj
d=ak
g=P
h=Q
i=R
j=S
k=T
l=U
n=V
o=W
p=X
q=Y
r=Z
D=s
E=t
F=u
G=v
H=w
I=x
J=y
K=z
L=A
N=B
O=C
goto i
}
*_i32(a,uint32(b)+224)=B
*_i32(a,uint32(b)+192)=C
*_i32(a,uint32(b)+216)=z
*_i32(a,uint32(b)+208)=A
*_i32(a,uint32(b)+228)=x
*_i32(a,uint32(b)+200)=y
*_i32(a,uint32(b)+232)=v
*_i32(a,uint32(b)+204)=w
*_i32(a,uint32(b)+220)=t
*_i32(a,uint32(b)+196)=u
*_i32(a,uint32(b)+212)=s
f:bl=Fn21743(m,l0,b+192)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if bl==0{e=c
goto b
}
al= *_i32(a,uint32(b)+220)
if al!=0{goto q
}
r:am= *_i32(a,uint32(b)+228)
if am!=0{goto s
}
t:an= *_i32(a,uint32(b)+232)
if an!=0{goto u
}
v:ab= *_i32(a,uint32(b)+224)
if ab==0{goto e
}
bt= *_i32(a,uint32(ab)+4)
if bt!=5{e=c
goto b
}
ad= *_i32(a,uint32(ab)+12)
ao= *_i32(a,uint32(ab)+8)
bu= *_i32(a,uint32(l0)+24)
bv= *_i32(a,uint32(l0)+28)
Fn18831(m,bu,bv,9121857,608)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
*_i64(a,uint32(l0)+24)=0
if ao==0{goto e
}
if ad==0{goto e
}
ap=Fn18843(m,ao,ad,9121857,612)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
*_i32(a,uint32(l0)+24)=ap
if ap==0{e=c
goto b
}
*_i32(a,uint32(l0)+28)=ad
e:aq= *_i32(a,uint32(b)+208)
if aq!=0{goto w
}
x:ae= *_i32(a,uint32(b)+212)
if ae!=0{goto y
}
z:af= *_i32(a,uint32(b)+216)
if af!=0{goto A
}
g:e=1
b:m.G0=b+240
return e
B:if h==0{P=g
Q=f
R=i
S=j
T=k
U=l
V=n
W=o
X=p
Y=q
Z=r
s=D
t=E
u=F
v=G
w=H
x=I
y=J
z=K
A=L
B=N
C=f
goto c
}
Fn17928(m)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
Fn17929(m,9109830,552,8675740)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
*_i32(a,uint32(b)+176)=d
Fn17930(m,57,252,9040380,b+176)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
e=c
goto b
d:P=g
Q=h
R=i
S=j
T=k
U=l
V=n
W=o
X=p
Y=q
Z=r
s=D
t=E
u=F
v=G
w=H
x=I
y=J
z=K
A=L
B=N
C=O
goto c
p:bh=Fn37990(m,8924492,d+1)
a=m.M
if bh==0{goto B
}
goto d
o:a8=int32(*_u8(a,uint32(d)+1))
switch a8-97{case 0:goto C
default:P=g
Q=h
R=i
S=j
T=k
U=l
V=n
W=o
X=p
Y=q
Z=r
s=D
t=E
u=F
v=G
w=H
x=I
y=J
z=K
A=L
B=N
C=O
goto c
case 4:goto D
}
n:a4=Fn37990(m,8541551,d+1)
a=m.M
if a4!=0{goto d
}
if i==0{P=g
Q=h
R=f
S=j
T=k
U=l
V=n
W=o
X=p
Y=q
Z=r
s=D
t=E
u=F
v=G
w=H
x=I
y=J
z=K
A=f
B=N
C=O
goto c
}
Fn17928(m)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
Fn17929(m,9109830,517,8675740)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
*_i32(a,uint32(b)+128)=d
Fn17930(m,57,252,9040380,b+128)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
e=c
goto b
m:aM=int32(*_u8(a,uint32(d)+1))
switch aM-98{case 0:goto E
case 1:goto F
default:P=g
Q=h
R=i
S=j
T=k
U=l
V=n
W=o
X=p
Y=q
Z=r
s=D
t=E
u=F
v=G
w=H
x=I
y=J
z=K
A=L
B=N
C=O
goto c
case 16:goto G
}
l:aI=Fn37990(m,8428798,d+1)
a=m.M
if aI!=0{goto d
}
if o==0{P=g
Q=h
R=i
S=j
T=k
U=l
V=n
W=f
X=p
Y=q
Z=r
s=D
t=E
u=F
v=f
w=H
x=I
y=J
z=K
A=L
B=N
C=O
goto c
}
Fn17928(m)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
Fn17929(m,9109830,452,8675740)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
*_i32(a,uint32(b)+48)=d
Fn17930(m,57,252,9040380,b+48)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
e=c
goto b
k:az=int32(*_u8(a,uint32(d)+1))
switch az-105{case 0:goto H
default:P=g
Q=h
R=i
S=j
T=k
U=l
V=n
W=o
X=p
Y=q
Z=r
s=D
t=E
u=F
v=G
w=H
x=I
y=J
z=K
A=L
B=N
C=O
goto c
case 9:goto I
}
j:av=Fn37990(m,8464904,d+1)
a=m.M
if av!=0{goto d
}
if g==0{P=f
Q=h
R=i
S=j
T=k
U=l
V=n
W=o
X=p
Y=q
Z=r
s=f
t=E
u=F
v=G
w=H
x=I
y=J
z=K
A=L
B=N
C=O
goto c
}
Fn17928(m)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
Fn17929(m,9109830,414,8675740)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
*_i32(a,uint32(b))=d
Fn17930(m,57,252,9040380,b)
a=m.M
ay=m.ExcPending
if ay==0{e=c
goto b
}
a:return 0
I:aE=Fn37990(m,8687891,d+2)
a=m.M
if aE!=0{goto d
}
if p==0{P=g
Q=h
R=i
S=j
T=k
U=l
V=n
W=o
X=f
Y=q
Z=r
s=D
t=E
u=f
v=G
w=H
x=I
y=J
z=K
A=L
B=N
C=O
goto c
}
Fn17928(m)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
Fn17929(m,9109830,440,8675740)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
*_i32(a,uint32(b)+32)=d
Fn17930(m,57,252,9040380,b+32)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
e=c
goto b
H:aA=Fn37990(m,8429099,d+2)
a=m.M
if aA!=0{goto d
}
if q==0{P=g
Q=h
R=i
S=j
T=k
U=l
V=n
W=o
X=p
Y=f
Z=r
s=D
t=f
u=F
v=G
w=H
x=I
y=J
z=K
A=L
B=N
C=O
goto c
}
Fn17928(m)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
Fn17929(m,9109830,429,8675740)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
*_i32(a,uint32(b)+16)=d
Fn17930(m,57,252,9040380,b+16)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
e=c
goto b
G:aV=int32(*_u8(a,uint32(d)+2))
switch aV-105{case 0:goto J
default:P=g
Q=h
R=i
S=j
T=k
U=l
V=n
W=o
X=p
Y=q
Z=r
s=D
t=E
u=F
v=G
w=H
x=I
y=J
z=K
A=L
B=N
C=O
goto c
case 6:goto K
}
F:aR=Fn37990(m,8657191,d+2)
a=m.M
if aR!=0{goto d
}
if l==0{P=g
Q=h
R=i
S=j
T=k
U=f
V=n
W=o
X=p
Y=q
Z=r
s=D
t=E
u=F
v=G
w=H
x=f
y=J
z=K
A=L
B=N
C=O
goto c
}
Fn17928(m)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
Fn17929(m,9109830,478,8675740)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
*_i32(a,uint32(b)+80)=d
Fn17930(m,57,252,9040380,b+80)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
e=c
goto b
E:aN=Fn37990(m,8541645,d+2)
a=m.M
if aN!=0{goto d
}
if n==0{P=g
Q=h
R=i
S=j
T=k
U=l
V=f
W=o
X=p
Y=q
Z=r
s=D
t=E
u=F
v=G
w=f
x=I
y=J
z=K
A=L
B=N
C=O
goto c
}
Fn17928(m)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
Fn17929(m,9109830,467,8675740)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
*_i32(a,uint32(b)+64)=d
Fn17930(m,57,252,9040380,b- -64)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
e=c
goto b
K:a0=Fn37990(m,8594316,d+3)
a=m.M
if a0!=0{goto d
}
if j==0{P=g
Q=h
R=i
S=f
T=k
U=l
V=n
W=o
X=p
Y=q
Z=r
s=D
t=E
u=F
v=G
w=H
x=I
y=J
z=f
A=L
B=N
C=O
goto c
}
Fn17928(m)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
Fn17929(m,9109830,504,8675740)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
*_i32(a,uint32(b)+112)=d
Fn17930(m,57,252,9040380,b+112)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
e=c
goto b
J:aW=Fn37990(m,8763003,d+3)
a=m.M
if aW!=0{goto d
}
if k==0{P=g
Q=h
R=i
S=j
T=f
U=l
V=n
W=o
X=p
Y=q
Z=r
s=D
t=E
u=F
v=G
w=H
x=I
y=f
z=K
A=L
B=N
C=O
goto c
}
Fn17928(m)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
Fn17929(m,9109830,493,8675740)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
*_i32(a,uint32(b)+96)=d
Fn17930(m,57,252,9040380,b+96)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
e=c
goto b
D:ah=int32(*_u8(a,uint32(d)+2))
if ah!=101{goto L
}
ai=int32(*_u8(a,uint32(d)+3))
if ai!=100{goto M
}
bd=int32(*_u8(a,uint32(d)+4))
ac=bd
h:if ac!=0{goto d
}
if r==0{P=g
Q=h
R=i
S=j
T=k
U=l
V=n
W=o
X=p
Y=q
Z=f
s=D
t=E
u=F
v=G
w=H
x=I
y=J
z=K
A=L
B=f
C=O
goto c
}
Fn17928(m)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
Fn17929(m,9109830,540,8675740)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
*_i32(a,uint32(b)+160)=d
Fn17930(m,57,252,9040380,b+160)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
e=c
goto b
C:a9=Fn37990(m,8642377,d+2)
a=m.M
if a9!=0{P=g
Q=h
R=i
S=j
T=k
U=l
V=n
W=o
X=p
Y=q
Z=r
s=D
t=E
u=F
v=G
w=H
x=I
y=J
z=K
A=L
B=N
C=O
goto c
}
Fn17928(m)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
Fn17929(m,9109830,531,8675740)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
*_i32(a,uint32(b)+144)=d
Fn17930(m,57,524556,9028352,b+144)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
e=c
goto b
L:ac=101-ah
goto h
M:ac=100-ai
goto h
q:bn=Fn18895(m,al,l0+32)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if bn==0{e=c
goto b
}
goto r
s:bp=Fn18895(m,am,l0+44)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if bp==0{e=c
goto b
}
goto t
u:br=Fn18895(m,an,l0+48)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
if br==0{e=c
goto b
}
goto v
w:by=Fn18900(m,aq,l0+20)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
if by==0{e=c
goto b
}
goto x
y:bA= *_i32(a,uint32(ae)+4)
if bA!=4{e=c
goto b
}
bB= *_i32(a,uint32(l0)+56)
Fn18829(m,bB,9121857,699)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
bD= *_i32(a,uint32(ae)+8)
ar=Fn18840(m,bD,9121857,700)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
*_i32(a,uint32(l0)+56)=ar
if ar==0{e=c
goto b
}
goto z
A:bF= *_i32(a,uint32(af)+4)
if bF!=4{e=c
goto b
}
bG= *_i32(a,uint32(l0)+60)
Fn18829(m,bG,9121857,708)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
bI= *_i32(a,uint32(af)+8)
as=Fn18840(m,bI,9121857,709)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
*_i32(a,uint32(l0)+60)=as
if as==0{e=c
goto b
}
goto g
goto g
}
func Fn23135(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var bl,bm,bn,b,bo,C,bp,Y,bq,t,br,bs,bt,bu,Z,bv int32
var bw,bx,u,by,bz,bA,bB,bC,D,bD,bE,bF,E,bG,bH,aa int32
var bI,f,ab,ac,ad,bJ,bK,bL,bM,ae,af,bN,bO,F,d,bP int32
var ag,G,bQ,ah,bR,bS,ai,h,bT,bU,bV,bW,bX,aj,bY,v int32
var bZ,b0,H,b1,ak,b2,k,al,b3,o,b4,b5,b6,b7,I,i int32
var b8,b9,w,J,am,an,ao,ca,ap,x,aq,cb,cc,ar,as,cd int32
var at,K,ce,L,cf,cg,N,ch,au,ci,cj,ck,av,cl,cm,cn int32
var co,cp,cq,cr,cs,p,ct,q,cu,cv,cw,cx,cy,cz,cA,cB int32
var cC,cD,cE,r,g,cF,cG,c,cH,aw,cI,cJ,ax,ay,y,az int32
var cK,s,cL,aA,cM,cN,cO,cP,cQ,aB,cR,z,aC,aD,aE,aF int32
var aG,cS,cT,cU,aH,aI,cV,cW,aJ,cX,cY,aK,cZ,aL,O,aM int32
var aN,c0,aO,c1,aP,aQ,P,aR,aS,aT,aU,c2,c3,c4,aV,aW int32
var c5,aX,c6,c7,A,c8,B,Q,aY,l,n,aZ,R,S,T,e int32
var c9,da,db,a0,dc,a1,a2,j int32
var a3,a4,a5,a6,a7,U,a8,a9,ba,bb,bc,V,bd,W,be,bf int64
var bg,bh,X,bi,bj,bk int64
_,_,_,_,_=bE,b5,cr,cz,cB
bl=m.G0
bm=m.G4
if bl-bm<65536{goto t
}
bn=m.G0
b=bn-240
m.G0=b
bo= *(*int32)(unsafe.Add(a,_consts[46]))
C=m.T0[bo].(func(*base.Module)int32)(m)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
Y= *_i32(a,uint32(l0)+36)
if Y!=0{goto u
}
t=7
br=Fn22857(m)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
if br!=0{j=t
goto c
}
bt= *(*int32)(unsafe.Add(a,_consts[47]))
if bt!=0{goto v
}
bH= *(*int32)(unsafe.Add(a,_consts[48]))
aa=m.T0[bH].(func(*base.Module,int32)int32)(m,16)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
if aa==0{j=t
goto c
}
f=aa
k:a7=0
*_i64(a,uint32(f)+8)=a7
*_i64(a,uint32(f))=a7
ab= *_i32(a,uint32(l0)+8)
ac= *_i32(a,uint32(ab)+40)
if ac!=0{r=0
g=ac
goto e
}
ad= *_i32(a,uint32(l0)+32)
bJ= *_i32(a,uint32(l0)+12)
bK= *(*int32)(unsafe.Add(a,_consts[49]))
bL=m.T0[bK].(func(*base.Module,int32,int32)int32)(m,bJ,b+96)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
if bL!=0{q=1802
goto d
}
ae=Fn37997(m,ad)
a=m.M
af=7
bN=Fn22857(m)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
if bN!=0{q=af
goto d
}
F=ae+74
d=Fn22859(m,base.I64_extend_i32_u(F))
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
if d==0{q=af
goto d
}
if F!=0{goto w
}
x:ag=d+68
*_i32(a,uint32(d)+8)=ag
*_i32(a,uint32(b)+80)=ad
G=Fn22878(m,ae+6,ag,8777512,b+80)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
*_i32(a,uint32(d)+12)= -1
ah= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(ah)+40)=d
*_i32(a,uint32(d))=ah
bR=int32(*(*uint8)(unsafe.Add(a,_consts[50])))
if bR!=0{goto y
}
z:bS=int32(*_u8(a,uint32(ab)+29))
if bS!=0{r=0
g=d
goto e
}
ai= *_i32(a,uint32(l0)+32)
if ai==0{goto g
}
h=ai+1
A:bT=int32(*_u8(a,uint32(h-2)))
if bT!=0{goto h
}
bU=int32(*_u8(a,uint32(h-3)))
if bU!=0{goto h
}
bV=int32(*_u8(a,uint32(h-4)))
if bV!=0{goto h
}
bW=int32(*_u8(a,uint32(h-5)))
if bW==0{goto B
}
h:h=h-1
goto A
t:base.Wasm_trap_unreachable()
for{}
a:return 0
c:m.G0=b+240
return j
l:cH=int32(*_u8(a,uint32(c)+23))
if cH!=0{goto C
}
D:ax=32768
if C<=ax{goto E
}
ay=C
F:y=int32(uint32(ay)>>15)
az=y+l1
cK=base.I32_rem_s(az,y)
s=az-cK
cL=int32(*_u16(a,uint32(c)+20))
if s<=cL{e=0
goto b
}
*_i32(a,uint32(c)+16)=l2
U=base.I64_extend_i32_s(l2)
aA= *_i32(a,uint32(c)+12)
if aA<0{goto f
}
cM= *(*int32)(unsafe.Add(a,_consts[49]))
cN=m.T0[cM].(func(*base.Module,int32,int32)int32)(m,aA,b+96)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
if cN!=0{goto G
}
a8= *_i64(a,uint32(b)+144)
a9=base.I64_extend_i32_u(s)*U
if a9<=a8{goto f
}
if l3==0{goto H
}
ba=4096
bb=base.I64_div_s(a8,ba)
bc=base.I64_div_s(a9,ba)
if bc<=bb{goto f
}
V=bb
I:cP= *_i32(a,uint32(c)+12)
J:cQ= *(*int32)(unsafe.Add(a,_consts[51]))
aB=m.T0[cQ].(func(*base.Module,int32,int32,int32,int64)int32)(m,cP,9844351,1,V<<12|4095)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
z= *(*int32)(unsafe.Add(a,_consts[52]))
if 0<=aB{goto K
}
if z==27{goto J
}
K:if aB==1{goto L
}
aC= *_i32(a,uint32(c)+8)
aD= *(*int32)(unsafe.Add(a,_consts[53]))
if aD==0{goto M
}
aF=aD
N:if uint32(z)<=76{goto O
}
aG=0
P:cS=int32(*_u16(a,uint32(aG<<1)+uint32(_consts[54])))
cT= *_i32(a,uint32(aF)+20)
cU=Fn37851(m,cS+26781896,cT)
a=m.M
*_i32(a,uint32(b- -64))=cU
if aC!=0{goto Q
}
aH=9844351
R: *_i32(a,uint32(b)+60)=aH
*_i32(a,uint32(b)+56)=8889968
*_i32(a,uint32(b)+52)=z
*_i32(a,uint32(b)+48)=45381
aI=4874
Fn22847(m,aI,8633691,b+48)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
e=aI
b:c9=int32(*_u16(a,uint32(c)+20))
if l1<c9{goto S
}
a0=0
T: *_i32(a,uint32(l4))=a0
dc=int32(*_u8(a,uint32(c)+22))
if dc!=0{goto U
}
a1=e
V:if e!=0{goto W
}
a2=a1
X:j=a2
goto c
u:bq= *_i32(a,uint32(Y))
c=bq
goto l
v:bu= *(*int32)(unsafe.Add(a,_consts[55]))
Z=m.T0[bu].(func(*base.Module,int32)int32)(m,16)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
bw= *(*int32)(unsafe.Add(a,_consts[56]))
if uint32(bw)<=15{goto Y
}
Z:a3= *(*int64)(unsafe.Add(a,_consts[57]))
if a3<=0{goto i
}
a4=base.I64_extend_i32_s(Z)
a5=int64(*(*uint32)(unsafe.Add(a,_consts[58])))
if a3-a4<=a5{goto aa
}
*(*int32)(unsafe.Add(a,_consts[59]))=0
i:bx= *(*int32)(unsafe.Add(a,_consts[48]))
u=m.T0[bx].(func(*base.Module,int32)int32)(m,Z)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
if u==0{j=t
goto c
}
bz= *(*int32)(unsafe.Add(a,_consts[60]))
bA=m.T0[bz].(func(*base.Module,int32)int32)(m,u)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
bC= *(*int32)(unsafe.Add(a,_consts[58]))
D=bA+bC
*(*int32)(unsafe.Add(a,_consts[58]))=D
bD= *(*int32)(unsafe.Add(a,_consts[61]))
if uint32(bD)<uint32(D){goto ab
}
ac:bE=28166884
bF= *(*int32)(unsafe.Add(a,_consts[62]))
E=bF+1
*(*int32)(unsafe.Add(a,_consts[62]))=E
bG= *(*int32)(unsafe.Add(a,_consts[63]))
if uint32(E)<=uint32(bG){f=u
goto k
}
*(*int32)(unsafe.Add(a,_consts[63]))=E
f=u
goto k
Y: *(*int32)(unsafe.Add(a,_consts[56]))=16
goto Z
aa: *(*int32)(unsafe.Add(a,_consts[59]))=1
a6= *(*int64)(unsafe.Add(a,_consts[64]))
if a6==0{goto i
}
if a5<a6-a4{goto i
}
j=t
goto c
ab: *(*int32)(unsafe.Add(a,_consts[61]))=D
goto ac
e: *_i32(a,uint32(f))=g
*_i32(a,uint32(l0)+36)=f
cF= *_i32(a,uint32(g)+32)
*_i32(a,uint32(g)+32)=f
*_i32(a,uint32(f)+4)=cF
cG= *_i32(a,uint32(g)+28)
*_i32(a,uint32(g)+28)=cG+1
if r!=0{j=r
goto c
}
c=g
goto l
d:Fn23138(m,l0)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
cv= *(*int32)(unsafe.Add(a,_consts[47]))
if cv!=0{goto ad
}
ae:cD= *(*int32)(unsafe.Add(a,_consts[65]))
m.T0[cD].(func(*base.Module,int32))(m,f)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
j=q
goto c
w:base.MemoryFill(m,d,int32(0),F)
goto x
y: *_i32(a,uint32(d)+4)=8
goto z
m:cl= *_i32(a,uint32(b)+128)
cm= *_i32(a,uint32(b)+124)
cn= *(*int32)(unsafe.Add(a,_consts[66]))
co=m.T0[cn].(func(*base.Module)int32)(m)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
if co==0{goto af
}
ag:p=Fn23137(m,l0,d)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
if p==1288{r=p
g=d
goto e
}
if p==0{r=p
g=d
goto e
}
q=p
goto d
n:cg= *_i32(a,uint32(b)+120)
N=Fn22885(m,G,83886080,cg&511)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
*_i32(a,uint32(d)+12)=N
if N<0{goto ah
}
ck=1
*_u8(a,uint32(d)+22)=uint8(ck)
av=N
goto m
o:if k!=0{goto ai
}
aj:ce= *_i32(a,uint32(b)+120)
L=Fn22885(m,G,352325632,ce&511)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
*_i32(a,uint32(d)+12)=L
if 0<=L{av=L
goto m
}
goto n
g:k=0
goto o
B:bX=Fn37997(m,h-1)
a=m.M
aj=h+bX&1073741823
bY=int32(*_u8(a,uint32(aj)))
if bY==0{goto g
}
v=aj
ak:bZ=Fn37990(m,v,8777499)
a=m.M
b0=Fn37997(m,v)
a=m.M
H=v+b0&1073741823+1
if bZ==0{goto al
}
b1=Fn37997(m,H)
a=m.M
ak=H+b1&1073741823
b2=int32(*_u8(a,uint32(ak)+1))
if b2!=0{v=ak+1
goto ak
}
goto g
al:k=H
goto o
ai:al=0
b3=m.G0
o=b3-16
m.G0=o
b4=int32(*_u8(a,uint32(k)))
if 246<=uint32((b4-58)&255){goto am
}
b7=Fn37997(m,k)
a=m.M
I=b7&1073741823
i=al
an:b8=int32(*_u8(a,uint32(i)+uint32(_consts[67])))
if I!=b8{goto j
}
if I!=0{goto ao
}
ap:if uint32(i)<=5{goto p
}
j:at=i+1
if at!=8{i=at
goto an
}
K=al
q:m.G0=o+16
if K&255!=0{goto n
}
goto aj
am: *_i32(a,uint32(o)+12)=0
b5=Fn23034(m,k,o+12)
a=m.M
b6= *_i32(a,uint32(o)+12)
K=b6
goto q
p:cd=int32(*_u8(a,uint32(i)+uint32(_consts[68])))
K=cd
goto q
r:if ar!=as{goto j
}
if 0|base.B2i32(uint32(i)<6)==0{goto j
}
goto p
aq:cb=int32(*_u8(a,uint32(w)))
cc=int32(*_u8(a,uint32(cb)+uint32(_consts[69])))
ar=0
as=cc
goto r
ao:b9=int32(*_u8(a,uint32(i)+uint32(_consts[70])))
w=k
J=b9+24582864
am=I+1
ar:an=int32(*_u8(a,uint32(J)))
if an==0{goto aq
}
ao=int32(*_u8(a,uint32(an)+uint32(_consts[69])))
ca=int32(*_u8(a,uint32(w)))
ap=int32(*_u8(a,uint32(ca)+uint32(_consts[69])))
if ao!=ap{ar=ao
as=ap
goto r
}
x=1
aq=am-x
if uint32(x)<uint32(aq){w=w+x
J=J+x
am=aq
goto ar
}
goto ap
ah: *_i32(a,uint32(b)+8)=9116851
*_i32(a,uint32(b)+4)=45237
*_i32(a,uint32(b))=8945188
au=14
Fn22847(m,au,9158234,b)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
Fn23136(m,14,8762152,G,45237)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
q=au
goto d
af:cq= *(*int32)(unsafe.Add(a,_consts[71]))
cr=m.T0[cq].(func(*base.Module,int32,int32,int32)int32)(m,av,cm,cl)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
goto ag
ad:cw= *(*int32)(unsafe.Add(a,_consts[60]))
cx=m.T0[cw].(func(*base.Module,int32)int32)(m,f)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
cz=28166848
cA= *(*int32)(unsafe.Add(a,_consts[58]))
*(*int32)(unsafe.Add(a,_consts[58]))=cA-cx
cB=28166884
cC= *(*int32)(unsafe.Add(a,_consts[62]))
*(*int32)(unsafe.Add(a,_consts[62]))=cC-1
goto ae
C:aw=Fn23137(m,l0,c)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
if aw!=0{e=aw
goto b
}
cJ=0
*_u8(a,uint32(c)+23)=uint8(cJ)
goto D
E:ay=ax
goto F
f:cW= *_i32(a,uint32(c)+24)
aJ=3082
cX=Fn22857(m)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
if cX!=0{e=aJ
goto b
}
aK=Fn22861(m,cW,base.I64_extend_i32_u(s<<2))
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
if aK==0{e=aJ
goto b
}
*_i32(a,uint32(c)+24)=aK
aL=int32(*_u16(a,uint32(c)+20))
if s<=aL{goto as
}
W=base.I64_extend_i32_u(y)
be=W&3
bf=W*U
O=base.I32_wrap_i64(bf)
aM=aL
at:aN= *_i32(a,uint32(c)+12)
if 0<=aN{goto au
}
aX=7
c6=Fn22857(m)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
if c6!=0{e=aX
goto b
}
A=Fn22859(m,bf)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
if A==0{e=aX
goto b
}
if O==0{B=A
goto s
}
base.MemoryFill(m,A,int32(0),O)
B=A
s:Q=int32(*_u16(a,uint32(c)+20))
aY= *_i32(a,uint32(c)+24)
bg=0
if base.B2i32(C<131072)==0{goto av
}
bi=bg
aw:aZ=base.I32_wrap_i64(bi)
R=B+l2*aZ
S=aY+(aZ+Q)<<2
bj=be
ax: *_i32(a,uint32(S))=R
bk=bj-1
if bk!=0{R=R+l2
S=S+4
bj=bk
goto ax
}
ay:T=y+Q
*_u16(a,uint32(c)+20)=uint16(T)
if uint32(T&65535)<uint32(s){aM=T
goto at
}
e=0
goto b
G:e=4874
goto b
H:e=0
goto b
L:bd=V+1
if bd==bc{goto f
}
V=bd
goto I
M:aE=28255024
*(*int32)(unsafe.Add(a,_consts[53]))=aE
aF=aE
goto N
O:aG=z
goto P
Q:aH=aC
goto R
as:e=0
goto b
au:c0=int32(*_u8(a,uint32(c)+22))
if c0!=0{goto az
}
aO=3
aA:c1= *(*int32)(unsafe.Add(a,_consts[72]))
aP=m.T0[c1].(func(*base.Module,int32,int32,int32,int32,int32,int64)int32)(m,0,O,aO,1,aN,base.I64_extend_i32_u(aM)&65535*U)
a=m.M
if aP!= -1{B=aP
goto s
}
aQ= *_i32(a,uint32(c)+8)
P= *(*int32)(unsafe.Add(a,_consts[52]))
aR= *(*int32)(unsafe.Add(a,_consts[53]))
if aR==0{goto aB
}
aT=aR
aC:if uint32(P)<=76{goto aD
}
aU=0
aE:c2=int32(*_u16(a,uint32(aU<<1)+uint32(_consts[54])))
c3= *_i32(a,uint32(aT)+20)
c4=Fn37851(m,c2+26781896,c3)
a=m.M
*_i32(a,uint32(b+32))=c4
if aQ!=0{goto aF
}
aV=9844351
aG: *_i32(a,uint32(b)+28)=aV
*_i32(a,uint32(b)+24)=8694960
*_i32(a,uint32(b)+20)=P
*_i32(a,uint32(b)+16)=45408
aW=5386
Fn22847(m,aW,8633691,b+16)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
e=aW
goto b
az:aO=1
goto aA
aB:aS=28255024
*(*int32)(unsafe.Add(a,_consts[53]))=aS
aT=aS
goto aC
aD:aU=P
goto aE
aF:aV=aQ
goto aG
av:l=aY+Q<<2
n=B
bh=bg
aH: *_i32(a,uint32(l))=n
*_i32(a,uint32(l+12))=n+l2*3
*_i32(a,uint32(l+8))=l2<<1+n
*_i32(a,uint32(l+4))=l2+n
X=bh+4
if W&65532!=X{l=l+16
n=n+l2<<2
bh=X
goto aH
}
if be==0{goto ay
}
bi=X
goto aw
S:da= *_i32(a,uint32(c)+24)
db= *_i32(a,uint32(da+l1<<2))
a0=db
goto T
U:a1=8
goto V
W:a2=e
goto X
}
func Fn23554(m*base.Module,l0 int32,l1 int32){a:=m.M
var N,ay,b,r,az,c,s,aA,O,y,z,d,P,Q,aB,R int32
var S,aC,T,U,V,g,aD,aE,aF,aG,aH,A,t,aI,W,aJ int32
var aK,aL,u,B,X,Y,Z,v,aa,ab,ac,C,aM,aN,aO,aP int32
var k,ad,aQ,ae,aR,af,ag,aS,j,ah,aT,aU,ai,D,w,E int32
var aj,F,aV,aW,aX,aY,l,ak,G,aZ,a0,a1,a2,n,al,am int32
var an,H,a3,a4,a5,ao,I,a6,a7,a8,a9,x,e,h,ba,bb int32
var bc,bd,be,bf,bg,bh,bi,bj,bk,bl,bm,bn,bo,bp,bq,br int32
var bs,bt,bu,ap,bv,o,bw,aq,ar,bx,by,bz,bA,p,as,bB int32
var bC,bD,bE,at,J,bF,bG,bH,bI,bJ,K,au,L,bK,bL,bM int32
var bN,q,av,f,i,bO,bP,bQ,bR,bS,bT,bU,bV,bW,bX,bY int32
var bZ,b0,b1,b2,b3,b4,b5,b6,b7,b8,aw,b9,ax,ca int32
_,_,_,_,_,_,_,_,_,_=aN,aW,a0,a7,bn,bp,by,bL,b1,b3
N=0
ay= *_i32(a,uint32(l1)+40)
if ay<=N{goto g
}
b= *_i32(a,uint32(l0)+8)
r=l0+136
az= *_i32(a,uint32(l1)+36)
c=az
s=N
h:aA= *_i32(a,uint32(l0)+40)
if aA!=0{goto g
}
O= *_i32(a,uint32(c))
y= *_i32(a,uint32(O)+20)
z= *_i32(a,uint32(c)+16)
if z<0{goto b
}
d= *_i32(a,uint32(y))
P=base.B2i32(d!=1)
if P==0{goto i
}
T= *_i32(a,uint32(l0)+32)
if d<=T{goto j
}
V= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(l0)+48)=V+d
g=V+1
e:aD=int32(*_u8(a,uint32(c)+20))
if aD!=0{goto k
}
A=0
l:t= *_i32(a,uint32(b)+108)
aI= *_i32(a,uint32(b)+112)
if aI<=t{goto m
}
*_i32(a,uint32(b)+108)=t+1
aL= *_i32(a,uint32(b)+104)
u=aL+t*20
*_i32(a,uint32(u)+16)=0
*_i64(a,uint32(u)+8)=0
*_i32(a,uint32(u)+4)=z
*_i32(a,uint32(u))=36
B=t
n:X=0
Y=base.B2i32(d<=X)
if Y==X{goto o
}
p:aQ=int32(*_u8(a,uint32(c)+22))
if aQ==0{goto f
}
ae=int32(*_u8(a,uint32(l0)+19))
if ae==0{goto q
}
ag=ae-1
*_u8(a,uint32(l0)+19)=uint8(ag)
aS= *_i32(a,uint32(r+ag&255<<2))
j=aS
r:ah=0
aT=int32(*_u8(a,uint32(c)+20))
if aT==ah{goto s
}
ai=ah
t:if Y==0{goto u
}
v:if j==0{goto f
}
H=int32(*_u8(a,uint32(l0)+19))
if 7<uint32(H){goto f
}
a3=H+1
*_u8(a,uint32(l0)+19)=uint8(a3)
*_i32(a,uint32(r+H<<2))=j
f:a4= *_i32(a,uint32(l1)+28)
a5= *_i32(a,uint32(l1)+16)
ao=a4+(a5+s)
I= *_i32(a,uint32(b)+108)
a6= *_i32(a,uint32(b)+112)
if a6<=I{goto w
}
*_i32(a,uint32(b)+108)=I+1
a9= *_i32(a,uint32(b)+104)
x=a9+I*20
*_i32(a,uint32(x)+16)=0
*_i32(a,uint32(x)+12)=ao
*_i32(a,uint32(x)+8)=g
*_i64(a,uint32(x))=164
x:e= *_i32(a,uint32(c)+4)
h= *_i32(a,uint32(b))
ba=int32(*_u8(a,uint32(h)+87))
if ba!=0{goto y
}
bt= *_i32(a,uint32(b)+104)
bu= *_i32(a,uint32(b)+108)
ap=bt+bu*20
*_i32(a,uint32(ap-4))=e
bv=248
*_u8(a,uint32(ap-19))=uint8(bv)
c:o= *_i32(a,uint32(b)+108)
if 0<o{goto z
}
A:aq=B+1
ar= *_i32(a,uint32(c)+16)
bx= *_i32(a,uint32(b)+112)
if bx<=o{goto B
}
*_i32(a,uint32(b)+108)=o+1
bA= *_i32(a,uint32(b)+104)
p=bA+o*20
as=0
*_i32(a,uint32(p)+16)=as
*_i32(a,uint32(p)+12)=as
*_i32(a,uint32(p)+8)=aq
*_i32(a,uint32(p)+4)=ar
*_i32(a,uint32(p))=40
C:bB= *_i32(a,uint32(b)+108)
bC= *_i32(a,uint32(b))
bD=int32(*_u8(a,uint32(bC)+87))
if bD!=0{goto D
}
bE= *_i32(a,uint32(b)+104)
at=bE+B*20
E: *_i32(a,uint32(at)+8)=bB
if P==0{goto F
}
bG= *_i32(a,uint32(l0)+32)
if d<=bG{goto b
}
*_i32(a,uint32(l0)+36)=g
*_i32(a,uint32(l0)+32)=d
b:bH= *_i32(a,uint32(l1)+16)
bI= *_i32(a,uint32(l1)+28)
if y!=0{goto G
}
K=0
H:au=bH+s+bI
L= *_i32(a,uint32(b)+108)
bK= *_i32(a,uint32(b)+112)
if bK<=L{goto I
}
*_i32(a,uint32(b)+108)=L+1
bN= *_i32(a,uint32(b)+104)
q=bN+L*20
av=0
*_i32(a,uint32(q)+16)=av
*_i32(a,uint32(q)+12)=av
*_i32(a,uint32(q)+8)=K
*_i32(a,uint32(q)+4)=au
*_i32(a,uint32(q))=167
J:f= *_i32(a,uint32(c)+4)
i= *_i32(a,uint32(b))
bO=int32(*_u8(a,uint32(i)+87))
if bO!=0{goto K
}
b7= *_i32(a,uint32(b)+104)
b8= *_i32(a,uint32(b)+108)
aw=b7+b8*20
*_i32(a,uint32(aw-4))=f
b9=248
*_u8(a,uint32(aw-19))=uint8(b9)
d:ax=s+1
ca= *_i32(a,uint32(l1)+40)
if ax<ca{c=c+24
s=ax
goto h
}
g:return
i:Q=int32(*_u8(a,uint32(l0)+19))
if Q!=0{S=Q-1
*_u8(a,uint32(l0)+19)=uint8(S)
aC= *_i32(a,uint32(r+S&255<<2))
g=aC
goto e
}
aB= *_i32(a,uint32(l0)+48)
R=aB+1
*_i32(a,uint32(l0)+48)=R
g=R
goto e
j: *_i32(a,uint32(l0)+32)=T-d
U= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=U+d
g=U
goto e
k:aE= *_i32(a,uint32(O)+12)
aF= *_i32(a,uint32(aE)+20)
aG= *_i32(a,uint32(aF))
aH=int32(*_u8(a,uint32(c)+21))
A=aG+base.B2i32(aH==0)
goto l
m:W=0
aJ=Fn23055(m,b,36,z,W,W)
a=m.M
aK=m.ExcPending
if aK==0{B=aJ
goto n
}
a:return
o:Z=1
v=d
L:aa=v+(g-Z)
ab=v+(A-Z)
ac= *_i32(a,uint32(c)+16)
C= *_i32(a,uint32(b)+108)
aM= *_i32(a,uint32(b)+112)
if aM<=C{goto M
}
*_i32(a,uint32(b)+108)=C+1
aP= *_i32(a,uint32(b)+104)
k=aP+C*20
*_i32(a,uint32(k)+16)=0
*_i32(a,uint32(k)+12)=aa
*_i32(a,uint32(k)+8)=ab
*_i32(a,uint32(k)+4)=ac
*_i32(a,uint32(k))=96
N:ad=v-1
if 0<ad{v=ad
goto L
}
goto p
M:aN=Fn23055(m,b,96,ac,ab,aa)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto N
q:aR= *_i32(a,uint32(l0)+48)
af=aR+1
*_i32(a,uint32(l0)+48)=af
j=af
goto r
s:aU=int32(*_u8(a,uint32(c)+21))
ai=base.B2i32(aU==0)
goto t
u:D=1
w=ai+A+d<<(uint(D)%32)-D
E=d
O:aj= *_i32(a,uint32(c)+16)
F= *_i32(a,uint32(b)+108)
aV= *_i32(a,uint32(b)+112)
if aV<=F{goto P
}
*_i32(a,uint32(b)+108)=F+1
aY= *_i32(a,uint32(b)+104)
l=aY+F*20
*_i32(a,uint32(l)+16)=0
*_i32(a,uint32(l)+12)=j
*_i32(a,uint32(l)+8)=w
*_i32(a,uint32(l)+4)=aj
*_i32(a,uint32(l))=96
Q:ak=E+(g-D)
G= *_i32(a,uint32(b)+108)
aZ= *_i32(a,uint32(b)+112)
if aZ<=G{goto R
}
*_i32(a,uint32(b)+108)=G+1
a2= *_i32(a,uint32(b)+104)
n=a2+G*20
al=0
*_i32(a,uint32(n)+16)=al
*_i32(a,uint32(n)+12)=al
*_i32(a,uint32(n)+8)=ak
*_i32(a,uint32(n)+4)=j
*_i32(a,uint32(n))=184
S:am=1
an=E-am
if 0<an{w=w-am
E=an
goto O
}
goto v
P:aW=Fn23055(m,b,96,aj,w,j)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
goto Q
R:a0=Fn23055(m,b,184,j,ak,0)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
goto S
w:a7=Fn23055(m,b,164,0,g,ao)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
goto x
y:bb=int32(*_u8(a,uint32(e)+4))
if bb&16==0{goto c
}
bc= *_i32(a,uint32(h)+356)
if uint32(bc)<=uint32(e){goto T
}
bd= *_i32(a,uint32(h)+348)
if uint32(bd)<=uint32(e){goto U
}
bf= *_i32(a,uint32(h)+352)
if!(uint32(e)<uint32(bf)){bg= *_i32(a,uint32(h)+336)
*_i32(a,uint32(e))=bg
*_i32(a,uint32(h)+336)=e
goto c
}
T:bh= *_i32(a,uint32(h)+528)
if bh!=0{goto V
}
bj= *(*int32)(unsafe.Add(a,_consts[47]))
if bj!=0{goto W
}
X:br= *(*int32)(unsafe.Add(a,_consts[65]))
m.T0[br].(func(*base.Module,int32))(m,e)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
goto c
U:be= *_i32(a,uint32(h)+344)
*_i32(a,uint32(e))=be
*_i32(a,uint32(h)+344)=e
goto c
V:Fn22852(m,h,e)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
goto c
W:bk= *(*int32)(unsafe.Add(a,_consts[60]))
bl=m.T0[bk].(func(*base.Module,int32)int32)(m,e)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
bn=28166848
bo= *(*int32)(unsafe.Add(a,_consts[58]))
*(*int32)(unsafe.Add(a,_consts[58]))=bo-bl
bp=28166884
bq= *(*int32)(unsafe.Add(a,_consts[62]))
*(*int32)(unsafe.Add(a,_consts[62]))=bq-1
goto X
z:bw= *_i32(a,uint32(b)+104)
*_u16(a,uint32(bw+o*20-18))=uint16(d)
goto A
B:by=Fn23055(m,b,40,ar,aq,0)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
goto C
D:at=28167352
goto E
F:if g==0{goto b
}
J=int32(*_u8(a,uint32(l0)+19))
if 7<uint32(J){goto b
}
bF=J+1
*_u8(a,uint32(l0)+19)=uint8(bF)
*_i32(a,uint32(r+J<<2))=g
goto b
G:bJ= *_i32(a,uint32(y))
K=bJ
goto H
I:bL=Fn23055(m,b,167,au,K,0)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
goto J
K:bP=int32(*_u8(a,uint32(f)+4))
if bP&16==0{goto d
}
bQ= *_i32(a,uint32(i)+356)
if uint32(bQ)<=uint32(f){goto Y
}
bR= *_i32(a,uint32(i)+348)
if uint32(bR)<=uint32(f){goto Z
}
bT= *_i32(a,uint32(i)+352)
if!(uint32(f)<uint32(bT)){bU= *_i32(a,uint32(i)+336)
*_i32(a,uint32(f))=bU
*_i32(a,uint32(i)+336)=f
goto d
}
Y:bV= *_i32(a,uint32(i)+528)
if bV!=0{goto aa
}
bX= *(*int32)(unsafe.Add(a,_consts[47]))
if bX!=0{goto ab
}
ac:b5= *(*int32)(unsafe.Add(a,_consts[65]))
m.T0[b5].(func(*base.Module,int32))(m,f)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
goto d
Z:bS= *_i32(a,uint32(i)+344)
*_i32(a,uint32(f))=bS
*_i32(a,uint32(i)+344)=f
goto d
aa:Fn22852(m,i,f)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
goto d
ab:bY= *(*int32)(unsafe.Add(a,_consts[60]))
bZ=m.T0[bY].(func(*base.Module,int32)int32)(m,f)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
b1=28166848
b2= *(*int32)(unsafe.Add(a,_consts[58]))
*(*int32)(unsafe.Add(a,_consts[58]))=b2-bZ
b3=28166884
b4= *(*int32)(unsafe.Add(a,_consts[62]))
*(*int32)(unsafe.Add(a,_consts[62]))=b4-1
goto ac
}
func Fn23928(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aP,aQ,aR,p,b,f,e,g,K,q,c,L,N,O,P,aS int32
var Q,R,aT,aU,S,T,aV,aW,aX,aY,U,V,aZ,W,a0,X int32
var a1,Y,a2,Z,a3,a4,a5,a6,h,i,a7,aa,ab,d,a8,a9 int32
var ba,bb,bc,z,bd,w,be,bf,bg,bh,bi,bj,bk,ac,ad,ae int32
var bl,bm,bn,bo,bp,bq,br,x,bs,bt,bu,bv,bw,bx,by,bz int32
var bA,bB,bC,bD,af,bE,ag,r,ah,j,bF,bG,ai,bH,aj,bI int32
var bJ,bK,bL,bM,bN,bO,bP,bQ,ak,al,s,am,k,bR,bS,an int32
var bT,bU,bV,bW,A,bX,t,bY,bZ,b0,b1,b2,b3,b4,B,ao int32
var ap,b5,b6,b7,b8,b9,ca,cb,y,cc,cd,ce,cf,cg,ch,ci int32
var cj,ck,cl,cm,cn,aq,co,ar,cp,as,u,at,l,cq,cr,au int32
var cs,av,ct,cu,cv,cw,cx,cy,aw,cz,cA,cB,cC,cD,cE,cF int32
var cG,cH,ax,ay,v,az,n,cI,cJ,aA,cK,cL,cM,cN,cO,cP int32
var o int32
var aB,C,cQ,D,cR,aC,aD,aE,cS,cT,cU,aF,cV,E,cW,aG int64
var aH,cX,cY,F,cZ,G,c0,H,c1,aI,aJ,aK,c2,c3,c4,aL int64
var c5,c6,aM,c7,I,c8,aN,aO,c9,da,J,db int64
_,_,_,_,_,_=bo,bw,by,b8,cg,ci
aP=m.G0
aQ=m.G4
if aP-aQ<65536{goto o
}
aR=m.G0
p=aR-16
m.G0=p
b= *_i32(a,uint32(l0)+4)
f= *_i32(a,uint32(l0))
e=p+12
g= *_i32(a,uint32(f)+4)
if uint32(g)<=uint32(l1){goto p
}
q= *_i32(a,uint32(f))
c=q+l1
L=int32(*_u8(a,uint32(c)))
N=int32(uint32(L)>>4)
if uint32(L)<=191{h=N
i=1
goto d
}
switch N-12{case 0:goto q
case 1:goto r
case 2:goto s
default:}
U=l1+8
if uint32(g)<=uint32(U){goto t
}
aZ=int32(*_u8(a,uint32(c+1)))
if aZ!=0{goto u
}
a0=int32(*_u8(a,uint32(c+2)))
if a0!=0{goto v
}
a1=int32(*_u8(a,uint32(c+3)))
if a1!=0{goto w
}
a2=int32(*_u8(a,uint32(c+4)))
if a2!=0{goto x
}
a3=int32(*_u8(a,uint32(U+q)))
a4=int32(*_u8(a,uint32(c+6)))
a5=int32(*_u8(a,uint32(c+5)))
a6=int32(*_u8(a,uint32(c+7)))
h=a3|(a4<<16|a5<<24|a6<<8)
i=9
d:aB=base.I64_extend_i32_u(i)+(base.I64_extend_i32_u(h)+base.I64_extend_i32_u(l1))
if uint64(base.I64_extend_i32_u(g))<uint64(aB){goto y
}
z:aa=h
ab=i
A: *_i32(a,uint32(e))=aa
d=ab
b:if d==0{goto B
}
bb= *_i32(a,uint32(f))
bc=int32(*_u8(a,uint32(bb+l1)))
switch bc&15-11{case 0:goto C
case 1:goto D
default:}
cO=Fn23402(m,f,l1,b)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
o=cO
c:m.G0=p+16
return o
o:base.Wasm_trap_unreachable()
for{}
p:K=0
*_i32(a,uint32(e))=K
d=K
goto b
s:S=l1+4
if uint32(g)<=uint32(S){goto E
}
aV=int32(*_u8(a,uint32(S+q)))
aW=int32(*_u8(a,uint32(c+2)))
aX=int32(*_u8(a,uint32(c+1)))
aY=int32(*_u8(a,uint32(c+3)))
h=aV|(aW<<16|aX<<24|aY<<8)
i=5
goto d
r:Q=l1+2
if uint32(g)<=uint32(Q){goto F
}
aT=int32(*_u8(a,uint32(Q+q)))
aU=int32(*_u8(a,uint32(c+1)))
h=aT|aU<<8
i=3
goto d
q:O=l1+1
if!(uint32(g)<=uint32(O)){aS=int32(*_u8(a,uint32(O+q)))
h=aS
i=2
goto d
}
P=0
*_i32(a,uint32(e))=P
d=P
goto b
F:R=0
*_i32(a,uint32(e))=R
d=R
goto b
E:T=0
*_i32(a,uint32(e))=T
d=T
goto b
t:V=0
*_i32(a,uint32(e))=V
d=V
goto b
u:W=0
*_i32(a,uint32(e))=W
d=W
goto b
v:X=0
*_i32(a,uint32(e))=X
d=X
goto b
w:Y=0
*_i32(a,uint32(e))=Y
d=Y
goto b
x:Z=0
*_i32(a,uint32(e))=Z
d=Z
goto b
y:a7= *_i32(a,uint32(f)+40)
if uint64(base.I64_extend_i32_u(g-a7))<uint64(aB){aa=0
ab=0
goto A
}
goto z
B:a8=int32(*_u8(a,uint32(b)+25))
a9=a8|2
*_u8(a,uint32(b)+25)=uint8(a9)
ba= *_i32(a,uint32(f)+4)
o=ba+1
goto c
D:A=l1+d
bX= *_i32(a,uint32(p)+12)
t=A+bX
G= *_i64(a,uint32(b)+16)
c0= *_i64(a,uint32(b)+8)
if uint64(c0)<=uint64(G){goto G
}
*_i64(a,uint32(b)+16)=G+1
bZ= *_i32(a,uint32(b)+4)
b0=123
*_u8(a,uint32(bZ+base.I32_wrap_i64(G)))=uint8(b0)
H:if uint32(t)<=uint32(A){goto f
}
H= *_i64(a,uint32(b)+16)
c1= *_i64(a,uint32(b)+8)
if uint64(c1)<=uint64(H){goto I
}
*_i64(a,uint32(b)+16)=H+1
b2= *_i32(a,uint32(b)+4)
b3=10
*_u8(a,uint32(b2+base.I32_wrap_i64(H)))=uint8(b3)
J:b4= *_i32(a,uint32(l0)+16)
B=b4+1
*_i32(a,uint32(l0)+16)=B
if 1000<=uint32(B){goto K
}
aq=B
L: *_u16(a,uint32(f)+32)=uint16(aq)
co=int32(*_u8(a,uint32(b)+25))
if co!=0{goto e
}
ar=A
M:cp= *_i32(a,uint32(l0)+16)
if cp!=0{goto N
}
O:av=Fn23402(m,f,ar,b)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
if uint32(t)<uint32(av){goto P
}
c4= *_i64(a,uint32(b)+8)
aL= *_i64(a,uint32(b)+16)
if uint64(c4)<=uint64(aL+2){goto Q
}
cx= *_i32(a,uint32(b)+4)
cy=8250
*_u16(a,uint32(cx+base.I32_wrap_i64(aL)))=uint16(cy)
c5= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+16)=c5+2
R:aw=Fn23928(m,l0,av)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
if uint32(t)<=uint32(aw){goto e
}
c6= *_i64(a,uint32(b)+8)
aM= *_i64(a,uint32(b)+16)
if uint64(c6)<=uint64(aM+2){goto S
}
cB= *_i32(a,uint32(b)+4)
cC=2604
*_u16(a,uint32(cB+base.I32_wrap_i64(aM)))=uint16(cC)
c7= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+16)=c7+2
T:cD=int32(*_u8(a,uint32(b)+25))
if cD==0{ar=aw
goto M
}
e:I= *_i64(a,uint32(b)+16)
c8= *_i64(a,uint32(b)+8)
if uint64(c8)<=uint64(I){goto U
}
*_i64(a,uint32(b)+16)=I+1
cF= *_i32(a,uint32(b)+4)
cG=10
*_u8(a,uint32(cF+base.I32_wrap_i64(I)))=uint8(cG)
V:cH= *_i32(a,uint32(l0)+16)
ax=cH-1
*_i32(a,uint32(l0)+16)=ax
if ax==0{goto f
}
ay=0
W:v= *_i32(a,uint32(l0)+12)
if v==0{goto g
}
az= *_i32(a,uint32(l0)+8)
n= *_i32(a,uint32(l0)+4)
aN= *_i64(a,uint32(n)+16)
aO=base.I64_extend_i32_u(v)
c9= *_i64(a,uint32(n)+8)
if uint64(c9)<=uint64(aN+aO){goto X
}
if v!=0{goto Y
}
Z:da= *_i64(a,uint32(n)+16)
*_i64(a,uint32(n)+16)=da+aO
g:aA=ay+1
cK= *_i32(a,uint32(l0)+16)
if uint32(aA)<uint32(cK){ay=aA
goto W
}
f:J= *_i64(a,uint32(b)+16)
db= *_i64(a,uint32(b)+8)
if uint64(db)<=uint64(J){goto aa
}
*_i64(a,uint32(b)+16)=J+1
cM= *_i32(a,uint32(b)+4)
cN=125
*_u8(a,uint32(cM+base.I32_wrap_i64(J)))=uint8(cN)
o=t
goto c
C:z=l1+d
bd= *_i32(a,uint32(p)+12)
w=z+bd
C= *_i64(a,uint32(b)+16)
cQ= *_i64(a,uint32(b)+8)
if uint64(cQ)<=uint64(C){goto ab
}
*_i64(a,uint32(b)+16)=C+1
bf= *_i32(a,uint32(b)+4)
bg=91
*_u8(a,uint32(bf+base.I32_wrap_i64(C)))=uint8(bg)
ac:if uint32(w)<=uint32(z){goto h
}
D= *_i64(a,uint32(b)+16)
cR= *_i64(a,uint32(b)+8)
if uint64(cR)<=uint64(D){goto ad
}
*_i64(a,uint32(b)+16)=D+1
bi= *_i32(a,uint32(b)+4)
bj=10
*_u8(a,uint32(bi+base.I32_wrap_i64(D)))=uint8(bj)
ae:bk= *_i32(a,uint32(l0)+16)
ac=bk+1
*_i32(a,uint32(l0)+16)=ac
if 1000<=uint32(ac){goto af
}
ag:bD=int32(*_u8(a,uint32(b)+25))
if bD!=0{goto i
}
af=z
ah:bE= *_i32(a,uint32(l0)+16)
if bE!=0{goto ai
}
aj:aj=Fn23928(m,l0,af)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
if uint32(w)<=uint32(aj){goto i
}
cU= *_i64(a,uint32(b)+8)
aF= *_i64(a,uint32(b)+16)
if uint64(cU)<=uint64(aF+2){goto ak
}
bK= *_i32(a,uint32(b)+4)
bL=2604
*_u16(a,uint32(bK+base.I32_wrap_i64(aF)))=uint16(bL)
cV= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+16)=cV+2
al:bM=int32(*_u8(a,uint32(b)+25))
if bM==0{af=aj
goto ah
}
i:E= *_i64(a,uint32(b)+16)
cW= *_i64(a,uint32(b)+8)
if uint64(cW)<=uint64(E){goto am
}
*_i64(a,uint32(b)+16)=E+1
bO= *_i32(a,uint32(b)+4)
bP=10
*_u8(a,uint32(bO+base.I32_wrap_i64(E)))=uint8(bP)
an:bQ= *_i32(a,uint32(l0)+16)
ak=bQ-1
*_i32(a,uint32(l0)+16)=ak
if ak==0{goto h
}
al=0
ao:s= *_i32(a,uint32(l0)+12)
if s==0{goto j
}
am= *_i32(a,uint32(l0)+8)
k= *_i32(a,uint32(l0)+4)
aG= *_i64(a,uint32(k)+16)
aH=base.I64_extend_i32_u(s)
cX= *_i64(a,uint32(k)+8)
if uint64(cX)<=uint64(aG+aH){goto ap
}
if s!=0{goto aq
}
ar:cY= *_i64(a,uint32(k)+16)
*_i64(a,uint32(k)+16)=cY+aH
j:an=al+1
bT= *_i32(a,uint32(l0)+16)
if uint32(an)<uint32(bT){al=an
goto ao
}
h:F= *_i64(a,uint32(b)+16)
cZ= *_i64(a,uint32(b)+8)
if uint64(cZ)<=uint64(F){goto as
}
*_i64(a,uint32(b)+16)=F+1
bV= *_i32(a,uint32(b)+4)
bW=93
*_u8(a,uint32(bV+base.I32_wrap_i64(F)))=uint8(bW)
o=w
goto c
ab:Fn23405(m,b,91)
a=m.M
be=m.ExcPending
if be==0{goto ac
}
a:return 0
ad:Fn23405(m,b,10)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
goto ae
af:ad= *_i32(a,uint32(b))
ae=1
*_i32(a,uint32(ad)+20)=ae
bl=int32(*_u8(a,uint32(b)+25))
bm=bl|4
*_u8(a,uint32(b)+25)=uint8(bm)
bn= *_i32(a,uint32(ad))
bo=Fn22917(m,bn,8693949,-1,ae,-1)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
bq=int32(*_u8(a,uint32(b)+24))
if bq!=0{goto k
}
br= *_i32(a,uint32(b)+4)
x=br-8
aC= *_i64(a,uint32(x))
if 2<=uint64(aC){goto at
}
bs= *(*int32)(unsafe.Add(a,_consts[47]))
if bs!=0{goto au
}
av:bA= *(*int32)(unsafe.Add(a,_consts[65]))
m.T0[bA].(func(*base.Module,int32))(m,x)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
k:bC=1
*_u8(a,uint32(b)+24)=uint8(bC)
*_i64(a,uint32(b)+16)=0
*_i64(a,uint32(b)+8)=100
*_i32(a,uint32(b)+4)=b+26
goto ag
at: *_i64(a,uint32(x))=aC-1
goto k
au:bt= *(*int32)(unsafe.Add(a,_consts[60]))
bu=m.T0[bt].(func(*base.Module,int32)int32)(m,x)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
bw=28166848
bx= *(*int32)(unsafe.Add(a,_consts[58]))
*(*int32)(unsafe.Add(a,_consts[58]))=bx-bu
by=28166884
bz= *(*int32)(unsafe.Add(a,_consts[62]))
*(*int32)(unsafe.Add(a,_consts[62]))=bz-1
goto av
ai:ag=0
aw:r= *_i32(a,uint32(l0)+12)
if r==0{goto l
}
ah= *_i32(a,uint32(l0)+8)
j= *_i32(a,uint32(l0)+4)
aD= *_i64(a,uint32(j)+16)
aE=base.I64_extend_i32_u(r)
cS= *_i64(a,uint32(j)+8)
if uint64(cS)<=uint64(aD+aE){goto ax
}
if r!=0{goto ay
}
az:cT= *_i64(a,uint32(j)+16)
*_i64(a,uint32(j)+16)=cT+aE
l:ai=ag+1
bH= *_i32(a,uint32(l0)+16)
if uint32(ai)<uint32(bH){ag=ai
goto aw
}
goto aj
ax:Fn23379(m,j,ah,r)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
goto l
ay:bG= *_i32(a,uint32(j)+4)
base.MemoryCopy(m,bG+base.I32_wrap_i64(aD),ah,r)
goto az
ak:Fn23379(m,b,9823247,2)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
goto al
am:Fn23405(m,b,10)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
goto an
ap:Fn23379(m,k,am,s)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
goto j
aq:bS= *_i32(a,uint32(k)+4)
base.MemoryCopy(m,bS+base.I32_wrap_i64(aG),am,s)
goto ar
as:Fn23405(m,b,93)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
o=w
goto c
G:Fn23405(m,b,123)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
goto H
I:Fn23405(m,b,10)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
goto J
K:ao= *_i32(a,uint32(b))
ap=1
*_i32(a,uint32(ao)+20)=ap
b5=int32(*_u8(a,uint32(b)+25))
b6=b5|4
*_u8(a,uint32(b)+25)=uint8(b6)
b7= *_i32(a,uint32(ao))
b8=Fn22917(m,b7,8693949,-1,ap,-1)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
ca=int32(*_u8(a,uint32(b)+24))
if ca!=0{goto m
}
cb= *_i32(a,uint32(b)+4)
y=cb-8
aI= *_i64(a,uint32(y))
if 2<=uint64(aI){goto aA
}
cc= *(*int32)(unsafe.Add(a,_consts[47]))
if cc!=0{goto aB
}
aC:ck= *(*int32)(unsafe.Add(a,_consts[65]))
m.T0[ck].(func(*base.Module,int32))(m,y)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
m:cm=1
*_u8(a,uint32(b)+24)=uint8(cm)
*_i64(a,uint32(b)+16)=0
*_i64(a,uint32(b)+8)=100
*_i32(a,uint32(b)+4)=b+26
cn= *_i32(a,uint32(l0)+16)
aq=cn
goto L
aA: *_i64(a,uint32(y))=aI-1
goto m
aB:cd= *(*int32)(unsafe.Add(a,_consts[60]))
ce=m.T0[cd].(func(*base.Module,int32)int32)(m,y)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
cg=28166848
ch= *(*int32)(unsafe.Add(a,_consts[58]))
*(*int32)(unsafe.Add(a,_consts[58]))=ch-ce
ci=28166884
cj= *(*int32)(unsafe.Add(a,_consts[62]))
*(*int32)(unsafe.Add(a,_consts[62]))=cj-1
goto aC
N:as=0
aD:u= *_i32(a,uint32(l0)+12)
if u==0{goto n
}
at= *_i32(a,uint32(l0)+8)
l= *_i32(a,uint32(l0)+4)
aJ= *_i64(a,uint32(l)+16)
aK=base.I64_extend_i32_u(u)
c2= *_i64(a,uint32(l)+8)
if uint64(c2)<=uint64(aJ+aK){goto aE
}
if u!=0{goto aF
}
aG:c3= *_i64(a,uint32(l)+16)
*_i64(a,uint32(l)+16)=c3+aK
n:au=as+1
cs= *_i32(a,uint32(l0)+16)
if uint32(au)<uint32(cs){as=au
goto aD
}
goto O
aE:Fn23379(m,l,at,u)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
goto n
aF:cr= *_i32(a,uint32(l)+4)
base.MemoryCopy(m,cr+base.I32_wrap_i64(aJ),at,u)
goto aG
P:cu=int32(*_u8(a,uint32(b)+25))
cv=cu|2
*_u8(a,uint32(b)+25)=uint8(cv)
goto e
Q:Fn23379(m,b,9614983,2)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
goto R
S:Fn23379(m,b,9823247,2)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
goto T
U:Fn23405(m,b,10)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
goto V
X:Fn23379(m,n,az,v)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
goto g
Y:cJ= *_i32(a,uint32(n)+4)
base.MemoryCopy(m,cJ+base.I32_wrap_i64(aN),az,v)
goto Z
aa:Fn23405(m,b,125)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
o=t
goto c
}
func Fn24749(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var be,bf,bg,b,t,ag,ah,ai,bh,aj,bi,bj,bk,bl,bm,ak int32
var bn,al,bo,bp,bq,br,bs,bt,e,l,bu,am,an,d,bv,F int32
var u,ao,bw,ap,aq,G,bx,ar,as,at,v,w,by,bz,H,g int32
var bA,bB,I,au,bC,bD,bE,bF,bG,bH,J,av,bI,K,aw,L int32
var bJ,ax,bK,n,bL,bM,ay,bN,N,az,O,bO,aA,aB,P,bP int32
var o,aC,bQ,bR,bS,aD,bT,bU,bV,Q,aE,R,bW,aF,aG,S int32
var aH,bX,bY,bZ,b0,b1,b2,b3,b4,b5,b6,aI,b7,b8,b9,aJ int32
var ca,cb,cc,cd,ce,cf,cg,ch,ci,p,T,cj,aK,aL,aM,c int32
var x,q,aN,U,ck,cl,y,aO,z,r,cm,cn,aP,aQ,aR,f int32
var co,cp,j,aS,V,cq,cr,cs,ct,aT,cu,aU,cv,cw,aV,cx int32
var A,aW,aX,aY,W,cy,aZ,X,B,C,cz,cA,a0,a1,D,a2 int32
var Y,a3,k,Z,cB,cC,cD,cE,h,cF,cG,aa,cH,cI,i,cJ int32
var a4,cK,a5,cL,cM int32
var a6,ab,a7,a8,cN,cO,ac,cP,cQ,cR,cS,ad,cT,cU,a9,cV int64
var cW,ba,bb,cX,cY,cZ,c0,c1,ae,s,af,bc,E,bd,c2 int64
_=bJ
be=m.G0
bf=m.G4
if be-bf<65536{goto E
}
bg=m.G0
b=bg-96
m.G0=b
t= *_i32(a,uint32(l1)+16)
if t==0{goto j
}
ag= *_i32(a,uint32(t)+444)
if ag==0{goto j
}
ah=ag-1
*_i32(a,uint32(t)+444)=ah
if ah!=0{goto j
}
*_i32(a,uint32(t)+8)=0
j:ai=0
*_i32(a,uint32(l1)+16)=ai
bh=int32(*_u8(a,uint32(l1)+1075))
if bh&64==ai{goto f
}
aj= *_i32(a,uint32(l1)+2064)
if aj!=0{goto F
}
bk= *(*int32)(unsafe.Add(a,_consts[73]))
if bk<=0{goto f
}
G:bl= *_i32(a,uint32(l0)+444)
*_i32(a,uint32(b)+80)=bl
Fn24494(m,l1,8443805,b+80)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
f:ak= *_i32(a,uint32(l0)+444)
if ak!=0{goto H
}
bs= *_i32(a,uint32(l1)+2164)
*_i32(a,uint32(l1)+2164)=bs|2048
bt=m.G0
e=bt-48
m.G0=e
l= *_i32(a,uint32(l1)+40)
if l==0{goto n
}
bu=int32(*_u8(a,uint32(l)+4))
if bu&8==0{goto n
}
d=l+128
I:if d==0{goto g
}
a6= *_i64(a,uint32(l1)+728)
if a6== -1{goto g
}
if l==0{goto o
}
if d!=l+128{goto o
}
Fn24447(m,l1,3)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
o:ab=a6
J:F=l1+1096
Fn25425(m,F)
a=m.M
a7= *_i64(a,uint32(F)+8)
*_i64(a,uint32(e)+8)=a7
a8= *_i64(a,uint32(F))
*_i64(a,uint32(e))=a8
*_i64(a,uint32(e)+16)=a8
*_i64(a,uint32(e)+24)=a7
*_i64(a,uint32(e)+32)=0
*_i64(a,uint32(e)+40)=ab
u=e+16
ao=0
if d==ao{goto k
}
bw= *_i32(a,uint32(d))
if bw==0{goto k
}
ap= *_i32(a,uint32(d)+16)
if ap==0{goto k
}
aq=ap
G=ao
K:bx= *_i32(a,uint32(d))
ar=bx+G<<2
as= *_i32(a,uint32(ar))
if as!=0{goto L
}
K=aq
M:aw=G+1
if uint32(aw)<uint32(K){aq=K
G=aw
goto K
}
k:cR= *_i64(a,uint32(e)+32)
cS=base.I64_div_s(cR,int64(2))
L= *_i32(a,uint32(d)+20)
bJ=base.B2i32(uint32(L)<30000)
if uint32(L)<30000{goto N
}
if uint32(L)<30000{goto O
}
ad=cS
P:if ad!=0{ab=ad
goto J
}
N:ax= *_i32(a,uint32(l1)+40)
if ax==0{goto g
}
if d!=ax+128{goto g
}
Fn24449(m,l1,3)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
g:m.G0=e+48
n= *_i32(a,uint32(l1)+1072)
bL=int32(*_u8(a,uint32(l0)+440))
if bL&4!=0{o=n
goto l
}
if n<0{o=n
goto l
}
bM=int32(*_u8(a,uint32(l2)))
if n&1!=0{goto p
}
ay= *_i32(a,uint32(l0)+36)
if ay==0{goto p
}
bN=int32(*_u8(a,uint32(ay)+26))
if bN&1==0{o=n
goto l
}
p:if bM&1==0{goto q
}
N=0
if l0==N{P=N
goto r
}
az= *_i32(a,uint32(l0)+192)
if az==0{P=N
goto r
}
O=az
Q:bO= *_i32(a,uint32(O))
aA= *_i32(a,uint32(bO)+4)
if aA&7==0{goto R
}
S:P=int32(uint32(aA&4)>>2)
r:if P!=0{goto q
}
bP= *_i32(a,uint32(l1)+1072)
o=bP
l:if o&1073741824==0{goto h
}
aC= *_i32(a,uint32(l1)+2064)
if aC!=0{goto T
}
bS= *(*int32)(unsafe.Add(a,_consts[73]))
if bS<=0{goto h
}
U:cT= *_i64(a,uint32(l0))
aD= *_i32(a,uint32(l0)+12)
bT=int32(*_u16(a,uint32(aD)+20))
bU= *_i32(a,uint32(l0)+440)
bV=int32(*_u8(a,uint32(l2)))
Q=0
if l0==Q{S=Q
goto s
}
aE= *_i32(a,uint32(l0)+192)
if aE==0{S=Q
goto s
}
R=aE
V:bW= *_i32(a,uint32(R))
aF= *_i32(a,uint32(bW)+4)
if aF&7==0{goto W
}
X:S=int32(uint32(aF&4)>>2)
s: *_i32(a,uint32(b+60))=S
aH=1
*_i32(a,uint32(b+56))=bV&aH
*_i32(a,uint32(b+52))=int32(uint32(bU)>>2)&aH
*_i32(a,uint32(b+48))=int32(uint32(o)>>31)
*_i32(a,uint32(b)+44)=bT
*_i32(a,uint32(b)+40)=aD+23
*_i64(a,uint32(b)+32)=cT
Fn24494(m,l1,9092066,b+32)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
h:if l0==0{goto d
}
switch int32(1){case 0:goto Y
case 1:goto Z
case 2:goto aa
default:}
d:b2=int32(*_u8(a,uint32(l2)))
Fn24421(m,l1,l0,b2&1)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
b:m.G0=b+96
return
E:base.Wasm_trap_unreachable()
for{}
F:bi= *_i32(a,uint32(aj)+4)
if bi<=0{goto f
}
bj= *(*int32)(unsafe.Add(a,_consts[73]))
if 0<bj{goto G
}
goto f
a:return
H:bn=int32(*_u8(a,uint32(l1)+1075))
if bn&64==0{goto b
}
al= *_i32(a,uint32(l1)+2064)
if al!=0{goto ab
}
bq= *(*int32)(unsafe.Add(a,_consts[73]))
if bq<=0{goto b
}
ac: *_i32(a,uint32(b)+64)=ak
Fn24494(m,l1,9599358,b- -64)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
goto b
ab:bo= *_i32(a,uint32(al)+4)
if bo<=0{goto b
}
bp= *(*int32)(unsafe.Add(a,_consts[73]))
if 0<bp{goto ac
}
goto b
n:am= *_i32(a,uint32(l1)+20)
if am!=0{goto ad
}
an=0
ae:d=an
goto I
ad:an=am+164
goto ae
L:at=as
v=ar
af:w= *_i32(a,uint32(at)+4)
cN= *_i64(a,uint32(w)+8)
if cN!=0{goto t
}
by= *_i32(a,uint32(w)+16)
if by!=0{goto t
}
H=0
u:g= *_i32(a,uint32(v))
if H==0{J=g
goto ag
}
bA= *_i32(a,uint32(g))
*_i32(a,uint32(v))=bA
bB= *_i32(a,uint32(d)+20)
*_i32(a,uint32(d)+20)=bB-1
I= *_i32(a,uint32(g)+4)
if I!=0{goto ah
}
ai:bG= *(*int32)(unsafe.Add(a,_consts[74]))
m.T0[bG].(func(*base.Module,int32))(m,g)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
J=v
ag:av= *_i32(a,uint32(J))
if av!=0{at=av
v=J
goto af
}
bI= *_i32(a,uint32(d)+16)
K=bI
goto M
t:cO=Fn25426(m,u,w+8)
a=m.M
bz= *_i32(a,uint32(w))
ac=cO<<(uint(base.I64_extend_i32_u(base.B2i32(bz==0)))%64)
cP= *_i64(a,uint32(u)+24)
if cP<=ac{goto aj
}
cQ= *_i64(a,uint32(u)+16)
if cQ<ac{goto ak
}
al:H=0
goto u
aj:H=1
goto u
ak: *_i64(a,uint32(u)+16)=ac
goto al
ah:au= *_i32(a,uint32(g)+8)
if au!=0{goto am
}
bE= *_i32(a,uint32(d)+12)
m.T0[bE].(func(*base.Module,int32))(m,I)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
an: *_i32(a,uint32(g)+4)=0
goto ai
am:bC= *_i32(a,uint32(g)+12)
m.T0[au].(func(*base.Module,int32,int32,int32))(m,g+16,bC,I)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
goto an
O:ad=ab
goto P
q:b4=Fn24338(m,l1,l0)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
if b4==0{goto ao
}
ci=m.G0
p=ci-16
m.G0=p
T= *_i32(a,uint32(l1)+40)
if T==0{goto v
}
cj=int32(*_u8(a,uint32(T)+4))
if cj&32==0{goto v
}
c=T+56
w:x=1
q= *_i32(a,uint32(l1)+20)
if q==0{i=x
goto c
}
aN= *_i32(a,uint32(q)+476)
if aN==0{goto ap
}
z=aN
a9=0
aq:r=l1+1096
Fn25425(m,r)
a=m.M
cV= *_i64(a,uint32(r)+8)
*_i64(a,uint32(l0)+128)=cV
cW= *_i64(a,uint32(r))
*_i64(a,uint32(l0)+120)=cW
ba= *_i64(a,uint32(r)+8)
bb= *_i64(a,uint32(r))
*_i64(a,uint32(l0)+152)=bb
*_i64(a,uint32(l0)+160)=ba
*_i64(a,uint32(l0)+136)=bb
*_i64(a,uint32(l0)+144)=ba
if c==0{i=x
goto c
}
if z==0{i=x
goto c
}
cm=int32(*_u8(a,uint32(c)+68))
cn= *_i32(a,uint32(l1)+4)
if cn==0{goto ar
}
aP= *_i32(a,uint32(l1)+20)
if aP!=0{aR=aP
goto x
}
aQ= *_i32(a,uint32(l1)+44)
if aQ!=0{aR=aQ
goto x
}
j=l1
y:aS=cm&1
if aS==0{goto as
}
at:aT= *_i32(a,uint32(c)+24)
if uint32(aT)<=uint32(z){h=x
goto m
}
cu=int32(*_u8(a,uint32(l1)+1075))
if cu&64==0{goto z
}
aU= *_i32(a,uint32(l1)+2064)
if aU!=0{goto au
}
av: *_i32(a,uint32(p)+4)=z
*_i32(a,uint32(p))=aT
Fn24489(m,l1,8444658,p)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
z:aV=0
cx=m.G0
A=cx-16
m.G0=A
aW=A+4
Fn24540(m,c,aW)
a=m.M
aX=Fn24541(m,aW)
a=m.M
if aX!=0{goto aw
}
k=aV
ax:m.G0=A+16
Z=base.B2i32(k!=l0)
if k==0{h=Z
goto m
}
cB= *_i32(a,uint32(c)+64)
if cB!=0{goto ay
}
Fn24422(m,c,j,k,0)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
h=Z
m:if aS!=0{i=h
goto c
}
cF=int32(*_u8(a,uint32(c)+68))
cG=cF&254
*_u8(a,uint32(c)+68)=uint8(cG)
aa= *_i32(a,uint32(c)+64)
if aa==0{i=h
goto c
}
cH=int32(*_u8(a,uint32(aa)+4))
if cH&32==0{i=h
goto c
}
Fn24448(m,aa,j)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
i=h
c:m.G0=p+16
if i!=0{goto az
}
*_i64(a,uint32(l1)+1568)= -1
goto b
R:aB= *_i32(a,uint32(O)+4)
if aB!=0{O=aB
goto Q
}
goto S
T:bQ= *_i32(a,uint32(aC)+4)
if bQ<=0{goto h
}
bR= *(*int32)(unsafe.Add(a,_consts[73]))
if 0<bR{goto U
}
goto h
W:aG= *_i32(a,uint32(R)+4)
if aG!=0{R=aG
goto V
}
goto X
aa:b0=Fn24323(m,l0)
a=m.M
if b0!=0{goto d
}
b1= *_i32(a,uint32(l0)+440)
*_i32(a,uint32(l0)+440)=b1|4
goto d
Z:bZ= *_i32(a,uint32(l0)+440)
*_i32(a,uint32(l0)+440)=bZ|4
goto d
Y:bY= *_i32(a,uint32(l0)+440)
*_i32(a,uint32(l0)+440)=bY& -5
goto d
ao:b6=int32(*_u8(a,uint32(l1)+1075))
if b6&64==0{goto i
}
aI= *_i32(a,uint32(l1)+2064)
if aI!=0{goto aA
}
b9= *(*int32)(unsafe.Add(a,_consts[73]))
if b9<=0{goto i
}
aB:cU= *_i64(a,uint32(l0))
aJ= *_i32(a,uint32(l0)+12)
ca=int32(*_u16(a,uint32(aJ)+20))
*_i32(a,uint32(b)+12)=ca
*_i32(a,uint32(b)+8)=aJ+23
*_i64(a,uint32(b))=cU
Fn24494(m,l1,8844754,b)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
i:if l0==0{goto e
}
switch int32(1){case 0:goto aC
case 1:goto aD
case 2:goto aE
default:}
e:cg=int32(*_u8(a,uint32(l2)))
Fn24421(m,l1,l0,cg&1)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
goto b
aA:b7= *_i32(a,uint32(aI)+4)
if b7<=0{goto i
}
b8= *(*int32)(unsafe.Add(a,_consts[73]))
if 0<b8{goto aB
}
goto i
aE:ce=Fn24323(m,l0)
a=m.M
if ce!=0{goto e
}
cf= *_i32(a,uint32(l0)+440)
*_i32(a,uint32(l0)+440)=cf|4
goto e
aD:cd= *_i32(a,uint32(l0)+440)
*_i32(a,uint32(l0)+440)=cd|4
goto e
aC:cc= *_i32(a,uint32(l0)+440)
*_i32(a,uint32(l0)+440)=cc& -5
goto e
v:aK= *_i32(a,uint32(l1)+44)
if aK!=0{goto aF
}
aL= *_i32(a,uint32(l1)+20)
if aL!=0{goto aG
}
aM=0
aH:c=aM
goto w
aF:c=aK+368
goto w
aG:aM=aL+368
goto aH
ap:U=0
if q==U{y=U
goto A
}
ck= *_i32(a,uint32(q)+144)
if ck==0{y=U
goto A
}
cl= *_i32(a,uint32(q+16)+12)
y=cl-1
A:if y<0{goto aI
}
aO=y<<1
aJ:z=aO
a9=1000
goto aq
aI:aO= -1
goto aJ
ar:j=l1
goto y
x:f= *_i32(a,uint32(aR)+144)
if l1!=f{goto aK
}
aL:j=f
goto y
aK:cX= *_i64(a,uint32(l1)+432)
*_i64(a,uint32(f)+432)=cX
cY= *_i64(a,uint32(l1)+440)
*_i64(a,uint32(f)+440)=cY
cZ= *_i64(a,uint32(l1)+1000)
*_i64(a,uint32(f)+1000)=cZ
c0= *_i64(a,uint32(l1)+952)
*_i64(a,uint32(f)+952)=c0
c1= *_i64(a,uint32(l1)+976)
*_i64(a,uint32(f)+976)=c1
co= *_i32(a,uint32(f)+1076)
cp= *_i32(a,uint32(l1)+1076)
*_i32(a,uint32(f)+1076)=co&-3|cp&2
goto aL
as:V= *_i32(a,uint32(c)+64)
if V==0{goto B
}
cq=int32(*_u8(a,uint32(V)+4))
if cq&32==0{goto B
}
Fn24446(m,V,j)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
B:cs=int32(*_u8(a,uint32(c)+68))
ct=cs|1
*_u8(a,uint32(c)+68)=uint8(ct)
goto at
au:cv= *_i32(a,uint32(aU)+4)
if cv<=0{goto z
}
goto av
aw:aY=aX
ae= -1
W=aV
aM:cy= *_i32(a,uint32(aY)+4)
aZ= *_i32(a,uint32(cy))
if aZ!=0{goto aN
}
bd=ae
Y=W
aO:a3=Fn24541(m,A+4)
a=m.M
if a3!=0{aY=a3
ae=bd
W=Y
goto aM
}
k=Y
goto ax
aN:X=aZ
s=ae
B=W
aP:C= *_i32(a,uint32(X)+4)
cz= *_i32(a,uint32(C)+444)
if cz!=0{E=s
D=B
goto C
}
cA=int32(*_u8(a,uint32(C)+440))
if cA&5!=0{E=s
D=B
goto C
}
af=Fn25426(m,l0+120,C+120)
a=m.M
a0=base.B2i32(s<af)&base.B2i32(a9<=af)
if a0!=0{goto aQ
}
bc=s
aR:if a0!=0{goto aS
}
a1=B
aT:E=bc
D=a1
C:a2= *_i32(a,uint32(X)+12)
if a2!=0{X=a2
s=E
B=D
goto aP
}
bd=E
Y=D
goto aO
aQ:bc=af
goto aR
aS:a1=C
goto aT
ay:Fn24419(m,c,k)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
Fn24410(m,j,k,1)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
h=Z
goto m
az:cJ=int32(*_u8(a,uint32(l1)+1075))
if cJ&64==0{goto b
}
a4= *_i32(a,uint32(l1)+2064)
if a4!=0{goto aU
}
D:c2= *_i64(a,uint32(l0))
a5= *_i32(a,uint32(l0)+12)
cL=int32(*_u16(a,uint32(a5)+20))
*_i32(a,uint32(b)+28)=cL
*_i32(a,uint32(b)+24)=a5+23
*_i64(a,uint32(b)+16)=c2
Fn24489(m,l1,8523462,b+16)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
goto b
aU:cK= *_i32(a,uint32(a4)+4)
if cK<=0{goto b
}
goto D
goto D
}
func Fn25273(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,a6,b,a7,a8,a9,R,S,z,ba,bb,T,U,bc,V,bd int32
var be,bf,g,bg,bh,W,k,bi,bj,bk,A,X,bl,bm,bn,bo int32
var bp,bq,Y,Z,br,bs,aa,ab,bt,B,ac,C,ad,bu,u,ae int32
var af,bv,bw,bx,by,bz,d,bA,bB,bC,ag,ah,bD,bE,ai,aj int32
var ak,n,bF,al,bG,bH,bI,bJ,bK,am,bL,an,bM,bN,ao,bO int32
var bP,bQ,bR,bS,ap,aq,v,bT,bU,h,o,bV,ar,D,p,as int32
var bW,w,bX,E,f,bY,bZ,b0,b1,at,au,q,F,x,b2,b3 int32
var b4,r,av,b5,b6,G,aw,b7,b8,H,ax,b9,ay,az,aA,s int32
var ca,cb,cc,t,cd,ce,aB,cf,cg,ch,aC,I,J,aD,ci,aE int32
var aF,cj,ck,K,cl,cm,cn,aG,co,cp,cq,aH,cr,cs,ct,aI int32
var aJ,cu,cv,cw,cx,cy,aK,cz,cA,cB,aL,cC,cD,cE,aM,L int32
var cF,aN,cG,cH,aO,cI,cJ,cK,cL,N,cM,aP,cN,cO,l,cP int32
var aQ,aR,cQ,i,cR,cS,cT,cU,aS,aT,aU,aV,aW,cV,cW,y int32
var cX,cY,cZ,c0,c1,e,aX,c2,c3,aY,aZ,a0,c4,a1,c5,c6 int32
var a2,a3,c7,c8,c9,da,O,db,a4,a5,dc,dd,c,de,df int32
var dg,dh,P,Q,di,dj,dk int64
_,_,_,_=bg,bZ,cb,de
j=0
a6=m.G0
b=a6-112
m.G0=b
a7= *_i32(a,uint32(l0)+12)
a8= *_i32(a,uint32(l0))
a9= *_i32(a,uint32(a8)+4)
R=10
if a9&R==R{goto x
}
S=272
y:z=a7+S
ba= *_i32(a,uint32(l0))
bb= *_i32(a,uint32(ba)+4)
T=10
if bb&T==T{goto z
}
U=520
A:bc= *_i32(a,uint32(l1)+720)
if bc==0{g=j
goto d
}
V=int32(*_u8(a,uint32(z)+78))
if V&1==0{g=j
goto d
}
bd= *_i32(a,uint32(z))
if bd!=0{g=j
goto d
}
be= *_i32(a,uint32(z)+56)
if be!=0{g=j
goto d
}
bf= *_i32(a,uint32(l1+U)+32)
if bf!=0{g=j
goto d
}
g=base.B2i32(V&8==0)
d:bg=Fn17932(m)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
W= *_i32(a,uint32(l1)+20)
if W==0{goto c
}
k=Fn24535(m,W+316,8914338,19)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if k==0{goto c
}
bj= *_i32(a,uint32(k)+4)
if bj==0{goto c
}
bk= *_i32(a,uint32(l1)+720)
if 0<=bk{goto B
}
C:bo= *_i32(a,uint32(l0)+12)
bp= *_i32(a,uint32(l0))
bq= *_i32(a,uint32(bp)+4)
Y=10
if bq&Y==Y{goto D
}
Z=272
E:br= *_i32(a,uint32(l0))
bs= *_i32(a,uint32(br)+4)
aa=10
if bs&aa==aa{goto F
}
ab=520
G:bt=int32(*_u16(a,uint32(l1+ab)+92))
B=1
ac=int32(*_u8(a,uint32(k)+24))
if int32(uint32(bt)>>4)&B!=int32(uint32(ac)>>(uint(B)%32))&B{goto c
}
C= *_i32(a,uint32(bo+Z)+4)
ad= *_i32(a,uint32(k))
if ad==0{goto H
}
if C==0{goto c
}
bu=Fn37990(m,ad,C)
a=m.M
if bu!=0{goto c
}
I:u= *_i32(a,uint32(k)+4)
if base.B2i32(u==0)|(g^1)!=0{goto c
}
ae= *_i32(a,uint32(u)+76)
*_i32(a,uint32(u)+76)=ae+1
if base.B2i32(0<ae)==0{goto c
}
af= *_i32(a,uint32(l2))
bv= *_i32(a,uint32(af)+20)
Fn19852(m,bv)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
*_i32(a,uint32(af)+20)=u
bx=int32(*_u8(a,uint32(l2)+20))
by=bx&253|ac<<1&2
*_u8(a,uint32(l2)+20)=uint8(by)
c=0
b:de=Fn17933(m)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
m.G0=b+112
return c
x:S=352
goto y
z:U=616
goto A
a:return 0
c:bz= *_i32(a,uint32(l2))
d= *_i32(a,uint32(bz)+20)
bA= *_i32(a,uint32(l0)+12)
bB= *_i32(a,uint32(l0))
bC= *_i32(a,uint32(bB)+4)
ag=10
if bC&ag==ag{goto J
}
ah=272
K:bD= *_i32(a,uint32(l0))
bE= *_i32(a,uint32(bD)+4)
ai=10
if bE&ai==ai{goto L
}
aj=520
M:ak=l1+aj
n= *_i32(a,uint32(ak)+32)
bF=int32(*_u8(a,uint32(l1)+1075))
if bF&64==0{goto e
}
al= *_i32(a,uint32(l1)+2064)
if al!=0{goto N
}
if l0==0{goto e
}
O:bH= *_i32(a,uint32(l0))
bI= *_i32(a,uint32(bH)+8)
if bI<=0{goto e
}
Fn24491(m,l1,l0,8912554,0)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
e:if d==0{goto P
}
bK= *_i32(a,uint32(l1)+1072)
am=bK&1073741824
bL=int32(*_u8(a,uint32(bA+ah)+78))
if bL&1==0{goto Q
}
if am==0{goto n
}
ao= *_i32(a,uint32(l1)+2064)
if ao!=0{goto R
}
S:Fn24489(m,l1,9361006,0)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
n:bQ= *_i32(a,uint32(l0)+12)
bR= *_i32(a,uint32(l0))
bS= *_i32(a,uint32(bR)+4)
ap=10
if bS&ap==ap{goto T
}
aq=272
U:v=bQ+aq
bT= *_i32(a,uint32(v)+56)
if bT==0{goto V
}
h=j
W:o= *_i32(a,uint32(v))
bV=int32(*_u8(a,uint32(l2)+20))
ar=bV|2
*_u8(a,uint32(l2)+20)=uint8(ar)
D= *_i32(a,uint32(v)+56)
if D!=0{goto X
}
I=ar
Y:if h|o==0{L=I
goto o
}
if h!=0{goto Z
}
aJ=I
aa:if o==0{L=aJ
goto o
}
cu=Fn19835(m,d,o)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
if cu!=0{goto h
}
cw=int32(*_u8(a,uint32(l2)+20))
if cw&2!=0{goto ab
}
cy=int32(*_u8(a,uint32(l1)+1075))
if cy&64==0{goto h
}
aK= *_i32(a,uint32(l1)+2064)
if aK!=0{goto ac
}
ad:Fn24489(m,l1,8421254,0)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
h:cB=int32(*_u8(a,uint32(l1)+1075))
if cB&64==0{goto p
}
aL= *_i32(a,uint32(l1)+2064)
if aL!=0{goto ae
}
af: *_i32(a,uint32(b)+32)=o
Fn24489(m,l1,8625819,b+32)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
p:cE=int32(*_u8(a,uint32(l2)+20))
aM=cE& -3
*_u8(a,uint32(l2)+20)=uint8(aM)
L=aM
o:if L&2==0{goto i
}
cF=int32(*_u8(a,uint32(l1)+1075))
if cF&64==0{goto i
}
aN= *_i32(a,uint32(l1)+2064)
if aN!=0{goto ag
}
ah:Fn24489(m,l1,9049565,0)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
i:if n==0{goto ai
}
aO=Fn19854(m,d,27911152)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
if aO!=0{goto aj
}
ak: *_i32(a,uint32(b))=n
Fn24486(m,l1,8627532,b)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
c=82
goto b
B:A=l1+1096
Fn25425(m,A)
a=m.M
X=k+8
dg= *_i64(a,uint32(A))
dh= *_i64(a,uint32(X))
P=dg-dh
if 9223372036854774<P{goto al
}
if P< -9223372036854774{goto am
}
bl= *_i32(a,uint32(A)+8)
bm= *_i32(a,uint32(X)+8)
bn=base.I32_div_s(bl-bm,int32(1000))
Q=base.I64_extend_i32_s(bn)+P*1000
q:di=int64(*_i32(a,uint32(l1)+720))
if di*1000<=Q{goto c
}
goto C
al:Q=9223372036854775807
goto q
am:Q=int64(-9223372036854775807-1)
goto q
D:Z=352
goto E
F:ab=616
goto G
H:if C==0{goto I
}
goto c
J:ah=352
goto K
L:aj=616
goto M
N:if l0==0{goto e
}
bG= *_i32(a,uint32(al)+4)
if 0<bG{goto O
}
goto e
P:c=27
goto b
f:i=0
if g==i{c=i
goto b
}
cR=int32(*_u8(a,uint32(l2)+20))
cS= *_i32(a,uint32(l0)+12)
cT= *_i32(a,uint32(l0))
cU= *_i32(a,uint32(cT)+4)
aS=10
if cU&aS==aS{goto an
}
aT=272
ao:aU= *_i32(a,uint32(l1)+20)
if aU==0{c=i
goto b
}
aV=aU+316
aW=Fn24535(m,aV,8914338,19)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
if aW!=0{e=aW
goto r
}
cW= *(*int32)(unsafe.Add(a,_consts[75]))
y=m.T0[cW].(func(*base.Module,int32,int32)int32)(m,1,32)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
if y==0{c=i
goto b
}
cY=Fn24532(m,aV,8914338,19,y,16483)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
if cY!=0{e=y
goto r
}
c0= *(*int32)(unsafe.Add(a,_consts[74]))
m.T0[c0].(func(*base.Module,int32))(m,y)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
c=i
goto b
Q:if am==0{goto f
}
an= *_i32(a,uint32(l1)+2064)
if an!=0{goto ap
}
aq:Fn24489(m,l1,9065800,0)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
goto f
ap:bM= *_i32(a,uint32(an)+4)
if bM<=0{goto f
}
goto aq
R:bO= *_i32(a,uint32(ao)+4)
if bO<=0{goto n
}
goto S
T:aq=352
goto U
V:bU= *_i32(a,uint32(v)+4)
h=bU
goto W
X:p=77
as= *_i32(a,uint32(D)+4)
if as<0{t=p
goto j
}
bW= *_i32(a,uint32(D))
w=Fn17258(m,bW,as)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
if w==0{goto ar
}
E=0
f=Fn19112(m,w,E,E,E)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
if f==0{goto as
}
if f==0{goto at
}
b1= *_i32(a,uint32(f))
at=b1
au:if at<=0{s=p
goto k
}
au=0
q=au
F=au
av:x=0
if f==x{r=x
goto l
}
if q<0{r=x
goto l
}
b2= *_i32(a,uint32(f))
if b2<=q{r=x
goto l
}
b3= *_i32(a,uint32(f)+4)
b4= *_i32(a,uint32(b3+q<<2))
r=b4
l:av= *_i32(a,uint32(r))
if av!=0{goto aw
}
G=F
ax:aw= *_i32(a,uint32(r)+4)
if aw!=0{goto ay
}
H=G
az:ax=q+1
if f==0{goto aA
}
b9= *_i32(a,uint32(f))
ay=b9
aB:if ax<ay{q=ax
F=H
goto av
}
az=0
if H<=az{goto aC
}
aA=az
aD:s=aA
k:Fn19451(m,f,11963)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
cb=Fn17198(m,w)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
if s==0{goto aE
}
t=s
j: *_i32(a,uint32(b)+96)=t
Fn24486(m,l1,9106000,b+96)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
c=t
goto b
aE:ce=int32(*_u8(a,uint32(l1)+1075))
if ce&64==0{goto s
}
aB= *_i32(a,uint32(l1)+2064)
if aB!=0{goto aF
}
aG:Fn24489(m,l1,8729890,0)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
s:ch=int32(*_u8(a,uint32(l2)+20))
aC=ch& -3
*_u8(a,uint32(l2)+20)=uint8(aC)
I=aC
goto Y
ar:t=27
goto j
as:bZ=Fn17198(m,w)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
t=p
goto j
at:at= -1
goto au
aw:b5=Fn19857(m,d,av)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
if b5==0{s=p
goto k
}
G=F+1
goto ax
ay:b7=Fn19859(m,d,aw)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
if b7==0{s=p
goto k
}
H=G+1
goto az
aA:ay= -1
goto aB
aC:aA=77
goto aD
aF:cf= *_i32(a,uint32(aB)+4)
if cf<=0{goto s
}
goto aG
Z:J=0
if h==J{K=J
goto t
}
aD=Fn19854(m,d,27911152)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
if aD==0{K=J
goto t
}
aE=1
aF=0
cj=Fn19845(m,aD,aE,h,aE,aF,aF)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
K=base.B2i32(0<cj)
t:if K!=0{goto m
}
cl=int32(*_u8(a,uint32(l2)+20))
if cl&2!=0{goto aH
}
cn=int32(*_u8(a,uint32(l1)+1075))
if cn&64==0{goto m
}
aG= *_i32(a,uint32(l1)+2064)
if aG!=0{goto aI
}
aJ:Fn24489(m,l1,8421304,0)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
m:cq=int32(*_u8(a,uint32(l1)+1075))
if cq&64==0{goto u
}
aH= *_i32(a,uint32(l1)+2064)
if aH!=0{goto aK
}
aL: *_i32(a,uint32(b)+64)=h
Fn24489(m,l1,8627403,b- -64)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
u:ct=int32(*_u8(a,uint32(l2)+20))
aI=ct& -3
*_u8(a,uint32(l2)+20)=uint8(aI)
aJ=aI
goto aa
aH: *_i32(a,uint32(b)+80)=h
Fn24486(m,l1,8627443,b+80)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
c=77
goto b
aI:co= *_i32(a,uint32(aG)+4)
if co<=0{goto m
}
goto aJ
aK:cr= *_i32(a,uint32(aH)+4)
if cr<=0{goto u
}
goto aL
ab: *_i32(a,uint32(b)+48)=o
Fn24486(m,l1,8625832,b+48)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
c=77
goto b
ac:cz= *_i32(a,uint32(aK)+4)
if cz<=0{goto h
}
goto ad
ae:cC= *_i32(a,uint32(aL)+4)
if cC<=0{goto p
}
goto af
ag:cG= *_i32(a,uint32(aN)+4)
if cG<=0{goto i
}
goto ah
g:cP=int32(*_u16(a,uint32(ak)+92))
if int32(uint32(cP&16)>>4)!=0{goto aM
}
aQ=l|524288
aN:if n!=0{goto aO
}
aR=aQ
aP:cQ= *_i32(a,uint32(d)+16)
Fn19941(m,cQ,aR)
a=m.M
goto f
ai:l=32768
goto g
aQ:N=32780
cM=int32(*_u8(a,uint32(l1)+1075))
if cM&64==0{l=N
goto g
}
aP= *_i32(a,uint32(l1)+2064)
if aP!=0{goto aR
}
aS: *_i32(a,uint32(b)+16)=n
Fn24489(m,l1,8627390,b+16)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
l=N
goto g
aj:cJ=Fn19510(m,aO,n,1)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
if cJ!=0{goto aQ
}
goto ak
aR:cN= *_i32(a,uint32(aP)+4)
if cN<=0{l=N
goto g
}
goto aS
aM:aQ=l
goto aN
aO:aR=l
goto aP
an:aT=352
goto ao
r:aX= *_i32(a,uint32(d)+76)
*_i32(a,uint32(d)+76)=aX+1
if base.B2i32(0<aX)==0{c=i
goto b
}
c2= *_i32(a,uint32(l0))
c3= *_i32(a,uint32(c2)+4)
aY=10
if c3&aY==aY{goto aT
}
aZ=520
aU:a0= *_i32(a,uint32(cS+aT)+4)
if a0==0{goto aV
}
c4= *(*int32)(unsafe.Add(a,_consts[76]))
a1=m.T0[c4].(func(*base.Module,int32)int32)(m,a0)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
if a1!=0{a2=a1
goto v
}
Fn19852(m,d)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
c=i
goto b
aT:aZ=616
goto aU
v:a3= *_i32(a,uint32(e)+4)
if a3!=0{goto aW
}
w:O=l1+1096
Fn25425(m,O)
a=m.M
dj= *_i64(a,uint32(O)+8)
*_i64(a,uint32(e)+16)=dj
dk= *_i64(a,uint32(O))
*_i64(a,uint32(e)+8)=dk
*_i32(a,uint32(e)+4)=d
*_i32(a,uint32(e))=a2
db=int32(*_u8(a,uint32(e)+24))
a4=1
a5=db&-2|int32(uint32(cR)>>(uint(a4)%32))&a4
*_u8(a,uint32(e)+24)=uint8(a5)
dc=int32(*_u8(a,uint32(l1+aZ)+92))
dd=int32(uint32(dc)>>3)&2|a5&253
*_u8(a,uint32(e)+24)=uint8(dd)
c=0
goto b
aV:a2=0
goto v
aW:Fn19852(m,a3)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
c8= *_i32(a,uint32(e))
c9= *(*int32)(unsafe.Add(a,_consts[74]))
m.T0[c9].(func(*base.Module,int32))(m,c8)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
goto w
goto w
}
func Fn27587(m*base.Module,l0 int32,l1 int32){a:=m.M
var ib,ic,b3,b4,b5,b6,t,b7,kZ,k0,u,k1,id,ie,b8,b9 int32
var ca,cb,v,cc,k2,k3,w,k4,ig,cd,ce,cf,cg,ch,x,ci int32
var k5,k6,y,k7,ih,ii,cj,ck,cl,cm,z,cn,k8,k9,A,la int32
var ij,ik,co,cp,cq,cr,B,cs,lb,lc,C,ld,il,im,ct,cu int32
var cv,cw,D,cx,le,lf,E,lg,in,io,cy,cz,cA,cB,F,cC int32
var lh,li,G,lj,ip,iq,cD,cE,cF,cG,H,cH,lk,ll,I,lm int32
var ir,is,cI,cJ,cK,cL,J,cM,ln,lo,K,lp,it,iu,cN,cO int32
var cP,cQ,L,cR,lq,lr,N,ls,iv,iw,cS,cT,cU,cV,O,cW int32
var lt,lu,P,lv,ix,iy,cX,cY,cZ,c0,Q,c1,lw,lx,R,ly int32
var iz,iA,c2,c3,c4,c5,S,c6,lz,lA,T,lB,iB,c7,c8,c9 int32
var da,db,U,dc,lC,lD,V,lE,iC,iD,dd,de,df,dg,W,dh int32
var lF,lG,X,lH,iE,di,dj,dk,dl,dm,Y,dn,lI,lJ,Z,lK int32
var iF,iG,iH,do,dp,dq,dr,aa,ds,lL,lM,ab,lN,iI,iJ,dt int32
var du,dv,dw,ac,dx,lO,lP,ad,lQ,iK,iL,dy,dz,dA,dB,ae int32
var dC,lR,lS,af,lT,iM,iN,dD,dE,dF,dG,ag,dH,lU,lV,ah int32
var lW,iO,iP,dI,dJ,dK,dL,ai,dM,lX,lY,aj,lZ,iQ,iR,dN int32
var dO,dP,dQ,ak,dR,l2,l3,al,l4,iS,iT,dS,dT,dU,dV,am int32
var dW,l5,l6,an,l7,iU,iV,dX,dY,dZ,d0,ao,d1,l8,l9,ap int32
var ma,iW,iX,d2,d3,d4,d5,aq,d6,mb,mc,ar,md,iY,iZ,d7 int32
var d8,d9,ea,as,eb,me,mf,at,mg,i0,i1,ec,ed,ee,ef,au int32
var eg,mh,mi,av,mj,j,eh,i2,i3,ei,ej,ek,el,aw,em,mk int32
var ml,ax,mm,i4,i5,en,eo,ep,eq,ay,er,mn,mo,az,mp,i6 int32
var i7,es,et,eu,ev,aA,ew,mq,mr,aB,ms,i8,i9,ex,ey,ez int32
var eA,aC,eB,mt,mu,aD,mv,ja,jb,eC,eD,eE,eF,aE,eG,mw int32
var mx,aF,my,jc,jd,eH,eI,eJ,eK,aG,eL,mz,mA,aH,mB,je int32
var jf,eM,eN,eO,eP,aI,eQ,mC,mD,aJ,mE,jg,eR,eS,eT,eU int32
var eV,aK,eW,mF,mG,aL,mH,jh,ji,eX,eY,eZ,e0,aM,e1,mI int32
var mJ,aN,mK,jj,e2,e3,e4,e5,e6,aO,e7,mL,mM,aP,mN,jk int32
var e8,e9,fa,fb,fc,aQ,fd,mO,mP,aR,mQ,jl,jm,jn,fe,ff int32
var fg,fh,aS,fi,mR,mS,aT,mT,jo,jp,jq,fj,fk,fl,fm,aU int32
var fn,mU,mV,aV,mW,jr,js,fo,fp,fq,fr,aW,fs,mX,mY,aX int32
var mZ,jt,ju,jv,k,b,ft,c,f,jw,g,jx,jy,jz,jA,l int32
var jB,jC,jD,jE,jF,jG,jH,n,d,fu,e,h,jI,i,jJ,jK int32
var jL,jM,o,jN,jO,jP,jQ,jR,jS,fv,fw,fx,fy,aY,fz,m0 int32
var m1,aZ,m2,jT,jU,jV,fA,fB,fC,fD,a0,fE,m3,m4,a1,m5 int32
var jW,jX,fF,fG,fH,fI,a2,fJ,m6,m7,a3,m8,jY,jZ,fK,fL int32
var fM,fN,a4,fO,m9,na,a5,nb,j0,j1,fP,fQ,fR,fS,a6,fT int32
var nc,nd,a7,ne,j2,j3,fU,fV,fW,fX,a8,fY,nf,ng,a9,nh int32
var j4,j5,fZ,f0,f1,f2,ba,f3,ni,nj,bb,nk,j6,j7,f4,f5 int32
var f6,f7,bc,f8,nl,nm,bd,nn,j8,j9,f9,ga,gb,gc,be,gd int32
var no,np,bf,nq,ka,kb,ge,gf,gg,gh,bg,gi,nr,ns,bh,nt int32
var kc,kd,gj,gk,gl,gm,bi,gn,nu,nv,bj,nw,ke,p,q,r int32
var kf,kg,gp,gq,gr,gs,bk,gt,nx,ny,bl,nz,kh,ki,gu,gv int32
var gw,gx,bm,gy,nA,nB,bn,nC,kj,kk,kl,gz,gA,gB,gC,bo int32
var gD,nD,nE,bp,nF,km,kn,ko,gE,gF,gG,gH,bq,gI,nG,nH int32
var br,nI,kp,kq,gJ,gK,gL,gM,bs,gN,nJ,nK,bt,nL,kr,ks int32
var gO,gP,gQ,gR,bu,gS,nM,nN,bv,nO,kt,ku,gT,gU,gV,gW int32
var bw,gX,nP,nQ,bx,nR,kv,kw,gY,gZ,g0,g1,by,g2,nS,nT int32
var bz,nU,kx,ky,g3,g4,g5,g6,bA,g7,nV,nW,bB,nX,kz,s int32
var kA,g8,g9,ha,hb,bC,hc,nY,nZ,bD,n0,kB,hd,he,hf,hg int32
var bE,hh,n1,n2,bF,n3,kC,hi,hj,hk,hl,bG,hm,n4,n5,bH int32
var n6,kD,hn,ho,hp,hq,bI,hr,n7,n8,bJ,n9,kE,kF,kG,kH int32
var bK,kI,hs,ht,hu,hv,bL,hw,oa,ob,bM,oc,kJ,kK,hx,hy int32
var hz,hA,bN,hB,od,oe,bO,of,kL,kM,hC,hD,hE,hF,bP,hG int32
var og,oh,bQ,oi,kN,kO,hH,hI,hJ,hK,bR,hL,oj,ok,bS,ol int32
var kP,kQ,hM,hN,hO,hP,bT,hQ,om,on,bU,oo,kR,kS,hR,hS int32
var hT,hU,bV,hV,op,oq,bW,or,kT,kU,hW,hX,hY,hZ,bX,h0 int32
var os,ot,bY,ou,kV,kW,h1,h2,h3,h4,bZ,h5,ov,ow,b0,ox int32
var kX,kY,h6,h7,h8,h9,b1,ia,oy,oz,b2,oA int32
ib=0
ic=6
b3=l0
b4=l1
b5=ib
for{if 65==b5{break
}
b6=3
t=b3
b7=b4
for{if b6!=0{kZ=int32(*_u16(a,uint32(b7)))
k0=int32(*_u16(a,uint32(t)))
u=2
k1=int32(uint32(kZ+(k0*3+u))>>(uint(u)%32))
*_u16(a,uint32(t))=uint16(k1)
b6=b6-1
t=t+u
b7=b7+u
continue
}
break
break
}
b3=b3+ic
b4=b4+ic
b5=b5+1
continue
break
}
id=390
ie=6
b8=l0+id
b9=l1+id
ca=0
for{if 90==ca{break
}
cb=3
v=b8
cc=b9
for{if cb!=0{k2=int32(*_u16(a,uint32(cc)))
k3=int32(*_u16(a,uint32(v)))
w=2
k4=int32(uint32(k2+(k3*3+w))>>(uint(w)%32))
*_u16(a,uint32(v))=uint16(k4)
cb=cb-1
v=v+w
cc=cc+w
continue
}
break
break
}
b8=b8+ie
b9=b9+ie
ca=ca+1
continue
break
}
ig=930
cd=6
ce=l0+ig
cf=l1+ig
cg=0
for{if cd==cg{break
}
ch=3
x=ce
ci=cf
for{if ch!=0{k5=int32(*_u16(a,uint32(ci)))
k6=int32(*_u16(a,uint32(x)))
y=2
k7=int32(uint32(k5+(k6*3+y))>>(uint(y)%32))
*_u16(a,uint32(x))=uint16(k7)
ch=ch-1
x=x+y
ci=ci+y
continue
}
break
break
}
ce=ce+cd
cf=cf+cd
cg=cg+1
continue
break
}
ih=966
ii=12
cj=l0+ih
ck=l1+ih
cl=0
for{if 4==cl{break
}
cm=6
z=cj
cn=ck
for{if cm!=0{k8=int32(*_u16(a,uint32(cn)))
k9=int32(*_u16(a,uint32(z)))
A=2
la=int32(uint32(k8+(k9*3+A))>>(uint(A)%32))
*_u16(a,uint32(z))=uint16(la)
cm=cm-1
z=z+A
cn=cn+A
continue
}
break
break
}
cj=cj+ii
ck=ck+ii
cl=cl+1
continue
break
}
ij=1014
ik=14
co=l0+ij
cp=l1+ij
cq=0
for{if 4==cq{break
}
cr=7
B=co
cs=cp
for{if cr!=0{lb=int32(*_u16(a,uint32(cs)))
lc=int32(*_u16(a,uint32(B)))
C=2
ld=int32(uint32(lb+(lc*3+C))>>(uint(C)%32))
*_u16(a,uint32(B))=uint16(ld)
cr=cr-1
B=B+C
cs=cs+C
continue
}
break
break
}
co=co+ik
cp=cp+ik
cq=cq+1
continue
break
}
il=1070
im=16
ct=l0+il
cu=l1+il
cv=0
for{if 4==cv{break
}
cw=8
D=ct
cx=cu
for{if cw!=0{le=int32(*_u16(a,uint32(cx)))
lf=int32(*_u16(a,uint32(D)))
E=2
lg=int32(uint32(le+(lf*3+E))>>(uint(E)%32))
*_u16(a,uint32(D))=uint16(lg)
cw=cw-1
D=D+E
cx=cx+E
continue
}
break
break
}
ct=ct+im
cu=cu+im
cv=cv+1
continue
break
}
in=1134
io=18
cy=l0+in
cz=l1+in
cA=0
for{if 4==cA{break
}
cB=9
F=cy
cC=cz
for{if cB!=0{lh=int32(*_u16(a,uint32(cC)))
li=int32(*_u16(a,uint32(F)))
G=2
lj=int32(uint32(lh+(li*3+G))>>(uint(G)%32))
*_u16(a,uint32(F))=uint16(lj)
cB=cB-1
F=F+G
cC=cC+G
continue
}
break
break
}
cy=cy+io
cz=cz+io
cA=cA+1
continue
break
}
ip=1206
iq=20
cD=l0+ip
cE=l1+ip
cF=0
for{if 4==cF{break
}
cG=10
H=cD
cH=cE
for{if cG!=0{lk=int32(*_u16(a,uint32(cH)))
ll=int32(*_u16(a,uint32(H)))
I=2
lm=int32(uint32(lk+(ll*3+I))>>(uint(I)%32))
*_u16(a,uint32(H))=uint16(lm)
cG=cG-1
H=H+I
cH=cH+I
continue
}
break
break
}
cD=cD+iq
cE=cE+iq
cF=cF+1
continue
break
}
ir=1286
is=22
cI=l0+ir
cJ=l1+ir
cK=0
for{if 4==cK{break
}
cL=11
J=cI
cM=cJ
for{if cL!=0{ln=int32(*_u16(a,uint32(cM)))
lo=int32(*_u16(a,uint32(J)))
K=2
lp=int32(uint32(ln+(lo*3+K))>>(uint(K)%32))
*_u16(a,uint32(J))=uint16(lp)
cL=cL-1
J=J+K
cM=cM+K
continue
}
break
break
}
cI=cI+is
cJ=cJ+is
cK=cK+1
continue
break
}
it=1374
iu=24
cN=l0+it
cO=l1+it
cP=0
for{if 4==cP{break
}
cQ=12
L=cN
cR=cO
for{if cQ!=0{lq=int32(*_u16(a,uint32(cR)))
lr=int32(*_u16(a,uint32(L)))
N=2
ls=int32(uint32(lq+(lr*3+N))>>(uint(N)%32))
*_u16(a,uint32(L))=uint16(ls)
cQ=cQ-1
L=L+N
cR=cR+N
continue
}
break
break
}
cN=cN+iu
cO=cO+iu
cP=cP+1
continue
break
}
iv=1470
iw=8
cS=l0+iv
cT=l1+iv
cU=0
for{if 40==cU{break
}
cV=4
O=cS
cW=cT
for{if cV!=0{lt=int32(*_u16(a,uint32(cW)))
lu=int32(*_u16(a,uint32(O)))
P=2
lv=int32(uint32(lt+(lu*3+P))>>(uint(P)%32))
*_u16(a,uint32(O))=uint16(lv)
cV=cV-1
O=O+P
cW=cW+P
continue
}
break
break
}
cS=cS+iw
cT=cT+iw
cU=cU+1
continue
break
}
ix=1790
iy=10
cX=l0+ix
cY=l1+ix
cZ=0
for{if 420==cZ{break
}
c0=5
Q=cX
c1=cY
for{if c0!=0{lw=int32(*_u16(a,uint32(c1)))
lx=int32(*_u16(a,uint32(Q)))
R=2
ly=int32(uint32(lw+(lx*3+R))>>(uint(R)%32))
*_u16(a,uint32(Q))=uint16(ly)
c0=c0-1
Q=Q+R
c1=c1+R
continue
}
break
break
}
cX=cX+iy
cY=cY+iy
cZ=cZ+1
continue
break
}
iz=5990
iA=10
c2=l0+iz
c3=l1+iz
c4=0
for{if 210==c4{break
}
c5=5
S=c2
c6=c3
for{if c5!=0{lz=int32(*_u16(a,uint32(c6)))
lA=int32(*_u16(a,uint32(S)))
T=2
lB=int32(uint32(lz+(lA*3+T))>>(uint(T)%32))
*_u16(a,uint32(S))=uint16(lB)
c5=c5-1
S=S+T
c6=c6+T
continue
}
break
break
}
c2=c2+iA
c3=c3+iA
c4=c4+1
continue
break
}
iB=8090
c7=6
c8=l0+iB
c9=l1+iB
da=0
for{if c7==da{break
}
db=3
U=c8
dc=c9
for{if db!=0{lC=int32(*_u16(a,uint32(dc)))
lD=int32(*_u16(a,uint32(U)))
V=2
lE=int32(uint32(lC+(lD*3+V))>>(uint(V)%32))
*_u16(a,uint32(U))=uint16(lE)
db=db-1
U=U+V
dc=dc+V
continue
}
break
break
}
c8=c8+c7
c9=c9+c7
da=da+1
continue
break
}
iC=8126
iD=6
dd=l0+iC
de=l1+iC
df=0
for{if 2==df{break
}
dg=3
W=dd
dh=de
for{if dg!=0{lF=int32(*_u16(a,uint32(dh)))
lG=int32(*_u16(a,uint32(W)))
X=2
lH=int32(uint32(lF+(lG*3+X))>>(uint(X)%32))
*_u16(a,uint32(W))=uint16(lH)
dg=dg-1
W=W+X
dh=dh+X
continue
}
break
break
}
dd=dd+iD
de=de+iD
df=df+1
continue
break
}
iE=8138
di=6
dj=l0+iE
dk=l1+iE
dl=0
for{if di==dl{break
}
dm=3
Y=dj
dn=dk
for{if dm!=0{lI=int32(*_u16(a,uint32(dn)))
lJ=int32(*_u16(a,uint32(Y)))
Z=2
lK=int32(uint32(lI+(lJ*3+Z))>>(uint(Z)%32))
*_u16(a,uint32(Y))=uint16(lK)
dm=dm-1
Y=Y+Z
dn=dn+Z
continue
}
break
break
}
dj=dj+di
dk=dk+di
dl=dl+1
continue
break
}
iF=8174
iG=3
iH=6
do=l0+iF
dp=l1+iF
dq=0
for{if iG==dq{break
}
dr=iG
aa=do
ds=dp
for{if dr!=0{lL=int32(*_u16(a,uint32(ds)))
lM=int32(*_u16(a,uint32(aa)))
ab=2
lN=int32(uint32(lL+(lM*3+ab))>>(uint(ab)%32))
*_u16(a,uint32(aa))=uint16(lN)
dr=dr-1
aa=aa+ab
ds=ds+ab
continue
}
break
break
}
do=do+iH
dp=dp+iH
dq=dq+1
continue
break
}
iI= -8192
iJ=18
dt=l0-iI
du=l1-iI
dv=0
for{if 8==dv{break
}
dw=9
ac=dt
dx=du
for{if dw!=0{lO=int32(*_u16(a,uint32(dx)))
lP=int32(*_u16(a,uint32(ac)))
ad=2
lQ=int32(uint32(lO+(lP*3+ad))>>(uint(ad)%32))
*_u16(a,uint32(ac))=uint16(lQ)
dw=dw-1
ac=ac+ad
dx=dx+ad
continue
}
break
break
}
dt=dt+iJ
du=du+iJ
dv=dv+1
continue
break
}
iK=8336
iL=6
dy=l0+iK
dz=l1+iK
dA=0
for{if 22==dA{break
}
dB=3
ae=dy
dC=dz
for{if dB!=0{lR=int32(*_u16(a,uint32(dC)))
lS=int32(*_u16(a,uint32(ae)))
af=2
lT=int32(uint32(lR+(lS*3+af))>>(uint(af)%32))
*_u16(a,uint32(ae))=uint16(lT)
dB=dB-1
ae=ae+af
dC=dC+af
continue
}
break
break
}
dy=dy+iL
dz=dz+iL
dA=dA+1
continue
break
}
iM=8468
iN=34
dD=l0+iM
dE=l1+iM
dF=0
for{if 22==dF{break
}
dG=17
ag=dD
dH=dE
for{if dG!=0{lU=int32(*_u16(a,uint32(dH)))
lV=int32(*_u16(a,uint32(ag)))
ah=2
lW=int32(uint32(lU+(lV*3+ah))>>(uint(ah)%32))
*_u16(a,uint32(ag))=uint16(lW)
dG=dG-1
ag=ag+ah
dH=dH+ah
continue
}
break
break
}
dD=dD+iN
dE=dE+iN
dF=dF+1
continue
break
}
iO=9216
iP=6
dI=l0+iO
dJ=l1+iO
dK=0
for{if 4==dK{break
}
dL=3
ai=dI
dM=dJ
for{if dL!=0{lX=int32(*_u16(a,uint32(dM)))
lY=int32(*_u16(a,uint32(ai)))
aj=2
lZ=int32(uint32(lX+(lY*3+aj))>>(uint(aj)%32))
*_u16(a,uint32(ai))=uint16(lZ)
dL=dL-1
ai=ai+aj
dM=dM+aj
continue
}
break
break
}
dI=dI+iP
dJ=dJ+iP
dK=dK+1
continue
break
}
iQ=9240
iR=6
dN=l0+iQ
dO=l1+iQ
dP=0
for{if 22==dP{break
}
dQ=3
ak=dN
dR=dO
for{if dQ!=0{l2=int32(*_u16(a,uint32(dR)))
l3=int32(*_u16(a,uint32(ak)))
al=2
l4=int32(uint32(l2+(l3*3+al))>>(uint(al)%32))
*_u16(a,uint32(ak))=uint16(l4)
dQ=dQ-1
ak=ak+al
dR=dR+al
continue
}
break
break
}
dN=dN+iR
dO=dO+iR
dP=dP+1
continue
break
}
iS=9372
iT=10
dS=l0+iS
dT=l1+iS
dU=0
for{if 4==dU{break
}
dV=5
am=dS
dW=dT
for{if dV!=0{l5=int32(*_u16(a,uint32(dW)))
l6=int32(*_u16(a,uint32(am)))
an=2
l7=int32(uint32(l5+(l6*3+an))>>(uint(an)%32))
*_u16(a,uint32(am))=uint16(l7)
dV=dV-1
am=am+an
dW=dW+an
continue
}
break
break
}
dS=dS+iT
dT=dT+iT
dU=dU+1
continue
break
}
iU=9412
iV=8
dX=l0+iU
dY=l1+iU
dZ=0
for{if 22==dZ{break
}
d0=4
ao=dX
d1=dY
for{if d0!=0{l8=int32(*_u16(a,uint32(d1)))
l9=int32(*_u16(a,uint32(ao)))
ap=2
ma=int32(uint32(l8+(l9*3+ap))>>(uint(ap)%32))
*_u16(a,uint32(ao))=uint16(ma)
d0=d0-1
ao=ao+ap
d1=d1+ap
continue
}
break
break
}
dX=dX+iV
dY=dY+iV
dZ=dZ+1
continue
break
}
iW=9588
iX=6
d2=l0+iW
d3=l1+iW
d4=0
for{if 22==d4{break
}
d5=3
aq=d2
d6=d3
for{if d5!=0{mb=int32(*_u16(a,uint32(d6)))
mc=int32(*_u16(a,uint32(aq)))
ar=2
md=int32(uint32(mb+(mc*3+ar))>>(uint(ar)%32))
*_u16(a,uint32(aq))=uint16(md)
d5=d5-1
aq=aq+ar
d6=d6+ar
continue
}
break
break
}
d2=d2+iX
d3=d3+iX
d4=d4+1
continue
break
}
iY=9720
iZ=16
d7=l0+iY
d8=l1+iY
d9=0
for{if 7==d9{break
}
ea=8
as=d7
eb=d8
for{if ea!=0{me=int32(*_u16(a,uint32(eb)))
mf=int32(*_u16(a,uint32(as)))
at=2
mg=int32(uint32(me+(mf*3+at))>>(uint(at)%32))
*_u16(a,uint32(as))=uint16(mg)
ea=ea-1
as=as+at
eb=eb+at
continue
}
break
break
}
d7=d7+iZ
d8=d8+iZ
d9=d9+1
continue
break
}
i0=9832
i1=16
ec=l0+i0
ed=l1+i0
ee=0
for{if 7==ee{break
}
ef=8
au=ec
eg=ed
for{if ef!=0{mh=int32(*_u16(a,uint32(eg)))
mi=int32(*_u16(a,uint32(au)))
av=2
mj=int32(uint32(mh+(mi*3+av))>>(uint(av)%32))
*_u16(a,uint32(au))=uint16(mj)
ef=ef-1
au=au+av
eg=eg+av
continue
}
break
break
}
ec=ec+i1
ed=ed+i1
ee=ee+1
continue
break
}
j= -630
eh=ib
for{if j==0{break
}
kF=l0+j
kG=10574
kH=l1+j
bK=eh+2
kI=18
hs=kF+kG
ht=kH+kG
hu=0
for{if 5==hu{break
}
hv=bK|bK>>31+1
bL=hs
hw=ht
for{if hv!=0{oa=int32(*_u16(a,uint32(hw)))
ob=int32(*_u16(a,uint32(bL)))
bM=2
oc=int32(uint32(oa+(ob*3+bM))>>(uint(bM)%32))
*_u16(a,uint32(bL))=uint16(oc)
hv=hv-1
bL=bL+bM
hw=hw+bM
continue
}
break
break
}
hs=hs+kI
ht=ht+kI
hu=hu+1
continue
break
}
kJ=11204
kK=18
hx=kF+kJ
hy=kH+kJ
hz=0
for{if 5==hz{break
}
hA=bK|bK>>31+1
bN=hx
hB=hy
for{if hA!=0{od=int32(*_u16(a,uint32(hB)))
oe=int32(*_u16(a,uint32(bN)))
bO=2
of=int32(uint32(od+(oe*3+bO))>>(uint(bO)%32))
*_u16(a,uint32(bN))=uint16(of)
hA=hA-1
bN=bN+bO
hB=hB+bO
continue
}
break
break
}
hx=hx+kK
hy=hy+kK
hz=hz+1
continue
break
}
j=j+90
eh=eh+1
continue
break
}
i2=11204
i3=6
ei=l0+i2
ej=l1+i2
ek=0
for{if 21==ek{break
}
el=3
aw=ei
em=ej
for{if el!=0{mk=int32(*_u16(a,uint32(em)))
ml=int32(*_u16(a,uint32(aw)))
ax=2
mm=int32(uint32(mk+(ml*3+ax))>>(uint(ax)%32))
*_u16(a,uint32(aw))=uint16(mm)
el=el-1
aw=aw+ax
em=em+ax
continue
}
break
break
}
ei=ei+i3
ej=ej+i3
ek=ek+1
continue
break
}
i4=11330
i5=6
en=l0+i4
eo=l1+i4
ep=0
for{if 2==ep{break
}
eq=3
ay=en
er=eo
for{if eq!=0{mn=int32(*_u16(a,uint32(er)))
mo=int32(*_u16(a,uint32(ay)))
az=2
mp=int32(uint32(mn+(mo*3+az))>>(uint(az)%32))
*_u16(a,uint32(ay))=uint16(mp)
eq=eq-1
ay=ay+az
er=er+az
continue
}
break
break
}
en=en+i5
eo=eo+i5
ep=ep+1
continue
break
}
i6=11342
i7=6
es=l0+i6
et=l1+i6
eu=0
for{if 5==eu{break
}
ev=3
aA=es
ew=et
for{if ev!=0{mq=int32(*_u16(a,uint32(ew)))
mr=int32(*_u16(a,uint32(aA)))
aB=2
ms=int32(uint32(mq+(mr*3+aB))>>(uint(aB)%32))
*_u16(a,uint32(aA))=uint16(ms)
ev=ev-1
aA=aA+aB
ew=ew+aB
continue
}
break
break
}
es=es+i7
et=et+i7
eu=eu+1
continue
break
}
i8=11372
i9=6
ex=l0+i8
ey=l1+i8
ez=0
for{if 18==ez{break
}
eA=3
aC=ex
eB=ey
for{if eA!=0{mt=int32(*_u16(a,uint32(eB)))
mu=int32(*_u16(a,uint32(aC)))
aD=2
mv=int32(uint32(mt+(mu*3+aD))>>(uint(aD)%32))
*_u16(a,uint32(aC))=uint16(mv)
eA=eA-1
aC=aC+aD
eB=eB+aD
continue
}
break
break
}
ex=ex+i9
ey=ey+i9
ez=ez+1
continue
break
}
ja=11480
jb=6
eC=l0+ja
eD=l1+ja
eE=0
for{if 5==eE{break
}
eF=3
aE=eC
eG=eD
for{if eF!=0{mw=int32(*_u16(a,uint32(eG)))
mx=int32(*_u16(a,uint32(aE)))
aF=2
my=int32(uint32(mw+(mx*3+aF))>>(uint(aF)%32))
*_u16(a,uint32(aE))=uint16(my)
eF=eF-1
aE=aE+aF
eG=eG+aF
continue
}
break
break
}
eC=eC+jb
eD=eD+jb
eE=eE+1
continue
break
}
jc=11510
jd=6
eH=l0+jc
eI=l1+jc
eJ=0
for{if 9==eJ{break
}
eK=3
aG=eH
eL=eI
for{if eK!=0{mz=int32(*_u16(a,uint32(eL)))
mA=int32(*_u16(a,uint32(aG)))
aH=2
mB=int32(uint32(mz+(mA*3+aH))>>(uint(aH)%32))
*_u16(a,uint32(aG))=uint16(mB)
eK=eK-1
aG=aG+aH
eL=eL+aH
continue
}
break
break
}
eH=eH+jd
eI=eI+jd
eJ=eJ+1
continue
break
}
je=11564
jf=6
eM=l0+je
eN=l1+je
eO=0
for{if 9==eO{break
}
eP=3
aI=eM
eQ=eN
for{if eP!=0{mC=int32(*_u16(a,uint32(eQ)))
mD=int32(*_u16(a,uint32(aI)))
aJ=2
mE=int32(uint32(mC+(mD*3+aJ))>>(uint(aJ)%32))
*_u16(a,uint32(aI))=uint16(mE)
eP=eP-1
aI=aI+aJ
eQ=eQ+aJ
continue
}
break
break
}
eM=eM+jf
eN=eN+jf
eO=eO+1
continue
break
}
jg=11618
eR=6
eS=l0+jg
eT=l1+jg
eU=0
for{if eR==eU{break
}
eV=3
aK=eS
eW=eT
for{if eV!=0{mF=int32(*_u16(a,uint32(eW)))
mG=int32(*_u16(a,uint32(aK)))
aL=2
mH=int32(uint32(mF+(mG*3+aL))>>(uint(aL)%32))
*_u16(a,uint32(aK))=uint16(mH)
eV=eV-1
aK=aK+aL
eW=eW+aL
continue
}
break
break
}
eS=eS+eR
eT=eT+eR
eU=eU+1
continue
break
}
jh=11654
ji=6
eX=l0+jh
eY=l1+jh
eZ=0
for{if 21==eZ{break
}
e0=3
aM=eX
e1=eY
for{if e0!=0{mI=int32(*_u16(a,uint32(e1)))
mJ=int32(*_u16(a,uint32(aM)))
aN=2
mK=int32(uint32(mI+(mJ*3+aN))>>(uint(aN)%32))
*_u16(a,uint32(aM))=uint16(mK)
e0=e0-1
aM=aM+aN
e1=e1+aN
continue
}
break
break
}
eX=eX+ji
eY=eY+ji
eZ=eZ+1
continue
break
}
jj=11780
e2=6
e3=l0+jj
e4=l1+jj
e5=0
for{if e2==e5{break
}
e6=3
aO=e3
e7=e4
for{if e6!=0{mL=int32(*_u16(a,uint32(e7)))
mM=int32(*_u16(a,uint32(aO)))
aP=2
mN=int32(uint32(mL+(mM*3+aP))>>(uint(aP)%32))
*_u16(a,uint32(aO))=uint16(mN)
e6=e6-1
aO=aO+aP
e7=e7+aP
continue
}
break
break
}
e3=e3+e2
e4=e4+e2
e5=e5+1
continue
break
}
jk=11816
e8=6
e9=l0+jk
fa=l1+jk
fb=0
for{if e8==fb{break
}
fc=3
aQ=e9
fd=fa
for{if fc!=0{mO=int32(*_u16(a,uint32(fd)))
mP=int32(*_u16(a,uint32(aQ)))
aR=2
mQ=int32(uint32(mO+(mP*3+aR))>>(uint(aR)%32))
*_u16(a,uint32(aQ))=uint16(mQ)
fc=fc-1
aQ=aQ+aR
fd=fd+aR
continue
}
break
break
}
e9=e9+e8
fa=fa+e8
fb=fb+1
continue
break
}
jl=11852
jm=3
jn=6
fe=l0+jl
ff=l1+jl
fg=0
for{if jm==fg{break
}
fh=jm
aS=fe
fi=ff
for{if fh!=0{mR=int32(*_u16(a,uint32(fi)))
mS=int32(*_u16(a,uint32(aS)))
aT=2
mT=int32(uint32(mR+(mS*3+aT))>>(uint(aT)%32))
*_u16(a,uint32(aS))=uint16(mT)
fh=fh-1
aS=aS+aT
fi=fi+aT
continue
}
break
break
}
fe=fe+jn
ff=ff+jn
fg=fg+1
continue
break
}
jo=11870
jp=3
jq=6
fj=l0+jo
fk=l1+jo
fl=0
for{if jp==fl{break
}
fm=jp
aU=fj
fn=fk
for{if fm!=0{mU=int32(*_u16(a,uint32(fn)))
mV=int32(*_u16(a,uint32(aU)))
aV=2
mW=int32(uint32(mU+(mV*3+aV))>>(uint(aV)%32))
*_u16(a,uint32(aU))=uint16(mW)
fm=fm-1
aU=aU+aV
fn=fn+aV
continue
}
break
break
}
fj=fj+jq
fk=fk+jq
fl=fl+1
continue
break
}
jr=11888
js=6
fo=l0+jr
fp=l1+jr
fq=0
for{if 4==fq{break
}
fr=3
aW=fo
fs=fp
for{if fr!=0{mX=int32(*_u16(a,uint32(fs)))
mY=int32(*_u16(a,uint32(aW)))
aX=2
mZ=int32(uint32(mX+(mY*3+aX))>>(uint(aX)%32))
*_u16(a,uint32(aW))=uint16(mZ)
fr=fr-1
aW=aW+aX
fs=fs+aX
continue
}
break
break
}
fo=fo+js
fp=fp+js
fq=fq+1
continue
break
}
jt=11912
ju=l0+jt
jv=l1+jt
Fn27588(m,ju,jv,1,5,4)
a=m.M
k=0
for{if k==276{break
}
b=ju+k
ft=10
c=jv+k
f=1
Fn27588(m,b+ft,c+ft,f,12,11)
a=m.M
jw=34
g=2
jx=5
jy=4
Fn27588(m,b+jw,c+jw,g,jx,jy)
a=m.M
jz=54
Fn27588(m,b+jz,c+jz,f,jx,jy)
a=m.M
jA= -64
l=3
Fn27588(m,b-jA,c-jA,f,l,g)
a=m.M
jB=70
Fn27588(m,b+jB,c+jB,f,l,g)
a=m.M
jC=76
Fn27588(m,b+jC,c+jC,f,l,g)
a=m.M
jD=82
Fn27588(m,b+jD,c+jD,f,l,g)
a=m.M
jE=88
Fn27588(m,b+jE,c+jE,ft,l,g)
a=m.M
k=k+138
continue
break
}
jF=12198
jG=l0+jF
jH=l1+jF
Fn27588(m,jG,jH,1,5,4)
a=m.M
n=0
for{if n==276{break
}
d=jG+n
fu=10
e=jH+n
h=1
Fn27588(m,d+fu,e+fu,h,12,11)
a=m.M
jI=34
i=2
jJ=5
jK=4
Fn27588(m,d+jI,e+jI,i,jJ,jK)
a=m.M
jL=54
Fn27588(m,d+jL,e+jL,h,jJ,jK)
a=m.M
jM= -64
o=3
Fn27588(m,d-jM,e-jM,h,o,i)
a=m.M
jN=70
Fn27588(m,d+jN,e+jN,h,o,i)
a=m.M
jO=76
Fn27588(m,d+jO,e+jO,h,o,i)
a=m.M
jP=82
Fn27588(m,d+jP,e+jP,h,o,i)
a=m.M
jQ=88
Fn27588(m,d+jQ,e+jQ,fu,o,i)
a=m.M
n=n+138
continue
break
}
jR=12484
jS=6
fv=l0+jR
fw=l1+jR
fx=0
for{if 1==fx{break
}
fy=3
aY=fv
fz=fw
for{if fy!=0{m0=int32(*_u16(a,uint32(fz)))
m1=int32(*_u16(a,uint32(aY)))
aZ=2
m2=int32(uint32(m0+(m1*3+aZ))>>(uint(aZ)%32))
*_u16(a,uint32(aY))=uint16(m2)
fy=fy-1
aY=aY+aZ
fz=fz+aZ
continue
}
break
break
}
fv=fv+jS
fw=fw+jS
fx=fx+1
continue
break
}
jT=12490
jU=3
jV=6
fA=l0+jT
fB=l1+jT
fC=0
for{if jU==fC{break
}
fD=jU
a0=fA
fE=fB
for{if fD!=0{m3=int32(*_u16(a,uint32(fE)))
m4=int32(*_u16(a,uint32(a0)))
a1=2
m5=int32(uint32(m3+(m4*3+a1))>>(uint(a1)%32))
*_u16(a,uint32(a0))=uint16(m5)
fD=fD-1
a0=a0+a1
fE=fE+a1
continue
}
break
break
}
fA=fA+jV
fB=fB+jV
fC=fC+1
continue
break
}
jW=12508
jX=18
fF=l0+jW
fG=l1+jW
fH=0
for{if 3==fH{break
}
fI=9
a2=fF
fJ=fG
for{if fI!=0{m6=int32(*_u16(a,uint32(fJ)))
m7=int32(*_u16(a,uint32(a2)))
a3=2
m8=int32(uint32(m6+(m7*3+a3))>>(uint(a3)%32))
*_u16(a,uint32(a2))=uint16(m8)
fI=fI-1
a2=a2+a3
fJ=fJ+a3
continue
}
break
break
}
fF=fF+jX
fG=fG+jX
fH=fH+1
continue
break
}
jY=12562
jZ=6
fK=l0+jY
fL=l1+jY
fM=0
for{if 22==fM{break
}
fN=3
a4=fK
fO=fL
for{if fN!=0{m9=int32(*_u16(a,uint32(fO)))
na=int32(*_u16(a,uint32(a4)))
a5=2
nb=int32(uint32(m9+(na*3+a5))>>(uint(a5)%32))
*_u16(a,uint32(a4))=uint16(nb)
fN=fN-1
a4=a4+a5
fO=fO+a5
continue
}
break
break
}
fK=fK+jZ
fL=fL+jZ
fM=fM+1
continue
break
}
j0=12694
j1=12
fP=l0+j0
fQ=l1+j0
fR=0
for{if 1==fR{break
}
fS=6
a6=fP
fT=fQ
for{if fS!=0{nc=int32(*_u16(a,uint32(fT)))
nd=int32(*_u16(a,uint32(a6)))
a7=2
ne=int32(uint32(nc+(nd*3+a7))>>(uint(a7)%32))
*_u16(a,uint32(a6))=uint16(ne)
fS=fS-1
a6=a6+a7
fT=fT+a7
continue
}
break
break
}
fP=fP+j1
fQ=fQ+j1
fR=fR+1
continue
break
}
j2=12706
j3=8
fU=l0+j2
fV=l1+j2
fW=0
for{if 1==fW{break
}
fX=4
a8=fU
fY=fV
for{if fX!=0{nf=int32(*_u16(a,uint32(fY)))
ng=int32(*_u16(a,uint32(a8)))
a9=2
nh=int32(uint32(nf+(ng*3+a9))>>(uint(a9)%32))
*_u16(a,uint32(a8))=uint16(nh)
fX=fX-1
a8=a8+a9
fY=fY+a9
continue
}
break
break
}
fU=fU+j3
fV=fV+j3
fW=fW+1
continue
break
}
j4=12714
j5=6
fZ=l0+j4
f0=l1+j4
f1=0
for{if 1==f1{break
}
f2=3
ba=fZ
f3=f0
for{if f2!=0{ni=int32(*_u16(a,uint32(f3)))
nj=int32(*_u16(a,uint32(ba)))
bb=2
nk=int32(uint32(ni+(nj*3+bb))>>(uint(bb)%32))
*_u16(a,uint32(ba))=uint16(nk)
f2=f2-1
ba=ba+bb
f3=f3+bb
continue
}
break
break
}
fZ=fZ+j5
f0=f0+j5
f1=f1+1
continue
break
}
j6=12720
j7=6
f4=l0+j6
f5=l1+j6
f6=0
for{if 1==f6{break
}
f7=3
bc=f4
f8=f5
for{if f7!=0{nl=int32(*_u16(a,uint32(f8)))
nm=int32(*_u16(a,uint32(bc)))
bd=2
nn=int32(uint32(nl+(nm*3+bd))>>(uint(bd)%32))
*_u16(a,uint32(bc))=uint16(nn)
f7=f7-1
bc=bc+bd
f8=f8+bd
continue
}
break
break
}
f4=f4+j7
f5=f5+j7
f6=f6+1
continue
break
}
j8=12726
j9=28
f9=l0+j8
ga=l1+j8
gb=0
for{if 4==gb{break
}
gc=14
be=f9
gd=ga
for{if gc!=0{no=int32(*_u16(a,uint32(gd)))
np=int32(*_u16(a,uint32(be)))
bf=2
nq=int32(uint32(no+(np*3+bf))>>(uint(bf)%32))
*_u16(a,uint32(be))=uint16(nq)
gc=gc-1
be=be+bf
gd=gd+bf
continue
}
break
break
}
f9=f9+j9
ga=ga+j9
gb=gb+1
continue
break
}
ka=12838
kb=30
ge=l0+ka
gf=l1+ka
gg=0
for{if 13==gg{break
}
gh=14
bg=ge
gi=gf
for{if gh!=0{nr=int32(*_u16(a,uint32(gi)))
ns=int32(*_u16(a,uint32(bg)))
bh=2
nt=int32(uint32(nr+(ns*3+bh))>>(uint(bh)%32))
*_u16(a,uint32(bg))=uint16(nt)
gh=gh-1
bg=bg+bh
gi=gi+bh
continue
}
break
break
}
ge=ge+kb
gf=gf+kb
gg=gg+1
continue
break
}
kc=13228
kd=30
gj=l0+kc
gk=l1+kc
gl=0
for{if 13==gl{break
}
gm=15
bi=gj
gn=gk
for{if gm!=0{nu=int32(*_u16(a,uint32(gn)))
nv=int32(*_u16(a,uint32(bi)))
bj=2
nw=int32(uint32(nu+(nv*3+bj))>>(uint(bj)%32))
*_u16(a,uint32(bi))=uint16(nw)
gm=gm-1
bi=bi+bj
gn=gn+bj
continue
}
break
break
}
gj=gj+kd
gk=gk+kd
gl=gl+1
continue
break
}
ke=13618
p=0
q=l1+ke
r=l0+ke
for{if p==20{break
}
if uint32(p)<=3{kB=22
hd=r
he=q
hf=0
for{if 1==hf{break
}
hg=5
bE=hd
hh=he
for{if hg!=0{n1=int32(*_u16(a,uint32(hh)))
n2=int32(*_u16(a,uint32(bE)))
bF=2
n3=int32(uint32(n1+(n2*3+bF))>>(uint(bF)%32))
*_u16(a,uint32(bE))=uint16(n3)
hg=hg-1
bE=bE+bF
hh=hh+bF
continue
}
break
break
}
hd=hd+kB
he=he+kB
hf=hf+1
continue
break
}
}else{if uint32(p)<=15{kC=22
hi=r
hj=q
hk=0
for{if 1==hk{break
}
hl=11
bG=hi
hm=hj
for{if hl!=0{n4=int32(*_u16(a,uint32(hm)))
n5=int32(*_u16(a,uint32(bG)))
bH=2
n6=int32(uint32(n4+(n5*3+bH))>>(uint(bH)%32))
*_u16(a,uint32(bG))=uint16(n6)
hl=hl-1
bG=bG+bH
hm=hm+bH
continue
}
break
break
}
hi=hi+kC
hj=hj+kC
hk=hk+1
continue
break
}
}else{kD=22
hn=r
ho=q
hp=0
for{if 1==hp{break
}
hq=9
bI=hn
hr=ho
for{if hq!=0{n7=int32(*_u16(a,uint32(hr)))
n8=int32(*_u16(a,uint32(bI)))
bJ=2
n9=int32(uint32(n7+(n8*3+bJ))>>(uint(bJ)%32))
*_u16(a,uint32(bI))=uint16(n9)
hq=hq-1
bI=bI+bJ
hr=hr+bJ
continue
}
break
break
}
hn=hn+kD
ho=ho+kD
hp=hp+1
continue
break
}
}
}
kE=22
p=p+1
q=q+kE
r=r+kE
continue
break
}
kf=14058
kg=8
gp=l0+kf
gq=l1+kf
gr=0
for{if 16==gr{break
}
gs=4
bk=gp
gt=gq
for{if gs!=0{nx=int32(*_u16(a,uint32(gt)))
ny=int32(*_u16(a,uint32(bk)))
bl=2
nz=int32(uint32(nx+(ny*3+bl))>>(uint(bl)%32))
*_u16(a,uint32(bk))=uint16(nz)
gs=gs-1
bk=bk+bl
gt=gt+bl
continue
}
break
break
}
gp=gp+kg
gq=gq+kg
gr=gr+1
continue
break
}
kh=14186
ki=28
gu=l0+kh
gv=l1+kh
gw=0
for{if 25==gw{break
}
gx=14
bm=gu
gy=gv
for{if gx!=0{nA=int32(*_u16(a,uint32(gy)))
nB=int32(*_u16(a,uint32(bm)))
bn=2
nC=int32(uint32(nA+(nB*3+bn))>>(uint(bn)%32))
*_u16(a,uint32(bm))=uint16(nC)
gx=gx-1
bm=bm+bn
gy=gy+bn
continue
}
break
break
}
gu=gu+ki
gv=gv+ki
gw=gw+1
continue
break
}
kj=14886
kk=8
kl=16
gz=l0+kj
gA=l1+kj
gB=0
for{if kk==gB{break
}
gC=kk
bo=gz
gD=gA
for{if gC!=0{nD=int32(*_u16(a,uint32(gD)))
nE=int32(*_u16(a,uint32(bo)))
bp=2
nF=int32(uint32(nD+(nE*3+bp))>>(uint(bp)%32))
*_u16(a,uint32(bo))=uint16(nF)
gC=gC-1
bo=bo+bp
gD=gD+bp
continue
}
break
break
}
gz=gz+kl
gA=gA+kl
gB=gB+1
continue
break
}
km=15014
kn=3
ko=8
gE=l0+km
gF=l1+km
gG=0
for{if kn==gG{break
}
gH=kn
bq=gE
gI=gF
for{if gH!=0{nG=int32(*_u16(a,uint32(gI)))
nH=int32(*_u16(a,uint32(bq)))
br=2
nI=int32(uint32(nG+(nH*3+br))>>(uint(br)%32))
*_u16(a,uint32(bq))=uint16(nI)
gH=gH-1
bq=bq+br
gI=gI+br
continue
}
break
break
}
gE=gE+ko
gF=gF+ko
gG=gG+1
continue
break
}
kp=15038
kq=8
gJ=l0+kp
gK=l1+kp
gL=0
for{if 3==gL{break
}
gM=4
bs=gJ
gN=gK
for{if gM!=0{nJ=int32(*_u16(a,uint32(gN)))
nK=int32(*_u16(a,uint32(bs)))
bt=2
nL=int32(uint32(nJ+(nK*3+bt))>>(uint(bt)%32))
*_u16(a,uint32(bs))=uint16(nL)
gM=gM-1
bs=bs+bt
gN=gN+bt
continue
}
break
break
}
gJ=gJ+kq
gK=gK+kq
gL=gL+1
continue
break
}
kr=15062
ks=8
gO=l0+kr
gP=l1+kr
gQ=0
for{if 3==gQ{break
}
gR=4
bu=gO
gS=gP
for{if gR!=0{nM=int32(*_u16(a,uint32(gS)))
nN=int32(*_u16(a,uint32(bu)))
bv=2
nO=int32(uint32(nM+(nN*3+bv))>>(uint(bv)%32))
*_u16(a,uint32(bu))=uint16(nO)
gR=gR-1
bu=bu+bv
gS=gS+bv
continue
}
break
break
}
gO=gO+ks
gP=gP+ks
gQ=gQ+1
continue
break
}
kt=15086
ku=8
gT=l0+kt
gU=l1+kt
gV=0
for{if 3==gV{break
}
gW=4
bw=gT
gX=gU
for{if gW!=0{nP=int32(*_u16(a,uint32(gX)))
nQ=int32(*_u16(a,uint32(bw)))
bx=2
nR=int32(uint32(nP+(nQ*3+bx))>>(uint(bx)%32))
*_u16(a,uint32(bw))=uint16(nR)
gW=gW-1
bw=bw+bx
gX=gX+bx
continue
}
break
break
}
gT=gT+ku
gU=gU+ku
gV=gV+1
continue
break
}
kv=15110
kw=10
gY=l0+kv
gZ=l1+kv
g0=0
for{if 1==g0{break
}
g1=5
by=gY
g2=gZ
for{if g1!=0{nS=int32(*_u16(a,uint32(g2)))
nT=int32(*_u16(a,uint32(by)))
bz=2
nU=int32(uint32(nS+(nT*3+bz))>>(uint(bz)%32))
*_u16(a,uint32(by))=uint16(nU)
g1=g1-1
by=by+bz
g2=g2+bz
continue
}
break
break
}
gY=gY+kw
gZ=gZ+kw
g0=g0+1
continue
break
}
kx=15160
ky=10
g3=l0+kx
g4=l1+kx
g5=0
for{if 1==g5{break
}
g6=5
bA=g3
g7=g4
for{if g6!=0{nV=int32(*_u16(a,uint32(g7)))
nW=int32(*_u16(a,uint32(bA)))
bB=2
nX=int32(uint32(nV+(nW*3+bB))>>(uint(bB)%32))
*_u16(a,uint32(bA))=uint16(nX)
g6=g6-1
bA=bA+bB
g7=g7+bB
continue
}
break
break
}
g3=g3+ky
g4=g4+ky
g5=g5+1
continue
break
}
kz=15120
s=0
for{if s==40{break
}
kA=10
g8=s+(l0+kz)
g9=s+(l1+kz)
ha=0
for{if 1==ha{break
}
hb=5
bC=g8
hc=g9
for{if hb!=0{nY=int32(*_u16(a,uint32(hc)))
nZ=int32(*_u16(a,uint32(bC)))
bD=2
n0=int32(uint32(nY+(nZ*3+bD))>>(uint(bD)%32))
*_u16(a,uint32(bC))=uint16(n0)
hb=hb-1
bC=bC+bD
hc=hc+bD
continue
}
break
break
}
g8=g8+kA
g9=g9+kA
ha=ha+1
continue
break
}
s=s+10
continue
break
}
kL=16938
kM=34
hC=l0+kL
hD=l1+kL
hE=0
for{if 52==hE{break
}
hF=8
bP=hC
hG=hD
for{if hF!=0{og=int32(*_u16(a,uint32(hG)))
oh=int32(*_u16(a,uint32(bP)))
bQ=2
oi=int32(uint32(og+(oh*3+bQ))>>(uint(bQ)%32))
*_u16(a,uint32(bP))=uint16(oi)
hF=hF-1
bP=bP+bQ
hG=hG+bQ
continue
}
break
break
}
hC=hC+kM
hD=hD+kM
hE=hE+1
continue
break
}
kN=18706
kO=34
hH=l0+kN
hI=l1+kN
hJ=0
for{if 52==hJ{break
}
hK=6
bR=hH
hL=hI
for{if hK!=0{oj=int32(*_u16(a,uint32(hL)))
ok=int32(*_u16(a,uint32(bR)))
bS=2
ol=int32(uint32(oj+(ok*3+bS))>>(uint(bS)%32))
*_u16(a,uint32(bR))=uint16(ol)
hK=hK-1
bR=bR+bS
hL=hL+bS
continue
}
break
break
}
hH=hH+kO
hI=hI+kO
hJ=hJ+1
continue
break
}
kP=20610
kQ=34
hM=l0+kP
hN=l1+kP
hO=0
for{if 4==hO{break
}
hP=17
bT=hM
hQ=hN
for{if hP!=0{om=int32(*_u16(a,uint32(hQ)))
on=int32(*_u16(a,uint32(bT)))
bU=2
oo=int32(uint32(om+(on*3+bU))>>(uint(bU)%32))
*_u16(a,uint32(bT))=uint16(oo)
hP=hP-1
bT=bT+bU
hQ=hQ+bU
continue
}
break
break
}
hM=hM+kQ
hN=hN+kQ
hO=hO+1
continue
break
}
kR=20746
kS=34
hR=l0+kR
hS=l1+kR
hT=0
for{if 4==hT{break
}
hU=13
bV=hR
hV=hS
for{if hU!=0{op=int32(*_u16(a,uint32(hV)))
oq=int32(*_u16(a,uint32(bV)))
bW=2
or=int32(uint32(op+(oq*3+bW))>>(uint(bW)%32))
*_u16(a,uint32(bV))=uint16(or)
hU=hU-1
bV=bV+bW
hV=hV+bW
continue
}
break
break
}
hR=hR+kS
hS=hS+kS
hT=hT+1
continue
break
}
kT=20882
kU=34
hW=l0+kT
hX=l1+kT
hY=0
for{if 4==hY{break
}
hZ=3
bX=hW
h0=hX
for{if hZ!=0{os=int32(*_u16(a,uint32(h0)))
ot=int32(*_u16(a,uint32(bX)))
bY=2
ou=int32(uint32(os+(ot*3+bY))>>(uint(bY)%32))
*_u16(a,uint32(bX))=uint16(ou)
hZ=hZ-1
bX=bX+bY
h0=h0+bY
continue
}
break
break
}
hW=hW+kU
hX=hX+kU
hY=hY+1
continue
break
}
kV=21018
kW=18
h1=l0+kV
h2=l1+kV
h3=0
for{if 1==h3{break
}
h4=9
bZ=h1
h5=h2
for{if h4!=0{ov=int32(*_u16(a,uint32(h5)))
ow=int32(*_u16(a,uint32(bZ)))
b0=2
ox=int32(uint32(ov+(ow*3+b0))>>(uint(b0)%32))
*_u16(a,uint32(bZ))=uint16(ox)
h4=h4-1
bZ=bZ+b0
h5=h5+b0
continue
}
break
break
}
h1=h1+kW
h2=h2+kW
h3=h3+1
continue
break
}
kX=21036
kY=34
h6=l0+kX
h7=l1+kX
h8=0
for{if 6==h8{break
}
h9=17
b1=h6
ia=h7
for{if h9!=0{oy=int32(*_u16(a,uint32(ia)))
oz=int32(*_u16(a,uint32(b1)))
b2=2
oA=int32(uint32(oy+(oz*3+b2))>>(uint(b2)%32))
*_u16(a,uint32(b1))=uint16(oA)
h9=h9-1
b1=b1+b2
ia=ia+b2
continue
}
break
break
}
h6=h6+kY
h7=h7+kY
h8=h8+1
continue
break
}
return
}
func Fn29109(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var az,cB,e,aA,aB,cC,cD,b,l,cE,aC,f,aD,d,cF,cG int32
var j,cH,aE,cI,aF,aG,cJ,T,cK,U,cL,w,aH,cM,cN,cO int32
var cP,aI,cQ,cR,cS,cT,cU,cV,aJ,cW,cX,aK,cY,x,V,cZ int32
var c0,aL,y,n,c1,h,aM,c2,k,c3,aN,aO,aP,c4,z,o int32
var A,c5,c6,c7,aQ,c8,c9,da,aR,aS,aT,db,dc,aU,dd,aV int32
var aW,aX,aY,W,de,X,aZ,a0,Y,a1,a2,a3,B,Z,C,a4 int32
var a5,df,dg,dh,i,a6,a7,a8,a9,D,di,c,ba,bb,bc,dj int32
var bd,be,dk,bf,bg,dl,bh,bi,dm,bj,bk,dn,bl,bm,do,bn int32
var bo,dp,aa,bp,bq,br,bs,bt,dq,E,bu,bv,ab,bw,bx,by int32
var bz,bA,ac,dr,ds,dt,ad,du,ae,dv,F,bB,bC,bD,bE,bF int32
var bG,bH,af,bI,ag,ah,ai,G,bJ,bK,bL,bM,bN,bO,H,bP int32
var dw,aj,ak,bQ,dx,al,am,bR,bS,p,g,bT,bU,q,I,dy int32
var J,bV,bW,an,bX,dz,bY,bZ,dA,K,b0,b1,b2,b3,dB,ao int32
var dC,L,b4,ap,dD,b5,r,b6,dE,b7,b8,N,b9,dF,ca,cb int32
var O,s,t,dG,P,cc,cd,ce,Q,dH,cf,cg,dI,aq,ch,ci int32
var cj,ck,cl,cm,u,ar,cn,co,cp,as,at,cq,R,cr,cs,au int32
var ct,cu,cv,cw,cx,av,v,cy,cz,aw,ax,S,ay,cA,dJ int32
var dK,dL,dM,dN int64
_=dy
az=0
cB=m.G0
e=cB-5424
m.G0=e
aA= *_i32(a,uint32(l1)+uint32(_consts[77]))
aB=aA+l5<<2
cC= *_i32(a,uint32(aB+12))
cD= *_i32(a,uint32(l1)+uint32(_consts[78]))
b=base.B2i32(l5!=az)
l=1
cE=int32(*_u16(a,uint32(cD+b<<(uint(l)%32))+78))
aC=int32(uint32(cE)>>4)
f=int32(*_u16(a,uint32(cC+aC<<(uint(l)%32)+l6<<(uint(l)%32))))
aD=base.B2i32(f==az)
d= *_i32(a,uint32(l1)+uint32(_consts[79]))
cF=int32(*_u8(a,uint32(l7)+uint32(_consts[80])))
cG=int32(*_u8(a,uint32(l7)+uint32(_consts[81])))
j=int32(uint32(cF+cG+l)>>(uint(l)%32))
cH= *_i32(a,uint32(aB+24))
aE=cH+aC+l6
cI=int32(*_u8(a,uint32(aE)))
aF=d+j*78+cI&15*6
aG=2
Fn27472(m,l2+16,aD,aF,aG)
a=m.M
cJ=int32(*_u8(a,uint32(l2)+48))
if cJ!=0{goto o
}
p:if f==0{goto i
}
T=l1+224
cK=int32(*_u8(a,uint32(l0)+449))
U=0
cL= *_i32(a,uint32(l1)+uint32(_consts[82]))
w= *_i32(a,uint32(cL))
aH=int32(*_u16(a,uint32(w)+155))
cM= *_i32(a,uint32(T+aH&7<<2)+uint32(_consts[83]))
if cM!=0{y=U
goto e
}
if int32(1)<<(uint(l7)%32)&399376!=0{y=U
goto e
}
if b==0{goto q
}
aI=aH&128
if aI!=0{goto j
}
cQ=int32(*_i8(a,uint32(w)+16))
if 0<cQ{goto j
}
cR=int32(*_u8(a,uint32(w)+3))
cS=int32(*_u8(a,uint32(cR)+uint32(_consts[84])))
cT=int32(*_u8(a,uint32(cS)+uint32(_consts[85])))
x=cT
V=U
k:cZ=Fn29115(m,l7,V,cK)
a=m.M
c0= *_i32(a,uint32(cZ<<6+x&255<<2)+uint32(_consts[86]))
if c0!=0{goto r
}
aL=0
s:y=aL
e:n=y&255
if l5==0{goto t
}
u:dh=int32(*_u8(a,uint32(l7)+uint32(_consts[87])))
i=base.B2i32(9<uint32(n))
if f<=32{goto v
}
a6=16
a7=int32(uint32(f-1)>>5)
if uint32(a6)<=uint32(a7){goto w
}
a8=a7
x:a9=a8+25380016
y:D=int32(*_i8(a,uint32(a9)))
di=int32(*_i16(a,uint32(D<<1)+uint32(_consts[88])))
*_i32(a,uint32(e)+uint32(_consts[89]))=f-di
c=D-1
ba=int32(*_u8(a,uint32(n)+uint32(_consts[90])))
switch dh{case 0:goto z
case 1:goto A
case 2:goto B
case 3:goto C
case 4:goto D
case 5:goto E
default:}
bn=d+b*48+i*24+1374
bo=11
Fn27472(m,l2+16,c,bn,bo)
a=m.M
dp=int32(*_u8(a,uint32(l2)+48))
if dp!=0{goto F
}
a:aa=int32(*_i16(a,uint32(D<<1)+uint32(_consts[91])))
if aa<=0{goto l
}
bp= *_i32(a,uint32(e)+uint32(_consts[89]))
bq=1
br=int32(uint32(bp)>>(uint(aa-bq)%32))&bq
bs=d+j*108+b*54+D*6+372
bt=2
Fn27472(m,l2+16,br,bs,bt)
a=m.M
dq=int32(*_u8(a,uint32(l2)+48))
if dq!=0{goto G
}
H:E=aa-2
I:if E== -1{goto l
}
bu=1
bv=int32(uint32(bp)>>(uint(E)%32))&bu
ab=l2+16
dK= *_i64(a,uint32(ab)+16)
bw=int32(*_u16(a,uint32(ab)+24))
bx=int32(uint32(bw&-256)>>(uint(bu)%32))+4
by=bw-bx
if bv!=0{goto J
}
bz=0
K:if bv!=0{goto L
}
bA=by
M:Fn27470(m,ab,dK+base.I64_extend_i32_u(bz),bA)
a=m.M
E=E-1
goto I
o:Fn29114(m,aF,base.I32_extend8_s(aD),aG)
a=m.M
goto p
i:m.G0=e+5424
return
q:cN= *_i32(a,uint32(l1)+uint32(_consts[92]))
cO= *_i32(a,uint32(l1)+uint32(_consts[93]))
cP=int32(*_u8(a,uint32(cN+cO*l3+l4)))
y=cP
goto e
j:cU= *_i32(a,uint32(l1)+uint32(_consts[92]))
cV= *_i32(a,uint32(l1)+uint32(_consts[93]))
aJ=T+b*1336
cW= *_i32(a,uint32(aJ)+24)
cX= *_i32(a,uint32(aJ)+20)
aK=int32(*_u8(a,uint32(int32(int64(cU+cV*(l3<<(uint(cW)%32)))+int64(l4<<(uint(cX)%32))))))
if aI!=0{x=aK
V=1
goto k
}
cY=int32(*_i8(a,uint32(w)+16))
x=aK
V=base.B2i32(0<cY)
goto k
r:aL=x
goto s
t:c1= *_i32(a,uint32(l1)+uint32(_consts[82]))
h= *_i32(a,uint32(c1))
aM=int32(*_u16(a,uint32(h)+155))
if aM&128==0{goto N
}
k=1
O:c3=int32(*_u8(a,uint32(l0)+449))
aN=int32(1)<<(uint(l7)%32)
if aN&399376!=0{z=0
goto f
}
if aN&99848!=0{z=k
goto f
}
if k!=0{goto P
}
aO=2
Q:if c3!=0{z=aO
goto f
}
aP=1
c4=int32(*_u8(a,uint32(int32(base.Ui32(int32(394756))>>(uint(l7)%32))&aP|k<<(uint(aP)%32))+uint32(_consts[94])))
z=c4
f:o=z&255
if o==0{goto b
}
A= *_i32(a,uint32(o<<2)+uint32(_consts[95]))
c5=int32(*_u8(a,uint32(l0)+uint32(_consts[96])))
if c5==0{goto R
}
aQ=aM&7
c8= *_i32(a,uint32(T+aQ<<2)+uint32(_consts[97]))
if c8<=0{goto b
}
c9=int32(*_u8(a,uint32(h)+132))
if c9!=0{goto b
}
da=int32(*_u8(a,uint32(l0+aQ<<2)+uint32(_consts[98])))
if da&64!=0{goto b
}
S:aR= *_i32(a,uint32(k*24+o<<2)+uint32(_consts[99]))
aS=int32(*_u8(a,uint32(l7)+uint32(_consts[100])))
aT= *_i32(a,uint32(l1)+uint32(_consts[79]))
if k!=0{goto T
}
db=int32(*_u8(a,uint32(h)+79))
if db!=0{goto U
}
aU=h+2
V:dd=int32(*_u8(a,uint32(aU)))
aV=dd
aW=aT+aR*1768+aS*442+15170
aX=o<<6+n<<2+25352896
W:aY= *_i32(a,uint32(aX))
W=aW+aV&255*34
Fn27472(m,l2+16,aY,W,A)
a=m.M
de=int32(*_u8(a,uint32(l2)+48))
if de!=0{goto X
}
b:goto u
N:c2=int32(*_i8(a,uint32(h)+16))
k=base.B2i32(0<c2)
goto O
P:aO=1
goto Q
R:c6= *_i32(a,uint32(l0)+532)
if c6<=0{goto b
}
c7=int32(*_u8(a,uint32(h)+132))
if c7==0{goto S
}
goto b
T:aV=aS
aW=aT+aR*136+20474
aX=o<<6+n<<2+25352896
goto W
U:dc=int32(*_u8(a,uint32(h)+78))
aU=dc+25352808
goto V
X:X=1
aZ=A-X
if aZ<=X{goto Y
}
a0=aZ
Z:Y=W+A<<1
a1=int32(*_u16(a,uint32(Y)))
a2=4
a3=int32(uint32(a1)>>(uint(a2)%32))+base.B2i32(3<A)+a2
B=W
Z=0
aa:C=int32(*_u16(a,uint32(B)))
if Z<base.I32_extend8_s(aY){goto ab
}
a4=C-int32(uint32(C)>>(uint(a3)%32))
ac: *_u16(a,uint32(B))=uint16(a4)
a5=Z+1
if a0!=a5{B=B+2
Z=a5
goto aa
}
df=int32(*_u16(a,uint32(Y)))
dg=df+base.B2i32(uint32(a1)<32)
*_u16(a,uint32(Y))=uint16(dg)
goto b
Y:a0=X
goto Z
ab:a4=C+(32768-C)>>(uint(a3)%32)
goto ac
v:a9=f+25379968
goto y
w:a8=a6
goto x
E:bl=d+b*44+i*22+1286
bm=10
Fn27472(m,l2+16,c,bl,bm)
a=m.M
do=int32(*_u8(a,uint32(l2)+48))
if do!=0{goto ad
}
ae:goto a
D:bj=d+b*40+i*20+1206
bk=9
Fn27472(m,l2+16,c,bj,bk)
a=m.M
dn=int32(*_u8(a,uint32(l2)+48))
if dn!=0{goto af
}
ag:goto a
C:bh=d+b*36+i*18+1134
bi=8
Fn27472(m,l2+16,c,bh,bi)
a=m.M
dm=int32(*_u8(a,uint32(l2)+48))
if dm!=0{goto ah
}
ai:goto a
B:bf=d+b<<5+i<<4+1070
bg=7
Fn27472(m,l2+16,c,bf,bg)
a=m.M
dl=int32(*_u8(a,uint32(l2)+48))
if dl!=0{goto aj
}
ak:goto a
A:bd=d+b*28+i*14+1014
be=6
Fn27472(m,l2+16,c,bd,be)
a=m.M
dk=int32(*_u8(a,uint32(l2)+48))
if dk!=0{goto al
}
am:goto a
z:bb=d+b*24+i*12+966
bc=5
Fn27472(m,l2+16,c,bb,bc)
a=m.M
dj=int32(*_u8(a,uint32(l2)+48))
if dj!=0{goto an
}
ao:goto a
an:Fn29114(m,bb,base.I32_extend8_s(c),bc)
a=m.M
goto ao
al:Fn29114(m,bd,base.I32_extend8_s(c),be)
a=m.M
goto am
aj:Fn29114(m,bf,base.I32_extend8_s(c),bg)
a=m.M
goto ak
ah:Fn29114(m,bh,base.I32_extend8_s(c),bi)
a=m.M
goto ai
af:Fn29114(m,bj,base.I32_extend8_s(c),bk)
a=m.M
goto ag
ad:Fn29114(m,bl,base.I32_extend8_s(c),bm)
a=m.M
goto ae
F:Fn29114(m,bn,base.I32_extend8_s(c),bo)
a=m.M
goto a
l:ac=2
dr= *_i32(a,uint32(aA+l5<<(uint(ac)%32)))
ds= *_i32(a,uint32(l1)+uint32(_consts[78]))
dt=int32(*_u16(a,uint32(ds+b<<1)+78))
ad=dr+dt<<(uint(ac)%32)+l6<<6
du=Fn27033(m,l7)
a=m.M
ae= *_i32(a,uint32(du<<(uint(ac)%32))+uint32(_consts[101]))
dv=Fn27033(m,l7)
a=m.M
F= *_i32(a,uint32(dv<<2)+uint32(_consts[102]))
bB=e+4096
bC=F+4
bD=bC<<2+16
if bD!=0{goto ap
}
aq:bE=0
if bE<ae{goto ar
}
bF=bE
as:bG=0
if bG<F{goto at
}
bH=bG
au:af=ad
bI=bB
ag=0
av:if ag==bF{goto aw
}
ah=af
ai=bH
G=bI
ax:if ai!=0{goto ay
}
H=0
az:bP=H+G
if H==4{goto aA
}
dw=0
*_u8(a,uint32(bP))=uint8(dw)
H=H+1
goto az
G:Fn29114(m,bs,base.I32_extend8_s(br),bt)
a=m.M
goto H
J:bz=by
goto K
L:bA=bx
goto M
aw:aj=3
ak= *_i32(a,uint32(l7<<7+25324160+n<<(uint(aj)%32)))
Fn29106(m,e+4096,ak,f,l7,ba,e)
a=m.M
if uint32(aj)<=uint32(j){goto aB
}
bQ=j
aC:dx=Fn27033(m,l7)
a=m.M
al= *_i32(a,uint32(dx<<2)+uint32(_consts[103]))
am=int32(int64(int32(1)<<(uint(al)%32))+int64(int32(4)))
bR=1
bS=f-bR
p=bS
aD:if p<0{goto aE
}
g=int32(*_i16(a,uint32(ak+p<<1)))
bT= *_i32(a,uint32(ad+g<<2))
bU=bT>>31
q=bT^bU-bU
I=3
dy=base.B2i32(uint32(q)<uint32(I))
if uint32(q)<uint32(I){goto aF
}
J=I
aG:bV=int32(*_i8(a,uint32(g+e)))
if p==bS{goto aH
}
bY=d+j*840+b*420+1790+bV*10
bZ=4
Fn27472(m,l2+16,J,bY,bZ)
a=m.M
dA=int32(*_u8(a,uint32(l2)+48))
if dA!=0{goto aI
}
m:if uint32(q)<uint32(I){goto n
}
K=g>>(uint(al)%32)
b0=K<<(uint(al)%32)
b1=g-b0
b2=b1+K*am
b3=e+4096+am+b2
dB=int32(*_u8(a,uint32(b3)))
ao=e+4096+b2
dC=int32(*_u8(a,uint32(ao+1)))
L=dB+dC
switch ba{case 0:goto aJ
case 1:goto aK
case 2:goto aL
default:s=L
}
c:v=s+14
d:cy=d+bQ*420+b*210+5990+v*10
cz=q
aw=0
aM:if 11<uint32(aw){goto n
}
ax=3
S=cz-ax
if ax<=S{goto aN
}
ay=S
aO:cA=4
Fn27472(m,l2+16,ay,cy,cA)
a=m.M
dJ=int32(*_u8(a,uint32(l2)+48))
if dJ!=0{goto aP
}
aQ:if 2<S{cz=S
aw=aw+3
goto aM
}
n:p=p-1
goto aD
ap:base.MemoryFill(m,bB+ae*bC,int32(0),bD)
goto aq
ar:bF=ae
goto as
at:bH=F
goto au
ay:bJ=127
bK= *_i32(a,uint32(ah))
bL=bK>>31
bM=bK^bL-bL
if uint32(bJ)<=uint32(bM){goto aR
}
bN=bM
aS: *_u8(a,uint32(G))=uint8(bN)
bO=1
ah=ah+4
ai=ai-bO
G=G+bO
goto ax
aR:bN=bJ
goto aS
aA:af=af+F<<2
bI=bP
ag=ag+1
goto av
aB:bQ=aj
goto aC
g:v=av+7
goto d
aE:t=0
aT:if t==f{goto i
}
dG=int32(*_i16(a,uint32(ak+t<<1)))
P= *_i32(a,uint32(ad+dG<<2))
if P==0{goto h
}
cc=31
cd=P>>(uint(cc)%32)
ce=P^cd-cd
Q=int32(uint32(P)>>(uint(cc)%32))
if t==0{goto aU
}
aq=l2+16
dL= *_i64(a,uint32(aq)+16)
ch=int32(*_u16(a,uint32(aq)+24))
ci=int32(uint32(ch&-256)>>1)+4
cj=ch-ci
if Q!=0{goto aV
}
ck=0
aW:if Q!=0{goto aX
}
cl=cj
aY:Fn27470(m,aq,dL+base.I64_extend_i32_u(ck),cl)
a=m.M
aZ:if uint32(ce)<15{goto h
}
cm=ce-14
u= -1
ar=cm
a0:if ar!=0{goto a1
}
co=0
if co<u{goto a2
}
cp=co
a3:as=cp
a4:if as!=0{goto a5
}
R=u
a6:if R+1<=0{goto h
}
cr=1
cs=int32(uint32(cm)>>(uint(R)%32))&cr
au=l2+16
dN= *_i64(a,uint32(au)+16)
ct=int32(*_u16(a,uint32(au)+24))
cu=int32(uint32(ct&-256)>>(uint(cr)%32))+4
cv=ct-cu
if cs!=0{goto a7
}
cw=0
a8:if cs!=0{goto a9
}
cx=cv
ba:Fn27470(m,au,dN+base.I64_extend_i32_u(cw),cx)
a=m.M
R=R-1
goto a6
aF:J=q
goto aG
aH:bW=J-1
an=3
bX=d+j<<6+b<<5+1470+bV<<(uint(an)%32)
Fn27472(m,l2+16,bW,bX,an)
a=m.M
dz=int32(*_u8(a,uint32(l2)+48))
if dz!=0{goto bb
}
bc:goto m
bb:Fn29114(m,bX,base.I32_extend8_s(bW),an)
a=m.M
goto bc
aI:Fn29114(m,bY,base.I32_extend8_s(J),bZ)
a=m.M
goto m
aL:b9=6
dF=int32(*_u8(a,uint32(ao+2)))
ca=1
cb=int32(uint32(L+dF+ca)>>(uint(ca)%32))
if uint32(b9)<=uint32(cb){goto bd
}
O=cb
be:if g==0{v=O
goto d
}
if g==b0{av=O
goto g
}
s=O
goto c
aK:b6=6
dE=int32(*_u8(a,uint32(ao+am<<(uint(bR)%32))))
b7=1
b8=int32(uint32(L+dE+b7)>>(uint(b7)%32))
if uint32(b6)<=uint32(b8){goto bf
}
N=b8
bg:if g==0{v=N
goto d
}
if K==0{av=N
goto g
}
s=N
goto c
aJ:b4=6
ap=1
dD=int32(*_u8(a,uint32(b3+ap)))
b5=int32(uint32(L+dD+ap)>>(uint(ap)%32))
if uint32(b4)<=uint32(b5){goto bh
}
r=b5
bi:if g==0{v=r
goto d
}
if 1<K{s=r
goto c
}
if 1<b1{s=r
goto c
}
av=r
goto g
bh:r=b4
goto bi
bf:N=b6
goto bg
bd:O=b9
goto be
h:t=t+1
goto aT
aU:dH=int32(*_u8(a,uint32(aE)))
cf=d+b*18+930+int32(uint32(dH)>>4)&3*6
cg=2
Fn27472(m,l2+16,Q,cf,cg)
a=m.M
dI=int32(*_u8(a,uint32(l2)+48))
if dI!=0{goto bj
}
bk:goto aZ
bj:Fn29114(m,cf,base.I32_extend8_s(Q),cg)
a=m.M
goto bk
aV:ck=cj
goto aW
aX:cl=ci
goto aY
a1:cn=1
u=u+cn
ar=int32(uint32(ar)>>(uint(cn)%32))
goto a0
a2:cp=u
goto a3
a5:at=l2+16
dM= *_i64(a,uint32(at)+16)
cq=int32(*_u16(a,uint32(at)+24))
Fn27470(m,at,dM+base.I64_extend_i32_u(int32(0)),cq-(int32(uint32(cq&-256)>>1)+4))
a=m.M
as=as-1
goto a4
a7:cw=cv
goto a8
a9:cx=cu
goto ba
aN:ay=ax
goto aO
aP:Fn29114(m,cy,base.I32_extend8_s(ay),cA)
a=m.M
goto aQ
}
func Fn30360(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,bv,bw,bx,c,by,s,bz,b,bA,Q,bB,bC,bD,bE,bF int32
var bG,t,bH,bI,bJ,u,bK,bL,bM,bN,i,R,S,T,U,v int32
var e,w,bO,bP,V,bQ,W,bR,X,bS,bT,x,Y,Z,bU,bV int32
var bW,bX,aa,j,ab,k,y,ac,ad,bY,bZ,ae,af,ag,b0,b1 int32
var b2,ah,ai,b3,b4,aj,ak,al,b5,b6,am,an,ao,b7,b8,b9 int32
var ap,aq,ca,cb,ar,as,at,au,av,aw,z,ax,cc,cd,A,ay int32
var ce,az,cf,aA,cg,aB,aC,ch,ci,cj,ck,aD,aE,l,B,aF int32
var C,aG,aH,aI,aJ,aK,D,E,F,f,n,G,d,g,o,H int32
var aL,I,J,aM,cl,cm,aN,cn,co,aO,cp,aP,aQ,aR,aS,K int32
var aT,aU,cq,aV,cr,cs,L,aW,aX,ct,cu,cv,cw,aY,p,aZ int32
var q,N,a0,a1,cx,cy,a2,a3,a4,cz,cA,cB,a5,a6,cC,cD int32
var a7,a8,a9,cE,cF,ba,bb,bc,cG,cH,cI,bd,be,cJ,cK,bf int32
var bg,bh,bi,bj,bk,cL,r,O,bl,cM,cN,P,bm,cO,bn,cP int32
var bo,cQ,bp,bq,cR,cS,cT,cU,cV,br,cW,cX,bs,bt,cY,bu int32
var cZ,c0,c1,c2,c3,c4 int64
h=0
bv=m.G0
bw=m.G4
if bv-bw<65536{goto k
}
bx=m.G0
c=bx-304
m.G0=c
by= *_i32(a,uint32(l0)+328)
s= *_i32(a,uint32(l0)+316)
bz= *_i32(a,uint32(l0)+320)
b= *_i32(a,uint32(l0)+364)
bA= *_i32(a,uint32(l0)+24)
cZ= *_i64(a,uint32(bA))
*_i64(a,uint32(b)+32)=cZ
Q=bz-s+1
bB= *_i32(a,uint32(l0)+56)
bC= *_i32(a,uint32(l0)+200)
if bC==0{t=s
goto b
}
bD= *_i32(a,uint32(b)+84)
if bD!=0{t=s
goto b
}
bE= *_i32(a,uint32(b)+88)
Fn30367(m,b,bE)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
bG= *_i32(a,uint32(l0)+316)
t=bG
b:bH= *_i32(a,uint32(l1))
bI= *_i32(a,uint32(b)+20)
m.T0[bI].(func(*base.Module,int32,int32,int32,int32,int32,int32))(m,bH,t<<2+25722816,Q,by,c+16,c+8)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
u= *_i32(a,uint32(c)+8)
bK= *_i32(a,uint32(c)+12)
if u|bK==0{i=u
goto c
}
bL= *_i32(a,uint32(b)+72)
if bL==0{i=u
goto c
}
Fn30369(m,b)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
bN= *_i32(a,uint32(c)+8)
i=bN
c:R=bB+2
if i==0{goto l
}
S=b+92
T=b+108
U=c+16
v=i
m:e=base.I32_ctz(v)
w=U+e<<1
bO=int32(*_u16(a,uint32(w)+128))
bP=int32(*_u16(a,uint32(w)))
if 16<=uint32(e){goto n
}
aw=e
o:z=int32(*_u8(a,uint32(bP)+uint32(_consts[104])))
if R<z{goto p
}
q:A=aw<<4+z
ay= *_i32(a,uint32(b)+68)
ce= *_i32(a,uint32(b)+28)
if ce!=0{goto r
}
aB=2
aC= *_i32(a,uint32(S+ay<<(uint(aB)%32)))
ch= *_i32(a,uint32(aC+A<<(uint(aB)%32)))
ci=int32(*_i8(a,uint32(A+aC)+1024))
Fn30368(m,b,ch,ci)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
s:Fn30368(m,b,bO,z)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
aD=w+2
aE=int32(uint32(int32(uint32(v)>>(uint(e)%32)))>>1)
if aE!=0{U=aD
v=aE
goto m
}
l=aD
t:B= *_i32(a,uint32(c)+12)
if B==0{goto u
}
aF=base.I32_ctz(B)
C=1
aG=aF+(c-l+80)>>(uint(C)%32)
aH=aG
aI=l+aG<<(uint(C)%32)
aJ=int32(uint32(B)>>(uint(aF)%32))
aK=C
v:E=l
f=aK
G=h
g=aH
H=aI
I=aJ
D=E
F=f
n=G
d=g
o=H
aL=I
d:if F==0{goto w
}
cl=int32(*_u16(a,uint32(o)+128))
cm=int32(*_u16(a,uint32(o)))
if d<16{r=d
goto e
}
aN=b+108
cn= *_i32(a,uint32(b)+28)
if cn==0{goto x
}
co= *_i32(a,uint32(b)+68)
aO= *_i32(a,uint32(aN+co<<2))
cp= *_i32(a,uint32(aO)+960)
aP=d-31
if uint32(aP)<=uint32(d){goto y
}
aQ=0
z:aR=aQ+15
*_i32(a,uint32(aO)+960)=cp+int32(uint32(aR)>>4)+1
r=d-aR&2147483632-16
e:O=int32(*_u8(a,uint32(cm)+uint32(_consts[104])))
if R<O{goto A
}
B:P=r<<4+O
bm= *_i32(a,uint32(b)+68)
cO= *_i32(a,uint32(b)+28)
if cO!=0{goto C
}
bp=2
bq= *_i32(a,uint32(b+bm<<(uint(bp)%32)+92))
cR= *_i32(a,uint32(bq+P<<(uint(bp)%32)))
cS=int32(*_i8(a,uint32(P+bq+1024)))
Fn30368(m,b,cR,cS)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
D:Fn30368(m,b,cl,O)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
E=o+2
f=0
G=int32(uint32(aL)>>1)
g=r
D=E
F=f
n=G
d=g
goto d
k:base.Wasm_trap_unreachable()
for{}
a:return 0
l:l=c+16
goto t
n:V= *_i32(a,uint32(b)+68)
bQ= *_i32(a,uint32(b)+28)
if bQ!=0{goto E
}
X= *_i32(a,uint32(S+V<<2))
bS= *_i32(a,uint32(X)+960)
bT= *_i32(a,uint32(b)+44)
x=int32(*_i8(a,uint32(X)+1264))
if x==0{goto F
}
G:bX= *_i32(a,uint32(b)+40)
aa= -1
j=x+bT
ab=int32(int64(bX)|int64(bS&int32(int64(aa<<(uint(x)%32))^int64(aa))<<(uint(24-j)%32)))
if 8<=j{goto H
}
au=ab
av=j
I: *_i32(a,uint32(b)+44)=av
*_i32(a,uint32(b)+40)=au
f:aw=e-16
goto o
E:W= *_i32(a,uint32(T+V<<2))
bR= *_i32(a,uint32(W)+960)
*_i32(a,uint32(W)+960)=bR+1
goto f
F:Y= *_i32(a,uint32(b)+48)
Z= *_i32(a,uint32(Y))
*_i32(a,uint32(Z)+20)=40
bU= *_i32(a,uint32(Z))
m.T0[bU].(func(*base.Module,int32))(m,Y)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
bW= *_i32(a,uint32(b)+28)
if bW!=0{goto f
}
goto G
H:k=ab
y=j
J:ac= *_i32(a,uint32(b)+32)
ad=1
*_i32(a,uint32(b)+32)=ac+ad
bY=int32(uint32(k)>>16)
*_u8(a,uint32(ac))=uint8(bY)
bZ= *_i32(a,uint32(b)+36)
ae=bZ-ad
*_i32(a,uint32(b)+36)=ae
if ae==0{goto K
}
L:aj=16711680
if k&aj!=aj{goto g
}
ak= *_i32(a,uint32(b)+32)
al=1
*_i32(a,uint32(b)+32)=ak+al
b5=0
*_u8(a,uint32(ak))=uint8(b5)
b6= *_i32(a,uint32(b)+36)
am=b6-al
*_i32(a,uint32(b)+36)=am
if am!=0{goto g
}
an= *_i32(a,uint32(b)+48)
ao= *_i32(a,uint32(an)+24)
b7= *_i32(a,uint32(ao)+12)
b8=m.T0[b7].(func(*base.Module,int32)int32)(m,an)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
if b8==0{goto M
}
N:c1= *_i64(a,uint32(ao))
*_i64(a,uint32(b)+32)=c1
g:ar=8
as=y-ar
at=k<<(uint(ar)%32)
if 15<y{k=at
y=as
goto J
}
au=at
av=as
goto I
K:af= *_i32(a,uint32(b)+48)
ag= *_i32(a,uint32(af)+24)
b0= *_i32(a,uint32(ag)+12)
b1=m.T0[b0].(func(*base.Module,int32)int32)(m,af)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
if b1==0{goto O
}
P:c0= *_i64(a,uint32(ag))
*_i64(a,uint32(b)+32)=c0
goto L
O:ah= *_i32(a,uint32(b)+48)
ai= *_i32(a,uint32(ah))
*_i32(a,uint32(ai)+20)=24
b3= *_i32(a,uint32(ai))
m.T0[b3].(func(*base.Module,int32))(m,ah)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
goto P
M:ap= *_i32(a,uint32(b)+48)
aq= *_i32(a,uint32(ap))
*_i32(a,uint32(aq)+20)=24
ca= *_i32(a,uint32(aq))
m.T0[ca].(func(*base.Module,int32))(m,ap)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
goto N
p:ax= *_i32(a,uint32(l0))
*_i32(a,uint32(ax)+20)=6
cc= *_i32(a,uint32(ax))
m.T0[cc].(func(*base.Module,int32))(m,l0)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
goto q
r:az=2
cf= *_i32(a,uint32(T+ay<<(uint(az)%32)))
aA=cf+A<<(uint(az)%32)
cg= *_i32(a,uint32(aA))
*_i32(a,uint32(aA))=cg+1
goto s
u:aH=h
aI=h
aJ=h
aK=0
goto v
Q:if uint32(c+16+Q<<1)<=uint32(D){goto h
}
cV= *_i32(a,uint32(b)+72)
br=cV+1
*_i32(a,uint32(b)+72)=br
if br!=32767{goto h
}
Fn30369(m,b)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
h:cX= *_i32(a,uint32(l0)+24)
c4= *_i64(a,uint32(b)+32)
*_i64(a,uint32(cX))=c4
bs= *_i32(a,uint32(l0)+200)
if bs!=0{goto R
}
S:m.G0=c+304
return 1
w:if n==0{goto Q
}
J=base.I32_ctz(n)
aM=1
f=aM
g=J
H=D+J<<(uint(aM)%32)
I=int32(uint32(n)>>(uint(J)%32))
F=f
d=g
o=H
aL=I
goto d
x:aS=0
K=d
T:aT= *_i32(a,uint32(b)+68)
if aS!=0{goto U
}
aV= *_i32(a,uint32(b+92+aT<<2))
cr= *_i32(a,uint32(aV)+960)
cs= *_i32(a,uint32(b)+44)
L=int32(*_i8(a,uint32(aV)+1264))
if L==0{goto V
}
W:cw= *_i32(a,uint32(b)+40)
aY= -1
p=L+cs
aZ=int32(int64(cw)|int64(cr&int32(int64(aY<<(uint(L)%32))^int64(aY))<<(uint(24-p)%32)))
if 8<=p{goto X
}
bi=aZ
bj=p
Y: *_i32(a,uint32(b)+44)=bj
*_i32(a,uint32(b)+40)=bi
i:bk=K-16
if 31<K{goto Z
}
r=bk
goto e
y:aQ=aP
goto z
U:aU= *_i32(a,uint32(aN+aT<<2))
cq= *_i32(a,uint32(aU)+960)
*_i32(a,uint32(aU)+960)=cq+1
goto i
V:aW= *_i32(a,uint32(b)+48)
aX= *_i32(a,uint32(aW))
*_i32(a,uint32(aX)+20)=40
ct= *_i32(a,uint32(aX))
m.T0[ct].(func(*base.Module,int32))(m,aW)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
cv= *_i32(a,uint32(b)+28)
if cv!=0{goto i
}
goto W
X:q=aZ
N=p
aa:a0= *_i32(a,uint32(b)+32)
a1=1
*_i32(a,uint32(b)+32)=a0+a1
cx=int32(uint32(q)>>16)
*_u8(a,uint32(a0))=uint8(cx)
cy= *_i32(a,uint32(b)+36)
a2=cy-a1
*_i32(a,uint32(b)+36)=a2
if a2==0{goto ab
}
ac:a7=16711680
if q&a7!=a7{goto j
}
a8= *_i32(a,uint32(b)+32)
a9=1
*_i32(a,uint32(b)+32)=a8+a9
cE=0
*_u8(a,uint32(a8))=uint8(cE)
cF= *_i32(a,uint32(b)+36)
ba=cF-a9
*_i32(a,uint32(b)+36)=ba
if ba!=0{goto j
}
bb= *_i32(a,uint32(b)+48)
bc= *_i32(a,uint32(bb)+24)
cG= *_i32(a,uint32(bc)+12)
cH=m.T0[cG].(func(*base.Module,int32)int32)(m,bb)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
if cH==0{goto ad
}
ae:c3= *_i64(a,uint32(bc))
*_i64(a,uint32(b)+32)=c3
j:bf=8
bg=N-bf
bh=q<<(uint(bf)%32)
if 15<N{q=bh
N=bg
goto aa
}
bi=bh
bj=bg
goto Y
ab:a3= *_i32(a,uint32(b)+48)
a4= *_i32(a,uint32(a3)+24)
cz= *_i32(a,uint32(a4)+12)
cA=m.T0[cz].(func(*base.Module,int32)int32)(m,a3)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
if cA==0{goto af
}
ag:c2= *_i64(a,uint32(a4))
*_i64(a,uint32(b)+32)=c2
goto ac
af:a5= *_i32(a,uint32(b)+48)
a6= *_i32(a,uint32(a5))
*_i32(a,uint32(a6)+20)=24
cC= *_i32(a,uint32(a6))
m.T0[cC].(func(*base.Module,int32))(m,a5)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
goto ag
ad:bd= *_i32(a,uint32(b)+48)
be= *_i32(a,uint32(bd))
*_i32(a,uint32(be)+20)=24
cJ= *_i32(a,uint32(be))
m.T0[cJ].(func(*base.Module,int32))(m,bd)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
goto ae
Z:cL= *_i32(a,uint32(b)+28)
aS=cL
K=bk
goto T
A:bl= *_i32(a,uint32(l0))
*_i32(a,uint32(bl)+20)=6
cM= *_i32(a,uint32(bl))
m.T0[cM].(func(*base.Module,int32))(m,l0)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
goto B
C:bn=2
cP= *_i32(a,uint32(b+bm<<(uint(bn)%32)+108))
bo=cP+P<<(uint(bn)%32)
cQ= *_i32(a,uint32(bo))
*_i32(a,uint32(bo))=cQ+1
goto D
R:bt= *_i32(a,uint32(b)+84)
if bt!=0{goto ah
}
cY= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+88)=(cY+1)&7
bu=bs
ai: *_i32(a,uint32(b)+84)=bu-1
goto S
ah:bu=bt
goto ai
}
func Fn31703(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var e,aQ,aR,aS,b,aT,p,aU,aV,N,aW,aX,aY,aZ,a0,a1 int32
var a2,a3,a4,a5,a6,q,O,a7,a8,a9,ba,bb,P,Q,R,bc int32
var S,bd,be,bf,bg,bh,bi,bj,r,T,U,bk,bl,bm,bn,bo int32
var bp,bq,br,V,bs,bt,bu,bv,W,X,Y,bw,s,bx,by,bz int32
var bA,bB,Z,bC,t,bD,bE,bF,bG,bH,aa,ab,ac,bI,u,bJ int32
var bK,bL,bM,bN,ad,bO,v,bP,bQ,bR,bS,bT,ae,af,ag,bU int32
var w,bV,bW,bX,bY,bZ,ah,b0,x,ai,b1,b2,b3,b4,aj,ak int32
var al,b5,g,b6,y,b7,am,b8,b9,ca,cb,cc,cd,ce,cf,cg int32
var ch,an,ci,cj,ck,cl,ao,ap,aq,cm,h,cn,z,co,cp,d int32
var ar,cq,cr,cs,ct,as,A,cu,at,cv,f,cw,au,av,cx,cy int32
var B,cz,cA,cB,cC,cD,cE,aw,ax,cF,cG,C,cH,cI,cJ,ay int32
var az,cK,cL,D,cM,cN,cO,cP,cQ,cR,aA,aB,cS,cT,E,cU int32
var cV int32
var i,F,aC,cW,j,aD,G,k,aE,cX,l,aF,H,c,n,aG float64
var aH,I,aI,aJ,J,aK,aL,K,cY,aM,o,aN,aO,L float64
var aP int64
e=0
aQ=m.G0
aR=m.G4
if aQ-aR<65536{goto q
}
aS=m.G0
b=aS-16
m.G0=b
*_i32(a,uint32(b)+12)=l2
aT= *_i32(a,uint32(l3))
if 0<aT{goto a
}
if 24<=uint32(l1){goto r
}
if l2==0{goto a
}
i=base.F64_convert_i32_s(l2)
switch l1{case 0:goto s
case 1,17:goto t
case 2,19,23:goto d
case 3,4,8:F=float64(6.048e+08)
goto j
case 5,6,7,18,20:goto u
case 9:goto v
case 10,11:goto w
case 12:goto x
case 13:goto y
case 14,21:k=i
goto e
default:}
*_i32(a,uint32(l3))=1
a:m.G0=b+16
return
q:base.Wasm_trap_unreachable()
for{}
r: *_i32(a,uint32(l3))=1
goto a
c:if d==ai{goto a
}
c= *_f64(a,uint32(l0)+128)
ar=bD+bP
cq=Fn31686(m,l0,16,l3)
a=m.M
cr=m.ExcPending
if cr!=0{goto b
}
cs=Fn31686(m,l0,15,l3)
a=m.M
ct=m.ExcPending
if ct!=0{goto b
}
as=cq+cs
if ar==as{goto a
}
A=ar-as
if 0<=A{goto z
}
at=0
cv=base.I32_rem_u_s(at-A,int32(86400000))
f=at-cv
A:if f!=0{goto B
}
C:cD=int32(*_u16(a,uint32(l0)+141))
switch cD&7{case 0:goto D
case 1:goto E
case 2:goto F
default:goto a
}
G: *_i32(a,uint32(l3))=1
goto a
H: *_i32(a,uint32(l3))=1
d=e
goto c
e:an=int32(*_u8(a,uint32(l0)+140))
if an&1==0{goto I
}
h=an
J:aE=float64(1.838821689216e+17)
cX= *_f64(a,uint32(l0)+128)
l=base.F64_add(k,cX)
if base.F64_gt(l,aE)!=0{goto K
}
aF=float64(-1.84303902528e+17)
if base.F64_lt(l,aF)!=0{goto L
}
if 9218868437227405312<uint64(base.I64_reinterpret_f64(l)&9223372036854775807){goto G
}
cn=int32(*_u8(a,uint32(l0)+140))
z=cn
H=l
k: *_f64(a,uint32(l0)+128)=H
co=z&240|9
*_u8(a,uint32(l0)+140)=uint8(co)
base.MemoryFill(m,l0+4,int32(0),int32(120))
cp=2
*_u8(a,uint32(l0)+124)=uint8(cp)
goto a
w:k=base.F64_mul(i,float64(3.6e+06))
goto e
j:V=int32(*_u8(a,uint32(l0)+140))
if V&1==0{goto M
}
s=V
N:if s&2==0{goto O
}
t=s
P:bD= *_i32(a,uint32(l0)+68)
if t&1==0{goto Q
}
u=t
R:if u&2==0{goto S
}
v=u
T:bP= *_i32(a,uint32(l0)+64)
if v&1==0{goto U
}
w=v
V:if w&2==0{goto W
}
x=w
X:ai= *_i32(a,uint32(l0)+88)
if x&1==0{goto Y
}
g=x
Z:aC=float64(1.838821689216e+17)
cW= *_f64(a,uint32(l0)+128)
j=base.F64_add(base.F64_mul(F,i),cW)
if base.F64_gt(j,aC)!=0{goto aa
}
aD=float64(-1.84303902528e+17)
if base.F64_lt(j,aD)!=0{goto ab
}
if 9218868437227405312<uint64(base.I64_reinterpret_f64(j)&9223372036854775807){goto H
}
b6=int32(*_u8(a,uint32(l0)+140))
y=b6
G=j
l: *_f64(a,uint32(l0)+128)=G
b7=y&240|9
*_u8(a,uint32(l0)+140)=uint8(b7)
am=0
base.MemoryFill(m,l0+4,am,int32(120))
b8=2
*_u8(a,uint32(l0)+124)=uint8(b8)
b9= *_i32(a,uint32(l3))
if am<b9{d=e
goto c
}
ca= *_i32(a,uint32(l0))
cb= *_i32(a,uint32(ca)+128)
m.T0[cb].(func(*base.Module,int32,int32))(m,l0,l3)
a=m.M
cc=m.ExcPending
if cc!=0{goto b
}
cd= *_i32(a,uint32(l3))
if 0<cd{d=e
goto c
}
ce=int32(*_u8(a,uint32(l0)+140))
cf=ce|6
*_u8(a,uint32(l0)+140)=uint8(cf)
cg= *_i32(a,uint32(l3))
if 0<cg{d=e
goto c
}
ch= *_i32(a,uint32(l0)+88)
d=ch
goto c
v:F=float64(4.32e+07)
goto j
y:k=base.F64_mul(i,float64(1000))
goto e
x:k=base.F64_mul(i,float64(60000))
goto e
u:F=float64(8.64e+07)
goto j
d:q=int32(*_u8(a,uint32(l0)+140))
O=q|16
*_u8(a,uint32(l0)+140)=uint8(O)
a7= *_i32(a,uint32(l3))
if 0<a7{goto a
}
if q&1==0{goto ac
}
S=O
ad:if S&2==0{goto ae
}
af:r= *_i32(a,uint32(l0+l1<<2)+4)
*_i32(a,uint32(b))=r
T= *_i32(a,uint32(b)+12)
U=r+T
*_i32(a,uint32(b))=U
if base.B2i32(T<0)^base.B2i32(U<r)!=0{goto ag
}
bk= *_i32(a,uint32(b))
Fn31688(m,l0,l1,bk)
a=m.M
bl=m.ExcPending
if bl!=0{goto b
}
bm= *_i32(a,uint32(l0))
bn= *_i32(a,uint32(bm)+204)
m.T0[bn].(func(*base.Module,int32,int32,int32))(m,l0,5,l3)
a=m.M
bo=m.ExcPending
if bo!=0{goto b
}
if q&16!=0{goto a
}
Fn31687(m,l0,l3)
a=m.M
bp=m.ExcPending
if bp!=0{goto b
}
bq=int32(*_u8(a,uint32(l0)+140))
br=bq&239
*_u8(a,uint32(l0)+140)=uint8(br)
goto a
t:a1=Fn31686(m,l0,0,l3)
a=m.M
a2=m.ExcPending
if a2!=0{goto b
}
if a1!=0{goto d
}
a3= *_i32(a,uint32(l0))
a4= *_i32(a,uint32(a3)+132)
a5=m.T0[a4].(func(*base.Module,int32)int32)(m,l0)
a=m.M
a6=m.ExcPending
if a6!=0{goto b
}
if a5==0{goto d
}
aP=base.I64_extend_i32_s(int32(-1))*base.I64_extend_i32_s(l2)
*_u32(a,uint32(b+12))=uint32(aP)
if base.B2i32(uint64(aP-2147483648)<18446744069414584320)==0{goto d
}
*_i32(a,uint32(l3))=1
goto a
s:p=Fn31686(m,l0,0,l3)
a=m.M
aU=m.ExcPending
if aU!=0{goto b
}
*_i32(a,uint32(b))=p
aV= *_i32(a,uint32(l3))
if 0<aV{goto a
}
N=p+l2
*_i32(a,uint32(b))=N
if base.B2i32(l2<0)^base.B2i32(N<p)!=0{goto ah
}
aW= *_i32(a,uint32(b))
Fn31688(m,l0,0,aW)
a=m.M
aX=m.ExcPending
if aX!=0{goto b
}
aY= *_i32(a,uint32(l0))
aZ= *_i32(a,uint32(aY)+204)
m.T0[aZ].(func(*base.Module,int32,int32,int32))(m,l0,0,l3)
a=m.M
a0=m.ExcPending
if a0==0{goto a
}
b:return
ah: *_i32(a,uint32(l3))=1
goto a
ac:a8= *_i32(a,uint32(l0))
a9= *_i32(a,uint32(a8)+124)
m.T0[a9].(func(*base.Module,int32,int32))(m,l0,l3)
a=m.M
ba=m.ExcPending
if ba!=0{goto b
}
bb= *_i32(a,uint32(l3))
if 0<bb{goto a
}
P=int32(*_u8(a,uint32(l0)+140))
if P&20==4{goto ai
}
Q= -12
aj:R=Q&P|1
*_u8(a,uint32(l0)+140)=uint8(R)
bc= *_i32(a,uint32(l3))
if 0<bc{goto a
}
S=R
goto ad
ai:Q= -10
goto aj
ae:bd= *_i32(a,uint32(l0))
be= *_i32(a,uint32(bd)+128)
m.T0[be].(func(*base.Module,int32,int32))(m,l0,l3)
a=m.M
bf=m.ExcPending
if bf!=0{goto b
}
bg= *_i32(a,uint32(l3))
if 0<bg{goto a
}
bh=int32(*_u8(a,uint32(l0)+140))
bi=bh|6
*_u8(a,uint32(l0)+140)=uint8(bi)
bj= *_i32(a,uint32(l3))
if 0<bj{goto a
}
goto af
ag: *_i32(a,uint32(l3))=1
goto a
M:bs= *_i32(a,uint32(l0))
bt= *_i32(a,uint32(bs)+124)
m.T0[bt].(func(*base.Module,int32,int32))(m,l0,l3)
a=m.M
bu=m.ExcPending
if bu!=0{goto b
}
bv= *_i32(a,uint32(l3))
if 0<bv{goto a
}
W=int32(*_u8(a,uint32(l0)+140))
if W&20==4{goto ak
}
X= -12
al:Y=X&W|1
*_u8(a,uint32(l0)+140)=uint8(Y)
bw= *_i32(a,uint32(l3))
if 0<bw{goto a
}
s=Y
goto N
ak:X= -10
goto al
O:bx= *_i32(a,uint32(l0))
by= *_i32(a,uint32(bx)+128)
m.T0[by].(func(*base.Module,int32,int32))(m,l0,l3)
a=m.M
bz=m.ExcPending
if bz!=0{goto b
}
bA= *_i32(a,uint32(l3))
if 0<bA{goto a
}
bB=int32(*_u8(a,uint32(l0)+140))
Z=bB|6
*_u8(a,uint32(l0)+140)=uint8(Z)
bC= *_i32(a,uint32(l3))
if 0<bC{goto a
}
t=Z
goto P
Q:bE= *_i32(a,uint32(l0))
bF= *_i32(a,uint32(bE)+124)
m.T0[bF].(func(*base.Module,int32,int32))(m,l0,l3)
a=m.M
bG=m.ExcPending
if bG!=0{goto b
}
bH= *_i32(a,uint32(l3))
if 0<bH{goto a
}
aa=int32(*_u8(a,uint32(l0)+140))
if aa&20==4{goto am
}
ab= -12
an:ac=ab&aa|1
*_u8(a,uint32(l0)+140)=uint8(ac)
bI= *_i32(a,uint32(l3))
if 0<bI{goto a
}
u=ac
goto R
am:ab= -10
goto an
S:bJ= *_i32(a,uint32(l0))
bK= *_i32(a,uint32(bJ)+128)
m.T0[bK].(func(*base.Module,int32,int32))(m,l0,l3)
a=m.M
bL=m.ExcPending
if bL!=0{goto b
}
bM= *_i32(a,uint32(l3))
if 0<bM{goto a
}
bN=int32(*_u8(a,uint32(l0)+140))
ad=bN|6
*_u8(a,uint32(l0)+140)=uint8(ad)
bO= *_i32(a,uint32(l3))
if 0<bO{goto a
}
v=ad
goto T
U:bQ= *_i32(a,uint32(l0))
bR= *_i32(a,uint32(bQ)+124)
m.T0[bR].(func(*base.Module,int32,int32))(m,l0,l3)
a=m.M
bS=m.ExcPending
if bS!=0{goto b
}
bT= *_i32(a,uint32(l3))
if 0<bT{goto a
}
ae=int32(*_u8(a,uint32(l0)+140))
if ae&20==4{goto ao
}
af= -12
ap:ag=af&ae|1
*_u8(a,uint32(l0)+140)=uint8(ag)
bU= *_i32(a,uint32(l3))
if 0<bU{goto a
}
w=ag
goto V
ao:af= -10
goto ap
W:bV= *_i32(a,uint32(l0))
bW= *_i32(a,uint32(bV)+128)
m.T0[bW].(func(*base.Module,int32,int32))(m,l0,l3)
a=m.M
bX=m.ExcPending
if bX!=0{goto b
}
bY= *_i32(a,uint32(l3))
if 0<bY{goto a
}
bZ=int32(*_u8(a,uint32(l0)+140))
ah=bZ|6
*_u8(a,uint32(l0)+140)=uint8(ah)
b0= *_i32(a,uint32(l3))
if 0<b0{goto a
}
x=ah
goto X
Y:b1= *_i32(a,uint32(l0))
b2= *_i32(a,uint32(b1)+124)
m.T0[b2].(func(*base.Module,int32,int32))(m,l0,l3)
a=m.M
b3=m.ExcPending
if b3!=0{goto b
}
b4= *_i32(a,uint32(l3))
if 0<b4{d=e
goto c
}
aj=int32(*_u8(a,uint32(l0)+140))
if aj&20==4{goto aq
}
ak= -12
ar:al=ak&aj|1
*_u8(a,uint32(l0)+140)=uint8(al)
b5= *_i32(a,uint32(l3))
if 0<b5{d=e
goto c
}
g=al
goto Z
aq:ak= -10
goto ar
aa:if g&16!=0{y=g
G=aC
goto l
}
*_i32(a,uint32(l3))=1
d=e
goto c
ab:if g&16!=0{y=g
G=aD
goto l
}
*_i32(a,uint32(l3))=1
d=e
goto c
I:ci= *_i32(a,uint32(l0))
cj= *_i32(a,uint32(ci)+124)
m.T0[cj].(func(*base.Module,int32,int32))(m,l0,l3)
a=m.M
ck=m.ExcPending
if ck!=0{goto b
}
cl= *_i32(a,uint32(l3))
if 0<cl{goto a
}
ao=int32(*_u8(a,uint32(l0)+140))
if ao&20==4{goto as
}
ap= -12
at:aq=ap&ao|1
*_u8(a,uint32(l0)+140)=uint8(aq)
cm= *_i32(a,uint32(l3))
if 0<cm{goto a
}
h=aq
goto J
as:ap= -10
goto at
K:if h&16!=0{z=h
H=aE
goto k
}
*_i32(a,uint32(l3))=1
goto a
L:if h&16!=0{z=h
H=aF
goto k
}
*_i32(a,uint32(l3))=1
goto a
z:cu=base.I32_rem_u_s(A,int32(86400000))
f=cu
goto A
B:n=base.F64_add(c,base.F64_convert_i32_s(f))
cw= *_i32(a,uint32(l3))
if cw<=0{goto au
}
f:cB=Fn31686(m,l0,21,l3)
a=m.M
cC=m.ExcPending
if cC!=0{goto b
}
if cB==ai{goto a
}
goto C
av: *_i32(a,uint32(l3))=1
goto f
au:aG=float64(1.838821689216e+17)
if base.F64_gt(n,aG)!=0{goto aw
}
aH=float64(-1.84303902528e+17)
if base.F64_lt(n,aH)!=0{goto ax
}
cx=Fn34592(m,n)
a=m.M
if cx!=0{goto av
}
cy=int32(*_u8(a,uint32(l0)+140))
I=n
B=cy
m: *_f64(a,uint32(l0)+128)=I
cz=B&240|9
*_u8(a,uint32(l0)+140)=uint8(cz)
base.MemoryFill(m,l0+4,int32(0),int32(120))
cA=2
*_u8(a,uint32(l0)+124)=uint8(cA)
goto f
aw:au=int32(*_u8(a,uint32(l0)+140))
if au&16!=0{I=aG
B=au
goto m
}
*_i32(a,uint32(l3))=1
goto f
ax:av=int32(*_u8(a,uint32(l0)+140))
if av&16!=0{I=aH
B=av
goto m
}
*_i32(a,uint32(l3))=1
goto f
F:if 0<f{goto ay
}
aM=c
az:cO=Fn31704(m,l0,aM,b,l3)
a=m.M
cP=m.ExcPending
if cP!=0{goto b
}
if cO==0{goto a
}
cQ= *_i32(a,uint32(l3))
if 0<cQ{goto a
}
o= *_f64(a,uint32(b))
cR= *_i32(a,uint32(l3))
if cR<=0{goto aA
}
g:goto a
D:if 0<=f{goto a
}
cJ= *_i32(a,uint32(l3))
if cJ<=0{goto aB
}
h:goto a
E:if f<=0{goto a
}
cE= *_i32(a,uint32(l3))
if cE<=0{goto aC
}
i:goto a
aD: *_i32(a,uint32(l3))=1
goto i
aC:aI=float64(1.838821689216e+17)
if base.F64_gt(c,aI)!=0{goto aE
}
aJ=float64(-1.84303902528e+17)
if base.F64_lt(c,aJ)!=0{goto aF
}
cF=Fn34592(m,c)
a=m.M
if cF!=0{goto aD
}
cG=int32(*_u8(a,uint32(l0)+140))
J=c
C=cG
n: *_f64(a,uint32(l0)+128)=J
cH=C&240|9
*_u8(a,uint32(l0)+140)=uint8(cH)
base.MemoryFill(m,l0+4,int32(0),int32(120))
cI=2
*_u8(a,uint32(l0)+124)=uint8(cI)
goto i
aE:aw=int32(*_u8(a,uint32(l0)+140))
if aw&16!=0{J=aI
C=aw
goto n
}
*_i32(a,uint32(l3))=1
goto i
aF:ax=int32(*_u8(a,uint32(l0)+140))
if ax&16!=0{J=aJ
C=ax
goto n
}
*_i32(a,uint32(l3))=1
goto i
aG: *_i32(a,uint32(l3))=1
goto h
aB:aK=float64(1.838821689216e+17)
if base.F64_gt(c,aK)!=0{goto aH
}
aL=float64(-1.84303902528e+17)
if base.F64_lt(c,aL)!=0{goto aI
}
cK=Fn34592(m,c)
a=m.M
if cK!=0{goto aG
}
cL=int32(*_u8(a,uint32(l0)+140))
K=c
D=cL
o: *_f64(a,uint32(l0)+128)=K
cM=D&240|9
*_u8(a,uint32(l0)+140)=uint8(cM)
base.MemoryFill(m,l0+4,int32(0),int32(120))
cN=2
*_u8(a,uint32(l0)+124)=uint8(cN)
goto h
aH:ay=int32(*_u8(a,uint32(l0)+140))
if ay&16!=0{K=aK
D=ay
goto o
}
*_i32(a,uint32(l3))=1
goto h
aI:az=int32(*_u8(a,uint32(l0)+140))
if az&16!=0{K=aL
D=az
goto o
}
*_i32(a,uint32(l3))=1
goto h
ay:cY= *_f64(a,uint32(l0)+128)
aM=cY
goto az
aJ: *_i32(a,uint32(l3))=1
goto g
aA:aN=float64(1.838821689216e+17)
if base.F64_gt(o,aN)!=0{goto aK
}
aO=float64(-1.84303902528e+17)
if base.F64_lt(o,aO)!=0{goto aL
}
cS=Fn34592(m,o)
a=m.M
if cS!=0{goto aJ
}
cT=int32(*_u8(a,uint32(l0)+140))
L=o
E=cT
p: *_f64(a,uint32(l0)+128)=L
cU=E&240|9
*_u8(a,uint32(l0)+140)=uint8(cU)
base.MemoryFill(m,l0+4,int32(0),int32(120))
cV=2
*_u8(a,uint32(l0)+124)=uint8(cV)
goto g
aK:aA=int32(*_u8(a,uint32(l0)+140))
if aA&16!=0{L=aN
E=aA
goto p
}
*_i32(a,uint32(l3))=1
goto g
aL:aB=int32(*_u8(a,uint32(l0)+140))
if aB&16!=0{L=aO
E=aB
goto p
}
*_i32(a,uint32(l3))=1
goto g
}
func Fn33360(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,cm,cn,i,n,aK,co,aL,cp,cq,cr,cs,ct,cu,J,aM int32
var b,K,cv,aN,cw,cx,cy,cz,cA,cB,L,aO,c,w,N,aP int32
var aQ,cC,cD,O,aR,aS,cE,aT,P,aU,aV,cF,cG,Q,aW,aX int32
var R,S,aY,cH,x,T,U,aZ,o,y,a0,a1,V,a2,z,A int32
var W,a3,B,p,q,a4,a5,X,Y,cI,Z,a6,a7,r,a8,aa int32
var a9,C,cJ,ab,ac,k,ba,cK,D,ad,bb,ae,af,bc,ag,bd int32
var be,cL,l,ah,bf,bg,cM,s,bh,cN,ai,bi,aj,bj,bk,t int32
var u,bl,ak,bm,bn,cO,al,bo,bp,bq,am,E,br,an,bs,cP int32
var F,ao,bt,ap,bu,bv,bw,aq,bx,by,ar,as,bz,bA,G,at int32
var bB,bC,au,bD,av,aw,ax,bE,bF,bG,ay,bH,f,az,bI,bJ int32
var bK,aA,aB,j,v,H,I,bL,bM,aC,aD,bN,aE,bO,bP,e int32
var aF,bQ,bR,bS,g,cQ,bT,cR,bU,cS,bV,bW,cT,bX,cU,bY int32
var bZ,b0,b1,h int32
var aG,b2,b3,b4,b5,b6,b7,aH,b8,aI,b9,ca,cb,cc,cd,ce int64
var aJ,cf,cV,cg,ch,ci,cj,ck,cl int64
_,_=cK,cN
d=0
cm= *_i32(a,uint32(l3))
if d<cm{h=d
goto a
}
cn= *_i32(a,uint32(l2)+20)
i= *_i32(a,uint32(l2)+16)
if i&12!=0{goto r
}
n=0
s:aK=d
e:aG=Fn33062(m,l0,l3)
a=m.M
co=m.ExcPending
if co!=0{goto b
}
b2=int64(uint64(aG)>>32)
aL=base.I32_wrap_i64(b2)
if uint64(aG)<144115192370823168{goto f
}
if uint32(n)<=uint32(aL){goto f
}
b3=aG
t:cp= *_i32(a,uint32(l0)+24)
cq= *_i32(a,uint32(l0)+360)
*_i64(a,uint32(cp+cq<<3-8))=b3& -4294967296
b4=Fn33062(m,l0,l3)
a=m.M
cr=m.ExcPending
if cr!=0{goto b
}
b5=int64(uint64(b4)>>32)
if b5==0{goto g
}
aH=b4
b8=b5
u:J=base.I32_wrap_i64(b8)
aM=1
if uint64(aH)<144115192370823168{b=J
K=aM
goto c
}
if uint32(J)<uint32(n){b3=aH
goto t
}
b=J
K=aM
c:aI=Fn33062(m,l1,l3)
a=m.M
cv=m.ExcPending
if cv!=0{goto b
}
b9=int64(uint64(aI)>>32)
aN=base.I32_wrap_i64(b9)
if uint64(aI)<144115192370823168{goto h
}
if uint32(n)<=uint32(aN){goto h
}
ca=aI
v:cw= *_i32(a,uint32(l1)+24)
cx= *_i32(a,uint32(l1)+360)
*_i64(a,uint32(cw+cx<<3-8))=ca& -4294967296
cb=Fn33062(m,l1,l3)
a=m.M
cy=m.ExcPending
if cy!=0{goto b
}
cc=int64(uint64(cb)>>32)
if cc==0{goto i
}
aJ=cb
cf=cc
w:L=base.I32_wrap_i64(cf)
aO=1
if uint64(aJ)<144115192370823168{c=L
w=aO
goto j
}
if uint32(L)<uint32(n){ca=aJ
goto v
}
c=L
w=aO
j:if c!=b{goto x
}
if b!=1{aK=w
goto e
}
cH= *_i32(a,uint32(l3))
if 0<cH{h=d
goto a
}
x=i>>12
if x<=0{goto k
}
T= *_i32(a,uint32(l1)+24)
U= *_i32(a,uint32(l0)+24)
if i&2048!=0{goto y
}
bb=0
ae=bb
af=bb
bc=d
z:ag=U+af<<3
bd=af
A:be=bd+1
cL= *_i32(a,uint32(ag))
l=int32(uint32(cL)>>16)
if l==0{ag=ag+8
bd=be
goto A
}
ah=T+ae<<3
bf=ae
B:bg=bf+1
cM= *_i32(a,uint32(ah))
s=int32(uint32(cM)>>16)
if s==0{ah=ah+8
bf=bg
goto B
}
if uint32(l)<uint32(s){goto C
}
bh=1
D:cN=base.B2i32(s==l)
if s==l{goto E
}
ai=bh
F:if l==256{goto G
}
bi=0
H:if s==l{goto I
}
aj=1
J:if aj==0{ae=bg
af=be
bc=ai
goto z
}
if aj!=16{h=ai
goto a
}
k:if i&1024!=0{goto K
}
L:G=0
if x<2{h=G
goto a
}
if i&1536==512{goto M
}
at=16191
N:bB= *_i32(a,uint32(l1)+24)
bC= *_i32(a,uint32(l0)+24)
au=0
bD=au
av=au
aw=au
O:ax=bC+av<<3
bE=bD
bF=av
P:bG=bF+1
ay= *_i32(a,uint32(ax))
bH=bE|ay
f=at&ay
if f==0{ax=ax+8
bE=bH
bF=bG
goto P
}
az=bB+aw<<3
bI=bH
bJ=aw
Q:bK=bJ+1
aA= *_i32(a,uint32(az))
aB=bI|aA
j=at&aA
if j==0{az=az+8
bI=aB
bJ=bK
goto Q
}
if f!=j{goto R
}
if f!=256{bD=aB
av=bG
aw=bK
goto O
}
if x==2{h=G
goto a
}
if w|aB&192==0{h=G
goto a
}
bM=0
aC=bM
aD=bM
S:bN=aC
aE=bC+aC<<3
T:ck= *_i64(a,uint32(aE))
bO=bN+1
bP=base.I32_wrap_i64(ck)
if uint32(bP&65535)<257{goto U
}
e=bP| -193
V:if e==0{bN=bO
aE=aE+8
goto T
}
aF=bB+aD<<3
bQ=aD
W:cl= *_i64(a,uint32(aF))
bR=bQ+1
bS=base.I32_wrap_i64(cl)
if uint32(bS&65535)<257{goto X
}
g=bS| -193
Y:if g==0{aF=aF+8
bQ=bR
goto W
}
if e!=g{goto Z
}
if e!=1{aC=bO
aD=bR
goto S
}
h=G
a:return h
r:n=cn+1
goto s
b:return 0
f:if b2==0{goto e
}
b=aL
K=aK
goto c
g:cs= *_i32(a,uint32(l0)+24)
ct= *_i32(a,uint32(l0)+360)
*_i64(a,uint32(cs+ct<<3-8))=0
b6=Fn33062(m,l0,l3)
a=m.M
cu=m.ExcPending
if cu!=0{goto b
}
b7=int64(uint64(b6)>>32)
if b7==0{goto g
}
aH=b6
b8=b7
goto u
h:if b9==0{goto c
}
c=aN
w=K
goto j
i:cz= *_i32(a,uint32(l1)+24)
cA= *_i32(a,uint32(l1)+360)
*_i64(a,uint32(cz+cA<<3-8))=0
cd=Fn33062(m,l1,l3)
a=m.M
cB=m.ExcPending
if cB!=0{goto b
}
ce=int64(uint64(cd)>>32)
if ce==0{goto i
}
aJ=cd
cf=ce
goto w
x:N= *_i32(a,uint32(l2)+24)
if N==0{R=c
S=b
goto l
}
aP=int32(*_u8(a,uint32(N+int32(uint32(b)>>24))))
aQ=0
if base.B2i32(aP==aQ)&base.B2i32(b!=1)==aQ{goto aa
}
cC= *_i32(a,uint32(l2)+28)
if uint32(b)<uint32(cC){goto ab
}
aS=b
ac:cE= *_i32(a,uint32(l2)+24)
aT=cE
P=aS
ad:aU=int32(*_u8(a,uint32(aT+int32(uint32(c)>>24))))
aV=0
if base.B2i32(aU==aV)&base.B2i32(2<=uint32(c))==aV{goto ae
}
cF= *_i32(a,uint32(l2)+28)
if uint32(c)<uint32(cF){goto af
}
aX=c
ag:R=aX
S=P
l:if uint32(S)<uint32(R){goto ah
}
aY=1
ai:return aY
aa:aT=N
P=b&16777215|aP<<24
goto ad
ab:cD= *_i32(a,uint32(l2)+32)
O=cD
aj:aR= *_i32(a,uint32(O))
if uint32(aR)<=uint32(b|65535){O=O+4
goto aj
}
aS=aR<<24+b
goto ac
ae:R=c&16777215|aU<<24
S=P
goto l
af:cG= *_i32(a,uint32(l2)+32)
Q=cG
ak:aW= *_i32(a,uint32(Q))
if uint32(aW)<=uint32(c|65535){Q=Q+4
goto ak
}
aX=aW<<24+c
goto ag
ah:aY= -1
goto ai
y:aZ=8
o=d
y=d
a0=d
a1=d
al:V=U+y<<3
a2=a1
am:z=a2+1
cV= *_i64(a,uint32(V))
if uint64(cV-144115192370823168)<18302628885633695744{V=V+8
a2=z
goto am
}
A=T+o<<3
W=o
m:a3=A+8
B=W+1
cg= *_i64(a,uint32(A))
ch=int64(uint64(cg)>>32)
if 144115192370823167<uint64(cg){A=a3
W=B
goto m
}
if ch==0{A=a3
W=B
goto m
}
p=z-1
q=B-1
a4=a0
an:if p<=y{goto ao
}
a5=p
X=U-aZ+p<<3
ap:Y=a5-1
cI= *_i32(a,uint32(X))
Z=int32(uint32(cI)>>16)
if Z!=0{goto aq
}
if y<Y{a5=Y
X=X-8
goto ap
}
aq:if Z!=0{goto ar
}
a6=28
as:a7=Y
r=Z
a8=a6
at:if q<=o{ac=q
k=0
goto n
}
aa=T-aZ+q<<3
a9=q
au:C=a9-1
cJ= *_i32(a,uint32(aa))
ab=int32(uint32(cJ)>>16)
if ab!=0{ac=C
k=ab
goto n
}
if o<C{aa=aa-8
a9=C
goto au
}
ac=C
k=ab
n:if uint32(r)<uint32(k){goto av
}
ba=1
aw:cK=base.B2i32(r==k)
if r==k{goto ax
}
D=ba
ay:if r==k{goto az
}
ad=1
aA:if ad==0{p=a7
q=ac
a4=D
goto an
}
if ad!=28{h=D
goto a
}
if ch!=1{o=B
y=z
a0=D
a1=z
goto al
}
goto k
ao:a7=p
r=0
a8=28
goto at
ar:a6=0
goto as
av:ba= -1
goto aw
ax:D=a4
goto ay
az:ad=a8
goto aA
C:bh= -1
goto D
E:ai=bc
goto F
G:bi=16
goto H
I:aj=bi
goto J
K:bj= *_i32(a,uint32(l0)+24)
bk=0
t=bk
u=bk
aB:if x!=0{goto aC
}
am=t
E=bj+t<<3
o:br=E+8
an=am+1
ci= *_i64(a,uint32(E))
bs=base.I32_wrap_i64(ci)
if uint64(ci)<4294967296{am=an
E=br
goto o
}
if bs==0{am=an
E=br
goto o
}
cP= *_i32(a,uint32(l1)+24)
F=cP+u<<3
ao=u
p:bt=F+8
ap=ao+1
cj= *_i64(a,uint32(F))
bu=base.I32_wrap_i64(cj)
if uint64(cj)<4294967296{F=bt
ao=ap
goto p
}
if bu==0{F=bt
ao=ap
goto p
}
bv=an
bw=ap
aq=bs
bx=bu
aD:by=49152
ar=aq&by
as=bx&by
if ar!=as{goto aE
}
if aq&-65536!=16777216{t=bv
u=bw
goto aB
}
goto L
aC:bl=t
ak=bj+t<<3
aF:bm=bl+1
bn= *_i32(a,uint32(ak))
if uint32(bn)<65536{bl=bm
ak=ak+8
goto aF
}
cO= *_i32(a,uint32(l1)+24)
al=cO+u<<3
bo=u
aG:bp=bo+1
bq= *_i32(a,uint32(al))
if uint32(bq)<65536{al=al+8
bo=bp
goto aG
}
bv=bm
bw=bp
aq=bn
bx=bq
goto aD
aE:if i&256==0{goto aH
}
if uint32(ar)<uint32(as){goto aI
}
bA= -1
aJ:return bA
aH:if uint32(ar)<uint32(as){goto aK
}
bz=1
aL:return bz
aK:bz= -1
goto aL
aI:bA=1
goto aJ
M:at=65343
goto N
R:if i&1792!=768{H=f
I=j
goto d
}
if uint32(f)<257{v=f
goto q
}
if 65536<=uint32(ay){goto aM
}
v=f+16384
q:if uint32(j)<257{H=v
I=j
goto d
}
if 65536<=uint32(aA){goto aN
}
H=v
I=j+16384
d:if uint32(H)<uint32(I){goto aO
}
bL=1
aP:return bL
aM:v=f^49152
goto q
aN:H=v
I=j^49152
goto d
aO:bL= -1
goto aP
U:e=base.I32_wrap_i64(int64(uint64(ck)>>32))
goto V
X:g=base.I32_wrap_i64(int64(uint64(cl)>>32))
goto Y
Z:cQ= *_i32(a,uint32(l2)+24)
if cQ!=0{goto aQ
}
bZ=e
b0=g
aR:if uint32(bZ)<uint32(b0){goto aS
}
b1=1
aT:return b1
aQ:bT=0
cR= *_i32(a,uint32(l2)+24)
bU=int32(*_u8(a,uint32(cR+int32(uint32(e)>>24))))
if base.B2i32(bU==bT)&base.B2i32(2<=uint32(e))==bT{goto aU
}
cS=Fn33149(m,l2,e)
a=m.M
bV=cS
aV:bW=0
cT= *_i32(a,uint32(l2)+24)
bX=int32(*_u8(a,uint32(cT+int32(uint32(g)>>24))))
if base.B2i32(bX==bW)&base.B2i32(2<=uint32(g))==bW{goto aW
}
cU=Fn33149(m,l2,g)
a=m.M
bY=cU
aX:bZ=bV
b0=bY
goto aR
aU:bV=e&16777215|bU<<24
goto aV
aW:bY=g&16777215|bX<<24
goto aX
aS:b1= -1
goto aT
}
func Fn37085(m*base.Module,l0 int32){a:=m.M
var bf,bg,bh,bi,i,D,j,bj,E,F,k,G,bk,H,g,I int32
var J,bl,bm,K,bn,bo,bp,bq,L,br,N,l,O,bs,P,n int32
var Q,bt,R,o,S,bu,T,p,U,bv,V,q,W,bw,X,r int32
var Y,bx,Z,s,aa,by,ab,t,ac,bz,ad,bA,ae,b,af,ag int32
var bB,bC,ah,bD,bE,ai,bF,bG,aj,bH,bI,ak,bJ,bK,al,bL int32
var bM,am,bN,bO,an,bP,bQ,ao,bR,bS,ap,bT,bU,aq,bV,bW int32
var bX,bY,ar,e,as,at,bZ,b0,au,b1,b2,av,b3,b4,aw,b5 int32
var b6,b7,b8,ax,b9,ay,ca,az,aA,d,aB,cb,aC,cc,aD,cd int32
var aE,ce,aF,aG,cf,cg,u,ch,ci,aH,f,aI,cj,ck,cl,cm int32
var cn,co,aJ,cp,cq,cr,aK,cs,aL,ct,aM,cu,aN,cv,aO,cw int32
var cx,aP,cy,cz,aQ,cA,cB,aR,cC,cD,aS,cE,cF,aT,cG,cH int32
var aU,cI,cJ,aV,cK,cL,aW,c,v,aX,cM,w,aY,cN,cO,aZ int32
var x,y,a0,a1,a2,cP,cQ,cR,z,a3,A,a4,a5,a6,cS,cT int32
var cU,h,a7,B,a8,cV,cW,a9,cX,ba,cY,cZ,c0,c1,bb,C int32
var bc,c2,bd,c3,c4,c5,be,c6,c7,c8,c9 int32
bf=m.G0
bg=m.G4
if bf-bg<65536{goto i
}
bh=m.G0
m.G0=bh-32
if l0!=0{goto j
}
k:c9=m.G0
m.G0=c9+32
return
i:base.Wasm_trap_unreachable()
for{}
j:bi= *_i32(a,uint32(l0))
if bi!=0{goto b
}
i= *_i32(a,uint32(l0)+16)
if i==0{goto b
}
if i==0{goto b
}
D= *_i32(a,uint32(i)+12)
if D==0{goto b
}
j=D
l:bj= *_i32(a,uint32(j)+4)
if bj==1{goto b
}
E= *_i32(a,uint32(j)+24)
if E!=0{j=E
goto l
}
b:F= *_i32(a,uint32(l0)+92)
if F!=0{goto m
}
n:H= *_i32(a,uint32(l0)+88)
if H!=0{goto o
}
p:L= *_i32(a,uint32(l0)+40)
if L!=0{goto q
}
r:N= *_i32(a,uint32(l0)+44)
if N!=0{goto s
}
t:P= *_i32(a,uint32(l0)+48)
if P!=0{goto u
}
v:R= *_i32(a,uint32(l0)+52)
if R!=0{goto w
}
x:T= *_i32(a,uint32(l0)+56)
if T!=0{goto y
}
z:V= *_i32(a,uint32(l0)+60)
if V!=0{goto A
}
B:X= *_i32(a,uint32(l0)+64)
if X!=0{goto C
}
D:Z= *_i32(a,uint32(l0)+68)
if Z!=0{goto E
}
F:ab= *_i32(a,uint32(l0)+72)
if ab!=0{goto G
}
H:ad= *_i32(a,uint32(l0)+216)
if ad!=0{goto I
}
J:ae= *_i32(a,uint32(l0)+116)
if ae!=0{goto K
}
L:ar= *_i32(a,uint32(l0)+36)
if ar!=0{goto M
}
N:ax= *_i32(a,uint32(l0)+80)
if ax!=0{goto O
}
P: *_i32(a,uint32(l0)+80)=0
ay= *_i32(a,uint32(l0)+76)
if ay!=0{goto Q
}
R:az=0
*_i32(a,uint32(l0)+76)=az
if l0==az{goto d
}
aA= *_i32(a,uint32(l0)+140)
if aA==0{goto d
}
d=aA
S:aB= *_i32(a,uint32(d))
cb= *_i32(a,uint32(d)+4)
if cb==22{goto T
}
aC= *_i32(a,uint32(d)+168)
if aC!=0{goto U
}
V:aD= *_i32(a,uint32(d)+160)
if aD!=0{goto W
}
X:aE= *_i32(a,uint32(d)+164)
if aE!=0{goto Y
}
Z:aF=27899024
aG= *_i32(a,uint32(d)+172)
if aG==0{u=aF
goto e
}
cf= *(*int32)(unsafe.Add(a,_consts[34]))
m.T0[cf].(func(*base.Module,int32))(m,aG)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
u=aF
e:ch= *_i32(a,uint32(u))
m.T0[ch].(func(*base.Module,int32))(m,d)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
if aB!=0{d=aB
goto S
}
d:if l0==0{goto f
}
aH= *_i32(a,uint32(l0)+12)
if aH==0{goto f
}
f=aH
aa:aI= *_i32(a,uint32(f))
Fn37158(m,f)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
ck= *_i32(a,uint32(f)+4)
if ck==0{goto ab
}
ac:cn= *(*int32)(unsafe.Add(a,_consts[34]))
m.T0[cn].(func(*base.Module,int32))(m,f)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
if aI!=0{f=aI
goto aa
}
f:if l0==0{goto g
}
aJ= *_i32(a,uint32(l0)+172)
if aJ==0{goto g
}
Fn15180(m,aJ,23496,l0)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
cq= *_i32(a,uint32(l0)+172)
Fn15165(m,cq,23495)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
*_i32(a,uint32(l0)+172)=0
g:aK= *_i32(a,uint32(l0)+32)
if aK!=0{goto ad
}
ae:aL= *_i32(a,uint32(l0)+28)
if aL!=0{goto af
}
ag:aM= *_i32(a,uint32(l0)+20)
if aM!=0{goto ah
}
ai:aN= *_i32(a,uint32(l0)+84)
if aN!=0{goto aj
}
ak:aO= *_i32(a,uint32(l0)+156)
if aO!=0{goto al
}
am:aP= *_i32(a,uint32(l0)+96)
if aP!=0{goto an
}
ao:aQ= *_i32(a,uint32(l0)+100)
if aQ!=0{goto ap
}
aq:aR= *_i32(a,uint32(l0)+104)
if aR!=0{goto ar
}
as:aS= *_i32(a,uint32(l0)+108)
if aS!=0{goto at
}
au:aT= *_i32(a,uint32(l0)+124)
if aT!=0{goto av
}
aw:aU= *_i32(a,uint32(l0)+128)
if aU!=0{goto ax
}
ay:aV= *_i32(a,uint32(l0)+136)
if aV!=0{goto az
}
aA:aW= *_i32(a,uint32(l0)+188)
if aW!=0{goto aB
}
aC:bb= *_i32(a,uint32(l0)+8)
if bb!=0{goto aD
}
aE:bd= *_i32(a,uint32(l0)+16)
if bd!=0{goto aF
}
aG:c4= *_i32(a,uint32(l0)+184)
Fn15097(m,c4)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
be= *_i32(a,uint32(l0)+220)
if be!=0{goto aH
}
h:base.MemoryFill(m,l0,int32(255),int32(232))
c7= *(*int32)(unsafe.Add(a,_consts[34]))
m.T0[c7].(func(*base.Module,int32))(m,l0)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
goto k
m:k=F
aI:G= *_i32(a,uint32(k))
Fn37154(m,k)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if G!=0{k=G
goto aI
}
goto n
a:return
o:g=H
aJ:I= *_i32(a,uint32(g))
J= *_i32(a,uint32(g)+4)
if J!=0{goto aK
}
aL:K= *_i32(a,uint32(g)+8)
if K!=0{goto aM
}
aN:bp= *(*int32)(unsafe.Add(a,_consts[34]))
m.T0[bp].(func(*base.Module,int32))(m,g)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if I!=0{g=I
goto aJ
}
goto p
aK:bl= *(*int32)(unsafe.Add(a,_consts[34]))
m.T0[bl].(func(*base.Module,int32))(m,J)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
goto aL
aM:bn= *(*int32)(unsafe.Add(a,_consts[34]))
m.T0[bn].(func(*base.Module,int32))(m,K)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
goto aN
q:Fn15165(m,L,23490)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
goto r
s:l=N
aO:O= *_i32(a,uint32(l))
Fn37119(m,l)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
if O!=0{l=O
goto aO
}
goto t
u:n=P
aP:Q= *_i32(a,uint32(n))
Fn37119(m,n)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if Q!=0{n=Q
goto aP
}
goto v
w:o=R
aQ:S= *_i32(a,uint32(o))
Fn37119(m,o)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
if S!=0{o=S
goto aQ
}
goto x
y:p=T
aR:U= *_i32(a,uint32(p))
Fn37119(m,p)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
if U!=0{p=U
goto aR
}
goto z
A:q=V
aS:W= *_i32(a,uint32(q))
Fn37119(m,q)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
if W!=0{q=W
goto aS
}
goto B
C:r=X
aT:Y= *_i32(a,uint32(r))
Fn37119(m,r)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
if Y!=0{r=Y
goto aT
}
goto D
E:s=Z
aU:aa= *_i32(a,uint32(s))
Fn37119(m,s)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
if aa!=0{s=aa
goto aU
}
goto F
G:t=ab
aV:ac= *_i32(a,uint32(t))
Fn37119(m,t)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
if ac!=0{t=ac
goto aV
}
goto H
I:Fn15165(m,ad,0)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
goto J
K:b=ae
aW:af= *_i32(a,uint32(b))
ag= *_i32(a,uint32(b)+8)
if ag!=0{goto aX
}
aY:ah= *_i32(a,uint32(b)+12)
if ah!=0{goto aZ
}
a0:ai= *_i32(a,uint32(b)+28)
if ai!=0{goto a1
}
a2:aj= *_i32(a,uint32(b)+32)
if aj!=0{goto a3
}
a4:ak= *_i32(a,uint32(b)+36)
if ak!=0{goto a5
}
a6:al= *_i32(a,uint32(b)+40)
if al!=0{goto a7
}
a8:am= *_i32(a,uint32(b)+44)
if am!=0{goto a9
}
ba:an= *_i32(a,uint32(b)+16)
if an!=0{goto bb
}
bc:ao= *_i32(a,uint32(b)+20)
if ao!=0{goto bd
}
be:ap= *_i32(a,uint32(b)+24)
if ap!=0{goto bf
}
bg:aq= *_i32(a,uint32(b)+4)
if aq!=0{goto bh
}
bi:bX= *(*int32)(unsafe.Add(a,_consts[34]))
m.T0[bX].(func(*base.Module,int32))(m,b)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
if af!=0{b=af
goto aW
}
goto L
aX:bB= *(*int32)(unsafe.Add(a,_consts[34]))
m.T0[bB].(func(*base.Module,int32))(m,ag)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
goto aY
aZ:bD= *(*int32)(unsafe.Add(a,_consts[34]))
m.T0[bD].(func(*base.Module,int32))(m,ah)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
goto a0
a1:bF= *(*int32)(unsafe.Add(a,_consts[34]))
m.T0[bF].(func(*base.Module,int32))(m,ai)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
goto a2
a3:bH= *(*int32)(unsafe.Add(a,_consts[34]))
m.T0[bH].(func(*base.Module,int32))(m,aj)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
goto a4
a5:bJ= *(*int32)(unsafe.Add(a,_consts[34]))
m.T0[bJ].(func(*base.Module,int32))(m,ak)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
goto a6
a7:bL= *(*int32)(unsafe.Add(a,_consts[34]))
m.T0[bL].(func(*base.Module,int32))(m,al)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
goto a8
a9:bN= *(*int32)(unsafe.Add(a,_consts[34]))
m.T0[bN].(func(*base.Module,int32))(m,am)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
goto ba
bb:bP= *(*int32)(unsafe.Add(a,_consts[34]))
m.T0[bP].(func(*base.Module,int32))(m,an)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
goto bc
bd:bR= *(*int32)(unsafe.Add(a,_consts[34]))
m.T0[bR].(func(*base.Module,int32))(m,ao)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
goto be
bf:bT= *(*int32)(unsafe.Add(a,_consts[34]))
m.T0[bT].(func(*base.Module,int32))(m,ap)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
goto bg
bh:bV= *(*int32)(unsafe.Add(a,_consts[34]))
m.T0[bV].(func(*base.Module,int32))(m,aq)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
goto bi
M:e=ar
bj:as= *_i32(a,uint32(e))
at= *_i32(a,uint32(e)+8)
if at!=0{goto bk
}
bl:au= *_i32(a,uint32(e)+44)
if au!=0{goto bm
}
bn:av= *_i32(a,uint32(e)+68)
if av!=0{goto bo
}
bp:aw= *_i32(a,uint32(e)+72)
if aw!=0{goto bq
}
br:base.MemoryFill(m,e,int32(255),int32(80))
b7= *(*int32)(unsafe.Add(a,_consts[34]))
m.T0[b7].(func(*base.Module,int32))(m,e)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
if as!=0{e=as
goto bj
}
goto N
bk:bZ= *(*int32)(unsafe.Add(a,_consts[34]))
m.T0[bZ].(func(*base.Module,int32))(m,at)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
goto bl
bm:b1= *(*int32)(unsafe.Add(a,_consts[34]))
m.T0[b1].(func(*base.Module,int32))(m,au)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
goto bn
bo:b3= *(*int32)(unsafe.Add(a,_consts[34]))
m.T0[b3].(func(*base.Module,int32))(m,av)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
goto bp
bq:b5= *(*int32)(unsafe.Add(a,_consts[34]))
m.T0[b5].(func(*base.Module,int32))(m,aw)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
goto br
O:Fn15165(m,ax,23505)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
goto P
Q:Fn15165(m,ay,0)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
goto R
T:u=d+16
goto e
U:Fn16141(m,aC)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
goto V
W:Fn37118(m,aD)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
goto X
Y:Fn37118(m,aE)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
goto Z
ab:cl= *_i32(a,uint32(f)+8)
Fn15366(m,cl)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
goto ac
ad:Fn37144(m,aK)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
goto ae
af:Fn15165(m,aL,0)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
goto ag
ah:Fn15165(m,aM,0)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
goto ai
aj:Fn15165(m,aN,0)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
goto ak
al:cw= *(*int32)(unsafe.Add(a,_consts[34]))
m.T0[cw].(func(*base.Module,int32))(m,aO)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
goto am
an:cy= *(*int32)(unsafe.Add(a,_consts[34]))
m.T0[cy].(func(*base.Module,int32))(m,aP)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
goto ao
ap:cA= *(*int32)(unsafe.Add(a,_consts[34]))
m.T0[cA].(func(*base.Module,int32))(m,aQ)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
goto aq
ar:cC= *(*int32)(unsafe.Add(a,_consts[34]))
m.T0[cC].(func(*base.Module,int32))(m,aR)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
goto as
at:cE= *(*int32)(unsafe.Add(a,_consts[34]))
m.T0[cE].(func(*base.Module,int32))(m,aS)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
goto au
av:cG= *(*int32)(unsafe.Add(a,_consts[34]))
m.T0[cG].(func(*base.Module,int32))(m,aT)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
goto aw
ax:cI= *(*int32)(unsafe.Add(a,_consts[34]))
m.T0[cI].(func(*base.Module,int32))(m,aU)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
goto ay
az:cK= *(*int32)(unsafe.Add(a,_consts[34]))
m.T0[cK].(func(*base.Module,int32))(m,aV)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
goto aA
aB:c=aW
bs:v= *_i32(a,uint32(c)+4)
aX= *_i32(a,uint32(c))
cM= *_i32(a,uint32(c)+12)
if cM!=1{goto bt
}
if v<=0{goto c
}
A=c+24
a4=0
a5=v
bu:a6= *_i32(a,uint32(A))
if a6!=0{goto bv
}
h=a5
bw:a7=a4+2
if a7<h{A=A+8
a4=a7
a5=h
goto bu
}
if h<2{goto c
}
B=c+28
a8=1
bx:cV= *_i32(a,uint32(B))
Fn16141(m,cV)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
a9=a8+2
cX= *_i32(a,uint32(c)+4)
if a9<cX{B=B+8
a8=a9
goto bx
}
c:ba= *_i32(a,uint32(c)+16)
if ba!=0{goto by
}
bz:c0= *(*int32)(unsafe.Add(a,_consts[34]))
m.T0[c0].(func(*base.Module,int32))(m,c)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
if aX!=0{c=aX
goto bs
}
goto aC
bt:if v<=0{goto c
}
w=c+24
aY=0
bA:cN= *_i32(a,uint32(w))
Fn16141(m,cN)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
aZ=aY+2
x= *_i32(a,uint32(c)+4)
if aZ<x{w=w+8
aY=aZ
goto bA
}
if x<2{goto c
}
y=c+28
a0=1
a1=x
bB:a2= *_i32(a,uint32(y))
if a2!=0{goto bC
}
z=a1
bD:a3=a0+2
if a3<z{y=y+8
a0=a3
a1=z
goto bB
}
goto c
bC:cP= *(*int32)(unsafe.Add(a,_consts[34]))
m.T0[cP].(func(*base.Module,int32))(m,a2)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
cR= *_i32(a,uint32(c)+4)
z=cR
goto bD
bv:cS= *(*int32)(unsafe.Add(a,_consts[34]))
m.T0[cS].(func(*base.Module,int32))(m,a6)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
cU= *_i32(a,uint32(c)+4)
h=cU
goto bw
by:cY= *(*int32)(unsafe.Add(a,_consts[34]))
m.T0[cY].(func(*base.Module,int32))(m,ba)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
goto bz
aD:C=bb
bE:bc= *_i32(a,uint32(C)+4)
Fn37085(m,C)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
if bc!=0{C=bc
goto bE
}
goto aE
aF:Fn15366(m,bd)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
goto aG
aH:Fn16180(m,be)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
goto h
goto h
}
func Fn37129(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var bd,be,c,bf,af,I,J,ag,bg,ah,d,e,bh,ai,bi,aj int32
var K,L,ak,bj,al,f,g,bk,am,bl,an,N,O,ao,bm,ap int32
var h,aq,bn,ar,P,Q,as,bo,at,i,au,bp,av,R,S,aw int32
var bq,ax,j,ay,br,az,T,U,aA,bs,aB,k,aC,bt,l,bu int32
var n,bv,aD,V,o,aE,aF,bw,p,bx,aG,aH,by,bz,aI,bA int32
var bB,aJ,W,q,aK,aL,bC,r,bD,bE,aM,bF,bG,aN,X,s int32
var aO,aP,bH,t,bI,bJ,aQ,bK,bL,aR,Y,u,aS,aT,aU,bM int32
var Z,bN,bO,bP,v,bQ,aV,w,bR,bS,bT,aW,aX,bU,bV,bW int32
var x,bX,bY,bZ,aY,aa,ab,aZ,a0,b0,a1,a2,b,b1,b2,b3 int32
var y,b4,a3,z,b5,b6,b7,A,b8,a4,a5,b9,ca,cb,B,cc int32
var a6,C,cd,ce,cf,cg,ch,ci,cj,ck,D,cl,cm,cn,E,co int32
var cp,cq,a7,ac,ad,a8,a9,cr,ba,bb,ae,cs,ct,cu,F,cv int32
var bc,G,cw,cx,cy,cz,cA,cB,H,cC,cD,cE int32
_,_,_,_,_,_,_=by,bA,bF,bK,bV,cj,cA
bd= *_i32(a,uint32(l0)+8)
be=int32(*_u8(a,uint32(bd)))
if be!=40{goto v
}
if l2==0{goto h
}
af=9021539
if l1==af{goto w
}
if l1==0{goto x
}
I=l1
J=af
y:ag=int32(*_u8(a,uint32(I)))
bg=int32(*_u8(a,uint32(J)))
if ag!=bg{goto z
}
ah=1
if ag!=0{I=I+ah
J=J+ah
goto y
}
d=1
b:if d!=0{goto A
}
aj=8418371
if l1==aj{goto B
}
if l1==0{goto C
}
K=l1
L=aj
D:ak=int32(*_u8(a,uint32(K)))
bj=int32(*_u8(a,uint32(L)))
if ak!=bj{goto E
}
al=1
if ak!=0{K=K+al
L=L+al
goto D
}
f=1
c:if f==0{goto h
}
if l4!=0{goto F
}
am= *_i32(a,uint32(l0)+8)
bl=int32(*_u8(a,uint32(am)))
if bl==0{goto G
}
aY=0
H:aa=aY
ab=am
i:if aa==0{goto I
}
b0=int32(*_u8(a,uint32(ab)))
a1=b0-9
if int32(1)<<(uint(a1)%32)&8388627!=0{goto J
}
a2=0
K:if a2!=0{goto L
}
b=Fn37135(m,l0)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
b2= *_i32(a,uint32(l0)+24)
if b2==0{goto M
}
D=0
Fn37099(m,D,D,D,9765187,D)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
cm= *(*int32)(unsafe.Add(a,_consts[34]))
m.T0[cm].(func(*base.Module,int32))(m,b)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
return
v:c=0
Fn37099(m,c,c,c,9765475,c)
a=m.M
bf=m.ExcPending
if bf==0{*_i32(a,uint32(l0)+24)=1
return
}
a:return
j:ac=a7
ad=ai
k:if ac==0{goto N
}
cr=int32(*_u8(a,uint32(ad)))
ba=cr-9
if int32(1)<<(uint(ba)%32)&8388627!=0{goto O
}
bb=0
P:if bb!=0{goto Q
}
ae=Fn37135(m,l0)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
ct= *_i32(a,uint32(l0)+24)
if ct==0{goto R
}
H=0
Fn37099(m,H,H,H,9765187,H)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
cD= *(*int32)(unsafe.Add(a,_consts[34]))
m.T0[cD].(func(*base.Module,int32))(m,ae)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
return
l:Y=aR
u=aq
m:if Y==0{goto S
}
aU=0
bM=int32(*_u8(a,uint32(u)))
switch bM-9{case 0,1,4,23:goto T
default:case 32:aW=aU
aX=u
goto n
}
Z=Fn37135(m,l0)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
bO= *_i32(a,uint32(l0)+24)
if bO!=0{goto U
}
bP= *_i32(a,uint32(l0)+8)
v=bP
V:bQ=int32(*_u8(a,uint32(v)))
switch bQ-9{case 0,1,4,23:goto W
default:case 32:aW=Z
aX=v
goto n
}
w=0
Fn37099(m,w,w,w,9765437,w)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
*_i32(a,uint32(l0)+24)=1
bS= *(*int32)(unsafe.Add(a,_consts[34]))
m.T0[bS].(func(*base.Module,int32))(m,Z)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
return
o:X=aN
s=au
p:if X==0{goto X
}
bH=int32(*_u8(a,uint32(s)))
switch bH-9{case 0,1,4,23:goto Y
default:case 32:goto Z
}
t=0
Fn37099(m,t,t,t,9765437,t)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
*_i32(a,uint32(l0)+24)=1
return
q:W=aJ
q=ay
r:if W==0{goto aa
}
bC=int32(*_u8(a,uint32(q)))
switch bC-9{case 0,1,4,23:goto ab
default:case 32:goto ac
}
r=0
Fn37099(m,r,r,r,9765437,r)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
*_i32(a,uint32(l0)+24)=1
return
s:V=aD
o=aC
t:if V==0{goto ad
}
bw=int32(*_u8(a,uint32(o)))
switch bw-9{case 0,1,4,23:goto ae
default:case 32:goto af
}
p=0
Fn37099(m,p,p,p,9765437,p)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
*_i32(a,uint32(l0)+24)=1
return
ag:aD=1
goto s
ah:aJ=1
goto q
ai:aN=1
goto o
aj:aR=1
goto l
G:aY=1
goto H
ak:a7=1
goto j
h:an=8719974
if l1==an{goto al
}
if l1==0{goto am
}
N=l1
O=an
an:ao=int32(*_u8(a,uint32(N)))
bm=int32(*_u8(a,uint32(O)))
if ao!=bm{goto ao
}
ap=1
if ao!=0{N=N+ap
O=O+ap
goto an
}
h=1
d:if h!=0{goto ap
}
ar=8451051
if l1==ar{goto aq
}
if l1==0{goto ar
}
P=l1
Q=ar
as:as=int32(*_u8(a,uint32(P)))
bo=int32(*_u8(a,uint32(Q)))
if as!=bo{goto at
}
at=1
if as!=0{P=P+at
Q=Q+at
goto as
}
i=1
e:if i!=0{goto au
}
av=8489593
if l1==av{goto av
}
if l1==0{goto aw
}
R=l1
S=av
ax:aw=int32(*_u8(a,uint32(R)))
bq=int32(*_u8(a,uint32(S)))
if aw!=bq{goto ay
}
ax=1
if aw!=0{R=R+ax
S=S+ax
goto ax
}
j=1
f:if j!=0{goto az
}
az=8969035
if l1==az{goto aA
}
if l1==0{goto aB
}
T=l1
U=az
aC:aA=int32(*_u8(a,uint32(T)))
bs=int32(*_u8(a,uint32(U)))
if aA!=bs{goto aD
}
aB=1
if aA!=0{T=T+aB
U=U+aB
goto aC
}
k=1
g:if k!=0{goto aE
}
if l2!=0{goto aF
}
n=0
Fn37099(m,n,n,n,9760491,n)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
*_i32(a,uint32(l0)+24)=1
return
w:d=1
goto b
x:d=0
goto b
z:d=0
goto b
A:if l4!=0{goto aG
}
ai= *_i32(a,uint32(l0)+8)
bi=int32(*_u8(a,uint32(ai)))
if bi==0{goto ak
}
a7=0
goto j
aG:e=0
Fn37099(m,e,e,e,9765098,e)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
*_i32(a,uint32(l0)+24)=1
return
B:f=1
goto c
C:f=0
goto c
E:f=0
goto c
F:g=0
Fn37099(m,g,g,g,9765098,g)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
*_i32(a,uint32(l0)+24)=1
return
al:h=1
goto d
am:h=0
goto d
ao:h=0
goto d
ap:aq= *_i32(a,uint32(l0)+8)
bn=int32(*_u8(a,uint32(aq)))
if bn==0{goto aj
}
aR=0
goto l
aq:i=1
goto e
ar:i=0
goto e
at:i=0
goto e
au:au= *_i32(a,uint32(l0)+8)
bp=int32(*_u8(a,uint32(au)))
if bp==0{goto ai
}
aN=0
goto o
av:j=1
goto f
aw:j=0
goto f
ay:j=0
goto f
az:ay= *_i32(a,uint32(l0)+8)
br=int32(*_u8(a,uint32(ay)))
if br==0{goto ah
}
aJ=0
goto q
aA:k=1
goto g
aB:k=0
goto g
aD:k=0
goto g
aE:aC= *_i32(a,uint32(l0)+8)
bt=int32(*_u8(a,uint32(aC)))
if bt==0{goto ag
}
aD=0
goto s
aF:l=0
Fn37099(m,l,l,l,9760427,l)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
*_i32(a,uint32(l0)+24)=1
return
ad:aE=1
aF=o+aE
*_i32(a,uint32(l0)+8)=aF
V=aE
o=aF
goto t
ae:V=0
goto t
af: *_i32(a,uint32(l0)+8)=o+1
aG= *_i32(a,uint32(l0)+28)
if l4==2{goto aH
}
aI=0
bA=Fn37127(m,l0,aG,13,aI,aI,l3)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
return
aH:aH=0
by=Fn37127(m,l0,aG,3,aH,aH,l3)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
return
aa:aK=1
aL=q+aK
*_i32(a,uint32(l0)+8)=aL
W=aK
q=aL
goto r
ab:W=0
goto r
ac: *_i32(a,uint32(l0)+8)=q+1
bE= *_i32(a,uint32(l0)+28)
aM=0
bF=Fn37127(m,l0,bE,11,aM,aM,l3)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
return
X:aO=1
aP=s+aO
*_i32(a,uint32(l0)+8)=aP
X=aO
s=aP
goto p
Y:X=0
goto p
Z: *_i32(a,uint32(l0)+8)=s+1
bJ= *_i32(a,uint32(l0)+28)
aQ=0
bK=Fn37127(m,l0,bJ,12,aQ,aQ,l3)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
return
S:aS=1
aT=u+aS
*_i32(a,uint32(l0)+8)=aT
Y=aS
u=aT
goto m
T:Y=aU
goto m
U:x=0
Fn37099(m,x,x,x,9765187,x)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
bY= *(*int32)(unsafe.Add(a,_consts[34]))
m.T0[bY].(func(*base.Module,int32))(m,Z)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
return
n: *_i32(a,uint32(l0)+8)=aX+1
bU= *_i32(a,uint32(l0)+28)
bV=Fn37127(m,l0,bU,10,aW,0,l3)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
return
W:aV=v+1
*_i32(a,uint32(l0)+8)=aV
v=aV
goto V
I:aZ=1
a0=ab+aZ
*_i32(a,uint32(l0)+8)=a0
aa=aZ
ab=a0
goto i
J:a2=base.B2i32(uint32(a1)<=23)
goto K
L:aa=0
goto i
aI:E=0
Fn37099(m,E,E,E,9765187,E)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
cp= *(*int32)(unsafe.Add(a,_consts[34]))
m.T0[cp].(func(*base.Module,int32))(m,b)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
return
M:b3= *_i32(a,uint32(l0)+8)
y=b3
aJ:b4=int32(*_u8(a,uint32(y)))
switch b4-9{case 0,1,4,23:goto aK
default:case 35:goto aL
}
z=0
Fn37099(m,z,z,z,9765399,z)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
b6= *(*int32)(unsafe.Add(a,_consts[34]))
m.T0[b6].(func(*base.Module,int32))(m,b)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
*_i32(a,uint32(l0)+24)=1
return
aL:A=y+1
aM: *_i32(a,uint32(l0)+8)=A
b8=int32(*_u8(a,uint32(A)))
a4=b8-9
if 23<uint32(a4){goto u
}
if int32(1)<<(uint(a4)%32)&8388627==0{goto u
}
A=A+1
goto aM
aK:a3=y+1
*_i32(a,uint32(l0)+8)=a3
y=a3
goto aJ
aN:a5=Fn37135(m,l0)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
ca= *_i32(a,uint32(l0)+24)
if ca!=0{goto aI
}
cb= *_i32(a,uint32(l0)+8)
B=cb
aO:cc=int32(*_u8(a,uint32(B)))
switch cc-9{case 0,1,4,23:goto aP
default:case 32:goto aQ
}
C=0
Fn37099(m,C,C,C,9765437,C)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
ce= *(*int32)(unsafe.Add(a,_consts[34]))
m.T0[ce].(func(*base.Module,int32))(m,b)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
cg= *(*int32)(unsafe.Add(a,_consts[34]))
m.T0[cg].(func(*base.Module,int32))(m,a5)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
*_i32(a,uint32(l0)+24)=1
return
u:goto aN
aQ: *_i32(a,uint32(l0)+8)=B+1
ci= *_i32(a,uint32(l0)+28)
cj=Fn37127(m,l0,ci,7,b,a5,l3)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
return
aP:a6=B+1
*_i32(a,uint32(l0)+8)=a6
B=a6
goto aO
N:a8=1
a9=ad+a8
*_i32(a,uint32(l0)+8)=a9
ac=a8
ad=a9
goto k
O:bb=base.B2i32(uint32(ba)<=23)
goto P
Q:ac=0
goto k
R:cu= *_i32(a,uint32(l0)+8)
F=cu
aR:cv=int32(*_u8(a,uint32(F)))
switch cv-9{case 0,1,4,23:goto aS
default:case 32:goto aT
}
G=0
Fn37099(m,G,G,G,9765437,G)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
cx= *(*int32)(unsafe.Add(a,_consts[34]))
m.T0[cx].(func(*base.Module,int32))(m,ae)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
*_i32(a,uint32(l0)+24)=1
return
aT: *_i32(a,uint32(l0)+8)=F+1
cz= *_i32(a,uint32(l0)+28)
cA=Fn37127(m,l0,cz,6,ae,0,l3)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
return
aS:bc=F+1
*_i32(a,uint32(l0)+8)=bc
F=bc
goto aR
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
