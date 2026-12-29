//go:build !arm64 && !amd64

package p128
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p127"
"math"
"unsafe"
)
func Fn635(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,z,bh,bi,bj,bk,ak,bl,bm,al,bn,bo,A,bp,bq,br int32
var B,bs,L,bt,bu,am,bv,bw,an,bx,by,ao,bz,C,e,bA int32
var bB,ap,aq,ar,D,as,h,i,bC,E,F,bD,bE,at,au,N int32
var av,bF,bG,j,aw,ax,O,k,bH,bI,bJ,d,bK,l,bL,ay int32
var b,P,bM,p,G,az,aA,n,aB,aC,bN,H,I,bO,bP,bQ int32
var Q,R,aD,aE,S,aF,aG,bR,aH,aI,aJ,q,bS,bT,T,bU int32
var aK,aL,aM,c,U,aN,J,aO,bV,r,bW,s,bX,bY,aP,bZ int32
var b0,b1,b2,aQ,b3,b4,aR,V,b5,aS,W,X,aT,b6,Y,aU int32
var t,aV,aW,b7,b8,b9,ca,cb,cc,Z,aX,cd,aY,ce,aa,aZ int32
var a0,ab,ac,a1,cf,a2,a3,a4,cg,ch,u,a5,ci,a6,a7,v int32
var cj,a8,a9,ck,ba,cl,cm,bb,g,cn,w,co,K,bc,o,cp int32
var cq,ad,ae,cr,x,af,ag,ah,bd,be,bf,ai,bg,aj,cs,ct int32
var cu,cv,cw,cx,cy,cz,y int32
var cA,cB,cC,cD,cE,cF,cG,cH,cI,cJ,cK,cL int64
f=0
z=3
if l0==f{C=f
goto g
}
bh= *_i32(a,uint32(l0))
if bh!=0{C=f
goto g
}
bi= *_i32(a,uint32(l0)+56)
if bi!=0{goto s
}
t:A=0
if l0==A{B=A
goto h
}
bp= *_i32(a,uint32(l0))
if bp!=0{B=A
goto h
}
bq= *_i32(a,uint32(l0)+116)
if bq!=0{B=A
goto h
}
br= *_i32(a,uint32(l0)+96)
B=base.B2i32(br==0)
h:if B!=0{goto u
}
am= *_i32(a,uint32(l0)+12)
bv= *_i32(a,uint32(am)+116)
bw=int32(*_u8(a,uint32(bv)+40))
if bw&8!=0{goto k
}
an= *_i32(a,uint32(am))
if an<772{goto k
}
if an!=65536{goto b
}
k:bx= *_i32(a,uint32(l0)+952)
if bx==0{goto b
}
by= *_i32(a,uint32(l0)+1896)
ao= *_i32(a,uint32(by)+736)
if ao!=0{C=ao
goto g
}
b:bz= *_i32(a,uint32(l0)+2092)
C=bz
g:e=C
l:if e==0{y=z
goto e
}
bA= *(*int32)(unsafe.Add(a,_consts[0]))
bB=Fn18785(m,l0+24,bA)
a=m.M
ap= *_i32(a,uint32(bB)+4)
aq= *_i32(a,uint32(ap)+84)
if aq==0{y=z
goto e
}
ar= *_i32(a,uint32(ap)+80)
if ar==0{y=z
goto e
}
D=ar
as=aq
v:h= *_i32(a,uint32(D))
i=0
bC=Fn37986(m,e,h)
a=m.M
if bC==i{goto w
}
E=Fn37988(m,h,42)
a=m.M
if E==0{j=i
goto c
}
F=E-h
bD=Fn37982(m,h,46,F)
a=m.M
if bD!=0{j=i
goto c
}
if h!=E{goto x
}
y:at=E+1
au=Fn37997(m,at)
a=m.M
N=Fn37997(m,e)
a=m.M
av=au+F
if uint32(N)<uint32(av){j=i
goto c
}
bF=Fn37986(m,at,e+N-au)
a=m.M
if bF!=0{j=i
goto c
}
bG=Fn37982(m,e+F,46,N-av)
a=m.M
j=base.B2i32(bG==0)
c:aw=j
z:if aw==0{goto A
}
O= *_i32(a,uint32(D+4))
k=0
if l0==k{goto f
}
bH= *_i32(a,uint32(l0))
if bH!=0{goto f
}
bI= *_i32(a,uint32(l0)+4)
if bI==O{goto f
}
if O==0{goto B
}
d=O
C:bK= *_i32(a,uint32(d)+216)
l=Fn16357(m,bK)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
if l==0{o=k
goto d
}
ay=68
b=l+ay
P=1
bM= *_i32(a,uint32(l0)+1784)
p=bM+ay
G= *_i32(a,uint32(p)+4)
if G==0{ab=P
goto m
}
az=G&3
aA= *_i32(a,uint32(p))
if 4<=uint32(G){goto D
}
aD=f
aE=f
E:S=aE*36+aA+12
aF=az
aG=aD
F:bR= *_i32(a,uint32(S))
aH=1
aI=int32(uint32(bR)>>2)&aH+aG
aJ=aF-aH
if aJ!=0{S=S+36
aF=aJ
aG=aI
goto F
}
q=aI
G:if q==0{ab=P
goto m
}
bS= *_i32(a,uint32(b))
bT= *_i32(a,uint32(b)+4)
T=Fn18828(m,bS,(bT+q)*36,9120936,409)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
if T==0{ac=0
goto n
}
*_i32(a,uint32(b))=T
aK= *_i32(a,uint32(b)+4)
aL= *_i32(a,uint32(p)+4)
if aL!=0{goto H
}
aZ=P
a0=aK+q
I: *_i32(a,uint32(b)+4)=a0
ab=aZ
m:ac=ab
n:if ac==0{o=k
goto d
}
a1=0
cf= *_i32(a,uint32(l0)+1784)
a2=cf+68
a3= *_i32(a,uint32(a2)+4)
if a3==a1{goto o
}
a4= *_i32(a,uint32(b)+4)
if a4==0{goto o
}
cg= *_i32(a,uint32(a2))
ch= *_i32(a,uint32(b))
u=cg
a5=a1
J:ci=int32(*_u16(a,uint32(u)))
a6= *_i32(a,uint32(u)+4)
a7=a4
v=ch
K:cj=int32(*_u16(a,uint32(v)))
if cj==ci{goto L
}
M:a9=a7-1
if a9!=0{a7=a9
v=v+36
goto K
}
N:ba=a5+1
if ba!=a3{u=u+36
a5=ba
goto J
}
o:cl= *_i32(a,uint32(l0)+1860)
if 32<uint32(cl){o=k
goto d
}
cm= *_i32(a,uint32(l0)+744)
if cm==0{goto O
}
bb= *_i32(a,uint32(l)+24)
if uint32(bb)<9{o=k
goto d
}
g=Fn18721(m,bb,4,9133944,5757)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
if g==0{o=k
goto d
}
w= *_i32(a,uint32(l0)+744)
cE= *_i64(a,uint32(w))
*_i64(a,uint32(g))=cE
cF= *_i64(a,uint32(w)+8)
*_i64(a,uint32(g)+8)=cF
cG= *_i64(a,uint32(w)+16)
*_i64(a,uint32(g)+16)=cG
cH= *_i64(a,uint32(w)+24)
*_i64(a,uint32(g)+24)=cH
co= *_i32(a,uint32(w)+32)
*_i32(a,uint32(g)+32)=co
K=g
P:bc= *_i32(a,uint32(d)+112)
*_i32(a,uint32(d)+112)=bc+1
if 0<bc{goto Q
}
o=K
d:Fn18829(m,o,9133944,5791)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
Fn16358(m,l)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
f:y=0
e:return y
s:bj= *_i32(a,uint32(l0)+60)
if bj==0{goto t
}
bk= *_i32(a,uint32(l0)+952)
if bk==0{goto b
}
ak= *_i32(a,uint32(l0)+12)
bl= *_i32(a,uint32(ak)+116)
bm=int32(*_u8(a,uint32(bl)+40))
if bm&8!=0{goto p
}
al= *_i32(a,uint32(ak))
if al<772{goto p
}
if al!=65536{goto b
}
p:bn= *_i32(a,uint32(l0)+1896)
bo= *_i32(a,uint32(bn)+736)
e=bo
goto l
u:bs= *_i32(a,uint32(l0)+2092)
if bs!=0{goto b
}
L= *_i32(a,uint32(l0)+1896)
if L==0{goto b
}
bt= *_i32(a,uint32(L))
if bt==772{goto b
}
bu= *_i32(a,uint32(L)+736)
e=bu
goto l
w:aw=1
goto z
x:bE=Fn37998(m,e,h,F)
a=m.M
if bE!=0{j=i
goto c
}
goto y
A:ax=as-1
if ax!=0{D=D+8
as=ax
goto v
}
y=z
goto e
B:bJ= *_i32(a,uint32(l0)+2596)
d=bJ
goto C
Q:ad= *_i32(a,uint32(l0)+4)
if ad==0{goto i
}
ae= *_i32(a,uint32(l0)+1860)
cr= *_i32(a,uint32(ad)+240)
if ae!=cr{goto i
}
x=l0+1864
af=0
if ae==af{aj=af
goto q
}
ag=x
ah=ad+244
bd=ae
R:be=int32(*_u8(a,uint32(ag)))
bf=int32(*_u8(a,uint32(ah)))
if be==bf{goto S
}
aj=be-bf
q:if aj!=0{goto i
}
cs= *_i32(a,uint32(d)+240)
*_i32(a,uint32(l0)+1860)=cs
cI= *_i64(a,uint32(d)+244)
*_i64(a,uint32(x))=cI
cJ= *_i64(a,uint32(d)+252)
*_i64(a,uint32(x)+8)=cJ
cK= *_i64(a,uint32(d)+260)
*_i64(a,uint32(x)+16)=cK
cL= *_i64(a,uint32(d)+268)
*_i64(a,uint32(x)+24)=cL
i:ct= *_i32(a,uint32(l0)+1784)
Fn16358(m,ct)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
*_i32(a,uint32(l0)+1784)=l
cv= *_i32(a,uint32(l)+24)
*_i32(a,uint32(l0)+188)=cv
if K!=0{goto T
}
U:cy= *_i32(a,uint32(l0)+4)
Fn16427(m,cy)
a=m.M
cz=m.ExcPending
if cz==0{*_i32(a,uint32(l0)+4)=d
goto f
}
a:return 0
D:n=aA+120
aB=f
aC=f
V:bN= *_i32(a,uint32(n-108))
H=2
I=1
bO= *_i32(a,uint32(n-72))
bP= *_i32(a,uint32(n-36))
bQ= *_i32(a,uint32(n))
Q=int32(uint32(bN)>>(uint(H)%32))&I+aB+int32(uint32(bO)>>(uint(H)%32))&I+int32(uint32(bP)>>(uint(H)%32))&I+int32(uint32(bQ)>>(uint(H)%32))&I
R=aC+4
if G&-4!=R{n=n+144
aB=Q
aC=R
goto V
}
if az==0{q=Q
goto G
}
aD=Q
aE=R
goto E
H:aM=0
c=T+aK*36
U=32
aN=aL
J=aM
aO=aM
W:bV= *_i32(a,uint32(p))
r=bV+U
bW=int32(*_u8(a,uint32(r-20)))
if bW&4!=0{goto X
}
aS=c
W=aN
X=J
Y:aT=aO+1
if uint32(aT)<uint32(W){c=aS
U=U+36
aN=W
J=X
aO=aT
goto W
}
b6= *_i32(a,uint32(b)+4)
Y=b6+q
*_i32(a,uint32(b)+4)=Y
if X==0{ac=1
goto n
}
aU= *_i32(a,uint32(b))
if Y!=0{goto Z
}
aY=aU
aa:Fn18829(m,aY,9120936,453)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
aa=0
*_i32(a,uint32(b))=aa
aZ=aa
a0=aa
goto I
X:s=r-32
bX= *_i32(a,uint32(s)+32)
*_i32(a,uint32(c)+32)=bX
cA= *_i64(a,uint32(s)+24)
*_i64(a,uint32(c)+24)=cA
cB= *_i64(a,uint32(s)+16)
*_i64(a,uint32(c)+16)=cB
cC= *_i64(a,uint32(s)+8)
*_i64(a,uint32(c)+8)=cC
cD= *_i64(a,uint32(s))
*_i64(a,uint32(c))=cD
bY= *_i32(a,uint32(r-16))
if bY!=10861{V=J
goto r
}
if J!=0{goto ab
}
bZ= *_i32(a,uint32(r-8))
b0=Fn18843(m,bZ,12,9120936,358)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
*_i32(a,uint32(c)+24)=b0
b2= *_i32(a,uint32(r))
aQ=Fn18843(m,b2,8,9120936,360)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
*_i32(a,uint32(c)+32)=aQ
b4= *_i32(a,uint32(c)+24)
aR=0
V=base.B2i32(b4==aR)|base.B2i32(aQ==aR)
r:b5= *_i32(a,uint32(p)+4)
aS=c+36
W=b5
X=V
goto Y
ab:aP=0
*_i32(a,uint32(c)+32)=aP
*_i32(a,uint32(c)+24)=aP
V=1
goto r
Z:t=aU+32
aV=Y
aW=0
ac:b7= *_i32(a,uint32(t-16))
if b7==10861{goto ad
}
Z=aV
ae:aX=aW+1
if uint32(aX)<uint32(Z){t=t+36
aV=Z
aW=aX
goto ac
}
cd= *_i32(a,uint32(b))
aY=cd
goto aa
ad:b8= *_i32(a,uint32(t-8))
Fn18829(m,b8,9120936,450)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
ca= *_i32(a,uint32(t))
Fn18829(m,ca,9120936,451)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
cc= *_i32(a,uint32(b)+4)
Z=cc
goto ae
af:ck= *_i32(a,uint32(u)+12)
*_i32(a,uint32(v+12))=ck
goto N
j:goto af
L:if a6==2{goto j
}
a8= *_i32(a,uint32(v+4))
if a6==a8{goto j
}
if a8==2{goto j
}
goto M
O:K=0
goto P
S:ai=1
bg=bd-ai
if bg!=0{ag=ag+ai
ah=ah+ai
bd=bg
goto R
}
aj=af
goto q
T:cw= *_i32(a,uint32(l0)+744)
Fn18829(m,cw,9133944,5782)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
*_i32(a,uint32(l0)+744)=K
goto U
}
func Fn1301(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var o,bO,b,bP,bQ,bR,bS,bT,bU,aB,bV,aC,bW,aD,bX,aE int32
var bY,aF,bZ,aG,b0,aH,b1,b2,b3,X,aI,Y,aJ,Z,p,q int32
var aa,b4,b5,aK,aL,aM,H,I,b6,b7,b8,b9,ca,cb,ab,aN int32
var ac,aO,ad,r,s,ae,cc,cd,aP,aQ,aR,J,K,ce,cf,cg int32
var aS,ch,L,af,ag,ci,aT,cj,aU,ck,cl,e,cm,cn,co,cp int32
var aV,cq,cr,ah,aW,ai,aX,aj,t,u,ak,cs,ct,aY,aZ,a0 int32
var N,O,cu,cv,cw,cx,cy,cz,al,a1,am,a2,an,v,w,ao int32
var cA,cB,a3,a4,a5,P,Q,cC,cD,cE,a6,cF,R,f,cG,a7 int32
var cH,a8,cI,a9,S,cJ,ba,cK,d,cL,cM,cN,cO,cP,cQ,cR int32
var bb,cS,c,g,cT,bc,cU,cV,cW,cX,cY,cZ,c0,c1,bd,c2 int32
var c3,c4,be,c5,ap,bf,c6,c7,bg,bh,c8,c9,h,da,db,dc int32
var bi,dd,de,df,dg,dh,di,dj,dk,dl,bj,x,i,y,bk,bl int32
var aq,bm,ar,z,A,as,dm,dn,bn,bo,bp,T,U,do,dp,dq int32
var bq,br,at,bs,au,B,C,av,dr,ds,bt,bu,bv,V,W,dt int32
var du,dv,dw,dx,bw,dy,dz,dA,dB,dC,dD,dE,dF,bx,dG,dH int32
var dI,dJ,by,l,j,D,dK,dL,dM,dN,dO,dP,dQ,dR,dS,dT int32
var E,bz,dU,bA,dV,bB,dW,F,aw,dX,dY,dZ,d0,bC,d1,bD int32
var d2,k,d3,d4,d5,d6,d7,d8,d9,ea,bE,eb,G,ec,bF,bG int32
var bH,bI,ed,ee,ef,ax,ay,eg,eh,az,ei,ej,ek,el,em,en int32
var bJ,bK,eo,ep,bL,n,eq,bM,aA,bN,er,es int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=bQ,bT,cN,cW,c0,db,df,di,dz,dH,dN,d3,d6,ed,eg,ej
_=em
o=0
bO=m.G0
b=bO-112
m.G0=b
bP= *_i32(a,uint32(l0)+8)
bQ=Fn11223(m,bP)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
bS= *_i32(a,uint32(l0)+8)
bT=Fn11225(m,bS,0,0)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
aB= *_i32(a,uint32(l0)+16)
if aB!=0{goto B
}
C:aC= *_i32(a,uint32(l0)+20)
if aC!=0{goto D
}
E: *_i64(a,uint32(l0)+16)=0
aD= *_i32(a,uint32(l0)+24)
if aD!=0{goto F
}
G: *_i64(a,uint32(l0)+24)=0
aE= *_i32(a,uint32(l0)+32)
if aE!=0{goto H
}
I:aF= *_i32(a,uint32(l0)+36)
if aF!=0{goto J
}
K: *_i64(a,uint32(l0)+32)=0
aG= *_i32(a,uint32(l0)+40)
if aG!=0{goto L
}
M: *_i64(a,uint32(l0)+40)=0
aH= *_i32(a,uint32(l1))
if aH==0{e=o
goto c
}
b1=int32(*_u8(a,uint32(aH)))
if b1==0{e=o
goto c
}
bJ=0
*_i64(a,uint32(b)+104)=bJ
*_i64(a,uint32(b)+96)=bJ
b2=Fn1299(m,l0,b+96)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
if b2!=0{goto N
}
aS=0
O:ch= *_i32(a,uint32(b)+96)
L=ch
af=aS
ag=1
p:if L!=0{goto P
}
Q:aT= *_i32(a,uint32(b)+100)
if aT!=0{goto R
}
S:aU= *_i32(a,uint32(b)+104)
if aU!=0{goto T
}
U:if ag==0{e=af
goto c
}
cl= *_i32(a,uint32(l0)+8)
eo= *_i64(a,uint32(cl)+120)
e=base.I32_wrap_i64(eo)
c: *_i32(a,uint32(b)+108)=0
*_i64(a,uint32(b)+100)=0
cm= *_i32(a,uint32(l0)+8)
ep= *_i64(a,uint32(cm)+120)
cn= *_i32(a,uint32(l1))
co=Fn11471(m,cn)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
*_i32(a,uint32(b)+96)=co
aV=base.I32_wrap_i64(ep)
cq=Fn1299(m,l0,b+96)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
if cq!=0{goto V
}
a6=aV
W:cF= *_i32(a,uint32(b)+96)
R=cF
f=a6
q:if R!=0{goto X
}
Y:a7= *_i32(a,uint32(b)+100)
if a7!=0{goto Z
}
aa:a8= *_i32(a,uint32(b)+104)
if a8!=0{goto ab
}
ac:a9=0
if l3!=0{c=a9
goto d
}
if e==f{c=a9
goto d
}
S=Fn11157(m,0,65536)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
if S==0{goto ad
}
d=Fn11439(m)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
n=0
*_i64(a,uint32(d)+8)=n
*_i64(a,uint32(d)+40)=n
*_i64(a,uint32(d)+32)=n
*_i64(a,uint32(d)+24)=n
*_i64(a,uint32(d)+16)=n
*_i64(a,uint32(d))=n
*_i32(a,uint32(d)+12)=1
*_i32(a,uint32(d)+8)=S
cM= *_i32(a,uint32(l0)+8)
cN=Fn11225(m,cM,base.I64_extend_i32_u(e),0)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
cP= *_i32(a,uint32(l0)+8)
cQ=Fn11230(m,cP,S,f-e,0)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
if cQ==0{c=d
goto d
}
*_i32(a,uint32(b)+84)=f
*_i32(a,uint32(b)+80)=e
bb=0
Fn10898(m,bb,2,8781785,b+80)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
bF=d
bG=S
bH= -1
bI=bb
ae:ed=Fn11207(m,bG,3)
a=m.M
ee=m.ExcPending
if ee!=0{goto a
}
Fn1295(m,bF,0)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
ax=bH
ay=bI
af:if ay==0{az=ax
goto r
}
eg=Fn11207(m,ay,3)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
az=ax
r:ei= *_i32(a,uint32(l0)+8)
ej=Fn11223(m,ei)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
el= *_i32(a,uint32(l0)+8)
em=Fn11225(m,el,0,0)
a=m.M
en=m.ExcPending
if en==0{m.G0=b+112
return az
}
a:return 0
B:Fn11415(m,aB)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
goto C
D:Fn11415(m,aC)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
goto E
F:Fn11415(m,aD)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
goto G
H:Fn11415(m,aE)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
goto I
J:Fn11415(m,aF)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
goto K
L:Fn11415(m,aG)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
goto M
ag:L=ab
af=base.I32_wrap_i64(bK)
ag=o
goto p
N:X= *_i32(a,uint32(b)+96)
aI= *_i32(a,uint32(l1))
Y=0
aJ=int32(*_u8(a,uint32(X)))
if aJ==Y{H=aI
I=Y
goto e
}
Z=X+1
p=aI
q=aJ
ah:aa=int32(*_u8(a,uint32(p)))
if aa==0{goto ai
}
if q==aa{goto s
}
b4=Fn37838(m,q)
a=m.M
b5=Fn37838(m,aa)
a=m.M
if b4==b5{goto s
}
H=p
I=q
e:b6=Fn37838(m,I)
a=m.M
b7=int32(*_u8(a,uint32(H)))
b8=Fn37838(m,b7)
a=m.M
if b6-b8==0{L=X
af=o
ag=o
goto p
}
aj:b9= *_i32(a,uint32(l0)+8)
bK= *_i64(a,uint32(b9)+120)
ca=Fn1299(m,l0,b+96)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
if ca==0{goto ak
}
ab= *_i32(a,uint32(b)+96)
aN= *_i32(a,uint32(l1))
ac=0
aO=int32(*_u8(a,uint32(ab)))
if aO==ac{J=aN
K=ac
goto f
}
ad=ab+1
r=aN
s=aO
al:ae=int32(*_u8(a,uint32(r)))
if ae==0{goto am
}
if s==ae{goto t
}
cc=Fn37838(m,s)
a=m.M
cd=Fn37838(m,ae)
a=m.M
if cc==cd{goto t
}
J=r
K=s
f:ce=Fn37838(m,K)
a=m.M
cf=int32(*_u8(a,uint32(J)))
cg=Fn37838(m,cf)
a=m.M
if ce-cg!=0{goto aj
}
goto ag
an:H=aL
I=Y
goto e
ai:H=p
I=q
goto e
s:aK=1
aL=p+aK
aM=int32(*_u8(a,uint32(Z)))
if aM!=0{Z=Z+aK
p=aL
q=aM
goto ah
}
goto an
ak:aS=base.I32_wrap_i64(bK)
goto O
ao:J=aQ
K=ac
goto f
am:J=r
K=s
goto f
t:aP=1
aQ=r+aP
aR=int32(*_u8(a,uint32(ad)))
if aR!=0{ad=ad+aP
r=aQ
s=aR
goto al
}
goto ao
P:Fn11415(m,L)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
goto Q
R:Fn11415(m,aT)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
goto S
T:Fn11415(m,aU)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
goto U
ap:R=al
f=base.I32_wrap_i64(bL)
goto q
V:ah= *_i32(a,uint32(b)+96)
aW= *_i32(a,uint32(l1))
ai=0
aX=int32(*_u8(a,uint32(ah)))
if aX==ai{N=aW
O=ai
goto g
}
aj=ah+1
t=aW
u=aX
aq:ak=int32(*_u8(a,uint32(t)))
if ak==0{goto ar
}
if u==ak{goto u
}
cs=Fn37838(m,u)
a=m.M
ct=Fn37838(m,ak)
a=m.M
if cs==ct{goto u
}
N=t
O=u
g:cu=Fn37838(m,O)
a=m.M
cv=int32(*_u8(a,uint32(N)))
cw=Fn37838(m,cv)
a=m.M
if cu-cw!=0{R=ah
f=aV
goto q
}
as:cx= *_i32(a,uint32(l0)+8)
bL= *_i64(a,uint32(cx)+120)
cy=Fn1299(m,l0,b+96)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
if cy==0{goto at
}
al= *_i32(a,uint32(b)+96)
a1= *_i32(a,uint32(l1))
am=0
a2=int32(*_u8(a,uint32(al)))
if a2==am{P=a1
Q=am
goto h
}
an=al+1
v=a1
w=a2
au:ao=int32(*_u8(a,uint32(v)))
if ao==0{goto av
}
if w==ao{goto v
}
cA=Fn37838(m,w)
a=m.M
cB=Fn37838(m,ao)
a=m.M
if cA==cB{goto v
}
P=v
Q=w
h:cC=Fn37838(m,Q)
a=m.M
cD=int32(*_u8(a,uint32(P)))
cE=Fn37838(m,cD)
a=m.M
if cC-cE==0{goto as
}
goto ap
aw:N=aZ
O=ai
goto g
ar:N=t
O=u
goto g
u:aY=1
aZ=t+aY
a0=int32(*_u8(a,uint32(aj)))
if a0!=0{aj=aj+aY
t=aZ
u=a0
goto aq
}
goto aw
at:a6=base.I32_wrap_i64(bL)
goto W
ax:P=a4
Q=am
goto h
av:P=v
Q=w
goto h
v:a3=1
a4=v+a3
a5=int32(*_u8(a,uint32(an)))
if a5!=0{an=an+a3
v=a4
w=a5
goto au
}
goto ax
X:Fn11415(m,R)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
goto Y
Z:Fn11415(m,a7)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
goto aa
ab:Fn11415(m,a8)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
goto ac
d:g=Fn11157(m,0,65536)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
if g==0{goto ay
}
cV= *_i32(a,uint32(l0)+8)
cW=Fn11225(m,cV,0,2)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
cY= *_i32(a,uint32(l0)+8)
eq= *_i64(a,uint32(cY)+120)
if f==base.I32_wrap_i64(eq){goto w
}
cZ= *_i32(a,uint32(l0)+8)
c0=Fn11225(m,cZ,base.I64_extend_i32_u(f),0)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
bd= -1
c2= *_i32(a,uint32(l0)+8)
c3=Fn11230(m,c2,g,bd,0)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
if c3==0{goto w
}
be=0
Fn10898(m,be,2,8781740,be)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
G=bd
i:if c==0{ax=G
ay=g
goto af
}
ec= *_i32(a,uint32(c)+8)
bF=c
bG=ec
bH=G
bI=g
goto ae
ad:ba=0
Fn10898(m,ba,2,8781887,ba)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
az= -1
goto r
j:G= -1
goto i
ay:bc=0
Fn10898(m,bc,2,8781887,bc)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
goto j
w:if l2!=0{goto az
}
aA:c7= *_i32(a,uint32(l0)+8)
if l3!=0{goto aB
}
bg=e
aC:bM=base.I64_extend_i32_u(bg)
bh=Fn11227(m,c7,bM)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
if bh!=0{goto aD
}
h=0
da= *_i32(a,uint32(l0)+8)
db=Fn11225(m,da,bM,h)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
bi= *_i32(a,uint32(l1)+4)
if bi==0{k=h
goto b
}
dd=int32(*_u8(a,uint32(bi)))
if dd==0{k=h
goto b
}
if l3!=0{F=h
goto k
}
if c==0{F=h
goto k
}
aA=0
*_i64(a,uint32(b)+104)=aA
*_i64(a,uint32(b)+96)=aA
de= *_i32(a,uint32(c)+8)
df=Fn11225(m,de,aA,0)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
dh= *_i32(a,uint32(l0)+8)
di=Fn11225(m,dh,0,2)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
dk=Fn1299(m,c,b+96)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
if dk==0{E=h
goto l
}
bj=0
x=bj
i=bj
y=h
aE:bk= *_i32(a,uint32(b)+96)
bl= *_i32(a,uint32(l1))
aq=0
bm=int32(*_u8(a,uint32(bk)))
if bm==aq{T=bl
U=aq
goto m
}
ar=bk+1
z=bl
A=bm
aF:as=int32(*_u8(a,uint32(z)))
if as==0{goto aG
}
if A==as{goto x
}
dm=Fn37838(m,A)
a=m.M
dn=Fn37838(m,as)
a=m.M
if dm==dn{goto x
}
T=z
U=A
m:do=Fn37838(m,U)
a=m.M
dp=int32(*_u8(a,uint32(T)))
dq=Fn37838(m,dp)
a=m.M
if do-dq!=0{l=x
j=i
D=y
goto y
}
bq= *_i32(a,uint32(b)+100)
br= *_i32(a,uint32(l1)+4)
at=0
bs=int32(*_u8(a,uint32(bq)))
if bs==at{V=br
W=at
goto n
}
au=bq+1
B=br
C=bs
aH:av=int32(*_u8(a,uint32(B)))
if av==0{goto aI
}
if C==av{goto z
}
dr=Fn37838(m,C)
a=m.M
ds=Fn37838(m,av)
a=m.M
if dr==ds{goto z
}
V=B
W=C
n:dt=Fn37838(m,W)
a=m.M
du=int32(*_u8(a,uint32(V)))
dv=Fn37838(m,du)
a=m.M
if dt-dv==0{goto aJ
}
dJ= *_i32(a,uint32(c)+8)
er= *_i64(a,uint32(dJ)+120)
l=base.I32_wrap_i64(er)
j=i
D=y
y:dK=Fn1299(m,c,b+96)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
if dK!=0{x=l
i=j
y=D
goto aE
}
if l==j{E=D
goto l
}
dM= *_i32(a,uint32(c)+8)
dN=Fn11225(m,dM,base.I64_extend_i32_u(j),0)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
dP= *_i32(a,uint32(c)+8)
dQ= *_i32(a,uint32(l0)+8)
dR=Fn11230(m,dP,dQ,l-j,0)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
if dR==0{E=D
goto l
}
*_i32(a,uint32(b)+36)=j
*_i32(a,uint32(b)+32)=l
Fn10898(m,0,2,8781838,b+32)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
E= -1
l:bz= *_i32(a,uint32(b)+96)
if bz!=0{goto aK
}
aL:bA= *_i32(a,uint32(b)+100)
if bA!=0{goto aM
}
aN:bB= *_i32(a,uint32(b)+104)
if bB==0{F=E
goto k
}
Fn11415(m,bB)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
F=E
k:if l2==0{k=F
goto b
}
if e!=f{goto o
}
aw= *_i32(a,uint32(l1))
if aw==0{goto o
}
dX=int32(*_u8(a,uint32(aw)))
if dX==0{goto o
}
dY= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(b)+16)=aw
Fn11224(m,dY,9774193,b+16)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
o:d0= *_i32(a,uint32(l0)+8)
bC= *_i32(a,uint32(l2))
d1= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b))=d1
if bC!=0{goto aO
}
bD=9844351
aP: *_i32(a,uint32(b)+4)=bD
Fn11224(m,d0,9732998,b)
a=m.M
d2=m.ExcPending
if d2!=0{goto a
}
k=F
b:es= *_i64(a,uint32(g)+120)
if es==0{G=k
goto i
}
d3=Fn11225(m,g,0,0)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
d5= *_i32(a,uint32(l0)+8)
d6=Fn11225(m,d5,0,2)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
d8= *_i32(a,uint32(l0)+8)
d9=Fn11230(m,g,d8,-1,0)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
if d9==0{G=k
goto i
}
bE=0
Fn13876(m,bE,9040862,bE)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
goto j
az:ap=0
bf= *_i32(a,uint32(l1)+4)
if bf==ap{k=ap
goto b
}
c6=int32(*_u8(a,uint32(bf)))
if c6==0{k=ap
goto b
}
goto aA
aB:bg=f
goto aC
aD: *_i32(a,uint32(b)+64)=bh
Fn10898(m,0,2,9105236,b- -64)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
goto j
aQ:T=bo
U=aq
goto m
aG:T=z
U=A
goto m
x:bn=1
bo=z+bn
bp=int32(*_u8(a,uint32(ar)))
if bp!=0{ar=ar+bn
z=bo
A=bp
goto aF
}
goto aQ
A:l=bw
j=bw
D=by
goto y
aR:V=bu
W=at
goto n
aI:V=B
W=C
goto n
z:bt=1
bu=B+bt
bv=int32(*_u8(a,uint32(au)))
if bv!=0{au=au+bt
B=bu
C=bv
goto aH
}
goto aR
aJ:if l4!=0{goto aS
}
aT:dx= *_i32(a,uint32(c)+8)
bN= *_i64(a,uint32(dx)+120)
bw=base.I32_wrap_i64(bN)
if x==i{by=y
goto A
}
dy= *_i32(a,uint32(c)+8)
dz=Fn11225(m,dy,base.I64_extend_i32_u(i),0)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
dB= *_i32(a,uint32(c)+8)
dC= *_i32(a,uint32(l0)+8)
dD=Fn11230(m,dB,dC,x-i,0)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
if dD!=0{goto aU
}
bx=y
aV:dG= *_i32(a,uint32(c)+8)
dH=Fn11225(m,dG,bN&4294967295,0)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
by=bx
goto A
aS:dw=1
*_u8(a,uint32(l4))=uint8(dw)
goto aT
aU: *_i32(a,uint32(b)+52)=i
*_i32(a,uint32(b)+48)=x
Fn10898(m,0,2,8781838,b+48)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
bx= -1
goto aV
aK:Fn11415(m,bz)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
goto aL
aM:Fn11415(m,bA)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
goto aN
aO:bD=bC
goto aP
}
func Fn1553(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var a9,ba,bb,f,bc,P,bd,be,bf,bg,bh,bi,bj,bk,bl,bm int32
var bn,bo,bp,bq,D,br,Q,E,l,R,al,bs,bt,am,bu,n int32
var an,j,bv,bw,bx,ao,by,bz,bA,bB,bC,bD,bE,bF,o,bG int32
var bH,bI,bJ,bK,bL,bM,bN,bO,bP,bQ,bR,bS,ap,bT,bU,bV int32
var bW,bX,bY,bZ,b0,S,b1,b2,b3,b4,aq,b5,b6,b7,b8,b9 int32
var ca,cb,cc,c,cd,ce,cf,cg,ch,ci,ar,i,cj,ck,cl,cm int32
var cn,co,cp,cq,cr,cs,T,F,p,U,as,ct,cu,at,cv,q int32
var au,cw,cx,cy,cz,cA,cB,cC,cD,cE,V,G,r,W,av,cF int32
var cG,aw,cH,s,ax,ay,az,cI,cJ,cK,cL,cM,cN,cO,cP,cQ int32
var cR,cS,X,H,t,Y,aA,cT,cU,aB,cV,u,aC,cW,cX,cY int32
var cZ,c0,c1,c2,c3,c4,aD,aE,c5,aF,c6,c7,c8,c9,da,db int32
var dc,dd,de,df,dg,dh,di,dj,dk,dl,dm,dn,aG,v,do,aH int32
var dp,dq,dr,ds,dt,du,dv,dw,dx,dy,dz,dA,dB,aI,dC,dD int32
var dE,dF,aJ,aK,Z,dG,dH,dI,dJ,dK,dL,dM,dN,dO,dP,dQ int32
var dR,dS,dT,dU,dV,dW,aL,aa,I,w,ab,aM,dX,dY,aN,dZ int32
var x,aO,ac,aP,ad,ae,aQ,d0,aR,J,d1,af,aS,aT,d2,ag int32
var K,d3,d4,d,y,L,aU,d5,d6,d7,d8,aV,d9,ea,eb,ec int32
var aW,aX,ed,ee,ef,eg,ah,eh,ei,ej,z,ek,aY,el,em,en int32
var eo,ep,eq,aZ,er,es,et,g,ai,eu,ev,ew,ex,ey,ez,eA int32
var eB,eC,eD,eE,eF,eG,eH,eI,a0,A,a1,k,eJ,eK,eL,e int32
var B,N,a2,eM,eN,eO,eP,a3,eQ,eR,eS,eT,a4,a5,eU,eV int32
var eW,eX,aj,eY,eZ,e0,C,e1,a6,e2,e3,e4,e5,e6,e7,a7 int32
var e8,e9,fa,h,a8,ak,fb,fc,fd,fe,ff,fg,fh,fi,fj,fk int32
var b,O,fl int32
var fm,fn,fo,fp,fq,fr,fs,ft,fu,fv,fw int64
a9=m.G0
ba=m.G4
if a9-ba<65536{goto A
}
bb=m.G0
m.G0=bb-32
if l1==0{goto B
}
f=l1
p:bc= *_i32(a,uint32(f)+4)
switch bc-1{case 0:goto C
default:case 2,3:goto D
case 4:goto E
case 6:goto F
case 7:goto G
case 10:goto H
case 13:goto I
}
e:A=f
q:a1= *_i32(a,uint32(A)+24)
if a1!=0{f=a1
goto p
}
k= *_i32(a,uint32(A)+20)
if l2==k{goto J
}
eJ= *_i32(a,uint32(k)+4)
if eJ!=1{A=k
goto q
}
eK= *(*int32)(unsafe.Add(a,_consts[1]))
eL=Fn1580(m,k,eK)
a=m.M
if eL==0{goto g
}
e= *_i32(a,uint32(k)+8)
B=Fn37997(m,e)
a=m.M
switch B-2{case 0:goto K
case 1:goto L
case 2:goto M
case 3:goto N
case 4:goto O
case 5:goto P
case 6:goto Q
default:}
g:a8=0
R:if a8!=0{A=k
goto q
}
ak= -1
fb= *_i32(a,uint32(l0)+8)
fc= *_i32(a,uint32(l0)+4)
fd=m.T0[fc].(func(*base.Module,int32,int32,int32)int32)(m,fb,9437774,2)
a=m.M
fe=m.ExcPending
if fe!=0{goto a
}
if fd!=0{b=ak
goto b
}
ff=Fn1555(m,l0,k)
a=m.M
fg=m.ExcPending
if fg!=0{goto a
}
if ff!=0{b=ak
goto b
}
fh= *_i32(a,uint32(l0)+8)
fi= *_i32(a,uint32(l0)+4)
fj=m.T0[fi].(func(*base.Module,int32,int32,int32)int32)(m,fh,9358281,1)
a=m.M
fk=m.ExcPending
if fk!=0{goto a
}
if fj==0{A=k
goto q
}
b=ak
b:O=b
r:fl=m.G0
m.G0=fl+32
return O
A:base.Wasm_trap_unreachable()
for{}
B:O=0
goto r
u:if a0==0{goto e
}
O= -1
goto r
i:eE= *_i32(a,uint32(l0)+8)
eF= *_i32(a,uint32(f)+40)
eG= *_i32(a,uint32(l0))
eH=m.T0[eG].(func(*base.Module,int32,int32)int32)(m,eE,eF)
a=m.M
eI=m.ExcPending
if eI!=0{goto a
}
a0=eH
goto u
v:dT= *_i32(a,uint32(l0)+8)
dU= *_i32(a,uint32(l0)+4)
dV=m.T0[dU].(func(*base.Module,int32,int32,int32)int32)(m,dT,9358281,1)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
if dV!=0{b=c
goto b
}
aL= *_i32(a,uint32(f)+12)
aa= *(*int32)(unsafe.Add(a,_consts[1]))
I=0
w= *_i32(a,uint32(f)+36)
if w==I{x=I
goto k
}
ab= *_i32(a,uint32(w)+16)
if aa==ab{goto S
}
if ab&1!=0{goto T
}
aM=ab
U:if aM!=0{x=I
goto k
}
dX= *_i32(a,uint32(w)+8)
dY=Fn15581(m,dX,aa)
a=m.M
if dY==0{x=I
goto k
}
aN=1
dZ= *_i32(a,uint32(w)+16)
if dZ!=0{x=aN
goto k
}
*_i32(a,uint32(w)+16)=aa
x=aN
k:aO=x
V:if aO==0{K=aL
goto w
}
ac= *_i32(a,uint32(f)+8)
aP=8894421
if ac==aP{goto W
}
if ac==0{goto X
}
ad=ac
ae=aP
Y:aQ=int32(*_u8(a,uint32(ad)))
d0=int32(*_u8(a,uint32(ae)))
if aQ!=d0{goto Z
}
aR=1
if aQ!=0{ad=ad+aR
ae=ae+aR
goto Y
}
J=1
s:if J==0{K=aL
goto w
}
d1= *_i32(a,uint32(l0)+12)
af=0
aS= *_i32(a,uint32(d1)+72)
if aS==af{ag=af
goto x
}
aT=Fn13327(m,aS,base.I64_rotl(base.I64_extend_i32_u(f),int64(60)))
a=m.M
if aT==0{ag=af
goto x
}
d2= *_i32(a,uint32(aT))
ag=d2
x:K=ag
w:d3= *(*int32)(unsafe.Add(a,_consts[1]))
d4=Fn1580(m,f,d3)
a=m.M
if d4==0{goto h
}
d= *_i32(a,uint32(f)+8)
y=Fn37997(m,d)
a=m.M
switch y-2{case 0:goto aa
case 1:goto ab
case 2:goto ac
case 3:goto ad
case 4:goto ae
case 5:goto af
case 6:goto ag
default:}
h:ai=0
ah:if K!=0{goto ai
}
if ai!=0{goto e
}
eu= *_i32(a,uint32(l0)+8)
ev= *_i32(a,uint32(l0)+4)
ew=m.T0[ev].(func(*base.Module,int32,int32,int32)int32)(m,eu,9437774,2)
a=m.M
ex=m.ExcPending
if ex!=0{goto a
}
if ew!=0{b=c
goto b
}
ey=Fn1555(m,l0,f)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
if ey!=0{b=c
goto b
}
eA= *_i32(a,uint32(l0)+8)
eB= *_i32(a,uint32(l0)+4)
eC=m.T0[eB].(func(*base.Module,int32,int32,int32)int32)(m,eA,9358281,1)
a=m.M
eD=m.ExcPending
if eD!=0{goto a
}
if eC==0{goto e
}
b=c
goto b
E:Z= -1
dG= *_i32(a,uint32(l0)+8)
dH= *_i32(a,uint32(l0)+4)
dI=m.T0[dH].(func(*base.Module,int32,int32,int32)int32)(m,dG,9582293,1)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
if dI!=0{b=Z
goto b
}
dK= *_i32(a,uint32(l0)+8)
dL= *_i32(a,uint32(f)+8)
dM= *_i32(a,uint32(l0))
dN=m.T0[dM].(func(*base.Module,int32,int32)int32)(m,dK,dL)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
if dN!=0{b=Z
goto b
}
dP= *_i32(a,uint32(l0)+8)
dQ= *_i32(a,uint32(l0)+4)
dR=m.T0[dQ].(func(*base.Module,int32,int32,int32)int32)(m,dP,9360477,1)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
if dR!=0{b=Z
goto b
}
goto e
H:aK= *_i32(a,uint32(f)+12)
if aK!=0{f=aK
goto p
}
goto e
C:c= -1
cd= *_i32(a,uint32(l0)+8)
ce= *_i32(a,uint32(l0)+4)
cf=m.T0[ce].(func(*base.Module,int32,int32,int32)int32)(m,cd,9359045,1)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
if cf!=0{b=c
goto b
}
ch=Fn1555(m,l0,f)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
if ch!=0{b=c
goto b
}
ar= *_i32(a,uint32(f)+44)
if ar==0{goto v
}
i=ar
aj:cj= *_i32(a,uint32(l0)+8)
ck= *_i32(a,uint32(l0)+4)
cl=m.T0[ck].(func(*base.Module,int32,int32,int32)int32)(m,cj,9718121,1)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
if cl!=0{b=c
goto b
}
cn= *_i32(a,uint32(i)+36)
if cn==0{goto ak
}
T= *(*int32)(unsafe.Add(a,_consts[2]))
F=0
p= *_i32(a,uint32(i)+36)
if p==F{q=F
goto l
}
U= *_i32(a,uint32(p)+16)
if T==U{goto al
}
if U&1!=0{goto am
}
as=U
an:if as!=0{q=F
goto l
}
ct= *_i32(a,uint32(p)+8)
cu=Fn15581(m,ct,T)
a=m.M
if cu==0{q=F
goto l
}
at=1
cv= *_i32(a,uint32(p)+16)
if cv!=0{q=at
goto l
}
*_i32(a,uint32(p)+16)=T
q=at
l:au=q
ao:if au!=0{goto ap
}
V= *(*int32)(unsafe.Add(a,_consts[3]))
G=0
r= *_i32(a,uint32(i)+36)
if r==G{s=G
goto m
}
W= *_i32(a,uint32(r)+16)
if V==W{goto aq
}
if W&1!=0{goto ar
}
av=W
as:if av!=0{s=G
goto m
}
cF= *_i32(a,uint32(r)+8)
cG=Fn15581(m,cF,V)
a=m.M
if cG==0{s=G
goto m
}
aw=1
cH= *_i32(a,uint32(r)+16)
if cH!=0{s=aw
goto m
}
*_i32(a,uint32(r)+16)=V
s=aw
m:ax=s
at:if ax!=0{goto au
}
X= *(*int32)(unsafe.Add(a,_consts[4]))
H=0
t= *_i32(a,uint32(i)+36)
if t==H{u=H
goto n
}
Y= *_i32(a,uint32(t)+16)
if X==Y{goto av
}
if Y&1!=0{goto aw
}
aA=Y
ax:if aA!=0{u=H
goto n
}
cT= *_i32(a,uint32(t)+8)
cU=Fn15581(m,cT,X)
a=m.M
if cU==0{u=H
goto n
}
aB=1
cV= *_i32(a,uint32(t)+16)
if cV!=0{u=aB
goto n
}
*_i32(a,uint32(t)+16)=X
u=aB
n:aC=u
ay:if aC!=0{goto az
}
aD= *_i32(a,uint32(l0)+8)
aE= *_i32(a,uint32(l0))
c5= *_i32(a,uint32(i)+36)
aF= *_i32(a,uint32(c5)+12)
if aF==0{goto aA
}
c9=m.T0[aE].(func(*base.Module,int32,int32)int32)(m,aD,aF)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
if c9!=0{b=c
goto b
}
db= *_i32(a,uint32(l0)+8)
dc= *_i32(a,uint32(l0)+4)
dd=m.T0[dc].(func(*base.Module,int32,int32,int32)int32)(m,db,9362624,1)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
if dd!=0{b=c
goto b
}
df= *_i32(a,uint32(l0)+8)
dg= *_i32(a,uint32(i)+8)
dh= *_i32(a,uint32(l0))
di=m.T0[dh].(func(*base.Module,int32,int32)int32)(m,df,dg)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
if di!=0{b=c
goto b
}
j:dk= *_i32(a,uint32(l0)+8)
dl= *_i32(a,uint32(l0)+4)
dm=m.T0[dl].(func(*base.Module,int32,int32,int32)int32)(m,dk,9597001,2)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
if dm!=0{b=c
goto b
}
aG= *_i32(a,uint32(i)+12)
if aG!=0{goto aB
}
aC:dC= *_i32(a,uint32(l0)+8)
dD= *_i32(a,uint32(l0)+4)
dE=m.T0[dD].(func(*base.Module,int32,int32,int32)int32)(m,dC,9599225,1)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
if dE!=0{b=c
goto b
}
aJ= *_i32(a,uint32(i)+24)
if aJ!=0{i=aJ
goto aj
}
goto v
G:S= -1
b1= *_i32(a,uint32(l0)+8)
b2= *_i32(a,uint32(l0)+4)
b3=m.T0[b2].(func(*base.Module,int32,int32,int32)int32)(m,b1,9510581,4)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
if b3!=0{b=S
goto b
}
aq= *_i32(a,uint32(f)+40)
if aq!=0{goto aD
}
aE:b9= *_i32(a,uint32(l0)+8)
ca= *_i32(a,uint32(l0)+4)
cb=m.T0[ca].(func(*base.Module,int32,int32,int32)int32)(m,b9,9357934,3)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
if cb!=0{b=S
goto b
}
goto e
F:o= -1
bG= *_i32(a,uint32(l0)+8)
bH= *_i32(a,uint32(l0)+4)
bI=m.T0[bH].(func(*base.Module,int32,int32,int32)int32)(m,bG,9335456,2)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
if bI!=0{b=o
goto b
}
bK= *_i32(a,uint32(l0)+8)
bL= *_i32(a,uint32(f)+8)
bM= *_i32(a,uint32(l0))
bN=m.T0[bM].(func(*base.Module,int32,int32)int32)(m,bK,bL)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
if bN!=0{b=o
goto b
}
bP= *_i32(a,uint32(l0)+8)
bQ= *_i32(a,uint32(l0)+4)
bR=m.T0[bQ].(func(*base.Module,int32,int32,int32)int32)(m,bP,9718121,1)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
if bR!=0{b=o
goto b
}
ap= *_i32(a,uint32(f)+40)
if ap!=0{goto aF
}
aG:bX= *_i32(a,uint32(l0)+8)
bY= *_i32(a,uint32(l0)+4)
bZ=m.T0[bY].(func(*base.Module,int32,int32,int32)int32)(m,bX,9358281,1)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
if bZ!=0{b=o
goto b
}
goto e
D:bq= *_i32(a,uint32(f)+40)
if bq==0{goto e
}
D= *_i32(a,uint32(f)+20)
if D==0{goto f
}
br= *_i32(a,uint32(D)+4)
if br!=1{goto f
}
Q= *(*int32)(unsafe.Add(a,_consts[1]))
E=0
l= *_i32(a,uint32(D)+36)
if l==E{n=E
goto o
}
R= *_i32(a,uint32(l)+16)
if Q==R{goto aH
}
if R&1!=0{goto aI
}
al=R
aJ:if al!=0{n=E
goto o
}
bs= *_i32(a,uint32(l)+8)
bt=Fn15581(m,bs,Q)
a=m.M
if bt==0{n=E
goto o
}
am=1
bu= *_i32(a,uint32(l)+16)
if bu!=0{n=am
goto o
}
*_i32(a,uint32(l)+16)=Q
n=am
o:an=n
aK:if an==0{goto f
}
j= *_i32(a,uint32(D)+8)
bv=Fn37997(m,j)
a=m.M
switch bv-3{case 0:goto aL
default:case 2:goto aM
case 3:goto aN
case 4:goto aO
case 5:goto aP
case 6:goto aQ
}
f:bD= *_i32(a,uint32(f)+40)
bE=Fn1554(m,l0,bD,0)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
a0=bE
goto u
I:P= -1
bd= *_i32(a,uint32(l0)+8)
be= *_i32(a,uint32(l0)+4)
bf=m.T0[be].(func(*base.Module,int32,int32,int32)int32)(m,bd,9609053,10)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if bf!=0{b=P
goto b
}
bh= *_i32(a,uint32(l0)+8)
bi= *_i32(a,uint32(f)+8)
bj= *_i32(a,uint32(l0))
bk=m.T0[bj].(func(*base.Module,int32,int32)int32)(m,bh,bi)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
if bk!=0{b=P
goto b
}
bm= *_i32(a,uint32(l0)+8)
bn= *_i32(a,uint32(l0)+4)
bo=m.T0[bn].(func(*base.Module,int32,int32,int32)int32)(m,bm,9358281,1)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
if bo!=0{b=P
goto b
}
goto e
a:return 0
aH:an=1
goto aK
aI:al=0
goto aJ
aM:bB= *_i32(a,uint32(j))
bC=int32(*_u16(a,uint32(j+4)))
if bB^1819898995|(bC^101)==0{goto i
}
goto f
aQ:fp= *_i64(a,uint32(j))
fq=int64(*_u16(a,uint32(j+8)))
if fp^8675468274762345584|(fq^116)!=0{goto f
}
goto i
aP:fn=int64(*_u8(a,uint32(j+8)))
fo= *_i64(a,uint32(j))
if fn|(fo^8315172552308060014)==0{goto i
}
goto f
aO:fm= *_i64(a,uint32(j))
if fm==28258971087630190{goto i
}
goto f
aN:bx= *_i32(a,uint32(j))
ao=j+3
by= *_i32(a,uint32(ao))
if bx^1769104243|(by^7630953)==0{goto i
}
bz= *_i32(a,uint32(j))
bA= *_i32(a,uint32(ao))
if bz^1634887273|(bA^6647137)==0{goto i
}
goto f
aL:bw= *_i32(a,uint32(j))
if bw==7368056{goto i
}
goto f
aF:bT= *_i32(a,uint32(l0)+8)
bU= *_i32(a,uint32(l0))
bV=m.T0[bU].(func(*base.Module,int32,int32)int32)(m,bT,ap)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
if bV!=0{b=o
goto b
}
goto aG
aD:b5= *_i32(a,uint32(l0)+8)
b6= *_i32(a,uint32(l0))
b7=m.T0[b6].(func(*base.Module,int32,int32)int32)(m,b5,aq)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
if b7!=0{b=S
goto b
}
goto aE
ak:co= *_i32(a,uint32(l0)+8)
cp= *_i32(a,uint32(i)+8)
cq= *_i32(a,uint32(l0))
cr=m.T0[cq].(func(*base.Module,int32,int32)int32)(m,co,cp)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
if cr==0{goto j
}
b=c
goto b
al:au=1
goto ao
am:as=0
goto an
ap:cw= *_i32(a,uint32(l0)+8)
cx= *_i32(a,uint32(l0)+4)
cy=m.T0[cx].(func(*base.Module,int32,int32,int32)int32)(m,cw,9361414,4)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
if cy!=0{b=c
goto b
}
cA= *_i32(a,uint32(l0)+8)
cB= *_i32(a,uint32(i)+8)
cC= *_i32(a,uint32(l0))
cD=m.T0[cC].(func(*base.Module,int32,int32)int32)(m,cA,cB)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
if cD==0{goto j
}
b=c
goto b
aq:ax=1
goto at
ar:av=0
goto as
au:ay= *_i32(a,uint32(l0)+8)
az= *_i32(a,uint32(l0)+4)
cI= *_i32(a,uint32(i)+8)
cJ=Fn37990(m,cI,8565601)
a=m.M
if cJ==0{goto aR
}
cM=m.T0[az].(func(*base.Module,int32,int32,int32)int32)(m,ay,9361076,6)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
if cM!=0{b=c
goto b
}
cO= *_i32(a,uint32(l0)+8)
cP= *_i32(a,uint32(i)+8)
cQ= *_i32(a,uint32(l0))
cR=m.T0[cQ].(func(*base.Module,int32,int32)int32)(m,cO,cP)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
if cR==0{goto j
}
b=c
goto b
aR:cK=m.T0[az].(func(*base.Module,int32,int32,int32)int32)(m,ay,8565601,5)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
if cK==0{goto j
}
b=c
goto b
av:aC=1
goto ay
aw:aA=0
goto ax
az:cW= *_i32(a,uint32(l0)+8)
cX= *_i32(a,uint32(l0)+4)
cY=m.T0[cX].(func(*base.Module,int32,int32,int32)int32)(m,cW,9361506,6)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
if cY!=0{b=c
goto b
}
c0= *_i32(a,uint32(l0)+8)
c1= *_i32(a,uint32(i)+8)
c2= *_i32(a,uint32(l0))
c3=m.T0[c2].(func(*base.Module,int32,int32)int32)(m,c0,c1)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
if c3==0{goto j
}
b=c
goto b
aA:c6= *_i32(a,uint32(i)+8)
c7=m.T0[aE].(func(*base.Module,int32,int32)int32)(m,aD,c6)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
if c7==0{goto j
}
b=c
goto b
aB:v=aG
aS:do= *_i32(a,uint32(v)+4)
switch do-3{case 0:goto aT
default:case 2:goto aU
}
t:aI= *_i32(a,uint32(v)+24)
if aI!=0{v=aI
goto aS
}
goto aC
aU:dr= *_i32(a,uint32(l0)+8)
ds= *_i32(a,uint32(l0)+4)
dt=m.T0[ds].(func(*base.Module,int32,int32,int32)int32)(m,dr,9582293,1)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
if dt!=0{b=c
goto b
}
dv= *_i32(a,uint32(v)+8)
dw=Fn1554(m,l0,dv,1)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
if dw!=0{b=c
goto b
}
dy= *_i32(a,uint32(l0)+8)
dz= *_i32(a,uint32(l0)+4)
dA=m.T0[dz].(func(*base.Module,int32,int32,int32)int32)(m,dy,9360477,1)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
if dA!=0{b=c
goto b
}
goto t
aT:aH= *_i32(a,uint32(v)+40)
if aH==0{goto t
}
dp=Fn1554(m,l0,aH,1)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
if dp==0{goto t
}
b=c
goto b
S:aO=1
goto V
T:aM=0
goto U
W:J=1
goto s
X:J=0
goto s
Z:J=0
goto s
c:ai=g
goto ah
y:g=1
goto c
af:ft= *_i64(a,uint32(d))
if ft!=28268948331128674{goto h
}
goto y
ag:fr=int64(*_u8(a,uint32(d+8)))
fs= *_i64(a,uint32(d))
if fr|(fs^8389765641417220450)!=0{goto h
}
goto y
ae:aZ=1
er= *_i32(a,uint32(d))
es= *_i32(a,uint32(d+3))
if er^1920298867|(es^6644594)==0{g=aZ
goto c
}
et=Fn37983(m,d,8764904,y+1)
a=m.M
if et==0{g=aZ
goto c
}
goto h
ad:z=1
ek= *_i32(a,uint32(d))
aY=d+4
el=int32(*_u16(a,uint32(aY)))
if ek^1700949349|(el^100)==0{g=z
goto c
}
em= *_i32(a,uint32(d))
en=int32(*_u16(a,uint32(aY)))
if em^1970302569|(en^116)==0{g=z
goto c
}
eo=Fn37983(m,d,8811066,y+1)
a=m.M
if eo==0{g=z
goto c
}
ep=Fn37983(m,d,8933358,y+1)
a=m.M
if ep==0{g=z
goto c
}
eq=Fn37983(m,d,8781093,y+1)
a=m.M
if eq!=0{goto h
}
g=z
goto c
ab:ah=1
eh= *_i32(a,uint32(d))
if eh==7106403{g=ah
goto c
}
ei= *_i32(a,uint32(d))
if ei==6778217{g=ah
goto c
}
ej= *_i32(a,uint32(d))
if ej!=7496311{goto h
}
g=ah
goto c
aa:aW=1
aX=d+2
ed=int32(*_u8(a,uint32(aX)))
ee=int32(*_u16(a,uint32(d)))
if ed|(ee^29282)==0{g=aW
goto c
}
ef=int32(*_u8(a,uint32(aX)))
eg=int32(*_u16(a,uint32(d)))
if ef|(eg^29288)!=0{goto h
}
g=aW
goto c
ac:L=1
aU=d+4
d5=int32(*_u8(a,uint32(aU)))
d6= *_i32(a,uint32(d))
if d5|(d6^1634038369)==0{g=L
goto c
}
d7=int32(*_u8(a,uint32(aU)))
d8= *_i32(a,uint32(d))
if d7|(d8^1702060386)==0{g=L
goto c
}
aV=d+4
d9=int32(*_u8(a,uint32(aV)))
ea= *_i32(a,uint32(d))
if d9|(ea^1802398060)==0{g=L
goto c
}
eb=int32(*_u8(a,uint32(aV)))
ec= *_i32(a,uint32(d))
if eb|(ec^1635018093)!=0{goto h
}
g=L
goto c
ai:if ai==0{f=K
goto p
}
goto e
J:O=0
goto r
d:a8=h
goto R
z:h=1
goto d
P:fw= *_i64(a,uint32(e))
if fw!=28268948331128674{goto g
}
goto z
Q:fu=int64(*_u8(a,uint32(e+8)))
fv= *_i64(a,uint32(e))
if fu|(fv^8389765641417220450)!=0{goto g
}
goto z
O:a7=1
e8= *_i32(a,uint32(e))
e9= *_i32(a,uint32(e+3))
if e8^1920298867|(e9^6644594)==0{h=a7
goto d
}
fa=Fn37983(m,e,8764904,B+1)
a=m.M
if fa==0{h=a7
goto d
}
goto g
N:C=1
e1= *_i32(a,uint32(e))
a6=e+4
e2=int32(*_u16(a,uint32(a6)))
if e1^1700949349|(e2^100)==0{h=C
goto d
}
e3= *_i32(a,uint32(e))
e4=int32(*_u16(a,uint32(a6)))
if e3^1970302569|(e4^116)==0{h=C
goto d
}
e5=Fn37983(m,e,8811066,B+1)
a=m.M
if e5==0{h=C
goto d
}
e6=Fn37983(m,e,8933358,B+1)
a=m.M
if e6==0{h=C
goto d
}
e7=Fn37983(m,e,8781093,B+1)
a=m.M
if e7!=0{goto g
}
h=C
goto d
L:aj=1
eY= *_i32(a,uint32(e))
if eY==7106403{h=aj
goto d
}
eZ= *_i32(a,uint32(e))
if eZ==6778217{h=aj
goto d
}
e0= *_i32(a,uint32(e))
if e0!=7496311{goto g
}
h=aj
goto d
K:a4=1
a5=e+2
eU=int32(*_u8(a,uint32(a5)))
eV=int32(*_u16(a,uint32(e)))
if eU|(eV^29282)==0{h=a4
goto d
}
eW=int32(*_u8(a,uint32(a5)))
eX=int32(*_u16(a,uint32(e)))
if eW|(eX^29288)!=0{goto g
}
h=a4
goto d
M:N=1
a2=e+4
eM=int32(*_u8(a,uint32(a2)))
eN= *_i32(a,uint32(e))
if eM|(eN^1634038369)==0{h=N
goto d
}
eO=int32(*_u8(a,uint32(a2)))
eP= *_i32(a,uint32(e))
if eO|(eP^1702060386)==0{h=N
goto d
}
a3=e+4
eQ=int32(*_u8(a,uint32(a3)))
eR= *_i32(a,uint32(e))
if eQ|(eR^1802398060)==0{h=N
goto d
}
eS=int32(*_u8(a,uint32(a3)))
eT= *_i32(a,uint32(e))
if eS|(eT^1635018093)!=0{goto g
}
h=N
goto d
}
func Fn4716(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var v,w,al,am,an,ao,ap,aq,Q,bZ,b0,ar,as,R,at,B int32
var au,av,aw,ax,ay,az,aA,C,x,y,c,aB,d,r,h,b int32
var aC,D,aD,e,S,aE,aF,aG,aH,aI,aJ,T,b1,b2,aK,aL int32
var E,aM,aN,b3,F,b4,aO,aP,b5,G,H,aQ,aR,aS,aT,aU int32
var aV,U,b6,b7,aW,aX,aY,aZ,V,a0,a1,a2,a3,a4,a5,a6 int32
var a7,W,b8,b9,a8,a9,ba,bb,bc,bd,be,bf,bg,bh,bi,X int32
var ca,cb,bj,bk,bl,bm,bn,I,bo,bp,bq,J,br,bs,cc,bt int32
var bu,Y,bv,Z,cd,bw,bx,by,aa,ab,s,z,K,L,ce,cf int32
var cg,ch,bz,ac,ad,ci,N,O,bA,bB,bC,bD,bE,bF,ae,cj int32
var ck,bG,bH,bI,bJ,af,cl,bK,bL,bM,t,i,j,k,l,n int32
var o,A,ag,p,ah,ai,bN,bO,cm,u,bP,P,bQ,bR,bS,bT int32
var aj,cn,co,bU,bV,ak,bW,cp,bX,bY,f,g int32
var q int64
v= *_i32(a,uint32(l2)+4)
w= *_i32(a,uint32(l2))
if uint32(v-w)<uint32(l1){goto h
}
at=l2+8
B= *_i32(a,uint32(l2)+8)
au=int32(uint32(B)>>4)
av=int32(uint32(B)>>1)&7
if l1==0{A=w
ag=B
p=v
ah=av
ai=au
bN=at
goto i
}
aw=w
ax=B
ay=v
az=av
aA=au
C=at
j:x=l0
y=l1
c=aw
aB=ax
d=ay
r=az
h=aA
k:b= *_i32(a,uint32(x))
aC=base.B2i32(uint32(b-47)<11)|base.B2i32(uint32(b&-33-65)<26)
D=x+4
aD=1
e=y-aD
if aB&aD!=0{goto l
}
if aC!=0{goto d
}
if b==0{goto d
}
if b==45{goto d
}
if base.I32_wrap_i64(int64(base.Ui64(int64(-8935049847187167744))>>(uint(base.I64_extend_i32_u(b))%64)))&base.B2i32(uint32(b)<64)==0{goto m
}
d: *_u8(a,uint32(c))=uint8(b)
t=D
i=e
j=c+1
k=0
l=d
n=r
o=h
c:if i!=0{x=t
y=i
c=j
aB=k
d=l
r=n
h=o
goto k
}
A=j
ag=k
p=l
ah=n
ai=o
bN=C
i:if l3!=0{goto n
}
bX=1
bY=255
*_i32(a,uint32(bN))=ag&bX|ah&bY<<(uint(bX)%32)|ai&bY<<4
f=A
g=p
a: *_i32(a,uint32(l2)+4)=g
*_i32(a,uint32(l2))=f
return
h:al= *_i32(a,uint32(l2)+24)
am=1
an=v-al-20
ao=int32(uint32(an)>>(uint(am)%32))
if uint32(l1)<uint32(ao){goto o
}
ap=l1
p:aq=ap+an
Q=Fn11479(m,al,am,aq,21)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto b
}
if Q==0{f=w
g=v
goto a
}
b0= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=Q
ar=20
as=Q+ar
R= *_i32(a,uint32(l2)+8)
aw=as+(w-b0)-ar
ax=R
ay=as+aq
az=int32(uint32(R)>>1)&7
aA=int32(uint32(R)>>4)
C=l2+8
goto j
o:ap=ao
goto p
b:return
f:bM=0
t=x
i=y
j=bL
k=0
l=aM
n=bM
o=bM
goto c
l:if aC!=0{goto e
}
if b==0{goto e
}
if b==45{goto e
}
if base.I32_wrap_i64(int64(base.Ui64(int64(-8935049847187167744))>>(uint(base.I64_extend_i32_u(b))%64)))&base.B2i32(uint32(b)<64)==0{goto q
}
e:S=y+2
if uint32(d-c)<uint32(S){goto r
}
E=c
aM=d
s:aN=r&255
if aN!=0{goto t
}
F=E
u:if base.I32_wrap_i64(int64(base.Ui64(int64(-8935049847187167744))>>(uint(base.I64_extend_i32_u(b))%64)))&base.B2i32(uint32(b)<64)!=0{bL=F
goto f
}
b4=45
*_u8(a,uint32(F))=uint8(b4)
bL=F+1
goto f
q:if 1114112<=uint32(b){goto v
}
a0=d-c
if 65536<=uint32(b){goto w
}
if uint32(a0)<=3{goto x
}
bl=c
bm=d
y:bn=16
I=bl
bo=bm
q=base.I64_extend_i32_u(b|h&255<<(uint(bn)%32))
bp=bn
z:bq=bp+r
J=bq&255
if uint32(J)<6{goto A
}
br=6
bs=J-br
cc=base.I32_div_u_s(bs,br)
bt=(cc+1)&3
if bt!=0{goto B
}
aa=I
ab=J
C:if uint32(bs)<18{ac=aa
ad=ab
goto g
}
s=aa
z=ab
D:K=z-24
L=63
ce=int32(*_u8(a,uint32(base.I32_wrap_i64(int64(uint64(q)>>(uint(base.I64_extend_i32_u(K))%64)))&L)+uint32(_consts[5])))
*_u8(a,uint32(s+3))=uint8(ce)
cf=int32(*_u8(a,uint32(base.I32_wrap_i64(int64(uint64(q)>>(uint(base.I64_extend_i32_u(z-18))%64)))&L)+uint32(_consts[5])))
*_u8(a,uint32(s+2))=uint8(cf)
cg=int32(*_u8(a,uint32(base.I32_wrap_i64(int64(uint64(q)>>(uint(base.I64_extend_i32_u(z-12))%64)))&L)+uint32(_consts[5])))
*_u8(a,uint32(s+1))=uint8(cg)
ch=int32(*_u8(a,uint32(base.I32_wrap_i64(int64(uint64(q)>>(uint(base.I64_extend_i32_u(z-6))%64)))&L)+uint32(_consts[5])))
*_u8(a,uint32(s))=uint8(ch)
bz=s+4
if 5<uint32(K){s=bz
z=K
goto D
}
ac=bz
ad=K
g:t=D
i=e
j=ac
k=1
l=bo
n=ad
o=base.I32_wrap_i64(q)
goto c
r:aE= *_i32(a,uint32(l2)+24)
aF=1
aG=d-aE-20
aH=int32(uint32(aG)>>(uint(aF)%32))
if uint32(S)<uint32(aH){goto E
}
aI=S
F:aJ=aI+aG
T=Fn11479(m,aE,aF,aJ,21)
a=m.M
b1=m.ExcPending
if b1!=0{goto b
}
if T==0{f=c
g=d
goto a
}
b2= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=T
aK=20
aL=T+aK
E=aL+(c-b2)-aK
aM=aJ+aL
goto s
E:aI=aH
goto F
t:b3=int32(*_u8(a,uint32(h<<(uint(6-aN)%32)&63)+uint32(_consts[5])))
*_u8(a,uint32(E))=uint8(b3)
F=E+1
goto u
v: *_i32(a,uint32(l2)+4)=d
*_i32(a,uint32(l2))=c
aO=255
aP=1
*_i32(a,uint32(l2)+8)=r&aO<<(uint(aP)%32)|h&aO<<4|aP
Fn4757(m,b,3512,l2)
a=m.M
b5=m.ExcPending
if b5!=0{goto b
}
G= *_i32(a,uint32(l2)+4)
H= *_i32(a,uint32(l2))
if uint32(G-H)<uint32(e){goto G
}
aY=H
aZ=G
H:V= *_i32(a,uint32(C))
t=D
i=e
j=aY
k=V
l=aZ
n=int32(uint32(V)>>1)&7
o=int32(uint32(V)>>4)
goto c
G:aQ= *_i32(a,uint32(l2)+24)
aR=1
aS=G-aQ-20
aT=int32(uint32(aS)>>(uint(aR)%32))
if uint32(e)<uint32(aT){goto I
}
aU=e
J:aV=aU+aS
U=Fn11479(m,aQ,aR,aV,21)
a=m.M
b6=m.ExcPending
if b6!=0{goto b
}
if U==0{f=H
g=G
goto a
}
b7= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=U
aW=20
aX=U+aW
aY=aX+(H-b7)-aW
aZ=aX+aV
goto H
I:aU=aT
goto J
w:if uint32(a0)<=6{goto K
}
ba=c
bb=d
L:I=ba
bo=bb
q=base.I64_extend_i32_u(b&1023)|(base.I64_extend_i32_u((b<<6+62914560)&67043328)|base.I64_extend_i32_u(h)&255<<32)|3623934976
bp=32
goto z
K:a1= *_i32(a,uint32(l2)+24)
a2=1
a3=7
a4=d-a1-20
a5=int32(uint32(a4)>>(uint(a2)%32))
if uint32(a5)<=uint32(a3){goto M
}
a6=a5
N:a7=a6+a4
W=Fn11479(m,a1,a2,a7,21)
a=m.M
b8=m.ExcPending
if b8!=0{goto b
}
if W==0{f=c
g=d
goto a
}
b9= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=W
a8=20
a9=W+a8
ba=a9+(c-b9)-a8
bb=a9+a7
goto L
M:a6=a3
goto N
x:bc= *_i32(a,uint32(l2)+24)
bd=1
be=4
bf=d-bc-20
bg=int32(uint32(bf)>>(uint(bd)%32))
if uint32(bg)<=uint32(be){goto O
}
bh=bg
P:bi=bh+bf
X=Fn11479(m,bc,bd,bi,21)
a=m.M
ca=m.ExcPending
if ca!=0{goto b
}
if X==0{f=c
g=d
goto a
}
cb= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=X
bj=20
bk=X+bj
bl=bk+(c-cb)-bj
bm=bk+bi
goto y
O:bh=be
goto P
A:ac=I
ad=bq
goto g
B:bu=bt
Y=I
bv=J
Q:Z=bv-6
cd=int32(*_u8(a,uint32(base.I32_wrap_i64(int64(uint64(q)>>(uint(base.I64_extend_i32_u(Z))%64)))&63)+uint32(_consts[5])))
*_u8(a,uint32(Y))=uint8(cd)
bw=1
bx=Y+bw
by=bu-bw
if by!=0{bu=by
Y=bx
bv=Z
goto Q
}
aa=bx
ab=Z
goto C
m:if!(1114112<=uint32(b)){cl=43
*_u8(a,uint32(c))=uint8(cl)
bK=1
t=x
i=y
j=c+bK
k=bK
l=d
n=r
o=h
goto c
}
*_i32(a,uint32(l2)+4)=d
*_i32(a,uint32(l2))=c
*_i32(a,uint32(l2)+8)=0
Fn4757(m,b,3512,l2)
a=m.M
ci=m.ExcPending
if ci!=0{goto b
}
N= *_i32(a,uint32(l2)+4)
O= *_i32(a,uint32(l2))
if uint32(N-O)<uint32(e){goto R
}
bI=O
bJ=N
S:af= *_i32(a,uint32(C))
t=D
i=e
j=bI
k=af
l=bJ
n=int32(uint32(af)>>1)&7
o=int32(uint32(af)>>4)
goto c
R:bA= *_i32(a,uint32(l2)+24)
bB=1
bC=N-bA-20
bD=int32(uint32(bC)>>(uint(bB)%32))
if uint32(e)<uint32(bD){goto T
}
bE=e
U:bF=bE+bC
ae=Fn11479(m,bA,bB,bF,21)
a=m.M
cj=m.ExcPending
if cj!=0{goto b
}
if ae==0{f=O
g=N
goto a
}
ck= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=ae
bG=20
bH=ae+bG
bI=bH+(O-ck)-bG
bJ=bH+bF
goto S
T:bE=bD
goto U
n:bO=ah&255
if bO!=0{goto V
}
u=A
W:if ag&1==0{f=u
g=p
goto a
}
if u==p{goto X
}
ak=u
bW=p
Y:cp=45
*_u8(a,uint32(ak))=uint8(cp)
f=ak+1
g=bW
goto a
V:cm=int32(*_u8(a,uint32(ai<<(uint(6-bO)%32)&63)+uint32(_consts[5])))
*_u8(a,uint32(A))=uint8(cm)
u=A+1
goto W
X:bP= *_i32(a,uint32(l2)+24)
P=1
bQ=p-bP-20
bR=int32(uint32(bQ)>>(uint(P)%32))
if uint32(bR)<=uint32(P){goto Z
}
bS=bR
aa:bT=bS+bQ
aj=Fn11479(m,bP,P,bT,21)
a=m.M
cn=m.ExcPending
if cn!=0{goto b
}
if aj==0{f=u
g=p
goto a
}
co= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=aj
bU=20
bV=aj+bU
ak=bV+(u-co)-bU
bW=bT+bV
goto Y
Z:bS=P
goto aa
}
func Fn5695(m*base.Module,l0 int32,l1 int32){a:=m.M
var bj,aB,bk,N,bl,O,q,bm,bn,P,bo,aC,bp,af,ag,aD int32
var aE,aF,Q,aG,R,aH,bq,ah,br,bs,bt,ai,bu,bv,aI,bw int32
var bx,aj,ak,by,bz,aJ,bA,bB,al,bC,bD,bE,bF,bG,c,aK int32
var bH,b,bI,g,aL,am,S,bJ,d,u,aM,aN,aO,an,bK,aP int32
var f,bL,bM,aQ,bN,bO,aR,bP,aS,bQ,bR,aT,aU,bS,bT,bU int32
var bV,z,bW,bX,bY,bZ,b0,b1,T,b2,aV,h,b3,i,b4,b5 int32
var b6,aW,b7,b8,b9,ca,e,cb,cc,cd,ce,aX,cf,cg,ch,ci int32
var cj,A,ck,B,cl,C,v,cm,cn,w,ao,aY,r,U,co,D int32
var ap,cp,cq,cr,cs,E,k,V,aZ,ct,cu,cv,a0,cw,W,a1 int32
var cx,x,aq,a2,s,X,cy,F,ar,cz,cA,cB,cC,G,l,Y int32
var a3,cD,cE,cF,a4,cG,Z,a5,cH,y,as,a6,t,aa,cI,H int32
var at,cJ,cK,cL,cM,I,n,ab,a7,cN,cO,cP,a8,cQ,ac,cR int32
var o,cS,J,cT,cU,cV,ad,cW,cX,cY,cZ,c0,c1,c2,j,K int32
var c3,au,c4,c5,av,c6,ae,a9,aw,c7,ba,c8,ax,p,c9,bb int32
var bc,da,bd,ay,db,az,be,dc,dd,de,df,dg,aA,bf,bg,L int32
var dh,bh,bi,di int32
_=bW
bj= *_i32(a,uint32(l0)+28)
if bj!=3{goto s
}
O=l0+48
q= *(*int32)(unsafe.Add(a,_consts[6]))
bm=int32(*_u8(a,uint32(l0)+56))
if bm==8{goto t
}
ah=q
u:if ah==0{goto v
}
bs= *_i32(a,uint32(ah)+4)
Fn11503(m,3,1,bs+20,0,O)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
return
s:aB=3
Fn11502(m,aB,aB)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
N=0
Fn11503(m,1,N,N,N,N)
a=m.M
bl=m.ExcPending
if bl==0{return
}
a:return
d:ai=l0- -64
bu=int32(*_u8(a,uint32(l0)+72))
if bu==6{goto w
}
aI=Fn11520(m,ai,2)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
if aI!=0{aj=aI
goto f
}
Fn11503(m,9,2,0,4,ai)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
return
t:if q==0{goto d
}
bn= *_i32(a,uint32(O))
P= *_i32(a,uint32(bn)+16)
if P==q{goto d
}
bo=int32(*_u8(a,uint32(q)+16))
if bo&1!=0{goto x
}
aF=P
y:Q= *_i32(a,uint32(aF)+8)
aG=base.B2i32(Q==q)
if Q==q{R=aG
goto e
}
if Q!=0{aF=Q
goto y
}
R=aG
e:aH=R
z:if aH!=0{goto d
}
bq= *(*int32)(unsafe.Add(a,_consts[6]))
ah=bq
goto u
x:aC= *_i32(a,uint32(P)+312)
if aC==0{goto A
}
bp= *_i32(a,uint32(P)+328)
af=bp
ag=aC-1
B:aD= *_i32(a,uint32(af))
aE=base.B2i32(aD==q)
if aD==q{R=aE
goto e
}
if ag!=0{af=af+4
ag=ag-1
goto B
}
R=aE
goto e
A:aH=0
goto z
v:Fn11503(m,9,1,0,18,O)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
return
f:ak=l0+80
by=int32(*_u8(a,uint32(l0)+88))
if by==6{goto C
}
aJ=Fn11520(m,ak,3)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
if aJ!=0{al=aJ
goto g
}
Fn11503(m,9,3,0,4,ak)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
return
w:bv= *_i32(a,uint32(ai))
aj=bv
goto f
g:bC= *_i32(a,uint32(aj)+16)
if bC==0{goto D
}
bE= *_i32(a,uint32(al)+16)
if bE==0{goto E
}
bG= *_i32(a,uint32(O))
c= *_i32(a,uint32(bG-16))
if c==0{goto F
}
b=0
bI=m.G0
g=bI-32
m.G0=g
aL=20
am=al+aL
S=aj+aL
bJ=m.G0
d=bJ-112
m.G0=d
if c!=0{goto G
}
K=b
H:m.G0=d+112
if K==0{L=b
goto h
}
c3=Fn37997(m,K)
a=m.M
au=Fn36681(m,c,K,c3)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
Fn38023(m,K)
a=m.M
if au==0{L=b
goto h
}
c5=Fn37997(m,S)
a=m.M
av=Fn36683(m,c,S,c5)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
if av!=0{goto I
}
bg=b
J:Fn38023(m,au)
a=m.M
L=bg
h:m.G0=g+32
if L==0{goto K
}
dh= *_i32(a,uint32(L)+28)
bh=dh
L:if bh==1{goto M
}
bi=2
N: *_i32(a,uint32(l1)+8)=bi
Fn36628(m,L)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
return
C:bz= *_i32(a,uint32(ak))
al=bz
goto g
D:Fn11516(m,2)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
return
E:Fn11516(m,3)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
return
F:aK=0
Fn13876(m,aK,9048978,aK)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
return
G:u=c+884
if u!=0{goto O
}
i: *_i32(a,uint32(c)+896)=0
f=Fn36649(m,c,8712733)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
if f==0{j=b
goto b
}
if f==0{goto P
}
bM= *_i32(a,uint32(f)+28)
aQ=bM
Q:if aQ!=2{goto R
}
if f==0{goto S
}
bO= *_i32(a,uint32(f))
aR=bO
T:if aR==1{goto U
}
V:Fn36628(m,f)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
Fn36713(m,c,9177382,0)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
j=b
b:K=j
goto H
O:aM= *_i32(a,uint32(u))
if aM!=26626304{goto W
}
aO=256
an=Fn38022(m,aO)
a=m.M
*_i32(a,uint32(u))=an
if an==0{goto X
}
bK=0
*_u8(a,uint32(an))=uint8(bK)
aP=aO
Y: *_i32(a,uint32(u)+4)=0
*_i32(a,uint32(u)+8)=aP
goto i
W:aN=0
*_i32(a,uint32(u)+4)=aN
*_u8(a,uint32(aM))=uint8(aN)
goto i
X: *_i32(a,uint32(u))=26626304
aP=0
goto Y
P:aQ=7
goto Q
R:Fn36628(m,f)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
j=b
goto b
Z:aT=0
aU=Fn36673(m,f,aT,aT)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
bT=Fn37997(m,aU)
a=m.M
if 51<=uint32(bT){goto aa
}
z=d+48
bW=Fn37985(m,z,aU)
a=m.M
Fn36628(m,f)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
bY=int32(*_u8(a,uint32(z)))
if bY!=111{goto j
}
bZ=int32(*_u8(a,uint32(z)+1))
if bZ!=110{goto j
}
b0=int32(*_u8(a,uint32(z)+2))
if b0==0{goto ab
}
j:b1=Fn37990(m,z,8866974)
a=m.M
if b1!=0{T=z
goto ac
}
ab:T=9384801
ac:b2=Fn37990(m,T,9380484)
a=m.M
if b2==0{goto ad
}
cV=Fn37990(m,T,9384801)
a=m.M
if cV==0{goto ae
}
*_i32(a,uint32(d)+32)=T
Fn36713(m,c,9590537,d+32)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
j=b
goto b
S:aR=0
goto T
U:if f==0{goto af
}
bP= *_i32(a,uint32(f)+4)
aS=bP
ag:if aS==1{goto Z
}
goto V
af:aS=0
goto ag
aa:Fn36628(m,f)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
Fn36713(m,c,8842113,0)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
j=b
goto b
ad: *_i32(a,uint32(d)+44)=0
aV= *_i32(a,uint32(c)+860)
h=d+44
b3=m.G0
i=b3-32
m.G0=i
b4=Fn36788(m,am,i+28)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
switch b4+1{case 0:goto ah
case 1:goto ai
default:aW=am
}
aj:b7=Fn36859(m,i,16)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
if b7==0{goto ak
}
ca=m.G0
e=ca-112
m.G0=e
cb=Fn36791(m,aW,3,32,i,16,aV,e+80,h)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
if cb<0{o=b
goto c
}
cd=Fn36793(m,e+80,3,32,e+48,h)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
if cd<0{o=b
goto c
}
aX=e+48
cf=Fn36792(m,aX,3,32,aX,h)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
if cf<0{o=b
goto c
}
ch=Fn36794(m,e+80,3,32,e+16,h)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
if ch<0{o=b
goto c
}
cj=base.I32_div_s(int32(18),int32(3))
A=cj<<2
ck=base.I32_div_s(int32(34),int32(3))
B=ck<<2
cl=base.I32_div_s(int32(34),int32(3))
C=cl<<2
v=Fn38022(m,A+B+C+28)
a=m.M
if v==0{goto al
}
*_i32(a,uint32(e))=aV
cm=Fn36869(m,v,9362064,e)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
w=cm+v
ao=i
aY=0
r=w
U=2
am:co=int32(*_u8(a,uint32(ao)))
D=int32(int64(co<<(uint(U<<3)%32))|int64(aY))
if 0<U{goto an
}
if A<r+(4-w){goto k
}
ap=63
cp=int32(*_u8(a,uint32(D&ap)+uint32(_consts[7])))
*_u8(a,uint32(r)+3)=uint8(cp)
cq=int32(*_u8(a,uint32(int32(uint32(D)>>18))+uint32(_consts[7])))
*_u8(a,uint32(r))=uint8(cq)
cr=int32(*_u8(a,uint32(int32(uint32(D)>>6)&ap)+uint32(_consts[7])))
*_u8(a,uint32(r)+2)=uint8(cr)
cs=int32(*_u8(a,uint32(int32(uint32(D)>>12)&ap)+uint32(_consts[7])))
*_u8(a,uint32(r)+1)=uint8(cs)
E=0
k=r+4
V=2
ao:aZ=ao+1
if uint32(aZ)<uint32(i+16){ao=aZ
aY=E
r=k
U=V
goto am
}
if V!=2{goto ap
}
W=k-w
l:if W<0{goto aq
}
a1=W+w
cx=36
*_u8(a,uint32(a1))=uint8(cx)
x=a1+1
aq=e+48
a2=0
s=x
X=2
ar:cy=int32(*_u8(a,uint32(aq)))
F=int32(int64(cy<<(uint(X<<3)%32))|int64(a2))
if 0<X{goto as
}
if B<s+(4-x){goto m
}
ar=63
cz=int32(*_u8(a,uint32(F&ar)+uint32(_consts[7])))
*_u8(a,uint32(s)+3)=uint8(cz)
cA=int32(*_u8(a,uint32(int32(uint32(F)>>18))+uint32(_consts[7])))
*_u8(a,uint32(s))=uint8(cA)
cB=int32(*_u8(a,uint32(int32(uint32(F)>>6)&ar)+uint32(_consts[7])))
*_u8(a,uint32(s)+2)=uint8(cB)
cC=int32(*_u8(a,uint32(int32(uint32(F)>>12)&ar)+uint32(_consts[7])))
*_u8(a,uint32(s)+1)=uint8(cC)
G=0
l=s+4
Y=2
at:a3=aq+1
if uint32(a3)<uint32(e+80){aq=a3
a2=G
s=l
X=Y
goto ar
}
if Y!=2{goto au
}
Z=l-x
n:if Z<0{goto av
}
a5=x+Z
cH=58
*_u8(a,uint32(a5))=uint8(cH)
y=a5+1
as=e+16
a6=0
t=y
aa=2
aw:cI=int32(*_u8(a,uint32(as)))
H=int32(int64(cI<<(uint(aa<<3)%32))|int64(a6))
if 0<aa{goto ax
}
if C<t+(4-y){goto o
}
at=63
cJ=int32(*_u8(a,uint32(H&at)+uint32(_consts[7])))
*_u8(a,uint32(t)+3)=uint8(cJ)
cK=int32(*_u8(a,uint32(int32(uint32(H)>>18))+uint32(_consts[7])))
*_u8(a,uint32(t))=uint8(cK)
cL=int32(*_u8(a,uint32(int32(uint32(H)>>6)&at)+uint32(_consts[7])))
*_u8(a,uint32(t)+2)=uint8(cL)
cM=int32(*_u8(a,uint32(int32(uint32(H)>>12)&at)+uint32(_consts[7])))
*_u8(a,uint32(t)+1)=uint8(cM)
I=0
n=t+4
ab=2
ay:a7=as+1
if uint32(a7)<uint32(e+48){as=a7
a6=I
t=n
aa=ab
goto aw
}
if ab!=2{goto az
}
ac=n-y
p:if ac<0{goto aA
}
cR=0
*_u8(a,uint32(y+ac))=uint8(cR)
o=v
c:m.G0=e+112
cS= *_i32(a,uint32(i)+28)
Fn38023(m,cS)
a=m.M
J=o
q:m.G0=i+32
if J!=0{j=J
goto b
}
cT= *_i32(a,uint32(d)+44)
*_i32(a,uint32(d))=cT
Fn36713(m,c,8628204,d)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
j=J
goto b
ai:b6= *_i32(a,uint32(i)+28)
aW=b6
goto aj
ah: *_i32(a,uint32(h))=8402340
J=0
goto q
ak: *_i32(a,uint32(h))=8497904
b9= *_i32(a,uint32(i)+28)
Fn38023(m,b9)
a=m.M
J=0
goto q
al: *_i32(a,uint32(h))=8402340
o=b
goto c
k:if A!=0{goto aB
}
aC:W= -1
goto l
ap:if A<k-w+4{goto k
}
ct=int32(*_u8(a,uint32(int32(uint32(E)>>18))+uint32(_consts[7])))
*_u8(a,uint32(k))=uint8(ct)
cu=int32(*_u8(a,uint32(int32(uint32(E)>>12)&63)+uint32(_consts[7])))
*_u8(a,uint32(k)+1)=uint8(cu)
if V==0{goto aD
}
a0=61
aE:cw=61
*_u8(a,uint32(k)+3)=uint8(cw)
*_u8(a,uint32(k)+2)=uint8(a0)
W=k+4-w
goto l
an:E=D
k=r
V=U-1
goto ao
aD:cv=int32(*_u8(a,uint32(int32(uint32(E)>>6)&63)+uint32(_consts[7])))
a0=cv
goto aE
aB:base.MemoryFill(m,w,int32(0),A)
goto aC
aq: *_i32(a,uint32(h))=8497972
Fn38023(m,v)
a=m.M
o=b
goto c
m:if B!=0{goto aF
}
aG:Z= -1
goto n
au:if B<l-x+4{goto m
}
cD=int32(*_u8(a,uint32(int32(uint32(G)>>18))+uint32(_consts[7])))
*_u8(a,uint32(l))=uint8(cD)
cE=int32(*_u8(a,uint32(int32(uint32(G)>>12)&63)+uint32(_consts[7])))
*_u8(a,uint32(l)+1)=uint8(cE)
if Y==0{goto aH
}
a4=61
aI:cG=61
*_u8(a,uint32(l)+3)=uint8(cG)
*_u8(a,uint32(l)+2)=uint8(a4)
Z=l+4-x
goto n
as:G=F
l=s
Y=X-1
goto at
aH:cF=int32(*_u8(a,uint32(int32(uint32(G)>>6)&63)+uint32(_consts[7])))
a4=cF
goto aI
aF:base.MemoryFill(m,x,int32(0),B)
goto aG
av: *_i32(a,uint32(h))=8416222
Fn38023(m,v)
a=m.M
o=b
goto c
o:if C!=0{goto aJ
}
aK:ac= -1
goto p
az:if C<n-y+4{goto o
}
cN=int32(*_u8(a,uint32(int32(uint32(I)>>18))+uint32(_consts[7])))
*_u8(a,uint32(n))=uint8(cN)
cO=int32(*_u8(a,uint32(int32(uint32(I)>>12)&63)+uint32(_consts[7])))
*_u8(a,uint32(n)+1)=uint8(cO)
if ab==0{goto aL
}
a8=61
aM:cQ=61
*_u8(a,uint32(n)+3)=uint8(cQ)
*_u8(a,uint32(n)+2)=uint8(a8)
ac=n+4-y
goto p
ax:I=H
n=t
ab=aa-1
goto ay
aL:cP=int32(*_u8(a,uint32(int32(uint32(I)>>6)&63)+uint32(_consts[7])))
a8=cP
goto aM
aJ:base.MemoryFill(m,y,int32(0),C)
goto aK
aA: *_i32(a,uint32(h))=8414576
Fn38023(m,v)
a=m.M
o=b
goto c
ae:ad=Fn38022(m,36)
a=m.M
if ad!=0{goto aN
}
Fn36713(m,c,8402340,0)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
j=b
goto b
aN: *_i32(a,uint32(d)+44)=0
cW=Fn37997(m,S)
a=m.M
cX=Fn36786(m,am,S,cW,ad,d+44)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
if cX!=0{goto aO
}
cZ= *_i32(a,uint32(d)+44)
*_i32(a,uint32(d)+16)=cZ
Fn36713(m,c,8628204,d+16)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
Fn38023(m,ad)
a=m.M
j=b
goto b
aO:j=ad
goto b
I:ae=g+20
a9=256
aw=Fn38022(m,a9)
a=m.M
*_i32(a,uint32(ae))=aw
if aw==0{goto aP
}
c7=0
*_u8(a,uint32(aw))=uint8(c7)
ba=a9
aQ: *_i32(a,uint32(ae)+4)=0
*_i32(a,uint32(ae)+8)=ba
*_i32(a,uint32(g)+4)=au
*_i32(a,uint32(g))=av
c8=m.G0
ax=c8-16
m.G0=ax
p=g+20
if p==0{goto r
}
c9= *(*int32)(unsafe.Add(a,_consts[8]))
bb= *_i32(a,uint32(p))
if bb!=26626304{goto aR
}
bd=256
ay=Fn38022(m,bd)
a=m.M
*_i32(a,uint32(p))=ay
if ay==0{goto aS
}
db=0
*_u8(a,uint32(ay))=uint8(db)
az=bd
aT: *_i32(a,uint32(p)+4)=0
*_i32(a,uint32(p)+8)=az
be=az
aU:if be==0{goto r
}
aV: *(*int32)(unsafe.Add(a,_consts[8]))=c9
*_i32(a,uint32(ax)+12)=g
dc=Fn36744(m,p,8620435,g)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
if dc==0{goto aV
}
r:m.G0=ax+16
de= *_i32(a,uint32(g)+20)
df=Fn36649(m,c,de)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
aA=g+20
bf= *_i32(a,uint32(aA))
if bf!=26626304{goto aW
}
aX: *_i64(a,uint32(aA)+4)=0
*_i32(a,uint32(aA))=26626304
Fn38023(m,av)
a=m.M
bg=df
goto J
aP: *_i32(a,uint32(ae))=26626304
ba=0
goto aQ
aR:bc=0
*_i32(a,uint32(p)+4)=bc
*_u8(a,uint32(bb))=uint8(bc)
da= *_i32(a,uint32(p)+8)
be=da
goto aU
aS: *_i32(a,uint32(p))=26626304
az=0
goto aT
aW:Fn38023(m,bf)
a=m.M
goto aX
K:bh=7
goto L
M:bi=3
goto N
}
func Fn6100(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,cG,e,cH,cI,c,cJ,cK,cL,cM,cN,cO,cP,f,aV,u int32
var aW,cQ,v,cR,cS,aX,aY,cT,b,g,cU,aZ,E,F,G,H int32
var cV,a0,a1,a2,a3,I,J,a4,cW,a5,cX,a6,K,a7,L,cY int32
var N,a8,a9,O,P,ba,cZ,bb,c0,bc,Q,bd,R,c1,S,be int32
var bf,T,U,bg,c2,bh,c3,bi,V,bj,W,c4,X,bk,bl,bm int32
var Y,Z,bn,c5,bo,c6,bp,aa,bq,ab,br,bs,bt,ac,ad,bu int32
var c7,bv,c8,bw,ae,bx,af,c9,w,by,bz,ag,ah,bA,da,bB int32
var db,bC,ai,bD,aj,dc,ak,bE,bF,al,am,bG,dd,bH,de,bI int32
var an,bJ,ao,df,ap,bK,bL,aq,ar,bM,dg,bN,dh,bO,as,bP int32
var at,bQ,di,bR,x,bS,au,av,bT,dj,bU,dk,bV,aw,bW,ax int32
var bX,dl,bY,bZ,ay,az,b0,dm,b1,dn,b2,aA,b3,aB,b4,do int32
var dp,q,b5,b6,aC,aD,b7,dq,b8,dr,b9,aE,ca,aF,cb,ds int32
var dt,cc,cd,ce,aG,aH,cf,du,cg,dv,ch,aI,ci,aJ,dw,aK int32
var dx,cj,ck,aL,k,aM,l,aN,dy,dz,aO,cl,cm,cn,y,z int32
var dA,dB,dC,dD,d,dE,dF,co,r,cp,dG,s,dH,dI,dJ,dK int32
var i,dL,cq,dM,cr,dN,cs,dO,dP,j,n,A,dQ,ct,dR,cu int32
var dS,dT,dU,aP,cv,dV,dW,dX,dY,cw,dZ,d0,d1,B,d2,cx int32
var cy,aQ,o,aR,t,cz,aS,cA,cB,C,D,cC,cD,d3,d4,d5 int32
var aT,d6,d7,p,d8,d9,cE,ea,aU,eb,cF,ec int32
_,_=cK,d0
h=0
cG=m.G0
e=cG-16
m.G0=e
*_i32(a,uint32(e)+8)=h
cH=int32(*_u8(a,uint32(l0)+24))
if cH==8{goto C
}
D:cJ= *(*int32)(unsafe.Add(a,_consts[9]))
cK=Fn11970(m,cJ,8421528,0)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
E: *_i32(a,uint32(l1)+8)=2
c:m.G0=e+16
return
F:cP=m.G0
f=cP-32
m.G0=f
aV=0
*_i32(a,uint32(f)+24)=aV
*_i64(a,uint32(f)+16)=0
u= *_i32(a,uint32(l0)+28)
if u==aV{goto G
}
v=l0+48
cR=int32(*_u8(a,uint32(l0)+56))
if cR==6{goto H
}
aX=1
aY=Fn11520(m,v,aX)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
if aY!=0{b=aY
goto j
}
E=9
F=v
G=4
H=aX
k:Fn11503(m,E,H,0,G,F)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
j= -1
d:m.G0=f+32
if j== -1{goto I
}
n= *_i32(a,uint32(e)+4)
A= *_i32(a,uint32(e))
dQ=int32(*_u8(a,uint32(c)+148))
if dQ&2!=0{goto J
}
dV=Fn6489(m,c,A,n)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
if 0<=dV{goto l
}
Fn11415(m,A)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
K:cM=Fn6590(m,c)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
if 0<=cM{goto F
}
Fn6055(m,c)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
goto E
C:cI= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(cI-8))
if c!=0{goto K
}
goto D
a:return
L:a0=l0- -64
a1= *_i32(a,uint32(b)+16)
if a1==3{goto M
}
N=a1
N:if N==4{goto O
}
S=N
P:if S==5{goto Q
}
X=S
R:if X!=4{w=X
goto m
}
bk= -559038242
bl=b+20
bm=9319497
if bl==bm{goto S
}
Y=bl
Z=bm
bn=4
T:c5=int32(*_u8(a,uint32(Y)))
bo=int32(*_u8(a,uint32(c5)+uint32(_consts[10])))
c6=int32(*_u8(a,uint32(Z)))
bp=int32(*_u8(a,uint32(c6)+uint32(_consts[10])))
if bo==bp{goto U
}
ab=bo-bp
n:if ab==0{d=bk
goto b
}
br= *_i32(a,uint32(b)+16)
if br!=4{w=br
goto m
}
bs=b+20
bt=9289713
if bs==bt{goto V
}
ac=bs
ad=bt
bu=4
W:c7=int32(*_u8(a,uint32(ac)))
bv=int32(*_u8(a,uint32(c7)+uint32(_consts[10])))
c8=int32(*_u8(a,uint32(ad)))
bw=int32(*_u8(a,uint32(c8)+uint32(_consts[10])))
if bv==bw{goto X
}
af=bv-bw
o:if af==0{d=bk
goto b
}
c9= *_i32(a,uint32(b)+16)
w=c9
m:if w==7{goto Y
}
ak=w
Z:if ak==6{goto aa
}
ap=ak
ab:if ap!=7{q=ap
goto f
}
bK=b+20
bL=9231799
if bK==bL{goto ac
}
aq=bK
ar=bL
bM=7
ad:dg=int32(*_u8(a,uint32(aq)))
bN=int32(*_u8(a,uint32(dg)+uint32(_consts[10])))
dh=int32(*_u8(a,uint32(ar)))
bO=int32(*_u8(a,uint32(dh)+uint32(_consts[10])))
if bN==bO{goto ae
}
at=bN-bO
p:if at==0{goto af
}
bR= *_i32(a,uint32(b)+16)
if bR!=7{q=bR
goto f
}
x=b+20
bS=9231815
if x==bS{goto ag
}
au=x
av=bS
bT=7
ah:dj=int32(*_u8(a,uint32(au)))
bU=int32(*_u8(a,uint32(dj)+uint32(_consts[10])))
dk=int32(*_u8(a,uint32(av)))
bV=int32(*_u8(a,uint32(dk)+uint32(_consts[10])))
if bU==bV{goto ai
}
ax=bU-bV
q:if ax==0{goto aj
}
bY= *_i32(a,uint32(b)+16)
if bY!=7{q=bY
goto f
}
bZ=9231807
if x==bZ{goto ak
}
ay=x
az=bZ
b0=7
al:dm=int32(*_u8(a,uint32(ay)))
b1=int32(*_u8(a,uint32(dm)+uint32(_consts[10])))
dn=int32(*_u8(a,uint32(az)))
b2=int32(*_u8(a,uint32(dn)+uint32(_consts[10])))
if b1==b2{goto am
}
aB=b1-b2
r:if aB==0{goto an
}
dp= *_i32(a,uint32(b)+16)
q=dp
f:if q==6{goto ao
}
cc=q
ap:if cc!=3{goto s
}
cd=b+20
ce=9278175
if cd==ce{goto aq
}
aG=cd
aH=ce
cf=3
ar:du=int32(*_u8(a,uint32(aG)))
cg=int32(*_u8(a,uint32(du)+uint32(_consts[10])))
dv=int32(*_u8(a,uint32(aH)))
ch=int32(*_u8(a,uint32(dv)+uint32(_consts[10])))
if cg==ch{goto as
}
aJ=cg-ch
t:if aJ!=0{goto s
}
if g<=0{goto e
}
dw=int32(*_u8(a,uint32(l0)+72))
if dw!=6{goto e
}
aK= *_i32(a,uint32(a0))
dx= *_i32(a,uint32(aK)+16)
if dx!=5{goto e
}
cj=9194817
ck=int32(*_u8(a,uint32(aK+20)))
if ck!=0{goto at
}
cn=cj
au:y=cn
z=0
g:dA=Fn37838(m,z)
a=m.M
dB=int32(*_u8(a,uint32(y)))
dC=Fn37838(m,dB)
a=m.M
if dA-dC!=0{goto e
}
d= -559038242
b: *_i32(a,uint32(e+8))=d
Fn6483(m,f+16,u,9263620,3)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
Fn6524(m,f+16,b)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
if 0<g{goto av
}
aw:dO= *_i32(a,uint32(f)+16)
*_i32(a,uint32(e))=dO
dP= *_i32(a,uint32(f)+20)
*_i32(a,uint32(e+4))=dP
j=0
goto d
G:aW=1
Fn11502(m,aW,-1)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
E=aW
F=h
G=h
H=h
goto k
j:g=u-1
cU=int32(*_u8(a,uint32(l0)+27))
if cU&8==0{goto L
}
if g!=0{goto ax
}
aZ=1
ay:E=10
F=v
G=h
H=aZ
goto k
H:cS= *_i32(a,uint32(v))
b=cS
goto j
ax:aZ=u
goto ay
M:a2=b+20
a3=9198132
if a2==a3{goto az
}
I=a2
J=a3
a4=3
aA:cW=int32(*_u8(a,uint32(I)))
a5=int32(*_u8(a,uint32(cW)+uint32(_consts[10])))
cX=int32(*_u8(a,uint32(J)))
a6=int32(*_u8(a,uint32(cX)+uint32(_consts[10])))
if a5==a6{goto aB
}
L=a5-a6
u:if L==0{d=h
goto b
}
cY= *_i32(a,uint32(b)+16)
N=cY
goto N
az:L=0
goto u
aC:L=0
goto u
aB:K=1
a7=a4-K
if a7!=0{I=I+K
J=J+K
a4=a7
goto aA
}
goto aC
O:a8=b+20
a9=9183177
if a8==a9{goto aD
}
O=a8
P=a9
ba=4
aE:cZ=int32(*_u8(a,uint32(O)))
bb=int32(*_u8(a,uint32(cZ)+uint32(_consts[10])))
c0=int32(*_u8(a,uint32(P)))
bc=int32(*_u8(a,uint32(c0)+uint32(_consts[10])))
if bb==bc{goto aF
}
R=bb-bc
v:if R==0{d=h
goto b
}
c1= *_i32(a,uint32(b)+16)
S=c1
goto P
aD:R=0
goto v
aG:R=0
goto v
aF:Q=1
bd=ba-Q
if bd!=0{O=O+Q
P=P+Q
ba=bd
goto aE
}
goto aG
Q:be=b+20
bf=9209640
if be==bf{goto aH
}
T=be
U=bf
bg=5
aI:c2=int32(*_u8(a,uint32(T)))
bh=int32(*_u8(a,uint32(c2)+uint32(_consts[10])))
c3=int32(*_u8(a,uint32(U)))
bi=int32(*_u8(a,uint32(c3)+uint32(_consts[10])))
if bh==bi{goto aJ
}
W=bh-bi
w:if W==0{d=h
goto b
}
c4= *_i32(a,uint32(b)+16)
X=c4
goto R
aH:W=0
goto w
aK:W=0
goto w
aJ:V=1
bj=bg-V
if bj!=0{T=T+V
U=U+V
bg=bj
goto aI
}
goto aK
S:ab=0
goto n
aL:ab=0
goto n
U:aa=1
bq=bn-aa
if bq!=0{Y=Y+aa
Z=Z+aa
bn=bq
goto T
}
goto aL
V:af=0
goto o
aM:af=0
goto o
X:ae=1
bx=bu-ae
if bx!=0{ac=ac+ae
ad=ad+ae
bu=bx
goto W
}
goto aM
Y:by=b+20
bz=9208301
if by==bz{goto aN
}
ag=by
ah=bz
bA=7
aO:da=int32(*_u8(a,uint32(ag)))
bB=int32(*_u8(a,uint32(da)+uint32(_consts[10])))
db=int32(*_u8(a,uint32(ah)))
bC=int32(*_u8(a,uint32(db)+uint32(_consts[10])))
if bB==bC{goto aP
}
aj=bB-bC
x:if aj==0{goto aQ
}
dc= *_i32(a,uint32(b)+16)
ak=dc
goto Z
aN:aj=0
goto x
aR:aj=0
goto x
aP:ai=1
bD=bA-ai
if bD!=0{ag=ag+ai
ah=ah+ai
bA=bD
goto aO
}
goto aR
aQ:d= -559038241
goto b
aa:bE=b+20
bF=9271687
if bE==bF{goto aS
}
al=bE
am=bF
bG=6
aT:dd=int32(*_u8(a,uint32(al)))
bH=int32(*_u8(a,uint32(dd)+uint32(_consts[10])))
de=int32(*_u8(a,uint32(am)))
bI=int32(*_u8(a,uint32(de)+uint32(_consts[10])))
if bH==bI{goto aU
}
ao=bH-bI
y:if ao==0{goto aV
}
df= *_i32(a,uint32(b)+16)
ap=df
goto ab
aS:ao=0
goto y
aW:ao=0
goto y
aU:an=1
bJ=bG-an
if bJ!=0{al=al+an
am=am+an
bG=bJ
goto aT
}
goto aW
aV:d= -559038241
goto b
ac:at=0
goto p
aX:at=0
goto p
ae:as=1
bP=bM-as
if bP!=0{aq=aq+as
ar=ar+as
bM=bP
goto ad
}
goto aX
af:if 0<g{goto aY
}
bQ=0
Fn10898(m,bQ,2,8487366,bQ)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
j= -1
goto d
aY:d= -559038242
goto b
ag:ax=0
goto q
aZ:ax=0
goto q
ai:aw=1
bW=bT-aw
if bW!=0{au=au+aw
av=av+aw
bT=bW
goto ah
}
goto aZ
aj:if 0<g{goto a0
}
bX=0
Fn10898(m,bX,2,8487452,bX)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
j= -1
goto d
a0:d= -559038240
goto b
ak:aB=0
goto r
a1:aB=0
goto r
am:aA=1
b3=b0-aA
if b3!=0{ay=ay+aA
az=az+aA
b0=b3
goto al
}
goto a1
an:if 0<g{goto a2
}
b4=0
Fn10898(m,b4,2,8487409,b4)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
j= -1
goto d
a2:d= -559038239
goto b
e:d= -559038238
goto b
s: *_i32(a,uint32(f))=b+20
Fn10898(m,0,2,9566180,f)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
j= -1
goto d
ao:b5=b+20
b6=9243145
if b5==b6{goto a3
}
aC=b5
aD=b6
b7=6
a4:dq=int32(*_u8(a,uint32(aC)))
b8=int32(*_u8(a,uint32(dq)+uint32(_consts[10])))
dr=int32(*_u8(a,uint32(aD)))
b9=int32(*_u8(a,uint32(dr)+uint32(_consts[10])))
if b8==b9{goto a5
}
aF=b8-b9
z:if aF==0{goto a6
}
dt= *_i32(a,uint32(b)+16)
cc=dt
goto ap
a3:aF=0
goto z
a7:aF=0
goto z
a5:aE=1
ca=b7-aE
if ca!=0{aC=aC+aE
aD=aD+aE
b7=ca
goto a4
}
goto a7
a6:if 1<g{goto a8
}
cb=0
Fn10898(m,cb,2,8536762,cb)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
j= -1
goto d
a8:d= -559038242
goto b
aq:aJ=0
goto t
a9:aJ=0
goto t
as:aI=1
ci=cf-aI
if ci!=0{aG=aG+aI
aH=aH+aI
cf=ci
goto ar
}
goto a9
at:aL=aK+21
k=cj
aM=4
l=ck
ba:aN=int32(*_u8(a,uint32(k)))
if aN==0{y=k
z=l
goto g
}
if aM==0{y=k
z=l
goto g
}
if l!=aN{goto bb
}
bc:aO=1
cl=k+aO
cm=int32(*_u8(a,uint32(aL)))
if cm!=0{aL=aL+aO
k=cl
aM=aM-aO
l=cm
goto ba
}
cn=cl
goto au
bb:dy=Fn37838(m,l)
a=m.M
dz=Fn37838(m,aN)
a=m.M
if dy!=dz{y=k
z=l
goto g
}
goto bc
av:if g!=0{goto bd
}
co=0
be:r=co
cp=g
bf:dG=int32(*_u8(a,uint32(r+8)))
if dG==6{goto bg
}
dJ=Fn13655(m,r)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
i=dJ
A:Fn6524(m,f+16,i)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
cq= *_i32(a,uint32(i)+4)
if cq&64!=0{goto h
}
dM= *_i32(a,uint32(i))
cr=dM-1
*_i32(a,uint32(i))=cr
if cr!=0{goto h
}
if cq&128!=0{goto bh
}
Fn11415(m,i)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
h:cs=cp-1
if cs!=0{r=r+16
cp=cs
goto bf
}
goto aw
bd:co=a0
goto be
bg:s= *_i32(a,uint32(r))
dH=int32(*_u8(a,uint32(s)+4))
if dH&64!=0{i=s
goto A
}
dI= *_i32(a,uint32(s))
*_i32(a,uint32(s))=dI+1
i=s
goto A
bh:Fn38023(m,i)
a=m.M
goto h
I: *_i32(a,uint32(l1)+8)=2
goto c
l:Fn11415(m,A)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
cw=int32(*_u16(a,uint32(c)+148))
if cw==0{goto bi
}
if cw&2!=0{goto B
}
B=Fn6501(m,c,e+12)
a=m.M
d2=m.ExcPending
if d2!=0{goto a
}
if B!=0{goto bj
}
bk: *_i32(a,uint32(l1)+8)=2
goto c
J:ct= *_i32(a,uint32(c)+164)
if ct!=0{goto bl
}
bm:Fn13748(m,c+164,n)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
dT= *_i32(a,uint32(c)+164)
dU= *_i32(a,uint32(c)+168)
aP=dU
cv=dT
bn:if n!=0{goto bo
}
bp: *_i32(a,uint32(c)+168)=n+aP
goto l
bl:dR= *_i32(a,uint32(c)+172)
cu= *_i32(a,uint32(c)+168)
if uint32(n)<uint32(dR-cu){aP=cu
cv=ct
goto bn
}
goto bm
bo:base.MemoryCopy(m,aP+cv,A,n)
goto bp
bi:dZ= *_i32(a,uint32(e)+8)
d0=Fn6580(m,l0,l1,c,0,dZ)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
goto c
B:d5= *_i32(a,uint32(e)+8)
aT=Fn6595(m,c)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
*_i32(a,uint32(aT)+8)=d5
*_i32(a,uint32(aT))=4593
d7=int32(*_u8(a,uint32(c)+200))
*_u8(a,uint32(aT)+4)=uint8(d7)
p= *_i32(a,uint32(l0)+16)
d8=int32(*_u8(a,uint32(l0)+24))
if d8!=10{goto bq
}
aU= *_i32(a,uint32(p)+8)
eb= *_i32(a,uint32(p)+12)
cF= *_i32(a,uint32(p)+16)
*_i32(a,uint32(l1)+8)=cF
*_i32(a,uint32(l1)+4)=eb
*_i32(a,uint32(l1))=aU
if cF&65280==0{goto c
}
ec= *_i32(a,uint32(aU))
*_i32(a,uint32(aU))=ec+1
goto c
bj:cx=9314852
cy=int32(*_u8(a,uint32(B)))
if cy==0{goto br
}
aQ=B+1
o=cx
aR=6
t=cy
bs:cz=int32(*_u8(a,uint32(o)))
if t!=cz{C=o
D=t
goto i
}
if cz==0{C=o
D=t
goto i
}
if aR==0{C=o
D=t
goto i
}
aS=1
cA=o+aS
cB=int32(*_u8(a,uint32(aQ)))
if cB!=0{aQ=aQ+aS
o=cA
aR=aR-aS
t=cB
goto bs
}
C=cA
D=0
i:cC=C
cD=D
bt:d3=int32(*_u8(a,uint32(cC)))
Fn11415(m,B)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
if cD-d3==0{goto B
}
goto bk
br:cC=cx
cD=0
goto bt
bq:d9= *_i32(a,uint32(l0)+20)
cE= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=cE
*_i32(a,uint32(l1)+4)=d9
*_i32(a,uint32(l1))=p
if cE&65280==0{goto c
}
ea= *_i32(a,uint32(p))
*_i32(a,uint32(p))=ea+1
goto c
}
func Fn8974(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,d,E,F,av,G,H,I,J,K,L,N,O,aw,h,ax int32
var P,ay,Q,R,b,az,aA,e,S,aB,aC,f,aD,c,aE,T int32
var i,j,U,aF,V,aG,W,k,X,l,aH,n,Y,o,p,Z int32
var aI,aa,aJ,ab,q,ac,r,aK,aL,aM,ad,ae,s,t,af,aN int32
var ag,aO,ah,u,ai,v,aj,w,x,ak,aP,al,aQ,am,y,an int32
var z,aR,aS,ao,A,B,ap,aT,aq,aU,ar,C,as,D,aV,aW int32
var aX,aY,aZ,a0,at,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba,bb int32
var bc,bd,be,bf,bg,bh,bi,bj,bk,bl,bm,bn,bo,au int32
var bp,bq,br,bs int64
_,_,_=bh,bj,bk
g=m.G0
d=g+ -64
m.G0=d
E= *_i32(a,uint32(l0)+28)
if 2<=uint32(E){goto l
}
if E==0{goto f
}
H=l0+48
I=7
J=int32(*_u8(a,uint32(l0)+56))
if J==I{goto m
}
if J==1{goto f
}
K=9
L=H
N=I
O=1
n:Fn11503(m,K,O,0,N,L)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
o:m.G0=d- -64
return
b:au=0
*(*uint8)(unsafe.Add(a,_consts[11]))=uint8(au)
base.MemoryFill(m,int32(28087544),au,int32(80))
goto o
c: *_i32(a,uint32(d)+16)=e
Fn13880(m,8486714,g+-48)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
goto b
e:a2= *(*int32)(unsafe.Add(a,_consts[12]))
if a2==0{goto p
}
Fn11067(m)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
a6= *(*int32)(unsafe.Add(a,_consts[13]))
if a6==0{goto q
}
ba= *(*int32)(unsafe.Add(a,_consts[14]))
bp= *(*int64)(unsafe.Add(a,_consts[15]))
bq= *(*int64)(unsafe.Add(a,_consts[16]))
bb= *(*int32)(unsafe.Add(a,_consts[17]))
bc=Fn13254(m)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[18]))=775
*(*int32)(unsafe.Add(a,_consts[14]))=bc
be=Fn13254(m)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[17]))=775
*(*int32)(unsafe.Add(a,_consts[16]))=be
Fn11066(m,28086360)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
bh=28086448
bi= *(*int32)(unsafe.Add(a,_consts[17]))
*(*int32)(unsafe.Add(a,_consts[17]))=bb
bj=28086440
br= *(*int64)(unsafe.Add(a,_consts[16]))
*(*int64)(unsafe.Add(a,_consts[16]))=bq
bk=28086360
bs= *(*int64)(unsafe.Add(a,_consts[14]))
bl= *(*int32)(unsafe.Add(a,_consts[18]))
*(*int64)(unsafe.Add(a,_consts[15]))=bp
*(*int32)(unsafe.Add(a,_consts[14]))=ba
*_i32(a,uint32(d)+56)=bl
*_i64(a,uint32(d)+48)=bs
*_i32(a,uint32(d)+40)=bi
*_i64(a,uint32(d)+32)=br
bm=Fn13259(m,g+-16,g+-32)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=bm
goto b
f:a1=1
*(*uint8)(unsafe.Add(a,_consts[11]))=uint8(a1)
goto e
m:h= *_i32(a,uint32(H))
ax=1
*(*uint8)(unsafe.Add(a,_consts[11]))=uint8(ax)
if h==0{goto e
}
P= *_i32(a,uint32(h)+20)
if P==0{goto e
}
ay= *_i32(a,uint32(h)+16)
Q=0
R=P
b=ay
r:az=int32(*_u8(a,uint32(h)+8))
if az&4!=0{goto s
}
aA= *_i32(a,uint32(b)+24)
e=aA
S=b+32
t:aB=int32(*_u8(a,uint32(b)+8))
if aB==0{goto d
}
if e==0{goto u
}
f= *_i32(a,uint32(e)+16)
if f==0{goto v
}
c=e+20
aE=int32(*_u8(a,uint32(e)+20))
switch aE-77{case 0,32:goto w
default:goto c
case 3,35:goto x
case 8,40:goto y
}
l:F=1
Fn11502(m,0,F)
a=m.M
av=m.ExcPending
if av==0{G=0
K=F
L=G
N=0
O=G
goto n
}
a:return
s:e=Q
S=b+16
goto t
d:at=R-1
if at!=0{Q=e
R=at
b=S
goto r
}
goto e
u:Fn13880(m,8486589,0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto b
v:Fn13880(m,8486630,0)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto b
z:aZ=Fn8975(m,b,0)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if aZ== -1{goto b
}
goto d
A:aX=Fn8975(m,b,2)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if aX== -1{goto b
}
goto d
y:if f!=19{goto c
}
ao=8869582
if c==ao{goto B
}
A=c
B=ao
ap=19
C:aT=int32(*_u8(a,uint32(A)))
aq=int32(*_u8(a,uint32(aT)+uint32(_consts[10])))
aU=int32(*_u8(a,uint32(B)))
ar=int32(*_u8(a,uint32(aU)+uint32(_consts[10])))
if aq==ar{goto D
}
D=aq-ar
g:if D!=0{goto c
}
aV=Fn8975(m,b,4)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if aV!= -1{goto d
}
goto b
x:if f!=13{goto c
}
aj=8869728
if c==aj{goto E
}
w=c
x=aj
ak=13
F:aP=int32(*_u8(a,uint32(w)))
al=int32(*_u8(a,uint32(aP)+uint32(_consts[10])))
aQ=int32(*_u8(a,uint32(x)))
am=int32(*_u8(a,uint32(aQ)+uint32(_consts[10])))
if al==am{goto G
}
z=al-am
h:if z!=0{goto c
}
aR=Fn8975(m,b,3)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if aR!= -1{goto d
}
goto b
w:if f==16{goto H
}
n=f
I:if n==14{goto J
}
ad=n
K:if ad!=24{goto c
}
ae=8534178
if c==ae{goto L
}
s=c
t=ae
af=24
M:aN=int32(*_u8(a,uint32(s)))
ag=int32(*_u8(a,uint32(aN)+uint32(_consts[10])))
aO=int32(*_u8(a,uint32(t)))
ah=int32(*_u8(a,uint32(aO)+uint32(_consts[10])))
if ag==ah{goto N
}
v=ag-ah
i:if v==0{goto A
}
goto c
H:T=8600379
if c==T{goto O
}
i=c
j=T
U=16
P:aF=int32(*_u8(a,uint32(i)))
V=int32(*_u8(a,uint32(aF)+uint32(_consts[10])))
aG=int32(*_u8(a,uint32(j)))
W=int32(*_u8(a,uint32(aG)+uint32(_consts[10])))
if V==W{goto Q
}
l=V-W
j:if l==0{goto z
}
aH= *_i32(a,uint32(e)+16)
n=aH
goto I
O:l=0
goto j
R:l=0
goto j
Q:k=1
X=U-k
if X!=0{i=i+k
j=j+k
U=X
goto P
}
goto R
J:Y=8557897
if c==Y{goto S
}
o=c
p=Y
Z=14
T:aI=int32(*_u8(a,uint32(o)))
aa=int32(*_u8(a,uint32(aI)+uint32(_consts[10])))
aJ=int32(*_u8(a,uint32(p)))
ab=int32(*_u8(a,uint32(aJ)+uint32(_consts[10])))
if aa==ab{goto U
}
r=aa-ab
k:if r==0{goto V
}
aM= *_i32(a,uint32(e)+16)
ad=aM
goto K
S:r=0
goto k
W:r=0
goto k
U:q=1
ac=Z-q
if ac!=0{o=o+q
p=p+q
Z=ac
goto T
}
goto W
V:aK=Fn8975(m,b,1)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if aK!= -1{goto d
}
goto b
L:v=0
goto i
X:v=0
goto i
N:u=1
ai=af-u
if ai!=0{s=s+u
t=t+u
af=ai
goto M
}
goto X
E:z=0
goto h
Y:z=0
goto h
G:y=1
an=ak-y
if an!=0{w=w+y
x=x+y
ak=an
goto F
}
goto Y
B:D=0
goto g
Z:D=0
goto g
D:C=1
as=ap-C
if as!=0{A=A+C
B=B+C
ap=as
goto C
}
goto Z
p:a3= *(*int32)(unsafe.Add(a,_consts[19]))
Fn13876(m,a3,8918283,0)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
goto b
q:a7= *(*int32)(unsafe.Add(a,_consts[12]))
*_i32(a,uint32(d))=a7
a8= *(*int32)(unsafe.Add(a,_consts[19]))
Fn13876(m,a8,9030394,d)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
goto b
goto b
}
func Fn10244(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,V,b,W,X,Y,Z,aa,ab,ac,ad,ae,af,ag,ah,ai int32
var v,w,aj,ak,al,am,x,k,an,l,ao,n,y,ap,aq,z int32
var ar,as,at,au,av,aw,ax,ay,A,B,az,aA,aB,aC,C,o int32
var aD,p,aE,q,D,aF,aG,E,aH,aI,aJ,aK,aL,aM,aN,aO int32
var aP,F,aQ,aR,aS,G,H,g,r,aT,aU,s,I,aV,aW,J int32
var aX,aY,h,t,i,aZ,e,K,a0,L,a1,u,N,a2,a3,O int32
var a4,j,a5,a6,a7,a8,a9,ba,P,bb,Q,R,S,bc,d,bd int32
var be,bf,T,bg,bh,bi,U int32
var c int64
f=0
V=m.G0
b=V-336
m.G0=b
c=0
*_i64(a,uint32(b)+320)=c
*_i64(a,uint32(b)+312)=c
*_i64(a,uint32(b)+304)=c
*_i64(a,uint32(b)+296)=c
*_i64(a,uint32(b)+288)=c
*_i64(a,uint32(b)+280)=c
*_i32(a,uint32(b)+272)=f
*_i64(a,uint32(b)+264)=c
*_i64(a,uint32(b)+256)=c
*_i64(a,uint32(b)+248)=c
*_i64(a,uint32(b)+240)=c
*_i64(a,uint32(b)+232)=c
*_i64(a,uint32(b)+224)=c
*_i64(a,uint32(b)+216)=c
*_i64(a,uint32(b)+208)=c
*_i32(a,uint32(b)+200)=f
*_i64(a,uint32(b)+192)=c
*_i64(a,uint32(b)+184)=c
*_i32(a,uint32(b)+180)=f
*_i32(a,uint32(b)+176)=f
W= *_i32(a,uint32(l0)+28)
X= *(*int32)(unsafe.Add(a,_consts[20]))
*_i32(a,uint32(b+164))=b+184
*_i32(a,uint32(b+160))=b+208
*_i32(a,uint32(b)+148)=X
*_i32(a,uint32(b)+156)=b+256
*_i32(a,uint32(b)+152)=b+280
*_i32(a,uint32(b)+144)=b+332
Y=Fn11534(m,W,9602989,b+144)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y==0{goto e
}
Fn11603(m,b+256)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
Fn11603(m,b+184)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *_i32(a,uint32(l0)+28)
af= *(*int32)(unsafe.Add(a,_consts[20]))
*_i32(a,uint32(b)+116)=af
*_i32(a,uint32(b+128))=b+176
*_i32(a,uint32(b)+112)=b+332
*_i32(a,uint32(b)+120)=b+280
*_i32(a,uint32(b)+124)=b+256
ag=Fn11534(m,ae,9223065,b+112)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if ag==0{goto f
}
au= *_i32(a,uint32(l0)+28)
av= *(*int32)(unsafe.Add(a,_consts[20]))
*_i32(a,uint32(b)+84)=av
*_i32(a,uint32(b+96))=b+184
*_i32(a,uint32(b)+80)=b+332
*_i32(a,uint32(b)+88)=b+180
*_i32(a,uint32(b)+92)=b+208
aw=Fn11534(m,au,9602980,b+80)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if aw==0{goto g
}
aK= *_i32(a,uint32(l0)+28)
aL= *(*int32)(unsafe.Add(a,_consts[20]))
*_i32(a,uint32(b)+68)=aL
*_i32(a,uint32(b)+64)=b+332
*_i32(a,uint32(b)+72)=b+180
*_i32(a,uint32(b)+76)=b+176
aM=Fn11534(m,aK,9207640,b- -64)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if aM==0{goto h
}
Fn11603(m,b+256)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
Fn11603(m,b+184)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
a7= *_i32(a,uint32(l0)+28)
a8= *(*int32)(unsafe.Add(a,_consts[20]))
*_i32(a,uint32(b)+52)=a8
*_i32(a,uint32(b)+48)=b+332
*_i32(a,uint32(b)+56)=b+172
*_i32(a,uint32(b)+60)=b+168
a9=Fn11538(m,a7,8391184,b+48)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if a9== -1{goto b
}
P=3
bb= *_i32(a,uint32(b)+172)
Q=int32(*_u8(a,uint32(bb)+8))
if Q==6{goto i
}
R=2
j:if Q==1{goto k
}
S=R
l:Fn11510(m,S,8793083,0)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
b:m.G0=b+336
return
c:bd=int32(*_u8(a,uint32(d)+278))
if bd==1{goto m
}
Fn10245(m,d+12,b+256)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
Fn10245(m,d+32,b+184)
a=m.M
bi=m.ExcPending
if bi==0{U= *_i32(a,uint32(d))
*_i32(a,uint32(U)+20)=7824
*_i32(a,uint32(U)+16)=7823
*_i32(a,uint32(l1)+8)=3
goto b
}
a:return
e:aa= *_i32(a,uint32(b)+332)
ab= *_i32(a,uint32(aa))
d=ab-288
goto c
n: *_i32(a,uint32(b)+268)=p
*_i32(a,uint32(b)+264)=q
*_i32(a,uint32(b)+260)=0
*_i32(a,uint32(b)+256)=D
d=C
goto c
o: *_i32(a,uint32(b)+196)=l
*_i32(a,uint32(b)+192)=n
*_i32(a,uint32(b)+188)=0
*_i32(a,uint32(b)+184)=y
d=x
goto c
f:ai= *_i32(a,uint32(b)+332)
v= *_i32(a,uint32(ai))
w=0
Fn10898(m,w,8192,9395798,w)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak= *(*int32)(unsafe.Add(a,_consts[21]))
if ak!=0{goto p
}
x=v-288
k= *_i32(a,uint32(b)+176)
an= *_i32(a,uint32(k)+16)
if an==0{d=x
goto c
}
l= *_i32(a,uint32(v-280))
if l==0{goto q
}
n= *_i32(a,uint32(l)+16)
y=Fn13252(m,n+48,k)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if y!=0{goto o
}
aq= *_i32(a,uint32(n)+4)
z=20
*_i32(a,uint32(b)+4)=k+z
*_i32(a,uint32(b))=aq+z
Fn11511(m,3,8457008,b)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
r:Fn11603(m,b+256)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
Fn11603(m,b+184)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto b
p:Fn11603(m,b+256)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
Fn11603(m,b+184)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto b
q:Fn11511(m,3,9001043,0)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto r
g:ay= *_i32(a,uint32(b)+332)
A= *_i32(a,uint32(ay))
B=0
Fn10898(m,B,8192,9395798,B)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA= *(*int32)(unsafe.Add(a,_consts[21]))
if aA!=0{goto s
}
C=A-288
o= *_i32(a,uint32(b)+180)
aD= *_i32(a,uint32(o)+16)
if aD==0{d=C
goto c
}
p= *_i32(a,uint32(A-280))
if p==0{goto t
}
q= *_i32(a,uint32(p)+16)
D=Fn13252(m,q+48,o)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if D!=0{goto n
}
aG= *_i32(a,uint32(q)+4)
E=20
*_i32(a,uint32(b)+20)=o+E
*_i32(a,uint32(b)+16)=aG+E
Fn11511(m,2,8457008,b+16)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
u:Fn11603(m,b+256)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
Fn11603(m,b+184)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto b
s:Fn11603(m,b+256)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
Fn11603(m,b+184)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto b
t:Fn11511(m,2,9001043,0)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto u
h:Fn11603(m,b+256)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
Fn11603(m,b+184)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
F=0
Fn10898(m,F,8192,9395798,F)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
aR= *(*int32)(unsafe.Add(a,_consts[21]))
if aR!=0{goto b
}
aS= *_i32(a,uint32(b)+332)
G= *_i32(a,uint32(aS))
H=G-280
g= *_i32(a,uint32(H))
r= *_i32(a,uint32(b)+180)
aT= *_i32(a,uint32(r)+16)
if aT!=0{goto v
}
h=g
w:t= *_i32(a,uint32(b)+176)
i=b+184
aZ=m.G0
e=aZ-16
m.G0=e
K=1
a0= *_i32(a,uint32(t)+16)
if a0==0{j=K
goto d
}
if h==0{goto x
}
u= *_i32(a,uint32(h)+16)
N=Fn13252(m,u+48,t)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if N==0{goto y
}
*_i32(a,uint32(i)+12)=h
*_i32(a,uint32(i)+8)=u
*_i32(a,uint32(i)+4)=0
*_i32(a,uint32(i))=N
j=K
d:m.G0=e+16
if j==0{goto b
}
d=G-288
goto c
v:if g==0{goto z
}
s= *_i32(a,uint32(g)+16)
I=Fn13252(m,s+48,r)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if I==0{goto A
}
*_i32(a,uint32(b)+268)=g
*_i32(a,uint32(b)+264)=s
*_i32(a,uint32(b)+260)=0
*_i32(a,uint32(b)+256)=I
aY= *_i32(a,uint32(H))
h=aY
goto w
z:Fn11511(m,2,9001043,0)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto b
A:aW= *_i32(a,uint32(s)+4)
J=20
*_i32(a,uint32(b)+36)=r+J
*_i32(a,uint32(b)+32)=aW+J
Fn11511(m,2,8457008,b+32)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
goto b
x:L=0
Fn11511(m,3,9001043,L)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
j=L
goto d
y:a3= *_i32(a,uint32(u)+4)
O=20
*_i32(a,uint32(e)+4)=t+O
*_i32(a,uint32(e))=a3+O
Fn11511(m,3,8457008,e)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
j=0
goto d
i:R=P
goto j
k:S=P
goto l
m:Fn11603(m,b+256)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
Fn11603(m,b+184)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
T=0
Fn13876(m,T,8846123,T)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
goto b
goto b
}
func Fn10940(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var g,c,E,F,r,G,s,H,I,t,J,K,u,L,N,O int32
var P,Q,R,S,h,T,U,V,v,w,d,e,f,W,i,X int32
var x,j,k,l,y,z,A,n,B,o,Y,Z,aa,ab,ac,ad int32
var ae,af,ag,ah,ai,aj,ak,al,am,C,an,ao,p int32
var D,ap,aq,ar,as,at,au,av,aw,ax,ay,az,aA,aB,q,aC int64
var aD,aE,aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS int64
var aT,b int64
g= *_i32(a,uint32(l1)+16)
if g==8{goto h
}
c=0
switch g-3{case 0:goto i
case 1:goto j
default:d=c
e=c
f=c
case 3:goto k
case 4:goto l
case 7:goto m
case 9:goto n
}
b:q=8
W= *(*int32)(unsafe.Add(a,_consts[22]))
i= *_i32(a,uint32(W)+140)
if l1==i{b=q
goto a
}
X= *_i32(a,uint32(i)+16)
if X==g{goto o
}
p:if g!=8{goto c
}
aC= *_i64(a,uint32(l1)+20)
if aC==5928236110638960460{b=q
goto a
}
aD= *_i64(a,uint32(l1)+20)
if aD!=5783560171632938828{goto c
}
b=64
a: *(*int64)(unsafe.Add(a,_consts[23]))=b
p=0
d:return p
q:b=40
goto a
e:d=0
e=v
f=w
goto b
r:U= *_i32(a,uint32(l1)+20)
V=int32(*_u16(a,uint32(s)))
if U^1819507059|(V^26479)==0{goto q
}
v=1
w=0
goto e
s:aA= *_i64(a,uint32(l1)+20)
aB=int64(*_u16(a,uint32(r)))
if aA^5499837784565174092|(aB^18255)!=0{goto t
}
b=40
goto a
u:T= *_i32(a,uint32(l1)+20)
if T!=1937204590{v=c
w=1
goto e
}
b=56
goto a
v:az= *_i64(a,uint32(l1)+20)
if az!=6005344831030120268{goto w
}
b=56
goto a
x:S= *_i32(a,uint32(l1)+20)
if S!=1818845549{goto u
}
b=16
goto a
y:ay= *_i64(a,uint32(l1)+20)
if ay!=5496996620749197132{goto v
}
b=16
goto a
z:Q=int32(*_u16(a,uint32(l1)+20))
R=int32(*_u8(a,uint32(u)))
if Q^28780|(R^114)!=0{d=c
e=c
f=c
goto b
}
b=48
goto a
A:O= *_i32(a,uint32(l1)+20)
P= *_i32(a,uint32(t))
if O^1598508876|(P^1380994143)!=0{d=c
e=c
f=c
goto b
}
b=48
goto a
B:N= *_i32(a,uint32(l1)+20)
if N!=1852990827{goto x
}
b=0
goto a
C:ax= *_i64(a,uint32(l1)+20)
if ax!=5643649473072025420{goto y
}
b=0
goto a
i:K=int32(*_u16(a,uint32(l1)+20))
u=l1+22
L=int32(*_u8(a,uint32(u)))
if K^29798|(L^112)!=0{goto z
}
b=88
goto a
l:I= *_i32(a,uint32(l1)+20)
t=l1+23
J= *_i32(a,uint32(t))
if I^1598508876|(J^1347700319)!=0{goto A
}
b=88
goto a
k:G= *_i32(a,uint32(l1)+20)
s=l1+24
H=int32(*_u16(a,uint32(s)))
if G^1835360612|(H^28271)!=0{goto r
}
b=24
goto a
m:av= *_i64(a,uint32(l1)+20)
r=l1+28
aw=int64(*_u16(a,uint32(r)))
if av^5567928276225576780|(aw^20047)!=0{goto s
}
b=24
goto a
D:F= *_i32(a,uint32(l1)+20)
if F!=1852797539{goto B
}
b=72
goto a
E:au= *_i64(a,uint32(l1)+20)
if au!=5642819307433316172{goto C
}
b=72
goto a
h:D=32
ap= *_i64(a,uint32(l1)+20)
if ap==5211884408034250572{b=D
goto a
}
aq= *_i64(a,uint32(l1)+20)
if aq==8751735916204352883{b=D
goto a
}
ar= *_i64(a,uint32(l1)+20)
if ar!=8532476796144481633{goto E
}
b=80
goto a
n:as= *_i64(a,uint32(l1)+20)
at=int64(*_u32(a,uint32(l1+28)))
if as^5211884408034250572|(at^1447645776)!=0{d=c
e=c
f=c
goto b
}
b=80
goto a
j:E= *_i32(a,uint32(l1)+20)
if E!=1752462689{goto D
}
b=32
goto a
w:h=0
d=h
e=h
f=h
goto b
t:d=1
e=c
f=c
goto b
o:x=20
j=0
if g==j{o=j
goto f
}
k=l1+x
l=i+x
y=g
F:z=int32(*_u8(a,uint32(k)))
A=int32(*_u8(a,uint32(l)))
if z==A{goto G
}
o=z-A
f:if o==0{b=q
goto a
}
goto p
G:n=1
B=y-n
if B!=0{k=k+n
l=l+n
y=B
goto F
}
o=j
goto f
c:if f==0{goto H
}
Y= *_i32(a,uint32(l1)+20)
if Y==1885566325{b=64
goto a
}
H:if d==0{goto I
}
aE= *_i64(a,uint32(l1)+20)
aF=int64(*_u16(a,uint32(l1+28)))
if aE^4702689625339547468|(aF^12364)==0{b=128
goto a
}
I:if e==0{goto J
}
Z= *_i32(a,uint32(l1)+20)
aa=int32(*_u16(a,uint32(l1+24)))
if Z^1633906540|(aa^12396)==0{b=128
goto a
}
J:if d==0{goto K
}
aG= *_i64(a,uint32(l1)+20)
aH=int64(*_u16(a,uint32(l1+28)))
if aG^4702689625339547468|(aH^12620)==0{b=136
goto a
}
K:if e==0{goto L
}
ab= *_i32(a,uint32(l1)+20)
ac=int32(*_u16(a,uint32(l1+24)))
if ab^1633906540|(ac^12652)==0{b=136
goto a
}
L:if d==0{goto M
}
aI= *_i64(a,uint32(l1)+20)
aJ=int64(*_u16(a,uint32(l1+28)))
if aI^4702689625339547468|(aJ^12876)==0{b=144
goto a
}
M:if e==0{goto N
}
ad= *_i32(a,uint32(l1)+20)
ae=int32(*_u16(a,uint32(l1+24)))
if ad^1633906540|(ae^12908)==0{b=144
goto a
}
N:if d==0{goto O
}
aK= *_i64(a,uint32(l1)+20)
aL=int64(*_u16(a,uint32(l1+28)))
if aK^4702689625339547468|(aL^13132)==0{b=152
goto a
}
O:if e==0{goto P
}
af= *_i32(a,uint32(l1)+20)
ag=int32(*_u16(a,uint32(l1+24)))
if af^1633906540|(ag^13164)==0{b=152
goto a
}
P:if d==0{goto Q
}
aM= *_i64(a,uint32(l1)+20)
aN=int64(*_u16(a,uint32(l1+28)))
if aM^4702689625339547468|(aN^13388)==0{b=160
goto a
}
Q:if e==0{goto R
}
ah= *_i32(a,uint32(l1)+20)
ai=int32(*_u16(a,uint32(l1+24)))
if ah^1633906540|(ai^13420)==0{b=160
goto a
}
R:if d==0{goto S
}
aO= *_i64(a,uint32(l1)+20)
aP=int64(*_u16(a,uint32(l1+28)))
if aO^4702689625339547468|(aP^13644)==0{b=168
goto a
}
S:if e==0{goto T
}
aj= *_i32(a,uint32(l1)+20)
ak=int32(*_u16(a,uint32(l1+24)))
if aj^1633906540|(ak^13676)==0{b=168
goto a
}
T:if d==0{goto U
}
aQ= *_i64(a,uint32(l1)+20)
aR=int64(*_u16(a,uint32(l1+28)))
if aQ^4702689625339547468|(aR^13900)==0{b=176
goto a
}
U:if e==0{goto V
}
al= *_i32(a,uint32(l1)+20)
am=int32(*_u16(a,uint32(l1+24)))
if al^1633906540|(am^13932)==0{b=176
goto a
}
V:if d!=0{goto W
}
g:C= -1
if e==0{p=C
goto d
}
an= *_i32(a,uint32(l1)+20)
ao=int32(*_u16(a,uint32(l1+24)))
if an^1633906540|(ao^14188)!=0{p=C
goto d
}
X:b=184
goto a
W:aS= *_i64(a,uint32(l1)+20)
aT=int64(*_u16(a,uint32(l1+28)))
if aS^4702689625339547468|(aT^14156)==0{goto X
}
goto g
goto g
}
func Fn11898(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aI,b,Q,aJ,e,aK,t,aL,aM,u,aN,v,w,aO,R,x int32
var y,z,S,T,U,A,V,B,C,W,X,aP,Y,l,D,E int32
var aQ,aR,Z,aS,aa,f,ab,ac,aT,aU,aV,ad,ae,af,aW,F int32
var G,aX,aY,ag,q,H,aZ,a0,I,a1,a2,ah,J,a3,ai,K int32
var a4,a5,a6,a7,aj,a8,n,g,o,ak,a9,ba,bb,bc,al,h int32
var i,am,L,bd,p,N,O,be,bf,an,bg,ao,ap,d,aq,bh int32
var bi,ar,bj,bk,bl,as,bm,bn,at,r,bo,bp,bq,br,bs,au int32
var bt,av,bu,bv,bw,bx,aw,by,bz,bA,bB,bC,bD,c,bE,bF int32
var ax,ay,az,aA,bG,bH,bI,aB,bJ,aC,aD,aE,s,bK,bL,P int32
var aF,j,k,aG,bM,bN,aH,bO,bP,bQ,bR int32
var bS,bT,bU,bV,bW int64
_=bw
aI=m.G0
b=aI-48
m.G0=b
Q= *_i32(a,uint32(l1)+12)
aJ=int32(*_u16(a,uint32(l1)))
e= *_i32(a,uint32(l1)+8)
aK=int32(*_u16(a,uint32(e)))
if aK!=256{goto b
}
t= *_i32(a,uint32(e)+8)
aL=int32(*_u16(a,uint32(t)))
if aL!=64{goto b
}
aM=int32(*_u8(a,uint32(t)+16))
if aM!=6{goto b
}
u= *_i32(a,uint32(t)+8)
aN= *(*int32)(unsafe.Add(a,_consts[22]))
v= *_i32(a,uint32(aN)+88)
if u!=v{goto n
}
o:C=28088668
p:W= *_i32(a,uint32(C)+4)
X= *_i32(a,uint32(W)+4)
if X&16!=0{goto h
}
aP= *_i32(a,uint32(W)+12)
if aP!=0{ae=0
goto i
}
if X&4194304==0{goto h
}
Y= *_i32(a,uint32(C))
if Y!=0{C=Y
goto p
}
h:l= *(*int32)(unsafe.Add(a,_consts[24]))
D= *_i32(a,uint32(l)+64)
*_i32(a,uint32(l)+64)=D+1
E= *(*int32)(unsafe.Add(a,_consts[25]))
if uint32(D)<uint32(E){goto q
}
*(*int32)(unsafe.Add(a,_consts[25]))=E<<2
aR= *_i32(a,uint32(l)+68)
Z=Fn11463(m,aR,E*112)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
*_i32(a,uint32(l)+68)=Z
aa=Z
r:f=aa+D*28
*_i32(a,uint32(f)+4)= -1
*_i32(a,uint32(f)+24)=67109048
*_i64(a,uint32(f)+8)= -1
ab= *(*int32)(unsafe.Add(a,_consts[24]))
ac= *_i32(a,uint32(ab)+44)
*_i32(a,uint32(ab)+44)=ac+1
aT= *(*int32)(unsafe.Add(a,_consts[26]))
*_i32(a,uint32(f)+12)=ac
*_i32(a,uint32(f)+16)=0
*_i32(a,uint32(f)+20)=aT
aU=4
*_u8(a,uint32(b)+24)=uint8(aU)
aV= *_i32(a,uint32(f)+12)
*_i32(a,uint32(b)+32)=aV
switch l2{case 0,3:goto s
default:}
t:af= *(*int32)(unsafe.Add(a,_consts[24]))
aW= *_i32(a,uint32(af)+4)
*_i32(a,uint32(af)+4)=aW|131072
j:bA= *(*int32)(unsafe.Add(a,_consts[27]))
if uint32(bA)<uint32(b){goto u
}
Fn11863(m)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:F= *(*int32)(unsafe.Add(a,_consts[28]))
G=int32(*_u16(a,uint32(e)))
if base.B2i32(4<=uint32(G-512))&base.B2i32(2<uint32(G-768))==0{goto v
}
w:ag=G
q=e
x:H=ag&65535
if H!=512{goto y
}
aw= *_i32(a,uint32(q)+8)
by=int32(*_u16(a,uint32(aw)))
ag=by
q=aw
goto x
n:w= *_i32(a,uint32(u)+16)
aO= *_i32(a,uint32(v)+16)
if w!=aO{goto b
}
R=20
x=0
if w==x{B=x
goto k
}
y=u+R
z=v+R
S=w
z:T=int32(*_u8(a,uint32(y)))
U=int32(*_u8(a,uint32(z)))
if T==U{goto A
}
B=T-U
k:if B!=0{goto b
}
goto o
A:A=1
V=S-A
if V!=0{y=y+A
z=z+A
S=V
goto z
}
B=x
goto k
i: *_u8(a,uint32(b)+24)=uint8(ae)
goto t
q:aQ= *_i32(a,uint32(l)+68)
aa=aQ
goto r
a:return 0
s:ad=2
*_u8(a,uint32(f)+27)=uint8(ad)
ae=ad
goto i
v:aX=int32(*_u16(a,uint32(e)+2))
aY=aX|32768
*_u16(a,uint32(e)+2)=uint16(aY)
goto w
B:Fn13872(m,64,8449537,0)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
y:if base.B2i32(H!=257)&base.B2i32(H!=517)==0{goto C
}
D:I=Fn11906(m,b+24,e,l2,0)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if I==0{goto d
}
a2=int32(*_u8(a,uint32(I)+24))
ah=a2-84
if 12<uint32(ah){goto d
}
if int32(1)<<(uint(ah)%32)&4617==0{goto d
}
*_i32(a,uint32(I)+16)=3
d:if l2==3{goto e
}
if l2&3==0{goto e
}
J=int32(*_u16(a,uint32(e)))
if uint32(J-768)<3{goto l
}
if J==550{goto l
}
if J!=516{goto e
}
l:a3=int32(*_u8(a,uint32(b)+24))
if a3!=4{goto B
}
ai=0
K=Fn11847(m,ai,156,b+24,ai)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
a5=4
*_u8(a,uint32(K)+27)=uint8(a5)
a6= *_i32(a,uint32(K)+4)
*_i32(a,uint32(K)+12)=a6
e:if aJ&65535!=514{goto j
}
a7=int32(*_u8(a,uint32(b)+24))
if a7!=2{goto f
}
aj= *(*int32)(unsafe.Add(a,_consts[29]))
a8= *_i32(a,uint32(b)+32)
n= *(*int32)(unsafe.Add(a,_consts[28]))
if uint32(n)<=uint32(F){goto f
}
g=n*28+aj-24
o=n
ak=a8
E:a9=int32(*_u8(a,uint32(g+23)))
if a9!=2{h=o
goto g
}
ba= *_i32(a,uint32(g+8))
if ba!=ak{h=o
goto g
}
bb=int32(*_u8(a,uint32(g+21)))
if bb!=2{goto F
}
bc= *_i32(a,uint32(g))
al=o-1
if uint32(F)<uint32(al){g=g-28
o=al
ak=bc
goto E
}
h=F
g:if uint32(n)<=uint32(h){goto f
}
i=aj+h*28
am=n-h
G:L=i+24
bd=int32(*_u8(a,uint32(L)))
if bd!=0{goto H
}
I:as=am-1
if as!=0{i=i+28
am=as
goto G
}
f:bm= *(*int32)(unsafe.Add(a,_consts[24]))
bn= *_i32(a,uint32(bm)+64)
*_i32(a,uint32(b))=bn
at=0
r=Fn11847(m,at,198,b+24,at)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
bp=int32(*_u8(a,uint32(r)+25))
if bp!=1{goto m
}
bq= *(*int32)(unsafe.Add(a,_consts[24]))
br= *_i32(a,uint32(bq)+124)
bs= *_i32(a,uint32(r)+4)
au=br+bs<<4
bt=int32(*_u8(a,uint32(au)+9))
if bt==0{goto m
}
av= *_i32(a,uint32(au))
bu= *_i32(a,uint32(av))
*_i32(a,uint32(av))=bu+1
m:if l2==3{goto J
}
K:bw=Fn13753(m,28088968,b)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
goto j
C:aZ=int32(*_u16(a,uint32(q)+2))
a0=aZ|32768
*_u16(a,uint32(q)+2)=uint16(a0)
goto D
F:h=o-1
goto g
H:p= *(*int32)(unsafe.Add(a,_consts[24]))
N= *_i32(a,uint32(p)+64)
*_i32(a,uint32(p)+64)=N+1
O= *(*int32)(unsafe.Add(a,_consts[25]))
if uint32(N)<uint32(O){goto L
}
*(*int32)(unsafe.Add(a,_consts[25]))=O<<2
bf= *_i32(a,uint32(p)+68)
an=Fn11463(m,bf,O*112)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
*_i32(a,uint32(p)+68)=an
ao=an
M:ap=28
d=ao+N*ap
*_i64(a,uint32(d)+12)=4294967295
aq=0
*_i32(a,uint32(d)+24)=aq
*_i64(a,uint32(d)+4)= -1
bh= *(*int32)(unsafe.Add(a,_consts[26]))
*_i32(a,uint32(d)+20)=bh
bi= *_i32(a,uint32(L))
*_i32(a,uint32(d)+24)=bi
ar=i+16
bS= *_i64(a,uint32(ar))
*_i64(a,uint32(d)+16)=bS
bT= *_i64(a,uint32(i)+8)
*_i64(a,uint32(d)+8)=bT
bU= *_i64(a,uint32(i))
*_i64(a,uint32(d))=bU
*_u8(a,uint32(L))=uint8(aq)
bj= *(*int32)(unsafe.Add(a,_consts[24]))
bk= *_i32(a,uint32(bj)+68)
bl=base.I32_div_s(d-bk,ap)
*_i32(a,uint32(ar))=bl
goto I
L:be= *_i32(a,uint32(p)+68)
ao=be
goto M
J:bv= *_i32(a,uint32(r)+16)
*_i32(a,uint32(r)+16)=bv|4
goto K
u:bB= *(*int32)(unsafe.Add(a,_consts[30]))
Fn11891(m,b,Q)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
Fn11892(m,bB,b,Q)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
c=Fn11908(m,l0,82,b+24,b)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
bF=int32(*_u8(a,uint32(c)+26))
if bF==1{goto N
}
O:j=int32(*_u8(a,uint32(c)+24))
if j==173{goto P
}
k=3
Q:switch l2-1{case 0:goto R
case 1:goto S
case 2:goto T
case 3:goto U
case 4:goto V
default:}
aG=2
*_u8(a,uint32(l0))=uint8(aG)
*_u8(a,uint32(c)+27)=uint8(aG)
c:m.G0=b+48
return c
N:ax= *(*int32)(unsafe.Add(a,_consts[24]))
ay= *_i32(a,uint32(ax)+124)
az= *_i32(a,uint32(c)+8)
aA=ay+az<<4
bG=int32(*_u8(a,uint32(aA)+8))
if bG!=6{goto W
}
aC=ax
aD=ay
aE=az
X:s= *_i32(a,uint32(aD+aE<<4))
bV= *_i64(a,uint32(s)+8)
if bV==0{goto Y
}
P=aC
Z:aF= *_i32(a,uint32(P)+56)
*_i32(a,uint32(c)+16)=aF
*_i32(a,uint32(P)+56)=aF+12
goto O
W:Fn13646(m,aA)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
bI= *_i32(a,uint32(c)+8)
aB= *(*int32)(unsafe.Add(a,_consts[24]))
bJ= *_i32(a,uint32(aB)+124)
aC=aB
aD=bJ
aE=bI
goto X
Y:bK= *_i32(a,uint32(s)+16)
bW=Fn13773(m,s+20,bK)
a=m.M
*_i64(a,uint32(s)+8)=bW
bL= *(*int32)(unsafe.Add(a,_consts[24]))
P=bL
goto Z
P:k=1
goto Q
V:bQ=k*5+j
*_u8(a,uint32(c)+24)=uint8(bQ)
goto c
U:bP=k<<2+j
*_u8(a,uint32(c)+24)=uint8(bP)
goto c
T:aH=2
*_u8(a,uint32(l0))=uint8(aH)
*_u8(a,uint32(c)+27)=uint8(aH)
bO=k*3+j
*_u8(a,uint32(c)+24)=uint8(bO)
goto c
S:bN=k<<1+j
*_u8(a,uint32(c)+24)=uint8(bN)
goto c
R:bM=j+k
*_u8(a,uint32(c)+24)=uint8(bM)
goto c
}
func Fn12975(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aY,e,aZ,a0,Q,R,a1,a2,r,a3,a4,S,a5,a6,s,a7 int32
var T,a8,U,a9,ba,bb,bc,bd,c,h,V,t,be,bf,u,bg int32
var bh,bi,g,W,bj,bk,X,bl,bm,v,bn,Y,bo,Z,bp,bq int32
var br,d,bs,aa,ab,w,x,ac,bt,ad,bu,ae,y,af,z,bv int32
var ag,i,bw,bx,ah,by,bz,A,bA,ai,bB,aj,bC,bD,bE,ak int32
var bF,al,am,bG,bH,j,B,bI,an,C,ao,k,l,ap,bJ,bK int32
var aq,D,ar,E,n,b,bL,as,at,au,bM,bN,bO,av,aw,ax int32
var ay,az,bP,bQ,bR,aA,bS,bT,F,bU,aB,bV,aC,bW,bX,bY int32
var G,bZ,b0,b1,aD,b2,b3,H,b4,aE,b5,aF,b6,b7,b8,I int32
var b9,ca,cb,cc,cd,ce,cf,cg,o,ch,ci,cj,ck,cl,aG,cm int32
var cn,J,co,aH,cp,aI,cq,cr,cs,ct,aJ,cu,cv,K,cw,aK int32
var cx,aL,cy,cz,cA,cB,cC,cD,cE,cF,aM,cG,cH,L,cI,aN int32
var cJ,aO,cK,cL,cM,cN,cO,cP,aP,cQ,cR,N,cS,aQ,cT,aR int32
var cU,cV,cW,p,cX,cY,q,aS,aT,aU,cZ,c0,c1,c2,O,c3 int32
var aV,c4,aW,c5,c6,f int32
var aX,c7,c8,P,c9 int64
_=c7
aY=m.G0
e=aY-48
m.G0=e
*_i32(a,uint32(l0))=l1
aZ= *_i32(a,uint32(l0)+40)
a0= *_i32(a,uint32(l1)+16)
Q= *_i32(a,uint32(aZ+a0))
if Q==0{goto y
}
c=Q
z:h= *_i32(a,uint32(l1)+8)
V=int32(*_u8(a,uint32(l1)+26))
if V&6!=0{goto A
}
u=l0+h
bg=int32(*_u8(a,uint32(u)+8))
switch bg{case 0:goto B
default:g=u
case 10:goto C
}
c:W=int32(*_u8(a,uint32(g)+8))
if W!=6{goto D
}
d= *_i32(a,uint32(g))
bs= *_i32(a,uint32(d)+16)
if bs!=5{goto p
}
aa=d+20
ab=8549002
if aa==ab{goto E
}
w=aa
x=ab
ac=5
F:bt=int32(*_u8(a,uint32(w)))
ad=int32(*_u8(a,uint32(bt)+uint32(_consts[10])))
bu=int32(*_u8(a,uint32(x)))
ae=int32(*_u8(a,uint32(bu)+uint32(_consts[10])))
if ad==ae{goto G
}
z=ad-ae
q:if z!=0{goto p
}
bv= *_i32(a,uint32(l1)+12)
ag=l0+bv
i= *_i32(a,uint32(c)+4)
*_i32(a,uint32(ag))=i
bw=int32(*_u8(a,uint32(i)+4))
if bw&64!=0{goto H
}
bx= *_i32(a,uint32(i))
*_i32(a,uint32(i))=bx+1
ah=262
I: *_i32(a,uint32(ag)+8)=ah
by=int32(*_u8(a,uint32(l1)+26))
if by&6==0{goto e
}
bz= *_i32(a,uint32(l1)+8)
A=l0+bz
bA=int32(*_u8(a,uint32(A)+9))
if bA==0{goto e
}
ai= *_i32(a,uint32(A))
bB= *_i32(a,uint32(ai))
aj=bB-1
*_i32(a,uint32(ai))=aj
if aj!=0{goto e
}
bC= *_i32(a,uint32(A))
Fn13802(m,bC)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
e:f=l1+28
b:m.G0=e+48
return f
y:R= *_i32(a,uint32(l1)+4)
a1= *_i32(a,uint32(R))
a2= *_i32(a,uint32(R)+16)
r=Fn12039(m,a1,a2,512)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if r==0{goto J
}
bc= *_i32(a,uint32(l0)+40)
bd= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(bc+bd))=r
c=r
goto z
a:return 0
J:a4= *_i32(a,uint32(l1)+12)
S=0
*_i32(a,uint32(l0+a4)+8)=S
a5=int32(*_u8(a,uint32(l1)+26))
if a5&6==S{goto f
}
a6= *_i32(a,uint32(l1)+8)
s=l0+a6
a7=int32(*_u8(a,uint32(s)+9))
if a7==0{goto f
}
T= *_i32(a,uint32(s))
a8= *_i32(a,uint32(T))
U=a8-1
*_i32(a,uint32(T))=U
if U!=0{goto f
}
a9= *_i32(a,uint32(s))
Fn13802(m,a9)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
f:bb= *_i32(a,uint32(l0))
f=bb
goto b
A:if V==2{goto K
}
t=l0+h
be=int32(*_u8(a,uint32(t)+8))
if be!=10{g=t
goto c
}
bf= *_i32(a,uint32(t))
g=bf+8
goto c
K:g=l0+h
goto c
C:bi= *_i32(a,uint32(u))
g=bi+8
goto c
B:Fn12090(m,h,l0)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
g=28089048
goto c
D:Fn12055(m,W)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
bk= *_i32(a,uint32(l1)+12)
X=0
*_i32(a,uint32(l0+bk)+8)=X
bl=int32(*_u8(a,uint32(l1)+26))
if bl&6==X{goto g
}
bm= *_i32(a,uint32(l1)+8)
v=l0+bm
bn=int32(*_u8(a,uint32(v)+9))
if bn==0{goto g
}
Y= *_i32(a,uint32(v))
bo= *_i32(a,uint32(Y))
Z=bo-1
*_i32(a,uint32(Y))=Z
if Z!=0{goto g
}
bp= *_i32(a,uint32(v))
Fn13802(m,bp)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
g:br= *_i32(a,uint32(l0))
f=br
goto b
p:bE=int32(*_u8(a,uint32(c)+19))
if bE&1==0{goto r
}
ak= *_i32(a,uint32(c)+216)
if ak==0{goto r
}
bF= *(*int32)(unsafe.Add(a,_consts[31]))
al= *_i32(a,uint32(bF+ak))
if al!=0{goto L
}
M:bG=Fn11541(m,c)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
j=bG
s:aX= *_i64(a,uint32(d)+8)
if aX==0{goto N
}
P=aX
O:B= *_i32(a,uint32(j)+16)
bI= *_i32(a,uint32(j)+12)
an= *_i32(a,uint32(B+(bI|base.I32_wrap_i64(P))<<2))
if an== -1{goto P
}
C=an+B
ao= *_i32(a,uint32(C)+24)
if ao==d{E=C
goto t
}
k=C
l=ao
Q:c9= *_i64(a,uint32(k)+16)
if c9!=P{goto h
}
if l==0{goto h
}
ap= *_i32(a,uint32(l)+16)
bJ= *_i32(a,uint32(d)+16)
if ap!=bJ{goto h
}
bK=Fn37983(m,l+20,d+20,ap)
a=m.M
if bK==0{E=k
goto t
}
h:aq= *_i32(a,uint32(k)+12)
if aq== -1{goto R
}
D=aq+B
ar= *_i32(a,uint32(D)+24)
if ar!=d{k=D
l=ar
goto Q
}
E=D
t:n=E
u:if n!=0{goto S
}
cN= *_i32(a,uint32(c)+4)
*_i32(a,uint32(e)+4)=d
*_i32(a,uint32(e))=cN
Fn13876(m,0,9198916,e)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
cP= *_i32(a,uint32(l1)+12)
aP=0
*_i32(a,uint32(l0+cP)+8)=aP
cQ=int32(*_u8(a,uint32(l1)+26))
if cQ&6==aP{goto i
}
cR= *_i32(a,uint32(l1)+8)
N=l0+cR
cS=int32(*_u8(a,uint32(N)+9))
if cS==0{goto i
}
aQ= *_i32(a,uint32(N))
cT= *_i32(a,uint32(aQ))
aR=cT-1
*_i32(a,uint32(aQ))=aR
if aR!=0{goto i
}
cU= *_i32(a,uint32(N))
Fn13802(m,cU)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
i:cW= *_i32(a,uint32(l0))
f=cW
goto b
E:z=0
goto q
T:z=0
goto q
G:y=1
af=ac-y
if af!=0{w=w+y
x=x+y
ac=af
goto F
}
goto T
H:ah=6
goto I
r:j=c+160
goto s
L:am= *_i32(a,uint32(al)+4)
if am!=0{j=am
goto s
}
goto M
v:p= *_i32(a,uint32(b))
cX= *_i32(a,uint32(b)+4)
cY= *_i32(a,uint32(l1)+12)
q=l0+cY
aS= *_i32(a,uint32(b)+8)
*_i32(a,uint32(q)+8)=aS
*_i32(a,uint32(q)+4)=cX
*_i32(a,uint32(q))=p
if aS&65280==0{goto w
}
aT= *_i32(a,uint32(p)+4)
if aT&15!=8{goto U
}
aU=0
V:if aU==0{goto W
}
Fn13807(m,q)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
w:c1=int32(*_u8(a,uint32(l1)+26))
if c1&6==0{goto j
}
c2= *_i32(a,uint32(l1)+8)
O=l0+c2
c3=int32(*_u8(a,uint32(O)+9))
if c3==0{goto j
}
aV= *_i32(a,uint32(O))
c4= *_i32(a,uint32(aV))
aW=c4-1
*_i32(a,uint32(aV))=aW
if aW!=0{goto j
}
c5= *_i32(a,uint32(O))
Fn13802(m,c5)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
j:f=l1+28
goto b
N:c7=Fn13772(m,d)
a=m.M
c8= *_i64(a,uint32(d)+8)
P=c8
goto O
P:n=0
goto u
R:n=0
goto u
S:b= *_i32(a,uint32(n))
bL= *_i32(a,uint32(l0)+12)
as= *_i32(a,uint32(bL)+12)
at=1
au= *_i32(a,uint32(b)+12)
if au&at!=0{goto X
}
if au&4!=0{goto Y
}
bN= *_i32(a,uint32(b)+24)
bO=Fn13571(m,bN,as)
a=m.M
av=bO
Z:aw=av
aa:if aw==0{goto ab
}
G= *_i32(a,uint32(c)+16)
if G&2!=0{goto ac
}
I= *_i32(a,uint32(b)+12)
if I&2048==0{o=G
goto x
}
if I&16!=0{o=G
goto x
}
b9= *_i32(a,uint32(b)+24)
ca=int32(*_u8(a,uint32(b9)))
if ca==2{goto ad
}
ae:Fn12070(m,b,d)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
cc= *_i32(a,uint32(b)+24)
cd=int32(*_u8(a,uint32(cc)))
if cd==2{goto af
}
ag:cf= *(*int32)(unsafe.Add(a,_consts[21]))
if cf!=0{goto ah
}
cg= *_i32(a,uint32(c)+16)
o=cg
x:if o&268435456==0{goto d
}
ch= *_i32(a,uint32(c)+348)
if ch==0{goto d
}
if o&4096!=0{goto d
}
ci=int32(*_u8(a,uint32(c)))
if ci!=2{goto d
}
cj=Fn11543(m,c)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
if cj!= -1{goto d
}
cl= *_i32(a,uint32(l1)+12)
aG=0
*_i32(a,uint32(l0+cl)+8)=aG
cm=int32(*_u8(a,uint32(l1)+26))
if cm&6==aG{goto k
}
cn= *_i32(a,uint32(l1)+8)
J=l0+cn
co=int32(*_u8(a,uint32(J)+9))
if co==0{goto k
}
aH= *_i32(a,uint32(J))
cp= *_i32(a,uint32(aH))
aI=cp-1
*_i32(a,uint32(aH))=aI
if aI!=0{goto k
}
cq= *_i32(a,uint32(J))
Fn13802(m,cq)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
k:cs= *_i32(a,uint32(l0))
f=cs
goto b
X:av=at
goto Z
Y:bM= *_i32(a,uint32(b)+24)
aw=base.B2i32(bM==as)
goto aa
ab:ax= *_i32(a,uint32(b)+12)
if ax&4!=0{goto ai
}
ay=9037322
aj:if ax&1!=0{goto ak
}
az=ay
al:bP= *_i32(a,uint32(c)+4)
*_i32(a,uint32(e)+40)=d
*_i32(a,uint32(e)+36)=bP
*_i32(a,uint32(e)+32)=az
Fn13876(m,0,9198782,e+32)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
bR= *_i32(a,uint32(l1)+12)
aA=0
*_i32(a,uint32(l0+bR)+8)=aA
bS=int32(*_u8(a,uint32(l1)+26))
if bS&6==aA{goto l
}
bT= *_i32(a,uint32(l1)+8)
F=l0+bT
bU=int32(*_u8(a,uint32(F)+9))
if bU==0{goto l
}
aB= *_i32(a,uint32(F))
bV= *_i32(a,uint32(aB))
aC=bV-1
*_i32(a,uint32(aB))=aC
if aC!=0{goto l
}
bW= *_i32(a,uint32(F))
Fn13802(m,bW)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
l:bY= *_i32(a,uint32(l0))
f=bY
goto b
ai:ay=8891405
goto aj
ak:az=9114399
goto al
ac:bZ= *_i32(a,uint32(c)+4)
*_i32(a,uint32(e)+20)=d
*_i32(a,uint32(e)+16)=bZ
Fn13876(m,0,8406595,e+16)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
b1= *_i32(a,uint32(l1)+12)
aD=0
*_i32(a,uint32(l0+b1)+8)=aD
b2=int32(*_u8(a,uint32(l1)+26))
if b2&6==aD{goto m
}
b3= *_i32(a,uint32(l1)+8)
H=l0+b3
b4=int32(*_u8(a,uint32(H)+9))
if b4==0{goto m
}
aE= *_i32(a,uint32(H))
b5= *_i32(a,uint32(aE))
aF=b5-1
*_i32(a,uint32(aE))=aF
if aF!=0{goto m
}
b6= *_i32(a,uint32(H))
Fn13802(m,b6)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
m:b8= *_i32(a,uint32(l0))
f=b8
goto b
d:cB=int32(*_u8(a,uint32(b)+8))
if cB!=11{goto v
}
cC= *_i32(a,uint32(b)+24)
cD=Fn11542(m,b,d,cC)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
if cD==0{goto v
}
cF= *_i32(a,uint32(l1)+12)
aM=0
*_i32(a,uint32(l0+cF)+8)=aM
cG=int32(*_u8(a,uint32(l1)+26))
if cG&6==aM{goto n
}
cH= *_i32(a,uint32(l1)+8)
L=l0+cH
cI=int32(*_u8(a,uint32(L)+9))
if cI==0{goto n
}
aN= *_i32(a,uint32(L))
cJ= *_i32(a,uint32(aN))
aO=cJ-1
*_i32(a,uint32(aN))=aO
if aO!=0{goto n
}
cK= *_i32(a,uint32(L))
Fn13802(m,cK)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
n:cM= *_i32(a,uint32(l0))
f=cM
goto b
ah:ct= *_i32(a,uint32(l1)+12)
aJ=0
*_i32(a,uint32(l0+ct)+8)=aJ
cu=int32(*_u8(a,uint32(l1)+26))
if cu&6==aJ{goto o
}
cv= *_i32(a,uint32(l1)+8)
K=l0+cv
cw=int32(*_u8(a,uint32(K)+9))
if cw==0{goto o
}
aK= *_i32(a,uint32(K))
cx= *_i32(a,uint32(aK))
aL=cx-1
*_i32(a,uint32(aK))=aL
if aL!=0{goto o
}
cy= *_i32(a,uint32(K))
Fn13802(m,cy)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
o:cA= *_i32(a,uint32(l0))
f=cA
goto b
ad: *_i32(a,uint32(b)+12)=I|16
goto ae
af:ce= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=ce& -17
goto ag
U:aU=aT&128
goto V
W:cZ= *_i32(a,uint32(p))
*_i32(a,uint32(p))=cZ+1
goto w
}
func Fn13361(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var au,b,y,p,av,z,q,A,j,k,B,aw,ax,C,r,D int32
var s,l,c,E,ay,az,d,e,aA,aB,F,G,n,H,I,J int32
var K,L,N,aC,t,O,P,Q,aD,aE,aF,R,S,T,U,V int32
var W,aG,aH,aI,aJ,aK,u,aL,f,aM,aN,X,v,aO,Y,aP int32
var Z,aQ,aR,w,aa,aS,ab,ac,ad,ae,aT,aU,aV,aW,aX,aY int32
var aZ,a0,a1,a2,x,a3,a4,o,a5,a6,a7,a8,g,a9,ba,h int32
var bb,bc,bd,be,bf,bg,bh,bi,bj,bk,af,ag,bl,i,bm,bn int32
var bo,bp,bq,br,ah,bs,bt,bu,bv,bw,bx,by,bz,bA,ai,aj int32
var bB,bC,bD,ak,al,bE,bF,bG,am,an,ao,bH,bI,bJ,ap,aq int32
var ar,bK,bL,bM,bN,bO int32
var as,bP,bQ,bR,bS,bT,at int64
_=bc
au=m.G0
b=au-160
m.G0=b
y=l2+104
p= *_i32(a,uint32(y)+16)
av= *_i32(a,uint32(y)+12)
as= *_i64(a,uint32(l1)+8)
z= *_i32(a,uint32(p+(av|base.I32_wrap_i64(as))<<2))
if z== -1{goto o
}
q=z+p
A= *_i32(a,uint32(q)+24)
if A==l1{s=q
goto f
}
j=q
k=A
p:bP= *_i64(a,uint32(j)+16)
if bP!=as{goto b
}
if k==0{goto b
}
B= *_i32(a,uint32(k)+16)
aw= *_i32(a,uint32(l1)+16)
if B!=aw{goto b
}
ax=Fn37983(m,k+20,l1+20,B)
a=m.M
if ax==0{s=j
goto f
}
b:C= *_i32(a,uint32(j)+12)
if C== -1{goto q
}
r=C+p
D= *_i32(a,uint32(r)+24)
if D!=l1{j=r
k=D
goto p
}
s=r
f:l=s
g:if l!=0{goto r
}
bh= *_i32(a,uint32(l0)+36)
if bh==0{goto h
}
bi= *_i32(a,uint32(l2)+320)
*_i32(a,uint32(l2)+320)=bi+1
bj=int32(*_u8(a,uint32(l0)+4))
if bj&64==0{goto h
}
bk= *_i32(a,uint32(l2)+16)
*_i32(a,uint32(l2)+16)=bk|16
h:af= *_i32(a,uint32(l2)+124)
*_i32(a,uint32(l2)+124)=af+1
ag=af<<5
bl= *_i32(a,uint32(l2)+120)
i=ag+bl
*_i32(a,uint32(i)+8)=13
*_i32(a,uint32(i))=l0
bm=int32(*_u8(a,uint32(l1)+4))
if bm&64!=0{goto s
}
bn= *_i32(a,uint32(l2)+112)
*_i32(a,uint32(l2)+112)=bn& -17
bo=int32(*_u8(a,uint32(l1)+4))
if bo&64==0{goto t
}
u:bS= *_i64(a,uint32(l1)+8)
if bS==0{bq= *_i32(a,uint32(l1)+16)
bT=Fn13773(m,l1+20,bq)
a=m.M
*_i64(a,uint32(l1)+8)=bT
}
s: *_i32(a,uint32(i)+24)=l1
at= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(i)+16)=at
br= *_i32(a,uint32(l2)+116)
ah=(br|base.I32_wrap_i64(at))<<2
bs= *_i32(a,uint32(l2)+120)
bt= *_i32(a,uint32(ah+bs))
*_i32(a,uint32(i)+12)=bt
bu= *_i32(a,uint32(l2)+120)
*_i32(a,uint32(bu+ah))=ag
bv= *_i32(a,uint32(l2)+128)
*_i32(a,uint32(l2)+128)=bv+1
c:m.G0=b+160
return
v:bL= *_i32(a,uint32(l2)+4)
bM= *_i32(a,uint32(l0)+20)
bN= *_i32(a,uint32(bM)+4)
*_i32(a,uint32(b)+40)=bN
*_i32(a,uint32(b)+36)=l1
*_i32(a,uint32(b)+32)=bL
Fn13872(m,64,9201186,b+32)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
w:bI= *_i32(a,uint32(l2)+4)
bJ= *_i32(a,uint32(e)+4)
ap=d&1
if ap!=0{goto x
}
aq=8664871
y: *_i32(a,uint32(b+16))=aq
*_i32(a,uint32(b)+12)=bJ
*_i32(a,uint32(b)+4)=l1
*_i32(a,uint32(b))=bI
if ap!=0{goto z
}
ar=9037322
A: *_i32(a,uint32(b)+8)=ar
Fn13872(m,64,8610395,b)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
B:bF= *_i32(a,uint32(l2)+4)
bG= *_i32(a,uint32(e)+4)
if t!=0{goto C
}
am=9844351
D: *_i32(a,uint32(b- -64))=am
*_i32(a,uint32(b)+60)=bG
*_i32(a,uint32(b)+52)=l1
*_i32(a,uint32(b)+48)=bF
if d&2048!=0{goto E
}
an=9027630
F:if d&4096!=0{goto G
}
ao=an
H: *_i32(a,uint32(b)+56)=ao
Fn13872(m,64,8610452,b+48)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
I:bC= *_i32(a,uint32(e)+4)
bD= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(b+100))=l1
*_i32(a,uint32(b+96))=bD
if J!=0{goto J
}
ak=8407349
K: *_i32(a,uint32(b)+92)=ak
*_i32(a,uint32(b)+88)=l1
*_i32(a,uint32(b)+84)=bC
if K!=0{goto L
}
al=8407349
M: *_i32(a,uint32(b)+80)=al
Fn13872(m,64,9200404,b+80)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
N:bz= *_i32(a,uint32(e)+4)
bA= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(b+132))=l1
*_i32(a,uint32(b+128))=bA
if H!=0{goto O
}
ai=9607138
P: *_i32(a,uint32(b)+124)=ai
*_i32(a,uint32(b)+120)=l1
*_i32(a,uint32(b)+116)=bz
if G!=0{goto Q
}
aj=9607138
R: *_i32(a,uint32(b)+112)=aj
Fn13872(m,64,9199362,b+112)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
S:bw= *_i32(a,uint32(l0)+20)
bx= *_i32(a,uint32(bw)+4)
*_i32(a,uint32(b)+148)=l1
*_i32(a,uint32(b)+144)=bx
Fn13872(m,64,9199942,b+144)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
o:l=0
goto g
q:l=0
goto g
r:c= *_i32(a,uint32(l))
E= *_i32(a,uint32(l0)+4)
if E&12!=0{goto T
}
d=E
U:if d&32!=0{goto S
}
if d&4!=0{goto c
}
e= *_i32(a,uint32(l0)+20)
aA=int32(*_u8(a,uint32(e)+16))
if aA&1==0{goto V
}
W:F=16
G=d&F
n= *_i32(a,uint32(c)+4)
H=n&F
if G!=H{goto N
}
I=128
J=n&I
K=d&I
if base.B2i32(d&64==0)&base.B2i32(J!=K)!=0{goto I
}
L=n&7168
if L==0{goto i
}
if d&512==0{goto j
}
N= *_i32(a,uint32(l0)+36)
if N==0{goto j
}
aC= *_i32(a,uint32(N)+4)
if aC==0{goto i
}
j:t=d&7168
if d&3==1{goto X
}
O=2048
Y:if t!=0{goto Z
}
P=O
aa:if uint32(P)<uint32(L){goto B
}
i:if uint32(d&3)<uint32(n&7){goto w
}
if d&528==0{goto ab
}
ac:aY= *_i32(a,uint32(l0)+36)
if aY==0{goto ad
}
ae:Fn13365(m,l2,l0,c,0)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
Fn13365(m,l2,l0,c,1)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
af:a2=int32(*_u8(a,uint32(l0)+5))
if a2&2==0{goto d
}
x= *_i32(a,uint32(l0)+36)
if x==0{goto d
}
a3= *_i32(a,uint32(x)+4)
if a3==0{o=1
goto k
}
a4= *_i32(a,uint32(x))
if a4!=0{goto d
}
o=2
k:a5= *_i32(a,uint32(l0)+28)
if a5&33554431!=0{goto ag
}
be= *_i32(a,uint32(c)+28)
if be&33554431!=0{goto v
}
l:bf= *_i32(a,uint32(c)+20)
if bf!=l2{goto c
}
bg= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=bg& -268435457
goto c
T:ay= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=ay|8
az= *_i32(a,uint32(l0)+4)
d=az
goto U
V:aB= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(c)+32)=aB
goto W
X:O=1024
goto Y
Z:P=t
goto aa
ab:Q=0
aD= *_i32(a,uint32(l0)+36)
if aD!=0{f=Q
goto e
}
aE= *_i32(a,uint32(c)+36)
if aE==0{f=Q
goto e
}
aF= *_i32(a,uint32(c))
if aF!= -1{f=1
goto e
}
R= *_i32(a,uint32(l2)+24)
S=1
T=R+S
*_i32(a,uint32(l2)+24)=T
U=4
*_i32(a,uint32(c))=R<<(uint(U)%32)+32
V=T<<(uint(U)%32)
W= *_i32(a,uint32(l2)+32)
aG=int32(*_u8(a,uint32(l2)))
if aG==S{goto ah
}
aJ=Fn11463(m,W,V)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
u=aJ
ai: *_i32(a,uint32(l2)+32)=u
aL= *_i32(a,uint32(c))
*_i64(a,uint32(u+(aL-32)&-16)+8)=4294967296
f=1
e:aM= *_i32(a,uint32(l2)+32)
aN= *_i32(a,uint32(l0))
X=aN-32
v=aM+X&-16
aO=int32(*_u8(a,uint32(v)+9))
if aO==0{goto m
}
Y= *_i32(a,uint32(v))
aP= *_i32(a,uint32(Y))
Z=aP-1
*_i32(a,uint32(Y))=Z
if Z!=0{goto m
}
aQ= *_i32(a,uint32(v))
Fn13802(m,aQ)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
m:w=int32(uint32(X)>>4)
aa= *_i32(a,uint32(c))
if aa!= -1{goto aj
}
aU= *_i32(a,uint32(l2)+32)
aV= *_i32(a,uint32(c)+28)
*_i32(a,uint32(aU+w<<4)+8)=base.B2i32(aV&33554431==0)
if f!=0{goto n
}
ak:aW= *_i32(a,uint32(l0))
*_i32(a,uint32(c))=aW
n:aX= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=aX& -513
goto ac
ah:aH=Fn11469(m,W,V)
a=m.M
aI=m.ExcPending
if aI==0{u=aH
goto ai
}
a:return
aj:if f==0{ab= *_i32(a,uint32(l2)+32)
ac=ab+w<<4
ad=(aa-32)& -16
ae=ab+ad
bQ= *_i64(a,uint32(ae)+8)
*_i64(a,uint32(ac)+8)=bQ
bR= *_i64(a,uint32(ae))
*_i64(a,uint32(ac))=bR
aT= *_i32(a,uint32(l2)+32)
*_i32(a,uint32(aT+ad)+8)=0
goto ak
}
aS= *_i32(a,uint32(l2)+32)
*_i32(a,uint32(aS+w<<4)+8)=0
goto n
ad:aZ= *_i32(a,uint32(c)+36)
if aZ==0{goto af
}
goto ae
d:o=0
goto k
ag:a6=Fn13366(m,l0,c,o,1,0)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if a6!= -1{goto l
}
a8=m.G0
g=a8-16
m.G0=g
a9=Fn13372(m,l2)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
h=Fn11451(m)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
*_i32(a,uint32(h)+8)=c
*_i32(a,uint32(h))=2
*_i32(a,uint32(h)+12)=o
*_i32(a,uint32(h)+4)=l0
*_i32(a,uint32(g)+8)=13
*_i32(a,uint32(g))=h
bc=Fn13301(m,a9,g)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
m.G0=g+16
goto l
t:bp= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=bp+1
goto u
O:ai=9607142
goto P
Q:aj=9607142
goto R
J:ak=8407486
goto K
L:al=8407486
goto M
C:am=8664871
goto D
E:an=9516117
goto F
G:ao=9516104
goto H
x:aq=9844351
goto y
z:ar=9114399
goto A
}
func Fn13397(m*base.Module,l0 int32,l1 int32){a:=m.M
var ar,b,y,as,z,at,au,c,A,av,B,aw,ax,d,C,ay int32
var D,az,aA,e,E,aB,F,aC,aD,f,G,aE,H,aF,aG,g int32
var I,aH,J,aI,aJ,h,K,aK,L,aL,aM,i,N,aN,O,aO int32
var aP,j,P,aQ,Q,aR,aS,k,R,aT,S,aU,aV,l,T,aW int32
var U,aX,aY,n,V,aZ,W,a0,a1,o,X,a2,Y,a3,a4,p int32
var Z,a5,aa,a6,a7,q,ab,a8,ac,a9,ba,r,ad,bb,ae,bc int32
var bd,s,af,be,ag,bf,bg,t,ah,bh,ai,bi,bj,u,aj,bk int32
var ak,bl,bm,v,al,bn,am,bo,bp,w,an,bq,ao,br,bs,x int32
var ap,bt,aq,bu int32
switch l0-4{case 0:goto c
case 1:goto d
case 2:goto e
case 3:goto f
case 4:goto g
case 5:goto h
case 6:goto i
default:case 8:goto j
case 11:goto k
case 12:goto l
case 13:goto m
case 44:goto n
case 45:goto o
case 46:goto p
case 47:goto q
case 48:goto r
case 49:goto s
case 50:goto t
case 51:goto u
case 52:goto v
case 53:goto w
case 54:goto x
}
a:return
x:bs=int32(*_u8(a,uint32(l1)+8))
if bs!=6{goto a
}
x= *_i32(a,uint32(l1))
ap= *_i32(a,uint32(x)+4)
if ap&64!=0{goto a
}
bt= *_i32(a,uint32(x))
aq=bt-1
*_i32(a,uint32(x))=aq
if aq!=0{goto a
}
if ap&128!=0{goto y
}
Fn11415(m,x)
a=m.M
bu=m.ExcPending
if bu!=0{goto b
}
goto a
w:bp=int32(*_u8(a,uint32(l1)+8))
if bp!=6{goto a
}
w= *_i32(a,uint32(l1))
an= *_i32(a,uint32(w)+4)
if an&64!=0{goto a
}
bq= *_i32(a,uint32(w))
ao=bq-1
*_i32(a,uint32(w))=ao
if ao!=0{goto a
}
if an&128!=0{goto z
}
Fn11415(m,w)
a=m.M
br=m.ExcPending
if br!=0{goto b
}
return
v:bm=int32(*_u8(a,uint32(l1)+8))
if bm!=6{goto a
}
v= *_i32(a,uint32(l1))
al= *_i32(a,uint32(v)+4)
if al&64!=0{goto a
}
bn= *_i32(a,uint32(v))
am=bn-1
*_i32(a,uint32(v))=am
if am!=0{goto a
}
if al&128!=0{goto A
}
Fn11415(m,v)
a=m.M
bo=m.ExcPending
if bo!=0{goto b
}
return
u:bj=int32(*_u8(a,uint32(l1)+8))
if bj!=6{goto a
}
u= *_i32(a,uint32(l1))
aj= *_i32(a,uint32(u)+4)
if aj&64!=0{goto a
}
bk= *_i32(a,uint32(u))
ak=bk-1
*_i32(a,uint32(u))=ak
if ak!=0{goto a
}
if aj&128!=0{goto B
}
Fn11415(m,u)
a=m.M
bl=m.ExcPending
if bl!=0{goto b
}
return
t:bg=int32(*_u8(a,uint32(l1)+8))
if bg!=6{goto a
}
t= *_i32(a,uint32(l1))
ah= *_i32(a,uint32(t)+4)
if ah&64!=0{goto a
}
bh= *_i32(a,uint32(t))
ai=bh-1
*_i32(a,uint32(t))=ai
if ai!=0{goto a
}
if ah&128!=0{goto C
}
Fn11415(m,t)
a=m.M
bi=m.ExcPending
if bi!=0{goto b
}
return
s:bd=int32(*_u8(a,uint32(l1)+8))
if bd!=6{goto a
}
s= *_i32(a,uint32(l1))
af= *_i32(a,uint32(s)+4)
if af&64!=0{goto a
}
be= *_i32(a,uint32(s))
ag=be-1
*_i32(a,uint32(s))=ag
if ag!=0{goto a
}
if af&128!=0{goto D
}
Fn11415(m,s)
a=m.M
bf=m.ExcPending
if bf!=0{goto b
}
return
r:ba=int32(*_u8(a,uint32(l1)+8))
if ba!=6{goto a
}
r= *_i32(a,uint32(l1))
ad= *_i32(a,uint32(r)+4)
if ad&64!=0{goto a
}
bb= *_i32(a,uint32(r))
ae=bb-1
*_i32(a,uint32(r))=ae
if ae!=0{goto a
}
if ad&128!=0{goto E
}
Fn11415(m,r)
a=m.M
bc=m.ExcPending
if bc!=0{goto b
}
return
q:a7=int32(*_u8(a,uint32(l1)+8))
if a7!=6{goto a
}
q= *_i32(a,uint32(l1))
ab= *_i32(a,uint32(q)+4)
if ab&64!=0{goto a
}
a8= *_i32(a,uint32(q))
ac=a8-1
*_i32(a,uint32(q))=ac
if ac!=0{goto a
}
if ab&128!=0{goto F
}
Fn11415(m,q)
a=m.M
a9=m.ExcPending
if a9!=0{goto b
}
return
p:a4=int32(*_u8(a,uint32(l1)+8))
if a4!=6{goto a
}
p= *_i32(a,uint32(l1))
Z= *_i32(a,uint32(p)+4)
if Z&64!=0{goto a
}
a5= *_i32(a,uint32(p))
aa=a5-1
*_i32(a,uint32(p))=aa
if aa!=0{goto a
}
if Z&128!=0{goto G
}
Fn11415(m,p)
a=m.M
a6=m.ExcPending
if a6!=0{goto b
}
return
o:a1=int32(*_u8(a,uint32(l1)+8))
if a1!=6{goto a
}
o= *_i32(a,uint32(l1))
X= *_i32(a,uint32(o)+4)
if X&64!=0{goto a
}
a2= *_i32(a,uint32(o))
Y=a2-1
*_i32(a,uint32(o))=Y
if Y!=0{goto a
}
if X&128!=0{goto H
}
Fn11415(m,o)
a=m.M
a3=m.ExcPending
if a3!=0{goto b
}
return
n:aY=int32(*_u8(a,uint32(l1)+8))
if aY!=6{goto a
}
n= *_i32(a,uint32(l1))
V= *_i32(a,uint32(n)+4)
if V&64!=0{goto a
}
aZ= *_i32(a,uint32(n))
W=aZ-1
*_i32(a,uint32(n))=W
if W!=0{goto a
}
if V&128!=0{goto I
}
Fn11415(m,n)
a=m.M
a0=m.ExcPending
if a0!=0{goto b
}
return
m:aV=int32(*_u8(a,uint32(l1)+8))
if aV!=6{goto a
}
l= *_i32(a,uint32(l1))
T= *_i32(a,uint32(l)+4)
if T&64!=0{goto a
}
aW= *_i32(a,uint32(l))
U=aW-1
*_i32(a,uint32(l))=U
if U!=0{goto a
}
if T&128!=0{goto J
}
Fn11415(m,l)
a=m.M
aX=m.ExcPending
if aX!=0{goto b
}
return
l:aS=int32(*_u8(a,uint32(l1)+8))
if aS!=6{goto a
}
k= *_i32(a,uint32(l1))
R= *_i32(a,uint32(k)+4)
if R&64!=0{goto a
}
aT= *_i32(a,uint32(k))
S=aT-1
*_i32(a,uint32(k))=S
if S!=0{goto a
}
if R&128!=0{goto K
}
Fn11415(m,k)
a=m.M
aU=m.ExcPending
if aU!=0{goto b
}
return
k:aP=int32(*_u8(a,uint32(l1)+8))
if aP!=6{goto a
}
j= *_i32(a,uint32(l1))
P= *_i32(a,uint32(j)+4)
if P&64!=0{goto a
}
aQ= *_i32(a,uint32(j))
Q=aQ-1
*_i32(a,uint32(j))=Q
if Q!=0{goto a
}
if P&128!=0{goto L
}
Fn11415(m,j)
a=m.M
aR=m.ExcPending
if aR!=0{goto b
}
return
j:aM=int32(*_u8(a,uint32(l1)+8))
if aM!=6{goto a
}
i= *_i32(a,uint32(l1))
N= *_i32(a,uint32(i)+4)
if N&64!=0{goto a
}
aN= *_i32(a,uint32(i))
O=aN-1
*_i32(a,uint32(i))=O
if O!=0{goto a
}
if N&128!=0{goto M
}
Fn11415(m,i)
a=m.M
aO=m.ExcPending
if aO!=0{goto b
}
return
i:aJ=int32(*_u8(a,uint32(l1)+8))
if aJ!=6{goto a
}
h= *_i32(a,uint32(l1))
K= *_i32(a,uint32(h)+4)
if K&64!=0{goto a
}
aK= *_i32(a,uint32(h))
L=aK-1
*_i32(a,uint32(h))=L
if L!=0{goto a
}
if K&128!=0{goto N
}
Fn11415(m,h)
a=m.M
aL=m.ExcPending
if aL!=0{goto b
}
return
h:aG=int32(*_u8(a,uint32(l1)+8))
if aG!=6{goto a
}
g= *_i32(a,uint32(l1))
I= *_i32(a,uint32(g)+4)
if I&64!=0{goto a
}
aH= *_i32(a,uint32(g))
J=aH-1
*_i32(a,uint32(g))=J
if J!=0{goto a
}
if I&128!=0{goto O
}
Fn11415(m,g)
a=m.M
aI=m.ExcPending
if aI!=0{goto b
}
return
g:aD=int32(*_u8(a,uint32(l1)+8))
if aD!=6{goto a
}
f= *_i32(a,uint32(l1))
G= *_i32(a,uint32(f)+4)
if G&64!=0{goto a
}
aE= *_i32(a,uint32(f))
H=aE-1
*_i32(a,uint32(f))=H
if H!=0{goto a
}
if G&128!=0{goto P
}
Fn11415(m,f)
a=m.M
aF=m.ExcPending
if aF!=0{goto b
}
return
f:aA=int32(*_u8(a,uint32(l1)+8))
if aA!=6{goto a
}
e= *_i32(a,uint32(l1))
E= *_i32(a,uint32(e)+4)
if E&64!=0{goto a
}
aB= *_i32(a,uint32(e))
F=aB-1
*_i32(a,uint32(e))=F
if F!=0{goto a
}
if E&128!=0{goto Q
}
Fn11415(m,e)
a=m.M
aC=m.ExcPending
if aC!=0{goto b
}
return
e:ax=int32(*_u8(a,uint32(l1)+8))
if ax!=6{goto a
}
d= *_i32(a,uint32(l1))
C= *_i32(a,uint32(d)+4)
if C&64!=0{goto a
}
ay= *_i32(a,uint32(d))
D=ay-1
*_i32(a,uint32(d))=D
if D!=0{goto a
}
if C&128!=0{goto R
}
Fn11415(m,d)
a=m.M
az=m.ExcPending
if az!=0{goto b
}
return
d:au=int32(*_u8(a,uint32(l1)+8))
if au!=6{goto a
}
c= *_i32(a,uint32(l1))
A= *_i32(a,uint32(c)+4)
if A&64!=0{goto a
}
av= *_i32(a,uint32(c))
B=av-1
*_i32(a,uint32(c))=B
if B!=0{goto a
}
if A&128!=0{goto S
}
Fn11415(m,c)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
return
c:ar=int32(*_u8(a,uint32(l1)+8))
if ar!=6{goto a
}
b= *_i32(a,uint32(l1))
y= *_i32(a,uint32(b)+4)
if y&64!=0{goto a
}
as= *_i32(a,uint32(b))
z=as-1
*_i32(a,uint32(b))=z
if z!=0{goto a
}
if y&128!=0{goto T
}
Fn11415(m,b)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
return
T:Fn38023(m,b)
a=m.M
return
b:return
S:Fn38023(m,c)
a=m.M
return
R:Fn38023(m,d)
a=m.M
return
Q:Fn38023(m,e)
a=m.M
return
P:Fn38023(m,f)
a=m.M
return
O:Fn38023(m,g)
a=m.M
return
N:Fn38023(m,h)
a=m.M
return
M:Fn38023(m,i)
a=m.M
return
L:Fn38023(m,j)
a=m.M
return
K:Fn38023(m,k)
a=m.M
return
J:Fn38023(m,l)
a=m.M
return
I:Fn38023(m,n)
a=m.M
return
H:Fn38023(m,o)
a=m.M
return
G:Fn38023(m,p)
a=m.M
return
F:Fn38023(m,q)
a=m.M
return
E:Fn38023(m,r)
a=m.M
return
D:Fn38023(m,s)
a=m.M
return
C:Fn38023(m,t)
a=m.M
return
B:Fn38023(m,u)
a=m.M
return
A:Fn38023(m,v)
a=m.M
return
z:Fn38023(m,w)
a=m.M
return
y:Fn38023(m,x)
a=m.M
return
}
func Fn13728(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32,l12 int32)int32{a:=m.M
var F,a6,b,G,a7,H,a8,a9,I,ba,bb,bc,ak,J,K,L int32
var al,am,an,N,ao,O,ap,bd,aq,be,bf,bg,bh,bi,bj,P int32
var o,p,d,f,Q,R,S,ar,bk,bl,bm,bn,bo,bp,as,bq int32
var T,U,br,at,bs,bt,bu,bv,bw,bx,by,bz,au,bA,av,aw int32
var ax,bB,ay,bC,bD,bE,g,bF,V,az,aA,bG,aB,aC,bH,bI int32
var bJ,aD,c,bK,aE,bL,aF,bM,bN,bO,bP,bQ,q,bR,bS,bT int32
var bU,bV,bW,bX,bY,bZ,aG,b0,b1,b2,W,b3,b4,b5,h,r int32
var s,b6,X,aH,Y,Z,aI,aJ,b7,aa,aK,aL,ab,aM,ac,ad int32
var aN,aO,b8,ae,aP,k,aQ,b9,t,l,aR,u,ca,aS,aT,af int32
var i,cb,ag,cc,v,cd,aU,ce,aV,cf,cg,ch,ci,cj,ck,ah int32
var cl,cm,n,aW,ai,w,cn,co,cp,cq,cr,cs,ct,cu,cv,cw int32
var x,cx,y,cy,cz,cA,cB,cC,cD,cE,z,cF,cG,aX,cH,aY int32
var cI,A,cJ,cK,aZ,cL,cM,a0,a1,cN,cO,cP,cQ,cR,cS,cT int32
var cU,cV,cW,a2,cX,cY,cZ,c0,e,c1,c2,a3,c3,c4,c5,c6 int32
var c7,B,c8,c9,da,db,dc,dd,de,df,dg,dh,di,dj,dk,dl int32
var dm,C,dn,do,dp,dq,dr,ds,dt,du,a4,dv,dw,D,dx,dy int32
var dz,dA,dB,dC,E,dD,dE,a5,dF,dG,dH,dI,j,dJ,dK,dL int32
var dM,dN,dO,dP,aj int32
var dQ,dR int64
_,_=ca,cc
F=0
a6=m.G0
b=a6-32
m.G0=b
G= *_i32(a,uint32(l1)+8)
a7= *(*int32)(unsafe.Add(a,_consts[22]))
H= *_i32(a,uint32(a7)+316)
if G==H{goto r
}
I= *_i32(a,uint32(G)+16)
ba= *_i32(a,uint32(H)+16)
if I!=ba{goto s
}
ak=20
J=0
if I==J{O=J
goto i
}
K=G+ak
L=H+ak
al=I
t:am=int32(*_u8(a,uint32(K)))
an=int32(*_u8(a,uint32(L)))
if am==an{goto u
}
O=am-an
i:ap=Fn11660(m,128)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if O!=0{P=F
o=ap
goto j
}
aq=ap
v:be= *(*int32)(unsafe.Add(a,_consts[22]))
bf= *_i32(a,uint32(be)+316)
bg=Fn11649(m,bf)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
bi=Fn11664(m,aq,bg)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
P=1
o=bi
j:if l2!=0{goto w
}
ai=o
x:if l4!=0{goto y
}
x=ai
z:if l6==0{e=x
goto k
}
cx=int32(*_u8(a,uint32(l1)+5))
if cx&64!=0{goto A
}
if l10==0{e=x
goto k
}
cE= *(*int32)(unsafe.Add(a,_consts[22]))
z= *_i32(a,uint32(cE)+312)
cF=int32(*_u8(a,uint32(z)+4))
if cF&64==0{goto B
}
C:aX=Fn11649(m,z)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
aY=0
*_u16(a,uint32(aX)+2)=uint16(aY)
cI= *(*int32)(unsafe.Add(a,_consts[22]))
A= *_i32(a,uint32(cI)+324)
cJ=int32(*_u8(a,uint32(A)+4))
if cJ&64==aY{goto D
}
E:aZ=Fn11649(m,A)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
cM=0
*_u16(a,uint32(aZ)+2)=uint16(cM)
a0=516
a1=128
cN=Fn11660(m,a1)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
cP=Fn11653(m,a0,aX,cN)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
cR=Fn11650(m,base.I64_extend_i32_u(l7))
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
cT=Fn11662(m,a1,cP,cR)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
cV=Fn11653(m,a0,aZ,cT)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
a2=cV
F:cX=Fn11652(m,258,a2)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
cZ=Fn11664(m,x,cX)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
e=cZ
k:if P!=0{goto G
}
c7=int32(*_u8(a,uint32(l1)+6))
if c7&64!=0{goto H
}
dg=int32(*_u8(a,uint32(l0)+8))
if dg==8{goto I
}
if l8!=0{goto J
}
E= *_i32(a,uint32(l1)+8)
dD=int32(*_u8(a,uint32(E)+4))
if dD&64==0{goto K
}
L:a5=Fn11649(m,E)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
dG=0
*_u16(a,uint32(a5)+2)=uint16(dG)
dH=Fn11653(m,516,a5,e)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
j=dH
e:dJ=int32(*_u8(a,uint32(l9)+5))
if dJ&64!=0{goto M
}
dM=Fn11652(m,278,j)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
dO=Fn11664(m,l11,dM)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
aj=dO
l:m.G0=b+32
return aj
r:a8=Fn11660(m,128)
a=m.M
a9=m.ExcPending
if a9==0{aq=a8
goto v
}
a:return 0
s:bb=Fn11660(m,128)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
P=F
o=bb
goto j
u:N=1
ao=al-N
if ao!=0{K=K+N
L=L+N
al=ao
goto t
}
O=J
goto i
w:p=l3
d=0
f=o
Q=l5+12
R=24
S=F
N:ar=p+8
bk=int32(*_u8(a,uint32(ar)))
if bk==0{goto O
}
if 31<uint32(d){goto m
}
if int32(1)<<(uint(d)%32)&l12==0{goto m
}
dQ= *_i64(a,uint32(p))
*_i64(a,uint32(b)+16)=dQ
bz= *_i32(a,uint32(ar))
*_i32(a,uint32(b)+24)=bz
au= *_i32(a,uint32(l1)+20)
if uint32(au)<=uint32(d){goto P
}
av=d
Q:aw= *_i32(a,uint32(l1)+28)
if aw==0{goto f
}
ax=aw+av*20
bB= *_i32(a,uint32(ax)+8)
if bB&33554431==0{goto f
}
ay=ax+4
bC=Fn12060(m,ay,b+16,1,0)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
if bC!=0{goto f
}
bE= *_i32(a,uint32(l1)+12)
dR= *_i64(a,uint32(ay))
*_i64(a,uint32(b)+8)=dR
g=Fn11832(m,b+8,bE)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
V=b+16
az=int32(*_u8(a,uint32(V)+8))
if az==10{goto R
}
aB=V
aC=az
S:switch aC&255-2{case 0:goto T
case 1:goto U
case 2:goto V
case 3:goto W
case 4:goto X
case 5:goto Y
case 6:goto Z
case 7:goto aa
case 8,9,13,15:goto ab
case 10:goto ac
case 11:goto ad
case 12:goto ae
case 14:goto af
case 16:goto ag
case 17:goto ah
default:aD=8793884
}
ai:c=aD
b: *_i32(a,uint32(b)+4)=c
*_i32(a,uint32(b))=g+20
Fn11515(m,l1,d+1,8754513,b)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
aE= *_i32(a,uint32(g)+4)
if aE&64!=0{goto c
}
bL= *_i32(a,uint32(g))
aF=bL-1
*_i32(a,uint32(g))=aF
if aF!=0{goto c
}
if aE&128!=0{goto aj
}
Fn11415(m,g)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
c:Fn11670(m,f)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
aG=0
Fn11670(m,aG)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
aj=aG
goto l
ak:ai=n
goto x
g:aW=d+1
if l2!=aW{p=p+16
d=aW
f=n
Q=Q+4
R=R+28
S=S+20
goto N
}
goto ak
h:b1=int32(*_u8(a,uint32(b)+24))
if b1==11{goto al
}
cj=Fn11648(m,b+16)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
ah=cj
n:cl=Fn11664(m,f,ah)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
n=cl
goto g
O:bl= *_i32(a,uint32(l1)+24)
if uint32(d)<uint32(bl){goto am
}
bo=int32(*_u8(a,uint32(l1)))
if bo==2{goto an
}
bt=int32(*_u8(a,uint32(l1)+7))
if bt&4!=0{goto o
}
bu= *_i32(a,uint32(l1)+28)
bv=Fn11646(m,b+16,bu+S)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
if bv==0{goto h
}
o:bx= *(*int32)(unsafe.Add(a,_consts[32]))
Fn11513(m,bx,l1,d+1,8707969)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
goto c
am:bm= *(*int32)(unsafe.Add(a,_consts[32]))
Fn11513(m,bm,l1,d+1,9047097)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
goto c
an:bp= *_i32(a,uint32(l1)+68)
as=bp+R
bq=int32(*_u8(a,uint32(as)))
if bq!=64{goto o
}
T= *_i32(a,uint32(as-16))
U= *_i32(a,uint32(T))
br= *_i32(a,uint32(T)+4)
at= *_i32(a,uint32(T)+8)
*_i32(a,uint32(b)+24)=at
*_i32(a,uint32(b)+20)=br
*_i32(a,uint32(b)+16)=U
if at&65280==0{goto h
}
bs= *_i32(a,uint32(U))
*_i32(a,uint32(U))=bs+1
goto h
m:q= *_i32(a,uint32(Q))
bR=int32(*_u8(a,uint32(q)+4))
if bR&64==0{goto ao
}
ap:bT=Fn11649(m,q)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
bV=Fn11652(m,256,bT)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
bX=Fn11664(m,f,bV)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
n=bX
goto g
f:bN=Fn11648(m,b+16)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
bP=Fn11664(m,f,bN)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
n=bP
goto g
P:bA=int32(*_u8(a,uint32(l1)+5))
if bA&64==0{goto f
}
av=au
goto Q
ag:aD=8787396
goto ai
U:c=8879606
goto b
T:c=8905609
goto b
ab:base.Wasm_trap_unreachable()
for{}
ah:c=8524527
goto b
af:c=9023364
goto b
ae:c=9017202
goto b
Y:c=8423666
goto b
ad:c=8952703
goto b
ac:c=8952984
goto b
aa:c=8987399
goto b
X:c=8850815
goto b
W:c=8524692
goto b
V:c=8482294
goto b
Z:bH= *_i32(a,uint32(aB))
bI= *_i32(a,uint32(bH)+16)
bJ= *_i32(a,uint32(bI)+4)
c=bJ+20
goto b
R:aA= *_i32(a,uint32(V))
bG=int32(*_u8(a,uint32(aA)+16))
aB=aA+8
aC=bG
goto S
aj:Fn38023(m,g)
a=m.M
goto c
ao:bS= *_i32(a,uint32(q))
*_i32(a,uint32(q))=bS+1
goto ap
al:b2= *_i32(a,uint32(b)+16)
W=b2+8
b3=m.G0
b4=m.G4
if b3-b4<65536{goto aq
}
b5=m.G0
m.G0=b5-32
h=W
r=0
ar:s=int32(*_u16(a,uint32(h)))
if s!=3{goto as
}
b6= *_i32(a,uint32(h)+16)
h=b6
r=r+24
goto ar
p:cd=int32(*_u8(a,uint32(b)+25))
if cd==0{ah=v
goto n
}
aU= *_i32(a,uint32(b)+16)
ce= *_i32(a,uint32(aU))
aV=ce-1
*_i32(a,uint32(aU))=aV
if aV!=0{ah=v
goto n
}
cf= *_i32(a,uint32(b)+16)
Fn13802(m,cf)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
ch=Fn11664(m,f,v)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
n=ch
goto g
at:t=(aQ+7)& -8
l= *(*int32)(unsafe.Add(a,_consts[33]))
aR= *_i32(a,uint32(l)+4)
u= *_i32(a,uint32(l))
if uint32(t)<=uint32(aR-u){goto au
}
aS=t+16
aT=aR-l
if uint32(aT)<uint32(aS){goto av
}
af=aT
aw:i=Fn11462(m,af)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
*_i32(a,uint32(i)+8)=l
*(*int32)(unsafe.Add(a,_consts[33]))=i
*_i32(a,uint32(i)+4)=i+af
ag=i+16
*_i32(a,uint32(i))=ag+t
cc=Fn11669(m,W,ag)
a=m.M
v=ag
goto p
aq:base.Wasm_trap_unreachable()
for{}
q:b9=m.G0
m.G0=b9+32
goto at
d:aQ=k+r
goto q
ax:k=12
goto d
ay:aQ=r+24
goto q
az:if s&128!=0{goto aA
}
aL=8
ab=int32(uint32(s)>>(uint(aL)%32))
aM=ab<<2+aL
if ab==0{k=aM
goto d
}
ac=h+8
ad=aM
aN=ab
aB:aO= *_i32(a,uint32(ac))
if aO!=0{goto aC
}
ae=ad
aD:aP=aN-1
if aP!=0{ac=ac+4
ad=ae
aN=aP
goto aB
}
k=ae
goto d
as:switch s+ -64{case 0,1:goto ay
case 2:goto ax
default:}
goto az
aA:X= *_i32(a,uint32(h)+8)
aH=X<<2+12
if X==0{k=aH
goto d
}
Y=h+12
Z=aH
aI=X
aE:aJ= *_i32(a,uint32(Y))
if aJ!=0{goto aF
}
aa=Z
aG:aK=aI-1
if aK!=0{Y=Y+4
Z=aa
aI=aK
goto aE
}
k=aa
goto d
aF:b7=Fn11668(m,aJ)
a=m.M
aa=b7+Z
goto aG
aC:b8=Fn11668(m,aO)
a=m.M
ae=b8+ad
goto aD
au: *_i32(a,uint32(l))=u+t
ca=Fn11669(m,W,u)
a=m.M
v=u
goto p
av:af=aS
goto aw
y:w= *_i32(a,uint32(l5)+4)
cn=int32(*_u8(a,uint32(w)+4))
if cn&64==0{goto aH
}
aI:cp=Fn11649(m,w)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
cr=Fn11652(m,256,cp)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
ct=Fn11652(m,258,cr)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
cv=Fn11664(m,ai,ct)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
x=cv
goto z
aH:co= *_i32(a,uint32(w))
*_i32(a,uint32(w))=co+1
goto aI
A:y= *_i32(a,uint32(l5))
cy=int32(*_u8(a,uint32(y)+4))
if cy&64==0{goto aJ
}
aK:cA=Fn11649(m,y)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
cC=Fn11652(m,256,cA)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
a2=cC
goto F
aJ:cz= *_i32(a,uint32(y))
*_i32(a,uint32(y))=cz+1
goto aK
B:cG= *_i32(a,uint32(z))
*_i32(a,uint32(z))=cG+1
goto C
D:cK= *_i32(a,uint32(A))
*_i32(a,uint32(A))=cK+1
goto E
G:c1= *(*int32)(unsafe.Add(a,_consts[22]))
c2= *_i32(a,uint32(c1)+320)
a3=Fn11649(m,c2)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
c4=0
*_u16(a,uint32(a3)+2)=uint16(c4)
c5=Fn11653(m,516,a3,e)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
j=c5
goto e
H:B= *_i32(a,uint32(l5)+8)
c8=int32(*_u8(a,uint32(B)+4))
if c8&64==0{goto aL
}
aM:da=Fn11649(m,B)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
dc=Fn11652(m,256,da)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
de=Fn11653(m,516,dc,e)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
j=de
goto e
aL:c9= *_i32(a,uint32(B))
*_i32(a,uint32(B))=c9+1
goto aM
I:dh= *(*int32)(unsafe.Add(a,_consts[22]))
di= *_i32(a,uint32(dh)+88)
dj=Fn11649(m,di)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
dl=Fn11652(m,256,dj)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
C= *_i32(a,uint32(l1)+8)
dn=int32(*_u8(a,uint32(C)+4))
if dn&64==0{goto aN
}
aO:dp=Fn11649(m,C)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
dr=Fn11656(m,768,dl,dp,e)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
j=dr
goto e
aN:do= *_i32(a,uint32(C))
*_i32(a,uint32(C))=do+1
goto aO
J:dt= *(*int32)(unsafe.Add(a,_consts[22]))
du= *_i32(a,uint32(dt)+84)
a4=Fn11649(m,du)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
dw=1
*_u16(a,uint32(a4)+2)=uint16(dw)
D= *_i32(a,uint32(l1)+8)
dx=int32(*_u8(a,uint32(D)+4))
if dx&64==0{goto aP
}
aQ:dz=Fn11649(m,D)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
dB=Fn11656(m,770,a4,dz,e)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
j=dB
goto e
aP:dy= *_i32(a,uint32(D))
*_i32(a,uint32(D))=dy+1
goto aQ
K:dE= *_i32(a,uint32(E))
*_i32(a,uint32(E))=dE+1
goto L
M:dK=Fn11664(m,l11,j)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
aj=dK
goto l
}
func Fn14855(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var cA,n,aX,aY,b,o,e,g,aw,af,cB,aZ,ag,a0,ax,O int32
var a1,a2,a3,a4,a5,c,u,d,ah,v,cC,ai,cD,a6,cE,k int32
var P,ay,a7,aj,a8,a9,ba,w,bb,bc,bd,be,bf,Q,x,cF int32
var cG,bg,az,y,cH,cI,bh,p,ak,bi,bj,bk,bl,bm,z,bn int32
var bo,bp,bq,br,R,A,cJ,cK,bs,aA,B,cL,cM,bt,aB,bu int32
var cN,cO,cP,C,bv,S,bw,al,cQ,aC,aD,T,am,aE,cR,cS int32
var bx,by,bz,aF,aG,j,an,ao,ap,aH,q,r,aq,D,U,bA int32
var bB,bC,bD,bE,bF,E,V,bG,bH,bI,bJ,F,aI,bK,aJ,aK int32
var bL,cT,aL,bM,bN,bO,bP,bQ,h,i,cU,bR,cV,bS,cW,bT int32
var cX,bU,cY,bV,cZ,bW,c0,bX,c1,bY,bZ,c2,aM,c3,c4,c5 int32
var s,b0,c6,b1,ar,c7,f,aN,b2,aO,W,aP,as,aQ,X,c8 int32
var b3,aR,c9,da,b4,l,Y,aS,b5,at,b6,b7,b8,G,b9,ca int32
var cb,cc,cd,Z,H,db,dc,ce,aT,I,dd,de,cf,t,au,cg int32
var ch,ci,cj,ck,J,cl,cm,cn,co,cp,aa,K,df,dg,cq,aU int32
var L,dh,di,cr,aV,aW,cs,dj,N,ct,dk,cu,dl,cv,av,ab int32
var ac,ad,ae,cw,cx,cy,cz int32
var dm,dn,do,dp,dq,dr,ds,dt,du,dv,dw,dx,dy,dz,dA,dB int64
_,_,_=cC,cQ,c8
cA=m.G0
n=cA-16
m.G0=n
aX= *_i32(a,uint32(l2)+4)
aY= *_i32(a,uint32(l2))
*_i32(a,uint32(l0)+220)=0
b=l3+l4
o= *_i32(a,uint32(l0)+4)
e= *_i32(a,uint32(l0)+12)
g=o+e
aw= *_i32(a,uint32(l0)+180)
af= *_i32(a,uint32(aw)+4)
cB= *_i32(a,uint32(aw)+12)
aZ=af+cB
ag= *_i32(a,uint32(aw))
a0=base.B2i32(l3-g==aZ-ag)
if a0<l4-8{goto u
}
cw=l3
cx=aY
cy=aX
v: *_i32(a,uint32(l2)+4)=cy
*_i32(a,uint32(l2))=cx
m.G0=n+16
return b-cw
u:ax=b-8
O=b-32
a1=af-ag+e
a2=af-a1
a3=4
a4= *_i32(a,uint32(l0)+200)
if uint32(a4)<=uint32(a3){goto w
}
a5=a4
x:c=l3
u=aY
d=l3+a0
ah=aX
y:v=d-(u+o)+1
if 4294967292<uint32(v-e){goto e
}
cC=base.B2i32(uint32(v)<uint32(e))
if uint32(v)<uint32(e){goto z
}
ai=v+o
A:cD= *_i32(a,uint32(ai))
a6=d+1
cE= *_i32(a,uint32(a6))
if cD!=cE{goto e
}
k=d+5
P=ai+4
if uint32(v)<uint32(e){goto B
}
ay=b
C:a7=k+(ay-P)
if uint32(a7)<uint32(b){goto D
}
aj=b
E:a8=aj-3
if uint32(k)<uint32(a8){goto F
}
Q=P
x=k
G:if uint32(aj-1)<=uint32(x){az=Q
y=x
goto f
}
cF=int32(*_u16(a,uint32(Q)))
cG=int32(*_u16(a,uint32(x)))
if cF!=cG{az=Q
y=x
goto f
}
bg=2
az=Q+bg
y=x+bg
f:if uint32(y)<uint32(aj){goto H
}
bh=y
I:p=bh-k
g:if ay==p+P{goto J
}
bu=p
K:j=a6
an=u
ao=ah
ap=bu+4
aH=1
h:q=j-c
r= *_i32(a,uint32(l1)+12)
if uint32(j)<=uint32(O){goto L
}
if uint32(c)<=uint32(O){goto M
}
F=c
aI=r
N:if uint32(j)<=uint32(F){goto a
}
bK=(j-F)&7
if bK==0{goto O
}
aJ=aI
aK=F
bL=bK
P:cT=int32(*_u8(a,uint32(aK)))
*_u8(a,uint32(aJ))=uint8(cT)
aL=1
bM=aJ+aL
bN=aK+aL
bO=bL-aL
if bO!=0{aJ=bM
aK=bN
bL=bO
goto P
}
bP=bM
bQ=bN
Q:if 4294967288<uint32(F-j){goto a
}
h=bP
i=bQ
R:cU=int32(*_u8(a,uint32(i)))
*_u8(a,uint32(h))=uint8(cU)
bR=1
cV=int32(*_u8(a,uint32(i+bR)))
*_u8(a,uint32(h+bR))=uint8(cV)
bS=2
cW=int32(*_u8(a,uint32(i+bS)))
*_u8(a,uint32(h+bS))=uint8(cW)
bT=3
cX=int32(*_u8(a,uint32(i+bT)))
*_u8(a,uint32(h+bT))=uint8(cX)
bU=4
cY=int32(*_u8(a,uint32(i+bU)))
*_u8(a,uint32(h+bU))=uint8(cY)
bV=5
cZ=int32(*_u8(a,uint32(i+bV)))
*_u8(a,uint32(h+bV))=uint8(cZ)
bW=6
c0=int32(*_u8(a,uint32(i+bW)))
*_u8(a,uint32(h+bW))=uint8(c0)
bX=7
c1=int32(*_u8(a,uint32(i+bX)))
*_u8(a,uint32(h+bX))=uint8(c1)
bY=8
bZ=i+bY
if bZ!=j{h=h+bY
i=bZ
goto R
}
a:c2= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=c2+q
aM= *_i32(a,uint32(l1)+4)
if uint32(q)<65536{s=aM
goto i
}
*_i32(a,uint32(l1)+36)=1
c3= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(aM-c3)>>3
s=aM
i: *_i32(a,uint32(s))=aH
*_u16(a,uint32(s)+4)=uint16(q)
b0=ap-3
if 65536<=uint32(b0){goto S
}
T: *_u16(a,uint32(s)+6)=uint16(b0)
b1=s+8
*_i32(a,uint32(l1)+4)=b1
ar=j+ap
c7= *_i32(a,uint32(l0)+220)
if c7!=0{goto U
}
V:if uint32(ax)<uint32(ar){goto W
}
aN=ar
aO=b1
aP=ao
aQ=an
f=aN
b2=aO
W=aP
as=aQ
X:X=f-(W+o)
if 4294967292<uint32(X-e){goto j
}
c8=base.B2i32(uint32(X)<uint32(e))
if uint32(X)<uint32(e){goto Y
}
b3=o
Z:aR=b3+X
c9= *_i32(a,uint32(aR))
da= *_i32(a,uint32(f))
if c9!=da{goto j
}
b4=4
l=f+b4
Y=aR+b4
if uint32(X)<uint32(e){goto aa
}
aS=b
ab:b5=l+(aS-Y)
if uint32(b5)<uint32(b){goto ac
}
at=b
ad:b6=at-3
if uint32(l)<uint32(b6){goto ae
}
Z=Y
H=l
af:if uint32(at-1)<=uint32(H){aT=Z
I=H
goto k
}
db=int32(*_u16(a,uint32(Z)))
dc=int32(*_u16(a,uint32(H)))
if db!=dc{aT=Z
I=H
goto k
}
ce=2
aT=Z+ce
I=H+ce
k:if uint32(I)<uint32(at){goto ag
}
cf=I
ah:t=cf-l
l:if aS==t+Y{goto ai
}
aW=t
aj:if uint32(f)<=uint32(O){goto ak
}
N=b2
al:ct=1
*_i32(a,uint32(N))=ct
dk=0
*_u16(a,uint32(N)+4)=uint16(dk)
cu=aW+ct
if 65536<=uint32(cu){goto am
}
an: *_u16(a,uint32(N)+6)=uint16(cu)
cv=N+8
*_i32(a,uint32(l1)+4)=cv
av=f+aW+4
if uint32(av)<=uint32(ax){aN=av
aO=cv
aP=as
aQ=W
f=aN
b2=aO
W=aP
as=aQ
goto X
}
ab=av
ac=W
ad=av
ae=as
b:if uint32(ad)<uint32(ax){c=ab
u=ac
d=ad
ah=ae
goto y
}
cw=ab
cx=ac
cy=ae
goto v
w:a5=a3
goto x
e: *_i32(a,uint32(n)+12)=999999999
switch a5-4{case 0:goto ao
case 1:goto ap
default:}
cP=Fn14858(m,l0,d,b,n+12)
a=m.M
C=cP
m:if uint32(C)<=3{goto aq
}
S= *_i32(a,uint32(n)+12)
if uint32(S)<4{goto ar
}
if uint32(d)<=uint32(c){goto n
}
bw=d-(o+S)
al=bw+3
cQ=base.B2i32(uint32(al)<uint32(e))
if uint32(al)<uint32(e){goto as
}
aC=o
at:if uint32(al)<uint32(e){goto au
}
aD=g
av:if uint32(aC+al)<=uint32(aD){goto n
}
T=d-1
am=bw+aC+2
aE=C
aw:cR=int32(*_u8(a,uint32(T)))
cS=int32(*_u8(a,uint32(am)))
if cR!=cS{goto ax
}
bx=1
by=T-bx
bz=aE+bx
if uint32(c)<uint32(T){goto ay
}
az:aF=bz
aG=by+1
o:j=aG
an=S-3
ao=u
ap=aF
aH=S
goto h
z:ai=af+(v-a1)
goto A
B:ay=ag
goto C
aA:p=int32(uint32(base.I32_ctz(a9^ba))>>3)
goto g
D:aj=a7
goto E
F:a9= *_i32(a,uint32(P))
ba= *_i32(a,uint32(k))
if a9!=ba{goto aA
}
w=0
aB:bb=w+(d+9)
if uint32(a8)<=uint32(bb){goto aC
}
bc=w+4
bd= *_i32(a,uint32(w+(ai+8)))
be= *_i32(a,uint32(bb))
if bd==be{w=bc
goto aB
}
p=int32(uint32(base.I32_ctz(be^bd))>>3)+bc
goto g
aC:bf=4
Q=P+w+bf
x=k+w+bf
goto G
H:cH=int32(*_u8(a,uint32(az)))
cI=int32(*_u8(a,uint32(y)))
bh=y+base.B2i32(cH==cI)
goto I
J:ak=k+p
bi=b-3
if uint32(bi)<=uint32(ak){goto aD
}
bj= *_i32(a,uint32(g))
bk= *_i32(a,uint32(ak))
if bj!=bk{goto aE
}
bl=4
bm=k+p
z=0
aF:bn=bm+bl+z
if uint32(bi)<=uint32(bn){goto aG
}
bo=z+4
bp= *_i32(a,uint32(z+(g+bl)))
bq= *_i32(a,uint32(bn))
if bp==bq{z=bo
goto aF
}
aB=int32(uint32(base.I32_ctz(bp^bq))>>3)+bo
p:bu=aB+p
goto K
aE:aB=int32(uint32(base.I32_ctz(bj^bk))>>3)
goto p
c:if uint32(B)<uint32(b){goto aH
}
bt=B
aI:aB=bt-ak
goto p
q:if uint32(b-1)<=uint32(A){aA=R
B=A
goto c
}
cJ=int32(*_u16(a,uint32(R)))
cK=int32(*_u16(a,uint32(A)))
if cJ!=cK{aA=R
B=A
goto c
}
bs=2
aA=R+bs
B=A+bs
goto c
aD:R=g
A=ak
goto q
aG:br=4
R=g+z+br
A=bm+z+br
goto q
aH:cL=int32(*_u8(a,uint32(aA)))
cM=int32(*_u8(a,uint32(B)))
bt=B+base.B2i32(cL==cM)
goto aI
ap:cO=Fn14857(m,l0,d,b,n+12)
a=m.M
C=cO
goto m
ao:cN=Fn14856(m,l0,d,b,n+12)
a=m.M
C=cN
goto m
aq:bv=d-c
*_i32(a,uint32(l0)+220)=base.B2i32(2047<uint32(bv))
ab=c
ac=u
ad=d+int32(uint32(bv)>>8)+1
ae=ah
goto b
ar:j=d
an=u
ao=ah
ap=C
aH=S
goto h
n:aF=C
aG=d
goto o
as:aC=a2
goto at
au:aD=aZ
goto av
ax:aF=aE
aG=T+1
goto o
ay:if uint32(aD)<uint32(am){T=by
am=am-1
aE=bz
goto aw
}
goto az
r:c4= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=c4+q
c5= *_i32(a,uint32(l1)+4)
s=c5
goto i
L:dm= *_i64(a,uint32(c))
dn= *_i64(a,uint32(c)+8)
*_i64(a,uint32(r)+8)=dn
*_i64(a,uint32(r))=dm
if uint32(q)<17{goto r
}
do= *_i64(a,uint32(c)+16)
aq= *_i32(a,uint32(l1)+12)
dp= *_i64(a,uint32(c)+24)
*_i64(a,uint32(aq)+24)=dp
*_i64(a,uint32(aq)+16)=do
if uint32(q)<33{goto r
}
D=aq+32
U=c+48
aJ:bA=16
bB=U-bA
dq= *_i64(a,uint32(bB))
dr= *_i64(a,uint32(bB)+8)
*_i64(a,uint32(D)+8)=dr
*_i64(a,uint32(D))=dq
ds= *_i64(a,uint32(U))
dt= *_i64(a,uint32(U)+8)
*_i64(a,uint32(D+24))=dt
*_i64(a,uint32(D+bA))=ds
bC=32
bD=D+bC
if uint32(bD)<uint32(aq+q){D=bD
U=U+bC
goto aJ
}
goto a
M:du= *_i64(a,uint32(c))
dv= *_i64(a,uint32(c)+8)
*_i64(a,uint32(r)+8)=dv
*_i64(a,uint32(r))=du
bE=O-c
bF=r+bE
if 17<=uint32(bE){goto aK
}
aL:F=O
aI=bF
goto N
aK:E=r+16
V=c+32
aM:bG=16
bH=V-bG
dw= *_i64(a,uint32(bH))
dx= *_i64(a,uint32(bH)+8)
*_i64(a,uint32(E)+8)=dx
*_i64(a,uint32(E))=dw
dy= *_i64(a,uint32(V))
dz= *_i64(a,uint32(V)+8)
*_i64(a,uint32(E+24))=dz
*_i64(a,uint32(E+bG))=dy
bI=32
bJ=E+bI
if uint32(bJ)<uint32(bF){E=bJ
V=V+bI
goto aM
}
goto aL
O:bP=aI
bQ=F
goto Q
S: *_i32(a,uint32(l1)+36)=2
c6= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(s-c6)>>3
goto T
U: *_i32(a,uint32(l0)+220)=0
goto V
W:ab=ar
ac=an
ad=ar
ae=ao
goto b
aN:ab=f
ac=as
ad=f
ae=W
goto b
j:goto aN
Y:b3=a2
goto Z
aa:aS=ag
goto ab
aO:t=int32(uint32(base.I32_ctz(b7^b8))>>3)
goto l
ac:at=b5
goto ad
ae:b7= *_i32(a,uint32(Y))
b8= *_i32(a,uint32(l))
if b7!=b8{goto aO
}
cz=8
G=0
aP:b9=G+(f+cz)
if uint32(b6)<=uint32(b9){goto aQ
}
ca=G+4
cb= *_i32(a,uint32(G+(aR+cz)))
cc= *_i32(a,uint32(b9))
if cb==cc{G=ca
goto aP
}
t=int32(uint32(base.I32_ctz(cc^cb))>>3)+ca
goto l
aQ:cd=4
Z=Y+G+cd
H=l+G+cd
goto af
ag:dd=int32(*_u8(a,uint32(aT)))
de=int32(*_u8(a,uint32(I)))
cf=I+base.B2i32(dd==de)
goto ah
ai:au=l+t
cg=b-3
if uint32(cg)<=uint32(au){goto aR
}
ch= *_i32(a,uint32(g))
ci= *_i32(a,uint32(au))
if ch!=ci{goto aS
}
cj=4
ck=l+t
J=0
aT:cl=ck+cj+J
if uint32(cg)<=uint32(cl){goto aU
}
cm=J+4
cn= *_i32(a,uint32(J+(g+cj)))
co= *_i32(a,uint32(cl))
if cn==co{J=cm
goto aT
}
aV=int32(uint32(base.I32_ctz(cn^co))>>3)+cm
s:aW=aV+t
goto aj
aS:aV=int32(uint32(base.I32_ctz(ch^ci))>>3)
goto s
d:if uint32(L)<uint32(b){goto aV
}
cr=L
aW:aV=cr-au
goto s
t:if uint32(b-1)<=uint32(K){aU=aa
L=K
goto d
}
df=int32(*_u16(a,uint32(aa)))
dg=int32(*_u16(a,uint32(K)))
if df!=dg{aU=aa
L=K
goto d
}
cq=2
aU=aa+cq
L=K+cq
goto d
aR:aa=g
K=au
goto t
aU:cp=4
aa=g+J+cp
K=ck+J+cp
goto t
aV:dh=int32(*_u8(a,uint32(aU)))
di=int32(*_u8(a,uint32(L)))
cr=L+base.B2i32(dh==di)
goto aW
ak:dA= *_i64(a,uint32(f))
cs= *_i32(a,uint32(l1)+12)
dB= *_i64(a,uint32(f)+8)
*_i64(a,uint32(cs)+8)=dB
*_i64(a,uint32(cs))=dA
dj= *_i32(a,uint32(l1)+4)
N=dj
goto al
am: *_i32(a,uint32(l1)+36)=2
dl= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(N-dl)>>3
goto an
}
func Fn14918(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var av,b2,F,d,b,b3,W,b4,X,aw,ax,Y,G,H,b5,I int32
var t,J,ay,az,aA,b6,b7,aB,Z,aC,b8,aD,aE,aa,aF,aG int32
var b9,ca,ab,ac,j,aH,aI,aJ,aK,aL,aM,ad,cb,cc,K,aN int32
var cd,aO,aP,L,ae,af,ce,cf,u,aQ,aR,cg,ch,aS,ag,aT int32
var ci,aU,aV,ah,aW,aX,aY,cj,ck,cl,v,cm,aZ,f,N,a0 int32
var a1,w,O,cn,a2,e,P,a3,a4,co,a5,a6,cp,a7,cq,a8 int32
var a9,ba,bb,bc,bd,be,bf,bg,ai,x,bh,bi,bj,aj,Q,y int32
var bk,bl,bm,ak,bn,bo,R,bp,al,c,bq,am,g,z,an,br int32
var cr,cs,bs,bt,S,bu,ao,bv,bw,bx,ap,ct,cu,A,by,T int32
var bz,bA,bB,k,bC,bD,bE,bF,bG,B,l,cv,cw,bH,aq,n int32
var cx,cy,bI,h,U,bJ,bK,bL,bM,bN,o,bO,bP,bQ,bR,bS int32
var C,p,cz,cA,bT,ar,q,cB,cC,bU,as,bV,r,D,cD,cE int32
var bW,s,at,cF,cG,bX,i,E,bY,au,bZ int32
var b0,V,b1 int64
av=0
b2=m.G0
F=b2-256
m.G0=F
d= *_i32(a,uint32(l0)+4)
b=l1-d
b3= *_i32(a,uint32(l0)+184)
W= *_i32(a,uint32(l0)+16)
b4= *_i32(a,uint32(l0)+24)
X= *_i32(a,uint32(l0)+12)
aw= *_i32(a,uint32(l0)+8)
ax= *_i32(a,uint32(l0)+196)
b0= *_i64(a,uint32(l0)+80)
Y= *_i32(a,uint32(l0)+36)
G= *_i32(a,uint32(l0)+40)
H= *_i32(a,uint32(l0)+92)
b5= *_i32(a,uint32(l0)+220)
if b5==av{goto m
}
cl= *_i32(a,uint32(l1))
*_i32(a,uint32(l0)+28)=b
v=int32(uint32(base.I32_wrap_i64(b0)^cl*-1640531535)>>(uint(24-Y)%32))
n:cm= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(l0)+88)=cm+v
aZ=int32(uint32(v)>>4)&268435440
f=G+aZ
N=int32(*_u8(a,uint32(f)))
a0=H+aZ<<2
a1=0
w=16843009
O=v&255*w
cn= *_i32(a,uint32(f)+12)
a2=O^cn
e= -2139062144
P=2113665
a3=24
a4=240
co= *_i32(a,uint32(f)+8)
a5=co^O
a6=28
cp= *_i32(a,uint32(f)+4)
a7=cp^O
cq= *_i32(a,uint32(f))
a8=cq^O
a9=(int32(uint32((a2|e-w|a2)&e*P)>>(uint(a3)%32))&a4|int32(uint32((a5|e-w|a5)&e*P)>>(uint(a6)%32)))<<8|int32(uint32((a7|e-w|a7)&e*P)>>(uint(a3)%32))&a4|int32(uint32((a8|e-w|a8)&e*P)>>(uint(a6)%32))
if a9==65535{y=a1
goto a
}
ba=int32(1)<<(uint(b3)%32)
if uint32(ba)<uint32(b-W){goto o
}
bb=W
p:if b4!=0{goto q
}
bc=bb
r:bd=4
if uint32(bd)<=uint32(ax){goto s
}
be=ax
t:bf=a9^ -1
bg=15
ai=int32(1)<<(uint(be)%32)
x=a1
V=base.I64_extend_i32_u(int32(int64(int32(uint32(bf&65535)>>(uint(N&bg)%32)))|int64(bf<<(uint((0-N)&bg)%32))))&65535
u:bh=(base.I32_wrap_i64(base.I64_ctz(V))+N)&15
if bh!=0{goto v
}
aj=ai
Q=x
w:b1=(V-1)&V
if b1==0{y=Q
goto a
}
if aj!=0{ai=aj
x=Q
V=b1
goto u
}
y=Q
a:bk=15
bl=(N-1)&bk
if bl!=0{goto x
}
bm=bk
y:ak=bm+bl
*_u8(a,uint32(f))=uint8(ak)
*_u8(a,uint32(ak+f))=uint8(v)
bn= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=bn+1
*_i32(a,uint32(a0+ak<<2))=bn
if y==0{goto z
}
bo=X+aw
R=d+X
bp=4
al=3
c=l1+bp
bq=l2-al
am=0
g=al
A:z= *_i32(a,uint32(F+am<<2))
if uint32(X)<=uint32(z){goto B
}
ap=z+aw
ct= *_i32(a,uint32(ap))
cu= *_i32(a,uint32(l1))
if ct!=cu{E=g
goto b
}
A=ap+4
by=c+(bo-A)
if uint32(by)<uint32(l2){goto C
}
T=l2
D:bz=T-3
if uint32(c)<uint32(bz){goto E
}
B=A
l=c
F:if uint32(T-1)<=uint32(l){aq=B
n=l
goto e
}
cv=int32(*_u16(a,uint32(B)))
cw=int32(*_u16(a,uint32(l)))
if cv!=cw{aq=B
n=l
goto e
}
bH=2
aq=B+bH
n=l+bH
e:if uint32(n)<uint32(T){goto G
}
bI=n
H:h=bI-c
f:if bo==h+A{goto I
}
bV=h
J:i=bV+4
c:if uint32(i)<=uint32(g){E=g
goto b
}
*_i32(a,uint32(l3))=b+al-z
if l1+i==l2{au=i
goto g
}
E=i
b:bY=am+1
if bY!=y{am=bY
g=E
goto A
}
au=E
g:m.G0=F+256
return au
m:I=l0+44
t= *_i32(a,uint32(l0)+28)
if uint32(b-t)<385{goto K
}
if uint32(t)<=4294967199{goto L
}
ab=H
ac=G
M:j=b-32
aH=8
aI=1
aJ=l1+aI
aK=j+d
aL=aJ-aK+aI
if uint32(aH)<=uint32(aL){goto N
}
aM=aL
O:if uint32(aK)<=uint32(aJ){goto P
}
ad=0
Q:if uint32(j+ad)<=uint32(j){L=j
ae=ab
af=ac
goto h
}
cb= *_i32(a,uint32(l0)+36)
cc= *_i32(a,uint32(l0)+80)
K=j
aN=ad
R:cd= *_i32(a,uint32(K+d))
*_i32(a,uint32(I+K&7<<2))=int32(uint32(cd*-1640531535^cc)>>(uint(24-cb)%32))
aO=1
aP=aN-aO
if aP!=0{K=K+aO
aN=aP
goto R
}
L=j
ae=ab
af=ac
h:if uint32(L)<uint32(b){goto S
}
T: *_i32(a,uint32(l0)+28)=b
aY=I+b&7<<2
cj= *_i32(a,uint32(aY))
ck= *_i32(a,uint32(b+d)+8)
*_i32(a,uint32(aY))=int32(uint32(base.I32_wrap_i64(b0)^ck*-1640531535)>>(uint(24-Y)%32))
v=cj
goto n
K:L=t
ae=H
af=G
goto h
L:J=av
U:ay=t+J
az=I+ay&7<<2
aA= *_i32(a,uint32(az))
b6= *_i32(a,uint32(l0)+80)
b7= *_i32(a,uint32(J+(t+d+8)))
*_i32(a,uint32(az))=int32(uint32(b6^b7*-1640531535)>>(uint(24-Y)%32))
aB=int32(uint32(aA)>>4)&268435440
Z=G+aB
aC=15
b8=int32(*_u8(a,uint32(Z)))
aD=(b8-1)&aC
if aD!=0{goto V
}
aE=aC
W:aa=aE+aD
*_u8(a,uint32(Z))=uint8(aa)
*_u8(a,uint32(Z+aa))=uint8(aA)
aF=2
*_i32(a,uint32(H+aB<<(uint(aF)%32)+aa<<(uint(aF)%32)))=ay
aG=J+1
if aG!=96{J=aG
goto U
}
b9= *_i32(a,uint32(l0)+40)
ca= *_i32(a,uint32(l0)+92)
ab=ca
ac=b9
goto M
V:aE=0
goto W
N:aM=aH
goto O
P:ad=aM
goto Q
S:ce= *_i32(a,uint32(l0)+4)
cf= *_i32(a,uint32(l0)+36)
u=L
X:aQ=I+u&7<<2
aR= *_i32(a,uint32(aQ))
cg= *_i32(a,uint32(l0)+80)
ch= *_i32(a,uint32(u+(ce+8)))
*_i32(a,uint32(aQ))=int32(uint32(cg^ch*-1640531535)>>(uint(24-cf)%32))
aS=int32(uint32(aR)>>4)&268435440
ag=af+aS
aT=15
ci=int32(*_u8(a,uint32(ag)))
aU=(ci-1)&aT
if aU!=0{goto Y
}
aV=aT
Z:ah=aV+aU
*_u8(a,uint32(ag))=uint8(ah)
*_u8(a,uint32(ag+ah))=uint8(aR)
aW=2
*_i32(a,uint32(ae+aS<<(uint(aW)%32)+ah<<(uint(aW)%32)))=u
aX=u+1
if uint32(aX)<uint32(b){u=aX
goto X
}
goto T
Y:aV=0
goto Z
o:bb=b-ba
goto p
q:bc=W
goto r
s:be=bd
goto t
v:bi= *_i32(a,uint32(a0+bh<<2))
if uint32(bi)<uint32(bc){y=x
goto a
}
*_i32(a,uint32(F+x<<2))=bi
bj=1
aj=ai-bj
Q=x+bj
goto w
x:bm=0
goto y
z:au=3
goto g
i:if uint32(l2-1)<=uint32(r){s=r
at=D
goto j
}
cD=int32(*_u16(a,uint32(D)))
cE=int32(*_u16(a,uint32(r)))
if cD!=cE{s=r
at=D
goto j
}
bW=2
s=r+bW
at=D+bW
j:if uint32(s)<uint32(l2){goto aa
}
bX=s
ab:i=bX-l1
goto c
ac:i=int32(uint32(base.I32_ctz(bs^bt))>>3)
goto c
B:an=z+d
br=3
cr= *_i32(a,uint32(an+g-br))
cs= *_i32(a,uint32(l1+g-br))
if cr!=cs{E=g
goto b
}
if uint32(bq)<=uint32(l1){goto ad
}
bs= *_i32(a,uint32(an))
bt= *_i32(a,uint32(l1))
if bs!=bt{goto ac
}
S=0
ae:bu=S+(z+(d+bp))
ao=S+c
if uint32(bq)<=uint32(ao){r=ao
D=bu
goto i
}
bv=S+4
bw= *_i32(a,uint32(bu))
bx= *_i32(a,uint32(ao))
if bw==bx{S=bv
goto ae
}
i=int32(uint32(base.I32_ctz(bx^bw))>>3)+bv
goto c
ad:r=l1
D=an
goto i
af:h=int32(uint32(base.I32_ctz(bA^bB))>>3)
goto f
C:T=by
goto D
E:bA= *_i32(a,uint32(A))
bB= *_i32(a,uint32(c))
if bA!=bB{goto af
}
bZ=8
k=0
ag:bC=k+(l1+bZ)
if uint32(bz)<=uint32(bC){goto ah
}
bD=k+4
bE= *_i32(a,uint32(k+(ap+bZ)))
bF= *_i32(a,uint32(bC))
if bE==bF{k=bD
goto ag
}
h=int32(uint32(base.I32_ctz(bF^bE))>>3)+bD
goto f
ah:bG=4
B=A+k+bG
l=c+k+bG
goto F
G:cx=int32(*_u8(a,uint32(aq)))
cy=int32(*_u8(a,uint32(n)))
bI=n+base.B2i32(cx==cy)
goto H
I:U=c+h
bJ=l2-3
if uint32(bJ)<=uint32(U){goto ai
}
bK= *_i32(a,uint32(R))
bL= *_i32(a,uint32(U))
if bK!=bL{goto aj
}
bM=4
bN=c+h
o=0
ak:bO=bN+bM+o
if uint32(bJ)<=uint32(bO){goto al
}
bP=o+4
bQ= *_i32(a,uint32(o+(R+bM)))
bR= *_i32(a,uint32(bO))
if bQ==bR{o=bP
goto ak
}
as=int32(uint32(base.I32_ctz(bQ^bR))>>3)+bP
k:bV=as+h
goto J
aj:as=int32(uint32(base.I32_ctz(bK^bL))>>3)
goto k
d:if uint32(q)<uint32(l2){goto am
}
bU=q
an:as=bU-U
goto k
l:if uint32(l2-1)<=uint32(p){ar=C
q=p
goto d
}
cz=int32(*_u16(a,uint32(C)))
cA=int32(*_u16(a,uint32(p)))
if cz!=cA{ar=C
q=p
goto d
}
bT=2
ar=C+bT
q=p+bT
goto d
ai:C=R
p=U
goto l
al:bS=4
C=R+o+bS
p=bN+o+bS
goto l
am:cB=int32(*_u8(a,uint32(ar)))
cC=int32(*_u8(a,uint32(q)))
bU=q+base.B2i32(cB==cC)
goto an
aa:cF=int32(*_u8(a,uint32(at)))
cG=int32(*_u8(a,uint32(s)))
bX=s+base.B2i32(cF==cG)
goto ab
}
func Fn15001(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var bF,J,bG,B,bH,Z,bI,bJ,bK,bL,bM,bN,aa,ab,C,bO int32
var ac,K,bP,ad,L,bQ,ae,af,ag,D,ah,ai,k,aj,bR,bS int32
var bT,bU,E,l,ak,r,s,F,al,bV,bW,bX,bY,bZ,b0,x int32
var n,am,an,b1,o,b2,ao,ap,b3,b4,aq,ar,b5,b6,as,at int32
var b7,b8,au,av,b9,ca,aw,ax,cb,cc,ay,az,cd,ce,aA,aB int32
var cf,cg,p,aC,y,ch,ci,q,t,u,aD,aE,G,N,cj,O int32
var aF,z,ck,cl,cm,P,aG,cn,co,aH,cp,aI,cq,aJ,cr,cs int32
var Q,aK,ct,aL,cu,cv,cw,A,aM,aN,aO,cx,aP,cy,cz,cA int32
var cB,cC,cD,cE,cF,v,R,aQ,H,cG,S,aR,cH,T,aS,cI int32
var cJ,aT,aU,w,cK,aV,aW,cL,aX,cM,aY,cN,cO,cP,cQ,aZ int32
var cR,cS,cT,U,cU,a0,a1,cV,cW,cX,V,a2,W,cY,a3,cZ int32
var h,b,a4,a5,a6,c0,c1,a7,c2,c3,a8,a9,c4,c5,c6,c7 int32
var ba,bb,bc,e,c8,c9,da,db,dc,dd,bd,de,df,dg,be,I int32
var bf,bg,X,dh,bh,di,i,c,bi,bj,bk,dj,dk,bl,dl,dm int32
var bm,bn,dn,do,dp,dq,bo,bp,bq,f,dr,ds,dt,du,dv,dw int32
var br,dx,dy,dz,bs,dA,bt,Y,dB,bu,dC,j,d,bv,bw,bx int32
var dD,dE,by,dF,dG,bz,bA,dH,dI,dJ,dK,bB,bC,bD,g,dL int32
var dM,dN,dO,dP,dQ,bE,dR,dS,dT int32
c:bF= *_i32(a,uint32(l0)+116)
if uint32(bF)<=261{goto l
}
m:bG= *_i32(a,uint32(l0)+64)
B= *_i32(a,uint32(l0)+108)
bH= *_i32(a,uint32(l0)+52)
Z=1
bI= *_i32(a,uint32(l0)+68)
bJ= *_i32(a,uint32(l0)+84)
bK= *_i32(a,uint32(l0)+56)
bL=int32(*_u8(a,uint32(bK+B+2)))
bM= *_i32(a,uint32(l0)+72)
bN= *_i32(a,uint32(l0)+88)
aa=bJ&int32(int64(bL)^int64(bM<<(uint(bN)%32)))
ab=bI+aa<<(uint(Z)%32)
C=int32(*_u16(a,uint32(ab)))
*_u16(a,uint32(bG+B&bH<<(uint(Z)%32)))=uint16(C)
*_i32(a,uint32(l0)+72)=aa
*_u16(a,uint32(ab))=uint16(B)
if C==0{goto d
}
bO= *_i32(a,uint32(l0)+44)
if uint32(bO-262)<uint32(B-C){goto d
}
ac= *_i32(a,uint32(l0)+124)
K= *_i32(a,uint32(l0)+120)
bP= *_i32(a,uint32(l0)+140)
if uint32(K)<uint32(bP){goto n
}
ad=int32(uint32(ac)>>2)
o:L= *_i32(a,uint32(l0)+108)
bQ= *_i32(a,uint32(l0)+44)
ae=L-bQ+262
if uint32(ae)<=uint32(L){goto p
}
af=0
q:ag= *_i32(a,uint32(l0)+144)
D= *_i32(a,uint32(l0)+116)
if uint32(ag)<uint32(D){goto r
}
ah=D
s:ai= *_i32(a,uint32(l0)+56)
k=ai+L
aj=K+k
bR=int32(*_u8(a,uint32(aj)))
bS=int32(*_u8(a,uint32(aj-1)))
bT= *_i32(a,uint32(l0)+52)
bU= *_i32(a,uint32(l0)+64)
E=C
l=K
ak=ad
r=bR
s=bS
t:F=E+ai
al=F+l
bV=int32(*_u8(a,uint32(al)))
if bV!=r{q=l
t=r
u=s
goto b
}
bW=int32(*_u8(a,uint32(al-1)))
if bW!=s{q=l
t=r
u=s
goto b
}
bX=int32(*_u8(a,uint32(F)))
bY=int32(*_u8(a,uint32(k)))
if bX!=bY{q=l
t=r
u=s
goto b
}
bZ=int32(*_u8(a,uint32(F)+1))
b0=int32(*_u8(a,uint32(k)+1))
if bZ!=b0{q=l
t=r
u=s
goto b
}
x=0
u:n=k+x
am=3
an=n+am
b1=int32(*_u8(a,uint32(an)))
o=x+F
b2=int32(*_u8(a,uint32(o+am)))
if b1!=b2{p=an
goto a
}
ao=4
ap=n+ao
b3=int32(*_u8(a,uint32(ap)))
b4=int32(*_u8(a,uint32(o+ao)))
if b3!=b4{p=ap
goto a
}
aq=5
ar=n+aq
b5=int32(*_u8(a,uint32(ar)))
b6=int32(*_u8(a,uint32(o+aq)))
if b5!=b6{p=ar
goto a
}
as=6
at=n+as
b7=int32(*_u8(a,uint32(at)))
b8=int32(*_u8(a,uint32(o+as)))
if b7!=b8{p=at
goto a
}
au=7
av=n+au
b9=int32(*_u8(a,uint32(av)))
ca=int32(*_u8(a,uint32(o+au)))
if b9!=ca{p=av
goto a
}
aw=8
ax=n+aw
cb=int32(*_u8(a,uint32(ax)))
cc=int32(*_u8(a,uint32(o+aw)))
if cb!=cc{p=ax
goto a
}
ay=9
az=n+ay
cd=int32(*_u8(a,uint32(az)))
ce=int32(*_u8(a,uint32(o+ay)))
if cd!=ce{p=az
goto a
}
aA=x+8
aB=10
cf=int32(*_u8(a,uint32(n+aB)))
cg=int32(*_u8(a,uint32(o+aB)))
if cf==cg{goto v
}
w:p=aA+k+2
a:aC=p-(k+258)
y=aC+258
if y<=l{q=l
t=r
u=s
goto b
}
*_i32(a,uint32(l0)+112)=E
if ah<=y{goto x
}
ch=int32(*_u8(a,uint32(y+k)))
ci=int32(*_u8(a,uint32(aC+k+257)))
q=y
t=ch
u=ci
b:aD=int32(*_u16(a,uint32(bU+E&bT<<1)))
if uint32(aD)<=uint32(af){G=q
goto e
}
aE=ak-1
if aE!=0{E=aD
l=q
ak=aE
r=t
s=u
goto t
}
G=q
e:if uint32(G)<uint32(D){goto y
}
N=D
z: *_i32(a,uint32(l0)+96)=N
O=N
A:if 3<=uint32(O){goto B
}
cI= *_i32(a,uint32(l0)+56)
cJ= *_i32(a,uint32(l0)+108)
aT=int32(*_u8(a,uint32(cI+cJ)))
aU= *_i32(a,uint32(l0)+uint32(_consts[34]))
w=1
*_i32(a,uint32(l0)+uint32(_consts[34]))=aU+w
cK= *_i32(a,uint32(l0)+uint32(_consts[35]))
aV=0
*_u8(a,uint32(aU+cK))=uint8(aV)
aW= *_i32(a,uint32(l0)+uint32(_consts[34]))
*_i32(a,uint32(l0)+uint32(_consts[34]))=aW+w
cL= *_i32(a,uint32(l0)+uint32(_consts[35]))
*_u8(a,uint32(aW+cL))=uint8(aV)
aX= *_i32(a,uint32(l0)+uint32(_consts[34]))
*_i32(a,uint32(l0)+uint32(_consts[34]))=aX+w
cM= *_i32(a,uint32(l0)+uint32(_consts[35]))
*_u8(a,uint32(aX+cM))=uint8(aT)
aY=l0+148+aT<<2
cN=int32(*_u16(a,uint32(aY)))
cO=cN+w
*_u16(a,uint32(aY))=uint16(cO)
cP= *_i32(a,uint32(l0)+116)
*_i32(a,uint32(l0)+116)=cP-w
cQ= *_i32(a,uint32(l0)+108)
aZ=cQ+w
*_i32(a,uint32(l0)+108)=aZ
cR= *_i32(a,uint32(l0)+uint32(_consts[34]))
cS= *_i32(a,uint32(l0)+uint32(_consts[36]))
if cR!=cS{goto c
}
V=aZ
f:a2=0
W= *_i32(a,uint32(l0)+92)
if a2<=W{goto C
}
a3=a2
D:Fn15016(m,l0,a3,V-W,0)
a=m.M
cZ= *_i32(a,uint32(l0)+108)
*_i32(a,uint32(l0)+92)=cZ
h= *_i32(a,uint32(l0))
b= *_i32(a,uint32(h)+28)
a4= *_i32(a,uint32(b)+uint32(_consts[37]))
if a4==16{goto E
}
if a4<8{goto F
}
a9= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=a9+1
c4= *_i32(a,uint32(b)+8)
c5=int32(*_u8(a,uint32(b)+uint32(_consts[38])))
*_u8(a,uint32(a9+c4))=uint8(c5)
c6=int32(*_u8(a,uint32(b)+uint32(_consts[39])))
*_u16(a,uint32(b)+uint32(_consts[38]))=uint16(c6)
c7= *_i32(a,uint32(b)+uint32(_consts[37]))
ba=c7-8
G: *_i32(a,uint32(b)+uint32(_consts[37]))=ba
F:bb= *_i32(a,uint32(b)+20)
bc= *_i32(a,uint32(h)+16)
if uint32(bb)<uint32(bc){goto H
}
e=bc
I:if e==0{goto g
}
if e!=0{goto J
}
K:da= *_i32(a,uint32(h)+12)
*_i32(a,uint32(h)+12)=da+e
db= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=db+e
dc= *_i32(a,uint32(h)+20)
*_i32(a,uint32(h)+20)=dc+e
dd= *_i32(a,uint32(h)+16)
*_i32(a,uint32(h)+16)=dd-e
bd= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=bd-e
if bd!=e{goto g
}
de= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+16)=de
g:df= *_i32(a,uint32(l0))
dg= *_i32(a,uint32(df)+16)
if dg!=0{goto c
}
return 0
L:be=2
I= *_i32(a,uint32(l0)+108)
if uint32(be)<=uint32(I){goto M
}
bf=I
N: *_i32(a,uint32(l0)+uint32(_consts[40]))=bf
if l1==4{goto O
}
dA= *_i32(a,uint32(l0)+uint32(_consts[34]))
if dA==0{goto h
}
bt=0
Y= *_i32(a,uint32(l0)+92)
if bt<=Y{goto P
}
bu=bt
Q:Fn15016(m,l0,bu,I-Y,0)
a=m.M
dC= *_i32(a,uint32(l0)+108)
*_i32(a,uint32(l0)+92)=dC
j= *_i32(a,uint32(l0))
d= *_i32(a,uint32(j)+28)
bv= *_i32(a,uint32(d)+uint32(_consts[37]))
if bv==16{goto R
}
if bv<8{goto S
}
bA= *_i32(a,uint32(d)+20)
*_i32(a,uint32(d)+20)=bA+1
dH= *_i32(a,uint32(d)+8)
dI=int32(*_u8(a,uint32(d)+uint32(_consts[38])))
*_u8(a,uint32(bA+dH))=uint8(dI)
dJ=int32(*_u8(a,uint32(d)+uint32(_consts[39])))
*_u16(a,uint32(d)+uint32(_consts[38]))=uint16(dJ)
dK= *_i32(a,uint32(d)+uint32(_consts[37]))
bB=dK-8
T: *_i32(a,uint32(d)+uint32(_consts[37]))=bB
S:bC= *_i32(a,uint32(d)+20)
bD= *_i32(a,uint32(j)+16)
if uint32(bC)<uint32(bD){goto U
}
g=bD
V:if g==0{goto i
}
if g!=0{goto W
}
X:dN= *_i32(a,uint32(j)+12)
*_i32(a,uint32(j)+12)=dN+g
dO= *_i32(a,uint32(d)+16)
*_i32(a,uint32(d)+16)=dO+g
dP= *_i32(a,uint32(j)+20)
*_i32(a,uint32(j)+20)=dP+g
dQ= *_i32(a,uint32(j)+16)
*_i32(a,uint32(j)+16)=dQ-g
bE= *_i32(a,uint32(d)+20)
*_i32(a,uint32(d)+20)=bE-g
if bE!=g{goto i
}
dR= *_i32(a,uint32(d)+8)
*_i32(a,uint32(d)+16)=dR
i:dS= *_i32(a,uint32(l0))
dT= *_i32(a,uint32(dS)+16)
if dT!=0{goto h
}
return 0
d:cj= *_i32(a,uint32(l0)+96)
O=cj
goto A
l:Fn14997(m,l0)
a=m.M
J= *_i32(a,uint32(l0)+116)
if l1!=0{goto Y
}
if!(262<=uint32(J)){return 0
}
Y:if J==0{goto L
}
if uint32(J)<3{goto d
}
goto m
n:ad=ac
goto o
p:af=ae
goto q
r:ah=ag
goto s
v:if uint32(x+2)<250{x=aA
goto u
}
goto w
x:G=y
goto e
y:N=G
goto z
j: *_i32(a,uint32(l0)+96)=0
cT= *_i32(a,uint32(l0)+108)
U=cT+A
*_i32(a,uint32(l0)+108)=U
cU= *_i32(a,uint32(l0)+56)
a0=cU+U
a1=int32(*_u8(a,uint32(a0)))
*_i32(a,uint32(l0)+72)=a1
cV= *_i32(a,uint32(l0)+84)
cW=int32(*_u8(a,uint32(a0+1)))
cX= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(l0)+72)=cV&int32(int64(cW)^int64(a1<<(uint(cX)%32)))
if aN!=aO{goto c
}
V=U
goto f
B:aF= *_i32(a,uint32(l0)+uint32(_consts[34]))
z=1
*_i32(a,uint32(l0)+uint32(_consts[34]))=aF+z
ck= *_i32(a,uint32(l0)+uint32(_consts[35]))
cl= *_i32(a,uint32(l0)+108)
cm= *_i32(a,uint32(l0)+112)
P=cl-cm
*_u8(a,uint32(aF+ck))=uint8(P)
aG= *_i32(a,uint32(l0)+uint32(_consts[34]))
*_i32(a,uint32(l0)+uint32(_consts[34]))=aG+z
cn= *_i32(a,uint32(l0)+uint32(_consts[35]))
co=int32(uint32(P)>>8)
*_u8(a,uint32(aG+cn))=uint8(co)
aH= *_i32(a,uint32(l0)+uint32(_consts[34]))
*_i32(a,uint32(l0)+uint32(_consts[34]))=aH+z
cp= *_i32(a,uint32(l0)+uint32(_consts[35]))
aI=O-3
*_u8(a,uint32(aH+cp))=uint8(aI)
cq=int32(*_u8(a,uint32(aI&255)+uint32(_consts[41])))
aJ=l0+1176+cq<<2
cr=int32(*_u16(a,uint32(aJ)))
cs=cr+z
*_u16(a,uint32(aJ))=uint16(cs)
Q=(P-z)&65535
if uint32(Q)<256{goto Z
}
aK=int32(uint32(Q)>>7)+24047872
aa:ct=int32(*_u8(a,uint32(aK)))
aL=l0+2440+ct<<2
cu=int32(*_u16(a,uint32(aL)))
cv=cu+1
*_u16(a,uint32(aL))=uint16(cv)
cw= *_i32(a,uint32(l0)+116)
A= *_i32(a,uint32(l0)+96)
aM=cw-A
*_i32(a,uint32(l0)+116)=aM
aN= *_i32(a,uint32(l0)+uint32(_consts[36]))
aO= *_i32(a,uint32(l0)+uint32(_consts[34]))
cx= *_i32(a,uint32(l0)+128)
if uint32(cx)<uint32(A){goto j
}
if uint32(aM)<3{goto j
}
aP=1
*_i32(a,uint32(l0)+96)=A-aP
cy= *_i32(a,uint32(l0)+108)
cz= *_i32(a,uint32(l0)+72)
cA= *_i32(a,uint32(l0)+52)
cB= *_i32(a,uint32(l0)+64)
cC= *_i32(a,uint32(l0)+68)
cD= *_i32(a,uint32(l0)+84)
cE= *_i32(a,uint32(l0)+56)
cF= *_i32(a,uint32(l0)+88)
v=cy+aP
R=A-2
aQ=cz
ab: *_i32(a,uint32(l0)+108)=v
H=1
cG=int32(*_u8(a,uint32(v+cE+2)))
S=int32(int64(cG)^int64(aQ<<(uint(cF)%32)))&cD
aR=cC+S<<(uint(H)%32)
cH=int32(*_u16(a,uint32(aR)))
*_u16(a,uint32(cB+v&cA<<(uint(H)%32)))=uint16(cH)
*_i32(a,uint32(l0)+96)=R
*_i32(a,uint32(l0)+72)=S
*_u16(a,uint32(aR))=uint16(v)
T=v+H
aS=R-H
if aS!= -1{v=T
R=aS
aQ=S
goto ab
}
*_i32(a,uint32(l0)+108)=T
if aN!=aO{goto c
}
V=T
goto f
Z:aK=24047616+Q
goto aa
C:cY= *_i32(a,uint32(l0)+56)
a3=cY+W
goto D
E:a5= *_i32(a,uint32(b)+20)
a6=1
*_i32(a,uint32(b)+20)=a5+a6
c0= *_i32(a,uint32(b)+8)
c1=int32(*_u8(a,uint32(b)+uint32(_consts[38])))
*_u8(a,uint32(a5+c0))=uint8(c1)
a7= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=a7+a6
c2= *_i32(a,uint32(b)+8)
c3=int32(*_u8(a,uint32(b)+uint32(_consts[39])))
*_u8(a,uint32(a7+c2))=uint8(c3)
a8=0
*_u16(a,uint32(b)+uint32(_consts[38]))=uint16(a8)
ba=a8
goto G
H:e=bb
goto I
J:c8= *_i32(a,uint32(h)+12)
c9= *_i32(a,uint32(b)+16)
base.MemoryCopy(m,c8,c9,e)
goto K
M:bf=be
goto N
O:bg=0
X= *_i32(a,uint32(l0)+92)
if bg<=X{goto ac
}
bh=bg
ad:Fn15016(m,l0,bh,I-X,1)
a=m.M
di= *_i32(a,uint32(l0)+108)
*_i32(a,uint32(l0)+92)=di
i= *_i32(a,uint32(l0))
c= *_i32(a,uint32(i)+28)
bi= *_i32(a,uint32(c)+uint32(_consts[37]))
if bi==16{goto ae
}
if bi<8{goto af
}
bn= *_i32(a,uint32(c)+20)
*_i32(a,uint32(c)+20)=bn+1
dn= *_i32(a,uint32(c)+8)
do=int32(*_u8(a,uint32(c)+uint32(_consts[38])))
*_u8(a,uint32(bn+dn))=uint8(do)
dp=int32(*_u8(a,uint32(c)+uint32(_consts[39])))
*_u16(a,uint32(c)+uint32(_consts[38]))=uint16(dp)
dq= *_i32(a,uint32(c)+uint32(_consts[37]))
bo=dq-8
ag: *_i32(a,uint32(c)+uint32(_consts[37]))=bo
af:bp= *_i32(a,uint32(c)+20)
bq= *_i32(a,uint32(i)+16)
if uint32(bp)<uint32(bq){goto ah
}
f=bq
ai:if f==0{goto k
}
if f!=0{goto aj
}
ak:dt= *_i32(a,uint32(i)+12)
*_i32(a,uint32(i)+12)=dt+f
du= *_i32(a,uint32(c)+16)
*_i32(a,uint32(c)+16)=du+f
dv= *_i32(a,uint32(i)+20)
*_i32(a,uint32(i)+20)=dv+f
dw= *_i32(a,uint32(i)+16)
*_i32(a,uint32(i)+16)=dw-f
br= *_i32(a,uint32(c)+20)
*_i32(a,uint32(c)+20)=br-f
if br!=f{goto k
}
dx= *_i32(a,uint32(c)+8)
*_i32(a,uint32(c)+16)=dx
k:dy= *_i32(a,uint32(l0))
dz= *_i32(a,uint32(dy)+16)
if dz!=0{goto al
}
bs=2
am:return bs
ac:dh= *_i32(a,uint32(l0)+56)
bh=dh+X
goto ad
ae:bj= *_i32(a,uint32(c)+20)
bk=1
*_i32(a,uint32(c)+20)=bj+bk
dj= *_i32(a,uint32(c)+8)
dk=int32(*_u8(a,uint32(c)+uint32(_consts[38])))
*_u8(a,uint32(bj+dj))=uint8(dk)
bl= *_i32(a,uint32(c)+20)
*_i32(a,uint32(c)+20)=bl+bk
dl= *_i32(a,uint32(c)+8)
dm=int32(*_u8(a,uint32(c)+uint32(_consts[39])))
*_u8(a,uint32(bl+dl))=uint8(dm)
bm=0
*_u16(a,uint32(c)+uint32(_consts[38]))=uint16(bm)
bo=bm
goto ag
ah:f=bp
goto ai
aj:dr= *_i32(a,uint32(i)+12)
ds= *_i32(a,uint32(c)+16)
base.MemoryCopy(m,dr,ds,f)
goto ak
al:bs=3
goto am
h:return 1
P:dB= *_i32(a,uint32(l0)+56)
bu=dB+Y
goto Q
R:bw= *_i32(a,uint32(d)+20)
bx=1
*_i32(a,uint32(d)+20)=bw+bx
dD= *_i32(a,uint32(d)+8)
dE=int32(*_u8(a,uint32(d)+uint32(_consts[38])))
*_u8(a,uint32(bw+dD))=uint8(dE)
by= *_i32(a,uint32(d)+20)
*_i32(a,uint32(d)+20)=by+bx
dF= *_i32(a,uint32(d)+8)
dG=int32(*_u8(a,uint32(d)+uint32(_consts[39])))
*_u8(a,uint32(by+dF))=uint8(dG)
bz=0
*_u16(a,uint32(d)+uint32(_consts[38]))=uint16(bz)
bB=bz
goto T
U:g=bC
goto V
W:dL= *_i32(a,uint32(j)+12)
dM= *_i32(a,uint32(d)+16)
base.MemoryCopy(m,dL,dM,g)
goto X
}
func Fn15217(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,bs,bt,bu,bv,bw,bx,by,bz,z,bA,h,g,O,P,Q int32
var A,ap,aq,B,ar,as,R,bB,at,au,bC,av,bD,aw,S,T int32
var U,bE,e,ax,ay,bF,V,az,W,bG,aA,aB,aC,aD,X,bH int32
var bI,c,aE,aF,aG,bJ,aH,aI,bK,aJ,bL,bM,bN,s,bO,aK int32
var aL,bP,bQ,aM,Y,C,Z,aN,t,aO,aP,D,aQ,aR,aS,aa int32
var bR,u,aT,aU,bS,bT,i,aV,E,F,ab,bU,ac,bV,aW,p int32
var ad,bW,bX,G,bY,ae,aX,aY,aZ,a0,bZ,a1,b0,v,a2,b1 int32
var b2,b3,b4,b5,H,b6,w,I,a3,b7,d,a4,b8,a5,b,j int32
var a6,a7,b9,af,a8,a9,ca,ba,cb,cc,f,q,cd,ag,ah,ai int32
var x,ce,cf,cg,ch,J,K,y,l,bb,ci,bc,cj,ck,cl,L int32
var bd,cm,cn,co,r,aj,cp,cq,N,cr,ak,be,bf,bg,bh,cs int32
var al,bi,ct,bj,bk,bl,cu,bm,bn,cv,am,an,cw,n,bo,cx int32
var bp,cy,cz,ao,cA,o,bq,cB,br,cC,cD,cE int32
_,_,_=bx,b3,cd
k= *_i32(a,uint32(l0)+36)
bs= *_i32(a,uint32(k)+32)
bt= *_i32(a,uint32(k)+28)
bu=int32(*_u8(a,uint32(k)+52))
if bu&64!=0{z=k
goto k
}
bv= *_i32(a,uint32(k)+20)
bw= *_i32(a,uint32(k)+16)
if 249<bv-bw{z=k
goto k
}
bx=Fn15280(m,l0)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
bz= *_i32(a,uint32(l0)+36)
z=bz
k:bA= *_i32(a,uint32(z)+16)
h=z
g=bA
O=0
P=bs
Q=bt
f:A=int32(*_u8(a,uint32(g)))
if A!=10{goto t
}
bD= *_i32(a,uint32(h)+28)
aw=g
S=bD+1
u:T=1
*_i32(a,uint32(h)+32)=T
*_i32(a,uint32(h)+28)=S
U=aw+T
bE=int32(*_u8(a,uint32(U)))
if bE==10{aw=U
S=S+T
goto u
}
g=U
goto f
a:return
b:return
v: *_i32(a,uint32(w)+32)=E
*_i32(a,uint32(w)+28)=F
b7=m.G0
d=b7-352
m.G0=d
a4=Fn15284(m,l0,d+28)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
if a4==2097152{goto w
}
a5=a4
x:b=a5
j=0
y:if b==38{goto c
}
if b==60{goto c
}
if b<=255{goto z
}
if uint32(b)<55296{goto g
}
if uint32(b-57344)<8190{goto g
}
if 1048576<=uint32(b-65536){goto c
}
g:f=d+32+j
q=0
if f==q{J=q
goto h
}
if b<0{J=q
goto h
}
if 128<=uint32(b){goto A
}
*_u8(a,uint32(f))=uint8(b)
J=1
h:K=J
i:y=K+j
B:l= *_i32(a,uint32(l0)+36)
bb= *_i32(a,uint32(l)+16)
ci=int32(*_u8(a,uint32(bb)))
if ci==10{goto C
}
ck= *_i32(a,uint32(l)+32)
*_i32(a,uint32(l)+32)=ck+1
D:cl= *_i32(a,uint32(d)+28)
*_i32(a,uint32(l)+16)=bb+cl
if y<300{goto E
}
L=0
bd=d+32
*_u8(a,uint32(bd+y))=uint8(L)
Fn15218(m,l0,bd,y,L)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
cn= *_i32(a,uint32(l0)+36)
co=int32(*_u8(a,uint32(cn)+52))
if co&64!=0{al=L
goto l
}
r= *_i32(a,uint32(l0)+36)
aj= *_i32(a,uint32(r))
if aj==0{goto m
}
cp= *_i32(a,uint32(r)+16)
cq= *_i32(a,uint32(r)+12)
N=cp-cq
if uint32(N)<81{goto m
}
cr= *_i32(a,uint32(aj)+16)
ak=Fn15074(m,cr,N-80)
a=m.M
if ak!=0{goto F
}
bh=N
G:cs= *_i32(a,uint32(aj)+16)
Fn15086(m,cs,r,bh)
a=m.M
m:al=L
l:bi=Fn15284(m,l0,d+28)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
if bi==2097152{goto H
}
bj=bi
I:b=bj
j=al
goto y
J:e=h
ax=g
ay=A
K:bF= *_i32(a,uint32(e)+32)
V=ax
az=ay
W=bF
L:bG=int32(*_u8(a,uint32(az&255)+uint32(_consts[42])))
if bG!=0{goto M
}
c=V
aE=W
N: *_i32(a,uint32(e)+32)=aE
aF=int32(*_u8(a,uint32(c)))
if aF!=10{goto O
}
bQ= *_i32(a,uint32(e)+28)
aM=c
Y=bQ+1
P:C=1
*_i32(a,uint32(e)+32)=C
*_i32(a,uint32(e)+28)=Y
Z=aM+C
aN=int32(*_u8(a,uint32(Z)))
if aN==10{aM=Z
Y=Y+C
goto P
}
V=Z
az=aN
W=C
goto L
t:if A==32{bC= *_i32(a,uint32(h)+32)
av=1
*_i32(a,uint32(h)+32)=bC+av
g=g+av
goto f
}
if A!=60{goto J
}
ap= *_i32(a,uint32(h)+16)
if uint32(g)<=uint32(ap){goto b
}
aq=h+16
B=ap
Q:ar=1000000000
as=g-B
if uint32(ar)<=uint32(as){goto R
}
R=as
S: *_i32(a,uint32(aq))=B+R
Fn15218(m,l0,B,R,1)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
at= *_i32(a,uint32(l0)+36)
au= *_i32(a,uint32(at)+16)
if uint32(au)<uint32(g){aq=at+16
B=au
goto Q
}
goto b
R:R=ar
goto S
j:aO=e+16
aP= *_i32(a,uint32(e)+16)
if uint32(aP)<uint32(c){goto T
}
i=e
aV=aO
E=P
F=Q
U: *_i32(a,uint32(i)+16)=c
ab=int32(*_u8(a,uint32(c)))
if ab!=13{goto V
}
bU=int32(*_u8(a,uint32(c)+1))
if bU!=10{goto n
}
ac=1
*_i32(a,uint32(aV))=c+ac
*_i32(a,uint32(i)+32)=ac
bV= *_i32(a,uint32(i)+28)
*_i32(a,uint32(i)+28)=bV+ac
w=i
I=c+2
W:a3=int32(*_i8(a,uint32(I)))
if 31<a3{h=w
g=I
O=t
P=E
Q=F
goto f
}
if uint32((a3-9)&255)<2{h=w
g=I
O=t
P=E
Q=F
goto f
}
goto v
X:t=O
goto j
M:aA=V
aB=W
Y:aC=1
aD=aB+aC
X=aA+aC
bH=int32(*_u8(a,uint32(X)))
bI=int32(*_u8(a,uint32(bH)+uint32(_consts[42])))
if bI!=0{aA=X
aB=aD
goto Y
}
c=X
aE=aD
goto N
O:if aF!=93{goto X
}
aG=1
bJ= *_i32(a,uint32(e)+20)
aH=bJ-c
if uint32(aH)<2{goto Z
}
aI=0
aa:if aI!=0{t=aG
goto j
}
bK=int32(*_u8(a,uint32(c)+1))
if bK!=93{s=e
goto o
}
if uint32(aH)<3{goto ab
}
aJ=0
ac:if aJ!=0{t=aG
goto j
}
bL=int32(*_u8(a,uint32(c)+2))
if bL!=62{s=e
goto o
}
Fn15278(m,l0,62,0)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
bN= *_i32(a,uint32(l0)+36)
s=bN
o:bO= *_i32(a,uint32(s)+32)
aK=1
*_i32(a,uint32(s)+32)=bO+aK
aL=c+aK
bP=int32(*_u8(a,uint32(aL)))
e=s
ax=aL
ay=bP
goto K
Z:aI=l1
goto aa
ab:aJ=l1
goto ac
T:D=aP
aQ=aO
ad:aR=1000000000
aS=c-D
if uint32(aR)<=uint32(aS){goto ae
}
aa=aS
af: *_i32(a,uint32(aQ))=D+aa
Fn15218(m,l0,D,aa,0)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
u= *_i32(a,uint32(l0)+36)
aT=u+16
aU= *_i32(a,uint32(u)+16)
if uint32(aU)<uint32(c){D=aU
aQ=aT
goto ad
}
bS= *_i32(a,uint32(u)+28)
bT= *_i32(a,uint32(u)+32)
i=u
aV=aT
E=bT
F=bS
goto U
ae:aa=aR
goto af
n:if t!=0{goto b
}
aW= *_i32(a,uint32(i)+52)
if aW&64!=0{goto ag
}
p= *_i32(a,uint32(l0)+36)
ad= *_i32(a,uint32(p))
if ad==0{goto p
}
bW= *_i32(a,uint32(p)+16)
bX= *_i32(a,uint32(p)+12)
G=bW-bX
if uint32(G)<81{goto p
}
bY= *_i32(a,uint32(ad)+16)
ae=Fn15074(m,bY,G-80)
a=m.M
if ae!=0{goto ah
}
a0=G
ai:bZ= *_i32(a,uint32(ad)+16)
Fn15086(m,bZ,p,a0)
a=m.M
p:a1= *_i32(a,uint32(l0)+36)
b0= *_i32(a,uint32(a1)+52)
v=a1
a2=b0
aj:if a2&64!=0{H=v
goto q
}
b1= *_i32(a,uint32(v)+20)
b2= *_i32(a,uint32(v)+16)
if 249<b1-b2{H=v
goto q
}
b3=Fn15280(m,l0)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
b5= *_i32(a,uint32(l0)+36)
H=b5
q:b6= *_i32(a,uint32(H)+16)
w=H
I=b6
goto W
V:if ab==38{goto b
}
if ab==60{goto b
}
goto n
ag:v=i
a2=aW
goto aj
ah:aX= *_i32(a,uint32(p)+36)
aY=aX+ae
if uint32(aY)<uint32(aX){goto ak
}
aZ=aY
al: *_i32(a,uint32(p)+36)=aZ
a0=G-ae
goto ai
ak:aZ= -1
goto al
w:a5=65533
goto x
am:if j!=0{goto an
}
ao:bm= *_i32(a,uint32(l0)+36)
bn= *_i32(a,uint32(bm)+16)
cv= *_i32(a,uint32(bm)+20)
if uint32(cv)<=uint32(bn){goto d
}
if b<=59{goto ap
}
if b==60{goto d
}
if b==93{goto d
}
r: *_i32(a,uint32(d))=b
ao=0
Fn15275(m,l0,1,9,3,ao,ao,ao,b,9771554,d)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
o= *_i32(a,uint32(l0)+36)
bq= *_i32(a,uint32(o)+16)
cB=int32(*_u8(a,uint32(bq)))
if cB==10{goto aq
}
cD= *_i32(a,uint32(o)+32)
*_i32(a,uint32(o)+32)=cD+1
ar:cE= *_i32(a,uint32(d)+28)
*_i32(a,uint32(o)+16)=bq+cE
d:m.G0=d+352
goto b
c:goto am
e: *_u8(a,uint32(d+32+j))=uint8(b)
y=j+1
goto B
as:if b==93{goto at
}
if 127<uint32(b){goto g
}
goto e
z:if int32(1)<<(uint(b)%32)&9728!=0{goto au
}
a6=0
av:if a6!=0{goto e
}
if 31<b{goto as
}
goto c
au:a6=base.B2i32(uint32(b)<=13)
goto av
at:a7= *_i32(a,uint32(l0)+36)
b9= *_i32(a,uint32(a7)+20)
af= *_i32(a,uint32(a7)+16)
a8=b9-af
if uint32(a8)<2{goto aw
}
a9=0
ax:if a9!=0{goto c
}
ca=int32(*_u8(a,uint32(af)+1))
if ca!=93{goto e
}
if uint32(a8)<3{goto ay
}
ba=0
az:if ba!=0{goto c
}
cb=int32(*_u8(a,uint32(af)+2))
if cb!=62{goto e
}
Fn15278(m,l0,62,0)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
goto e
aw:a9=l1
goto ax
ay:ba=l1
goto az
A:cd=base.B2i32(uint32(b)<2048)
if uint32(b)<2048{goto aA
}
if uint32(b)<65536{goto aB
}
if 1114111<uint32(b){J=q
goto h
}
ag=1
ah=240
ai=18
x=12
s:ce=ah|int32(uint32(b)>>(uint(ai)%32))
*_u8(a,uint32(f))=uint8(ce)
cf=int32(uint32(b)>>(uint(x)%32))&63|128
*_u8(a,uint32(f)+1)=uint8(cf)
if uint32(b)<2048{goto aC
}
cg=int32(uint32(b)>>(uint(x-6)%32))&63|128
*_u8(a,uint32(f)+2)=uint8(cg)
if ag==0{goto aD
}
ch=int32(uint32(b)>>(uint(x-12)%32))&63|128
*_u8(a,uint32(f)+3)=uint8(ch)
K=f+4-f
goto i
aA:ag=q
ah=192
ai=6
x=0
goto s
aB:ag=q
ah=224
ai=12
x=6
goto s
aC:K=f+2-f
goto i
aD:K=f+3-f
goto i
C:bc=1
*_i32(a,uint32(l)+32)=bc
cj= *_i32(a,uint32(l)+28)
*_i32(a,uint32(l)+28)=cj+bc
goto D
E:al=y
goto l
F:be= *_i32(a,uint32(r)+36)
bf=be+ak
if uint32(bf)<uint32(be){goto aE
}
bg=bf
aF: *_i32(a,uint32(r)+36)=bg
bh=N-ak
goto G
aE:bg= -1
goto aF
H:bj=65533
goto I
an:bk=d+32
bl=0
*_u8(a,uint32(bk+j))=uint8(bl)
Fn15218(m,l0,bk,j,bl)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
goto ao
aG:am=int32(*_u8(a,uint32(bn)))
if am==0{goto r
}
if l1!=0{goto d
}
*_i32(a,uint32(d)+16)=am
an=0
Fn15275(m,l0,1,9,3,an,an,an,am,9774536,d+16)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
n= *_i32(a,uint32(l0)+36)
bo= *_i32(a,uint32(n)+16)
cx=int32(*_u8(a,uint32(bo)))
if cx==10{goto aH
}
cz= *_i32(a,uint32(n)+32)
*_i32(a,uint32(n)+32)=cz+1
aI: *_i32(a,uint32(n)+16)=bo+1
goto d
ap:if b==0{goto aG
}
if b!=38{goto r
}
goto d
aH:bp=1
*_i32(a,uint32(n)+32)=bp
cy= *_i32(a,uint32(n)+28)
*_i32(a,uint32(n)+28)=cy+bp
goto aI
aq:br=1
*_i32(a,uint32(o)+32)=br
cC= *_i32(a,uint32(o)+28)
*_i32(a,uint32(o)+28)=cC+br
goto ar
}
func Fn16526(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,i,a2,b,r,X,a3,a4,Y,a5,c,a6,a7,a8,Z,a9 int32
var ba,bb,l,bc,bd,E,aa,j,s,ab,be,bf,ac,bg,ad,ae int32
var F,o,G,t,af,H,ag,ah,x,y,ai,aj,bh,ak,bi,bj int32
var al,bk,am,an,I,p,J,u,ao,K,ap,aq,z,A,ar,as int32
var bl,bm,bn,at,bo,L,au,bp,bq,br,bs,av,bt,N,aw,ax int32
var bu,bv,ay,az,d,h,bw,aA,aB,bx,aC,by,bz,bA,bB,bC int32
var bD,aD,bE,bF,bG,bH,aE,bI,aF,bJ,bK,aG,bL,bM,bN,aH int32
var bO,B,C,aI,aJ,bP,bQ,O,aK,bR,aL,bS,bT,aM,bU,bV int32
var P,bW,bX,bY,bZ,b0,n,D,aN,aO,aP,b1,b2,Q,b3,b4 int32
var R,aQ,S,aR,aS,aT,q,b5,v,b6,T,aU,b7,b8,U,V int32
var b9,ca,aV,W,cb,cc,aW,cd,ce,aX,cf,cg,ch,aY,ci,aZ int32
var w,cj,ck,a0,cl,a1,e,f,g,cm,cn,co,cp,cq,cr,cs int32
var ct,cu int32
_=ct
k=0
i= *_i32(a,uint32(l0)+12)
if i==k{goto m
}
a2=m.G0
b=a2-16
m.G0=b
r=0
*_i32(a,uint32(b)+12)=r
*_i32(a,uint32(b)+8)=r
*_i32(a,uint32(b)+4)=r
*_i32(a,uint32(b))=r
if l1!=0{goto n
}
X=r
o:if X==0{goto p
}
c=Fn17197(m,24127332)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if c==0{goto q
}
ba=Fn17205(m,c,108,3,l1)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if 0<ba{goto r
}
Fn17928(m)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
Fn17929(m,9134436,891,8943410)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
a0=0
Fn17930(m,20,524290,a0,a0)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
e=0
f=c
g=k
b:cm= *_i32(a,uint32(b)+4)
Fn18829(m,cm,9134436,971)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
co= *_i32(a,uint32(b))
Fn18829(m,co,9134436,972)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
cq= *_i32(a,uint32(b)+12)
Fn18829(m,cq,9134436,973)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
Fn18829(m,g,9134436,974)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
ct=Fn17198(m,f)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
m.G0=b+16
return base.B2i32(0<e)
m:return 1
h:a1=0
e=a1
f=a1
g=k
goto b
n:X=i
goto o
p:Fn17928(m)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
Fn17929(m,9134436,881,8943410)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
Y=0
Fn17930(m,20,786690,Y,Y)
a=m.M
a5=m.ExcPending
if a5==0{goto h
}
a:return 0
q:Fn17928(m)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
Fn17929(m,9134436,887,8943410)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
Z=0
Fn17930(m,20,524295,Z,Z)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
goto h
r:l=0
bc=Fn19123(m,c,b+4,b,b+12,b+8)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if bc!=0{goto s
}
aF=k
t:Fn17928(m)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
Fn17929(m,9134436,905,8943410)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
aG=0
Fn17930(m,20,389,aG,aG)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
e=l
f=c
g=aF
goto b
u:if i==0{goto i
}
if h==0{goto i
}
if d!=0{goto v
}
i:Fn17928(m)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
Fn17929(m,9134436,805,8429867)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
aH=0
Fn17930(m,20,786690,aH,aH)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
w=0
d:e=w
f=c
g=h
goto b
s:E=k
aa=k
j=k
w:s= *_i32(a,uint32(b)+4)
ab=Fn37997(m,s)
a=m.M
if uint32(ab)<=14{goto x
}
ad=9607967
ae=int32(*_u8(a,uint32(s)))
if ae==0{goto y
}
F=s+1
o=ad
G=14
t=ae
z:af=int32(*_u8(a,uint32(o)))
if t!=af{x=o
y=t
goto f
}
if af==0{x=o
y=t
goto f
}
if G==0{x=o
y=t
goto f
}
H=1
ag=o+H
ah=int32(*_u8(a,uint32(F)))
if ah!=0{F=F+H
o=ag
G=G-H
t=ah
goto z
}
x=ag
y=0
f:ai=x
aj=y
A:bh=int32(*_u8(a,uint32(ai)))
ak=aj-bh
if ak!=0{goto B
}
L= *_i32(a,uint32(b)+8)
if L<4{goto j
}
au= *_i32(a,uint32(b)+12)
bp=int32(*_u8(a,uint32(au)+2))
bq=int32(*_u8(a,uint32(au)+3))
if L-4!=bp<<8|bq{goto j
}
ay=L
az=4
C:d=az+E+ay
h=Fn18828(m,j,d,9134436,951)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
if h==0{e=l
f=c
g=j
goto b
}
aA=E+h
aB= *_i32(a,uint32(b)+8)
bx= *_i32(a,uint32(b)+12)
if ak!=0{goto D
}
*_i32(a,uint32(aA))= -805240832
aC=4
E:if aB!=0{goto F
}
G:by= *_i32(a,uint32(b)+4)
Fn18829(m,by,9134436,959)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
*_i32(a,uint32(b)+4)=0
bA= *_i32(a,uint32(b))
Fn18829(m,bA,9134436,961)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
*_i32(a,uint32(b))=0
bC= *_i32(a,uint32(b)+12)
Fn18829(m,bC,9134436,963)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
*_i32(a,uint32(b)+12)=0
aD=aa-1
bE=Fn19123(m,c,b+4,b,b+12,b+8)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
if bE!=0{E=d
aa=aD
j=h
goto w
}
if aD!=0{goto u
}
aF=h
goto t
H:Fn17928(m)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
Fn17929(m,9134436,945,8943410)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
aE=0
Fn17930(m,20,390,aE,aE)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
e=l
f=c
g=j
goto b
x:Fn17928(m)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
Fn17929(m,9134436,913,8943410)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
ac=0
Fn17930(m,20,392,ac,ac)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
e=l
f=c
g=j
goto b
k:goto H
I:N= *_i32(a,uint32(b)+8)
if N<8{goto k
}
aw=8
ax= *_i32(a,uint32(b)+12)
bu=int32(*_u8(a,uint32(ax)+6))
bv=int32(*_u8(a,uint32(ax)+7))
if N-aw!=bu<<(uint(aw)%32)|bv{goto k
}
ay=N
az=0
goto C
y:ai=ad
aj=0
goto A
B:if uint32(ab)<=16{goto J
}
am=9607983
an=int32(*_u8(a,uint32(s)))
if an==0{goto K
}
I=s+1
p=am
J=16
u=an
L:ao=int32(*_u8(a,uint32(p)))
if u!=ao{z=p
A=u
goto g
}
if ao==0{z=p
A=u
goto g
}
if J==0{z=p
A=u
goto g
}
K=1
ap=p+K
aq=int32(*_u8(a,uint32(I)))
if aq!=0{I=I+K
p=ap
J=J-K
u=aq
goto L
}
z=ap
A=0
g:ar=z
as=A
M:bl=int32(*_u8(a,uint32(ar)))
if as-bl==0{goto I
}
Fn17928(m)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
Fn17929(m,9134436,924,8943410)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
at=0
Fn17930(m,20,391,at,at)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
e=l
f=c
g=j
goto b
J:Fn17928(m)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
Fn17929(m,9134436,920,8943410)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
al=0
Fn17930(m,20,392,al,al)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
e=l
f=c
g=j
goto b
K:ar=am
as=0
goto M
j:Fn17928(m)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
Fn17929(m,9134436,937,8943410)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
av=0
Fn17930(m,20,390,av,av)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
e=l
f=c
g=j
goto b
D:aC=0
goto E
F:base.MemoryCopy(m,aA+aC,bx,aB)
goto G
v:if d<0{goto e
}
B=d
C=h
N:if uint32(B)<4{goto e
}
switch B&-2-4{case 0,2:goto e
default:}
aI=8
aJ=B-aI
bP=int32(*_u8(a,uint32(C)+7))
bQ=int32(*_u8(a,uint32(C)+6))
O=bP|bQ<<(uint(aI)%32)
if uint32(aJ)<uint32(O){goto e
}
aK=aJ-O
if aK!=0{B=aK
C=O+C+8
goto N
}
bR= *_i32(a,uint32(i)+216)
aL= *_i32(a,uint32(bR))
if aL==0{goto O
}
bV= *_i32(a,uint32(aL)+12)
P=Fn18828(m,bV,d,9134436,840)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
if P==0{goto P
}
bX= *_i32(a,uint32(i)+216)
bY= *_i32(a,uint32(bX))
*_i32(a,uint32(bY)+12)=P
if d!=0{goto Q
}
R:bZ= *_i32(a,uint32(i)+216)
b0= *_i32(a,uint32(bZ))
*_i32(a,uint32(b0)+16)=d
n=h
D=d
S:if uint32(D)<4{goto c
}
aN=D& -2
if aN==4{goto c
}
if aN==6{goto c
}
aO=8
aP=D-aO
b1=int32(*_u8(a,uint32(n)+7))
b2=int32(*_u8(a,uint32(n)+6))
Q=b1|b2<<(uint(aO)%32)
if uint32(aP)<uint32(Q){goto c
}
b3=int32(*_u8(a,uint32(n)+5))
b4=int32(*_u8(a,uint32(n)+4))
R=8
aQ=b3|b4<<(uint(R)%32)
S= *_i32(a,uint32(n))
aR=int32(uint32((S^base.I32_rotr(S,int32(16)))&-16711936)>>(uint(R)%32))^base.I32_rotr(S,R)
if aR==464{goto T
}
W=0
cb=Fn16843(m,i,2,aQ,aR,10643,W,W,10644,W)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
if cb==0{goto c
}
U:aW=aP-Q
if aW!=0{n=n+Q+8
D=aW
goto S
}
aZ=1
V:w=aZ
goto d
P:aZ=0
goto V
c:Fn17928(m)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
Fn17929(m,9134436,853,8429867)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
aY=0
Fn17930(m,20,388,aY,aY)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
w=0
goto d
e:Fn17928(m)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
Fn17929(m,9134436,832,8429867)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
aX=0
Fn17930(m,20,388,aX,aX)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
w=0
goto d
O:Fn17928(m)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
Fn17929(m,9134436,836,8429867)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
aM=0
Fn17930(m,20,786691,aM,aM)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
w=0
goto d
Q:base.MemoryCopy(m,P,h,d)
goto R
T:aS=551
aT=550
q=Fn18826(m,12,9120936,544)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
v=Fn18826(m,8,9120936,546)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
if q==0{U=aS
V=aT
goto l
}
if v==0{U=aS
V=aT
goto l
}
T=0
*_i32(a,uint32(q)+8)=T
*_i32(a,uint32(q)+4)=10641
*_i32(a,uint32(q))=T
*_i32(a,uint32(v)+4)=10642
*_i32(a,uint32(v))=T
aU=1
b7=Fn16843(m,i,aU,aQ,464,10861,10862,q,10863,v)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
if b7!=0{aV=aU
goto W
}
U=571
V=570
l:Fn18829(m,q,9120936,V)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
Fn18829(m,v,9120936,U)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
aV=0
W:if aV!=0{goto U
}
goto c
goto c
}
func Fn18684(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var v,bg,c,bh,i,bi,w,ak,al,j,o,x,bj,k,bk,y int32
var am,bl,J,d,an,b,bm,p,ao,bn,ap,bo,z,bp,A,bq int32
var l,br,aq,bs,q,bt,K,ar,bu,bv,L,bw,bx,N,by,bz int32
var O,as,at,bA,au,av,aw,ax,ay,az,bB,aA,aB,P,bC,bD int32
var bE,bF,aC,aD,B,aE,bG,Q,bH,bI,bJ,bK,C,r,bL,D int32
var bM,bN,aF,aG,bO,bP,bQ,aH,aI,bR,bS,bT,aJ,aK,bU,bV int32
var bW,aL,bX,bY,bZ,b0,b1,b2,aM,aN,b3,aO,R,b4,b5,b6 int32
var b7,aP,S,aQ,b8,T,b9,ca,cb,s,aR,aS,U,E,cc,t int32
var aT,aU,aV,cd,ce,V,W,aW,aX,aY,aZ,a0,F,G,cf,n int32
var u,e,cg,h,ch,ci,cj,ck,cl,cm,cn,co,cp,cq,a1,cr int32
var cs,ct,a2,cu,cv,cw,a3,cx,a4,cy,a5,cz,cA,cB,cC,cD int32
var cE,cF,cG,cH,cI,cJ,X,a6,a7,Y,f,g,a8,cK,a9,Z int32
var cL,H,ba,I,aa,ab,bb,bc,cM,cN,ac,ad,ae,bd,cO,cP int32
var af,cQ,cR,be,bf,ag,ah,ai,aj,cS,cT,cU int32
v=0
bg=m.G0
c=bg-208
m.G0=c
*_i32(a,uint32(c)+12)=v
*_i32(a,uint32(c)+8)= -1
if l2==v{goto v
}
i=v
w:bi= *_i32(a,uint32(l1)+20)
w= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l5))=0
ak= *_i32(a,uint32(l1)+44)
if ak!=0{o=l4
x=ak
goto f
}
if 2047<uint32(l3){goto x
}
al=160
y:if l4!=0{goto z
}
j=al
A:if j==160{goto B
}
if j!=256{goto C
}
o=j
x=9380586
f:bj= *_i32(a,uint32(l1)+48)
k=Fn18003(m,l0,x,bj)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if k!=0{goto D
}
E:y=0
ag=y
ah=y
ai=y
aj=y
i:Fn17285(m,ah)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
Fn17373(m,ag)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
Fn17981(m,aj)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
m.G0=c+208
return ai
v:bh= *_i32(a,uint32(l1)+40)
i=bh
goto w
D:am=Fn18082(m,k)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
if am<=0{goto F
}
if uint32(l3)<=511{goto G
}
if o!=0{goto H
}
J=am<<3
I:d=int32(uint32(J)>>3)
if J&-72==160{goto j
}
if d==32{goto j
}
*_i32(a,uint32(l5))=32
p=0
d:ao=0
ag=ao
ah=ao
ai=p
aj=k
goto i
x:al=256
goto y
z:j=l4
goto A
B:o=j
x=9420218
goto f
C:if j!=224{*_i32(a,uint32(l5))=32
goto E
}
o=j
x=9394478
goto f
a:return 0
J:Fn17286(m,b)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
ap=Fn17288(m,b)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
z=Fn17288(m,b)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
A=Fn17288(m,b)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
l=Fn17288(m,b)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
aq=Fn17288(m,b)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
q=Fn17288(m,b)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if q==0{goto b
}
K=(l3+63)& -64
ar=K-1
bu=Fn17387(m,q,24142280,ar)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
if bu==0{goto b
}
if l2!=0{goto K
}
N=i&1
if N==0{goto k
}
if w!=0{goto L
}
M: *_i32(a,uint32(l5))=512
b:Y=0
l:f=0
g=Y
c:if b!=0{goto N
}
m:ag=f
ah=b
ai=g
aj=k
goto i
F:p=0
goto d
G: *_i32(a,uint32(l5))=131072
p=0
goto d
H:J=o
goto I
j:if w==0{goto n
}
if uint32(bi)<uint32(d){goto O
}
if d==0{goto n
}
base.MemoryCopy(m,c+48,w,d)
n:an=0
b=Fn17281(m,l0)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if b!=0{goto J
}
p=an
goto d
O: *_i32(a,uint32(l5))=262144
p=0
goto d
g:as= *_i32(a,uint32(l1))
if O!=0{goto P
}
at=as
Q:if at==0{goto R
}
cf= *_i32(a,uint32(l1)+4)
n=as
u=cf
S:e=Fn17372(m)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
if e==0{goto b
}
h=0
ch=Fn17374(m,e,n,b)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
if ch==0{f=e
g=h
goto c
}
if l2!=0{goto T
}
if i&2!=0{goto U
}
V:cI=Fn18127(m,l6,3,1)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
if cI==0{f=e
g=h
goto c
}
X=e
o:a6=2
if i&a6!=0{goto W
}
a7=1
X:f=X
g=a7
goto c
K:L=0
bw= *_i32(a,uint32(l1)+4)
bx= *_i32(a,uint32(l1))
if base.B2i32(bw==L)==base.B2i32(bx!=L){*_i32(a,uint32(l5))=2048
f=L
g=an
goto c
}
O=i&1
goto g
k:if i&2==0{O=N
goto g
}
bz= *_i32(a,uint32(l1)+8)
if bz!=0{O=N
goto g
}
*_i32(a,uint32(l5))=1024
goto b
L:by= *_i32(a,uint32(l1)+24)
if 0<=by{goto k
}
goto M
P:at=0
goto Q
R:bA=base.I32_div_u_s(ar,int32(160))
au=1
av=K<<2-au
aw=d-au
ax=aw+(c+80)
ay=base.B2i32(w!=0)
az=v
Y:if b==0{goto Z
}
bB= *_i32(a,uint32(b)+48)
aA=bB
aa:aB=ay
P=az
ab:bC=Fn18127(m,l6,0,P)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
if bC==0{goto b
}
if aB&1==0{goto ac
}
ad:aC=0
aD=base.B2i32(d==aC)
if aD==aC{goto ae
}
af:if aD==0{goto ag
}
ah:if d==0{goto p
}
B=aw
ai:aE=c+16+B
bG=int32(*_u8(a,uint32(aE)))
Q=bG+1
*_u8(a,uint32(aE))=uint8(Q)
if B<=0{goto p
}
if Q&255!=Q{B=B-1
goto ai
}
p:bH=Fn18001(m,c+48,d,c+80,0,k)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
if bH==0{goto b
}
bJ=Fn18001(m,c+16,d,c+144,0,k)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if bJ==0{goto b
}
if d!=0{goto aj
}
ak:bX=int32(*_u8(a,uint32(c)+80))
bY=bX|128
*_u8(a,uint32(c)+80)=uint8(bY)
bZ=int32(*_u8(a,uint32(ax)))
b0=bZ|1
*_u8(a,uint32(ax))=uint8(b0)
b1=Fn17317(m,c+80,d,A)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
if b1==0{goto b
}
aM=P+1
aN=Fn18132(m,A,b,l6)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
if aN<=0{goto al
}
R=0
b4=Fn18127(m,l6,2,R)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
if b4==0{Y=R
goto l
}
b6=Fn18127(m,l6,3,0)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
if b6==0{Y=R
goto l
}
if l2!=0{S=av
goto q
}
aP= *_i32(a,uint32(l1)+24)
if aP<=av{S=aP
goto q
}
*_i32(a,uint32(l5))=4096
goto b
am:b9=Fn18127(m,l6,2,1)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
if b9==0{goto b
}
if l2!=0{goto r
}
cb= *_i32(a,uint32(c)+12)
if S!=cb{goto an
}
s= *_i32(a,uint32(l1))
if s!=0{goto ao
}
aR=0
ap:if aR==0{goto aq
}
U= *_i32(a,uint32(l)+12)
if U!=0{goto ar
}
E=1
as:cc= *_i32(a,uint32(s)+12)
if U!=cc{F=E
goto e
}
t= *_i32(a,uint32(l)+4)
aT= *_i32(a,uint32(s)+4)
if aT<t{F=E
goto e
}
if U!=0{goto at
}
aU= -1
au:if t<aT{goto s
}
if t<=0{goto av
}
aV=t<<2-4
cd= *_i32(a,uint32(l))
ce= *_i32(a,uint32(s))
V=aV+cd
W=ce+aV
aW=t+1
aw:aX= *_i32(a,uint32(V))
aY= *_i32(a,uint32(W))
if uint32(aY)<uint32(aX){F=E
goto e
}
if uint32(aX)<uint32(aY){goto s
}
aZ=4
a0=aW-1
if 2<=a0{V=V-aZ
W=W-aZ
aW=a0
goto aw
}
G=0
h:if G==0{goto r
}
*_i32(a,uint32(l5))=8192
goto b
Z:aA=0
goto aa
ac:bE=Fn19282(m,aA,c+48,d,0)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
if bE<=0{goto b
}
goto ad
ae:base.MemoryCopy(m,c+16,c+48,d)
goto af
ag:base.MemoryCopy(m,c+144,c+48,d)
goto ah
aj:C=0
ax:r=c+80+C
bL=int32(*_u8(a,uint32(r)))
D=c+144+C
bM=int32(*_u8(a,uint32(D)))
bN=bL^bM
*_u8(a,uint32(r))=uint8(bN)
aF=1
aG=r+aF
bO=int32(*_u8(a,uint32(aG)))
bP=int32(*_u8(a,uint32(D+aF)))
bQ=bO^bP
*_u8(a,uint32(aG))=uint8(bQ)
aH=2
aI=r+aH
bR=int32(*_u8(a,uint32(aI)))
bS=int32(*_u8(a,uint32(D+aH)))
bT=bR^bS
*_u8(a,uint32(aI))=uint8(bT)
aJ=3
aK=r+aJ
bU=int32(*_u8(a,uint32(aK)))
bV=int32(*_u8(a,uint32(D+aJ)))
bW=bU^bV
*_u8(a,uint32(aK))=uint8(bW)
aL=C+4
if d!=aL{C=aL
goto ax
}
goto ak
al:aO=0
if aN==aO{aB=aO
P=aM
goto ab
}
goto b
q:aQ=Fn18682(m,b,k,S,bA,c+16,d,A,l,K,l6,c+12,l5)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
if!(aQ<=0){goto am
}
T=0
if aQ!= -1{ay=T
az=aM
goto Y
}
f=T
g=T
goto c
r:if i&3==1{X=0
goto o
}
n=l
u=A
goto S
an: *_i32(a,uint32(l5))=65536
goto b
ao:aR=l
goto ap
aq:if l!=0{goto ay
}
aS=base.B2i32(s!=0)
az:G=aS
goto h
ay:aS= -1
goto az
ar:E= -1
goto as
e:G=F
goto h
at:aU=1
goto au
s:F=aU
goto e
av:G=0
goto h
T:cj=Fn17351(m,q,n,24142280)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
if cj==0{f=e
g=h
goto c
}
cl=Fn17297(m,ap,0,q,u,b)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
if cl==0{f=e
g=h
goto c
}
cn=Fn18683(m,b,e,z,aq,n,ap,q,c+8)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
if cn==0{f=e
g=h
goto c
}
cp=Fn18127(m,l6,3,1)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
if cp==0{f=e
g=h
goto c
}
a1= *_i32(a,uint32(l1))
if a1!=n{goto aA
}
aB:a2= *_i32(a,uint32(l1)+4)
if a2!=u{goto aC
}
aD:a3= *_i32(a,uint32(l1)+8)
if a3!=z{goto aE
}
a5=z
aF:cz= *_i32(a,uint32(l1))
if cz==0{f=e
g=h
goto c
}
cA= *_i32(a,uint32(l1)+4)
if cA==0{f=e
g=h
goto c
}
if a5==0{f=e
g=h
goto c
}
cB= *_i32(a,uint32(c)+12)
cC=Fn18675(m,l1,c+48,d,cB)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
if cC==0{f=e
g=h
goto c
}
cE= *_i32(a,uint32(c)+8)
*_i32(a,uint32(l1)+36)=cE
X=e
goto o
aA:Fn17307(m,a1)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
cs=Fn17311(m,n)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
*_i32(a,uint32(l1))=cs
goto aB
aC:Fn17307(m,a2)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
cv=Fn17311(m,u)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
*_i32(a,uint32(l1)+4)=cv
goto aD
aE:Fn17307(m,a3)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
a4=Fn17311(m,z)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
*_i32(a,uint32(l1)+8)=a4
a5=a4
goto aF
U:cF= *_i32(a,uint32(l1)+8)
cG=Fn18687(m,b,e,n,u,cF,aq,l5)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
if cG==0{f=e
g=h
goto c
}
goto V
W:a7=a6
goto X
N:a8= *_i32(a,uint32(b)+36)
if a8!=0{goto aG
}
cK= *_i32(a,uint32(b)+24)
a9=cK-1
*_i32(a,uint32(b)+24)=a9
Z= *_i32(a,uint32(b)+32)
cL= *_i32(a,uint32(b)+20)
H= *_i32(a,uint32(cL+a9<<2))
if uint32(Z)<=uint32(H){goto t
}
ba= *_i32(a,uint32(b)+12)
I=Z-H
*_i32(a,uint32(b)+12)=ba-I
aa=1
ab=(ba-aa)&15
if I&aa==0{ac=I
ad=ab
goto u
}
bb=1
bc=I-bb
if ab!=0{ac=bc
ad=ab-bb
goto u
}
cM= *_i32(a,uint32(b)+4)
cN= *_i32(a,uint32(cM)+320)
*_i32(a,uint32(b)+4)=cN
ac=bc
ad=15
u:if Z==H+aa{goto t
}
ae=ad
bd=ac
aH:if ae==0{goto aI
}
af=ae-1
aJ:if af!=0{goto aK
}
cQ= *_i32(a,uint32(b)+4)
cR= *_i32(a,uint32(cQ)+320)
*_i32(a,uint32(b)+4)=cR
be=15
aL:bf=bd-2
if bf!=0{ae=be
bd=bf
goto aH
}
t: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=H
goto m
aG: *_i32(a,uint32(b)+36)=a8-1
goto m
aI:cO= *_i32(a,uint32(b)+4)
cP= *_i32(a,uint32(cO)+320)
*_i32(a,uint32(b)+4)=cP
af=15
goto aJ
aK:be=af-1
goto aL
}
func Fn19356(m*base.Module,l0 int32)int32{a:=m.M
var k,c4,c5,c6,c7,c8,c9,da,bg,db,dc,bh,dd,G,l,ai int32
var aj,ak,de,bi,df,al,H,bj,bk,bl,am,bm,bn,an,ao,bo int32
var bp,ap,aq,bq,ar,as,br,at,au,bs,bt,bu,bv,bw,bx,by int32
var bz,dg,av,bA,bB,aw,bC,ax,ay,bD,az,aA,bE,aB,aC,bF int32
var bG,n,bH,aD,dh,di,bI,dj,f,b,dk,c,dl,o,dm,i int32
var dn,g,do,dp,e,dq,dr,ds,bJ,dt,aE,bK,du,dv,dw,dx int32
var aF,dy,dz,bL,dA,bM,bN,dB,dC,dD,bO,dE,dF,aG,dG,bP int32
var dH,dI,dJ,dK,dL,aH,dM,bQ,dN,dO,dP,dQ,dR,aI,dS,aJ int32
var bR,p,aK,I,dT,dU,dV,J,dW,dX,dY,dZ,d0,aL,d1,aM int32
var bS,bT,d2,d3,d4,d5,q,aN,K,d6,d7,d8,L,d9,ea,eb int32
var bU,r,bV,bW,aO,N,ec,s,bX,bY,bZ,ed,ee,aP,aQ,b0 int32
var b1,b2,b3,b4,O,P,ef,b5,eg,b6,b7,eh,b8,ei,ej,ek int32
var el,em,en,eo,ep,eq,er,es,et,t,aR,Q,eu,ev,ew,R int32
var ex,ey,ez,eA,eB,eC,eD,eE,eF,b9,eG,eH,eI,eJ,ca,eK int32
var eL,eM,eN,aS,eO,eP,aT,eQ,u,eR,eS,eT,eU,eV,eW,eX int32
var eY,eZ,v,cb,cc,aU,S,e0,w,cd,ce,cf,e1,e2,aV,aW int32
var cg,ch,ci,cj,ck,T,U,e3,e4,aX,e5,cl,e6,e7,e8,e9 int32
var fa,fb,x,cm,cn,aY,V,fc,y,co,cp,cq,fd,fe,aZ,a0 int32
var cr,cs,ct,cu,cv,W,X,ff,fg,a1,fh,cw,fi,fj,fk,fl int32
var z,cx,cy,a2,Y,fm,A,cz,cA,cB,fn,fo,a3,a4,cC,cD int32
var cE,cF,cG,Z,aa,fp,fq,a5,fr,j,cH,B,a6,ab,fs,ft int32
var fu,h,fv,fw,fx,fy,fz,fA,C,cI,cJ,a7,ac,fB,D,cK int32
var cL,cM,fC,fD,a8,a9,cN,cO,cP,cQ,cR,ad,ae,fE,fF,ba int32
var fG,cS,fH,fI,fJ,fK,E,cT,cU,bb,af,fL,F,cV,cW,cX int32
var fM,fN,bc,bd,cY,cZ,c0,c1,c2,ag,ah,fO,fP,be,fQ,bf int32
var c3,d,fR,fS,fT,fU,fV,fW int32
k=0
c4= *_i32(a,uint32(l0)+28)
if c4==k{goto d
}
c5= *_i32(a,uint32(l0)+32)
if c5==0{goto d
}
c6= *_i32(a,uint32(l0)+16)
if c6==0{goto d
}
c7= *_i32(a,uint32(l0)+20)
if c7==0{goto d
}
c8= *_i32(a,uint32(l0)+24)
if c8!=0{goto I
}
d:Fn17928(m)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
Fn17929(m,9127997,31,8930985)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
bg=0
Fn17930(m,4,147,bg,bg)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
return 0
I:dc= *_i32(a,uint32(l0)+8)
if dc!=1{f=k
goto v
}
bh= *_i32(a,uint32(l0)+72)
if bh==0{goto J
}
dd= *_i32(a,uint32(bh))
G=dd
K:if 0<G{goto L
}
M:Fn17928(m)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
Fn17929(m,9127997,40,8930985)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
bI=0
Fn17930(m,4,167,bI,bI)
a=m.M
dj=m.ExcPending
if dj==0{return 0
}
a:return 0
v:b=Fn17308(m)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
c=Fn17308(m)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
o=Fn17308(m)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
i=Fn17308(m)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
g=Fn17308(m)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
dp= *_i32(a,uint32(l0)+4)
e=Fn17281(m,dp)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
if b==0{goto c
}
if c==0{goto c
}
if o==0{goto c
}
if i==0{goto c
}
if g==0{goto c
}
if e!=0{goto N
}
c:Fn17928(m)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
Fn17929(m,9127997,54,8930985)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
bJ=0
Fn17930(m,4,524291,bJ,bJ)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
d= -1
b:Fn17307(m,b)
a=m.M
fR=m.ExcPending
if fR!=0{goto a
}
Fn17307(m,c)
a=m.M
fS=m.ExcPending
if fS!=0{goto a
}
Fn17307(m,o)
a=m.M
fT=m.ExcPending
if fT!=0{goto a
}
Fn17307(m,i)
a=m.M
fU=m.ExcPending
if fU!=0{goto a
}
Fn17307(m,g)
a=m.M
fV=m.ExcPending
if fV!=0{goto a
}
Fn17285(m,e)
a=m.M
fW=m.ExcPending
if fW!=0{goto a
}
return d
J:G= -1
goto K
L:l= *_i32(a,uint32(l0)+16)
ai=0
aj= *_i32(a,uint32(l)+4)
ak=aj-1
de=int32(*_u8(a,uint32(l)+16))
if de&4!=0{goto O
}
if aj==0{goto P
}
dg= *_i32(a,uint32(l))
av= *_i32(a,uint32(dg+ak<<2))
bA=0
bB=16
aw=int32(uint32(av)>>(uint(bB)%32))
if aw!=0{goto Q
}
bC=bA
R:if aw!=0{goto S
}
ax=av
T:ay=int32(uint32(ax)>>8)
if ay!=0{goto U
}
bD=0
V:if ay!=0{goto W
}
az=ax
X:aA=int32(uint32(az)>>4)
if aA!=0{goto Y
}
bE=0
Z:if aA!=0{goto aa
}
aB=az
ab:aC=int32(uint32(aB)>>2)
if aC!=0{goto ac
}
bF=0
ad:if aC!=0{goto ae
}
bG=aB
af:n=ak<<5|base.B2i32(av!=bA)|bC|bD|bE|bF+base.B2i32(1<uint32(bG))
w:if n<1024{goto ag
}
if uint32(n)<4096{goto ah
}
if uint32(n)<8192{goto ai
}
bH=5
aj:aD=bH
x:if G+2<=aD{f=G
goto v
}
goto M
O:bi= *_i32(a,uint32(l)+8)
if 0<bi{goto ak
}
by=ai
al:if aj!=0{goto am
}
bz=0
an:n=bz
goto w
ak:df= *_i32(a,uint32(l))
al=df
H=ak
bj=ai
bk=bi
bl=ai
ao:if H!=0{goto ap
}
am= -1
aq:bm=0
bn=16
an= *_i32(a,uint32(al))
ao=int32(uint32(an)>>(uint(bn)%32))
if ao!=0{goto ar
}
bo=bm
as:bp=0
if ao!=0{goto at
}
ap=an
au:aq=int32(uint32(ap)>>8)
if aq!=0{goto av
}
bq=bp
aw:if aq!=0{goto ax
}
ar=ap
ay:as=int32(uint32(ar)>>4)
if as!=0{goto az
}
br=0
aA:if as!=0{goto aB
}
at=ar
aC:au=int32(uint32(at)>>2)
if au!=0{goto aD
}
bs=0
aE:if au!=0{goto aF
}
bt=at
aG:if H!=0{goto aH
}
bu=bo|base.B2i32(an!=bp)|bq|br|bs+base.B2i32(1<uint32(bt))
aI:bv=(am^-1)&32+bj+bu
bw=1
bx=bk-bw
if bx!=0{al=al+4
H=H-bw
bj=bv
bk=bx
bl=am
goto ao
}
by=bv
goto al
ap:am=bl
goto aq
ar:bo=bn
goto as
at:ap=ao
goto au
av:bq=8
goto aw
ax:ar=aq
goto ay
az:br=4
goto aA
aB:at=as
goto aC
aD:bs=2
goto aE
aF:bt=au
goto aG
aH:bu=bm
goto aI
am:bz=by
goto an
P:n=0
goto w
Q:bC=bB
goto R
S:ax=aw
goto T
U:bD=8
goto V
W:az=ay
goto X
Y:bE=4
goto Z
aa:aB=aA
goto ab
ac:bF=2
goto ad
ae:bG=aC
goto af
ag:aD=2
goto x
ah:aD=3
goto x
ai:bH=4
goto aj
N:aE= *_i32(a,uint32(l0)+20)
bK=0
du= *_i32(a,uint32(aE)+4)
if du!=1{aF=bK
goto y
}
dv= *_i32(a,uint32(aE))
dw= *_i32(a,uint32(dv))
if dw!=1{aF=bK
goto y
}
dx= *_i32(a,uint32(aE)+12)
aF=base.B2i32(dx==0)
y:if aF==0{goto aJ
}
Fn17928(m)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
Fn17929(m,9127997,60,8930985)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
bL=0
Fn17930(m,4,101,bL,bL)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
bM=k
aK:bN= *_i32(a,uint32(l0)+20)
dB= *_i32(a,uint32(bN)+4)
if dB<=0{goto aL
}
dC= *_i32(a,uint32(bN))
dD= *_i32(a,uint32(dC))
bO=dD&1
aM:if bO==0{goto aN
}
bP=bM
aO:dH= *_i32(a,uint32(l0)+28)
dI=Fn18132(m,dH,e,0)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
if dI!=1{goto aP
}
bQ=bP
aQ:dN= *_i32(a,uint32(l0)+32)
dO=Fn18132(m,dN,e,0)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
if dO!=1{goto aR
}
aJ=bQ
aS:if f!=0{goto aT
}
bT=aJ
aU:d2= *_i32(a,uint32(l0)+28)
d3= *_i32(a,uint32(l0)+32)
d4=Fn17381(m,b,d2,d3,e)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
if d4==0{goto aV
}
if f==0{goto z
}
q=0
aW:aN= *_i32(a,uint32(l0)+72)
K=0
if aN==K{L=K
goto l
}
if q<0{L=K
goto l
}
d6= *_i32(a,uint32(aN))
if d6<=q{L=K
goto l
}
d7= *_i32(a,uint32(aN)+4)
d8= *_i32(a,uint32(d7+q<<2))
L=d8
l:d9= *_i32(a,uint32(L))
ea=Fn17381(m,b,b,d9,e)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
if ea!=0{goto aX
}
d= -1
goto b
aJ:bM=1
goto aK
aL:bO=0
goto aM
aN:Fn17928(m)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
Fn17929(m,9127997,64,8930985)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
aG=0
Fn17930(m,4,101,aG,aG)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
bP=aG
goto aO
aP:Fn17928(m)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
Fn17929(m,9127997,70,8930985)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
aH=0
Fn17930(m,4,128,aH,aH)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
bQ=aH
goto aQ
aR:Fn17928(m)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
Fn17929(m,9127997,76,8930985)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
aI=0
Fn17930(m,4,129,aI,aI)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
aJ=aI
goto aS
aT:bR=aJ
p=k
aY:aK= *_i32(a,uint32(l0)+72)
I=0
if aK==I{J=I
goto m
}
if p<0{J=I
goto m
}
dT= *_i32(a,uint32(aK))
if dT<=p{J=I
goto m
}
dU= *_i32(a,uint32(aK)+4)
dV= *_i32(a,uint32(dU+p<<2))
J=dV
m:dW= *_i32(a,uint32(J))
dX=Fn18132(m,dW,e,0)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
if dX!=1{goto aZ
}
aM=bR
a0:bS=p+1
if f!=bS{bR=aM
p=bS
goto aY
}
bT=aM
goto aU
aZ:Fn17928(m)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
Fn17929(m,9127997,84,8930985)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
aL=0
Fn17930(m,4,170,aL,aL)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
aM=aL
goto a0
aV:d= -1
goto b
z:r= *_i32(a,uint32(l0)+16)
if r!=0{goto a1
}
bV=0
a2:if bV==0{goto a3
}
aO= *_i32(a,uint32(b)+12)
if aO!=0{goto a4
}
N=1
a5:ec= *_i32(a,uint32(r)+12)
if aO!=ec{O=N
goto e
}
s= *_i32(a,uint32(b)+4)
bX= *_i32(a,uint32(r)+4)
if bX<s{O=N
goto e
}
if aO!=0{goto a6
}
bY= -1
a7:if s<bX{goto A
}
if s<=0{goto a8
}
bZ=s<<2-4
ed= *_i32(a,uint32(b))
ee= *_i32(a,uint32(r))
aP=bZ+ed
aQ=ee+bZ
b0=s+1
a9:b1= *_i32(a,uint32(aP))
b2= *_i32(a,uint32(aQ))
if uint32(b2)<uint32(b1){O=N
goto e
}
if uint32(b1)<uint32(b2){goto A
}
b3=4
b4=b0-1
if 2<=b4{aP=aP-b3
aQ=aQ-b3
b0=b4
goto a9
}
P=0
n:if P!=0{goto ba
}
b8=bT
bb:ei= *_i32(a,uint32(l0)+28)
ej=Fn17351(m,b,ei,24142280)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
if ej==0{goto bc
}
el= *_i32(a,uint32(l0)+32)
em=Fn17351(m,c,el,24142280)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
if em==0{goto bd
}
eo=Fn17381(m,i,b,c,e)
a=m.M
ep=m.ExcPending
if ep!=0{goto a
}
if eo==0{goto be
}
eq=Fn17365(m,g,b,c,e)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
if eq==0{goto bf
}
es=Fn17297(m,g,0,i,g,e)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
if es==0{goto bg
}
if f==0{goto B
}
t=0
bh:aR= *_i32(a,uint32(l0)+72)
Q=0
if aR==Q{R=Q
goto o
}
if t<0{R=Q
goto o
}
eu= *_i32(a,uint32(aR))
if eu<=t{R=Q
goto o
}
ev= *_i32(a,uint32(aR)+4)
ew= *_i32(a,uint32(ev+t<<2))
R=ew
o:ex= *_i32(a,uint32(R))
ey=Fn17351(m,o,ex,24142280)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
if ey==0{goto bi
}
eA=Fn17381(m,i,g,o,e)
a=m.M
eB=m.ExcPending
if eB!=0{goto a
}
if eA==0{goto bj
}
eC=Fn17365(m,g,g,o,e)
a=m.M
eD=m.ExcPending
if eD!=0{goto a
}
if eC==0{goto bk
}
eE=Fn17297(m,g,0,i,g,e)
a=m.M
eF=m.ExcPending
if eF!=0{goto a
}
if eE!=0{goto bl
}
d= -1
goto b
aX:bU=q+1
if bU!=f{q=bU
goto aW
}
goto z
a1:bV=b
goto a2
a3:if b!=0{goto bm
}
bW=base.B2i32(r!=0)
bn:P=bW
goto n
bm:bW= -1
goto bn
a4:N= -1
goto a5
e:P=O
goto n
a6:bY=1
goto a7
A:O=bY
goto e
a8:P=0
goto n
ba:Fn17928(m)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
if f!=0{goto bo
}
b5=105
bp:Fn17929(m,9127997,b5,8930985)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
if f!=0{goto bq
}
b6=127
br:b7=0
Fn17930(m,4,b6,b7,b7)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
b8=0
goto bb
bo:b5=103
goto bp
bq:b6=172
goto br
bc:d= -1
goto b
bd:d= -1
goto b
be:d= -1
goto b
bf:d= -1
goto b
bg:d= -1
goto b
B:eG= *_i32(a,uint32(l0)+24)
eH= *_i32(a,uint32(l0)+20)
eI=Fn17359(m,b,eG,eH,g,e)
a=m.M
eJ=m.ExcPending
if eJ!=0{goto a
}
if eI==0{goto bs
}
ca=0
eK= *_i32(a,uint32(b)+4)
if eK!=1{aS=ca
goto C
}
eL= *_i32(a,uint32(b))
eM= *_i32(a,uint32(eL))
if eM!=1{aS=ca
goto C
}
eN= *_i32(a,uint32(b)+12)
aS=base.B2i32(eN==0)
C:if aS==0{goto bt
}
u=b8
bu:eR= *_i32(a,uint32(l0)+36)
if eR==0{j=u
goto f
}
eS= *_i32(a,uint32(l0)+40)
if eS==0{j=u
goto f
}
eT= *_i32(a,uint32(l0)+44)
if eT==0{j=u
goto f
}
eU= *_i32(a,uint32(l0)+28)
eV=Fn17351(m,b,eU,24142280)
a=m.M
eW=m.ExcPending
if eW!=0{goto a
}
if eV==0{goto bv
}
eX= *_i32(a,uint32(l0)+24)
eY=Fn17297(m,0,c,eX,b,e)
a=m.M
eZ=m.ExcPending
if eZ!=0{goto a
}
if eY==0{goto bw
}
v= *_i32(a,uint32(l0)+36)
if v!=0{goto bx
}
cb=0
by:if cb==0{goto bz
}
aU= *_i32(a,uint32(c)+12)
if aU!=0{goto bA
}
S=1
bB:e0= *_i32(a,uint32(v)+12)
if aU!=e0{T=S
goto g
}
w= *_i32(a,uint32(c)+4)
cd= *_i32(a,uint32(v)+4)
if cd<w{T=S
goto g
}
if aU!=0{goto bC
}
ce= -1
bD:if w<cd{goto D
}
if w<=0{goto bE
}
cf=w<<2-4
e1= *_i32(a,uint32(c))
e2= *_i32(a,uint32(v))
aV=cf+e1
aW=e2+cf
cg=w+1
bF:ch= *_i32(a,uint32(aV))
ci= *_i32(a,uint32(aW))
if uint32(ci)<uint32(ch){T=S
goto g
}
if uint32(ch)<uint32(ci){goto D
}
cj=4
ck=cg-1
if 2<=ck{aV=aV-cj
aW=aW-cj
cg=ck
goto bF
}
U=0
p:if U!=0{goto bG
}
cl=u
bH:e6= *_i32(a,uint32(l0)+32)
e7=Fn17351(m,b,e6,24142280)
a=m.M
e8=m.ExcPending
if e8!=0{goto a
}
if e7==0{goto bI
}
e9= *_i32(a,uint32(l0)+24)
fa=Fn17297(m,0,c,e9,b,e)
a=m.M
fb=m.ExcPending
if fb!=0{goto a
}
if fa==0{goto bJ
}
x= *_i32(a,uint32(l0)+40)
if x!=0{goto bK
}
cm=0
bL:if cm==0{goto bM
}
aY= *_i32(a,uint32(c)+12)
if aY!=0{goto bN
}
V=1
bO:fc= *_i32(a,uint32(x)+12)
if aY!=fc{W=V
goto h
}
y= *_i32(a,uint32(c)+4)
co= *_i32(a,uint32(x)+4)
if co<y{W=V
goto h
}
if aY!=0{goto bP
}
cp= -1
bQ:if y<co{goto E
}
if y<=0{goto bR
}
cq=y<<2-4
fd= *_i32(a,uint32(c))
fe= *_i32(a,uint32(x))
aZ=cq+fd
a0=fe+cq
cr=y+1
bS:cs= *_i32(a,uint32(aZ))
ct= *_i32(a,uint32(a0))
if uint32(ct)<uint32(cs){W=V
goto h
}
if uint32(cs)<uint32(ct){goto E
}
cu=4
cv=cr-1
if 2<=cv{aZ=aZ-cu
a0=a0-cu
cr=cv
goto bS
}
X=0
q:if X!=0{goto bT
}
cw=cl
bU:fi= *_i32(a,uint32(l0)+32)
fj= *_i32(a,uint32(l0)+28)
fk=Fn17364(m,b,fi,fj,e)
a=m.M
fl=m.ExcPending
if fl!=0{goto a
}
if fk==0{goto bV
}
z= *_i32(a,uint32(l0)+44)
if z!=0{goto bW
}
cx=0
bX:if cx==0{goto bY
}
a2= *_i32(a,uint32(b)+12)
if a2!=0{goto bZ
}
Y=1
b0:fm= *_i32(a,uint32(z)+12)
if a2!=fm{Z=Y
goto i
}
A= *_i32(a,uint32(b)+4)
cz= *_i32(a,uint32(z)+4)
if cz<A{Z=Y
goto i
}
if a2!=0{goto b1
}
cA= -1
b2:if A<cz{goto F
}
if A<=0{goto b3
}
cB=A<<2-4
fn= *_i32(a,uint32(b))
fo= *_i32(a,uint32(z))
a3=cB+fn
a4=fo+cB
cC=A+1
b4:cD= *_i32(a,uint32(a3))
cE= *_i32(a,uint32(a4))
if uint32(cE)<uint32(cD){Z=Y
goto i
}
if uint32(cD)<uint32(cE){goto F
}
cF=4
cG=cC-1
if 2<=cG{a3=a3-cF
a4=a4-cF
cC=cG
goto b4
}
aa=0
r:if aa==0{j=cw
goto f
}
Fn17928(m)
a=m.M
fp=m.ExcPending
if fp!=0{goto a
}
Fn17929(m,9127997,196,8930985)
a=m.M
fq=m.ExcPending
if fq!=0{goto a
}
a5=0
Fn17930(m,4,126,a5,a5)
a=m.M
fr=m.ExcPending
if fr!=0{goto a
}
j=a5
f:if f==0{d=j
goto b
}
cH=j
B=k
b5:a6= *_i32(a,uint32(l0)+72)
ab=0
if a6==ab{h=ab
goto s
}
if B<0{h=ab
goto s
}
fs= *_i32(a,uint32(a6))
if fs<=B{h=ab
goto s
}
ft= *_i32(a,uint32(a6)+4)
fu= *_i32(a,uint32(ft+B<<2))
h=fu
s:fv= *_i32(a,uint32(h))
fw=Fn17351(m,b,fv,24142280)
a=m.M
fx=m.ExcPending
if fx!=0{goto a
}
if fw==0{goto b6
}
fy= *_i32(a,uint32(l0)+24)
fz=Fn17297(m,0,c,fy,b,e)
a=m.M
fA=m.ExcPending
if fA!=0{goto a
}
if fz==0{goto b7
}
C= *_i32(a,uint32(h)+4)
if C!=0{goto b8
}
cI=0
b9:if cI==0{goto ca
}
a7= *_i32(a,uint32(c)+12)
if a7!=0{goto cb
}
ac=1
cc:fB= *_i32(a,uint32(C)+12)
if a7!=fB{ad=ac
goto j
}
D= *_i32(a,uint32(c)+4)
cK= *_i32(a,uint32(C)+4)
if cK<D{ad=ac
goto j
}
if a7!=0{goto cd
}
cL= -1
ce:if D<cK{goto G
}
if D<=0{goto cf
}
cM=D<<2-4
fC= *_i32(a,uint32(c))
fD= *_i32(a,uint32(C))
a8=cM+fC
a9=fD+cM
cN=D+1
cg:cO= *_i32(a,uint32(a8))
cP= *_i32(a,uint32(a9))
if uint32(cP)<uint32(cO){ad=ac
goto j
}
if uint32(cO)<uint32(cP){goto G
}
cQ=4
cR=cN-1
if 2<=cR{a8=a8-cQ
a9=a9-cQ
cN=cR
goto cg
}
ae=0
t:if ae!=0{goto ch
}
cS=cH
ci:fH= *_i32(a,uint32(h)+12)
fI= *_i32(a,uint32(h))
fJ=Fn17364(m,b,fH,fI,e)
a=m.M
fK=m.ExcPending
if fK!=0{goto a
}
if fJ==0{goto cj
}
E= *_i32(a,uint32(h)+8)
if E!=0{goto ck
}
cT=0
cl:if cT==0{goto cm
}
bb= *_i32(a,uint32(b)+12)
if bb!=0{goto cn
}
af=1
co:fL= *_i32(a,uint32(E)+12)
if bb!=fL{ag=af
goto k
}
F= *_i32(a,uint32(b)+4)
cV= *_i32(a,uint32(E)+4)
if cV<F{ag=af
goto k
}
if bb!=0{goto cp
}
cW= -1
cq:if F<cV{goto H
}
if F<=0{goto cr
}
cX=F<<2-4
fM= *_i32(a,uint32(b))
fN= *_i32(a,uint32(E))
bc=cX+fM
bd=fN+cX
cY=F+1
cs:cZ= *_i32(a,uint32(bc))
c0= *_i32(a,uint32(bd))
if uint32(c0)<uint32(cZ){ag=af
goto k
}
if uint32(cZ)<uint32(c0){goto H
}
c1=4
c2=cY-1
if 2<=c2{bc=bc-c1
bd=bd-c1
cY=c2
goto cs
}
ah=0
u:if ah!=0{goto ct
}
bf=cS
cu:c3=B+1
if f!=c3{cH=bf
B=c3
goto b5
}
d=bf
goto b
bi:d= -1
goto b
bj:d= -1
goto b
bk:d= -1
goto b
bl:b9=t+1
if f==b9{goto B
}
t=b9
goto bh
bs:d= -1
goto b
bt:Fn17928(m)
a=m.M
eO=m.ExcPending
if eO!=0{goto a
}
Fn17929(m,9127997,157,8930985)
a=m.M
eP=m.ExcPending
if eP!=0{goto a
}
aT=0
Fn17930(m,4,123,aT,aT)
a=m.M
eQ=m.ExcPending
if eQ!=0{goto a
}
u=aT
goto bu
bv:d= -1
goto b
bw:d= -1
goto b
bx:cb=c
goto by
bz:if c!=0{goto cv
}
cc=base.B2i32(v!=0)
cw:U=cc
goto p
cv:cc= -1
goto cw
bA:S= -1
goto bB
g:U=T
goto p
bC:ce=1
goto bD
D:T=ce
goto g
bE:U=0
goto p
bG:Fn17928(m)
a=m.M
e3=m.ExcPending
if e3!=0{goto a
}
Fn17929(m,9127997,172,8930985)
a=m.M
e4=m.ExcPending
if e4!=0{goto a
}
aX=0
Fn17930(m,4,124,aX,aX)
a=m.M
e5=m.ExcPending
if e5!=0{goto a
}
cl=aX
goto bH
bI:d= -1
goto b
bJ:d= -1
goto b
bK:cm=c
goto bL
bM:if c!=0{goto cx
}
cn=base.B2i32(x!=0)
cy:X=cn
goto q
cx:cn= -1
goto cy
bN:V= -1
goto bO
h:X=W
goto q
bP:cp=1
goto bQ
E:W=cp
goto h
bR:X=0
goto q
bT:Fn17928(m)
a=m.M
ff=m.ExcPending
if ff!=0{goto a
}
Fn17929(m,9127997,186,8930985)
a=m.M
fg=m.ExcPending
if fg!=0{goto a
}
a1=0
Fn17930(m,4,125,a1,a1)
a=m.M
fh=m.ExcPending
if fh!=0{goto a
}
cw=a1
goto bU
bV:d= -1
goto b
bW:cx=b
goto bX
bY:if b!=0{goto cz
}
cy=base.B2i32(z!=0)
cA:aa=cy
goto r
cz:cy= -1
goto cA
bZ:Y= -1
goto b0
i:aa=Z
goto r
b1:cA=1
goto b2
F:Z=cA
goto i
b3:aa=0
goto r
b6:d= -1
goto b
b7:d= -1
goto b
b8:cI=c
goto b9
ca:if c!=0{goto cB
}
cJ=base.B2i32(C!=0)
cC:ae=cJ
goto t
cB:cJ= -1
goto cC
cb:ac= -1
goto cc
j:ae=ad
goto t
cd:cL=1
goto ce
G:ad=cL
goto j
cf:ae=0
goto t
ch:Fn17928(m)
a=m.M
fE=m.ExcPending
if fE!=0{goto a
}
Fn17929(m,9127997,213,8930985)
a=m.M
fF=m.ExcPending
if fF!=0{goto a
}
ba=0
Fn17930(m,4,169,ba,ba)
a=m.M
fG=m.ExcPending
if fG!=0{goto a
}
cS=ba
goto ci
cj:d= -1
goto b
ck:cT=b
goto cl
cm:if b!=0{goto cD
}
cU=base.B2i32(E!=0)
cE:ah=cU
goto u
cD:cU= -1
goto cE
cn:af= -1
goto co
k:ah=ag
goto u
cp:cW=1
goto cq
H:ag=cW
goto k
cr:ah=0
goto u
ct:Fn17928(m)
a=m.M
fO=m.ExcPending
if fO!=0{goto a
}
Fn17929(m,9127997,222,8930985)
a=m.M
fP=m.ExcPending
if fP!=0{goto a
}
be=0
Fn17930(m,4,168,be,be)
a=m.M
fQ=m.ExcPending
if fQ!=0{goto a
}
bf=be
goto cu
}
func Fn20505(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32){a:=m.M
var c3,b,c,v,w,V,W,f,R,o,X,Y,Z,aa,x,S int32
var g,ab,ac,y,ad,ae,af,ag,ah,z,ai,aj,A,ak,al,am int32
var an,B,ao,ap,aq,ar,r,as,at,au,av,aw,ax,ay,az,aA int32
var aB,aC,aD,aE,aF,aG,aH,aI,aJ,j,d,aK,c4,aL,aM,aN int32
var c5,aO,aP,aQ,c6,aR,aS,aT,c7,aU,aV,aW,c8,aX,aY,aZ int32
var a0,c9,a1,a2,a3,a4,da,a5,a6,a7,a8,db,a9,ba,bb,k int32
var dc,s,dd,q,bc,de,bd,be,df,bf,bg,dg,bh,bi,bj,bk int32
var dh,bl,bm,di,bn,bo,dj,bp,bq,br,dk,bs,dl,bt,bu,dm int32
var dn,bv,do,bw,dp,bx,dq,by,dr,ds,dt,du,dv,C,D,bz int32
var bA,bB,h,T,p,bC,bD,bE,bF,E,U,i,bG,bH,F,bI int32
var bJ,bK,bL,bM,G,bN,bO,H,bP,bQ,bR,bS,I,bT,bU,bV int32
var bW,t,bX,bY,bZ,b0,b1,b2,b3,b4,b5,b6,b7,b8,b9,ca int32
var cb,cc,cd,ce,l,e,cf,dw,cg,ch,ci,dx,cj,ck,cl,dy int32
var cm,cn,co,dz,cp,cq,cr,dA,cs,ct,cu,cv,dB,cw,cx,cy int32
var cz,dC,cA,cB,cC,cD,dD,u,cE,J,dE,cF,dF,cG,cH,dG int32
var dH,cI,dI,cJ,dJ,cK,dK,cL,dL,dM,dN,dO,dP,K,L,n int32
var dQ,N,dR,O,cM,dS,cN,cO,dT,cP,cQ,dU,cR,cS,cT,cU int32
var dV,cV,cW,dW,cX,cY,dX,cZ,c0,c1,c2,P,Q int32
c3=m.G0
b=c3-32
m.G0=b
if l2<=64{goto F
}
G:m.G0=b+32
return
F:c=int32(uint32(l2+7)>>3)
v= *_i32(a,uint32(l7)+4)
w= *_i32(a,uint32(l7))
if l8!=0{goto H
}
if uint32(l3)<uint32(c){P=v
Q=w
goto a
}
bA=8
bB=base.I32_div_s(l2,bA)
h=l2-bB<<3
if h!=0{goto I
}
T=bA
J:p=8-h
bC=c-1
bD=l0
bE=l1
bF=l3
E=v
U=w
K: *_i32(a,uint32(b)+28)=E
*_i32(a,uint32(b)+24)=U
i=b+24
bG= *_i32(a,uint32(i))
bH= *_i32(a,uint32(i)+4)
F=4
bI=252645135
bJ=(bG^int32(uint32(bH)>>(uint(F)%32)))&bI
bK=bJ<<(uint(F)%32)^bH
bL=65535
bM=bG^bJ
G=16
bN=bK&bL^int32(uint32(bM)>>(uint(G)%32))
bO=bN^bK
H=2
bP=bN<<(uint(G)%32)^bM
bQ=858993459
bR=(int32(uint32(bO)>>(uint(H)%32))^bP)&bQ
bS=bR^bP
I=8
bT=bR<<(uint(H)%32)^bO
bU=16711935
bV=(int32(uint32(bS)>>(uint(I)%32))^bT)&bU
bW=bV^bT
t=1
bX=bV<<(uint(I)%32)^bS
bY=1431655765
bZ=(int32(uint32(bW)>>(uint(t)%32))^bX)&bY
*_i32(a,uint32(i))=bZ^bX
*_i32(a,uint32(i)+4)=bZ<<(uint(t)%32)^bW
Fn20498(m,i,l4,t)
a=m.M
Fn20498(m,i,l5,0)
a=m.M
Fn20498(m,i,l6,t)
a=m.M
b0= *_i32(a,uint32(i))
b1= *_i32(a,uint32(i)+4)
b2=(b0^int32(uint32(b1)>>(uint(t)%32)))&bY
b3=b2^b0
b4=b2<<(uint(t)%32)^b1
b5=(int32(uint32(b3)>>(uint(I)%32))^b4)&bU
b6=b5^b4
b7=b5<<(uint(I)%32)^b3
b8=(int32(uint32(b6)>>(uint(H)%32))^b7)&bQ
b9=b8<<(uint(H)%32)^b6
ca=b7^b8
cb=b9&bL^int32(uint32(ca)>>(uint(G)%32))
cc=cb^b9
cd=cb<<(uint(G)%32)^ca
ce=(int32(uint32(cc)>>(uint(F)%32))^cd)&bI
*_i32(a,uint32(i))=ce^cd
*_i32(a,uint32(i)+4)=ce<<(uint(F)%32)^cc
l=bD+c
e=0
switch bC{case 0:cA=e
cB=l
cC=e
goto b
case 1:cw=e
cx=l
cy=e
goto c
case 2:cs=e
ct=l
cu=e
goto d
case 3:cp=e
cq=l
goto e
case 4:cm=e
cn=l
goto f
case 5:cj=e
ck=l
goto g
case 6:cg=e
ch=l
goto h
case 7:goto L
default:u=e
cE=l
J=e
}
M:if l2==32{goto N
}
if base.B2i32(l2!=64)==0{K=u
L=J
goto i
}
*_i32(a,uint32(b)+12)=J
*_i32(a,uint32(b)+8)=u
*_i32(a,uint32(b)+4)=E
*_i32(a,uint32(b))=U
if T!=0{goto O
}
P:if h!=0{goto Q
}
R:dO= *_i32(a,uint32(b))
dP= *_i32(a,uint32(b)+4)
K=dO
L=dP
i:n=bE+c
dQ= *_i32(a,uint32(b)+28)
N=dQ^J
dR= *_i32(a,uint32(b)+24)
O=dR^u
switch bC{case 0:cZ=n
goto j
case 1:cX=n
goto k
case 2:cV=n
goto l
case 3:cT=n
goto m
case 4:cR=n
goto n
case 5:cP=n
goto o
case 6:cN=n
goto p
case 7:goto S
default:c1=n
}
T:c2=bF-c
if uint32(c)<=uint32(c2){bD=cE+c
bE=c1+c
bF=c2
E=L
U=K
goto K
}
P=L
Q=K
a: *_i32(a,uint32(l7)+4)=P
*_i32(a,uint32(l7))=Q
goto G
H:if uint32(l3)<uint32(c){P=v
Q=w
goto a
}
V=8
W=base.I32_div_s(l2,V)
f=l2-W<<3
if f!=0{goto U
}
R=V
V:o=8-f
X=c-1
Y=l0
Z=l1
aa=l3
x=v
S=w
W: *_i32(a,uint32(b)+28)=x
*_i32(a,uint32(b)+24)=S
g=b+24
ab= *_i32(a,uint32(g))
ac= *_i32(a,uint32(g)+4)
y=4
ad=252645135
ae=(ab^int32(uint32(ac)>>(uint(y)%32)))&ad
af=ae<<(uint(y)%32)^ac
ag=65535
ah=ab^ae
z=16
ai=af&ag^int32(uint32(ah)>>(uint(z)%32))
aj=ai^af
A=2
ak=ai<<(uint(z)%32)^ah
al=858993459
am=(int32(uint32(aj)>>(uint(A)%32))^ak)&al
an=am^ak
B=8
ao=am<<(uint(A)%32)^aj
ap=16711935
aq=(int32(uint32(an)>>(uint(B)%32))^ao)&ap
ar=aq^ao
r=1
as=aq<<(uint(B)%32)^an
at=1431655765
au=(int32(uint32(ar)>>(uint(r)%32))^as)&at
*_i32(a,uint32(g))=au^as
*_i32(a,uint32(g)+4)=au<<(uint(r)%32)^ar
Fn20498(m,g,l4,r)
a=m.M
Fn20498(m,g,l5,0)
a=m.M
Fn20498(m,g,l6,r)
a=m.M
av= *_i32(a,uint32(g))
aw= *_i32(a,uint32(g)+4)
ax=(av^int32(uint32(aw)>>(uint(r)%32)))&at
ay=ax^av
az=ax<<(uint(r)%32)^aw
aA=(int32(uint32(ay)>>(uint(B)%32))^az)&ap
aB=aA^az
aC=aA<<(uint(B)%32)^ay
aD=(int32(uint32(aB)>>(uint(A)%32))^aC)&al
aE=aD<<(uint(A)%32)^aB
aF=aC^aD
aG=aE&ag^int32(uint32(aF)>>(uint(z)%32))
aH=aG^aE
aI=aG<<(uint(z)%32)^aF
aJ=(int32(uint32(aH)>>(uint(y)%32))^aI)&ad
*_i32(a,uint32(g))=aJ^aI
*_i32(a,uint32(g)+4)=aJ<<(uint(y)%32)^aH
j=Y+c
d=0
switch X{case 0:a5=j
a6=d
a7=d
goto q
case 1:a1=j
a2=d
a3=d
goto r
case 2:aX=j
aY=d
aZ=d
goto s
case 3:aU=j
aV=d
goto t
case 4:aR=j
aS=d
goto u
case 5:aO=j
aP=d
goto v
case 6:aL=j
aM=d
goto w
case 7:goto X
default:a9=j
ba=d
bb=d
}
Y:k=Z+c
dc= *_i32(a,uint32(b)+28)
s=dc^bb
dd= *_i32(a,uint32(b)+24)
q=dd^ba
switch X{case 0:bp=k
goto x
case 1:bn=k
goto y
case 2:bl=k
goto z
case 3:bj=k
goto A
case 4:bh=k
goto B
case 5:bf=k
goto C
case 6:bd=k
goto D
case 7:goto Z
default:br=k
}
aa:if l2==32{goto ab
}
if base.B2i32(l2!=64)==0{goto ac
}
*_i32(a,uint32(b)+12)=s
*_i32(a,uint32(b)+8)=q
*_i32(a,uint32(b)+4)=x
*_i32(a,uint32(b))=S
if R!=0{goto ad
}
ae:if f!=0{goto af
}
ag:du= *_i32(a,uint32(b))
dv= *_i32(a,uint32(b)+4)
C=du
D=dv
E:bz=aa-c
if uint32(c)<=uint32(bz){Y=a9+c
Z=br+c
aa=bz
x=D
S=C
goto W
}
P=D
Q=C
goto a
U:R=9
goto V
q:a8=a5-1
db=int32(*_u8(a,uint32(a8)))
a9=a8
ba=a7|db
bb=a6
goto Y
r:a4=a1-1
da=int32(*_u8(a,uint32(a4)))
a5=a4
a6=a3
a7=da<<8|a2
goto q
s:a0=aX-1
c9=int32(*_u8(a,uint32(a0)))
a1=a0
a2=c9<<16|aY
a3=aZ
goto r
t:aW=aU-1
c8=int32(*_u8(a,uint32(aW)))
aX=aW
aY=c8<<24
aZ=aV
goto s
u:aT=aR-1
c7=int32(*_u8(a,uint32(aT)))
aU=aT
aV=aS|c7
goto t
v:aQ=aO-1
c6=int32(*_u8(a,uint32(aQ)))
aR=aQ
aS=c6<<8|aP
goto u
w:aN=aL-1
c5=int32(*_u8(a,uint32(aN)))
aO=aN
aP=c5<<16|aM
goto v
X:aK=j-1
c4=int32(*_u8(a,uint32(aK)))
aL=aK
aM=c4<<24
goto w
x:bq=bp-1
*_u8(a,uint32(bq))=uint8(q)
br=bq
goto aa
y:bo=bn-1
dj=int32(uint32(q)>>8)
*_u8(a,uint32(bo))=uint8(dj)
bp=bo
goto x
z:bm=bl-1
di=int32(uint32(q)>>16)
*_u8(a,uint32(bm))=uint8(di)
bn=bm
goto y
A:bk=bj-1
dh=int32(uint32(q)>>24)
*_u8(a,uint32(bk))=uint8(dh)
bl=bk
goto z
B:bi=bh-1
*_u8(a,uint32(bi))=uint8(s)
bj=bi
goto A
C:bg=bf-1
dg=int32(uint32(s)>>8)
*_u8(a,uint32(bg))=uint8(dg)
bh=bg
goto B
D:be=bd-1
df=int32(uint32(s)>>16)
*_u8(a,uint32(be))=uint8(df)
bf=be
goto C
Z:bc=k-1
de=int32(uint32(s)>>24)
*_u8(a,uint32(bc))=uint8(de)
bd=bc
goto D
ab:C=x
D=q
goto E
ac:C=q
D=s
goto E
ad:base.MemoryCopy(m,b,W+b,R)
goto ae
af:dk=int32(*_u8(a,uint32(b)))
bs=int32(*_u8(a,uint32(b)+1))
dl=int32(int64(dk<<(uint(f)%32))|int64(int32(uint32(bs)>>(uint(o)%32))))
*_u8(a,uint32(b))=uint8(dl)
bt=int32(*_u8(a,uint32(b)+2))
bu=int32(*_u8(a,uint32(b)+3))
dm=int32(int64(bt<<(uint(f)%32))|int64(int32(uint32(bu)>>(uint(o)%32))))
*_u8(a,uint32(b)+2)=uint8(dm)
dn=int32(int64(bs<<(uint(f)%32))|int64(int32(uint32(bt)>>(uint(o)%32))))
*_u8(a,uint32(b)+1)=uint8(dn)
bv=int32(*_u8(a,uint32(b)+4))
do=int32(int64(bu<<(uint(f)%32))|int64(int32(uint32(bv)>>(uint(o)%32))))
*_u8(a,uint32(b)+3)=uint8(do)
bw=int32(*_u8(a,uint32(b)+5))
dp=int32(int64(bv<<(uint(f)%32))|int64(int32(uint32(bw)>>(uint(o)%32))))
*_u8(a,uint32(b)+4)=uint8(dp)
bx=int32(*_u8(a,uint32(b)+6))
dq=int32(int64(bw<<(uint(f)%32))|int64(int32(uint32(bx)>>(uint(o)%32))))
*_u8(a,uint32(b)+5)=uint8(dq)
by=int32(*_u8(a,uint32(b)+7))
dr=int32(int64(bx<<(uint(f)%32))|int64(int32(uint32(by)>>(uint(o)%32))))
*_u8(a,uint32(b)+6)=uint8(dr)
ds=int32(*_u8(a,uint32(b)+8))
dt=int32(int64(by<<(uint(f)%32))|int64(int32(uint32(ds)>>(uint(o)%32))))
*_u8(a,uint32(b)+7)=uint8(dt)
goto ag
I:T=9
goto J
b:cD=cB-1
dD=int32(*_u8(a,uint32(cD)))
u=cA|dD
cE=cD
J=cC
goto M
c:cz=cx-1
dC=int32(*_u8(a,uint32(cz)))
cA=dC<<8|cw
cB=cz
cC=cy
goto b
d:cv=ct-1
dB=int32(*_u8(a,uint32(cv)))
cw=dB<<16|cs
cx=cv
cy=cu
goto c
e:cr=cq-1
dA=int32(*_u8(a,uint32(cr)))
cs=dA<<24
ct=cr
cu=cp
goto d
f:co=cn-1
dz=int32(*_u8(a,uint32(co)))
cp=cm|dz
cq=co
goto e
g:cl=ck-1
dy=int32(*_u8(a,uint32(cl)))
cm=dy<<8|cj
cn=cl
goto f
h:ci=ch-1
dx=int32(*_u8(a,uint32(ci)))
cj=dx<<16|cg
ck=ci
goto g
L:cf=l-1
dw=int32(*_u8(a,uint32(cf)))
cg=dw<<24
ch=cf
goto h
N:K=E
L=u
goto i
O:base.MemoryCopy(m,b,bB+b,T)
goto P
Q:dE=int32(*_u8(a,uint32(b)))
cF=int32(*_u8(a,uint32(b)+1))
dF=int32(int64(dE<<(uint(h)%32))|int64(int32(uint32(cF)>>(uint(p)%32))))
*_u8(a,uint32(b))=uint8(dF)
cG=int32(*_u8(a,uint32(b)+2))
cH=int32(*_u8(a,uint32(b)+3))
dG=int32(int64(cG<<(uint(h)%32))|int64(int32(uint32(cH)>>(uint(p)%32))))
*_u8(a,uint32(b)+2)=uint8(dG)
dH=int32(int64(cF<<(uint(h)%32))|int64(int32(uint32(cG)>>(uint(p)%32))))
*_u8(a,uint32(b)+1)=uint8(dH)
cI=int32(*_u8(a,uint32(b)+4))
dI=int32(int64(cH<<(uint(h)%32))|int64(int32(uint32(cI)>>(uint(p)%32))))
*_u8(a,uint32(b)+3)=uint8(dI)
cJ=int32(*_u8(a,uint32(b)+5))
dJ=int32(int64(cI<<(uint(h)%32))|int64(int32(uint32(cJ)>>(uint(p)%32))))
*_u8(a,uint32(b)+4)=uint8(dJ)
cK=int32(*_u8(a,uint32(b)+6))
dK=int32(int64(cJ<<(uint(h)%32))|int64(int32(uint32(cK)>>(uint(p)%32))))
*_u8(a,uint32(b)+5)=uint8(dK)
cL=int32(*_u8(a,uint32(b)+7))
dL=int32(int64(cK<<(uint(h)%32))|int64(int32(uint32(cL)>>(uint(p)%32))))
*_u8(a,uint32(b)+6)=uint8(dL)
dM=int32(*_u8(a,uint32(b)+8))
dN=int32(int64(cL<<(uint(h)%32))|int64(int32(uint32(dM)>>(uint(p)%32))))
*_u8(a,uint32(b)+7)=uint8(dN)
goto R
j:c0=cZ-1
*_u8(a,uint32(c0))=uint8(O)
c1=c0
goto T
k:cY=cX-1
dX=int32(uint32(O)>>8)
*_u8(a,uint32(cY))=uint8(dX)
cZ=cY
goto j
l:cW=cV-1
dW=int32(uint32(O)>>16)
*_u8(a,uint32(cW))=uint8(dW)
cX=cW
goto k
m:cU=cT-1
dV=int32(uint32(O)>>24)
*_u8(a,uint32(cU))=uint8(dV)
cV=cU
goto l
n:cS=cR-1
*_u8(a,uint32(cS))=uint8(N)
cT=cS
goto m
o:cQ=cP-1
dU=int32(uint32(N)>>8)
*_u8(a,uint32(cQ))=uint8(dU)
cR=cQ
goto n
p:cO=cN-1
dT=int32(uint32(N)>>16)
*_u8(a,uint32(cO))=uint8(dT)
cP=cO
goto o
S:cM=n-1
dS=int32(uint32(N)>>24)
*_u8(a,uint32(cM))=uint8(dS)
cN=cM
goto p
}
func Fn23724(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var c,O,az,aA,aB,aC,aD,aE,aF,b,aG,P,y,aH,Q,R int32
var S,T,U,aI,V,W,X,aJ,aK,d,Y,e,Z,p,aa,j int32
var aL,aM,ab,ac,ad,ae,f,q,aN,af,aO,aP,aQ,r,ag,z int32
var aR,ah,aS,aT,aU,s,ai,A,aV,aW,aX,aY,k,aj,B,aZ int32
var a0,a1,a2,l,ak,C,a3,al,a4,a5,a6,t,am,u,a7,a8 int32
var a9,an,ao,D,ba,bb,bc,bd,n,ap,aq,be,bf,v,bg,bh int32
var bi,bj,o,ar,as,E,bk,bl,bm,bn,g,F,G,H,bo,bp int32
var bq,br,h,I,w,bs,bt,bu,at,bv,bw,bx,by,i,J,bz int32
var au,bA,bB,bC,av,bD,bE,bF,bG,aw,bH,K,bI,bJ,ax,ay int32
var x,bK,bL,bM,bN,L,bO,N,bP int32
_,_,_,_,_,_,_,_,_=aS,aW,a0,a4,bb,be,bl,bp,bw
c= *_i32(a,uint32(l0))
O= *_i32(a,uint32(c)+8)
if O==0{goto i
}
b=O
j:aG= *_i32(a,uint32(l0)+4)
P= *_i32(a,uint32(aG)+12)
y=int32(*_u8(a,uint32(c)+19))
if y==0{goto k
}
R=y-1
*_u8(a,uint32(c)+19)=uint8(R)
S=R&255
T= *_i32(a,uint32(c+S<<2)+136)
if S!=0{goto l
}
U=T
m:aI= *_i32(a,uint32(c)+48)
V=aI+1
d=U
Y=V
e=V
n:Z=1
p=Y+Z
*_i32(a,uint32(c)+48)=p
aa= *_i32(a,uint32(c)+64)
j=aa-Z
*_i32(a,uint32(c)+64)=j
Fn23767(m,l0,l2,d)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
Fn23767(m,l0,l4,e)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if l1==55{goto o
}
ab=58
p:if l1==58{goto q
}
ac=ab
r:ad=int32(*_u8(a,uint32(P)+16))
ae=ad&1
if ae!=0{goto s
}
f=l1
t:if ad&2==0{goto c
}
q= *_i32(a,uint32(b)+108)
aN= *_i32(a,uint32(b)+112)
if aN<=q{goto u
}
*_i32(a,uint32(b)+108)=q+1
aQ= *_i32(a,uint32(b)+104)
r=aQ+q*20
*_i32(a,uint32(r)+16)=0
*_i64(a,uint32(r)+8)=0
*_i32(a,uint32(r)+4)=d
*_i32(a,uint32(r))=52
ag=q
v:switch f-55{case 0:goto w
case 1:goto x
default:case 3:goto y
}
b:C= *_i32(a,uint32(b)+108)
a3= *_i32(a,uint32(b)+112)
if a3<=C{goto z
}
*_i32(a,uint32(b)+108)=C+1
a6= *_i32(a,uint32(b)+104)
t=a6+C*20
am=0
*_i32(a,uint32(t)+16)=am
*_i32(a,uint32(t)+12)=am
*_i32(a,uint32(t)+8)=j
*_i64(a,uint32(t))=9
A:u= *_i32(a,uint32(b)+108)
a7= *_i32(a,uint32(b))
a8=int32(*_u8(a,uint32(a7)+87))
if a8!=0{goto B
}
a9= *_i32(a,uint32(b)+104)
an=a9+ag*20
C: *_i32(a,uint32(an)+8)=u
if f==58{goto D
}
ao=l5
E:if f==55{goto F
}
D=ao
G:ba= *_i32(a,uint32(b)+112)
if ba<=u{goto H
}
*_i32(a,uint32(b)+108)=u+1
bd= *_i32(a,uint32(b)+104)
n=bd+u*20
ap=0
*_i32(a,uint32(n)+16)=ap
*_i32(a,uint32(n)+12)=ap
*_i32(a,uint32(n)+8)=D
*_i32(a,uint32(n)+4)=e
*_i32(a,uint32(n))=51
c:aq=0
be=Fn23478(m,b,118,aq,p,aq,9844351,-1)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
v= *_i32(a,uint32(b)+108)
bg= *_i32(a,uint32(b)+112)
if bg<=v{goto I
}
*_i32(a,uint32(b)+108)=v+1
bj= *_i32(a,uint32(b)+104)
o=bj+v*20
ar=0
*_i32(a,uint32(o)+16)=ar
*_i32(a,uint32(o)+12)=d
*_i32(a,uint32(o)+8)=ar
*_i32(a,uint32(o)+4)=p
*_i32(a,uint32(o))=58
as=v
J:if l1!=58{goto d
}
E= *_i32(a,uint32(b)+108)
bk= *_i32(a,uint32(b)+112)
if bk<=E{goto K
}
*_i32(a,uint32(b)+108)=E+1
bn= *_i32(a,uint32(b)+104)
g=bn+E*20
F=0
*_i32(a,uint32(g)+16)=F
*_i32(a,uint32(g)+12)=d
*_i32(a,uint32(g)+8)=l5
*_i32(a,uint32(g)+4)=e
*_u16(a,uint32(g)+2)=uint16(F)
*_u8(a,uint32(g))=uint8(f)
*_u8(a,uint32(g)+1)=uint8(F)
d:if ae!=0{goto L
}
G=107
M:H= *_i32(a,uint32(b)+108)
bo= *_i32(a,uint32(b)+112)
if bo<=H{goto N
}
*_i32(a,uint32(b)+108)=H+1
br= *_i32(a,uint32(b)+104)
h=br+H*20
I=0
*_i32(a,uint32(h)+16)=I
*_i32(a,uint32(h)+12)=d
*_i32(a,uint32(h)+8)=d
*_i32(a,uint32(h)+4)=l3
*_u16(a,uint32(h)+2)=uint16(I)
*_u8(a,uint32(h))=uint8(G)
*_u8(a,uint32(h)+1)=uint8(I)
O:w= *_i32(a,uint32(b)+108)
bs= *_i32(a,uint32(b))
bt=int32(*_u8(a,uint32(bs)+87))
if bt!=0{goto P
}
bu= *_i32(a,uint32(b)+104)
at=bu+as*20
Q: *_i32(a,uint32(at)+8)=w
bv= *_i32(a,uint32(b)+112)
if bv<=w{goto R
}
*_i32(a,uint32(b)+108)=w+1
by= *_i32(a,uint32(b)+104)
i=by+w*20
J=0
*_i32(a,uint32(i)+16)=J
*_i32(a,uint32(i)+12)=d
*_i32(a,uint32(i)+8)=l5
*_i32(a,uint32(i)+4)=e
*_u16(a,uint32(i)+2)=uint16(J)
*_u8(a,uint32(i))=uint8(f)
*_u8(a,uint32(i)+1)=uint8(J)
S:bz= *_i32(a,uint32(P)+8)
au=Fn23081(m,c,bz)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
if au==0{goto T
}
av=au
U:bD= *_i32(a,uint32(b))
bE=int32(*_u8(a,uint32(bD)+87))
if bE==0{goto V
}
W:K= *_i32(a,uint32(b)+108)
if 0<K{goto X
}
Y:ax=0
ay=ax-aa
x= *_i32(a,uint32(b)+12)
bK= *_i32(a,uint32(x)+64)
bL= *_i32(a,uint32(x)+68)
if bK+bL<ax{goto Z
}
bN= *_i32(a,uint32(x)+72)
*_i32(a,uint32(bN+ay<<2))=K
e:if d==0{goto f
}
L=int32(*_u8(a,uint32(c)+19))
if 7<uint32(L){goto f
}
bO=L+1
*_u8(a,uint32(c)+19)=uint8(bO)
*_i32(a,uint32(c+L<<2)+136)=d
f:if e==0{goto g
}
N=int32(*_u8(a,uint32(c)+19))
if 7<uint32(N){goto g
}
bP=N+1
*_u8(a,uint32(c)+19)=uint8(bP)
*_i32(a,uint32(c+N<<2)+136)=e
g:return
i:az= *_i32(a,uint32(c)+120)
if az!=0{goto h
}
aA= *_i32(a,uint32(c))
aB=int32(*_u8(a,uint32(aA)+80))
if aB&8!=0{goto h
}
aC=int32(*_u16(a,uint32(c)+27))
aD=aC|128
*_u16(a,uint32(c)+27)=uint16(aD)
h:aE=Fn23043(m,c)
a=m.M
aF=m.ExcPending
if aF==0{b=aE
goto j
}
a:return
l:W=2
X=y-W
*_u8(a,uint32(c)+19)=uint8(X)
aJ= *_i32(a,uint32(c)+48)
aK= *_i32(a,uint32(c+X&255<<(uint(W)%32))+136)
d=T
Y=aJ
e=aK
goto n
k:aH= *_i32(a,uint32(c)+48)
Q=aH+1
*_i32(a,uint32(c)+48)=Q
U=Q
goto m
o:ab=57
goto p
q:ac=56
goto r
s:f=ac
goto t
u:af=0
aO=Fn23055(m,b,52,d,af,af)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
ag=aO
goto v
x:B= *_i32(a,uint32(b)+108)
aZ= *_i32(a,uint32(b)+112)
if aZ<=B{goto aa
}
*_i32(a,uint32(b)+108)=B+1
a2= *_i32(a,uint32(b)+104)
l=a2+B*20
ak=0
*_i32(a,uint32(l)+16)=ak
*_i32(a,uint32(l)+12)=ak
*_i32(a,uint32(l)+8)=l5
*_i32(a,uint32(l)+4)=e
*_i32(a,uint32(l))=51
goto b
w:A= *_i32(a,uint32(b)+108)
aV= *_i32(a,uint32(b)+112)
if aV<=A{goto ab
}
*_i32(a,uint32(b)+108)=A+1
aY= *_i32(a,uint32(b)+104)
k=aY+A*20
aj=0
*_i32(a,uint32(k)+16)=aj
*_i32(a,uint32(k)+12)=aj
*_i32(a,uint32(k)+8)=l5
*_i32(a,uint32(k)+4)=e
*_i32(a,uint32(k))=52
goto b
y:z= *_i32(a,uint32(b)+108)
aR= *_i32(a,uint32(b)+112)
if!(aR<=z){*_i32(a,uint32(b)+108)=z+1
aU= *_i32(a,uint32(b)+104)
s=aU+z*20
ai=0
*_i32(a,uint32(s)+16)=ai
*_i32(a,uint32(s)+12)=ai
*_i32(a,uint32(s)+8)=l5
*_i64(a,uint32(s))=9
goto b
}
ah=0
aS=Fn23055(m,b,9,ah,l5,ah)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
goto b
ab:aW=Fn23055(m,b,52,e,l5,0)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
goto b
aa:a0=Fn23055(m,b,51,e,l5,0)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
goto b
z:al=0
a4=Fn23055(m,b,9,al,j,al)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
goto A
B:an=28167352
goto C
D:ao=j
goto E
F:D=j
goto G
H:bb=Fn23055(m,b,51,e,D,0)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
goto c
I:bh=Fn23055(m,b,58,p,0,d)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
as=bh
goto J
K:bl=Fn23055(m,b,f,e,l5,d)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
goto d
L:G=108
goto M
N:bp=Fn23055(m,b,G,l3,d,d)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
goto O
P:at=28167352
goto Q
R:bw=Fn23055(m,b,f,e,l5,d)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
goto S
T:bB= *_i32(a,uint32(c))
bC= *_i32(a,uint32(bB)+8)
av=bC
goto U
V:bF= *_i32(a,uint32(b)+104)
bG= *_i32(a,uint32(b)+108)
aw=bF+bG*20
*_i32(a,uint32(aw-4))=av
bH=254
*_u8(a,uint32(aw-19))=uint8(bH)
goto W
X:bI= *_i32(a,uint32(b)+104)
bJ=128
*_u16(a,uint32(bI+K*20-18))=uint16(bJ)
goto Y
Z:Fn23618(m,x,b,ay)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
goto e
goto e
}
func Fn24227(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var U,am,an,h,ao,ap,aq,ar,as,at,au,av,aw,ax,ay,az int64
var aA,u,aB int64
var aC,f,g,aD,aE,c,D,aF,aG,V,r,aH,aI,aJ,aK,aL int32
var k,p,aM,aN,v,E,aO,F,aP,G,w,aQ,aR,H,aS,aT int32
var W,aU,aV,X,i,I,Y,Z,aa,j,aW,J,aX,aY,aZ,K int32
var L,a0,ab,a1,ac,x,ad,q,N,a2,a3,ae,a4,d,l,s int32
var a5,y,z,a6,a7,a8,a9,A,ba,bb,bc,b,bd,af,be,ag int32
var bf,ah,bg,bh,n,O,bi,bj,ai,t,bk,bl,bm,bn,bo,P int32
var B,Q,bp,aj,bq,R,br,bs,bt,bu,bv,e,bw,bx,by,bz int32
var ak int32
var S,bA,bB,o,C,al,T,bC,bD float64
_,_,_=aK,bn,bx
U=0
aC=m.G0
f=aC-16
m.G0=f
g= *_i32(a,uint32(l0))
aD= *_i32(a,uint32(g)+44)
*_i32(a,uint32(g)+44)=aD+1
*_i32(a,uint32(f)+12)=0
Fn24226(m,l0)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
*_i32(a,uint32(l0)+8)=l1
if l1==1{goto m
}
J=Fn24230(m,g,1,0,f+12)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if l3<=0{goto f
}
if J!=0{goto f
}
aY=Fn22857(m)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if aY!=0{goto n
}
K=l3*24
L=Fn22859(m,base.I64_extend_i32_u(K))
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
*_i32(a,uint32(l0)+12)=l3
*_i32(a,uint32(l0)+16)=L
if L==0{goto o
}
if K!=0{goto p
}
q:ab=l0+84
a1= *_i32(a,uint32(g)+28)
ac=a1<<2+4
if ac!=0{goto r
}
s:x=l2
ad=l3
q=l4
N=8
t:a2= *_i32(a,uint32(l0)+16)
a3= *_i32(a,uint32(q))
ae=Fn23035(m,a3)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
d=a2+N
l=d-4
s=int32(*_i8(a,uint32(x)))
*_i32(a,uint32(l))=s
a5=int32(*_i8(a,uint32(x+1)))
*_i32(a,uint32(d-8))=a5-48
if 70<=s{goto u
}
switch ae-1{case 0:goto v
case 1:goto w
default:}
*_i64(a,uint32(d))=0
if ae==5{goto g
}
if s&-2!=66{goto g
}
*_i32(a,uint32(l))=63
c:aj=ad-1
if aj!=0{x=x+2
ad=aj
q=q+4
N=N+24
goto t
}
x:bq=int32(*_u8(a,uint32(g)+28))
R=Fn24229(m,l0,float64(0),(bq+1)&255)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if R==0{goto y
}
*_i64(a,uint32(R)+8)=1
bs=1
*_u16(a,uint32(R)+17)=uint16(bs)
bt= *_i32(a,uint32(f)+12)
*_i32(a,uint32(l0)+64)=bt
*_i32(a,uint32(f)+12)=0
bu=Fn24231(m,l0)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
e=bu
b:bw= *_i32(a,uint32(f)+12)
bx=Fn24232(m,g,bw)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
Fn24222(m,g)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
ak=e
z:m.G0=f+16
return ak
a:return 0
m:c= *_i32(a,uint32(l4))
D=int32(*_u16(a,uint32(c)+16))
if D&36!=0{goto A
}
if D&8!=0{goto B
}
if D&18==0{k=c
h=U
goto e
}
aF= *_i32(a,uint32(c)+8)
if aF==0{k=c
h=U
goto e
}
aG=m.G0
V=16
r=aG-V
m.G0=r
*_i64(a,uint32(r)+8)=0
aH= *_i32(a,uint32(c)+8)
aI= *_i32(a,uint32(c)+12)
aJ=int32(*_u8(a,uint32(c)+18))
aK=Fn23037(m,aH,r+8,aI,aJ)
a=m.M
an= *_i64(a,uint32(r)+8)
m.G0=r+V
aL= *_i32(a,uint32(l4))
k=aL
h=an
e: *_i64(a,uint32(f))=0
p=0
aM=Fn23035(m,k)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
switch aM-1{case 0:goto h
case 1:goto C
default:j=p
}
d:aW=1
*_u8(a,uint32(l0)+4)=uint8(aW)
e=j
goto b
A:am= *_i64(a,uint32(c))
k=c
h=am
goto e
B:S= *_f64(a,uint32(c))
if base.F64_lt(S,float64(-9.223372036854775e+18))!=0{goto D
}
if base.F64_gt(S,float64(9.223372036854775e+18))!=0{goto E
}
k=c
h=base.I64_trunc_sat_f64_s(S)
goto e
D:k=c
h=int64(-9223372036854775807-1)
goto e
E:k=c
h=9223372036854775807
goto e
h:F=Fn24228(m,g,h,f+8,f)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if F!=0{j=F
goto d
}
G= *_i32(a,uint32(f)+8)
if G==0{j=F
goto d
}
w=Fn24229(m,l0,float64(0),0)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
aR=1
*_u8(a,uint32(w)+17)=uint8(aR)
*_i32(a,uint32(l0)+64)=G
ap= *_i64(a,uint32(f))
*_i64(a,uint32(w)+8)=ap
H= *_i32(a,uint32(G)+24)
aS=int32(*_u8(a,uint32(H)+2))
aT=int32(*_u8(a,uint32(H)+3))
W=aS<<8|aT
if W==0{goto F
}
aV=int32(*_u8(a,uint32(g)+23))
X=0
i=H
I=X
G:aq=int64(*_u8(a,uint32(i+11)))
ar=int64(*_u8(a,uint32(i+5)))
as=int64(*_u8(a,uint32(i+4)))
at=int64(*_u8(a,uint32(i+6)))
au=int64(*_u8(a,uint32(i+7)))
av=int64(*_u8(a,uint32(i+8)))
aw=int64(*_u8(a,uint32(i+9)))
ax=int64(*_u8(a,uint32(i+10)))
if aq+(ar<<48|as<<56|at<<40|au<<32|av<<24|aw<<16|ax<<8)==h{Z=X
aa=I
goto H
}
Y=I+1
if W!=Y{i=i+aV
I=Y
goto G
}
Z=267
aa=0
H: *_u8(a,uint32(w)+18)=uint8(aa)
e=Z
goto b
C:v= *_i32(a,uint32(l4))
E=int32(*_u16(a,uint32(v)+16))
if E&8!=0{goto I
}
if E&36!=0{goto J
}
if E&18==0{goto K
}
bB=Fn22865(m,v)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
o=bB
i:if base.F64_ge(o,float64(9.223372036854776e+18))!=0{j=p
goto d
}
if base.F64_ne(o,o)!=0{j=p
goto d
}
if base.F64_lt(o,float64(-9.223372036854776e+18))!=0{j=p
goto d
}
C=o
L:al=base.F64_convert_i64_s(h)
if base.F64_gt(C,al)|base.F64_lt(C,al)!=0{j=p
goto d
}
if h!=base.I64_trunc_sat_f64_s(C){j=p
goto d
}
goto h
I:bA= *_f64(a,uint32(v))
o=bA
goto i
J:ao= *_i64(a,uint32(v))
o=base.F64_convert_i64_s(ao)
goto i
K:C=float64(0)
goto L
F:aU=0
*_u8(a,uint32(w)+18)=uint8(aU)
e=267
goto b
f:if J!=0{e=J
goto b
}
goto x
n: *_i32(a,uint32(l0)+12)=l3
*_i32(a,uint32(l0)+16)=0
e=7
goto b
o:e=7
goto b
p:base.MemoryFill(m,L,int32(0),K)
goto q
r:base.MemoryFill(m,ab,int32(0),ac)
goto s
u:y=1
z= *_i32(a,uint32(q))
a6=int32(*_u16(a,uint32(z)+16))
if a6&4031!=2561{e=y
goto b
}
a7=int32(*_u8(a,uint32(z)+19))
if a7!=112{e=y
goto b
}
a8= *_i32(a,uint32(z))
a9=Fn37990(m,a8,8836542)
a=m.M
if a9!=0{e=y
goto b
}
A= *_i32(a,uint32(z)+8)
if A==0{e=y
goto b
}
ba= *_i32(a,uint32(A))
bb=Fn22857(m)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if bb!=0{goto M
}
b=Fn22859(m,base.I64_extend_i32_u(ba+80))
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if b==0{goto N
}
base.MemoryFill(m,b,int32(0),int32(80))
af= *_i32(a,uint32(A))
if af!=0{goto O
}
P: *_i32(a,uint32(b)+8)=b+112
ay= *_i64(a,uint32(b)+96)
*_i64(a,uint32(b))=ay
be= *_i32(a,uint32(b)+104)
*_i32(a,uint32(b)+72)=be
ag= *_i32(a,uint32(b)+84)
if ag!=0{goto Q
}
*_i32(a,uint32(l))=71
bf= *_i32(a,uint32(b)+88)
ah=bf
R: *_i32(a,uint32(d))=ah
*_i32(a,uint32(d+8))=b
*_i32(a,uint32(b)+24)=ab
bg=int32(*_u8(a,uint32(g)+21))
*_i32(a,uint32(b)+28)=bg
bh= *_i32(a,uint32(g)+28)
*_i32(a,uint32(b)+36)=bh+1
goto c
M:e=7
goto b
N:e=7
goto b
O:base.MemoryCopy(m,b+80,A,af)
goto P
Q:ah=ag
goto R
w:B= *_i32(a,uint32(q))
Q=int32(*_u16(a,uint32(B)+16))
if Q&8!=0{goto S
}
if Q&36!=0{goto T
}
if Q&18==0{goto U
}
bD=Fn22865(m,B)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
*_f64(a,uint32(d))=bD
goto c
v:n= *_i32(a,uint32(q))
O=int32(*_u16(a,uint32(n)+16))
if O&36!=0{goto V
}
if O&8!=0{goto W
}
if O&18==0{goto j
}
bi= *_i32(a,uint32(n)+8)
if bi==0{goto j
}
bj=m.G0
ai=16
t=bj-ai
m.G0=t
*_i64(a,uint32(t)+8)=0
bk= *_i32(a,uint32(n)+8)
bl= *_i32(a,uint32(n)+12)
bm=int32(*_u8(a,uint32(n)+18))
bn=Fn23037(m,bk,t+8,bl,bm)
a=m.M
aA= *_i64(a,uint32(t)+8)
m.G0=t+ai
u=aA
k: *_f64(a,uint32(d))=base.F64_convert_i64_s(u)
if 18446181123756130304<uint64(u+-281474976710656){goto c
}
bo= *_i32(a,uint32(l))
P=bo
l:switch P-67{case 0:goto X
default:goto c
case 2:goto Y
}
V:az= *_i64(a,uint32(n))
u=az
goto k
Z:u=base.I64_trunc_sat_f64_s(T)
goto k
W:T= *_f64(a,uint32(n))
if base.F64_lt(T,float64(-9.223372036854775e+18))!=0{goto aa
}
if base.F64_gt(T,float64(9.223372036854775e+18))==0{goto Z
}
*_f64(a,uint32(d))=float64(9.223372036854776e+18)
P=s
goto l
aa: *_f64(a,uint32(d))=float64(-9.223372036854776e+18)
P=s
goto l
j: *_i64(a,uint32(d))=0
goto c
Y: *_i32(a,uint32(l))=68
goto c
X: *_i32(a,uint32(l))=66
goto c
S:bC= *_f64(a,uint32(B))
*_f64(a,uint32(d))=bC
goto c
T:aB= *_i64(a,uint32(B))
*_f64(a,uint32(d))=base.F64_convert_i64_s(aB)
goto c
U: *_f64(a,uint32(d))=float64(0)
goto c
g: *_i32(a,uint32(l))=64
goto c
y:ak=7
goto z
}
func Fn29436(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var aq,a6,r,b,a7,ar,a8,a9,j,B,ba,bb,as,bc,N,at int32
var C,au,O,P,av,k,e,D,l,E,bd,aw,be,f,bf,bg int32
var c,Q,bh,bi,bj,bk,bl,bm,n,R,bn,bo,bp,bq,br,bs int32
var g,S,bt,bu,bv,bw,bx,by,h,ax,T,ay,U,az,V,aA int32
var W,aB,o,X,Y,bz,bA,bB,bC,bD,bE,i,Z,aa,aC,F int32
var s,G,ab,bF,bG,bH,bI,bJ,bK,t,bL,H,d,ac,bM,bN int32
var bO,bP,bQ,bR,u,I,bS,p,bT,bU,J,bV,aD,ad,v,aE int32
var aF,w,ae,bW,K,aG,aH,aI,aJ,af,aK,aL,bX,bY,aM,ag int32
var ah,bZ,aN,b0,b1,b2,x,q,b3,b4,aO,aP,aQ,aR,b5,b6 float64
var aS,b7,aT,aU,y,aV,ai,aj,aW,b8,b9,aX,ak,z,aY,aZ float64
var a0,a1,a2,L,al,ca,am,cb,cc,a3,a4,cd,ce,an,A,a5 float64
var ao,ap,cf,cg,ch float64
aq=0
a6=m.G0
r=a6+ -64
m.G0=r
b= *_i32(a,uint32(l0))
a7= *_i32(a,uint32(l0)+uint32(_consts[43]))
ar= *_i32(a,uint32(b)+236)
a8= *_i32(a,uint32(ar))
a9=int32(*_u8(a,uint32(l0)+uint32(_consts[44])))
j=Fn28597(m,ar,a8,a9)
a=m.M
if l2!=0{goto v
}
if j!= -1{ag=j
goto g
}
ba= *_i32(a,uint32(l0)+uint32(_consts[45]))
ag=ba
g:m.G0=r- -64
return ag
w:bb=int32(*_u8(a,uint32(l0)+uint32(_consts[46])))
if bb!=0{goto x
}
as=244220
y:bc= *_i32(a,uint32(l0+as))
N=0
at= *_i32(a,uint32(l1)+uint32(_consts[47]))
if N<at{goto z
}
C=N
A:if l2<j{goto B
}
au=j
C:if j== -1{goto D
}
O=au
E:if C<O{goto F
}
P=O
G:if P<l3{goto H
}
av=P
I:k=0
e=l3
D=a7
l=aq
J:if k==av-l3{aH=l
goto h
}
E=D+1
bd= *_i32(a,uint32(l0))
aw= *_i32(a,uint32(bd)+uint32(_consts[48]))
if aw<=0{K=l
goto c
}
be=int32(*_u8(a,uint32(l0)+uint32(_consts[49])))
if be!=1{K=l
goto c
}
f=e+1
if C<=f{K=l
goto c
}
bf= *_i32(a,uint32(l0)+uint32(_consts[50]))
if E<bf{d=l
goto a
}
bg= *_i32(a,uint32(l0)+uint32(_consts[51]))
c=0
Q=e-1
bh= *_i32(a,uint32(b)+uint32(_consts[52]))
if Q<c-bh{n=c
goto i
}
bi= *_i32(a,uint32(b)+uint32(_consts[53]))
if bi<=Q{n=c
goto i
}
bj= *_i32(a,uint32(b)+uint32(_consts[54]))
bk= *_i32(a,uint32(b)+uint32(_consts[55]))
bl= *_i32(a,uint32(b)+uint32(_consts[56]))
bm=base.I32_rem_s(bk+Q,bl)
n=bj+bm*240
i:R=0
bn= *_i32(a,uint32(b)+uint32(_consts[52]))
if e<R-bn{g=R
goto j
}
bo= *_i32(a,uint32(b)+uint32(_consts[53]))
if bo<=e{g=R
goto j
}
bp= *_i32(a,uint32(b)+uint32(_consts[54]))
bq= *_i32(a,uint32(b)+uint32(_consts[55]))
br= *_i32(a,uint32(b)+uint32(_consts[56]))
bs=base.I32_rem_s(bq+e,br)
g=bp+bs*240
j:S=0
bt= *_i32(a,uint32(b)+uint32(_consts[52]))
if f<S-bt{h=S
goto k
}
bu= *_i32(a,uint32(b)+uint32(_consts[53]))
if bu<=f{h=S
goto k
}
bv= *_i32(a,uint32(b)+uint32(_consts[54]))
bw= *_i32(a,uint32(b)+uint32(_consts[55]))
bx= *_i32(a,uint32(b)+uint32(_consts[56]))
by=base.I32_rem_s(bw+f,bx)
h=bv+by*240
k:if n==0{d=c
goto a
}
if g==0{d=c
goto a
}
if h==0{d=c
goto a
}
if D<=30{goto K
}
ah=float64(0.12000000000000001)
L:bZ= *_f64(a,uint32(g)+80)
aN= *_f64(a,uint32(g)+56)
ax= *_i32(a,uint32(b)+uint32(_consts[53]))
if e<ax{goto M
}
T=0
N:if aw!=1{goto O
}
if T<4{d=c
goto a
}
ay=1
U=3
P:if base.B2i32(bg==3)&base.B2i32(D<=1)!=0{d=c
goto a
}
b0= *_f64(a,uint32(g)+72)
if base.F64_lt(b0,ah)==0{d=c
goto a
}
b1= *_f64(a,uint32(h)+72)
if base.F64_lt(b1,ah)==0{d=c
goto a
}
b2= *_f64(a,uint32(g)+56)
if base.F64_lt(b2,float64(0.05))!=0{goto d
}
x= *_f64(a,uint32(g)+16)
q= *_f64(a,uint32(g)+32)
if base.F64_lt(x,base.F64_mul(q,float64(1.5)))==0{goto l
}
b3= *_f64(a,uint32(n)+32)
if base.F64_gt(q,base.F64_mul(b3,float64(5)))==0{goto l
}
b4= *_f64(a,uint32(h)+32)
if base.F64_gt(q,base.F64_mul(b4,float64(5)))!=0{goto d
}
l:aO=base.F64_sub(float64(1),aN)
if base.F64_gt(aO,float64(0.25))==0{d=c
goto a
}
aP=base.F64_sub(aN,bZ)
if base.F64_gt(aO,base.F64_add(aP,aP))==0{d=c
goto a
}
if base.F64_lt(q,float64(0))!=0{goto Q
}
aQ=float64(1e-06)
R:aR=base.F64_add(q,aQ)
if base.F64_lt(base.F64_div(x,aR),float64(1.9))==0{d=c
goto a
}
b5= *_f64(a,uint32(n)+32)
if base.F64_gt(base.F64_div(base.F64_abs(base.F64_sub(b5,q)),aR),float64(0.4))!=0{goto d
}
b6= *_f64(a,uint32(n)+16)
if base.F64_lt(x,float64(0))!=0{goto S
}
aS=float64(1e-06)
T:if base.F64_gt(base.F64_div(base.F64_abs(base.F64_sub(b6,x)),base.F64_add(x,aS)),float64(0.4))!=0{goto d
}
b7= *_f64(a,uint32(h)+16)
aT= *_f64(a,uint32(h)+32)
if base.F64_lt(aT,float64(0))!=0{goto U
}
aU=float64(1e-06)
V:if base.F64_gt(base.F64_div(b7,base.F64_add(aT,aU)),float64(3.5))==0{d=c
goto a
}
d:az=T-1
if U<az{goto W
}
V=az
X:aA=0
if aA<V{goto Y
}
W=aA
Z:aB=1
o=aB
y=float64(0)
aV=float64(1)
aa:if o+(0-W)==1{am=y
Z=W+aB
goto m
}
X=e+o
Y=0
bz= *_i32(a,uint32(b)+uint32(_consts[52]))
if X<Y-bz{i=Y
goto n
}
bA= *_i32(a,uint32(b)+uint32(_consts[53]))
if bA<=X{i=Y
goto n
}
bB= *_i32(a,uint32(b)+uint32(_consts[54]))
bC= *_i32(a,uint32(b)+uint32(_consts[55]))
bD= *_i32(a,uint32(b)+uint32(_consts[56]))
bE=base.I32_rem_s(bC+X,bD)
i=bB+bE*240
n:ai= *_f64(a,uint32(i)+16)
aj= *_f64(a,uint32(g)+16)
if base.F64_lt(aj,float64(0))!=0{goto ab
}
aW=float64(1e-06)
ac:if base.F64_gt(base.F64_div(base.F64_sub(ai,aj),base.F64_add(aj,aW)),float64(0.1))==0{goto ad
}
b9= *_f64(a,uint32(g)+32)
aX= *_f64(a,uint32(i)+32)
if base.F64_gt(b9,base.F64_mul(aX,float64(6)))==0{ak=aX
goto o
}
am=y
Z=o
m:aa=base.B2i32(uint32(ay)<uint32(Z))&base.F64_gt(am,float64(30))
if aa==0{d=c
goto a
}
aC=0
F=aC
s=aC
ae:if F==32{goto af
}
G=e+F
ab=0
bF= *_i32(a,uint32(l1)+uint32(_consts[57]))
if G<ab-bF{t=ab
goto p
}
bG= *_i32(a,uint32(l1)+uint32(_consts[47]))
if bG<=G{t=ab
goto p
}
bH= *_i32(a,uint32(l1)+uint32(_consts[58]))
bI= *_i32(a,uint32(l1)+uint32(_consts[59]))
bJ= *_i32(a,uint32(l1)+uint32(_consts[60]))
bK=base.I32_rem_s(bI+G,bJ)
t=bH+bK*240
p:if t==0{H=s
goto f
}
bL= *_i32(a,uint32(l0)+uint32(_consts[61]))
if uint32(G+bL)<3{H=s
goto f
}
cb= *_f64(a,uint32(t)+32)
cc= *_f64(a,uint32(t)+48)
if base.F64_gt(cb,base.F64_mul(cc,float64(2.5)))==0{H=s
goto f
}
H=1
f:F=F+1
s=H
goto ae
v:B=aq
ag:if B==64{goto w
}
*_i64(a,uint32(B+r))=4607182418800017408
B=B+8
goto ag
x:as=442860
goto y
z:C=at-N
goto A
B:au=l2
goto C
D:O=l2
goto E
F:P=C
goto G
H:av=l3
goto I
q:if aK&1!=0{goto ah
}
aL=j
ai:bX= *_i32(a,uint32(l0))
bY= *_i32(a,uint32(bX)+uint32(_consts[62]))
if bY!=0{goto aj
}
aM=af
ak:ag=aM
goto g
r:af=aI
aK=base.B2i32(aJ!=0)
goto q
al:aI=e
aJ=aH
goto r
h:goto al
c:aG=1
k=k+aG
e=e+aG
D=E
l=K
goto J
a:ac=0
bM= *_i32(a,uint32(l1)+uint32(_consts[57]))
if f<ac-bM{u=ac
goto s
}
bN= *_i32(a,uint32(l1)+uint32(_consts[47]))
if bN<=f{u=ac
goto s
}
bO= *_i32(a,uint32(l1)+uint32(_consts[58]))
bP= *_i32(a,uint32(l1)+uint32(_consts[59]))
bQ= *_i32(a,uint32(l1)+uint32(_consts[60]))
bR=base.I32_rem_s(bP+f,bQ)
u=bO+bR*240
s:a3=Fn29425(m,u)
a=m.M
a4=float64(1)
cd= *_f64(a,uint32(u)+56)
ce= *_f64(a,uint32(u)+64)
an=base.F64_mul(base.F64_sub(cd,ce),float64(0.5))
if base.F64_gt(an,a4)!=0{A=a4
goto t
}
if base.F64_lt(an,float64(0))==0{A=an
goto t
}
A=float64(0)
t:a5=base.F64_add(base.F64_mul(base.F64_sub(float64(1),a3),A),a3)
if base.F64_gt(A,a5)!=0{goto am
}
ao=a5
an: *_f64(a,uint32(r+k&7<<3))=ao
I=0
ap=float64(1)
ao:if base.B2i32(I==64)==0{goto ap
}
bS= *_i32(a,uint32(l0)+uint32(_consts[50]))
if E<bS{ae=d
goto u
}
p=0
bT= *_i32(a,uint32(l0)+uint32(_consts[63]))
bU= *_i32(a,uint32(l0)+uint32(_consts[64]))
J=bU-k
if k<=bT{w=p
goto e
}
if base.F64_ge(ao,float64(0.999))==0{w=p
goto e
}
if base.F64_lt(ap,float64(0.9))==0{w=p
goto e
}
bV=Fn29183(m,l1,f)
a=m.M
if bV<J{w=p
goto e
}
aD=0
if aD<J{goto aq
}
ad=aD
ar:v=p
as:if ad!=v{goto at
}
aF=ad
au:w=base.B2i32(aF==J)
e:if w==0{ae=p
goto u
}
*_i32(a,uint32(b)+uint32(_consts[65]))=0
af=e
aK=1
goto q
K:ah=base.F64_add(base.F64_mul(base.F64_div(base.F64_convert_i32_s(E),float64(31)),float64(0.035)),float64(0.085))
goto L
M:T=ax-e
goto N
O:ay=3
U=16
goto P
Q:aQ=float64(-1e-06)
goto R
S:aS=float64(-1e-06)
goto T
U:aU=float64(-1e-06)
goto V
W:V=U
goto X
Y:W=V
goto Z
av:am=al
Z=o
goto m
o:z= *_f64(a,uint32(i)+56)
aY=float64(0.85)
if base.F64_gt(z,aY)!=0{goto aw
}
aZ=base.F64_mul(base.F64_add(z,aY),float64(0.5))
ax:a0=base.F64_mul(aV,aZ)
if base.F64_lt(ak,float64(0))!=0{goto ay
}
a1=float64(1e-06)
az:a2=base.F64_div(base.F64_mul(ai,float64(12.5)),base.F64_add(ak,a1))
if base.F64_gt(a2,float64(128))!=0{goto aA
}
L=a2
aB:al=base.F64_add(base.F64_mul(a0,L),y)
if base.F64_lt(z,float64(0.05))!=0{goto b
}
if base.F64_lt(L,float64(1.5))!=0{goto b
}
if base.F64_lt(ai,base.F64_div(float64(200),base.F64_convert_i32_s(bc)))!=0{goto b
}
ca= *_f64(a,uint32(i)+80)
if base.F64_lt(L,float64(3))&base.F64_lt(base.F64_sub(z,ca),float64(0.2))!=0{goto b
}
if base.F64_lt(base.F64_sub(al,y),float64(3))!=0{goto b
}
o=o+1
y=al
aV=a0
goto aa
ab:aW=float64(-1e-06)
goto ac
ad:b8= *_f64(a,uint32(i)+32)
ak=b8
goto o
aw:aZ=z
goto ax
ay:a1=float64(-1e-06)
goto az
aA:L=float64(128)
goto aB
b:goto av
af:if s!=0{d=aa
goto a
}
aH=aa
goto h
am:ao=A
goto an
ap:cf= *_f64(a,uint32(I+r))
I=I+8
ap=base.F64_mul(ap,cf)
goto ao
u:bW= *_i32(a,uint32(l0)+uint32(_consts[64]))
if bW<<1<=f{aI=f
aJ=ae
goto r
}
K=ae
goto c
aq:ad=J
goto ar
aC:v=v+1
goto as
at:aE=Fn29182(m,l1,f+v)
a=m.M
cg= *_f64(a,uint32(aE)+56)
ch= *_f64(a,uint32(aE)+64)
if base.F64_lt(base.F64_sub(cg,ch),float64(0.999))==0{goto aC
}
aF=v
goto au
ah:aL=af
goto ai
aj:aM=aL
goto ak
}
func Fn29704(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32,l12 int32,l13 int32,l14 int32,l15 int32,l16 int32,l17 int32){a:=m.M
var D,bO,b,aj,t,bP,bQ,ak,al,bR,am,E,F,G,an,bS int32
var e,ao,ap,aq,ar,as,p,bT,i,k,at,au,j,g,u,v int32
var bU,H,bV,bW,bX,bY,bZ,av,q,aw,b0,l,b1,I,n,b2 int32
var o,b3,b4,f,b5,b6,ax,J,ay,az,aA,aB,aC,aD,aE,aF int32
var b7,aG,aH,K,L,N,aI,b8,aJ,O,aK,w,x,aL,aM,b9 int32
var ca,cb,cc,cd,ce,cf,cg,ch,ci,cj,ck,cl,cm,aN,cn,co int32
var cp,cq,aO,aP,aQ,P,Q,R,S,cr,aR,aS,aT,aU,y,T int32
var cs,ct,aV,U,aW,aX,cu,cv,cw,cx,cy,cz,cA,z,cB,cC int32
var cD,cE,r,cF,aY,cG,cH,cI,cJ,cK,cL,cM,cN,V,W,cO int32
var aZ,a0,c,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba,bb,bc,X int32
var cP,bd,cQ,s,be,cR,bf,bg,bh,d,cS,h,cT,bi,cU,cV int32
var bj,bk,cW,cX,cY,bl,cZ,c0,A,c1,bm,bn,bo,bp,bq,br int32
var Y,bs,bt,B,bu,Z,bv,bw,C,c2,aa,bx,by,c3 int32
var bz,c4,c5,c6,bA,ab,ac,bB,bC,bD,bE,bF,ad,ae,bG,c7 int64
var af,bH,ag,bI,bJ,bK,c8,bL,c9,da,db,dc,dd,ah,bM,ai int64
var bN,de int64
_=cR
D=0
bO=m.G0
b=bO-272
m.G0=b
bz=1
*_i64(a,uint32(l1))=bz
*_i32(a,uint32(l0))=D
*_i64(a,uint32(l2))=bz
aj= *_i32(a,uint32(l7)+uint32(_consts[66]))
t= *_i32(a,uint32(l8)+uint32(_consts[67]))
bP= *_i32(a,uint32(t)+40)
*_i32(a,uint32(b)+260)=bP
c4= *_i64(a,uint32(t)+44)
*_i64(a,uint32(b)+264)=c4
bQ= *_i32(a,uint32(t)+32)
*_i32(a,uint32(b)+248)=bQ
ak= *_i32(a,uint32(t)+36)
*_i32(a,uint32(b)+256)=ak
*_i32(a,uint32(b)+252)=ak
*_i32(a,uint32(b)+244)=D
if l16!=0{goto e
}
al=3
f:bR=base.B2i32(l13==24)
if l13==24{goto g
}
am=1
h:E=2
F=l15<<(uint(E)%32)
G=l14<<(uint(E)%32)
an=l8+224
bS=int32(*_u8(a,uint32(l12)+uint32(_consts[68])))
e=D
i:if e!=al{goto j
}
m.G0=b+272
return
e:al=1
goto f
g:am=2
goto h
j:if e!=0{goto k
}
ao=32
l:ap=8
if e!=0{goto m
}
aq=ap
n:ar=0
if e!=0{goto o
}
as=ar
p:p=e<<2
bT= *_i32(a,uint32(l10+p))
i= *_i32(a,uint32(l11+p))
k=l8+240+e*1336
at= *_i32(a,uint32(k)+8)
au= *_i32(a,uint32(k)+4)
j=bT+i*G>>(uint(at)%32)+F>>(uint(au)%32)
g=int32(*_u8(a,uint32(bS<<(uint(E)%32)+24791040+au<<1+at)))
u=ar
v=ap
q:if u==am{goto r
}
if base.B2i32(243<uint32((l13-25)&255))==0{goto s
}
cC= *_i32(a,uint32(l8)+uint32(_consts[69]))
cD= *_i32(a,uint32(cC))
cE= *_i32(a,uint32(cD+v))
*_i32(a,uint32(b)+240)=cE
r= *_i32(a,uint32(l9+v-8))
cF= *_i32(a,uint32(r)+40)
*_i32(a,uint32(b)+224)=cF
db= *_i64(a,uint32(r)+44)
*_i64(a,uint32(b)+228)=db
aY=0
*_i32(a,uint32(b)+32)=aY
cG= *_i32(a,uint32(b+224+p))
*_i32(a,uint32(b)+36)=cG
cH= *_i32(a,uint32(r+as))
*_i32(a,uint32(b)+40)=cH
cI= *_i32(a,uint32(r+aq))
*_i32(a,uint32(b)+44)=cI
cJ= *_i32(a,uint32(r+ao))
*_i32(a,uint32(b)+48)=cJ
cK= *_i32(a,uint32(l8)+uint32(_consts[70]))
cL= *_i32(a,uint32(l8)+uint32(_consts[71]))
cM= *_i32(a,uint32(l8)+uint32(_consts[67]))
cN= *_i32(a,uint32(cM)+140)
V= *_i32(a,uint32(k)+8)
W= *_i32(a,uint32(k)+4)
cO= *_i32(a,uint32(b)+244)
*_i32(a,uint32(b)+28)=cO
aZ=int32(*_u8(a,uint32(g)+uint32(_consts[72])))
a0=int32(*_u8(a,uint32(g)+uint32(_consts[73])))
c=b+52
*_i32(a,uint32(c)+160)=aY
*_i32(a,uint32(c)+144)=int32(uint32(cN)>>3)&1
*_i32(a,uint32(c)+140)=cK
*_i32(a,uint32(c)+132)=V
*_i32(a,uint32(c)+128)=W
*_i32(a,uint32(c)+104)=F>>(uint(W)%32)
*_i32(a,uint32(c)+100)=G>>(uint(V)%32)
*_i32(a,uint32(c)+96)=a0
*_i32(a,uint32(c)+92)=aZ
*_i64(a,uint32(c))=0
*_i32(a,uint32(c)+136)=cL
a1=4096
a2=288
a3=10
*_i32(a,uint32(c)+168)=a1-int32(uint32(a2)>>(uint(W)%32))<<(uint(a3)%32)
*_i32(a,uint32(c)+164)=a1-int32(uint32(a2)>>(uint(V)%32))<<(uint(a3)%32)
a4=25585280
a5=b+28
a6=int32(*_u8(a,uint32(a5)+2))
if a6!=4{goto t
}
a7=a4
u:if 5<=uint32(aZ){goto v
}
a8=a7
w: *_i32(a,uint32(c)+84)=a8+a6<<3
a9=25585280
ba=int32(*_u8(a,uint32(a5)))
if ba!=4{goto x
}
bb=a9
y:if 5<=uint32(a0){goto z
}
bc=bb
A: *_i32(a,uint32(c)+88)=bc+ba<<3
X=b+32
dc= *_i64(a,uint32(X))
*_i64(a,uint32(c)+108)=dc
dd= *_i64(a,uint32(X)+8)
*_i64(a,uint32(c)+116)=dd
cP= *_i32(a,uint32(X)+16)
*_i32(a,uint32(c)+124)=cP
if l13==24{goto B
}
bd=11
C: *_i32(a,uint32(b)+124)=0
*_i32(a,uint32(b)+120)=bR
*_i32(a,uint32(b)+116)=e
*_i32(a,uint32(b)+104)=128
*_i32(a,uint32(b)+96)=u
cQ= *_i32(a,uint32(l8)+uint32(_consts[74]))
*_i32(a,uint32(b)+100)=cQ
s= *_i32(a,uint32(l8)+uint32(_consts[70]))
if l13==24{goto D
}
be=21-s
E:cR=base.B2i32(10<s)
if 10<s{goto F
}
bf=bd
G: *_i32(a,uint32(b)+112)=bf
if 10<s{goto H
}
bg=10
I: *_i32(a,uint32(b)+108)=bg-7
bh=b+240
d=b+52
cS=m.G0
h=cS-32
m.G0=h
cT=int32(*_i16(a,uint32(bh)+2))
bi=1
cU= *_i32(a,uint32(d)+128)
cV= *_i32(a,uint32(d)+104)
bj=4
bk=int32(int64(cT<<(uint(bi-cU)%32))+int64(cV<<(uint(bj)%32)))
cW=int32(*_i16(a,uint32(bh)))
cX= *_i32(a,uint32(d)+132)
cY= *_i32(a,uint32(d)+100)
bl=int32(int64(cW<<(uint(bi-cX)%32))+int64(cY<<(uint(bj)%32)))
cZ= *_i32(a,uint32(d)+120)
c0= *_i32(a,uint32(d)+116)
A= *_i32(a,uint32(d)+136)
c1=Fn26782(m,A)
a=m.M
if c1==0{goto J
}
bn= *_i32(a,uint32(A)+4)
ah=base.I64_extend_i32_s(bn)*base.I64_extend_i32_s(bl)+base.I64_extend_i32_s(bn<<3-131072)
if ah<0{goto K
}
bM=int64(uint64(ah+128)>>8)
L:bo= *_i32(a,uint32(A))
ai=base.I64_extend_i32_s(bo)*base.I64_extend_i32_s(bk)+base.I64_extend_i32_s(bo<<3-131072)
if ai<0{goto M
}
bN=int64(uint64(ai+128)>>8)
N:bp=base.I32_wrap_i64(bN)
bq=base.I32_wrap_i64(bM)
O:de= *_i64(a,uint32(A)+8)
*_i64(a,uint32(h)+8)=de
br= *_i32(a,uint32(d)+164)
Y=bq+32
bs=cZ<<10+4096
if Y<bs{goto P
}
bt=bs
Q:if Y<br{goto R
}
B=bt
S: *_i32(a,uint32(h)+28)=B
*_i32(a,uint32(h)+20)=B&1023
bu= *_i32(a,uint32(d)+168)
Z=bp+32
bv=c0<<10+4096
if Z<bv{goto T
}
bw=bv
U:if Z<bu{goto V
}
C=bw
W: *_i32(a,uint32(h)+24)=C
*_i32(a,uint32(h)+16)=C&1023
c2= *_i32(a,uint32(d)+112)
aa= *_i32(a,uint32(d)+124)
bx=10
by=c2+aa*(B>>(uint(bx)%32))+C>>(uint(bx)%32)
c3= *_i32(a,uint32(d)+4)
if uint32(c3)<=1{goto X
}
Fn26788(m,by,aa,j,i,d,h+8)
a=m.M
Y:m.G0=h+32
Z:u=u+1
v=v+4
goto q
k:ao=36
goto l
m:aq=12
goto n
o:as=4
goto p
r:bU= *_i32(a,uint32(b+260+p))
H= *_i32(a,uint32(b+248+p))
bV= *_i32(a,uint32(k)+4)
bW= *_i32(a,uint32(k)+8)
bX= *_i32(a,uint32(l8)+uint32(_consts[70]))
*_i32(a,uint32(b)+32)=bX
bY= *_i32(a,uint32(l8)+uint32(_consts[67]))
bZ= *_i32(a,uint32(bY)+140)
*_i32(a,uint32(b)+36)=int32(uint32(bZ)>>3)&1
c5= *_i64(a,uint32(b)+32)
*_i64(a,uint32(b)+16)=c5
av=int32(*_u8(a,uint32(g)+uint32(_consts[73])))
q=int32(*_u8(a,uint32(g)+uint32(_consts[72])))
aw=bU+H*G>>(uint(bW)%32)+F>>(uint(bV)%32)
b0= *_i32(a,uint32(b+16)+4)
if b0!=0{goto aa
}
Fn27596(m,av,q,l3,q,aw,H,j,i)
a=m.M
ab:c6= *_i64(a,uint32(b)+32)
*_i64(a,uint32(b)+8)=c6
l=int32(*_u8(a,uint32(g)+uint32(_consts[75])))
Fn29239(m,0,l,b+8,l3,q,l4)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
I=0
n=b+52
b2=Fn27060(m,l)
a=m.M
*_i32(a,uint32(n)+24)=I
*_i32(a,uint32(n)+20)=I
*_i32(a,uint32(n)+16)=I
*_u8(a,uint32(n)+4)=uint8(l)
*_i32(a,uint32(n))=b2
*_i64(a,uint32(n)+8)=0
o=l<<7
b3=int32(*_u8(a,uint32(l)+uint32(_consts[68])))
b4=int32(*_u8(a,uint32(b3)+uint32(_consts[76])))
f=int32(1)<<(uint(b4)%32)
b5= *_i32(a,uint32(l8)+uint32(_consts[67]))
b6=int32(*_u8(a,uint32(b5)+140))
if b6&8!=0{goto ac
}
w=b+240
x=b+52
aL= *_i32(a,uint32(x)+8)
if aL==0{goto c
}
aM= *_i32(a,uint32(x)+12)
if aM==0{goto c
}
b9= *_i32(a,uint32(l8)+48)
ca= *_i32(a,uint32(l8)+44)
cb= *_i32(a,uint32(l8)+68)
cc= *_i32(a,uint32(o)+uint32(_consts[77]))
cd= *_i32(a,uint32(x))
Fn27452(m,l4,f,b9,ca,l5,l6,cb,w,cc,aL,aM,cd)
a=m.M
b:aP=0
bF=0
if aP<f{goto ad
}
aQ=aP
ae:P=l4
Q=l6
R=aQ
ad=bF
ae=bF
af:if R!=0{goto ag
}
*_i64(a,uint32(b+224))=ae
bG=ad
ah:c7= *_i64(a,uint32(b)+224)
if g!=9{goto ai
}
af=0
aj:bH=c7>>(uint(af)%64)
if bH<=1{goto ak
}
ag=bH
al: *_i64(a,uint32(b)+224)=ag
aT=1
aU=int32(*_u16(a,uint32(b)+240))
y=0
T=aT
am:if y!=aU<<(uint(aT)%32){goto an
}
bI=1
bJ=bG>>(uint(af)%64)
if bJ<=bI{goto ao
}
bK=bJ
ap:if l17!=0{goto aq
}
bL=ag
ar:c9= *_i64(a,uint32(l1))
*_i64(a,uint32(l1))=c9+bK
cv= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=cv+T<<9
da= *_i64(a,uint32(l2))
*_i64(a,uint32(l2))=da+bL
e=e+1
goto i
aa:Fn27597(m,av,q,l3,q,aw,H,j,i)
a=m.M
goto ab
a:return
ac:ax=b+240
J=b+52
ay= *_i32(a,uint32(J))
az= *_i32(a,uint32(o)+uint32(_consts[77]))
aA= *_i32(a,uint32(l8)+68)
aB= *_i32(a,uint32(l8)+44)
aC= *_i32(a,uint32(l8)+48)
aD= *_i32(a,uint32(J)+8)
if aD==0{goto d
}
aE= *_i32(a,uint32(J)+12)
if aE==0{goto d
}
Fn27458(m,l4,f,aC,aB,l5,l6,aA,ax,az,aD,aE,ay)
a=m.M
as:b7= *_i32(a,uint32(l8)+uint32(_consts[70]))
bA=0
aG=0
if aG<f{goto at
}
aH=aG
au:K=l4
L=l6
N=aH
ab=bA
ac=bA
av:if N!=0{goto aw
}
O=1
aK=b7<<(uint(O)%32)-16
bD=base.I64_extend_i32_u(int32(uint32(O<<(uint(aK)%32))>>(uint(O)%32)))
bE=base.I64_extend_i32_u(aK)
*_i64(a,uint32(b+224))=int64(uint64(ab+bD)>>(uint(bE)%64))
bG=int64(uint64(bD+ac)>>(uint(bE)%64))
goto ah
d:aF=0
Fn27458(m,l4,f,aC,aB,l5,l6,aA,ax,az,aF,aF,ay)
a=m.M
goto as
at:aH=f
goto au
aw:aI= *_i32(a,uint32(K))
bB=base.I64_extend_i32_s(aI)
b8= *_i32(a,uint32(L))
bC=base.I64_extend_i32_s(aI-b8)
aJ=4
K=K+aJ
L=L+aJ
N=N-1
ab=bB*bB+ab
ac=bC*bC+ac
goto av
c:ce= *_i32(a,uint32(x))
switch ce{case 0:goto ax
case 1:goto ay
case 2:goto az
default:}
aA:goto b
az:cn= *_i32(a,uint32(l8)+48)
co= *_i32(a,uint32(l8)+44)
cp= *_i32(a,uint32(l8)+68)
cq= *_i32(a,uint32(o)+uint32(_consts[77]))
aO=0
Fn27452(m,l4,f,cn,co,l5,l6,cp,w,cq,aO,aO,2)
a=m.M
goto aA
ay:cj= *_i32(a,uint32(l8)+48)
ck= *_i32(a,uint32(l8)+44)
cl= *_i32(a,uint32(l8)+68)
cm= *_i32(a,uint32(o)+uint32(_consts[77]))
aN=0
Fn27452(m,l4,f,cj,ck,l5,l6,cl,w,cm,aN,aN,1)
a=m.M
goto b
ax:cf= *_i32(a,uint32(l8)+48)
cg= *_i32(a,uint32(l8)+44)
ch= *_i32(a,uint32(l8)+68)
ci= *_i32(a,uint32(o)+uint32(_consts[77]))
Fn27451(m,l4,f,cf,cg,l5,l6,ch,w,ci)
a=m.M
goto b
ad:aQ=f
goto ae
ag:S= *_i32(a,uint32(P))
cr= *_i32(a,uint32(Q))
aR=S-cr
aS=4
P=P+aS
Q=Q+aS
R=R-1
ad=ad+base.I64_extend_i32_u(aR*aR)
ae=ae+base.I64_extend_i32_u(S*S)
goto af
ai:af=2
goto aj
ak:ag=1
goto al
an:cs= *_i32(a,uint32(o)+uint32(_consts[77]))
ct=int32(*_i16(a,uint32(cs+y)))
aV=2
U= *_i32(a,uint32(l5+ct<<(uint(aV)%32)))
aW=U>>31
y=y+aV
T=T+base.B2i32(U!=0)-base.I32_clz(U^aW-aW+1)+32
goto am
ao:bK=bI
goto ap
aq:aX=0
Fn27063(m,an,l6,aX,l,j,i,aU,aX)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
c8= *_i64(a,uint32(b)+224)
bL=c8
goto ar
s:cw=int32(*_u8(a,uint32(aj)+28))
cx=int32(*_u8(a,uint32(aj)+61))
cy=int32(*_u8(a,uint32(g)+uint32(_consts[72])))
cz=int32(*_u8(a,uint32(g)+uint32(_consts[73])))
cA=int32(*_u8(a,uint32(g)+uint32(_consts[75])))
z=0
Fn26774(m,an,cw,cx,cy,cz,cA,l13,z,z,5,j,i,j,i,z,z,e)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
goto Z
t:a7=25583872
goto u
v:a8=a4
goto w
x:bb=25583872
goto y
z:bc=a9
goto A
B: *_i32(a,uint32(b)+56)=1
bd=7
goto C
D:be=7
goto E
F:bf=be
goto G
H:bg=s
goto I
J:bm=6
bp=bk<<(uint(bm)%32)
bq=bl<<(uint(bm)%32)
goto O
K:bM=0-int64(uint64(128-ah)>>8)
goto L
M:bN=0-int64(uint64(128-ai)>>8)
goto N
P:bt=Y
goto Q
R:B=br
goto S
T:bw=Z
goto U
V:C=bu
goto W
X:Fn26783(m,by,aa,j,i,d,h+8)
a=m.M
goto Y
}
func Fn30107(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var k,al,A,f,am,S,an,ao,br,c,bs,ap,aq,ar,as,at int32
var l,T,bt,bu,b,au,av,B,U,aw,ax,V,ay,W,X,bv int32
var az,r,aA,aB,bw,aC,bx,aD,aE,by,bz,bA,aF,bB,bC,aG int32
var aH,aI,Y,aJ,d,C,aK,D,aL,E,F,G,g,aM,aN,aO int32
var bD,bE,bF,H,bG,I,bH,aP,aQ,h,Z,aa,aR,aS,bI,bJ int32
var bK,bL,bM,s,bN,ab,aT,aU,t,ac,J,aV,aW,aX,aY,bO int32
var u,ad,aZ,ae,K,a0,a1,a2,bP,bQ,v,bR,a3,bS,w,x int32
var af,a4,a5,n,e,bT,a6,a7,o,a8,y,p,ag,ah,ai,L int32
var a9,bU,bV,bW,ba,bb,bc,bd,i,bX,bY,bZ,b0,b1,q,j int32
var be,bf,b2,bg,N,aj,bh,O,P,Q,bi,bj,bk,bl,b3,bm int32
var b4,bn,bo,bp,z,R,b5,b6,b7 int32
var ak,b8,bq int64
_,_=bH,bN
k=l3*l4
if 75<l1{A=1048456
goto g
}
if 51<=l1{A=l3<<8
goto g
}
if 25<l1{goto l
}
al=4
m:A=l3<<(uint(al)%32)
g:f= *_i32(a,uint32(l0))
if k<=2{goto n
}
S= *_i32(a,uint32(l8))
ak=262144
an=4
ao=0
b8=base.I64_div_u_s(int64(2147418112),ak)
bq=base.I64_extend_i32_u(an)
if 4294967295<uint64(ak*bq){c=ao
goto h
}
if uint64(b8)<uint64(bq){c=ao
goto h
}
br=Fn38022(m,an*base.I32_wrap_i64(ak))
a=m.M
c=br
h:if c==0{goto o
}
ap=int32(uint32(l1*l1)>>7)
aq=ap+8
ar=1048456
if ar<=A{goto p
}
as=A
q:base.MemoryFill(m,c,int32(255),int32(1048576))
at=2
l=k-at
T=base.I32_div_s(l7,at)
bt= *_i32(a,uint32(l2))
bu= *_i32(a,uint32(l2)+4)
b=0
au=base.B2i32(bt==bu)
r:if b<l{goto s
}
aD=b<<2
aE=aD+l2
by= *_i32(a,uint32(aE))
bz= *_i32(a,uint32(aE)+4)
bA= *_i32(a,uint32(c+int32(uint32(by*1540483478+bz*-962287725)>>12)&1048572))
*_i32(a,uint32(f+aD))=bA
Fn38023(m,c)
a=m.M
aF=T+S
bB=Fn30145(m,l6,aF,l8)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
if bB==0{goto t
}
aG= *_i32(a,uint32(l0))
aH=k-1
aI=2
Y=0
*_i32(a,uint32(aG+aH<<(uint(aI)%32)))=Y
*_i32(a,uint32(aG))=Y
aJ=ap+7
d=l
u:if d==0{goto v
}
C=0
aK=d-as
if uint32(aK)<=uint32(d){goto w
}
D=C
x:aL=4095
E=aH-d
if aL<=E{goto y
}
F=E
z:G=d<<2
g=l2+G
aM= *_i32(a,uint32(f+G))
if l5!=0{goto A
}
aN=0
if uint32(d)<uint32(l3){h=C
Z=aq
aa=aN
goto i
}
aO=g+(Y-l3)<<(uint(aI)%32)
bD= *_i32(a,uint32(aO))
bE= *_i32(a,uint32(g))
if bD!=bE{h=C
Z=aJ
aa=0
goto i
}
bF= *(*int32)(unsafe.Add(a,_consts[78]))
H=m.T0[bF].(func(*base.Module,int32,int32,int32)int32)(m,aO,g,F)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
I=0
bH=base.B2i32(I<H)
if I<H{goto B
}
aP=I
C:if I<H{goto D
}
aQ=0
E:h=aP
Z=aJ
aa=aQ
i:aR=g-4
aS=h<<2
bI= *_i32(a,uint32(aR+aS))
bJ= *_i32(a,uint32(aS+g))
if bI==bJ{goto F
}
s=aN
G:bN=base.B2i32(h<s)
if h<s{goto H
}
ab=h
I:if ab==4095{goto J
}
aT=aM
K:if h<s{goto L
}
aU=aa
M:t=ab
ac=aT
J=aU
aV=Z-1
N:if ac<D{n=t
e=J
goto c
}
aW=aV-1
if aW==0{n=t
e=J
goto c
}
aX=256
if aX<=E{goto O
}
aY=E
P:bO= *_i32(a,uint32(g+t<<2))
u=t
ad=ac
aZ=aW
ae=J
K=bO
Q:a0=2
a1=ad<<(uint(a0)%32)
a2=l2+a1
bP= *_i32(a,uint32(a2+u<<(uint(a0)%32)))
if bP!=K{w=u
x=ae
af=K
goto j
}
bQ= *(*int32)(unsafe.Add(a,_consts[78]))
v=m.T0[bQ].(func(*base.Module,int32,int32,int32)int32)(m,a2,g,F)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
if v<=u{w=u
x=ae
af=K
goto j
}
a3=d-ad
if aY<=v{goto R
}
bS= *_i32(a,uint32(g+v<<2))
w=v
x=a3
af=bS
j:a4= *_i32(a,uint32(a1+f))
if a4<D{n=w
e=x
goto c
}
a5=aZ-1
if a5!=0{u=w
ad=a4
aZ=a5
ae=x
K=af
goto Q
}
n=w
e=x
c:bT= *_i32(a,uint32(l0))
a6=bT+G
a7=e<<12
*_i32(a,uint32(a6))=n|a7
o=d-1
if e==0{i=o
goto b
}
if o==0{i=o
goto b
}
if uint32(o)<uint32(e){i=o
goto b
}
a8=2
y=n
p=d-a8
ag=d
ah=a6-4
ai=o
L=G+(l2-4)
S:a9=p+1
bU= *_i32(a,uint32(L+(0-e<<(uint(a8)%32))))
bV= *_i32(a,uint32(L))
if bU!=bV{goto T
}
if e==1{goto e
}
if y!=4095{goto e
}
if uint32(ag)<=uint32(p+4096){goto e
}
i=ai
b:bX=base.I32_div_u_s((l-i)*(l7-T),l)
bY=Fn30145(m,l6,bX+aF,l8)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
if bY!=0{d=i
goto u
}
return 0
l:al=6
goto m
n:am=0
*_i32(a,uint32(f+k<<2-4))=am
*_i32(a,uint32(f))=am
return 1
o:bs= *_i32(a,uint32(l6)+92)
if bs==0{goto U
}
V:return 0
U: *_i32(a,uint32(l6)+92)=1
goto V
p:as=ar
goto q
W:Fn38023(m,c)
a=m.M
return 0
d:b5=base.I32_div_s(z*T,l)
b6=Fn30145(m,l6,b5+S,l8)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
if b6!=0{b=z
au=R
goto r
}
goto W
f:be=ay*1540483478
if j&1!=0{goto X
}
N=q
aj=j
Y:bh=0
if j==1{z=N
R=bh
goto d
}
O=N
P=be-aj*962287725
Q=f+N<<2
bi=aj
Z:bj=12
bk=1048572
bl=c+int32(uint32(P)>>(uint(bj)%32))&bk
b3= *_i32(a,uint32(bl))
*_i32(a,uint32(Q))=b3
*_i32(a,uint32(bl))=O
bm=c+int32(uint32(P+962287725)>>(uint(bj)%32))&bk
b4= *_i32(a,uint32(bm))
*_i32(a,uint32(Q+4))=b4
*_i32(a,uint32(bm))=O+1
bn=2
bo=O+bn
bp=bi-bn
if bp!=0{O=bo
P=P+1924575450
Q=Q+8
bi=bp
goto Z
}
z=bo
R=bh
goto d
s:av=2
B=b<<(uint(av)%32)
U=l2+B
aw= *_i32(a,uint32(U+8))
ax=b+1
V= *_i32(a,uint32(l2+ax<<(uint(av)%32)))
if au==0{goto k
}
if V!=aw{goto k
}
ay= *_i32(a,uint32(U))
if k<=b+3{q=b
j=1
goto f
}
W=B+(l2+12)
X=3
aa:bv= *_i32(a,uint32(W))
if ay==bv{goto ab
}
r=X-2
ac:if 4096<=uint32(r){goto ad
}
if r!=0{q=b
j=r
goto f
}
z=b
R=0
goto d
k:bw= *_i32(a,uint32(U))
aC=c+int32(uint32(bw*1540483478+V*-962287725)>>12)&1048572
bx= *_i32(a,uint32(aC))
*_i32(a,uint32(B+f))=bx
*_i32(a,uint32(aC))=b
z=ax
R=base.B2i32(V==aw)
goto d
ab:az=X+1
if k-b!=az{W=W+4
X=az
goto aa
}
r=l-b
goto ac
ad:aA=r-4095
aB=aA<<2
if aB!=0{goto ae
}
af:q=b+aA
j=4095
goto f
ae:base.MemoryFill(m,B+f,int32(255),aB)
goto af
a:return 0
t:return 0
v:b0=Fn30145(m,l6,l7+S,l8)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
return b0
w:D=aK
goto x
y:F=aL
goto z
A:t=C
ac=aM
J=0
aV=aq
goto N
B:aP=H
goto C
D:aQ=l3
goto E
F:bK= *(*int32)(unsafe.Add(a,_consts[78]))
bL=m.T0[bK].(func(*base.Module,int32,int32,int32)int32)(m,aR,g,F)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
s=bL
goto G
H:ab=s
goto I
J:aT=D-1
goto K
L:aU=1
goto M
O:aY=aX
goto P
R:n=v
e=a3
goto c
T:i=a9
goto b
ag:i=bb+1
goto b
e:bW=base.B2i32(y<4095)
ba=y+bW
*_i32(a,uint32(ah))=ba|a7
bb=p-1
if p!=0{goto ah
}
ai:goto ag
ah:if y<4095{goto aj
}
bc=ag
ak:bd=4
if uint32(e)<=uint32(p){y=ba
p=bb
ag=bc
ah=ah-bd
ai=ai-1
L=L-bd
goto S
}
goto ai
aj:bc=a9
goto ak
X:bf=c+int32(uint32(j*-962287725+be)>>12)&1048572
b2= *_i32(a,uint32(bf))
*_i32(a,uint32(f+q<<2))=b2
*_i32(a,uint32(bf))=q
bg=1
N=q+bg
aj=j-bg
goto Y
}
func Fn30648(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var a9,s,ba,bb,bc,bd,P,j,c,be,h,t,d,k,v,bf int32
var u,bg,w,Q,bh,bi,R,o,S,x,T,bj,bk,y,U,bl int32
var z,bm,A,B,V,W,bn,bo,p,bp,bq,C,X,br,bs,l int32
var Y,Z,bt,bu,aa,ab,D,ac,ad,e,E,ae,af,ag,ah,ai int32
var aj,ak,al,am,an,ao,ap,aq,ar,as,at,au,av,aw,ax,ay int32
var az,aA,i,F,bv,f,q,G,aB,aC,aD,H,aE,n,aF,aG int32
var aH,bw,I,J,K,L,b,aI,r,aJ,N,aK,aL,g,bx,by int32
var aM,aN,aO,O,aP,aQ,aR,bz,bA,aS,aT,aU,bB,bC,aV,aW int32
var aX,aY,aZ,bD,bE,a0,a1,bF,bG,a2,a3,a4,a5,bH,bI,a6 int32
var a7,bJ,bK,bL,a8 int32
a9=m.G0
s=a9-480
m.G0=s
ba= *_i32(a,uint32(l0)+324)
bb= *_i32(a,uint32(l0)+420)
bc= *_i32(a,uint32(bb)+124)
if bc==8{bd= *_i32(a,uint32(l0)+212)
if bd==12{P=16
}else{P=1
}
j=P
}else{j=1
}
c=ba+4096
be= *_i32(a,uint32(l1)+80)
h=l2
t=0
for{d=t+s
k=t+be
v= -64
bf= *_i32(a,uint32(k-v))
u=32
bg=int32(*_i16(a,uint32(h+u)))
w=bf*(j*bg)
Q=128
bh= *_i32(a,uint32(k+Q))
bi=int32(*_i16(a,uint32(h-v)))
R=bh*(j*bi)
o=w-R
S=o*374
x=R+w
T=x*10958
bj= *_i32(a,uint32(k))
bk=int32(*_i16(a,uint32(h)))
y=bj*(j<<13*bk)|2048
U=192
bl= *_i32(a,uint32(k+U))
z=96
bm=int32(*_i16(a,uint32(h+z)))
A=bl*(j*bm)
B=y+A*9373
V=S+T+B
W=224
bn= *_i32(a,uint32(k+W))
bo=int32(*_i16(a,uint32(h+112)))
p=bn*(j*bo)
bp= *_i32(a,uint32(k+z))
bq=int32(*_i16(a,uint32(h+48)))
C=bp*(j*bq)
X=C* -11018
br= *_i32(a,uint32(k+u))
bs=int32(*_i16(a,uint32(h+16)))
l=br*(j*bs)
Y=l-p
Z=160
bt= *_i32(a,uint32(k+Z))
bu=int32(*_i16(a,uint32(h+80)))
aa=bt*(j*bu)
ab=10033
D=aa*ab
ac=Y*11522+D
ad=p*20131-X+ac
e=12
*_i32(a,uint32(d+448))=(V-ad)>>(uint(e)%32)
*_i32(a,uint32(d))=(V+ad)>>(uint(e)%32)
E=A*-3580+y
ae=o*2896
af=x*6476
ag=E+(ae+af)
ah=C-p
ai=(ah+l)*6810
aj=ai+l*4209
*_i32(a,uint32(d+416))=(ag-aj)>>(uint(e)%32)
*_i32(a,uint32(d+u))=(ag+aj)>>(uint(e)%32)
ak=(Y-aa)*ab
al=A*-11586+y
am=al+o*5792
*_i32(a,uint32(d-v))=(ak+am)>>(uint(e)%32)
*_i32(a,uint32(d+384))=(am-ak)>>(uint(e)%32)
an=C* -6810
ao=(l+p)*4712
ap=an+l*3897-D+ao
aq=w*11795
ar=aq-T+S+E
*_i32(a,uint32(d+z))=(ap+ar)>>(uint(e)%32)
*_i32(a,uint32(d+352))=(ar-ap)>>(uint(e)%32)
as=ai+ah*-17828
at=B-af+ae
*_i32(a,uint32(d+Q))=(as+at)>>(uint(e)%32)
*_i32(a,uint32(d+320))=(at-as)>>(uint(e)%32)
au=D+X+p*-7121+ao
av=o* -3271
aw=x*4482
ax=av-aw+B
*_i32(a,uint32(d+Z))=(au+ax)>>(uint(e)%32)
*_i32(a,uint32(d+288))=(ax-au)>>(uint(e)%32)
ay=an+l*-9113+ac
az=aw-aq+av+E
*_i32(a,uint32(d+U))=(ay+az)>>(uint(e)%32)
*_i32(a,uint32(d+256))=(az-ay)>>(uint(e)%32)
*_i32(a,uint32(d+W))=(al+o*-11584)>>(uint(e)%32)
aA=t+4
if aA!=u{h=h+2
t=aA
continue
}
break
break
}
i=s
F=0
for{bv= *_i32(a,uint32(l3+F))
f=bv+l4<<1
q= *_i32(a,uint32(i+28))
G= *_i32(a,uint32(i+12))
aB=G* -11018
aC= *_i32(a,uint32(i+20))
aD=10033
H=aC*aD
aE=4
n= *_i32(a,uint32(i+aE))
aF=n-q
aG=H+aF*11522
aH=q*20131-aB+aG
bw= *_i32(a,uint32(i))
I=bw<<13+65536
J= *_i32(a,uint32(i+24))
K=I+J*9373
L= *_i32(a,uint32(i+8))
b=16
aI= *_i32(a,uint32(i+b))
r=L-aI
aJ=r*374
N=aI+L
aK=N*10958
aL=K+(aJ+aK)
g=32766
bx=int32(*_u16(a,uint32(c+int32(uint32(aH+aL)>>(uint(b)%32))&g)))
*_u16(a,uint32(f))=uint16(bx)
by=int32(*_u16(a,uint32(c+int32(uint32(aL-aH)>>(uint(b)%32))&g)))
*_u16(a,uint32(f)+28)=uint16(by)
aM=G-q
aN=(n+aM)*6810
aO=aN+n*4209
O=J*-3580+I
aP=r*2896
aQ=N*6476
aR=O+(aP+aQ)
bz=int32(*_u16(a,uint32(c+int32(uint32(aO+aR)>>(uint(b)%32))&g)))
*_u16(a,uint32(f)+2)=uint16(bz)
bA=int32(*_u16(a,uint32(c+int32(uint32(aR-aO)>>(uint(b)%32))&g)))
*_u16(a,uint32(f)+26)=uint16(bA)
aS=(aF-aC)*aD
aT=J*-11586+I
aU=aT+r*5792
bB=int32(*_u16(a,uint32(c+int32(uint32(aS+aU)>>(uint(b)%32))&g)))
*_u16(a,uint32(f)+4)=uint16(bB)
bC=int32(*_u16(a,uint32(c+int32(uint32(aU-aS)>>(uint(b)%32))&g)))
*_u16(a,uint32(f)+24)=uint16(bC)
aV=(n+q)*4712
aW=G* -6810
aX=aV+(aW+n*3897-H)
aY=L*11795
aZ=aY-aK+aJ+O
bD=int32(*_u16(a,uint32(c+int32(uint32(aX+aZ)>>(uint(b)%32))&g)))
*_u16(a,uint32(f)+6)=uint16(bD)
bE=int32(*_u16(a,uint32(c+int32(uint32(aZ-aX)>>(uint(b)%32))&g)))
*_u16(a,uint32(f)+22)=uint16(bE)
a0=aN+aM*-17828
a1=K-aQ+aP
bF=int32(*_u16(a,uint32(c+int32(uint32(a0+a1)>>(uint(b)%32))&g)))
*_u16(a,uint32(f)+8)=uint16(bF)
bG=int32(*_u16(a,uint32(c+int32(uint32(a1-a0)>>(uint(b)%32))&g)))
*_u16(a,uint32(f)+20)=uint16(bG)
a2=H+aB+q*-7121+aV
a3=r* -3271
a4=N*4482
a5=a3-a4+K
bH=int32(*_u16(a,uint32(c+int32(uint32(a2+a5)>>(uint(b)%32))&g)))
*_u16(a,uint32(f)+10)=uint16(bH)
bI=int32(*_u16(a,uint32(c+int32(uint32(a5-a2)>>(uint(b)%32))&g)))
*_u16(a,uint32(f)+18)=uint16(bI)
a6=aW+n*-9113+aG
a7=a4-aY+a3+O
bJ=int32(*_u16(a,uint32(c+int32(uint32(a6+a7)>>(uint(b)%32))&g)))
*_u16(a,uint32(f)+12)=uint16(bJ)
bK=int32(*_u16(a,uint32(c+int32(uint32(a7-a6)>>(uint(b)%32))&g)))
*_u16(a,uint32(f)+16)=uint16(bK)
bL=int32(*_u16(a,uint32(c+int32(uint32(aT+r*2147472064)>>(uint(b)%32))&g)))
*_u16(a,uint32(f)+14)=uint16(bL)
a8=F+aE
if a8!=60{i=i+32
F=a8
continue
}
break
break
}
m.G0=s+480
return
}
func Fn32507(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var aA,b,I,aB,aC,aD,J,K,L,N,e,aE,aF,O,l,P int32
var aG,aH,aI,aJ,aK,f,Q,aL,n,aM,aN,aO,aP,aQ,o,R int32
var aR,aS,aT,aU,aV,y,aW,aX,c,S,p,T,aY,aZ,a0,a1 int32
var a2,g,z,U,V,W,X,Y,a3,A,a4,h,a5,a6,a7,a8 int32
var a9,q,Z,ba,bb,bc,bd,be,bf,bg,bh,B,bi,bj,aa,bk int32
var bl,bm,ab,ac,r,bn,bo,bp,bq,br,bs,bt,bu,bv,i,C int32
var ad,ae,af,ag,ah,bw,D,bx,j,by,bz,bA,bB,bC,E,s int32
var ai,bD,aj,ak,bE,bF,bG,bH,al,t,am,bI,bJ,bK,bL,bM int32
var bN,bO,bP,bQ,u,an,bR,bS,bT,bU,bV,d,bW,bX,bY,bZ int32
var ao,F,b0,b1,b2,ap,aq,v,b3,b4,b5,b6,b7,b8,b9,ca int32
var cb,cc,cd,ce,cf,ar,w,as,cg,ch,ci,cj,ck,cl,G,at int32
var cm,H,au,cn,av,aw,co,cp,cq,cr,cs,ct,cu,cv,cw,cx int32
var ax,cy,cz,cA,cB,x,ay,cC,cD,cE,cF,cG,k,cH,cI,cJ int32
var cK,cL,cM,cN,cO,cP,cQ,cR,cS,cT,az,cU,cV,cW,cX,cY int32
var cZ,c0,c1,c2,c3,c4,c5,c6,c7,c8 int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=aJ,aP,aU,a1,a8,bd,bg,bs,bu,bB,bE,bL,bP,bU,bX,b8
_,_,_,_,_,_,_=ca,cj,cq,cu,cA,cF,cK
aA=m.G0
b=aA-672
m.G0=b
I=Fn32511(m,b+656,l4)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC=int32(*_u8(a,uint32(l0)+4))
switch aC{case 0:L=9844351
goto c
case 1:goto p
case 2:goto q
default:}
base.Wasm_trap_unreachable()
for{}
a:return
d:e=Fn35658(m,8498458,N,l5)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
aF= *_i32(a,uint32(l5))
if 0<aF{goto e
}
O=0
*_i32(a,uint32(b)+652)=O
*_i32(a,uint32(b)+604)=40
*_u16(a,uint32(b)+608)=uint16(O)
*_i32(a,uint32(b)+600)=b+609
l=b+592
P=9440401
*_i32(a,uint32(l))=P
aG=Fn37997(m,P)
a=m.M
*_i32(a,uint32(l)+4)=aG
aH= *_i32(a,uint32(l))
aI= *_i32(a,uint32(l)+4)
aJ=Fn34270(m,b+600,aH,aI,l5)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
f=b+584
Q=int32(*_i8(a,uint32(l1)+10))
if Q== -1{goto r
}
aL= *_i32(a,uint32(Q<<2)+uint32(_consts[79]))
n=aL
s: *_i32(a,uint32(f))=n
if n==0{goto t
}
aM=Fn37997(m,n)
a=m.M
*_i32(a,uint32(f)+4)=aM
u:aN= *_i32(a,uint32(f))
aO= *_i32(a,uint32(f)+4)
aP=Fn34270(m,b+600,aN,aO,l5)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
o=b+576
R=9440401
*_i32(a,uint32(o))=R
aR=Fn37997(m,R)
a=m.M
*_i32(a,uint32(o)+4)=aR
aS= *_i32(a,uint32(o))
aT= *_i32(a,uint32(o)+4)
aU=Fn34270(m,b+600,aS,aT,l5)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
y=Fn35658(m,9328231,9142746,l5)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
aX= *_i32(a,uint32(l5))
*_i32(a,uint32(b)+572)=aX
c=b+460
base.MemoryFill(m,c,int32(0),int32(112))
S=0
*_i32(a,uint32(b)+456)=S
*_i32(a,uint32(b)+408)=40
*_i32(a,uint32(b)+404)=b+413
*_u16(a,uint32(b)+412)=uint16(S)
p=b+396
T=9437005
*_i32(a,uint32(p))=T
aY=Fn37997(m,T)
a=m.M
*_i32(a,uint32(p)+4)=aY
aZ= *_i32(a,uint32(p))
a0= *_i32(a,uint32(p)+4)
a1=Fn34270(m,b+404,aZ,a0,b+572)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
g=b+388
z=int32(*_i8(a,uint32(l1)+10))
if z== -1{goto v
}
U= *_i32(a,uint32(l1)+4)
if U!=0{goto w
}
X= -1
if z<0{A=X
goto f
}
Y=int32(*_i16(a,uint32(l1)+8))
if Y<0{A=X
goto f
}
a3= *_i32(a,uint32(z<<2)+uint32(_consts[80]))
A=a3+Y
f:a4= *_i32(a,uint32(A<<2)+uint32(_consts[81]))
h=a4
g: *_i32(a,uint32(g))=h
if h==0{goto x
}
a5=Fn37997(m,h)
a=m.M
*_i32(a,uint32(g)+4)=a5
y:a6= *_i32(a,uint32(g))
a7= *_i32(a,uint32(g)+4)
a8=Fn34270(m,b+404,a6,a7,b+572)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
q=b+380
Z=8493276
*_i32(a,uint32(q))=Z
ba=Fn37997(m,Z)
a=m.M
*_i32(a,uint32(q)+4)=ba
bb= *_i32(a,uint32(q))
bc= *_i32(a,uint32(q)+4)
bd=Fn34270(m,b+404,bb,bc,b+572)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
bf= *_i32(a,uint32(b)+404)
bg=Fn35660(m,y,bf,c,b+572)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
B=0
*_i32(a,uint32(b)+376)=B
*_i32(a,uint32(b)+328)=40
*_i32(a,uint32(b)+324)=b+333
*_u16(a,uint32(b)+332)=uint16(B)
bi= *_i32(a,uint32(b)+572)
if bi<=B{goto z
}
i=b+316
C=int32(*_i8(a,uint32(l1)+10))
if C== -1{goto A
}
ad= *_i32(a,uint32(l1)+4)
if ad!=0{goto B
}
ag= -1
if C<0{D=ag
goto h
}
ah=int32(*_i16(a,uint32(l1)+8))
if ah<0{D=ag
goto h
}
bw= *_i32(a,uint32(C<<2)+uint32(_consts[80]))
D=bw+ah
h:bx= *_i32(a,uint32(D<<2)+uint32(_consts[81]))
j=bx
i: *_i32(a,uint32(i))=j
if j==0{goto C
}
by=Fn37997(m,j)
a=m.M
*_i32(a,uint32(i)+4)=by
D:bz= *_i32(a,uint32(i))
bA= *_i32(a,uint32(i)+4)
bB=Fn34270(m,b+324,bz,bA,l5)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
E:E= *_i32(a,uint32(b)+324)
s=Fn37997(m,E)
a=m.M
if 8<=s{goto F
}
ak=s
G:bE=Fn34270(m,b+600,E,ak,l5)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
bG= *_i32(a,uint32(l2))
if bG==2{goto j
}
bH= *_i32(a,uint32(l5))
*_i32(a,uint32(b)+312)=bH
al=0
*_i32(a,uint32(b)+308)=al
*_i32(a,uint32(b)+260)=40
*_i32(a,uint32(b)+256)=b+265
*_u16(a,uint32(b)+264)=uint16(al)
t=b+248
am=8540669
*_i32(a,uint32(t))=am
bI=Fn37997(m,am)
a=m.M
*_i32(a,uint32(t)+4)=bI
bJ= *_i32(a,uint32(t))
bK= *_i32(a,uint32(t)+4)
bL=Fn34270(m,b+256,bJ,bK,b+312)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
bN= *_i32(a,uint32(b)+600)
bO= *_i32(a,uint32(b)+652)
bP=Fn34270(m,b+256,bN,bO,b+312)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
u=b+240
an=8676721
*_i32(a,uint32(u))=an
bR=Fn37997(m,an)
a=m.M
*_i32(a,uint32(u)+4)=bR
bS= *_i32(a,uint32(u))
bT= *_i32(a,uint32(u)+4)
bU=Fn34270(m,b+256,bS,bT,b+312)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
d=b+128
base.MemoryFill(m,d,int32(0),int32(112))
bW= *_i32(a,uint32(b)+256)
bX=Fn35660(m,e,bW,d,b+312)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
bZ=2
*_u16(a,uint32(b)+68)=uint16(bZ)
*_i32(a,uint32(b)+64)=26254004
ao=0
*_i32(a,uint32(b)+668)=ao
F=b+312
if F!=0{goto H
}
I:v=0
k: *_i32(a,uint32(b)+12)=v
b3= *_i32(a,uint32(b)+312)
if b3<=0{goto J
}
Fn35503(m,b- -64)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
K:b8=Fn35529(m,l4+640,b- -64)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
ca=Fn35521(m,b- -64)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
Fn35641(m,d)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
cd=int32(*_u8(a,uint32(b)+264))
if cd==0{goto j
}
ce= *_i32(a,uint32(b)+256)
Fn34280(m,ce)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
j:ar=0
*_i32(a,uint32(b)+180)=ar
*_i32(a,uint32(b)+132)=40
*_u16(a,uint32(b)+136)=uint16(ar)
*_i32(a,uint32(b)+128)=b+137
w=b+56
as=8540669
*_i32(a,uint32(w))=as
cg=Fn37997(m,as)
a=m.M
*_i32(a,uint32(w)+4)=cg
ch= *_i32(a,uint32(w))
ci= *_i32(a,uint32(w)+4)
cj=Fn34270(m,b+128,ch,ci,l5)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
cl= *_i32(a,uint32(l2))
switch cl{case 0:goto L
case 1:goto M
default:}
N:cs= *_i32(a,uint32(b)+600)
ct= *_i32(a,uint32(b)+652)
cu=Fn34270(m,b+128,cs,ct,l5)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
cw= *_i32(a,uint32(l2))
if cw!=2{goto b
}
cx=int32(*_u8(a,uint32(l3)))
if cx==0{goto b
}
ax=0
*_i32(a,uint32(b)+116)=ax
*_i32(a,uint32(b)+68)=40
*_u16(a,uint32(b)+72)=uint16(ax)
*_i32(a,uint32(b)+64)=b+73
cy= *_i32(a,uint32(b)+128)
cz= *_i32(a,uint32(b)+180)
cA=Fn34270(m,b- -64,cy,cz,l5)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
x=b+32
ay=9437463
*_i32(a,uint32(x))=ay
cC=Fn37997(m,ay)
a=m.M
*_i32(a,uint32(x)+4)=cC
cD= *_i32(a,uint32(x))
cE= *_i32(a,uint32(x)+4)
cF=Fn34270(m,b- -64,cD,cE,l5)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
k=b+24
*_i32(a,uint32(k))=l3
if l3==0{goto O
}
cH=Fn37997(m,l3)
a=m.M
*_i32(a,uint32(k)+4)=cH
P:cI= *_i32(a,uint32(k))
cJ= *_i32(a,uint32(k)+4)
cK=Fn34270(m,b- -64,cI,cJ,l5)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
*_i32(a,uint32(b)+256)=0
cM= *_i32(a,uint32(b)+64)
Fn35662(m,e,cM,I,b+256)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
cO=int32(*_u8(a,uint32(b)+72))
if cO==0{goto b
}
cP= *_i32(a,uint32(b)+64)
Fn34280(m,cP)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
b: *_i32(a,uint32(b)+64)=0
cR= *_i32(a,uint32(b)+128)
Fn35662(m,e,cR,I,b- -64)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
cT= *_i32(a,uint32(l2))
if cT!=1{goto l
}
az= *_i32(a,uint32(b)+64)
if az<=0{goto l
}
*_i32(a,uint32(l5))=az
l:cU=int32(*_u8(a,uint32(b)+136))
if cU!=0{goto Q
}
R:cX=int32(*_u8(a,uint32(b)+332))
if cX!=0{goto S
}
T:c0=int32(*_u8(a,uint32(b)+412))
if c0!=0{goto U
}
V:Fn35641(m,c)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
if y!=0{goto W
}
X:c5=int32(*_u8(a,uint32(b)+608))
if c5==0{goto e
}
c6= *_i32(a,uint32(b)+600)
Fn34280(m,c6)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
e:if e!=0{goto Y
}
m:m.G0=b+672
return
c:N=L
goto d
p:L=l0+19
goto c
q:aD= *_i32(a,uint32(l0)+28)
J= *_i32(a,uint32(aD)+4)
if J!=0{goto Z
}
K=9844351
aa:N=K
goto d
Z:K=J
goto aa
r:n=9844351
goto s
t: *_i32(a,uint32(f)+4)=0
goto u
v:h=9844351
goto g
w:V= *_i32(a,uint32(U)+52)
if V!=0{goto ab
}
W=9844351
ac:h=W
goto g
ab:W=V
goto ac
x: *_i32(a,uint32(g)+4)=0
goto y
z:bj=2
*_u16(a,uint32(b)+132)=uint16(bj)
*_i32(a,uint32(b)+128)=26254004
aa=0
*_i32(a,uint32(b)+64)=aa
if l5!=0{goto ad
}
ae:r=0
n: *_i32(a,uint32(b)+20)=r
bn= *_i32(a,uint32(l5))
if bn<=0{goto af
}
Fn35503(m,b+128)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
ag:bs=Fn34276(m,b+324,b+128,l5)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
bu=Fn35521(m,b+128)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
goto E
ad:bk= *_i32(a,uint32(l5))
if 0<bk{r=aa
goto n
}
if c!=0{goto ah
}
ac=1
ai: *_i32(a,uint32(l5))=ac
goto ae
ah:bl= *_i32(a,uint32(c)+4)
bm= *_i32(a,uint32(c)+88)
ab=Fn35694(m,bl+20,bm,b- -64)
a=m.M
if ab!=0{r=ab
goto n
}
ac=17
goto ai
af: *_i32(a,uint32(b)+256)=r
bo= *_i32(a,uint32(b)+64)
Fn35513(m,b+128,1,b+256,bo)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
bq= *_i32(a,uint32(b)+256)
*_i32(a,uint32(b)+16)=bq
goto ag
A:j=9844351
goto i
B:ae= *_i32(a,uint32(ad)+52)
if ae!=0{goto aj
}
af=9844351
ak:j=af
goto i
aj:af=ae
goto ak
C: *_i32(a,uint32(i)+4)=0
goto D
F:ai=s-7
bD=Fn37990(m,E+ai,8710682)
a=m.M
if bD!=0{goto al
}
aj=ai
am:ak=aj
goto G
al:aj=s
goto am
H:b0= *_i32(a,uint32(F))
if 0<b0{v=ao
goto k
}
if d!=0{goto an
}
aq=1
ao: *_i32(a,uint32(F))=aq
goto I
an:b1= *_i32(a,uint32(d)+4)
b2= *_i32(a,uint32(d)+88)
ap=Fn35694(m,b1+20,b2,b+668)
a=m.M
if ap!=0{v=ap
goto k
}
aq=17
goto ao
J: *_i32(a,uint32(b)+664)=v
b4= *_i32(a,uint32(b)+668)
Fn35513(m,b- -64,1,b+664,b4)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
b6= *_i32(a,uint32(b)+664)
*_i32(a,uint32(b)+8)=b6
goto K
o:co= *_i32(a,uint32(aw))
cp= *_i32(a,uint32(av))
cq=Fn34270(m,b+128,co,cp,l5)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
goto N
M:H=b+40
au=8469602
*_i32(a,uint32(H))=au
cn=Fn37997(m,au)
a=m.M
*_i32(a,uint32(H)+4)=cn
av=b+44
aw=H
goto o
L:G=b+48
at=8433816
*_i32(a,uint32(G))=at
cm=Fn37997(m,at)
a=m.M
*_i32(a,uint32(G)+4)=cm
av=b+52
aw=G
goto o
O: *_i32(a,uint32(k)+4)=0
goto P
Q:cV= *_i32(a,uint32(b)+128)
Fn34280(m,cV)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
goto R
S:cY= *_i32(a,uint32(b)+324)
Fn34280(m,cY)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
goto T
U:c1= *_i32(a,uint32(b)+404)
Fn34280(m,c1)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
goto V
W:Fn35641(m,y)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
goto X
Y:Fn35641(m,e)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
goto m
goto m
}
func Fn32666(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var S,aU,aV,aW,b,aX,T,U,aY,j,aZ,f,h,g,C,V int32
var W,a0,a1,c,a2,d,a3,u,D,X,v,a4,Y,a5,a6,Z int32
var aa,ab,E,ac,w,F,G,ad,a7,ae,a8,a9,ba,af,ag,H int32
var bb,ah,ai,I,aj,bc,bd,ak,be,al,bf,bg,bh,bi,am,bj int32
var J,bk,bl,bm,bn,bo,bp,bq,br,n,o,bs,an,ao,x,ap int32
var K,k,aq,ar,bt,as,at,au,y,p,av,aw,bu,ax,ay,az int32
var L,q,r,bv,aA,aB,z,aC,N,l,aD,aE,bw,aF,aG,aH int32
var A,s,aI,aJ,bx,aK,aL,aM,O,by,bz,bA,bB,P,Q,bC int32
var bD,B,bE,aN,bF,bG,bH,aO,bI,aP,aQ,bJ,bK,bL,bM,aR int32
var bN,bO,bP,bQ,bR,bS,bT,bU,bV,bW,bX,bY,bZ,b0,b1,b2 int32
var b3,b4,b5,b6,b7,b8,b9,ca,cb,cc,cd,ce,cf,cg,ch,ci int32
var cj,ck,cl,cm,cn,co,cp,cq,cr,cs,ct,cu int32
var i,e,t,R,aS int64
var cv,aT float64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=bC,bJ,bL,bO,bQ,bU,bY,b0,b6,b8,cd,cf,cl,cn,cp,cr
_=ct
S=0
aU=m.G0
aV=m.G4
if aU-aV<65536{goto o
}
aW=m.G0
b=aW-416
m.G0=b
aX= *_i32(a,uint32(l0)+8)
T=int32(*_i16(a,uint32(l0)+4))
if T<0{goto p
}
U=T>>5
q:if U==0{goto r
}
j=0
*_i32(a,uint32(b)+132)=j
*_u8(a,uint32(b)+128)=uint8(j)
*_i32(a,uint32(b)+124)=j
*_i64(a,uint32(b)+80)=281474976645120
aZ=2
*_u16(a,uint32(b)+16)=uint16(aZ)
i=0
*_i64(a,uint32(b)+88)=i
*_i64(a,uint32(b)+96)=i
*_i64(a,uint32(b)+104)=i
*_i64(a,uint32(b)+112)=i
*_u8(a,uint32(b)+120)=uint8(j)
*_i32(a,uint32(b)+12)=26254004
*_i32(a,uint32(b)+8)=25858952
f=b+136
*_i64(a,uint32(f)+8)=i
*_u8(a,uint32(f)+4)=uint8(j)
*_u16(a,uint32(f)+16)=uint16(j)
*_i64(a,uint32(f)+24)=i
*_i64(a,uint32(f)+32)=i
*_i64(a,uint32(f)+40)=i
*_i64(a,uint32(f)+48)=i
*_u16(a,uint32(f)+56)=uint16(j)
*_i32(a,uint32(f))=25855028
e=0
*_i64(a,uint32(b)+204)=e
h=0
*_u8(a,uint32(b)+200)=uint8(h)
*_u16(a,uint32(b)+212)=uint16(h)
*_i64(a,uint32(b)+216)=e
*_i64(a,uint32(b)+224)=e
*_i64(a,uint32(b)+232)=e
*_i32(a,uint32(b)+292)=h
*_u8(a,uint32(b)+288)=uint8(h)
*_i32(a,uint32(b)+284)=h
*_i64(a,uint32(b)+240)=281474976645120
*_i64(a,uint32(b)+248)=e
*_i64(a,uint32(b)+256)=e
*_i64(a,uint32(b)+264)=e
*_i64(a,uint32(b)+272)=e
*_u8(a,uint32(b)+280)=uint8(h)
g=b+296
*_i64(a,uint32(g)+8)=e
*_u8(a,uint32(g)+4)=uint8(h)
*_u16(a,uint32(g)+16)=uint16(h)
*_i64(a,uint32(g)+24)=e
*_i64(a,uint32(g)+32)=e
*_i64(a,uint32(g)+40)=e
*_i64(a,uint32(g)+48)=e
*_u16(a,uint32(g)+56)=uint16(h)
*_i32(a,uint32(g))=25855028
t=0
*_i64(a,uint32(b)+364)=t
C=0
*_u8(a,uint32(b)+360)=uint8(C)
*_u16(a,uint32(b)+372)=uint16(C)
*_i64(a,uint32(b)+376)=t
*_i64(a,uint32(b)+384)=t
*_i64(a,uint32(b)+392)=t
*_i64(a,uint32(b)+404)=t
V=b+8
W=V|4
*_i32(a,uint32(b)+400)=W
*_u8(a,uint32(b)+412)=uint8(C)
Fn32664(m,V,l0,l3)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
a1= *_i32(a,uint32(l3))
if a1<=0{goto s
}
t: *_i32(a,uint32(b)+8)=25858952
cp=Fn32393(m,g)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
cr=Fn32393(m,f)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
ct=Fn35521(m,W)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
u:m.G0=b+416
return
o:base.Wasm_trap_unreachable()
for{}
p:U=aX
goto q
r:Fn32439(m,l1)
a=m.M
aY=m.ExcPending
if aY==0{goto u
}
a:return
s:c=b+8
a2=m.G0
d=a2-256
m.G0=d
switch l2{case 0:u=S
goto c
case 1:goto v
default:}
u=1
c:R= *_i64(a,uint32(c)+72)
D=base.I32_wrap_i64(int64(uint64(R)>>16))
aS=281470681743360
if R&aS==aS{goto w
}
X=base.I32_extend16_s(D)
x: *_i32(a,uint32(l1)+728)=X
v=65535
a4=base.B2i32(D&v!=v)
*_u8(a,uint32(l1)+60)=uint8(a4)
if D&v!=v{goto y
}
Y= -1
z: *_i32(a,uint32(l1)+56)=Y
a5= *_i32(a,uint32(c)+96)
if a5!=0{goto d
}
a6= *_i32(a,uint32(c)+108)
if a6<=0{goto d
}
Z=1
aa= *_i32(a,uint32(c)+100)
if aa<Z{goto A
}
ab=aa
B:w=ab
F=S
e:G= *_i32(a,uint32(c)+92)
if 0<G{goto C
}
ae=b+136
a8= *_i32(a,uint32(ae)+12)
if base.B2i32(a8==0)==0{goto D
}
H= -1
if u&1==0{goto E
}
ah=H
ai=H
F: *_i64(a,uint32(l1)+712)=0
*_i32(a,uint32(l1)+68)=ai
*_i32(a,uint32(l1)+84)=ah
*_i32(a,uint32(l1)+96)= -1
I=H
f: *_i32(a,uint32(l1)+76)=I
aj=1
bc=int32(*_u8(a,uint32(c)+112))
if bc==aj{goto G
}
H:ak=0
I: *_u8(a,uint32(l1)+45)=uint8(ak)
be=int32(*_u8(a,uint32(c)+203))
*_u8(a,uint32(l1)+47)=uint8(be)
al= *_i32(a,uint32(c)+196)
if 0<al{goto J
}
*_i32(a,uint32(l1)+92)=F
am= -1
*_i32(a,uint32(l1)+80)=am
bj=0
*_u8(a,uint32(l1)+46)=uint8(bj)
J=am
g: *_i32(a,uint32(l1)+72)=J
bk= *_i32(a,uint32(c))
bl= *_i32(a,uint32(bk)+16)
m.T0[bl].(func(*base.Module,int32,int32,int32))(m,d+192,c,256)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
bn= *_i32(a,uint32(c))
bo= *_i32(a,uint32(bn)+16)
m.T0[bo].(func(*base.Module,int32,int32,int32))(m,d+128,c,0)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
bq=int32(*_u8(a,uint32(c)+120))
if bq==1{goto K
}
*_i32(a,uint32(l1)+52)= -1
Fn35503(m,l1+372)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
bX=1
*_u8(a,uint32(l1)+364)=uint8(bX)
L:bY=Fn35527(m,l1+520,d+192)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
b0=Fn35527(m,l1+648,d+128)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
b2=int32(*_u8(a,uint32(c)+404))
if b2==1{goto M
}
Fn35503(m,l1+172)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
Fn35503(m,l1+300)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
N:cj=int32(*_u8(a,uint32(c)+200))
if cj==1{goto O
}
ck=int32(*_u8(a,uint32(c)+201))
if ck==1{goto P
}
*_i32(a,uint32(l1)+64)=0
h:cl=Fn35521(m,d+128)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
cn=Fn35521(m,d+192)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
m.G0=d+256
goto t
v:a3=int32(*_u8(a,uint32(c)+202))
u=a3
goto c
w:X= -1
goto x
y:Y=base.I32_extend16_s(base.I32_wrap_i64(R))
goto z
d:E= *_i32(a,uint32(c)+100)
ac= *_i32(a,uint32(c)+88)
if ac!=0{w=E
F=ac
goto e
}
w=E
F=base.B2i32(E==0)
goto e
A:ab=Z
goto B
C: *_i64(a,uint32(l1)+712)=0
ad= -1
*_i32(a,uint32(l1)+68)=ad
*_i32(a,uint32(l1)+84)=ad
*_i32(a,uint32(l1)+96)=G
a7= *_i32(a,uint32(c)+84)
I=a7+G
goto f
D:if u&1==0{goto Q
}
af= -1
*_i32(a,uint32(l1)+68)=af
*_i32(a,uint32(l1)+84)=af
aT=float64(0)
R:ag= -1
*_i32(a,uint32(l1)+96)=ag
*_f64(a,uint32(l1)+712)=aT
I=ag
goto f
Q: *_i32(a,uint32(l1)+84)=w
a9= *_i32(a,uint32(c)+108)
*_i32(a,uint32(l1)+68)=a9
cv=Fn32416(m,ae)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
aT=cv
goto R
E:bb= *_i32(a,uint32(c)+108)
ah=w
ai=bb
goto F
G:bd= *_i32(a,uint32(c)+108)
if bd==0{ak=aj
goto I
}
goto H
J: *_i32(a,uint32(l1)+80)=al
bf=int32(*_u8(a,uint32(c)+192))
*_u8(a,uint32(l1)+46)=uint8(bf)
bg= *_i32(a,uint32(c)+92)
if bg!=0{*_i32(a,uint32(l1)+92)=1
J= -1
goto g
}
bh= *_i32(a,uint32(c)+88)
*_i32(a,uint32(l1)+92)=bh
bi= *_i32(a,uint32(c)+96)
J=bi
goto g
K:br= *_i32(a,uint32(c)+116)
n=d+192
o=0
bs= *_i32(a,uint32(n)+8)
an=int32(*_i16(a,uint32(n)+4))
if an<o{goto S
}
ao=an>>5
T:if ao<=0{L=o
goto i
}
x=o
ap=o
K=o
U:k=Fn35538(m,n,K)
a=m.M
switch ap-1{case 0:goto V
case 1:goto W
case 2:goto X
default:}
aq=39
y=base.B2i32(k==aq)
p=x+base.B2i32(k!=aq)
j:if uint32(k)<65536{goto Y
}
av=2
Z:aw=av+K
bu= *_i32(a,uint32(n)+8)
ax=int32(*_i16(a,uint32(n)+4))
if ax<0{goto aa
}
ay=ax>>5
ab:if aw<ay{x=p
ap=y
K=aw
goto U
}
az=1
if uint32(az)<uint32(y-az){L=p
goto i
}
*_i32(a,uint32(l3))=1
L=p
i:q=d+128
r=0
bv= *_i32(a,uint32(q)+8)
aA=int32(*_i16(a,uint32(q)+4))
if aA<r{goto ac
}
aB=aA>>5
ad:if aB<=0{O=r
goto k
}
z=r
aC=r
N=r
ae:l=Fn35538(m,q,N)
a=m.M
switch aC-1{case 0:goto af
case 1:goto ag
case 2:goto ah
default:}
aD=39
A=base.B2i32(l==aD)
s=z+base.B2i32(l!=aD)
l:if uint32(l)<65536{goto ai
}
aI=2
aj:aJ=aI+N
bx= *_i32(a,uint32(q)+8)
aK=int32(*_i16(a,uint32(q)+4))
if aK<0{goto ak
}
aL=aK>>5
al:if aJ<aL{z=s
aC=A
N=aJ
goto ae
}
aM=1
if uint32(aM)<uint32(A-aM){O=s
goto k
}
*_i32(a,uint32(l3))=1
O=s
k: *_i32(a,uint32(l1)+52)=br+L+O
by= *_i32(a,uint32(c))
bz= *_i32(a,uint32(by)+16)
m.T0[bz].(func(*base.Module,int32,int32,int32))(m,d- -64,c,1024)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
bB= *_i32(a,uint32(d)+72)
P=int32(*_i16(a,uint32(d)+68))
if P<0{goto am
}
Q=P>>5
an:switch Q-1{case 0:goto ao
case 1:goto ap
default:}
aR=Fn35519(m,d,d- -64,1,Q-2)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
bO=Fn35529(m,l1+372,aR)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
bQ=Fn35521(m,aR)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
b:bS=0
*_u8(a,uint32(l1)+364)=uint8(bS)
bT= *_i32(a,uint32(c)+124)
*_i32(a,uint32(l1)+368)=bT
bU=Fn35521(m,d- -64)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
goto L
S:ao=bs
goto T
m:y=au
p=x+1
goto j
X:if k==39{goto aq
}
at=3
ar:au=at
goto m
W:bt=base.B2i32(k!=39)
if k!=39{goto as
}
as=3
at:y=as
p=x+bt
goto j
V:if k!=39{goto au
}
ar=0
av:au=ar
goto m
au:ar=2
goto av
as:as=2
goto at
aq:at=2
goto ar
Y:av=1
goto Z
aa:ay=bu
goto ab
ac:aB=bv
goto ad
n:A=aH
s=z+1
goto l
ah:if l==39{goto aw
}
aG=3
ax:aH=aG
goto n
ag:bw=base.B2i32(l!=39)
if l!=39{goto ay
}
aF=3
az:A=aF
s=z+bw
goto l
af:if l!=39{goto aA
}
aE=0
aB:aH=aE
goto n
aA:aE=2
goto aB
ay:aF=2
goto az
aw:aG=2
goto ax
ai:aI=1
goto aj
ak:aL=bx
goto al
ap:B=l1+372
bE= *_i32(a,uint32(d)+80)
if P&2!=0{goto aC
}
aN=bE
aD:bF=int32(*_u16(a,uint32(aN)))
if bF==39{goto aE
}
bL=Fn35527(m,B,d- -64)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
goto b
ao:bC=Fn35527(m,l1+372,d- -64)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
goto b
am:Q=bB
goto an
aC:aN=d+70
goto aD
aE:bG=int32(*_u8(a,uint32(B)+4))
if bG&1!=0{goto aF
}
aG:aO=0
bI= *_i32(a,uint32(l1)+380)
aP=int32(*_i16(a,uint32(l1)+376))
if aP<aO{goto aH
}
aQ=aP>>5
aI:bJ=Fn35518(m,B,aO,aQ,25858870,0,-1)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
goto b
aF:bH=2
*_u16(a,uint32(B)+4)=uint16(bH)
goto aG
aH:aQ=bI
goto aI
M:b3= *_i32(a,uint32(c))
b4= *_i32(a,uint32(b3)+16)
m.T0[b4].(func(*base.Module,int32,int32,int32))(m,d- -64,c,768)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
b6=Fn35529(m,l1+172,d- -64)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
b8=Fn35521(m,d- -64)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
ca= *_i32(a,uint32(c))
cb= *_i32(a,uint32(ca)+16)
m.T0[cb].(func(*base.Module,int32,int32,int32))(m,d- -64,c,512)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
cd=Fn35529(m,l1+300,d- -64)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
cf=Fn35521(m,d- -64)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
goto N
O: *_i32(a,uint32(l1)+64)=2
goto h
P: *_i32(a,uint32(l1)+64)=3
goto h
}
func Fn32726(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var bu,bv,bw,c,aj,bx,by,bz,bA,bB,f,ak,bC,h,bD,b int32
var al,D,E,bE,t,bF,g,am,an,bG,bH,ao,ap,bI,F,G int32
var u,aq,H,I,bJ,n,bK,bL,ar,as,o,j,bM,bN,i,bO int32
var at,d,bP,J,bQ,v,au,av,bR,aw,ax,ay,K,bS,L,k int32
var bT,N,az,O,aA,bU,P,w,Q,aB,aC,aD,s,bV,aE,R int32
var bW,aF,aG,aH,aI,bX,S,x,aJ,bY,bZ,b0,p,T,b1,aK int32
var aL,b2,aM,b3,b4,b5,b6,aN,b7,b8,b9,y,e,l,ca,cb int32
var aO,aP,cc,cd,ce,cf,cg,ch,ci,aQ,aR,cj,U,aS,aT,ck int32
var aU,aV,cl,V,aW,aX,cm,cn,z,co,aY,aZ,W,a0,cp,a1 int32
var cq,cr,X,a2,cs,ct,cu,a3,a4,Y,a5,a6,cv,Z,cw,cx int32
var cy,cz,aa,a7,cA,cB,cC,cD,cE,cF,cG,cH,cI,cJ,cK,a8 int32
var a9,ab,ba,bb,cL,bc,cM,cN,ac,bd,cO,cP,cQ,be,cR,cS int32
var cT,bf,bg,ad,bh,bi,cU,bj,cV,cW,ae,bk,cX,cY,cZ,bl int32
var bm,af,bn,bo,c0,ag,c1,c2,c3,c4,ah,bp,c5,c6,c7 int32
var bq,r,c8,c9,da,br,bs,bt,db,dc,q,A,dd,de,df,dg float64
var dh,di,dj,dk,ai,B,C float64
var dl,dm,dn,do,dp,dq,dr,ds,dt,du,dv,dw int64
_,_,_,_=bY,b4,b8,cH
bu=m.G0
bv=m.G4
if bu-bv<65536{goto o
}
bw=m.G0
c=bw-208
m.G0=c
aj= *_i32(a,uint32(l0)+100)
bx= *_i32(a,uint32(aj))
by= *_i32(a,uint32(bx)+8)
m.T0[by].(func(*base.Module,int32,int32,int32,int32))(m,aj,l1,l2,l3)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
bA= *_i32(a,uint32(l3))
if 0<bA{goto f
}
Fn32434(m,l1)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
f=c+88
ak=l0+4
bq=Fn32416(m,l1)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
h=l2+96
bD=m.G0
b=bD-240
m.G0=b
al= *_i32(a,uint32(ak)+48)
if al<=0{n=0
goto g
}
r=base.F64_mul(base.F64_abs(bq),float64(1.0000000000000002))
D=0
E=al-1
p:bE= *_i32(a,uint32(ak)+52)
t= *_i32(a,uint32(bE+D))
c8= *_f64(a,uint32(t)+104)
bF= *_i32(a,uint32(t+4)+8)
g= *_i32(a,uint32(bF))
am=0
an= *_i32(a,uint32(g)+144)
if an==am{goto q
}
bH=Fn37990(m,an,8469608)
a=m.M
if bH!=0{q=r
goto h
}
if base.F64_lt(r,float64(0))!=0{goto r
}
br=r
s:bs=base.F64_add(br,float64(0.5))
if base.F64_gt(bs,float64(17))!=0{goto t
}
bt=bs
u:ao=base.I32_trunc_sat_f64_s(bt)<<3
db= *_f64(a,uint32(ao)+uint32(_consts[82]))
dc= *_f64(a,uint32(ao)+uint32(_consts[83]))
q=base.F64_mul(base.F64_add(db,dc),float64(0.5))
h:ap= *_i32(a,uint32(g)+148)
if ap!=0{goto v
}
df= *_f64(a,uint32(g)+160)
dg= *_f64(a,uint32(g)+152)
C=base.F64_div(base.F64_mul(q,df),dg)
c:if base.F64_ge(C,c8)!=0{n=t
goto g
}
if E!=0{D=D+4
E=E-1
goto p
}
n=t
g:if h==0{goto d
}
bK= *_i32(a,uint32(h))
if bK!=0{goto d
}
bL= *_i32(a,uint32(n)+120)
ar=int32(*_i16(a,uint32(n)+116))
if ar<0{goto w
}
as=ar>>5
x:if 0<as{goto y
}
y=b+112
*_i32(a,uint32(y)+24)=0
*_i64(a,uint32(y)+16)=0
*_i64(a,uint32(y)+8)= -4294967296
*_i32(a,uint32(y))=2
e=b+208
l=b+112
ca=2
cb= *_i32(a,uint32(l))
if cb==9{goto z
}
aO=0
*_i32(a,uint32(e)+24)=aO
aP=1
*_u8(a,uint32(e)+20)=uint8(aP)
*_i32(a,uint32(e)+16)=aO
*_u16(a,uint32(e)+14)=uint16(ca)
*_u16(a,uint32(e)+12)=uint16(aP)
*_i32(a,uint32(e))=4
cc=int32(*_u16(a,uint32(l)+21))
*_u16(a,uint32(e)+21)=uint16(cc)
cd=int32(*_u8(a,uint32(l)+23))
*_u8(a,uint32(e)+23)=uint8(cd)
ce= *_i32(a,uint32(l)+8)
*_i32(a,uint32(e)+8)=ce
A:cf= *_i32(a,uint32(b)+232)
*_i32(a,uint32(h)+24)=cf
ds= *_i64(a,uint32(b)+224)
*_i64(a,uint32(h)+16)=ds
dt= *_i64(a,uint32(b)+216)
*_i64(a,uint32(h)+8)=dt
du= *_i64(a,uint32(b)+208)
*_i64(a,uint32(h))=du
d:Fn33853(m,b- -64,n+4,bq,h,l3)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
Fn32291(m,b,n+176,l3)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
ci= *_i32(a,uint32(b)+64)
*_i32(a,uint32(f)+4)=ci
aQ= *_i32(a,uint32(b)+68)
*_i32(a,uint32(f)+8)=aQ
aR= *_i32(a,uint32(b)+72)
*_i32(a,uint32(f)+12)=aR
cj=int32(*_u8(a,uint32(b)+76))
*_u8(a,uint32(f)+16)=uint8(cj)
U=b+80
if U==aQ{goto B
}
ck=0
*_u8(a,uint32(b)+76)=uint8(ck)
*_i32(a,uint32(b)+72)=8
*_i32(a,uint32(b)+68)=U
i:dv= *_i64(a,uint32(b))
*_i64(a,uint32(f)+56)=dv
aU= *_i32(a,uint32(b)+8)
*_i32(a,uint32(f)+64)=aU
aV= *_i32(a,uint32(b)+12)
*_i32(a,uint32(f)+68)=aV
cl=int32(*_u8(a,uint32(b)+16))
*_u8(a,uint32(f)+72)=uint8(cl)
*_i32(a,uint32(b)+64)=0
V=b+20
if V==aU{goto C
}
cm=0
*_u8(a,uint32(b)+16)=uint8(cm)
*_i32(a,uint32(b)+12)=8
*_i32(a,uint32(b)+8)=V
j:cn= *_i32(a,uint32(b)+52)
*_i32(a,uint32(f)+108)=cn
dw= *_i64(a,uint32(b)+56)
*_i64(a,uint32(f)+112)=dw
z=0
*_i32(a,uint32(b)+4)=z
*_i32(a,uint32(b)+52)=z
Fn33742(m,z)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
aY= *_i32(a,uint32(b)+4)
if 0<aY{goto D
}
E:cs=int32(*_u8(a,uint32(b)+16))
if cs!=0{goto F
}
G:a3= *_i32(a,uint32(b)+64)
if 0<a3{goto H
}
I:cA=int32(*_u8(a,uint32(b)+76))
if cA!=0{goto J
}
K:m.G0=b+240
cD= *_i32(a,uint32(l3))
if 0<cD{goto k
}
Fn32291(m,c+8,c+144,l3)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
Fn32469(m,c+76,c+8,l3)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
Fn32292(m,l2+336,c+76)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
cH=Fn32298(m,c+76)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
cJ= *_i32(a,uint32(c)+60)
Fn33742(m,cJ)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
a8= *_i32(a,uint32(c)+12)
if 0<a8{goto L
}
M:cO=int32(*_u8(a,uint32(c)+24))
if cO!=0{goto N
}
O:be= *_i32(a,uint32(l3))
if 0<be{goto k
}
Fn32725(m,c+88|4,l1,l2,be)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
k:cS= *_i32(a,uint32(c)+196)
Fn33742(m,cS)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
bf= *_i32(a,uint32(c)+148)
if 0<bf{goto P
}
Q:cX=int32(*_u8(a,uint32(c)+160))
if cX!=0{goto R
}
S:bl= *_i32(a,uint32(c)+92)
if 0<bl{goto T
}
U:c5=int32(*_u8(a,uint32(c)+104))
if c5==0{goto f
}
c6= *_i32(a,uint32(c)+96)
Fn34280(m,c6)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
f:m.G0=c+208
return
o:base.Wasm_trap_unreachable()
for{}
a:return
b:C=B
goto c
V:dh= *_f64(a,uint32(g)+168)
di= *_f64(a,uint32(g)+152)
dj= *_f64(a,uint32(g)+160)
dk= *_f64(a,uint32(g)+176)
ai=base.F64_sub(base.F64_mul(base.F64_add(r,dh),base.F64_div(di,dj)),dk)
bJ=int32(*_u8(a,uint32(g)+184))
if bJ!=1{B=ai
goto b
}
if base.F64_eq(ai,float64(0))!=0{goto W
}
B=base.F64_div(float64(1),ai)
goto b
q:bG= *_i32(a,uint32(g)+148)
if bG==0{goto V
}
c9= *_f64(a,uint32(g)+152)
da= *_f64(a,uint32(g)+160)
q=base.F64_div(base.F64_mul(r,c9),da)
goto h
r:br=base.F64_neg(r)
goto s
t:bt=float64(17)
goto u
v:bI=Fn37990(m,ap,8469608)
a=m.M
if bI!=0{B=q
goto b
}
if base.F64_lt(q,float64(0))!=0{goto X
}
A=q
Y:if base.F64_ge(A,float64(55.8))!=0{B=float64(17)
goto b
}
F=18
G=am
Z:u=int32(uint32(F+G)>>1)
dd= *_f64(a,uint32(u<<3)+uint32(_consts[82]))
if base.F64_lt(A,dd)==0{goto aa
}
H=u
I=G
ab:if I<H{F=H
G=I
goto Z
}
ac:C=base.F64_convert_i32_u(u)
goto c
X:A=base.F64_neg(q)
goto Y
aa:aq=u+1
de= *_f64(a,uint32(aq<<3)+uint32(_consts[82]))
if base.F64_gt(A,de)==0{goto ac
}
H=F
I=aq
goto ab
W:C=math.Float64frombits(uint64(0x7ff0000000000000))
goto c
w:as=bL
goto x
y:o=b+208
j=Fn35514(m,b+144,n+112)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
bN=m.G0
i=bN-80
m.G0=i
bO= *_i32(a,uint32(l3))
if 0<bO{goto ad
}
*_i32(a,uint32(i)+12)=25889080
d=i+16
bP=8
*_u16(a,uint32(d)+4)=uint16(bP)
*_i32(a,uint32(d))=26254004
J= *_i32(a,uint32(i+12))
if J==0{goto ae
}
v=Fn35766(m,J)
a=m.M
au=int32(*_u16(a,uint32(d)+4))
if v<=1023{goto af
}
*_i32(a,uint32(d)+8)=v
av=au| -32
ag: *_i32(a,uint32(d)+16)=J
*_u16(a,uint32(d)+4)=uint16(av)
*_i32(a,uint32(d)+12)=v+1
ah:bR=int32(*_u16(a,uint32(j)+4))
aw=1
ax=bR&aw
ay=int32(*_u16(a,uint32(d)+4))
if ay&aw!=0{goto ai
}
if ax!=0{goto aj
}
K=0
bS= *_i32(a,uint32(d)+8)
L=base.I32_extend16_s(ay)
if L<K{goto ak
}
k=L>>5
al:bT= *_i32(a,uint32(d)+16)
if L&2!=0{goto am
}
N=bT
an:az=0
if az<k{goto ao
}
O=az
ap:aA=int32(*_u16(a,uint32(j)+4))
if aA&1!=0{goto aq
}
bU= *_i32(a,uint32(j)+8)
P=base.I32_extend16_s(aA)
if P<0{goto ar
}
w=P>>5
as:if K<w{goto at
}
Q=w
au:aB=w-Q
if k<aB{goto av
}
aC=aB
aw:aD=0
if aD<=k{goto ax
}
s=aD
ay:if N==0{goto az
}
bV= *_i32(a,uint32(j)+16)
aE=k&(k>>31)<<1
R=N+aE
if O<0{goto aA
}
aF=O
aB:if aF!=s{goto aC
}
aG=1
if s==0{S=aG
goto l
}
if P&2!=0{goto aD
}
aH=bV
aE:aI=Q<<1+aH
if aI==R{S=aG
goto l
}
bX=Fn35777(m,aI,R,s)
a=m.M
S=base.B2i32(bX==0)
l:x=S
e:aJ=base.B2i32(x==0)
aF:bY=Fn35521(m,d)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
b0= *_i32(a,uint32(i)+12)
*_i32(a,uint32(i)+4)=b0
if aJ!=0{goto m
}
p=i+16
T=0
*_i32(a,uint32(p)+4)=T
*_i32(a,uint32(p))=j
b1= *_i32(a,uint32(j)+8)
aK=int32(*_i16(a,uint32(j)+4))
*_u8(a,uint32(p)+12)=uint8(T)
if aK<T{goto aG
}
aL=aK>>5
aH: *_i32(a,uint32(p)+8)=aL
b2= *_i32(a,uint32(p)+4)
*_i32(a,uint32(p)+4)=b2+20
aM=0
*_i32(a,uint32(o)+24)=aM
*_i32(a,uint32(o))=aM
Fn32686(m,p,o,l3)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
n:m.G0=i+80
b7= *_i32(a,uint32(b)+232)
*_i32(a,uint32(h)+24)=b7
dl= *_i64(a,uint32(b)+224)
*_i64(a,uint32(h)+16)=dl
dm= *_i64(a,uint32(b)+216)
*_i64(a,uint32(h)+8)=dm
dn= *_i64(a,uint32(b)+208)
*_i64(a,uint32(h))=dn
b8=Fn35521(m,j)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
goto d
ad:at=0
*_i32(a,uint32(o)+24)=at
*_i32(a,uint32(o))=at
goto n
ae:bQ=2
*_u16(a,uint32(d)+4)=uint16(bQ)
goto ah
af:av=au&31|v<<5
goto ag
m:aN=0
*_i32(a,uint32(o)+24)=aN
*_i32(a,uint32(o))=aN
*_i32(a,uint32(l3))=3
goto n
aj:b4=Fn35521(m,d)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
b6= *_i32(a,uint32(i)+12)
*_i32(a,uint32(i)+8)=b6
goto m
ai:aJ=base.B2i32(ax==0)
goto aF
ak:k=bS
goto al
am:N=i+22
goto an
ao:O=k
goto ap
aq:x=0
goto e
ar:w=bU
goto as
at:Q=K
goto au
av:aC=k
goto aw
ax:s=aC
goto ay
az:x=base.B2i32(s==0)
goto e
aA:bW=Fn35766(m,R+aE)
a=m.M
aF=bW
goto aB
aC:x=0
goto e
aD:aH=j+6
goto aE
aG:aL=b1
goto aH
z:do= *_i64(a,uint32(l)+24)
*_i64(a,uint32(e)+24)=do
dp= *_i64(a,uint32(l)+16)
*_i64(a,uint32(e)+16)=dp
dq= *_i64(a,uint32(l)+8)
*_i64(a,uint32(e)+8)=dq
dr= *_i64(a,uint32(l))
*_i64(a,uint32(e))=dr
goto A
B:aS=c+108
*_i32(a,uint32(f)+8)=aS
aT=aR<<2
if aT==0{goto i
}
base.MemoryCopy(m,aS,U,aT)
goto i
C:aW=c+164
*_i32(a,uint32(f)+64)=aW
aX=aV<<2
if aX==0{goto j
}
base.MemoryCopy(m,aW,V,aX)
goto j
D:aZ=0
W=z
a0=aY
aI:cp= *_i32(a,uint32(b)+8)
a1= *_i32(a,uint32(cp+W))
if a1!=0{goto aJ
}
X=a0
aK:a2=aZ+1
if a2<X{aZ=a2
W=W+4
a0=X
goto aI
}
goto E
aJ:Fn33742(m,a1)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
cr= *_i32(a,uint32(b)+4)
X=cr
goto aK
F:ct= *_i32(a,uint32(b)+8)
Fn34280(m,ct)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
goto G
H:a4=0
Y=a4
a5=a3
a6=a4
aL:cv= *_i32(a,uint32(b)+68)
Z= *_i32(a,uint32(cv+Y))
if Z!=0{goto aM
}
aa=a5
aN:a7=a6+1
if a7<aa{Y=Y+4
a5=aa
a6=a7
goto aL
}
goto I
aM:cw= *_i32(a,uint32(Z))
cx= *_i32(a,uint32(cw)+4)
m.T0[cx].(func(*base.Module,int32))(m,Z)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
cz= *_i32(a,uint32(b)+64)
aa=cz
goto aN
J:cB= *_i32(a,uint32(b)+68)
Fn34280(m,cB)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
goto K
L:a9=0
ab=a9
ba=a8
bb=a9
aO:cL= *_i32(a,uint32(c)+16)
bc= *_i32(a,uint32(cL+ab))
if bc!=0{goto aP
}
ac=ba
aQ:bd=bb+1
if bd<ac{ab=ab+4
ba=ac
bb=bd
goto aO
}
goto M
aP:Fn33742(m,bc)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
cN= *_i32(a,uint32(c)+12)
ac=cN
goto aQ
N:cP= *_i32(a,uint32(c)+16)
Fn34280(m,cP)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
goto O
P:bg=0
ad=bg
bh=bf
bi=bg
aR:cU= *_i32(a,uint32(c)+152)
bj= *_i32(a,uint32(cU+ad))
if bj!=0{goto aS
}
ae=bh
aT:bk=bi+1
if bk<ae{ad=ad+4
bh=ae
bi=bk
goto aR
}
goto Q
aS:Fn33742(m,bj)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
cW= *_i32(a,uint32(c)+148)
ae=cW
goto aT
R:cY= *_i32(a,uint32(c)+152)
Fn34280(m,cY)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
goto S
T:bm=0
af=bm
bn=bm
bo=bl
aU:c0= *_i32(a,uint32(c)+96)
ag= *_i32(a,uint32(c0+af))
if ag!=0{goto aV
}
ah=bo
aW:bp=bn+1
if bp<ah{af=af+4
bn=bp
bo=ah
goto aU
}
goto U
aV:c1= *_i32(a,uint32(ag))
c2= *_i32(a,uint32(c1)+4)
m.T0[c2].(func(*base.Module,int32))(m,ag)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
c4= *_i32(a,uint32(c)+92)
ah=c4
goto aW
}
func Fn33436(m*base.Module,l0 int32,l1 int32){a:=m.M
var O,P,Q,b,R,S,r,T,U,V,s,W,X,Y,t,Z int32
var aa,ab,p,u,ac,ad,ae,af,ag,ah,ai,aj,x,y,z,k int32
var ak,i,al,am,an,ao,c,ap,aq,ar,as,at,d,au,av,aw int32
var ax,ay,e,az,aA,aB,aC,aD,l,A,aE,aF,aG,aH,aI,aJ int32
var aK,aL,aM,aN,aO,aP,aQ,B,aR,aS,aT,aU,aV,aW,v,aX int32
var aY,aZ,a0,a1,a2,a3,a4,a5,C,D,E,n,a6,j,a7,a8 int32
var a9,ba,f,bb,bc,bd,be,bf,g,bg,bh,bi,bj,bk,h,bl int32
var bm,bn,bo,bp,o,F,bq,G,br,bs,bt,bu,bv,bw,bx,by int32
var bz,bA,bB,bC,bD,w,bE,bF,bG,bH,bI,bJ,bK,bL,bM,bN int32
var bO,q,bP,H,bQ,bR,bS,bT,bU,bV,bW,bX,bY,bZ,b0,b1 int32
var b2,b3,b4,b5,I,b6,b7,b8,b9,ca,J,cb,cc,cd,ce,cf int32
var cg,ch,ci,cj,ck,cl,cm,cn,co,K,cp,cq,cr,cs,ct,cu int32
var L,cv,cw,cx,cy,cz,cA,cB,cC,cD,cE,cF,cG int32
var N,cH int64
var cI,cJ,cK,cL float64
_,_,_,_,_,_,_,_,_,_,_,_=ah,aT,aV,a4,bA,bC,bN,b0,b2,cj,cl,cF
O=m.G0
P=m.G4
if O-P<65536{goto j
}
Q=m.G0
b=Q-224
m.G0=b
R= *_i32(a,uint32(l1))
if 0<R{goto g
}
S=int32(*_u8(a,uint32(l0)+116))
if S!=0{goto g
}
r= *_i32(a,uint32(l0)+120)
if r!=0{goto k
}
l:s= *_i32(a,uint32(l0)+124)
if s!=0{goto m
}
n:t= *_i32(a,uint32(l0)+128)
if t!=0{goto o
}
p:p=l0+120
u= *_i32(a,uint32(l0)+132)
if u!=0{goto q
}
r:N=0
*_i64(a,uint32(p))=N
af=0
*_u8(a,uint32(l0)+116)=uint8(af)
*_i64(a,uint32(p)+8)=N
ag=2
*_u16(a,uint32(b)+164)=uint16(ag)
*_i32(a,uint32(b)+160)=26254004
ah=Fn35527(m,b+160,l0+4)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj=int32(*_u8(a,uint32(l0)+100))
if aj!=0{goto s
}
L=Fn34278(m,76)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
if L==0{goto t
}
cw= *_i32(a,uint32(l0))
cx= *_i32(a,uint32(cw)+32)
cy=m.T0[cx].(func(*base.Module,int32)int32)(m,l0)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
cA=Fn33751(m,L,b+160,cy,0)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
*_i32(a,uint32(l0)+120)=cA
h:cC=1
*_u8(a,uint32(l0)+116)=uint8(cC)
b:cF=Fn35521(m,b+160)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
g:m.G0=b+224
return
j:base.Wasm_trap_unreachable()
for{}
k:T= *_i32(a,uint32(r))
U= *_i32(a,uint32(T)+4)
m.T0[U].(func(*base.Module,int32))(m,r)
a=m.M
V=m.ExcPending
if V==0{goto l
}
a:return
m:W= *_i32(a,uint32(s))
X= *_i32(a,uint32(W)+4)
m.T0[X].(func(*base.Module,int32))(m,s)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto n
o:Z= *_i32(a,uint32(t))
aa= *_i32(a,uint32(Z)+4)
m.T0[aa].(func(*base.Module,int32))(m,t)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto p
q:ac= *_i32(a,uint32(u))
ad= *_i32(a,uint32(ac)+4)
m.T0[ad].(func(*base.Module,int32))(m,u)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto r
t: *_i32(a,uint32(l1))=7
*_i32(a,uint32(l0)+120)=0
Fn33422(m,l0)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
goto b
c: *_i32(a,uint32(l1))=7
Fn33422(m,l0)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
goto b
d: *_i32(a,uint32(l1))=7
goto b
u: *_i32(a,uint32(l1))=27
goto b
s:x=2
y= *_i32(a,uint32(l0)+76)
if y==x{goto v
}
z=0
w:if y==1{goto x
}
k=z
y:ak= *_i32(a,uint32(l0)+104)
switch ak-1{case 0:goto z
case 1:goto A
case 2:goto B
case 3:goto C
default:goto u
}
v:z=x
goto w
x:k=1
goto y
e:A=Fn34278(m,88)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if A==0{goto D
}
*_i32(a,uint32(b)+84)=5
*_i32(a,uint32(b)+80)=25882040
aF=2
*_u16(a,uint32(b)+20)=uint16(aF)
*_i32(a,uint32(b)+16)=26254004
cH= *_i64(a,uint32(b)+80)
*_i64(a,uint32(b)+8)=cH
Fn35561(m,b+16,b+8)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
Fn35501(m,b+80,b+160,b+16)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
aI= *_i32(a,uint32(l0))
aJ= *_i32(a,uint32(aI)+32)
aK=m.T0[aJ].(func(*base.Module,int32)int32)(m,l0)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM= *_i32(a,uint32(l0))
aN= *_i32(a,uint32(aM)+52)
aO=m.T0[aN].(func(*base.Module,int32)int32)(m,l0)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ= *_i32(a,uint32(l0)+92)
B= *(*int32)(unsafe.Add(a,_consts[84]))
aR=Fn33758(m,A,b+80,aK,aO,l,aQ,B)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
*_i32(a,uint32(l0)+132)=aR
aT=Fn35521(m,b+80)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
aV=Fn35521(m,b+16)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
v= *_i32(a,uint32(l0)+132)
if v!=0{goto E
}
F: *_i32(a,uint32(l1))=7
Fn33422(m,l0)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
goto b
C:e=Fn34278(m,32)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if e==0{goto d
}
aA=int32(*_i8(a,uint32(l0)+68))
aB=int32(*_i8(a,uint32(l0)+69))
aC=int32(*_i8(a,uint32(l0)+70))
aD= *_i32(a,uint32(l0)+72)
*_i32(a,uint32(e)+28)=k
*_i32(a,uint32(e)+20)=aD
*_i32(a,uint32(e)+16)=0
*_i32(a,uint32(e)+12)=aC
*_i32(a,uint32(e)+8)=aB
*_i32(a,uint32(e)+4)=aA
*_i32(a,uint32(e))=25866260
*_i32(a,uint32(e)+24)=3
l=e
goto e
B:d=Fn34278(m,32)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if d==0{goto d
}
av=int32(*_i8(a,uint32(l0)+68))
aw=int32(*_i8(a,uint32(l0)+69))
ax=int32(*_i8(a,uint32(l0)+70))
ay= *_i32(a,uint32(l0)+72)
*_i32(a,uint32(d)+28)=k
*_i32(a,uint32(d)+20)=ay
*_i32(a,uint32(d)+16)=0
*_i32(a,uint32(d)+12)=ax
*_i32(a,uint32(d)+8)=aw
*_i32(a,uint32(d)+4)=av
*_i32(a,uint32(d))=25866260
*_i32(a,uint32(d)+24)=2
l=d
goto e
A:c=Fn34278(m,32)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if c==0{goto d
}
aq=int32(*_i8(a,uint32(l0)+68))
ar=int32(*_i8(a,uint32(l0)+69))
as=int32(*_i8(a,uint32(l0)+70))
at= *_i32(a,uint32(l0)+72)
*_i32(a,uint32(c)+28)=k
*_i32(a,uint32(c)+24)=1
*_i32(a,uint32(c)+20)=at
*_i32(a,uint32(c)+16)=ar
*_i32(a,uint32(c)+12)=as
*_i32(a,uint32(c)+8)=0
*_i32(a,uint32(c)+4)=aq
*_i32(a,uint32(c))=25866260
l=c
goto e
z:i=Fn34278(m,32)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if i==0{goto d
}
am=int32(*_i8(a,uint32(l0)+68))
an=int32(*_i8(a,uint32(l0)+69))
ao= *_i32(a,uint32(l0)+72)
*_i32(a,uint32(i)+28)=k
*_i32(a,uint32(i)+24)=0
*_i32(a,uint32(i)+20)=ao
*_i64(a,uint32(i)+12)=0
*_i32(a,uint32(i)+8)=an
*_i32(a,uint32(i)+4)=am
*_i32(a,uint32(i))=25866260
l=i
goto e
E:aY= *_i32(a,uint32(l0))
aZ= *_i32(a,uint32(aY)+32)
a0=m.T0[aZ].(func(*base.Module,int32)int32)(m,l0)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
a2= *_i32(a,uint32(v))
a3= *_i32(a,uint32(a2)+28)
a4=m.T0[a3].(func(*base.Module,int32,int32,int32,int32)int32)(m,v,a0,0,b+144)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
C=2
D= *_i32(a,uint32(l0)+80)
if D==C{goto G
}
E=0
H:if D==1{goto I
}
n=E
J:a6= *_i32(a,uint32(l0)+108)
switch a6-1{case 0:goto K
case 1:goto L
case 2:goto M
case 3:goto N
default:o=l
}
f:F=Fn34278(m,88)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if F==0{goto O
}
G=Fn32518(m,b+16,25882052)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
Fn35501(m,b+80,b+160,G)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
bt= *_i32(a,uint32(l0))
bu= *_i32(a,uint32(bt)+32)
bv=m.T0[bu].(func(*base.Module,int32)int32)(m,l0)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
bx= *_i32(a,uint32(l0)+92)
by=Fn33758(m,F,b+80,bv,0,o,bx,B)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
*_i32(a,uint32(l0)+128)=by
bA=Fn35521(m,b+80)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
bC=Fn35521(m,G)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
w= *_i32(a,uint32(l0)+128)
if w!=0{goto P
}
Q: *_i32(a,uint32(l1))=7
Fn33422(m,l0)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
goto b
D: *_i32(a,uint32(l0)+132)=0
goto F
G:E=C
goto H
I:n=1
goto J
N:h=Fn34278(m,32)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
if h==0{goto c
}
bm=int32(*_i8(a,uint32(l0)+84))
bn=int32(*_i8(a,uint32(l0)+85))
bo=int32(*_i8(a,uint32(l0)+86))
bp= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(h)+28)=n
*_i32(a,uint32(h)+20)=bp
*_i32(a,uint32(h)+16)=0
*_i32(a,uint32(h)+12)=bo
*_i32(a,uint32(h)+8)=bn
*_i32(a,uint32(h)+4)=bm
*_i32(a,uint32(h))=25866260
*_i32(a,uint32(h)+24)=3
o=h
goto f
M:g=Fn34278(m,32)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if g==0{goto c
}
bh=int32(*_i8(a,uint32(l0)+84))
bi=int32(*_i8(a,uint32(l0)+85))
bj=int32(*_i8(a,uint32(l0)+86))
bk= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(g)+28)=n
*_i32(a,uint32(g)+20)=bk
*_i32(a,uint32(g)+16)=0
*_i32(a,uint32(g)+12)=bj
*_i32(a,uint32(g)+8)=bi
*_i32(a,uint32(g)+4)=bh
*_i32(a,uint32(g))=25866260
*_i32(a,uint32(g)+24)=2
o=g
goto f
L:f=Fn34278(m,32)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if f==0{goto c
}
bc=int32(*_i8(a,uint32(l0)+84))
bd=int32(*_i8(a,uint32(l0)+85))
be=int32(*_i8(a,uint32(l0)+86))
bf= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(f)+28)=n
*_i32(a,uint32(f)+24)=1
*_i32(a,uint32(f)+20)=bf
*_i32(a,uint32(f)+16)=bd
*_i32(a,uint32(f)+12)=be
*_i32(a,uint32(f)+8)=0
*_i32(a,uint32(f)+4)=bc
*_i32(a,uint32(f))=25866260
o=f
goto f
K:j=Fn34278(m,32)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if j==0{goto c
}
a8=int32(*_i8(a,uint32(l0)+84))
a9=int32(*_i8(a,uint32(l0)+85))
ba= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(j)+28)=n
*_i32(a,uint32(j)+24)=0
*_i32(a,uint32(j)+20)=ba
*_i64(a,uint32(j)+12)=0
*_i32(a,uint32(j)+8)=a9
*_i32(a,uint32(j)+4)=a8
*_i32(a,uint32(j))=25866260
o=j
goto f
P:bF= *_i32(a,uint32(l0))
bG= *_i32(a,uint32(bF)+32)
bH=m.T0[bG].(func(*base.Module,int32)int32)(m,l0)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
bJ= *_i32(a,uint32(l0)+132)
bK= *_i32(a,uint32(bJ)+72)
bL= *_i32(a,uint32(w))
bM= *_i32(a,uint32(bL)+28)
bN=m.T0[bM].(func(*base.Module,int32,int32,int32,int32)int32)(m,w,bH,bK,b+152)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
cI= *_f64(a,uint32(b)+144)
cJ= *_f64(a,uint32(b)+152)
q=Fn34278(m,76)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
if base.F64_gt(cI,cJ)!=0{goto R
}
if q==0{goto S
}
J=Fn32518(m,b+16,25882052)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
Fn35501(m,b+80,b+160,J)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
cd= *_i32(a,uint32(l0))
ce= *_i32(a,uint32(cd)+32)
cf=m.T0[ce].(func(*base.Module,int32)int32)(m,l0)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
ch=Fn33751(m,q,b+80,cf,0)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
*_i32(a,uint32(l0)+120)=ch
cj=Fn35521(m,b+80)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
cl=Fn35521(m,J)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
cn= *_i32(a,uint32(l0)+120)
if cn!=0{goto T
}
U: *_i32(a,uint32(l1))=7
Fn33422(m,l0)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
goto b
O: *_i32(a,uint32(l0)+128)=0
goto Q
i: *_i32(a,uint32(l1))=7
*_i32(a,uint32(l0)+124)=0
Fn33422(m,l0)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
goto b
R:if q==0{goto V
}
H=Fn32518(m,b+16,25882040)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
Fn35501(m,b+80,b+160,H)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
bS= *_i32(a,uint32(l0))
bT= *_i32(a,uint32(bS)+32)
bU=m.T0[bT].(func(*base.Module,int32)int32)(m,l0)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
bW= *_i32(a,uint32(l0)+132)
bX= *_i32(a,uint32(bW)+72)
bY=Fn33751(m,q,b+80,bU,bX)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
*_i32(a,uint32(l0)+120)=bY
b0=Fn35521(m,b+80)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
b2=Fn35521(m,H)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
b4= *_i32(a,uint32(l0)+120)
if b4!=0{goto W
}
X: *_i32(a,uint32(l1))=7
Fn33422(m,l0)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
goto b
W:I=Fn34278(m,24)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
if I==0{goto i
}
cK= *_f64(a,uint32(b)+152)
b7= *_i32(a,uint32(l0)+120)
b8= *_i32(a,uint32(l0)+128)
b9=Fn33783(m,I,cK,b7,b8)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
*_i32(a,uint32(l0)+124)=b9
goto h
V: *_i32(a,uint32(p))=0
goto X
T:K=Fn34278(m,24)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
if K==0{goto i
}
cL= *_f64(a,uint32(b)+144)
cq= *_i32(a,uint32(l0)+120)
cr= *_i32(a,uint32(l0)+132)
cs=Fn33783(m,K,cL,cq,cr)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
*_i32(a,uint32(l0)+124)=cs
goto h
S: *_i32(a,uint32(p))=0
goto U
}
func Fn33963(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var s,bH,h,bI,au,P,bJ,v,w,bK,av,bL,aw,x,bM,Q int32
var R,bN,ax,bO,S,bP,ay,az,aA,c,bQ,aB,aC,T,bR,y int32
var z,bS,aD,bT,aE,A,bU,U,V,bV,aF,bW,W,bX,aG,aH int32
var aI,d,aJ,aK,X,bY,B,C,bZ,aL,b0,aM,D,b1,Y,Z int32
var b2,aN,b3,aa,b4,aO,aP,aQ,aR,b5,aS,aT,ab,b6,E,F int32
var b7,aU,b8,aV,G,b9,ac,ad,ca,aW,cb,ae,cc,aX,aY,aZ int32
var cd,ce,cf,cg,ch,ci,cj,ck,cl,l,f,cm,a0,j,cn,a1 int32
var co,cp,cq,cr,cs,ct,cu,cv,cw,cx,cy,cz,cA,cB,g,cC int32
var a2,k,cD,a3,cE,cF,cG,cH,cI,cJ,cK,cL,cM,cN,cO,cP int32
var cQ,cR,t,cS,b,af,cT,a4,H,ag,cU,I,a5,cV,ah,J int32
var ai,a6,a7,a8,K,cW,a9,ba,bb,L,bc,N,cX,cY,cZ,c0 int32
var c1,c2,c3,bd,aj,c4,c5,c6,c7,n,c8,c9,da,db,be,ak int32
var dc,dd,de,df,dg,dh,di,dj,bf,dk,bg,bh,dl,dm,e,dn int32
var al,do,dp,dq,dr,ds,dt,du,dv,bi,dw,bj,bk,dx,dy,dz int32
var bl,bm,dA,dB,dC,bn,bo,dD,bp,bq,dE,dF,dG,dH,dI,br int32
var dJ,bs,bt,dK,dL,i,dM,am,an,dN,dO,dP,dQ,dR,dS,dT int32
var dU,o,bu,bv,dV,ao,dW,dX,dY,dZ,d0,ap,bw,d1,bx,by int32
var d2,d3,d4,d5,d6,d7,d8,d9,aq,bz,ea,bA,bB,eb,ec,ed int32
var ee,ef,bC,ar,bD,bE,eg,eh,u,O,as,ei,ej,ek,el,em int32
var en,eo,bF,q,bG,ep,eq,er,es,et,eu,ev,ew,ex,at,p int32
var ey,ez,eA,eB,eC,eD,eE,eF,eG,r int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=cd,cf,ch,cj,co,cq,cs,cv,cx,cz,cE,cG,cI,cL,cN,cP
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=dc,di,dl,dx,dE,dK,dN,dP,dR,dT,dW,d5,ee,eg,ei,ek
_,_,_,_,_,_,_,_,_=em,ep,er,et,ev,ey,eA,eC,eE
s=0
bH=m.G0
h=bH-16
m.G0=h
bI= *_i32(a,uint32(l1))
au=int32(*_u16(a,uint32(l0)+4))
P=base.I32_extend16_s(au)
if au&17!=0{v=s
goto g
}
if P&2!=0{v=l0+6
goto g
}
bJ= *_i32(a,uint32(l0)+16)
v=bJ
g:w= *_i32(a,uint32(l1))
bK= *_i32(a,uint32(l0)+8)
if P<0{goto t
}
av=P>>5
u:bL=Fn34581(m,v+w<<1,av-w)
a=m.M
aw=bL-v
x=aw>>1
*_i32(a,uint32(l1))=x
bM= *_i32(a,uint32(l0)+8)
Q=int32(*_i16(a,uint32(l0)+4))
if Q<0{goto v
}
R=Q>>5
w:if R!=x{goto x
}
az=s
aA=w
y: *_i32(a,uint32(l1))=aA
if az!=0{d=s
goto h
}
c=Fn33964(m,l0,l1)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
if c==0{goto d
}
aB=0
aC=int32(*_u16(a,uint32(l0)+4))
T=base.I32_extend16_s(aC)
if aC&17!=0{y=aB
goto i
}
if T&2!=0{y=l0+6
goto i
}
bR= *_i32(a,uint32(l0)+16)
y=bR
i:z= *_i32(a,uint32(l1))
bS= *_i32(a,uint32(l0)+8)
if T<0{goto z
}
aD=T>>5
A:bT=Fn34581(m,y+z<<1,aD-z)
a=m.M
aE=bT-y
A=aE>>1
*_i32(a,uint32(l1))=A
bU= *_i32(a,uint32(l0)+8)
U=int32(*_i16(a,uint32(l0)+4))
if U<0{goto B
}
V=U>>5
C:if V!=A{goto D
}
aH=aB
aI=z
E: *_i32(a,uint32(l1))=aI
if aH!=0{d=c
goto h
}
if l2!=0{goto F
}
bu=0
G:bv=Fn33965(m,c,bu)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
if bv!=0{ao=bv
goto j
}
*_i32(a,uint32(l3))=7
r=0
b:m.G0=h+16
return r
k:if p==0{r=at
goto b
}
ey=Fn35521(m,p+196)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
eA=Fn35521(m,p+132)
a=m.M
eB=m.ExcPending
if eB!=0{goto a
}
eC=Fn35521(m,p+68)
a=m.M
eD=m.ExcPending
if eD!=0{goto a
}
eE=Fn35521(m,p+4)
a=m.M
eF=m.ExcPending
if eF!=0{goto a
}
Fn33742(m,p)
a=m.M
eG=m.ExcPending
if eG!=0{goto a
}
r=at
goto b
l:ep=Fn35521(m,q+196)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
er=Fn35521(m,q+132)
a=m.M
es=m.ExcPending
if es!=0{goto a
}
et=Fn35521(m,q+68)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
ev=Fn35521(m,q+4)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
Fn33742(m,q)
a=m.M
ex=m.ExcPending
if ex!=0{goto a
}
at=bF
p=bG
goto k
e:ei=Fn35521(m,u+132)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
ek=Fn35521(m,u+68)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
em=Fn35521(m,as)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
Fn33742(m,u)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
if d==0{at=O
p=l
goto k
}
bF=O
q=d
bG=l
goto l
m:eg=Fn35527(m,ar+132,bE+196)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
u=bC
O=ar
as=bD
goto e
H:d7=40
*_u16(a,uint32(h)+12)=uint16(d7)
d8=Fn35502(m,k+4,h+12,0,1)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
aq=g+4
bz=0
ea= *_i32(a,uint32(g)+12)
bA=int32(*_i16(a,uint32(g)+8))
if bA<bz{goto I
}
bB=bA>>5
J:eb=Fn35560(m,d8,aq,bz,bB)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
ed=41
*_u16(a,uint32(h)+14)=uint16(ed)
ee=Fn35502(m,eb,h+14,0,1)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
if l==0{u=g
O=k
as=aq
goto e
}
bC=g
ar=k
bD=aq
bE=l
goto m
K:dY=40
*_u16(a,uint32(h)+8)=uint16(dY)
dZ=Fn35502(m,j+4,h+8,0,1)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
ap=f+4
bw=0
d1= *_i32(a,uint32(f)+12)
bx=int32(*_i16(a,uint32(f)+8))
if bx<bw{goto L
}
by=bx>>5
M:d2=Fn35560(m,dZ,ap,bw,by)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
d4=41
*_u16(a,uint32(h)+10)=uint16(d4)
d5=Fn35502(m,d2,h+10,0,1)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
if d==0{u=f
O=j
as=ap
goto e
}
bC=f
ar=j
bD=ap
bE=d
goto m
j:dW=Fn35527(m,ao+132,c+196)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
bF=ao
q=c
bG=s
goto l
F:t=0
cS=m.G0
b=cS-160
m.G0=b
af=c+4
cT= *_i32(a,uint32(c)+12)
a4=int32(*_i16(a,uint32(c)+8))
if a4<t{goto N
}
H=a4>>5
O:ag=3
cU=m.G0
I=cU-16
m.G0=I
a5=int32(*_u16(a,uint32(af)+4))
if a5&1!=0{N=255
goto f
}
cV= *_i32(a,uint32(af)+8)
ah=base.I32_extend16_s(a5)
if ah<0{goto P
}
J=ah>>5
Q:if t<J{goto R
}
ai=J
S:a6=J-ai
if H<a6{goto T
}
a7=a6
U:a8=0
if a8<=H{goto V
}
K=a8
W:cW= *_i32(a,uint32(af)+16)
if ah&2!=0{goto X
}
a9=cW
Y:ba=ai<<1+a9
bb=25890002
if ba!=bb{goto Z
}
if K==ag{goto n
}
N=int32(uint32(K-ag)>>24)|1
f:m.G0=I+16
*_i32(a,uint32(b)+20)=25890002
if base.I32_extend8_s(N)!=0{o=t
goto c
}
cX= *_i32(a,uint32(l3))
if 0<cX{o=t
goto c
}
cY= *(*int32)(unsafe.Add(a,_consts[85]))
if cY==2{goto o
}
cZ=Fn35370(m,28249420)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
if cZ==0{goto o
}
Fn33966(m,l3)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
c2= *_i32(a,uint32(l3))
*(*int32)(unsafe.Add(a,_consts[86]))=c2
Fn35371(m,28249420)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
aa:aj=0
c4= *_i32(a,uint32(l3))
if aj<c4{o=aj
goto c
}
Fn35368(m,28249428)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
c6= *(*int32)(unsafe.Add(a,_consts[87]))
c7= *_i32(a,uint32(c6))
n=Fn35250(m,c7,c+68)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
c9= *(*int32)(unsafe.Add(a,_consts[88]))
Fn37808(m,c9)
a=m.M
if n==0{o=aj
goto c
}
da=2
*_u16(a,uint32(b)+96)=uint16(da)
*_i32(a,uint32(b)+92)=26254004
db= *_i32(a,uint32(c)+204)
be=int32(*_i16(a,uint32(c)+200))
if be<0{goto ab
}
ak=be>>5
ac:if ak!=0{goto ad
}
ae:de=int32(*_u8(a,uint32(c)+260))
if de!=0{goto af
}
ag:bf=0
dk= *_i32(a,uint32(n)+8)
bg=int32(*_i16(a,uint32(n)+4))
if bg<bf{goto ah
}
bh=bg>>5
ai:dl=Fn35560(m,b+92,n,bf,bh)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
*_i32(a,uint32(b)+24)=25890002
e=b+28
dn=8
*_u16(a,uint32(e)+4)=uint16(dn)
*_i32(a,uint32(e))=26254004
al= *_i32(a,uint32(b+24))
if al==0{goto aj
}
dp=int32(*_u16(a,uint32(al+6)))
if dp!=0{goto ak
}
dr=104
*_i32(a,uint32(e)+16)=al
*_u16(a,uint32(e)+4)=uint16(dr)
*_i32(a,uint32(e)+12)=4
p:ds= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+12)=ds
dt=45
*_u16(a,uint32(b)+158)=uint16(dt)
du=Fn35502(m,e,b+158,0,1)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
bi=0
dw= *_i32(a,uint32(n)+8)
bj=int32(*_i16(a,uint32(n)+4))
if bj<bi{goto al
}
bk=bj>>5
am:dx=Fn35560(m,du,n,bi,bk)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
dz= *_i32(a,uint32(c)+140)
bl=int32(*_i16(a,uint32(c)+136))
if bl<0{goto an
}
bm=bl>>5
ao:if bm!=0{goto ap
}
aq:i=Fn34278(m,196)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
if i!=0{goto ar
}
as:dR=Fn35521(m,e)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
dT=Fn35521(m,b+92)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
o=i
c:m.G0=b+160
if o!=0{ao=o
goto j
}
bu=1
goto G
q:if l2==0{goto at
}
g=Fn33965(m,d,0)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
a2=0
k=Fn33965(m,l,a2)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
if k!=0{goto au
}
a3=a2
av:if a3!=0{goto H
}
if g!=0{goto aw
}
ax:if k!=0{goto ay
}
az: *_i32(a,uint32(l3))=7
r=0
goto b
d: *_i32(a,uint32(l1))=bI
r=0
goto b
h:aJ=0
aK=int32(*_u16(a,uint32(l0)+4))
X=base.I32_extend16_s(aK)
if aK&17!=0{B=aJ
goto r
}
if X&2!=0{B=l0+6
goto r
}
bY= *_i32(a,uint32(l0)+16)
B=bY
r:C= *_i32(a,uint32(l1))
bZ= *_i32(a,uint32(l0)+8)
if X<0{goto aA
}
aL=X>>5
aB:b0=Fn34581(m,B+C<<1,aL-C)
a=m.M
aM=b0-B
D=aM>>1
*_i32(a,uint32(l1))=D
b1= *_i32(a,uint32(l0)+8)
Y=int32(*_i16(a,uint32(l0)+4))
if Y<0{goto aC
}
Z=Y>>5
aD:if Z!=D{goto aE
}
aP=aJ
aQ=C
aF: *_i32(a,uint32(l1))=aQ
if aP!=0{l=s
goto q
}
aR=Fn33964(m,l0,l1)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
if aR!=0{goto aG
}
aH:if d==0{goto d
}
cd=Fn35521(m,d+196)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
cf=Fn35521(m,d+132)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
ch=Fn35521(m,d+68)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
cj=Fn35521(m,d+4)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
Fn33742(m,d)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
goto d
t:av=bK
goto u
v:R=bM
goto w
x:if uint32(x)<uint32(R){goto aI
}
S=65535
aJ:bP=base.B2i32(S==40)
if S==40{goto aK
}
ay=w
aL:az=bP
aA=ay
goto y
aI:bN= *_i32(a,uint32(l0)+16)
if Q&2!=0{goto aM
}
ax=bN
aN:bO=int32(*_u16(a,uint32(ax+aw)))
S=bO
goto aJ
aM:ax=l0+6
goto aN
aK:ay=x+1
goto aL
a:return 0
z:aD=bS
goto A
B:V=bU
goto C
D:if uint32(A)<uint32(V){goto aO
}
W=65535
aP:bX=base.B2i32(W==40)
if W==40{goto aQ
}
aG=z
aR:aH=bX
aI=aG
goto E
aO:bV= *_i32(a,uint32(l0)+16)
if U&2!=0{goto aS
}
aF=bV
aT:bW=int32(*_u16(a,uint32(aF+aE)))
W=bW
goto aP
aS:aF=l0+6
goto aT
aQ:aG=A+1
goto aR
aA:aL=bZ
goto aB
aC:Z=b1
goto aD
aE:if uint32(D)<uint32(Z){goto aU
}
aa=65535
aV:b4=base.B2i32(aa==41)
if aa==41{goto aW
}
aO=C
aX:aP=b4
aQ=aO
goto aF
aU:b2= *_i32(a,uint32(l0)+16)
if Y&2!=0{goto aY
}
aN=b2
aZ:b3=int32(*_u16(a,uint32(aN+aM)))
aa=b3
goto aV
aY:aN=l0+6
goto aZ
aW:aO=D+1
goto aX
aG:aS=0
aT=int32(*_u16(a,uint32(l0)+4))
ab=base.I32_extend16_s(aT)
if aT&17!=0{E=aS
goto s
}
if ab&2!=0{E=l0+6
goto s
}
b6= *_i32(a,uint32(l0)+16)
E=b6
s:F= *_i32(a,uint32(l1))
b7= *_i32(a,uint32(l0)+8)
if ab<0{goto a0
}
aU=ab>>5
a1:b8=Fn34581(m,E+F<<1,aU-F)
a=m.M
aV=b8-E
G=aV>>1
*_i32(a,uint32(l1))=G
b9= *_i32(a,uint32(l0)+8)
ac=int32(*_i16(a,uint32(l0)+4))
if ac<0{goto a2
}
ad=ac>>5
a3:if ad!=G{goto a4
}
aY=aS
aZ=F
a5: *_i32(a,uint32(l1))=aZ
if aY!=0{l=aR
goto q
}
goto aH
a0:aU=b7
goto a1
a2:ad=b9
goto a3
a4:if uint32(G)<uint32(ad){goto a6
}
ae=65535
a7:cc=base.B2i32(ae==41)
if ae==41{goto a8
}
aX=F
a9:aY=cc
aZ=aX
goto a5
a6:ca= *_i32(a,uint32(l0)+16)
if ac&2!=0{goto ba
}
aW=ca
bb:cb=int32(*_u16(a,uint32(aW+aV)))
ae=cb
goto a7
ba:aW=l0+6
goto bb
a8:aX=G+1
goto a9
at:f=Fn33965(m,l,0)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
a0=0
j=Fn33965(m,d,a0)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
if j!=0{goto bc
}
a1=a0
bd:if a1!=0{goto K
}
if f!=0{goto be
}
bf:if j!=0{goto bg
}
bh: *_i32(a,uint32(l3))=7
r=0
goto b
bc:a1=f
goto bd
be:co=Fn35521(m,f+132)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
cq=Fn35521(m,f+68)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
cs=Fn35521(m,f+4)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
Fn33742(m,f)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
goto bf
bg:cv=Fn35521(m,j+132)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
cx=Fn35521(m,j+68)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
cz=Fn35521(m,j+4)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
Fn33742(m,j)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
goto bh
au:a3=g
goto av
aw:cE=Fn35521(m,g+132)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
cG=Fn35521(m,g+68)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
cI=Fn35521(m,g+4)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
Fn33742(m,g)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
goto ax
ay:cL=Fn35521(m,k+132)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
cN=Fn35521(m,k+68)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
cP=Fn35521(m,k+4)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
Fn33742(m,k)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
goto az
N:H=cT
goto O
P:J=cV
goto Q
R:ai=t
goto S
T:a7=H
goto U
V:K=a7
goto W
n:N=0
goto f
X:a9=c+10
goto Y
Z:L=0
*_i32(a,uint32(I)+12)=L
bc=Fn35747(m,ba,K,bb,ag,65536,L,L,I+12)
a=m.M
if bc==L{goto n
}
N=int32(uint32(bc)>>24)|1
goto f
o:bd= *(*int32)(unsafe.Add(a,_consts[86]))
if bd<=0{goto aa
}
*_i32(a,uint32(l3))=bd
o=0
goto c
ab:ak=db
goto ac
ad:dc=Fn35560(m,b+92,c+196,0,ak)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
goto ae
af:df=Fn35502(m,b+92,25890002,0,3)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
dh=45
*_u16(a,uint32(b)+28)=uint16(dh)
di=Fn35502(m,df,b+28,0,1)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
*_i32(a,uint32(b)+16)=25890002
goto ag
ah:bh=dk
goto ai
aj:do=2
*_u16(a,uint32(e)+4)=uint16(do)
goto p
ak:dq=1
*_u16(a,uint32(e)+4)=uint16(dq)
*_i64(a,uint32(e)+12)=0
goto p
al:bk=dw
goto am
an:bm=dz
goto ao
ap:dA=47
*_u16(a,uint32(b)+158)=uint16(dA)
dB=Fn35502(m,b+92,b+158,0,1)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
bn=c+132
bo=0
dD= *_i32(a,uint32(c)+140)
bp=int32(*_i16(a,uint32(c)+136))
if bp<bo{goto bi
}
bq=bp>>5
bj:dE=Fn35560(m,dB,bn,bo,bq)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
dG=47
*_u16(a,uint32(b)+158)=uint16(dG)
dH=Fn35502(m,e,b+158,0,1)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
br=0
dJ= *_i32(a,uint32(c)+140)
bs=int32(*_i16(a,uint32(c)+136))
if bs<br{goto bk
}
bt=bs>>5
bl:dK=Fn35560(m,dH,bn,br,bt)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
goto aq
bi:bq=dD
goto bj
bk:bt=dJ
goto bl
ar:am=2
*_u16(a,uint32(i)+136)=uint16(am)
*_u16(a,uint32(i)+72)=uint16(am)
*_u16(a,uint32(i)+8)=uint16(am)
an=26254004
*_i32(a,uint32(i)+132)=an
*_i32(a,uint32(i)+68)=an
*_i32(a,uint32(i)+4)=an
dN=Fn35527(m,i+4,b+92)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
dP=Fn35527(m,i+68,e)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
goto as
L:by=d1
goto M
I:bB=ea
goto J
}
func Fn35009(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var ag,a6,a7,a8,b,ah,a9,u,ai,p,P,aj,ba,v,bb,Q int32
var ak,R,al,j,q,w,S,am,an,T,U,bc,ao,V,bd,W int32
var ap,aq,ar,X,as,be,at,bf,Y,bg,bh,au,bi,d,bj,av int32
var aw,ax,bk,Z,ay,bl,az,aa,aA,bm,bn,aB,aC,aD,aE,aF int32
var aG,aH,aI,aJ,bo,x,y,z,A,B,C,D,E,F,bp,bq int32
var br,bs,bt,bu,r,aK,e,aL,c,aM,aN,ab,aO,aP,aQ,bv int32
var aR,aS,G,ac,aT,aU,aV,H,aW,aX,aY,ad,bw,k,s,I int32
var bx,by,bz,aZ,a0,a1,l,f,g,h,J,K,i,n,bA,bB int32
var ae,o,a2,bC,bD,a3,bE,bF,L,bG,N,t,O,bH,a4,bI int32
var a5,af,bJ,bK,bL,bM,bN int32
ag=0
a6=m.G0
a7=m.G4
if a6-a7<65536{goto n
}
a8=m.G0
b=a8-32
m.G0=b
ah=0
*_i32(a,uint32(b)+28)=ah
if l5==ah{goto a
}
a9= *_i32(a,uint32(l5))
if 0<a9{goto a
}
if l0==0{goto i
}
if l1==0{goto i
}
if l3!=0{goto o
}
i: *_i32(a,uint32(l5))=1
a:m.G0=b+32
return
n:base.Wasm_trap_unreachable()
for{}
o:u= *_i32(a,uint32(l3))
if uint32(l4)<uint32(u){goto b
}
if 2147483649<=uint32(l2){goto p
}
ai=l2+2147483647
q:p=l2-base.B2i32(ai==l2)
P= *_i32(a,uint32(l1))
if uint32(p)<uint32(P){goto b
}
if base.B2i32(l4-u<0)&base.B2i32(uint32(u)<uint32(l4))!=0{goto b
}
aj=p-P
if base.B2i32(uint32(aj)<2147483647)|base.B2i32(uint32(p)<=uint32(P))==0{goto b
}
if aj&1==0{goto r
}
b: *_i32(a,uint32(l5))=1
goto a
r:ba=int32(*_i8(a,uint32(l0)+65))
if 0<ba{goto s
}
t:bf=1
*_u8(a,uint32(b)+2)=uint8(bf)
*_i32(a,uint32(b)+4)=l0
Y= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+24)=Y
*_i32(a,uint32(b)+12)=l4
*_i32(a,uint32(b)+8)=u
*_i32(a,uint32(b)+20)=p
bg=28
*_u16(a,uint32(b))=uint16(bg)
bh= *_i32(a,uint32(l1))
*_i32(a,uint32(b)+16)=bh
au=0
bi=m.G0
d=bi-32
m.G0=d
bj= *_i32(a,uint32(l0)+24)
av= *_i32(a,uint32(bj)+20)
if Y!=0{goto u
}
ax=0
v:bk= *_i32(a,uint32(av)+24)
Z=ax
ay=bk
w:bl= *_i32(a,uint32(b)+16)
az= *_i32(a,uint32(b)+8)
aa=int32(*_i8(a,uint32(l0)+254))
if 0<=aa{goto x
}
bm=int32(*_u8(a,uint32(b)+2))
bn= *_i32(a,uint32(b)+12)
aB=0-aa
if aB!=0{goto y
}
z: *_i32(a,uint32(b)+12)=d-aa
aC=0
*_u8(a,uint32(b)+2)=uint8(aC)
*_u8(a,uint32(l0)+254)=uint8(aC)
*_i32(a,uint32(b)+8)=d
aD=Z
aE= -1
aF=bm
aG=bn
aH=az
A:aI=l0+68
aJ=l0+222
bo= *_i32(a,uint32(l5))
x=aD
y=aE
z=Y
A=bo
B=aF
C=bl
D=aH
E=az
F=aG
e:if 0<A{r=1
goto c
}
m.T0[ay].(func(*base.Module,int32,int32))(m,b,l5)
a=m.M
bp=m.ExcPending
if bp!=0{goto f
}
bq= *_i32(a,uint32(l5))
if 0<bq{r=1
goto c
}
br=int32(*_u8(a,uint32(b)+2))
if br==0{r=1
goto c
}
bs= *_i32(a,uint32(b)+8)
bt= *_i32(a,uint32(b)+12)
if bs!=bt{r=1
goto c
}
bu=int32(*_u8(a,uint32(l0)+36))
r=base.B2i32(bu!=0)
c:aK=x
e=y
aL=0
c=z
aM=B
aN=C
ab=D
aO=1
aP=E
aQ=F
B:if c==0{goto C
}
bv= *_i32(a,uint32(b)+16)
aR=bv-aN
aS=aR>>1
if 0<aS{goto D
}
ad=c
E:if e<0{k=ad
s=e
goto j
}
bw= *_i32(a,uint32(b)+8)
k=ad
s=bw+(e-aP)
j:I=int32(*_i8(a,uint32(l0)+254))
if I<0{goto F
}
G:l=aK
f=aM
g=ab
h=aQ
J=s
H:K= *_i32(a,uint32(b)+16)
i= *_i32(a,uint32(b)+8)
n= *_i32(a,uint32(l5))
if n<=0{goto I
}
if aO==0{goto k
}
if 19<uint32(n){goto k
}
if int32(1)<<(uint(n)%32)&793600!=0{goto J
}
k:if g==0{goto d
}
bF= *_i32(a,uint32(b)+12)
L=bF-i
if 0<L{goto K
}
L: *_i32(a,uint32(b)+12)=h
*_i32(a,uint32(b)+8)=g
*_u8(a,uint32(b)+2)=uint8(f)
d:m.G0=d+32
bM= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l3))=bM
bN= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l1))=bN
goto a
p:ai= -1
goto q
s:v=b+28
if v!=0{goto M
}
Q=0
N:ak= *_i32(a,uint32(l1))
R=int32(*_i8(a,uint32(l0)+65))
if 0<R{goto O
}
X=Q
as=ak
P: *_i32(a,uint32(l1))=as
be=0
*_u8(a,uint32(l0)+65)=uint8(be)
if X!=0{goto Q
}
R:at=0
S:if at!=0{goto a
}
goto t
M:bb= *_i32(a,uint32(v))
Q=bb
goto N
O:al=l0+116
j=Q
q=ak
w=al
S=ag
T:if p==q{goto U
}
bd=int32(*_u16(a,uint32(w)))
*_u16(a,uint32(q))=uint16(bd)
if j!=0{goto V
}
W=0
W:ap=2
aq=q+ap
ar=S-1
if 0-R!=ar{j=W
q=aq
w=w+ap
S=ar
goto T
}
X=W
as=aq
goto P
U:am=0
an=am
T=w
U=al
X:bc=int32(*_u16(a,uint32(T)))
*_u16(a,uint32(U))=uint16(bc)
ao=2
V=an+1
if V+(am-S)<R{an=V
T=T+ao
U=U+ao
goto X
}
*_i32(a,uint32(l1))=q
*_u8(a,uint32(l0)+65)=uint8(V)
if j!=0{goto Y
}
Z: *_i32(a,uint32(l5))=15
at=1
goto S
Y: *_i32(a,uint32(v))=j
goto Z
V: *_i32(a,uint32(j))= -1
W=j+4
goto W
Q: *_i32(a,uint32(v))=X
goto R
u:aw= *_i32(a,uint32(av)+28)
if aw!=0{Z=au
ay=aw
goto w
}
ax= -1
goto v
x:aA=0
aD=aA
aE=Z
aF=au
aG=ag
aH=aA
goto A
y:base.MemoryCopy(m,d,l0+222,aB)
goto z
f:return
C:k=0
s=e
goto j
D:if e<0{goto aa
}
G=e-aL
ab:if G==0{goto g
}
ac=c+aR<<1
if G<=0{goto ac
}
H=c
ad:aW= *_i32(a,uint32(H))
if 0<=aW{goto ae
}
af:aX=H+4
if uint32(aX)<uint32(ac){H=aX
goto ad
}
g:aY=c+aS<<2
*_i32(a,uint32(b)+24)=aY
ad=aY
goto E
aa:G= -1
goto ab
ac:aT=c+4
if uint32(aT)<uint32(ac){goto ag
}
aU=aT
ah:aV=(c^-1+aU)&-4+4
if aV==0{goto g
}
base.MemoryFill(m,c,int32(255),aV)
goto g
ag:aU=ac
goto ah
ae: *_i32(a,uint32(H))=aW+G
goto af
F:if ab!=0{*_i32(a,uint32(l5))=5
goto G
}
bx=int32(*_u8(a,uint32(b)+2))
by= *_i32(a,uint32(b)+12)
bz= *_i32(a,uint32(b)+8)
aZ=0-I
if aZ!=0{goto ai
}
aj: *_i32(a,uint32(b)+12)=d-I
a0=0
*_u8(a,uint32(b)+2)=uint8(a0)
*_u8(a,uint32(l0)+254)=uint8(a0)
*_i32(a,uint32(b)+8)=d
a1=s+I
l=s
f=bx
g=bz
h=by
J=a1|a1>>31
goto H
ai:base.MemoryCopy(m,d,aJ,aZ)
goto aj
h:bH=0
*_u8(a,uint32(l0)+36)=uint8(bH)
a4= *_i32(a,uint32(l0)+256)
if a4!=1{af=a4
goto l
}
bI= *_i32(a,uint32(l5))
if bI!=10{af=1
goto l
}
a5=0
*_i32(a,uint32(l0)+256)=a5
af=a5
l:bJ= *_i32(a,uint32(l0)+16)
bK= *_i32(a,uint32(l0)+4)
m.T0[bK].(func(*base.Module,int32,int32,int32,int32,int32,int32))(m,bJ,b,aI,O,af,l5)
a=m.M
bL=m.ExcPending
if bL!=0{goto f
}
*_i32(a,uint32(l0)+256)=1
aK=l
e=J
aL=O
c=k
aM=f
aN=K
ab=g
aO=0
aP=i
aQ=h
goto B
m:if t==0{O=t
goto h
}
base.MemoryCopy(m,aI,l0+37,t)
O=t
goto h
I:bA= *_i32(a,uint32(b)+12)
if uint32(i)<uint32(bA){x=l
y=J
z=k
A=n
B=f
C=K
D=g
E=i
F=h
goto e
}
if g!=0{goto ak
}
bB=int32(*_u8(a,uint32(b)+2))
if bB==0{goto d
}
ae=int32(*_i8(a,uint32(l0)+36))
if 0<ae{goto al
}
if r!=0{x=l
y=J
z=k
A=n
B=f
C=K
D=0
E=i
F=h
goto e
}
o=0
*_i32(a,uint32(l0)+48)=o
*_u8(a,uint32(l0)+65)=uint8(o)
*_u8(a,uint32(l0)+36)=uint8(o)
*_u8(a,uint32(l0)+254)=uint8(o)
*_u8(a,uint32(l0)+62)=uint8(o)
a2= *_i32(a,uint32(l0)+24)
bC= *_i32(a,uint32(a2)+24)
*_i32(a,uint32(l0)+44)=bC
bD= *_i32(a,uint32(a2)+20)
a3= *_i32(a,uint32(bD)+20)
if a3==o{goto d
}
m.T0[a3].(func(*base.Module,int32,int32))(m,l0,1)
a=m.M
bE=m.ExcPending
if bE!=0{goto f
}
goto d
ak: *_i32(a,uint32(b)+12)=h
*_i32(a,uint32(b)+8)=g
*_u8(a,uint32(b)+2)=uint8(f)
x=l
y=l
z=k
A=n
B=f
C=K
D=0
E=i
F=h
goto e
al: *_u8(a,uint32(l0)+62)=uint8(ae)
*_i32(a,uint32(l5))=11
t=ae
goto m
J:N=int32(*_i8(a,uint32(l0)+36))
*_u8(a,uint32(l0)+62)=uint8(N)
if N<=0{O=N
goto h
}
t=N
goto m
K:if L!=0{goto am
}
an:bG=0-L
*_u8(a,uint32(l0)+254)=uint8(bG)
goto L
am:base.MemoryCopy(m,aJ,i,L)
goto an
}
func Fn35469(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,al,am,an,b,ao,e,ap,E,aq,ar,c,as,at,au,av int32
var aw,ax,ay,az,aA,aB,aC,aD,aE,aF,aG,F,aH,aI,aJ,aK int32
var aL,aM,aN,G,H,I,aO,o,aP,aQ,aR,aS,aT,aU,f,aV int32
var aW,J,aX,i,aY,p,aZ,a0,a1,a2,a3,a4,K,a5,a6,a7 int32
var q,L,a8,N,O,a9,ba,bb,bc,bd,P,Q,R,be,bf,d int32
var bg,bh,j,bi,bj,S,bk,bl,bm,bn,T,bo,bp,U,r,g int32
var V,bq,br,bs,s,W,bt,bu,bv,t,X,bw,bx,by,u,h int32
var Y,bz,bA,bB,v,Z,bC,bD,bE,w,aa,bF,bG,bH,bI,ab int32
var bJ,bK,ac,bL,k,bM,l,ad,bN,ae,af,bO,bP,bQ,bR,ag int32
var x,ah,bS,bT,bU,bV,bW,bX,ai,bY,y,z,A,B,bZ,b0 int32
var b1,b2,b3,b4,aj,b5,b6,b7,ak,b8,b9,ca,cb,cc,cd,C int32
var D int64
_,_,_=bT,bV,b8
n=0
al=m.G0
am=m.G4
if al-am<65536{goto o
}
an=m.G0
b=an-32
m.G0=b
ao= *_i32(a,uint32(l1))
if 0<ao{C=n
goto f
}
if 20<=uint32(l0){goto p
}
e=l0*12
ap= *_i32(a,uint32(e)+uint32(_consts[89]))
if ap==2{goto g
}
E=e+28251812
aq=Fn35370(m,E)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if aq==0{goto g
}
if l0==0{goto q
}
c=Fn34278(m,152)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if c==0{goto r
}
D=0
*_i64(a,uint32(c)+24)=D
at=0
*_u8(a,uint32(c)+20)=uint8(at)
*_i64(a,uint32(c)+12)=4294967321
*_i64(a,uint32(c)+32)=D
*_i64(a,uint32(c)+40)=D
*_i64(a,uint32(c)+48)=4785074604081152
*_i32(a,uint32(c)+8)=c+52
*_i32(a,uint32(c)+4)=26253776
*_i32(a,uint32(c))=26253720
*_i64(a,uint32(b)+24)=0
*_i32(a,uint32(b)+20)=22903
*_i32(a,uint32(b)+16)=22904
*_i32(a,uint32(b)+12)=22905
*_i32(a,uint32(b)+8)=c
switch l0-1{case 0:goto s
case 1:goto t
default:aj=5
case 3:goto u
case 4:goto v
case 5:goto w
case 6:goto x
case 7:goto y
case 8:goto z
case 9:goto A
case 10:goto B
case 11,12,13:goto C
case 14:goto D
case 15:goto E
case 16,18:goto F
case 17:goto G
}
H: *_i32(a,uint32(l1))=aj
c:b5=Fn35414(m,c)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
Fn33742(m,b5)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
e:cb= *_i32(a,uint32(l1))
*_i32(a,uint32(e)+uint32(_consts[90]))=cb
Fn35371(m,E)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
h:cd= *_i32(a,uint32(e)+uint32(_consts[91]))
C=cd
f:m.G0=b+32
return C
o:base.Wasm_trap_unreachable()
for{}
p: *_i32(a,uint32(l1))=1
C=n
goto f
I:b8=Fn35449(m,c)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
*_i32(a,uint32(e)+uint32(_consts[91]))=c
Fn34999(m,16,22902)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
goto e
g:ak= *_i32(a,uint32(e)+uint32(_consts[90]))
if ak<=0{goto h
}
*_i32(a,uint32(l1))=ak
goto h
a:return 0
q: *_i32(a,uint32(l1))=5
goto e
r: *_i32(a,uint32(l1))=7
goto e
b:b3= *_i32(a,uint32(l1))
if 0<b3{goto c
}
b4=int32(*_u8(a,uint32(c)+20))
if b4&1==0{goto I
}
aj=7
goto H
G:ai=b+8
bY=m.G0
y=bY-16
m.G0=y
z=0
J:A=0
B=Fn35194(m,26081620,z,A,A,A,y+12)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
if 0<=B{goto K
}
i:m.G0=y+16
goto b
F:Fn35588(m,l0,b+8,l1)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
goto b
E:bT=Fn35407(m,c,12286)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
bV=Fn35407(m,c,12288)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
goto b
D:ab=Fn35465(m,l1)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
bK= *_i32(a,uint32(l1))
if 0<bK{goto c
}
ac=b+8
bL=m.G0
k=bL-16
m.G0=k
bM= *_i32(a,uint32(ab)+4)
l=0
ad=Fn35194(m,bM,l,l,l,l,k+12)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
if 0<=ad{goto L
}
M:m.G0=k+16
goto b
C:Fn35588(m,l0,b+8,l1)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
goto b
v:d=b+8
bg= *_i32(a,uint32(l1))
if 0<bg{goto j
}
Fn35848(m,25991040,0,22633,d)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
j= -160
N:bi= *_i32(a,uint32(d))
bj= *_i32(a,uint32(j)+uint32(_consts[92]))
S=bj&2097151
bk= *_i32(a,uint32(d)+8)
m.T0[bk].(func(*base.Module,int32,int32,int32))(m,bi,S,S+1)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
bm= *_i32(a,uint32(d))
bn= *_i32(a,uint32(j)+uint32(_consts[93]))
T=bn&2097151
bo= *_i32(a,uint32(d)+8)
m.T0[bo].(func(*base.Module,int32,int32,int32))(m,bm,T,T+1)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
U=j+8
if U!=0{j=U
goto N
}
r=0
g= -684
O:V=int32(*_u8(a,uint32(g)+uint32(_consts[94])))
if V!=r&255{goto P
}
s=r
Q:W=int32(*_u8(a,uint32(g)+uint32(_consts[95])))
if W!=s&255{goto R
}
t=s
S:X=g+2
if X!=0{r=t
g=X
goto O
}
if t&255!=0{goto T
}
U:u=0
h= -1032
V:Y=int32(*_u8(a,uint32(h)+uint32(_consts[96])))
if Y!=u&255{goto W
}
v=u
X:Z=int32(*_u8(a,uint32(h)+uint32(_consts[97])))
if Z!=v&255{goto Y
}
w=v
Z:aa=h+2
if aa!=0{u=w
h=aa
goto V
}
if w&255==0{goto j
}
bF= *_i32(a,uint32(d))
bG= *_i32(a,uint32(d)+4)
m.T0[bG].(func(*base.Module,int32,int32))(m,bF,69320)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
j:goto b
u:Fn34902(m,b+8,l1)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
goto b
B:f=Fn34499(m,l1)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
aW= *_i32(a,uint32(l1))
if 0<aW{goto c
}
J=b+8
aX=m.G0
i=aX-16
m.G0=i
aY= *_i32(a,uint32(l1))
if 0<aY{goto d
}
p=f+44
aZ= *_i32(a,uint32(p))
if aZ==2{goto k
}
a0=Fn35370(m,p)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if a0==0{goto k
}
Fn34556(m,f,l1)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
a3= *_i32(a,uint32(l1))
*_i32(a,uint32(f)+48)=a3
Fn35371(m,p)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
aa:a5= *_i32(a,uint32(l1))
if 0<a5{goto d
}
a6= *_i32(a,uint32(f)+52)
a7= *_i32(a,uint32(a6)+4)
q=0
L=Fn35194(m,a7,q,q,q,22429,i+12)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if L<0{goto d
}
N=0
O=L
ab:a9= *_i32(a,uint32(J))
ba= *_i32(a,uint32(J)+4)
m.T0[ba].(func(*base.Module,int32,int32))(m,a9,N)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
bc= *_i32(a,uint32(f)+52)
bd= *_i32(a,uint32(bc)+4)
P=O+1
Q=0
R=Fn35194(m,bd,P,Q,Q,22429,i+12)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if 0<=R{N=P
O=R
goto ab
}
d:m.G0=i+16
goto b
A:aR=Fn34340(m,l1)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
aT= *_i32(a,uint32(l1))
if 0<aT{goto c
}
Fn34555(m,aR,b+8)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto b
z:F=0
aH= *_i32(a,uint32(l1))
if F<aH{o=F
goto l
}
aI= *(*int32)(unsafe.Add(a,_consts[98]))
if aI==2{goto m
}
aJ=Fn35370(m,28249756)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if aJ==0{goto m
}
Fn34333(m,9113263,l1)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM= *_i32(a,uint32(l1))
*(*int32)(unsafe.Add(a,_consts[99]))=aM
Fn35371(m,28249756)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
n:H=0
I= *(*int32)(unsafe.Add(a,_consts[100]))
if I==H{o=H
goto l
}
aO= *_i32(a,uint32(I))
o=aO
l:aP= *_i32(a,uint32(l1))
if 0<aP{goto c
}
Fn34555(m,o,b+8)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto b
y:aD=Fn34499(m,l1)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
aF= *_i32(a,uint32(l1))
if 0<aF{goto c
}
Fn34555(m,aD,b+8)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto b
x:ay=Fn34499(m,l1)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA= *_i32(a,uint32(l1))
if aA<=0{goto ac
}
ad:Fn34902(m,b+8,l1)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto b
w:Fn34935(m,b+8,l1)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
Fn34936(m,b+8,l1)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto b
t:Fn34936(m,b+8,l1)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto b
s:Fn34935(m,b+8,l1)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto b
ac:Fn34555(m,ay,b+8)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto ad
m:G= *(*int32)(unsafe.Add(a,_consts[99]))
if G<=0{goto n
}
*_i32(a,uint32(l1))=G
goto n
k:K= *_i32(a,uint32(f)+48)
if K<=0{goto aa
}
*_i32(a,uint32(l1))=K
goto d
P:bq= *_i32(a,uint32(d))
br= *_i32(a,uint32(d)+4)
m.T0[br].(func(*base.Module,int32,int32))(m,bq,g+2252)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
s=V
goto Q
R:bt= *_i32(a,uint32(d))
bu= *_i32(a,uint32(d)+4)
m.T0[bu].(func(*base.Module,int32,int32))(m,bt,g+2253)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
t=W
goto S
T:bw= *_i32(a,uint32(d))
bx= *_i32(a,uint32(d)+4)
m.T0[bx].(func(*base.Module,int32,int32))(m,bw,2252)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
goto U
W:bz= *_i32(a,uint32(d))
bA= *_i32(a,uint32(d)+4)
m.T0[bA].(func(*base.Module,int32,int32))(m,bz,h+69320)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
v=Y
goto X
Y:bC= *_i32(a,uint32(d))
bD= *_i32(a,uint32(d)+4)
m.T0[bD].(func(*base.Module,int32,int32))(m,bC,h+69321)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
w=Z
goto Z
L:ae=ad
af=n
ae:bO= *_i32(a,uint32(ac))
bP= *_i32(a,uint32(ac)+4)
m.T0[bP].(func(*base.Module,int32,int32))(m,bO,af)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
bR= *_i32(a,uint32(ab)+4)
ag=ae+1
x=0
ah=Fn35194(m,bR,ag,x,x,x,k+12)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
if 0<=ah{ae=ah
af=ag
goto ae
}
goto M
K:b0= *_i32(a,uint32(ai))
b1= *_i32(a,uint32(ai)+4)
m.T0[b1].(func(*base.Module,int32,int32))(m,b0,z<<4)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
if uint32(B)<69631{z=B+1
goto J
}
goto i
goto i
}
func Fn35739(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var B,a1,a2,a3,i,a4,ap,P,X,aq,Y,ar,as,q,j,a5 int32
var a6,Z,a7,at,d,au,C,av,D,aw,E,F,f,k,b,l int32
var w,n,a8,ax,a9,ba,bb,G,bc,bd,ay,be,bf,bg,Q,bh int32
var az,bi,aA,bj,bk,bl,H,bm,I,x,aB,J,K,aC,L,bn int32
var aa,aD,R,r,S,ab,s,ac,bo,bp,g,bq,t,ad,T,aE int32
var aF,ae,aG,af,br,ag,U,ah,z,aH,ai,aj,bs,aI,o,u int32
var aJ,N,aK,aL,h,bt,aM,bu,bv,bw,V,bx,by,ak,aN,p int32
var aO,bz,aP,aQ,bA,aR,y,bB,aS,aT,e,c,aU,bC,bD,W int32
var aV,O,bE,al,aW,aX,aY,am,aZ,v,an,bF,bG,a0,A int32
var ao int64
B=0
a1=m.G0
a2=m.G4
if a1-a2<65536{goto y
}
a3=m.G0
i=a3-32
m.G0=i
a4= *_i32(a,uint32(l8))
if 0<a4{A=B
goto d
}
ap=1536
if l1&ap==ap{goto z
}
ao=0
*_i64(a,uint32(i)+16)=ao
*_i64(a,uint32(i)+24)=ao
*_i64(a,uint32(i)+8)=ao
*_i32(a,uint32(i)+4)=l5
*_i32(a,uint32(i)+16)=l6
P=l1&16384
X=B
aq=40
Y=B
ar=B
A:if X<l6{goto B
}
an=Y
C:bF= *_i32(a,uint32(l8))
if 0<bF{goto e
}
if l4<an{goto D
}
if l7==0{goto e
}
bG= *_i32(a,uint32(l8))
if 0<bG{goto e
}
a0= *_i32(a,uint32(l7)+20)
if a0<=0{goto e
}
*_i32(a,uint32(l8))=a0
e:A=an
d:m.G0=i+32
return A
y:base.Wasm_trap_unreachable()
for{}
z: *_i32(a,uint32(l8))=1
A=B
goto d
B:as=aq
q=Y
j=X
E:a5= *_i32(a,uint32(l2))
a6= *_i32(a,uint32(a5+as))
Z=m.T0[a6].(func(*base.Module,int32)int32)(m,l2)
a=m.M
a7=m.ExcPending
if a7!=0{goto b
}
if Z<l6{goto F
}
at=l6
G:if Z== -1{goto H
}
d=at
I:if d<=j{goto J
}
au=1
C=j+au
av=l5+j<<(uint(au)%32)
D=int32(*_u16(a,uint32(av)))
if D&64512!=55296{E=C
F=D
goto j
}
if C==d{E=C
F=D
goto j
}
aw=int32(*_u16(a,uint32(l5+C<<1)))
if aw&64512!=56320{E=C
F=D
goto j
}
E=j+2
F=D<<10+aw-56613888
j:if l1&512!=0{goto K
}
k=E
l=F
n=j
f=k
b=l
w=n
f:if l1&1024!=0{goto L
}
if uint32(b)<=55295{goto M
}
if uint32(b)<=65535{goto N
}
if 1114111<uint32(b){Q=4756
goto k
}
bf=int32(*_u16(a,uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[101])))
bg=int32(*_u16(a,uint32(int32(uint32(b)>>4)&126+bf<<1)+uint32(_consts[102])))
Q=b&31+bg<<2
k:bh=int32(*_u16(a,uint32(Q<<1)+uint32(_consts[102])))
az=bh&31
if int32(1)<<(uint(az)%32)&251792942!=0{I=f
x=w
goto l
}
if az!=4{goto o
}
if uint32(b)<=55295{goto O
}
if uint32(b)<=65535{goto P
}
if 1114111<uint32(b){H=3596
goto g
}
if 919551<uint32(b){H=13540
goto g
}
bk=int32(*_u16(a,uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[103])))
bl=int32(*_u16(a,uint32(int32(uint32(b)>>4)&126+bk<<1)+uint32(_consts[104])))
H=b&31+bl<<2
g:bm=int32(*_u16(a,uint32(H<<1)+uint32(_consts[104])))
if bm&3!=0{I=f
x=w
goto l
}
o:if f!=d{goto Q
}
I=d
x=d
l:if j<x{goto R
}
r=I
S=q
ab=b
s=x
p:if r<=s{goto S
}
*_i32(a,uint32(i)+20)=s
*_i32(a,uint32(i)+24)=r
ac=Fn34912(m,ab,23035,i+4,i,l0)
a=m.M
bo=m.ExcPending
if bo!=0{goto b
}
bp= *_i32(a,uint32(i))
g=Fn35741(m,l3,S,l4,ac,bp,r-s,l1,l7)
a=m.M
bq=m.ExcPending
if bq!=0{goto b
}
if g<0{goto q
}
if l0!=5{e=r
c=g
goto a
}
t=s+1
if d<=t{e=r
c=g
goto a
}
ad=ac>>31^ac
if base.B2i32(ad!=205)&base.B2i32(ad!=73)!=0{e=r
c=g
goto a
}
T=s+2
aE=1
aF=l5+t<<(uint(aE)%32)
ae=int32(*_u16(a,uint32(aF)))
aG=0
if ad!=73{goto T
}
if ae&65535!=769{goto U
}
if T==d{goto V
}
af=1
br=int32(*_u16(a,uint32(l5+T<<(uint(af)%32))))
ag=af
U=af
ah=br
z=s+3
r:aH=ah&65535
if aH!=106{goto W
}
ai=U
aj=aE
X:if ag!=0{goto Y
}
o=z
u=ai
aJ=1
Z:if d<=o{goto s
}
N=int32(*_u16(a,uint32(l5+o<<1)))
if N&64512!=55296{h=N
goto m
}
aK=o+1
if aK==d{h=N
goto m
}
aL=int32(*_u16(a,uint32(l5+aK<<1)))
if aL&64512!=56320{h=N
goto m
}
h=N<<10+aL-56613888
m:if uint32(h)<=55295{goto aa
}
if uint32(h)<=65535{goto ab
}
if 1114111<uint32(h){V=4756
goto n
}
bv=int32(*_u16(a,uint32(int32(uint32(h)>>10)&4194302)+uint32(_consts[101])))
bw=int32(*_u16(a,uint32(int32(uint32(h)>>4)&126+bv<<1)+uint32(_consts[102])))
V=h&31+bw<<2
n:bx=int32(*_u16(a,uint32(V<<1)+uint32(_consts[102])))
if int32(1)<<(uint(bx&31)%32)&448==0{goto s
}
e=t
c=g
a:if d<=e{v=c
goto c
}
if l1&256==0{goto ac
}
O=d-e
if l7!=0{goto ad
}
ae:if P==0{goto af
}
if 0<=c{v=c
goto c
}
q: *_i32(a,uint32(l8))=8
A=0
goto d
ag:an=v
goto C
c:if d<l6{as=52
q=v
j=d
goto E
}
goto ag
t:if d<=j{X=aZ
aq=52
Y=aY
ar=am
goto A
}
A=am
goto d
b:return 0
F:at=Z
goto G
H:d=l6
goto I
J:aY=q
am=ar
aZ=d
goto t
K:r=E
S=q
ab=F
s=j
goto p
R:L=x-j
if l7!=0{goto ah
}
ai:if P!=0{goto aj
}
if uint32(q^2147483647)<uint32(L){goto ak
}
aa=L+q
if l4<aa{R=aa
goto u
}
if L<=0{goto v
}
aD=L<<1
if aD==0{goto v
}
base.MemoryCopy(m,l3+q<<1,av,aD)
v:R=aa
u:if 0<=R{r=I
S=R
ab=b
s=x
goto p
}
ak: *_i32(a,uint32(l8))=8
A=0
goto d
Q:aB=1
J=f+aB
K=int32(*_u16(a,uint32(l5+f<<(uint(aB)%32))))
if K&64512!=55296{k=J
l=K
n=f
f=k
b=l
w=n
goto f
}
if J==d{k=J
l=K
n=f
f=k
b=l
w=n
goto f
}
aC=int32(*_u16(a,uint32(l5+J<<1)))
if aC&64512!=56320{k=J
l=K
n=f
f=k
b=l
w=n
goto f
}
k=f+2
l=K<<10+aC-56613888
n=f
f=k
b=l
w=n
goto f
L:if uint32(b)<=55295{goto al
}
if uint32(b)<=65535{goto am
}
if 1114111<uint32(b){G=3596
goto h
}
if 919551<uint32(b){G=13540
goto h
}
ba=int32(*_u16(a,uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[103])))
bb=int32(*_u16(a,uint32(int32(uint32(b)>>4)&126+ba<<1)+uint32(_consts[104])))
G=b&31+bb<<2
h:bc=int32(*_u16(a,uint32(G<<1)+uint32(_consts[104])))
if bc&3==0{goto o
}
I=f
x=w
goto l
al:a8=int32(*_u16(a,uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[104])))
G=b&31+a8<<2
goto h
am:if uint32(b)<56320{goto an
}
ax=0
ao:a9=int32(*_u16(a,uint32(int32(uint32(b)>>4)&268435454+ax)+uint32(_consts[104])))
G=b&31+a9<<2
goto h
an:ax=640
goto ao
M:bd=int32(*_u16(a,uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[102])))
Q=b&31+bd<<2
goto k
N:if uint32(b)<56320{goto ap
}
ay=0
aq:be=int32(*_u16(a,uint32(int32(uint32(b)>>4)&268435454+ay)+uint32(_consts[102])))
Q=b&31+be<<2
goto k
ap:ay=640
goto aq
O:bi=int32(*_u16(a,uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[104])))
H=b&31+bi<<2
goto g
P:if uint32(b)<56320{goto ar
}
aA=0
as:bj=int32(*_u16(a,uint32(int32(uint32(b)>>4)&268435454+aA)+uint32(_consts[104])))
H=b&31+bj<<2
goto g
ar:aA=640
goto as
ah:Fn34292(m,l7,L)
a=m.M
bn=m.ExcPending
if bn!=0{goto b
}
goto ai
aj:R=q
goto u
S:v=S
goto c
at:if aV<=0{v=W
goto c
}
aY=W
am=W
aZ=j
goto t
T:ag=1
U=aG
ah=ae
z=T
goto r
U:ag=0
U=aG
ah=ae
z=T
goto r
V:e=t
c=g
goto a
W:if aH==74{ai=U+1
aj=0
goto X
}
e=t
c=g
goto a
Y:if z==d{goto au
}
bs=int32(*_u16(a,uint32(l5+z<<1)))
if bs!=769{goto av
}
aI=base.B2i32(aj==0)
o=z+1
u=ai+aI
aJ=aI
goto Z
au:e=t
c=g
goto a
av:e=t
c=g
goto a
s:if u==0{goto aw
}
if l7!=0{goto ax
}
ay:if P!=0{goto az
}
if uint32(g^2147483647)<uint32(u){p= -1
goto i
}
ak=g+u
if l4<ak{p=ak
goto i
}
if u<=0{goto w
}
aN=u<<1
if aN==0{goto w
}
base.MemoryCopy(m,l3+g<<1,aF,aN)
w:p=ak
i:aO=u+t
if aj==0{goto aA
}
if p<l4{goto aB
}
if p==2147483647{aP= -1
goto aC
}
aD:aP=p+1
aC:if l7!=0{goto aE
}
aF:aR=aO+1
y=aP
aG:if aJ!=0{goto aH
}
if l7!=0{goto aI
}
aJ:if P!=0{goto aK
}
if y==2147483647{e=o
c= -1
goto a
}
aS=y+1
if l4<=y{e=o
c=aS
goto a
}
aT=1
base.MemoryCopy(m,l3+y<<(uint(aT)%32),l5+aR<<(uint(aT)%32),int32(2))
e=o
c=aS
goto a
aa:bt=int32(*_u16(a,uint32(int32(uint32(h)>>4)&268435454)+uint32(_consts[102])))
V=h&31+bt<<2
goto n
ab:if uint32(h)<56320{goto aL
}
aM=0
aM:bu=int32(*_u16(a,uint32(int32(uint32(h)>>4)&268435454+aM)+uint32(_consts[102])))
V=h&31+bu<<2
goto n
aL:aM=640
goto aM
aw:p=g
goto i
ax:Fn34292(m,l7,u)
a=m.M
by=m.ExcPending
if by!=0{goto b
}
goto ay
az:p=g
goto i
aA:aR=aO
y=p
goto aG
aB:bz=74
*_u16(a,uint32(l3+p<<1))=uint16(bz)
goto aD
aE:aQ=1
Fn34293(m,l7,aQ,aQ)
a=m.M
bA=m.ExcPending
if bA!=0{goto b
}
goto aF
aH:e=o
c=y
goto a
aI:Fn34292(m,l7,1)
a=m.M
bB=m.ExcPending
if bB!=0{goto b
}
goto aJ
aK:e=o
c=y
goto a
ac:if l3!=0{goto aN
}
aU=0
aO:bC=Fn35742(m,l0,l1,aU,l4-c,l5,i+4,e,d,l7,l8)
a=m.M
bD=m.ExcPending
if bD!=0{goto b
}
W=bC+c
aV= *_i32(a,uint32(l8))
if aV!=15{goto at
}
*_i32(a,uint32(l8))=0
v=W
goto c
aN:aU=l3+c<<1
goto aO
ad:Fn34292(m,l7,O)
a=m.M
bE=m.ExcPending
if bE!=0{goto b
}
goto ae
af:if uint32(c^2147483647)<uint32(O){goto q
}
al=O+c
if l4<al{goto aP
}
aW=1
if O<=0{goto x
}
aX=O<<1
if aX==0{goto x
}
base.MemoryCopy(m,l3+c<<(uint(aW)%32),l5+e<<(uint(aW)%32),aX)
x:v=al
goto c
aP:v=al
goto c
D: *_i32(a,uint32(l8))=15
goto e
}
func Fn36971(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,B,bj,C,D,bk,E,F,bl,G,H,bm,I,J,bn,K int32
var L,bo,N,O,bp,P,Q,bq,R,S,br,T,U,bs,V,W int32
var bt,X,Y,bu,Z,aa,bv,ab,ac,bw,ad,ae,bx,af,ag,by int32
var ah,ai,bz,bA,aj,e,ak,bB,al,am,bC,f,g,h,i,j int32
var k,l,n,bD,bE,bF,bG,bH,bI,bJ,bK,bL,bM,bN,bO,bP int32
var bQ,bR,bS,bT,bU,o,bV,bW,p,q,r,s,t,u,v,w int32
var c,x,y,z,A,bX,bY,bZ,b0,b1,b2,b3,b4,b5,an,ao int32
var ap,aq,ar,as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE int32
var aF,aG,aH,aI,aJ,aK,aL,aM,b6,aN,aO,aP,aQ,b,aR,aS int32
var aT,aU,aV,aW,aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8 int32
var a9,ba,bb,bc,bd,be,bf,bg,bh,bi int32
d=40
B=l1+d
bj= *_i32(a,uint32(B))
C=4
D=l1+C
bk= *_i32(a,uint32(D))
E=44
F=l1+E
bl= *_i32(a,uint32(F))
G=8
H=l1+G
bm= *_i32(a,uint32(H))
I=48
J=l1+I
bn= *_i32(a,uint32(J))
K=12
L=l1+K
bo= *_i32(a,uint32(L))
N=52
O=l1+N
bp= *_i32(a,uint32(O))
P=16
Q=l1+P
bq= *_i32(a,uint32(Q))
R=56
S=l1+R
br= *_i32(a,uint32(S))
T=20
U=l1+T
bs= *_i32(a,uint32(U))
V=60
W=l1+V
bt= *_i32(a,uint32(W))
X=24
Y=l1+X
bu= *_i32(a,uint32(Y))
Z= -64
aa=l1-Z
bv= *_i32(a,uint32(aa))
ab=28
ac=l1+ab
bw= *_i32(a,uint32(ac))
ad=68
ae=l1+ad
bx= *_i32(a,uint32(ae))
af=32
ag=l1+af
by= *_i32(a,uint32(ag))
ah=72
ai=l1+ah
bz= *_i32(a,uint32(ai))
bA= *_i32(a,uint32(l1))
aj=36
e=l0+aj
ak=l1+aj
bB= *_i32(a,uint32(ak))
al=76
am=l1+al
bC= *_i32(a,uint32(am))
*_i32(a,uint32(e))=bB+bC
f=l0+af
*_i32(a,uint32(f))=by+bz
g=l0+ab
*_i32(a,uint32(g))=bw+bx
h=l0+X
*_i32(a,uint32(h))=bu+bv
i=l0+T
*_i32(a,uint32(i))=bs+bt
j=l0+P
*_i32(a,uint32(j))=bq+br
k=l0+K
*_i32(a,uint32(k))=bo+bp
l=l0+G
*_i32(a,uint32(l))=bm+bn
n=l0+C
*_i32(a,uint32(n))=bk+bl
*_i32(a,uint32(l0))=bj+bA
bD= *_i32(a,uint32(B))
bE= *_i32(a,uint32(D))
bF= *_i32(a,uint32(F))
bG= *_i32(a,uint32(H))
bH= *_i32(a,uint32(J))
bI= *_i32(a,uint32(L))
bJ= *_i32(a,uint32(O))
bK= *_i32(a,uint32(Q))
bL= *_i32(a,uint32(S))
bM= *_i32(a,uint32(U))
bN= *_i32(a,uint32(W))
bO= *_i32(a,uint32(Y))
bP= *_i32(a,uint32(aa))
bQ= *_i32(a,uint32(ac))
bR= *_i32(a,uint32(ae))
bS= *_i32(a,uint32(ag))
bT= *_i32(a,uint32(ai))
bU= *_i32(a,uint32(l1))
o=l0+al
bV= *_i32(a,uint32(am))
bW= *_i32(a,uint32(ak))
*_i32(a,uint32(o))=bV-bW
p=l0+ah
*_i32(a,uint32(p))=bT-bS
q=l0+ad
*_i32(a,uint32(q))=bR-bQ
r=l0-Z
*_i32(a,uint32(r))=bP-bO
s=l0+V
*_i32(a,uint32(s))=bN-bM
t=l0+R
*_i32(a,uint32(t))=bL-bK
u=l0+N
*_i32(a,uint32(u))=bJ-bI
v=l0+I
*_i32(a,uint32(v))=bH-bG
w=l0+E
*_i32(a,uint32(w))=bF-bE
c=l0+d
*_i32(a,uint32(c))=bD-bU
x=80
y=l0+x
Fn36970(m,y,l0,l2)
a=m.M
Fn36970(m,c,c,l2+d)
a=m.M
z=120
A=l0+z
Fn36970(m,A,l2+z,l1+z)
a=m.M
Fn36970(m,l0,l1+x,l2+x)
a=m.M
bX= *_i32(a,uint32(n))
bY= *_i32(a,uint32(l))
bZ= *_i32(a,uint32(k))
b0= *_i32(a,uint32(j))
b1= *_i32(a,uint32(i))
b2= *_i32(a,uint32(h))
b3= *_i32(a,uint32(g))
b4= *_i32(a,uint32(f))
b5= *_i32(a,uint32(e))
an= *_i32(a,uint32(c))
ao= *_i32(a,uint32(y))
ap= *_i32(a,uint32(w))
aq=l0+84
ar= *_i32(a,uint32(aq))
as= *_i32(a,uint32(v))
at=l0+88
au= *_i32(a,uint32(at))
av= *_i32(a,uint32(u))
aw=l0+92
ax= *_i32(a,uint32(aw))
ay= *_i32(a,uint32(t))
az=l0+96
aA= *_i32(a,uint32(az))
aB= *_i32(a,uint32(s))
aC=l0+100
aD= *_i32(a,uint32(aC))
aE= *_i32(a,uint32(r))
aF=l0+104
aG= *_i32(a,uint32(aF))
aH= *_i32(a,uint32(q))
aI=l0+108
aJ= *_i32(a,uint32(aI))
aK= *_i32(a,uint32(p))
aL=l0+112
aM= *_i32(a,uint32(aL))
b6= *_i32(a,uint32(l0))
aN= *_i32(a,uint32(o))
aO=l0+116
aP= *_i32(a,uint32(aO))
*_i32(a,uint32(o))=aN+aP
*_i32(a,uint32(p))=aK+aM
*_i32(a,uint32(q))=aH+aJ
*_i32(a,uint32(r))=aE+aG
*_i32(a,uint32(s))=aB+aD
*_i32(a,uint32(t))=ay+aA
*_i32(a,uint32(u))=av+ax
*_i32(a,uint32(v))=as+au
*_i32(a,uint32(w))=ap+ar
*_i32(a,uint32(c))=an+ao
*_i32(a,uint32(e))=aP-aN
*_i32(a,uint32(f))=aM-aK
*_i32(a,uint32(g))=aJ-aH
*_i32(a,uint32(h))=aG-aE
*_i32(a,uint32(i))=aD-aB
*_i32(a,uint32(j))=aA-ay
*_i32(a,uint32(k))=ax-av
*_i32(a,uint32(l))=au-as
*_i32(a,uint32(n))=ar-ap
*_i32(a,uint32(l0))=ao-an
aQ=l0+156
b=1
aR=b5<<(uint(b)%32)
aS= *_i32(a,uint32(aQ))
*_i32(a,uint32(aQ))=aR-aS
aT=l0+152
aU=b4<<(uint(b)%32)
aV= *_i32(a,uint32(aT))
*_i32(a,uint32(aT))=aU-aV
aW=l0+148
aX=b3<<(uint(b)%32)
aY= *_i32(a,uint32(aW))
*_i32(a,uint32(aW))=aX-aY
aZ=l0+144
a0=b2<<(uint(b)%32)
a1= *_i32(a,uint32(aZ))
*_i32(a,uint32(aZ))=a0-a1
a2=l0+140
a3=b1<<(uint(b)%32)
a4= *_i32(a,uint32(a2))
*_i32(a,uint32(a2))=a3-a4
a5=l0+136
a6=b0<<(uint(b)%32)
a7= *_i32(a,uint32(a5))
*_i32(a,uint32(a5))=a6-a7
a8=l0+132
a9=bZ<<(uint(b)%32)
ba= *_i32(a,uint32(a8))
*_i32(a,uint32(a8))=a9-ba
bb=l0+128
bc=bY<<(uint(b)%32)
bd= *_i32(a,uint32(bb))
*_i32(a,uint32(bb))=bc-bd
be=l0+124
bf=bX<<(uint(b)%32)
bg= *_i32(a,uint32(be))
*_i32(a,uint32(be))=bf-bg
bh=b6<<(uint(b)%32)
bi= *_i32(a,uint32(A))
*_i32(a,uint32(A))=bh-bi
*_i32(a,uint32(aL))=aV+aU
*_i32(a,uint32(aI))=aX+aY
*_i32(a,uint32(aF))=a1+a0
*_i32(a,uint32(aC))=a4+a3
*_i32(a,uint32(az))=a7+a6
*_i32(a,uint32(aw))=ba+a9
*_i32(a,uint32(at))=bd+bc
*_i32(a,uint32(aq))=bg+bf
*_i32(a,uint32(y))=bh+bi
*_i32(a,uint32(aO))=aS+aR
return
}
func Fn36977(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,B,bj,C,D,bk,E,F,bl,G,H,bm,I,J,bn,K int32
var L,bo,N,O,bp,P,Q,bq,R,S,br,T,U,bs,V,W int32
var bt,X,Y,bu,Z,aa,bv,ab,ac,bw,ad,ae,bx,af,ag,by int32
var ah,ai,bz,bA,aj,e,ak,bB,al,am,bC,f,g,h,i,j int32
var k,l,n,bD,bE,bF,bG,bH,bI,bJ,bK,bL,bM,bN,bO,bP int32
var bQ,bR,bS,bT,bU,o,bV,bW,p,q,r,s,t,u,v,w int32
var c,x,y,z,A,bX,bY,bZ,b0,b1,b2,b3,b4,b5,an,ao int32
var ap,aq,ar,as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE int32
var aF,aG,aH,aI,aJ,aK,aL,aM,b6,aN,aO,aP,aQ,aR,b,aS int32
var aT,aU,aV,aW,aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8 int32
var a9,ba,bb,bc,bd,be,bf,bg,bh,bi int32
d=40
B=l1+d
bj= *_i32(a,uint32(B))
C=4
D=l1+C
bk= *_i32(a,uint32(D))
E=44
F=l1+E
bl= *_i32(a,uint32(F))
G=8
H=l1+G
bm= *_i32(a,uint32(H))
I=48
J=l1+I
bn= *_i32(a,uint32(J))
K=12
L=l1+K
bo= *_i32(a,uint32(L))
N=52
O=l1+N
bp= *_i32(a,uint32(O))
P=16
Q=l1+P
bq= *_i32(a,uint32(Q))
R=56
S=l1+R
br= *_i32(a,uint32(S))
T=20
U=l1+T
bs= *_i32(a,uint32(U))
V=60
W=l1+V
bt= *_i32(a,uint32(W))
X=24
Y=l1+X
bu= *_i32(a,uint32(Y))
Z= -64
aa=l1-Z
bv= *_i32(a,uint32(aa))
ab=28
ac=l1+ab
bw= *_i32(a,uint32(ac))
ad=68
ae=l1+ad
bx= *_i32(a,uint32(ae))
af=32
ag=l1+af
by= *_i32(a,uint32(ag))
ah=72
ai=l1+ah
bz= *_i32(a,uint32(ai))
bA= *_i32(a,uint32(l1))
aj=36
e=l0+aj
ak=l1+aj
bB= *_i32(a,uint32(ak))
al=76
am=l1+al
bC= *_i32(a,uint32(am))
*_i32(a,uint32(e))=bB+bC
f=l0+af
*_i32(a,uint32(f))=by+bz
g=l0+ab
*_i32(a,uint32(g))=bw+bx
h=l0+X
*_i32(a,uint32(h))=bu+bv
i=l0+T
*_i32(a,uint32(i))=bs+bt
j=l0+P
*_i32(a,uint32(j))=bq+br
k=l0+K
*_i32(a,uint32(k))=bo+bp
l=l0+G
*_i32(a,uint32(l))=bm+bn
n=l0+C
*_i32(a,uint32(n))=bk+bl
*_i32(a,uint32(l0))=bj+bA
bD= *_i32(a,uint32(B))
bE= *_i32(a,uint32(D))
bF= *_i32(a,uint32(F))
bG= *_i32(a,uint32(H))
bH= *_i32(a,uint32(J))
bI= *_i32(a,uint32(L))
bJ= *_i32(a,uint32(O))
bK= *_i32(a,uint32(Q))
bL= *_i32(a,uint32(S))
bM= *_i32(a,uint32(U))
bN= *_i32(a,uint32(W))
bO= *_i32(a,uint32(Y))
bP= *_i32(a,uint32(aa))
bQ= *_i32(a,uint32(ac))
bR= *_i32(a,uint32(ae))
bS= *_i32(a,uint32(ag))
bT= *_i32(a,uint32(ai))
bU= *_i32(a,uint32(l1))
o=l0+al
bV= *_i32(a,uint32(am))
bW= *_i32(a,uint32(ak))
*_i32(a,uint32(o))=bV-bW
p=l0+ah
*_i32(a,uint32(p))=bT-bS
q=l0+ad
*_i32(a,uint32(q))=bR-bQ
r=l0-Z
*_i32(a,uint32(r))=bP-bO
s=l0+V
*_i32(a,uint32(s))=bN-bM
t=l0+R
*_i32(a,uint32(t))=bL-bK
u=l0+N
*_i32(a,uint32(u))=bJ-bI
v=l0+I
*_i32(a,uint32(v))=bH-bG
w=l0+E
*_i32(a,uint32(w))=bF-bE
c=l0+d
*_i32(a,uint32(c))=bD-bU
x=80
y=l0+x
Fn36970(m,y,l0,l2+d)
a=m.M
Fn36970(m,c,c,l2)
a=m.M
z=120
A=l0+z
Fn36970(m,A,l2+z,l1+z)
a=m.M
Fn36970(m,l0,l1+x,l2+x)
a=m.M
bX= *_i32(a,uint32(n))
bY= *_i32(a,uint32(l))
bZ= *_i32(a,uint32(k))
b0= *_i32(a,uint32(j))
b1= *_i32(a,uint32(i))
b2= *_i32(a,uint32(h))
b3= *_i32(a,uint32(g))
b4= *_i32(a,uint32(f))
b5= *_i32(a,uint32(e))
an= *_i32(a,uint32(c))
ao= *_i32(a,uint32(y))
ap= *_i32(a,uint32(w))
aq=l0+84
ar= *_i32(a,uint32(aq))
as= *_i32(a,uint32(v))
at=l0+88
au= *_i32(a,uint32(at))
av= *_i32(a,uint32(u))
aw=l0+92
ax= *_i32(a,uint32(aw))
ay= *_i32(a,uint32(t))
az=l0+96
aA= *_i32(a,uint32(az))
aB= *_i32(a,uint32(s))
aC=l0+100
aD= *_i32(a,uint32(aC))
aE= *_i32(a,uint32(r))
aF=l0+104
aG= *_i32(a,uint32(aF))
aH= *_i32(a,uint32(q))
aI=l0+108
aJ= *_i32(a,uint32(aI))
aK= *_i32(a,uint32(p))
aL=l0+112
aM= *_i32(a,uint32(aL))
b6= *_i32(a,uint32(l0))
aN= *_i32(a,uint32(o))
aO=l0+116
aP= *_i32(a,uint32(aO))
*_i32(a,uint32(o))=aN+aP
*_i32(a,uint32(p))=aK+aM
*_i32(a,uint32(q))=aH+aJ
*_i32(a,uint32(r))=aE+aG
*_i32(a,uint32(s))=aB+aD
*_i32(a,uint32(t))=ay+aA
*_i32(a,uint32(u))=av+ax
*_i32(a,uint32(v))=as+au
*_i32(a,uint32(w))=ap+ar
*_i32(a,uint32(c))=an+ao
*_i32(a,uint32(e))=aP-aN
*_i32(a,uint32(f))=aM-aK
*_i32(a,uint32(g))=aJ-aH
*_i32(a,uint32(h))=aG-aE
*_i32(a,uint32(i))=aD-aB
*_i32(a,uint32(j))=aA-ay
*_i32(a,uint32(k))=ax-av
*_i32(a,uint32(l))=au-as
*_i32(a,uint32(n))=ar-ap
*_i32(a,uint32(l0))=ao-an
aQ=l0+156
aR= *_i32(a,uint32(aQ))
b=1
aS=b5<<(uint(b)%32)
*_i32(a,uint32(aQ))=aR+aS
aT=l0+152
aU= *_i32(a,uint32(aT))
aV=b4<<(uint(b)%32)
*_i32(a,uint32(aT))=aU+aV
aW=l0+148
aX= *_i32(a,uint32(aW))
aY=b3<<(uint(b)%32)
*_i32(a,uint32(aW))=aX+aY
aZ=l0+144
a0= *_i32(a,uint32(aZ))
a1=b2<<(uint(b)%32)
*_i32(a,uint32(aZ))=a0+a1
a2=l0+140
a3= *_i32(a,uint32(a2))
a4=b1<<(uint(b)%32)
*_i32(a,uint32(a2))=a3+a4
a5=l0+136
a6= *_i32(a,uint32(a5))
a7=b0<<(uint(b)%32)
*_i32(a,uint32(a5))=a6+a7
a8=l0+132
a9= *_i32(a,uint32(a8))
ba=bZ<<(uint(b)%32)
*_i32(a,uint32(a8))=a9+ba
bb=l0+128
bc= *_i32(a,uint32(bb))
bd=bY<<(uint(b)%32)
*_i32(a,uint32(bb))=bc+bd
be=l0+124
bf= *_i32(a,uint32(be))
bg=bX<<(uint(b)%32)
*_i32(a,uint32(be))=bf+bg
bh= *_i32(a,uint32(A))
bi=b6<<(uint(b)%32)
*_i32(a,uint32(A))=bh+bi
*_i32(a,uint32(aL))=aV-aU
*_i32(a,uint32(aI))=aY-aX
*_i32(a,uint32(aF))=a1-a0
*_i32(a,uint32(aC))=a4-a3
*_i32(a,uint32(az))=a7-a6
*_i32(a,uint32(aw))=ba-a9
*_i32(a,uint32(at))=bd-bc
*_i32(a,uint32(aq))=bg-bf
*_i32(a,uint32(y))=bi-bh
*_i32(a,uint32(aO))=aS-aR
return
}
func Fn37328(m*base.Module,l0 int32)int32{a:=m.M
var dF,c,dG,b,dH,dI,dJ,dK,ad,dL,ae,be,bf,bg,af,bh int32
var A,i,P,dM,dN,dO,bi,dP,bj,bk,bl,dQ,dR,ag,bm,bn int32
var bo,bp,ah,dS,ai,j,aj,dT,dU,bq,br,dV,dW,ak,bs,B int32
var k,Q,dX,dY,dZ,bt,d0,bu,bv,bw,d1,d2,al,bx,by,bz int32
var bA,am,d3,an,l,ao,d4,d5,bB,bC,ap,bD,bE,bF,d6,R int32
var d7,aq,bG,C,n,S,d8,d9,ea,bH,eb,bI,bJ,bK,ec,ed int32
var ar,bL,bM,bN,bO,as,ee,at,o,au,ef,eg,bP,p,d,bQ int32
var bR,bS,eh,bT,ei,bU,bV,bW,bX,ej,bY,bZ,ek,b0,b1,b2 int32
var b3,b4,av,b5,b6,b7,el,f,I,em,aw,b8,D,q,T,en int32
var eo,ep,b9,eq,ca,cb,cc,er,es,ax,cd,ce,cf,cg,ay,et int32
var az,r,aA,eu,ev,ew,K,U,ch,ex,aB,aC,ci,cj,ck,cl int32
var V,cm,W,aD,ey,cn,ez,co,aE,cp,E,s,X,eA,eB,eC int32
var cq,eD,cr,cs,ct,eE,eF,aF,cu,cv,cw,cx,aG,eG,aH,t int32
var aI,L,cy,cz,cA,cB,eH,aJ,cC,F,u,Y,eI,eJ,eK,cD int32
var eL,cE,cF,cG,eM,eN,aK,cH,cI,cJ,cK,aL,eO,aM,v,aN int32
var cL,cM,aO,cN,aP,cO,cP,cQ,eP,Z,aQ,aR,aS,eQ,cR,eR int32
var eS,aT,N,cS,G,w,aa,eT,eU,eV,cT,eW,cU,cV,cW,eX int32
var eY,aU,cX,cY,cZ,c0,aV,eZ,aW,x,aX,c1,c2,aY,aZ,h int32
var c3,e,c4,c5,c6,e0,c7,e1,c8,c9,da,db,e2,dc,dd,e3 int32
var de,df,dg,dh,di,a0,dj,dk,dl,e4,g,J,dm,H,y,ab int32
var e5,e6,e7,dn,e8,do,dp,dq,e9,fa,a1,dr,ds,dt,du,a2 int32
var fb,a3,z,a4,fc,fd,O,a5,a6,fe,dv,ff,fg,dw,dx,fh int32
var fi,fj,a7 int32
var ac int64
var a8,dy,dz,dA,a9,ba,bb,dB,dC,dD,bc,bd,dE float64
dF=m.G0
c=dF-16
m.G0=c
*_i32(a,uint32(c)+12)=l0
dG= *(*int32)(unsafe.Add(a,_consts[105]))
b=m.T0[dG].(func(*base.Module,int32)int32)(m,32)
a=m.M
dH=m.ExcPending
if dH!=0{goto p
}
if b==0{goto W
}
ac=0
*_i64(a,uint32(b)+8)=ac
*_i64(a,uint32(b)+24)=ac
*_i64(a,uint32(b)+16)=ac
*_i64(a,uint32(b))=ac
*_i32(a,uint32(b)+8)=17
ad=int32(*_u8(a,uint32(l0)))
if ad==45{goto X
}
if 9<uint32((ad-48)&255){K=ad
goto t
}
bP=c+12
p=1
d= *_i32(a,uint32(bP))
bQ=int32(*_u8(a,uint32(d)))
if uint32((bQ-58)&255)<246{f=p
goto b
}
bR=int32(*_u8(a,uint32(d)+1))
if uint32((bR-58)&255)<246{f=p
goto b
}
bS=bQ*10+bR
if 551<uint32(bS){goto Y
}
eh=int32(*_u8(a,uint32(d)+2))
if eh!=58{f=p
goto b
}
bT=bS<<9-270336
ei= *_i32(a,uint32(b)+8)
bU=bT|ei&-15873
*_i32(a,uint32(b)+8)=bU
bV=int32(*_u8(a,uint32(d)+3))
if uint32((bV-58)&255)<246{f=p
goto b
}
bW=int32(*_u8(a,uint32(d)+4))
if uint32((bW-58)&255)<246{f=p
goto b
}
bX=bV*10+bW
if 587<uint32(bX){goto Z
}
*_i32(a,uint32(b)+8)=bX<<14-8650752|bU&-1032193
ej=int32(*_u8(a,uint32(d)+5))
if ej!=58{f=p
goto b
}
bY=int32(*_u8(a,uint32(d)+6))
if uint32((bY-58)&255)<246{f=p
goto b
}
bZ=int32(*_u8(a,uint32(d)+7))
if uint32((bZ-58)&255)<246{f=p
goto b
}
a8=base.F64_convert_i32_u(bY*10+bZ-528)
*_f64(a,uint32(b)+16)=a8
ek=int32(*_u8(a,uint32(d)+8))
if ek!=46{goto aa
}
b0=int32(*_u8(a,uint32(d)+9))
if 9<uint32((b0-48)&255){f=p
goto b
}
b1=d+9
b2=b0
dy=a8
dz=float64(1)
ab:b3=255
b4=48
dA=base.F64_div(dz,float64(10))
a9=base.F64_add(base.F64_mul(base.F64_convert_i32_u(b2&b3-b4),dA),dy)
*_f64(a,uint32(b)+16)=a9
av=b1+1
b5=int32(*_u8(a,uint32(av)))
if uint32((b5-b4)&b3)<10{b1=av
b2=b5
dy=a9
dz=dA
goto ab
}
b6=av
ba=a9
ac:b7=12288
if bT&b7==b7{goto ad
}
if base.F64_ge(ba,float64(0))==0{goto ae
}
if base.F64_lt(ba,float64(60))==0{goto af
}
el=int32(*_u16(a,uint32(b)+24))
if 2878<uint32(base.I32_extend16_s(el<<3)>>4+1439){f=2
goto b
}
*_i32(a,uint32(bP))=b6
f=0
b:I=f
m:if I!=0{goto n
}
em= *_i32(a,uint32(c)+12)
aw=int32(*_u8(a,uint32(em)))
switch aw-43{case 0,2:goto u
case 1:goto n
default:}
if aw==90{goto u
}
if aw!=0{goto n
}
u:b8=c+12
D=1
q= *_i32(a,uint32(b8))
T=int32(*_u8(a,uint32(q)))
switch T-43{case 0,2:goto ag
case 1:r=D
goto d
default:}
if T!=90{goto ah
}
ep=int32(*_u16(a,uint32(b)+24))
b9=1
eq=ep&57344|b9
*_u16(a,uint32(b)+24)=uint16(eq)
az=q+b9
v: *_i32(a,uint32(b8))=az
r=0
d:aA=r
w:if aA!=0{goto n
}
eu= *_i32(a,uint32(c)+12)
ev=int32(*_u8(a,uint32(eu)))
if ev!=0{goto a
}
*_i32(a,uint32(b))=1
l:a7=b
x:m.G0=c+16
return a7
p:return 0
W:dI= *(*int32)(unsafe.Add(a,_consts[106]))
dJ= *(*int32)(unsafe.Add(a,_consts[107]))
m.T0[dJ].(func(*base.Module,int32,int32,int32))(m,dI,9722535,0)
a=m.M
dK=m.ExcPending
if dK!=0{goto p
}
a7=0
goto x
a:fi= *(*int32)(unsafe.Add(a,_consts[108]))
m.T0[fi].(func(*base.Module,int32))(m,b)
a=m.M
fj=m.ExcPending
if fj!=0{goto p
}
a7=0
goto x
t:if 245<uint32((K-58)&255){goto y
}
switch K-43{case 0,2:goto y
default:goto a
}
n:ew=int32(*_u8(a,uint32(l0)))
K=ew
goto t
X:dL=int32(*_u8(a,uint32(l0)+1))
if dL!=45{goto n
}
ae=int32(*_u8(a,uint32(l0)+2))
if ae==45{goto ai
}
if uint32((ae-58)&255)<246{goto a
}
bq=int32(*_u8(a,uint32(l0)+3))
if uint32((bq-58)&255)<246{goto a
}
br=ae*10+bq
if 11<uint32(br-529){goto a
}
*_i32(a,uint32(b)+8)=br-512
dV=int32(*_u8(a,uint32(l0)+4))
if dV!=45{goto a
}
*_i32(a,uint32(c)+12)=l0+5
dW=int32(*_u8(a,uint32(l0)+5))
if dW==45{goto aj
}
bB=c+12
bC=1
ap= *_i32(a,uint32(bB))
bD=int32(*_u8(a,uint32(ap)))
if uint32((bD-58)&255)<246{R=bC
goto q
}
bE=int32(*_u8(a,uint32(ap)+1))
if uint32((bE-58)&255)<246{R=bC
goto q
}
bF=bD*10+bE
if 30<uint32(bF-529){R=2
goto q
}
d6= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=bF<<4-8448|d6&-497
*_i32(a,uint32(bB))=ap+2
R=0
q:if R!=0{goto a
}
d7= *_i32(a,uint32(c)+12)
aq=int32(*_u8(a,uint32(d7)))
switch aq-43{case 0,2:goto z
case 1:goto a
default:}
if aq==90{goto z
}
if aq!=0{goto a
}
z:bG=c+12
C=1
n= *_i32(a,uint32(bG))
S=int32(*_u8(a,uint32(n)))
switch S-43{case 0,2:goto ak
case 1:o=C
goto e
default:}
if S!=90{goto al
}
ea=int32(*_u16(a,uint32(b)+24))
bH=1
eb=ea&57344|bH
*_u16(a,uint32(b)+24)=uint16(eb)
at=n+bH
A: *_i32(a,uint32(bG))=at
o=0
e:au=o
B:if au!=0{goto a
}
ef= *_i32(a,uint32(c)+12)
eg=int32(*_u8(a,uint32(ef)))
if eg!=0{goto a
}
*_i32(a,uint32(b))=6
goto l
ai:be=int32(*_u8(a,uint32(l0)+3))
if uint32((be-58)&255)<246{goto a
}
bf=int32(*_u8(a,uint32(l0)+4))
if uint32((bf-58)&255)<246{goto a
}
bg=be*10+bf
if 30<uint32(bg-529){goto a
}
*_i32(a,uint32(b)+8)=bg<<4-8447
*_i32(a,uint32(c)+12)=l0+5
af=int32(*_u8(a,uint32(l0)+5))
switch af-43{case 0,2:goto C
case 1:goto a
default:}
if af==90{goto C
}
if af!=0{goto a
}
C:bh=c+12
A=1
i= *_i32(a,uint32(bh))
P=int32(*_u8(a,uint32(i)))
switch P-43{case 0,2:goto am
case 1:j=A
goto f
default:}
if P!=90{goto an
}
dO=int32(*_u16(a,uint32(b)+24))
bi=1
dP=dO&57344|bi
*_u16(a,uint32(b)+24)=uint16(dP)
ai=i+bi
D: *_i32(a,uint32(bh))=ai
j=0
f:aj=j
E:if aj!=0{goto a
}
dT= *_i32(a,uint32(c)+12)
dU=int32(*_u8(a,uint32(dT)))
if dU!=0{goto a
}
*_i32(a,uint32(b))=2
goto l
am:bj=int32(*_u8(a,uint32(i)+1))
if uint32((bj-58)&255)<246{j=A
goto f
}
bk=int32(*_u8(a,uint32(i)+2))
if uint32((bk-58)&255)<246{j=A
goto f
}
bl=bj*10+bk
if 551<uint32(bl){goto ao
}
dQ=int32(*_u8(a,uint32(i)+3))
if dQ!=58{j=A
goto f
}
dR=int32(*_u16(a,uint32(b)+24))
ag=bl*120+2176|dR&-8191
*_u16(a,uint32(b)+24)=uint16(ag)
bm=int32(*_u8(a,uint32(i)+4))
if uint32((bm-58)&255)<246{j=A
goto f
}
bn=int32(*_u8(a,uint32(i)+5))
if uint32((bn-58)&255)<246{j=A
goto f
}
bo=bm*10+bn
if 587<uint32(bo){goto ap
}
bp=ag+bo<<1-1056
if P==45{goto aq
}
ah=bp
ar:dS=ah&8190|ag&57345
*_u16(a,uint32(b)+24)=uint16(dS)
if 2878<uint32(base.I32_extend16_s(ah<<3)>>4+1439){j=2
goto f
}
ai=i+6
goto D
an:if P!=0{j=A
goto f
}
dM=int32(*_u16(a,uint32(b)+24))
dN=dM&57344
*_u16(a,uint32(b)+24)=uint16(dN)
ai=i
goto D
ao:aj=2
goto E
ap:aj=2
goto E
aq:ah=0-bp&8190
goto ar
aj: *_i32(a,uint32(c)+12)=l0+6
ak=int32(*_u8(a,uint32(l0)+6))
switch ak-43{case 0,2:goto F
case 1:goto a
default:}
if ak==90{goto F
}
if ak!=0{goto a
}
F:bs=c+12
B=1
k= *_i32(a,uint32(bs))
Q=int32(*_u8(a,uint32(k)))
switch Q-43{case 0,2:goto as
case 1:l=B
goto g
default:}
if Q!=90{goto at
}
dZ=int32(*_u16(a,uint32(b)+24))
bt=1
d0=dZ&57344|bt
*_u16(a,uint32(b)+24)=uint16(d0)
an=k+bt
G: *_i32(a,uint32(bs))=an
l=0
g:ao=l
H:if ao!=0{goto a
}
d4= *_i32(a,uint32(c)+12)
d5=int32(*_u8(a,uint32(d4)))
if d5!=0{goto a
}
*_i32(a,uint32(b))=4
goto l
as:bu=int32(*_u8(a,uint32(k)+1))
if uint32((bu-58)&255)<246{l=B
goto g
}
bv=int32(*_u8(a,uint32(k)+2))
if uint32((bv-58)&255)<246{l=B
goto g
}
bw=bu*10+bv
if 551<uint32(bw){goto au
}
d1=int32(*_u8(a,uint32(k)+3))
if d1!=58{l=B
goto g
}
d2=int32(*_u16(a,uint32(b)+24))
al=bw*120+2176|d2&-8191
*_u16(a,uint32(b)+24)=uint16(al)
bx=int32(*_u8(a,uint32(k)+4))
if uint32((bx-58)&255)<246{l=B
goto g
}
by=int32(*_u8(a,uint32(k)+5))
if uint32((by-58)&255)<246{l=B
goto g
}
bz=bx*10+by
if 587<uint32(bz){goto av
}
bA=al+bz<<1-1056
if Q==45{goto aw
}
am=bA
ax:d3=am&8190|al&57345
*_u16(a,uint32(b)+24)=uint16(d3)
if 2878<uint32(base.I32_extend16_s(am<<3)>>4+1439){l=2
goto g
}
an=k+6
goto G
at:if Q!=0{l=B
goto g
}
dX=int32(*_u16(a,uint32(b)+24))
dY=dX&57344
*_u16(a,uint32(b)+24)=uint16(dY)
an=k
goto G
au:ao=2
goto H
av:ao=2
goto H
aw:am=0-bA&8190
goto ax
ak:bI=int32(*_u8(a,uint32(n)+1))
if uint32((bI-58)&255)<246{o=C
goto e
}
bJ=int32(*_u8(a,uint32(n)+2))
if uint32((bJ-58)&255)<246{o=C
goto e
}
bK=bI*10+bJ
if 551<uint32(bK){goto ay
}
ec=int32(*_u8(a,uint32(n)+3))
if ec!=58{o=C
goto e
}
ed=int32(*_u16(a,uint32(b)+24))
ar=bK*120+2176|ed&-8191
*_u16(a,uint32(b)+24)=uint16(ar)
bL=int32(*_u8(a,uint32(n)+4))
if uint32((bL-58)&255)<246{o=C
goto e
}
bM=int32(*_u8(a,uint32(n)+5))
if uint32((bM-58)&255)<246{o=C
goto e
}
bN=bL*10+bM
if 587<uint32(bN){goto az
}
bO=ar+bN<<1-1056
if S==45{goto aA
}
as=bO
aB:ee=as&8190|ar&57345
*_u16(a,uint32(b)+24)=uint16(ee)
if 2878<uint32(base.I32_extend16_s(as<<3)>>4+1439){o=2
goto e
}
at=n+6
goto A
al:if S!=0{o=C
goto e
}
d8=int32(*_u16(a,uint32(b)+24))
d9=d8&57344
*_u16(a,uint32(b)+24)=uint16(d9)
at=n
goto A
ay:au=2
goto B
az:au=2
goto B
aA:as=0-bO&8190
goto aB
Y:I=2
goto m
Z:I=2
goto m
aa:b6=d+8
ba=a8
goto ac
ad:I=2
goto m
ae:I=2
goto m
af:I=2
goto m
ag:ca=int32(*_u8(a,uint32(q)+1))
if uint32((ca-58)&255)<246{r=D
goto d
}
cb=int32(*_u8(a,uint32(q)+2))
if uint32((cb-58)&255)<246{r=D
goto d
}
cc=ca*10+cb
if 551<uint32(cc){goto aC
}
er=int32(*_u8(a,uint32(q)+3))
if er!=58{r=D
goto d
}
es=int32(*_u16(a,uint32(b)+24))
ax=cc*120+2176|es&-8191
*_u16(a,uint32(b)+24)=uint16(ax)
cd=int32(*_u8(a,uint32(q)+4))
if uint32((cd-58)&255)<246{r=D
goto d
}
ce=int32(*_u8(a,uint32(q)+5))
if uint32((ce-58)&255)<246{r=D
goto d
}
cf=cd*10+ce
if 587<uint32(cf){goto aD
}
cg=ax+cf<<1-1056
if T==45{goto aE
}
ay=cg
aF:et=ay&8190|ax&57345
*_u16(a,uint32(b)+24)=uint16(et)
if 2878<uint32(base.I32_extend16_s(ay<<3)>>4+1439){r=2
goto d
}
az=q+6
goto v
ah:if T!=0{r=D
goto d
}
en=int32(*_u16(a,uint32(b)+24))
eo=en&57344
*_u16(a,uint32(b)+24)=uint16(eo)
az=q
goto v
aC:aA=2
goto w
aD:aA=2
goto w
aE:ay=0-cg&8190
goto aF
y:U=l0+base.B2i32(K==45)
ch=int32(*_u8(a,uint32(U)))
if 9<uint32((ch-48)&255){goto a
}
ex= *_i32(a,uint32(b)+4)
aB=ex
aC=0
ci=ch
aG:if 214748363<aB{goto a
}
cj=10
ck=255
cl=48
V=aB*cj+ci&ck-cl
*_i32(a,uint32(b)+4)=V
cm=1
W=aC+cm
aD=int32(*_u8(a,uint32(aC+U+cm)))
if uint32((aD-cl)&ck)<uint32(cj){aB=V
aC=W
ci=aD
goto aG
}
if uint32(W-1)<3{goto a
}
if W!=4{goto aH
}
aI:if V==0{goto a
}
cn=W+U
if K==45{goto aJ
}
co=aD
aK: *_i32(a,uint32(c)+12)=cn
aE=co&255
switch aE-43{case 0,2:goto I
case 1:goto a
default:}
if aE==90{goto I
}
if aE!=0{goto a
}
I:cp=c+12
E=1
s= *_i32(a,uint32(cp))
X=int32(*_u8(a,uint32(s)))
switch X-43{case 0,2:goto aL
case 1:t=E
goto h
default:}
if X!=90{goto aM
}
eC=int32(*_u16(a,uint32(b)+24))
cq=1
eD=eC&57344|cq
*_u16(a,uint32(b)+24)=uint16(eD)
aH=s+cq
J: *_i32(a,uint32(cp))=aH
t=0
h:aI=t
K:L= *_i32(a,uint32(c)+12)
cy=int32(*_u8(a,uint32(L)))
if aI==0{goto aN
}
if cy&255!=45{goto a
}
cz=int32(*_u8(a,uint32(L)+1))
if uint32((cz-58)&255)<246{goto a
}
cA=int32(*_u8(a,uint32(L)+2))
if uint32((cA-58)&255)<246{goto a
}
cB=cz*10+cA
if 11<uint32(cB-529){goto a
}
eH= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=cB+eH&-16-528
*_i32(a,uint32(c)+12)=L+3
aJ=int32(*_u8(a,uint32(L)+3))
switch aJ-43{case 0,2:goto L
case 1:goto a
default:}
if aJ==90{goto L
}
if aJ!=0{goto a
}
L:cC=c+12
F=1
u= *_i32(a,uint32(cC))
Y=int32(*_u8(a,uint32(u)))
switch Y-43{case 0,2:goto aO
case 1:v=F
goto i
default:}
if Y!=90{goto aP
}
eK=int32(*_u16(a,uint32(b)+24))
cD=1
eL=eK&57344|cD
*_u16(a,uint32(b)+24)=uint16(eL)
aM=u+cD
M: *_i32(a,uint32(cC))=aM
v=0
i:aN=v
N:cL= *_i32(a,uint32(c)+12)
cM=int32(*_u8(a,uint32(cL)))
if aN==0{goto aQ
}
if cM&255!=45{goto a
}
aO=1
*_i32(a,uint32(c)+12)=cL+aO
cN=c+12
aP= *_i32(a,uint32(cN))
cO=int32(*_u8(a,uint32(aP)))
if uint32((cO-58)&255)<246{Z=aO
goto r
}
cP=int32(*_u8(a,uint32(aP)+1))
if uint32((cP-58)&255)<246{Z=aO
goto r
}
cQ=cO*10+cP
if 30<uint32(cQ-529){Z=2
goto r
}
eP= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=cQ<<4-8448|eP&-497
*_i32(a,uint32(cN))=aP+2
Z=0
r:if Z!=0{goto a
}
aQ= *_i32(a,uint32(b)+8)
aR=aQ&15
if 11<uint32(aR-1){goto a
}
aS= *_i32(a,uint32(b)+4)
if aS&3!=0{goto O
}
eQ=base.I32_rem_s(aS,int32(25))
if aS&12!=0{goto aR
}
cR=1
aS:if cR==0{goto O
}
eR= *_i32(a,uint32(aR<<2)+uint32(_consts[109]))
if int32(uint32(aQ)>>4)&31<=eR{goto P
}
goto a
aH:ey=int32(*_u8(a,uint32(U)))
if ey==48{goto a
}
goto aI
aJ: *_i32(a,uint32(b)+4)=1-V
ez=int32(*_u8(a,uint32(cn)))
co=ez
goto aK
aL:cr=int32(*_u8(a,uint32(s)+1))
if uint32((cr-58)&255)<246{t=E
goto h
}
cs=int32(*_u8(a,uint32(s)+2))
if uint32((cs-58)&255)<246{t=E
goto h
}
ct=cr*10+cs
if 551<uint32(ct){goto aT
}
eE=int32(*_u8(a,uint32(s)+3))
if eE!=58{t=E
goto h
}
eF=int32(*_u16(a,uint32(b)+24))
aF=ct*120+2176|eF&-8191
*_u16(a,uint32(b)+24)=uint16(aF)
cu=int32(*_u8(a,uint32(s)+4))
if uint32((cu-58)&255)<246{t=E
goto h
}
cv=int32(*_u8(a,uint32(s)+5))
if uint32((cv-58)&255)<246{t=E
goto h
}
cw=cu*10+cv
if 587<uint32(cw){goto aU
}
cx=aF+cw<<1-1056
if X==45{goto aV
}
aG=cx
aW:eG=aG&8190|aF&57345
*_u16(a,uint32(b)+24)=uint16(eG)
if 2878<uint32(base.I32_extend16_s(aG<<3)>>4+1439){t=2
goto h
}
aH=s+6
goto J
aM:if X!=0{t=E
goto h
}
eA=int32(*_u16(a,uint32(b)+24))
eB=eA&57344
*_u16(a,uint32(b)+24)=uint16(eB)
aH=s
goto J
aT:aI=2
goto K
aU:aI=2
goto K
aV:aG=0-cx&8190
goto aW
aN:if cy&255!=0{goto a
}
*_i32(a,uint32(b))=8
goto l
aO:cE=int32(*_u8(a,uint32(u)+1))
if uint32((cE-58)&255)<246{v=F
goto i
}
cF=int32(*_u8(a,uint32(u)+2))
if uint32((cF-58)&255)<246{v=F
goto i
}
cG=cE*10+cF
if 551<uint32(cG){goto aX
}
eM=int32(*_u8(a,uint32(u)+3))
if eM!=58{v=F
goto i
}
eN=int32(*_u16(a,uint32(b)+24))
aK=cG*120+2176|eN&-8191
*_u16(a,uint32(b)+24)=uint16(aK)
cH=int32(*_u8(a,uint32(u)+4))
if uint32((cH-58)&255)<246{v=F
goto i
}
cI=int32(*_u8(a,uint32(u)+5))
if uint32((cI-58)&255)<246{v=F
goto i
}
cJ=cH*10+cI
if 587<uint32(cJ){goto aY
}
cK=aK+cJ<<1-1056
if Y==45{goto aZ
}
aL=cK
a0:eO=aL&8190|aK&57345
*_u16(a,uint32(b)+24)=uint16(eO)
if 2878<uint32(base.I32_extend16_s(aL<<3)>>4+1439){v=2
goto i
}
aM=u+6
goto M
aP:if Y!=0{v=F
goto i
}
eI=int32(*_u16(a,uint32(b)+24))
eJ=eI&57344
*_u16(a,uint32(b)+24)=uint16(eJ)
aM=u
goto M
aX:aN=2
goto N
aY:aN=2
goto N
aZ:aL=0-cK&8190
goto a0
aQ:if cM&255!=0{goto a
}
*_i32(a,uint32(b))=12
goto l
P:aT= *_i32(a,uint32(c)+12)
N=int32(*_u8(a,uint32(aT)))
switch N-43{case 0,2:goto Q
case 1:aY=N
aZ=aT
goto s
default:}
if N==90{goto Q
}
if N!=0{aY=N
aZ=aT
goto s
}
Q:cS=c+12
G=1
w= *_i32(a,uint32(cS))
aa=int32(*_u8(a,uint32(w)))
switch aa-43{case 0,2:goto a1
case 1:x=G
goto j
default:}
if aa!=90{goto a2
}
eV=int32(*_u16(a,uint32(b)+24))
cT=1
eW=eV&57344|cT
*_u16(a,uint32(b)+24)=uint16(eW)
aW=w+cT
R: *_i32(a,uint32(cS))=aW
x=0
j:aX=x
S:c1= *_i32(a,uint32(c)+12)
c2=int32(*_u8(a,uint32(c1)))
if aX!=0{aY=c2
aZ=c1
goto s
}
if c2&255!=0{goto a
}
*_i32(a,uint32(b))=14
goto l
O:eS= *_i32(a,uint32(aR<<2)+uint32(_consts[110]))
if eS<int32(uint32(aQ)>>4)&31{goto a
}
goto P
aR:cR=eQ
goto aS
s:if aY&255!=84{goto a
}
h=1
*_i32(a,uint32(c)+12)=aZ+h
c3=c+12
e= *_i32(a,uint32(c3))
c4=int32(*_u8(a,uint32(e)))
if uint32((c4-58)&255)<246{g=h
goto c
}
c5=int32(*_u8(a,uint32(e)+1))
if uint32((c5-58)&255)<246{g=h
goto c
}
c6=c4*10+c5
if 551<uint32(c6){goto a3
}
e0=int32(*_u8(a,uint32(e)+2))
if e0!=58{g=h
goto c
}
c7=c6<<9-270336
e1= *_i32(a,uint32(b)+8)
c8=c7|e1&-15873
*_i32(a,uint32(b)+8)=c8
c9=int32(*_u8(a,uint32(e)+3))
if uint32((c9-58)&255)<246{g=h
goto c
}
da=int32(*_u8(a,uint32(e)+4))
if uint32((da-58)&255)<246{g=h
goto c
}
db=c9*10+da
if 587<uint32(db){goto a4
}
*_i32(a,uint32(b)+8)=db<<14-8650752|c8&-1032193
e2=int32(*_u8(a,uint32(e)+5))
if e2!=58{g=h
goto c
}
dc=int32(*_u8(a,uint32(e)+6))
if uint32((dc-58)&255)<246{g=h
goto c
}
dd=int32(*_u8(a,uint32(e)+7))
if uint32((dd-58)&255)<246{g=h
goto c
}
bb=base.F64_convert_i32_u(dc*10+dd-528)
*_f64(a,uint32(b)+16)=bb
e3=int32(*_u8(a,uint32(e)+8))
if e3!=46{goto a5
}
de=int32(*_u8(a,uint32(e)+9))
if 9<uint32((de-48)&255){g=h
goto c
}
df=e+9
dg=de
dB=bb
dC=float64(1)
a6:dh=255
di=48
dD=base.F64_div(dC,float64(10))
bc=base.F64_add(base.F64_mul(base.F64_convert_i32_u(dg&dh-di),dD),dB)
*_f64(a,uint32(b)+16)=bc
a0=df+1
dj=int32(*_u8(a,uint32(a0)))
if uint32((dj-di)&dh)<10{df=a0
dg=dj
dB=bc
dC=dD
goto a6
}
dk=a0
bd=bc
a7:dl=12288
if c7&dl==dl{goto a8
}
if base.F64_ge(bd,float64(0))==0{goto a9
}
if base.F64_lt(bd,float64(60))==0{goto ba
}
e4=int32(*_u16(a,uint32(b)+24))
if 2878<uint32(base.I32_extend16_s(e4<<3)>>4+1439){g=2
goto c
}
*_i32(a,uint32(c3))=dk
g=0
c:J=g
o:if J!=0{goto a
}
dm=c+12
H=1
y= *_i32(a,uint32(dm))
ab=int32(*_u8(a,uint32(y)))
switch ab-43{case 0,2:goto bb
case 1:z=H
goto k
default:}
if ab!=90{goto bc
}
e7=int32(*_u16(a,uint32(b)+24))
dn=1
e8=e7&57344|dn
*_u16(a,uint32(b)+24)=uint16(e8)
a3=y+dn
T: *_i32(a,uint32(dm))=a3
z=0
k:a4=z
U:if a4!=0{goto a
}
fc= *_i32(a,uint32(c)+12)
fd=int32(*_u8(a,uint32(fc)))
if fd!=0{goto a
}
O= *_i32(a,uint32(b)+8)
a5=O&15
if 11<uint32(a5-1){goto a
}
a6= *_i32(a,uint32(b)+4)
if a6&3!=0{goto V
}
fe=base.I32_rem_s(a6,int32(25))
if a6&12!=0{goto bd
}
dv=1
be:if dv==0{goto V
}
ff= *_i32(a,uint32(a5<<2)+uint32(_consts[109]))
if ff<int32(uint32(O)>>4)&31{goto a
}
bf:dw=12288
if O&dw==dw{goto a
}
dx=983040
if O&dx==dx{goto a
}
dE= *_f64(a,uint32(b)+16)
if base.F64_ge(dE,float64(0))==0{goto a
}
if base.F64_lt(dE,float64(60))==0{goto a
}
fh=int32(*_u16(a,uint32(b)+24))
if 2878<uint32(base.I32_extend16_s(fh<<3)>>4+1439){goto a
}
*_i32(a,uint32(b))=15
goto l
a1:cU=int32(*_u8(a,uint32(w)+1))
if uint32((cU-58)&255)<246{x=G
goto j
}
cV=int32(*_u8(a,uint32(w)+2))
if uint32((cV-58)&255)<246{x=G
goto j
}
cW=cU*10+cV
if 551<uint32(cW){goto bg
}
eX=int32(*_u8(a,uint32(w)+3))
if eX!=58{x=G
goto j
}
eY=int32(*_u16(a,uint32(b)+24))
aU=cW*120+2176|eY&-8191
*_u16(a,uint32(b)+24)=uint16(aU)
cX=int32(*_u8(a,uint32(w)+4))
if uint32((cX-58)&255)<246{x=G
goto j
}
cY=int32(*_u8(a,uint32(w)+5))
if uint32((cY-58)&255)<246{x=G
goto j
}
cZ=cX*10+cY
if 587<uint32(cZ){goto bh
}
c0=aU+cZ<<1-1056
if aa==45{goto bi
}
aV=c0
bj:eZ=aV&8190|aU&57345
*_u16(a,uint32(b)+24)=uint16(eZ)
if 2878<uint32(base.I32_extend16_s(aV<<3)>>4+1439){x=2
goto j
}
aW=w+6
goto R
a2:if aa!=0{x=G
goto j
}
eT=int32(*_u16(a,uint32(b)+24))
eU=eT&57344
*_u16(a,uint32(b)+24)=uint16(eU)
aW=w
goto R
bg:aX=2
goto S
bh:aX=2
goto S
bi:aV=0-c0&8190
goto bj
a3:J=2
goto o
a4:J=2
goto o
a5:dk=e+8
bd=bb
goto a7
a8:J=2
goto o
a9:J=2
goto o
ba:J=2
goto o
bb:do=int32(*_u8(a,uint32(y)+1))
if uint32((do-58)&255)<246{z=H
goto k
}
dp=int32(*_u8(a,uint32(y)+2))
if uint32((dp-58)&255)<246{z=H
goto k
}
dq=do*10+dp
if 551<uint32(dq){goto bk
}
e9=int32(*_u8(a,uint32(y)+3))
if e9!=58{z=H
goto k
}
fa=int32(*_u16(a,uint32(b)+24))
a1=dq*120+2176|fa&-8191
*_u16(a,uint32(b)+24)=uint16(a1)
dr=int32(*_u8(a,uint32(y)+4))
if uint32((dr-58)&255)<246{z=H
goto k
}
ds=int32(*_u8(a,uint32(y)+5))
if uint32((ds-58)&255)<246{z=H
goto k
}
dt=dr*10+ds
if 587<uint32(dt){goto bl
}
du=a1+dt<<1-1056
if ab==45{goto bm
}
a2=du
bn:fb=a2&8190|a1&57345
*_u16(a,uint32(b)+24)=uint16(fb)
if 2878<uint32(base.I32_extend16_s(a2<<3)>>4+1439){z=2
goto k
}
a3=y+6
goto T
bc:if ab!=0{z=H
goto k
}
e5=int32(*_u16(a,uint32(b)+24))
e6=e5&57344
*_u16(a,uint32(b)+24)=uint16(e6)
a3=y
goto T
bk:a4=2
goto U
bl:a4=2
goto U
bm:a2=0-du&8190
goto bn
V:fg= *_i32(a,uint32(a5<<2)+uint32(_consts[110]))
if fg<int32(uint32(O)>>4)&31{goto a
}
goto bf
bd:dv=fe
goto be
}
func Fn37379(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,ey,f,S,bD,ay,ez,H,aa,g,ab,j,bE,I,az,eA int32
var aA,aB,ac,eB,eC,bF,eD,J,v,w,bG,bH,bI,n,o,x int32
var bJ,bK,bL,bM,bN,bO,bP,y,bQ,ad,T,ae,bR,aC,eE,K int32
var af,h,ag,k,bS,L,aD,eF,aE,aF,ah,eG,eH,bT,eI,N int32
var z,A,bU,bV,bW,p,q,B,bX,bY,bZ,b0,b1,b2,b3,C int32
var b4,ai,b5,eJ,eK,eL,eM,b6,aG,O,eN,U,b7,eO,b8,b9 int32
var r,eP,eQ,eR,eS,eT,ca,V,P,cb,aH,Q,eU,W,cc,eV int32
var cd,ce,s,eW,eX,eY,eZ,e0,cf,R,aj,cg,e1,t,e2,aI int32
var e3,ch,ci,aJ,cj,ck,aK,cl,cm,D,cn,e4,aL,c,aM,co int32
var e5,e6,cp,e7,e8,cq,e9,fa,cr,fb,fc,cs,fd,aN,fe,ff int32
var ak,ct,fg,al,fh,aO,l,cu,X,fi,fj,am,cv,cw,cx,aP int32
var cy,cz,E,cA,fk,aQ,d,aR,fl,fm,fn,cB,cC,fo,cD,fp int32
var fq,cE,fr,fs,ft,cF,cG,fu,fv,cH,cI,fw,fx,aS,fy,fz int32
var fA,cJ,u,cK,an,fB,fC,ao,e,aT,aU,cL,aV,cM,cN,F int32
var cO,fD,aW,b,aX,Y,cP,cQ,fE,fF,cR,cS,fG,fH,cT,cU int32
var fI,cV,aY,cW,aZ,fJ,fK,cX,cY,fL,cZ,fM,fN,c0,c1,fO int32
var c2,c3,c4,c5,fP,fQ,c6,c7,fR,fS,fT,fU,a0,c8,fV,fW int32
var c9,da,fX,db,fY,fZ,dc,dd,f0,f1,de,f2,f3,df,dg,f4 int32
var f5,dh,di,f6,f7,dj,dk,f8,f9,dl,dm,ga,dn,do,gb,gc int32
var dp,dq,gd,ap,a1,ge,gf,a2,dr,ds,dt,gg,du,aq,a3,gh int32
var gi,a4,dv,dw,dx,dy,gj,gk,dz,dA,gl,gm,dB,gn,dC,a5 int32
var gp,gq,dD,dE,gr,dF,gs,gt,dG,dH,gu,dI,gv,gw,dJ,dK int32
var gx,gy,gz,gA,dL,gB,gC,dM,gD,a6,gE,gF,gG,gH,gI,gJ int32
var gK,a7,ar,dN,gL,dO,gM,gN,as,dP,gO,gP,gQ,at,dQ,gR int32
var au,dR,gS,dS,gT,gU,gV,gW,dT,gX,gY,Z,av,dU,gZ,G int32
var g0,g1,g2,g3,g4,dV,g5,a8,g6,a9,ba,dW,g7,g8,g9,aw int64
var ha,hb,ax,dX,bb,dY,hc,dZ,bc,d0,hd,d1,d2,bd,d3,he int64
var hf,d4,d5,be,d6,hg,bf,bg,hh,d7,bh,hi,bi,d8,hj,d9 int64
var bj,bk,hk,bl,ea,hl,bm,eb,hm,bn,ec,hn,bo,ed,ho,bp int64
var ee,hp,bq,ef,hq,hr,br,eg,hs,bs,ht,bt,eh,hu,bu,ei int64
var hv,ej,ek,el,bv,em,hw,bw,en,hx,bx,eo,hy,by,ep,hz int64
var bz,eq,hA,bA,er,hB,bB,es,hC,et,eu,ev,bC,ew,hD,hE int64
var ex int64
_,_=eA,eF
i=0
ey=m.G0
f=ey-48
m.G0=f
S= *_i32(a,uint32(l1)+48)
if S==i{goto aH
}
bD= *_i32(a,uint32(S)+8)
if bD==0{goto aI
}
bQ=bD
aJ:ad=bQ
aK:T= *_i32(a,uint32(l1)+56)
ae=0
if T==ae{goto aL
}
bR= *_i32(a,uint32(T)+8)
if bR==0{goto aM
}
b4=bR
aN:ai=b4
aO:if base.B2i32(ad==2)&base.B2i32(ai==1)==0{goto aP
}
aQ:eJ=int32(*_u16(a,uint32(l1)+12))
eK=eJ|2048
*_u16(a,uint32(l1)+12)=uint16(eK)
t=0
l:e2=int32(*_u16(a,uint32(l1)+12))
aI=int32(*_u16(a,uint32(l1)+84))
e3=e2&65534|base.B2i32(aI!=0)
*_u16(a,uint32(l1)+12)=uint16(e3)
g2= *_i64(a,uint32(l1)+40)
if 4294967294<uint64(g2){goto r
}
g3= *_i64(a,uint32(l1)+32)
if 4294967294<uint64(g3){goto r
}
if l2&512==0{goto s
}
g4= *_i64(a,uint32(l1)+72)
if uint64(g4)<4294967295{goto s
}
r:aJ=1
cj=base.B2i32(uint32((aI-257)&65535)<3)
aR:dV=28
ck=0
if f==0{goto aS
}
cm=Fn38022(m,24)
a=m.M
if cm==0{aL=ck
goto t
}
D=cm
cn=f
aT: *_i64(a,uint32(D)+16)=0
*_i64(a,uint32(D)+8)=dV
*_i32(a,uint32(D)+4)=cn
e4=1
*_u8(a,uint32(D))=uint8(e4)
*_u8(a,uint32(D)+1)=uint8(base.B2i32(f==0))
aL=D
t:c=aL
aU:if c==0{goto aV
}
co=l2&1024
if l2&256!=0{goto aW
}
if co!=0{goto aX
}
aw= *_i64(a,uint32(l1)+40)
ha= *_i64(a,uint32(l1)+32)
if 4294967295<uint64(ha){ax=aw
goto u
}
if 4294967295<uint64(aw){dX=aw
goto aY
}
hb= *_i64(a,uint32(l1)+72)
if uint64(hb)<4294967296{goto b
}
ax=aw
u:if uint64(ax)<4294967295{goto m
}
dX=ax
aY:e7=int32(*_u8(a,uint32(c)))
if e7!=1{goto v
}
bb= *_i64(a,uint32(c)+16)
if 18446744073709551607<uint64(bb){goto v
}
dY=bb+8
hc= *_i64(a,uint32(c)+8)
if uint64(dY)<=uint64(hc){goto aZ
}
v:e8=0
*_u8(a,uint32(c))=uint8(e8)
m:dZ= *_i64(a,uint32(l1)+32)
if 4294967295<=uint64(dZ){goto a0
}
a1:d1= *_i64(a,uint32(l1)+72)
if uint64(d1)<4294967295{goto b
}
d2=d1
a2:fb=int32(*_u8(a,uint32(c)))
if fb!=1{goto w
}
bd= *_i64(a,uint32(c)+16)
if 18446744073709551607<uint64(bd){goto w
}
d3=bd+8
he= *_i64(a,uint32(c)+8)
if uint64(d3)<=uint64(he){goto a3
}
w:fc=0
*_u8(a,uint32(c))=uint8(fc)
b:fd=int32(*_u8(a,uint32(c)))
if fd!=0{goto a4
}
aN=l0+8
if aN!=0{goto a5
}
a6:if c!=0{goto a7
}
x:if t!=0{goto a8
}
j:G= -1
a:m.G0=f+48
return G
y:eL=int32(*_u16(a,uint32(l1)+12))
eM=eL&63487
*_u16(a,uint32(l1)+12)=uint16(eM)
if ad==2{goto a9
}
P=i
ba:if l2&256!=0{goto bb
}
if ai!=2{goto bc
}
cb= *_i32(a,uint32(l1)+56)
aH=l0+8
Q=0
eU=m.G0
W=eU-16
m.G0=W
cc=Fn37517(m,cb,W+12,64,Q)
a=m.M
if cc==Q{R=Q
goto n
}
eV= *_i32(a,uint32(W)+12)
cd=eV+5
if 65536<=uint32(cd){goto bd
}
ce=0
s=Fn37362(m,ce,base.I64_extend_i32_u(cd))
a=m.M
if s==ce{goto be
}
Fn37369(m,s,1)
a=m.M
eW=Fn37514(m,cb)
a=m.M
Fn37367(m,s,eW)
a=m.M
eX= *_i32(a,uint32(W)+12)
Fn37365(m,s,cc,eX)
a=m.M
eY=int32(*_u8(a,uint32(s)))
if eY==0{goto bf
}
g1=Fn37364(m,s)
a=m.M
eZ= *_i32(a,uint32(s)+4)
e0=Fn37403(m,25461,base.I32_wrap_i64(g1)&65535,eZ)
a=m.M
cf=e0
bg:Fn37353(m,s)
a=m.M
R=cf
n:m.G0=W+16
if R==0{goto bh
}
*_i32(a,uint32(R))=P
t=R
goto l
aH:ad=1
goto aK
aI:ay=int32(*_u16(a,uint32(S)+4))
if ay==0{goto bi
}
ez= *_i32(a,uint32(S))
H=0
aa=1
g=i
bj:ab=H+ez
j=int32(*_u8(a,uint32(ab)))
if 0<=base.I32_extend8_s(j){goto bk
}
I=1
az=0
eA=base.B2i32(j&224==192)
if j&224==192{aA=az
aB=I
goto z
}
if j&240==224{goto bl
}
if j&248!=240{goto bm
}
aA=az
aB=3
z:ac=aB+H
if uint32(ay)<=uint32(ac){goto bn
}
eB=int32(*_i8(a,uint32(ab)+1))
if-64<=eB{goto bo
}
if j&224==192{goto bp
}
eC=int32(*_i8(a,uint32(ab)+2))
if-65<eC{goto bq
}
if aA!=0{goto br
}
bF=0
eD=int32(*_i8(a,uint32(ab)+3))
if-64<=eD{n=bF
o=g
x=I
goto c
}
J=ac
v=bF
w=g
d:bG=J+1
if uint32(bG)<uint32(ay){H=bG
aa=v
g=w
goto bj
}
bH=v
bI=w
bs:n=bH
o=bI
x=0
c:switch i{case 0:goto bt
case 1:goto bu
case 2,3:goto bv
default:y=4
case 5:goto bw
}
e: *_i32(a,uint32(S)+8)=y
bQ=y
goto aJ
bi:bH=1
bI=i
goto bs
bk:if 31<uint32(j){J=H
v=aa
w=g
goto d
}
if int32(1)<<(uint(j)%32)&9728!=0{goto bx
}
bE=0
by:if bE!=0{J=H
v=aa
w=g
goto d
}
J=H
v=aa
w=1
goto d
bx:bE=base.B2i32(uint32(j)<=13)
goto by
bl:aA=1
aB=2
goto z
bm:n=az
o=g
x=I
goto c
bn:n=0
o=g
x=I
goto c
bo:n=0
o=g
x=I
goto c
bp:J=ac
v=0
w=g
goto d
bq:n=0
o=g
x=I
goto c
br:J=ac
v=0
w=g
goto d
bw:y=5
goto e
bt:bM=1
if(n^-1|o)&bM==0{y=bM
goto e
}
bN=4
if n&o!=0{goto bz
}
bO=3
bA:if x!=0{goto bB
}
bP=bO
bC:y=bP
goto e
bu:if o!=0{goto bD
}
bK=1
bE:if n!=0{goto bF
}
bL=5
bG:y=bL
goto e
bv:if x!=0{goto bH
}
bJ=2
bI:y=bJ
goto e
bH:bJ=5
goto bI
bD:bK=5
goto bE
bF:bL=bK
goto bG
bz:bO=bN
goto bA
bB:bP=bN
goto bC
aL:ai=1
goto aO
aM:aC=int32(*_u16(a,uint32(T)+4))
if aC==0{goto bJ
}
eE= *_i32(a,uint32(T))
K=0
af=1
h=ae
bK:ag=K+eE
k=int32(*_u8(a,uint32(ag)))
if 0<=base.I32_extend8_s(k){goto bL
}
L=1
aD=0
eF=base.B2i32(k&224==192)
if k&224==192{aE=aD
aF=L
goto A
}
if k&240==224{goto bM
}
if k&248!=240{goto bN
}
aE=aD
aF=3
A:ah=aF+K
if uint32(aC)<=uint32(ah){goto bO
}
eG=int32(*_i8(a,uint32(ag)+1))
if-64<=eG{goto bP
}
if k&224==192{goto bQ
}
eH=int32(*_i8(a,uint32(ag)+2))
if-65<eH{goto bR
}
if aE!=0{goto bS
}
bT=0
eI=int32(*_i8(a,uint32(ag)+3))
if-64<=eI{p=bT
q=h
B=L
goto f
}
N=ah
z=bT
A=h
g:bU=N+1
if uint32(bU)<uint32(aC){K=bU
af=z
h=A
goto bK
}
bV=z
bW=A
bT:p=bV
q=bW
B=0
f:switch ae{case 0:goto bU
case 1:goto bV
case 2,3:goto bW
default:C=4
case 5:goto bX
}
h: *_i32(a,uint32(T)+8)=C
b4=C
goto aN
bJ:bV=1
bW=ae
goto bT
bL:if 31<uint32(k){N=K
z=af
A=h
goto g
}
if int32(1)<<(uint(k)%32)&9728!=0{goto bY
}
bS=0
bZ:if bS!=0{N=K
z=af
A=h
goto g
}
N=K
z=af
A=1
goto g
bY:bS=base.B2i32(uint32(k)<=13)
goto bZ
bM:aE=1
aF=2
goto A
bN:p=aD
q=h
B=L
goto f
bO:p=0
q=h
B=L
goto f
bP:p=0
q=h
B=L
goto f
bQ:N=ah
z=0
A=h
goto g
bR:p=0
q=h
B=L
goto f
bS:N=ah
z=0
A=h
goto g
bX:C=5
goto h
bU:b0=1
if(p^-1|q)&b0==0{C=b0
goto h
}
b1=4
if p&q!=0{goto b0
}
b2=3
b1:if B!=0{goto b2
}
b3=b2
b3:C=b3
goto h
bV:if q!=0{goto b4
}
bY=1
b5:if p!=0{goto b6
}
bZ=5
b7:C=bZ
goto h
bW:if B!=0{goto b8
}
bX=2
b9:C=bX
goto h
b8:bX=5
goto b9
b4:bY=5
goto b5
b6:bZ=bY
goto b7
b0:b2=b1
goto b1
b2:b3=b1
goto b3
aP:b5=1
if uint32(b5)<uint32(ad-b5){goto y
}
if ai!=2{goto y
}
goto aQ
a9:b6= *_i32(a,uint32(l1)+48)
aG=l0+8
O=0
eN=m.G0
U=eN-16
m.G0=U
b7=Fn37517(m,b6,U+12,64,O)
a=m.M
if b7==O{V=O
goto o
}
eO= *_i32(a,uint32(U)+12)
b8=eO+5
if 65536<=uint32(b8){goto ca
}
b9=0
r=Fn37362(m,b9,base.I64_extend_i32_u(b8))
a=m.M
if r==b9{goto cb
}
Fn37369(m,r,1)
a=m.M
eP=Fn37514(m,b6)
a=m.M
Fn37367(m,r,eP)
a=m.M
eQ= *_i32(a,uint32(U)+12)
Fn37365(m,r,b7,eQ)
a=m.M
eR=int32(*_u8(a,uint32(r)))
if eR==0{goto cc
}
g0=Fn37364(m,r)
a=m.M
eS= *_i32(a,uint32(r)+4)
eT=Fn37403(m,28789,base.I32_wrap_i64(g0)&65535,eS)
a=m.M
ca=eT
cd:Fn37353(m,r)
a=m.M
V=ca
o:m.G0=U+16
if V==0{goto j
}
P=V
goto ba
ca:Fn37398(m,aG,18,0)
a=m.M
V=O
goto o
cb:Fn37398(m,aG,14,0)
a=m.M
V=O
goto o
cc:Fn37398(m,aG,20,0)
a=m.M
ca=O
goto cd
bb:t=P
goto l
bc:t=P
goto l
bd:Fn37398(m,aH,18,0)
a=m.M
R=Q
goto n
be:Fn37398(m,aH,14,0)
a=m.M
R=Q
goto n
bf:Fn37398(m,aH,20,0)
a=m.M
cf=Q
goto bg
bh:if P!=0{goto ce
}
cf:G= -1
goto a
ce:aj=P
cg:cg= *_i32(a,uint32(aj))
e1= *_i32(a,uint32(aj)+12)
Fn38023(m,e1)
a=m.M
Fn38023(m,aj)
a=m.M
if cg!=0{aj=cg
goto cg
}
goto cf
k:if Z!=0{goto ch
}
B:G= -1
goto a
p:d9=46
cL=0
if f==0{goto ci
}
cN=Fn38022(m,24)
a=m.M
if cN==0{aW=cL
goto C
}
F=cN
cO=f
cj: *_i64(a,uint32(F)+16)=0
*_i64(a,uint32(F)+8)=d9
*_i32(a,uint32(F)+4)=cO
fD=1
*_u8(a,uint32(F))=uint8(fD)
*_u8(a,uint32(F)+1)=uint8(base.B2i32(f==0))
aW=F
C:b=aW
ck:if b==0{goto cl
}
Y=l2&256
if Y!=0{goto cm
}
cP=9844231
cn:cQ=4
fE=int32(*_u8(a,uint32(b)))
if fE!=1{goto D
}
bj= *_i64(a,uint32(b)+16)
bk=bj+base.I64_extend_i32_u(cQ)
if uint64(bk)<uint64(bj){goto D
}
hk= *_i64(a,uint32(b)+8)
if uint64(bk)<=uint64(hk){goto co
}
D:fF=0
*_u8(a,uint32(b))=uint8(fF)
E:if Y==0{goto cp
}
cq:cV=45
aY=int32(*_u16(a,uint32(l1)+10))
if uint32(aY)<=uint32(cV){goto cr
}
cW=aY
cs:if aT!=0{goto ct
}
aZ=aY
cu:fJ=int32(*_u8(a,uint32(b)))
if fJ!=1{goto F
}
bm= *_i64(a,uint32(b)+16)
if 18446744073709551613<uint64(bm){goto F
}
eb=bm+2
hm= *_i64(a,uint32(b)+8)
if uint64(eb)<=uint64(hm){goto cv
}
F:fK=0
*_u8(a,uint32(b))=uint8(fK)
G:cZ=int32(*_u16(a,uint32(l1)+12))
fM=int32(*_u8(a,uint32(b)))
if fM!=1{goto H
}
bn= *_i64(a,uint32(b)+16)
if 18446744073709551613<uint64(bn){goto H
}
ec=bn+2
hn= *_i64(a,uint32(b)+8)
if uint64(ec)<=uint64(hn){goto cw
}
H:fN=0
*_u8(a,uint32(b))=uint8(fN)
I:if ao!=0{goto cx
}
c2= *_i32(a,uint32(l1)+16)
if 4294967293<uint32(c2){goto cy
}
c3=c2
cz:c4=c3
cA:c5=c4&65535
fP=int32(*_u8(a,uint32(b)))
if fP!=1{goto J
}
bo= *_i64(a,uint32(b)+16)
if 18446744073709551613<uint64(bo){goto J
}
ed=bo+2
ho= *_i64(a,uint32(b)+8)
if uint64(ed)<=uint64(ho){goto cB
}
J:fQ=0
*_u8(a,uint32(b))=uint8(fQ)
K:fS=int32(*_u8(a,uint32(l0)+24))
if fS&8!=0{goto cC
}
fT=int32(*_u16(a,uint32(l1)+20))
fU=int32(*_u16(a,uint32(l1)+22))
a0=fT
c8=fU
cD:fV=int32(*_u8(a,uint32(b)))
if fV!=1{goto L
}
bp= *_i64(a,uint32(b)+16)
if 18446744073709551613<uint64(bp){goto L
}
ee=bp+2
hp= *_i64(a,uint32(b)+8)
if uint64(ee)<=uint64(hp){goto cE
}
L:fW=0
*_u8(a,uint32(b))=uint8(fW)
M:db=c8&65535
fY=int32(*_u8(a,uint32(b)))
if fY!=1{goto N
}
bq= *_i64(a,uint32(b)+16)
if 18446744073709551613<uint64(bq){goto N
}
ef=bq+2
hq= *_i64(a,uint32(b)+8)
if uint64(ef)<=uint64(hq){goto cF
}
N:fZ=0
*_u8(a,uint32(b))=uint8(fZ)
O:if ao!=0{goto cG
}
cH:f1= *_i32(a,uint32(l1)+24)
de=f1
cI:f2=int32(*_u8(a,uint32(b)))
if f2!=1{goto P
}
br= *_i64(a,uint32(b)+16)
if 18446744073709551611<uint64(br){goto P
}
eg=br+4
hs= *_i64(a,uint32(b)+8)
if uint64(eg)<=uint64(hs){goto cJ
}
P:f3=0
*_u8(a,uint32(b))=uint8(f3)
Q:bs= *_i64(a,uint32(l1)+32)
if Y!=0{goto cK
}
if 4294967294<uint64(bs){di= -1
goto cL
}
cM:di=base.I32_wrap_i64(bs)
cL:f6=int32(*_u8(a,uint32(b)))
if f6!=1{goto R
}
bu= *_i64(a,uint32(b)+16)
if 18446744073709551611<uint64(bu){goto R
}
ei=bu+4
hv= *_i64(a,uint32(b)+8)
if uint64(ei)<=uint64(hv){goto cN
}
R:f7=0
*_u8(a,uint32(b))=uint8(f7)
S:ej=4294967295
ek= *_i64(a,uint32(l1)+40)
if uint64(ej)<=uint64(ek){goto cO
}
el=ek
cP:dk=base.I32_wrap_i64(el)
cQ:f8=int32(*_u8(a,uint32(b)))
if f8!=1{goto T
}
bv= *_i64(a,uint32(b)+16)
if 18446744073709551611<uint64(bv){goto T
}
em=bv+4
hw= *_i64(a,uint32(b)+8)
if uint64(em)<=uint64(hw){goto cR
}
T:f9=0
*_u8(a,uint32(b))=uint8(f9)
U:dm= *_i32(a,uint32(l1)+48)
if dm!=0{goto cS
}
dn=0
cT:do=dn&65535
gb=int32(*_u8(a,uint32(b)))
if gb!=1{goto V
}
bw= *_i64(a,uint32(b)+16)
if 18446744073709551613<uint64(bw){goto V
}
en=bw+2
hx= *_i64(a,uint32(b)+8)
if uint64(en)<=uint64(hx){goto cU
}
V:gc=0
*_u8(a,uint32(b))=uint8(gc)
W:if e==0{goto cV
}
ap=e
a1=0
cW:ge= *_i32(a,uint32(ap)+4)
if 768&ge!=0{goto cX
}
a2=a1
cY:dr= *_i32(a,uint32(ap))
if dr!=0{ap=dr
a1=a2
goto cW
}
ds=a2
cZ:dt=ds&65535
gg=int32(*_u8(a,uint32(l0)+24))
if gg&8!=0{goto c0
}
du= *_i32(a,uint32(l1)+52)
if du==0{goto c1
}
aq=du
a3=0
c2:gh= *_i32(a,uint32(aq)+4)
if l2&768&gh!=0{goto c3
}
a4=a3
c4:dv= *_i32(a,uint32(aq))
if dv!=0{aq=dv
a3=a4
goto c2
}
dw=a4
c5:dx=dw&65535+dt
c6:dy=dx&65535
gj=int32(*_u8(a,uint32(b)))
if gj!=1{goto X
}
bx= *_i64(a,uint32(b)+16)
if 18446744073709551613<uint64(bx){goto X
}
eo=bx+2
hy= *_i64(a,uint32(b)+8)
if uint64(eo)<=uint64(hy){goto c7
}
X:gk=0
*_u8(a,uint32(b))=uint8(gk)
Y:if Y==0{goto c8
}
c9:gD=int32(*_u8(a,uint32(b)))
if gD==0{goto da
}
gG=int32(*_u8(a,uint32(b)))
if gG==1{goto db
}
ex=0
dc:gH=Fn37437(m,l0,f,ex)
a=m.M
gI=m.ExcPending
if gI!=0{goto i
}
if b!=0{goto dd
}
de:a7= -1
if gH<0{goto df
}
dO= *_i32(a,uint32(l1)+48)
if dO==0{goto Z
}
gM=Fn37520(m,l0,dO)
a=m.M
gN=m.ExcPending
if gN!=0{goto i
}
if 0<=gM{goto Z
}
if e!=0{goto dg
}
dh:G=a7
goto a
aa:d5=7
cx=0
if f==0{goto di
}
cz=Fn38022(m,24)
a=m.M
if cz==0{aQ=cx
goto ab
}
E=cz
cA=f
dj: *_i64(a,uint32(E)+16)=0
*_i64(a,uint32(E)+8)=d5
*_i32(a,uint32(E)+4)=cA
fk=1
*_u8(a,uint32(E))=uint8(fk)
*_u8(a,uint32(E)+1)=uint8(base.B2i32(f==0))
aQ=E
ab:d=aQ
dk:if d==0{goto dl
}
fl=2
fm=int32(*_u8(a,uint32(d)))
if fm!=1{goto ac
}
be= *_i64(a,uint32(d)+16)
if 18446744073709551613<uint64(be){goto ac
}
d6=be+2
hg= *_i64(a,uint32(d)+8)
if uint64(d6)<=uint64(hg){goto dm
}
ac:fn=0
*_u8(a,uint32(d))=uint8(fn)
ad:cD=2
fp=int32(*_u8(a,uint32(d)))
if fp!=1{goto ae
}
bf= *_i64(a,uint32(d)+16)
bg=bf+base.I64_extend_i32_u(cD)
if uint64(bg)<uint64(bf){goto ae
}
hh= *_i64(a,uint32(d)+8)
if uint64(bg)<=uint64(hh){goto dn
}
ae:fq=0
*_u8(a,uint32(d))=uint8(fq)
af:fr=int32(*_u8(a,uint32(l1)+84))
fs=int32(*_u8(a,uint32(d)))
if fs!=1{goto ag
}
d7= *_i64(a,uint32(d)+16)
bh=d7+1
if bh==0{goto ag
}
hi= *_i64(a,uint32(d)+8)
if uint64(bh)<=uint64(hi){goto do
}
ag:ft=0
*_u8(a,uint32(d))=uint8(ft)
ah:cG=int32(*_u16(a,uint32(l1)+16))
fu=int32(*_u8(a,uint32(d)))
if fu!=1{goto ai
}
bi= *_i64(a,uint32(d)+16)
if 18446744073709551613<uint64(bi){goto ai
}
d8=bi+2
hj= *_i64(a,uint32(d)+8)
if uint64(d8)<=uint64(hj){goto dp
}
ai:fv=0
*_u8(a,uint32(d))=uint8(fv)
aj:fx=int32(*_u8(a,uint32(d)))
if fx==0{goto dq
}
fA=39169
cJ=7
u=Fn38022(m,16)
a=m.M
if u==0{goto dr
}
*_u16(a,uint32(u)+10)=uint16(cJ)
*_u16(a,uint32(u)+8)=uint16(fA)
*_i32(a,uint32(u)+4)=768
*_i32(a,uint32(u))=0
cK=Fn37438(m,f,cJ)
a=m.M
*_i32(a,uint32(u)+12)=cK
if cK!=0{goto ds
}
Fn38023(m,u)
a=m.M
an=0
ak:if d!=0{goto dt
}
du: *_i32(a,uint32(an))=am
ao=1
e=an
aT=cv
aU=cw
goto p
dv:if 2<uint32(ch){ao=0
e=t
aT=i
aU=i
goto p
}
am=t
cv=i
cw=i
goto aa
s:ch=(aI-257)&65535
ci=1280
if l2&ci!=ci{goto dv
}
aJ=i
cj=base.B2i32(uint32(ch)<3)
goto aR
a4:al=1
fh=int32(*_u8(a,uint32(c)))
if fh==al{goto dw
}
d4=0
dx:aO=base.I32_wrap_i64(d4)&65535
l=Fn38022(m,16)
a=m.M
if l==0{goto dy
}
*_u16(a,uint32(l)+10)=uint16(aO)
*_u16(a,uint32(l)+8)=uint16(al)
*_i32(a,uint32(l)+4)=768
*_i32(a,uint32(l))=0
if aO!=0{goto dz
}
*_i32(a,uint32(l)+12)=0
dA:X=l
al:if c!=0{goto dB
}
dC: *_i32(a,uint32(X))=t
if cj!=0{am=X
cv=aJ
cw=al
goto aa
}
ao=0
e=X
aT=aJ
aU=al
goto p
aS:aK=Fn38022(m,base.I32_wrap_i64(dV))
a=m.M
if aK==0{aL=ck
goto t
}
cl=Fn38022(m,24)
a=m.M
if cl!=0{D=cl
cn=aK
goto aT
}
Fn38023(m,aK)
a=m.M
c=0
goto aU
aV:aM=l0+8
if aM!=0{goto dD
}
dE:goto x
dD: *_i32(a,uint32(aM)+4)=0
*_i32(a,uint32(aM))=14
goto dE
aW:if co!=0{goto dF
}
a8= *_i64(a,uint32(l1)+40)
g6= *_i64(a,uint32(l1)+32)
if 4294967295<uint64(g6){a9=a8
goto am
}
if uint64(a8)<4294967296{goto b
}
a9=a8
am:e5=int32(*_u8(a,uint32(c)))
if e5!=1{goto an
}
ba= *_i64(a,uint32(c)+16)
if 18446744073709551607<uint64(ba){goto an
}
dW=ba+8
g7= *_i64(a,uint32(c)+8)
if uint64(dW)<=uint64(g7){goto dG
}
an:e6=0
*_u8(a,uint32(c))=uint8(e6)
ao:g8= *_i64(a,uint32(l1)+32)
d2=g8
goto a2
dF:g5= *_i64(a,uint32(l1)+40)
a9=g5
goto am
dG:cp= *_i32(a,uint32(c)+4)
if cp==0{goto ao
}
*_i64(a,uint32(c)+16)=dW
*_i64(a,uint32(cp+base.I32_wrap_i64(ba)))=a9
goto ao
aX:g9= *_i64(a,uint32(l1)+40)
ax=g9
goto u
aZ:cq= *_i32(a,uint32(c)+4)
if cq==0{goto m
}
*_i64(a,uint32(c)+16)=dY
*_i64(a,uint32(cq+base.I32_wrap_i64(bb)))=dX
goto m
a0:e9=int32(*_u8(a,uint32(c)))
if e9!=1{goto ap
}
bc= *_i64(a,uint32(c)+16)
if 18446744073709551607<uint64(bc){goto ap
}
d0=bc+8
hd= *_i64(a,uint32(c)+8)
if uint64(d0)<=uint64(hd){goto dH
}
ap:fa=0
*_u8(a,uint32(c))=uint8(fa)
aq:goto a1
dH:cr= *_i32(a,uint32(c)+4)
if cr==0{goto aq
}
*_i64(a,uint32(c)+16)=d0
*_i64(a,uint32(cr+base.I32_wrap_i64(bc)))=dZ
goto aq
a3:cs= *_i32(a,uint32(c)+4)
if cs==0{goto b
}
*_i64(a,uint32(c)+16)=d3
*_i64(a,uint32(cs+base.I32_wrap_i64(bd)))=d2
goto b
a5: *_i32(a,uint32(aN)+4)=0
*_i32(a,uint32(aN))=20
goto a6
a7:fe=int32(*_u8(a,uint32(c)+1))
if fe==1{goto dI
}
dJ:Fn38023(m,c)
a=m.M
goto x
dI:ff= *_i32(a,uint32(c)+4)
Fn38023(m,ff)
a=m.M
goto dJ
a8:ak=t
dK:ct= *_i32(a,uint32(ak))
fg= *_i32(a,uint32(ak)+12)
Fn38023(m,fg)
a=m.M
Fn38023(m,ak)
a=m.M
if ct!=0{ak=ct
goto dK
}
goto j
dw:hf= *_i64(a,uint32(c)+16)
d4=hf
goto dx
dy:X=0
goto al
dz:cu=Fn37438(m,f,aO)
a=m.M
*_i32(a,uint32(l)+12)=cu
if cu!=0{goto dA
}
Fn38023(m,l)
a=m.M
X=0
goto al
dB:fi=int32(*_u8(a,uint32(c)+1))
if fi==1{goto dL
}
dM:Fn38023(m,c)
a=m.M
goto dC
dL:fj= *_i32(a,uint32(c)+4)
Fn38023(m,fj)
a=m.M
goto dM
di:aP=Fn38022(m,base.I32_wrap_i64(d5))
a=m.M
if aP==0{aQ=cx
goto ab
}
cy=Fn38022(m,24)
a=m.M
if cy!=0{E=cy
cA=aP
goto dj
}
Fn38023(m,aP)
a=m.M
d=0
goto dk
dl:aR=l0+8
if aR!=0{goto dN
}
dO:Z=am
goto k
dN: *_i32(a,uint32(aR)+4)=0
*_i32(a,uint32(aR))=14
goto dO
dm:cB= *_i32(a,uint32(d)+4)
if cB==0{goto ad
}
*_i64(a,uint32(d)+16)=d6
cC=cB+base.I32_wrap_i64(be)
fo=0
*_u8(a,uint32(cC)+1)=uint8(fo)
*_u8(a,uint32(cC))=uint8(fl)
goto ad
dn:cE= *_i32(a,uint32(d)+4)
if cE==0{goto af
}
*_i64(a,uint32(d)+16)=bg
base.MemoryCopy(m,cE+base.I32_wrap_i64(bf),int32(9309615),cD)
goto af
do:cF= *_i32(a,uint32(d)+4)
if cF==0{goto ah
}
*_i64(a,uint32(d)+16)=bh
*_u8(a,uint32(cF+base.I32_wrap_i64(d7)))=uint8(fr)
goto ah
dp:cH= *_i32(a,uint32(d)+4)
if cH==0{goto aj
}
*_i64(a,uint32(d)+16)=d8
cI=cH+base.I32_wrap_i64(bi)
fw=int32(uint32(cG)>>8)
*_u8(a,uint32(cI)+1)=uint8(fw)
*_u8(a,uint32(cI))=uint8(cG)
goto aj
dq:aS=l0+8
if aS!=0{goto dP
}
dQ:if d!=0{goto dR
}
dS:Z=am
goto k
dP: *_i32(a,uint32(aS)+4)=0
*_i32(a,uint32(aS))=20
goto dQ
dR:fy=int32(*_u8(a,uint32(d)+1))
if fy==1{goto dT
}
dU:Fn38023(m,d)
a=m.M
goto dS
dT:fz= *_i32(a,uint32(d)+4)
Fn38023(m,fz)
a=m.M
goto dU
dr:an=0
goto ak
ds:an=u
goto ak
dt:fB=int32(*_u8(a,uint32(d)+1))
if fB==1{goto dV
}
dW:Fn38023(m,d)
a=m.M
goto du
dV:fC= *_i32(a,uint32(d)+4)
Fn38023(m,fC)
a=m.M
goto dW
ci:aV=Fn38022(m,base.I32_wrap_i64(d9))
a=m.M
if aV==0{aW=cL
goto C
}
cM=Fn38022(m,24)
a=m.M
if cM!=0{F=cM
cO=aV
goto cj
}
Fn38023(m,aV)
a=m.M
b=0
goto ck
cl:aX=l0+8
if aX!=0{goto dX
}
dY:Z=e
goto k
dX: *_i32(a,uint32(aX)+4)=0
*_i32(a,uint32(aX))=14
goto dY
cm:cP=9844226
goto cn
co:cR= *_i32(a,uint32(b)+4)
if cR==0{goto E
}
*_i64(a,uint32(b)+16)=bk
base.MemoryCopy(m,cR+base.I32_wrap_i64(bj),cP,cQ)
goto E
cp:cS=int32(*_u16(a,uint32(l1)+8))
fG=int32(*_u8(a,uint32(b)))
if fG!=1{goto ar
}
bl= *_i64(a,uint32(b)+16)
if 18446744073709551613<uint64(bl){goto ar
}
ea=bl+2
hl= *_i64(a,uint32(b)+8)
if uint64(ea)<=uint64(hl){goto dZ
}
ar:fH=0
*_u8(a,uint32(b))=uint8(fH)
as:goto cq
dZ:cT= *_i32(a,uint32(b)+4)
if cT==0{goto as
}
*_i64(a,uint32(b)+16)=ea
cU=cT+base.I32_wrap_i64(bl)
fI=int32(uint32(cS)>>8)
*_u8(a,uint32(cU)+1)=uint8(fI)
*_u8(a,uint32(cU))=uint8(cS)
goto as
cr:cW=cV
goto cs
ct:aZ=cW
goto cu
cv:cX= *_i32(a,uint32(b)+4)
if cX==0{goto G
}
*_i64(a,uint32(b)+16)=eb
cY=cX+base.I32_wrap_i64(bm)
fL=int32(uint32(aZ)>>8)
*_u8(a,uint32(cY)+1)=uint8(fL)
*_u8(a,uint32(cY))=uint8(aZ)
goto G
cw:c0= *_i32(a,uint32(b)+4)
if c0==0{goto I
}
*_i64(a,uint32(b)+16)=ec
c1=c0+base.I32_wrap_i64(bn)
fO=int32(uint32(cZ)>>8)
*_u8(a,uint32(c1)+1)=uint8(fO)
*_u8(a,uint32(c1))=uint8(cZ)
goto I
cx:c4=99
goto cA
cy:c3=8
goto cz
cB:c6= *_i32(a,uint32(b)+4)
if c6==0{goto K
}
*_i64(a,uint32(b)+16)=ed
c7=c6+base.I32_wrap_i64(bo)
fR=int32(uint32(c5)>>8)
*_u8(a,uint32(c7)+1)=uint8(fR)
*_u8(a,uint32(c7))=uint8(c5)
goto K
cC:a0=48128
c8=8600
goto cD
cE:c9= *_i32(a,uint32(b)+4)
if c9==0{goto M
}
*_i64(a,uint32(b)+16)=ee
da=c9+base.I32_wrap_i64(bp)
fX=int32(uint32(a0)>>8)
*_u8(a,uint32(da)+1)=uint8(fX)
*_u8(a,uint32(da))=uint8(a0)
goto M
cF:dc= *_i32(a,uint32(b)+4)
if dc==0{goto O
}
*_i64(a,uint32(b)+16)=ef
dd=dc+base.I32_wrap_i64(bq)
f0=int32(uint32(db)>>8)
*_u8(a,uint32(dd)+1)=uint8(f0)
*_u8(a,uint32(dd))=uint8(db)
goto O
cG:hr= *_i64(a,uint32(l1)+40)
if uint64(hr)<20{de=0
goto cI
}
goto cH
cJ:df= *_i32(a,uint32(b)+4)
if df==0{goto Q
}
*_i64(a,uint32(b)+16)=eg
*_i32(a,uint32(df+base.I32_wrap_i64(br)))=de
goto Q
cK:if uint64(bs)<=4294967294{goto d0
}
d1:dg= -1
f4=int32(*_u8(a,uint32(b)))
if f4!=1{goto at
}
bt= *_i64(a,uint32(b)+16)
if 18446744073709551611<uint64(bt){goto at
}
eh=bt+4
hu= *_i64(a,uint32(b)+8)
if uint64(eh)<=uint64(hu){goto d2
}
at:f5=0
*_u8(a,uint32(b))=uint8(f5)
au:dk=dg
goto cQ
d0:ht= *_i64(a,uint32(l1)+40)
if uint64(ht)<4294967295{goto cM
}
goto d1
d2:dh= *_i32(a,uint32(b)+4)
if dh==0{goto au
}
*_i64(a,uint32(b)+16)=eh
*_i32(a,uint32(dh+base.I32_wrap_i64(bt)))=dg
goto au
cN:dj= *_i32(a,uint32(b)+4)
if dj==0{goto S
}
*_i64(a,uint32(b)+16)=ei
*_i32(a,uint32(dj+base.I32_wrap_i64(bu)))=di
goto S
cO:el=ej
goto cP
cR:dl= *_i32(a,uint32(b)+4)
if dl==0{goto U
}
*_i64(a,uint32(b)+16)=em
*_i32(a,uint32(dl+base.I32_wrap_i64(bv)))=dk
goto U
cS:ga=int32(*_u16(a,uint32(dm)+4))
dn=ga
goto cT
cU:dp= *_i32(a,uint32(b)+4)
if dp==0{goto W
}
*_i64(a,uint32(b)+16)=en
dq=dp+base.I32_wrap_i64(bw)
gd=int32(uint32(do)>>8)
*_u8(a,uint32(dq)+1)=uint8(gd)
*_u8(a,uint32(dq))=uint8(do)
goto W
cV:ds=0
goto cZ
cX:gf=int32(*_u16(a,uint32(ap)+10))
a2=a1+gf+4
goto cY
c0:dx=dt
goto c6
c1:dw=0
goto c5
c3:gi=int32(*_u16(a,uint32(aq)+10))
a4=a3+gi+4
goto c4
c7:dz= *_i32(a,uint32(b)+4)
if dz==0{goto Y
}
*_i64(a,uint32(b)+16)=eo
dA=dz+base.I32_wrap_i64(bx)
gl=int32(uint32(dy)>>8)
*_u8(a,uint32(dA)+1)=uint8(gl)
*_u8(a,uint32(dA))=uint8(dy)
goto Y
c8:gm=int32(*_u8(a,uint32(l0)+24))
if gm&8!=0{goto d3
}
dB= *_i32(a,uint32(l1)+56)
if dB!=0{goto d4
}
dC=0
d5:a5=dC&65535
d6:gp=int32(*_u8(a,uint32(b)))
if gp!=1{goto av
}
by= *_i64(a,uint32(b)+16)
if 18446744073709551613<uint64(by){goto av
}
ep=by+2
hz= *_i64(a,uint32(b)+8)
if uint64(ep)<=uint64(hz){goto d7
}
av:gq=0
*_u8(a,uint32(b))=uint8(gq)
aw:dF=int32(*_u16(a,uint32(l1)+60))
gs=int32(*_u8(a,uint32(b)))
if gs!=1{goto ax
}
bz= *_i64(a,uint32(b)+16)
if 18446744073709551613<uint64(bz){goto ax
}
eq=bz+2
hA= *_i64(a,uint32(b)+8)
if uint64(eq)<=uint64(hA){goto d8
}
ax:gt=0
*_u8(a,uint32(b))=uint8(gt)
ay:dI=int32(*_u16(a,uint32(l1)+64))
gv=int32(*_u8(a,uint32(b)))
if gv!=1{goto az
}
bA= *_i64(a,uint32(b)+16)
if 18446744073709551613<uint64(bA){goto az
}
er=bA+2
hB= *_i64(a,uint32(b)+8)
if uint64(er)<=uint64(hB){goto d9
}
az:gw=0
*_u8(a,uint32(b))=uint8(gw)
aA:gy= *_i32(a,uint32(l1)+68)
gz=int32(*_u8(a,uint32(b)))
if gz!=1{goto aB
}
bB= *_i64(a,uint32(b)+16)
if 18446744073709551611<uint64(bB){goto aB
}
es=bB+4
hC= *_i64(a,uint32(b)+8)
if uint64(es)<=uint64(hC){goto ea
}
aB:gA=0
*_u8(a,uint32(b))=uint8(gA)
aC:et=4294967295
eu= *_i64(a,uint32(l1)+72)
if uint64(et)<=uint64(eu){goto eb
}
ev=eu
ec:gB=int32(*_u8(a,uint32(b)))
if gB!=1{goto aD
}
bC= *_i64(a,uint32(b)+16)
if 18446744073709551611<uint64(bC){goto aD
}
ew=bC+4
hD= *_i64(a,uint32(b)+8)
if uint64(ew)<=uint64(hD){goto ed
}
aD:gC=0
*_u8(a,uint32(b))=uint8(gC)
aE:goto c9
d3:a5=0
goto d6
d4:gn=int32(*_u16(a,uint32(dB)+4))
dC=gn
goto d5
d7:dD= *_i32(a,uint32(b)+4)
if dD==0{goto aw
}
*_i64(a,uint32(b)+16)=ep
dE=dD+base.I32_wrap_i64(by)
gr=int32(uint32(a5)>>8)
*_u8(a,uint32(dE)+1)=uint8(gr)
*_u8(a,uint32(dE))=uint8(a5)
goto aw
d8:dG= *_i32(a,uint32(b)+4)
if dG==0{goto ay
}
*_i64(a,uint32(b)+16)=eq
dH=dG+base.I32_wrap_i64(bz)
gu=int32(uint32(dF)>>8)
*_u8(a,uint32(dH)+1)=uint8(gu)
*_u8(a,uint32(dH))=uint8(dF)
goto ay
d9:dJ= *_i32(a,uint32(b)+4)
if dJ==0{goto aA
}
*_i64(a,uint32(b)+16)=er
dK=dJ+base.I32_wrap_i64(bA)
gx=int32(uint32(dI)>>8)
*_u8(a,uint32(dK)+1)=uint8(gx)
*_u8(a,uint32(dK))=uint8(dI)
goto aA
ea:dL= *_i32(a,uint32(b)+4)
if dL==0{goto aC
}
*_i64(a,uint32(b)+16)=es
*_i32(a,uint32(dL+base.I32_wrap_i64(bB)))=gy
goto aC
eb:ev=et
goto ec
ed:dM= *_i32(a,uint32(b)+4)
if dM==0{goto aE
}
*_i64(a,uint32(b)+16)=ew
*_i32(a,uint32(dM+base.I32_wrap_i64(bC)))=base.I32_wrap_i64(ev)
goto aE
da:a6=l0+8
if a6!=0{goto ee
}
ef:if b!=0{goto eg
}
eh:Z=e
goto k
ee: *_i32(a,uint32(a6)+4)=0
*_i32(a,uint32(a6))=20
goto ef
eg:gE=int32(*_u8(a,uint32(b)+1))
if gE==1{goto ei
}
ej:Fn38023(m,b)
a=m.M
goto eh
ei:gF= *_i32(a,uint32(b)+4)
Fn38023(m,gF)
a=m.M
goto ej
db:hE= *_i64(a,uint32(b)+16)
ex=hE
goto dc
i:return 0
dd:gJ=int32(*_u8(a,uint32(b)+1))
if gJ==1{goto ek
}
el:Fn38023(m,b)
a=m.M
goto de
ek:gK= *_i32(a,uint32(b)+4)
Fn38023(m,gK)
a=m.M
goto el
df:if e!=0{goto em
}
en:G=a7
goto a
em:ar=e
eo:dN= *_i32(a,uint32(ar))
gL= *_i32(a,uint32(ar)+12)
Fn38023(m,gL)
a=m.M
Fn38023(m,ar)
a=m.M
if dN!=0{ar=dN
goto eo
}
goto en
Z:if e==0{goto aF
}
gP=Fn37410(m,l0,e,768)
a=m.M
gQ=m.ExcPending
if gQ!=0{goto i
}
if 0<=gP{goto aF
}
if e!=0{goto ep
}
eq:G=a7
goto a
dg:as=e
er:dP= *_i32(a,uint32(as))
gO= *_i32(a,uint32(as)+12)
Fn38023(m,gO)
a=m.M
Fn38023(m,as)
a=m.M
if dP!=0{as=dP
goto er
}
goto dh
aF:if e!=0{goto es
}
et:dS= *_i32(a,uint32(l1)+52)
if dS==0{goto aG
}
gT=int32(*_u8(a,uint32(l0)+24))
if gT&8!=0{goto aG
}
gU=Fn37410(m,l0,dS,l2)
a=m.M
gV=m.ExcPending
if gV!=0{goto i
}
if gU<0{goto j
}
aG:if Y!=0{goto q
}
gW=int32(*_u8(a,uint32(l0)+24))
if gW&8!=0{goto q
}
dT= *_i32(a,uint32(l1)+56)
if dT==0{goto q
}
gX=Fn37520(m,l0,dT)
a=m.M
gY=m.ExcPending
if gY!=0{goto i
}
if gX<0{goto j
}
q:G=aU
goto a
ep:at=e
eu:dQ= *_i32(a,uint32(at))
gR= *_i32(a,uint32(at)+12)
Fn38023(m,gR)
a=m.M
Fn38023(m,at)
a=m.M
if dQ!=0{at=dQ
goto eu
}
goto eq
es:au=e
ev:dR= *_i32(a,uint32(au))
gS= *_i32(a,uint32(au)+12)
Fn38023(m,gS)
a=m.M
Fn38023(m,au)
a=m.M
if dR!=0{au=dR
goto ev
}
goto et
ch:av=Z
ew:dU= *_i32(a,uint32(av))
gZ= *_i32(a,uint32(av)+12)
Fn38023(m,gZ)
a=m.M
Fn38023(m,av)
a=m.M
if dU!=0{av=dU
goto ew
}
goto B
goto B
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
