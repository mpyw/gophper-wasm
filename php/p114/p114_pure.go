//go:build !arm64 && !amd64

package p114
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p113"
"math"
"unsafe"
)
func Fn1140(m*base.Module,l0 int32){a:=m.M
var aI,aJ,aK,P,aL,aM,Q,aN,e,V,aO,aP,aQ,W,R,L int32
var aR,aS,aT,X,Y,aU,Z,N,aV,aW,aX,aY,aZ,a0,a1,a2 int32
var a3,a4,O,f,B,a5,a6,aa,a7,a8,S,b,a9,g,ba,ab int32
var bb,bc,bd,be,h,bf,ac,bg,bh,bi,T,c,bj,i,bk,ad int32
var bl,bm,bn,bo,j,bp,ae,bq,br,bs,U,d,bt,k,bu,af int32
var bv,bw,bx,by,l,bz,ag,bA,bB,bC,bD,C,bE,bF,ah,bG int32
var bH,bI,bJ,bK,bL,bM,bN,bO,bP,bQ,bR,bS,D,bT,n,bU int32
var ai,bV,bW,bX,bY,o,bZ,aj,b0,b1,b2,E,b3,p,b4,ak int32
var b5,b6,b7,b8,q,b9,al,ca,cb,cc,F,cd,r,ce,am,cf int32
var cg,ch,ci,s,cj,an,ck,cl,cm,G,cn,t,co,ao,cp,cq int32
var cr,cs,u,ct,ap,cu,cv,cw,H,cx,v,cy,aq,cz,cA,cB int32
var cC,w,cD,ar,cE,cF,cG,I,cH,x,cI,as,cJ,cK,cL,cM int32
var y,cN,at,cO,cP,cQ,J,cR,z,cS,au,cT,cU,cV,cW,A int32
var cX,av,cY,cZ,c0,c1,c2,K,c3,aw,ax,c4,c5,c6,c7,c8 int32
var c9 int32
var ay,az,aA,aB,aC,aD,aE,aF,aG,aH int64
aI=m.G0
aJ=m.G4
if aI-aJ<65536{goto B
}
aK=m.G0
m.G0=aK-32
P=l0-504
aL= *_i32(a,uint32(P))
if aL==0{goto c
}
Fn1136(m,P,0)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
Q= *_i32(a,uint32(P))
aN=m.G0
e=aN-16
m.G0=e
V=0
aO=Fn24343(m,e+8,Q,V,V)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if Q==0{goto y
}
if aO==0{goto y
}
*_i32(a,uint32(e)+4)=Q
Fn25180(m,e+4)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
y:W=e+8
R=int32(*_u16(a,uint32(W)+4))
if R==0{goto b
}
L= *_i32(a,uint32(W))
if L==0{goto b
}
aR= *_i32(a,uint32(L))
if aR!= -1059136595{goto b
}
aS=int32(*_u16(a,uint32(L)+24))
if uint32(aS)<uint32(R){goto b
}
aT=R-1
*_u16(a,uint32(L)+24)=uint16(aT)
b:m.G0=e+16
X=l0-44
Y= *_i32(a,uint32(X))
aU= *_i32(a,uint32(Y))
Z=aU-1
*_i32(a,uint32(Y))=Z
if Z==0{goto C
}
D:O=l0-496
f= *_i32(a,uint32(O))
B= *_i32(a,uint32(f)+24)
if B!=0{goto E
}
b=f
F: *_i32(a,uint32(f)+28)=0
a9= *_i32(a,uint32(b))
if a9!=0{goto G
}
H:T=l0-492
c= *_i32(a,uint32(T))
bj= *_i32(a,uint32(c))
if bj!=0{goto I
}
J:U=l0-488
d= *_i32(a,uint32(U))
bt= *_i32(a,uint32(d))
if bt!=0{goto K
}
L:Fn13803(m,l0-480)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
C= *_i32(a,uint32(l0-316))
if C==0{goto d
}
bE=int32(*_u8(a,uint32(C)+4))
if bE&64!=0{goto d
}
bF= *_i32(a,uint32(C))
ah=bF-1
*_i32(a,uint32(C))=ah
if ah!=0{goto d
}
Fn11415(m,C)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
d:bH= *_i32(a,uint32(T))
Fn13803(m,bH+40)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
bJ= *_i32(a,uint32(O))
Fn13803(m,bJ+40)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
bL= *_i32(a,uint32(U))
Fn13803(m,bL+32)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
bN= *_i32(a,uint32(O))
Fn11415(m,bN)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
bP= *_i32(a,uint32(T))
Fn11415(m,bP)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
bR= *_i32(a,uint32(U))
Fn11415(m,bR)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
D=l0-464
bT= *_i32(a,uint32(D))
if bT!=0{goto M
}
N:E=l0-444
b3= *_i32(a,uint32(E))
if b3!=0{goto O
}
P:F=l0-424
cd= *_i32(a,uint32(F))
if cd!=0{goto Q
}
R:G=l0-404
cn= *_i32(a,uint32(G))
if cn!=0{goto S
}
T:H=l0-384
cx= *_i32(a,uint32(H))
if cx!=0{goto U
}
V:I=l0-364
cH= *_i32(a,uint32(I))
if cH!=0{goto W
}
X:J=l0-344
cR= *_i32(a,uint32(J))
if cR!=0{goto Y
}
Z:Fn13803(m,l0-40)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
Fn13803(m,l0-24)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
K= *_i32(a,uint32(l0-8))
if K==0{goto c
}
c3= *_i32(a,uint32(K)+8)
aw=c3-1
*_i32(a,uint32(K)+8)=aw
ax=K+8
if aw==0{goto aa
}
c6= *_i32(a,uint32(K)+12)
if c6&-1008!=0{goto c
}
Fn13207(m,ax)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
c:Fn13600(m,l0)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
z:c9=m.G0
m.G0=c9+32
return
B:base.Wasm_trap_unreachable()
for{}
a:return
C:N=l0-320
aV= *_i32(a,uint32(N))
Fn13518(m,aV)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
aX= *_i32(a,uint32(N))
Fn13518(m,aX+28)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
aZ= *_i32(a,uint32(N))
Fn13313(m,aZ+56)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
a1= *_i32(a,uint32(N))
Fn11415(m,a1)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
a3= *_i32(a,uint32(X))
Fn11415(m,a3)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
goto D
E:a5=int32(*_u8(a,uint32(B)+4))
if a5&64!=0{S=f
goto A
}
a6= *_i32(a,uint32(B))
aa=a6-1
*_i32(a,uint32(B))=aa
if aa!=0{S=f
goto A
}
Fn11415(m,B)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
a8= *_i32(a,uint32(O))
S=a8
A: *_i32(a,uint32(f)+24)=0
b=S
goto F
G:g= *_i32(a,uint32(b)+12)
if g==0{goto e
}
ba= *_i32(a,uint32(g))
ab=ba-1
*_i32(a,uint32(g))=ab
if ab==0{goto ab
}
bc= *_i32(a,uint32(g)+4)
if bc&-1008!=0{goto e
}
Fn13207(m,g)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
e:Fn11603(m,b)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
h= *_i32(a,uint32(b)+16)
if h==0{goto f
}
bf= *_i32(a,uint32(h))
ac=bf-1
*_i32(a,uint32(h))=ac
if ac==0{goto ac
}
bh= *_i32(a,uint32(h)+4)
if bh&-1008!=0{goto f
}
Fn13207(m,h)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
f: *_i32(a,uint32(b)+16)=0
ay=0
*_i64(a,uint32(b)+8)=ay
*_i64(a,uint32(b))=ay
goto H
ab:Fn13596(m,g)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
goto e
ac:Fn13596(m,h)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
goto f
I:i= *_i32(a,uint32(c)+12)
if i==0{goto g
}
bk= *_i32(a,uint32(i))
ad=bk-1
*_i32(a,uint32(i))=ad
if ad==0{goto ad
}
bm= *_i32(a,uint32(i)+4)
if bm&-1008!=0{goto g
}
Fn13207(m,i)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
g:Fn11603(m,c)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
j= *_i32(a,uint32(c)+16)
if j==0{goto h
}
bp= *_i32(a,uint32(j))
ae=bp-1
*_i32(a,uint32(j))=ae
if ae==0{goto ae
}
br= *_i32(a,uint32(j)+4)
if br&-1008!=0{goto h
}
Fn13207(m,j)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
h: *_i32(a,uint32(c)+16)=0
az=0
*_i64(a,uint32(c)+8)=az
*_i64(a,uint32(c))=az
goto J
ad:Fn13596(m,i)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
goto g
ae:Fn13596(m,j)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
goto h
K:k= *_i32(a,uint32(d)+12)
if k==0{goto i
}
bu= *_i32(a,uint32(k))
af=bu-1
*_i32(a,uint32(k))=af
if af==0{goto af
}
bw= *_i32(a,uint32(k)+4)
if bw&-1008!=0{goto i
}
Fn13207(m,k)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
i:Fn11603(m,d)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
l= *_i32(a,uint32(d)+16)
if l==0{goto j
}
bz= *_i32(a,uint32(l))
ag=bz-1
*_i32(a,uint32(l))=ag
if ag==0{goto ag
}
bB= *_i32(a,uint32(l)+4)
if bB&-1008!=0{goto j
}
Fn13207(m,l)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
j: *_i32(a,uint32(d)+16)=0
aA=0
*_i64(a,uint32(d)+8)=aA
*_i64(a,uint32(d))=aA
goto L
af:Fn13596(m,k)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
goto i
ag:Fn13596(m,l)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
goto j
M:n= *_i32(a,uint32(l0-452))
if n==0{goto k
}
bU= *_i32(a,uint32(n))
ai=bU-1
*_i32(a,uint32(n))=ai
if ai==0{goto ah
}
bW= *_i32(a,uint32(n)+4)
if bW&-1008!=0{goto k
}
Fn13207(m,n)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
k:Fn11603(m,D)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
o= *_i32(a,uint32(l0-448))
if o==0{goto l
}
bZ= *_i32(a,uint32(o))
aj=bZ-1
*_i32(a,uint32(o))=aj
if aj==0{goto ai
}
b1= *_i32(a,uint32(o)+4)
if b1&-1008!=0{goto l
}
Fn13207(m,o)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
l: *_i32(a,uint32(D)+16)=0
aB=0
*_i64(a,uint32(D)+8)=aB
*_i64(a,uint32(D))=aB
goto N
ah:Fn13596(m,n)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
goto k
ai:Fn13596(m,o)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
goto l
O:p= *_i32(a,uint32(l0-432))
if p==0{goto m
}
b4= *_i32(a,uint32(p))
ak=b4-1
*_i32(a,uint32(p))=ak
if ak==0{goto aj
}
b6= *_i32(a,uint32(p)+4)
if b6&-1008!=0{goto m
}
Fn13207(m,p)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
m:Fn11603(m,E)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
q= *_i32(a,uint32(l0-428))
if q==0{goto n
}
b9= *_i32(a,uint32(q))
al=b9-1
*_i32(a,uint32(q))=al
if al==0{goto ak
}
cb= *_i32(a,uint32(q)+4)
if cb&-1008!=0{goto n
}
Fn13207(m,q)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
n: *_i32(a,uint32(E)+16)=0
aC=0
*_i64(a,uint32(E)+8)=aC
*_i64(a,uint32(E))=aC
goto P
aj:Fn13596(m,p)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
goto m
ak:Fn13596(m,q)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
goto n
Q:r= *_i32(a,uint32(l0-412))
if r==0{goto o
}
ce= *_i32(a,uint32(r))
am=ce-1
*_i32(a,uint32(r))=am
if am==0{goto al
}
cg= *_i32(a,uint32(r)+4)
if cg&-1008!=0{goto o
}
Fn13207(m,r)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
o:Fn11603(m,F)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
s= *_i32(a,uint32(l0-408))
if s==0{goto p
}
cj= *_i32(a,uint32(s))
an=cj-1
*_i32(a,uint32(s))=an
if an==0{goto am
}
cl= *_i32(a,uint32(s)+4)
if cl&-1008!=0{goto p
}
Fn13207(m,s)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
p: *_i32(a,uint32(F)+16)=0
aD=0
*_i64(a,uint32(F)+8)=aD
*_i64(a,uint32(F))=aD
goto R
al:Fn13596(m,r)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
goto o
am:Fn13596(m,s)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
goto p
S:t= *_i32(a,uint32(l0-392))
if t==0{goto q
}
co= *_i32(a,uint32(t))
ao=co-1
*_i32(a,uint32(t))=ao
if ao==0{goto an
}
cq= *_i32(a,uint32(t)+4)
if cq&-1008!=0{goto q
}
Fn13207(m,t)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
q:Fn11603(m,G)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
u= *_i32(a,uint32(l0-388))
if u==0{goto r
}
ct= *_i32(a,uint32(u))
ap=ct-1
*_i32(a,uint32(u))=ap
if ap==0{goto ao
}
cv= *_i32(a,uint32(u)+4)
if cv&-1008!=0{goto r
}
Fn13207(m,u)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
r: *_i32(a,uint32(G)+16)=0
aE=0
*_i64(a,uint32(G)+8)=aE
*_i64(a,uint32(G))=aE
goto T
an:Fn13596(m,t)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
goto q
ao:Fn13596(m,u)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
goto r
U:v= *_i32(a,uint32(l0-372))
if v==0{goto s
}
cy= *_i32(a,uint32(v))
aq=cy-1
*_i32(a,uint32(v))=aq
if aq==0{goto ap
}
cA= *_i32(a,uint32(v)+4)
if cA&-1008!=0{goto s
}
Fn13207(m,v)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
s:Fn11603(m,H)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
w= *_i32(a,uint32(l0-368))
if w==0{goto t
}
cD= *_i32(a,uint32(w))
ar=cD-1
*_i32(a,uint32(w))=ar
if ar==0{goto aq
}
cF= *_i32(a,uint32(w)+4)
if cF&-1008!=0{goto t
}
Fn13207(m,w)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
t: *_i32(a,uint32(H)+16)=0
aF=0
*_i64(a,uint32(H)+8)=aF
*_i64(a,uint32(H))=aF
goto V
ap:Fn13596(m,v)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
goto s
aq:Fn13596(m,w)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
goto t
W:x= *_i32(a,uint32(l0-352))
if x==0{goto u
}
cI= *_i32(a,uint32(x))
as=cI-1
*_i32(a,uint32(x))=as
if as==0{goto ar
}
cK= *_i32(a,uint32(x)+4)
if cK&-1008!=0{goto u
}
Fn13207(m,x)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
u:Fn11603(m,I)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
y= *_i32(a,uint32(l0-348))
if y==0{goto v
}
cN= *_i32(a,uint32(y))
at=cN-1
*_i32(a,uint32(y))=at
if at==0{goto as
}
cP= *_i32(a,uint32(y)+4)
if cP&-1008!=0{goto v
}
Fn13207(m,y)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
v: *_i32(a,uint32(I)+16)=0
aG=0
*_i64(a,uint32(I)+8)=aG
*_i64(a,uint32(I))=aG
goto X
ar:Fn13596(m,x)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
goto u
as:Fn13596(m,y)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
goto v
Y:z= *_i32(a,uint32(l0-332))
if z==0{goto w
}
cS= *_i32(a,uint32(z))
au=cS-1
*_i32(a,uint32(z))=au
if au==0{goto at
}
cU= *_i32(a,uint32(z)+4)
if cU&-1008!=0{goto w
}
Fn13207(m,z)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
w:Fn11603(m,J)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
A= *_i32(a,uint32(l0-328))
if A==0{goto x
}
cX= *_i32(a,uint32(A))
av=cX-1
*_i32(a,uint32(A))=av
if av==0{goto au
}
cZ= *_i32(a,uint32(A)+4)
if cZ&-1008!=0{goto x
}
Fn13207(m,A)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
x: *_i32(a,uint32(J)+16)=0
aH=0
*_i64(a,uint32(J)+8)=aH
*_i64(a,uint32(J))=aH
goto Z
at:Fn13596(m,z)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
goto w
au:Fn13596(m,A)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
goto x
aa:Fn13596(m,ax)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
Fn13600(m,l0)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
goto z
goto z
}
func Fn1394(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,bQ,bR,bS,f,bT,bU,aT,aU,bV,bW,bX,h,bY,l,au int32
var bZ,n,b0,o,b1,p,b2,q,b3,c,b4,aV,aW,b5,aX,b6 int32
var aY,aZ,av,b7,a0,Y,b8,a1,aw,b9,ax,i,ay,ca,O,cb int32
var cc,a2,cd,ce,cf,cg,a3,ch,ci,cj,ck,a4,cl,cm,cn,Z int32
var co,az,cp,aa,R,a5,b,cq,cr,ab,P,cs,a6,a7,a8,ct int32
var C,cu,cv,cw,cx,cy,cz,cA,aA,a9,cB,cC,cD,cE,ac,cF int32
var cG,ba,aB,aC,bb,cH,cI,cJ,cK,cL,cM,aD,bc,cN,ad,aE int32
var bd,aF,be,aG,cO,ae,af,cP,bf,bg,bh,cQ,bi,bj,cR,bk int32
var bl,cS,aH,bm,cT,ag,Q,ah,aI,A,ai,bn,bo,aj,ak,al int32
var am,an,aJ,bp,cU,cV,cW,bq,br,aK,S,cX,cY,bs,T,cZ int32
var c0,d,D,g,E,F,G,H,I,J,K,L,N,bt,c1,bu int32
var c2,c3,c4,c5,c6,bv,ao,c7,bw,U,c8,c9,r,aL,da,db int32
var aM,dc,bx,ap,by,bz,dd,de,df,dg,aq,dh,di,dj,aN,dk int32
var dl,dm,V,dn,do,dp,dq,dr,W,bA,aO,bB,ar,bC,bD,ds int32
var bE,dt,du,dv,bF,bG,aP,bH,as,aQ,bI,bJ,X,dw,aR,dx int32
var bK,bL,dy,dz,dA,dB,dC,bM,at,dD,dE,j,t,u,k,v int32
var w,x,y,z,s,dF,dG,dH,bN,bO,dI,dJ,bP,dK,dL,dM int32
var dN,aS int32
var B int64
_,_,_,_,_,_,_,_,_=bY,bZ,b0,b1,b2,cb,cX,cZ,dD
e=0
bQ=m.G0
bR=m.G4
if bQ-bR<65536{goto q
}
bS=m.G0
f=bS-80
m.G0=f
bT= *_i32(a,uint32(l0)+28)
if bT!=0{goto r
}
aT= *_i32(a,uint32(l0)+16)
aU= *_i32(a,uint32(aT-16))
if aU==0{goto s
}
h= *_i32(a,uint32(aU))
bY=28160004
l= *(*int32)(unsafe.Add(a,_consts[0]))
au=0
*(*int32)(unsafe.Add(a,_consts[0]))=au
bZ=28159992
n= *(*int32)(unsafe.Add(a,_consts[1]))
*(*int32)(unsafe.Add(a,_consts[1]))=au
b0=28160008
o= *(*int32)(unsafe.Add(a,_consts[2]))
*(*int32)(unsafe.Add(a,_consts[2]))=au
b1=28160012
p= *(*int32)(unsafe.Add(a,_consts[3]))
*(*int32)(unsafe.Add(a,_consts[3]))=0
b2=28160000
q= *(*int32)(unsafe.Add(a,_consts[4]))
*(*int32)(unsafe.Add(a,_consts[4]))=1
b3= *(*int32)(unsafe.Add(a,_consts[5]))
c=m.T0[b3].(func(*base.Module,int32)int32)(m,64)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
if c!=0{goto t
}
u:aV=172
*_i32(a,uint32(c)+8)=aV
*_i32(a,uint32(c)+4)=aV
*_i32(a,uint32(c))=0
aW= *_i32(a,uint32(h))
if aW!=0{goto v
}
w:b6=0
*_u8(a,uint32(f)+72)=uint8(b6)
e:ax=m.G0
i=ax+ -64
m.G0=i
if h==0{j=c
t=l1
u=i
k=f
v=e
w=l
x=n
y=o
z=p
s=q
goto b
}
ay= *_i32(a,uint32(h)+44)
if ay==0{goto x
}
a2= *_i32(a,uint32(ay)+56)
if a2==0{goto y
}
cf= *_i32(a,uint32(h)+48)
if cf!=0{d=c
D=l1
g=h
E=i
F=f
G=e
H=e
I=l
J=n
K=o
L=p
N=q
goto c
}
*_i32(a,uint32(i)+60)=0
cg= *_i32(a,uint32(h)+72)
a3=Fn15467(m,a2,cg,ax+-4)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
if a3<0{goto z
}
if a3!=0{goto A
}
az=h+48
B:cp= *_i32(a,uint32(h)+44)
aa= *_i32(a,uint32(cp)+52)
R= *_i32(a,uint32(i)+60)
if aa|R==0{ag=e
goto f
}
a5=0
b=Fn15306(m,a5,a5)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
if b==0{ag=e
goto f
}
cr= *_i32(a,uint32(b)+32)
if cr!=0{goto C
}
ab=0
*_i32(a,uint32(b)+288)=ab
*_i64(a,uint32(b)+360)=4294967300
*_i32(a,uint32(b)+276)=2
*_i32(a,uint32(b)+16)=ab
*_i32(a,uint32(b)+268)=ab
*_i32(a,uint32(b)+104)=ab
*_i32(a,uint32(b)+208)=1
D:P=Fn15470(m,R)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
if P!=0{goto E
}
a6=R
F:if a6==0{goto G
}
bm=e
H:Fn15304(m,b)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
ag=bm
f:Q=c
ah=l1
aI=h
A=i
ai=f
bn=e
bo=e
aj=l
ak=n
al=o
am=p
an=q
aJ=ag
I: *_i32(a,uint32(az))=aJ
bp= *_i32(a,uint32(A)+60)
if bp!=0{goto J
}
bq=aJ
K:if bq!=0{d=Q
D=ah
g=aI
E=A
F=ai
G=bn
H=bo
I=aj
J=ak
K=al
L=am
N=an
goto c
}
br= *_i32(a,uint32(aI)+44)
aK= *_i32(a,uint32(br)+56)
if aK!=0{goto L
}
bs= *_i32(a,uint32(br)+52)
*_i32(a,uint32(A)+16)=bs
T=0
cZ=Fn15486(m,Q,T,517,2,bs,T,T,T,9829356,A+16)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
j=Q
t=ah
u=A
k=ai
v=T
w=aj
x=ak
y=al
z=am
s=an
b:m.G0=u- -64
dF=int32(*_u8(a,uint32(k)+72))
if dF==1{goto M
}
N:if v!=0{goto O
}
bN=2
P: *_i32(a,uint32(t)+8)=bN
*(*int32)(unsafe.Add(a,_consts[0]))=w
*(*int32)(unsafe.Add(a,_consts[1]))=x
*(*int32)(unsafe.Add(a,_consts[2]))=y
*(*int32)(unsafe.Add(a,_consts[3]))=z
*(*int32)(unsafe.Add(a,_consts[4]))=s
if s==0{goto Q
}
R:if j!=0{goto S
}
T:aS=k
h:m.G0=aS+80
return
q:base.Wasm_trap_unreachable()
for{}
r:Fn11501(m)
a=m.M
bU=m.ExcPending
if bU==0{aS=f
goto h
}
a:return
s:bV= *_i32(a,uint32(aT)+16)
bW= *_i32(a,uint32(bV)+4)
*_i32(a,uint32(f))=bW
Fn13876(m,0,9202913,f)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
aS=f
goto h
t:B=0
*_i64(a,uint32(c)+24)=B
*_i64(a,uint32(c)+56)=B
*_i64(a,uint32(c)+48)=B
*_i64(a,uint32(c)+40)=B
*_i64(a,uint32(c)+32)=B
*_i64(a,uint32(c)+16)=B
*_i64(a,uint32(c)+8)=B
*_i64(a,uint32(c))=B
*_i32(a,uint32(c)+28)=4
goto u
U:aY=int32(*_u8(a,uint32(aX)+24))
aZ=2
*_u8(a,uint32(f)+72)=uint8(base.B2i32(aY==aZ))
if aY!=aZ{goto e
}
av=0
Fn13253(m,f+16,av,av,av)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
if h==0{goto i
}
a0= *_i32(a,uint32(h)+12)
if a0==0{goto i
}
Y=a0
V:b8= *_i32(a,uint32(Y)+4)
if b8==1{goto W
}
a1= *_i32(a,uint32(Y)+24)
if a1!=0{Y=a1
goto V
}
i:aw=0
X:if aw==0{goto e
}
Fn1586(m,f+16,aw)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
goto e
v:b5= *_i32(a,uint32(aW)+8)
aX= *_i32(a,uint32(b5)+4)
if aX!=0{goto U
}
goto w
W:aw=Y
goto X
A:dC= *_i32(a,uint32(h)+44)
bM= *_i32(a,uint32(dC)+56)
*_i32(a,uint32(i)+48)=bM
at=0
dD=Fn15486(m,c,at,517,2,bM,at,at,at,9829310,ax+-16)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
j=c
t=l1
u=i
k=f
v=e
w=l
x=n
y=o
z=p
s=q
goto b
c:bt= *_i32(a,uint32(g)+64)
if bt!=0{goto Y
}
Z:bu= *_i32(a,uint32(g)+68)
if bu!=0{goto aa
}
ab:c3=Fn15534(m,d,g)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
c5=Fn15530(m,d,g)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
if c5==0{j=d
t=D
u=E
k=F
v=H
w=I
x=J
y=K
z=L
s=N
goto b
}
if g==0{goto j
}
bv= *_i32(a,uint32(g)+12)
if bv==0{goto j
}
ao=bv
ac:c7= *_i32(a,uint32(ao)+4)
if c7==1{goto ad
}
bw= *_i32(a,uint32(ao)+24)
if bw!=0{ao=bw
goto ac
}
j:U=0
ae:if g==0{X=G
goto d
}
if U==0{X=G
goto d
}
c8= *_i32(a,uint32(g)+44)
if c8==0{goto af
}
ag:r=U
aL=1
k:da=Fn15528(m,d,g,r)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
aM=da&aL
dc= *_i32(a,uint32(r)+4)
if dc==1{goto ah
}
as=aM
ai:if r==U{X=as
goto d
}
aQ=r
aj:bI= *_i32(a,uint32(aQ)+24)
if bI!=0{r=bI
aL=as
goto k
}
bJ= *_i32(a,uint32(aQ)+20)
if bJ!=U{aQ=bJ
goto aj
}
X=as
d:if d==0{j=d
t=D
u=E
k=F
v=H
w=I
x=J
y=K
z=L
s=N
goto b
}
dw=int32(*_u8(a,uint32(d)+28))
if dw&2!=0{goto ak
}
bK=0
bL=H
al: *_i32(a,uint32(d)+36)=1
*_i32(a,uint32(d)+32)=g
dy= *_i32(a,uint32(g)+68)
Fn15180(m,dy,10366,d)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
dA=int32(*_u8(a,uint32(d)+28))
if dA&2!=0{goto am
}
an:dB= *_i32(a,uint32(d)+36)
j=d
t=D
u=E
k=F
v=c3&X&dB
w=I
x=J
y=K
z=L
s=N
goto b
x:ca= *_i32(a,uint32(h)+48)
if ca!=0{d=c
D=l1
g=h
E=i
F=f
G=e
H=e
I=l
J=n
K=o
L=p
N=q
goto c
}
O=0
*_i32(a,uint32(i))=O
cb=Fn15486(m,c,O,522,2,O,O,O,O,9832733,i)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
j=c
t=l1
u=i
k=f
v=e
w=l
x=n
y=o
z=p
s=q
goto b
y:cd= *_i32(a,uint32(ay)+52)
if cd==0{d=c
D=l1
g=h
E=i
F=f
G=e
H=e
I=l
J=n
K=o
L=p
N=q
goto c
}
ce= *_i32(a,uint32(h)+48)
if ce!=0{d=c
D=l1
g=h
E=i
F=f
G=e
H=e
I=l
J=n
K=o
L=p
N=q
goto c
}
*_i32(a,uint32(i)+60)=0
az=h+48
goto B
z:if c!=0{goto ao
}
Z=0
Fn15147(m,Z,Z,Z,23,Z)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
j=c
t=l1
u=i
k=f
v=e
w=l
x=n
y=o
z=p
s=q
goto b
ao:ci=int32(*_u8(a,uint32(c)+28))
if ci&2!=0{goto ap
}
a4=0
cl= *_i32(a,uint32(c)+4)
cm= *_i32(a,uint32(c))
Fn15147(m,a4,cl,cm,23,a4)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
j=c
t=l1
u=i
k=f
v=e
w=l
x=n
y=o
z=p
s=q
goto b
ap:cj= *_i32(a,uint32(c))
Fn15273(m,cj)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
j=c
t=l1
u=i
k=f
v=e
w=l
x=n
y=o
z=p
s=q
goto b
C:if b==0{goto aq
}
*_i32(a,uint32(b)+288)=1
*_i32(a,uint32(b)+360)=4
*_i32(a,uint32(b)+208)=1
*_i32(a,uint32(b)+364)=0
aq:goto D
E:a6=0
goto F
G:a7= *_i32(a,uint32(b))
if a7==0{goto l
}
a8= *_i32(a,uint32(a7)+16)
if a8==0{goto l
}
ct= *_i32(a,uint32(b)+4)
C=m.T0[a8].(func(*base.Module,int32,int32,int32)int32)(m,ct,aa,P)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
if C!=0{goto ar
}
l:Fn15304(m,b)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
if P==0{ag=e
goto f
}
cw= *(*int32)(unsafe.Add(a,_consts[6]))
m.T0[cw].(func(*base.Module,int32))(m,P)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
Q=c
ah=l1
aI=h
A=i
ai=f
bn=e
bo=e
aj=l
ak=n
al=o
am=p
an=q
aJ=0
goto I
ar:cy= *_i32(a,uint32(C)+4)
if cy==0{goto as
}
cz= *(*int32)(unsafe.Add(a,_consts[6]))
m.T0[cz].(func(*base.Module,int32))(m,P)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
at:aA=0
if C!=0{goto au
}
a9=aA
av:if a9==0{goto aw
}
cD=Fn15192(m,b,C)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
if 0<=cD{goto ax
}
bk=C
bl=aA
ay:Fn15292(m,bk)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
aH=bl
m:bm=aH
goto H
as: *_i32(a,uint32(C)+4)=P
goto at
au:a9=b
goto av
aw:Fn15278(m,b,115,0)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
Fn15292(m,C)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
aH=0
goto m
ax:ac=Fn15365(m,9433393)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
*_i32(a,uint32(b)+8)=ac
if ac==0{goto az
}
*_i32(a,uint32(ac)+92)=64
ba=8926596
if aa!=0{goto aA
}
aB=ba
aB:if R!=0{goto aC
}
aC=8926596
aD:bb=Fn15357(m,ac,ba,aB,aC)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
cI= *_i32(a,uint32(b)+8)
*_i32(a,uint32(cI)+48)=bb
if bb==0{goto aE
}
Fn15231(m,b,aB,aC)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
aD= *_i32(a,uint32(b)+8)
bc=0
cN= *_i32(a,uint32(b)+12)
if cN==bc{aG=bc
goto n
}
ad= *_i32(a,uint32(aD)+48)
aE=0
*_i32(a,uint32(aD)+48)=aE
if ad==aE{aG=aE
goto n
}
*_i32(a,uint32(ad)+32)=0
bd= *_i32(a,uint32(ad)+12)
if bd!=0{goto aF
}
aG:aG=ad
n:Fn15366(m,aD)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
*_i32(a,uint32(b)+8)=0
ae=aG
o:af= *_i32(a,uint32(b)+40)
if af<=0{goto aH
}
bf=1
bg=af-bf
*_i32(a,uint32(b)+40)=bg
bh= *_i32(a,uint32(b)+48)
if af!=bf{goto aI
}
bi=0
aJ: *_i32(a,uint32(b)+36)=bi
bj=bh+bg<<2
cR= *_i32(a,uint32(bj))
*_i32(a,uint32(bj))=0
bk=cR
bl=ae
goto ay
az:Fn15273(m,b)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
ae=aA
goto o
aA:aB=aa
goto aB
aC:aC=R
goto aD
aE:Fn15273(m,b)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
cK= *_i32(a,uint32(b)+8)
Fn15366(m,cK)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
ae=0
goto o
aF:aF=bd
aK: *_i32(a,uint32(aF)+32)=0
be= *_i32(a,uint32(aF)+24)
if be!=0{aF=be
goto aK
}
goto aG
aH:Fn15292(m,0)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
aH=ae
goto m
aI:cQ= *_i32(a,uint32(bh+af<<2-8))
bi=cQ
goto aJ
J:cU= *(*int32)(unsafe.Add(a,_consts[6]))
m.T0[cU].(func(*base.Module,int32))(m,bp)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
cW= *_i32(a,uint32(az))
bq=cW
goto K
L: *_i32(a,uint32(A)+32)=aK
S=0
cX=Fn15486(m,Q,S,517,2,aK,S,S,S,9829356,A+32)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
j=Q
t=ah
u=A
k=ai
v=S
w=aj
x=ak
y=al
z=am
s=an
goto b
Y:Fn15165(m,bt,10361)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
*_i32(a,uint32(g)+64)=0
goto Z
aa:Fn15165(m,bu,10364)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
*_i32(a,uint32(g)+68)=0
goto ab
ad:U=ao
goto ae
af:c9= *_i32(a,uint32(g)+48)
if c9==0{X=G
goto d
}
goto ag
ah:bx= *_i32(a,uint32(r)+44)
if bx!=0{goto aL
}
aO=aM
aM:bB= *_i32(a,uint32(r)+48)
if bB!=0{goto aN
}
aP=aO
aO:bH= *_i32(a,uint32(r)+12)
if bH!=0{r=bH
aL=aP
goto k
}
as=aP
goto ai
aL:ap=bx
by=aM
aP:bz= *_i32(a,uint32(ap)+12)
if bz==0{goto aQ
}
df=Fn15371(m,g,bz,0)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
aq=df
aR:if aq==0{goto aS
}
do=Fn15521(m,d,g,r,ap,aq)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
dq= *(*int32)(unsafe.Add(a,_consts[6]))
m.T0[dq].(func(*base.Module,int32))(m,aq)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
W=do&by
g:bA= *_i32(a,uint32(ap)+24)
if bA!=0{ap=bA
by=W
goto aP
}
aO=W
goto aM
aQ:dd=Fn15578(m,9844351)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
aq=dd
goto aR
aS:if d!=0{goto aT
}
V=0
Fn15147(m,V,V,V,23,V)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
W=V
goto g
aT:dh=int32(*_u8(a,uint32(d)+28))
if dh&2!=0{goto aU
}
aN=0
dk= *_i32(a,uint32(d)+4)
dl= *_i32(a,uint32(d))
Fn15147(m,aN,dk,dl,23,aN)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
W=aN
goto g
aU:di= *_i32(a,uint32(d))
Fn15273(m,di)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
W=0
goto g
aN:ar=bB
bC=aO
aV:bD= *_i32(a,uint32(r)+36)
if bD!=0{goto aW
}
bE=0
aX:dt= *_i32(a,uint32(ar)+8)
du=Fn15523(m,d,g,r,bE,ar,dt)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
bF=du&bC
bG= *_i32(a,uint32(ar))
if bG!=0{ar=bG
bC=bF
goto aV
}
aP=bF
goto aO
aW:ds= *_i32(a,uint32(bD)+12)
bE=ds
goto aX
ak:aR= *_i32(a,uint32(d))
dx= *_i32(a,uint32(aR)+36)
*_i32(a,uint32(aR)+36)=0
bK=dx
bL=aR
goto al
am: *_i32(a,uint32(bL)+36)=bK
goto an
M:Fn1588(m,k+16)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
Fn13313(m,k+16)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
goto N
O:bN=3
goto P
Q: *(*int32)(unsafe.Add(a,_consts[7]))=1
goto R
S:bO= *_i32(a,uint32(j)+52)
if bO!=0{goto aY
}
aZ:bP= *_i32(a,uint32(j)+24)
if bP!=0{goto a0
}
p:dM= *(*int32)(unsafe.Add(a,_consts[6]))
m.T0[dM].(func(*base.Module,int32))(m,j)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
goto T
aY:dI= *(*int32)(unsafe.Add(a,_consts[6]))
m.T0[dI].(func(*base.Module,int32))(m,bO)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
goto aZ
a0:dK= *(*int32)(unsafe.Add(a,_consts[6]))
m.T0[dK].(func(*base.Module,int32))(m,bP)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
goto p
goto p
}
func Fn4434(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var U,bH,bI,bJ,b,ay,V,az,aA,W,aB,aC,bK,bL,aD,bM int32
var i,bN,bO,bP,bQ,bR,bS,bT,bU,bV,bW,bX,aE,bY,X,aF int32
var bZ,aG,b0,b1,b2,b3,x,b4,b5,aH,c,G,Y,r,aI,Z int32
var b6,aa,ab,aJ,b7,b8,b9,ca,cb,aK,aL,H,aM,aN,d,ac int32
var ad,aO,f,aP,s,ae,aQ,y,aR,aS,aT,af,cc,cd,ce,cf int32
var cg,ch,ci,ag,ah,aU,aV,I,t,aW,aX,cj,J,ck,cl,cm int32
var ai,aj,aY,aZ,ak,a0,a1,cn,a2,a3,K,l,j,n,e,k int32
var co,a4,cp,cq,al,cr,am,a5,z,o,a6,cs,a7,ct,an,g int32
var A,a8,h,a9,u,ba,bb,bc,ao,bd,ap,be,L,aq,bf,bg int32
var bh,v,w,bi,cu,cv,cw,cx,bj,bk,bl,bm,N,bn,ar,bo int32
var as,at,bp,bq,cy,au,br,bs,av,bt,bu,bv,cz,p,q int32
var aw,bw,bx,by float64
var cA,bz,O,cB,cC,bA,cD,bB,cE,bC,bD,B,P,Q,R,S int64
var C,D,E,ax,bE,F,T,bF int64
var bG,cF,cG,cH float32
_,_,_,_,_=cu,cv,cw,cx,cy
U=0
bH=m.G0
bI=m.G4
if bH-bI<65536{goto r
}
bJ=m.G0
b=bJ-528
m.G0=b
switch l4{case 0:p=U
q=b
goto e
case 1:goto s
default:}
if l2!=1{goto j
}
b2= *_i32(a,uint32(l1))
if b2!=0{goto j
}
b3= *_i32(a,uint32(l3))
p=b3
q=b
e:m.G0=q+528
return p
r:base.Wasm_trap_unreachable()
for{}
s:if l2==0{goto k
}
if l5==0{goto k
}
ay=l2
t:V=ay-1
az=V<<2
aA= *_i32(a,uint32(l0+az))
W= *_i32(a,uint32(l3))
aB= *_i32(a,uint32(l1+az))
*_i32(a,uint32(b)+12)=aB
*_i32(a,uint32(b)+8)=aA
*_i32(a,uint32(b)+4)=0
aC= *_i32(a,uint32(W)+40)
if aC!=0{goto u
}
aD=8
bM= *_i32(a,uint32(W)+32)
i=m.T0[bM].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,b+aD,b+12,b+16,aD,b+4)
a=m.M
bN=m.ExcPending
if bN!=0{goto d
}
if i==0{goto c
}
bO= *_i32(a,uint32(b)+16)
if bO== -1{goto b
}
if i==1{goto c
}
bP= *_i32(a,uint32(b)+20)
if bP== -1{goto b
}
if i==2{goto c
}
bQ= *_i32(a,uint32(b)+24)
if bQ== -1{goto b
}
if i==3{goto c
}
bR= *_i32(a,uint32(b)+28)
if bR== -1{goto b
}
if i==4{goto c
}
bS= *_i32(a,uint32(b)+32)
if bS== -1{goto b
}
if i==5{goto c
}
bT= *_i32(a,uint32(b)+36)
if bT== -1{goto b
}
if i==6{goto c
}
bU= *_i32(a,uint32(b)+40)
if bU== -1{goto b
}
if i==7{goto c
}
bV= *_i32(a,uint32(b)+44)
if bV== -1{goto b
}
c:bW= *_i32(a,uint32(b)+12)
if bW==0{goto l
}
v:bX= *_i32(a,uint32(W)+32)
aE=m.T0[bX].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,b+8,b+12,b+16,128,b+4)
a=m.M
bY=m.ExcPending
if bY!=0{goto d
}
if aE!=0{goto w
}
x:b0= *_i32(a,uint32(b)+12)
if b0!=0{goto v
}
l:if V!=0{ay=V
goto t
}
k:b1= *_i32(a,uint32(l3))
p=b1
q=b
goto e
b:p=0
q=b
goto e
u:bK=m.T0[aC].(func(*base.Module,int32,int32)int32)(m,aA,aB)
a=m.M
bL=m.ExcPending
if bL!=0{goto d
}
if bK==0{goto b
}
goto l
d:return 0
w:X=b+16
aF=aE
y:bZ= *_i32(a,uint32(X))
if bZ== -1{goto b
}
aG=aF-1
if aG!=0{X=X+4
aF=aG
goto y
}
goto x
j:x=l4<<5
if 32769<=uint32(x){goto z
}
aH=b-(x+15)&-16
m.G0=aH
c=aH
A:G=U
Y=U
aw=float64(0)
B:r=c+G<<5
aI=0
*_i32(a,uint32(r)+24)=aI
*_i64(a,uint32(r)+16)=0
Z= *_i32(a,uint32(l3+Y<<2))
*_i32(a,uint32(r))=Z
if l2==aI{goto m
}
b6= *_i32(a,uint32(Z)+40)
if b6==0{goto m
}
aa=l0
ab=l1
aJ=l2
C:b7= *_i32(a,uint32(aa))
b8= *_i32(a,uint32(ab))
b9= *_i32(a,uint32(Z)+40)
ca=m.T0[b9].(func(*base.Module,int32,int32)int32)(m,b7,b8)
a=m.M
cb=m.ExcPending
if cb!=0{goto d
}
if ca==0{goto D
}
E:aK=4
aL=aJ-1
if aL!=0{aa=aa+aK
ab=ab+aK
aJ=aL
goto C
}
m:if l6!=0{goto F
}
bG=float32(1)
G: *_f32(a,uint32(r)+28)=bG
H=G+1
H:aM=Y+1
if aM!=l4{G=H
Y=aM
aw=base.F64_add(aw,float64(1))
goto B
}
if l2==0{L=H
goto n
}
aN=l2
d=H
I:ac=aN-1
if d==0{goto J
}
ad=2
aO=ac<<(uint(ad)%32)
f= *_i32(a,uint32(l0+aO))
aP=3
s= *_i32(a,uint32(l1+aO))
ae=f+ad
aQ=s-ad
y=c
aR=d
K:aS=y+8
*_i32(a,uint32(aS))=s
aT=y+4
*_i32(a,uint32(aT))=f
af= *_i32(a,uint32(y))
if af==23248256{goto L
}
if af==23247400{goto M
}
if uint32(s)<2{goto a
}
if af!=23247448{goto a
}
ch=int32(*_u8(a,uint32(f)))
if ch!=255{goto a
}
ci=int32(*_u8(a,uint32(f)+1))
if ci!=254{goto a
}
ag=ae
ah=aQ
o: *_i32(a,uint32(aT))=ag
*_i32(a,uint32(aS))=ah
a:aU=aR-1
if aU!=0{y=y+32
aR=aU
goto K
}
aV=d&3
I=0
if 4<=uint32(d){goto N
}
aY=I
aZ=I
O:ak=c+8+aY<<5
a0=aV
a1=aZ
P:cn= *_i32(a,uint32(ak))
a2=a1+base.B2i32(cn==0)
a3=a0-1
if a3!=0{ak=ak+32
a0=a3
a1=a2
goto P
}
K=a2
p:if(l5^-1)&base.B2i32(uint32(d)<2)!=0{h=d
goto g
}
if uint32(d)<=uint32(K){h=d
goto g
}
l=d
j=d
n=K
f:e=j-1
k=c+e<<5
co= *_i32(a,uint32(k)+8)
if co!=0{goto Q
}
an=n
R:if e!=0{j=e
n=an
goto f
}
g=l
A=an
h:a8=1
if l5|base.B2i32(uint32(a8)<uint32(g))!=a8{h=g
goto g
}
if uint32(A)<uint32(g){l=g
j=g
n=A
goto f
}
h=g
g:if h!=0{goto S
}
be=0
if uint32(x)<32769{p=be
q=b
goto e
}
bu=be
bv=b
T:Fn11415(m,c)
a=m.M
cz=m.ExcPending
if cz!=0{goto d
}
p=bu
q=bv
goto e
z:b4=Fn11462(m,x)
a=m.M
b5=m.ExcPending
if b5!=0{goto d
}
c=b4
goto A
D:if l5!=0{H=G
goto H
}
cA= *_i64(a,uint32(r)+16)
*_i64(a,uint32(r)+16)=cA+500
goto E
F:bG=base.F32_demote_f64(base.F64_add(base.F64_div(base.F64_mul(aw,float64(0.3)),base.F64_convert_i32_u(l4)),float64(1)))
goto G
n:aq=0
if uint32(L)<2{av=aq
goto q
}
bf=L-1
bg=3
bh=bf&bg
bD= *_i64(a,uint32(c)+16)
if uint32(L-2)<uint32(bg){goto U
}
v=1
w=c+144
bi=aq
B=bD
V:P= *_i64(a,uint32(w))
Q= *_i64(a,uint32(w-32))
R= *_i64(a,uint32(w+-64))
S= *_i64(a,uint32(w-96))
cu=base.B2i32(uint64(S)<uint64(B))
if uint64(S)<uint64(B){goto W
}
C=B
X:cv=base.B2i32(uint64(R)<uint64(C))
if uint64(R)<uint64(C){goto Y
}
D=C
Z:cw=base.B2i32(uint64(Q)<uint64(D))
if uint64(Q)<uint64(D){goto aa
}
E=D
ab:cx=base.B2i32(uint64(P)<uint64(E))
if uint64(P)<uint64(E){goto ac
}
ax=E
ad:bj=v+3
if uint64(S)<uint64(B){goto ae
}
bk=bi
af:if uint64(R)<uint64(C){goto ag
}
bl=bk
ah:if uint64(Q)<uint64(D){goto ai
}
bm=bl
aj:if uint64(P)<uint64(E){goto ak
}
N=bm
al:bn=v+4
if bf&-4!=bj{v=bn
w=w+128
bi=N
B=ax
goto V
}
if bh==0{av=N
goto q
}
ar=bn
bo=N
bE=ax
am:as=ar
at=ar<<5+c+16
bp=bo
bq=bh
F=bE
an:T= *_i64(a,uint32(at))
cy=base.B2i32(uint64(T)<uint64(F))
if uint64(T)<uint64(F){goto ao
}
bF=F
ap:if uint64(T)<uint64(F){goto aq
}
au=bp
ar:br=1
bs=bq-br
if bs!=0{as=as+br
at=at+32
bp=au
bq=bs
F=bF
goto an
}
av=au
q:bt= *_i32(a,uint32(c+av<<5))
if uint32(x)<=32768{p=bt
q=b
goto e
}
bu=bt
bv=b
goto T
J:K=0
goto p
L:if uint32(s)<3{goto a
}
cc=int32(*_u8(a,uint32(f)))
if cc!=239{goto a
}
cd=int32(*_u8(a,uint32(f)+1))
if cd!=187{goto a
}
ce=int32(*_u8(a,uint32(ae)))
if ce==191{ag=f+aP
ah=s-aP
goto o
}
goto a
M:if uint32(s)<2{goto a
}
cf=int32(*_u8(a,uint32(f)))
if cf!=254{goto a
}
cg=int32(*_u8(a,uint32(f)+1))
if cg==255{ag=ae
ah=aQ
goto o
}
goto a
N:t=c+104
aW=I
aX=I
as:cj= *_i32(a,uint32(t))
J=0
ck= *_i32(a,uint32(t-32))
cl= *_i32(a,uint32(t+-64))
cm= *_i32(a,uint32(t-96))
ai=base.B2i32(cj==J)+(base.B2i32(ck==J)+(base.B2i32(cl==J)+(aX+base.B2i32(cm==J))))
aj=aW+4
if d&-4!=aj{t=t+128
aW=aj
aX=ai
goto as
}
if aV==0{K=ai
goto p
}
aY=aj
aZ=ai
goto O
Q:a4=k+8
cp= *_i32(a,uint32(k))
cq= *_i32(a,uint32(cp)+32)
al=m.T0[cq].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,k+4,a4,b+16,128,k+24)
a=m.M
cr=m.ExcPending
if cr!=0{goto d
}
if al!=0{goto at
}
au:ct= *_i32(a,uint32(a4))
an=n+base.B2i32(ct==0)
goto R
at:am=b+12+al<<2
a5=al
av:z= *_i32(a,uint32(am))
if z== -1{goto aw
}
if 65535<uint32(z){O=40
goto i
}
if uint32(z-33)<15{O=6
goto i
}
cs= *_i32(a,uint32(int32(uint32(z)>>3)&536870908)+uint32(_consts[8]))
if int32(uint32(cs)>>(uint(z)%32))&1!=0{goto ax
}
bz=1
ay:O=bz
i:cB= *_i64(a,uint32(k)+16)
*_i64(a,uint32(k)+16)=O+cB
a7=a5-1
if a7!=0{am=am-4
a5=a7
goto av
}
goto au
aw:if l5==0{O=1000
goto i
}
o=l-1
if uint32(o)<=uint32(e){goto az
}
a6=(l-j)<<5
if a6==0{goto aA
}
base.MemoryCopy(m,k,c+j<<5,a6)
if e==0{g=o
A=n
goto h
}
l=o
j=e
goto f
az:if e==0{g=o
A=n
goto h
}
l=o
j=e
goto f
aA:if e==0{g=o
A=n
goto h
}
l=o
j=e
goto f
ax:bz=30
goto ay
S:a9=0
if h!=1{goto aB
}
bd=a9
aC:ap=c+bd<<5
cE= *_i64(a,uint32(ap)+16)
cH= *_f32(a,uint32(ap)+28)
by=base.F64_mul(base.F64_convert_i64_u(cE),base.F64_promote_f32(cH))
if base.F64_lt(by,float64(1.8446744073709552e+19))!=0{goto aD
}
bC= -1
aE: *_i64(a,uint32(ap)+16)=bC
aF:if ac!=0{aN=ac
d=h
goto I
}
L=h
goto n
aB:u=c+60
ba=a9
aG:bb=u-44
cC= *_i64(a,uint32(bb))
cF= *_f32(a,uint32(u-32))
bw=base.F64_mul(base.F64_convert_i64_u(cC),base.F64_promote_f32(cF))
if base.F64_lt(bw,float64(1.8446744073709552e+19))!=0{goto aH
}
bA= -1
aI: *_i64(a,uint32(bb))=bA
bc=u-12
cD= *_i64(a,uint32(bc))
cG= *_f32(a,uint32(u))
bx=base.F64_mul(base.F64_convert_i64_u(cD),base.F64_promote_f32(cG))
if base.F64_lt(bx,float64(1.8446744073709552e+19))!=0{goto aJ
}
bB= -1
aK: *_i64(a,uint32(bc))=bB
ao=ba+2
if h&-2!=ao{u=u- -64
ba=ao
goto aG
}
if h&1==0{goto aF
}
bd=ao
goto aC
aH:bA=base.I64_trunc_sat_f64_u(bw)
goto aI
aJ:bB=base.I64_trunc_sat_f64_u(bx)
goto aK
aD:bC=base.I64_trunc_sat_f64_u(by)
goto aE
U:ar=1
bo=aq
bE=bD
goto am
W:C=S
goto X
Y:D=R
goto Z
aa:E=Q
goto ab
ac:ax=P
goto ad
ae:bk=v
goto af
ag:bl=v+1
goto ah
ai:bm=v+2
goto aj
ak:N=bj
goto al
ao:bF=T
goto ap
aq:au=as
goto ar
}
func Fn10050(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var cs,b,ah,ai,K,r,L,t,aj,N,ak,al,w,x,am,an int32
var ct,i,u,cu,ao,ap,aq,ar,as,cv,cw,cx,cy,at,f,O int32
var au,P,av,Q,aw,R,ax,S,ay,az,T,aA,U,aB,j,k int32
var p,v,cz,V,y,z,W,aC,X,aD,aE,Y,A,B,Z,aF int32
var aG,aH,aa,C,ab,aI,ac,aJ,aK,ad,l,q,cA,cB,aL,aM int32
var aN,aO,aP,cC,cD,cE,cF,cG,cH,aQ,cI,cJ,aR,aS,aT,aU int32
var aV,cK,cL,cM,cN,cO,cP,aW,cQ,cR,aX,aY,aZ,a0,a1,a2 int32
var cS,cT,cU,cV,e,cW,cX,cY,c,cZ,a3,a4,a5,a6,a7,c0 int32
var c1,c2,c3,a8,c4,c5,c6,c7,a9,ba,bb,bc,bd,c8,c9,da int32
var db,dc,g,dd,de,df,dg,dh,di,dj,dk,be,bf,bg,bh,bi int32
var D,dl,dm,dn,do,dp,E,bj,bk,bl,dq,dr,ds,dt,du,bm int32
var bn,bo,bp,dv,dw,dx,dy,dz,dA,dB,dC,bq,br,bs,bt,bu int32
var bv,dD,dE,dF,dG,dH,bw,bx,by,bz,bA,dI,dJ,dK,dL,dM int32
var dN,bB,F,bC,dO,bD,bE,bF,bG,bH,dP,dQ,dR,dS,bI,G int32
var bJ,dT,bK,bL,bM,bN,bO,dU,dV,dW,dX,s,dY,H,bP,bQ int32
var I,bR,dZ,d0,d1,d2,d3,n,d,d4,d5,bS,bT,bU,bV,bW int32
var d6,d7,d8,d9,bX,ea,eb,ec,bY,bZ,b0,b1,b2,ed,ee,ef int32
var eg,b3,eh,ei,ej,b4,b5,b6,b7,b8,ek,el,em,en,eo,ep int32
var eq,b9,ca,cb,cc,cd,er,es,et,eu,ce,ev,ae,af,cf,J int32
var cg,ew,h int32
var ag,ch,o,ci,cj,ck,cl,cm,cn,co,cp,cq,cr int64
_,_,_,_,_,_,_,_,_,_=cG,cO,c4,df,dj,du,dz,dY,d0,d2
cs=m.G0
b=cs-448
m.G0=b
*_i32(a,uint32(b)+284)=32
*_i32(a,uint32(b)+272)=1
ah=9439051
ai=int32(*_u8(a,uint32(l0)))
if ai==0{goto p
}
K=l0+1
r=ah
L=6
t=ai
q:aj=int32(*_u8(a,uint32(r)))
if t!=aj{w=r
x=t
goto h
}
if aj==0{w=r
x=t
goto h
}
if L==0{w=r
x=t
goto h
}
N=1
ak=r+N
al=int32(*_u8(a,uint32(K)))
if al!=0{K=K+N
r=ak
L=L-N
t=al
goto q
}
w=ak
x=0
h:am=w
an=x
r:ct=int32(*_u8(a,uint32(am)))
if an-ct==0{goto s
}
*_i32(a,uint32(b)+256)=l1
cO=Fn37959(m,b+322,9106399,b+256)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
ag=0
*_i64(a,uint32(b)+348)=ag
*_i64(a,uint32(b)+340)=ag
*_i32(a,uint32(b)+364)=0
*_i64(a,uint32(b)+356)=ag
*_i32(a,uint32(b)+336)=1
aW=6
*_i32(a,uint32(b)+348)=aW
*_i32(a,uint32(b)+344)=aW
cQ=Fn14053(m,l0,b+322,b+336,b+332)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
if cQ==0{goto t
}
aY= *(*int32)(unsafe.Add(a,_consts[9]))
aZ= *(*int32)(unsafe.Add(a,_consts[10]))
if aZ==0{goto u
}
a1=aZ
v:if uint32(aY)<=76{goto w
}
a2=0
x:cS=int32(*_u16(a,uint32(a2<<1)+uint32(_consts[11])))
cT= *_i32(a,uint32(a1)+20)
cU=Fn37851(m,cS+26781896,cT)
a=m.M
*_i32(a,uint32(b)+248)=cU
*_i32(a,uint32(b)+244)=l1
*_i32(a,uint32(b)+240)=l0
Fn9927(m,2,3,9419651,9453457,b+240)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
h= -1
b:m.G0=b+448
return h
p:am=ah
an=0
goto r
s:i=l0+7
u=Fn14016(m,3,6,0)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
if u== -1{goto y
}
at=3
*_u16(a,uint32(b)+336)=uint16(at)
f=b+336|2
O=107
if(f^i)&at!=0{goto z
}
if i&3==0{goto A
}
au=int32(*_u8(a,uint32(i)))
*_u8(a,uint32(f))=uint8(au)
if au==0{goto B
}
P=f+1
av=106
Q=l0+8
if Q&3==0{goto C
}
aw=int32(*_u8(a,uint32(Q)))
*_u8(a,uint32(P))=uint8(aw)
if aw==0{l=av
q=P
goto c
}
R=f+2
ax=105
S=l0+9
if S&3==0{goto D
}
ay=int32(*_u8(a,uint32(S)))
*_u8(a,uint32(R))=uint8(ay)
if ay==0{l=ax
q=R
goto c
}
az=3
T=f+az
aA=104
U=l0+10
if U&az==0{goto E
}
aB=int32(*_u8(a,uint32(U)))
*_u8(a,uint32(T))=uint8(aB)
if aB==0{l=aA
q=T
goto c
}
j=103
k=f+4
p=l0+11
v=1
e:if v==0{ad=k
goto j
}
cz=int32(*_u8(a,uint32(p)))
if cz==0{goto F
}
if uint32(j)<4{A=j
B=k
Z=p
goto k
}
V=j
y=k
z=p
G:W= *_i32(a,uint32(z))
aC= -2139062144
if(16843008-W|W)&aC!=aC{aF=V
aG=y
aH=z
goto H
}
*_i32(a,uint32(y))=W
X=4
aD=y+X
aE=z+X
Y=V-X
if 3<uint32(Y){V=Y
y=aD
z=aE
goto G
}
A=Y
B=aD
Z=aE
k:if A==0{ad=B
goto j
}
aF=A
aG=B
aH=Z
H:aa=aF
C=aG
ab=aH
I:aI=int32(*_u8(a,uint32(ab)))
*_u8(a,uint32(C))=uint8(aI)
if aI==0{goto J
}
ac=1
aJ=C+ac
aK=aa-ac
if aK!=0{aa=aK
C=aJ
ab=ab+ac
goto I
}
ad=aJ
j:l=0
q=ad
c:if l!=0{goto K
}
L:cA=Fn14018(m,u,b+336,112)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
if cA<0{goto M
}
*_i32(a,uint32(b)+48)=1
cI=Fn14043(m,u,2,b+48)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
if cI<0{goto N
}
O:h=u
goto b
a:return 0
y:ao= *(*int32)(unsafe.Add(a,_consts[9]))
ap= *(*int32)(unsafe.Add(a,_consts[10]))
if ap==0{goto P
}
ar=ap
Q:if uint32(ao)<=76{goto R
}
as=0
S:cv=int32(*_u16(a,uint32(as<<1)+uint32(_consts[11])))
cw= *_i32(a,uint32(ar)+20)
cx=Fn37851(m,cv+26781896,cw)
a=m.M
*_i32(a,uint32(b)+4)=cx
*_i32(a,uint32(b))=i
Fn9927(m,2,3,9174225,9453283,b)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
h= -1
goto b
P:aq=28255024
*(*int32)(unsafe.Add(a,_consts[10]))=aq
ar=aq
goto Q
R:as=ao
goto S
z:A=O
B=f
Z=i
goto k
A:j=O
k=f
p=i
v=1
goto e
B:l=O
q=f
goto c
C:j=av
k=P
p=Q
v=1
goto e
D:j=ax
k=R
p=S
v=1
goto e
E:j=aA
k=T
p=U
v=1
goto e
F:l=j
q=k
goto c
J:l=aa
q=C
goto c
K:base.MemoryFill(m,q,int32(0),l)
goto L
M:aL= *(*int32)(unsafe.Add(a,_consts[9]))
aM= *(*int32)(unsafe.Add(a,_consts[10]))
if aM==0{goto T
}
aO=aM
U:if uint32(aL)<=76{goto V
}
aP=0
W:cC=int32(*_u16(a,uint32(aP<<1)+uint32(_consts[11])))
cD= *_i32(a,uint32(aO)+20)
cE=Fn37851(m,cC+26781896,cD)
a=m.M
*_i32(a,uint32(b)+20)=cE
*_i32(a,uint32(b)+16)=i
Fn9927(m,2,3,9174225,9453369,b+16)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
cG=Fn14042(m,u)
a=m.M
cH= *(*int32)(unsafe.Add(a,_consts[9]))
if cH==2{goto X
}
aQ= -1
Y:h=aQ
goto b
T:aN=28255024
*(*int32)(unsafe.Add(a,_consts[10]))=aN
aO=aN
goto U
V:aP=aL
goto W
X:aQ= -3
goto Y
N:aR= *(*int32)(unsafe.Add(a,_consts[9]))
aS= *(*int32)(unsafe.Add(a,_consts[10]))
if aS==0{goto Z
}
aU=aS
aa:if uint32(aR)<=76{goto ab
}
aV=0
ac:cK=int32(*_u16(a,uint32(aV<<1)+uint32(_consts[11])))
cL= *_i32(a,uint32(aU)+20)
cM=Fn37851(m,cK+26781896,cL)
a=m.M
*_i32(a,uint32(b)+36)=cM
*_i32(a,uint32(b)+32)=i
Fn9927(m,2,3,9174225,9453989,b+32)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
goto O
Z:aT=28255024
*(*int32)(unsafe.Add(a,_consts[10]))=aT
aU=aT
goto aa
ab:aV=aR
goto ac
ad:e=aX
ae:cW= *_i32(a,uint32(e)+4)
cX= *_i32(a,uint32(e)+8)
cY= *_i32(a,uint32(e)+12)
c=Fn14016(m,cW,cX,cY)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
if c== -1{goto af
}
a8=4
*_i32(a,uint32(b)+224)=a8
c4=Fn14043(m,c,a8,b+224)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
*_i32(a,uint32(b)+208)=1
c6=Fn14043(m,c,2,b+208)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
if c6<0{goto ag
}
ah:dc=m.G0
g=dc-272
m.G0=g
dd= *_i32(a,uint32(e)+4)
switch dd-1{case 0:goto ai
case 1:goto aj
default:}
D=8699616
i: *_i32(a,uint32(g))=D
Fn9927(m,2,7,9182329,8621477,g)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
m.G0=g+272
dm= *_i32(a,uint32(e)+20)
dn= *_i32(a,uint32(e)+16)
do=Fn14018(m,c,dm,dn)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
if 0<=do{goto ak
}
E= *(*int32)(unsafe.Add(a,_consts[9]))
if E!=26{goto al
}
dA=515
*_u16(a,uint32(b)+280)=uint16(dA)
*_i32(a,uint32(b)+276)=c
dB=Fn14047(m,b+276,1,l2)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
switch dB+1{case 0:goto am
case 1:s= -2
goto d
default:}
bq=int32(*_u16(a,uint32(b)+282))
if bq&28672!=0{goto an
}
if bq&3==0{goto ao
}
if 0<c{goto ap
}
if c<0{s=c
goto d
}
bI= *_i32(a,uint32(b)+332)
if bI!=0{goto aq
}
ar:h=0
goto b
t:aX= *_i32(a,uint32(b)+332)
if aX!=0{goto ad
}
h=0
goto b
u:a0=28255024
*(*int32)(unsafe.Add(a,_consts[10]))=a0
a1=a0
goto v
w:a2=aY
goto x
as:cf= *_i32(a,uint32(b)+332)
if cf!=0{goto at
}
l:h=H
goto b
m: *_i32(a,uint32(b)+144)=0
d0=Fn14043(m,c,4,b+144)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
d2=Fn14030(m,c,6,1,b+272,4)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
n=m.G0
d=n+ -64
m.G0=d
*_i32(a,uint32(d)+60)=1
d4=Fn14030(m,c,2147483647,9,n+-4,4)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
if d4!=0{goto au
}
*_i32(a,uint32(d)+60)=600
bX=4
ea=Fn14030(m,c,6,bX,n+-4,bX)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
if ea!=0{goto av
}
*_i32(a,uint32(d)+60)=20
b3=6
eh=Fn14030(m,c,b3,b3,n+-4,4)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
if eh!=0{goto aw
}
*_i32(a,uint32(d)+60)=60
eo=Fn14030(m,c,6,5,n+-4,4)
a=m.M
ep=m.ExcPending
if ep!=0{goto a
}
if eo==0{goto f
}
eq= *_i32(a,uint32(d)+60)
b9= *(*int32)(unsafe.Add(a,_consts[9]))
ca= *(*int32)(unsafe.Add(a,_consts[10]))
if ca==0{goto ax
}
cc=ca
ay:if uint32(b9)<=76{goto az
}
cd=0
aA:er=int32(*_u16(a,uint32(cd<<1)+uint32(_consts[11])))
es= *_i32(a,uint32(cc)+20)
et=Fn37851(m,er+26781896,es)
a=m.M
*_i32(a,uint32(d)+4)=et
*_i32(a,uint32(d))=eq
Fn9927(m,2,3,9289573,9453880,d)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
f:m.G0=d- -64
ce= *(*int32)(unsafe.Add(a,_consts[12]))
if ce!=0{goto aB
}
aC:ev=Fn37997(m,l0)
a=m.M
ae=ev+1
af=Fn38022(m,ae)
a=m.M
if af==0{goto n
}
if ae==0{goto n
}
base.MemoryCopy(m,af,l0,ae)
n: *(*int32)(unsafe.Add(a,_consts[13]))=l1
*(*int32)(unsafe.Add(a,_consts[12]))=af
h=c
goto b
ak:bQ= *_i32(a,uint32(b)+332)
if bQ!=0{goto aD
}
aE:if c<=0{h=c
goto b
}
goto m
g:bP= *_i32(a,uint32(e)+28)
if bP!=0{e=bP
goto ae
}
goto as
af:a3= *(*int32)(unsafe.Add(a,_consts[9]))
a4= *(*int32)(unsafe.Add(a,_consts[10]))
if a4==0{goto aF
}
a6=a4
aG:if uint32(a3)<=76{goto aH
}
a7=0
aI:c0=int32(*_u16(a,uint32(a7<<1)+uint32(_consts[11])))
c1= *_i32(a,uint32(a6)+20)
c2=Fn37851(m,c0+26781896,c1)
a=m.M
*_i32(a,uint32(b)+72)=c2
*_i32(a,uint32(b)+68)=l1
*_i32(a,uint32(b)+64)=l0
Fn9927(m,2,3,9405250,9453328,b- -64)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
H= -1
goto g
aF:a5=28255024
*(*int32)(unsafe.Add(a,_consts[10]))=a5
a6=a5
goto aG
aH:a7=a3
goto aI
ag:a9= *(*int32)(unsafe.Add(a,_consts[9]))
ba= *(*int32)(unsafe.Add(a,_consts[10]))
if ba==0{goto aJ
}
bc=ba
aK:if uint32(a9)<=76{goto aL
}
bd=0
aM:c8=int32(*_u16(a,uint32(bd<<1)+uint32(_consts[11])))
c9= *_i32(a,uint32(bc)+20)
da=Fn37851(m,c8+26781896,c9)
a=m.M
*_i32(a,uint32(b)+200)=da
*_i32(a,uint32(b)+196)=l1
*_i32(a,uint32(b)+192)=l0
Fn9927(m,2,3,9405250,9454045,b+192)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
goto ah
aJ:bb=28255024
*(*int32)(unsafe.Add(a,_consts[10]))=bb
bc=bb
goto aK
aL:bd=a9
goto aM
o:D=8578816
goto i
ai:di= *_i32(a,uint32(e)+20)
dj=Fn14060(m,1,di+4,g+16,255)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
ch=3544956528210358318
o= *_i64(a,uint32(g)+16)
ci=56
cj=65280
ck=40
cl=16711680
cm=24
cn=4278190080
co=8
cp=o<<(uint(ci)%64)|o&cj<<(uint(ck)%64)|(o&cl<<(uint(cm)%64)|o&cn<<(uint(co)%64))|(int64(uint64(o)>>(uint(co)%64))&cn|int64(uint64(o)>>(uint(cm)%64))&cl|(int64(uint64(o)>>(uint(ck)%64))&cj|int64(uint64(o)>>(uint(ci)%64))))
if cp==ch{goto aN
}
cq=ch
cr=cp
aO:if uint64(cr)<uint64(cq){goto aP
}
bh=1
aQ:bi=bh
aR:if bi==0{goto o
}
D=8699616
goto i
aj:de= *_i32(a,uint32(e)+20)
df=Fn14060(m,2,de+8,g+16,255)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
dh= *_i32(a,uint32(g)+16)
if dh==3226170{goto o
}
D=8699616
goto i
aN:be=int32(*_u16(a,uint32(g)+24))
bf=8
bg=be<<(uint(bf)%32)|int32(uint32(be)>>(uint(bf)%32))
if bg&65535==12544{bi=0
goto aR
}
cq=12544
cr=base.I64_extend_i32_u(bg)&65535
goto aO
aP:bh= -1
goto aQ
al:if E==2{goto aS
}
bm= *(*int32)(unsafe.Add(a,_consts[10]))
if bm==0{goto aT
}
bo=bm
aU:if uint32(E)<=76{goto aV
}
bp=0
aW:dv=int32(*_u16(a,uint32(bp<<1)+uint32(_consts[11])))
dw= *_i32(a,uint32(bo)+20)
dx=Fn37851(m,dv+26781896,dw)
a=m.M
*_i32(a,uint32(b)+88)=dx
*_i32(a,uint32(b)+84)=l1
*_i32(a,uint32(b)+80)=l0
Fn9927(m,2,3,9399601,9453415,b+80)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
dz=Fn14042(m,c)
a=m.M
H= -1
goto g
aS:bj= *(*int32)(unsafe.Add(a,_consts[10]))
if bj==0{goto aX
}
bl=bj
aY:dq=int32(*(*uint16)(unsafe.Add(a,_consts[14])))
dr= *_i32(a,uint32(bl)+20)
ds=Fn37851(m,dq+26781896,dr)
a=m.M
*_i32(a,uint32(b)+104)=ds
*_i32(a,uint32(b)+100)=l1
*_i32(a,uint32(b)+96)=l0
Fn9927(m,2,3,9399601,9453415,b+96)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
du=Fn14042(m,c)
a=m.M
H= -3
goto g
aX:bk=28255024
*(*int32)(unsafe.Add(a,_consts[10]))=bk
bl=bk
goto aY
aT:bn=28255024
*(*int32)(unsafe.Add(a,_consts[10]))=bn
bo=bn
goto aU
aV:bp=E
goto aW
d:dY=Fn14042(m,c)
a=m.M
H=s
goto g
am:bK= *(*int32)(unsafe.Add(a,_consts[9]))
bL= *(*int32)(unsafe.Add(a,_consts[10]))
if bL==0{goto aZ
}
bN=bL
a0:if uint32(bK)<=76{goto a1
}
bO=0
a2:dU=int32(*_u16(a,uint32(bO<<1)+uint32(_consts[11])))
dV= *_i32(a,uint32(bN)+20)
dW=Fn37851(m,dU+26781896,dV)
a=m.M
*_i32(a,uint32(b)+188)= -1
*_i32(a,uint32(b)+184)=dW
*_i32(a,uint32(b)+180)=l1
*_i32(a,uint32(b)+176)=l0
Fn9927(m,2,3,9389680,9507687,b+176)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
s= -1
goto d
an:br= *(*int32)(unsafe.Add(a,_consts[9]))
bs= *(*int32)(unsafe.Add(a,_consts[10]))
if bs==0{goto a3
}
bu=bs
a4:if uint32(br)<=76{goto a5
}
bv=0
a6:dD=int32(*_u16(a,uint32(bv<<1)+uint32(_consts[11])))
dE= *_i32(a,uint32(bu)+20)
dF=Fn37851(m,dD+26781896,dE)
a=m.M
*_i32(a,uint32(b)+160)=l0
*_i32(a,uint32(b)+164)=l1
*_i32(a,uint32(b)+168)=dF
dG=int32(*_i16(a,uint32(b)+282))
*_i32(a,uint32(b)+172)=dG
Fn9927(m,2,3,9389680,9507624,b+160)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
s= -1
goto d
a3:bt=28255024
*(*int32)(unsafe.Add(a,_consts[10]))=bt
bu=bt
goto a4
a5:bv=br
goto a6
ao:bw= *(*int32)(unsafe.Add(a,_consts[9]))
bx= *(*int32)(unsafe.Add(a,_consts[10]))
if bx==0{goto a7
}
bz=bx
a8:if uint32(bw)<=76{goto a9
}
bA=0
ba:dI=int32(*_u16(a,uint32(bA<<1)+uint32(_consts[11])))
dJ= *_i32(a,uint32(bz)+20)
dK=Fn37851(m,dI+26781896,dJ)
a=m.M
*_i32(a,uint32(b)+120)=dK
*_i32(a,uint32(b)+116)=l1
*_i32(a,uint32(b)+112)=l0
Fn9927(m,2,3,9389680,9453588,b+112)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
s= -1
goto d
a7:by=28255024
*(*int32)(unsafe.Add(a,_consts[10]))=by
bz=by
goto a8
a9:bA=bw
goto ba
ap:dM=Fn14028(m,c,b+288,b+284)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
if dM!= -1{goto bb
}
bD= *(*int32)(unsafe.Add(a,_consts[9]))
bE= *(*int32)(unsafe.Add(a,_consts[10]))
if bE==0{goto bc
}
bG=bE
bd:if uint32(bD)<=76{goto be
}
bH=0
bf:dP=int32(*_u16(a,uint32(bH<<1)+uint32(_consts[11])))
dQ= *_i32(a,uint32(bG)+20)
dR=Fn37851(m,dP+26781896,dQ)
a=m.M
*_i32(a,uint32(b)+136)=dR
*_i32(a,uint32(b)+132)=l1
*_i32(a,uint32(b)+128)=l0
Fn9927(m,2,3,9385271,9453627,b+128)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
s= -1
goto d
bb:bB= *_i32(a,uint32(b)+332)
if bB!=0{goto bg
}
bh:goto m
bg:F=bB
bi:bC= *_i32(a,uint32(F)+28)
dO= *_i32(a,uint32(F)+24)
Fn38023(m,dO)
a=m.M
Fn38023(m,F)
a=m.M
if bC!=0{F=bC
goto bi
}
goto bh
bc:bF=28255024
*(*int32)(unsafe.Add(a,_consts[10]))=bF
bG=bF
goto bd
be:bH=bD
goto bf
aq:G=bI
bj:bJ= *_i32(a,uint32(G)+28)
dT= *_i32(a,uint32(G)+24)
Fn38023(m,dT)
a=m.M
Fn38023(m,G)
a=m.M
if bJ!=0{G=bJ
goto bj
}
goto ar
aZ:bM=28255024
*(*int32)(unsafe.Add(a,_consts[10]))=bM
bN=bM
goto a0
a1:bO=bK
goto a2
aD:I=bQ
bk:bR= *_i32(a,uint32(I)+28)
dZ= *_i32(a,uint32(I)+24)
Fn38023(m,dZ)
a=m.M
Fn38023(m,I)
a=m.M
if bR!=0{I=bR
goto bk
}
goto aE
au:bS= *(*int32)(unsafe.Add(a,_consts[9]))
bT= *(*int32)(unsafe.Add(a,_consts[10]))
if bT==0{goto bl
}
bV=bT
bm:if uint32(bS)<=76{goto bn
}
bW=0
bo:d6=int32(*_u16(a,uint32(bW<<1)+uint32(_consts[11])))
d7= *_i32(a,uint32(bV)+20)
d8=Fn37851(m,d6+26781896,d7)
a=m.M
*_i32(a,uint32(d)+48)=d8
Fn9927(m,2,3,9289573,9453957,n+-16)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
goto f
bl:bU=28255024
*(*int32)(unsafe.Add(a,_consts[10]))=bU
bV=bU
goto bm
bn:bW=bS
goto bo
av:ec= *_i32(a,uint32(d)+60)
bY= *(*int32)(unsafe.Add(a,_consts[9]))
bZ= *(*int32)(unsafe.Add(a,_consts[10]))
if bZ==0{goto bp
}
b1=bZ
bq:if uint32(bY)<=76{goto br
}
b2=0
bs:ed=int32(*_u16(a,uint32(b2<<1)+uint32(_consts[11])))
ee= *_i32(a,uint32(b1)+20)
ef=Fn37851(m,ed+26781896,ee)
a=m.M
*_i32(a,uint32(d)+36)=ef
*_i32(a,uint32(d)+32)=ec
Fn9927(m,2,3,9289573,9453919,n+-32)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
goto f
bp:b0=28255024
*(*int32)(unsafe.Add(a,_consts[10]))=b0
b1=b0
goto bq
br:b2=bY
goto bs
aw:ej= *_i32(a,uint32(d)+60)
b4= *(*int32)(unsafe.Add(a,_consts[9]))
b5= *(*int32)(unsafe.Add(a,_consts[10]))
if b5==0{goto bt
}
b7=b5
bu:if uint32(b4)<=76{goto bv
}
b8=0
bw:ek=int32(*_u16(a,uint32(b8<<1)+uint32(_consts[11])))
el= *_i32(a,uint32(b7)+20)
em=Fn37851(m,ek+26781896,el)
a=m.M
*_i32(a,uint32(d)+20)=em
*_i32(a,uint32(d)+16)=ej
Fn9927(m,2,3,9289573,9453843,n+-48)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
goto f
bt:b6=28255024
*(*int32)(unsafe.Add(a,_consts[10]))=b6
b7=b6
goto bu
bv:b8=b4
goto bw
ax:cb=28255024
*(*int32)(unsafe.Add(a,_consts[10]))=cb
cc=cb
goto ay
az:cd=b9
goto aA
aB:Fn38023(m,ce)
a=m.M
goto aC
at:J=cf
bx:cg= *_i32(a,uint32(J)+28)
ew= *_i32(a,uint32(J)+24)
Fn38023(m,ew)
a=m.M
Fn38023(m,J)
a=m.M
if cg!=0{J=cg
goto bx
}
goto l
goto l
}
func Fn14808(m*base.Module,l0 int32,l1 int32)int64{a:=m.M
var ad,ae,af,ag,ah,bC,k,l,ai,n,aj,bD,ak,al,bE,am int64
var an,bF,ao,ap,o,p,b,q,r,bG,aq,S,ar,bH,as,at int64
var s,au,av,bI,aw,ax,T,bJ,t,bK,U,ay,bL,az,bM,aA int64
var aB,aC,aD,aE,aF,aG,bN,u,v,aH,w,aI,bO,aJ,aK,bP int64
var aL,aM,bQ,aN,aO,x,y,c,z,A,bR,aP,V,aQ,bS,aR int64
var aS,B,aT,aU,bT,aV,aW,W,bU,C,bV,X,aX,bW,aY,bX int64
var aZ,a0,a1,d,a2,a3 int64
var Y,e,Z,i,D,a4,E,a5,a6,a7,a8,F,a9,ba,bb,aa int32
var bc,bd,G,H,be,f,I,bf,bg,bh,J,bi,bj,bk,g,ab int32
var j,K,bl,L,bm,bn,bo,bp,N,bq,br,bs,ac,bt,bu,O int32
var P,bv,h,Q,bw,bx,by,R,bz,bA,bB int32
ad=0
Y=0
if l0&7==Y{goto c
}
if l0==0{goto b
}
if 32<=uint32(l1){goto d
}
j=l0
A=base.I64_extend_i32_u(l1)+2870177450012600261
e:K=l1&31
if 8<=uint32(K){goto f
}
bt=j
aW=A
bu=K
g:O=bu
W=aW
P=bt
h:if uint32(O)<4{goto i
}
bv=4
bU=int64(*_u32(a,uint32(P)))
h=O-bv
C=base.I64_rotl(bU*-7046029288634856825^W,int64(23))*-4417276706812531889+1609587929392839161
Q=P+bv
j:if h==0{d=C
goto a
}
if h&1==0{goto k
}
bw=1
bV=int64(*_u8(a,uint32(Q)))
X=base.I64_rotl(bV*2870177450012600261^C,int64(11))* -7046029288634856825
bx=h-bw
by=Q+bw
l:if h==1{d=X
goto a
}
R=by
aX=X
bz=bx
m:bW=int64(*_u8(a,uint32(R+1)))
aY=2870177450012600261
bX=int64(*_u8(a,uint32(R)))
aZ=11
a0= -7046029288634856825
a1=base.I64_rotl(bW*aY^base.I64_rotl(bX*aY^aX,aZ)*a0,aZ)*a0
bA=2
bB=bz-bA
if bB!=0{R=R+bA
aX=a1
bz=bB
goto m
}
d=a1
a:a2=(int64(uint64(d)>>33)^d)* -4417276706812531889
a3=(int64(uint64(a2)>>29)^a2)*1609587929392839161
return int64(uint64(a3)>>32)^a3
b:d=2870177450012600261
goto a
c:if l0==0{goto b
}
if 32<=uint32(l1){goto n
}
i=l0
r=base.I64_extend_i32_u(l1)+2870177450012600261
o:D=l1&31
if 8<=uint32(D){goto p
}
bc=i
ax=r
bd=D
q:G=bd
T=ax
H=bc
r:if uint32(G)<4{goto s
}
be=4
bJ=int64(*_u32(a,uint32(H)))
f=G-be
t=base.I64_rotl(bJ*-7046029288634856825^T,int64(23))*-4417276706812531889+1609587929392839161
I=H+be
t:if f==0{d=t
goto a
}
if f&1==0{goto u
}
bf=1
bK=int64(*_u8(a,uint32(I)))
U=base.I64_rotl(bK*2870177450012600261^t,int64(11))* -7046029288634856825
bg=f-bf
bh=I+bf
v:if f==1{d=U
goto a
}
J=bh
ay=U
bi=bg
w:bL=int64(*_u8(a,uint32(J+1)))
az=2870177450012600261
bM=int64(*_u8(a,uint32(J)))
aA=11
aB= -7046029288634856825
aC=base.I64_rotl(bL*az^base.I64_rotl(bM*az^ay,aA)*aB,aA)*aB
bj=2
bk=bi-bj
if bk!=0{J=J+bj
ay=aC
bi=bk
goto w
}
d=aC
goto a
n:e=l0
ae=ad
af=7046029288634856825
ag= -4417276706812531889
ah=6983438078262162902
x:bC= *_i64(a,uint32(e))
k= -4417276706812531889
l=31
ai=base.I64_rotl(bC*k+ah,l)
n= -7046029288634856825
aj=ai*n
bD= *_i64(a,uint32(e+24))
ak=base.I64_rotl(bD*k+af,l)
al=ak*n
bE= *_i64(a,uint32(e+16))
am=base.I64_rotl(bE*k+ae,l)
an=am*n
bF= *_i64(a,uint32(e+8))
ao=base.I64_rotl(bF*k+ag,l)
ap=ao*n
Z=e+32
if uint32(Z)<uint32(l0+l1-31){e=Z
ae=an
af=al
ag=ap
ah=aj
goto x
}
o= -2381459717836149591
p=31
b= -7046029288634856825
q=8796714831421723037
i=Z
r=base.I64_extend_i32_u(l1)+((((base.I64_rotl(ap,int64(7))+base.I64_rotl(aj,int64(1))+base.I64_rotl(an,int64(12))+base.I64_rotl(al,int64(18))^base.I64_rotl(ai*o,p)*b)*b-q^base.I64_rotl(ao*o,p)*b)*b-q^base.I64_rotl(am*o,p)*b)*b-q^base.I64_rotl(ak*o,p)*b)*b-q
goto o
p:a4=8
E=D-a4
if E&a4==0{goto y
}
a6=i
S=r
a7=D
a8=Y
z:if uint32(E)<8{G=E
T=S
H=a8
goto r
}
F=a6
ar=S
a9=a7
A:bH= *_i64(a,uint32(F))
as= -4417276706812531889
at=31
s= -7046029288634856825
au=27
av=8796714831421723037
bI= *_i64(a,uint32(F+8))
aw=base.I64_rotl(base.I64_rotl(base.I64_rotl(bH*as,at)*s^ar,au)*s-av^base.I64_rotl(bI*as,at)*s,au)*s-av
ba=16
bb=F+ba
aa=a9-ba
if 7<uint32(aa){F=bb
ar=aw
a9=aa
goto A
}
bc=bb
ax=aw
bd=aa
goto q
y:bG= *_i64(a,uint32(i))
aq= -7046029288634856825
a5=i+8
a6=a5
S=base.I64_rotl(base.I64_rotl(bG*-4417276706812531889,int64(31))*aq^r,int64(27))*aq-8796714831421723037
a7=E
a8=a5
goto z
s:f=G
t=T
I=H
goto t
u:U=t
bg=f
bh=I
goto v
d:g=l0
aD=ad
aE=7046029288634856825
aF= -4417276706812531889
aG=6983438078262162902
B:bN= *_i64(a,uint32(g))
u= -4417276706812531889
v=31
aH=base.I64_rotl(bN*u+aG,v)
w= -7046029288634856825
aI=aH*w
bO= *_i64(a,uint32(g+24))
aJ=base.I64_rotl(bO*u+aE,v)
aK=aJ*w
bP= *_i64(a,uint32(g+16))
aL=base.I64_rotl(bP*u+aD,v)
aM=aL*w
bQ= *_i64(a,uint32(g+8))
aN=base.I64_rotl(bQ*u+aF,v)
aO=aN*w
ab=g+32
if uint32(ab)<uint32(l0+l1-31){g=ab
aD=aM
aE=aK
aF=aO
aG=aI
goto B
}
x= -2381459717836149591
y=31
c= -7046029288634856825
z=8796714831421723037
j=ab
A=base.I64_extend_i32_u(l1)+((((base.I64_rotl(aO,int64(7))+base.I64_rotl(aI,int64(1))+base.I64_rotl(aM,int64(12))+base.I64_rotl(aK,int64(18))^base.I64_rotl(aH*x,y)*c)*c-z^base.I64_rotl(aN*x,y)*c)*c-z^base.I64_rotl(aL*x,y)*c)*c-z^base.I64_rotl(aJ*x,y)*c)*c-z
goto e
f:bl=8
L=K-bl
if L&bl==0{goto C
}
bn=j
V=A
bo=K
bp=Y
D:if uint32(L)<8{O=L
W=V
P=bp
goto h
}
N=bn
aQ=V
bq=bo
E:bS= *_i64(a,uint32(N))
aR= -4417276706812531889
aS=31
B= -7046029288634856825
aT=27
aU=8796714831421723037
bT= *_i64(a,uint32(N+8))
aV=base.I64_rotl(base.I64_rotl(base.I64_rotl(bS*aR,aS)*B^aQ,aT)*B-aU^base.I64_rotl(bT*aR,aS)*B,aT)*B-aU
br=16
bs=N+br
ac=bq-br
if 7<uint32(ac){N=bs
aQ=aV
bq=ac
goto E
}
bt=bs
aW=aV
bu=ac
goto g
C:bR= *_i64(a,uint32(j))
aP= -7046029288634856825
bm=j+8
bn=bm
V=base.I64_rotl(base.I64_rotl(bR*-4417276706812531889,int64(31))*aP^A,int64(27))*aP-8796714831421723037
bo=L
bp=bm
goto D
i:h=O
C=W
Q=P
goto j
k:X=C
bx=h
by=Q
goto l
}
func Fn14884(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var dk,W,c,b,dl,ay,dm,X,az,dn,a5,D,do,a6,a7,aA int32
var Y,Z,dp,aa,E,ab,a8,a9,ba,dq,dr,bb,aB,bc,ds,bd int32
var be,aC,bf,bg,dt,du,aD,aE,k,bh,bi,bj,bk,bl,bm,aF int32
var dv,dw,ac,bn,dx,bo,bp,ad,aG,aH,dy,dz,F,bq,br,dA int32
var dB,bs,aI,bt,dC,bu,bv,aJ,bw,bx,by,dD,dE,G,bz,bA int32
var bB,dF,bC,h,ae,bD,H,af,dG,bE,d,ag,bF,bG,dH,bH int32
var bI,dI,bJ,dJ,bK,bL,bM,bN,bO,bP,bQ,bR,I,ah,bS,bT int32
var bU,ai,J,K,aj,bV,bW,bX,bY,aK,bZ,b0,b1,b2,b3,l int32
var aL,aM,aN,b4,dK,dL,b5,b6,ak,b7,aO,b8,b9,ca,n,L int32
var dM,dN,cb,o,aP,dO,dP,cc,p,al,cd,am,e,N,aQ,ce int32
var dQ,cf,cg,dR,an,f,aR,aS,aT,ch,O,aU,aV,dS,dT,P int32
var ci,ao,cj,ck,cl,q,cm,cn,co,cp,cq,Q,r,dU,dV,cr int32
var aW,s,dW,dX,cs,i,ap,ct,cu,cv,cw,cx,t,cy,cz,cA int32
var cB,cC,R,u,dY,dZ,cD,aX,v,d0,d1,cE,aY,cF,aq,ar int32
var cG,aZ,cH,cI,cJ,w,cK,cL,cM,cN,cO,g,d2,cP,a0,as int32
var cQ,a1,d3,S,cR,at,cS,cT,cU,x,cV,cW,cX,cY,cZ,T int32
var y,d4,d5,c0,a2,z,d6,d7,c1,j,au,c2,c3,c4,c5,c6 int32
var A,c7,c8,c9,da,db,U,B,d8,d9,dc,a3,C,ea,eb,dd int32
var a4,de,av,aw,df,V,dg,dh int32
var di,ax,dj int64
dk=m.G0
W=dk-256
m.G0=W
c= *_i32(a,uint32(l0)+4)
b=l1-c
dl= *_i32(a,uint32(l0)+184)
ay= *_i32(a,uint32(l0)+16)
dm= *_i32(a,uint32(l0)+24)
X= *_i32(a,uint32(l0)+196)
az=4
dn= *_i32(a,uint32(l1))
a5=dn* -1640531535
D= *_i32(a,uint32(l0)+180)
do= *_i32(a,uint32(D)+192)
a6= *_i32(a,uint32(l0)+12)
if uint32(az)<=uint32(X){goto u
}
a7=X
v:di= *_i64(a,uint32(l0)+80)
aA= *_i32(a,uint32(l0)+36)
Y= *_i32(a,uint32(l0)+40)
Z= *_i32(a,uint32(l0)+92)
dp= *_i32(a,uint32(l0)+220)
if dp==0{goto w
}
*_i32(a,uint32(l0)+28)=b
G=int32(uint32(a5^base.I32_wrap_i64(di))>>(uint(24-aA)%32))
x:bz=4
bA=1
bB=bA<<(uint(a7)%32)
dF= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(l0)+88)=dF+G
bC=int32(uint32(G)>>(uint(bz)%32))&268435440
h=Y+bC
ae=int32(*_u8(a,uint32(h)))
bD=Z+bC<<2
H=16843009
af=G&255*H
dG= *_i32(a,uint32(h)+12)
bE=af^dG
d= -2139062144
ag=2113665
bF=24
bG=240
dH= *_i32(a,uint32(h)+8)
bH=dH^af
bI=28
dI= *_i32(a,uint32(h)+4)
bJ=dI^af
dJ= *_i32(a,uint32(h))
bK=dJ^af
bL=(int32(uint32((bE|d-H|bE)&d*ag)>>(uint(bF)%32))&bG|int32(uint32((bH|d-H|bH)&d*ag)>>(uint(bI)%32)))<<8|int32(uint32((bJ|d-H|bJ)&d*ag)>>(uint(bF)%32))&bG|int32(uint32((bK|d-H|bK)&d*ag)>>(uint(bI)%32))
if bL==65535{goto y
}
bM=int32(1)<<(uint(dl)%32)
if uint32(bM)<uint32(b-ay){goto z
}
bN=ay
A:if dm!=0{goto B
}
bO=bN
C:bP=0
bQ=bL^ -1
bR=15
I=bP
ah=bB
ax=base.I64_extend_i32_u(int32(int64(int32(uint32(bQ&65535)>>(uint(ae&bR)%32)))|int64(bQ<<(uint((bP-ae)&bR)%32))))&65535
D:bS=(base.I32_wrap_i64(base.I64_ctz(ax))+ae)&15
if bS!=0{goto E
}
ai=I
J=ah
F:dj=(ax-1)&ax
if dj==0{K=ai
aj=J
goto b
}
if J!=0{I=ai
ah=J
ax=dj
goto D
}
K=ai
aj=J
b:if uint32(bz)<uint32(X){goto G
}
bV=0
H:bW=15
bX=(ae-1)&bW
if bX!=0{goto I
}
bY=bW
J:aK=bY+bX
*_u8(a,uint32(h))=uint8(aK)
*_u8(a,uint32(aK+h))=uint8(G)
bZ= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=bZ+1
*_i32(a,uint32(bD+aK<<2))=bZ
b0=3
if K==0{am=b0
goto e
}
b1=4
b2=3
b3=l2-b2
l=b0
aL=0
K:aM= *_i32(a,uint32(W+aL<<2))
aN=c+aM
b4=3
dK= *_i32(a,uint32(aN+l-b4))
dL= *_i32(a,uint32(l1+l-b4))
if dK!=dL{al=l
goto f
}
if uint32(b3)<=uint32(l1){goto L
}
b5= *_i32(a,uint32(aN))
b6= *_i32(a,uint32(l1))
if b5==b6{goto M
}
p=int32(uint32(base.I32_ctz(b6^b5))>>3)
g:if uint32(p)<=uint32(l){al=l
goto f
}
*_i32(a,uint32(l3))=b+b2-aM
if l1+p==l2{am=p
goto e
}
al=p
f:cd=aL+1
if cd!=K{l=al
aL=cd
goto K
}
am=al
e:e=c+a6
N= *_i32(a,uint32(D))
aQ= *_i32(a,uint32(D)+4)
ce=N-(a6+aQ)
dQ= *_i32(a,uint32(D)+92)
cf=dQ+int32(uint32(a5)>>(uint(34-do)%32))<<2<<2
cg= *_i32(a,uint32(cf)+12)
dR= *_i32(a,uint32(D)+100)
an=aj+bV
if an==0{goto N
}
f=l1+4
aR=3
if uint32(aR)<=uint32(an){goto O
}
aS=an
P:aT=cf
ch=aS
O=am
Q:aU= *_i32(a,uint32(aT))
if aU==0{goto R
}
aV=aU+aQ
dS= *_i32(a,uint32(aV))
dT= *_i32(a,uint32(l1))
if dS!=dT{ar=O
goto h
}
P=aV+4
ci=f+(N-P)
if uint32(ci)<uint32(l2){goto S
}
ao=l2
T:cj=ao-3
if uint32(f)<uint32(cj){goto U
}
Q=P
r=f
V:if uint32(ao-1)<=uint32(r){aW=Q
s=r
goto i
}
dU=int32(*_u16(a,uint32(Q)))
dV=int32(*_u16(a,uint32(r)))
if dU!=dV{aW=Q
s=r
goto i
}
cr=2
aW=Q+cr
s=r+cr
i:if uint32(s)<uint32(ao){goto W
}
cs=s
X:i=cs-f
j:if N==i+P{goto Y
}
cF=i
Z:aq=cF+4
if uint32(aq)<=uint32(O){ar=O
goto h
}
*_i32(a,uint32(l3))=b+ce+aR-aU
if l1+aq==l2{V=aq
goto a
}
ar=aq
h:cG=ch-1
if cG!=0{aT=aT+4
ch=cG
O=ar
goto Q
}
aZ=ar
cH=aS
aa:cI=an-cH
cJ=cg&255
if uint32(cI)<uint32(cJ){goto ab
}
w=cJ
ac:if w==0{V=aZ
goto a
}
cK=w&3
if 4<=uint32(w){goto ad
}
ae:cN=cK
af:cO=cN-1
if cO!=0{cN=cO
goto af
}
ag:g=l1+4
d2= *_i32(a,uint32(l1))
cP=w
a0=dR+int32(uint32(cg)>>8)<<2
as=aZ
ah:cQ= *_i32(a,uint32(a0))
a1=aQ+cQ
d3= *_i32(a,uint32(a1))
if d3!=d2{aw=as
goto k
}
S=a1+4
cR=g+(N-S)
if uint32(cR)<uint32(l2){goto ai
}
at=l2
aj:cS=at-3
if uint32(g)<uint32(cS){goto ak
}
T=S
y=g
al:if uint32(at-1)<=uint32(y){a2=T
z=y
goto l
}
d4=int32(*_u16(a,uint32(T)))
d5=int32(*_u16(a,uint32(y)))
if d4!=d5{a2=T
z=y
goto l
}
c0=2
a2=T+c0
z=y+c0
l:if uint32(z)<uint32(at){goto am
}
c1=z
an:j=c1-g
m:if N==j+S{goto ao
}
de=j
ap:av=de+4
if uint32(av)<=uint32(as){aw=as
goto k
}
*_i32(a,uint32(l3))=b+ce+3-cQ
if l1+av==l2{V=av
goto a
}
aw=av
k:df=cP-1
if df!=0{cP=df
a0=a0+4
as=aw
goto ah
}
V=aw
a:m.G0=W+256
return V
u:a7=az
goto v
w:aa=l0+44
E= *_i32(a,uint32(l0)+28)
if uint32(b-E)<385{goto aq
}
if uint32(E)<=4294967199{goto ar
}
aD=Y
aE=Z
as:k=b-32
bh=8
bi=1
bj=l1+bi
bk=k+c
bl=bj-bk+bi
if uint32(bh)<=uint32(bl){goto at
}
bm=bl
au:if uint32(bk)<=uint32(bj){goto av
}
aF=0
aw:if uint32(k+aF)<=uint32(k){ad=k
aG=aD
aH=aE
goto n
}
dv= *_i32(a,uint32(l0)+36)
dw= *_i32(a,uint32(l0)+80)
ac=k
bn=aF
ax:dx= *_i32(a,uint32(ac+c))
*_i32(a,uint32(aa+ac&7<<2))=int32(uint32(dx*-1640531535^dw)>>(uint(24-dv)%32))
bo=1
bp=bn-bo
if bp!=0{ac=ac+bo
bn=bp
goto ax
}
ad=k
aG=aD
aH=aE
n:if uint32(ad)<uint32(b){goto ay
}
az: *_i32(a,uint32(l0)+28)=b
by=aa+b&7<<2
dD= *_i32(a,uint32(by))
dE= *_i32(a,uint32(b+c)+8)
*_i32(a,uint32(by))=int32(uint32(base.I32_wrap_i64(di)^dE*-1640531535)>>(uint(24-aA)%32))
G=dD
goto x
aq:ad=E
aG=Y
aH=Z
goto n
ar:ab=0
aA:a8=E+ab
a9=aa+a8&7<<2
ba= *_i32(a,uint32(a9))
dq= *_i32(a,uint32(l0)+80)
dr= *_i32(a,uint32(ab+(E+c+8)))
*_i32(a,uint32(a9))=int32(uint32(dq^dr*-1640531535)>>(uint(24-aA)%32))
bb=int32(uint32(ba)>>4)&268435440
aB=Y+bb
bc=15
ds=int32(*_u8(a,uint32(aB)))
bd=(ds-1)&bc
if bd!=0{goto aB
}
be=bc
aC:aC=be+bd
*_u8(a,uint32(aB))=uint8(aC)
*_u8(a,uint32(aC+aB))=uint8(ba)
bf=2
*_i32(a,uint32(Z+bb<<(uint(bf)%32)+aC<<(uint(bf)%32)))=a8
bg=ab+1
if bg!=96{ab=bg
goto aA
}
dt= *_i32(a,uint32(l0)+92)
du= *_i32(a,uint32(l0)+40)
aD=du
aE=dt
goto as
aB:be=0
goto aC
at:bm=bh
goto au
av:aF=bm
goto aw
ay:dy= *_i32(a,uint32(l0)+4)
dz= *_i32(a,uint32(l0)+36)
F=ad
aD:bq=aa+F&7<<2
br= *_i32(a,uint32(bq))
dA= *_i32(a,uint32(l0)+80)
dB= *_i32(a,uint32(F+(dy+8)))
*_i32(a,uint32(bq))=int32(uint32(dA^dB*-1640531535)>>(uint(24-dz)%32))
bs=int32(uint32(br)>>4)&268435440
aI=aG+bs
bt=15
dC=int32(*_u8(a,uint32(aI)))
bu=(dC-1)&bt
if bu!=0{goto aE
}
bv=bt
aF:aJ=bv+bu
*_u8(a,uint32(aI))=uint8(aJ)
*_u8(a,uint32(aI+aJ))=uint8(br)
bw=2
*_i32(a,uint32(aH+bs<<(uint(bw)%32)+aJ<<(uint(bw)%32)))=F
bx=F+1
if uint32(bx)<uint32(b){F=bx
goto aD
}
goto az
aE:bv=0
goto aF
y:K=0
aj=bB
goto b
z:bN=b-bM
goto A
B:bO=ay
goto C
E:bT= *_i32(a,uint32(bD+bS<<2))
if uint32(bT)<uint32(bO){K=I
aj=ah
goto b
}
*_i32(a,uint32(W+I<<2))=bT
bU=1
ai=I+bU
J=ah-bU
goto F
G:bV=bA<<(uint(X-az)%32)
goto H
I:bY=0
goto J
o:if uint32(l2-1)<=uint32(n){o=n
aP=L
goto p
}
dM=int32(*_u16(a,uint32(L)))
dN=int32(*_u16(a,uint32(n)))
if dM!=dN{o=n
aP=L
goto p
}
cb=2
o=n+cb
aP=L+cb
p:if uint32(o)<uint32(l2){goto aG
}
cc=o
aH:p=cc-l1
goto g
L:n=l1
L=aN
goto o
M:ak=0
aI:b7=ak+(aM+(c+b1))
aO=ak+(l1+b1)
if uint32(b3)<=uint32(aO){n=aO
L=b7
goto o
}
b8=ak+4
b9= *_i32(a,uint32(b7))
ca= *_i32(a,uint32(aO))
if b9==ca{ak=b8
goto aI
}
p=int32(uint32(base.I32_ctz(ca^b9))>>3)+b8
goto g
aG:dO=int32(*_u8(a,uint32(aP)))
dP=int32(*_u8(a,uint32(o)))
cc=o+base.B2i32(dO==dP)
goto aH
N:aZ=am
cH=0
goto aa
O:aS=aR
goto P
R:V=O
goto a
aJ:i=int32(uint32(base.I32_ctz(ck^cl))>>3)
goto j
S:ao=ci
goto T
U:ck= *_i32(a,uint32(P))
cl= *_i32(a,uint32(f))
if ck!=cl{goto aJ
}
dg=8
q=0
aK:cm=q+(l1+dg)
if uint32(cj)<=uint32(cm){goto aL
}
cn=q+4
co= *_i32(a,uint32(q+(aV+dg)))
cp= *_i32(a,uint32(cm))
if co==cp{q=cn
goto aK
}
i=int32(uint32(base.I32_ctz(cp^co))>>3)+cn
goto j
aL:cq=4
Q=P+q+cq
r=f+q+cq
goto V
W:dW=int32(*_u8(a,uint32(aW)))
dX=int32(*_u8(a,uint32(s)))
cs=s+base.B2i32(dW==dX)
goto X
Y:ap=f+i
ct=l2-3
if uint32(ct)<=uint32(ap){goto aM
}
cu= *_i32(a,uint32(e))
cv= *_i32(a,uint32(ap))
if cu!=cv{goto aN
}
cw=4
cx=f+i
t=0
aO:cy=cx+cw+t
if uint32(ct)<=uint32(cy){goto aP
}
cz=t+4
cA= *_i32(a,uint32(t+(e+cw)))
cB= *_i32(a,uint32(cy))
if cA==cB{t=cz
goto aO
}
aY=int32(uint32(base.I32_ctz(cA^cB))>>3)+cz
q:cF=aY+i
goto Z
aN:aY=int32(uint32(base.I32_ctz(cu^cv))>>3)
goto q
c:if uint32(v)<uint32(l2){goto aQ
}
cE=v
aR:aY=cE-ap
goto q
r:if uint32(l2-1)<=uint32(u){aX=R
v=u
goto c
}
dY=int32(*_u16(a,uint32(R)))
dZ=int32(*_u16(a,uint32(u)))
if dY!=dZ{aX=R
v=u
goto c
}
cD=2
aX=R+cD
v=u+cD
goto c
aM:R=e
u=ap
goto r
aP:cC=4
R=e+t+cC
u=cx+t+cC
goto r
aQ:d0=int32(*_u8(a,uint32(aX)))
d1=int32(*_u8(a,uint32(v)))
cE=v+base.B2i32(d0==d1)
goto aR
ab:w=cI
goto ac
ad:cL=0
aS:cM=cL+4
if w&252!=cM{cL=cM
goto aS
}
if cK==0{goto ag
}
goto ae
aT:j=int32(uint32(base.I32_ctz(cT^cU))>>3)
goto m
ai:at=cR
goto aj
ak:cT= *_i32(a,uint32(S))
cU= *_i32(a,uint32(g))
if cT!=cU{goto aT
}
dh=8
x=0
aU:cV=x+(l1+dh)
if uint32(cS)<=uint32(cV){goto aV
}
cW=x+4
cX= *_i32(a,uint32(x+(a1+dh)))
cY= *_i32(a,uint32(cV))
if cX==cY{x=cW
goto aU
}
j=int32(uint32(base.I32_ctz(cY^cX))>>3)+cW
goto m
aV:cZ=4
T=S+x+cZ
y=g+x+cZ
goto al
am:d6=int32(*_u8(a,uint32(a2)))
d7=int32(*_u8(a,uint32(z)))
c1=z+base.B2i32(d6==d7)
goto an
ao:au=g+j
c2=l2-3
if uint32(c2)<=uint32(au){goto aW
}
c3= *_i32(a,uint32(e))
c4= *_i32(a,uint32(au))
if c3!=c4{goto aX
}
c5=4
c6=g+j
A=0
aY:c7=c6+c5+A
if uint32(c2)<=uint32(c7){goto aZ
}
c8=A+4
c9= *_i32(a,uint32(A+(e+c5)))
da= *_i32(a,uint32(c7))
if c9==da{A=c8
goto aY
}
a4=int32(uint32(base.I32_ctz(c9^da))>>3)+c8
s:de=a4+j
goto ap
aX:a4=int32(uint32(base.I32_ctz(c3^c4))>>3)
goto s
d:if uint32(C)<uint32(l2){goto a0
}
dd=C
a1:a4=dd-au
goto s
t:if uint32(l2-1)<=uint32(B){a3=U
C=B
goto d
}
d8=int32(*_u16(a,uint32(U)))
d9=int32(*_u16(a,uint32(B)))
if d8!=d9{a3=U
C=B
goto d
}
dc=2
a3=U+dc
C=B+dc
goto d
aW:U=e
B=au
goto t
aZ:db=4
U=e+A+db
B=c6+A+db
goto t
a0:ea=int32(*_u8(a,uint32(a3)))
eb=int32(*_u8(a,uint32(C)))
dd=C+base.B2i32(ea==eb)
goto a1
}
func Fn14957(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var a2,d3,aE,aF,a3,am,a4,d4,bv,bw,g,b,a5,d5,bx,by int32
var d6,an,d7,d8,d9,ea,bz,bA,bB,bC,a6,bD,p,h,ao,y int32
var bE,eb,bF,bG,bH,bI,e,z,j,k,ec,ed,ap,a7,bJ,ee int32
var ef,bK,bL,bM,bN,aG,bO,a8,bP,bQ,bR,a9,eg,eh,aq,bS int32
var aH,bT,bU,bV,A,bW,bX,bY,bZ,b0,ar,B,ei,ej,b1,ba int32
var C,ek,el,b2,q,aI,b3,b4,b5,b6,b7,D,b8,b9,ca,cb int32
var cc,as,E,em,en,cd,bb,F,eo,ep,ce,bc,cf,G,at,eq int32
var er,cg,H,bd,es,et,ch,aJ,au,ci,be,l,n,av,I,cj int32
var aK,eu,J,bf,K,aw,ck,aL,cl,ev,cm,cn,co,cp,r,aM int32
var ew,aN,L,cq,ex,ey,cr,ez,cs,N,ct,cu,cv,cw,cx,cy int32
var O,cz,cA,cB,cC,cD,ax,P,eA,eB,cE,bg,Q,eC,eD,cF int32
var R,cG,aO,cH,cI,cJ,cK,S,cL,cM,cN,cO,cP,ay,T,eE int32
var eF,cQ,bh,U,eG,eH,cR,s,aP,cS,cT,cU,cV,cW,V,cX int32
var cY,cZ,c0,c1,az,W,eI,eJ,c2,bi,X,eK,eL,c3,bj,c4 int32
var o,c5,Y,aA,c6,c7,bk,bl,c8,c9,bm,da,db,dc,dd,de int32
var aQ,c,aR,aS,Z,bn,aT,aa,df,i,f,dg,dh,di,dj,aU int32
var dk,bo,dl,dm,dn,ab,do,aV,dp,dq,dr,ds,ac,dt,du,dv int32
var dw,dx,aB,ad,eM,eN,dy,bp,ae,eO,eP,dz,t,aW,dA,dB int32
var dC,dD,dE,af,dF,dG,dH,dI,dJ,aC,ag,eQ,eR,dK,bq,ah int32
var eS,eT,dL,br,dM,dN,dO,aD,ai,eU,eV,dP,bs,aj,eW,eX int32
var dQ,d,aX,dR,aY,bt,ak,dS,al,bu,eY,eZ,dT,dU,dV,dW int32
var aZ,a0,dX,dY,u,v,w,x,dZ,d0,d1,a1,d2 int32
a2=0
d3=m.G0
aE=d3-16
m.G0=aE
aF= *_i32(a,uint32(l1)+4)
a3= *_i32(a,uint32(l1)+28)
if uint32(l3)<uint32(aF+a3){a1=a2
goto d
}
am=l3-aF
if uint32(am)<=uint32(a3){goto D
}
a4=a3
E:d4=Fn14939(m,l1,a4+aF,l4,am,3,1)
a=m.M
bv=d4+a4
if uint32(bv)<uint32(am){a4=bv
goto E
}
bw= *_i32(a,uint32(l1)+4)
g=bw
b=l3-bw
F: *_i32(a,uint32(l1)+28)=am
a5= *_i32(a,uint32(l1)+16)
d5= *_i32(a,uint32(l1)+184)
bx=int32(1)<<(uint(d5)%32)
if uint32(bx)<uint32(b-a5){goto G
}
by=a5
H:d6= *_i32(a,uint32(l1)+24)
if d6!=0{goto I
}
an=by
J:d7= *_i32(a,uint32(l1)+188)
d8= *_i32(a,uint32(l1)+92)
d9= *_i32(a,uint32(l3))
ea= *_i32(a,uint32(l1)+192)
bz=d8+int32(uint32(d9*-1640531535)>>(uint(32-ea)%32))<<2
bA= *_i32(a,uint32(bz))
bB=4095
bC= *_i32(a,uint32(l1)+204)
if uint32(bB)<=uint32(bC){goto K
}
a6=bC
L:bD=l7-1
p= *_i32(a,uint32(l1)+12)
h=g+p
ao= *_i32(a,uint32(l1)+8)
y=ao+p
bE= *_i32(a,uint32(l1)+100)
eb= *_i32(a,uint32(l1)+196)
if 4294967292<uint32(l6){goto M
}
bF=l3+7
bG=1
bH=3
bI=l4-bH
e=l3+bH
z=l6
j=a2
k=bD
N:if z==3{goto O
}
ed= *_i32(a,uint32(l5+z<<2))
ap=ed
P:a7=b-ap
bJ=ap-1
if uint32(bJ)<uint32(b-p){goto Q
}
if uint32(b-an)<=uint32(bJ){l=j
n=k
goto a
}
if 4294967292<uint32(a7-p){l=j
n=k
goto a
}
a9=a7+ao
eg= *_i32(a,uint32(a9))
eh= *_i32(a,uint32(l3))
if(eg^eh)&16777215!=0{l=j
n=k
goto a
}
aq=a9+3
bS=e+(y-aq)
if uint32(bS)<uint32(l4){goto R
}
aH=l4
S:bT=aH-3
if uint32(e)<uint32(bT){goto T
}
ar=aq
B=e
U:if uint32(aH-1)<=uint32(B){ba=ar
C=B
goto l
}
ei=int32(*_u16(a,uint32(ar)))
ej=int32(*_u16(a,uint32(B)))
if ei!=ej{ba=ar
C=B
goto l
}
b1=2
ba=ar+b1
C=B+b1
l:if uint32(C)<uint32(aH){goto V
}
b2=C
W:q=b2-e
m:if y==q+aq{goto X
}
cf=q
Y:aJ=cf
e:au=aJ+3
if uint32(au)<=uint32(k){l=j
n=k
goto a
}
ci=l0+j<<3
*_i32(a,uint32(ci)+4)=au
*_i32(a,uint32(ci))=z+(bG-l6)
be=j+1
if uint32(a6)<uint32(au){a1=be
goto d
}
if l3+au==l4{a1=be
goto d
}
l=be
n=au
a:if z!=l6+2{z=z+1
j=l
k=n
goto N
}
av=l
I=n
Z:cj=1
if uint32(an)<=uint32(cj){goto aa
}
aK=an
ab:if 2<uint32(I){Y=av
aA=I
goto c
}
eu= *_i32(a,uint32(l1)+32)
J=32-eu
bf= *_i32(a,uint32(l3))
K= *_i32(a,uint32(l1)+96)
aw= *_i32(a,uint32(l2))
if uint32(b)<=uint32(aw){goto n
}
ck=(b-aw)&3
if ck!=0{goto ac
}
cp=aw
ad:if 4294967292<uint32(aw-b){goto n
}
r=cp
ae:aM=r+g
ew= *_i32(a,uint32(aM))
aN=900185344
L=2
*_i32(a,uint32(K+int32(uint32(ew*aN)>>(uint(J)%32))<<(uint(L)%32)))=r
cq=1
ex= *_i32(a,uint32(aM+cq))
*_i32(a,uint32(K+int32(uint32(ex*aN)>>(uint(J)%32))<<(uint(L)%32)))=r+cq
ey= *_i32(a,uint32(aM+L))
*_i32(a,uint32(K+int32(uint32(ey*aN)>>(uint(J)%32))<<(uint(L)%32)))=r+L
cr=3
ez= *_i32(a,uint32(aM+cr))
*_i32(a,uint32(K+int32(uint32(ez*aN)>>(uint(J)%32))<<(uint(L)%32)))=r+cr
cs=r+4
if uint32(cs)<uint32(b){r=cs
goto ae
}
n: *_i32(a,uint32(l2))=b
N= *_i32(a,uint32(K+int32(uint32(bf*900185344)>>(uint(J)%32))<<2))
if uint32(N)<uint32(aK){Y=av
aA=I
goto c
}
ct=b-N
if 262143<uint32(ct){Y=av
aA=I
goto c
}
if uint32(p)<=uint32(N){goto af
}
R=N+ao
cG=l3+(y-R)
if uint32(cG)<uint32(l4){goto ag
}
aO=l4
ah:cH=aO-3
if uint32(l3)<uint32(cH){goto ai
}
ay=R
T=l3
aj:if uint32(aO-1)<=uint32(T){bh=ay
U=T
goto o
}
eE=int32(*_u16(a,uint32(ay)))
eF=int32(*_u16(a,uint32(T)))
if eE!=eF{bh=ay
U=T
goto o
}
cQ=2
bh=ay+cQ
U=T+cQ
o:if uint32(U)<uint32(aO){goto ak
}
cR=U
al:s=cR-l3
p:if y==s+R{goto am
}
c4=s
an:o=c4
f:if uint32(o)<3{Y=av
aA=I
goto c
}
*_i32(a,uint32(l0)+4)=o
*_i32(a,uint32(l0))=ct+3
if uint32(o)<=uint32(a6){goto ao
}
ap:c5=1
d0=c5
d1=b+c5
aq: *_i32(a,uint32(l1)+28)=d1
a1=d0
d:m.G0=aE+16
return a1
D:g=aF
b=am
goto F
G:by=b-bx
goto H
I:an=a5
goto J
K:a6=bB
goto L
M:av=a2
I=bD
goto Z
O:ec= *_i32(a,uint32(l5))
ap=ec-1
goto P
q:if uint32(l4-bG)<=uint32(G){H=G
bd=at
goto r
}
eq=int32(*_u16(a,uint32(at)))
er=int32(*_u16(a,uint32(G)))
if eq!=er{H=G
bd=at
goto r
}
cg=2
H=G+cg
bd=at+cg
r:if uint32(H)<uint32(l4){goto ar
}
ch=H
as:aJ=ch-e
goto e
at:aJ=int32(uint32(base.I32_ctz(bM^bN))>>3)
goto e
Q:if uint32(a7)<uint32(an){l=j
n=k
goto a
}
ee= *_i32(a,uint32(l3-ap))
ef= *_i32(a,uint32(l3))
if(ee^ef)&16777215!=0{l=j
n=k
goto a
}
bK=0-ap
bL=e+bK
if uint32(bI)<=uint32(e){goto au
}
bM= *_i32(a,uint32(bL))
bN= *_i32(a,uint32(e))
if bM!=bN{goto at
}
aG=0
av:bO=aG+(bK+bF)
a8=aG+bF
if uint32(bI)<=uint32(a8){G=a8
at=bO
goto q
}
bP=aG+4
bQ= *_i32(a,uint32(bO))
bR= *_i32(a,uint32(a8))
if bQ==bR{aG=bP
goto av
}
aJ=int32(uint32(base.I32_ctz(bR^bQ))>>3)+bP
goto e
au:G=e
at=bL
goto q
aw:q=int32(uint32(base.I32_ctz(bU^bV))>>3)
goto m
R:aH=bS
goto S
T:bU= *_i32(a,uint32(aq))
bV= *_i32(a,uint32(e))
if bU!=bV{goto aw
}
d2=7
A=0
ax:bW=A+(l3+d2)
if uint32(bT)<=uint32(bW){goto ay
}
bX=A+4
bY= *_i32(a,uint32(A+(a9+d2)))
bZ= *_i32(a,uint32(bW))
if bY==bZ{A=bX
goto ax
}
q=int32(uint32(base.I32_ctz(bZ^bY))>>3)+bX
goto m
ay:b0=4
ar=aq+A+b0
B=e+A+b0
goto U
V:ek=int32(*_u8(a,uint32(ba)))
el=int32(*_u8(a,uint32(C)))
b2=C+base.B2i32(ek==el)
goto W
X:aI=e+q
b3=l4-3
if uint32(b3)<=uint32(aI){goto az
}
b4= *_i32(a,uint32(h))
b5= *_i32(a,uint32(aI))
if b4!=b5{goto aA
}
b6=4
b7=e+q
D=0
aB:b8=b7+b6+D
if uint32(b3)<=uint32(b8){goto aC
}
b9=D+4
ca= *_i32(a,uint32(D+(h+b6)))
cb= *_i32(a,uint32(b8))
if ca==cb{D=b9
goto aB
}
bc=int32(uint32(base.I32_ctz(ca^cb))>>3)+b9
s:cf=bc+q
goto Y
aA:bc=int32(uint32(base.I32_ctz(b4^b5))>>3)
goto s
g:if uint32(F)<uint32(l4){goto aD
}
ce=F
aE:bc=ce-aI
goto s
t:if uint32(l4-1)<=uint32(E){bb=as
F=E
goto g
}
em=int32(*_u16(a,uint32(as)))
en=int32(*_u16(a,uint32(E)))
if em!=en{bb=as
F=E
goto g
}
cd=2
bb=as+cd
F=E+cd
goto g
az:as=h
E=aI
goto t
aC:cc=4
as=h+D+cc
E=b7+D+cc
goto t
aD:eo=int32(*_u8(a,uint32(bb)))
ep=int32(*_u8(a,uint32(F)))
ce=F+base.B2i32(eo==ep)
goto aE
ar:es=int32(*_u8(a,uint32(bd)))
et=int32(*_u8(a,uint32(H)))
ch=H+base.B2i32(es==et)
goto as
aa:aK=cj
goto ab
c:c6=b+9
c7= -1
bk=int32(int64(c7<<(uint(d7-1)%32))^int64(c7))
bl=bE+b&bk<<3
c8=bl+4
*_i32(a,uint32(bz))=b
if uint32(bA)<uint32(aK){u=Y
v=c8
w=c6
x=bl
goto b
}
c9=b-bk
if uint32(c9)<=uint32(b){goto aF
}
bm=0
aG:da=1
db=4
dc=3
dd=l4-dc
de=0
aQ=de
c=bA
aR=Y
aS=de
Z=c8
bn=aA
aT=c6
aa=bl
df=da<<(uint(eb)%32)
aH:if uint32(aQ)<uint32(aS){goto aI
}
i=aS
aJ:f=l3+i
dg=i+c
if uint32(p)<=uint32(dg){goto aK
}
ab=c+ao+i
do=f+(y-ab)
if uint32(do)<uint32(l4){goto aL
}
aV=l4
aM:dp=aV-3
if uint32(f)<uint32(dp){goto aN
}
aB=ab
ad=f
aO:if uint32(aV-1)<=uint32(ad){bp=aB
ae=ad
goto u
}
eM=int32(*_u16(a,uint32(aB)))
eN=int32(*_u16(a,uint32(ad)))
if eM!=eN{bp=aB
ae=ad
goto u
}
dy=2
bp=aB+dy
ae=ad+dy
u:if uint32(ae)<uint32(aV){goto aP
}
dz=ae
aQ:t=dz-f
v:if y==t+ab{goto aR
}
dM=t
aS:dN=dM+i
if uint32(dN+c)<uint32(p){goto aT
}
dO=g
aU:d=dN
aX=dO
h:if uint32(bn)<uint32(d){goto aV
}
ak=aR
dS=bn
al=aT
aW:bu=bE+bk&c<<3
eY=int32(*_u8(a,uint32(aX+c+d)))
eZ=int32(*_u8(a,uint32(l3+d)))
if uint32(eY)<uint32(eZ){goto aX
}
*_i32(a,uint32(Z))=c
if uint32(bm)<uint32(c){goto aY
}
u=ak
v=aE+12
w=al
x=aa
b:dZ=0
*_i32(a,uint32(v))=dZ
*_i32(a,uint32(x))=dZ
d0=u
d1=w-8
goto aq
ac:aL=aw
cl=ck
aZ:ev= *_i32(a,uint32(aL+g))
*_i32(a,uint32(K+int32(uint32(ev*900185344)>>(uint(J)%32))<<2))=aL
cm=1
cn=aL+cm
co=cl-cm
if co!=0{aL=cn
cl=co
goto aZ
}
cp=cn
goto ad
a0:o=int32(uint32(base.I32_ctz(bf^cw))>>3)
goto f
af:cu=N+g
cv=l4-3
if uint32(cv)<=uint32(l3){goto a1
}
cw= *_i32(a,uint32(cu))
if cw!=bf{goto a0
}
cx=4
cy=N+g
O=0
a2:cz=O+(l3+cx)
if uint32(cv)<=uint32(cz){goto a3
}
cA=O+4
cB= *_i32(a,uint32(cy+cx+O))
cC= *_i32(a,uint32(cz))
if cB==cC{O=cA
goto a2
}
o=int32(uint32(base.I32_ctz(cB^cC))>>3)+cA
goto f
i:if uint32(Q)<uint32(l4){goto a4
}
cF=Q
a5:o=cF-l3
goto f
a1:ax=cu
P=l3
a6:if uint32(l4-1)<=uint32(P){bg=ax
Q=P
goto i
}
eA=int32(*_u16(a,uint32(ax)))
eB=int32(*_u16(a,uint32(P)))
if eA!=eB{bg=ax
Q=P
goto i
}
cE=2
bg=ax+cE
Q=P+cE
goto i
a3:cD=4
ax=O+cy+cD
P=l3+O+cD
goto a6
a4:eC=int32(*_u8(a,uint32(bg)))
eD=int32(*_u8(a,uint32(Q)))
cF=Q+base.B2i32(eC==eD)
goto a5
a7:s=int32(uint32(base.I32_ctz(cI^cJ))>>3)
goto p
ag:aO=cG
goto ah
ai:cI= *_i32(a,uint32(R))
cJ= *_i32(a,uint32(l3))
if cI!=cJ{goto a7
}
cK=4
S=0
a8:cL=S+(l3+cK)
if uint32(cH)<=uint32(cL){goto a9
}
cM=S+4
cN= *_i32(a,uint32(S+(R+cK)))
cO= *_i32(a,uint32(cL))
if cN==cO{S=cM
goto a8
}
s=int32(uint32(base.I32_ctz(cO^cN))>>3)+cM
goto p
a9:cP=4
ay=R+S+cP
T=l3+S+cP
goto aj
ak:eG=int32(*_u8(a,uint32(bh)))
eH=int32(*_u8(a,uint32(U)))
cR=U+base.B2i32(eG==eH)
goto al
am:aP=l3+s
cS=l4-3
if uint32(cS)<=uint32(aP){goto ba
}
cT= *_i32(a,uint32(h))
cU= *_i32(a,uint32(aP))
if cT!=cU{goto bb
}
cV=4
cW=l3+s
V=0
bc:cX=cW+cV+V
if uint32(cS)<=uint32(cX){goto bd
}
cY=V+4
cZ= *_i32(a,uint32(V+(h+cV)))
c0= *_i32(a,uint32(cX))
if cZ==c0{V=cY
goto bc
}
bj=int32(uint32(base.I32_ctz(cZ^c0))>>3)+cY
w:c4=bj+s
goto an
bb:bj=int32(uint32(base.I32_ctz(cT^cU))>>3)
goto w
j:if uint32(X)<uint32(l4){goto be
}
c3=X
bf:bj=c3-aP
goto w
x:if uint32(l4-1)<=uint32(W){bi=az
X=W
goto j
}
eI=int32(*_u16(a,uint32(az)))
eJ=int32(*_u16(a,uint32(W)))
if eI!=eJ{bi=az
X=W
goto j
}
c2=2
bi=az+c2
X=W+c2
goto j
ba:az=h
W=aP
goto x
bd:c1=4
az=h+V+c1
W=cW+V+c1
goto x
be:eK=int32(*_u8(a,uint32(bi)))
eL=int32(*_u8(a,uint32(X)))
c3=X+base.B2i32(eK==eL)
goto bf
ao:if l3+o!=l4{Y=1
aA=o
goto c
}
goto ap
aF:bm=c9
goto aG
bg:u=ak
v=aZ
w=al
x=a0
goto b
aI:i=aQ
goto aJ
y:if uint32(l4-da)<=uint32(ai){bs=aD
aj=ai
goto z
}
eU=int32(*_u16(a,uint32(aD)))
eV=int32(*_u16(a,uint32(ai)))
if eU!=eV{bs=aD
aj=ai
goto z
}
dP=2
bs=aD+dP
aj=ai+dP
z:if uint32(aj)<uint32(l4){goto bh
}
dQ=aj
bi:d=dQ-f+i
aX=g
goto h
bj:d=int32(uint32(base.I32_ctz(dj^di))>>3)+i
aX=g
goto h
aK:dh=c+g+i
if uint32(dd)<=uint32(f){goto bk
}
di= *_i32(a,uint32(dh))
dj= *_i32(a,uint32(f))
if di!=dj{goto bj
}
aU=0
bl:dk=aU+(dg+(g+db))
bo=aU+(i+(l3+db))
if uint32(dd)<=uint32(bo){aD=dk
ai=bo
goto y
}
dl=aU+4
dm= *_i32(a,uint32(dk))
dn= *_i32(a,uint32(bo))
if dm==dn{aU=dl
goto bl
}
d=int32(uint32(base.I32_ctz(dm^dn))>>3)+dl+i
aX=g
goto h
bk:aD=dh
ai=f
goto y
bm:t=int32(uint32(base.I32_ctz(dq^dr))>>3)
goto v
aL:aV=do
goto aM
aN:dq= *_i32(a,uint32(ab))
dr= *_i32(a,uint32(f))
if dq!=dr{goto bm
}
ds=4
ac=0
bn:dt=ac+(f+ds)
if uint32(dp)<=uint32(dt){goto bo
}
du=ac+4
dv= *_i32(a,uint32(ac+(ab+ds)))
dw= *_i32(a,uint32(dt))
if dv==dw{ac=du
goto bn
}
t=int32(uint32(base.I32_ctz(dw^dv))>>3)+du
goto v
bo:dx=4
aB=ab+ac+dx
ad=f+ac+dx
goto aO
aP:eO=int32(*_u8(a,uint32(bp)))
eP=int32(*_u8(a,uint32(ae)))
dz=ae+base.B2i32(eO==eP)
goto aQ
aR:aW=f+t
dA=l4-3
if uint32(dA)<=uint32(aW){goto bp
}
dB= *_i32(a,uint32(h))
dC= *_i32(a,uint32(aW))
if dB!=dC{goto bq
}
dD=4
dE=f+t
af=0
br:dF=dE+dD+af
if uint32(dA)<=uint32(dF){goto bs
}
dG=af+4
dH= *_i32(a,uint32(af+(h+dD)))
dI= *_i32(a,uint32(dF))
if dH==dI{af=dG
goto br
}
br=int32(uint32(base.I32_ctz(dH^dI))>>3)+dG
A:dM=br+t
goto aS
bq:br=int32(uint32(base.I32_ctz(dB^dC))>>3)
goto A
k:if uint32(ah)<uint32(l4){goto bt
}
dL=ah
bu:br=dL-aW
goto A
B:if uint32(l4-1)<=uint32(ag){bq=aC
ah=ag
goto k
}
eQ=int32(*_u16(a,uint32(aC)))
eR=int32(*_u16(a,uint32(ag)))
if eQ!=eR{bq=aC
ah=ag
goto k
}
dK=2
bq=aC+dK
ah=ag+dK
goto k
bp:aC=h
ag=aW
goto B
bs:dJ=4
aC=h+af+dJ
ag=dE+af+dJ
goto B
bt:eS=int32(*_u8(a,uint32(bq)))
eT=int32(*_u8(a,uint32(ah)))
dL=ah+base.B2i32(eS==eT)
goto bu
aT:dO=ao
goto aU
bh:eW=int32(*_u8(a,uint32(bs)))
eX=int32(*_u8(a,uint32(aj)))
dQ=aj+base.B2i32(eW==eX)
goto bi
aV:dR=l0+aR<<3
*_i32(a,uint32(dR)+4)=d
*_i32(a,uint32(dR))=b+dc-c
if uint32(aT-c)<uint32(d){goto bv
}
aY=aT
bw:bt=aR+1
if 4096<uint32(d){u=bt
v=Z
w=aY
x=aa
goto b
}
if l3+d==l4{u=bt
v=Z
w=aY
x=aa
goto b
}
ak=bt
dS=d
al=aY
goto aW
bv:aY=d+c
goto bw
C:dX=df-1
if dX==0{u=ak
v=aZ
w=al
x=a0
goto b
}
dY= *_i32(a,uint32(dV))
if uint32(aK)<=uint32(dY){aQ=dU
c=dY
aR=ak
aS=dW
Z=aZ
bn=dS
aT=al
aa=a0
df=dX
goto aH
}
goto bg
bx:dT=bu+4
dU=d
dV=dT
dW=aS
aZ=Z
a0=dT
goto C
aX: *_i32(a,uint32(aa))=c
if uint32(bm)<uint32(c){goto bx
}
u=ak
v=Z
w=al
x=aE+12
goto b
aY:dU=aQ
dV=bu
dW=d
aZ=bu
a0=aa
goto C
}
func Fn15003(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ai,b9,ca,cb,R,aj,S,ak,cc,cd,ce,B,al,am,cf,T int32
var an,cg,ao,ch,ap,ci,cj,aq,I,ar,as,U,ck,at,cl,j int32
var b,au,av,aw,cm,cn,ax,co,cp,ay,az,cq,cr,cs,ct,aA int32
var aB,aC,f,cu,cv,cw,cx,cy,cz,aD,cA,cB,cC,aE,cD,aF int32
var V,cE,aG,cF,k,c,aH,aI,aJ,cG,cH,aK,cI,cJ,aL,aM int32
var cK,cL,cM,cN,aN,aO,aP,g,cO,cP,cQ,cR,cS,cT,aQ,cU int32
var cV,cW,J,aR,C,cX,K,cY,aS,cZ,c0,c1,c2,c3,c4,aT int32
var aU,L,c5,c6,aV,W,c7,aW,X,c8,aX,aY,aZ,N,a0,a1 int32
var o,a2,c9,da,db,dc,O,p,a3,u,v,P,a4,dd,de,df int32
var dg,dh,di,D,q,a5,a6,dj,r,dk,a7,a8,dl,dm,a9,ba int32
var dn,do,bb,bc,dp,dq,bd,be,dr,ds,bf,bg,dt,du,bh,bi int32
var dv,dw,bj,bk,dx,dy,s,bl,E,dz,dA,t,x,y,bm,bn int32
var Q,z,dB,dC,dD,bo,A,dE,Y,F,bp,G,dF,dG,bq,dH int32
var Z,br,dI,dJ,bs,dK,bt,dL,bu,dM,dN,aa,bv,dO,bw,bx int32
var dP,ab,dQ,ac,dR,by,dS,dT,dU,ad,w,dV,dW,bz,dX,dY int32
var dZ,d0,d1,d2,bA,bB,d3,bC,ae,bD,bE,af,d4,bF,d5,l int32
var d,bG,bH,bI,d6,d7,bJ,d8,d9,bK,bL,ea,eb,ec,ed,bM int32
var bN,bO,h,ee,ef,eg,eh,ei,ej,bP,ek,el,em,en,eo,ep int32
var H,bQ,bR,eq,bS,bT,er,bU,es,bV,et,eu,ev,ew,bW,ag int32
var ex,bX,ey,ez,n,e,bY,bZ,b0,eA,eB,b1,eC,eD,b2,b3 int32
var eE,eF,eG,eH,b4,b5,b6,i,eI,eJ,eK,eL,eM,eN,b7,eO int32
var eP,b8,eQ,eR,eS,ah,eT,eU int32
ai=l0+148
d:b9= *_i32(a,uint32(l0)+116)
if 262<=uint32(b9){goto o
}
Fn14997(m,l0)
a=m.M
R= *_i32(a,uint32(l0)+116)
if l1!=0{goto g
}
if 262<=uint32(R){goto g
}
return 0
p:return 0
e:if uint32(F)<3{goto h
}
if uint32(F)<uint32(Y){goto h
}
bp= *_i32(a,uint32(l0)+uint32(_consts[15]))
G=1
*_i32(a,uint32(l0)+uint32(_consts[15]))=bp+G
dF= *_i32(a,uint32(l0)+116)
dG= *_i32(a,uint32(l0)+uint32(_consts[16]))
bq= *_i32(a,uint32(l0)+108)
dH= *_i32(a,uint32(l0)+100)
Z=bq+(dH^ -1)
*_u8(a,uint32(bp+dG))=uint8(Z)
br= *_i32(a,uint32(l0)+uint32(_consts[15]))
*_i32(a,uint32(l0)+uint32(_consts[15]))=br+G
dI= *_i32(a,uint32(l0)+uint32(_consts[16]))
dJ=int32(uint32(Z)>>8)
*_u8(a,uint32(br+dI))=uint8(dJ)
bs= *_i32(a,uint32(l0)+uint32(_consts[15]))
*_i32(a,uint32(l0)+uint32(_consts[15]))=bs+G
dK= *_i32(a,uint32(l0)+uint32(_consts[16]))
bt=F-3
*_u8(a,uint32(bs+dK))=uint8(bt)
dL=int32(*_u8(a,uint32(bt&255)+uint32(_consts[17])))
bu=l0+1176+dL<<2
dM=int32(*_u16(a,uint32(bu)))
dN=dM+G
*_u16(a,uint32(bu))=uint16(dN)
aa=(Z-G)&65535
if uint32(aa)<256{goto q
}
bv=int32(uint32(aa)>>7)+24047872
r:dO=int32(*_u8(a,uint32(bv)))
bw=2
bx=l0+2440+dO<<(uint(bw)%32)
dP=int32(*_u16(a,uint32(bx)))
ab=1
dQ=dP+ab
*_u16(a,uint32(bx))=uint16(dQ)
ac= *_i32(a,uint32(l0)+120)
*_i32(a,uint32(l0)+120)=ac-bw
dR= *_i32(a,uint32(l0)+116)
*_i32(a,uint32(l0)+116)=dR-ac+ab
by=3
dS= *_i32(a,uint32(l0)+108)
dT= *_i32(a,uint32(l0)+uint32(_consts[18]))
dU= *_i32(a,uint32(l0)+uint32(_consts[15]))
ad=ac-by
w=dS+ab
s: *_i32(a,uint32(l0)+108)=w
if uint32(w)<=uint32(dF+bq-by){goto t
}
u: *_i32(a,uint32(l0)+120)=ad
bC=1
ae=w+bC
bD=ad-bC
if bD!= -1{ad=bD
w=ae
goto s
}
*_i32(a,uint32(l0)+108)=ae
*_i32(a,uint32(l0)+96)=2
*_i32(a,uint32(l0)+104)=0
if dT!=dU{goto d
}
bE=0
af= *_i32(a,uint32(l0)+92)
if bE<=af{goto v
}
bF=bE
w:Fn15016(m,l0,bF,ae-af,0)
a=m.M
d5= *_i32(a,uint32(l0)+108)
*_i32(a,uint32(l0)+92)=d5
l= *_i32(a,uint32(l0))
d= *_i32(a,uint32(l)+28)
bG= *_i32(a,uint32(d)+uint32(_consts[19]))
if bG==16{goto x
}
if bG<8{goto y
}
bL= *_i32(a,uint32(d)+20)
*_i32(a,uint32(d)+20)=bL+1
ea= *_i32(a,uint32(d)+8)
eb=int32(*_u8(a,uint32(d)+uint32(_consts[20])))
*_u8(a,uint32(bL+ea))=uint8(eb)
ec=int32(*_u8(a,uint32(d)+uint32(_consts[21])))
*_u16(a,uint32(d)+uint32(_consts[20]))=uint16(ec)
ed= *_i32(a,uint32(d)+uint32(_consts[19]))
bM=ed-8
z: *_i32(a,uint32(d)+uint32(_consts[19]))=bM
y:bN= *_i32(a,uint32(d)+20)
bO= *_i32(a,uint32(l)+16)
if uint32(bN)<uint32(bO){goto A
}
h=bO
B:if h==0{goto i
}
if h!=0{goto C
}
D:eg= *_i32(a,uint32(l)+12)
*_i32(a,uint32(l)+12)=eg+h
eh= *_i32(a,uint32(d)+16)
*_i32(a,uint32(d)+16)=eh+h
ei= *_i32(a,uint32(l)+20)
*_i32(a,uint32(l)+20)=ei+h
ej= *_i32(a,uint32(l)+16)
*_i32(a,uint32(l)+16)=ej-h
bP= *_i32(a,uint32(d)+20)
*_i32(a,uint32(d)+20)=bP-h
if h!=bP{goto i
}
ek= *_i32(a,uint32(d)+8)
*_i32(a,uint32(d)+16)=ek
i:el= *_i32(a,uint32(l0))
em= *_i32(a,uint32(el)+16)
if em!=0{goto d
}
return 0
j:C=2
cX= *_i32(a,uint32(l0)+64)
K= *_i32(a,uint32(l0)+108)
cY= *_i32(a,uint32(l0)+52)
aS=1
cZ= *_i32(a,uint32(l0)+68)
c0= *_i32(a,uint32(l0)+84)
c1= *_i32(a,uint32(l0)+56)
c2=int32(*_u8(a,uint32(c1+K+C)))
c3= *_i32(a,uint32(l0)+72)
c4= *_i32(a,uint32(l0)+88)
aT=c0&int32(int64(c2)^int64(c3<<(uint(c4)%32)))
aU=cZ+aT<<(uint(aS)%32)
L=int32(*_u16(a,uint32(aU)))
*_u16(a,uint32(cX+K&cY<<(uint(aS)%32)))=uint16(L)
*_i32(a,uint32(l0)+120)=J
*_i32(a,uint32(l0)+100)=aR
*_i32(a,uint32(l0)+96)=C
*_i32(a,uint32(l0)+72)=aT
*_u16(a,uint32(aU))=uint16(K)
if L==0{Y=C
F=J
goto e
}
c5= *_i32(a,uint32(l0)+128)
if uint32(c5)<=uint32(J){A=C
goto b
}
c6= *_i32(a,uint32(l0)+44)
if uint32(c6-262)<uint32(K-L){A=C
goto b
}
aV= *_i32(a,uint32(l0)+124)
W= *_i32(a,uint32(l0)+120)
c7= *_i32(a,uint32(l0)+140)
if uint32(W)<uint32(c7){goto E
}
aW=int32(uint32(aV)>>2)
F:X= *_i32(a,uint32(l0)+108)
c8= *_i32(a,uint32(l0)+44)
aX=X-c8+262
if uint32(aX)<=uint32(X){goto G
}
aY=0
H:aZ= *_i32(a,uint32(l0)+144)
N= *_i32(a,uint32(l0)+116)
if uint32(aZ)<uint32(N){goto I
}
a0=N
J:a1= *_i32(a,uint32(l0)+56)
o=a1+X
a2=W+o
c9=int32(*_u8(a,uint32(a2)))
da=int32(*_u8(a,uint32(a2-1)))
db= *_i32(a,uint32(l0)+52)
dc= *_i32(a,uint32(l0)+64)
O=L
p=W
a3=aW
u=c9
v=da
K:P=O+a1
a4=P+p
dd=int32(*_u8(a,uint32(a4)))
if dd!=u{t=p
x=u
y=v
goto c
}
de=int32(*_u8(a,uint32(a4-1)))
if de!=v{t=p
x=u
y=v
goto c
}
df=int32(*_u8(a,uint32(P)))
dg=int32(*_u8(a,uint32(o)))
if df!=dg{t=p
x=u
y=v
goto c
}
dh=int32(*_u8(a,uint32(P)+1))
di=int32(*_u8(a,uint32(o)+1))
if dh!=di{t=p
x=u
y=v
goto c
}
D=0
L:q=o+D
a5=3
a6=q+a5
dj=int32(*_u8(a,uint32(a6)))
r=D+P
dk=int32(*_u8(a,uint32(r+a5)))
if dj!=dk{s=a6
goto a
}
a7=4
a8=q+a7
dl=int32(*_u8(a,uint32(a8)))
dm=int32(*_u8(a,uint32(r+a7)))
if dl!=dm{s=a8
goto a
}
a9=5
ba=q+a9
dn=int32(*_u8(a,uint32(ba)))
do=int32(*_u8(a,uint32(r+a9)))
if dn!=do{s=ba
goto a
}
bb=6
bc=q+bb
dp=int32(*_u8(a,uint32(bc)))
dq=int32(*_u8(a,uint32(r+bb)))
if dp!=dq{s=bc
goto a
}
bd=7
be=q+bd
dr=int32(*_u8(a,uint32(be)))
ds=int32(*_u8(a,uint32(r+bd)))
if dr!=ds{s=be
goto a
}
bf=8
bg=q+bf
dt=int32(*_u8(a,uint32(bg)))
du=int32(*_u8(a,uint32(r+bf)))
if dt!=du{s=bg
goto a
}
bh=9
bi=q+bh
dv=int32(*_u8(a,uint32(bi)))
dw=int32(*_u8(a,uint32(r+bh)))
if dv!=dw{s=bi
goto a
}
bj=D+8
bk=10
dx=int32(*_u8(a,uint32(q+bk)))
dy=int32(*_u8(a,uint32(r+bk)))
if dx==dy{goto M
}
N:s=bj+o+2
a:bl=s-(o+258)
E=bl+258
if E<=p{t=p
x=u
y=v
goto c
}
*_i32(a,uint32(l0)+112)=O
if a0<=E{goto O
}
dz=int32(*_u8(a,uint32(E+o)))
dA=int32(*_u8(a,uint32(bl+o+257)))
t=E
x=dz
y=dA
c:bm=int32(*_u16(a,uint32(dc+O&db<<1)))
if uint32(bm)<=uint32(aY){Q=t
goto k
}
bn=a3-1
if bn!=0{O=bm
p=t
a3=bn
u=x
v=y
goto K
}
Q=t
k:if uint32(Q)<uint32(N){goto P
}
z=N
Q: *_i32(a,uint32(l0)+96)=z
if 5<uint32(z){A=z
goto b
}
dB= *_i32(a,uint32(l0)+136)
if dB!=1{goto R
}
S:bo=2
*_i32(a,uint32(l0)+96)=bo
A=bo
b:dE= *_i32(a,uint32(l0)+120)
Y=A
F=dE
goto e
o:ca= *_i32(a,uint32(l0)+112)
cb= *_i32(a,uint32(l0)+96)
J=cb
aR=ca
goto j
g:if R!=0{goto T
}
cc= *_i32(a,uint32(l0)+104)
if cc!=0{goto U
}
V:aq=2
I= *_i32(a,uint32(l0)+108)
if uint32(aq)<=uint32(I){goto W
}
ar=I
X: *_i32(a,uint32(l0)+uint32(_consts[22]))=ar
if l1==4{goto Y
}
cD= *_i32(a,uint32(l0)+uint32(_consts[15]))
if cD==0{goto l
}
aF=0
V= *_i32(a,uint32(l0)+92)
if aF<=V{goto Z
}
aG=aF
aa:Fn15016(m,l0,aG,I-V,0)
a=m.M
cF= *_i32(a,uint32(l0)+108)
*_i32(a,uint32(l0)+92)=cF
k= *_i32(a,uint32(l0))
c= *_i32(a,uint32(k)+28)
aH= *_i32(a,uint32(c)+uint32(_consts[19]))
if aH==16{goto ab
}
if aH<8{goto ac
}
aM= *_i32(a,uint32(c)+20)
*_i32(a,uint32(c)+20)=aM+1
cK= *_i32(a,uint32(c)+8)
cL=int32(*_u8(a,uint32(c)+uint32(_consts[20])))
*_u8(a,uint32(aM+cK))=uint8(cL)
cM=int32(*_u8(a,uint32(c)+uint32(_consts[21])))
*_u16(a,uint32(c)+uint32(_consts[20]))=uint16(cM)
cN= *_i32(a,uint32(c)+uint32(_consts[19]))
aN=cN-8
ad: *_i32(a,uint32(c)+uint32(_consts[19]))=aN
ac:aO= *_i32(a,uint32(c)+20)
aP= *_i32(a,uint32(k)+16)
if uint32(aO)<uint32(aP){goto ae
}
g=aP
af:if g==0{goto m
}
if g!=0{goto ag
}
ah:cQ= *_i32(a,uint32(k)+12)
*_i32(a,uint32(k)+12)=cQ+g
cR= *_i32(a,uint32(c)+16)
*_i32(a,uint32(c)+16)=cR+g
cS= *_i32(a,uint32(k)+20)
*_i32(a,uint32(k)+20)=cS+g
cT= *_i32(a,uint32(k)+16)
*_i32(a,uint32(k)+16)=cT-g
aQ= *_i32(a,uint32(c)+20)
*_i32(a,uint32(c)+20)=aQ-g
if g!=aQ{goto m
}
cU= *_i32(a,uint32(c)+8)
*_i32(a,uint32(c)+16)=cU
m:cV= *_i32(a,uint32(l0))
cW= *_i32(a,uint32(cV)+16)
if cW!=0{goto l
}
return 0
T:aj= *_i32(a,uint32(l0)+112)
S= *_i32(a,uint32(l0)+96)
if 2<uint32(R){J=S
aR=aj
goto j
}
*_i32(a,uint32(l0)+100)=aj
*_i32(a,uint32(l0)+120)=S
ak=2
*_i32(a,uint32(l0)+96)=ak
Y=ak
F=S
goto e
U:cd= *_i32(a,uint32(l0)+56)
ce= *_i32(a,uint32(l0)+108)
B=1
al=int32(*_u8(a,uint32(cd+ce-B)))
am= *_i32(a,uint32(l0)+uint32(_consts[15]))
*_i32(a,uint32(l0)+uint32(_consts[15]))=am+B
cf= *_i32(a,uint32(l0)+uint32(_consts[16]))
T=0
*_u8(a,uint32(am+cf))=uint8(T)
an= *_i32(a,uint32(l0)+uint32(_consts[15]))
*_i32(a,uint32(l0)+uint32(_consts[15]))=an+B
cg= *_i32(a,uint32(l0)+uint32(_consts[16]))
*_u8(a,uint32(an+cg))=uint8(T)
ao= *_i32(a,uint32(l0)+uint32(_consts[15]))
*_i32(a,uint32(l0)+uint32(_consts[15]))=ao+B
ch= *_i32(a,uint32(l0)+uint32(_consts[16]))
*_u8(a,uint32(ao+ch))=uint8(al)
*_i32(a,uint32(l0)+104)=T
ap=ai+al<<2
ci=int32(*_u16(a,uint32(ap)))
cj=ci+B
*_u16(a,uint32(ap))=uint16(cj)
goto V
W:ar=aq
goto X
Y:as=0
U= *_i32(a,uint32(l0)+92)
if as<=U{goto ai
}
at=as
aj:Fn15016(m,l0,at,I-U,1)
a=m.M
cl= *_i32(a,uint32(l0)+108)
*_i32(a,uint32(l0)+92)=cl
j= *_i32(a,uint32(l0))
b= *_i32(a,uint32(j)+28)
au= *_i32(a,uint32(b)+uint32(_consts[19]))
if au==16{goto ak
}
if au<8{goto al
}
az= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=az+1
cq= *_i32(a,uint32(b)+8)
cr=int32(*_u8(a,uint32(b)+uint32(_consts[20])))
*_u8(a,uint32(az+cq))=uint8(cr)
cs=int32(*_u8(a,uint32(b)+uint32(_consts[21])))
*_u16(a,uint32(b)+uint32(_consts[20]))=uint16(cs)
ct= *_i32(a,uint32(b)+uint32(_consts[19]))
aA=ct-8
am: *_i32(a,uint32(b)+uint32(_consts[19]))=aA
al:aB= *_i32(a,uint32(b)+20)
aC= *_i32(a,uint32(j)+16)
if uint32(aB)<uint32(aC){goto an
}
f=aC
ao:if f==0{goto n
}
if f!=0{goto ap
}
aq:cw= *_i32(a,uint32(j)+12)
*_i32(a,uint32(j)+12)=cw+f
cx= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=cx+f
cy= *_i32(a,uint32(j)+20)
*_i32(a,uint32(j)+20)=cy+f
cz= *_i32(a,uint32(j)+16)
*_i32(a,uint32(j)+16)=cz-f
aD= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=aD-f
if f!=aD{goto n
}
cA= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+16)=cA
n:cB= *_i32(a,uint32(l0))
cC= *_i32(a,uint32(cB)+16)
if cC!=0{goto ar
}
aE=2
as:return aE
ai:ck= *_i32(a,uint32(l0)+56)
at=ck+U
goto aj
ak:av= *_i32(a,uint32(b)+20)
aw=1
*_i32(a,uint32(b)+20)=av+aw
cm= *_i32(a,uint32(b)+8)
cn=int32(*_u8(a,uint32(b)+uint32(_consts[20])))
*_u8(a,uint32(av+cm))=uint8(cn)
ax= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=ax+aw
co= *_i32(a,uint32(b)+8)
cp=int32(*_u8(a,uint32(b)+uint32(_consts[21])))
*_u8(a,uint32(ax+co))=uint8(cp)
ay=0
*_u16(a,uint32(b)+uint32(_consts[20]))=uint16(ay)
aA=ay
goto am
an:f=aB
goto ao
ap:cu= *_i32(a,uint32(j)+12)
cv= *_i32(a,uint32(b)+16)
base.MemoryCopy(m,cu,cv,f)
goto aq
ar:aE=3
goto as
l:return 1
Z:cE= *_i32(a,uint32(l0)+56)
aG=cE+V
goto aa
ab:aI= *_i32(a,uint32(c)+20)
aJ=1
*_i32(a,uint32(c)+20)=aI+aJ
cG= *_i32(a,uint32(c)+8)
cH=int32(*_u8(a,uint32(c)+uint32(_consts[20])))
*_u8(a,uint32(aI+cG))=uint8(cH)
aK= *_i32(a,uint32(c)+20)
*_i32(a,uint32(c)+20)=aK+aJ
cI= *_i32(a,uint32(c)+8)
cJ=int32(*_u8(a,uint32(c)+uint32(_consts[21])))
*_u8(a,uint32(aK+cI))=uint8(cJ)
aL=0
*_u16(a,uint32(c)+uint32(_consts[20]))=uint16(aL)
aN=aL
goto ad
ae:g=aO
goto af
ag:cO= *_i32(a,uint32(k)+12)
cP= *_i32(a,uint32(c)+16)
base.MemoryCopy(m,cO,cP,g)
goto ah
E:aW=aV
goto F
G:aY=aX
goto H
I:a0=aZ
goto J
M:if uint32(D+2)<250{D=bj
goto L
}
goto N
O:Q=E
goto k
P:z=Q
goto Q
R:if z!=3{A=z
goto b
}
dC= *_i32(a,uint32(l0)+108)
dD= *_i32(a,uint32(l0)+112)
if uint32(dC-dD)<4097{A=3
goto b
}
goto S
h:en= *_i32(a,uint32(l0)+104)
if en!=0{goto at
}
ah=1
*_i32(a,uint32(l0)+104)=ah
eT= *_i32(a,uint32(l0)+108)
*_i32(a,uint32(l0)+108)=eT+ah
eU= *_i32(a,uint32(l0)+116)
*_i32(a,uint32(l0)+116)=eU-ah
goto d
q:bv=24047616+aa
goto r
t:dV= *_i32(a,uint32(l0)+64)
dW= *_i32(a,uint32(l0)+52)
bz=1
dX= *_i32(a,uint32(l0)+68)
dY= *_i32(a,uint32(l0)+84)
dZ= *_i32(a,uint32(l0)+56)
d0=int32(*_u8(a,uint32(dZ+w+2)))
d1= *_i32(a,uint32(l0)+72)
d2= *_i32(a,uint32(l0)+88)
bA=dY&int32(int64(d0)^int64(d1<<(uint(d2)%32)))
bB=dX+bA<<(uint(bz)%32)
d3=int32(*_u16(a,uint32(bB)))
*_u16(a,uint32(dV+dW&w<<(uint(bz)%32)))=uint16(d3)
*_i32(a,uint32(l0)+72)=bA
*_u16(a,uint32(bB))=uint16(w)
goto u
v:d4= *_i32(a,uint32(l0)+56)
bF=d4+af
goto w
x:bH= *_i32(a,uint32(d)+20)
bI=1
*_i32(a,uint32(d)+20)=bH+bI
d6= *_i32(a,uint32(d)+8)
d7=int32(*_u8(a,uint32(d)+uint32(_consts[20])))
*_u8(a,uint32(bH+d6))=uint8(d7)
bJ= *_i32(a,uint32(d)+20)
*_i32(a,uint32(d)+20)=bJ+bI
d8= *_i32(a,uint32(d)+8)
d9=int32(*_u8(a,uint32(d)+uint32(_consts[21])))
*_u8(a,uint32(bJ+d8))=uint8(d9)
bK=0
*_u16(a,uint32(d)+uint32(_consts[20]))=uint16(bK)
bM=bK
goto z
A:h=bN
goto B
C:ee= *_i32(a,uint32(l)+12)
ef= *_i32(a,uint32(d)+16)
base.MemoryCopy(m,ee,ef,h)
goto D
at:eo= *_i32(a,uint32(l0)+56)
ep= *_i32(a,uint32(l0)+108)
H=1
bQ=int32(*_u8(a,uint32(eo+ep-H)))
bR= *_i32(a,uint32(l0)+uint32(_consts[15]))
*_i32(a,uint32(l0)+uint32(_consts[15]))=bR+H
eq= *_i32(a,uint32(l0)+uint32(_consts[16]))
bS=0
*_u8(a,uint32(bR+eq))=uint8(bS)
bT= *_i32(a,uint32(l0)+uint32(_consts[15]))
*_i32(a,uint32(l0)+uint32(_consts[15]))=bT+H
er= *_i32(a,uint32(l0)+uint32(_consts[16]))
*_u8(a,uint32(bT+er))=uint8(bS)
bU= *_i32(a,uint32(l0)+uint32(_consts[15]))
*_i32(a,uint32(l0)+uint32(_consts[15]))=bU+H
es= *_i32(a,uint32(l0)+uint32(_consts[16]))
*_u8(a,uint32(bU+es))=uint8(bQ)
bV=ai+bQ<<2
et=int32(*_u16(a,uint32(bV)))
eu=et+H
*_u16(a,uint32(bV))=uint16(eu)
ev= *_i32(a,uint32(l0)+uint32(_consts[15]))
ew= *_i32(a,uint32(l0)+uint32(_consts[18]))
if ev!=ew{goto f
}
bW=0
ag= *_i32(a,uint32(l0)+92)
if bW<=ag{goto au
}
bX=bW
av:ey= *_i32(a,uint32(l0)+108)
Fn15016(m,l0,bX,ey-ag,0)
a=m.M
ez= *_i32(a,uint32(l0)+108)
*_i32(a,uint32(l0)+92)=ez
n= *_i32(a,uint32(l0))
e= *_i32(a,uint32(n)+28)
bY= *_i32(a,uint32(e)+uint32(_consts[19]))
if bY==16{goto aw
}
if bY<8{goto ax
}
b3= *_i32(a,uint32(e)+20)
*_i32(a,uint32(e)+20)=b3+1
eE= *_i32(a,uint32(e)+8)
eF=int32(*_u8(a,uint32(e)+uint32(_consts[20])))
*_u8(a,uint32(b3+eE))=uint8(eF)
eG=int32(*_u8(a,uint32(e)+uint32(_consts[21])))
*_u16(a,uint32(e)+uint32(_consts[20]))=uint16(eG)
eH= *_i32(a,uint32(e)+uint32(_consts[19]))
b4=eH-8
ay: *_i32(a,uint32(e)+uint32(_consts[19]))=b4
ax:b5= *_i32(a,uint32(e)+20)
b6= *_i32(a,uint32(n)+16)
if uint32(b5)<uint32(b6){goto az
}
i=b6
aA:if i==0{goto f
}
if i!=0{goto aB
}
aC:eK= *_i32(a,uint32(n)+12)
*_i32(a,uint32(n)+12)=eK+i
eL= *_i32(a,uint32(e)+16)
*_i32(a,uint32(e)+16)=eL+i
eM= *_i32(a,uint32(n)+20)
*_i32(a,uint32(n)+20)=eM+i
eN= *_i32(a,uint32(n)+16)
*_i32(a,uint32(n)+16)=eN-i
b7= *_i32(a,uint32(e)+20)
*_i32(a,uint32(e)+20)=b7-i
if i!=b7{goto f
}
eO= *_i32(a,uint32(e)+8)
*_i32(a,uint32(e)+16)=eO
f:eP= *_i32(a,uint32(l0)+108)
b8=1
*_i32(a,uint32(l0)+108)=eP+b8
eQ= *_i32(a,uint32(l0)+116)
*_i32(a,uint32(l0)+116)=eQ-b8
eR= *_i32(a,uint32(l0))
eS= *_i32(a,uint32(eR)+16)
if eS!=0{goto d
}
goto p
au:ex= *_i32(a,uint32(l0)+56)
bX=ex+ag
goto av
aw:bZ= *_i32(a,uint32(e)+20)
b0=1
*_i32(a,uint32(e)+20)=bZ+b0
eA= *_i32(a,uint32(e)+8)
eB=int32(*_u8(a,uint32(e)+uint32(_consts[20])))
*_u8(a,uint32(bZ+eA))=uint8(eB)
b1= *_i32(a,uint32(e)+20)
*_i32(a,uint32(e)+20)=b1+b0
eC= *_i32(a,uint32(e)+8)
eD=int32(*_u8(a,uint32(e)+uint32(_consts[21])))
*_u8(a,uint32(b1+eC))=uint8(eD)
b2=0
*_u16(a,uint32(e)+uint32(_consts[20]))=uint16(b2)
b4=b2
goto ay
az:i=b5
goto aA
aB:eI= *_i32(a,uint32(n)+12)
eJ= *_i32(a,uint32(e)+16)
base.MemoryCopy(m,eI,eJ,i)
goto aC
}
func Fn15892(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var f,bd,be,bf,b,ah,ai,bg,bh,j,c,w,bi,E,bj,aj int32
var L,bk,bl,bm,bn,o,ak,bo,N,d,g,al,F,bp,k,bq int32
var br,bs,bt,bu,am,x,bv,an,y,z,bw,ao,ap,O,aq,P int32
var ar,as,A,at,bx,Q,by,au,av,bz,bA,bB,bC,bD,t,bE int32
var R,bF,aw,bG,bH,S,bI,bJ,T,bK,bL,bM,bN,bO,bP,bQ int32
var ax,bR,bS,bT,bU,bV,bW,bX,bY,bZ,b0,b1,b2,b3,b4,b5 int32
var b6,e,b7,b8,b9,ca,U,cb,cc,ay,B,cd,ce,cf,cg,az int32
var ch,ci,aA,cj,ck,cl,aB,cm,V,aC,aD,cn,co,cp,cq,u int32
var aE,l,p,W,aF,cr,aG,q,G,X,aH,aI,aJ,v,aK,aL int32
var cs,Y,ct,aM,cu,cv,cw,C,cx,cy,aN,aO,aP,aQ,cz,aR int32
var Z,cA,cB,aS,cC,cD,aT,aU,aa,cE,cF,cG,cH,r,aV,aW int32
var aX,cI,H,cJ,aY,aZ,I,cK,a0,a1,cL,a2,a3,cM,cN,a4 int32
var cO,ab,cP,a5,J,D,a6,cQ,a7,cR,cS,a8,ac,ad,ae,K int32
var cT,h,i,cU,cV,af,ag,cW,a9,cX,ba,cY,n,cZ,c0,bb int32
var bc,c1,s int32
f=0
bd=m.G0
be=m.G4
if bd-be<65536{goto D
}
bf=m.G0
b=bf-16
m.G0=b
*_i32(a,uint32(b)+8)=0
if l4!=0{goto E
}
bh=int32(*_u8(a,uint32(l2)+50))
j=int32(uint32(bh&32)>>5)
m:if l3!=0{goto F
}
c=9844351
G:w= *_i32(a,uint32(l2))
if w==1{goto H
}
I:E= *_i32(a,uint32(l2)+48)
if E&256==0{goto J
}
K:if l7!=0{N=w
d=c
g=f
goto n
}
if l6==0{goto L
}
M:if w==1{goto N
}
L= *_i32(a,uint32(l2)+48)
if L&64!=0{goto o
}
if L&16777600!=256{o=f
goto g
}
if L&33554432!=0{goto p
}
o:bk=Fn16061(m,c)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
o=bk
g:if o!=0{goto O
}
ak=c
P:bo= *_i32(a,uint32(l2))
N=bo
d=ak
g=o
n:if N!=1{goto Q
}
k=l2
R:bq= *_i32(a,uint32(l0))
switch bq-1{case 0:goto S
case 1:goto T
default:n=g
}
d:if n==0{goto i
}
cZ= *(*int32)(unsafe.Add(a,_consts[6]))
m.T0[cZ].(func(*base.Module,int32))(m,n)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
i:bb= -1
bc= *_i32(a,uint32(b)+8)
if bc==0{s=bb
goto e
}
Fn16058(m,bc)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
s=bb
e:m.G0=b+16
return s
D:base.Wasm_trap_unreachable()
for{}
E:ah=1
ai= *_i32(a,uint32(l4))
if ai==0{j=ah
goto m
}
Fn16058(m,ai)
a=m.M
bg=m.ExcPending
if bg==0{*_i32(a,uint32(l4))=0
j=ah
goto m
}
a:return 0
F:c=l3
goto G
q:Fn15891(m,l0,8924238,ba)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
n=p
goto d
U:a9= *_i32(a,uint32(b)+8)
if a9==0{s=h
goto e
}
Fn16058(m,a9)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
s=h
goto e
j:af= *_i32(a,uint32(b)+8)
if l4!=0{goto V
}
ag=0
if af==ag{s=ag
goto e
}
Fn16058(m,af)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
s=ag
goto e
c:if i!=0{goto W
}
X:if h!=0{goto U
}
goto j
k:Fn15899(m,l0,K,l1,ad,l2)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
h=K
i=ae
goto c
Y:if E&128==0{goto j
}
H=l2
Z:cJ= *_i32(a,uint32(H))
if cJ==4{goto aa
}
ab:Fn15891(m,l0,8924238,8588362)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
goto i
ac:Fn15891(m,l0,8924238,8919850)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
n=g
goto d
J:if E&64==0{goto Y
}
aC=0
*_i32(a,uint32(b)+4)=aC
if l7!=0{l=c
p=f
W=aC
goto r
}
if E&268435456|l6==0{l=c
p=f
W=1
goto r
}
if w==1{goto ad
}
ae:cn=Fn16061(m,c)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
u=cn
l:if u!=0{goto af
}
aE=c
ag:l=aE
p=u
W=0
r:if j!=0{goto ah
}
aF=0
ai:cr= *_i32(a,uint32(l2)+28)
aG=0
q=l
G=aG
X=aG
s:aH=int32(*_u8(a,uint32(q)))
aI=aH-9
if int32(1)<<(uint(aI)%32)&8388627!=0{goto aj
}
aJ=0
ak:if aJ!=0{goto al
}
v=0
aK=aH
am:switch aK&255{case 0,9,10,13,32:goto an
default:}
aL=1
cs=int32(*_u8(a,uint32(q+v+aL)))
v=v+aL
aK=cs
goto am
H:bi= *_i32(a,uint32(l2)+88)
if bi==46{goto K
}
goto I
L:bj=int32(*_u8(a,uint32(l2)+51))
if bj&16==0{N=w
d=c
g=f
goto n
}
goto M
p:bm=Fn16060(m,c)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
o=bm
goto g
N:aj= *_i32(a,uint32(l2)+88)
switch aj-1{case 0:o=f
goto g
case 1:goto p
default:}
if aj!=46{goto o
}
o=f
goto g
O:ak=o
goto P
Q:al=l2
ao:F= *_i32(a,uint32(al)+64)
if F==0{goto ac
}
bp= *_i32(a,uint32(F))
if bp!=1{al=F
goto ao
}
k=F
goto R
b:if e!=0{goto ap
}
cg=int32(*_u8(a,uint32(l2)+51))
if cg&8==0{goto aq
}
az=0
ch= *_i32(a,uint32(k)+88)
ci= *_i32(a,uint32(b)+8)
aA=Fn15897(m,l0,l1,l2,ch,d,ci,az,l5)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
if aA==0{h=az
i=g
goto c
}
if aA<0{goto ar
}
cl=int32(*_u8(a,uint32(l2)+48))
if cl&64!=0{goto as
}
aB=1824
at:h=aB
i=g
goto c
S:bZ= *_i32(a,uint32(k)+88)
if bZ==28{goto au
}
if j!=0{goto av
}
b5=Fn16071(m,k,d,0,l1)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
e=b5
goto b
T:br= *_i32(a,uint32(k)+88)
switch br-21{case 0:goto aw
default:case 7:goto ax
}
if j!=0{goto ay
}
bX=Fn16071(m,k,d,0,l1)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
e=bX
goto b
aw:am=0
*_i32(a,uint32(b)+12)=am
if d==am{goto az
}
x=d
aA:bv=int32(*_u8(a,uint32(x)))
an=bv-9
if 23<uint32(an){goto t
}
if int32(1)<<(uint(an)%32)&8388627==0{goto t
}
x=x+1
goto aA
ax:bs= *_i32(a,uint32(l0)+20)
bt=Fn15895(m,l0,bs,0,d,b+8,j)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
e=bt
goto b
aB:Q=Fn16061(m,d)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
if Q!=0{goto aC
}
au=d
aD:av=Fn15347(m,au,b+12)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
bA= *(*int32)(unsafe.Add(a,_consts[6]))
m.T0[bA].(func(*base.Module,int32))(m,Q)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
if av==0{goto aE
}
t=av
aF:bE= *_i32(a,uint32(b)+12)
R=Fn15896(m,l0,bE)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
aw= *_i32(a,uint32(b)+12)
if aw==0{goto u
}
bG= *(*int32)(unsafe.Add(a,_consts[6]))
m.T0[bG].(func(*base.Module,int32))(m,aw)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if R!=0{goto u
}
S=1824
bI=Fn16054(m,21)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
T=0
Fn15893(m,l0,S,0,bI,8924995,d,T,T,T)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if t==0{e=S
goto b
}
bL= *(*int32)(unsafe.Add(a,_consts[6]))
m.T0[bL].(func(*base.Module,int32))(m,t)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
e=S
goto b
aG:Fn15891(m,l0,8940792,9556408)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
e= -1
goto b
v:switch at+1{case 0:goto aG
case 1:goto aB
default:e=1824
goto b
}
az:at= -1
goto v
t:y=1
z=Fn15204(m,x,-1,y)
a=m.M
if z==0{A=y
goto f
}
if x==z{A=y
goto f
}
bw=int32(*_u8(a,uint32(z)))
if bw==58{goto aH
}
aq=z
aI:P=aq
aJ:ar=int32(*_u8(a,uint32(P)))
as=ar-9
if 23<uint32(as){goto w
}
if int32(1)<<(uint(as)%32)&8388627==0{goto w
}
P=P+1
goto aJ
f:at=A
goto v
aH:ao=1
ap=z+ao
O=Fn15204(m,ap,-1,ao)
a=m.M
if O==0{A=y
goto f
}
if ap==O{A=y
goto f
}
aq=O
goto aI
w:A=base.B2i32(ar&255!=0)
goto f
aC:au=Q
goto aD
aE:bC=Fn15578(m,d)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
t=bC
goto aF
u:if j!=0{goto aK
}
bT= *(*int32)(unsafe.Add(a,_consts[6]))
m.T0[bT].(func(*base.Module,int32))(m,t)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
e=0
goto b
aK:if R!=0{goto aL
}
ax=0
bR=Fn16057(m,ax,t)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
*_i32(a,uint32(b)+8)=bR
e=ax
goto b
aL:bN=Fn15578(m,R)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
bP=Fn16057(m,bN,t)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
*_i32(a,uint32(b)+8)=bP
e=0
goto b
ay:bV=Fn16071(m,k,d,b+8,l1)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
e=bV
goto b
au:b0= *_i32(a,uint32(l0)+36)
b1=Fn15895(m,0,b0,l1,d,b+8,j)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
e=b1
goto b
av:b3=Fn16071(m,k,d,b+8,l1)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
e=b3
goto b
aM:cm=int32(*_u8(a,uint32(l2)+48))
if cm&64!=0{goto aN
}
V=1824
aO:if l5!=0{ad=d
ae=g
K=V
goto k
}
h=V
i=g
goto c
ap:if 0<=e{goto aM
}
b7=Fn15578(m,9716496)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
b9=Fn15592(m,b7,8919882)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
U=Fn15592(m,b9,9822789)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
cc= *_i32(a,uint32(l0))
switch cc-1{case 0:goto aP
case 1:ay=1818
goto x
default:}
aQ:if U==0{n=g
goto d
}
ce= *(*int32)(unsafe.Add(a,_consts[6]))
m.T0[ce].(func(*base.Module,int32))(m,U)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
n=g
goto d
x:B=0
Fn15894(m,l0,2,ay,B,B,U,8924238,B,B,B)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
goto aQ
aP:ay=3069
goto x
aq:h=0
i=g
goto c
ar:Fn15891(m,l0,8924238,8921570)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
n=g
goto d
as:aB=1825
goto at
aN:V=1825
goto aO
aR:cp=Fn16060(m,c)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
u=cp
goto l
ad:aD= *_i32(a,uint32(l2)+88)
switch aD-1{case 0:u=f
goto l
case 1:goto aR
default:}
if aD==46{u=f
goto l
}
goto ae
af:aE=u
goto ag
ah:aF=b+4
goto ai
aj:aJ=base.B2i32(uint32(aI)<=23)
goto ak
al:q=q+1
goto s
an:if v!=0{goto aS
}
aR=X
aT:Z=0
cA=int32(*_u8(a,uint32(l2)+51))
if cA&8==Z{h=Z
i=p
goto c
}
cB= *_i32(a,uint32(b)+8)
aS=Fn15897(m,l0,l1,l2,0,l,cB,aR,l5)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
if aS==0{h=Z
i=p
goto c
}
if!(0<=aS){ba=8921366
goto q
}
aU:if l5==0{goto aV
}
if W!=0{goto aW
}
aW=l
aX=p
aX:ad=aW
ae=aX
K=1825
goto k
aS:Y=Fn15577(m,q,v)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
aM=Fn15892(m,l0,l1,cr,Y,aF,l5,0,1)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
if Y!=0{goto aY
}
aZ:C= *_i32(a,uint32(b)+4)
if C!=0{goto a0
}
aO=G
a1:if aM!=0{goto a2
}
aP=X+1
aQ=q+v
cz=int32(*_u8(a,uint32(aQ)))
if cz!=0{q=aQ
G=aO
X=aP
goto s
}
aR=aP
goto aT
aY:cv= *(*int32)(unsafe.Add(a,_consts[6]))
m.T0[cv].(func(*base.Module,int32))(m,Y)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
goto aZ
a0:cx= *_i32(a,uint32(b)+8)
if cx==0{goto a3
}
if G==0{goto y
}
if C==0{goto y
}
*_i32(a,uint32(G)+4)=C
y:cy= *_i32(a,uint32(b)+4)
aN=cy
a4: *_i32(a,uint32(b)+4)=0
aO=aN
goto a1
a3: *_i32(a,uint32(b)+8)=C
aN=C
goto a4
a2:if 0<=aM{goto aU
}
ba=8921404
goto q
aV:h=1825
i=p
goto c
aW:cD= *_i32(a,uint32(l2))
if cD==1{goto a5
}
aa= *_i32(a,uint32(l2)+48)
if aa&64!=0{goto z
}
if aa&16777600!=256{r=0
goto h
}
if aa&33554432!=0{goto A
}
z:cE=Fn16061(m,l)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
r=cE
h:if r!=0{goto a6
}
aV=l
a7:aW=aV
aX=r
goto aX
A:cG=Fn16060(m,l)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
r=cG
goto h
a5:aT=0
aU= *_i32(a,uint32(l2)+88)
switch aU-1{case 0:r=aT
goto h
case 1:goto A
default:}
if aU!=46{goto z
}
r=aT
goto h
a6:aV=r
goto a7
B:if l5==0{goto a8
}
ad=a8
ae=ac
K=1826
goto k
a9:if a1!=0{goto ba
}
a4= *_i32(a,uint32(l2)+48)
if a4&134217728==0{goto j
}
if l7!=0{J=c
D=f
goto C
}
if a4&268435456|l6==0{J=c
D=f
goto C
}
cO= *_i32(a,uint32(I)+4)
ab=Fn15898(m,cO,c)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
if ab!=0{goto bb
}
a5=c
bc:J=a5
D=ab
C:a6=0
cQ= *_i32(a,uint32(b)+8)
a7=Fn15897(m,l0,l1,l2,a6,J,cQ,a6,l5)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
if a7==0{h=0
i=D
goto c
}
if 0<=a7{a8=J
ac=D
goto B
}
Fn15891(m,l0,8924238,8921443)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
n=D
goto d
aa:aY= *_i32(a,uint32(H)+92)
if aY!=0{goto bd
}
a3= *_i32(a,uint32(H)+64)
if a3!=0{H=a3
goto Z
}
goto ab
bd:if j!=0{goto be
}
aZ=0
bf:I=aY
bg:cK= *_i32(a,uint32(I)+4)
a0=0
a1=Fn15892(m,l0,l1,cK,c,aZ,a0,1,a0)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
if a1<=0{goto a9
}
a2= *_i32(a,uint32(I))
if a2!=0{I=a2
goto bg
}
a8=c
ac=f
goto B
be:aZ=b+8
goto bf
ba:Fn15891(m,l0,8924238,8921482)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
goto i
bb:a5=ab
goto bc
a8:h=1826
i=ac
goto c
W:cU= *(*int32)(unsafe.Add(a,_consts[6]))
m.T0[cU].(func(*base.Module,int32))(m,i)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
goto X
V: *_i32(a,uint32(l4))=af
s=0
goto e
}
func Fn15951(m*base.Module,l0 int32,l1 int32){a:=m.M
var aC,bP,bQ,bR,c,aD,b,d,bS,bT,aE,A,bU,U,bV,aF int32
var bW,bX,bY,l,aG,aH,bZ,aI,b0,V,W,b1,X,Y,b2,b3 int32
var b4,b5,b6,aJ,b7,b8,aK,b9,ca,B,cb,cc,cd,aL,ce,cf int32
var C,cg,ch,ci,cj,ck,cl,cm,cn,aM,co,cp,aN,cq,cr,aO int32
var cs,ct,n,aP,Z,cu,D,aQ,aa,aR,cv,cw,aS,E,aT,ab int32
var aU,aV,cx,aW,cy,cz,cA,cB,aX,aY,ac,cC,cD,o,cE,aZ int32
var cF,cG,cH,cI,F,ad,cJ,a0,p,cK,cL,cM,cN,ae,a1,a2 int32
var q,a3,cO,cP,cQ,cR,af,a4,a5,cS,cT,cU,cV,cW,ag,cX int32
var cY,a6,r,cZ,c0,c1,c2,c3,c4,c5,ah,c6,c7,c8,ai,c9 int32
var a7,s,da,db,dc,a8,dd,e,a9,aj,G,ak,H,i,I,ba int32
var bb,t,bc,bd,J,u,be,h,j,de,df,bf,bg,bh,v,bi int32
var bj,al,w,bk,bl,dg,x,K,L,N,dh,O,di,bm,bn,bo int32
var bp,am,bq,br,bs,an,bt,bu,bv,bw,P,ao,bx,ap,by,bz int32
var bA,aq,bB,bC,ar,as,at,bD,bE,au,av,aw,bF,dj,dk,dl int32
var k,dm,dn,do,bG,dp,dq,dr,f,ds,dt,Q,du,R,dv,dw int32
var dx,dy,dz,dA,dB,dC,dD,dE,dF,dG,dH,ax,dI,dJ,bH,y int32
var dK,dL,dM,ay,bI,dN,dO,dP,dQ,dR,dS,bJ,g,z,bK,dT int32
var bL,az,dU,dV,aA,dW,dX,aB,bM,S,dY,bN,bO,T,dZ int32
aC=0
bP=m.G0
bQ=m.G4
if bP-bQ<65536{goto F
}
bR=m.G0
c=bR-16
m.G0=c
if l0==0{goto b
}
aD= *_i32(a,uint32(l0)+48)
if aD&262144!=0{goto b
}
*_i32(a,uint32(l0)+48)=aD|262144
b= *_i32(a,uint32(l0)+28)
d= *_i32(a,uint32(l0)+80)
if d==0{goto G
}
Fn15951(m,d,l1)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
bT=int32(*_u8(a,uint32(l0)+48))
if bT&2==0{goto H
}
U=aC
I:if l0!=d{goto J
}
X=d
K:Y=0
*_i32(a,uint32(c)+12)=Y
*_i32(a,uint32(c)+8)=Y
b2=Fn15945(m,c+12,X)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
b4=Fn15945(m,c+8,d)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
Fn15919(m,l1,3049,X,Y,9566299,b2,b4,0)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
aJ= *_i32(a,uint32(c)+12)
if aJ!=0{goto L
}
M:aK= *_i32(a,uint32(c)+8)
if aK!=0{goto N
}
O:B=3049
o:cb= *_i32(a,uint32(l0)+80)
cc= *_i32(a,uint32(cb)+28)
if b==cc{n=B
goto i
}
cd= *_i32(a,uint32(d)+28)
aL= *_i32(a,uint32(d)+48)
ce=Fn16027(m,l1,b,cd,int32(uint32(aL)>>14)&2|int32(uint32(aL)>>16)&1)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
if ce==0{n=B
goto i
}
C=0
*_i32(a,uint32(c)+12)=C
*_i32(a,uint32(c)+8)=C
*_i32(a,uint32(c)+4)=C
cg=Fn15945(m,c+12,b)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
ci=Fn15945(m,c+8,d)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
ck= *_i32(a,uint32(d)+28)
cl=Fn15945(m,c+4,ck)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
Fn15919(m,l1,3047,l0,C,9565935,cg,ci,cl)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
aM= *_i32(a,uint32(c)+12)
if aM!=0{goto P
}
Q:aN= *_i32(a,uint32(c)+8)
if aN!=0{goto R
}
S:aO= *_i32(a,uint32(c)+4)
if aO!=0{goto T
}
U:n=3047
i:aP= *_i32(a,uint32(l0)+76)
if aP==0{goto p
}
Z= *_i32(a,uint32(b))
switch Z-1{case 0:goto V
default:case 3:goto q
case 4:goto r
}
s:cv= *_i32(a,uint32(b)+88)
if cv!=45{goto c
}
r:cw= *_i32(a,uint32(b)+52)
switch cw-4{case 0,2:goto W
default:}
c:aV= *_i32(a,uint32(l0)+36)
if aV==0{goto X
}
cx= *_i32(a,uint32(l0)+48)
if cx&8!=0{goto Y
}
aW=8497425
Z:cy=Fn15436(m,aV,aW)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
cA= *_i32(a,uint32(b))
cB= *_i32(a,uint32(l0)+76)
aX=cy
aY=cB
ac=cA
aa:if ac!=5{goto ab
}
ac:cD= *_i32(a,uint32(b)+52)
switch cD-3{case 0:goto ad
case 1,3:goto d
default:}
t:c8= *_i32(a,uint32(b)+36)
ai=0
Fn15919(m,l1,3059,b,c8,8954751,ai,ai,ai)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
b:m.G0=c+16
return
F:base.Wasm_trap_unreachable()
for{}
G:n=aC
goto i
a:return
H:aE=3046
A=0
Fn15919(m,l1,aE,l0,A,8733878,A,A,A)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
U=aE
goto I
J:bV= *_i32(a,uint32(d)+80)
if bV==0{B=U
goto o
}
aF=0
bW=m.G0
bX=m.G4
if bW-bX<65536{goto ae
}
bY=m.G0
m.G0=bY-32
l= *_i32(a,uint32(d)+80)
if l==0{V=aF
goto u
}
if d==l{goto af
}
aG= *_i32(a,uint32(l)+48)
if aG&512!=0{V=aF
goto u
}
aH=512
*_i32(a,uint32(l)+48)=aG|aH
bZ=Fn16026(m,d,l)
a=m.M
aI= *_i32(a,uint32(d)+80)
b0= *_i32(a,uint32(aI)+48)
*_i32(a,uint32(aI)+48)=b0^aH
V=bZ
u:W=V
ag:b1=m.G0
m.G0=b1+32
if W==0{B=U
goto o
}
X=W
goto K
ae:base.Wasm_trap_unreachable()
for{}
af:W=d
goto ag
L:b7= *(*int32)(unsafe.Add(a,_consts[6]))
m.T0[b7].(func(*base.Module,int32))(m,aJ)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
goto M
N:b9= *(*int32)(unsafe.Add(a,_consts[6]))
m.T0[b9].(func(*base.Module,int32))(m,aK)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
goto O
P:co= *(*int32)(unsafe.Add(a,_consts[6]))
m.T0[co].(func(*base.Module,int32))(m,aM)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
goto Q
R:cq= *(*int32)(unsafe.Add(a,_consts[6]))
m.T0[cq].(func(*base.Module,int32))(m,aN)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
goto S
T:cs= *(*int32)(unsafe.Add(a,_consts[6]))
m.T0[cs].(func(*base.Module,int32))(m,aO)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
goto U
v:T=0
Fn15919(m,l1,3048,l0,T,8719105,T,T,T)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
goto b
w:a8= *_i32(a,uint32(l0)+80)
if a8==0{goto b
}
dd=int32(*_u8(a,uint32(l0)+48))
if dd&16!=0{goto b
}
e=a8
ah:a9= *_i32(a,uint32(e)+48)
if a9&8192!=0{goto e
}
aj= *_i32(a,uint32(e)+28)
G= *_i32(a,uint32(l0)+28)
if aj==G{goto j
}
ak=0
if G==ak{u=ak
goto k
}
H=G
i=ak
ai:I= *_i32(a,uint32(H)+64)
if H==I{u=i
goto k
}
if i&524288!=0{goto aj
}
ba=i|262144
ak:bb= *_i32(a,uint32(H)+48)
if int32(uint32(bb&2)>>1)!=0{goto al
}
t=i
am:bc=524288
if t&bc!=0{goto an
}
bd=t|bc
ao:if int32(uint32(bb&4)>>2)!=0{goto ap
}
J=t
aq:if I==0{u=J
goto k
}
if I!=aj{H=I
i=J
goto ai
}
u=J
k:be=G
h=a9<<7&786432
ar:j= *_i32(a,uint32(be)+64)
if j==0{w=h
goto x
}
de= *_i32(a,uint32(j))
if de!=5{goto as
}
at:bf=262144
if h&bf!=0{goto au
}
bg=h|bf
av:bh= *_i32(a,uint32(j)+48)
if int32(uint32(bh&262144)>>18)!=0{goto aw
}
v=h
ax:bi=524288
if v&bi!=0{goto ay
}
bj=v|bi
az:if int32(uint32(bh&524288)>>19)!=0{goto aA
}
al=v
aB:if j!=aj{be=j
h=al
goto ar
}
w=al
x:if w==0{goto j
}
bk=262144
if u&bk!=0{goto aC
}
bl=0
aD:if bl!=0{goto e
}
if w&524288==0{goto j
}
if u&524288!=0{goto e
}
j:dg= *_i32(a,uint32(l1)+28)
x= *_i32(a,uint32(dg)+24)
if x!=0{goto aE
}
aF:do= *_i32(a,uint32(l1)+80)
bG=Fn15164(m,10,do)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
dq= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(dq)+24)=bG
if bG==0{goto f
}
aG:dr= *(*int32)(unsafe.Add(a,_consts[5]))
f=m.T0[dr].(func(*base.Module,int32)int32)(m,8)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
if f==0{goto l
}
*_i64(a,uint32(f))=0
*_i32(a,uint32(f))=e
dt= *(*int32)(unsafe.Add(a,_consts[5]))
Q=m.T0[dt].(func(*base.Module,int32)int32)(m,12)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
if Q==0{goto aH
}
*_i32(a,uint32(Q)+8)=0
*_i64(a,uint32(Q))=0
*_i32(a,uint32(f)+4)=Q
dy= *_i32(a,uint32(l1)+28)
dz= *_i32(a,uint32(dy)+24)
dA= *_i32(a,uint32(e)+8)
dB= *_i32(a,uint32(e)+52)
dC=Fn15173(m,dz,dA,dB,f)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
if dC==0{bJ=f
goto y
}
dE=Fn15578(m,9716496)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
dG=Fn15592(m,dE,8662681)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
ax=Fn15592(m,dG,9822789)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
dJ= *_i32(a,uint32(l1))
switch dJ-1{case 0:goto aI
case 1:bH=1818
goto z
default:}
aJ:if ax!=0{goto aK
}
aL:ay= *_i32(a,uint32(f)+4)
if ay!=0{goto aM
}
aN:dR= *(*int32)(unsafe.Add(a,_consts[6]))
m.T0[dR].(func(*base.Module,int32))(m,f)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
f:bN= *_i32(a,uint32(e)+48)
if bN&131072!=0{goto e
}
*_i32(a,uint32(e)+48)=bN|131072
e:bO= *_i32(a,uint32(e)+80)
if bO!=0{e=bO
goto ah
}
goto b
p:if n!=0{goto b
}
goto w
q:D=b
aO:aQ= *_i32(a,uint32(D))
if aQ==5{goto m
}
aa= *_i32(a,uint32(D)+88)
if aa==45{goto m
}
if aQ==1{goto aP
}
aQ:aR= *_i32(a,uint32(D)+28)
if aR!=0{D=aR
goto aO
}
m:if Z==5{goto r
}
goto s
V:cu= *_i32(a,uint32(b)+88)
if cu==45{goto s
}
goto q
aP:if aa==23{goto v
}
if aa==46{goto m
}
goto aQ
W:aS= *_i32(a,uint32(b)+104)
if aS==0{goto c
}
E=aS
aR:aT= *_i32(a,uint32(E))
if aT==5{goto c
}
ab= *_i32(a,uint32(E)+88)
if ab==45{goto c
}
if aT==1{goto aS
}
aT:aU= *_i32(a,uint32(E)+28)
if aU!=0{E=aU
goto aR
}
goto c
aS:if ab==23{goto v
}
if ab==46{goto c
}
goto aT
X:aX=0
aY=aP
ac=Z
goto aa
Y:aW=9023392
goto Z
A:if ah==0{goto b
}
db= *(*int32)(unsafe.Add(a,_consts[6]))
m.T0[db].(func(*base.Module,int32))(m,ah)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
goto b
B:s=0
Fn15894(m,l1,2,a7,s,s,ah,8635795,s,s,s)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
goto A
aU:a7=3069
goto B
d:switch ac-1{case 0:goto aV
default:case 3:af=b
goto n
}
aW:cQ= *_i32(a,uint32(b)+52)
switch cQ-4{case 0,2:goto aX
default:goto p
}
ab:cC= *_i32(a,uint32(b)+88)
if cC!=45{goto d
}
goto ac
ad:o= *_i32(a,uint32(b)+28)
if o==0{goto d
}
cE= *_i32(a,uint32(o)+16)
if cE==0{goto d
}
aZ= *_i32(a,uint32(o)+12)
if aZ==0{goto d
}
cF= *_i32(a,uint32(aZ))
if 2<uint32(cF-6){goto t
}
cG=m.G0
cH=m.G4
if cG-cH<65536{goto aY
}
cI=m.G0
m.G0=cI-32
F=1
ad= *_i32(a,uint32(o)+12)
if ad==0{q=F
goto g
}
cJ= *_i32(a,uint32(o)+16)
if cJ==0{q=F
goto g
}
a0= *_i32(a,uint32(ad)+12)
if a0==0{q=F
goto g
}
p=a0
aZ:cK= *_i32(a,uint32(p)+12)
cL= *_i32(a,uint32(cK))
switch cL-2{case 0,12:goto a0
default:}
cN=Fn16025(m,p)
a=m.M
ae=base.B2i32(cN==0)
a1:a1= *_i32(a,uint32(ad))
if a1==7{goto a2
}
if ae==0{goto C
}
q=0
g:a3=q
a3:cO=m.G0
m.G0=cO+32
if a3==0{goto t
}
goto d
aY:base.Wasm_trap_unreachable()
for{}
a4:a3=base.B2i32(a1!=7)
goto a3
a0:cM= *_i32(a,uint32(p)+16)
ae=base.B2i32(cM!=0)
goto a1
C:a2= *_i32(a,uint32(p)+8)
if a2!=0{p=a2
goto aZ
}
goto a4
a2:if ae==0{q=F
goto g
}
goto C
n:a4=1
a5=Fn15892(m,l1,aX,af,aY,l0+96,a4,a4,0)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
if a5<0{goto a5
}
if a5|n==0{goto w
}
goto b
aV:cP= *_i32(a,uint32(b)+88)
if cP!=45{af=b
goto n
}
goto aW
aX:cR= *_i32(a,uint32(b)+104)
af=cR
goto n
a5:cT=Fn15578(m,9716496)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
cV=Fn15592(m,cT,9556232)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
ag=Fn15592(m,cV,9822789)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
cY= *_i32(a,uint32(l1))
switch cY-1{case 0:goto a6
case 1:a6=1818
goto D
default:}
a7:if ag!=0{goto a8
}
a9:c2=Fn15578(m,9716496)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
c4=Fn15592(m,c2,8731257)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
ah=Fn15592(m,c4,9822789)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
c7= *_i32(a,uint32(l1))
switch c7-1{case 0:goto aU
case 1:a7=1818
goto B
default:goto A
}
D:r=0
Fn15894(m,l1,2,a6,r,r,ag,8497545,r,r,r)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
goto a7
a6:a6=3069
goto D
a8:c0= *(*int32)(unsafe.Add(a,_consts[6]))
m.T0[c0].(func(*base.Module,int32))(m,ag)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
goto a9
aj:ba=i
goto ak
al:t=ba
goto am
an:bd=t
goto ao
ap:J=bd
goto aq
as:df= *_i32(a,uint32(j)+88)
if df!=45{w=h
goto x
}
goto at
au:bg=h
goto av
aw:v=bg
goto ax
ay:bj=v
goto az
aA:al=bj
goto aB
aC:bl=w&bk
goto aD
l:S=0
Fn15147(m,S,S,S,16,S)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
goto f
y:g= *_i32(a,uint32(bJ)+4)
z= *_i32(a,uint32(g)+8)
bK= *_i32(a,uint32(g)+4)
if bK<z{goto ba
}
if z<=0{goto bb
}
if 536870911<uint32(z){goto l
}
bL=1
az=int32(uint32(z+bL)>>(uint(bL)%32))+z
bc:dU= *_i32(a,uint32(g))
dV= *(*int32)(unsafe.Add(a,_consts[23]))
aA=m.T0[dV].(func(*base.Module,int32,int32)int32)(m,dU,az<<2)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
if aA==0{goto l
}
*_i32(a,uint32(g)+8)=az
*_i32(a,uint32(g))=aA
dX= *_i32(a,uint32(g)+4)
aB=dX
bM=aA
bd: *_i32(a,uint32(g)+4)=aB+1
*_i32(a,uint32(bM+aB<<2))=l0
goto f
aE:K= *_i32(a,uint32(e)+8)
L= *_i32(a,uint32(e)+52)
N=0
dh=m.G0
O=dh-16
m.G0=O
if x==N{k=N
goto h
}
if K==0{k=N
goto h
}
di= *_i32(a,uint32(x)+4)
if di==0{k=N
goto h
}
bm= *_i32(a,uint32(x)+16)
bn=base.I32_rotl(bm,int32(15))
bo=bm^15104
bp=int32(*_u8(a,uint32(K)))
if bp!=0{goto be
}
bv=bn
bw=bo
bf:P=bw*9
ao=base.I32_rotl(bv+P,int32(7))*5
if L==0{ar=ao
as=P
goto E
}
bx=int32(*_u8(a,uint32(L)))
if bx==0{ar=ao
as=P
goto E
}
ap=L+1
by=bx
bz=ao
bA=P
bg:aq=(bA+by&255)*9
bB=base.I32_rotl(aq+bz,int32(7))*5
bC=int32(*_u8(a,uint32(ap)))
if bC!=0{ap=ap+1
by=bC
bz=bB
bA=aq
goto bg
}
ar=bB
as=aq
E:at=0
bD=as*9
bE=5
au=base.I32_rotl(ar+bD,int32(7))*bE
av=au^bD+base.I32_rotl(au,int32(14))
aw=av^au+base.I32_rotl(av,int32(26))
bF=aw^av+base.I32_rotl(aw,bE)
dj=Fn15170(m,x,K,L,at,bF^aw+base.I32_rotl(bF,int32(24)),O+12)
a=m.M
dk= *_i32(a,uint32(O)+12)
if dk==at{k=at
goto h
}
dl= *_i32(a,uint32(dj)+16)
k=dl
h:m.G0=O+16
if k!=0{bJ=k
goto y
}
dm= *_i32(a,uint32(l1)+28)
dn= *_i32(a,uint32(dm)+24)
if dn!=0{goto aG
}
goto aF
be:am=K+1
bq=bp
br=bn
bs=bo
bh:an=(bs+bq&255)*9
bt=base.I32_rotl(an+br,int32(7))*5
bu=int32(*_u8(a,uint32(am)))
if bu!=0{am=am+1
bq=bu
br=bt
bs=an
goto bh
}
bv=bt
bw=an
goto bf
aH:R=0
Fn15147(m,R,R,R,16,R)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
*_i32(a,uint32(f)+4)=0
dw= *(*int32)(unsafe.Add(a,_consts[6]))
m.T0[dw].(func(*base.Module,int32))(m,f)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
goto f
z:y=0
Fn15894(m,l1,2,bH,y,y,ax,9076839,y,y,y)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
goto aJ
aI:bH=3069
goto z
aK:dL= *(*int32)(unsafe.Add(a,_consts[6]))
m.T0[dL].(func(*base.Module,int32))(m,ax)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
goto aL
aM:bI= *_i32(a,uint32(ay))
if bI!=0{goto bi
}
bj:dP= *(*int32)(unsafe.Add(a,_consts[6]))
m.T0[dP].(func(*base.Module,int32))(m,ay)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
goto aN
bi:dN= *(*int32)(unsafe.Add(a,_consts[6]))
m.T0[dN].(func(*base.Module,int32))(m,bI)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
goto bj
ba:dT= *_i32(a,uint32(g))
aB=bK
bM=dT
goto bd
bb:az=20
goto bc
}
func Fn16651(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,aZ,a0,a1,b,n,s,Z,aa,a2,A,a3,a4,ab,a5,a6 int32
var ac,a7,a8,ad,a9,ba,bb,ae,bc,bd,af,be,ag,bf,bg,B int32
var bh,bi,bj,ah,bk,bl,j,bm,bn,ai,bo,bp,bq,br,aj,bs int32
var ak,al,t,i,d,C,u,bt,bu,am,bv,D,bw,l,bx,by int32
var bz,an,bA,bB,ao,bC,o,bD,bE,bF,bG,bH,bI,bJ,bK,bL int32
var ap,bM,bN,v,bO,aq,ar,bP,bQ,bR,bS,as,bT,bU,bV,bW int32
var bX,at,bY,au,av,bZ,b0,b1,E,b2,b3,b4,aw,b5,ax,ay int32
var b6,b7,b8,F,b9,G,H,I,J,K,L,N,O,w,P,p int32
var Q,R,x,S,y,T,U,V,f,ca,cb,az,cc,aA,cd,ce int32
var cf,aB,cg,ch,ci,cj,W,ck,cl,aC,cm,aD,aE,aF,cn,co int32
var aG,cp,cq,cr,cs,aH,ct,k,aI,cu,cv,cw,cx,aJ,cy,cz int32
var aK,cA,aL,aM,cB,cC,aN,aO,cD,cE,cF,cG,aP,cH,cI,cJ int32
var cK,cL,q,z,cM,cN,cO,cP,aQ,cQ,aR,aS,cR,cS,X,cT int32
var cU,cV,cW,aT,cX,cY,cZ,c0,c1,c2,c3,aU,aV,c4,c5,c6 int32
var c7,Y,c8,c9,da,db,dc,dd,g,h,e,aW,de,aX,df,dg int32
var dh,di,r,dj,dk,aY,dl int32
c=0
aZ=m.G0
a0=m.G4
if aZ-a0<65536{goto t
}
a1=m.G0
b=a1-256
m.G0=b
*_i32(a,uint32(b)+236)=b+240
n=0
*_i32(a,uint32(b)+28)=n
*_i32(a,uint32(b)+24)=n
*_i32(a,uint32(b)+20)=n
*_i32(a,uint32(b)+16)=n
s= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+8)=16
Z=18
aa=33
if base.B2i32(l1&Z!=Z)&base.B2i32(l1&aa!=aa)==n{goto u
}
if l1&128!=0{goto v
}
w=c
P=c
p=l0+1144
Q=12
R=24122224
x=l0+1400
S=9426914
y=c
T=c
U=1
V=0
j:f=l1&64
if f==0{goto w
}
W=P
x:if w==0{goto k
}
ck= *_i32(a,uint32(l0)+4)
cl=Fn16340(m,l0)
a=m.M
aC=cl&255
if uint32(aC)<=14{goto y
}
aD=0
z:aE=0
aF= *_i32(a,uint32(l0)+4)
cn= *_i32(a,uint32(aF))
co= *_i32(a,uint32(aF)+672)
aG= *_i32(a,uint32(b)+28)
cp=Fn16642(m,cn,co,aD,p,24122248,10,b+32,aG,l0+1208,aG,aE)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
if cp!=0{goto k
}
Fn17928(m)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
Fn17929(m,9133211,117,9007613)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
aH=0
Fn16899(m,l0,80,786691,aH,aH)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
g=aE
h=f
d:if h==0{r=g
goto e
}
e=g
c:aW= *_i32(a,uint32(b)+20)
if aW==0{goto A
}
de= *_i32(a,uint32(aW)+16)
aX=de
B:if aX&2097152==0{goto C
}
D:dh= *_i32(a,uint32(b)+20)
Fn16474(m,dh)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
r=e
e:Fn18832(m,b+160,64)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
Fn18832(m,b+96,64)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
aY= *_i32(a,uint32(b)+236)
if aY!=b+240{goto E
}
l:m.G0=b+256
return r
t:base.Wasm_trap_unreachable()
for{}
g:w=G
P=c
p=H
Q=I
R=J
x=K
S=L
y=N
T=O
U=c
V=0
goto j
u:if l1&64!=0{goto F
}
if l1&128!=0{goto G
}
G=1
H=l0+1144
I=12
J=24122198
K=l0+1400
L=9426890
N=c
O=c
goto g
F:a2= *_i32(a,uint32(l0)+1896)
A= *_i32(a,uint32(a2)+716)
if l1&32!=0{goto H
}
I:if l1&16==0{goto m
}
a4= *_i32(a,uint32(l0)+2400)
if a4!=1{goto m
}
J:ab= *_i32(a,uint32(l0)+2320)
if ab!=0{goto K
}
Fn17928(m)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
Fn17929(m,9133211,537,8891560)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
ac=0
Fn16899(m,l0,80,786691,ac,ac)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
e=0
goto c
n:be= *_i32(a,uint32(l0)+168)
if be!=2{j=A
goto f
}
ag= *_i32(a,uint32(l0)+uint32(_consts[24]))
if ag==0{j=A
goto f
}
bf= *_i32(a,uint32(l0)+1896)
bg= *_i32(a,uint32(bf)+756)
if bg!=0{j=A
goto f
}
B= *_i32(a,uint32(l0)+1900)
if B!=0{goto L
}
M:Fn17928(m)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
Fn17929(m,9133211,563,8891560)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
ah=0
Fn16899(m,l0,80,786691,ah,ah)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
e=0
goto c
K: *_i32(a,uint32(b)+160)=ab
bd= *_i32(a,uint32(l0)+2324)
af=bd
goto n
m:a8= *_i32(a,uint32(l0)+292)
ad=Fn17205(m,a8,3,0,b+160)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if 0<ad{af=ad
goto n
}
Fn17928(m)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
Fn17929(m,9133211,548,8891560)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
ae=0
Fn16899(m,l0,80,332,ae,ae)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
e=0
goto c
H:a3= *_i32(a,uint32(l0)+2424)
if a3==1{goto J
}
goto I
a:return 0
f:if j==0{goto N
}
bp=Fn16387(m,s,j,b+20)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if bp==0{goto O
}
aj= *_i32(a,uint32(b)+20)
if aj==0{goto P
}
bs= *_i32(a,uint32(aj)+16)
ak=bs
Q:if ak&2097152!=0{goto o
}
al=b+24
t=b+16
i= *_i32(a,uint32(j)+28)
if i<=127{goto R
}
if i<=511{goto S
}
if i==512{goto T
}
if i==1024{goto U
}
if i==2048{goto V
}
p: *_i32(a,uint32(al))=0
if t!=0{goto W
}
q:D=1
r:if D!=0{goto o
}
Fn16898(m,l0,80)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
e=0
goto c
X:bl= *_i32(a,uint32(B)+716)
j=bl
goto f
L:bh= *_i32(a,uint32(B)+756)
if ag==bh{goto X
}
goto M
N:Fn17928(m)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
Fn17929(m,9133211,569,8891560)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
ai=0
Fn16899(m,l0,80,219,ai,ai)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
e=0
goto c
O:Fn16898(m,l0,80)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
e=0
goto c
o:l=Fn17984(m)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
if l==0{goto Y
}
bB= *_i32(a,uint32(j)+52)
ao=bB&255
if uint32(ao)<=14{goto Z
}
o=0
aa:if o==0{goto h
}
bD=Fn17991(m,l,o)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
if bD==0{goto h
}
bF= *_i32(a,uint32(b)+160)
bG=Fn17992(m,l,bF,af)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if bG==0{goto h
}
bI=Fn17994(m,l,b+32,b+96)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
if bI!=0{goto ab
}
h:Fn17928(m)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
Fn17929(m,9133211,605,8891560)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
ap=0
Fn16899(m,l0,80,786691,ap,ap)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
Fn17985(m,l)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
e=0
goto c
P:ak=0
goto Q
b:C=0
u= *_i32(a,uint32(s+d<<2)+840)
if u==C{D=C
goto r
}
bt= *_i32(a,uint32(u)+36)
if bt!=0{goto ac
}
am=1
ad:if am==0{D=C
goto r
}
*_i32(a,uint32(al))=u
if t!=0{goto ae
}
af:goto q
V:d=13
goto b
U:d=12
goto b
ag:d=9
goto b
T:d=8
goto b
ah:d=6
goto b
ai:d=5
goto b
aj:d=4
goto b
ak:d=3
goto b
al:d=2
goto b
am:d=1
goto b
R:switch i{case 0:goto ag
case 1:d=0
goto b
case 2:goto am
default:goto p
case 4:goto al
case 8:goto ak
case 16:goto aj
case 32:goto ai
}
S:if i==128{goto ah
}
if i!=256{goto p
}
d=7
goto b
W: *_i32(a,uint32(t))=0
goto q
ac:bu=Fn17989(m,u)
a=m.M
am=bu
goto ad
ae:bv= *_i32(a,uint32(s+d<<2)+676)
*_i32(a,uint32(t))=bv
goto af
Y:Fn17928(m)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
Fn17929(m,9133211,597,8891560)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
an=0
Fn16899(m,l0,80,524294,an,an)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
e=0
goto c
ab:v= *_i32(a,uint32(b)+96)
*_i32(a,uint32(b)+28)=v
Fn17985(m,l)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
aq=l0+1016
ar=l0+1720
bP=Fn16643(m,l0,o,aq,24122259,12,b+32,v,ar,v)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
if bP==0{goto an
}
bU=Fn16505(m,l0,9194985,ar,v)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
if bU==0{goto ao
}
w=0
P=o
p=aq
Q=11
R=24122173
x=b+32
S=9195007
y=c
T=c
U=c
V=1
goto j
Z:bC= *_i32(a,uint32(s+ao<<2)+840)
o=bC
goto aa
an:Fn17928(m)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
Fn17929(m,9133211,618,8891560)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
as=0
Fn16899(m,l0,80,786691,as,as)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
e=0
goto c
ao:e=0
goto c
G:bW= *_i32(a,uint32(l0)+4)
bX=Fn16340(m,l0)
a=m.M
at=bX&255
if uint32(at)<=14{goto ap
}
au=0
aq:av=Fn18082(m,au)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
if av<=0{goto ar
}
G=c
H=l0+1080
I=12
J=24122185
K=l0+1464
L=9195035
N=l0+1272
O=av
goto g
ap:bY= *_i32(a,uint32(bW+at<<2)+840)
au=bY
goto aq
ar:Fn17928(m)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
Fn17929(m,9133211,632,8891560)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
E=0
Fn16899(m,l0,80,786691,E,E)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
r=E
goto e
v:b3= *_i32(a,uint32(l0)+4)
b4=Fn16340(m,l0)
a=m.M
aw=b4&255
if uint32(aw)<=14{goto as
}
ax=0
at:ay=Fn18082(m,ax)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
if ay<=0{goto au
}
G=c
H=l0+1080
I=12
J=24122211
K=b+32
L=9195067
N=l0+1336
O=ay
goto g
as:b5= *_i32(a,uint32(b3+aw<<2)+840)
ax=b5
goto at
au:Fn17928(m)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
Fn17929(m,9133211,668,8891560)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
F=0
Fn16899(m,l0,80,786691,F,F)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
g=F
h=l1&64
goto d
w:ca= *_i32(a,uint32(l0)+4)
cb=Fn16340(m,l0)
a=m.M
az=cb&255
if uint32(az)<=14{goto av
}
aA=0
aw:cd= *_i32(a,uint32(l0)+668)
*_i32(a,uint32(b)+20)=cd
ce= *_i32(a,uint32(l0)+672)
*_i32(a,uint32(b)+24)=ce
cf= *_i32(a,uint32(l0)+676)
*_i32(a,uint32(b)+16)=cf
aB=0
cg=Fn16317(m,l0,1)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
if cg==0{r=aB
goto e
}
ci=Fn16497(m,l0,b+32,64,b+28)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
if ci==0{r=aB
goto e
}
W=aA
goto x
av:cc= *_i32(a,uint32(ca+az<<2)+840)
aA=cc
goto aw
k:k=0
aI= *_i32(a,uint32(b)+20)
if aI==k{g=k
h=f
goto d
}
cu= *_i32(a,uint32(b)+16)
cv= *_i32(a,uint32(b)+24)
cw=Fn16652(m,l0,W,aI,cu,cv,p,x,R,Q,b+96,b+160,b+12,b+236,b+8,b+4)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
if cw==0{g=k
h=f
goto d
}
if U!=0{goto ax
}
q= *_i32(a,uint32(b)+28)
if w==0{z=q
goto i
}
if q==0{z=q
goto i
}
base.MemoryCopy(m,l0+1528,b+96,q)
z=q
i:cM=Fn16505(m,l0,S,b+96,z)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
if cM==0{g=k
h=f
goto d
}
if y==0{goto s
}
cO= *_i32(a,uint32(l0)+4)
cP=Fn16340(m,l0)
a=m.M
aQ=cP&255
if uint32(aQ)<=14{goto ay
}
aR=0
az:aS= *_i32(a,uint32(l0)+4)
cR= *_i32(a,uint32(aS))
cS= *_i32(a,uint32(aS)+672)
X=0
cT=Fn16642(m,cR,cS,aR,b+96,24122156,8,X,X,y,T,X)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
if cT!=0{goto s
}
Fn17928(m)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
Fn17929(m,9133211,117,9007613)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
aT=0
Fn16899(m,l0,80,786691,aT,aT)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
g=k
h=f
goto d
y:cm= *_i32(a,uint32(ck+aC<<2)+840)
aD=cm
goto z
ax:aJ= *_i32(a,uint32(b)+28)
if aJ!=0{goto aA
}
aB:cy= *_i32(a,uint32(l0)+4)
cz=Fn16340(m,l0)
a=m.M
aK=cz&255
if uint32(aK)<=14{goto aC
}
aL=0
aD:aM= *_i32(a,uint32(l0)+4)
cB= *_i32(a,uint32(aM))
cC= *_i32(a,uint32(aM)+672)
aN= *_i32(a,uint32(b)+28)
aO=l0+1656
cD=Fn16642(m,cB,cC,aL,p,24122237,10,x,aN,aO,aN,0)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
if cD==0{goto aE
}
cI= *_i32(a,uint32(b)+28)
cJ=Fn16505(m,l0,9194991,aO,cI)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
if cJ==0{g=k
h=f
goto d
}
cL= *_i32(a,uint32(b)+28)
z=cL
goto i
aA:base.MemoryCopy(m,l0+1592,b+96,aJ)
goto aB
aC:cA= *_i32(a,uint32(cy+aK<<2)+840)
aL=cA
goto aD
aE:Fn17928(m)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
Fn17929(m,9133211,117,9007613)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
aP=0
Fn16899(m,l0,80,786691,aP,aP)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
g=k
h=f
goto d
s:if l1&2!=0{goto aF
}
aG:c3= *_i32(a,uint32(l0)+36)
if l1&128!=0{goto aH
}
aU=3
aI:if f!=0{goto aJ
}
aV=aU
aK:c4= *_i32(a,uint32(b)+28)
c5= *_i32(a,uint32(b)+12)
c6= *_i32(a,uint32(b)+236)
c7= *_i32(a,uint32(b)+8)
Y=0
c8= *_i32(a,uint32(b)+20)
c9= *_i32(a,uint32(b)+4)
da= *_i32(a,uint32(b)+16)
db= *_i32(a,uint32(b)+24)
dc=Fn16668(m,l0,c3,(l1^-1)&1,aV,b+96,c4,b+160,c5,c6,c7,Y,Y,c8,c9,da,db,Y,W)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
g=base.B2i32(dc!=0)
h=f
goto d
ay:cQ= *_i32(a,uint32(cO+aQ<<2)+840)
aR=cQ
goto az
aF:cY= *_i32(a,uint32(l0)+2732)
cZ= *_i32(a,uint32(l0)+60)
c0= *_i32(a,uint32(l0)+2724)
c1= *_i32(a,uint32(c0)+52)
m.T0[c1].(func(*base.Module,int32,int32))(m,cY,V&base.B2i32(cZ==0))
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
goto aG
aH:aU=2
goto aI
aJ:aV=1
goto aK
A:aX=0
goto B
C:df= *_i32(a,uint32(b)+24)
Fn16473(m,df)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
goto D
E:Fn18829(m,aY,9133211,786)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
goto l
goto l
}
func Fn17295(m*base.Module,l0 int32,l1 int32){a:=m.M
var ab,ac,cd,ce,ad,b,ae,c,af,ag,ah,cf,cg,ai,aj,ak int64
var ch,ci,al,am,an,cj,ck,ao,ap,aq,ar,as,cl,cm,at,au int64
var av,cn,co,aw,ax,ay,cp,cq,az,aA,aB,cr,cs,aC,aD,aE int64
var ct,cu,aF,aG,aH,aI,aJ,cv,cw,aK,aL,aM,cx,cy,aN,aO int64
var aP,cz,cA,aQ,aR,aS,cB,cC,aT,aU,aV,cD,cE,aW,aX,aY int64
var cF,cG,aZ,a0,a1,cH,cI,a2,a3,a4,a5,a6,cJ,cK,a7,a8 int64
var a9,cL,cM,ba,bb,bc,cN,cO,bd,be,bf,cP,cQ,bg,bh,bi int64
var cR,cS,bj,bk,bl,cT,cU,bm,bn,bo,bp,bq,cV,cW,br,bs int64
var bt,cX,cY,bu,bv,bw,cZ,c0,bx,by,bz,c1,c2,bA,bB,bC int64
var bD,bE,c3,c4,bF,bG,bH,c5,c6,bI,bJ,bK,bL,bM int64
var bN,bO,bP,d,e,bQ,bR,f,g,h,bS,bT,i,j,k,l int32
var bU,bV,n,o,p,q,r,bW,bX,s,t,u,v,w,x,bY int32
var bZ,y,z,A,B,C,D,E,b0,b1,F,G,H,I,J,K int32
var b2,b3,L,N,O,P,Q,b4,b5,R,S,T,U,b6,b7,V int32
var W,X,b8,b9,Y,Z,ca,cb,aa,cc int32
ab=int64(*_u32(a,uint32(l1)))
ac=ab*ab
*_u32(a,uint32(l0))=uint32(ac)
cd=int64(*_u32(a,uint32(l1)))
ce=int64(*_u32(a,uint32(l1)+4))
ad=cd*ce
b=32
ae=ad+int64(uint64(ac)>>(uint(b)%64))
c=4294967295
af=ae&c+ad
*_u32(a,uint32(l0)+4)=uint32(af)
bN=base.I32_wrap_i64(int64(uint64(af)>>(uint(b)%64)))
bO=bN+base.I32_wrap_i64(int64(uint64(ae)>>(uint(b)%64)))
ag=int64(*_u32(a,uint32(l1)+4))
ah=base.I64_extend_i32_u(bO)+ag*ag
cf=int64(*_u32(a,uint32(l1)))
cg=int64(*_u32(a,uint32(l1)+8))
ai=cf*cg
aj=ah&c+ai
ak=aj&c+ai
*_u32(a,uint32(l0)+8)=uint32(ak)
ch=int64(*_u32(a,uint32(l1)))
ci=int64(*_u32(a,uint32(l1)+12))
al=ch*ci
bP=base.I32_wrap_i64(int64(uint64(ah)>>(uint(b)%64)))
d=bP+base.B2i32(uint32(bO)<uint32(bN))
e=d+base.I32_wrap_i64(int64(uint64(aj)>>(uint(b)%64)))
bQ=e+base.I32_wrap_i64(int64(uint64(ak)>>(uint(b)%64)))
am=al+base.I64_extend_i32_u(bQ)
an=am&c+al
cj=int64(*_u32(a,uint32(l1)+4))
ck=int64(*_u32(a,uint32(l1)+8))
ao=cj*ck
ap=an&c+ao
aq=ap&c+ao
*_u32(a,uint32(l0)+12)=uint32(aq)
bR=base.B2i32(uint32(d)<uint32(bP))+base.B2i32(uint32(e)<uint32(d))+base.B2i32(uint32(bQ)<uint32(e))
f=bR+base.I32_wrap_i64(int64(uint64(am)>>(uint(b)%64)))
g=f+base.I32_wrap_i64(int64(uint64(an)>>(uint(b)%64)))
h=g+base.I32_wrap_i64(int64(uint64(ap)>>(uint(b)%64)))
bS=h+base.I32_wrap_i64(int64(uint64(aq)>>(uint(b)%64)))
ar=int64(*_u32(a,uint32(l1)+8))
as=base.I64_extend_i32_u(bS)+ar*ar
cl=int64(*_u32(a,uint32(l1)+4))
cm=int64(*_u32(a,uint32(l1)+12))
at=cl*cm
au=as&c+at
av=au&c+at
cn=int64(*_u32(a,uint32(l1)))
co=int64(*_u32(a,uint32(l1)+16))
aw=cn*co
ax=av&c+aw
ay=ax&c+aw
*_u32(a,uint32(l0)+16)=uint32(ay)
cp=int64(*_u32(a,uint32(l1)))
cq=int64(*_u32(a,uint32(l1)+20))
az=cp*cq
bT=base.B2i32(uint32(f)<uint32(bR))+base.B2i32(uint32(g)<uint32(f))+base.B2i32(uint32(h)<uint32(g))+base.B2i32(uint32(bS)<uint32(h))
i=bT+base.I32_wrap_i64(int64(uint64(as)>>(uint(b)%64)))
j=i+base.I32_wrap_i64(int64(uint64(au)>>(uint(b)%64)))
k=j+base.I32_wrap_i64(int64(uint64(av)>>(uint(b)%64)))
l=k+base.I32_wrap_i64(int64(uint64(ax)>>(uint(b)%64)))
bU=l+base.I32_wrap_i64(int64(uint64(ay)>>(uint(b)%64)))
aA=az+base.I64_extend_i32_u(bU)
aB=aA&c+az
cr=int64(*_u32(a,uint32(l1)+4))
cs=int64(*_u32(a,uint32(l1)+16))
aC=cr*cs
aD=aB&c+aC
aE=aD&c+aC
ct=int64(*_u32(a,uint32(l1)+8))
cu=int64(*_u32(a,uint32(l1)+12))
aF=ct*cu
aG=aE&c+aF
aH=aG&c+aF
*_u32(a,uint32(l0)+20)=uint32(aH)
bV=base.B2i32(uint32(i)<uint32(bT))+base.B2i32(uint32(j)<uint32(i))+base.B2i32(uint32(k)<uint32(j))+base.B2i32(uint32(l)<uint32(k))+base.B2i32(uint32(bU)<uint32(l))
n=bV+base.I32_wrap_i64(int64(uint64(aA)>>(uint(b)%64)))
o=n+base.I32_wrap_i64(int64(uint64(aB)>>(uint(b)%64)))
p=o+base.I32_wrap_i64(int64(uint64(aD)>>(uint(b)%64)))
q=p+base.I32_wrap_i64(int64(uint64(aE)>>(uint(b)%64)))
r=q+base.I32_wrap_i64(int64(uint64(aG)>>(uint(b)%64)))
bW=r+base.I32_wrap_i64(int64(uint64(aH)>>(uint(b)%64)))
aI=int64(*_u32(a,uint32(l1)+12))
aJ=base.I64_extend_i32_u(bW)+aI*aI
cv=int64(*_u32(a,uint32(l1)+8))
cw=int64(*_u32(a,uint32(l1)+16))
aK=cv*cw
aL=aJ&c+aK
aM=aL&c+aK
cx=int64(*_u32(a,uint32(l1)+4))
cy=int64(*_u32(a,uint32(l1)+20))
aN=cx*cy
aO=aM&c+aN
aP=aO&c+aN
cz=int64(*_u32(a,uint32(l1)))
cA=int64(*_u32(a,uint32(l1)+24))
aQ=cz*cA
aR=aP&c+aQ
aS=aR&c+aQ
*_u32(a,uint32(l0)+24)=uint32(aS)
cB=int64(*_u32(a,uint32(l1)))
cC=int64(*_u32(a,uint32(l1)+28))
aT=cB*cC
bX=base.B2i32(uint32(n)<uint32(bV))+base.B2i32(uint32(o)<uint32(n))+base.B2i32(uint32(p)<uint32(o))+base.B2i32(uint32(q)<uint32(p))+base.B2i32(uint32(r)<uint32(q))+base.B2i32(uint32(bW)<uint32(r))
s=bX+base.I32_wrap_i64(int64(uint64(aJ)>>(uint(b)%64)))
t=s+base.I32_wrap_i64(int64(uint64(aL)>>(uint(b)%64)))
u=t+base.I32_wrap_i64(int64(uint64(aM)>>(uint(b)%64)))
v=u+base.I32_wrap_i64(int64(uint64(aO)>>(uint(b)%64)))
w=v+base.I32_wrap_i64(int64(uint64(aP)>>(uint(b)%64)))
x=w+base.I32_wrap_i64(int64(uint64(aR)>>(uint(b)%64)))
bY=x+base.I32_wrap_i64(int64(uint64(aS)>>(uint(b)%64)))
aU=aT+base.I64_extend_i32_u(bY)
aV=aU&c+aT
cD=int64(*_u32(a,uint32(l1)+4))
cE=int64(*_u32(a,uint32(l1)+24))
aW=cD*cE
aX=aV&c+aW
aY=aX&c+aW
cF=int64(*_u32(a,uint32(l1)+8))
cG=int64(*_u32(a,uint32(l1)+20))
aZ=cF*cG
a0=aY&c+aZ
a1=a0&c+aZ
cH=int64(*_u32(a,uint32(l1)+12))
cI=int64(*_u32(a,uint32(l1)+16))
a2=cH*cI
a3=a1&c+a2
a4=a3&c+a2
*_u32(a,uint32(l0)+28)=uint32(a4)
bZ=base.B2i32(uint32(s)<uint32(bX))+base.B2i32(uint32(t)<uint32(s))+base.B2i32(uint32(u)<uint32(t))+base.B2i32(uint32(v)<uint32(u))+base.B2i32(uint32(w)<uint32(v))+base.B2i32(uint32(x)<uint32(w))+base.B2i32(uint32(bY)<uint32(x))
y=bZ+base.I32_wrap_i64(int64(uint64(aU)>>(uint(b)%64)))
z=y+base.I32_wrap_i64(int64(uint64(aV)>>(uint(b)%64)))
A=z+base.I32_wrap_i64(int64(uint64(aX)>>(uint(b)%64)))
B=A+base.I32_wrap_i64(int64(uint64(aY)>>(uint(b)%64)))
C=B+base.I32_wrap_i64(int64(uint64(a0)>>(uint(b)%64)))
D=C+base.I32_wrap_i64(int64(uint64(a1)>>(uint(b)%64)))
E=D+base.I32_wrap_i64(int64(uint64(a3)>>(uint(b)%64)))
b0=E+base.I32_wrap_i64(int64(uint64(a4)>>(uint(b)%64)))
a5=int64(*_u32(a,uint32(l1)+16))
a6=base.I64_extend_i32_u(b0)+a5*a5
cJ=int64(*_u32(a,uint32(l1)+12))
cK=int64(*_u32(a,uint32(l1)+20))
a7=cJ*cK
a8=a6&c+a7
a9=a8&c+a7
cL=int64(*_u32(a,uint32(l1)+8))
cM=int64(*_u32(a,uint32(l1)+24))
ba=cL*cM
bb=a9&c+ba
bc=bb&c+ba
cN=int64(*_u32(a,uint32(l1)+4))
cO=int64(*_u32(a,uint32(l1)+28))
bd=cN*cO
be=bc&c+bd
bf=be&c+bd
*_u32(a,uint32(l0)+32)=uint32(bf)
cP=int64(*_u32(a,uint32(l1)+8))
cQ=int64(*_u32(a,uint32(l1)+28))
bg=cP*cQ
b1=base.B2i32(uint32(y)<uint32(bZ))+base.B2i32(uint32(z)<uint32(y))+base.B2i32(uint32(A)<uint32(z))+base.B2i32(uint32(B)<uint32(A))+base.B2i32(uint32(C)<uint32(B))+base.B2i32(uint32(D)<uint32(C))+base.B2i32(uint32(E)<uint32(D))+base.B2i32(uint32(b0)<uint32(E))
F=b1+base.I32_wrap_i64(int64(uint64(a6)>>(uint(b)%64)))
G=F+base.I32_wrap_i64(int64(uint64(a8)>>(uint(b)%64)))
H=G+base.I32_wrap_i64(int64(uint64(a9)>>(uint(b)%64)))
I=H+base.I32_wrap_i64(int64(uint64(bb)>>(uint(b)%64)))
J=I+base.I32_wrap_i64(int64(uint64(bc)>>(uint(b)%64)))
K=J+base.I32_wrap_i64(int64(uint64(be)>>(uint(b)%64)))
b2=K+base.I32_wrap_i64(int64(uint64(bf)>>(uint(b)%64)))
bh=bg+base.I64_extend_i32_u(b2)
bi=bh&c+bg
cR=int64(*_u32(a,uint32(l1)+12))
cS=int64(*_u32(a,uint32(l1)+24))
bj=cR*cS
bk=bi&c+bj
bl=bk&c+bj
cT=int64(*_u32(a,uint32(l1)+16))
cU=int64(*_u32(a,uint32(l1)+20))
bm=cT*cU
bn=bl&c+bm
bo=bn&c+bm
*_u32(a,uint32(l0)+36)=uint32(bo)
b3=base.B2i32(uint32(F)<uint32(b1))+base.B2i32(uint32(G)<uint32(F))+base.B2i32(uint32(H)<uint32(G))+base.B2i32(uint32(I)<uint32(H))+base.B2i32(uint32(J)<uint32(I))+base.B2i32(uint32(K)<uint32(J))+base.B2i32(uint32(b2)<uint32(K))
L=b3+base.I32_wrap_i64(int64(uint64(bh)>>(uint(b)%64)))
N=L+base.I32_wrap_i64(int64(uint64(bi)>>(uint(b)%64)))
O=N+base.I32_wrap_i64(int64(uint64(bk)>>(uint(b)%64)))
P=O+base.I32_wrap_i64(int64(uint64(bl)>>(uint(b)%64)))
Q=P+base.I32_wrap_i64(int64(uint64(bn)>>(uint(b)%64)))
b4=Q+base.I32_wrap_i64(int64(uint64(bo)>>(uint(b)%64)))
bp=int64(*_u32(a,uint32(l1)+20))
bq=base.I64_extend_i32_u(b4)+bp*bp
cV=int64(*_u32(a,uint32(l1)+16))
cW=int64(*_u32(a,uint32(l1)+24))
br=cV*cW
bs=bq&c+br
bt=bs&c+br
cX=int64(*_u32(a,uint32(l1)+12))
cY=int64(*_u32(a,uint32(l1)+28))
bu=cX*cY
bv=bt&c+bu
bw=bv&c+bu
*_u32(a,uint32(l0)+40)=uint32(bw)
cZ=int64(*_u32(a,uint32(l1)+16))
c0=int64(*_u32(a,uint32(l1)+28))
bx=cZ*c0
b5=base.B2i32(uint32(L)<uint32(b3))+base.B2i32(uint32(N)<uint32(L))+base.B2i32(uint32(O)<uint32(N))+base.B2i32(uint32(P)<uint32(O))+base.B2i32(uint32(Q)<uint32(P))+base.B2i32(uint32(b4)<uint32(Q))
R=b5+base.I32_wrap_i64(int64(uint64(bq)>>(uint(b)%64)))
S=R+base.I32_wrap_i64(int64(uint64(bs)>>(uint(b)%64)))
T=S+base.I32_wrap_i64(int64(uint64(bt)>>(uint(b)%64)))
U=T+base.I32_wrap_i64(int64(uint64(bv)>>(uint(b)%64)))
b6=U+base.I32_wrap_i64(int64(uint64(bw)>>(uint(b)%64)))
by=bx+base.I64_extend_i32_u(b6)
bz=by&c+bx
c1=int64(*_u32(a,uint32(l1)+20))
c2=int64(*_u32(a,uint32(l1)+24))
bA=c1*c2
bB=bz&c+bA
bC=bB&c+bA
*_u32(a,uint32(l0)+44)=uint32(bC)
b7=base.B2i32(uint32(R)<uint32(b5))+base.B2i32(uint32(S)<uint32(R))+base.B2i32(uint32(T)<uint32(S))+base.B2i32(uint32(U)<uint32(T))+base.B2i32(uint32(b6)<uint32(U))
V=b7+base.I32_wrap_i64(int64(uint64(by)>>(uint(b)%64)))
W=V+base.I32_wrap_i64(int64(uint64(bz)>>(uint(b)%64)))
X=W+base.I32_wrap_i64(int64(uint64(bB)>>(uint(b)%64)))
b8=X+base.I32_wrap_i64(int64(uint64(bC)>>(uint(b)%64)))
bD=int64(*_u32(a,uint32(l1)+24))
bE=base.I64_extend_i32_u(b8)+bD*bD
c3=int64(*_u32(a,uint32(l1)+20))
c4=int64(*_u32(a,uint32(l1)+28))
bF=c3*c4
bG=bE&c+bF
bH=bG&c+bF
*_u32(a,uint32(l0)+48)=uint32(bH)
c5=int64(*_u32(a,uint32(l1)+24))
c6=int64(*_u32(a,uint32(l1)+28))
bI=c5*c6
b9=base.B2i32(uint32(V)<uint32(b7))+base.B2i32(uint32(W)<uint32(V))+base.B2i32(uint32(X)<uint32(W))+base.B2i32(uint32(b8)<uint32(X))
Y=b9+base.I32_wrap_i64(int64(uint64(bE)>>(uint(b)%64)))
Z=Y+base.I32_wrap_i64(int64(uint64(bG)>>(uint(b)%64)))
ca=Z+base.I32_wrap_i64(int64(uint64(bH)>>(uint(b)%64)))
bJ=bI+base.I64_extend_i32_u(ca)
bK=bJ&c+bI
*_u32(a,uint32(l0)+52)=uint32(bK)
bL=int64(*_u32(a,uint32(l1)+28))
cb=base.B2i32(uint32(Y)<uint32(b9))+base.B2i32(uint32(Z)<uint32(Y))+base.B2i32(uint32(ca)<uint32(Z))
aa=cb+base.I32_wrap_i64(int64(uint64(bJ)>>(uint(b)%64)))
cc=aa+base.I32_wrap_i64(int64(uint64(bK)>>(uint(b)%64)))
bM=bL*bL+base.I64_extend_i32_u(cc)
*_u32(a,uint32(l0)+56)=uint32(bM)
*_i32(a,uint32(l0)+60)=base.I32_wrap_i64(int64(uint64(bM)>>(uint(b)%64)))+(base.B2i32(uint32(aa)<uint32(cb))+base.B2i32(uint32(cc)<uint32(aa)))
return
}
func Fn19971(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var aO,aP,aQ,c,b,l,aR,K,aS,aT,aU,aV,aW,aX,aY,aZ int32
var a0,a1,a2,a3,L,a4,s,a5,a6,a7,a8,a9,ba,bb,bc,N int32
var bd,e,be,O,bf,bg,P,bh,Q,R,bi,S,z,A,bj,T int32
var B,U,V,W,C,X,t,Y,bk,Z,aa,D,ab,bl,ac,E int32
var bm,F,bn,o,bo,bp,bq,ad,br,ae,af,bs,bt,bu,ag,bv int32
var bw,bx,ah,by,bz,bA,bB,ai,bC,G,bD,bE,bF,bG,aj,bH int32
var bI,bJ,h,bK,ak,p,u,bL,bM,bN,i,bO,al,v,bP,bQ int32
var bR,am,bS,an,bT,ao,bU,bV,bW,bX,ap,bY,j,bZ,aq,ar int32
var q,w,b0,b1,b2,f,b3,b4,b5,b6,as,b7,n,b8,b9,at int32
var ca,cb,cc,cd,au,ce,cf,av,r,cg,aw,ch,ci,H,x,cj int32
var ck,cl,cm,cn,ax,k,co,ay,I,y,cp,cq,cr,g,cs,az int32
var aA,ct,aB,cu,cv,cw,cx,aC,cy,cz,cA,aD,cB,cC,aE,cD int32
var aF,aG,cE,aH,cF,cG,aI,cH,cI,cJ,aJ,aK,cK,cL,cM,cN int32
var cO,cP,cQ,cR,cS,cT,cU,cV,cW,cX,aL,cY,cZ,c0,aM,aN int32
var c1,c2,d int32
var J,c3,c4 int64
aO=m.G0
aP=m.G4
if aO-aP<65536{goto y
}
aQ=m.G0
c=aQ-16
m.G0=c
b= *_i32(a,uint32(l1))
l=1
switch l0-l{case 0:goto h
default:d=l
case 2:goto z
case 3:goto A
case 4:goto B
case 14:goto C
}
b:m.G0=c+16
return d
y:base.Wasm_trap_unreachable()
for{}
i:Fn19551(m,n)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
d=0
goto b
C:if b==0{d=l
goto b
}
aL= *_i32(a,uint32(l3)+140)
cY= *_i32(a,uint32(l3)+136)
*_i32(a,uint32(b)+136)=cY
cZ= *_i32(a,uint32(b)+140)
Fn18829(m,cZ,9127511,595)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
aM=0
*_i32(a,uint32(b)+140)=aM
if aL==aM{d=l
goto b
}
aN=Fn18840(m,aL,9127511,598)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
*_i32(a,uint32(b)+140)=aN
d=base.B2i32(aN!=0)
goto b
z:aJ= *_i32(a,uint32(b)+124)
if aJ==0{goto d
}
aK= *_i32(a,uint32(aJ)+8)
if aK==0{goto d
}
cK=m.T0[aK].(func(*base.Module,int32)int32)(m,b)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
if cK!=0{goto d
}
d=0
goto b
B:s=b+104
a5=Fn18072(m,24236220,9420218)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if a5==0{goto j
}
a7= *_i32(a,uint32(b)+72)
if a7&1048832!=256{goto j
}
a8= *_i32(a,uint32(b)+120)
*_i32(a,uint32(s)+16)=a8
c3= *_i64(a,uint32(b)+112)
*_i64(a,uint32(s)+8)=c3
c4= *_i64(a,uint32(b)+104)
*_i64(a,uint32(s))=c4
N=1
D:if N==0{goto E
}
F:e=Fn19838(m,b,770,c+8)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
*_i32(a,uint32(b)+80)=e
O= *_i32(a,uint32(c)+8)
if e!=0{goto k
}
if O== -1{goto k
}
Fn17928(m)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
Fn17929(m,9127511,252,9140042)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
P=0
Fn17930(m,13,183,8479890,P)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
d=P
goto b
h:J=0
*_i64(a,uint32(b)+80)=J
*_i64(a,uint32(b)+72)=J
*_i32(a,uint32(b)+88)=32895
L=0
*_i32(a,uint32(b)+128)=L
*_i32(a,uint32(b)+100)=L
*_i64(a,uint32(b)+92)=J
a4= *(*int32)(unsafe.Add(a,_consts[25]))
*_i32(a,uint32(b)+124)=a4
d=l
goto b
A:aR= *_i32(a,uint32(b)+124)
K= *_i32(a,uint32(aR)+8)
if K==0{goto G
}
aS=m.T0[K].(func(*base.Module,int32)int32)(m,b)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if aS==0{d=0
goto b
}
G:aU= *_i32(a,uint32(b)+76)
Fn19566(m,aU)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
aW= *_i32(a,uint32(b)+80)
Fn19582(m,aW)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
aY= *_i32(a,uint32(b)+92)
Fn17052(m,aY)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
a0= *_i32(a,uint32(b)+96)
Fn17052(m,a0)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
a2= *_i32(a,uint32(b)+100)
Fn19451(m,a2,12264)
a=m.M
a3=m.ExcPending
if a3==0{goto h
}
a:return 0
j:a9= *_i32(a,uint32(b)+136)
ba= *_i32(a,uint32(b)+140)
bb=Fn17564(m,24362552,24236220,b,s,0,a9,ba)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
N=bb
goto D
E:bd= *_i32(a,uint32(b)+72)
*_i32(a,uint32(b)+72)=bd|1048576
goto F
k:if e!=0{goto H
}
if O== -1{goto l
}
I:bu= *_i32(a,uint32(b)+72)
*_i32(a,uint32(b)+72)=bu|128
l:ag=Fn19838(m,b,90,c+8)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
*_i32(a,uint32(b)+76)=ag
if ag!=0{goto m
}
bw= *_i32(a,uint32(c)+8)
if bw== -1{goto m
}
bx= *_i32(a,uint32(b)+72)
*_i32(a,uint32(b)+72)=bx|128
m:ah=Fn19838(m,b,88,c+8)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
*_i32(a,uint32(b)+92)=ah
if ah!=0{goto n
}
bz= *_i32(a,uint32(c)+8)
if bz== -1{goto n
}
Fn17928(m)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
Fn17929(m,9127511,271,9140042)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
ai=0
Fn17930(m,13,183,8744266,ai)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
d=ai
goto b
H:Q= *_i32(a,uint32(b)+84)
R=Q|1
*_i32(a,uint32(b)+84)=R
bi= *_i32(a,uint32(e)+4)
if bi<=0{goto J
}
S=Q|5
*_i32(a,uint32(b)+84)=S
z=S
A=1
K:bj= *_i32(a,uint32(e)+8)
if 0<bj{goto L
}
B=z
U=A
M:V= *_i32(a,uint32(e)+20)
W=base.B2i32(0<V)
if 0<V{goto N
}
C=B
O:X=U+W
if 1<uint32(X){goto P
}
t=C
Q:Y=0
if base.B2i32(W==Y)&base.B2i32(uint32(X)<2)==Y{goto R
}
S:bk= *_i32(a,uint32(e)+16)
if 0<bk{goto T
}
aa=t
U:D= *_i32(a,uint32(e)+12)
if D!=0{goto V
}
W:bn= *_i32(a,uint32(b)+12)
o= *_i32(a,uint32(e))
if o==0{af=1
goto X
}
bo= *_i32(a,uint32(o))
if bo==1{goto Y
}
ae=1
Z:af=ae
X:bs= *_i32(a,uint32(b)+84)
if bs!=1{goto o
}
bt= *_i32(a,uint32(e))
if bt!=0{goto o
}
*_i32(a,uint32(b)+84)=3
o:if af==0{goto I
}
goto l
J:z=R
A=0
goto K
L:T=z|8
*_i32(a,uint32(b)+84)=T
B=T
U=A+1
goto M
N:C=B|16
goto O
P:t=C|2
goto Q
R: *_i32(a,uint32(b)+84)=t
goto S
T:Z=t|32
*_i32(a,uint32(b)+84)=Z
aa=Z
goto U
V: *_i32(a,uint32(b)+84)=aa|64
ab= *_i32(a,uint32(D))
if ab<=0{goto aa
}
ac= *_i32(a,uint32(D)+8)
E=int32(*_u8(a,uint32(ac)))
*_i32(a,uint32(b)+88)=E
if ab==1{F=E
goto p
}
bm=int32(*_u8(a,uint32(ac)+1))
F=bm<<8|E
p: *_i32(a,uint32(b)+88)=F&32895
goto W
aa:bl= *_i32(a,uint32(b)+88)
F=bl
goto p
Y:bp= *_i32(a,uint32(o)+8)
Fn19982(m,bp)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
ad=Fn19587(m,o,bn)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
*_i32(a,uint32(o)+8)=ad
ae=base.B2i32(ad!=0)
goto Z
n:G=Fn19838(m,b,140,c+8)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
*_i32(a,uint32(b)+96)=G
if G!=0{goto q
}
bE= *_i32(a,uint32(c)+8)
if bE== -1{goto q
}
Fn17928(m)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
Fn17929(m,9127511,277,9140042)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
aj=0
Fn17930(m,13,183,8643752,aj)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
d=aj
goto b
q:if G==0{goto r
}
bI= *_i32(a,uint32(b)+92)
if bI!=0{goto r
}
bJ= *_i32(a,uint32(b)+72)
*_i32(a,uint32(b)+72)=bJ|128
r:h= *_i32(a,uint32(b)+28)
if h==0{goto ab
}
bK= *_i32(a,uint32(h))
ak=bK
ac:if ak<=0{goto s
}
p=0
ad:u=0
if h==u{i=u
goto e
}
if p<0{i=u
goto e
}
bL= *_i32(a,uint32(h))
if bL<=p{i=u
goto e
}
bM= *_i32(a,uint32(h)+4)
bN= *_i32(a,uint32(bM+p<<2))
i=bN
e:if i==0{goto ae
}
bO= *_i32(a,uint32(i))
al=bO
af:v=Fn19065(m,al)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
if v==857{goto ag
}
ah:if i==0{goto ai
}
bR= *_i32(a,uint32(i)+4)
am=base.B2i32(0<bR)
aj:if am==0{goto c
}
if v==90{goto c
}
if v==140{goto c
}
if v==770{goto c
}
bS= *_i32(a,uint32(b)+72)
*_i32(a,uint32(b)+72)=bS|512
s:bU= *_i32(a,uint32(b)+16)
if bU==0{goto ak
}
j= *_i32(a,uint32(b)+24)
if j==0{goto al
}
bZ= *_i32(a,uint32(j))
aq=bZ
am:if aq<=0{goto t
}
ar=0
q=0
an:w=0
if j==w{f=w
goto f
}
if q<0{f=w
goto f
}
b0= *_i32(a,uint32(j))
if b0<=q{f=w
goto f
}
b1= *_i32(a,uint32(j)+4)
b2= *_i32(a,uint32(b1+q<<2))
f=b2
f:b3= *_i32(a,uint32(f)+16)
if b3==0{goto ao
}
n=Fn19843(m,f,771,c+12)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
if n==0{goto ap
}
aq:if n!=0{goto ar
}
H=ar
as: *_i32(a,uint32(f)+24)=H
x=Fn19843(m,f,141,c+12)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
if x==0{goto at
}
au:if x!=0{goto av
}
*_i32(a,uint32(f)+28)= -1
aw:ax=0
*_i32(a,uint32(c)+12)=ax
k= *_i32(a,uint32(f)+20)
if k==ax{goto ax
}
co= *_i32(a,uint32(k))
ay=co
ay:if 0<ay{goto u
}
az:aG=q+1
if j==0{goto aA
}
cE= *_i32(a,uint32(j))
aH=cE
aB:if aG<aH{ar=H
q=aG
goto an
}
t:cG= *_i32(a,uint32(b)+124)
aI= *_i32(a,uint32(cG)+4)
if aI==0{goto v
}
cH=m.T0[aI].(func(*base.Module,int32)int32)(m,b)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
if cH!=0{goto v
}
d=0
goto b
ab:ak= -1
goto ac
ae:al=0
goto af
ag:bQ= *_i32(a,uint32(b)+72)
*_i32(a,uint32(b)+72)=bQ|4096
goto ah
c:an=p+1
if h==0{goto aC
}
bT= *_i32(a,uint32(h))
ao=bT
aD:if an<ao{p=an
goto ad
}
goto s
ai:am=0
goto aj
aC:ao= -1
goto aD
ak:bV= *_i32(a,uint32(b)+72)
*_i32(a,uint32(b)+72)=bV|128
Fn17928(m)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
Fn17929(m,9127511,92,8551658)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
ap=0
Fn17930(m,13,184,9057586,ap)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
d=ap
goto b
al:aq= -1
goto am
aE:cF= *_i32(a,uint32(b)+72)
*_i32(a,uint32(b)+72)=cF|128
goto t
ao:b4= *_i32(a,uint32(b)+72)
*_i32(a,uint32(b)+72)=b4|128
Fn17928(m)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
Fn17929(m,9127511,124,8551658)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
as=0
Fn17930(m,13,184,9057664,as)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
d=as
goto b
w:goto aE
ap:b9= *_i32(a,uint32(c)+12)
if b9!= -1{goto w
}
goto aq
ar:at= *_i32(a,uint32(b)+80)
if at!=0{goto aF
}
aG:cb= *_i32(a,uint32(b)+72)
*_i32(a,uint32(b)+72)=cb|128
Fn17928(m)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
Fn17929(m,9127511,144,8551658)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
au=0
Fn17930(m,13,219,8510295,au)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
Fn19551(m,n)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
d=au
goto b
aH:av= *_i32(a,uint32(b)+100)
if av==0{goto aI
}
aw=av
aJ:ch=Fn19448(m,aw,n)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
if ch==0{goto i
}
H=n
goto as
aF:ca= *_i32(a,uint32(at)+16)
if ca!=0{goto aH
}
goto aG
aI:r=Fn19435(m)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
if r!=0{goto aK
}
aL: *_i32(a,uint32(b)+100)=r
if r==0{goto i
}
aw=r
goto aJ
aK: *_i32(a,uint32(r)+24)=12265
goto aL
at:ck= *_i32(a,uint32(c)+12)
if ck!= -1{goto w
}
goto au
av:cl=Fn17006(m,x)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
*_i32(a,uint32(f)+28)=cl
Fn17052(m,x)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
goto aw
ax:ay= -1
goto ay
u:I= *_i32(a,uint32(c)+12)
y=0
if k==y{g=y
goto g
}
if I<0{g=y
goto g
}
cp= *_i32(a,uint32(k))
if cp<=I{g=y
goto g
}
cq= *_i32(a,uint32(k)+4)
cr= *_i32(a,uint32(cq+I<<2))
g=cr
g:if g==0{goto aM
}
cs= *_i32(a,uint32(g))
az=cs
aN:aA=Fn19065(m,az)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
if aA==142{goto aO
}
aP:if g==0{goto aQ
}
cA= *_i32(a,uint32(g)+4)
aD=base.B2i32(0<cA)
aR:if aA==771{goto x
}
if aD==0{goto x
}
cB= *_i32(a,uint32(b)+72)
*_i32(a,uint32(b)+72)=cB|512
x:cC= *_i32(a,uint32(c)+12)
aE=cC+1
*_i32(a,uint32(c)+12)=aE
if k==0{goto aS
}
cD= *_i32(a,uint32(k))
aF=cD
aT:if aE<aF{goto u
}
goto az
aM:az=0
goto aN
aO:aB=Fn19682(m,g)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
if aB==0{goto aU
}
Fn17052(m,aB)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
goto aP
aU:cv= *_i32(a,uint32(b)+72)
*_i32(a,uint32(b)+72)=cv|128
Fn17928(m)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
Fn17929(m,9127511,192,8551658)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
aC=0
Fn17930(m,13,184,9057623,aC)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
d=aC
goto b
aQ:aD=0
goto aR
aS:aF= -1
goto aT
aA:aH= -1
goto aB
v:cJ= *_i32(a,uint32(b)+72)
*_i32(a,uint32(b)+72)=cJ|256
d=1
goto b
d:cM= *_i32(a,uint32(b)+76)
Fn19566(m,cM)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
cO= *_i32(a,uint32(b)+80)
Fn19582(m,cO)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
cQ= *_i32(a,uint32(b)+92)
Fn17052(m,cQ)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
cS= *_i32(a,uint32(b)+96)
Fn17052(m,cS)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
cU= *_i32(a,uint32(b)+100)
Fn19451(m,cU,12264)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
cW= *_i32(a,uint32(b)+140)
Fn18829(m,cW,9127511,331)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
d=l
goto b
}
func Fn20622(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var a7,a8,a9,ba,b,a0,aY,d,e,I,J,au,av,aw,ax,ay int32
var az,K,aA,L,aB,aC,f,N,aD,aE,g,aF,h,aG,i,j int32
var aH,aI,k,l,n,o,aJ,aK,p,q,r,s,aL,aM,O,t int32
var u,aN,v,aO,w,aP,x,y,z,A,B,C,D,E,F,G int32
var H,P,aQ,a1,Q,R,aR,S,T,aS,U,V,W,X,Y,Z int32
var aa,ab,ac,ad,ae,af,ag,c,aT,ah,aU,ai,aV,aj,aW,ak int32
var al,am,an,ao,ap,aq,ar,as,at,a2,aX,a3,aZ,a4,a5,a6 int32
if l2!=0{a7= *_i32(a,uint32(l0))
a8= *_i32(a,uint32(l0)+4)
a9= *_i32(a,uint32(l0)+8)
ba= *_i32(a,uint32(l0)+12)
b=l1
a0=l2
aY=a7
d=a8
e=a9
I=ba
for{J=16
au= *_i32(a,uint32(b+J))
av= *_i32(a,uint32(b+32))
aw= *_i32(a,uint32(b+48))
ax= *_i32(a,uint32(b))
ay= *_i32(a,uint32(b+36))
az= *_i32(a,uint32(b+52))
K=4
aA= *_i32(a,uint32(b+K))
L=20
aB= *_i32(a,uint32(b+L))
aC=7
f=base.I32_rotl(ax+(aY+((e^I)&d^I))-680876936,aC)+d
N=12
aD= *_i32(a,uint32(b+N))
aE= *_i32(a,uint32(b+8))
g=base.I32_rotl(I+aA+(f&(d^e)^e)-389564586,N)+f
aF=17
h=base.I32_rotl(e+aE+(g&(f^d)^d)+606105819,aF)+g
aG=22
i=base.I32_rotl(d+aD+(h&(f^g)^f)-1044525330,aG)+h
j=base.I32_rotl(au+f+(i&(g^h)^g)-176418897,aC)+i
aH= *_i32(a,uint32(b+28))
aI= *_i32(a,uint32(b+24))
k=base.I32_rotl(g+aB+(j&(i^h)^h)+1200080426,N)+j
l=base.I32_rotl(aI+h+(k&(i^j)^i)-1473231341,aF)+k
n=base.I32_rotl(aH+i+(l&(k^j)^j)-45705983,aG)+l
o=base.I32_rotl(av+j+(n&(l^k)^k)+1770035416,aC)+n
aJ= *_i32(a,uint32(b+44))
aK= *_i32(a,uint32(b+40))
p=base.I32_rotl(k+ay+(o&(l^n)^l)-1958414417,N)+o
q=base.I32_rotl(aK+l+(p&(n^o)^n)-42063,aF)+p
r=base.I32_rotl(aJ+n+(q&(p^o)^o)-1990404162,aG)+q
s=base.I32_rotl(aw+o+(r&(p^q)^p)+1804603682,aC)+r
aL= *_i32(a,uint32(b+60))
aM= *_i32(a,uint32(b+56))
O=base.I32_rotl(p+az+(s&(q^r)^q)-40341101,N)+s
t=base.I32_rotl(aM+q+(O&(r^s)^r)-1502002290,aF)+O
u=base.I32_rotl(aL+r+(t&(s^O)^s)+1236535329,aG)+t
aN=5
v=base.I32_rotl(aA+s+((u^t)&O^t)-165796510,aN)+u
aO=9
w=base.I32_rotl(O+aI+((u^v)&t^u)-1069501632,aO)+v
aP=14
x=base.I32_rotl(t+aJ+((w^v)&u^v)+643717713,aP)+w
y=base.I32_rotl(u+ax+((x^w)&v^w)-373897302,L)+x
z=base.I32_rotl(aB+v+((y^x)&w^x)-701558691,aN)+y
A=base.I32_rotl(w+aK+((y^z)&x^y)+38016083,aO)+z
B=base.I32_rotl(x+aL+((A^z)&y^z)-660478335,aP)+A
C=base.I32_rotl(y+au+((B^A)&z^A)-405537848,L)+B
D=base.I32_rotl(ay+z+((C^B)&A^B)+568446438,aN)+C
E=base.I32_rotl(A+aM+((C^D)&B^C)-1019803690,aO)+D
F=base.I32_rotl(B+aD+((E^D)&C^D)-187363961,aP)+E
G=base.I32_rotl(C+av+((F^E)&D^E)+1163531501,L)+F
H=base.I32_rotl(az+D+((G^F)&E^F)-1444681467,aN)+G
P=base.I32_rotl(E+aE+((G^H)&F^G)-51403784,aO)+H
aQ=base.I32_rotl(F+aH+((P^H)&G^H)+1735328473,aP)+P
a1=aQ^P
Q=base.I32_rotl(G+aw+(a1&H^P)-1926607734,L)+aQ
R=base.I32_rotl(aB+H+(a1^Q)-378558,K)+Q
aR=11
S=base.I32_rotl(P+av+(Q^aQ^R)-2022574463,aR)+R
T=base.I32_rotl(aQ+aJ+(S^(Q^R))+1839030562,J)+S
aS=23
U=base.I32_rotl(Q+aM+(S^R^T)-35309556,aS)+T
V=base.I32_rotl(aA+R+(T^S^U)-1530992060,K)+U
W=base.I32_rotl(S+au+(U^T^V)+1272893353,aR)+V
X=base.I32_rotl(T+aH+(W^(U^V))-155497632,J)+W
Y=base.I32_rotl(U+aK+(W^V^X)-1094730640,aS)+X
Z=base.I32_rotl(az+V+(X^W^Y)+681279174,K)+Y
aa=base.I32_rotl(W+ax+(Y^X^Z)-358537222,aR)+Z
ab=base.I32_rotl(X+aD+(aa^(Y^Z))-722521979,J)+aa
ac=base.I32_rotl(Y+aI+(aa^Z^ab)+76029189,aS)+ab
ad=base.I32_rotl(ay+Z+(ab^aa^ac)-640364487,K)+ac
ae=base.I32_rotl(aa+aw+(ac^ab^ad)-421815835,aR)+ad
af=base.I32_rotl(ab+aL+(ac^ad^ae)+530742520,J)+ae
ag=base.I32_rotl(ac+aE+(ae^ad^af)-995338651,aS)+af
c= -1
aT=6
ah=base.I32_rotl(ax+ad+(ag|(ae^c)^af)-198630844,aT)+ag
aU=10
ai=base.I32_rotl(ae+aH+(ah|(af^c)^ag)+1126891415,aU)+ah
aV=15
aj=base.I32_rotl(af+aM+(ai|(ag^c)^ah)-1416354905,aV)+ai
aW=21
ak=base.I32_rotl(ag+aB+(aj|(ah^c)^ai)-57434055,aW)+aj
al=base.I32_rotl(aw+ah+(ak|(ai^c)^aj)+1700485571,aT)+ak
am=base.I32_rotl(ai+aD+(al|(aj^c)^ak)-1894986606,aU)+al
an=base.I32_rotl(aj+aK+(am|(ak^c)^al)-1051523,aV)+am
ao=base.I32_rotl(ak+aA+(an|(al^c)^am)-2054922799,aW)+an
ap=base.I32_rotl(av+al+(ao|(am^c)^an)+1873313359,aT)+ao
aq=base.I32_rotl(am+aL+(ap|(an^c)^ao)-30611744,aU)+ap
ar=base.I32_rotl(an+aI+(aq|(ao^c)^ap)-1560198380,aV)+aq
as=base.I32_rotl(ao+az+(ar|(ap^c)^aq)+1309151649,aW)+ar
at=base.I32_rotl(au+ap+(as|(aq^c)^ar)-145523070,aT)+as
a2=aY+at
*_i32(a,uint32(l0))=a2
aX=base.I32_rotl(aq+aJ+(at|(ar^c)^as)-1120210379,aU)+at
a3=aX+I
*_i32(a,uint32(l0)+12)=a3
aZ=base.I32_rotl(ar+aE+(aX|(as^c)^at)+718787259,aV)+aX
a4=aZ+e
*_i32(a,uint32(l0)+8)=a4
a5=aZ+d+base.I32_rotl(as+ay+(aZ|(at^c)^aX)-343485551,aW)
*_i32(a,uint32(l0)+4)=a5
a6=a0-1
if a6!=0{b=b- -64
a0=a6
aY=a2
d=a5
e=a4
I=a3
continue
}
break
break
}
}else{}
return
}
func Fn22925(m*base.Module,l0 int32){a:=m.M
var al,am,an,ao,ap,z,aq,i,A,B,ar,C,as,at,au,j int32
var D,av,E,aw,F,G,ax,ay,k,H,az,I,J,K,aA,L int32
var N,aB,aC,O,aD,P,l,Q,aE,aF,R,n,aG,c,aH,S int32
var aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX int32
var aY,T,aZ,o,p,a0,a1,a2,a3,a4,a5,a6,a7,a8,a9,q int32
var f,U,ba,bb,bc,bd,be,bf,bg,bh,bi,bj,V,r,b,W int32
var bk,bl,X,bm,bn,Y,bo,bp,bq,br,bs,bt,bu,bv,bw,bx int32
var by,bz,bA,bB,bC,bD,bE,bF,bG,Z,bH,s,t,bI,bJ,bK int32
var bL,bM,bN,bO,bP,bQ,bR,aa,g,ab,bS,bT,bU,bV,bW,bX int32
var bY,bZ,b0,b1,ac,ad,u,v,e,b2,b3,b4,ae,b5,b6,af int32
var b7,w,x,b8,b9,ca,cb,cc,cd,ce,cf,cg,ch,ag,h,ah int32
var ci,cj,ck,cl,cm,cn,co,cp,cq,cr,ai,cs,ct,cu,aj,cv int32
var cw,cx,d,cy,cz,cA,cB,cC,cD,cE,cF,cG,cH,cI,cJ,cK int32
var cL,cM,cN,cO,ak,cP,cQ,cR,cS,y,cT,cU,cV,cW,cX,cY int32
var cZ,c0,c1,c2,c3,c4,c5,c6,c7,c8,c9,da,db,dc,dd int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=aT,aV,a4,a6,be,bg,bB,bD,bM,bO,bW,bY,cc,ce,cm,co
_,_,_,_,_,_=cJ,cL,cX,cZ,c7,c9
al=m.G0
am=m.G4
if al-am<65536{goto k
}
an=m.G0
m.G0=an-32
ao=int32(*_u8(a,uint32(l0)+97))
if ao!=167{goto c
}
ap= *_i32(a,uint32(l0)+4)
if ap!=0{goto c
}
z= *_i32(a,uint32(l0)+20)
if 0<z{goto l
}
m:Fn22971(m,l0,0)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
Fn22972(m,l0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au= *_i32(a,uint32(l0)+20)
if au<=0{goto d
}
j= *_i32(a,uint32(l0)+16)
D= *_i32(a,uint32(j)+4)
if D!=0{goto n
}
o:aw= *_i32(a,uint32(l0)+20)
if aw<2{goto d
}
F= *_i32(a,uint32(l0)+16)
G= *_i32(a,uint32(F)+20)
if G!=0{goto p
}
q:ay= *_i32(a,uint32(l0)+20)
if ay<3{goto d
}
k=44
H=2
r:az= *_i32(a,uint32(l0)+16)
I=az+k
J=I-8
K= *_i32(a,uint32(J))
if K!=0{goto s
}
t:N=H+1
aB= *_i32(a,uint32(l0)+20)
if N<aB{k=k+16
H=N
goto r
}
d:aC= *_i32(a,uint32(l0)+16)
O= *_i32(a,uint32(aC)+28)
if O!=0{goto u
}
v:P= *_i32(a,uint32(l0)+412)
if P!=0{goto w
}
x:Fn22951(m,l0)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
R= *_i32(a,uint32(l0)+424)
if R!=0{goto y
}
o=0
z: *_i32(a,uint32(l0)+424)=0
p= *_i32(a,uint32(l0)+428)
if p!=0{goto A
}
B:q=0
*_i32(a,uint32(l0)+416)=q
*_i32(a,uint32(l0)+428)=q
if o!=0{goto C
}
D: *_i32(a,uint32(l0)+420)=0
V= *_i32(a,uint32(l0)+440)
if V!=0{goto E
}
s=q
F: *_i32(a,uint32(l0)+440)=0
t= *_i32(a,uint32(l0)+444)
if t!=0{goto G
}
H:aa=0
*_i32(a,uint32(l0)+432)=aa
*_i32(a,uint32(l0)+444)=aa
if s!=0{goto I
}
J:ac=0
*_i32(a,uint32(l0)+436)=ac
ad= *_i32(a,uint32(l0)+396)
if ad!=0{goto K
}
w=ac
L: *_i32(a,uint32(l0)+396)=0
x= *_i32(a,uint32(l0)+400)
if x!=0{goto M
}
N:ag=0
*_i32(a,uint32(l0)+388)=ag
*_i32(a,uint32(l0)+400)=ag
if w!=0{goto O
}
P:ai=0
*_i32(a,uint32(l0)+64)=ai
*_i32(a,uint32(l0)+392)=ai
cs= *_i32(a,uint32(l0)+292)
if cs!=0{goto Q
}
*_i32(a,uint32(l0)+68)= -1
aj=0
R:Fn22976(m,aj)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
cw=213
*_u8(a,uint32(l0)+97)=uint8(cw)
cx= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(cx)+28)
if d==0{goto b
}
cy= *_i32(a,uint32(l0)+356)
if uint32(cy)<=uint32(d){goto g
}
cz= *_i32(a,uint32(l0)+348)
if uint32(cz)<=uint32(d){goto S
}
cB= *_i32(a,uint32(l0)+352)
if uint32(d)<uint32(cB){goto g
}
cC= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(d))=cC
*_i32(a,uint32(l0)+336)=d
b:ak= *_i32(a,uint32(l0)+260)
if ak!=0{goto T
}
U:cR=206
*_u8(a,uint32(l0)+97)=uint8(cR)
cS=int32(*_u8(a,uint32(l0)+312))
if cS==0{goto h
}
y= *_i32(a,uint32(l0)+352)
if y==0{goto h
}
cT= *(*int32)(unsafe.Add(a,_consts[26]))
if cT!=0{goto V
}
W:c1= *(*int32)(unsafe.Add(a,_consts[27]))
m.T0[c1].(func(*base.Module,int32))(m,y)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
h:c3= *(*int32)(unsafe.Add(a,_consts[26]))
if c3!=0{goto X
}
Y:db= *(*int32)(unsafe.Add(a,_consts[27]))
m.T0[db].(func(*base.Module,int32))(m,l0)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
c:dd=m.G0
m.G0=dd+32
return
k:base.Wasm_trap_unreachable()
for{}
l:aq= *_i32(a,uint32(l0)+16)
i=aq+4
A=z
Z:B= *_i32(a,uint32(i))
if B!=0{goto aa
}
ab:C=A-1
if C!=0{i=i+16
A=C
goto Z
}
goto m
aa:ar= *_i32(a,uint32(B)+16)
if ar!=0{goto c
}
goto ab
a:return
n:Fn22973(m,D)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
E=0
*_i32(a,uint32(j)+12)=E
*_i32(a,uint32(j)+4)=E
goto o
p:Fn22973(m,G)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
*_i32(a,uint32(F)+20)=0
goto q
s:Fn22973(m,K)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
L=0
*_i32(a,uint32(I))=L
*_i32(a,uint32(J))=L
goto t
u:Fn22949(m,O)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto v
w: *_i32(a,uint32(l0)+412)=0
l=P
ac:Q= *_i32(a,uint32(l)+24)
Fn22950(m,l)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if Q!=0{l=Q
goto ac
}
goto x
y:n=R
ad:aG= *_i32(a,uint32(n)+8)
c=aG
ae:Fn22974(m,l0,c)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
S= *_i32(a,uint32(c)+12)
aI= *_i32(a,uint32(l0)+356)
if uint32(aI)<=uint32(c){goto i
}
aJ= *_i32(a,uint32(l0)+348)
if uint32(aJ)<=uint32(c){goto af
}
aL= *_i32(a,uint32(l0)+352)
if uint32(c)<uint32(aL){goto i
}
aM= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(c))=aM
*_i32(a,uint32(l0)+336)=c
e:if S!=0{c=S
goto ae
}
T= *_i32(a,uint32(n))
if T!=0{n=T
goto ad
}
aZ= *_i32(a,uint32(l0)+424)
o=aZ
goto z
i:aN= *_i32(a,uint32(l0)+528)
if aN!=0{goto ag
}
aP= *(*int32)(unsafe.Add(a,_consts[26]))
if aP!=0{goto ah
}
ai:aX= *(*int32)(unsafe.Add(a,_consts[27]))
m.T0[aX].(func(*base.Module,int32))(m,c)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
goto e
af:aK= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(c))=aK
*_i32(a,uint32(l0)+344)=c
goto e
ag:Fn22852(m,l0,c)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto e
ah:aQ= *(*int32)(unsafe.Add(a,_consts[28]))
aR=m.T0[aQ].(func(*base.Module,int32)int32)(m,c)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
aT=28166848
aU= *(*int32)(unsafe.Add(a,_consts[29]))
*(*int32)(unsafe.Add(a,_consts[29]))=aU-aR
aV=28166884
aW= *(*int32)(unsafe.Add(a,_consts[30]))
*(*int32)(unsafe.Add(a,_consts[30]))=aW-1
goto ai
A:a0= *(*int32)(unsafe.Add(a,_consts[26]))
if a0!=0{goto aj
}
ak:a8= *(*int32)(unsafe.Add(a,_consts[27]))
m.T0[a8].(func(*base.Module,int32))(m,p)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
goto B
aj:a1= *(*int32)(unsafe.Add(a,_consts[28]))
a2=m.T0[a1].(func(*base.Module,int32)int32)(m,p)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
a4=28166848
a5= *(*int32)(unsafe.Add(a,_consts[29]))
*(*int32)(unsafe.Add(a,_consts[29]))=a5-a2
a6=28166884
a7= *(*int32)(unsafe.Add(a,_consts[30]))
*(*int32)(unsafe.Add(a,_consts[30]))=a7-1
goto ak
C:f=o
al:U= *_i32(a,uint32(f))
ba= *(*int32)(unsafe.Add(a,_consts[26]))
if ba!=0{goto am
}
an:bi= *(*int32)(unsafe.Add(a,_consts[27]))
m.T0[bi].(func(*base.Module,int32))(m,f)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if U!=0{f=U
goto al
}
goto D
am:bb= *(*int32)(unsafe.Add(a,_consts[28]))
bc=m.T0[bb].(func(*base.Module,int32)int32)(m,f)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
be=28166848
bf= *(*int32)(unsafe.Add(a,_consts[29]))
*(*int32)(unsafe.Add(a,_consts[29]))=bf-bc
bg=28166884
bh= *(*int32)(unsafe.Add(a,_consts[30]))
*(*int32)(unsafe.Add(a,_consts[30]))=bh-1
goto an
E:r=V
ao:b= *_i32(a,uint32(r)+8)
W= *_i32(a,uint32(b)+16)
if W!=0{goto ap
}
aq:X= *_i32(a,uint32(b)+36)
if X!=0{goto ar
}
as:Y= *_i32(a,uint32(b)+56)
if Y!=0{goto at
}
au:bq= *_i32(a,uint32(l0)+356)
if uint32(bq)<=uint32(b){goto j
}
br= *_i32(a,uint32(l0)+348)
if uint32(br)<=uint32(b){goto av
}
bt= *_i32(a,uint32(l0)+352)
if uint32(b)<uint32(bt){goto j
}
bu= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(b))=bu
*_i32(a,uint32(l0)+336)=b
f:Z= *_i32(a,uint32(r))
if Z!=0{r=Z
goto ao
}
bH= *_i32(a,uint32(l0)+440)
s=bH
goto F
ap:bk= *_i32(a,uint32(b)+8)
m.T0[W].(func(*base.Module,int32))(m,bk)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
goto aq
ar:bm= *_i32(a,uint32(b)+28)
m.T0[X].(func(*base.Module,int32))(m,bm)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
goto as
at:bo= *_i32(a,uint32(b)+48)
m.T0[Y].(func(*base.Module,int32))(m,bo)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
goto au
j:bv= *_i32(a,uint32(l0)+528)
if bv!=0{goto aw
}
bx= *(*int32)(unsafe.Add(a,_consts[26]))
if bx!=0{goto ax
}
ay:bF= *(*int32)(unsafe.Add(a,_consts[27]))
m.T0[bF].(func(*base.Module,int32))(m,b)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
goto f
av:bs= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(b))=bs
*_i32(a,uint32(l0)+344)=b
goto f
aw:Fn22852(m,l0,b)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
goto f
ax:by= *(*int32)(unsafe.Add(a,_consts[28]))
bz=m.T0[by].(func(*base.Module,int32)int32)(m,b)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
bB=28166848
bC= *(*int32)(unsafe.Add(a,_consts[29]))
*(*int32)(unsafe.Add(a,_consts[29]))=bC-bz
bD=28166884
bE= *(*int32)(unsafe.Add(a,_consts[30]))
*(*int32)(unsafe.Add(a,_consts[30]))=bE-1
goto ay
G:bI= *(*int32)(unsafe.Add(a,_consts[26]))
if bI!=0{goto az
}
aA:bQ= *(*int32)(unsafe.Add(a,_consts[27]))
m.T0[bQ].(func(*base.Module,int32))(m,t)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
goto H
az:bJ= *(*int32)(unsafe.Add(a,_consts[28]))
bK=m.T0[bJ].(func(*base.Module,int32)int32)(m,t)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
bM=28166848
bN= *(*int32)(unsafe.Add(a,_consts[29]))
*(*int32)(unsafe.Add(a,_consts[29]))=bN-bK
bO=28166884
bP= *(*int32)(unsafe.Add(a,_consts[30]))
*(*int32)(unsafe.Add(a,_consts[30]))=bP-1
goto aA
I:g=s
aB:ab= *_i32(a,uint32(g))
bS= *(*int32)(unsafe.Add(a,_consts[26]))
if bS!=0{goto aC
}
aD:b0= *(*int32)(unsafe.Add(a,_consts[27]))
m.T0[b0].(func(*base.Module,int32))(m,g)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
if ab!=0{g=ab
goto aB
}
goto J
aC:bT= *(*int32)(unsafe.Add(a,_consts[28]))
bU=m.T0[bT].(func(*base.Module,int32)int32)(m,g)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
bW=28166848
bX= *(*int32)(unsafe.Add(a,_consts[29]))
*(*int32)(unsafe.Add(a,_consts[29]))=bX-bU
bY=28166884
bZ= *(*int32)(unsafe.Add(a,_consts[30]))
*(*int32)(unsafe.Add(a,_consts[30]))=bZ-1
goto aD
K:u=ad
aE:v= *_i32(a,uint32(u)+8)
e= *_i32(a,uint32(v)+20)
if e!=0{goto aF
}
aG:Fn22975(m,l0,v)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
af= *_i32(a,uint32(u))
if af!=0{u=af
goto aE
}
b7= *_i32(a,uint32(l0)+396)
w=b7
goto L
aF:b2= *_i32(a,uint32(e)+28)
*_i32(a,uint32(e)+28)=b2|16384
b3= *_i32(a,uint32(l0)+528)
if b3==0{goto aH
}
aI:Fn22849(m,l0,e)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
aJ: *_i32(a,uint32(v)+20)=0
goto aG
aH:b4= *_i32(a,uint32(e)+24)
ae=b4-1
*_i32(a,uint32(e)+24)=ae
if ae!=0{goto aJ
}
goto aI
M:b8= *(*int32)(unsafe.Add(a,_consts[26]))
if b8!=0{goto aK
}
aL:cg= *(*int32)(unsafe.Add(a,_consts[27]))
m.T0[cg].(func(*base.Module,int32))(m,x)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
goto N
aK:b9= *(*int32)(unsafe.Add(a,_consts[28]))
ca=m.T0[b9].(func(*base.Module,int32)int32)(m,x)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
cc=28166848
cd= *(*int32)(unsafe.Add(a,_consts[29]))
*(*int32)(unsafe.Add(a,_consts[29]))=cd-ca
ce=28166884
cf= *(*int32)(unsafe.Add(a,_consts[30]))
*(*int32)(unsafe.Add(a,_consts[30]))=cf-1
goto aL
O:h=w
aM:ah= *_i32(a,uint32(h))
ci= *(*int32)(unsafe.Add(a,_consts[26]))
if ci!=0{goto aN
}
aO:cq= *(*int32)(unsafe.Add(a,_consts[27]))
m.T0[cq].(func(*base.Module,int32))(m,h)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
if ah!=0{h=ah
goto aM
}
goto P
aN:cj= *(*int32)(unsafe.Add(a,_consts[28]))
ck=m.T0[cj].(func(*base.Module,int32)int32)(m,h)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
cm=28166848
cn= *(*int32)(unsafe.Add(a,_consts[29]))
*(*int32)(unsafe.Add(a,_consts[29]))=cn-ck
co=28166884
cp= *(*int32)(unsafe.Add(a,_consts[30]))
*(*int32)(unsafe.Add(a,_consts[30]))=cp-1
goto aO
Q:Fn22921(m,l0,0)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
cu= *_i32(a,uint32(l0)+292)
aj=cu
goto R
g:cD= *_i32(a,uint32(l0)+528)
if cD!=0{goto aP
}
cF= *(*int32)(unsafe.Add(a,_consts[26]))
if cF!=0{goto aQ
}
aR:cN= *(*int32)(unsafe.Add(a,_consts[27]))
m.T0[cN].(func(*base.Module,int32))(m,d)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
goto b
S:cA= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(d))=cA
*_i32(a,uint32(l0)+344)=d
goto b
aP:Fn22852(m,l0,d)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
goto b
aQ:cG= *(*int32)(unsafe.Add(a,_consts[28]))
cH=m.T0[cG].(func(*base.Module,int32)int32)(m,d)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
cJ=28166848
cK= *(*int32)(unsafe.Add(a,_consts[29]))
*(*int32)(unsafe.Add(a,_consts[29]))=cK-cH
cL=28166884
cM= *(*int32)(unsafe.Add(a,_consts[30]))
*(*int32)(unsafe.Add(a,_consts[30]))=cM-1
goto aR
T:cP= *_i32(a,uint32(l0)+256)
m.T0[ak].(func(*base.Module,int32))(m,cP)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
goto U
V:cU= *(*int32)(unsafe.Add(a,_consts[28]))
cV=m.T0[cU].(func(*base.Module,int32)int32)(m,y)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
cX=28166848
cY= *(*int32)(unsafe.Add(a,_consts[29]))
*(*int32)(unsafe.Add(a,_consts[29]))=cY-cV
cZ=28166884
c0= *(*int32)(unsafe.Add(a,_consts[30]))
*(*int32)(unsafe.Add(a,_consts[30]))=c0-1
goto W
X:c4= *(*int32)(unsafe.Add(a,_consts[28]))
c5=m.T0[c4].(func(*base.Module,int32)int32)(m,l0)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
c7=28166848
c8= *(*int32)(unsafe.Add(a,_consts[29]))
*(*int32)(unsafe.Add(a,_consts[29]))=c8-c5
c9=28166884
da= *(*int32)(unsafe.Add(a,_consts[30]))
*(*int32)(unsafe.Add(a,_consts[30]))=da-1
goto Y
}
func Fn23049(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var V,aX,aY,aZ,b,W,X,v,a0,a1,a2,a3,Y,i,j,q int32
var Z,a4,a5,aa,ab,ac,ad,e,a6,a7,ae,a8,a9,af,F,o int32
var ba,bb,bc,ag,G,bd,H,be,bf,k,I,w,J,l,x,K int32
var y,L,bg,bh,bi,N,bj,ah,O,ai,bk,bl,aj,ak,al,am int32
var an,ao,ap,z,bm,bn,A,P,aq,bo,bp,ar,Q,as,at,au int32
var av,B,bq,br,aw,bs,bt,bu,f,g,n,bv,bw,ax,ay,bx int32
var R,az,aA,C,r,by,D,bz,bA,bB,bC,aB,bD,bE,S,aC int32
var bF,bG,bH,bI,bJ,bK,bL,d,bM,bN,aD,aE,bO,bP,s,bQ int32
var bR,bS,bT,bU,bV,bW,bX,bY,bZ,b0,b1,b2,b3,b4,b5,b6 int32
var b7,b8,b9,ca,cb,cc,cd,ce,aF,cf,cg,h,p,E,ch,ci int32
var cj,ck,cl,cm,c,cn,co,cp,cq,aG,cr,aH,cs,aI,aJ,t int32
var ct,aK,aL,aM,cu,aN,cv,cw,aO,cx,cy,cz,aP,T,aQ,aR int32
var cA,aS,cB,cC,cD,U,aT,u,cE int32
var aU,aV,aW,cF int64
_,_,_,_,_=a1,b1,b3,b7,cl
V=0
aX=m.G0
aY=m.G4
if aX-aY<65536{goto p
}
aZ=m.G0
b=aZ-80
m.G0=b
W=1
*_u8(a,uint32(l0)+181)=uint8(W)
X=0
*_i32(a,uint32(b)+68)=X
*_i32(a,uint32(b)+64)=9514977
*_i32(a,uint32(b)+60)=9426750
*_i32(a,uint32(b)+48)=8952291
*_i32(a,uint32(b)+32)=X
*_i32(a,uint32(b)+28)=l1
*_i32(a,uint32(b)+20)=l0
*_i64(a,uint32(b)+40)=0
*_i32(a,uint32(b)+36)=l3
*_i32(a,uint32(b)+24)=l2
if l1==W{goto q
}
v=8656933
r: *_i32(a,uint32(b)+56)=v
*_i32(a,uint32(b)+52)=v
a0= *_i32(a,uint32(l0)+24)
a1=Fn23263(m,b+20,l0,b+48,l0)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
a3= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=a3&(a0| -65)
Y= *_i32(a,uint32(b)+32)
if Y!=0{c=Y
goto b
}
i= *_i32(a,uint32(l0)+16)
j=i+l1<<4
q= *_i32(a,uint32(j)+4)
if q==0{goto s
}
aa= *_i32(a,uint32(q)+4)
ab= *_i32(a,uint32(q))
*_i32(a,uint32(aa)+4)=ab
ac=int32(*_u8(a,uint32(q)+8))
if ac==0{goto t
}
af=ab
F=aa
u: *_i32(a,uint32(F)+4)=af
o= *_i32(a,uint32(j)+12)
ba=int32(*_u8(a,uint32(l0)+35))
if ba&2==0{goto v
}
*_i32(a,uint32(o))=0
f=o
g=V
n=V
e:bv=int32(*_u8(a,uint32(l0)+84))
*_u8(a,uint32(f)+77)=uint8(bv)
bw= *_i32(a,uint32(f)+80)
if bw==0{goto w
}
S=f
x: *_u8(a,uint32(S)+76)=uint8(n)
aC=n&255
if aC==0{goto y
}
if uint32(aC)<5{goto i
}
Fn23309(m,l2,l0,8526288)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
h=1
p=i
d:if ac!=0{c=h
goto b
}
E= *_i32(a,uint32(p+l1<<4)+4)
ch= *_i32(a,uint32(E)+4)
ci= *_i32(a,uint32(E))
*_i32(a,uint32(ch)+4)=ci
cj=Fn22948(m,E,0)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
if cj!=0{c=h
goto b
}
cl=Fn22947(m,E,0)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
c=h
b:switch c{case 0:u=c
goto f
case 1,2,3,4,5,6:goto c
case 7:goto z
default:}
if c!=3082{goto c
}
z:cn=int32(*_u8(a,uint32(l0)+87))
if cn!=0{goto c
}
co=int32(*_u8(a,uint32(l0)+88))
if co!=0{goto c
}
cp=1
*_u8(a,uint32(l0)+87)=uint8(cp)
cq= *_i32(a,uint32(l0)+200)
if 0<cq{goto A
}
B:aG=0
*_u16(a,uint32(l0)+308)=uint16(aG)
cr= *_i32(a,uint32(l0)+304)
*_i32(a,uint32(l0)+304)=cr+1
aH= *_i32(a,uint32(l0)+268)
if aH==aG{goto c
}
Fn22913(m,aH,8402340,0)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
aI= *_i32(a,uint32(l0)+268)
*_i32(a,uint32(aI)+12)=7
aJ= *_i32(a,uint32(aI)+168)
if aJ==0{goto c
}
t=aJ
C: *_i32(a,uint32(t)+12)=7
ct= *_i32(a,uint32(t)+40)
*_i32(a,uint32(t)+40)=ct+1
aK= *_i32(a,uint32(t)+168)
if aK!=0{t=aK
goto C
}
c:if 0<=l1{goto D
}
E:cz= *_i32(a,uint32(l0)+56)
if cz!=0{u=c
goto f
}
aP= *_i32(a,uint32(l0)+20)
if aP<=0{u=c
goto f
}
T=12
aQ=0
aR=aP
F:cA= *_i32(a,uint32(l0)+16)
aS= *_i32(a,uint32(cA+T))
cB=int32(*_u8(a,uint32(aS)+78))
if cB&8!=0{goto G
}
U=aR
H:aT=aQ+1
if aT<U{T=T+16
aQ=aT
aR=U
goto F
}
u=c
f:cE=0
*_u8(a,uint32(l0)+181)=uint8(cE)
m.G0=b+80
return u
p:base.Wasm_trap_unreachable()
for{}
q:v=8656914
goto r
a:return 0
s:Z= *_i32(a,uint32(i)+28)
a4=int32(*_u16(a,uint32(Z)+78))
a5=a4|1
*_u16(a,uint32(Z)+78)=uint16(a5)
u=0
goto f
v:bf= *_i32(a,uint32(F)+12)
k= *_i32(a,uint32(bf)+56)
I= *_i32(a,uint32(k+48))
w=16
J= -16711936
l=8
x=int32(uint32((I^base.I32_rotr(I,w))&J)>>(uint(l)%32))^base.I32_rotr(I,l)
K= *_i32(a,uint32(k+44))
y=int32(uint32((K^base.I32_rotr(K,w))&J)>>(uint(l)%32))^base.I32_rotr(K,l)
L=int32(*_u8(a,uint32(k+59)))
bg=int32(*_u8(a,uint32(k+58)))
bh=int32(*_u8(a,uint32(k+57)))
bi=int32(*_u8(a,uint32(k+56)))
N= *_i32(a,uint32(k+40))
*_i32(a,uint32(o))=int32(uint32((N^base.I32_rotr(N,w))&J)>>(uint(l)%32))^base.I32_rotr(N,l)
if L|(bh<<(uint(w)%32)|bi<<24|bg<<(uint(l)%32))==0{f=o
g=x
n=y
goto e
}
if l1!=0{goto j
}
bj=int32(*_u8(a,uint32(l0)+24))
if bj&64!=0{goto j
}
ah=L&3
if ah!=0{goto I
}
O=1
J: *_u8(a,uint32(l0)+84)=uint8(O)
ai= *_i32(a,uint32(l0)+444)
if ai!=0{goto K
}
ak=l0+436
al=l0+440
L:am=28167332
an= *_i32(a,uint32(ak))
if an==0{Q=am
goto h
}
ao=al
ap=an
M:z= *_i32(a,uint32(ao))
bm= *_i32(a,uint32(z)+16)
if bm!= -1458796171{goto k
}
bn= *_i32(a,uint32(z)+12)
A=0
N:P=int32(*_u8(a,uint32(A+bn)))
aq=int32(*_u8(a,uint32(A)+uint32(_consts[31])))
if P==aq{goto O
}
bo=int32(*_u8(a,uint32(P)+uint32(_consts[32])))
bp=int32(*_u8(a,uint32(aq)+uint32(_consts[32])))
if bo!=bp{goto k
}
P:A=A+1
goto N
Q:ag=8646069
G=e&255
if 28<uint32(G){H=ag
goto l
}
if int32(1)<<(uint(G)%32)&21037060!=0{H=ag
goto l
}
bd= *_i32(a,uint32(G<<2)+uint32(_consts[33]))
H=bd
l:Fn23309(m,l2,l0,H)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
c=e
goto b
R:Fn23309(m,l2,l0,8953956)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
c=e
goto b
S:Fn23309(m,l2,l0,8953370)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
c=e
goto b
t:ad=0
e=Fn22934(m,q,ad,ad)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
switch e-100{case 0:goto S
case 1:goto R
default:}
if e==516{goto T
}
if e!=0{goto Q
}
ae= *_i32(a,uint32(j)+4)
a8= *_i32(a,uint32(ae))
a9= *_i32(a,uint32(ae)+4)
af=a8
F=a9
goto u
T:Fn23309(m,l2,l0,9269090)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
c=e
goto b
j:bt=int32(*_u8(a,uint32(l0)+84))
if bt==L&3{f=o
g=x
n=y
goto e
}
Fn23309(m,l2,l0,8907438)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
h=1
p=i
goto d
I:O=ah
goto J
K:bk= *_i32(a,uint32(l0)+432)
bl=base.I32_rem_u_s(int32(-1458796171),bk)
aj=ai+bl<<3
ak=aj
al=aj+4
goto L
h:as= *_i32(a,uint32(Q)+8)
at=20
if as!=0{goto U
}
au=0
V: *_i32(a,uint32(l0)+8)=au
av= *_i32(a,uint32(l0)+4)
if av==0{f=o
g=x
n=y
goto e
}
B=av
W:bq=int32(*_u16(a,uint32(B)+152))
br=bq&65532|2
*_u16(a,uint32(B)+152)=uint16(br)
aw= *_i32(a,uint32(B)+8)
if aw!=0{B=aw
goto W
}
bs= *_i32(a,uint32(j)+12)
f=bs
g=x
n=y
goto e
X:Q=am
goto h
k:ar=ap-1
if ar!=0{ao=z
ap=ar
goto M
}
goto X
O:if P!=0{goto P
}
Q=z
goto h
U:au=as+O*at-at
goto V
w:ax= *_i32(a,uint32(j)+4)
ay= *_i32(a,uint32(ax)+4)
bx= *_i32(a,uint32(ax))
*_i32(a,uint32(ay)+4)=bx
R=0
az=R-g
if base.B2i32(az<R)^base.B2i32(R<g)!=0{goto Y
}
aA=az
Z:if g<0{goto aa
}
C=g
ab:if C!=0{goto ac
}
r= -2000
ad: *_i32(a,uint32(f)+80)=r
by= *_i32(a,uint32(ay))
D= *_i32(a,uint32(by)+228)
*_i32(a,uint32(D)+24)=r
bz= *(*int32)(unsafe.Add(a,_consts[34]))
bA= *_i32(a,uint32(D)+52)
if r<0{goto ae
}
aB=C
af:m.T0[bz].(func(*base.Module,int32,int32))(m,bA,aB)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
bE= *_i32(a,uint32(j)+12)
S=bE
goto x
Y:aA=2147483647
goto Z
aa:C=aA
goto ab
ac:r=C
goto ad
ae:aU=1000000000
bB= *_i32(a,uint32(D)+36)
bC= *_i32(a,uint32(D)+32)
aV=base.I64_div_s(0-base.I64_extend_i32_s(r)<<10,base.I64_extend_i32_s(bB+bC))
if aU<=aV{goto ag
}
aW=aV
ah:aB=base.I32_wrap_i64(aW)
goto af
ag:aW=aU
goto ah
i:if l1!=0{goto m
}
if n<4{goto m
}
cF= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(l0)+32)=cF& -3
m:bH= *_i32(a,uint32(j)+4)
bI= *_i32(a,uint32(bH)+4)
bJ= *_i32(a,uint32(bI)+48)
*_i32(a,uint32(b)+44)=bJ
bK= *_i32(a,uint32(l0)+16)
bL= *_i32(a,uint32(bK+l1<<4))
*_i32(a,uint32(b)+4)=v
*_i32(a,uint32(b))=bL
d=Fn23042(m,l0,9016570,b)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
bN= *_i32(a,uint32(l0)+364)
aD=0
*_i32(a,uint32(l0)+364)=aD
aE=Fn22904(m,l0,d,15570,b+20,aD)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
*_i32(a,uint32(l0)+364)=bN
bP= *_i32(a,uint32(b)+32)
if aE!=0{goto ai
}
s=bP
aj:if d==0{goto g
}
bQ= *_i32(a,uint32(l0)+356)
if uint32(bQ)<=uint32(d){goto n
}
bR= *_i32(a,uint32(l0)+348)
if uint32(bR)<=uint32(d){goto ak
}
bT= *_i32(a,uint32(l0)+352)
if uint32(d)<uint32(bT){goto n
}
bU= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(d))=bU
*_i32(a,uint32(l0)+336)=d
g:if s==0{goto al
}
ca=int32(*_u8(a,uint32(l0)+87))
if ca==0{goto am
}
an:Fn22940(m,l0)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
cc= *_i32(a,uint32(l0)+16)
h=7
p=cc
goto d
y:bF=1
*_u8(a,uint32(S)+76)=uint8(bF)
goto i
ai:s=aE
goto aj
n:bV= *_i32(a,uint32(l0)+528)
if bV!=0{goto ao
}
bX= *(*int32)(unsafe.Add(a,_consts[26]))
if bX!=0{goto ap
}
aq:b5= *(*int32)(unsafe.Add(a,_consts[27]))
m.T0[b5].(func(*base.Module,int32))(m,d)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
goto g
ak:bS= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(d))=bS
*_i32(a,uint32(l0)+344)=d
goto g
ao:Fn22852(m,l0,d)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
goto g
ap:bY= *(*int32)(unsafe.Add(a,_consts[28]))
bZ=m.T0[bY].(func(*base.Module,int32)int32)(m,d)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
b1=28166848
b2= *(*int32)(unsafe.Add(a,_consts[29]))
*(*int32)(unsafe.Add(a,_consts[29]))=b2-bZ
b3=28166884
b4= *(*int32)(unsafe.Add(a,_consts[30]))
*(*int32)(unsafe.Add(a,_consts[30]))=b4-1
goto aq
o:ce= *_i32(a,uint32(l0)+16)
aF= *_i32(a,uint32(ce+l1<<4)+12)
cf=int32(*_u16(a,uint32(aF)+78))
cg=cf|1
*_u16(a,uint32(aF)+78)=uint16(cg)
h=0
p=i
goto d
am:cd=int32(*_u8(a,uint32(l0)+35))
if cd&8==0{h=s
p=i
goto d
}
if s==7{h=s
p=i
goto d
}
goto o
al:b7=Fn23262(m,l0,l1)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
b9=int32(*_u8(a,uint32(l0)+87))
if b9!=0{goto an
}
goto o
A: *_i32(a,uint32(l0)+296)=1
goto B
D:aL= *_i32(a,uint32(l0)+16)
aM= *_i32(a,uint32(aL+l1<<4)+12)
cu=int32(*_u16(a,uint32(aM)+78))
aN=8
cv=cu|aN
*_u16(a,uint32(aM)+78)=uint16(cv)
cw= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=cw& -17
aO= *_i32(a,uint32(aL)+28)
cx=int32(*_u16(a,uint32(aO)+78))
cy=cx|aN
*_u16(a,uint32(aO)+78)=uint16(cy)
goto E
G:Fn22949(m,aS)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
cD= *_i32(a,uint32(l0)+20)
U=cD
goto H
}
func Fn23268(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aM,aN,aO,b,s,D,aP,t,O,aQ,P,Q,R,aR,aS,aT int32
var d,aU,aV,e,aW,S,E,F,T,aX,aY,aZ,U,V,a0,W int32
var a1,a2,a3,X,a4,a5,l,u,a6,a7,Y,G,a8,a9,Z,aa int32
var ab,ba,bb,bc,h,bd,be,ac,bf,bg,n,v,bh,bi,ad,H int32
var bj,bk,ae,af,bl,bm,bn,bo,bp,ag,bq,ah,br,bs,ai,bt int32
var bu,I,aj,ak,al,bv,c,am,an,J,ao,ap,o,bw,bx,by int32
var aq,bz,bA,i,w,bB,bC,ar,bD,bE,bF,as,K,bG,bH,bI int32
var bJ,bK,bL,bM,p,at,bN,bO,bP,au,bQ,f,bR,av,aw,bS int32
var L,bT,bU,bV,bW,bX,bY,bZ,b0,b1,b2,b3,b4,b5,b6,b7 int32
var b8,b9,ca,cb,cc,cd,ce,cf,cg,ch,q,x,j,N,ci,ax int32
var cj,ck,ay,cl,cm,y,cn,co,cp,cq,cr,az,cs,aA,ct,z int32
var cu,cv,cw,aB,aC,cx,cy,cz,cA,A,aD,cB,aE,cC,cD,cE int32
var cF,cG,aF,cH,B,aG,cI,cJ,r,cK,C,cL,cM,cN,aH,cO int32
var aI,cP,aJ,cQ,g,cR,k int32
var cS,aK,aL int64
_,_,_,_=b0,b2,cc,ce
aM=m.G0
aN=m.G4
if aM-aN<65536{goto l
}
aO=m.G0
b=aO-96
m.G0=b
s=15613
D= *_i32(a,uint32(l1))
aP=int32(*_u16(a,uint32(D)+8))
if 13<uint32(aP){d=s
goto e
}
t= *_i32(a,uint32(l1)+4)
O=int32(*_u16(a,uint32(t)+16))
aQ= *_i32(a,uint32(D)+16)
P=int32(*_u8(a,uint32(aQ)))
if P==0{goto m
}
if P&2!=0{d=s
goto e
}
Q=1
R=255
n: *_u8(a,uint32(l1)+25)=uint8(R)
*_u8(a,uint32(l1)+24)=uint8(Q)
if O&4!=0{goto o
}
if O&57!=0{d=s
goto e
}
aR= *_i32(a,uint32(D)+20)
if aR!=0{d=s
goto e
}
aS= *_i32(a,uint32(t)+8)
*_i32(a,uint32(l1)+8)=aS
aT= *_i32(a,uint32(t)+12)
*_i32(a,uint32(l1)+16)=aT
d=15615
e:aU=0
*_u8(a,uint32(l1)+23)=uint8(aU)
aV=int32(*_u8(a,uint32(l0)))
if aV!=0{goto g
}
e= *_i32(a,uint32(l0)+116)
aW=int32(*_u8(a,uint32(e)+8))
if aW==0{goto g
}
S=int32(*_i8(a,uint32(l0)+68))
if 0<S{goto p
}
q:V=int32(*_u16(a,uint32(l0)+70))
a0=int32(*_u16(a,uint32(e)+24))
if V!=a0-1{goto c
}
W=1
a1= *_i32(a,uint32(e)+68)
a2=int32(*_u16(a,uint32(e)+26))
a3= *_i32(a,uint32(e)+64)
X=a3+V<<(uint(W)%32)
a4=int32(*_u8(a,uint32(X)))
a5=int32(*_u8(a,uint32(X)+1))
l=a1+a2&(a4<<8|a5)
u=int32(*_u8(a,uint32(l)))
a6=int32(*_u8(a,uint32(e)+11))
if uint32(u)<=uint32(a6){goto r
}
Y=int32(*_i8(a,uint32(l)+1))
if Y<0{goto c
}
G=u<<7&16256|Y
a8=int32(*_u16(a,uint32(e)+14))
if uint32(a8)<uint32(G){goto c
}
a9= *_i32(a,uint32(e)+60)
if uint32(a9)<=uint32(G+l){goto c
}
Z=G
aa=2
s:ab=m.T0[d].(func(*base.Module,int32,int32,int32)int32)(m,Z,l+aa,l1)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if 0<ab{goto c
}
bb=int32(*_u8(a,uint32(l1)+23))
if bb!=0{goto c
}
*_i32(a,uint32(l2))=ab
k=0
f:m.G0=b+96
return k
l:base.Wasm_trap_unreachable()
for{}
m:Q=255
R=1
goto n
o:cS= *_i64(a,uint32(t))
*_i64(a,uint32(l1)+8)=cS
d=15614
goto e
i:aj=l0+120
ak=l0+32
al=l0+116
bv=int32(*_u16(a,uint32(I)+24))
c=I
am=bv
t:an=am&65535-1
J=an
ao=an
ap=0
u:o=J>>1
bw= *_i32(a,uint32(c)+68)
bx=int32(*_u16(a,uint32(c)+26))
by= *_i32(a,uint32(c)+64)
aq=by+J&-2
bz=int32(*_u8(a,uint32(aq)))
bA=int32(*_u8(a,uint32(aq)+1))
i=bw+bx&(bz<<8|bA)
w=int32(*_u8(a,uint32(i)))
bB=int32(*_u8(a,uint32(c)+11))
if uint32(w)<=uint32(bB){goto v
}
as=int32(*_i8(a,uint32(i)+1))
if as<0{goto h
}
K=w<<7&16256|as
bG=int32(*_u16(a,uint32(c)+14))
if uint32(bG)<uint32(K){goto h
}
bH= *_i32(a,uint32(c)+60)
if uint32(bH)<=uint32(i+K){goto h
}
bI=m.T0[d].(func(*base.Module,int32,int32,int32)int32)(m,K,i+2,l1)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
q=bI
j:if q<0{goto w
}
if q==0{goto x
}
x=o-1
j=ap
y:if x<j{goto z
}
J=x+j
ao=x
ap=j
goto u
g:ai=Fn23274(m,l0)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
switch ai{case 0:goto A
default:k=ai
goto f
case 16:goto B
}
p:E=l0+120
F=l0+72
T=S
C:aX=int32(*_u16(a,uint32(F)))
aY= *_i32(a,uint32(E))
aZ=int32(*_u16(a,uint32(aY)+24))
if uint32(aX)<uint32(aZ){goto g
}
U=T-1
if U!=0{E=E+4
F=F+2
T=U
goto C
}
goto q
c:bc=int32(*_i8(a,uint32(l0)+68))
if bc<=0{goto d
}
h= *_i32(a,uint32(l0)+116)
bd= *_i32(a,uint32(h)+68)
be=int32(*_u16(a,uint32(h)+26))
ac= *_i32(a,uint32(h)+64)
bf=int32(*_u8(a,uint32(ac)))
bg=int32(*_u8(a,uint32(ac)+1))
n=bd+be&(bf<<8|bg)
v=int32(*_u8(a,uint32(n)))
bh=int32(*_u8(a,uint32(h)+11))
if uint32(v)<=uint32(bh){goto D
}
ad=int32(*_i8(a,uint32(n)+1))
if ad<0{goto d
}
H=v<<7&16256|ad
bj=int32(*_u16(a,uint32(h)+14))
if uint32(bj)<uint32(H){goto d
}
bk= *_i32(a,uint32(h)+60)
if uint32(bk)<=uint32(H+n){goto d
}
ae=H
af=2
E:bl=m.T0[d].(func(*base.Module,int32,int32,int32)int32)(m,ae,af+n,l1)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if 0<bl{goto d
}
bn=int32(*_u8(a,uint32(l1)+23))
if bn!=0{goto d
}
bo=int32(*_u8(a,uint32(l0)+1))
bp=bo&243
*_u8(a,uint32(l0)+1)=uint8(bp)
ag= *_i32(a,uint32(l0)+116)
bq=int32(*_u8(a,uint32(ag)))
if bq!=0{I=ag
goto i
}
*_i32(a,uint32(b)+88)=9116851
*_i32(a,uint32(b)+84)=79315
*_i32(a,uint32(b)+80)=8713303
ah=11
Fn22847(m,ah,9158234,b+80)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
k=ah
goto f
r:a7= *_i32(a,uint32(e)+60)
if uint32(u+l)<uint32(a7){Z=u
aa=W
goto s
}
goto c
a:return 0
d:bs=0
*_u8(a,uint32(l1)+23)=uint8(bs)
goto g
D:bi= *_i32(a,uint32(h)+60)
if uint32(bi)<=uint32(v+n){goto d
}
ae=v
af=1
goto E
A:bu= *_i32(a,uint32(l0)+116)
I=bu
goto i
B: *_i32(a,uint32(l2))= -1
k=0
goto f
b:cR=0
*_u16(a,uint32(l0)+50)=uint16(cR)
k=g
goto f
k:cP=int32(*_u8(a,uint32(l0)+68))
aJ=cP-1
*_u8(a,uint32(l0)+68)=uint8(aJ)
cQ= *_i32(a,uint32(aj+base.I32_extend8_s(aJ)<<2))
*_i32(a,uint32(l0)+116)=cQ
g=aI
goto b
F:r= *_i32(a,uint32(B)+72)
cK=int32(*_u8(a,uint32(r)+28))
if cK&32!=0{goto G
}
Fn22906(m,r)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
H: *_i32(a,uint32(b)+40)=9116851
*_i32(a,uint32(b)+36)=79479
*_i32(a,uint32(b)+32)=8713303
aH=11
Fn22847(m,aH,9158234,b+32)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
aI=aH
goto k
z:ck=int32(*_u8(a,uint32(c)+8))
if ck!=0{goto I
}
ay= *_i32(a,uint32(c)+56)
cl=int32(*_u16(a,uint32(c)+24))
if cl<=j{goto J
}
cq=int32(*_u16(a,uint32(c)+26))
cr= *_i32(a,uint32(c)+64)
az=cr+j<<1
cs=int32(*_u8(a,uint32(az)))
aA=8
ct=int32(*_u8(a,uint32(az)+1))
z=ay+cq&(cs<<(uint(aA)%32)|ct)
cu=int32(*_u8(a,uint32(z)+1))
cv=int32(*_u8(a,uint32(z)))
cw=int32(*_u8(a,uint32(z)+2))
aB=cu<<16|cv<<24|cw<<(uint(aA)%32)
aC=z+3
K:cx=int32(*_u8(a,uint32(aC)))
cy=0
*_u16(a,uint32(l0)+50)=uint16(cy)
cz=int32(*_u8(a,uint32(l0)+1))
cA=cz&249
*_u8(a,uint32(l0)+1)=uint8(cA)
A=int32(*_i8(a,uint32(l0)+68))
if 19<=A{goto L
}
aE=1
*_u16(a,uint32(l0+72+A<<(uint(aE)%32)))=uint16(j)
cC=A+aE
*_u8(a,uint32(l0)+68)=uint8(cC)
cD= *_i32(a,uint32(l0)+116)
*_i32(a,uint32(aj+A<<2))=cD
cE=0
*_u16(a,uint32(l0)+70)=uint16(cE)
cF= *_i32(a,uint32(l0)+20)
cG=int32(*_u8(a,uint32(l0)+2))
aF=Fn23297(m,cF,aB|cx,al,cG)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
if aF!=0{aI=aF
goto k
}
B= *_i32(a,uint32(al))
aG=int32(*_u16(a,uint32(B)+24))
if aG!=0{goto M
}
N:goto F
x: *_u16(a,uint32(l0)+70)=uint16(o)
N=0
*_i32(a,uint32(l2))=N
ci=int32(*_u8(a,uint32(l1)+23))
if ci==N{g=N
goto b
}
*_i32(a,uint32(b)+56)=9116851
*_i32(a,uint32(b)+52)=79437
*_i32(a,uint32(b)+48)=8713303
ax=11
Fn22847(m,ax,9158234,b+48)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
g=ax
goto b
v:bC= *_i32(a,uint32(c)+60)
if uint32(bC)<=uint32(i+w){goto O
}
bE=m.T0[d].(func(*base.Module,int32,int32,int32)int32)(m,w,i+1,l1)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
q=bE
goto j
O: *_i32(a,uint32(b)+72)=9116851
*_i32(a,uint32(b)+68)=79374
*_i32(a,uint32(b)+64)=8713303
ar=11
Fn22847(m,ar,9158234,b- -64)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
g=ar
goto b
h:bK=int32(*_u8(a,uint32(c)+10))
bL= *_i32(a,uint32(c)+80)
m.T0[bL].(func(*base.Module,int32,int32,int32))(m,c,i-bK,ak)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
aK= *_i64(a,uint32(ak))
p=base.I32_wrap_i64(aK)
if 2<=p{goto P
}
Q: *_i32(a,uint32(b)+8)=9116851
*_i32(a,uint32(b)+4)=79405
*_i32(a,uint32(b))=8713303
au=11
Fn22847(m,au,9158234,b)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
g=au
goto b
R:f=Fn22859(m,aK&2147483647+18)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
if f==0{goto S
}
*_u16(a,uint32(l0)+70)=uint16(o)
av=0
aw=Fn23065(m,l0,av,p,f,av)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
L=p+f
bT=0
*_u16(a,uint32(L)+16)=uint16(bT)
aL=0
*_i64(a,uint32(L)+8)=aL
*_i64(a,uint32(L))=aL
bU=int32(*_u8(a,uint32(l0)+1))
bV=bU&251
*_u8(a,uint32(l0)+1)=uint8(bV)
if aw!=0{goto T
}
b6=Fn23267(m,p,f,l1,0)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
b8= *(*int32)(unsafe.Add(a,_consts[26]))
if b8!=0{goto U
}
V:cg= *(*int32)(unsafe.Add(a,_consts[27]))
m.T0[cg].(func(*base.Module,int32))(m,f)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
q=b6
goto j
P:at= *_i32(a,uint32(l0)+20)
bN= *_i32(a,uint32(at)+40)
bO=base.I32_div_u_s(p,bN)
bP= *_i32(a,uint32(at)+48)
if uint32(bO)<=uint32(bP){goto R
}
goto Q
S:g=7
goto b
T:bW= *(*int32)(unsafe.Add(a,_consts[26]))
if bW!=0{goto W
}
X:b4= *(*int32)(unsafe.Add(a,_consts[27]))
m.T0[b4].(func(*base.Module,int32))(m,f)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
g=aw
goto b
W:bX= *(*int32)(unsafe.Add(a,_consts[28]))
bY=m.T0[bX].(func(*base.Module,int32)int32)(m,f)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
b0=28166848
b1= *(*int32)(unsafe.Add(a,_consts[29]))
*(*int32)(unsafe.Add(a,_consts[29]))=b1-bY
b2=28166884
b3= *(*int32)(unsafe.Add(a,_consts[30]))
*(*int32)(unsafe.Add(a,_consts[30]))=b3-1
goto X
U:b9= *(*int32)(unsafe.Add(a,_consts[28]))
ca=m.T0[b9].(func(*base.Module,int32)int32)(m,f)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
cc=28166848
cd= *(*int32)(unsafe.Add(a,_consts[29]))
*(*int32)(unsafe.Add(a,_consts[29]))=cd-ca
ce=28166884
cf= *(*int32)(unsafe.Add(a,_consts[30]))
*(*int32)(unsafe.Add(a,_consts[30]))=cf-1
goto V
w:x=ao
j=o+1
goto y
I: *_i32(a,uint32(l2))=q
*_u16(a,uint32(l0)+70)=uint16(o)
g=0
goto b
J:cm=int32(*_u8(a,uint32(c)+9))
y=ay+cm
cn=int32(*_u8(a,uint32(y)+9))
co=int32(*_u8(a,uint32(y)+8))
cp=int32(*_u8(a,uint32(y)+10))
aB=cn<<16|co<<24|cp<<8
aC=y+11
goto K
L: *_i32(a,uint32(b)+24)=9116851
*_i32(a,uint32(b)+20)=79468
*_i32(a,uint32(b)+16)=8713303
aD=11
Fn22847(m,aD,9158234,b+16)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
k=aD
goto f
M:cI=int32(*_u8(a,uint32(B)+1))
cJ=int32(*_u8(a,uint32(l0)+69))
if cI==cJ{c=B
am=aG
goto t
}
goto N
G:C= *_i32(a,uint32(r)+20)
cL= *_i32(a,uint32(C)+144)
*_i32(a,uint32(C)+144)=r
*_i32(a,uint32(r)+16)=cL
cM= *_i32(a,uint32(C)+128)
*_i32(a,uint32(C)+128)=cM-1
goto H
}
func Fn25074(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var x,cm,cn,co,b,cp,h,cq,i,cr,az,aA,e,aB,aC,aD int32
var cs,aE,aF,aG,ct,cu,G,aH,aI,cv,H,I,aJ,cw,aK,J int32
var K,aL,aM,cx,cy,cz,cA,aN,cB,cC,cD,cE,cF,aO,cG,cH int32
var cI,cJ,aP,cK,cL,aQ,aR,aS,cM,aT,aU,aV,cN,cO,L,aW int32
var aX,cP,N,O,aY,cQ,aZ,P,Q,a0,cR,cS,cT,a1,r,cU int32
var a2,a3,R,S,a4,a5,a6,a7,y,T,a8,a9,U,V,ba,bb int32
var bc,bd,z,s,A,be,bf,cV,cW,cX,cY,bg,cZ,c0,c1,c2 int32
var c3,t,c,W,u,bh,bi,c4,bj,bk,bl,c5,c6,X,bm,bn int32
var c7,Y,Z,bo,c8,bp,aa,B,c9,da,bq,db,ab,dc,dd,ac int32
var br,bs,ad,ae,bt,bu,bv,bw,C,af,bx,by,ag,ah,bz,bA int32
var bB,bC,D,ai,bD,aj,bE,de,df,dg,dh,bF,di,dj,dk,dl int32
var dm,ak,bG,al,am,bH,d,E,o,dn,do,an,dp,dq,dr,ao int32
var bI,ds,bJ,bK,F,dt,du,bL,dv,bM,bN,bO,dw,bP,dx,bQ int32
var dy,dz,ap,aq,bR,dA,dB,ar,p,bS,as,at,bT,bU,au,av int32
var bV,bW,bX,bY,v,bZ,aw,b0,dC,dD,dE,dF,w,b1,dG,b2 int32
var b3,b4,b5,b6,dH,dI,g,j,k,l,dJ,dK,dL,dM,dN,dO int32
var b7,dP,b8,dQ,dR,dS,dT,dU,b9,dV,dW,ax,dX,ca,cb,dY int32
var dZ,d0,cc,cd,ce,d1,d2,d3,cf,f,ay,d4,cg,d5,d6,d7 int32
var d8,d9,ea,eb,ec,ed,ch,ee,ef,eg,eh,ei,ej,ci,ek,el int32
var em,en,eo,n int32
var q,cj,ck,ep,eq,cl int64
_=dq
x=0
cm=m.G0
cn=m.G4
if cm-cn<65536{goto D
}
co=m.G0
b=co-208
m.G0=b
cp= *_i32(a,uint32(l0)+16)
h=Fn25192(m,cp,8746156)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
i=Fn24524(m,l0,8398560)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
az=0
*_u8(a,uint32(l1))=uint8(az)
aA=2
if h==az{n=aA
goto c
}
if i==0{n=aA
goto c
}
e=l0+804
aB=28
aC=0
aD= *_i32(a,uint32(e))
cs=int32(*_u8(a,uint32(e)+62))
aE=int32(*_u8(a,uint32(cs)+uint32(_consts[35])))
aF=aE&aB
aG= *_i32(a,uint32(aD+aF<<2))
if aG==aC{goto E
}
ct= *_i32(a,uint32(e)+4)
cu= *_i32(a,uint32(e)+8)
G=aF
aH=aG
aI=aC
F:cv=int32(*_u8(a,uint32(G+ct)))
if cv==aB{J=aH
goto r
}
H=0
I=(G+1)&aE
aJ= *_i32(a,uint32(aD+I<<2))
if aJ==H{J=H
goto r
}
cw=int32(*_u8(a,uint32(I+cu)))
aK=aI+1
if uint32(aK&255)<=uint32(cw){G=I
aH=aJ
aI=aK
goto F
}
J=H
r:K=J
G:if K!=0{goto H
}
I: *_i64(a,uint32(l0)+120)= -1
q=0
*_i64(a,uint32(l0)+1128)=q
*_i64(a,uint32(l0)+1240)=q
*_i64(a,uint32(l0)+1136)=q
*_i64(a,uint32(l0)+1232)=q
*_i32(a,uint32(l0)+1560)=0
*_i64(a,uint32(l0)+1584)=q
*_i64(a,uint32(l0)+1336)=q
*_i64(a,uint32(l0)+1592)=q
cy=int32(*_u8(a,uint32(l0)+1564))
cz=cy&249
*_u8(a,uint32(l0)+1564)=uint8(cz)
cA=int32(*_u8(a,uint32(l0)+1075))
if cA&64==0{goto e
}
aN= *_i32(a,uint32(l0)+2064)
if aN!=0{goto J
}
cD= *(*int32)(unsafe.Add(a,_consts[36]))
if cD<=0{goto e
}
K:Fn24499(m,l0,8471726,0)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
e:cF=int32(*_u8(a,uint32(l0)+279))
if cF&1!=0{goto L
}
M:aO=0
*_u8(a,uint32(l1))=uint8(aO)
*_i64(a,uint32(i)+12)=8589934592
cG= *_i32(a,uint32(l0)+1020)
*_i32(a,uint32(i)+8)=cG
cH=int32(*_u8(a,uint32(i)+20))
cI=cH&252|2
*_u8(a,uint32(i)+20)=uint8(cI)
cJ=int32(*_u8(a,uint32(l0)+2166))
if cJ&1==aO{goto N
}
O:cL= *_i32(a,uint32(l0)+1020)
if cL==0{goto g
}
aQ=59
aR=0
aS= *_i32(a,uint32(e))
cM=int32(*_u8(a,uint32(e)+62))
aT=int32(*_u8(a,uint32(cM)+uint32(_consts[35])))
aU=aT&aQ
aV= *_i32(a,uint32(aS+aU<<2))
if aV==aR{goto P
}
cN= *_i32(a,uint32(e)+4)
cO= *_i32(a,uint32(e)+8)
L=aU
aW=aV
aX=aR
Q:cP=int32(*_u8(a,uint32(L+cN)))
if cP==aQ{P=aW
goto s
}
N=0
O=(L+1)&aT
aY= *_i32(a,uint32(aS+O<<2))
if aY==N{P=N
goto s
}
cQ=int32(*_u8(a,uint32(O+cO)))
aZ=aX+1
if uint32(aZ&255)<=uint32(cQ){L=O
aW=aY
aX=aZ
goto Q
}
P=N
s:Q=P
R:if Q!=0{goto S
}
c1= *(*int32)(unsafe.Add(a,_consts[37]))
c2=m.T0[c1].(func(*base.Module,int32)int32)(m,9357793)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
t=x
c=c2
T:W=27
if c==0{goto U
}
u=0
bh=60
bi= *_i32(a,uint32(e))
c4=int32(*_u8(a,uint32(e)+62))
bj=int32(*_u8(a,uint32(c4)+uint32(_consts[35])))
bk=bj&bh
bl= *_i32(a,uint32(bi+bk<<2))
if bl==u{goto V
}
c5= *_i32(a,uint32(e)+4)
c6= *_i32(a,uint32(e)+8)
X=bk
bm=bl
bn=u
W:c7=int32(*_u8(a,uint32(X+c5)))
if c7==bh{aa=bm
goto t
}
Y=0
Z=(X+1)&bj
bo= *_i32(a,uint32(bi+Z<<2))
if bo==Y{aa=Y
goto t
}
c8=int32(*_u8(a,uint32(Z+c6)))
bp=bn+1
if uint32(bp&255)<=uint32(c8){X=Z
bm=bo
bn=bp
goto W
}
aa=Y
t:B=aa
X:if B==0{d=u
E=t
goto h
}
c9=int32(*_u16(a,uint32(h)+104))
if c9==0{d=u
E=t
goto h
}
da=int32(*_u8(a,uint32(B)))
if da!=0{goto Y
}
dk= *(*int32)(unsafe.Add(a,_consts[37]))
dl=m.T0[dk].(func(*base.Module,int32)int32)(m,9357793)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
ak=dl
bG=t
Z:if ak!=0{d=ak
E=bG
goto h
}
al=W
am=c
u:bH=0
g=al
j=bH
k=bH
l=am
b:dJ= *(*int32)(unsafe.Add(a,_consts[38]))
m.T0[dJ].(func(*base.Module,int32))(m,l)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
dL= *(*int32)(unsafe.Add(a,_consts[38]))
m.T0[dL].(func(*base.Module,int32))(m,j)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
dN= *(*int32)(unsafe.Add(a,_consts[38]))
m.T0[dN].(func(*base.Module,int32))(m,k)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
if g!=0{f=g
ay=0
goto v
}
b7= *_i32(a,uint32(h)+108)
if b7==8{goto d
}
dP=int32(*_u8(a,uint32(l0)+1075))
if dP&64==0{goto d
}
b8= *_i32(a,uint32(l0)+2064)
if b8!=0{goto aa
}
dS= *(*int32)(unsafe.Add(a,_consts[36]))
if dS<=0{goto d
}
ab: *_i32(a,uint32(b)+52)=9262842
dT= *_i32(a,uint32(b7<<2)+uint32(_consts[39]))
*_i32(a,uint32(b)+48)=dT
Fn24499(m,l0,8614281,b+48)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
d: *_i32(a,uint32(h)+108)=8
ac:dW= *_i32(a,uint32(l0)+16)
ax=Fn25192(m,dW,8746156)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
ca=0
*_u8(a,uint32(l1))=uint8(ca)
if ax==ca{goto ad
}
cb=0
dY=Fn24830(m,l0,ax,cb,cb)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
d0= *_i32(a,uint32(ax)+108)
*_u8(a,uint32(l1))=uint8(base.B2i32(d0==0))
cc=dY
ae:cd= *_i32(a,uint32(l0)+16)
ce= *_i32(a,uint32(cd+0)+192)
if ce!=0{goto af
}
d2= *_i32(a,uint32(cd)+36)
d3=int32(*_u8(a,uint32(d2)+24))
cf=int32(uint32(d3&16)>>4)
ag:f=cc
ay=cf
v:d4=int32(*_u8(a,uint32(l0)+1075))
if d4&64==0{goto f
}
cg= *_i32(a,uint32(l0)+2064)
if cg!=0{goto ah
}
d7= *(*int32)(unsafe.Add(a,_consts[36]))
if d7<=0{goto f
}
ai:d8=int32(*_u8(a,uint32(l1)))
*_i32(a,uint32(b)+40)=d8
*_i32(a,uint32(b)+36)=ay
*_i32(a,uint32(b)+32)=f
Fn24499(m,l0,9093364,b+32)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
f:if f!=0{goto i
}
ea=int32(*_u8(a,uint32(l1)))
if ea!=1{goto i
}
eb= *_i32(a,uint32(i))
if eb==0{goto i
}
Fn25138(m,l0)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
i:ed=int32(*_u8(a,uint32(l0)+1075))
if ed&64==0{n=f
goto c
}
ch= *_i32(a,uint32(l0)+2064)
if ch!=0{goto aj
}
eg= *(*int32)(unsafe.Add(a,_consts[36]))
if eg<=0{goto j
}
ak:eh=int32(*_u8(a,uint32(l1)))
*_i32(a,uint32(b)+20)=eh
*_i32(a,uint32(b)+16)=f
Fn24499(m,l0,9093529,b+16)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
ej=int32(*_u8(a,uint32(l0)+1075))
if ej&64==0{n=f
goto c
}
j:ci= *_i32(a,uint32(l0)+2064)
if ci!=0{goto al
}
em= *(*int32)(unsafe.Add(a,_consts[36]))
if em<=0{n=f
goto c
}
am:en=int32(*_u8(a,uint32(l1)))
*_i32(a,uint32(b)+4)=en
*_i32(a,uint32(b))=f
Fn24499(m,l0,9093568,b)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
n=f
c:m.G0=b+208
return n
D:base.Wasm_trap_unreachable()
for{}
a:return 0
E:K=0
goto G
H:aL=0
aM=Fn24527(m,K,aL,i+4,aL,3)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
if aM!=0{n=aM
goto c
}
goto I
J:cB= *_i32(a,uint32(aN)+4)
if cB<=0{goto e
}
cC= *(*int32)(unsafe.Add(a,_consts[36]))
if 0<cC{goto K
}
goto e
L: *_i32(a,uint32(i))=1
goto M
g:b9=Fn25076(m,l0,h,i)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
if b9!=0{f=b9
ay=0
goto v
}
goto ac
N:aP= *_i32(a,uint32(l0)+496)
if aP==0{goto g
}
cK= *_i32(a,uint32(aP)+8)
if cK==0{goto g
}
goto O
h:o= *_i32(a,uint32(l0)+496)
if o==0{goto w
}
dn= *_i32(a,uint32(o)+8)
if dn==0{goto w
}
do= *_i32(a,uint32(o)+12)
*_i32(a,uint32(o)+12)=do& -3
an=0
dp= *_i32(a,uint32(l0)+488)
dq=Fn24697(m,o,dp)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
ao=0
bI=Fn24707(m,l0,o,ao,ao,ao)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
if bI!=0{goto an
}
bJ=12
bK= *_i32(a,uint32(l0)+488)
if bK!=0{goto ao
}
ap:bN=0
aq:if bN!=0{goto x
}
bO=Fn24705(m,o+40,9433361,0)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
if bO==0{goto x
}
g=bO
j=d
k=an
l=c
goto b
P:Q=0
goto R
S: *_i32(a,uint32(b)+204)=0
cj=0
*_i64(a,uint32(b)+192)=cj
*_i64(a,uint32(b)+184)=cj
*_i32(a,uint32(b)+180)=9844351
a0=Fn25075(m,l0,Q,b+204,b+184,b+180)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
if a0!=0{al=a0
am=x
goto u
}
cS=int32(*_u8(a,uint32(h)+116))
if cS&8==0{goto ar
}
a1=1
r= *_i32(a,uint32(b)+204)
cU= *_i32(a,uint32(b)+188)
if cU!=0{s=r
A=a1
goto k
}
a2=1
if r==0{y=a2
goto l
}
a3=Fn37997(m,r)
a=m.M
if a3==0{y=a2
goto l
}
R=r
S=a3-1
as:a4=int32(*_i8(a,uint32(R)))
a5=0
a6=base.B2i32(a5<=a4)
if a4<a5{y=a6
goto l
}
a7=1
if S!=0{R=R+a7
S=S-a7
goto as
}
y=a6
l:if y==0{s=r
A=a1
goto k
}
T= *_i32(a,uint32(b)+192)
a8=1
if T==0{z=a8
goto m
}
a9=Fn37997(m,T)
a=m.M
if a9==0{z=a8
goto m
}
U=T
V=a9-1
at:ba=int32(*_i8(a,uint32(U)))
bb=0
bc=base.B2i32(bb<=ba)
if ba<bb{z=bc
goto m
}
bd=1
if V!=0{U=U+bd
V=V-bd
goto at
}
z=bc
m:s=r
A=z^1
k:be= *_i32(a,uint32(b)+180)
bf= *_i32(a,uint32(b)+192)
if bf!=0{goto au
}
*_i32(a,uint32(b)+148)=be
*_i32(a,uint32(b)+144)=s
cX=Fn24729(m,8607253,b+144)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
bg=cX
av:cZ= *(*int32)(unsafe.Add(a,_consts[38]))
m.T0[cZ].(func(*base.Module,int32))(m,s)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
t=A
c=bg
goto T
ar:cT= *_i32(a,uint32(b)+204)
s=cT
A=x
goto k
au: *_i32(a,uint32(b)+168)=be
*_i32(a,uint32(b)+164)=bf
*_i32(a,uint32(b)+160)=s
cV=Fn24729(m,8607235,b+160)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
bg=cV
goto av
U:al=W
am=0
goto u
V:B=0
goto X
Y: *_i32(a,uint32(b)+204)=0
ck=0
*_i64(a,uint32(b)+192)=ck
*_i64(a,uint32(b)+184)=ck
*_i32(a,uint32(b)+180)=9844351
bq=Fn25075(m,l0,B,b+204,b+184,b+180)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
if bq!=0{g=bq
j=u
k=x
l=c
goto b
}
if t!=0{goto n
}
ab=0
dc=int32(*_u8(a,uint32(h)+116))
if dc&8==ab{ai=ab
goto y
}
dd= *_i32(a,uint32(b)+188)
if dd!=0{goto n
}
ac= *_i32(a,uint32(b)+204)
br=1
if ac==0{C=br
goto o
}
bs=Fn37997(m,ac)
a=m.M
if bs==0{C=br
goto o
}
ad=ac
ae=bs-1
aw:bt=int32(*_i8(a,uint32(ad)))
bu=0
bv=base.B2i32(bu<=bt)
if bt<bu{C=bv
goto o
}
bw=1
if ae!=0{ad=ad+bw
ae=ae-bw
goto aw
}
C=bv
o:if C==0{goto n
}
af= *_i32(a,uint32(b)+192)
bx=1
if af==0{D=bx
goto p
}
by=Fn37997(m,af)
a=m.M
if by==0{D=bx
goto p
}
ag=af
ah=by-1
ax:bz=int32(*_i8(a,uint32(ag)))
bA=0
bB=base.B2i32(bA<=bz)
if bz<bA{D=bB
goto p
}
bC=1
if ah!=0{ag=ag+bC
ah=ah-bC
goto ax
}
D=bB
p:if D!=0{ai=ab
goto y
}
n:ai=1
y:bD= *_i32(a,uint32(b)+180)
aj= *_i32(a,uint32(b)+204)
bE= *_i32(a,uint32(b)+192)
if bE!=0{goto ay
}
*_i32(a,uint32(b)+116)=bD
*_i32(a,uint32(b)+112)=aj
dg=Fn24729(m,8607253,b+112)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
bF=dg
az:di= *(*int32)(unsafe.Add(a,_consts[38]))
m.T0[di].(func(*base.Module,int32))(m,aj)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
ak=bF
bG=ai
goto Z
ay: *_i32(a,uint32(b)+136)=bD
*_i32(a,uint32(b)+132)=bE
*_i32(a,uint32(b)+128)=aj
de=Fn24729(m,8607235,b+128)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
bF=de
goto az
z:ap=0
aq=int32(*_u8(a,uint32(h)+116))
if aq&4==ap{ar=aq
p=ap
goto A
}
cl= *_i64(a,uint32(l0)+1928)
if cl<=0{ar=aq
p=ap
goto A
}
*_i64(a,uint32(b)+96)=cl
bR=Fn24729(m,9012999,b+96)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
if bR==0{goto aA
}
dB=int32(*_u8(a,uint32(h)+116))
ar=dB
p=bR
A:if(base.B2i32(ar&8==0)|E)&1!=0{aw=E
goto B
}
bS= *_i32(a,uint32(i)+8)
if bS==0{goto aB
}
as=bS
aC:at= *_i32(a,uint32(as))
bT=1
if at==0{v=bT
goto q
}
bU=Fn37997(m,at)
a=m.M
if bU==0{v=bT
goto q
}
au=at
av=bU-1
aD:bV=int32(*_i8(a,uint32(au)))
bW=0
bX=base.B2i32(bW<=bV)
if bV<bW{v=bX
goto q
}
bY=1
if av!=0{au=au+bY
av=av-bY
goto aD
}
v=bX
q:bZ= *_i32(a,uint32(as)+4)
if bZ==0{goto aE
}
if v!=0{as=bZ
goto aC
}
aE:aw=v^1
B: *_i32(a,uint32(b)+184)=0
b0=Fn25030(m,b+184,l0,24605332,3)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
if b0==0{goto aF
}
w=b0
aG:if w==0{goto C
}
b1= *_i32(a,uint32(b)+184)
if b1==0{goto C
}
Fn25031(m,l0,b1)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
g=w
j=d
k=p
l=c
goto b
aH:eq=Fn25038(m,l0)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
*_i64(a,uint32(l0)+1928)=eq
goto z
w:ep= *_i64(a,uint32(l0)+1928)
bQ=Fn25032(m,l0,ep)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
if bQ==0{goto z
}
g=bQ
j=d
k=0
l=c
goto b
an:g=bI
j=d
k=an
l=c
goto b
x:bP=Fn24710(m,l0,o)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
if bP==0{goto aH
}
g=bP
j=d
k=an
l=c
goto b
ao:F=bK
aI:dt= *_i32(a,uint32(F))
du=Fn25110(m,dt,8743118,bJ)
a=m.M
if du!=0{goto aJ
}
aK:bM= *_i32(a,uint32(F)+4)
if bM!=0{F=bM
goto aI
}
goto ap
aJ:bL= *_i32(a,uint32(F))
dv=int32(*_u8(a,uint32(bL+bJ)))
if dv&254==58{bN=bL
goto aq
}
goto aK
aA:g=W
j=d
k=0
l=c
goto b
aB:aw=0
goto B
aF:dD= *_i32(a,uint32(b)+184)
dE=Fn25034(m,l0,dD)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
w=dE
goto aG
C:if w!=0{g=w
j=d
k=p
l=c
goto b
}
if aw!=0{goto aL
}
b2=9844351
aM: *_i32(a,uint32(b+84))=b2
if p!=0{goto aN
}
b3=9844351
aO: *_i32(a,uint32(b+80))=b3
*_i32(a,uint32(b)+64)=c
if p!=0{goto aP
}
b4=9844351
aQ: *_i32(a,uint32(b)+76)=b4
if d!=0{goto aR
}
b5=9844351
aS: *_i32(a,uint32(b)+72)=b5
if d!=0{goto aT
}
b6=9844351
aU: *_i32(a,uint32(b)+68)=b6
dH=Fn24833(m,l0,h,8605652,b- -64)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
g=dH
j=d
k=p
l=c
goto b
aL:b2=9367161
goto aM
aN:b3=p
goto aO
aP:b4=9358944
goto aQ
aR:b5=d
goto aS
aT:b6=9358911
goto aU
aa:dQ= *_i32(a,uint32(b8)+4)
if dQ<=0{goto d
}
dR= *(*int32)(unsafe.Add(a,_consts[36]))
if 0<dR{goto ab
}
goto d
ad:cc=2
goto ae
af:d1=int32(*_u8(a,uint32(ce)+17))
cf=d1&1
goto ag
ah:d5= *_i32(a,uint32(cg)+4)
if d5<=0{goto f
}
d6= *(*int32)(unsafe.Add(a,_consts[36]))
if 0<d6{goto ai
}
goto f
aj:ee= *_i32(a,uint32(ch)+4)
if ee<=0{goto j
}
ef= *(*int32)(unsafe.Add(a,_consts[36]))
if 0<ef{goto ak
}
goto j
al:ek= *_i32(a,uint32(ci)+4)
if ek<=0{n=f
goto c
}
el= *(*int32)(unsafe.Add(a,_consts[36]))
if 0<el{goto am
}
n=f
goto c
}
func Fn25196(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var h,eb,b,P,aP,aQ,aR,aS,ec,ed,p,Q,ee,ef,R,eg int32
var eh,ei,ej,ek,el,em,en,eo,ep,eq,er,es,et,eu,ev,S int32
var T,ew,ex,ey,ez,eA,eB,eC,eD,eE,eF,eG,eH,eI,eJ,eK int32
var eL,eM,eN,eO,eP,eQ,U,aT,eR,aU,aV,q,eS,eT,eU,aW int32
var aX,eV,r,aY,aZ,a0,eW,V,s,W,eX,eY,eZ,a1,a2,a3 int32
var a4,a5,a6,a7,a8,a9,ba,t,bb,bc,X,bd,e0,be,e1,e2 int32
var d,e3,Y,bf,bg,bh,e4,bi,e5,e6,e7,e8,e9,fa,fb,bj int32
var fc,fd,fe,ff,bk,u,bl,fg,fh,bm,bn,bo,bp,bq,br,bs int32
var v,bt,bu,Z,bv,bw,bx,by,bz,bA,bB,bC,w,bD,bE,aa int32
var bF,bG,bH,bI,bJ,bK,bL,bM,x,bN,bO,ab,bP,fi,fj,fk int32
var fl,c,j,bQ,fm,bR,bS,bT,bU,bV,bW,bX,y,bY,bZ,ac int32
var b0,fn,fo,b1,b2,b3,b4,b5,b6,b7,z,b8,b9,ad,ca,ae int32
var af,cb,cc,cd,ce,cf,cg,ch,A,ci,cj,ag,ck,i,k,cl int32
var fp,cm,cn,co,cp,cq,cr,cs,B,ct,cu,ah,cv,fq,fr,cw int32
var cx,cy,cz,cA,cB,cC,C,cD,cE,ai,cF,aj,cG,cH,cI,cJ int32
var cK,cL,cM,D,cN,cO,ak,cP,E,l,cQ,fs,cR,cS,cT,cU int32
var cV,cW,cX,F,cY,cZ,al,c0,ft,fu,c1,c2,c3,c4,c5,c6 int32
var c7,G,c8,c9,am,da,an,db,dc,dd,de,df,dg,dh,H,di int32
var dj,ao,dk,dl,dm,dn,fv,fw,fx,fy,fz,fA,ap,aq,I,ar int32
var fB,fC,fD,fE,fF,as,do,fG,fH,n,fI,fJ,fK,dp,fL,fM int32
var J,at,fN,fO,fP,fQ,fR,K,dq,e,o,dr,fS,fT,au,fU int32
var fV,f,av,fW,fX,aw,ax,ds,fY,dt,du,dv,ay,az,fZ,aA int32
var dw,L,dx,f0,f1,N,aB,g int32
var dy,aC,dz,f2,dA,f3,dB,aD,dC,dD,dE,aE,dF,f4,dG,dH int64
var aF,dI,f5,dJ,dK,aG,dL,f6,dM,dN,aH,dO,f7,dP,dQ,aI int64
var dR,dS,dT,aJ,dU,f8,dV,dW,aK,dX,f9,dY,dZ,aL,d0,d1 int64
var d2,aM,d3,ga,d4,d5,aN,d6,gb,d7,d8,aO,d9,ea,O int64
_=fU
h=0
eb=m.G0
b=eb-96
m.G0=b
*_i32(a,uint32(b)+80)=h
*_i32(a,uint32(b)+92)=h
*_i32(a,uint32(b)+76)=h
P=Fn37982(m,l1,64,l2)
a=m.M
if P==h{S=h
T=h
goto e
}
aP=P+1
aQ= *_i32(a,uint32(l0))
if aQ==0{goto H
}
aR=aP-l1
aS=Fn24954(m,aQ)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
if aS==0{p=aR
Q=0
goto j
}
ed= *_i32(a,uint32(aS)+24)
p=aR
Q=(b+76)&(ed<<21>>31)
j:ee=Fn25185(m,l1,p-1,b+80,b+92,Q)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
R= *_i32(a,uint32(b)+80)
if ee!=0{goto I
}
if R!=0{goto J
}
K:ek= *_i32(a,uint32(b)+92)
if ek!=0{goto L
}
M:er= *_i32(a,uint32(b)+76)
if er!=0{goto N
}
O:U=p
P:aT=Fn25394(m,l4,l1+U,l2-U)
a=m.M
eR=m.ExcPending
if eR!=0{goto a
}
if aT!=0{goto Q
}
aV=0
q= *_i32(a,uint32(l4))
*_u16(a,uint32(l0)+36)=uint16(aV)
eS=int32(*_u8(a,uint32(l0)+38))
eT=eS&254
*_u8(a,uint32(l0)+38)=uint8(eT)
eU=int32(*_u8(a,uint32(q)))
if eU==91{goto R
}
aZ=58
a0=Fn37989(m,q,aZ)
a=m.M
eW=int32(*_u8(a,uint32(a0)))
if eW==aZ{goto S
}
V=0
T:if V==0{d=aV
goto c
}
s=V
U:W=s-q
eX= *_i32(a,uint32(l4)+4)
if uint32(W)<=uint32(eX){goto V
}
W: *_i32(a,uint32(b)+92)=s+1
a1=32
a2=int32(*_u8(a,uint32(s)+1))
if a2==92{d=a1
goto c
}
if a2==0{goto X
}
a4=b+92
a5=b+80
dy=0
*_i64(a,uint32(a5))=dy
a6=8
a7= *_i32(a,uint32(a4))
a8=int32(*_u8(a,uint32(a7)))
if uint32((a8-58)&255)<246{X=a6
goto k
}
a9=int32(*_u8(a,uint32(a8)+uint32(_consts[40])))
if a9==0{X=a6
goto k
}
ba=a9
t=a7+1
aC=dy
Y:dz=base.I64_extend_i32_u(ba)&15
f2=base.I64_div_s(65535-dz,int64(10))
if f2<aC{goto Z
}
dA=aC*10+dz
bb=int32(*_u8(a,uint32(t)))
if uint32((bb-58)&255)<246{goto aa
}
bc=int32(*_u8(a,uint32(bb)+uint32(_consts[40])))
if bc!=0{ba=bc
t=t+1
aC=dA
goto Y
}
aa: *_i32(a,uint32(a4))=t
*_i64(a,uint32(a5))=dA
X=0
k:bd=X
ab:if bd==0{goto ac
}
ad:d=4
c:e3= *_i32(a,uint32(l4)+4)
if e3!=0{goto ae
}
Y=14
af:if Y!=0{g=Y
goto d
}
bf= *_i32(a,uint32(l4))
bg=37
bh=Fn37989(m,bf,bg)
a=m.M
e4=int32(*_u8(a,uint32(bh)))
if e4==bg{goto ag
}
bi=0
ah:if bi==0{goto l
}
e5=Fn24527(m,bf,0,b+92,b+80,3)
a=m.M
e6=m.ExcPending
if e6!=0{goto a
}
if e5!=0{g=21
goto d
}
e7= *_i32(a,uint32(l4)+4)
if e7!=0{goto ai
}
aj: *_i32(a,uint32(l4)+4)=0
fa= *_i32(a,uint32(b)+92)
fb= *_i32(a,uint32(b)+80)
bj=Fn25394(m,l4,fa,fb)
a=m.M
fc=m.ExcPending
if fc!=0{goto a
}
fd= *_i32(a,uint32(b)+92)
fe= *(*int32)(unsafe.Add(a,_consts[38]))
m.T0[fe].(func(*base.Module,int32))(m,fd)
a=m.M
ff=m.ExcPending
if ff!=0{goto a
}
if bj==0{goto l
}
if bj==100{goto ak
}
bk=7
al:g=bk
d:m.G0=b+96
return g
e:ew= *(*int32)(unsafe.Add(a,_consts[38]))
m.T0[ew].(func(*base.Module,int32))(m,T)
a=m.M
ex=m.ExcPending
if ex!=0{goto a
}
ey= *_i32(a,uint32(b)+92)
Fn25407(m,ey)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
eA= *_i32(a,uint32(b)+92)
eB= *(*int32)(unsafe.Add(a,_consts[38]))
m.T0[eB].(func(*base.Module,int32))(m,eA)
a=m.M
eC=m.ExcPending
if eC!=0{goto a
}
eD= *_i32(a,uint32(b)+76)
eE= *(*int32)(unsafe.Add(a,_consts[38]))
m.T0[eE].(func(*base.Module,int32))(m,eD)
a=m.M
eF=m.ExcPending
if eF!=0{goto a
}
eG= *_i32(a,uint32(l0)+4)
eH= *(*int32)(unsafe.Add(a,_consts[38]))
m.T0[eH].(func(*base.Module,int32))(m,eG)
a=m.M
eI=m.ExcPending
if eI!=0{goto a
}
*_i32(a,uint32(l0)+4)=0
eJ= *_i32(a,uint32(l0)+8)
Fn25407(m,eJ)
a=m.M
eK=m.ExcPending
if eK!=0{goto a
}
eL= *_i32(a,uint32(l0)+8)
eM= *(*int32)(unsafe.Add(a,_consts[38]))
m.T0[eM].(func(*base.Module,int32))(m,eL)
a=m.M
eN=m.ExcPending
if eN!=0{goto a
}
*_i32(a,uint32(l0)+8)=0
eO= *_i32(a,uint32(l0)+12)
eP= *(*int32)(unsafe.Add(a,_consts[38]))
m.T0[eP].(func(*base.Module,int32))(m,eO)
a=m.M
eQ=m.ExcPending
if eQ!=0{goto a
}
*_i32(a,uint32(l0)+12)=0
if P!=0{g=S
goto d
}
U=h
goto P
H:p=aP-l1
Q=0
goto j
a:return 0
I:S=7
T=R
goto e
J:if l3&32!=0{goto am
}
eg= *_i32(a,uint32(l0)+4)
eh= *(*int32)(unsafe.Add(a,_consts[38]))
m.T0[eh].(func(*base.Module,int32))(m,eg)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
ej= *_i32(a,uint32(b)+80)
*_i32(a,uint32(l0)+4)=ej
goto K
am:S=8
T=R
goto e
L:el= *_i32(a,uint32(l0)+8)
Fn25407(m,el)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
en= *_i32(a,uint32(l0)+8)
eo= *(*int32)(unsafe.Add(a,_consts[38]))
m.T0[eo].(func(*base.Module,int32))(m,en)
a=m.M
ep=m.ExcPending
if ep!=0{goto a
}
eq= *_i32(a,uint32(b)+92)
*_i32(a,uint32(l0)+8)=eq
goto M
N:es= *_i32(a,uint32(l0)+12)
et= *(*int32)(unsafe.Add(a,_consts[38]))
m.T0[et].(func(*base.Module,int32))(m,es)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
ev= *_i32(a,uint32(b)+76)
*_i32(a,uint32(l0)+12)=ev
goto O
Q:if aT==100{goto an
}
aU=7
ao:g=aU
goto d
an:aU=31
goto ao
m:d=0
goto c
R:aW=93
aX=Fn37989(m,q,aW)
a=m.M
eV=int32(*_u8(a,uint32(aX)))
if eV==aW{goto ap
}
r=0
aq:if r==0{goto ar
}
aY=int32(*_u8(a,uint32(r)+1))
if aY==58{goto as
}
if aY==0{goto m
}
d=4
goto c
ap:r=aX
goto aq
ar:d=22
goto c
as:s=r+1
goto U
S:V=a0
goto T
V: *_i32(a,uint32(l4)+4)=W
eY= *_i32(a,uint32(l4))
eZ=0
*_u8(a,uint32(eY+W))=uint8(eZ)
goto W
X:if l5!=0{goto at
}
a3=4
au:d=a3
goto c
at:a3=0
goto au
av:f3= *_i64(a,uint32(b)+80)
*_u16(a,uint32(l0)+36)=uint16(f3)
e1=int32(*_u8(a,uint32(l0)+38))
e2=e1|1
*_u8(a,uint32(l0)+38)=uint8(e2)
goto m
Z:bd=7
goto ab
ac:e0= *_i32(a,uint32(b)+92)
be=int32(*_u8(a,uint32(e0)))
if be==0{goto av
}
if be==92{d=a1
goto c
}
goto ad
ae:Y=d
goto af
l:u= *_i32(a,uint32(l4))
*_i32(a,uint32(b)+92)=u
bl=int32(*_u8(a,uint32(u)))
if bl!=91{goto aw
}
fi= *_i32(a,uint32(l4))
fj= *_i32(a,uint32(l4)+4)
fk=Fn25197(m,l0,fi,fj)
a=m.M
fl=m.ExcPending
if fl!=0{goto a
}
g=fk
goto d
ag:bi=bh
goto ah
ai:e8= *_i32(a,uint32(l4))
e9=0
*_u8(a,uint32(e8))=uint8(e9)
goto aj
ak:bk=31
goto al
b:e= *_i32(a,uint32(l4))
o= *_i32(a,uint32(l4)+4)
if o==0{aB=14
goto n
}
dr=int32(*_u8(a,uint32(e)))
if dr==91{goto ax
}
au=21
fU=8390802
fV=m.G0
f=fV-32
m.G0=f
av=int32(*(*uint8)(unsafe.Add(a,_consts[41])))
if av!=0{goto ay
}
az:fX=Fn37989(m,e,base.I32_extend8_s(av))
a=m.M
L=fX
f:m.G0=f+32
if L-e!=o{N=au
goto g
}
if o!=1{goto aA
}
if dr==46{N=au
goto g
}
o:N=0
g:aB=N
n:g=aB
goto d
h:c= *_i32(a,uint32(b)+80)
j= *_i32(a,uint32(b)+92)
bQ=int32(*_u8(a,uint32(j)))
if bQ!=46{goto aB
}
*_i32(a,uint32(b)+92)=j+1
fm=int32(*_u8(a,uint32(j)+1))
if fm!=48{goto aC
}
fn=int32(*_u8(a,uint32(j)+2))
fo=int32(*_u8(a,uint32(fn)+uint32(_consts[42])))
if fo==120{goto aD
}
b1=b+92
b2=b+80
dN=0
*_i64(a,uint32(b2))=dN
b3=8
b4= *_i32(a,uint32(b1))
b5=int32(*_u8(a,uint32(b4)))
if uint32((b5-56)&255)<248{ad=b3
goto p
}
b6=int32(*_u8(a,uint32(b5)+uint32(_consts[40])))
if b6==0{ad=b3
goto p
}
b7=b6
z=b4+1
aH=dN
aE:dO=base.I64_extend_i32_u(b7)&15
f7=base.I64_div_s(4294967295-dO,int64(8))
if f7<aH{goto aF
}
dP=aH<<3+dO
b8=int32(*_u8(a,uint32(z)))
if uint32((b8-56)&255)<248{goto aG
}
b9=int32(*_u8(a,uint32(b8)+uint32(_consts[40])))
if b9!=0{b7=b9
z=z+1
aH=dP
goto aE
}
aG: *_i32(a,uint32(b1))=z
*_i64(a,uint32(b2))=dP
ad=0
p:ca=ad
aH:ae=ca
aI:if ae==0{goto q
}
af=0
ap=ae
aq=af
I=af
ar=af
r:if ap!=8{goto b
}
fB= *_i32(a,uint32(b)+92)
fC=int32(*_u8(a,uint32(fB)))
if fC!=0{goto b
}
switch ar-1{case 0:n=I
goto s
case 1:J=aq
at=I
goto t
default:}
aJ:fD= *_i32(a,uint32(l4)+4)
if fD!=0{goto aK
}
aL: *_i32(a,uint32(l4)+4)=0
as=255
*_i32(a,uint32(b)+28)=c&as
*_i32(a,uint32(b)+16)=int32(uint32(c)>>24)
*_i32(a,uint32(b)+24)=int32(uint32(c)>>8)&as
do=16
*_i32(a,uint32(b)+20)=int32(uint32(c)>>(uint(do)%32))&as
fG=Fn25396(m,l4,8444758,b+do)
a=m.M
fH=m.ExcPending
if fH!=0{goto a
}
K=fG
i:if K!=0{goto aM
}
dq=0
aN:g=dq
goto d
aw:if bl==48{goto aO
}
bw=b+92
bx=b+80
dE=0
*_i64(a,uint32(bx))=dE
by=8
bz= *_i32(a,uint32(bw))
bA=int32(*_u8(a,uint32(bz)))
if uint32((bA-58)&255)<246{aa=by
goto u
}
bB=int32(*_u8(a,uint32(bA)+uint32(_consts[40])))
if bB==0{aa=by
goto u
}
bC=bB
w=bz+1
aE=dE
aP:dF=base.I64_extend_i32_u(bC)&15
f4=base.I64_div_s(4294967295-dF,int64(10))
if f4<aE{goto aQ
}
dG=aE*10+dF
bD=int32(*_u8(a,uint32(w)))
if uint32((bD-58)&255)<246{goto aR
}
bE=int32(*_u8(a,uint32(bD)+uint32(_consts[40])))
if bE!=0{bC=bE
w=w+1
aE=dG
goto aP
}
aR: *_i32(a,uint32(bw))=w
*_i64(a,uint32(bx))=dG
aa=0
u:bF=aa
aS:if bF!=0{goto b
}
goto h
aT:bG=b+92
bH=b+80
dH=0
*_i64(a,uint32(bH))=dH
bI=8
bJ= *_i32(a,uint32(bG))
bK=int32(*_u8(a,uint32(bJ)))
if uint32((bK-56)&255)<248{ab=bI
goto v
}
bL=int32(*_u8(a,uint32(bK)+uint32(_consts[40])))
if bL==0{ab=bI
goto v
}
bM=bL
x=bJ+1
aF=dH
aU:dI=base.I64_extend_i32_u(bM)&15
f5=base.I64_div_s(4294967295-dI,int64(8))
if f5<aF{goto aV
}
dJ=aF<<3+dI
bN=int32(*_u8(a,uint32(x)))
if uint32((bN-56)&255)<248{goto aW
}
bO=int32(*_u8(a,uint32(bN)+uint32(_consts[40])))
if bO!=0{bM=bO
x=x+1
aF=dJ
goto aU
}
aW: *_i32(a,uint32(bG))=x
*_i64(a,uint32(bH))=dJ
ab=0
v:bP=ab
aX:if bP==0{goto h
}
goto b
aO:fg=int32(*_u8(a,uint32(u)+1))
fh=int32(*_u8(a,uint32(fg)+uint32(_consts[42])))
if fh!=120{goto aT
}
*_i32(a,uint32(b)+92)=u+2
bm=b+92
bn=b+80
dB=0
*_i64(a,uint32(bn))=dB
bo=8
bp= *_i32(a,uint32(bm))
bq=int32(*_u8(a,uint32(bp)))
if uint32((bq-103)&255)<201{Z=bo
goto w
}
br=int32(*_u8(a,uint32(bq)+uint32(_consts[40])))
if br==0{Z=bo
goto w
}
bs=br
v=bp+1
aD=dB
aY:dC=base.I64_extend_i32_u(bs)&15
if int64(uint64(4294967295-dC)>>4)<aD{goto aZ
}
dD=aD<<4|dC
bt=int32(*_u8(a,uint32(v)))
if uint32((bt-103)&255)<201{goto a0
}
bu=int32(*_u8(a,uint32(bt)+uint32(_consts[40])))
if bu!=0{bs=bu
v=v+1
aD=dD
goto aY
}
a0: *_i32(a,uint32(bm))=v
*_i64(a,uint32(bn))=dD
Z=0
w:bv=Z
a1:if bv==0{goto h
}
goto b
aZ:bv=7
goto a1
aQ:bF=7
goto aS
aV:bP=7
goto aX
t:if 255<uint32(c){goto b
}
if 255<uint32(at){goto b
}
if 65535<uint32(J){goto b
}
fN= *_i32(a,uint32(l4)+4)
if fN!=0{goto a2
}
a3: *_i32(a,uint32(l4)+4)=0
*_i32(a,uint32(b)+60)=J&255
*_i32(a,uint32(b)+56)=int32(uint32(J)>>8)
*_i32(a,uint32(b)+52)=at
*_i32(a,uint32(b)+48)=c
fQ=Fn25396(m,l4,8444758,b+48)
a=m.M
fR=m.ExcPending
if fR!=0{goto a
}
K=fQ
goto i
s:if 255<uint32(c){goto b
}
if 16777215<uint32(n){goto b
}
fI= *_i32(a,uint32(l4)+4)
if fI!=0{goto a4
}
a5: *_i32(a,uint32(l4)+4)=0
dp=255
*_i32(a,uint32(b)+44)=n&dp
*_i32(a,uint32(b)+36)=int32(uint32(n)>>16)
*_i32(a,uint32(b)+32)=c
*_i32(a,uint32(b)+40)=int32(uint32(n)>>8)&dp
fL=Fn25396(m,l4,8444758,b+32)
a=m.M
fM=m.ExcPending
if fM!=0{goto a
}
K=fL
goto i
aB:if bQ!=0{goto b
}
goto aJ
q:i= *_i32(a,uint32(b)+80)
k= *_i32(a,uint32(b)+92)
cl=int32(*_u8(a,uint32(k)))
if cl!=46{goto a6
}
*_i32(a,uint32(b)+92)=k+1
fp=int32(*_u8(a,uint32(k)+1))
if fp!=48{goto a7
}
fq=int32(*_u8(a,uint32(k)+2))
fr=int32(*_u8(a,uint32(fq)+uint32(_consts[42])))
if fr==120{goto a8
}
cw=b+92
cx=b+80
dW=0
*_i64(a,uint32(cx))=dW
cy=8
cz= *_i32(a,uint32(cw))
cA=int32(*_u8(a,uint32(cz)))
if uint32((cA-56)&255)<248{ai=cy
goto x
}
cB=int32(*_u8(a,uint32(cA)+uint32(_consts[40])))
if cB==0{ai=cy
goto x
}
cC=cB
C=cz+1
aK=dW
a9:dX=base.I64_extend_i32_u(cC)&15
f9=base.I64_div_s(4294967295-dX,int64(8))
if f9<aK{goto ba
}
dY=aK<<3+dX
cD=int32(*_u8(a,uint32(C)))
if uint32((cD-56)&255)<248{goto bb
}
cE=int32(*_u8(a,uint32(cD)+uint32(_consts[40])))
if cE!=0{cC=cE
C=C+1
aK=dY
goto a9
}
bb: *_i32(a,uint32(cw))=C
*_i64(a,uint32(cx))=dY
ai=0
x:cF=ai
bc:aj=cF
bd:if aj==0{goto y
}
ap=aj
aq=0
I=i
ar=1
goto r
aD: *_i32(a,uint32(b)+92)=j+3
cb=b+92
cc=b+80
dQ=0
*_i64(a,uint32(cc))=dQ
cd=8
ce= *_i32(a,uint32(cb))
cf=int32(*_u8(a,uint32(ce)))
if uint32((cf-103)&255)<201{ag=cd
goto z
}
cg=int32(*_u8(a,uint32(cf)+uint32(_consts[40])))
if cg==0{ag=cd
goto z
}
ch=cg
A=ce+1
aI=dQ
be:dR=base.I64_extend_i32_u(ch)&15
if int64(uint64(4294967295-dR)>>4)<aI{goto bf
}
dS=aI<<4|dR
ci=int32(*_u8(a,uint32(A)))
if uint32((ci-103)&255)<201{goto bg
}
cj=int32(*_u8(a,uint32(ci)+uint32(_consts[40])))
if cj!=0{ch=cj
A=A+1
aI=dS
goto be
}
bg: *_i32(a,uint32(cb))=A
*_i64(a,uint32(cc))=dS
ag=0
z:ck=ag
bh:if ck!=0{goto b
}
goto q
aC:bR=b+92
bS=b+80
dK=0
*_i64(a,uint32(bS))=dK
bT=8
bU= *_i32(a,uint32(bR))
bV=int32(*_u8(a,uint32(bU)))
if uint32((bV-58)&255)<246{ac=bT
goto A
}
bW=int32(*_u8(a,uint32(bV)+uint32(_consts[40])))
if bW==0{ac=bT
goto A
}
bX=bW
y=bU+1
aG=dK
bi:dL=base.I64_extend_i32_u(bX)&15
f6=base.I64_div_s(4294967295-dL,int64(10))
if f6<aG{goto bj
}
dM=aG*10+dL
bY=int32(*_u8(a,uint32(y)))
if uint32((bY-58)&255)<246{goto bk
}
bZ=int32(*_u8(a,uint32(bY)+uint32(_consts[40])))
if bZ!=0{bX=bZ
y=y+1
aG=dM
goto bi
}
bk: *_i32(a,uint32(bR))=y
*_i64(a,uint32(bS))=dM
ac=0
A:b0=ac
bl:ae=b0
goto aI
bj:b0=7
goto bl
aF:ca=7
goto aH
bf:ck=7
goto bh
a6:if cl!=0{goto b
}
n=i
goto s
y:E= *_i32(a,uint32(b)+80)
l= *_i32(a,uint32(b)+92)
cQ=int32(*_u8(a,uint32(l)))
if cQ!=46{goto bm
}
*_i32(a,uint32(b)+92)=l+1
fs=int32(*_u8(a,uint32(l)+1))
if fs!=48{goto bn
}
ft=int32(*_u8(a,uint32(l)+2))
fu=int32(*_u8(a,uint32(ft)+uint32(_consts[42])))
if fu==120{goto bo
}
c1=b+92
c2=b+80
d5=0
*_i64(a,uint32(c2))=d5
c3=8
c4= *_i32(a,uint32(c1))
c5=int32(*_u8(a,uint32(c4)))
if uint32((c5-56)&255)<248{am=c3
goto B
}
c6=int32(*_u8(a,uint32(c5)+uint32(_consts[40])))
if c6==0{am=c3
goto B
}
c7=c6
G=c4+1
aN=d5
bp:d6=base.I64_extend_i32_u(c7)&15
gb=base.I64_div_s(4294967295-d6,int64(8))
if gb<aN{goto bq
}
d7=aN<<3+d6
c8=int32(*_u8(a,uint32(G)))
if uint32((c8-56)&255)<248{goto br
}
c9=int32(*_u8(a,uint32(c8)+uint32(_consts[40])))
if c9!=0{c7=c9
G=G+1
aN=d7
goto bp
}
br: *_i32(a,uint32(c1))=G
*_i64(a,uint32(c2))=d7
am=0
B:da=am
bs:an=da
bt:if an==0{goto C
}
ap=an
aq=E
I=i
ar=2
goto r
a8: *_i32(a,uint32(b)+92)=k+3
cG=b+92
cH=b+80
dZ=0
*_i64(a,uint32(cH))=dZ
cI=8
cJ= *_i32(a,uint32(cG))
cK=int32(*_u8(a,uint32(cJ)))
if uint32((cK-103)&255)<201{ak=cI
goto D
}
cL=int32(*_u8(a,uint32(cK)+uint32(_consts[40])))
if cL==0{ak=cI
goto D
}
cM=cL
D=cJ+1
aL=dZ
bu:d0=base.I64_extend_i32_u(cM)&15
if int64(uint64(4294967295-d0)>>4)<aL{goto bv
}
d1=aL<<4|d0
cN=int32(*_u8(a,uint32(D)))
if uint32((cN-103)&255)<201{goto bw
}
cO=int32(*_u8(a,uint32(cN)+uint32(_consts[40])))
if cO!=0{cM=cO
D=D+1
aL=d1
goto bu
}
bw: *_i32(a,uint32(cG))=D
*_i64(a,uint32(cH))=d1
ak=0
D:cP=ak
bx:if cP!=0{goto b
}
goto y
a7:cm=b+92
cn=b+80
dT=0
*_i64(a,uint32(cn))=dT
co=8
cp= *_i32(a,uint32(cm))
cq=int32(*_u8(a,uint32(cp)))
if uint32((cq-58)&255)<246{ah=co
goto E
}
cr=int32(*_u8(a,uint32(cq)+uint32(_consts[40])))
if cr==0{ah=co
goto E
}
cs=cr
B=cp+1
aJ=dT
by:dU=base.I64_extend_i32_u(cs)&15
f8=base.I64_div_s(4294967295-dU,int64(10))
if f8<aJ{goto bz
}
dV=aJ*10+dU
ct=int32(*_u8(a,uint32(B)))
if uint32((ct-58)&255)<246{goto bA
}
cu=int32(*_u8(a,uint32(ct)+uint32(_consts[40])))
if cu!=0{cs=cu
B=B+1
aJ=dV
goto by
}
bA: *_i32(a,uint32(cm))=B
*_i64(a,uint32(cn))=dV
ah=0
E:cv=ah
bB:aj=cv
goto bd
bz:cv=7
goto bB
ba:cF=7
goto bc
bv:cP=7
goto bx
bm:if cQ!=0{goto b
}
J=E
at=i
goto t
C:dl= *_i32(a,uint32(b)+80)
dm= *_i32(a,uint32(b)+92)
dn=int32(*_u8(a,uint32(dm)))
if dn!=0{goto bC
}
bD:if 255<uint32(c){goto b
}
if 255<uint32(i){goto b
}
if 255<uint32(E){goto b
}
if 255<uint32(dl){goto b
}
fw= *_i32(a,uint32(l4)+4)
if fw!=0{goto bE
}
bF: *_i32(a,uint32(l4)+4)=0
*_i32(a,uint32(b)+12)=dl
*_i32(a,uint32(b)+8)=E
*_i32(a,uint32(b)+4)=i
*_i32(a,uint32(b))=c
fz=Fn25396(m,l4,8444758,b)
a=m.M
fA=m.ExcPending
if fA!=0{goto a
}
K=fz
goto i
bo: *_i32(a,uint32(b)+92)=l+3
db=b+92
dc=b+80
d8=0
*_i64(a,uint32(dc))=d8
dd=8
de= *_i32(a,uint32(db))
df=int32(*_u8(a,uint32(de)))
if uint32((df-103)&255)<201{ao=dd
goto F
}
dg=int32(*_u8(a,uint32(df)+uint32(_consts[40])))
if dg==0{ao=dd
goto F
}
dh=dg
H=de+1
aO=d8
bG:d9=base.I64_extend_i32_u(dh)&15
if int64(uint64(4294967295-d9)>>4)<aO{goto bH
}
ea=aO<<4|d9
di=int32(*_u8(a,uint32(H)))
if uint32((di-103)&255)<201{goto bI
}
dj=int32(*_u8(a,uint32(di)+uint32(_consts[40])))
if dj!=0{dh=dj
H=H+1
aO=ea
goto bG
}
bI: *_i32(a,uint32(db))=H
*_i64(a,uint32(dc))=ea
ao=0
F:dk=ao
bJ:if dk!=0{goto b
}
goto C
bn:cR=b+92
cS=b+80
d2=0
*_i64(a,uint32(cS))=d2
cT=8
cU= *_i32(a,uint32(cR))
cV=int32(*_u8(a,uint32(cU)))
if uint32((cV-58)&255)<246{al=cT
goto G
}
cW=int32(*_u8(a,uint32(cV)+uint32(_consts[40])))
if cW==0{al=cT
goto G
}
cX=cW
F=cU+1
aM=d2
bK:d3=base.I64_extend_i32_u(cX)&15
ga=base.I64_div_s(4294967295-d3,int64(10))
if ga<aM{goto bL
}
d4=aM*10+d3
cY=int32(*_u8(a,uint32(F)))
if uint32((cY-58)&255)<246{goto bM
}
cZ=int32(*_u8(a,uint32(cY)+uint32(_consts[40])))
if cZ!=0{cX=cZ
F=F+1
aM=d4
goto bK
}
bM: *_i32(a,uint32(cR))=F
*_i64(a,uint32(cS))=d4
al=0
G:c0=al
bN:an=c0
goto bt
bL:c0=7
goto bN
bq:da=7
goto bs
bH:dk=7
goto bJ
bC:if dn!=46{goto b
}
fv=int32(*_u8(a,uint32(dm)+1))
if fv!=0{goto b
}
goto bD
bE:fx= *_i32(a,uint32(l4))
fy=0
*_u8(a,uint32(fx))=uint8(fy)
goto bF
aK:fE= *_i32(a,uint32(l4))
fF=0
*_u8(a,uint32(fE))=uint8(fF)
goto aL
a4:fJ= *_i32(a,uint32(l4))
fK=0
*_u8(a,uint32(fJ))=uint8(fK)
goto a5
a2:fO= *_i32(a,uint32(l4))
fP=0
*_u8(a,uint32(fO))=uint8(fP)
goto a3
aM:dq=7
goto aN
ax:fS=Fn25197(m,l0,e,o)
a=m.M
fT=m.ExcPending
if fT!=0{goto a
}
aB=fS
goto n
bO:O=0
*_i64(a,uint32(f)+24)=O
*_i64(a,uint32(f)+16)=O
*_i64(a,uint32(f)+8)=O
*_i64(a,uint32(f))=O
aw=8390803
ax=av
bP:ds=f+int32(uint32(ax)>>3)&28
fY= *_i32(a,uint32(ds))
dt=1
*_i32(a,uint32(ds))=int32(int64(fY)|int64(dt<<(uint(ax)%32)))
du=int32(*_u8(a,uint32(aw)))
if du!=0{aw=aw+dt
ax=du
goto bP
}
dv=int32(*_u8(a,uint32(e)))
if dv==0{L=e
goto f
}
ay=e
az=dv
bQ:fZ= *_i32(a,uint32(f+int32(uint32(az)>>3)&28))
if int32(uint32(fZ)>>(uint(az)%32))&1!=0{L=ay
goto f
}
aA=ay+1
dw=int32(*_u8(a,uint32(aA)))
if dw!=0{ay=aA
az=dw
goto bQ
}
L=aA
goto f
ay:fW=int32(*(*uint8)(unsafe.Add(a,_consts[43])))
if fW!=0{goto bO
}
goto az
aA:dx=o+e
f0=int32(*_u8(a,uint32(dx-1)))
if f0!=46{goto o
}
f1=int32(*_u8(a,uint32(dx-2)))
if f1!=46{goto o
}
N=au
goto g
}
func Fn25312(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var eF,E,cB,eG,eH,cC,eI,i,eJ,F,eK,j,bl,cD,an,cE int32
var bm,ao,I,J,ac,cF,cG,ap,cH,bn,bo,bp,bq,aq,br,cI int32
var eL,ar,eM,cJ,f,bs,x,k,cK,cL,r,o,eN,bt,as,cM int32
var eO,bu,at,cN,eP,bv,au,cO,eQ,cP,bw,bx,cQ,av,ad,eR int32
var by,aw,eS,bz,ax,eT,bA,ay,eU,cR,bB,cS,az,aA,K,L int32
var N,eV,cT,cU,t,u,y,ae,eW,bC,cV,bD,cW,O,P,aB int32
var aC,aD,cX,aE,cY,aF,bE,bF,aG,bG,bH,cZ,eX,C,aH,Q int32
var af,eY,G,R,bI,c0,bJ,aI,aJ,aK,c1,c2,eZ,aL,c3,e0 int32
var c4,e1,c5,e2,bK,bL,bM,c6,aM,e3,e4,bN,c7,c,S,e5 int32
var l,bO,c8,aN,c9,bP,aO,T,U,ag,da,db,aP,dc,bQ,bR int32
var bS,bT,aQ,bU,dd,e6,aR,e7,de,g,bV,z,n,df,dg,s int32
var p,e8,bW,aS,dh,e9,bX,aT,di,fa,bY,aU,dj,fb,dk,bZ int32
var b0,dl,aV,ah,fc,b1,aW,fd,b2,aX,fe,b3,aY,ff,dm,b4 int32
var dn,aZ,a0,V,W,X,fg,do,dp,v,w,A,ai,fh,b5,dq int32
var b6,dr,Y,Z,a1,a2,a3,ds,a4,dt,a5,b7,b8,a6,b9,ca int32
var du,fi,D,a7,aa,aj,fj,H,ab,cb,dv,cc,a8,a9,ba,dw int32
var dx,fk,bb,dy,fl,dz,fm,dA,fn,cd,ce,cf,dB,bc,fo,fp int32
var cg,dC,d,dD,fq,ch,ci,fr,dE,ak,dF,fs,cj,ft,fu,ck int32
var bd,cl,fv,fw,fx,cm,fy,fz,fA,b,dG,cn,co,dH,fB,fC int32
var dI,fD,dJ,fE,fF,fG,fH,fI,fJ,fK,fL,al,dK,dL,fM,fN int32
var cp,dM,fO,fP,cq,dN,fQ,fR,dO,dP,am,be,cr,fS,fT,fU int32
var bf,dQ,dR,fV,fW,dS,fX,dT,dU,dV,fY,dW,dX,fZ,dY,dZ int32
var f0,d0,d1,f1,d2,d3,f2,d4,d5,f3,f4,f5,d6,f6,f7,d7 int32
var f8,f9,d8,ga,gb,d9,gc,ea,eb,gd,ec,ed,ge,ee,ef,gf int32
var cs,gg,eg,gh,B,eh,gi,h,bg,ei,ct,gj,gk,gl,gm,gn int32
var cu,bh,ej,cv,gp,gq,gr,gs,gt,cw,bi,gu,ek,gv,gw,gx int32
var el,gy,cx,gz,em,gA,en,eo,gB,ep,gC,cy,gD,eq,gE,er int32
var es,gF,cz,et,gG,eu,gH,cA,gI,ev,gJ,ew,ex,gK,q,ey int32
var gL,ez,gM,gN,eA,eB,gO,bj,gP,gQ,e,gR,eC,gS,gT,gU int32
var gV,gW,gX,gY,gZ,g0,bk int32
var eD,g1,g2,eE,g3,g4 int64
eF=m.G0
E=eF-16
m.G0=E
cB=2
if l0==0{bk=cB
goto x
}
if l1==0{bk=cB
goto x
}
eG=3
*_u8(a,uint32(l0)+20)=uint8(eG)
Fn24797(m,l0,l1)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
cC=l0+4
Fn24797(m,cC,l2)
a=m.M
eI=m.ExcPending
if eI!=0{goto a
}
i= *_i32(a,uint32(l1)+4)
if i==0{goto C
}
eJ=int32(*_u8(a,uint32(i)))
if eJ==0{goto C
}
F=0
eK=m.G0
j=eK-16
m.G0=j
switch F{case 0:goto Y
case 1:goto Z
default:c= -1
}
b:m.G0=j+16
if c==0{goto aa
}
dD=1
ab: *_i32(a,uint32(l0)+16)=dD
D:fA=m.G0
b=fA-192
m.G0=b
dG=l0+12
cn=0
*_i32(a,uint32(dG))=cn
*_u8(a,uint32(b)+171)=uint8(cn)
co=b+176
*_i32(a,uint32(co)+12)=10240
*_i32(a,uint32(co)+8)=cn
*_i64(a,uint32(co))=0
dH= *_i32(a,uint32(l0))
fB= *_i32(a,uint32(dH)+4)
fC=int32(*_u16(a,uint32(dH)+20))
*_i32(a,uint32(b)+164)=fC
*_i32(a,uint32(b)+160)=fB
dI=Fn25396(m,b+176,9094969,b+160)
a=m.M
fD=m.ExcPending
if fD!=0{goto a
}
if dI!=0{e=dI
goto d
}
dJ=int32(*_u8(a,uint32(l0)+20))
switch dJ-3{case 0:goto ac
case 1:goto ad
case 2:goto ae
case 3:goto af
default:}
*_i32(a,uint32(b)+144)=dJ
fK=Fn25396(m,b+176,9095462,b+144)
a=m.M
fL=m.ExcPending
if fL!=0{goto a
}
al=fK
y:if al!=0{e=al
goto d
}
ac:dK=int32(*_u8(a,uint32(l3)+78))
if dK&1==0{goto ag
}
cp=dK
ah:if cp&2==0{goto ai
}
cq=cp
aj:if cq&4!=0{goto ak
}
dO=cq
al:dP=3
if dO&dP==dP{goto z
}
am= *_i32(a,uint32(l0)+4)
if am==0{goto z
}
be= *_i32(a,uint32(l0))
cr=0
if be==am{goto am
}
if be==0{bf=cr
goto A
}
if am==0{bf=cr
goto A
}
fS= *_i32(a,uint32(be))
fT= *_i32(a,uint32(am))
if fS!=fT{bf=cr
goto A
}
fU=Fn24799(m,be,am)
a=m.M
bf=fU
A:dQ=bf
an:if dQ!=0{goto z
}
dR= *_i32(a,uint32(l0)+4)
fV= *_i32(a,uint32(dR)+4)
fW=int32(*_u16(a,uint32(dR)+20))
*_i32(a,uint32(b)+132)=fW
*_i32(a,uint32(b)+128)=fV
dS=Fn25396(m,b+176,8444838,b+128)
a=m.M
fX=m.ExcPending
if fX!=0{goto a
}
if dS!=0{e=dS
goto d
}
z:dT=int32(*_u8(a,uint32(l3)+77))
dU= *_i32(a,uint32(l3)+72)
if dT|dU!=0{goto ao
}
ap:dW=int32(*_u8(a,uint32(l3)+76))
if dW!=0{goto aq
}
ar:dY= *_i32(a,uint32(l3)+16)
if dY!=0{goto as
}
at:d0= *_i32(a,uint32(l3)+20)
if d0!=0{goto au
}
av:d2= *_i32(a,uint32(l3)+68)
if d2!=0{goto aw
}
ax:d4= *_i32(a,uint32(l3)+24)
if d4!=0{goto ay
}
az:f4=int32(*_u8(a,uint32(l3)+78))
if f4&1==0{goto E
}
f5= *_i32(a,uint32(l3)+4)
d6=Fn25346(m,b+176,9332305,f5,b+171)
a=m.M
f6=m.ExcPending
if f6!=0{goto a
}
if d6!=0{e=d6
goto d
}
f7= *_i32(a,uint32(l3))
d7=Fn25346(m,b+176,8827462,f7,b+171)
a=m.M
f8=m.ExcPending
if f8!=0{goto a
}
if d7!=0{e=d7
goto d
}
f9= *_i32(a,uint32(l3)+32)
d8=Fn25346(m,b+176,9257274,f9,b+171)
a=m.M
ga=m.ExcPending
if ga!=0{goto a
}
if d8!=0{e=d8
goto d
}
gb= *_i32(a,uint32(l3)+8)
d9=Fn25346(m,b+176,8655762,gb,b+171)
a=m.M
gc=m.ExcPending
if gc!=0{goto a
}
if d9!=0{e=d9
goto d
}
ea= *_i32(a,uint32(l3)+56)
if ea!=0{goto aA
}
aB:ec= *_i32(a,uint32(l3)+60)
if ec==0{goto E
}
ed=Fn25347(m,b+176,9138129,ec)
a=m.M
ge=m.ExcPending
if ge!=0{goto a
}
if ed!=0{e=ed
goto d
}
E:ee= *_i32(a,uint32(l3)+52)
if ee!=0{goto aC
}
aD:cs= *_i32(a,uint32(l3)+28)
if cs==0{goto F
}
gg=int32(*_u8(a,uint32(cs)))
if gg==0{goto F
}
*_i32(a,uint32(b)+16)=cs
eg=Fn25396(m,b+176,8610187,b+16)
a=m.M
gh=m.ExcPending
if gh!=0{goto a
}
if eg!=0{e=eg
goto d
}
F:B=b+176
eh=b+171
gi=m.G0
h=gi-128
m.G0=h
bg= *_i32(a,uint32(l3)+12)
if bg==0{goto G
}
ei=int32(*_u8(a,uint32(bg)))
if ei==0{goto G
}
if ei!=47{goto aE
}
aF: *_i32(a,uint32(h)+68)=bg
*_i32(a,uint32(h)+64)=9185637
gk=Fn25396(m,B,8610180,h- -64)
a=m.M
gl=m.ExcPending
if gl!=0{goto a
}
cu=gk
aG:if cu!=0{q=cu
goto e
}
G:bh= *_i32(a,uint32(l3)+40)
if bh==0{goto H
}
ej=int32(*_u8(a,uint32(bh)))
if ej==0{goto H
}
if ej!=47{goto aH
}
aI: *_i32(a,uint32(h)+36)=bh
*_i32(a,uint32(h)+32)=9172489
gq=Fn25396(m,B,8610180,h+32)
a=m.M
gr=m.ExcPending
if gr!=0{goto a
}
cw=gq
aJ:if cw!=0{q=cw
goto e
}
H:bi= *_i32(a,uint32(l3)+64)
if bi==0{goto I
}
gu= *_i32(a,uint32(bi)+4)
if gu==0{goto I
}
*_i32(a,uint32(h)+16)=9138171
ek=Fn25396(m,B,9510123,h+16)
a=m.M
gv=m.ExcPending
if gv!=0{goto a
}
if ek!=0{q=ek
goto e
}
gw= *_i32(a,uint32(bi))
gx= *_i32(a,uint32(bi)+4)
el=Fn25063(m,h+96,gw,gx)
a=m.M
gy=m.ExcPending
if gy!=0{goto a
}
if el!=0{q=el
goto e
}
cx=0
aK:gz=int32(*_u8(a,uint32(h+96+cx)))
*_i32(a,uint32(h))=gz
em=Fn25396(m,B,8432604,h)
a=m.M
gA=m.ExcPending
if gA!=0{goto a
}
if em!=0{q=em
goto e
}
en=cx+1
if en!=32{cx=en
goto aK
}
I:eo= *_i32(a,uint32(l3)+36)
if eo==0{goto B
}
gB=int32(*_u8(a,uint32(eo)))
if gB==0{goto B
}
ep=Fn25395(m,B,9510254)
a=m.M
gC=m.ExcPending
if gC!=0{goto a
}
if ep!=0{q=ep
goto e
}
cy=0
aL:gD= *_i32(a,uint32(l3)+36)
eq=int32(*_u8(a,uint32(gD+cy)))
if eq==0{goto B
}
gE=int32(*_u8(a,uint32(eq)+uint32(_consts[44])))
*_u8(a,uint32(h)+96)=uint8(gE)
er=1
es=Fn25394(m,B,h+96,er)
a=m.M
gF=m.ExcPending
if gF!=0{goto a
}
if es==0{cy=cy+er
goto aL
}
q=es
e:m.G0=h+128
if q!=0{e=q
goto d
}
ey=2
if l4==0{e=ey
goto d
}
gL=int32(*_u8(a,uint32(l4)))
if gL==0{e=ey
goto d
}
*_i32(a,uint32(b))=l4
ez=Fn25396(m,b+176,8610232,b)
a=m.M
gM=m.ExcPending
if gM!=0{goto a
}
if ez!=0{e=ez
goto d
}
gN=int32(*_u8(a,uint32(b)+171))
if gN!=0{goto aM
}
eA=9284433
aN:eB=Fn25396(m,b+176,eA,0)
a=m.M
gO=m.ExcPending
if gO!=0{goto a
}
if eB!=0{e=eB
goto d
}
bj=b+176
gP= *_i32(a,uint32(bj)+4)
*_i32(a,uint32(b+172))=gP
gQ= *_i32(a,uint32(bj))
*_i32(a,uint32(bj))=0
*_i64(a,uint32(bj)+4)=0
*_i32(a,uint32(dG))=gQ
e=0
d:Fn25153(m,b+176)
a=m.M
gR=m.ExcPending
if gR!=0{goto a
}
m.G0=b+192
if e!=0{eC=e
goto J
}
bk=0
x:m.G0=E+16
return bk
a:return 0
J:Fn24796(m,l0)
a=m.M
gS=m.ExcPending
if gS!=0{goto a
}
Fn24796(m,cC)
a=m.M
gT=m.ExcPending
if gT!=0{goto a
}
gU= *_i32(a,uint32(l0)+8)
gV= *(*int32)(unsafe.Add(a,_consts[38]))
m.T0[gV].(func(*base.Module,int32))(m,gU)
a=m.M
gW=m.ExcPending
if gW!=0{goto a
}
*_i32(a,uint32(l0)+8)=0
gX= *_i32(a,uint32(l0)+12)
gY= *(*int32)(unsafe.Add(a,_consts[38]))
m.T0[gY].(func(*base.Module,int32))(m,gX)
a=m.M
gZ=m.ExcPending
if gZ!=0{goto a
}
g0=0
*_u8(a,uint32(l0)+20)=uint8(g0)
*_i64(a,uint32(l0)+12)=0
bk=eC
goto x
K:ci=Fn37997(m,ch)
a=m.M
if ci!=0{goto aO
}
ak=0
aP:dF=1
fs= *(*int32)(unsafe.Add(a,_consts[45]))
cj=m.T0[fs].(func(*base.Module,int32,int32)int32)(m,dF,ak+dF)
a=m.M
ft=m.ExcPending
if ft!=0{goto a
}
*_i32(a,uint32(l0)+8)=cj
if cj==0{goto aQ
}
fu= *_i32(a,uint32(l1)+4)
if ak==0{goto L
}
ck=cj
bd=fu
cl=ak-1
aR:fv=int32(*_u8(a,uint32(bd)))
fw=int32(*_u8(a,uint32(fv)+uint32(_consts[42])))
*_u8(a,uint32(ck))=uint8(fw)
fx=int32(*_u8(a,uint32(bd)))
if fx==0{goto L
}
cm=1
if cl!=0{ck=ck+cm
bd=bd+cm
cl=cl-cm
goto aR
}
L:fy= *_i32(a,uint32(l0)+8)
fz=0
*_u8(a,uint32(fy+ak))=uint8(fz)
goto D
C: *_i32(a,uint32(l0)+16)=0
ch=i
goto K
aS: *_i32(a,uint32(l0)+16)=0
fq= *_i32(a,uint32(l1)+4)
ch=fq
goto K
Z:eD=0
*_i64(a,uint32(j)+8)=eD
*_i64(a,uint32(j))=eD
ar=int32(*_u8(a,uint32(i)))
if ar==0{c=ar
goto b
}
if ar==58{goto aT
}
cJ=i
aU:f=cJ
bs=ar
x=F
k=F
aV:cK=255
cL=bs&cK
r=x+j
if uint32((bs-48)&cK)<10{goto M
}
o=0
switch cL-46{case 0:t=o
u=f
y=k
goto f
default:c=o
goto b
case 12:goto aW
case 19,20,21,22,23,24,51,52,53,54,55,56:goto M
}
Y:bl=0
*_u8(a,uint32(j))=uint8(bl)
cD=int32(*_u8(a,uint32(i)))
if cD==bl{c=bl
goto b
}
an=cD
cE=F
bm=i+1
ao=F
I=j
J=F
aX:if uint32((an-48)&255)<=9{goto aY
}
bn=0
if an&255!=46{c=bn
goto b
}
if ao==0{c=bn
goto b
}
if J==4{c=bn
goto b
}
bo=0
*_u8(a,uint32(I)+1)=uint8(bo)
bp=bo
bq=I+1
aq=J
br=bo
N:cI=int32(*_u8(a,uint32(bm)))
if cI!=0{an=cI
cE=bp
bm=bm+1
ao=br
I=bq
J=aq
goto aX
}
if aq<4{c=0
goto b
}
eL= *_i32(a,uint32(j))
*_i32(a,uint32(E))=eL
c=1
goto b
aY:ac=0
cF=cE&255
if base.B2i32(cF==ac)&base.B2i32(ao!=ac)!=0{c=ac
goto b
}
cG=255
ap=cF*10+an&cG-48
if uint32(cG)<uint32(ap){c=ac
goto b
}
*_u8(a,uint32(I))=uint8(ap)
if ao!=0{bp=ap
bq=I
aq=J
br=1
goto N
}
if 3<J{c=ac
goto b
}
cH=1
bp=ap
bq=I
aq=J+cH
br=cH
goto N
p:g1= *_i64(a,uint32(j)+8)
*_i64(a,uint32(E)+8)=g1
g2= *_i64(a,uint32(j))
*_i64(a,uint32(E))=g2
c=1
goto b
j:c=0
goto b
aT:eM=int32(*_u8(a,uint32(i)+1))
if eM!=58{goto j
}
cJ=i+1
goto aU
q:if R!=0{goto aZ
}
if G==16{goto p
}
goto j
a0:G=x
R=x+j
goto q
k:if 14<uint32(x){goto j
}
eY=int32(uint32(Q)>>8)
*_u8(a,uint32(r))=uint8(eY)
*_u8(a,uint32(r+1))=uint8(Q)
G=x+2
R=af
goto q
r:Q=aH
af=r
goto k
f:if 12<uint32(x){c=t
goto b
}
ae=0
eW=m.G0
bC=eW-16
*_u8(a,uint32(bC)+12)=uint8(ae)
cV=int32(*_u8(a,uint32(u)))
if cV==ae{C=ae
goto h
}
bD=u+1
cW=ae
O=ae
P=bC+12
aB=F
aC=cV
a1:if uint32((aC-48)&255)<=9{goto a2
}
aF=0
if aB==aF{C=aF
goto h
}
if aC!=46{C=aF
goto h
}
if O==4{C=aF
goto h
}
bE=0
*_u8(a,uint32(P)+1)=uint8(bE)
bF=bE
aG=O
bG=P+1
bH=bE
O:cZ=int32(*_u8(a,uint32(bD)))
if cZ!=0{bD=bD+1
cW=bF
O=aG
P=bG
aB=bH
aC=cZ
goto a1
}
if aG<4{C=0
goto h
}
eX= *_i32(a,uint32(bC)+12)
*_i32(a,uint32(r))=eX
C=1
h:if C==0{c=t
goto b
}
G=x+4
R=y
goto q
a3:if cS!=46{c=o
goto b
}
t=o
u=ad
y=r
goto f
l:if 14<uint32(x){goto j
}
eV=int32(uint32(K)>>8)
*_u8(a,uint32(r))=uint8(eV)
*_u8(a,uint32(r+1))=uint8(K)
cT=x+2
cU=int32(*_u8(a,uint32(L)))
if cU!=0{f=L
bs=cU
x=cT
k=N
goto aV
}
G=cT
R=N
goto q
aW:if k!=0{c=o
goto b
}
av=int32(*_u8(a,uint32(f)+1))
if av==0{goto a0
}
ad=f+1
if uint32((av-48)&255)<10{goto P
}
switch av&255-46{case 0:t=o
u=ad
y=r
goto f
default:c=o
goto b
case 19,20,21,22,23,24,51,52,53,54,55,56:goto P
}
M:eN=int32(*_u8(a,uint32(cL)+uint32(_consts[40])))
bt=eN&15
as=int32(*_u8(a,uint32(f)+1))
if as==0{Q=bt
af=k
goto k
}
if uint32((as-48)&255)<10{goto a4
}
cM=0
switch as&255-46{case 0:t=cM
u=f
y=k
goto f
default:c=cM
goto b
case 12:K=bt
L=f+2
N=k
goto l
case 19,20,21,22,23,24,51,52,53,54,55,56:}
a4:eO=int32(*_u8(a,uint32(as)+uint32(_consts[40])))
bu=eO&15|bt<<4
at=int32(*_u8(a,uint32(f)+2))
if at==0{Q=bu
af=k
goto k
}
if uint32((at-48)&255)<10{goto a5
}
cN=0
switch at&255-46{case 0:t=cN
u=f
y=k
goto f
default:c=cN
goto b
case 12:K=bu
L=f+3
N=k
goto l
case 19,20,21,22,23,24,51,52,53,54,55,56:}
a5:eP=int32(*_u8(a,uint32(at)+uint32(_consts[40])))
bv=eP&15|bu<<4
au=int32(*_u8(a,uint32(f)+3))
if au==0{Q=bv
af=k
goto k
}
if uint32((au-48)&255)<10{goto a6
}
cO=0
switch au&255-46{case 0:t=cO
u=f
y=k
goto f
default:c=cO
goto b
case 12:K=bv
L=f+4
N=k
goto l
case 19,20,21,22,23,24,51,52,53,54,55,56:}
a6:eQ=int32(*_u8(a,uint32(au)+uint32(_consts[40])))
cP=eQ&15|bv<<4
bw=int32(*_u8(a,uint32(f)+4))
if bw==0{Q=cP
af=k
goto k
}
bx=0
if uint32((bw-48)&255)<10{c=bx
goto b
}
cQ=bw&255
if cQ==58{goto a7
}
if cQ==46{t=bx
u=f
y=k
goto f
}
c=bx
goto b
a7:K=cP
L=f+5
N=k
goto l
P:eR=int32(*_u8(a,uint32(av)+uint32(_consts[40])))
by=eR&15
aw=int32(*_u8(a,uint32(f)+2))
if aw==0{aH=by
goto r
}
if uint32((aw-48)&255)<10{goto Q
}
switch aw&255-46{case 0:t=o
u=ad
y=r
goto f
default:c=o
goto b
case 12:goto a8
case 19,20,21,22,23,24,51,52,53,54,55,56:goto Q
}
s:K=az
L=aA
N=r
goto l
a8:az=by
aA=f+3
goto s
Q:eS=int32(*_u8(a,uint32(aw)+uint32(_consts[40])))
bz=eS&15|by<<4
ax=int32(*_u8(a,uint32(f)+3))
if ax==0{aH=bz
goto r
}
if uint32((ax-48)&255)<10{goto a9
}
switch ax&255-46{case 0:t=o
u=ad
y=r
goto f
default:c=o
goto b
case 12:goto ba
case 19,20,21,22,23,24,51,52,53,54,55,56:}
a9:eT=int32(*_u8(a,uint32(ax)+uint32(_consts[40])))
bA=eT&15|bz<<4
ay=int32(*_u8(a,uint32(f)+4))
if ay==0{aH=bA
goto r
}
if uint32((ay-48)&255)<10{goto R
}
switch ay&255-46{case 0:t=o
u=ad
y=r
goto f
default:c=o
goto b
case 12:goto bb
case 19,20,21,22,23,24,51,52,53,54,55,56:goto R
}
ba:az=bz
aA=f+4
goto s
R:eU=int32(*_u8(a,uint32(ay)+uint32(_consts[40])))
cR=eU&15|bA<<4
bB=int32(*_u8(a,uint32(f)+5))
if bB==0{aH=cR
goto r
}
if uint32((bB-48)&255)<10{c=o
goto b
}
cS=bB&255
if cS!=58{goto a3
}
az=cR
aA=f+6
goto s
bb:az=bA
aA=f+5
goto s
a2:aD=0
cX=cW&255
if aB&base.B2i32(cX==aD)!=0{C=aD
goto h
}
aE=aC+cX*10-48
if 255<uint32(aE){C=aD
goto h
}
*_u8(a,uint32(P))=uint8(aE)
if aB!=0{bF=aE
aG=O
bG=P
bH=1
goto O
}
if 3<O{C=aD
goto h
}
cY=1
bF=aE
aG=O+cY
bG=P
bH=cY
goto O
aZ:if G==16{goto j
}
bI=G+j-R
if bI<=0{goto p
}
c0=bI&3
bJ=G+j
if uint32(R-bJ)<=4294967292{goto bc
}
bL=1
bd:bM=j-bL+16
c6=c0
aM=bJ-bL
be:e3=int32(*_u8(a,uint32(aM)))
*_u8(a,uint32(bM))=uint8(e3)
e4=0
*_u8(a,uint32(aM))=uint8(e4)
bN=1
c7=c6-bN
if c7!=0{bM=bM-bN
c6=c7
aM=aM-bN
goto be
}
goto p
bc:aI= -1
bf:aJ=aI+j
aK=aI+(bJ-4)
c1=4
c2=aK+c1
eZ=int32(*_u8(a,uint32(c2)))
*_u8(a,uint32(aJ+16))=uint8(eZ)
aL=0
*_u8(a,uint32(c2))=uint8(aL)
c3=aK+3
e0=int32(*_u8(a,uint32(c3)))
*_u8(a,uint32(aJ+15))=uint8(e0)
*_u8(a,uint32(c3))=uint8(aL)
c4=aK+2
e1=int32(*_u8(a,uint32(c4)))
*_u8(a,uint32(aJ+14))=uint8(e1)
*_u8(a,uint32(c4))=uint8(aL)
c5=aK+1
e2=int32(*_u8(a,uint32(c5)))
*_u8(a,uint32(aJ+13))=uint8(e2)
*_u8(a,uint32(c5))=uint8(aL)
bK=aI-c1
if bI&2147483644+bK!= -1{aI=bK
goto bf
}
if c0==0{goto p
}
bL=0-bK
goto bd
aa:S=0
e5=m.G0
l=e5-16
m.G0=l
switch int32(1){case 0:goto bg
case 1:goto bh
default:d= -1
}
c:m.G0=l+16
if d==0{goto aS
}
dD=2
goto ab
bh:eE=0
*_i64(a,uint32(l)+8)=eE
*_i64(a,uint32(l))=eE
aR=int32(*_u8(a,uint32(i)))
if aR==0{d=aR
goto c
}
if aR==58{goto bi
}
de=i
bj:g=de
bV=aR
z=S
n=S
bk:df=255
dg=bV&df
s=z+l
if uint32((bV-48)&df)<10{goto S
}
p=0
switch dg-46{case 0:v=p
w=g
A=n
goto g
default:d=p
goto c
case 12:goto bl
case 19,20,21,22,23,24,51,52,53,54,55,56:goto S
}
bg:bO=0
*_u8(a,uint32(l))=uint8(bO)
c8=int32(*_u8(a,uint32(i)))
if c8==bO{d=bO
goto c
}
aN=c8
c9=S
bP=i+1
aO=S
T=l
U=S
bm:if uint32((aN-48)&255)<=9{goto bn
}
bQ=0
if aN&255!=46{d=bQ
goto c
}
if aO==0{d=bQ
goto c
}
if U==4{d=bQ
goto c
}
bR=0
*_u8(a,uint32(T)+1)=uint8(bR)
bS=bR
bT=T+1
aQ=U
bU=bR
T:dd=int32(*_u8(a,uint32(bP)))
if dd!=0{aN=dd
c9=bS
bP=bP+1
aO=bU
T=bT
U=aQ
goto bm
}
if aQ<4{d=0
goto c
}
e6= *_i32(a,uint32(l))
*_i32(a,uint32(E))=e6
d=1
goto c
bn:ag=0
da=c9&255
if base.B2i32(da==ag)&base.B2i32(aO!=ag)!=0{d=ag
goto c
}
db=255
aP=da*10+aN&db-48
if uint32(db)<uint32(aP){d=ag
goto c
}
*_u8(a,uint32(T))=uint8(aP)
if aO!=0{bS=aP
bT=T
aQ=U
bU=1
goto T
}
if 3<U{d=ag
goto c
}
dc=1
bS=aP
bT=T
aQ=U+dc
bU=dc
goto T
t:g3= *_i64(a,uint32(l)+8)
*_i64(a,uint32(E)+8)=g3
g4= *_i64(a,uint32(l))
*_i64(a,uint32(E))=g4
d=1
goto c
m:d=0
goto c
bi:e7=int32(*_u8(a,uint32(i)+1))
if e7!=58{goto m
}
de=i+1
goto bj
u:if ab!=0{goto bo
}
if H==16{goto t
}
goto m
bp:H=z
ab=z+l
goto u
n:if 14<uint32(z){goto m
}
fj=int32(uint32(aa)>>8)
*_u8(a,uint32(s))=uint8(fj)
*_u8(a,uint32(s+1))=uint8(aa)
H=z+2
ab=aj
goto u
v:aa=a7
aj=s
goto n
g:if 12<uint32(z){d=v
goto c
}
ai=0
fh=m.G0
b5=fh-16
*_u8(a,uint32(b5)+12)=uint8(ai)
dq=int32(*_u8(a,uint32(w)))
if dq==ai{D=ai
goto i
}
b6=w+1
dr=ai
Y=ai
Z=b5+12
a1=S
a2=dq
bq:if uint32((a2-48)&255)<=9{goto br
}
a5=0
if a1==a5{D=a5
goto i
}
if a2!=46{D=a5
goto i
}
if Y==4{D=a5
goto i
}
b7=0
*_u8(a,uint32(Z)+1)=uint8(b7)
b8=b7
a6=Y
b9=Z+1
ca=b7
U:du=int32(*_u8(a,uint32(b6)))
if du!=0{b6=b6+1
dr=b8
Y=a6
Z=b9
a1=ca
a2=du
goto bq
}
if a6<4{D=0
goto i
}
fi= *_i32(a,uint32(b5)+12)
*_i32(a,uint32(s))=fi
D=1
i:if D==0{d=v
goto c
}
H=z+4
ab=A
goto u
bs:if dn!=46{d=p
goto c
}
v=p
w=ah
A=s
goto g
o:if 14<uint32(z){goto m
}
fg=int32(uint32(V)>>8)
*_u8(a,uint32(s))=uint8(fg)
*_u8(a,uint32(s+1))=uint8(V)
do=z+2
dp=int32(*_u8(a,uint32(W)))
if dp!=0{g=W
bV=dp
z=do
n=X
goto bk
}
H=do
ab=X
goto u
bl:if n!=0{d=p
goto c
}
aV=int32(*_u8(a,uint32(g)+1))
if aV==0{goto bp
}
ah=g+1
if uint32((aV-48)&255)<10{goto V
}
switch aV&255-46{case 0:v=p
w=ah
A=s
goto g
default:d=p
goto c
case 19,20,21,22,23,24,51,52,53,54,55,56:goto V
}
S:e8=int32(*_u8(a,uint32(dg)+uint32(_consts[40])))
bW=e8&15
aS=int32(*_u8(a,uint32(g)+1))
if aS==0{aa=bW
aj=n
goto n
}
if uint32((aS-48)&255)<10{goto bt
}
dh=0
switch aS&255-46{case 0:v=dh
w=g
A=n
goto g
default:d=dh
goto c
case 12:V=bW
W=g+2
X=n
goto o
case 19,20,21,22,23,24,51,52,53,54,55,56:}
bt:e9=int32(*_u8(a,uint32(aS)+uint32(_consts[40])))
bX=e9&15|bW<<4
aT=int32(*_u8(a,uint32(g)+2))
if aT==0{aa=bX
aj=n
goto n
}
if uint32((aT-48)&255)<10{goto bu
}
di=0
switch aT&255-46{case 0:v=di
w=g
A=n
goto g
default:d=di
goto c
case 12:V=bX
W=g+3
X=n
goto o
case 19,20,21,22,23,24,51,52,53,54,55,56:}
bu:fa=int32(*_u8(a,uint32(aT)+uint32(_consts[40])))
bY=fa&15|bX<<4
aU=int32(*_u8(a,uint32(g)+3))
if aU==0{aa=bY
aj=n
goto n
}
if uint32((aU-48)&255)<10{goto bv
}
dj=0
switch aU&255-46{case 0:v=dj
w=g
A=n
goto g
default:d=dj
goto c
case 12:V=bY
W=g+4
X=n
goto o
case 19,20,21,22,23,24,51,52,53,54,55,56:}
bv:fb=int32(*_u8(a,uint32(aU)+uint32(_consts[40])))
dk=fb&15|bY<<4
bZ=int32(*_u8(a,uint32(g)+4))
if bZ==0{aa=dk
aj=n
goto n
}
b0=0
if uint32((bZ-48)&255)<10{d=b0
goto c
}
dl=bZ&255
if dl==58{goto bw
}
if dl==46{v=b0
w=g
A=n
goto g
}
d=b0
goto c
bw:V=dk
W=g+5
X=n
goto o
V:fc=int32(*_u8(a,uint32(aV)+uint32(_consts[40])))
b1=fc&15
aW=int32(*_u8(a,uint32(g)+2))
if aW==0{a7=b1
goto v
}
if uint32((aW-48)&255)<10{goto W
}
switch aW&255-46{case 0:v=p
w=ah
A=s
goto g
default:d=p
goto c
case 12:goto bx
case 19,20,21,22,23,24,51,52,53,54,55,56:goto W
}
w:V=aZ
W=a0
X=s
goto o
bx:aZ=b1
a0=g+3
goto w
W:fd=int32(*_u8(a,uint32(aW)+uint32(_consts[40])))
b2=fd&15|b1<<4
aX=int32(*_u8(a,uint32(g)+3))
if aX==0{a7=b2
goto v
}
if uint32((aX-48)&255)<10{goto by
}
switch aX&255-46{case 0:v=p
w=ah
A=s
goto g
default:d=p
goto c
case 12:goto bz
case 19,20,21,22,23,24,51,52,53,54,55,56:}
by:fe=int32(*_u8(a,uint32(aX)+uint32(_consts[40])))
b3=fe&15|b2<<4
aY=int32(*_u8(a,uint32(g)+4))
if aY==0{a7=b3
goto v
}
if uint32((aY-48)&255)<10{goto X
}
switch aY&255-46{case 0:v=p
w=ah
A=s
goto g
default:d=p
goto c
case 12:goto bA
case 19,20,21,22,23,24,51,52,53,54,55,56:goto X
}
bz:aZ=b2
a0=g+4
goto w
X:ff=int32(*_u8(a,uint32(aY)+uint32(_consts[40])))
dm=ff&15|b3<<4
b4=int32(*_u8(a,uint32(g)+5))
if b4==0{a7=dm
goto v
}
if uint32((b4-48)&255)<10{d=p
goto c
}
dn=b4&255
if dn!=58{goto bs
}
aZ=dm
a0=g+6
goto w
bA:aZ=b3
a0=g+5
goto w
br:a3=0
ds=dr&255
if a1&base.B2i32(ds==a3)!=0{D=a3
goto i
}
a4=a2+ds*10-48
if 255<uint32(a4){D=a3
goto i
}
*_u8(a,uint32(Z))=uint8(a4)
if a1!=0{b8=a4
a6=Y
b9=Z
ca=1
goto U
}
if 3<Y{D=a3
goto i
}
dt=1
b8=a4
a6=Y+dt
b9=Z
ca=dt
goto U
bo:if H==16{goto m
}
cb=H+l-ab
if cb<=0{goto t
}
dv=cb&3
cc=H+l
if uint32(ab-cc)<=4294967292{goto bB
}
ce=1
bC:cf=l-ce+16
dB=dv
bc=cc-ce
bD:fo=int32(*_u8(a,uint32(bc)))
*_u8(a,uint32(cf))=uint8(fo)
fp=0
*_u8(a,uint32(bc))=uint8(fp)
cg=1
dC=dB-cg
if dC!=0{cf=cf-cg
dB=dC
bc=bc-cg
goto bD
}
goto t
bB:a8= -1
bE:a9=a8+l
ba=a8+(cc-4)
dw=4
dx=ba+dw
fk=int32(*_u8(a,uint32(dx)))
*_u8(a,uint32(a9+16))=uint8(fk)
bb=0
*_u8(a,uint32(dx))=uint8(bb)
dy=ba+3
fl=int32(*_u8(a,uint32(dy)))
*_u8(a,uint32(a9+15))=uint8(fl)
*_u8(a,uint32(dy))=uint8(bb)
dz=ba+2
fm=int32(*_u8(a,uint32(dz)))
*_u8(a,uint32(a9+14))=uint8(fm)
*_u8(a,uint32(dz))=uint8(bb)
dA=ba+1
fn=int32(*_u8(a,uint32(dA)))
*_u8(a,uint32(a9+13))=uint8(fn)
*_u8(a,uint32(dA))=uint8(bb)
cd=a8-dw
if cb&2147483644+cd!= -1{a8=cd
goto bE
}
if dv==0{goto t
}
ce=0-cd
goto bC
aO:fr=int32(*_u8(a,uint32(ci+ch-1)))
dE=ci-base.B2i32(fr==46)
if 65534<uint32(dE){goto D
}
ak=dE
goto aP
aQ:eC=27
goto J
af:fI=Fn25395(m,b+176,9174224)
a=m.M
fJ=m.ExcPending
if fJ!=0{goto a
}
al=fI
goto y
ae:fG=Fn25395(m,b+176,9321640)
a=m.M
fH=m.ExcPending
if fH!=0{goto a
}
al=fG
goto y
ad:fE=Fn25395(m,b+176,9240191)
a=m.M
fF=m.ExcPending
if fF!=0{goto a
}
al=fE
goto y
ag:dL=Fn25395(m,b+176,9233271)
a=m.M
fM=m.ExcPending
if fM!=0{goto a
}
if dL!=0{e=dL
goto d
}
fN=int32(*_u8(a,uint32(l3)+78))
cp=fN
goto ah
ai:dM=Fn25395(m,b+176,9182361)
a=m.M
fO=m.ExcPending
if fO!=0{goto a
}
if dM!=0{e=dM
goto d
}
fP=int32(*_u8(a,uint32(l3)+78))
cq=fP
goto aj
ak:dN=Fn25395(m,b+176,9205578)
a=m.M
fQ=m.ExcPending
if fQ!=0{goto a
}
if dN!=0{e=dN
goto d
}
fR=int32(*_u8(a,uint32(l3)+78))
dO=fR
goto al
am:dQ=1
goto an
ao: *_i32(a,uint32(b)+112)=dT
*_i32(a,uint32(b)+116)=int32(uint32(dU)>>16)
dV=Fn25396(m,b+176,8444824,b+112)
a=m.M
fY=m.ExcPending
if fY!=0{goto a
}
if dV!=0{e=dV
goto d
}
goto ap
aq: *_i32(a,uint32(b)+96)=dW
dX=Fn25396(m,b+176,8432956,b+96)
a=m.M
fZ=m.ExcPending
if fZ!=0{goto a
}
if dX!=0{e=dX
goto d
}
goto ar
as: *_i32(a,uint32(b)+80)=dY
dZ=Fn25396(m,b+176,8610221,b+80)
a=m.M
f0=m.ExcPending
if f0!=0{goto a
}
if dZ!=0{e=dZ
goto d
}
goto at
au: *_i32(a,uint32(b)+64)=d0
d1=Fn25396(m,b+176,8610241,b- -64)
a=m.M
f1=m.ExcPending
if f1!=0{goto a
}
if d1!=0{e=d1
goto d
}
goto av
aw: *_i32(a,uint32(b)+48)=d2
d3=Fn25396(m,b+176,8610210,b+48)
a=m.M
f2=m.ExcPending
if f2!=0{goto a
}
if d3!=0{e=d3
goto d
}
goto ax
ay: *_i32(a,uint32(b)+32)=d4
d5=Fn25396(m,b+176,8610198,b+32)
a=m.M
f3=m.ExcPending
if f3!=0{goto a
}
if d5!=0{e=d5
goto d
}
goto az
aA:eb=Fn25347(m,b+176,9138140,ea)
a=m.M
gd=m.ExcPending
if gd!=0{goto a
}
if eb!=0{e=eb
goto d
}
goto aB
aC:ef=Fn25347(m,b+176,9138120,ee)
a=m.M
gf=m.ExcPending
if gf!=0{goto a
}
if ef!=0{e=ef
goto d
}
goto aD
bF: *_i32(a,uint32(h)+84)=ct
*_i32(a,uint32(h)+80)=9185637
gm=Fn25396(m,B,8610180,h+80)
a=m.M
gn=m.ExcPending
if gn!=0{goto a
}
Fn38023(m,ct)
a=m.M
cu=gm
goto aG
aE:ct=Fn37794(m,bg,0)
a=m.M
if ct!=0{goto bF
}
gj=1
*_u8(a,uint32(eh))=uint8(gj)
goto aF
bG: *_i32(a,uint32(h)+52)=cv
*_i32(a,uint32(h)+48)=9172489
gs=Fn25396(m,B,8610180,h+48)
a=m.M
gt=m.ExcPending
if gt!=0{goto a
}
Fn38023(m,cv)
a=m.M
cw=gs
goto aJ
aH:cv=Fn37794(m,bh,0)
a=m.M
if cv!=0{goto bG
}
gp=1
*_u8(a,uint32(eh))=uint8(gp)
goto aI
B:cz=0
et= *_i32(a,uint32(l3)+44)
if et==cz{q=cz
goto e
}
gG=int32(*_u8(a,uint32(et)))
if gG==0{q=cz
goto e
}
eu=Fn25395(m,B,9510249)
a=m.M
gH=m.ExcPending
if gH!=0{goto a
}
if eu!=0{q=eu
goto e
}
cA=0
bH:gI= *_i32(a,uint32(l3)+44)
ev=int32(*_u8(a,uint32(gI+cA)))
if ev==0{goto bI
}
gJ=int32(*_u8(a,uint32(ev)+uint32(_consts[44])))
*_u8(a,uint32(h)+96)=uint8(gJ)
ew=1
ex=Fn25394(m,B,h+96,ew)
a=m.M
gK=m.ExcPending
if gK!=0{goto a
}
if ex==0{cA=cA+ew
goto bH
}
q=ex
goto e
bI:q=0
goto e
aM:eA=9266018
goto aN
}
func Fn25617(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var bX,bY,bZ,e,ba,b0,b1,b2,b3,b4,b5,b6,b7,b8,b,u int32
var b9,ca,cb,bb,i,cc,aa,ak,v,ab,al,am,cd,bc,ac,G int32
var H,w,bd,an,ad,ce,cf,cg,ch,ci,cj,I,x,j,ck,cl int32
var cm,be,k,cn,ae,ao,y,af,ap,aq,co,cp,cq,cr,cs,ct int32
var cu,cv,bf,ar,as,at,au,bg,cw,cx,cy,cz,z,l,J,av int32
var cA,bh,aw,bi,ax,ay,bj,bk,bl,cB,A,B,cC,cD,az,cE int32
var cF,cG,ag,cH,cI,cJ,ah,aA,cK,cL,bm,bn,cM,g,cN,d int32
var aB,bo,K,aC,cO,bp,aD,bq,aE,aF,br,bs,aG,cP,aH,n int32
var cQ,cR,cS,bt,L,aI,cT,bu,aJ,bv,aK,aL,bw,bx,aM,cU int32
var aN,o,cV,cW,cX,N,cY,cZ,h,c0,c1,aO,c2,O,P,c3 int32
var by,c4,bz,c5,Q,c6,R,c7,bA,c8,bB,c9,S,da,p,db int32
var bC,dc,bD,dd,de,df,dg,dh,di,aP,dj,dk,dl,dm,dn,do int32
var C,dp,D,T,dq,dr,ds,ai,dt,du,dv,q,U,dw,c,V int32
var dx,f,bE,W,aQ,dy,bF,aR,bG,aS,aT,bH,bI,aU,dz,aV int32
var r,dA,dB,dC,bJ,X,aW,dD,bK,aX,bL,aY,aZ,bM,bN,a0 int32
var dE,a1,s,dF,dG,dH,dI,dJ,dK,dL,dM,bO,Y,a2,dN,bP int32
var a3,bQ,a4,a5,bR,bS,a6,dO,a7,t,dP,dQ,bT,dR,bU,bV int32
var dS,Z,dT,dU,dV,dW,a8,dX,dY,aj,dZ,d0,E,d1,d2,a9 int32
var bW,d3,F int32
var d4,d5,d6,d7,d8,d9,ea,eb,ec,ed,ee,ef,eg int64
_,_,_,_,_,_,_,_=b6,cR,cV,dk,dB,dF,dL,dP
bX=m.G0
bY=m.G4
if bX-bY<65536{goto z
}
bZ=m.G0
e=bZ-16
m.G0=e
ba=0
*_i32(a,uint32(e)+12)=ba
*_i32(a,uint32(e)+8)=ba
if l1!=0{goto A
}
B:if l0==0{goto C
}
if l2==0{goto n
}
b2=Fn37997(m,l2)
a=m.M
if 4294967290<uint32(b2-12){goto n
}
b3=Fn25714(m,l0,-14,9018184)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
F=b3
g:m.G0=e+16
return F
z:base.Wasm_trap_unreachable()
for{}
A: *_i32(a,uint32(l1))=0
goto B
C:b0=Fn25714(m,0,-14,9050870)
a=m.M
b1=m.ExcPending
if b1==0{F=b0
goto g
}
a:return 0
n:b5= *(*int32)(unsafe.Add(a,_consts[46]))
if b5==0{goto D
}
E:b8=m.G0
b=b8-128
m.G0=b
if l3==0{goto o
}
if l4==0{goto o
}
u=0
F:b9=0
*_u8(a,uint32(b))=uint8(b9)
if uint32(l4)<=uint32(u){goto G
}
bb=u+l3
i=0
H:cc=int32(*_u8(a,uint32(i+bb)))
switch cc-10{case 0,3:goto I
default:}
aa=i+1
ak=aa+u
if uint32(l4)<=uint32(ak){v=aa
ab=ak
goto p
}
if uint32(i)<126{i=aa
goto H
}
v=aa
ab=ak
p:if v==0{al=v
am=ab
goto q
}
base.MemoryCopy(m,b,bb,v)
al=v
am=ab
q:cd=0
*_u8(a,uint32(al+b))=uint8(cd)
bc=am+1
d4= *_i64(a,uint32(b))
d5= *_i64(a,uint32(b)+8)
d6= *_i64(a,uint32(b+16))
d7= *_i64(a,uint32(b+24))
d8=int64(*_u32(a,uint32(b+32)))
if d4^5135583711884815661|(d5^6002811564558667337)|(d6^4708031078342871123|(d7^3255356259806758228))|(d8^2960685)!=0{u=bc
goto F
}
ac=0
*_u8(a,uint32(b))=uint8(ac)
G=ac
H=ac
w=bc
bd=ac
J:if bd&255==0{goto K
}
an=Fn37997(m,b)
a=m.M
ad=an+G
if H!=0{goto L
}
ch= *_i32(a,uint32(l0)+4)
ci=m.T0[ch].(func(*base.Module,int32,int32)int32)(m,ad,l0)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
I=ci
M:if I==0{goto N
}
if an==0{x=ad
j=I
goto r
}
base.MemoryCopy(m,G+I,b,an)
x=ad
j=I
r:ck=0
*_u8(a,uint32(b))=uint8(ck)
if uint32(l4)<=uint32(w){goto O
}
be=w+l3
k=0
P:cn=int32(*_u8(a,uint32(k+be)))
switch cn-10{case 0,3:goto Q
default:}
ae=k+1
ao=ae+w
if uint32(l4)<=uint32(ao){y=ae
af=ao
goto s
}
if uint32(k)<126{k=ae
goto P
}
y=ae
af=ao
s:if y==0{ap=y
aq=af
goto t
}
base.MemoryCopy(m,b,be,y)
ap=y
aq=af
t:co=0
*_u8(a,uint32(ap+b))=uint8(co)
d9= *_i64(a,uint32(b))
ea= *_i64(a,uint32(b)+8)
eb= *_i64(a,uint32(b+16))
ec= *_i64(a,uint32(b+24))
ed=int64(*_u16(a,uint32(b+32)))
if d9^4921947503096311085|(ea^5211600789433241376)|(eb^4995689725513846816|(ec^3255307778453228320))|(ed^45)!=0{goto R
}
if j==0{goto S
}
cs=Fn25740(m,l0,l5,j,x,e+8)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
at=x
au=j
bg=cs
T:if at!=0{goto U
}
V:cw= *_i32(a,uint32(l0)+12)
m.T0[cw].(func(*base.Module,int32,int32))(m,au,l0)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
z=bg
j:m.G0=b+128
if z!=0{F=z
goto g
}
l= *_i32(a,uint32(e)+8)
J= -1
if l==0{A=J
goto h
}
av= *_i32(a,uint32(l)+8)
cA= *_i32(a,uint32(l))
bh=av+cA
aw= *_i32(a,uint32(l)+4)
bi=bh-aw
if uint32(bi)<4{A=J
goto h
}
if uint32(av)<uint32(bi){A=J
goto h
}
ax= *_i32(a,uint32(aw))
ay=aw+4
*_i32(a,uint32(l)+4)=ay
bj=bh-ay
if uint32(av)<uint32(bj){A=J
goto h
}
bk=8
bl=int32(uint32((ax^base.I32_rotr(ax,int32(16)))&-16711936)>>(uint(bk)%32))^base.I32_rotr(ax,bk)
if uint32(bj)<uint32(bl){A=J
goto h
}
*_i32(a,uint32(e+12))=ay
cB= *_i32(a,uint32(l)+4)
*_i32(a,uint32(l)+4)=cB+bl
A=0
h:if A==0{goto W
}
X:cC=Fn25714(m,l0,-14,9002659)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
F=cC
goto g
D:b6=28167996
b7= *(*int32)(unsafe.Add(a,_consts[46]))
*(*int32)(unsafe.Add(a,_consts[46]))=b7+1
goto E
o:cy=Fn25714(m,l0,-14,8845665)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
z=cy
goto j
G:ca=Fn25714(m,l0,-14,9002132)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
z=ca
goto j
I:if i!=0{v=i
ab=i+u
goto p
}
al=0
am=u
goto q
u:if ar==0{z=as
goto j
}
at=bf
au=ar
bg=as
goto T
N:cu=Fn25714(m,l0,-6,8846300)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
bf=G
ar=H
as=cu
goto u
K:x=G
j=H
goto r
L:ce= *_i32(a,uint32(l0)+8)
cf=m.T0[ce].(func(*base.Module,int32,int32,int32)int32)(m,H,ad,l0)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
I=cf
goto M
O:cl=Fn25714(m,l0,-14,8599559)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
bf=x
ar=j
as=cl
goto u
Q:if k!=0{y=k
af=k+w
goto s
}
ap=0
aq=w
goto t
R:cp=int32(*_u8(a,uint32(b)))
G=x
H=j
w=aq+1
bd=cp
goto J
S:cq=Fn25714(m,l0,-14,8845701)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
z=cq
goto j
U:base.MemoryFill(m,au,int32(0),at)
goto V
Y:az= -16
cE=Fn37990(m,9364121,B)
a=m.M
if cE==0{goto Z
}
ah=B
aA=az
aa:cK=Fn37990(m,8774276,ah)
a=m.M
if cK!=0{D=ah
T=aA
goto m
}
if l2==0{goto ab
}
bm=ah
bn=aA
ac:cM=Fn37990(m,8774276,l2)
a=m.M
if cM!=0{D=bm
T=bn
goto m
}
ab:g= *_i32(a,uint32(e)+8)
cN=m.G0
d=cN-32
m.G0=d
aB=0
*_i32(a,uint32(d)+20)=aB
*_i32(a,uint32(d)+16)=aB
bo=d+16
K= -1
if g==aB{n=K
goto b
}
aC= *_i32(a,uint32(g)+8)
cO= *_i32(a,uint32(g))
bp=aC+cO
aD= *_i32(a,uint32(g)+4)
bq=bp-aD
if uint32(bq)<4{n=K
goto b
}
if uint32(aC)<uint32(bq){n=K
goto b
}
aE= *_i32(a,uint32(aD))
aF=aD+4
*_i32(a,uint32(g)+4)=aF
br=bp-aF
if uint32(aC)<uint32(br){n=K
goto b
}
bs=8
aG=int32(uint32((aE^base.I32_rotr(aE,int32(16)))&-16711936)>>(uint(bs)%32))^base.I32_rotr(aE,bs)
if uint32(br)<uint32(aG){n=K
goto b
}
*_i32(a,uint32(d+28))=aF
cP= *_i32(a,uint32(g)+4)
*_i32(a,uint32(g)+4)=cP+aG
aH=0
if bo==aH{n=aH
goto b
}
*_i32(a,uint32(bo))=aG
n=aH
b:if n==0{goto ad
}
ae:cR=Fn25714(m,l0,-14,8824285)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
C= -1
i:m.G0=d+32
dp= *_i32(a,uint32(e)+12)
D=dp
T=C
m:dq=Fn37990(m,9149530,D)
a=m.M
if dq!=0{q=D
U=T
goto v
}
if l2!=0{goto af
}
ag:ds= *_i32(a,uint32(e)+8)
ai=0
dt=Fn25619(m,l0,ds,ai,ai,ai,ai,l1)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
dv= *_i32(a,uint32(e)+12)
q=dv
U=dt
v:dw=Fn37990(m,8774303,q)
a=m.M
if dw==0{goto ah
}
dT=Fn37997(m,q)
a=m.M
if dT!=19{E=U
goto k
}
dU=Fn37990(m,q,9375740)
a=m.M
if dU==0{a8=415
goto w
}
dV=Fn37990(m,q,9390208)
a=m.M
if dV==0{a8=715
goto w
}
dW=Fn37990(m,q,9422859)
a=m.M
if dW!=0{E=U
goto k
}
a8=716
w:if l2!=0{goto ai
}
aj:dY= *_i32(a,uint32(e)+8)
aj=0
dZ=Fn25620(m,l0,a8,dY,aj,aj,aj,aj,l1)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
E=dZ
k:if E== -16{goto ak
}
a9=E
al:bW= *_i32(a,uint32(e)+8)
if bW==0{F=a9
goto g
}
Fn25726(m,l0,bW)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
F=a9
goto g
W:B= *_i32(a,uint32(e)+12)
if B!=0{goto Y
}
goto X
am:cL=Fn37990(m,8774276,B)
a=m.M
if cL!=0{D=B
T=az
goto m
}
bm=B
bn=az
goto ac
Z:if l2!=0{goto an
}
ao:cG= *_i32(a,uint32(e)+8)
ag=0
cH=Fn25618(m,l0,cG,ag,ag,ag,ag,l1)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
cJ= *_i32(a,uint32(e)+12)
ah=cJ
aA=cH
goto aa
an:cF=Fn37990(m,9364121,l2)
a=m.M
if cF!=0{goto am
}
goto ao
ap:bt=d+20
L= -1
if g==0{o=L
goto c
}
aI= *_i32(a,uint32(g)+8)
cT= *_i32(a,uint32(g))
bu=aI+cT
aJ= *_i32(a,uint32(g)+4)
bv=bu-aJ
if uint32(bv)<4{o=L
goto c
}
if uint32(aI)<uint32(bv){o=L
goto c
}
aK= *_i32(a,uint32(aJ))
aL=aJ+4
*_i32(a,uint32(g)+4)=aL
bw=bu-aL
if uint32(aI)<uint32(bw){o=L
goto c
}
bx=8
aM=int32(uint32((aK^base.I32_rotr(aK,int32(16)))&-16711936)>>(uint(bx)%32))^base.I32_rotr(aK,bx)
if uint32(bw)<uint32(aM){o=L
goto c
}
*_i32(a,uint32(d+24))=aL
cU= *_i32(a,uint32(g)+4)
*_i32(a,uint32(g)+4)=cU+aM
aN=0
if bt==aN{o=aN
goto c
}
*_i32(a,uint32(bt))=aM
o=aN
c:if o!=0{goto aq
}
cX= *_i32(a,uint32(d)+28)
N=Fn18576(m,1087,cX,32)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
cZ= *_i32(a,uint32(l0)+4)
h=m.T0[cZ].(func(*base.Module,int32,int32)int32)(m,26,l0)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
if h==0{goto x
}
c1= *_i32(a,uint32(d)+20)
aO=Fn25725(m,l0,c1+70)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
if aO==0{goto x
}
*_i32(a,uint32(d)+12)=aO
O=d+12
P=26
c3= *_i32(a,uint32(O))
by=8
*_i32(a,uint32(c3))=int32(uint32((P^base.I32_rotr(P,int32(16)))&-16711936)>>(uint(by)%32))^base.I32_rotr(P,by)
c4= *_i32(a,uint32(O))
bz=c4+4
*_i32(a,uint32(O))=bz
base.MemoryCopy(m,bz,int32(8774276),P)
c5= *_i32(a,uint32(O))
*_i32(a,uint32(O))=c5+P
Q=d+12
c6= *_i32(a,uint32(d)+28)
R=32
c7= *_i32(a,uint32(Q))
bA=8
*_i32(a,uint32(c7))=int32(uint32((R^base.I32_rotr(R,int32(16)))&-16711936)>>(uint(bA)%32))^base.I32_rotr(R,bA)
c8= *_i32(a,uint32(Q))
bB=c8+4
*_i32(a,uint32(Q))=bB
base.MemoryCopy(m,bB,c6,R)
c9= *_i32(a,uint32(Q))
*_i32(a,uint32(Q))=c9+R
S=d+12
da= *_i32(a,uint32(d)+24)
p= *_i32(a,uint32(d)+20)
db= *_i32(a,uint32(S))
bC=8
*_i32(a,uint32(db))=int32(uint32((p^base.I32_rotr(p,int32(16)))&-16711936)>>(uint(bC)%32))^base.I32_rotr(p,bC)
dc= *_i32(a,uint32(S))
bD=dc+4
*_i32(a,uint32(S))=bD
if p!=0{goto ar
}
as:de=int32(*(*uint16)(unsafe.Add(a,_consts[47])))
*_u16(a,uint32(h)+24)=uint16(de)
ee= *(*int64)(unsafe.Add(a,_consts[48]))
*_i64(a,uint32(h)+16)=ee
ef= *(*int64)(unsafe.Add(a,_consts[49]))
*_i64(a,uint32(h)+8)=ef
eg= *(*int64)(unsafe.Add(a,_consts[50]))
*_i64(a,uint32(h))=eg
df= *_i32(a,uint32(l0)+12)
m.T0[df].(func(*base.Module,int32,int32))(m,h,l0)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
dh= *_i32(a,uint32(l0)+12)
m.T0[dh].(func(*base.Module,int32,int32))(m,aO,l0)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
if l1!=0{goto at
}
aP=0
if N==aP{C=aP
goto i
}
Fn18570(m,N)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
C=aP
goto i
ad:cQ= *_i32(a,uint32(d)+16)
if cQ==32{goto ap
}
goto ae
aq:cV=Fn25714(m,l0,-14,9458830)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
C= -1
goto i
x:dk=Fn25714(m,l0,-6,8417716)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
if N!=0{goto au
}
av:if h!=0{goto aw
}
ax:C= -1
goto i
ar:if p!=0{goto ay
}
az:dd= *_i32(a,uint32(S))
*_i32(a,uint32(S))=dd+p
goto as
ay:base.MemoryCopy(m,bD,da,p)
goto az
at: *_i32(a,uint32(l1))=N
C=0
goto i
au:Fn18570(m,N)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
goto av
aw:dn= *_i32(a,uint32(l0)+12)
m.T0[dn].(func(*base.Module,int32,int32))(m,h,l0)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
goto ax
af:dr=Fn37990(m,9149530,l2)
a=m.M
if dr!=0{q=D
U=T
goto v
}
goto ag
ah:c= *_i32(a,uint32(e)+8)
V=0
dx=m.G0
f=dx-32
m.G0=f
*_i32(a,uint32(f))=V
bE=f+28
W= -1
if c==V{r=W
goto d
}
aQ= *_i32(a,uint32(c)+8)
dy= *_i32(a,uint32(c))
bF=aQ+dy
aR= *_i32(a,uint32(c)+4)
bG=bF-aR
if uint32(bG)<4{r=W
goto d
}
if uint32(aQ)<uint32(bG){r=W
goto d
}
aS= *_i32(a,uint32(aR))
aT=aR+4
*_i32(a,uint32(c)+4)=aT
bH=bF-aT
if uint32(aQ)<uint32(bH){r=W
goto d
}
bI=8
aU=int32(uint32((aS^base.I32_rotr(aS,int32(16)))&-16711936)>>(uint(bI)%32))^base.I32_rotr(aS,bI)
if uint32(bH)<uint32(aU){r=W
goto d
}
*_i32(a,uint32(f+16))=aT
dz= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=dz+aU
aV=0
if bE==aV{r=aV
goto d
}
*_i32(a,uint32(bE))=aU
r=aV
d:if r==0{goto aA
}
aB:dB=Fn25714(m,l0,-14,8873796)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
Z= -1
l:m.G0=f+32
E=Z
goto k
aC:bJ=f+24
X= -1
if c==0{s=X
goto e
}
aW= *_i32(a,uint32(c)+8)
dD= *_i32(a,uint32(c))
bK=aW+dD
aX= *_i32(a,uint32(c)+4)
bL=bK-aX
if uint32(bL)<4{s=X
goto e
}
if uint32(aW)<uint32(bL){s=X
goto e
}
aY= *_i32(a,uint32(aX))
aZ=aX+4
*_i32(a,uint32(c)+4)=aZ
bM=bK-aZ
if uint32(aW)<uint32(bM){s=X
goto e
}
bN=8
a0=int32(uint32((aY^base.I32_rotr(aY,int32(16)))&-16711936)>>(uint(bN)%32))^base.I32_rotr(aY,bN)
if uint32(bM)<uint32(a0){s=X
goto e
}
*_i32(a,uint32(f+12))=aZ
dE= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=dE+a0
a1=0
if bJ==a1{s=a1
goto e
}
*_i32(a,uint32(bJ))=a0
s=a1
e:if s!=0{goto aD
}
dH= *_i32(a,uint32(f)+12)
dI= *_i32(a,uint32(f)+24)
dJ=Fn25613(m,f,dH,dI,415)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
if dJ!=0{goto aE
}
bO=f+20
Y= -1
if c==0{t=Y
goto f
}
a2= *_i32(a,uint32(c)+8)
dN= *_i32(a,uint32(c))
bP=a2+dN
a3= *_i32(a,uint32(c)+4)
bQ=bP-a3
if uint32(bQ)<4{t=Y
goto f
}
if uint32(a2)<uint32(bQ){t=Y
goto f
}
a4= *_i32(a,uint32(a3))
a5=a3+4
*_i32(a,uint32(c)+4)=a5
bR=bP-a5
if uint32(a2)<uint32(bR){t=Y
goto f
}
bS=8
a6=int32(uint32((a4^base.I32_rotr(a4,int32(16)))&-16711936)>>(uint(bS)%32))^base.I32_rotr(a4,bS)
if uint32(bR)<uint32(a6){t=Y
goto f
}
*_i32(a,uint32(f+4))=a5
dO= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=dO+a6
a7=0
if bO==a7{t=a7
goto f
}
*_i32(a,uint32(bO))=a6
t=a7
f:if t!=0{goto aF
}
bT= *_i32(a,uint32(f))
if l1!=0{goto aG
}
Fn18570(m,bT)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
Z=V
goto l
aA:dA= *_i32(a,uint32(f)+28)
if dA!=0{goto aC
}
goto aB
aD:dF=Fn25714(m,l0,-14,8479875)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
Z= -1
goto l
y:bV= *_i32(a,uint32(f))
if bV!=0{goto aH
}
aI:Z=bU
goto l
aE:dL=Fn25714(m,l0,-14,8415914)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
bU= -1
goto y
aF:dP=Fn25714(m,l0,-14,9458830)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
bU=V
goto y
aG: *_i32(a,uint32(l1))=bT
Z=V
goto l
aH:Fn18570(m,bV)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
goto aI
ai:dX=Fn37990(m,9149759,l2)
a=m.M
if dX!=0{E=U
goto k
}
goto aj
ak:d1=Fn25714(m,l0,-16,8525924)
a=m.M
d2=m.ExcPending
if d2!=0{goto a
}
a9=d1
goto al
}
func Fn25870(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aK,b,R,h,aL,S,T,aM,U,aN,aO,t,V,W,u,n int32
var aP,X,o,Y,l,aQ,aR,aS,p,Z,aa,ab,aT,aU,v,ac int32
var c,aV,ad,aW,ae,d,af,f,w,ag,ah,aX,aY,aZ,x,ai int32
var y,a0,z,aj,q,a1,a2,A,ak,al,a3,a4,B,am,C,a5 int32
var a6,a7,D,an,e,a8,a9,ba,bb,ao,E,ap,F,bc,G,bd int32
var be,bf,bg,aq,bh,H,bi,bj,r,bk,I,i,ar,as,at,J int32
var au,av,bl,bm,aw,K,ax,ay,g,az,L,aA,N,aB,aC,bn int32
var bo,bp,aD,O,P,bq,br,aE,aF,bs,aG,bt,bu,bv,bw,bx int32
var by,k,j,aH,bz,bA,bB,aI,bC,bD,bE,bF,bG,bH,Q,bI int32
var bJ,bK,aJ,bL,s int32
var bM,bN int64
_,_,_=bA,bC,bF
aK=m.G0
b=aK-1280
m.G0=b
R=81
if uint32(R)<=uint32(l2){goto p
}
h=l2
q:if l0!=0{goto r
}
s:t=l2-h
*_i32(a,uint32(b)+1276)=t
if 11<=uint32(t){goto t
}
aI=0
bC=Fn25846(m,l0,t,aI)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
Fn25816(m,l0,8469569)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
s=aI
f:m.G0=b+1280
return s
p:h=R
goto q
r:Fn25836(m,l0,b+1184,h)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if h==0{goto h
}
S= *_i32(a,uint32(l0)+220)
T=768
aM=int32(*_u8(a,uint32(l0)+391))
if aM&32!=0{goto u
}
U=base.B2i32(S&2048==0)
v:if U==0{goto h
}
aN= *_i32(a,uint32(l0)+416)
aO=Fn14991(m,aN,b+1184,h)
a=m.M
*_i32(a,uint32(l0)+416)=aO
h:goto s
a:return 0
u:U=base.B2i32(S&T!=T)
goto v
i:Fn25816(m,l0,aJ)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
s=0
goto f
j:bF=Fn25846(m,l0,aG,0)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
if l1!=0{goto w
}
x: *_i32(a,uint32(l0)+228)=0
s=3
goto f
t:V=8998277
if l2==0{j=V
goto d
}
W=80
if uint32(W)<=uint32(l2){goto y
}
u=l2
z:n=0
A:aP=int32(*_u8(a,uint32(b+1184+n)))
if aP==0{o=n
goto B
}
X=n+1
if u!=X{n=X
goto A
}
o=u
B:if 78<uint32(o-1){j=V
goto d
}
Y=9001195
l=o+1
if uint32(h)<=uint32(l){j=Y
goto d
}
aQ=int32(*_u8(a,uint32(b+1184+l)))
if aQ!=0{j=Y
goto d
}
aR=Fn25859(m,l0,1766015824)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if aR==0{goto C
}
D:bw= *_i32(a,uint32(l0)+256)
j=bw
d:aH=0
bz= *_i32(a,uint32(b)+1276)
bA=Fn25846(m,l0,bz,aH)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
if j==0{s=aH
goto f
}
aJ=j
goto i
y:u=W
goto z
c: *_i32(a,uint32(l0)+228)=0
j=k
goto d
g:by= *_i32(a,uint32(l0)+256)
k=by
goto c
E:bx= *_i32(a,uint32(b)+12)
if bx==0{goto j
}
goto g
C:p=0
Z=b+1040
aa=132
base.MemoryFill(m,Z,p,aa)
ab=o+2
*_i32(a,uint32(l0)+236)=h-ab
*_i32(a,uint32(l0)+232)=b+1184+ab
*_i32(a,uint32(b)+12)=aa
Fn25871(m,l0,b+16,b+1276,Z,b+12,p)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aU= *_i32(a,uint32(b)+12)
if aU!=0{*_i32(a,uint32(l0)+228)=0
goto D
}
v= *_i32(a,uint32(b)+1040)
ac=8
c=int32(uint32((v^base.I32_rotr(v,int32(16)))&-16711936)>>(uint(ac)%32))^base.I32_rotr(v,ac)
if uint32(c)<132{goto F
}
aV= *_i32(a,uint32(l0)+792)
if uint32(c)<=uint32(aV){ae=1
goto G
}
ad=8842309
H:Fn25796(m,l0,b+1184,c,ad)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
ae=0
G:if ae==0{k=p
goto c
}
d=b+1184
af=int32(*_u8(a,uint32(l0)+439))
f=b+1040
w= *_i32(a,uint32(f))
ag=8
ah=int32(uint32((w^base.I32_rotr(w,int32(16)))&-16711936)>>(uint(ag)%32))^base.I32_rotr(w,ag)
if ah!=c{goto I
}
if c&3==0{goto k
}
aY=int32(*_u8(a,uint32(f)+8))
if uint32(aY)<4{goto k
}
Fn25796(m,l0,d,c,8826103)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
b:G=0
l:if G==0{k=p
goto c
}
bd=int32(*_u8(a,uint32(b)+1171))
be=int32(*_u8(a,uint32(b)+1170))
bf=int32(*_u8(a,uint32(b)+1169))
bg=int32(*_u8(a,uint32(b)+1168))
aq=0
bh= *_i32(a,uint32(l0)+792)
if uint32(bh)<uint32(c){I=aq
goto m
}
H= *_i32(a,uint32(l0)+820)
if H!=0{goto J
}
K:r=Fn25827(m,l0,c)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if r==0{I=aq
goto m
}
if c!=0{goto L
}
M: *_i32(a,uint32(l0)+824)=c
*_i32(a,uint32(l0)+820)=r
I=r
m:i=I
N:if i==0{goto O
}
ar=132
base.MemoryCopy(m,i,b+1040,ar)
as=16
at=12
J=(bf<<(uint(as)%32)|bg<<24|be<<8|bd)*at
*_i32(a,uint32(b)+12)=J
au=0
av=i+ar
Fn25871(m,l0,b+as,b+1276,av,b+at,au)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
bm= *_i32(a,uint32(b)+12)
if bm!=0{goto g
}
aw=b+1184
K= *_i32(a,uint32(i)+128)
ax=8
ay=int32(uint32((K^base.I32_rotr(K,int32(16)))&-16711936)>>(uint(ax)%32))^base.I32_rotr(K,ax)
if ay!=0{goto P
}
Q:aF=1
R:if aF==0{k=au
goto c
}
*_i32(a,uint32(b)+12)=c-J-132
Fn25871(m,l0,b+16,b+1276,J+av,b+12,1)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
aG= *_i32(a,uint32(b)+1276)
if aG==0{goto E
}
bt=int32(*_u8(a,uint32(l0)+222))
if bt&16==0{goto S
}
bu= *_i32(a,uint32(b)+12)
if bu!=0{goto g
}
Fn25813(m,l0,9147095)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
goto j
F:ad=8469569
goto H
I:Fn25796(m,l0,d,ah,8942572)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
goto b
k:x= *_i32(a,uint32(f)+128)
ai=8
y=int32(uint32((x^base.I32_rotr(x,int32(16)))&-16711936)>>(uint(ai)%32))^base.I32_rotr(x,ai)
if uint32(y)<=357913930{goto T
}
U:Fn25796(m,l0,d,y,8959107)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
goto b
V:z= *_i32(a,uint32(f)+64)
aj=8
q=int32(uint32((z^base.I32_rotr(z,int32(16)))&-16711936)>>(uint(aj)%32))^base.I32_rotr(z,aj)
if 65535<=uint32(q){goto W
}
if 4<=uint32(q){goto X
}
Y:A= *_i32(a,uint32(f)+36)
ak=8
al=int32(uint32((A^base.I32_rotr(A,int32(16)))&-16711936)>>(uint(ak)%32))^base.I32_rotr(A,ak)
if al!=1633907568{goto Z
}
bM= *_i64(a,uint32(f)+68)
bN=int64(*_u32(a,uint32(b+1116)))
if bM^1103118073856|(bN^768802816)!=0{goto aa
}
ab:B= *_i32(a,uint32(f)+16)
am=8
C=int32(uint32((B^base.I32_rotr(B,int32(16)))&-16711936)>>(uint(am)%32))^base.I32_rotr(B,am)
if C!=1196573017{goto ac
}
if af&2==0{goto n
}
Fn25796(m,l0,d,1196573017,9278357)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
goto b
T:if uint32(y*12+132)<=uint32(c){goto V
}
goto U
W:Fn25796(m,l0,d,q,8483472)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
goto b
X:Fn25796(m,l0,d,q,8962108)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
goto Y
Z:Fn25796(m,l0,d,al,8909766)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
goto b
aa:Fn25796(m,l0,d,0,9429206)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
goto ab
n:D= *_i32(a,uint32(f)+12)
an=8
e=int32(uint32((D^base.I32_rotr(D,int32(16)))&-16711936)>>(uint(an)%32))^base.I32_rotr(D,an)
if e<=1852662635{goto ad
}
if e<=1935896177{goto ae
}
if e==1935896178{goto e
}
if e==1936744803{goto e
}
o:Fn25796(m,l0,d,e,8548804)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
e:ao=1
E= *_i32(a,uint32(f)+20)
ap=8
F=int32(uint32((E^base.I32_rotr(E,int32(16)))&-16711936)>>(uint(ap)%32))^base.I32_rotr(E,ap)
if F==1281450528{G=ao
goto l
}
if F==1482250784{G=ao
goto l
}
Fn25796(m,l0,d,F,8857180)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
goto b
af:Fn25796(m,l0,d,C,8994795)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
goto b
ac:if C!=1380401696{goto af
}
if af&2!=0{goto n
}
Fn25796(m,l0,d,1380401696,9278229)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
goto b
ag:Fn25796(m,l0,d,1852662636,8548724)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
goto e
ah:Fn25796(m,l0,d,1818848875,8548764)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
goto b
ai:Fn25796(m,l0,d,1633842036,8942688)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
goto b
ad:if e==1633842036{goto ai
}
if e==1818848875{goto ah
}
if e!=1835955314{goto o
}
goto e
ae:if e==1852662636{goto ag
}
if e!=1886549106{goto o
}
goto e
J:bi= *_i32(a,uint32(l0)+824)
if uint32(c)<=uint32(bi){i=H
goto N
}
*_i64(a,uint32(l0)+820)=0
Fn25824(m,l0,H)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
goto K
L:base.MemoryFill(m,r,int32(0),c)
goto M
O:k=8402340
goto c
P:g=i+132
az=ay
aj:L= *_i32(a,uint32(g))
aA=16
N=8
aB=int32(uint32((L^base.I32_rotr(L,aA))&-16711936)>>(uint(N)%32))^base.I32_rotr(L,N)
aC=int32(*_u8(a,uint32(g+7)))
bn=int32(*_u8(a,uint32(g+5)))
bo=int32(*_u8(a,uint32(g+4)))
bp=int32(*_u8(a,uint32(g+6)))
aD=aC|(bn<<(uint(aA)%32)|bo<<24|bp<<(uint(N)%32))
if uint32(aD)<=uint32(c){goto ak
}
al:Fn25796(m,l0,aw,aB,8942602)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
aF=0
goto R
am:if aC&3!=0{goto an
}
ao:aE=az-1
if aE!=0{g=g+12
az=aE
goto aj
}
goto Q
ak:O=8
P= *_i32(a,uint32(g+O))
if uint32(int32(uint32((P^base.I32_rotr(P,int32(16)))&-16711936)>>(uint(O)%32))^base.I32_rotr(P,O))<=uint32(c-aD){goto am
}
goto al
an:Fn25796(m,l0,aw,aB,9396633)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
goto ao
S:k=9147095
goto c
ap: *_i32(a,uint32(l0)+228)=0
aJ=8402340
goto i
w:Fn25791(m,l0,l1,16,0)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
Q=Fn25827(m,l0,l)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
*_i32(a,uint32(l1)+44)=Q
if Q==0{goto ap
}
if l!=0{goto aq
}
ar: *_i32(a,uint32(l1)+48)=i
*_i32(a,uint32(l1)+52)=c
*_i32(a,uint32(l0)+820)=0
bJ= *_i32(a,uint32(l1)+200)
*_i32(a,uint32(l1)+200)=bJ|16
bK= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+8)=bK|4096
goto x
aq:base.MemoryCopy(m,Q,b+1184,l)
goto ar
}
func Fn27061(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var cf,cg,ch,V,W,ci,cj,ck,X,Y,cl,cm,cn,Z,aa,ab int32
var co,cp,cq,ac,ad,cr,cs,ct,ae,af,cu,cv,cw,ag,ah,cx int32
var cy,cz,ai,aj,cA,cB,cC,ak,al,cD,cE,cF,am,an,cG,cH int32
var cI,ao,o,I,q,cJ,ap,r,cK,cL,aq,s,J,t,cM,ar int32
var u,cN,cO,as,v,at,au,cP,cQ,cR,av,w,K,x,cS,aw int32
var y,cT,cU,ax,z,ay,az,cV,b,cW,cX,cY,A,p,aA,c int32
var B,cZ,C,aB,c0,aC,c1,aD,aE,aF,aG,aH,aI,d,aJ,aK int32
var aL,aM,aN,aO,L,aP,c2,aQ,aR,e,aS,aT,aU,aV,aW,aX int32
var N,aY,c3,aZ,a0,a1,f,a2,a3,a4,a5,a6,a7,O,a8,c4 int32
var a9,ba,g,bb,bc,bd,be,bf,bg,P,D,bh,E,bi,c5,F int32
var bj,c6,bk,c7,bl,c8,bm,bn,bo,bp,bq,c9,h,br,G,bs int32
var bt,H,i,da,bu,bv,bw,bx,j,by,bz,bA,bB,bC,bD,Q int32
var bE,db,bF,bG,k,bH,bI,bJ,bK,bL,bM,R,bN,dc,bO,bP int32
var l,bQ,bR,bS,bT,bU,bV,S,bW,dd,bX,bY,n,bZ,b0,b1 int32
var b2,b3,b4,T,de,b5,b6,df,dg,dh,b7,b8,di,dj,dk,b9 int32
var ca,dl,dm,dn,cb,cc,do,dp,dq,cd,ce,dr int32
var U int64
cf=int32(*_u8(a,uint32(l3)+1))
switch cf{case 0:goto j
case 1:goto k
case 2:goto l
case 3:goto m
case 4:goto n
case 5:goto o
case 6:goto p
case 7:goto q
case 8:goto r
case 9:goto s
case 10:goto t
case 11:goto u
case 12:goto v
case 13:goto w
case 14:goto x
case 15:goto y
case 16:goto z
case 17:goto A
case 18:goto B
default:}
C:return
z:dp=int32(*_u8(a,uint32(l3)))
dq= *_i32(a,uint32(l3)+8)
cd=m.G0
ce=(cd-1280)& -32
m.G0=ce
Fn27057(m,l0,l1<<1,l2,ce,dp,16,dq)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
m.G0=cd
goto C
y:dm=int32(*_u8(a,uint32(l3)))
dn= *_i32(a,uint32(l3)+8)
cb=m.G0
cc=(cb-1280)& -32
m.G0=cc
Fn27057(m,l0,l1<<1,l2,cc,dm,15,dn)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
m.G0=cb
return
w:dj=int32(*_u8(a,uint32(l3)))
dk= *_i32(a,uint32(l3)+8)
b9=m.G0
ca=(b9-384)& -32
m.G0=ca
Fn27057(m,l0,l1<<1,l2,ca,dj,13,dk)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
m.G0=b9
return
x:dg=int32(*_u8(a,uint32(l3)))
dh= *_i32(a,uint32(l3)+8)
b7=m.G0
b8=(b7-384)& -32
m.G0=b8
Fn27057(m,l0,l1<<1,l2,b8,dg,14,dh)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
m.G0=b7
return
j:b= *_i32(a,uint32(l3)+8)
cW= *_i32(a,uint32(l3)+4)
if cW!=0{goto D
}
de=int32(*_u8(a,uint32(l3)))
b5=m.G0
b6=(b5-96)& -32
m.G0=b6
Fn27057(m,l0,l1<<1,l2,b6,de,0,b)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
m.G0=b5
return
B:cT=int32(*_u8(a,uint32(l3)))
cU= *_i32(a,uint32(l3)+8)
ax=m.G0
z=(ax-8704)& -32
m.G0=z
ay=z+4608
az=2048
base.MemoryCopy(m,ay,l0,az)
base.MemoryFill(m,z+6656,int32(0),az)
Fn27057(m,ay,l1<<1,l2,z,cT,18,cU)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
m.G0=ax
return
A:cQ=int32(*_u8(a,uint32(l3)))
cR= *_i32(a,uint32(l3)+8)
av=m.G0
w=(av-8704)& -32
m.G0=w
K=l0
x=0
E:if x==4096{goto F
}
aw=w+4608+x
y=128
base.MemoryCopy(m,aw,K,y)
base.MemoryFill(m,aw+y,int32(0),y)
K=K+y
x=x+256
goto E
v:cN=int32(*_u8(a,uint32(l3)))
cO= *_i32(a,uint32(l3)+8)
as=m.G0
v=(as-16896)& -32
m.G0=v
at=v+8704
au=4096
base.MemoryCopy(m,at,l0,au)
base.MemoryFill(m,v+12800,int32(0),au)
Fn27057(m,at,l1<<1,l2,v,cN,12,cO)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
m.G0=as
return
u:cK=int32(*_u8(a,uint32(l3)))
cL= *_i32(a,uint32(l3)+8)
aq=m.G0
s=(aq-16896)& -32
m.G0=s
J=l0
t=0
G:if t==8192{goto H
}
ar=s+8704+t
u=128
base.MemoryCopy(m,ar,J,u)
base.MemoryFill(m,ar+u,int32(0),u)
J=J+u
t=t+256
goto G
n:cH=int32(*_u8(a,uint32(l3)))
cI= *_i32(a,uint32(l3)+8)
ao=m.G0
o=(ao-33280)& -32
m.G0=o
I=l0
q=0
I:if q==8192{goto J
}
ap=o+16896+q
r=128
base.MemoryCopy(m,ap,I,r)
base.MemoryFill(m,ap+r,int32(0),r)
I=I+r
q=q+256
goto I
t:cE=int32(*_u8(a,uint32(l3)))
cF= *_i32(a,uint32(l3)+8)
am=m.G0
an=(am-2304)& -32
m.G0=an
Fn27057(m,l0,l1<<1,l2,an,cE,10,cF)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
m.G0=am
return
s:cB=int32(*_u8(a,uint32(l3)))
cC= *_i32(a,uint32(l3)+8)
ak=m.G0
al=(ak-2304)& -32
m.G0=al
Fn27057(m,l0,l1<<1,l2,al,cB,9,cC)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
m.G0=ak
return
r:cy=int32(*_u8(a,uint32(l3)))
cz= *_i32(a,uint32(l3)+8)
ai=m.G0
aj=(ai-640)& -32
m.G0=aj
Fn27057(m,l0,l1<<1,l2,aj,cy,8,cz)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
m.G0=ai
return
q:cv=int32(*_u8(a,uint32(l3)))
cw= *_i32(a,uint32(l3)+8)
ag=m.G0
ah=(ag-640)& -32
m.G0=ah
Fn27057(m,l0,l1<<1,l2,ah,cv,7,cw)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
m.G0=ag
return
p:cs=int32(*_u8(a,uint32(l3)))
ct= *_i32(a,uint32(l3)+8)
ae=m.G0
af=(ae-192)& -32
m.G0=af
Fn27057(m,l0,l1<<1,l2,af,cs,6,ct)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
m.G0=ae
return
o:cp=int32(*_u8(a,uint32(l3)))
cq= *_i32(a,uint32(l3)+8)
ac=m.G0
ad=(ac-192)& -32
m.G0=ad
Fn27057(m,l0,l1<<1,l2,ad,cp,5,cq)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
m.G0=ac
return
k:cm=int32(*_u8(a,uint32(l3)))
cn= *_i32(a,uint32(l3)+8)
Z=m.G0
aa=(Z-320)& -32
m.G0=aa
ab=1
Fn27057(m,l0,l1<<(uint(ab)%32),l2,aa,cm,ab,cn)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
m.G0=Z
return
l:cj=int32(*_u8(a,uint32(l3)))
ck= *_i32(a,uint32(l3)+8)
X=m.G0
Y=(X-1152)& -32
m.G0=Y
Fn27057(m,l0,l1<<1,l2,Y,cj,2,ck)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
m.G0=X
return
m:cg=int32(*_u8(a,uint32(l3)))
ch= *_i32(a,uint32(l3)+8)
V=m.G0
W=(V-4352)& -32
m.G0=W
Fn27057(m,l0,l1<<1,l2,W,cg,3,ch)
a=m.M
ci=m.ExcPending
if ci==0{m.G0=V
return
}
a:return
K:return
J:base.MemoryFill(m,o+25088,int32(0),int32(8192))
Fn27057(m,o+16896,l1<<1,l2,o,cH,4,cI)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
m.G0=ao
goto K
L:return
H:Fn27057(m,s+8704,l1<<1,l2,s,cK,11,cL)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
m.G0=aq
goto L
M:return
F:Fn27057(m,w+4608,l1<<1,l2,w,cQ,17,cR)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
m.G0=av
goto M
D:cX= *_i32(a,uint32(l3)+20)
if 2<=cX{goto N
}
c9=m.G0
h=c9-16
m.G0=h
br= *_i32(a,uint32(l0))
G=br>>3
*_i32(a,uint32(h)+12)=G
*_i32(a,uint32(h)+8)=G
*_i32(a,uint32(h)+4)=G
bs=2
*_i32(a,uint32(h))=br>>(uint(bs)%32)-G
bt=1
H=0
i=l1<<(uint(bt)%32)
O:if H!=16{goto P
}
m.G0=h+16
Q:return
N:cY=m.G0
A=cY+ -64
m.G0=A
p=0
R:if p!=16{D=p+A
bh=32
E=l0+p
bi=16
c5= *_i32(a,uint32(E+bi))
F=2
bj=c5>>(uint(F)%32)
c6= *_i32(a,uint32(E))
bk=bj+c6>>(uint(F)%32)
c7= *_i32(a,uint32(E+bh))
bl=48
c8= *_i32(a,uint32(E+bl))
bm=c8>>(uint(F)%32)
bn=c7>>(uint(F)%32)-bm
bo=(bk-bn)>>1
bp=bo-bj
*_i32(a,uint32(D+bh))=bp
bq=bo-bm
*_i32(a,uint32(D+bi))=bq
*_i32(a,uint32(D+bl))=bp+bn
*_i32(a,uint32(D))=bk-bq
p=p+4
goto R
}
aA=1
c=l1<<(uint(aA)%32)
B=0
S:if B==64{m.G0=A- -64
goto Q
}
cZ=int32(*_u16(a,uint32(c)))
C=B+A
aB= *_i32(a,uint32(C+4))
c0= *_i32(a,uint32(C))
aC=aB+c0
c1= *_i32(a,uint32(C+8))
aD= *_i32(a,uint32(C+12))
aE=c1-aD
aF=(aC-aE)>>1
aG=aF-aD
aH=base.I32_wrap_i64(base.I64_extend_i32_s(aC-aG))+cZ
aI=0
if aI<aH{goto T
}
d=aI
U:switch b-10{case 0:goto V
default:case 2:goto W
}
aJ=255
if uint32(aJ)<=uint32(d){goto X
}
aK=d
Y:L=aK
b: *_u16(a,uint32(c))=uint16(L)
aP=l2<<(uint(aA)%32)+c
c2=int32(*_u16(a,uint32(aP)))
aQ=base.I32_wrap_i64(base.I64_extend_i32_s(aG))+c2
aR=0
if aR<aQ{goto Z
}
e=aR
aa:switch b-10{case 0:goto ab
default:case 2:goto ac
}
aS=255
if uint32(aS)<=uint32(e){goto ad
}
aT=e
ae:N=aT
c: *_u16(a,uint32(aP))=uint16(N)
aY=l2<<2+c
c3=int32(*_u16(a,uint32(aY)))
aZ=aF-aB
a0=base.I32_wrap_i64(base.I64_extend_i32_s(aZ))+c3
a1=0
if a1<a0{goto af
}
f=a1
ag:switch b-10{case 0:goto ah
default:case 2:goto ai
}
a2=255
if uint32(a2)<=uint32(f){goto aj
}
a3=f
ak:O=a3
d: *_u16(a,uint32(aY))=uint16(O)
a8=c+l2*6
c4=int32(*_u16(a,uint32(a8)))
a9=base.I32_wrap_i64(base.I64_extend_i32_s(aZ+aE))+c4
ba=0
if ba<a9{goto al
}
g=ba
am:switch b-10{case 0:goto an
default:case 2:goto ao
}
bb=255
if uint32(bb)<=uint32(g){goto ap
}
bc=g
aq:P=bc
e: *_u16(a,uint32(a8))=uint16(P)
c=c+2
B=B+16
goto S
T:d=aH
goto U
W:aN=4095
if uint32(aN)<=uint32(d){goto ar
}
aO=d
as:L=aO
goto b
V:aL=1023
if uint32(aL)<=uint32(d){goto at
}
aM=d
au:L=aM
goto b
X:aK=aJ
goto Y
at:aM=aL
goto au
ar:aO=aN
goto as
Z:e=aQ
goto aa
ac:aW=4095
if uint32(aW)<=uint32(e){goto av
}
aX=e
aw:N=aX
goto c
ab:aU=1023
if uint32(aU)<=uint32(e){goto ax
}
aV=e
ay:N=aV
goto c
ad:aT=aS
goto ae
ax:aV=aU
goto ay
av:aX=aW
goto aw
af:f=a0
goto ag
ai:a6=4095
if uint32(a6)<=uint32(f){goto az
}
a7=f
aA:O=a7
goto d
ah:a4=1023
if uint32(a4)<=uint32(f){goto aB
}
a5=f
aC:O=a5
goto d
aj:a3=a2
goto ak
aB:a5=a4
goto aC
az:a7=a6
goto aA
al:g=a9
goto am
ao:bf=4095
if uint32(bf)<=uint32(g){goto aD
}
bg=g
aE:P=bg
goto e
an:bd=1023
if uint32(bd)<=uint32(g){goto aF
}
be=g
aG:P=be
goto e
ap:bc=bb
goto aq
aF:be=bd
goto aG
aD:bg=bf
goto aE
P:da=int32(*_u16(a,uint32(i)))
bu= *_i32(a,uint32(H+h))
bv=bu>>1
bw=base.I32_wrap_i64(base.I64_extend_i32_s(bu-bv))+da
bx=0
if bx<bw{goto aH
}
j=bx
aI:switch b-10{case 0:goto aJ
default:case 2:goto aK
}
by=255
if uint32(by)<=uint32(j){goto aL
}
bz=j
aM:Q=bz
f: *_u16(a,uint32(i))=uint16(Q)
bE=i+l2<<(uint(bt)%32)
db=int32(*_u16(a,uint32(bE)))
U=base.I64_extend_i32_s(bv)
bF=base.I32_wrap_i64(U)+db
bG=0
if bG<bF{goto aN
}
k=bG
aO:switch b-10{case 0:goto aP
default:case 2:goto aQ
}
bH=255
if uint32(bH)<=uint32(k){goto aR
}
bI=k
aS:R=bI
g: *_u16(a,uint32(bE))=uint16(R)
bN=i+l2<<(uint(bs)%32)
dc=int32(*_u16(a,uint32(bN)))
bO=base.I32_wrap_i64(U)+dc
bP=0
if bP<bO{goto aT
}
l=bP
aU:switch b-10{case 0:goto aV
default:case 2:goto aW
}
bQ=255
if uint32(bQ)<=uint32(l){goto aX
}
bR=l
aY:S=bR
h: *_u16(a,uint32(bN))=uint16(S)
bW=i+l2*6
dd=int32(*_u16(a,uint32(bW)))
bX=base.I32_wrap_i64(U)+dd
bY=0
if bY<bX{goto aZ
}
n=bY
a0:switch b-10{case 0:goto a1
default:case 2:goto a2
}
bZ=255
if uint32(bZ)<=uint32(n){goto a3
}
b0=n
a4:T=b0
i: *_u16(a,uint32(bW))=uint16(T)
H=H+4
i=i+2
goto O
aH:j=bw
goto aI
aK:bC=4095
if uint32(bC)<=uint32(j){goto a5
}
bD=j
a6:Q=bD
goto f
aJ:bA=1023
if uint32(bA)<=uint32(j){goto a7
}
bB=j
a8:Q=bB
goto f
aL:bz=by
goto aM
a7:bB=bA
goto a8
a5:bD=bC
goto a6
aN:k=bF
goto aO
aQ:bL=4095
if uint32(bL)<=uint32(k){goto a9
}
bM=k
ba:R=bM
goto g
aP:bJ=1023
if uint32(bJ)<=uint32(k){goto bb
}
bK=k
bc:R=bK
goto g
aR:bI=bH
goto aS
bb:bK=bJ
goto bc
a9:bM=bL
goto ba
aT:l=bO
goto aU
aW:bU=4095
if uint32(bU)<=uint32(l){goto bd
}
bV=l
be:S=bV
goto h
aV:bS=1023
if uint32(bS)<=uint32(l){goto bf
}
bT=l
bg:S=bT
goto h
aX:bR=bQ
goto aY
bf:bT=bS
goto bg
bd:bV=bU
goto be
aZ:n=bX
goto a0
a2:b3=4095
if uint32(b3)<=uint32(n){goto bh
}
b4=n
bi:T=b4
goto i
a1:b1=1023
if uint32(b1)<=uint32(n){goto bj
}
b2=n
bk:T=b2
goto i
a3:b0=bZ
goto a4
bj:b2=b1
goto bk
bh:b4=b3
goto bi
}
func Fn29294(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var c,aG,b,aH,cK,aI,cL,cM,f,d,cN,cO,cP,cQ,X,aJ int32
var aK,aL,i,cR,aM,cS,cT,cU,cV,cW,G,e,aN,aO,Y,H int32
var aP,aQ,aR,g,l,I,h,j,cX,cY,aS,cZ,c0,c1,c2,aT int32
var aU,Z,aV,c3,c4,aW,c5,c6,J,aX,c7,aY,c8,n,aZ,c9 int32
var da,a0,db,aa,a1,a2,a3,dc,dd,ab,a4,a5,de,o,K,df int32
var dg,dh,ac,di,a6,ad,a7,dj,dk,a8,dl,dm,L,a9,dn,ba int32
var do,p,bb,dp,dq,bc,dr,ae,bd,be,bf,ds,dt,af,bg,bh int32
var du,q,N,dv,dw,dx,ag,dy,bi,bj,ah,bk,dz,dA,bl,dB int32
var dC,O,bm,dD,bn,dE,r,bo,dF,dG,bp,dH,ai,bq,br,bs int32
var dI,dJ,aj,bt,bu,dK,s,P,dL,dM,dN,ak,dO,bv,al,bw int32
var dP,dQ,bx,dR,dS,Q,by,dT,bz,dU,t,bA,dV,dW,bB,dX int32
var am,bC,bD,bE,dY,dZ,an,bF,bG,d0,u,R,d1,d2,d3,ao int32
var bH,v,d4,w,d5,d6,bI,ap,bJ,d7,d8,bK,d9,ea,S,bL int32
var eb,bM,ec,x,bN,ed,ee,bO,ef,aq,bP,bQ,bR,eg,eh,ar int32
var bS,bT,ei,y,bU,ej,ek,el,em,en,eo,ep,eq,er,es,et int32
var eu,ev,ew,bV,as,ex,at,ey,ez,eA,k,z,au,bW,bX,bY int32
var av,bZ,b0,b1,b2,eB,eC,b3,aw,b4,eD,eE,b5,eF,eG,T int32
var b6,eH,b7,eI,A,b8,eJ,eK,b9,eL,ax,ca,cb,cc,eM,eN int32
var ay,cd,ce,eO,B,cf,eP,eQ,eR,U,eS,cg,az,ch,eT,eU int32
var ci,eV,eW,V,cj,eX,ck,eY,C,cl,eZ,e0,cm,e1,aA,cn int32
var co,cp,e2,e3,aB,cq,cr,e4,D,cs,e5,e6,e7,ct,aC,e8 int32
var cu,aD,cv,e9,fa,cw,fb,fc,W,cx,fd,cy,fe,E,cz,ff int32
var fg,cA,fh,aE,cB,cC,cD,fi,fj,aF,cE,cF,fk,F,cG,fl int32
var fm,fn,fo,fp,fq,fr,fs,ft,fu,cH,fv,cI,cJ int32
var fw,fx,fy,fz,fA,fB,fC,fD int64
_,_,_,_=ez,fo,fq,ft
c=m.G0
aG= -64
b=c+aG
m.G0=b
aH=int32(*_u8(a,uint32(l2)+68))
cK= *_i32(a,uint32(l2)+12)
aI=int32(*_u8(a,uint32(l2)+8))
cL= *_i32(a,uint32(l2))
cM= *_i32(a,uint32(l3))
*_i32(a,uint32(l5))=cM
f=l2-aG
d=l2+32
cN= *_i32(a,uint32(l0)+4048)
cO= *_i32(a,uint32(cN))
cP=int32(*_u8(a,uint32(cO)+155))
if cP&128!=0{goto D
}
cQ= *_i32(a,uint32(l0)+uint32(_consts[51]))
X=cQ
E:aJ=0
aK= *_i32(a,uint32(X))
if aK== -1{i=aJ
goto k
}
aL= *_i32(a,uint32(X)+4)
if aL== -1{i=aJ
goto k
}
if aK!=16384{i=1
goto k
}
i=base.B2i32(aL!=16384)
k:if l4==0{goto u
}
if i!=0{goto u
}
cR= *_i32(a,uint32(l4))
aM= *_i32(a,uint32(l4)+4)
*_i32(a,uint32(l6))=aM
cS= *_i32(a,uint32(l4)+8)
*_i32(a,uint32(l7))=cS
G=cR+aM
v: *_i32(a,uint32(b)+36)=G
if aI!=3{goto F
}
cJ=G
G:m.G0=b- -64
return cJ
D:X=l1+252
goto E
u:if 2<=uint32(aH&255){goto H
}
cV=Fn29290(m,l0,l5,f,d,l7,l6)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
G=cV
goto v
H:cT=Fn29289(m,l0,l1,l5,f,d,l7,l6)
a=m.M
cU=m.ExcPending
if cU==0{G=cT
goto v
}
a:return 0
F:e=l2+16
aN=3
aO=aN-aI
if cL!=0{goto I
}
Y=2
J:if aO<Y{goto K
}
H=Y
L:aP=0
if aP<H{goto M
}
aQ=aP
N:aR=base.B2i32(1<cK)
g=4
l=l8
I=0
O:if I==aQ{goto w
}
h= *_i32(a,uint32(l5))
j=int32(uint32(h)>>16)
if l8!=0{goto P
}
Q:aS=j-g
if base.B2i32(uint32(aH&255)<2)==0{goto R
}
*_u16(a,uint32(b)+62)=uint16(aS)
*_u16(a,uint32(b)+60)=uint16(h)
*_i32(a,uint32(b)+56)=0
em=Fn29288(m,l0,l1,c+-4,l5,e,f,d,c+-28,l7,l6,c+-8,i)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
eo=j+g
*_u16(a,uint32(b)+54)=uint16(eo)
*_u16(a,uint32(b)+52)=uint16(h)
ep=Fn29288(m,l0,l1,c+-12,l5,e,f,d,c+-28,l7,l6,c+-8,i)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
*_u16(a,uint32(b)+50)=uint16(j)
er=h-g
*_u16(a,uint32(b)+48)=uint16(er)
es=Fn29288(m,l0,l1,c+-16,l5,e,f,d,c+-28,l7,l6,c+-8,i)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
*_u16(a,uint32(b)+46)=uint16(j)
eu=g+h
*_u16(a,uint32(b)+44)=uint16(eu)
ev=Fn29288(m,l0,l1,c+-20,l5,e,f,d,c+-28,l7,l6,c+-8,i)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
bV=0-g
if uint32(ep)<uint32(em){goto S
}
as=bV
T:ex=as+j
*_u16(a,uint32(b)+42)=uint16(ex)
if uint32(ev)<uint32(es){goto U
}
at=bV
V:ey=at+h
*_u16(a,uint32(b)+40)=uint16(ey)
ez=Fn29288(m,l0,l1,c+-24,l5,e,f,d,c+-28,l7,l6,c+-8,i)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
k=as
z=at
l:au=int32(*_u16(a,uint32(l5)))
if au==h&65535{goto W
}
if aR==0{goto b
}
bX=int32(*_u16(a,uint32(l5)+2))
if bX==j{goto X
}
bY=k
Y:av=bX
bZ=bY
b0=z
Z:b1=au+b0
*_u16(a,uint32(b)+56)=uint16(b1)
*_u16(a,uint32(b)+58)=uint16(av)
b2=av+bZ
*_u16(a,uint32(b)+54)=uint16(b2)
*_u16(a,uint32(b)+52)=uint16(au)
*_u16(a,uint32(b)+50)=uint16(b2)
*_u16(a,uint32(b)+48)=uint16(b1)
*_i32(a,uint32(b)+44)=0
eB=int32(*_u8(a,uint32(l2)+68))
if 2<=uint32(eB){goto aa
}
fo=Fn29288(m,l0,l1,c+-8,l5,e,f,d,c+-28,l7,l6,c+-20,i)
a=m.M
fp=m.ExcPending
if fp!=0{goto a
}
fq=Fn29288(m,l0,l1,c+-12,l5,e,f,d,c+-28,l7,l6,c+-20,i)
a=m.M
fr=m.ExcPending
if fr!=0{goto a
}
fs= *_i32(a,uint32(b)+44)
if fs==0{goto b
}
ft=Fn29288(m,l0,l1,c+-16,l5,e,f,d,c+-28,l7,l6,c+-20,i)
a=m.M
fu=m.ExcPending
if fu!=0{goto a
}
b:cH=1
g=int32(uint32(g)>>(uint(cH)%32))
l=l+4
I=I+cH
goto O
I:Y=aN
goto J
K:H=aO
goto L
M:aQ=H
goto N
ab:fv= *_i32(a,uint32(b)+36)
if I<H{goto ac
}
cI=fv
ad:cJ=cI
goto G
w:goto ab
P:cX=int32(*_u16(a,uint32(l)))
if cX==h&65535{goto ae
}
af: *_i32(a,uint32(l))=h
goto Q
ae:cY=int32(*_u16(a,uint32(l+2)))
if cY==j{goto w
}
goto af
R: *_u16(a,uint32(b)+58)=uint16(aS)
*_u16(a,uint32(b)+56)=uint16(h)
cZ=j+g
*_u16(a,uint32(b)+54)=uint16(cZ)
*_u16(a,uint32(b)+52)=uint16(h)
*_u16(a,uint32(b)+50)=uint16(j)
c0=h-g
*_u16(a,uint32(b)+48)=uint16(c0)
c1= *_i32(a,uint32(b)+56)
*_i32(a,uint32(b)+32)=c1
*_u16(a,uint32(b)+46)=uint16(j)
c2=g+h
*_u16(a,uint32(b)+44)=uint16(c2)
aT=2147483647
aU=c+ -32
Z=0
aV=int32(*_i16(a,uint32(aU)+2))
c3= *_i32(a,uint32(e))
if aV<c3{J=Z
goto m
}
c4= *_i32(a,uint32(e)+4)
if c4<aV{J=Z
goto m
}
aW=int32(*_i16(a,uint32(aU)))
c5= *_i32(a,uint32(e)+8)
if aW<c5{J=Z
goto m
}
c6= *_i32(a,uint32(e)+12)
J=base.B2i32(aW<=c6)
m:if J==0{ac=aT
goto x
}
aX=Fn29291(m,l0,l1,c+-8,f,c+-4)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
aY=c+ -8
c8=m.G0
n=c8-16
m.G0=n
aZ=int32(*_u8(a,uint32(d)+8))
if aZ==4{o=0
goto c
}
fw=int64(*_i32(a,uint32(d)+24))
c9= *_i32(a,uint32(d)+12)
da=int32(*_u16(a,uint32(aY)+2))
a0= *_i32(a,uint32(d))
db=int32(*_u16(a,uint32(a0)+2))
aa=da-db
*_u16(a,uint32(n)+14)=uint16(aa)
a1=15
a2=base.I32_extend16_s(aa)>>(uint(a1)%32)
a3=aa^a2-a2
dc=int32(*_u16(a,uint32(aY)))
dd=int32(*_u16(a,uint32(a0)))
ab=dc-dd
*_u16(a,uint32(n)+12)=uint16(ab)
a4=base.I32_extend16_s(ab)>>(uint(a1)%32)
a5=ab^a4-a4
switch aZ{case 0:goto ag
case 1:goto ah
default:o=0
case 3:goto ai
}
c:m.G0=n+16
K=aX+o
df= *_i32(a,uint32(b)+36)
if uint32(df)<=uint32(K){ac=K
goto x
}
dg= *_i32(a,uint32(b)+56)
*_i32(a,uint32(l5))=dg
*_i32(a,uint32(l6))=aX
dh= *_i32(a,uint32(b)+60)
*_i32(a,uint32(l7))=dh
*_i32(a,uint32(b)+36)=K
ac=K
x:di= *_i32(a,uint32(b)+52)
*_i32(a,uint32(b)+28)=di
a6=c+ -36
ad=0
a7=int32(*_i16(a,uint32(a6)+2))
dj= *_i32(a,uint32(e))
if a7<dj{L=ad
goto n
}
dk= *_i32(a,uint32(e)+4)
if dk<a7{L=ad
goto n
}
a8=int32(*_i16(a,uint32(a6)))
dl= *_i32(a,uint32(e)+8)
if a8<dl{L=ad
goto n
}
dm= *_i32(a,uint32(e)+12)
L=base.B2i32(a8<=dm)
n:if L==0{ag=aT
goto y
}
a9=Fn29291(m,l0,l1,c+-12,f,c+-4)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
ba=c+ -12
do=m.G0
p=do-16
m.G0=p
bb=int32(*_u8(a,uint32(d)+8))
if bb==4{q=0
goto d
}
fx=int64(*_i32(a,uint32(d)+24))
dp= *_i32(a,uint32(d)+12)
dq=int32(*_u16(a,uint32(ba)+2))
bc= *_i32(a,uint32(d))
dr=int32(*_u16(a,uint32(bc)+2))
ae=dq-dr
*_u16(a,uint32(p)+14)=uint16(ae)
bd=15
be=base.I32_extend16_s(ae)>>(uint(bd)%32)
bf=ae^be-be
ds=int32(*_u16(a,uint32(ba)))
dt=int32(*_u16(a,uint32(bc)))
af=ds-dt
*_u16(a,uint32(p)+12)=uint16(af)
bg=base.I32_extend16_s(af)>>(uint(bd)%32)
bh=af^bg-bg
switch bb{case 0:goto aj
case 1:goto ak
default:q=0
case 3:goto al
}
d:m.G0=p+16
N=a9+q
dv= *_i32(a,uint32(b)+36)
if uint32(dv)<=uint32(N){ag=N
goto y
}
dw= *_i32(a,uint32(b)+52)
*_i32(a,uint32(l5))=dw
*_i32(a,uint32(l6))=a9
dx= *_i32(a,uint32(b)+60)
*_i32(a,uint32(l7))=dx
*_i32(a,uint32(b)+36)=N
ag=N
y:dy= *_i32(a,uint32(b)+48)
*_i32(a,uint32(b)+24)=dy
bi=2147483647
bj=c+ -40
ah=0
bk=int32(*_i16(a,uint32(bj)+2))
dz= *_i32(a,uint32(e))
if bk<dz{O=ah
goto o
}
dA= *_i32(a,uint32(e)+4)
if dA<bk{O=ah
goto o
}
bl=int32(*_i16(a,uint32(bj)))
dB= *_i32(a,uint32(e)+8)
if bl<dB{O=ah
goto o
}
dC= *_i32(a,uint32(e)+12)
O=base.B2i32(bl<=dC)
o:if O==0{ak=bi
goto z
}
bm=Fn29291(m,l0,l1,c+-16,f,c+-4)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
bn=c+ -16
dE=m.G0
r=dE-16
m.G0=r
bo=int32(*_u8(a,uint32(d)+8))
if bo==4{s=0
goto e
}
fy=int64(*_i32(a,uint32(d)+24))
dF= *_i32(a,uint32(d)+12)
dG=int32(*_u16(a,uint32(bn)+2))
bp= *_i32(a,uint32(d))
dH=int32(*_u16(a,uint32(bp)+2))
ai=dG-dH
*_u16(a,uint32(r)+14)=uint16(ai)
bq=15
br=base.I32_extend16_s(ai)>>(uint(bq)%32)
bs=ai^br-br
dI=int32(*_u16(a,uint32(bn)))
dJ=int32(*_u16(a,uint32(bp)))
aj=dI-dJ
*_u16(a,uint32(r)+12)=uint16(aj)
bt=base.I32_extend16_s(aj)>>(uint(bq)%32)
bu=aj^bt-bt
switch bo{case 0:goto am
case 1:goto an
default:s=0
case 3:goto ao
}
e:m.G0=r+16
P=bm+s
dL= *_i32(a,uint32(b)+36)
if uint32(dL)<=uint32(P){ak=P
goto z
}
dM= *_i32(a,uint32(b)+48)
*_i32(a,uint32(l5))=dM
*_i32(a,uint32(l6))=bm
dN= *_i32(a,uint32(b)+60)
*_i32(a,uint32(l7))=dN
*_i32(a,uint32(b)+36)=P
ak=P
z:dO= *_i32(a,uint32(b)+44)
*_i32(a,uint32(b)+20)=dO
bv=c+ -44
al=0
bw=int32(*_i16(a,uint32(bv)+2))
dP= *_i32(a,uint32(e))
if bw<dP{Q=al
goto p
}
dQ= *_i32(a,uint32(e)+4)
if dQ<bw{Q=al
goto p
}
bx=int32(*_i16(a,uint32(bv)))
dR= *_i32(a,uint32(e)+8)
if bx<dR{Q=al
goto p
}
dS= *_i32(a,uint32(e)+12)
Q=base.B2i32(bx<=dS)
p:if Q==0{ao=bi
goto A
}
by=Fn29291(m,l0,l1,c+-20,f,c+-4)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
bz=c+ -20
dU=m.G0
t=dU-16
m.G0=t
bA=int32(*_u8(a,uint32(d)+8))
if bA==4{u=0
goto f
}
fz=int64(*_i32(a,uint32(d)+24))
dV= *_i32(a,uint32(d)+12)
dW=int32(*_u16(a,uint32(bz)+2))
bB= *_i32(a,uint32(d))
dX=int32(*_u16(a,uint32(bB)+2))
am=dW-dX
*_u16(a,uint32(t)+14)=uint16(am)
bC=15
bD=base.I32_extend16_s(am)>>(uint(bC)%32)
bE=am^bD-bD
dY=int32(*_u16(a,uint32(bz)))
dZ=int32(*_u16(a,uint32(bB)))
an=dY-dZ
*_u16(a,uint32(t)+12)=uint16(an)
bF=base.I32_extend16_s(an)>>(uint(bC)%32)
bG=an^bF-bF
switch bA{case 0:goto ap
case 1:goto aq
default:u=0
case 3:goto ar
}
f:m.G0=t+16
R=by+u
d1= *_i32(a,uint32(b)+36)
if uint32(d1)<=uint32(R){ao=R
goto A
}
d2= *_i32(a,uint32(b)+44)
*_i32(a,uint32(l5))=d2
*_i32(a,uint32(l6))=by
d3= *_i32(a,uint32(b)+60)
*_i32(a,uint32(l7))=d3
*_i32(a,uint32(b)+36)=R
ao=R
A:bH=0-g
if uint32(ag)<uint32(ac){goto as
}
v=bH
at:d4=v+j
*_u16(a,uint32(b)+42)=uint16(d4)
if uint32(ao)<uint32(ak){goto au
}
w=bH
av:d5=w+h
*_u16(a,uint32(b)+40)=uint16(d5)
d6= *_i32(a,uint32(b)+40)
*_i32(a,uint32(b)+16)=d6
bI=c+ -48
ap=0
bJ=int32(*_i16(a,uint32(bI)+2))
d7= *_i32(a,uint32(e))
if bJ<d7{S=ap
goto q
}
d8= *_i32(a,uint32(e)+4)
if d8<bJ{S=ap
goto q
}
bK=int32(*_i16(a,uint32(bI)))
d9= *_i32(a,uint32(e)+8)
if bK<d9{S=ap
goto q
}
ea= *_i32(a,uint32(e)+12)
S=base.B2i32(bK<=ea)
q:if S==0{k=v
z=w
goto l
}
bL=Fn29291(m,l0,l1,c+-24,f,c+-4)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
bM=c+ -24
ec=m.G0
x=ec-16
m.G0=x
bN=int32(*_u8(a,uint32(d)+8))
if bN==4{y=0
goto g
}
fA=int64(*_i32(a,uint32(d)+24))
ed= *_i32(a,uint32(d)+12)
ee=int32(*_u16(a,uint32(bM)+2))
bO= *_i32(a,uint32(d))
ef=int32(*_u16(a,uint32(bO)+2))
aq=ee-ef
*_u16(a,uint32(x)+14)=uint16(aq)
bP=15
bQ=base.I32_extend16_s(aq)>>(uint(bP)%32)
bR=aq^bQ-bQ
eg=int32(*_u16(a,uint32(bM)))
eh=int32(*_u16(a,uint32(bO)))
ar=eg-eh
*_u16(a,uint32(x)+12)=uint16(ar)
bS=base.I32_extend16_s(ar)>>(uint(bP)%32)
bT=ar^bS-bS
switch bN{case 0:goto aw
case 1:goto ax
default:y=0
case 3:goto ay
}
g:m.G0=x+16
bU=bL+y
ej= *_i32(a,uint32(b)+36)
if uint32(ej)<=uint32(bU){k=v
z=w
goto l
}
ek= *_i32(a,uint32(b)+40)
*_i32(a,uint32(l5))=ek
*_i32(a,uint32(l6))=bL
el= *_i32(a,uint32(b)+60)
*_i32(a,uint32(l7))=el
*_i32(a,uint32(b)+36)=bU
k=v
z=w
goto l
ai:o=(base.I32_extend16_s(a3)+base.I32_extend16_s(a5))>>3
goto c
ah:o=(base.I32_extend16_s(a3)+base.I32_extend16_s(a5))>>2
goto c
ag:de=Fn29264(m,n+12,c9,l2+48)
a=m.M
o=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_s(de)*fw- -8192)>>14))
goto c
al:q=(base.I32_extend16_s(bf)+base.I32_extend16_s(bh))>>3
goto d
ak:q=(base.I32_extend16_s(bf)+base.I32_extend16_s(bh))>>2
goto d
aj:du=Fn29264(m,p+12,dp,l2+48)
a=m.M
q=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_s(du)*fx- -8192)>>14))
goto d
ao:s=(base.I32_extend16_s(bs)+base.I32_extend16_s(bu))>>3
goto e
an:s=(base.I32_extend16_s(bs)+base.I32_extend16_s(bu))>>2
goto e
am:dK=Fn29264(m,r+12,dF,l2+48)
a=m.M
s=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_s(dK)*fy- -8192)>>14))
goto e
ar:u=(base.I32_extend16_s(bE)+base.I32_extend16_s(bG))>>3
goto f
aq:u=(base.I32_extend16_s(bE)+base.I32_extend16_s(bG))>>2
goto f
ap:d0=Fn29264(m,t+12,dV,l2+48)
a=m.M
u=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_s(d0)*fz- -8192)>>14))
goto f
as:v=g
goto at
au:w=g
goto av
ay:y=(base.I32_extend16_s(bR)+base.I32_extend16_s(bT))>>3
goto g
ax:y=(base.I32_extend16_s(bR)+base.I32_extend16_s(bT))>>2
goto g
aw:ei=Fn29264(m,x+12,ed,l2+48)
a=m.M
y=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_s(ei)*fA- -8192)>>14))
goto g
S:as=g
goto T
U:at=g
goto V
W:bW=int32(*_u16(a,uint32(l5)+2))
if bW==j{goto b
}
if aR==0{goto b
}
av=bW
bZ=k
b0=0-z
goto Z
X:bY=0-k
goto Y
aa:eC= *_i32(a,uint32(b)+56)
*_i32(a,uint32(b)+12)=eC
b3=c+ -52
aw=0
b4=int32(*_i16(a,uint32(b3)+2))
eD= *_i32(a,uint32(e))
if b4<eD{T=aw
goto r
}
eE= *_i32(a,uint32(e)+4)
if eE<b4{T=aw
goto r
}
b5=int32(*_i16(a,uint32(b3)))
eF= *_i32(a,uint32(e)+8)
if b5<eF{T=aw
goto r
}
eG= *_i32(a,uint32(e)+12)
T=base.B2i32(b5<=eG)
r:if T==0{goto az
}
b6=Fn29291(m,l0,l1,c+-8,f,c+-4)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
b7=c+ -8
eI=m.G0
A=eI-16
m.G0=A
b8=int32(*_u8(a,uint32(d)+8))
if b8==4{B=0
goto h
}
fB=int64(*_i32(a,uint32(d)+24))
eJ= *_i32(a,uint32(d)+12)
eK=int32(*_u16(a,uint32(b7)+2))
b9= *_i32(a,uint32(d))
eL=int32(*_u16(a,uint32(b9)+2))
ax=eK-eL
*_u16(a,uint32(A)+14)=uint16(ax)
ca=15
cb=base.I32_extend16_s(ax)>>(uint(ca)%32)
cc=ax^cb-cb
eM=int32(*_u16(a,uint32(b7)))
eN=int32(*_u16(a,uint32(b9)))
ay=eM-eN
*_u16(a,uint32(A)+12)=uint16(ay)
cd=base.I32_extend16_s(ay)>>(uint(ca)%32)
ce=ay^cd-cd
switch b8{case 0:goto aA
case 1:goto aB
default:B=0
case 3:goto aC
}
h:m.G0=A+16
cf=b6+B
eP= *_i32(a,uint32(b)+36)
if uint32(eP)<=uint32(cf){U=0
goto B
}
eQ= *_i32(a,uint32(b)+56)
*_i32(a,uint32(l5))=eQ
*_i32(a,uint32(l6))=b6
eR= *_i32(a,uint32(b)+60)
*_i32(a,uint32(l7))=eR
*_i32(a,uint32(b)+36)=cf
U=1
B:eS= *_i32(a,uint32(b)+52)
*_i32(a,uint32(b)+8)=eS
cg=c+ -56
az=0
ch=int32(*_i16(a,uint32(cg)+2))
eT= *_i32(a,uint32(e))
if ch<eT{V=az
goto s
}
eU= *_i32(a,uint32(e)+4)
if eU<ch{V=az
goto s
}
ci=int32(*_i16(a,uint32(cg)))
eV= *_i32(a,uint32(e)+8)
if ci<eV{V=az
goto s
}
eW= *_i32(a,uint32(e)+12)
V=base.B2i32(ci<=eW)
s:if V==0{aC=U
goto C
}
cj=Fn29291(m,l0,l1,c+-12,f,c+-4)
a=m.M
eX=m.ExcPending
if eX!=0{goto a
}
ck=c+ -12
eY=m.G0
C=eY-16
m.G0=C
cl=int32(*_u8(a,uint32(d)+8))
if cl==4{D=0
goto i
}
fC=int64(*_i32(a,uint32(d)+24))
eZ= *_i32(a,uint32(d)+12)
e0=int32(*_u16(a,uint32(ck)+2))
cm= *_i32(a,uint32(d))
e1=int32(*_u16(a,uint32(cm)+2))
aA=e0-e1
*_u16(a,uint32(C)+14)=uint16(aA)
cn=15
co=base.I32_extend16_s(aA)>>(uint(cn)%32)
cp=aA^co-co
e2=int32(*_u16(a,uint32(ck)))
e3=int32(*_u16(a,uint32(cm)))
aB=e2-e3
*_u16(a,uint32(C)+12)=uint16(aB)
cq=base.I32_extend16_s(aB)>>(uint(cn)%32)
cr=aB^cq-cq
switch cl{case 0:goto aD
case 1:goto aE
default:D=0
case 3:goto aF
}
i:m.G0=C+16
cs=cj+D
e5= *_i32(a,uint32(b)+36)
if uint32(e5)<=uint32(cs){aC=U
goto C
}
e6= *_i32(a,uint32(b)+52)
*_i32(a,uint32(l5))=e6
*_i32(a,uint32(l6))=cj
e7= *_i32(a,uint32(b)+60)
*_i32(a,uint32(l7))=e7
*_i32(a,uint32(b)+36)=cs
ct=1
*_i32(a,uint32(b)+44)=ct
aC=ct
C:if aC==0{goto b
}
e8= *_i32(a,uint32(b)+48)
*_i32(a,uint32(b)+4)=e8
cu=c+ -60
aD=0
cv=int32(*_i16(a,uint32(cu)+2))
e9= *_i32(a,uint32(e))
if cv<e9{W=aD
goto t
}
fa= *_i32(a,uint32(e)+4)
if fa<cv{W=aD
goto t
}
cw=int32(*_i16(a,uint32(cu)))
fb= *_i32(a,uint32(e)+8)
if cw<fb{W=aD
goto t
}
fc= *_i32(a,uint32(e)+12)
W=base.B2i32(cw<=fc)
t:if W==0{goto b
}
cx=Fn29291(m,l0,l1,c+-16,f,c+-4)
a=m.M
fd=m.ExcPending
if fd!=0{goto a
}
cy=c+ -16
fe=m.G0
E=fe-16
m.G0=E
cz=int32(*_u8(a,uint32(d)+8))
if cz==4{F=0
goto j
}
fD=int64(*_i32(a,uint32(d)+24))
ff= *_i32(a,uint32(d)+12)
fg=int32(*_u16(a,uint32(cy)+2))
cA= *_i32(a,uint32(d))
fh=int32(*_u16(a,uint32(cA)+2))
aE=fg-fh
*_u16(a,uint32(E)+14)=uint16(aE)
cB=15
cC=base.I32_extend16_s(aE)>>(uint(cB)%32)
cD=aE^cC-cC
fi=int32(*_u16(a,uint32(cy)))
fj=int32(*_u16(a,uint32(cA)))
aF=fi-fj
*_u16(a,uint32(E)+12)=uint16(aF)
cE=base.I32_extend16_s(aF)>>(uint(cB)%32)
cF=aF^cE-cE
switch cz{case 0:goto aG
case 1:goto aH
default:F=0
case 3:goto aI
}
j:m.G0=E+16
cG=cx+F
fl= *_i32(a,uint32(b)+36)
if uint32(fl)<=uint32(cG){goto b
}
fm= *_i32(a,uint32(b)+48)
*_i32(a,uint32(l5))=fm
*_i32(a,uint32(l6))=cx
fn= *_i32(a,uint32(b)+60)
*_i32(a,uint32(l7))=fn
*_i32(a,uint32(b)+36)=cG
goto b
az:U=0
goto B
aC:B=(base.I32_extend16_s(cc)+base.I32_extend16_s(ce))>>3
goto h
aB:B=(base.I32_extend16_s(cc)+base.I32_extend16_s(ce))>>2
goto h
aA:eO=Fn29264(m,A+12,eJ,l2+48)
a=m.M
B=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_s(eO)*fB- -8192)>>14))
goto h
aF:D=(base.I32_extend16_s(cp)+base.I32_extend16_s(cr))>>3
goto i
aE:D=(base.I32_extend16_s(cp)+base.I32_extend16_s(cr))>>2
goto i
aD:e4=Fn29264(m,C+12,eZ,l2+48)
a=m.M
D=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_s(e4)*fC- -8192)>>14))
goto i
aI:F=(base.I32_extend16_s(cD)+base.I32_extend16_s(cF))>>3
goto j
aH:F=(base.I32_extend16_s(cD)+base.I32_extend16_s(cF))>>2
goto j
aG:fk=Fn29264(m,E+12,ff,l2+48)
a=m.M
F=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_s(fk)*fD- -8192)>>14))
goto j
ac:cI=2147483647
goto ad
}
func Fn29975(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32){a:=m.M
var cJ,q,r,cK,cL,N,f,cM,cN,g,O,P,Q,R,S,T int32
var U,s,V,W,X,Y,Z,aa,cO,ab,ac,ad,ae,af,cP,ag int32
var h,ah,cQ,ai,t,aj,ak,al,am,an,ao,ap,aq,ar,as,at int32
var au,av,aw,u,cR,ax,ay,az,aA,aB,cS,b,aC,i,j,c int32
var k,l,n,o,cT,v,w,cU,cV,aD,d,cW,cX,e,aE,aF int32
var aG,aH,aI,aJ,aK,aL,aM,aN,x,aO,aP,aQ,aR,aS,aT,cY int32
var y,cZ,z,A,aU,aV,aW,aX,aY,aZ,a0,a1,B,a2,a3,a4 int32
var a5,a6,a7,c0,a8,a9,ba,bb,bc,bd,be,c1,bf,bg,bh,bi int32
var bj,c2,p,c3,bk,C,bl,bm,bn,bo,bp,bq,br,bs,bt,bu int32
var bv,bw,bx,by,D,c4,c5,bz,E,bA,bB,bC,bD,bE,bF,bG int32
var bH,bI,bJ,bK,bL,bM,bN,F,c6,bO,bP,bQ,bR,bS,bT,bU int32
var c7,bV,bW,bX,bY,bZ,c8,b0,b1,G,H,b2,b3,c9,b4,I int32
var b5,b6,b7,b8,b9,ca,cb,cc,cd,ce,cf,cg,ch,ci,J,da int32
var cj,ck,cl,cm,cn,db,co,dc,cp,K,cq,cr,cs,ct,cu,cv int32
var cw,cx,cy,cz,cA,cB,cC,cD,L,dd,cE,cF,cG,cH,cI,de int32
cJ=int32(*_u8(a,uint32(l0)))
q=8
r=int32(uint32(cJ*19077)>>(uint(q)%32))
cK=int32(*_u8(a,uint32(l4)))
cL=int32(*_u8(a,uint32(l5)))
N=16
f=cK|cL<<(uint(N)%32)
cM=int32(*_u8(a,uint32(l2)))
cN=int32(*_u8(a,uint32(l3)))
g=cM|cN<<(uint(N)%32)
O=f+g*3+131074
P=int32(uint32(O)>>18)
Q=255
R=int32(uint32(O)>>2)&Q
S=r-(int32(uint32(P*13320)>>(uint(q)%32))+int32(uint32(R*6419)>>(uint(q)%32)))
T=S+8708
if-8708<=S{U=Q
}else{U=0
}
if uint32(T)<16384{s=int32(uint32(T)>>6)
}else{s=U
}
V=int32(uint32(P*26149)>>8)+r
W=14234
X=V-W
Y=248
if uint32(W)<=uint32(V){Z=Y
}else{Z=0
}
if uint32(X)<16384{aa=int32(uint32(X)>>6)&Y
}else{aa=Z
}
cO=int32(uint32(s)>>5)|aa
*_u8(a,uint32(l6))=uint8(cO)
ab=int32(uint32(R*33050)>>8)+r
ac=17685
ad=ab-ac
if uint32(ac)<=uint32(ab){ae=248
}else{ae=0
}
if uint32(ad)<16384{af=int32(uint32(ad)>>6)
}else{af=ae
}
cP=s<<3&224|int32(uint32(af)>>3)
*_u8(a,uint32(l6)+1)=uint8(cP)
ag=1
h=l8-ag
ah=h>>(uint(ag)%32)
if l1!=0{cQ=int32(*_u8(a,uint32(l1)))
ai=8
t=int32(uint32(cQ*19077)>>(uint(ai)%32))
aj=g+f*3+131074
ak=int32(uint32(aj)>>18)
al=t+int32(uint32(ak*26149)>>(uint(ai)%32))
am=14234
an=al-am
ao=248
if uint32(am)<=uint32(al){ap=ao
}else{ap=0
}
if uint32(an)<16384{aq=int32(uint32(an)>>6)&ao
}else{aq=ap
}
ar=255
as=int32(uint32(aj)>>2)&ar
at=8
au=t-(int32(uint32(as*6419)>>(uint(at)%32))+int32(uint32(ak*13320)>>(uint(at)%32)))
av=au+8708
if-8708<=au{aw=ar
}else{aw=0
}
if uint32(av)<16384{u=int32(uint32(av)>>6)
}else{u=aw
}
cR=aq|int32(uint32(u)>>5)
*_u8(a,uint32(l7))=uint8(cR)
ax=t+int32(uint32(as*33050)>>8)
ay=17685
az=ax-ay
if uint32(ay)<=uint32(ax){aA=248
}else{aA=0
}
if uint32(az)<16384{aB=int32(uint32(az)>>6)
}else{aB=aA
}
cS=u<<3&224|int32(uint32(aB)>>3)
*_u8(a,uint32(l7)+1)=uint8(cS)
}else{}
if ah<=0{G=f
H=g
}else{b=1
aC=0
i=aC
j=l0+b
c=aC
k=g
l=f
n=l1+b
for{o=i+l6
cT=int32(*_u8(a,uint32(j)))
v=8
w=int32(uint32(cT*19077)>>(uint(v)%32))
cU=int32(*_u8(a,uint32(c+(l4+b))))
cV=int32(*_u8(a,uint32(c+(l5+b))))
aD=16
d=cU|cV<<(uint(aD)%32)
cW=int32(*_u8(a,uint32(c+(l2+b))))
cX=int32(*_u8(a,uint32(c+(l3+b))))
e=cW|cX<<(uint(aD)%32)
aE=d+(e+(k+l))+524296
aF=1
aG=int32(uint32(aE+(e+l)<<(uint(aF)%32))>>3)
aH=aG+k
aI=int32(uint32(aH)>>17)
aJ=255
aK=int32(uint32(aH)>>(uint(aF)%32))&aJ
aL=w-(int32(uint32(aI*13320)>>(uint(v)%32))+int32(uint32(aK*6419)>>(uint(v)%32)))
aM=aL+8708
if-8708<=aL{aN=aJ
}else{aN=0
}
if uint32(aM)<16384{x=int32(uint32(aM)>>6)
}else{x=aN
}
aO=int32(uint32(aI*26149)>>8)+w
aP=14234
aQ=aO-aP
aR=248
if uint32(aP)<=uint32(aO){aS=aR
}else{aS=0
}
if uint32(aQ)<16384{aT=int32(uint32(aQ)>>6)&aR
}else{aT=aS
}
cY=int32(uint32(x)>>5)|aT
*_u8(a,uint32(o+2))=uint8(cY)
y=1
cZ=int32(*_u8(a,uint32(j+y)))
z=8
A=int32(uint32(cZ*19077)>>(uint(z)%32))
aU=int32(uint32(aE+(d+k)<<(uint(y)%32))>>3)
aV=aU+e
aW=int32(uint32(aV)>>17)
aX=255
aY=int32(uint32(aV)>>(uint(y)%32))&aX
aZ=A-(int32(uint32(aW*13320)>>(uint(z)%32))+int32(uint32(aY*6419)>>(uint(z)%32)))
a0=aZ+8708
if-8708<=aZ{a1=aX
}else{a1=0
}
if uint32(a0)<16384{B=int32(uint32(a0)>>6)
}else{B=a1
}
a2=int32(uint32(aW*26149)>>8)+A
a3=14234
a4=a2-a3
a5=248
if uint32(a3)<=uint32(a2){a6=a5
}else{a6=0
}
if uint32(a4)<16384{a7=int32(uint32(a4)>>6)&a5
}else{a7=a6
}
c0=int32(uint32(B)>>5)|a7
*_u8(a,uint32(o+4))=uint8(c0)
a8=3
a9=int32(uint32(aK*33050)>>8)+w
ba=17685
bb=a9-ba
if uint32(ba)<=uint32(a9){bc=248
}else{bc=0
}
if uint32(bb)<16384{bd=int32(uint32(bb)>>6)
}else{bd=bc
}
be=3
c1=x<<(uint(a8)%32)&224|int32(uint32(bd)>>(uint(be)%32))
*_u8(a,uint32(o+a8))=uint8(c1)
bf=int32(uint32(aY*33050)>>8)+A
bg=17685
bh=bf-bg
if uint32(bg)<=uint32(bf){bi=248
}else{bi=0
}
if uint32(bh)<16384{bj=int32(uint32(bh)>>6)
}else{bj=bi
}
c2=B<<(uint(be)%32)&224|int32(uint32(bj)>>3)
*_u8(a,uint32(o+5))=uint8(c2)
if l1!=0{p=i+l7
c3=int32(*_u8(a,uint32(n)))
bk=8
C=int32(uint32(c3*19077)>>(uint(bk)%32))
bl=l+aU
bm=int32(uint32(bl)>>17)
bn=C+int32(uint32(bm*26149)>>(uint(bk)%32))
bo=14234
bp=bn-bo
bq=248
if uint32(bo)<=uint32(bn){br=bq
}else{br=0
}
if uint32(bp)<16384{bs=int32(uint32(bp)>>6)&bq
}else{bs=br
}
bt=255
bu=int32(uint32(bl)>>1)&bt
bv=8
bw=C-(int32(uint32(bu*6419)>>(uint(bv)%32))+int32(uint32(bm*13320)>>(uint(bv)%32)))
bx=bw+8708
if-8708<=bw{by=bt
}else{by=0
}
if uint32(bx)<16384{D=int32(uint32(bx)>>6)
}else{D=by
}
c4=bs|int32(uint32(D)>>5)
*_u8(a,uint32(p+2))=uint8(c4)
c5=int32(*_u8(a,uint32(n+1)))
bz=8
E=int32(uint32(c5*19077)>>(uint(bz)%32))
bA=d+aG
bB=int32(uint32(bA)>>17)
bC=E+int32(uint32(bB*26149)>>(uint(bz)%32))
bD=14234
bE=bC-bD
bF=248
if uint32(bD)<=uint32(bC){bG=bF
}else{bG=0
}
if uint32(bE)<16384{bH=int32(uint32(bE)>>6)&bF
}else{bH=bG
}
bI=255
bJ=int32(uint32(bA)>>1)&bI
bK=8
bL=E-(int32(uint32(bJ*6419)>>(uint(bK)%32))+int32(uint32(bB*13320)>>(uint(bK)%32)))
bM=bL+8708
if-8708<=bL{bN=bI
}else{bN=0
}
if uint32(bM)<16384{F=int32(uint32(bM)>>6)
}else{F=bN
}
c6=bH|int32(uint32(F)>>5)
*_u8(a,uint32(p+4))=uint8(c6)
bO=3
bP=C+int32(uint32(bu*33050)>>8)
bQ=17685
bR=bP-bQ
if uint32(bQ)<=uint32(bP){bS=248
}else{bS=0
}
if uint32(bR)<16384{bT=int32(uint32(bR)>>6)
}else{bT=bS
}
bU=3
c7=D<<(uint(bO)%32)&224|int32(uint32(bT)>>(uint(bU)%32))
*_u8(a,uint32(p+bO))=uint8(c7)
bV=E+int32(uint32(bJ*33050)>>8)
bW=17685
bX=bV-bW
if uint32(bW)<=uint32(bV){bY=248
}else{bY=0
}
if uint32(bX)<16384{bZ=int32(uint32(bX)>>6)
}else{bZ=bY
}
c8=F<<(uint(bU)%32)&224|int32(uint32(bZ)>>3)
*_u8(a,uint32(p+5))=uint8(c8)
}else{}
b0=2
b1=c+1
if ah!=b1{i=i+4
j=j+b0
c=b1
k=e
l=d
n=n+b0
continue
}
break
break
}
G=d
H=e
}
if l8&1!=0{}else{b2=h<<1
b3=l6+b2
c9=int32(*_u8(a,uint32(l0+h)))
b4=8
I=int32(uint32(c9*19077)>>(uint(b4)%32))
b5=G+H*3+131074
b6=int32(uint32(b5)>>18)
b7=I+int32(uint32(b6*26149)>>(uint(b4)%32))
b8=14234
b9=b7-b8
ca=248
if uint32(b8)<=uint32(b7){cb=ca
}else{cb=0
}
if uint32(b9)<16384{cc=int32(uint32(b9)>>6)&ca
}else{cc=cb
}
cd=255
ce=int32(uint32(b5)>>2)&cd
cf=8
cg=I-(int32(uint32(ce*6419)>>(uint(cf)%32))+int32(uint32(b6*13320)>>(uint(cf)%32)))
ch=cg+8708
if-8708<=cg{ci=cd
}else{ci=0
}
if uint32(ch)<16384{J=int32(uint32(ch)>>6)
}else{J=ci
}
da=cc|int32(uint32(J)>>5)
*_u8(a,uint32(b3))=uint8(da)
cj=I+int32(uint32(ce*33050)>>8)
ck=17685
cl=cj-ck
if uint32(ck)<=uint32(cj){cm=248
}else{cm=0
}
if uint32(cl)<16384{cn=int32(uint32(cl)>>6)
}else{cn=cm
}
db=J<<3&224|int32(uint32(cn)>>3)
*_u8(a,uint32(b3)+1)=uint8(db)
if l1==0{}else{co=l7+b2
dc=int32(*_u8(a,uint32(l1+h)))
cp=8
K=int32(uint32(dc*19077)>>(uint(cp)%32))
cq=H+G*3+131074
cr=int32(uint32(cq)>>18)
cs=K+int32(uint32(cr*26149)>>(uint(cp)%32))
ct=14234
cu=cs-ct
cv=248
if uint32(ct)<=uint32(cs){cw=cv
}else{cw=0
}
if uint32(cu)<16384{cx=int32(uint32(cu)>>6)&cv
}else{cx=cw
}
cy=255
cz=int32(uint32(cq)>>2)&cy
cA=8
cB=K-(int32(uint32(cz*6419)>>(uint(cA)%32))+int32(uint32(cr*13320)>>(uint(cA)%32)))
cC=cB+8708
if-8708<=cB{cD=cy
}else{cD=0
}
if uint32(cC)<16384{L=int32(uint32(cC)>>6)
}else{L=cD
}
dd=cx|int32(uint32(L)>>5)
*_u8(a,uint32(co))=uint8(dd)
cE=K+int32(uint32(cz*33050)>>8)
cF=17685
cG=cE-cF
if uint32(cF)<=uint32(cE){cH=248
}else{cH=0
}
if uint32(cG)<16384{cI=int32(uint32(cG)>>6)
}else{cI=cH
}
de=L<<3&224|int32(uint32(cI)>>3)
*_u8(a,uint32(co)+1)=uint8(de)
}
}
return
}
func Fn31362(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,cV,d,x,aI,aJ,aK,aL,S,cW,y,z,aM,aN,aO,cX int32
var cY,cZ,c0,c1,c2,c3,c4,c5,c6,c7,aP,n,c8,aQ,aR,aS int32
var aT,aU,c9,da,db,dc,A,dd,B,de,aV,T,df,o,U,p int32
var aW,aX,aY,aZ,a0,a1,a2,a3,a4,V,q,a5,a6,a7,a8,a9 int32
var ba,bb,bc,W,X,C,j,Y,dg,dh,di,Z,aa,dj,bd,be int32
var bf,b,k,t,D,ab,E,ac,bg,bh,bi,bj,bk,ad,dk,bl int32
var dl,dm,bm,bn,bo,bp,ae,bq,br,dn,do,bs,bt,bu,dp,dq int32
var bv,bw,dr,ds,F,dt,bx,by,af,ag,ah,ai,bz,bA,aj,bB int32
var ak,bC,al,du,bD,bE,am,bF,g,bG,G,dv,bH,dw,bI,bJ int32
var bK,dx,bL,bM,bN,bO,bP,r,bQ,bR,bS,bT,h,bU,e,bV int32
var bW,bX,bY,l,bZ,b0,dy,dz,b1,b2,s,dA,an,b3,b4,b5 int32
var ao,ap,aq,u,ar,H,as,I,b6,at,b7,b8,b9,ca,f,cb int32
var dB,dC,dD,cc,cd,au,av,dE,ce,dF,cf,aw,dG,ax,cg,dH int32
var dI,dJ,ch,ci,c,v,ay,cj,az,ck,dK,cl,cm,aA,dL,aB int32
var aC,cn,dM,aD,dN,co,aE,dO,aF,dP,aG,cp,cq,J,cr,K int32
var cs,ct,cu,cv,cw,L,cx,N,cy,cz,cA,cB,cC,cD,O,cE int32
var cF,P,cG,cH,cI,cJ,cK,dQ,Q,dR,cL,dS int32
var R,aH,cM,cN,cO,cP,w,cQ,cR,cS,cT,cU int64
_=dA
i=0
cV=m.G0
d=cV-16
m.G0=d
*_i32(a,uint32(l0)+1412)=i
*_i32(a,uint32(l0)+1400)=i
*_i32(a,uint32(l0)+64)=i
*_i32(a,uint32(l0)+52)=i
*_i32(a,uint32(l0)+36)=i
*_i32(a,uint32(l0)+24)=i
*_i32(a,uint32(d)+12)=i
x= *_i32(a,uint32(l0))
aI= *_i32(a,uint32(l0)+16)
aJ= *_i32(a,uint32(l0)+8)
aK= *_i32(a,uint32(l0)+12)
aL= *_i32(a,uint32(l0)+4)
S=int32(*_u16(a,uint32(l1)))
if uint32(S)<=8{goto n
}
y= *_i32(a,uint32(l0)+32)
if S<=y{goto h
}
z=(S+3)&131068
aM= *_i32(a,uint32(l0)+40)
if aM==l0+2760{goto o
}
aO=aM
p:cX=Fn30732(m,x,4,y,z,aO,d+12)
a=m.M
cY=m.ExcPending
if cY!=0{goto c
}
*_i32(a,uint32(l0)+40)=cX
cZ= *_i32(a,uint32(d)+12)
if cZ!=0{goto a
}
c0= *_i32(a,uint32(l0)+44)
c1=Fn30732(m,x,4,y,z,c0,d+12)
a=m.M
c2=m.ExcPending
if c2!=0{goto c
}
*_i32(a,uint32(l0)+44)=c1
c3= *_i32(a,uint32(d)+12)
if c3!=0{goto a
}
c4= *_i32(a,uint32(l0)+48)
c5=Fn30732(m,x,4,y,z,c4,d+12)
a=m.M
c6=m.ExcPending
if c6!=0{goto c
}
*_i32(a,uint32(l0)+48)=c5
c7= *_i32(a,uint32(d)+12)
if c7!=0{goto a
}
aP=z
q: *_i32(a,uint32(l0)+32)=aP
h:n=int32(*_u16(a,uint32(l1)+2))
if uint32(n)<=94{goto r
}
aQ= *_i32(a,uint32(l0)+20)
if n+2<=aQ{A=n
goto d
}
aR=(n+11)&131064
aS= *_i32(a,uint32(l0)+28)
if aS==l0+2856{goto s
}
aU=aS
t:c9=Fn30732(m,x,40,aQ,aR,aU,d+12)
a=m.M
da=m.ExcPending
if da!=0{goto c
}
*_i32(a,uint32(l0)+28)=c9
db= *_i32(a,uint32(d)+12)
if db!=0{goto a
}
*_i32(a,uint32(l0)+20)=aR
dc=int32(*_u16(a,uint32(l1)+2))
A=dc
d: *_i32(a,uint32(l0)+24)=A
*_i32(a,uint32(l0)+1424)= -1
*_i32(a,uint32(l0)+76)=2
dd=int32(*_u16(a,uint32(l1)))
*_i32(a,uint32(l0)+36)=dd
B=0
if l1==B{W=B
goto e
}
de=int32(*_u16(a,uint32(l1)+2))
if de==0{W=B
goto e
}
aV=int32(*_u16(a,uint32(l1)))
if aV==0{goto i
}
T= *_i32(a,uint32(l1)+4)
df= *_i32(a,uint32(l1)+12)
R=0
o= -1
U=B
u:p=int32(*_u16(a,uint32(df+U<<1)))
if p<=o{w=R
goto j
}
aW=T+p<<3
aX= *_i32(a,uint32(aW))
aY= *_i32(a,uint32(aW)+4)
if(p-o)&1==0{goto v
}
aZ=o+1
a0=T+aZ<<3
a1= *_i32(a,uint32(a0)+4)
a2= *_i32(a,uint32(a0))
a3=a1
aH=(base.I64_extend_i32_s(a1)-base.I64_extend_i32_s(aY))*(base.I64_extend_i32_s(a2)+base.I64_extend_i32_s(aX))+R
a4=a2
V=aZ
w:if o==p-1{w=aH
goto j
}
q=T+12+V<<3
a5=a3
cM=aH
a6=a4
a7=p-V
x:a8=4
cN=int64(*_i32(a,uint32(q-a8)))
a9= *_i32(a,uint32(q+a8))
ba= *_i32(a,uint32(q+8))
cO=int64(*_i32(a,uint32(q)))
cP=(cN+base.I64_extend_i32_s(a9))*(base.I64_extend_i32_s(ba)-cO)+((base.I64_extend_i32_s(a6)+cN)*(cO-base.I64_extend_i32_s(a5))+cM)
bb=a7-2
if bb!=0{q=q+16
a5=ba
cM=cP
a6=a9
a7=bb
goto x
}
w=cP
j:bc=U+1
if bc!=aV{R=w
o=p
U=bc
goto u
}
if 0<w{goto y
}
if w==0{goto i
}
X=0
k:if X==1{goto z
}
A: *_i32(a,uint32(l0)+12)=aK
*_i32(a,uint32(l0)+4)=aL
*_i32(a,uint32(l0)+16)=aI
*_i32(a,uint32(l0)+8)=aJ
C= *_i32(a,uint32(l0)+24)
if C==0{goto a
}
j= *_i32(a,uint32(l0)+28)
Y=j+C*40
dg= *_i32(a,uint32(l0)+2756)
dh= *_i32(a,uint32(dg)+4)
di=int32(*_u16(a,uint32(dh)+68))
Z=int32(uint32(di*20)>>11)
aa= *_i32(a,uint32(l1)+12)
if 0<C{goto B
}
C:bA= *_i32(a,uint32(l0)+36)
if 0<bA{goto D
}
E:if C<=0{goto a
}
f=j
F:cb=int32(*_u16(a,uint32(f)))
if cb&16!=0{goto b
}
dB=int32(*_u8(a,uint32(f+2)))
if dB!=4{goto b
}
dC=int32(*_u8(a,uint32(f+3)))
if dC!=4{goto b
}
dD= *_i32(a,uint32(f+24))
cc=40
cd=dD*cc
au=f+cd
av=12
dE=int32(*_i16(a,uint32(au+av)))
ce=int32(*_i16(a,uint32(f+av)))
dF= *_i32(a,uint32(f+28))
cf=dF*cc
aw=f+cf
dG=int32(*_i16(a,uint32(aw+av)))
if dE-ce^(ce-dG)<0{goto b
}
ax=14
cg=int32(*_i16(a,uint32(f+ax)))
dH=int32(*_i16(a,uint32(aw+ax)))
dI=int32(*_i16(a,uint32(au+ax)))
if cg-dH^(dI-cg)<0{goto b
}
dJ=cb|16
*_u16(a,uint32(f))=uint16(dJ)
ch=base.I32_div_s(cd-cf,int32(40))
*_i32(a,uint32(aw+24))=ch
*_i32(a,uint32(au+28))=0-ch
b:ci=f+40
if uint32(ci)<uint32(Y){f=ci
goto F
}
c=j
G:v=int32(*_u16(a,uint32(c)))
if v&16!=0{goto f
}
if v&3!=0{Q=v
goto g
}
ay=int32(*_u8(a,uint32(c+3)))
cj=int32(*_u8(a,uint32(c+2)))
if ay==cj{goto H
}
if base.I32_extend8_s(cj)!=0-base.I32_extend8_s(ay){goto f
}
Q=v
g:dR=Q|16
*_u16(a,uint32(c))=uint16(dR)
f:cL=c+40
if uint32(cL)<uint32(Y){c=cL
goto G
}
a:dS= *_i32(a,uint32(d)+12)
m.G0=d+16
return dS
n:cW= *_i32(a,uint32(l0)+40)
if cW!=0{goto h
}
*_i32(a,uint32(l0)+48)=l0+2824
*_i32(a,uint32(l0)+44)=l0+2792
*_i32(a,uint32(l0)+40)=l0+2760
aP=8
goto q
o:aN=0
*_i32(a,uint32(l0)+48)=aN
*_i64(a,uint32(l0)+40)=0
aO=aN
goto p
c:return 0
r:c8= *_i32(a,uint32(l0)+28)
if c8!=0{A=n
goto d
}
*_i32(a,uint32(l0)+20)=96
*_i32(a,uint32(l0)+28)=l0+2856
A=n
goto d
s:aT=0
*_i32(a,uint32(l0)+28)=aT
aU=aT
goto t
e:X=W
goto k
i:W=2
goto e
v:a3=aY
aH=R
a4=aX
V=o
goto w
y:X=1
goto k
z: *_i32(a,uint32(l0)+1424)=1
*_i32(a,uint32(l0)+76)= -2
goto A
B:dj= *_i32(a,uint32(l1)+8)
bd= *_i32(a,uint32(l1)+4)
be=int32(*_u16(a,uint32(aa)))
bf=j+be*40
b=j
k=bf
t=bf
D=bd
ab=dj
E=be
ac=i
I:bg=b+12
bh= *_i32(a,uint32(D))
*_u16(a,uint32(bg))=uint16(bh)
bi=b+14
bj=4
bk= *_i32(a,uint32(D+bj))
*_u16(a,uint32(bi))=uint16(bk)
ad=2
dk=1028
*_u16(a,uint32(b+ad))=uint16(dk)
bl=bd+E&65535<<3
dl= *_i32(a,uint32(bl))
*_u16(a,uint32(t)+12)=uint16(dl)
dm= *_i32(a,uint32(bl)+4)
*_u16(a,uint32(t)+14)=uint16(dm)
cQ=base.I64_extend_i32_s(bh)*base.I64_extend_i32_s(aL)
cR=63
cS=32768
cT=16
bm=aJ+base.I32_wrap_i64(int64(uint64(cQ+cQ>>(uint(cR)%64)+cS)>>(uint(cT)%64)))
*_i32(a,uint32(b+16))=bm
*_i32(a,uint32(b+bj))=bm
cU=base.I64_extend_i32_s(bk)*base.I64_extend_i32_s(aK)
bn=aI+base.I32_wrap_i64(int64(uint64(cU+cU>>(uint(cR)%64)+cS)>>(uint(cT)%64)))
*_i32(a,uint32(b+20))=bn
*_i32(a,uint32(b+8))=bn
bo=1
bp=int32(*_u8(a,uint32(ab)))
if bp&bo!=0{goto J
}
ae=bp&ad
K:if ae==2{goto L
}
bq=0
M:if ae!=0{goto N
}
br=1
O: *_u16(a,uint32(b))=uint16(br)
dn=int32(*_i16(a,uint32(bi)))
do=int32(*_i16(a,uint32(k)+14))
bs=dn-do
bt=31
bu=bs>>(uint(bt)%32)
dp=int32(*_i16(a,uint32(bg)))
dq=int32(*_i16(a,uint32(k)+12))
bv=dp-dq
bw=bv>>(uint(bt)%32)
if uint32(bs^bu-bu+(bv^bw-bw))<uint32(Z){goto P
}
Q: *_i32(a,uint32(k)+32)=b
*_i32(a,uint32(b+36))=k
if b!=t{goto R
}
F=ac+1
dt=int32(*_u16(a,uint32(l1)))
if dt<=F{goto S
}
bx=int32(*_u16(a,uint32(aa+F<<1)))
by=j+bx*40
af=by
ag=by
ah=bx
ai=F
l:bz=b+40
if uint32(bz)<uint32(Y){b=bz
k=af
t=ag
D=D+8
ab=ab+1
E=ah
ac=ai
goto I
}
goto C
J:ae=bo
goto K
L:bq=ad
goto M
N:br=bq
goto O
P:dr=int32(*_u16(a,uint32(k)))
ds=dr|32
*_u16(a,uint32(k))=uint16(ds)
goto Q
R:af=b
ag=t
ah=E
ai=ac
goto l
S:af=b
ag=b
ah=E
ai=F
goto l
D:aj= *_i32(a,uint32(l0)+40)
bB=aj+bA<<2
ak=aj
bC=0
al=aa
T: *_i32(a,uint32(ak))=j+bC*40
du=int32(*_u16(a,uint32(al)))
bD=ak+4
if uint32(bD)<uint32(bB){ak=bD
bC=du+1
al=al+2
goto T
}
bE=1
am=aj
U:bF= *_i32(a,uint32(am))
g=bF
V:bG=int32(*_i16(a,uint32(g)+12))
G= *_i32(a,uint32(g)+36)
if bF==G{goto W
}
bH=int32(*_i16(a,uint32(g)+14))
dw=int32(*_i16(a,uint32(G)+14))
bI=bH-dw
bJ=31
bK=bI>>(uint(bJ)%32)
dx=int32(*_i16(a,uint32(G)+12))
bL=bG-dx
bM=bL>>(uint(bJ)%32)
if bI^bK-bK+(bL^bM-bM)<Z<<(uint(bE)%32)-bE{g=G
goto V
}
bN=bH
X: *_i64(a,uint32(g)+24)=0
bO=0
bP=bG
r=g
bQ=bO
bR=bO
bS=g
bT=bN
Y:h= *_i32(a,uint32(bS)+32)
bU=int32(*_i16(a,uint32(h)+14))
e=bU-base.I32_extend16_s(bT)+bR
bV=31
bW=e>>(uint(bV)%32)
bX=e^bW-bW
bY=int32(*_i16(a,uint32(h)+12))
l=bY-base.I32_extend16_s(bP)+bQ
bZ=l>>(uint(bV)%32)
b0=l^bZ-bZ
if uint32(bX+b0)<uint32(Z){goto Z
}
b1=base.I32_div_s(h-r,int32(40))
*_i32(a,uint32(r)+24)=b1
b2=0
*_i32(a,uint32(h)+28)=b2-b1
s=b2-l
if l<=e{goto aa
}
if s<=e{ao=l
ap=bX
aq=1
goto m
}
ao=0-e
ap=b0
aq=254
m:if ao<=ap*14{goto ab
}
u=aq
ac: *_u8(a,uint32(r)+3)=uint8(u)
ar= *_i32(a,uint32(r)+32)
if h!=ar{goto ad
}
I=ar
ae: *_u8(a,uint32(h)+2)=uint8(u)
b6=base.I32_div_s(g-I,int32(40))
*_i32(a,uint32(I)+24)=b6
at=0
*_i32(a,uint32(g)+28)=at-b6
b7=I
b8=at
b9=at
af:if h!=g{bP=bY
r=b7
bQ=b8
bR=b9
bS=h
bT=bU
goto Y
}
ca=am+4
if uint32(ca)<uint32(bB){am=ca
goto U
}
goto E
W:dv=int32(*_u16(a,uint32(g)+14))
bN=dv
goto X
Z:dy=int32(*_u16(a,uint32(h)))
dz=dy|16
*_u16(a,uint32(h))=uint16(dz)
b7=r
b8=l
b9=e
goto af
aa:dA=base.B2i32(e<s)
if e<s{goto ag
}
an=l
ah:b3=an>>31
if s<e{goto ai
}
b4=s
aj:if e<s{goto ak
}
b5=2
al:ao=b4
ap=an^b3-b3
aq=b5
goto m
ag:an=e
goto ah
ai:b4=e
goto aj
ak:b5= -1
goto al
ab:u=4
goto ac
ad:H=ar
am: *_u8(a,uint32(H)+3)=uint8(u)
*_u8(a,uint32(H)+2)=uint8(u)
as= *_i32(a,uint32(H)+32)
if as!=h{H=as
goto am
}
I=as
goto ae
H:if ay!=4{Q=v
goto g
}
az=12
ck=int32(*_i16(a,uint32(c+az)))
dK= *_i32(a,uint32(c+28))
cl=40
cm=dK*cl
aA=c+cm
dL=int32(*_i16(a,uint32(aA+az)))
aB=ck-dL
aC=14
cn=int32(*_i16(a,uint32(c+aC)))
dM=int32(*_i16(a,uint32(aA+aC)))
aD=cn-dM
dN= *_i32(a,uint32(c+24))
co=dN*cl
aE=c+co
dO=int32(*_i16(a,uint32(aE+az)))
aF=dO-ck
dP=int32(*_i16(a,uint32(aE+aC)))
aG=dP-cn
cp=31
cq=aF>>(uint(cp)%32)
J=aF^cq-cq
cr=aG>>(uint(cp)%32)
K=aG^cr-cr
if uint32(J)<uint32(K){goto an
}
cs=K
ao:ct=3
if uint32(K)<uint32(J){goto ap
}
cu=K
aq:cv=31
cw=aB>>(uint(cv)%32)
L=aB^cw-cw
cx=aD>>(uint(cv)%32)
N=aD^cx-cx
if uint32(L)<uint32(N){goto ar
}
cy=N
as:cz=3
if uint32(N)<uint32(L){goto at
}
cA=N
au:cB=aB+aF
cC=31
cD=cB>>(uint(cC)%32)
O=cB^cD-cD
cE=aD+aG
cF=cE>>(uint(cC)%32)
P=cE^cF-cF
if uint32(O)<uint32(P){goto av
}
cG=P
aw:cH=3
if uint32(P)<uint32(O){goto ax
}
cI=P
ay:cJ=int32(uint32(cG*cH)>>(uint(cH)%32))+cI
if base.B2i32(int32(uint32(cs*ct)>>(uint(ct)%32))+cu+(int32(uint32(cy*cz)>>(uint(cz)%32))+cA)-cJ<int32(uint32(cJ)>>4))==0{goto f
}
cK=base.I32_div_s(co-cm,int32(40))
*_i32(a,uint32(aA+24))=cK
*_i32(a,uint32(aE+28))=0-cK
dQ=int32(*_u16(a,uint32(c)))
Q=dQ
goto g
an:cs=J
goto ao
ap:cu=J
goto aq
ar:cy=L
goto as
at:cA=L
goto au
av:cG=O
goto aw
ax:cI=O
goto ay
}
func Fn32378(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,aw,b2,ax,ay,R,az,aA,j,S,q,aB,aC,T,U,b3 int32
var r,s,V,t,W,aD,X,c,aE,Y,aF,k,aG,aH,aI,Z int32
var aJ,aK,aL,e,aM,aa,b,f,ab,aN,u,v,aO,w,b4,aP int32
var b5,aQ,b6,ac,b7,aR,aS,aT,x,aU,b8,aV,aW,aX,aY,aZ int32
var g,ad,y,z,A,a0,a1,a2,B,a3,a4,a5,a6,a7,a8,ae int32
var a9,ba,C,bb,bc,D,E,F,af,bd,be,G,H,bf,bg,bh int32
var bi,bj,bk,b9,ca,I,cb,bl,bm,cc,h,ag,l,bn,bo,bp int32
var ah,bq,br,cd,bs,ce,i,bt,cf,cg,J,bu,K,ai,bv,L int32
var bw,bx,n,by,bz,bA,bB,aj,ak,bC,bD,bE,bF,al,bG int32
var d,am,N,bH,o,O,an,bI,bJ,ch,bK,ci,bL,bM,ao,bN int64
var cj,bO,ap,bP,aq,bQ,ck,cl,cm,cn,ar,bR,co,cp,as,bS int64
var bT,P,cq,cr,at,bU,cs,ct,cu,cv,bV,Q,bW,cw,bX,cx int64
var bY,bZ,au,b0,cy,b1,av int64
p=0
if l1==p{goto i
}
*_i32(a,uint32(l0))=0
ax=10
ay=p
j:R=l1+ay
az=1
aA=int32(uint32(ax)>>(uint(az)%32))
j=aA&32767
if aA&az==0{ax=j
ay=R
goto j
}
S=base.I32_clz(j)
if 3555<(32-S)*l1{goto c
}
q=1
k:if q<=l1{q=q<<1
goto k
}
d=base.I64_extend_i32_u(j)
aB=q>>2
if aB==0{goto l
}
am=d
T=0
U=aB
m:N=am*am
if l1&U!=0{goto n
}
o=N
r=T
o:s=U>>1
if s==0{O=o
V=r
t=s
goto e
}
if uint64(o)<4294967296{am=o
T=r
U=s
goto m
}
O=o
V=r
t=s
e:if O!=0{goto p
}
c=p
q:if V&1==0{e=c
goto a
}
switch j{case 0:goto r
case 1:e=c
goto a
default:}
if c&65535==0{goto s
}
Y=base.I32_extend16_s(c)
if Y<=0{e=c
goto a
}
aF=l0+4
if c&65535==1{goto t
}
k=l0+8
bJ=0
aG=0
u:aH=k-4
ch=int64(*_u32(a,uint32(aH)))
bK=ch*d+bJ
aI=268435455
*_i32(a,uint32(aH))=base.I32_wrap_i64(bK)&aI
ci=int64(*_u32(a,uint32(k)))
bL=28
bM=ci*d+int64(uint64(bK)>>(uint(bL)%64))
*_i32(a,uint32(k))=base.I32_wrap_i64(bM)&aI
ao=int64(uint64(bM)>>(uint(bL)%64))
Z=aG+2
if Y&32766!=Z{k=k+8
bJ=ao
aG=Z
goto u
}
if c&1==0{ap=ao
goto v
}
bN=ao
aJ=Z
w:aK=aF+aJ<<2
cj=int64(*_u32(a,uint32(aK)))
bO=cj*d+bN
*_i32(a,uint32(aK))=base.I32_wrap_i64(bO)&268435455
ap=int64(uint64(bO)>>28)
v:if ap==0{e=c
goto a
}
if 128<=uint32(c&65535){goto c
}
aL=c+1
*_u16(a,uint32(l0))=uint16(aL)
*_u32(a,uint32(aF+Y<<2))=uint32(ap)
e=aL
a:if t!=0{goto x
}
i=e
y:if i&65535==0{goto d
}
bt=base.I32_div_s(R,int32(28))
cf=int32(*_u16(a,uint32(l0)+2))
cg=bt+cf
*_u16(a,uint32(l0)+2)=uint16(cg)
J=base.I32_extend16_s(i)
if 128<=J{goto c
}
if J<=0{goto d
}
bu=28
K=R-bt*bu
ai=bu-K
bv=l0+4
L=0
if i&65535!=1{goto z
}
bC=L
bD=L
A:bE=bv+bC<<2
bF= *_i32(a,uint32(bE))
*_i32(a,uint32(bE))=int32(int64(bF<<(uint(K)%32))+int64(bD))&268435455
al=int32(uint32(bF)>>(uint(ai)%32))
B:if al==0{goto d
}
*_i32(a,uint32(bv+J<<2))=al
bG=i+1
C: *_u16(a,uint32(l0))=uint16(bG)
d:return
c:base.Wasm_trap_unreachable()
for{}
i:aw=1
*_i32(a,uint32(l0)+4)=aw
b2=0
*_u16(a,uint32(l0)+2)=uint16(b2)
bG=aw
goto C
l:aC=0
O=d
V=aC
t=aC
goto e
n:b3=base.B2i32(int64(uint64(N)>>(uint(base.I64_extend_i32_u(S|32))%64))!=0)
if int64(uint64(N)>>(uint(base.I64_extend_i32_u(S|32))%64))!=0{goto D
}
bH=d
E:o=bH*N
r=b3|T
goto o
D:bH=1
goto E
p:W=l0+4
an=O
aD=p
F: *_i32(a,uint32(W))=base.I32_wrap_i64(an)&268435455
X=aD+1
bI=int64(uint64(an)>>28)
if bI!=0{W=W+4
an=bI
aD=X
goto F
}
*_u16(a,uint32(l0))=uint16(X)
c=X
goto q
r:aE=0
*_i32(a,uint32(l0))=aE
e=aE
goto a
s:e=0
goto a
t:bN=0
aJ=0
goto w
x:aM=l0+4
aa=t
G:bP=0
b=int32(*_i16(a,uint32(l0)))
if b<=64{goto H
}
base.Wasm_trap_unreachable()
for{}
I:ce=int32(*_u16(a,uint32(l0)))
i=ce
goto y
f:if b<f{goto J
}
K: *_u16(a,uint32(l0))=uint16(f)
b9=int32(*_u16(a,uint32(l0)+2))
ca=b9<<1
*_u16(a,uint32(l0)+2)=uint16(ca)
if 0<base.I32_extend16_s(f){goto L
}
if f&65535!=0{goto g
}
M:cc=0
*_u16(a,uint32(l0)+2)=uint16(cc)
g:if l1&aa==0{goto b
}
switch j{case 0:goto N
case 1:goto b
default:}
h=int32(*_u16(a,uint32(l0)))
if h==0{goto b
}
ag=base.I32_extend16_s(h)
if ag<=0{goto b
}
if h==1{goto O
}
l=l0+8
bW=0
bn=0
P:bo=l-4
cw=int64(*_u32(a,uint32(bo)))
bX=cw*d+bW
bp=268435455
*_i32(a,uint32(bo))=base.I32_wrap_i64(bX)&bp
cx=int64(*_u32(a,uint32(l)))
bY=28
bZ=cx*d+int64(uint64(bX)>>(uint(bY)%64))
*_i32(a,uint32(l))=base.I32_wrap_i64(bZ)&bp
au=int64(uint64(bZ)>>(uint(bY)%64))
ah=bn+2
if ag&32766!=ah{l=l+8
bW=au
bn=ah
goto P
}
if h&1==0{av=au
goto Q
}
b0=au
bq=ah
R:br=aM+bq<<2
cy=int64(*_u32(a,uint32(br)))
b1=cy*d+b0
*_i32(a,uint32(br))=base.I32_wrap_i64(b1)&268435455
av=int64(uint64(b1)>>28)
Q:if av==0{goto b
}
if 128<=uint32(h){goto c
}
cd=h+1
*_u16(a,uint32(l0))=uint16(cd)
*_u32(a,uint32(aM+ag<<2))=uint32(av)
b:bs=aa>>1
if bs!=0{aa=bs
goto G
}
goto I
H:f=b<<1
if b<=0{bT=bP
goto f
}
if 4<=uint32(b){goto S
}
aS=0
T:aT=2
x=aS<<(uint(aT)%32)+l0+4
aU=b&3
U:b8= *_i32(a,uint32(x))
*_i32(a,uint32(x+b<<(uint(aT)%32)))=b8
aV=aU-1
if aV!=0{x=x+4
aU=aV
goto U
}
V:aW=l0+4
aX=b<<2
aY=aW+aX
aZ=l0+aX
aq=bP
g=0
ad=aZ
y=1
W:if g==0{goto X
}
z=aZ+8
bQ=aq
A=ad
a0=0
Y:a1=4
ck=int64(*_u32(a,uint32(z-a1)))
cl=int64(*_u32(a,uint32(A+a1)))
cm=int64(*_u32(a,uint32(z)))
cn=int64(*_u32(a,uint32(A)))
ar=ck*cl+bQ+cm*cn
a2=8
B=a0+2
if y&-2!=B{z=z+a2
bQ=ar
A=A-a2
a0=B
goto Y
}
if y&1==0{as=ar
goto Z
}
bR=ar
a3=B
a4=g-B
aa:a5=2
co=int64(*_u32(a,uint32(aY+a3<<(uint(a5)%32))))
cp=int64(*_u32(a,uint32(aY+a4<<(uint(a5)%32))))
as=co*cp+bR
Z: *_i32(a,uint32(aW+g<<2))=base.I32_wrap_i64(as)&268435455
a6=1
bS=int64(uint64(as)>>28)
a7=g+a6
if b!=a7{aq=bS
g=a7
ad=ad+4
y=y+a6
goto W
}
bT=bS
goto f
S:ab=2
aN=int32(uint32(b)>>(uint(ab)%32))&8191
u=0
ab:v=u+(l0+b<<(uint(ab)%32))
aO=4
w=l0+u
b4= *_i32(a,uint32(w+aO))
*_i32(a,uint32(v+aO))=b4
aP=8
b5= *_i32(a,uint32(w+aP))
*_i32(a,uint32(v+aP))=b5
aQ=12
b6= *_i32(a,uint32(w+aQ))
*_i32(a,uint32(v+aQ))=b6
ac=16
b7= *_i32(a,uint32(w+ac))
*_i32(a,uint32(v+ac))=b7
aR=u+ac
if aN<<4!=aR{u=aR
goto ab
}
if b&3==0{goto V
}
aS=aN<<(uint(ab)%32)
goto T
X:bR=aq
a3=0
a4=g
goto aa
J:a8=l0+4
ae=2
a9=b<<(uint(ae)%32)
ba=a8+a9
C=b-1
bb=b-ae
bc=l0+a9
P=bT
D=b
E=0
ac:F=D-C
if b<=F{Q=P
goto h
}
if(C-E)&1==0{goto ad
}
cq=int64(*_u32(a,uint32(ba+F<<2)))
cr=int64(*_u32(a,uint32(ba+C<<(uint(ae)%32))))
at=cq*cr+P
af=F+1
bd=bb
ae:if E==bb{Q=at
goto h
}
be=2
G=bc+bd<<(uint(be)%32)
bU=at
H=bc+8+af<<(uint(be)%32)
bf=b-af
af:bg=4
cs=int64(*_u32(a,uint32(H-bg)))
ct=int64(*_u32(a,uint32(G+bg)))
cu=int64(*_u32(a,uint32(H)))
cv=int64(*_u32(a,uint32(G)))
bV=cs*ct+bU+cu*cv
bh=8
bi=bf-2
if bi!=0{G=G-bh
bU=bV
H=H+bh
bf=bi
goto af
}
Q=bV
h: *_i32(a,uint32(a8+D<<2))=base.I32_wrap_i64(Q)&268435455
bj=1
bk=D+bj
if bk!=f{P=int64(uint64(Q)>>28)
D=bk
E=E+bj
goto ac
}
goto K
ad:at=P
af=F
bd=C
goto ae
L:I=f
ag:cb= *_i32(a,uint32(l0+I&65535<<2))
if cb!=0{goto g
}
bl=1
bm=I-bl
*_u16(a,uint32(l0))=uint16(bm)
if bl<base.I32_extend16_s(I){I=bm
goto ag
}
goto M
N: *_i32(a,uint32(l0))=0
goto b
O:b0=0
bq=0
goto R
z:bw=L
bx=L
n=l0+8
ah:by=n-4
bz= *_i32(a,uint32(by))
bA=268435455
*_i32(a,uint32(by))=int32(int64(bz<<(uint(K)%32))+int64(bx))&bA
bB= *_i32(a,uint32(n))
*_i32(a,uint32(n))=int32(int64(bB<<(uint(K)%32))+int64(int32(uint32(bz)>>(uint(ai)%32))))&bA
aj=int32(uint32(bB)>>(uint(ai)%32))
ak=bw+2
if J&32766!=ak{bw=ak
bx=aj
n=n+8
goto ah
}
if i&1==0{al=aj
goto B
}
bC=ak
bD=aj
goto A
}
func Fn35127(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var N,q,r,b,aY,aZ,ci,cj,s,al,O,a0,P,ck,am,a1 int32
var d,Q,a2,a3,t,a4,a5,a6,cl,a7,a8,a9,cm,ba,i,bb int32
var bc,bd,be,bf,an,C,R,D,f,E,F,ao,G,H,c,ap int32
var g,aq,u,ar,S,I,n,e,as,T,h,bg,cn,bh,bi,bj int32
var bk,bl,bm,bn,bo,bp,at,U,V,bq,o,au,co,cp,v,br int32
var w,bs,av,aw,J,W,X,ax,ay,bt,cq,cr,az,bu,bv,bw int32
var aA,bx,by,bz,x,p,y,z,aB,bA,bB,cs,ct,aC,bC,bD int32
var bE,j,Y,aD,bF,bG,bH,Z,aa,ab,cu,cv,cw,cx,ac,bI int32
var bJ,bK,aE,aF,bL,cy,aG,bM,bN,K,L,aH,bO,bP,bQ,aI int32
var aJ,bR,cz,ad,bS,bT,bU,bV,bW,aK,aL,bX,k,l,cA,bY int32
var cB,bZ,cC,b0,cD,b1,cE,b2,cF,b3,cG,b4,cH,aM,b5,b6 int32
var b7,aN,aO,b8,b9,ae,cI,aP,ca,cb,af,ag,A,B,cc,cd int32
var aQ,aR,ce,cJ,aS,cf,cg,ch,aT,ah,ai,aj,ak,cK,cL,cM int32
var cN,aU,aV,aW,aX int32
N=0
q= *_i32(a,uint32(l1)+12)
r= *_i32(a,uint32(l1)+8)
b= *_i32(a,uint32(l1)+4)
aY=int32(*_i8(a,uint32(b)+36))
if aY<=N{goto o
}
ci= *_i32(a,uint32(b)+44)
cj=int32(*_i8(a,uint32(b)+48))
s=aY
al=ci
O=cj
p:a0= *_i32(a,uint32(l0)+16)
P=q-r+s
if O<=P{goto q
}
bb=P
r:if al==0{goto s
}
bc=0
*_u8(a,uint32(b)+36)=uint8(bc)
*_i32(a,uint32(b)+44)=bc
bd=N
be=s
bf=1
t:C=bf
D=bd
E=a0
ao=r
H=bb
ap=be
aq=O
ar=s
I=al
an=C
R=D
f=E
F=ao
G=H
c=ap
g=aq
u=ar
S=I
f:if an==0{goto u
}
if g<=u{goto v
}
p=u
y=F
z=S
w:if uint32(q)<=uint32(y){goto x
}
aB=int32(*_u8(a,uint32(y)))
bA=base.I32_extend8_s(aB)
bB=0
if base.B2i32(base.B2i32(uint32(g)<3)==bB)&base.B2i32(uint32(p)<2)==bB{aC=base.B2i32(bA< -64)
goto g
}
if g==3{goto y
}
ct=int32(*_u8(a,uint32(int32(uint32(aB)>>4))+uint32(_consts[52])))
aC=ct&(int32(1)<<(uint(z&7)%32))
g:if aC==0{j=p
Y=y
aD=z
goto h
}
bC=1
bD=z<<6+aB
bE=p+bC
if g!=bE{p=bE
y=y+bC
z=bD
goto w
}
j=g
Y=F+(g-u)
aD=bD
h:if j!=g{goto z
}
bF=0
if c<=bF{K=f
L=bF
goto i
}
bG=c&3
bH=0
if 4<=uint32(c){goto A
}
bJ=bH
bK=f
B:aE=bJ+b+37
aF=bK
bL=bG
C:cy=int32(*_u8(a,uint32(aE)))
*_u8(a,uint32(aF))=uint8(cy)
aG=1
bM=aF+aG
bN=bL-aG
if bN!=0{aE=aE+aG
aF=bM
bL=bN
goto C
}
K=bM
L=c
i:aH=Y+(c-g)
bO=base.I32_extend8_s(j)
if bO<=L{aN=aH
aO=K
goto j
}
bP=(j-c)&7
if bP!=0{goto D
}
bW=L
aK=aH
aL=K
E:if 248<uint32((c-j)&255){aN=aK
aO=aL
goto j
}
bX=bW
k=aK
l=aL
F:cA=int32(*_u8(a,uint32(k)))
*_u8(a,uint32(l))=uint8(cA)
bY=1
cB=int32(*_u8(a,uint32(k+bY)))
*_u8(a,uint32(l+bY))=uint8(cB)
bZ=2
cC=int32(*_u8(a,uint32(k+bZ)))
*_u8(a,uint32(l+bZ))=uint8(cC)
b0=3
cD=int32(*_u8(a,uint32(k+b0)))
*_u8(a,uint32(l+b0))=uint8(cD)
b1=4
cE=int32(*_u8(a,uint32(k+b1)))
*_u8(a,uint32(l+b1))=uint8(cE)
b2=5
cF=int32(*_u8(a,uint32(k+b2)))
*_u8(a,uint32(l+b2))=uint8(cF)
b3=6
cG=int32(*_u8(a,uint32(k+b3)))
*_u8(a,uint32(l+b3))=uint8(cG)
b4=7
cH=int32(*_u8(a,uint32(k+b4)))
*_u8(a,uint32(l+b4))=uint8(cH)
aM=8
b5=l+aM
b6=k+aM
b7=base.I32_extend8_s(bX+aM)
if b7<bO{bX=b7
k=b6
l=b5
goto F
}
aN=b6
aO=b5
j:C=0
D=aN
E=aO
H=G-g
I=aD
an=C
R=D
f=E
G=H
S=I
goto f
o:aZ=0
s=aZ
al=N
O=aZ
goto p
q:ck= *_i32(a,uint32(l0)+20)
am=ck-a0
if am<O{goto G
}
if P<am{goto H
}
a1=am
I:d=a1-s
if d<=0{goto J
}
Q=int32(*_i8(a,uint32(d+r-1)))
if 0<=Q{i=d
goto a
}
if uint32((Q+62)&255)<=50{i=d-1
goto a
}
if 4294967231<uint32(Q){i=d
goto a
}
a2=1
if d==a2{i=a2
goto a
}
a3=d-2
t=int32(*_u8(a,uint32(r+a3)))
if uint32((t+32)&255)<=20{goto K
}
if-65<base.I32_extend8_s(t){i=d
goto a
}
if uint32(d)<3{i=2
goto a
}
a8=d-3
a9=int32(*_u8(a,uint32(r+a8)))
if 4<uint32((a9+16)&255){i=d
goto a
}
cm=int32(*_u8(a,uint32(int32(uint32(t)>>4))+uint32(_consts[52])))
if int32(uint32(cm)>>(uint(a9&7)%32))&1!=0{goto L
}
ba=d
M:i=ba
a:bb=i+s
goto r
G: *_i32(a,uint32(l2))= -127
return
H:a1=P
goto I
J:i=d
goto a
K:a4=Q&255
if uint32(t)<=239{goto N
}
a5=t&7
a6=int32(uint32(a4)>>4)+26239524
O:cl=int32(*_u8(a,uint32(a6)))
if int32(uint32(cl)>>(uint(a5)%32))&1!=0{goto P
}
a7=d
Q:i=a7
goto a
N:a5=int32(uint32(a4)>>5)
a6=t&15+9432376
goto O
P:a7=a3
goto Q
L:ba=a8
goto M
s:bd=r
be=N
bf=0
goto t
c: *_i32(a,uint32(l1)+8)=aV
*_u8(a,uint32(b)+36)=uint8(aX)
*_i32(a,uint32(l0)+16)=aW
*_i32(a,uint32(l2))=12
return
d:cc=A&255
cd=(A-B)&3
if cd==0{goto R
}
aQ=B
aR=af
ce=cd
S:cJ=int32(*_u8(a,uint32(aR)))
*_u8(a,uint32(aQ+(b+37)))=uint8(cJ)
aS=1
cf=aQ+aS
cg=aR+aS
ch=ce-aS
if ch!=0{aQ=cf
aR=cg
ce=ch
goto S
}
aT=cf
ah=cg
T:if 4294967292<uint32(B-cc){aV=ah
aW=ag
aX=A
goto c
}
ai=0
U:aj=ai+(aT+b)
ak=ai+ah
cK=int32(*_u8(a,uint32(ak)))
*_u8(a,uint32(aj+37))=uint8(cK)
cL=int32(*_u8(a,uint32(ak+1)))
*_u8(a,uint32(aj+38))=uint8(cL)
cM=int32(*_u8(a,uint32(ak+2)))
*_u8(a,uint32(aj+39))=uint8(cM)
cN=int32(*_u8(a,uint32(ak+3)))
*_u8(a,uint32(aj+40))=uint8(cN)
aU=ai+4
if cc-aT!=aU{ai=aU
goto U
}
aV=aU+ah
aW=ag
aX=A
goto c
u:if 0<G{goto V
}
o=R
au=f
W:co= *_i32(a,uint32(l2))
if 0<co{x=o
goto b
}
if uint32(q)<=uint32(o){x=o
goto b
}
cp= *_i32(a,uint32(l0)+20)
if cp==au{goto X
}
v=int32(*_i8(a,uint32(o)))
if 0<=v{w=1
goto k
}
if 50<uint32((v+62)&255){w=0
goto k
}
if 4294967279<uint32(v){goto Y
}
br=2
Z:w=base.B2i32(4294967263<uint32(v))+br
k:if q-o<w{goto aa
}
*_i32(a,uint32(l2))= -127
x=o
b: *_i32(a,uint32(l0)+16)=au
*_i32(a,uint32(l1)+8)=x
return
V:n=R
e=f
as=G
ab:T=n+1
h=int32(*_i8(a,uint32(n)))
if 0<=h{goto ac
}
bg=h&255
if 4294967264<=uint32(h){goto ad
}
if uint32(h)<4294967234{goto ae
}
bk=int32(*_i8(a,uint32(T)))
if-65<bk{goto e
}
*_u8(a,uint32(e)+1)=uint8(bk)
*_u8(a,uint32(e))=uint8(h)
bl=2
at= -2
U=n+bl
V=e+bl
l:bq=at+as
if 0<bq{n=U
e=V
as=bq
goto ab
}
o=U
au=V
goto W
ac: *_u8(a,uint32(e))=uint8(h)
at= -1
U=T
V=e+1
goto l
m:if 4294967279<uint32(h){goto af
}
bo=2
ag:bp=1
C=bp
D=n
E=e
ao=T
H=as
ap=0
aq=bn+bo
ar=bp
I=bg
an=C
R=D
f=E
F=ao
G=H
c=ap
g=aq
u=ar
S=I
goto f
e:bn=base.B2i32(4294967263<uint32(h))
goto m
ah:bm=1
if uint32(h)<4294967285{bn=bm
goto m
}
af=n
ag=e
A=bm
B=0
goto d
ad:if 4294967279<uint32(h){goto ah
}
cn=int32(*_u8(a,uint32(bg&15)+uint32(_consts[53])))
bh=int32(*_u8(a,uint32(T)))
if int32(uint32(cn)>>(uint(int32(uint32(bh)>>5))%32))&1==0{goto e
}
bi=int32(*_i8(a,uint32(n)+2))
if-65<bi{goto e
}
*_u8(a,uint32(e)+2)=uint8(bi)
*_u8(a,uint32(e)+1)=uint8(bh)
*_u8(a,uint32(e))=uint8(h)
bj=3
at= -3
U=n+bj
V=e+bj
goto l
ae:af=n
ag=e
A=1
B=0
goto d
af:bo=3
goto ag
X: *_i32(a,uint32(l2))=15
x=o
goto b
Y:br=3
goto Z
aa:bs=v&255
*_u8(a,uint32(b)+37)=uint8(v)
av=1
aw=o+av
if q!=aw{goto ai
}
bx=av
by=aw
bz=bs
aj: *_i32(a,uint32(b)+48)=w
*_u8(a,uint32(b)+36)=uint8(bx)
*_i32(a,uint32(b)+44)=bz
x=by
goto b
ai:J=av
W=aw
X=bs
ak:ax=int32(*_u8(a,uint32(W)))
ay=base.I32_extend8_s(ax)
bt=0
if base.B2i32(base.B2i32(uint32(w)<3)==bt)&base.B2i32(base.I32_extend8_s(J)<2)==bt{az=base.B2i32(ay< -64)
goto n
}
if w==3{goto al
}
cr=int32(*_u8(a,uint32(int32(uint32(ax)>>4))+uint32(_consts[52])))
az=cr&(int32(1)<<(uint(X&7)%32))
n:if az==0{goto am
}
*_u8(a,uint32(b+37+base.I32_extend8_s(J)))=uint8(ay)
bu=1
bv=J+bu
bw=X<<6+ax
aA=W+bu
if aA!=q{J=bv
W=aA
X=bw
goto ak
}
bx=bv
by=aA
bz=bw
goto aj
al:cq=int32(*_u8(a,uint32(X&15)+uint32(_consts[53])))
az=cq&(int32(1)<<(uint(int32(uint32(ay&224)>>5))%32))
goto n
am: *_i32(a,uint32(l2))=12
*_u8(a,uint32(b)+36)=uint8(J)
x=W
goto b
z:cb=Y+(c-j)
if base.I32_extend8_s(j)<=c{aV=cb
aW=f
aX=j
goto c
}
af=cb
ag=f
A=j
B=c
goto d
x:b8=c&255
if base.I32_extend8_s(p)<=c{goto an
}
b9=F-u
ae=b8
ao:cI=int32(*_u8(a,uint32(b9+ae)))
*_u8(a,uint32(ae+(b+37)))=uint8(cI)
aP=ae+1
if uint32(aP)<uint32(p){ae=aP
goto ao
}
ca=b9+aP
ap: *_i32(a,uint32(b)+48)=g
*_u8(a,uint32(b)+36)=uint8(p)
*_i32(a,uint32(b)+44)=z
*_i32(a,uint32(l1)+8)=ca
*_i32(a,uint32(l0)+16)=f
return
v:j=u
Y=F
aD=S
goto h
y:cs=int32(*_u8(a,uint32(z&15)+uint32(_consts[53])))
aC=cs&(int32(1)<<(uint(int32(uint32(bA&224)>>5))%32))
goto g
A:Z=bH
aq:aa=Z+f
ab=Z+b
cu=int32(*_u8(a,uint32(ab+37)))
*_u8(a,uint32(aa))=uint8(cu)
cv=int32(*_u8(a,uint32(ab+38)))
*_u8(a,uint32(aa+1))=uint8(cv)
cw=int32(*_u8(a,uint32(ab+39)))
*_u8(a,uint32(aa+2))=uint8(cw)
cx=int32(*_u8(a,uint32(ab+40)))
*_u8(a,uint32(aa+3))=uint8(cx)
ac=Z+4
if c&124!=ac{Z=ac
goto aq
}
bI=ac+f
if bG==0{K=bI
L=c
goto i
}
bJ=ac
bK=bI
goto B
D:bQ=L
aI=aH
aJ=K
bR=0
ar:cz=int32(*_u8(a,uint32(aI)))
*_u8(a,uint32(aJ))=uint8(cz)
ad=1
bS=bQ+ad
bT=aJ+ad
bU=aI+ad
bV=bR+ad
if bV&255!=bP{bQ=bS
aI=bU
aJ=bT
bR=bV
goto ar
}
bW=bS
aK=bU
aL=bT
goto E
an:ca=y+(b8-p)
goto ap
R:aT=B
ah=af
goto T
}
func Fn35784(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var v,cq,b,cr,bb,bc,B,as,at,aa,I,i,bd,au,r,cs int32
var be,ct,bf,cu,cv,bg,cw,bh,av,z,c,bi,cx,bj,aw,cy int32
var bk,ax,cz,bl,bm,bn,cA,ay,cB,bo,cC,bp,l,az,aA,aB int32
var J,cD,bq,br,cE,cF,w,ab,bs,ac,bt,aC,t,j,C,K int32
var h,bu,cG,bv,cH,bw,cI,cJ,bx,cK,aD,by,aE,aF,d,bz int32
var cL,bA,aG,cM,bB,aH,cN,bC,bD,bE,cO,aI,cP,bF,cQ,bG int32
var n,aJ,aK,aL,bH,L,cR,cS,N,O,P,bI,ad,ae,bJ,bK int32
var aM,Q,R,D,k,af,s,ag,bL,cT,bM,cU,bN,cV,cW,bO int32
var cX,bP,aN,e,bQ,cY,bR,aO,cZ,bS,aP,c0,bT,bU,bV,c1 int32
var aQ,c2,bW,c3,bX,o,aR,aS,aT,S,c4,bY,c5,c6,x,bZ int32
var ah,E,F,G,H,ai,T,u,aU,b0,c7,c8,c9,da,aV,f int32
var b1,db,b2,aW,dc,b3,aX,dd,b4,b5,b6,de,aY,df,b7,dg int32
var b8,p,aZ,a0,a1,b9,ca,dh,a2,aj,ak,al,U,V,W,X int32
var Y,am,an,y,di,dj,dk,dl,a3,A,g,cb,dm,cc,a4,dn int32
var cd,a5,do,ce,cf,cg,dp,a6,dq,ch,dr,ci,q,a7,a8,a9 int32
var cj,ck,ds,ba,ao,ap,cl,aq,ar,Z,cm,cn,co,cp int32
v=0
cq=m.G0
b=cq-16
m.G0=b
cr= *_i32(a,uint32(l6))
if v<cr{goto j
}
if l1<0{goto i
}
if l4< -1{goto i
}
bb=0
if base.B2i32(l3==bb)&base.B2i32(l4!=bb)!=0{goto i
}
bc=0
if base.B2i32(l0==bc)&base.B2i32(l1!=bc)!=0{goto i
}
if 1114111<l5{goto i
}
if l5&-2048!=55296{goto F
}
i: *_i32(a,uint32(l6))=1
j:m.G0=b+16
return
F:B=l0+l1<<1
if l4<0{goto G
}
bt=base.I32_div_u_s(l4,int32(3))
if l1<bt{goto H
}
aC=bt
I:if 3<=aC{goto J
}
Q=v
R=l0
K:if l4<=Q{E=Q
F=R
G=v
goto k
}
if uint32(B)<=uint32(R){E=Q
F=R
G=v
goto k
}
D=Q
k=R
L:af=D+1
*_i32(a,uint32(b)+8)=af
s=int32(*_u8(a,uint32(l3+D)))
ag=base.I32_extend8_s(s)
if 0<=ag{goto M
}
if ag&-16== -32{goto N
}
if uint32((ag+32)&255)<226{goto f
}
if l4==af{goto f
}
cW=int32(*_u8(a,uint32(l3+af)))
bO=(cW^ -128)&255
if 63<uint32(bO){goto f
}
cX=s<<6&1984|bO
*_u16(a,uint32(k))=uint16(cX)
bP=2
*_i32(a,uint32(b)+8)=D+bP
x=k+bP
l:bZ=0
ah= *_i32(a,uint32(b)+8)
if l4<=ah{E=ah
F=x
G=bZ
goto k
}
if uint32(x)<uint32(B){D=ah
k=x
goto L
}
E=ah
F=x
G=bZ
k:if l4<=E{aq=F
ar=G
goto r
}
H=E
ai=G
O:T=H+1
*_i32(a,uint32(b)+8)=T
u=int32(*_u8(a,uint32(l3+H)))
aU=base.I32_extend8_s(u)
if 0<=aU{goto P
}
if aU&-16== -32{goto Q
}
if uint32((aU+32)&255)<226{goto g
}
if l4==T{goto g
}
da=int32(*_i8(a,uint32(l3+T)))
if-65<da{goto g
}
a2=H+2
R: *_i32(a,uint32(b)+8)=a2
aj=a2
ak=ai+1
z:if aj<l4{H=aj
ai=ak
goto O
}
aq=F
ar=ak
r:Z=ar+(aq-l0)>>1
if l2!=0{goto S
}
T:if l6==0{goto m
}
if Z<0{goto m
}
cm= *_i32(a,uint32(l6))
if 0<cm{goto m
}
if Z<l1{goto U
}
if l1==Z{goto V
}
co=15
W:cp=co
X: *_i32(a,uint32(l6))=cp
m:goto j
A: *_i32(a,uint32(l6))=10
goto j
n:if U&255==0{aq=V
ar=W
goto r
}
X=al
Y=U
am=W
Y:an=X+1
*_i32(a,uint32(b)+12)=an
if 0<=base.I32_extend8_s(Y){goto Z
}
y=Y&255
if Y&240==224{goto aa
}
if 29<uint32((Y+62)&255){goto o
}
dl=int32(*_i8(a,uint32(l3+an)))
if-65<dl{goto o
}
ba=X+2
ab: *_i32(a,uint32(b)+12)=ba
ao=ba
ap=am+1
B:cl=int32(*_u8(a,uint32(l3+ao)))
if cl!=0{X=ao
Y=cl
am=ap
goto Y
}
aq=V
ar=ap
goto r
C:al=as
U=at
V=l0
W=v
goto n
G:as=0
at=int32(*_u8(a,uint32(l3)))
if at==as{goto C
}
if l1==0{goto C
}
aa=as
I=at
i=l0
bd=l3
ac:au=aa+1
*_i32(a,uint32(b)+12)=au
r=I&255
if 0<=base.I32_extend8_s(I){goto ad
}
if I&240==224{goto ae
}
if 29<uint32((I+62)&255){goto p
}
cv=int32(*_u8(a,uint32(l3+au)))
bg=(cv^ -128)&255
if 63<uint32(bg){goto p
}
cw=r<<6&1984|bg
*_u16(a,uint32(i))=uint16(cw)
bh=2
*_i32(a,uint32(b)+12)=aa+bh
w=i+bh
q:ab= *_i32(a,uint32(b)+12)
bs=l3+ab
ac=int32(*_u8(a,uint32(bs)))
if ac==0{al=ab
U=ac
V=w
W=v
goto n
}
if uint32(w)<uint32(B){aa=ab
I=ac
i=w
bd=bs
goto ac
}
al=ab
U=ac
V=w
W=v
goto n
ad: *_u16(a,uint32(i))=uint16(r)
w=i+2
goto q
p:av=b+12
z= -1
c= *_i32(a,uint32(av))
if 244<r{l=c
goto a
}
if z==c{l=c
goto a
}
if 240<=r{goto af
}
if 224<=r{goto ag
}
if r<194{l=c
goto a
}
cC=int32(*_u8(a,uint32(l3+c)))
bp=(cC^ -128)&255
if 63<uint32(bp){l=c
goto a
}
*_i32(a,uint32(av))=c+1
aB=r<<6+bp-12288
ah:if aB<0{goto ai
}
J=aB
aj:if uint32(J)<=65535{goto ak
}
cD=int32(uint32(J)>>10)-10304
*_u16(a,uint32(i))=uint16(cD)
bq=i+2
if uint32(B)<=uint32(bq){goto al
}
cF=J&1023|56320
*_u16(a,uint32(i)+2)=uint16(cF)
w=i+4
goto q
ae:cs=int32(*_u8(a,uint32(r&15)+uint32(_consts[53])))
be=int32(*_u8(a,uint32(l3+au)))
if int32(uint32(cs)>>(uint(int32(uint32(be)>>5))%32))&1==0{goto p
}
ct=int32(*_u8(a,uint32(bd+2)))
bf=(ct^ -128)&255
if 63<uint32(bf){goto p
}
cu=be&63<<6|r<<12|bf
*_u16(a,uint32(i))=uint16(cu)
*_i32(a,uint32(b)+12)=aa+3
w=i+2
goto q
s: *_i32(a,uint32(av))=aA
aB=az
goto ah
am:az= -1
aA=l
goto s
a:goto am
af:bi=int32(*_u8(a,uint32(l3+c)))
cx=int32(*_u8(a,uint32(int32(uint32(bi)>>4))+uint32(_consts[54])))
bj=r&7
if int32(uint32(cx)>>(uint(bj)%32))&1==0{l=c
goto a
}
aw=c+1
if z==aw{goto an
}
cy=int32(*_u8(a,uint32(l3+aw)))
bk=cy^128
if 63<uint32(bk){l=aw
goto a
}
ax=c+2
if z==ax{l=z
goto a
}
cz=int32(*_u8(a,uint32(ax+l3)))
bl=(cz^ -128)&255
if 63<uint32(bl){l=ax
goto a
}
az=bk<<6|bl|(bi<<12&258048|bj<<18)
aA=c+3
goto s
an:l=z
goto a
ag:bm=r&15
bn=int32(*_u8(a,uint32(l3+c)))
cA=int32(*_u8(a,uint32(bm)+uint32(_consts[53])))
if int32(uint32(cA)>>(uint(int32(uint32(bn)>>5))%32))&1==0{l=c
goto a
}
ay=c+1
if ay==z{l=z
goto a
}
cB=int32(*_u8(a,uint32(ay+l3)))
bo=(cB^ -128)&255
if 63<uint32(bo){l=ay
goto a
}
az=bn<<6&4032|bm<<12|bo
aA=c+2
goto s
ai:if l5<0{goto A
}
J=l5
goto aj
ak: *_u16(a,uint32(i))=uint16(J)
w=i+2
goto q
al:br= *_i32(a,uint32(b)+12)
cE=int32(*_u8(a,uint32(l3+br)))
al=br
U=cE
V=bq
W=1
goto n
t: *_i32(a,uint32(l6))=10
goto j
H:aC=l1
goto I
J:t=v
j=l0
C=aC
D:K=t+1
*_i32(a,uint32(b)+8)=K
h=int32(*_u8(a,uint32(l3+t)))
if 0<=base.I32_extend8_s(h){goto ao
}
if h&240==224{goto ap
}
if uint32((h+32)&255)<226{goto h
}
if l4==K{goto h
}
cJ=int32(*_u8(a,uint32(l3+K)))
bx=(cJ^ -128)&255
if 63<uint32(bx){goto h
}
cK=h<<6&1984|bx
*_u16(a,uint32(j))=uint16(cK)
aD=t+2
aq: *_i32(a,uint32(b)+8)=aD
N=aD
O=C
P=j+2
u:bI=1
if bI<O{t=N
j=P
C=O-bI
goto D
}
ad=N
ae=P
ar:bJ=(B-ae)>>1
bK=base.I32_div_s(l4-ad,int32(3))
if bJ<bK{goto as
}
aM=bK
at:if 2<aM{t=ad
j=ae
C=aM
goto D
}
Q=ad
R=ae
goto K
au: *_i32(a,uint32(b)+8)=t
ad=t
ae=j
goto ar
ao: *_u16(a,uint32(j))=uint16(h)
N=K
O=C
P=j+2
goto u
h:if 65535<l5{goto E
}
if 240<=uint32(h){goto E
}
aE=C
av:aF=b+8
d= *_i32(a,uint32(aF))
if 244<h{n=d
goto b
}
if l4==d{n=d
goto b
}
if 240<=h{goto aw
}
if 224<=h{goto ax
}
if h<194{n=d
goto b
}
cQ=int32(*_u8(a,uint32(l3+d)))
bG=(cQ^ -128)&255
if 63<uint32(bG){n=d
goto b
}
*_i32(a,uint32(aF))=d+1
aL=h<<6+bG-12288
ay:bH= *_i32(a,uint32(b)+8)
if aL<0{goto az
}
L=aL
aA:if uint32(L)<=65535{goto aB
}
cR=L&1023|56320
*_u16(a,uint32(j)+2)=uint16(cR)
cS=int32(uint32(L)>>10)-10304
*_u16(a,uint32(j))=uint16(cS)
N=bH
O=aE
P=j+4
goto u
ap:bu=t+2
if l4<=bu{goto h
}
cG=int32(*_u8(a,uint32(h&15)+uint32(_consts[53])))
bv=int32(*_u8(a,uint32(l3+K)))
if int32(uint32(cG)>>(uint(int32(uint32(bv)>>5))%32))&1==0{goto h
}
cH=int32(*_u8(a,uint32(l3+bu)))
bw=(cH^ -128)&255
if 63<uint32(bw){goto h
}
cI=bv&63<<6|h<<12|bw
*_u16(a,uint32(j))=uint16(cI)
aD=t+3
goto aq
E:by=C-1
if by==0{goto au
}
aE=by
goto av
v: *_i32(a,uint32(aF))=aK
aL=aJ
goto ay
aC:aJ= -1
aK=n
goto v
b:goto aC
aw:bz=int32(*_u8(a,uint32(l3+d)))
cL=int32(*_u8(a,uint32(int32(uint32(bz)>>4))+uint32(_consts[54])))
bA=h&7
if int32(uint32(cL)>>(uint(bA)%32))&1==0{n=d
goto b
}
aG=d+1
if l4==aG{goto aD
}
cM=int32(*_u8(a,uint32(l3+aG)))
bB=cM^128
if 63<uint32(bB){n=aG
goto b
}
aH=d+2
if l4==aH{n=l4
goto b
}
cN=int32(*_u8(a,uint32(aH+l3)))
bC=(cN^ -128)&255
if 63<uint32(bC){n=aH
goto b
}
aJ=bB<<6|bC|(bz<<12&258048|bA<<18)
aK=d+3
goto v
aD:n=l4
goto b
ax:bD=h&15
bE=int32(*_u8(a,uint32(l3+d)))
cO=int32(*_u8(a,uint32(bD)+uint32(_consts[53])))
if int32(uint32(cO)>>(uint(int32(uint32(bE)>>5))%32))&1==0{n=d
goto b
}
aI=d+1
if aI==l4{n=l4
goto b
}
cP=int32(*_u8(a,uint32(aI+l3)))
bF=(cP^ -128)&255
if 63<uint32(bF){n=aI
goto b
}
aJ=bE<<6&4032|bD<<12|bF
aK=d+2
goto v
az:if l5<0{goto t
}
L=l5
goto aA
aB: *_u16(a,uint32(j))=uint16(L)
N=bH
O=aE
P=j+2
goto u
as:aM=bJ
goto at
M: *_u16(a,uint32(k))=uint16(ag)
x=k+2
goto l
f:aN=b+8
e= *_i32(a,uint32(aN))
if 244<s{o=e
goto c
}
if l4==e{o=e
goto c
}
if 240<=s{goto aE
}
if 224<=s{goto aF
}
if s<194{o=e
goto c
}
c3=int32(*_u8(a,uint32(l3+e)))
bX=(c3^ -128)&255
if 63<uint32(bX){o=e
goto c
}
*_i32(a,uint32(aN))=e+1
aT=s<<6+bX-12288
aG:if aT<0{goto aH
}
S=aT
aI:if uint32(S)<=65535{goto aJ
}
c4=int32(uint32(S)>>10)-10304
*_u16(a,uint32(k))=uint16(c4)
bY=k+2
if uint32(B)<=uint32(bY){goto aK
}
c6=S&1023|56320
*_u16(a,uint32(k)+2)=uint16(c6)
x=k+4
goto l
N:bL=D+2
if l4<=bL{goto f
}
cT=int32(*_u8(a,uint32(s&15)+uint32(_consts[53])))
bM=int32(*_u8(a,uint32(l3+af)))
if int32(uint32(cT)>>(uint(int32(uint32(bM)>>5))%32))&1==0{goto f
}
cU=int32(*_u8(a,uint32(l3+bL)))
bN=(cU^ -128)&255
if 63<uint32(bN){goto f
}
cV=bM&63<<6|s<<12|bN
*_u16(a,uint32(k))=uint16(cV)
*_i32(a,uint32(b)+8)=D+3
x=k+2
goto l
w: *_i32(a,uint32(aN))=aS
aT=aR
goto aG
aL:aR= -1
aS=o
goto w
c:goto aL
aE:bQ=int32(*_u8(a,uint32(l3+e)))
cY=int32(*_u8(a,uint32(int32(uint32(bQ)>>4))+uint32(_consts[54])))
bR=s&7
if int32(uint32(cY)>>(uint(bR)%32))&1==0{o=e
goto c
}
aO=e+1
if l4==aO{goto aM
}
cZ=int32(*_u8(a,uint32(l3+aO)))
bS=cZ^128
if 63<uint32(bS){o=aO
goto c
}
aP=e+2
if l4==aP{o=l4
goto c
}
c0=int32(*_u8(a,uint32(aP+l3)))
bT=(c0^ -128)&255
if 63<uint32(bT){o=aP
goto c
}
aR=bS<<6|bT|(bQ<<12&258048|bR<<18)
aS=e+3
goto w
aM:o=l4
goto c
aF:bU=s&15
bV=int32(*_u8(a,uint32(l3+e)))
c1=int32(*_u8(a,uint32(bU)+uint32(_consts[53])))
if int32(uint32(c1)>>(uint(int32(uint32(bV)>>5))%32))&1==0{o=e
goto c
}
aQ=e+1
if aQ==l4{o=l4
goto c
}
c2=int32(*_u8(a,uint32(aQ+l3)))
bW=(c2^ -128)&255
if 63<uint32(bW){o=aQ
goto c
}
aR=bV<<6&4032|bU<<12|bW
aS=e+2
goto w
aH:if l5<0{goto t
}
S=l5
goto aI
aJ: *_u16(a,uint32(k))=uint16(S)
x=k+2
goto l
aK:c5= *_i32(a,uint32(b)+8)
E=c5
F=bY
G=1
goto k
P:aj=T
ak=ai+1
goto z
g:aV=b+8
f= *_i32(a,uint32(aV))
if 244<u{p=f
goto d
}
if l4==f{p=f
goto d
}
if 240<=u{goto aN
}
if 224<=u{goto aO
}
if u<194{p=f
goto d
}
dg=int32(*_u8(a,uint32(l3+f)))
b8=(dg^ -128)&255
if 63<uint32(b8){p=f
goto d
}
*_i32(a,uint32(aV))=f+1
a1=u<<6+b8-12288
aP:if a1<0{goto aQ
}
b9=a1
aR:if uint32(b9)<65536{goto aS
}
ca=2
aT:dh= *_i32(a,uint32(b)+8)
aj=dh
ak=ca+ai
goto z
Q:b0=H+2
if l4<=b0{goto g
}
c7=int32(*_u8(a,uint32(u&15)+uint32(_consts[53])))
c8=int32(*_u8(a,uint32(l3+T)))
if int32(uint32(c7)>>(uint(int32(uint32(c8)>>5))%32))&1==0{goto g
}
c9=int32(*_i8(a,uint32(l3+b0)))
if-65<c9{goto g
}
a2=H+3
goto R
x: *_i32(a,uint32(aV))=a0
a1=aZ
goto aP
aU:aZ= -1
a0=p
goto x
d:goto aU
aN:b1=int32(*_u8(a,uint32(l3+f)))
db=int32(*_u8(a,uint32(int32(uint32(b1)>>4))+uint32(_consts[54])))
b2=u&7
if int32(uint32(db)>>(uint(b2)%32))&1==0{p=f
goto d
}
aW=f+1
if l4==aW{goto aV
}
dc=int32(*_u8(a,uint32(l3+aW)))
b3=dc^128
if 63<uint32(b3){p=aW
goto d
}
aX=f+2
if l4==aX{p=l4
goto d
}
dd=int32(*_u8(a,uint32(aX+l3)))
b4=(dd^ -128)&255
if 63<uint32(b4){p=aX
goto d
}
aZ=b3<<6|b4|(b1<<12&258048|b2<<18)
a0=f+3
goto x
aV:p=l4
goto d
aO:b5=u&15
b6=int32(*_u8(a,uint32(l3+f)))
de=int32(*_u8(a,uint32(b5)+uint32(_consts[53])))
if int32(uint32(de)>>(uint(int32(uint32(b6)>>5))%32))&1==0{p=f
goto d
}
aY=f+1
if aY==l4{p=l4
goto d
}
df=int32(*_u8(a,uint32(aY+l3)))
b7=(df^ -128)&255
if 63<uint32(b7){p=aY
goto d
}
aZ=b6<<6&4032|b5<<12|b7
a0=f+2
goto x
aQ:if l5<0{goto t
}
b9=l5
goto aR
aS:ca=1
goto aT
Z:ao=an
ap=am+1
goto B
o:a3=b+12
A= -1
g= *_i32(a,uint32(a3))
if 244<y{q=g
goto e
}
if A==g{q=g
goto e
}
if 240<=y{goto aW
}
if 224<=y{goto aX
}
if y<194{q=g
goto e
}
dr=int32(*_u8(a,uint32(l3+g)))
ci=(dr^ -128)&255
if 63<uint32(ci){q=g
goto e
}
*_i32(a,uint32(a3))=g+1
a9=y<<6+ci-12288
aY:if a9<0{goto aZ
}
cj=a9
a0:if uint32(cj)<65536{goto a1
}
ck=2
a2:ds= *_i32(a,uint32(b)+12)
ao=ds
ap=ck+am
goto B
aa:di=int32(*_u8(a,uint32(y&15)+uint32(_consts[53])))
dj=int32(*_u8(a,uint32(l3+an)))
if int32(uint32(di)>>(uint(int32(uint32(dj)>>5))%32))&1==0{goto o
}
dk=int32(*_i8(a,uint32(l3+X+2)))
if-65<dk{goto o
}
ba=X+3
goto ab
y: *_i32(a,uint32(a3))=a8
a9=a7
goto aY
a3:a7= -1
a8=q
goto y
e:goto a3
aW:cb=int32(*_u8(a,uint32(l3+g)))
dm=int32(*_u8(a,uint32(int32(uint32(cb)>>4))+uint32(_consts[54])))
cc=y&7
if int32(uint32(dm)>>(uint(cc)%32))&1==0{q=g
goto e
}
a4=g+1
if A==a4{goto a4
}
dn=int32(*_u8(a,uint32(l3+a4)))
cd=dn^128
if 63<uint32(cd){q=a4
goto e
}
a5=g+2
if A==a5{q=A
goto e
}
do=int32(*_u8(a,uint32(a5+l3)))
ce=(do^ -128)&255
if 63<uint32(ce){q=a5
goto e
}
a7=cd<<6|ce|(cb<<12&258048|cc<<18)
a8=g+3
goto y
a4:q=A
goto e
aX:cf=y&15
cg=int32(*_u8(a,uint32(l3+g)))
dp=int32(*_u8(a,uint32(cf)+uint32(_consts[53])))
if int32(uint32(dp)>>(uint(int32(uint32(cg)>>5))%32))&1==0{q=g
goto e
}
a6=g+1
if a6==A{q=A
goto e
}
dq=int32(*_u8(a,uint32(a6+l3)))
ch=(dq^ -128)&255
if 63<uint32(ch){q=a6
goto e
}
a7=cg<<6&4032|cf<<12|ch
a8=g+2
goto y
aZ:if l5<0{goto A
}
cj=l5
goto a0
a1:ck=1
goto a2
S: *_i32(a,uint32(l2))=Z
goto T
U:cn=0
*_u16(a,uint32(l0+Z<<1))=uint16(cn)
if cm== -124{cp=cn
goto X
}
goto m
V:co= -124
goto W
}
func Fn36939(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aG,e3,b,aH,bw,aI,aJ,aK,bx,L,aL,z,N,e4,O,by int32
var P,Q,R,e5,bz,e6,bA,bB,e7,e8,bC,e9,bD,bE,S,aM int32
var bF,T,bG,bH,fa,fb,bI,A,aN,bJ,fc,bK,fd,fe,bL,ff int32
var aO,fg,fh,bM,U,aP,aQ,bN,fi,bO,fj,fk,fl,aR,fm,fn int32
var bP,V,aS,aT,bQ,fo,fp,fq,fr,aU,fs,ft,bR,j,bS,W int32
var aV,bT,fu,k,bU,bV,fv,fw,bW,bX,bY,fx,fy,fz,aW,bZ int32
var b0,l,b1,X,aX,b2,fA,n,b3,b4,fB,fC,b5,b6,b7,fD int32
var fE,fF,aY,b8,b9,o,ca,Y,aZ,cb,fG,p,cc,cd,fH,fI int32
var ce,cf,cg,fJ,fK,fL,a0,ch,ci,a1,a2,cj,ck,cl,cm,fM int32
var cn,co,fN,cp,a3,cq,cr,cs,ct,cu,cv,cw,fO,cx,cy,fP int32
var cz,a4,cA,cB,cC,cD,cE,cF,fQ,cG,cH,fR,cI,Z,fS,q int32
var aa,ab,cJ,cK,ac,fT,fU,fV,cL,cM,fW,fX,fY,cN,cO,fZ int32
var f0,f1,cP,cQ,f2,f3,f4,cR,ad,ae,cS,cT,af,f5,f6,f7 int32
var cU,cV,f8,f9,ga,cW,cX,gb,gc,gd,cY,cZ,ge,gf,gg,c0 int32
var a5,a6,c1,c2,c3,c4,gh,c5,c6,gi,c7,c8,B,c9,ag,a7 int32
var da,gj,C,db,dc,a8,gk,dd,de,gl,gm,df,dg,gn,a9,dh int32
var di,ba,bb,dj,dk,ah,dl,dm,gp,dn,do,gq,dp,ai,aj,dq int32
var dr,ak,gr,gs,gt,ds,dt,gu,gv,gw,du,dv,gx,gy,gz,dw int32
var dx,gA,gB,gC,dy,bc,bd,dz,dA,dB,dC,gD,dD,dE,gE,dF int32
var be,D,dG,dH,dI,dJ,dK,dL,dM,dN,dO,dP,dQ,dR,dS,dT int32
var dU,dV,bf,bg,e,dW,dX,f,g,h,i,dY,dZ,d0,d1,d2 int32
var d3,d4,d5,d6,d7,d8,gF,d9,gG,E,r,gH,al,gI,gJ,gK int32
var ea,gL,F,s,gM,am,gN,gO,gP,eb,bh,gQ,c,bi,bj,an int32
var ec,ed,gR,ee,bk,ef,eg,ao,gS,eh,ei,ej,ek,el,gT,d int32
var ap,gU,gV,em,gW,gX,en,gY,gZ,g0,eo,g1,g2,g3,ep,g4 int32
var eq,g5,bl,bm,er,g6,es,aq,g7,bn,ar,et,bo,eu,ev,as int32
var g8,ew,ex,bp,bq,ey,g9,ez,at,ha,br,au,eA,bs,eB,eC int32
var av,hb,eD,eE,t,eF,hc,aw,hd,eG,eH,he,eI,eJ,eK,eL int32
var ax,hf,bt,ay,eM,bu,eN,eO,az,hg,eP,eQ,eR,aA,bv,eS int32
var eT,hh,hi,eU,eV,eW,hj,hk,eX,hl,G,u,hm,aB,hn,ho int32
var hp,eY,hq,H,v,hr,aC,hs,ht,hu,eZ,hv,I,w,hw,aD int32
var hx,hy,hz,e0,hA,J,x,hB,aE,hC,hD,hE,e1,hF,K,y int32
var hG,aF,hH,hI,hJ,e2 int32
var hK,hL,hM,hN,hO,hP,hQ,hR int64
aG=0
e3=m.G0
b=e3-4160
m.G0=b
aH=aG
bw=aG
aI=aG
a:aJ=aI
aK=aH
bx=64
b:L=b+2624+aK
aL=6
z=l1+aJ
N=4
e4=int32(*_u8(a,uint32(z+N)))
O=2
by=int32(*_u8(a,uint32(z+3)))
P=3329
Q=512
R=10
e5=int32(uint32((e4<<(uint(O)%32)|int32(uint32(by)>>(uint(aL)%32)))*P+Q)>>(uint(R)%32))
*_u16(a,uint32(L+aL))=uint16(e5)
bz=int32(*_u8(a,uint32(z+O)))
e6=int32(uint32((by<<(uint(N)%32)&1008|int32(uint32(bz)>>(uint(N)%32)))*P+Q)>>(uint(R)%32))
*_u16(a,uint32(L+N))=uint16(e6)
bA=1
bB=int32(*_u8(a,uint32(z+bA)))
e7=int32(uint32((bz<<(uint(aL)%32)&960|int32(uint32(bB)>>(uint(O)%32)))*P+Q)>>(uint(R)%32))
*_u16(a,uint32(L+O))=uint16(e7)
e8=int32(*_u8(a,uint32(z)))
bC=8
e9=int32(uint32((e8|bB<<(uint(bC)%32)&768)*P+Q)>>(uint(R)%32))
*_u16(a,uint32(L))=uint16(e9)
bD=bx-bA
if bD!=0{aJ=aJ+5
aK=aK+bC
bx=bD
goto b
}
bE=bw+1
if bE!=3{aH=aH+512
bw=bE
aI=aI+320
goto a
}
S=b+576
aM=960
c:bF=int32(*_u8(a,uint32(l1+aM)))
T=4
bG=3329
bH=8
fa=int32(uint32(int32(uint32(bF)>>(uint(T)%32))*bG+bH)>>(uint(T)%32))
*_u16(a,uint32(S+2))=uint16(fa)
fb=int32(uint32(bF&15*bG+bH)>>(uint(T)%32))
*_u16(a,uint32(S))=uint16(fb)
bI=aM+1
if bI!=1088{S=S+T
aM=bI
goto c
}
A=l2
aN=0
d:bJ=b+1088+aN
fc=int32(*_u8(a,uint32(A)))
bK=A+1
fd=int32(*_u8(a,uint32(bK)))
fe=fc|fd<<8&3840
*_u16(a,uint32(bJ))=uint16(fe)
bL=2
ff=int32(*_u8(a,uint32(A+bL)))
aO=4
fg=int32(*_u8(a,uint32(bK)))
fh=ff<<(uint(aO)%32)|int32(uint32(fg)>>(uint(aO)%32))
*_u16(a,uint32(bJ+bL))=uint16(fh)
bM=aN+aO
if bM!=512{A=A+3
aN=bM
goto d
}
U=b+1602
aP=0
e:aQ=l2+aP
bN=aQ+385
fi=int32(*_u8(a,uint32(bN)))
bO=384
fj=int32(*_u8(a,uint32(aQ+bO)))
fk=fi<<8&3840|fj
*_u16(a,uint32(U-2))=uint16(fk)
fl=int32(*_u8(a,uint32(aQ+386)))
aR=4
fm=int32(*_u8(a,uint32(bN)))
fn=fl<<(uint(aR)%32)|int32(uint32(fm)>>(uint(aR)%32))
*_u16(a,uint32(U))=uint16(fn)
bP=aP+3
if bP!=bO{U=U+aR
aP=bP
goto e
}
V=b+2114
aS=0
f:aT=l2+aS
bQ=aT+769
fo=int32(*_u8(a,uint32(bQ)))
fp=int32(*_u8(a,uint32(aT+768)))
fq=fo<<8&3840|fp
*_u16(a,uint32(V-2))=uint16(fq)
fr=int32(*_u8(a,uint32(aT+770)))
aU=4
fs=int32(*_u8(a,uint32(bQ)))
ft=fr<<(uint(aU)%32)|int32(uint32(fs)>>(uint(aU)%32))
*_u16(a,uint32(V))=uint16(ft)
bR=aS+3
if bR!=384{V=V+aU
aS=bR
goto f
}
j=128
bS=1
g:W=0
aV=bS
h:bT=1
fu=int32(*_i16(a,uint32(aV<<(uint(bT)%32))+uint32(_consts[55])))
k=b+2624+W<<(uint(bT)%32)
bU=W
i:bV=k+j<<1
fv=int32(*_u16(a,uint32(k)))
fw=int32(*_i16(a,uint32(bV)))
bW=fw*fu
bX=16
bY=int32(uint32(bW*-218038272>>(uint(bX)%32)*-3329+bW)>>(uint(bX)%32))
fx=fv-bY
*_u16(a,uint32(bV))=uint16(fx)
fy=int32(*_u16(a,uint32(k)))
fz=fy+bY
*_u16(a,uint32(k))=uint16(fz)
aW=bU+1
if uint32(aW)<uint32(j+W){k=k+2
bU=aW
goto i
}
bZ=aV+1
b0=j+aW
if uint32(b0)<256{W=b0
aV=bZ
goto h
}
if 3<uint32(j){j=int32(uint32(j)>>1)
bS=bZ
goto g
}
l=128
b1=1
j:X=0
aX=b1
k:b2=1
fA=int32(*_i16(a,uint32(aX<<(uint(b2)%32))+uint32(_consts[55])))
n=b+3136+X<<(uint(b2)%32)
b3=X
l:b4=n+l<<1
fB=int32(*_u16(a,uint32(n)))
fC=int32(*_i16(a,uint32(b4)))
b5=fC*fA
b6=16
b7=int32(uint32(b5*-218038272>>(uint(b6)%32)*-3329+b5)>>(uint(b6)%32))
fD=fB-b7
*_u16(a,uint32(b4))=uint16(fD)
fE=int32(*_u16(a,uint32(n)))
fF=fE+b7
*_u16(a,uint32(n))=uint16(fF)
aY=b3+1
if uint32(aY)<uint32(l+X){n=n+2
b3=aY
goto l
}
b8=aX+1
b9=l+aY
if uint32(b9)<256{X=b9
aX=b8
goto k
}
if 3<uint32(l){l=int32(uint32(l)>>1)
b1=b8
goto j
}
o=128
ca=1
m:Y=0
aZ=ca
n:cb=1
fG=int32(*_i16(a,uint32(aZ<<(uint(cb)%32))+uint32(_consts[55])))
p=b+3648+Y<<(uint(cb)%32)
cc=Y
o:cd=p+o<<1
fH=int32(*_u16(a,uint32(p)))
fI=int32(*_i16(a,uint32(cd)))
ce=fI*fG
cf=16
cg=int32(uint32(ce*-218038272>>(uint(cf)%32)*-3329+ce)>>(uint(cf)%32))
fJ=fH-cg
*_u16(a,uint32(cd))=uint16(fJ)
fK=int32(*_u16(a,uint32(p)))
fL=fK+cg
*_u16(a,uint32(p))=uint16(fL)
a0=cc+1
if uint32(a0)<uint32(o+Y){p=p+2
cc=a0
goto o
}
ch=aZ+1
ci=o+a0
if uint32(ci)<256{Y=ci
aZ=ch
goto n
}
if 3<uint32(o){o=int32(uint32(o)>>1)
ca=ch
goto m
}
a1=0
p:a2=b+2624+a1
cj=int32(*_i16(a,uint32(a2)))
ck=20159
cl=26
cm= -3329
fM=cj*ck>>(uint(cl)%32)*cm+cj
*_u16(a,uint32(a2))=uint16(fM)
cn=a2+2
co=int32(*_i16(a,uint32(cn)))
fN=co*ck>>(uint(cl)%32)*cm+co
*_u16(a,uint32(cn))=uint16(fN)
cp=a1+4
if cp!=512{a1=cp
goto p
}
a3=0
q:cq=b+2624+a3
cr=512
cs=cq+cr
ct=int32(*_i16(a,uint32(cs)))
cu=20159
cv=26
cw= -3329
fO=ct*cu>>(uint(cv)%32)*cw+ct
*_u16(a,uint32(cs))=uint16(fO)
cx=cq+514
cy=int32(*_i16(a,uint32(cx)))
fP=cy*cu>>(uint(cv)%32)*cw+cy
*_u16(a,uint32(cx))=uint16(fP)
cz=a3+4
if cz!=cr{a3=cz
goto q
}
a4=0
r:cA=b+2624+a4
cB=cA+1024
cC=int32(*_i16(a,uint32(cB)))
cD=20159
cE=26
cF= -3329
fQ=cC*cD>>(uint(cE)%32)*cF+cC
*_u16(a,uint32(cB))=uint16(fQ)
cG=cA+1026
cH=int32(*_i16(a,uint32(cG)))
fR=cH*cD>>(uint(cE)%32)*cF+cH
*_u16(a,uint32(cG))=uint16(fR)
cI=a4+4
if cI!=512{a4=cI
goto r
}
Z=b- -64
fS=m.G0
q=fS-512
m.G0=q
Fn36940(m,Z,b+1088,b+2624)
a=m.M
Fn36940(m,q,b+1600,b+3136)
a=m.M
aa= -512
s:ab=Z+aa
cJ=512
cK=ab+cJ
ac=aa+q
fT=int32(*_u16(a,uint32(ac+cJ)))
fU=int32(*_u16(a,uint32(cK)))
fV=fT+fU
*_u16(a,uint32(cK))=uint16(fV)
cL=514
cM=ab+cL
fW=int32(*_u16(a,uint32(ac+cL)))
fX=int32(*_u16(a,uint32(cM)))
fY=fW+fX
*_u16(a,uint32(cM))=uint16(fY)
cN=516
cO=ab+cN
fZ=int32(*_u16(a,uint32(ac+cN)))
f0=int32(*_u16(a,uint32(cO)))
f1=fZ+f0
*_u16(a,uint32(cO))=uint16(f1)
cP=518
cQ=ab+cP
f2=int32(*_u16(a,uint32(ac+cP)))
f3=int32(*_u16(a,uint32(cQ)))
f4=f2+f3
*_u16(a,uint32(cQ))=uint16(f4)
cR=aa+8
if cR!=0{aa=cR
goto s
}
Fn36940(m,q,b+2112,b+3648)
a=m.M
ad= -512
t:ae=Z+ad
cS=512
cT=ae+cS
af=ad+q
f5=int32(*_u16(a,uint32(af+cS)))
f6=int32(*_u16(a,uint32(cT)))
f7=f5+f6
*_u16(a,uint32(cT))=uint16(f7)
cU=514
cV=ae+cU
f8=int32(*_u16(a,uint32(af+cU)))
f9=int32(*_u16(a,uint32(cV)))
ga=f8+f9
*_u16(a,uint32(cV))=uint16(ga)
cW=516
cX=ae+cW
gb=int32(*_u16(a,uint32(af+cW)))
gc=int32(*_u16(a,uint32(cX)))
gd=gb+gc
*_u16(a,uint32(cX))=uint16(gd)
cY=518
cZ=ae+cY
ge=int32(*_u16(a,uint32(af+cY)))
gf=int32(*_u16(a,uint32(cZ)))
gg=ge+gf
*_u16(a,uint32(cZ))=uint16(gg)
c0=ad+8
if c0!=0{ad=c0
goto t
}
a5=0
u:a6=Z+a5
c1=int32(*_i16(a,uint32(a6)))
c2=20159
c3=26
c4= -3329
gh=c1*c2>>(uint(c3)%32)*c4+c1
*_u16(a,uint32(a6))=uint16(gh)
c5=a6+2
c6=int32(*_i16(a,uint32(c5)))
gi=c6*c2>>(uint(c3)%32)*c4+c6
*_u16(a,uint32(c5))=uint16(gi)
c7=a5+4
if c7!=512{a5=c7
goto u
}
m.G0=q+512
c8=127
B=2
v:c9=B<<1
ag=0
a7=c8
w:da=1
gj=int32(*_i16(a,uint32(a7<<(uint(da)%32))+uint32(_consts[55])))
C=b- -64+ag<<(uint(da)%32)
db=ag
x:dc=int32(*_i16(a,uint32(C)))
a8=C+c9
gk=int32(*_u16(a,uint32(a8)))
dd=dc+gk
de= -3329
gl=base.I32_extend16_s(dd)*20159>>26*de+dd
*_u16(a,uint32(C))=uint16(gl)
gm=int32(*_i16(a,uint32(a8)))
df=(gm-dc)*gj
dg=16
gn=int32(uint32(df*-218038272>>(uint(dg)%32)*de+df)>>(uint(dg)%32))
*_u16(a,uint32(a8))=uint16(gn)
a9=db+1
if uint32(a9)<uint32(ag+B){C=C+2
db=a9
goto x
}
dh=a7-1
di=a9+B
if uint32(di)<256{ag=di
a7=dh
goto w
}
if uint32(B)<65{c8=dh
B=c9
goto v
}
ba=0
y:bb=b- -64+ba
dj=int32(*_i16(a,uint32(bb)))
dk= -660537344
ah=16
dl= -3329
dm=1441
gp=int32(uint32(dj*dk>>(uint(ah)%32)*dl+dj*dm)>>(uint(ah)%32))
*_u16(a,uint32(bb))=uint16(gp)
dn=bb+2
do=int32(*_i16(a,uint32(dn)))
gq=int32(uint32(do*dk>>(uint(ah)%32)*dl+do*dm)>>(uint(ah)%32))
*_u16(a,uint32(dn))=uint16(gq)
dp=ba+4
if dp!=512{ba=dp
goto y
}
ai= -512
z:aj=b- -64+ai
dq=512
dr=aj+dq
ak=b+576+ai
gr=int32(*_u16(a,uint32(ak+dq)))
gs=int32(*_u16(a,uint32(dr)))
gt=gr-gs
*_u16(a,uint32(dr))=uint16(gt)
ds=514
dt=aj+ds
gu=int32(*_u16(a,uint32(ak+ds)))
gv=int32(*_u16(a,uint32(dt)))
gw=gu-gv
*_u16(a,uint32(dt))=uint16(gw)
du=516
dv=aj+du
gx=int32(*_u16(a,uint32(ak+du)))
gy=int32(*_u16(a,uint32(dv)))
gz=gx-gy
*_u16(a,uint32(dv))=uint16(gz)
dw=518
dx=aj+dw
gA=int32(*_u16(a,uint32(ak+dw)))
gB=int32(*_u16(a,uint32(dx)))
gC=gA-gB
*_u16(a,uint32(dx))=uint16(gC)
dy=ai+8
if dy!=0{ai=dy
goto z
}
bc=0
A:bd=b- -64+bc
dz=int32(*_i16(a,uint32(bd)))
dA=20159
dB=26
dC= -3329
gD=dz*dA>>(uint(dB)%32)*dC+dz
*_u16(a,uint32(bd))=uint16(gD)
dD=bd+2
dE=int32(*_i16(a,uint32(dD)))
gE=dE*dA>>(uint(dB)%32)*dC+dE
*_u16(a,uint32(dD))=uint16(gE)
dF=bc+4
if dF!=512{bc=dF
goto A
}
be=0
B:D=b- -64+be
dG=int32(*_u16(a,uint32(D)))
dH=dG-3329
if base.I32_extend16_s(dH)<0{goto C
}
dI=dH
D: *_u16(a,uint32(D))=uint16(dI)
dJ=D+2
dK=int32(*_u16(a,uint32(dJ)))
dL=dK-3329
if base.I32_extend16_s(dL)<0{goto E
}
dM=dL
F: *_u16(a,uint32(dJ))=uint16(dM)
dN=D+4
dO=int32(*_u16(a,uint32(dN)))
dP=dO-3329
if base.I32_extend16_s(dP)<0{goto G
}
dQ=dP
H: *_u16(a,uint32(dN))=uint16(dQ)
dR=D+6
dS=int32(*_u16(a,uint32(dR)))
dT=dS-3329
if base.I32_extend16_s(dT)<0{goto I
}
dU=dT
J: *_u16(a,uint32(dR))=uint16(dU)
dV=be+8
if dV!=512{be=dV
goto B
}
bf=0
bg=b
K:e=b- -64+bf
dW=2
dX=int32(*_i16(a,uint32(e+dW)))
f=15
g=3329
h=161270
i=134176640
dY=int32(*_i16(a,uint32(e)))
dZ=1
d0=4
d1=int32(*_i16(a,uint32(e+d0)))
d2=int32(*_i16(a,uint32(e+6)))
d3=8
d4=int32(*_i16(a,uint32(e+d3)))
d5=16
d6=int32(*_i16(a,uint32(e+10)))
d7=int32(*_i16(a,uint32(e+12)))
d8=int32(*_i16(a,uint32(e+14)))
gF=int32(uint32((int32(uint32(dX)>>(uint(f)%32))&g+dX)*h+i)>>27)&dW|int32(uint32((int32(uint32(dY)>>(uint(f)%32))&g+dY)*h+i)>>28)&dZ|int32(uint32((int32(uint32(d1)>>(uint(f)%32))&g+d1)*h+i)>>26)&d0|int32(uint32((int32(uint32(d2)>>(uint(f)%32))&g+d2)*h+i)>>25)&d3|int32(uint32((int32(uint32(d4)>>(uint(f)%32))&g+d4)*h+i)>>24)&d5|int32(uint32((int32(uint32(d6)>>(uint(f)%32))&g+d6)*h+i)>>23)&32|int32(uint32((int32(uint32(d7)>>(uint(f)%32))&g+d7)*h+i)>>22)&64|int32(uint32((int32(uint32(d8)>>(uint(f)%32))&g+d8)*h+i)>>21)&128
*_u8(a,uint32(bg))=uint8(gF)
d9=bf+d5
if d9!=512{bf=d9
bg=bg+dZ
goto K
}
gG=m.G0
E=gG-16
*_i32(a,uint32(E)+12)=b+1088
r=0
L:gH= *_i32(a,uint32(E)+12)
al=0
*_u8(a,uint32(gH+r))=uint8(al)
gI= *_i32(a,uint32(E)+12)
*_u8(a,uint32(gI+r+1))=uint8(al)
gJ= *_i32(a,uint32(E)+12)
*_u8(a,uint32(gJ+r+2))=uint8(al)
gK= *_i32(a,uint32(E)+12)
*_u8(a,uint32(gK+r+3))=uint8(al)
ea=r+4
if 1536!=ea{r=ea
goto L
}
gL=m.G0
F=gL-16
*_i32(a,uint32(F)+12)=b- -64
s=0
M:gM= *_i32(a,uint32(F)+12)
am=0
*_u8(a,uint32(gM+s))=uint8(am)
gN= *_i32(a,uint32(F)+12)
*_u8(a,uint32(gN+s+1))=uint8(am)
gO= *_i32(a,uint32(F)+12)
*_u8(a,uint32(gO+s+2))=uint8(am)
gP= *_i32(a,uint32(F)+12)
*_u8(a,uint32(gP+s+3))=uint8(am)
eb=s+4
if 512!=eb{s=eb
goto M
}
hK= *_i64(a,uint32(l2+2336))
*_i64(a,uint32(b)+32)=hK
hL= *_i64(a,uint32(l2+2344))
*_i64(a,uint32(b)+40)=hL
hM= *_i64(a,uint32(l2+2352))
*_i64(a,uint32(b)+48)=hM
hN= *_i64(a,uint32(l2+2360))
*_i64(a,uint32(b)+56)=hN
bh=0
gQ=m.G0
c=gQ-256
m.G0=c
Fn2843(m,c)
a=m.M
*_u8(a,uint32(c)+236)=uint8(bh)
*_i32(a,uint32(c)+232)=64
*_i64(a,uint32(c)+224)=309237645312
bi=base.I32_wrap_i64(int64(64))
if bi!=0{goto N
}
O:Fn36928(m,c,b+576)
a=m.M
ej=256
Fn37037(m,c,ej)
a=m.M
m.G0=c+ej
ek=b+2624
Fn36938(m,ek,b,l2+1152,b+608)
a=m.M
el=0
gT=m.G0
d=gT-16
*_i32(a,uint32(d)+12)=l1
*_i32(a,uint32(d)+8)=ek
*_u8(a,uint32(d)+7)=uint8(el)
ap=el
P:gU=int32(*_u8(a,uint32(d)+7))
gV= *_i32(a,uint32(d)+8)
em=gV+ap
gW=int32(*_u8(a,uint32(em)))
gX= *_i32(a,uint32(d)+12)
en=gX+ap
gY=int32(*_u8(a,uint32(en)))
gZ=gU|(gW^gY)
*_u8(a,uint32(d)+7)=uint8(gZ)
g0=int32(*_u8(a,uint32(d)+7))
eo=1
g1=int32(*_u8(a,uint32(em+eo)))
g2=int32(*_u8(a,uint32(en+eo)))
g3=g0|(g1^g2)
*_u8(a,uint32(d)+7)=uint8(g3)
ep=ap+2
if 1088!=ep{ap=ep
goto P
}
g4=int32(*_u8(a,uint32(d)+7))
eq=1
Fn2843(m,b+1088)
a=m.M
g5=7936
*_u16(a,uint32(b+1316))=uint16(g5)
*_i32(a,uint32(b+1312))=0
bl=b+1088
bm=base.I32_wrap_i64(int64(32))
er=b+1316
g6=int32(*_u8(a,uint32(er)))
if g6!=0{goto Q
}
R:if bm!=0{goto S
}
T:bp=b+1088
bq=base.I32_wrap_i64(int64(1088))
ey=b+1316
g9=int32(*_u8(a,uint32(ey)))
if g9!=0{goto U
}
V:if bq!=0{goto W
}
X:t=b+1088
eF=32
hc=m.G0
aw=hc-16
m.G0=aw
hd=int32(*_u8(a,uint32(b+1316)))
if hd==0{goto Y
}
Z:ax=b+1312
hf= *_i32(a,uint32(ax))
bt=hf
ay=0
aa:if bt==136{goto ab
}
bu=bt
ac:eN=136-bu
eO=eF-ay
if uint32(eN)<uint32(eO){goto ad
}
az=eO
ae:Fn36924(m,t,b- -64+ay,bu,az)
a=m.M
hg= *_i32(a,uint32(ax))
eP=hg+az
*_i32(a,uint32(ax))=eP
eQ=ay+az
if uint32(eQ)<uint32(eF){bt=eP
ay=eQ
goto aa
}
m.G0=aw+16
eR=(int32(uint32(g4-eq)>>31)-eq)>>31
aA=0
af:bv=b+576+aA
eS=int32(*_u8(a,uint32(bv)))
eT=b- -64+aA
hh=int32(*_u8(a,uint32(eT)))
hi=(eS^hh)&eR^eS
*_u8(a,uint32(bv))=uint8(hi)
eU=1
eV=bv+eU
eW=int32(*_u8(a,uint32(eV)))
hj=int32(*_u8(a,uint32(eT+eU)))
hk=(eW^hj)&eR^eW
*_u8(a,uint32(eV))=uint8(hk)
eX=aA+2
if eX!=32{aA=eX
goto af
}
hO= *_i64(a,uint32(b)+600)
*_i64(a,uint32(l0)+24)=hO
hP= *_i64(a,uint32(b)+592)
*_i64(a,uint32(l0)+16)=hP
hQ= *_i64(a,uint32(b)+584)
*_i64(a,uint32(l0)+8)=hQ
hR= *_i64(a,uint32(b)+576)
*_i64(a,uint32(l0))=hR
hl=m.G0
G=hl-16
*_i32(a,uint32(G)+12)=b
u=0
ag:hm= *_i32(a,uint32(G)+12)
aB=0
*_u8(a,uint32(hm+u))=uint8(aB)
hn= *_i32(a,uint32(G)+12)
*_u8(a,uint32(hn+u+1))=uint8(aB)
ho= *_i32(a,uint32(G)+12)
*_u8(a,uint32(ho+u+2))=uint8(aB)
hp= *_i32(a,uint32(G)+12)
*_u8(a,uint32(hp+u+3))=uint8(aB)
eY=u+4
if 64!=eY{u=eY
goto ag
}
hq=m.G0
H=hq-16
*_i32(a,uint32(H)+12)=b+576
v=0
ah:hr= *_i32(a,uint32(H)+12)
aC=0
*_u8(a,uint32(hr+v))=uint8(aC)
hs= *_i32(a,uint32(H)+12)
*_u8(a,uint32(hs+v+1))=uint8(aC)
ht= *_i32(a,uint32(H)+12)
*_u8(a,uint32(ht+v+2))=uint8(aC)
hu= *_i32(a,uint32(H)+12)
*_u8(a,uint32(hu+v+3))=uint8(aC)
eZ=v+4
if 64!=eZ{v=eZ
goto ah
}
hv=m.G0
I=hv-16
*_i32(a,uint32(I)+12)=b- -64
w=0
ai:hw= *_i32(a,uint32(I)+12)
aD=0
*_u8(a,uint32(hw+w))=uint8(aD)
hx= *_i32(a,uint32(I)+12)
*_u8(a,uint32(hx+w+1))=uint8(aD)
hy= *_i32(a,uint32(I)+12)
*_u8(a,uint32(hy+w+2))=uint8(aD)
hz= *_i32(a,uint32(I)+12)
*_u8(a,uint32(hz+w+3))=uint8(aD)
e0=w+4
if 32!=e0{w=e0
goto ai
}
hA=m.G0
J=hA-16
*_i32(a,uint32(J)+12)=b+2624
x=0
aj:hB= *_i32(a,uint32(J)+12)
aE=0
*_u8(a,uint32(hB+x))=uint8(aE)
hC= *_i32(a,uint32(J)+12)
*_u8(a,uint32(hC+x+1))=uint8(aE)
hD= *_i32(a,uint32(J)+12)
*_u8(a,uint32(hD+x+2))=uint8(aE)
hE= *_i32(a,uint32(J)+12)
*_u8(a,uint32(hE+x+3))=uint8(aE)
e1=x+4
if 1088!=e1{x=e1
goto aj
}
hF=m.G0
K=hF-16
*_i32(a,uint32(K)+12)=b+1088
y=0
ak:hG= *_i32(a,uint32(K)+12)
aF=0
*_u8(a,uint32(hG+y))=uint8(aF)
hH= *_i32(a,uint32(K)+12)
*_u8(a,uint32(hH+y+1))=uint8(aF)
hI= *_i32(a,uint32(K)+12)
*_u8(a,uint32(hI+y+2))=uint8(aF)
hJ= *_i32(a,uint32(K)+12)
*_u8(a,uint32(hJ+y+3))=uint8(aF)
e2=y+4
if 256!=e2{y=e2
goto ak
}
m.G0=b+4160
return 0
C:dI=dG
goto D
E:dM=dK
goto F
G:dQ=dO
goto H
I:dU=dS
goto J
N:bj=bh
an=bh
al:ec= *_i32(a,uint32(c)+228)
if ec==bj{goto am
}
ee=ec
bk=bj
an:ef=ee-bk
eg=bi-an
if uint32(ef)<uint32(eg){goto ao
}
ao=eg
ap:Fn36923(m,c,b+an,bk,ao)
a=m.M
gS= *_i32(a,uint32(c)+224)
eh=gS+ao
*_i32(a,uint32(c)+224)=eh
ei=ao+an
if uint32(ei)<uint32(bi){bj=eh
an=ei
goto al
}
goto O
am:Fn36922(m,c)
a=m.M
ed=0
*_i32(a,uint32(c)+224)=ed
gR= *_i32(a,uint32(c)+228)
ee=gR
bk=ed
goto an
ao:ao=ef
goto ap
Q:Fn36922(m,bl)
a=m.M
es=0
*_i32(a,uint32(b+1312))=es
*_u8(a,uint32(er))=uint8(es)
goto R
S:aq=b+1312
g7= *_i32(a,uint32(aq))
bn=g7
ar=0
aq:if bn==136{goto ar
}
bo=bn
as:eu=136-bo
ev=bm-ar
if uint32(eu)<uint32(ev){goto at
}
as=ev
au:Fn36923(m,bl,l2+2368+ar,bo,as)
a=m.M
g8= *_i32(a,uint32(aq))
ew=g8+as
*_i32(a,uint32(aq))=ew
ex=as+ar
if uint32(ex)<uint32(bm){bn=ew
ar=ex
goto aq
}
goto T
ar:Fn36922(m,bl)
a=m.M
et=0
*_i32(a,uint32(aq))=et
bo=et
goto as
at:as=eu
goto au
U:Fn36922(m,bp)
a=m.M
ez=0
*_i32(a,uint32(b+1312))=ez
*_u8(a,uint32(ey))=uint8(ez)
goto V
W:at=b+1312
ha= *_i32(a,uint32(at))
br=ha
au=0
av:if br==136{goto aw
}
bs=br
ax:eB=136-bs
eC=bq-au
if uint32(eB)<uint32(eC){goto ay
}
av=eC
az:Fn36923(m,bp,l1+au,bs,av)
a=m.M
hb= *_i32(a,uint32(at))
eD=hb+av
*_i32(a,uint32(at))=eD
eE=av+au
if uint32(eE)<uint32(bq){br=eD
au=eE
goto av
}
goto X
aw:Fn36922(m,bp)
a=m.M
eA=0
*_i32(a,uint32(at))=eA
bs=eA
goto ax
ay:av=eB
goto az
Y:eG=b+1312
eH= *_i32(a,uint32(eG))
switch eH-135{case 0:goto aA
case 1:goto aB
default:eJ=eH
}
aC:Fn36923(m,t,b+1317,eJ,1)
a=m.M
eK=128
aD: *_u8(a,uint32(aw)+15)=uint8(eK)
eL=1
Fn36923(m,t,aw+15,135,eL)
a=m.M
Fn36922(m,t)
a=m.M
*_u8(a,uint32(b+1316))=uint8(eL)
*_i32(a,uint32(b+1312))=0
goto Z
aB:Fn36922(m,t)
a=m.M
eI=0
*_i32(a,uint32(eG))=eI
eJ=eI
goto aC
aA:he=int32(*_u8(a,uint32(b+1317)))
eK=he^ -128
goto aD
ab:Fn36922(m,t)
a=m.M
eM=0
*_i32(a,uint32(ax))=eM
bu=eM
goto ac
ad:az=eN
goto ae
}
func Fn37181(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var am,an,ao,d,ap,aq,ar,r,D,E,F,i,s,as,at,au int32
var av,G,H,aw,ax,ay,az,aA,t,I,aB,aC,aD,aE,aF,J int32
var K,aG,aH,aI,aJ,aK,aL,L,aM,aN,aO,u,N,O,P,aP int32
var aQ,n,Q,R,S,aR,aS,aT,aU,aV,aW,T,j,U,aX,v int32
var aY,aZ,a0,V,W,X,a1,a2,f,b,w,a3,c,Y,a4,a5 int32
var a6,a7,a8,a9,ba,bb,bc,bd,be,k,bf,Z,bg,bh,bi,bj int32
var bk,bl,bm,bn,x,aa,bo,bp,y,bq,br,bs,o,ab,bt,bu int32
var bv,bw,bx,by,bz,bA,bB,bC,e,ac,bD,bE,bF,bG,bH,p int32
var bI,ad,bJ,bK,bL,bM,bN,bO,bP,bQ,bR,bS,bT,bU,bV,ae int32
var af,bW,bX,bY,bZ,z,ag,b0,b1,b2,b3,b4,b5,b6,b7,ah int32
var ai,b8,b9,ca,cb,cc,cd,ce,cf,cg,ch,ci,cj,aj,ck,q int32
var cl,g,A,l,B,cm,cn,co,cp,cq,cr,ak,cs,ct,cu,cv int32
var cw,cx,cy,cz,cA,cB,cC,cD,cE,cF,al int32
var C int64
var h float64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=a6,a8,bb,bd,bg,bi,bl,bo,bq,bt,bv,by,bA,bG,bM,bO
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=bQ,bS,bW,bY,b1,b4,b6,b8,ca,cc,ce,cg,ci,cm,co,cq
_,_,_,_=cs,cu,cw,cy
am=m.G0
an=m.G4
if am-an<65536{goto k
}
ao=m.G0
d=ao-96
m.G0=d
ap= *(*int32)(unsafe.Add(a,_consts[56]))
aq= *(*int32)(unsafe.Add(a,_consts[57]))
m.T0[aq].(func(*base.Module,int32,int32,int32))(m,ap,9791982,0)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
r= *_i32(a,uint32(l0)+12)
if 0<r{goto l
}
m:aM= *(*int32)(unsafe.Add(a,_consts[56]))
aN= *(*int32)(unsafe.Add(a,_consts[57]))
m.T0[aN].(func(*base.Module,int32,int32,int32))(m,aM,9792046,0)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
u= *_i32(a,uint32(l0)+28)
if 0<u{goto n
}
o:m.G0=d+96
return
k:base.Wasm_trap_unreachable()
for{}
a:return
l:D=14
E=r-1
if uint32(D)<=uint32(E){goto p
}
F=E
q:i=r<<2-4
s=0
r: *_i32(a,uint32(d)+80)=s
as= *(*int32)(unsafe.Add(a,_consts[56]))
at= *(*int32)(unsafe.Add(a,_consts[57]))
m.T0[at].(func(*base.Module,int32,int32,int32))(m,as,9607125,d+80)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av= *_i32(a,uint32(l0)+20)
G= *_i32(a,uint32(av+i))
H= *_i32(a,uint32(G)+16)
if H!=0{goto s
}
t=G
t:I= *_i32(a,uint32(t)+8)
if I!=0{goto u
}
J=t
v:K= *_i32(a,uint32(J)+24)
if K!=0{goto w
}
x:aJ= *(*int32)(unsafe.Add(a,_consts[56]))
aK= *(*int32)(unsafe.Add(a,_consts[57]))
m.T0[aK].(func(*base.Module,int32,int32,int32))(m,aJ,9843598,0)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
L=s+1
if F+1!=L{i=i-4
s=L
goto r
}
goto m
p:F=D
goto q
s: *_i32(a,uint32(d)+64)=H
aw= *(*int32)(unsafe.Add(a,_consts[56]))
ax= *(*int32)(unsafe.Add(a,_consts[57]))
m.T0[ax].(func(*base.Module,int32,int32,int32))(m,aw,9604730,d- -64)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az= *_i32(a,uint32(l0)+20)
aA= *_i32(a,uint32(az+i))
t=aA
goto t
u: *_i32(a,uint32(d)+48)=I
aB= *(*int32)(unsafe.Add(a,_consts[56]))
aC= *(*int32)(unsafe.Add(a,_consts[57]))
m.T0[aC].(func(*base.Module,int32,int32,int32))(m,aB,9604730,d+48)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aE= *_i32(a,uint32(l0)+20)
aF= *_i32(a,uint32(aE+i))
J=aF
goto v
w: *_i32(a,uint32(d)+32)=K
aG= *(*int32)(unsafe.Add(a,_consts[56]))
aH= *(*int32)(unsafe.Add(a,_consts[57]))
m.T0[aH].(func(*base.Module,int32,int32,int32))(m,aG,9604730,d+32)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto x
n:N=14
O=u-1
if uint32(N)<=uint32(O){goto y
}
P=O
z:aP= *(*int32)(unsafe.Add(a,_consts[58]))
aQ= *(*int32)(unsafe.Add(a,_consts[59]))
n=0
Q=u
A:R=Q-1
S=R<<2
aR= *_i32(a,uint32(l0)+36)
aS= *_i32(a,uint32(S+aR))
if aS==0{goto f
}
*_i32(a,uint32(d)+16)=n
aT= *(*int32)(unsafe.Add(a,_consts[56]))
aU= *(*int32)(unsafe.Add(a,_consts[57]))
m.T0[aU].(func(*base.Module,int32,int32,int32))(m,aT,9770389,d+16)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
aW= *_i32(a,uint32(l0)+36)
T= *_i32(a,uint32(aW+S))
if T==0{goto f
}
j=T
B:U= *_i32(a,uint32(j)+4)
if U==0{goto C
}
aX= *_i32(a,uint32(U)+4)
switch aX-19{case 0:v=9605654
goto c
case 1:goto D
default:}
E:V= *(*int32)(unsafe.Add(a,_consts[56]))
W= *(*int32)(unsafe.Add(a,_consts[57]))
X= *_i32(a,uint32(j)+12)
if X!=0{goto F
}
m.T0[W].(func(*base.Module,int32,int32,int32))(m,V,9603394,0)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
G:f= *_i32(a,uint32(j)+28)
if f!=0{goto H
}
cA= *(*int32)(unsafe.Add(a,_consts[56]))
cB= *(*int32)(unsafe.Add(a,_consts[57]))
m.T0[cB].(func(*base.Module,int32,int32,int32))(m,cA,9603406,0)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
g:cD= *(*int32)(unsafe.Add(a,_consts[56]))
cE= *(*int32)(unsafe.Add(a,_consts[57]))
m.T0[cE].(func(*base.Module,int32,int32,int32))(m,cD,9843598,0)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
al= *_i32(a,uint32(j))
if al!=0{j=al
goto B
}
f:if n!=P{n=n+1
Q=R
goto A
}
goto o
y:P=N
goto z
c:aY= *(*int32)(unsafe.Add(a,_consts[56]))
aZ= *(*int32)(unsafe.Add(a,_consts[57]))
m.T0[aZ].(func(*base.Module,int32,int32,int32))(m,aY,v,0)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
goto E
C:v=9833232
goto c
D:v=9605060
goto c
F: *_i32(a,uint32(d))=X
m.T0[W].(func(*base.Module,int32,int32,int32))(m,V,9604756,d)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
goto G
H:b= *(*int32)(unsafe.Add(a,_consts[60]))
if base.B2i32(aQ!=b)&base.B2i32(b!=aP)!=0{goto g
}
w=0
a3=m.G0
c=a3-400
m.G0=c
if b==w{goto b
}
Y=c- -64
a4=8224
*_u16(a,uint32(Y))=uint16(a4)
a5=0
*_u16(a,uint32(c+66))=uint16(a5)
a6=Fn37943(m,Y,b)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if f==0{goto I
}
ba= *_i32(a,uint32(f))
switch ba{case 0:goto J
case 1:goto K
case 2:goto L
case 3:goto M
case 4:goto N
default:case 8:goto O
case 9:goto P
}
b:m.G0=c+400
goto g
I:a8=Fn37951(m,9825313,23,1,b)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
goto b
O:cy=Fn37951(m,9766953,23,1,b)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
goto b
N:ci=Fn37951(m,9614848,21,1,b)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
aj= *_i32(a,uint32(f)+24)
ck=m.G0
q=ck-16
m.G0=q
cl= *(*int32)(unsafe.Add(a,_consts[59]))
if b!=0{goto Q
}
g=cl
R:if aj!=0{goto S
}
cu=Fn37951(m,9542285,6,1,g)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
h:m.G0=q+16
cw=Fn37942(m,10,b)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
goto b
M:h= *_f64(a,uint32(f)+16)
if base.F64_gt(h,float64(0))!=0{goto T
}
ah= -1
U:if base.F64_eq(base.F64_abs(h),math.Float64frombits(uint64(0x7ff0000000000000)))!=0{goto V
}
ai=0
W:switch ai+1{case 0:goto X
default:case 2:goto Y
}
if base.F64_ne(h,h)!=0{goto Z
}
if base.F64_eq(h,float64(0))!=0{goto aa
}
*_f64(a,uint32(c)+48)=h
cg=Fn37939(m,b,9757035,c+48)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
goto b
L:b1=Fn37951(m,9614825,22,1,b)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
b3= *_i32(a,uint32(f)+8)
if b3!=0{goto ab
}
b6=Fn37951(m,9759865,6,1,b)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
goto b
P:bG=Fn37951(m,9792969,31,1,b)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
p= *_i32(a,uint32(f)+4)
bI=8224
*_u16(a,uint32(c+176))=uint16(bI)
ad=0
*_u16(a,uint32(c+178))=uint16(ad)
if p==ad{goto i
}
bJ= *_i32(a,uint32(p))
if bJ==0{goto i
}
bK= *_i32(a,uint32(p)+8)
bL= *_i32(a,uint32(bK))
if bL!=0{goto ac
}
i:bM=Fn37943(m,c+176,b)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
bO=Fn37951(m,9833865,21,1,b)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
goto b
K:bd=Fn37951(m,9792945,23,1,b)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
k= *_i32(a,uint32(f)+4)
bf=8224
*_u16(a,uint32(c+176))=uint16(bf)
Z=0
*_u16(a,uint32(c+178))=uint16(Z)
if k==Z{goto ad
}
bk= *_i32(a,uint32(k))
*_i32(a,uint32(c)+16)=bk
bl=Fn37939(m,b,9792105,c+16)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
bn= *_i32(a,uint32(k))
if bn<=0{goto b
}
x=0
aa=w
ae:bo=Fn37943(m,c+176,b)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
y=aa+1
*_i32(a,uint32(c))=y
bq=Fn37939(m,b,9106399,c)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
bs= *_i32(a,uint32(k)+8)
o= *_i32(a,uint32(bs+x))
*_i32(a,uint32(c+288))=538976288
ab=0
*_u16(a,uint32(c+292))=uint16(ab)
if o==ab{goto af
}
bx= *_i32(a,uint32(o)+4)
switch bx-2{case 0:goto ag
default:case 7,11:goto ah
}
Fn16126(m,b,o)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
d:bF= *_i32(a,uint32(k))
if y<bF{x=x+4
aa=y
goto ae
}
goto b
J:bb=Fn37951(m,9764457,24,1,b)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
goto b
ad:bg=Fn37943(m,c+176,b)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
bi=Fn37951(m,9833846,18,1,b)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
goto b
af:bt=Fn37943(m,c+288,b)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
bv=Fn37951(m,9833887,15,1,b)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
goto d
ag:bC=m.G0
e=bC-144
m.G0=e
if b!=0{goto ai
}
aj:m.G0=e+144
goto d
ah:by=Fn37943(m,c+288,b)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
bA=Fn37951(m,9793840,3,1,b)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
goto d
ai:ac=0
*_i32(a,uint32(e)+132)=ac
C=0
*_i64(a,uint32(e)+124)=C
*_i64(a,uint32(e)+136)=C
*_i64(a,uint32(e)+116)=C
base.MemoryFill(m,e+8,int32(32),int32(100))
*_i32(a,uint32(e)+112)=2
*_i32(a,uint32(e)+4)=b
*_u8(a,uint32(e)+108)=uint8(ac)
Fn16121(m,e+4,o)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
goto aj
ac:bQ=Fn37943(m,c+176,b)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
*_i32(a,uint32(c)+32)=2
bS=Fn37939(m,b,9106399,c+32)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
bU= *_i32(a,uint32(p)+8)
bV= *_i32(a,uint32(bU))
ae= *_i32(a,uint32(bV)+12)
*_i32(a,uint32(c+288))=538976288
af=0
*_u16(a,uint32(c+292))=uint16(af)
if ae==af{goto ak
}
z=ae
al:ag= *_i32(a,uint32(z)+24)
Fn16126(m,b,z)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
if ag!=0{z=ag
goto al
}
goto b
ak:bW=Fn37943(m,c+288,b)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
bY=Fn37951(m,9833887,15,1,b)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
goto b
ab:b4=Fn37951(m,9757712,5,1,b)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
goto b
X:ca=Fn37951(m,9722087,31,1,b)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
goto b
Y:b8=Fn37951(m,9722119,30,1,b)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
goto b
T:ah=1
goto U
V:ai=ah
goto W
Z:cc=Fn37951(m,9774986,25,1,b)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
goto b
aa:ce=Fn37951(m,9793803,23,1,b)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
goto b
Q:g=b
goto R
S:A=w
am:l=int32(*_u8(a,uint32(A+aj)))
if l==32{goto j
}
if l==0{goto h
}
B=base.I32_extend8_s(l)
if uint32((B-9)&255)<2{goto j
}
if B!=13{goto an
}
j:cm=Fn37942(m,32,g)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
e:ak=A+1
if ak!=40{A=ak
goto am
}
cs=Fn37951(m,9490605,3,1,g)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
goto h
an:if B<0{goto ao
}
cq=Fn37942(m,l,g)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
goto e
ao: *_i32(a,uint32(q))=l
co=Fn37939(m,g,9176603,q)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
goto e
goto e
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
