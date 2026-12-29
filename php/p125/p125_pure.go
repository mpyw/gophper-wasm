//go:build !arm64 && !amd64

package p125
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p124"
"unsafe"
)
func Fn611(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,az,aA,aB,aC,I,aD,J,K,w,L,aE,N,aF,aG,O int32
var x,P,aH,Q,aI,aJ,aK,F,aL,aM,R,aN,aO,aP,S,y int32
var T,aQ,U,aR,aS,V,aT,aU,W,aV,X,aW,aX,G,aY,aZ int32
var H,a0,a1,c,a2,Y,a3,z,f,a4,Z,a5,a6,a7,a8,g int32
var a9,aa,ba,bb,bc,bd,h,be,A,i,bf,ab,bg,bh,bi,bj int32
var j,bk,ac,bl,bm,bn,bo,u,bp,B,k,bq,ad,br,bs,bt int32
var bu,l,bv,ae,bw,bx,by,af,bz,bA,d,bB,ag,bC,C,n int32
var bD,ah,bE,bF,bG,bH,o,bI,ai,bJ,bK,bL,bM,v,bN,D int32
var p,bO,aj,bP,bQ,bR,bS,q,bT,ak,bU,bV,bW,al,bX,bY int32
var am,bZ,e,b0,an,b1,E,r,b2,ao,b3,b4,b5,b6,s,b7 int32
var ap,b8,b9,ca,aq,cb,cc,t,ar,cd,as,ce,cf,cg int32
var at,au,av,aw,ax,ay int64
_,_=aB,aN
b= *_i32(a,uint32(l0)+4)
if l1==0{goto r
}
az= *_i32(a,uint32(b)+64)
if az!=0{goto w
}
x:I= *_i32(a,uint32(b)+32)
if I!=0{goto y
}
z:J= *_i32(a,uint32(b)+36)
if J!=0{goto A
}
B:F= *_i32(a,uint32(b)+88)
if F==0{goto s
}
aL=int32(*_u8(a,uint32(l0)+80))
if aL&1!=0{goto C
}
Fn11415(m,F)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
s:R= *_i32(a,uint32(b))
if R== -1{goto r
}
aN=Fn14042(m,R)
a=m.M
*_i32(a,uint32(b))= -1
r:aO= *_i32(a,uint32(b)+80)
if aO!=0{goto D
}
E:G= *_i32(a,uint32(b)+128)
if G==0{goto t
}
aY=int32(*_u8(a,uint32(l0)+80))
if aY&1!=0{goto F
}
Fn11415(m,G)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
t:H= *_i32(a,uint32(b)+76)
if H==0{goto u
}
a0=int32(*_u8(a,uint32(l0)+80))
if a0&1!=0{goto G
}
Fn11415(m,H)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
u:c= *_i32(a,uint32(b)+96)
if c==0{goto c
}
a2= *_i32(a,uint32(c))
Y=a2-1
*_i32(a,uint32(c))=Y
if Y!=0{goto c
}
a3= *_i32(a,uint32(c)+4)
if a3!=0{goto H
}
h=c
I:be= *_i32(a,uint32(h)+24)
if be!=0{goto J
}
u=h
K:bp= *_i32(a,uint32(u)+44)
if bp!=0{goto L
}
M:af= *_i32(a,uint32(b)+96)
bz=int32(*_u8(a,uint32(l0)+80))
if bz&1!=0{goto N
}
Fn11415(m,af)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
c:d= *_i32(a,uint32(b)+100)
if d==0{goto d
}
bB= *_i32(a,uint32(d))
ag=bB-1
*_i32(a,uint32(d))=ag
if ag!=0{goto d
}
bC= *_i32(a,uint32(d)+4)
if bC!=0{goto O
}
v=d
P:bN= *_i32(a,uint32(v)+24)
if bN!=0{goto Q
}
R:al= *_i32(a,uint32(b)+100)
bX=int32(*_u8(a,uint32(l0)+80))
if bX&1!=0{goto S
}
Fn11415(m,al)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
d:am= *_i32(a,uint32(b)+104)
if am!=0{goto T
}
U:e= *_i32(a,uint32(b)+112)
if e==0{goto e
}
b0= *_i32(a,uint32(e))
an=b0-1
*_i32(a,uint32(e))=an
if an!=0{goto e
}
b1= *_i32(a,uint32(e)+4)
if b1!=0{goto V
}
W:aq= *_i32(a,uint32(b)+112)
cb=int32(*_u8(a,uint32(l0)+80))
if cb&1!=0{goto X
}
Fn11415(m,aq)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
e:t= *_i32(a,uint32(b)+116)
if t==0{goto b
}
ar= *_i32(a,uint32(t)+4)
if ar&64!=0{goto b
}
cd= *_i32(a,uint32(t))
as=cd-1
*_i32(a,uint32(t))=as
if as!=0{goto b
}
if ar&128!=0{goto Y
}
Fn11415(m,t)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
b:cf=int32(*_u8(a,uint32(l0)+80))
if cf&1!=0{goto Z
}
Fn11415(m,b)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
return 0
w:aA= *_i32(a,uint32(b)+32)
aB=Fn16462(m,aA)
a=m.M
aC=m.ExcPending
if aC==0{*_i32(a,uint32(b)+64)=0
goto x
}
a:return 0
y:Fn16430(m,I)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
*_i32(a,uint32(b)+32)=0
goto z
A:K= *(*int32)(unsafe.Add(a,_consts[0]))
if K<0{goto aa
}
N=K
ab:aF=Fn18785(m,J+152,N)
a=m.M
if aF==l0{goto ac
}
ad:aJ= *_i32(a,uint32(b)+36)
Fn16427(m,aJ)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
*_i32(a,uint32(b)+36)=0
goto B
aa:w=0
L=Fn18783(m,1,w,w,w,w)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[0]))=L
N=L
goto ab
ac:aG= *_i32(a,uint32(b)+36)
O= *(*int32)(unsafe.Add(a,_consts[0]))
if O<0{goto ae
}
Q=O
af:Fn16494(m,aG,Q,0)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto ad
ae:x=0
P=Fn18783(m,1,x,x,x,x)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[0]))=P
Q=P
goto af
C:Fn38023(m,F)
a=m.M
goto s
D:aP= *_i32(a,uint32(b)+84)
if aP!=0{goto ag
}
ah:X= *_i32(a,uint32(b)+80)
aW=int32(*_u8(a,uint32(l0)+80))
if aW&1!=0{goto ai
}
Fn11415(m,X)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
aj: *_i32(a,uint32(b)+80)=0
goto E
ag:S=0
y=S
T=S
ak:aQ= *_i32(a,uint32(b)+80)
U= *_i32(a,uint32(aQ+y+4))
if U==0{goto v
}
Fn16427(m,U)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS= *_i32(a,uint32(b)+80)
V= *_i32(a,uint32(aS+y))
aT=int32(*_u8(a,uint32(l0)+80))
if aT&1!=0{goto al
}
Fn11415(m,V)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
v:W=T+1
aV= *_i32(a,uint32(b)+84)
if uint32(W)<uint32(aV){y=y+8
T=W
goto ak
}
goto ah
al:Fn38023(m,V)
a=m.M
goto v
ai:Fn38023(m,X)
a=m.M
goto aj
F:Fn38023(m,G)
a=m.M
goto t
G:Fn38023(m,H)
a=m.M
goto u
H:z=c+4
f= *_i32(a,uint32(c)+16)
if f==0{goto f
}
a4= *_i32(a,uint32(f))
Z=a4-1
*_i32(a,uint32(f))=Z
if Z==0{goto am
}
a6= *_i32(a,uint32(f)+4)
if a6&-1008!=0{goto f
}
Fn13207(m,f)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
f:Fn11603(m,z)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
g= *_i32(a,uint32(c)+20)
if g==0{goto g
}
a9= *_i32(a,uint32(g))
aa=a9-1
*_i32(a,uint32(g))=aa
if aa==0{goto an
}
bb= *_i32(a,uint32(g)+4)
if bb&-1008!=0{goto g
}
Fn13207(m,g)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
g: *_i32(a,uint32(z)+16)=0
at=0
*_i64(a,uint32(z)+8)=at
*_i64(a,uint32(z))=at
bd= *_i32(a,uint32(b)+96)
h=bd
goto I
am:Fn13596(m,f)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
goto f
an:Fn13596(m,g)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
goto g
J:A=h+24
i= *_i32(a,uint32(h)+36)
if i==0{goto h
}
bf= *_i32(a,uint32(i))
ab=bf-1
*_i32(a,uint32(i))=ab
if ab==0{goto ao
}
bh= *_i32(a,uint32(i)+4)
if bh&-1008!=0{goto h
}
Fn13207(m,i)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
h:Fn11603(m,A)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
j= *_i32(a,uint32(h)+40)
if j==0{goto i
}
bk= *_i32(a,uint32(j))
ac=bk-1
*_i32(a,uint32(j))=ac
if ac==0{goto ap
}
bm= *_i32(a,uint32(j)+4)
if bm&-1008!=0{goto i
}
Fn13207(m,j)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
i: *_i32(a,uint32(A)+16)=0
au=0
*_i64(a,uint32(A)+8)=au
*_i64(a,uint32(A))=au
bo= *_i32(a,uint32(b)+96)
u=bo
goto K
ao:Fn13596(m,i)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
goto h
ap:Fn13596(m,j)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
goto i
L:B=u+44
k= *_i32(a,uint32(u)+56)
if k==0{goto j
}
bq= *_i32(a,uint32(k))
ad=bq-1
*_i32(a,uint32(k))=ad
if ad==0{goto aq
}
bs= *_i32(a,uint32(k)+4)
if bs&-1008!=0{goto j
}
Fn13207(m,k)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
j:Fn11603(m,B)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
l= *_i32(a,uint32(u)+60)
if l==0{goto k
}
bv= *_i32(a,uint32(l))
ae=bv-1
*_i32(a,uint32(l))=ae
if ae==0{goto ar
}
bx= *_i32(a,uint32(l)+4)
if bx&-1008!=0{goto k
}
Fn13207(m,l)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
k: *_i32(a,uint32(B)+16)=0
av=0
*_i64(a,uint32(B)+8)=av
*_i64(a,uint32(B))=av
goto M
aq:Fn13596(m,k)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
goto j
ar:Fn13596(m,l)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
goto k
N:Fn38023(m,af)
a=m.M
goto c
O:C=d+4
n= *_i32(a,uint32(d)+16)
if n==0{goto l
}
bD= *_i32(a,uint32(n))
ah=bD-1
*_i32(a,uint32(n))=ah
if ah==0{goto as
}
bF= *_i32(a,uint32(n)+4)
if bF&-1008!=0{goto l
}
Fn13207(m,n)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
l:Fn11603(m,C)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
o= *_i32(a,uint32(d)+20)
if o==0{goto m
}
bI= *_i32(a,uint32(o))
ai=bI-1
*_i32(a,uint32(o))=ai
if ai==0{goto at
}
bK= *_i32(a,uint32(o)+4)
if bK&-1008!=0{goto m
}
Fn13207(m,o)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
m: *_i32(a,uint32(C)+16)=0
aw=0
*_i64(a,uint32(C)+8)=aw
*_i64(a,uint32(C))=aw
bM= *_i32(a,uint32(b)+100)
v=bM
goto P
as:Fn13596(m,n)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
goto l
at:Fn13596(m,o)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
goto m
Q:D=v+24
p= *_i32(a,uint32(v)+36)
if p==0{goto n
}
bO= *_i32(a,uint32(p))
aj=bO-1
*_i32(a,uint32(p))=aj
if aj==0{goto au
}
bQ= *_i32(a,uint32(p)+4)
if bQ&-1008!=0{goto n
}
Fn13207(m,p)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
n:Fn11603(m,D)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
q= *_i32(a,uint32(v)+40)
if q==0{goto o
}
bT= *_i32(a,uint32(q))
ak=bT-1
*_i32(a,uint32(q))=ak
if ak==0{goto av
}
bV= *_i32(a,uint32(q)+4)
if bV&-1008!=0{goto o
}
Fn13207(m,q)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
o: *_i32(a,uint32(D)+16)=0
ax=0
*_i64(a,uint32(D)+8)=ax
*_i64(a,uint32(D))=ax
goto R
au:Fn13596(m,p)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
goto n
av:Fn13596(m,q)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
goto o
S:Fn38023(m,al)
a=m.M
goto d
T:Fn11415(m,am)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
goto U
V:E=e+4
r= *_i32(a,uint32(e)+16)
if r==0{goto p
}
b2= *_i32(a,uint32(r))
ao=b2-1
*_i32(a,uint32(r))=ao
if ao==0{goto aw
}
b4= *_i32(a,uint32(r)+4)
if b4&-1008!=0{goto p
}
Fn13207(m,r)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
p:Fn11603(m,E)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
s= *_i32(a,uint32(e)+20)
if s==0{goto q
}
b7= *_i32(a,uint32(s))
ap=b7-1
*_i32(a,uint32(s))=ap
if ap==0{goto ax
}
b9= *_i32(a,uint32(s)+4)
if b9&-1008!=0{goto q
}
Fn13207(m,s)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
q: *_i32(a,uint32(E)+16)=0
ay=0
*_i64(a,uint32(E)+8)=ay
*_i64(a,uint32(E))=ay
goto W
aw:Fn13596(m,r)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
goto p
ax:Fn13596(m,s)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
goto q
X:Fn38023(m,aq)
a=m.M
goto e
Y:Fn38023(m,t)
a=m.M
goto b
Z:Fn38023(m,b)
a=m.M
return 0
}
func Fn1896(m*base.Module,l0 int32,l1 int32){a:=m.M
var cY,eG,i,j,k,cZ,eH,c0,l,eI,n,eJ,o,p,q,c1 int32
var eK,c2,r,eL,s,c3,eM,t,u,v,c4,eN,c5,w,c6,eO int32
var x,y,z,c7,eP,c8,A,eQ,d,eR,B,C,D,c9,eS,da int32
var E,eT,F,G,eU,H,I,J,db,eV,dc,K,dd,eW,L,N int32
var O,de,eX,df,P,dg,eY,Q,R,S,dh,eZ,di,T,e0,c int32
var e1,U,V,W,dj,e2,dk,X,e3,Y,e4,Z,aa,ab,dl,e5 int32
var dm,ac,e6,ad,e7,ae,af,ag,dn,e8,do,ah,e9,ai,dp,fa int32
var aj,ak,al,dq,fb,dr,am,ds,fc,an,ao,ap,dt,fd,du,aq int32
var fe,e,ff,ar,as,at,dv,fg,dw,au,fh,av,fi,aw,ax,ay int32
var dx,fj,dy,az,fk,aA,fl,aB,aC,aD,dz,fm,dA,aE,fn,aF int32
var fo,aG,aH,aI,dB,fp,dC,aJ,fq,aK,fr,aL,aM,aN,dD,fs int32
var dE,aO,ft,aP,fu,aQ,aR,aS,dF,fv,dG,aT,fw,aU,fx,aV int32
var aW,aX,dH,fy,dI,aY,fz,aZ,fA,a0,a1,a2,dJ,fB,dK,a3 int32
var fC,a4,fD,a5,a6,a7,dL,fE,dM,a8,fF,a9,fG,ba,bb,bc int32
var dN,fH,dO,bd,fI,be,fJ,bf,bg,bh,dP,fK,dQ,bi,fL,bj int32
var fM,bk,bl,bm,dR,fN,dS,bn,fO,bo,fP,bp,bq,br,dT,fQ int32
var dU,bs,fR,bt,fS,bu,bv,bw,dV,fT,dW,bx,fU,by,fV,bz int32
var bA,bB,dX,fW,dY,bC,fX,bD,fY,bE,bF,bG,dZ,fZ,d0,bH int32
var f0,bI,f1,bJ,bK,bL,d1,f2,d2,bM,f3,bN,f4,bO,bP,bQ int32
var d3,f5,d4,bR,f6,bS,f7,bT,bU,bV,d5,f8,d6,bW,f9,bX int32
var ga,bY,bZ,b0,d7,gb,d8,b1,gc,b2,d9,gd,b3,b4,b5,ea int32
var ge,eb,b6,ec,gf,b7,b8,b9,ed,gg,ee,ca,gh,f,ef,gi int32
var cb,cc,cd,eg,gj,eh,ce,ei,gk,cf,cg,ch,ej,gl,ek,ci int32
var gm,g,gn,cj,ck,cl,el,gp,em,cm,gq,cn,gr,co,cp,cq int32
var en,gs,eo,cr,gt,cs,gu,ct,cu,cv,ep,gv,eq,cw,gw,cx int32
var gx,cy,cz,cA,er,gy,es,cB,gz,cC,et,gA,cD,cE,cF,eu int32
var gB,ev,cG,ew,gC,cH,cI,cJ,ex,gD,ey,cK,gE,h,gF,cL int32
var cM,cN,ez,gG,eA,cO,gH,cP,gI,cQ,cR,cS,eB,gJ,eC,cT int32
var gK,eD,gL,cU,cV,cW,eE,gM,eF,cX,b,gN int32
cY= *_i32(a,uint32(l1)+12)
if cY==6{goto h
}
n=cY
i:if n==14{goto j
}
s=n
k:if s!=5{d=s
goto c
}
c3=1
eM= *_i32(a,uint32(l1)+8)
t=8750708
u=eM
v=4
l:c4=int32(*_u8(a,uint32(t)))
eN=int32(*_u8(a,uint32(u)))
c5=int32(*_u8(a,uint32(eN)+uint32(_consts[1])))
if c4!=c5{goto m
}
w=1
if v!=0{t=t+w
u=u+w
v=v-w
goto l
}
m:if c4==c5{b=c3
goto a
}
c6= *_i32(a,uint32(l1)+12)
if c6!=5{d=c6
goto c
}
eO= *_i32(a,uint32(l1)+8)
x=8807887
y=eO
z=4
n:c7=int32(*_u8(a,uint32(x)))
eP=int32(*_u8(a,uint32(y)))
c8=int32(*_u8(a,uint32(eP)+uint32(_consts[1])))
if c7!=c8{goto o
}
A=1
if z!=0{x=x+A
y=y+A
z=z-A
goto n
}
o:if c7==c8{b=c3
goto a
}
eQ= *_i32(a,uint32(l1)+12)
d=eQ
c:if d==4{goto p
}
F=d
q:if F!=7{c=F
goto b
}
G=1
eU= *_i32(a,uint32(l1)+8)
H=8650594
I=eU
J=6
r:db=int32(*_u8(a,uint32(H)))
eV=int32(*_u8(a,uint32(I)))
dc=int32(*_u8(a,uint32(eV)+uint32(_consts[1])))
if db!=dc{goto s
}
K=1
if J!=0{H=H+K
I=I+K
J=J-K
goto r
}
s:if db==dc{b=G
goto a
}
dd= *_i32(a,uint32(l1)+12)
if dd!=7{c=dd
goto b
}
eW= *_i32(a,uint32(l1)+8)
L=8506380
N=eW
O=6
t:de=int32(*_u8(a,uint32(L)))
eX=int32(*_u8(a,uint32(N)))
df=int32(*_u8(a,uint32(eX)+uint32(_consts[1])))
if de!=df{goto u
}
P=1
if O!=0{L=L+P
N=N+P
O=O-P
goto t
}
u:if de==df{b=G
goto a
}
dg= *_i32(a,uint32(l1)+12)
if dg!=7{c=dg
goto b
}
eY= *_i32(a,uint32(l1)+8)
Q=9067640
R=eY
S=6
v:dh=int32(*_u8(a,uint32(Q)))
eZ=int32(*_u8(a,uint32(R)))
di=int32(*_u8(a,uint32(eZ)+uint32(_consts[1])))
if dh!=di{goto w
}
T=1
if S!=0{Q=Q+T
R=R+T
S=S-T
goto v
}
w:if dh==di{b=G
goto a
}
e0= *_i32(a,uint32(l1)+12)
c=e0
b:if c==5{goto x
}
Y=c
y:if Y==8{goto z
}
ad=Y
A:if ad==5{goto B
}
ai=ad
C:if ai!=7{e=ai
goto d
}
dp=1
fa= *_i32(a,uint32(l1)+8)
aj=8524067
ak=fa
al=6
D:dq=int32(*_u8(a,uint32(aj)))
fb=int32(*_u8(a,uint32(ak)))
dr=int32(*_u8(a,uint32(fb)+uint32(_consts[1])))
if dq!=dr{goto E
}
am=1
if al!=0{aj=aj+am
ak=ak+am
al=al-am
goto D
}
E:if dq==dr{b=dp
goto a
}
ds= *_i32(a,uint32(l1)+12)
if ds!=7{e=ds
goto d
}
fc= *_i32(a,uint32(l1)+8)
an=8914192
ao=fc
ap=6
F:dt=int32(*_u8(a,uint32(an)))
fd=int32(*_u8(a,uint32(ao)))
du=int32(*_u8(a,uint32(fd)+uint32(_consts[1])))
if dt!=du{goto G
}
aq=1
if ap!=0{an=an+aq
ao=ao+aq
ap=ap-aq
goto F
}
G:if dt==du{b=dp
goto a
}
fe= *_i32(a,uint32(l1)+12)
e=fe
d:if e==5{goto H
}
av=e
I:if av==3{goto J
}
aA=av
K:if aA==9{goto L
}
aF=aA
M:if aF==8{goto N
}
aK=aF
O:if aK==7{goto P
}
aP=aK
Q:if aP==4{goto R
}
aU=aP
S:if aU==5{goto T
}
aZ=aU
U:if aZ==8{goto V
}
a4=aZ
W:if a4==10{goto X
}
a9=a4
Y:if a9==4{goto Z
}
be=a9
aa:if be==8{goto ab
}
bj=be
ac:if bj==4{goto ad
}
bo=bj
ae:if bo==5{goto af
}
bt=bo
ag:if bt==6{goto ah
}
by=bt
ai:if by==8{goto aj
}
bD=by
ak:if bD==6{goto al
}
bI=bD
am:if bI==8{goto an
}
bN=bI
ao:if bN==7{goto ap
}
bS=bN
aq:if bS==6{goto ar
}
bX=bS
as:if bX==8{goto at
}
b2=bX
au:if b2!=3{f=b2
goto e
}
d9=1
gd= *_i32(a,uint32(l1)+8)
b3=8798766
b4=gd
b5=2
av:ea=int32(*_u8(a,uint32(b3)))
ge=int32(*_u8(a,uint32(b4)))
eb=int32(*_u8(a,uint32(ge)+uint32(_consts[1])))
if ea!=eb{goto aw
}
b6=1
if b5!=0{b3=b3+b6
b4=b4+b6
b5=b5-b6
goto av
}
aw:if ea==eb{b=d9
goto a
}
ec= *_i32(a,uint32(l1)+12)
if ec!=3{f=ec
goto e
}
gf= *_i32(a,uint32(l1)+8)
b7=8438427
b8=gf
b9=2
ax:ed=int32(*_u8(a,uint32(b7)))
gg=int32(*_u8(a,uint32(b8)))
ee=int32(*_u8(a,uint32(gg)+uint32(_consts[1])))
if ed!=ee{goto ay
}
ca=1
if b9!=0{b7=b7+ca
b8=b8+ca
b9=b9-ca
goto ax
}
ay:if ed==ee{b=d9
goto a
}
gh= *_i32(a,uint32(l1)+12)
f=gh
e:if f!=5{g=f
goto f
}
ef=1
gi= *_i32(a,uint32(l1)+8)
cb=8591349
cc=gi
cd=4
az:eg=int32(*_u8(a,uint32(cb)))
gj=int32(*_u8(a,uint32(cc)))
eh=int32(*_u8(a,uint32(gj)+uint32(_consts[1])))
if eg!=eh{goto aA
}
ce=1
if cd!=0{cb=cb+ce
cc=cc+ce
cd=cd-ce
goto az
}
aA:if eg==eh{b=ef
goto a
}
ei= *_i32(a,uint32(l1)+12)
if ei!=5{g=ei
goto f
}
gk= *_i32(a,uint32(l1)+8)
cf=8925368
cg=gk
ch=4
aB:ej=int32(*_u8(a,uint32(cf)))
gl=int32(*_u8(a,uint32(cg)))
ek=int32(*_u8(a,uint32(gl)+uint32(_consts[1])))
if ej!=ek{goto aC
}
ci=1
if ch!=0{cf=cf+ci
cg=cg+ci
ch=ch-ci
goto aB
}
aC:if ej==ek{b=ef
goto a
}
gm= *_i32(a,uint32(l1)+12)
g=gm
f:if g==9{goto aD
}
cn=g
aE:if cn==8{goto aF
}
cs=cn
aG:if cs==5{goto aH
}
cx=cs
aI:if cx==6{goto aJ
}
cC=cx
aK:if cC!=4{h=cC
goto g
}
et=1
gA= *_i32(a,uint32(l1)+8)
cD=8451051
cE=gA
cF=3
aL:eu=int32(*_u8(a,uint32(cD)))
gB=int32(*_u8(a,uint32(cE)))
ev=int32(*_u8(a,uint32(gB)+uint32(_consts[1])))
if eu!=ev{goto aM
}
cG=1
if cF!=0{cD=cD+cG
cE=cE+cG
cF=cF-cG
goto aL
}
aM:if eu==ev{b=et
goto a
}
ew= *_i32(a,uint32(l1)+12)
if ew!=4{h=ew
goto g
}
gC= *_i32(a,uint32(l1)+8)
cH=8922776
cI=gC
cJ=3
aN:ex=int32(*_u8(a,uint32(cH)))
gD=int32(*_u8(a,uint32(cI)))
ey=int32(*_u8(a,uint32(gD)+uint32(_consts[1])))
if ex!=ey{goto aO
}
cK=1
if cJ!=0{cH=cH+cK
cI=cI+cK
cJ=cJ-cK
goto aN
}
aO:if ex==ey{b=et
goto a
}
gE= *_i32(a,uint32(l1)+12)
h=gE
g:if h==6{goto aP
}
cP=h
aQ:if cP==9{goto aR
}
eD=cP
aS:if eD!=5{goto aT
}
gL= *_i32(a,uint32(l1)+8)
cU=8807671
cV=gL
cW=4
aU:eE=int32(*_u8(a,uint32(cU)))
gM=int32(*_u8(a,uint32(cV)))
eF=int32(*_u8(a,uint32(gM)+uint32(_consts[1])))
if eE!=eF{goto aV
}
cX=1
if cW!=0{cU=cU+cX
cV=cV+cX
cW=cW-cX
goto aU
}
aV:b=base.B2i32(eE==eF)
a: *_u8(a,uint32(l0)+4)=uint8(b)
gN= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l0))=gN
return
h:eG= *_i32(a,uint32(l1)+8)
i=8475589
j=eG
k=5
aW:cZ=int32(*_u8(a,uint32(i)))
eH=int32(*_u8(a,uint32(j)))
c0=int32(*_u8(a,uint32(eH)+uint32(_consts[1])))
if cZ!=c0{goto aX
}
l=1
if k!=0{i=i+l
j=j+l
k=k-l
goto aW
}
aX:if cZ!=c0{eI= *_i32(a,uint32(l1)+12)
n=eI
goto i
}
b=1
goto a
j:eJ= *_i32(a,uint32(l1)+8)
o=8506356
p=eJ
q=13
aY:c1=int32(*_u8(a,uint32(o)))
eK=int32(*_u8(a,uint32(p)))
c2=int32(*_u8(a,uint32(eK)+uint32(_consts[1])))
if c1!=c2{goto aZ
}
r=1
if q!=0{o=o+r
p=p+r
q=q-r
goto aY
}
aZ:if c1!=c2{eL= *_i32(a,uint32(l1)+12)
s=eL
goto k
}
b=1
goto a
p:eR= *_i32(a,uint32(l1)+8)
B=8573351
C=eR
D=3
a0:c9=int32(*_u8(a,uint32(B)))
eS=int32(*_u8(a,uint32(C)))
da=int32(*_u8(a,uint32(eS)+uint32(_consts[1])))
if c9!=da{goto a1
}
E=1
if D!=0{B=B+E
C=C+E
D=D-E
goto a0
}
a1:if c9!=da{eT= *_i32(a,uint32(l1)+12)
F=eT
goto q
}
b=1
goto a
x:e1= *_i32(a,uint32(l1)+8)
U=8684097
V=e1
W=4
a2:dj=int32(*_u8(a,uint32(U)))
e2=int32(*_u8(a,uint32(V)))
dk=int32(*_u8(a,uint32(e2)+uint32(_consts[1])))
if dj!=dk{goto a3
}
X=1
if W!=0{U=U+X
V=V+X
W=W-X
goto a2
}
a3:if dj!=dk{e3= *_i32(a,uint32(l1)+12)
Y=e3
goto y
}
b=1
goto a
z:e4= *_i32(a,uint32(l1)+8)
Z=8914852
aa=e4
ab=7
a4:dl=int32(*_u8(a,uint32(Z)))
e5=int32(*_u8(a,uint32(aa)))
dm=int32(*_u8(a,uint32(e5)+uint32(_consts[1])))
if dl!=dm{goto a5
}
ac=1
if ab!=0{Z=Z+ac
aa=aa+ac
ab=ab-ac
goto a4
}
a5:if dl!=dm{e6= *_i32(a,uint32(l1)+12)
ad=e6
goto A
}
b=1
goto a
B:e7= *_i32(a,uint32(l1)+8)
ae=8650829
af=e7
ag=4
a6:dn=int32(*_u8(a,uint32(ae)))
e8=int32(*_u8(a,uint32(af)))
do=int32(*_u8(a,uint32(e8)+uint32(_consts[1])))
if dn!=do{goto a7
}
ah=1
if ag!=0{ae=ae+ah
af=af+ah
ag=ag-ah
goto a6
}
a7:if dn!=do{e9= *_i32(a,uint32(l1)+12)
ai=e9
goto C
}
b=1
goto a
H:ff= *_i32(a,uint32(l1)+8)
ar=8671204
as=ff
at=4
a8:dv=int32(*_u8(a,uint32(ar)))
fg=int32(*_u8(a,uint32(as)))
dw=int32(*_u8(a,uint32(fg)+uint32(_consts[1])))
if dv!=dw{goto a9
}
au=1
if at!=0{ar=ar+au
as=as+au
at=at-au
goto a8
}
a9:if dv!=dw{fh= *_i32(a,uint32(l1)+12)
av=fh
goto I
}
b=1
goto a
J:fi= *_i32(a,uint32(l1)+8)
aw=8651901
ax=fi
ay=2
ba:dx=int32(*_u8(a,uint32(aw)))
fj=int32(*_u8(a,uint32(ax)))
dy=int32(*_u8(a,uint32(fj)+uint32(_consts[1])))
if dx!=dy{goto bb
}
az=1
if ay!=0{aw=aw+az
ax=ax+az
ay=ay-az
goto ba
}
bb:if dx!=dy{fk= *_i32(a,uint32(l1)+12)
aA=fk
goto K
}
b=1
goto a
L:fl= *_i32(a,uint32(l1)+8)
aB=8723064
aC=fl
aD=8
bc:dz=int32(*_u8(a,uint32(aB)))
fm=int32(*_u8(a,uint32(aC)))
dA=int32(*_u8(a,uint32(fm)+uint32(_consts[1])))
if dz!=dA{goto bd
}
aE=1
if aD!=0{aB=aB+aE
aC=aC+aE
aD=aD-aE
goto bc
}
bd:if dz!=dA{fn= *_i32(a,uint32(l1)+12)
aF=fn
goto M
}
b=1
goto a
N:fo= *_i32(a,uint32(l1)+8)
aG=9065878
aH=fo
aI=7
be:dB=int32(*_u8(a,uint32(aG)))
fp=int32(*_u8(a,uint32(aH)))
dC=int32(*_u8(a,uint32(fp)+uint32(_consts[1])))
if dB!=dC{goto bf
}
aJ=1
if aI!=0{aG=aG+aJ
aH=aH+aJ
aI=aI-aJ
goto be
}
bf:if dB!=dC{fq= *_i32(a,uint32(l1)+12)
aK=fq
goto O
}
b=1
goto a
P:fr= *_i32(a,uint32(l1)+8)
aL=8915009
aM=fr
aN=6
bg:dD=int32(*_u8(a,uint32(aL)))
fs=int32(*_u8(a,uint32(aM)))
dE=int32(*_u8(a,uint32(fs)+uint32(_consts[1])))
if dD!=dE{goto bh
}
aO=1
if aN!=0{aL=aL+aO
aM=aM+aO
aN=aN-aO
goto bg
}
bh:if dD!=dE{ft= *_i32(a,uint32(l1)+12)
aP=ft
goto Q
}
b=1
goto a
R:fu= *_i32(a,uint32(l1)+8)
aQ=8996006
aR=fu
aS=3
bi:dF=int32(*_u8(a,uint32(aQ)))
fv=int32(*_u8(a,uint32(aR)))
dG=int32(*_u8(a,uint32(fv)+uint32(_consts[1])))
if dF!=dG{goto bj
}
aT=1
if aS!=0{aQ=aQ+aT
aR=aR+aT
aS=aS-aT
goto bi
}
bj:if dF!=dG{fw= *_i32(a,uint32(l1)+12)
aU=fw
goto S
}
b=1
goto a
T:fx= *_i32(a,uint32(l1)+8)
aV=8933358
aW=fx
aX=4
bk:dH=int32(*_u8(a,uint32(aV)))
fy=int32(*_u8(a,uint32(aW)))
dI=int32(*_u8(a,uint32(fy)+uint32(_consts[1])))
if dH!=dI{goto bl
}
aY=1
if aX!=0{aV=aV+aY
aW=aW+aY
aX=aX-aY
goto bk
}
bl:if dH!=dI{fz= *_i32(a,uint32(l1)+12)
aZ=fz
goto U
}
b=1
goto a
V:fA= *_i32(a,uint32(l1)+8)
a0=8859681
a1=fA
a2=7
bm:dJ=int32(*_u8(a,uint32(a0)))
fB=int32(*_u8(a,uint32(a1)))
dK=int32(*_u8(a,uint32(fB)+uint32(_consts[1])))
if dJ!=dK{goto bn
}
a3=1
if a2!=0{a0=a0+a3
a1=a1+a3
a2=a2-a3
goto bm
}
bn:if dJ!=dK{fC= *_i32(a,uint32(l1)+12)
a4=fC
goto W
}
b=1
goto a
X:fD= *_i32(a,uint32(l1)+8)
a5=8438028
a6=fD
a7=9
bo:dL=int32(*_u8(a,uint32(a5)))
fE=int32(*_u8(a,uint32(a6)))
dM=int32(*_u8(a,uint32(fE)+uint32(_consts[1])))
if dL!=dM{goto bp
}
a8=1
if a7!=0{a5=a5+a8
a6=a6+a8
a7=a7-a8
goto bo
}
bp:if dL!=dM{fF= *_i32(a,uint32(l1)+12)
a9=fF
goto Y
}
b=1
goto a
Z:fG= *_i32(a,uint32(l1)+8)
ba=8859716
bb=fG
bc=3
bq:dN=int32(*_u8(a,uint32(ba)))
fH=int32(*_u8(a,uint32(bb)))
dO=int32(*_u8(a,uint32(fH)+uint32(_consts[1])))
if dN!=dO{goto br
}
bd=1
if bc!=0{ba=ba+bd
bb=bb+bd
bc=bc-bd
goto bq
}
br:if dN!=dO{fI= *_i32(a,uint32(l1)+12)
be=fI
goto aa
}
b=1
goto a
ab:fJ= *_i32(a,uint32(l1)+8)
bf=8963489
bg=fJ
bh=7
bs:dP=int32(*_u8(a,uint32(bf)))
fK=int32(*_u8(a,uint32(bg)))
dQ=int32(*_u8(a,uint32(fK)+uint32(_consts[1])))
if dP!=dQ{goto bt
}
bi=1
if bh!=0{bf=bf+bi
bg=bg+bi
bh=bh-bi
goto bs
}
bt:if dP!=dQ{fL= *_i32(a,uint32(l1)+12)
bj=fL
goto ac
}
b=1
goto a
ad:fM= *_i32(a,uint32(l1)+8)
bk=8808059
bl=fM
bm=3
bu:dR=int32(*_u8(a,uint32(bk)))
fN=int32(*_u8(a,uint32(bl)))
dS=int32(*_u8(a,uint32(fN)+uint32(_consts[1])))
if dR!=dS{goto bv
}
bn=1
if bm!=0{bk=bk+bn
bl=bl+bn
bm=bm-bn
goto bu
}
bv:if dR!=dS{fO= *_i32(a,uint32(l1)+12)
bo=fO
goto ae
}
b=1
goto a
af:fP= *_i32(a,uint32(l1)+8)
bp=9152919
bq=fP
br=4
bw:dT=int32(*_u8(a,uint32(bp)))
fQ=int32(*_u8(a,uint32(bq)))
dU=int32(*_u8(a,uint32(fQ)+uint32(_consts[1])))
if dT!=dU{goto bx
}
bs=1
if br!=0{bp=bp+bs
bq=bq+bs
br=br-bs
goto bw
}
bx:if dT!=dU{fR= *_i32(a,uint32(l1)+12)
bt=fR
goto ag
}
b=1
goto a
ah:fS= *_i32(a,uint32(l1)+8)
bu=9001613
bv=fS
bw=5
by:dV=int32(*_u8(a,uint32(bu)))
fT=int32(*_u8(a,uint32(bv)))
dW=int32(*_u8(a,uint32(fT)+uint32(_consts[1])))
if dV!=dW{goto bz
}
bx=1
if bw!=0{bu=bu+bx
bv=bv+bx
bw=bw-bx
goto by
}
bz:if dV!=dW{fU= *_i32(a,uint32(l1)+12)
by=fU
goto ai
}
b=1
goto a
aj:fV= *_i32(a,uint32(l1)+8)
bz=8941983
bA=fV
bB=7
bA:dX=int32(*_u8(a,uint32(bz)))
fW=int32(*_u8(a,uint32(bA)))
dY=int32(*_u8(a,uint32(fW)+uint32(_consts[1])))
if dX!=dY{goto bB
}
bC=1
if bB!=0{bz=bz+bC
bA=bA+bC
bB=bB-bC
goto bA
}
bB:if dX!=dY{fX= *_i32(a,uint32(l1)+12)
bD=fX
goto ak
}
b=1
goto a
al:fY= *_i32(a,uint32(l1)+8)
bE=8867698
bF=fY
bG=5
bC:dZ=int32(*_u8(a,uint32(bE)))
fZ=int32(*_u8(a,uint32(bF)))
d0=int32(*_u8(a,uint32(fZ)+uint32(_consts[1])))
if dZ!=d0{goto bD
}
bH=1
if bG!=0{bE=bE+bH
bF=bF+bH
bG=bG-bH
goto bC
}
bD:if dZ!=d0{f0= *_i32(a,uint32(l1)+12)
bI=f0
goto am
}
b=1
goto a
an:f1= *_i32(a,uint32(l1)+8)
bJ=8869410
bK=f1
bL=7
bE:d1=int32(*_u8(a,uint32(bJ)))
f2=int32(*_u8(a,uint32(bK)))
d2=int32(*_u8(a,uint32(f2)+uint32(_consts[1])))
if d1!=d2{goto bF
}
bM=1
if bL!=0{bJ=bJ+bM
bK=bK+bM
bL=bL-bM
goto bE
}
bF:if d1!=d2{f3= *_i32(a,uint32(l1)+12)
bN=f3
goto ao
}
b=1
goto a
ap:f4= *_i32(a,uint32(l1)+8)
bO=8986674
bP=f4
bQ=6
bG:d3=int32(*_u8(a,uint32(bO)))
f5=int32(*_u8(a,uint32(bP)))
d4=int32(*_u8(a,uint32(f5)+uint32(_consts[1])))
if d3!=d4{goto bH
}
bR=1
if bQ!=0{bO=bO+bR
bP=bP+bR
bQ=bQ-bR
goto bG
}
bH:if d3!=d4{f6= *_i32(a,uint32(l1)+12)
bS=f6
goto aq
}
b=1
goto a
ar:f7= *_i32(a,uint32(l1)+8)
bT=8694338
bU=f7
bV=5
bI:d5=int32(*_u8(a,uint32(bT)))
f8=int32(*_u8(a,uint32(bU)))
d6=int32(*_u8(a,uint32(f8)+uint32(_consts[1])))
if d5!=d6{goto bJ
}
bW=1
if bV!=0{bT=bT+bW
bU=bU+bW
bV=bV-bW
goto bI
}
bJ:if d5!=d6{f9= *_i32(a,uint32(l1)+12)
bX=f9
goto as
}
b=1
goto a
at:ga= *_i32(a,uint32(l1)+8)
bY=8407486
bZ=ga
b0=7
bK:d7=int32(*_u8(a,uint32(bY)))
gb=int32(*_u8(a,uint32(bZ)))
d8=int32(*_u8(a,uint32(gb)+uint32(_consts[1])))
if d7!=d8{goto bL
}
b1=1
if b0!=0{bY=bY+b1
bZ=bZ+b1
b0=b0-b1
goto bK
}
bL:if d7!=d8{gc= *_i32(a,uint32(l1)+12)
b2=gc
goto au
}
b=1
goto a
aD:gn= *_i32(a,uint32(l1)+8)
cj=8853515
ck=gn
cl=8
bM:el=int32(*_u8(a,uint32(cj)))
gp=int32(*_u8(a,uint32(ck)))
em=int32(*_u8(a,uint32(gp)+uint32(_consts[1])))
if el!=em{goto bN
}
cm=1
if cl!=0{cj=cj+cm
ck=ck+cm
cl=cl-cm
goto bM
}
bN:if el!=em{gq= *_i32(a,uint32(l1)+12)
cn=gq
goto aE
}
b=1
goto a
aF:gr= *_i32(a,uint32(l1)+8)
co=9039432
cp=gr
cq=7
bO:en=int32(*_u8(a,uint32(co)))
gs=int32(*_u8(a,uint32(cp)))
eo=int32(*_u8(a,uint32(gs)+uint32(_consts[1])))
if en!=eo{goto bP
}
cr=1
if cq!=0{co=co+cr
cp=cp+cr
cq=cq-cr
goto bO
}
bP:if en!=eo{gt= *_i32(a,uint32(l1)+12)
cs=gt
goto aG
}
b=1
goto a
aH:gu= *_i32(a,uint32(l1)+8)
ct=8925498
cu=gu
cv=4
bQ:ep=int32(*_u8(a,uint32(ct)))
gv=int32(*_u8(a,uint32(cu)))
eq=int32(*_u8(a,uint32(gv)+uint32(_consts[1])))
if ep!=eq{goto bR
}
cw=1
if cv!=0{ct=ct+cw
cu=cu+cw
cv=cv-cw
goto bQ
}
bR:if ep!=eq{gw= *_i32(a,uint32(l1)+12)
cx=gw
goto aI
}
b=1
goto a
aJ:gx= *_i32(a,uint32(l1)+8)
cy=8514944
cz=gx
cA=5
bS:er=int32(*_u8(a,uint32(cy)))
gy=int32(*_u8(a,uint32(cz)))
es=int32(*_u8(a,uint32(gy)+uint32(_consts[1])))
if er!=es{goto bT
}
cB=1
if cA!=0{cy=cy+cB
cz=cz+cB
cA=cA-cB
goto bS
}
bT:if er!=es{gz= *_i32(a,uint32(l1)+12)
cC=gz
goto aK
}
b=1
goto a
aP:gF= *_i32(a,uint32(l1)+8)
cL=8750707
cM=gF
cN=5
bU:ez=int32(*_u8(a,uint32(cL)))
gG=int32(*_u8(a,uint32(cM)))
eA=int32(*_u8(a,uint32(gG)+uint32(_consts[1])))
if ez!=eA{goto bV
}
cO=1
if cN!=0{cL=cL+cO
cM=cM+cO
cN=cN-cO
goto bU
}
bV:if ez!=eA{gH= *_i32(a,uint32(l1)+12)
cP=gH
goto aQ
}
b=1
goto a
aR:gI= *_i32(a,uint32(l1)+8)
cQ=8914688
cR=gI
cS=8
bW:eB=int32(*_u8(a,uint32(cQ)))
gJ=int32(*_u8(a,uint32(cR)))
eC=int32(*_u8(a,uint32(gJ)+uint32(_consts[1])))
if eB!=eC{goto bX
}
cT=1
if cS!=0{cQ=cQ+cT
cR=cR+cT
cS=cS-cT
goto bW
}
bX:if eB!=eC{gK= *_i32(a,uint32(l1)+12)
eD=gK
goto aS
}
b=1
goto a
aT:b=0
goto a
}
func Fn2534(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,c,bz,ay,bA,z,bB,A,g,bC,bD,B,bE,az,bF,S int32
var T,aA,aB,aC,C,aD,D,aE,aF,U,bG,h,o,bH,bI,E int32
var bJ,aG,bK,V,W,aH,aI,aJ,F,aK,G,aL,bL,X,aM,bM int32
var aN,aO,bN,bO,bP,H,Y,bQ,bR,bS,aP,bT,bU,bV,Z,bW int32
var bX,bY,aQ,bZ,aa,b0,b1,b2,aR,b3,ab,b4,b5,b6,aS,b7 int32
var ac,b8,b9,ca,aT,cb,ad,cc,cd,ce,aU,cf,ae,cg,ch,ci int32
var aV,aW,cj,ck,aX,b,cl,d,i,j,aY,cm,I,aZ,J,af int32
var ag,a0,a1,a2,a3,a4,t,ah,ai,a5,K,aj,ak,al,a6,a7 int32
var a8,a9,ba,bb,bc,l,p,u,q,am,an,L,cn,co,cp,cq int32
var cr,cs,ct,cu,cv,cw,cx,e,cy,N,cz,cA,cB,cC,cD,cE int32
var cF,cG,cH,cI,cJ,f,ao,cK,bd,ap,cL,be,aq,cM,bf,cN int32
var bg,ar,cO,bh,cP,bi,as,O,cQ,v,bj,n,r,P,Q,w int32
var cR,cS,cT,bk,cU,bl,cV,bm,cW,bn,at,s,x,R,bo,au int32
var y,bp,av,bq,br,bs,bt,bu,bv int32
var cX,cY,cZ,c0,c1,c2,bw,c3,bx int64
var by,aw,ax float64
k=m.G0
c=k+ -64
m.G0=c
bz= *_i32(a,uint32(l0)+28)
if bz!=9{goto t
}
A=l0+48
g= *(*int32)(unsafe.Add(a,_consts[2]))
bC=int32(*_u8(a,uint32(l0)+56))
if bC==8{goto u
}
U=g
v:if U!=0{goto w
}
Fn11503(m,9,1,0,18,A)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
b:m.G0=c- -64
return
t:ay=9
Fn11502(m,ay,ay)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
z=0
Fn11503(m,1,z,z,z,z)
a=m.M
bB=m.ExcPending
if bB==0{goto b
}
a:return
j:Z=l0+96
bW=int32(*_u8(a,uint32(l0)+104))
if bW==4{goto x
}
bX=Fn11526(m,Z,k+-48,4)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
if bX!=0{goto k
}
aQ=0
Fn11503(m,9,4,aQ,aQ,Z)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
goto b
w:bU= *_i32(a,uint32(U)+4)
Fn11503(m,3,1,bU+20,0,A)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
goto b
f:Y=l0+80
bQ=int32(*_u8(a,uint32(l0)+88))
if bQ==4{goto y
}
bR=Fn11526(m,Y,k+-40,3)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
if bR!=0{goto j
}
aP=0
Fn11503(m,9,3,aP,aP,Y)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
goto b
z:bO= *_i32(a,uint32(X)+4)
Fn11503(m,3,2,bO+20,0,o)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
goto b
l:Fn11503(m,9,2,0,aO,aN)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
goto b
A:aM=l0- -64
bM=int32(*_u8(a,uint32(l0)+72))
if bM==8{H=aM
goto f
}
aN=aM
aO=18
goto l
m:o=l0- -64
bH=int32(*_u8(a,uint32(l0)+72))
if bH==8{goto B
}
X=h
C:if X!=0{goto z
}
aN=o
aO=18
goto l
u:if g==0{goto A
}
bD= *_i32(a,uint32(A))
B= *_i32(a,uint32(bD)+16)
if B==g{h=g
goto m
}
bE=int32(*_u8(a,uint32(g)+16))
if bE&1!=0{goto D
}
aC=B
E:C= *_i32(a,uint32(aC)+8)
aD=base.B2i32(C==g)
if C==g{D=aD
goto h
}
if C!=0{aC=C
goto E
}
D=aD
h:aE=D
F:aF= *(*int32)(unsafe.Add(a,_consts[2]))
if aE!=0{h=aF
goto m
}
U=aF
goto v
D:az= *_i32(a,uint32(B)+312)
if az==0{goto G
}
bF= *_i32(a,uint32(B)+328)
S=bF
T=az-1
H:aA= *_i32(a,uint32(S))
aB=base.B2i32(aA==g)
if aA==g{D=aB
goto h
}
if T!=0{S=S+4
T=T-1
goto H
}
D=aB
goto h
G:aE=0
goto F
B:if h==0{H=o
goto f
}
bI= *_i32(a,uint32(o))
E= *_i32(a,uint32(bI)+16)
if E==h{H=o
goto f
}
bJ=int32(*_u8(a,uint32(h)+16))
if bJ&1!=0{goto I
}
aJ=E
J:F= *_i32(a,uint32(aJ)+8)
aK=base.B2i32(F==h)
if F==h{G=aK
goto i
}
if F!=0{aJ=F
goto J
}
G=aK
i:aL=G
K:if aL!=0{H=o
goto f
}
bL= *(*int32)(unsafe.Add(a,_consts[2]))
X=bL
goto C
I:aG= *_i32(a,uint32(E)+312)
if aG==0{goto L
}
bK= *_i32(a,uint32(E)+328)
V=bK
W=aG-1
M:aH= *_i32(a,uint32(V))
aI=base.B2i32(aH==h)
if aH==h{G=aI
goto i
}
if W!=0{V=V+4
W=W-1
goto M
}
G=aI
goto i
L:aL=0
goto K
y:cX= *_i64(a,uint32(Y))
*_i64(a,uint32(c)+24)=cX
goto j
k:aa=l0+112
b0=int32(*_u8(a,uint32(l0)+120))
if b0==4{goto N
}
b1=Fn11526(m,aa,k+-8,5)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
if b1!=0{goto n
}
aR=0
Fn11503(m,9,5,aR,aR,aa)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
goto b
x:cY= *_i64(a,uint32(Z))
*_i64(a,uint32(c)+16)=cY
goto k
n:ab=l0+128
b4=int32(*_u8(a,uint32(l0)+136))
if b4==4{goto O
}
b5=Fn11526(m,ab,k+-16,6)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
if b5!=0{goto o
}
aS=0
Fn11503(m,9,6,aS,aS,ab)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
goto b
N:cZ= *_i64(a,uint32(aa))
*_i64(a,uint32(c)+56)=cZ
goto n
o:ac=l0+144
b8=int32(*_u8(a,uint32(l0)+152))
if b8==4{goto P
}
b9=Fn11526(m,ac,k+-24,7)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
if b9!=0{goto p
}
aT=0
Fn11503(m,9,7,aT,aT,ac)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
goto b
O:c0= *_i64(a,uint32(ab))
*_i64(a,uint32(c)+48)=c0
goto o
p:ad=l0+160
cc=int32(*_u8(a,uint32(l0)+168))
if cc==4{goto Q
}
cd=Fn11526(m,ad,k+-32,8)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
if cd!=0{goto q
}
aU=0
Fn11503(m,9,8,aU,aU,ad)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
goto b
P:c1= *_i64(a,uint32(ac))
*_i64(a,uint32(c)+40)=c1
goto p
q:ae=l0+176
cg=int32(*_u8(a,uint32(l0)+184))
if cg==4{goto R
}
ch=Fn11526(m,ae,k+-56,9)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
if ch==0{goto S
}
c3= *_i64(a,uint32(c)+8)
bx=c3
T:ck= *_i32(a,uint32(A))
aX=8
b= *_i32(a,uint32(ck-aX))
cl= *_i32(a,uint32(H))
d= *_i32(a,uint32(cl-aX))
i= *_i32(a,uint32(c)+24)
j= *_i32(a,uint32(c)+16)
aY= *_i32(a,uint32(c)+56)
cm= *_i32(a,uint32(c)+48)
I= *_i32(a,uint32(c)+32)
aZ=base.I32_wrap_i64(bx)
J= *_i32(a,uint32(c)+40)
if J<=0{goto c
}
if I<=0{goto c
}
af= *_i32(a,uint32(b)+4)
if af<=i{goto c
}
ag= *_i32(a,uint32(b)+8)
if ag<=j{goto c
}
a0=0
a1=J+i
if(base.B2i32(i<=a0)|base.B2i32(uint32(J)<=uint32(i^2147483647)))&base.B2i32(a1<=a0)!=0{goto c
}
a2=0
a3=I+j
if(base.B2i32(j<=a2)|base.B2i32(uint32(I)<=uint32(j^2147483647)))&base.B2i32(a3<=a2)!=0{goto c
}
a4=0
if a4<i{goto U
}
t=a4
V:if i<0{goto W
}
ah=J
X:if af<ah+t{goto Y
}
ai=ah
Z:if ai<=0{goto c
}
a5=0
if a5<j{goto aa
}
K=a5
ab:if j<0{goto ac
}
aj=I
ad:if ag<aj+K{goto ae
}
ak=aj
af:if ak<=0{goto c
}
al=2
a6=31
a7=i&(i>>(uint(a6)%32))
a8=2064
a9=1040
ba=16
bb=aY-a7
by=float64(100)
aw=base.F64_div(base.F64_convert_i32_s(aZ),by)
ax=base.F64_div(base.F64_convert_i32_s(100-aZ),by)
bc=cm-j&(j>>(uint(a6)%32))
l=K
p=bc
ag:u=bb
q=t
am=aY<<(uint(al)%32)-a7<<(uint(al)%32)
an=t<<(uint(al)%32)
ah:L=0
cn= *_i32(a,uint32(d)+uint32(_consts[3]))
if p<cn{e=L
goto d
}
co= *_i32(a,uint32(d)+uint32(_consts[4]))
if co<p{e=L
goto d
}
cp= *_i32(a,uint32(d)+uint32(_consts[5]))
if u<cp{e=L
goto d
}
cq= *_i32(a,uint32(d)+uint32(_consts[6]))
if cq<u{e=L
goto d
}
cr= *_i32(a,uint32(d)+uint32(_consts[7]))
if cr!=0{goto ai
}
cv= *_i32(a,uint32(d))
cw= *_i32(a,uint32(cv+p<<2))
cx=int32(*_u8(a,uint32(cw+u)))
e=cx
d:cy= *_i32(a,uint32(d)+uint32(_consts[8]))
if e!=cy{goto aj
}
ak:br=4
bs=1
bt=u+bs
if bt<ai+bb{u=bt
q=q+bs
am=am+br
an=an+br
goto ah
}
bu=1
bv=p+bu
if bv<ak+bc{l=l+bu
p=bv
goto ag
}
c: *_i32(a,uint32(l1)+8)=3
goto b
Q:c2= *_i64(a,uint32(ad))
*_i64(a,uint32(c)+32)=c2
goto q
R:bw= *_i64(a,uint32(ae))
*_i64(a,uint32(c)+8)=bw
bx=bw
goto T
S:aV=9
aW=0
Fn11503(m,aV,aV,aW,aW,ae)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
goto b
U:t=i
goto V
W:ah=a1
goto X
Y:ai=af-t
goto Z
aa:K=j
goto ab
ac:aj=a3
goto ad
ae:ak=ag-K
goto af
ai:cs= *_i32(a,uint32(d)+uint32(_consts[9]))
ct= *_i32(a,uint32(cs+p<<2))
cu= *_i32(a,uint32(ct+am))
e=cu
goto d
aj:if b!=d{goto al
}
bq=e
am:Fn2721(m,b,q,l,bq)
a=m.M
goto ak
al:N=0
cz= *_i32(a,uint32(b)+uint32(_consts[3]))
if l<cz{f=N
goto e
}
cA= *_i32(a,uint32(b)+uint32(_consts[4]))
if cA<l{f=N
goto e
}
cB= *_i32(a,uint32(b)+uint32(_consts[5]))
if q<cB{f=N
goto e
}
cC= *_i32(a,uint32(b)+uint32(_consts[6]))
if cC<q{f=N
goto e
}
cD= *_i32(a,uint32(b)+uint32(_consts[7]))
if cD!=0{goto an
}
cH= *_i32(a,uint32(b))
cI= *_i32(a,uint32(cH+l<<2))
cJ=int32(*_u8(a,uint32(cI+q)))
f=cJ
e:ao= *_i32(a,uint32(d)+uint32(_consts[7]))
if ao!=0{goto ao
}
cK= *_i32(a,uint32(d+ba+e<<2))
bd=cK
ap:ap= *_i32(a,uint32(b)+uint32(_consts[7]))
if ap!=0{goto aq
}
cL= *_i32(a,uint32(b+ba+f<<2))
be=cL
ar:aq=base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(aw,base.F64_convert_i32_s(bd)),base.F64_mul(ax,base.F64_convert_i32_s(be))))
if ao!=0{goto as
}
cM= *_i32(a,uint32(d+a9+e<<2))
bf=cM
at:if ap!=0{goto au
}
cN= *_i32(a,uint32(b+a9+f<<2))
bg=cN
av:ar=base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(aw,base.F64_convert_i32_s(bf)),base.F64_mul(ax,base.F64_convert_i32_s(bg))))
if ao!=0{goto aw
}
cO= *_i32(a,uint32(d+a8+e<<2))
bh=cO
ax:if ap!=0{goto ay
}
cP= *_i32(a,uint32(b+a8+f<<2))
bi=cP
az:as=base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(aw,base.F64_convert_i32_s(bh)),base.F64_mul(ax,base.F64_convert_i32_s(bi))))
O=0
cQ= *_i32(a,uint32(b)+uint32(_consts[7]))
if cQ==O{goto aA
}
av=ar<<8+aq<<16+as+0
r:bq=av
goto am
an:cE= *_i32(a,uint32(b)+uint32(_consts[9]))
cF= *_i32(a,uint32(cE+l<<2))
cG= *_i32(a,uint32(cF+an))
f=cG
goto e
ao:bd=int32(uint32(e)>>16)&255
goto ap
aq:be=int32(uint32(f)>>16)&255
goto ar
as:bf=int32(uint32(e)>>8)&255
goto at
au:bg=int32(uint32(f)>>8)&255
goto av
aw:bh=e&255
goto ax
ay:bi=f&255
goto az
aA:v= *_i32(a,uint32(b)+12)
if 0<v{goto aB
}
aC: *_i32(a,uint32(b)+12)=v+1
au=v
aD:y=b+au<<2
*_i32(a,uint32(y+1040))=ar
*_i32(a,uint32(y+16))=aq
*_i32(a,uint32(y+2064))=as
*_i32(a,uint32(y)+uint32(_consts[10]))=O
*_i32(a,uint32(y+3088))=0
av=au
goto r
s:av=bp
goto r
aB:bj= -1
n=b+6200
r=O
P=bj
Q=bj
w=260100
aE:cR= *_i32(a,uint32(n-3112))
if cR!=0{goto aF
}
cS= *_i32(a,uint32(b)+uint32(_consts[8]))
if r==cS{s=P
x=Q
R=w
goto g
}
cT= *_i32(a,uint32(n-5160))
bk=cT-ar
cU= *_i32(a,uint32(n-6184))
bl=cU-aq
cV= *_i32(a,uint32(n-4136))
bm=cV-as
cW= *_i32(a,uint32(n))
bn=cW-O
at=bk*bk+bl*bl+bm*bm+bn*bn
if w<=at{s=P
x=Q
R=w
goto g
}
if at!=0{s=P
x=r
R=at
goto g
}
bp=r
goto s
aG:if s!= -1{au=s
goto aD
}
if v==256{bp=x
goto s
}
goto aC
g:bo=r+1
if v!=bo{n=n+4
r=bo
P=s
Q=x
w=R
goto aE
}
goto aG
aF:s=r
x=Q
R=w
goto g
}
func Fn3497(m*base.Module,l0 int32,l1 int32){a:=m.M
var aZ,a0,a1,b,H,a2,n,I,a3,t,a4,o,ac,u,J,i int32
var v,a5,ad,a6,K,L,ae,af,ag,w,ah,x,ai,a7,a8,aj int32
var a9,ak,ba,al,bb,bc,bd,be,bf,bg,am,p,q,N,bh,bi int32
var an,bj,bk,O,bl,P,bm,bn,bo,ao,bp,Q,bq,br,bs,ap int32
var bt,aq,ar,bu,bv,bw,bx,y,by,bz,as,bA,bB,R,S,at int32
var bC,au,bD,bE,av,aw,bF,T,f,bG,ax,bH,ay,bI,bJ,bK int32
var e,bL,bM,bN,bO,U,az,bP,bQ,aA,bR,bS,bT,aB,bU,bV int32
var aC,z,c,aD,aE,aF,bW,V,A,g,bX,W,bY,h,bZ,aG int32
var X,aH,b0,s,d,aI,b1,b2,aJ,B,aK,b3,aL,aM,Y,C int32
var aN,b4,b5,b6,b7,b8,aO,b9,D,j,ca,r,cb,Z,cc,E int32
var cd,aP,aQ,ce,cf,cg,F,ch,aR,ci,cj,ck,cl,cm,cn,aS int32
var co,cp,cq,cr,cs,aa,aT,ct,k,G,l,aU,cu,cv,cw,cx int32
var cy,cz,cA,cB,cC,cD int32
var cE,cF,ab,aV,aW,cG,aX,aY int64
_,_,_=bE,bP,cf
aZ=m.G0
a0=m.G4
if aZ-a0<65536{goto y
}
a1=m.G0
b=a1-128
m.G0=b
H=0
*_i32(a,uint32(b)+120)=H
*_i32(a,uint32(b)+112)=H
*_i64(a,uint32(b)+96)=0
*_i64(a,uint32(b)+88)= -1
Fn3096(m,H)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
*_i32(a,uint32(b)+80)=0
n=int32(*_u8(a,uint32(l0)+24))
if n!=8{goto z
}
be= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+44)=b+88
*_i32(a,uint32(b)+40)=b+96
*_i32(a,uint32(b)+36)=b+116
*_i32(a,uint32(b)+32)=b+124
bf=Fn11538(m,be,8792687,b+32)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if bf== -1{goto b
}
S=l0+16
k:ab= *_i64(a,uint32(b)+88)
if ab<= -2{goto A
}
aV= *_i64(a,uint32(b)+96)
if aV<0{goto B
}
if ab== -1{goto l
}
if aV<=ab{goto l
}
bE=base.B2i32(n==8)
if n==8{goto C
}
av=4
D: *_i32(a,uint32(b))=av
if n==8{goto E
}
aw=3
F:Fn11511(m,aw,9531390,b)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
c:Fn13803(m,b+72)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
b:m.G0=b+128
return
y:base.Wasm_trap_unreachable()
for{}
a:return
d:aU= *_i32(a,uint32(b)+120)
if aU!=0{goto G
}
H:if G==0{goto I
}
if k!=0{goto J
}
m: *_i32(a,uint32(l1)+8)=2
goto c
e:N=l0- -64
bh=int32(*_u8(a,uint32(l0)+72))
if bh==6{goto K
}
an=Fn11520(m,N,2)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if an!=0{O=an
goto n
}
Fn11503(m,9,2,0,4,N)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
goto b
o:p=am
q=0
goto e
z:I= *_i32(a,uint32(l0)+28)
if uint32(I-5)<=4294967292{goto L
}
o=l0+48
ac=int32(*_u8(a,uint32(l0)+56))
if ac==8{goto M
}
aj=ac
N:if aj&255==6{goto O
}
ak=Fn11520(m,o,1)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if ak!=0{am=ak
goto o
}
al= *(*int32)(unsafe.Add(a,_consts[11]))
if al==0{goto P
}
bc= *_i32(a,uint32(al)+4)
Fn11503(m,5,1,bc+20,0,o)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
goto b
L:Fn11502(m,2,4)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
t=0
Fn11503(m,1,t,t,t,t)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
goto b
M:u=0
J= *_i32(a,uint32(o))
i= *(*int32)(unsafe.Add(a,_consts[11]))
if i==u{p=u
q=J
goto e
}
v= *_i32(a,uint32(J)+16)
if v==i{p=u
q=J
goto e
}
a5=int32(*_u8(a,uint32(i)+16))
if a5&1!=0{goto Q
}
ag=v
R:w= *_i32(a,uint32(ag)+8)
ah=base.B2i32(w==i)
if w==i{x=ah
goto h
}
if w!=0{ag=w
goto R
}
x=ah
h:ai=x
S:if ai!=0{goto T
}
a8=int32(*_u8(a,uint32(l0)+56))
aj=a8
goto N
Q:ad= *_i32(a,uint32(v)+312)
if ad==0{goto U
}
a6= *_i32(a,uint32(v)+328)
K=a6
L=ad-1
V:ae= *_i32(a,uint32(K))
af=base.B2i32(ae==i)
if ae==i{x=af
goto h
}
if L!=0{K=K+4
L=L-1
goto V
}
x=af
goto h
U:ai=0
goto S
T:a7= *_i32(a,uint32(o))
p=u
q=a7
goto e
O:a9= *_i32(a,uint32(o))
am=a9
goto o
P:Fn11503(m,9,1,0,34,o)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
goto b
n: *_i32(a,uint32(b)+124)=O+20
bl= *_i32(a,uint32(O)+16)
*_i32(a,uint32(b)+116)=bl
if I==2{goto f
}
P=l0+80
bm=int32(*_u8(a,uint32(l0)+88))
if bm==4{goto W
}
bn=Fn11526(m,P,b+96,3)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if bn!=0{goto p
}
ao=0
Fn11503(m,9,3,ao,ao,P)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
goto b
K:bi= *_i32(a,uint32(N))
O=bi
goto n
f:if p!=0{goto X
}
bA= *_i32(a,uint32(q))
*_i32(a,uint32(q))=bA+1
*_i32(a,uint32(b)+80)=776
*_i32(a,uint32(b)+72)=q
S=b+72
goto k
p:if I!=4{goto f
}
Q=l0+96
bq=int32(*_u8(a,uint32(l0)+104))
if bq==4{goto Y
}
br=Fn11526(m,Q,b+88,4)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
if br!=0{goto f
}
ap=0
Fn11503(m,9,4,ap,ap,Q)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
goto b
W:cE= *_i64(a,uint32(P))
*_i64(a,uint32(b)+96)=cE
goto p
Y:cF= *_i64(a,uint32(Q))
*_i64(a,uint32(b)+88)=cF
goto f
g:R=0
*_i32(a,uint32(b)+80)=R
k=R
G=1
l=R
goto d
Z:Fn11415(m,y)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
goto g
X:aq=b+72
ar=p+20
bu= *_i32(a,uint32(p)+16)
bv=Fn3493(m,ar,bu,0,aq)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
if bv!= -1{S=aq
goto k
}
bx= *(*int32)(unsafe.Add(a,_consts[12]))
if bx!=0{goto g
}
y=Fn3098(m,0)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
*_i32(a,uint32(b)+48)=ar
*_i32(a,uint32(b)+52)=y+20
Fn10898(m,0,2,9522016,b+48)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
as= *_i32(a,uint32(y)+4)
if as&64!=0{goto g
}
if as&128==0{goto Z
}
Fn38023(m,y)
a=m.M
goto g
A:if n==8{goto aa
}
at=4
ab:Fn11511(m,at,9425809,0)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
goto c
aa:at=3
goto ab
B:if n==8{goto ac
}
au=3
ad:Fn11511(m,au,9434711,0)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
goto c
ac:au=2
goto ad
l:T= *_i32(a,uint32(S))
f=T-16
Fn3096(m,f)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
ax=T-8
bH= *_i32(a,uint32(ax))
if bH==0{goto ae
}
bJ= *_i32(a,uint32(b)+124)
bK= *_i32(a,uint32(b)+116)
e=T-12
Fn3088(m,b+120,b+112,bJ,bK,e)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
bM= *_i32(a,uint32(e))
*(*int32)(unsafe.Add(a,_consts[13]))=bM
bN= *_i32(a,uint32(e))
if 0<bN{goto af
}
U= *_i32(a,uint32(b)+112)
aW=base.I64_extend_i32_s(U)
cG= *_i64(a,uint32(b)+96)
if cG<=aW{goto ag
}
ah: *_i32(a,uint32(b)+16)=U
az=0
bP=Fn13850(m,b+108,az,9538470,b+16)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
aA= *_i32(a,uint32(b)+108)
if aA!=0{goto ai
}
aj:k=az
G=1
l=f
goto d
C:av=3
goto D
E:aw=2
goto F
ae:ay=0
Fn13876(m,ay,8640307,ay)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
goto b
af:Fn3104(m,f,9063797)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
q:aB=2
bU=Fn11465(m,U,aB,aB)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
aC= *_i32(a,uint32(b)+112)
z=aC
c=bU
aD=aC
ak:aY= *_i64(a,uint32(b)+88)
if aY== -1{goto al
}
aE=base.I32_wrap_i64(aY)
am: *_i32(a,uint32(b)+68)=aE
aF=z<<1
if aF!=0{goto an
}
ao: *_i32(a,uint32(b)+108)=z
V= *_i32(a,uint32(ax))
A=b+108
g=aD+1
bX= *_i32(a,uint32(b)+96)
W=b+68
bY=m.G0
h=bY-80
m.G0=h
if e==0{goto i
}
bZ= *_i32(a,uint32(e))
if 0<bZ{goto i
}
if V==0{goto r
}
if c==0{goto r
}
if W!=0{goto ap
}
r: *_i32(a,uint32(e))=1
i:m.G0=h+80
F= *_i32(a,uint32(e))
if F!=15{goto aq
}
Fn11415(m,c)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
cn= *_i32(a,uint32(b)+108)
aS=2
co=Fn11465(m,cn,aS,aS)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
cq= *_i32(a,uint32(b)+108)
Fn3096(m,f)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
cs= *_i32(a,uint32(b)+112)
z=cs
c=co
aD=cq
goto ak
ag:aX= *_i64(a,uint32(b)+88)
if aX== -1{goto q
}
if aX<=aW{goto q
}
goto ah
ai:Fn3102(m,f,1,aA)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
bS= *_i32(a,uint32(b)+108)
Fn11415(m,bS)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
goto aj
ar:aT=0
ct= *_i32(a,uint32(b)+108)
*_u16(a,uint32(aa+ct<<1))=uint16(aT)
k=aa
G=aT
l=f
goto d
al:aE=z
goto am
an:bW= *_i32(a,uint32(b)+120)
base.MemoryCopy(m,c,bW,aF)
goto ao
ap:if A!=0{goto as
}
at:X=0
au:aH=X+2
b0=int32(*_u16(a,uint32(c+X)))
if b0!=0{X=aH
goto au
}
s=(aH-2)>>1
av:d=h+16
aI=0
*_u16(a,uint32(d)+4)=uint16(aI)
*_i32(a,uint32(d))=26254004
if c==aI{goto aw
}
if g<s{goto s
}
if s< -1{goto s
}
if 0<=g{goto ax
}
s:b2=1
*_u16(a,uint32(d)+4)=uint16(b2)
*_i64(a,uint32(d)+12)=0
t:b4= *_i32(a,uint32(W))
b5= *_i32(a,uint32(V))
b6= *_i32(a,uint32(b5)+16)
b7=m.T0[b6].(func(*base.Module,int32,int32,int32,int32)int32)(m,V,d,bX,b4)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
*_i32(a,uint32(W))=b7
*_i32(a,uint32(h)+12)=c
aO=h+12
b9= *_i32(a,uint32(d)+8)
D=int32(*_i16(a,uint32(d)+4))
if D<0{goto ay
}
j=D>>5
az:ca= *_i32(a,uint32(e))
if ca<=0{goto aA
}
aP=j
aB:aQ=aP
aC:ce= *_i32(a,uint32(h)+12)
*_i32(a,uint32(h)+8)=ce
if A!=0{goto aD
}
aE:cf=Fn35521(m,d)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
goto i
as:aG= *_i32(a,uint32(A))
if 0<=aG{s=aG
goto av
}
goto at
aw:b1=2
*_u16(a,uint32(d)+4)=uint16(b1)
goto t
ax:if s== -1{goto aF
}
C=s
aG:if C<=1023{goto aH
}
*_i32(a,uint32(d)+8)=C
aN=65504
aI: *_i32(a,uint32(d)+16)=c
*_u16(a,uint32(d)+4)=uint16(aN)
*_i32(a,uint32(d)+12)=g
goto t
aF:if g==0{Y=c
goto u
}
aJ=g<<1
B=c
aK=aJ
aJ:b3=int32(*_u16(a,uint32(B)))
if b3==0{Y=B
goto u
}
aL=2
aM=aK-aL
if aM!=0{B=B+aL
aK=aM
goto aJ
}
Y=c+aJ
u:C=(Y-c)>>1
goto aG
aH:aN=C<<5
goto aI
ay:j=b9
goto az
aA:if g<0{goto v
}
if D&1!=0{goto v
}
r= *_i32(a,uint32(aO))
if g==0{goto w
}
if r!=0{goto w
}
v: *_i32(a,uint32(e))=1
aQ=j
goto aC
w:if j<=0{E=r
goto j
}
if g<j{E=r
goto j
}
cb= *_i32(a,uint32(d)+16)
if D&2!=0{goto aK
}
Z=cb
aL:if Z==r{E=r
goto j
}
Fn35776(m,r,Z,j)
a=m.M
cc= *_i32(a,uint32(aO))
E=cc
j:cd=Fn35780(m,E,g,j,e)
a=m.M
aP=cd
goto aB
aK:Z=h+22
goto aL
aD: *_i32(a,uint32(A))=aQ
goto aE
x:goto ar
aq:if F== -124{goto aM
}
if F<=0{aa=c
goto x
}
*(*int32)(unsafe.Add(a,_consts[13]))=F
Fn3104(m,f,9060482)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
k=c
G=1
l=f
goto d
aM:ch= *_i32(a,uint32(b)+108)
aR=2
ci=Fn11467(m,c,ch,aR,aR)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
Fn3096(m,f)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
aa=ci
goto x
G:Fn11415(m,aU)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
goto H
I:cv= *_i32(a,uint32(b)+108)
cw=Fn3090(m,k,cv,l+4)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
Fn11415(m,k)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
cz= *_i32(a,uint32(l)+4)
*(*int32)(unsafe.Add(a,_consts[13]))=cz
cA= *_i32(a,uint32(l)+4)
if cA<=0{goto aN
}
Fn3104(m,l,9370580)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
aN: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=cw
goto c
J:Fn11415(m,k)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
goto m
goto m
}
func Fn4563(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var V,aw,j,L,ax,W,n,o,R,f,w,S,x,p,ay,y int32
var z,C,q,X,D,Y,Z,az,aa,aA,E,ab,N,ac,ad,ae int32
var r,A,af,T,F,G,s,t,c,g,u,k,O,aB,ag,ah int32
var U,ai,aj,aC,h,ak,aD,aE,b,v,al,H,am,an,aF,ao int32
var aG,I,ap,P,aq,ar,as,J,at,au,av,i,l,d,e,Q int32
var K,B int32
_=ay
V= *_i32(a,uint32(l0))
aw= *_i32(a,uint32(l1))
j=V+aw
L=l2+l3<<2-4
ax= *_i32(a,uint32(l4))
if ax!=0{goto u
}
W=0
v:n=l2
o=V
R=W
j:if R!=0{goto w
}
s=n
t=o
h:if uint32(j)<=uint32(t){K=s
B=t
goto d
}
if uint32(L)<=uint32(s){K=s
B=t
goto d
}
c=s
g=t
x:u=g+1
k=int32(*_u8(a,uint32(g)))
if k==27{goto y
}
aj=base.I32_extend8_s(k)
if 0<=aj{goto z
}
if uint32((aj+95)&255)<=62{goto A
}
if u==j{goto B
}
aC=int32(*_u8(a,uint32(g)+1))
h=g+2
ak=1
aD=int32(*_u16(a,uint32(aC<<(uint(ak)%32))+uint32(_consts[14])))
aE=int32(*_u16(a,uint32(k<<(uint(ak)%32))+uint32(_consts[15])))
b=aD+aE
if uint32(b)<=137{goto C
}
if uint32(b-10153)<=908{goto D
}
if uint32(b-1128)<=93{J=b<<1+22654304
goto f
}
if 7807<uint32(b){goto E
}
k:J=b<<1+22573120
f:at=int32(*_u16(a,uint32(J)))
if at!=0{goto F
}
au= -1
G:i=c
l=au
b: *_i32(a,uint32(i))=l
s=i+4
t=h
goto h
u:W=1
goto v
H:return(K-l2)>>2
w:if uint32(j)<=uint32(o){F=n
G=o
goto g
}
if uint32(L)<=uint32(n){F=n
G=o
goto g
}
f=n
w=o
I:S=int32(*_u8(a,uint32(w)))
if S==15{goto J
}
x= *_i32(a,uint32(l4))
p=(S-33)&255
ay=base.B2i32(89<uint32(p))
if 89<uint32(p){goto l
}
if x!=71{goto l
}
y=10528
e:z=y+S
C=z-33
if uint32(z-10186)<=184{goto K
}
if uint32(z-10562)<=171{goto L
}
if 156<uint32(z-10938){goto i
}
if uint32(z-11043)<=9{goto M
}
E=int32(*_u16(a,uint32(C<<1)+uint32(_consts[16])))
if 61440<uint32(E){goto N
}
if 57344<uint32(E){goto O
}
ab=E
P:N=ab
m:if N!=0{r=f
A=N
goto c
}
i: *_i32(a,uint32(f))= -1
*_i32(a,uint32(l4))=0
F=f+4
G=w+1
g:n=F
o=G
R=0
goto j
Q:F=T
G=w+1
goto g
J: *_i32(a,uint32(l4))=0
F=f
G=w+1
goto g
c: *_i32(a,uint32(r))=A
af=w+1
T=r+4
if base.B2i32(uint32(af)<uint32(j))&base.B2i32(uint32(T)<uint32(L))!=0{f=T
w=af
goto I
}
goto Q
N:r=f
A=E|65536
goto c
R:r=f
A=q|65536
goto c
n: *_i32(a,uint32(f))=ae
r=f+4
A=ad
goto c
o:ac=8419
if q==0{r=f
A=ac
goto c
}
ad=ac
ae=q
goto n
l:if 89<uint32(p){goto S
}
if x==69{y=10152
goto e
}
S:if 89<uint32(p){goto T
}
if x==70{y=10246
goto e
}
T:if 76<uint32(p){goto U
}
if x==79{y=10622
goto e
}
U:if 75<uint32(p){goto V
}
if x==80{y=10904
goto e
}
V:if 61<uint32(p){goto i
}
if x!=81{goto i
}
y=10998
goto e
K:q=int32(*_u16(a,uint32(C<<1)+uint32(_consts[17])))
if C==10263{goto o
}
if uint32(z-10308)<10{goto o
}
if 61440<uint32(q){goto R
}
if 57344<uint32(q){goto W
}
X=q
X:N=X
goto m
W:X=q|983040
goto X
L:D=int32(*_u16(a,uint32(C<<1)+uint32(_consts[18])))
if!(uint32(D)<=61440){r=f
A=D|65536
goto c
}
if 57344<uint32(D){goto Y
}
Y=D
Z:N=Y
goto m
Y:Y=D|983040
goto Z
M:Z=C<<1
az=int32(*_i8(a,uint32(Z)+uint32(_consts[19])))
aa=127397
aA=int32(*_i8(a,uint32(Z)+uint32(_consts[20])))
ad=az+aa
ae=aA+aa
goto n
O:ab=E|983040
goto P
aa: *_i32(a,uint32(l0))=B
*_i32(a,uint32(l1))=j-B
goto H
d:goto aa
ab:K=Q
B=d
goto d
a: *_i32(a,uint32(c))=e
Q=c+4
if uint32(j)<=uint32(d){K=Q
B=d
goto d
}
if uint32(Q)<uint32(L){c=Q
g=d
goto x
}
goto ab
y:O= -1
if u==j{goto ac
}
aB=int32(*_u8(a,uint32(g)+1))
ag=g+2
if base.B2i32(aB==36)&base.B2i32(ag!=j)==0{goto ad
}
ah=int32(*_u8(a,uint32(g)+2))
U=g+3
ai=ah-69
if 12<uint32(ai){d=U
e=O
goto a
}
if int32(1)<<(uint(ai)%32)&7175==0{d=U
e=O
goto a
}
*_i32(a,uint32(l4))=ah
n=c
o=U
R=1
goto j
ac:d=u
e=O
goto a
ad:d=ag
e=O
goto a
z: *_i32(a,uint32(c))=k
s=c+4
t=u
goto h
A: *_i32(a,uint32(c))=k+65216
s=c+4
t=u
goto h
B: *_i32(a,uint32(c))= -1
K=c+4
B=u
goto d
ae:i=c
l=I|65536
goto b
af:av= -1
if uint32(k-253)<3{goto p
}
if k==160{goto p
}
if k!=128{d=h
e=av
goto a
}
p:d=u
e=av
goto a
q:i=c
l=b+48508
goto b
ag:if 1879<uint32(b-8836){goto af
}
goto q
E:if uint32(b-8272)<=375{J=b<<1+22640544
goto f
}
if 387<uint32(b-10716){goto ag
}
J=b<<1+22636408
goto f
C:switch b-31{case 0:d=h
e=65340
goto a
case 1:goto ah
case 2:goto ai
case 3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48:goto k
case 29:goto aj
case 49:goto ak
case 50:goto al
default:}
if b!=137{goto k
}
d=h
e=65506
goto a
al:d=h
e=65505
goto a
ak:d=h
e=65504
goto a
aj:d=h
e=65293
goto a
ai:d=h
e=8741
goto a
ah:d=h
e=65374
goto a
D:if uint32(b)<=10337{goto am
}
if uint32(b-10529)<=171{goto an
}
if 156<uint32(b-10905){goto ao
}
if uint32(b-11010)<=9{goto ap
}
I=int32(*_u16(a,uint32(b<<1)+uint32(_consts[16])))
if 61440<uint32(I){goto ae
}
if 57344<uint32(I){goto aq
}
ap=I
ar:P=ap
r:if P!=0{i=c
l=P
goto b
}
ao:if 387<uint32(b-10716){goto q
}
J=b<<1+22636408
goto f
s: *_i32(a,uint32(c))=as
i=c+4
l=ar
goto b
t:aq=8419
if v==0{i=c
l=aq
goto b
}
ar=aq
as=v
goto s
am:v=int32(*_u16(a,uint32(b<<1)+uint32(_consts[17])))
if b==10263{goto t
}
if uint32(b-10275)<10{goto t
}
if 57344<uint32(v){goto as
}
al=v
at:if uint32(v)<=61440{P=al
goto r
}
i=c
l=v|65536
goto b
as:al=v|983040
goto at
an:H=int32(*_u16(a,uint32(b<<1)+uint32(_consts[18])))
if!(uint32(H)<=61440){i=c
l=H|65536
goto b
}
if 57344<uint32(H){goto au
}
am=H
av:P=am
goto r
au:am=H|983040
goto av
ap:an=b<<1
aF=int32(*_i8(a,uint32(an)+uint32(_consts[19])))
ao=127397
aG=int32(*_i8(a,uint32(an)+uint32(_consts[20])))
ar=aF+ao
as=aG+ao
goto s
aq:ap=I|983040
goto ar
F:au=at
goto G
}
func Fn5301(m*base.Module,l0 int32,l1 int32){a:=m.M
var v,a7,b,G,V,a8,w,a9,W,X,ba,Y,x,bb,bc,Z int32
var y,H,aa,ab,bd,ac,ad,be,o,p,q,r,bf,bg,k,d int32
var ae,bh,I,bi,J,af,bj,ag,ah,ai,bk,s,aj,bl,bm,ak int32
var al,bn,am,bo,bp,bq,br,l,bs,g,bt,an,ao,bu,bv,ap int32
var t,z,bw,bx,by,bz,aq,bA,ar,bB,bC,bD,K,as,at,au int32
var bE,av,h,bF,aw,ax,bG,f,ay,A,az,B,bH,bI,e,aA int32
var aB,aC,aD,bJ,u,bK,bL,c,aE,aF,bM,bN,bO,bP,aG,bQ int32
var aH,bR,bS,bT,aI,bU,bV,bW,bX,aJ,bY,bZ,b0,i,j,n int32
var aK,L,b1,N,b2,b3,b4,b5,aL,b6,b7,b8,aM,b9,O,aN int32
var aO,ca,C,aP,aQ,aR,aS,cb,cc,cd,ce,aT,aU,P,cf,aV int32
var cg,Q,ch,R,ci,cj,D,aW,aX,aY,aZ,ck,cl,cm,cn,a0 int32
var co,cp,a1,cq,a2,cr,a3,cs int32
var S,T,E,a4,F,ct,a5,cu,a6,U int64
v=0
S=0
a7=m.G0
b=a7-80
m.G0=b
G= *_i32(a,uint32(l0)+28)
if uint32(G-4)<=4294967292{goto s
}
w=l0+48
a9=int32(*_u8(a,uint32(l0)+56))
if a9!=6{goto t
}
Y= *_i32(a,uint32(w))
if Y!=0{x=Y
goto g
}
Z=0
u:y=Z+20
if G==1{goto v
}
H=l0- -64
aa=9
ab=6
bd=int32(*_u8(a,uint32(l0)+72))
if bd!=7{goto w
}
ac=3
if G!=ac{k=0
goto h
}
ad=l0+80
be=int32(*_u8(a,uint32(l0)+88))
if be==7{goto x
}
o=ac
p=ad
q=aa
r=ab
d:Fn11503(m,q,o,0,r,p)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
e:m.G0=b+80
return
y:a3=1
*_i32(a,uint32(b)+72)=a3
*_i64(a,uint32(b)+64)= -4294967295
Fn13872(m,a3,9513995,b- -64)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
z: *_i32(a,uint32(b)+56)=i
*_i32(a,uint32(b)+52)=aK
a2=1
*_i32(a,uint32(b)+48)=a2
Fn13872(m,a2,9513995,b+48)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
A:a1=1
*_i32(a,uint32(b)+40)=a1
*_i64(a,uint32(b)+32)= -4294967295
Fn13872(m,a1,9513995,b+32)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
f:Fn11511(m,2,8422077,0)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
goto e
i:Fn11415(m,a0)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto e
j:ci= *(*int32)(unsafe.Add(a,_consts[21]))
Fn14084(m,y,R,ci)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
D= *(*int32)(unsafe.Add(a,_consts[22]))
*(*int32)(unsafe.Add(a,_consts[23]))=D
aW= *(*int32)(unsafe.Add(a,_consts[24]))
if aW==0{goto B
}
aY=aW
C:if uint32(D)<=76{goto D
}
aZ=0
E:ck=int32(*_u16(a,uint32(aZ<<1)+uint32(_consts[25])))
cl= *_i32(a,uint32(aY)+20)
cm=Fn37851(m,ck+26781896,cl)
a=m.M
*_i32(a,uint32(b)+4)=cm
*_i32(a,uint32(b))=D
Fn10898(m,0,2,8634758,b)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
a0=R
goto i
v:Q=Fn11434(m)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
*_i32(a,uint32(Q)+4)=0
*_i32(a,uint32(Q))=y
R=Q
goto j
h:d= *_i32(a,uint32(H))
ae= *_i32(a,uint32(d)+24)
if ae==0{goto c
}
bh=int32(*_u8(a,uint32(d)+8))
if bh&4!=0{goto F
}
ai= *_i32(a,uint32(d)+20)
if ai==0{goto c
}
bk= *_i32(a,uint32(d)+16)
s=bk+24
aj=ai<<5
F=S
G:bl=int32(*_u8(a,uint32(s-16)))
if bl!=0{goto H
}
a5=F
I:ak=32
al=aj-ak
if al!=0{s=s+ak
aj=al
F=a5
goto G
}
c:bn= *_i32(a,uint32(d))
if uint32(bn)<2{goto J
}
am=Fn13279(m,d)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
*_i32(a,uint32(l0)+72)=775
*_i32(a,uint32(l0)+64)=am
bp=int32(*_u8(a,uint32(d)+4))
if bp&64!=0{l=am
goto k
}
bq= *_i32(a,uint32(d))
*_i32(a,uint32(d))=bq-1
br= *_i32(a,uint32(H))
l=br
k:bs= *_i32(a,uint32(l)+24)
g=Fn11465(m,bs+2,4,0)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
*_i32(a,uint32(g))=y
an=g+4
ao= *_i32(a,uint32(l)+20)
if ao!=0{goto K
}
at=an
L:au=0
*_i32(a,uint32(at))=au
if k==au{R=g
goto j
}
bE= *_i32(a,uint32(k)+24)
av=bE+1
h=Fn11465(m,av,4,0)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
aw=av<<2
if aw!=0{goto M
}
N:ax= *_i32(a,uint32(k)+20)
if ax!=0{goto O
}
aO=h
P: *_i32(a,uint32(aO))=0
Fn14084(m,y,g,h)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
C= *(*int32)(unsafe.Add(a,_consts[22]))
*(*int32)(unsafe.Add(a,_consts[23]))=C
aP= *(*int32)(unsafe.Add(a,_consts[24]))
if aP==0{goto Q
}
aR=aP
R:if uint32(C)<=76{goto S
}
aS=0
T:cb=int32(*_u16(a,uint32(aS<<1)+uint32(_consts[25])))
cc= *_i32(a,uint32(aR)+20)
cd=Fn37851(m,cb+26781896,cc)
a=m.M
*_i32(a,uint32(b)+20)=cd
*_i32(a,uint32(b)+16)=C
Fn10898(m,0,2,8634758,b+16)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
b:aT= *_i32(a,uint32(h))
if aT!=0{goto U
}
V:Fn11415(m,h)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
a0=g
goto i
x:bg= *_i32(a,uint32(ad))
k=bg
goto h
s:V=1
Fn11502(m,V,3)
a=m.M
a8=m.ExcPending
if a8==0{o=v
p=v
q=V
r=v
goto d
}
a:return
g:bb= *_i32(a,uint32(x)+16)
bc=Fn37997(m,x+20)
a=m.M
if bb==bc{Z=x
goto u
}
o=1
p=w
q=9
r=16
goto d
t:W=1
X=Fn11520(m,w,W)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if X!=0{x=X
goto g
}
o=W
p=w
q=9
r=16
goto d
w:o=2
p=H
q=aa
r=ab
goto d
F:I= *_i32(a,uint32(d)+20)
if I==ae{goto c
}
if I==0{goto c
}
bi= *_i32(a,uint32(d)+16)
J=bi+8
af=I<<4
T=S
E=S
W:bj=int32(*_u8(a,uint32(J)))
if bj!=0{goto X
}
a4=E
Y:ag=16
ah=af-ag
if ah!=0{J=J+ag
af=ah
T=T+1
E=a4
goto W
}
goto c
X:if T!=E{goto f
}
a4=E+1
goto Y
H:bm= *_i32(a,uint32(s))
if bm!=0{goto f
}
ct= *_i64(a,uint32(s-8))
if ct!=F{goto f
}
a5=F+1
goto I
J:l=d
goto k
K:bu= *_i32(a,uint32(l)+8)
bv= *_i32(a,uint32(l)+16)
ap=ao
t=bv
z=an
Z:bw=int32(*_u8(a,uint32(t+8)))
switch bw{case 0:K=z
goto l
default:case 6:goto m
}
bx=Fn13648(m,t)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
if bx!=0{goto m
}
Fn11415(m,g)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
goto e
aa:at=K
goto L
l:as=ap-1
if as!=0{ap=as
t=t+(32-bu<<2&16)
z=K
goto Z
}
goto aa
m:aq= *_i32(a,uint32(t))
bA= *_i32(a,uint32(aq)+16)
ar=aq+20
bB=Fn37997(m,ar)
a=m.M
if bA==bB{*_i32(a,uint32(z))=ar
K=z+4
goto l
}
Fn11511(m,2,8582348,0)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
Fn11415(m,g)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
goto e
M:base.MemoryFill(m,h,int32(0),aw)
goto N
O:bG= *_i32(a,uint32(k)+16)
f=bG
ay=0
A=h
az=ax
B=v
ab:bH=int32(*_u8(a,uint32(k)+8))
if bH&4!=0{goto ac
}
bI= *_i32(a,uint32(f)+24)
cu= *_i64(a,uint32(f)+16)
e=bI
a6=cu
aA=B
aB=f+32
ad:aC=int32(*_u8(a,uint32(f)+8))
if aC!=6{goto ae
}
u= *_i32(a,uint32(f))
bK=int32(*_u8(a,uint32(u)+4))
if bK&64!=0{c=u
goto n
}
bL= *_i32(a,uint32(u))
*_i32(a,uint32(u))=bL+1
c=u
n:aE= *_i32(a,uint32(c)+16)
aF=c+20
bM=Fn37997(m,aF)
a=m.M
if aE!=bM{goto af
}
if e==0{goto ag
}
aI= *_i32(a,uint32(e)+16)
bU=Fn37997(m,e+20)
a=m.M
if aI!=bU{goto ah
}
bZ=int32(*_u8(a,uint32(e)+4))
if bZ&64==0{goto ai
}
aj:i=aE
j=aI
n=e
ak:if j== -1{goto A
}
aK=j+1
U=base.I64_extend_i32_u(aK)+base.I64_extend_i32_u(i)
if 4294967296<=uint64(U){goto z
}
if U==4294967295{goto y
}
L=Fn11462(m,base.I32_wrap_i64(U)+1)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
if j==0{goto o
}
if j==0{goto o
}
base.MemoryCopy(m,L,n+20,j)
o:N=j+L
b2=61
*_u8(a,uint32(N))=uint8(b2)
if i==0{goto p
}
if i==0{goto p
}
base.MemoryCopy(m,N+1,aF,i)
p:b3=0
*_u8(a,uint32(i+N+1))=uint8(b3)
*_i32(a,uint32(A))=L
b4=int32(*_u8(a,uint32(n)+4))
if b4&64!=0{goto q
}
b5= *_i32(a,uint32(n))
aL=b5-1
*_i32(a,uint32(n))=aL
if aL!=0{goto q
}
Fn11415(m,n)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
q:b7=int32(*_u8(a,uint32(c)+4))
if b7&64!=0{goto r
}
b8= *_i32(a,uint32(c))
aM=b8-1
*_i32(a,uint32(c))=aM
if aM!=0{goto r
}
Fn11415(m,c)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
r:O=A+4
al:aN=az-1
if aN!=0{f=aB
ay=e
A=O
az=aN
B=aA
goto ab
}
aO=O
goto P
ac:e=ay
a6=base.I64_extend_i32_u(B)
aA=B+1
aB=f+16
goto ad
ae:if aC==0{O=A
goto al
}
aD=Fn13649(m,f)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
if aD!=0{c=aD
goto n
}
goto b
af:Fn11511(m,3,8582437,0)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
bO=int32(*_u8(a,uint32(c)+4))
if bO&64!=0{goto b
}
bP= *_i32(a,uint32(c))
aG=bP-1
*_i32(a,uint32(c))=aG
if aG!=0{goto b
}
Fn11415(m,c)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
goto b
ag:aH=Fn13647(m,a6)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
bS= *_i32(a,uint32(c)+16)
bT= *_i32(a,uint32(aH)+16)
i=bS
j=bT
n=aH
goto ak
ah:Fn11511(m,3,8582496,0)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
bW=int32(*_u8(a,uint32(c)+4))
if bW&64!=0{goto b
}
bX= *_i32(a,uint32(c))
aJ=bX-1
*_i32(a,uint32(c))=aJ
if aJ!=0{goto b
}
Fn11415(m,c)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
goto b
ai:b0= *_i32(a,uint32(e))
*_i32(a,uint32(e))=b0+1
goto aj
Q:aQ=28255024
*(*int32)(unsafe.Add(a,_consts[24]))=aQ
aR=aQ
goto R
S:aS=C
goto T
U:aU=aT
P=h+4
am:Fn11415(m,aU)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
aV= *_i32(a,uint32(P))
if aV!=0{aU=aV
P=P+4
goto am
}
goto V
B:aX=28255024
*(*int32)(unsafe.Add(a,_consts[24]))=aX
aY=aX
goto C
D:aZ=D
goto E
}
func Fn7368(m*base.Module)int32{a:=m.M
var an,ao,j,b,B,C,u,ap,aq,ar,as,at,au,av,aw,ax int32
var ay,az,aA,aB,D,aC,aD,aE,aF,aG,f,aH,aI,aJ,E,aK int32
var aL,aM,F,aN,aO,aP,aQ,aR,aS,aT,aU,G,aV,aW,aX,aY int32
var aZ,a0,a1,a2,H,a3,a4,n,a5,a6,I,a7,a8,a9,ba,J int32
var bb,bc,bd,be,bf,bg,bh,bi,K,bj,bk,bl,bm,bn,bo,bp int32
var o,bq,br,bs,bt,bu,bv,bw,bx,by,bz,bA,bB,bC,bD,bE int32
var bF,bG,bH,bI,bJ,bK,bL,bM,bN,bO,bP,bQ,bR,d,bS,bT int32
var bU,L,bV,bW,bX,bY,N,bZ,g,b0,b1,b2,b3,b4,k,b5 int32
var b6,O,b7,h,b8,b9,ca,cb,cc,p,cd,ce,P,cf,i,Q int32
var cg,R,ch,S,T,v,U,w,x,ci,V,cj,e,ck,cl,W int32
var X,q,y,cm,Y,r,cn,co,cp,cq,cr,Z,cs,ct,z,s int32
var c int32
var cu,cv,cw,cx,aa,ab,ac,t,l,ad,ae,A,af,ag,ah,ai int64
var aj,ak,al,cy,cz,cA,cB,cC,cD,cE,am int64
_,_,_,_,_,_,_,_=aA,aT,a8,bh,bx,bK,cb,cE
an=m.G0
ao=m.G4
if an-ao<65536{goto o
}
j=m.G0
b=j+ -64
m.G0=b
*(*int32)(unsafe.Add(a,_consts[26]))=2
B=0
*_i32(a,uint32(b)+60)=B
C= *(*int32)(unsafe.Add(a,_consts[27]))
if C==B{goto p
}
aq= *(*int32)(unsafe.Add(a,_consts[28]))
ar= *(*int32)(unsafe.Add(a,_consts[29]))
as= *_i32(a,uint32(C)+4)
at=m.T0[as].(func(*base.Module,int32,int32,int32)int32)(m,27996956,aq,ar)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at== -1{goto q
}
f= *(*int32)(unsafe.Add(a,_consts[30]))
if f!=0{goto r
}
s:aL= *(*int32)(unsafe.Add(a,_consts[27]))
aM= *_i32(a,uint32(aL)+28)
F=m.T0[aM].(func(*base.Module,int32)int32)(m,27996956)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[30]))=F
if F==0{goto t
}
a0=int32(*(*uint8)(unsafe.Add(a,_consts[31])))
if a0!=0{goto j
}
c:o= -1
bq=Fn7364(m)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if bq== -1{goto u
}
Fn7369(m)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
bA= *(*int32)(unsafe.Add(a,_consts[30]))
cu= *(*int64)(unsafe.Add(a,_consts[32]))
bB= *(*int32)(unsafe.Add(a,_consts[27]))
bC= *_i32(a,uint32(bB)+12)
bD=m.T0[bC].(func(*base.Module,int32,int32,int32,int64)int32)(m,27996956,bA,j+-4,cu)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
if bD== -1{goto v
}
bR=m.G0
d=bR-48
m.G0=d
*_i64(a,uint32(d)+40)= -1
bS= *(*int32)(unsafe.Add(a,_consts[33]))
if bS==0{goto w
}
x:cv= *(*int64)(unsafe.Add(a,_consts[34]))
if cv<=0{goto e
}
bU=int32(*(*uint8)(unsafe.Add(a,_consts[35])))
if bU==0{goto y
}
z:cz= *(*int64)(unsafe.Add(a,_consts[36]))
*_i64(a,uint32(d)+8)=cz
cA= *(*int64)(unsafe.Add(a,_consts[37]))
cB=Fn5986(m,d+8,0,cA-1)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
cC= *(*int64)(unsafe.Add(a,_consts[34]))
if cC<=cB{goto e
}
cD= *(*int64)(unsafe.Add(a,_consts[32]))
b2= *(*int32)(unsafe.Add(a,_consts[27]))
b3= *_i32(a,uint32(b2)+24)
cE=m.T0[b3].(func(*base.Module,int32,int64,int32)int64)(m,27996956,cD,d+40)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
e:m.G0=d+48
k= *(*int32)(unsafe.Add(a,_consts[38]))
if k!=0{goto A
}
B:h= *_i32(a,uint32(b)+60)
if h==0{goto f
}
b8=int32(*(*uint8)(unsafe.Add(a,_consts[39])))
if b8==1{goto C
}
D:cb=Fn7370(m,h)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
p= *_i32(a,uint32(b)+60)
cd=int32(*_u8(a,uint32(p)+4))
if cd&64!=0{goto f
}
ce= *_i32(a,uint32(p))
P=ce-1
*_i32(a,uint32(p))=P
if P!=0{goto f
}
Fn11415(m,p)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
f:i= *(*int32)(unsafe.Add(a,_consts[40]))
if i!=0{goto E
}
F:S=0
T= *(*int32)(unsafe.Add(a,_consts[41]))
if T!=0{e=T
goto g
}
v=0
U= *(*int32)(unsafe.Add(a,_consts[42]))
if U==v{e=v
goto g
}
w=U
G:x= *_i32(a,uint32(w)+12)
if x!=0{goto H
}
I:V= *_i32(a,uint32(w)+32)
if V!=0{w=V
goto G
}
e=v
g:if e==0{c=S
goto b
}
ck=int32(*_u8(a,uint32(e)+4))
if ck&64==0{goto J
}
K: *(*int32)(unsafe.Add(a,_consts[40]))=e
W=0
am= *(*int64)(unsafe.Add(a,_consts[43]))
if am== -1{goto L
}
s=base.I32_wrap_i64(am)
h: *(*int32)(unsafe.Add(a,_consts[44]))=s
c=S
b:m.G0=b- -64
return c
o:base.Wasm_trap_unreachable()
for{}
p:u=0
*(*int32)(unsafe.Add(a,_consts[26]))=u
Fn10898(m,u,2,8737022,u)
a=m.M
ap=m.ExcPending
if ap==0{c= -1
goto b
}
a:return 0
q:av= *(*int32)(unsafe.Add(a,_consts[26]))
if av==2{goto M
}
N:D= -1
aC= *(*int32)(unsafe.Add(a,_consts[12]))
if aC!=0{c=D
goto b
}
aD= *(*int32)(unsafe.Add(a,_consts[27]))
aE= *_i32(a,uint32(aD))
*_i32(a,uint32(b))=aE
aF= *(*int32)(unsafe.Add(a,_consts[28]))
*_i32(a,uint32(b)+4)=aF
Fn10898(m,0,2,9540501,b)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
c=D
goto b
M:aw= *(*int32)(unsafe.Add(a,_consts[33]))
if aw==0{goto O
}
P:ay= *(*int32)(unsafe.Add(a,_consts[27]))
az= *_i32(a,uint32(ay)+8)
aA=m.T0[az].(func(*base.Module,int32)int32)(m,27996956)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
Q: *(*int32)(unsafe.Add(a,_consts[26]))=1
goto N
O:ax=int32(*(*uint8)(unsafe.Add(a,_consts[45])))
if ax&1==0{goto Q
}
goto P
j:bp=1
*(*uint8)(unsafe.Add(a,_consts[46]))=uint8(bp)
goto c
R:a1=int32(*(*uint8)(unsafe.Add(a,_consts[47])))
if a1!=1{goto c
}
a2= *(*int32)(unsafe.Add(a,_consts[27]))
H= *_i32(a,uint32(a2)+32)
if H==0{goto c
}
a3=m.T0[H].(func(*base.Module,int32,int32)int32)(m,27996956,f)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if a3!= -1{goto c
}
n= *(*int32)(unsafe.Add(a,_consts[30]))
a5=int32(*_u8(a,uint32(n)+4))
if a5&64!=0{goto k
}
a6= *_i32(a,uint32(n))
I=a6-1
*_i32(a,uint32(n))=I
if I!=0{goto k
}
Fn11415(m,n)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
k:a8=27996904
*(*int32)(unsafe.Add(a,_consts[30]))=0
a9= *(*int32)(unsafe.Add(a,_consts[27]))
ba= *_i32(a,uint32(a9)+28)
J=m.T0[ba].(func(*base.Module,int32)int32)(m,27996956)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[30]))=J
if J==0{goto S
}
bo=int32(*(*uint8)(unsafe.Add(a,_consts[31])))
if bo!=1{goto c
}
goto j
r:aH=int32(*_u8(a,uint32(f)+20))
if aH!=0{goto R
}
aI=int32(*_u8(a,uint32(f)+4))
if aI&64!=0{goto l
}
aJ= *_i32(a,uint32(f))
E=aJ-1
*_i32(a,uint32(f))=E
if E!=0{goto l
}
Fn11415(m,f)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
l: *(*int32)(unsafe.Add(a,_consts[30]))=0
goto s
t:aO= *(*int32)(unsafe.Add(a,_consts[26]))
if aO==2{goto T
}
U:G= -1
aV= *(*int32)(unsafe.Add(a,_consts[12]))
if aV!=0{c=G
goto b
}
aW= *(*int32)(unsafe.Add(a,_consts[27]))
aX= *_i32(a,uint32(aW))
*_i32(a,uint32(b)+16)=aX
aY= *(*int32)(unsafe.Add(a,_consts[28]))
*_i32(a,uint32(b)+20)=aY
Fn13876(m,0,9540645,j+-48)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
c=G
goto b
T:aP= *(*int32)(unsafe.Add(a,_consts[33]))
if aP==0{goto V
}
W:aR= *(*int32)(unsafe.Add(a,_consts[27]))
aS= *_i32(a,uint32(aR)+8)
aT=m.T0[aS].(func(*base.Module,int32)int32)(m,27996956)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
X: *(*int32)(unsafe.Add(a,_consts[26]))=1
goto U
V:aQ=int32(*(*uint8)(unsafe.Add(a,_consts[45])))
if aQ&1==0{goto X
}
goto W
S:bc= *(*int32)(unsafe.Add(a,_consts[26]))
if bc==2{goto Y
}
Z:K= -1
bj= *(*int32)(unsafe.Add(a,_consts[12]))
if bj!=0{c=K
goto b
}
bk= *(*int32)(unsafe.Add(a,_consts[27]))
bl= *_i32(a,uint32(bk))
*_i32(a,uint32(b)+48)=bl
bm= *(*int32)(unsafe.Add(a,_consts[28]))
*_i32(a,uint32(b)+52)=bm+20
Fn13876(m,0,9523060,j+-16)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
c=K
goto b
Y:bd= *(*int32)(unsafe.Add(a,_consts[33]))
if bd==0{goto aa
}
ab:bf= *(*int32)(unsafe.Add(a,_consts[27]))
bg= *_i32(a,uint32(bf)+8)
bh=m.T0[bg].(func(*base.Module,int32)int32)(m,27996956)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
ac: *(*int32)(unsafe.Add(a,_consts[26]))=1
goto Z
aa:be=int32(*(*uint8)(unsafe.Add(a,_consts[45])))
if be&1==0{goto ac
}
goto ab
u:bs= *(*int32)(unsafe.Add(a,_consts[26]))
if bs!=2{c=o
goto b
}
bt= *(*int32)(unsafe.Add(a,_consts[33]))
if bt==0{goto ad
}
ae:bv= *(*int32)(unsafe.Add(a,_consts[27]))
bw= *_i32(a,uint32(bv)+8)
bx=m.T0[bw].(func(*base.Module,int32)int32)(m,27996956)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
af: *(*int32)(unsafe.Add(a,_consts[26]))=1
c=o
goto b
ad:bu=int32(*(*uint8)(unsafe.Add(a,_consts[45])))
if bu&1==0{goto af
}
goto ae
v:bF= *(*int32)(unsafe.Add(a,_consts[26]))
if bF==2{goto ag
}
ah:bM= *(*int32)(unsafe.Add(a,_consts[12]))
if bM!=0{c=o
goto b
}
bN= *(*int32)(unsafe.Add(a,_consts[27]))
bO= *_i32(a,uint32(bN))
*_i32(a,uint32(b)+32)=bO
bP= *(*int32)(unsafe.Add(a,_consts[28]))
*_i32(a,uint32(b)+36)=bP
Fn10898(m,0,2,9540553,j+-32)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
c=o
goto b
ag:bG= *(*int32)(unsafe.Add(a,_consts[33]))
if bG==0{goto ai
}
aj:bI= *(*int32)(unsafe.Add(a,_consts[27]))
bJ= *_i32(a,uint32(bI)+8)
bK=m.T0[bJ].(func(*base.Module,int32)int32)(m,27996956)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
ak: *(*int32)(unsafe.Add(a,_consts[26]))=1
goto ah
ai:bH=int32(*(*uint8)(unsafe.Add(a,_consts[45])))
if bH&1==0{goto ak
}
goto aj
w:bT=int32(*(*uint8)(unsafe.Add(a,_consts[45])))
if bT&1==0{goto e
}
goto x
y:L=16
bV=Fn5951(m,d+L,L,0)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
if bV!= -1{goto al
}
aa=Fn5991(m,27992962)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
ab=Fn5991(m,27992962)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
*_i64(a,uint32(d)+24)=aa
*_i64(a,uint32(d)+16)=ab
ac=aa
t=ab
am:N= *(*int32)(unsafe.Add(a,_consts[48]))
bZ=m.G0
g=bZ-16
m.G0=g
l=32
ad=1132846948
ae=int64(uint64(t)>>(uint(l)%64))
A=4294967295
af=2681009733
ag=t&A
ah=af*ag
ai=int64(uint64(ah)>>(uint(l)%64))+af*ae
aj=ag*ad+ai&A
*_i64(a,uint32(g)+8)=t*2549297995355413924+ac*4865540595714422341+ad*ae+int64(uint64(ai)>>(uint(l)%64))+int64(uint64(aj)>>(uint(l)%64))
*_i64(a,uint32(g))=ah&A|aj<<(uint(l)%64)
ak= *_i64(a,uint32(g))
al=ak-6043960321096071782
*_i64(a,uint32(N))=al
cy= *_i64(a,uint32(g)+8)
*_i64(a,uint32(N)+8)=cy+base.I64_extend_i32_u(base.B2i32(uint64(al)<uint64(ak)))+5220163216168088568
m.G0=g+16
b0=1
*(*uint8)(unsafe.Add(a,_consts[35]))=uint8(b0)
goto z
al:cw= *_i64(a,uint32(d)+24)
cx= *_i64(a,uint32(d)+16)
ac=cw
t=cx
goto am
A:b5=int32(*_u8(a,uint32(k)+4))
if b5&64!=0{goto m
}
b6= *_i32(a,uint32(k))
O=b6-1
*_i32(a,uint32(k))=O
if O!=0{goto m
}
Fn11415(m,k)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
m: *(*int32)(unsafe.Add(a,_consts[38]))=0
goto B
C:b9=int32(*_u8(a,uint32(h)+4))
if b9&64==0{goto an
}
ao: *(*int32)(unsafe.Add(a,_consts[38]))=h
goto D
an:ca= *_i32(a,uint32(h))
*_i32(a,uint32(h))=ca+1
goto ao
E:Q= *_i32(a,uint32(i)+4)
if Q&64!=0{goto i
}
cg= *_i32(a,uint32(i))
R=cg-1
*_i32(a,uint32(i))=R
if R!=0{goto i
}
if Q&128!=0{goto ap
}
Fn11415(m,i)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
i: *(*int64)(unsafe.Add(a,_consts[40]))=0
goto F
ap:Fn38023(m,i)
a=m.M
goto i
aq:cj= *_i32(a,uint32(x)+104)
e=cj
goto g
H:ci=int32(*_u8(a,uint32(x)))
if ci!=1{goto aq
}
goto I
J:cl= *_i32(a,uint32(e))
*_i32(a,uint32(e))=cl+1
goto K
L:X= *(*int32)(unsafe.Add(a,_consts[42]))
if X==0{z=W
goto n
}
q=X
ar:y= *_i32(a,uint32(q)+12)
if y!=0{goto as
}
at:Y= *_i32(a,uint32(q)+32)
if Y!=0{q=Y
goto ar
}
z=W
n:s=z
goto h
au:r= *_i32(a,uint32(q))
if r==0{goto av
}
cp= *(*int32)(unsafe.Add(a,_consts[12]))
if cp==0{goto d
}
cq=int32(*_u8(a,uint32(r)+24))
if cq!=149{goto d
}
cr= *_i32(a,uint32(r)+20)
if cr!=0{goto d
}
Z= *(*int32)(unsafe.Add(a,_consts[49]))
if Z==0{goto d
}
cs= *_i32(a,uint32(Z)+20)
s=cs
goto h
as:cm=int32(*_u8(a,uint32(y)))
if cm!=1{goto au
}
goto at
av:cn= *_i32(a,uint32(y)+68)
co= *_i32(a,uint32(cn)+20)
s=co
goto h
d:ct= *_i32(a,uint32(r)+20)
z=ct
goto n
}
func Fn8605(m*base.Module,l0 int32,l1 int32){a:=m.M
var H,aY,p,j,aZ,I,a0,J,k,K,a1,T,U,a2,V,W int32
var a3,a4,a5,X,d,a6,a7,Y,a8,e,Z,a9,ba,f,v,bb int32
var bc,bd,be,aa,bf,ab,bg,z,ac,bh,bi,ad,ae,bj,af,bk int32
var bl,bm,bn,bo,bp,ag,bq,g,br,bs,A,ah,ai,bt,bu,q int32
var L,w,aj,bv,ak,bw,r,N,bx,by,bz,al,O,am,an,ao int32
var bA,B,ap,aq,bB,c,bC,bD,ar,bE,l,as,at,au,bF,n int32
var h,bG,av,bH,aw,ax,bI,x,bJ,bK,bL,bM,bN,bO,bP,ay int32
var bQ,bR,bS,bT,bU,bV,az,aA,b,C,aB,aC,aD,P,o,aE int32
var bW,bX,bY,bZ,b0,D,aF,aG,b1,b2,s,Q,aH,y,b3,aI int32
var b4,t,R,b5,b6,b7,aJ,S,aK,aL,aM,b8,E,aN,b9,aO int32
var ca,aP,i,aQ,cb,cc,F,aR,cd,aS,ce,u,cf,aT,cg,ch int32
var ci,cj,ck,aU,aV,cl int32
var aW,cm,G,cn,co,cp,cq,aX,cr int64
_,_,_=bU,ch,cj
H=0
aY=m.G0
p=aY-32
m.G0=p
j= *_i32(a,uint32(l0)+28)
aZ=int32(*_u8(a,uint32(l0)+27))
if aZ&8!=0{goto n
}
if j!=0{goto o
}
*_i32(a,uint32(l1)+8)=7
*_i32(a,uint32(l1))=23707240
c:m.G0=p+32
return
n:I=0
Fn11503(m,10,j,I,I,I)
a=m.M
a0=m.ExcPending
if a0==0{goto c
}
b:return
o:J=l0+48
k=J
K=H
aW=0
p:a1=int32(*_u8(a,uint32(k+8)))
if a1!=7{goto q
}
a7= *_i32(a,uint32(k))
cm=int64(*_u32(a,uint32(a7)+24))
G=aW+cm
Y=K+1
if j!=Y{k=k+16
K=Y
aW=G
goto p
}
if 33554432<=uint64(G){goto r
}
e= *_i32(a,uint32(J))
if j!=2{goto d
}
Z= *_i32(a,uint32(l0)+64)
a9= *_i32(a,uint32(e)+24)
if a9==0{goto s
}
ba= *_i32(a,uint32(Z)+24)
if ba!=0{goto d
}
f=e
v=J
t:bb=int32(*_u8(a,uint32(f)+8))
if bb&4!=0{goto u
}
ab= *_i32(a,uint32(f)+20)
if ab!=0{goto v
}
w:bj= *_i32(a,uint32(v)+4)
af= *_i32(a,uint32(v)+8)
*_i32(a,uint32(l1)+8)=af
*_i32(a,uint32(l1)+4)=bj
*_i32(a,uint32(l1))=f
if af&65280==0{goto c
}
bk= *_i32(a,uint32(f))
*_i32(a,uint32(f))=bk+1
goto c
q:T=int32(*_u8(a,uint32(k)+8))
if T==10{goto x
}
V=k
W=T
y:switch W&255-2{case 0:goto z
case 1:goto A
case 2:goto B
case 3:goto C
case 4:goto D
case 5:goto E
case 6:goto F
case 7:goto G
case 8,9,13,15:goto H
case 10:goto I
case 11:goto J
case 12:goto K
case 14:goto L
case 16:goto M
case 17:goto N
default:X=8793884
}
O:d=X
a: *_i32(a,uint32(p)+16)=d
Fn11510(m,K+1,8752040,p+16)
a=m.M
a6=m.ExcPending
if a6!=0{goto b
}
goto c
M:X=8787396
goto O
A:d=8879606
goto a
z:d=8905609
goto a
H:base.Wasm_trap_unreachable()
for{}
N:d=8524527
goto a
L:d=9023364
goto a
K:d=9017202
goto a
E:d=8423666
goto a
J:d=8952703
goto a
I:d=8952984
goto a
G:d=8987399
goto a
D:d=8850815
goto a
C:d=8524692
goto a
B:d=8482294
goto a
F:a3= *_i32(a,uint32(V))
a4= *_i32(a,uint32(a3)+16)
a5= *_i32(a,uint32(a4)+4)
d=a5+20
goto a
x:U= *_i32(a,uint32(k))
a2=int32(*_u8(a,uint32(U)+16))
V=U+8
W=a2
goto y
r: *_i32(a,uint32(p))=33554432
Fn13876(m,0,8445622,p)
a=m.M
a8=m.ExcPending
if a8!=0{goto b
}
goto c
d:bl=int32(*_u8(a,uint32(e)+8))
if bl&4!=0{goto P
}
c=Fn13257(m,base.I32_wrap_i64(G))
a=m.M
bC=m.ExcPending
if bC!=0{goto b
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=c
Fn13265(m,c)
a=m.M
bD=m.ExcPending
if bD!=0{goto b
}
ar= *_i32(a,uint32(e)+20)
if ar==0{b=c
C=H
goto e
}
bE= *_i32(a,uint32(e)+16)
l=bE
as=ar<<5
Q:at=int32(*_u8(a,uint32(l+8)))
if at==0{goto h
}
if at!=10{n=l
goto i
}
au= *_i32(a,uint32(l))
bF= *_i32(a,uint32(au))
if bF!=1{n=l
goto i
}
n=au+8
i:h= *_i32(a,uint32(l+24))
bG=int32(*_u8(a,uint32(n)+9))
if bG!=0{goto R
}
S:if h!=0{goto T
}
bU=Fn13302(m,c,n)
a=m.M
bV=m.ExcPending
if bV!=0{goto b
}
h:az=32
aA=as-az
if aA!=0{l=l+az
as=aA
goto Q
}
b=c
C=H
e:if j!=1{goto U
}
V:if C==0{goto c
}
cl= *_i32(a,uint32(b))
*_i32(a,uint32(b))=cl+1
goto c
s:f=Z
v=l0- -64
goto t
u:bc= *_i32(a,uint32(f)+20)
bd= *_i32(a,uint32(f)+24)
if bc!=bd{goto d
}
be= *_i32(a,uint32(v)+4)
aa= *_i32(a,uint32(v)+8)
*_i32(a,uint32(l1)+8)=aa
*_i32(a,uint32(l1)+4)=be
*_i32(a,uint32(l1))=f
if aa&65280==0{goto c
}
bf= *_i32(a,uint32(f))
*_i32(a,uint32(f))=bf+1
goto c
v:bg= *_i32(a,uint32(f)+16)
z=bg+24
ac=ab<<5
W:bh=int32(*_u8(a,uint32(z-16)))
if bh!=0{goto X
}
Y:ad=32
ae=ac-ad
if ae!=0{z=z+ad
ac=ae
goto W
}
goto w
X:bi= *_i32(a,uint32(z))
if bi==0{goto d
}
goto Y
P:bm= *_i32(a,uint32(e)+20)
bn= *_i32(a,uint32(e)+24)
if bm!=bn{goto f
}
bo=int32(*_u8(a,uint32(l0)+57))
if bo==0{goto f
}
bp=int32(*_u8(a,uint32(e)+4))
if bp&192!=0{goto f
}
ag=1
bq= *_i32(a,uint32(e))
if bq==ag{*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=e
b=e
C=ag
goto e
}
f:g=Fn13257(m,base.I32_wrap_i64(G))
a=m.M
br=m.ExcPending
if br!=0{goto b
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=g
Fn13263(m,g)
a=m.M
bs=m.ExcPending
if bs!=0{goto b
}
A= *_i32(a,uint32(g)+20)
ah= *_i32(a,uint32(e)+20)
if ah!=0{goto Z
}
B=A
ap=A
aa: *_i32(a,uint32(g)+20)=B
aq=0
*_i32(a,uint32(g)+32)=aq
*_i64(a,uint32(g)+40)=base.I64_extend_i32_u(B)
bB= *_i32(a,uint32(g)+24)
*_i32(a,uint32(g)+24)=bB+(B-ap)
b=g
C=aq
goto e
Z:ai=4
bt= *_i32(a,uint32(e)+16)
bu= *_i32(a,uint32(g)+16)
q=bt
L=A
w=bu+A<<(uint(ai)%32)
aj=ah<<(uint(ai)%32)
ab:bv=int32(*_u8(a,uint32(q+8)))
switch bv{case 0:O=L
am=w
goto ac
default:case 10:goto ad
}
r=q
j:N= *_i32(a,uint32(r))
bx=int32(*_u8(a,uint32(r)+9))
if bx!=0{goto ae
}
al=N
af:cn= *_i64(a,uint32(r)+4)
*_i64(a,uint32(w)+4)=cn
*_i32(a,uint32(w))=al
O=L+1
am=w+16
ac:an=16
ao=aj-an
if ao!=0{q=q+an
L=O
w=am
aj=ao
goto ab
}
bA= *_i32(a,uint32(g)+20)
B=O
ap=bA
goto aa
ad:ak= *_i32(a,uint32(q))
bw= *_i32(a,uint32(ak))
if bw!=1{r=q
goto j
}
r=ak+8
goto j
ae:by= *_i32(a,uint32(N))
*_i32(a,uint32(N))=by+1
bz= *_i32(a,uint32(r))
al=bz
goto af
R:av= *_i32(a,uint32(n))
bH= *_i32(a,uint32(av))
*_i32(a,uint32(av))=bH+1
goto S
T:aw= *_i32(a,uint32(c)+20)
*_i32(a,uint32(c)+20)=aw+1
co= *_i64(a,uint32(n))
ax=aw<<5
bI= *_i32(a,uint32(c)+16)
x=ax+bI
bJ= *_i32(a,uint32(n)+8)
*_i32(a,uint32(x)+8)=bJ
*_i64(a,uint32(x))=co
bK=int32(*_u8(a,uint32(h)+4))
if bK&64!=0{goto ag
}
bL= *_i32(a,uint32(c)+8)
*_i32(a,uint32(c)+8)=bL& -17
bM=int32(*_u8(a,uint32(h)+4))
if bM&64==0{goto ah
}
ai:cp= *_i64(a,uint32(h)+8)
if cp==0{bO= *_i32(a,uint32(h)+16)
cq=Fn13773(m,h+20,bO)
a=m.M
*_i64(a,uint32(h)+8)=cq
}
ag: *_i32(a,uint32(x)+24)=h
aX= *_i64(a,uint32(h)+8)
*_i64(a,uint32(x)+16)=aX
bP= *_i32(a,uint32(c)+12)
ay=(bP|base.I32_wrap_i64(aX))<<2
bQ= *_i32(a,uint32(c)+16)
bR= *_i32(a,uint32(ay+bQ))
*_i32(a,uint32(x)+12)=bR
bS= *_i32(a,uint32(c)+16)
*_i32(a,uint32(bS+ay))=ax
bT= *_i32(a,uint32(c)+24)
*_i32(a,uint32(c)+24)=bT+1
goto h
ah:bN= *_i32(a,uint32(h))
*_i32(a,uint32(h))=bN+1
goto ai
U:aB=2
if uint32(j)<=uint32(aB){goto aj
}
aC=j
ak:aD=aC-1
P=l0- -64
al:o= *_i32(a,uint32(P))
aE=0
bW=int32(*_u8(a,uint32(b)+8))
if bW&4==aE{goto k
}
bX=int32(*_u8(a,uint32(o)+8))
if bX&4==0{goto k
}
bY= *_i32(a,uint32(o)+24)
bZ= *_i32(a,uint32(b)+24)
Fn13270(m,b,bY+bZ,1)
a=m.M
b0=m.ExcPending
if b0!=0{goto b
}
D= *_i32(a,uint32(b)+20)
aF= *_i32(a,uint32(o)+20)
if aF!=0{goto am
}
E=D
aN=D
an: *_i32(a,uint32(b)+20)=E
*_i32(a,uint32(b)+32)=0
*_i64(a,uint32(b)+40)=base.I64_extend_i32_u(E)
b9= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=b9+(E-aN)
ao:aV=aD-1
if aV!=0{aD=aV
P=P+16
goto al
}
goto V
aj:aC=aB
goto ak
k:aO= *_i32(a,uint32(o)+20)
if aO!=0{goto ap
}
aq:goto ao
am:aG=4
b1= *_i32(a,uint32(o)+16)
b2= *_i32(a,uint32(b)+16)
s=b1
Q=D
aH=aF<<(uint(aG)%32)
y=b2+D<<(uint(aG)%32)
ar:b3=int32(*_u8(a,uint32(s+8)))
switch b3{case 0:S=Q
aK=y
goto as
default:t=s
case 10:goto at
}
l:R= *_i32(a,uint32(t))
b5=int32(*_u8(a,uint32(t)+9))
if b5!=0{goto au
}
aJ=R
av:cr= *_i64(a,uint32(t)+4)
*_i64(a,uint32(y)+4)=cr
*_i32(a,uint32(y))=aJ
S=Q+1
aK=y+16
as:aL=16
aM=aH-aL
if aM!=0{s=s+aL
Q=S
aH=aM
y=aK
goto ar
}
b8= *_i32(a,uint32(b)+20)
E=S
aN=b8
goto an
at:aI= *_i32(a,uint32(s))
b4= *_i32(a,uint32(aI))
if b4!=1{t=s
goto l
}
t=aI+8
goto l
au:b6= *_i32(a,uint32(R))
*_i32(a,uint32(R))=b6+1
b7= *_i32(a,uint32(t))
aJ=b7
goto av
ap:ca= *_i32(a,uint32(o)+16)
aP=aE
i=ca
aQ=aO
aw:cb=int32(*_u8(a,uint32(o)+8))
if cb&4!=0{goto ax
}
cc= *_i32(a,uint32(i)+24)
F=cc
aR=i+32
ay:cd=int32(*_u8(a,uint32(i)+8))
switch cd{case 0:goto g
default:u=i
case 10:goto az
}
m:cf=int32(*_u8(a,uint32(u)+9))
if cf!=0{goto aA
}
aB:if F!=0{goto aC
}
cj=Fn13302(m,b,u)
a=m.M
ck=m.ExcPending
if ck!=0{goto b
}
g:aU=aQ-1
if aU!=0{aP=F
i=aR
aQ=aU
goto aw
}
goto aq
ax:F=aP
aR=i+16
goto ay
az:aS= *_i32(a,uint32(i))
ce= *_i32(a,uint32(aS))
if ce!=1{u=i
goto m
}
u=aS+8
goto m
aA:aT= *_i32(a,uint32(u))
cg= *_i32(a,uint32(aT))
*_i32(a,uint32(aT))=cg+1
goto aB
aC:ch=Fn13286(m,b,F,u)
a=m.M
ci=m.ExcPending
if ci!=0{goto b
}
goto g
goto g
}
func Fn8619(m*base.Module,l0 int32,l1 int32){a:=m.M
var O,aQ,c,aR,P,aS,l,Q,aT,C,aU,R,aV,aW,aX,aY int32
var n,D,aZ,S,a0,j,a1,T,a2,o,U,a3,E,a4,a5,a6 int32
var a7,V,a8,g,r,a9,W,d,ba,bb,bc,bd,X,Y,s,be int32
var bf,t,Z,bg,h,u,aa,ab,ac,bh,bi,k,p,F,ad,ae int32
var bj,bk,af,bl,bm,ag,G,ah,ai,bn,v,aj,bo,i,w,bp int32
var ak,e,bq,br,bs,bt,al,am,x,bu,bv,y,an,bw,H,bx int32
var by,bz,bA,ao,bB,bC,z,ap,bD,f,aq,bE,ar,bF,as,bG int32
var at,bH,bI,bJ,bK,au,bL,av,bM,bN,aw,bO,ax,ay,I,bP int32
var bQ,bR,bS,az,bT,J,K,L,N,bU int32
var aA,bV,A,B,aB,q,b,bW,aC,aD,bX,bY,bZ,b0,aE,aF int64
var b1,aG,b2,b3,aH,aI,b4,b5,b6,b7,aJ,aK,b8,aL,b9,aM int64
var aN,ca,cb,aO,aP int64
O=0
aQ=m.G0
c=aQ-16
m.G0=c
aR= *_i32(a,uint32(l0)+28)
if aR!=3{goto f
}
l=l0+48
Q=9
aT=int32(*_u8(a,uint32(l0)+56))
if aT!=7{goto g
}
C=l0- -64
aU=int32(*_u8(a,uint32(l0)+72))
if aU==4{goto h
}
R=2
aV=Fn11526(m,C,c+8,R)
a=m.M
aW=m.ExcPending
if aW!=0{goto b
}
if aV==0{goto i
}
bV= *_i64(a,uint32(c)+8)
A=bV
j:if uint64(A-33554433)<18446744073642442751{goto k
}
aY= *_i32(a,uint32(l))
n= *_i32(a,uint32(aY)+24)
B=base.I64_extend_i32_u(n)
aB=A>>63
q=A^aB-aB
if q<=B{goto l
}
j=l0+80
b=q-B
a1=int32(*_u8(a,uint32(l0)+89))
if a1!=0{goto m
}
n:o=base.I32_wrap_i64(q)
U=Fn13257(m,o)
a=m.M
a3=m.ExcPending
if a3!=0{goto b
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=U
E= *_i32(a,uint32(l))
a4=int32(*_u8(a,uint32(E)+8))
if a4&4!=0{goto o
}
b9= *_i64(a,uint32(c)+8)
if 0<=b9{z=E
goto d
}
if b<=0{z=E
goto d
}
H=o-n
aM=b
p:bx= *_i32(a,uint32(l1))
by=Fn13304(m,bx,j)
a=m.M
bz=m.ExcPending
if bz!=0{goto b
}
if by== -1{goto q
}
aN=aM-1
if aN!=0{H=H-1
aM=aN
goto p
}
bC= *_i32(a,uint32(l))
z=bC
d:ap= *_i32(a,uint32(z)+20)
if ap!=0{goto r
}
s:cb= *_i64(a,uint32(c)+8)
if cb<=0{goto a
}
if b<=0{goto a
}
I=o-n
aO=b
t:bP= *_i32(a,uint32(l1))
bQ=Fn13304(m,bP,j)
a=m.M
bR=m.ExcPending
if bR!=0{goto b
}
if bQ== -1{goto u
}
aP=aO-1
if aP!=0{I=I-1
aO=aP
goto t
}
a:m.G0=c+16
return
c:Fn11503(m,L,N,0,J,K)
a=m.M
bU=m.ExcPending
if bU!=0{goto b
}
goto a
f:P=3
Fn11502(m,P,P)
a=m.M
aS=m.ExcPending
if aS==0{J=0
K=O
L=1
N=O
goto c
}
b:return
g:J=6
K=l
L=Q
N=1
goto c
h:aA= *_i64(a,uint32(C))
*_i64(a,uint32(c)+8)=aA
A=aA
goto j
i:J=0
K=C
L=Q
N=R
goto c
k:Fn11511(m,2,8870851,0)
a=m.M
aX=m.ExcPending
if aX!=0{goto b
}
goto a
l:D= *_i32(a,uint32(l0)+48)
aZ= *_i32(a,uint32(l0)+52)
S= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l1)+8)=S
*_i32(a,uint32(l1)+4)=aZ
*_i32(a,uint32(l1))=D
if S&65280==0{goto a
}
a0= *_i32(a,uint32(D))
*_i32(a,uint32(D))=a0+1
goto a
m:T= *_i32(a,uint32(j))
a2= *_i32(a,uint32(T))
*_i32(a,uint32(T))=a2+base.I32_wrap_i64(b)
goto n
o:a5=Fn13264(m,U)
a=m.M
a6=m.ExcPending
if a6!=0{goto b
}
if a5== -1{goto v
}
bW= *_i64(a,uint32(c)+8)
if bW<0{goto w
}
x:h= *_i32(a,uint32(l1))
u= *_i32(a,uint32(h)+20)
aa= *_i32(a,uint32(l))
ab= *_i32(a,uint32(aa)+20)
if ab!=0{goto y
}
v=u
aj=u
z: *_i32(a,uint32(h)+20)=v
*_i32(a,uint32(h)+32)=0
*_i64(a,uint32(h)+40)=base.I64_extend_i32_u(v)
bo= *_i32(a,uint32(h)+24)
*_i32(a,uint32(h)+24)=bo+(v-aj)
b3= *_i64(a,uint32(c)+8)
if b3<=0{goto a
}
i= *_i32(a,uint32(l1))
w= *_i32(a,uint32(i)+20)
if b<=0{goto A
}
aH=b&3
bp= *_i32(a,uint32(i)+16)
ak=bp+w<<4
if uint64(B-q)<=18446744073709551612{goto B
}
am=ak
C:x=am
aK=aH
D:b8= *_i64(a,uint32(l0)+80)
bu= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(x+8))=bu
*_i64(a,uint32(x))=b8
aL=aK-1
if aL!=0{x=x+16
aK=aL
goto D
}
E:bv= *_i32(a,uint32(i)+20)
y=w+o-n
an=bv
F: *_i32(a,uint32(i)+20)=y
*_i32(a,uint32(i)+32)=0
*_i64(a,uint32(i)+40)=base.I64_extend_i32_u(y)
bw= *_i32(a,uint32(i)+24)
*_i32(a,uint32(i)+24)=bw+(y-an)
goto a
v:a7=int32(*_u8(a,uint32(l0)+89))
if a7==0{goto a
}
V= *_i32(a,uint32(j))
a8= *_i32(a,uint32(V))
*_i32(a,uint32(V))=a8-base.I32_wrap_i64(b)
goto a
w:g= *_i32(a,uint32(l1))
r= *_i32(a,uint32(g)+20)
if b<=0{goto G
}
aC=b&3
a9= *_i32(a,uint32(g)+16)
W=a9+r<<4
if uint64(B-q)<=18446744073709551612{goto H
}
Y=W
I:s=Y
aF=aC
J:b1= *_i64(a,uint32(l0)+80)
be= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(s+8))=be
*_i64(a,uint32(s))=b1
aG=aF-1
if aG!=0{s=s+16
aF=aG
goto J
}
K:bf= *_i32(a,uint32(g)+20)
t=r+o-n
Z=bf
L: *_i32(a,uint32(g)+20)=t
*_i32(a,uint32(g)+32)=0
*_i64(a,uint32(g)+40)=base.I64_extend_i32_u(t)
bg= *_i32(a,uint32(g)+24)
*_i32(a,uint32(g)+24)=bg+(t-Z)
goto x
G:t=r
Z=r
goto L
H:d=W
aD=b&9223372036854775804
M:bX= *_i64(a,uint32(l0)+80)
ba= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(d+8))=ba
*_i64(a,uint32(d))=bX
bY= *_i64(a,uint32(l0)+80)
bb= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(d+24))=bb
*_i64(a,uint32(d+16))=bY
bZ= *_i64(a,uint32(l0)+80)
bc= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(d+40))=bc
*_i64(a,uint32(d+32))=bZ
b0= *_i64(a,uint32(l0)+80)
bd= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(d+56))=bd
*_i64(a,uint32(d+48))=b0
X=d- -64
aE=aD-4
if aE!=0{d=X
aD=aE
goto M
}
if aC==0{goto K
}
Y=X
goto I
y:ac=4
bh= *_i32(a,uint32(aa)+16)
bi= *_i32(a,uint32(h)+16)
k=bh
p=bi+u<<(uint(ac)%32)
F=u
ad=ab<<(uint(ac)%32)
N:ae=k+8
bj=int32(*_u8(a,uint32(ae)))
if bj!=0{goto O
}
ag=p
G=F
P:ah=16
ai=ad-ah
if ai!=0{k=k+ah
p=ag
F=G
ad=ai
goto N
}
bn= *_i32(a,uint32(h)+20)
v=G
aj=bn
goto z
O:bk=int32(*_u8(a,uint32(k+9)))
if bk!=0{goto Q
}
R:b2= *_i64(a,uint32(k))
bm= *_i32(a,uint32(ae))
*_i32(a,uint32(p)+8)=bm
*_i64(a,uint32(p))=b2
ag=p+16
G=F+1
goto P
Q:af= *_i32(a,uint32(k))
bl= *_i32(a,uint32(af))
*_i32(a,uint32(af))=bl+1
goto R
A:y=w
an=w
goto F
B:e=ak
aI=b&9223372036854775804
S:b4= *_i64(a,uint32(l0)+80)
bq= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(e+8))=bq
*_i64(a,uint32(e))=b4
b5= *_i64(a,uint32(l0)+80)
br= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(e+24))=br
*_i64(a,uint32(e+16))=b5
b6= *_i64(a,uint32(l0)+80)
bs= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(e+40))=bs
*_i64(a,uint32(e+32))=b6
b7= *_i64(a,uint32(l0)+80)
bt= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(e+56))=bt
*_i64(a,uint32(e+48))=b7
al=e- -64
aJ=aI-4
if aJ!=0{e=al
aI=aJ
goto S
}
if aH==0{goto E
}
am=al
goto C
q:bA=int32(*_u8(a,uint32(l0)+89))
if bA==0{goto a
}
ao= *_i32(a,uint32(j))
bB= *_i32(a,uint32(ao))
*_i32(a,uint32(ao))=bB-H
goto a
r:bD= *_i32(a,uint32(z)+16)
f=bD
aq=ap<<5
T:bE=int32(*_u8(a,uint32(f+8)))
if bE==0{goto e
}
ar= *_i32(a,uint32(f+24))
bF=int32(*_u8(a,uint32(f+9)))
if bF!=0{goto U
}
V:at= *_i32(a,uint32(l1))
if ar!=0{goto W
}
bJ=Fn13304(m,at,f)
a=m.M
bK=m.ExcPending
if bK!=0{goto b
}
au=bJ
X:if au!= -1{goto e
}
bL=int32(*_u8(a,uint32(f+9)))
if bL!=0{goto Y
}
Z:ca= *_i64(a,uint32(c)+8)
if ca<=0{goto a
}
bN=int32(*_u8(a,uint32(l0)+89))
if bN==0{goto a
}
aw= *_i32(a,uint32(j))
bO= *_i32(a,uint32(aw))
*_i32(a,uint32(aw))=bO-base.I32_wrap_i64(b)
goto a
e:ax=32
ay=aq-ax
if ay!=0{f=f+ax
aq=ay
goto T
}
goto s
U:as= *_i32(a,uint32(f))
bG= *_i32(a,uint32(as))
*_i32(a,uint32(as))=bG+1
goto V
W:bH=Fn13289(m,at,ar,f)
a=m.M
bI=m.ExcPending
if bI!=0{goto b
}
au=bH
goto X
Y:av= *_i32(a,uint32(f))
bM= *_i32(a,uint32(av))
*_i32(a,uint32(av))=bM-1
goto Z
u:bS=int32(*_u8(a,uint32(l0)+89))
if bS==0{goto a
}
az= *_i32(a,uint32(j))
bT= *_i32(a,uint32(az))
*_i32(a,uint32(az))=bT-I
goto a
}
func Fn8895(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,f,bw,x,bx,by,aK,aL,bz,p,bA,bB,V,bC,bD,bE int32
var bF,h,aM,ar,aN,as,F,G,at,bG,bH,aO,aP,aQ,W,X int32
var bI,bJ,bK,aR,au,aS,av,H,I,aw,bL,bM,aT,aU,aV,Y int32
var Z,bN,bO,bP,aW,ax,aX,ay,J,K,az,bQ,bR,aY,aZ,a0 int32
var aa,ab,bS,bT,bU,ac,a1,a2,aA,L,N,aB,bV,bW,a3,a4 int32
var a5,ad,ae,bX,bY,bZ,a6,af,b0,g,b1,b2,b3,b4,ag,aC int32
var ah,b5,b6,a7,b7,y,ai,b8,O,b9,P,a8,ca,cb,a9,cc int32
var q,k,aj,cd,ce,ak,aD,aE,cf,cg,ch,l,z,r,ci,cj int32
var ck,cl,e,cm,cn,co,cp,ba,cq,cr,cs,ct,cu,s,aF,al int32
var cv,cw,bb,cx,A,am,cy,Q,cz,R,bc,cA,cB,bd,cC,n int32
var t,an,cD,cE,B,be,cF,cG,aG,bf,cH,cI,bg,S,cJ,cK int32
var cL,i,u,C,v,cM,cN,cO,cP,b,cQ,cR,cS,cT,bh,cU int32
var bi,ao,cV,cW,bj,cX,D,ap,cY,T,cZ,U,bk,c0,c1,bl int32
var c2,o,j,c3,c4,c5,c6,d,c7,c8,c9,da,bm,db,dc,dd int32
var de,aq,df,dg,bn,w,dh,di,dj,E int32
var dk,dl,aH,bo,bp,bq,dm,dn,aI,br,bs,bt,bu,aJ,bv int64
c=l2
f=0
bw=m.G0
x=bw-16
m.G0=x
if l1==f{goto n
}
bx=int32(*_u8(a,uint32(l1)+8))
if bx==7{goto n
}
*_i32(a,uint32(x))=l0
Fn10898(m,0,2,8659452,x)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
E=f
c:m.G0=x+16
return E
n:aK=46
aL=Fn37989(m,l0,aK)
a=m.M
bz=int32(*_u8(a,uint32(aL)))
if bz==aK{goto u
}
p=0
v:if p==0{E=f
goto c
}
bA=Fn11128(m,l1,x+12)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
if bA== -1{E=f
goto c
}
V=p+1
if c!=0{goto w
}
bE=Fn11446(m)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
h=bE
x:aM=8983091
ar=0
aN=int32(*_u8(a,uint32(V)))
if aN==ar{W=aM
X=ar
goto i
}
as=p+2
F=aM
G=aN
y:at=int32(*_u8(a,uint32(F)))
if at==0{goto z
}
if G==at{goto o
}
bG=Fn37838(m,G)
a=m.M
bH=Fn37838(m,at)
a=m.M
if bG==bH{goto o
}
W=F
X=G
i:bI=Fn37838(m,X)
a=m.M
bJ=int32(*_u8(a,uint32(W)))
bK=Fn37838(m,bJ)
a=m.M
if bI-bK==0{af=1
goto j
}
aR=8983774
au=0
aS=int32(*_u8(a,uint32(V)))
if aS==au{Y=aR
Z=au
goto k
}
av=p+2
H=aR
I=aS
A:aw=int32(*_u8(a,uint32(H)))
if aw==0{goto B
}
if I==aw{goto p
}
bL=Fn37838(m,I)
a=m.M
bM=Fn37838(m,aw)
a=m.M
if bL==bM{goto p
}
Y=H
Z=I
k:bN=Fn37838(m,Z)
a=m.M
bO=int32(*_u8(a,uint32(Y)))
bP=Fn37838(m,bO)
a=m.M
if bN-bP==0{af=2
goto j
}
aW=8983067
ax=0
aX=int32(*_u8(a,uint32(V)))
if aX==ax{aa=aW
ab=ax
goto l
}
ay=p+2
J=aW
K=aX
C:az=int32(*_u8(a,uint32(J)))
if az==0{goto D
}
if K==az{goto q
}
bQ=Fn37838(m,K)
a=m.M
bR=Fn37838(m,az)
a=m.M
if bQ==bR{goto q
}
aa=J
ab=K
l:bS=Fn37838(m,ab)
a=m.M
bT=int32(*_u8(a,uint32(aa)))
bU=Fn37838(m,bT)
a=m.M
if bS-bU==0{af=3
goto j
}
ac=0
a1=8983750
a2=int32(*_u8(a,uint32(V)))
if a2==ac{ad=a1
ae=ac
goto m
}
aA=p+2
L=a1
N=a2
E:aB=int32(*_u8(a,uint32(L)))
if aB==0{goto F
}
if N==aB{goto r
}
bV=Fn37838(m,N)
a=m.M
bW=Fn37838(m,aB)
a=m.M
if bV==bW{goto r
}
ad=L
ae=N
m:bX=Fn37838(m,ae)
a=m.M
bY=int32(*_u8(a,uint32(ad)))
bZ=Fn37838(m,bY)
a=m.M
if bX-bZ!=0{goto G
}
a6=4
H:af=a6
j:if l1!=0{goto I
}
g=0
J: *_u8(a,uint32(h)+4)=uint8(c)
if c!=0{goto K
}
b3=Fn11471(m,l0)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
ag=b3
L: *_i32(a,uint32(h)+140)=0
*_i32(a,uint32(h)+8)=ag
switch af-1{case 0:goto M
case 1:goto N
case 2:goto O
case 3:goto P
default:aq=ag
}
Q: *_i32(a,uint32(h))=0
if aq!=0{goto R
}
if c==0{goto s
}
S:Fn38023(m,h)
a=m.M
E=0
goto c
a:return 0
u:p=aL
goto v
w:bC=Fn11413(m,144)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
h=bC
goto x
T:W=aP
X=ar
goto i
z:W=F
X=G
goto i
o:aO=1
aP=F+aO
aQ=int32(*_u8(a,uint32(as)))
if aQ!=0{as=as+aO
F=aP
G=aQ
goto y
}
goto T
U:Y=aU
Z=au
goto k
B:Y=H
Z=I
goto k
p:aT=1
aU=H+aT
aV=int32(*_u8(a,uint32(av)))
if aV!=0{av=av+aT
H=aU
I=aV
goto A
}
goto U
V:aa=aZ
ab=ax
goto l
D:aa=J
ab=K
goto l
q:aY=1
aZ=J+aY
a0=int32(*_u8(a,uint32(ay)))
if a0!=0{ay=ay+aY
J=aZ
K=a0
goto C
}
goto V
W:ad=a4
ae=ac
goto m
F:ad=L
ae=N
goto m
r:a3=1
a4=L+a3
a5=int32(*_u8(a,uint32(aA)))
if a5!=0{aA=aA+a3
L=a4
N=a5
goto E
}
goto W
G:a6=ac
goto H
I:b0= *_i32(a,uint32(l1))
g=b0
goto J
K:b1=Fn11493(m,l0)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
ag=b1
goto L
b: *_i32(a,uint32(h))=w
dh= *_i32(a,uint32(x)+12)
di=Fn11127(m,23453412,h,c,1,dh)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
E=di
goto c
X:bn=e+20
bv=0
*_i64(a,uint32(bn))=bv
*_i32(a,uint32(e)+12)=0
*_i64(a,uint32(bn)+8)=bv
*_u8(a,uint32(e)+36)=uint8(c)
w=e
goto b
Y:Fn11415(m,i)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
if b==0{goto t
}
if c!=0{goto Z
}
Fn11415(m,b)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
t:de= *_i32(a,uint32(h)+8)
aq=de
goto Q
P:if g==0{o=ag
j=f
goto d
}
ao=Fn13251(m,g,8558239,16)
a=m.M
if ao==0{goto aa
}
cV=int32(*_u8(a,uint32(ao)+8))
if cV==6{goto ab
}
bj=Fn13655(m,ao)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
D=bj
ap=bj
ac:cY= *_i32(a,uint32(ap)+16)
T=Fn11462(m,cY+1)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
U= *_i32(a,uint32(ap)+16)
bk=U+1
if bk!=0{goto ad
}
ae:if D==0{o=U
j=T
goto d
}
c0=int32(*_u8(a,uint32(D)+4))
if c0&64!=0{o=U
j=T
goto d
}
c1= *_i32(a,uint32(D))
bl=c1-1
*_i32(a,uint32(D))=bl
if bl!=0{o=U
j=T
goto d
}
Fn11415(m,D)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
o=U
j=T
d:if c!=0{goto af
}
c5=Fn11439(m)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
d=c5
ag: *_i32(a,uint32(d)+8)=7225
*_i32(a,uint32(d)+4)=7226
*_i32(a,uint32(d))=7227
if j!=0{goto ah
}
aJ=0
*_i64(a,uint32(d)+36)=aJ
*_i64(a,uint32(d)+12)=aJ
*_i64(a,uint32(d)+20)=aJ
*_i32(a,uint32(d)+28)=0
*_u8(a,uint32(d)+32)=uint8(c)
w=d
goto b
O:aF=0
if g==aF{goto ai
}
al=Fn13251(m,g,8558239,16)
a=m.M
if al==0{goto aj
}
cv=int32(*_u8(a,uint32(al)+8))
if cv==6{goto ak
}
bb=Fn13655(m,al)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
A=bb
am=bb
al:cy= *_i32(a,uint32(am)+16)
Q=Fn11462(m,cy+1)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
R= *_i32(a,uint32(am)+16)
bc=R+1
if bc!=0{goto am
}
an:if A==0{n=Q
t=R
goto e
}
cA=int32(*_u8(a,uint32(A)+4))
if cA&64!=0{n=Q
t=R
goto e
}
cB= *_i32(a,uint32(A))
bd=cB-1
*_i32(a,uint32(A))=bd
if bd!=0{n=Q
t=R
goto e
}
Fn11415(m,A)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
n=Q
t=R
e:an=Fn13251(m,g,8824056,11)
a=m.M
if an!=0{goto ao
}
B=aF
ap:be=Fn13251(m,g,8405495,6)
a=m.M
if be!=0{goto aq
}
aG=0
ar:bf=Fn13251(m,g,8454501,18)
a=m.M
if bf!=0{goto as
}
S=aG
at:if uint32(B)<=3{goto au
}
if n!=0{i=n
u=B
C=S
v=t
goto f
}
cK=Fn11471(m,9836296)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
i=cK
u=B
C=S
v=2
f:if c!=0{goto av
}
cO=Fn11439(m)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
b=cO
aw:if i!=0{goto ax
}
bt=0
*_i64(a,uint32(b)+24)=bt
*_i32(a,uint32(b)+8)=7222
*_i32(a,uint32(b)+4)=7223
*_i32(a,uint32(b))=7224
*_u8(a,uint32(b)+36)=uint8(c)
bi=0
*_i32(a,uint32(b)+32)=bi
*_i32(a,uint32(b)+12)=bi
*_i64(a,uint32(b)+40)=bt
*_i32(a,uint32(b)+20)=C
w=b
goto b
N:if c!=0{goto ay
}
ct=Fn11437(m)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
s=ct
az:bq=0
*_i64(a,uint32(s)+12)=bq
*_i32(a,uint32(s)+8)=7219
*_i32(a,uint32(s)+4)=7220
*_i32(a,uint32(s))=7221
*_i64(a,uint32(s)+20)=bq
w=s
goto b
M:aC=0
if g==aC{goto aA
}
ah=Fn13251(m,g,8558239,16)
a=m.M
if ah==0{q=f
k=f
goto g
}
b5=int32(*_u8(a,uint32(ah)+8))
if b5==6{goto aB
}
a7=Fn13655(m,ah)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
y=a7
ai=a7
aC:b8= *_i32(a,uint32(ai)+16)
O=Fn11462(m,b8+1)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
P= *_i32(a,uint32(ai)+16)
a8=P+1
if a8!=0{goto aD
}
aE:if y==0{q=P
k=O
goto g
}
ca=int32(*_u8(a,uint32(y)+4))
if ca&64!=0{q=P
k=O
goto g
}
cb= *_i32(a,uint32(y))
a9=cb-1
*_i32(a,uint32(y))=a9
if a9!=0{q=P
k=O
goto g
}
Fn11415(m,y)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
q=P
k=O
g:aj=Fn13251(m,g,8824056,11)
a=m.M
if aj!=0{goto aF
}
aD=aC
aG:aE=0
if k==aE{l=aE
z=aD
r=q
goto h
}
Fn11415(m,k)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
l=aE
z=aD
r=q
h:if c!=0{goto aH
}
ck=Fn11438(m)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
e=ck
aI: *_i32(a,uint32(e)+8)=7216
*_i32(a,uint32(e)+4)=7217
*_i32(a,uint32(e))=7218
if l==0{goto X
}
*_i32(a,uint32(e)+28)=z
*_i32(a,uint32(e)+24)=z
*_i32(a,uint32(e)+20)=0
if c!=0{goto aJ
}
co=Fn11472(m,l,r)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
ba=co
aK: *_u8(a,uint32(e)+36)=uint8(c)
*_i32(a,uint32(e)+32)=1
*_i32(a,uint32(e)+16)=r
*_i32(a,uint32(e)+12)=ba
Fn11415(m,l)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
w=e
goto b
aA:l=0
z=aC
r=f
goto h
aB:b6= *_i32(a,uint32(ah))
y=f
ai=b6
goto aC
aD:base.MemoryCopy(m,O,ai+20,a8)
goto aE
aL:if k!=0{goto aM
}
cg=Fn11471(m,9836296)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
l=cg
z=ak
r=2
goto h
aF:cd=int32(*_u8(a,uint32(aj)+8))
if cd==4{goto aN
}
dl=Fn13641(m,aj,0)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
aH=dl
aO:bo=0
if bo<aH{goto aP
}
bp=bo
aQ:ak=base.I32_wrap_i64(bp)
if 3<uint32(ak){goto aL
}
aD=ak
goto aG
aN:dk= *_i64(a,uint32(aj))
aH=dk
goto aO
aP:bp=aH
goto aQ
aM:l=k
z=ak
r=q
goto h
aH:ci=Fn11413(m,40)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
e=ci
goto aI
aJ:cm=Fn11473(m,l,r)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
ba=cm
goto aK
ay:cr=Fn11413(m,28)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
s=cr
goto az
ai:i=0
u=aF
C=f
v=f
goto f
aj:n=0
t=f
goto e
ak:cw= *_i32(a,uint32(al))
A=f
am=cw
goto al
am:base.MemoryCopy(m,Q,am+20,bc)
goto an
ao:cD=int32(*_u8(a,uint32(an)+8))
if cD==4{goto aR
}
dn=Fn13641(m,an,0)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
aI=dn
aS:br=0
if br<aI{goto aT
}
bs=br
aU:B=base.I32_wrap_i64(bs)
goto ap
aR:dm= *_i64(a,uint32(an))
aI=dm
goto aS
aT:bs=aI
goto aU
aq:cF=Fn13668(m,be)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
aG=cF
goto ar
as:cH=Fn13668(m,bf)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
if cH!=0{goto aV
}
bg=0
aW:S=bg|aG
goto at
aV:bg=2
goto aW
au:if n==0{goto aX
}
Fn11415(m,n)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
i=0
u=B
C=S
v=t
goto f
aX:i=0
u=B
C=S
v=t
goto f
av:cM=Fn11413(m,48)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
b=cM
goto aw
ax:if uint32(u)<4{goto Y
}
*_i32(a,uint32(b)+28)=u
*_i32(a,uint32(b)+24)=u
*_i32(a,uint32(b)+8)=7222
*_i32(a,uint32(b)+4)=7223
*_i32(a,uint32(b))=7224
if c!=0{goto aY
}
cS=Fn11472(m,i,v)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
bh=cS
aZ: *_u8(a,uint32(b)+36)=uint8(c)
*_i32(a,uint32(b)+32)=1
*_i32(a,uint32(b)+16)=v
*_i32(a,uint32(b)+12)=bh
*_i64(a,uint32(b)+40)=0
*_i32(a,uint32(b)+20)=C
Fn11415(m,i)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
w=b
goto b
aY:cQ=Fn11473(m,i,v)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
bh=cQ
goto aZ
aa:o=0
j=f
goto d
ab:cW= *_i32(a,uint32(ao))
D=0
ap=cW
goto ac
ad:base.MemoryCopy(m,T,ap+20,bk)
goto ae
af:c3=Fn11413(m,44)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
d=c3
goto ag
ah:bu=0
*_i64(a,uint32(d)+20)=bu
*_i64(a,uint32(d)+36)=bu
if c!=0{goto a0
}
c9=Fn11472(m,j,o)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
bm=c9
a1: *_u8(a,uint32(d)+32)=uint8(c)
*_i32(a,uint32(d)+28)=1
*_i32(a,uint32(d)+16)=o
*_i32(a,uint32(d)+12)=bm
Fn11415(m,j)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
w=d
goto b
a0:c7=Fn11473(m,j,o)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
bm=c7
goto a1
Z:Fn38023(m,b)
a=m.M
goto t
s:Fn11415(m,h)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
E=0
goto c
a2:Fn11415(m,aq)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
goto s
R:if c==0{goto a2
}
Fn38023(m,aq)
a=m.M
goto S
}
func Fn10156(m*base.Module,l0 int32,l1 int32){a:=m.M
var b0,d6,b,al,b1,b2,b3,e,am,d7,d8,b4,l,an,ao,d9 int32
var ea,b5,u,eb,b6,b7,ap,aq,ec,ed,ee,ef,eg,eh,b8,c int32
var ar,b9,v,ei,ca,ej,ek,w,el,cb,as,em,en,eo,ep,eq int32
var er,es,x,f,h,cc,cd,at,y,au,z,av,aw,et,eu,ce int32
var A,ev,cf,cg,ax,ay,ew,ex,ey,ez,eA,ch,eB,eC,B,az int32
var aA,eD,eE,ci,C,eF,cj,ck,aB,aC,eG,eH,eI,eJ,eK,cl int32
var eL,eM,eN,cm,i,aD,aE,eO,eP,cn,D,eQ,co,cp,aF,aG int32
var eR,eS,eT,eU,eV,eW,eX,eY,cq,j,aH,aI,eZ,e0,cr,E int32
var e1,cs,ct,aJ,aK,e2,e3,e4,e5,e6,cu,cv,n,aL,aM,e7 int32
var e8,cw,F,e9,cx,cy,aN,aO,fa,fb,fc,fd,cz,k,aP,aQ int32
var fe,ff,cA,G,fg,cB,cC,aR,aS,fh,fi,fj,fk,cD,cE,fl int32
var fm,cF,H,aT,aU,fn,fo,cG,I,fp,cH,cI,aV,aW,fq,fr int32
var fs,ft,J,aX,aY,fu,fv,cJ,K,fw,cK,cL,aZ,a0,fx,fy int32
var fz,fA,cM,cN,fB,cO,d,fC,fD,fE,a1,fF,L,a2,a3,fG int32
var fH,cP,N,fI,cQ,cR,a4,a5,fJ,fK,fL,fM,o,a6,a7,fN int32
var fO,cS,O,fP,cT,cU,a8,a9,fQ,fR,fS,fT,P,ba,bb,fU int32
var fV,cV,Q,fW,cW,cX,bc,bd,fX,fY,fZ,f0,f1,cY,cZ,f2 int32
var p,f3,be,bf,f4,f5,c0,R,f6,c1,c2,bg,bh,f7,f8,f9 int32
var ga,gb,c3,c4,S,bi,bj,gc,gd,c5,T,ge,c6,c7,bk,bl int32
var gf,gg,gh,gi,U,bm,bn,gj,gk,c8,V,gl,c9,da,bo,bp int32
var gm,gn,gp,gq,W,X,t,db,dc,Y,bq,br,gr,gs,dd,Z int32
var gt,de,df,bs,bt,gu,gv,gw,gx,gy,aa,bu,bv,gz,gA,dg int32
var ab,gB,dh,di,bw,bx,gC,gD,gE,gF,dj,q,by,bz,gG,gH int32
var dk,ac,gI,dl,dm,bA,bB,gJ,gK,gL,gM,ad,bC,bD,gN,gO int32
var dn,ae,gP,do,dp,bE,bF,gQ,gR,gS,gT,gU,gV,dq,gW,gX int32
var dr,gY,gZ,g0,g1,g2,g3,g4,g5,g6,g7,g8,g9,ha,hb,hc int32
var hd,bG,bH,ds,he,hf,dt,af,hg,du,dv,bI,bJ,hh,hi,dw int32
var hj,hk,dx,r,bK,bL,hl,hm,dy,ag,hn,dz,dA,bM,bN,ho int32
var hp,hq,hr,hs,bO,bP,dB,ht,hu,dC,ah,hv,dD,dE,bQ,bR int32
var hw,hx,dF,hy,hz,hA,hB,hC,hD,bS,bT,dG,hE,hF,hG,hH int32
var hI,ai,hJ,s,bU,bV,hK,hL,dH,aj,hM,dI,dJ,bW,bX,hN int32
var hO,hP,hQ,hR,hS,ak,bY,dK,dL,dM,hT,dN,dO,dP,hU,dQ int32
var dR,g,dS,hV,hW,hX,hY,dT,hZ,dU,bZ,dV,dW,h0,h1,dX int32
var h2,h3,h4,dY,dZ,h5,d0,h6,d1,h7,h8,h9,d2,ia,ib,ic int32
var id,d3,d4,ie,ig,ih,ii,ij,ik,il,im,d5 int64
_=h4
b0=0
d6=m.G0
b=d6-160
m.G0=b
*_i32(a,uint32(b)+152)=l1
if l1!=0{e=23640176
goto c
}
id= *(*int64)(unsafe.Add(a,_consts[50]))
d3=1
d4=id-d3
if uint64(d4)<=uint64(d3){goto ak
}
al:e=23640368
c:am= *(*int32)(unsafe.Add(a,_consts[51]))
if am==0{goto b
}
d7= *_i32(a,uint32(am)+4)
if d7==0{goto b
}
d8= *_i32(a,uint32(am)+12)
b4= *_i32(a,uint32(e)+8)
l=Fn37997(m,b4)
a=m.M
an= *_i32(a,uint32(l0)+4)
if an==0{goto d
}
ao= *_i32(a,uint32(l0))
if ao==0{goto d
}
if uint32(an-1)<uint32(l+ao){goto d
}
d9= *_i32(a,uint32(l0)+8)
ap=d9
aq=ao
E:if l!=0{goto am
}
an:ec= *_i32(a,uint32(l0)+8)
ed= *_i32(a,uint32(l0))
ee=0
*_u8(a,uint32(ec+ed+l))=uint8(ee)
ef= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=ef+l
eg= *(*int32)(unsafe.Add(a,_consts[51]))
eh= *_i32(a,uint32(eg)+4)
if eh==0{goto F
}
if l1!=0{goto ao
}
b8=0
ap:c=d8
ar=b0
b9=b0
aq:v=int32(*_u16(a,uint32(c)+30))
if v==0{goto ar
}
ei= *_i32(a,uint32(c)+32)
ca=ei+v<<5
ej= *_i32(a,uint32(ca-8))
if ej==0{w=v
goto G
}
ek=int32(*_u8(a,uint32(ca-16)))
w=v-base.B2i32(ek==0)
G:el=int32(*_u8(a,uint32(c)+57))
if el!=0{bT=ar
goto H
}
ig= *_i64(a,uint32(c)+16)
*_i64(a,uint32(b)+136)=ig
ih= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+128)=ih
ii= *_i64(a,uint32(c))
*_i64(a,uint32(b)+120)=ii
cb= *_i32(a,uint32(e)+12)
as=Fn9973(m,b+120,b8)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
if l1!=0{goto as
}
il= *_i64(a,uint32(c)+88)
eq=int32(*_u16(a,uint32(c)+28))
er= *_i32(a,uint32(c)+76)
*_i32(a,uint32(b+80))=as
*_i32(a,uint32(b)+72)=er
*_i32(a,uint32(b)+76)=int32(uint32(eq)>>1)
im= *(*int64)(unsafe.Add(a,_consts[52]))
*_f64(a,uint32(b)+64)=base.F64_div(base.F64_convert_i64_u(il-im),float64(1e+09))
Fn9948(m,l0,cb,b- -64)
a=m.M
es=m.ExcPending
if es!=0{goto a
}
at:Fn38023(m,as)
a=m.M
if w==0{goto I
}
x=0
f=l1
h=16
cc=x
cd=w
at=x
y=x
au=x
au:if cc!=0{goto av
}
aw:eA= *_i32(a,uint32(c)+32)
ch=eA+h
eB= *_i32(a,uint32(ch+8))
if eB==0{goto J
}
eC=int32(*_u8(a,uint32(ch)))
if eC!=0{goto J
}
B=3
az= *_i32(a,uint32(l0)+4)
if az==0{goto e
}
aA= *_i32(a,uint32(l0))
if aA==0{goto e
}
if uint32(az-1)<uint32(B+aA){goto e
}
eD= *_i32(a,uint32(l0)+8)
aB=eD
aC=aA
K:base.MemoryCopy(m,aB+aC,int32(9490605),B)
eG= *_i32(a,uint32(l0)+8)
eH= *_i32(a,uint32(l0))
eI=0
*_u8(a,uint32(eG+eH+B))=uint8(eI)
eJ= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=eJ+B
J:eK=int32(*_u8(a,uint32(c)+28))
if eK&1!=0{goto f
}
cl= *_i32(a,uint32(c)+148)
eL=int32(*_u8(a,uint32(cl)+7))
if eL&4==0{goto f
}
eM= *_i32(a,uint32(cl)+28)
eN= *_i32(a,uint32(eM+at))
if eN==0{goto f
}
if f!=0{goto ax
}
cm=9582906
ay:if f!=0{goto az
}
i=1
aA:aD= *_i32(a,uint32(l0)+4)
if aD==0{goto g
}
aE= *_i32(a,uint32(l0))
if aE==0{goto g
}
if uint32(aD-1)<uint32(i+aE){goto g
}
eO= *_i32(a,uint32(l0)+8)
aF=eO
aG=aE
L:if i!=0{goto aB
}
aC:eR= *_i32(a,uint32(l0)+8)
eS= *_i32(a,uint32(l0))
eT=0
*_u8(a,uint32(eR+eS+i))=uint8(eT)
eU= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=eU+i
eV= *_i32(a,uint32(c)+148)
eW= *_i32(a,uint32(eV)+28)
cu=eW+au*20
aD:cv= *_i32(a,uint32(cu))
n= *_i32(a,uint32(cv)+16)
aL= *_i32(a,uint32(l0)+4)
if aL==0{goto h
}
aM= *_i32(a,uint32(l0))
if aM==0{goto h
}
if uint32(aL-1)<uint32(n+aM){goto h
}
e7= *_i32(a,uint32(l0)+8)
aN=e7
aO=aM
M:if n!=0{goto aE
}
aF:fa= *_i32(a,uint32(l0)+8)
fb= *_i32(a,uint32(l0))
fc=0
*_u8(a,uint32(fa+fb+n))=uint8(fc)
fd= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=fd+n
if f!=0{goto aG
}
cz=9611202
aH:if f!=0{goto aI
}
k=3
aJ:aP= *_i32(a,uint32(l0)+4)
if aP==0{goto i
}
aQ= *_i32(a,uint32(l0))
if aQ==0{goto i
}
if uint32(aP-1)<uint32(k+aQ){goto i
}
fe= *_i32(a,uint32(l0)+8)
aR=fe
aS=aQ
N:if k!=0{goto aK
}
aL:fh= *_i32(a,uint32(l0)+8)
fi= *_i32(a,uint32(l0))
fj=0
*_u8(a,uint32(fh+fi+k))=uint8(fj)
fk= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=fk+k
aM:cD= *_i32(a,uint32(c)+32)
if y!=0{goto j
}
cE=h+cD
fl= *_i32(a,uint32(cE+8))
if fl==0{goto j
}
fm=int32(*_u8(a,uint32(cE)))
if fm!=0{goto j
}
if f!=0{goto aN
}
J=9
aX= *_i32(a,uint32(l0)+4)
if aX==0{goto k
}
aY= *_i32(a,uint32(l0))
if aY==0{goto k
}
if uint32(aX-1)<uint32(J+aY){goto k
}
fu= *_i32(a,uint32(l0)+8)
aZ=fu
a0=aY
O:base.MemoryCopy(m,aZ+a0,int32(9560557),J)
fx= *_i32(a,uint32(l0)+8)
fy= *_i32(a,uint32(l0))
fz=0
*_u8(a,uint32(fx+fy+J))=uint8(fz)
fA= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=fA+J
cM=0
W=cM
X=cM
t=1
l:db=1
dc=cd-db
if dc!=0{f=W
h=h+32
cc=X
cd=dc
at=at+20
y=t
au=au+db
goto au
}
if t==0{goto I
}
Y=1
bq= *_i32(a,uint32(l0)+4)
if bq==0{goto m
}
br= *_i32(a,uint32(l0))
if br==0{goto m
}
if uint32(bq-1)<uint32(Y+br){goto m
}
gr= *_i32(a,uint32(l0)+8)
bs=gr
bt=br
P:base.MemoryCopy(m,bs+bt,int32(9560404),Y)
gu= *_i32(a,uint32(l0)+8)
gv= *_i32(a,uint32(l0))
gw=0
*_u8(a,uint32(gu+gv+Y))=uint8(gw)
gx= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=gx+Y
I:gy= *_i32(a,uint32(c)+12)
if gy!=0{goto aO
}
if l1==0{goto Q
}
aP:gU= *_i32(a,uint32(c)+72)
Fn9866(m,b+156,8768037,gU)
a=m.M
gV=m.ExcPending
if gV!=0{goto a
}
dq= *_i32(a,uint32(c)+72)
gW= *(*int32)(unsafe.Add(a,_consts[53]))
gX=int32(*_u8(a,uint32(gW)))
if gX==0{goto R
}
dr=dq+20
gY=Fn37990(m,dr,8707961)
a=m.M
if gY==0{goto R
}
gZ= *_i32(a,uint32(c)+68)
Fn9865(m,b+148,dr,gZ)
a=m.M
g0=m.ExcPending
if g0!=0{goto a
}
g1= *_i32(a,uint32(c)+72)
g2= *_i32(a,uint32(c)+68)
g3= *_i32(a,uint32(b)+148)
*_i32(a,uint32(b)+52)=g3
g4= *_i32(a,uint32(b)+156)
*_i32(a,uint32(b)+56)=g4
*_i32(a,uint32(b)+60)=g2
*_i32(a,uint32(b)+48)=g1+20
g5= *_i32(a,uint32(e)+40)
Fn9948(m,l0,g5,b+48)
a=m.M
g6=m.ExcPending
if g6!=0{goto a
}
g7= *_i32(a,uint32(b)+148)
Fn38023(m,g7)
a=m.M
aQ:hc= *_i32(a,uint32(b)+156)
Fn38023(m,hc)
a=m.M
aR:bS=ar+1
d5= *(*int64)(unsafe.Add(a,_consts[54]))
if d5<=0{bT=bS
goto H
}
if d5<=base.I64_extend_i32_s(bS){goto F
}
bT=bS
H:dG=b9+1
hE= *(*int32)(unsafe.Add(a,_consts[51]))
hF= *_i32(a,uint32(hE)+4)
if uint32(dG)<uint32(hF){c=c+160
ar=bT
b9=dG
goto aq
}
F:hG=int32(*(*uint8)(unsafe.Add(a,_consts[55])))
if hG!=1{goto S
}
hH=int32(*(*uint8)(unsafe.Add(a,_consts[56])))
if hH==1{goto aS
}
aT:ai=Fn10163(m,l1)
a=m.M
hJ=m.ExcPending
if hJ!=0{goto a
}
if ai!=0{goto aU
}
aV:hR=1
*(*uint8)(unsafe.Add(a,_consts[57]))=uint8(hR)
S:hS=int32(*(*uint8)(unsafe.Add(a,_consts[58])))
if hS!=1{goto b
}
ak= *(*int32)(unsafe.Add(a,_consts[51]))
if ak==0{goto b
}
bY= *_i32(a,uint32(ak)+4)
if bY==0{goto b
}
dK= *_i32(a,uint32(ak)+12)
if dK==0{goto b
}
dL=1
dM=bY-dL
hT= *_i32(a,uint32(ak)+8)
dN=dM*hT
dO=dK+dN
dP=0
hU=int32(*_u16(a,uint32(dO)+28))
dQ=base.B2i32(hU&dL==dP)&base.B2i32(159<dN)
if dQ!=0{goto aW
}
dR=dP
aX:g=dO+dR
dS=0
hV= *_i32(a,uint32(g)+40)
if hV!=0{goto n
}
hW= *_i32(a,uint32(g)+148)
hX= *_i32(a,uint32(hW)+80)
if hX==0{goto n
}
hY=Fn9921(m,7680)
a=m.M
*_i32(a,uint32(g)+40)=hY
dT= *_i32(a,uint32(g)+148)
hZ= *_i32(a,uint32(dT)+60)
if hZ==0{goto n
}
dU=dT
bZ=dS
dV=dS
aY:dW= *_i32(a,uint32(g)+40)
h0= *_i32(a,uint32(dW)+4)
h1= *_i32(a,uint32(dU)+80)
dX= *_i32(a,uint32(h1+bZ))
h2= *_i32(a,uint32(dX)+16)
h3=Fn9952(m,dX+20,h2)
a=m.M
h4=Fn9923(m,dW,h0,h3)
a=m.M
dY=dV+1
dZ= *_i32(a,uint32(g)+148)
h5= *_i32(a,uint32(dZ)+60)
if uint32(dY)<uint32(h5){dU=dZ
bZ=bZ+4
dV=dY
goto aY
}
n:d0= *_i32(a,uint32(g)+40)
if d0==0{goto b
}
h6= *_i32(a,uint32(d0)+12)
if h6==0{goto b
}
if dQ!=0{goto aZ
}
d1=bY
a0: *_i32(a,uint32(b))=d1
h7= *_i32(a,uint32(e)+24)
Fn9948(m,l0,h7,b)
a=m.M
h8=m.ExcPending
if h8!=0{goto a
}
h9= *_i32(a,uint32(g)+40)
d2=Fn9908(m,h9)
a=m.M
ia=m.ExcPending
if ia!=0{goto a
}
Fn9891(m,d2,b+152,7758,l0)
a=m.M
ib=m.ExcPending
if ib!=0{goto a
}
Fn9893(m,d2)
a=m.M
ic=m.ExcPending
if ic!=0{goto a
}
b:m.G0=b+160
return
ak:al=23640272
if base.I32_wrap_i64(d4)==1{e=al
goto c
}
b1= *(*int32)(unsafe.Add(a,_consts[59]))
if b1== -1{goto a1
}
b3=b1
a2:if b3!=0{e=al
goto c
}
ie= *(*int64)(unsafe.Add(a,_consts[50]))
if ie==2{e=al
goto c
}
goto al
a1:b2=Fn14071(m,1)
a=m.M
*(*int32)(unsafe.Add(a,_consts[59]))=b2
b3=b2
goto a2
d:ea= *_i32(a,uint32(l0)+8)
b5=l+1024
u=Fn38025(m,ea,an+b5)
a=m.M
*_i32(a,uint32(l0)+8)=u
eb= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=eb+b5
b6= *_i32(a,uint32(l0))
if b6!=0{ap=u
aq=b6
goto E
}
b7=0
*_u8(a,uint32(u))=uint8(b7)
ap=u
aq=b7
goto E
am:base.MemoryCopy(m,ap+aq,b4,l)
goto an
ao:b8=2
goto ap
ar:w=0
goto G
a:return
as:ij= *_i64(a,uint32(c)+88)
en=int32(*_u16(a,uint32(c)+28))
eo= *_i32(a,uint32(c)+76)
*_i32(a,uint32(b+112))=eo
*_i32(a,uint32(b+116))=as
*_i32(a,uint32(b)+96)=int32(uint32(en)>>1)
ik= *(*int64)(unsafe.Add(a,_consts[52]))
*_f64(a,uint32(b)+104)=base.F64_div(base.F64_convert_i64_u(ij-ik),float64(1e+09))
Fn9948(m,l0,cb,b+96)
a=m.M
ep=m.ExcPending
if ep!=0{goto a
}
goto at
av:z=2
av= *_i32(a,uint32(l0)+4)
if av==0{goto o
}
aw= *_i32(a,uint32(l0))
if aw==0{goto o
}
if uint32(av-1)<uint32(z+aw){goto o
}
et= *_i32(a,uint32(l0)+8)
ax=et
ay=aw
T:base.MemoryCopy(m,ax+ay,int32(9716809),z)
ew= *_i32(a,uint32(l0)+8)
ex= *_i32(a,uint32(l0))
ey=0
*_u8(a,uint32(ew+ex+z))=uint8(ey)
ez= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=ez+z
goto aw
o:eu= *_i32(a,uint32(l0)+8)
ce=1026
A=Fn38025(m,eu,av+ce)
a=m.M
*_i32(a,uint32(l0)+8)=A
ev= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=ev+ce
cf= *_i32(a,uint32(l0))
if cf!=0{ax=A
ay=cf
goto T
}
cg=0
*_u8(a,uint32(A))=uint8(cg)
ax=A
ay=cg
goto T
e:eE= *_i32(a,uint32(l0)+8)
ci=1027
C=Fn38025(m,eE,az+ci)
a=m.M
*_i32(a,uint32(l0)+8)=C
eF= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=eF+ci
cj= *_i32(a,uint32(l0))
if cj!=0{aB=C
aC=cj
goto K
}
ck=0
*_u8(a,uint32(C))=uint8(ck)
aB=C
aC=ck
goto K
f:eX= *_i32(a,uint32(c)+32)
eY= *_i32(a,uint32(eX+h-16))
if eY==0{goto aM
}
if f!=0{goto a3
}
cq=9582906
a4:if f!=0{goto a5
}
j=1
a6:aH= *_i32(a,uint32(l0)+4)
if aH==0{goto p
}
aI= *_i32(a,uint32(l0))
if aI==0{goto p
}
if uint32(aH-1)<uint32(j+aI){goto p
}
eZ= *_i32(a,uint32(l0)+8)
aJ=eZ
aK=aI
U:if j!=0{goto a7
}
a8:e2= *_i32(a,uint32(l0)+8)
e3= *_i32(a,uint32(l0))
e4=0
*_u8(a,uint32(e2+e3+j))=uint8(e4)
e5= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=e5+j
e6= *_i32(a,uint32(c)+32)
cu=e6+h-16
goto aD
ax:cm=9582573
goto ay
az:i=7
goto aA
g:eP= *_i32(a,uint32(l0)+8)
cn=i+1024
D=Fn38025(m,eP,aD+cn)
a=m.M
*_i32(a,uint32(l0)+8)=D
eQ= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=eQ+cn
co= *_i32(a,uint32(l0))
if co!=0{aF=D
aG=co
goto L
}
cp=0
*_u8(a,uint32(D))=uint8(cp)
aF=D
aG=cp
goto L
aB:base.MemoryCopy(m,aF+aG,cm,i)
goto aC
a3:cq=9582573
goto a4
a5:j=7
goto a6
p:e0= *_i32(a,uint32(l0)+8)
cr=j+1024
E=Fn38025(m,e0,aH+cr)
a=m.M
*_i32(a,uint32(l0)+8)=E
e1= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=e1+cr
cs= *_i32(a,uint32(l0))
if cs!=0{aJ=E
aK=cs
goto U
}
ct=0
*_u8(a,uint32(E))=uint8(ct)
aJ=E
aK=ct
goto U
a7:base.MemoryCopy(m,aJ+aK,cq,j)
goto a8
h:e8= *_i32(a,uint32(l0)+8)
cw=n+1024
F=Fn38025(m,e8,aL+cw)
a=m.M
*_i32(a,uint32(l0)+8)=F
e9= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=e9+cw
cx= *_i32(a,uint32(l0))
if cx!=0{aN=F
aO=cx
goto M
}
cy=0
*_u8(a,uint32(F))=uint8(cy)
aN=F
aO=cy
goto M
aE:base.MemoryCopy(m,aN+aO,cv+20,n)
goto aF
aG:cz=9338527
goto aH
aI:k=10
goto aJ
i:ff= *_i32(a,uint32(l0)+8)
cA=k+1024
G=Fn38025(m,ff,aP+cA)
a=m.M
*_i32(a,uint32(l0)+8)=G
fg= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=fg+cA
cB= *_i32(a,uint32(l0))
if cB!=0{aR=G
aS=cB
goto N
}
cC=0
*_u8(a,uint32(G))=uint8(cC)
aR=G
aS=cC
goto N
aK:base.MemoryCopy(m,aR+aS,cz,k)
goto aL
j:cN=h+cD
fB=int32(*_u8(a,uint32(cN)))
if fB!=0{goto a9
}
U=3
bm= *_i32(a,uint32(l0)+4)
if bm==0{goto q
}
bn= *_i32(a,uint32(l0))
if bn==0{goto q
}
if uint32(bm-1)<uint32(U+bn){goto q
}
gj= *_i32(a,uint32(l0)+8)
bo=gj
bp=bn
V:base.MemoryCopy(m,bo+bp,int32(9335120),U)
gm= *_i32(a,uint32(l0)+8)
gn= *_i32(a,uint32(l0))
gp=0
*_u8(a,uint32(gm+gn+U))=uint8(gp)
gq= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=gq+U
W=f
X=1
t=y
goto l
aN:cF=0
H=16
aT= *_i32(a,uint32(l0)+4)
if aT==cF{goto r
}
aU= *_i32(a,uint32(l0))
if aU==0{goto r
}
if uint32(aT-1)<uint32(H+aU){goto r
}
fn= *_i32(a,uint32(l0)+8)
aV=fn
aW=aU
W:base.MemoryCopy(m,aV+aW,int32(9560594),H)
fq= *_i32(a,uint32(l0)+8)
fr= *_i32(a,uint32(l0))
fs=0
*_u8(a,uint32(fq+fr+H))=uint8(fs)
ft= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=ft+H
W=f
X=cF
t=1
goto l
r:fo= *_i32(a,uint32(l0)+8)
cG=1040
I=Fn38025(m,fo,aT+cG)
a=m.M
*_i32(a,uint32(l0)+8)=I
fp= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=fp+cG
cH= *_i32(a,uint32(l0))
if cH!=0{aV=I
aW=cH
goto W
}
cI=0
*_u8(a,uint32(I))=uint8(cI)
aV=I
aW=cI
goto W
k:fv= *_i32(a,uint32(l0)+8)
cJ=1033
K=Fn38025(m,fv,aX+cJ)
a=m.M
*_i32(a,uint32(l0)+8)=K
fw= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=fw+cJ
cK= *_i32(a,uint32(l0))
if cK!=0{aZ=K
a0=cK
goto O
}
cL=0
*_u8(a,uint32(K))=uint8(cL)
aZ=K
a0=cL
goto O
a9:cO=0
d=Fn9978(m,cN-8,cO,cO)
a=m.M
fC=m.ExcPending
if fC!=0{goto a
}
if l1!=0{goto ba
}
if d!=0{goto bb
}
S=3
bi= *_i32(a,uint32(l0)+4)
if bi==0{goto s
}
bj= *_i32(a,uint32(l0))
if bj==0{goto s
}
if uint32(bi-1)<uint32(S+bj){goto s
}
gc= *_i32(a,uint32(l0)+8)
bk=gc
bl=bj
X:base.MemoryCopy(m,bk+bl,int32(9335120),S)
gf= *_i32(a,uint32(l0)+8)
gg= *_i32(a,uint32(l0))
gh=0
*_u8(a,uint32(gf+gg+S))=uint8(gh)
gi= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=gi+S
Y:W=l1
X=1
t=y
goto l
ba:fD= *_i32(a,uint32(d)+8)
fE= *_i32(a,uint32(d))
a1=Fn9972(m,fD,fE,b+156)
a=m.M
fF=m.ExcPending
if fF!=0{goto a
}
L=6
a2= *_i32(a,uint32(l0)+4)
if a2==0{goto t
}
a3= *_i32(a,uint32(l0))
if a3==0{goto t
}
if uint32(a2-1)<uint32(L+a3){goto t
}
fG= *_i32(a,uint32(l0)+8)
a4=fG
a5=a3
Z:base.MemoryCopy(m,a4+a5,int32(9338486),L)
fJ= *_i32(a,uint32(l0)+8)
fK= *_i32(a,uint32(l0))
fL=0
*_u8(a,uint32(fJ+fK+L))=uint8(fL)
fM= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=fM+L
o=Fn37997(m,a1)
a=m.M
a6= *_i32(a,uint32(l0)+4)
if a6==0{goto u
}
a7= *_i32(a,uint32(l0))
if a7==0{goto u
}
if uint32(a6-1)<uint32(o+a7){goto u
}
fN= *_i32(a,uint32(l0)+8)
a8=fN
a9=a7
aa:if o!=0{goto bc
}
bd:fQ= *_i32(a,uint32(l0)+8)
fR= *_i32(a,uint32(l0))
fS=0
*_u8(a,uint32(fQ+fR+o))=uint8(fS)
fT= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=fT+o
P=7
ba= *_i32(a,uint32(l0)+4)
if ba==0{goto v
}
bb= *_i32(a,uint32(l0))
if bb==0{goto v
}
if uint32(ba-1)<uint32(P+bb){goto v
}
fU= *_i32(a,uint32(l0)+8)
bc=fU
bd=bb
ab:base.MemoryCopy(m,bc+bd,int32(9338530),P)
fX= *_i32(a,uint32(l0)+8)
fY= *_i32(a,uint32(l0))
fZ=0
*_u8(a,uint32(fX+fY+P))=uint8(fZ)
f0= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=f0+P
f1= *_i32(a,uint32(d)+12)
cY=f1-1
*_i32(a,uint32(d)+12)=cY
if cY==0{goto be
}
bf:Fn11415(m,a1)
a=m.M
f2=m.ExcPending
if f2!=0{goto a
}
goto Y
t:fH= *_i32(a,uint32(l0)+8)
cP=1030
N=Fn38025(m,fH,a2+cP)
a=m.M
*_i32(a,uint32(l0)+8)=N
fI= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=fI+cP
cQ= *_i32(a,uint32(l0))
if cQ!=0{a4=N
a5=cQ
goto Z
}
cR=0
*_u8(a,uint32(N))=uint8(cR)
a4=N
a5=cR
goto Z
u:fO= *_i32(a,uint32(l0)+8)
cS=o+1024
O=Fn38025(m,fO,a6+cS)
a=m.M
*_i32(a,uint32(l0)+8)=O
fP= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=fP+cS
cT= *_i32(a,uint32(l0))
if cT!=0{a8=O
a9=cT
goto aa
}
cU=0
*_u8(a,uint32(O))=uint8(cU)
a8=O
a9=cU
goto aa
bc:base.MemoryCopy(m,a8+a9,a1,o)
goto bd
v:fV= *_i32(a,uint32(l0)+8)
cV=1031
Q=Fn38025(m,fV,ba+cV)
a=m.M
*_i32(a,uint32(l0)+8)=Q
fW= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=fW+cV
cW= *_i32(a,uint32(l0))
if cW!=0{bc=Q
bd=cW
goto ab
}
cX=0
*_u8(a,uint32(Q))=uint8(cX)
bc=Q
bd=cX
goto ab
be:cZ= *_i32(a,uint32(d)+8)
if cZ!=0{goto bg
}
bh:Fn38023(m,d)
a=m.M
goto bf
bg:Fn38023(m,cZ)
a=m.M
goto bh
bb:p= *_i32(a,uint32(d))
f3= *_i32(a,uint32(d)+8)
be= *_i32(a,uint32(l0)+4)
if be==0{goto w
}
bf= *_i32(a,uint32(l0))
if bf==0{goto w
}
if uint32(be-1)<uint32(bf+p){goto w
}
f4= *_i32(a,uint32(l0)+8)
bg=bf
bh=f4
ac:if p!=0{goto bi
}
bj:f7= *_i32(a,uint32(l0)+8)
f8= *_i32(a,uint32(l0))
f9=0
*_u8(a,uint32(f7+f8+p))=uint8(f9)
ga= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=ga+p
gb= *_i32(a,uint32(d)+12)
c3=gb-1
*_i32(a,uint32(d)+12)=c3
if c3==0{goto bk
}
bl:goto Y
w:f5= *_i32(a,uint32(l0)+8)
c0=p+1024
R=Fn38025(m,f5,be+c0)
a=m.M
*_i32(a,uint32(l0)+8)=R
f6= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=f6+c0
c1= *_i32(a,uint32(l0))
if c1!=0{bg=c1
bh=R
goto ac
}
c2=0
*_u8(a,uint32(R))=uint8(c2)
bg=c2
bh=R
goto ac
bi:base.MemoryCopy(m,bg+bh,f3,p)
goto bj
bk:c4= *_i32(a,uint32(d)+8)
if c4!=0{goto bm
}
bn:Fn38023(m,d)
a=m.M
goto bl
bm:Fn38023(m,c4)
a=m.M
goto bn
s:gd= *_i32(a,uint32(l0)+8)
c5=1027
T=Fn38025(m,gd,bi+c5)
a=m.M
*_i32(a,uint32(l0)+8)=T
ge= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=ge+c5
c6= *_i32(a,uint32(l0))
if c6!=0{bk=T
bl=c6
goto X
}
c7=0
*_u8(a,uint32(T))=uint8(c7)
bk=T
bl=c7
goto X
q:gk= *_i32(a,uint32(l0)+8)
c8=1027
V=Fn38025(m,gk,bm+c8)
a=m.M
*_i32(a,uint32(l0)+8)=V
gl= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=gl+c8
c9= *_i32(a,uint32(l0))
if c9!=0{bo=V
bp=c9
goto V
}
da=0
*_u8(a,uint32(V))=uint8(da)
bo=V
bp=da
goto V
m:gs= *_i32(a,uint32(l0)+8)
dd=1025
Z=Fn38025(m,gs,bq+dd)
a=m.M
*_i32(a,uint32(l0)+8)=Z
gt= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=gt+dd
de= *_i32(a,uint32(l0))
if de!=0{bs=Z
bt=de
goto P
}
df=0
*_u8(a,uint32(Z))=uint8(df)
bs=Z
bt=df
goto P
Q:hA= *_i32(a,uint32(c)+72)
hB= *_i32(a,uint32(c)+68)
*_i32(a,uint32(b)+20)=hB
*_i32(a,uint32(b)+16)=hA+20
hC= *_i32(a,uint32(e)+20)
Fn9948(m,l0,hC,b+16)
a=m.M
hD=m.ExcPending
if hD!=0{goto a
}
goto aR
bo:hd=39
bG= *_i32(a,uint32(l0)+4)
if bG==0{goto x
}
bH= *_i32(a,uint32(l0))
if bH==0{goto x
}
ds=1
if uint32(bG-ds)<uint32(bH+ds){goto x
}
he= *_i32(a,uint32(l0)+8)
bI=he
bJ=bH
ad: *_u8(a,uint32(bI+bJ))=uint8(hd)
hh= *_i32(a,uint32(l0)+8)
hi= *_i32(a,uint32(l0))
dw=1
hj=0
*_u8(a,uint32(hh+hi+dw))=uint8(hj)
hk= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=hk+dw
dx= *_i32(a,uint32(c)+12)
r= *_i32(a,uint32(dx)+16)
bK= *_i32(a,uint32(l0)+4)
if bK==0{goto y
}
bL= *_i32(a,uint32(l0))
if bL==0{goto y
}
if uint32(bK-1)<uint32(r+bL){goto y
}
hl= *_i32(a,uint32(l0)+8)
bM=hl
bN=bL
ae:if r!=0{goto bp
}
bq:ho= *_i32(a,uint32(l0)+8)
hp= *_i32(a,uint32(l0))
hq=0
*_u8(a,uint32(ho+hp+r))=uint8(hq)
hr= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=hr+r
hs=39
bO= *_i32(a,uint32(l0)+4)
if bO==0{goto z
}
bP= *_i32(a,uint32(l0))
if bP==0{goto z
}
dB=1
if uint32(bO-dB)<uint32(bP+dB){goto z
}
ht= *_i32(a,uint32(l0)+8)
bQ=ht
bR=bP
af: *_u8(a,uint32(bQ+bR))=uint8(hs)
hw= *_i32(a,uint32(l0)+8)
hx= *_i32(a,uint32(l0))
dF=1
hy=0
*_u8(a,uint32(hw+hx+dF))=uint8(hy)
hz= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=hz+dF
goto Q
aO:if l1==0{goto bo
}
aa=23
bu= *_i32(a,uint32(l0)+4)
if bu==0{goto A
}
bv= *_i32(a,uint32(l0))
if bv==0{goto A
}
if uint32(bu-1)<uint32(aa+bv){goto A
}
gz= *_i32(a,uint32(l0)+8)
bw=gz
bx=bv
ag:base.MemoryCopy(m,bw+bx,int32(9576832),aa)
gC= *_i32(a,uint32(l0)+8)
gD= *_i32(a,uint32(l0))
gE=0
*_u8(a,uint32(gC+gD+aa))=uint8(gE)
gF= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=gF+aa
dj= *_i32(a,uint32(c)+12)
q= *_i32(a,uint32(dj)+16)
by= *_i32(a,uint32(l0)+4)
if by==0{goto B
}
bz= *_i32(a,uint32(l0))
if bz==0{goto B
}
if uint32(by-1)<uint32(q+bz){goto B
}
gG= *_i32(a,uint32(l0)+8)
bA=gG
bB=bz
ah:if q!=0{goto br
}
bs:gJ= *_i32(a,uint32(l0)+8)
gK= *_i32(a,uint32(l0))
gL=0
*_u8(a,uint32(gJ+gK+q))=uint8(gL)
gM= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=gM+q
ad=7
bC= *_i32(a,uint32(l0)+4)
if bC==0{goto C
}
bD= *_i32(a,uint32(l0))
if bD==0{goto C
}
if uint32(bC-1)<uint32(ad+bD){goto C
}
gN= *_i32(a,uint32(l0)+8)
bE=gN
bF=bD
ai:base.MemoryCopy(m,bE+bF,int32(9336468),ad)
gQ= *_i32(a,uint32(l0)+8)
gR= *_i32(a,uint32(l0))
gS=0
*_u8(a,uint32(gQ+gR+ad))=uint8(gS)
gT= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=gT+ad
goto aP
A:gA= *_i32(a,uint32(l0)+8)
dg=1047
ab=Fn38025(m,gA,bu+dg)
a=m.M
*_i32(a,uint32(l0)+8)=ab
gB= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=gB+dg
dh= *_i32(a,uint32(l0))
if dh!=0{bw=ab
bx=dh
goto ag
}
di=0
*_u8(a,uint32(ab))=uint8(di)
bw=ab
bx=di
goto ag
B:gH= *_i32(a,uint32(l0)+8)
dk=q+1024
ac=Fn38025(m,gH,by+dk)
a=m.M
*_i32(a,uint32(l0)+8)=ac
gI= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=gI+dk
dl= *_i32(a,uint32(l0))
if dl!=0{bA=ac
bB=dl
goto ah
}
dm=0
*_u8(a,uint32(ac))=uint8(dm)
bA=ac
bB=dm
goto ah
br:base.MemoryCopy(m,bA+bB,dj+20,q)
goto bs
C:gO= *_i32(a,uint32(l0)+8)
dn=1031
ae=Fn38025(m,gO,bC+dn)
a=m.M
*_i32(a,uint32(l0)+8)=ae
gP= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=gP+dn
do= *_i32(a,uint32(l0))
if do!=0{bE=ae
bF=do
goto ai
}
dp=0
*_u8(a,uint32(ae))=uint8(dp)
bE=ae
bF=dp
goto ai
R:g8= *_i32(a,uint32(c)+68)
*_i32(a,uint32(b)+32)=dq+20
g9= *_i32(a,uint32(b)+156)
*_i32(a,uint32(b)+36)=g9
*_i32(a,uint32(b)+40)=g8
ha= *_i32(a,uint32(e)+20)
Fn9948(m,l0,ha,b+32)
a=m.M
hb=m.ExcPending
if hb!=0{goto a
}
goto aQ
x:hf= *_i32(a,uint32(l0)+8)
dt=1025
af=Fn38025(m,hf,bG+dt)
a=m.M
*_i32(a,uint32(l0)+8)=af
hg= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=hg+dt
du= *_i32(a,uint32(l0))
if du!=0{bI=af
bJ=du
goto ad
}
dv=0
*_u8(a,uint32(af))=uint8(dv)
bI=af
bJ=dv
goto ad
y:hm= *_i32(a,uint32(l0)+8)
dy=r+1024
ag=Fn38025(m,hm,bK+dy)
a=m.M
*_i32(a,uint32(l0)+8)=ag
hn= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=hn+dy
dz= *_i32(a,uint32(l0))
if dz!=0{bM=ag
bN=dz
goto ae
}
dA=0
*_u8(a,uint32(ag))=uint8(dA)
bM=ag
bN=dA
goto ae
bp:base.MemoryCopy(m,bM+bN,dx+20,r)
goto bq
z:hu= *_i32(a,uint32(l0)+8)
dC=1025
ah=Fn38025(m,hu,bO+dC)
a=m.M
*_i32(a,uint32(l0)+8)=ah
hv= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=hv+dC
dD= *_i32(a,uint32(l0))
if dD!=0{bQ=ah
bR=dD
goto af
}
dE=0
*_u8(a,uint32(ah))=uint8(dE)
bQ=ah
bR=dE
goto af
aS:hI=int32(*(*uint8)(unsafe.Add(a,_consts[57])))
if hI&1!=0{goto S
}
goto aT
aU:s=Fn37997(m,ai)
a=m.M
bU= *_i32(a,uint32(l0)+4)
if bU==0{goto D
}
bV= *_i32(a,uint32(l0))
if bV==0{goto D
}
if uint32(bU-1)<uint32(s+bV){goto D
}
hK= *_i32(a,uint32(l0)+8)
bW=hK
bX=bV
aj:if s!=0{goto bt
}
bu:hN= *_i32(a,uint32(l0)+8)
hO= *_i32(a,uint32(l0))
hP=0
*_u8(a,uint32(hN+hO+s))=uint8(hP)
hQ= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=hQ+s
Fn38023(m,ai)
a=m.M
goto aV
D:hL= *_i32(a,uint32(l0)+8)
dH=s+1024
aj=Fn38025(m,hL,bU+dH)
a=m.M
*_i32(a,uint32(l0)+8)=aj
hM= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=hM+dH
dI= *_i32(a,uint32(l0))
if dI!=0{bW=aj
bX=dI
goto aj
}
dJ=0
*_u8(a,uint32(aj))=uint8(dJ)
bW=aj
bX=dJ
goto aj
bt:base.MemoryCopy(m,bW+bX,ai,s)
goto bu
aW:dR= -160
goto aX
aZ:d1=dM
goto a0
}
func Fn12913(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var bm,bn,bo,t,G,H,u,o,b,bp,bq,I,br,J,W,K int32
var v,w,X,Y,bs,Z,aa,ab,ac,ad,ae,L,c,d,af,ag int32
var bt,ah,ai,bu,aj,ak,bv,al,am,bw,an,ao,ap,x,bx,by int32
var y,bz,bA,bB,aq,bC,ar,bD,f,as,at,au,bE,N,bF,bG int32
var av,bH,bI,bJ,bK,O,bL,bM,bN,g,bO,P,bP,bQ,aw,bR int32
var ax,j,bS,z,A,n,bT,bU,ay,bV,bW,az,Q,aA,bX,aB int32
var aC,aD,aE,k,aF,aG,B,aH,aI,aJ,aK,R,aL,aM,aN,aO int32
var S,aP,aQ,aR,p,aS,aT,aU,bY,bZ,C,aV,aW,T,U,aX int32
var aY,aZ,a0,a1,e,a2,i,a3,a4,V,b0,b1,a5,a6,b2,b3 int32
var b4,q,a7,b5,a8,b6,b7,a9,r,ba,b8,bb,b9,bc,ca,cb int32
var bd,cc,cd,ce,D,E,be,cf,s,cg,bf,ch,ci,cj,ck,cl int32
var h,bg,cm,bh,bi,cn,co,cp,bj,cq,cr,cs,ct,F,cu,cv int32
var bk,bl,l int32
var cw,cx,cy,cz,cA,cB,cC,cD,cE int64
_,_,_=cl,cn,cr
bm=m.G0
bn=m.G4
if bm-bn<65536{goto m
}
bo=m.G0
t=bo-16
m.G0=t
*_i32(a,uint32(l0))=l1
G= *_i32(a,uint32(l0)+24)
H= *_i32(a,uint32(l0)+8)
u= *_i32(a,uint32(l0)+12)
o= *_i32(a,uint32(l0)+28)
if o==0{goto n
}
b=Fn13257(m,o)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
Fn13263(m,b)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
I=l0+48
br= *_i32(a,uint32(b)+16)
J= *_i32(a,uint32(b)+20)
W=br+J<<4
K=o&3
if K==0{goto o
}
v=W
w=I
X=K
p:cw= *_i64(a,uint32(w))
Y=8
bs= *_i32(a,uint32(w+Y))
*_i32(a,uint32(v+Y))=bs
*_i64(a,uint32(v))=cw
Z=16
aa=w+Z
ab=v+Z
ac=X-1
if ac!=0{v=ab
w=aa
X=ac
goto p
}
ad=ab
ae=aa
L=K+J
q:if 3<=uint32((o-1)&268435455){goto r
}
x=L
s: *_i32(a,uint32(b)+32)=0
*_i64(a,uint32(b)+40)=base.I64_extend_i32_u(x)
bx= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=x
by= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=by+(x-bx)
y=b
t:bz= *_i32(a,uint32(l0)+32)
*(*int32)(unsafe.Add(a,_consts[42]))=bz
bA= *_i32(a,uint32(u)+12)
bB= *_i32(a,uint32(u)+4)
if bB&16!=0{goto u
}
aq=256
v:bC= *_i32(a,uint32(bA+aq))
*_i32(a,uint32(l0)+12)=bC
*_i32(a,uint32(l0)+28)=2
ar= *_i32(a,uint32(u)+8)
*_i32(a,uint32(l0)+48)=ar
bD= *_i32(a,uint32(ar)+4)
if y!=0{goto w
}
f=23707240
x: *_i32(a,uint32(l0)+64)=f
if y!=0{goto y
}
as=7
z: *_i32(a,uint32(l0)+72)=as
if bD&64!=0{goto A
}
at=262
B: *_i32(a,uint32(l0)+56)=at
au=G&134217728
if au==0{goto e
}
bE= *_i32(a,uint32(f)+24)
if bE==0{goto C
}
bG= *_i32(a,uint32(f))
if uint32(bG)<2{goto D
}
av=Fn13279(m,f)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
*_i32(a,uint32(l0)+72)=775
*_i32(a,uint32(l0)+64)=av
bI=int32(*_u8(a,uint32(f)+4))
if bI&64!=0{O=av
goto f
}
bJ= *_i32(a,uint32(f))
*_i32(a,uint32(f))=bJ-1
bK= *_i32(a,uint32(l0)+64)
O=bK
f:bL= *_i32(a,uint32(l0)+44)
Fn13322(m,O,bL,1836)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
e:Fn13573(m,u)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
g= *_i32(a,uint32(l0)+12)
bO=int32(*_u8(a,uint32(g)))
if bO==2{goto E
}
*(*int32)(unsafe.Add(a,_consts[42]))=l0
if H!=0{goto F
}
q=t
G: *_i32(a,uint32(q)+8)=1
a7= *(*int32)(unsafe.Add(a,_consts[60]))
if a7!=0{goto H
}
b5= *_i32(a,uint32(g)+56)
a8=b5
I:m.T0[a8].(func(*base.Module,int32,int32))(m,l0,q)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
b7= *_i32(a,uint32(l0)+32)
*(*int32)(unsafe.Add(a,_consts[42]))=b7
a9= *_i32(a,uint32(l0)+28)
if a9!=0{goto J
}
K:if au!=0{goto L
}
M:if q!=t{goto g
}
Fn13803(m,q)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
g:D=1
E= *(*int32)(unsafe.Add(a,_consts[42]))
if E==0{l=D
goto b
}
be= *_i32(a,uint32(E)+12)
if be==0{l=D
goto b
}
cf=int32(*_u8(a,uint32(be)))
if cf==1{l=D
goto b
}
if G&131072!=0{l=D
goto b
}
if G&2097152==0{goto d
}
s= *_i32(a,uint32(l0)+16)
cg= *_i32(a,uint32(s))
bf=cg-1
*_i32(a,uint32(s))=bf
if bf==0{goto N
}
ci= *_i32(a,uint32(s)+4)
if ci&-1008!=0{goto d
}
Fn13207(m,s)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
d:ck=int32(*_u8(a,uint32(l0)+26))
if ck&4!=0{goto O
}
*(*int32)(unsafe.Add(a,_consts[61]))=l0
c:F= *_i32(a,uint32(E))
cu= *(*int32)(unsafe.Add(a,_consts[12]))
if cu!=0{goto P
}
l=F+28|1
b:m.G0=t+16
return l
m:base.Wasm_trap_unreachable()
for{}
n:y=0
goto t
a:return 0
o:ad=W
ae=I
L=J
goto q
r:c=ad
d=ae
af=L
Q:cx= *_i64(a,uint32(d))
ag=8
bt= *_i32(a,uint32(d+ag))
*_i32(a,uint32(c+ag))=bt
*_i64(a,uint32(c))=cx
ah=16
cy= *_i64(a,uint32(d+ah))
ai=24
bu= *_i32(a,uint32(d+ai))
*_i32(a,uint32(c+ai))=bu
*_i64(a,uint32(c+ah))=cy
aj=32
cz= *_i64(a,uint32(d+aj))
ak=40
bv= *_i32(a,uint32(d+ak))
*_i32(a,uint32(c+ak))=bv
*_i64(a,uint32(c+aj))=cz
al=48
cA= *_i64(a,uint32(d+al))
am=56
bw= *_i32(a,uint32(d+am))
*_i32(a,uint32(c+am))=bw
*_i64(a,uint32(c+al))=cA
an=af+4
ao= -64
ap=d-ao
if ap!=I+o<<4{c=c-ao
d=ap
af=an
goto Q
}
x=an
goto s
u:aq=260
goto v
w:f=y
goto x
y:as=775
goto z
A:at=6
goto B
C:N= *_i32(a,uint32(l0)+44)
bF= *_i32(a,uint32(N))
*_i32(a,uint32(N))=bF+1
*_i32(a,uint32(l0)+72)=775
*_i32(a,uint32(l0)+64)=N
goto e
D:O=f
goto f
E:P= *_i32(a,uint32(g)+36)
if P&1!=0{goto R
}
aw=P
S:if aw==0{goto T
}
U: *_i32(a,uint32(l0)+8)=H
*_i32(a,uint32(l0)+4)=0
ax= *_i32(a,uint32(g)+68)
*_i32(a,uint32(l0))=ax
j= *_i32(a,uint32(l0)+28)
bS= *_i32(a,uint32(g)+20)
if uint32(bS)<uint32(j){goto V
}
bZ=int32(*_u8(a,uint32(g)+5))
if bZ&1!=0{goto h
}
*_i32(a,uint32(l0))=ax+j*28
h:C= *_i32(a,uint32(g)+60)
if uint32(C)<=uint32(j){goto i
}
aV=l0+j<<4+48
aW=C-j
T=aW&7
if T!=0{goto W
}
a0=aV
a1=aW
X:if 4294967288<uint32(j-C){goto i
}
e=a0
a2=a1
Y:i=0
*_i32(a,uint32(e+120))=i
*_i32(a,uint32(e+104))=i
*_i32(a,uint32(e+88))=i
*_i32(a,uint32(e+72))=i
*_i32(a,uint32(e+56))=i
*_i32(a,uint32(e+40))=i
*_i32(a,uint32(e+24))=i
a3=8
*_i32(a,uint32(e+a3))=i
a4=a2-a3
if a4!=0{e=e+128
a2=a4
goto Y
}
i:V= *_i32(a,uint32(g)+36)
if V&1!=0{goto Z
}
a5=V
aa: *(*int32)(unsafe.Add(a,_consts[42]))=l0
*_i32(a,uint32(l0)+40)=a5
a6= *(*int32)(unsafe.Add(a,_consts[62]))
if a6==8755{goto ab
}
b3= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=b3|131072
m.T0[a6].(func(*base.Module,int32))(m,l0)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
goto g
R:bP= *(*int32)(unsafe.Add(a,_consts[63]))
bQ= *_i32(a,uint32(bP+P))
aw=bQ
goto S
T:Fn12102(m,g)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
goto U
V:z= *_i32(a,uint32(l0)+28)
A= *_i32(a,uint32(l0)+12)
n= *_i32(a,uint32(A)+20)
bT=int32(*_u8(a,uint32(A)+5))
if bT&1==0{goto ac
}
ad:ay=z<<4
bV= *_i32(a,uint32(A)+44)
bW= *_i32(a,uint32(A)+60)
az=bV+bW
if n==az{goto ae
}
aC=l0+ay
aD=(az-n)<<4
if n+1==z{goto af
}
aE=z-n
k=aC
aF=0
aG=aE& -2
ag:B=k+aD
aH=40
aI=k+aH
aJ= *_i32(a,uint32(aI))
*_i32(a,uint32(B+aH))=aJ
aK=0
*_i32(a,uint32(aI))=aK
R=32
cB= *_i64(a,uint32(k+R))
*_i64(a,uint32(B+R))=cB
aL=24
aM=k+aL
aN= *_i32(a,uint32(aM))
*_i32(a,uint32(B+aL))=aN
aO=16
cC= *_i64(a,uint32(k+aO))
*_i64(a,uint32(B+aO))=cC
*_i32(a,uint32(aM))=aK
S=aN|(aF|aJ)
aP=k-R
aQ=aG-2
if aQ!=0{k=aP
aF=S
aG=aQ
goto ag
}
if aE&1==0{aU=S
goto ah
}
aR=S
p=aP+32
ai:aS=aD+p
aT= *_i32(a,uint32(p)+8)
*_i32(a,uint32(aS)+8)=aT
cD= *_i64(a,uint32(p))
*_i64(a,uint32(aS))=cD
*_i32(a,uint32(p)+8)=0
aU=aR|aT
ah:if aU&65280==0{goto j
}
aj:bY= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=bY|524288
j:goto h
ac:bU= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=bU+n*28
goto ad
ae:Q=l0+ay+41
aA=n-z
ak:bX=int32(*_u8(a,uint32(Q)))
if bX!=0{goto aj
}
aB=aA+1
if aB!=0{Q=Q-16
aA=aB
goto ak
}
goto j
af:aR=0
p=aC+32
goto ai
W:U=aV
aX=T
al: *_i32(a,uint32(U+8))=0
aY=U+16
aZ=aX-1
if aZ!=0{U=aY
aX=aZ
goto al
}
a0=aY
a1=C-j-T
goto X
Z:b0= *(*int32)(unsafe.Add(a,_consts[63]))
b1= *_i32(a,uint32(b0+V))
a5=b1
goto aa
ab:b2= *_i32(a,uint32(l0))
l=b2|1
goto b
F:q=H
goto G
H:a8=a7
goto I
J:r=l0+48
ba=a9
am:b8=int32(*_u8(a,uint32(r+9)))
if b8==0{goto k
}
bb= *_i32(a,uint32(r))
b9= *_i32(a,uint32(bb))
bc=b9-1
*_i32(a,uint32(bb))=bc
if bc!=0{goto k
}
ca= *_i32(a,uint32(r))
Fn13802(m,ca)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
k:bd=ba-1
if bd!=0{r=r+16
ba=bd
goto am
}
goto K
L:cc= *_i32(a,uint32(l0)+44)
Fn12107(m,cc)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
goto M
N:Fn13596(m,s)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
goto d
O:cl=28089384
h= *(*int32)(unsafe.Add(a,_consts[64]))
bg= *_i32(a,uint32(h)+8)
*(*int32)(unsafe.Add(a,_consts[64]))=bg
cE= *_i64(a,uint32(bg))
*(*int64)(unsafe.Add(a,_consts[61]))=cE
cm= *_i32(a,uint32(h)+4)
bh=cm-h
if bh==16384{goto an
}
bj= *(*int32)(unsafe.Add(a,_consts[65]))
if 31<uint32(bj){goto l
}
cq= *(*int32)(unsafe.Add(a,_consts[66]))
if bh!=cq{goto l
}
cr=28090640
cs= *(*int32)(unsafe.Add(a,_consts[67]))
*_i32(a,uint32(h)+8)=cs
*(*int32)(unsafe.Add(a,_consts[65]))=bj+1
*(*int32)(unsafe.Add(a,_consts[67]))=h
goto c
an:bi= *(*int32)(unsafe.Add(a,_consts[68]))
if uint32(bi)<=31{goto ao
}
Fn11415(m,h)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
goto c
ao:cn=28090648
co= *(*int32)(unsafe.Add(a,_consts[69]))
*_i32(a,uint32(h)+8)=co
*(*int32)(unsafe.Add(a,_consts[68]))=bi+1
*(*int32)(unsafe.Add(a,_consts[69]))=h
goto c
l:Fn11415(m,h)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
goto c
P:cv=int32(*_u8(a,uint32(F)+24))
if cv!=149{goto ap
}
bl=F
aq:l=bl|1
goto b
ap: *(*int32)(unsafe.Add(a,_consts[49]))=F
bk=28089832
*_i32(a,uint32(E))=bk
bl=bk
goto aq
}
func Fn14868(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var ag,bm,u,h,c,bn,I,bo,ah,J,v,w,bp,x,o,y int32
var ai,aj,ak,al,K,am,bq,an,ao,L,ap,aq,br,bs,N,O int32
var i,ar,as,at,au,av,aw,P,bt,z,ax,ay,az,A,Q,R int32
var bu,bv,p,aA,aB,aC,S,aD,bw,aE,aF,T,aG,aH,aI,bx int32
var q,by,U,aJ,d,V,aK,aL,e,f,bz,aM,b,g,B,C int32
var bA,aN,D,W,bB,aO,bC,aP,bD,aQ,bE,aR,bF,aS,bG,aT int32
var aU,aV,aW,aX,aY,aZ,X,r,a0,a1,a2,Y,E,s,a3,a4 int32
var a5,Z,a6,a7,a8,a9,aa,j,ab,ac,ba,bH,bI,bb,bc,F int32
var bd,ad,be,bf,bg,k,t,bJ,bK,bh,l,ae,bL,bM,bi,n int32
var G,bj,af int32
var bk,bN,bO,bP,bQ,bR,bS,bT,bU,bV,bW,bX,bY,H,bl int64
ag=0
bm=m.G0
u=bm-256
m.G0=u
h= *_i32(a,uint32(l0)+4)
c=l1-h
bn= *_i32(a,uint32(l0)+184)
I= *_i32(a,uint32(l0)+16)
bo= *_i32(a,uint32(l0)+24)
ah= *_i32(a,uint32(l0)+196)
bk= *_i64(a,uint32(l0)+80)
J= *_i32(a,uint32(l0)+36)
v= *_i32(a,uint32(l0)+40)
w= *_i32(a,uint32(l0)+92)
bp= *_i32(a,uint32(l0)+220)
if bp==ag{goto h
}
*_i32(a,uint32(l0)+28)=c
bY= *_i64(a,uint32(l1))
q=base.I32_wrap_i64(int64(uint64(bY*-3523014627271114752^bk)>>(uint(base.I64_extend_i32_u(56-J))%64)))
i:by= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(l0)+88)=by+q
U=3
aJ=int32(uint32(q)>>(uint(U)%32))&536870880
d=v+aJ
V=int32(*_u8(a,uint32(d)))
aK=w+aJ<<2
aL=0
e=16843009
f=q&255*e
bz= *_i32(a,uint32(d)+28)
aM=f^bz
b= -2139062144
g=2113665
B=24
C=240
bA= *_i32(a,uint32(d)+24)
aN=bA^f
D=28
W=8
bB= *_i32(a,uint32(d)+20)
aO=bB^f
bC= *_i32(a,uint32(d)+16)
aP=bC^f
bD= *_i32(a,uint32(d)+12)
aQ=bD^f
bE= *_i32(a,uint32(d)+8)
aR=bE^f
bF= *_i32(a,uint32(d)+4)
aS=bF^f
bG= *_i32(a,uint32(d))
aT=bG^f
aU=(((int32(uint32((aM|b-e|aM)&b*g)>>(uint(B)%32))&C|int32(uint32((aN|b-e|aN)&b*g)>>(uint(D)%32)))<<(uint(W)%32)|int32(uint32((aO|b-e|aO)&b*g)>>(uint(B)%32))&C|int32(uint32((aP|b-e|aP)&b*g)>>(uint(D)%32)))<<(uint(W)%32)|int32(uint32((aQ|b-e|aQ)&b*g)>>(uint(B)%32))&C|int32(uint32((aR|b-e|aR)&b*g)>>(uint(D)%32)))<<(uint(W)%32)|int32(uint32((aS|b-e|aS)&b*g)>>(uint(B)%32))&C|int32(uint32((aT|b-e|aT)&b*g)>>(uint(D)%32))
if aU== -1{s=aL
goto a
}
aV=int32(1)<<(uint(bn)%32)
if uint32(aV)<uint32(c-I){goto j
}
aW=I
k:if bo!=0{goto l
}
aX=aW
m:aY=5
if uint32(aY)<=uint32(ah){goto n
}
aZ=ah
o:X=int32(1)<<(uint(aZ)%32)
r=aL
H=base.I64_extend_i32_u(base.I32_rotr(aU^-1,V))
p:a0=(base.I32_wrap_i64(base.I64_ctz(H))+V)&31
if a0!=0{goto q
}
Y=X
E=r
r:bl=(H-1)&H
if bl==0{s=E
goto a
}
if Y!=0{X=Y
r=E
H=bl
goto p
}
s=E
a:a3=31
a4=(V-1)&a3
if a4!=0{goto s
}
a5=a3
t:Z=a5+a4
*_u8(a,uint32(d))=uint8(Z)
*_u8(a,uint32(Z+d))=uint8(q)
a6= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=a6+1
*_i32(a,uint32(aK+Z<<2))=a6
if s==0{af=U
goto b
}
a7=4
a8=3
a9=l2-a8
aa=0
j=U
u:ab= *_i32(a,uint32(u+aa<<2))
ac=h+ab
ba=3
bH= *_i32(a,uint32(ac+j-ba))
bI= *_i32(a,uint32(l1+j-ba))
if bH!=bI{G=j
goto c
}
if uint32(a9)<=uint32(l1){goto v
}
bb= *_i32(a,uint32(ac))
bc= *_i32(a,uint32(l1))
if bb==bc{goto w
}
n=int32(uint32(base.I32_ctz(bc^bb))>>3)
d:if uint32(n)<=uint32(j){G=j
goto c
}
*_i32(a,uint32(l3))=c+a8-ab
if l1+n==l2{af=n
goto b
}
G=n
c:bj=aa+1
if bj!=s{aa=bj
j=G
goto u
}
af=G
b:m.G0=u+256
return af
h:x=l0+44
o= *_i32(a,uint32(l0)+28)
if uint32(c-o)<385{goto x
}
if uint32(o)<=4294967199{goto y
}
N=w
O=v
z:i=c-32
ar=8
as=1
at=l1+as
au=i+h
av=at-au+as
if uint32(ar)<=uint32(av){goto A
}
aw=av
B:if uint32(au)<=uint32(at){goto C
}
P=0
D:if uint32(i+P)<=uint32(i){A=i
Q=N
R=O
goto e
}
bt= *_i32(a,uint32(l0)+36)
bQ= *_i64(a,uint32(l0)+80)
z=i
ax=P
E:bR= *_i64(a,uint32(z+h))
bS=int64(uint64(bR*-3523014627271114752^bQ)>>(uint(base.I64_extend_i32_u(56-bt))%64))
*_u32(a,uint32(x+z&7<<2))=uint32(bS)
ay=1
az=ax-ay
if az!=0{z=z+ay
ax=az
goto E
}
A=i
Q=N
R=O
e:if uint32(A)<uint32(c){goto F
}
G: *_i32(a,uint32(l0)+28)=c
aI=x+c&7<<2
bx= *_i32(a,uint32(aI))
bW= *_i64(a,uint32(c+h)+8)
bX=int64(uint64(bW*-3523014627271114752^bk)>>(uint(base.I64_extend_i32_u(56-J))%64))
*_u32(a,uint32(aI))=uint32(bX)
q=bx
goto i
x:A=o
Q=w
R=v
goto e
y:y=ag
H:ai=o+y
aj=x+ai&7<<2
ak= *_i32(a,uint32(aj))
bN= *_i64(a,uint32(l0)+80)
bO= *_i64(a,uint32(y+(o+h+8)))
bP=int64(uint64(bN^bO*-3523014627271114752)>>(uint(base.I64_extend_i32_u(56-J))%64))
*_u32(a,uint32(aj))=uint32(bP)
al=int32(uint32(ak)>>3)&536870880
K=v+al
am=31
bq=int32(*_u8(a,uint32(K)))
an=(bq-1)&am
if an!=0{goto I
}
ao=am
J:L=ao+an
*_u8(a,uint32(K))=uint8(L)
*_u8(a,uint32(L+K))=uint8(ak)
ap=2
*_i32(a,uint32(w+al<<(uint(ap)%32)+L<<(uint(ap)%32)))=ai
aq=y+1
if aq!=96{y=aq
goto H
}
br= *_i32(a,uint32(l0)+40)
bs= *_i32(a,uint32(l0)+92)
N=bs
O=br
goto z
I:ao=0
goto J
A:aw=ar
goto B
C:P=aw
goto D
F:bu= *_i32(a,uint32(l0)+4)
bv= *_i32(a,uint32(l0)+36)
p=A
K:aA=x+p&7<<2
aB= *_i32(a,uint32(aA))
bT= *_i64(a,uint32(l0)+80)
bU= *_i64(a,uint32(p+(bu+8)))
bV=int64(uint64(bT^bU*-3523014627271114752)>>(uint(base.I64_extend_i32_u(56-bv))%64))
*_u32(a,uint32(aA))=uint32(bV)
aC=int32(uint32(aB)>>3)&536870880
S=R+aC
aD=31
bw=int32(*_u8(a,uint32(S)))
aE=(bw-1)&aD
if aE!=0{goto L
}
aF=aD
M:T=aF+aE
*_u8(a,uint32(S))=uint8(T)
*_u8(a,uint32(S+T))=uint8(aB)
aG=2
*_i32(a,uint32(Q+aC<<(uint(aG)%32)+T<<(uint(aG)%32)))=p
aH=p+1
if uint32(aH)<uint32(c){p=aH
goto K
}
goto G
L:aF=0
goto M
j:aW=c-aV
goto k
l:aX=I
goto m
n:aZ=aY
goto o
q:a1= *_i32(a,uint32(aK+a0<<2))
if uint32(a1)<uint32(aX){s=r
goto a
}
*_i32(a,uint32(u+r<<2))=a1
a2=1
Y=X-a2
E=r+a2
goto r
s:a5=0
goto t
f:if uint32(l2-1)<=uint32(k){l=k
ae=t
goto g
}
bJ=int32(*_u16(a,uint32(t)))
bK=int32(*_u16(a,uint32(k)))
if bJ!=bK{l=k
ae=t
goto g
}
bh=2
l=k+bh
ae=t+bh
g:if uint32(l)<uint32(l2){goto N
}
bi=l
O:n=bi-l1
goto d
v:k=l1
t=ac
goto f
w:F=0
P:bd=F+(ab+(h+a7))
ad=F+(l1+a7)
if uint32(a9)<=uint32(ad){k=ad
t=bd
goto f
}
be=F+4
bf= *_i32(a,uint32(bd))
bg= *_i32(a,uint32(ad))
if bf==bg{F=be
goto P
}
n=int32(uint32(base.I32_ctz(bg^bf))>>3)+be
goto d
N:bL=int32(*_u8(a,uint32(ae)))
bM=int32(*_u8(a,uint32(l)))
bi=l+base.B2i32(bL==bM)
goto O
}
func Fn14871(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var ag,bm,u,h,c,bn,I,bo,ah,J,v,w,bp,x,o,y int32
var ai,aj,ak,al,K,am,bq,an,ao,L,ap,aq,br,bs,N,O int32
var i,ar,as,at,au,av,aw,P,bt,z,ax,ay,az,A,Q,R int32
var bu,bv,p,aA,aB,aC,S,aD,bw,aE,aF,T,aG,aH,aI,bx int32
var q,by,U,aJ,d,V,aK,aL,e,f,bz,aM,b,g,B,C int32
var bA,aN,D,W,bB,aO,bC,aP,bD,aQ,bE,aR,bF,aS,bG,aT int32
var aU,aV,aW,aX,aY,aZ,X,r,a0,a1,a2,Y,E,s,a3,a4 int32
var a5,Z,a6,a7,a8,a9,aa,j,ab,ac,ba,bH,bI,bb,bc,F int32
var bd,ad,be,bf,bg,k,t,bJ,bK,bh,l,ae,bL,bM,bi,n int32
var G,bj,af int32
var bk,bN,bO,bP,bQ,bR,bS,bT,bU,bV,bW,bX,bY,H,bl int64
ag=0
bm=m.G0
u=bm-256
m.G0=u
h= *_i32(a,uint32(l0)+4)
c=l1-h
bn= *_i32(a,uint32(l0)+184)
I= *_i32(a,uint32(l0)+16)
bo= *_i32(a,uint32(l0)+24)
ah= *_i32(a,uint32(l0)+196)
bk= *_i64(a,uint32(l0)+80)
J= *_i32(a,uint32(l0)+36)
v= *_i32(a,uint32(l0)+40)
w= *_i32(a,uint32(l0)+92)
bp= *_i32(a,uint32(l0)+220)
if bp==ag{goto h
}
*_i32(a,uint32(l0)+28)=c
bY= *_i64(a,uint32(l1))
q=base.I32_wrap_i64(int64(uint64(bY*-3523014627193847808^bk)>>(uint(base.I64_extend_i32_u(56-J))%64)))
i:by= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(l0)+88)=by+q
U=3
aJ=int32(uint32(q)>>(uint(U)%32))&536870880
d=v+aJ
V=int32(*_u8(a,uint32(d)))
aK=w+aJ<<2
aL=0
e=16843009
f=q&255*e
bz= *_i32(a,uint32(d)+28)
aM=f^bz
b= -2139062144
g=2113665
B=24
C=240
bA= *_i32(a,uint32(d)+24)
aN=bA^f
D=28
W=8
bB= *_i32(a,uint32(d)+20)
aO=bB^f
bC= *_i32(a,uint32(d)+16)
aP=bC^f
bD= *_i32(a,uint32(d)+12)
aQ=bD^f
bE= *_i32(a,uint32(d)+8)
aR=bE^f
bF= *_i32(a,uint32(d)+4)
aS=bF^f
bG= *_i32(a,uint32(d))
aT=bG^f
aU=(((int32(uint32((aM|b-e|aM)&b*g)>>(uint(B)%32))&C|int32(uint32((aN|b-e|aN)&b*g)>>(uint(D)%32)))<<(uint(W)%32)|int32(uint32((aO|b-e|aO)&b*g)>>(uint(B)%32))&C|int32(uint32((aP|b-e|aP)&b*g)>>(uint(D)%32)))<<(uint(W)%32)|int32(uint32((aQ|b-e|aQ)&b*g)>>(uint(B)%32))&C|int32(uint32((aR|b-e|aR)&b*g)>>(uint(D)%32)))<<(uint(W)%32)|int32(uint32((aS|b-e|aS)&b*g)>>(uint(B)%32))&C|int32(uint32((aT|b-e|aT)&b*g)>>(uint(D)%32))
if aU== -1{s=aL
goto a
}
aV=int32(1)<<(uint(bn)%32)
if uint32(aV)<uint32(c-I){goto j
}
aW=I
k:if bo!=0{goto l
}
aX=aW
m:aY=5
if uint32(aY)<=uint32(ah){goto n
}
aZ=ah
o:X=int32(1)<<(uint(aZ)%32)
r=aL
H=base.I64_extend_i32_u(base.I32_rotr(aU^-1,V))
p:a0=(base.I32_wrap_i64(base.I64_ctz(H))+V)&31
if a0!=0{goto q
}
Y=X
E=r
r:bl=(H-1)&H
if bl==0{s=E
goto a
}
if Y!=0{X=Y
r=E
H=bl
goto p
}
s=E
a:a3=31
a4=(V-1)&a3
if a4!=0{goto s
}
a5=a3
t:Z=a5+a4
*_u8(a,uint32(d))=uint8(Z)
*_u8(a,uint32(Z+d))=uint8(q)
a6= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=a6+1
*_i32(a,uint32(aK+Z<<2))=a6
if s==0{af=U
goto b
}
a7=4
a8=3
a9=l2-a8
aa=0
j=U
u:ab= *_i32(a,uint32(u+aa<<2))
ac=h+ab
ba=3
bH= *_i32(a,uint32(ac+j-ba))
bI= *_i32(a,uint32(l1+j-ba))
if bH!=bI{G=j
goto c
}
if uint32(a9)<=uint32(l1){goto v
}
bb= *_i32(a,uint32(ac))
bc= *_i32(a,uint32(l1))
if bb==bc{goto w
}
n=int32(uint32(base.I32_ctz(bc^bb))>>3)
d:if uint32(n)<=uint32(j){G=j
goto c
}
*_i32(a,uint32(l3))=c+a8-ab
if l1+n==l2{af=n
goto b
}
G=n
c:bj=aa+1
if bj!=s{aa=bj
j=G
goto u
}
af=G
b:m.G0=u+256
return af
h:x=l0+44
o= *_i32(a,uint32(l0)+28)
if uint32(c-o)<385{goto x
}
if uint32(o)<=4294967199{goto y
}
N=w
O=v
z:i=c-32
ar=8
as=1
at=l1+as
au=i+h
av=at-au+as
if uint32(ar)<=uint32(av){goto A
}
aw=av
B:if uint32(au)<=uint32(at){goto C
}
P=0
D:if uint32(i+P)<=uint32(i){A=i
Q=N
R=O
goto e
}
bt= *_i32(a,uint32(l0)+36)
bQ= *_i64(a,uint32(l0)+80)
z=i
ax=P
E:bR= *_i64(a,uint32(z+h))
bS=int64(uint64(bR*-3523014627193847808^bQ)>>(uint(base.I64_extend_i32_u(56-bt))%64))
*_u32(a,uint32(x+z&7<<2))=uint32(bS)
ay=1
az=ax-ay
if az!=0{z=z+ay
ax=az
goto E
}
A=i
Q=N
R=O
e:if uint32(A)<uint32(c){goto F
}
G: *_i32(a,uint32(l0)+28)=c
aI=x+c&7<<2
bx= *_i32(a,uint32(aI))
bW= *_i64(a,uint32(c+h)+8)
bX=int64(uint64(bW*-3523014627193847808^bk)>>(uint(base.I64_extend_i32_u(56-J))%64))
*_u32(a,uint32(aI))=uint32(bX)
q=bx
goto i
x:A=o
Q=w
R=v
goto e
y:y=ag
H:ai=o+y
aj=x+ai&7<<2
ak= *_i32(a,uint32(aj))
bN= *_i64(a,uint32(l0)+80)
bO= *_i64(a,uint32(y+(o+h+8)))
bP=int64(uint64(bN^bO*-3523014627193847808)>>(uint(base.I64_extend_i32_u(56-J))%64))
*_u32(a,uint32(aj))=uint32(bP)
al=int32(uint32(ak)>>3)&536870880
K=v+al
am=31
bq=int32(*_u8(a,uint32(K)))
an=(bq-1)&am
if an!=0{goto I
}
ao=am
J:L=ao+an
*_u8(a,uint32(K))=uint8(L)
*_u8(a,uint32(L+K))=uint8(ak)
ap=2
*_i32(a,uint32(w+al<<(uint(ap)%32)+L<<(uint(ap)%32)))=ai
aq=y+1
if aq!=96{y=aq
goto H
}
br= *_i32(a,uint32(l0)+40)
bs= *_i32(a,uint32(l0)+92)
N=bs
O=br
goto z
I:ao=0
goto J
A:aw=ar
goto B
C:P=aw
goto D
F:bu= *_i32(a,uint32(l0)+4)
bv= *_i32(a,uint32(l0)+36)
p=A
K:aA=x+p&7<<2
aB= *_i32(a,uint32(aA))
bT= *_i64(a,uint32(l0)+80)
bU= *_i64(a,uint32(p+(bu+8)))
bV=int64(uint64(bT^bU*-3523014627193847808)>>(uint(base.I64_extend_i32_u(56-bv))%64))
*_u32(a,uint32(aA))=uint32(bV)
aC=int32(uint32(aB)>>3)&536870880
S=R+aC
aD=31
bw=int32(*_u8(a,uint32(S)))
aE=(bw-1)&aD
if aE!=0{goto L
}
aF=aD
M:T=aF+aE
*_u8(a,uint32(S))=uint8(T)
*_u8(a,uint32(S+T))=uint8(aB)
aG=2
*_i32(a,uint32(Q+aC<<(uint(aG)%32)+T<<(uint(aG)%32)))=p
aH=p+1
if uint32(aH)<uint32(c){p=aH
goto K
}
goto G
L:aF=0
goto M
j:aW=c-aV
goto k
l:aX=I
goto m
n:aZ=aY
goto o
q:a1= *_i32(a,uint32(aK+a0<<2))
if uint32(a1)<uint32(aX){s=r
goto a
}
*_i32(a,uint32(u+r<<2))=a1
a2=1
Y=X-a2
E=r+a2
goto r
s:a5=0
goto t
f:if uint32(l2-1)<=uint32(k){l=k
ae=t
goto g
}
bJ=int32(*_u16(a,uint32(t)))
bK=int32(*_u16(a,uint32(k)))
if bJ!=bK{l=k
ae=t
goto g
}
bh=2
l=k+bh
ae=t+bh
g:if uint32(l)<uint32(l2){goto N
}
bi=l
O:n=bi-l1
goto d
v:k=l1
t=ac
goto f
w:F=0
P:bd=F+(ab+(h+a7))
ad=F+(l1+a7)
if uint32(a9)<=uint32(ad){k=ad
t=bd
goto f
}
be=F+4
bf= *_i32(a,uint32(bd))
bg= *_i32(a,uint32(ad))
if bf==bg{F=be
goto P
}
n=int32(uint32(base.I32_ctz(bg^bf))>>3)+be
goto d
N:bL=int32(*_u8(a,uint32(ae)))
bM=int32(*_u8(a,uint32(l)))
bi=l+base.B2i32(bL==bM)
goto O
}
func Fn14913(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var cH,n,a0,a1,b,o,e,g,a2,O,cI,a3,ax,a4,P,cJ int32
var ag,a5,a6,a7,c,p,d,ah,ai,ay,a8,cK,a9,Q,ba,cL int32
var cM,bb,az,cN,k,R,aA,bc,aj,bd,be,bf,v,bg,bh,bi int32
var bj,bk,S,w,cO,cP,bl,aB,x,cQ,cR,bm,q,ak,bn,bo int32
var bp,bq,br,y,bs,bt,bu,bv,bw,T,z,cS,cT,bx,aC,A int32
var cU,cV,by,aD,bz,cW,cX,cY,B,bA,U,bB,al,cZ,aE,aF int32
var V,am,aG,c0,c1,bC,bD,bE,aH,aI,an,j,ao,ap,aJ,r int32
var s,aq,C,W,bF,bG,bH,bI,bJ,bK,D,X,bL,bM,bN,bO int32
var E,aK,bP,aL,aM,bQ,c2,aN,bR,bS,bT,bU,bV,h,i,c3 int32
var bW,c4,bX,c5,bY,c6,bZ,c7,b0,c8,b1,c9,b2,da,b3,b4 int32
var db,aO,dc,dd,de,t,b5,df,b6,ar,dg,f,aP,b7,aQ,F int32
var aR,as,aS,at,aT,b8,dh,b9,Y,di,dj,ca,aU,dk,cb,l int32
var Z,aV,cc,au,cd,ce,cf,G,cg,ch,ci,cj,ck,aa,H,dl int32
var dm,cl,aW,I,dn,do,cm,u,av,cn,co,cp,cq,cr,J,cs int32
var ct,cu,cv,cw,ab,K,dp,dq,cx,aX,L,dr,ds,cy,aY,aZ int32
var cz,dt,N,cA,du,cB,dv,cC,aw,ac,ad,ae,af,cD,cE,cF int32
var cG int32
var dw,dx,dy,dz,dA,dB,dC,dD,dE,dF,dG,dH,dI,dJ,dK,dL int64
_,_,_=cM,cZ,dj
cH=m.G0
n=cH-16
m.G0=n
a0= *_i32(a,uint32(l2)+4)
a1= *_i32(a,uint32(l2))
*_i32(a,uint32(l0)+220)=0
b=l3+l4
o= *_i32(a,uint32(l0)+4)
e= *_i32(a,uint32(l0)+12)
g=o+e
a2=base.B2i32(l3==g)
if a2<l4-8{goto u
}
cD=l3
cE=a1
cF=a0
v: *_i32(a,uint32(l2)+4)=cF
*_i32(a,uint32(l2))=cE
m.G0=n+16
return b-cD
u:O= *_i32(a,uint32(l0)+8)
cI= *_i32(a,uint32(l0)+16)
a3=e+O
ax=b-8
a4=1
P=b-32
cJ= *_i32(a,uint32(l0)+184)
ag=a4<<(uint(cJ)%32)
a5=4
a6= *_i32(a,uint32(l0)+200)
if uint32(a6)<=uint32(a5){goto w
}
a7=a6
x:c=l3
p=a1
d=l3+a2
ah=a0
y:ai=d+(a4-o)
ay= *_i32(a,uint32(l0)+16)
if uint32(ag)<uint32(ai-ay){goto z
}
a8=ay
A:cK= *_i32(a,uint32(l0)+24)
if cK!=0{goto B
}
a9=a8
C:if uint32(ai-a9)<uint32(p){goto a
}
Q=ai-p
if 4294967292<uint32(Q-e){goto a
}
ba=d+1
cL= *_i32(a,uint32(ba))
cM=base.B2i32(uint32(Q)<uint32(e))
if uint32(Q)<uint32(e){goto D
}
bb=o
E:az=bb+Q
cN= *_i32(a,uint32(az))
if cL!=cN{goto a
}
k=d+5
R=az+4
if uint32(Q)<uint32(e){goto F
}
aA=b
G:bc=k+(aA-R)
if uint32(bc)<uint32(b){goto H
}
aj=b
I:bd=aj-3
if uint32(k)<uint32(bd){goto J
}
S=R
w=k
K:if uint32(aj-1)<=uint32(w){aB=S
x=w
goto g
}
cO=int32(*_u16(a,uint32(S)))
cP=int32(*_u16(a,uint32(w)))
if cO!=cP{aB=S
x=w
goto g
}
bl=2
aB=S+bl
x=w+bl
g:if uint32(x)<uint32(aj){goto L
}
bm=x
M:q=bm-k
h:if aA==q+R{goto N
}
bz=q
O:an=bz+4
j=ba
ao=p
ap=ah
aJ=1
i:r=j-c
s= *_i32(a,uint32(l1)+12)
if uint32(j)<=uint32(P){goto P
}
if uint32(c)<=uint32(P){goto Q
}
E=c
aK=s
R:if uint32(j)<=uint32(E){goto b
}
bP=(j-E)&7
if bP==0{goto S
}
aL=aK
aM=E
bQ=bP
T:c2=int32(*_u8(a,uint32(aM)))
*_u8(a,uint32(aL))=uint8(c2)
aN=1
bR=aL+aN
bS=aM+aN
bT=bQ-aN
if bT!=0{aL=bR
aM=bS
bQ=bT
goto T
}
bU=bR
bV=bS
U:if 4294967288<uint32(E-j){goto b
}
h=bU
i=bV
V:c3=int32(*_u8(a,uint32(i)))
*_u8(a,uint32(h))=uint8(c3)
bW=1
c4=int32(*_u8(a,uint32(i+bW)))
*_u8(a,uint32(h+bW))=uint8(c4)
bX=2
c5=int32(*_u8(a,uint32(i+bX)))
*_u8(a,uint32(h+bX))=uint8(c5)
bY=3
c6=int32(*_u8(a,uint32(i+bY)))
*_u8(a,uint32(h+bY))=uint8(c6)
bZ=4
c7=int32(*_u8(a,uint32(i+bZ)))
*_u8(a,uint32(h+bZ))=uint8(c7)
b0=5
c8=int32(*_u8(a,uint32(i+b0)))
*_u8(a,uint32(h+b0))=uint8(c8)
b1=6
c9=int32(*_u8(a,uint32(i+b1)))
*_u8(a,uint32(h+b1))=uint8(c9)
b2=7
da=int32(*_u8(a,uint32(i+b2)))
*_u8(a,uint32(h+b2))=uint8(da)
b3=8
b4=i+b3
if b4!=j{h=h+b3
i=b4
goto V
}
b:db= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=db+r
aO= *_i32(a,uint32(l1)+4)
if uint32(r)<65536{t=aO
goto j
}
*_i32(a,uint32(l1)+36)=1
dc= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(aO-dc)>>3
t=aO
j: *_i32(a,uint32(t))=aJ
*_u16(a,uint32(t)+4)=uint16(r)
b5=an-3
if 65536<=uint32(b5){goto W
}
X: *_u16(a,uint32(t)+6)=uint16(b5)
b6=t+8
*_i32(a,uint32(l1)+4)=b6
ar=an+j
dg= *_i32(a,uint32(l0)+220)
if dg!=0{goto Y
}
Z:if uint32(ax)<uint32(ar){goto aa
}
aP=ar
aQ=b6
aR=ap
aS=ao
f=aP
b7=aQ
F=aR
as=aS
ab:at=f-o
aT= *_i32(a,uint32(l0)+16)
if uint32(ag)<uint32(at-aT){goto ac
}
b8=aT
ad:dh= *_i32(a,uint32(l0)+24)
if dh!=0{goto ae
}
b9=b8
af:if uint32(at-b9)<uint32(F){goto c
}
Y=at-F
if 4294967292<uint32(Y-e){goto c
}
di= *_i32(a,uint32(f))
dj=base.B2i32(uint32(Y)<uint32(e))
if uint32(Y)<uint32(e){goto ag
}
ca=o
ah:aU=ca+Y
dk= *_i32(a,uint32(aU))
if di!=dk{goto c
}
cb=4
l=f+cb
Z=aU+cb
if uint32(Y)<uint32(e){goto ai
}
aV=b
aj:cc=l+(aV-Z)
if uint32(cc)<uint32(b){goto ak
}
au=b
al:cd=au-3
if uint32(l)<uint32(cd){goto am
}
aa=Z
H=l
an:if uint32(au-1)<=uint32(H){aW=aa
I=H
goto k
}
dl=int32(*_u16(a,uint32(aa)))
dm=int32(*_u16(a,uint32(H)))
if dl!=dm{aW=aa
I=H
goto k
}
cl=2
aW=aa+cl
I=H+cl
k:if uint32(I)<uint32(au){goto ao
}
cm=I
ap:u=cm-l
l:if aV==u+Z{goto aq
}
aZ=u
ar:if uint32(f)<=uint32(P){goto as
}
N=b7
at:cA=1
*_i32(a,uint32(N))=cA
du=0
*_u16(a,uint32(N)+4)=uint16(du)
cB=aZ+cA
if 65536<=uint32(cB){goto au
}
av: *_u16(a,uint32(N)+6)=uint16(cB)
cC=N+8
*_i32(a,uint32(l1)+4)=cC
aw=f+aZ+4
if uint32(aw)<=uint32(ax){aP=aw
aQ=cC
aR=as
aS=F
f=aP
b7=aQ
F=aR
as=aS
goto ab
}
ac=aw
ad=F
ae=aw
af=as
d:if uint32(ae)<uint32(ax){c=ac
p=ad
d=ae
ah=af
goto y
}
cD=ac
cE=ad
cF=af
goto v
w:a7=a5
goto x
a: *_i32(a,uint32(n)+12)=999999999
switch a7-4{case 0:goto aw
case 1:goto ax
default:}
cY=Fn14916(m,l0,d,b,n+12)
a=m.M
B=cY
m:if uint32(B)<=3{goto ay
}
U= *_i32(a,uint32(n)+12)
if uint32(U)<4{goto az
}
if uint32(d)<=uint32(c){goto n
}
bB=d-(o+U)
al=bB+3
cZ=base.B2i32(uint32(al)<uint32(e))
if uint32(al)<uint32(e){goto aA
}
aE=o
aB:if uint32(al)<uint32(e){goto aC
}
aF=g
aD:if uint32(aE+al)<=uint32(aF){goto n
}
V=d-1
am=bB+aE+2
aG=B
aE:c0=int32(*_u8(a,uint32(V)))
c1=int32(*_u8(a,uint32(am)))
if c0!=c1{goto aF
}
bC=1
bD=V-bC
bE=aG+bC
if uint32(c)<uint32(V){goto aG
}
aH:aH=bE
aI=bD+1
o:an=aH
j=aI
ao=U-3
ap=p
aJ=U
goto i
z:a8=ai-ag
goto A
B:a9=ay
goto C
D:bb=O
goto E
F:aA=a3
goto G
aI:q=int32(uint32(base.I32_ctz(be^bf))>>3)
goto h
H:aj=bc
goto I
J:be= *_i32(a,uint32(R))
bf= *_i32(a,uint32(k))
if be!=bf{goto aI
}
v=0
aJ:bg=v+(d+9)
if uint32(bd)<=uint32(bg){goto aK
}
bh=v+4
bi= *_i32(a,uint32(v+(az+8)))
bj= *_i32(a,uint32(bg))
if bi==bj{v=bh
goto aJ
}
q=int32(uint32(base.I32_ctz(bj^bi))>>3)+bh
goto h
aK:bk=4
S=R+v+bk
w=k+v+bk
goto K
L:cQ=int32(*_u8(a,uint32(aB)))
cR=int32(*_u8(a,uint32(x)))
bm=x+base.B2i32(cQ==cR)
goto M
N:ak=k+q
bn=b-3
if uint32(bn)<=uint32(ak){goto aL
}
bo= *_i32(a,uint32(g))
bp= *_i32(a,uint32(ak))
if bo!=bp{goto aM
}
bq=4
br=k+q
y=0
aN:bs=br+bq+y
if uint32(bn)<=uint32(bs){goto aO
}
bt=y+4
bu= *_i32(a,uint32(y+(g+bq)))
bv= *_i32(a,uint32(bs))
if bu==bv{y=bt
goto aN
}
aD=int32(uint32(base.I32_ctz(bu^bv))>>3)+bt
p:bz=aD+q
goto O
aM:aD=int32(uint32(base.I32_ctz(bo^bp))>>3)
goto p
e:if uint32(A)<uint32(b){goto aP
}
by=A
aQ:aD=by-ak
goto p
q:if uint32(b-1)<=uint32(z){aC=T
A=z
goto e
}
cS=int32(*_u16(a,uint32(T)))
cT=int32(*_u16(a,uint32(z)))
if cS!=cT{aC=T
A=z
goto e
}
bx=2
aC=T+bx
A=z+bx
goto e
aL:T=g
z=ak
goto q
aO:bw=4
T=g+y+bw
z=br+y+bw
goto q
aP:cU=int32(*_u8(a,uint32(aC)))
cV=int32(*_u8(a,uint32(A)))
by=A+base.B2i32(cU==cV)
goto aQ
ax:cX=Fn14915(m,l0,d,b,n+12)
a=m.M
B=cX
goto m
aw:cW=Fn14914(m,l0,d,b,n+12)
a=m.M
B=cW
goto m
ay:bA=d-c
*_i32(a,uint32(l0)+220)=base.B2i32(2303<uint32(bA))
ac=c
ad=p
ae=d+int32(uint32(bA)>>8)+1
af=ah
goto d
az:an=B
j=d
ao=p
ap=ah
aJ=U
goto i
n:aH=B
aI=d
goto o
aA:aE=O
goto aB
aC:aF=O+cI
goto aD
aF:aH=aG
aI=V+1
goto o
aG:if uint32(aF)<uint32(am){V=bD
am=am-1
aG=bE
goto aE
}
goto aH
r:dd= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=dd+r
de= *_i32(a,uint32(l1)+4)
t=de
goto j
P:dw= *_i64(a,uint32(c))
dx= *_i64(a,uint32(c)+8)
*_i64(a,uint32(s)+8)=dx
*_i64(a,uint32(s))=dw
if uint32(r)<17{goto r
}
dy= *_i64(a,uint32(c)+16)
aq= *_i32(a,uint32(l1)+12)
dz= *_i64(a,uint32(c)+24)
*_i64(a,uint32(aq)+24)=dz
*_i64(a,uint32(aq)+16)=dy
if uint32(r)<33{goto r
}
C=aq+32
W=c+48
aR:bF=16
bG=W-bF
dA= *_i64(a,uint32(bG))
dB= *_i64(a,uint32(bG)+8)
*_i64(a,uint32(C)+8)=dB
*_i64(a,uint32(C))=dA
dC= *_i64(a,uint32(W))
dD= *_i64(a,uint32(W)+8)
*_i64(a,uint32(C+24))=dD
*_i64(a,uint32(C+bF))=dC
bH=32
bI=C+bH
if uint32(bI)<uint32(aq+r){C=bI
W=W+bH
goto aR
}
goto b
Q:dE= *_i64(a,uint32(c))
dF= *_i64(a,uint32(c)+8)
*_i64(a,uint32(s)+8)=dF
*_i64(a,uint32(s))=dE
bJ=P-c
bK=s+bJ
if 17<=uint32(bJ){goto aS
}
aT:E=P
aK=bK
goto R
aS:D=s+16
X=c+32
aU:bL=16
bM=X-bL
dG= *_i64(a,uint32(bM))
dH= *_i64(a,uint32(bM)+8)
*_i64(a,uint32(D)+8)=dH
*_i64(a,uint32(D))=dG
dI= *_i64(a,uint32(X))
dJ= *_i64(a,uint32(X)+8)
*_i64(a,uint32(D+24))=dJ
*_i64(a,uint32(D+bL))=dI
bN=32
bO=D+bN
if uint32(bO)<uint32(bK){D=bO
X=X+bN
goto aU
}
goto aT
S:bU=aK
bV=E
goto U
W: *_i32(a,uint32(l1)+36)=2
df= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(t-df)>>3
goto X
Y: *_i32(a,uint32(l0)+220)=0
goto Z
aa:ac=ar
ad=ao
ae=ar
af=ap
goto d
aV:ac=f
ad=as
ae=f
af=F
goto d
c:goto aV
ac:b8=at-ag
goto ad
ae:b9=aT
goto af
ag:ca=O
goto ah
ai:aV=a3
goto aj
aW:u=int32(uint32(base.I32_ctz(ce^cf))>>3)
goto l
ak:au=cc
goto al
am:ce= *_i32(a,uint32(Z))
cf= *_i32(a,uint32(l))
if ce!=cf{goto aW
}
cG=8
G=0
aX:cg=G+(f+cG)
if uint32(cd)<=uint32(cg){goto aY
}
ch=G+4
ci= *_i32(a,uint32(G+(aU+cG)))
cj= *_i32(a,uint32(cg))
if ci==cj{G=ch
goto aX
}
u=int32(uint32(base.I32_ctz(cj^ci))>>3)+ch
goto l
aY:ck=4
aa=Z+G+ck
H=l+G+ck
goto an
ao:dn=int32(*_u8(a,uint32(aW)))
do=int32(*_u8(a,uint32(I)))
cm=I+base.B2i32(dn==do)
goto ap
aq:av=l+u
cn=b-3
if uint32(cn)<=uint32(av){goto aZ
}
co= *_i32(a,uint32(g))
cp= *_i32(a,uint32(av))
if co!=cp{goto a0
}
cq=4
cr=l+u
J=0
a1:cs=cr+cq+J
if uint32(cn)<=uint32(cs){goto a2
}
ct=J+4
cu= *_i32(a,uint32(J+(g+cq)))
cv= *_i32(a,uint32(cs))
if cu==cv{J=ct
goto a1
}
aY=int32(uint32(base.I32_ctz(cu^cv))>>3)+ct
s:aZ=aY+u
goto ar
a0:aY=int32(uint32(base.I32_ctz(co^cp))>>3)
goto s
f:if uint32(L)<uint32(b){goto a3
}
cy=L
a4:aY=cy-av
goto s
t:if uint32(b-1)<=uint32(K){aX=ab
L=K
goto f
}
dp=int32(*_u16(a,uint32(ab)))
dq=int32(*_u16(a,uint32(K)))
if dp!=dq{aX=ab
L=K
goto f
}
cx=2
aX=ab+cx
L=K+cx
goto f
aZ:ab=g
K=av
goto t
a2:cw=4
ab=g+J+cw
K=cr+J+cw
goto t
a3:dr=int32(*_u8(a,uint32(aX)))
ds=int32(*_u8(a,uint32(L)))
cy=L+base.B2i32(dr==ds)
goto a4
as:dK= *_i64(a,uint32(f))
cz= *_i32(a,uint32(l1)+12)
dL= *_i64(a,uint32(f)+8)
*_i64(a,uint32(cz)+8)=dL
*_i64(a,uint32(cz))=dK
dt= *_i32(a,uint32(l1)+4)
N=dt
goto at
au: *_i32(a,uint32(l1)+36)=2
dv= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(N-dv)>>3
goto av
}
func Fn14977(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var O,r,aJ,bt,bu,bv,bw,bx,by,A,b,c,P,bz,k,aK int32
var dN,bA,bB,Q,h,dO,B,n,bC,bD,dP,dQ,bE,bF,dR,bG int32
var bH,aL,bI,dS,bJ,dT,bK,bL,aM,R,aN,aO,s,bM,dU,dV int32
var dW,ab,x,bN,bO,C,t,dX,aP,aQ,aR,dY,dZ,bP,S,bQ int32
var bR,bS,aS,aT,d0,bT,bU,d1,bV,bW,T,g,d2,d3,bX,d4 int32
var d5,d6,bY,d7,bZ,d8,b0,d9,b1,ea,eb,ec,ed,b2,b3,b4 int32
var b5,ee,b6,ef,ac,eg,b7,eh,aU,ei,U,b8,aV,aW,b9,ej int32
var ca,ek,cb,cc,j,el,D,o,cd,ce,em,en,cf,cg,eo,ch int32
var ci,aX,cj,ep,ck,eq,cl,cm,aY,V,aZ,a0,u,cn,er,es int32
var et,ad,y,co,cp,E,p,cq,eu,ev,cr,cs,a1,a2,ct,cu int32
var a3,ew,a4,a5,cv,a6,cw,a7,ae,af,l,i,cx,cy,cz,z int32
var cA,a8,a9,ex,ey,F,ez,W,ag,cB,eA,ba,q,eB,X,eC int32
var ah,cC,eD,ai,G,bb,aj,bc,Y,H,bd,eE,be,eF,bf,bg int32
var cD,bh,cE,bi,ak,eG,cF,eH,eI,cG,al,cH,am,bj,cI,an int32
var cJ,cK,cL,bk,cM,cN,ao,ap,cO,I,aq,cP,cQ,cR,ar,cS int32
var cT,cU,cV,cW,cX,e,f,d,cY,cZ,eJ,c0,c1,as,at,bl int32
var c2,c3,c4,c5,v int32
var J,eK,c6,c7,eL,eM,eN,eO,K,au,c8,c9,eP,eQ,av,da int64
var db,Z,eR,aa,eS,dc,bm,dd,bn,de,df,L,eT,dg,dh,eU int64
var eV,eW,eX,N,aw,di,dj,eY,eZ,e0,ax,ay,az,e1,e2,e3 int64
var e4,e5,e6,e7,e8,e9,fa,dk,dl,dm,dn,fb,aA,aB,aC,do int64
var fc,dp,fd,dq,fe,dr,ds,bo,dt,du,dv,dw,aD,aE,w,aF int64
var ff,dx,bp,fg,dy,bq,dz,fh,dA,dB,aG,dC,dD,fi,dE,dF int64
var br,fj,aH,fk,bs,dG,fl,dH,fm,dI,dJ,dK,aI,dL,dM int64
O=m.G0
r=O+ -64
m.G0=r
aJ= *_i32(a,uint32(l0)+uint32(_consts[70]))
if aJ!=0{goto F
}
bt=5
G:if uint32(l4)<uint32(bt){goto H
}
bu=l0+29968
bv=l0+4120
bw=l0+6176
bx=l0+10280
by=l0+16
A=l2
b=l3
c=l4
P=aJ
bz=base.B2i32(aJ==0)
k=l1
aK=0
I:if uint32(c)<4{goto k
}
if bz&1==0{goto k
}
dN= *_i32(a,uint32(b))
if dN&-16!=407710288{goto k
}
if uint32(c)<8{goto J
}
bA= *_i32(a,uint32(b)+4)
if 4294967287<uint32(bA){goto K
}
bB=bA+8
if uint32(c)<uint32(bB){goto L
}
Q=bB
M:if 4294967176<uint32(Q){v=Q
goto b
}
c0=A
c1=b+Q
as=c-Q
at=P
bl=k
c2=aK
N:if at!=0{goto O
}
c3=5
P:if uint32(c3)<=uint32(as){A=c0
b=c1
c=as
P=at
bz=base.B2i32(at==0)
k=bl
aK=c2
goto I
}
c4=as
c5=bl
Q:if c4!=0{goto R
}
v=c5-l1
b:m.G0=r- -64
return v
F:bt=1
goto G
H:c4=l4
c5=l1
goto Q
k:if l6==0{g=l5
goto g
}
h=O+ -56
dO=m.G0
B=dO-16
if b!=0{goto r
}
if c==0{goto r
}
t= -1
c:dX= *_i32(a,uint32(r)+28)
if t|dX!=0{g=l5
goto g
}
aP= *_i32(a,uint32(l0)+uint32(_consts[71]))
aQ= *_i32(a,uint32(r)+36)
*_i32(a,uint32(r)+60)=aQ
aR=0
dY= *_i32(a,uint32(aP))
dZ= *_i32(a,uint32(aP)+4)
bP=dZ-1
S=O+ -4
bQ=4
if S&7==aR{goto S
}
if S==0{goto s
}
eQ=int64(*_u32(a,uint32(S)))
av=base.I64_rotl(eQ*-7046029288634856825^(base.I64_extend_i32_u(bQ)+2870177450012600261),int64(23))*-4417276706812531889+1609587929392839161
t:da=(int64(uint64(av)>>33)^av)* -4417276706812531889
db=(int64(uint64(da)>>29)^da)*1609587929392839161
bR=bP&base.I32_wrap_i64(int64(uint64(db)>>32)^db)
bS= *_i32(a,uint32(dY+bR<<2))
if bS==0{T=aR
goto u
}
aS=bR
aT=bS
T:if aT==0{goto U
}
d0= *_i32(a,uint32(aT)+uint32(_consts[72]))
bT=d0
V:bU= *_i32(a,uint32(aP))
if bT==aQ{goto W
}
bV=(aS+1)&bP
bW= *_i32(a,uint32(bU+bV<<2))
if bW!=0{aS=bV
aT=bW
goto T
}
T=aR
u:if aQ==0{g=T
goto g
}
if T!=0{g=T
goto g
}
v= -32
goto b
J:v= -72
goto b
K:v= -14
goto b
L:Q= -72
goto M
g:if g!=0{goto X
}
aa=0
*_i64(a,uint32(l0)+uint32(_consts[73]))=aa
*_i64(a,uint32(l0)+uint32(_consts[74]))=aa
*_i64(a,uint32(l0)+uint32(_consts[75]))=aa
*_i64(a,uint32(l0)+uint32(_consts[76]))=aa
*_i32(a,uint32(l0)+uint32(_consts[77]))=201326604
*_i32(a,uint32(l0)+uint32(_consts[78]))=0
*_i64(a,uint32(l0)+uint32(_consts[79]))=aa
b5=1
*_i32(a,uint32(l0)+uint32(_consts[80]))=b5
*_i64(a,uint32(l0)+uint32(_consts[81]))=3
*_i32(a,uint32(l0))=by
*_i32(a,uint32(l0)+4)=bw
*_i32(a,uint32(l0)+8)=bv
*_i32(a,uint32(l0)+12)=bx
ee= *_i32(a,uint32(l0)+uint32(_consts[70]))
if ee!=0{goto Y
}
b6=5
Z: *_i32(a,uint32(l0)+uint32(_consts[82]))=b6
eS= *(*int64)(unsafe.Add(a,_consts[83]))
*_i64(a,uint32(l0)+uint32(_consts[84]))=eS
ef= *(*int32)(unsafe.Add(a,_consts[85]))
*_i32(a,uint32(l0)+uint32(_consts[86]))=ef
aa:ac= *_i32(a,uint32(l0)+uint32(_consts[73]))
if A==0{goto v
}
if k==ac{goto v
}
*_i32(a,uint32(l0)+uint32(_consts[87]))=ac
*_i32(a,uint32(l0)+uint32(_consts[73]))=k
eg= *_i32(a,uint32(l0)+uint32(_consts[88]))
*_i32(a,uint32(l0)+uint32(_consts[88]))=k
*_i32(a,uint32(l0)+uint32(_consts[74]))=k+(eg-ac)
b7=k
ab:eh= *_i32(a,uint32(l0)+uint32(_consts[80]))
if eh==0{goto h
}
dc= *_i64(a,uint32(l0)+uint32(_consts[76]))
if dc==0{goto h
}
bm= *_i64(a,uint32(l0)+uint32(_consts[89]))
if uint64(dc)<uint64(bm){goto h
}
aU= *_i32(a,uint32(l0)+uint32(_consts[88]))
dd=bm-base.I64_extend_i32_u(b7-aU)
if uint64(dd)<=uint64(bm){goto ac
}
bn=0
ad:ei= *_i32(a,uint32(l0)+uint32(_consts[74]))
de=base.I64_extend_i32_u(aU-ei)
if uint64(bn)<uint64(de){goto ae
}
df=de
af: *_i32(a,uint32(l0)+uint32(_consts[74]))=aU-base.I32_wrap_i64(df)
h:U= *_i32(a,uint32(l0)+uint32(_consts[70]))
if U!=0{goto ag
}
b8=9
ah:if uint32(c)<uint32(b8){goto ai
}
if U!=0{goto aj
}
aV=5
ak:aW=int32(*_u8(a,uint32(b+aV-1)))
b9=2
ej= *_i32(a,uint32(aW&3<<(uint(b9)%32))+uint32(_consts[90]))
ca=int32(uint32(aW)>>6)
ek= *_i32(a,uint32(ca<<(uint(b9)%32))+uint32(_consts[91]))
cb=int32(uint32(aW&32)>>5)
cc=0
j=ej+aV+ek+base.B2i32(cb==cc)+cb&base.B2i32(ca==cc)
if 4294967176<uint32(j){e=b
f=c
d=j
goto a
}
if uint32(c)<uint32(j+3){goto al
}
el=m.G0
D=el-16
if b!=0{goto w
}
if j==0{goto w
}
p= -1
d:if 4294967176<uint32(p){goto am
}
if p!=0{goto an
}
cq= *_i32(a,uint32(l0)+uint32(_consts[92]))
if cq==0{goto x
}
eu= *_i32(a,uint32(l0)+uint32(_consts[78]))
if eu==cq{goto x
}
e=b
f=c
d= -32
a:cY=0
if 4294967177<=uint32(d){goto ao
}
cZ=cY
ap:if aK&base.B2i32(cZ==10)!=0{v= -72
goto b
}
if 4294967176<uint32(d){goto aq
}
eJ= *_i32(a,uint32(l0)+uint32(_consts[70]))
c0=A-d
c1=e
as=f
at=eJ
bl=d+k
c2=1
goto N
r:if P!=0{goto ar
}
n=5
as:if uint32(c)<uint32(n){goto at
}
J=0
*_i64(a,uint32(h)+40)=J
*_i64(a,uint32(h)+32)=J
*_i64(a,uint32(h)+24)=J
*_i64(a,uint32(h)+16)=J
*_i64(a,uint32(h)+8)=J
*_i64(a,uint32(h))=J
if P==1{goto y
}
bE= *_i32(a,uint32(b))
if bE== -47205080{goto y
}
if bE&-16!=407710288{goto au
}
bF=8
if uint32(c)<uint32(bF){C=bF
goto e
}
*_i32(a,uint32(h)+20)=1
dR= *_i32(a,uint32(b))
*_i32(a,uint32(h)+24)=8
*_i32(a,uint32(h)+28)=dR-407710288
eK=int64(*_u32(a,uint32(b)+4))
*_i64(a,uint32(h))=eK
t=0
goto c
e:t=C
goto c
ar:n=1
goto as
at:if c==0{C=n
goto e
}
if P==1{C=n
goto e
}
*_i32(a,uint32(B)+12)= -47205080
bC=0
bD=base.B2i32(c==bC)
if bD==bC{goto av
}
aw:dP= *_i32(a,uint32(B)+12)
if dP== -47205080{C=n
goto e
}
*_i32(a,uint32(B)+12)=407710288
if bD==0{goto ax
}
ay:dQ= *_i32(a,uint32(B)+12)
if dQ&-16==407710288{C=n
goto e
}
t= -10
goto c
av:base.MemoryCopy(m,B+12,b,c)
goto aw
ax:base.MemoryCopy(m,B+12,b,c)
goto ay
y:bG=b+n
bH=bG-1
aL=int32(*_u8(a,uint32(bH)))
bI=2
dS= *_i32(a,uint32(aL&3<<(uint(bI)%32))+uint32(_consts[90]))
bJ=int32(uint32(aL)>>6)
dT= *_i32(a,uint32(bJ<<(uint(bI)%32))+uint32(_consts[91]))
bK=int32(uint32(aL&32)>>5)
bL=0
aM=dS+n+dT+base.B2i32(bK==bL)+bK&base.B2i32(bJ==bL)
if uint32(c)<uint32(aM){goto az
}
*_i32(a,uint32(h)+24)=aM
R=int32(*_u8(a,uint32(bH)))
if R&8!=0{goto aA
}
aN=R&32
if aN==0{goto aB
}
s=n
c7=0
aC:bM=R&3
switch bM-1{case 0:goto aD
case 1:goto aE
case 2:goto aF
default:ab=bM
x=s
}
l:bN=1
switch int32(uint32(R)>>6)-bN{case 0:goto aG
case 1:goto aH
case 2:goto aI
default:}
if aN==0{K= -1
goto i
}
eL=int64(*_u8(a,uint32(b+x)))
K=eL
i: *_i32(a,uint32(h)+32)=int32(uint32(R)>>2)&bN
*_i32(a,uint32(h)+28)=ab
*_i64(a,uint32(h))=K
bO=0
*_i32(a,uint32(h)+20)=bO
if aN!=0{goto aJ
}
au=c7
aK: *_i64(a,uint32(h)+8)=au
c8=131072
if uint64(c8)<=uint64(au){goto aL
}
c9=au
aM: *_u32(a,uint32(h)+16)=uint32(c9)
C=bO
goto e
au:t= -10
goto c
az:t=aM
goto c
aA:t= -14
goto c
aB:aO=int32(*_u8(a,uint32(bG)))
if!(167<uint32(aO)){c6=int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(aO)>>3)+10))%64)
s=n+1
c7=base.I64_extend_i32_u(aO&7)*int64(uint64(c6)>>3)+c6
goto aC
}
t= -16
goto c
aF:dW= *_i32(a,uint32(b+s))
ab=dW
x=s+4
goto l
aE:dV=int32(*_u16(a,uint32(b+s)))
ab=dV
x=s+2
goto l
aD:dU=int32(*_u8(a,uint32(b+s)))
ab=dU
x=s+1
goto l
aI:eO= *_i64(a,uint32(b+x))
K=eO
goto i
aH:eN=int64(*_u32(a,uint32(b+x)))
K=eN
goto i
aG:eM=int64(*_u16(a,uint32(b+x)))
K=eM+256
goto i
aJ:au=K
goto aK
aL:c9=c8
goto aM
s:av=2870177450012600261
goto t
S:if S==0{goto s
}
eP=int64(*_u32(a,uint32(S)))
av=base.I64_rotl(eP*-7046029288634856825^(base.I64_extend_i32_u(bQ)+2870177450012600261),int64(23))*-4417276706812531889+1609587929392839161
goto t
U:bT=0
goto V
W:d1= *_i32(a,uint32(bU+aS<<2))
T=d1
goto u
X:d2= *_i32(a,uint32(g)+4)
d3= *_i32(a,uint32(g)+8)
Z=0
*_i64(a,uint32(l0)+uint32(_consts[73]))=Z
*_i64(a,uint32(l0)+uint32(_consts[75]))=Z
*_i64(a,uint32(l0)+uint32(_consts[76]))=Z
*_i32(a,uint32(l0)+uint32(_consts[77]))=201326604
*_i32(a,uint32(l0)+uint32(_consts[78]))=0
*_i64(a,uint32(l0)+uint32(_consts[79]))=Z
bX=1
*_i32(a,uint32(l0)+uint32(_consts[80]))=bX
*_i64(a,uint32(l0)+uint32(_consts[81]))=3
*_i32(a,uint32(l0))=by
*_i32(a,uint32(l0)+4)=bw
*_i32(a,uint32(l0)+8)=bv
*_i32(a,uint32(l0)+12)=bx
d4= *_i32(a,uint32(l0)+uint32(_consts[87]))
*_i64(a,uint32(l0)+uint32(_consts[74]))=Z
eR= *(*int64)(unsafe.Add(a,_consts[83]))
*_i64(a,uint32(l0)+uint32(_consts[84]))=eR
d5= *(*int32)(unsafe.Add(a,_consts[85]))
*_i32(a,uint32(l0)+uint32(_consts[86]))=d5
*_i32(a,uint32(l0)+uint32(_consts[93]))=base.B2i32(d4!=d2+d3)
d6= *_i32(a,uint32(l0)+uint32(_consts[70]))
if d6!=0{goto aN
}
bY=5
aO: *_i32(a,uint32(l0)+uint32(_consts[82]))=bY
d7= *_i32(a,uint32(g)+uint32(_consts[72]))
*_i32(a,uint32(l0)+uint32(_consts[78]))=d7
bZ= *_i32(a,uint32(g)+4)
d8= *_i32(a,uint32(g)+12)
b0=bZ+d8
*_i32(a,uint32(l0)+uint32(_consts[74]))=b0
*_i32(a,uint32(l0)+uint32(_consts[88]))=b0
d9= *_i32(a,uint32(g)+8)
b1=bZ+d9
*_i32(a,uint32(l0)+uint32(_consts[87]))=b1
*_i32(a,uint32(l0)+uint32(_consts[73]))=b1
ea= *_i32(a,uint32(g)+uint32(_consts[94]))
if ea!=0{goto aP
}
b2=0
*_i32(a,uint32(l0)+uint32(_consts[79]))=b2
b3=29964
b4=b2
aQ: *_i32(a,uint32(l0+b3))=b4
goto aa
aN:bY=bX
goto aO
aP: *_i64(a,uint32(l0)+uint32(_consts[79]))=4294967297
eb= *_i32(a,uint32(g)+uint32(_consts[84]))
*_i32(a,uint32(l0)+uint32(_consts[84]))=eb
ec= *_i32(a,uint32(g)+uint32(_consts[95]))
*_i32(a,uint32(l0)+uint32(_consts[95]))=ec
*_i32(a,uint32(l0)+12)=g+10280
*_i32(a,uint32(l0)+8)=g+4120
*_i32(a,uint32(l0)+4)=g+6176
*_i32(a,uint32(l0))=g+16
ed= *_i32(a,uint32(g)+uint32(_consts[86]))
b3=26676
b4=ed
goto aQ
Y:b6=b5
goto Z
v:if A==0{goto h
}
b7=ac
goto ab
ac:bn=dd
goto ad
ae:df=bn
goto af
ag:b8=5
goto ah
ai:e=b
f=c
d= -72
goto a
aj:aV=1
goto ak
al:e=b
f=c
d= -72
goto a
w:if U!=0{goto aR
}
o=5
aS:if uint32(j)<uint32(o){goto aT
}
L=0
*_i64(a,uint32(l0)+uint32(_consts[96]))=L
*_i64(a,uint32(l0)+uint32(_consts[97]))=L
*_i64(a,uint32(l0)+uint32(_consts[98]))=L
*_i64(a,uint32(l0)+uint32(_consts[99]))=L
*_i64(a,uint32(l0)+uint32(_consts[89]))=L
*_i64(a,uint32(l0)+uint32(_consts[100]))=L
if U==1{goto z
}
cf= *_i32(a,uint32(b))
if cf== -47205080{goto z
}
if cf&-16!=407710288{goto aU
}
cg=8
if uint32(j)<uint32(cg){E=cg
goto f
}
*_i32(a,uint32(l0)+uint32(_consts[101]))=1
eo= *_i32(a,uint32(b))
*_i32(a,uint32(l0)+uint32(_consts[98]))=8
*_i32(a,uint32(l0)+uint32(_consts[92]))=eo-407710288
eT=int64(*_u32(a,uint32(b)+4))
*_i64(a,uint32(l0)+uint32(_consts[100]))=eT
p=0
goto d
f:p=E
goto d
aR:o=1
goto aS
aT:if j==0{E=o
goto f
}
if U==1{E=o
goto f
}
*_i32(a,uint32(D)+12)= -47205080
cd=0
ce=base.B2i32(j==cd)
if ce==cd{goto aV
}
aW:em= *_i32(a,uint32(D)+12)
if em== -47205080{E=o
goto f
}
*_i32(a,uint32(D)+12)=407710288
if ce==0{goto aX
}
aY:en= *_i32(a,uint32(D)+12)
if en&-16==407710288{E=o
goto f
}
p= -10
goto d
aV:base.MemoryCopy(m,D+12,b,j)
goto aW
aX:base.MemoryCopy(m,D+12,b,j)
goto aY
z:ch=b+o
ci=ch-1
aX=int32(*_u8(a,uint32(ci)))
cj=2
ep= *_i32(a,uint32(aX&3<<(uint(cj)%32))+uint32(_consts[90]))
ck=int32(uint32(aX)>>6)
eq= *_i32(a,uint32(ck<<(uint(cj)%32))+uint32(_consts[91]))
cl=int32(uint32(aX&32)>>5)
cm=0
aY=ep+o+eq+base.B2i32(cl==cm)+cl&base.B2i32(ck==cm)
if uint32(j)<uint32(aY){goto aZ
}
*_i32(a,uint32(l0)+uint32(_consts[98]))=aY
V=int32(*_u8(a,uint32(ci)))
if V&8!=0{goto a0
}
aZ=V&32
if aZ==0{goto a1
}
u=o
dh=0
a2:cn=V&3
switch cn-1{case 0:goto a3
case 1:goto a4
case 2:goto a5
default:ad=cn
y=u
}
m:co=1
switch int32(uint32(V)>>6)-co{case 0:goto a6
case 1:goto a7
case 2:goto a8
default:}
if aZ==0{N= -1
goto j
}
eU=int64(*_u8(a,uint32(b+y)))
N=eU
j: *_i32(a,uint32(l0)+uint32(_consts[97]))=int32(uint32(V)>>2)&co
*_i32(a,uint32(l0)+uint32(_consts[92]))=ad
*_i64(a,uint32(l0)+uint32(_consts[100]))=N
cp=0
*_i32(a,uint32(l0)+uint32(_consts[101]))=cp
if aZ!=0{goto a9
}
aw=dh
ba: *_i64(a,uint32(l0)+uint32(_consts[89]))=aw
di=131072
if uint64(di)<=uint64(aw){goto bb
}
dj=aw
bc: *_u32(a,uint32(l0)+uint32(_consts[99]))=uint32(dj)
E=cp
goto f
aU:p= -10
goto d
aZ:p=aY
goto d
a0:p= -14
goto d
a1:a0=int32(*_u8(a,uint32(ch)))
if!(167<uint32(a0)){dg=int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(a0)>>3)+10))%64)
u=o+1
dh=base.I64_extend_i32_u(a0&7)*int64(uint64(dg)>>3)+dg
goto a2
}
p= -16
goto d
a5:et= *_i32(a,uint32(b+u))
ad=et
y=u+4
goto m
a4:es=int32(*_u16(a,uint32(b+u)))
ad=es
y=u+2
goto m
a3:er=int32(*_u8(a,uint32(b+u)))
ad=er
y=u+1
goto m
a8:eX= *_i64(a,uint32(b+y))
N=eX
goto j
a7:eW=int64(*_u32(a,uint32(b+y)))
N=eW
goto j
a6:eV=int64(*_u16(a,uint32(b+y)))
N=eV+256
goto j
a9:aw=N
goto ba
bb:dj=di
goto bc
am:e=b
f=c
d=p
goto a
an:e=b
f=c
d= -72
goto a
x:ev= *_i32(a,uint32(l0)+uint32(_consts[97]))
if ev!=0{goto bd
}
*_i32(a,uint32(l0)+uint32(_consts[102]))=0
A:cs=c-j
a1=b+j
a2= *_i32(a,uint32(l0)+uint32(_consts[103]))
if a2!=0{goto be
}
bf:a3=O+ -56
if uint32(cs)<3{a7= -72
goto B
}
ew=int32(*_u8(a,uint32(a1)+2))
a4=int32(*_u16(a,uint32(a1)))
a5=1
*_i32(a,uint32(a3)+4)=a4&a5
cv=3
a6=int32(uint32(a4)>>(uint(a5)%32))&cv
*_i32(a,uint32(a3))=a6
cw=int32(uint32(a4|ew<<16)>>(uint(cv)%32))
*_i32(a,uint32(a3)+8)=cw
switch a6-a5{case 0:a7=a6
goto B
default:case 2:goto bg
}
a7=cw
B:ae=a7
bh:if 4294967176<uint32(ae){goto bi
}
af=A+k
l=ae
i=k
cx=a1
cy=cs
bj:cz=cy-3
if uint32(cz)<uint32(l){goto bk
}
z=cx+3
if uint32(z)<uint32(af){goto bl
}
cA=af
bm:if uint32(i)<=uint32(z){goto bn
}
a8=af
bo:a9= -20
ex= *_i32(a,uint32(r)+8)
switch ex{case 0:goto bp
case 1:goto bq
case 2:goto br
default:e=b
f=c
d=a9
goto a
}
bd:cr= *_i32(a,uint32(l0)+uint32(_consts[104]))
*_i32(a,uint32(l0)+uint32(_consts[102]))=base.B2i32(cr==0)
if cr!=0{goto A
}
base.MemoryFill(m,bu,int32(0),int32(88))
*_i64(a,uint32(l0)+uint32(_consts[105]))=7046029288634856825
*_i64(a,uint32(l0)+uint32(_consts[106]))=0
*_i64(a,uint32(l0)+uint32(_consts[107]))= -4417276706812531889
*_i64(a,uint32(l0)+uint32(_consts[108]))=6983438078262162902
goto A
be:ct= *_i32(a,uint32(l0)+uint32(_consts[99]))
if uint32(ct)<uint32(a2){goto bs
}
cu=a2
bt: *_i32(a,uint32(l0)+uint32(_consts[99]))=cu
goto bf
bs:cu=ct
goto bt
bg:ae= -20
goto bh
bi:e=b
f=c
d=ae
goto a
bu:ds= *_i64(a,uint32(l0)+uint32(_consts[100]))
if ds== -1{goto C
}
if ds==base.I64_extend_i32_s(bd-k){goto C
}
e=b
f=c
d=ba
goto a
bv:e=b
f=c
d= -74
goto a
bk:e=b
f=c
d= -72
goto a
bl:cA=z
goto bm
bn:a8=cA
goto bo
n:eB= *_i32(a,uint32(l0)+uint32(_consts[102]))
if eB!=0{goto bw
}
bx:Y=cz-l
H=l+z
bd=i+q
eE= *_i32(a,uint32(r)+12)
if eE!=0{goto bu
}
be=O+ -56
if uint32(Y)<3{bi= -72
goto D
}
eF=int32(*_u8(a,uint32(H)+2))
bf=int32(*_u16(a,uint32(H)))
bg=1
*_i32(a,uint32(be)+4)=bf&bg
cD=3
bh=int32(uint32(bf)>>(uint(bg)%32))&cD
*_i32(a,uint32(be))=bh
cE=int32(uint32(bf|eF<<16)>>(uint(cD)%32))
*_i32(a,uint32(be)+8)=cE
switch bh-bg{case 0:bi=bh
goto D
default:case 2:goto by
}
bi=cE
D:ak=bi
bz:if uint32(ak)<4294967177{l=ak
i=bd
cx=H
cy=Y
goto bj
}
e=b
f=c
d=ak
goto a
o:cB= -20
eA= *_i32(a,uint32(l0)+uint32(_consts[99]))
if uint32(eA)<uint32(ag){e=b
f=c
d=cB
goto a
}
ba=cB
q=ag
goto n
p:if 4294967176<uint32(W){e=b
f=c
d=W
goto a
}
ag=W
goto o
bq:F= *_i32(a,uint32(r)+16)
if uint32(a8-i)<uint32(F){goto bA
}
if i==0{goto bB
}
if F==0{W=F
goto p
}
ez=int32(*_u8(a,uint32(z)))
base.MemoryFill(m,i,ez,F)
W=F
goto p
bp:if uint32(af-i)<uint32(l){goto bC
}
if i==0{goto bD
}
if l==0{ag=l
goto o
}
base.MemoryCopy(m,i,z,l)
ag=l
goto o
br:ey=Fn14986(m,l0,i,a8-i,z,l,0)
a=m.M
W=ey
goto p
bC:e=b
f=c
d= -70
goto a
bD:if l!=0{goto bv
}
ba=a9
q=0
goto n
bA:e=b
f=c
d= -70
goto a
bB:if F==0{ba=a9
q=0
goto n
}
e=b
f=c
d= -74
goto a
bw:if i==0{goto q
}
eY= *_i64(a,uint32(l0)+uint32(_consts[109]))
*_i64(a,uint32(l0)+uint32(_consts[109]))=eY+base.I64_extend_i32_u(q)
X= *_i32(a,uint32(l0)+uint32(_consts[110]))
if uint32(X+q)<=31{goto bE
}
ah=i+q
if X!=0{goto bF
}
ai=i
bG:if uint32(ai+32)<=uint32(ah){goto bH
}
aj=ai
bI:if uint32(ah)<=uint32(aj){goto q
}
bc=ah-aj
if bc!=0{goto bJ
}
bK: *_i32(a,uint32(l0)+uint32(_consts[110]))=bc
q:goto bx
bE:if q!=0{goto bL
}
bM:eC= *_i32(a,uint32(l0)+uint32(_consts[110]))
*_i32(a,uint32(l0)+uint32(_consts[110]))=eC+q
goto q
bL:base.MemoryCopy(m,bu+X+40,i,q)
goto bM
bF:cC=32-X
if cC!=0{goto bN
}
bO:eD= *_i32(a,uint32(l0)+uint32(_consts[110]))
*_i32(a,uint32(l0)+uint32(_consts[110]))=0
eZ= *_i64(a,uint32(l0)+uint32(_consts[108]))
e0= *_i64(a,uint32(l0)+uint32(_consts[111]))
ax= -4417276706812531889
ay=31
az= -7046029288634856825
*_i64(a,uint32(l0)+uint32(_consts[108]))=base.I64_rotl(eZ+e0*ax,ay)*az
e1= *_i64(a,uint32(l0)+uint32(_consts[107]))
e2= *_i64(a,uint32(l0)+uint32(_consts[112]))
*_i64(a,uint32(l0)+uint32(_consts[107]))=base.I64_rotl(e1+e2*ax,ay)*az
e3= *_i64(a,uint32(l0)+uint32(_consts[106]))
e4= *_i64(a,uint32(l0)+uint32(_consts[113]))
*_i64(a,uint32(l0)+uint32(_consts[106]))=base.I64_rotl(e3+e4*ax,ay)*az
e5= *_i64(a,uint32(l0)+uint32(_consts[105]))
e6= *_i64(a,uint32(l0)+uint32(_consts[114]))
*_i64(a,uint32(l0)+uint32(_consts[105]))=base.I64_rotl(e5+e6*ax,ay)*az
ai=i-eD+32
goto bG
bN:base.MemoryCopy(m,l0+30008+X,i,cC)
goto bO
bH:e7= *_i64(a,uint32(l0)+uint32(_consts[105]))
e8= *_i64(a,uint32(l0)+uint32(_consts[106]))
e9= *_i64(a,uint32(l0)+uint32(_consts[107]))
fa= *_i64(a,uint32(l0)+uint32(_consts[108]))
G=ai
dk=e7
dl=e8
dm=e9
dn=fa
bP:fb= *_i64(a,uint32(G))
aA= -4417276706812531889
aB=31
aC= -7046029288634856825
do=base.I64_rotl(fb*aA+dn,aB)*aC
*_i64(a,uint32(l0)+uint32(_consts[108]))=do
fc= *_i64(a,uint32(G+8))
dp=base.I64_rotl(fc*aA+dm,aB)*aC
*_i64(a,uint32(l0)+uint32(_consts[107]))=dp
fd= *_i64(a,uint32(G+16))
dq=base.I64_rotl(fd*aA+dl,aB)*aC
*_i64(a,uint32(l0)+uint32(_consts[106]))=dq
fe= *_i64(a,uint32(G+24))
dr=base.I64_rotl(fe*aA+dk,aB)*aC
*_i64(a,uint32(l0)+uint32(_consts[105]))=dr
bb=G+32
if uint32(bb)<=uint32(ah-32){G=bb
dk=dr
dl=dq
dm=dp
dn=do
goto bP
}
aj=bb
goto bI
bJ:base.MemoryCopy(m,l0+30008,aj,bc)
goto bK
by:ak= -20
goto bz
C:eG= *_i32(a,uint32(l0)+uint32(_consts[97]))
if eG==0{goto bQ
}
cF= -22
if uint32(Y)<4{e=b
f=c
d=cF
goto a
}
eH= *_i32(a,uint32(l0)+uint32(_consts[104]))
if eH==0{goto bR
}
bS:cV=4
cW=Y-cV
cX=H+cV
bT:e=cX
f=cW
d=bd-k
goto a
bQ:cW=Y
cX=H
goto bT
bR:eI= *_i32(a,uint32(H))
bo= *_i64(a,uint32(l0)+uint32(_consts[109]))
if 32<=uint64(bo){goto bU
}
ff= *_i64(a,uint32(l0)+uint32(_consts[106]))
dx=ff+2870177450012600261
bV:cG=l0+30008
bp=dx+bo
al=base.I32_wrap_i64(bo)&31
if 8<=uint32(al){goto bW
}
dF=bp
cM=cG
cN=al
bX:br=dF
ao=cM
ap=cN
bY:if uint32(ap)<4{goto bZ
}
cO=4
fj=int64(*_u32(a,uint32(ao)))
aH=base.I64_rotl(fj*-7046029288634856825^br,int64(23))*-4417276706812531889+1609587929392839161
I=ap-cO
aq=ao+cO
b0:if I==0{aI=aH
goto E
}
if I&1==0{goto b1
}
cP=1
fk=int64(*_u8(a,uint32(aq)))
bs=base.I64_rotl(fk*2870177450012600261^aH,int64(11))* -7046029288634856825
cQ=aq+cP
cR=I-cP
b2:if I==1{aI=bs
goto E
}
dG=bs
ar=cQ
cS=cR
b3:fl=int64(*_u8(a,uint32(ar+1)))
dH=2870177450012600261
fm=int64(*_u8(a,uint32(ar)))
dI=11
dJ= -7046029288634856825
dK=base.I64_rotl(fl*dH^base.I64_rotl(fm*dH^dG,dI)*dJ,dI)*dJ
cT=2
cU=cS-cT
if cU!=0{dG=dK
ar=ar+cT
cS=cU
goto b3
}
aI=dK
E:dL=(int64(uint64(aI)>>33)^aI)* -4417276706812531889
dM=(int64(uint64(dL)>>29)^dL)*1609587929392839161
if eI!=base.I32_wrap_i64(int64(uint64(dM)>>32)^dM){e=b
f=c
d=cF
goto a
}
goto bS
bU:dt= *_i64(a,uint32(l0)+uint32(_consts[107]))
du= *_i64(a,uint32(l0)+uint32(_consts[108]))
dv= *_i64(a,uint32(l0)+uint32(_consts[106]))
dw= *_i64(a,uint32(l0)+uint32(_consts[105]))
aD= -4417276706812531889
aE=31
w= -7046029288634856825
aF=8796714831421723037
dx=((((base.I64_rotl(dt,int64(7))+base.I64_rotl(du,int64(1))+base.I64_rotl(dv,int64(12))+base.I64_rotl(dw,int64(18))^base.I64_rotl(du*aD,aE)*w)*w-aF^base.I64_rotl(dt*aD,aE)*w)*w-aF^base.I64_rotl(dv*aD,aE)*w)*w-aF^base.I64_rotl(dw*aD,aE)*w)*w-aF
goto bV
bW:cH=8
am=al-cH
if am&cH==0{goto b4
}
bq=bp
bj=cG
cI=al
b5:if uint32(am)<8{br=bq
ao=bj
ap=am
goto bY
}
dz=bq
an=bj
cJ=cI
b6:fh= *_i64(a,uint32(an))
dA= -4417276706812531889
dB=31
aG= -7046029288634856825
dC=27
dD=8796714831421723037
fi= *_i64(a,uint32(an+8))
dE=base.I64_rotl(base.I64_rotl(base.I64_rotl(fh*dA,dB)*aG^dz,dC)*aG-dD^base.I64_rotl(fi*dA,dB)*aG,dC)*aG-dD
cK=16
cL=an+cK
bk=cJ-cK
if 7<uint32(bk){dz=dE
an=cL
cJ=bk
goto b6
}
dF=dE
cM=cL
cN=bk
goto bX
b4:fg= *_i64(a,uint32(l0)+uint32(_consts[111]))
dy= -7046029288634856825
bq=base.I64_rotl(base.I64_rotl(fg*-4417276706812531889,int64(31))*dy^bp,int64(27))*dy-8796714831421723037
bj=l0+30016
cI=am
goto b5
bZ:aH=br
I=ap
aq=ao
goto b0
b1:bs=aH
cQ=aq
cR=I
goto b2
ao:cZ=cY-d
goto ap
aq:v=d
goto b
O:c3=1
goto P
R:v= -72
goto b
}
func Fn18045(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var E,aB,b,L,aC,aD,N,aE,aF,aG,aH,O,aI,p,P,aJ int32
var q,Q,aK,r,s,d,e,R,S,T,f,U,V,t,W,u int32
var X,g,h,aL,aM,Y,aN,v,aO,aP,aQ,Z,aR,aa,ab,ac int32
var ad,w,x,aS,aT,aU,aV,y,aW,F,aX,aY,aZ,a0,a1,ae int32
var af,ag,ah,ai,i,a2,a3,aj,z,ak,a4,a5,a6,al,a7,A int32
var a8,B,G,a9,H,ba,bb,bc,bd,be,am,an,ao,ap,aq,j int32
var bf,bg,k,bh,bi,bj,ar,C,bk,bl,bm,as,bn,D,bo,I int32
var J,bp,bq,br,bs,bt,at,au,av,aw,ax,l,bu,bv,bw,bx int32
var n,by,bz,bA,bB,o,bC,bD,K,bE,c int32
var bF,bG,bH,bI,ay,bJ,bK,bL,bM,bN,bO,bP,bQ,az,bR,bS int64
var bT,bU,bV,bW,bX,bY,aA,bZ,b0 int64
E=0
aB=m.G0
b=aB-128
m.G0=b
*_i32(a,uint32(b)+124)=l2
base.MemoryFill(m,b+32,E,int32(80))
if l0!=0{goto i
}
j:Fn17928(m)
a=m.M
aC=m.ExcPending
if aC!=0{goto b
}
Fn17929(m,9133085,935,8785713)
a=m.M
aD=m.ExcPending
if aD!=0{goto b
}
N=0
Fn17930(m,6,131,N,N)
a=m.M
aE=m.ExcPending
if aE!=0{goto b
}
c=E
a:m.G0=b+128
return c
k:aF= *_i32(a,uint32(L)+36)
if aF==0{goto l
}
p=1
switch l1{case 0:c=p
goto a
case 1:goto m
case 2:goto n
case 3:ad=p
goto f
case 4:goto o
case 5:U=p
goto g
case 6:goto p
default:case 9:goto q
case 16:goto r
case 17:X=p
goto h
case 18:goto s
case 19:goto t
case 20:goto u
case 22:goto v
case 23:goto w
case 24:goto x
case 25:goto y
case 26:goto z
case 28:goto A
case 39:goto B
}
C:Fn17928(m)
a=m.M
bC=m.ExcPending
if bC!=0{goto b
}
Fn17929(m,9133085,1123,8785713)
a=m.M
bD=m.ExcPending
if bD!=0{goto b
}
K=0
Fn17930(m,6,133,K,K)
a=m.M
bE=m.ExcPending
if bE!=0{goto b
}
c=K
goto a
i:L= *_i32(a,uint32(l0))
if L!=0{goto k
}
goto j
b:return 0
l:Fn17928(m)
a=m.M
aG=m.ExcPending
if aG!=0{goto b
}
Fn17929(m,9133085,940,8785713)
a=m.M
aH=m.ExcPending
if aH!=0{goto b
}
O=0
Fn17930(m,6,132,O,O)
a=m.M
aI=m.ExcPending
if aI!=0{goto b
}
c=E
goto a
e:if o!= -1{c=o
goto a
}
goto C
d:by= *_i32(a,uint32(l0))
bz= *_i32(a,uint32(l0)+144)
bA=Fn18393(m,by,bz,b+32)
a=m.M
bB=m.ExcPending
if bB!=0{goto b
}
o=bA
goto e
p:n=b+32
*_i32(a,uint32(n)+16)= -1
*_i32(a,uint32(n)+12)=l2
*_i32(a,uint32(n)+8)=l3
*_i32(a,uint32(n)+4)=5
*_i32(a,uint32(n))=8412610
goto d
c:bu= *_i32(a,uint32(l0))
bv= *_i32(a,uint32(l0)+144)
bw=Fn18394(m,bu,bv,b+32)
a=m.M
bx=m.ExcPending
if bx!=0{goto b
}
o=bw
goto e
w:if l2<0{goto D
}
l=b+32
*_i32(a,uint32(l)+16)= -1
*_i32(a,uint32(l)+12)=l2
*_i32(a,uint32(l)+8)=l3
*_i32(a,uint32(l)+4)=5
*_i32(a,uint32(l))=8413062
goto c
z:j=b+32
bf= *_i32(a,uint32(l3))
bg= *_i32(a,uint32(l3)+8)
*_i32(a,uint32(j)+16)= -1
*_i32(a,uint32(j)+12)=bg
*_i32(a,uint32(j)+8)=bf
*_i32(a,uint32(j)+4)=5
*_i32(a,uint32(j))=9112953
k=b+12
bh= *_i32(a,uint32(l3)+4)
bi= *_i32(a,uint32(l3)+8)
*_i32(a,uint32(k)+16)= -1
*_i32(a,uint32(k)+12)=bi
*_i32(a,uint32(k)+8)=bh
*_i32(a,uint32(k)+4)=5
*_i32(a,uint32(k))=8748165
bj= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+68)=bj
bT= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+60)=bT
bU= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+52)=bU
ar=12
C=b+ar
*_i64(a,uint32(C)+12)= -4294967292
*_i32(a,uint32(C)+8)=l3+ar
*_i32(a,uint32(C)+4)=2
*_i32(a,uint32(C))=8879431
bk= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+88)=bk
bV= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+80)=bV
bW= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+72)=bW
bl= *_i32(a,uint32(l0))
bm= *_i32(a,uint32(l0)+144)
as=Fn18394(m,bl,bm,b+32)
a=m.M
bn=m.ExcPending
if bn!=0{goto b
}
if as<=0{c=as
goto a
}
D=b+12
*_i64(a,uint32(D)+12)= -4294967292
*_i32(a,uint32(D)+8)=b+124
*_i32(a,uint32(D)+4)=2
*_i32(a,uint32(D))=8762932
bo= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+48)=bo
bX= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+40)=bX
bY= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+32)=bY
I=b+12
*_i32(a,uint32(I)+16)=0
aA=0
*_i64(a,uint32(I)+8)=aA
*_i64(a,uint32(I))=aA
J=b+52
bp= *_i32(a,uint32(b)+28)
*_i32(a,uint32(J)+16)=bp
bZ= *_i64(a,uint32(b)+20)
*_i64(a,uint32(J)+8)=bZ
b0= *_i64(a,uint32(b)+12)
*_i64(a,uint32(J))=b0
bq= *_i32(a,uint32(l0))
br= *_i32(a,uint32(l0)+144)
bs=Fn18393(m,bq,br,b+32)
a=m.M
bt=m.ExcPending
if bt!=0{goto b
}
at= *_i32(a,uint32(b)+124)
au=0
if au<at{goto E
}
av=au
F:aw=0
if aw<bs{goto G
}
ax=aw
H:c=ax
goto a
y:if l2<16{goto I
}
i=b+32
a2= *_i32(a,uint32(l3)+4)
a3= *_i32(a,uint32(l3)+8)
*_i32(a,uint32(i)+16)= -1
*_i32(a,uint32(i)+12)=a3
*_i32(a,uint32(i)+8)=a2
*_i32(a,uint32(i)+4)=5
*_i32(a,uint32(i))=9090562
aj=12
z=b+aj
ak=l3+aj
*_i64(a,uint32(z)+12)= -4294967292
*_i32(a,uint32(z)+8)=ak
*_i32(a,uint32(z)+4)=2
*_i32(a,uint32(z))=8879431
a4= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+68)=a4
bL= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+60)=bL
bM= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+52)=bM
a5= *_i32(a,uint32(l0))
a6= *_i32(a,uint32(l0)+144)
al=Fn18394(m,a5,a6,b+32)
a=m.M
a7=m.ExcPending
if a7!=0{goto b
}
if al<=0{c=al
goto a
}
A=b+12
*_i64(a,uint32(A)+12)= -4294967292
*_i32(a,uint32(A)+8)=b+124
*_i32(a,uint32(A)+4)=2
*_i32(a,uint32(A))=8762837
a8= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+48)=a8
bN= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+40)=bN
bO= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+32)=bO
B=b+12
*_i64(a,uint32(B)+12)= -4294967292
*_i32(a,uint32(B)+8)=ak
*_i32(a,uint32(B)+4)=2
*_i32(a,uint32(B))=8879431
G=b+52
a9= *_i32(a,uint32(b)+28)
*_i32(a,uint32(G)+16)=a9
bP= *_i64(a,uint32(b)+20)
*_i64(a,uint32(G)+8)=bP
bQ= *_i64(a,uint32(b)+12)
*_i64(a,uint32(G))=bQ
H=b+12
*_i32(a,uint32(H)+16)=0
az=0
*_i64(a,uint32(H)+8)=az
*_i64(a,uint32(H))=az
ba= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+88)=ba
bR= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+80)=bR
bS= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+72)=bS
bb= *_i32(a,uint32(l0))
bc= *_i32(a,uint32(l0)+144)
bd=Fn18393(m,bb,bc,b+32)
a=m.M
be=m.ExcPending
if be!=0{goto b
}
am= *_i32(a,uint32(b)+124)
an=0
if an<am{goto J
}
ao=an
K:ap=0
if ap<bd{goto L
}
aq=ap
M:c=aq
goto a
A:x=b+32
*_i64(a,uint32(x)+12)= -4294967292
*_i32(a,uint32(x)+8)=b+124
*_i32(a,uint32(x)+4)=2
*_i32(a,uint32(x))=8862261
aS= *_i32(a,uint32(l0))
aT= *_i32(a,uint32(l0)+144)
aU=Fn18394(m,aS,aT,b+32)
a=m.M
aV=m.ExcPending
if aV!=0{goto b
}
if aU<=0{goto N
}
y=b+12
*_i64(a,uint32(y)+12)= -4294967292
*_i32(a,uint32(y)+8)=b+124
*_i32(a,uint32(y)+4)=2
*_i32(a,uint32(y))=8391524
aW= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+48)=aW
bH= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+40)=bH
bI= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+32)=bI
F=b+12
*_i32(a,uint32(F)+16)=0
ay=0
*_i64(a,uint32(F)+8)=ay
*_i64(a,uint32(F))=ay
aX= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+68)=aX
bJ= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+60)=bJ
bK= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+52)=bK
aY= *_i32(a,uint32(l0))
aZ= *_i32(a,uint32(l0)+144)
a0=Fn18393(m,aY,aZ,b+32)
a=m.M
a1=m.ExcPending
if a1!=0{goto b
}
ae= *_i32(a,uint32(b)+124)
af=0
if af<ae{goto O
}
ag=af
P:ah=0
if ah<a0{goto Q
}
ai=ah
R:c=ai
goto a
f:w=b+32
*_i64(a,uint32(w)+12)= -4294967292
*_i32(a,uint32(w)+8)=b+124
*_i32(a,uint32(w)+4)=2
*_i32(a,uint32(w))=8541222
if ad!=0{goto c
}
goto d
n:ad=0
goto f
v:h=b+32
*_i32(a,uint32(h)+16)= -1
*_i32(a,uint32(h)+12)=l2
*_i32(a,uint32(h)+8)=l3
*_i32(a,uint32(h)+4)=5
*_i32(a,uint32(h))=9090525
aL= *_i32(a,uint32(l0))
aM= *_i32(a,uint32(l0)+144)
Y=Fn18394(m,aL,aM,b+32)
a=m.M
aN=m.ExcPending
if aN!=0{goto b
}
if Y<=0{o=Y
goto e
}
v=b+12
*_i64(a,uint32(v)+12)= -4294967292
*_i32(a,uint32(v)+8)=b+124
*_i32(a,uint32(v)+4)=2
*_i32(a,uint32(v))=9077077
aO= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+48)=aO
bF= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+40)=bF
bG= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+32)=bG
aP= *_i32(a,uint32(l0))
aQ= *_i32(a,uint32(l0)+144)
Z=Fn18393(m,aP,aQ,b+32)
a=m.M
aR=m.ExcPending
if aR!=0{goto b
}
if Z<=0{o=Z
goto e
}
aa= *_i32(a,uint32(b)+124)
ab=0
if ab<aa{goto S
}
ac=ab
T:c=ac
goto a
h:g=b+32
*_i32(a,uint32(g)+16)= -1
*_i32(a,uint32(g)+12)=l2
*_i32(a,uint32(g)+8)=l3
*_i32(a,uint32(g)+4)=5
*_i32(a,uint32(g))=8862253
if X!=0{goto c
}
goto d
r:X=0
goto h
B:W=0
if l2<W{c=W
goto a
}
*_i32(a,uint32(b)+12)=l2
u=b+32
*_i64(a,uint32(u)+12)= -4294967292
*_i32(a,uint32(u)+8)=b+12
*_i32(a,uint32(u)+4)=2
*_i32(a,uint32(u))=9072636
goto c
g:V=0
if l2<V{c=V
goto a
}
*_i32(a,uint32(b)+12)=l2
t=b+32
*_i64(a,uint32(t)+12)= -4294967292
*_i32(a,uint32(t)+8)=b+12
*_i32(a,uint32(t)+4)=2
*_i32(a,uint32(t))=8599445
if U!=0{goto c
}
goto d
o:U=0
goto g
x:T=0
if l2<T{c=T
goto a
}
f=b+32
*_i32(a,uint32(f)+16)= -1
*_i32(a,uint32(f)+12)=l2
*_i32(a,uint32(f)+8)=l3
*_i32(a,uint32(f)+4)=5
*_i32(a,uint32(f))=8437701
goto c
t:e=b+32
if l2<0{goto U
}
S=l2
V: *_i32(a,uint32(e)+16)= -1
*_i32(a,uint32(e)+12)=S
*_i32(a,uint32(e)+8)=l3
*_i32(a,uint32(e)+4)=5
*_i32(a,uint32(e))=8764911
goto d
s:d=b+32
*_i32(a,uint32(d)+16)= -1
*_i32(a,uint32(d)+12)=l2
*_i32(a,uint32(d)+8)=l3
*_i32(a,uint32(d)+4)=5
*_i32(a,uint32(d))=9023370
goto c
u:if uint32(l2-9)<4294967289{goto W
}
*_i32(a,uint32(b)+124)=l2^15
s=b+32
*_i64(a,uint32(s)+12)= -4294967292
*_i32(a,uint32(s)+8)=b+124
*_i32(a,uint32(s)+4)=2
*_i32(a,uint32(s))=8762364
*_i32(a,uint32(l0)+88)= -1
goto c
q:Q=0
if l2<Q{c=Q
goto a
}
aK= *_i32(a,uint32(l0)+88)
if aK==l2{c=1
goto a
}
r=b+32
*_i64(a,uint32(r)+12)= -4294967292
*_i32(a,uint32(r)+8)=b+124
*_i32(a,uint32(r)+4)=2
*_i32(a,uint32(r))=8762364
*_i32(a,uint32(l0)+88)= -1
goto c
m:P=0
if l2<P{c=P
goto a
}
aJ= *_i32(a,uint32(l0)+84)
if aJ==l2{c=1
goto a
}
q=b+32
*_i64(a,uint32(q)+12)= -4294967292
*_i32(a,uint32(q)+8)=b+124
*_i32(a,uint32(q)+4)=2
*_i32(a,uint32(q))=8762350
*_i32(a,uint32(l0)+84)= -1
goto c
W:c=0
goto a
U:R=0
*_i32(a,uint32(b)+124)=R
S=R
goto V
S:ac=aa
goto T
N:c=0
goto a
O:ag=ae
goto P
Q:ai=ag
goto R
I:c=0
goto a
J:ao=am
goto K
L:aq=ao
goto M
E:av=at
goto F
G:ax=av
goto H
D:c= -1
goto a
}
func Fn19239(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var w,a0,b,d,l,g,n,W,X,h,Y,Z,x,y,o,p int32
var aa,a1,ab,ac,a2,a3,a4,a5,i,ad,z,j,q,a6,A,a7 int32
var ae,B,af,ag,a8,a9,ba,ah,bb,ai,aj,ak,bc,al,am,bd int32
var be,bf,an,C,ao,bg,ap,bh,aq,bi,bj,bk,r,D,bl,bm int32
var bn,E,bo,bp,bq,ar,br,s,bs,as,at,bt,bu,bv,au,F int32
var av,bw,aw,ax,bx,ay,G,H,I,az,by,aA,f,e,t,aB int32
var bz,aC,u,aD,J,K,L,aE,bA,aF,N,O,P,k,aG,aH int32
var aI,bB,aJ,aK,bC,bD,bE,Q,bF,bG,bH,bI,aL,bJ,aM,aN int32
var R,aO,bK,aP,bL,bM,bN,bO,bP,bQ,bR,bS,aQ,aR,aS,S int32
var aT,bT,aU,bU,bV,bW,v,bX,T,c int32
var aV,bY,U,aW,aX,V,aY,aZ int64
w=0
aV=0
a0=m.G0
b=a0-1168
m.G0=b
d= *_i32(a,uint32(l1))
*_i32(a,uint32(b)+156)=d
l=int32(*_i8(a,uint32(d)))
switch l&255-34{case 0,5:goto m
default:aq=l
case 9:goto n
case 11:goto o
case 14:goto p
}
q:if base.B2i32(uint32(base.I32_extend8_s(aq)-48)<10)==0{goto r
}
bi=Fn19242(m,l1,l2)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
c=bi
b:m.G0=b+1168
return c
d: *_i32(a,uint32(l1))=T
c=1
goto b
c:if v==0{goto s
}
bX= *_i32(a,uint32(b)+156)
T=bX
goto d
h:Fn17928(m)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
Fn17929(m,9131281,209,8847266)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
*_i32(a,uint32(b)+36)=g
*_i32(a,uint32(b)+32)=l
Fn17930(m,55,106,8607043,b+32)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
v=0
goto c
i:aS=aR
t:S=aS+1
aT=int32(*_i8(a,uint32(S)))
if uint32(aT)<=127{goto u
}
aU=0
v:if aU!=0{aS=S
goto t
}
*_i32(a,uint32(l2)+4)=0
*_i32(a,uint32(b)+156)=S
v=aQ
goto c
w:Fn17928(m)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
Fn17929(m,9131281,138,8428215)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
*_i32(a,uint32(b)+64)=z
Fn17930(m,55,102,8635152,b- -64)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
c=0
goto b
x:Fn17928(m)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
Fn17929(m,9131281,215,8847266)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
*_i32(a,uint32(b)+48)=g
Fn17930(m,55,109,8607280,b+48)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
aQ=ab
aR=o
goto i
n: *_i32(a,uint32(b)+156)=d+1
bL=Fn19242(m,b+156,l2)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
v=bL
goto c
r:ax=int32(*_i8(a,uint32(d)))
if uint32(ax)<=127{goto y
}
ay=0
z:if ay==0{goto A
}
G=0
H= *_i32(a,uint32(l1))
I=int32(*_u8(a,uint32(H)))
if I==G{c=G
goto b
}
if I==44{c=G
goto b
}
az=base.I32_extend8_s(I)
if uint32(az)<=127{goto B
}
aA=0
C:if aA==0{goto D
}
f=H
e=0
t=w
E:aB=int32(*_i8(a,uint32(f)))
if uint32(aB)<=127{goto F
}
aC=0
G:if aC!=0{N=f
O=e
P=t
goto j
}
u=int32(*_i8(a,uint32(f)))
if u==44{N=f
O=e
P=t
goto j
}
if 998<uint32(e){goto H
}
if uint32(u-65)<26{goto I
}
aD=u
J: *_u8(a,uint32(b+160+e))=uint8(aD)
J=e+1
K=t
K:L=f+1
aE=int32(*_i8(a,uint32(L)))
if uint32(aE)<=127{goto L
}
aF=0
M:if aF!=0{f=L
e=J
t=K
goto E
}
N=L
O=J
P=K
j:k=N
aG=O
aH=base.B2i32(P==0)
N:aI=int32(*_i8(a,uint32(k)))
if uint32(aI)<=127{goto O
}
aJ=0
P:if aJ!=0{goto e
}
aK=int32(*_u8(a,uint32(k)))
if aK==0{goto e
}
if aK==44{goto e
}
Fn17928(m)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
Fn17929(m,9131281,242,9034727)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
*_i32(a,uint32(b))=k
Fn17930(m,55,101,8607280,b)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
c=0
goto b
Q:bk=int32(*_u8(a,uint32(i)))
r=d
D=bk
V=aV
R:if D&254!=56{goto S
}
T:Fn17928(m)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
Fn17929(m,9131281,170,8517724)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
*_i32(a,uint32(b)+112)=i
Fn17930(m,55,104,8607280,b+112)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
c=0
goto b
p:i=d+1
ad=int32(*_i8(a,uint32(d)+1))
if ad==120{goto U
}
if uint32(ad-48)<10{goto Q
}
bh=int32(*_u8(a,uint32(d)))
aq=bh
goto q
o: *_i32(a,uint32(b)+156)=d+1
a4=Fn19242(m,b+156,l2)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
bY= *_i64(a,uint32(l2)+16)
*_i64(a,uint32(l2)+16)=0-bY
v=a4
goto c
m:g=d+1
*_i32(a,uint32(b)+156)=g
n=int32(*_u8(a,uint32(d)+1))
if n==0{goto k
}
W=l&255
if n==W{goto k
}
X=n
h=w
Y=g
Z=w
V:if 998<uint32(h){goto W
}
*_u8(a,uint32(b+160+h))=uint8(X)
x=h+1
y=Z
X:o=Y+1
p=int32(*_u8(a,uint32(o)))
if p!=W{goto Y
}
aa=0
Z:if aa!=0{X=p
h=x
Y=o
Z=y
goto V
}
if p!=0{goto aa
}
goto h
l:a2=Fn19257(m,l0,b+160,l3)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
*_i32(a,uint32(l2)+16)=a2
aQ=1
aR=ac
goto i
aa:ab=0
*_u8(a,uint32(b+160+x))=uint8(ab)
if y!=0{goto x
}
ac=o
goto l
k:if n==0{goto h
}
a1=0
*_u8(a,uint32(b)+160)=uint8(a1)
ac=g
goto l
W:x=h
y=1
goto X
Y:aa=p
goto Z
a:return 0
U:z=d+2
j=i
U=aV
ab:q=j+1
a6=int32(*_i8(a,uint32(q)))
A=int32(*_i8(a,uint32(q)))
if uint32(a6-48)<10{goto ac
}
if uint32(A)<=127{goto ad
}
ae=0
ae:if ae==0{goto w
}
B=int32(*_i8(a,uint32(j+1)))
if uint32(B-65)<26{goto af
}
af=B
ag:ag=af-87
ah:aW=base.I64_extend_i32_s(ag)
if int64(uint64(aW^9223372036854775792)>>4)<U{goto ai
}
aX=U<<4+aW
ah=int32(*_i8(a,uint32(j+2)))
if uint32(ah)<=127{goto aj
}
ai=0
ak:if ai!=0{j=q
U=aX
goto ab
}
aj=j+2
ak=int32(*_i8(a,uint32(aj)))
if uint32(ak)<=127{goto al
}
al=0
am:if al!=0{goto f
}
am=int32(*_u8(a,uint32(aj)))
if am==0{goto f
}
if am==44{goto f
}
Fn17928(m)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
Fn17929(m,9131281,153,8428215)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
*_i32(a,uint32(b)+96)=z
Fn17930(m,55,102,8607280,b+96)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
c=0
goto b
ac:ag=A-48
goto ah
ad:a7=int32(*_u16(a,uint32(A<<1)+uint32(_consts[115])))
ae=base.B2i32(16&a7!=0)
goto ae
af:af=B^32
goto ag
ai:Fn17928(m)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
Fn17929(m,9131281,144,8428215)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
*_i32(a,uint32(b)+80)=z
Fn17930(m,55,108,8529449,b+80)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
c=0
goto b
aj:bb=int32(*_u16(a,uint32(ah<<1)+uint32(_consts[115])))
ai=base.B2i32(16&bb!=0)
goto ak
f:an=q
an:C=an+1
ao=int32(*_i8(a,uint32(C)))
if uint32(ao)<=127{goto ao
}
ap=0
ap:if ap!=0{an=C
goto an
}
*_i64(a,uint32(l2)+16)=aX
*_i32(a,uint32(l2)+4)=1
T=C
goto d
al:bc=int32(*_u16(a,uint32(ak<<1)+uint32(_consts[115])))
al=base.B2i32(8&bc!=0)
goto am
ao:bg=int32(*_u16(a,uint32(ao<<1)+uint32(_consts[115])))
ap=base.B2i32(8&bg!=0)
goto ap
aq:if uint32(s)<=127{goto ar
}
as=0
as:if as!=0{goto g
}
at=int32(*_u8(a,uint32(r+2)))
if at==0{goto g
}
if at==44{goto g
}
Fn17928(m)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
Fn17929(m,9131281,183,8517724)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
*_i32(a,uint32(b)+144)=i
Fn17930(m,55,104,8607280,b+144)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
c=0
goto b
at:E=r+1
aY=int64(*_i8(a,uint32(E)))
if int64(uint64(-9223372036854775761-aY)>>3)<V{goto au
}
aZ=V<<3+aY-48
ar=r+2
br=int32(*_i8(a,uint32(ar)))
s=int32(*_i8(a,uint32(ar)))
if uint32(br-48)<10{goto av
}
aw:goto aq
S:if uint32(base.I32_extend8_s(D)-48)<10{goto at
}
goto T
au:Fn17928(m)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
Fn17929(m,9131281,175,8517724)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
*_i32(a,uint32(b)+128)=i
Fn17930(m,55,108,8529449,b+128)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
c=0
goto b
av:if s&-2!=56{r=E
D=s
V=aZ
goto R
}
goto aw
g:au=E
ax:F=au+1
av=int32(*_i8(a,uint32(F)))
if uint32(av)<=127{goto ay
}
aw=0
az:if aw!=0{au=F
goto ax
}
*_i64(a,uint32(l2)+16)=aZ
*_i32(a,uint32(l2)+4)=1
T=F
goto d
ar:bs=int32(*_u16(a,uint32(s<<1)+uint32(_consts[115])))
as=base.B2i32(8&bs!=0)
goto as
ay:bw=int32(*_u16(a,uint32(av<<1)+uint32(_consts[115])))
aw=base.B2i32(8&bw!=0)
goto az
y:bx=int32(*_u16(a,uint32(ax<<1)+uint32(_consts[115])))
ay=base.B2i32(3&bx!=0)
goto z
A:c=0
goto b
B:by=int32(*_u16(a,uint32(az<<1)+uint32(_consts[115])))
aA=base.B2i32(256&by!=0)
goto C
D:k=H
aG=0
aH=1
goto N
F:bz=int32(*_u16(a,uint32(aB<<1)+uint32(_consts[115])))
aC=base.B2i32(8&bz!=0)
goto G
H:J=e
K=1
goto K
I:aD=u^32
goto J
L:bA=int32(*_u16(a,uint32(aE<<1)+uint32(_consts[115])))
aF=base.B2i32(256&bA!=0)
goto M
e:Q=0
*_u8(a,uint32(b+160+aG))=uint8(Q)
if aH==Q{goto aA
}
aL=Fn19257(m,l0,b+160,l3)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
*_i32(a,uint32(l2)+16)=aL
aM=base.B2i32(aL!=0)
aB:aN=k-1
aC:R=aN+1
aO=int32(*_i8(a,uint32(R)))
if uint32(aO)<=127{goto aD
}
aP=0
aE:if aP!=0{aN=R
goto aC
}
*_i32(a,uint32(l2)+4)=0
*_i32(a,uint32(l1))=R
c=aM
goto b
O:bB=int32(*_u16(a,uint32(aI<<1)+uint32(_consts[115])))
aJ=base.B2i32(8&bB!=0)
goto P
aA:Fn17928(m)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
Fn17929(m,9131281,248,9034727)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
bH= *_i32(a,uint32(l1))
*_i32(a,uint32(b)+16)=bH
Fn17930(m,55,109,8607280,b+16)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
aM=Q
goto aB
aD:bK=int32(*_u16(a,uint32(aO<<1)+uint32(_consts[115])))
aP=base.B2i32(8&bK!=0)
goto aE
u:bT=int32(*_u16(a,uint32(aT<<1)+uint32(_consts[115])))
aU=base.B2i32(8&bT!=0)
goto v
s:c=0
goto b
}
func Fn19989(m*base.Module,l0 int32)int32{a:=m.M
var u,aV,c,aW,aX,aa,ab,aY,ac,b,aZ,ad,a0,ae,a1,a2 int32
var af,a3,ag,F,j,G,v,a4,a5,a6,h,a7,i,a8,a9,ba int32
var bb,bc,bd,H,be,bf,I,ah,g,bg,bh,bi,J,bj,bk,ai int32
var bl,bm,bn,K,bo,k,L,aj,bp,ak,l,n,bq,al,w,o int32
var am,br,an,N,x,ao,bs,ap,O,aq,ar,bt,p,P,q,y int32
var bu,as,bv,at,au,av,aw,Q,ax,bw,ay,R,az,aA,aB,S int32
var aC,bx,aD,aE,by,bz,bA,bB,aF,aG,bC,aH,bD,bE,T,bF int32
var z,bG,aI,U,r,A,bH,bI,bJ,B,aJ,V,bK,aK,aL,bL int32
var aM,W,X,bM,C,bN,aN,aO,s,Y,D,bO,bP,bQ,E,aP int32
var Z,bR,aQ,bS,aR,t,aS,d,e,f,bT,bU,aT,aU int32
u=0
aV=m.G0
c=aV-16
m.G0=c
aW= *_i32(a,uint32(l0)+12)
Fn18829(m,aW,9131762,319)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
aa=0
*_i32(a,uint32(l0)+12)=aa
ab= *_i32(a,uint32(l0))
if ab==aa{goto k
}
aY= *_i32(a,uint32(ab))
ac=aY
l:if ac==0{goto m
}
b=Fn19435(m)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if b!=0{goto n
}
o:if b!=0{goto p
}
Fn17928(m)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
Fn17929(m,9131762,328,8711806)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
af=0
Fn17930(m,11,524303,af,af)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
d=u
e=u
f=c
b:Fn17094(m,e,24362828)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
if b!=0{goto q
}
r:Fn19451(m,b,12275)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
aT=d
aU=f
s:m.G0=aU+16
return aT
a:return 0
k:ac= -1
goto l
m: *_i32(a,uint32(l0)+16)=0
aT=1
aU=c
goto s
d:aS=0
d=aS
e=aS
f=c
goto b
h:z=0
if b==z{goto t
}
bG= *_i32(a,uint32(b))
aI=bG
u:if 0<aI{goto v
}
W=z
w: *_i32(a,uint32(l0)+16)=W
X=Fn18826(m,W,9131762,369)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
*_i32(a,uint32(c)+4)=X
if X==0{t=z
goto c
}
*_i32(a,uint32(l0)+12)=X
C=1
if b==0{goto x
}
bN= *_i32(a,uint32(b))
aN=bN
y:if aN<=0{t=C
goto c
}
aO=0
s=aO
Y=aO
z:D=0
if b==D{E=D
goto e
}
if s<0{E=D
goto e
}
bO= *_i32(a,uint32(b))
if bO<=s{E=D
goto e
}
bP= *_i32(a,uint32(b)+4)
bQ= *_i32(a,uint32(bP+s<<2))
E=bQ
e: *_i32(a,uint32(c)+12)=E
aP= -1
Z=Fn17088(m,c+12,c+4,24363016,aP,aP)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
if Z<0{t=C
goto c
}
if Z^2147483647<Y{t=C
goto c
}
aQ=s+1
if b==0{goto A
}
bS= *_i32(a,uint32(b))
aR=bS
B:if aQ<aR{s=aQ
Y=Y+Z
goto z
}
t=C
c:d=t
e=0
f=c
goto b
C:ag=u
F= -1
j=u
D:G= *_i32(a,uint32(l0))
v=0
if G==v{h=v
goto f
}
if j<0{h=v
goto f
}
a4= *_i32(a,uint32(G))
if a4<=j{h=v
goto f
}
a5= *_i32(a,uint32(G)+4)
a6= *_i32(a,uint32(a5+j<<2))
h=a6
f:a7= *_i32(a,uint32(h)+8)
if F!=a7{goto E
}
I=ag
ah=F
F:g=Fn17099(m,24362828)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if g==0{goto G
}
bk= *_i32(a,uint32(h))
ai=Fn19072(m,bk)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
*_i32(a,uint32(g))=ai
if ai==0{goto H
}
k= *_i32(a,uint32(g)+4)
L= *_i32(a,uint32(h)+4)
aj= *_i32(a,uint32(L)+4)
if uint32(aj)<=30{goto I
}
ak=0
J:if ak&10582!=0{goto K
}
by=Fn17048(m,k,L)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
if by!=0{goto i
}
d=0
e=g
f=c
goto b
n: *_i32(a,uint32(b)+24)=12273
goto o
p:ad= *_i32(a,uint32(l0))
if ad==0{goto L
}
a0= *_i32(a,uint32(ad))
ae=a0
M:if ae<=0{goto h
}
goto C
L:ae= -1
goto M
N:Fn17928(m)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
Fn17929(m,9131762,357,8711806)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
T=0
Fn17930(m,11,524303,T,T)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
d=T
e=g
f=c
goto b
E:i=Fn19435(m)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if i!=0{goto O
}
P:if i==0{goto d
}
a9=Fn19448(m,b,i)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if a9==0{goto Q
}
bf= *_i32(a,uint32(h)+8)
I=i
ah=bf
goto F
O: *_i32(a,uint32(i)+24)=12272
goto P
Q:Fn19439(m,i)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
Fn17928(m)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
Fn17929(m,9131762,339,8711806)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
H=0
Fn17930(m,11,524303,H,H)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
d=0
e=H
f=c
goto b
G:Fn17928(m)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
Fn17929(m,9131762,346,8711806)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
J=0
Fn17930(m,11,524301,J,J)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
d=0
e=J
f=c
goto b
H:Fn17928(m)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
Fn17929(m,9131762,351,8711806)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
K=0
Fn17930(m,11,524296,K,K)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
d=K
e=g
f=c
goto b
i:bA=Fn19448(m,I,g)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
if bA!=0{goto R
}
goto N
I:bp= *_i32(a,uint32(aj<<2)+uint32(_consts[116]))
ak=bp
goto J
K: *_i32(a,uint32(k)+4)=12
l=k+8
n=Fn17029(m,l,L)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
*_i32(a,uint32(k))=n
if n== -1{goto S
}
if n<=0{goto j
}
al= *_i32(a,uint32(l))
w=al
o=n
T:am=int32(*_u8(a,uint32(w)))
if uint32(am)<=127{goto U
}
an=0
V:if an!=0{goto W
}
x=0
X:ao=int32(*_u8(a,uint32(n+al-1+x)))
if uint32(ao)<=127{goto Y
}
ap=0
Z:if ap==0{goto aa
}
O=1
aq=x-O
if O<o+aq+O{x=aq
goto X
}
j:ar= *_i32(a,uint32(l))
aD=ar
aE=ar
ab: *_i32(a,uint32(k))=aE-aD
goto i
S:d=0
e=g
f=c
goto b
aa:bt= *_i32(a,uint32(l))
p=w
P=0
q=bt
ac:y=int32(*_i8(a,uint32(p)))
if y<0{goto ad
}
if uint32(y)<=127{goto ae
}
as=0
af:if as!=0{goto ag
}
R=int32(*_u8(a,uint32(p)))
if uint32(R-65)<26{goto ah
}
az=R
ai: *_u8(a,uint32(q))=uint8(az)
aj:aA=1
aB=p+aA
S=P+aA
ak:aC=q+1
if S<o+x{p=aB
P=S
q=aC
goto ac
}
bx= *_i32(a,uint32(l))
aD=bx
aE=aC
goto ab
U:br=int32(*_u16(a,uint32(am<<1)+uint32(_consts[115])))
an=base.B2i32(8&br!=0)
goto V
W:N=1
if N<o{w=w+N
o=o-N
goto T
}
goto j
Y:bs=int32(*_u16(a,uint32(ao<<1)+uint32(_consts[115])))
ap=base.B2i32(8&bs!=0)
goto Z
ad: *_u8(a,uint32(q))=uint8(y)
goto aj
ae:bu=int32(*_u16(a,uint32(y<<1)+uint32(_consts[115])))
as=base.B2i32(8&bu!=0)
goto af
ag:bv=32
*_u8(a,uint32(q))=uint8(bv)
at=p
au=P
al:av=1
aw=au+av
Q=at+av
ax=int32(*_u8(a,uint32(Q)))
if uint32(ax)<=127{goto am
}
ay=0
an:if ay!=0{at=Q
au=aw
goto al
}
aB=Q
S=aw
goto ak
am:bw=int32(*_u16(a,uint32(ax<<1)+uint32(_consts[115])))
ay=base.B2i32(8&bw!=0)
goto an
ah:az=R^32
goto ai
R:aF=j+1
aG= *_i32(a,uint32(l0))
if aG==0{goto ao
}
bC= *_i32(a,uint32(aG))
aH=bC
ap:if aH<=aF{goto h
}
ag=I
F=ah
j=aF
goto D
ao:aH= -1
goto ap
t:aI= -1
goto u
v:U=z
r=0
aq:A=0
if b==A{B=A
goto g
}
if r<0{B=A
goto g
}
bH= *_i32(a,uint32(b))
if bH<=r{B=A
goto g
}
bI= *_i32(a,uint32(b)+4)
bJ= *_i32(a,uint32(bI+r<<2))
B=bJ
g: *_i32(a,uint32(c)+8)=B
aJ= -1
V=Fn17088(m,c+8,0,24363016,aJ,aJ)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if V<0{goto d
}
if V^2147483647<U{goto d
}
aK=U+V
aL=r+1
if b==0{goto ar
}
bL= *_i32(a,uint32(b))
aM=bL
as:if aL<aM{U=aK
r=aL
goto aq
}
W=aK
goto w
ar:aM= -1
goto as
x:aN= -1
goto y
A:aR= -1
goto B
q: *_i32(a,uint32(b)+24)=12273
goto r
}
func Fn22597(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var ao,bE,bF,bG,b,bH,ap,bI,aq,ar,J,bJ,bK,bL,as,bM int32
var bN,bO,bP,bQ,bR,at,bS,bT,au,bU,bV,bW,bX,bY,av,bZ int32
var aw,b0,b1,b2,b3,b4,ax,b5,ay,b6,b7,b8,b9,ca,az,cb int32
var aA,cc,cd,ce,cf,cg,aB,ch,i,ci,K,aC,j,cj,ck,cl int32
var cm,e,cn,co,L,cp,cq,v,cr,cs,N,ct,aD,cu,cv,cw int32
var cx,cy,cz,cA,f,cB,cC,w,aE,x,O,cD,P,cE,aF,aG int32
var cF,aH,cG,y,Q,cH,R,cI,aI,aJ,cJ,aK,z,S,cK,T int32
var cL,aL,aM,cM,aN,cN,A,U,cO,V,cP,aO,aP,cQ,aQ,cR int32
var cS,cT,cU,cV,cW,aR,cX,cY,aS,cZ,c0,c1,c2,c3,c4,c5 int32
var aT,c6,c7,c8,c9,da,db,dc,dd,aU,de,df,dg,dh,aV,di int32
var dj,dk,dl,dm,dn,do,aW,dp,dq,dr,ds,dt,du,dv,dw,dx int32
var dy,dz,W,l,dA,p,aX,dB,dC,dD,dE,aY,dF,g,dG,X int32
var dH,aZ,a0,B,a1,dI,dJ,dK,dL,a2,Y,dM,a3,Z,a4,aa int32
var dN,a5,dO,dP,dQ,ab,dR,ac,a6,dS,n,a7,C,dT,dU,dV int32
var ad,dW,dX,c,k,dY,u,a8,q,a9,dZ,ba,bb,D,bc,bd int32
var be,E,ae,af,d0,ag,d1,r,bf,s,bg,d2,bh,bi,F,bj int32
var bk,bl,G,ah,ai,d3,aj,d4,bm,t,bn,d5,bo,bp,H,bq int32
var br,bs,I,ak,al,d6,am,d7,d,bt,bu,bv,d8,bw,an,bx int32
var d9,ea,by,bz,bA,eb,bB,ec,ed,o,bC,ee,ef,eg,eh,h int32
var bD,ei,ej,ek,el,em,en,eo int64
_,_,_,_,_,_,_,_=dl,dv,dx,d1,d4,d7,d9,ec
ao=0
bE=m.G0
bF=m.G4
if bE-bF<65536{goto w
}
bG=m.G0
b=bG+ -64
m.G0=b
bH= *_i32(a,uint32(l0)+8)
switch bH{case 0:goto x
case 1:goto y
default:h=ao
}
d:m.G0=b- -64
return h
w:base.Wasm_trap_unreachable()
for{}
y:dz= *(*int32)(unsafe.Add(a,_consts[117]))
*_i32(a,uint32(b)+56)=dz
ei= *(*int64)(unsafe.Add(a,_consts[118]))
*_i64(a,uint32(b)+48)=ei
ej= *(*int64)(unsafe.Add(a,_consts[119]))
*_i64(a,uint32(b)+40)=ej
ek= *(*int64)(unsafe.Add(a,_consts[120]))
*_i64(a,uint32(b)+32)=ek
el= *(*int64)(unsafe.Add(a,_consts[121]))
*_i64(a,uint32(b)+24)=el
em= *(*int64)(unsafe.Add(a,_consts[122]))
*_i64(a,uint32(b)+16)=em
en= *(*int64)(unsafe.Add(a,_consts[123]))
*_i64(a,uint32(b)+8)=en
eo= *(*int64)(unsafe.Add(a,_consts[124]))
*_i64(a,uint32(b))=eo
W=l0+20
l=l0+12
dA= *_i32(a,uint32(l0)+32)
p=dA
z:if p==0{goto A
}
g=0
dG=int32(*_u8(a,uint32(p)))
if dG==46{d=g
goto c
}
X=Fn37997(m,W)
a=m.M
dH=int32(*_u8(a,uint32(W)))
if dH!=0{goto B
}
n=p
C:a7=0
C= *_i32(a,uint32(l0)+4)
dT=int32(*_u8(a,uint32(C)))
if dT!=0{goto D
}
ad=a7
E:dW=Fn37997(m,C)
a=m.M
dX=Fn37997(m,n)
a=m.M
c=dW-ad+dX+2
k=Fn18827(m,c,9131400,602)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
if k==0{h=a7
goto d
}
u= *_i32(a,uint32(l0)+4)
a8=0
if c==a8{goto F
}
q=a8
G:a9=k+q
dZ=int32(*_u8(a,uint32(a9)))
if dZ==0{goto H
}
ba=q+1
if c!=ba{q=ba
goto G
}
ag=u
j:d1=Fn37997(m,ag)
a=m.M
if ad!=0{goto I
}
r=9440401
J:bf=0
if c==bf{goto K
}
s=bf
L:bg=k+s
d2=int32(*_u8(a,uint32(bg)))
if d2==0{goto M
}
bh=s+1
if c!=bh{s=bh
goto L
}
aj=r
k:d4=Fn37997(m,aj)
a=m.M
bm=0
if c==bm{goto N
}
t=bm
O:bn=k+t
d5=int32(*_u8(a,uint32(bn)))
if d5==0{goto P
}
bo=t+1
if c!=bo{t=bo
goto O
}
am=n
l:d7=Fn37997(m,am)
a=m.M
d=k
c:bt= *_i32(a,uint32(l0)+4)
if bt!=0{goto Q
}
bu=0
R:if bu==0{goto S
}
*(*int32)(unsafe.Add(a,_consts[22]))=0
bv= *_i32(a,uint32(l))
if bv!=0{goto T
}
bw=Fn38024(m,1,4104)
a=m.M
*_i32(a,uint32(l))=bw
if bw==0{goto U
}
an=Fn37776(m,bt)
a=m.M
bx= *_i32(a,uint32(l))
*_i32(a,uint32(bx))=an
if an!=0{bz=an
goto m
}
d9=28254668
ea= *(*int32)(unsafe.Add(a,_consts[22]))
Fn38023(m,bx)
a=m.M
*(*int32)(unsafe.Add(a,_consts[22]))=ea
by=0
*_i32(a,uint32(l))=by
o=by
e: *_i32(a,uint32(l0)+32)=o
bC= *(*int32)(unsafe.Add(a,_consts[22]))
*_i32(a,uint32(l0)+36)=bC
if o!=0{goto n
}
if bC!=0{goto n
}
*_i32(a,uint32(l0)+16)=1
n:if d==0{p=o
goto z
}
*_i32(a,uint32(b)+28)=d
ee=Fn37997(m,d)
a=m.M
*_i32(a,uint32(b)+32)=ee
ef=m.T0[l1].(func(*base.Module,int32,int32)int32)(m,b,l2)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
Fn18829(m,d,9131400,724)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
h=ef
goto d
x:ap= *_i32(a,uint32(l0))
if ap==0{goto V
}
bI= *_i32(a,uint32(ap)+4)
aq=bI
W:ar= *_i32(a,uint32(l0)+16)
if ar==0{goto X
}
aU=ar
Y: *_i32(a,uint32(b)+4)=l2
*_i32(a,uint32(b))=l1
de=Fn17877(m,aU,b)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
if de!=0{goto Z
}
h=0
goto d
V:aq=0
goto W
Z:dj= *_i32(a,uint32(l0)+16)
Fn17898(m,dj,l3,l4)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
dl=Fn17932(m)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
dn= *_i32(a,uint32(l0)+16)
do= *_i32(a,uint32(l0)+12)
aW=Fn17863(m,dn,do)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
dq= *_i32(a,uint32(l0)+12)
dr=Fn17216(m,dq)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
if dr==0{goto o
}
dt=Fn17921(m)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
if dt!=503841036{goto o
}
dv=Fn17933(m)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
h=aW
goto d
b: *_i32(a,uint32(l0)+44)=1
h=0
goto d
p:Fn17928(m)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
Fn17929(m,9131400,541,8556716)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
aV=0
Fn17930(m,57,524348,aV,aV)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
goto b
X:J=Fn17889(m)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
*_i32(a,uint32(l0)+16)=J
if J==0{goto aa
}
bN= *_i32(a,uint32(l0)+20)
bO=Fn17867(m,J,bN)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
if bO==0{goto ab
}
bT= *_i32(a,uint32(l0)+40)
switch bT-3{case 0:goto ac
case 1:goto ad
case 2:goto ae
case 3:goto af
default:i=ao
}
f:ci= *(*int32)(unsafe.Add(a,_consts[125]))
if ci!=0{goto ag
}
ah:c0= *_i32(a,uint32(l0)+16)
c1= *_i32(a,uint32(l0)+24)
c2=Fn17873(m,c0,aq,c1)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
if c2==0{goto ai
}
c7= *_i32(a,uint32(l0)+16)
c8=Fn17876(m,c7,15350)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
if c8==0{goto p
}
da= *_i32(a,uint32(l0)+16)
db=Fn17878(m,da,15351)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
if db==0{goto p
}
dd= *_i32(a,uint32(l0)+16)
aU=dd
goto Y
a:return 0
aa:Fn17928(m)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
Fn17929(m,9131400,410,8556716)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
as=0
Fn17930(m,57,524348,as,as)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
goto b
ab:Fn17928(m)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
Fn17929(m,9131400,417,8556716)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
at=0
Fn17930(m,57,524348,at,at)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
goto b
af:aA=8461198
cc= *_i32(a,uint32(l0)+16)
cd=Fn17868(m,cc,aA)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
if cd!=0{i=aA
goto f
}
Fn17928(m)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
Fn17929(m,9131400,465,8556716)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
aB=0
Fn17930(m,57,524348,aB,aB)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
goto b
ae:ay=8900504
b6= *_i32(a,uint32(l0)+16)
b7=Fn17868(m,b6,ay)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
if b7!=0{i=ay
goto f
}
Fn17928(m)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
Fn17929(m,9131400,457,8556716)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
az=0
Fn17930(m,57,524348,az,az)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
goto b
ad:aw=8703498
b0= *_i32(a,uint32(l0)+16)
b1=Fn17868(m,b0,aw)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
if b1!=0{i=aw
goto f
}
Fn17928(m)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
Fn17929(m,9131400,449,8556716)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
ax=0
Fn17930(m,57,524348,ax,ax)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
goto b
ac:au=8705029
bU= *_i32(a,uint32(l0)+16)
bV=Fn17868(m,bU,au)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
if bV!=0{i=au
goto f
}
Fn17928(m)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
Fn17929(m,9131400,432,8556716)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
av=0
Fn17930(m,57,524348,av,av)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
goto b
ag:K=24518128
aj:aC=0
j=Fn17882(m,aC,K,aC)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
if j==0{goto ak
}
cl= *_i32(a,uint32(l0))
cm=m.G0
e=cm-48
m.G0=e
if j==0{goto al
}
cq= *_i32(a,uint32(j)+24)
v=m.T0[cq].(func(*base.Module,int32)int32)(m,cl)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
if v==0{goto am
}
if i==0{goto g
}
cs= *_i32(a,uint32(j)+40)
if cs==0{goto g
}
N=0
if i==N{aD=N
goto an
}
ct=Fn37997(m,i)
a=m.M
aD=ct
an: *_i32(a,uint32(e)+16)= -1
*_i32(a,uint32(e)+12)=aD
*_i32(a,uint32(e)+8)=i
*_i32(a,uint32(e)+4)=4
*_i32(a,uint32(e))=8908572
*_i32(a,uint32(e)+36)=0
bD=0
*_i64(a,uint32(e)+28)=bD
*_i64(a,uint32(e)+20)=bD
cu= *_i32(a,uint32(j)+40)
cv=m.T0[cu].(func(*base.Module,int32,int32)int32)(m,v,e)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
if cv!=0{goto g
}
cx= *_i32(a,uint32(j)+28)
m.T0[cx].(func(*base.Module,int32))(m,v)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
f=N
h:m.G0=e+48
Fn17881(m,j)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
if f==0{goto b
}
if f==0{goto ao
}
cC= *_i32(a,uint32(f)+8)
w=cC
ap:aE= *_i32(a,uint32(l0)+20)
if aE==0{goto q
}
x=w
O=aE
aq:cD=int32(*_i8(a,uint32(x)))
P=Fn18778(m,cD)
a=m.M
cE=int32(*_i8(a,uint32(O)))
aF=Fn18778(m,cE)
a=m.M
if P!=aF{aH=aF
goto ar
}
aG=1
cF=int32(*_u8(a,uint32(x)))
if cF!=0{x=x+aG
O=O+aG
goto aq
}
aH=P
ar:if P-aH==0{goto q
}
cG= *_i32(a,uint32(l0)+20)
y=cG
Q=9254522
as:cH=int32(*_i8(a,uint32(y)))
R=Fn18778(m,cH)
a=m.M
cI=int32(*_i8(a,uint32(Q)))
aI=Fn18778(m,cI)
a=m.M
if R!=aI{aK=aI
goto at
}
aJ=1
cJ=int32(*_u8(a,uint32(y)))
if cJ!=0{y=y+aJ
Q=Q+aJ
goto as
}
aK=R
at:if R-aK!=0{goto i
}
z=w
S=8679029
au:cK=int32(*_i8(a,uint32(z)))
T=Fn18778(m,cK)
a=m.M
cL=int32(*_i8(a,uint32(S)))
aL=Fn18778(m,cL)
a=m.M
if T!=aL{aN=aL
goto av
}
aM=1
cM=int32(*_u8(a,uint32(z)))
if cM!=0{z=z+aM
S=S+aM
goto au
}
aN=T
av:if T-aN!=0{goto i
}
q:cN= *_i32(a,uint32(l0)+40)
if cN!=7{goto aw
}
ax:cR= *_i32(a,uint32(l0)+16)
cS=Fn17872(m,cR,f)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
if cS!=0{goto r
}
Fn17870(m,f)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
Fn17928(m)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
Fn17929(m,9131400,522,8556716)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
aR=0
Fn17930(m,57,524348,aR,aR)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
goto b
ak:Fn17881(m,0)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
goto b
al:Fn17928(m)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
Fn17929(m,9133673,237,8437352)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
L=0
Fn17930(m,60,786690,L,L)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
f=L
goto h
am:f=0
goto h
g:cz=Fn17869(m,j,v)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
f=cz
goto h
ao:w=0
goto ap
r:aS=K+16
cZ= *_i32(a,uint32(aS))
if cZ!=0{K=aS
goto aj
}
goto ah
i:Fn17870(m,f)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
goto r
aw:A=w
U=8436996
ay:cO=int32(*_i8(a,uint32(A)))
V=Fn18778(m,cO)
a=m.M
cP=int32(*_i8(a,uint32(U)))
aO=Fn18778(m,cP)
a=m.M
if V!=aO{aQ=aO
goto az
}
aP=1
cQ=int32(*_u8(a,uint32(A)))
if cQ!=0{A=A+aP
U=U+aP
goto ay
}
aQ=V
az:if V-aQ==0{goto i
}
goto ax
ai:Fn17928(m)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
Fn17929(m,9131400,529,8556716)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
aT=0
Fn17930(m,57,524348,aT,aT)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
goto b
o:dx=Fn17935(m)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
h=aW
goto d
A:aX=0
dB= *_i32(a,uint32(l0)+16)
if dB!=0{h=aX
goto d
}
Fn17928(m)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
Fn17929(m,9131400,694,8399032)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
dE= *_i32(a,uint32(l0)+36)
aY=0
Fn17930(m,2,dE,aY,aY)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
h=aX
goto d
B:aZ= *_i32(a,uint32(l0)+40)
if 6<uint32(aZ){d=g
goto c
}
if int32(1)<<(uint(aZ)%32)&97==0{d=g
goto c
}
a0=0
if X==a0{goto aA
}
B=a0
aB:a1=p+B
dI=int32(*_i8(a,uint32(a1)))
dJ=Fn18778(m,dI)
a=m.M
dK=int32(*_i8(a,uint32(W+B)))
dL=Fn18778(m,dK)
a=m.M
a2=dJ-dL
if a2!=0{Z=a2
goto s
}
Y=0
dM=int32(*_u8(a,uint32(a1)))
if dM==Y{Z=Y
goto s
}
a3=B+1
if uint32(a3)<uint32(X){B=a3
goto aB
}
Z=Y
s:a4=Z
aC:if a4!=0{d=g
goto c
}
aa=p+X
dN=int32(*_u8(a,uint32(aa)))
if dN!=46{d=g
goto c
}
a5=aa+1
dO=int32(*_u8(a,uint32(a5)))
if dO==114{goto aD
}
dQ= *_i32(a,uint32(l0)+40)
if dQ==6{d=g
goto c
}
ab=a5
aE:dR=int32(*_u8(a,uint32(ab)))
if 9<uint32((dR-48)&255){d=g
goto c
}
ac=ab+1
aF:a6=int32(*_u8(a,uint32(ac)))
if uint32((a6-48)&255)<10{ac=ac+1
goto aF
}
if a6&255!=0{d=g
goto c
}
dS= *_i32(a,uint32(l0)+32)
n=dS
goto C
aA:a4=0
goto aC
aD:dP= *_i32(a,uint32(l0)+40)
switch dP{case 0,6:ab=aa+2
goto aE
default:d=g
goto c
}
D:dU=Fn37997(m,C)
a=m.M
dV=int32(*_u8(a,uint32(dU+C-1)))
ad=base.B2i32(dV==47)
goto E
F:ag=u
goto j
H:if q==c-1{goto aG
}
bb=k+q
D=0
aH:bc=D+bb
bd=u+D
be=int32(*_u8(a,uint32(bd)))
if be==0{goto aI
}
*_u8(a,uint32(bc))=uint8(be)
E=D+1
if q^-1+c!=E{D=E
goto aH
}
ae=u+E
af=E+bb
t:d0=0
*_u8(a,uint32(af))=uint8(d0)
ag=ae
goto j
aG:ae=u
af=a9
goto t
aI:ae=bd
af=bc
goto t
I:r=9844351
goto J
K:aj=r
goto k
M:if s==c-1{goto aJ
}
bi=k+s
F=0
aK:bj=F+bi
bk=r+F
bl=int32(*_u8(a,uint32(bk)))
if bl==0{goto aL
}
*_u8(a,uint32(bj))=uint8(bl)
G=F+1
if s^-1+c!=G{F=G
goto aK
}
ah=r+G
ai=G+bi
u:d3=0
*_u8(a,uint32(ai))=uint8(d3)
aj=ah
goto k
aJ:ah=r
ai=bg
goto u
aL:ah=bk
ai=bj
goto u
N:am=n
goto l
P:if t==c-1{goto aM
}
bp=k+t
H=0
aN:bq=H+bp
br=n+H
bs=int32(*_u8(a,uint32(br)))
if bs==0{goto aO
}
*_u8(a,uint32(bq))=uint8(bs)
I=H+1
if t^-1+c!=I{H=I
goto aN
}
ak=n+I
al=I+bp
v:d6=0
*_u8(a,uint32(al))=uint8(d6)
am=ak
goto l
aM:ak=n
al=bn
goto v
aO:ak=br
al=bq
goto v
Q:bu=l
goto R
S: *(*int32)(unsafe.Add(a,_consts[22]))=28
o=0
goto e
m:bA=Fn37726(m,bz)
a=m.M
if bA==0{goto aP
}
eb= *_i32(a,uint32(l))
bB=4
ec=Fn18844(m,eb+bB,bA+9,4097)
a=m.M
ed= *_i32(a,uint32(l))
o=ed+bB
goto e
T:d8= *_i32(a,uint32(bv))
bz=d8
goto m
U: *(*int32)(unsafe.Add(a,_consts[22]))=48
o=0
goto e
aP:o=0
goto e
}
func Fn22665(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var bH,b,F,d,c,w,x,n,K,g,L,N,O,P,Q,R int32
var S,T,U,G,y,i,e,V,bI,W,X,Y,bJ,Z,aa,ab int32
var bK,ac,ad,ae,bL,af,ag,ah,bM,ai,aj,ak,al,bN,am,an int32
var ao,ap,bO,aq,ar,as,at,bP,au,av,aw,j,bQ,q,bR,p int32
var ax,bS,ay,az,bT,aA,aB,bU,aC,aD,aE,aF,bV,aG,aH,bW int32
var aI,aJ,bX,aK,aL,aM,bY,aN,bZ,b0,b1,b2,b3,b4,b5,b6 int32
var b7,b8,b9,ca,cb,cc,cd,ce,cf,cg,ch,ci,cj,ck,cl,cm int32
var cn,r,s,aO,o,aP,h,aQ,aR,aS,aT,aU,aV,aW,aX,aY int32
var z,H,k,f,aZ,co,a0,a1,a2,cp,a3,a4,a5,cq,a6,a7 int32
var a8,cr,a9,ba,bb,cs,bc,bd,be,bf,ct,bg,bh,bi,bj,cu int32
var bk,bl,bm,bn,cv,bo,A,t,cw,bp,cx,cy,cz,cA,cB,cC int32
var cD,cE,cF,cG,cH,cI,cJ,cK,cL,cM,cN,cO,cP,cQ,cR,cS int32
var cT,cU,cV,u,v,l,cW,B,cX,C,bq,cY,br,bs,cZ,bt int32
var bu,c0,bv,bw,bx,by,c1,bz,bA,c2,bB,bC,c3,bD,bE,bF int32
var bG,D,E int32
var I,J int64
bH=m.G0
b=bH-32
m.G0=b
F=base.I32_div_s(l2,int32(8))
if 4294967232<=uint32(l2-65){goto F
}
G:m.G0=b+32
return
F:d=base.I32_div_s(l2+7,int32(8))
c=l2-F<<3
w= *_i32(a,uint32(l5)+4)
x= *_i32(a,uint32(l5))
if l6!=0{goto H
}
if uint32(l3)<uint32(d){D=x
E=w
goto a
}
o=8-c
aP=d-1
h=b+F
aQ=h+2
aR=h+3
aS=h+4
aT=h+5
aU=h+6
aV=h+7
aW=l0
aX=l1
aY=l3
z=w
H=x
I: *_i32(a,uint32(b)+28)=z
*_i32(a,uint32(b)+24)=H
Fn20497(m,b+24,l4,1)
a=m.M
k=aW+d
f=0
switch aP{case 0:bk=k
bl=f
bm=f
goto d
case 1:bg=k
bh=f
bi=f
goto e
case 2:bc=k
bd=f
be=f
goto f
case 3:a9=k
ba=f
goto g
case 4:a6=k
a7=f
goto h
case 5:a3=k
a4=f
goto i
case 6:a0=k
a1=f
goto j
case 7:goto J
default:bo=k
A=f
t=f
}
K:if l2==32{goto L
}
if base.B2i32(l2!=64)==0{u=t
v=A
goto b
}
*_i32(a,uint32(b)+12)=A
*_i32(a,uint32(b)+8)=t
*_i32(a,uint32(b)+4)=z
*_i32(a,uint32(b))=H
if c!=0{goto M
}
J= *_i64(a,uint32(h))
*_i64(a,uint32(b))=J
u=base.I32_wrap_i64(J)
v=base.I32_wrap_i64(int64(uint64(J)>>32))
b:l=aX+d
cW= *_i32(a,uint32(b)+28)
B=cW^A
cX= *_i32(a,uint32(b)+24)
C=cX^t
switch aP{case 0:bD=l
goto k
case 1:bB=l
goto l
case 2:bz=l
goto m
case 3:bx=l
goto n
case 4:bv=l
goto o
case 5:bt=l
goto p
case 6:br=l
goto q
case 7:goto N
default:bF=l
}
O:bG=aY-d
if uint32(d)<=uint32(bG){aW=bo+d
aX=bF+d
aY=bG
z=v
H=u
goto I
}
D=u
E=v
a: *_i32(a,uint32(l5)+4)=E
*_i32(a,uint32(l5))=D
goto G
H:if uint32(l3)<uint32(d){D=x
E=w
goto a
}
n=8-c
K=d-1
g=b+F
L=g+2
N=g+3
O=g+4
P=g+5
Q=g+6
R=g+7
S=l0
T=l1
U=l3
G=x
y=w
P: *_i32(a,uint32(b)+28)=y
*_i32(a,uint32(b)+24)=G
Fn20497(m,b+24,l4,1)
a=m.M
i=S+d
e=0
switch K{case 0:aq=i
ar=e
as=e
goto r
case 1:am=i
an=e
ao=e
goto s
case 2:ai=i
aj=e
ak=e
goto t
case 3:af=i
ag=e
goto u
case 4:ac=i
ad=e
goto v
case 5:Z=i
aa=e
goto w
case 6:W=i
X=e
goto x
case 7:goto Q
default:au=i
av=e
aw=e
}
R:j=T+d
bQ= *_i32(a,uint32(b)+28)
q=bQ^av
bR= *_i32(a,uint32(b)+24)
p=bR^aw
switch K{case 0:aK=j
goto y
case 1:aI=j
goto z
case 2:aG=j
goto A
case 3:aE=j
goto B
case 4:aC=j
goto C
case 5:aA=j
goto D
case 6:ay=j
goto E
case 7:goto S
default:aM=j
}
T:if l2==32{goto U
}
if base.B2i32(l2!=64)==0{goto V
}
*_i32(a,uint32(b)+12)=q
*_i32(a,uint32(b)+8)=p
*_i32(a,uint32(b)+4)=y
*_i32(a,uint32(b))=G
if c!=0{goto W
}
I= *_i64(a,uint32(g))
*_i64(a,uint32(b))=I
r=base.I32_wrap_i64(I)
s=base.I32_wrap_i64(int64(uint64(I)>>32))
c:aO=U-d
if uint32(d)<=uint32(aO){S=au+d
T=aM+d
U=aO
G=r
y=s
goto P
}
D=r
E=s
goto a
r:at=aq-1
bP=int32(*_u8(a,uint32(at)))
au=at
av=ar
aw=as|bP
goto R
s:ap=am-1
bO=int32(*_u8(a,uint32(ap)))
aq=ap
ar=an
as=bO<<8|ao
goto r
t:al=ai-1
bN=int32(*_u8(a,uint32(al)))
am=al
an=aj
ao=bN<<16|ak
goto s
u:ah=af-1
bM=int32(*_u8(a,uint32(ah)))
ai=ah
aj=ag
ak=bM<<24
goto t
v:ae=ac-1
bL=int32(*_u8(a,uint32(ae)))
af=ae
ag=ad|bL
goto u
w:ab=Z-1
bK=int32(*_u8(a,uint32(ab)))
ac=ab
ad=bK<<8|aa
goto v
x:Y=W-1
bJ=int32(*_u8(a,uint32(Y)))
Z=Y
aa=bJ<<16|X
goto w
Q:V=i-1
bI=int32(*_u8(a,uint32(V)))
W=V
X=bI<<24
goto x
y:aL=aK-1
*_u8(a,uint32(aL))=uint8(p)
aM=aL
goto T
z:aJ=aI-1
bX=int32(uint32(p)>>8)
*_u8(a,uint32(aJ))=uint8(bX)
aK=aJ
goto y
A:aH=aG-1
bW=int32(uint32(p)>>16)
*_u8(a,uint32(aH))=uint8(bW)
aI=aH
goto z
B:aF=aE-1
bV=int32(uint32(p)>>24)
*_u8(a,uint32(aF))=uint8(bV)
aG=aF
goto A
C:aD=aC-1
*_u8(a,uint32(aD))=uint8(q)
aE=aD
goto B
D:aB=aA-1
bU=int32(uint32(q)>>8)
*_u8(a,uint32(aB))=uint8(bU)
aC=aB
goto C
E:az=ay-1
bT=int32(uint32(q)>>16)
*_u8(a,uint32(az))=uint8(bT)
aA=az
goto D
S:ax=j-1
bS=int32(uint32(q)>>24)
*_u8(a,uint32(ax))=uint8(bS)
ay=ax
goto E
U:r=y
s=p
goto c
V:r=p
s=q
goto c
W:bY=int32(*_u8(a,uint32(g)))
aN=g+1
bZ=int32(*_u8(a,uint32(aN)))
b0=int32(int64(bY<<(uint(c)%32))|int64(int32(uint32(bZ)>>(uint(n)%32))))
*_u8(a,uint32(b))=uint8(b0)
b1=int32(*_u8(a,uint32(aN)))
b2=int32(*_u8(a,uint32(L)))
b3=int32(int64(b1<<(uint(c)%32))|int64(int32(uint32(b2)>>(uint(n)%32))))
*_u8(a,uint32(b)+1)=uint8(b3)
b4=int32(*_u8(a,uint32(L)))
b5=int32(*_u8(a,uint32(N)))
b6=int32(int64(b4<<(uint(c)%32))|int64(int32(uint32(b5)>>(uint(n)%32))))
*_u8(a,uint32(b)+2)=uint8(b6)
b7=int32(*_u8(a,uint32(N)))
b8=int32(*_u8(a,uint32(O)))
b9=int32(int64(b7<<(uint(c)%32))|int64(int32(uint32(b8)>>(uint(n)%32))))
*_u8(a,uint32(b)+3)=uint8(b9)
ca=int32(*_u8(a,uint32(O)))
cb=int32(*_u8(a,uint32(P)))
cc=int32(int64(ca<<(uint(c)%32))|int64(int32(uint32(cb)>>(uint(n)%32))))
*_u8(a,uint32(b)+4)=uint8(cc)
cd=int32(*_u8(a,uint32(P)))
ce=int32(*_u8(a,uint32(Q)))
cf=int32(int64(cd<<(uint(c)%32))|int64(int32(uint32(ce)>>(uint(n)%32))))
*_u8(a,uint32(b)+5)=uint8(cf)
cg=int32(*_u8(a,uint32(Q)))
ch=int32(*_u8(a,uint32(R)))
ci=int32(int64(cg<<(uint(c)%32))|int64(int32(uint32(ch)>>(uint(n)%32))))
*_u8(a,uint32(b)+6)=uint8(ci)
cj=int32(*_u8(a,uint32(R)))
ck=int32(*_u8(a,uint32(g+8)))
cl=int32(int64(cj<<(uint(c)%32))|int64(int32(uint32(ck)>>(uint(n)%32))))
*_u8(a,uint32(b)+7)=uint8(cl)
cm= *_i32(a,uint32(b))
cn= *_i32(a,uint32(b)+4)
r=cm
s=cn
goto c
d:bn=bk-1
cv=int32(*_u8(a,uint32(bn)))
bo=bn
A=bl
t=bm|cv
goto K
e:bj=bg-1
cu=int32(*_u8(a,uint32(bj)))
bk=bj
bl=bh
bm=cu<<8|bi
goto d
f:bf=bc-1
ct=int32(*_u8(a,uint32(bf)))
bg=bf
bh=bd
bi=ct<<16|be
goto e
g:bb=a9-1
cs=int32(*_u8(a,uint32(bb)))
bc=bb
bd=ba
be=cs<<24
goto f
h:a8=a6-1
cr=int32(*_u8(a,uint32(a8)))
a9=a8
ba=a7|cr
goto g
i:a5=a3-1
cq=int32(*_u8(a,uint32(a5)))
a6=a5
a7=cq<<8|a4
goto h
j:a2=a0-1
cp=int32(*_u8(a,uint32(a2)))
a3=a2
a4=cp<<16|a1
goto i
J:aZ=k-1
co=int32(*_u8(a,uint32(aZ)))
a0=aZ
a1=co<<24
goto j
L:u=z
v=t
goto b
M:cw=int32(*_u8(a,uint32(h)))
bp=h+1
cx=int32(*_u8(a,uint32(bp)))
cy=int32(int64(cw<<(uint(c)%32))|int64(int32(uint32(cx)>>(uint(o)%32))))
*_u8(a,uint32(b))=uint8(cy)
cz=int32(*_u8(a,uint32(bp)))
cA=int32(*_u8(a,uint32(aQ)))
cB=int32(int64(cz<<(uint(c)%32))|int64(int32(uint32(cA)>>(uint(o)%32))))
*_u8(a,uint32(b)+1)=uint8(cB)
cC=int32(*_u8(a,uint32(aQ)))
cD=int32(*_u8(a,uint32(aR)))
cE=int32(int64(cC<<(uint(c)%32))|int64(int32(uint32(cD)>>(uint(o)%32))))
*_u8(a,uint32(b)+2)=uint8(cE)
cF=int32(*_u8(a,uint32(aR)))
cG=int32(*_u8(a,uint32(aS)))
cH=int32(int64(cF<<(uint(c)%32))|int64(int32(uint32(cG)>>(uint(o)%32))))
*_u8(a,uint32(b)+3)=uint8(cH)
cI=int32(*_u8(a,uint32(aS)))
cJ=int32(*_u8(a,uint32(aT)))
cK=int32(int64(cI<<(uint(c)%32))|int64(int32(uint32(cJ)>>(uint(o)%32))))
*_u8(a,uint32(b)+4)=uint8(cK)
cL=int32(*_u8(a,uint32(aT)))
cM=int32(*_u8(a,uint32(aU)))
cN=int32(int64(cL<<(uint(c)%32))|int64(int32(uint32(cM)>>(uint(o)%32))))
*_u8(a,uint32(b)+5)=uint8(cN)
cO=int32(*_u8(a,uint32(aU)))
cP=int32(*_u8(a,uint32(aV)))
cQ=int32(int64(cO<<(uint(c)%32))|int64(int32(uint32(cP)>>(uint(o)%32))))
*_u8(a,uint32(b)+6)=uint8(cQ)
cR=int32(*_u8(a,uint32(aV)))
cS=int32(*_u8(a,uint32(h+8)))
cT=int32(int64(cR<<(uint(c)%32))|int64(int32(uint32(cS)>>(uint(o)%32))))
*_u8(a,uint32(b)+7)=uint8(cT)
cU= *_i32(a,uint32(b))
cV= *_i32(a,uint32(b)+4)
u=cU
v=cV
goto b
k:bE=bD-1
*_u8(a,uint32(bE))=uint8(C)
bF=bE
goto O
l:bC=bB-1
c3=int32(uint32(C)>>8)
*_u8(a,uint32(bC))=uint8(c3)
bD=bC
goto k
m:bA=bz-1
c2=int32(uint32(C)>>16)
*_u8(a,uint32(bA))=uint8(c2)
bB=bA
goto l
n:by=bx-1
c1=int32(uint32(C)>>24)
*_u8(a,uint32(by))=uint8(c1)
bz=by
goto m
o:bw=bv-1
*_u8(a,uint32(bw))=uint8(B)
bx=bw
goto n
p:bu=bt-1
c0=int32(uint32(B)>>8)
*_u8(a,uint32(bu))=uint8(c0)
bv=bu
goto o
q:bs=br-1
cZ=int32(uint32(B)>>16)
*_u8(a,uint32(bs))=uint8(cZ)
bt=bs
goto p
N:bq=l-1
cY=int32(uint32(B)>>24)
*_u8(a,uint32(bq))=uint8(cY)
br=bq
goto q
}
func Fn23065(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var aJ,aK,aL,b,aM,I,aN,Y,aO,g,aP,J,aQ,aR,t,Z int32
var aS,k,aa,p,u,aT,aU,aV,aW,aX,aY,ab,aZ,a0,a1,a2 int32
var a3,a4,z,K,A,q,B,ac,a5,ad,L,ae,N,af,h,a6 int32
var ag,a7,a8,a9,ba,ah,bb,bc,bd,O,be,ai,aj,bf,bg,bh int32
var P,Q,R,ak,al,am,an,l,n,f,S,d,bi,ao,bj,bk int32
var ap,aq,ar,bl,i,C,as,at,bm,bn,au,bo,bp,bq,av,br int32
var aw,ax,bs,bt,bu,v,bv,bw,ay,bx,by,bz,bA,bB,bC,bD int32
var bE,az,bF,aA,bG,c,bH,bI,bJ,bK,D,bL,bM,aB,T,aC int32
var aD,w,bN,bO,bP,bQ,bR,bS,aE,bT,bU,bV,bW,bX,bY,E int32
var x,F,r,bZ,G,b0,b1,b2,b3,aF,b4,o,y,U,H,V int32
var W,aG,j,s,aH,b5,e int32
var b6,aI,X,b7 int64
_=bo
aJ=m.G0
aK=m.G4
if aJ-aK<65536{goto r
}
aL=m.G0
b=aL-96
m.G0=b
aM=int32(*_u16(a,uint32(l0)+70))
I= *_i32(a,uint32(l0)+116)
aN=int32(*_u16(a,uint32(I)+24))
if uint32(aN)<=uint32(aM){goto s
}
g= *_i32(a,uint32(l0)+20)
Fn23008(m,l0)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
J= *_i32(a,uint32(l0)+40)
aQ= *_i32(a,uint32(I)+56)
aR= *_i32(a,uint32(g)+40)
t=int32(*_u16(a,uint32(l0)+48))
if uint32(aR-t)<uint32(J-aQ){goto t
}
if uint32(l1)<uint32(t){goto u
}
A=0
q=l2
B=l1-t
ac=l3
v:if A!=0{j=A
s=q
goto d
}
if q==0{j=A
s=q
goto d
}
a5= *_i32(a,uint32(g)+40)
ad=int32(*_u16(a,uint32(l0)+48))
L= *_i32(a,uint32(J+ad))
ae=8
N=int32(uint32((L^base.I32_rotr(L,int32(16)))&-16711936)>>(uint(ae)%32))^base.I32_rotr(L,ae)
*_i32(a,uint32(b)+88)=N
af=4
h=a5-af
a6=int32(*_u8(a,uint32(l0)+1))
if a6&af==0{goto w
}
bh= *_i32(a,uint32(l0)+12)
P=base.I32_div_u_s(B,h)
Q= *_i32(a,uint32(bh+P<<2))
if Q==0{goto h
}
*_i32(a,uint32(b)+88)=Q
ak=P
al=Q
am=B-P*h
x:if l4!=0{goto y
}
an=2
z:l=q
n=al
f=am
S=ak<<2
d=ac
A:bi= *_i32(a,uint32(g)+48)
if uint32(bi)<uint32(n){goto B
}
bk= *_i32(a,uint32(l0)+12)
ap=bk+S
*_i32(a,uint32(ap))=n
if uint32(h)<=uint32(f){goto C
}
if uint32(h)<uint32(l+f){goto D
}
i=l
E:if l4|f!=0{goto c
}
C= *_i32(a,uint32(g))
as= *_i32(a,uint32(C)+64)
at= *_i32(a,uint32(as))
if at==0{goto c
}
bm= *_i32(a,uint32(C)+228)
bn= *_i32(a,uint32(bm))
if bn!=0{goto c
}
au= *_i32(a,uint32(C)+232)
if au!=0{goto F
}
aw=as
ax=at
G:bs= *_i32(a,uint32(ax)+48)
bt=m.T0[bs].(func(*base.Module,int32)int32)(m,aw)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
if bt&32768==0{goto c
}
v=d-4
if uint32(v)<uint32(l3){goto c
}
bv= *_i32(a,uint32(v))
bw= *_i32(a,uint32(g))
ay= *_i32(a,uint32(bw)+64)
b7=int64(*_u32(a,uint32(g)+36))
bx= *_i32(a,uint32(ay))
by= *_i32(a,uint32(bx)+8)
bz=m.T0[by].(func(*base.Module,int32,int32,int32,int64)int32)(m,ay,v,i+4,b7*base.I64_extend_i32_u(n-1))
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
bB=int32(*_u8(a,uint32(d-1)))
bC=int32(*_u8(a,uint32(d-3)))
bD=int32(*_u8(a,uint32(v)))
bE=int32(*_u8(a,uint32(d-2)))
*_i32(a,uint32(b)+88)=bB|(bC<<16|bD<<24|bE<<8)
*_i32(a,uint32(v))=bv
o=bz
y=0
e:U=l-i
if U==0{e=o
goto b
}
if o!=0{j=o
s=U
goto d
}
H=U
V=y
W=i+d
i:aG= *_i32(a,uint32(b)+88)
if aG!=0{l=H
n=aG
f=V
S=S+4
d=W
goto A
}
j=0
s=H
d:if j!=0{e=j
goto b
}
if s==0{e=j
goto b
}
*_i32(a,uint32(b)+24)=9116851
*_i32(a,uint32(b)+20)=78548
*_i32(a,uint32(b)+16)=8713303
aH=11
Fn22847(m,aH,9158234,b+16)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
e=aH
b:m.G0=b+96
return e
r:base.Wasm_trap_unreachable()
for{}
s: *_i32(a,uint32(b)+72)=9116851
*_i32(a,uint32(b)+68)=78370
*_i32(a,uint32(b)+64)=8713303
Y=11
Fn22847(m,Y,9158234,b- -64)
a=m.M
aO=m.ExcPending
if aO==0{e=Y
goto b
}
a:return 0
t: *_i32(a,uint32(b)+8)=9116851
*_i32(a,uint32(b)+4)=78385
*_i32(a,uint32(b))=8713303
Z=11
Fn22847(m,Z,9158234,b)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
e=Z
goto b
u:if uint32(t)<uint32(l1+l2){goto H
}
k=l2
I:aa=l1+J
if l4!=0{goto J
}
if k==0{goto f
}
base.MemoryCopy(m,l3,aa,k)
f:K=0
j:A=K
q=l2-k
B=0
ac=l3+k
goto v
H:k=t-l1
goto I
J:p= *_i32(a,uint32(I)+72)
u= *_i32(a,uint32(p)+20)
aT=int32(*_u8(a,uint32(p)+28))
if aT&4==0{goto k
}
aU= *_i32(a,uint32(u)+28)
aV= *_i32(a,uint32(p)+24)
if uint32(aU)<uint32(aV){goto k
}
aW= *_i32(a,uint32(u)+104)
if aW==0{goto K
}
aX=Fn22942(m,p)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
z=aX
l:if z!=0{K=z
goto j
}
K:if k==0{goto f
}
base.MemoryCopy(m,aa,l3,k)
goto f
k:ab= *_i32(a,uint32(u)+44)
if ab!=0{K=ab
goto j
}
aZ= *_i32(a,uint32(u)+156)
a0= *_i32(a,uint32(u)+168)
if uint32(a0)<uint32(aZ){goto L
}
a3=Fn22944(m,p)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
z=a3
goto l
L:a1=Fn22943(m,p)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
z=a1
goto l
h:R=0
if N==R{j=R
s=q
goto d
}
ak=R
al=N
am=B
goto x
w:b6=int64(*_u32(a,uint32(l0)+44))
aI=base.I64_extend_i32_u(h)
X=base.I64_div_s(b6+(aI+(base.I64_extend_i32_u(ad)^-1)),aI)
ag= *_i32(a,uint32(l0)+12)
if ag==0{goto m
}
a7= *(*int32)(unsafe.Add(a,_consts[126]))
a8=m.T0[a7].(func(*base.Module,int32)int32)(m,ag)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if base.I64_extend_i32_s(a8)<X<<2{goto m
}
ba= *_i32(a,uint32(l0)+12)
ai=ba
M:aj=base.I32_wrap_i64(X)<<2
if aj!=0{goto N
}
O:bf=int32(*_u8(a,uint32(l0)+1))
bg=bf|4
*_u8(a,uint32(l0)+1)=uint8(bg)
goto h
m:ah= *(*int32)(unsafe.Add(a,_consts[127]))
if ah==0{goto P
}
bb=m.T0[ah].(func(*base.Module,int32)int32)(m,413)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if bb!=0{e=7
goto b
}
P:bd= *_i32(a,uint32(l0)+12)
O=Fn22861(m,bd,X<<3)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if O!=0{*_i32(a,uint32(l0)+12)=O
ai=O
goto M
}
e=7
goto b
N:base.MemoryFill(m,ai,int32(0),aj)
goto O
y:an=0
goto z
B: *_i32(a,uint32(b)+40)=9116851
*_i32(a,uint32(b)+36)=78458
*_i32(a,uint32(b)+32)=8713303
ao=11
Fn22847(m,ao,9158234,b+32)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
e=ao
goto b
C:aq= *_i32(a,uint32(ap+4))
if aq!=0{goto Q
}
ar=Fn23216(m,g,n,0,b+88)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
if ar!=0{j=ar
s=l
goto d
}
H=l
V=f-h
W=d
goto i
Q: *_i32(a,uint32(b)+88)=aq
H=l
V=f-h
W=d
goto i
D:i=h-f
goto E
c:az= *_i32(a,uint32(g))
bF= *_i32(a,uint32(az)+220)
aA=m.T0[bF].(func(*base.Module,int32,int32,int32,int32)int32)(m,az,n,b+92,an)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
if aA!=0{o=aA
y=f
goto e
}
c= *_i32(a,uint32(b)+92)
if l4==0{goto n
}
bH= *_i32(a,uint32(c)+32)
if bH==1{goto R
}
S:bK=int32(*_u8(a,uint32(c)+28))
if bK&32==0{goto T
}
D= *_i32(a,uint32(c)+20)
bL= *_i32(a,uint32(D)+144)
*_i32(a,uint32(D)+144)=c
*_i32(a,uint32(c)+16)=bL
bM= *_i32(a,uint32(D)+128)
*_i32(a,uint32(D)+128)=bM-1
U: *_i32(a,uint32(b)+56)=9116851
*_i32(a,uint32(b)+52)=78528
*_i32(a,uint32(b)+48)=8713303
aF=11
Fn22847(m,aF,9158234,b+48)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
e=aF
goto b
F: *_i32(a,uint32(b)+92)=0
bo=Fn23189(m,au,n,b+92)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
bq= *_i32(a,uint32(b)+92)
if bq!=0{goto c
}
av= *_i32(a,uint32(C)+64)
br= *_i32(a,uint32(av))
aw=av
ax=br
goto G
T:Fn22906(m,c)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
goto U
n:aB= *_i32(a,uint32(c)+4)
T= *_i32(a,uint32(aB))
aC=8
*_i32(a,uint32(b)+88)=int32(uint32((T^base.I32_rotr(T,int32(16)))&-16711936)>>(uint(aC)%32))^base.I32_rotr(T,aC)
aD=f+aB+4
if l4!=0{goto V
}
if i==0{goto g
}
base.MemoryCopy(m,d,aD,i)
g:x=0
o:F=0
r= *_i32(a,uint32(b)+92)
if r==F{o=x
y=F
goto e
}
bZ=int32(*_u8(a,uint32(r)+28))
if bZ&32!=0{goto W
}
Fn22906(m,r)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
o=x
y=F
goto e
R:bI= *_i32(a,uint32(c)+8)
bJ=int32(*_u8(a,uint32(bI)))
if bJ==0{goto n
}
goto S
V:w= *_i32(a,uint32(c)+20)
bN=int32(*_u8(a,uint32(c)+28))
if bN&4==0{goto p
}
bO= *_i32(a,uint32(w)+28)
bP= *_i32(a,uint32(c)+24)
if uint32(bO)<uint32(bP){goto p
}
bQ= *_i32(a,uint32(w)+104)
if bQ==0{goto X
}
bR=Fn22942(m,c)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
E=bR
q:if E!=0{x=E
goto o
}
X:if i==0{goto g
}
base.MemoryCopy(m,aD,d,i)
goto g
p:aE= *_i32(a,uint32(w)+44)
if aE!=0{x=aE
goto o
}
bT= *_i32(a,uint32(w)+156)
bU= *_i32(a,uint32(w)+168)
if uint32(bU)<uint32(bT){goto Y
}
bX=Fn22944(m,c)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
E=bX
goto q
Y:bV=Fn22943(m,c)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
E=bV
goto q
W:G= *_i32(a,uint32(r)+20)
b0= *_i32(a,uint32(G)+144)
*_i32(a,uint32(G)+144)=r
*_i32(a,uint32(r)+16)=b0
b1= *_i32(a,uint32(G)+128)
*_i32(a,uint32(G)+128)=b1-1
o=x
y=F
goto e
}
func Fn23130(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,s,ag,ah,ai,b,t,c,u,C,D,v,aj,ak,E,al int32
var j,F,am,an,ao,ap,G,aq,H,ar,as,at,au,av,I,J int32
var w,K,L,aw,ax,x,ay,k,az,aA,aB,N,aC,O,aD,aE int32
var aF,aG,aH,P,l,Q,f,g,h,i,aI,R,aJ,n,aK,aL int32
var aM,S,aN,T,aO,aP,aQ,aR,aS,o,U,p,aT,V,W,aU int32
var aV,aW,aX,aY,aZ,a0,a1,a2,X,Y,Z,a3,q,a4,a5,a6 int32
var aa,a7,ab,a8,a9,ba,bb,bc,ac,y,z,A,B,ad,bd,d int32
var ae,r,af int64
_,_=aZ,a2
e=l1
s=0
ag=m.G0
ah=m.G4
if ag-ah<65536{goto n
}
ai=m.G0
b=ai-208
m.G0=b
t=int32(*_u8(a,uint32(l0)+16))
if e<=t{d=s
goto a
}
c= *_i32(a,uint32(l0)+8)
u=int32(*_u8(a,uint32(c)+28))
if u!=t{goto o
}
if e!=1{goto p
}
q:D=1
if uint32((u-D)&255)<=uint32(D){goto r
}
E=0
*_u16(a,uint32(b)+146)=uint16(E)
*_i64(a,uint32(b)+160)=1
j=E
s: *_u16(a,uint32(b)+144)=uint16(j)
F= *(*int32)(unsafe.Add(a,_consts[128]))
*_i64(a,uint32(b)+152)=base.I64_extend_i32_s(F)
am=int32(*_u16(a,uint32(l0)+18))
if am&3==1{goto t
}
as= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(b)+128)=b+144
at= *(*int32)(unsafe.Add(a,_consts[129]))
au=m.T0[at].(func(*base.Module,int32,int32,int32)int32)(m,as,8,b+128)
a=m.M
av=m.ExcPending
if av!=0{goto b
}
I=au
u:if I==0{goto h
}
v:J=5
w= *(*int32)(unsafe.Add(a,_consts[22]))
switch w-2{case 0,4,8,25,44:d=J
goto a
case 1,2,3,5,6,7,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43:goto w
default:}
switch w-63{case 0:K=3
goto x
default:case 10:d=J
goto a
}
w:K=3850
x: *_i32(a,uint32(l0)+20)=w
d=K
a:m.G0=b+208
return d
n:base.Wasm_trap_unreachable()
for{}
i:d=0
goto a
d: *_u8(a,uint32(c)+28)=uint8(e)
*_u8(a,uint32(l0)+16)=uint8(e)
goto i
y:ad=1
*_i32(a,uint32(c)+20)=ad
bd= *_i32(a,uint32(c)+24)
*_i32(a,uint32(c)+24)=bd+ad
goto d
e:W= *_i32(a,uint32(l0)+36)
if W==0{goto f
}
aU=int32(*_u8(a,uint32(l0)+18))
if aU&1!=0{goto f
}
aV= *_i32(a,uint32(W))
r=0
*_i64(a,uint32(b)+192)=r
*_i64(a,uint32(b)+184)=r
*_i64(a,uint32(b)+176)=r
*_i64(a,uint32(b)+200)=r
*_i64(a,uint32(b)+192)=1
*_i64(a,uint32(b)+184)=128
aW=1
*_u16(a,uint32(b)+176)=uint16(aW)
aX= *_i32(a,uint32(aV)+12)
*_i32(a,uint32(b)+32)=b+176
aY= *(*int32)(unsafe.Add(a,_consts[129]))
aZ=m.T0[aY].(func(*base.Module,int32,int32,int32)int32)(m,aX,7,b+32)
a=m.M
a0=m.ExcPending
if a0!=0{goto b
}
a1=int32(*_u16(a,uint32(b)+176))
if a1==2{goto f
}
d=5
goto a
j: *_i64(a,uint32(b)+160)=510
ax= *(*int32)(unsafe.Add(a,_consts[128]))
ae=base.I64_extend_i32_s(ax+2)
*_i64(a,uint32(b)+152)=ae
x=1
ay=int32(*_u16(a,uint32(l0)+18))
if ay&3==x{goto z
}
aE= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(b)+96)=b+144
aF= *(*int32)(unsafe.Add(a,_consts[129]))
aG=m.T0[aF].(func(*base.Module,int32,int32,int32)int32)(m,aE,8,b+96)
a=m.M
aH=m.ExcPending
if aH!=0{goto b
}
P=aG
A:if P!=0{goto k
}
g=0
h=x
i=s
c: *_i64(a,uint32(b)+160)=1
aI=2
*_u16(a,uint32(b)+144)=uint16(aI)
R= *(*int32)(unsafe.Add(a,_consts[128]))
*_i64(a,uint32(b)+152)=base.I64_extend_i32_s(R)
aJ=int32(*_u16(a,uint32(l0)+18))
if aJ&3==1{goto B
}
aP= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(b)+64)=b+144
aQ= *(*int32)(unsafe.Add(a,_consts[129]))
aR=m.T0[aQ].(func(*base.Module,int32,int32,int32)int32)(m,aP,8,b- -64)
a=m.M
aS=m.ExcPending
if aS!=0{goto b
}
o=aR
g:U=h&base.B2i32(o!=0)
if U!=0{goto C
}
p=g
D:switch p{case 0:goto y
default:case 5:d=p
goto a
}
aT= *(*int32)(unsafe.Add(a,_consts[22]))
if U!=0{goto E
}
V=i
F: *_i32(a,uint32(l0)+20)=V
d=p
goto a
G:if j!=0{goto e
}
goto j
l:aw= *_i32(a,uint32(c)+20)
if aw<=1{goto e
}
d=5
goto a
p:al=0
*_u16(a,uint32(b)+146)=uint16(al)
*_i64(a,uint32(b)+160)=1
if e!=4{goto e
}
if t!=2{goto l
}
j=1
goto s
o:C=5
if 1<uint32(e){d=C
goto a
}
if uint32(u)<=2{goto q
}
d=C
goto a
r:v=1
*_u8(a,uint32(l0)+16)=uint8(v)
aj= *_i32(a,uint32(c)+20)
*_i32(a,uint32(c)+20)=aj+v
ak= *_i32(a,uint32(c)+24)
*_i32(a,uint32(c)+24)=ak+v
goto i
h:if e!=4{goto G
}
L=3
*_u8(a,uint32(c)+28)=uint8(L)
*_u8(a,uint32(l0)+16)=uint8(L)
if j==0{goto j
}
goto l
t:an=int32(*_u8(a,uint32(c)+29))
if an!=0{goto h
}
*_i64(a,uint32(b)+192)=510
*_i32(a,uint32(b)+176)=1
*_i64(a,uint32(b)+184)=base.I64_extend_i32_s(F+2)
ao= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(b)+112)=b+176
ap= *(*int32)(unsafe.Add(a,_consts[129]))
G=m.T0[ap].(func(*base.Module,int32,int32,int32)int32)(m,ao,8,b+112)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
if G<0{goto v
}
H=1
*_u8(a,uint32(c)+29)=uint8(H)
ar= *_i32(a,uint32(c)+24)
*_i32(a,uint32(c)+24)=ar+H
I=G
goto u
b:return 0
k:l=0
Q=5
f= *(*int32)(unsafe.Add(a,_consts[22]))
switch f-2{case 0,4,8,25,44:g=Q
h=l
i=f
goto c
case 1,2,3,5,6,7,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43:goto H
default:}
switch f-63{case 0:goto I
default:case 10:g=Q
h=l
i=f
goto c
}
H:g=3850
h=l
i=f
goto c
z:k= *_i32(a,uint32(l0)+8)
az=int32(*_u8(a,uint32(k)+29))
if az!=0{g=0
h=x
i=s
goto c
}
*_i64(a,uint32(b)+192)=510
*_i64(a,uint32(b)+184)=ae
*_i32(a,uint32(b)+176)=1
aA= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(b)+80)=b+176
aB= *(*int32)(unsafe.Add(a,_consts[129]))
N=m.T0[aB].(func(*base.Module,int32,int32,int32)int32)(m,aA,8,b+80)
a=m.M
aC=m.ExcPending
if aC!=0{goto b
}
if N<0{goto k
}
O=1
*_u8(a,uint32(k)+29)=uint8(O)
aD= *_i32(a,uint32(k)+24)
*_i32(a,uint32(k)+24)=aD+O
P=N
goto A
I:g=3
h=l
i=f
goto c
J:o=1
goto g
B:n= *_i32(a,uint32(l0)+8)
aK=int32(*_u8(a,uint32(n)+29))
if aK!=0{o=0
goto g
}
*_i64(a,uint32(b)+192)=510
*_i32(a,uint32(b)+176)=1
*_i64(a,uint32(b)+184)=base.I64_extend_i32_s(R+2)
aL= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(b)+48)=b+176
aM= *(*int32)(unsafe.Add(a,_consts[129]))
S=m.T0[aM].(func(*base.Module,int32,int32,int32)int32)(m,aL,8,b+48)
a=m.M
aN=m.ExcPending
if aN!=0{goto b
}
if S<0{goto J
}
T=1
*_u8(a,uint32(n)+29)=uint8(T)
aO= *_i32(a,uint32(n)+24)
*_i32(a,uint32(n)+24)=aO+T
o=S
goto g
C:p=2058
goto D
E:V=aT
goto F
f:a2=base.B2i32(e==2)
if e==2{goto K
}
af=510
L: *_i64(a,uint32(b)+160)=af
X=1
*_u16(a,uint32(b)+144)=uint16(X)
Y= *(*int32)(unsafe.Add(a,_consts[128]))
if e==2{goto M
}
Z=2
N: *_i64(a,uint32(b)+152)=base.I64_extend_i32_s(Y+Z)
a3=int32(*_u16(a,uint32(l0)+18))
if a3&3==1{goto O
}
a9= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(b)+16)=b+144
ba= *(*int32)(unsafe.Add(a,_consts[129]))
bb=m.T0[ba].(func(*base.Module,int32,int32,int32)int32)(m,a9,8,b+16)
a=m.M
bc=m.ExcPending
if bc!=0{goto b
}
ac=bb
P:if ac==0{goto d
}
Q:y=5
z= *(*int32)(unsafe.Add(a,_consts[22]))
switch z-2{case 0,4,8,25,44:A=y
goto m
case 1,2,3,5,6,7,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43:goto R
default:}
switch z-63{case 0:goto S
default:case 10:A=y
goto m
}
R:A=3850
m:B=A
T:if B==5{d=y
goto a
}
*_i32(a,uint32(l0)+20)=z
d=B
goto a
K:af=1
goto L
M:Z=X
goto N
O:q= *_i32(a,uint32(l0)+8)
a4=int32(*_u8(a,uint32(q)+29))
if a4!=0{goto d
}
*_i64(a,uint32(b)+192)=510
*_i32(a,uint32(b)+176)=1
*_i64(a,uint32(b)+184)=base.I64_extend_i32_s(Y+2)
a5= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(b))=b+176
a6= *(*int32)(unsafe.Add(a,_consts[129]))
aa=m.T0[a6].(func(*base.Module,int32,int32,int32)int32)(m,a5,8,b)
a=m.M
a7=m.ExcPending
if a7!=0{goto b
}
if aa<0{goto Q
}
ab=1
*_u8(a,uint32(q)+29)=uint8(ab)
a8= *_i32(a,uint32(q)+24)
*_i32(a,uint32(q)+24)=a8+ab
ac=aa
goto P
S:B=3
goto T
}
func Fn23269(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aw,b,h,v,D,w,ax,ay,c,E,i,F,az,j,G,H int32
var aA,aB,aC,aD,aE,aF,aG,aH,aI,I,J,p,K,aJ,L,N int32
var aK,aL,aM,aN,aO,aP,aQ,aR,O,aS,x,y,aT,aU,aV,aW int32
var aX,P,aY,aZ,a0,Q,a1,R,S,z,k,a2,T,a3,A,a4 int32
var a5,a6,a7,a8,a9,U,f,ba,bb,bc,bd,V,g,l,be,bf int32
var bg,bh,bi,bj,W,bk,bl,bm,bn,bo,bp,q,bq,br,bs,bt int32
var bu,bv,X,bw,bx,Y,by,e,bz,Z,bA,bB,bC,bD,aa,ab int32
var bE,bF,ac,ad,bG,bH,ae,bI,bJ,bK,af,bL,ag,bM,bN,bO int32
var ah,bP,ai,bQ,bR,bS,bT,aj,bU,bV,bW,bX,ak,bY,bZ,b0 int32
var n,b1,r,b2,b3,b4,b5,al,s,am,an,B,ao,o,b6,t int32
var b7,b8,b9,ca,u,C,ap,cb,aq,cc,cd,ar,ce,as,cf,cg int32
var ch,at,au,ci,av,cj,d int32
var ck,cl int64
aw=m.G0
b=aw-112
m.G0=b
h= *_i32(a,uint32(l0)+8)
v= *_i32(a,uint32(h)+4)
D=int32(*_u8(a,uint32(l0)))
if D!=0{goto n
}
o:c= *_i32(a,uint32(l0)+116)
E=int32(*_u16(a,uint32(c)+24))
i=int32(*_u16(a,uint32(l0)+70))
if uint32(E)<=uint32(i){goto p
}
j=int32(*_i8(a,uint32(l0)+68))
G= *_i32(a,uint32(c)+64)
H=G+i<<1
aA=int32(*_u8(a,uint32(H)))
aB=int32(*_u8(a,uint32(H)+1))
aC=int32(*_u16(a,uint32(c)+26))
aD= *_i32(a,uint32(c)+56)
aE= *_i32(a,uint32(c)+20)
if aE<0{goto q
}
I=E
J=G
r:p=aD+(aA<<8|aB)&aC
if uint32(p)<uint32(J+I&65535){goto s
}
L=0
N=l1&2
if N==L{x=L
goto f
}
aK=int32(*_u8(a,uint32(c)+8))
if aK==0{goto g
}
aL= *_i32(a,uint32(c)+20)
aM= *_i32(a,uint32(c)+76)
aN=m.T0[aM].(func(*base.Module,int32,int32)int32)(m,c,p)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP= *_i32(a,uint32(v)+40)
aQ=base.I32_div_u_s(aP<<1,int32(3))
if aQ<aL+aN+2{goto g
}
aR=int32(*_u16(a,uint32(c)+24))
if aR!=1{x=1
goto f
}
g:O=Fn23214(m,l0)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if O!=0{d=O
goto b
}
x=0
f:y=l0+116
aT=int32(*_u8(a,uint32(c)+8))
if aT!=0{goto h
}
aU=0
*_u16(a,uint32(l0)+50)=uint16(aU)
aV=int32(*_u8(a,uint32(l0)+1))
aW=aV&241
*_u8(a,uint32(l0)+1)=uint8(aW)
aX=int32(*_u8(a,uint32(l0)))
if aX!=0{goto c
}
P=int32(*_u16(a,uint32(l0)+70))
if P==0{goto c
}
aY= *_i32(a,uint32(y))
aZ=int32(*_u8(a,uint32(aY)+8))
if aZ==0{goto c
}
a0=P-1
*_u16(a,uint32(l0)+70)=uint16(a0)
h:R=int32(*_u8(a,uint32(l0)+1))
if R&32==0{goto i
}
S= *_i32(a,uint32(v)+8)
if S!=0{goto t
}
u:a3=R&223
*_u8(a,uint32(l0)+1)=uint8(a3)
v: *_i32(a,uint32(b)+108)=0
i:a5= *_i32(a,uint32(l0)+112)
if a5!=0{goto d
}
a6=int32(*_u8(a,uint32(h)+11))
if a6==0{goto d
}
a7= *_i32(a,uint32(l0)+64)
ck= *_i64(a,uint32(l0)+32)
a8=0
*_u8(a,uint32(h)+11)=uint8(a8)
a9= *_i32(a,uint32(h)+4)
U= *_i32(a,uint32(a9)+8)
if U!=0{goto w
}
d:g= *_i32(a,uint32(c)+72)
l= *_i32(a,uint32(g)+20)
be=int32(*_u8(a,uint32(g)+28))
if be&4==0{goto j
}
bf= *_i32(a,uint32(l)+28)
bg= *_i32(a,uint32(g)+24)
if uint32(bf)<uint32(bg){goto j
}
bh= *_i32(a,uint32(l)+104)
if bh==0{goto x
}
bi=Fn22942(m,g)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
q=bi
k:if q!=0{d=q
goto b
}
x:bq= *_i32(a,uint32(c)+80)
m.T0[bq].(func(*base.Module,int32,int32,int32))(m,c,p,b+80)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
bs= *_i32(a,uint32(b)+92)
bt=int32(*_u16(a,uint32(b)+96))
if bs!=bt{goto y
}
X=0
z: *_i32(a,uint32(b)+108)=X
bw=int32(*_u16(a,uint32(b)+98))
Fn23303(m,c,i,bw,b+108)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
Y= *_i32(a,uint32(b)+108)
if Y!=0{d=Y
goto b
}
by=int32(*_u8(a,uint32(c)+8))
if by==0{goto A
}
B:bU= *_i32(a,uint32(l0)+116)
bV= *_i32(a,uint32(bU)+20)
bW= *_i32(a,uint32(l0)+20)
bX= *_i32(a,uint32(bW)+40)
if bX<<1<bV*3{goto C
}
D:bZ=int32(*_i8(a,uint32(l0)+68))
if j<bZ{goto E
}
F:if x!=0{goto G
}
as=Fn23274(m,l0)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
if N!=0{goto H
}
I:if as!=16{goto J
}
at=0
K:d=at
b:m.G0=b+112
return d
L: *_i32(a,uint32(b)+40)=9116851
*_i32(a,uint32(b)+36)=83103
*_i32(a,uint32(b)+32)=8713303
av=11
Fn22847(m,av,9158234,b+32)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
d=av
goto b
M: *_i32(a,uint32(b)+72)=9116851
*_i32(a,uint32(b)+68)=83090
*_i32(a,uint32(b)+64)=8713303
au=11
Fn22847(m,au,9158234,b- -64)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
d=au
goto b
n:if uint32(D)<3{goto M
}
w=Fn23068(m,l0)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
*_i32(a,uint32(b)+108)=w
if w!=0{d=w
goto b
}
ay=int32(*_u8(a,uint32(l0)))
if ay!=0{d=0
goto b
}
goto o
a:return 0
p: *_i32(a,uint32(b)+56)=9116851
*_i32(a,uint32(b)+52)=83099
*_i32(a,uint32(b)+48)=8713303
F=11
Fn22847(m,F,9158234,b+48)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
d=F
goto b
q:aF=Fn23301(m,c)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if aF!=0{goto L
}
aH= *_i32(a,uint32(c)+64)
aI=int32(*_u16(a,uint32(c)+24))
I=aI
J=aH
goto r
s: *_i32(a,uint32(b)+8)=9116851
*_i32(a,uint32(b)+4)=83106
*_i32(a,uint32(b))=8713303
K=11
Fn22847(m,K,9158234,b)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
d=K
goto b
c:Q=Fn23272(m,l0)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if Q!=0{d=Q
goto b
}
goto h
l:A=Fn22964(m,k,z,l0)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
*_i32(a,uint32(b)+108)=A
if A!=0{d=A
goto b
}
goto i
t:z= *_i32(a,uint32(l0)+64)
k=S
N:if l0!=k{goto O
}
P:T= *_i32(a,uint32(k)+24)
if T!=0{k=T
goto N
}
if l0==0{goto v
}
goto u
O:if z==0{goto l
}
a2= *_i32(a,uint32(k)+64)
if a2==z{goto l
}
goto P
w:f=U
Q:ba=int32(*_u8(a,uint32(f)+1))
if ba&16==0{goto e
}
bb=1
*_u8(a,uint32(h)+11)=uint8(bb)
bc= *_i32(a,uint32(f)+64)
if bc!=a7{goto e
}
cl= *_i64(a,uint32(f)+32)
if cl!=ck{goto e
}
bd=1
*_u8(a,uint32(f))=uint8(bd)
e:V= *_i32(a,uint32(f)+24)
if V!=0{f=V
goto Q
}
goto d
j:W= *_i32(a,uint32(l)+44)
if W!=0{d=W
goto b
}
bk= *_i32(a,uint32(l)+156)
bl= *_i32(a,uint32(l)+168)
if uint32(bl)<uint32(bk){goto R
}
bo=Fn22944(m,g)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
q=bo
goto k
R:bm=Fn22943(m,g)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
q=bm
goto k
y:bu=Fn23302(m,c,p,b+80)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
X=bu
goto z
A:e= *_i32(a,uint32(y))
bz= *_i32(a,uint32(e)+20)
if bz<0{goto S
}
T:bB=int32(*_u16(a,uint32(e)+26))
bC= *_i32(a,uint32(e)+64)
bD=int32(*_u16(a,uint32(e)+24))
aa=1
ab=bC+bD<<(uint(aa)%32)
bE=int32(*_u8(a,uint32(ab-2)))
bF=int32(*_u8(a,uint32(ab-aa)))
ac=bB&(bE<<8|bF)
if uint32(ac)<=3{goto U
}
bH=int32(*_i8(a,uint32(l0)+68))
if j<bH-1{goto V
}
ae=y
W:bI= *_i32(a,uint32(ae))
bJ= *_i32(a,uint32(bI)+4)
bK= *_i32(a,uint32(e)+56)
af=bK+ac
bL= *_i32(a,uint32(e)+76)
ag=m.T0[bL].(func(*base.Module,int32,int32)int32)(m,e,af)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
bN= *_i32(a,uint32(v)+84)
bO= *_i32(a,uint32(e)+72)
ah=Fn22952(m,bO)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
*_i32(a,uint32(b)+108)=ah
if ah==0{goto X
}
Y:bS=int32(*_u16(a,uint32(e)+24))
Fn23303(m,e,bS-1,ag,b+108)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
aj= *_i32(a,uint32(b)+108)
if aj!=0{d=aj
goto b
}
goto B
S:Z=Fn23301(m,e)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
if Z!=0{d=Z
goto b
}
goto T
U: *_i32(a,uint32(b)+24)=9116851
*_i32(a,uint32(b)+20)=83197
*_i32(a,uint32(b)+16)=8713303
ad=11
Fn22847(m,ad,9158234,b+16)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
d=ad
goto b
V:ae=l0+j<<2+124
goto W
X:ai=4
bQ=Fn23307(m,c,i,af-ai,ag+ai,bN,bJ)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
*_i32(a,uint32(b)+108)=bQ
goto Y
C:ak=Fn23306(m,l0)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
if ak!=0{d=ak
goto b
}
goto D
E:b0= *_i32(a,uint32(l0)+116)
n= *_i32(a,uint32(b0)+72)
b1=int32(*_u8(a,uint32(n)+28))
if b1&32!=0{goto Z
}
Fn22906(m,n)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
aa:b5=int32(*_u8(a,uint32(l0)+68))
al=b5-1
*_u8(a,uint32(l0)+68)=uint8(al)
s=base.I32_extend8_s(al)
if j<s{goto ab
}
ap=s
ac:cb= *_i32(a,uint32(l0+ap<<2+120))
*_i32(a,uint32(l0)+116)=cb
aq=Fn23306(m,l0)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
if aq!=0{d=aq
goto b
}
goto F
Z:r= *_i32(a,uint32(n)+20)
b2= *_i32(a,uint32(r)+144)
*_i32(a,uint32(r)+144)=n
*_i32(a,uint32(n)+16)=b2
b3= *_i32(a,uint32(r)+128)
*_i32(a,uint32(r)+128)=b3-1
goto aa
ab:am=s
an=s
ad:B=an-1
*_u8(a,uint32(l0)+68)=uint8(B)
ao= *_i32(a,uint32(l0+120+am<<2))
if ao==0{u=B
goto m
}
o= *_i32(a,uint32(ao)+72)
b6=int32(*_u8(a,uint32(o)+28))
if b6&32!=0{goto ae
}
Fn22906(m,o)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
ca=int32(*_u8(a,uint32(l0)+68))
u=ca
m:C=base.I32_extend8_s(u)
if j<C{am=C
an=u
goto ad
}
ap=C
goto ac
ae:t= *_i32(a,uint32(o)+20)
b7= *_i32(a,uint32(t)+144)
*_i32(a,uint32(t)+144)=o
*_i32(a,uint32(o)+16)=b7
b8= *_i32(a,uint32(t)+128)
*_i32(a,uint32(t)+128)=b8-1
u=B
goto m
G:cd=2
*_u8(a,uint32(l0))=uint8(cd)
ar=int32(*_u16(a,uint32(c)+24))
if!(uint32(ar)<=uint32(i)){*_i32(a,uint32(l0)+4)=1
d=0
goto b
}
*_i32(a,uint32(l0)+4)= -1
ce=ar-1
*_u16(a,uint32(l0)+70)=uint16(ce)
d=0
goto b
H:Fn23215(m,l0)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
ch=3
*_u8(a,uint32(l0))=uint8(ch)
goto I
J:at=as
goto K
}
func Fn23713(m*base.Module,l0 int32,l1 int64,l2 int64)int32{a:=m.M
var ag,ct,cu,cv,c,cw,cx,aS,cy,aT,cz,aU,bJ,bK,bL,cA int32
var n,f,ah,y,E,F,q,G,H,I,J,K,L,N,O,cB int32
var aV,bM,bN,P,b,aW,bO,Q,bP,d,z,R,r,aX,S,s int32
var t,T,A,B,U,ai,cC,cD,cE,bQ,cF,cG,bR,cH,cI,cJ int32
var cK,cL,cM,cN,aY,cO,cP,aj,V,bS,aZ,bT,a0,bU,a1,a2 int32
var k,a3,g,a4,h,cQ,cR,u,i,j,cS,cT,o,W,C,bV int32
var a5,bW,bX,bY,bZ,b0,b1,b2,b3,b4,l,b5,a6,a7,a8,ak int32
var a9,al,b6,ba,X,am,bb,b7,b8,bc,cU,an,b9,ca,cb,cc int32
var bd,ao,cd,ce,ap,aq,cf,cV,be,cg,ch,ci,cj,ck,cW,D int32
var ar,cX,v,cl,cm,bf,as,at,bg,au,av,aw,ax,ay,az,bh int32
var aA,aB,aC,aD,aE,aF,aG,aH,cn,aI,bi,Y,e,Z,bj,aJ int32
var bk,aa,bl,bm,bn,bo,bp,aK,cY,cZ,co,cp,ab,bq,c0,c1 int32
var c2,br,c3,aL,bs,ac,bt,ad,bu,bv,bw,bx,by,bz,bA,bB int32
var aM,bC,bD,bE,cq,aN,aO int32
var w,ae,af,c4,c5,c6,c7,c8,p,x,c9,da,aP,db,cr,aQ int64
var aR,bF,bG,cs,dc,bH,bI int64
ag=0
ct=m.G0
cu=m.G4
if ct-cu<65536{goto l
}
cv=m.G0
c=cv-608
m.G0=c
cw= *_i32(a,uint32(l0))
w=0
*_i64(a,uint32(c)+112)=w
*_i64(a,uint32(c)+120)=w
*_i64(a,uint32(c)+128)=w
*_i64(a,uint32(c)+136)=w
*_i64(a,uint32(c)+144)=w
*_i64(a,uint32(c)+152)=w
*_i64(a,uint32(c)+160)=w
cx= *_i32(a,uint32(cw)+4)
aS= *_i32(a,uint32(l0)+8)
cy=int32(*_u8(a,uint32(aS)+16))
aT=cx+cy*48
cz=int32(*_u8(a,uint32(aT)+20))
if cz&16!=0{aN=c
aO=ag
goto c
}
aU= *_i32(a,uint32(l0)+4)
bJ= *_i32(a,uint32(aU)+12)
if bJ<=0{aN=c
aO=ag
goto c
}
bK= *_i32(a,uint32(aU)+24)
bL=8
cA= *_i32(a,uint32(aT)+24)
n=l0
ae=l1
af=l2
f=c
ah=ag
y=aS
E=ag
F=c+120
q=bK
G=aU
H=aS+24
I=c+bL
J=c- -64
K=bK+bJ*48
L=aT+bL
N=cA
O=c+130
m:cB=int32(*_u8(a,uint32(q)+13))
if cB&2==0{goto n
}
c4= *_i64(a,uint32(y)+8)
aV= *_i32(a,uint32(q)+24)
c5= *_i64(a,uint32(aV)+416)
if c4&c5==0{goto o
}
bM= *_i32(a,uint32(aV)+12)
c6= *_i64(a,uint32(n)+8)
*_i64(a,uint32(f)+176)=c6
c7= *_i64(a,uint32(n))
*_i64(a,uint32(f)+168)=c7
c8= *_i64(a,uint32(n)+16)
*_i64(a,uint32(f)+184)=c8
bN= *_i32(a,uint32(aV)+24)
*_i32(a,uint32(f)+180)=f+56
if bM<=0{goto p
}
P=n
p=ae
x=af
b=f
aW=ah
bO=0
Q=y
bP=E
d=F
z=bN
R=q
r=G
aX=1
S=H
s=I
t=J
T=K
A=L
B=N
U=O
ai=bN+bM*48
q:cC=int32(*_u8(a,uint32(z)+13))
if cC&4!=0{goto r
}
cE= *_i32(a,uint32(z)+20)
if cE!=B{as=P
aQ=p
aR=x
at=b
bg=aW
au=bO
av=Q
aw=bP
ax=d
ay=R
az=r
bh=aX
aA=S
aB=s
aC=t
aD=T
aE=A
aF=B
aG=U
aH=ai
goto g
}
*_i32(a,uint32(b)+216)=z
bQ=1
*_i32(a,uint32(b)+212)=bQ
*_i32(a,uint32(b)+204)=bQ
cF=44
*_u8(a,uint32(b)+200)=uint8(cF)
*_i32(a,uint32(b)+196)=r
cG= *_i32(a,uint32(r))
*_i32(a,uint32(b)+192)=cG
bR=b+192
s:cH=0
*_u16(a,uint32(b)+56)=uint16(cH)
*_i32(a,uint32(b)+172)=bR
cI= *_i32(a,uint32(A)+8)
cJ=int32(*_u8(a,uint32(cI)+43))
if cJ==1{goto t
}
cM=Fn23712(m,b+168,p)
a=m.M
cN=m.ExcPending
if cN!=0{goto d
}
aY=cM
u:if aY==0{goto v
}
aj=aY
w:V=int32(*_u16(a,uint32(b)+56))
if V==0{goto x
}
if aX!=0{goto y
}
aZ=aW&65535
bT=aZ<<4
if bT!=0{goto z
}
A:a0=0
if aZ!=0{goto B
}
bf=a0
C:as=P
aQ=p
aR=x
at=b
bg=bf
au=aj
av=Q
aw=bf
ax=d
ay=R
az=r
bh=a0
aA=S
aB=s
aC=t
aD=T
aE=A
aF=B
aG=U
aH=ai
g:cn=z+48
if uint32(cn)<uint32(aH){P=as
p=aQ
x=aR
b=at
aW=bg
bO=au
Q=av
bP=aw
d=ax
z=cn
R=ay
r=az
aX=bh
S=aA
s=aB
t=aC
T=aD
A=aE
B=aF
U=aG
ai=aH
goto q
}
aI=as
bF=aQ
bG=aR
bi=at
Y=au
e=av
Z=aw
bj=ax
aJ=ay
bk=az
aa=aA
bl=aB
bm=aC
bn=aD
bo=aE
bp=aF
aK=aG
h:cY= *_i32(a,uint32(e)+52)
*_i32(a,uint32(cY))=aJ
cZ=1
*_u16(a,uint32(e)+44)=uint16(cZ)
*_i32(a,uint32(e)+40)=8192
co=0
*_u16(a,uint32(e)+18)=uint16(co)
*_u8(a,uint32(e)+17)=uint8(co)
cs=0
*_i64(a,uint32(aa))=cs
*_i64(a,uint32(aa)+8)=cs
if Y!=0{aL=Y
goto e
}
cp=Z&65535
if cp==0{aL=Y
goto e
}
ab=aK
bq=1
D:c0=int32(*_u16(a,uint32(ab)))
*_u16(a,uint32(e)+22)=uint16(c0)
dc= *_i64(a,uint32(ab-10))
*_i64(a,uint32(e))=dc
c1=int32(*_u16(a,uint32(ab-2)))
c2=c1+1
*_u16(a,uint32(e)+20)=uint16(c2)
br=Fn23757(m,aI,e)
a=m.M
c3=m.ExcPending
if c3!=0{goto d
}
if br!=0{aL=br
goto e
}
if uint32(bq)<uint32(cp){ab=ab+16
bq=bq+1
goto D
}
aL=br
e:bs=aI
bH=bF
bI=bG
ac=bi
bt=Z
ad=aL
bu=e
bv=Z
bw=bj
bx=aJ
by=bk
bz=aa
bA=bl
bB=bm
aM=bn
bC=bo
bD=bp
bE=aK
i:if ad!=0{aN=ac
aO=ad
goto c
}
cq=bx+48
if uint32(cq)<uint32(aM){n=bs
ae=bH
af=bI
f=ac
ah=bt
y=bu
E=bv
F=bw
q=cq
G=by
H=bz
I=bA
J=bB
K=aM
L=bC
N=bD
O=bE
goto m
}
aN=ac
aO=ad
c:m.G0=aN+608
return aO
l:base.Wasm_trap_unreachable()
for{}
n:bs=n
bH=ae
bI=af
ac=f
bt=ah
ad=0
bu=y
bv=E
bw=F
bx=q
by=G
bz=H
bA=I
bB=J
aM=K
bC=L
bD=N
bE=O
goto i
o:bs=n
bH=ae
bI=af
ac=f
bt=ah
ad=0
bu=y
bv=E
bw=F
bx=q
by=G
bz=H
bA=I
bB=J
aM=K
bC=L
bD=N
bE=O
goto i
p:aI=n
bF=ae
bG=af
bi=f
Y=0
e=y
Z=E
bj=F
aJ=q
bk=G
aa=H
bl=I
bm=J
bn=K
bo=L
bp=N
aK=O
goto h
r:cD= *_i32(a,uint32(z)+24)
bR=cD
goto s
t:cK=Fn23711(m,b+168,p,x)
a=m.M
cL=m.ExcPending
if cL==0{aY=cK
goto u
}
d:return 0
v:cO=Fn23713(m,b+168,p,x)
a=m.M
cP=m.ExcPending
if cP!=0{goto d
}
aj=cO
goto w
x:aI=P
bF=p
bG=x
bi=b
Y=aj
e=Q
Z=0
bj=d
aJ=R
bk=r
aa=S
bl=s
bm=t
bn=T
bo=A
bp=B
aK=U
goto h
y:bS=V<<4
if bS!=0{goto E
}
F:as=P
aQ=p
aR=x
at=b
bg=V
au=aj
av=Q
aw=V
ax=d
ay=R
az=r
bh=0
aA=S
aB=s
aC=t
aD=T
aE=A
aF=B
aG=U
aH=ai
goto g
E:base.MemoryCopy(m,d,t,bS)
goto F
z:base.MemoryCopy(m,s,d,bT)
goto A
B:bU=a0
a1=0
G:a2=s+a1<<4
k=bU
a3=0
H:g=int32(*_i16(a,uint32(a2)+8))
a4=t+a3<<4
h=int32(*_i16(a,uint32(a4)+8))
if h<=g{goto I
}
if g+49<h{u=h
goto a
}
if g+31<h{u=h+1
goto a
}
cR=int32(*_u8(a,uint32(h-g)+uint32(_consts[130])))
u=h+cR
a:c9= *_i64(a,uint32(a4))
i=int32(*_i16(a,uint32(a2)+10))
j=int32(*_i16(a,uint32(a4)+10))
if j<=i{goto J
}
if i+49<j{o=j
goto b
}
if i+31<j{o=j+1
goto b
}
cT=int32(*_u8(a,uint32(j-i)+uint32(_consts[130])))
o=j+cT
b:da= *_i64(a,uint32(a2))
aP=c9|da
W=k&65535
if W==0{goto j
}
C=d
bV=k
K:a5=base.I32_extend16_s(u)
bW=int32(*_i16(a,uint32(C+8)))
if a5<=bW{goto L
}
M:if bW<=a5{goto N
}
O:bX=bV-1
if bX&65535!=0{C=C+16
bV=bX
goto K
}
if uint32(W)<3{goto j
}
bY=1
bZ=W-bY
b0=3
b1=bZ&b0
b2=int32(*_u16(a,uint32(b)+128))
if uint32(b0)<=uint32((k-2)&65535){goto P
}
ca=d
cb=bY
cc=b2
Q:bd=ca
ao=d+cb<<4
cd=cc
ce=b1
R:ap=base.I32_extend16_s(cd)
aq=int32(*_i16(a,uint32(ao+8)))
if ap<aq{goto S
}
cf=aq
T:cV=base.B2i32(aq<ap)
if aq<ap{goto U
}
be=bd
V:cg=ce-1
if cg!=0{bd=be
ao=ao+16
cd=cf
ce=cg
goto R
}
ch=be
ci=cV
cj=bd
W:if ci!=0{goto X
}
ck=cj+8
Y:cW=int32(*_i16(a,uint32(ck)))
if cW<=a5{v=k
goto f
}
D=ch
ar=k
k: *_u16(a,uint32(D)+8)=uint16(u)
*_i64(a,uint32(D))=aP
cX=int32(*_i16(a,uint32(D)+10))
if cX<=base.I32_extend16_s(o){v=ar
goto f
}
*_u16(a,uint32(D)+10)=uint16(o)
v=ar
f:cl=a3+1
if cl!=V{k=v
a3=cl
goto H
}
*_u16(a,uint32(b)+112)=uint16(v)
cm=a1+1
if cm!=aZ{bU=v
a1=cm
goto G
}
bf=v
goto C
I:if h+49<g{u=g
goto a
}
if h+31<g{u=g+1
goto a
}
cQ=int32(*_u8(a,uint32(g-h)+uint32(_consts[130])))
u=g+cQ
goto a
J:if j+49<i{o=i
goto b
}
if j+31<i{o=i+1
goto b
}
cS=int32(*_u8(a,uint32(i-j)+uint32(_consts[130])))
o=i+cS
goto b
P:b4=d
l=b+112
b5=b2
a6=0
Z:a7=base.I32_extend16_s(b5)
a8=int32(*_i16(a,uint32(l+32)))
if a7<a8{goto aa
}
ak=a8
ab:a9=int32(*_i16(a,uint32(l+48)))
if ak<a9{goto ac
}
al=a9
ad:b6=l- -64
ba=int32(*_i16(a,uint32(b6)))
if al<ba{goto ae
}
X=ba
af:am=int32(*_i16(a,uint32(l+80)))
if X<am{goto ag
}
bb=am
ah:if a8<a7{goto ai
}
b7=b4
aj:if a9<ak{goto ak
}
b8=b7
al:if ba<al{goto am
}
bc=b8
an:cU=base.B2i32(am<X)
if am<X{goto ao
}
an=bc
ap:b9=a6+4
if bZ&-4!=b9{b4=an
l=b6
b5=bb
a6=b9
goto Z
}
if b1==0{ch=an
ci=cU
cj=bc
goto W
}
ca=an
cb=a6+5
cc=bb
goto Q
j:b3=d+W<<4
*_u16(a,uint32(b3)+10)=uint16(o)
D=b3
ar=k+1
goto k
L:db= *_i64(a,uint32(C))
if db&aP==aP{D=C
ar=k
goto k
}
goto M
N:cr= *_i64(a,uint32(C))
if cr&aP==cr{v=k
goto f
}
goto O
aa:ak=a7
goto ab
ac:al=ak
goto ad
ae:X=al
goto af
ag:bb=X
goto ah
ai:b7=l+24
goto aj
ak:b8=l+40
goto al
am:bc=l+56
goto an
ao:an=l+72
goto ap
S:cf=ap
goto T
U:be=ao
goto V
X:ck=b+112+W<<4
goto Y
}
func Fn23727(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var ae,b,t,u,af,v,ag,ah,ai,i,d,aj,ak,w,j,x int32
var c,e,y,al,k,am,an,z,A,ao,B,ap,aq,ar,C,l int32
var D,E,as,at,au,F,av,aw,ax,ay,G,h,g,az,H,I int32
var aA,aB,aC,aD,aE,J,aF,aG,aH,n,K,aI,o,p,aJ,L int32
var aK,aL,aM,q,N,O,aN,aO,aP,P,aQ,aR,Q,aS,R,S int32
var aT,aU,aV,T,U,aW,aX,V,W,aY,aZ,a0,a1,a2,a3,X int32
var r,a4,Y,Z,a5,a6,a7,s,a8,a9,ba,aa,bb,bc,bd,f int32
var be,bf,bg,bh,bi,bj,bk,bl,bm,bn,bo,bp,bq,br,bs,bt int32
var bu,bv,ab,bw,ac,bx,by,bz,bA,bB,ad int32
var bC,bD,bE int64
_,_=bp,br
ae=m.G0
b=ae-256
m.G0=b
t= *_i32(a,uint32(l0)+120)
if t!=0{goto o
}
u=l0
p:af=int32(*_u8(a,uint32(u)+219))
if af!=2{goto f
}
v= *_i32(a,uint32(l0)+8)
ag= *_i32(a,uint32(v))
ah=int32(*_u8(a,uint32(ag)+87))
if ah==0{goto q
}
i=28167352
r:d= *_i32(a,uint32(l0))
aj=int32(*_u8(a,uint32(d)+87))
if aj!=0{goto f
}
ak=int32(*_u8(a,uint32(l3)+64))
w=48
j=l2+ak*w+8
x=1
c= *_i32(a,uint32(l3)+84)
e= *_i32(a,uint32(c)+40)
y=e&w
if y!=0{k=x
goto g
}
if e&1024==0{goto s
}
t:k=base.B2i32(l4&3!=0)
g:am=256
*_u16(a,uint32(b)+252)=uint16(am)
*_i32(a,uint32(b)+248)=0
*_i64(a,uint32(b)+240)=4294967296000000100
*_i32(a,uint32(b)+232)=d
an=int32(*_u8(a,uint32(j)+15))
if k!=0{goto u
}
z=9252657
v: *_i32(a,uint32(b)+112)=z
*_i32(a,uint32(b)+116)=j
if an&4!=0{goto w
}
A=9844351
x: *_i32(a,uint32(b)+120)=A
*_i32(a,uint32(b)+236)=b+128
Fn22868(m,b+232,8607191,b+112)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if e&1280==0{goto y
}
if e&256==0{goto h
}
if e&15==0{goto h
}
*_i32(a,uint32(b)+96)=9016641
Fn22868(m,b+232,8610566,b+96)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if e&5!=0{r=61
goto i
}
if y==48{goto z
}
if e&32!=0{goto A
}
X=60
B:r=X
i: *_i32(a,uint32(b)+64)=r
Fn22868(m,b+232,9543435,b- -64)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
b:bc=int32(*_u8(a,uint32(j)+12))
if bc&8!=0{goto C
}
D:f= *_i32(a,uint32(i)+16)
if f==0{goto c
}
if d==0{goto j
}
be= *_i32(a,uint32(d)+356)
if uint32(be)<=uint32(f){goto k
}
bf= *_i32(a,uint32(d)+348)
if uint32(bf)<=uint32(f){goto E
}
bh= *_i32(a,uint32(d)+352)
if uint32(f)<uint32(bh){goto k
}
bi= *_i32(a,uint32(d)+336)
*_i32(a,uint32(f))=bi
*_i32(a,uint32(d)+336)=f
c:bv=249
*_u8(a,uint32(i)+1)=uint8(bv)
ab= *_i32(a,uint32(b)+236)
if ab==0{goto d
}
bw= *_i32(a,uint32(b)+248)
ac=0
*_u8(a,uint32(ab+bw))=uint8(ac)
bx= *_i32(a,uint32(b)+244)
if bx==ac{goto d
}
by=int32(*_u8(a,uint32(b)+253))
if by&4!=0{goto d
}
bz=Fn22875(m,b+232)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
ad=bz
F: *_i32(a,uint32(i)+16)=ad
f:m.G0=b+256
return
o:u=t
goto p
q:ai= *_i32(a,uint32(v)+104)
i=ai+l1*20
goto r
s:al=int32(*_u16(a,uint32(c)+24))
if al!=0{k=x
goto g
}
goto t
u:z=9277140
goto v
w:A=9206185
goto x
a:return
y:B= *_i32(a,uint32(c)+32)
ap= *_i32(a,uint32(j)+8)
aq=int32(*_u8(a,uint32(ap)+28))
if aq&128!=0{goto G
}
H:if e&131072!=0{l=9174983
goto e
}
if e&16384!=0{l=9175016
goto e
}
if e&67108928!=0{goto I
}
C=8620067
J:l=C
e:D= *_i32(a,uint32(b)+248)
E=D+7
as= *_i32(a,uint32(b)+240)
if uint32(as)<=uint32(E){goto K
}
*_i32(a,uint32(b)+248)=E
au= *_i32(a,uint32(b)+236)
F=au+D
av= *(*int32)(unsafe.Add(a,_consts[131]))
*_i32(a,uint32(F)+3)=av
aw= *(*int32)(unsafe.Add(a,_consts[132]))
*_i32(a,uint32(F))=aw
L:ax= *_i32(a,uint32(B))
*_i32(a,uint32(b)+32)=ax
Fn22868(m,b+232,l,b+32)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
G=int32(*_u16(a,uint32(c)+46))
h= *_i32(a,uint32(c)+32)
g=int32(*_u16(a,uint32(c)+24))
if g==0{goto M
}
N:H= *_i32(a,uint32(b)+248)
I=H+2
aA= *_i32(a,uint32(b)+240)
if uint32(aA)<=uint32(I){goto O
}
*_i32(a,uint32(b)+248)=I
aC= *_i32(a,uint32(b)+236)
aD=10272
*_u16(a,uint32(aC+H))=uint16(aD)
P:if g==0{goto l
}
aE= *_i32(a,uint32(h)+4)
J=int32(*_u16(a,uint32(aE)))
switch J-65534{case 0:n=9337695
goto m
case 1:goto Q
default:}
aF= *_i32(a,uint32(h)+12)
aG= *_i32(a,uint32(aF)+4)
aH= *_i32(a,uint32(aG+base.I32_extend16_s(J)*12))
n=aH
m: *_i32(a,uint32(b)+16)=n
if G!=0{goto R
}
K=9335153
S:Fn22868(m,b+232,K,b+16)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if g==1{goto l
}
o=2
p=1
T:aJ= *_i32(a,uint32(h)+4)
L=int32(*_u16(a,uint32(aJ+o)))
switch L-65534{case 0:q=9337695
goto n
case 1:goto U
default:}
aK= *_i32(a,uint32(h)+12)
aL= *_i32(a,uint32(aK)+4)
aM= *_i32(a,uint32(aL+base.I32_extend16_s(L)*12))
q=aM
n:N= *_i32(a,uint32(b)+248)
O=N+5
aN= *_i32(a,uint32(b)+240)
if uint32(aN)<=uint32(O){goto V
}
*_i32(a,uint32(b)+248)=O
aP= *_i32(a,uint32(b)+236)
P=aP+N
aQ=int32(*(*uint8)(unsafe.Add(a,_consts[133])))
*_u8(a,uint32(P)+4)=uint8(aQ)
aR= *(*int32)(unsafe.Add(a,_consts[134]))
*_i32(a,uint32(P))=aR
W: *_i32(a,uint32(b))=q
if uint32(p)<uint32(G){goto X
}
Q=9335153
Y:Fn22868(m,b+232,Q,b)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
R=p+1
if g!=R{o=o+2
p=R
goto T
}
l:S= *_i32(a,uint32(c)+40)
if S&32!=0{goto Z
}
T=g
U=S
aa:if U&16!=0{goto ab
}
ac:V= *_i32(a,uint32(b)+248)
W=V+1
aY= *_i32(a,uint32(b)+240)
if uint32(aY)<=uint32(W){goto ad
}
*_i32(a,uint32(b)+248)=W
a0= *_i32(a,uint32(b)+236)
a1=41
*_u8(a,uint32(a0+V))=uint8(a1)
goto b
ae:if k==0{goto b
}
l=9171052
goto e
G:ar=int32(*_u16(a,uint32(B)+55))
if ar&3==2{goto ae
}
goto H
I:C=8620058
goto J
K:Fn22863(m,b+232,9608799,7)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto L
M:az=int32(*_u8(a,uint32(c)+40))
if az&48==0{goto b
}
goto N
O:Fn22863(m,b+232,9560758,2)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto P
Q:n=9016641
goto m
R:K=9519915
goto S
U:q=9016641
goto n
V:Fn22863(m,b+232,9609263,5)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto W
X:Q=9519915
goto Y
Z:aT=int32(*_u16(a,uint32(c)+26))
Fn23766(m,b+232,h,aT,g,g,9358281)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
aV= *_i32(a,uint32(c)+40)
T=1
U=aV
goto aa
ab:aW=int32(*_u16(a,uint32(c)+28))
Fn23766(m,b+232,h,aW,g,T,9359045)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
goto ac
ad:Fn22863(m,b+232,9560404,1)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
goto b
h:if e&1024==0{goto b
}
Y= *_i32(a,uint32(b)+248)
Z=Y+21
a5= *_i32(a,uint32(b)+240)
if uint32(a5)<=uint32(Z){goto af
}
*_i32(a,uint32(b)+248)=Z
a7= *_i32(a,uint32(b)+236)
s=a7+Y
bC= *(*int64)(unsafe.Add(a,_consts[135]))
*_i64(a,uint32(s)+13)=bC
bD= *(*int64)(unsafe.Add(a,_consts[136]))
*_i64(a,uint32(s)+8)=bD
bE= *(*int64)(unsafe.Add(a,_consts[137]))
*_i64(a,uint32(s))=bE
ag:a8=int32(*_u8(a,uint32(c)+28))
a9= *_i32(a,uint32(c)+24)
ba= *_i32(a,uint32(c)+32)
*_i32(a,uint32(b)+52)=ba
*_i32(a,uint32(b)+48)=a9
if a8&4!=0{goto ah
}
aa=8609426
ai:Fn22868(m,b+232,aa,b+48)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
goto b
z: *_i32(a,uint32(b)+80)=9016641
Fn22868(m,b+232,8620461,b+80)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
r=60
goto i
A:X=62
goto B
af:Fn22863(m,b+232,9607805,21)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
goto ag
ah:aa=8608017
goto ai
C:Fn22868(m,b+232,9249154,0)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
goto D
j:bl= *(*int32)(unsafe.Add(a,_consts[138]))
if bl!=0{goto aj
}
ak:bt= *(*int32)(unsafe.Add(a,_consts[139]))
m.T0[bt].(func(*base.Module,int32))(m,f)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
goto c
k:bj= *_i32(a,uint32(d)+528)
if bj==0{goto j
}
Fn22852(m,d,f)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
goto c
E:bg= *_i32(a,uint32(d)+344)
*_i32(a,uint32(f))=bg
*_i32(a,uint32(d)+344)=f
goto c
aj:bm= *(*int32)(unsafe.Add(a,_consts[126]))
bn=m.T0[bm].(func(*base.Module,int32)int32)(m,f)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
bp=28166848
bq= *(*int32)(unsafe.Add(a,_consts[140]))
*(*int32)(unsafe.Add(a,_consts[140]))=bq-bn
br=28166884
bs= *(*int32)(unsafe.Add(a,_consts[141]))
*(*int32)(unsafe.Add(a,_consts[141]))=bs-1
goto ak
d:bB= *_i32(a,uint32(b)+236)
ad=bB
goto F
}
func Fn25209(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,b,r,ag,ah,E,ai,aj,ak,d,s,al,am,an,f,i int32
var ao,ap,aq,ar,as,at,au,av,aw,ax,ay,e,t,az,aA,aB int32
var h,aC,u,aD,aE,aF,aG,F,aH,aI,aJ,aK,G,H,I,aL int32
var J,aM,aN,K,aO,aP,L,aQ,aR,N,aS,O,v,aT,aU,w int32
var P,Q,R,x,p,S,aV,aW,aX,T,U,aY,aZ,a0,V,a1 int32
var a2,a3,y,W,X,Y,q,a4,Z,a5,a6,a7,a8,a9,ba,aa int32
var z,bb,g int32
var A,j,k,l,n,o,ab,bc,bd,be,bf,bg,bh,bi,bj,bk int64
var B,ac,ad,bl,ae,bm,C,bn,bo,bp,bq,af,br,D int64
_=aD
c=m.G0
b=c+ -64
m.G0=b
r= *_i32(a,uint32(l2))
if r==0{goto p
}
ag= *_i32(a,uint32(r)+8)
ah= *_i32(a,uint32(r)+12)
E=base.B2i32(uint32(ah)<=uint32(ag))
q:if E!=0{g=81
goto d
}
ai= *_i32(a,uint32(l0)+44)
switch ai{case 0:goto r
case 1:goto k
case 2:goto s
default:g=2
}
d:m.G0=b- -64
return g
p:E=1
goto q
l:bm= *_i64(a,uint32(l0)+8)
C=ae-bm
w= -1
if 0<=C{goto t
}
R=0
u:x=R
v:if x!=0{goto w
}
x:Fn25210(m,l0,l1,8845939)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
aa=0
*_i32(a,uint32(l0)+44)=aa
g=aa
goto d
s:bl= *_i64(a,uint32(l0)+16)
ae=bl
goto l
k:aj=Fn24285(m,l2,c+-4,c+-8)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj!=0{goto y
}
z:g=81
goto d
r: *_i32(a,uint32(l0)+36)=0
*_i64(a,uint32(l0)+40)=4294967296
A=0
*_i64(a,uint32(l0))=A
*_i64(a,uint32(l0)+8)=A
*_i64(a,uint32(l0)+16)=A
goto k
a:return 0
y:d=l0+36
A:s= *_i32(a,uint32(d))
switch s{case 0:goto B
case 1:goto C
default:}
F= *_i32(a,uint32(l0)+40)
if s<F{goto D
}
I=F
E:switch I-2{case 0:goto F
default:case 2:goto G
case 8:goto H
}
Fn24486(m,l1,8825082,0)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
e:K=56
*_i32(a,uint32(b))=K
Fn24486(m,l1,9097562,b)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
g=K
goto d
g:aT=Fn24285(m,l2,c+-4,c+-8)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if aT!=0{goto A
}
goto z
m:if v&3!=0{goto I
}
J: *_i32(a,uint32(d))=1
goto g
h: *_i64(a,uint32(l0)+8)=0
*_i32(a,uint32(l0))=0
*_i64(a,uint32(l0)+16)=B
Fn25210(m,l0,l1,9090332)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
*_i32(a,uint32(l0)+44)=2
ac= *_i64(a,uint32(l0)+16)
if ac!=0{ae=ac
goto l
}
L=0
*_u8(a,uint32(b)+56)=uint8(L)
aQ= *_i32(a,uint32(l0))
aR= *_i32(a,uint32(l0)+4)
ad=0
N=Fn25217(m,c+-8,L,aQ,aR,ad,ad,l3,c+-4)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if N!=0{g=N
goto d
}
O=0
*_i32(a,uint32(l0)+44)=O
g=O
goto d
G:bj=int64(*_u8(a,uint32(l0)+27))
bk=int64(*_u8(a,uint32(l0)+26))
B=bj|bk<<8
goto h
H:ab=int64(*_i8(a,uint32(l0)+26))
if ab<0{goto K
}
bc=int64(*_u8(a,uint32(l0)+33))
bd=int64(*_u8(a,uint32(l0)+27))
be=int64(*_u8(a,uint32(l0)+28))
bf=int64(*_u8(a,uint32(l0)+29))
bg=int64(*_u8(a,uint32(l0)+30))
bh=int64(*_u8(a,uint32(l0)+31))
bi=int64(*_u8(a,uint32(l0)+32))
B=bc|(bd<<48|ab<<56|be<<40|bf<<32|bg<<24|bh<<16|bi<<8)
goto h
n:B=base.I64_extend_i32_u(J)&255
goto h
C:az= *_i32(a,uint32(b)+60)
aA=int32(*_u8(a,uint32(az)))
*_u8(a,uint32(l0)+25)=uint8(aA)
Fn24286(m,l2,1)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
*_i32(a,uint32(l0)+36)=2
h=int32(*_u8(a,uint32(l0)+25))
if base.I32_extend8_s(h)<0{goto L
}
u= *_i32(a,uint32(l0)+4)
aD=base.B2i32(uint32(h)<126)
if uint32(h)<126{goto o
}
if u&16==0{goto o
}
Fn24486(m,l1,8861052,0)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
l=0
*_i64(a,uint32(l0)+16)=l
*_i64(a,uint32(l0)+8)=l
*_i64(a,uint32(l0))=l
*_i64(a,uint32(d))=l
*_i64(a,uint32(d)+8)=l
goto e
B:al= *_i32(a,uint32(b)+60)
am=int32(*_u8(a,uint32(al)))
*_u8(a,uint32(l0)+24)=uint8(am)
Fn24286(m,l2,1)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
f= *_i32(a,uint32(l0)+48)
i=int32(*_u8(a,uint32(l0)+24))
switch i-128{case 0:goto M
case 1:goto N
case 2:goto O
case 3,4,5,6,7:goto P
case 8:e=8
goto c
case 9:goto Q
case 10:goto R
default:}
switch i{case 0:goto S
case 1:goto T
case 2:goto U
default:case 8:goto V
case 9:goto W
case 10:goto X
}
P:if i&112!=0{goto Y
}
*_i32(a,uint32(b)+32)=i
Fn24486(m,l1,8432583,c+-32)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
b:j=0
*_i64(a,uint32(l0)+16)=j
*_i64(a,uint32(l0)+8)=j
*_i64(a,uint32(l0))=j
*_i64(a,uint32(d))=j
*_i64(a,uint32(d)+8)=j
goto e
Z:t=f& -5
*_i32(a,uint32(l0)+4)=t
if t!=0{v=t
goto m
}
goto b
c: *_i32(a,uint32(l0)+4)=e
v=e
goto m
Q:e=16
goto c
R:e=64
goto c
X:Fn24486(m,l1,8933258,0)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto b
W:Fn24486(m,l1,8933293,0)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto b
V:Fn24486(m,l1,8933328,0)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto b
O:if f&4==0{goto aa
}
Fn24486(m,l1,8836179,0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto b
U:if f&4==0{goto ab
}
Fn24486(m,l1,8836179,0)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto b
N:if f&4==0{goto ac
}
Fn24486(m,l1,8836233,0)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto b
T:if f&4==0{goto ad
}
Fn24486(m,l1,8836233,0)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto b
M:if f&4!=0{goto Z
}
Fn24486(m,l1,8929236,0)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto b
S:if f&4!=0{e=f
goto c
}
Fn24486(m,l1,8929236,0)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto b
ad:e=5
goto c
ac:e=1
goto c
ab:e=6
goto c
aa:e=2
goto c
Y: *_i32(a,uint32(b)+48)=i
Fn24486(m,l1,8432528,c+-16)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto b
L:Fn24486(m,l1,8932749,0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
k=0
*_i64(a,uint32(l0)+16)=k
*_i64(a,uint32(l0)+8)=k
*_i64(a,uint32(l0))=k
*_i64(a,uint32(d))=k
*_i64(a,uint32(d)+8)=k
goto e
o:if u&64!=0{goto ae
}
if uint32(h)<126{goto i
}
if u&8==0{goto i
}
Fn24486(m,l1,8861122,0)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
o=0
*_i64(a,uint32(l0)+16)=o
*_i64(a,uint32(l0)+8)=o
*_i64(a,uint32(l0))=o
*_i64(a,uint32(d))=o
*_i64(a,uint32(d)+8)=o
goto e
i:switch h-126{case 0:goto af
case 1:goto ag
default:}
*_i32(a,uint32(l0)+40)=2
J=h
goto n
ae:if uint32(h)<126{goto i
}
Fn24486(m,l1,8860983,0)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
n=0
*_i64(a,uint32(l0)+16)=n
*_i64(a,uint32(l0)+8)=n
*_i64(a,uint32(l0))=n
*_i64(a,uint32(d))=n
*_i64(a,uint32(d)+8)=n
goto e
ag: *_i32(a,uint32(l0)+40)=10
goto g
af: *_i32(a,uint32(l0)+40)=4
goto g
D:aH= *_i32(a,uint32(b)+60)
aI=int32(*_u8(a,uint32(aH)))
*_u8(a,uint32(s+(l0+24)))=uint8(aI)
Fn24286(m,l2,1)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aK= *_i32(a,uint32(l0)+36)
G=aK+1
*_i32(a,uint32(l0)+36)=G
H= *_i32(a,uint32(l0)+40)
if G<H{goto g
}
I=H
goto E
F:aL=int32(*_u8(a,uint32(l0)+25))
J=aL
goto n
K:Fn24486(m,l1,9029172,0)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto e
I: *_i32(a,uint32(l0)+48)=v
goto J
j:Fn25210(m,l0,l1,8845939)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
g=z
goto d
t:if 4294967295<uint64(C){goto ah
}
P=base.I32_wrap_i64(C)
if uint32(P)<uint32(w){goto ai
}
Q=w
aj:R=Q
goto u
ah:x=w
goto v
ai:Q=P
goto aj
w:p=x
ak:S=81
aV=Fn24285(m,l2,c+-4,c+-8)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if aV==0{z=S
goto j
}
aX=int32(*_u8(a,uint32(l1)+204))
if aX&1!=0{z=S
goto j
}
T= *_i32(a,uint32(b)+56)
if uint32(p)<uint32(T){goto al
}
U=T
am:aY= *_i32(a,uint32(b)+60)
aZ= *_i32(a,uint32(l0))
a0= *_i32(a,uint32(l0)+4)
bn= *_i64(a,uint32(l0)+8)
bo= *_i64(a,uint32(l0)+16)
V=Fn25217(m,aY,U,aZ,a0,bn,bo,l3,c+-12)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if V!=0{z=V
goto j
}
a2= *_i32(a,uint32(b)+52)
Fn24286(m,l2,a2)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
bp= *_i64(a,uint32(l0)+8)
bq=int64(*_u32(a,uint32(b)+52))
af=bp+bq
*_i64(a,uint32(l0)+8)=af
br= *_i64(a,uint32(l0)+16)
D=br-af
y= -1
if 0<=D{goto an
}
Y=0
ao:q=Y
ap:a4=int32(*_u8(a,uint32(l1)+1075))
if a4&64==0{goto f
}
Z= *_i32(a,uint32(l1)+2064)
if Z!=0{goto aq
}
a7= *(*int32)(unsafe.Add(a,_consts[142]))
if a7<=0{goto f
}
ar:a8= *_i32(a,uint32(b)+52)
*_i32(a,uint32(b)+16)=a8
*_i32(a,uint32(b)+20)=q
Fn24502(m,l1,8749123,c+-48)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
f:if q!=0{p=q
goto ak
}
goto x
al: *_i32(a,uint32(b)+56)=p
U=p
goto am
an:if 4294967295<uint64(D){goto as
}
W=base.I32_wrap_i64(D)
if uint32(W)<uint32(y){goto at
}
X=y
au:Y=X
goto ao
as:q=y
goto ap
at:X=W
goto au
aq:a5= *_i32(a,uint32(Z)+4)
if a5<=0{goto f
}
a6= *(*int32)(unsafe.Add(a,_consts[142]))
if 0<a6{goto ar
}
goto f
goto f
}
func Fn27120(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32){a:=m.M
var bZ,b,aa,e,ab,ac,C,ad,D,ae,af,ag,E,k,b0,ah int32
var ai,F,G,H,I,aj,ak,al,b1,b2,am,u,an,J,v,ao int32
var ap,aq,b3,b4,ar,K,b5,as,b6,L,b7,N,O,at,h,P int32
var i,Q,b8,b9,ca,cb,R,w,au,av,cc,j,aw,ax,cd,ce int32
var cf,cg,ch,ci,ay,az,cj,ck,cl,cm,c,aA,aB,S,aC,aD int32
var aE,aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,cn,aR,l int32
var aS,co,aT,aU,cp,aV,aW,cq,n,aX,aY,aZ,a0,a1,T,a2 int32
var o,cr,x,U,cs,ct,a3,a4,a5,a6,a7,a8,a9,ba,bb,bc int32
var p,cu,bd,V,be,f,q,W,cv,bf,cw,cx,cy,cz,bg,bh int32
var cA,cB,cC,cD,d,bi,bj,y,bk,bl,bm,bn,bo,bp,bq,br int32
var bs,bt,bu,bv,bw,bx,by,cE,bz,cF,r,bA,cG,bB,bC,cH int32
var bD,cI,bE,cJ,bF,cK,cL,bG,bH,cM,bI,cN,bJ,X,Y,z int32
var bK,s,bL,bM,t,A,bN,bO,bP,Z,g,cO,bQ,cP,bR,bS int32
var cQ,bT,cR,bU,cS,B,bV,cT,cU,cV,cW,cX,cY,cZ,bW,c0 int32
var c1,c2,bX,c3,bY,c4,c5,c6,c7 int32
var c8,c9,da,db,dc int64
_,_=co,cG
bZ=m.G0
b=bZ-224
m.G0=b
aa=l1+11156
e=int32(*_u8(a,uint32(l3)))
ab=int32(*_u16(a,uint32(l3)+155))
if l4|int32(uint32(ab)>>7)&1!=0{goto b
}
ac=int32(base.Ui32(int32(131077))>>(uint(e)%32))
C=l1+l2*1336
ad= *_i32(a,uint32(C+24))
D=0
ae=ac&base.B2i32(ad!=D)
af=int32(base.Ui32(int32(65539))>>(uint(e)%32))
ag= *_i32(a,uint32(C+20))
E=af&base.B2i32(ag!=D)
if E|ae==D{goto b
}
k=C+16
b0= *_i32(a,uint32(l1)+4048)
ah= *_i32(a,uint32(l1)+8)
ai=0-ae
F=2
G=b0+(ah*ai<<(uint(F)%32)-E<<(uint(F)%32))
H=ai
j:if H<=0{goto k
}
am=0
u=base.B2i32(ad!=am)
an=u&ac
J=2
v=base.B2i32(ag!=am)
ao=v&af
ap=1
aq=int32(*_u8(a,uint32(e<<(uint(J)%32)+24791040+v<<(uint(ap)%32)+u)))
b3=int32(*_u8(a,uint32(aq)+uint32(_consts[143])))
b4=int32(*_u8(a,uint32(aq)+uint32(_consts[144])))
if l2==ap{goto l
}
ar=1276
m:K=int32(*_i8(a,uint32(l3)+17))
b5=base.B2i32(0<K)
if 0<K{goto n
}
as=11
o:b6=int32(*_u8(a,uint32(e)+uint32(_consts[143])))
L=int32(uint32(b6)>>(uint(u)%32))
b7=int32(*_u8(a,uint32(e)+uint32(_consts[144])))
N=int32(uint32(b7)>>(uint(v)%32))
O=0
at=2
h=O
P=(O-an)<<(uint(at)%32)
p:if uint32(b3)<=uint32(h){goto d
}
i=0
Q=(O-ao)<<(uint(at)%32)
q:if uint32(b4)<=uint32(i){goto r
}
b8= *_i32(a,uint32(k)+12)
b9= *_i32(a,uint32(k)+28)
ca= *_i32(a,uint32(l1)+4048)
cb= *_i32(a,uint32(l1)+8)
R= *_i32(a,uint32(ca+P*cb+Q))
w=int32(*_i8(a,uint32(R)+16))
au=0
if 7<uint32((w-1)&255){j=au
goto e
}
av= *_i32(a,uint32(l0+w<<2+216))
if av== -1{j=au
goto e
}
cc= *_i32(a,uint32(l0+av<<2+396))
j=cc
e:if 7<uint32((w-1)&255){goto f
}
aw= *_i32(a,uint32(l0+w<<2+216))
if aw== -1{goto f
}
ax=l0+aw<<4+268
s: *_i32(a,uint32(b)+16)=0
cd= *_i32(a,uint32(j+ar))
*_i32(a,uint32(b)+20)=cd
ce= *_i32(a,uint32(j)+1248)
*_i32(a,uint32(b)+24)=ce
cf= *_i32(a,uint32(j)+1256)
*_i32(a,uint32(b)+28)=cf
cg= *_i32(a,uint32(j)+1264)
*_i32(a,uint32(b)+32)=cg
ch= *_i32(a,uint32(R)+8)
*_i32(a,uint32(b)+212)=ch
ci= *_i32(a,uint32(l1)+uint32(_consts[145]))
ay= *_i32(a,uint32(k)+8)
az= *_i32(a,uint32(k)+4)
cj= *_i32(a,uint32(l1)+uint32(_consts[146]))
ck= *_i32(a,uint32(cj)+140)
cl=int32(*_u16(a,uint32(l3)+155))
cm= *_i32(a,uint32(R)+20)
*_i32(a,uint32(b)+8)=cm
c=b+40
aA=1
aB=int32(uint32(cl)>>7)&aA
S=b+16
aC=b+8
*_i32(a,uint32(c)+160)=aB
*_i32(a,uint32(c)+144)=int32(uint32(ck)>>3)&aA
*_i32(a,uint32(c)+140)=ci
*_i32(a,uint32(c)+132)=ay
*_i32(a,uint32(c)+128)=az
*_i32(a,uint32(c)+104)=i+(l7-ao<<(uint(J)%32))>>(uint(v)%32)
*_i32(a,uint32(c)+100)=h+(l8-an<<(uint(J)%32))>>(uint(u)%32)
*_i32(a,uint32(c)+96)=L
*_i32(a,uint32(c)+92)=N
*_i64(a,uint32(c))=0
aD=4096
aE=288
aF=10
*_i32(a,uint32(c)+168)=aD-int32(uint32(aE)>>(uint(az)%32))<<(uint(aF)%32)
*_i32(a,uint32(c)+164)=aD-int32(uint32(aE)>>(uint(ay)%32))<<(uint(aF)%32)
if aB!=0{goto t
}
aH=25282176
aI=int32(*_u8(a,uint32(aC)))
if aI!=4{goto u
}
aJ=aH
v:if 5<=L{goto w
}
aK=aJ
x:aL=25282176
aM=int32(*_u8(a,uint32(aC)+2))
if aM!=4{goto y
}
aN=aL
z:if 5<=N{goto A
}
aO=aN
B:aP=aK+aI<<3
aQ=aO+aM<<3
C: *_i32(a,uint32(c)+136)=ax
*_i32(a,uint32(c)+88)=aP
*_i32(a,uint32(c)+84)=aQ
c8= *_i64(a,uint32(S))
*_i64(a,uint32(c)+108)=c8
c9= *_i64(a,uint32(S)+8)
*_i64(a,uint32(c)+116)=c9
cn= *_i32(a,uint32(S)+16)
*_i32(a,uint32(c)+124)=cn
aR=0
*_i32(a,uint32(b)+112)=aR
*_i32(a,uint32(b)+108)=b5
*_i32(a,uint32(b)+104)=l2
*_i32(a,uint32(b)+92)=aR
*_i64(a,uint32(b)+84)=0
l= *_i32(a,uint32(l1)+uint32(_consts[145]))
if 0<K{goto D
}
aS=21-l
E:co=base.B2i32(10<l)
if 10<l{goto F
}
aT=as
G: *_i32(a,uint32(b)+100)=aT
if 10<l{goto H
}
aU=10
I: *_i32(a,uint32(b)+96)=aU-7
cp= *_i32(a,uint32(k)+28)
Fn27122(m,b8+h*b9+i,cp,b+212,b+40,l1,l7+i,l8+h,0,aa)
a=m.M
i=i+N
Q=Q+4
goto q
d:m.G0=b+224
return
b:aV=l1+l2*1336
aW=aV+28
cq= *_i32(a,uint32(aW))
n=int32(*_i8(a,uint32(l3)+17))
*_i64(a,uint32(b)+16)=0
aX=int32(*_u8(a,uint32(l3)+2))
aY=int32(*_u8(a,uint32(e)+uint32(_consts[144])))
aZ=int32(*_u8(a,uint32(e)+uint32(_consts[143])))
if uint32(aY)<uint32(aZ){goto J
}
a0=aZ
K:a1=0
if a1<n{goto L
}
T=1
M:a2=16
o=aV+a2
cr= *_i32(a,uint32(l1)+uint32(_consts[147]))
x=a1
U=b+a2
N:if base.B2i32(x==T)==0{goto O
}
a4=l4<<2-4
a5= *_i32(a,uint32(o)+8)
if a5!=0{goto P
}
a6=0
Q:if int32(base.Ui32(int32(131077))>>(uint(e)%32))&1!=0{goto R
}
a7=0
S:a8= *_i32(a,uint32(o)+4)
if a8!=0{goto T
}
a9=0
U:if int32(base.Ui32(int32(65539))>>(uint(e)%32))&1!=0{goto V
}
ba=0
W:bb=l1+4096
bc=ab&128
p=0
cu=base.B2i32(p<n)
bd=b+120
V=b+116
be=b+112
f=p
q=p
W=l2*1336
X:if f==T<<2{goto d
}
if bc==0{goto Y
}
bf=l0+252
Z:cw= *_i32(a,uint32(f+(l3+8)))
*_i32(a,uint32(b)+220)=cw
cx= *_i32(a,uint32(b+16+f))
*_i32(a,uint32(b)+212)=cx
cy=int32(*_u8(a,uint32(l3)+24))
*_i32(a,uint32(b)+216)=base.B2i32(cy==2)
cz= *_i32(a,uint32(l1)+uint32(_consts[145]))
bg= *_i32(a,uint32(o)+8)
bh= *_i32(a,uint32(o)+4)
cA= *_i32(a,uint32(l1)+uint32(_consts[146]))
cB= *_i32(a,uint32(cA)+140)
cC=int32(*_u16(a,uint32(l3)+155))
cD= *_i32(a,uint32(l3+20))
*_i32(a,uint32(b)+12)=cD
d=b+40
bi=1
bj=int32(uint32(cC)>>7)&bi
if bc!=0{goto aa
}
y=W+bb-4048
ab:bk=b+12
*_i32(a,uint32(d)+160)=bj
*_i32(a,uint32(d)+144)=int32(uint32(cB)>>3)&bi
*_i32(a,uint32(d)+140)=cz
*_i32(a,uint32(d)+132)=bg
*_i32(a,uint32(d)+128)=bh
*_i32(a,uint32(d)+104)=(ba+l7)>>(uint(a8)%32)
*_i32(a,uint32(d)+100)=(a7+l8)>>(uint(a5)%32)
*_i32(a,uint32(d)+96)=l6
*_i32(a,uint32(d)+92)=l5
*_i64(a,uint32(d))=0
bl=4096
bm=288
bn=10
*_i32(a,uint32(d)+168)=bl-int32(uint32(bm)>>(uint(bh)%32))<<(uint(bn)%32)
*_i32(a,uint32(d)+164)=bl-int32(uint32(bm)>>(uint(bg)%32))<<(uint(bn)%32)
if bj!=0{goto ac
}
bp=25282176
bq=int32(*_u8(a,uint32(bk)))
if bq!=4{goto ad
}
br=bp
ae:if 5<=l6{goto af
}
bs=br
ag:bt=25282176
bu=int32(*_u8(a,uint32(bk)+2))
if bu!=4{goto ah
}
bv=bt
ai:if 5<=l5{goto aj
}
bw=bv
ak:bx=bs+bq<<3
by=bw+bu<<3
al: *_i32(a,uint32(d)+136)=bf
*_i32(a,uint32(d)+88)=bx
*_i32(a,uint32(d)+84)=by
da= *_i64(a,uint32(y))
*_i64(a,uint32(d)+108)=da
db= *_i64(a,uint32(y)+8)
*_i64(a,uint32(d)+116)=db
cE= *_i32(a,uint32(y)+16)
*_i32(a,uint32(d)+124)=cE
if n<=0{goto am
}
*_i32(a,uint32(b)+44)=1
bz=7
an: *_i32(a,uint32(b)+108)=cu
*_i32(a,uint32(b)+104)=l2
*_i32(a,uint32(b)+92)=128
*_i32(a,uint32(b)+84)=q
cF= *_i32(a,uint32(l1)+uint32(_consts[148]))
*_i32(a,uint32(b)+88)=cF
*_i32(a,uint32(b)+112)=0
r= *_i32(a,uint32(l1)+uint32(_consts[145]))
if p<n{goto ao
}
bA=21-r
ap:cG=base.B2i32(10<r)
if 10<r{goto aq
}
bB=bz
ar: *_i32(a,uint32(b)+100)=bB
if 10<r{goto as
}
bC=10
at: *_i32(a,uint32(b)+96)=bC-7
if p<n{goto au
}
av:bD=8
*_i32(a,uint32(V))=bD
*_i32(a,uint32(bd))=bD
*_i32(a,uint32(be))=0
aw:if l4==0{goto ax
}
ay:c4=int32(*_u8(a,uint32(l3)+75))
if c4&254==2{goto az
}
aA:c7= *_i32(a,uint32(o)+28)
Fn27122(m,cq,c7,b+220,b+40,l1,l7,l8,q,aa)
a=m.M
f=f+4
q=q+1
W=W+20
goto X
k:I=G
aj= -2-E
aB:ak=aj+1
if ak==0{G=G+ah<<(uint(F)%32)
H=H+1
goto j
}
al= *_i32(a,uint32(I))
b1=int32(*_u8(a,uint32(al)+155))
if b1&128!=0{goto b
}
b2=int32(*_i8(a,uint32(al)+16))
if 0<b2{I=I+4
aj=ak
goto aB
}
goto b
l:ar=1272
goto m
n:as=7
goto o
r:h=L+h
P=P+4
goto p
f:ax=0
goto s
t:aG=25279624
aP=aG
aQ=aG
goto C
u:aJ=25280768
goto v
w:aK=aH
goto x
y:aN=25280768
goto z
A:aO=aL
goto B
D:aS=7
goto E
F:aT=aS
goto G
H:aU=l
goto I
J:a0=aY
goto K
L:T=2
goto M
O:cs=int32(*_i8(a,uint32(l3+x+16)))
ct=int32(*_u8(a,uint32(cr+cs*36)+32))
a3=1
*_i32(a,uint32(U))=(base.B2i32(aX==15)|base.B2i32(aX==23))&base.B2i32(7<uint32(a0))&base.B2i32(uint32(a3)<uint32(ct))
x=x+a3
U=U+4
goto N
P:a6=a4
goto Q
R:a7=a6
goto S
T:a9=a4
goto U
V:ba=a9
goto W
Y:cv= *_i32(a,uint32(f+bb))
bf=cv
goto Z
aa:y=aW
goto ab
ac:bo=25279624
bx=bo
by=bo
goto al
ad:br=25280768
goto ae
af:bs=bp
goto ag
ah:bv=25280768
goto ai
aj:bw=bt
goto ak
am:bz=11
goto an
ao:bA=7
goto ap
aq:bB=bA
goto ar
as:bC=r
goto at
aC: *_i32(a,uint32(be))=1
cI=int32(*_i8(a,uint32(l3)+16))
bE=Fn26790(m,l0,cI)
a=m.M
cJ=int32(*_i8(a,uint32(l3)+17))
bF=Fn26790(m,l0,cJ)
a=m.M
cK= *_i32(a,uint32(l0)+216)
if bE!=0{goto aD
}
bG=0
aE:bH= *_i32(a,uint32(cK)+4)
cM= *_i32(a,uint32(l0)+uint32(_consts[149]))
bI=cM+40
if bF!=0{goto aF
}
bJ=0
aG:X=Fn26791(m,bI,bJ,bH)
a=m.M
Y=Fn26791(m,bI,bH,bG)
a=m.M
z=31
bK=Y>>(uint(z)%32)
s=Y^bK-bK
bL=X>>(uint(z)%32)
bM=X^bL-bL
if uint32(z)<=uint32(bM){goto aH
}
t=bM
aI:A=base.B2i32(uint32(t)<=uint32(s))
if X==0{goto g
}
if Y==0{goto g
}
bN=31
if uint32(bN)<=uint32(s){goto aJ
}
bO=s
aK:bP=2
Z=base.B2i32(uint32(s)<uint32(t))
g=0
aL:if g==24{goto c
}
cO= *_i32(a,uint32(g+A<<(uint(bP)%32))+uint32(_consts[150]))
bQ=cO*t
cP= *_i32(a,uint32(g+(Z<<(uint(bP)%32)+24797312)))
bR=cP*bO
if Z&base.B2i32(bQ<bR)!=0{goto c
}
if A&base.B2i32(bR<bQ)!=0{goto c
}
g=g+8
goto aL
au:cH=int32(*_u8(a,uint32(l3)+156))
if cH&2==0{goto aC
}
goto av
aD:cL= *_i32(a,uint32(bE)+4)
bG=cL
goto aE
aF:cN= *_i32(a,uint32(bF)+4)
bJ=cN
goto aG
aH:t=z
goto aI
h:cS= *_i32(a,uint32(bU))
*_i32(a,uint32(bd))=cS
goto aw
g:bT=2
cR= *_i32(a,uint32(A<<(uint(bT)%32))+uint32(_consts[151]))
*_i32(a,uint32(V))=cR
bU=base.B2i32(uint32(s)<uint32(t))<<(uint(bT)%32)+24797304
goto h
aJ:bO=bN
goto aK
aM:bS=2
cQ= *_i32(a,uint32(A<<(uint(bS)%32)+g)+uint32(_consts[152]))
*_i32(a,uint32(V))=cQ
bU=Z<<(uint(bS)%32)+g+24797280
goto h
c:goto aM
ax:B=b+40
bV=b+212
cT= *_i32(a,uint32(B)+96)
if cT<8{goto a
}
cU= *_i32(a,uint32(B)+92)
if cU<8{goto a
}
cV= *_i32(a,uint32(l1)+uint32(_consts[153]))
if cV!=0{goto a
}
cW=int32(*_i8(a,uint32(q+l3+16)))
cX= *_i32(a,uint32(l1)+uint32(_consts[147]))
cY= *_i32(a,uint32(B)+136)
cZ=Fn26782(m,cY)
a=m.M
if cZ!=0{goto a
}
bW=b+48
base.MemoryCopy(m,bW,int32(24797592),int32(36))
c0= *_i32(a,uint32(bV)+4)
if c0==0{goto i
}
c1=int32(*_u8(a,uint32(l3)+61))
if c1!=0{goto i
}
bY=l3+28
aN:base.MemoryCopy(m,bW,bY,int32(36))
*_i32(a,uint32(B))=1
a:goto ay
i:c2= *_i32(a,uint32(bV))
if c2==0{goto a
}
bX=cX+cW*36
c3=int32(*_u8(a,uint32(bX)+33))
if c3!=0{goto a
}
bY=bX
goto aN
az:c5=int32(*_u8(a,uint32(l3)))
*_u8(a,uint32(b)+196)=uint8(c5)
dc= *_i64(a,uint32(l3)+68)
*_i64(a,uint32(b)+188)=dc
if f==4{goto aO
}
aP:c6= *_i32(a,uint32(l1)+uint32(_consts[154]))
*_i32(a,uint32(b)+188)=c6
goto aA
aO: *_i32(a,uint32(b)+44)=2
*_i32(a,uint32(b)+84)=0
goto aP
}
func Fn27461(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var O,aO,aP,r,P,aQ,aR,aS,aT,aU,aV,aW,n,aX,aY,aZ int32
var s,Q,a0,R,e,o,p,t,S,T,u,U,a1,V,v,W int32
var X,Y,Z,aa,ab,j,ac,w,ad,q,b,f,ae,k,c,af int32
var a2,a3,a4,a5,a6,a7,x,a8,a9,ba,bb,bc,bd,be,bf,bg int32
var bh,bi,bj,bk,bl,bm,y,ag,ah,z,ai,bn,aj,A,ak,al int32
var B,am,bo,an,g,d,bp,bq,l,ao,br,bs,ap,aq,bt,bu int32
var bv,C,D,ar,as,E,at,bw,au,F,av,aw,G,ax,bx,ay int32
var h,H,by,bz,az,bA,bB,aA,aB,bC,bD,bE,I,aC,aD,J int32
var aE,bF,aF,K,aG,aH,L,aI,bG,aJ,i,N,bH,bI,aK,bJ int32
var bK,aL,aM,bL,bM,bN,aN,bO,bP,bQ int32
var bR int64
*_i32(a,uint32(l1)+4)=l3
O= *_i32(a,uint32(l1)+8)
aO= *_i32(a,uint32(l0)+uint32(_consts[155]))
if O!=aO{goto k
}
r= *_i32(a,uint32(l0)+uint32(_consts[156]))
P= *_i32(a,uint32(l1)+12)
if r!=P{n=P
goto a
}
aQ= *_i32(a,uint32(l0)+uint32(_consts[157]))
aR= *_i32(a,uint32(l1)+16)
if aQ!=aR{goto b
}
aS= *_i32(a,uint32(l0)+uint32(_consts[158]))
aT= *_i32(a,uint32(l1)+20)
if aS!=aT{goto b
}
aU= *_i32(a,uint32(l0)+uint32(_consts[159]))
aV= *_i32(a,uint32(l1)+24)
if aU!=aV{goto b
}
aW= *_i32(a,uint32(l0)+uint32(_consts[160]))
if aW==l3{goto l
}
n=r
a:aX= *_i32(a,uint32(l1)+20)
aY= *_i32(a,uint32(l1)+16)
aZ= *_i32(a,uint32(l1)+24)
s=l0+73728
Q= -8192
a0=base.I32_div_s(112-l3<<4,int32(-7))
R=a0- -64
e=0
o=s
p=l0
m:if e!=256{goto n
}
*_i32(a,uint32(l0)+uint32(_consts[160]))=l3
bR= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(l0)+uint32(_consts[155]))=bR
bO= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l0)+uint32(_consts[157]))=bO
bP= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(l0)+uint32(_consts[158]))=bP
bQ= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(l0)+uint32(_consts[159]))=bQ
l:return
k:aP= *_i32(a,uint32(l1)+12)
n=aP
goto a
b:n=r
goto a
n:switch l2-8{case 0:t=25073424
goto c
default:V=65535
case 2:goto o
case 4:goto p
}
q:v=base.I32_extend16_s(V)
switch l2-8{case 0:goto r
default:j= -1
case 2:goto s
case 4:goto t
}
d:if e!=0{goto u
}
ac=64
v:w=0
ad=base.B2i32(l3!=w)&base.B2i32(e!=w)
if ad!=0{goto w
}
q=64
x:b=e<<4
f=w
ae=ac
y:if f==4{goto z
}
if f==0{goto A
}
switch l2-8{case 0:A=25074960
goto e
default:an=65535
case 2:goto B
case 4:goto C
}
D:g=base.I32_extend16_s(an)
E:d=f+p
bp=int32(uint32(g*q)>>7)
*_u16(a,uint32(d)+uint32(_consts[161]))=uint16(bp)
bq=base.I32_div_s(int32(65536),g)
*_u16(a,uint32(d)+uint32(_consts[162]))=uint16(bq)
if ad!=0{goto F
}
l=ae
G:ao=7
br=int32(uint32(l*g)>>(uint(ao)%32))
*_u16(a,uint32(d)+uint32(_consts[163]))=uint16(br)
bs=int32(uint32(g*j- -64)>>(uint(ao)%32))
*_u16(a,uint32(d- -8192))=uint16(bs)
ap=1
aq=base.I32_clz(g)^31
bt=ap<<(uint(16-aq)%32)
*_u16(a,uint32(d)+uint32(_consts[164]))=uint16(bt)
bu=base.I32_div_s(int32(65536)<<(uint(aq)%32),g)
bv=bu+ap
*_u16(a,uint32(d))=uint16(bv)
C=f+o
*_u16(a,uint32(C))=uint16(g)
if f==0{goto H
}
switch l2-8{case 0:F=25074960
goto f
default:ay=65535
case 2:goto I
case 4:goto J
}
K:h=base.I32_extend16_s(ay)
L:H=7
by=int32(uint32(h*l)>>(uint(H)%32))
*_u16(a,uint32(d)+uint32(_consts[165]))=uint16(by)
bz=int32(uint32(h*q)>>(uint(H)%32))
*_u16(a,uint32(d)+uint32(_consts[166]))=uint16(bz)
az=65536
bA=base.I32_div_s(az,h)
*_u16(a,uint32(d)+uint32(_consts[167]))=uint16(bA)
bB=int32(uint32(h*j- -64)>>(uint(H)%32))
*_u16(a,uint32(d)+uint32(_consts[168]))=uint16(bB)
aA=1
aB=base.I32_clz(h)^31
bC=aA<<(uint(16-aB)%32)
*_u16(a,uint32(d)+uint32(_consts[169]))=uint16(bC)
bD=base.I32_div_s(az<<(uint(aB)%32),h)
bE=bD+aA
*_u16(a,uint32(d)+uint32(_consts[170]))=uint16(bE)
*_u16(a,uint32(C)+uint32(_consts[164]))=uint16(h)
if f==0{goto M
}
switch l2-8{case 0:K=25074960
goto g
default:aJ=65535
case 2:goto N
case 4:goto O
}
P:i=base.I32_extend16_s(aJ)
Q:N=7
bH=int32(uint32(i*l)>>(uint(N)%32))
*_u16(a,uint32(d)+uint32(_consts[171]))=uint16(bH)
bI=int32(uint32(i*q)>>(uint(N)%32))
*_u16(a,uint32(d)+uint32(_consts[172]))=uint16(bI)
aK=65536
bJ=base.I32_div_s(aK,i)
*_u16(a,uint32(d)+uint32(_consts[173]))=uint16(bJ)
bK=int32(uint32(i*j- -64)>>(uint(N)%32))
*_u16(a,uint32(d)+uint32(_consts[174]))=uint16(bK)
aL=1
aM=base.I32_clz(i)^31
bL=aL<<(uint(16-aM)%32)
*_u16(a,uint32(d)+uint32(_consts[175]))=uint16(bL)
bM=base.I32_div_s(aK<<(uint(aM)%32),i)
bN=bM+aL
*_u16(a,uint32(d)+uint32(_consts[176]))=uint16(bN)
*_u16(a,uint32(C- -8192))=uint16(i)
f=f+2
ae=l
goto y
c:S=e+0
T=0
if T<S{goto R
}
u=T
S:if 255<=u{goto T
}
U=u
U:a1=int32(*_u16(a,uint32(t+U<<1)))
V=a1
goto q
p:t=25074448
goto c
o:t=25073936
goto c
R:u=S
goto S
T:U=255
goto U
t:if v<2368{goto V
}
aa=80
W:if e!=0{goto X
}
ab=64
Y:j=ab
goto d
s:if v<592{goto Z
}
Y=80
aa:if e!=0{goto ab
}
Z=64
ac:j=Z
goto d
r:if v<148{goto ad
}
W=80
ae:if e!=0{goto af
}
X=64
ag:j=X
goto d
ad:W=84
goto ae
af:X=W
goto ag
Z:Y=84
goto aa
ab:Z=Y
goto ac
V:aa=84
goto W
X:ab=aa
goto Y
u:ac=48
goto v
w:q=R
goto x
ah:aN=16
e=e+1
o=o+aN
p=p+aN
goto m
z:k= -12
ai:if k==0{goto ah
}
c=k+p
af=16
a2=int32(*_u16(a,uint32(l0+b)+2))
*_u16(a,uint32(c+af))=uint16(a2)
a3=int32(*_u16(a,uint32(b+(l0+16384))+2))
*_u16(a,uint32(c)+uint32(_consts[177]))=uint16(a3)
a4=int32(*_u16(a,uint32(b+(l0+28672))+2))
*_u16(a,uint32(c)+uint32(_consts[178]))=uint16(a4)
a5=int32(*_u16(a,uint32(b+(l0+4096))+2))
*_u16(a,uint32(c)+uint32(_consts[8]))=uint16(a5)
a6=int32(*_u16(a,uint32(b+(l0-Q))+2))
*_u16(a,uint32(c)+uint32(_consts[179]))=uint16(a6)
a7=int32(*_u16(a,uint32(b+(l0+12288))+2))
*_u16(a,uint32(c)+uint32(_consts[180]))=uint16(a7)
x=k+o
a8=int32(*_u16(a,uint32(b+s)+2))
*_u16(a,uint32(x+af))=uint16(a8)
a9=int32(*_u16(a,uint32(b+(l0+40960))+2))
*_u16(a,uint32(c)+uint32(_consts[181]))=uint16(a9)
ba=int32(*_u16(a,uint32(b+(l0+20480))+2))
*_u16(a,uint32(c)+uint32(_consts[182]))=uint16(ba)
bb=int32(*_u16(a,uint32(b+(l0+32768))+2))
*_u16(a,uint32(c)+uint32(_consts[183]))=uint16(bb)
bc=int32(*_u16(a,uint32(b+(l0+49152))+2))
*_u16(a,uint32(c)+uint32(_consts[184]))=uint16(bc)
bd=int32(*_u16(a,uint32(b+(l0+57344))+2))
*_u16(a,uint32(c)+uint32(_consts[185]))=uint16(bd)
be=int32(*_u16(a,uint32(b+(l0+65536))+2))
*_u16(a,uint32(c)+uint32(_consts[186]))=uint16(be)
bf=int32(*_u16(a,uint32(b+(l0+77824))+2))
*_u16(a,uint32(x)+uint32(_consts[8]))=uint16(bf)
bg=int32(*_u16(a,uint32(b+(l0+45056))+2))
*_u16(a,uint32(c)+uint32(_consts[187]))=uint16(bg)
bh=int32(*_u16(a,uint32(b+(l0+24576))+2))
*_u16(a,uint32(c)+uint32(_consts[188]))=uint16(bh)
bi=int32(*_u16(a,uint32(b+(l0+36864))+2))
*_u16(a,uint32(c)+uint32(_consts[189]))=uint16(bi)
bj=int32(*_u16(a,uint32(b+(l0+53248))+2))
*_u16(a,uint32(c)+uint32(_consts[190]))=uint16(bj)
bk=int32(*_u16(a,uint32(b+(l0+61440))+2))
*_u16(a,uint32(c)+uint32(_consts[191]))=uint16(bk)
bl=int32(*_u16(a,uint32(b+(l0+69632))+2))
*_u16(a,uint32(c)+uint32(_consts[192]))=uint16(bl)
bm=int32(*_u16(a,uint32(s-Q+b)+2))
*_u16(a,uint32(x)+uint32(_consts[179]))=uint16(bm)
k=k+2
goto ai
A:switch l2-8{case 0:y=25073424
goto h
default:aj=65535
case 2:goto aj
case 4:goto ak
}
al:g=base.I32_extend16_s(aj)
goto E
h:ag=e+O
ah=0
if ah<ag{goto am
}
z=ah
an:if 255<=z{goto ao
}
ai=z
ap:bn=int32(*_u16(a,uint32(y+ai<<1)))
aj=bn
goto al
ak:y=25074448
goto h
aj:y=25073936
goto h
am:z=ag
goto an
ao:ai=255
goto ap
e:ak=e+0
al=0
if al<ak{goto aq
}
B=al
ar:if 255<=B{goto as
}
am=B
at:bo=int32(*_u16(a,uint32(A+am<<1)))
an=bo
goto D
C:A=25075984
goto e
B:A=25075472
goto e
aq:B=ak
goto ar
as:am=255
goto at
F:l=R
goto G
H:switch l2-8{case 0:D=25073424
goto i
default:au=65535
case 2:goto au
case 4:goto av
}
aw:h=base.I32_extend16_s(au)
goto L
i:ar=e+n
as=0
if as<ar{goto ax
}
E=as
ay:if 255<=E{goto az
}
at=E
aA:bw=int32(*_u16(a,uint32(D+at<<1)))
au=bw
goto aw
av:D=25074448
goto i
au:D=25073936
goto i
ax:E=ar
goto ay
az:at=255
goto aA
f:av=e+aX
aw=0
if aw<av{goto aB
}
G=aw
aC:if 255<=G{goto aD
}
ax=G
aE:bx=int32(*_u16(a,uint32(F+ax<<1)))
ay=bx
goto K
J:F=25075984
goto f
I:F=25075472
goto f
aB:G=av
goto aC
aD:ax=255
goto aE
M:switch l2-8{case 0:I=25073424
goto j
default:aF=65535
case 2:goto aF
case 4:goto aG
}
aH:i=base.I32_extend16_s(aF)
goto Q
j:aC=e+aY
aD=0
if aD<aC{goto aI
}
J=aD
aJ:if 255<=J{goto aK
}
aE=J
aL:bF=int32(*_u16(a,uint32(I+aE<<1)))
aF=bF
goto aH
aG:I=25074448
goto j
aF:I=25073936
goto j
aI:J=aC
goto aJ
aK:aE=255
goto aL
g:aG=e+aZ
aH=0
if aH<aG{goto aM
}
L=aH
aN:if 255<=L{goto aO
}
aI=L
aP:bG=int32(*_u16(a,uint32(K+aI<<1)))
aJ=bG
goto P
O:K=25075984
goto g
N:K=25075472
goto g
aM:L=aG
goto aN
aO:aI=255
goto aP
}
func Fn29674(m*base.Module,l0 int32,l1 int32){a:=m.M
var ai,aj,ak,al,e,y,z,am,an,n,o,ao,ap,aq,b,ar int32
var as,A,B,C,at,D,E,F,au,G,H,p,av,I,q,h int32
var r,J,K,L,s,aw,N,ax,ay,O,az,aA,aB,P,aC,aD int32
var aE,aF,Q,aG,aH,i,aI,j,k,R,aJ,aK,aL,S,T,U int32
var V,f,g,aM,aN,l,W,aO,X,aP,aQ,Y,aR,Z,aS,aT int32
var aU,d,c,aV,aW,aX,aY,aZ,a0,a1,t,aa,ab,ac,a2,ad int32
var u,a3,a4,a5,ae,a6,a7,v,w,x,af,ag,ah int32
var a8,a9,ba int64
ai=int32(*_u8(a,uint32(l0)+uint32(_consts[193])))
aj= *_i32(a,uint32(l0))
ak=int32(*_u8(a,uint32(l0)+uint32(_consts[194])))
al=int32(*_u8(a,uint32(aj+ak)+256))
e=base.B2i32(ai&253==0)|base.B2i32(al&254==2)
y= *_i32(a,uint32(l0)+uint32(_consts[195]))
z= *_i32(a,uint32(l0)+uint32(_consts[196]))
am= *_i32(a,uint32(l0))
an=int32(*_u8(a,uint32(l0)+uint32(_consts[194])))
n=int32(*_u8(a,uint32(am+an)+256))
o=int32(*_u8(a,uint32(l0)+uint32(_consts[197])))
if o!=2{goto s
}
t:ap= *_i32(a,uint32(l0)+uint32(_consts[199]))
if 140<ap{goto j
}
aq=1
*_u8(a,uint32(l0)+uint32(_consts[200]))=uint8(aq)
j:if y<z{goto u
}
b=z
v:if o==1{goto w
}
if l1==0{goto x
}
if l1<2{goto b
}
if uint32(l1)<=3{goto y
}
if l1==4{goto z
}
if 5<uint32(l1){goto g
}
if b<480{goto g
}
if 719<b{goto k
}
aD=int32(*_u8(a,uint32(l0)+uint32(_consts[193])))
if aD&253==0{goto k
}
aE=int32(*_u8(a,uint32(l0)+uint32(_consts[201])))
if aE!=1{goto g
}
k:aF= *_i32(a,uint32(l0)+uint32(_consts[199]))
if e!=0{goto A
}
Q=160
B:if Q<aF{goto e
}
aG=int32(*_u8(a,uint32(l0)+uint32(_consts[193])))
if aG&253==0{goto e
}
g:aH=15
*_u8(a,uint32(l0)+uint32(_consts[202]))=uint8(aH)
e:i= *_i32(a,uint32(l0)+uint32(_consts[199]))
if b<480{goto i
}
aI= *_i32(a,uint32(base.B2i32(4<uint32(l1))<<2)+uint32(_consts[203]))
if aI<i{goto i
}
if e!=0{goto i
}
*_i32(a,uint32(l0)+uint32(_consts[204]))=3
i:if l1!=3{goto C
}
*_i64(a,uint32(l0)+uint32(_consts[205]))=1099511627840
if 169<i{goto D
}
S=2
E: *_i32(a,uint32(l0)+uint32(_consts[206]))=S
if b<=719{goto f
}
if 1439<b{goto F
}
T=128
G: *_i32(a,uint32(l0)+uint32(_consts[205]))=T
f:ac=256
a2= *_i32(a,uint32(l0)+uint32(_consts[199]))
if 96<a2{goto H
}
ad=128
I:if 1439<b{goto J
}
u=ad
K: *_i32(a,uint32(l0)+uint32(_consts[207]))=u
*_i32(a,uint32(l0)+uint32(_consts[205]))=u
l:a3= *_i32(a,uint32(l0)+uint32(_consts[208]))
a4=int32(*_u8(a,uint32(l0)+uint32(_consts[209])))
a5= *_i32(a,uint32(a4<<2)+uint32(_consts[210]))
*_i32(a,uint32(l0)+uint32(_consts[211]))=a5
switch a3-1{case 0:ae=18797
goto m
case 1:goto L
default:}
M:a6= *_i32(a,uint32(l0)+uint32(_consts[212]))
if a6==0{goto d
}
if uint32(l1-4)<4294967293{goto d
}
a7=int32(*_u8(a,uint32(l0)+uint32(_consts[197])))
if a7!=0{goto d
}
v= *_i32(a,uint32(l0)+uint32(_consts[195]))
w= *_i32(a,uint32(l0)+uint32(_consts[196]))
if v<w{goto N
}
x=w
O:if x<608{goto P
}
*_i32(a,uint32(l0)+uint32(_consts[213]))=0
if w<=v{goto d
}
if 1080<uint32(x){goto d
}
af=128
*_i32(a,uint32(l0)+uint32(_consts[205]))=af
ag=1044
ah=af
Q: *_i32(a,uint32(l0+384152+ag))=ah
d:return
s:ao= *_i32(a,uint32(l0)+uint32(_consts[198]))
if ao&-2!=10{goto j
}
goto t
u:b=y
goto v
w:if l1<6{goto d
}
ar=int32(*_u8(a,uint32(l0)+uint32(_consts[193])))
if ar&253!=0{goto R
}
C=0
S: *_i32(a,uint32(l0)+uint32(_consts[214]))=C
return
R:as= *_i32(a,uint32(l0)+uint32(_consts[199]))
if 719<b{goto T
}
A=150
U:if e!=0{goto V
}
B=A
W:C=base.B2i32(B<as)
goto S
T:A=120
goto U
V:B=190
goto W
a: *_i32(a,uint32(l0)+uint32(_consts[206]))=d
switch l1-1{case 0:goto X
default:case 4:goto Y
}
if l1<5{goto Z
}
h:a0=int32(*_u8(a,uint32(l0)+uint32(_consts[201])))
if a0!=1{goto c
}
if 480<b{goto c
}
a1= *_i32(a,uint32(l0)+uint32(_consts[199]))
if 127<a1{goto c
}
*_i32(a,uint32(l0)+uint32(_consts[215]))=0
c: *_i64(a,uint32(l0)+uint32(_consts[205]))=1099511627840
t=l0+385192
aa:if 1439<b{goto ab
}
if b<720{aa=1
goto n
}
*_i32(a,uint32(t))=128
if c==0{goto o
}
goto f
b:f=1
g=0
aM= *_i32(a,uint32(l0)+uint32(_consts[216]))
if aM==f{d=f
c=g
goto a
}
aN=int32(*_u8(a,uint32(l0)+uint32(_consts[217])))
if aN==1{d=f
c=g
goto a
}
l= *_i32(a,uint32(l0)+uint32(_consts[199]))
if b<=719{goto ac
}
Y=l1<<3
aR= *_i32(a,uint32(Y)+uint32(_consts[218]))
if aR<l{goto ad
}
aS= *_i32(a,uint32(Y)+uint32(_consts[219]))
if l<=aS{d=f
c=g
goto a
}
aT=2
*_u8(a,uint32(l0)+uint32(_consts[220]))=uint8(aT)
aU=int32(*_u8(a,uint32(l1<<1)+uint32(_consts[221])))
*_u8(a,uint32(l0)+uint32(_consts[222]))=uint8(aU)
d=f
c=g
goto a
p: *_i32(a,uint32(l0+V))=U
goto b
x:if b<=719{goto ae
}
H= *_i32(a,uint32(l0)+uint32(_consts[199]))
if 128<H{goto b
}
*_i32(a,uint32(l0)+uint32(_consts[223]))=0
*_i32(a,uint32(l0)+uint32(_consts[224]))=1
*_i64(a,uint32(l0)+uint32(_consts[225]))=4294967297
if 1079<b{goto af
}
p=2
ag: *_i32(a,uint32(l0)+uint32(_consts[226]))=p
av=int32(*_u8(a,uint32(l0)+uint32(_consts[201])))
if av!=0{goto ah
}
I=2
ai: *_i32(a,uint32(l0)+uint32(_consts[227]))=I
q=p*24
a8= *_i64(a,uint32(q)+uint32(_consts[228]))
*_i64(a,uint32(l0)+uint32(_consts[229]))=a8
a9= *_i64(a,uint32(q)+uint32(_consts[230]))
*_i64(a,uint32(l0)+uint32(_consts[231]))=a9
ba= *_i64(a,uint32(q)+uint32(_consts[232]))
*_i64(a,uint32(l0)+uint32(_consts[233]))=ba
if b<1080{goto b
}
if 108<H{goto b
}
h=1
*_i32(a,uint32(l0)+uint32(_consts[234]))=h
r=2
*_i32(a,uint32(l0)+uint32(_consts[235]))=r
*_i32(a,uint32(l0)+uint32(_consts[236]))=4000
*_i32(a,uint32(l0)+uint32(_consts[237]))=h
*_u8(a,uint32(l0)+uint32(_consts[238]))=uint8(r)
*_i32(a,uint32(l0)+uint32(_consts[239]))=0
if e!=0{goto aj
}
J=r
ak: *_i32(a,uint32(l0)+uint32(_consts[240]))=J
U=h
V=385036
goto p
ae:at= *_i32(a,uint32(l0)+uint32(_consts[199]))
if n==6{goto al
}
D=140
am:if e!=0{goto an
}
E=D
ao:if E<at{goto b
}
F=1
*_i32(a,uint32(l0)+uint32(_consts[237]))=F
au=int32(*_u8(a,uint32(l0)+uint32(_consts[201])))
if au!=0{goto ap
}
G=2
aq: *_i32(a,uint32(l0)+uint32(_consts[227]))=G
U=0
V=385060
goto p
al:D=110
goto am
an:E=70
goto ao
ap:G=F
goto aq
af:p=3
goto ag
ah:I=1
goto ai
aj:J=h
goto ak
y:K=6
if uint32(K)<=uint32(l1){goto ar
}
L=l1
as:s=L-2
if s==0{goto at
}
au:aw= *_i32(a,uint32(s<<2)+uint32(_consts[241]))
N=aw
av:ax=int32(*_u8(a,uint32(l0)+uint32(_consts[201])))
if ax==1{goto aw
}
O=N
ax:az= *_i32(a,uint32(l0)+uint32(_consts[199]))
if O<az{goto q
}
if e!=0{goto q
}
aA=15
*_u8(a,uint32(l0)+uint32(_consts[202]))=uint8(aA)
q:if l1!=2{goto e
}
goto b
ar:L=K
goto as
at:if b<480{N=70
goto av
}
goto au
aw:ay= *_i32(a,uint32(s<<2)+uint32(_consts[242]))
O=ay
goto ax
z:aB= *_i32(a,uint32(l0)+uint32(_consts[199]))
if e!=0{goto ay
}
P=120
az:if P<aB{goto e
}
aC=int32(*_u8(a,uint32(l0)+uint32(_consts[193])))
if aC&253!=0{goto g
}
goto e
ay:P=80
goto az
A:Q=100
goto B
C:j=1
k=2
if e!=0{d=k
c=j
goto a
}
if n==6{d=k
c=j
goto a
}
R=base.B2i32(719<b)
aJ= *_i32(a,uint32(R<<2)+uint32(_consts[243]))
if i<=aJ{goto aA
}
aK= *_i32(a,uint32(R<<2)+uint32(_consts[244]))
if!(aK<i){d=k
c=j
goto a
}
aA:aL=257
*_u16(a,uint32(l0)+uint32(_consts[245]))=uint16(aL)
d=k
c=j
goto a
D:S=1
goto E
F:T=256
goto G
ac:W=l1<<3
aO= *_i32(a,uint32(W)+uint32(_consts[246]))
if aO<l{goto aB
}
aP= *_i32(a,uint32(W)+uint32(_consts[247]))
if l<=aP{d=f
c=g
goto a
}
aQ=2
*_u8(a,uint32(l0)+uint32(_consts[220]))=uint8(aQ)
d=f
c=g
goto a
aB:X=3
*_u8(a,uint32(l0)+uint32(_consts[222]))=uint8(X)
*_u8(a,uint32(l0)+uint32(_consts[220]))=uint8(X)
d=f
c=g
goto a
ad:Z=0
*_u8(a,uint32(l0)+uint32(_consts[222]))=uint8(Z)
*_u8(a,uint32(l0)+uint32(_consts[220]))=uint8(Z)
d=f
c=g
goto a
r:if o!=2{goto l
}
if ab==0{goto l
}
goto f
o:ab=1
goto r
n:if c!=0{goto f
}
ab=aa
goto r
aC:aa=0
goto n
Z: *_i64(a,uint32(l0)+uint32(_consts[205]))=1099511627840
if l1<=0{goto aC
}
t=l0+385192
goto aa
Y:aW=int32(*_u8(a,uint32(l0)+uint32(_consts[193])))
if aW&253==0{goto h
}
aX=int32(*_u8(a,uint32(l0)+uint32(_consts[201])))
if aX!=0{goto h
}
aY= *_i32(a,uint32(l0)+uint32(_consts[199]))
aZ= *_i32(a,uint32(base.B2i32(479<b)<<2)+uint32(_consts[248]))
if aZ<=aY{goto h
}
*_i32(a,uint32(l0)+uint32(_consts[249]))=3
goto h
X:aV= *_i32(a,uint32(l0)+uint32(_consts[199]))
if 200<aV{goto c
}
if e!=0{goto c
}
if n==6{goto c
}
*_i32(a,uint32(l0)+uint32(_consts[250]))=1
goto c
ab: *_i32(a,uint32(t))=256
if c!=0{goto f
}
goto o
H:ad=ac
goto I
J:u=ac
goto K
m: *_i32(a,uint32(l0)+uint32(_consts[211]))=ae
goto M
L:ae=18798
goto m
N:x=v
goto O
P:ag=728
ah=0
goto Q
}
func Fn30636(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var bp,t,bq,br,h,u,b,j,y,bs,v,bt,z,F,bu,A int32
var bv,B,G,H,I,J,bw,bx,K,L,by,bz,w,N,O,bA int32
var bB,k,bC,bD,l,P,Q,bE,bF,n,R,S,T,bG,bH,o int32
var U,V,c,W,X,Y,Z,aa,ab,ac,ad,ae,af,ag,ah,ai int32
var aj,ak,al,am,an,ao,ap,aq,ar,as,at,au,av,aw,ax,ay int32
var az,aA,aB,aC,aD,d,i,C,bI,e,p,aE,q,aF,r,aG int32
var aH,s,aI,aJ,D,E,aK,aL,aM,bJ,x,aN,aO,aP,aQ,f int32
var g,bK,bL,aR,aS,aT,aU,aV,aW,aX,aY,aZ,bM,bN,a0,a1 int32
var a2,a3,a4,bO,bP,a5,a6,a7,a8,bQ,bR,a9,ba,bb,bc,bd int32
var be,bS,bT,bf,bg,bh,bi,bU,bV,bj,bk,bl,bW,bX,bm,bn int32
var bY,bZ,bo int32
bp=m.G0
t=bp-512
m.G0=t
bq= *_i32(a,uint32(l0)+324)
br= *_i32(a,uint32(l1)+80)
h=l2
u=0
for{b=u+t
j=u+br
y= -64
bs= *_i32(a,uint32(j-y))
v=32
bt=int32(*_i16(a,uint32(h+v)))
z=bs*bt
F=192
bu= *_i32(a,uint32(j+F))
A=96
bv=int32(*_i16(a,uint32(h+A)))
B=bu*bv
G=z-B
H=G*11363
I=H+B*20995
J=128
bw= *_i32(a,uint32(j+J))
bx=int32(*_i16(a,uint32(h-y)))
K=bw*bx
L=K*10703
by=int32(*_i16(a,uint32(h)))
bz= *_i32(a,uint32(j))
w=by*bz<<13|1024
N=L+w
O=I+N
bA= *_i32(a,uint32(j+A))
bB=int32(*_i16(a,uint32(h+48)))
k=bA*bB
bC= *_i32(a,uint32(j+v))
bD=int32(*_i16(a,uint32(h+16)))
l=bC*bD
P=(k+l)*11086
Q=160
bE= *_i32(a,uint32(j+Q))
bF=int32(*_i16(a,uint32(h+80)))
n=bE*bF
R=n+l
S=R*10217
T=224
bG= *_i32(a,uint32(j+T))
bH=int32(*_i16(a,uint32(h+112)))
o=bG*bH
U=(o+l)*8956
V=P+l*-18730+S+U
c=11
*_i32(a,uint32(b+480))=(O-V)>>(uint(c)%32)
*_i32(a,uint32(b))=(O+V)>>(uint(c)%32)
W=G*2260
X=W+z*7373
Y=K*4433
Z=Y+w
aa=X+Z
ab=o+k
ac=ab* -5461
ad=(k+n)*1136
ae=ac+(P+k*589+ad)
*_i32(a,uint32(b+448))=(aa-ae)>>(uint(c)%32)
*_i32(a,uint32(b+v))=(aa+ae)>>(uint(c)%32)
af=(o+n)* -11086
ag=ad+n*-9222+S+af
ah=H+z*-4926
ai=w-Y
aj=ah+ai
*_i32(a,uint32(b-y))=(ag+aj)>>(uint(c)%32)
*_i32(a,uint32(b+416))=(aj-ag)>>(uint(c)%32)
ak=ac+o*8728+U+af
al=W+B*-4176
am=w-L
an=al+am
*_i32(a,uint32(b+A))=(ak+an)>>(uint(c)%32)
*_i32(a,uint32(b+384))=(an-ak)>>(uint(c)%32)
ao=(l-o)*7350
ap=ab* -10217
aq=3363
ar=(o-n)*aq
as=ao+(ap+o*25733)+ar
at=am-al
*_i32(a,uint32(b+J))=(as+at)>>(uint(c)%32)
*_i32(a,uint32(b+352))=(at-as)>>(uint(c)%32)
au=(n-k)*11529
av=R*5461
aw=au+n*-6278+av+ar
ax=ai-ah
*_i32(a,uint32(b+Q))=(aw+ax)>>(uint(c)%32)
*_i32(a,uint32(b+320))=(ax-aw)>>(uint(c)%32)
ay=(l-k)*aq
az=ay+k*16154+au+ap
aA=Z-X
*_i32(a,uint32(b+F))=(az+aA)>>(uint(c)%32)
*_i32(a,uint32(b+288))=(aA-az)>>(uint(c)%32)
aB=ay+l*-15038+av+ao
aC=N-I
*_i32(a,uint32(b+T))=(aB+aC)>>(uint(c)%32)
*_i32(a,uint32(b+256))=(aC-aB)>>(uint(c)%32)
aD=u+4
if aD!=v{h=h+2
u=aD
continue
}
break
break
}
d=bq+128
i=t
C=0
for{bI= *_i32(a,uint32(l3+C))
e=bI+l4
p= *_i32(a,uint32(i+12))
aE=4
q= *_i32(a,uint32(i+aE))
aF=(p+q)*11086
r= *_i32(a,uint32(i+20))
aG=r+q
aH=aG*10217
s= *_i32(a,uint32(i+28))
aI=(s+q)*8956
aJ=aF+q*-18730+aH+aI
D= *_i32(a,uint32(i+8))
E= *_i32(a,uint32(i+24))
aK=D-E
aL=aK*11363
aM=aL+E*20995
bJ= *_i32(a,uint32(i))
x=bJ<<13+131072
aN= *_i32(a,uint32(i+16))
aO=aN*10703
aP=x+aO
aQ=aM+aP
f=18
g=1023
bK=int32(*_u8(a,uint32(d+int32(uint32(aJ+aQ)>>(uint(f)%32))&g)))
*_u8(a,uint32(e))=uint8(bK)
bL=int32(*_u8(a,uint32(d+int32(uint32(aQ-aJ)>>(uint(f)%32))&g)))
*_u8(a,uint32(e)+15)=uint8(bL)
aR=p+s
aS=aR* -5461
aT=(p+r)*1136
aU=aS+(aF+p*589+aT)
aV=aK*2260
aW=aV+D*7373
aX=aN*4433
aY=x+aX
aZ=aW+aY
bM=int32(*_u8(a,uint32(d+int32(uint32(aU+aZ)>>(uint(f)%32))&g)))
*_u8(a,uint32(e)+1)=uint8(bM)
bN=int32(*_u8(a,uint32(d+int32(uint32(aZ-aU)>>(uint(f)%32))&g)))
*_u8(a,uint32(e)+14)=uint8(bN)
a0=(s+r)* -11086
a1=aT+r*-9222+aH+a0
a2=aL+D*-4926
a3=x-aX
a4=a2+a3
bO=int32(*_u8(a,uint32(d+int32(uint32(a1+a4)>>(uint(f)%32))&g)))
*_u8(a,uint32(e)+2)=uint8(bO)
bP=int32(*_u8(a,uint32(d+int32(uint32(a4-a1)>>(uint(f)%32))&g)))
*_u8(a,uint32(e)+13)=uint8(bP)
a5=aS+s*8728+aI+a0
a6=aV+E*-4176
a7=x-aO
a8=a6+a7
bQ=int32(*_u8(a,uint32(d+int32(uint32(a5+a8)>>(uint(f)%32))&g)))
*_u8(a,uint32(e)+3)=uint8(bQ)
bR=int32(*_u8(a,uint32(d+int32(uint32(a8-a5)>>(uint(f)%32))&g)))
*_u8(a,uint32(e)+12)=uint8(bR)
a9=(q-s)*7350
ba=aR* -10217
bb=3363
bc=(s-r)*bb
bd=a9+(ba+s*25733)+bc
be=a7-a6
bS=int32(*_u8(a,uint32(d+int32(uint32(bd+be)>>(uint(f)%32))&g)))
*_u8(a,uint32(e)+4)=uint8(bS)
bT=int32(*_u8(a,uint32(d+int32(uint32(be-bd)>>(uint(f)%32))&g)))
*_u8(a,uint32(e)+11)=uint8(bT)
bf=(r-p)*11529
bg=aG*5461
bh=bf+r*-6278+bg+bc
bi=a3-a2
bU=int32(*_u8(a,uint32(d+int32(uint32(bh+bi)>>(uint(f)%32))&g)))
*_u8(a,uint32(e)+5)=uint8(bU)
bV=int32(*_u8(a,uint32(d+int32(uint32(bi-bh)>>(uint(f)%32))&g)))
*_u8(a,uint32(e)+10)=uint8(bV)
bj=(q-p)*bb
bk=bj+p*16154+bf+ba
bl=aY-aW
bW=int32(*_u8(a,uint32(d+int32(uint32(bk+bl)>>(uint(f)%32))&g)))
*_u8(a,uint32(e)+6)=uint8(bW)
bX=int32(*_u8(a,uint32(d+int32(uint32(bl-bk)>>(uint(f)%32))&g)))
*_u8(a,uint32(e)+9)=uint8(bX)
bm=bj+q*-15038+bg+a9
bn=aP-aM
bY=int32(*_u8(a,uint32(d+int32(uint32(bm+bn)>>(uint(f)%32))&g)))
*_u8(a,uint32(e)+7)=uint8(bY)
bZ=int32(*_u8(a,uint32(d+int32(uint32(bn-bm)>>(uint(f)%32))&g)))
*_u8(a,uint32(e)+8)=uint8(bZ)
bo=C+aE
if bo!=64{i=i+32
C=bo
continue
}
break
break
}
m.G0=t+512
return
}
func Fn31295(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var bc,bd,be,p,Y,c,bf,bg,J,q,Z,bh,bi,A,bj,bk int32
var aa,K,L,ab,b,N,O,bl,bm,ac,ad,P,Q,ae,af,B int32
var ag,R,ah,ai,bn,bo,bp,bq,aj,ak,e,i,br,bs,bt,bu int32
var bv,al,bw,bx,by,bz,S,am,an,v,bA,bB,ao,ap,bC,bD int32
var aq,ar,as,bE,at,bF,au,bG,av,aw,j,ax,bH,bI,bJ,bK int32
var ay,bL,bM,az,aA,bN,bO,bP,bQ,aB,aC,f,k,bR,bS,bT int32
var bU,bV,aD,bW,bX,bY,bZ,T,aE,U,aF,aG,aH,aI,aJ,C int32
var D,aK,b0,b1,aL,r,t,V,aM,aN,aO,b2,d,aP,w,b3 int32
var W,b4,aQ,b5,aR,b6,l,x,s,b7,b8,b9,ca,cb,aS,cc int32
var aT,aU,g,n,cd,ce,cf,cg,ch,aV,ci,cj,ck,cl,E,aW int32
var aX,aY,aZ,a0,a1,a2,cm,cn,a3,y,co,cp,h,a4,u,cq int32
var a5,a6,cr,a7,cs,a8,ct,cu,a9,F,G,cv,cw,ba,cx,cy int32
var cz,H,X,cA,cB,cC,o,cD,z,bb,I int32
bc=m.G0
bd=m.G4
if bc-bd<65536{goto s
}
be=m.G0
p=be-16
m.G0=p
if 100<uint32(l4){I=8
goto i
}
Y= *_i32(a,uint32(l0)+32)
if Y==0{goto a
}
c= *_i32(a,uint32(l0)+40)
bf= *_i32(a,uint32(l0)+36)
bg= *_i32(a,uint32(l0)+28)
J=bf+bg
q=J
Z=Y
t:bh=int32(*_u8(a,uint32(q+1)))
bi=int32(*_u8(a,uint32(q)))
A=bh|bi<<8
if uint32(A)<=uint32(l1){goto u
}
v:aa=Z-1
if aa!=0{q=q+8
Z=aa
goto t
}
a:if l4!=0{goto w
}
bb=157
x:I=bb
i:m.G0=p+16
return I
s:base.Wasm_trap_unreachable()
for{}
y:K=8
L= *_i32(a,uint32(q+4))
ab=int32(uint32((L^base.I32_rotr(L,int32(16)))&-16711936)>>(uint(K)%32))^base.I32_rotr(L,K)
if uint32(c-J)<uint32(ab){I=K
goto i
}
b=ab+J
N=b+8
if uint32(c)<uint32(N){goto a
}
O= *_i32(a,uint32(b)+4)
bl=int32(*_u8(a,uint32(b)+2))
bm=int32(*_u8(a,uint32(b)+3))
ac=int32(*_u16(a,uint32(b)))
ad=8
switch(ac<<(uint(ad)%32)|int32(uint32(ac)>>(uint(ad)%32)))&65535-1{case 0:goto z
case 1:goto A
case 2:goto B
case 3:goto C
case 4,18:goto D
default:goto a
}
E:goto y
u:bj=int32(*_u8(a,uint32(q+3)))
bk=int32(*_u8(a,uint32(q+2)))
if uint32(l1)<=uint32(bj|bk<<8){goto E
}
goto v
c:if uint32(t)<uint32(r){goto a
}
V=8
aM=bl<<(uint(V)%32)|bm
aN=16
aO=r+(int32(uint32((O^base.I32_rotr(O,aN))&-16711936)>>(uint(V)%32))^base.I32_rotr(O,V))
b2=m.G0
d=b2-aN
m.G0=d
aP=6
w=t-r
if w==0{z=aP
goto f
}
b3= *_i32(a,uint32(l0)+24)
if uint32(b3)<uint32(w+aO){z=aP
goto f
}
W= *_i32(a,uint32(l0)+4)
b4= *_i32(a,uint32(l0)+20)
aQ=Fn30803(m,W,b4+aO)
a=m.M
b5=m.ExcPending
if b5!=0{goto d
}
if aQ!=0{z=aQ
goto f
}
aR=Fn30818(m,W,w,d+8)
a=m.M
b6=m.ExcPending
if b6!=0{goto d
}
if aR!=0{z=aR
goto f
}
l= *_i32(a,uint32(d)+8)
*_i32(a,uint32(d)+12)=l
x=w+l
switch aM-1{case 0,1,7,16:goto F
default:o=8
case 4:goto g
case 5,6,8,17:goto G
case 18:goto k
}
b:Fn30820(m,W,d+8)
a=m.M
cD=m.ExcPending
if cD!=0{goto d
}
z=o
f:m.G0=d+16
I=z
goto i
D:if uint32(c)<uint32(b+24){goto a
}
aA=12
*_i32(a,uint32(p)+12)=b+aA
bN=int32(*_u8(a,uint32(b)+10))
bO=int32(*_u8(a,uint32(b)+9))
bP=int32(*_u8(a,uint32(b)+8))
bQ=int32(*_u8(a,uint32(b)+11))
aB=p+aA
aC=6
f= *_i32(a,uint32(aB))
if uint32(c)<uint32(f+5){T=aC
goto l
}
k= *_i32(a,uint32(l0)+12)
bR=int32(*_u8(a,uint32(f)))
*_u16(a,uint32(k))=uint16(bR)
bS=int32(*_u8(a,uint32(f)+1))
*_u16(a,uint32(k)+2)=uint16(bS)
bT=int32(*_i8(a,uint32(f)+2))
*_u16(a,uint32(k)+4)=uint16(bT)
bU=int32(*_i8(a,uint32(f)+3))
*_u16(a,uint32(k)+6)=uint16(bU)
bV=int32(*_u8(a,uint32(f)+4))
*_u16(a,uint32(k)+8)=uint16(bV)
aD=f+8
if uint32(c)<uint32(aD){T=aC
goto l
}
bW=int32(*_i8(a,uint32(f)+5))
*_u16(a,uint32(k)+10)=uint16(bW)
bX=int32(*_i8(a,uint32(f)+6))
*_u16(a,uint32(k)+12)=uint16(bX)
bY=int32(*_u8(a,uint32(f)+7))
bZ=1
*_u8(a,uint32(l0)+16)=uint8(bZ)
*_u16(a,uint32(k)+14)=uint16(bY)
*_i32(a,uint32(aB))=aD
T=0
l:if T!=0{goto a
}
aE= *_i32(a,uint32(p)+12)
U= *_i32(a,uint32(aE))
aF=8
aG=int32(uint32((U^base.I32_rotr(U,int32(16)))&-16711936)>>(uint(aF)%32))^base.I32_rotr(U,aF)
aH=1
aI=aE+4
if uint32((c-aI)>>(uint(aH)%32))<=uint32(aG-aH){goto a
}
aJ=bP<<24+bO<<16+bN<<8+bQ
C=aI
D=0
aK=aG
H:b0=int32(*_u8(a,uint32(C+1)))
b1=int32(*_u8(a,uint32(C)))
if l1!=b0|b1<<8{goto I
}
r=0-D
t=aJ-D
goto c
C:ar=b+12
if uint32(c)<uint32(ar){goto a
}
if uint32(c)<uint32(b+16){goto a
}
as=int32(*_u8(a,uint32(b)+11))
bE=int32(*_u8(a,uint32(b)+10))
at=bE<<8
bF=int32(*_u8(a,uint32(b)+9))
au=bF<<16
bG=int32(*_u8(a,uint32(b)+8))
av=bG<<24
aw=1
if uint32((c-ar)>>2-aw)<=uint32(as|(at|(au|av))-aw){goto a
}
j=b
ax=av+au+at+as
J:bH=int32(*_u8(a,uint32(j+13)))
bI=int32(*_u8(a,uint32(j+12)))
if l1==bH|bI<<8{goto K
}
az=ax-1
if az!=0{j=j+4
ax=az
goto J
}
goto a
B:v=N+(l1-A)<<1
if uint32(c)<uint32(v+4){goto a
}
bA=int32(*_u8(a,uint32(v)+1))
bB=int32(*_u8(a,uint32(v)))
ao=8
ap=bA|bB<<(uint(ao)%32)
bC=int32(*_u8(a,uint32(v)+3))
bD=int32(*_u8(a,uint32(v)+2))
aq=bC|bD<<(uint(ao)%32)
if ap!=aq{r=ap
t=aq
goto c
}
goto a
A:if uint32(c)<uint32(b+20){goto a
}
ai=12
*_i32(a,uint32(p)+12)=b+ai
bn=int32(*_u8(a,uint32(b)+11))
bo=int32(*_u8(a,uint32(b)+10))
bp=int32(*_u8(a,uint32(b)+9))
bq=int32(*_u8(a,uint32(b)+8))
aj=p+ai
ak=6
e= *_i32(a,uint32(aj))
if uint32(c)<uint32(e+5){S=ak
goto m
}
i= *_i32(a,uint32(l0)+12)
br=int32(*_u8(a,uint32(e)))
*_u16(a,uint32(i))=uint16(br)
bs=int32(*_u8(a,uint32(e)+1))
*_u16(a,uint32(i)+2)=uint16(bs)
bt=int32(*_i8(a,uint32(e)+2))
*_u16(a,uint32(i)+4)=uint16(bt)
bu=int32(*_i8(a,uint32(e)+3))
*_u16(a,uint32(i)+6)=uint16(bu)
bv=int32(*_u8(a,uint32(e)+4))
*_u16(a,uint32(i)+8)=uint16(bv)
al=e+8
if uint32(c)<uint32(al){S=ak
goto m
}
bw=int32(*_i8(a,uint32(e)+5))
*_u16(a,uint32(i)+10)=uint16(bw)
bx=int32(*_i8(a,uint32(e)+6))
*_u16(a,uint32(i)+12)=uint16(bx)
by=int32(*_u8(a,uint32(e)+7))
bz=1
*_u8(a,uint32(l0)+16)=uint8(bz)
*_u16(a,uint32(i)+14)=uint16(by)
*_i32(a,uint32(aj))=al
S=0
m:if S!=0{goto a
}
am=bp<<16|bq<<24|bo<<8|bn
an=am*(l1-A)
r=an
t=an+am
goto c
z:P=N+(l1-A)<<2
if uint32(c)<uint32(P+8){goto a
}
Q= *_i32(a,uint32(P))
ae=16
af= -16711936
B=8
ag=int32(uint32((Q^base.I32_rotr(Q,ae))&af)>>(uint(B)%32))^base.I32_rotr(Q,B)
R= *_i32(a,uint32(P)+4)
ah=int32(uint32((R^base.I32_rotr(R,ae))&af)>>(uint(B)%32))^base.I32_rotr(R,B)
if ag!=ah{r=ag
t=ah
goto c
}
goto a
K:bJ=int32(*_u8(a,uint32(j+19)))
bK=int32(*_u8(a,uint32(j+18)))
ay=8
bL=int32(*_u8(a,uint32(j+15)))
bM=int32(*_u8(a,uint32(j+14)))
r=bL|bM<<(uint(ay)%32)
t=bJ|bK<<(uint(ay)%32)
goto c
I:aL=aK-1
if aL!=0{C=C+2
D=D-aJ
aK=aL
goto H
}
goto a
d:return 0
e:co=int32(*_u8(a,uint32(l0)+17))
if co==0{goto L
}
M:if l5!=0{goto N
}
cA= *_i32(a,uint32(d)+12)
cB=m.T0[y].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l0,cA,x,l2,l3,l4)
a=m.M
cC=m.ExcPending
if cC!=0{goto d
}
o=cB
goto b
k:y=19978
goto e
n:y=19977
goto e
O:cn= *_i32(a,uint32(d)+12)
a3=cn+1
if uint32(x)<uint32(a3){goto P
}
*_i32(a,uint32(d)+12)=a3
goto n
g:y=19976
goto e
o:aW=19975
switch aM-1{case 0,5:y=aW
goto e
case 1,6:goto Q
default:o=8
goto b
case 4:goto g
case 7:goto O
case 8:goto n
case 16,17:goto k
}
G:aT=d+12
aU=6
g= *_i32(a,uint32(aT))
if uint32(x)<uint32(g+5){E=aU
goto p
}
n= *_i32(a,uint32(l0)+12)
cd=int32(*_u8(a,uint32(g)))
*_u16(a,uint32(n))=uint16(cd)
ce=int32(*_u8(a,uint32(g)+1))
*_u16(a,uint32(n)+2)=uint16(ce)
cf=int32(*_i8(a,uint32(g)+2))
*_u16(a,uint32(n)+4)=uint16(cf)
cg=int32(*_i8(a,uint32(g)+3))
*_u16(a,uint32(n)+6)=uint16(cg)
ch=int32(*_u8(a,uint32(g)+4))
*_u16(a,uint32(n)+8)=uint16(ch)
aV=g+8
if uint32(x)<uint32(aV){E=aU
goto p
}
ci=int32(*_i8(a,uint32(g)+5))
*_u16(a,uint32(n)+10)=uint16(ci)
cj=int32(*_i8(a,uint32(g)+6))
*_u16(a,uint32(n)+12)=uint16(cj)
ck=int32(*_u8(a,uint32(g)+7))
cl=1
*_u8(a,uint32(l0)+16)=uint8(cl)
*_u16(a,uint32(n)+14)=uint16(ck)
*_i32(a,uint32(aT))=aV
E=0
p:if E!=0{o=E
goto b
}
goto o
F:if!(uint32(w)<5){s= *_i32(a,uint32(l0)+12)
b7=int32(*_u8(a,uint32(l)))
*_u16(a,uint32(s))=uint16(b7)
b8=int32(*_u8(a,uint32(l)+1))
*_u16(a,uint32(s)+2)=uint16(b8)
b9=int32(*_i8(a,uint32(l)+2))
*_u16(a,uint32(s)+4)=uint16(b9)
ca=int32(*_i8(a,uint32(l)+3))
*_u16(a,uint32(s)+6)=uint16(ca)
cb=int32(*_u8(a,uint32(l)+4))
*_u16(a,uint32(s)+8)=uint16(cb)
aS=0
*_i32(a,uint32(s)+10)=aS
*_u16(a,uint32(s)+14)=uint16(aS)
cc=1
*_u8(a,uint32(l0)+16)=uint8(cc)
*_i32(a,uint32(d)+12)=l+5
goto o
}
o=6
goto b
Q:aX= *_i32(a,uint32(l0)+12)
aY=int32(*_u16(a,uint32(aX)))
aZ=int32(*_u16(a,uint32(aX)+2))
a0=7
a1=3
a2=int32(uint32(aZ+a0)>>(uint(a1)%32))*aY
if uint32(a2)<=uint32(int32(uint32(aY*aZ+a0)>>(uint(a1)%32))){goto g
}
cm= *_i32(a,uint32(d)+12)
if a2==x-cm{y=aW
goto e
}
goto g
P:o=0
goto b
L:cp=int32(*_u8(a,uint32(l0)+16))
if cp!=0{goto R
}
X=6
S:if X!=0{o=X
goto b
}
goto M
R:h= *_i32(a,uint32(l0)+8)
a4= *_i32(a,uint32(l0)+12)
u=int32(*_u16(a,uint32(a4)+2))
*_i32(a,uint32(h)+4)=u
cq=int32(*_u16(a,uint32(a4)))
*_i32(a,uint32(h))=cq
a5=3
a6=int32(*_u8(a,uint32(l0)+18))
if base.I32_popcnt(a6)!=1{H=a5
goto j
}
switch base.I32_ctz(a6){case 0:goto T
case 1:goto U
case 2:goto V
case 3:goto W
default:H=a5
case 5:goto X
}
j:X=H
goto S
h: *_u16(a,uint32(h)+16)=uint16(G)
*_i32(a,uint32(h)+8)=F
if l5!=0{goto q
}
cv= *_i32(a,uint32(l0))
cw= *_i32(a,uint32(cv)+84)
ba=Fn30755(m,cw)
a=m.M
cx=m.ExcPending
if cx!=0{goto d
}
if ba!=0{H=ba
goto j
}
cy= *_i32(a,uint32(h)+12)
if cy==0{goto q
}
cz=1
*_u8(a,uint32(l0)+17)=uint8(cz)
q:H=0
goto j
r:F=a9
G=256
goto h
X:cu=7
*_u8(a,uint32(h)+18)=uint8(cu)
a9=u<<2
goto r
W:ct=2
*_u8(a,uint32(h)+18)=uint8(ct)
a9=u
goto r
V:cs=4
*_u8(a,uint32(h)+18)=uint8(cs)
a8=1
F=int32(uint32(u+a8)>>(uint(a8)%32))
G=16
goto h
U:a7=3
*_u8(a,uint32(h)+18)=uint8(a7)
F=int32(uint32(u+a7)>>2)
G=4
goto h
T:cr=1
*_u8(a,uint32(h)+18)=uint8(cr)
F=int32(uint32(u+7)>>3)
G=2
goto h
N:o=0
goto b
w:bb=21
goto x
}
func Fn31691(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var bX,bY,bZ,p,b0,b1,b2,b3,av,b4,aw,h,b,w,ax,x int32
var y,z,A,ay,B,az,C,aA,aB,aC,aD,q,aE,aF,aG,aH int32
var b5,aI,D,b6,aJ,i,aK,b7,aL,j,c,E,aM,F,G,H int32
var I,aN,J,aO,K,aP,aQ,aR,aS,r,aT,aU,aV,aW,b8,aX int32
var b9,L,N,aY,ca,aZ,k,d,O,a0,P,Q,R,S,a1,T int32
var a2,U,a3,a4,a5,a6,s,a7,a8,a9,ba,cb,bb,cc,bc,V int32
var bd,be,cd,bf,l,e,W,bg,X,Y,Z,aa,bh,ab,bi,ac int32
var bj,bk,bl,bm,t,bn,bo,bp,bq,ce,br,cf,ad,ae,bs,cg int32
var bt,n,f,af,bu,ag,ah,ai,aj,bv,ak,bw,al,bx,by,bz int32
var bA,u,bB,bC,bD,bE,ch,bF,ci,bG,am,bH,bI,cj,bJ,o int32
var g,an,bK,ao,ap,aq,ar,bL,as,bM,at,bN,bO,bP,bQ,v int32
var bR,bS,bT,bU,ck,bV,cl,au,bW,cm int32
bX=m.G0
bY=m.G4
if bX-bY<65536{goto a
}
bZ=m.G0
p=bZ-16
m.G0=p
b0=int32(*_u8(a,uint32(l0)+140))
if b0&8!=0{goto b
}
c: *_i32(a,uint32(l0)+8)=l1
av=int32(*_u8(a,uint32(l0)+124))
if av==127{goto d
}
D=av
e: *_u8(a,uint32(l0)+101)=uint8(D)
*_i32(a,uint32(l0)+12)=l2
b6=int32(*_u8(a,uint32(l0)+140))
aJ=b6& -12
*_u8(a,uint32(l0)+140)=uint8(aJ)
i=l0+100
aK=D+1
if aK&255==127{goto f
}
L=aJ
N=aK
g: *_u8(a,uint32(l0)+140)=uint8(L)
*_u8(a,uint32(l0)+102)=uint8(N)
*_i32(a,uint32(l0)+24)=l3
aY=N+1
if aY&255==127{goto h
}
bc=L
V=aY
i: *_u8(a,uint32(l0)+105)=uint8(V)
*_i32(a,uint32(l0)+48)=l4
bd=bc&244
*_u8(a,uint32(l0)+140)=uint8(bd)
be=V+1
if be&255==127{goto j
}
ad=bd
ae=be
k: *_u8(a,uint32(l0)+140)=uint8(ad)
*_u8(a,uint32(l0)+111)=uint8(ae)
*_i32(a,uint32(l0)+52)=l5
bs=ae+1
if bs&255==127{goto l
}
bG=ad
am=bs
m: *_u8(a,uint32(l0)+112)=uint8(am)
*_i32(a,uint32(l0)+56)=l6
bH=bG&244
*_u8(a,uint32(l0)+140)=uint8(bH)
bI=am+1
if bI&255==127{goto n
}
au=bI
bW=bH
o: *_u8(a,uint32(l0)+140)=uint8(bW)
*_u8(a,uint32(l0)+113)=uint8(au)
cm=au+1
*_u8(a,uint32(l0)+124)=uint8(cm)
m.G0=p+16
return
a:base.Wasm_trap_unreachable()
for{}
b: *_i32(a,uint32(p)+12)=0
b1= *_i32(a,uint32(l0))
b2= *_i32(a,uint32(b1)+128)
m.T0[b2].(func(*base.Module,int32,int32))(m,l0,p+12)
a=m.M
b3=m.ExcPending
if b3==0{goto c
}
return
d:b4=1
*_u8(a,uint32(l0)+124)=uint8(b4)
aw=0
p:h=int32(*_i8(a,uint32(l0)+124))
b=0
w=127
ax= -1
q:x=l0+b
y=int32(*_i8(a,uint32(x+102)))
z=int32(*_i8(a,uint32(x+101)))
A=int32(*_i8(a,uint32(x+100)))
ay=base.B2i32(h<A)&base.B2i32(A<w)
if ay!=0{goto r
}
B=w
s:az=base.B2i32(h<z)&base.B2i32(z<B)
if az!=0{goto t
}
C=B
u:aA=base.B2i32(h<y)&base.B2i32(y<C)
if aA!=0{goto v
}
aB=C
w:if ay!=0{goto x
}
aC=ax
y:if az!=0{goto z
}
aD=aC
A:if aA!=0{goto B
}
q=aD
C:aE=b+3
if aE!=24{b=aE
w=aB
ax=q
goto q
}
if q<0{aI=h
goto D
}
aF=1
aG=h+aF
*_u8(a,uint32(l0)+124)=uint8(aG)
*_u8(a,uint32(q+(l0+100)))=uint8(aG)
aH=aw+aF
if aH!=24{aw=aH
goto p
}
b5=int32(*_u8(a,uint32(l0)+124))
aI=b5
D:D=aI+1
goto e
r:B=A
goto s
t:C=z
goto u
v:aB=y
goto w
x:aC=b
goto y
z:aD=b+1
goto A
B:q=b+2
goto C
f:b7=1
*_u8(a,uint32(l0)+124)=uint8(b7)
aL=0
E:j=int32(*_i8(a,uint32(l0)+124))
c=0
E=127
aM= -1
F:F=l0+c
G=int32(*_i8(a,uint32(F+102)))
H=int32(*_i8(a,uint32(F+101)))
I=int32(*_i8(a,uint32(F+100)))
aN=base.B2i32(j<I)&base.B2i32(I<E)
if aN!=0{goto G
}
J=E
H:aO=base.B2i32(j<H)&base.B2i32(H<J)
if aO!=0{goto I
}
K=J
J:aP=base.B2i32(j<G)&base.B2i32(G<K)
if aP!=0{goto K
}
aQ=K
L:if aN!=0{goto M
}
aR=aM
N:if aO!=0{goto O
}
aS=aR
P:if aP!=0{goto Q
}
r=aS
R:aT=c+3
if aT!=24{c=aT
E=aQ
aM=r
goto F
}
if r<0{aX=j
goto S
}
aU=1
aV=j+aU
*_u8(a,uint32(l0)+124)=uint8(aV)
*_u8(a,uint32(r+i))=uint8(aV)
aW=aL+aU
if aW!=24{aL=aW
goto E
}
b8=int32(*_u8(a,uint32(l0)+124))
aX=b8
S:b9=int32(*_u8(a,uint32(l0)+140))
L=b9& -12
N=aX+1
goto g
G:J=I
goto H
I:K=H
goto J
K:aQ=G
goto L
M:aR=c
goto N
O:aS=c+1
goto P
Q:r=c+2
goto R
h:ca=1
*_u8(a,uint32(l0)+124)=uint8(ca)
aZ=0
T:k=int32(*_i8(a,uint32(l0)+124))
d=0
O=127
a0= -1
U:P=l0+d
Q=int32(*_i8(a,uint32(P+102)))
R=int32(*_i8(a,uint32(P+101)))
S=int32(*_i8(a,uint32(P+100)))
a1=base.B2i32(k<S)&base.B2i32(S<O)
if a1!=0{goto V
}
T=O
W:a2=base.B2i32(k<R)&base.B2i32(R<T)
if a2!=0{goto X
}
U=T
Y:a3=base.B2i32(k<Q)&base.B2i32(Q<U)
if a3!=0{goto Z
}
a4=U
aa:if a1!=0{goto ab
}
a5=a0
ac:if a2!=0{goto ad
}
a6=a5
ae:if a3!=0{goto af
}
s=a6
ag:a7=d+3
if a7!=24{d=a7
O=a4
a0=s
goto U
}
if s<0{bb=k
goto ah
}
a8=1
a9=k+a8
*_u8(a,uint32(l0)+124)=uint8(a9)
*_u8(a,uint32(s+i))=uint8(a9)
ba=aZ+a8
if ba!=24{aZ=ba
goto T
}
cb=int32(*_u8(a,uint32(l0)+124))
bb=cb
ah:cc=int32(*_u8(a,uint32(l0)+140))
bc=cc
V=bb+1
goto i
V:T=S
goto W
X:U=R
goto Y
Z:a4=Q
goto aa
ab:a5=d
goto ac
ad:a6=d+1
goto ae
af:s=d+2
goto ag
j:cd=1
*_u8(a,uint32(l0)+124)=uint8(cd)
bf=0
ai:l=int32(*_i8(a,uint32(l0)+124))
e=0
W=127
bg= -1
aj:X=l0+e
Y=int32(*_i8(a,uint32(X+102)))
Z=int32(*_i8(a,uint32(X+101)))
aa=int32(*_i8(a,uint32(X+100)))
bh=base.B2i32(l<aa)&base.B2i32(aa<W)
if bh!=0{goto ak
}
ab=W
al:bi=base.B2i32(l<Z)&base.B2i32(Z<ab)
if bi!=0{goto am
}
ac=ab
an:bj=base.B2i32(l<Y)&base.B2i32(Y<ac)
if bj!=0{goto ao
}
bk=ac
ap:if bh!=0{goto aq
}
bl=bg
ar:if bi!=0{goto as
}
bm=bl
at:if bj!=0{goto au
}
t=bm
av:bn=e+3
if bn!=24{e=bn
W=bk
bg=t
goto aj
}
if t<0{br=l
goto aw
}
bo=1
bp=l+bo
*_u8(a,uint32(l0)+124)=uint8(bp)
*_u8(a,uint32(t+i))=uint8(bp)
bq=bf+bo
if bq!=24{bf=bq
goto ai
}
ce=int32(*_u8(a,uint32(l0)+124))
br=ce
aw:cf=int32(*_u8(a,uint32(l0)+140))
ad=cf& -12
ae=br+1
goto k
ak:ab=aa
goto al
am:ac=Z
goto an
ao:bk=Y
goto ap
aq:bl=e
goto ar
as:bm=e+1
goto at
au:t=e+2
goto av
l:cg=1
*_u8(a,uint32(l0)+124)=uint8(cg)
bt=0
ax:n=int32(*_i8(a,uint32(l0)+124))
f=0
af=127
bu= -1
ay:ag=l0+f
ah=int32(*_i8(a,uint32(ag+102)))
ai=int32(*_i8(a,uint32(ag+101)))
aj=int32(*_i8(a,uint32(ag+100)))
bv=base.B2i32(n<aj)&base.B2i32(aj<af)
if bv!=0{goto az
}
ak=af
aA:bw=base.B2i32(n<ai)&base.B2i32(ai<ak)
if bw!=0{goto aB
}
al=ak
aC:bx=base.B2i32(n<ah)&base.B2i32(ah<al)
if bx!=0{goto aD
}
by=al
aE:if bv!=0{goto aF
}
bz=bu
aG:if bw!=0{goto aH
}
bA=bz
aI:if bx!=0{goto aJ
}
u=bA
aK:bB=f+3
if bB!=24{f=bB
af=by
bu=u
goto ay
}
if u<0{bF=n
goto aL
}
bC=1
bD=n+bC
*_u8(a,uint32(l0)+124)=uint8(bD)
*_u8(a,uint32(u+i))=uint8(bD)
bE=bt+bC
if bE!=24{bt=bE
goto ax
}
ch=int32(*_u8(a,uint32(l0)+124))
bF=ch
aL:ci=int32(*_u8(a,uint32(l0)+140))
bG=ci
am=bF+1
goto m
az:ak=aj
goto aA
aB:al=ai
goto aC
aD:by=ah
goto aE
aF:bz=f
goto aG
aH:bA=f+1
goto aI
aJ:u=f+2
goto aK
n:cj=1
*_u8(a,uint32(l0)+124)=uint8(cj)
bJ=0
aM:o=int32(*_i8(a,uint32(l0)+124))
g=0
an=127
bK= -1
aN:ao=l0+g
ap=int32(*_i8(a,uint32(ao+102)))
aq=int32(*_i8(a,uint32(ao+101)))
ar=int32(*_i8(a,uint32(ao+100)))
bL=base.B2i32(o<ar)&base.B2i32(ar<an)
if bL!=0{goto aO
}
as=an
aP:bM=base.B2i32(o<aq)&base.B2i32(aq<as)
if bM!=0{goto aQ
}
at=as
aR:bN=base.B2i32(o<ap)&base.B2i32(ap<at)
if bN!=0{goto aS
}
bO=at
aT:if bL!=0{goto aU
}
bP=bK
aV:if bM!=0{goto aW
}
bQ=bP
aX:if bN!=0{goto aY
}
v=bQ
aZ:bR=g+3
if bR!=24{g=bR
an=bO
bK=v
goto aN
}
if v<0{bV=o
goto a0
}
bS=1
bT=o+bS
*_u8(a,uint32(l0)+124)=uint8(bT)
*_u8(a,uint32(v+i))=uint8(bT)
bU=bJ+bS
if bU!=24{bJ=bU
goto aM
}
ck=int32(*_u8(a,uint32(l0)+124))
bV=ck
a0:cl=int32(*_u8(a,uint32(l0)+140))
au=bV+1
bW=cl& -12
goto o
aO:as=ar
goto aP
aQ:at=aq
goto aR
aS:bO=ap
goto aT
aU:bP=g
goto aV
aW:bQ=g+1
goto aX
aY:v=g+2
goto aZ
}
func Fn33602(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,bz,b,bA,av,bB,c,bC,aw,ax,bD,bE,ay,bF,U,az int32
var I,aA,r,n,V,aB,J,W,bG,aC,aD,aE,aF,aG,aH,X int32
var Y,Z,K,z,s,L,N,t,A,l,e,O,aa,o,B,aI int32
var C,ab,bH,u,bI,ac,bJ,bK,ad,bL,v,bM,ae,bN,bO,aJ int32
var aK,bP,bQ,bR,aL,aM,bS,aN,aO,af,bT,w,bU,bV,ag,bW int32
var bX,bY,bZ,b0,b1,aP,aQ,P,ah,b2,ai,aR,b3,b4,b5,b6 int32
var aS,aT,aU,aV,b7,aj,aW,b8,aX,aY,aZ,a0,b9,a1,ak,a2 int32
var a3,a4,a5,a6,a7,a8,ca,cb,a9,D,Q,ba,E,bb,F,G int32
var cc,al,bc,cd,bd,be,am,ce,x,cf,an,cg,ch,bf,bg,bh int32
var bi,bj,ci,bk,cj,ck,bl,bm,bn,bo,bp,bq,R,S,ao,ap int32
var aq,T,br,cl,ar,bs,y,p,H,cm,cn,bt,bu,co,cp,q int32
var cq,as,cr,cs,ct,bv,f,g,h,i,d,j,cu,cv,cw,bw int32
var bx,by,cx,cy,at,au int32
_,_,_,_=bP,ca,cj,cx
k=0
bz=m.G0
b=bz-144
m.G0=b
bA= *_i32(a,uint32(l2))
if k<bA{at=k
au=b
goto f
}
av=Fn34278(m,24)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
if av==0{goto B
}
c=Fn35873(m,av,21759,0,l2)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
aw=b- -64
ax=0
*_u16(a,uint32(b)+4)=uint16(ax)
*_i32(a,uint32(b))=26254004
if aw==ax{goto C
}
bE=0
*_i32(a,uint32(b)+16)=aw
*_u16(a,uint32(b)+4)=uint16(bE)
*_i32(a,uint32(b)+12)=32
D:ay=1
bF= *_i32(a,uint32(l0)+8)
U=int32(*_i16(a,uint32(l0)+4))
if U<0{goto E
}
az=U>>5
F:if az<=0{y=k
p=ay
H=k
goto d
}
I=l0+6
aA=U
r=k
n=ay
V=k
aB=k
J=0
W=k
G:bG= *_i32(a,uint32(l0)+16)
if aA&2!=0{goto H
}
aC=bG
I:aD=int32(*_u16(a,uint32(J<<1+aC)))
if aD!=39{X=r
Y=n
Z=0
goto l
}
if aB&255!=0{bf=r
bg=n
bh=V
bi=J
bj=W
goto m
}
switch r-1{case 0:goto J
case 1,3:goto K
case 2:goto e
default:}
X=r
Y=n
Z=2
l:K=Z
z=X
s=Y
L=V
N=aD
t=J
A=W
g:switch K{case 0:goto L
case 1:goto M
default:}
a9=0
D=s
Q=base.B2i32(L&255==a9)
ba=t
E=A
bb=a9
N:F=0
G=ba+1
cc= *_i32(a,uint32(l0)+8)
al=int32(*_i16(a,uint32(l0)+4))
if al<F{goto O
}
bc=al>>5
P:if bc<=G{y=F
p=D
H=E
goto d
}
cd= *_i32(a,uint32(l0)+16)
if al&2!=0{goto Q
}
bd=cd
R:be=int32(*_u16(a,uint32(G<<1+bd)))
if be==39{goto S
}
K=0
z=F
s=D
L=Q
N=be
t=G
A=E
goto g
f:m.G0=au+144
return at
a:return 0
B: *_i32(a,uint32(l2))=7
at=k
au=b
goto f
C:bD=2
*_u16(a,uint32(b)+4)=uint16(bD)
goto D
n:cx=Fn35521(m,bw)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
at=bx
au=by
goto f
b:cu= *_i32(a,uint32(d))
cv= *_i32(a,uint32(cu)+4)
m.T0[cv].(func(*base.Module,int32))(m,d)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
bw=i
bx=0
by=j
goto n
c: *_i32(a,uint32(l2))=1
i=f
d=g
j=h
goto b
o:cs= *_i32(a,uint32(l2))
if 0<cs{i=b
d=c
j=b
goto b
}
if uint32(l1)<=2{goto T
}
bv=0
U:if bv!=H{i=b
d=c
j=b
goto b
}
bw=b
bx=c
by=b
goto n
h:Fn35879(m,c,as,l2)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
goto o
p:q=Fn34278(m,16)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
if q==0{goto V
}
*_u8(a,uint32(q)+12)=uint8(p)
*_i32(a,uint32(q)+8)=y
*_i32(a,uint32(q)+4)=0
*_i32(a,uint32(q))=25885436
as=q
goto h
W:if p!=2{f=b
g=c
h=b
goto c
}
goto p
e:base.Wasm_trap_unreachable()
for{}
d:cm= *_i32(a,uint32(l2))
if 0<cm{i=b
d=c
j=b
goto b
}
switch y-1{case 0:goto X
case 1,3:goto W
case 2:goto e
default:}
cn= *_i32(a,uint32(b)+8)
bt=int32(*_i16(a,uint32(b)+4))
if bt<0{goto Y
}
bu=bt>>5
Z:if bu<=0{goto o
}
co=Fn33596(m,b,l2)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
as=co
goto h
E:az=bF
goto F
aa:y=R
p=S
H=T
goto d
i:br=aq+1
cl= *_i32(a,uint32(l0)+8)
ar=int32(*_i16(a,uint32(l0)+4))
if ar<0{goto ab
}
bs=ar>>5
ac:if br<bs{aA=ar
r=R
n=S
V=ao
aB=ap
J=br
W=T
goto G
}
goto aa
q:R=bl
S=bm
ao=base.B2i32(bn&255==0)
ap=bo
aq=bp
T=bq
goto i
m:ci=39
*_u16(a,uint32(b)+142)=uint16(ci)
bk=0
cj=Fn35502(m,b,b+142,bk,1)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
bl=bf
bm=bg
bn=bh
bo=bk
bp=bi
bq=bj
goto q
H:aC=I
goto I
r:X=aG
Y=aH
Z=1
goto l
K:aF=2
if base.B2i32(n==aF)==0{f=b
g=c
h=b
goto c
}
aG=r
aH=aF
goto r
J:aE=1
if uint32(n-aE)<2{aG=aE
aH=n
goto r
}
f=b
g=c
h=b
goto c
M:am=0
ce= *_i32(a,uint32(l2))
if am<ce{an=am
goto s
}
x=Fn34278(m,16)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
if x==0{goto ad
}
*_u8(a,uint32(x)+12)=uint8(s)
*_i32(a,uint32(x)+8)=z
*_i32(a,uint32(x)+4)=0
*_i32(a,uint32(x))=25885436
an=x
s:Fn35879(m,c,an,l2)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
ch= *_i32(a,uint32(l2))
if 0<ch{i=b
d=c
j=b
goto b
}
K=2
goto g
L:if L&255==0{goto ae
}
*_u16(a,uint32(b)+142)=uint16(N)
a7=1
a8=0
ca=Fn35502(m,b,b+142,a8,a7)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
R=z
S=s
ao=a7
ap=a8
aq=t
T=A
goto i
ae:l=z
e=s
O=t<<1+2
aa=N
o=t
B=A
af:aI=aa&65535
switch aI-109{case 0:C=2
goto t
case 1,2,3,4,5:goto ag
case 6:goto ah
default:}
if aI==72{goto ai
}
ag:switch l-1{case 0:goto aj
case 1,3:goto ak
case 2:goto e
default:}
al: *_u16(a,uint32(b)+142)=uint16(aa)
aJ=1
aK=0
bP=Fn35502(m,b,b+142,aK,aJ)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
D=e
Q=aK
ba=o
E=B
bb=aJ
goto N
am:a6=1
K=a0
z=P
s=a6
L=0
N=ak
t=o+a6
A=ah
goto g
u:a5=1
l=a2
e=a5
O=O+2
aa=a3
o=o+a5
B=a4
goto af
an:a0=1
b9= *_i32(a,uint32(l0)+16)
if ai&2!=0{goto ao
}
a1=b9
ap:ak=int32(*_u16(a,uint32(a1+O)))
if ak==39{goto am
}
a2=a0
a3=ak
a4=ah
goto u
v:aZ=0
R=l
S=e+1
ao=aZ
ap=aZ
aq=o
T=B
goto i
j:aU=1
aV=C|B
b7= *_i32(a,uint32(l0)+8)
aj=int32(*_i16(a,uint32(l0)+4))
if aj<0{goto aq
}
aW=aj>>5
ar:if aW<=o+aU{goto as
}
b8= *_i32(a,uint32(l0)+16)
if aj&2!=0{goto at
}
aX=b8
au:aY=int32(*_u16(a,uint32(aX+O)))
if aY!=39{a2=C
a3=aY
a4=aV
goto u
}
f=b
g=c
h=b
goto c
av:b3=Fn33596(m,b,l2)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
Fn35879(m,c,b3,l2)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
b6= *_i32(a,uint32(l2))
if 0<b6{i=b
d=c
j=b
goto b
}
aS=int32(*_u16(a,uint32(b)+4))
if aS&1!=0{goto aw
}
aT=aS&30
ax: *_u16(a,uint32(b)+4)=uint16(aT)
goto j
ai:switch l{case 0:goto ay
case 1:goto v
default:}
if e!=2{f=b
g=c
h=b
goto c
}
af=0
bT= *_i32(a,uint32(l2))
if af<bT{ag=af
goto w
}
w=Fn34278(m,16)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
if w==0{goto az
}
bV=2
*_u8(a,uint32(w)+12)=uint8(bV)
*_i32(a,uint32(w)+8)=l
*_i32(a,uint32(w)+4)=0
*_i32(a,uint32(w))=25885436
ag=w
w:Fn35879(m,c,ag,l2)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
bX= *_i32(a,uint32(l2))
if bX<=0{goto k
}
i=b
d=c
j=b
goto b
aA:bR= *_i32(a,uint32(b)+8)
aL=int32(*_i16(a,uint32(b)+4))
if aL<0{goto aB
}
aM=aL>>5
aC:if 0<aM{goto av
}
goto j
t:if C==l{goto v
}
switch l-1{case 0:goto aD
case 1,3:goto aE
case 2:goto e
default:goto aA
}
ah:C=4
goto t
x:ab=0
bH= *_i32(a,uint32(l2))
if ab<bH{ac=ab
goto y
}
u=Fn34278(m,16)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
if u==0{goto aF
}
*_u8(a,uint32(u)+12)=uint8(e)
*_i32(a,uint32(u)+8)=l
*_i32(a,uint32(u)+4)=0
*_i32(a,uint32(u))=25885436
ac=u
y:Fn35879(m,c,ac,l2)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
bK= *_i32(a,uint32(l2))
if bK<=0{goto j
}
i=b
d=c
j=b
goto b
aD:if 2<=uint32(e-1){f=b
g=c
h=b
goto c
}
goto x
aE:if e==2{goto x
}
f=b
g=c
h=b
goto c
aF: *_i32(a,uint32(l2))=7
ac=ab
goto y
z:ad=0
bL= *_i32(a,uint32(l2))
if ad<bL{ae=ad
goto A
}
v=Fn34278(m,16)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
if v==0{goto aG
}
*_u8(a,uint32(v)+12)=uint8(e)
*_i32(a,uint32(v)+8)=l
*_i32(a,uint32(v)+4)=0
*_i32(a,uint32(v))=25885436
ae=v
A:Fn35879(m,c,ae,l2)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
bO= *_i32(a,uint32(l2))
if 0<bO{i=b
d=c
j=b
goto b
}
goto al
ak:if e!=2{f=b
g=c
h=b
goto c
}
goto z
aj:if uint32(e-1)<2{goto z
}
f=b
g=c
h=b
goto c
aG: *_i32(a,uint32(l2))=7
ae=ad
goto A
aB:aM=bR
goto aC
k:P=1
ah=B|P
b2= *_i32(a,uint32(l0)+8)
ai=int32(*_i16(a,uint32(l0)+4))
if ai<0{goto aH
}
aR=ai>>5
aI:if o+P<aR{goto an
}
y=P
p=1
H=ah
goto d
aJ:bY=Fn33596(m,b,l2)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
Fn35879(m,c,bY,l2)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
b1= *_i32(a,uint32(l2))
if 0<b1{i=b
d=c
j=b
goto b
}
aP=int32(*_u16(a,uint32(b)+4))
if aP&1!=0{goto aK
}
aQ=aP&30
aL: *_u16(a,uint32(b)+4)=uint16(aQ)
goto k
ay:bS= *_i32(a,uint32(b)+8)
aN=int32(*_i16(a,uint32(b)+4))
if aN<0{goto aM
}
aO=aN>>5
aN:if 0<aO{goto aJ
}
goto k
aM:aO=bS
goto aN
az: *_i32(a,uint32(l2))=7
ag=af
goto w
aK:aQ=2
goto aL
aH:aR=b2
goto aI
aw:aT=2
goto ax
aq:aW=b7
goto ar
as:y=C
p=aU
H=aV
goto d
at:aX=I
goto au
ao:a1=I
goto ap
O:bc=cc
goto P
Q:bd=I
goto R
S:if bb==0{bf=F
bg=D
bh=Q
bi=G
bj=E
goto m
}
bl=F
bm=D
bn=Q
bo=1
bp=G
bq=E
goto q
ad: *_i32(a,uint32(l2))=7
an=am
goto s
ab:bs=cl
goto ac
X:if uint32(p-1)<2{goto p
}
f=b
g=c
h=b
goto c
Y:bu=cn
goto Z
V: *_i32(a,uint32(l2))=7
as=q
goto h
T:ct=int32(*_u8(a,uint32(l1)+uint32(_consts[251])))
bv=ct
goto U
}
func Fn34210(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,a5,a6,a7,b,a8,a9,ba,bb,bc,bd,be,E,ap,bf,F int32
var bg,o,bh,bi,p,aq,bj,q,bk,G,bl,H,I,J,ar,as int32
var at,K,au,L,r,av,bm,s,bn,N,bo,O,P,Q,aw,ax int32
var ay,R,az,S,t,aA,bp,u,bq,T,br,U,V,W,aB,aC int32
var aD,X,aE,Y,h,v,bs,bt,bu,bv,bw,aF,w,bx,by,bz int32
var bA,aG,x,bB,bC,bD,Z,aH,bE,aa,bF,y,bG,bH,bI,bJ int32
var bK,bL,z,aI,bM,A,bN,aJ,bO,ab,ac,ad,aK,aL,aM,ae int32
var aN,af,B,bP,bQ,bR,bS,aO,bT,bU,bV,bW,j,bX,bY,bZ int32
var b0,d,b1,f,b2,b3,b4,c,b5,b6,b7,b8,aP,aQ,aR,aS int32
var ag,b9,aT,ah,aU,ai,ca,aj,aV,ak,cb,al,aW,am,cc,an int32
var aX,cd,aY,g,ce,ao,cf,aZ,cg,ch,ci,a0,a1,C,cj,ck int32
var cl,cm,cn,co,cp,cq,cr,cs,ct,a2,k,cu,cv,cw,cx,cy int32
var cz,cA,cB,cC,i,cD,cE,cF,cG,cH,cI,cJ,cK,cL,cM,e int32
var cN,cO,cP,cQ,l int32
var a3,a4,D,cR,cS int64
_,_,_,_=bv,bS,cq,cs
n=0
a5=m.G0
a6=m.G4
if a5-a6<65536{goto B
}
a7=m.G0
b=a7-240
m.G0=b
a8= *_i32(a,uint32(l2))
if 0<a8{l=n
goto e
}
switch l1{case 0:goto C
case 1:goto D
case 2:goto E
case 3:goto F
case 4:goto G
default:}
*_i32(a,uint32(l2))=1
l=n
e:m.G0=b+240
return l
B:base.Wasm_trap_unreachable()
for{}
H:if e==0{l=n
goto e
}
cO= *_i32(a,uint32(e))
cP= *_i32(a,uint32(cO)+4)
m.T0[cP].(func(*base.Module,int32))(m,e)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
l=n
goto e
b:cN= *_i32(a,uint32(l2))
if 0<cN{goto H
}
l=e
goto e
G:cL=Fn34206(m,l0,8941779,l2)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
e=cL
goto b
F:j=Fn34206(m,l0,8989046,l2)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
D=0
*_i64(a,uint32(b)+152)=D
*_i64(a,uint32(b)+144)=D
*_i64(a,uint32(b)+136)=D
*_i64(a,uint32(b)+128)=D
*_i32(a,uint32(b)+40)=0
bY=Fn34420(m,l0,8549570,b+128,32,b+40)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
if bY<=0{e=j
goto b
}
b0= *_i32(a,uint32(b)+40)
if 0<b0{e=j
goto b
}
cR=int64(*_u8(a,uint32(b)+136))
cS= *_i64(a,uint32(b)+128)
if cR|(cS^7237954635114312819)!=0{e=j
goto b
}
d=b+40
b1= *_i32(a,uint32(d))
if 0<b1{goto g
}
f=Fn34278(m,28)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
if f==0{goto I
}
b4=m.G0
c=b4-96
m.G0=c
*_i32(a,uint32(f))=25895944
b5=Fn35871(m,f+4,20621,20638,1,d)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
*_i32(a,uint32(b5))=25895976
b7= *_i32(a,uint32(d))
if 0<b7{goto h
}
*_i32(a,uint32(c)+84)=0
b8=int32(*_u8(a,uint32(l0)+4))
switch b8{case 0:ah=9844351
goto i
case 1:goto J
case 2:goto K
default:}
base.Wasm_trap_unreachable()
for{}
E:bd=int32(*(*uint8)(unsafe.Add(a,_consts[252])))
*_u8(a,uint32(b)+196)=uint8(bd)
be= *(*int32)(unsafe.Add(a,_consts[253]))
*_i32(a,uint32(b)+192)=be
*_i32(a,uint32(b)+188)=0
E=b+120
ap=9138410
*_i32(a,uint32(E))=ap
bf=Fn37997(m,ap)
a=m.M
*_i32(a,uint32(E)+4)=bf
F=0
*_i32(a,uint32(b)+180)=F
*_i32(a,uint32(b)+132)=40
*_i32(a,uint32(b)+128)=b+137
*_u16(a,uint32(b)+136)=uint16(F)
bg= *_i32(a,uint32(b)+188)
if F<bg{goto f
}
a3= *_i64(a,uint32(E))
o=b+40
*_i32(a,uint32(o)+4)=b+128
*_i32(a,uint32(o))=25895284
*_i32(a,uint32(o))=25888716
*_i64(a,uint32(b)+232)=a3
*_i64(a,uint32(b)+16)=a3
Fn34421(m,l0,b+16,o,b+188)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
bi= *_i32(a,uint32(b)+188)
if 0<bi{goto f
}
p=b+112
aq=8517964
*_i32(a,uint32(p))=aq
bj=Fn37997(m,aq)
a=m.M
*_i32(a,uint32(p)+4)=bj
q= *_i32(a,uint32(p)+4)
bk= *_i32(a,uint32(b)+180)
if q==bk{goto L
}
M:r=b+104
av=8803845
*_i32(a,uint32(r))=av
bm=Fn37997(m,av)
a=m.M
*_i32(a,uint32(r)+4)=bm
s= *_i32(a,uint32(r)+4)
bn= *_i32(a,uint32(b)+180)
if s==bn{goto N
}
O:t=b+96
aA=8902500
*_i32(a,uint32(t))=aA
bp=Fn37997(m,aA)
a=m.M
*_i32(a,uint32(t)+4)=bp
u= *_i32(a,uint32(t)+4)
bq= *_i32(a,uint32(b)+180)
if u!=bq{goto f
}
T= *_i32(a,uint32(b)+128)
if u==0{h=T
goto d
}
br= *_i32(a,uint32(t))
U=0
if u==U{Y=U
goto m
}
V=T
W=br
aB=u
P:aC=int32(*_u8(a,uint32(V)))
aD=int32(*_u8(a,uint32(W)))
if aC==aD{goto Q
}
Y=aC-aD
m:if Y!=0{goto f
}
h=T
d:v=b+192
bs=Fn37997(m,v)
a=m.M
bt=95
*_u16(a,uint32(bs+v))=uint16(bt)
bu=Fn37997(m,v)
a=m.M
bv=Fn37991(m,bu+v,h)
a=m.M
f:bw=int32(*_u8(a,uint32(l0)+4))
switch bw{case 0:aF=9844351
goto n
case 1:goto R
case 2:goto S
default:}
base.Wasm_trap_unreachable()
for{}
D:bb=Fn34206(m,l0,8999181,l2)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
e=bb
goto b
C:a9=Fn34206(m,l0,8931807,l2)
a=m.M
ba=m.ExcPending
if ba==0{e=a9
goto b
}
a:return 0
L:G= *_i32(a,uint32(b)+128)
if q==0{h=G
goto d
}
bl= *_i32(a,uint32(p))
H=0
if q==H{L=H
goto o
}
I=G
J=bl
ar=q
T:as=int32(*_u8(a,uint32(I)))
at=int32(*_u8(a,uint32(J)))
if as==at{goto U
}
L=as-at
o:if L==0{h=G
goto d
}
goto M
U:K=1
au=ar-K
if au!=0{I=I+K
J=J+K
ar=au
goto T
}
L=H
goto o
N:N= *_i32(a,uint32(b)+128)
if s==0{h=N
goto d
}
bo= *_i32(a,uint32(r))
O=0
if s==O{S=O
goto p
}
P=N
Q=bo
aw=s
V:ax=int32(*_u8(a,uint32(P)))
ay=int32(*_u8(a,uint32(Q)))
if ax==ay{goto W
}
S=ax-ay
p:if S==0{h=N
goto d
}
goto O
W:R=1
az=aw-R
if az!=0{P=P+R
Q=Q+R
aw=az
goto V
}
S=O
goto p
Q:X=1
aE=aB-X
if aE!=0{V=V+X
W=W+X
aB=aE
goto P
}
Y=U
goto m
c:aO=Fn34206(m,l0,b+192,l2)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
bU=int32(*_u8(a,uint32(b)+136))
if bU==0{e=aO
goto b
}
bV= *_i32(a,uint32(b)+128)
Fn34280(m,bV)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
e=aO
goto b
q:Z=b+32
aH=8436067
*_i32(a,uint32(Z))=aH
bE=Fn37997(m,aH)
a=m.M
*_i32(a,uint32(Z)+4)=bE
aa=0
*_i32(a,uint32(b)+92)=aa
*_i32(a,uint32(b)+44)=40
*_i32(a,uint32(b)+40)=b+49
*_u16(a,uint32(b)+48)=uint16(aa)
bF= *_i32(a,uint32(b)+188)
if bF<=aa{goto X
}
Y:Fn34265(m,b+128,b+40)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
bI=int32(*_u8(a,uint32(b)+48))
if bI!=0{goto Z
}
aa:bL= *_i32(a,uint32(b)+188)
if 0<bL{goto c
}
z=b+24
aI=8906206
*_i32(a,uint32(z))=aI
bM=Fn37997(m,aI)
a=m.M
*_i32(a,uint32(z)+4)=bM
A= *_i32(a,uint32(z)+4)
bN= *_i32(a,uint32(b)+180)
if A!=bN{goto c
}
aJ= *_i32(a,uint32(b)+128)
if A!=0{goto ab
}
ac:B=b+192
bP=Fn37997(m,B)
a=m.M
bQ=95
*_u16(a,uint32(bP+B))=uint16(bQ)
bR=Fn37997(m,B)
a=m.M
bS=Fn37991(m,bR+B,aJ)
a=m.M
goto c
j:bA=int32(*_u8(a,uint32(l0)+4))
switch bA{case 0:aG=9844351
goto r
case 1:goto ad
case 2:goto ae
default:}
base.Wasm_trap_unreachable()
for{}
s:bx=int32(*_u8(a,uint32(w)))
if bx!=106{goto j
}
by=int32(*_u8(a,uint32(w)+1))
if by!=97{goto j
}
bz=int32(*_u8(a,uint32(w)+2))
if bz==0{goto q
}
goto j
n:w=aF
goto s
R:aF=l0+5
goto n
S:w=l0+5
goto s
t:bB=int32(*_u8(a,uint32(x)))
if bB!=107{goto c
}
bC=int32(*_u8(a,uint32(x)+1))
if bC!=111{goto c
}
bD=int32(*_u8(a,uint32(x)+2))
if bD!=0{goto c
}
goto q
r:x=aG
goto t
ad:aG=l0+5
goto r
ae:x=l0+5
goto t
X:a4= *_i64(a,uint32(Z))
y=b+232
*_i32(a,uint32(y)+4)=b+40
*_i32(a,uint32(y))=25895284
*_i32(a,uint32(y))=25888716
*_i64(a,uint32(b)+224)=a4
*_i64(a,uint32(b)+8)=a4
Fn34421(m,l0,b+8,y,b+188)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
goto Y
Z:bJ= *_i32(a,uint32(b)+40)
Fn34280(m,bJ)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
goto aa
ab:bO= *_i32(a,uint32(z))
ab=0
if A==ab{af=ab
goto u
}
ac=aJ
ad=bO
aK=A
af:aL=int32(*_u8(a,uint32(ac)))
aM=int32(*_u8(a,uint32(ad)))
if aL==aM{goto ag
}
af=aL-aM
u:if af!=0{goto c
}
goto ac
ag:ae=1
aN=aK-ae
if aN!=0{ac=ac+ae
ad=ad+ae
aK=aN
goto af
}
af=ab
goto u
k:cD= *_i32(a,uint32(b)+40)
if 0<cD{e=j
goto b
}
cE= *_i32(a,uint32(i))
cF= *_i32(a,uint32(cE)+20)
cG=m.T0[cF].(func(*base.Module,int32,int32,int32)int32)(m,i,j,l2)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
cI= *_i32(a,uint32(i))
cJ= *_i32(a,uint32(cI)+4)
m.T0[cJ].(func(*base.Module,int32))(m,i)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
e=cG
goto b
g:i=0
goto k
I:b3= *_i32(a,uint32(d))
if 0<b3{goto g
}
*_i32(a,uint32(d))=7
i=0
goto k
h:m.G0=c+96
cz= *_i32(a,uint32(d))
if cz<=0{i=f
goto k
}
cA= *_i32(a,uint32(f))
cB= *_i32(a,uint32(cA)+4)
m.T0[cB].(func(*base.Module,int32))(m,f)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
goto g
v:ai=Fn35658(m,8636404,aU,c+84)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
aj= *_i32(a,uint32(c)+84)
aV=0
if base.B2i32(aj<=aV)&base.B2i32(aj!= -127)==aV{goto ah
}
ak=Fn35660(m,ai,8561792,0,c+84)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
al= *_i32(a,uint32(c)+84)
aW=0
if base.B2i32(al<=aW)&base.B2i32(al!= -127)==aW{goto ai
}
am=Fn35660(m,ak,8813335,0,c+84)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
an= *_i32(a,uint32(c)+84)
aX=0
if base.B2i32(an<=aX)&base.B2i32(an!= -127)==aX{goto aj
}
cd= *_i32(a,uint32(d))
*_i32(a,uint32(c)+84)=cd
aY=0
ak:g=Fn35654(m,am,aY,c+84)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
ao= *_i32(a,uint32(c)+84)
if g==0{k=ao
goto w
}
if 0<ao{k=ao
goto w
}
cf=2
*_u16(a,uint32(c)+24)=uint16(cf)
*_i32(a,uint32(c)+20)=26254004
aZ=0
*_i32(a,uint32(c)+92)=aZ
if d!=0{goto al
}
am:C=0
x: *_i32(a,uint32(c)+16)=C
cj= *_i32(a,uint32(d))
if cj<=0{goto an
}
Fn35503(m,c+20)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
ao:co= *_i32(a,uint32(f))
cp= *_i32(a,uint32(co)+12)
cq=m.T0[cp].(func(*base.Module,int32,int32,int32)int32)(m,f,c+20,d)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
cs=Fn35521(m,c+20)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
a2= *_i32(a,uint32(c)+84)
if a2<=0{aY=g
goto ak
}
k=a2
w:if k<=0{goto l
}
if k==8{goto l
}
cu= *_i32(a,uint32(d))
if 0<cu{goto l
}
*_i32(a,uint32(d))=k
l:if g==0{goto y
}
Fn35641(m,g)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
y:if am==0{goto z
}
Fn35641(m,am)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
z:if ak==0{goto A
}
Fn35641(m,ak)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
A:if ai==0{goto h
}
Fn35641(m,ai)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
goto h
i:aU=ah
goto v
J:ah=l0+19
goto i
K:aP= *_i32(a,uint32(l0)+28)
aQ= *_i32(a,uint32(aP)+8)
if aQ!=0{ah=aQ
goto i
}
aR=9844351
aS= *_i32(a,uint32(aP)+4)
if aS!=0{goto ap
}
ag=aR
aq:b9=int32(*_u8(a,uint32(ag)))
if b9==64{goto ar
}
aT=ag
as:aU=aT
goto v
ap:ag=aS
goto aq
ar:aT=aR
goto as
ah: *_i32(a,uint32(d))=aj
goto A
ai: *_i32(a,uint32(d))=al
goto z
aj: *_i32(a,uint32(d))=an
goto y
al:cg= *_i32(a,uint32(d))
if 0<cg{C=aZ
goto x
}
if g!=0{goto at
}
a1=1
au: *_i32(a,uint32(d))=a1
goto am
at:ch= *_i32(a,uint32(g)+4)
ci= *_i32(a,uint32(g)+88)
a0=Fn35694(m,ch+20,ci,c+92)
a=m.M
if a0!=0{C=a0
goto x
}
a1=17
goto au
an: *_i32(a,uint32(c)+88)=C
ck= *_i32(a,uint32(c)+92)
Fn35513(m,c+20,1,c+88,ck)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
cm= *_i32(a,uint32(c)+88)
*_i32(a,uint32(c)+12)=cm
goto ao
}
func Fn34318(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,bJ,bK,bL,x,h,bM,q,bN,bO,aK,bP,bQ,e,bR,bS int32
var aL,g,y,aM,aN,X,bT,z,aO,J,aP,bU,aQ,aR,aS,b int32
var i,j,aT,f,Y,Z,bV,bW,n,bX,aU,A,aa,ab,ac,bY int32
var bZ,b0,K,b1,b2,aV,b3,aW,B,r,c,aX,ad,b4,aY,L int32
var b5,aZ,ae,b6,a0,N,af,a1,b7,ag,a2,a3,a4,ah,a5,O int32
var b8,a6,a7,P,ai,o,b9,a8,a9,s,Q,R,C,ba,ca,bb int32
var cb,aj,ak,cc,S,bc,bd,al,be,cd,am,T,an,bf,bg,bh int32
var t,ce,bi,ao,cf,D,cg,ap,aq,bj,bk,ar,bl,as,bm,bn int32
var bo,bp,bq,E,br,bs,bt,bu,F,bv,at,ch,bw,ci,cj,bx int32
var by,ck,cl,au,cm,cn,U,bz,p,av,aw,bA,ax,co,cp,bB int32
var bC,cq,cr,cs,ay,az,bD,aA,bE,ct,cu,V,bF,cv,cw,u int32
var v,d,cx,cy,k,cz,cA,cB,cC,cD,cE,cF,cG,cH,cI,cJ int32
var cK,cL,cM,w,cN,bG,cO,cP,cQ,cR,cS,cT,cU,aB,aC,cV int32
var cW,cX,W,aD,cY,cZ,c0,G,H,c1,bH,bI,aE,c2,c3,c4 int32
var aF,aG,c5,c6,c7,I,aH,c8,c9,da,db,dc,dd int32
var aI,aJ int64
_,_,_,_,_,_,_=b1,cm,cB,cD,cH,cJ,cL
l=0
bJ=m.G0
bK=m.G4
if bJ-bK<65536{goto s
}
bL=m.G0
x=bL+ -64
m.G0=x
h=Fn34278(m,96)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
if h!=0{goto t
}
bO= *_i32(a,uint32(l2))
if 0<bO{goto f
}
*_i32(a,uint32(l2))=7
f:aK=Fn34278(m,96)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
if aK==0{goto u
}
e=Fn34846(m,aK)
a=m.M
aJ=0
*_i64(a,uint32(e)+72)=aJ
bR=2
*_u16(a,uint32(e)+12)=uint16(bR)
*_i32(a,uint32(e)+8)=26254004
*_i32(a,uint32(e))=26224112
*_i64(a,uint32(e)+80)=aJ
*_i64(a,uint32(e)+88)=aJ
bS= *_i32(a,uint32(l2))
if 0<bS{aF=l1
aG=l
goto g
}
aL=1
g= *_i32(a,uint32(l0)+8)
if uint32(g)<=uint32(aL){goto v
}
y=g
w:aM=y<<6
if 67108863<uint32(g){goto x
}
aN=aM|4
y:X=Fn34278(m,aN)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
if X==0{f=l
goto h
}
*_i32(a,uint32(X))=y
z=X+4
aO=y&7
if aO!=0{goto z
}
aS=z
A:if uint32((y-1)&67108863)<7{f=z
goto h
}
b=aS
B:i=2
*_u16(a,uint32(b+452))=uint16(i)
j=26254004
*_i32(a,uint32(b+448))=j
*_u16(a,uint32(b+388))=uint16(i)
*_i32(a,uint32(b+384))=j
*_u16(a,uint32(b+324))=uint16(i)
*_i32(a,uint32(b+320))=j
*_u16(a,uint32(b+260))=uint16(i)
*_i32(a,uint32(b+256))=j
*_u16(a,uint32(b+196))=uint16(i)
*_i32(a,uint32(b+192))=j
*_u16(a,uint32(b+132))=uint16(i)
*_i32(a,uint32(b+128))=j
*_u16(a,uint32(b+68))=uint16(i)
*_i32(a,uint32(b- -64))=j
*_u16(a,uint32(b+4))=uint16(i)
*_i32(a,uint32(b))=j
aT=b+512
if aT!=aM+z{b=aT
goto B
}
f=z
h:if g<=0{n=l
goto i
}
Y=g<<2
Z=Fn34278(m,Y)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
if Z==0{n=l
goto i
}
if Y!=0{goto C
}
D:Fn34280(m,0)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
n=Z
i:bX= *_i32(a,uint32(l0)+8)
if 0<bX{goto E
}
F:if 0<g{goto G
}
aW=0
u=aW
v=aW
j:d=Fn34278(m,124)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
if d==0{aB=u
aC=v
goto k
}
cy=m.G0
k=cy-80
m.G0=k
Fn34216(m,k+44,l1,1,l2)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
Fn34216(m,k+8,l1,0,l2)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
*_i32(a,uint32(d))=25894868
cB=Fn34402(m,d+4,k+8)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
cD=Fn34402(m,d+40,k+44)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
cF=Fn34415(m)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
cH=Fn34402(m,d+76,cF)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
cJ=Fn34397(m,k+8)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
cL=Fn34397(m,k+44)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
*_i32(a,uint32(d))=25895844
w=Fn34278(m,16)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
if w!=0{goto H
}
bG=0
*_i32(a,uint32(d)+120)=bG
*_i32(a,uint32(d)+116)=l1
*_i32(a,uint32(d)+112)=bG
if v!=0{goto I
}
J:if u!=0{goto K
}
L:cU= *_i32(a,uint32(l2))
if 0<cU{goto l
}
*_i32(a,uint32(l2))=7
l:m.G0=k+80
G=0
H=d
c:Fn34280(m,n)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
if f==0{aF=G
aG=H
goto g
}
bH=f-4
bI= *_i32(a,uint32(bH))
if bI!=0{goto M
}
N:Fn33742(m,bH)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
aF=G
aG=H
g:c5= *_i32(a,uint32(e))
c6= *_i32(a,uint32(c5)+4)
m.T0[c6].(func(*base.Module,int32))(m,e)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
I=aF
aH=aG
m:if h!=0{goto O
}
P:if I!=0{goto Q
}
n:m.G0=x- -64
return aH
s:base.Wasm_trap_unreachable()
for{}
a:return 0
t:q=Fn34846(m,h)
a=m.M
aI=0
*_i64(a,uint32(q)+72)=aI
bN=2
*_u16(a,uint32(q)+12)=uint16(bN)
*_i32(a,uint32(q)+8)=26254004
*_i32(a,uint32(q))=26224112
*_i64(a,uint32(q)+80)=aI
*_i64(a,uint32(q)+88)=aI
goto f
u:bQ= *_i32(a,uint32(l2))
if 0<bQ{I=l1
aH=l
goto m
}
*_i32(a,uint32(l2))=7
I=l1
aH=l
goto m
v:y=aL
goto w
x:aN= -1
goto y
z:J=z
aP=aO
R:bU=2
*_u16(a,uint32(J+4))=uint16(bU)
*_i32(a,uint32(J))=26254004
aQ=J- -64
aR=aP-1
if aR!=0{J=aQ
aP=aR
goto R
}
aS=aQ
goto A
C:base.MemoryFill(m,Z,int32(0),Y)
goto D
d:aD=0
if W==aD{G=l1
H=aD
goto c
}
cY=Fn32234(m,W)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
Fn33742(m,cY)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
G=l1
H=aD
goto c
k:if aC==0{W=aB
goto d
}
cV=Fn32234(m,aC)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
Fn33742(m,cV)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
W=aB
goto d
G:B=0
r=l
S:c=f+B<<6
aX=46
ad=0
b4= *_i32(a,uint32(c)+8)
aY=int32(*_i16(a,uint32(c)+4))
if aY<ad{goto T
}
L=aY>>5
U:b5= *_i32(a,uint32(c)+16)
aZ=int32(*_u16(a,uint32(c)+4))
if aZ&2!=0{goto V
}
ae=b5
W:b6= *_i32(a,uint32(c)+8)
a0=base.I32_extend16_s(aZ)
if a0<0{goto X
}
N=a0>>5
Y:if ad<N{goto Z
}
af=N
aa:a1=0
b7=m.G0
ag=b7-16
m.G0=ag
*_u16(a,uint32(ag)+14)=uint16(aX)
a2=N-af
if L<a2{goto ab
}
a3=a2
ac:a4=0
if a4<=L{goto ad
}
ah=a4
ae:if ah<=0{P=a1
goto o
}
a5=ah<<1
O=ae+af<<1
af:b8=int32(*_u16(a,uint32(O)))
if aX==b8{goto ag
}
a6=2
a7=a5-a6
if a7!=0{a5=a7
O=O+a6
goto af
}
P=a1
o:m.G0=ag+16
if P!=0{goto ah
}
ai= -1
ai:if ai<0{U=r
goto p
}
o=ai+1
b9= *_i32(a,uint32(c)+8)
a8=int32(*_i16(a,uint32(c)+4))
if a8<0{goto aj
}
a9=a8>>5
ak:if o==a9{U=r
goto p
}
s=f+16
Q=0
R=n
C= -1
al:if Q==B{F=C
goto e
}
ba=int32(*_u16(a,uint32(s-12)))
if ba&1!=0{goto am
}
bb=0
cb= *_i32(a,uint32(s))
aj=base.I32_extend16_s(ba)
if aj&2!=0{goto an
}
ak=cb
ao:cc= *_i32(a,uint32(s-8))
if aj<0{goto ap
}
S=aj>>5
aq:bc=S&(S>>31)
bd=S-bc
if o<bd{goto ar
}
al=bd
as:be=int32(*_u16(a,uint32(c)+4))
if be&1!=0{E=255
goto b
}
cd= *_i32(a,uint32(c)+8)
am=base.I32_extend16_s(be)
if am<0{goto at
}
T=am>>5
au:if bb<T{goto av
}
an=T
aw:bf=T-an
if o<bf{goto ax
}
bg=bf
ay:bh=0
if bh<=o{goto az
}
t=bh
aA:if ak==0{goto aB
}
ce= *_i32(a,uint32(c)+16)
bi=bc<<1
ao=ak+bi
if al<0{goto aC
}
D=al
aD:cg=base.B2i32(t<D)
ap=base.B2i32(D<t)-cg
if t<D{goto aE
}
aq=D
aF:if aq<=0{E=ap
goto b
}
if am&2!=0{goto aG
}
bj=ce
aH:bk=an<<1+bj
if bk==ao{E=ap
goto b
}
ar=bk
bl=aq+1
as=ao
aI:bm=int32(*_u16(a,uint32(ar)))
bn=int32(*_u16(a,uint32(as)))
if bm==bn{goto aJ
}
E=int32(uint32(bm-bn)>>15)|1
b:br=base.I32_extend8_s(E)
aK:bs=br
aL:if bs!=0{F=C
goto e
}
bt= *_i32(a,uint32(R))
if bt==0{goto aM
}
if bt&1!=0{goto aN
}
bu=C
aO:F=bu
e:bv=Q+1
if g!=bv{s=s- -64
Q=bv
R=R+4
C=F
goto al
}
at=Fn35519(m,x,c,0,o)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
if F!= -1{au=r
goto q
}
bw=n+B<<2
ci= *_i32(a,uint32(bw))
if ci!=0{au=r
goto q
}
cj= *_i32(a,uint32(x)+8)
bx=int32(*_i16(a,uint32(x)+4))
if bx<0{goto aP
}
by=bx>>5
aQ:Fn35564(m,at,by)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
Fn34944(m,h,at,1,l2)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
*_i32(a,uint32(bw))=3
au=r+1
q:cm=Fn35521(m,at)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
U=au
p:bz=B+1
if bz!=g{B=bz
r=U
goto S
}
p=f
av=n
aw=0
bA=g
ax=U
aR:co= *_i32(a,uint32(av))
if co==0{goto aS
}
Fn34944(m,e,p,2,l2)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
ay=aw+1
az=ax
aT:bD=bA-1
if bD!=0{p=p- -64
av=av+4
aw=ay
bA=bD
ax=az
goto aR
}
aA=0
if aA<az{goto aU
}
V=aA
aV:if ay<=0{u=V
v=aA
goto j
}
bF=Fn34945(m,e,l2)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
cw= *_i32(a,uint32(l2))
if 0<cw{aB=V
aC=bF
goto k
}
u=V
v=bF
goto j
aW: *_i32(a,uint32(l2))=7
G=l1
H=0
goto c
E:aU=l0+4
A=0
aa=f
ab=n
aX:ac=0
if A<ac{K=ac
goto r
}
bY= *_i32(a,uint32(aU)+4)
if bY<=A{K=ac
goto r
}
bZ= *_i32(a,uint32(aU)+12)
b0= *_i32(a,uint32(bZ+A<<2))
K=b0
r:if K==0{goto aW
}
b1=Fn35527(m,aa,K)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
*_i32(a,uint32(ab))=0
aV=A+1
b3= *_i32(a,uint32(l0)+8)
if aV<b3{A=aV
aa=aa- -64
ab=ab+4
goto aX
}
goto F
T:L=b4
goto U
V:ae=c+6
goto W
X:N=b6
goto Y
Z:af=ad
goto aa
ab:a3=L
goto ac
ad:ah=a3
goto ae
ag:P=O
goto o
ah:ai=(P-ae)>>1
goto ai
aj:a9=b9
goto ak
am:ca=int32(*_u8(a,uint32(c)+4))
bs=(ca^ -1)&1
goto aL
an:ak=s-10
goto ao
ap:S=cc
goto aq
ar:al=o
goto as
at:T=cd
goto au
av:an=bb
goto aw
ax:bg=o
goto ay
az:t=bg
goto aA
aB:br=base.I32_extend8_s(base.B2i32(t!=0))
goto aK
aC:cf=Fn35766(m,ao+bi)
a=m.M
D=cf
goto aD
aE:aq=t
goto aF
aG:bj=c+6
goto aH
aJ:bo=2
bp=1
bq=bl-bp
if bp<bq{ar=ar+bo
bl=bq
as=as+bo
goto aI
}
E=ap
goto b
aM: *_i32(a,uint32(R))=3
F=C
goto e
aN:bu=Q
goto aO
aP:by=cj
goto aQ
aS:cp= *_i32(a,uint32(p+8))
bB=int32(*_i16(a,uint32(p+4)))
if bB<0{goto aY
}
bC=bB>>5
aZ:Fn35564(m,p,bC)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
Fn34944(m,h,p,2,l2)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
ay=aw
az=ax+1
goto aT
aY:bC=cp
goto aZ
aU:bE=Fn34945(m,h,l2)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
cu= *_i32(a,uint32(l2))
if 0<cu{W=bE
goto d
}
V=bE
goto aV
H: *_i32(a,uint32(w)+12)=1
*_i32(a,uint32(w)+8)=u
*_i32(a,uint32(w)+4)=v
*_i32(a,uint32(w))=25895828
*_i32(a,uint32(d)+120)=0
*_i32(a,uint32(d)+116)=l1
*_i32(a,uint32(d)+112)=w
goto l
I:cO=Fn32234(m,v)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
Fn33742(m,cO)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
goto J
K:cR=Fn32234(m,u)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
Fn33742(m,cR)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
goto L
M:aE=bI<<6+f+ -64
a0:c2=Fn35521(m,aE)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
if c2!=f{aE=aE+ -64
goto a0
}
goto N
O:c8= *_i32(a,uint32(h))
c9= *_i32(a,uint32(c8)+4)
m.T0[c9].(func(*base.Module,int32))(m,h)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
goto P
Q:db= *_i32(a,uint32(I))
dc= *_i32(a,uint32(db)+4)
m.T0[dc].(func(*base.Module,int32))(m,I)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
goto n
goto n
}
func Fn34891(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var h,bi,b,bj,d,ar,bk,z,as,W,at,au,X,bl,A,bm int32
var bn,bo,bp,B,e,bq,av,aw,ax,Y,br,c,ay,q,C,Z int32
var bs,bt,bu,az,aA,bv,bw,D,aB,aC,aD,E,k,f,aa,ab int32
var bx,by,bz,aE,aF,p,ac,aG,aH,bA,i,aI,aJ,ad,F,bB int32
var r,aK,bC,bD,bE,aL,s,G,H,aM,aN,bF,bG,aO,l,aP int32
var aQ,ae,I,bH,af,aR,J,bI,bJ,bK,aS,K,L,aT,aU,aV int32
var ag,ah,ai,N,aW,t,O,aj,bL,bM,bN,aX,aY,bO,bP,P int32
var aZ,a0,a1,a2,Q,g,n,ak,bQ,bR,al,a3,a4,bS,bT,a5 int32
var R,am,an,a6,S,T,bU,bV,bW,bX,bY,a7,U,ao,bZ,u int32
var a8,v,w,a9,b0,b1,b2,ba,bb,ap,aq,V,x,bc,bd,j int32
var y,be,bf,bg,bh,o int32
h=0
bi=m.G0
b=bi-16
m.G0=b
if l4==h{o=h
goto b
}
bj= *_i32(a,uint32(l4))
if 0<bj{o=h
goto b
}
if l0==0{goto f
}
d= *_i32(a,uint32(l0)+4)
if d==0{goto f
}
ar= *_i32(a,uint32(l0)+12)
if ar|l2<0{goto f
}
if l1!=0{goto j
}
if l2<=0{goto j
}
f: *_i32(a,uint32(l4))=1
o=h
b:m.G0=b+16
return o
j:if l1==0{goto g
}
if base.B2i32(uint32(d)<uint32(l1+l2<<1))&base.B2i32(uint32(l1)<=uint32(d))==0{goto q
}
r: *_i32(a,uint32(l4))=1
o=h
goto b
g:if ar==0{goto s
}
X= -1
if l4==0{B=X
goto d
}
bl= *_i32(a,uint32(l4))
if 0<bl{B=X
goto d
}
if l0==0{goto k
}
A= *_i32(a,uint32(l0))
if A==l0{goto l
}
if A==0{goto k
}
bm= *_i32(a,uint32(A))
if bm==A{goto l
}
k: *_i32(a,uint32(l4))=27
e= -1
t:bq= *_i32(a,uint32(l4))
if 0<bq{o=h
goto b
}
av=l3&65523
aw= *_i32(a,uint32(l0)+88)
if aw&1!=0{goto u
}
ax=l3
v:if aw&2!=0{goto w
}
Y=ax
x:br= *_i32(a,uint32(l0)+84)
if uint32(br-3)<4{goto y
}
c=Y&65531
z:ay=c&4
if c&16==0{goto A
}
if ay==0{goto B
}
if e<=0{j=l2
goto a
}
Q= *_i32(a,uint32(l0)+72)
g=l1
n=l2
ak=e+1
C:bQ=Fn34889(m,l0,ak-2,b+12,b+8)
a=m.M
bR=m.ExcPending
if bR!=0{goto c
}
al= *_i32(a,uint32(b)+12)
a3=d+al<<1
if bQ==0{goto D
}
bX=int32(*_u8(a,uint32(Q+al)))
if int32(1)<<(uint(bX)%32)&8194==0{goto E
}
U=g
ao=n
F:bZ= *_i32(a,uint32(b)+8)
u=Fn34892(m,a3,bZ,U,ao,c,l4)
a=m.M
*_i32(a,uint32(b)+8)=u
a8=U+u<<1
if U!=0{goto G
}
v=0
H:w=ao-u
if u<=0{V=v
x=w
goto h
}
a9=1
b0= *_i32(a,uint32(b)+12)
b1=int32(*_u8(a,uint32(Q+b0+u-a9)))
if a9<<(uint(b1)%32)&8194!=0{V=v
x=w
goto h
}
if w<=0{ap=v
aq=w
goto m
}
b2=8207
*_u16(a,uint32(a8))=uint16(b2)
ba=v
bb=w
I:ap=ba+2
aq=bb
m:V=ap
x=aq-1
h:bc=1
bd=ak-bc
if uint32(bc)<uint32(bd){g=V
n=x
ak=bd
goto C
}
j=x
a:y=l2-j
if l4==0{goto e
}
if y<0{goto e
}
be= *_i32(a,uint32(l4))
if 0<be{goto e
}
if y<l2{goto J
}
if l2==y{goto K
}
bg=15
L:bh=bg
M: *_i32(a,uint32(l4))=bh
e:o=y
goto b
q:if uint32(l1)<uint32(d){goto g
}
bk= *_i32(a,uint32(l0)+8)
if uint32(d+bk<<1)<=uint32(l1){goto g
}
goto r
s:z=0
if l4==z{goto i
}
as= *_i32(a,uint32(l4))
if 0<as{goto i
}
if z<l2{goto N
}
if l2==z{goto O
}
at=15
P:au=at
Q: *_i32(a,uint32(l4))=au
i:o=z
goto b
N:W=0
*_u16(a,uint32(l1+W))=uint16(W)
if as== -124{au=W
goto Q
}
goto i
O:at= -124
goto P
d:e=B
goto t
l:Fn34888(m,l0)
a=m.M
bn=m.ExcPending
if bn!=0{goto c
}
bo= *_i32(a,uint32(l4))
if 0<bo{B=X
goto d
}
bp= *_i32(a,uint32(l0)+220)
B=bp
goto d
c:return 0
u:ax=av|4
goto v
w:Y=av|8
goto x
y:c=Y
goto z
A:if ay==0{goto R
}
if e<=0{j=l2
goto a
}
E= *_i32(a,uint32(l0)+72)
k=l2
f=l1
aa=8
ab=h
S:bx=Fn34889(m,l0,ab,b+12,b+8)
a=m.M
by=m.ExcPending
if by!=0{goto c
}
bz= *_i32(a,uint32(l0)+224)
aE= *_i32(a,uint32(bz+aa))
aF=0
if aF<aE{goto T
}
p=aF
U:ac= *_i32(a,uint32(b)+12)
aG=d+ac<<1
aH=int32(*_u8(a,uint32(l0)+80))
if bx==0{goto V
}
if aH&255!=0{goto W
}
l=p
X:if l&5!=0{goto Y
}
ae=k
I=f
Z:bH= *_i32(a,uint32(b)+8)
af=Fn34890(m,aG,bH,I,ae,c,l4)
a=m.M
*_i32(a,uint32(b)+8)=af
aR=I+af<<1
if I!=0{goto aa
}
J=0
ab:bI=int32(*_u8(a,uint32(l0)+80))
if bI!=0{goto ac
}
K=l
ad:L=ae-af
if K&10==0{ai=J
N=L
goto n
}
if L<=0{ag=L
ah=J
goto o
}
if K&2!=0{goto ae
}
aT=K<<28>>31&8207
af: *_u16(a,uint32(aR))=uint16(aT)
aU=L
aV=J
ag:ag=aU
ah=aV+2
o:ai=ah
N=ag-1
n:aW=ab+1
if e!=aW{k=N
f=ai
aa=aa+12
ab=aW
goto S
}
j=N
goto a
R:if e<=0{j=l2
goto a
}
q=l1
C=l2
Z=h
ah:bs=Fn34889(m,l0,Z,b+12,b+8)
a=m.M
bt=m.ExcPending
if bt!=0{goto c
}
bu= *_i32(a,uint32(b)+12)
az=d+bu<<1
aA= *_i32(a,uint32(b)+8)
if bs==0{goto ai
}
bw=Fn34890(m,az,aA,q,C,c,l4)
a=m.M
D=bw
aj: *_i32(a,uint32(b)+8)=D
if q!=0{goto ak
}
aB=0
al:aC=C-D
aD=Z+1
if e!=aD{q=aB
C=aC
Z=aD
goto ah
}
j=aC
goto a
ai:bv=Fn34892(m,az,aA,q,C,c&65513,l4)
a=m.M
D=bv
goto aj
ak:aB=q+D<<1
goto al
T:p=aE
goto U
V:if aH&255!=0{goto am
}
i=p
an:if i&5!=0{goto ao
}
ad=k
F=f
ap:bB= *_i32(a,uint32(b)+8)
r=Fn34892(m,aG,bB,F,ad,c&65517,l4)
a=m.M
*_i32(a,uint32(b)+8)=r
aK=F+r<<1
if r<=0{s=i
goto p
}
bC=int32(*_u8(a,uint32(l0)+80))
if bC==0{s=i
goto p
}
bD= *_i32(a,uint32(b)+12)
bE=int32(*_u8(a,uint32(E+bD+r-1)))
if bE!=0{goto aq
}
aL=i
ar:s=aL
p:if F!=0{goto as
}
G=0
at:H=ad-r
if s&10==0{ai=G
N=H
goto n
}
if H<=0{ag=H
ah=G
goto o
}
if s&2!=0{goto au
}
aM=s<<28>>31&8207
av: *_u16(a,uint32(aK))=uint16(aM)
aU=H
aV=G
goto ag
am:bA=int32(*_u8(a,uint32(E+ac)))
i=p|base.B2i32(bA!=0)
goto an
ao:if 0<k{goto aw
}
aJ=f
ax:ad=k-1
F=aJ
goto ap
aw:if i&1!=0{goto ay
}
aI=i<<29>>31&8207
az: *_u16(a,uint32(f))=uint16(aI)
aJ=f+2
goto ax
ay:aI=8206
goto az
aq:aL=i|2
goto ar
as:G=aK
goto at
au:aM=8206
goto av
W:aN=1
bF= *_i32(a,uint32(b)+8)
bG=int32(*_u8(a,uint32(bF+(E+ac)-aN)))
if aN<<(uint(bG)%32)&8194!=0{goto aA
}
aO=p|4
aB:l=aO
goto X
aA:aO=p
goto aB
Y:if 0<k{goto aC
}
aQ=f
aD:ae=k-1
I=aQ
goto Z
aC:if l&1!=0{goto aE
}
aP=l<<29>>31&8207
aF: *_u16(a,uint32(f))=uint16(aP)
aQ=f+2
goto aD
aE:aP=8206
goto aF
aa:J=aR
goto ab
ac:bJ= *_i32(a,uint32(b)+12)
bK=int32(*_u8(a,uint32(E+bJ)))
if int32(1)<<(uint(bK)%32)&8194!=0{goto aG
}
aS=l|8
aH:K=aS
goto ad
aG:aS=l
goto aH
ae:aT=8206
goto af
B:if e<=0{j=l2
goto a
}
t=l1
O=l2
aj=e+1
aI:bL=Fn34889(m,l0,aj-2,b+12,b+8)
a=m.M
bM=m.ExcPending
if bM!=0{goto c
}
bN= *_i32(a,uint32(b)+12)
aX=d+bN<<1
aY= *_i32(a,uint32(b)+8)
if bL==0{goto aJ
}
bP=Fn34892(m,aX,aY,t,O,c,l4)
a=m.M
P=bP
aK: *_i32(a,uint32(b)+8)=P
if t!=0{goto aL
}
aZ=0
aM:a0=O-P
a1=1
a2=aj-a1
if uint32(a1)<uint32(a2){t=aZ
O=a0
aj=a2
goto aI
}
j=a0
goto a
aJ:bO=Fn34890(m,aX,aY,t,O,c&65529,l4)
a=m.M
P=bO
goto aK
aL:aZ=t+P<<1
goto aM
D:a4= *_i32(a,uint32(b)+8)
bS=int32(*_u8(a,uint32(Q+al+a4-1)))
if bS!=0{goto aN
}
R=g
am=n
aO:an=Fn34890(m,a3,a4,R,am,c&65533,l4)
a=m.M
*_i32(a,uint32(b)+8)=an
a6=R+an<<1
if R!=0{goto aP
}
S=0
aQ:T=am-an
bU= *_i32(a,uint32(b)+12)
bV=int32(*_u8(a,uint32(Q+bU)))
if bV==0{V=S
x=T
goto h
}
if T<=0{ap=S
aq=T
goto m
}
bW=8206
*_u16(a,uint32(a6))=uint16(bW)
ba=S
bb=T
goto I
aN:if 0<n{goto aR
}
a5=g
aS:R=a5
am=n-1
goto aO
aR:bT=8206
*_u16(a,uint32(g))=uint16(bT)
a5=g+2
goto aS
aP:S=a6
goto aQ
E:if 0<n{goto aT
}
a7=g
aU:U=a7
ao=n-1
goto F
aT:bY=8207
*_u16(a,uint32(g))=uint16(bY)
a7=g+2
goto aU
G:v=a8
goto H
J:bf=0
*_u16(a,uint32(l1+y<<1))=uint16(bf)
if be== -124{bh=bf
goto M
}
goto e
K:bg= -124
goto L
}
func Fn36006(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var a5,h,S,T,f,i,U,u,B,b,v,a6,V,W,a7,a8 int32
var a9,C,X,Y,Z,aa,ab,ac,j,D,ad,ae,ba,bb,af,bc int32
var E,ag,ah,ai,aj,ak,al,z,am,an,ao,ap,bd,aq,F,be int32
var w,k,ar,as,at,au,bf,av,G,bg,l,n,aw,H,g,bh int32
var ax,ay,az,d,o,aA,I,c,x,aB,aC,bi,bj,bk,J,aD int32
var aE,aF,aG,aH,aI,p,K,aJ,aK,bl,bm,aL,bn,L,aM,aN int32
var aO,aP,aQ,aR,A,aS,aT,aU,aV,bo,aW,N,bp,y,q,O int32
var aX,aY,aZ,a0,bq,a1,P,br,r,s,a2,Q,e,a3,R,bs int32
var bt,bu,bv,bw,a4,t,bx int32
if l2==0{goto q
}
if l0==0{goto r
}
h=l0
s:S=int32(*_u8(a,uint32(h)))
if S!=0{goto t
}
aw=h
u:H=aw-h
j:g=H+h
bh=int32(*_u8(a,uint32(g)))
if bh==0{goto v
}
ay=int32(*_u8(a,uint32(g)))
if ay!=0{goto w
}
a2=g
x:Q=a2-g
k:e=Q+g
a3=int32(*_i8(a,uint32(e)))
if a3==0{goto y
}
R=e+1
if 0<=a3{t=R
goto a
}
bs=int32(*_i8(a,uint32(R)))
if-65<bs{t=R
goto a
}
bt=int32(*_i8(a,uint32(e)+2))
if-65<bt{goto z
}
bu=int32(*_i8(a,uint32(e)+3))
if-65<bu{goto A
}
bv=int32(*_i8(a,uint32(e)+4))
if-65<bv{goto B
}
bw=int32(*_i8(a,uint32(e)+5))
if bw< -64{goto C
}
a4=e+5
D:t=a4
a:bx=0
*_u8(a,uint32(e))=uint8(bx)
*_i32(a,uint32(l2))=t
return g
q:return 0
r:a5= *_i32(a,uint32(l2))
h=a5
goto s
t:T=int32(*_u8(a,uint32(l1)))
f=h
i=S
E:U=0
if T==U{H=U
goto j
}
u=f+1
B=i&127
b=l1
v=T
F:a6=base.B2i32(0<=base.I32_extend8_s(i))
if 0<=base.I32_extend8_s(i){j=B
goto b
}
V=int32(*_i8(a,uint32(B)+uint32(_consts[254])))
W=(B-126)&255
if 226<=uint32(W){goto G
}
if 196<=uint32(W){goto l
}
j= -2147483648
b:D=v&127
if base.I32_extend8_s(v)<0{goto H
}
if D==j{goto m
}
F=b+1
I:be=int32(*_u8(a,uint32(F)))
w=F
k=be
c:if k&255!=0{b=w
v=k
goto F
}
H=f-h
goto j
J:aw=l
goto u
m:if a6==0{goto K
}
G=u
L:bg=int32(*_u8(a,uint32(G)))
l=G
n=bg
d:if n&255!=0{f=l
i=n
goto E
}
goto J
l:a9=int32(*_u8(a,uint32(V)+uint32(_consts[255])))
C=u
X=V-1
Y=i&a9
M:Z=int32(*_u8(a,uint32(C)))
if Z&192!=128{goto N
}
aa=Z&63|Y<<6
ab=1
ac=X-ab
if ac!=0{C=C+ab
X=ac
Y=aa
goto M
}
j=aa
goto b
G:a7=int32(*_u8(a,uint32(u)))
a8=int32(*_u8(a,uint32(i&31)+uint32(_consts[256])))
if a7&a8!=0{goto l
}
j= -2147483648
goto b
N:j= -2147483648
goto b
O:an=int32(*_i8(a,uint32(b)+2))
if-65<an{goto P
}
ao=int32(*_i8(a,uint32(b)+3))
if-65<ao{goto Q
}
ap=int32(*_i8(a,uint32(b)+4))
if-65<ap{goto R
}
bd=int32(*_i8(a,uint32(b)+5))
if bd< -64{goto S
}
aq=b+5
T:F=aq
goto I
H:ad=int32(*_i8(a,uint32(D)+uint32(_consts[254])))
ae=(D-126)&255
if 226<=uint32(ae){goto U
}
if 196<=uint32(ae){goto n
}
z= -2147483648
h:if z==j{goto m
}
am=int32(*_i8(a,uint32(b)+1))
if am<= -65{goto O
}
w=b+1
k=am
goto c
n:af=1
bc=int32(*_u8(a,uint32(ad)+uint32(_consts[255])))
E=b+af
ag=v&bc
ah=ad-af
V:ai=int32(*_u8(a,uint32(E)))
if ai&192!=128{goto W
}
aj=ai&63|ag<<6
ak=1
al=ah-ak
if al!=0{E=E+ak
ag=aj
ah=al
goto V
}
z=aj
goto h
U:ba=int32(*_u8(a,uint32(b)+1))
bb=int32(*_u8(a,uint32(v&31)+uint32(_consts[256])))
if ba&bb!=0{goto n
}
z= -2147483648
goto h
W:z= -2147483648
goto h
P:w=b+2
k=an
goto c
Q:w=b+3
k=ao
goto c
R:w=b+4
k=ap
goto c
S:aq=b+6
goto T
K:ar=int32(*_i8(a,uint32(u)))
if-65<ar{l=u
n=ar
goto d
}
as=int32(*_i8(a,uint32(f)+2))
if-65<as{goto X
}
at=int32(*_i8(a,uint32(f)+3))
if-65<at{goto Y
}
au=int32(*_i8(a,uint32(f)+4))
if-65<au{goto Z
}
bf=int32(*_i8(a,uint32(f)+5))
if bf< -64{goto aa
}
av=f+5
ab:G=av
goto L
X:l=f+2
n=as
goto d
Y:l=f+3
n=at
goto d
Z:l=f+4
n=au
goto d
aa:av=f+6
goto ab
v:ax=0
*_i32(a,uint32(l2))=ax
return ax
w:az=int32(*_u8(a,uint32(l1)))
d=g
o=ay
ac:if az!=0{goto ad
}
ae:O=d+1
if base.I32_extend8_s(o)<0{goto af
}
P=O
ag:br=int32(*_u8(a,uint32(P)))
r=P
s=br
e:if s&255!=0{d=r
o=s
goto ac
}
a2=r
goto x
ad:aA=d+1
I=o&127
c=l1
x=az
ah:if 0<=base.I32_extend8_s(o){p=I
goto f
}
aB=int32(*_i8(a,uint32(I)+uint32(_consts[254])))
aC=(I-126)&255
if 226<=uint32(aC){goto ai
}
if 196<=uint32(aC){goto o
}
p= -2147483648
f:K=x&127
if base.I32_extend8_s(x)<0{goto aj
}
if K==p{Q=d-g
goto k
}
N=c+1
ak:bp=int32(*_u8(a,uint32(N)))
y=N
q=bp
g:if q&255!=0{c=y
x=q
goto ah
}
goto ae
o:bk=int32(*_u8(a,uint32(aB)+uint32(_consts[255])))
J=aA
aD=aB-1
aE=o&bk
al:aF=int32(*_u8(a,uint32(J)))
if aF&192!=128{goto am
}
aG=aF&63|aE<<6
aH=1
aI=aD-aH
if aI!=0{J=J+aH
aD=aI
aE=aG
goto al
}
p=aG
goto f
ai:bi=int32(*_u8(a,uint32(aA)))
bj=int32(*_u8(a,uint32(o&31)+uint32(_consts[256])))
if bi&bj!=0{goto o
}
p= -2147483648
goto f
am:p= -2147483648
goto f
an:aS=int32(*_i8(a,uint32(c)+1))
if-65<aS{goto ao
}
aT=int32(*_i8(a,uint32(c)+2))
if-65<aT{goto ap
}
aU=int32(*_i8(a,uint32(c)+3))
if-65<aU{goto aq
}
aV=int32(*_i8(a,uint32(c)+4))
if-65<aV{goto ar
}
bo=int32(*_i8(a,uint32(c)+5))
if bo< -64{goto as
}
aW=c+5
at:N=aW
goto ak
aj:aJ=int32(*_i8(a,uint32(K)+uint32(_consts[254])))
aK=(K-126)&255
if 226<=uint32(aK){goto au
}
if 196<=uint32(aK){goto p
}
A= -2147483648
i:if A!=p{goto an
}
Q=d-g
goto k
p:aL=1
bn=int32(*_u8(a,uint32(aJ)+uint32(_consts[255])))
L=c+aL
aM=x&bn
aN=aJ-aL
av:aO=int32(*_u8(a,uint32(L)))
if aO&192!=128{goto aw
}
aP=aO&63|aM<<6
aQ=1
aR=aN-aQ
if aR!=0{L=L+aQ
aM=aP
aN=aR
goto av
}
A=aP
goto i
au:bl=int32(*_u8(a,uint32(c)+1))
bm=int32(*_u8(a,uint32(x&31)+uint32(_consts[256])))
if bl&bm!=0{goto p
}
A= -2147483648
goto i
aw:A= -2147483648
goto i
ao:y=c+1
q=aS
goto g
ap:y=c+2
q=aT
goto g
aq:y=c+3
q=aU
goto g
ar:y=c+4
q=aV
goto g
as:aW=c+6
goto at
af:aX=int32(*_i8(a,uint32(O)))
if-65<aX{r=O
s=aX
goto e
}
aY=int32(*_i8(a,uint32(d)+2))
if-65<aY{goto ax
}
aZ=int32(*_i8(a,uint32(d)+3))
if-65<aZ{goto ay
}
a0=int32(*_i8(a,uint32(d)+4))
if-65<a0{goto az
}
bq=int32(*_i8(a,uint32(d)+5))
if bq< -64{goto aA
}
a1=d+5
aB:P=a1
goto ag
ax:r=d+2
s=aY
goto e
ay:r=d+3
s=aZ
goto e
az:r=d+4
s=a0
goto e
aA:a1=d+6
goto aB
y: *_i32(a,uint32(l2))=e
return g
z:t=e+2
goto a
A:t=e+3
goto a
B:t=e+4
goto a
C:a4=e+6
goto D
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
