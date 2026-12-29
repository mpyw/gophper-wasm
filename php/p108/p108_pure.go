//go:build !arm64 && !amd64

package p108
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p107"
"unsafe"
)
func Fn697(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int64,l6 int64){a:=m.M
var h,a8,b,o,al,a9,ba,C,bb,v,bc,bd,be,f,am,D int32
var E,S,w,an,ao,ap,bf,p,d,aq,bg,bh,bi,bj,ar,bk int32
var bl,e,T,bm,U,as,bn,bo,at,c,k,l,bp,V,bq,br int32
var bs,F,bt,bu,bv,bw,bx,q,G,H,au,by,av,i,g,bz int32
var bA,W,aw,bB,bC,ax,bD,bE,bF,bG,ay,bH,I,X,az,bI int32
var bJ,bK,bL,bM,aA,aB,aC,bN,bO,bP,bQ,bR,bS,bT,bU,bV int32
var bW,bX,J,Y,aD,K,bY,aE,aF,r,x,bZ,aG,b0,b1,b2 int32
var b3,L,b4,aH,Z,b5,b6,b7,b8,aI,aa,b9,ca,ab,y,z int32
var cb,aJ,cc,cd,ce,N,A,aK,cf,aL,aM,cg,ch,ci,cj,ck int32
var cl,cm,cn,co,aN,j,s,cp,cq,cr,O,cs,aO,ac,ct,ad int32
var aP,cu,aQ,aR,ae,cv,cw,cx,cy,cz,n,cA,cB,af,aS,cC int32
var cD,aT,cE,cF,cG,cH,ag,aU,aV,aW,P,B,t,cI,cJ,Q int32
var aX,ah,cK,aY,cL,cM,cN,aZ,cO,cP,cQ,cR,a0,a1,ai,a2 int32
var cS,cT,cU,cV,a3,cW,cX,cY,cZ,c0,c1,a4 int32
var a5,aj,u,a6,a7,ak,R int64
_,_,_,_,_,_,_,_,_=bR,b6,cd,ci,cm,cM,cQ,cU,cY
h=0
a8=m.G0
b=a8-32
m.G0=b
o= *_i32(a,uint32(l1)+16)
if l3==h{f=h
goto l
}
al=Fn13254(m)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ba=int32(*_u8(a,uint32(l3)+8))
if ba!=10{goto y
}
C= *_i32(a,uint32(l3))
bb= *_i32(a,uint32(C)+24)
if bb!=0{goto z
}
v=C+8
A:Fn13804(m,v)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
*_i32(a,uint32(v)+8)=775
*_i32(a,uint32(v))=al
f=v
l:if l5==0{u=0
D=h
E=l4
goto m
}
a5=l5&512
am=base.I32_wrap_i64(l5)&256
aj=l5&255
if aj==0{u=a5
D=am
E=l4
goto m
}
if l4&base.B2i32(2<uint64(aj))!=0{goto n
}
if l4==0{goto n
}
u=a5
D=am
E=base.I32_wrap_i64(aj)
m:if l6<0{goto B
}
a6=4026531840
if uint64(a6)<=uint64(l6){goto C
}
a7=l6
D:S=base.I32_wrap_i64(a7)
E:if uint32(S)<=uint32(o){w=S
goto o
}
*(*int32)(unsafe.Add(a,_consts[0]))=1
*_i32(a,uint32(l2)+8)=2
b:m.G0=b+32
return
a:return
z:bd=Fn11622(m,C,al)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if bd== -1{goto b
}
f=C+8
goto l
y:v=l3
goto A
p:if l4==0{c=h
goto e
}
if f==0{c=h
goto e
}
if E!=1{c=h
goto e
}
T=Fn11465(m,d,4,0)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if d==0{c=T
goto e
}
U=T
as=d
F:bn=Fn13254(m)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
*_i32(a,uint32(U))=bn
at=as-1
if at!=0{U=U+4
as=at
goto F
}
c=T
e:k=l1+20
l=e+56
bp=int32(*_u8(a,uint32(l0)+22))
if bp&8==0{F=1073741824
goto h
}
V=0
bq=int32(*_u8(a,uint32(l1)+5))
if bq&2==V{F=V
goto h
}
br= *_i32(a,uint32(l1)+16)
if br!=w{goto G
}
H:F=1073741824
h:bt= *_i32(a,uint32(l0))
bu= *(*int32)(unsafe.Add(a,_consts[1]))
bv=Fn675(m,bt,k,o,w,F,e,bu)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
bx= *(*int32)(unsafe.Add(a,_consts[2]))
if bx!=0{n=h
goto c
}
q=bv
G=h
H=h
I:if q<0{goto J
}
if q==0{goto K
}
av=q
L:ak=base.I64_extend_i32_s(G)
i=av
g=H
M:R=ak+1
if f==0{j=g
goto f
}
bz= *_i32(a,uint32(l)+4)
bA= *_i32(a,uint32(l))
if uint32(bz)<uint32(bA){goto N
}
if l4!=0{goto O
}
bU= *_i32(a,uint32(f))
bV= *_i32(a,uint32(e)+20)
bW=Fn700(m,bU,k,l,p,d,i,bV,l5)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
if bW!= -1{aO=g
goto q
}
n=g
c:cA= *(*int32)(unsafe.Add(a,_consts[3]))
if cA!=e{goto P
}
Q:if c!=0{goto R
}
S:if n!=0{goto T
}
U:if f==0{goto b
}
cG= *_i32(a,uint32(f))
Fn13316(m,cG)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
goto b
n:Fn11511(m,4,8494728,0)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
goto b
o:an= *_i32(a,uint32(l0)+16)
if f==0{p=h
goto i
}
ao= *_i32(a,uint32(l0)+12)
if ao==0{p=h
goto i
}
ap=Fn698(m,ao,l0)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if ap!=0{p=ap
goto i
}
*_i32(a,uint32(l2)+8)=2
goto b
B:if uint64(base.I64_extend_i32_u(o))<uint64(0-l6){w=h
goto o
}
S=o+base.I32_wrap_i64(l6)
goto E
C:a7=a6
goto D
i:d=an+1
*(*int32)(unsafe.Add(a,_consts[0]))=0
aq=int32(*(*uint8)(unsafe.Add(a,_consts[4])))
if aq!=0{goto V
}
if!(32<uint32(d)){bg=1
*(*uint8)(unsafe.Add(a,_consts[4]))=uint8(bg)
bh= *(*int32)(unsafe.Add(a,_consts[3]))
e=bh
goto p
}
V:bi= *_i32(a,uint32(l0))
bj= *(*int32)(unsafe.Add(a,_consts[5]))
ar=Fn672(m,bi,bj)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if ar!=0{e=ar
goto p
}
*(*int32)(unsafe.Add(a,_consts[0]))=1
*_i32(a,uint32(l2)+8)=2
goto b
G:bs=int32(*_i8(a,uint32(k+w)))
if bs< -64{F=V
goto h
}
goto H
d:cI= *(*int32)(unsafe.Add(a,_consts[3]))
if cI!=e{goto W
}
X: *(*uint8)(unsafe.Add(a,_consts[4]))=uint8(aq)
if c==0{goto r
}
if p!=0{goto Y
}
if d==0{goto j
}
ai=c
a2=d
Z: *_i32(a,uint32(b)+8)=775
cS= *_i32(a,uint32(ai))
*_i32(a,uint32(b))=cS
cT= *_i32(a,uint32(f))
cU=Fn13302(m,cT,b)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
a3=a2-1
if a3!=0{ai=ai+4
a2=a3
goto Z
}
j:Fn11415(m,c)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
if t==0{goto r
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=t
cX= *_i32(a,uint32(f))
cY=Fn13293(m,cX,9266863,4,b)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
r:c0= *(*int32)(unsafe.Add(a,_consts[0]))
if c0==0{goto aa
}
*_i32(a,uint32(l2)+8)=2
goto b
s:switch ag+53{case 0:goto ab
default:case 6:P=2
goto k
case 17:goto ac
}
if uint32(ag+23)<21{goto ad
}
aW=1
ae:P=aW
k: *(*int32)(unsafe.Add(a,_consts[0]))=P
B=aU
t=aV
goto d
J:if q== -1{B=G
t=H
goto d
}
ag=q
aU=G
aV=H
goto s
af:n=j
goto c
K:au=0
Fn10898(m,au,8,8575773,au)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
av=d
goto L
t:if l4==0{B=ae
t=j
goto d
}
cv= *_i32(a,uint32(l0))
cw= *(*int32)(unsafe.Add(a,_consts[1]))
cx=Fn675(m,cv,k,o,aR,1073741824,e,cw)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
cz= *(*int32)(unsafe.Add(a,_consts[2]))
if cz==0{q=cx
G=ae
H=j
goto I
}
goto af
ag:aR=s
ae=base.I32_wrap_i64(R)
goto t
ah:ac=base.I32_wrap_i64(R)
if O!= -1{ag=O
aU=ac
aV=j
goto s
}
if uint32(o)<=uint32(s){B=ac
t=j
goto d
}
ct=int32(*_u8(a,uint32(l0)+22))
if ct&8!=0{goto ai
}
aQ=1
aj:aR=s+aQ
ae=ac
goto t
ak:B=base.I32_wrap_i64(R)
t=aO
goto d
q:goto ak
f:s= *_i32(a,uint32(l)+4)
cp= *_i32(a,uint32(l))
if s!=cp{goto ag
}
cq= *_i32(a,uint32(l0))
cr= *(*int32)(unsafe.Add(a,_consts[1]))
O=Fn675(m,cq,k,o,s,-1073741816,e,cr)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
if O<0{goto ah
}
if l4!=0{ak=R
i=O
g=j
goto M
}
aO=j
goto q
N:if c!=0{goto al
}
am:if g!=0{goto an
}
ao:bF= *(*int32)(unsafe.Add(a,_consts[3]))
if bF!=e{goto ap
}
aq:ay=0
Fn10898(m,ay,2,9058415,ay)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
*_i32(a,uint32(l2)+8)=2
goto b
al:if d!=0{goto ar
}
as:Fn11415(m,c)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
goto am
ar:W=c
aw=d
at:bB= *_i32(a,uint32(W))
Fn13315(m,bB)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
ax=aw-1
if ax!=0{W=W+4
aw=ax
goto at
}
goto as
an:Fn13315(m,g)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
goto ao
ap:Fn673(m,e)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
goto aq
g:aa= *_i32(a,uint32(e)+20)
if aa!=0{goto au
}
N=g
av:if uint32(d)<=uint32(i){j=N
goto f
}
A=c+i<<2
aK=an+1-i
aw:if D!=0{goto ax
}
if u!=0{goto ay
}
*_i32(a,uint32(b)+8)=6
ck= *(*int32)(unsafe.Add(a,_consts[6]))
*_i32(a,uint32(b))=ck
cl= *_i32(a,uint32(A))
cm=Fn13302(m,cl,b)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
u:co= *(*int32)(unsafe.Add(a,_consts[2]))
if co!=0{n=N
goto c
}
aN=aK-1
if aN!=0{A=A+4
aK=aN
goto aw
}
j=N
goto f
az:J=l
Y=c
aD=i
aA:K= *_i32(a,uint32(J))
if K== -1{goto aB
}
aE=K+k
aF= *_i32(a,uint32(J+4))
r=aF-K
if 2<=uint32(r){goto aC
}
if K==aF{goto aD
}
b2=int32(*_u8(a,uint32(aE)))
b3= *_i32(a,uint32(b2<<2)+uint32(_consts[7]))
L=b3
v: *_i32(a,uint32(b))=L
b4=int32(*_u8(a,uint32(L)+4))
if b4&64!=0{goto aE
}
aH=262
aF:Z=aH
w: *_i32(a,uint32(b)+8)=Z
b5= *_i32(a,uint32(Y))
b6=Fn13302(m,b5,b)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
b8= *(*int32)(unsafe.Add(a,_consts[2]))
if b8!=0{n=g
goto c
}
aI=aD-1
if aI!=0{J=J+8
Y=Y+4
aD=aI
goto aA
}
goto g
O:if E==1{goto aG
}
aB= *_i32(a,uint32(e)+20)
aC=Fn13257(m,i+base.B2i32(aB!=0))
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
*_i32(a,uint32(b)+24)=775
*_i32(a,uint32(b)+16)=aC
bO=Fn700(m,aC,k,l,p,d,i,aB,l5)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
if bO!= -1{goto aH
}
Fn13803(m,b+16)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
n=g
goto c
aG:if D!=0{goto aI
}
if i!=0{goto az
}
goto g
aI:if i==0{goto g
}
I=l
X=c
az=i
aJ:bI= *_i32(a,uint32(X))
bJ= *_i32(a,uint32(I))
bK= *_i32(a,uint32(I+4))
Fn699(m,bI,k,bJ,bK,0,u)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
bM= *(*int32)(unsafe.Add(a,_consts[2]))
if bM!=0{n=g
goto c
}
aA=az-1
if aA!=0{I=I+8
X=X+4
az=aA
goto aJ
}
goto g
aH:bQ= *_i32(a,uint32(f))
bR=Fn13302(m,bQ,b+16)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
j=g
goto f
aB:if u!=0{Z=1
goto w
}
bY= *(*int32)(unsafe.Add(a,_consts[6]))
*_i32(a,uint32(b))=bY
Z=6
goto w
aC:x=Fn11465(m,r,1,24)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
*_i32(a,uint32(x)+16)=r
*_i64(a,uint32(x)+8)=0
*_i64(a,uint32(x))=94489280513
aG=x+20
if r!=0{goto aK
}
aL:b0=0
*_u8(a,uint32(r+aG))=uint8(b0)
L=x
goto v
aK:base.MemoryCopy(m,aG,aE,r)
goto aL
aD:b1= *(*int32)(unsafe.Add(a,_consts[6]))
L=b1
goto v
aE:aH=6
goto aF
au:if g==0{goto aM
}
ab=g
aN:y=Fn37997(m,aa)
a=m.M
z=Fn11462(m,(y+28)&-8)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
*_i32(a,uint32(z)+16)=y
*_i64(a,uint32(z)+8)=0
*_i64(a,uint32(z))=94489280513
aJ=z+20
if y!=0{goto aO
}
aP:cc=0
*_u8(a,uint32(y+aJ))=uint8(cc)
*_i32(a,uint32(b)+8)=262
*_i32(a,uint32(b))=z
cd=Fn13300(m,ab,ak,b)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
N=ab
goto av
aM:b9=Fn13254(m)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
ab=b9
goto aN
aO:base.MemoryCopy(m,aJ,aa,y)
goto aP
ax:cf= *_i32(a,uint32(A))
aL=0
aM= -1
Fn699(m,cf,aL,aM,aM,aL,u)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
goto u
ay: *_i32(a,uint32(b)+8)=1
ch= *_i32(a,uint32(A))
ci=Fn13302(m,ch,b)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
goto u
ai:ad=0
aQ:aP=ad+1
cu=int32(*_i8(a,uint32(ad+(s+(l1+21)))))
if cu< -64{ad=aP
goto aQ
}
aQ=aP
goto aj
P:Fn673(m,e)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
goto Q
R:if d!=0{goto aR
}
aS:Fn11415(m,c)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
goto S
aR:af=c
aS=d
aT:cC= *_i32(a,uint32(af))
Fn13315(m,cC)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
aT=aS-1
if aT!=0{af=af+4
aS=aT
goto aT
}
goto aS
T:Fn13315(m,n)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
goto U
ac:P=5
goto k
ab:P=3
goto k
ad:aW=4
goto ae
W:Fn673(m,e)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
goto X
Y:if d==0{goto j
}
Q=c
aX=d
ah=p
aU: *_i32(a,uint32(b)+8)=775
cK= *_i32(a,uint32(Q))
*_i32(a,uint32(b))=cK
aY= *_i32(a,uint32(ah))
if aY!=0{goto aV
}
aW:cP= *_i32(a,uint32(f))
cQ=Fn13302(m,cP,b)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
a0=4
a1=aX-1
if a1!=0{Q=Q+a0
aX=a1
ah=ah+a0
goto aU
}
goto j
aV:cL= *_i32(a,uint32(f))
cM=Fn13286(m,cL,aY,b)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
aZ= *_i32(a,uint32(Q))
cO= *_i32(a,uint32(aZ))
*_i32(a,uint32(aZ))=cO+1
goto aW
aa:c1=int32(*_u8(a,uint32(l0)+22))
if c1&8==0{goto x
}
a4= *_i32(a,uint32(l1)+4)
if a4&64|w!=0{goto x
}
*_i32(a,uint32(l1)+4)=a4|512
x: *_i32(a,uint32(l2)+8)=4
*_i64(a,uint32(l2))=base.I64_extend_i32_s(B)
goto b
}
func Fn4562(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var al,I,x,y,am,an,ao,ap,aq,ar,J,bB,bC,as,at,bD int32
var K,au,av,aw,d,c,L,b,g,f,ax,bE,ay,bF,z,az int32
var N,aA,aB,aC,aD,v,A,B,bG,bH,aE,p,q,bI,bJ,bK int32
var bL,aF,w,aG,aH,aI,aJ,e,bM,aK,O,aL,aM,aN,bN,bO int32
var bP,h,i,aO,aP,aQ,bQ,C,D,aR,aS,aT,aU,aV,aW,P int32
var bR,bS,aX,aY,Q,R,aZ,S,a0,T,U,a1,a2,a3,a4,V int32
var W,a5,X,a6,Y,Z,a7,a8,a9,ba,aa,ab,bb,ac,bc,ad int32
var ae,bd,E,af,ag,bT,F,G,be,bf,bg,bh,bi,bj,ah,bU int32
var bV,bk,bl,bm,bn,bo,l,k,j,bp,bq,bW,ai,br,aj,bs int32
var bt,bu,bv,bw,bx,ak,bX,bY,by,bz,bA,H,r,s,t,u int32
var n,o int32
al= *_i32(a,uint32(l2)+8)
I=l1+base.B2i32(al!=0)
x= *_i32(a,uint32(l2)+4)
y= *_i32(a,uint32(l2))
if uint32(x-y)<uint32(I){goto q
}
K=al
au=x
av=y
r:if K!=0{goto s
}
aw=0
t:d=l0
c=l1
L=aw
b=K
g=au
f=av
k:if L==0{goto u
}
if uint32(b)<=1119{z=b<<1+22603168
goto i
}
if uint32(b+-8192)<=4351{z=b<<1+22589024
goto i
}
if uint32(b-19968)<=20991{z=b<<1+22574176
goto i
}
ay= *(*int32)(unsafe.Add(a,_consts[8]))
if uint32(b)<uint32(ay){goto l
}
bF= *(*int32)(unsafe.Add(a,_consts[9]))
if uint32(bF)<=uint32(b){goto l
}
z=(b-ay)<<1+22656096
i:az=int32(*_u16(a,uint32(z)))
if az==0{goto m
}
v=az
n:if b!=0{goto v
}
e=v
a:if base.B2i32(b!=35)&base.B2i32(9<uint32(b-48))==0{goto w
}
if uint32(b-127464)<=18{goto x
}
switch b-169{case 0:l=d
k=c
j=36181
goto f
default:case 5:goto y
}
if uint32(b-8194)<=4759{goto z
}
if uint32(b-126980)<=1724{goto A
}
if 1565<uint32(b-1042477){goto g
}
ba=b-983040
aa=13
ab=0
B:bb=aa+ab
ac=int32(uint32(bb)>>1)
bc=int32(*_u16(a,uint32(bb&-2)+uint32(_consts[10])))
if ba<bc{goto C
}
if uint32(ba)<=uint32(bc){goto D
}
ad=aa
ae=ac+1
E:if ae<=ad{aa=ad
ab=ae
goto B
}
g:if e!=0{goto F
}
bd=b
G:if bd!=0{goto H
}
E=e
af=d
ag=c
I:if uint32(E)<=255{goto J
}
l=af
k=ag
j=E
f:bp=int32(uint32(j)>>8)&255
if uint32(bp)<95{goto K
}
bq=177
L:bW=int32(uint32(bp+511)>>1)+bq
ai=j&255
if j&256!=0{goto M
}
br=ai+126
N:aj=k+2
if uint32(g-f)<uint32(aj){goto O
}
bA=g
H=f
P: *_u8(a,uint32(H)+1)=uint8(br)
*_u8(a,uint32(H))=uint8(bW)
r=l
s=k
t=bA
u=H+2
h:d=r
c=s
L=0
g=t
f=u
goto k
d: *_i32(a,uint32(l2)+4)=n
*_i32(a,uint32(l2))=o
return
q:am= *_i32(a,uint32(l2)+24)
an=1
ao=x-am-20
ap=int32(uint32(ao)>>(uint(an)%32))
if uint32(I)<uint32(ap){goto Q
}
aq=I
R:ar=aq+ao
J=Fn11479(m,am,an,ar,21)
a=m.M
bB=m.ExcPending
if bB!=0{goto e
}
if J==0{n=x
o=y
goto d
}
bC= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=J
as=20
at=J+as
bD= *_i32(a,uint32(l2)+8)
K=bD
au=ar+at
av=at+(y-bC)-as
goto r
Q:aq=ap
goto R
e:return
S:aw=1
goto t
s: *_i32(a,uint32(l2)+8)=0
goto S
T: *_i32(a,uint32(l2)+8)=b
n=g
o=f
goto d
u:if c==0{n=g
o=f
goto d
}
ax=1
bE= *_i32(a,uint32(d))
d=d+4
c=c-ax
L=ax
b=bE
goto k
v:if 4294934400<uint32(v-32896){e=v
goto a
}
A=22656560
B=1
U:bG=int32(*_u16(a,uint32(A)))
if bG==b{goto V
}
bH=int32(*_u16(a,uint32(A+2)))
if b==bH{aJ=B
goto o
}
aE=B+2
if aE!=95{A=A+4
B=aE
goto U
}
p=22657088
q=3
W:bI=int32(*_u16(a,uint32(p)))
if bI==b{goto X
}
bJ=int32(*_u16(a,uint32(p+2)))
if b==bJ{goto Y
}
bK=int32(*_u16(a,uint32(p+4)))
if bK!=b{goto Z
}
w=q-1
j:aG=65535
aH=94
aI=base.I32_div_u_s(w&aG,aH)
e=(w-aI*aH+aI<<8+31009)&aG
goto a
aa:e=8780
goto a
ab:e=8562
goto a
ac:e=8561
goto a
ad:e=8514
goto a
ae:e=8512
goto a
m:aD=0
if b<=65339{goto af
}
switch b-65504{case 0:goto ac
case 1:goto ab
case 2:goto aa
default:}
if b==65340{goto ae
}
v=aD
goto n
l:N=b-57344
if 1879<uint32(N){goto m
}
aA=65535
aB=94
aC=base.I32_div_u_s(N&aA,aB)
e=(aC<<8|(N-aC*aB)+32545)&aA
goto a
af:if b==165{e=8559
goto a
}
if b==8741{goto ad
}
if b!=65293{v=aD
goto n
}
e=8541
goto a
o:e=aJ+11553
goto a
V:aJ=B-1
goto o
Y:w=q-2
goto j
X:w=q-3
goto j
Z:bL=int32(*_u16(a,uint32(p+6)))
if b==bL{w=q
goto j
}
aF=q+4
if aF!=379{p=p+8
q=aF
goto W
}
e=0
goto a
p:goto T
D:bm=int32(*_u16(a,uint32(ac<<1)+uint32(_consts[11])))
bn=94
bo=base.I32_div_u_s(bm,bn)
l=d
k=c
j=bo<<8+(bm-bo*bn+33)&65535+8448
goto f
y:l=d
k=c
j=36182
goto f
H: *_i32(a,uint32(l2)+4)=g
*_i32(a,uint32(l2))=f
Fn4757(m,b,3345,l2)
a=m.M
bT=m.ExcPending
if bT!=0{goto e
}
F= *_i32(a,uint32(l2)+4)
G= *_i32(a,uint32(l2))
if uint32(c)<=uint32(F-G){r=d
s=c
t=F
u=G
goto h
}
be= *_i32(a,uint32(l2)+24)
bf=1
bg=F-be-20
bh=int32(uint32(bg)>>(uint(bf)%32))
if uint32(c)<uint32(bh){goto ag
}
bi=c
ah:bj=bi+bg
ah=Fn11479(m,be,bf,bj,21)
a=m.M
bU=m.ExcPending
if bU!=0{goto e
}
if ah==0{n=F
o=G
goto d
}
bV= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=ah
bk=20
bl=ah+bk
r=d
s=c
t=bl+bj
u=bl+(G-bV)-bk
goto h
w:if c==0{goto ai
}
bM= *_i32(a,uint32(d))
if bM!=8419{goto g
}
if b==48{goto aj
}
aK=b+10101
ak:if b==35{goto al
}
O=aK
am:aL=65535
aM=94
aN=base.I32_div_u_s(O&aL,aM)
l=d+4
k=c-1
j=(O-aN*aM+aN<<8+8481)&aL
goto f
ai:if l3!=0{goto g
}
goto p
aj:aK=10288
goto ak
al:O=9660
goto am
x:if c==0{goto an
}
h= *_i32(a,uint32(d))
if 19<uint32(h-127463){goto b
}
switch b-127464{case 0:goto ao
case 1:goto ap
case 2:goto aq
case 3:goto ar
case 4:goto as
default:case 6:goto at
case 7:goto au
case 8:goto av
case 15:goto aw
case 18:goto ax
}
b: *_i32(a,uint32(l2)+4)=g
*_i32(a,uint32(l2))=f
Fn4757(m,b,3345,l2)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto e
}
C= *_i32(a,uint32(l2)+4)
D= *_i32(a,uint32(l2))
if uint32(c)<=uint32(C-D){r=d
s=c
t=C
u=D
goto h
}
aR= *_i32(a,uint32(l2)+24)
aS=1
aT=C-aR-20
aU=int32(uint32(aT)>>(uint(aS)%32))
if uint32(c)<uint32(aU){goto ay
}
aV=c
az:aW=aV+aT
P=Fn11479(m,aR,aS,aW,21)
a=m.M
bR=m.ExcPending
if bR!=0{goto e
}
if P==0{n=C
o=D
goto d
}
bS= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=P
aX=20
aY=P+aX
r=d
s=c
t=aY+aW
u=aY+(D-bS)-aX
goto h
an:if l3==0{goto p
}
*_i32(a,uint32(l2)+4)=g
*_i32(a,uint32(l2))=f
Fn4757(m,b,3345,l2)
a=m.M
bN=m.ExcPending
if bN!=0{goto e
}
bO= *_i32(a,uint32(l2)+4)
bP= *_i32(a,uint32(l2))
n=bO
o=bP
goto d
c:aO= *_i32(a,uint32(i<<2)+uint32(_consts[12]))
aP=94
aQ=base.I32_div_u_s(aO,aP)
E=aQ<<8|(aO-aQ*aP)+8481
af=d+4
ag=c-1
goto I
ao:if h!=127475{goto b
}
i=0
goto c
ax:if h!=127480{goto b
}
i=9
goto c
aw:if h==127482{i=8
goto c
}
goto b
av:if h==127479{i=7
goto c
}
goto b
au:if h==127477{i=6
goto c
}
goto b
at:if h==127481{i=5
goto c
}
goto b
as:if h==127463{i=4
goto c
}
goto b
ar:if h==127479{i=3
goto c
}
goto b
aq:if h==127480{i=2
goto c
}
goto b
ap:if h==127466{i=1
goto c
}
goto b
ay:aV=aU
goto az
z:Q=111
R=0
aA:aZ=Q+R
S=int32(uint32(aZ)>>1)
a0=int32(*_u16(a,uint32(aZ&-2)+uint32(_consts[13])))
if b<a0{goto aB
}
if uint32(b)<=uint32(a0){goto aC
}
T=Q
U=S+1
aD:if U<=T{Q=T
R=U
goto aA
}
goto g
aC:a1=int32(*_u16(a,uint32(S<<1)+uint32(_consts[14])))
a2=94
a3=base.I32_div_u_s(a1,a2)
l=d
k=c
j=a3<<8+(a1-a3*a2+33)&65535+8448
goto f
aB:T=S-1
U=R
goto aD
A:a4=b-65536
V=507
W=0
aE:a5=V+W
X=int32(uint32(a5)>>1)
a6=int32(*_u16(a,uint32(a5&-2)+uint32(_consts[15])))
if a4<a6{goto aF
}
if uint32(a4)<=uint32(a6){goto aG
}
Y=V
Z=X+1
aH:if Z<=Y{V=Y
W=Z
goto aE
}
goto g
aG:a7=int32(*_u16(a,uint32(X<<1)+uint32(_consts[16])))
a8=94
a9=base.I32_div_u_s(a7,a8)
l=d
k=c
j=a9<<8+(a7-a9*a8+33)&65535+8448
goto f
aF:Y=X-1
Z=W
goto aH
C:ad=ac-1
ae=ab
goto E
F:bd=0
goto G
J: *_u8(a,uint32(f))=uint8(E)
r=af
s=ag
t=g
u=f+1
goto h
ag:bi=bh
goto ah
K:bq=113
goto L
M:br=ai-base.B2i32(uint32(ai)<96)+32
goto N
O:bs= *_i32(a,uint32(l2)+24)
bt=1
bu=g-bs-20
bv=int32(uint32(bu)>>(uint(bt)%32))
if uint32(aj)<uint32(bv){goto aI
}
bw=aj
aJ:bx=bw+bu
ak=Fn11479(m,bs,bt,bx,21)
a=m.M
bX=m.ExcPending
if bX!=0{goto e
}
if ak==0{n=g
o=f
goto d
}
bY= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=ak
by=20
bz=ak+by
bA=bz+bx
H=bz+(f-bY)-by
goto P
aI:bw=bv
goto aJ
}
func Fn4564(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var al,I,x,y,am,an,ao,ap,aq,ar,J,bB,bC,as,at,bD int32
var K,au,av,aw,d,c,L,b,g,f,ax,bE,ay,bF,z,az int32
var N,aA,aB,aC,aD,v,A,B,bG,bH,aE,p,q,bI,bJ,bK int32
var bL,aF,w,aG,aH,aI,aJ,e,bM,aK,O,aL,aM,aN,bN,bO int32
var bP,h,i,aO,aP,aQ,bQ,C,D,aR,aS,aT,aU,aV,aW,P int32
var bR,bS,aX,aY,Q,R,aZ,S,a0,T,U,a1,a2,a3,a4,V int32
var W,a5,X,a6,Y,Z,a7,a8,a9,ba,aa,ab,bb,ac,bc,ad int32
var ae,bd,E,af,ag,bT,F,G,be,bf,bg,bh,bi,bj,ah,bU int32
var bV,bk,bl,bm,bn,bo,l,k,j,bp,bq,bW,ai,br,aj,bs int32
var bt,bu,bv,bw,bx,ak,bX,bY,by,bz,bA,H,r,s,t,u int32
var n,o int32
al= *_i32(a,uint32(l2)+8)
I=l1+base.B2i32(al!=0)
x= *_i32(a,uint32(l2)+4)
y= *_i32(a,uint32(l2))
if uint32(x-y)<uint32(I){goto q
}
K=al
au=x
av=y
r:if K!=0{goto s
}
aw=0
t:d=l0
c=l1
L=aw
b=K
g=au
f=av
k:if L==0{goto u
}
if uint32(b)<=1119{z=b<<1+22603168
goto i
}
if uint32(b+-8192)<=4351{z=b<<1+22589024
goto i
}
if uint32(b-19968)<=20991{z=b<<1+22574176
goto i
}
ay= *(*int32)(unsafe.Add(a,_consts[8]))
if uint32(b)<uint32(ay){goto l
}
bF= *(*int32)(unsafe.Add(a,_consts[9]))
if uint32(bF)<=uint32(b){goto l
}
z=(b-ay)<<1+22656096
i:az=int32(*_u16(a,uint32(z)))
if az==0{goto m
}
v=az
n:if b!=0{goto v
}
e=v
a:if base.B2i32(b!=35)&base.B2i32(9<uint32(b-48))==0{goto w
}
if uint32(b-127464)<=18{goto x
}
switch b-169{case 0:l=d
k=c
j=36464
goto f
default:case 5:goto y
}
if uint32(b-8482)<=4471{goto z
}
if uint32(b-126980)<=1724{goto A
}
if 2488<uint32(b-1041605){goto g
}
ba=b-983040
aa=14
ab=0
B:bb=aa+ab
ac=int32(uint32(bb)>>1)
bc=int32(*_u16(a,uint32(bb&-2)+uint32(_consts[17])))
if ba<bc{goto C
}
if uint32(ba)<=uint32(bc){goto D
}
ad=aa
ae=ac+1
E:if ae<=ad{aa=ad
ab=ae
goto B
}
g:if e!=0{goto F
}
bd=b
G:if bd!=0{goto H
}
E=e
af=d
ag=c
I:if uint32(E)<=255{goto J
}
l=af
k=ag
j=E
f:bp=int32(uint32(j)>>8)&255
if uint32(bp)<95{goto K
}
bq=177
L:bW=int32(uint32(bp+511)>>1)+bq
ai=j&255
if j&256!=0{goto M
}
br=ai+126
N:aj=k+2
if uint32(g-f)<uint32(aj){goto O
}
bA=g
H=f
P: *_u8(a,uint32(H)+1)=uint8(br)
*_u8(a,uint32(H))=uint8(bW)
r=l
s=k
t=bA
u=H+2
h:d=r
c=s
L=0
g=t
f=u
goto k
d: *_i32(a,uint32(l2)+4)=n
*_i32(a,uint32(l2))=o
return
q:am= *_i32(a,uint32(l2)+24)
an=1
ao=x-am-20
ap=int32(uint32(ao)>>(uint(an)%32))
if uint32(I)<uint32(ap){goto Q
}
aq=I
R:ar=aq+ao
J=Fn11479(m,am,an,ar,21)
a=m.M
bB=m.ExcPending
if bB!=0{goto e
}
if J==0{n=x
o=y
goto d
}
bC= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=J
as=20
at=J+as
bD= *_i32(a,uint32(l2)+8)
K=bD
au=ar+at
av=at+(y-bC)-as
goto r
Q:aq=ap
goto R
e:return
S:aw=1
goto t
s: *_i32(a,uint32(l2)+8)=0
goto S
T: *_i32(a,uint32(l2)+8)=b
n=g
o=f
goto d
u:if c==0{n=g
o=f
goto d
}
ax=1
bE= *_i32(a,uint32(d))
d=d+4
c=c-ax
L=ax
b=bE
goto k
v:if 4294934400<uint32(v-32896){e=v
goto a
}
A=22656560
B=1
U:bG=int32(*_u16(a,uint32(A)))
if bG==b{goto V
}
bH=int32(*_u16(a,uint32(A+2)))
if b==bH{aJ=B
goto o
}
aE=B+2
if aE!=95{A=A+4
B=aE
goto U
}
p=22657088
q=3
W:bI=int32(*_u16(a,uint32(p)))
if bI==b{goto X
}
bJ=int32(*_u16(a,uint32(p+2)))
if b==bJ{goto Y
}
bK=int32(*_u16(a,uint32(p+4)))
if bK!=b{goto Z
}
w=q-1
j:aG=65535
aH=94
aI=base.I32_div_u_s(w&aG,aH)
e=(w-aI*aH+aI<<8+31009)&aG
goto a
aa:e=8780
goto a
ab:e=8562
goto a
ac:e=8561
goto a
ad:e=8514
goto a
ae:e=8512
goto a
m:aD=0
if b<=65339{goto af
}
switch b-65504{case 0:goto ac
case 1:goto ab
case 2:goto aa
default:}
if b==65340{goto ae
}
v=aD
goto n
l:N=b-57344
if 1879<uint32(N){goto m
}
aA=65535
aB=94
aC=base.I32_div_u_s(N&aA,aB)
e=(aC<<8|(N-aC*aB)+32545)&aA
goto a
af:if b==165{e=8559
goto a
}
if b==8741{goto ad
}
if b!=65293{v=aD
goto n
}
e=8541
goto a
o:e=aJ+11553
goto a
V:aJ=B-1
goto o
Y:w=q-2
goto j
X:w=q-3
goto j
Z:bL=int32(*_u16(a,uint32(p+6)))
if b==bL{w=q
goto j
}
aF=q+4
if aF!=379{p=p+8
q=aF
goto W
}
e=0
goto a
p:goto T
D:bm=int32(*_u16(a,uint32(ac<<1)+uint32(_consts[18])))
bn=94
bo=base.I32_div_u_s(bm,bn)
l=d
k=c
j=bo<<8+(bm-bo*bn+33)&65535+8448
goto f
y:l=d
k=c
j=36465
goto f
H: *_i32(a,uint32(l2)+4)=g
*_i32(a,uint32(l2))=f
Fn4757(m,b,3346,l2)
a=m.M
bT=m.ExcPending
if bT!=0{goto e
}
F= *_i32(a,uint32(l2)+4)
G= *_i32(a,uint32(l2))
if uint32(c)<=uint32(F-G){r=d
s=c
t=F
u=G
goto h
}
be= *_i32(a,uint32(l2)+24)
bf=1
bg=F-be-20
bh=int32(uint32(bg)>>(uint(bf)%32))
if uint32(c)<uint32(bh){goto ag
}
bi=c
ah:bj=bi+bg
ah=Fn11479(m,be,bf,bj,21)
a=m.M
bU=m.ExcPending
if bU!=0{goto e
}
if ah==0{n=F
o=G
goto d
}
bV= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=ah
bk=20
bl=ah+bk
r=d
s=c
t=bl+bj
u=bl+(G-bV)-bk
goto h
w:if c==0{goto ai
}
bM= *_i32(a,uint32(d))
if bM!=8419{goto g
}
if b==48{goto aj
}
aK=b+10226
ak:if b==35{goto al
}
O=aK
am:aL=65535
aM=94
aN=base.I32_div_u_s(O&aL,aM)
l=d+4
k=c-1
j=(aN<<8|(O-aN*aM)+8481)&aL
goto f
ai:if l3!=0{goto g
}
goto p
aj:aK=10284
goto ak
al:O=10263
goto am
x:if c==0{goto an
}
h= *_i32(a,uint32(d))
if 19<uint32(h-127463){goto b
}
switch b-127464{case 0:goto ao
case 1:goto ap
case 2:goto aq
case 3:goto ar
case 4:goto as
default:case 6:goto at
case 7:goto au
case 8:goto av
case 15:goto aw
case 18:goto ax
}
b: *_i32(a,uint32(l2)+4)=g
*_i32(a,uint32(l2))=f
Fn4757(m,b,3346,l2)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto e
}
C= *_i32(a,uint32(l2)+4)
D= *_i32(a,uint32(l2))
if uint32(c)<=uint32(C-D){r=d
s=c
t=C
u=D
goto h
}
aR= *_i32(a,uint32(l2)+24)
aS=1
aT=C-aR-20
aU=int32(uint32(aT)>>(uint(aS)%32))
if uint32(c)<uint32(aU){goto ay
}
aV=c
az:aW=aV+aT
P=Fn11479(m,aR,aS,aW,21)
a=m.M
bR=m.ExcPending
if bR!=0{goto e
}
if P==0{n=C
o=D
goto d
}
bS= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=P
aX=20
aY=P+aX
r=d
s=c
t=aY+aW
u=aY+(D-bS)-aX
goto h
an:if l3==0{goto p
}
*_i32(a,uint32(l2)+4)=g
*_i32(a,uint32(l2))=f
Fn4757(m,b,3346,l2)
a=m.M
bN=m.ExcPending
if bN!=0{goto e
}
bO= *_i32(a,uint32(l2)+4)
bP= *_i32(a,uint32(l2))
n=bO
o=bP
goto d
c:aO= *_i32(a,uint32(i<<2)+uint32(_consts[19]))
aP=94
aQ=base.I32_div_u_s(aO,aP)
E=aQ<<8|(aO-aQ*aP)+8481
af=d+4
ag=c-1
goto I
ao:if h!=127475{goto b
}
i=0
goto c
ax:if h!=127480{goto b
}
i=9
goto c
aw:if h==127482{i=8
goto c
}
goto b
av:if h==127479{i=7
goto c
}
goto b
au:if h==127477{i=6
goto c
}
goto b
at:if h==127481{i=5
goto c
}
goto b
as:if h==127463{i=4
goto c
}
goto b
ar:if h==127479{i=3
goto c
}
goto b
aq:if h==127480{i=2
goto c
}
goto b
ap:if h==127466{i=1
goto c
}
goto b
ay:aV=aU
goto az
z:Q=69
R=0
aA:aZ=Q+R
S=int32(uint32(aZ)>>1)
a0=int32(*_u16(a,uint32(aZ&-2)+uint32(_consts[20])))
if b<a0{goto aB
}
if uint32(b)<=uint32(a0){goto aC
}
T=Q
U=S+1
aD:if U<=T{Q=T
R=U
goto aA
}
goto g
aC:a1=int32(*_u16(a,uint32(S<<1)+uint32(_consts[21])))
a2=94
a3=base.I32_div_u_s(a1,a2)
l=d
k=c
j=a3<<8+(a1-a3*a2+33)&65535+8448
goto f
aB:T=S-1
U=R
goto aD
A:a4=b-65536
V=386
W=0
aE:a5=V+W
X=int32(uint32(a5)>>1)
a6=int32(*_u16(a,uint32(a5&-2)+uint32(_consts[22])))
if a4<a6{goto aF
}
if uint32(a4)<=uint32(a6){goto aG
}
Y=V
Z=X+1
aH:if Z<=Y{V=Y
W=Z
goto aE
}
goto g
aG:a7=int32(*_u16(a,uint32(X<<1)+uint32(_consts[23])))
a8=94
a9=base.I32_div_u_s(a7,a8)
l=d
k=c
j=a9<<8+(a7-a9*a8+33)&65535+8448
goto f
aF:Y=X-1
Z=W
goto aH
C:ad=ac-1
ae=ab
goto E
F:bd=0
goto G
J: *_u8(a,uint32(f))=uint8(E)
r=af
s=ag
t=g
u=f+1
goto h
ag:bi=bh
goto ah
K:bq=113
goto L
M:br=ai-base.B2i32(uint32(ai)<96)+32
goto N
O:bs= *_i32(a,uint32(l2)+24)
bt=1
bu=g-bs-20
bv=int32(uint32(bu)>>(uint(bt)%32))
if uint32(aj)<uint32(bv){goto aI
}
bw=aj
aJ:bx=bw+bu
ak=Fn11479(m,bs,bt,bx,21)
a=m.M
bX=m.ExcPending
if bX!=0{goto e
}
if ak==0{n=g
o=f
goto d
}
bY= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=ak
by=20
bz=ak+by
bA=bz+bx
H=bz+(f-bY)-by
goto P
aI:bw=bv
goto aJ
}
func Fn4711(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var bD,c,aL,aq,ar,aM,i,aN,b,aO,g,X,k,aP,as,aQ int32
var aR,C,bE,bF,at,aS,aT,aU,D,au,n,aV,aW,aX,E,Y int32
var o,aY,aZ,a0,a1,a2,F,av,Z,G,aw,a3,a4,a5,a6,bG int32
var H,h,aa,ax,ay,v,l,a7,az,a8,a9,I,bH,aA,ba,bb int32
var bc,J,aB,p,bd,be,bf,K,ab,q,bg,bh,bi,ac,bj,bk int32
var L,bl,bm,ad,ae,af,aC,bn,bo,bI,bp,bJ,w,j,aD,aE int32
var bK,ag,r,bq,aF,bL,bM,br,x,t,bN,bO,ah,bs,aG,s int32
var bt,aH,bP,bQ,bu,y,u,bR,bv,ai,aj,aI,bw,bx,bS,by int32
var bT,z,ak,N,aJ,bz,bU,bA,O,bB,aK,bC,d,f,e,al int32
var am,an,bV,ao,ap,P,Q,A,R,S,T,U,V,B,W int32
bD=m.G0
c=bD-16
m.G0=c
aL= *_i32(a,uint32(l1))
aq= *_i32(a,uint32(l0))
ar= *_i32(a,uint32(l4))
aM=int32(uint32(ar)>>1)
*_u16(a,uint32(c)+14)=uint16(aM)
i=aL+aq
if aL==0{goto B
}
aN=l2+l3<<2
b=l2
aO=ar
g=aq
C:if aO&1!=0{goto D
}
N=g+1
aJ=int32(*_u8(a,uint32(g)))
if aJ==43{goto E
}
if 0<=base.I32_extend8_s(aJ){goto F
}
*_i32(a,uint32(b))= -1
G:d=b+4
f=0
e=N
a:if uint32(i)<=uint32(e){al=d
am=f
an=e
goto t
}
if uint32(d)<uint32(aN){b=d
aO=f
g=e
goto C
}
al=d
am=f
an=e
t:bV=int32(*_u16(a,uint32(c)+14))
ao=al
ap=am
P=an
Q=bV
H:if P!=i{goto I
}
if Q&65535==0{U=ao
V=ap
B=P
W=Q
goto j
}
A=ao
R=ap
S=P
T=Q
k: *_i32(a,uint32(A))= -1
U=A+4
V=R
B=S
W=T
j: *_i32(a,uint32(l0))=B
*_i32(a,uint32(l1))=i-B
*_i32(a,uint32(l4))=W&65535<<1|V
m.G0=c+16
return(U-l2)>>2
B:ao=l2
ap=ar&1
P=aq
Q=aM
goto H
x: *_i32(a,uint32(aK))= -1
d=aK+4
f=0
e=bC
goto a
l: *_i32(a,uint32(O))= -1
bB=0
*_u16(a,uint32(c)+14)=uint16(bB)
al=O+4
am=bB
an=i
goto t
y:O=h
goto l
u: *_i32(a,uint32(b))= -1
bA=0
*_u16(a,uint32(c)+14)=uint16(bA)
d=b+4
f=bA
e=X
goto a
D:if aN-b<17{goto J
}
X=g+1
k=int32(*_u8(a,uint32(g)))
aP=k-65
if uint32(aP&255)<26{D=aP
goto b
}
if uint32((k-97)&255)<=25{goto K
}
if uint32((k-48)&255)<=9{goto L
}
switch k-43{case 0:D=62
goto b
default:case 2:C=252
goto m
case 4:goto M
}
as=253
if base.I32_wrap_i64(int64(base.Ui64(int64(-8935049847187167744))>>(uint(base.I64_extend_i32_u(k))%64)))&base.B2i32(uint32(k)<64)!=0{C=as
goto m
}
switch k-33{case 0,1,2,3,4,5,9,26,27,28,29,31,58,60,61,62,63,90,91,92:aQ=1
goto N
default:}
aQ=0
N:if k==0{C=as
goto m
}
if aQ!=0{C=as
goto m
}
if 0<=base.I32_extend8_s(k){goto O
}
aR= -1
P:C=aR
m:bE=int32(*_u16(a,uint32(c)+14))
if bE!=0{goto Q
}
at=b
R:aS=255
aT=C&aS
if aT==aS{aK=at
bC=X
goto x
}
if aT==252{goto S
}
aU=g
T:d=at
f=0
e=aU
goto a
J:al=b
am=1
an=g
goto t
b:if X==i{O=b
goto l
}
au=g+2
n=int32(*_u8(a,uint32(g)+1))
aV=n-65
if uint32(aV&255)<26{E=aV
goto c
}
if uint32((n-97)&255)<=25{goto U
}
if uint32((n-48)&255)<=9{goto V
}
switch n-43{case 0:E=62
goto c
default:case 2:goto n
case 4:goto W
}
if base.I32_wrap_i64(int64(base.Ui64(int64(-8935049847187167744))>>(uint(base.I64_extend_i32_u(n))%64)))&base.B2i32(uint32(n)<64)!=0{goto u
}
switch n-33{case 0,1,2,3,4,5,9,26,27,28,29,31,58,60,61,62,63,90,91,92:aW=1
goto X
default:}
aW=0
X:if 0<=base.I32_extend8_s(n){goto u
}
if aW!=0{goto u
}
*_i64(a,uint32(b))= -1
aX=0
*_u16(a,uint32(c)+14)=uint16(aX)
d=b+8
f=aX
e=au
goto a
K:D=k-71
goto b
L:D=k+4
goto b
M:D=63
goto b
O:aR= -2
goto P
Q: *_i32(a,uint32(b))= -1
bF=0
*_u16(a,uint32(c)+14)=uint16(bF)
at=b+4
goto R
S:aU=X
goto T
d:av=255
Z=F&av
G=E&av<<4|D&av<<10|int32(uint32(Z)>>2)
aw=G&64512
a3=int32(*_u16(a,uint32(c)+14))
if a3==0{goto Y
}
a4=b+4
if aw==56320{goto Z
}
*_i32(a,uint32(b))= -1
bG=0
*_u16(a,uint32(c)+14)=uint16(bG)
H=a4
aa:if aw!=56320{goto ab
}
*_i32(a,uint32(H))= -1
ac:h=H+4
aa=0
z:if i==Y{goto ad
}
v=g+4
l=int32(*_u8(a,uint32(g)+3))
a7=l-65
if uint32(a7&255)<26{J=a7
goto e
}
if uint32((l-97)&255)<=25{goto ae
}
if uint32((l-48)&255)<=9{goto af
}
switch l-43{case 0:J=62
goto e
default:case 2:I=252
goto o
case 4:goto ag
}
az=253
if base.I32_wrap_i64(int64(base.Ui64(int64(-8935049847187167744))>>(uint(base.I64_extend_i32_u(l))%64)))&base.B2i32(uint32(l)<64)!=0{I=az
goto o
}
switch l-33{case 0,1,2,3,4,5,9,26,27,28,29,31,58,60,61,62,63,90,91,92:a8=1
goto ah
default:}
a8=0
ah:if l==0{I=az
goto o
}
if a8!=0{I=az
goto o
}
if 0<=base.I32_extend8_s(l){goto ai
}
a9= -1
aj:I=a9
o:if Z&3!=0{goto A
}
if aa&65535!=0{goto A
}
aA=h
ak:ba=255
bb=I&ba
if bb==ba{aK=aA
bC=v
goto x
}
if bb==252{goto al
}
bc=Y
am:d=aA
f=0
e=bc
goto a
an:F=63
goto d
n: *_i32(a,uint32(b))= -1
a2=0
*_u16(a,uint32(c)+14)=uint16(a2)
d=b+4
f=a2
e=au
goto a
c:if au==i{O=b
goto l
}
Y=g+3
o=int32(*_u8(a,uint32(g)+2))
aY=o-65
if uint32(aY&255)<26{F=aY
goto d
}
if uint32((o-97)&255)<=25{goto ao
}
if uint32((o-48)&255)<=9{goto ap
}
switch o-43{case 0:F=62
goto d
default:case 2:goto aq
case 4:goto an
}
if base.I32_wrap_i64(int64(base.Ui64(int64(-8935049847187167744))>>(uint(base.I64_extend_i32_u(o))%64)))&base.B2i32(uint32(o)<64)!=0{goto n
}
switch o-33{case 0,1,2,3,4,5,9,26,27,28,29,31,58,60,61,62,63,90,91,92:aZ=1
goto ar
default:}
aZ=0
ar:if 0<=base.I32_extend8_s(o){goto n
}
if aZ!=0{goto n
}
*_i64(a,uint32(b))= -1
a0=0
*_u16(a,uint32(c)+14)=uint16(a0)
d=b+8
f=a0
e=Y
goto a
U:E=n-71
goto c
V:E=n+4
goto c
W:E=63
goto c
ao:F=o-71
goto d
ap:F=o+4
goto d
aq: *_i32(a,uint32(b))= -1
a1=0
*_u16(a,uint32(c)+14)=uint16(a1)
d=b+4
f=a1
e=Y
goto a
Y:H=b
goto aa
Z:a5=1023
*_i32(a,uint32(b))=G&a5|a3&a5<<10+65536
a6=0
*_u16(a,uint32(c)+14)=uint16(a6)
h=a4
aa=a6
goto z
as: *_i32(a,uint32(H))=G
goto ac
ab:if aw!=55296{goto as
}
*_u16(a,uint32(c)+14)=uint16(G)
h=H
aa=G
goto z
ad:ax=0
ay=1
if Z&3!=0{goto at
}
if aa&65535!=0{A=h
R=ay
S=i
T=ax
goto k
}
U=h
V=ay
B=i
W=ax
goto j
at:A=h
R=ay
S=i
T=ax
goto k
e:if v==i{goto y
}
aB=g+5
p=int32(*_u8(a,uint32(g)+4))
bd=p-65
if uint32(bd&255)<26{K=bd
goto f
}
if uint32((p-97)&255)<=25{goto au
}
if uint32((p-48)&255)<=9{goto av
}
switch p-43{case 0:K=62
goto f
default:case 2:goto p
case 4:goto aw
}
if base.I32_wrap_i64(int64(base.Ui64(int64(-8935049847187167744))>>(uint(base.I64_extend_i32_u(p))%64)))&base.B2i32(uint32(p)<64)!=0{ac=v
goto q
}
switch p-33{case 0,1,2,3,4,5,9,26,27,28,29,31,58,60,61,62,63,90,91,92:be=1
goto ax
default:}
be=0
ax:if 0<=base.I32_extend8_s(p){ac=v
goto q
}
if be!=0{ac=v
goto q
}
*_i64(a,uint32(h))= -1
bf=0
*_u16(a,uint32(c)+14)=uint16(bf)
d=h+8
f=bf
e=aB
goto a
ae:J=l-71
goto e
af:J=l+4
goto e
ag:J=63
goto e
ai:a9= -2
goto aj
A: *_i32(a,uint32(h))= -1
bH=0
*_u16(a,uint32(c)+14)=uint16(bH)
aA=h+4
goto ak
al:bc=v
goto am
g:bl=14
bm=255
ad=L&bm
ae=(J<<8|Z<<(uint(bl)%32)|K&bm<<2|int32(uint32(ad)>>4))&65535
af=c+bl
aC=ae&64512
bn=int32(*_u16(a,uint32(af)))
if bn==0{goto ay
}
bo=h+4
if aC==56320{goto az
}
bJ=0
*_u16(a,uint32(af))=uint16(bJ)
*_i32(a,uint32(h))= -1
w=bo
aA:if aC!=56320{goto aB
}
*_i32(a,uint32(w))= -1
j=w+4
v:if ab==i{goto aC
}
ag=g+7
r=int32(*_u8(a,uint32(g)+6))
bq=r-65
if uint32(bq&255)<26{x=bq
goto h
}
if uint32((r-97)&255)<=25{goto aD
}
if uint32((r-48)&255)<=9{goto aE
}
switch r-43{case 0:x=62
goto h
default:case 2:goto aF
case 4:goto aG
}
aF=253
bL=Fn4712(m,r)
a=m.M
if bL!=0{x=aF
goto h
}
bM=Fn4713(m,r)
a=m.M
if r==0{x=aF
goto h
}
if bM!=0{x=aF
goto h
}
if 0<=base.I32_extend8_s(r){goto aH
}
br= -1
aI:x=br
h:t=x&255
r:if 252<=uint32(t){goto aJ
}
if ag==i{O=j
goto l
}
aG=g+8
s=int32(*_u8(a,uint32(g)+7))
bt=s-65
if uint32(bt&255)<26{y=bt
goto i
}
if uint32((s-97)&255)<=25{goto aK
}
if uint32((s-48)&255)<=9{goto aL
}
switch s-43{case 0:y=62
goto i
default:case 2:goto aM
case 4:goto aN
}
aH=253
bP=Fn4712(m,s)
a=m.M
if bP!=0{y=aH
goto i
}
bQ=Fn4713(m,s)
a=m.M
if s==0{y=aH
goto i
}
if bQ!=0{y=aH
goto i
}
if 0<=base.I32_extend8_s(s){goto aO
}
bu= -1
aP:y=bu
i:u=y&255
s:if 252<=uint32(u){goto aQ
}
ai=(t<<6|ad<<12|u)&65535
aj=c+14
aI=ai&64512
bw=int32(*_u16(a,uint32(aj)))
if bw==0{goto aR
}
bx=j+4
if aI==56320{goto aS
}
bT=0
*_u16(a,uint32(aj))=uint16(bT)
*_i32(a,uint32(j))= -1
z=bx
aT:if aI!=56320{goto aU
}
*_i32(a,uint32(z))= -1
ak=z+4
w:d=ak
f=1
e=aG
goto a
aV:L=63
goto g
p: *_i32(a,uint32(h))= -1
bk=0
*_u16(a,uint32(c)+14)=uint16(bk)
d=h+4
f=bk
e=aB
goto a
q: *_i32(a,uint32(h))= -1
bj=0
*_u16(a,uint32(c)+14)=uint16(bj)
d=h+4
f=bj
e=ac
goto a
f:if i==aB{goto y
}
ab=g+6
q=int32(*_u8(a,uint32(g)+5))
bg=q-65
if uint32(bg&255)<26{L=bg
goto g
}
if uint32((q-97)&255)<=25{goto aW
}
if uint32((q-48)&255)<=9{goto aX
}
switch q-43{case 0:L=62
goto g
default:case 2:ac=ab
goto q
case 4:goto aV
}
if base.I32_wrap_i64(int64(base.Ui64(int64(-8935049847187167744))>>(uint(base.I64_extend_i32_u(q))%64)))&base.B2i32(uint32(q)<64)!=0{goto p
}
switch q-33{case 0,1,2,3,4,5,9,26,27,28,29,31,58,60,61,62,63,90,91,92:bh=1
goto aY
default:}
bh=0
aY:if 0<=base.I32_extend8_s(q){goto p
}
if bh!=0{goto p
}
*_i64(a,uint32(h))= -1
bi=0
*_u16(a,uint32(c)+14)=uint16(bi)
d=h+8
f=bi
e=ab
goto a
au:K=p-71
goto f
av:K=p+4
goto f
aw:K=63
goto f
aW:L=q-71
goto g
aX:L=q+4
goto g
ay:w=h
goto aA
az:bI=0
*_u16(a,uint32(af))=uint16(bI)
bp=1023
*_i32(a,uint32(h))=ae&bp|bn&bp<<10+65536
j=bo
goto v
aZ: *_i32(a,uint32(w))=ae
j=w+4
goto v
aB:if aC!=55296{goto aZ
}
*_u16(a,uint32(af))=uint16(ae)
j=w
goto v
aC:aD=0
aE=1
if ad&15!=0{goto a0
}
bK=int32(*_u16(a,uint32(c)+14))
if bK!=0{A=j
R=aE
S=i
T=aD
goto k
}
U=j
V=aE
B=i
W=aD
goto j
a0:A=j
R=aE
S=i
T=aD
goto k
aD:t=(r-71)&255
goto r
aE:t=(r+4)&255
goto r
aF:t=252
goto r
aG:t=63
goto r
aH:br= -2
goto aI
aJ:if ad&15==0{goto a1
}
a2: *_i32(a,uint32(j))= -1
bO=0
*_u16(a,uint32(c)+14)=uint16(bO)
ah=j+4
a3:if t==255{goto a4
}
if t==252{goto a5
}
bs=ab
a6:d=ah
f=0
e=bs
goto a
a1:bN=int32(*_u16(a,uint32(c)+14))
if bN==0{ah=j
goto a3
}
goto a2
a4: *_i32(a,uint32(ah))= -1
d=ah+4
f=0
e=ag
goto a
a5:bs=ag
goto a6
aK:u=(s-71)&255
goto s
aL:u=(s+4)&255
goto s
aM:u=252
goto s
aN:u=63
goto s
aO:bu= -2
goto aP
aQ: *_i32(a,uint32(j))= -1
bR=0
*_u16(a,uint32(c)+14)=uint16(bR)
if u==255{goto a7
}
if u==252{goto a8
}
bv=ag
a9:d=j+4
f=0
e=bv
goto a
a7: *_i32(a,uint32(j)+4)= -1
d=j+8
f=0
e=aG
goto a
a8:bv=aG
goto a9
aR:z=j
goto aT
aS:bS=0
*_u16(a,uint32(aj))=uint16(bS)
by=1023
*_i32(a,uint32(j))=ai&by|bw&by<<10+65536
ak=bx
goto w
ba: *_i32(a,uint32(z))=ai
ak=z+4
goto w
aU:if aI!=55296{goto ba
}
*_u16(a,uint32(aj))=uint16(ai)
ak=z
goto w
E:bz=0
if uint32(i)<=uint32(N){d=b
f=bz
e=N
goto a
}
bU=int32(*_u8(a,uint32(N)))
if bU==45{*_i32(a,uint32(b))=43
d=b+4
f=bz
e=g+2
goto a
}
d=b
f=1
e=N
goto a
F: *_i32(a,uint32(b))=aJ
goto G
I:U=ao
V=ap
B=P
W=Q
goto j
}
func Fn7396(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var bg,bh,bi,ag,bj,bk,ah,bl,bm,b,k,ai,bn,G,bo,bp int32
var bq,br,w,bs,aj,ak,e,al,bt,l,H,I,J,am,an,ao int32
var K,ap,L,bu,bv,bw,p,bx,aq,by,ar,bz,N,O,P,as int32
var at,au,Q,av,R,x,q,bA,bB,aw,bC,ax,ay,n,bD,bE int32
var az,bF,aA,aB,bG,bH,y,bI,bJ,bK,aC,bL,aD,aE,aF,bM int32
var bN,bO,aG,bP,bQ,aH,bR,bS,bT,aI,i,S,bU,aJ,T,aK int32
var z,A,aL,bV,bW,aM,U,aN,V,f,bX,bY,aO,aP,aQ,bZ int32
var W,aR,b0,B,b1,b2,b3,aS,b4,b5,b6,aT,j,X,b7,aU int32
var Y,aV,C,D,aW,b8,b9,aX,Z,aY,aa,g,ca,cb,aZ,a0 int32
var a1,cc,ab,a2,cd,E,ce,cf,cg,ch,r,ci,cj,ck,cl,cm int32
var cn,co,cp,cq,cr,cs,ct,cu,F,cv,cw,cx,cy,cz,cA,cB int32
var cC,h,cD,cE,cF,cG,cH,cI,cJ,cK,cL,s,cM,cN,cO,cP int32
var cQ,cR,cS,a3,cT,cU,cV,cW,cX,cY,cZ,c0,a4,c1,a5,c2 int32
var c3,c4,c5,c6,c7,c8,c9,da,db,dc,dd,t,de,o,df,a6 int32
var dg,dh,di,dj,ac,dk,dl,dm,dn,do,dp,dq,a7,u,dr,ds int32
var dt,du,dv,dw,dx,dy,dz,dA,dB,dC,v,dD,dE,a8,dF,dG int32
var d,dH,dI,dJ,dK,dL,a9,dM,c,dN,ba,dO int32
var bb,dP,dQ,ad,dR,dS,bc,dT,dU,ae,dV,dW,af,dX,dY,bd int64
var be,dZ,d0,bf,d1,d2,d3,d4,d5,d6,d7,d8,d9 int64
var ea float64
_,_,_,_,_,_,_,_=bD,bJ,cM,cQ,dl,dn,dP,dT
bg=m.G0
bh=m.G4
if bg-bh<65536{goto y
}
bi=m.G0
m.G0=bi-32
ag= *(*int32)(unsafe.Add(a,_consts[24]))
if ag!=0{goto z
}
ah=0
A:bl=int32(*(*uint8)(unsafe.Add(a,_consts[25])))
if bl!=1{goto c
}
bm=int32(*(*uint8)(unsafe.Add(a,_consts[26])))
if bm&1!=0{goto c
}
b= *(*int32)(unsafe.Add(a,_consts[27]))
switch l0{case 0:goto B
case 1:goto C
case 2:goto D
case 3:goto E
case 4:goto F
case 5:goto G
default:}
if b==0{goto c
}
c=b
b:dN=int32(*_u8(a,uint32(c)+48))
if dN!=0{ba= -1
goto H
}
c:ba=ah
H:dO=m.G0
m.G0=dO+32
return ba
y:base.Wasm_trap_unreachable()
for{}
z:bj=m.T0[ag].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
a=m.M
bk=m.ExcPending
if bk==0{ah=bj
goto A
}
a:return 0
G:c6=int32(*_u8(a,uint32(b)+8))
if c6==0{goto h
}
c7= *_i32(a,uint32(b)+16)
if c7==0{goto h
}
c8=int32(*(*uint8)(unsafe.Add(a,_consts[28])))
if c8==1{goto I
}
dq=int32(*_u8(a,uint32(b)+64))
if dq==0{goto i
}
a7=b+56
u= *_i32(a,uint32(a7))
dr= *_i32(a,uint32(u))
if uint32(dr)<2{goto j
}
ds=Fn13279(m,u)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
*_i32(a,uint32(b)+64)=775
*_i32(a,uint32(b)+56)=ds
du=int32(*_u8(a,uint32(u)+4))
if du&64!=0{goto j
}
dv= *_i32(a,uint32(u))
*_i32(a,uint32(u))=dv-1
j:Fn11552(m,a7,8927032,4,1)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
dx= *_i32(a,uint32(b)+88)
d9=int64(*_u32(a,uint32(l1)))
*_i64(a,uint32(dx))=d9
Fn7409(m,b,1)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
i:Fn7351(m)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
h:dA=int32(*_u8(a,uint32(b)+64))
if dA!=0{goto J
}
K:Fn13803(m,b)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
v= *_i32(a,uint32(b)+16)
if v!=0{goto L
}
M: *_i32(a,uint32(b)+20)=0
Fn11415(m,b)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[27]))=0
d=Fn11437(m)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
dI=0
*_u8(a,uint32(d)+28)=uint8(dI)
*_i64(a,uint32(d)+20)=5642809480346686303
*_i32(a,uint32(d)+16)=8
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
Fn12040(m,d)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
dK=int32(*_u8(a,uint32(d)+4))
if dK&64!=0{goto c
}
dL= *_i32(a,uint32(d))
a9=dL-1
*_i32(a,uint32(d))=a9
if a9!=0{goto c
}
Fn11415(m,d)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
goto c
F:cZ=int32(*_u8(a,uint32(b)+8))
if cZ==0{c=b
goto b
}
c0= *_i32(a,uint32(b)+16)
if c0==0{c=b
goto b
}
a4= *_i32(a,uint32(l1)+4)
if a4!=0{goto N
}
O:a5=b+96
d7=int64(*_i32(a,uint32(l1)+8))
Fn11550(m,a5,8649546,5,d7)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
Fn11552(m,a5,8927032,4,1)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
c4= *_i32(a,uint32(b)+88)
d8=int64(*_u32(a,uint32(l1)))
*_i64(a,uint32(c4))=d8
Fn7409(m,b,0)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
c=b
goto b
E:cU=int32(*_u8(a,uint32(b)+8))
if cU==0{c=b
goto b
}
cV= *_i32(a,uint32(b)+16)
if cV==0{c=b
goto b
}
cW= *_i32(a,uint32(b)+92)
d4= *_i64(a,uint32(l1)+8)
d5=int64(*_u32(a,uint32(l1)+20))
*_i64(a,uint32(cW))=d4+d5
cX= *_i32(a,uint32(b)+88)
d6=int64(*_u32(a,uint32(l1)))
*_i64(a,uint32(cX))=d6
Fn7409(m,b,0)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
c=b
goto b
D:cf=int32(*_u8(a,uint32(b)+8))
if cf==0{c=b
goto b
}
cg= *_i32(a,uint32(b)+16)
if cg==0{c=b
goto b
}
ch=int32(*_u8(a,uint32(b)+64))
if ch==0{goto P
}
Q:cB=Fn13254(m)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
*_i32(a,uint32(b)+104)=775
*_i32(a,uint32(b)+96)=cB
h=b+96
cD= *_i32(a,uint32(l1)+4)
Fn11555(m,h,8936185,10,cD)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
cF= *_i32(a,uint32(l1)+8)
cG= *_i32(a,uint32(cF))
Fn11555(m,h,8939413,4,cG)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
Fn11551(m,h,8935762,8)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
Fn11550(m,h,8649546,5,0)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
Fn11552(m,h,8927032,4,0)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
cL=m.G0
s=cL-16
m.G0=s
*_i64(a,uint32(s)+8)=0
bf=1000000000
cM=Fn37745(m,0,bf,s+8)
a=m.M
d1= *_i64(a,uint32(s)+8)
d2=base.I64_div_u_s(d1,bf)
m.G0=s+16
Fn11550(m,h,8929942,10,d2)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
Fn11550(m,h,9046906,15,0)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
cP= *_i32(a,uint32(b)+72)
cQ=Fn13301(m,cP,h)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
cS= *_i32(a,uint32(b)+96)
a3=Fn13251(m,cS,9046906,15)
a=m.M
*_i32(a,uint32(b)+92)=a3
d3=int64(*_u32(a,uint32(l1)))
*_i64(a,uint32(a3))=d3
Fn7409(m,b,0)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
c=b
goto b
C:bq=int32(*_u8(a,uint32(b)+8))
if bq!=0{goto R
}
S:w= *_i32(a,uint32(l1)+4)
if w==0{c=b
goto b
}
bs= *_i32(a,uint32(l1)+8)
if bs==0{c=b
goto b
}
aj= *_i32(a,uint32(l1)+16)
if aj!=0{goto T
}
ak=l1+12
U:e= *_i32(a,uint32(ak))
if e==0{c=b
goto b
}
al= *(*int32)(unsafe.Add(a,_consts[29]))
bt= *_i32(a,uint32(al)+16)
l=Fn37997(m,w)
a=m.M
if bt!=l{goto k
}
H=0
if l==H{L=H
goto l
}
I=al+20
J=w
am=l
V:an=int32(*_u8(a,uint32(I)))
ao=int32(*_u8(a,uint32(J)))
if an==ao{goto W
}
L=an-ao
l:if L!=0{goto k
}
Fn13803(m,b)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
bv= *_i32(a,uint32(l1)+8)
bw= *_i32(a,uint32(bv))
p=Fn11462(m,(e+28)&-8)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
*_i32(a,uint32(p)+16)=e
*_i64(a,uint32(p)+8)=0
*_i64(a,uint32(p))=94489280513
aq=p+20
if e!=0{goto X
}
Y:by=0
*_u8(a,uint32(aq+e))=uint8(by)
*_i32(a,uint32(b)+8)=262
*_i32(a,uint32(b))=p
c=b
goto b
B:k=0
*(*uint16)(unsafe.Add(a,_consts[30]))=uint16(k)
*(*int32)(unsafe.Add(a,_consts[31]))=k
*(*uint16)(unsafe.Add(a,_consts[32]))=uint16(k)
*(*int64)(unsafe.Add(a,_consts[33]))=4294967296
*(*int32)(unsafe.Add(a,_consts[34]))=k
ai=1
*(*uint8)(unsafe.Add(a,_consts[35]))=uint8(ai)
*(*uint8)(unsafe.Add(a,_consts[36]))=uint8(k)
*(*int32)(unsafe.Add(a,_consts[37]))=k
*(*int64)(unsafe.Add(a,_consts[38]))=0
bn= *(*int32)(unsafe.Add(a,_consts[39]))
*(*int32)(unsafe.Add(a,_consts[40]))=bn
G=Fn11470(m,ai,112)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[27]))=G
bp= *_i32(a,uint32(l1))
*_i32(a,uint32(G)+52)=bp
c=G
goto b
R:br= *_i32(a,uint32(b)+16)
if br!=0{c=b
goto b
}
goto S
T:ak=aj
goto U
k:ar= *(*int32)(unsafe.Add(a,_consts[41]))
bz= *_i32(a,uint32(ar)+16)
if bz!=l{c=b
goto b
}
N=0
if l==N{R=N
goto m
}
O=ar+20
P=w
as=l
Z:at=int32(*_u8(a,uint32(O)))
au=int32(*_u8(a,uint32(P)))
if at==au{goto aa
}
R=at-au
m:if R!=0{c=b
goto b
}
x=b+16
q= *_i32(a,uint32(b)+16)
if q!=0{goto ab
}
ac:ax=0
*_i32(a,uint32(b)+20)=ax
ay= *(*int32)(unsafe.Add(a,_consts[42]))
n= *_i32(a,uint32(ay)+16)
bD=Fn13743(m,x,n,ax)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
if n!=0{goto ad
}
ae:aB= *_i32(a,uint32(b)+16)
*_i32(a,uint32(aB)+16)=n
bG= *_i32(a,uint32(l1)+8)
bH= *_i32(a,uint32(bG))
y=n+e
bI= *_i32(a,uint32(b)+20)
if uint32(bI)<=uint32(y){goto af
}
aD=n
aE=aB
ag:if e!=0{goto ah
}
ai:aF= *_i32(a,uint32(b)+16)
*_i32(a,uint32(aF)+16)=y
bM=0
*_u8(a,uint32(aF+y)+20)=uint8(bM)
bN=int32(*(*uint8)(unsafe.Add(a,_consts[43])))
bO=int32(*(*uint8)(unsafe.Add(a,_consts[44])))
aG=1
bP=bN&(bO^aG)
*_u8(a,uint32(b)+49)=uint8(bP)
bQ=int32(*(*uint8)(unsafe.Add(a,_consts[45])))
if bQ!=aG{goto d
}
aH=0
bR= *(*int32)(unsafe.Add(a,_consts[46]))
m.T0[bR].(func(*base.Module,int32,int32,int32))(m,2,aH,aH)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
bT=int32(*(*uint8)(unsafe.Add(a,_consts[47])))
if bT==0{goto d
}
aI= *(*int32)(unsafe.Add(a,_consts[48]))
i= *(*int32)(unsafe.Add(a,_consts[29]))
bb= *_i64(a,uint32(i)+8)
if bb==0{goto aj
}
ad=bb
ak:S= *_i32(a,uint32(aI)+16)
bU= *_i32(a,uint32(aI)+12)
aJ= *_i32(a,uint32(S+(bU|base.I32_wrap_i64(ad))<<2))
if aJ== -1{goto al
}
T=aJ+S
aK= *_i32(a,uint32(T)+24)
if aK==i{V=T
goto n
}
z=T
A=aK
am:dR= *_i64(a,uint32(z)+16)
if dR!=ad{goto f
}
if A==0{goto f
}
aL= *_i32(a,uint32(A)+16)
bV= *_i32(a,uint32(i)+16)
if aL!=bV{goto f
}
bW=Fn37983(m,A+20,i+20,aL)
a=m.M
if bW==0{V=z
goto n
}
f:aM= *_i32(a,uint32(z)+12)
if aM== -1{goto an
}
U=aM+S
aN= *_i32(a,uint32(U)+24)
if aN!=i{z=U
A=aN
goto am
}
V=U
n:f=V
o:if f==0{goto d
}
bX=int32(*_u8(a,uint32(f)+8))
if bX!=6{goto d
}
Fn13803(m,b)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
aO= *_i32(a,uint32(f)+8)
if aO&65280==0{B=f
goto p
}
if aO&255==10{goto ao
}
W=f
ap:aR= *_i32(a,uint32(W))
b0= *_i32(a,uint32(aR))
*_i32(a,uint32(aR))=b0+1
B=W
p:dS= *_i64(a,uint32(B))
b1= *_i32(a,uint32(B)+8)
b2=0
*_u8(a,uint32(b)+49)=uint8(b2)
*_i32(a,uint32(b)+8)=b1
*_i64(a,uint32(b))=dS
aq:c=b
goto b
W:K=1
ap=am-K
if ap!=0{I=I+K
J=J+K
am=ap
goto V
}
L=H
goto l
X:base.MemoryCopy(m,aq,bw,e)
goto Y
aa:Q=1
av=as-Q
if av!=0{O=O+Q
P=P+Q
as=av
goto Z
}
R=N
goto m
ab:bA=int32(*_u8(a,uint32(q)+4))
if bA&64!=0{goto q
}
bB= *_i32(a,uint32(q))
aw=bB-1
*_i32(a,uint32(q))=aw
if aw!=0{goto q
}
Fn11415(m,q)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
q: *_i32(a,uint32(x))=0
goto ac
ad:az= *_i32(a,uint32(b)+16)
bF= *_i32(a,uint32(az)+16)
aA=20
base.MemoryCopy(m,az+bF+aA,ay+aA,n)
goto ae
af:bJ=Fn13743(m,x,y,0)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
aC= *_i32(a,uint32(x))
bL= *_i32(a,uint32(aC)+16)
aD=bL
aE=aC
goto ag
ah:base.MemoryCopy(m,aD+aE+20,bH,e)
goto ai
d:b3=int32(*(*uint8)(unsafe.Add(a,_consts[44])))
if b3!=0{goto e
}
aS=0
b4= *(*int32)(unsafe.Add(a,_consts[46]))
m.T0[b4].(func(*base.Module,int32,int32,int32))(m,1,aS,aS)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
b6=int32(*(*uint8)(unsafe.Add(a,_consts[49])))
if b6==0{goto e
}
aT= *(*int32)(unsafe.Add(a,_consts[50]))
j= *(*int32)(unsafe.Add(a,_consts[29]))
bc= *_i64(a,uint32(j)+8)
if bc==0{goto ar
}
ae=bc
as:X= *_i32(a,uint32(aT)+16)
b7= *_i32(a,uint32(aT)+12)
aU= *_i32(a,uint32(X+(b7|base.I32_wrap_i64(ae))<<2))
if aU== -1{goto at
}
Y=aU+X
aV= *_i32(a,uint32(Y)+24)
if aV==j{aa=Y
goto r
}
C=Y
D=aV
au:dV= *_i64(a,uint32(C)+16)
if dV!=ae{goto g
}
if D==0{goto g
}
aW= *_i32(a,uint32(D)+16)
b8= *_i32(a,uint32(j)+16)
if aW!=b8{goto g
}
b9=Fn37983(m,D+20,j+20,aW)
a=m.M
if b9==0{aa=C
goto r
}
g:aX= *_i32(a,uint32(C)+12)
if aX== -1{goto av
}
Z=aX+X
aY= *_i32(a,uint32(Z)+24)
if aY!=j{C=Z
D=aY
goto au
}
aa=Z
r:g=aa
s:if g==0{goto e
}
ca=int32(*_u8(a,uint32(g)+8))
if ca!=6{goto e
}
Fn13803(m,b)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
aZ= *_i32(a,uint32(g)+8)
if aZ&65280==0{E=g
goto t
}
if aZ&255==10{goto aw
}
ab=g
ax:a2= *_i32(a,uint32(ab))
cd= *_i32(a,uint32(a2))
*_i32(a,uint32(a2))=cd+1
E=ab
t:dW= *_i64(a,uint32(E))
ce= *_i32(a,uint32(E)+8)
*_i32(a,uint32(b)+8)=ce
*_i64(a,uint32(b))=dW
e:goto aq
aj:dP=Fn13772(m,i)
a=m.M
dQ= *_i64(a,uint32(i)+8)
ad=dQ
goto ak
al:f=0
goto o
an:f=0
goto o
ao:aP= *_i32(a,uint32(f))
aQ=aP+8
bZ=int32(*_u8(a,uint32(aP)+17))
if bZ==0{B=aQ
goto p
}
W=aQ
goto ap
ar:dT=Fn13772(m,j)
a=m.M
dU= *_i64(a,uint32(j)+8)
ae=dU
goto as
at:g=0
goto s
av:g=0
goto s
aw:a0= *_i32(a,uint32(g))
a1=a0+8
cc=int32(*_u8(a,uint32(a0)+17))
if cc==0{E=a1
goto t
}
ab=a1
goto ax
P:r=b+56
af= *(*int64)(unsafe.Add(a,_consts[51]))
if af<0{goto ay
}
bd=af
az:be=0
*_i64(a,uint32(b)+32)=be
*_i64(a,uint32(b)+24)=bd
*_i64(a,uint32(b)+40)=be
ci=Fn13254(m)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
*_i32(a,uint32(b)+64)=775
*_i32(a,uint32(b)+56)=ci
ck=Fn13254(m)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
*_i32(a,uint32(b)+80)=775
*_i32(a,uint32(b)+72)=ck
ea=Fn11081(m)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
Fn11550(m,r,8929942,10,base.I64_trunc_sat_f64_s(ea))
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
dZ=int64(*_u32(a,uint32(b)+52))
Fn11550(m,r,8823800,14,dZ)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
d0=int64(*_u32(a,uint32(l1)))
Fn11550(m,r,9046906,15,d0)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
Fn11552(m,r,8927032,4,0)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
Fn11557(m,r,8592427,5,b+72)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
cs= *_i32(a,uint32(b)+56)
ct=Fn13251(m,cs,9046906,15)
a=m.M
*_i32(a,uint32(b)+88)=ct
Fn7400(m,0)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
F= *_i32(a,uint32(b))
cv=int32(*_u8(a,uint32(F)+4))
if cv&64==0{goto aA
}
aB: *(*int32)(unsafe.Add(a,_consts[31]))=F
cx=int32(*_u8(a,uint32(b)+49))
if cx==1{goto aC
}
aD:cA=0
*(*uint8)(unsafe.Add(a,_consts[52]))=uint8(cA)
goto Q
ay:dX=int64(*_u32(a,uint32(b)+52))
dY=base.I64_div_u_s(0-af*dX,int64(100))
bd=dY
goto az
aA:cw= *_i32(a,uint32(F))
*_i32(a,uint32(F))=cw+1
goto aB
aC:cy=0
*(*uint8)(unsafe.Add(a,_consts[44]))=uint8(cy)
cz=1
*(*uint8)(unsafe.Add(a,_consts[43]))=uint8(cz)
goto aD
N:Fn11555(m,b+96,8935762,8,a4)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
goto O
I:c9=1
*(*uint8)(unsafe.Add(a,_consts[36]))=uint8(c9)
da=Fn7368(m)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
if da== -1{goto u
}
dc= *(*int32)(unsafe.Add(a,_consts[53]))
if dc!=2{goto u
}
dd=int32(*(*uint8)(unsafe.Add(a,_consts[37])))
if dd!=10{goto v
}
t= *(*int32)(unsafe.Add(a,_consts[54]))
de=int32(*_u8(a,uint32(t)+16))
if de!=7{goto v
}
o= *_i32(a,uint32(t)+8)
df= *_i32(a,uint32(o))
if uint32(df)<2{goto aE
}
a6=Fn13279(m,o)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
*_i32(a,uint32(t)+16)=775
*_i32(a,uint32(t)+8)=a6
dh=int32(*_u8(a,uint32(o)+4))
if dh&64!=0{ac=a6
goto w
}
di= *_i32(a,uint32(o))
*_i32(a,uint32(o))=di-1
dj= *_i32(a,uint32(t)+8)
ac=dj
w:dk= *_i32(a,uint32(b)+16)
dl=Fn13309(m,ac,dk)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
v:dn=Fn7371(m)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
u:dp=0
*(*uint8)(unsafe.Add(a,_consts[36]))=uint8(dp)
goto i
aE:ac=o
goto w
J:Fn13803(m,b+56)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
goto K
L:dD=int32(*_u8(a,uint32(v)+4))
if dD&64!=0{goto x
}
dE= *_i32(a,uint32(v))
a8=dE-1
*_i32(a,uint32(v))=a8
if a8!=0{goto x
}
Fn11415(m,v)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
x: *_i32(a,uint32(b)+16)=0
goto M
}
func Fn7868(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,bp,b,bq,br,bs,bt,bu,bv,bw,ag,bx,aA,by,bz,c int32
var bA,bB,bC,p,N,bD,e,bE,aB,aC,aD,bF,ah,q,bG,bH int32
var O,bI,bJ,P,bK,ai,aj,aE,ak,h,al,am,an,ao,aF,aG int32
var Q,aH,aI,bL,bM,r,u,A,aJ,aK,bN,aL,aM,i,bO,bP int32
var aN,aO,R,bQ,B,S,ap,aP,aQ,C,bR,aq,aR,aS,bS,bT int32
var aT,bU,bV,T,aU,g,U,s,V,ar,aV,aW,bW,bX,D,E int32
var bY,W,aX,bZ,aY,aZ,a0,as,a1,j,a2,X,v,Y,w,a3 int32
var b0,a4,a5,k,b1,at,b2,a6,x,b3,Z,b4,b5,a7,a8,a9 int32
var l,ba,b6,F,b7,b8,bb,b9,bc,bd,ca,cb,au,y,be,cc int32
var cd,n,o,bf,aa,bg,av,bh,bi,bj,G,H,bk,bl,ce,ab int32
var ac,ad,ae,af,cf,cg,t,d,I,J,z,aw,ch,ci,cj,ck int32
var cl,cm,ax,cn,co,cp,bm,bn,K,cq,cr,ay,bo,cs,ct,L int32
var az,cu,cv,cw int64
_,_,_,_,_,_,_=bO,b4,b5,b8,cc,cd,cf
f=0
bp=m.G0
b=bp-128
m.G0=b
az=0
*_i64(a,uint32(b)+112)=az
*_i64(a,uint32(b)+96)=az
*_i64(a,uint32(b)+88)=az
bq= *_i32(a,uint32(l0)+28)
br= *(*int32)(unsafe.Add(a,_consts[55]))
*_i32(a,uint32(b)+36)=br
*_i32(a,uint32(b)+44)=b+112
*_i32(a,uint32(b)+40)=b+120
*_i32(a,uint32(b)+32)=b+124
bs=Fn11538(m,bq,8784370,b+32)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if bs== -1{L=b
goto c
}
cu= *_i64(a,uint32(b)+112)
if uint64(cu-2147483648)<=18446744069414584319{goto q
}
bv= *_i32(a,uint32(b)+124)
bw= *_i32(a,uint32(bv))
ag=bw-32
bx= *_i32(a,uint32(ag))
if bx<0{goto r
}
bz= *_i32(a,uint32(b)+120)
c=Fn7845(m,bz,ag,5952,28,8681479,b+104,b+88)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
bB= *_i32(a,uint32(b)+88)
if bB!=0{goto s
}
p= *_i32(a,uint32(ag))
N= *_i32(a,uint32(b)+112)
bD=m.G0
e=bD-528
m.G0=e
if p<0{goto t
}
bE= *(*int32)(unsafe.Add(a,_consts[56]))
if bE<=p{goto u
}
aB= *(*int32)(unsafe.Add(a,_consts[57]))
if aB==0{goto v
}
aC=aB+p*20
aD= *_i32(a,uint32(aC))
if 0<=aD{ah=aD
goto l
}
bF=int32(*_u8(a,uint32(aC)+8))
if bF!=1{ah=p
goto l
}
*(*int32)(unsafe.Add(a,_consts[58]))=8
ah= -1
l:q=ah
f:if q<0{goto w
}
bG= *(*int32)(unsafe.Add(a,_consts[59]))
if bG<=q{goto m
}
bH= *(*int32)(unsafe.Add(a,_consts[60]))
O=bH+q*12
bI=int32(*_u8(a,uint32(O)))
if bI!=1{goto m
}
bJ=int32(*_u8(a,uint32(O)+2))
if bJ!=1{goto x
}
m: *(*int32)(unsafe.Add(a,_consts[58]))=57
t=l1
d=b
I=c
J=e
z= -1
d:m.G0=J+528
*_i32(a,uint32(d)+108)=z
if z!= -1{goto y
}
K= *(*int32)(unsafe.Add(a,_consts[58]))
*(*int32)(unsafe.Add(a,_consts[61]))=K
if K<= -10001{goto z
}
cr=Fn37789(m,K)
a=m.M
ay=cr
A:if ay!=0{goto B
}
bo=9844351
C: *_i32(a,uint32(d)+20)=bo
*_i32(a,uint32(d)+16)=K
Fn10898(m,0,2,8631669,d+16)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
*_i32(a,uint32(t)+8)=2
D:Fn7815(m,d+104)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
L=d
c:m.G0=L+128
return
a:return
q: *_i64(a,uint32(b))=9223372034707292160
Fn11511(m,3,9101494,b)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
L=b
goto c
r:aA=0
Fn11514(m,aA,1,9049039,aA)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
L=b
goto c
s:Fn7814(m,b+88)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
L=b
goto c
t:q=p
goto f
u:q=p
goto f
v:q=p
goto f
w:t=l1
d=b
I=c
J=e
z= -1
goto d
x:P=0
*_i32(a,uint32(e)+12)=P
*_i32(a,uint32(e)+8)=P
*_i32(a,uint32(e)+4)=P
bK= *_i32(a,uint32(c)+16)
if bK==P{ak=f
h=f
goto g
}
ai= *_i32(a,uint32(c)+20)
if ai==0{ak=f
h=f
goto g
}
if 32768<uint32(ai){goto E
}
aj=(ai<<1+6)&262136
F:aE=Fn38022(m,aj)
a=m.M
if aE!=0{ak=aj
h=aE
goto g
}
t=l1
d=b
I=c
J=e
z= -1
goto d
g:al= *_i32(a,uint32(c)+8)
am= *_i32(a,uint32(c)+12)
if am!=1{goto G
}
bL= *_i32(a,uint32(al)+4)
bM= *_i32(a,uint32(al))
r=bL
u=bM
A=f
h:aJ=2147483647
if uint32(aJ)<=uint32(r){goto H
}
aK=r
I:bN=int32(*_u8(a,uint32(O)+1))
aL=1
aM=4
i=m.Gophper.Sock_recvmsg(m,q,u,aK,bN<<6&64|(N<<7&256|(N<<(uint(aL)%32)&2|(int32(uint32(N)>>(uint(aM)%32))&aL|N&-20))),e+16,int32(511),e+12,h,ak,e+8,e+aM)
a=m.M
if i<0{goto J
}
aN=0
aO= *_i32(a,uint32(c)+12)
if base.B2i32(A==aN)|base.B2i32(aO<=aN)!=0{goto i
}
if uint32(i)<uint32(r){goto K
}
R=r
L:if R==0{goto i
}
bQ= *_i32(a,uint32(c)+8)
B=0
S=bQ
ap=1
M:aP= *_i32(a,uint32(S+4))
aQ=R-B
if uint32(aP)<uint32(aQ){goto N
}
C=aQ
O:if C!=0{goto P
}
aq=B
Q:if aO<=ap{goto i
}
if uint32(aq)<uint32(R){B=aq
S=S+8
ap=ap+1
goto M
}
i:aR= *_i32(a,uint32(c))
if aR!=0{goto R
}
S: *_i32(a,uint32(c)+4)=0
T:aT= *_i32(a,uint32(e)+4)
*_i32(a,uint32(c)+24)=aT<<4&16|aT&-260
bU= *_i32(a,uint32(c)+16)
if bU!=0{goto U
}
T=0
V:if h!=0{goto W
}
X: *_i32(a,uint32(c)+20)=0
ab=l1
ac=b
ad=c
ae=e
af=i
j:if A!=0{goto Y
}
Z:Fn38023(m,h)
a=m.M
t=ab
d=ac
I=ad
J=ae
z=af
goto d
E:aj=65536
goto F
n:Fn38023(m,h)
a=m.M
t=l1
d=b
I=c
J=e
z= -1
goto d
aa: *(*int32)(unsafe.Add(a,_consts[58]))=28
goto n
G:if am<=0{goto ab
}
an=0
ao=al+4
aF=am
ac:aG= *_i32(a,uint32(ao))
if uint32(an^2147483647)<uint32(aG){goto aa
}
Q=an+aG
aH=aF-1
if aH!=0{an=Q
ao=ao+8
aF=aH
goto ac
}
if Q==0{goto ad
}
aI=Fn38022(m,Q)
a=m.M
if aI!=0{r=Q
u=aI
A=1
goto h
}
goto n
ab:r=0
u=f
A=f
goto h
ad:r=0
u=f
A=f
goto h
H:aK=aJ
goto I
J:if i== -27{goto ae
}
af: *(*int32)(unsafe.Add(a,_consts[58]))=0-i
ab=l1
ac=b
ad=c
ae=e
af= -1
goto j
ae:bO=Fn14117(m)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
goto af
K:R=i
goto L
N:C=aP
goto O
P:if C!=0{goto ag
}
ah:aq=B+C
goto Q
ag:bR= *_i32(a,uint32(S))
base.MemoryCopy(m,bR,B+u,C)
goto ah
ai:bS= *_i32(a,uint32(O)+4)
Fn14027(m,e+16,aS,bS,aR,c+4)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
goto T
R:aS= *_i32(a,uint32(e)+12)
if aS!=0{goto ai
}
goto S
U:bV= *_i32(a,uint32(c)+20)
T=bV
goto V
aj:g=h
U=f
s=f
ak:V=T-s
ar=12
aV=V-ar
aW=0
bW=base.B2i32(uint32(V)<uint32(ar))
if bW==aW{goto al
}
D=aW
am:if uint32(V)<uint32(aV){goto an
}
E=aV
ao:bY= *_i32(a,uint32(g))
W=bY-12
aX= *_i32(a,uint32(g)+4)
if aX!=2147483647{goto ap
}
aq:bZ= *_i32(a,uint32(g)+8)
if bZ!=1{goto o
}
aY=int32(uint32(W)>>3)
if aY==0{G=U
H=s
goto k
}
aZ=12
a0=0
as=a0
a1=U
j=a0
ar:a2=g+aZ+as<<3
X= *_i32(a,uint32(a2))
if X<0{goto as
}
k=Fn14064(m,8511363,67108864,0)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
if k<0{goto at
}
at= *(*int32)(unsafe.Add(a,_consts[59]))
if k<at{goto au
}
if at!=0{goto av
}
a6=64
aw:x=a6
ax:if x<=k{x=x<<1
goto ax
}
b3= *(*int32)(unsafe.Add(a,_consts[60]))
Z=Fn38025(m,b3,x*12)
a=m.M
if Z==0{goto ay
}
a7= *(*int32)(unsafe.Add(a,_consts[59]))
a8=(x-a7)*12
if a8!=0{goto az
}
aA: *(*int32)(unsafe.Add(a,_consts[59]))=x
*(*int32)(unsafe.Add(a,_consts[60]))=Z
a9=Z
aB:l=a9+k*12
*_i64(a,uint32(l))=0
ba=0
*_i32(a,uint32(l)+8)=ba
b6=1
*_u8(a,uint32(l))=uint8(b6)
F=m.Gophper.Sock_adopt(m,X,k)
a=m.M
if F<ba{goto aC
}
*_u8(a,uint32(l)+2)=uint8(base.B2i32(F==0))
if F!=0{goto aD
}
*_i32(a,uint32(l)+4)=3
au=6
p: *_i32(a,uint32(l)+8)=au
y=k
e:be=j+1
if uint32(E)<uint32(be<<2){goto aE
}
*_i32(a,uint32(D+aZ+j<<2))=y
n=a1
o=be
b:bf=as+1
if aY!=bf{as=bf
a1=n
j=o
goto ar
}
if o==0{G=n
H=s
goto k
}
av=o<<2
bh=n
aF: *_i32(a,uint32(D))=av+12
cv= *_i64(a,uint32(g)+4)
*_i64(a,uint32(D)+4)=cv
bi=(av+15)&-4+s
if uint32(bi)<uint32(T){goto aG
}
bj=T
aH:G=bh
H=bj
k:bk= *_i32(a,uint32(g))
if 12<=uint32(bk){goto aI
}
aJ: *_i32(a,uint32(c)+20)=H
if G&1==0{ab=l1
ac=b
ad=c
ae=e
af=i
goto j
}
ce= *_i32(a,uint32(c)+24)
*_i32(a,uint32(c)+24)=ce|8
ab=l1
ac=b
ad=c
ae=e
af=i
goto j
W:aU= *_i32(a,uint32(e)+8)
if 11<uint32(aU){goto aj
}
goto X
al:bX= *_i32(a,uint32(c)+16)
D=bX+s
goto am
an:E=0
goto ao
o:if uint32(V)<uint32(ar){goto aK
}
if uint32(W)<uint32(E){goto aL
}
aa=E
aM:if aa!=0{goto aN
}
aO:av=aa
bh=base.B2i32(uint32(E)<uint32(W))|U
goto aF
ap:if aX!=1{goto o
}
*_i32(a,uint32(g)+4)=2147483647
goto aq
at:cd=m.Gophper.Sock_adopt(m,X,int32(-1))
a=m.M
n=1
o=j
goto b
as:v= *_i32(a,uint32(a2)+4)
if v<0{goto aP
}
Y= *(*int32)(unsafe.Add(a,_consts[62]))
if Y<=0{y=v
goto e
}
w=0
a3=Y
aQ:b0= *_i32(a,uint32(w)+uint32(_consts[63]))
if v!=b0{goto aR
}
*(*int32)(unsafe.Add(a,_consts[62]))=Y-1
a5=Y<<2-w-4
if a5==0{y=v
goto e
}
base.MemoryCopy(m,w+28118912,w+28118916,a5)
y=v
goto e
aP:n=1
o=j
goto b
aR:a4=a3-1
if a4!=0{w=w+4
a3=a4
goto aQ
}
y=v
goto e
au:b2= *(*int32)(unsafe.Add(a,_consts[60]))
a9=b2
goto aB
av:a6=at
goto aw
ay:b4=m.Gophper.Sock_adopt(m,X,int32(-1))
a=m.M
b5=Fn37744(m,k)
a=m.M
n=1
o=j
goto b
az:base.MemoryFill(m,Z+a7*12,int32(0),a8)
goto aA
aC:b7=0
*_u8(a,uint32(l))=uint8(b7)
b8=Fn37744(m,k)
a=m.M
n=1
o=j
goto b
aD:bb=int32(uint32(F)>>8)-1
if uint32(bb)<=9{goto aS
}
bc=0
aT: *_i32(a,uint32(l)+4)=bc
bd=(F-1)&255
if 4<uint32(bd){au=0
goto p
}
ca= *_i32(a,uint32(bd<<2)+uint32(_consts[64]))
cb= *_i32(a,uint32(ca))
au=cb
goto p
aS:b9=int32(*_u8(a,uint32(bb)+uint32(_consts[65])))
bc=b9
goto aT
aE:cc=Fn14042(m,y)
a=m.M
n=1
o=j
goto b
aK:G=1
H=s
goto k
aL:aa=W
goto aM
aN:bg=12
base.MemoryCopy(m,D+bg,g+bg,aa)
goto aO
aG:bj=bi
goto aH
aI:bl=(bk+3)& -4
if uint32(bl+12)<uint32(aU+h-g){g=g+bl
U=G
s=H
goto ak
}
goto aJ
Y:cf=28254668
cg= *(*int32)(unsafe.Add(a,_consts[58]))
Fn38023(m,u)
a=m.M
*(*int32)(unsafe.Add(a,_consts[58]))=cg
goto Z
y: *_i32(a,uint32(d)+68)=0
*_i64(a,uint32(d)+60)=0
*_i32(a,uint32(d)+52)=12
*_i32(a,uint32(d)+48)=8510794
*_i32(a,uint32(d)+56)=d+108
aw=Fn7846(m,I,5953,8681479,d+48,d+88,d+72)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
ci= *_i32(a,uint32(d)+120)
Fn13803(m,ci)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
ck= *_i32(a,uint32(d)+88)
if ck==0{goto aU
}
Fn7814(m,d+88)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
cp= *_i32(a,uint32(d)+120)
bm=cp
bn=2
aV: *_i32(a,uint32(bm)+8)=bn
*_i32(a,uint32(t)+8)=4
cw=int64(*_i32(a,uint32(d)+108))
*_i64(a,uint32(t))=cw
goto D
aU:cl= *_i32(a,uint32(aw)+8)
cm= *_i32(a,uint32(aw))
ax= *_i32(a,uint32(d)+120)
cn= *_i32(a,uint32(aw)+4)
*_i32(a,uint32(ax)+4)=cn
*_i32(a,uint32(ax))=cm
bm=ax
bn=cl
goto aV
z:cq=Fn14059(m,-10000-K)
a=m.M
ay=cq
goto A
B:bo=ay
goto C
}
func Fn9448(m*base.Module,l0 int32,l1 int32){a:=m.M
var N,aP,aQ,aR,b,aS,aT,aU,aV,aW,aX,aY,aZ,a0,a1,a2 int32
var a3,a4,a5,a6,a7,a8,O,a9,ba,bb,bc,bd,be,bf,bg,bh int32
var bi,c,x,bj,bk,bl,bm,y,P,bn,bo,bp,bq,br,bs,bt int32
var Q,z,bu,R,S,h,s,bv,bw,p,T,U,bx,by,bz,bA int32
var bB,bC,bD,bE,bF,bG,bH,bI,bJ,bK,V,A,bL,W,bM,bN int32
var bO,bP,bQ,bR,k,X,bS,bT,i,Y,Z,bU,bV,d,bW,aa int32
var bX,bY,e,bZ,B,ab,ac,C,ad,ae,D,b0,af,b1,b2,ag int32
var E,b3,b4,b5,b6,b7,b8,ah,b9,ai,t,ca,g,aj,ak,u int32
var cb,cc,q,al,am,cd,f,l,ce,j,F,an,cf,cg,ao,ap int32
var G,ch,ci,aq,cj,r,ar,ck,cl,as,at,cm,v,cn,co,au int32
var av,aw,cp,w,ax,cq,ay,cr,az,aA,aB,H,I,cs,n,ct int32
var aC,J,aD,cu,cv,cw,cx,cy,cz,cA,cB,cC,K,aE,cD,cE int32
var cF,cG,cH,cI,cJ,cK,cL,cM,cN,cO,o,cP,cQ,cR,aF,cS int32
var aG,cT,cU,aH,cV,cW,aI,cX,cY,cZ,c0,c1,c2,aJ,c3,c4 int32
var c5,c6,c7,c8,c9,da,aK,db,dc,L,aL,dd,aM,de,df,dg int32
var dh,di,dj,dk,dl,dm,dn,do,dp,dq,dr int32
var ds,dt,du,aN,dv,aO,dw,dx,dy,dz int64
var dA float64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=aS,aV,aX,aZ,a1,a3,a7,ba,bf,bh,bj,bq,bs,bz,bB,bD
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=bG,bI,bO,bQ,bU,b5,cv,cx,cz,cB,cE,cG,cJ,cM,cQ,cZ
_,_,_,_,_,_,_=c4,c6,de,di,dm,do,dq
N=0
aP=m.G0
aQ=m.G4
if aP-aQ<65536{goto q
}
aR=m.G0
b=aR-432
m.G0=b
if 2<=l1{goto r
}
s:aU=int32(*_u8(a,uint32(l0)+8))
switch aU-1{case 0:goto t
case 1:goto u
case 2:goto v
case 3:goto w
case 4:goto x
case 5:goto y
case 6:goto z
case 7:goto A
case 8:goto B
case 9:goto C
default:}
dq=Fn10962(m,9793684,10)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
b:m.G0=b+432
return
q:base.Wasm_trap_unreachable()
for{}
r: *_i32(a,uint32(b)+420)=32
*_i32(a,uint32(b)+416)=l1-1
aS=Fn10895(m,9135780,b+416)
a=m.M
aT=m.ExcPending
if aT==0{goto s
}
a:return
C:dg= *_i32(a,uint32(l0))
dh= *_i32(a,uint32(dg))
*_i32(a,uint32(b)+400)=dh
di=Fn10895(m,9720870,b+400)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
dk= *_i32(a,uint32(l0))
Fn9448(m,dk+8,l1+2)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
if 2<=l1{goto D
}
h:do=Fn10962(m,9720376,2)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
goto b
B:da= *_i32(a,uint32(l0))
dy=int64(*_i32(a,uint32(da)+16))
aK=Fn13327(m,28094152,dy)
a=m.M
if aK==0{goto E
}
db= *_i32(a,uint32(aK))
dc= *_i32(a,uint32(db)+8)
L=dc
F:aL= *_i32(a,uint32(l0))
dz= *_i64(a,uint32(aL)+8)
dd= *_i32(a,uint32(aL))
*_i32(a,uint32(b)+380)=dd
if L!=0{goto G
}
aM=8707961
H: *_i32(a,uint32(b)+376)=aM
*_i64(a,uint32(b)+368)=dz
de=Fn10895(m,9823537,b+368)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
goto b
A:k= *_i32(a,uint32(l0))
X= *_i32(a,uint32(k)+16)
bS=int32(*_u8(a,uint32(X)+19))
if bS&64!=0{goto I
}
i=0
J:if i!=0{goto K
}
Z= *_i32(a,uint32(k)+4)
if Z&32==0{goto L
}
M:bU=Fn10962(m,9823275,12)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
goto b
z:c= *_i32(a,uint32(l0))
x= *_i32(a,uint32(c)+4)
if x&64==0{goto N
}
O:bm=int32(*_u8(a,uint32(c)+8))
if bm&4!=0{goto P
}
y=9844351
Q:P= *_i32(a,uint32(c)+24)
bn=int32(*_u8(a,uint32(l0)+9))
if bn!=0{goto R
}
*_i32(a,uint32(b)+132)=y
*_i32(a,uint32(b)+128)=P
bs=Fn10895(m,9720540,b+128)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
S:Q= *_i32(a,uint32(c)+20)
if Q!=0{goto T
}
U:A= *_i32(a,uint32(c)+4)
if A&64!=0{goto e
}
*_i32(a,uint32(c)+4)=A& -97
bL= *_i32(a,uint32(c))
W=bL-1
*_i32(a,uint32(c))=W
if W==0{goto V
}
if A&-1008!=0{goto e
}
Fn13207(m,c)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
e:if 2<=l1{goto W
}
X:bQ=Fn10962(m,9720376,2)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
goto b
y:a5= *_i32(a,uint32(l0))
a6= *_i32(a,uint32(a5)+16)
*_i32(a,uint32(b)+48)=a6
a7=Fn10895(m,9599209,b+48)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
O= *_i32(a,uint32(l0))
a9= *_i32(a,uint32(O)+16)
ba=Fn10962(m,O+20,a9)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
bc=int32(*_u8(a,uint32(l0)+9))
if bc!=0{goto Y
}
bh=Fn10962(m,9766295,11)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
goto b
x:dA= *_f64(a,uint32(l0))
dt= *(*int64)(unsafe.Add(a,_consts[66]))
*_u32(a,uint32(b)+16)=uint32(dt)
*_f64(a,uint32(b)+24)=dA
a3=Fn10895(m,9825446,b+16)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
goto b
w:ds= *_i64(a,uint32(l0))
*_i64(a,uint32(b))=ds
a1=Fn10895(m,9824966,b)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
goto b
t:aZ=Fn10962(m,9776186,5)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
goto b
v:aX=Fn10962(m,9824712,11)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
goto b
u:aV=Fn10962(m,9824726,12)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
goto b
Y:bd= *_i32(a,uint32(l0))
be= *_i32(a,uint32(bd))
*_i32(a,uint32(b)+32)=be
bf=Fn10895(m,9823579,b+32)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
goto b
N:if x&32==0{*_i32(a,uint32(c)+4)=x|32
bl= *_i32(a,uint32(c))
*_i32(a,uint32(c))=bl+1
goto O
}
bj=Fn10962(m,9823275,12)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
goto b
P:y=9607023
goto Q
R:bo= *_i32(a,uint32(l0))
bp= *_i32(a,uint32(bo))
*_i32(a,uint32(b)+148)=y
*_i32(a,uint32(b)+144)=P
*_i32(a,uint32(b)+152)=bp-1
bq=Fn10895(m,9720379,b+144)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
goto S
T:z=l1+1
bu= *_i32(a,uint32(c)+16)
R=0
S=Q
h=bu
s=N
Z:bv=int32(*_u8(a,uint32(c)+8))
if bv&4!=0{goto aa
}
bw= *_i32(a,uint32(h)+24)
du= *_i64(a,uint32(h)+16)
p=bw
T=s
aN=du
U=h+32
ab:bx=int32(*_u8(a,uint32(h)+8))
if bx==0{goto i
}
by= *(*int32)(unsafe.Add(a,_consts[67]))
if uint32(b)<=uint32(by){goto ac
}
if p==0{goto ad
}
*_i32(a,uint32(b)+100)=32
*_i32(a,uint32(b)+96)=z
bD=Fn10895(m,9595559,b+96)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
bF= *_i32(a,uint32(p)+16)
bG=Fn10962(m,p+20,bF)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
bI=Fn10895(m,9790130,0)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
ae:Fn9448(m,h,l1+2)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
i:V=S-1
if V!=0{R=p
S=V
h=U
s=T
goto Z
}
goto U
aa:p=R
T=s+1
aN=base.I64_extend_i32_u(s)
U=h+16
goto ab
ac: *_i32(a,uint32(b)+116)=32
*_i32(a,uint32(b)+112)=z
bz=Fn10895(m,8693794,b+112)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
goto i
ad: *_i64(a,uint32(b)+88)=aN
*_i32(a,uint32(b)+84)=32
*_i32(a,uint32(b)+80)=z
bB=Fn10895(m,9790117,b+80)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
goto ae
V:Fn13802(m,c)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
goto e
W: *_i32(a,uint32(b)+68)=32
*_i32(a,uint32(b)+64)=l1-1
bO=Fn10895(m,9135780,b- -64)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
goto X
j:d=Fn13592(m,l0,0)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
aa= *_i32(a,uint32(l0))
bX= *_i32(a,uint32(aa)+20)
bY= *_i32(a,uint32(bX)+68)
e=m.T0[bY].(func(*base.Module,int32)int32)(m,aa)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
B= *_i32(a,uint32(l0))
ab= *_i32(a,uint32(B)+12)
if 1073741824<=uint32(ab){goto af
}
C=9844351
ag:ad= *_i32(a,uint32(B)+8)
if d!=0{goto ah
}
cY= *_i32(a,uint32(B))
*_i32(a,uint32(b+192))=cY
*_i32(a,uint32(b)+188)=0
*_i32(a,uint32(b)+184)=ad
*_i32(a,uint32(b)+176)=C
*_i32(a,uint32(b)+180)=e
cZ=Fn10895(m,9720406,b+176)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
c1=int32(*_u8(a,uint32(e)+4))
if c1&64!=0{goto d
}
c2= *_i32(a,uint32(e))
aJ=c2-1
*_i32(a,uint32(e))=aJ
if aJ!=0{goto d
}
Fn11415(m,e)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
d:if 2<=l1{goto ai
}
aj:c6=Fn10962(m,9720376,2)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
if i!=0{goto ak
}
c9= *_i32(a,uint32(k)+4)
*_i32(a,uint32(k)+4)=c9& -33
goto b
L: *_i32(a,uint32(k)+4)=Z|32
goto j
I:bT= *_i32(a,uint32(X)+24)
i=k+bT<<4+44
goto J
K:Y= *_i32(a,uint32(i))
if Y&32!=0{goto M
}
*_i32(a,uint32(i))=Y|32
goto j
af:if ab&1073741824!=0{goto al
}
ac=9604173
am:C=ac
goto ag
al:ac=9603528
goto am
ah:ae= *_i32(a,uint32(d)+8)
if ae&32!=0{goto an
}
af=28089216
if af==d{goto ao
}
b2= *_i32(a,uint32(d)+24)
ag=b2
ap:E=ag
k:b3= *_i32(a,uint32(l0))
b4= *_i32(a,uint32(b3))
*_i32(a,uint32(b+352))=b4
*_i32(a,uint32(b)+348)=E
*_i32(a,uint32(b)+344)=ad
*_i32(a,uint32(b)+336)=C
*_i32(a,uint32(b)+340)=e
b5=Fn10895(m,9720406,b+336)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
b7=int32(*_u8(a,uint32(e)+4))
if b7&64!=0{goto l
}
b8= *_i32(a,uint32(e))
ah=b8-1
*_i32(a,uint32(e))=ah
if ah!=0{goto l
}
Fn11415(m,e)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
l:ai= *_i32(a,uint32(d)+20)
if ai!=0{goto aq
}
ar:cV=int32(*_u8(a,uint32(d)+4))
if cV&64!=0{goto d
}
cW= *_i32(a,uint32(d))
aI=cW-1
*_i32(a,uint32(d))=aI
if aI!=0{goto d
}
Fn13315(m,d)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
goto d
an:D=Fn13273(m,d)
a=m.M
b0= *_i32(a,uint32(d)+24)
if D!=b0{ag=D
goto ap
}
*_i32(a,uint32(d)+8)=ae& -33
E=D
goto k
ao:b1=Fn13273(m,af)
a=m.M
E=b1
goto k
aq:t=l1+1
ca= *_i32(a,uint32(d)+16)
g=ca
aj=0
ak=ai
u=N
as:cb=int32(*_u8(a,uint32(d)+8))
if cb&4!=0{goto at
}
cc= *_i32(a,uint32(g)+24)
dv= *_i64(a,uint32(g)+16)
q=cc
aO=dv
al=u
am=g+32
au:cd=int32(*_u8(a,uint32(g)+8))
switch cd{case 0:goto c
default:n=g
case 12:goto av
}
f:ct=int32(*_u8(a,uint32(n)+8))
if ct==0{goto c
}
aC=n
J=0
aD=n+8
aw:cu= *(*int32)(unsafe.Add(a,_consts[67]))
if uint32(b)<=uint32(cu){goto ax
}
if q==0{goto ay
}
cz=Fn11837(m,q,b+424,b+428,0)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
*_i32(a,uint32(b)+308)=32
*_i32(a,uint32(b)+304)=t
cB=Fn10895(m,9165870,b+304)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
K= *_i32(a,uint32(b)+424)
if K!=0{goto az
}
cI= *_i32(a,uint32(b)+428)
*_i32(a,uint32(b)+256)=cI
cJ=Fn10895(m,9594495,b+256)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
m:cL= *(*int32)(unsafe.Add(a,_consts[68]))
cM=m.T0[cL].(func(*base.Module,int32,int32)int32)(m,9790131,4)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
aA:if J==0{goto n
}
cO=int32(*_u8(a,uint32(aD)))
if cO!=0{goto n
}
dx= *_i64(a,uint32(J)+24)
*_i64(a,uint32(b)+232)=dx
o=Fn11835(m,b+232)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
*_i32(a,uint32(b)+216)=o
*_i32(a,uint32(b)+212)=32
*_i32(a,uint32(b)+208)=t
cQ=Fn10895(m,9825264,b+208)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
aF= *_i32(a,uint32(o)+4)
if aF&64!=0{goto c
}
cS= *_i32(a,uint32(o))
aG=cS-1
*_i32(a,uint32(o))=aG
if aG!=0{goto c
}
if aF&128!=0{goto aB
}
Fn11415(m,o)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
c:aH=ak-1
if aH!=0{g=am
aj=q
ak=aH
u=al
goto as
}
goto ar
at:q=aj
aO=base.I64_extend_i32_u(u)
al=u+1
am=g+16
goto au
av:f= *_i32(a,uint32(g))
if q==0{n=f
goto f
}
l= *_i32(a,uint32(l0))
ce=int32(*_u8(a,uint32(l)+15))
if ce&64!=0{goto aC
}
cn= *_i32(a,uint32(l)+16)
co= *_i32(a,uint32(cn)+224)
au= *_i32(a,uint32(co+(f-l-32)>>2))
if au!=0{I=au
goto aD
}
av= *_i32(a,uint32(l)+16)
aw= *_i32(a,uint32(av)+124)
if aw!=0{goto aE
}
aF:aB=0
aG:H=aB
aH:if H==0{n=f
goto f
}
I=H
aD:cs= *_i32(a,uint32(I)+28)
if cs&33554431==0{n=f
goto f
}
aC=f
J=I
aD=f+8
goto aw
aC:j=l
aI:F=(f-j-32)>>4
if F<0{goto o
}
an= *_i32(a,uint32(j)+16)
cf= *_i32(a,uint32(an)+24)
if cf<=F{goto o
}
cg= *_i32(a,uint32(an)+224)
ao= *_i32(a,uint32(cg+F<<2))
if ao==0{at=j
goto p
}
v=ao
g:H=v
goto aH
p:cm=Fn13597(m,at,f)
a=m.M
v=cm
goto g
aJ:ck= *_i32(a,uint32(r)+16)
cl= *_i32(a,uint32(ck)+224)
as= *_i32(a,uint32(cl+(f-r-32)>>2))
if as!=0{v=as
goto g
}
at=r
goto p
o:ap=0
G= *_i32(a,uint32(j)+12)
if G<ap{v=ap
goto g
}
if 1073741824<=uint32(G){goto aK
}
r=j
ar=G
aL:if ar&1073741824!=0{j=r
goto aI
}
goto aJ
aK:dw=int64(*_u32(a,uint32(j)+8))
ch=Fn13327(m,28089768,dw)
a=m.M
ci= *_i32(a,uint32(ch))
aq= *_i32(a,uint32(ci))
cj= *_i32(a,uint32(aq)+12)
r=aq
ar=cj
goto aL
aE:cp= *_i32(a,uint32(av)+120)
w=cp
ax=aw<<5
aM:cq=int32(*_u8(a,uint32(w+8)))
if cq!=0{goto aN
}
aO:az=32
aA=ax-az
if aA!=0{w=w+az
ax=aA
goto aM
}
goto aF
aN:ay= *_i32(a,uint32(w))
cr= *_i32(a,uint32(ay))
if cr==f-l{aB=ay
goto aG
}
goto aO
ax: *_i32(a,uint32(b)+324)=32
*_i32(a,uint32(b)+320)=t
cv=Fn10895(m,8693794,b+320)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
goto c
ay: *_i64(a,uint32(b)+248)=aO
*_i32(a,uint32(b)+244)=32
*_i32(a,uint32(b)+240)=t
cx=Fn10895(m,9790117,b+240)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
goto aA
az:aE= *_i32(a,uint32(b)+428)
cD=int32(*_u8(a,uint32(K)))
if cD==42{goto aP
}
*_i32(a,uint32(b)+292)=K
*_i32(a,uint32(b)+288)=aE
cG=Fn10895(m,8890921,b+288)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
goto m
aP: *_i32(a,uint32(b)+272)=aE
cE=Fn10895(m,9037279,b+272)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
goto m
n:Fn9448(m,aC,l1+2)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
goto c
aB:Fn38023(m,o)
a=m.M
goto c
ai: *_i32(a,uint32(b)+164)=32
*_i32(a,uint32(b)+160)=l1-1
c4=Fn10895(m,9135780,b+160)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
goto aj
ak:c8= *_i32(a,uint32(i))
*_i32(a,uint32(i))=c8& -33
goto b
E:L=0
goto F
G:aM=L
goto H
D: *_i32(a,uint32(b)+388)=32
*_i32(a,uint32(b)+384)=l1-1
dm=Fn10895(m,9135780,b+384)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
goto h
goto h
}
func Fn10772(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aU,aV,aW,b,P,j,k,aX,aY,aZ,a0,Q,a1,a2,a3,A int32
var a4,a5,a6,a7,a8,R,S,a9,T,U,ba,V,bb,bc,bd,W int32
var be,bf,bg,bh,X,bi,bj,bk,Y,l,bl,d,n,e,Z,o int32
var bm,aa,ab,bn,bo,bp,bq,br,B,ac,bs,bt,bu,ad,bv,bw int32
var bx,by,bz,bA,ae,af,bB,bC,bD,p,bE,bF,bG,bH,bI,C int32
var bJ,ag,ah,bK,ai,bL,bM,aj,bN,bO,bP,bQ,bR,ak,bS,D int32
var al,bT,bU,bV,bW,bX,bY,bZ,b0,b1,b2,am,b3,b4,an,b5 int32
var b6,b7,b8,b9,ao,ca,E,ap,cb,cc,cd,ce,q,F,aq,ar int32
var cf,cg,ch,ci,cj,ck,cl,cm,cn,co,as,g,at,cp,au,av int32
var cq,cr,cs,aw,r,ct,s,cu,ax,ay,cv,cw,cx,t,cy,cz int32
var az,aA,aB,cA,cB,cC,cD,cE,cF,cG,aC,cH,cI,cJ,u,aD int32
var v,cK,w,cL,aE,cM,cN,aF,x,cO,y,cP,aG,cQ,cR,cS int32
var aH,cT,cU,cV,cW,cX,cY,G,cZ,c0,aI,c1,f,c2,c3,c4 int32
var c5,c6,c7,c8,c9,da,db,dc,dd,H,i,aJ,de,df,dg,dh int32
var di,dj,dk,I,dl,dm,dn,J,do,dp,dq,dr,ds,K,dt,du int32
var dv,aK,z,dw,aL,h,aM,L,dx,aN,N,dy,aO,dz,aP,dA int32
var O,dB,dC,dD,c,dE,aQ,dF int32
var dG,aR,aS,dH,dI,dJ,dK,dL,dM,dN,dO,aT,dP,dQ,dR int64
_,_,_,_,_=bo,bz,b1,c7,dC
aU=m.G0
aV=m.G4
if aU-aV<65536{goto r
}
aW=m.G0
b=aW-1168
m.G0=b
if l1!=0{goto s
}
j=0
k=0
t:aX=base.B2i32(k==0)
aY= *_i32(a,uint32(l0)+8)
aZ= *_i32(a,uint32(aY)+36)
m.T0[aZ].(func(*base.Module,int32))(m,b+552)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
Q= *_i32(a,uint32(l0)+88)
a1= *_i32(a,uint32(Q)+24)
a2= *_i32(a,uint32(a1)+4)
m.T0[a2].(func(*base.Module,int32))(m,Q)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
A=1
a4= *_i32(a,uint32(b)+560)
a5= *_i32(a,uint32(a4))
a6=m.T0[a5].(func(*base.Module,int32,int32)int32)(m,l0,b+552)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if a6==1{goto u
}
T= *_i32(a,uint32(b)+1128)
if T!=0{goto v
}
bh= *_i32(a,uint32(l0)+136)
*_i32(a,uint32(bh)+520)=0
dG= *_i64(a,uint32(b)+568)
aR=1
aS=dG+aR
if uint64(aS)<=uint64(aR){goto w
}
aE= *_i32(a,uint32(l0)+128)
if aE!=0{goto x
}
y:aF=int32(*(*uint8)(unsafe.Add(a,_consts[69])))
if aF!=1{goto e
}
x= *(*int32)(unsafe.Add(a,_consts[70]))
if x==0{goto e
}
cO= *_i32(a,uint32(x))
if cO==21{goto e
}
dN= *_i64(a,uint32(x)+176)
*_i64(a,uint32(x)+176)=dN+1
e:if aF==0{goto f
}
y= *_i32(a,uint32(l0)+788)
if y==0{goto f
}
cP= *_i32(a,uint32(y))
if cP==21{goto f
}
dO= *_i64(a,uint32(y)+176)
*_i64(a,uint32(y)+176)=dO+1
f:aG= *_i32(a,uint32(l0)+88)
cQ= *_i32(a,uint32(aG)+24)
cR= *_i32(a,uint32(cQ))
m.T0[cR].(func(*base.Module,int32))(m,aG)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
aH= *_i32(a,uint32(l0)+88)
cT= *_i32(a,uint32(aH)+24)
cU= *_i32(a,uint32(cT)+4)
m.T0[cU].(func(*base.Module,int32))(m,aH)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
*_i32(a,uint32(l0)+708)=1
cW= *_i32(a,uint32(l0)+704)
cX= *_i32(a,uint32(cW)+4)
m.T0[cX].(func(*base.Module,int32,int32))(m,l0+700,4)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
aT= *_i64(a,uint32(b)+568)
G=base.I32_wrap_i64(aT)
*_i32(a,uint32(l0)+720)=G
if k==0{goto z
}
f= *_i32(a,uint32(j)+28)
if f==0{goto A
}
dP=int64(*_u32(a,uint32(f)+8))
if aT==dP{goto B
}
c6= *_i32(a,uint32(f)+108)
c7=m.T0[c6].(func(*base.Module,int32,int32)int32)(m,f,1)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
c9= *_i32(a,uint32(b)+568)
da= *_i32(a,uint32(l0)+864)
db= *_i32(a,uint32(da)+188)
dc=m.T0[db].(func(*base.Module,int32)int32)(m,c9)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
H=dc
C: *_i32(a,uint32(j)+28)=H
i=H
D:if i!=0{goto E
}
aJ= *_i32(a,uint32(l0)+136)
de= *(*int32)(unsafe.Add(a,_consts[71]))
df= *_i32(a,uint32(aJ)+556)
dg= *_i32(a,uint32(df)+4)
m.T0[dg].(func(*base.Module,int32,int32,int32,int32))(m,aJ,2008,9431854,de)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
c=1
b:dE= *_i32(a,uint32(b)+560)
aQ= *_i32(a,uint32(dE)+8)
if aQ!=0{goto F
}
k:m.G0=b+1168
return c
r:base.Wasm_trap_unreachable()
for{}
s:P= *_i32(a,uint32(l1))
j=P
k=P
goto t
a:return 0
u:a8= *_i32(a,uint32(l0)+136)
R= *_i32(a,uint32(a8)+520)
if R==2006{c=A
goto b
}
if R==4031{c=A
goto b
}
S=0
Fn10898(m,S,2,8678032,S)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
c=A
goto b
v:U= *_i32(a,uint32(l0)+88)
ba= *_i32(a,uint32(U)+4)
*_i32(a,uint32(U)+4)=ba& -9
V= *_i32(a,uint32(l0)+136)
bb= *_i32(a,uint32(V)+556)
bc= *_i32(a,uint32(bb)+4)
m.T0[bc].(func(*base.Module,int32,int32,int32,int32))(m,V,T,b+1121,b+608)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
W=1
be= *_i32(a,uint32(l0)+704)
bf= *_i32(a,uint32(be)+4)
m.T0[bf].(func(*base.Module,int32,int32))(m,l0+700,W)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
c=W
goto b
w:if base.I32_wrap_i64(aS)!=1{goto G
}
ax=0
*_i32(a,uint32(l0)+720)=ax
*_i32(a,uint32(l0)+708)=ax
ay= *_i32(a,uint32(l0)+88)
cv= *_i32(a,uint32(ay)+24)
cw= *_i32(a,uint32(cv))
m.T0[cw].(func(*base.Module,int32))(m,ay)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
t= *_i32(a,uint32(l0)+88)
cy=int32(*_u16(a,uint32(b)+576))
*_i32(a,uint32(t))=cy
cz=int32(*_u16(a,uint32(b)+578))
*_i32(a,uint32(t)+4)=cz
dJ= *_i64(a,uint32(b)+584)
*_i64(a,uint32(t)+8)=dJ
dK= *_i64(a,uint32(b)+592)
*_i64(a,uint32(t)+16)=dK
az= *_i32(a,uint32(b)+604)
aA= *_i32(a,uint32(b)+600)
aB= *_i32(a,uint32(l0)+128)
if aB!=0{goto H
}
I:if aA!=0{goto J
}
K:cF= *_i32(a,uint32(l0)+88)
cG= *_i32(a,uint32(cF)+4)
if cG&8!=0{goto L
}
aC=1
M:cH= *_i32(a,uint32(l0)+704)
cI= *_i32(a,uint32(cH)+4)
m.T0[cI].(func(*base.Module,int32,int32))(m,l0+700,aC)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
u=0
aD=int32(*(*uint8)(unsafe.Add(a,_consts[69])))
if aD!=1{goto g
}
v= *(*int32)(unsafe.Add(a,_consts[70]))
if v==0{goto g
}
cK= *_i32(a,uint32(v))
if cK==22{goto g
}
dL= *_i64(a,uint32(v)+184)
*_i64(a,uint32(v)+184)=dL+1
g:if aD==0{c=u
goto b
}
w= *_i32(a,uint32(l0)+788)
if w==0{c=u
goto b
}
cL= *_i32(a,uint32(w))
if cL==22{c=u
goto b
}
dM= *_i64(a,uint32(w)+184)
*_i64(a,uint32(w)+184)=dM+1
c=u
goto b
G: *_i32(a,uint32(l0)+720)=0
*_i32(a,uint32(l0)+708)=2
X=l0+700
bi= *_i32(a,uint32(l0)+704)
bj= *_i32(a,uint32(bi)+4)
m.T0[bj].(func(*base.Module,int32,int32))(m,X,3)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
Y= *_i32(a,uint32(b)+600)
l=b+7
bl=m.G0
d=bl-528
m.G0=d
*_i32(a,uint32(d)+520)=0
n= *_i32(a,uint32(l0)+4)
e= *_i32(a,uint32(l0))
Z= *_i32(a,uint32(l0)+724)
o= *_i32(a,uint32(Z)+56)
bm= *_i32(a,uint32(Z))
aa=bm&128
if aa!=0{goto l
}
if o!=0{goto l
}
B=9167694
m:ac= *_i32(a,uint32(l0)+136)
bs= *_i32(a,uint32(ac)+556)
bt= *_i32(a,uint32(bs)+4)
m.T0[bt].(func(*base.Module,int32,int32,int32,int32))(m,ac,2068,9431854,B)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
ad=0
bv= *_i32(a,uint32(l0)+788)
bw= *_i32(a,uint32(l0)+136)
bx= *_i32(a,uint32(e)+8)
by= *_i32(a,uint32(bx)+52)
bz=m.T0[by].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,e,n,d+524,ad,bv,bw)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
ae=1
*_u8(a,uint32(l))=uint8(ae)
q=ad
F=ae
n:aq= *_i32(a,uint32(l0)+8)
ar=0
cf= *_i32(a,uint32(l0)+136)
cg= *_i32(a,uint32(l0)+88)
ch= *_i32(a,uint32(aq)+76)
ci=m.T0[ch].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,aq,4,ar,3,ar,cf,cg,l0+128)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
ck= *_i32(a,uint32(d)+520)
cl= *_i32(a,uint32(l0)+68)
m.T0[cl].(func(*base.Module,int32))(m,ck)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
if q!=0{goto N
}
O:m.G0=d+528
as=1
if ci==as{goto P
}
g=F
Q:at=1
cp=int32(*_u8(a,uint32(b)+7))
if cp&at!=0{goto R
}
au=6
S:if g!=0{goto T
}
av=1
U:cq= *_i32(a,uint32(l0)+704)
cr= *_i32(a,uint32(cq)+4)
m.T0[cr].(func(*base.Module,int32,int32))(m,X,av)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
aw=int32(*(*uint8)(unsafe.Add(a,_consts[69])))
if aw!=1{goto h
}
r= *(*int32)(unsafe.Add(a,_consts[70]))
if r==0{goto h
}
ct= *_i32(a,uint32(r))
if ct==22{goto h
}
dH= *_i64(a,uint32(r)+184)
*_i64(a,uint32(r)+184)=dH+1
h:if aw==0{c=g
goto b
}
s= *_i32(a,uint32(l0)+788)
if s==0{c=g
goto b
}
cu= *_i32(a,uint32(s))
if cu==22{c=g
goto b
}
dI= *_i64(a,uint32(s)+184)
*_i64(a,uint32(s)+184)=dI+1
c=g
goto b
i:af= *_i32(a,uint32(l0)+64)
bB= *_i32(a,uint32(l0)+60)
bC= *_i32(a,uint32(l0)+56)
bD= *(*int32)(unsafe.Add(a,_consts[72]))
p=m.T0[bD].(func(*base.Module,int32,int32)int32)(m,1,4096)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
bF=0
*_u8(a,uint32(l))=uint8(bF)
bG=m.T0[bC].(func(*base.Module,int32,int32)int32)(m,d+520,Y)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if bG==0{goto o
}
bQ=1
*_u8(a,uint32(l))=uint8(bQ)
bR= *_i32(a,uint32(d)+520)
ak=m.T0[af].(func(*base.Module,int32,int32,int32)int32)(m,bR,d,513)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
D= *_i32(a,uint32(l0)+136)
al= *_i32(a,uint32(D)+556)
if ak!=0{goto V
}
bV= *_i32(a,uint32(al))
m.T0[bV].(func(*base.Module,int32))(m,D)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
W:bX= *_i32(a,uint32(l0)+788)
bY= *_i32(a,uint32(l0)+136)
bZ= *_i32(a,uint32(e)+8)
b0= *_i32(a,uint32(bZ)+52)
b1=m.T0[b0].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,e,n,d+524,0,bX,bY)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
d:q=p
F=1
goto n
l:if o==0{goto i
}
ab=Fn11239(m,o,8,0)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if ab==0{B=8400235
goto m
}
bo=Fn11207(m,ab,3)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
if aa!=0{goto i
}
bq=Fn10880(m,o,Y)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if bq!= -1{goto i
}
B=8945460
goto m
X:am=0
b3=m.T0[ai].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,e,n,d+524,am,ah,ag)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
if b3==0{goto Y
}
if 0<=C{q=p
F=am
goto n
}
b8=1
*_u8(a,uint32(l))=uint8(b8)
b9= *_i32(a,uint32(d)+520)
ao=m.T0[af].(func(*base.Module,int32,int32,int32)int32)(m,b9,d,513)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
E= *_i32(a,uint32(l0)+136)
ap= *_i32(a,uint32(E)+556)
if ao!=0{goto Z
}
cd= *_i32(a,uint32(ap))
m.T0[cd].(func(*base.Module,int32))(m,E)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
goto d
o:bI= *_i32(a,uint32(d)+520)
C=m.T0[bB].(func(*base.Module,int32,int32,int32)int32)(m,bI,p+4,4092)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
ag= *_i32(a,uint32(l0)+136)
ah= *_i32(a,uint32(l0)+788)
bK= *_i32(a,uint32(e)+8)
ai= *_i32(a,uint32(bK)+52)
if C<=0{goto X
}
bL=m.T0[ai].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,e,n,p,C,ah,ag)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
if bL!=0{goto o
}
aj= *_i32(a,uint32(l0)+136)
bN= *_i32(a,uint32(aj)+556)
bO= *_i32(a,uint32(bN)+4)
m.T0[bO].(func(*base.Module,int32,int32,int32,int32))(m,aj,2013,9431854,8945662)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
goto d
V:bT= *_i32(a,uint32(al)+4)
m.T0[bT].(func(*base.Module,int32,int32,int32,int32))(m,D,ak,9431854,d)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
goto W
Y:an= *_i32(a,uint32(l0)+136)
b5= *_i32(a,uint32(an)+556)
b6= *_i32(a,uint32(b5)+4)
m.T0[b6].(func(*base.Module,int32,int32,int32,int32))(m,an,2013,9431854,8945662)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
goto d
Z:cb= *_i32(a,uint32(ap)+4)
m.T0[cb].(func(*base.Module,int32,int32,int32,int32))(m,E,ao,9431854,d)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
goto d
N:cn= *(*int32)(unsafe.Add(a,_consts[73]))
m.T0[cn].(func(*base.Module,int32))(m,q)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
goto O
P:g=as
goto Q
R:au=at
goto S
T:av=au
goto U
H:cA= *(*int32)(unsafe.Add(a,_consts[73]))
m.T0[cA].(func(*base.Module,int32))(m,aB)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
*_i64(a,uint32(l0)+128)=0
goto I
J:cC= *(*int32)(unsafe.Add(a,_consts[74]))
cD=m.T0[cC].(func(*base.Module,int32,int32,int32)int32)(m,aA,az,0)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
*_i32(a,uint32(l0)+132)=az
*_i32(a,uint32(l0)+128)=cD
goto K
L:aC=5
goto M
x:cM= *(*int32)(unsafe.Add(a,_consts[73]))
m.T0[cM].(func(*base.Module,int32))(m,aE)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
*_i64(a,uint32(l0)+128)=0
goto y
aa:if aX==0{c=I
goto b
}
O= *_i32(a,uint32(l0)+712)
if O==0{c=I
goto b
}
dB= *_i32(a,uint32(O)+108)
dC=m.T0[dB].(func(*base.Module,int32,int32)int32)(m,O,1)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
*_i32(a,uint32(l0)+712)=0
c=I
goto b
p:do= *_i32(a,uint32(l0)+8)
dp= *_i32(a,uint32(do)+32)
m.T0[dp].(func(*base.Module,int32))(m,b+8)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
dr= *_i32(a,uint32(b)+16)
ds= *_i32(a,uint32(dr))
K=m.T0[ds].(func(*base.Module,int32,int32)int32)(m,l0,b+8)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
if K==1{goto ab
}
aK= *_i32(a,uint32(l0)+88)
z=int32(*_u16(a,uint32(b)+24))
*_i32(a,uint32(aK)+4)=z
dw=int32(*_u16(a,uint32(b)+22))
*_i32(a,uint32(aK))=dw
if z&16!=0{h=24
goto q
}
if z&32!=0{h=23
goto q
}
if z&2048!=0{goto ac
}
aL=163
ad:h=aL
q:aM=int32(*(*uint8)(unsafe.Add(a,_consts[69])))
if aM!=1{goto j
}
L= *(*int32)(unsafe.Add(a,_consts[70]))
if L==0{goto j
}
dx= *_i32(a,uint32(L))
if h==dx{goto j
}
aN=L+h<<3
dQ= *_i64(a,uint32(aN)+8)
*_i64(a,uint32(aN)+8)=dQ+1
j:if aM==0{goto c
}
N= *_i32(a,uint32(l0)+788)
if N==0{goto c
}
dy= *_i32(a,uint32(N))
if h==dy{goto c
}
aO=N+h<<3
dR= *_i64(a,uint32(aO)+8)
*_i64(a,uint32(aO)+8)=dR+1
c:dz= *_i32(a,uint32(b)+16)
aP= *_i32(a,uint32(dz)+8)
if aP==0{c=K
goto b
}
m.T0[aP].(func(*base.Module,int32))(m,b+8)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
c=K
goto b
E:I=1
dl= *_i32(a,uint32(i)+92)
dm=m.T0[dl].(func(*base.Module,int32,int32)int32)(m,i,l0)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
if dm==1{goto aa
}
J=i
goto p
B:di= *_i32(a,uint32(f)+92)
dj=m.T0[di].(func(*base.Module,int32,int32)int32)(m,f,l0)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
if dj!=1{J=f
goto p
}
c=1
goto b
z:cZ= *_i32(a,uint32(l0)+864)
c0= *_i32(a,uint32(cZ)+188)
aI=m.T0[c0].(func(*base.Module,int32)int32)(m,G)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
*_i32(a,uint32(l0)+712)=aI
i=aI
goto D
A:c2= *_i32(a,uint32(l0)+864)
c3= *_i32(a,uint32(c2)+188)
c4=m.T0[c3].(func(*base.Module,int32)int32)(m,G)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
H=c4
goto C
ab:du= *_i32(a,uint32(J)+112)
m.T0[du].(func(*base.Module,int32))(m,J)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
if k!=0{base.MemoryFill(m,j,int32(0),int32(712))
goto c
}
*_i32(a,uint32(l0)+712)=0
goto c
ac:aL=25
goto ad
F:m.T0[aQ].(func(*base.Module,int32))(m,b+552)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
goto k
goto k
}
func Fn10857(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var av,be,bf,bg,s,A,W,bh,bi,bj,c,bk,bl,bm,bn,d int32
var H,X,bo,bp,aw,Y,bq,br,ax,bs,bt,Z,ay,aa,az,B int32
var C,aA,bu,aB,bv,ab,b,l,t,ac,aC,e,aD,aE,ad,aF int32
var I,ae,n,af,aG,aH,f,aI,ag,aJ,J,ah,o,ai,aK,g int32
var aL,aM,aj,aN,K,ak,p,al,aO,aP,h,aQ,am,aR,L,an int32
var q,ao,aS,aT,aU,i,ap,aV,N,aq,r,ar,j,aW,aX,as int32
var bw,aY,bx,by,at,bz,aZ,O,a0,bA,a1,P,a2,a3,bB,D int32
var bC,a4,bD,bE,a5,bF,bG,a6,Q,bH,a7,bI,E,R,bJ,a8 int32
var bK,F,S,bL,a9,bM,G,T,bN,ba,bO,U,V,bP,bb,bc int32
var bQ,bR,au,bS,bd,bT,k int32
var bU,bV,bW,bX,u,bY,bZ,b0,b1,v,b2,b3,b4,b5,w,b6 int64
var b7,b8,b9,x,ca,cb,cc,cd,y,ce,cf,cg,ch,z int64
av=0
be=m.G0
bf=m.G4
if be-bf<65536{goto p
}
bg=m.G0
s=bg-32
m.G0=s
A=1
W= *_i32(a,uint32(l0))
bh= *_i32(a,uint32(l0)+4)
bi= *_i32(a,uint32(l0)+788)
bj= *_i32(a,uint32(l0)+136)
c= *_i32(a,uint32(W))
bk= *_i32(a,uint32(W)+4)
bl=Fn10846(m,l1,W,bh,bi,bj,l0+700,c,bk,8)
a=m.M
bm=m.ExcPending
if bm!=0{goto b
}
if bl!=0{k=A
goto c
}
bn=int32(*_u8(a,uint32(l1)+20))
if bn!=0{goto q
}
d= *_i32(a,uint32(l1))
if d==0{goto r
}
H=int32(*_u8(a,uint32(c)))
switch H-254{case 0:goto s
case 1:goto t
default:}
ab= *_i32(a,uint32(l1)+16)
if uint32(H)<=250{goto u
}
switch H-252{case 0:goto v
case 1:goto w
default:}
a:bc=0
Fn10898(m,bc,2,8395825,bc)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto b
}
k=A
c:m.G0=s+32
return k
p:base.Wasm_trap_unreachable()
for{}
b:return 0
q:k=0
goto c
h: *_i32(a,uint32(s))=au
Fn10898(m,0,2,9514357,s)
a=m.M
bS=m.ExcPending
if bS!=0{goto b
}
bd=0
Fn10898(m,bd,2,9037962,bd)
a=m.M
bT=m.ExcPending
if bT!=0{goto b
}
k=A
goto c
r:au=1296
goto h
e: *_i32(a,uint32(s)+16)=1370
Fn10898(m,0,2,9514266,s+16)
a=m.M
bR=m.ExcPending
if bR!=0{goto b
}
k=A
goto c
f:t=c+d
if uint64(base.I64_extend_i32_u(t-l))<uint64(u){goto a
}
if u==0{goto x
}
ac=base.I32_wrap_i64(u)
aC=l+ac
e=aC
aD=ac
aE=l
ad=ac+1
aF=aC
y: *_i32(a,uint32(b)+76)=aD
*_i32(a,uint32(b)+36)=aE
I=c-aF+d
if I==0{goto a
}
ae=int32(*_u8(a,uint32(e)))
if uint32(ae)<=250{goto z
}
switch ae-251{case 0:goto a
case 1:goto A
case 2:goto B
default:}
if uint32(I)<9{goto a
}
b1=int64(*_u32(a,uint32(e)+1))
v=b1
n=e+9
i:if uint64(base.I64_extend_i32_u(t-n))<uint64(v){goto a
}
if v==0{goto C
}
af=base.I32_wrap_i64(v)
aG=af+n
aH=af
f=aG
aI=n
ag=ad+af+1
aJ=aG
D: *_i32(a,uint32(b)+72)=aH
*_i32(a,uint32(b)+32)=aI
J=c-aJ+d
if J==0{goto a
}
ah=int32(*_u8(a,uint32(f)))
if uint32(ah)<=250{goto E
}
switch ah-251{case 0:goto a
case 1:goto F
case 2:goto G
default:}
if uint32(J)<9{goto a
}
b5=int64(*_u32(a,uint32(f)+1))
w=b5
o=f+9
j:if uint64(base.I64_extend_i32_u(t-o))<uint64(w){goto a
}
if w==0{goto H
}
ai=base.I32_wrap_i64(w)
aK=o+ai
g=aK
aL=ai
aM=o
aj=ag+ai+1
aN=aK
I: *_i32(a,uint32(b)+64)=aL
*_i32(a,uint32(b)+24)=aM
K=c-aN+d
if K==0{goto a
}
ak=int32(*_u8(a,uint32(g)))
if uint32(ak)<=250{goto J
}
switch ak-251{case 0:goto a
case 1:goto K
case 2:goto L
default:}
if uint32(K)<9{goto a
}
b9=int64(*_u32(a,uint32(g)+1))
x=b9
p=g+9
k:if uint64(base.I64_extend_i32_u(t-p))<uint64(x){goto a
}
if x==0{goto M
}
al=base.I32_wrap_i64(x)
aO=al+p
aP=al
h=aO
aQ=p
am=aj+al+1
aR=aO
N: *_i32(a,uint32(b)+68)=aP
*_i32(a,uint32(b)+28)=aQ
L=c-aR+d
if L==0{goto a
}
an=int32(*_u8(a,uint32(h)))
if uint32(an)<=250{goto O
}
switch an-251{case 0:goto a
case 1:goto P
case 2:goto Q
default:}
if uint32(L)<9{goto a
}
cd=int64(*_u32(a,uint32(h)+1))
y=cd
q=h+9
l:if uint64(base.I64_extend_i32_u(t-q))<uint64(y){goto a
}
if y==0{goto R
}
ao=base.I32_wrap_i64(y)
aS=q+ao
aT=ao
aU=q
i=aS
ap=am+ao+1
aV=aS
S: *_i32(a,uint32(b)+56)=aT
*_i32(a,uint32(b)+16)=aU
N=c-aV+d
if N==0{goto a
}
aq=int32(*_u8(a,uint32(i)))
if uint32(aq)<=250{goto T
}
switch aq-251{case 0:goto a
case 1:goto U
case 2:goto V
default:}
if uint32(N)<9{goto a
}
ch=int64(*_u32(a,uint32(i)+1))
z=ch
r=i+9
m:if uint64(base.I64_extend_i32_u(t-r))<uint64(z){goto a
}
if z==0{goto W
}
ar=base.I32_wrap_i64(z)
j=r+ar
aW=ar
aX=r
as=ap+ar+1
X: *_i32(a,uint32(b)+60)=aW
*_i32(a,uint32(b)+20)=aX
bw=int32(*_u8(a,uint32(j)))
if bw!=12{goto Y
}
at=d
Z:if uint32(at)<uint32(j-c+12){goto aa
}
bz=int32(*_u16(a,uint32(j)+1))
*_i32(a,uint32(b)+92)=bz
aZ= *_i32(a,uint32(j)+3)
*_i64(a,uint32(b)+48)=base.I64_extend_i32_u(aZ)
O=int32(*_u8(a,uint32(j)+7))
*_i32(a,uint32(b)+96)=O
a0=int32(*_u16(a,uint32(j)+8))
*_i32(a,uint32(b)+84)=a0
bA=int32(*_u8(a,uint32(j)+10))
*_i32(a,uint32(b)+88)=bA
a1=j+13
if uint32(O)<=9{goto ab
}
if O!=13{goto n
}
o: *_i32(a,uint32(b)+84)=a0|32768
n:P=at+(c-a1)
if P==0{goto d
}
a2=int32(*_u8(a,uint32(a1)))
if uint32(a2)<251{goto e
}
switch a2-251{case 0:goto d
case 1:goto ac
case 2:goto ad
default:}
if uint32(P)<9{goto d
}
goto e
s:if 8<=uint32(d){goto ae
}
aB=0
Fn10898(m,aB,2,9142716,aB)
a=m.M
bv=m.ExcPending
if bv!=0{goto b
}
k=A
goto c
t:if d==1{goto af
}
*_i32(a,uint32(l1)+544)=2000
X=0
bo= *(*int32)(unsafe.Add(a,_consts[75]))
*_i32(a,uint32(l1)+537)=bo
bp=int32(*(*uint8)(unsafe.Add(a,_consts[76])))
*_u8(a,uint32(l1)+541)=uint8(bp)
aw=l1+24
Y=d-1
if uint32(Y)<3{C=X
goto g
}
bq=int32(*_u16(a,uint32(c)+1))
*_i32(a,uint32(l1)+544)=bq
br=int32(*_u8(a,uint32(c)+3))
if br!=35{goto ag
}
if uint32(Y)<8{C=X
goto g
}
ax=l1+537
bs=int32(*_u8(a,uint32(c)+8))
*_u8(a,uint32(ax)+4)=uint8(bs)
bt= *_i32(a,uint32(c)+4)
*_i32(a,uint32(ax))=bt
Z=c+9
ah:ay=0
aa=c+1-Z+Y
if aa==ay{C=ay
goto g
}
az=512
if az<=aa{goto ai
}
B=aa
aj:if B==0{C=B
goto g
}
base.MemoryCopy(m,aw,Z,B)
C=B
g:aA=0
*_u8(a,uint32(l1)+542)=uint8(aA)
*_u8(a,uint32(aw+C))=uint8(aA)
k=X
goto c
af:au=1300
goto h
ag:Z=c+3
goto ah
ai:B=az
goto aj
ae:if d==8{goto a
}
bU=int64(*_u32(a,uint32(c)+1))
bu= *_i32(a,uint32(l1)+16)
b=bu
u=bU
l=c+9
goto f
u:b=ab
u=base.I64_extend_i32_u(H)
l=c+1
goto f
w:if uint32(d)<4{goto a
}
bW=int64(*_u16(a,uint32(c)+1))
bX=int64(*_u8(a,uint32(c)+3))
b=ab
u=bW|bX<<16
l=c+4
goto f
v:if uint32(d)<3{goto a
}
bV=int64(*_u16(a,uint32(c)+1))
b=ab
u=bV
l=c+3
goto f
x:e=l
aD=av
aE=9844351
ad=av
aF=l
goto y
z:v=base.I64_extend_i32_u(ae)
n=e+1
goto i
B:if uint32(I)<4{goto a
}
bZ=int64(*_u16(a,uint32(e)+1))
b0=int64(*_u8(a,uint32(e)+3))
v=bZ|b0<<16
n=e+4
goto i
A:if uint32(I)<3{goto a
}
bY=int64(*_u16(a,uint32(e)+1))
v=bY
n=e+3
goto i
C:aH=0
f=n
aI=9844351
ag=ad
aJ=n
goto D
E:w=base.I64_extend_i32_u(ah)
o=f+1
goto j
G:if uint32(J)<4{goto a
}
b3=int64(*_u16(a,uint32(f)+1))
b4=int64(*_u8(a,uint32(f)+3))
w=b3|b4<<16
o=f+4
goto j
F:if uint32(J)<3{goto a
}
b2=int64(*_u16(a,uint32(f)+1))
w=b2
o=f+3
goto j
H:g=o
aL=0
aM=9844351
aj=ag
aN=o
goto I
J:x=base.I64_extend_i32_u(ak)
p=g+1
goto k
L:if uint32(K)<4{goto a
}
b7=int64(*_u16(a,uint32(g)+1))
b8=int64(*_u8(a,uint32(g)+3))
x=b7|b8<<16
p=g+4
goto k
K:if uint32(K)<3{goto a
}
b6=int64(*_u16(a,uint32(g)+1))
x=b6
p=g+3
goto k
M:aP=0
h=p
aQ=9844351
am=aj
aR=p
goto N
O:y=base.I64_extend_i32_u(an)
q=h+1
goto l
Q:if uint32(L)<4{goto a
}
cb=int64(*_u16(a,uint32(h)+1))
cc=int64(*_u8(a,uint32(h)+3))
y=cb|cc<<16
q=h+4
goto l
P:if uint32(L)<3{goto a
}
ca=int64(*_u16(a,uint32(h)+1))
y=ca
q=h+3
goto l
R:aT=0
aU=9844351
i=q
ap=am
aV=q
goto S
T:z=base.I64_extend_i32_u(aq)
r=i+1
goto m
V:if uint32(N)<4{goto a
}
cf=int64(*_u16(a,uint32(i)+1))
cg=int64(*_u8(a,uint32(i)+3))
z=cf|cg<<16
r=i+4
goto m
U:if uint32(N)<3{goto a
}
ce=int64(*_u16(a,uint32(i)+1))
z=ce
r=i+3
goto m
W:j=r
aW=0
aX=9844351
as=ap
goto X
Y:aY=0
Fn10898(m,aY,2,9411143,aY)
a=m.M
bx=m.ExcPending
if bx!=0{goto b
}
by= *_i32(a,uint32(l1))
at=by
goto Z
aa:au=1330
goto h
ab:if O!=7{goto o
}
switch aZ-8{case 0,6:goto o
default:goto n
}
d:a3= *_i32(a,uint32(l1)+12)
bB= *_i32(a,uint32(a3)+8)
D=m.T0[bB].(func(*base.Module,int32,int32)int32)(m,a3,as)
a=m.M
bC=m.ExcPending
if bC!=0{goto b
}
*_i32(a,uint32(b)+104)=as
*_i32(a,uint32(b)+100)=D
a4= *_i32(a,uint32(b)+56)
if a4!=0{goto ak
}
bG= *(*int32)(unsafe.Add(a,_consts[6]))
a6=bG
al: *_i32(a,uint32(b))=a6
Q= *_i32(a,uint32(b)+76)
if Q!=0{goto am
}
E=D
an:R= *_i32(a,uint32(b)+72)
if R!=0{goto ao
}
F=E
ap:S= *_i32(a,uint32(b)+64)
if S!=0{goto aq
}
G=F
ar:T= *_i32(a,uint32(b)+68)
if T!=0{goto as
}
U=G
at:V= *_i32(a,uint32(b)+60)
if V==0{goto au
}
if V!=0{goto av
}
aw: *_i32(a,uint32(b)+20)=U
bb=0
*_u8(a,uint32(U+V))=uint8(bb)
k=bb
goto c
ac:if 2<uint32(P){goto e
}
goto d
ad:if 3<uint32(P){goto e
}
goto d
ak:bD= *_i32(a,uint32(b)+16)
bE= *(*int32)(unsafe.Add(a,_consts[77]))
a5=m.T0[bE].(func(*base.Module,int32,int32,int32)int32)(m,bD,a4,0)
a=m.M
bF=m.ExcPending
if bF!=0{goto b
}
*_i32(a,uint32(b)+16)=a5+20
a6=a5
goto al
am:if Q!=0{goto ax
}
ay: *_i32(a,uint32(b)+36)=D
a7=D+Q
bI=0
*_u8(a,uint32(a7))=uint8(bI)
E=a7+1
goto an
ax:bH= *_i32(a,uint32(b)+36)
base.MemoryCopy(m,D,bH,Q)
goto ay
ao:if R!=0{goto az
}
aA: *_i32(a,uint32(b)+32)=E
a8=E+R
bK=0
*_u8(a,uint32(a8))=uint8(bK)
F=a8+1
goto ap
az:bJ= *_i32(a,uint32(b)+32)
base.MemoryCopy(m,E,bJ,R)
goto aA
aq:if S!=0{goto aB
}
aC: *_i32(a,uint32(b)+24)=F
a9=F+S
bM=0
*_u8(a,uint32(a9))=uint8(bM)
G=a9+1
goto ar
aB:bL= *_i32(a,uint32(b)+24)
base.MemoryCopy(m,F,bL,S)
goto aC
as:if T!=0{goto aD
}
aE: *_i32(a,uint32(b)+28)=G
ba=G+T
bO=0
*_u8(a,uint32(ba))=uint8(bO)
U=ba+1
goto at
aD:bN= *_i32(a,uint32(b)+28)
base.MemoryCopy(m,G,bN,T)
goto aE
au:k=0
goto c
av:bP= *_i32(a,uint32(b)+20)
base.MemoryCopy(m,U,bP,V)
goto aw
}
func Fn11018(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var V,bG,b,bH,bI,W,X,f,g,Y,Z,aa,ab,ac,ad,r int32
var s,aE,bJ,H,I,aF,ae,bK,af,aG,ag,ah,bL,aH,bM,aI int32
var y,ai,bN,bO,bP,bQ,bR,aJ,bS,aK,k,z,aL,aj,bT,aM int32
var aN,bU,aO,bV,t,J,ak,aP,aQ,aR,aS,al,bW,K,u,c int32
var A,l,B,aT,n,bX,aU,C,aV,am,aW,bY,aX,bZ,b0,aY int32
var b1,L,D,an,E,b2,o,p,ao,F,v,aZ,a0,b3,a1,a2 int32
var N,ap,aq,ar,a3,a4,b4,a5,a6,b5,a7,b6,b7,b8,O,as int32
var a8,b9,d,e,q,ca,a9,ba,cb,cc,cd,bb,at,au,bc,bd int32
var av,be,ce,cf,cg,ch,bf,bg,ci,P,bh,cj,bi,bj,ck,i int32
var bk,bl,bm,bn,G,h,cl,Q,bo,bp,bq,br,bs,w,R,S int32
var bt,aw,cm,cn,co,ax,cp,ay,az,bu,bv,cq,cr,cs,bw,bx int32
var by,bz,x,T,U,bA,ct,aA,cu,aB,cv,cw,aC,aD,bB,bC int32
var cx,cy,cz,cA,bD,cB,j,cC,cD,cE,cF,cG,cH,bE int32
var bF int64
_,_=bO,bQ
V=0
bG=m.G0
b=bG-16416
m.G0=b
*_i32(a,uint32(b)+uint32(_consts[78]))=V
bH=int32(*_u16(a,uint32(l0)))
if bH!=126{K=l0
goto g
}
bI=int32(*_u8(a,uint32(l1)+13))
if bI&8==0{K=l0
goto g
}
W=V
X=V
z:f=b+X
g=l0+W
Y=int32(*_u16(a,uint32(g+2)))
if Y==0{goto j
}
if Y==47{goto j
}
*_u8(a,uint32(f))=uint8(Y)
Z=int32(*_u16(a,uint32(g+4)))
if Z==0{goto k
}
if Z==47{goto k
}
*_u8(a,uint32(f+1))=uint8(Z)
aa=int32(*_u16(a,uint32(g+6)))
if aa==0{goto l
}
if aa==47{goto l
}
*_u8(a,uint32(f+2))=uint8(aa)
ab=int32(*_u16(a,uint32(g+8)))
if ab==0{goto m
}
if ab==47{goto m
}
*_u8(a,uint32(f+3))=uint8(ab)
ac=int32(*_u16(a,uint32(g+10)))
if ac==0{goto n
}
if ac==47{goto n
}
*_u8(a,uint32(f+4))=uint8(ac)
ad=W+10
if ad!=16380{W=ad
X=X+5
goto z
}
r=b+8190
s=l0+ad+2
c:aE=0
*_u8(a,uint32(r))=uint8(aE)
bJ=int32(*_u8(a,uint32(b)))
if bJ==aE{goto A
}
bQ=Fn14089(m,2,0,b,b+8196,b+8224,4096,b- -8192)
a=m.M
bR=m.ExcPending
if bR!=0{goto d
}
B:aJ= *_i32(a,uint32(b)+uint32(_consts[78]))
if aJ==0{K=l0
goto g
}
bS= *_i32(a,uint32(aJ)+20)
aK=bS
C:k=0
z=aK
D:aL=int32(*_u8(a,uint32(z)))
if aL==0{t=k
goto h
}
aj=k+b
bT=base.I32_extend8_s(aL)
*_u16(a,uint32(aj))=uint16(bT)
aM=int32(*_u8(a,uint32(z+1)))
if aM==0{goto E
}
aN=2
bU=base.I32_extend8_s(aM)
*_u16(a,uint32(aj+aN))=uint16(bU)
aO=int32(*_u8(a,uint32(z+aN)))
if aO==0{goto F
}
bV=base.I32_extend8_s(aO)
*_u16(a,uint32(aj+4))=uint16(bV)
if uint32(k)<8184{k=k+6
z=z+3
goto D
}
t=8190
h:if 8189<uint32(t){al=t+b
goto o
}
J=t
ak=s
G:aP=J+b
aQ=int32(*_u16(a,uint32(ak)))
*_u16(a,uint32(aP))=uint16(aQ)
if aQ==0{goto H
}
aR=2
aS=J+aR
if base.B2i32(8187<uint32(J))==0{J=aS
ak=ak+aR
goto G
}
al=aS+b
o:bW=0
*_u16(a,uint32(al))=uint16(bW)
K=b
g:u= *_i32(a,uint32(l1))
c=b
A=K
e:l=A+4
I:B=int32(*_u16(a,uint32(l-4)))
if B!=42{goto J
}
cD= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=cD|256
if c!=b{goto K
}
p:cF=32810
*_u16(a,uint32(c))=uint16(cF)
q:bE=2
c=c+bE
A=l-bE
goto e
j:r=f
s=g+2
goto c
k:r=f+1
s=g+4
goto c
l:r=f+2
s=g+6
goto c
m:r=f+3
s=g+8
goto c
n:r=f+4
s=g+10
goto c
A:H=9298737
I=0
Fn37763(m)
a=m.M
aF=Fn37989(m,H,61)
a=m.M
if H==aF{goto L
}
ae=aF-H
bK=int32(*_u8(a,uint32(ae)+uint32(_consts[79])))
if bK!=0{y=I
goto f
}
af= *(*int32)(unsafe.Add(a,_consts[80]))
if af==0{y=I
goto f
}
aG= *_i32(a,uint32(af))
if aG==0{y=I
goto f
}
ag=aG
ah=af+4
M:bL=Fn38000(m,H,ag,ae)
a=m.M
if bL==0{goto N
}
O:aI= *_i32(a,uint32(ah))
if aI!=0{ag=aI
ah=ah+4
goto M
}
y=I
f:ai=y
P:if ai!=0{aK=ai
goto C
}
bN=Fn14085(m)
a=m.M
bO=Fn14088(m,bN,b+8196,b+8224,4096,b- -8192)
a=m.M
bP=m.ExcPending
if bP!=0{goto d
}
goto B
L:ai=0
goto P
Q:y=aH+1
goto f
N:aH=ag+ae
bM=int32(*_u8(a,uint32(aH)))
if bM==61{goto Q
}
goto O
d:return 0
F:t=k+4
goto h
E:t=k+2
goto h
H:al=aP+2
goto o
R:cG=32831
*_u16(a,uint32(c))=uint16(cG)
cH= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=cH|256
goto q
J:if B!=0{goto S
}
cg=0
*_u16(a,uint32(c))=uint16(cg)
ch=int32(*_u16(a,uint32(b)))
if ch!=0{goto T
}
U:bh= *_i32(a,uint32(l1)+12)
if bh&16!=0{goto r
}
if bh&768==512{goto r
}
j= -3
a:m.G0=b+16416
return j
V:cC=B&255
*_u16(a,uint32(c))=uint16(cC)
goto q
S:if B==63{goto R
}
if B!=91{goto V
}
aT=l-2
n=int32(*_u16(a,uint32(aT)))
if n!=33{goto W
}
X:bX=int32(*_u16(a,uint32(l)))
aU=bX
C=l
Y:if aU&65535!=0{goto Z
}
aa:bY=91
*_u16(a,uint32(c))=uint16(bY)
if n==94{goto s
}
if n==33{goto s
}
c=c+2
A=C
goto e
W:if n!=94{aU=n
C=aT
goto Y
}
goto X
ab:bZ=32859
*_u16(a,uint32(c))=uint16(bZ)
if n==94{goto t
}
if n==33{goto t
}
aY=c+2
ac:b1=int32(*_u16(a,uint32(C)))
L=aY
D=aV
an=b1
ad:if an&65535!=91{d=L
e=D
q=an
goto b
}
E=91
b2=int32(*_u16(a,uint32(D)))
if b2!=58{d=L
e=D
q=E
goto b
}
o=L
p=D
ae:ao=2
F=0
af:v=p+F
aZ=int32(*_u16(a,uint32(v+2)))
if aZ!=58{goto ag
}
b3=int32(*_u16(a,uint32(v+4)))
if b3!=93{d=o
e=p
q=E
goto b
}
a1=2
a2=F>>1
N=23672352
ap=8769207
ah:if F==0{goto u
}
aq=p+a1
ar=ap
a3=a2
ai:a4=int32(*_u16(a,uint32(aq)))
b4=int32(*_u8(a,uint32(ar)))
if a4!=b4{goto aj
}
if a4==0{goto u
}
a5=1
a6=a3-a5
if a6!=0{aq=aq+2
ar=ar+a5
a3=a6
goto ai
}
u:b5=int32(*_u8(a,uint32(ap+a2)))
if b5==0{goto ak
}
aj:a7= *_i32(a,uint32(N)+8)
if a7!=0{N=N+8
ap=a7
goto ah
}
b6=int32(*_u8(a,uint32(l1)+12))
if b6&16!=0{d=o
e=p
q=E
goto b
}
j= -3
goto a
Z:aV=C+2
am=aV
al:aW=int32(*_u16(a,uint32(am)))
if aW==93{goto ab
}
if aW!=0{am=am+2
goto al
}
goto aa
s:aX=2
c=c+aX
A=C-aX
goto e
t:b0=32801
*_u16(a,uint32(c)+2)=uint16(b0)
aY=c+4
goto ac
am:ce=32861
*_u16(a,uint32(av))=uint16(ce)
cf= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=cf|256
c=av+2
A=be
goto e
v:goto am
w:bd=bc+2
if au&65535!=93{L=at
D=bd
an=au
goto ad
}
av=at
be=bd
goto v
x:at=d+2
au=bb
bc=e
goto w
an:av=O
be=v+8
goto v
b:ca=q&255
*_u16(a,uint32(d))=uint16(ca)
a9=int32(*_u16(a,uint32(e)))
if a9!=45{bb=a9
goto x
}
ba=int32(*_u16(a,uint32(e)+2))
if ba==93{bb=45
goto x
}
cb=32813
*_u16(a,uint32(d)+2)=uint16(cb)
cc=ba&255
*_u16(a,uint32(d)+4)=uint16(cc)
cd=int32(*_u16(a,uint32(e)+4))
at=d+6
au=cd
bc=e+4
goto w
ao:d=O
e=v+8
q=E
goto b
ag:a0=2
if aZ!=0{ao=ao+a0
F=F+a0
goto af
}
d=o
e=p
q=E
goto b
ak:b7=32826
*_u16(a,uint32(o))=uint16(b7)
b8=int32(uint32(N-23672352)>>3)
*_u16(a,uint32(o)+2)=uint16(b8)
O=o+4
as=int32(*_u16(a,uint32(v+6)))
if as!=91{goto ap
}
a8=v+8
b9=int32(*_u16(a,uint32(a8)))
if b9==58{o=O
p=a8
goto ae
}
goto ao
ap:if as==93{goto an
}
d=O
e=p+(ao-a1)+8
q=as
goto b
aq:bi=0
bj= *_i32(a,uint32(l1)+12)
if bj&32!=0{j=bi
goto a
}
if bj&16384!=0{goto ar
}
cz= *_i32(a,uint32(l1)+16)
cA= *_i32(a,uint32(l1)+8)
bD=2
Fn37972(m,cz+cA<<(uint(bD)%32)+u<<(uint(bD)%32),P-u,4,8509)
a=m.M
cB=m.ExcPending
if cB!=0{goto d
}
j=bi
goto a
T:bf=b+8224
bg=Fn11019(m,bf,bf,b+16414,b,l1,l2)
a=m.M
ci=m.ExcPending
if ci!=0{goto d
}
if bg!=0{j=bg
goto a
}
P= *_i32(a,uint32(l1))
if P!=u{goto aq
}
goto U
r:cj=Fn11020(m,l0,l1,l2,0)
a=m.M
j=cj
goto a
ar:ck= *_i32(a,uint32(l1)+8)
i=P-u
bk=8
bl=0
if i==bl{G=bl
goto y
}
bF=base.I64_extend_i32_u(i)*base.I64_extend_i32_u(bk)
bm=base.I32_wrap_i64(bF)
if uint32(i|bk)<65536{G=bm
goto y
}
if base.I32_wrap_i64(int64(uint64(bF)>>32))!=0{goto as
}
bn=bm
at:G=bn
y:h=Fn38022(m,G)
a=m.M
if h==0{goto i
}
cl=int32(*_u8(a,uint32(h-4)))
if cl&3==0{goto i
}
if G==0{goto i
}
base.MemoryFill(m,h,int32(0),G)
i:if h==0{goto au
}
Q=ck+u
bo= *_i32(a,uint32(l1)+20)
bp= *_i32(a,uint32(l1)+16)
bq=P+(u^ -1)
if bq!=0{goto av
}
az=0
aw:bu=h+az<<3
bv=(az+Q)<<2
cq= *_i32(a,uint32(bp+bv))
*_i32(a,uint32(bu))=cq
cr= *_i32(a,uint32(bv+bo))
*_i32(a,uint32(bu)+4)=cr
ax:Fn37972(m,h,i,8,8508)
a=m.M
cs=m.ExcPending
if cs!=0{goto d
}
bw= *_i32(a,uint32(l1)+20)
bx= *_i32(a,uint32(l1)+16)
if bq!=0{goto ay
}
aD=0
az:bB=(Q+aD)<<2
bC=h+aD<<3
cx= *_i32(a,uint32(bC))
*_i32(a,uint32(bx+bB))=cx
cy= *_i32(a,uint32(bC)+4)
*_i32(a,uint32(bB+bw))=cy
aA:Fn38023(m,h)
a=m.M
j=0
goto a
as:bn= -1
goto at
au:j= -1
goto a
av:br=Q<<2
bs=0
w=h
R=bo+br
S=br+bp
bt=bs
aB:aw=4
cm= *_i32(a,uint32(R))
*_i32(a,uint32(w+aw))=cm
cn= *_i32(a,uint32(S))
*_i32(a,uint32(w))=cn
co= *_i32(a,uint32(R+aw))
*_i32(a,uint32(w+12))=co
ax=8
cp= *_i32(a,uint32(S+aw))
*_i32(a,uint32(w+ax))=cp
ay=bt-2
if bs-i&-2!=ay{w=w+16
R=R+ax
S=S+ax
bt=ay
goto aB
}
if i&1==0{goto ax
}
az=0-ay
goto aw
ay:by=Q<<2
bz=0
x=h
T=bx+by
U=by+bw
bA=bz
aC:ct= *_i32(a,uint32(x))
*_i32(a,uint32(T))=ct
aA=4
cu= *_i32(a,uint32(x+aA))
*_i32(a,uint32(U))=cu
aB=8
cv= *_i32(a,uint32(x+aB))
*_i32(a,uint32(T+aA))=cv
cw= *_i32(a,uint32(x+12))
*_i32(a,uint32(U+aA))=cw
aC=bA-2
if bz-i&-2!=aC{x=x+16
T=T+aB
U=U+aB
bA=aC
goto aC
}
if i&1==0{goto aA
}
aD=0-aC
goto az
K:cE=int32(*_u16(a,uint32(c-2)))
if cE==32810{l=l+2
goto I
}
goto p
goto p
}
func Fn11035(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var ei,ej,ek,b,el,E,q,n,em,bF,f,en,eo,ep,bG,eq int32
var bH,er,es,bI,e,g,X,az,et,eu,bJ,bK,bL,ev,bM,ew int32
var bN,ex,ey,bO,F,bP,ez,eA,eB,eC,bQ,eD,eE,bR,eF,bS int32
var eG,eH,bT,eI,eJ,eK,bU,eL,bV,eM,eN,o,c,k,h,eO int32
var eP,bW,eQ,bX,eR,eS,aA,aB,bY,aC,bZ,eT,b0,b1,eU,Y int32
var eV,Z,b2,aD,eW,eX,eY,eZ,e0,aE,aF,aG,e1,e2,b3,e3 int32
var e4,e5,e6,b4,e7,b5,e8,e9,b6,b7,aH,r,aI,G,b8,aJ int32
var b9,ca,aa,ab,cb,cc,fa,cd,ce,aK,s,aL,H,cf,aM,cg int32
var ch,ac,ad,ci,cj,fb,ck,cl,aN,t,aO,I,cm,aP,cn,co int32
var ae,af,cp,cq,fc,cr,cs,aQ,u,aR,J,ct,aS,cu,cv,ag int32
var ah,cw,cx,fd,fe,cy,ff,cz,fg,fh,aT,fi,aU,K,cA,aV int32
var cB,cC,cD,aW,fj,cE,cF,cG,fk,v,cH,fl,fm,cI,fn,cJ int32
var fo,cK,cL,ai,fp,cM,aX,aY,fq,L,fr,fs,aZ,ft,a0,N int32
var cN,a1,cO,cP,cQ,a2,fu,cR,cS,cT,fv,w,fw,fx,fy,fz int32
var cU,cV,fA,i,cW,fB,cX,fC,cY,fD,fE,fF,fG,O,fH,fI int32
var fJ,fK,fL,p,cZ,fM,c0,fN,c1,a3,a4,c2,fO,fP,fQ,c3 int32
var fR,c4,fS,fT,j,d,l,c5,c6,a5,x,a6,P,c7,a7,c8 int32
var c9,aj,ak,da,db,fU,dc,dd,a8,y,a9,Q,de,ba,df,dg int32
var al,am,dh,di,fV,dj,dk,bb,z,bc,R,dl,bd,dm,dn,an int32
var ao,do,dp,fW,dq,dr,be,A,bf,S,ds,bg,dt,du,ap,aq int32
var dv,dw,fX,fY,dx,fZ,dy,f0,f1,f2,f3,bh,f4,bi,T,dz int32
var bj,dA,dB,dC,bk,f5,dD,dE,dF,f6,B,dG,f7,f8,dH,f9 int32
var dI,ga,dJ,dK,ar,gb,dL,bl,bm,gc,gd,dM,ge,dN,gf,gg int32
var bn,gh,bo,U,dO,bp,dP,dQ,dR,bq,gi,dS,dT,dU,gj,C int32
var gk,gl,gm,V,gn,gp,gq,gr,gs,dV,gt,dW,br,gu,bs,W int32
var dX,bt,dY,dZ,d0,bu,gv,d1,d2,d3,gw,D,gx,gy,gz,gA int32
var gB,d4,gC,d5,gD,gE,gF,gG,gH int32
var gI,d6,d7,bv,d8,bw,as,at,gJ,gK,d9,bx,ea,by,au,gL int64
var eb,gM,ec,bz,ed,bA,av,aw,gN,gO,ee,bB,ef,bC,ax,gP int64
var eg,bD,eh,bE,ay,gQ,gR int64
_,_,_,_=gk,gp,gx,gz
ei=m.G0
ej=m.G4
if ei-ej<65536{goto aa
}
ek=m.G0
b=ek-48
m.G0=b
if l2==0{goto s
}
el=int32(*_u8(a,uint32(l2)+8))
if el!=7{goto s
}
E= *_i32(a,uint32(l2))
if E==0{goto s
}
q=l0-1
ab:n=q+1
em=int32(*_u8(a,uint32(n)))
if em==32{q=n
goto ab
}
bF=Fn37997(m,n)
a=m.M
f=bF+1
if uint32(f)<32769{goto ac
}
en=Fn11462(m,f)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
e=en
ad:if f!=0{goto ae
}
af:g=0
ag:X=g+e
az=int32(*_u8(a,uint32(X)))
switch az-32{case 0,14:goto ah
case 1,2,3,4,5,6,7,8,9,10,11,12,13:goto t
default:}
if az==0{goto ai
}
if az!=91{goto t
}
et=0
*_u8(a,uint32(X))=uint8(et)
bK=X
bL=1
aj:if g==0{goto ak
}
if g!=4{goto f
}
bO= *(*int32)(unsafe.Add(a,_consts[81]))
if bO==0{goto f
}
F=bO
al:bP= *_i32(a,uint32(F)+12)
if bP==0{goto H
}
ez=int32(*_u8(a,uint32(bP)))
if ez==1{goto H
}
eA=int32(*_u8(a,uint32(F)+26))
if eA&16==0{goto f
}
eB= *_i32(a,uint32(F)+36)
if eB!=E{goto f
}
eC= *_i32(a,uint32(e))
if eC!=1936287860{goto f
}
bQ=0
Fn13876(m,bQ,8574013,bQ)
a=m.M
eD=m.ExcPending
if eD!=0{goto a
}
eE=int32(*_u8(a,uint32(l1)+9))
if eE==0{goto I
}
bR= *_i32(a,uint32(l1))
eF= *_i32(a,uint32(bR))
bS=eF-1
*_i32(a,uint32(bR))=bS
if bS!=0{goto I
}
eG= *_i32(a,uint32(l1))
Fn13802(m,eG)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
I:if 32769<=uint32(f){goto d
}
b:m.G0=b+48
return
aa:base.Wasm_trap_unreachable()
for{}
ac:bI=b-(bF+16)&-16
m.G0=bI
e=bI
goto ad
s:ep=int32(*_u8(a,uint32(l1)+9))
if ep==0{goto b
}
bG= *_i32(a,uint32(l1))
eq= *_i32(a,uint32(bG))
bH=eq-1
*_i32(a,uint32(bG))=bH
if bH!=0{goto b
}
er= *_i32(a,uint32(l1))
Fn13802(m,er)
a=m.M
es=m.ExcPending
if es==0{goto b
}
a:return
ae:base.MemoryCopy(m,e,n,f)
goto af
ai:bJ=0
bK=bJ
bL=bJ
goto aj
t:g=g+1
goto ag
ah:eu=95
*_u8(a,uint32(X))=uint8(eu)
goto t
d:Fn11415(m,e)
a=m.M
gH=m.ExcPending
if gH!=0{goto a
}
goto b
ak:ev=int32(*_u8(a,uint32(l1)+9))
if ev==0{goto J
}
bM= *_i32(a,uint32(l1))
ew= *_i32(a,uint32(bM))
bN=ew-1
*_i32(a,uint32(bM))=bN
if bN!=0{goto J
}
ex= *_i32(a,uint32(l1))
Fn13802(m,ex)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
J:if 32769<=uint32(f){goto d
}
goto b
f:if E!=28089216{goto u
}
if g!=7{goto u
}
eI= *_i32(a,uint32(e))
eJ= *_i32(a,uint32(e+3))
if eI^1112493127|(eJ^1397506370)!=0{goto u
}
eK=int32(*_u8(a,uint32(l1)+9))
if eK==0{goto K
}
bU= *_i32(a,uint32(l1))
eL= *_i32(a,uint32(bU))
bV=eL-1
*_i32(a,uint32(bU))=bV
if bV!=0{goto K
}
eM= *_i32(a,uint32(l1))
Fn13802(m,eM)
a=m.M
eN=m.ExcPending
if eN!=0{goto a
}
K:if 32769<=uint32(f){goto d
}
goto b
H:bT= *_i32(a,uint32(F)+32)
if bT!=0{F=bT
goto al
}
goto f
u:if bL!=0{goto am
}
c1=g
a3=E
a4=e
an:if a4!=0{j=c1
d=a4
l=a3
goto L
}
c2=a3
ao:fO=Fn13301(m,c2,l1)
a=m.M
fP=m.ExcPending
if fP!=0{goto a
}
if fO!=0{goto c
}
fQ=int32(*_u8(a,uint32(l1)+9))
if fQ==0{goto c
}
c3= *_i32(a,uint32(l1))
fR= *_i32(a,uint32(c3))
c4=fR-1
*_i32(a,uint32(c3))=c4
if c4!=0{goto c
}
fS= *_i32(a,uint32(l1))
Fn13802(m,fS)
a=m.M
fT=m.ExcPending
if fT!=0{goto a
}
c:if uint32(f)<32769{goto b
}
goto d
M:dW= *_i32(a,uint32(l2))
br=int32(*_i8(a,uint32(e)))
if 57<br{goto l
}
if br<=47{goto ap
}
aq:bs=b+8
W=0
dX=int32(*_u8(a,uint32(e)))
bt=base.B2i32(dX==45)
dY=e+bt
eg=int64(*_i8(a,uint32(dY)))
if base.B2i32(1<uint32(g))&base.B2i32(eg==48)!=0{D=W
goto g
}
if 19<g-bt{D=W
goto g
}
bD=eg-48
*_i64(a,uint32(bs))=bD
if dX==45{goto ar
}
dZ=1
as:if g!=dZ{goto at
}
ay=bD
au:gw=int32(*_u8(a,uint32(e)))
if gw==45{goto av
}
if ay<0{D=W
goto g
}
aw:D=1
g:if D==0{goto l
}
gQ= *_i64(a,uint32(b)+8)
gx=Fn13312(m,dW,gQ)
a=m.M
gy=m.ExcPending
if gy!=0{goto a
}
ax:gB=int32(*_u8(a,uint32(l1)+9))
if gB==0{goto N
}
d4= *_i32(a,uint32(l1))
gC= *_i32(a,uint32(d4))
d5=gC-1
*_i32(a,uint32(d4))=d5
if d5!=0{goto N
}
gD= *_i32(a,uint32(l1))
Fn13802(m,gD)
a=m.M
gE=m.ExcPending
if gE!=0{goto a
}
N:gF=int32(*(*uint8)(unsafe.Add(a,_consts[82])))
if gF==0{goto ay
}
O:if uint32(f)<32769{goto b
}
goto d
L:if uint32(j)<7{goto m
}
c5=9510108
c6=int32(*_u8(a,uint32(d)))
if c6==0{goto az
}
a5=d+1
x=c5
a6=6
P=c6
aA:c7=int32(*_u8(a,uint32(x)))
if P!=c7{aj=x
ak=P
goto v
}
if c7==0{aj=x
ak=P
goto v
}
if a6==0{aj=x
ak=P
goto v
}
a7=1
c8=x+a7
c9=int32(*_u8(a,uint32(a5)))
if c9!=0{a5=a5+a7
x=c8
a6=a6-a7
P=c9
goto aA
}
aj=c8
ak=0
v:da=aj
db=ak
aB:fU=int32(*_u8(a,uint32(da)))
if db-fU==0{goto aC
}
aD:if uint32(j)<9{goto m
}
dj=9510201
dk=int32(*_u8(a,uint32(d)))
if dk==0{goto aE
}
bb=d+1
z=dj
bc=8
R=dk
aF:dl=int32(*_u8(a,uint32(z)))
if R!=dl{an=z
ao=R
goto w
}
if dl==0{an=z
ao=R
goto w
}
if bc==0{an=z
ao=R
goto w
}
bd=1
dm=z+bd
dn=int32(*_u8(a,uint32(bb)))
if dn!=0{bb=bb+bd
z=dm
bc=bc-bd
R=dn
goto aF
}
an=dm
ao=0
w:do=an
dp=ao
aG:fW=int32(*_u8(a,uint32(do)))
if dp-fW!=0{goto m
}
dq=9510201
dr=int32(*_u8(a,uint32(n)))
if dr==0{goto aH
}
be=q+2
A=dq
bf=8
S=dr
aI:ds=int32(*_u8(a,uint32(A)))
if S!=ds{ap=A
aq=S
goto x
}
if ds==0{ap=A
aq=S
goto x
}
if bf==0{ap=A
aq=S
goto x
}
bg=1
dt=A+bg
du=int32(*_u8(a,uint32(be)))
if du!=0{be=be+bg
A=dt
bf=bf-bg
S=du
goto aI
}
ap=dt
aq=0
x:dv=ap
dw=aq
aJ:fX=int32(*_u8(a,uint32(dv)))
if dw-fX==0{goto m
}
aK:fY=int32(*_u8(a,uint32(l1)+9))
if fY==0{goto P
}
dx= *_i32(a,uint32(l1))
fZ= *_i32(a,uint32(dx))
dy=fZ-1
*_i32(a,uint32(dx))=dy
if dy!=0{goto P
}
f0= *_i32(a,uint32(l1))
Fn13802(m,f0)
a=m.M
f1=m.ExcPending
if f1!=0{goto a
}
P:if 32769<=uint32(f){goto d
}
goto b
am:gI= *(*int64)(unsafe.Add(a,_consts[83]))
if gI<=0{goto M
}
o=bK
c=e
k=E
h=g
d6=0
aL:eO= *(*int32)(unsafe.Add(a,_consts[2]))
if eO!=0{goto aM
}
aA=o+1
aB=int32(*_u8(a,uint32(o)+1))
bY=base.B2i32(aB!=32)&base.B2i32(uint32((aB-14)&255)<251)
if bY!=0{goto aN
}
aC=o+2
aO:if bY!=0{goto aP
}
bZ=2
aQ:eT=int32(*_u8(a,uint32(o+bZ)))
if eT==93{goto aR
}
b0=93
b1=Fn37989(m,aC,b0)
a=m.M
eU=int32(*_u8(a,uint32(b1)))
if eU==b0{goto aS
}
Y=0
aT:if Y==0{goto aU
}
eZ=0
*_u8(a,uint32(Y))=uint8(eZ)
e0=Fn37997(m,aA)
a=m.M
aE=Y
aF=aA
aG=e0
aV:if c==0{goto aW
}
if uint32(h)<7{goto n
}
b6=9510108
b7=int32(*_u8(a,uint32(c)))
if b7==0{goto aX
}
aH=c+1
r=b6
aI=6
G=b7
aY:b8=int32(*_u8(a,uint32(r)))
if G!=b8{aa=r
ab=G
goto y
}
if b8==0{aa=r
ab=G
goto y
}
if aI==0{aa=r
ab=G
goto y
}
aJ=1
b9=r+aJ
ca=int32(*_u8(a,uint32(aH)))
if ca!=0{aH=aH+aJ
r=b9
aI=aI-aJ
G=ca
goto aY
}
aa=b9
ab=0
y:cb=aa
cc=ab
aZ:fa=int32(*_u8(a,uint32(cb)))
if cc-fa==0{goto a0
}
a1:if uint32(h)<9{goto n
}
ck=9510201
cl=int32(*_u8(a,uint32(c)))
if cl==0{goto a2
}
aN=c+1
t=ck
aO=8
I=cl
a3:cm=int32(*_u8(a,uint32(t)))
if I!=cm{ae=t
af=I
goto z
}
if cm==0{ae=t
af=I
goto z
}
if aO==0{ae=t
af=I
goto z
}
aP=1
cn=t+aP
co=int32(*_u8(a,uint32(aN)))
if co!=0{aN=aN+aP
t=cn
aO=aO-aP
I=co
goto a3
}
ae=cn
af=0
z:cp=ae
cq=af
a4:fc=int32(*_u8(a,uint32(cp)))
if cq-fc!=0{goto n
}
cr=9510201
cs=int32(*_u8(a,uint32(n)))
if cs==0{goto a5
}
aQ=q+2
u=cr
aR=8
J=cs
a6:ct=int32(*_u8(a,uint32(u)))
if J!=ct{ag=u
ah=J
goto A
}
if ct==0{ag=u
ah=J
goto A
}
if aR==0{ag=u
ah=J
goto A
}
aS=1
cu=u+aS
cv=int32(*_u8(a,uint32(aQ)))
if cv!=0{aQ=aQ+aS
u=cu
aR=aR-aS
J=cv
goto a6
}
ag=cu
ah=0
A:cw=ag
cx=ah
a7:fd=int32(*_u8(a,uint32(cw)))
if cx-fd==0{goto n
}
a8:fe=int32(*_u8(a,uint32(l1)+9))
if fe==0{goto Q
}
cy= *_i32(a,uint32(l1))
ff= *_i32(a,uint32(cy))
cz=ff-1
*_i32(a,uint32(cy))=cz
if cz!=0{goto Q
}
fg= *_i32(a,uint32(l1))
Fn13802(m,fg)
a=m.M
fh=m.ExcPending
if fh!=0{goto a
}
Q:if 32769<=uint32(f){goto d
}
goto b
a9:c1=aG
a3=cZ
a4=aF
goto an
aM:eP=int32(*_u8(a,uint32(l1)+9))
if eP==0{goto R
}
bW= *_i32(a,uint32(l1))
eQ= *_i32(a,uint32(bW))
bX=eQ-1
*_i32(a,uint32(bW))=bX
if bX!=0{goto R
}
eR= *_i32(a,uint32(l1))
Fn13802(m,eR)
a=m.M
eS=m.ExcPending
if eS!=0{goto a
}
R:if 32769<=uint32(f){goto d
}
goto b
aN:aC=aA
goto aO
aP:bZ=1
goto aQ
aR:aE=aC
aF=0
aG=0
goto aV
aS:Y=b1
goto aT
aU:eV=95
*_u8(a,uint32(o))=uint8(eV)
Z=o+2
b2=aB
ba:aD=b2&255
switch aD-32{case 0,14:goto S
case 1,2,3,4,5,6,7,8,9,10,11,12,13:goto B
default:}
if aD==91{goto S
}
if aD!=0{goto B
}
if c==0{c2=k
goto ao
}
eW=Fn37997(m,c)
a=m.M
j=eW
d=c
l=k
goto L
B:eY=int32(*_u8(a,uint32(Z)))
Z=Z+1
b2=eY
goto ba
S:eX=95
*_u8(a,uint32(Z-1))=uint8(eX)
goto B
e:cZ= *_i32(a,uint32(p))
fM=int32(*_u8(a,uint32(aE)+1))
if fM==91{goto bb
}
goto a9
aW:e1=Fn13256(m)
a=m.M
e2=m.ExcPending
if e2!=0{goto a
}
*_i32(a,uint32(b)+32)=775
*_i32(a,uint32(b)+24)=e1
b3=Fn13301(m,k,b+24)
a=m.M
e3=m.ExcPending
if e3!=0{goto a
}
if b3!=0{p=b3
goto e
}
e4= *_i32(a,uint32(b)+24)
Fn13315(m,e4)
a=m.M
e5=m.ExcPending
if e5!=0{goto a
}
e6=int32(*_u8(a,uint32(l1)+9))
if e6==0{goto T
}
b4= *_i32(a,uint32(l1))
e7= *_i32(a,uint32(b4))
b5=e7-1
*_i32(a,uint32(b4))=b5
if b5!=0{goto T
}
e8= *_i32(a,uint32(l1))
Fn13802(m,e8)
a=m.M
e9=m.ExcPending
if e9!=0{goto a
}
T:if 32769<=uint32(f){goto d
}
goto b
n:aT=int32(*_i8(a,uint32(c)))
if 57<aT{goto o
}
if aT<=47{goto bc
}
bd:aU=b+8
K=0
cA=int32(*_u8(a,uint32(c)))
aV=base.B2i32(cA==45)
cB=c+aV
d7=int64(*_i8(a,uint32(cB)))
if base.B2i32(1<uint32(h))&base.B2i32(d7==48)!=0{v=K
goto h
}
if 19<h-aV{v=K
goto h
}
bv=d7-48
*_i64(a,uint32(aU))=bv
if cA==45{goto be
}
cC=1
bf:if h!=cC{goto bg
}
as=bv
bh:fk=int32(*_u8(a,uint32(c)))
if fk==45{goto bi
}
if as<0{v=K
goto h
}
bj:v=1
h:if v==0{goto o
}
at= *_i64(a,uint32(b)+8)
cH=0
fl=int32(*_u8(a,uint32(k)+8))
if fl&4!=0{goto bk
}
cJ= *_i32(a,uint32(k)+16)
fo= *_i32(a,uint32(k)+12)
cK= *_i32(a,uint32(cJ+(fo|base.I32_wrap_i64(at))<<2))
if cK== -1{aX=cH
goto C
}
cL=cK
bl:ai=cL+cJ
gK= *_i64(a,uint32(ai)+16)
if gK!=at{goto U
}
fp= *_i32(a,uint32(ai)+24)
if fp!=0{goto U
}
aY=ai
V:L=aY
bm:if L==0{goto bn
}
cU=int32(*_u8(a,uint32(L)+8))
if cU==12{goto bo
}
i=L
cW=cU
bp:if cW&255!=7{goto bq
}
O= *_i32(a,uint32(i))
fH= *_i32(a,uint32(O))
if uint32(fH)<2{p=i
goto e
}
fI=Fn13279(m,O)
a=m.M
fJ=m.ExcPending
if fJ!=0{goto a
}
*_i32(a,uint32(i)+8)=775
*_i32(a,uint32(i))=fI
fK=int32(*_u8(a,uint32(O)+4))
if fK&64!=0{p=i
goto e
}
fL= *_i32(a,uint32(O))
*_i32(a,uint32(O))=fL-1
p=i
goto e
aX:cb=b6
cc=0
goto aZ
a0:cd=9510108
ce=int32(*_u8(a,uint32(n)))
if ce==0{goto br
}
aK=q+2
s=cd
aL=6
H=ce
bs:cf=int32(*_u8(a,uint32(s)))
if H!=cf{ac=s
ad=H
goto D
}
if cf==0{ac=s
ad=H
goto D
}
if aL==0{ac=s
ad=H
goto D
}
aM=1
cg=s+aM
ch=int32(*_u8(a,uint32(aK)))
if ch!=0{aK=aK+aM
s=cg
aL=aL-aM
H=ch
goto bs
}
ac=cg
ad=0
D:ci=ac
cj=ad
bt:fb=int32(*_u8(a,uint32(ci)))
if cj-fb!=0{goto a8
}
goto a1
br:ci=cd
cj=0
goto bt
a2:cp=ck
cq=0
goto a4
a5:cw=cr
cx=0
goto a7
o:fq=Fn13251(m,k,c,h)
a=m.M
L=fq
goto bm
bc:if aT!=45{goto o
}
fi=int32(*_u8(a,uint32(c)+1))
if uint32((fi-58)&255)<246{goto o
}
goto bd
be:cC=2
goto bf
bg:cD=aV^ -1+h
d8=bv
aW=cB+1
bu:fj=int32(*_u8(a,uint32(aW)))
cE=fj-48
if 9<uint32(cE&255){v=K
goto h
}
bw=d8*10+base.I64_extend_i32_u(cE)&255
*_i64(a,uint32(aU))=bw
cF=1
cG=cD-cF
if cG!=0{cD=cG
d8=bw
aW=aW+cF
goto bu
}
as=bw
goto bh
bi:if as-1<0{v=K
goto h
}
*_i64(a,uint32(aU))=0-as
goto bj
C:aY=aX
goto V
bk:gJ=int64(*_u32(a,uint32(k)+20))
if uint64(at)<uint64(gJ){goto bv
}
bw:aY=0
goto V
bv:fm= *_i32(a,uint32(k)+16)
cI=fm+base.I32_wrap_i64(at)<<4
fn=int32(*_u8(a,uint32(cI)+8))
if fn!=0{aX=cI
goto C
}
goto bw
bx:aX=cH
goto C
U:cM= *_i32(a,uint32(ai)+12)
if cM!= -1{cL=cM
goto bl
}
goto bx
bn:fr=Fn13256(m)
a=m.M
fs=m.ExcPending
if fs!=0{goto a
}
*_i32(a,uint32(b)+16)=775
*_i32(a,uint32(b)+8)=fr
aZ=int32(*_i8(a,uint32(c)))
if 57<aZ{goto p
}
if aZ<=47{goto by
}
bz:a0=b+40
N=0
cN=int32(*_u8(a,uint32(c)))
a1=base.B2i32(cN==45)
cO=c+a1
d9=int64(*_i8(a,uint32(cO)))
if base.B2i32(1<uint32(h))&base.B2i32(d9==48)!=0{w=N
goto i
}
if 19<h-a1{w=N
goto i
}
bx=d9-48
*_i64(a,uint32(a0))=bx
if cN==45{goto bA
}
cP=1
bB:if h!=cP{goto bC
}
au=bx
bD:fv=int32(*_u8(a,uint32(c)))
if fv==45{goto bE
}
if au<0{w=N
goto i
}
bF:w=1
i:if w==0{goto p
}
gL= *_i64(a,uint32(b)+40)
fw=Fn13303(m,k,gL,b+8)
a=m.M
fx=m.ExcPending
if fx!=0{goto a
}
p=fw
goto e
p:fy=Fn13294(m,k,c,h,b+8)
a=m.M
fz=m.ExcPending
if fz!=0{goto a
}
p=fy
goto e
by:if aZ!=45{goto p
}
ft=int32(*_u8(a,uint32(c)+1))
if uint32((ft-58)&255)<246{goto p
}
goto bz
bA:cP=2
goto bB
bC:cQ=a1^ -1+h
ea=bx
a2=cO+1
bG:fu=int32(*_u8(a,uint32(a2)))
cR=fu-48
if 9<uint32(cR&255){w=N
goto i
}
by=ea*10+base.I64_extend_i32_u(cR)&255
*_i64(a,uint32(a0))=by
cS=1
cT=cQ-cS
if cT!=0{cQ=cT
ea=by
a2=a2+cS
goto bG
}
au=by
goto bD
bE:if au-1<0{w=N
goto i
}
*_i64(a,uint32(a0))=0-au
goto bF
bo:cV= *_i32(a,uint32(L))
fA=int32(*_u8(a,uint32(cV)+8))
i=cV
cW=fA
goto bp
bq:fB=int32(*_u8(a,uint32(i)+9))
if fB==0{goto W
}
cX= *_i32(a,uint32(i))
fC= *_i32(a,uint32(cX))
cY=fC-1
*_i32(a,uint32(cX))=cY
if cY!=0{goto W
}
fD= *_i32(a,uint32(i))
Fn13802(m,fD)
a=m.M
fE=m.ExcPending
if fE!=0{goto a
}
W:fF=Fn13256(m)
a=m.M
fG=m.ExcPending
if fG!=0{goto a
}
*_i32(a,uint32(i)+8)=775
*_i32(a,uint32(i))=fF
p=i
goto e
bb:c0=aE+1
fN=0
*_u8(a,uint32(c0))=uint8(fN)
eb=d6+1
gM= *(*int64)(unsafe.Add(a,_consts[83]))
if gM<=eb{goto M
}
o=c0
c=aF
k=cZ
h=aG
d6=eb
goto aL
m:f2=int32(*(*uint8)(unsafe.Add(a,_consts[47])))
if f2==0{goto E
}
f3= *(*int32)(unsafe.Add(a,_consts[48]))
if l!=f3{goto E
}
bh=int32(*_i8(a,uint32(d)))
if 57<bh{goto q
}
if bh<=47{goto bH
}
bI:bi=b+8
T=0
dz=int32(*_u8(a,uint32(d)))
bj=base.B2i32(dz==45)
dA=d+bj
ec=int64(*_i8(a,uint32(dA)))
if base.B2i32(1<uint32(j))&base.B2i32(ec==48)!=0{B=T
goto j
}
if 19<j-bj{B=T
goto j
}
bz=ec-48
*_i64(a,uint32(bi))=bz
if dz==45{goto bJ
}
dB=1
bK:if j!=dB{goto bL
}
av=bz
bM:f6=int32(*_u8(a,uint32(d)))
if f6==45{goto bN
}
if av<0{B=T
goto j
}
bO:B=1
j:if B==0{goto q
}
aw= *_i64(a,uint32(b)+8)
dG=0
f7=int32(*_u8(a,uint32(l)+8))
if f7&4!=0{goto bP
}
dI= *_i32(a,uint32(l)+16)
ga= *_i32(a,uint32(l)+12)
dJ= *_i32(a,uint32(dI+(ga|base.I32_wrap_i64(aw))<<2))
if dJ== -1{bl=dG
goto F
}
dK=dJ
bQ:ar=dK+dI
gO= *_i64(a,uint32(ar)+16)
if gO!=aw{goto X
}
gb= *_i32(a,uint32(ar)+24)
if gb!=0{goto X
}
bm=ar
Y:if bm!=0{goto Z
}
E:bn=int32(*_i8(a,uint32(d)))
if 57<bn{goto r
}
if bn<=47{goto bR
}
bS:bo=b+8
U=0
dO=int32(*_u8(a,uint32(d)))
bp=base.B2i32(dO==45)
dP=d+bp
ee=int64(*_i8(a,uint32(dP)))
if base.B2i32(1<uint32(j))&base.B2i32(ee==48)!=0{C=U
goto k
}
if 19<j-bp{C=U
goto k
}
bB=ee-48
*_i64(a,uint32(bo))=bB
if dO==45{goto bT
}
dQ=1
bU:if j!=dQ{goto bV
}
ax=bB
bW:gj=int32(*_u8(a,uint32(d)))
if gj==45{goto bX
}
if ax<0{C=U
goto k
}
bY:C=1
k:if C==0{goto r
}
gP= *_i64(a,uint32(b)+8)
gk=Fn13303(m,l,gP,l1)
a=m.M
gl=m.ExcPending
if gl!=0{goto a
}
goto c
az:da=c5
db=0
goto aB
aC:dc=9510108
dd=int32(*_u8(a,uint32(n)))
if dd==0{goto bZ
}
a8=q+2
y=dc
a9=6
Q=dd
b0:de=int32(*_u8(a,uint32(y)))
if Q!=de{al=y
am=Q
goto G
}
if de==0{al=y
am=Q
goto G
}
if a9==0{al=y
am=Q
goto G
}
ba=1
df=y+ba
dg=int32(*_u8(a,uint32(a8)))
if dg!=0{a8=a8+ba
y=df
a9=a9-ba
Q=dg
goto b0
}
al=df
am=0
G:dh=al
di=am
b1:fV=int32(*_u8(a,uint32(dh)))
if di-fV!=0{goto aK
}
goto aD
bZ:dh=dc
di=0
goto b1
aE:do=dj
dp=0
goto aG
aH:dv=dq
dw=0
goto aJ
Z:gd=int32(*_u8(a,uint32(l1)+9))
if gd==0{goto c
}
dM= *_i32(a,uint32(l1))
ge= *_i32(a,uint32(dM))
dN=ge-1
*_i32(a,uint32(dM))=dN
if dN!=0{goto c
}
gf= *_i32(a,uint32(l1))
Fn13802(m,gf)
a=m.M
gg=m.ExcPending
if gg!=0{goto a
}
goto c
q:gc=Fn13251(m,l,d,j)
a=m.M
if gc==0{goto E
}
goto Z
bH:if bh!=45{goto q
}
f4=int32(*_u8(a,uint32(d)+1))
if uint32((f4-58)&255)<246{goto q
}
goto bI
bJ:dB=2
goto bK
bL:dC=bj^ -1+j
ed=bz
bk=dA+1
b2:f5=int32(*_u8(a,uint32(bk)))
dD=f5-48
if 9<uint32(dD&255){B=T
goto j
}
bA=ed*10+base.I64_extend_i32_u(dD)&255
*_i64(a,uint32(bi))=bA
dE=1
dF=dC-dE
if dF!=0{dC=dF
ed=bA
bk=bk+dE
goto b2
}
av=bA
goto bM
bN:if av-1<0{B=T
goto j
}
*_i64(a,uint32(bi))=0-av
goto bO
F:bm=bl
goto Y
bP:gN=int64(*_u32(a,uint32(l)+20))
if uint64(aw)<uint64(gN){goto b3
}
b4:bm=0
goto Y
b3:f8= *_i32(a,uint32(l)+16)
dH=f8+base.I32_wrap_i64(aw)<<4
f9=int32(*_u8(a,uint32(dH)+8))
if f9!=0{bl=dH
goto F
}
goto b4
b5:bl=dG
goto F
X:dL= *_i32(a,uint32(ar)+12)
if dL!= -1{dK=dL
goto bQ
}
goto b5
r:gm= *(*int32)(unsafe.Add(a,_consts[77]))
V=m.T0[gm].(func(*base.Module,int32,int32,int32)int32)(m,d,j,0)
a=m.M
gn=m.ExcPending
if gn!=0{goto a
}
gp=Fn13287(m,l,V,l1)
a=m.M
gq=m.ExcPending
if gq!=0{goto a
}
gr=int32(*_u8(a,uint32(V)+4))
if gr&64!=0{goto c
}
gs= *_i32(a,uint32(V))
dV=gs-1
*_i32(a,uint32(V))=dV
if dV!=0{goto c
}
Fn11415(m,V)
a=m.M
gt=m.ExcPending
if gt!=0{goto a
}
goto c
bR:if bn!=45{goto r
}
gh=int32(*_u8(a,uint32(d)+1))
if uint32((gh-58)&255)<246{goto r
}
goto bS
bT:dQ=2
goto bU
bV:dR=bp^ -1+j
ef=bB
bq=dP+1
b6:gi=int32(*_u8(a,uint32(bq)))
dS=gi-48
if 9<uint32(dS&255){C=U
goto k
}
bC=ef*10+base.I64_extend_i32_u(dS)&255
*_i64(a,uint32(bo))=bC
dT=1
dU=dR-dT
if dU!=0{dR=dU
ef=bC
bq=bq+dT
goto b6
}
ax=bC
goto bW
bX:if ax-1<0{C=U
goto k
}
*_i64(a,uint32(bo))=0-ax
goto bY
l:gz=Fn13311(m,dW,e,g)
a=m.M
gA=m.ExcPending
if gA!=0{goto a
}
goto ax
ap:if br!=45{goto l
}
gu=int32(*_u8(a,uint32(e)+1))
if uint32((gu-58)&255)<246{goto l
}
goto aq
ar:dZ=2
goto as
at:d0=bt^ -1+g
eh=bD
bu=dY+1
b7:gv=int32(*_u8(a,uint32(bu)))
d1=gv-48
if 9<uint32(d1&255){D=W
goto g
}
bE=eh*10+base.I64_extend_i32_u(d1)&255
*_i64(a,uint32(bs))=bE
d2=1
d3=d0-d2
if d3!=0{d0=d3
eh=bE
bu=bu+d2
goto b7
}
ay=bE
goto au
av:if ay-1<0{D=W
goto g
}
*_i64(a,uint32(bs))=0-ay
goto aw
ay:gR= *(*int64)(unsafe.Add(a,_consts[83]))
*_i64(a,uint32(b))=gR
Fn10898(m,0,2,9465711,b)
a=m.M
gG=m.ExcPending
if gG!=0{goto a
}
goto O
goto O
}
func Fn11995(m*base.Module){a:=m.M
var c,d,b,e int32
c=Fn13602(m,28091176)
a=m.M
d=m.ExcPending
if d!=0{return
}
*(*int32)(unsafe.Add(a,_consts[84]))=c
b= *(*int32)(unsafe.Add(a,_consts[81]))
e= *_i32(a,uint32(b))
*_i32(a,uint32(b))=28089832
*(*int32)(unsafe.Add(a,_consts[85]))=e
return
}
func Fn14412(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var a5,g,ap,a6,a7,U,a8,a9,ba,bb,l,n,V,u,bc,bd int32
var be,bf,W,X,B,Y,bg,bh,bi,bj,bk,aq,bl,C,bm,D int32
var k,ar,bn,Z,bo,bp,as,bq,br,bs,at,bt,bu,aa,E,v int32
var ab,au,bv,bw,bx,b,by,av,h,i,d,aw,ax,w,bz,bA int32
var ay,bB,bC,bD,F,ac,ad,ae,bE,bF,bG,bH,bI,az,bJ,af int32
var G,bK,H,I,e,x,J,aA,q,aB,j,aC,K,bL,bM,aD int32
var r,ag,aE,L,ah,bN,N,O,aF,aG,aH,aI,bO,o,P,bP int32
var bQ,bR,ai,bS,aJ,bT,aj,aK,bU,bV,bW,Q,bX,aL,aM,aN int32
var bY,aO,aP,bZ,p,s,c,R,b0,b1,b2,b3,aQ,b4,ak,b5 int32
var aR,aS,b6,b7,aT,aU,al,aV,b8,aW,b9,y,aX,aY,ca,am int32
var an,aZ,a0,cb,S,T,cc,t,ao,a1,a2,cd,ce,a3,a4,cf int32
var cg,f,z,A int32
_=bX
a5=m.G0
g=a5-16
m.G0=g
ap= *_i32(a,uint32(l0)+64)
if ap==0{goto m
}
a6= *_i32(a,uint32(l0)+96)
a7= *_i32(a,uint32(l0)+100)
if a6!=a7{goto m
}
z=g
A=1
e:m.G0=z+16
return A
m:U=1
a8= *_i32(a,uint32(l0)+84)
if uint32(l1)<=uint32(a8){z=g
A=U
goto e
}
a9= *_i32(a,uint32(l0)+104)
if a9!=0{goto b
}
if ap!=0{goto u
}
bb= *_i32(a,uint32(l0)+100)
l=bb
v:n= *_i32(a,uint32(l0)+96)
V=l-n
if 2<V{D=l
goto f
}
u= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(g)+8)=0
if n!=u{goto n
}
bc= *_i32(a,uint32(l0)+92)
w:if base.B2i32(l==bc)==0{goto n
}
*_i32(a,uint32(g)+8)=0
goto w
a:z=f
A=0
goto e
b:aa= *_i32(a,uint32(l0)+80)
E= *_i32(a,uint32(l0)+68)
v= *_i32(a,uint32(l0)+76)
if uint32(v)<=uint32(E){goto o
}
if uint32(aa)<=uint32(v){goto o
}
ab=aa-v
if ab!=0{goto x
}
y:au= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(l0)+76)=au
*_i32(a,uint32(l0)+80)=au+ab
p:bv= *_i32(a,uint32(l0)+84)
if uint32(bv)<uint32(l1){goto z
}
t=l0
ao=g
a1=U
A:a2= *_i32(a,uint32(t)+108)
if uint32(a2)<2147483647{z=ao
A=a1
goto e
}
*_i32(a,uint32(t)+12)= -1
*_i32(a,uint32(t)+8)=a2
*_i32(a,uint32(t)+4)=8841273
*_i32(a,uint32(t))=2
f=ao
goto a
h: *_i32(a,uint32(l0)+104)=1
goto b
B: *_i32(a,uint32(l0)+12)= -1
*_i32(a,uint32(l0)+4)=8644856
*_i32(a,uint32(l0))=2
bu= *_i32(a,uint32(l0)+108)
*_i32(a,uint32(l0)+8)=bu
f=g
goto a
f:k= *_i32(a,uint32(l0)+96)
ar=D-k
if ar<2{goto h
}
bn=int32(*_u16(a,uint32(k)))
if bn==65279{goto C
}
bp=int32(*_u16(a,uint32(k)))
if bp==65534{goto D
}
if ar==2{goto h
}
br=int32(*_u16(a,uint32(k)))
bs=int32(*_u8(a,uint32(k+2)))
if br^48111|(bs^191)!=0{goto h
}
*_i32(a,uint32(l0)+104)=1
at=3
*_i32(a,uint32(l0)+96)=k+at
bt= *_i32(a,uint32(l0)+108)
*_i32(a,uint32(l0)+108)=bt+at
goto b
u:ba= *_i32(a,uint32(l0)+100)
D=ba
goto f
E: *_i32(a,uint32(l0)+64)=1
D=C
goto f
n:if uint32(l)<=uint32(n){W=n
X=l
B=u
goto q
}
if uint32(n)<=uint32(u){W=n
X=l
B=u
goto q
}
if V!=0{goto F
}
G:bd= *_i32(a,uint32(l0)+96)
be= *_i32(a,uint32(l0)+100)
bf= *_i32(a,uint32(l0)+88)
W=bd
X=be
B=bf
q: *_i32(a,uint32(l0)+96)=B
Y=X+(B-W)
*_i32(a,uint32(l0)+100)=Y
bg= *_i32(a,uint32(l0)+48)
bh= *_i32(a,uint32(l0)+92)
bi= *_i32(a,uint32(l0)+44)
bj=m.T0[bi].(func(*base.Module,int32,int32,int32,int32)int32)(m,bg,Y,bh-Y,g+8)
a=m.M
bk=m.ExcPending
if bk!=0{goto r
}
if bj==0{goto B
}
aq= *_i32(a,uint32(g)+8)
bl= *_i32(a,uint32(l0)+100)
C=aq+bl
*_i32(a,uint32(l0)+100)=C
if aq!=0{goto H
}
goto E
F:base.MemoryCopy(m,u,n,V)
goto G
r:return 0
H:bm= *_i32(a,uint32(l0)+64)
if bm==0{l=C
goto v
}
D=C
goto f
C:Z=2
*_i32(a,uint32(l0)+104)=Z
*_i32(a,uint32(l0)+96)=k+Z
bo= *_i32(a,uint32(l0)+108)
*_i32(a,uint32(l0)+108)=bo+Z
goto b
D: *_i32(a,uint32(l0)+104)=3
as=2
*_i32(a,uint32(l0)+96)=k+as
bq= *_i32(a,uint32(l0)+108)
*_i32(a,uint32(l0)+108)=bq+as
goto b
o:if v!=aa{goto p
}
*_i32(a,uint32(l0)+80)=E
*_i32(a,uint32(l0)+76)=E
goto p
x:base.MemoryCopy(m,E,v,ab)
goto y
I:a3= *_i32(a,uint32(b)+80)
a4=1
*_i32(a,uint32(b)+80)=a3+a4
cf=0
*_u8(a,uint32(a3))=uint8(cf)
cg= *_i32(a,uint32(b)+84)
*_i32(a,uint32(b)+84)=cg+a4
z=d
A=aw
goto e
J: *_i32(a,uint32(b)+12)=j
*_i32(a,uint32(b)+4)=8506025
*_i32(a,uint32(b))=2
ce= *_i32(a,uint32(b)+108)
*_i32(a,uint32(b)+8)=ce
f=d
goto a
K: *_i32(a,uint32(b)+12)= -1
*_i32(a,uint32(b)+4)=8644856
*_i32(a,uint32(b))=2
cd= *_i32(a,uint32(b)+108)
*_i32(a,uint32(b)+8)=cd
f=d
goto a
z:bw= *_i32(a,uint32(l0)+100)
bx= *_i32(a,uint32(l0)+96)
b=l0
by=l1
av=0
h=bx
i=bw
d=g
aw=U
L:ax=0
if base.B2i32(av&1==ax)&base.B2i32(h!=i)==ax{goto M
}
H=h
I=i
N:if H!=I{goto O
}
aZ=H
a0=I
P:cb= *_i32(a,uint32(b)+64)
if cb!=0{goto I
}
S=aZ
T=a0
i:cc= *_i32(a,uint32(b)+84)
if uint32(cc)<uint32(by){av=1
h=S
i=T
goto L
}
t=b
ao=d
a1=aw
goto A
M: *_i32(a,uint32(d)+12)=0
w= *_i32(a,uint32(b)+88)
if h==w{goto Q
}
R:bA= *_i32(a,uint32(b)+64)
if bA!=0{G=i
goto j
}
if uint32(h)<=uint32(w){F=w
ac=h
ad=i
goto s
}
if uint32(i)<=uint32(h){F=w
ac=h
ad=i
goto s
}
ay=i-h
if ay!=0{goto S
}
T:bB= *_i32(a,uint32(b)+100)
bC= *_i32(a,uint32(b)+88)
bD= *_i32(a,uint32(b)+96)
F=bC
ac=bD
ad=bB
s: *_i32(a,uint32(b)+96)=F
ae=ad+(F-ac)
*_i32(a,uint32(b)+100)=ae
bE= *_i32(a,uint32(b)+48)
bF= *_i32(a,uint32(b)+92)
bG= *_i32(a,uint32(b)+44)
bH=m.T0[bG].(func(*base.Module,int32,int32,int32,int32)int32)(m,bE,ae,bF-ae,d+12)
a=m.M
bI=m.ExcPending
if bI!=0{goto r
}
if bH==0{goto K
}
az= *_i32(a,uint32(d)+12)
bJ= *_i32(a,uint32(b)+100)
af=az+bJ
*_i32(a,uint32(b)+100)=af
if az!=0{G=af
goto j
}
*_i32(a,uint32(b)+64)=1
G=af
j:bK= *_i32(a,uint32(b)+96)
H=bK
I=G
goto N
Q:bz= *_i32(a,uint32(b)+92)
if i==bz{G=i
goto j
}
goto R
S:base.MemoryCopy(m,w,h,ay)
goto T
O:e=H
x=I
U:J=x-e
aA=0
q= *_i32(a,uint32(b)+104)
switch q-1{case 0:goto V
case 1,2:goto W
default:c=aA
R=aA
}
t:b0=base.B2i32(65535<uint32(c))
if 65535<uint32(c){goto c
}
if uint32(c-57344)<8190{goto c
}
if uint32(c-160)<55136{goto c
}
if c==133{goto c
}
if uint32(c-32)<95{goto c
}
*_i32(a,uint32(b)+12)=c
*_i32(a,uint32(b)+4)=9024543
*_i32(a,uint32(b))=2
b1= *_i32(a,uint32(b)+108)
*_i32(a,uint32(b)+8)=b1
f=d
goto a
X:aZ=am
a0=an
goto P
d:aX= *_i32(a,uint32(b)+80)
aY=1
*_i32(a,uint32(b)+80)=aX+aY
*_u8(a,uint32(aX))=uint8(y)
ca= *_i32(a,uint32(b)+84)
*_i32(a,uint32(b)+84)=ca+aY
am= *_i32(a,uint32(b)+96)
an= *_i32(a,uint32(b)+100)
if am!=an{e=am
x=an
goto U
}
goto X
c: *_i32(a,uint32(b)+96)=e+R
b3= *_i32(a,uint32(b)+108)
*_i32(a,uint32(b)+108)=b3+R
if uint32(c)<=127{y=c
goto d
}
if uint32(c)<=2047{goto Y
}
ak= *_i32(a,uint32(b)+80)
*_i32(a,uint32(b)+80)=ak+1
if b0==0{goto Z
}
b7=int32(uint32(c)>>18)-16
*_u8(a,uint32(ak))=uint8(b7)
aT= *_i32(a,uint32(b)+80)
aU=1
*_i32(a,uint32(b)+80)=aT+aU
al=63
aV=128
b8=int32(uint32(c)>>12)&al|aV
*_u8(a,uint32(aT))=uint8(b8)
aW= *_i32(a,uint32(b)+80)
*_i32(a,uint32(b)+80)=aW+aU
b9=int32(uint32(c)>>6)&al|aV
*_u8(a,uint32(aW))=uint8(b9)
y=c&al| -128
goto d
aa: *_i32(a,uint32(b)+96)=e+s
b2= *_i32(a,uint32(b)+108)
*_i32(a,uint32(b)+108)=b2+s
y=p
goto d
k:if 13<uint32(p){c=p
R=s
goto t
}
if int32(1)<<(uint(p)%32)&9728!=0{goto aa
}
c=p
R=s
goto t
W:if uint32(J)<=1{goto ab
}
ai=2
bS=int32(*_u8(a,uint32(e+base.B2i32(q==ai))))
aJ=bS<<8
bT=int32(*_u8(a,uint32(e+base.B2i32(q!=ai))))
aj=aJ|bT
aK=aJ&64512
if aK!=55296{goto ac
}
if uint32(J)<=3{goto ad
}
Q=2
bX=base.B2i32(q!=Q)
if q!=Q{goto ae
}
aL=3
af:aM=int32(*_u8(a,uint32(e+aL)))
if q!=Q{goto ag
}
aN=2
ah:bY=int32(*_u8(a,uint32(e+aN)))
aO=aM<<8|bY
if aM&252!=220{goto ai
}
p=aj<<10&1047552|aO&1023+65536
s=4
goto k
V:aB=int32(*_i8(a,uint32(e)))
j=aB&255
if 0<=aB{o=j
P=1
goto g
}
if j&224!=192{goto aj
}
if 1<uint32(J){goto ak
}
al:bL= *_i32(a,uint32(b)+64)
if bL==0{S=e
T=x
goto i
}
*_i32(a,uint32(b)+12)= -1
*_i32(a,uint32(b)+4)=8988614
*_i32(a,uint32(b))=2
bM= *_i32(a,uint32(b)+108)
*_i32(a,uint32(b)+8)=bM
f=d
goto a
g:if base.B2i32(o&-2048!=55296)&base.B2i32(uint32(o)<=1114111)!=0{p=o
s=P
goto k
}
*_i32(a,uint32(b)+12)=o
*_i32(a,uint32(b)+4)=8661005
*_i32(a,uint32(b))=2
bP= *_i32(a,uint32(b)+108)
*_i32(a,uint32(b)+8)=bP
f=d
goto a
l:aE=ag
L=1
am:ah=int32(*_u8(a,uint32(e+L)))
if ah&192!=128{goto an
}
N=aE<<6
O=ah&63|N
aF=L+1
if r!=aF{aE=O
L=aF
goto am
}
aG=2
if base.B2i32(r==aG)&base.B2i32(127<uint32(N))!=0{o=O
P=aG
goto g
}
aH=3
if base.B2i32(r==aH)&base.B2i32(2047<uint32(N))!=0{o=O
P=aH
goto g
}
aI=4
if base.B2i32(r==aI)&base.B2i32(65535<uint32(N))!=0{o=O
P=aI
goto g
}
*_i32(a,uint32(b)+12)= -1
*_i32(a,uint32(b)+4)=8988909
*_i32(a,uint32(b))=2
bO= *_i32(a,uint32(b)+108)
*_i32(a,uint32(b)+8)=bO
f=d
goto a
ao:if j&248==240{goto ap
}
aD=0
aq:r=K
ag=aD
goto l
ak:r=2
ag=j&31
goto l
aj:aC=j&240
if aC==224{goto ar
}
if j&248!=240{goto J
}
K=4
as:if uint32(J)<uint32(K){goto al
}
if aC!=224{goto ao
}
r=K
ag=j&15
goto l
ar:K=3
goto as
ap:aD=j&7
goto aq
an: *_i32(a,uint32(b)+12)=ah
*_i32(a,uint32(b)+4)=8505957
*_i32(a,uint32(b))=2
bN= *_i32(a,uint32(b)+108)
*_i32(a,uint32(b)+8)=bN+L
f=d
goto a
ab:bQ= *_i32(a,uint32(b)+64)
if bQ==0{S=e
T=x
goto i
}
*_i32(a,uint32(b)+12)= -1
*_i32(a,uint32(b)+4)=8661124
*_i32(a,uint32(b))=2
bR= *_i32(a,uint32(b)+108)
*_i32(a,uint32(b)+8)=bR
f=d
goto a
ac:if aK!=56320{p=aj
s=ai
goto k
}
*_i32(a,uint32(b)+12)=aj
*_i32(a,uint32(b)+4)=9153909
*_i32(a,uint32(b))=2
bU= *_i32(a,uint32(b)+108)
*_i32(a,uint32(b)+8)=bU
f=d
goto a
ad:bV= *_i32(a,uint32(b)+64)
if bV==0{S=e
T=x
goto i
}
*_i32(a,uint32(b)+12)= -1
*_i32(a,uint32(b)+4)=8652515
*_i32(a,uint32(b))=2
bW= *_i32(a,uint32(b)+108)
*_i32(a,uint32(b)+8)=bW
f=d
goto a
ae:aL=Q
goto af
ag:aN=3
goto ah
ai: *_i32(a,uint32(b)+12)=aO
*_i32(a,uint32(b)+4)=9153911
aP=2
*_i32(a,uint32(b))=aP
bZ= *_i32(a,uint32(b)+108)
*_i32(a,uint32(b)+8)=bZ+aP
f=d
goto a
Y:aQ= *_i32(a,uint32(b)+80)
*_i32(a,uint32(b)+80)=aQ+1
b4=int32(uint32(c)>>6)|192
*_u8(a,uint32(aQ))=uint8(b4)
y=c&63| -128
goto d
Z:b5=int32(uint32(c)>>12)|224
*_u8(a,uint32(ak))=uint8(b5)
aR= *_i32(a,uint32(b)+80)
*_i32(a,uint32(b)+80)=aR+1
aS=63
b6=int32(uint32(c)>>6)&aS|128
*_u8(a,uint32(aR))=uint8(b6)
y=c&aS| -128
goto d
}
func Fn14711(m*base.Module,l0 int32)int32{var b,c,g,i,j,k,h,l,n,o,p,e,q,r,s,t int32
var u,v,w,x,y,z,d,A,B,C,D,E,f,a int32
b=1
if uint32(l0-592)<89{goto a
}
if uint32(l0-506)<30{goto a
}
c=l0& -2
if c==500{goto a
}
if uint32(l0-461)<36{goto a
}
if uint32(l0-384)<68{goto a
}
if uint32(l0-330)<53{goto a
}
if uint32(l0-321)<8{goto a
}
if uint32(l0-308)<11{goto a
}
if uint32(l0-256)<50{goto a
}
g=l0& -8
if g==248{goto a
}
if uint32(l0-216)<31{goto a
}
if uint32(l0-192)<23{goto a
}
if uint32(l0&-33-65)<26{goto a
}
if uint32(l0-699)<7{goto a
}
i=l0-902
if int32(1)<<(uint(i)%32)&93!=0{goto e
}
j=0
f:if j!=0{goto a
}
if uint32(l0-910)<20{goto a
}
if uint32(l0-931)<44{goto a
}
k=l0-976
if base.B2i32(uint32(k)<=16)&(int32(base.Ui32(int32(87167))>>(uint(k)%32))&1)!=0{goto a
}
if c==1272{goto a
}
if uint32(l0-1262)<8{goto a
}
if uint32(l0-1232)<28{goto a
}
if uint32(l0-1227)<2{goto a
}
if uint32(l0-1223)<2{goto a
}
if uint32(l0-1168)<53{goto a
}
if uint32(l0-1118)<36{goto a
}
if uint32(l0-1105)<12{goto a
}
if uint32(l0-1038)<66{goto a
}
if uint32(l0-994)<18{goto a
}
if uint32(l0-1025)<12{goto a
}
h=l0& -4
if h==1744{goto a
}
if uint32(l0-1728)<15{goto a
}
if uint32(l0-1722)<5{goto a
}
if uint32(l0-1649)<71{goto a
}
if uint32(l0-1601)<10{goto a
}
if uint32(l0-1569)<26{goto a
}
if uint32(l0-1520)<3{goto a
}
if uint32(l0-1488)<27{goto a
}
if uint32(l0-1377)<38{goto a
}
if l0==1369{goto a
}
if uint32(l0-1329)<38{goto a
}
l=l0-1749
if int32(1)<<(uint(l)%32)&196609!=0{goto g
}
n=0
h:if n!=0{goto a
}
if uint32(l0-2451)<22{goto a
}
if uint32(l0-2447)<2{goto a
}
if uint32(l0-2437)<8{goto a
}
if uint32(l0-2392)<10{goto a
}
if l0==2365{goto a
}
if uint32(l0-2309)<53{goto a
}
o=l0-2474
if base.B2i32(uint32(o)<9)&int32(base.Ui32(int32(383))>>(uint(o)%32))!=0{goto a
}
if uint32(l0-2579)<22{goto a
}
switch l0-2486{case 0,1,2,3,38,39,41,42,43,58,59,79,80,81,82,83,84,89,90,116,117,118,119,120,121,122,124,125,127,128,130,131,163,164,165,166,168:d=1
goto c
default:}
if uint32(l0-2674)<3{goto a
}
p=l0-2693
if base.B2i32(uint32(p)<9)&int32(base.Ui32(int32(383))>>(uint(p)%32))!=0{goto a
}
if uint32(l0-2707)<22{goto a
}
e=1
switch l0-2703{case 0,1,2,27,28,29,30,31,32,33,35,36,38,39,40,41,42,46,81:d=e
goto c
default:}
if uint32(l0-2835)<22{goto a
}
switch l0-2821{case 0,1,2,3,4,5,6,7,10,11,37,38,39,40,41,42,43,45,46,49,50,51,52,56,87,88,90,91,92,128,129,130,131,132,133,137,138,139,141,142,143,144,148,149,151:d=e
goto c
default:}
if uint32(l0-3242)<10{goto a
}
if uint32(l0-3218)<23{goto a
}
if uint32(l0-3214)<3{goto a
}
if uint32(l0-3205)<8{goto a
}
if c==3168{goto a
}
if uint32(l0-3125)<5{goto a
}
if uint32(l0-3114)<10{goto a
}
if uint32(l0-3090)<23{goto a
}
if uint32(l0-3086)<3{goto a
}
if uint32(l0-3077)<8{goto a
}
if uint32(l0-2999)<3{goto a
}
if uint32(l0-2990)<8{goto a
}
if uint32(l0-2984)<3{goto a
}
if c==2974{goto a
}
if uint32(l0-2979)<2{goto a
}
q=l0-3253
if uint32(q)<42{goto i
}
j:if uint32(l0-3585)<46{goto a
}
if c==3424{goto a
}
if uint32(l0-3370)<16{goto a
}
if uint32(l0-3346)<23{goto a
}
if uint32(l0-3342)<3{goto a
}
if c==3296{goto a
}
if uint32(l0-3333)<8{goto a
}
switch l0-3632{case 0,2,3,16,17,18,19,20,21,81,82,84,87,88,90,93:d=e
goto c
default:}
if h==3732{goto a
}
if uint32(l0-3737)<7{goto a
}
r=l0-3745
if base.B2i32(uint32(r)<7)&int32(base.Ui32(int32(87))>>(uint(r)%32))!=0{goto a
}
if c==3754{goto a
}
s=l0-3757
if base.B2i32(uint32(s)<=16)&(int32(base.Ui32(int32(65643))>>(uint(s)%32))&1)!=0{goto a
}
if uint32(l0-4304)<39{goto a
}
if uint32(l0-4256)<38{goto a
}
if uint32(l0-3913)<33{goto a
}
if uint32(l0-3776)<5{goto a
}
if g==3904{goto a
}
t=l0-4352
if base.B2i32(uint32(t)<10)&int32(base.Ui32(int32(749))>>(uint(t)%32))!=0{goto a
}
if uint32(l0-4363)<2{goto a
}
switch l0-4366{case 0,1,2,3,4,46,48,50,62,64,66,70,71,75,81,82,83,85,87,89,91:d=1
goto c
default:}
if uint32(l0-4461)<2{goto a
}
u=l0-4466
if 58<=uint32(u){goto k
}
if c==4526{goto a
}
if base.I32_wrap_i64(int64(base.Ui64(int64(162147178771382283))>>(uint(base.I64_extend_i32_u(u))%64)))&1!=0{goto a
}
l:switch l0-4535{case 0,1,3,5,6,7,8,9,10,11,52,57,66:d=1
goto c
default:}
if g==8016{goto a
}
if uint32(l0-8008)<6{goto a
}
if uint32(l0-7968)<38{goto a
}
if uint32(l0-7960)<6{goto a
}
if uint32(l0-7936)<22{goto a
}
if uint32(l0-7680)<156{goto a
}
if uint32(l0-7840)<90{goto a
}
v=l0-8025
if int32(1)<<(uint(v)%32)&21!=0{goto m
}
w=0
n:if w!=0{goto a
}
if uint32(l0-8031)<31{goto a
}
if uint32(l0-8064)<53{goto a
}
x=l0-8118
if base.B2i32(uint32(x)<=8)&(int32(base.Ui32(int32(383))>>(uint(x)%32))&1)!=0{goto a
}
if uint32(l0-8178)<3{goto a
}
if uint32(l0-8160)<13{goto a
}
if uint32(l0-8150)<6{goto a
}
if h==8144{goto a
}
if uint32(l0-8130)<3{goto a
}
if uint32(l0-8134)<7{goto a
}
if uint32(l0-8182)<7{goto a
}
y=l0-8486
if int32(1)<<(uint(y)%32)&305!=0{goto o
}
z=0
p:if z!=0{goto a
}
if uint32(l0-44032)<11172{goto a
}
if uint32(l0-12549)<40{goto a
}
if uint32(l0-12449)<90{goto a
}
if uint32(l0-8576)<3{goto a
}
if uint32(l0-12353)<84{d=1
goto c
}
A=base.B2i32(uint32(l0-19968)<20902)|base.B2i32(uint32(l0-12321)<9)|base.B2i32(l0==12295)
q:if A!=0{a=b
goto b
}
B=l0-45
if int32(1)<<(uint(B)%32)&8195!=0{goto r
}
C=0
s:if C!=0{a=b
goto b
}
if l0==95{a=b
goto b
}
if uint32(l0-1443)<23{a=b
goto b
}
if uint32(l0-1425)<17{a=b
goto b
}
if uint32(l0-1155)<4{a=b
goto b
}
if uint32(l0-768)<70{a=b
goto b
}
if l0&-2==864{a=b
goto b
}
switch l0-1467{case 0,1,2,4,6,7,9,144,145,146,147,148,149,150,151,181,283,284,285,286,287,288,289,290,291,292,293,294,295,296,297,300,301,303,304,305,306:a=b
goto b
case 3,5,8,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,90,91,92,93,94,95,96,97,98,99,100,101,102,103,104,105,106,107,108,109,110,111,112,113,114,115,116,117,118,119,120,121,122,123,124,125,126,127,128,129,130,131,132,133,134,135,136,137,138,139,140,141,142,143,152,153,154,155,156,157,158,159,160,161,162,163,164,165,166,167,168,169,170,171,172,173,174,175,176,177,178,179,180,182,183,184,185,186,187,188,189,190,191,192,193,194,195,196,197,198,199,200,201,202,203,204,205,206,207,208,209,210,211,212,213,214,215,216,217,218,219,220,221,222,223,224,225,226,227,228,229,230,231,232,233,234,235,236,237,238,239,240,241,242,243,244,245,246,247,248,249,250,251,252,253,254,255,256,257,258,259,260,261,262,263,264,265,266,267,268,269,270,271,272,273,274,275,276,277,278,279,280,281,282,298,299,302:goto t
default:}
if uint32(l0-2305)<3{a=b
goto b
}
if l0==2364{a=b
goto b
}
t:if uint32(l0-2366)<16{a=b
goto b
}
switch l0-2385{case 0,1,2,3,17,18,48,49,50,107,109,110,111,112,113,114,115,118,119,122,123,124,134,145,146,177,235,237,238,239,240,241,246,247,250,251,252,287,288,304,305,306,363,365,366,367,368,369,370,371,372,374,375,376,378,379,380,432,433,434,491,493,494,495,496,497,498,502,503,506,507,508,517,518,561,562,621,622,623,624,625,629,630,631,633,634,635,636,646:a=b
goto b
default:}
switch l0-3134{case 0,1,2,3,4,5,6,8,9,10,12,13,14,15,23,24,68,69,128,129,130,131,132,133,134,136,137,138,140,141,142,143,151,152,196,197,256,257,258,259,260,261,264,265,266,268,269,270,271,281,499:a=b
goto b
case 7,11,16,17,18,19,20,21,22,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66,67,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,90,91,92,93,94,95,96,97,98,99,100,101,102,103,104,105,106,107,108,109,110,111,112,113,114,115,116,117,118,119,120,121,122,123,124,125,126,127,135,139,144,145,146,147,148,149,150,153,154,155,156,157,158,159,160,161,162,163,164,165,166,167,168,169,170,171,172,173,174,175,176,177,178,179,180,181,182,183,184,185,186,187,188,189,190,191,192,193,194,195,198,199,200,201,202,203,204,205,206,207,208,209,210,211,212,213,214,215,216,217,218,219,220,221,222,223,224,225,226,227,228,229,230,231,232,233,234,235,236,237,238,239,240,241,242,243,244,245,246,247,248,249,250,251,252,253,254,255,262,263,267,272,273,274,275,276,277,278,279,280,282,283,284,285,286,287,288,289,290,291,292,293,294,295,296,297,298,299,300,301,302,303,304,305,306,307,308,309,310,311,312,313,314,315,316,317,318,319,320,321,322,323,324,325,326,327,328,329,330,331,332,333,334,335,336,337,338,339,340,341,342,343,344,345,346,347,348,349,350,351,352,353,354,355,356,357,358,359,360,361,362,363,364,365,366,367,368,369,370,371,372,373,374,375,376,377,378,379,380,381,382,383,384,385,386,387,388,389,390,391,392,393,394,395,396,397,398,399,400,401,402,403,404,405,406,407,408,409,410,411,412,413,414,415,416,417,418,419,420,421,422,423,424,425,426,427,428,429,430,431,432,433,434,435,436,437,438,439,440,441,442,443,444,445,446,447,448,449,450,451,452,453,454,455,456,457,458,459,460,461,462,463,464,465,466,467,468,469,470,471,472,473,474,475,476,477,478,479,480,481,482,483,484,485,486,487,488,489,490,491,492,493,494,495,496,497,498:goto u
default:}
if uint32(l0-3073)<3{a=b
goto b
}
u:if uint32(l0-3636)<7{a=b
goto b
}
switch l0-3655{case 0,1,2,3,4,5,6,7,106,109,110,111,112,113,114,116,117,129,130,131,132,133,134,209,210,238,240,242,247,248:a=b
goto b
default:}
if uint32(l0-3953)<20{a=b
goto b
}
if uint32(l0-3974)<6{a=b
goto b
}
D=l0-3984
if base.B2i32(uint32(D)<8)&int32(base.Ui32(int32(191))>>(uint(D)%32))!=0{a=b
goto b
}
if uint32(l0-3993)<21{a=b
goto b
}
E=l0-4017
if base.B2i32(uint32(E)<=8)&(int32(base.Ui32(int32(383))>>(uint(E)%32))&1)!=0{a=b
goto b
}
if l0==8417{a=b
goto b
}
if uint32(l0-8400)<13{a=b
goto b
}
if uint32(l0-12330)<6{a=b
goto b
}
if uint32(l0-12441)<2{a=b
goto b
}
if uint32(l0-3872)<10{a=b
goto b
}
f=l0& -130
if uint32(f-3664)<10{a=b
goto b
}
if uint32(l0-3430)<10{a=b
goto b
}
if uint32(f-3174)<10{a=b
goto b
}
if uint32(l0-3047)<9{a=b
goto b
}
if uint32(l0-2918)<10{a=b
goto b
}
if uint32(f-2662)<10{a=b
goto b
}
if uint32(f-2406)<10{a=b
goto b
}
if uint32(l0-1776)<10{a=b
goto b
}
if uint32(l0-48)<10{a=b
goto b
}
if uint32(l0-1632)<10{a=b
goto b
}
if l0<=3781{goto v
}
switch l0-12293{case 0,44,45,46,47,48:a=b
goto b
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43:goto d
default:}
if uint32(l0-12445)<2{a=b
goto b
}
if l0==3782{a=b
goto b
}
d:a=base.B2i32(uint32(l0-12540)<3)
b:return a
c:A=d
goto q
a:d=1
goto c
e:j=base.B2i32(uint32(i)<=6)
goto f
g:n=base.B2i32(uint32(l)<=17)
goto h
i:if base.I32_wrap_i64(int64(base.Ui64(int64(2199023255583))>>(uint(base.I64_extend_i32_u(q))%64)))&1!=0{d=e
goto c
}
goto j
k:if c==4526{goto a
}
goto l
m:w=base.B2i32(uint32(v)<=4)
goto n
o:z=base.B2i32(uint32(y)<=8)
goto p
r:C=base.B2i32(uint32(B)<=13)
goto s
v:if l0<=902{goto w
}
if l0==903{a=b
goto b
}
if l0==1600{a=b
goto b
}
if l0!=3654{goto d
}
a=b
goto b
w:if uint32(l0-720)<2{a=b
goto b
}
if l0!=183{goto d
}
a=b
goto b
}
func Fn14888(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var dl,Y,f,c,dm,aA,dn,Z,aB,G,do,ba,bb,aC,aa,ab int32
var dp,ac,H,ad,bc,bd,be,bf,aD,bg,dq,bh,bi,aE,bj,bk int32
var dr,ds,aF,aG,o,bl,bm,bn,bo,bp,bq,aH,dt,ae,br,bs int32
var bt,af,aI,aJ,du,dv,I,bu,bv,bw,aK,bx,dw,by,bz,aL int32
var bA,bB,bC,dx,J,bD,bE,dy,aM,bF,d,aN,bG,e,g,dz int32
var bH,b,h,ag,ah,dA,bI,ai,aO,dB,bJ,dC,bK,dD,bL,dE int32
var bM,dF,bN,dG,bO,bP,bQ,bR,bS,K,aj,bT,bU,bV,ak,L int32
var N,al,bW,bX,bY,bZ,aP,b0,b1,b2,b3,aQ,p,aR,aS,b4 int32
var dH,dI,b5,b6,am,b7,aT,b8,b9,ca,q,O,dJ,dK,cb,r int32
var aU,dL,dM,cc,s,an,cd,ao,i,P,aV,ce,dN,cf,cg,dO int32
var ap,j,aW,aX,aY,ch,Q,aZ,a0,dP,dQ,R,ci,aq,cj,ck int32
var cl,t,cm,cn,co,cp,cq,S,u,dR,dS,cr,a1,v,dT,dU int32
var cs,l,ar,ct,cu,cv,cw,cx,w,cy,cz,cA,cB,cC,T,x int32
var dV,dW,cD,a2,y,dX,dY,cE,a3,cF,as,at,cG,a4,cH,cI int32
var cJ,z,cK,cL,cM,cN,cO,k,dZ,cP,a5,au,cQ,a6,d0,U int32
var cR,av,cS,cT,cU,A,cV,cW,cX,cY,cZ,V,B,d1,d2,c0 int32
var a7,C,d3,d4,c1,n,aw,c2,c3,c4,c5,c6,D,c7,c8,c9 int32
var da,db,W,E,d5,d6,dc,a8,F,d7,d8,dd,a9,de,ax,ay int32
var df,X,dg,dh int32
var d9,di,dj,ea,eb,ec,ed,ee,ef,eg,eh,ei,ej,ek,az,dk int64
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
d9= *_i64(a,uint32(l1))
di=d9* -3523014627271114752
G= *_i32(a,uint32(l0)+180)
do= *_i32(a,uint32(G)+192)
ba= *_i32(a,uint32(l0)+12)
if uint32(aB)<=uint32(Z){goto u
}
bb=Z
v:dj= *_i64(a,uint32(l0)+80)
aC= *_i32(a,uint32(l0)+36)
aa= *_i32(a,uint32(l0)+40)
ab= *_i32(a,uint32(l0)+92)
dp= *_i32(a,uint32(l0)+220)
if dp==0{goto w
}
*_i32(a,uint32(l0)+28)=c
J=base.I32_wrap_i64(int64(uint64(di^dj)>>(uint(base.I64_extend_i32_u(56-aC))%64)))
x:bD=1
bE=bD<<(uint(bb)%32)
dy= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(l0)+88)=dy+J
aM=3
bF=int32(uint32(J)>>(uint(aM)%32))&536870880
d=aa+bF
aN=int32(*_u8(a,uint32(d)))
bG=ab+bF<<2
e=16843009
g=J&255*e
dz= *_i32(a,uint32(d)+28)
bH=g^dz
b= -2139062144
h=2113665
ag=24
ah=240
dA= *_i32(a,uint32(d)+24)
bI=dA^g
ai=28
aO=8
dB= *_i32(a,uint32(d)+20)
bJ=dB^g
dC= *_i32(a,uint32(d)+16)
bK=dC^g
dD= *_i32(a,uint32(d)+12)
bL=dD^g
dE= *_i32(a,uint32(d)+8)
bM=dE^g
dF= *_i32(a,uint32(d)+4)
bN=dF^g
dG= *_i32(a,uint32(d))
bO=dG^g
bP=(((int32(uint32((bH|b-e|bH)&b*h)>>(uint(ag)%32))&ah|int32(uint32((bI|b-e|bI)&b*h)>>(uint(ai)%32)))<<(uint(aO)%32)|int32(uint32((bJ|b-e|bJ)&b*h)>>(uint(ag)%32))&ah|int32(uint32((bK|b-e|bK)&b*h)>>(uint(ai)%32)))<<(uint(aO)%32)|int32(uint32((bL|b-e|bL)&b*h)>>(uint(ag)%32))&ah|int32(uint32((bM|b-e|bM)&b*h)>>(uint(ai)%32)))<<(uint(aO)%32)|int32(uint32((bN|b-e|bN)&b*h)>>(uint(ag)%32))&ah|int32(uint32((bO|b-e|bO)&b*h)>>(uint(ai)%32))
if bP== -1{goto y
}
bQ=int32(1)<<(uint(dm)%32)
if uint32(bQ)<uint32(c-aA){goto z
}
bR=aA
A:if dn!=0{goto B
}
bS=bR
C:K=0
aj=bE
az=base.I64_extend_i32_u(base.I32_rotr(bP^-1,aN))
D:bT=(base.I32_wrap_i64(base.I64_ctz(az))+aN)&31
if bT!=0{goto E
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
bW=0
H:bX=31
bY=(aN-1)&bX
if bY!=0{goto I
}
bZ=bX
J:aP=bZ+bY
*_u8(a,uint32(d))=uint8(aP)
*_u8(a,uint32(aP+d))=uint8(J)
b0= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=b0+1
*_i32(a,uint32(bG+aP<<2))=b0
if N==0{ao=aM
goto e
}
b1=4
b2=3
b3=l2-b2
aQ=0
p=aM
K:aR= *_i32(a,uint32(Y+aQ<<2))
aS=f+aR
b4=3
dH= *_i32(a,uint32(aS+p-b4))
dI= *_i32(a,uint32(l1+p-b4))
if dH!=dI{an=p
goto f
}
if uint32(b3)<=uint32(l1){goto L
}
b5= *_i32(a,uint32(aS))
b6= *_i32(a,uint32(l1))
if b5==b6{goto M
}
s=int32(uint32(base.I32_ctz(b6^b5))>>3)
g:if uint32(s)<=uint32(p){an=p
goto f
}
*_i32(a,uint32(l3))=c+b2-aR
if l1+s==l2{ao=s
goto e
}
an=s
f:cd=aQ+1
if cd!=N{aQ=cd
p=an
goto K
}
ao=an
e:i=f+ba
P= *_i32(a,uint32(G))
aV= *_i32(a,uint32(G)+4)
ce=P-(ba+aV)
dN= *_i32(a,uint32(G)+92)
cf=dN+base.I32_wrap_i64(int64(uint64(di)>>(uint(base.I64_extend_i32_u(66-do))%64)))<<2<<2
cg= *_i32(a,uint32(cf)+12)
dO= *_i32(a,uint32(G)+100)
ap=al+bW
if ap==0{goto N
}
j=l1+4
aW=3
if uint32(aW)<=uint32(ap){goto O
}
aX=ap
P:aY=cf
ch=aX
Q=ao
Q:aZ= *_i32(a,uint32(aY))
if aZ==0{goto R
}
a0=aZ+aV
dP= *_i32(a,uint32(a0))
dQ= *_i32(a,uint32(l1))
if dP!=dQ{at=Q
goto h
}
R=a0+4
ci=j+(P-R)
if uint32(ci)<uint32(l2){goto S
}
aq=l2
T:cj=aq-3
if uint32(j)<uint32(cj){goto U
}
S=R
u=j
V:if uint32(aq-1)<=uint32(u){a1=S
v=u
goto i
}
dR=int32(*_u16(a,uint32(S)))
dS=int32(*_u16(a,uint32(u)))
if dR!=dS{a1=S
v=u
goto i
}
cr=2
a1=S+cr
v=u+cr
i:if uint32(v)<uint32(aq){goto W
}
cs=v
X:l=cs-j
j:if P==l+R{goto Y
}
cF=l
Z:as=cF+4
if uint32(as)<=uint32(Q){at=Q
goto h
}
*_i32(a,uint32(l3))=c+ce+aW-aZ
if l1+as==l2{X=as
goto a
}
at=as
h:cG=ch-1
if cG!=0{aY=aY+4
ch=cG
Q=at
goto Q
}
a4=at
cH=aX
aa:cI=ap-cH
cJ=cg&255
if uint32(cI)<uint32(cJ){goto ab
}
z=cJ
ac:if z==0{X=a4
goto a
}
cK=z&3
if 4<=uint32(z){goto ad
}
ae:cN=cK
af:cO=cN-1
if cO!=0{cN=cO
goto af
}
ag:k=l1+4
dZ= *_i32(a,uint32(l1))
cP=z
a5=dO+int32(uint32(cg)>>8)<<2
au=a4
ah:cQ= *_i32(a,uint32(a5))
a6=aV+cQ
d0= *_i32(a,uint32(a6))
if d0!=dZ{ay=au
goto k
}
U=a6+4
cR=k+(P-U)
if uint32(cR)<uint32(l2){goto ai
}
av=l2
aj:cS=av-3
if uint32(k)<uint32(cS){goto ak
}
V=U
B=k
al:if uint32(av-1)<=uint32(B){a7=V
C=B
goto l
}
d1=int32(*_u16(a,uint32(V)))
d2=int32(*_u16(a,uint32(B)))
if d1!=d2{a7=V
C=B
goto l
}
c0=2
a7=V+c0
C=B+c0
l:if uint32(C)<uint32(av){goto am
}
c1=C
an:n=c1-k
m:if P==n+U{goto ao
}
de=n
ap:ax=de+4
if uint32(ax)<=uint32(au){ay=au
goto k
}
*_i32(a,uint32(l3))=c+ce+3-cQ
if l1+ax==l2{X=ax
goto a
}
ay=ax
k:df=cP-1
if df!=0{cP=df
a5=a5+4
au=ay
goto ah
}
X=ay
a:m.G0=Y+256
return X
u:bb=aB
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
bl=8
bm=1
bn=l1+bm
bo=o+f
bp=bn-bo+bm
if uint32(bl)<=uint32(bp){goto at
}
bq=bp
au:if uint32(bo)<=uint32(bn){goto av
}
aH=0
aw:if uint32(o+aH)<=uint32(o){af=o
aI=aF
aJ=aG
goto n
}
dt= *_i32(a,uint32(l0)+36)
ed= *_i64(a,uint32(l0)+80)
ae=o
br=aH
ax:ee= *_i64(a,uint32(ae+f))
ef=int64(uint64(ee*-3523014627271114752^ed)>>(uint(base.I64_extend_i32_u(56-dt))%64))
*_u32(a,uint32(ac+ae&7<<2))=uint32(ef)
bs=1
bt=br-bs
if bt!=0{ae=ae+bs
br=bt
goto ax
}
af=o
aI=aF
aJ=aG
n:if uint32(af)<uint32(c){goto ay
}
az: *_i32(a,uint32(l0)+28)=c
bC=ac+c&7<<2
dx= *_i32(a,uint32(bC))
ej= *_i64(a,uint32(c+f)+8)
ek=int64(uint64(ej*-3523014627271114752^dj)>>(uint(base.I64_extend_i32_u(56-aC))%64))
*_u32(a,uint32(bC))=uint32(ek)
J=dx
goto x
aq:af=H
aI=ab
aJ=aa
goto n
ar:ad=0
aA:bc=H+ad
bd=ac+bc&7<<2
be= *_i32(a,uint32(bd))
ea= *_i64(a,uint32(l0)+80)
eb= *_i64(a,uint32(ad+(H+f+8)))
ec=int64(uint64(ea^eb*-3523014627271114752)>>(uint(base.I64_extend_i32_u(56-aC))%64))
*_u32(a,uint32(bd))=uint32(ec)
bf=int32(uint32(be)>>3)&536870880
aD=aa+bf
bg=31
dq=int32(*_u8(a,uint32(aD)))
bh=(dq-1)&bg
if bh!=0{goto aB
}
bi=bg
aC:aE=bi+bh
*_u8(a,uint32(aD))=uint8(aE)
*_u8(a,uint32(aD+aE))=uint8(be)
bj=2
*_i32(a,uint32(ab+bf<<(uint(bj)%32)+aE<<(uint(bj)%32)))=bc
bk=ad+1
if bk!=96{ad=bk
goto aA
}
dr= *_i32(a,uint32(l0)+40)
ds= *_i32(a,uint32(l0)+92)
aF=ds
aG=dr
goto as
aB:bi=0
goto aC
at:bq=bl
goto au
av:aH=bq
goto aw
ay:du= *_i32(a,uint32(l0)+4)
dv= *_i32(a,uint32(l0)+36)
I=af
aD:bu=ac+I&7<<2
bv= *_i32(a,uint32(bu))
eg= *_i64(a,uint32(l0)+80)
eh= *_i64(a,uint32(I+(du+8)))
ei=int64(uint64(eg^eh*-3523014627271114752)>>(uint(base.I64_extend_i32_u(56-dv))%64))
*_u32(a,uint32(bu))=uint32(ei)
bw=int32(uint32(bv)>>3)&536870880
aK=aJ+bw
bx=31
dw=int32(*_u8(a,uint32(aK)))
by=(dw-1)&bx
if by!=0{goto aE
}
bz=bx
aF:aL=bz+by
*_u8(a,uint32(aK))=uint8(aL)
*_u8(a,uint32(aL+aK))=uint8(bv)
bA=2
*_i32(a,uint32(aI+bw<<(uint(bA)%32)+aL<<(uint(bA)%32)))=I
bB=I+1
if uint32(bB)<uint32(c){I=bB
goto aD
}
goto az
aE:bz=0
goto aF
y:N=0
al=bE
goto b
z:bR=c-bQ
goto A
B:bS=aA
goto C
E:bU= *_i32(a,uint32(bG+bT<<2))
if uint32(bU)<uint32(bS){N=K
al=aj
goto b
}
*_i32(a,uint32(Y+K<<2))=bU
bV=1
ak=K+bV
L=aj-bV
goto F
G:bW=bD<<(uint(Z-aB)%32)
goto H
I:bZ=0
goto J
o:if uint32(l2-1)<=uint32(q){r=q
aU=O
goto p
}
dJ=int32(*_u16(a,uint32(O)))
dK=int32(*_u16(a,uint32(q)))
if dJ!=dK{r=q
aU=O
goto p
}
cb=2
r=q+cb
aU=O+cb
p:if uint32(r)<uint32(l2){goto aG
}
cc=r
aH:s=cc-l1
goto g
L:q=l1
O=aS
goto o
M:am=0
aI:b7=am+(aR+(f+b1))
aT=am+(l1+b1)
if uint32(b3)<=uint32(aT){q=aT
O=b7
goto o
}
b8=am+4
b9= *_i32(a,uint32(b7))
ca= *_i32(a,uint32(aT))
if b9==ca{am=b8
goto aI
}
s=int32(uint32(base.I32_ctz(ca^b9))>>3)+b8
goto g
aG:dL=int32(*_u8(a,uint32(aU)))
dM=int32(*_u8(a,uint32(r)))
cc=r+base.B2i32(dL==dM)
goto aH
N:a4=ao
cH=0
goto aa
O:aX=aW
goto P
R:X=Q
goto a
aJ:l=int32(uint32(base.I32_ctz(ck^cl))>>3)
goto j
S:aq=ci
goto T
U:ck= *_i32(a,uint32(R))
cl= *_i32(a,uint32(j))
if ck!=cl{goto aJ
}
dg=8
t=0
aK:cm=t+(l1+dg)
if uint32(cj)<=uint32(cm){goto aL
}
cn=t+4
co= *_i32(a,uint32(t+(a0+dg)))
cp= *_i32(a,uint32(cm))
if co==cp{t=cn
goto aK
}
l=int32(uint32(base.I32_ctz(cp^co))>>3)+cn
goto j
aL:cq=4
S=R+t+cq
u=j+t+cq
goto V
W:dT=int32(*_u8(a,uint32(a1)))
dU=int32(*_u8(a,uint32(v)))
cs=v+base.B2i32(dT==dU)
goto X
Y:ar=j+l
ct=l2-3
if uint32(ct)<=uint32(ar){goto aM
}
cu= *_i32(a,uint32(i))
cv= *_i32(a,uint32(ar))
if cu!=cv{goto aN
}
cw=4
cx=j+l
w=0
aO:cy=cx+cw+w
if uint32(ct)<=uint32(cy){goto aP
}
cz=w+4
cA= *_i32(a,uint32(w+(i+cw)))
cB= *_i32(a,uint32(cy))
if cA==cB{w=cz
goto aO
}
a3=int32(uint32(base.I32_ctz(cA^cB))>>3)+cz
q:cF=a3+l
goto Z
aN:a3=int32(uint32(base.I32_ctz(cu^cv))>>3)
goto q
c:if uint32(y)<uint32(l2){goto aQ
}
cE=y
aR:a3=cE-ar
goto q
r:if uint32(l2-1)<=uint32(x){a2=T
y=x
goto c
}
dV=int32(*_u16(a,uint32(T)))
dW=int32(*_u16(a,uint32(x)))
if dV!=dW{a2=T
y=x
goto c
}
cD=2
a2=T+cD
y=x+cD
goto c
aM:T=i
x=ar
goto r
aP:cC=4
T=i+w+cC
x=cx+w+cC
goto r
aQ:dX=int32(*_u8(a,uint32(a2)))
dY=int32(*_u8(a,uint32(y)))
cE=y+base.B2i32(dX==dY)
goto aR
ab:z=cI
goto ac
ad:cL=0
aS:cM=cL+4
if z&252!=cM{cL=cM
goto aS
}
if cK==0{goto ag
}
goto ae
aT:n=int32(uint32(base.I32_ctz(cT^cU))>>3)
goto m
ai:av=cR
goto aj
ak:cT= *_i32(a,uint32(U))
cU= *_i32(a,uint32(k))
if cT!=cU{goto aT
}
dh=8
A=0
aU:cV=A+(l1+dh)
if uint32(cS)<=uint32(cV){goto aV
}
cW=A+4
cX= *_i32(a,uint32(A+(a6+dh)))
cY= *_i32(a,uint32(cV))
if cX==cY{A=cW
goto aU
}
n=int32(uint32(base.I32_ctz(cY^cX))>>3)+cW
goto m
aV:cZ=4
V=U+A+cZ
B=k+A+cZ
goto al
am:d3=int32(*_u8(a,uint32(a7)))
d4=int32(*_u8(a,uint32(C)))
c1=C+base.B2i32(d3==d4)
goto an
ao:aw=k+n
c2=l2-3
if uint32(c2)<=uint32(aw){goto aW
}
c3= *_i32(a,uint32(i))
c4= *_i32(a,uint32(aw))
if c3!=c4{goto aX
}
c5=4
c6=k+n
D=0
aY:c7=c6+c5+D
if uint32(c2)<=uint32(c7){goto aZ
}
c8=D+4
c9= *_i32(a,uint32(D+(i+c5)))
da= *_i32(a,uint32(c7))
if c9==da{D=c8
goto aY
}
a9=int32(uint32(base.I32_ctz(c9^da))>>3)+c8
s:de=a9+n
goto ap
aX:a9=int32(uint32(base.I32_ctz(c3^c4))>>3)
goto s
d:if uint32(F)<uint32(l2){goto a0
}
dd=F
a1:a9=dd-aw
goto s
t:if uint32(l2-1)<=uint32(E){a8=W
F=E
goto d
}
d5=int32(*_u16(a,uint32(W)))
d6=int32(*_u16(a,uint32(E)))
if d5!=d6{a8=W
F=E
goto d
}
dc=2
a8=W+dc
F=E+dc
goto d
aW:W=i
E=aw
goto t
aZ:db=4
W=i+D+db
E=c6+D+db
goto t
a0:d7=int32(*_u8(a,uint32(a8)))
d8=int32(*_u8(a,uint32(F)))
dd=F+base.B2i32(d7==d8)
goto a1
}
func Fn14891(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var dl,Y,f,c,dm,aA,dn,Z,aB,G,do,ba,bb,aC,aa,ab int32
var dp,ac,H,ad,bc,bd,be,bf,aD,bg,dq,bh,bi,aE,bj,bk int32
var dr,ds,aF,aG,o,bl,bm,bn,bo,bp,bq,aH,dt,ae,br,bs int32
var bt,af,aI,aJ,du,dv,I,bu,bv,bw,aK,bx,dw,by,bz,aL int32
var bA,bB,bC,dx,J,bD,bE,dy,aM,bF,d,aN,bG,e,g,dz int32
var bH,b,h,ag,ah,dA,bI,ai,aO,dB,bJ,dC,bK,dD,bL,dE int32
var bM,dF,bN,dG,bO,bP,bQ,bR,bS,K,aj,bT,bU,bV,ak,L int32
var N,al,bW,bX,bY,bZ,aP,b0,b1,b2,b3,aQ,p,aR,aS,b4 int32
var dH,dI,b5,b6,am,b7,aT,b8,b9,ca,q,O,dJ,dK,cb,r int32
var aU,dL,dM,cc,s,an,cd,ao,i,P,aV,ce,dN,cf,cg,dO int32
var ap,j,aW,aX,aY,ch,Q,aZ,a0,dP,dQ,R,ci,aq,cj,ck int32
var cl,t,cm,cn,co,cp,cq,S,u,dR,dS,cr,a1,v,dT,dU int32
var cs,l,ar,ct,cu,cv,cw,cx,w,cy,cz,cA,cB,cC,T,x int32
var dV,dW,cD,a2,y,dX,dY,cE,a3,cF,as,at,cG,a4,cH,cI int32
var cJ,z,cK,cL,cM,cN,cO,k,dZ,cP,a5,au,cQ,a6,d0,U int32
var cR,av,cS,cT,cU,A,cV,cW,cX,cY,cZ,V,B,d1,d2,c0 int32
var a7,C,d3,d4,c1,n,aw,c2,c3,c4,c5,c6,D,c7,c8,c9 int32
var da,db,W,E,d5,d6,dc,a8,F,d7,d8,dd,a9,de,ax,ay int32
var df,X,dg,dh int32
var d9,di,dj,ea,eb,ec,ed,ee,ef,eg,eh,ei,ej,ek,az,dk int64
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
d9= *_i64(a,uint32(l1))
di=d9* -3523014627193847808
G= *_i32(a,uint32(l0)+180)
do= *_i32(a,uint32(G)+192)
ba= *_i32(a,uint32(l0)+12)
if uint32(aB)<=uint32(Z){goto u
}
bb=Z
v:dj= *_i64(a,uint32(l0)+80)
aC= *_i32(a,uint32(l0)+36)
aa= *_i32(a,uint32(l0)+40)
ab= *_i32(a,uint32(l0)+92)
dp= *_i32(a,uint32(l0)+220)
if dp==0{goto w
}
*_i32(a,uint32(l0)+28)=c
J=base.I32_wrap_i64(int64(uint64(di^dj)>>(uint(base.I64_extend_i32_u(56-aC))%64)))
x:bD=1
bE=bD<<(uint(bb)%32)
dy= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(l0)+88)=dy+J
aM=3
bF=int32(uint32(J)>>(uint(aM)%32))&536870880
d=aa+bF
aN=int32(*_u8(a,uint32(d)))
bG=ab+bF<<2
e=16843009
g=J&255*e
dz= *_i32(a,uint32(d)+28)
bH=g^dz
b= -2139062144
h=2113665
ag=24
ah=240
dA= *_i32(a,uint32(d)+24)
bI=dA^g
ai=28
aO=8
dB= *_i32(a,uint32(d)+20)
bJ=dB^g
dC= *_i32(a,uint32(d)+16)
bK=dC^g
dD= *_i32(a,uint32(d)+12)
bL=dD^g
dE= *_i32(a,uint32(d)+8)
bM=dE^g
dF= *_i32(a,uint32(d)+4)
bN=dF^g
dG= *_i32(a,uint32(d))
bO=dG^g
bP=(((int32(uint32((bH|b-e|bH)&b*h)>>(uint(ag)%32))&ah|int32(uint32((bI|b-e|bI)&b*h)>>(uint(ai)%32)))<<(uint(aO)%32)|int32(uint32((bJ|b-e|bJ)&b*h)>>(uint(ag)%32))&ah|int32(uint32((bK|b-e|bK)&b*h)>>(uint(ai)%32)))<<(uint(aO)%32)|int32(uint32((bL|b-e|bL)&b*h)>>(uint(ag)%32))&ah|int32(uint32((bM|b-e|bM)&b*h)>>(uint(ai)%32)))<<(uint(aO)%32)|int32(uint32((bN|b-e|bN)&b*h)>>(uint(ag)%32))&ah|int32(uint32((bO|b-e|bO)&b*h)>>(uint(ai)%32))
if bP== -1{goto y
}
bQ=int32(1)<<(uint(dm)%32)
if uint32(bQ)<uint32(c-aA){goto z
}
bR=aA
A:if dn!=0{goto B
}
bS=bR
C:K=0
aj=bE
az=base.I64_extend_i32_u(base.I32_rotr(bP^-1,aN))
D:bT=(base.I32_wrap_i64(base.I64_ctz(az))+aN)&31
if bT!=0{goto E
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
bW=0
H:bX=31
bY=(aN-1)&bX
if bY!=0{goto I
}
bZ=bX
J:aP=bZ+bY
*_u8(a,uint32(d))=uint8(aP)
*_u8(a,uint32(aP+d))=uint8(J)
b0= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=b0+1
*_i32(a,uint32(bG+aP<<2))=b0
if N==0{ao=aM
goto e
}
b1=4
b2=3
b3=l2-b2
aQ=0
p=aM
K:aR= *_i32(a,uint32(Y+aQ<<2))
aS=f+aR
b4=3
dH= *_i32(a,uint32(aS+p-b4))
dI= *_i32(a,uint32(l1+p-b4))
if dH!=dI{an=p
goto f
}
if uint32(b3)<=uint32(l1){goto L
}
b5= *_i32(a,uint32(aS))
b6= *_i32(a,uint32(l1))
if b5==b6{goto M
}
s=int32(uint32(base.I32_ctz(b6^b5))>>3)
g:if uint32(s)<=uint32(p){an=p
goto f
}
*_i32(a,uint32(l3))=c+b2-aR
if l1+s==l2{ao=s
goto e
}
an=s
f:cd=aQ+1
if cd!=N{aQ=cd
p=an
goto K
}
ao=an
e:i=f+ba
P= *_i32(a,uint32(G))
aV= *_i32(a,uint32(G)+4)
ce=P-(ba+aV)
dN= *_i32(a,uint32(G)+92)
cf=dN+base.I32_wrap_i64(int64(uint64(di)>>(uint(base.I64_extend_i32_u(66-do))%64)))<<2<<2
cg= *_i32(a,uint32(cf)+12)
dO= *_i32(a,uint32(G)+100)
ap=al+bW
if ap==0{goto N
}
j=l1+4
aW=3
if uint32(aW)<=uint32(ap){goto O
}
aX=ap
P:aY=cf
ch=aX
Q=ao
Q:aZ= *_i32(a,uint32(aY))
if aZ==0{goto R
}
a0=aZ+aV
dP= *_i32(a,uint32(a0))
dQ= *_i32(a,uint32(l1))
if dP!=dQ{at=Q
goto h
}
R=a0+4
ci=j+(P-R)
if uint32(ci)<uint32(l2){goto S
}
aq=l2
T:cj=aq-3
if uint32(j)<uint32(cj){goto U
}
S=R
u=j
V:if uint32(aq-1)<=uint32(u){a1=S
v=u
goto i
}
dR=int32(*_u16(a,uint32(S)))
dS=int32(*_u16(a,uint32(u)))
if dR!=dS{a1=S
v=u
goto i
}
cr=2
a1=S+cr
v=u+cr
i:if uint32(v)<uint32(aq){goto W
}
cs=v
X:l=cs-j
j:if P==l+R{goto Y
}
cF=l
Z:as=cF+4
if uint32(as)<=uint32(Q){at=Q
goto h
}
*_i32(a,uint32(l3))=c+ce+aW-aZ
if l1+as==l2{X=as
goto a
}
at=as
h:cG=ch-1
if cG!=0{aY=aY+4
ch=cG
Q=at
goto Q
}
a4=at
cH=aX
aa:cI=ap-cH
cJ=cg&255
if uint32(cI)<uint32(cJ){goto ab
}
z=cJ
ac:if z==0{X=a4
goto a
}
cK=z&3
if 4<=uint32(z){goto ad
}
ae:cN=cK
af:cO=cN-1
if cO!=0{cN=cO
goto af
}
ag:k=l1+4
dZ= *_i32(a,uint32(l1))
cP=z
a5=dO+int32(uint32(cg)>>8)<<2
au=a4
ah:cQ= *_i32(a,uint32(a5))
a6=aV+cQ
d0= *_i32(a,uint32(a6))
if d0!=dZ{ay=au
goto k
}
U=a6+4
cR=k+(P-U)
if uint32(cR)<uint32(l2){goto ai
}
av=l2
aj:cS=av-3
if uint32(k)<uint32(cS){goto ak
}
V=U
B=k
al:if uint32(av-1)<=uint32(B){a7=V
C=B
goto l
}
d1=int32(*_u16(a,uint32(V)))
d2=int32(*_u16(a,uint32(B)))
if d1!=d2{a7=V
C=B
goto l
}
c0=2
a7=V+c0
C=B+c0
l:if uint32(C)<uint32(av){goto am
}
c1=C
an:n=c1-k
m:if P==n+U{goto ao
}
de=n
ap:ax=de+4
if uint32(ax)<=uint32(au){ay=au
goto k
}
*_i32(a,uint32(l3))=c+ce+3-cQ
if l1+ax==l2{X=ax
goto a
}
ay=ax
k:df=cP-1
if df!=0{cP=df
a5=a5+4
au=ay
goto ah
}
X=ay
a:m.G0=Y+256
return X
u:bb=aB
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
bl=8
bm=1
bn=l1+bm
bo=o+f
bp=bn-bo+bm
if uint32(bl)<=uint32(bp){goto at
}
bq=bp
au:if uint32(bo)<=uint32(bn){goto av
}
aH=0
aw:if uint32(o+aH)<=uint32(o){af=o
aI=aF
aJ=aG
goto n
}
dt= *_i32(a,uint32(l0)+36)
ed= *_i64(a,uint32(l0)+80)
ae=o
br=aH
ax:ee= *_i64(a,uint32(ae+f))
ef=int64(uint64(ee*-3523014627193847808^ed)>>(uint(base.I64_extend_i32_u(56-dt))%64))
*_u32(a,uint32(ac+ae&7<<2))=uint32(ef)
bs=1
bt=br-bs
if bt!=0{ae=ae+bs
br=bt
goto ax
}
af=o
aI=aF
aJ=aG
n:if uint32(af)<uint32(c){goto ay
}
az: *_i32(a,uint32(l0)+28)=c
bC=ac+c&7<<2
dx= *_i32(a,uint32(bC))
ej= *_i64(a,uint32(c+f)+8)
ek=int64(uint64(ej*-3523014627193847808^dj)>>(uint(base.I64_extend_i32_u(56-aC))%64))
*_u32(a,uint32(bC))=uint32(ek)
J=dx
goto x
aq:af=H
aI=ab
aJ=aa
goto n
ar:ad=0
aA:bc=H+ad
bd=ac+bc&7<<2
be= *_i32(a,uint32(bd))
ea= *_i64(a,uint32(l0)+80)
eb= *_i64(a,uint32(ad+(H+f+8)))
ec=int64(uint64(ea^eb*-3523014627193847808)>>(uint(base.I64_extend_i32_u(56-aC))%64))
*_u32(a,uint32(bd))=uint32(ec)
bf=int32(uint32(be)>>3)&536870880
aD=aa+bf
bg=31
dq=int32(*_u8(a,uint32(aD)))
bh=(dq-1)&bg
if bh!=0{goto aB
}
bi=bg
aC:aE=bi+bh
*_u8(a,uint32(aD))=uint8(aE)
*_u8(a,uint32(aD+aE))=uint8(be)
bj=2
*_i32(a,uint32(ab+bf<<(uint(bj)%32)+aE<<(uint(bj)%32)))=bc
bk=ad+1
if bk!=96{ad=bk
goto aA
}
dr= *_i32(a,uint32(l0)+40)
ds= *_i32(a,uint32(l0)+92)
aF=ds
aG=dr
goto as
aB:bi=0
goto aC
at:bq=bl
goto au
av:aH=bq
goto aw
ay:du= *_i32(a,uint32(l0)+4)
dv= *_i32(a,uint32(l0)+36)
I=af
aD:bu=ac+I&7<<2
bv= *_i32(a,uint32(bu))
eg= *_i64(a,uint32(l0)+80)
eh= *_i64(a,uint32(I+(du+8)))
ei=int64(uint64(eg^eh*-3523014627193847808)>>(uint(base.I64_extend_i32_u(56-dv))%64))
*_u32(a,uint32(bu))=uint32(ei)
bw=int32(uint32(bv)>>3)&536870880
aK=aJ+bw
bx=31
dw=int32(*_u8(a,uint32(aK)))
by=(dw-1)&bx
if by!=0{goto aE
}
bz=bx
aF:aL=bz+by
*_u8(a,uint32(aK))=uint8(aL)
*_u8(a,uint32(aL+aK))=uint8(bv)
bA=2
*_i32(a,uint32(aI+bw<<(uint(bA)%32)+aL<<(uint(bA)%32)))=I
bB=I+1
if uint32(bB)<uint32(c){I=bB
goto aD
}
goto az
aE:bz=0
goto aF
y:N=0
al=bE
goto b
z:bR=c-bQ
goto A
B:bS=aA
goto C
E:bU= *_i32(a,uint32(bG+bT<<2))
if uint32(bU)<uint32(bS){N=K
al=aj
goto b
}
*_i32(a,uint32(Y+K<<2))=bU
bV=1
ak=K+bV
L=aj-bV
goto F
G:bW=bD<<(uint(Z-aB)%32)
goto H
I:bZ=0
goto J
o:if uint32(l2-1)<=uint32(q){r=q
aU=O
goto p
}
dJ=int32(*_u16(a,uint32(O)))
dK=int32(*_u16(a,uint32(q)))
if dJ!=dK{r=q
aU=O
goto p
}
cb=2
r=q+cb
aU=O+cb
p:if uint32(r)<uint32(l2){goto aG
}
cc=r
aH:s=cc-l1
goto g
L:q=l1
O=aS
goto o
M:am=0
aI:b7=am+(aR+(f+b1))
aT=am+(l1+b1)
if uint32(b3)<=uint32(aT){q=aT
O=b7
goto o
}
b8=am+4
b9= *_i32(a,uint32(b7))
ca= *_i32(a,uint32(aT))
if b9==ca{am=b8
goto aI
}
s=int32(uint32(base.I32_ctz(ca^b9))>>3)+b8
goto g
aG:dL=int32(*_u8(a,uint32(aU)))
dM=int32(*_u8(a,uint32(r)))
cc=r+base.B2i32(dL==dM)
goto aH
N:a4=ao
cH=0
goto aa
O:aX=aW
goto P
R:X=Q
goto a
aJ:l=int32(uint32(base.I32_ctz(ck^cl))>>3)
goto j
S:aq=ci
goto T
U:ck= *_i32(a,uint32(R))
cl= *_i32(a,uint32(j))
if ck!=cl{goto aJ
}
dg=8
t=0
aK:cm=t+(l1+dg)
if uint32(cj)<=uint32(cm){goto aL
}
cn=t+4
co= *_i32(a,uint32(t+(a0+dg)))
cp= *_i32(a,uint32(cm))
if co==cp{t=cn
goto aK
}
l=int32(uint32(base.I32_ctz(cp^co))>>3)+cn
goto j
aL:cq=4
S=R+t+cq
u=j+t+cq
goto V
W:dT=int32(*_u8(a,uint32(a1)))
dU=int32(*_u8(a,uint32(v)))
cs=v+base.B2i32(dT==dU)
goto X
Y:ar=j+l
ct=l2-3
if uint32(ct)<=uint32(ar){goto aM
}
cu= *_i32(a,uint32(i))
cv= *_i32(a,uint32(ar))
if cu!=cv{goto aN
}
cw=4
cx=j+l
w=0
aO:cy=cx+cw+w
if uint32(ct)<=uint32(cy){goto aP
}
cz=w+4
cA= *_i32(a,uint32(w+(i+cw)))
cB= *_i32(a,uint32(cy))
if cA==cB{w=cz
goto aO
}
a3=int32(uint32(base.I32_ctz(cA^cB))>>3)+cz
q:cF=a3+l
goto Z
aN:a3=int32(uint32(base.I32_ctz(cu^cv))>>3)
goto q
c:if uint32(y)<uint32(l2){goto aQ
}
cE=y
aR:a3=cE-ar
goto q
r:if uint32(l2-1)<=uint32(x){a2=T
y=x
goto c
}
dV=int32(*_u16(a,uint32(T)))
dW=int32(*_u16(a,uint32(x)))
if dV!=dW{a2=T
y=x
goto c
}
cD=2
a2=T+cD
y=x+cD
goto c
aM:T=i
x=ar
goto r
aP:cC=4
T=i+w+cC
x=cx+w+cC
goto r
aQ:dX=int32(*_u8(a,uint32(a2)))
dY=int32(*_u8(a,uint32(y)))
cE=y+base.B2i32(dX==dY)
goto aR
ab:z=cI
goto ac
ad:cL=0
aS:cM=cL+4
if z&252!=cM{cL=cM
goto aS
}
if cK==0{goto ag
}
goto ae
aT:n=int32(uint32(base.I32_ctz(cT^cU))>>3)
goto m
ai:av=cR
goto aj
ak:cT= *_i32(a,uint32(U))
cU= *_i32(a,uint32(k))
if cT!=cU{goto aT
}
dh=8
A=0
aU:cV=A+(l1+dh)
if uint32(cS)<=uint32(cV){goto aV
}
cW=A+4
cX= *_i32(a,uint32(A+(a6+dh)))
cY= *_i32(a,uint32(cV))
if cX==cY{A=cW
goto aU
}
n=int32(uint32(base.I32_ctz(cY^cX))>>3)+cW
goto m
aV:cZ=4
V=U+A+cZ
B=k+A+cZ
goto al
am:d3=int32(*_u8(a,uint32(a7)))
d4=int32(*_u8(a,uint32(C)))
c1=C+base.B2i32(d3==d4)
goto an
ao:aw=k+n
c2=l2-3
if uint32(c2)<=uint32(aw){goto aW
}
c3= *_i32(a,uint32(i))
c4= *_i32(a,uint32(aw))
if c3!=c4{goto aX
}
c5=4
c6=k+n
D=0
aY:c7=c6+c5+D
if uint32(c2)<=uint32(c7){goto aZ
}
c8=D+4
c9= *_i32(a,uint32(D+(i+c5)))
da= *_i32(a,uint32(c7))
if c9==da{D=c8
goto aY
}
a9=int32(uint32(base.I32_ctz(c9^da))>>3)+c8
s:de=a9+n
goto ap
aX:a9=int32(uint32(base.I32_ctz(c3^c4))>>3)
goto s
d:if uint32(F)<uint32(l2){goto a0
}
dd=F
a1:a9=dd-aw
goto s
t:if uint32(l2-1)<=uint32(E){a8=W
F=E
goto d
}
d5=int32(*_u16(a,uint32(W)))
d6=int32(*_u16(a,uint32(E)))
if d5!=d6{a8=W
F=E
goto d
}
dc=2
a8=W+dc
F=E+dc
goto d
aW:W=i
E=aw
goto t
aZ:db=4
W=i+D+db
E=c6+D+db
goto t
a0:d7=int32(*_u8(a,uint32(a8)))
d8=int32(*_u8(a,uint32(F)))
dd=F+base.B2i32(d7==d8)
goto a1
}
func Fn15330(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var bQ,bR,bS,b,A,bT,bU,bV,v,bW,bX,bY,bZ,B,b0,w int32
var b1,b2,b3,aD,d,b4,b5,b6,b7,b8,C,b9,X,ca,cb,cc int32
var cd,ce,cf,r,Y,cg,aE,aF,aG,aH,ch,ci,cj,ck,aI,cl int32
var cm,aJ,Z,cn,D,aa,aK,co,x,cp,aL,ab,aM,cq,E,aN int32
var aO,ac,aP,ad,aQ,cr,cs,ct,f,cu,cv,aR,cw,cx,cy,ae int32
var aS,cz,af,cA,aT,cB,cC,cD,ag,aU,cE,ah,aV,aW,cF,aX int32
var cG,cH,cI,cJ,cK,cL,cM,l,aY,F,ai,aj,ak,aZ,cN,a0 int32
var y,a1,cO,a2,a3,cP,cQ,cR,a4,cS,al,g,cT,G,a5,am int32
var an,a6,cU,a7,H,cV,ao,a8,ap,aq,a9,cW,ba,I,cX,cY int32
var bb,cZ,c0,c1,ar,bc,c2,J,bd,c3,c4,n,c5,be,K,as int32
var at,au,bf,c6,bg,z,bh,c7,c8,c9,da,db,dc,bi,L,dd int32
var bj,bk,de,N,c,bl,bm,O,s,bn,df,dg,dh,di,dj,dk int32
var dl,bo,bp,dm,dn,do,dp,dq,dr,ds,dt,du,av,aw,P,dv int32
var dw,ax,dx,dy,dz,Q,R,bq,dA,dB,dC,br,bs,bt,S,t int32
var bu,dD,dE,dF,dG,dH,dI,bv,bw,dJ,dK,bx,dL,by,dM,bz int32
var dN,dO,dP,dQ,dR,bA,dS,dT,bB,i,dU,dV,dW,dX,dY,dZ int32
var d0,bC,d1,u,ay,d2,bD,bE,bF,bG,d3,d4,d5,d6,bH,e int32
var T,bI,d7,bJ,o,d8,d9,bK,p,ea,bL,eb,ec,bM,ed,ee int32
var U,ef,az,j,k,eg,q,aA,eh,ei,aB,bN,ej,V,ek,el int32
var W,em,aC,en,eo,ep,eq,bO,er,es,et,eu,ev,ew,ex,ey int32
var ez,bP,h int32
_=ew
bQ=m.G0
bR=m.G4
if bQ-bR<65536{goto Q
}
bS=m.G0
b=bS-112
m.G0=b
if l0==0{h=b
goto b
}
if l1==0{h=b
goto b
}
A= *_i32(a,uint32(l0)+8)
if A==0{h=b
goto b
}
bT= *_i32(a,uint32(l0)+32)
if bT==0{goto R
}
bB=0
i=Fn15378(m,A,bB,l1,bB)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
if i==0{goto S
}
*_i32(a,uint32(l0)+264)= -1
dW= *_i32(a,uint32(l0)+216)
switch dW-1{case 0:goto T
case 1:goto U
default:}
bC= *_i32(a,uint32(l0)+52)
if bC!=0{u=bC
goto q
}
d1= *_i32(a,uint32(l0)+8)
u=d1
q:ay= *_i32(a,uint32(u)+16)
if ay==0{goto V
}
*_i32(a,uint32(i)+28)=ay
*_i32(a,uint32(ay)+24)=i
W: *_i32(a,uint32(i)+20)=u
*_i32(a,uint32(u)+16)=i
d2= *_i32(a,uint32(i)+4)
if d2==3{goto B
}
bD= *_i32(a,uint32(l0)+36)
if bD==0{goto B
}
bE=65535
bF= *_i32(a,uint32(bD)+28)
if uint32(bE)<=uint32(bF){goto X
}
bG=bF
Y: *_u16(a,uint32(i)+56)=uint16(bG)
B:d3=Fn15194(m,l0,i)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
if d3<0{goto Z
}
if l2==0{h=b
goto b
}
bH= *_i32(a,uint32(l2))
if bH==0{h=b
goto b
}
e=bH
T=l2+4
aa:bI= *_i32(a,uint32(T))
d7= *_i32(a,uint32(l0)+52)
bJ=0
o=Fn15374(m,d7,bJ,e,bJ)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
if o==0{goto ab
}
bK=0
if bI!=0{aB=bK
bN=bI
goto C
}
p=0
if e==p{q=p
goto d
}
ea=int32(*_u8(a,uint32(e)))
switch ea|32-99{case 0:goto ac
case 1:goto ad
default:q=p
case 6:j=8694900
k=e
goto c
case 10:goto ae
case 11:goto af
case 15:goto ag
case 16:goto ah
}
d:if q==0{goto ai
}
aA=Fn15578(m,e)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
if aA!=0{aB=aA
bN=aA
goto C
}
Fn15273(m,l0)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
r:bP= *_i32(a,uint32(T+4))
if bP!=0{e=bP
T=T+8
goto aa
}
h=b
b:m.G0=h+112
return
Q:base.Wasm_trap_unreachable()
for{}
R:bU= *_i32(a,uint32(l0)+104)
if bU==0{goto f
}
bV= *_i32(a,uint32(A)+48)
if bV!=0{goto f
}
v= *_i32(a,uint32(A)+44)
if v!=0{goto aj
}
ak: *_i64(a,uint32(b)+32)=0
B=0
Fn15275(m,l0,4,94,2,B,B,B,B,9603416,b+32)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
*_i64(a,uint32(l0)+100)=0
f:w=Fn15349(m,l1,b+44)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
if w==0{goto al
}
b3= *_i32(a,uint32(l0)+8)
aD=0
d=Fn15378(m,b3,aD,w,aD)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
if d==0{goto am
}
*_i32(a,uint32(l0)+264)= -1
C= *_i32(a,uint32(l0)+52)
if C==0{goto an
}
X=C
ao:ca= *_i32(a,uint32(l0)+216)
switch ca-1{case 0:goto ap
case 1:goto aq
default:}
if C!=0{r=C
goto s
}
cf= *_i32(a,uint32(l0)+8)
r=cf
s:Y= *_i32(a,uint32(r)+16)
if Y==0{goto ar
}
*_i32(a,uint32(d)+28)=Y
*_i32(a,uint32(Y)+24)=d
as: *_i32(a,uint32(d)+20)=r
*_i32(a,uint32(r)+16)=d
cg= *_i32(a,uint32(d)+4)
if cg==3{goto D
}
aE= *_i32(a,uint32(l0)+36)
if aE==0{goto D
}
aF=65535
aG= *_i32(a,uint32(aE)+28)
if uint32(aF)<=uint32(aG){goto at
}
aH=aG
au: *_u16(a,uint32(d)+56)=uint16(aH)
D:ch=Fn15194(m,l0,d)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
if ch<0{goto av
}
aJ= *_i32(a,uint32(l0)+8)
Z= *_i32(a,uint32(aJ)+44)
if Z==0{goto aw
}
ax:D= *_i32(a,uint32(b)+44)
aa=0
if Z==aa{x=aa
goto E
}
aK= *_i32(a,uint32(Z)+40)
if aK==0{x=aa
goto E
}
co=Fn15179(m,aK,w,D)
a=m.M
x=co
E:if x==0{goto ay
}
aN=x
az:aO=l2+8
ac=aN
aP=base.B2i32(x!=0)
aA:ad= *_i32(a,uint32(ac)+44)
aQ= *_i32(a,uint32(l0)+8)
cr= *_i32(a,uint32(aQ)+40)
if cr==1{goto aB
}
al=ad
aC:if al!=0{goto aD
}
aE:if aP==0{c=b
goto j
}
L=0
dd= *_i32(a,uint32(l0)+8)
bj= *_i32(a,uint32(dd)+48)
if bj==L{N=L
goto F
}
bk= *_i32(a,uint32(bj)+40)
if bk==0{N=L
goto F
}
de=Fn15179(m,bk,w,D)
a=m.M
N=de
F:if N!=0{ac=N
aP=L
goto aA
}
c=b
j:if l2==0{goto k
}
bl= *_i32(a,uint32(l2))
if bl==0{goto k
}
bm= *_i32(a,uint32(l2)+4)
if bm==0{goto k
}
O=l2+8
s=bl
bn=bm
aF:df=int32(*_u8(a,uint32(s)))
if df!=120{goto h
}
dg=int32(*_u8(a,uint32(s)+1))
if dg!=109{goto h
}
dh=int32(*_u8(a,uint32(s)+2))
if dh!=108{goto h
}
di=int32(*_u8(a,uint32(s)+3))
if di!=110{goto h
}
dj=int32(*_u8(a,uint32(s)+4))
if dj!=115{goto h
}
dk= *_i32(a,uint32(c)+44)
Fn15331(m,l0,s,bn,dk)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
h:bo= *_i32(a,uint32(O))
if bo==0{goto k
}
bp= *_i32(a,uint32(O+4))
if bp!=0{O=O+8
s=bo
bn=bp
goto aF
}
k:dm= *_i32(a,uint32(c)+44)
dn=Fn15405(m,d,dm,c+48)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
if dn<0{goto aG
}
aH:dq= *_i32(a,uint32(c)+48)
if dq!=0{goto t
}
if X==0{goto t
}
dr= *_i32(a,uint32(c)+44)
ds=Fn15405(m,X,dr,c+48)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
if 0<=ds{goto t
}
Fn15273(m,l0)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
t:av= *_i32(a,uint32(c)+48)
aw= *_i32(a,uint32(c)+44)
if aw==0{Q=av
goto G
}
if av!=0{Q=av
goto G
}
P=0
*_i32(a,uint32(c)+4)=P
*_i32(a,uint32(c))=aw
Fn15275(m,l0,3,201,1,aw,P,P,P,9766749,c)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
dw= *_i32(a,uint32(c)+44)
ax=Fn15353(m,d,0,dw)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
*_i32(a,uint32(c)+48)=ax
if ax!=0{R=ax
goto aI
}
Fn15273(m,l0)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
dz= *_i32(a,uint32(c)+48)
Q=dz
G:if Q==0{goto i
}
R=Q
aI:bq= *_i32(a,uint32(R)+8)
if bq==0{goto i
}
dA=int32(*_u8(a,uint32(bq)))
if dA==0{goto aJ
}
aK:if d==0{goto i
}
dC= *_i32(a,uint32(d)+4)
br=1
if uint32(br)<uint32(dC-br){goto i
}
*_i32(a,uint32(d)+36)=R
i:if l2==0{goto l
}
bs= *_i32(a,uint32(l2))
if bs==0{goto l
}
bt= *_i32(a,uint32(l2)+4)
if bt==0{goto l
}
S=l2+8
t=bs
bu=bt
aL:dD=int32(*_u8(a,uint32(t)))
if dD!=120{goto m
}
dE=int32(*_u8(a,uint32(t)+1))
if dE!=109{goto m
}
dF=int32(*_u8(a,uint32(t)+2))
if dF!=108{goto m
}
dG=int32(*_u8(a,uint32(t)+3))
if dG!=110{goto m
}
dH=int32(*_u8(a,uint32(t)+4))
if dH==115{goto aM
}
m:Fn15331(m,l0,t,bu,0)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
aM:bv= *_i32(a,uint32(S))
if bv==0{goto l
}
bw= *_i32(a,uint32(S+4))
if bw!=0{S=S+8
t=bv
bu=bw
goto aL
}
l:dJ= *_i32(a,uint32(l0)+104)
if dJ==0{goto H
}
dK=int32(*_u8(a,uint32(l0)+136))
if dK&1!=0{goto H
}
bx=l0+108
dL= *_i32(a,uint32(l0)+8)
by=Fn15534(m,bx,dL)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
if 0<by{goto I
}
bz=0
*_i32(a,uint32(l0)+100)=bz
if bz<=by{goto I
}
*_i32(a,uint32(l0)+12)=0
I:dN= *_i32(a,uint32(l0)+8)
dO=Fn15530(m,bx,dN)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
dQ= *_i32(a,uint32(l0)+100)
*_i32(a,uint32(l0)+100)=dO&dQ
dR= *_i32(a,uint32(l0)+136)
*_i32(a,uint32(l0)+136)=dR|1
H:bA= *_i32(a,uint32(c)+44)
if bA==0{h=c
goto b
}
dS= *(*int32)(unsafe.Add(a,_consts[86]))
m.T0[dS].(func(*base.Module,int32))(m,bA)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
h=c
goto b
aj:bW= *_i32(a,uint32(v)+36)
if bW!=0{goto f
}
bX= *_i32(a,uint32(v)+40)
if bX!=0{goto f
}
bY= *_i32(a,uint32(v)+44)
if bY!=0{goto f
}
bZ= *_i32(a,uint32(v)+48)
if bZ!=0{goto f
}
goto ak
a:return
al:Fn15273(m,l0)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
h=b
goto b
am:b5= *_i32(a,uint32(b)+44)
b6= *(*int32)(unsafe.Add(a,_consts[86]))
m.T0[b6].(func(*base.Module,int32))(m,b5)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
Fn15273(m,l0)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
h=b
goto b
an:b9= *_i32(a,uint32(l0)+8)
X=b9
goto ao
aq:cd= *_i32(a,uint32(l0)+8)
ce= *_i32(a,uint32(cd)+48)
r=ce
goto s
ap:cb= *_i32(a,uint32(l0)+8)
cc= *_i32(a,uint32(cb)+44)
r=cc
goto s
ar: *_i32(a,uint32(r)+12)=d
goto as
at:aH=aF
goto au
av:Fn15401(m,d)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
Fn15359(m,d)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
aI= *_i32(a,uint32(b)+44)
if aI==0{h=b
goto b
}
cl= *(*int32)(unsafe.Add(a,_consts[86]))
m.T0[cl].(func(*base.Module,int32))(m,aI)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
h=b
goto b
aw:cn= *_i32(a,uint32(aJ)+48)
if cn==0{c=b
goto j
}
goto ax
ay:cp= *_i32(a,uint32(l0)+8)
aL= *_i32(a,uint32(cp)+48)
ab=0
if aL==ab{E=ab
goto J
}
aM= *_i32(a,uint32(aL)+40)
if aM==0{E=ab
goto J
}
cq=Fn15179(m,aM,w,D)
a=m.M
E=cq
J:if E==0{c=b
goto j
}
aN=E
goto az
aB:cs= *_i32(a,uint32(aQ)+48)
if cs==0{goto n
}
ct= *_i32(a,uint32(l0)+104)
if ct==0{goto n
}
if ad==0{goto n
}
f=ad
aN:cu= *_i32(a,uint32(f)+48)
if cu==0{goto u
}
cv= *_i32(a,uint32(l0)+8)
aR= *_i32(a,uint32(cv)+48)
cw= *_i32(a,uint32(f)+60)
cx= *_i32(a,uint32(f)+8)
cy= *_i32(a,uint32(f)+56)
ae=0
if aR==ae{af=ae
goto K
}
aS= *_i32(a,uint32(aR)+44)
if aS==0{af=ae
goto K
}
cz=Fn15178(m,aS,cx,cy,cw)
a=m.M
af=cz
K:if af!=f{goto u
}
cA= *_i32(a,uint32(l0)+8)
aT= *_i32(a,uint32(cA)+44)
cB= *_i32(a,uint32(f)+60)
cC= *_i32(a,uint32(f)+8)
cD= *_i32(a,uint32(f)+56)
ag=0
if aT==ag{ah=ag
goto L
}
aU= *_i32(a,uint32(aT)+44)
if aU==0{ah=ag
goto L
}
cE=Fn15178(m,aU,cC,cD,cB)
a=m.M
ah=cE
L:if ah!=0{goto u
}
aV= *_i32(a,uint32(f)+56)
if aV!=0{goto aO
}
cK= *_i32(a,uint32(f)+8)
cL=Fn15578(m,cK)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
l=cL
aP:if l==0{goto v
}
if l2==0{goto M
}
aY= *_i32(a,uint32(l2))
if aY==0{goto M
}
F=aY
ai=aO
aQ:if F==l{goto aR
}
if F==0{goto aS
}
if l==0{goto aT
}
aj=F
ak=l
aU:aZ=int32(*_u8(a,uint32(aj)))
cN=int32(*_u8(a,uint32(ak)))
if aZ!=cN{goto aV
}
a0=1
if aZ!=0{aj=aj+a0
ak=ak+a0
goto aU
}
y=1
o:if y!=0{goto aW
}
a1= *_i32(a,uint32(ai))
if a1!=0{F=a1
ai=ai+8
goto aQ
}
M:a2= *_i32(a,uint32(f)+60)
*_i32(a,uint32(b)+20)=a2
*_i32(a,uint32(b)+16)=l
a3=0
Fn15275(m,l0,4,538,2,l,a2,a3,a3,9727913,b+16)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
*_i32(a,uint32(l0)+100)=0
aW:cQ= *(*int32)(unsafe.Add(a,_consts[86]))
m.T0[cQ].(func(*base.Module,int32))(m,l)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
u:a4= *_i32(a,uint32(f)+36)
if a4!=0{f=a4
goto aN
}
n:cS= *_i32(a,uint32(ac)+44)
al=cS
goto aC
v:Fn15273(m,l0)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
goto n
aO:aW=Fn15578(m,aV)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
if aW==0{goto v
}
aX=Fn15592(m,aW,9362624)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
if aX==0{goto v
}
cH= *_i32(a,uint32(f)+8)
cI=Fn15592(m,aX,cH)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
l=cI
goto aP
aR:y=1
goto o
aS:y=0
goto o
aT:y=0
goto o
aV:y=0
goto o
aD:g=al
aX:cT= *_i32(a,uint32(g)+48)
if cT==0{goto g
}
G= *_i32(a,uint32(g)+56)
if G!=0{goto aY
}
aZ:ao= *_i32(a,uint32(g)+8)
a8=8565601
if ao==a8{goto a0
}
if ao==0{goto a1
}
ap=ao
aq=a8
a2:a9=int32(*_u8(a,uint32(ap)))
cW=int32(*_u8(a,uint32(aq)))
if a9!=cW{goto a3
}
ba=1
if a9!=0{ap=ap+ba
aq=aq+ba
goto a2
}
I=1
w:if I!=0{goto N
}
a4:cX=int32(*_u8(a,uint32(l0)+276))
if cX&4==0{goto g
}
N:cY= *_i32(a,uint32(l0)+8)
bb= *_i32(a,uint32(cY)+44)
cZ= *_i32(a,uint32(g)+60)
c0= *_i32(a,uint32(g)+8)
c1= *_i32(a,uint32(g)+56)
ar=0
if bb==ar{J=ar
goto O
}
bc= *_i32(a,uint32(bb)+44)
if bc==0{J=ar
goto O
}
c2=Fn15178(m,bc,c0,c1,cZ)
a=m.M
J=c2
O:if J!=0{goto a5
}
bd=0
a6:if bd!=0{goto g
}
c3= *_i32(a,uint32(g)+8)
c4= *_i32(a,uint32(g)+56)
n=Fn15346(m,c3,c4,b+48,50)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
if n!=0{goto a7
}
Fn15273(m,l0)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
c=b
goto j
g:bi= *_i32(a,uint32(g)+36)
if bi!=0{g=bi
goto aX
}
goto aE
aY:a5=8565601
if G==a5{goto a8
}
if G==0{goto a9
}
am=G
an=a5
ba:a6=int32(*_u8(a,uint32(am)))
cU=int32(*_u8(a,uint32(an)))
if a6!=cU{goto bb
}
a7=1
if a6!=0{am=am+a7
an=an+a7
goto ba
}
H=1
x:if H!=0{goto N
}
cV= *_i32(a,uint32(g)+56)
if cV!=0{goto a4
}
goto aZ
a8:H=1
goto x
a9:H=0
goto x
bb:H=0
goto x
a0:I=1
goto w
a1:I=0
goto w
a3:I=0
goto w
a5:bd=base.B2i32(g!=J)
goto a6
P:if n==b+48{goto g
}
da= *_i32(a,uint32(g)+8)
if n==da{goto g
}
db= *(*int32)(unsafe.Add(a,_consts[86]))
m.T0[db].(func(*base.Module,int32))(m,n)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
goto g
y:c8= *_i32(a,uint32(g)+48)
Fn15331(m,l0,n,c8,D)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
goto P
a7:if l2==0{goto y
}
be= *_i32(a,uint32(l2))
if be==0{goto y
}
K=be
as=aO
bc:if K==n{goto bd
}
if K==0{goto be
}
if n==0{goto bf
}
at=K
au=n
bg:bf=int32(*_u8(a,uint32(at)))
c6=int32(*_u8(a,uint32(au)))
if bf!=c6{goto bh
}
bg=1
if bf!=0{at=at+bg
au=au+bg
goto bg
}
z=1
p:if z!=0{goto P
}
bh= *_i32(a,uint32(as))
if bh!=0{K=bh
as=as+8
goto bc
}
goto y
bd:z=1
goto p
be:z=0
goto p
bf:z=0
goto p
bh:z=0
goto p
aG:Fn15273(m,l0)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
goto aH
aJ:dB= *_i32(a,uint32(R)+12)
if dB==0{goto i
}
goto aK
S:Fn15273(m,l0)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
h=b
goto b
U:dZ= *_i32(a,uint32(l0)+8)
d0= *_i32(a,uint32(dZ)+48)
u=d0
goto q
T:dX= *_i32(a,uint32(l0)+8)
dY= *_i32(a,uint32(dX)+44)
u=dY
goto q
V: *_i32(a,uint32(u)+12)=i
goto W
X:bG=bE
goto Y
Z:Fn15401(m,i)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
Fn15359(m,i)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
h=b
goto b
ab:Fn15273(m,l0)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
goto r
z:em=int32(*_u8(a,uint32(l0)+276))
if em&8!=0{goto e
}
aC= *_i32(a,uint32(o)+12)
if aC==0{goto e
}
en= *_i32(a,uint32(aC)+4)
if en!=3{goto e
}
eo= *_i32(a,uint32(aC)+24)
if eo!=0{goto e
}
ep= *_i32(a,uint32(l0)+8)
eq= *_i32(a,uint32(l0)+52)
bO=Fn15507(m,ep,eq,o)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
if bO<0{goto bi
}
if bO==0{goto e
}
et= *_i32(a,uint32(l0)+8)
eu= *_i32(a,uint32(o)+12)
ev= *_i32(a,uint32(eu)+40)
ew=Fn15505(m,l0+108,et,ev,o)
a=m.M
ex=m.ExcPending
if ex!=0{goto a
}
e:if W==0{goto r
}
ey= *(*int32)(unsafe.Add(a,_consts[86]))
m.T0[ey].(func(*base.Module,int32))(m,W)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
goto r
C:ej= *_i32(a,uint32(l0)+8)
V=Fn15368(m,ej,bN)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
*_i32(a,uint32(o)+12)=V
if V==0{goto bj
}
*_i32(a,uint32(V)+20)=o
*_i32(a,uint32(o)+16)=V
W=aB
goto z
c:eg=Fn15584(m,k+1,j)
a=m.M
q=base.B2i32(eg==0)
goto d
A:j=az
k=e
goto c
ah:az=9039433
goto A
ag:az=8407496
goto A
af:ee=int32(*_u8(a,uint32(e)+1))
if ee&223!=79{q=p
goto d
}
U=e+2
ef=int32(*_u8(a,uint32(e)+2))
switch ef|32-104{case 0:j=8867817
k=U
goto c
default:q=p
goto d
case 10:goto bk
case 11:goto bl
case 15:goto bm
}
ae:az=8941984
goto A
ad:ec=int32(*_u8(a,uint32(e)+1))
switch ec|32-101{case 0:goto bn
default:q=p
goto d
case 4:j=9065924
k=e+1
goto c
}
ac:bL=e+1
eb=int32(*_u8(a,uint32(e)+1))
switch eb|32-104{case 0:j=9067655
k=bL
goto c
default:q=p
goto d
case 7:}
j=8524069
k=bL
goto c
bn:bM=e+2
ed=int32(*_u8(a,uint32(e)+2))
switch ed|32-99{case 0:j=8914195
k=bM
goto c
default:q=p
goto d
case 3:}
j=8681444
k=bM
goto c
bm:j=8694675
k=U
goto c
bl:j=8986696
k=U
goto c
bk:j=8869634
k=U
goto c
ai:W=bK
goto z
bj:Fn15273(m,l0)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
W=aB
goto z
bi:Fn15273(m,l0)
a=m.M
es=m.ExcPending
if es!=0{goto a
}
goto e
goto e
}
func Fn15866(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,bt,bu,bv,b,bw,bx,A,am,B,an,by,bz,i,C,D int32
var E,ao,bA,ap,j,p,F,aq,bB,bC,bD,bE,bF,bG,ar,bH int32
var bI,G,as,bJ,bK,g,bL,h,bM,H,I,at,bN,au,k,J int32
var av,bO,bP,aw,bQ,bR,l,K,L,bS,ax,q,bT,ay,az,aA int32
var bU,bV,aB,bW,n,N,O,bX,aC,r,bY,aD,aE,s,aF,bZ int32
var b0,P,Q,b1,b2,aG,b3,aH,R,aI,aJ,b4,t,aK,b5,aL int32
var aM,b6,b7,aN,b8,b9,aO,ca,S,aP,aQ,aR,cb,aS,aT,cc int32
var aU,cd,u,f,ce,T,cf,v,cg,aV,aW,w,aX,ch,aY,U int32
var V,ci,cj,aZ,ck,a0,a1,a2,cl,W,a3,cm,x,cn,co,a4 int32
var a5,X,a6,cp,a7,cq,Y,cr,a8,cs,ct,cu,cv,cw,cx,a9 int32
var Z,cy,cz,ba,bb,aa,cA,cB,bc,bd,ab,cC,ac,cD,cE,y int32
var be,ad,cF,bf,o,ae,af,ag,bg,ah,cG,bh,ai,cH,cI,bi int32
var cJ,cK,aj,bj,bk,ak,bl,bm,cL,z,bn,cM,bo,bp,cN,cO int32
var bq,cP,cQ,br,cR,al,bs,c,d,cS int32
e=0
bt=m.G0
bu=m.G4
if bt-bu<65536{goto t
}
bv=m.G0
m.G0=bv-32
b=l1
u:bw= *_i32(a,uint32(b))
switch bw{case 0:goto v
default:case 2:goto w
case 3:goto d
case 5:goto x
case 7:goto y
case 8:goto z
case 10,18:goto A
case 11,13:goto B
case 14:goto C
case 15:goto g
case 16:goto D
case 17:goto E
}
l:d= -1
c:cS=m.G0
m.G0=cS+32
return d
t:base.Wasm_trap_unreachable()
for{}
b:d=c
goto c
d:c=0
goto b
g:y=0
be= *_i32(a,uint32(l0)+60)
ad= *_i32(a,uint32(be)+20)
if ad==y{c=y
goto b
}
cF=int32(*_u8(a,uint32(ad)))
if cF==0{c=y
goto b
}
bf= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=bf|1
ae=ad
ag=be
ah=y
o=ae
af=ag
bg=ah
F:if bg==o{goto h
}
cG= *_i32(a,uint32(af)+24)
if o==cG{goto h
}
bh= *_i32(a,uint32(b)+24)
if bh!=0{goto G
}
aj=af
H:bj= *_i32(a,uint32(aj)+20)
if bj!=0{ae=bj
ag=aj
ah=o
o=ae
af=ag
bg=ah
goto F
}
h: *_i32(a,uint32(l0)+28)=bf
bk= *_i32(a,uint32(l0)+48)
if bk<=0{goto d
}
ak=20
bl=bk
bm=0
I:cL= *_i32(a,uint32(l0)+56)
z=cL+ak
bn=z-16
cM=int32(*_u8(a,uint32(bn)))
if cM&1!=0{goto J
}
al=bl
K:bs=bm+1
if bs<al{ak=ak+24
bl=al
bm=bs
goto I
}
*_i64(a,uint32(l0)+44)=0
goto d
m:Fn15845(m,l0,0)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
d=0
goto c
L:ac=0
Fn15828(m,l0,6,ac,ac,ac)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
d= -1
goto c
n: *_i64(a,uint32(n)+20)=0
goto d
o: *_i64(a,uint32(l)+20)=0
goto d
M:ab=0
Fn15828(m,l0,7,ab,ab,ab)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
goto l
B:bd= *_i32(a,uint32(b)+24)
if bd!=0{b=bd
goto u
}
goto M
A:bb= *_i32(a,uint32(b)+24)
if bb==0{c=e
goto b
}
aa=bb
N:cA=Fn15866(m,l0,aa)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
if cA==0{goto O
}
d= -1
goto c
w:a9= *_i32(a,uint32(b)+24)
if a9==0{c=e
goto b
}
Z=a9
P:cy=Fn15866(m,l0,Z)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
if cy!=0{goto Q
}
d= -1
goto c
C:cq= *_i32(a,uint32(l0)+60)
Y= *_i32(a,uint32(cq)+20)
if Y==0{c=e
goto b
}
cr=int32(*_u8(a,uint32(Y)))
if cr==0{c=e
goto b
}
a8= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=a8|1
cs= *_i32(a,uint32(b)+24)
ct=Fn15866(m,l0,cs)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
*_i32(a,uint32(l0)+28)=a8
if ct!=0{goto R
}
cx= *_i32(a,uint32(l0)+48)
if 0<cx{goto m
}
c=e
goto b
D:a5= *_i32(a,uint32(b)+24)
if a5==0{goto g
}
X=a5
S:a6=Fn15866(m,l0,X)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
if a6!=0{c=a6
goto b
}
a7= *_i32(a,uint32(X)+32)
if a7!=0{X=a7
goto S
}
goto g
z:aQ= *_i32(a,uint32(b)+24)
aR= *_i32(a,uint32(l0)+60)
cb= *_i32(a,uint32(aR)+24)
aS= *_i32(a,uint32(aR)+20)
aT=Fn15578(m,aS)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
if aT==0{goto T
}
u=aT
U:f=u
i:ce=int32(*_u8(a,uint32(f)))
switch ce{case 0:goto V
default:case 9,10,13,32:goto W
}
f=f+1
goto i
E:s= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=s|1
aF= *_i32(a,uint32(b)+24)
if aF==0{goto p
}
bZ= *_i32(a,uint32(l0)+60)
b0= *_i32(a,uint32(bZ)+20)
P=aF
X:Q=Fn15866(m,l0,P)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
if Q==0{goto p
}
b2= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(b2)+20)=b0
aG= *_i32(a,uint32(P)+32)
if aG!=0{P=aG
goto X
}
*_i32(a,uint32(l0)+28)=s
if s&1!=0{c=Q
goto b
}
Fn15831(m,l0)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
d=Q
goto c
x:aA= *_i32(a,uint32(l0)+60)
bU= *_i32(a,uint32(aA)+20)
bV= *_i32(a,uint32(aA)+4)
aB=Fn15867(m,l0,bU,b,bV)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
if aB!=0{c=aB
goto b
}
n= *_i32(a,uint32(l0)+60)
N= *_i32(a,uint32(n)+20)
if N==0{goto n
}
O= *_i32(a,uint32(n)+24)
if O==0{goto n
}
bX=Fn37997(m,N)
a=m.M
aC=bX+N
if O!=aC{goto Y
}
Z:aE=0
*_i32(a,uint32(n)+20)=aE
d=aE
goto c
y:bz= *_i32(a,uint32(l0)+60)
i= *_i32(a,uint32(bz)+20)
C= *_i32(a,uint32(b)+16)
if i==C{goto aa
}
if i==0{goto ab
}
if C==0{goto ac
}
D=i
E=C
ad:ao=int32(*_u8(a,uint32(D)))
bA=int32(*_u8(a,uint32(E)))
if ao!=bA{goto ae
}
ap=1
if ao!=0{D=D+ap
E=E+ap
goto ad
}
j=1
e:if j!=0{goto j
}
p= *_i32(a,uint32(b)+8)
if p!=0{goto af
}
bK= *_i32(a,uint32(b)+16)
g=Fn15803(m,l0,bK)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
h=Fn15803(m,l0,i)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
if g==0{goto q
}
if h==0{goto q
}
if g==h{goto ag
}
if g==0{goto ah
}
if h==0{goto ai
}
H=g
I=h
aj:at=int32(*_u8(a,uint32(H)))
bN=int32(*_u8(a,uint32(I)))
if at!=bN{goto ak
}
au=1
if at!=0{H=H+au
I=I+au
goto aj
}
k=1
f:av=base.B2i32(k!=0)
al:bO= *(*int32)(unsafe.Add(a,_consts[86]))
m.T0[bO].(func(*base.Module,int32))(m,g)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
aw=av
am:if h!=0{goto an
}
ao:if aw!=0{goto j
}
d= -1
goto c
v:bx= *_i32(a,uint32(l0)+60)
A= *_i32(a,uint32(bx)+20)
if A==0{c=e
goto b
}
am=int32(*_u8(a,uint32(A)))
if am==0{c=e
goto b
}
B=A+1
an=am
ap:switch an&255{case 0:c=e
goto b
default:goto l
case 9,10,13,32:}
by=int32(*_u8(a,uint32(B)))
B=B+1
an=by
goto ap
j:l= *_i32(a,uint32(l0)+60)
K= *_i32(a,uint32(l)+20)
if K==0{goto o
}
L= *_i32(a,uint32(l)+24)
if L==0{goto o
}
bS=Fn37997(m,K)
a=m.M
ax=bS+K
if L!=ax{goto aq
}
ar:az=0
*_i32(a,uint32(l)+20)=az
d=az
goto c
aa:j=1
goto e
ab:j=0
goto e
ac:j=0
goto e
ae:j=0
goto e
as:if ar!=1{c= -1
goto b
}
goto j
af:F= *_i32(a,uint32(b)+20)
if F==0{G=p
goto r
}
aq= *_i32(a,uint32(F)+16)
if aq==0{G=p
goto r
}
bB= *_i32(a,uint32(F)+4)
bC= *_i32(a,uint32(b)+16)
bD= *_i32(a,uint32(b)+4)
bE= *_i32(a,uint32(b)+36)
bF= *_i32(a,uint32(l0)+60)
bG= *_i32(a,uint32(bF))
ar=m.T0[aq].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32)(m,bB,p,bC,bD,bE,i,bG)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if 0<=ar{goto as
}
bI= *_i32(a,uint32(b)+8)
G=bI
r:as=0
Fn15828(m,l0,5,G,as,as)
a=m.M
bJ=m.ExcPending
if bJ==0{d= -1
goto c
}
a:return 0
q:J=0
if g==J{aw=J
goto am
}
av=J
goto al
ag:k=1
goto f
ah:k=0
goto f
ai:k=0
goto f
ak:k=0
goto f
an:bQ= *(*int32)(unsafe.Add(a,_consts[86]))
m.T0[bQ].(func(*base.Module,int32))(m,h)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
goto ao
at: *_i32(a,uint32(l)+20)=q
goto d
aq:q=ax
au:bT=int32(*_u8(a,uint32(q)))
if bT!=0{goto at
}
ay=q+1
if ay!=L{q=ay
goto au
}
goto ar
av: *_i32(a,uint32(n)+20)=r
goto d
Y:r=aC
aw:bY=int32(*_u8(a,uint32(r)))
if bY!=0{goto av
}
aD=r+1
if aD!=O{r=aD
goto aw
}
goto Z
p: *_i32(a,uint32(l0)+28)=s
aH= *_i32(a,uint32(l0)+48)
if aH<=0{goto d
}
R=20
aI=aH
aJ=0
ax:b4= *_i32(a,uint32(l0)+56)
t=b4+R
aK=t-16
b5=int32(*_u8(a,uint32(aK)))
if b5&1!=0{goto ay
}
S=aI
az:aP=aJ+1
if aP<S{R=R+24
aI=S
aJ=aP
goto ax
}
*_i64(a,uint32(l0)+44)=0
goto d
ay:aL=t-4
aM= *_i32(a,uint32(aL))
if aM!=0{goto aA
}
aB: *_i32(a,uint32(aL))=0
aN= *_i32(a,uint32(t))
if aN!=0{goto aC
}
aD:aO=0
*_i32(a,uint32(aK))=aO
*_i32(a,uint32(t))=aO
ca= *_i32(a,uint32(l0)+48)
S=ca
goto az
aA:b6= *(*int32)(unsafe.Add(a,_consts[86]))
m.T0[b6].(func(*base.Module,int32))(m,aM)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
goto aB
aC:b8= *(*int32)(unsafe.Add(a,_consts[86]))
m.T0[b8].(func(*base.Module,int32))(m,aN)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
goto aD
T:aU=Fn15578(m,9844351)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
if aU==0{goto L
}
u=aU
goto U
V:aW= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(aW)+24)=f
w=u
aE:aX=w+1
if f==w{goto aF
}
ch=int32(*_u8(a,uint32(w)))
if ch&255==0{w=aX
goto aE
}
aF:aY=aX-1
*_i32(a,uint32(aW)+20)=aY
if aQ!=0{goto aG
}
W=aY
a3=f
aH:if a3==W{goto aI
}
Fn15828(m,l0,8,W,0,1)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
x= -1
k:cn= *(*int32)(unsafe.Add(a,_consts[86]))
m.T0[cn].(func(*base.Module,int32))(m,u)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
a4= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(a4)+24)=cb
*_i32(a,uint32(a4)+20)=aS
d=x
goto c
W:T=f
aJ:cf=0
*_u8(a,uint32(T))=uint8(cf)
v=T+1
cg=int32(*_u8(a,uint32(v)))
aV=cg-9
if 23<uint32(aV){f=v
goto i
}
if int32(1)<<(uint(aV)%32)&8388627!=0{T=v
goto aJ
}
f=v
goto i
aG:U=aQ
aK:V= *_i32(a,uint32(l0)+60)
ci= *_i32(a,uint32(V)+20)
cj= *_i32(a,uint32(V)+24)
if ci==cj{goto aL
}
aM:aZ=Fn15866(m,l0,U)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
if aZ!=0{x=aZ
goto k
}
a0= *_i32(a,uint32(U)+32)
if a0!=0{U=a0
goto aK
}
a1= *_i32(a,uint32(l0)+60)
a2= *_i32(a,uint32(a1)+20)
if a2==0{goto aN
}
cl= *_i32(a,uint32(a1)+24)
W=a2
a3=cl
goto aH
aL: *_i32(a,uint32(V)+20)=0
goto aM
aN:x=0
goto k
aI:x=0
goto k
R:cv= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(cv)+20)=Y
cw= *_i32(a,uint32(l0)+48)
if cw<=0{c=e
goto b
}
goto m
Q:ba= *_i32(a,uint32(Z)+32)
if ba!=0{Z=ba
goto P
}
c=e
goto b
O:bc= *_i32(a,uint32(aa)+32)
if bc!=0{aa=bc
goto N
}
c=e
goto b
G:ai=bh
aO:cH=Fn15866(m,l0,ai)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
if cH==0{goto aP
}
cJ= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(cJ)+20)=o
goto h
aQ:cK= *_i32(a,uint32(l0)+60)
aj=cK
goto H
aP:bi= *_i32(a,uint32(ai)+32)
if bi!=0{ai=bi
goto aO
}
goto aQ
J:bo=z-4
bp= *_i32(a,uint32(bo))
if bp!=0{goto aR
}
aS: *_i32(a,uint32(bo))=0
bq= *_i32(a,uint32(z))
if bq!=0{goto aT
}
s:br=0
*_i32(a,uint32(bn))=br
*_i32(a,uint32(z))=br
cR= *_i32(a,uint32(l0)+48)
al=cR
goto K
aR:cN= *(*int32)(unsafe.Add(a,_consts[86]))
m.T0[cN].(func(*base.Module,int32))(m,bp)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
goto aS
aT:cP= *(*int32)(unsafe.Add(a,_consts[86]))
m.T0[cP].(func(*base.Module,int32))(m,bq)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
goto s
goto s
}
func Fn15867(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var y,z,A,d,l,f,b,i,n,B,C,D,E,F,G,H int32
var I,J,j,K,o,L,p,q,N,O,P,Q,R,r,g,S int32
var s,T,U,V,W,X,Y,Z,t,h,u,v,k,aa,ab,ac int32
var e,w,x,ad,ae,c int32
var af int64
y=m.G0
z=m.G4
if y-z<65536{goto f
}
A=m.G0
d=A-16
m.G0=d
l=0
*_i32(a,uint32(d)+12)=l
f= -1
if l2==l{c=f
goto b
}
b= *_i32(a,uint32(l2)+20)
if b==0{c=f
goto b
}
i= *_i32(a,uint32(b)+12)
if i!=0{goto g
}
h:K= *_i32(a,uint32(l2)+8)
o=0
Fn15828(m,l0,2,K,o,o)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
p= *_i32(a,uint32(d)+12)
if p==0{c=f
goto b
}
q= *_i32(a,uint32(b)+24)
if q==0{c=f
goto b
}
N= *_i32(a,uint32(b)+4)
m.T0[q].(func(*base.Module,int32,int32))(m,N,p)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
c=f
b:m.G0=d+16
return c
f:base.Wasm_trap_unreachable()
for{}
i:switch j-1{case 0:goto j
case 1:goto k
default:}
Q= *_i32(a,uint32(l2)+8)
Fn15828(m,l0,3,Q,l1,1)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
e=f
c:w= *_i32(a,uint32(d)+12)
if w==0{c=e
goto b
}
x= *_i32(a,uint32(b)+24)
if x==0{c=e
goto b
}
ad= *_i32(a,uint32(b)+4)
m.T0[x].(func(*base.Module,int32,int32))(m,ad,w)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
c=e
goto b
g:n= *_i32(a,uint32(l2)+36)
if n==0{goto d
}
B= *_i32(a,uint32(n))
if B!=6{goto d
}
C= *_i32(a,uint32(b)+4)
D= *_i32(a,uint32(l2)+8)
E=m.T0[i].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,C,D,l1,d+12,l3)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
j=E
l:if 0<=j{goto i
}
goto h
d:G= *_i32(a,uint32(b)+4)
H= *_i32(a,uint32(l2)+8)
I=m.T0[i].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,G,H,l1,0,l3)
a=m.M
J=m.ExcPending
if J==0{j=I
goto l
}
a:return 0
j:r= *_i32(a,uint32(l2)+36)
if r==0{goto e
}
g=r
m:S= *_i32(a,uint32(g))
if S!=6{goto e
}
s= *_i32(a,uint32(b)+20)
if s!=0{goto n
}
h=0
o:if h==0{goto p
}
q:if h!=0{e=h
goto c
}
e:v= *_i32(a,uint32(l2)+24)
if v==0{goto r
}
k= *_i32(a,uint32(l0)+60)
af= *_i64(a,uint32(k)+20)
*_i32(a,uint32(k)+24)=0
*_i32(a,uint32(k)+20)=l1
aa=Fn15866(m,l0,v)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *_i32(a,uint32(l0)+60)
*_i64(a,uint32(ac)+20)=af
e=aa
goto c
k:Fn15828(m,l0,4,l1,0,1)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
e=2
goto c
n:T= *_i32(a,uint32(b)+4)
U= *_i32(a,uint32(l2)+8)
V= *_i32(a,uint32(g)+8)
W= *_i32(a,uint32(g)+16)
X= *_i32(a,uint32(d)+12)
Y=m.T0[s].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,T,U,V,W,l1,X)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y!=0{goto s
}
t=0
t:h=t
goto o
s:t= -1
goto t
p:u= *_i32(a,uint32(g)+32)
if u!=0{g=u
goto m
}
goto q
r:e=0
goto c
}
func Fn17903(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var aS,aT,aU,b,n,aV,aW,aX,aa,aY,s,ab,aZ,ac,a0,y int32
var t,ad,a1,ae,a2,a3,a4,a5,a6,F,a7,a8,af,a9,c,ba int32
var bb,bc,G,bd,be,bf,bg,bh,bi,bj,ag,bk,bl,bm,bn,ah int32
var bo,H,f,bp,bq,ai,br,u,bs,bt,bu,I,bv,aj,bw,bx int32
var by,j,ak,bz,J,K,bA,bB,g,z,bC,v,bD,bE,bF,L int32
var al,bG,N,bH,bI,bJ,bK,bL,bM,bN,k,l,O,bO,bP,bQ int32
var bR,bS,bT,bU,bV,bW,am,bX,bY,an,bZ,b0,ao,P,ap,b1 int32
var A,B,w,Q,C,b2,b3,b4,o,b5,aq,b6,R,ar,b7,b8 int32
var as,D,at,au,S,h,b9,av,ca,aw,cb,ax,cc,ay,cd,ce int32
var cf,cg,az,ch,ci,cj,ck,cl,cm,aA,cn,co,T,cp,x,cq int32
var aB,cr,cs,aC,aD,i,d,ct,cu,cv,U,cw,cx,cy,cz,cA int32
var cB,cC,aE,cD,cE,aF,aG,cF,cG,cH,aH,cI,cJ,aI,cK,cL int32
var cM,cN,aJ,cO,cP,q,e,cQ,cR,cS,aK,cT,aL,aM,cU,aN int32
var aO,cV,cW,cX,cY,cZ,c0,aP,c1,c2,c3,c4,aQ,c5,c6,V int32
var W,c7,c8,aR,c9,X,da,db,dc,dd,de,df,dg,Y,dh,di int32
var Z,dj,dk,r int32
var p,dl,dm,dn,do,E int64
_=cj
aS=m.G0
aT=m.G4
if aS-aT<65536{goto t
}
aU=m.G0
b=aU-144
m.G0=b
*_i32(a,uint32(b)+88)=0
p=0
*_i64(a,uint32(b)+80)=p
*_i64(a,uint32(b)+72)=p
*_i64(a,uint32(b)+64)=p
*_i64(a,uint32(b)+56)=p
*_i64(a,uint32(b)+48)=p
*_i64(a,uint32(b)+40)=p
*_i64(a,uint32(b)+32)=p
n=Fn18739(m,l5,20)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if n==0{goto u
}
if l2==0{goto v
}
s=b+104
ab=0
if l2==ab{ac=ab
goto w
}
aZ=Fn37997(m,l2)
a=m.M
ac=aZ
w: *_i32(a,uint32(s)+16)= -1
*_i32(a,uint32(s)+12)=ac
*_i32(a,uint32(s)+8)=l2
*_i32(a,uint32(s)+4)=4
*_i32(a,uint32(s))=8908572
a0= *_i32(a,uint32(b)+120)
*_i32(a,uint32(b)+48)=a0
dl= *_i64(a,uint32(b)+112)
*_i64(a,uint32(b)+40)=dl
dm= *_i64(a,uint32(b)+104)
*_i64(a,uint32(b)+32)=dm
y=b+52
x:if l6!=0{goto y
}
z: *_i32(a,uint32(b)+24)=l6
*_i32(a,uint32(b)+20)=l4
*_i32(a,uint32(b)+16)=l3
*_i32(a,uint32(b)+12)=l2
*_i32(a,uint32(b)+8)=l1
a3= *_i32(a,uint32(n))
a4= *_i32(a,uint32(a3))
if base.B2i32(a4==1)==0{goto A
}
a8= *_i32(a,uint32(n)+4)
af=Fn18716(m,a8,b+8)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if af==0{goto B
}
aC=af
C:aD= *_i32(a,uint32(aC)+20)
if aD==0{goto D
}
i=aD
E:d=Fn17889(m)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
if d==0{goto F
}
cx=Fn17867(m,d,l1)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
if cx!=0{goto G
}
H:Fn17928(m)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
Fn17929(m,9118660,602,8688218)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
aE=0
Fn17930(m,60,524348,aE,aE)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
d:Fn17890(m,d)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
D:Y=0
i:r=Y
e:m.G0=b+144
return r
t:base.Wasm_trap_unreachable()
for{}
a:return 0
u:Fn17928(m)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
Fn17929(m,9118660,849,8412252)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
aa=0
Fn17930(m,60,524348,aa,aa)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
r=0
goto e
v:y=b+32
goto x
y:t=b+104
ad=0
if l6==ad{ae=ad
goto I
}
a1=Fn37997(m,l6)
a=m.M
ae=a1
I: *_i32(a,uint32(t)+16)= -1
*_i32(a,uint32(t)+12)=ae
*_i32(a,uint32(t)+8)=l6
*_i32(a,uint32(t)+4)=4
*_i32(a,uint32(t))=8594220
a2= *_i32(a,uint32(b)+120)
*_i32(a,uint32(y)+16)=a2
dn= *_i64(a,uint32(b)+112)
*_i64(a,uint32(y)+8)=dn
do= *_i64(a,uint32(b)+104)
*_i64(a,uint32(y))=do
goto z
A:Fn17928(m)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
Fn17929(m,9118660,867,8412252)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
F=0
Fn17930(m,60,524303,F,F)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
r=F
goto e
c:Fn17928(m)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
Fn17929(m,9118660,912,8412252)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
Z=0
Fn17930(m,60,524348,Z,Z)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
Fn17890(m,c)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
r=Z
goto e
B:c=Fn17889(m)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if c==0{goto J
}
be=Fn17867(m,c,l1)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if be==0{goto c
}
bg=Fn17868(m,c,l2)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if bg==0{goto c
}
if c==0{goto K
}
bl= *_i32(a,uint32(c)+56)
if bl!=0{goto L
}
*_i32(a,uint32(c)+8)=l4
H=1
j:if H==0{goto c
}
*_i32(a,uint32(b)+136)=0
E=0
*_i64(a,uint32(b)+128)=E
*_i64(a,uint32(b)+120)=E
*_i64(a,uint32(b)+112)=E
*_i64(a,uint32(b)+104)=E
f=Fn18827(m,28,9118660,470)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
if f==0{goto M
}
if l6!=0{goto N
}
O:u=Fn19435(m)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
if u!=0{goto P
}
Q:if u==0{goto R
}
*_i32(a,uint32(f))=l5
aj=0
*_i32(a,uint32(f)+20)=aj
*_i32(a,uint32(f)+12)=u
bw= *_i32(a,uint32(c)+8)
*_i32(a,uint32(f)+8)=bw
if l6!=0{goto S
}
j=aj
T:ak=Fn19213(m,l5)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
if ak==0{goto U
}
J= *_i32(a,uint32(ak))
if J==0{goto V
}
if j==0{goto W
}
K=Fn19246(m,j,J)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
Fn19245(m,j)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
if K==0{goto k
}
g=K
z=K
g: *_i32(a,uint32(b)+136)=u
*_i32(a,uint32(b)+104)=l5
*_i32(a,uint32(b)+108)=c
*_i32(a,uint32(b)+132)=z
*_i32(a,uint32(b)+112)=l3
Fn18056(m,l5,10,11277,b+104,11518,11519,11520)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
v=1
bD=int32(*_u8(a,uint32(b)+128))
if bD!=0{k=g
l=v
goto b
}
Fn17887(m,l5,11278,b+104)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
bF=int32(*_u8(a,uint32(b)+128))
if bF!=0{k=g
l=v
goto b
}
L=0
if c==L{N=L
goto l
}
al= *_i32(a,uint32(c)+12)
if al==0{N=L
goto l
}
bG=Fn19452(m,al)
a=m.M
N=bG
l:if N==0{goto X
}
bH=Fn17876(m,c,11279)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
if bH==0{k=g
l=v
goto b
}
bJ=Fn17877(m,c,f)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if bJ==0{k=g
l=v
goto b
}
bL=Fn17878(m,c,11280)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
if bL==0{k=g
l=v
goto b
}
Fn19245(m,g)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
Y:bV=Fn17873(m,c,l5,l6)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
if bV==0{goto c
}
if l6!=0{goto Z
}
aa: *_i32(a,uint32(c)+56)=1
h=Fn18827(m,24,9118660,917)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
if h!=0{goto ab
}
aB=c
ac:Fn17890(m,aB)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
r=0
goto e
J:Fn17928(m)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
Fn17929(m,9118660,883,8412252)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
G=0
Fn17930(m,60,524348,G,G)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
r=G
goto e
K:Fn17928(m)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
Fn17929(m,9133673,171,8724619)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
ag=0
Fn17930(m,60,786690,ag,ag)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
H=0
goto j
L:Fn17928(m)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
Fn17929(m,9133673,176,8724619)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
ah=0
Fn17930(m,60,786689,ah,ah)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
H=0
goto j
M:Fn19245(m,0)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
goto c
b:O= *_i32(a,uint32(f)+12)
if O!=0{goto ad
}
ae:Fn19451(m,O,11281)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
bP= *_i32(a,uint32(f)+4)
Fn18829(m,bP,9118660,210)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
bR= *_i32(a,uint32(f)+16)
Fn18829(m,bR,9118660,211)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
Fn18829(m,f,9118660,212)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
Fn19245(m,k)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
if l!=0{goto c
}
goto Y
k:k=0
l=1
goto b
N:ai=Fn18840(m,l6,9118660,473)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
*_i32(a,uint32(f)+4)=ai
if ai==0{goto k
}
goto O
P: *_i32(a,uint32(u)+24)=11276
goto Q
R:Fn17928(m)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
Fn17929(m,9118660,479,8412314)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
I=0
Fn17930(m,60,524303,I,I)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
k=I
l=1
goto b
S:bx=Fn19243(m,l5,l6,1)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
j=bx
goto T
U:g=j
z=j
goto g
V:g=j
z=j
goto g
W:g=0
z=J
goto g
X:k=g
l=0
goto b
ad: *_i32(a,uint32(O)+24)=11276
goto ae
Z:am=0
if c==am{goto af
}
b0= *_i32(a,uint32(c)+12)
if b0==0{S=1
goto m
}
ao=1
P=0
if c==P{A=P
goto n
}
ap= *_i32(a,uint32(c)+12)
if ap==0{A=P
goto n
}
b1=Fn19452(m,ap)
a=m.M
A=b1
n:if 0<A{goto ag
}
au=ao
ah:S=au
m:if S==0{goto c
}
goto aa
af:Fn17928(m)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
Fn17929(m,9128999,644,8569414)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
an=0
Fn17930(m,60,786690,an,an)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
S=0
goto m
ag:B=ao
w=am
ai:Q= *_i32(a,uint32(c)+12)
C=0
if Q==C{o=C
goto h
}
if w<0{o=C
goto h
}
b2= *_i32(a,uint32(Q))
if b2<=w{o=C
goto h
}
b3= *_i32(a,uint32(Q)+4)
b4= *_i32(a,uint32(b3+w<<2))
o=b4
h:if o==0{goto aj
}
b5= *_i32(a,uint32(o))
aq=b5
ak:if o==0{goto al
}
b6= *_i32(a,uint32(o)+4)
R=b6
am:if R==0{D=B
goto o
}
ar= *_i32(a,uint32(aq)+40)
if ar==0{D=B
goto o
}
b7=m.T0[ar].(func(*base.Module,int32,int32)int32)(m,R,b+32)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
if b7!=0{goto an
}
as=0
ao:D=as
o:at=w+1
if A!=at{B=D
w=at
goto ai
}
au=D
goto ah
aj:aq=0
goto ak
al:R=0
goto am
an:as=B
goto ao
ap:Fn17901(m,h)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
aC=az
goto C
ab:if l1!=0{goto aq
}
ar:if l2!=0{goto as
}
at:if l3!=0{goto au
}
av:if l6!=0{goto aw
}
ax: *_i32(a,uint32(h)+20)=c
*_i32(a,uint32(h)+12)=l4
ce= *_i32(a,uint32(n))
cf= *_i32(a,uint32(ce))
if cf==1{goto ay
}
aA=948
az:Fn17928(m)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
Fn17929(m,9118660,aA,8412252)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
T=0
Fn17930(m,60,524303,T,T)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
x=T
f:Fn17901(m,h)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
aB=x
goto ac
aq:av=Fn18840(m,l1,9118660,924)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
*_i32(a,uint32(h))=av
if av==0{x=c
goto f
}
goto ar
as:aw=Fn18840(m,l2,9118660,929)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
*_i32(a,uint32(h)+4)=aw
if aw==0{x=c
goto f
}
goto at
au:ax=Fn18840(m,l3,9118660,934)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
*_i32(a,uint32(h)+8)=ax
if ax==0{x=c
goto f
}
goto av
aw:ay=Fn18840(m,l6,9118660,939)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
*_i32(a,uint32(h)+16)=ay
if ay==0{x=c
goto f
}
goto ax
ay:cg= *_i32(a,uint32(n)+4)
az=Fn18716(m,cg,b+8)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
if az!=0{goto ap
}
ci= *_i32(a,uint32(n)+4)
cj=Fn18714(m,ci,h)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
cl= *_i32(a,uint32(n)+4)
cm= *_i32(a,uint32(cl)+56)
if cm==0{i=c
goto E
}
aA=957
goto az
F:Fn17928(m)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
Fn17929(m,9118660,596,8688218)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
U=0
Fn17930(m,60,524348,U,U)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
Y=U
goto i
aA:cE= *_i32(a,uint32(i)+8)
*_i32(a,uint32(d)+8)=cE
aF= *_i32(a,uint32(i)+12)
if aF==0{goto p
}
aG=Fn19433(m,aF,11282,11259)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
*_i32(a,uint32(d)+12)=aG
if aG!=0{goto p
}
Fn17928(m)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
Fn17929(m,9118660,613,8688218)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
aH=0
Fn17930(m,60,524348,aH,aH)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
goto d
G:cz=Fn17868(m,d,l2)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
if cz!=0{goto aA
}
goto H
p:if i==0{goto aB
}
cJ= *_i32(a,uint32(i)+16)
aI=cJ
aC:cK=Fn17876(m,d,aI)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
if cK==0{goto aD
}
if i==0{goto aE
}
cP= *_i32(a,uint32(i)+24)
q=cP
aF:if q==0{goto q
}
e=Fn18827(m,28,9118660,626)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
if e==0{goto aG
}
aL= *_i32(a,uint32(q)+4)
if aL==0{goto r
}
aM=Fn18840(m,aL,9118660,632)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
*_i32(a,uint32(e)+4)=aM
if aM!=0{goto r
}
V=634
W=524303
s:Fn17928(m)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
Fn17929(m,9118660,V,8688218)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
aR=0
Fn17930(m,60,W,aR,aR)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
X= *_i32(a,uint32(e)+12)
if X!=0{goto aH
}
aI:Fn19451(m,X,11281)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
db= *_i32(a,uint32(e)+4)
Fn18829(m,db,9118660,210)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
dd= *_i32(a,uint32(e)+16)
Fn18829(m,dd,9118660,211)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
Fn18829(m,e,9118660,212)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
goto d
aB:aI=0
goto aC
aD:Fn17928(m)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
Fn17929(m,9118660,620,8688218)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
aJ=0
Fn17930(m,60,524348,aJ,aJ)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
goto d
q:if i==0{goto aJ
}
c0= *_i32(a,uint32(i)+20)
aP=c0
aK:c1=Fn17878(m,d,aP)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
if c1==0{goto aL
}
c6= *_i32(a,uint32(i)+56)
*_i32(a,uint32(d)+56)=c6
Y=d
goto i
aE:q=0
goto aF
aG:Fn17928(m)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
Fn17929(m,9118660,628,8688218)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
aK=0
Fn17930(m,60,524303,aK,aK)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
goto d
r:aN= *_i32(a,uint32(q)+12)
if aN==0{goto aM
}
aO=Fn19433(m,aN,11283,11281)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
*_i32(a,uint32(e)+12)=aO
if aO==0{V=645
W=524294
goto s
}
aM: *_i32(a,uint32(e)+20)=l0
*_i32(a,uint32(e)+24)=d
cW= *_i32(a,uint32(q))
*_i32(a,uint32(e))=cW
cX= *_i32(a,uint32(q)+8)
*_i32(a,uint32(e)+8)=cX
cY=Fn17877(m,d,e)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
if cY!=0{goto q
}
V=655
W=524348
goto s
aJ:aP=0
goto aK
aL:Fn17928(m)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
Fn17929(m,9118660,663,8688218)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
aQ=0
Fn17930(m,60,524348,aQ,aQ)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
goto d
aH: *_i32(a,uint32(X)+24)=11276
goto aI
}
func Fn21569(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,aD,b,E,F,g,c,d,aE,aF,aG,aH,aI,aJ,aK,aL int32
var aM,aN,aO,aP,aQ,aR,aS,G,aT,aU,aV,aW,aX,aY,aZ,a0 int32
var H,a1,I,a2,a3,a4,a5,J,K,a6,q,a7,a8,a9,ba,bb int32
var bc,bd,be,bf,bg,bh,bi,bj,bk,bl,L,N,bm,r,bn,bo int32
var bp,bq,O,P,br,s,bs,bt,bu,bv,bw,bx,by,bz,bA,bB int32
var bC,bD,bE,bF,bG,bH,bI,bJ,e,Q,R,bK,bL,bM,bN,S int32
var T,U,V,W,X,i,t,Y,bO,Z,bP,bQ,aa,bR,bS,bT int32
var bU,bV,bW,bX,bY,bZ,b0,b1,b2,b3,b4,b5,b6,b7,u,b8 int32
var o,b9,ca,cb,ab,ac,k,cc,cd,ce,cf,ad,v,cg,ae,w int32
var af,ch,ag,ah,l,ci,cj,ck,cl,ai,x,cm,aj,y,ak,al int32
var cn,am,z,co,cp,cq,an,ao,cr,cs,ct,cu,cv,cw,cx,ap int32
var cy,cz,aq,p,cA,cB,ar,as,at,cC,cD,A,au,cE,av,aw int32
var ax,cF,h,ay,n,B,cG,cH,cI,C,cJ,cK,az,aA,aB,cL int32
var cM,cN,cO,cP,D,cQ,f int32
var aC,cR,cS int64
j=0
aD=m.G0
b=aD-256
m.G0=b
if l0==j{f=j
goto c
}
E=0
base.MemoryFill(m,b+188,E,int32(68))
if l1==E{goto e
}
F= *_i32(a,uint32(l1))
if F==0{goto e
}
g=l1
c=F
d=j
o:aE=int32(*_u8(a,uint32(c)))
switch aE-99{case 0:goto p
case 1:goto q
default:e=d
case 6:goto r
case 8:goto s
case 10:goto t
case 13:goto u
case 15:goto v
case 16:goto w
case 18:goto x
}
b:Q=g+20
R= *_i32(a,uint32(Q))
if R!=0{g=Q
c=R
d=e
goto o
}
bK= *_i32(a,uint32(b)+232)
bL= *_i32(a,uint32(b)+188)
bM= *_i32(a,uint32(b)+224)
bN= *_i32(a,uint32(b)+192)
T=bK
U=bM
V=e
W=bL
X=bN
y:i=l0+8
t=0
Y= *_i32(a,uint32(l0))
if Y==t{goto z
}
bO= *_i32(a,uint32(Y)+4)
Z=bO
A:bP=Fn20073(m,i,U,W,X,T,t,t,Z)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
if bP==0{goto B
}
aa= *_i32(a,uint32(i))
if aa==0{goto d
}
*_i32(a,uint32(l0)+52)=0
bR= *_i32(a,uint32(aa))
bS=Fn18466(m,bR,9369123)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
if bS==0{goto C
}
D: *_i32(a,uint32(l0)+52)=1
d:o= *_i32(a,uint32(b)+228)
if o!=0{goto E
}
F:cn= *_i32(a,uint32(b)+220)
am=l0+16
z=l0+20
co=Fn18926(m,cn,am,z)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
if co==0{goto G
}
cq= *_i32(a,uint32(b)+240)
an=l0+24
ao=l0+28
cr=Fn18926(m,cq,an,ao)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
if cr==0{goto H
}
ct=Fn18927(m,V,b+196,l0+32,l0+36)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
if ct==0{goto I
}
cv= *_i32(a,uint32(b)+244)
cw=Fn18926(m,cv,l0+40,l0+44)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
if cw==0{goto J
}
ap= *_i32(a,uint32(b)+252)
if ap==0{goto f
}
cy=Fn18895(m,ap,l0+48)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
if cy!=0{goto f
}
f=0
c:m.G0=b+256
return f
e:S=0
T=S
U=j
V=j
W=j
X=S
goto y
x:bw=int32(*_u8(a,uint32(c)+1))
if bw!=115{e=d
goto b
}
bx=int32(*_u8(a,uint32(c)+2))
if bx!=101{e=d
goto b
}
by=int32(*_u8(a,uint32(c)+3))
if by!=45{e=d
goto b
}
bz=int32(*_u8(a,uint32(c)+4))
switch bz-108{case 0:goto K
default:e=d
goto b
case 7:goto L
}
w:bl=int32(*_u8(a,uint32(c)+1))
switch bl-97{case 0:goto M
default:e=d
goto b
case 4:goto N
}
v:bg=int32(*_u8(a,uint32(c)+1))
if bg!=0{e=d
goto b
}
bh= *_i32(a,uint32(b)+236)
if bh!=0{goto O
}
*_i32(a,uint32(b)+236)=g
e=d
goto b
u:bb=Fn37990(m,8594314,c+1)
a=m.M
if bb!=0{e=d
goto b
}
bc= *_i32(a,uint32(b)+232)
if bc!=0{goto P
}
*_i32(a,uint32(b)+232)=g
e=d
goto b
t:a0=int32(*_u8(a,uint32(c)+1))
switch a0-97{case 0:goto Q
default:e=d
goto b
case 14:goto R
}
s:aT=int32(*_u8(a,uint32(c)+1))
if aT!=101{e=d
goto b
}
aU=int32(*_u8(a,uint32(c)+2))
if aU!=121{e=d
goto b
}
aV=int32(*_u8(a,uint32(c)+3))
if aV!=0{e=d
goto b
}
aW= *_i32(a,uint32(b)+220)
if aW!=0{goto S
}
*_i32(a,uint32(b)+220)=g
e=d
goto b
r:aP=Fn37990(m,8706198,c+1)
a=m.M
if aP!=0{e=d
goto b
}
if 5<=d{goto T
}
*_i32(a,uint32(b+196+d<<2))=g
G=d+1
*_i32(a,uint32(b)+216)=G
e=G
goto b
q:aK=Fn37990(m,8464904,c+1)
a=m.M
if aK!=0{e=d
goto b
}
aL= *_i32(a,uint32(b)+192)
if aL!=0{goto U
}
*_i32(a,uint32(b)+192)=g
e=d
goto b
p:aF=Fn37990(m,8667469,c+1)
a=m.M
if aF!=0{e=d
goto b
}
aG= *_i32(a,uint32(b)+188)
if aG==0{*_i32(a,uint32(b)+188)=g
e=d
goto b
}
Fn17928(m)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
Fn17929(m,9111962,71,8673426)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
*_i32(a,uint32(b))=c
Fn17930(m,57,252,9040380,b)
a=m.M
aJ=m.ExcPending
if aJ==0{f=0
goto c
}
a:return 0
U:Fn17928(m)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
Fn17929(m,9111962,82,8673426)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
*_i32(a,uint32(b)+16)=c
Fn17930(m,57,252,9040380,b+16)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
f=0
goto c
T:Fn17928(m)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
Fn17929(m,9111962,93,8673426)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
*_i32(a,uint32(b)+36)=5
*_i32(a,uint32(b)+32)=c
Fn17930(m,57,126,8590149,b+32)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
f=0
goto c
S:Fn17928(m)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
Fn17929(m,9111962,127,8673426)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
*_i32(a,uint32(b)+48)=c
Fn17930(m,57,252,9040380,b+48)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
f=0
goto c
R:J=int32(*_u8(a,uint32(c)+2))
if J!=100{goto V
}
K=int32(*_u8(a,uint32(c)+3))
if K!=101{goto W
}
a6=int32(*_u8(a,uint32(c)+4))
q=a6
g:if q!=0{e=d
goto b
}
a7= *_i32(a,uint32(b)+228)
if a7!=0{goto X
}
*_i32(a,uint32(b)+228)=g
e=d
goto b
Q:H=int32(*_u8(a,uint32(c)+2))
if H!=99{goto Y
}
a1=int32(*_u8(a,uint32(c)+3))
I=a1
Z:if I!=0{e=d
goto b
}
a2= *_i32(a,uint32(b)+224)
if a2!=0{goto aa
}
*_i32(a,uint32(b)+224)=g
e=d
goto b
Y:I=99-H
goto Z
aa:Fn17928(m)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
Fn17929(m,9111962,144,8673426)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
*_i32(a,uint32(b)+64)=c
Fn17930(m,57,252,9040380,b- -64)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
f=0
goto c
V:q=100-J
goto g
W:q=101-K
goto g
X:Fn17928(m)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
Fn17929(m,9111962,155,8673426)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
*_i32(a,uint32(b)+80)=c
Fn17930(m,57,252,9040380,b+80)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
f=0
goto c
P:Fn17928(m)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
Fn17929(m,9111962,167,8673426)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
*_i32(a,uint32(b)+96)=c
Fn17930(m,57,252,9040380,b+96)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
f=0
goto c
O:Fn17928(m)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
Fn17929(m,9111962,180,8673426)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
*_i32(a,uint32(b)+112)=c
Fn17930(m,57,252,9040380,b+112)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
f=0
goto c
N:O=int32(*_u8(a,uint32(c)+2))
if O!=101{goto ab
}
P=int32(*_u8(a,uint32(c)+3))
if P!=100{goto ac
}
br=int32(*_u8(a,uint32(c)+4))
s=br
h:if s!=0{e=d
goto b
}
bs= *_i32(a,uint32(b)+244)
if bs!=0{goto ad
}
*_i32(a,uint32(b)+244)=g
e=d
goto b
M:L=int32(*_u8(a,uint32(c)+2))
if L!=108{goto ae
}
N=int32(*_u8(a,uint32(c)+3))
if N!=116{goto af
}
bm=int32(*_u8(a,uint32(c)+4))
r=bm
i:if r!=0{e=d
goto b
}
bn= *_i32(a,uint32(b)+240)
if bn!=0{goto ag
}
*_i32(a,uint32(b)+240)=g
e=d
goto b
ae:r=108-L
goto i
af:r=116-N
goto i
ag:Fn17928(m)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
Fn17929(m,9111962,195,8673426)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
*_i32(a,uint32(b)+128)=c
Fn17930(m,57,252,9040380,b+128)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
f=0
goto c
ab:s=101-O
goto h
ac:s=100-P
goto h
ad:Fn17928(m)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
Fn17929(m,9111962,206,8673426)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
*_i32(a,uint32(b)+144)=c
Fn17930(m,57,252,9040380,b+144)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
f=0
goto c
L:bF=Fn37990(m,8643279,c+5)
a=m.M
if bF!=0{e=d
goto b
}
bG= *_i32(a,uint32(b)+248)
if bG!=0{goto ah
}
*_i32(a,uint32(b)+248)=g
e=d
goto b
K:bA=int32(*_u8(a,uint32(c)+5))
if bA!=0{e=d
goto b
}
bB= *_i32(a,uint32(b)+252)
if bB==0{*_i32(a,uint32(b)+252)=g
e=d
goto b
}
Fn17928(m)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
Fn17929(m,9111962,236,8673426)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
*_i32(a,uint32(b)+160)=c
Fn17930(m,57,252,9040380,b+160)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
f=0
goto c
ah:Fn17928(m)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
Fn17929(m,9111962,247,8673426)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
*_i32(a,uint32(b)+176)=c
Fn17930(m,57,252,9040380,b+176)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
f=0
goto c
z:Z=0
goto A
B:f=0
goto c
ai:bY= *_i32(a,uint32(i))
bZ= *_i32(a,uint32(bY))
b0=Fn18466(m,bZ,9324027)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
if b0!=0{goto d
}
b2= *_i32(a,uint32(i))
b3= *_i32(a,uint32(b2))
b4=Fn18466(m,b3,9324086)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
if b4!=0{goto d
}
Fn17928(m)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
Fn17929(m,9130889,407,8568139)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
u=0
Fn17930(m,57,151,u,u)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
f=u
goto c
C:bU= *_i32(a,uint32(i))
bV= *_i32(a,uint32(bU))
bW=Fn18466(m,bV,9376787)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
if bW==0{goto ai
}
goto D
aj:Fn17928(m)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
Fn17929(m,9130889,420,8568139)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
D=0
Fn17930(m,57,125,D,D)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
f=D
goto c
E:b9=Fn18929(m,o,b+184)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
if b9==0{goto ak
}
cb= *_i32(a,uint32(b)+184)
ab= *_i32(a,uint32(o)+12)
ac=0
if ab==ac{goto al
}
k=ac
am:cc=int32(*_i8(a,uint32(k)+uint32(_consts[87])))
cd=Fn18778(m,cc)
a=m.M
ce=int32(*_i8(a,uint32(cb+k)))
cf=Fn18778(m,ce)
a=m.M
ad=cd-cf
if ad!=0{w=ad
goto j
}
v=0
cg=int32(*_u8(a,uint32(k)+uint32(_consts[87])))
if cg==v{w=v
goto j
}
ae=k+1
if uint32(ae)<uint32(ab){k=ae
goto am
}
w=v
j:af=w
an:if af!=0{goto ao
}
al=0
ap: *_i32(a,uint32(l0)+4)=al
goto F
ak:f=0
goto c
al:af=0
goto an
ao:ch= *_i32(a,uint32(b)+184)
ag= *_i32(a,uint32(o)+12)
ah=0
if ag==ah{goto aq
}
l=ah
ar:ci=int32(*_i8(a,uint32(l)+uint32(_consts[88])))
cj=Fn18778(m,ci)
a=m.M
ck=int32(*_i8(a,uint32(ch+l)))
cl=Fn18778(m,ck)
a=m.M
ai=cj-cl
if ai!=0{y=ai
goto k
}
x=0
cm=int32(*_u8(a,uint32(l)+uint32(_consts[88])))
if cm==x{y=x
goto k
}
aj=l+1
if uint32(aj)<uint32(ag){l=aj
goto ar
}
y=x
k:ak=y
as:if ak!=0{goto aj
}
al=1
goto ap
aq:ak=0
goto as
G:f=0
goto c
H:f=0
goto c
I:f=0
goto c
J:f=0
goto c
f:aq= *_i32(a,uint32(b)+236)
if aq!=0{goto at
}
au:at= *_i32(a,uint32(b)+248)
if at==0{goto l
}
cC=Fn18895(m,at,l0+56)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
if cC!=0{goto l
}
f=0
goto c
at:p=0
*_i32(a,uint32(b)+180)=p
cA=Fn18895(m,aq,b+180)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
if cA==0{f=p
goto c
}
ar= *_i32(a,uint32(b)+180)
as=ar-8
if 24<uint32(as){f=p
goto c
}
if int32(1)<<(uint(as)%32)&16843009==0{f=p
goto c
}
*_i32(a,uint32(l0)+12)=ar
goto au
l:A= *_i32(a,uint32(i))
if A==0{goto m
}
au= *_i32(a,uint32(z))
if au==0{goto m
}
cE= *_i32(a,uint32(l0)+52)
if cE!=0{goto av
}
az=A
aA=au
aw:aB=0
cL= *_i32(a,uint32(am))
cM=Fn18462(m,az,cL,aA,aB)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
if cM==0{f=aB
goto c
}
m:f=1
goto c
av:av=0
aw= *_i32(a,uint32(an))
ax= *_i32(a,uint32(ao))
cF=m.G0
h=cF-80
m.G0=h
ay=1
if aw==av{C=ay
goto n
}
if ax==0{C=ay
goto n
}
n=h+32
*_i32(a,uint32(n)+16)= -1
*_i32(a,uint32(n)+12)=ax
*_i32(a,uint32(n)+8)=aw
*_i32(a,uint32(n)+4)=5
*_i32(a,uint32(n))=8773234
B=h+12
*_i32(a,uint32(B)+16)=0
aC=0
*_i64(a,uint32(B)+8)=aC
*_i64(a,uint32(B))=aC
cG= *_i32(a,uint32(h)+28)
*_i32(a,uint32(h)+68)=cG
cR= *_i64(a,uint32(h)+20)
*_i64(a,uint32(h)+60)=cR
cS= *_i64(a,uint32(h)+12)
*_i64(a,uint32(h)+52)=cS
cH=Fn18465(m,A,h+32)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
C=base.B2i32(0<cH)
n:m.G0=h+80
if C==0{f=av
goto c
}
cJ= *_i32(a,uint32(z))
cK= *_i32(a,uint32(i))
az=cK
aA=cJ
goto aw
}
func Fn23378(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var aG,bk,bl,bm,bn,N,bo,aH,aR,bp,bq,as,aI,aJ,br,aK int64
var aS,bs,bt,bu,bv,bw int64
var eL,eM,eN,b,K,aT,bx,eO,eP,eQ,eR,eS,aU,eT,by,aV int32
var aW,eU,eV,bz,eW,bA,v,O,bB,at,e,bC,bD,bE,bF,eX int32
var bG,bH,eY,eZ,bI,bJ,e0,e1,e2,e3,bK,bL,e4,bM,e5,bN int32
var e6,bO,e7,bP,e8,e9,fa,fb,Y,Z,fc,bQ,bR,w,fd,bS int32
var aX,bT,bU,fe,ff,fg,fh,fi,fj,fk,fl,aa,au,fm,bV,ab int32
var bW,aY,fn,bX,P,aZ,bY,bZ,fo,b0,fp,b1,b2,x,aL,aM int32
var aN,y,Q,b3,av,f,b4,b5,b6,b7,fq,b8,b9,fr,fs,ca int32
var cb,ft,fu,fv,fw,cc,cd,fx,ce,fy,cf,fz,cg,fA,ch,fB int32
var fC,fD,fE,ac,ad,fF,ci,cj,z,aO,fG,aw,o,L,fH,a0 int32
var A,R,ck,ax,g,cl,cm,cn,co,fI,cp,cq,fJ,fK,cr,cs int32
var fL,fM,fN,fO,ct,cu,fP,cv,fQ,cw,fR,cx,fS,cy,fT,fU int32
var fV,fW,ae,af,fX,cz,cA,p,a1,cB,d,cC,cD,a2,a3,a4 int32
var cE,cF,cG,a5,cH,a6,fY,fZ,B,S,cI,ay,h,cJ,cK,cL int32
var cM,f0,cN,cO,f1,f2,cP,cQ,f3,f4,f5,f6,cR,cS,f7,cT int32
var f8,cU,f9,cV,ga,cW,gb,gc,gd,ge,ag,ah,gf,cX,cY,q int32
var gg,a7,az,cZ,gh,gi,c0,gj,gk,gl,gm,c1,gn,aP,c2,gp int32
var gq,gr,c3,gs,gt,gu,gv,gw,c4,gx,c5,gy,gz,gA,gB,gC int32
var gD,gE,gF,C,T,c6,aA,i,c7,c8,c9,da,gG,db,dc,gH int32
var gI,dd,de,gJ,gK,gL,gM,df,dg,gN,dh,gO,di,gP,dj,gQ int32
var dk,gR,gS,gT,gU,ai,aj,gV,dl,dm,D,a8,dn,a9,do,ba int32
var bb,E,U,dp,aB,j,dq,dr,ds,dt,gW,du,dv,gX,gY,dw int32
var dx,gZ,g0,g1,g2,dy,dz,g3,dA,g4,dB,g5,dC,g6,dD,g7 int32
var g8,g9,ha,ak,al,hb,dE,dF,r,bc,hc,dG,dH,I,dI,F int32
var V,dJ,aC,k,dK,dL,dM,dN,hd,dO,dP,he,hf,dQ,dR,hg int32
var hh,hi,hj,dS,dT,hk,dU,hl,dV,hm,dW,hn,dX,ho,hp,hq int32
var hr,am,an,hs,dY,dZ,s,ht,d0,d1,d2,d3,bd,d4,d5,be int32
var d6,d7,bf,aD,hu,bg,J,G,W,d8,aE,l,d9,ea,eb,ec int32
var hv,ed,ee,hw,hx,ef,eg,hy,hz,hA,hB,eh,ei,hC,ej,hD int32
var ek,hE,el,hF,em,hG,hH,hI,hJ,ao,ap,hK,en,eo,t,hL int32
var aQ,ep,hM,eq,er,hN,hO,hP,hQ,bh,hR,bi,hS,hT,hU,hV int32
var hW,hX,hY,hZ,h0,h1,H,X,es,aF,n,et,eu,ev,ew,h2 int32
var ex,ey,h3,h4,ez,eA,h5,h6,h7,h8,eB,eC,h9,eD,ia,eE int32
var ib,eF,ic,eG,id,ie,ig,ih,aq,ar,ii,eH,eI,u,ij,ik int32
var eJ,eK,il,im,in,io,bj,ip,c int32
aG=0
eL=m.G0
eM=m.G4
if eL-eM<65536{goto G
}
eN=m.G0
b=eN-128
m.G0=b
K= -5
aT=int32(*_u8(a,uint32(l2)))
if aT!=91{goto H
}
gE= *_i32(a,uint32(l0))
gF=int32(*_u8(a,uint32(gE+l1)))
if gF&15!=11{goto I
}
C=b+124
T= *_i32(a,uint32(l0)+4)
if uint32(T)<=uint32(l1){goto J
}
aA= *_i32(a,uint32(l0))
i=aA+l1
c7=int32(*_u8(a,uint32(i)))
c8=int32(uint32(c7)>>4)
if uint32(c7)<=191{ai=c8
aj=1
goto m
}
switch c8-12{case 0:goto K
case 1:goto L
case 2:goto M
default:}
df=l1+8
if uint32(T)<=uint32(df){goto N
}
gN=int32(*_u8(a,uint32(i+1)))
if gN!=0{goto O
}
gO=int32(*_u8(a,uint32(i+2)))
if gO!=0{goto P
}
gP=int32(*_u8(a,uint32(i+3)))
if gP!=0{goto Q
}
gQ=int32(*_u8(a,uint32(i+4)))
if gQ!=0{goto R
}
gR=int32(*_u8(a,uint32(df+aA)))
gS=int32(*_u8(a,uint32(i+6)))
gT=int32(*_u8(a,uint32(i+5)))
gU=int32(*_u8(a,uint32(i+7)))
ai=gR|(gS<<16|gT<<24|gU<<8)
aj=9
m:bo=base.I64_extend_i32_u(aj)+(base.I64_extend_i32_u(ai)+base.I64_extend_i32_u(l1))
if uint64(base.I64_extend_i32_u(T))<uint64(bo){goto S
}
T:dl=ai
dm=aj
U: *_i32(a,uint32(C))=dl
D=dm
c:a8=int32(*_u8(a,uint32(l2)+1))
if 246<=uint32((a8-58)&255){goto V
}
if a8&255!=35{c=K
goto a
}
E=b+68
U= *_i32(a,uint32(l0)+4)
if uint32(U)<=uint32(l1){goto W
}
aB= *_i32(a,uint32(l0))
j=aB+l1
dq=int32(*_u8(a,uint32(j)))
dr=int32(uint32(dq)>>4)
if uint32(dq)<=191{ak=dr
al=1
goto n
}
switch dr-12{case 0:goto X
case 1:goto Y
case 2:goto Z
default:}
dy=l1+8
if uint32(U)<=uint32(dy){goto aa
}
g3=int32(*_u8(a,uint32(j+1)))
if g3!=0{goto ab
}
g4=int32(*_u8(a,uint32(j+2)))
if g4!=0{goto ac
}
g5=int32(*_u8(a,uint32(j+3)))
if g5!=0{goto ad
}
g6=int32(*_u8(a,uint32(j+4)))
if g6!=0{goto ae
}
g7=int32(*_u8(a,uint32(dy+aB)))
g8=int32(*_u8(a,uint32(j+6)))
g9=int32(*_u8(a,uint32(j+5)))
ha=int32(*_u8(a,uint32(j+7)))
ak=g7|(g8<<16|g9<<24|ha<<8)
al=9
n:bp=base.I64_extend_i32_u(al)+(base.I64_extend_i32_u(ak)+base.I64_extend_i32_u(l1))
if uint64(base.I64_extend_i32_u(U))<uint64(bp){goto af
}
ag:dE=ak
dF=al
ah: *_i32(a,uint32(E))=dE
r=dF
d:if r==0{as=aG
goto z
}
bc=l1+r
hc= *_i32(a,uint32(b)+68)
dG=bc+hc
if uint32(dG)<=uint32(bc){as=aG
goto z
}
dH=0
I=bc
ai:dI=dH+1
F=b+68
V= *_i32(a,uint32(l0)+4)
if uint32(V)<=uint32(I){goto aj
}
aC= *_i32(a,uint32(l0))
k=aC+I
dK=int32(*_u8(a,uint32(k)))
dL=int32(uint32(dK)>>4)
if uint32(dK)<=191{am=dL
an=1
goto o
}
switch dL-12{case 0:goto ak
case 1:goto al
case 2:goto am
default:}
dS=I+8
if uint32(V)<=uint32(dS){goto an
}
hk=int32(*_u8(a,uint32(k+1)))
if hk!=0{goto ao
}
hl=int32(*_u8(a,uint32(k+2)))
if hl!=0{goto ap
}
hm=int32(*_u8(a,uint32(k+3)))
if hm!=0{goto aq
}
hn=int32(*_u8(a,uint32(k+4)))
if hn!=0{goto ar
}
ho=int32(*_u8(a,uint32(dS+aC)))
hp=int32(*_u8(a,uint32(k+6)))
hq=int32(*_u8(a,uint32(k+5)))
hr=int32(*_u8(a,uint32(k+7)))
am=ho|(hp<<16|hq<<24|hr<<8)
an=9
o:bq=base.I64_extend_i32_u(an)+(base.I64_extend_i32_u(am)+base.I64_extend_i32_u(I))
if uint64(base.I64_extend_i32_u(V))<uint64(bq){goto as
}
at:dY=am
dZ=an
au: *_i32(a,uint32(F))=dY
s=dZ
e:if s==0{goto av
}
ht= *_i32(a,uint32(b)+68)
d0=ht+(I+s)
if uint32(d0)<uint32(dG){dH=dI
I=d0
goto ai
}
av:as=base.I64_extend_i32_u(dI)
z:d1=int32(*_u8(a,uint32(l2)+2))
if d1==45{goto aw
}
d6=d1
d7=2
br=as
ax:if d6&255!=93{c=K
goto a
}
bf=d7
aK=br
ay:aD=l1+D
hu= *_i32(a,uint32(b)+124)
bg=aD+hu
if uint32(bg)<=uint32(aD){bh=aD
bv=aK
goto A
}
if aK!=0{goto az
}
ep=aD
aA:hM=int32(*_u16(a,uint32(l0)+32))
eq=hM+1
*_u16(a,uint32(l0)+32)=uint16(eq)
if 999<uint32(eq&65535){goto aB
}
er=Fn23378(m,l0,ep,l2+bf+1,0)
a=m.M
hN=m.ExcPending
if hN!=0{goto b
}
hO=int32(*_u16(a,uint32(l0)+32))
hP=hO-1
*_u16(a,uint32(l0)+32)=uint16(hP)
hQ= *_i32(a,uint32(l0)+40)
if hQ!=0{bj=er
goto w
}
c=er
a:m.G0=b+128
return c
G:base.Wasm_trap_unreachable()
for{}
w:Fn23394(m,l0,l1)
a=m.M
ip=m.ExcPending
if ip!=0{goto b
}
c=bj
goto a
B:h1=int32(*_u8(a,uint32(d+au)))
if 12<uint32(h1&15){c=L
goto a
}
H=b+124
X= *_i32(a,uint32(l0)+4)
if uint32(X)<=uint32(d){goto aC
}
aF= *_i32(a,uint32(l0))
n=aF+d
et=int32(*_u8(a,uint32(n)))
eu=int32(uint32(et)>>4)
if uint32(et)<=191{aq=eu
ar=1
goto p
}
switch eu-12{case 0:goto aD
case 1:goto aE
case 2:goto aF
default:}
eB=d+8
if uint32(X)<=uint32(eB){goto aG
}
h9=int32(*_u8(a,uint32(n+1)))
if h9!=0{goto aH
}
ia=int32(*_u8(a,uint32(n+2)))
if ia!=0{goto aI
}
ib=int32(*_u8(a,uint32(n+3)))
if ib!=0{goto aJ
}
ic=int32(*_u8(a,uint32(n+4)))
if ic!=0{goto aK
}
id=int32(*_u8(a,uint32(eB+aF)))
ie=int32(*_u8(a,uint32(n+6)))
ig=int32(*_u8(a,uint32(n+5)))
ih=int32(*_u8(a,uint32(n+7)))
aq=id|(ie<<16|ig<<24|ih<<8)
ar=9
p:bw=base.I64_extend_i32_u(ar)+(base.I64_extend_i32_u(aq)+base.I64_extend_i32_u(d))
if uint64(base.I64_extend_i32_u(X))<uint64(bw){goto aL
}
aM:eH=aq
eI=ar
aN: *_i32(a,uint32(H))=eH
u=eI
f:if u==0{c=L
goto a
}
ij= *_i32(a,uint32(b)+124)
if uint32(aw)<uint32(ij+(u+d)){c=L
goto a
}
ik=int32(*_u16(a,uint32(l0)+32))
eJ=ik+1
*_u16(a,uint32(l0)+32)=uint16(eJ)
if 999<uint32(eJ&65535){goto aO
}
eK=Fn23378(m,l0,d,aa+aM,o)
a=m.M
il=m.ExcPending
if il!=0{goto b
}
im=int32(*_u16(a,uint32(l0)+32))
in=im-1
*_u16(a,uint32(l0)+32)=uint16(in)
io= *_i32(a,uint32(l0)+40)
if io==0{c=eK
goto a
}
bj=eK
goto w
H:if aT!=46{goto aP
}
aa=l2+1
au= *_i32(a,uint32(l0))
fm=int32(*_u8(a,uint32(au+l1)))
bV=int32(*_u8(a,uint32(l2)+1))
if bV!=34{goto aQ
}
bX=l2+2
P=1
aR:aZ=int32(*_u8(a,uint32(P+aa)))
if aZ!=92{goto aS
}
b0=P+1
fp=int32(*_u8(a,uint32(aa+b0)))
if fp!=0{goto aT
}
b1=P
aU:b2=b1
aV:P=b2+1
goto aR
aP:if aT!=0{c=K
goto a
}
bx=int32(*_u8(a,uint32(l0)+39))
if bx==0{goto l
}
eO=int32(*_u8(a,uint32(l0)+35))
if eO!=0{goto l
}
eP= *_i32(a,uint32(l0)+8)
if eP==0{goto aW
}
bA=bx
aX:v=b+124
O= *_i32(a,uint32(l0)+4)
if uint32(O)<=uint32(l1){goto aY
}
at= *_i32(a,uint32(l0))
e=at+l1
bC=int32(*_u8(a,uint32(e)))
bD=int32(uint32(bC)>>4)
if uint32(bC)<=191{Y=bD
Z=1
goto q
}
switch bD-12{case 0:goto aZ
case 1:goto a0
case 2:goto a1
default:}
bK=l1+8
if uint32(O)<=uint32(bK){goto a2
}
e4=int32(*_u8(a,uint32(e+1)))
if e4!=0{goto a3
}
e5=int32(*_u8(a,uint32(e+2)))
if e5!=0{goto a4
}
e6=int32(*_u8(a,uint32(e+3)))
if e6!=0{goto a5
}
e7=int32(*_u8(a,uint32(e+4)))
if e7!=0{goto a6
}
e8=int32(*_u8(a,uint32(bK+at)))
e9=int32(*_u8(a,uint32(e+6)))
fa=int32(*_u8(a,uint32(e+5)))
fb=int32(*_u8(a,uint32(e+7)))
Y=e8|(e9<<16|fa<<24|fb<<8)
Z=9
q:bk=base.I64_extend_i32_u(Z)+(base.I64_extend_i32_u(Y)+base.I64_extend_i32_u(l1))
if uint64(base.I64_extend_i32_u(O))<uint64(bk){goto a7
}
a8:bQ=Y
bR=Z
a9: *_i32(a,uint32(v))=bQ
w=bR
g:fd= *_i32(a,uint32(b)+124)
bS=w+fd
switch bA&255-1{case 0:goto ba
default:case 2:goto l
case 4:goto bb
}
fj= *_i32(a,uint32(l0)+52)
fk= *_i32(a,uint32(l0)+44)
Fn23389(m,l0,l1,bS,fj,fk)
a=m.M
fl=m.ExcPending
if fl!=0{goto b
}
l: *_i32(a,uint32(l0)+48)=l3
c=l1
goto a
aW:eQ= *_i32(a,uint32(l0)+44)
eR= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=0
eS= *_i32(a,uint32(l0)+16)
aU=100
eT= *_i32(a,uint32(l0)+4)
by=eQ+eT
if uint32(by)<=uint32(aU){goto bc
}
aV=by+aU
bd:aW=Fn22872(m,eS,base.I64_extend_i32_u(aV))
a=m.M
eU=m.ExcPending
if eU!=0{goto b
}
if aW==0{goto be
}
*_i32(a,uint32(l0)+8)=aV
*_i32(a,uint32(l0))=aW
bz= *_i32(a,uint32(l0)+4)
if bz!=0{goto bf
}
bg:eW=int32(*_u8(a,uint32(l0)+39))
bA=eW
goto aX
bc:aV=aU
goto bd
b:return 0
be:eV=1
*_u8(a,uint32(l0)+35)=uint8(eV)
goto l
bf:base.MemoryCopy(m,aW,eR,bz)
goto bg
aY:bB=0
*_i32(a,uint32(v))=bB
w=bB
goto g
a1:bI=l1+4
if uint32(O)<=uint32(bI){goto bh
}
e0=int32(*_u8(a,uint32(bI+at)))
e1=int32(*_u8(a,uint32(e+2)))
e2=int32(*_u8(a,uint32(e+1)))
e3=int32(*_u8(a,uint32(e+3)))
Y=e0|(e1<<16|e2<<24|e3<<8)
Z=5
goto q
a0:bG=l1+2
if uint32(O)<=uint32(bG){goto bi
}
eY=int32(*_u8(a,uint32(bG+at)))
eZ=int32(*_u8(a,uint32(e+1)))
Y=eY|eZ<<8
Z=3
goto q
aZ:bE=l1+1
if!(uint32(O)<=uint32(bE)){eX=int32(*_u8(a,uint32(bE+at)))
Y=eX
Z=2
goto q
}
bF=0
*_i32(a,uint32(v))=bF
w=bF
goto g
bi:bH=0
*_i32(a,uint32(v))=bH
w=bH
goto g
bh:bJ=0
*_i32(a,uint32(v))=bJ
w=bJ
goto g
a2:bL=0
*_i32(a,uint32(v))=bL
w=bL
goto g
a3:bM=0
*_i32(a,uint32(v))=bM
w=bM
goto g
a4:bN=0
*_i32(a,uint32(v))=bN
w=bN
goto g
a5:bO=0
*_i32(a,uint32(v))=bO
w=bO
goto g
a6:bP=0
*_i32(a,uint32(v))=bP
w=bP
goto g
a7:fc= *_i32(a,uint32(l0)+40)
if uint64(base.I64_extend_i32_u(O-fc))<uint64(bk){bQ=0
bR=0
goto a9
}
goto a8
bb:ff=int32(*_u8(a,uint32(l2-1)))
if ff!=93{goto bj
}
fg= *_i32(a,uint32(l0)+52)
fh= *_i32(a,uint32(l0)+44)
Fn23389(m,l0,l1,0,fg,fh)
a=m.M
fi=m.ExcPending
if fi!=0{goto b
}
goto l
ba:if l3!=0{goto bk
}
aX=l1
bl:if l3!=0{goto bm
}
bT=0
bn:bU=0
Fn23389(m,l0,aX,bS+bT,bU,bU)
a=m.M
fe=m.ExcPending
if fe!=0{goto b
}
*_i32(a,uint32(l0)+48)=l3
c=aX
goto a
bk:aX=l3
goto bl
bm:bT=l1-l3
goto bn
bj:c= -3
goto a
C:if fm&15!=12{c= -2
goto a
}
y=b+124
Q= *_i32(a,uint32(l0)+4)
if uint32(Q)<=uint32(l1){goto bo
}
av= *_i32(a,uint32(l0))
f=av+l1
b4=int32(*_u8(a,uint32(f)))
b5=int32(uint32(b4)>>4)
if uint32(b4)<=191{ac=b5
ad=1
goto r
}
switch b5-12{case 0:goto bp
case 1:goto bq
case 2:goto br
default:}
cc=l1+8
if uint32(Q)<=uint32(cc){goto bs
}
fx=int32(*_u8(a,uint32(f+1)))
if fx!=0{goto bt
}
fy=int32(*_u8(a,uint32(f+2)))
if fy!=0{goto bu
}
fz=int32(*_u8(a,uint32(f+3)))
if fz!=0{goto bv
}
fA=int32(*_u8(a,uint32(f+4)))
if fA!=0{goto bw
}
fB=int32(*_u8(a,uint32(cc+av)))
fC=int32(*_u8(a,uint32(f+6)))
fD=int32(*_u8(a,uint32(f+5)))
fE=int32(*_u8(a,uint32(f+7)))
ac=fB|(fC<<16|fD<<24|fE<<8)
ad=9
r:bl=base.I64_extend_i32_u(ad)+(base.I64_extend_i32_u(ac)+base.I64_extend_i32_u(l1))
if uint64(base.I64_extend_i32_u(Q))<uint64(bl){goto bx
}
by:ci=ac
cj=ad
bz: *_i32(a,uint32(y))=ci
z=cj
h:aO=z+l1
fG= *_i32(a,uint32(b)+124)
aw=aO+fG
if uint32(aO)<uint32(aw){goto bA
}
az=aO
bB:if uint32(aw)<uint32(az){goto bC
}
cZ=int32(*_u8(a,uint32(l0)+39))
if uint32(cZ)<3{c= -2
goto a
}
if cZ==5{goto bD
}
bE:N=0
*_i64(a,uint32(b)+24)=N
*_i64(a,uint32(b)+56)=N
*_i64(a,uint32(b)+48)=N
*_i64(a,uint32(b)+40)=N
*_i64(a,uint32(b)+32)=N
*_i64(a,uint32(b)+16)=N
*_i64(a,uint32(b)+8)=N
gi= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+24)=gi
if aN!=0{goto bF
}
c0=9
bG:Fn23391(m,b+8,c0,base.I64_extend_i32_u(x),0)
a=m.M
gj=m.ExcPending
if gj!=0{goto b
}
gk=int32(*_u8(a,uint32(l0)+35))
gl=int32(*_u8(a,uint32(b)+43))
gm=gk|gl
*_u8(a,uint32(l0)+35)=uint8(gm)
c1=Fn23392(m,l0,b+68,aa+aM)
a=m.M
gn=m.ExcPending
if gn!=0{goto b
}
if 4294967290<uint32(c1){goto s
}
aP= *_i32(a,uint32(b)+12)
c2=aP+x
gp= *_i32(a,uint32(b)+72)
gq=Fn23393(m,l0,c2+gp)
a=m.M
gr=m.ExcPending
if gr!=0{goto b
}
if gq==0{goto s
}
c3=0
gs= *_i32(a,uint32(b)+72)
Fn23389(m,l0,az,c3,c3,gs+c2)
a=m.M
gt=m.ExcPending
if gt!=0{goto b
}
gu=int32(*_u8(a,uint32(l0)+35))
if gu!=0{goto s
}
if aP!=0{goto bH
}
bI:c4=az+aP
if x!=0{goto bJ
}
bK:c5= *_i32(a,uint32(b)+72)
if c5!=0{goto bL
}
bM:gA= *_i32(a,uint32(l0)+40)
if gA==0{goto s
}
Fn23394(m,l0,l1)
a=m.M
gB=m.ExcPending
if gB!=0{goto b
}
s:Fn23377(m,b+68)
a=m.M
gC=m.ExcPending
if gC!=0{goto b
}
Fn23377(m,b+8)
a=m.M
gD=m.ExcPending
if gD!=0{goto b
}
c=c1
goto a
x:if ab==0{c=K
goto a
}
x=ab
aL=aa
aM=ab
aN=1
goto C
aQ:ab=0
bW=bV
bN:aY=bW&255
if aY==0{goto x
}
if aY==46{goto x
}
if aY==91{goto x
}
fn=int32(*_u8(a,uint32(ab+(l2+2))))
ab=ab+1
bW=fn
goto bN
aS:if aZ==0{c=K
goto a
}
if aZ!=34{b2=P
goto aV
}
bY=1
bZ=P-bY
fo=Fn37982(m,bX,92,bZ)
a=m.M
x=bZ
aL=bX
aM=P+bY
aN=base.B2i32(fo==0)
goto C
aT:b1=b0
goto aU
bo:b3=0
*_i32(a,uint32(y))=b3
z=b3
goto h
br:ca=l1+4
if uint32(Q)<=uint32(ca){goto bO
}
ft=int32(*_u8(a,uint32(ca+av)))
fu=int32(*_u8(a,uint32(f+2)))
fv=int32(*_u8(a,uint32(f+1)))
fw=int32(*_u8(a,uint32(f+3)))
ac=ft|(fu<<16|fv<<24|fw<<8)
ad=5
goto r
bq:b8=l1+2
if uint32(Q)<=uint32(b8){goto bP
}
fr=int32(*_u8(a,uint32(b8+av)))
fs=int32(*_u8(a,uint32(f+1)))
ac=fr|fs<<8
ad=3
goto r
bp:b6=l1+1
if!(uint32(Q)<=uint32(b6)){fq=int32(*_u8(a,uint32(b6+av)))
ac=fq
ad=2
goto r
}
b7=0
*_i32(a,uint32(y))=b7
z=b7
goto h
bP:b9=0
*_i32(a,uint32(y))=b9
z=b9
goto h
bO:cb=0
*_i32(a,uint32(y))=cb
z=cb
goto h
bs:cd=0
*_i32(a,uint32(y))=cd
z=cd
goto h
bt:ce=0
*_i32(a,uint32(y))=ce
z=ce
goto h
bu:cf=0
*_i32(a,uint32(y))=cf
z=cf
goto h
bv:cg=0
*_i32(a,uint32(y))=cg
z=cg
goto h
bw:ch=0
*_i32(a,uint32(y))=ch
z=ch
goto h
bx:fF= *_i32(a,uint32(l0)+40)
if uint64(base.I64_extend_i32_u(Q-fF))<uint64(bl){ci=0
cj=0
goto bz
}
goto by
bA:o=aO
bQ:L= -1
fH=int32(*_u8(a,uint32(o+au)))
a0=fH&15
if uint32(a0-11)<4294967292{c=L
goto a
}
A=b+124
R= *_i32(a,uint32(l0)+4)
if uint32(R)<=uint32(o){goto bR
}
ax= *_i32(a,uint32(l0))
g=ax+o
cl=int32(*_u8(a,uint32(g)))
cm=int32(uint32(cl)>>4)
if uint32(cl)<=191{ae=cm
af=1
goto t
}
switch cm-12{case 0:goto bS
case 1:goto bT
case 2:goto bU
default:}
ct=o+8
if uint32(R)<=uint32(ct){goto bV
}
fP=int32(*_u8(a,uint32(g+1)))
if fP!=0{goto bW
}
fQ=int32(*_u8(a,uint32(g+2)))
if fQ!=0{goto bX
}
fR=int32(*_u8(a,uint32(g+3)))
if fR!=0{goto bY
}
fS=int32(*_u8(a,uint32(g+4)))
if fS!=0{goto bZ
}
fT=int32(*_u8(a,uint32(ct+ax)))
fU=int32(*_u8(a,uint32(g+6)))
fV=int32(*_u8(a,uint32(g+5)))
fW=int32(*_u8(a,uint32(g+7)))
ae=fT|(fU<<16|fV<<24|fW<<8)
af=9
t:bm=base.I64_extend_i32_u(af)+(base.I64_extend_i32_u(ae)+base.I64_extend_i32_u(o))
if uint64(base.I64_extend_i32_u(R))<uint64(bm){goto b0
}
b1:cz=ae
cA=af
b2: *_i32(a,uint32(A))=cz
p=cA
i:if p==0{c=L
goto a
}
a1= *_i32(a,uint32(b)+124)
cB=o+p
d=a1+cB
if uint32(aw)<=uint32(d){c=L
goto a
}
cC=base.B2i32(a0==7)|base.B2i32(a0==10)
cD=au+cB
if aN==0{goto D
}
if cC==0{goto D
}
if x!=a1{goto y
}
a2=0
if x==a2{a6=a2
goto E
}
a3=aL
a4=cD
cE=x
b3:cF=int32(*_u8(a,uint32(a3)))
cG=int32(*_u8(a,uint32(a4)))
if cF==cG{goto b4
}
a6=cF-cG
E:if a6!=0{goto y
}
goto B
b5:az=a7
goto bB
bR:ck=0
*_i32(a,uint32(A))=ck
p=ck
goto i
bU:cr=o+4
if uint32(R)<=uint32(cr){goto b6
}
fL=int32(*_u8(a,uint32(cr+ax)))
fM=int32(*_u8(a,uint32(g+2)))
fN=int32(*_u8(a,uint32(g+1)))
fO=int32(*_u8(a,uint32(g+3)))
ae=fL|(fM<<16|fN<<24|fO<<8)
af=5
goto t
bT:cp=o+2
if uint32(R)<=uint32(cp){goto b7
}
fJ=int32(*_u8(a,uint32(cp+ax)))
fK=int32(*_u8(a,uint32(g+1)))
ae=fJ|fK<<8
af=3
goto t
bS:cn=o+1
if!(uint32(R)<=uint32(cn)){fI=int32(*_u8(a,uint32(cn+ax)))
ae=fI
af=2
goto t
}
co=0
*_i32(a,uint32(A))=co
p=co
goto i
b7:cq=0
*_i32(a,uint32(A))=cq
p=cq
goto i
b6:cs=0
*_i32(a,uint32(A))=cs
p=cs
goto i
bV:cu=0
*_i32(a,uint32(A))=cu
p=cu
goto i
bW:cv=0
*_i32(a,uint32(A))=cv
p=cv
goto i
bX:cw=0
*_i32(a,uint32(A))=cw
p=cw
goto i
bY:cx=0
*_i32(a,uint32(A))=cx
p=cx
goto i
bZ:cy=0
*_i32(a,uint32(A))=cy
p=cy
goto i
b0:fX= *_i32(a,uint32(l0)+40)
if uint64(base.I64_extend_i32_u(R-fX))<uint64(bm){cz=0
cA=0
goto b2
}
goto b1
y:fZ=int32(*_u8(a,uint32(d+au)))
if 12<uint32(fZ&15){c=L
goto a
}
B=b+124
S= *_i32(a,uint32(l0)+4)
if uint32(S)<=uint32(d){goto b8
}
ay= *_i32(a,uint32(l0))
h=ay+d
cJ=int32(*_u8(a,uint32(h)))
cK=int32(uint32(cJ)>>4)
if uint32(cJ)<=191{ag=cK
ah=1
goto u
}
switch cK-12{case 0:goto b9
case 1:goto ca
case 2:goto cb
default:}
cR=d+8
if uint32(S)<=uint32(cR){goto cc
}
f7=int32(*_u8(a,uint32(h+1)))
if f7!=0{goto cd
}
f8=int32(*_u8(a,uint32(h+2)))
if f8!=0{goto ce
}
f9=int32(*_u8(a,uint32(h+3)))
if f9!=0{goto cf
}
ga=int32(*_u8(a,uint32(h+4)))
if ga!=0{goto cg
}
gb=int32(*_u8(a,uint32(cR+ay)))
gc=int32(*_u8(a,uint32(h+6)))
gd=int32(*_u8(a,uint32(h+5)))
ge=int32(*_u8(a,uint32(h+7)))
ag=gb|(gc<<16|gd<<24|ge<<8)
ah=9
u:bn=base.I64_extend_i32_u(ah)+(base.I64_extend_i32_u(ag)+base.I64_extend_i32_u(d))
if uint64(base.I64_extend_i32_u(S))<uint64(bn){goto ch
}
ci:cX=ag
cY=ah
cj: *_i32(a,uint32(B))=cX
q=cY
j:if q==0{c=L
goto a
}
gg= *_i32(a,uint32(b)+124)
a7=gg+(q+d)
if uint32(a7)<uint32(aw){o=a7
goto bQ
}
goto b5
D:fY=Fn23390(m,aL,x,aN,cD,a1,cC)
a=m.M
if fY!=0{goto B
}
goto y
b4:a5=1
cH=cE-a5
if cH!=0{a3=a3+a5
a4=a4+a5
cE=cH
goto b3
}
a6=a2
goto E
b8:cI=0
*_i32(a,uint32(B))=cI
q=cI
goto j
cb:cP=d+4
if uint32(S)<=uint32(cP){goto ck
}
f3=int32(*_u8(a,uint32(cP+ay)))
f4=int32(*_u8(a,uint32(h+2)))
f5=int32(*_u8(a,uint32(h+1)))
f6=int32(*_u8(a,uint32(h+3)))
ag=f3|(f4<<16|f5<<24|f6<<8)
ah=5
goto u
ca:cN=d+2
if uint32(S)<=uint32(cN){goto cl
}
f1=int32(*_u8(a,uint32(cN+ay)))
f2=int32(*_u8(a,uint32(h+1)))
ag=f1|f2<<8
ah=3
goto u
b9:cL=d+1
if!(uint32(S)<=uint32(cL)){f0=int32(*_u8(a,uint32(cL+ay)))
ag=f0
ah=2
goto u
}
cM=0
*_i32(a,uint32(B))=cM
q=cM
goto j
cl:cO=0
*_i32(a,uint32(B))=cO
q=cO
goto j
ck:cQ=0
*_i32(a,uint32(B))=cQ
q=cQ
goto j
cc:cS=0
*_i32(a,uint32(B))=cS
q=cS
goto j
cd:cT=0
*_i32(a,uint32(B))=cT
q=cT
goto j
ce:cU=0
*_i32(a,uint32(B))=cU
q=cU
goto j
cf:cV=0
*_i32(a,uint32(B))=cV
q=cV
goto j
cg:cW=0
*_i32(a,uint32(B))=cW
q=cW
goto j
ch:gf= *_i32(a,uint32(l0)+40)
if uint64(base.I64_extend_i32_u(S-gf))<uint64(bn){cX=0
cY=0
goto cj
}
goto ci
bC:c= -1
goto a
bD:gh=Fn23072(m,9165650,aa+aM,24560544,91)
a=m.M
if gh!=0{c= -3
goto a
}
goto bE
bF:c0=10
goto bG
bH:gv= *_i32(a,uint32(l0))
gw= *_i32(a,uint32(b)+8)
base.MemoryCopy(m,gv+az,gw,aP)
goto bI
bJ:gx= *_i32(a,uint32(l0))
base.MemoryCopy(m,gx+c4,aL,x)
goto bK
bL:gy= *_i32(a,uint32(l0))
gz= *_i32(a,uint32(b)+68)
base.MemoryCopy(m,gy+c4+x,gz,c5)
goto bM
I:c= -2
goto a
J:c6=0
*_i32(a,uint32(C))=c6
D=c6
goto c
M:dd=l1+4
if uint32(T)<=uint32(dd){goto cm
}
gJ=int32(*_u8(a,uint32(dd+aA)))
gK=int32(*_u8(a,uint32(i+2)))
gL=int32(*_u8(a,uint32(i+1)))
gM=int32(*_u8(a,uint32(i+3)))
ai=gJ|(gK<<16|gL<<24|gM<<8)
aj=5
goto m
L:db=l1+2
if uint32(T)<=uint32(db){goto cn
}
gH=int32(*_u8(a,uint32(db+aA)))
gI=int32(*_u8(a,uint32(i+1)))
ai=gH|gI<<8
aj=3
goto m
K:c9=l1+1
if!(uint32(T)<=uint32(c9)){gG=int32(*_u8(a,uint32(c9+aA)))
ai=gG
aj=2
goto m
}
da=0
*_i32(a,uint32(C))=da
D=da
goto c
cn:dc=0
*_i32(a,uint32(C))=dc
D=dc
goto c
cm:de=0
*_i32(a,uint32(C))=de
D=de
goto c
N:dg=0
*_i32(a,uint32(C))=dg
D=dg
goto c
O:dh=0
*_i32(a,uint32(C))=dh
D=dh
goto c
P:di=0
*_i32(a,uint32(C))=di
D=di
goto c
Q:dj=0
*_i32(a,uint32(C))=dj
D=dj
goto c
R:dk=0
*_i32(a,uint32(C))=dk
D=dk
goto c
S:gV= *_i32(a,uint32(l0)+40)
if uint64(base.I64_extend_i32_u(T-gV))<uint64(bo){dl=0
dm=0
goto U
}
goto T
V:dn=a8
a9=1
aH=aG
co:if uint64(aH)<4294967295{goto cp
}
aR=aH
cq:do=1
ba=a9+do
bb=int32(*_u8(a,uint32(l2+a9+do)))
if 245<uint32((bb-58)&255){dn=bb
a9=ba
aH=aR
goto co
}
if uint32(ba)<2{c=K
goto a
}
if bb&255==93{bf=ba
aK=aR
goto ay
}
c=K
goto a
cp:aR=aH*10+base.I64_extend_i32_u(dn)&255-48
goto cq
W:dp=0
*_i32(a,uint32(E))=dp
r=dp
goto d
Z:dw=l1+4
if uint32(U)<=uint32(dw){goto cr
}
gZ=int32(*_u8(a,uint32(dw+aB)))
g0=int32(*_u8(a,uint32(j+2)))
g1=int32(*_u8(a,uint32(j+1)))
g2=int32(*_u8(a,uint32(j+3)))
ak=gZ|(g0<<16|g1<<24|g2<<8)
al=5
goto n
Y:du=l1+2
if uint32(U)<=uint32(du){goto cs
}
gX=int32(*_u8(a,uint32(du+aB)))
gY=int32(*_u8(a,uint32(j+1)))
ak=gX|gY<<8
al=3
goto n
X:ds=l1+1
if!(uint32(U)<=uint32(ds)){gW=int32(*_u8(a,uint32(ds+aB)))
ak=gW
al=2
goto n
}
dt=0
*_i32(a,uint32(E))=dt
r=dt
goto d
cs:dv=0
*_i32(a,uint32(E))=dv
r=dv
goto d
cr:dx=0
*_i32(a,uint32(E))=dx
r=dx
goto d
aa:dz=0
*_i32(a,uint32(E))=dz
r=dz
goto d
ab:dA=0
*_i32(a,uint32(E))=dA
r=dA
goto d
ac:dB=0
*_i32(a,uint32(E))=dB
r=dB
goto d
ad:dC=0
*_i32(a,uint32(E))=dC
r=dC
goto d
ae:dD=0
*_i32(a,uint32(E))=dD
r=dD
goto d
af:hb= *_i32(a,uint32(l0)+40)
if uint64(base.I64_extend_i32_u(U-hb))<uint64(bp){dE=0
dF=0
goto ah
}
goto ag
aj:dJ=0
*_i32(a,uint32(F))=dJ
s=dJ
goto e
am:dQ=I+4
if uint32(V)<=uint32(dQ){goto ct
}
hg=int32(*_u8(a,uint32(dQ+aC)))
hh=int32(*_u8(a,uint32(k+2)))
hi=int32(*_u8(a,uint32(k+1)))
hj=int32(*_u8(a,uint32(k+3)))
am=hg|(hh<<16|hi<<24|hj<<8)
an=5
goto o
al:dO=I+2
if uint32(V)<=uint32(dO){goto cu
}
he=int32(*_u8(a,uint32(dO+aC)))
hf=int32(*_u8(a,uint32(k+1)))
am=he|hf<<8
an=3
goto o
ak:dM=I+1
if!(uint32(V)<=uint32(dM)){hd=int32(*_u8(a,uint32(dM+aC)))
am=hd
an=2
goto o
}
dN=0
*_i32(a,uint32(F))=dN
s=dN
goto e
cu:dP=0
*_i32(a,uint32(F))=dP
s=dP
goto e
ct:dR=0
*_i32(a,uint32(F))=dR
s=dR
goto e
an:dT=0
*_i32(a,uint32(F))=dT
s=dT
goto e
ao:dU=0
*_i32(a,uint32(F))=dU
s=dU
goto e
ap:dV=0
*_i32(a,uint32(F))=dV
s=dV
goto e
aq:dW=0
*_i32(a,uint32(F))=dW
s=dW
goto e
ar:dX=0
*_i32(a,uint32(F))=dX
s=dX
goto e
as:hs= *_i32(a,uint32(l0)+40)
if uint64(base.I64_extend_i32_u(V-hs))<uint64(bq){dY=0
dZ=0
goto au
}
goto at
aw:d2=int32(*_u8(a,uint32(l2)+3))
if uint32((d2-58)&255)<246{c=K
goto a
}
d3=d2
bd=3
aI=aG
cv:if uint64(aI)<4294967295{goto cw
}
aJ=aI
cx:d4=1
d5=bd+d4
be=int32(*_u8(a,uint32(l2+bd+d4)))
if 245<uint32((be-58)&255){d3=be
bd=d5
aI=aJ
goto cv
}
if uint64(as)<uint64(aJ){goto cy
}
d6=be
d7=d5
br=as-aJ
goto ax
cw:aJ=aI*10+base.I64_extend_i32_u(d3)&255-48
goto cx
cy:c= -2
goto a
A:if uint32(bg)<uint32(bh){goto cz
}
if bv!=0{goto cA
}
hR=int32(*_u8(a,uint32(l0)+39))
if uint32(hR)<3{c= -2
goto a
}
bi=Fn23392(m,l0,b+68,l2+bf+1)
a=m.M
hS=m.ExcPending
if hS!=0{goto b
}
if 4294967290<uint32(bi){goto F
}
hT= *_i32(a,uint32(b)+72)
hU=Fn23393(m,l0,hT)
a=m.M
hV=m.ExcPending
if hV!=0{goto b
}
if hU==0{goto F
}
hW= *_i32(a,uint32(b)+68)
hX= *_i32(a,uint32(b)+72)
Fn23389(m,l0,bh,0,hW,hX)
a=m.M
hY=m.ExcPending
if hY!=0{goto b
}
F:Fn23377(m,b+68)
a=m.M
hZ=m.ExcPending
if hZ!=0{goto b
}
h0= *_i32(a,uint32(l0)+40)
if h0==0{c=bi
goto a
}
bj=bi
goto w
az:J=aD
aS=1-aK
cB:G=b+124
W= *_i32(a,uint32(l0)+4)
if uint32(W)<=uint32(J){goto cC
}
aE= *_i32(a,uint32(l0))
l=aE+J
d9=int32(*_u8(a,uint32(l)))
ea=int32(uint32(d9)>>4)
if uint32(d9)<=191{ao=ea
ap=1
goto v
}
switch ea-12{case 0:goto cD
case 1:goto cE
case 2:goto cF
default:}
eh=J+8
if uint32(W)<=uint32(eh){goto cG
}
hC=int32(*_u8(a,uint32(l+1)))
if hC!=0{goto cH
}
hD=int32(*_u8(a,uint32(l+2)))
if hD!=0{goto cI
}
hE=int32(*_u8(a,uint32(l+3)))
if hE!=0{goto cJ
}
hF=int32(*_u8(a,uint32(l+4)))
if hF!=0{goto cK
}
hG=int32(*_u8(a,uint32(eh+aE)))
hH=int32(*_u8(a,uint32(l+6)))
hI=int32(*_u8(a,uint32(l+5)))
hJ=int32(*_u8(a,uint32(l+7)))
ao=hG|(hH<<16|hI<<24|hJ<<8)
ap=9
v:bs=base.I64_extend_i32_u(ap)+(base.I64_extend_i32_u(ao)+base.I64_extend_i32_u(J))
if uint64(base.I64_extend_i32_u(W))<uint64(bs){goto cL
}
cM:en=ao
eo=ap
cN: *_i32(a,uint32(G))=en
t=eo
k:if t==0{goto cO
}
hL= *_i32(a,uint32(b)+124)
aQ=hL+(J+t)
if uint32(bg)<=uint32(aQ){goto cP
}
bt=1
bu=aS+bt
if bu!=bt{J=aQ
aS=bu
goto cB
}
ep=aQ
goto aA
cC:d8=0
*_i32(a,uint32(G))=d8
t=d8
goto k
cF:ef=J+4
if uint32(W)<=uint32(ef){goto cQ
}
hy=int32(*_u8(a,uint32(ef+aE)))
hz=int32(*_u8(a,uint32(l+2)))
hA=int32(*_u8(a,uint32(l+1)))
hB=int32(*_u8(a,uint32(l+3)))
ao=hy|(hz<<16|hA<<24|hB<<8)
ap=5
goto v
cE:ed=J+2
if uint32(W)<=uint32(ed){goto cR
}
hw=int32(*_u8(a,uint32(ed+aE)))
hx=int32(*_u8(a,uint32(l+1)))
ao=hw|hx<<8
ap=3
goto v
cD:eb=J+1
if!(uint32(W)<=uint32(eb)){hv=int32(*_u8(a,uint32(eb+aE)))
ao=hv
ap=2
goto v
}
ec=0
*_i32(a,uint32(G))=ec
t=ec
goto k
cR:ee=0
*_i32(a,uint32(G))=ee
t=ee
goto k
cQ:eg=0
*_i32(a,uint32(G))=eg
t=eg
goto k
cG:ei=0
*_i32(a,uint32(G))=ei
t=ei
goto k
cH:ej=0
*_i32(a,uint32(G))=ej
t=ej
goto k
cI:ek=0
*_i32(a,uint32(G))=ek
t=ek
goto k
cJ:el=0
*_i32(a,uint32(G))=el
t=el
goto k
cK:em=0
*_i32(a,uint32(G))=em
t=em
goto k
cL:hK= *_i32(a,uint32(l0)+40)
if uint64(base.I64_extend_i32_u(W-hK))<uint64(bs){en=0
eo=0
goto cN
}
goto cM
cO:c= -1
goto a
cP:bh=aQ
bv=0-aS
goto A
aB:c= -4
goto a
cz:c= -1
goto a
cA:c= -2
goto a
aC:es=0
*_i32(a,uint32(H))=es
u=es
goto f
aF:ez=d+4
if uint32(X)<=uint32(ez){goto cS
}
h5=int32(*_u8(a,uint32(ez+aF)))
h6=int32(*_u8(a,uint32(n+2)))
h7=int32(*_u8(a,uint32(n+1)))
h8=int32(*_u8(a,uint32(n+3)))
aq=h5|(h6<<16|h7<<24|h8<<8)
ar=5
goto p
aE:ex=d+2
if uint32(X)<=uint32(ex){goto cT
}
h3=int32(*_u8(a,uint32(ex+aF)))
h4=int32(*_u8(a,uint32(n+1)))
aq=h3|h4<<8
ar=3
goto p
aD:ev=d+1
if!(uint32(X)<=uint32(ev)){h2=int32(*_u8(a,uint32(ev+aF)))
aq=h2
ar=2
goto p
}
ew=0
*_i32(a,uint32(H))=ew
u=ew
goto f
cT:ey=0
*_i32(a,uint32(H))=ey
u=ey
goto f
cS:eA=0
*_i32(a,uint32(H))=eA
u=eA
goto f
aG:eC=0
*_i32(a,uint32(H))=eC
u=eC
goto f
aH:eD=0
*_i32(a,uint32(H))=eD
u=eD
goto f
aI:eE=0
*_i32(a,uint32(H))=eE
u=eE
goto f
aJ:eF=0
*_i32(a,uint32(H))=eF
u=eF
goto f
aK:eG=0
*_i32(a,uint32(H))=eG
u=eG
goto f
aL:ii= *_i32(a,uint32(l0)+40)
if uint64(base.I64_extend_i32_u(X-ii))<uint64(bw){eH=0
eI=0
goto aN
}
goto aM
aO:c= -4
goto a
}
func Fn23392(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b int64
var g,h,i,j,c,k,l,n,o,p,d,e,q,r,s,t int32
var u,v,w,f int32
b=0
*_i64(a,uint32(l1)+48)=b
*_i64(a,uint32(l1)+40)=b
*_i64(a,uint32(l1)+32)=b
*_i64(a,uint32(l1)+24)=b
*_i64(a,uint32(l1)+16)=b
*_i64(a,uint32(l1)+8)=b
*_i64(a,uint32(l1))=b
g= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l1)+16)=g
h=int32(*_u8(a,uint32(l2)))
if h==0{goto a
}
c=1
*_i32(a,uint32(l1)+4)=c
k=int32(*_u8(a,uint32(l2)))
l=int32(*_u8(a,uint32(l0)+39))
*_u8(a,uint32(l1)+39)=uint8(l)
n= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(l1)+44)=n
o= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(l1)+52)=o
p=int32(*_u16(a,uint32(l0)+32))
d=p+c
*_u16(a,uint32(l1)+32)=uint16(d)
*_i32(a,uint32(l1))=base.B2i32(k==46)+24567208
if uint32(d&65535)<=999{goto b
}
f= -4
c:return f
a:i= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(l1))=i
j= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(l1)+4)=j
return 0
b:e=0
q=Fn23378(m,l1,e,l2,e)
a=m.M
r=m.ExcPending
if r==0{s=int32(*_u16(a,uint32(l0)+32))
t=s-1
*_u16(a,uint32(l0)+32)=uint16(t)
u=int32(*_u8(a,uint32(l0)+35))
v=int32(*_u8(a,uint32(l1)+35))
w=u|v
*_u8(a,uint32(l0)+35)=uint8(w)
f=q
goto c
}
return 0
}
func Fn23723(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var ah,c,ai,f,d,C,b,a1,s,a2,a3,a4,a5,a6,a7,a8 int32
var a9,ba,bb,bc,bd,be,aj,ak,bf,u,t,bg,bh,n,o,bi int32
var bj,bk,Q,bl,al,am,an,ao,ap,bm,aq,ar,as,at,au,bn int32
var p,g,av,bo,bp,bq,br,v,aw,ax,R,bs,bt,bu,bv,w int32
var ay,S,bw,bx,by,bz,x,bA,az,bB,bC,bD,bE,y,aA,aB int32
var T,bF,bG,bH,bI,z,U,bJ,V,bK,bL,bM,bN,W,D,X int32
var Y,bO,bP,bQ,bR,E,bS,bT,Z,F,bU,aC,aa,bV,bW,bX int32
var bY,G,bZ,b0,e,q,H,b1,b2,aD,b3,b4,b5,I,J,b6 int32
var b7,i,aE,b8,b9,ca,cb,A,aF,K,cc,ab,cd,ce,aG,aH int32
var cf,cg,ch,ci,B,aI,ac,ad,cj,aJ,ck,cl,cm,L,aK,cn int32
var N,co,ae,r,aL,aM,j,aN,aO,cp,aP,aQ,aR,cq,aS,aT int32
var aU,h,k,cr,cs,ct,af,cu,cv,l,ag,cw,aV,cx,cy,cz int32
var O,aW,aX,aY,P,cA,cB,cC,cD,cE,aZ int32
var a0 int64
_,_,_,_,_,_,_,_,_,_,_,_,_=bd,bp,bt,bx,bC,bG,bP,bW,b3,b9,cg,ck,cx
ah=0
c= *_i32(a,uint32(l0))
ai= *_i32(a,uint32(c)+64)
f=ai-1
*_i32(a,uint32(c)+64)=f
d= *_i32(a,uint32(l0)+4)
C=int32(*_u8(a,uint32(d)+16))
b= *_i32(a,uint32(l0)+8)
if l1==2{goto n
}
o:if l2<=0{t=ah
goto h
}
s= *_i32(a,uint32(b)+108)
if C==90{goto p
}
bc= *_i32(a,uint32(b)+112)
if bc<=s{goto q
}
aj=1
*_i32(a,uint32(b)+108)=s+aj
ak=0
bf= *_i32(a,uint32(b)+104)
u=s*20+bf
*_i32(a,uint32(u)+16)=ak
*_i32(a,uint32(u)+12)=aj
*_i32(a,uint32(u)+8)=f
*_i32(a,uint32(u)+4)=l2
*_i32(a,uint32(u))=61
t=ak
h:if l1!=1{n=t
goto f
}
bg= *_i32(a,uint32(d)+88)
if bg!=0{n=t
goto f
}
Fn23720(m,l0,0)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
n=t
f:o= *_i32(a,uint32(b)+108)
if l2==0{goto d
}
bi=int32(*_u8(a,uint32(d)+17))
bj=int32(*_u8(a,uint32(d)+18))
if bi!=bj{goto d
}
bk=int32(*_u8(a,uint32(d)+16))
if bk!=90{goto d
}
Q=int32(*_u8(a,uint32(c)+19))
if Q==0{goto r
}
am=Q-1
*_u8(a,uint32(c)+19)=uint8(am)
an=c+136
ao=am&255
ap= *_i32(a,uint32(an+ao<<2))
if ao!=0{goto s
}
bm= *_i32(a,uint32(c)+48)
aq=bm
ar=ap
t:as=aq+1
*_i32(a,uint32(c)+48)=as
p=as
g=ar
u:if l1==2{goto v
}
bA= *_i32(a,uint32(l0)+28)
if bA==0{goto g
}
az= *_i32(a,uint32(l0)+48)
bB= *_i32(a,uint32(b)+112)
if bB<=o{goto w
}
*_i32(a,uint32(b)+108)=o+1
bE= *_i32(a,uint32(b)+104)
y=bE+o*20
aA=0
*_i32(a,uint32(y)+16)=aA
*_i32(a,uint32(y)+12)=aA
*_i32(a,uint32(y)+8)=g
*_i32(a,uint32(y)+4)=az
*_i32(a,uint32(y))=137
x:aB= *_i32(a,uint32(l0)+28)
T= *_i32(a,uint32(b)+108)
bF= *_i32(a,uint32(b)+112)
if bF<=T{goto y
}
*_i32(a,uint32(b)+108)=T+1
bI= *_i32(a,uint32(b)+104)
z=bI+T*20
*_i32(a,uint32(z)+16)=0
*_i32(a,uint32(z)+12)=g
*_i32(a,uint32(z)+8)=f
*_i32(a,uint32(z)+4)=aB
*_i32(a,uint32(z))=58
g:if g==0{goto i
}
U=int32(*_u8(a,uint32(c)+19))
if 7<uint32(U){goto i
}
bJ=U+1
*_u8(a,uint32(c)+19)=uint8(bJ)
*_i32(a,uint32(c+U<<2)+136)=g
i:if p==0{goto d
}
V=int32(*_u8(a,uint32(c)+19))
if 7<uint32(V){goto d
}
bK=V+1
*_u8(a,uint32(c)+19)=uint8(bK)
*_i32(a,uint32(c+V<<2)+136)=p
d:switch l1-1{case 0:goto z
case 1:goto A
default:}
Z= *_i32(a,uint32(l0)+52)
F= *_i32(a,uint32(l0)+48)
bU= *_i32(a,uint32(d)+88)
if bU!=0{goto B
}
bZ= *_i32(a,uint32(l0)+20)
Fn23768(m,l0,d,F,0,bZ)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
e=F
q=Z
b:H= *_i32(a,uint32(b)+108)
b1= *_i32(a,uint32(l0)+24)
if l1!=b1{i=H
goto j
}
b2= *_i32(a,uint32(b)+112)
if b2<=H{goto C
}
*_i32(a,uint32(b)+108)=H+1
b5= *_i32(a,uint32(b)+104)
I=b5+H*20
*_i32(a,uint32(I)+16)=0
*_i64(a,uint32(I)+8)=0
*_i32(a,uint32(I)+4)=e
*_i32(a,uint32(I))=132
D:J= *_i32(a,uint32(b)+108)
if J<=0{i=J
goto j
}
b6= *_i32(a,uint32(b)+104)
b7=2
*_u16(a,uint32(b6+J*20-18))=uint16(b7)
i=J
j:if l3!=0{goto E
}
aG=i+1
aH=aG+base.B2i32(C!=77)
cf= *_i32(a,uint32(b)+112)
if cf<=i{goto F
}
*_i32(a,uint32(b)+108)=aG
ci= *_i32(a,uint32(b)+104)
B=ci+i*20
aI=0
*_i32(a,uint32(B)+16)=aI
*_i32(a,uint32(B)+12)=aI
*_i32(a,uint32(B)+8)=aH
*_i32(a,uint32(B)+4)=e
*_i32(a,uint32(B))=40
G:ac=0
if C==77{l=ac
goto c
}
ad= *_i32(a,uint32(b)+108)
cj= *_i32(a,uint32(b)+112)
if cj<=ad{goto H
}
*_i32(a,uint32(b)+108)=ad+1
cm= *_i32(a,uint32(b)+104)
L=cm+ad*20
aK=0
*_i32(a,uint32(L)+16)=aK
*_i32(a,uint32(L)+12)=aK
*_i32(a,uint32(L)+8)=f
*_i64(a,uint32(L))=9
r=ac
k:aL= *_i32(a,uint32(d)+12)
if aL==0{goto I
}
j= *_i32(a,uint32(aL))
switch j{case 0:h=j
k=j
goto e
case 1:goto J
default:}
aS= *_i32(a,uint32(c)+32)
if j<=aS{goto K
}
aU= *_i32(a,uint32(c)+48)
*_i32(a,uint32(c)+48)=aU+j
h=aU+1
k=j
e:Fn23767(m,l0,e,h)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
cs= *_i32(a,uint32(d)+12)
Fn23722(m,c,cs,h,q,o)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
if k==1{goto L
}
cv= *_i32(a,uint32(c)+32)
if k<=cv{l=r
goto c
}
*_i32(a,uint32(c)+36)=h
*_i32(a,uint32(c)+32)=k
l=r
c:if n==0{goto l
}
ag= *_i32(a,uint32(b)+108)
cw= *_i32(a,uint32(b)+112)
if cw<=ag{goto M
}
*_i32(a,uint32(b)+108)=ag+1
cz= *_i32(a,uint32(b)+104)
O=cz+ag*20
aW=0
*_i32(a,uint32(O)+16)=aW
*_i32(a,uint32(O)+12)=aW
*_i32(a,uint32(O)+8)=n
*_i64(a,uint32(O))=9
l:aX=0
aY=aX-ai
P= *_i32(a,uint32(b)+12)
cA= *_i32(a,uint32(P)+64)
cB= *_i32(a,uint32(P)+68)
if cA+cB<aX{goto N
}
cD= *_i32(a,uint32(P)+72)
cE= *_i32(a,uint32(b)+108)
*_i32(a,uint32(cD+aY<<2))=cE
aZ=l
O:return aZ
n:a1=int32(*_u8(a,uint32(d)+17))
if a1==91{aZ=ah
goto O
}
goto o
p:if l1==2{goto P
}
a9= *_i32(a,uint32(l0)+48)
ba= *_i32(a,uint32(l0)+40)
Fn23724(m,l0,55,a9,l2,ba,f)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
t=s
goto h
P:a2=int32(*_u8(a,uint32(d)+17))
if a2==87{goto Q
}
a6= *_i32(a,uint32(l0)+32)
a7= *_i32(a,uint32(l0)+40)
Fn23724(m,l0,58,a6,l2,a7,f)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
n=s
goto f
Q:a3= *_i32(a,uint32(l0)+40)
a4= *_i32(a,uint32(l0)+32)
Fn23724(m,l0,56,a3,l2,a4,f)
a=m.M
a5=m.ExcPending
if a5==0{n=s
goto f
}
a:return 0
q:bd=Fn23055(m,b,61,l2,f,1)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
t=0
goto h
s:at=2
au=Q-at
*_u8(a,uint32(c)+19)=uint8(au)
bn= *_i32(a,uint32(an+au&255<<(uint(at)%32)))
p=bn
g=ap
goto u
r:bl= *_i32(a,uint32(c)+48)
al=bl+1
aq=al
ar=al
goto t
v:av= *_i32(a,uint32(l0)+32)
bo= *_i32(a,uint32(b)+112)
if bo<=o{goto R
}
*_i32(a,uint32(b)+108)=o+1
br= *_i32(a,uint32(b)+104)
v=br+o*20
aw=0
*_i32(a,uint32(v)+16)=aw
*_i32(a,uint32(v)+12)=aw
*_i32(a,uint32(v)+8)=g
*_i32(a,uint32(v)+4)=av
*_i32(a,uint32(v))=137
S:ax= *_i32(a,uint32(l0)+48)
R= *_i32(a,uint32(b)+108)
bs= *_i32(a,uint32(b)+112)
if bs<=R{goto T
}
*_i32(a,uint32(b)+108)=R+1
bv= *_i32(a,uint32(b)+104)
w=bv+R*20
ay=0
*_i32(a,uint32(w)+16)=ay
*_i32(a,uint32(w)+12)=ay
*_i32(a,uint32(w)+8)=p
*_i32(a,uint32(w)+4)=ax
*_i32(a,uint32(w))=137
U:S= *_i32(a,uint32(b)+108)
bw= *_i32(a,uint32(b)+112)
if bw<=S{goto V
}
*_i32(a,uint32(b)+108)=S+1
bz= *_i32(a,uint32(b)+104)
x=bz+S*20
*_i32(a,uint32(x)+16)=0
*_i32(a,uint32(x)+12)=g
*_i32(a,uint32(x)+8)=f
*_i32(a,uint32(x)+4)=p
*_i32(a,uint32(x))=58
goto g
R:bp=Fn23055(m,b,137,av,g,0)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
goto S
T:bt=Fn23055(m,b,137,ax,p,0)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
goto U
V:bx=Fn23055(m,b,58,p,f,g)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
goto g
w:bC=Fn23055(m,b,137,az,g,0)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
goto x
y:bG=Fn23055(m,b,58,aB,f,g)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
goto g
A:W= *_i32(a,uint32(l0)+36)
D= *_i32(a,uint32(l0)+32)
X= *_i32(a,uint32(d)+88)
if X!=0{goto W
}
bS= *_i32(a,uint32(l0)+20)
Fn23768(m,l0,d,D,1,bS)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
e=D
q=W
goto b
z:bL= *_i32(a,uint32(l0)+44)
bM= *_i32(a,uint32(l0)+40)
Fn23721(m,l0)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
e=bM
q=bL
goto b
W:Y= *_i32(a,uint32(b)+108)
bO= *_i32(a,uint32(b)+112)
if!(bO<=Y){*_i32(a,uint32(b)+108)=Y+1
bR= *_i32(a,uint32(b)+104)
E=bR+Y*20
*_i32(a,uint32(E)+16)=0
*_i64(a,uint32(E)+8)=1
*_i32(a,uint32(E)+4)=X
*_i32(a,uint32(E))=88
e=D
q=W
goto b
}
bP=Fn23055(m,b,88,X,1,0)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
e=D
q=W
goto b
B:aC= *_i32(a,uint32(d)+92)
aa= *_i32(a,uint32(b)+108)
bV= *_i32(a,uint32(b)+112)
if!(bV<=aa){*_i32(a,uint32(b)+108)=aa+1
bY= *_i32(a,uint32(b)+104)
G=bY+aa*20
*_i32(a,uint32(G)+16)=0
*_i64(a,uint32(G)+8)=1
*_i32(a,uint32(G)+4)=aC
*_i32(a,uint32(G))=88
e=F
q=Z
goto b
}
bW=Fn23055(m,b,88,aC,1,0)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
e=F
q=Z
goto b
C:aD=0
b3=Fn23055(m,b,132,e,aD,aD)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
goto D
m:if C==77{l=ae
goto c
}
r=ae
goto k
X: *_i32(a,uint32(b)+108)=K+1
cn= *_i32(a,uint32(b)+104)
N=cn+K*20
a0=0
*_i64(a,uint32(N)+1)=a0
co=9
*_u8(a,uint32(N))=uint8(co)
*_i64(a,uint32(N)+9)=a0
*_i32(a,uint32(N)+16)=0
ae=K
goto m
E:aE=i+2
b8= *_i32(a,uint32(b)+112)
if b8<=i{goto Y
}
*_i32(a,uint32(b)+108)=i+1
cb= *_i32(a,uint32(b)+104)
A=cb+i*20
aF=0
*_i32(a,uint32(A)+16)=aF
*_i32(a,uint32(A)+12)=aF
*_i32(a,uint32(A)+8)=aE
*_i32(a,uint32(A)+4)=e
*_i32(a,uint32(A))=40
Z:K= *_i32(a,uint32(b)+108)
cc= *_i32(a,uint32(b)+112)
if K<cc{goto X
}
ab=0
cd=Fn23055(m,b,9,ab,ab,ab)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
ae=cd
goto m
Y:b9=Fn23055(m,b,40,e,aE,0)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
goto Z
F:cg=Fn23055(m,b,40,e,aH,0)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
goto G
H:aJ=0
ck=Fn23055(m,b,9,aJ,f,aJ)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
r=ac
goto k
I:aM=0
h=aM
k=aM
goto e
J:aN=int32(*_u8(a,uint32(c)+19))
if aN!=0{aQ=1
aR=aN-aQ
*_u8(a,uint32(c)+19)=uint8(aR)
cq= *_i32(a,uint32(c+aR&255<<2)+136)
h=cq
k=aQ
goto e
}
aO=1
cp= *_i32(a,uint32(c)+48)
aP=cp+aO
*_i32(a,uint32(c)+48)=aP
h=aP
k=aO
goto e
K: *_i32(a,uint32(c)+32)=aS-j
aT= *_i32(a,uint32(c)+36)
*_i32(a,uint32(c)+36)=aT+j
h=aT
k=j
goto e
L:if h==0{l=r
goto c
}
af=int32(*_u8(a,uint32(c)+19))
if 7<uint32(af){l=r
goto c
}
cu=af+1
*_u8(a,uint32(c)+19)=uint8(cu)
*_i32(a,uint32(c+af<<2)+136)=h
l=r
goto c
M:aV=0
cx=Fn23055(m,b,9,aV,n,aV)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
goto l
N:Fn23618(m,P,b,aY)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
return l
}
func Fn24937(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ca,c,g,cb,aD,cc,K,L,cd,aE,N,aF,aG,O,ce,P int32
var Q,aH,t,cf,aI,cg,aJ,R,ch,ci,cj,ck,k,cl,aK,cm int32
var cn,aL,co,cp,aM,cq,cr,cs,aN,ct,e,cu,aO,aP,l,cv int32
var aQ,cw,S,n,aR,aS,cx,aT,cy,cz,cA,o,cB,aU,cC,cD int32
var aV,cE,cF,aW,cG,aX,p,d,cH,f,T,U,aY,V,W,X int32
var Y,aZ,cI,cJ,cK,a0,Z,aa,z,a1,ab,ac,ad,cL,cM,cN int32
var A,cO,cP,ae,a2,af,ag,ah,ai,a3,cQ,cR,cS,a4,aj,ak int32
var B,a5,al,am,an,cT,cU,cV,C,cW,cX,ao,a6,ap,aq,ar int32
var as,a7,cY,cZ,c0,a8,at,au,D,a9,av,aw,ax,c1,c2,c3 int32
var E,c4,c5,ba,j,q,c6,bb,bc,F,c7,bd,be,bf,r,bg int32
var u,bh,v,c8,ay,bi,c9,bj,da,bk,bl,db,dc,dd,bm,bn int32
var bo,de,bp,df,dg,bq,dh,di,br,bs,dj,s,dk,bt,dl,bu int32
var dm,dn,do,i,h,G,dp,dq,bv,dr,ds,bw,dt,du,dv,bx int32
var dw,dx,dy,dz,dA,by,dB,bz,bA,dC,dD,bB,dE,bC,bD,dF int32
var dG,bE,dH,bF,bG,dI,dJ,bH,dK,dL,dM,bI,dN,H,I,dO int32
var bJ,dP,bK,dQ,dR,bL,dS,dT,dU,bM,bN,dV,dW,J,bO,dX int32
var bP,bQ,dY,bR,dZ,d0,bS,d1,d2,bT,d3,bU,bV,w,d4,x int32
var bW,d5,d6,d7,d8,d9,bX,ea,bY,eb,bZ,ec,ed,ee,az,b0 int32
var b1,aA,ef,aB,aC,b2,y,b3,eg,eh,b4,ei,b5,ej,ek,b6 int32
var el,em,b7,en,eo,ep,b8,eq,er,es,b9,et,eu,b int32
ca=m.G0
c=ca-112
m.G0=c
g=Fn25192(m,l1,8746280)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
aD=0
*_i32(a,uint32(c)+100)=aD
if g==aD{goto z
}
cc= *_i32(a,uint32(g)+88)
K=base.B2i32(cc!=4)
n:if K==0{goto A
}
cs= *_i32(a,uint32(g)+8)
if cs!=0{goto B
}
C:aN=Fn24834(m,l0,g,c+104,c+100)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
if aN!=0{b=aN
goto b
}
e= *_i32(a,uint32(c)+104)
if e==0{goto D
}
cu= *_i32(a,uint32(g)+88)
switch cu-1{case 0:goto E
case 1:goto F
case 2:goto G
default:case 4:goto H
case 5:goto I
case 6:goto J
case 7:goto K
case 8:goto L
case 9:goto M
}
de= *_i32(a,uint32(l0)+16)
bp=Fn25192(m,de,8746280)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
if bp==0{goto c
}
*_i32(a,uint32(bp)+88)=0
c:ep= *_i32(a,uint32(g)+88)
b8=ep
N:if b8==0{goto O
}
eq= *_i32(a,uint32(g)+8)
if eq!=0{goto P
}
er= *_i32(a,uint32(g+48)+4)
es= *_i32(a,uint32(g)+68)
b9=base.B2i32(uint32(es)<uint32(er))
Q:if b9!=0{goto C
}
b=0
b:m.G0=c+112
return b
a:return 0
z:b=2
goto b
B:et=Fn24837(m,l0,g)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
b=et
goto b
R:K=1
goto n
A:L=Fn25192(m,l1,8746280)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
aE=0
*_u8(a,uint32(c)+108)=uint8(aE)
if L==aE{b=2
goto b
}
N=0
if l1==N{t=N
goto e
}
aF=0
aG= *_i32(a,uint32(l1+aF)+192)
if aG==aF{t=N
goto e
}
O=aG
S:ce= *_i32(a,uint32(O))
P= *_i32(a,uint32(ce)+4)
Q=base.B2i32(P&10==2)
if P&10==2{t=Q
goto e
}
if P&1!=0{t=Q
goto e
}
aH= *_i32(a,uint32(O)+4)
if aH!=0{O=aH
goto S
}
t=Q
e:if t==0{goto T
}
U:aJ=0
R=Fn24405(m,l0,aJ,aJ,c+108)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
if R!=0{goto o
}
ci=int32(*_u8(a,uint32(c)+108))
if ci&1==0{goto o
}
cj=int32(*_u8(a,uint32(L)+126))
ck=cj|1
*_u8(a,uint32(L)+126)=uint8(ck)
k=Fn25192(m,l1,8746280)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
if k==0{b=2
goto b
}
aK=0
*_u16(a,uint32(k)+116)=uint16(aK)
*_u16(a,uint32(k)+112)=uint16(aK)
cm=int32(*_u8(a,uint32(k)+126))
cn=cm&253
*_u8(a,uint32(k)+126)=uint8(cn)
*_i32(a,uint32(c)+96)=9328989
aL=Fn24833(m,l0,k,8635152,c+96)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
if aL!=0{b=aL
goto b
}
cp= *_i32(a,uint32(l0)+16)
aM=Fn25192(m,cp,8746280)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
if aM==0{goto p
}
*_i32(a,uint32(aM)+88)=2
p:cr= *_i32(a,uint32(g)+88)
if cr!=4{goto R
}
b=0
goto b
T:cf= *_i32(a,uint32(l1+12))
aI=Fn25323(m,l0,cf,l1,0)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
if aI!=0{b=aI
goto b
}
*_i32(a,uint32(l1)+36)=24604120
goto U
o:if R!=0{b=R
goto b
}
goto p
D:b=0
goto b
q:ee=int32(*_u8(a,uint32(l0)+1065))
if ee!=0{goto V
}
W:b3=Fn24943(m,l0,p)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
if b3==0{goto c
}
b=b3
goto b
X:ec=int32(*_u8(a,uint32(d)+124))
ed=ec|1
*_u8(a,uint32(d)+124)=uint8(ed)
goto q
G:bW=Fn25192(m,l1,8746280)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
if bW==0{goto Y
}
d6= *_i32(a,uint32(bW)+64)
if d6!=0{goto Z
}
if e!=43{goto aa
}
d9= *_i32(a,uint32(l0)+16)
bX=Fn25192(m,d9,8746280)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
if bX==0{goto r
}
*_i32(a,uint32(bX)+88)=4
r:bZ= *_i32(a,uint32(g)+88)
if bZ!=4{b8=bZ
goto N
}
K=0
goto n
f:if x==0{goto c
}
b=x
goto b
H:H= *_i32(a,uint32(l0)+16)
I=Fn25192(m,H,8746280)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
if I==0{goto ab
}
bJ=Fn24887(m,I+100,l0,e,c+108)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
if bJ!=0{x=bJ
goto f
}
bK=0
dQ= *_i32(a,uint32(c)+108)
switch dQ{case 0:goto ac
default:x=bK
goto f
case 2:goto ad
}
I:if e!=43{goto ae
}
dM= *_i32(a,uint32(l0)+16)
bI=Fn25192(m,dM,8746280)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
if bI==0{goto c
}
*_i32(a,uint32(bI)+88)=0
goto c
J:bC= *_i32(a,uint32(l0)+16)
bD=Fn25192(m,bC,8746280)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
if bD==0{goto af
}
if e!=43{goto ag
}
bE= *_i32(a,uint32(bC)+28)
if bE!=0{goto ah
}
bF=9844351
ai: *_i32(a,uint32(c)+48)=bF
bG=Fn24833(m,l0,bD,8620102,c+48)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
if bG!=0{b=bG
goto b
}
dJ= *_i32(a,uint32(l0)+16)
bH=Fn25192(m,dJ,8746280)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
if bH==0{goto c
}
*_i32(a,uint32(bH)+88)=8
goto c
K:if e!=43{goto aj
}
dD= *_i32(a,uint32(l0)+16)
bB=Fn25192(m,dD,8746280)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
if bB==0{goto c
}
*_i32(a,uint32(bB)+88)=0
goto c
L:di= *_i32(a,uint32(l0)+16)
br=2
bs=Fn24524(m,l0,8398684)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
s=Fn25192(m,di,8746280)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
if bs==0{b=br
goto b
}
if s==0{b=br
goto b
}
if e!=43{goto ak
}
*_i64(a,uint32(s)+92)=8589934594
dn= *_i32(a,uint32(bs))
if dn==0{goto al
}
am: *_i32(a,uint32(s)+64)=0
an:dA= *_i32(a,uint32(l0)+16)
by=Fn25192(m,dA,8746280)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
if by==0{goto c
}
bz=0
bA=by
ao: *_i32(a,uint32(bA)+88)=0
x=bz
goto f
M:dg= *_i32(a,uint32(l0)+16)
bq=Fn25192(m,dg,8746280)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
if bq==0{goto c
}
*_i32(a,uint32(bq)+88)=0
goto c
F:aX=2
p= *_i32(a,uint32(l0)+16)
d=Fn25192(m,p,8746280)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
if d==0{b=aX
goto b
}
f= *_i32(a,uint32(d+48))
switch e-42{case 0:goto ap
case 1:goto q
default:goto X
}
E:aO=2
aP= *_i32(a,uint32(l0)+16)
l=Fn25192(m,aP,8746280)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
if l==0{b=aO
goto b
}
aQ= *_i32(a,uint32(l+48))
if e!=43{goto aq
}
S= *_i32(a,uint32(l)+68)
if uint32(S)<4{goto c
}
n=Fn37982(m,aQ,60,S)
a=m.M
if n==0{goto h
}
aR=Fn37982(m,n,62,S+aQ-n)
a=m.M
if aR==0{goto h
}
aS=aR-n+1
cx=Fn37982(m,n,64,aS)
a=m.M
if cx==0{goto h
}
aT=Fn25405(m,n,aS)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
*_i32(a,uint32(l)+120)=aT
if aT==0{goto ar
}
cz=int32(*_u8(a,uint32(l)+124))
cA=cz|2
*_u8(a,uint32(l)+124)=uint8(cA)
h:o=Fn25192(m,aP,8746280)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
if o==0{b=aO
goto b
}
aU=0
*_u16(a,uint32(o)+116)=uint16(aU)
*_u16(a,uint32(o)+112)=uint16(aU)
cC=int32(*_u8(a,uint32(o)+126))
cD=cC&253
*_u8(a,uint32(o)+126)=uint8(cD)
*_i32(a,uint32(c))=9328989
aV=Fn24833(m,l0,o,8635152,c)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
if aV!=0{b=aV
goto b
}
cF= *_i32(a,uint32(l0)+16)
aW=Fn25192(m,cF,8746280)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
if aW==0{goto c
}
*_i32(a,uint32(aW)+88)=2
goto c
aq:Fn24486(m,l0,8903753,0)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
b=8
goto b
ar:b=27
goto b
ap:T= *_i32(a,uint32(d)+68)
if uint32(T)<4{goto c
}
U=9213123
aY=4
if f==0{goto as
}
V=int32(*_u8(a,uint32(f)))
if V==0{goto at
}
W=f+1
X=U
Y=aY
aZ=V
au:cI=int32(*_u8(a,uint32(aZ)+uint32(_consts[89])))
cJ=int32(*_u8(a,uint32(X)))
cK=int32(*_u8(a,uint32(cJ)+uint32(_consts[89])))
if cI!=cK{goto av
}
a0=1
Z=X+a0
aa=Y-a0
z=int32(*_u8(a,uint32(W)))
if z==0{ab=Z
ac=z
ad=aa
goto s
}
a1=1
if Y!=a1{W=W+a1
X=Z
Y=aa
aZ=z
goto au
}
ab=Z
ac=z
ad=aa
s:if ad==0{goto aw
}
cL=int32(*_u8(a,uint32(ac)+uint32(_consts[89])))
cM=int32(*_u8(a,uint32(ab)))
cN=int32(*_u8(a,uint32(cM)+uint32(_consts[89])))
A=base.B2i32(cL==cN)
i:if A!=0{goto ax
}
ae=9231825
a2=4
if f==0{goto ay
}
af=int32(*_u8(a,uint32(f)))
if af==0{goto az
}
ag=f+1
ah=ae
ai=a2
a3=af
aA:cQ=int32(*_u8(a,uint32(a3)+uint32(_consts[89])))
cR=int32(*_u8(a,uint32(ah)))
cS=int32(*_u8(a,uint32(cR)+uint32(_consts[89])))
if cQ!=cS{goto aB
}
a4=1
aj=ah+a4
ak=ai-a4
B=int32(*_u8(a,uint32(ag)))
if B==0{al=aj
am=B
an=ak
goto t
}
a5=1
if ai!=a5{ag=ag+a5
ah=aj
ai=ak
a3=B
goto aA
}
al=aj
am=B
an=ak
t:if an==0{goto aC
}
cT=int32(*_u8(a,uint32(am)+uint32(_consts[89])))
cU=int32(*_u8(a,uint32(al)))
cV=int32(*_u8(a,uint32(cU)+uint32(_consts[89])))
C=base.B2i32(cT==cV)
j:if C!=0{goto aD
}
if T==4{goto c
}
ao=9608272
a6=5
if f==0{goto aE
}
ap=int32(*_u8(a,uint32(f)))
if ap==0{goto aF
}
aq=f+1
ar=ao
as=a6
a7=ap
aG:cY=int32(*_u8(a,uint32(a7)+uint32(_consts[89])))
cZ=int32(*_u8(a,uint32(ar)))
c0=int32(*_u8(a,uint32(cZ)+uint32(_consts[89])))
if cY!=c0{goto aH
}
a8=1
at=ar+a8
au=as-a8
D=int32(*_u8(a,uint32(aq)))
if D==0{av=at
aw=D
ax=au
goto u
}
a9=1
if as!=a9{aq=aq+a9
ar=at
as=au
a7=D
goto aG
}
av=at
aw=D
ax=au
u:if ax==0{goto aI
}
c1=int32(*_u8(a,uint32(aw)+uint32(_consts[89])))
c2=int32(*_u8(a,uint32(av)))
c3=int32(*_u8(a,uint32(c2)+uint32(_consts[89])))
E=base.B2i32(c1==c3)
k:if E==0{goto c
}
c4=int32(*_u8(a,uint32(d)+124))
c5=c4|4
*_u8(a,uint32(d)+124)=uint8(c5)
ba=T-5
if ba==0{goto c
}
j=f+5
q=ba
v:c6=int32(*_u8(a,uint32(j)))
bb=c6-9
if int32(1)<<(uint(bb)%32)&8388627!=0{goto aJ
}
bc=0
aK:if bc==0{goto aL
}
bn=1
bo=q-bn
if bo!=0{j=j+bn
q=bo
goto v
}
goto c
as:A=base.B2i32(f|U==0)&1
goto i
at:ab=U
ac=V
ad=aY
goto s
av:A=0
goto i
aw:A=1
goto i
ax:cO=int32(*_u8(a,uint32(d)+126))
cP=cO|2
*_u8(a,uint32(d)+126)=uint8(cP)
goto c
ay:C=base.B2i32(f|ae==0)&1
goto j
az:al=ae
am=af
an=a2
goto t
aB:C=0
goto j
aC:C=1
goto j
aD:cW=int32(*_u8(a,uint32(d)+124))
cX=cW|1
*_u8(a,uint32(d)+124)=uint8(cX)
goto c
aE:E=base.B2i32(f|ao==0)&1
goto k
aF:av=ao
aw=ap
ax=a6
goto u
aH:E=0
goto k
aI:E=1
goto k
aJ:bc=base.B2i32(uint32(bb)<=23)
goto aK
aL:F=0
aM:c7=int32(*_u8(a,uint32(F+j)))
bd=c7-9
if int32(1)<<(uint(bd)%32)&8388627!=0{goto aN
}
be=0
aO:if be!=0{r=F
goto aP
}
bf=F+1
if q!=bf{F=bf
goto aM
}
r=q
aP:bg=c+108
u= -132
bh=9249465
aQ:v= *_i32(a,uint32(u)+uint32(_consts[90]))
if uint32(r)<uint32(v){goto d
}
c8=Fn25110(m,j,bh,v)
a=m.M
if c8==0{goto d
}
if bg!=0{goto aR
}
aS:if r==v{goto w
}
ay=int32(*_u8(a,uint32(j+v)))
if 229<uint32((ay-91)&255){goto d
}
if 245<uint32((ay-58)&255){goto d
}
bi=ay&255
if bi==95{goto d
}
if bi!=45{goto w
}
d:c9= *_i32(a,uint32(u)+uint32(_consts[91]))
bj=u+12
if bj!=0{u=bj
bh=c9
goto aQ
}
bk=0
aT:bl=bk&65535
if bl==0{goto x
}
db= *_i32(a,uint32(c)+108)
if db!=r{goto x
}
dc=int32(*_u16(a,uint32(d)+112))
dd=dc|bl
*_u16(a,uint32(d)+112)=uint16(dd)
x:bm=q-r
if bm!=0{j=r+j
q=bm
goto v
}
goto c
aN:be=base.B2i32(uint32(bd)<=23)
goto aO
w:da=int32(*_u16(a,uint32(u)+uint32(_consts[92])))
bk=da
goto aT
aR: *_i32(a,uint32(bg))=v
goto aS
ak:bt=8
dl= *_i32(a,uint32(l0)+16)
bu=Fn25192(m,dl,8746280)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
if bu!=0{bz=bt
bA=bu
goto ao
}
b=bt
goto b
al:Fn25142(m,l0,0,-1)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
i= *_i32(a,uint32(s)+64)
if i==0{goto an
}
h=s+48
G= *_i32(a,uint32(h)+4)
if uint32(G)<uint32(i){goto l
}
if i==G{goto l
}
if i==0{goto aU
}
if i!=0{goto aV
}
aW: *_i32(a,uint32(h)+4)=i
dr= *_i32(a,uint32(h))
ds=0
*_u8(a,uint32(dr+i))=uint8(ds)
l:bw=0
*_i32(a,uint32(s)+68)=bw
dt=int32(*_u8(a,uint32(l0)+279))
if dt&1==bw{goto aX
}
aY:dx= *_i32(a,uint32(h)+4)
if dx!=0{goto aZ
}
a0: *_i32(a,uint32(h)+4)=0
goto am
aU:if G!=0{goto a1
}
a2: *_i32(a,uint32(h)+4)=0
goto l
a1:dp= *_i32(a,uint32(h))
dq=0
*_u8(a,uint32(dp))=uint8(dq)
goto a2
aV:bv= *_i32(a,uint32(h))
base.MemoryCopy(m,bv,bv+(G-i),i)
goto aW
aX:du= *_i32(a,uint32(h))
dv= *_i32(a,uint32(h)+4)
bx=Fn24941(m,l0,du,dv,c)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
if bx!=0{b=bx
goto b
}
goto aY
aZ:dy= *_i32(a,uint32(h))
dz=0
*_u8(a,uint32(dy))=uint8(dz)
goto a0
aj: *_i32(a,uint32(c)+80)=e
Fn24486(m,l0,9136145,c+80)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
b=67
goto b
af:b=2
goto b
ag: *_i32(a,uint32(c)+64)=e
Fn24486(m,l0,9136145,c- -64)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
b=67
goto b
ah:dH= *_i32(a,uint32(bE)+4)
bF=dH
goto ai
ae: *_i32(a,uint32(c)+32)=e
Fn24486(m,l0,9105763,c+32)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
b=67
goto b
ab:b=2
goto b
ac:dT=int32(*_u8(a,uint32(I)+125))
dU=int32(*_u8(a,uint32(I)+124))
bM=dT&dU
if bM&2!=0{goto a3
}
if bM&1!=0{goto a4
}
Fn24486(m,l0,9057851,0)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
b=67
goto b
ad:dR= *_i32(a,uint32(l0)+16)
bL=Fn25192(m,dR,8746280)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
if bL==0{x=bK
goto f
}
*_i32(a,uint32(bL)+88)=0
goto c
a3:bN=Fn24942(m,l0,H)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
if bN==0{goto c
}
b=bN
goto b
a4:dW=m.G0
J=dW-16
m.G0=J
bO=Fn25192(m,H,8746280)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
if bO==0{goto a5
}
bP= *_i32(a,uint32(H)+28)
if bP==0{goto a6
}
d0= *_i32(a,uint32(bP))
*_i32(a,uint32(J))=d0
bS=Fn24833(m,l0,bO,8620258,J)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
if bS!=0{w=bS
goto m
}
d2= *_i32(a,uint32(l0)+16)
bT=Fn25192(m,d2,8746280)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
if bT==0{goto a7
}
bU=bT
bV=7
a8: *_i32(a,uint32(bU)+88)=bV
a7:w=0
m:m.G0=J+16
if w==0{goto c
}
b=w
goto b
a5:w=2
goto m
a6:bQ=0
dY= *_i32(a,uint32(l0)+16)
bR=Fn25192(m,dY,8746280)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
if bR!=0{bU=bR
bV=bQ
goto a8
}
w=bQ
goto m
Y:b=2
goto b
Z:b=8
goto b
a9:bY=Fn24943(m,l0,l1)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
if bY!=0{b=bY
goto b
}
goto r
aa:d7=int32(*_u8(a,uint32(l0)+1065))
if d7==1{goto a9
}
Fn24486(m,l0,9067862,0)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
b=64
goto b
ba:if e!=43{goto y
}
eh=int32(*_u8(a,uint32(d)+126))
if eh&2==0{goto y
}
b4=Fn25192(m,p,8746280)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
if b4==0{b=aX
goto b
}
*_i32(a,uint32(c)+16)=9213123
b5=Fn24833(m,l0,b4,8635152,c+16)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
if b5!=0{b=b5
goto b
}
ek= *_i32(a,uint32(l0)+16)
b6=Fn25192(m,ek,8746280)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
if b6==0{goto c
}
*_i32(a,uint32(b6)+88)=3
goto c
V:az=0
if p==az{y=az
goto g
}
b0=0
b1= *_i32(a,uint32(p+b0)+192)
if b1==b0{y=az
goto g
}
aA=b1
bb:ef= *_i32(a,uint32(aA))
aB= *_i32(a,uint32(ef)+4)
aC=base.B2i32(aB&10==2)
if aB&10==2{y=aC
goto g
}
if aB&1!=0{y=aC
goto g
}
b2= *_i32(a,uint32(aA)+4)
if b2!=0{aA=b2
goto bb
}
y=aC
g:if y==0{goto ba
}
goto W
y:em=int32(*_u8(a,uint32(l0)+1065))
if uint32(em)<=1{goto bc
}
Fn24486(m,l0,9477068,0)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
b=64
goto b
bc:b7=Fn24943(m,l0,p)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
if b7==0{goto c
}
b=b7
goto b
O:b=0
goto b
P:b9=0
goto Q
}
func Fn25356(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var I,a2,c,W,X,Y,Z,h,a3,a4,a5,a6,aa,ab,a7,z int32
var ac,a8,a9,ba,bb,bc,bd,be,bf,bg,bh,bi,bj,bk,bl,J int32
var bm,bn,bo,ad,ae,s,bp,t,bq,br,af,bs,bt,bu,bv,bw int32
var bx,by,bz,bA,bB,bC,bD,bE,bF,bG,ag,bH,bI,bJ,bK,ah int32
var bL,bM,bN,bO,bP,bQ,bR,bS,bT,bU,bV,bW,bX,bY,i,K int32
var ai,aj,bZ,A,b0,ak,b1,al,b2,B,o,L,am,u,b3,b4 int32
var b5,an,b6,C,b7,b8,N,ao,b9,O,b,ap,aq,ca,ar,as int32
var cb,cc,cd,ce,cf,cg,ch,ci,cj,ck,P,cl,cm,Q,at,au int32
var cn,co,cp,v,w,cq,av,cr,R,cs,ct,cu,aw,cv,cw,ax int32
var cx,x,cy,cz,S,ay,az,cA,aA,cB,aB,p,cC,cD,D,cE int32
var aC,aD,cF,cG,cH,cI,cJ,cK,cL,cM,cN,cO,aE,cP,cQ,d int32
var cR,aF,aG,cS,cT,cU,cV,cW,cX,cY,cZ,c0,c1,aH,c2,c3 int32
var j,n,aI,c4,aJ,c5,c6,c7,c8,aK,c9,da,db,dc,dd,de int32
var df,dg,dh,di,dj,dk,dl,dm,k,dn,f,aL,E,T,aM,do int32
var aN,dp,dq,e,aO,U,q,aP,dr,aQ,ds,dt,du,dv,dw,dx int32
var dy,dz,dA,dB,dC,dD,dE,g,aR,F,V,aS,dF,aT,dG,dH int32
var dI,dJ,dK,dL,dM,dN,r,dO,aU,dP,dQ,dR,dS,aV,dT,dU int32
var dV,dW,aW,dX,l,dY,G int32
var aX,dZ,y,aY,d0,aZ,H,a0,a1,d1 int64
_,_=bq,co
I=0
a2=m.G0
c=a2-80
m.G0=c
W= *_i32(a,uint32(l1)+40)
if W!=0{goto u
}
v:Y= *_i32(a,uint32(l1)+20)
if Y==0{goto h
}
Z= *_i32(a,uint32(Y)+188)
if Z==0{goto h
}
h=Z
w:a3= *_i32(a,uint32(h))
if a3==922961{goto x
}
*_i32(a,uint32(c)+64)=h
Fn24486(m,l1,9067878,c- -64)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
h:z=0
if l3==z{G=z
goto i
}
ac=l3+36
a8= *_i32(a,uint32(ac))
if a8!=0{goto y
}
ba= *_i32(a,uint32(l3))
bb= *(*int32)(unsafe.Add(a,_consts[93]))
m.T0[bb].(func(*base.Module,int32))(m,ba)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
bd= *_i32(a,uint32(l3)+28)
be= *(*int32)(unsafe.Add(a,_consts[93]))
m.T0[be].(func(*base.Module,int32))(m,bd)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
bg= *_i32(a,uint32(l3)+20)
bh= *(*int32)(unsafe.Add(a,_consts[93]))
m.T0[bh].(func(*base.Module,int32))(m,bg)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
bj= *(*int32)(unsafe.Add(a,_consts[93]))
m.T0[bj].(func(*base.Module,int32))(m,l3)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
G=z
i:m.G0=c+80
return G
z:Fn25353(m,l1)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
J=0
bm= *_i32(a,uint32(l0)+12)
bn= *_i32(a,uint32(l0))
bo= *_i32(a,uint32(bn)+4)
ad=10
if bo&ad==ad{goto A
}
ae=272
B:s=bm+ae
bp=m.G0
t=bp-16
m.G0=t
*_i64(a,uint32(t)+8)=0
aX=1000000000
bq=Fn37745(m,0,aX,t+8)
a=m.M
dZ= *_i64(a,uint32(t)+8)
y=base.I64_div_u_s(dZ,aX)
m.G0=t+16
br= *_i32(a,uint32(h)+8)
if br==0{goto C
}
aY= *_i64(a,uint32(l3)+8)
if aY<=0{goto D
}
H=aY
E:bF= *_i32(a,uint32(l3)+16)
if bF==772{goto F
}
a0=86400
G:a1=a0+y
if a1<H{goto H
}
if H<=0{goto j
}
if y<=H{goto j
}
bG=int32(*_u8(a,uint32(l1)+1075))
if bG&64==0{goto e
}
ag= *_i32(a,uint32(l1)+2064)
if ag!=0{goto I
}
bJ= *(*int32)(unsafe.Add(a,_consts[94]))
if bJ<=0{goto e
}
J:Fn24500(m,l1,9051886,0)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
e:ah=l3+36
bL= *_i32(a,uint32(ah))
if bL!=0{goto K
}
bN= *_i32(a,uint32(l3))
bO= *(*int32)(unsafe.Add(a,_consts[93]))
m.T0[bO].(func(*base.Module,int32))(m,bN)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
bQ= *_i32(a,uint32(l3)+28)
bR= *(*int32)(unsafe.Add(a,_consts[93]))
m.T0[bR].(func(*base.Module,int32))(m,bQ)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
bT= *_i32(a,uint32(l3)+20)
bU= *(*int32)(unsafe.Add(a,_consts[93]))
m.T0[bU].(func(*base.Module,int32))(m,bT)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
bW= *(*int32)(unsafe.Add(a,_consts[93]))
m.T0[bW].(func(*base.Module,int32))(m,l3)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
l=0
b:Fn25354(m,l1)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
G=l
goto i
x:a5= *_i32(a,uint32(l0))
a6= *_i32(a,uint32(a5)+4)
aa=10
if a6&aa==aa{goto L
}
ab=520
M:a7=int32(*_u8(a,uint32(l1+ab)+78))
if a7&16!=0{goto z
}
goto h
u:X= *_i32(a,uint32(W)+160)
if X!=0{h=X
goto w
}
goto v
a:return 0
L:ab=616
goto M
y:Fn24677(m,ac)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
G=z
goto i
A:ae=352
goto B
C:if l3==0{l=J
goto b
}
af=l3+36
bs= *_i32(a,uint32(af))
if bs!=0{goto N
}
bu= *_i32(a,uint32(l3))
bv= *(*int32)(unsafe.Add(a,_consts[93]))
m.T0[bv].(func(*base.Module,int32))(m,bu)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
bx= *_i32(a,uint32(l3)+28)
by= *(*int32)(unsafe.Add(a,_consts[93]))
m.T0[by].(func(*base.Module,int32))(m,bx)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
bA= *_i32(a,uint32(l3)+20)
bB= *(*int32)(unsafe.Add(a,_consts[93]))
m.T0[bB].(func(*base.Module,int32))(m,bA)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
bD= *(*int32)(unsafe.Add(a,_consts[93]))
m.T0[bD].(func(*base.Module,int32))(m,l3)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
l=J
goto b
N:Fn24677(m,af)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
l=J
goto b
D:d0=int64(*_i32(a,uint32(h)+12))
aZ=y+d0
*_i64(a,uint32(l3)+8)=aZ
H=aZ
goto E
j:bY=m.G0
i=bY-96
m.G0=i
K=c+76
ai=0
*_i32(a,uint32(K))=ai
*_i32(a,uint32(i)+92)=ai
if l2!=0{goto O
}
b1= *_i32(a,uint32(h)+8)
if b1==0{j=I
goto c
}
al=I
P:b2= *_i32(a,uint32(h)+4)
B=0
o=al
L=b2
am=I
Q:u=o+L
b3= *_i32(a,uint32(u))
if b3==0{goto R
}
S:b5= *_i32(a,uint32(u+28))
if b5!=0{C=L
goto m
}
an= *_i32(a,uint32(h)+4)
b6= *_i32(a,uint32(u+12)+12)
if b6!=0{C=an
goto m
}
O=o+an
T:if O!=0{b=O
goto n
}
j=0
c:m.G0=i+96
n= *_i32(a,uint32(c)+76)
if n!=0{goto U
}
aI=1
V:if aI!=0{goto W
}
dm= *_i32(a,uint32(l3)+16)
if dm!=772{goto X
}
Fn25357(m,n,y)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
e=n+12
aO= *_i32(a,uint32(e))
if aO!=0{goto Y
}
Z:g=l3+36
*_i32(a,uint32(g)+4)=l3
*_i32(a,uint32(g))=e
aR= *_i32(a,uint32(e)+12)
if aR==0{goto aa
}
F= *_i32(a,uint32(e)+4)
V=F+12
if F!=0{goto ab
}
aS=e
ac:dF= *_i32(a,uint32(aS))
*_i32(a,uint32(g)+8)=F
*_i32(a,uint32(g)+12)=dF
if F!=0{goto ad
}
dG= *_i32(a,uint32(e))
*_i32(a,uint32(dG)+8)=g
*_i32(a,uint32(e))=g
o: *_i32(a,uint32(e)+12)=aR+1
dH= *_i32(a,uint32(e)+12)
dI= *_i32(a,uint32(n)+100)
if uint32(dH)<=uint32(dI){goto k
}
ae:dJ= *_i32(a,uint32(e))
Fn24677(m,dJ)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
dL= *_i32(a,uint32(e)+12)
dM= *_i32(a,uint32(n)+100)
if uint32(dM)<uint32(dL){goto ae
}
k:if j==0{goto p
}
*_i32(a,uint32(c)+36)=j
*_i32(a,uint32(c)+32)=l2
Fn24486(m,l1,9092867,c+32)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
l=j
goto b
F:a0=604800
goto G
H: *_i64(a,uint32(l3)+8)=a1
goto j
I:bH= *_i32(a,uint32(ag)+4)
if bH<=0{goto e
}
bI= *(*int32)(unsafe.Add(a,_consts[94]))
if 0<bI{goto J
}
goto e
K:Fn24677(m,ah)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
l=0
goto b
O:aj=Fn25358(m,l1,h,l2,s,i+92)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
if aj!=0{j=aj
goto c
}
A=0
b0= *_i32(a,uint32(h)+8)
if b0==A{j=A
goto c
}
ak= *_i32(a,uint32(i)+92)
if ak==0{al=A
goto P
}
*_i32(a,uint32(K))=ak
j=A
goto c
n:ap=0
aq=b+12
Fn24678(m,aq)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
ar= *_i32(a,uint32(b)+28)
if ar!=0{goto af
}
ag: *_i32(a,uint32(b)+32)=0
cc= *_i32(a,uint32(b)+4)
cd= *(*int32)(unsafe.Add(a,_consts[93]))
m.T0[cd].(func(*base.Module,int32))(m,cc)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
*_i32(a,uint32(b)+4)=0
cf= *_i32(a,uint32(b)+8)
cg= *(*int32)(unsafe.Add(a,_consts[93]))
m.T0[cg].(func(*base.Module,int32))(m,cf)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
*_i32(a,uint32(b)+8)=0
ci= *_i32(a,uint32(b))
cj= *(*int32)(unsafe.Add(a,_consts[93]))
m.T0[cj].(func(*base.Module,int32))(m,ci)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
P=0
*_i32(a,uint32(b)+104)=P
*_i32(a,uint32(b))=P
cl=int32(*_u8(a,uint32(b)+108))
cm=cl&254
*_u8(a,uint32(b)+108)=uint8(cm)
*_i32(a,uint32(i)+92)=b
if s==P{goto ah
}
Q= *_i32(a,uint32(s)+48)
at= *_i32(a,uint32(s)+12)
if at!=0{goto ai
}
au= *_i32(a,uint32(s)+52)
if au==0{v=ap
w=Q
goto l
}
cn= *_i32(a,uint32(au))
*_i32(a,uint32(i))=cn
co=Fn24725(m,i+16,64,8696441,i)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
v=i+16
w=Q
l:if l2==0{goto aj
}
cq= *(*int32)(unsafe.Add(a,_consts[95]))
av=m.T0[cq].(func(*base.Module,int32)int32)(m,l2)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
*_i32(a,uint32(b))=av
R=27
if av==0{D=R
goto f
}
cs=int32(*_u8(a,uint32(b)+108))
ct=cs&254
*_u8(a,uint32(b)+108)=uint8(ct)
if v!=0{goto ak
}
al:if w!=0{goto am
}
an:x=0
cy= *_i32(a,uint32(b)+4)
if cy!=0{p=x
goto d
}
cz= *_i32(a,uint32(b)+8)
if cz!=0{p=x
goto d
}
S= *_i32(a,uint32(b))
if S==0{goto ao
}
ay=Fn37997(m,S)
a=m.M
if uint32(ay)<3{p=x
goto d
}
az=S+ay
cA=int32(*_u8(a,uint32(az-1)))
if cA!=71{p=x
goto d
}
aA=2
cB=int32(*_u8(a,uint32(az-aA)))
if cB==58{goto ap
}
aB=0
aq:p=aB
d:cC=int32(*_u8(a,uint32(b)+108))
cD=cC&253|p
*_u8(a,uint32(b)+108)=uint8(cD)
*_i32(a,uint32(K))=b
j=x
goto c
ar:b=u
goto n
R:b4=int32(*_u8(a,uint32(u+108)))
if b4&1==0{goto ar
}
goto S
m:if B!=0{goto as
}
at:N=o+C
au:ao=am+1
b9= *_i32(a,uint32(h)+8)
if uint32(ao)<uint32(b9){B=N
o=o+112
L=C
am=ao
goto Q
}
O=N
goto T
as:b7= *_i32(a,uint32(o+C+104))
b8= *_i32(a,uint32(B)+104)
if b8<=b7{N=B
goto au
}
goto at
af:as= *_i32(a,uint32(b)+32)
if as!=0{goto av
}
aw: *_i32(a,uint32(b)+28)=0
goto ag
av:m.T0[as].(func(*base.Module,int32))(m,ar)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
goto aw
ah:v=ap
w=0
goto l
ai:v=at
w=Q
goto l
f:Fn24678(m,aq)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
aC= *_i32(a,uint32(b)+28)
if aC!=0{goto ax
}
ay: *_i32(a,uint32(b)+32)=0
cG= *_i32(a,uint32(b)+4)
cH= *(*int32)(unsafe.Add(a,_consts[93]))
m.T0[cH].(func(*base.Module,int32))(m,cG)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
*_i32(a,uint32(b)+4)=0
cJ= *_i32(a,uint32(b)+8)
cK= *(*int32)(unsafe.Add(a,_consts[93]))
m.T0[cK].(func(*base.Module,int32))(m,cJ)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
*_i32(a,uint32(b)+8)=0
cM= *_i32(a,uint32(b))
cN= *(*int32)(unsafe.Add(a,_consts[93]))
m.T0[cN].(func(*base.Module,int32))(m,cM)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
aE=0
*_i32(a,uint32(b)+104)=aE
*_i32(a,uint32(b))=aE
cP=int32(*_u8(a,uint32(b)+108))
cQ=cP&254
*_u8(a,uint32(b)+108)=uint8(cQ)
d= *_i32(a,uint32(i)+92)
Fn24678(m,d+12)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
aF= *_i32(a,uint32(d)+28)
if aF!=0{goto az
}
aA: *_i32(a,uint32(d)+32)=0
cT= *_i32(a,uint32(d)+4)
cU= *(*int32)(unsafe.Add(a,_consts[93]))
m.T0[cU].(func(*base.Module,int32))(m,cT)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
*_i32(a,uint32(d)+4)=0
cW= *_i32(a,uint32(d)+8)
cX= *(*int32)(unsafe.Add(a,_consts[93]))
m.T0[cX].(func(*base.Module,int32))(m,cW)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
*_i32(a,uint32(d)+8)=0
cZ= *_i32(a,uint32(d))
c0= *(*int32)(unsafe.Add(a,_consts[93]))
m.T0[c0].(func(*base.Module,int32))(m,cZ)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
aH=0
*_i32(a,uint32(d)+104)=aH
*_i32(a,uint32(d))=aH
c2=int32(*_u8(a,uint32(d)+108))
c3=c2&254
*_u8(a,uint32(d)+108)=uint8(c3)
j=D
goto c
aj:D=43
goto f
ak:cu= *(*int32)(unsafe.Add(a,_consts[95]))
aw=m.T0[cu].(func(*base.Module,int32)int32)(m,v)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
*_i32(a,uint32(b)+4)=aw
if aw==0{D=R
goto f
}
goto al
am:cw= *(*int32)(unsafe.Add(a,_consts[95]))
ax=m.T0[cw].(func(*base.Module,int32)int32)(m,w)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
*_i32(a,uint32(b)+8)=ax
if ax==0{D=R
goto f
}
goto an
ao:p=2
goto d
ap:aB=aA
goto aq
ax:aD= *_i32(a,uint32(b)+32)
if aD!=0{goto aB
}
aC: *_i32(a,uint32(b)+28)=0
goto ay
aB:m.T0[aD].(func(*base.Module,int32))(m,aC)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
goto aC
az:aG= *_i32(a,uint32(d)+32)
if aG!=0{goto aD
}
aE: *_i32(a,uint32(d)+28)=0
goto aA
aD:m.T0[aG].(func(*base.Module,int32))(m,aF)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
goto aE
p:r=0
dO=int32(*_u8(a,uint32(l1)+1075))
if dO&64==r{l=r
goto b
}
aU= *_i32(a,uint32(l1)+2064)
if aU!=0{goto aF
}
dR= *(*int32)(unsafe.Add(a,_consts[94]))
if dR<=0{l=r
goto b
}
aG:dS= *_i32(a,uint32(l3)+28)
if dS!=0{goto aH
}
aV=8699616
aI:d1= *_i64(a,uint32(l3)+8)
dT= *_i32(a,uint32(l3)+24)
dU= *_i32(a,uint32(l3)+20)
dV= *_i32(a,uint32(l3)+16)
if n!=0{goto aJ
}
aW=0
aK: *_i32(a,uint32(c+28))=aW
*_i32(a,uint32(c+24))=aV
*_i32(a,uint32(c+20))=dT
*_i32(a,uint32(c+16))=dU
*_i64(a,uint32(c)+8)=d1-y
*_i32(a,uint32(c)+4)=dV
*_i32(a,uint32(c))=l2
Fn24500(m,l1,8434681,c)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
l=r
goto b
U:aI=j
goto V
W:c4=int32(*_u8(a,uint32(l1)+1075))
if c4&64==0{goto g
}
aJ= *_i32(a,uint32(l1)+2064)
if aJ!=0{goto aL
}
c7= *(*int32)(unsafe.Add(a,_consts[94]))
if c7<=0{goto g
}
aM: *_i32(a,uint32(c)+48)=j
Fn24500(m,l1,9104881,c+48)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
g:aK=l3+36
c9= *_i32(a,uint32(aK))
if c9!=0{goto aN
}
db= *_i32(a,uint32(l3))
dc= *(*int32)(unsafe.Add(a,_consts[93]))
m.T0[dc].(func(*base.Module,int32))(m,db)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
de= *_i32(a,uint32(l3)+28)
df= *(*int32)(unsafe.Add(a,_consts[93]))
m.T0[df].(func(*base.Module,int32))(m,de)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
dh= *_i32(a,uint32(l3)+20)
di= *(*int32)(unsafe.Add(a,_consts[93]))
m.T0[di].(func(*base.Module,int32))(m,dh)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
dk= *(*int32)(unsafe.Add(a,_consts[93]))
m.T0[dk].(func(*base.Module,int32))(m,l3)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
goto k
aL:c5= *_i32(a,uint32(aJ)+4)
if c5<=0{goto g
}
c6= *(*int32)(unsafe.Add(a,_consts[94]))
if 0<c6{goto aM
}
goto g
aN:Fn24677(m,aK)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
goto k
X:k=n+12
Fn24678(m,k)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
f=l3+36
*_i32(a,uint32(f)+4)=l3
*_i32(a,uint32(f))=k
aL= *_i32(a,uint32(k)+12)
if aL==0{goto aO
}
E= *_i32(a,uint32(k)+4)
T=E+12
if E!=0{goto aP
}
aM=k
aQ:do= *_i32(a,uint32(aM))
*_i32(a,uint32(f)+8)=E
*_i32(a,uint32(f)+12)=do
if E!=0{goto aR
}
dp= *_i32(a,uint32(k))
*_i32(a,uint32(dp)+8)=f
*_i32(a,uint32(k))=f
q: *_i32(a,uint32(k)+12)=aL+1
goto p
aO: *_i64(a,uint32(f)+8)=0
*_i32(a,uint32(k))=f
*_i32(a,uint32(k)+4)=f
goto q
aP:aM=T
goto aQ
r: *_i32(a,uint32(T))=f
goto q
aS: *_i32(a,uint32(k)+4)=f
goto r
aR:aN= *_i32(a,uint32(T))
if aN==0{goto aS
}
*_i32(a,uint32(aN)+8)=f
goto r
Y:U=aO
aT:q= *_i32(a,uint32(U)+4)
aP= *_i32(a,uint32(U)+12)
dr= *_i32(a,uint32(q)+16)
if dr==772{goto s
}
aQ=q+36
ds= *_i32(a,uint32(aQ))
if ds!=0{goto aU
}
du= *_i32(a,uint32(q))
dv= *(*int32)(unsafe.Add(a,_consts[93]))
m.T0[dv].(func(*base.Module,int32))(m,du)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
dx= *_i32(a,uint32(q)+28)
dy= *(*int32)(unsafe.Add(a,_consts[93]))
m.T0[dy].(func(*base.Module,int32))(m,dx)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
dA= *_i32(a,uint32(q)+20)
dB= *(*int32)(unsafe.Add(a,_consts[93]))
m.T0[dB].(func(*base.Module,int32))(m,dA)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
dD= *(*int32)(unsafe.Add(a,_consts[93]))
m.T0[dD].(func(*base.Module,int32))(m,q)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
s:if aP!=0{U=aP
goto aT
}
goto Z
aU:Fn24677(m,aQ)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
goto s
aa: *_i64(a,uint32(g)+8)=0
*_i32(a,uint32(e))=g
*_i32(a,uint32(e)+4)=g
goto o
ab:aS=V
goto ac
t: *_i32(a,uint32(V))=g
goto o
aV: *_i32(a,uint32(e)+4)=g
goto t
ad:aT= *_i32(a,uint32(V))
if aT==0{goto aV
}
*_i32(a,uint32(aT)+8)=g
goto t
aF:dP= *_i32(a,uint32(aU)+4)
if dP<=0{l=r
goto b
}
dQ= *(*int32)(unsafe.Add(a,_consts[94]))
if 0<dQ{goto aG
}
l=r
goto b
aH:aV=8578816
goto aI
aJ:dW= *_i32(a,uint32(n+12)+12)
aW=dW
goto aK
}
func Fn31992(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var P,bG,c,az,bH,Q,aA,aB,aC,aD,bI,aE,aF,E,aG,bJ int32
var aH,bK,bL,aI,aJ,bM,aK,aL,F,aM,bN,aN,bO,bP,aO,aP int32
var bQ,n,bR,R,aQ,bS,aR,S,aS,aT,o,T,aU,U,bT,G int32
var bU,V,W,bV,v,aV,X,aW,bW,Y,H,Z,aX,aY,aZ,s int32
var bX,a0,aa,bY,w,bZ,ab,ac,a1,a2,ad,a3,ae,a4,a5,a6 int32
var a7,a8,x,a9,ba,b0,bb,af,ag,b1,b2,b3,bc,f,I,b4 int32
var b5,b6,b7,b8,b9,ca,cb,cc,cd,ce,cf,cg,ch,ci,cj,g int32
var bd,ah,be,bf,y,l,ck,bg,z,cl,cm,cn,co,A,b,bh int32
var ai,k,cp,aj,bi,cq,bj,t,bk,J,i,cr,cs,ct,cu,cv int32
var cw,bl,cx,d,cy,cz,cA,cB,cC,ak,cD,cE,cF,p,al,bm int32
var am,cG,K,cH,an,ao,cI,B,bn,ap,bo,cJ,aq,L,ar,bp int32
var bq,br,u,cK,bs,as,cL,C,cM,at,au,bt,bu,av,bv,aw int32
var bw,bx,by,bz,bA,D,bB,bC,h,cN,cO,cP,cQ,cR,cS,cT int32
var cU,cV,cW,cX,cY,cZ,c0,c1,c2,c3,c4,c5,c6,c7,c8,c9 int32
var da,db,dc,dd,de,df,dg,dh,di,bD,N,O,bE,j,dj,dk int32
var dl,dm,dn,do,bF,dp,e,dq,dr,ds,dt,du,ax,dv,dw,dx int32
var dy,dz,dA,dB,ay,dC,dD,dE,dF,dG,dH,dI,dJ,dK,dL,dM int32
var dN int32
var dO,dP,dQ,dR,dS,dT,dU,dV,dW,dX,dY,dZ,d0,d1,d2,d3 int64
var q,d4,d5,d6,d7,d8,d9,ea,eb,ec,ed,ee,ef,eg,eh,ei int64
var ej,r,ek,el,em,en,eo,ep,eq,er,es,et,eu,ev,ew,ex int64
var ey,ez int64
_,_,_,_,_,_,_,_,_,_=bK,bO,b2,cl,ct,cv,dl,dn,dz,dM
P=0
bG=m.G0
c=bG-352
m.G0=c
az= *_i32(a,uint32(l0)+uint32(_consts[96]))
if P<az{goto q
}
bH=2
*_u16(a,uint32(c)+292)=uint16(bH)
*_i32(a,uint32(c)+288)=26254004
*_i32(a,uint32(c)+152)=25840716
Q=0
aA=65
base.MemoryFill(m,c+220,Q,aA)
base.MemoryFill(m,c+84,Q,aA)
aB=c+132
aC=c+116
aD= *_i32(a,uint32(l0)+40)
if l2==Q{goto r
}
Fn31995(m,c+12,l2,aD,c+152)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
aK=int32(*_u16(a,uint32(c)+292))
if aK&1!=0{goto s
}
aL=aK&30
t: *_u16(a,uint32(c)+292)=uint16(aL)
F=P
u:aM=int32(*_i8(a,uint32(F+aB)))
if 0<aM{goto v
}
w:aP=F+1
if aP!=16{F=aP
goto u
}
x:bQ= *_i32(a,uint32(l0)+52)
n=c+288
bR= *_i32(a,uint32(n)+8)
R=int32(*_i16(a,uint32(n)+4))
if R<0{goto y
}
aQ=R>>5
z:if aQ==0{goto j
}
bS= *_i32(a,uint32(n)+16)
if R&2!=0{goto A
}
aR=bS
B:S=int32(*_u16(a,uint32(aR)))
if uint32((S-65)&65535)<26{goto C
}
if 25<uint32((S-97)&65535){goto j
}
aS= -280
D:aT= *_i32(a,uint32(aS+bQ+S<<2))
if aT==0{goto j
}
o=aT
E:T=int32(*_i16(a,uint32(n)+4))
aU=int32(*_u16(a,uint32(o)+8))
if aU&1!=0{goto F
}
U=0
bT= *_i32(a,uint32(n)+8)
if T<U{goto G
}
G=T>>5
H:bU= *_i32(a,uint32(o)+20)
V=base.I32_extend16_s(aU)
if V&2!=0{goto I
}
W=bU
J:bV= *_i32(a,uint32(o)+12)
if V<0{goto K
}
v=V>>5
L:aV=0
if aV<v{goto M
}
X=aV
N:aW=int32(*_u16(a,uint32(n)+4))
if aW&1!=0{x=255
goto e
}
bW= *_i32(a,uint32(n)+8)
Y=base.I32_extend16_s(aW)
if Y<0{goto O
}
H=Y>>5
P:if U<H{goto Q
}
Z=H
R:aX=H-Z
if G<aX{goto S
}
aY=aX
T:aZ=0
if aZ<=G{goto U
}
s=aZ
V:if W==0{goto W
}
bX= *_i32(a,uint32(n)+16)
a0=v&(v>>31)<<1
aa=W+a0
if X<0{goto X
}
w=X
Y:bZ=base.B2i32(s<w)
ab=base.B2i32(w<s)-bZ
if s<w{goto Z
}
ac=w
aa:if ac<=0{x=ab
goto e
}
if Y&2!=0{goto ab
}
a1=bX
ac:a2=Z<<1+a1
if a2==aa{x=ab
goto e
}
ad=a2
a3=ac+1
ae=aa
ad:a4=int32(*_u16(a,uint32(ad)))
a5=int32(*_u16(a,uint32(ae)))
if a4==a5{goto ae
}
x=int32(uint32(a4-a5)>>15)|1
e:a9=base.I32_extend8_s(x)
af:ba=a9
ag:if ba==0{goto ah
}
bb= *_i32(a,uint32(o)+140)
if bb!=0{o=bb
goto E
}
j:af=0
ai:if af==0{goto l
}
ag=0
if base.B2i32(l3==ag)&base.B2i32(l2!=ag)==ag{goto aj
}
ak:b2=Fn35527(m,l4,af)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
if l3==0{goto d
}
l: *_i32(a,uint32(c)+4)=0
bc= *_i32(a,uint32(l0)+52)
f=c+152
I=c+4
if I!=0{goto al
}
am:b4=int32(*_u8(a,uint32(f)+116))
if b4!=0{g=0
goto c
}
b5=int32(*_u8(a,uint32(f)+117))
if b5!=0{g=1
goto c
}
b6=int32(*_u8(a,uint32(f)+118))
if b6!=0{g=2
goto c
}
b7=int32(*_u8(a,uint32(f)+119))
if b7!=0{g=3
goto c
}
b8=int32(*_u8(a,uint32(f)+120))
if b8!=0{g=4
goto c
}
b9=int32(*_u8(a,uint32(f)+121))
if b9!=0{g=5
goto c
}
ca=int32(*_u8(a,uint32(f)+122))
if ca!=0{g=6
goto c
}
cb=int32(*_u8(a,uint32(f)+123))
if cb!=0{g=7
goto c
}
cc=int32(*_u8(a,uint32(f)+124))
if cc!=0{g=8
goto c
}
cd=int32(*_u8(a,uint32(f)+125))
if cd!=0{g=9
goto c
}
ce=int32(*_u8(a,uint32(f)+126))
if ce!=0{g=10
goto c
}
cf=int32(*_u8(a,uint32(f)+127))
if cf!=0{g=11
goto c
}
cg=int32(*_u8(a,uint32(f)+128))
if cg!=0{g=12
goto c
}
ch=int32(*_u8(a,uint32(f)+129))
if ch!=0{g=13
goto c
}
ci=int32(*_u8(a,uint32(f)+130))
if ci!=0{g=14
goto c
}
cj=int32(*_u8(a,uint32(f)+131))
if cj==0{goto an
}
g=15
c:bd=c+252
ah=int32(*_i8(a,uint32(g+bd)))
if uint32(ah-65)<26{goto ao
}
if 25<uint32(ah-97){goto ap
}
be= -280
aq:bf= *_i32(a,uint32(be+bc+ah&65535<<2))
if bf!=0{goto ar
}
as:z=0
k:if z!=0{goto at
}
A=bc
au:b=c+152
bh=0
ai=base.B2i32(l2!=bh)
k=c+288
cp= *_i32(a,uint32(k)+8)
aj=int32(*_i16(a,uint32(k)+4))
if aj<bh{goto av
}
bi=aj>>5
aw:if bi==0{goto m
}
cq= *_i32(a,uint32(k)+16)
*_i32(a,uint32(l5))=0
if aj&2!=0{goto ax
}
bj=cq
ay:t=int32(*_u16(a,uint32(bj)))
if uint32((t-65)&65535)<26{goto az
}
if 26<=uint32((t-97)&65535){goto m
}
bk= -280
aA:J= *_i32(a,uint32(bk+A+t<<2))
if J==0{goto aB
}
if J!=0{goto aC
}
aD:N=0
aE:if N==0{goto aF
}
dy=int32(*_u8(a,uint32(A)+212))
if dy==0{goto d
}
dz=Fn35527(m,N+72,l1)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
*_u8(a,uint32(N)+136)=uint8(ai)
d:dM=Fn35521(m,c+288)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
aG:m.G0=c+352
return
q: *_i32(a,uint32(l5))=az
goto aG
r:Fn31995(m,c+12,l1,aD,c+152)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
aE=int32(*_u16(a,uint32(c)+292))
if aE&1!=0{goto aH
}
aF=aE&30
aI: *_u16(a,uint32(c)+292)=uint16(aF)
E=P
aJ:aG=int32(*_i8(a,uint32(E+aB)))
if 0<aG{goto aK
}
aL:aJ=E+1
if aJ!=16{E=aJ
goto aJ
}
goto x
a:return
aH:aF=2
goto aI
aK:bJ=int32(*_i8(a,uint32(aC+E)))
aH=aG
aM: *_u16(a,uint32(c)+4)=uint16(bJ)
bK=Fn35502(m,c+288,c+4,0,1)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
aI=aH-1
if aI!=0{aH=aI
goto aM
}
goto aL
s:aL=2
goto t
v:bN=int32(*_i8(a,uint32(aC+F)))
aN=aM
aN: *_u16(a,uint32(c)+4)=uint16(bN)
bO=Fn35502(m,c+288,c+4,0,1)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
aO=aN-1
if aO!=0{aN=aO
goto aN
}
goto w
y:aQ=bR
goto z
A:aR=c+294
goto B
C:aS= -256
goto D
F:ba=(T^ -1)&1
goto ag
G:G=bT
goto H
I:W=o+10
goto J
K:v=bV
goto L
M:X=v
goto N
O:H=bW
goto P
Q:Z=U
goto R
S:aY=G
goto T
U:s=aY
goto V
W:a9=base.I32_extend8_s(base.B2i32(s!=0))
goto af
X:bY=Fn35766(m,aa+a0)
a=m.M
w=bY
goto Y
Z:ac=s
goto aa
ab:a1=c+294
goto ac
ae:a6=2
a7=1
a8=a3-a7
if a7<a8{ad=ad+a6
a3=a8
ae=ae+a6
goto ad
}
x=ab
goto e
ah:b0=int32(*_u8(a,uint32(o)+136))
*_u8(a,uint32(c+11))=uint8(b0)
af=o+72
goto ai
aj:b1=int32(*_u8(a,uint32(c)+11))
if b1!=0{goto l
}
goto ak
al: *_i32(a,uint32(I))=0
goto am
an:z=0
goto k
ao:be= -256
goto aq
ap:z=0
goto k
ar:y=bf
aO:l= *_i32(a,uint32(y)+68)
if I!=0{goto aP
}
dW= *_i64(a,uint32(l)+100)
dX= *_i64(a,uint32(bd))
dY= *_i64(a,uint32(l+108))
dZ= *_i64(a,uint32(c+260))
if dW^dX|(dY^dZ)!=0{goto f
}
d0= *_i64(a,uint32(l)+116)
d1= *_i64(a,uint32(f)+116)
d2= *_i64(a,uint32(l+124))
d3= *_i64(a,uint32(c+276))
if d0^d1|(d2^d3)!=0{goto f
}
n:z=y+72
goto k
f:bg= *_i32(a,uint32(y)+140)
if bg!=0{y=bg
goto aO
}
goto as
aP:dO= *_i64(a,uint32(l)+68)
dP= *_i64(a,uint32(f)+68)
dQ= *_i64(a,uint32(l+76))
dR= *_i64(a,uint32(c+228))
if dO^dP|(dQ^dR)!=0{goto f
}
dS= *_i64(a,uint32(l)+84)
dT= *_i64(a,uint32(f)+84)
dU= *_i64(a,uint32(l+92))
dV= *_i64(a,uint32(c+244))
if dS^dT|(dU^dV)!=0{goto f
}
ck=int32(*_u8(a,uint32(y)+136))
if ck==0{goto n
}
*_i32(a,uint32(I))=l
goto n
at:cl=Fn35527(m,l4,z)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
if l3==0{goto d
}
if l2!=0{goto aQ
}
aR:co= *_i32(a,uint32(l0)+52)
A=co
goto au
aQ:cn= *_i32(a,uint32(c)+4)
if cn!=0{goto d
}
goto aR
aS: *_u8(a,uint32(i)+136)=uint8(ai)
if 97<=uint32(t){goto aT
}
*_i32(a,uint32(A+t<<2-256))=i
goto d
g:dJ= *_i32(a,uint32(i))
dK= *_i32(a,uint32(dJ)+4)
m.T0[dK].(func(*base.Module,int32))(m,i)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
goto d
o:dI= *_i32(a,uint32(l5))
if dI<=0{goto aS
}
goto g
h:dF= *_i32(a,uint32(j))
dG= *_i32(a,uint32(dF)+4)
m.T0[dG].(func(*base.Module,int32))(m,j)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
goto d
p:dB= *_i32(a,uint32(l5))
if 0<dB{goto h
}
*_u8(a,uint32(j)+136)=uint8(ai)
ay= *_i32(a,uint32(O)+140)
if ay!=0{goto aU
}
aV: *_i32(a,uint32(O)+140)=j
goto d
m: *_i32(a,uint32(l5))=65567
goto d
av:bi=cp
goto aw
ax:bj=c+294
goto ay
az:bk= -256
goto aA
aB:i=Fn34278(m,144)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
if i==0{goto aW
}
*_i32(a,uint32(i))=25840732
ct=Fn35514(m,i+4,k)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
*_i32(a,uint32(i)+68)=0
cv=Fn35514(m,i+72,l1)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
bl=0
*_i32(a,uint32(i)+140)=bl
cx= *_i32(a,uint32(l5))
if bl<cx{goto g
}
d=Fn34278(m,136)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
if d!=0{goto aX
}
cC= *_i32(a,uint32(l5))
if 0<cC{goto g
}
aY:ak= *_i32(a,uint32(i)+68)
if ak!=0{goto aZ
}
a0: *_i32(a,uint32(i)+68)=d
if d!=0{goto o
}
*_i32(a,uint32(l5))=7
goto g
aW:cs= *_i32(a,uint32(l5))
if 0<cs{goto d
}
*_i32(a,uint32(l5))=7
goto d
aX:q=0
*_i64(a,uint32(d)+68)=q
*_i32(a,uint32(d))=25840716
*_i64(a,uint32(d)+76)=q
*_i64(a,uint32(d)+84)=q
*_i64(a,uint32(d)+92)=q
*_i64(a,uint32(d)+100)=q
*_i64(a,uint32(d)+108)=q
*_i64(a,uint32(d)+116)=q
*_i64(a,uint32(d)+124)=q
d4= *_i64(a,uint32(b)+60)
*_i64(a,uint32(d)+60)=d4
d5= *_i64(a,uint32(b)+52)
*_i64(a,uint32(d)+52)=d5
d6= *_i64(a,uint32(b)+44)
*_i64(a,uint32(d)+44)=d6
d7= *_i64(a,uint32(b)+36)
*_i64(a,uint32(d)+36)=d7
d8= *_i64(a,uint32(b)+28)
*_i64(a,uint32(d)+28)=d8
d9= *_i64(a,uint32(b)+20)
*_i64(a,uint32(d)+20)=d9
ea= *_i64(a,uint32(b)+12)
*_i64(a,uint32(d)+12)=ea
eb= *_i64(a,uint32(b)+4)
*_i64(a,uint32(d)+4)=eb
ec= *_i64(a,uint32(b)+76)
*_i64(a,uint32(d)+76)=ec
ed= *_i64(a,uint32(b)+68)
*_i64(a,uint32(d)+68)=ed
ee= *_i64(a,uint32(b)+92)
*_i64(a,uint32(d)+92)=ee
ef= *_i64(a,uint32(b)+84)
*_i64(a,uint32(d)+84)=ef
eg= *_i64(a,uint32(b)+108)
*_i64(a,uint32(d)+108)=eg
eh= *_i64(a,uint32(b)+100)
*_i64(a,uint32(d)+100)=eh
ei= *_i64(a,uint32(b)+124)
*_i64(a,uint32(d)+124)=ei
ej= *_i64(a,uint32(b)+116)
*_i64(a,uint32(d)+116)=ej
cz=int32(*_u8(a,uint32(b)+132))
*_u8(a,uint32(d)+132)=uint8(cz)
cA= *_i32(a,uint32(l5))
if cA<=0{goto aY
}
Fn33742(m,d)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
goto o
aZ:cD= *_i32(a,uint32(ak))
cE= *_i32(a,uint32(cD)+4)
m.T0[cE].(func(*base.Module,int32))(m,ak)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
goto a0
aC:p=J
a1:al=int32(*_i16(a,uint32(k)+4))
bm=int32(*_u16(a,uint32(p)+8))
if bm&1!=0{goto a2
}
am=0
cG= *_i32(a,uint32(k)+8)
if al<am{goto a3
}
K=al>>5
a4:cH= *_i32(a,uint32(p)+20)
an=base.I32_extend16_s(bm)
if an&2!=0{goto a5
}
ao=cH
a6:cI= *_i32(a,uint32(p)+12)
if an<0{goto a7
}
B=an>>5
a8:bn=0
if bn<B{goto a9
}
ap=bn
ba:bo=int32(*_u16(a,uint32(k)+4))
if bo&1!=0{D=255
goto i
}
cJ= *_i32(a,uint32(k)+8)
aq=base.I32_extend16_s(bo)
if aq<0{goto bb
}
L=aq>>5
bc:if am<L{goto bd
}
ar=L
be:bp=L-ar
if K<bp{goto bf
}
bq=bp
bg:br=0
if br<=K{goto bh
}
u=br
bi:if ao==0{goto bj
}
cK= *_i32(a,uint32(k)+16)
bs=B&(B>>31)<<1
as=ao+bs
if ap<0{goto bk
}
C=ap
bl:cM=base.B2i32(u<C)
at=base.B2i32(C<u)-cM
if u<C{goto bm
}
au=C
bn:if au<=0{D=at
goto i
}
if aq&2!=0{goto bo
}
bt=cK
bp:bu=ar<<1+bt
if bu==as{D=at
goto i
}
av=bu
bv=au+1
aw=as
bq:bw=int32(*_u16(a,uint32(av)))
bx=int32(*_u16(a,uint32(aw)))
if bw==bx{goto br
}
D=int32(uint32(bw-bx)>>15)|1
i:bB=base.I32_extend8_s(D)
bs:bC=bB
bt:if bC!=0{goto b
}
h= *_i32(a,uint32(p)+68)
cN= *_i32(a,uint32(h)+4)
cO= *_i32(a,uint32(b)+4)
if cN!=cO{goto b
}
cP= *_i32(a,uint32(h)+8)
cQ= *_i32(a,uint32(b)+8)
if cP!=cQ{goto b
}
cR= *_i32(a,uint32(h)+12)
cS= *_i32(a,uint32(b)+12)
if cR!=cS{goto b
}
cT= *_i32(a,uint32(h)+16)
cU= *_i32(a,uint32(b)+16)
if cT!=cU{goto b
}
cV= *_i32(a,uint32(h)+20)
cW= *_i32(a,uint32(b)+20)
if cV!=cW{goto b
}
cX= *_i32(a,uint32(h)+24)
cY= *_i32(a,uint32(b)+24)
if cX!=cY{goto b
}
cZ= *_i32(a,uint32(h)+28)
c0= *_i32(a,uint32(b)+28)
if cZ!=c0{goto b
}
c1= *_i32(a,uint32(h)+32)
c2= *_i32(a,uint32(b)+32)
if c1!=c2{goto b
}
c3= *_i32(a,uint32(h)+36)
c4= *_i32(a,uint32(b)+36)
if c3!=c4{goto b
}
c5= *_i32(a,uint32(h)+40)
c6= *_i32(a,uint32(b)+40)
if c5!=c6{goto b
}
c7= *_i32(a,uint32(h)+44)
c8= *_i32(a,uint32(b)+44)
if c7!=c8{goto b
}
c9= *_i32(a,uint32(h)+48)
da= *_i32(a,uint32(b)+48)
if c9!=da{goto b
}
db= *_i32(a,uint32(h)+52)
dc= *_i32(a,uint32(b)+52)
if db!=dc{goto b
}
dd= *_i32(a,uint32(h)+56)
de= *_i32(a,uint32(b)+56)
if dd!=de{goto b
}
df= *_i32(a,uint32(h)+60)
dg= *_i32(a,uint32(b)+60)
if df!=dg{goto b
}
dh= *_i32(a,uint32(h)+64)
di= *_i32(a,uint32(b)+64)
if dh==di{N=p
goto aE
}
b:bD= *_i32(a,uint32(p)+140)
if bD!=0{p=bD
goto a1
}
goto aD
a2:bC=(al^ -1)&1
goto bt
a3:K=cG
goto a4
a5:ao=p+10
goto a6
a7:B=cI
goto a8
a9:ap=B
goto ba
bb:L=cJ
goto bc
bd:ar=am
goto be
bf:bq=K
goto bg
bh:u=bq
goto bi
bj:bB=base.I32_extend8_s(base.B2i32(u!=0))
goto bs
bk:cL=Fn35766(m,as+bs)
a=m.M
C=cL
goto bl
bm:au=u
goto bn
bo:bt=c+294
goto bp
br:by=2
bz=1
bA=bv-bz
if bz<bA{av=av+by
bv=bA
aw=aw+by
goto bq
}
D=at
goto i
aF:O=J
bu:bE= *_i32(a,uint32(O)+140)
if bE!=0{O=bE
goto bu
}
j=Fn34278(m,144)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
if j==0{goto bv
}
*_i32(a,uint32(j))=25840732
dl=Fn35514(m,j+4,k)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
*_i32(a,uint32(j)+68)=0
dn=Fn35514(m,j+72,l1)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
bF=0
*_i32(a,uint32(j)+140)=bF
dp= *_i32(a,uint32(l5))
if bF<dp{goto h
}
e=Fn34278(m,136)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
if e!=0{goto bw
}
du= *_i32(a,uint32(l5))
if 0<du{goto h
}
bx:ax= *_i32(a,uint32(j)+68)
if ax!=0{goto by
}
bz: *_i32(a,uint32(j)+68)=e
if e!=0{goto p
}
*_i32(a,uint32(l5))=7
goto h
bv:dk= *_i32(a,uint32(l5))
if 0<dk{goto d
}
*_i32(a,uint32(l5))=7
goto d
bw:r=0
*_i64(a,uint32(e)+68)=r
*_i32(a,uint32(e))=25840716
*_i64(a,uint32(e)+76)=r
*_i64(a,uint32(e)+84)=r
*_i64(a,uint32(e)+92)=r
*_i64(a,uint32(e)+100)=r
*_i64(a,uint32(e)+108)=r
*_i64(a,uint32(e)+116)=r
*_i64(a,uint32(e)+124)=r
ek= *_i64(a,uint32(b)+60)
*_i64(a,uint32(e)+60)=ek
el= *_i64(a,uint32(b)+52)
*_i64(a,uint32(e)+52)=el
em= *_i64(a,uint32(b)+44)
*_i64(a,uint32(e)+44)=em
en= *_i64(a,uint32(b)+36)
*_i64(a,uint32(e)+36)=en
eo= *_i64(a,uint32(b)+28)
*_i64(a,uint32(e)+28)=eo
ep= *_i64(a,uint32(b)+20)
*_i64(a,uint32(e)+20)=ep
eq= *_i64(a,uint32(b)+12)
*_i64(a,uint32(e)+12)=eq
er= *_i64(a,uint32(b)+4)
*_i64(a,uint32(e)+4)=er
es= *_i64(a,uint32(b)+76)
*_i64(a,uint32(e)+76)=es
et= *_i64(a,uint32(b)+68)
*_i64(a,uint32(e)+68)=et
eu= *_i64(a,uint32(b)+92)
*_i64(a,uint32(e)+92)=eu
ev= *_i64(a,uint32(b)+84)
*_i64(a,uint32(e)+84)=ev
ew= *_i64(a,uint32(b)+108)
*_i64(a,uint32(e)+108)=ew
ex= *_i64(a,uint32(b)+100)
*_i64(a,uint32(e)+100)=ex
ey= *_i64(a,uint32(b)+124)
*_i64(a,uint32(e)+124)=ey
ez= *_i64(a,uint32(b)+116)
*_i64(a,uint32(e)+116)=ez
dr=int32(*_u8(a,uint32(b)+132))
*_u8(a,uint32(e)+132)=uint8(dr)
ds= *_i32(a,uint32(l5))
if ds<=0{goto bx
}
Fn33742(m,e)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
goto p
by:dv= *_i32(a,uint32(ax))
dw= *_i32(a,uint32(dv)+4)
m.T0[dw].(func(*base.Module,int32))(m,ax)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
goto bz
aU:dC= *_i32(a,uint32(ay))
dD= *_i32(a,uint32(dC)+4)
m.T0[dD].(func(*base.Module,int32))(m,ay)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
goto aV
aT: *_i32(a,uint32(A+t<<2-280))=i
goto d
}
func Fn33470(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var bt,dE,dF,dG,b,dH,dI,dJ,dK,dL,A,bu,dM,bv,B,bw int32
var au,dN,dO,aa,dP,bx,av,dQ,dR,C,ab,by,aw,bz,dS,bA int32
var dT,dU,bB,bC,e,bD,bE,g,ax,dV,i,dW,dX,bF,bG,ac int32
var ay,bH,dY,az,ad,bI,bJ,aA,bK,ae,dZ,bL,bM,bN,bO,d0 int32
var aB,aC,d1,d2,d3,d4,aD,q,d5,r,aE,d6,bP,aF,bQ,bR int32
var d7,d8,d9,ea,eb,s,ec,bS,ed,aG,bT,bU,bV,ee,ef,bW int32
var eg,t,eh,ei,ej,aH,ek,el,em,en,eo,ep,aI,eq,er,es int32
var et,eu,f,ev,o,ew,af,ex,ey,ez,eA,eB,u,ag,bX,eC int32
var eD,eE,aJ,eF,eG,eH,eI,eJ,eK,bY,eL,eM,eN,bZ,eO,b0 int32
var b1,eP,eQ,b2,aK,b3,eR,aL,ah,aM,b4,ai,eS,b5,b6,b7 int32
var b8,eT,aN,aO,d,eU,b9,ca,cb,v,cc,eV,aP,aj,aQ,cd int32
var D,eW,ce,eX,aR,aS,cf,cg,aT,ch,aU,ci,cj,ck,cl,cm int32
var E,cn,w,co,eY,aV,ak,aW,cp,F,eZ,cq,e0,aX,aY,cr int32
var cs,aZ,ct,a0,cu,cv,cw,cx,cy,G,cz,x,cA,e1,a1,al int32
var a2,cB,H,e2,cC,e3,a3,a4,cD,cE,a5,cF,a6,cG,cH,cI int32
var cJ,cK,I,j,cL,a7,cM,cN,y,cO,e4,a8,am,cP,cQ,a9 int32
var cR,J,e5,cS,e6,ba,bb,cT,cU,bc,cV,bd,cW,cX,cY,cZ int32
var c0,K,c1,e7,c2,c3,c4,c5,an,c6,z,c7,e8,be,ao,c8 int32
var c9,bf,da,L,e9,db,fa,bg,bh,dc,dd,bi,de,bj,df,dg int32
var dh,di,dj,N,O,fb,fc,P,fd,fe,ff,dk,fg,Q,fh,fi int32
var fj,R,fk,fl,fm,fn,fo,fp,fq,fr,S,fs,ft,T,fu,fv int32
var fw,dl,fx,U,fy,fz,fA,V,fB,fC,fD,fE,fF,dm,fG,fH int32
var fI,fJ,fK,fL,dn,fM,fN,fO,fP,fQ,fR,fS,fT,fU,fV,fW int32
var fX,k,do,dp,bk,fY,W,dq,ap,dr,fZ,ds,dt,du,c,l int32
var n,dv,aq,f0,bl,f1,f2,f3,f4,f5,f6,f7,bm,f8,f9,ga int32
var gb,gc,ar,dw,dx,bn,gd,ge,gf,gg,gh,gi,gj,gk,gl,gm int32
var gn,h,gp,gq,X,p,bo,gr,dy,Y,dz,bp,gs,gt,as,gu int32
var bq,gv,gw,Z,at,dA,br,dB,gx,dC,gy,gz,dD,bs,gA,gB int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_=eh,el,eG,eP,fd,fh,fk,fu,fy,fB,f3,f9,gp,gA
bt=0
dE=m.G0
dF=m.G4
if dE-dF<65536{goto H
}
dG=m.G0
b=dG-128
m.G0=b
*_i32(a,uint32(b)+124)=l2
dH= *_i32(a,uint32(l4))
if 0<dH{goto d
}
dI= *_i32(a,uint32(l3))
dJ= *_i32(a,uint32(dI)+44)
m.T0[dJ].(func(*base.Module,int32,int32,int32))(m,b+100,l3,l4)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
dL= *_i32(a,uint32(l4))
if 0<dL{goto d
}
A=b+100
bu=0
dM= *_i32(a,uint32(A)+16)
if dM<=bu{bC=bu
goto I
}
bv= *_i32(a,uint32(A))
if bv!=0{goto J
}
aa= *_i32(a,uint32(l3)+4)
dP= *_i32(a,uint32(A)+4)
bx=0
av= *_i32(a,uint32(dP+bx))
if bx<=av{goto K
}
dR= *_i32(a,uint32(aa)+12)
C=aa
ab=dR+av&2147483647
j: *_i32(a,uint32(b+124))=ab
by= *_i32(a,uint32(A)+8)
if by!=0{goto L
}
dT= *_i32(a,uint32(A)+12)
dU= *_i32(a,uint32(dT+0))
bB=dU
M: *_i32(a,uint32(l3)+12)=bB
bC=1
I:if bC==0{goto d
}
e=l0+172
bD=l0+220
bE=l0+4
g=bt
ax=bt
N:dV= *_i32(a,uint32(b)+124)
i=Fn35512(m,b+36,dV,-1)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
dX= *_i32(a,uint32(b)+44)
bF=int32(*_i16(a,uint32(b)+40))
if bF<0{goto O
}
bG=bF>>5
P:ac=8
ay=bG-ac
bH=int32(*_u16(a,uint32(i)+4))
if bH&1!=0{goto Q
}
dY= *_i32(a,uint32(i)+8)
az=base.I32_extend16_s(bH)
if az<0{goto R
}
ad=az>>5
S:if ay<ad{goto T
}
bI=ad
U:bJ=0
if bJ<=ay{goto V
}
aA=bJ
W:bK=ad-aA
if ac<bK{goto X
}
ae=bK
Y:dZ= *_i32(a,uint32(i)+16)
bL=25883184
if ac!=ae{goto Z
}
bM=1
if ae==0{aB=bM
goto o
}
if az&2!=0{goto aa
}
bN=dZ
ab:bO=aA<<1+bN
if bO==bL{aB=bM
goto o
}
d0=Fn35777(m,bO,bL,ae)
a=m.M
aB=base.B2i32(d0==0)
o:aC=aB
p: *_i32(a,uint32(b)+8)=25883184
if aC!=0{h=g
goto b
}
d1= *_i32(a,uint32(l3))
d2= *_i32(a,uint32(d1)+12)
d3=m.T0[d2].(func(*base.Module,int32)int32)(m,l3)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
if d3==0{goto ac
}
eK= *_i32(a,uint32(l1)+8)
bY=int32(*_i16(a,uint32(l1)+4))
eL=47
*_u16(a,uint32(b)+16)=uint16(eL)
eM=Fn35502(m,l1,b+16,0,1)
a=m.M
eN=m.ExcPending
if eN!=0{goto a
}
bZ=0
eO= *_i32(a,uint32(b)+44)
b0=int32(*_i16(a,uint32(b)+40))
if b0<bZ{goto ad
}
b1=b0>>5
ae:eP=Fn35560(m,eM,i,bZ,b1)
a=m.M
eQ=m.ExcPending
if eQ!=0{goto a
}
b2=0
aK=14
b3=int32(*_u16(a,uint32(l1)+4))
if b3&1!=0{goto af
}
eR= *_i32(a,uint32(l1)+8)
aL=base.I32_extend16_s(b3)
if aL<0{goto ag
}
ah=aL>>5
ah:if b2<ah{goto ai
}
aM=ah
aj:b4=ah-aM
if aK<b4{goto ak
}
ai=b4
al:eS= *_i32(a,uint32(l1)+16)
b5=25883200
if aK!=ai{goto am
}
b6=1
if ai==0{aN=b6
goto q
}
if aL&2!=0{goto an
}
b7=eS
ao:b8=aM<<1+b7
if b8==b5{aN=b6
goto q
}
eT=Fn35777(m,b8,b5,ai)
a=m.M
aN=base.B2i32(eT==0)
q:aO=aN
r: *_i32(a,uint32(b)+4)=25883200
if bY<0{goto ap
}
d=bY>>5
aq:if aO==0{goto k
}
eU= *_i32(a,uint32(l1)+8)
b9=int32(*_i16(a,uint32(l1)+4))
if b9<0{goto ar
}
ca=b9>>5
as:if ca==14{j=14
goto l
}
cb=14
v=8
cc=int32(*_u16(a,uint32(l1)+4))
if cc&1!=0{E=255
goto e
}
eV= *_i32(a,uint32(l1)+8)
aP=base.I32_extend16_s(cc)
if aP<0{goto at
}
aj=aP>>5
au:if cb<aj{goto av
}
aQ=aj
aw:cd=aj-aQ
if v<cd{goto ax
}
D=cd
ay:eW= *_i32(a,uint32(l1)+16)
ce=25883232
eX=base.B2i32(D<v)
aR=base.B2i32(v<D)-eX
if D<v{goto az
}
aS=v
aA:if aS<=0{E=aR
goto e
}
if aP&2!=0{goto aB
}
cf=eW
aC:cg=aQ<<1+cf
if cg==ce{E=aR
goto e
}
aT=cg
ch=aS+1
aU=ce
aD:ci=int32(*_u16(a,uint32(aT)))
cj=int32(*_u16(a,uint32(aU)))
if ci==cj{goto aE
}
E=int32(uint32(ci-cj)>>15)|1
e:if base.I32_extend8_s(E)==0{j=22
goto l
}
cn=14
w=6
co=int32(*_u16(a,uint32(l1)+4))
if co&1!=0{G=255
goto f
}
eY= *_i32(a,uint32(l1)+8)
aV=base.I32_extend16_s(co)
if aV<0{goto aF
}
ak=aV>>5
aG:if cn<ak{goto aH
}
aW=ak
aI:cp=ak-aW
if w<cp{goto aJ
}
F=cp
aK:eZ= *_i32(a,uint32(l1)+16)
cq=25883248
e0=base.B2i32(F<w)
aX=base.B2i32(w<F)-e0
if F<w{goto aL
}
aY=w
aM:if aY<=0{G=aX
goto f
}
if aV&2!=0{goto aN
}
cr=eZ
aO:cs=aW<<1+cr
if cs==cq{G=aX
goto f
}
aZ=cs
ct=aY+1
a0=cq
aP:cu=int32(*_u16(a,uint32(aZ)))
cv=int32(*_u16(a,uint32(a0)))
if cu==cv{goto aQ
}
G=int32(uint32(cu-cv)>>15)|1
f:if base.I32_extend8_s(G)==0{j=20
goto l
}
cz=14
x=9
cA=int32(*_u16(a,uint32(l1)+4))
if cA&1!=0{I=255
goto g
}
e1= *_i32(a,uint32(l1)+8)
a1=base.I32_extend16_s(cA)
if a1<0{goto aR
}
al=a1>>5
aS:if cz<al{goto aT
}
a2=al
aU:cB=al-a2
if x<cB{goto aV
}
H=cB
aW:e2= *_i32(a,uint32(l1)+16)
cC=25883264
e3=base.B2i32(H<x)
a3=base.B2i32(x<H)-e3
if H<x{goto aX
}
a4=x
aY:if a4<=0{I=a3
goto g
}
if a1&2!=0{goto aZ
}
cD=e2
a0:cE=a2<<1+cD
if cE==cC{I=a3
goto g
}
a5=cE
cF=a4+1
a6=cC
a1:cG=int32(*_u16(a,uint32(a5)))
cH=int32(*_u16(a,uint32(a6)))
if cG==cH{goto a2
}
I=int32(uint32(cG-cH)>>15)|1
g:if base.I32_extend8_s(I)!=0{goto s
}
j=23
l:cL= *_i32(a,uint32(l1)+8)
a7=int32(*_i16(a,uint32(l1)+4))
cM=a7>>5
if a7<0{goto a3
}
cN=cM
a4:if j!=cN{goto a5
}
c2=cL
c3=a7
c4=cM
c5=0
a6:an=c5+j
if c3<0{goto a7
}
c6=c4
a8:if an==c6{goto k
}
z=12
c7=int32(*_u16(a,uint32(l1)+4))
if c7&1!=0{N=255
goto h
}
e8= *_i32(a,uint32(l1)+8)
be=base.I32_extend16_s(c7)
if be<0{goto a9
}
ao=be>>5
ba:if an<ao{goto bb
}
c8=ao
bc:c9=0
if c9<=an{goto bd
}
bf=c9
be:da=ao-bf
if z<da{goto bf
}
L=da
bg:e9= *_i32(a,uint32(l1)+16)
db=25883296
fa=base.B2i32(L<z)
bg=base.B2i32(z<L)-fa
if L<z{goto bh
}
bh=z
bi:if bh<=0{N=bg
goto h
}
if be&2!=0{goto bj
}
dc=e9
bk:dd=bf<<1+dc
if dd==db{N=bg
goto h
}
bi=dd
de=bh+1
bj=db
bl:df=int32(*_u16(a,uint32(bi)))
dg=int32(*_u16(a,uint32(bj)))
if df==dg{goto bm
}
N=int32(uint32(df-dg)>>15)|1
h:if base.I32_extend8_s(N)==0{goto k
}
s:O=int32(*_i16(a,uint32(l1)+4))
if d!=0{goto t
}
if O&1==0{goto t
}
fb=int32(*_u8(a,uint32(l1)+4))
if fb&1!=0{goto bn
}
bo:P=0
fd=Fn35518(m,l1,P,P,P,P,P)
a=m.M
fe=m.ExcPending
if fe!=0{goto a
}
h=g
b:gp=Fn35521(m,i)
a=m.M
gq=m.ExcPending
if gq!=0{goto a
}
X=b+100
p=ax+1
bo=0
if p<bo{bs=bo
goto u
}
gr= *_i32(a,uint32(X)+16)
if gr<=p{bs=bo
goto u
}
dy= *_i32(a,uint32(X))
if dy!=0{goto bp
}
as= *_i32(a,uint32(l3)+4)
gu= *_i32(a,uint32(X)+4)
bq= *_i32(a,uint32(gu+p<<2))
if 0<=bq{goto bq
}
gw= *_i32(a,uint32(as)+12)
Z=as
at=gw+bq&2147483647
m: *_i32(a,uint32(b+124))=at
dA= *_i32(a,uint32(X)+8)
if dA!=0{goto br
}
gy= *_i32(a,uint32(X)+12)
gz= *_i32(a,uint32(gy+p<<2))
dD=gz
bs: *_i32(a,uint32(l3)+12)=dD
bs=1
u:if bs!=0{g=h
ax=p
goto N
}
d:m.G0=b+128
return
H:base.Wasm_trap_unreachable()
for{}
a:return
J:B= *_i32(a,uint32(l3)+4)
bw= *_i32(a,uint32(B)+20)
au=int32(*_u16(a,uint32(bv+0)))
if!(au<bw){dO= *_i32(a,uint32(B)+12)
C=B
ab=dO+au-bw
goto j
}
dN= *_i32(a,uint32(B)+4)
C=B
ab=dN+au
goto j
K:dQ= *_i32(a,uint32(aa)+4)
C=aa
ab=dQ+av
goto j
L:aw=int32(*_u16(a,uint32(by+0)))
bz= *_i32(a,uint32(C)+32)
if bz<=aw{goto bt
}
bA=aw
bu:bB=bA|1610612736
goto M
bt:dS= *_i32(a,uint32(C)+28)
bA=dS+(aw-bz)
goto bu
bv:gA=Fn35521(m,i)
a=m.M
gB=m.ExcPending
if gB!=0{goto a
}
goto d
c:goto bv
O:bG=dX
goto P
Q:aC=0
goto p
R:ad=dY
goto S
T:bI=ay
goto U
V:aA=bI
goto W
X:ae=ac
goto Y
Z:aC=0
goto p
aa:bN=i+6
goto ab
ac:if ax==0{goto bw
}
aI=g
bx:eq= *_i32(a,uint32(l3))
er= *_i32(a,uint32(eq)+16)
es=m.T0[er].(func(*base.Module,int32,int32,int32)int32)(m,l3,b+16,l4)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
eu= *_i32(a,uint32(l4))
if 0<eu{goto c
}
f=Fn34278(m,64)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
if f!=0{goto by
}
eD= *_i32(a,uint32(l4))
if 0<eD{goto v
}
*_i32(a,uint32(l4))=7
v:eE= *_i32(a,uint32(aI))
aJ=Fn34278(m,64)
a=m.M
eF=m.ExcPending
if eF!=0{goto a
}
if aJ!=0{goto bz
}
bA:Fn35252(m,eE,aJ,f,l4)
a=m.M
eI=m.ExcPending
if eI!=0{goto a
}
eJ= *_i32(a,uint32(l4))
if 0<eJ{goto c
}
h=aI
goto b
bw:aD=0
*_u8(a,uint32(b)+16)=uint8(aD)
q= *_i32(a,uint32(e)+8)
d5= *_i32(a,uint32(e))
if q==d5{goto bB
}
bC:s=Fn34278(m,56)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
if s==0{goto w
}
bS=0
*_i32(a,uint32(s))=bS
ed= *_i32(a,uint32(l4))
if bS<ed{goto w
}
aG=s+4
bT=int32(*_u8(a,uint32(b+16)))
if bT!=0{goto bD
}
bU=20637
bE:if bT!=0{goto bF
}
bV=20638
bG:Fn35243(m,aG,bU,bV,0,l4)
a=m.M
ee=m.ExcPending
if ee!=0{goto a
}
ef= *_i32(a,uint32(l4))
if!(0<ef){*_i32(a,uint32(s))=aG
*_i32(a,uint32(aG)+16)=20621
}
w:bW= *_i32(a,uint32(e))
*_i32(a,uint32(e))=bW+1
eg= *_i32(a,uint32(e)+4)
*_i32(a,uint32(eg+bW<<2))=s
t=s
x:if t==0{goto bH
}
ej= *_i32(a,uint32(l0)+116)
aH=Fn34278(m,64)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
if aH!=0{goto bI
}
bJ:Fn35252(m,ej,aH,t,l4)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
eo= *_i32(a,uint32(l4))
if 0<eo{goto c
}
ep= *_i32(a,uint32(t))
*_i32(a,uint32(ep)+20)=20621
aI=t
goto bx
bB:if q==8{goto bK
}
r=q<<1
bL:if r<=0{t=aD
goto x
}
aE=Fn34278(m,r<<2)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
if aE==0{t=aD
goto x
}
if q<=0{goto y
}
bP= *_i32(a,uint32(e)+8)
if q<bP{goto bM
}
aF=bP
bN:if aF<r{goto bO
}
bQ=r
bP:bR=bQ<<2
if bR==0{goto y
}
d7= *_i32(a,uint32(e)+4)
base.MemoryCopy(m,aE,d7,bR)
y:d8=int32(*_u8(a,uint32(e)+12))
if d8!=0{goto bQ
}
bR:eb=1
*_u8(a,uint32(e)+12)=uint8(eb)
*_i32(a,uint32(e)+8)=r
*_i32(a,uint32(e)+4)=aE
goto bC
bK:r=32
goto bL
bM:aF=q
goto bN
bO:bQ=aF
goto bP
bQ:d9= *_i32(a,uint32(e)+4)
Fn34280(m,d9)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
goto bR
bD:bU=20619
goto bE
bF:bV=20620
goto bG
bH: *_i32(a,uint32(l4))=7
eh=Fn35521(m,i)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
goto d
bI:el=Fn35514(m,aH,l1)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
goto bJ
by: *_i32(a,uint32(b)+32)=es
o= *_i32(a,uint32(b)+16)
ew=8
*_u16(a,uint32(f)+4)=uint16(ew)
*_i32(a,uint32(f))=26254004
af= *_i32(a,uint32(b+32))
if af==0{goto bS
}
if o< -1{goto n
}
if 0&base.B2i32(o== -1)!=0{goto n
}
if o== -1{goto bT
}
ey=int32(*_u16(a,uint32(af+o<<1)))
if ey!=0{goto n
}
u=o
ag=8
z:if u<=1023{goto bU
}
*_i32(a,uint32(f)+8)=u
bX=ag| -32
bV: *_i32(a,uint32(f)+16)=af
*_u16(a,uint32(f)+4)=uint16(bX)
*_i32(a,uint32(f)+12)=u+1
A:eC= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b))=eC
goto v
bS:ex=2
*_u16(a,uint32(f)+4)=uint16(ex)
goto A
bT:if o!= -1{u=o
ag=8
goto z
}
eA=Fn35766(m,af)
a=m.M
eB=int32(*_u16(a,uint32(f)+4))
u=eA
ag=eB
goto z
n:ez=1
*_u16(a,uint32(f)+4)=uint16(ez)
*_i64(a,uint32(f)+12)=0
goto A
bU:bX=ag&31|u<<5
goto bV
bz:eG=Fn35514(m,aJ,i)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
goto bA
ad:b1=eO
goto ae
af:aO=0
goto r
ag:ah=eR
goto ah
ai:aM=b2
goto aj
ak:ai=aK
goto al
am:aO=0
goto r
an:b7=l1+6
goto ao
ap:d=eK
goto aq
k:fm= *_i32(a,uint32(bE))
fn=Fn35250(m,fm,l1)
a=m.M
fo=m.ExcPending
if fo!=0{goto a
}
if fn==0{goto bW
}
bX:S=int32(*_i16(a,uint32(l1)+4))
if d!=0{goto B
}
if S&1==0{goto B
}
fs=int32(*_u8(a,uint32(l1)+4))
if fs&1!=0{goto bY
}
bZ:T=0
fu=Fn35518(m,l1,T,T,T,T,T)
a=m.M
fv=m.ExcPending
if fv!=0{goto a
}
h=g
goto b
ar:ca=eU
goto as
at:aj=eV
goto au
av:aQ=cb
goto aw
ax:D=v
goto ay
az:aS=D
goto aA
aB:cf=l1+6
goto aC
aE:ck=2
cl=1
cm=ch-cl
if cl<cm{aT=aT+ck
ch=cm
aU=aU+ck
goto aD
}
E=aR
goto e
aF:ak=eY
goto aG
aH:aW=cn
goto aI
aJ:F=w
goto aK
aL:aY=F
goto aM
aN:cr=l1+6
goto aO
aQ:cw=2
cx=1
cy=ct-cx
if cx<cy{aZ=aZ+cw
ct=cy
a0=a0+cw
goto aP
}
G=aX
goto f
aR:al=e1
goto aS
aT:a2=cz
goto aU
aV:H=x
goto aW
aX:a4=H
goto aY
aZ:cD=l1+6
goto a0
a2:cI=2
cJ=1
cK=cF-cJ
if cJ<cK{a5=a5+cI
cF=cK
a6=a6+cI
goto a1
}
I=a3
goto g
a3:cN=cL
goto a4
a5:y=7
cO=int32(*_u16(a,uint32(l1)+4))
if cO&1!=0{K=255
goto i
}
e4= *_i32(a,uint32(l1)+8)
a8=base.I32_extend16_s(cO)
if a8<0{goto b0
}
am=a8>>5
b1:if j<am{goto b2
}
cP=am
b3:cQ=0
if cQ<=j{goto b4
}
a9=cQ
b5:cR=am-a9
if y<cR{goto b6
}
J=cR
b7:e5= *_i32(a,uint32(l1)+16)
cS=25883282
e6=base.B2i32(J<y)
ba=base.B2i32(y<J)-e6
if J<y{goto b8
}
bb=y
b9:if bb<=0{K=ba
goto i
}
if a8&2!=0{goto ca
}
cT=e5
cb:cU=a9<<1+cT
if cU==cS{K=ba
goto i
}
bc=cU
cV=bb+1
bd=cS
cc:cW=int32(*_u16(a,uint32(bc)))
cX=int32(*_u16(a,uint32(bd)))
if cW==cX{goto cd
}
K=int32(uint32(cW-cX)>>15)|1
i:if base.I32_extend8_s(K)!=0{goto s
}
c1=int32(*_i16(a,uint32(l1)+4))
e7= *_i32(a,uint32(l1)+8)
c2=e7
c3=c1
c4=c1>>5
c5=7
goto a6
b0:am=e4
goto b1
b2:cP=j
goto b3
b4:a9=cP
goto b5
b6:J=y
goto b7
b8:bb=J
goto b9
ca:cT=l1+6
goto cb
cd:cY=2
cZ=1
c0=cV-cZ
if cZ<c0{bc=bc+cY
cV=c0
bd=bd+cY
goto cc
}
K=ba
goto i
a7:c6=c2
goto a8
a9:ao=e8
goto ba
bb:c8=an
goto bc
bd:bf=c8
goto be
bf:L=z
goto bg
bh:bh=L
goto bi
bj:dc=l1+6
goto bk
bm:dh=2
di=1
dj=de-di
if di<dj{bi=bi+dh
de=dj
bj=bj+dh
goto bl
}
N=bg
goto h
t:ff= *_i32(a,uint32(l1)+8)
if O<0{goto ce
}
dk=O>>5
cf:if uint32(d)<uint32(dk){goto cg
}
ch:R=0
fk=Fn35518(m,l1,R,R,R,R,R)
a=m.M
fl=m.ExcPending
if fl!=0{goto a
}
h=g
goto b
bn:fc=2
*_u16(a,uint32(l1)+4)=uint16(fc)
goto bo
ce:dk=ff
goto cf
cg:if!(d<=1023){*_i32(a,uint32(l1)+8)=d
fj=O|65504
*_u16(a,uint32(l1)+4)=uint16(fj)
goto ch
}
fg=O&31|d<<5
*_u16(a,uint32(l1)+4)=uint16(fg)
Q=0
fh=Fn35518(m,l1,Q,Q,Q,Q,Q)
a=m.M
fi=m.ExcPending
if fi!=0{goto a
}
h=g
goto b
ci:fD=Fn33469(m,l0,l1,l3,l4)
a=m.M
fE=m.ExcPending
if fE!=0{goto a
}
fF= *_i32(a,uint32(l4))
if 0<fF{goto c
}
if fD==0{goto cj
}
fR= *_i32(a,uint32(l3))
fS= *_i32(a,uint32(fR)+12)
fT=m.T0[fS].(func(*base.Module,int32)int32)(m,l3)
a=m.M
fU=m.ExcPending
if fU!=0{goto a
}
if fT==8{goto ck
}
gg= *_i32(a,uint32(l3))
gh= *_i32(a,uint32(gg)+12)
gi=m.T0[gh].(func(*base.Module,int32)int32)(m,l3)
a=m.M
gj=m.ExcPending
if gj!=0{goto a
}
if gi!=2{goto C
}
gk= *_i32(a,uint32(b)+124)
Fn33470(m,l0,l1,gk,l3,l4)
a=m.M
gl=m.ExcPending
if gl!=0{goto a
}
gm= *_i32(a,uint32(l4))
if 0<gm{goto c
}
C:Fn33471(m,l1,d)
a=m.M
gn=m.ExcPending
if gn!=0{goto a
}
h=g
goto b
bW:fp= *_i32(a,uint32(l0)+116)
fq=Fn35250(m,fp,l1)
a=m.M
fr=m.ExcPending
if fr!=0{goto a
}
if fq==0{goto ci
}
goto bX
B:fw= *_i32(a,uint32(l1)+8)
if S<0{goto cl
}
dl=S>>5
cm:if uint32(d)<uint32(dl){goto cn
}
co:V=0
fB=Fn35518(m,l1,V,V,V,V,V)
a=m.M
fC=m.ExcPending
if fC!=0{goto a
}
h=g
goto b
bY:ft=2
*_u16(a,uint32(l1)+4)=uint16(ft)
goto bZ
cl:dl=fw
goto cm
cn:if!(d<=1023){*_i32(a,uint32(l1)+8)=d
fA=S|65504
*_u16(a,uint32(l1)+4)=uint16(fA)
goto co
}
fx=S&31|d<<5
*_u16(a,uint32(l1)+4)=uint16(fx)
U=0
fy=Fn35518(m,l1,U,U,U,U,U)
a=m.M
fz=m.ExcPending
if fz!=0{goto a
}
h=g
goto b
cj:dm=Fn35520(m,l0+376)
a=m.M
fG=m.ExcPending
if fG!=0{goto a
}
if dm!=0{goto D
}
fH= *_i32(a,uint32(l4))
if 0<fH{goto D
}
*_i32(a,uint32(l4))=7
D:Fn35879(m,bD,dm,l4)
a=m.M
fI=m.ExcPending
if fI!=0{goto a
}
fJ= *_i32(a,uint32(l4))
if 0<fJ{goto c
}
fK= *_i32(a,uint32(l1))
fL= *_i32(a,uint32(fK)+28)
dn=m.T0[fL].(func(*base.Module,int32)int32)(m,l1)
a=m.M
fM=m.ExcPending
if fM!=0{goto a
}
if dn!=0{goto E
}
fN= *_i32(a,uint32(l4))
if 0<fN{goto E
}
*_i32(a,uint32(l4))=7
E:Fn35879(m,bD,dn,l4)
a=m.M
fO=m.ExcPending
if fO!=0{goto a
}
fP= *_i32(a,uint32(l4))
if 0<fP{goto c
}
Fn33471(m,l1,d)
a=m.M
fQ=m.ExcPending
if fQ!=0{goto a
}
h=g
goto b
ck:fV= *_i32(a,uint32(l3))
fW= *_i32(a,uint32(fV)+40)
m.T0[fW].(func(*base.Module,int32,int32,int32))(m,b+16,l3,l4)
a=m.M
fX=m.ExcPending
if fX!=0{goto a
}
k= *_i32(a,uint32(b)+24)
do=k<<6
if 67108863<uint32(k){goto cp
}
dp=do|4
cq:bk=Fn34278(m,dp)
a=m.M
fY=m.ExcPending
if fY!=0{goto a
}
if bk!=0{goto cr
}
aq=0
*_i32(a,uint32(b)+12)=aq
f0= *_i32(a,uint32(l4))
if aq<f0{bl=aq
goto F
}
*_i32(a,uint32(l4))=7
bl=aq
F:f1= *_i32(a,uint32(l3))
f2= *_i32(a,uint32(f1)+52)
f3=m.T0[f2].(func(*base.Module,int32,int32,int32,int32)int32)(m,l3,bl,k,l4)
a=m.M
f4=m.ExcPending
if f4!=0{goto a
}
f5= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=0
Fn31904(m,bE,l1,f5,l4)
a=m.M
f6=m.ExcPending
if f6!=0{goto a
}
f7= *_i32(a,uint32(l0+60))
bm=Fn34278(m,64)
a=m.M
f8=m.ExcPending
if f8!=0{goto a
}
if bm!=0{goto cs
}
ct:Fn35256(m,f7,bm,k,l4)
a=m.M
gb=m.ExcPending
if gb!=0{goto a
}
gc= *_i32(a,uint32(l4))
ar= *_i32(a,uint32(b+12))
if ar!=0{goto cu
}
cv:if gc<=0{goto C
}
goto c
cp:dp= -1
goto cq
cr: *_i32(a,uint32(bk))=k
W=bk+4
if k==0{goto G
}
dq=k&7
if dq!=0{goto cw
}
du=W
cx:if uint32((k-1)&67108863)<7{goto G
}
c=du
cy:l=2
*_u16(a,uint32(c+452))=uint16(l)
n=26254004
*_i32(a,uint32(c+448))=n
*_u16(a,uint32(c+388))=uint16(l)
*_i32(a,uint32(c+384))=n
*_u16(a,uint32(c+324))=uint16(l)
*_i32(a,uint32(c+320))=n
*_u16(a,uint32(c+260))=uint16(l)
*_i32(a,uint32(c+256))=n
*_u16(a,uint32(c+196))=uint16(l)
*_i32(a,uint32(c+192))=n
*_u16(a,uint32(c+132))=uint16(l)
*_i32(a,uint32(c+128))=n
*_u16(a,uint32(c+68))=uint16(l)
*_i32(a,uint32(c- -64))=n
*_u16(a,uint32(c+4))=uint16(l)
*_i32(a,uint32(c))=n
dv=c+512
if dv!=W+do{c=dv
goto cy
}
G: *_i32(a,uint32(b)+12)=W
bl=W
goto F
cw:ap=W
dr=dq
cz:fZ=2
*_u16(a,uint32(ap+4))=uint16(fZ)
*_i32(a,uint32(ap))=26254004
ds=ap- -64
dt=dr-1
if dt!=0{ap=ds
dr=dt
goto cz
}
du=ds
goto cx
cs:f9=Fn35514(m,bm,l1)
a=m.M
ga=m.ExcPending
if ga!=0{goto a
}
goto ct
cu:dw=ar-4
dx= *_i32(a,uint32(dw))
if dx!=0{goto cA
}
cB:Fn33742(m,dw)
a=m.M
gf=m.ExcPending
if gf!=0{goto a
}
goto cv
cA:bn=dx<<6+ar+ -64
cC:gd=Fn35521(m,bn)
a=m.M
ge=m.ExcPending
if ge!=0{goto a
}
if ar!=gd{bn=bn+ -64
goto cC
}
goto cB
bp:Y= *_i32(a,uint32(l3)+4)
dz= *_i32(a,uint32(Y)+20)
bp=int32(*_u16(a,uint32(dy+p<<1)))
if!(bp<dz){gt= *_i32(a,uint32(Y)+12)
Z=Y
at=gt+bp-dz
goto m
}
gs= *_i32(a,uint32(Y)+4)
Z=Y
at=gs+bp
goto m
bq:gv= *_i32(a,uint32(as)+4)
Z=as
at=gv+bq
goto m
br:br=int32(*_u16(a,uint32(dA+p<<1)))
dB= *_i32(a,uint32(Z)+32)
if dB<=br{goto cD
}
dC=br
cE:dD=dC|1610612736
goto bs
cD:gx= *_i32(a,uint32(Z)+28)
dC=gx+(br-dB)
goto cE
}
func Fn36011(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var o,bi,d,ad,bj,b,e,ae,af,bk,bl,p,bm,bn,ag,bo int32
var q,ah,bp,bq,br,r,ai,bs,s,aj,bt,bu,bv,t,ak,bw int32
var u,al,bx,by,bz,v,am,bA,w,an,bB,bC,bD,x,ao,bE int32
var y,ap,bF,bG,bH,z,aq,bI,A,ar,bJ,bK,bL,B,as,bM int32
var C,at,bN,bO,bP,D,au,av,aw,ax,bQ,E,ay,bR,bS,bT int32
var F,bU,bV,az,bW,G,aA,bX,bY,bZ,H,aB,b0,b1,aC,b2 int32
var i,b3,b4,aD,b5,b6,b7,aE,b8,aF,I,b9,aG,ca,aH,cb int32
var aI,J,cc,aJ,cd,aK,ce,aL,K,cf,aM,cg,ch,ci,aN,aO int32
var aP,cj,aQ,j,ck,aR,aS,cl,l,cm,L,N,O,cn,k,aT int32
var P,g,h,n,Q,co,R,S,cp,aU,T,U,cq,aV,V,W int32
var cr,cs,aW,X,ct,aX,aY,aZ,cu,a0,Y,a1,a2,cv,a3,cw int32
var cx,cy,a4,a5,a6,a7,cz,a8,Z,cA,cB,f,cC,a9,cD,aa int32
var cE,cF,ba,cG,cH,cI,bb,cJ,bc,cK,bd,be,bf,cL,cM,bg int32
var cN,ab,cO,cP,bh,cQ,ac,cR,cS,c,cT int32
var cU int64
_=cH
o=0
bi=m.G0
d=bi-272
m.G0=d
if l0!=0{goto r
}
b=27933216
s:e= -1
switch l1-24576{case 0:goto t
case 1:goto u
case 2:goto v
case 3:goto w
case 4:goto x
case 5:goto y
case 6:goto z
case 7:goto A
case 8:goto B
case 9:goto C
default:c=e
case 11:goto D
case 12:goto E
case 13:goto F
case 14:goto G
case 15:goto H
case 16:goto I
case 18:goto J
case 22:goto K
case 23:goto L
case 24:goto M
case 25:goto N
case 26:goto O
case 27:goto P
case 28:goto Q
case 29:goto R
}
a:m.G0=d+272
return c
S:Fn37790(m,9560263,9135298,905,8713451)
a=m.M
cT=m.ExcPending
if cT!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
r:ad= *_i32(a,uint32(l0))
bj=int32(*_u16(a,uint32(ad)+48))
if bj!=2{goto S
}
b=ad+48
goto s
R:bh= *_i32(a,uint32(b)+244)
if bh!=0{goto T
}
e:ac=0
if l2==ac{c=ac
goto a
}
cR=Fn35963(m,l2)
a=m.M
cS=m.ExcPending
if cS!=0{goto b
}
*_i32(a,uint32(b)+244)=cR
c=ac
goto a
Q:bg= *_i32(a,uint32(b)+248)
if bg!=0{goto U
}
V:ab=0
if l2==ab{c=ab
goto a
}
cO=Fn35963(m,l2)
a=m.M
cP=m.ExcPending
if cP!=0{goto b
}
*_i32(a,uint32(b)+248)=cO
c=ab
goto a
N:ch= *(*int32)(unsafe.Add(a,_consts[97]))
if ch==0{c=e
goto a
}
if l2!=0{goto W
}
X:aN= *_i32(a,uint32(b)+272)
if aN==0{goto Y
}
aP=aN
Z:Fn36083(m,aP,0)
a=m.M
cj=m.ExcPending
if cj!=0{goto b
}
aa:aQ=0
*_i32(a,uint32(b)+280)=aQ
*_i64(a,uint32(b)+272)=0
c=aQ
goto a
M:aK= *_i32(a,uint32(b)+240)
if aK!=0{goto ab
}
ac:if l2!=0{goto ad
}
*_i64(a,uint32(b)+236)=0
c=0
goto a
L:aH= *_i32(a,uint32(b)+232)
if aH!=0{goto ae
}
af:if l2!=0{goto ag
}
*_i64(a,uint32(b)+228)=0
c=0
goto a
K:aE= *_i32(a,uint32(b)+224)
if aE!=0{goto ah
}
ai:if l2!=0{goto aj
}
*_i64(a,uint32(b)+220)=0
c=0
goto a
H:if l2==0{c=e
goto a
}
aB= *_i32(a,uint32(b)+164)
if aB!=0{goto ak
}
al:aC=0
*_i32(a,uint32(b)+164)=aC
*_u8(a,uint32(d))=uint8(aC)
b2= *_i32(a,uint32(l2))
i=Fn36008(m,b,b2,d)
a=m.M
b3=m.ExcPending
if b3!=0{goto b
}
if l0==0{c=i
goto a
}
if i==0{c=i
goto a
}
b4=int32(*_u8(a,uint32(d)))
if b4==0{c=i
goto a
}
aD= *_i32(a,uint32(l0)+8)
if aD!=0{goto am
}
an:b6=Fn36095(m,d)
a=m.M
b7=m.ExcPending
if b7!=0{goto b
}
*_i32(a,uint32(l0)+8)=b6
c=i
goto a
C:if l0!=0{c=e
goto a
}
az= *_i32(a,uint32(b)+204)
if az!=0{goto ao
}
ap:G=0
if l2==G{H=G
goto f
}
aA=0
bX=int32(*_u8(a,uint32(l2)))
if bX==aA{H=aA
goto f
}
bY=Fn36095(m,l2)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto b
}
H=bY
f: *_i32(a,uint32(b)+204)=H
c=G
goto a
P:if l2==0{c=e
goto a
}
bV= *_i32(a,uint32(l2))
*_i32(a,uint32(b)+216)=bV
c=0
goto a
A:if l2==0{c=e
goto a
}
bU= *_i32(a,uint32(l2))
*_i32(a,uint32(b)+212)=bU
c=0
goto a
B:ax= *_i32(a,uint32(b)+196)
if ax!=0{goto aq
}
ar:E=0
if l2==E{F=E
goto g
}
ay=0
bR=int32(*_u8(a,uint32(l2)))
if bR==ay{F=ay
goto g
}
bS=Fn36095(m,l2)
a=m.M
bT=m.ExcPending
if bT!=0{goto b
}
F=bS
g: *_i32(a,uint32(b)+196)=F
c=E
goto a
D:if l2==0{c=e
goto a
}
aw= *_i32(a,uint32(l2))
if 2<uint32(aw){c=e
goto a
}
*_i32(a,uint32(b)+264)=aw
c=0
goto a
O:if l2==0{c=e
goto a
}
av= *_i32(a,uint32(l2))
if 4<uint32(av){c=e
goto a
}
*_i32(a,uint32(b)+268)=av
c=0
goto a
z:if l2==0{c=e
goto a
}
au= *_i32(a,uint32(l2))
if 4<uint32(au){c=e
goto a
}
*_i32(a,uint32(b)+256)=au
c=0
goto a
I:as= *_i32(a,uint32(b)+200)
if as!=0{goto as
}
at:C=0
if l2==C{D=C
goto h
}
at=0
bN=int32(*_u8(a,uint32(l2)))
if bN==at{D=at
goto h
}
bO=Fn36095(m,l2)
a=m.M
bP=m.ExcPending
if bP!=0{goto b
}
D=bO
h: *_i32(a,uint32(b)+200)=D
c=C
goto a
J:aq= *_i32(a,uint32(b)+208)
if aq!=0{goto au
}
av:A=0
if l2==A{B=A
goto i
}
ar=0
bJ=int32(*_u8(a,uint32(l2)))
if bJ==ar{B=ar
goto i
}
bK=Fn36095(m,l2)
a=m.M
bL=m.ExcPending
if bL!=0{goto b
}
B=bK
i: *_i32(a,uint32(b)+208)=B
c=A
goto a
G:ao= *_i32(a,uint32(b)+184)
if ao!=0{goto aw
}
ax:y=0
if l2==y{z=y
goto j
}
ap=0
bF=int32(*_u8(a,uint32(l2)))
if bF==ap{z=ap
goto j
}
bG=Fn36095(m,l2)
a=m.M
bH=m.ExcPending
if bH!=0{goto b
}
z=bG
j: *_i32(a,uint32(b)+184)=z
c=y
goto a
y:am= *_i32(a,uint32(b)+180)
if am!=0{goto ay
}
az:w=0
if l2==w{x=w
goto k
}
an=0
bB=int32(*_u8(a,uint32(l2)))
if bB==an{x=an
goto k
}
bC=Fn36095(m,l2)
a=m.M
bD=m.ExcPending
if bD!=0{goto b
}
x=bC
k: *_i32(a,uint32(b)+180)=x
c=w
goto a
x:ak= *_i32(a,uint32(b)+176)
if ak!=0{goto aA
}
aB:u=0
if l2==u{v=u
goto l
}
al=0
bx=int32(*_u8(a,uint32(l2)))
if bx==al{v=al
goto l
}
by=Fn36095(m,l2)
a=m.M
bz=m.ExcPending
if bz!=0{goto b
}
v=by
l: *_i32(a,uint32(b)+176)=v
c=u
goto a
w:ai= *_i32(a,uint32(b)+192)
if ai!=0{goto aC
}
aD:s=0
if l2==s{t=s
goto m
}
aj=0
bt=int32(*_u8(a,uint32(l2)))
if bt==aj{t=aj
goto m
}
bu=Fn36095(m,l2)
a=m.M
bv=m.ExcPending
if bv!=0{goto b
}
t=bu
m: *_i32(a,uint32(b)+192)=t
c=s
goto a
v:ag= *_i32(a,uint32(b)+188)
if ag!=0{goto aE
}
aF:q=0
if l2==q{r=q
goto n
}
ah=0
bp=int32(*_u8(a,uint32(l2)))
if bp==ah{r=ah
goto n
}
bq=Fn36095(m,l2)
a=m.M
br=m.ExcPending
if br!=0{goto b
}
r=bq
n: *_i32(a,uint32(b)+188)=r
c=q
goto a
F: *_i32(a,uint32(b)+172)=l2
c=0
goto a
E: *_i32(a,uint32(b)+168)=l2
c=0
goto a
u:af= *_i32(a,uint32(b)+164)
if af!=0{goto aG
}
aH: *_i32(a,uint32(b)+164)=l2
p=0
if l2==p{c=p
goto a
}
bm= *(*int32)(unsafe.Add(a,_consts[98]))
m.T0[bm].(func(*base.Module,int32))(m,l2)
a=m.M
bn=m.ExcPending
if bn!=0{goto b
}
c=p
goto a
t:if l2==0{c=e
goto a
}
ae= *_i32(a,uint32(l2))
if 4<uint32(ae){c=e
goto a
}
*_i32(a,uint32(b)+252)=ae
c=0
goto a
aG:bk= *(*int32)(unsafe.Add(a,_consts[99]))
m.T0[bk].(func(*base.Module,int32))(m,af)
a=m.M
bl=m.ExcPending
if bl==0{goto aH
}
b:return 0
aE:Fn36083(m,ag,0)
a=m.M
bo=m.ExcPending
if bo!=0{goto b
}
goto aF
aC:Fn36083(m,ai,0)
a=m.M
bs=m.ExcPending
if bs!=0{goto b
}
goto aD
aA:Fn36083(m,ak,0)
a=m.M
bw=m.ExcPending
if bw!=0{goto b
}
goto aB
ay:Fn36083(m,am,0)
a=m.M
bA=m.ExcPending
if bA!=0{goto b
}
goto az
aw:Fn36083(m,ao,0)
a=m.M
bE=m.ExcPending
if bE!=0{goto b
}
goto ax
au:Fn36083(m,aq,0)
a=m.M
bI=m.ExcPending
if bI!=0{goto b
}
goto av
as:Fn36083(m,as,0)
a=m.M
bM=m.ExcPending
if bM!=0{goto b
}
goto at
aq:Fn36083(m,ax,0)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto b
}
goto ar
ao:Fn36083(m,az,0)
a=m.M
bW=m.ExcPending
if bW!=0{goto b
}
goto ap
ak:b0= *(*int32)(unsafe.Add(a,_consts[99]))
m.T0[b0].(func(*base.Module,int32))(m,aB)
a=m.M
b1=m.ExcPending
if b1!=0{goto b
}
goto al
am:Fn36083(m,aD,0)
a=m.M
b5=m.ExcPending
if b5!=0{goto b
}
goto an
ah:Fn36083(m,aE,0)
a=m.M
b8=m.ExcPending
if b8!=0{goto b
}
goto ai
aj:aF= *_i32(a,uint32(l2))
*_i32(a,uint32(b)+220)=aF
I=Fn36085(m,aF,0)
a=m.M
b9=m.ExcPending
if b9!=0{goto b
}
*_i32(a,uint32(b)+224)=I
if I==0{c=e
goto a
}
aG= *_i32(a,uint32(b)+220)
if aG!=0{goto aI
}
aJ:c=0
goto a
aI:ca= *_i32(a,uint32(l2)+4)
base.MemoryCopy(m,I,ca,aG)
goto aJ
ae:Fn36083(m,aH,0)
a=m.M
cb=m.ExcPending
if cb!=0{goto b
}
goto af
ag:aI= *_i32(a,uint32(l2))
*_i32(a,uint32(b)+228)=aI
J=Fn36085(m,aI,0)
a=m.M
cc=m.ExcPending
if cc!=0{goto b
}
*_i32(a,uint32(b)+232)=J
if J==0{c=e
goto a
}
aJ= *_i32(a,uint32(b)+228)
if aJ!=0{goto aK
}
aL:c=0
goto a
aK:cd= *_i32(a,uint32(l2)+4)
base.MemoryCopy(m,J,cd,aJ)
goto aL
ab:Fn36083(m,aK,0)
a=m.M
ce=m.ExcPending
if ce!=0{goto b
}
goto ac
ad:aL= *_i32(a,uint32(l2))
*_i32(a,uint32(b)+236)=aL
K=Fn36085(m,aL,0)
a=m.M
cf=m.ExcPending
if cf!=0{goto b
}
*_i32(a,uint32(b)+240)=K
if K==0{c=e
goto a
}
aM= *_i32(a,uint32(b)+236)
if aM!=0{goto aM
}
aN:c=0
goto a
aM:cg= *_i32(a,uint32(l2)+4)
base.MemoryCopy(m,K,cg,aM)
goto aN
aO:j=Fn36095(m,l2)
a=m.M
ck=m.ExcPending
if ck!=0{goto b
}
aR=58
aS=Fn37989(m,j,aR)
a=m.M
cl=int32(*_u8(a,uint32(aS)))
if cl==aR{goto aP
}
l=0
aQ:if l!=0{goto aR
}
L=j
N=o
aS: *_i32(a,uint32(d)+4)=L
O=Fn37997(m,L)
a=m.M
*_i32(a,uint32(d))=O
cn=m.G0
k=cn-16
m.G0=k
aT=0
*_i32(a,uint32(d))=aT
if O==aT{Z=o
goto o
}
P= *_i32(a,uint32(d)+4)
g=P
h=P
aT:n=int32(*_u8(a,uint32(h)))
if n!=61{goto aU
}
aV:R=int32(*_u8(a,uint32(h+1)))
if R!=61{goto aW
}
aX:aU=h+2
T=int32(*_u8(a,uint32(aU)))
if T!=61{goto aY
}
aZ:aV=h+3
V=int32(*_u8(a,uint32(aV)))
if V!=61{goto a0
}
a1:cs=int32(*_u8(a,uint32(n)+uint32(_consts[100])))
aW=cs<<2
*_u8(a,uint32(g))=uint8(aW)
X=1
ct=int32(*_u8(a,uint32(h+X)))
aX=int32(*_i8(a,uint32(ct&127)+uint32(_consts[100])))
aY=4
aZ=aX<<(uint(aY)%32)
*_u8(a,uint32(g+X))=uint8(aZ)
cu=int32(uint32(aX)>>(uint(aY)%32))|aW
*_u8(a,uint32(g))=uint8(cu)
a0=int32(*_u8(a,uint32(aU)))
if a0==61{a7=X
goto p
}
Y=2
a1=int32(*_i8(a,uint32(a0&127)+uint32(_consts[100])))
a2=a1<<6
*_u8(a,uint32(g+Y))=uint8(a2)
cv=int32(uint32(a1)>>(uint(Y)%32))|aZ
*_u8(a,uint32(g+1))=uint8(cv)
a3=int32(*_u8(a,uint32(aV)))
if a3==61{a7=Y
goto p
}
cw=int32(*_u8(a,uint32(a3&127)+uint32(_consts[100])))
cx=cw|a2
*_u8(a,uint32(g+2))=uint8(cx)
cy= *_i32(a,uint32(d))
a4=3
a5=cy+a4
*_i32(a,uint32(d))=a5
a6=h+4
if uint32(a6)<uint32(P+O){g=g+a4
h=a6
goto aT
}
Z=a5
o:cA= *_i32(a,uint32(d)+4)
cB=0
*_u8(a,uint32(cA+Z))=uint8(cB)
aa=o
q:m.G0=k+16
if aa!=0{goto a2
}
if l0==0{goto d
}
cF= *_i32(a,uint32(l0))
ba= *_i32(a,uint32(cF)+32)
if ba==0{goto d
}
cG= *_i32(a,uint32(ba))
*_i32(a,uint32(d)+268)=0
cH=Fn36101(m,cG,7,d+268)
a=m.M
cI=m.ExcPending
if cI!=0{goto b
}
bb= *_i32(a,uint32(d)+268)
if bb==0{goto d
}
cJ= *(*int32)(unsafe.Add(a,_consts[97]))
bc=m.T0[cJ].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,bb,N,d)
a=m.M
cK=m.ExcPending
if cK!=0{goto b
}
if bc!=0{goto a3
}
d:bd= *_i32(a,uint32(b)+272)
if bd==0{goto a4
}
bf=bd
a5:Fn36083(m,bf,0)
a=m.M
cL=m.ExcPending
if cL!=0{goto b
}
a6: *_i32(a,uint32(b)+272)=N
cU= *_i64(a,uint32(d))
*_i64(a,uint32(b)+276)=cU
c=0
goto a
W:ci=int32(*_u8(a,uint32(l2)))
if ci!=0{goto aO
}
goto X
Y:aO= *_i32(a,uint32(b)+280)
if aO==0{goto aa
}
aP=aO
goto Z
aP:l=aS
goto aQ
aR:cm=0
*_u8(a,uint32(l))=uint8(cm)
L=l+1
N=j
goto aS
c:cC= *(*int32)(unsafe.Add(a,_consts[101]))
if cC==0{goto a7
}
*_i32(a,uint32(k)+4)=f
*_i32(a,uint32(k))=f
a9= -1
Fn36001(m,a9,9723596,k)
a=m.M
cD=m.ExcPending
if cD!=0{goto b
}
aa=a9
goto q
a8:cz= *_i32(a,uint32(d))
a8=cz+a7
*_i32(a,uint32(d))=a8
Z=a8
goto o
aU:Q=base.I32_extend8_s(n)
if Q<0{f=Q
goto c
}
co=int32(*_u8(a,uint32(n)+uint32(_consts[100])))
if 64<=uint32(co){f=Q
goto c
}
goto aV
aW:S=base.I32_extend8_s(R)
if S<0{f=S
goto c
}
cp=int32(*_u8(a,uint32(R)+uint32(_consts[100])))
if 63<uint32(cp){f=S
goto c
}
goto aX
aY:U=base.I32_extend8_s(T)
if U<0{f=U
goto c
}
cq=int32(*_u8(a,uint32(T)+uint32(_consts[100])))
if 63<uint32(cq){f=U
goto c
}
goto aZ
a0:W=base.I32_extend8_s(V)
if W<0{f=W
goto c
}
cr=int32(*_u8(a,uint32(V)+uint32(_consts[100])))
if 63<uint32(cr){f=W
goto c
}
goto a1
p:goto a8
a7:aa= -1
goto q
a2:Fn36083(m,j,0)
a=m.M
cE=m.ExcPending
if cE!=0{goto b
}
c=e
goto a
a3:Fn36083(m,j,0)
a=m.M
cM=m.ExcPending
if cM!=0{goto b
}
c=bc
goto a
a4:be= *_i32(a,uint32(b)+280)
if be==0{goto a6
}
bf=be
goto a5
U:Fn36084(m,bg,0)
a=m.M
cN=m.ExcPending
if cN!=0{goto b
}
goto V
T:Fn36084(m,bh,0)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto b
}
goto e
goto e
}
func Fn37035(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var at,c,b,cB,cC,T,cD,cE,a7,a8,cF,U,E,V,au,a9 int32
var ba,cG,av,W,aw,ax,cH,bb,X,bc,ay,g,h,bd,be,cI int32
var cJ,bf,bg,cK,cL,bh,bi,F,cM,cN,bj,G,Y,H,az,Z int32
var bk,bl,cO,aA,aa,aB,aC,cP,bm,ab,bn,aD,i,j,bo,cQ int32
var bp,bq,cR,cS,br,cT,bs,bt,I,cU,cV,bu,J,ac,K,aE int32
var ad,bv,bw,cW,aF,ae,aG,aH,cX,bx,af,by,aI,k,l,bz int32
var cY,bA,bB,cZ,c0,bC,c1,bD,bE,L,c2,c3,bF,N,ag,O int32
var aJ,ah,bG,bH,c4,aK,ai,aL,aM,c5,bI,aj,bJ,aN,n,o int32
var bK,c6,bL,bM,c7,c8,bN,c9,bO,bP,aO,aP,bQ,bR,aQ,p int32
var ak,q,da,db,dc,bS,bT,bU,r,aR,s,al,dd,de,df,bV int32
var bW,bX,t,aS,u,am,dg,dh,di,bY,bZ,b0,v,aT,w,an int32
var dj,dk,dl,b1,b2,b3,x,aU,y,ao,dm,dn,do,b4,b5,b6 int32
var z,aV,A,ap,dp,dq,dr,b7,b8,b9,P,ca,Q,cb,ds,cc int32
var aW,aq,cd,e,f,dt,du,d,aX,ce,B,ar,aY,cf,cg,ch int32
var aZ,ci,cj,ck,cl,R,S,cm,cn,a0,a1,co,dv,a2,cp,cq int32
var cr,a3,cs,C,D,ct,dw,cu,cv,dx,dy,cw,dz,cx,cy,as int32
var a4,cz,a5,a6,cA,dA int32
var dB,dC int64
_,_,_,_,_,_,_=dc,df,di,dl,do,dr,ds
at=0
c=m.G0
b=c+ -64
dB= *_i64(a,uint32(l1))
dC=int64(*_u32(a,uint32(l1+8)))
if dB|(dC^4294901760)!=0{goto j
}
cF=int32(*_u8(a,uint32(l1+12)))
U=cF
E=at
V=b
au=1
k:a9=10
ba=base.I32_div_u_s(U,a9)
cG=U-ba*a9|48
*_u8(a,uint32(E+(c+-4)))=uint8(cG)
av=1
W=E+av
if 9<uint32(U){U=ba
E=W
V=V+av
au=au+av
goto k
}
if 2147483646<uint32(E){F=b
goto b
}
if(V+1)&3!=0{goto l
}
bc=W
ay=b
m:if uint32(E)<3{F=ay
goto b
}
g=bc+b+56
h=ay
n:bd=3
be=h+bd
cI=int32(*_u8(a,uint32(g)))
*_u8(a,uint32(be))=uint8(cI)
cJ=int32(*_u8(a,uint32(g+bd)))
*_u8(a,uint32(h))=uint8(cJ)
bf=1
bg=2
cK=int32(*_u8(a,uint32(g+bg)))
*_u8(a,uint32(h+bf))=uint8(cK)
cL=int32(*_u8(a,uint32(g+bf)))
*_u8(a,uint32(h+bg))=uint8(cL)
bh=4
bi=h+bh
if be!=V{g=g-bh
h=bi
goto n
}
F=bi
b:cM=46
*_u8(a,uint32(F))=uint8(cM)
cN=int32(*_u8(a,uint32(l1+13)))
bj=1
G=F+bj
Y=cN
H=0
az=bj
Z=G
o:bk=10
bl=base.I32_div_u_s(Y,bk)
cO=Y-bl*bk|48
*_u8(a,uint32(H+(c+-4)))=uint8(cO)
aA=1
aa=H+aA
if 9<uint32(Y){Y=bl
H=aa
az=az+aA
Z=Z+aA
goto o
}
if 2147483646<uint32(H){I=G
goto c
}
if(Z-F)&3!=0{goto p
}
bn=aa
aD=G
q:if uint32(H)<3{I=aD
goto c
}
i=bn+b+56
j=aD
r:bo=3
cQ=int32(*_u8(a,uint32(i+bo)))
*_u8(a,uint32(j))=uint8(cQ)
bp=1
bq=2
cR=int32(*_u8(a,uint32(i+bq)))
*_u8(a,uint32(j+bp))=uint8(cR)
cS=int32(*_u8(a,uint32(i+bp)))
*_u8(a,uint32(j+bq))=uint8(cS)
br=j+bo
cT=int32(*_u8(a,uint32(i)))
*_u8(a,uint32(br))=uint8(cT)
bs=4
bt=j+bs
if br!=Z{i=i-bs
j=bt
goto r
}
I=bt
c:cU=46
*_u8(a,uint32(I))=uint8(cU)
cV=int32(*_u8(a,uint32(l1+14)))
bu=1
J=I+bu
ac=cV
K=0
aE=bu
ad=J
s:bv=10
bw=base.I32_div_u_s(ac,bv)
cW=ac-bw*bv|48
*_u8(a,uint32(K+(c+-4)))=uint8(cW)
aF=1
ae=K+aF
if 9<uint32(ac){ac=bw
K=ae
aE=aE+aF
ad=ad+aF
goto s
}
if 2147483646<uint32(K){L=J
goto d
}
if(ad-I)&3!=0{goto t
}
by=ae
aI=J
u:if uint32(K)<3{L=aI
goto d
}
k=by+b+56
l=aI
v:bz=3
cY=int32(*_u8(a,uint32(k+bz)))
*_u8(a,uint32(l))=uint8(cY)
bA=1
bB=2
cZ=int32(*_u8(a,uint32(k+bB)))
*_u8(a,uint32(l+bA))=uint8(cZ)
c0=int32(*_u8(a,uint32(k+bA)))
*_u8(a,uint32(l+bB))=uint8(c0)
bC=l+bz
c1=int32(*_u8(a,uint32(k)))
*_u8(a,uint32(bC))=uint8(c1)
bD=4
bE=l+bD
if bC!=ad{k=k-bD
l=bE
goto v
}
L=bE
d:c2=46
*_u8(a,uint32(L))=uint8(c2)
c3=int32(*_u8(a,uint32(l1+15)))
bF=1
N=L+bF
ag=c3
O=0
aJ=bF
ah=N
w:bG=10
bH=base.I32_div_u_s(ag,bG)
c4=ag-bH*bG|48
*_u8(a,uint32(O+(c+-4)))=uint8(c4)
aK=1
ai=O+aK
if 9<uint32(ag){ag=bH
O=ai
aJ=aJ+aK
ah=ah+aK
goto w
}
if 2147483646<uint32(O){aO=N
goto e
}
if(ah-L)&3!=0{goto x
}
bJ=ai
aN=N
y:if uint32(O)<3{aO=aN
goto e
}
n=bJ+b+56
o=aN
z:bK=3
c6=int32(*_u8(a,uint32(n+bK)))
*_u8(a,uint32(o))=uint8(c6)
bL=1
bM=2
c7=int32(*_u8(a,uint32(n+bM)))
*_u8(a,uint32(o+bL))=uint8(c7)
c8=int32(*_u8(a,uint32(n+bL)))
*_u8(a,uint32(o+bM))=uint8(c8)
bN=o+bK
c9=int32(*_u8(a,uint32(n)))
*_u8(a,uint32(bN))=uint8(c9)
bO=4
bP=o+bO
if ah!=bN{n=n-bO
o=bP
goto z
}
aO=bP
e:aP=aO-b
if uint32(aP)<46{goto A
}
return 0
f:if a6!=0{goto B
}
C:dA=0
*_u8(a,uint32(l0+cA))=uint8(dA)
return l0
A:a6=aP+1
cA=aP
goto f
g:da=int32(*_u8(a,uint32(l1+5)))
db=int32(*_u8(a,uint32(l1+4)))
if da|db!=0{goto D
}
if ak<0{goto E
}
bU=ak
F:r=q
aR=aQ
s=p+1
al=bU
G:dd=int32(*_u8(a,uint32(l1+7)))
de=int32(*_u8(a,uint32(l1+6)))
if dd|de!=0{goto H
}
if al<0{goto I
}
bX=al
J:t=r
aS=aR
u=s+1
am=bX
K:dg=int32(*_u8(a,uint32(l1+9)))
dh=int32(*_u8(a,uint32(l1+8)))
if dg|dh!=0{goto L
}
if am<0{goto M
}
b0=am
N:v=t
aT=aS
w=u+1
an=b0
O:dj=int32(*_u8(a,uint32(l1+11)))
dk=int32(*_u8(a,uint32(l1+10)))
if dj|dk!=0{goto P
}
if an<0{goto Q
}
b3=an
R:x=v
aU=aT
y=w+1
ao=b3
S:dm=int32(*_u8(a,uint32(l1+13)))
dn=int32(*_u8(a,uint32(l1+12)))
if dm|dn!=0{goto T
}
if ao<0{goto U
}
b6=ao
V:z=x
aV=aU
A=y+1
ap=b6
W:dp=int32(*_u8(a,uint32(l1+15)))
dq=int32(*_u8(a,uint32(l1+14)))
if dp|dq!=0{goto X
}
if ap<0{goto Y
}
b9=ap
Z:P=z
ca=aV
Q=A+1
cb=b9
aa:ds=base.B2i32(uint32(P)<uint32(Q))
if uint32(P)<uint32(Q){goto ab
}
cc=ca
ac:if uint32(P)<uint32(Q){goto ad
}
aW=P
ae:if uint32(aW)<2{goto af
}
aq=cc
ag:cd=aq+aW
e=b
f=at
ah:if aq==f{goto ai
}
if f==0{d=e
goto h
}
if base.B2i32(f==cd)&base.B2i32(0<=aq)!=0{d=e
goto h
}
du=58
*_u8(a,uint32(e))=uint8(du)
d=e+1
h:aX=1
ce=l1+f<<(uint(aX)%32)
B=int32(*_u8(a,uint32(ce)))
ar=int32(*_u8(a,uint32(ce+aX)))
aY=ar&15
if uint32(aY)<10{goto aj
}
cf=aY+87
ak: *_u8(a,uint32(b)+60)=uint8(cf)
if uint32(ar|B<<8)<16{R=aX
S=d
goto a
}
cg=int32(uint32(ar)>>4)
if uint32(ar)<160{goto al
}
ch=cg+87
am: *_u8(a,uint32(b)+61)=uint8(ch)
if B==0{goto an
}
aZ=B&15
if uint32(aZ)<10{goto ao
}
ci=aZ+87
ap: *_u8(a,uint32(b)+62)=uint8(ci)
if uint32(B)<16{goto aq
}
cj=4
ck=int32(uint32(B)>>(uint(cj)%32))
if uint32(B)<160{goto ar
}
cl=ck+87
as: *_u8(a,uint32(b)+63)=uint8(cl)
R=cj
S=d+3
a:cm=S-d
cn=(cm+1)&3
if cn!=0{goto at
}
a3=d
cs=R
au:if uint32(cm)<3{as=a3
a4=f
goto i
}
C=a3
D=cs+(c+ -8)
av:ct=3
dw=int32(*_u8(a,uint32(D+ct)))
*_u8(a,uint32(C))=uint8(dw)
cu=1
cv=2
dx=int32(*_u8(a,uint32(D+cv)))
*_u8(a,uint32(C+cu))=uint8(dx)
dy=int32(*_u8(a,uint32(D+cu)))
*_u8(a,uint32(C+cv))=uint8(dy)
cw=C+ct
dz=int32(*_u8(a,uint32(D)))
*_u8(a,uint32(cw))=uint8(dz)
cx=4
cy=C+cx
if cw!=S{C=cy
D=D-cx
goto av
}
as=cy
a4=f
i:cz=a4+1
if cz<8{e=as
f=cz
goto ah
}
a5=as-b
if uint32(a5)<46{a6=a5
cA=a5
goto f
}
return 0
aw:if T!=0{goto ax
}
bQ=2
ay:bR=0
aQ= -1
p=bQ
ak=base.B2i32(T!=bR)
q=bR
goto g
j:cB=int32(*_u8(a,uint32(l1+1)))
cC=int32(*_u8(a,uint32(l1)))
T=cB|cC
cD=int32(*_u8(a,uint32(l1+3)))
cE=int32(*_u8(a,uint32(l1+2)))
if cD|cE==0{goto aw
}
a7= -1
if T!=0{goto az
}
a8=0
aA:aQ=a8
p=at
ak=a7
q=base.B2i32(T==0)
goto g
az:a8=a7
goto aA
l:aw=0
ax=c+ -5
aB:cH=int32(*_u8(a,uint32(W+ax)))
*_u8(a,uint32(aw+b))=uint8(cH)
bb=1
X=aw+bb
if au&3!=X{aw=X
ax=ax-bb
goto aB
}
bc=W-X
ay=X+b
goto m
p:aB=0
aC=c+ -5
aC:cP=int32(*_u8(a,uint32(aa+aC)))
*_u8(a,uint32(aB+G))=uint8(cP)
bm=1
ab=aB+bm
if az&3!=ab{aB=ab
aC=aC-bm
goto aC
}
bn=aa-ab
aD=ab+G
goto q
t:aG=0
aH=c+ -5
aD:cX=int32(*_u8(a,uint32(ae+aH)))
*_u8(a,uint32(aG+J))=uint8(cX)
bx=1
af=aG+bx
if aE&3!=af{aG=af
aH=aH-bx
goto aD
}
by=ae-af
aI=af+J
goto u
x:aL=0
aM=c+ -5
aE:c5=int32(*_u8(a,uint32(ai+aM)))
*_u8(a,uint32(aL+N))=uint8(c5)
bI=1
aj=aL+bI
if aJ&3!=aj{aL=aj
aM=aM-bI
goto aE
}
bJ=ai-aj
aN=aj+N
goto y
ax:bQ=1
goto ay
D:dc=base.B2i32(uint32(q)<uint32(p))
if uint32(q)<uint32(p){goto aF
}
bS=q
aG:if uint32(q)<uint32(p){goto aH
}
bT=aQ
aI:r=bS
aR=bT
s=0
al= -1
goto G
aF:bS=p
goto aG
aH:bT=ak
goto aI
E:bU=2
goto F
H:df=base.B2i32(uint32(r)<uint32(s))
if uint32(r)<uint32(s){goto aJ
}
bV=r
aK:if uint32(r)<uint32(s){goto aL
}
bW=aR
aM:t=bV
aS=bW
u=0
am= -1
goto K
aJ:bV=s
goto aK
aL:bW=al
goto aM
I:bX=3
goto J
L:di=base.B2i32(uint32(t)<uint32(u))
if uint32(t)<uint32(u){goto aN
}
bY=t
aO:if uint32(t)<uint32(u){goto aP
}
bZ=aS
aQ:v=bY
aT=bZ
w=0
an= -1
goto O
aN:bY=u
goto aO
aP:bZ=am
goto aQ
M:b0=4
goto N
P:dl=base.B2i32(uint32(v)<uint32(w))
if uint32(v)<uint32(w){goto aR
}
b1=v
aS:if uint32(v)<uint32(w){goto aT
}
b2=aT
aU:x=b1
aU=b2
y=0
ao= -1
goto S
aR:b1=w
goto aS
aT:b2=an
goto aU
Q:b3=5
goto R
T:do=base.B2i32(uint32(x)<uint32(y))
if uint32(x)<uint32(y){goto aV
}
b4=x
aW:if uint32(x)<uint32(y){goto aX
}
b5=aU
aY:z=b4
aV=b5
A=0
ap= -1
goto W
aV:b4=y
goto aW
aX:b5=ao
goto aY
U:b6=6
goto V
X:dr=base.B2i32(uint32(z)<uint32(A))
if uint32(z)<uint32(A){goto aZ
}
b7=z
a0:if uint32(z)<uint32(A){goto a1
}
b8=aV
a2:P=b7
ca=b8
Q=0
cb= -1
goto aa
aZ:b7=A
goto a0
a1:b8=ap
goto a2
Y:b9=7
goto Z
ab:cc=cb
goto ac
ad:aW=Q
goto ae
af:aq= -1
goto ag
ai:dt=14906
*_u16(a,uint32(e))=uint16(dt)
as=e+2
a4=cd-1
goto i
aj:cf=aY|48
goto ak
al:ch=cg|48
goto am
an:R=2
S=d+1
goto a
ao:ci=aZ|48
goto ap
aq:R=3
S=d+2
goto a
ar:cl=ck|48
goto as
at:a0=d
a1=R
co=cn
a3:dv=int32(*_u8(a,uint32(a1+(c+-5))))
*_u8(a,uint32(a0))=uint8(dv)
a2=1
cp=a0+a2
cq=a1-a2
cr=co-a2
if cr!=0{a0=cp
a1=cq
co=cr
goto a3
}
a3=cp
cs=cq
goto au
B:base.MemoryCopy(m,l0,b,a6)
goto C
}
func Fn37385(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int64,l5 int32,l6 int32)int64{a:=m.M
var af,aG,ag,f7,cv,f8,b,f9,cw,cx,aH,ga,cy,gb,gc,gd int32
var Y,ge,cz,cA,cB,gf,aI,cC,gg,cD,cE,cF,gh,aJ,gi,gj int32
var cG,cH,cI,gk,aK,gl,gm,cJ,cK,cL,gn,aL,gp,cM,cN,cO int32
var gq,aM,gr,gs,cP,cQ,cR,gt,aN,gu,gv,cS,cT,gw,aO,gx int32
var cU,cV,gy,aP,gz,cW,cX,gA,aQ,gB,cY,cZ,c0,gC,aR,aS int32
var gD,c1,c2,c3,gE,aT,ah,aU,gF,c4,c5,c6,gG,aV,gH,c7 int32
var c8,c9,gI,aW,gJ,da,db,dc,gK,aX,gL,gM,dd,de,gN,aY int32
var gO,df,dg,gP,aZ,ai,gQ,gR,gS,dh,di,dj,dk,gT,dl,gU int32
var gV,gW,dm,gX,d,w,gY,gZ,g0,g1,g2,a0,dn,a1,g3,I int32
var aj,h,ak,l,do,J,a2,g4,a3,a4,al,g5,g6,dp,g7,K int32
var x,y,dq,dr,ds,r,s,z,dt,du,dv,dw,dx,dy,dz,A int32
var dA,dB,g8,g9,am,a5,ha,hb,hc,dC,hd,he,hf,hg,B,hh int32
var hi,hj,hk,a6,dD,a7,hl,L,an,i,ao,n,dE,N,a8,hm int32
var a9,ba,ap,hn,ho,dF,hp,O,C,D,dG,dH,dI,t,u,E int32
var dJ,dK,dL,dM,dN,dO,dP,F,dQ,dR,hq,hr,j,dS,hs,aq int32
var ht,bb,dT,hu,P,hv,hw,hx,hy,dU,o,hz,bc,hA,dV,hB int32
var bd,be,dW,dX,dY,dZ,ar,as,at,bf,Q,hC,hD,hE,k,d0 int32
var hF,au,hG,bg,d1,hH,R,hI,hJ,hK,hL,d2,p,hM,bh,hN int32
var d3,hO,bi,bj,d4,d5,d6,d7,av,aw,ax,bk,S,hP,hQ,hR int32
var d8,bl,d9,ea,eb,T,Z,hS,hT,bm,ec,ed,ee,hU,U,bn int32
var bo,ef,eg,G,eh,hV,ay,c,hW,hX,ei,ej,bp,hY,hZ,ek int32
var h0,h1,el,h2,h3,em,en,h4,bq,h5,eo,h6,h7,h8,h9,ep int32
var eq,ia,br,er,ib,ic,id,ie,es,ig,ih,et,ii,ij,eu,ik int32
var il,im,in,bs,io,ip,bt,iq,ir,is,it,iu,iv,iw,ix,e int32
var iy,iz,ev,iA,ew,iB,ex,bu,iC,ey,ez,iD,az,iE,iF,eA int32
var iG,iH,eB,iI,eC,eD,iJ,bv,iK,eE,eF,iL,bw,iM,iN,iO int32
var iP,iQ,eG,eH,eI,iR,aa,iS,bx,eJ,eK,V,ab,iT,iU,by int32
var eL,eM,eN,iV,W,eO,bz,bA,eP,eQ,H,eR,iW,aA,f,eS int32
var iX,eT,eU,eV,iY,bB,eW,iZ,i0,eX,i1,eY,eZ,bC,i2,e0 int32
var i3,i4,i5,e1,e2,e3,i6,bD,e4,e5,i7,i8,i9,ja,jb,jc int32
var jd,e6,e7,e8,je,bE,jf,jg,v,bF,e9,q,ac,aB,aC,ad int32
var jh,bG,ae,aD,fa int32
var ji,jj,fb,bH,bI,jk,fc,X,bJ,fd,jl,bK,fe,jm,bL,ff int64
var jn,bM,fg,jo,bN,fh,jp,bO,fi,jq,bP,fj,jr,bQ,fk,js int64
var bR,fl,jt,bS,fm,ju,bT,fn,jv,bU,fo,jw,bV,fp,jx,bW int64
var fq,jy,bX,fr,jz,bY,fs,jA,ft,fu,fv,jB,jC,fw,fx,fy int64
var fz,fA,fB,fC,fD,fE,fF,fG,jD,jE,jF,aE,jG,bZ,fH,jH int64
var jI,b0,fI,b1,jJ,jK,b2,fJ,jL,jM,b3,jN,b4,fK,jO,jP int64
var b5,b6,fL,jQ,jR,jS,fM,fN,jT,b7,fO,jU,fP,jV,jW,b8 int64
var fQ,jX,jY,b9,jZ,ca,fR,j0,j1,cb,j2,cc,fS,j3,j4,cd int64
var fT,aF,ce,fU,j5,fV,cf,j6,cg,fW,j7,ch,fX,j8,j9,ci int64
var cj,fY,ka,kb,ck,cl,fZ,kc,cm,f0,kd,cn,co,f1,f2,f3 int64
var ke,cp,cq,f4,kf,cr,cs,kg,f5,ct,kh,cu,f6,ki,g int64
_,_,_,_=g4,hm,hv,hI
af=m.G0
aG=af+ -64
m.G0=aG
if l3!=0{goto bb
}
ag=46
bc:if l2!=0{goto bd
}
cv=Fn37363(m,l1,base.I64_extend_i32_u(ag),af+-48,l6)
a=m.M
f8=m.ExcPending
if f8!=0{goto b
}
if cv==0{goto j
}
b=cv
be:f9=int32(*_u8(a,uint32(b)))
if f9!=1{goto z
}
bH= *_i64(a,uint32(b)+16)
bI=bH+4
if uint64(bI)<uint64(bH){goto z
}
jk= *_i64(a,uint32(b)+8)
if uint64(bI)<=uint64(jk){goto bf
}
z:cw=0
*_u8(a,uint32(b))=uint8(cw)
aH=cw
A:ga= *_i32(a,uint32(aH))
if l3!=0{goto bg
}
cy=9844231
bh:gb= *_i32(a,uint32(cy))
if ga!=gb{goto bi
}
X=0
*_i64(a,uint32(l0)+32)=X
*_i64(a,uint32(l0)+20)=X
*_i32(a,uint32(l0)+16)= -1
Y=0
*_u16(a,uint32(l0)+12)=uint16(Y)
*_i32(a,uint32(l0)+8)=656191
*_i64(a,uint32(l0))=281474976710656
*_i64(a,uint32(l0)+40)=X
*_i64(a,uint32(l0)+48)=X
*_i64(a,uint32(l0)+56)=X
*_u16(a,uint32(l0)+64)=uint16(Y)
*_i32(a,uint32(l0)+88)=Y
*_u16(a,uint32(l0)+84)=uint16(Y)
*_i32(a,uint32(l0)+80)=Y
*_i64(a,uint32(l0)+72)=X
*_i32(a,uint32(l0)+68)= -2118778880
if l3!=0{goto bj
}
ge=int32(*_u8(a,uint32(b)))
if ge!=1{goto B
}
bJ= *_i64(a,uint32(b)+16)
if 18446744073709551613<uint64(bJ){goto B
}
fd=bJ+2
jl= *_i64(a,uint32(b)+8)
if uint64(fd)<=uint64(jl){goto bk
}
B:cz=0
*_u8(a,uint32(b))=uint8(cz)
aI=cz
C:cC=aI&65535
bl: *_u16(a,uint32(l0)+8)=uint16(cC)
gg=int32(*_u8(a,uint32(b)))
if gg!=1{goto D
}
bK= *_i64(a,uint32(b)+16)
if 18446744073709551613<uint64(bK){goto D
}
fe=bK+2
jm= *_i64(a,uint32(b)+8)
if uint64(fe)<=uint64(jm){goto bm
}
D:cD=0
*_u8(a,uint32(b))=uint8(cD)
aJ=cD
E:gi=aJ&65535
*_u16(a,uint32(l0)+10)=uint16(gi)
gj=int32(*_u8(a,uint32(b)))
if gj!=1{goto F
}
bL= *_i64(a,uint32(b)+16)
if 18446744073709551613<uint64(bL){goto F
}
ff=bL+2
jn= *_i64(a,uint32(b)+8)
if uint64(ff)<=uint64(jn){goto bn
}
F:cG=0
*_u8(a,uint32(b))=uint8(cG)
aK=cG
G:gl=aK&65535
*_u16(a,uint32(l0)+12)=uint16(gl)
gm=int32(*_u8(a,uint32(b)))
if gm!=1{goto H
}
bM= *_i64(a,uint32(b)+16)
if 18446744073709551613<uint64(bM){goto H
}
fg=bM+2
jo= *_i64(a,uint32(b)+8)
if uint64(fg)<=uint64(jo){goto bo
}
H:cJ=0
*_u8(a,uint32(b))=uint8(cJ)
aL=cJ
I: *_i32(a,uint32(l0)+16)=aL&65535
gp=int32(*_u8(a,uint32(b)))
if gp!=1{goto J
}
bN= *_i64(a,uint32(b)+16)
if 18446744073709551613<uint64(bN){goto J
}
fh=bN+2
jp= *_i64(a,uint32(b)+8)
if uint64(fh)<=uint64(jp){goto bp
}
J:cM=0
*_u8(a,uint32(b))=uint8(cM)
aM=cM
K:gr=aM&65535
*_u16(a,uint32(l0)+20)=uint16(gr)
gs=int32(*_u8(a,uint32(b)))
if gs!=1{goto L
}
bO= *_i64(a,uint32(b)+16)
if 18446744073709551613<uint64(bO){goto L
}
fi=bO+2
jq= *_i64(a,uint32(b)+8)
if uint64(fi)<=uint64(jq){goto bq
}
L:cP=0
*_u8(a,uint32(b))=uint8(cP)
aN=cP
M:gu=aN&65535
*_u16(a,uint32(l0)+22)=uint16(gu)
gv=int32(*_u8(a,uint32(b)))
if gv!=1{goto N
}
bP= *_i64(a,uint32(b)+16)
if 18446744073709551611<uint64(bP){goto N
}
fj=bP+4
jr= *_i64(a,uint32(b)+8)
if uint64(fj)<=uint64(jr){goto br
}
N:cS=0
*_u8(a,uint32(b))=uint8(cS)
aO=cS
O: *_i32(a,uint32(l0)+24)=aO
gx=int32(*_u8(a,uint32(b)))
if gx!=1{goto P
}
bQ= *_i64(a,uint32(b)+16)
if 18446744073709551611<uint64(bQ){goto P
}
fk=bQ+4
js= *_i64(a,uint32(b)+8)
if uint64(fk)<=uint64(js){goto bs
}
P:cU=0
*_u8(a,uint32(b))=uint8(cU)
aP=cU
Q: *_i64(a,uint32(l0)+32)=base.I64_extend_i32_u(aP)
gz=int32(*_u8(a,uint32(b)))
if gz!=1{goto R
}
bR= *_i64(a,uint32(b)+16)
if 18446744073709551611<uint64(bR){goto R
}
fl=bR+4
jt= *_i64(a,uint32(b)+8)
if uint64(fl)<=uint64(jt){goto bt
}
R:cW=0
*_u8(a,uint32(b))=uint8(cW)
aQ=cW
S: *_i64(a,uint32(l0)+40)=base.I64_extend_i32_u(aQ)
gB=int32(*_u8(a,uint32(b)))
if gB!=1{goto T
}
bS= *_i64(a,uint32(b)+16)
if 18446744073709551613<uint64(bS){goto T
}
fm=bS+2
ju= *_i64(a,uint32(b)+8)
if uint64(fm)<=uint64(ju){goto bu
}
T:cY=0
*_u8(a,uint32(b))=uint8(cY)
aR=cY
U:aS=aR&65535
gD=int32(*_u8(a,uint32(b)))
if gD!=1{goto V
}
bT= *_i64(a,uint32(b)+16)
if 18446744073709551613<uint64(bT){goto V
}
fn=bT+2
jv= *_i64(a,uint32(b)+8)
if uint64(fn)<=uint64(jv){goto bv
}
V:c1=0
*_u8(a,uint32(b))=uint8(c1)
aT=c1
W:ah=aT&65535
if l3!=0{goto bw
}
gF=int32(*_u8(a,uint32(b)))
if gF!=1{goto X
}
bU= *_i64(a,uint32(b)+16)
if 18446744073709551613<uint64(bU){goto X
}
fo=bU+2
jw= *_i64(a,uint32(b)+8)
if uint64(fo)<=uint64(jw){goto bx
}
X:c4=0
*_u8(a,uint32(b))=uint8(c4)
aV=c4
Y:gH=int32(*_u8(a,uint32(b)))
if gH!=1{goto Z
}
bV= *_i64(a,uint32(b)+16)
if 18446744073709551613<uint64(bV){goto Z
}
fp=bV+2
jx= *_i64(a,uint32(b)+8)
if uint64(fp)<=uint64(jx){goto by
}
Z:c7=0
*_u8(a,uint32(b))=uint8(c7)
aW=c7
aa: *_i32(a,uint32(l0)+60)=aW&65535
gJ=int32(*_u8(a,uint32(b)))
if gJ!=1{goto ab
}
bW= *_i64(a,uint32(b)+16)
if 18446744073709551613<uint64(bW){goto ab
}
fq=bW+2
jy= *_i64(a,uint32(b)+8)
if uint64(fq)<=uint64(jy){goto bz
}
ab:da=0
*_u8(a,uint32(b))=uint8(da)
aX=da
ac:gL=aX&65535
*_u16(a,uint32(l0)+64)=uint16(gL)
gM=int32(*_u8(a,uint32(b)))
if gM!=1{goto ad
}
bX= *_i64(a,uint32(b)+16)
if 18446744073709551611<uint64(bX){goto ad
}
fr=bX+4
jz= *_i64(a,uint32(b)+8)
if uint64(fr)<=uint64(jz){goto bA
}
ad:dd=0
*_u8(a,uint32(b))=uint8(dd)
aY=dd
ae: *_i32(a,uint32(l0)+68)=aY
gO=int32(*_u8(a,uint32(b)))
if gO!=1{goto af
}
bY= *_i64(a,uint32(b)+16)
if 18446744073709551611<uint64(bY){goto af
}
fs=bY+4
jA= *_i64(a,uint32(b)+8)
if uint64(fs)<=uint64(jA){goto bB
}
af:df=0
*_u8(a,uint32(b))=uint8(df)
aZ=df
ag:ai=aV&65535
ft=base.I64_extend_i32_u(aZ)
bC: *_i64(a,uint32(l0)+72)=ft
gQ=int32(*_u8(a,uint32(b)))
if gQ==0{goto bD
}
dh=0
*_i32(a,uint32(l0)+56)=dh
*_i64(a,uint32(l0)+48)=0
di=int32(*_u16(a,uint32(l0)+12))
dj=1
if di&64!=0{goto bE
}
dk=dj
bF:gT=(dh-di&dj)&dk
*_u16(a,uint32(l0)+84)=uint16(gT)
dl=ah+aS+ai
fv=base.I64_extend_i32_u(dl)
if l2!=0{goto bG
}
if b!=0{goto bH
}
bI:dm=Fn37363(m,l1,fv,0,l6)
a=m.M
gX=m.ExcPending
if gX!=0{goto b
}
if dm==0{goto j
}
d=dm
bJ:if aS==0{goto o
}
w=Fn37436(m,d,l1,aS,1,l6)
a=m.M
gY=m.ExcPending
if gY!=0{goto b
}
*_i32(a,uint32(l0)+48)=w
if w==0{goto bK
}
g2=int32(*_u8(a,uint32(l0)+13))
if g2&8==0{goto o
}
a0=0
if w==a0{goto bL
}
dn= *_i32(a,uint32(w)+8)
if dn==0{goto bM
}
dA=dn
bN:dB=dA
bO:if dB!=5{goto o
}
if l6!=0{goto bP
}
bQ:fy= -1
if l2!=0{g=fy
goto a
}
if d!=0{goto bR
}
bS:g=fy
a:m.G0=aG- -64
return g
bb:ag=30
goto bc
p:iq=int32(*_u8(a,uint32(d)))
if iq==0{goto bT
}
if l2==0{goto bU
}
bV:if l3==0{goto q
}
iv=int32(*_u8(a,uint32(l0)+12))
if iv&8==0{goto q
}
aF= -1
iw=Fn37499(m,l1,l4,1)
a=m.M
ix=m.ExcPending
if ix!=0{goto b
}
if iw!=0{g=aF
goto a
}
e=Fn37363(m,l1,24,af+-48,l6)
a=m.M
iy=m.ExcPending
if iy!=0{goto b
}
if e==0{g=aF
goto a
}
iz=int32(*_u8(a,uint32(e)))
if iz!=1{goto ah
}
ce= *_i64(a,uint32(e)+16)
fU=ce+4
if uint64(fU)<uint64(ce){goto ah
}
j5= *_i64(a,uint32(e)+8)
if uint64(fU)<=uint64(j5){goto bW
}
ah:ev=0
*_u8(a,uint32(e))=uint8(ev)
ew=ev
bX:iB= *_i32(a,uint32(ew))
if iB==134695760{goto bY
}
bZ:iC=int32(*_u8(a,uint32(e)))
if iC!=1{goto ai
}
cg= *_i64(a,uint32(e)+16)
if 18446744073709551611<uint64(cg){goto ai
}
fW=cg+4
j7= *_i64(a,uint32(e)+8)
if uint64(fW)<=uint64(j7){goto b0
}
ai:ey=0
*_u8(a,uint32(e))=uint8(ey)
az=ey
aj:if bt!=0{goto b1
}
iI=int32(*_u8(a,uint32(e)))
if iI!=1{goto ak
}
cl= *_i64(a,uint32(e)+16)
if 18446744073709551611<uint64(cl){goto ak
}
fZ=cl+4
kc= *_i64(a,uint32(e)+8)
if uint64(fZ)<=uint64(kc){goto b2
}
ak:eC=0
*_u8(a,uint32(e))=uint8(eC)
bv=eC
al:iK=int32(*_u8(a,uint32(e)))
if iK!=1{goto am
}
cm= *_i64(a,uint32(e)+16)
if 18446744073709551611<uint64(cm){goto am
}
f0=cm+4
kd= *_i64(a,uint32(e)+8)
if uint64(f0)<=uint64(kd){goto b3
}
am:eE=0
*_u8(a,uint32(e))=uint8(eE)
bw=eE
an:cn=base.I64_extend_i32_u(bv)
co=base.I64_extend_i32_u(bw)
b4:iM=int32(*_u8(a,uint32(e)))
if iM==0{goto b5
}
if e!=0{goto b6
}
b7:eG= *_i32(a,uint32(l0)+24)
if az!=eG{goto b8
}
eH=0
b9:if eH!=0{goto ao
}
f1= *_i64(a,uint32(d8))
if base.B2i32(f1!=0)&base.B2i32(cn!=f1)!=0{goto ao
}
f2= *_i64(a,uint32(l0)+40)
if f2==0{goto ap
}
if co==f2{goto ap
}
ao:eI=21
if l6!=0{goto ca
}
cb:g=aF
goto a
j:g= -1
goto a
bd:f7=int32(*_u8(a,uint32(l2)))
if f7==1{goto cc
}
fb=0
cd:if uint64(base.I64_extend_i32_u(ag))<=uint64(fb){b=l2
goto be
}
if l6!=0{goto ce
}
cf:g= -1
goto a
cc:ji= *_i64(a,uint32(l2)+8)
jj= *_i64(a,uint32(l2)+16)
fb=ji-jj
goto cd
ce: *_i32(a,uint32(l6)+4)=0
*_i32(a,uint32(l6))=19
goto cf
b:return 0
bf:cx= *_i32(a,uint32(b)+4)
if cx!=0{*_i64(a,uint32(b)+16)=bI
aH=cx+base.I32_wrap_i64(bH)
goto A
}
aH=0
goto A
bg:cy=9844226
goto bh
bi:if l6!=0{goto cg
}
ch:fc= -1
if l2!=0{g=fc
goto a
}
if b!=0{goto ci
}
cj:g=fc
goto a
cg: *_i32(a,uint32(l6)+4)=0
*_i32(a,uint32(l6))=19
goto ch
ci:gc=int32(*_u8(a,uint32(b)+1))
if gc==1{goto ck
}
cl:Fn38023(m,b)
a=m.M
goto cj
ck:gd= *_i32(a,uint32(b)+4)
Fn38023(m,gd)
a=m.M
goto cl
bj:cC=0
goto bl
bk:cA=0
cB= *_i32(a,uint32(b)+4)
if cB==cA{aI=cA
goto C
}
*_i64(a,uint32(b)+16)=fd
gf=int32(*_u16(a,uint32(cB+base.I32_wrap_i64(bJ))))
aI=gf
goto C
bm:cE=0
cF= *_i32(a,uint32(b)+4)
if cF==cE{aJ=cE
goto E
}
*_i64(a,uint32(b)+16)=fe
gh=int32(*_u16(a,uint32(cF+base.I32_wrap_i64(bK))))
aJ=gh
goto E
bn:cH=0
cI= *_i32(a,uint32(b)+4)
if cI==cH{aK=cH
goto G
}
*_i64(a,uint32(b)+16)=ff
gk=int32(*_u16(a,uint32(cI+base.I32_wrap_i64(bL))))
aK=gk
goto G
bo:cK=0
cL= *_i32(a,uint32(b)+4)
if cL==cK{aL=cK
goto I
}
*_i64(a,uint32(b)+16)=fg
gn=int32(*_u16(a,uint32(cL+base.I32_wrap_i64(bM))))
aL=gn
goto I
bp:cN=0
cO= *_i32(a,uint32(b)+4)
if cO==cN{aM=cN
goto K
}
*_i64(a,uint32(b)+16)=fh
gq=int32(*_u16(a,uint32(cO+base.I32_wrap_i64(bN))))
aM=gq
goto K
bq:cQ=0
cR= *_i32(a,uint32(b)+4)
if cR==cQ{aN=cQ
goto M
}
*_i64(a,uint32(b)+16)=fi
gt=int32(*_u16(a,uint32(cR+base.I32_wrap_i64(bO))))
aN=gt
goto M
br:cT= *_i32(a,uint32(b)+4)
if cT!=0{*_i64(a,uint32(b)+16)=fj
gw= *_i32(a,uint32(cT+base.I32_wrap_i64(bP)))
aO=gw
goto O
}
aO=0
goto O
bs:cV= *_i32(a,uint32(b)+4)
if cV!=0{*_i64(a,uint32(b)+16)=fk
gy= *_i32(a,uint32(cV+base.I32_wrap_i64(bQ)))
aP=gy
goto Q
}
aP=0
goto Q
bt:cX= *_i32(a,uint32(b)+4)
if cX!=0{*_i64(a,uint32(b)+16)=fl
gA= *_i32(a,uint32(cX+base.I32_wrap_i64(bR)))
aQ=gA
goto S
}
aQ=0
goto S
bu:cZ=0
c0= *_i32(a,uint32(b)+4)
if c0==cZ{aR=cZ
goto U
}
*_i64(a,uint32(b)+16)=fm
gC=int32(*_u16(a,uint32(c0+base.I32_wrap_i64(bS))))
aR=gC
goto U
bv:c2=0
c3= *_i32(a,uint32(b)+4)
if c3==c2{aT=c2
goto W
}
*_i64(a,uint32(b)+16)=fn
gE=int32(*_u16(a,uint32(c3+base.I32_wrap_i64(bT))))
aT=gE
goto W
bw:aU=0
*_i32(a,uint32(l0)+68)=aU
*_u16(a,uint32(l0)+64)=uint16(aU)
*_i32(a,uint32(l0)+60)=aU
ai=0
ft=0
goto bC
bx:c5=0
c6= *_i32(a,uint32(b)+4)
if c6==c5{aV=c5
goto Y
}
*_i64(a,uint32(b)+16)=fo
gG=int32(*_u16(a,uint32(c6+base.I32_wrap_i64(bU))))
aV=gG
goto Y
by:c8=0
c9= *_i32(a,uint32(b)+4)
if c9==c8{aW=c8
goto aa
}
*_i64(a,uint32(b)+16)=fp
gI=int32(*_u16(a,uint32(c9+base.I32_wrap_i64(bV))))
aW=gI
goto aa
bz:db=0
dc= *_i32(a,uint32(b)+4)
if dc==db{aX=db
goto ac
}
*_i64(a,uint32(b)+16)=fq
gK=int32(*_u16(a,uint32(dc+base.I32_wrap_i64(bW))))
aX=gK
goto ac
bA:de= *_i32(a,uint32(b)+4)
if de!=0{*_i64(a,uint32(b)+16)=fr
gN= *_i32(a,uint32(de+base.I32_wrap_i64(bX)))
aY=gN
goto ae
}
aY=0
goto ae
bB:dg= *_i32(a,uint32(b)+4)
if dg!=0{*_i64(a,uint32(b)+16)=fs
gP= *_i32(a,uint32(dg+base.I32_wrap_i64(bY)))
aZ=gP
goto ag
}
aZ=0
goto ag
bD:if l6!=0{goto cm
}
cn:fu= -1
if l2!=0{g=fu
goto a
}
if b!=0{goto co
}
cp:g=fu
goto a
cm: *_i32(a,uint32(l6)+4)=0
*_i32(a,uint32(l6))=20
goto cn
co:gR=int32(*_u8(a,uint32(b)+1))
if gR==1{goto cq
}
cr:Fn38023(m,b)
a=m.M
goto cp
cq:gS= *_i32(a,uint32(b)+4)
Fn38023(m,gS)
a=m.M
goto cr
bE:dk= -1
goto bF
bG:gU=int32(*_u8(a,uint32(b)))
if gU==1{goto cs
}
fw=0
ct:if uint64(fv)<=uint64(fw){d=b
goto bJ
}
if l6!=0{goto cu
}
cv:g= -1
goto a
cs:jB= *_i64(a,uint32(b)+8)
jC= *_i64(a,uint32(b)+16)
fw=jB-jC
goto ct
cu: *_i32(a,uint32(l6)+4)=12
*_i32(a,uint32(l6))=21
goto cv
bH:gV=int32(*_u8(a,uint32(b)+1))
if gV==1{goto cw
}
cx:Fn38023(m,b)
a=m.M
goto bI
cw:gW= *_i32(a,uint32(b)+4)
Fn38023(m,gW)
a=m.M
goto cx
o:am=l0+52
if ah==0{goto aq
}
a5=Fn37435(m,d,l1,ah,0,l6)
a=m.M
ha=m.ExcPending
if ha!=0{goto b
}
if a5==0{goto cy
}
if l3!=0{goto cz
}
dC=512
cA:hd=Fn37407(m,a5,ah,dC,am,l6)
a=m.M
Fn38023(m,a5)
a=m.M
if hd==0{goto cB
}
if l3==0{goto aq
}
hg=1
*_u8(a,uint32(l0)+4)=uint8(hg)
aq:if ai==0{goto r
}
B=Fn37436(m,d,l1,ai,0,l6)
a=m.M
hh=m.ExcPending
if hh!=0{goto b
}
*_i32(a,uint32(l0)+56)=B
if B==0{goto cC
}
hk=int32(*_u8(a,uint32(l0)+13))
if hk&8==0{goto r
}
a6=0
if B==a6{goto cD
}
dD= *_i32(a,uint32(B)+8)
if dD==0{goto cE
}
dQ=dD
cF:dR=dQ
cG:if dR!=5{goto r
}
if l6!=0{goto cH
}
cI:fC= -1
if l2!=0{g=fC
goto a
}
if d!=0{goto cJ
}
cK:g=fC
goto a
bK:gZ= *_i32(a,uint32(l6))
if gZ==17{goto cL
}
cM:fx= -1
if l2!=0{g=fx
goto a
}
if d!=0{goto cN
}
cO:g=fx
goto a
cL:if l6!=0{goto cP
}
cQ:goto cM
cP: *_i32(a,uint32(l6)+4)=12
*_i32(a,uint32(l6))=21
goto cQ
cN:g0=int32(*_u8(a,uint32(d)+1))
if g0==1{goto cR
}
cS:Fn38023(m,d)
a=m.M
goto cO
cR:g1= *_i32(a,uint32(d)+4)
Fn38023(m,g1)
a=m.M
goto cS
bL:dB=1
goto bO
bM:a1=int32(*_u16(a,uint32(w)+4))
if a1==0{goto cT
}
g3= *_i32(a,uint32(w))
I=0
aj=1
h=a0
cU:ak=I+g3
l=int32(*_u8(a,uint32(ak)))
if 0<=base.I32_extend8_s(l){goto cV
}
J=1
a2=0
g4=base.B2i32(l&224==192)
if l&224==192{a3=a2
a4=J
goto ar
}
if l&240==224{goto cW
}
if l&248!=240{goto cX
}
a3=a2
a4=3
ar:al=a4+I
if uint32(a1)<=uint32(al){goto cY
}
g5=int32(*_i8(a,uint32(ak)+1))
if-64<=g5{goto cZ
}
if l&224==192{goto c0
}
g6=int32(*_i8(a,uint32(ak)+2))
if-65<g6{goto c1
}
if a3!=0{goto c2
}
dp=0
g7=int32(*_i8(a,uint32(ak)+3))
if-64<=g7{r=dp
s=h
z=J
goto d
}
K=al
x=dp
y=h
e:dq=K+1
if uint32(dq)<uint32(a1){I=dq
aj=x
h=y
goto cU
}
dr=x
ds=y
c3:r=dr
s=ds
z=0
d:switch int32(2){case 0:goto c4
case 1:goto c5
case 2,3:goto c6
default:A=4
case 5:goto c7
}
f: *_i32(a,uint32(w)+8)=A
dA=A
goto bN
cT:dr=1
ds=a0
goto c3
cV:if 31<uint32(l){K=I
x=aj
y=h
goto e
}
if int32(1)<<(uint(l)%32)&9728!=0{goto c8
}
do=0
c9:if do!=0{K=I
x=aj
y=h
goto e
}
K=I
x=aj
y=1
goto e
c8:do=base.B2i32(uint32(l)<=13)
goto c9
cW:a3=1
a4=2
goto ar
cX:r=a2
s=h
z=J
goto d
cY:r=0
s=h
z=J
goto d
cZ:r=0
s=h
z=J
goto d
c0:K=al
x=0
y=h
goto e
c1:r=0
s=h
z=J
goto d
c2:K=al
x=0
y=h
goto e
c7:A=5
goto f
c4:dw=1
if(r^-1|s)&dw==0{A=dw
goto f
}
dx=4
if r&s!=0{goto da
}
dy=3
db:if z!=0{goto dc
}
dz=dy
dd:A=dz
goto f
c5:if s!=0{goto de
}
du=1
df:if r!=0{goto dg
}
dv=5
dh:A=dv
goto f
c6:if z!=0{goto di
}
dt=2
dj:A=dt
goto f
di:dt=5
goto dj
de:du=5
goto df
dg:dv=du
goto dh
da:dy=dx
goto db
dc:dz=dx
goto dd
bP: *_i32(a,uint32(l6)+4)=13
*_i32(a,uint32(l6))=21
goto bQ
bR:g8=int32(*_u8(a,uint32(d)+1))
if g8==1{goto dk
}
dl:Fn38023(m,d)
a=m.M
goto bS
dk:g9= *_i32(a,uint32(d)+4)
Fn38023(m,g9)
a=m.M
goto dl
cy:fz= -1
if l2!=0{g=fz
goto a
}
if d!=0{goto dm
}
dn:g=fz
goto a
dm:hb=int32(*_u8(a,uint32(d)+1))
if hb==1{goto do
}
dp:Fn38023(m,d)
a=m.M
goto dn
do:hc= *_i32(a,uint32(d)+4)
Fn38023(m,hc)
a=m.M
goto dp
cz:dC=256
goto cA
cB:fA= -1
if l2!=0{g=fA
goto a
}
if d!=0{goto dq
}
dr:g=fA
goto a
dq:he=int32(*_u8(a,uint32(d)+1))
if he==1{goto ds
}
dt:Fn38023(m,d)
a=m.M
goto dr
ds:hf= *_i32(a,uint32(d)+4)
Fn38023(m,hf)
a=m.M
goto dt
r:j= *_i32(a,uint32(l0)+48)
dS=0
hs=m.G0
aq=hs-16
m.G0=aq
ht= *_i32(a,uint32(l0)+52)
bb=Fn37405(m,ht,aq+14,28789,768,dS)
a=m.M
if bb==dS{goto du
}
dT=int32(*_u16(a,uint32(aq)+14))
if uint32(dT)<5{goto dv
}
hu=int32(*_u8(a,uint32(bb)))
if hu!=1{goto dw
}
P=Fn37362(m,bb,base.I64_extend_i32_u(dT)&65535)
a=m.M
if P==0{goto dx
}
hv=Fn37359(m,P)
a=m.M
hw=Fn37357(m,P)
a=m.M
hx=Fn37514(m,j)
a=m.M
if hw!=hx{goto dy
}
fD=Fn37360(m,P)
a=m.M
hy=Fn37355(m,P,fD&65535)
a=m.M
dU=0
o=Fn37519(m,hy,base.I32_wrap_i64(fD)&65535,2048,dU)
a=m.M
if o==dU{goto dz
}
if l5==0{as=o
at=j
goto s
}
hz=Fn37515(m,j,o)
a=m.M
if hz!=0{as=o
at=j
goto s
}
bc=1
hA= *_i32(a,uint32(o)+8)
if hA==bc{ar=bc
goto t
}
dV=int32(*_u16(a,uint32(o)+4))
if dV==0{ar=bc
goto t
}
hB= *_i32(a,uint32(o))
bd=hB
be=dV-1
dA:dW=int32(*_i8(a,uint32(bd)))
dX=0
dY=base.B2i32(dX<=dW)
if dW<dX{ar=dY
goto t
}
dZ=1
if be!=0{bd=bd+dZ
be=be-dZ
goto dA
}
ar=dY
t:if ar==0{as=o
at=j
goto s
}
as=0
at=o
s:Fn37516(m,at)
a=m.M
bf=as
as:Fn37353(m,P)
a=m.M
Q=bf
k:m.G0=aq+16
if Q!=0{goto at
}
hC= *_i32(a,uint32(l0)+48)
if hC==0{goto at
}
if l6!=0{goto dB
}
dC:fE= -1
if l2!=0{g=fE
goto a
}
if d!=0{goto dD
}
dE:g=fE
goto a
cC:fB= -1
if l2!=0{g=fB
goto a
}
if d!=0{goto dF
}
dG:g=fB
goto a
dF:hi=int32(*_u8(a,uint32(d)+1))
if hi==1{goto dH
}
dI:Fn38023(m,d)
a=m.M
goto dG
dH:hj= *_i32(a,uint32(d)+4)
Fn38023(m,hj)
a=m.M
goto dI
cD:dR=1
goto cG
cE:a7=int32(*_u16(a,uint32(B)+4))
if a7==0{goto dJ
}
hl= *_i32(a,uint32(B))
L=0
an=1
i=a6
dK:ao=L+hl
n=int32(*_u8(a,uint32(ao)))
if 0<=base.I32_extend8_s(n){goto dL
}
N=1
a8=0
hm=base.B2i32(n&224==192)
if n&224==192{a9=a8
ba=N
goto au
}
if n&240==224{goto dM
}
if n&248!=240{goto dN
}
a9=a8
ba=3
au:ap=ba+L
if uint32(a7)<=uint32(ap){goto dO
}
hn=int32(*_i8(a,uint32(ao)+1))
if-64<=hn{goto dP
}
if n&224==192{goto dQ
}
ho=int32(*_i8(a,uint32(ao)+2))
if-65<ho{goto dR
}
if a9!=0{goto dS
}
dF=0
hp=int32(*_i8(a,uint32(ao)+3))
if-64<=hp{t=dF
u=i
E=N
goto g
}
O=ap
C=dF
D=i
h:dG=O+1
if uint32(dG)<uint32(a7){L=dG
an=C
i=D
goto dK
}
dH=C
dI=D
dT:t=dH
u=dI
E=0
g:switch int32(2){case 0:goto dU
case 1:goto dV
case 2,3:goto dW
default:F=4
case 5:goto dX
}
i: *_i32(a,uint32(B)+8)=F
dQ=F
goto cF
dJ:dH=1
dI=a6
goto dT
dL:if 31<uint32(n){O=L
C=an
D=i
goto h
}
if int32(1)<<(uint(n)%32)&9728!=0{goto dY
}
dE=0
dZ:if dE!=0{O=L
C=an
D=i
goto h
}
O=L
C=an
D=1
goto h
dY:dE=base.B2i32(uint32(n)<=13)
goto dZ
dM:a9=1
ba=2
goto au
dN:t=a8
u=i
E=N
goto g
dO:t=0
u=i
E=N
goto g
dP:t=0
u=i
E=N
goto g
dQ:O=ap
C=0
D=i
goto h
dR:t=0
u=i
E=N
goto g
dS:O=ap
C=0
D=i
goto h
dX:F=5
goto i
dU:dM=1
if(t^-1|u)&dM==0{F=dM
goto i
}
dN=4
if t&u!=0{goto d0
}
dO=3
d1:if E!=0{goto d2
}
dP=dO
d3:F=dP
goto i
dV:if u!=0{goto d4
}
dK=1
d5:if t!=0{goto d6
}
dL=5
d7:F=dL
goto i
dW:if E!=0{goto d8
}
dJ=2
d9:F=dJ
goto i
d8:dJ=5
goto d9
d4:dK=5
goto d5
d6:dL=dK
goto d7
d0:dO=dN
goto d1
d2:dP=dN
goto d3
cH: *_i32(a,uint32(l6)+4)=14
*_i32(a,uint32(l6))=21
goto cI
cJ:hq=int32(*_u8(a,uint32(d)+1))
if hq==1{goto ea
}
eb:Fn38023(m,d)
a=m.M
goto cK
ea:hr= *_i32(a,uint32(d)+4)
Fn38023(m,hr)
a=m.M
goto eb
at: *_i32(a,uint32(l0)+48)=Q
if l3==0{goto ec
}
ed:d8=l0+32
jD= *_i64(a,uint32(l0)+40)
if jD==4294967295{goto av
}
jE= *_i64(a,uint32(d8))
if jE==4294967295{goto av
}
jF= *_i64(a,uint32(l0)+72)
if jF!=4294967295{bt=0
goto p
}
av:bl=1
d9= *_i32(a,uint32(am))
ea=af+ -50
if l3!=0{goto ee
}
eb=512
ef:if d9!=0{goto eg
}
eh:ed=0
Fn37398(m,l6,9,ed)
a=m.M
U=ed
aw:if U==0{bt=bl
goto p
}
aE=int64(*_u16(a,uint32(aG)+14))
bn=0
if 4294967295<uint64(aE){ay=bn
goto u
}
if U==0{goto ei
}
eg=Fn38022(m,24)
a=m.M
if eg==0{ay=bn
goto u
}
G=eg
eh=U
ej: *_i64(a,uint32(G)+16)=0
*_i64(a,uint32(G)+8)=aE
*_i32(a,uint32(G)+4)=eh
hV=1
*_u8(a,uint32(G))=uint8(hV)
*_u8(a,uint32(G)+1)=uint8(base.B2i32(U==0))
ay=G
u:c=ay
ek:if c==0{goto el
}
jG= *_i64(a,uint32(l0)+40)
if jG==4294967295{goto em
}
if l3==0{goto ax
}
ej=0
fI= *_i64(a,uint32(c)+16)
b1=fI+8
if uint64(b1)<uint64(fI){bp=ej
goto ay
}
jJ= *_i64(a,uint32(c)+8)
if uint64(jJ)<uint64(b1){bp=ej
goto ay
}
*_i64(a,uint32(c)+16)=b1
bp=1
ay: *_u8(a,uint32(c))=uint8(bp)
ax:jK= *_i64(a,uint32(l0)+32)
if jK==4294967295{goto en
}
eo:if l3!=0{goto az
}
jN= *_i64(a,uint32(l0)+72)
if jN==4294967295{goto ep
}
eq:h2= *_i32(a,uint32(l0)+60)
if h2!=65535{goto az
}
h3=int32(*_u8(a,uint32(c)))
if h3!=1{goto aA
}
b6= *_i64(a,uint32(c)+16)
if 18446744073709551611<uint64(b6){goto aA
}
fL=b6+4
jQ= *_i64(a,uint32(c)+8)
if uint64(fL)<=uint64(jQ){goto er
}
aA:em=0
*_u8(a,uint32(c))=uint8(em)
bq=em
aB: *_i32(a,uint32(l0)+60)=bq
az:h5=int32(*_u8(a,uint32(c)))
if h5==1{goto es
}
eo=0
et:if eo!=0{goto aC
}
fM=aE-24
if 4<uint64(fM){goto l
}
switch base.I32_wrap_i64(fM)-1{case 0,1,2:goto l
case 3:goto eu
default:er=0
}
ev:fP=0
jV= *_i64(a,uint32(c)+8)
if uint64(jV)<uint64(fP){goto ew
}
*_i64(a,uint32(c)+16)=fP
ic=1
*_u8(a,uint32(c))=uint8(ic)
ex:jW= *_i64(a,uint32(l0)+40)
id=int32(*_u8(a,uint32(c)))
if id!=1{goto aD
}
b8= *_i64(a,uint32(c)+16)
if 18446744073709551607<uint64(b8){goto aD
}
fQ=b8+8
jX= *_i64(a,uint32(c)+8)
if uint64(fQ)<=uint64(jX){goto ey
}
aD:ie=0
*_u8(a,uint32(c))=uint8(ie)
b9=0
aE:if jW!=b9{goto l
}
jZ= *_i64(a,uint32(l0)+32)
ig=int32(*_u8(a,uint32(c)))
if ig!=1{goto aF
}
ca= *_i64(a,uint32(c)+16)
if 18446744073709551607<uint64(ca){goto aF
}
fR=ca+8
j0= *_i64(a,uint32(c)+8)
if uint64(fR)<=uint64(j0){goto ez
}
aF:ih=0
*_u8(a,uint32(c))=uint8(ih)
cb=0
aG:if jZ!=cb{goto l
}
j2= *_i64(a,uint32(l0)+72)
ii=int32(*_u8(a,uint32(c)))
if ii!=1{goto aH
}
cc= *_i64(a,uint32(c)+16)
if 18446744073709551607<uint64(cc){goto aH
}
fS=cc+8
j3= *_i64(a,uint32(c)+8)
if uint64(fS)<=uint64(j3){goto eA
}
aH:ij=0
*_u8(a,uint32(c))=uint8(ij)
cd=0
aI:if(base.B2i32(j2!=cd)|er)&1==0{goto aC
}
l:if l6!=0{goto eB
}
eC:if c!=0{goto eD
}
eE:bs=0
aJ:if bs!=0{bt=bl
goto p
}
if l2!=0{goto j
}
if d!=0{goto eF
}
eG:goto j
du:Q=j
goto k
dv:Q=j
goto k
dw:Q=j
goto k
dx:Q=j
goto k
dy:bf=j
goto as
dz:bf=j
goto as
dB: *_i32(a,uint32(l6)+4)=23
*_i32(a,uint32(l6))=21
goto dC
dD:hD=int32(*_u8(a,uint32(d)+1))
if hD==1{goto eH
}
eI:Fn38023(m,d)
a=m.M
goto dE
eH:hE= *_i32(a,uint32(d)+4)
Fn38023(m,hE)
a=m.M
goto eI
ec:k= *_i32(a,uint32(l0)+56)
d0=0
hF=m.G0
au=hF-16
m.G0=au
hG= *_i32(a,uint32(l0)+52)
bg=Fn37405(m,hG,au+14,25461,768,d0)
a=m.M
if bg==d0{goto eJ
}
d1=int32(*_u16(a,uint32(au)+14))
if uint32(d1)<5{goto eK
}
hH=int32(*_u8(a,uint32(bg)))
if hH!=1{goto eL
}
R=Fn37362(m,bg,base.I64_extend_i32_u(d1)&65535)
a=m.M
if R==0{goto eM
}
hI=Fn37359(m,R)
a=m.M
hJ=Fn37357(m,R)
a=m.M
hK=Fn37514(m,k)
a=m.M
if hJ!=hK{goto eN
}
fF=Fn37360(m,R)
a=m.M
hL=Fn37355(m,R,fF&65535)
a=m.M
d2=0
p=Fn37519(m,hL,base.I32_wrap_i64(fF)&65535,2048,d2)
a=m.M
if p==d2{goto eO
}
if l5==0{aw=p
ax=k
goto v
}
hM=Fn37515(m,k,p)
a=m.M
if hM!=0{aw=p
ax=k
goto v
}
bh=1
hN= *_i32(a,uint32(p)+8)
if hN==bh{av=bh
goto w
}
d3=int32(*_u16(a,uint32(p)+4))
if d3==0{av=bh
goto w
}
hO= *_i32(a,uint32(p))
bi=hO
bj=d3-1
eP:d4=int32(*_i8(a,uint32(bi)))
d5=0
d6=base.B2i32(d5<=d4)
if d4<d5{av=d6
goto w
}
d7=1
if bj!=0{bi=bi+d7
bj=bj-d7
goto eP
}
av=d6
w:if av==0{aw=p
ax=k
goto v
}
aw=0
ax=p
v:Fn37516(m,ax)
a=m.M
bk=aw
aK:Fn37353(m,R)
a=m.M
S=bk
m:m.G0=au+16
if S!=0{goto aL
}
hP= *_i32(a,uint32(l0)+56)
if hP==0{goto aL
}
if l6!=0{goto eQ
}
eR:fG= -1
if l2!=0{g=fG
goto a
}
if d!=0{goto eS
}
eT:g=fG
goto a
aL: *_i32(a,uint32(l0)+56)=S
goto ed
eJ:S=k
goto m
eK:S=k
goto m
eL:S=k
goto m
eM:S=k
goto m
eN:bk=k
goto aK
eO:bk=k
goto aK
eQ: *_i32(a,uint32(l6)+4)=24
*_i32(a,uint32(l6))=21
goto eR
eS:hQ=int32(*_u8(a,uint32(d)+1))
if hQ==1{goto eU
}
eV:Fn38023(m,d)
a=m.M
goto eT
eU:hR= *_i32(a,uint32(d)+4)
Fn38023(m,hR)
a=m.M
goto eV
ee:eb=256
goto ef
eW:ee=int32(*_u16(a,uint32(T)+10))
if ea!=0{goto eX
}
eY:if ee&65535==0{goto eZ
}
hU= *_i32(a,uint32(T)+12)
U=hU
goto aw
eg:T=d9
Z=0
e0:hS=int32(*_u16(a,uint32(T)+8))
if hS!=bl{bm=Z
goto aM
}
hT= *_i32(a,uint32(T)+4)
if eb&768&hT==0{bm=Z
goto aM
}
if 0<=Z{goto eW
}
bm=Z+1
aM:ec= *_i32(a,uint32(T))
if ec!=0{T=ec
Z=bm
goto e0
}
goto eh
eX: *_u16(a,uint32(ea))=uint16(ee)
goto eY
eZ:U=26754530
goto aw
ei:bo=Fn38022(m,base.I32_wrap_i64(aE))
a=m.M
if bo==0{ay=bn
goto u
}
ef=Fn38022(m,24)
a=m.M
if ef!=0{G=ef
eh=bo
goto ej
}
Fn38023(m,bo)
a=m.M
c=0
goto ek
el:if l6!=0{goto e1
}
e2:bs=0
goto aJ
e1: *_i32(a,uint32(l6)+4)=0
*_i32(a,uint32(l6))=14
goto e2
em:hW=int32(*_u8(a,uint32(c)))
if hW!=1{goto aN
}
bZ= *_i64(a,uint32(c)+16)
if 18446744073709551607<uint64(bZ){goto aN
}
fH=bZ+8
jH= *_i64(a,uint32(c)+8)
if uint64(fH)<=uint64(jH){goto e3
}
aN:hX=0
*_u8(a,uint32(c))=uint8(hX)
b0=0
aO: *_i64(a,uint32(l0)+40)=b0
goto ax
e3:ei= *_i32(a,uint32(c)+4)
if ei!=0{*_i64(a,uint32(c)+16)=fH
jI= *_i64(a,uint32(ei+base.I32_wrap_i64(bZ)))
b0=jI
goto aO
}
b0=0
goto aO
en:hY=int32(*_u8(a,uint32(c)))
if hY!=1{goto aP
}
b2= *_i64(a,uint32(c)+16)
if 18446744073709551607<uint64(b2){goto aP
}
fJ=b2+8
jL= *_i64(a,uint32(c)+8)
if uint64(fJ)<=uint64(jL){goto e4
}
aP:hZ=0
*_u8(a,uint32(c))=uint8(hZ)
b3=0
aQ: *_i64(a,uint32(l0)+32)=b3
goto eo
e4:ek= *_i32(a,uint32(c)+4)
if ek!=0{*_i64(a,uint32(c)+16)=fJ
jM= *_i64(a,uint32(ek+base.I32_wrap_i64(b2)))
b3=jM
goto aQ
}
b3=0
goto aQ
ep:h0=int32(*_u8(a,uint32(c)))
if h0!=1{goto aR
}
b4= *_i64(a,uint32(c)+16)
if 18446744073709551607<uint64(b4){goto aR
}
fK=b4+8
jO= *_i64(a,uint32(c)+8)
if uint64(fK)<=uint64(jO){goto e5
}
aR:h1=0
*_u8(a,uint32(c))=uint8(h1)
b5=0
aS: *_i64(a,uint32(l0)+72)=b5
goto eq
e5:el= *_i32(a,uint32(c)+4)
if el!=0{*_i64(a,uint32(c)+16)=fK
jP= *_i64(a,uint32(el+base.I32_wrap_i64(b4)))
b5=jP
goto aS
}
b5=0
goto aS
er:en= *_i32(a,uint32(c)+4)
if en!=0{*_i64(a,uint32(c)+16)=fL
h4= *_i32(a,uint32(en+base.I32_wrap_i64(b6)))
bq=h4
goto aB
}
bq=0
goto aB
aC:if c!=0{goto e6
}
e7:bs=1
goto aJ
es:jR= *_i64(a,uint32(c)+16)
jS= *_i64(a,uint32(c)+8)
eo=base.B2i32(jR==jS)
goto et
eu:fN=24
jT= *_i64(a,uint32(c)+8)
if uint64(jT)<uint64(fN){goto e8
}
*_i64(a,uint32(c)+16)=fN
h7=1
*_u8(a,uint32(c))=uint8(h7)
e9:h8= *_i32(a,uint32(l0)+60)
h9=int32(*_u8(a,uint32(c)))
if h9!=1{goto aT
}
b7= *_i64(a,uint32(c)+16)
if 18446744073709551611<uint64(b7){goto aT
}
fO=b7+4
jU= *_i64(a,uint32(c)+8)
if uint64(fO)<=uint64(jU){goto fa
}
aT:ep=0
*_u8(a,uint32(c))=uint8(ep)
br=ep
aU:er=base.B2i32(h8!=br)
goto ev
e8:h6=0
*_u8(a,uint32(c))=uint8(h6)
goto e9
fa:eq= *_i32(a,uint32(c)+4)
if eq!=0{*_i64(a,uint32(c)+16)=fO
ia= *_i32(a,uint32(eq+base.I32_wrap_i64(b7)))
br=ia
goto aU
}
br=0
goto aU
ew:ib=0
*_u8(a,uint32(c))=uint8(ib)
goto ex
ey:es= *_i32(a,uint32(c)+4)
if es!=0{*_i64(a,uint32(c)+16)=fQ
jY= *_i64(a,uint32(es+base.I32_wrap_i64(b8)))
b9=jY
goto aE
}
b9=0
goto aE
ez:et= *_i32(a,uint32(c)+4)
if et!=0{*_i64(a,uint32(c)+16)=fR
j1= *_i64(a,uint32(et+base.I32_wrap_i64(ca)))
cb=j1
goto aG
}
cb=0
goto aG
eA:eu= *_i32(a,uint32(c)+4)
if eu!=0{*_i64(a,uint32(c)+16)=fS
j4= *_i64(a,uint32(eu+base.I32_wrap_i64(cc)))
cd=j4
goto aI
}
cd=0
goto aI
eB: *_i32(a,uint32(l6)+4)=15
*_i32(a,uint32(l6))=21
goto eC
eD:ik=int32(*_u8(a,uint32(c)+1))
if ik==1{goto fb
}
fc:Fn38023(m,c)
a=m.M
goto eE
fb:il= *_i32(a,uint32(c)+4)
Fn38023(m,il)
a=m.M
goto fc
e6:im=int32(*_u8(a,uint32(c)+1))
if im==1{goto fd
}
fe:Fn38023(m,c)
a=m.M
goto e7
fd:in= *_i32(a,uint32(c)+4)
Fn38023(m,in)
a=m.M
goto fe
eF:io=int32(*_u8(a,uint32(d)+1))
if io==1{goto ff
}
fg:Fn38023(m,d)
a=m.M
goto eG
ff:ip= *_i32(a,uint32(d)+4)
Fn38023(m,ip)
a=m.M
goto fg
bT:if l6!=0{goto fh
}
fi:fT= -1
if l2!=0{g=fT
goto a
}
if d!=0{goto fj
}
fk:g=fT
goto a
fh: *_i32(a,uint32(l6)+4)=0
*_i32(a,uint32(l6))=20
goto fi
fj:ir=int32(*_u8(a,uint32(d)+1))
if ir==1{goto fl
}
fm:Fn38023(m,d)
a=m.M
goto fk
fl:is= *_i32(a,uint32(d)+4)
Fn38023(m,is)
a=m.M
goto fm
bU:if d!=0{goto fn
}
fo:goto bV
fn:it=int32(*_u8(a,uint32(d)+1))
if it==1{goto fp
}
fq:Fn38023(m,d)
a=m.M
goto fo
fp:iu= *_i32(a,uint32(d)+4)
Fn38023(m,iu)
a=m.M
goto fq
q:f3= -1
ke= *_i64(a,uint32(l0)+72)
if ke<0{goto fr
}
iR=m.G0
aa=iR-16
m.G0=aa
iS= *_i32(a,uint32(l0)+16)
if iS!=99{v=1
goto c
}
bx=0
eJ= *_i32(a,uint32(l0)+52)
eK=aa+14
if eJ!=0{goto fs
}
ft:eM=0
Fn37398(m,bx,9,eM)
a=m.M
W=eM
aV:if W!=0{goto fu
}
fv:if l6!=0{goto fw
}
fx:v=bx
c:m.G0=aa+16
if v==0{g=f3
goto a
}
bF= *_i32(a,uint32(am))
e9=0
if bF==e9{goto fy
}
q=bF
ac=bF
aB=e9
fz:aC= *_i32(a,uint32(q))
ad=int32(*_u16(a,uint32(q)+8))
if uint32(ad)<=28788{goto fA
}
if ad==39169{goto n
}
if ad==28789{goto n
}
ae=ac
aD=q
x:if aC!=0{q=aC
ac=ae
aB=aD
goto fz
}
fa=ae
fB: *_i32(a,uint32(am))=fa
g=base.I64_extend_i32_u(ag+dl)
goto a
bW:iA= *_i32(a,uint32(e)+4)
ew=iA+base.I32_wrap_i64(ce)
goto bX
bY:ex=0
fV= *_i64(a,uint32(e)+16)
cf=fV+4
if uint64(cf)<uint64(fV){bu=ex
goto aW
}
j6= *_i64(a,uint32(e)+8)
if uint64(j6)<uint64(cf){bu=ex
goto aW
}
*_i64(a,uint32(e)+16)=cf
bu=1
aW: *_u8(a,uint32(e))=uint8(bu)
goto bZ
b0:ez= *_i32(a,uint32(e)+4)
if ez!=0{*_i64(a,uint32(e)+16)=fW
iD= *_i32(a,uint32(ez+base.I32_wrap_i64(cg)))
az=iD
goto aj
}
az=0
goto aj
b1:iE=int32(*_u8(a,uint32(e)))
if iE!=1{goto aX
}
ch= *_i64(a,uint32(e)+16)
if 18446744073709551607<uint64(ch){goto aX
}
fX=ch+8
j8= *_i64(a,uint32(e)+8)
if uint64(fX)<=uint64(j8){goto fC
}
aX:iF=0
*_u8(a,uint32(e))=uint8(iF)
ci=0
aY:iG=int32(*_u8(a,uint32(e)))
if iG!=1{goto aZ
}
cj= *_i64(a,uint32(e)+16)
if 18446744073709551607<uint64(cj){goto aZ
}
fY=cj+8
ka= *_i64(a,uint32(e)+8)
if uint64(fY)<=uint64(ka){goto fD
}
aZ:iH=0
*_u8(a,uint32(e))=uint8(iH)
ck=0
a0:cn=ci
co=ck
goto b4
fC:eA= *_i32(a,uint32(e)+4)
if eA!=0{*_i64(a,uint32(e)+16)=fX
j9= *_i64(a,uint32(eA+base.I32_wrap_i64(ch)))
ci=j9
goto aY
}
ci=0
goto aY
fD:eB= *_i32(a,uint32(e)+4)
if eB!=0{*_i64(a,uint32(e)+16)=fY
kb= *_i64(a,uint32(eB+base.I32_wrap_i64(cj)))
ck=kb
goto a0
}
ck=0
goto a0
b2:eD= *_i32(a,uint32(e)+4)
if eD!=0{*_i64(a,uint32(e)+16)=fZ
iJ= *_i32(a,uint32(eD+base.I32_wrap_i64(cl)))
bv=iJ
goto al
}
bv=0
goto al
b3:eF= *_i32(a,uint32(e)+4)
if eF!=0{*_i64(a,uint32(e)+16)=f0
iL= *_i32(a,uint32(eF+base.I32_wrap_i64(cm)))
bw=iL
goto an
}
bw=0
goto an
b5:if l6!=0{goto fE
}
fF:if e!=0{goto fG
}
fH:g=aF
goto a
fE: *_i32(a,uint32(l6)+4)=0
*_i32(a,uint32(l6))=20
goto fF
fG:iN=int32(*_u8(a,uint32(e)+1))
if iN==1{goto fI
}
fJ:Fn38023(m,e)
a=m.M
goto fH
fI:iO= *_i32(a,uint32(e)+4)
Fn38023(m,iO)
a=m.M
goto fJ
b6:iP=int32(*_u8(a,uint32(e)+1))
if iP==1{goto fK
}
fL:Fn38023(m,e)
a=m.M
goto b7
fK:iQ= *_i32(a,uint32(e)+4)
Fn38023(m,iQ)
a=m.M
goto fL
ap: *_i64(a,uint32(l0)+40)=co
*_i64(a,uint32(l0)+32)=cn
*_i32(a,uint32(l0)+24)=az
goto q
b8:eH=eG
goto b9
ca: *_i32(a,uint32(l6)+4)=eI
*_i32(a,uint32(l6))=eI
goto cb
fr:if l6!=0{goto fM
}
fN:g=f3
goto a
fM: *_i32(a,uint32(l6)+4)=22
*_i32(a,uint32(l6))=4
goto fN
fO:cp=base.I64_extend_i32_u(eO)&65535
bz=0
if 4294967295<uint64(cp){aA=bz
goto y
}
if W==0{goto fP
}
eQ=Fn38022(m,24)
a=m.M
if eQ==0{aA=bz
goto y
}
H=eQ
eR=W
fQ: *_i64(a,uint32(H)+16)=0
*_i64(a,uint32(H)+8)=cp
*_i32(a,uint32(H)+4)=eR
iW=1
*_u8(a,uint32(H))=uint8(iW)
*_u8(a,uint32(H)+1)=uint8(base.B2i32(W==0))
aA=H
y:f=aA
fR:if f==0{goto fS
}
eS=1
iX=int32(*_u8(a,uint32(f)))
if iX!=eS{goto a1
}
cq= *_i64(a,uint32(f)+16)
if 18446744073709551613<uint64(cq){goto a1
}
f4=cq+2
kf= *_i64(a,uint32(f)+8)
if uint64(f4)<=uint64(kf){goto fT
}
a1:eT=0
*_u8(a,uint32(f))=uint8(eT)
bB=eT
a2:switch bB&65535-1{case 0:eX=eS
goto a3
case 1:goto fU
default:}
eW=0
if l6!=0{goto fV
}
fW:if f!=0{goto fX
}
fY:v=eW
goto c
fZ:eN=int32(*_u16(a,uint32(V)+10))
if eK!=0{goto f0
}
f1:if eN&65535==0{goto f2
}
iV= *_i32(a,uint32(V)+12)
W=iV
goto aV
fs:V=eJ
ab=0
f3:iT=int32(*_u16(a,uint32(V)+8))
if iT!=39169{by=ab
goto a4
}
iU= *_i32(a,uint32(V)+4)
if 768&iU==0{by=ab
goto a4
}
if 0<=ab{goto fZ
}
by=ab+1
a4:eL= *_i32(a,uint32(V))
if eL!=0{V=eL
ab=by
goto f3
}
goto ft
f0: *_u16(a,uint32(eK))=uint16(eN)
goto f1
f2:W=26754530
goto aV
fu:eO=int32(*_u16(a,uint32(aa)+14))
if 6<uint32(eO){goto fO
}
goto fv
fw: *_i32(a,uint32(l6)+4)=16
*_i32(a,uint32(l6))=21
goto fx
fP:bA=Fn38022(m,base.I32_wrap_i64(cp))
a=m.M
if bA==0{aA=bz
goto y
}
eP=Fn38022(m,24)
a=m.M
if eP!=0{H=eP
eR=bA
goto fQ
}
Fn38023(m,bA)
a=m.M
f=0
goto fR
fS:if l6!=0{goto f4
}
f5:v=bx
goto c
f4: *_i32(a,uint32(l6)+4)=0
*_i32(a,uint32(l6))=20
goto f5
a3:i1=int32(*_u8(a,uint32(f)))
if i1!=1{goto a5
}
cr= *_i64(a,uint32(f)+16)
cs=cr+2
if uint64(cs)<uint64(cr){goto a5
}
kg= *_i64(a,uint32(f)+8)
if uint64(cs)<=uint64(kg){goto f6
}
a5:eY=0
*_u8(a,uint32(f))=uint8(eY)
bC=eY
a6:i2=int32(*_u16(a,uint32(bC)))
if i2!=17729{goto f7
}
i5=int32(*_u8(a,uint32(f)))
if i5!=1{goto a7
}
f5= *_i64(a,uint32(f)+16)
ct=f5+1
if ct==0{goto a7
}
kh= *_i64(a,uint32(f)+8)
if uint64(ct)<=uint64(kh){goto f8
}
a7:e1=0
*_u8(a,uint32(f))=uint8(e1)
bD=e1
a8:e4=bD&255-1
if 3<=uint32(e4&255){goto f9
}
i9=int32(*_u16(a,uint32(aa)+14))
if i9!=7{goto ga
}
*_u8(a,uint32(l0)+6)=uint8(eX)
jc=e4&255+257
*_u16(a,uint32(l0)+84)=uint16(jc)
jd=int32(*_u8(a,uint32(f)))
if jd!=1{goto a9
}
cu= *_i64(a,uint32(f)+16)
if 18446744073709551613<uint64(cu){goto a9
}
f6=cu+2
ki= *_i64(a,uint32(f)+8)
if uint64(f6)<=uint64(ki){goto gb
}
a9:e6=0
*_u8(a,uint32(f))=uint8(e6)
bE=e6
ba: *_i32(a,uint32(l0)+16)=bE&65535
if f!=0{goto gc
}
gd:v=1
goto c
fU:eX=0
goto a3
fT:eU=0
eV= *_i32(a,uint32(f)+4)
if eV==eU{bB=eU
goto a2
}
*_i64(a,uint32(f)+16)=f4
iY=int32(*_u16(a,uint32(eV+base.I32_wrap_i64(cq))))
bB=iY
goto a2
fV: *_i32(a,uint32(l6)+4)=eW
*_i32(a,uint32(l6))=24
goto fW
fX:iZ=int32(*_u8(a,uint32(f)+1))
if iZ==1{goto ge
}
gf:Fn38023(m,f)
a=m.M
goto fY
ge:i0= *_i32(a,uint32(f)+4)
Fn38023(m,i0)
a=m.M
goto gf
f6:eZ= *_i32(a,uint32(f)+4)
if eZ!=0{*_i64(a,uint32(f)+16)=cs
bC=eZ+base.I32_wrap_i64(cr)
goto a6
}
bC=0
goto a6
f7:e0=0
if l6!=0{goto gg
}
gh:if f!=0{goto gi
}
gj:v=e0
goto c
gg: *_i32(a,uint32(l6)+4)=e0
*_i32(a,uint32(l6))=24
goto gh
gi:i3=int32(*_u8(a,uint32(f)+1))
if i3==1{goto gk
}
gl:Fn38023(m,f)
a=m.M
goto gj
gk:i4= *_i32(a,uint32(f)+4)
Fn38023(m,i4)
a=m.M
goto gl
f8:e2=0
e3= *_i32(a,uint32(f)+4)
if e3==e2{bD=e2
goto a8
}
*_i64(a,uint32(f)+16)=ct
i6=int32(*_u8(a,uint32(e3+base.I32_wrap_i64(f5))))
bD=i6
goto a8
f9:e5=0
if l6!=0{goto gm
}
gn:if f!=0{goto gp
}
gq:v=e5
goto c
gm: *_i32(a,uint32(l6)+4)=e5
*_i32(a,uint32(l6))=24
goto gn
gp:i7=int32(*_u8(a,uint32(f)+1))
if i7==1{goto gr
}
gs:Fn38023(m,f)
a=m.M
goto gq
gr:i8= *_i32(a,uint32(f)+4)
Fn38023(m,i8)
a=m.M
goto gs
ga:if l6!=0{goto gt
}
gu:if f!=0{goto gv
}
gw:v=0
goto c
gt: *_i32(a,uint32(l6)+4)=16
*_i32(a,uint32(l6))=21
goto gu
gv:ja=int32(*_u8(a,uint32(f)+1))
if ja==1{goto gx
}
gy:Fn38023(m,f)
a=m.M
goto gw
gx:jb= *_i32(a,uint32(f)+4)
Fn38023(m,jb)
a=m.M
goto gy
gb:e7=0
e8= *_i32(a,uint32(f)+4)
if e8==e7{bE=e7
goto ba
}
*_i64(a,uint32(f)+16)=f6
je=int32(*_u16(a,uint32(e8+base.I32_wrap_i64(cu))))
bE=je
goto ba
gc:jf=int32(*_u8(a,uint32(f)+1))
if jf==1{goto gz
}
gA:Fn38023(m,f)
a=m.M
goto gd
gz:jg= *_i32(a,uint32(f)+4)
Fn38023(m,jg)
a=m.M
goto gA
fy:fa=0
goto fB
n: *_i32(a,uint32(q))=0
jh= *_i32(a,uint32(q)+12)
Fn38023(m,jh)
a=m.M
Fn38023(m,q)
a=m.M
if q==ac{goto gB
}
bG=ac
gC:if aB==0{goto gD
}
*_i32(a,uint32(aB))=aC
ae=bG
aD=aB
goto x
fA:if ad==1{goto n
}
if ad==25461{goto n
}
ae=ac
aD=q
goto x
gB:bG=aC
goto gC
gD:ae=bG
aD=0
goto x
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
