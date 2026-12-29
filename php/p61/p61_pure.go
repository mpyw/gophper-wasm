//go:build !arm64 && !amd64

package p61
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p60"
"unsafe"
)
func Fn1651(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var f,br,d,bs,bt,aG,aH,bu,bv,bw,A,bx,e,by,c,bz int32
var aI,aJ,aK,aL,B,aM,aN,bA,C,bB,J,K,aO,L,aP,N int32
var aQ,l,b,bC,bD,bE,bF,bG,bH,bI,aR,aS,bJ,bK,bL,bM int32
var bN,aT,O,bO,bP,aU,n,i,bQ,P,Q,R,S,aV,bR,aW int32
var o,T,U,V,W,X,Y,aX,bS,aY,p,g,aZ,a0,q,bT int32
var Z,aa,ab,ac,ad,a1,bU,a2,r,ae,af,ag,ah,ai,aj,a3 int32
var bV,a4,s,a5,bW,bX,a6,ak,a7,bY,al,a8,a9,am,ba,bb int32
var bZ,b0,bc,an,bd,b1,ao,be,bf,ap,b2,b3,b4,b5,b6,b7 int32
var b8,b9,bg,D,aq,ca,ar,as,at,au,bh,cb,bi,t,E,bj int32
var bk,F,cc,av,aw,ax,ay,bl,cd,bm,u,G,bn,h,v,ce int32
var cf,cg,ch,ci,cj,bo,bp,ck,cl,cm,cn,co,cp,cq,cr,cs int32
var az,aA,aB,aC,aD,aE,aF,ct,cu,cv,w,H,j,I,k,cw int32
var x,y,cx,bq,cy,cz,cA,z int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=bD,bH,bJ,bL,bO,bW,bZ,b3,b6,b8,ce,cg,ci,ck,cm,cp
f=0
br=m.G0
d=br-16
m.G0=d
bs= *_i32(a,uint32(l0)+28)
if bs!=0{goto t
}
aG= *_i32(a,uint32(l0)+16)
aH= *_i32(a,uint32(aG-16))
if aH==0{goto u
}
A= *_i32(a,uint32(aH))
bx=m.G0
e=bx-48
m.G0=e
if A==0{w=l1
H=l2
j=f
I=e
k=d
goto n
}
by= *_i32(a,uint32(A)+4)
if by==18{w=l1
H=l2
j=f
I=e
k=d
goto n
}
c=Fn15070(m,50)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
if c==0{w=l1
H=l2
j=f
I=e
k=d
goto n
}
aI=f
aJ=A
aK=f
v:aL=aK+4
B=aI+1
aM= *_i32(a,uint32(aJ)+20)
if aM!=0{aI=B
aJ=aM
aK=aL
goto v
}
aN=0
if 1073741823<uint32(B){aA=l1
aB=l2
aC=aN
aD=f
aE=e
aF=d
goto o
}
bA= *(*int32)(unsafe.Add(a,_consts[0]))
C=m.T0[bA].(func(*base.Module,int32)int32)(m,aL)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
if C==0{aA=l1
aB=l2
aC=aN
aD=f
aE=e
aF=d
goto o
}
if B!=0{goto w
}
x:cr=Fn15072(m,c)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
az=cr
p:aA=l1
aB=l2
aC=az
aD=C
aE=e
aF=d
o:Fn15073(m,c)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
cu= *(*int32)(unsafe.Add(a,_consts[1]))
m.T0[cu].(func(*base.Module,int32))(m,aD)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
w=aA
H=aB
j=aC
I=aE
k=aF
n:m.G0=I+48
if j==0{goto y
}
x=Fn37997(m,j)
a=m.M
y=Fn11462(m,(x+28)&-8)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
*_i32(a,uint32(y)+16)=x
*_i64(a,uint32(y)+8)=0
*_i64(a,uint32(y))=94489280513
bq=y+20
if x!=0{goto z
}
A: *_i32(a,uint32(w))=y
cy=0
*_u8(a,uint32(x+bq))=uint8(cy)
*_i32(a,uint32(w)+8)=262
cz= *(*int32)(unsafe.Add(a,_consts[1]))
m.T0[cz].(func(*base.Module,int32))(m,j)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
z=k
f:m.G0=z+16
return
t:Fn11501(m)
a=m.M
bt=m.ExcPending
if bt==0{z=d
goto f
}
a:return
u:bu= *_i32(a,uint32(aG)+16)
bv= *_i32(a,uint32(bu)+4)
*_i32(a,uint32(d))=bv
Fn13876(m,0,9202913,d)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
z=d
goto f
B:az=0
goto p
w:J=C
K=A
aO=f
C: *_i32(a,uint32(J))=K
L=aO+1
aP= *_i32(a,uint32(K)+20)
if aP==0{goto D
}
if uint32(L)<uint32(B){J=J+4
K=aP
aO=L
goto C
}
D:N=L
q:aQ=1
l=N-aQ
b= *_i32(a,uint32(C+l<<2))
bC= *_i32(a,uint32(b)+4)
switch bC-aQ{case 0:goto E
case 1:goto F
case 2,3:goto G
default:goto B
case 6:goto H
case 7:goto I
case 8,12:goto J
}
K:goto x
b:if l!=0{N=l
goto q
}
goto K
F:ci=Fn15084(m,c,9332726)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
bo= *_i32(a,uint32(b)+36)
if bo==0{goto r
}
bp= *_i32(a,uint32(bo)+12)
if bp==0{goto r
}
ck=Fn15084(m,c,bp)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
cm=Fn15084(m,c,9362624)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
r:co= *_i32(a,uint32(b)+8)
cp=Fn15084(m,c,co)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
goto b
d: *_i32(a,uint32(e))=v
ce=Fn37958(m,e+16,30,9160673,e)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
cg=Fn15084(m,c,e+16)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
goto b
c:if h<=0{goto b
}
v=h
goto d
H:b3=Fn15084(m,c,9580808)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
b5= *_i32(a,uint32(b)+8)
b6=Fn15084(m,c,b5)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
b8=Fn15084(m,c,9558846)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
bg= *_i32(a,uint32(b)+28)
if bg!=0{goto L
}
M:bk= *_i32(a,uint32(b)+24)
if bk==0{goto b
}
F=bk
N:cc= *_i32(a,uint32(F)+4)
if cc==7{goto O
}
G=0
P:if G!=0{h=G
goto c
}
bn= *_i32(a,uint32(F)+24)
if bn!=0{F=bn
goto N
}
h=G
goto c
G:bZ=Fn15084(m,c,9551347)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
bc= *_i32(a,uint32(b)+28)
if bc!=0{goto Q
}
R:bf=b
S:ap= *_i32(a,uint32(bf)+24)
if ap==0{goto b
}
b2= *_i32(a,uint32(ap)+4)
if 2<=uint32(b2-3){bf=ap
goto S
}
v=1
goto d
I:bW=Fn15084(m,c,9551640)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
a6= *_i32(a,uint32(b)+28)
if a6!=0{goto T
}
U:a9= *_i32(a,uint32(b)+24)
if a9==0{goto b
}
am=a9
V:ba= *_i32(a,uint32(am)+4)
bb= *_i32(a,uint32(am)+24)
if bb==0{goto W
}
if ba!=8{am=bb
goto V
}
W:h=base.B2i32(ba==8)
goto c
E:bH=Fn15084(m,c,9440401)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
aR= *_i32(a,uint32(b)+36)
if aR!=0{goto X
}
Y:bN= *_i32(a,uint32(b)+8)
aT=bN
O=1
Z:bO=Fn15084(m,c,aT)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
aU= *_i32(a,uint32(b)+28)
if aU!=0{goto aa
}
ab:a0= *_i32(a,uint32(b)+24)
if a0==0{goto b
}
q=a0
ac:bT= *_i32(a,uint32(q)+4)
if bT!=1{goto g
}
Z=1
if O==0{v=Z
goto d
}
aa= *_i32(a,uint32(b)+8)
ab= *_i32(a,uint32(q)+8)
if aa==ab{goto ad
}
if aa==0{goto ae
}
if ab==0{goto af
}
ac=aa
ad=ab
ag:a1=int32(*_u8(a,uint32(ac)))
bU=int32(*_u8(a,uint32(ad)))
if a1!=bU{goto ah
}
a2=1
if a1!=0{ac=ac+a2
ad=ad+a2
goto ag
}
r=1
h:if r==0{goto g
}
ae= *_i32(a,uint32(q)+36)
af= *_i32(a,uint32(b)+36)
if ae==af{v=Z
goto d
}
if ae==0{goto g
}
if af==0{goto g
}
ag= *_i32(a,uint32(af)+12)
ah= *_i32(a,uint32(ae)+12)
if ag==ah{goto ai
}
if ag==0{goto aj
}
if ah==0{goto ak
}
ai=ag
aj=ah
al:a3=int32(*_u8(a,uint32(ai)))
bV=int32(*_u8(a,uint32(aj)))
if a3!=bV{goto am
}
a4=1
if a3!=0{ai=ai+a4
aj=aj+a4
goto al
}
s=1
i:if s!=0{v=Z
goto d
}
g:a5= *_i32(a,uint32(q)+24)
if a5!=0{q=a5
goto ac
}
goto b
J:if l!=0{N=l
goto q
}
bD=Fn15084(m,c,9440401)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
bF=Fn15072(m,c)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
az=bF
goto p
X:aS= *_i32(a,uint32(aR)+12)
if aS==0{goto an
}
bJ=Fn15084(m,c,aS)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
bL=Fn15084(m,c,9362624)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
goto Y
an:aT=9511338
O=0
goto Z
ao:h=g+1
goto c
aa:n=aU
i=0
ap:bQ= *_i32(a,uint32(n)+4)
if bQ!=1{g=i
goto e
}
if O==0{goto s
}
P= *_i32(a,uint32(b)+8)
Q= *_i32(a,uint32(n)+8)
if P==Q{goto aq
}
if P==0{goto ar
}
if Q==0{goto as
}
R=P
S=Q
at:aV=int32(*_u8(a,uint32(R)))
bR=int32(*_u8(a,uint32(S)))
if aV!=bR{goto au
}
aW=1
if aV!=0{R=R+aW
S=S+aW
goto at
}
o=1
j:if o==0{g=i
goto e
}
T= *_i32(a,uint32(n)+36)
U= *_i32(a,uint32(b)+36)
if T==U{goto s
}
if T==0{g=i
goto e
}
if U==0{g=i
goto e
}
V= *_i32(a,uint32(U)+12)
W= *_i32(a,uint32(T)+12)
if V==W{goto av
}
if V==0{goto aw
}
if W==0{goto ax
}
X=V
Y=W
ay:aX=int32(*_u8(a,uint32(X)))
bS=int32(*_u8(a,uint32(Y)))
if aX!=bS{goto az
}
aY=1
if aX!=0{X=X+aY
Y=Y+aY
goto ay
}
p=1
k:if p==0{g=i
goto e
}
s:g=i+1
e:aZ= *_i32(a,uint32(n)+28)
if aZ!=0{n=aZ
i=g
goto ap
}
if g!=0{goto ao
}
goto ab
aq:o=1
goto j
ar:o=0
goto j
as:o=0
goto j
au:o=0
goto j
av:p=1
goto k
aw:p=0
goto k
ax:p=0
goto k
az:p=0
goto k
ad:r=1
goto h
ae:r=0
goto h
af:r=0
goto h
ah:r=0
goto h
ai:s=1
goto i
aj:s=0
goto i
ak:s=0
goto i
am:s=0
goto i
aA:h=al+1
goto c
T:ak=a6
a7=0
aB:bY= *_i32(a,uint32(ak)+4)
al=a7+base.B2i32(bY==8)
a8= *_i32(a,uint32(ak)+28)
if a8!=0{ak=a8
a7=al
goto aB
}
if al!=0{goto aA
}
goto U
aC:h=ao+1
goto c
Q:an=bc
bd=0
aD:b1= *_i32(a,uint32(an)+4)
ao=bd+base.B2i32(uint32(b1-3)<2)
be= *_i32(a,uint32(an)+28)
if be!=0{an=be
bd=ao
goto aD
}
if ao!=0{goto aC
}
goto R
aE:h=E+1
goto c
L:D=bg
aq=0
aF:ca= *_i32(a,uint32(D)+4)
if ca==7{goto aG
}
E=aq
aH:bj= *_i32(a,uint32(D)+28)
if bj!=0{D=bj
aq=E
goto aF
}
if E!=0{goto aE
}
goto M
aG:ar= *_i32(a,uint32(b)+8)
as= *_i32(a,uint32(D)+8)
if ar==as{goto aI
}
if ar==0{goto aJ
}
if as==0{goto aK
}
at=ar
au=as
aL:bh=int32(*_u8(a,uint32(at)))
cb=int32(*_u8(a,uint32(au)))
if bh!=cb{goto aM
}
bi=1
if bh!=0{at=at+bi
au=au+bi
goto aL
}
t=1
l:E=aq+base.B2i32(t!=0)
goto aH
aI:t=1
goto l
aJ:t=0
goto l
aK:t=0
goto l
aM:t=0
goto l
O:av= *_i32(a,uint32(b)+8)
aw= *_i32(a,uint32(F)+8)
if av==aw{goto aN
}
if av==0{goto aO
}
if aw==0{goto aP
}
ax=av
ay=aw
aQ:bl=int32(*_u8(a,uint32(ax)))
cd=int32(*_u8(a,uint32(ay)))
if bl!=cd{goto aR
}
bm=1
if bl!=0{ax=ax+bm
ay=ay+bm
goto aQ
}
u=1
m:G=base.B2i32(u!=0)
goto P
aN:u=1
goto m
aO:u=0
goto m
aP:u=0
goto m
aR:u=0
goto m
y:if H==0{z=k
goto f
}
Fn1428(m,11,1)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
z=k
goto f
z:base.MemoryCopy(m,bq,j,x)
goto A
}
func Fn2301(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32,l12 int32,l13 int32,l14 int32)int32{a:=m.M
var aa,ab,ac,d,n,ad,ae,af,i,D,j,t,e,f,ag,ah int32
var E,ai,aj,ak,al,am,F,an,ao,G,H,ap,aq,ar,I,as int32
var o,at,u,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE,J,K int32
var v,L,b,w,k,x,N,y,h,aF,z,aG,aH,aI,aJ,aK int32
var aL,aM,aN,aO,aP,O,aQ,aR,aS,P,Q,aT,aU,R,aV,p int32
var S,aW,aX,T,aY,q,U,aZ,a0,a1,a2,a3,a4,a5,a6,a7 int32
var a8,a9,ba,bb,bc,bd,be,V,bf,bg,A,W,r,bh,bi,bj int32
var X,g,s,B,C,bk,Y,l,Z,bl,c int32
aa=m.G0
ab=m.G4
if aa-ab<65536{goto o
}
ac=m.G0
d=ac-192
m.G0=d
n=0
*_i32(a,uint32(d)+188)=n
*_i32(a,uint32(d)+184)=n
ad= *_i32(a,uint32(l0)+40)
base.MemoryFill(m,d+8,n,int32(176))
ae=Fn2278(m,l0,n)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae== -1{c= -1
goto b
}
if l13!=0{goto p
}
i=d+184
q:if l2==0{goto g
}
D=ad&16780304
if l14!=0{goto r
}
j=d+188
s:t=l2-1
e=0
t:f=l1+e*432
ag=int32(*_u8(a,uint32(f)+6))
switch ag-5{case 0,8,12,13,14,15,36,41,56:goto u
default:case 40:goto v
}
i:ai=int32(*_u16(a,uint32(f)))
if l5&ai!=l5{g=e
goto c
}
v:aj=Fn2302(m,l0,f,d+8,l3,l4,0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj== -1{goto w
}
am= *_i32(a,uint32(f)+20)
*_i32(a,uint32(l0)+52)=am
F=Fn2303(m,l0,f,l3,d+8,l4,0,l5,l6,l7,l8,l9,l10,l11,l12,i,j)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
switch F+1{case 0:c=F
goto b
case 1:goto x
default:}
ao=int32(*_u8(a,uint32(f)+6))
if ao==41{goto y
}
z:H=Fn2304(m,l0,f)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
switch H+1{case 0:c=H
goto b
case 1:g=e
goto c
default:}
A:ar= *_i32(a,uint32(l12))
I=Fn2305(m,l0,f,ar)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if I!=0{goto B
}
at=int32(*_u8(a,uint32(f)+160))
if at==0{goto j
}
*_i32(a,uint32(j))=1
if D!=0{goto j
}
u=1
*_i32(a,uint32(i))=u
*_i32(a,uint32(l11))=u
*_i32(a,uint32(l10))=u
au= *_i32(a,uint32(l12))
if au==0{goto C
}
D:ax=Fn2306(m,l0,f)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if ax== -1{c= -1
goto b
}
j:az= *_i32(a,uint32(d)+164)
aA= *_i32(a,uint32(l0)+12)
aB=Fn2307(m,l0,f,az,l4,aA)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if aB!=1{g=e
goto c
}
aD=Fn2278(m,l0,1)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD== -1{c= -1
goto b
}
J=e+1
if uint32(l2)<=uint32(J){goto E
}
K=e
v=J
L=1
F:w=l1+v*432
x=v
y=K
b=w
k=x
N=y
G:h=int32(*_u8(a,uint32(b+2)))
if h==0{r=N
goto e
}
aF= *_i32(a,uint32(b+20))
*_i32(a,uint32(l0)+52)=aF
if uint32(L)<uint32(h){goto H
}
aG=Fn2302(m,l0,b,d+8,l3,l4,h)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if aG== -1{goto I
}
aJ=int32(*_u8(a,uint32(b)))
if aJ&2!=0{goto J
}
K:aN=int32(*_u8(a,uint32(b+10)))
if aN&254==2{goto L
}
M:O=Fn2303(m,l0,b,l3,d+8,l4,h,l5,l6,l7,l8,l9,l10,l11,l12,i,j)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
switch O+1{case 0:c=O
goto b
case 1:goto N
default:}
aS=int32(*_u8(a,uint32(b+6)))
if aS==41{goto O
}
P:Q=Fn2304(m,l0,b)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
switch Q+1{case 0:c=Q
goto b
case 1:goto Q
default:}
R:R=h<<4
aV= *_i32(a,uint32(l0)+12)
p=R+aV
*_i32(a,uint32(p)+8)=1
S=int32(*_u8(a,uint32(b+6)))
if S==47{goto S
}
aW= *_i32(a,uint32(p)+4)
if aW==0{goto T
}
if S==3{goto f
}
k:aX= *_i32(a,uint32(l12))
T=Fn2305(m,l0,b,aX)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if T!=0{goto U
}
U=b+160
aZ=int32(*_u8(a,uint32(U)))
if aZ!=0{goto V
}
W:if D!=0{goto l
}
a0=int32(*_u8(a,uint32(U)))
if a0==0{goto l
}
*_i32(a,uint32(i))=1
a1= *_i32(a,uint32(l10))
if a1!=0{goto m
}
*_i32(a,uint32(l10))=1
a2= *_i32(a,uint32(l12))
if a2!=0{goto m
}
a3=Fn2274(m,l0)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if a3== -1{c= -1
goto b
}
m:a5= *_i32(a,uint32(l11))
if a5==0{goto n
}
a6=int32(*_u8(a,uint32(b)))
if a6&16!=0{goto n
}
a7=Fn2271(m,l0,9718121,0)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if a7== -1{c= -1
goto b
}
n:a9=Fn2306(m,l0,b)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if a9== -1{c= -1
goto b
}
*_i32(a,uint32(l11))=1
l:bb= *_i32(a,uint32(d)+164)
bc= *_i32(a,uint32(l0)+12)
bd=Fn2307(m,l0,b,bb,l4,bc+R)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
V=h-base.B2i32(bd<=0)+1
bf=Fn2278(m,l0,V)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if bf!= -1{A=V
goto h
}
c= -1
b:m.G0=d+192
return c
o:base.Wasm_trap_unreachable()
for{}
a:return 0
p:i=l13
goto q
g:bl= *_i32(a,uint32(i))
c=bl
goto b
r:j=l14
goto s
d:Z=l+1
if uint32(Z)<uint32(l2){e=Z
goto t
}
goto g
c:if uint32(t)<uint32(g){goto X
}
s=t
Y:if uint32(t)<=uint32(g){goto Z
}
B=g
C=l1+434+g*432
aa:bk=int32(*_u8(a,uint32(C)))
if bk==0{l=B
goto d
}
Y=B+1
if s!=Y{B=Y
C=C+432
goto aa
}
l=s
goto d
u:ah= *_i32(a,uint32(f)+28)
E=ah&96
if l6!=0{goto ab
}
if E==32{g=e
goto c
}
goto i
ab:if E!=64{goto i
}
g=e
goto c
w:al= *_i32(a,uint32(l3)+172)
if al!= -1{g=e
goto c
}
l=e
goto d
x:aq=int32(*_u8(a,uint32(f)+4))
if aq!=33{g=e
goto c
}
goto A
y:G=1
*_i32(a,uint32(j))=G
*_i32(a,uint32(i))=G
goto z
B:o=1
*_i32(a,uint32(j))=o
*_i32(a,uint32(l11))=o
*_i32(a,uint32(l10))=o
*_i32(a,uint32(i))=o
*_i32(a,uint32(l12))=0
c=I
goto b
C:av=Fn2274(m,l0)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if av== -1{c= -1
goto b
}
goto D
e:bh= *_i32(a,uint32(l10))
if bh!=0{goto ac
}
ad:bi= *_i32(a,uint32(j))
if bi!=0{goto ae
}
af:l=r
goto d
E:r=e
goto e
ag:r=k
goto e
h:W=k+1
if uint32(W)<uint32(l2){K=k
v=W
L=A
goto F
}
goto ag
f:A=h
goto h
ah:r=z-1
goto e
H:z=k+1
if uint32(l2)<=uint32(z){goto ah
}
w=b+432
x=z
y=k
b=w
k=x
N=y
goto G
I:aI= *_i32(a,uint32(l3)+172)
if aI!= -1{g=k
goto c
}
A=h
goto h
J:aK= *_i32(a,uint32(l0)+28)
aL= *_i32(a,uint32(l0)+12)
aM= *_i32(a,uint32(aL+h<<4-16))
*_i32(a,uint32(l0)+28)=aK+aM
goto K
L:aO= *_i32(a,uint32(l0)+12)
aP= *_i32(a,uint32(aO+h<<4)+8)
if aP==1{goto f
}
goto M
N:aR=int32(*_u8(a,uint32(b+4)))
if aR==33{goto R
}
goto f
O:P=1
*_i32(a,uint32(j))=P
*_i32(a,uint32(i))=P
goto P
Q:aU= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(aU+h<<4)+8)=0
goto f
S: *_i32(a,uint32(p)+4)=0
goto k
T: *_i32(a,uint32(p)+4)=1
goto k
U:q=1
*_i32(a,uint32(j))=q
*_i32(a,uint32(l11))=q
*_i32(a,uint32(l10))=q
*_i32(a,uint32(i))=q
*_i32(a,uint32(l12))=0
c=T
goto b
V: *_i32(a,uint32(j))=1
goto W
ac: *_i32(a,uint32(l12))=0
goto ad
ae:bj=int32(*_u8(a,uint32(l0)+40))
if bj&32==0{goto g
}
X=0
*_i32(a,uint32(l10))=X
*_i32(a,uint32(l12))=X
goto af
X:s=g
goto Y
Z:l=s
goto d
}
func Fn2303(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32,l12 int32,l13 int32,l14 int32,l15 int32)int32{a:=m.M
var eq,d,f,cf,er,es,cg,et,eu,b,ev,ew,ch,aW,e,ex int32
var ey,ez,eA,eB,eC,eD,eE,eF,eG,eH,ci,n,cj,o,l,aX int32
var bp,eI,aD,ck,cl,cm,cn,co,cp,cq,cr,cs,ct,cu,cv,cw int32
var cx,eJ,eK,eL,eM,eN,eO,eP,eQ,eR,eS,aY,bq,eT,av,br int32
var eU,eV,aZ,cy,cz,eW,eX,a0,cA,cB,eY,eZ,a1,e0,e1,a2 int32
var bs,cC,cD,e2,e3,bt,e4,e5,a3,cE,e6,e7,bu,e8,e9,a4 int32
var cF,cG,cH,cI,fa,fb,a5,cJ,fc,fd,a6,fe,ff,a7,fg,fh int32
var a8,fi,fj,fk,fl,q,fm,fn,fo,fp,fq,fr,fs,ft,fu,fv int32
var fw,fx,fy,aE,fz,cK,fA,fB,fC,fD,fE,fF,aw,fG,cL,fH int32
var fI,fJ,j,ax,cM,cN,cO,cP,cQ,fK,a9,fL,cR,aF,fM,ba int32
var fN,fO,R,fP,fQ,cS,cT,bb,fR,fS,bc,cU,fT,cV,fU,ay int32
var fV,fW,fX,fY,fZ,f0,f1,f2,f3,f4,f5,f6,Q,f7,f8,cW int32
var f9,ga,gb,cX,gc,gd,ge,gf,cY,gg,bv,cZ,c0,bw,c1,bd int32
var az,gh,aA,be,gi,gj,c2,c3,bf,bx,by,bz,gk,c4,bA,bB int32
var gl,bC,bD,bE,bF,gm,gn,gp,gq,gr,gs,gt,c5,gu,gv,bG int32
var gw,c6,gx,gy,gz,gA,gB,gC,gD,gE,gF,c7,p,bH,gG,bg int32
var gH,gI,gJ,gK,gL,gM,gN,gO,gP,gQ,gR,gS,S,gT,C,gU int32
var gV,gW,gX,gY,gZ,g0,g1,g2,g3,g4,T,g5,g6,g7,aG,g8 int32
var D,g9,ha,hb,hc,hd,he,hf,hg,hh,hi,hj,U,hk,hl,hm int32
var hn,ho,hp,hq,hr,bI,bJ,c8,hs,bK,bL,c9,ht,V,hu,hv int32
var aH,bM,hw,hx,hy,hz,hA,bN,hB,da,aI,hC,hD,bh,db,bO int32
var dc,hE,hF,hG,hH,bP,dd,hI,hJ,aB,hK,aJ,de,aC,df,dg int32
var bi,hL,dh,bQ,di,dj,bR,dk,E,dl,F,hM,dm,hN,dn,hO int32
var do,hP,dp,hQ,dq,hR,dr,hS,ds,hT,bS,dt,du,bT,hU,dv int32
var bU,hV,hW,hX,hY,hZ,h0,h1,h2,h3,h4,h5,h6,h7,W,h8 int32
var G,h9,ia,ib,ic,id,ie,ig,ih,ii,ij,ik,X,il,im,in int32
var aK,bV,bW,io,H,ip,iq,ir,is,it,iu,iv,iw,ix,iy,iz int32
var Y,iA,iB,iC,iD,iE,iF,iG,iH,bX,bY,dw,iI,bZ,b0,dx int32
var iJ,Z,iK,iL,aL,b1,iM,iN,iO,iP,iQ,b2,iR,iS,iT,iU int32
var iV,iW,iX,iY,iZ,i0,i1,i2,aa,i3,I,i4,i5,i6,i7,i8 int32
var i9,ja,jb,jc,jd,je,ab,jf,jg,jh,aM,ji,J,jj,jk,jl int32
var jm,jn,jo,jp,jq,jr,js,jt,ac,ju,jv,jw,jx,jy,jz,jA int32
var jB,b3,b4,dy,jC,b5,b6,dz,jD,ad,jE,jF,aN,b7,jG,jH int32
var jI,jJ,jK,b8,jL,jM,jN,jO,dA,jP,K,jQ,jR,jS,jT,jU int32
var jV,jW,jX,jY,jZ,j0,ae,j1,j2,j3,j4,j5,j6,j7,j8,b9 int32
var ca,dB,j9,cb,cc,dC,ka,af,kb,kc,aO,cd,kd,ce,dD,ke int32
var kf,kg,kh,ki,kj,kk,kl,km,kn,ko,kp,kq,kr,ks,kt,ku int32
var kv,ag,kw,L,kx,ky,kz,kA,kB,kC,kD,kE,kF,kG,kH,ah int32
var kI,kJ,kK,aP,dE,kL,c int32
var dF,w,x,dG,dH,dI,dJ,dK,ai,dL,dM,dN,dO,dP,dQ,dR int64
var kM,kN,dS,k,r,dT,dU,dV,dW,dX,dY,dZ,d0,d1,d2,d3 int64
var d4,kO,aj,d5,d6,d7,d8,d9,ea,eb,kP,kQ,kR,s,y,g int64
var ak,kS,kT,al,N,kU,kV,am,kW,t,z,an,ec,ed,ee,ef int64
var eg,eh,ei,h,ao,kX,kY,ap,O,kZ,k0,aq,k1,u,A,i int64
var ar,k2,k3,as,P,k4,k5,at,k6,B,aQ,aR,aS,aT,au,ej int64
var ek,el,em,en,eo,ep,aU,aV,v int64
var k7,k8,k9,la,bj,lb,lc,ld,le,bk,lf,lg,lh,li,bl float32
var lj,lk,ll,lm,bm,ln,lo,lp,lq,bn,lr,ls,lt,lu,bo float64
_,_,_,_,_,_,_,_=eD,eN,eR,fq,fu,fB,fE,fY
eq=m.G0
d=eq-400
m.G0=d
f= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(d)+396)=f
cf=int32(*_u16(a,uint32(l9)))
er=int32(*_u16(a,uint32(l0)+208))
if uint32(er)<=uint32(cf){goto aK
}
cg=int32(*_u16(a,uint32(l10)))
et=int32(*_u16(a,uint32(l0)+210))
if uint32(et)<=uint32(cg){goto aL
}
b=l0+80
ev=int32(*_u8(a,uint32(l1)+6))
ew=int32(*_u16(a,uint32(l1)))
ch=1
aW= *_i32(a,uint32(l3)+152)
e= *_i32(a,uint32(l3)+156)
Fn2308(m,l0,b,ev,ew&ch,aW,l4+f,e,l1)
a=m.M
ex=int32(*_u8(a,uint32(l0)+40))
if ex&ch!=0{goto aM
}
aN:eH=int32(*_u8(a,uint32(l1)))
if eH&1==0{j=f
goto R
}
ci=int32(*_i8(a,uint32(l1)+8))
n=ci&32
cj= *_i32(a,uint32(l1)+16)
dF=base.I64_extend_i32_s(cj)
if 0<=ci{r=dF
goto S
}
o=0
w=dF+base.I64_extend_i32_u(f)
if w<0{c=o
goto a
}
x=base.I64_extend_i32_u(e)
if uint64(x)<uint64(w){c=o
goto a
}
l=f+aW+cj
aX=int32(*_u8(a,uint32(l1)+7))
if l8==0{aD=aX
goto T
}
bp=aX-7
if 53<uint32(bp&255){aD=aX
goto T
}
if base.I32_wrap_i64(int64(base.Ui64(int64(15199858582094655))>>(uint(base.I64_extend_i32_u(bp))%64)))&1==0{aD=aX
goto T
}
eI=int32(*_u8(a,uint32(bp&255)+uint32(_consts[2])))
aD=eI
T:switch aD-1{case 0:goto aO
case 1:goto aP
default:case 3:goto aQ
case 6:goto aR
case 7,38:goto aS
case 9:goto aT
case 10,39:goto aU
case 22:goto aV
case 24:goto aW
case 25:goto aX
case 60:goto aY
}
eL=int32(*_u8(a,uint32(l0)+40))
if eL&1==0{c=o
goto a
}
*_i32(a,uint32(d)+128)=aD
eM= *(*int32)(unsafe.Add(a,_consts[3]))
eN=Fn37939(m,eM,9769760,d+128)
a=m.M
eO=m.ExcPending
if eO!=0{goto b
}
c=o
a:m.G0=d+400
return c
aK: *_i32(a,uint32(d)+208)=cf
Fn2270(m,l0,0,9075330,d+208)
a=m.M
es=m.ExcPending
if es==0{c= -1
goto a
}
b:return 0
aL: *_i32(a,uint32(d)+192)=cg
Fn2270(m,l0,0,9075360,d+192)
a=m.M
eu=m.ExcPending
if eu!=0{goto b
}
c= -1
goto a
aM:ey=int32(*_u8(a,uint32(l1)+6))
ez=int32(*_u16(a,uint32(l1)))
eA=int32(*_u16(a,uint32(l9)))
eB=int32(*_u16(a,uint32(l10)))
*_i32(a,uint32(d+184))=eB
*_i32(a,uint32(d+180))=eA
*_i32(a,uint32(d+176))=e
*_i32(a,uint32(d)+172)=l4
*_i32(a,uint32(d)+168)=f
*_i32(a,uint32(d)+164)=ez
*_i32(a,uint32(d)+160)=ey
eC= *(*int32)(unsafe.Add(a,_consts[3]))
eD=Fn37939(m,eC,9823425,d+160)
a=m.M
eE=m.ExcPending
if eE!=0{goto b
}
Fn2309(m,f,b)
a=m.M
eF=m.ExcPending
if eF!=0{goto b
}
Fn2294(m,l1)
a=m.M
eG=m.ExcPending
if eG!=0{goto b
}
goto aN
R:ax=int32(*_u8(a,uint32(l1)+6))
switch ax-1{case 0:goto aZ
case 1,6,9:goto a0
default:case 3,5,7,8,10,11,13,14,15,20,21,22,32,33,34:goto a1
case 4,12,19,60:goto a2
case 16:goto a3
case 35,36,37:goto a4
case 40:goto a5
case 44:goto a6
case 45:goto a7
case 48,49,50:goto a8
}
f:p=1
if l8==0{bg=ax
goto U
}
bH=ax-7
if 53<uint32(bH&255){bg=ax
goto U
}
if base.I32_wrap_i64(int64(base.Ui64(int64(15199858582094655))>>(uint(base.I64_extend_i32_u(bH))%64)))&1==0{bg=ax
goto U
}
gG=int32(*_u8(a,uint32(bH&255)+uint32(_consts[2])))
bg=gG
U:switch bg-1{case 0:goto a9
case 1,54,57:goto ba
case 2,16,19,44,45,46,47,48,49,50:c=p
goto a
case 3,5,13:goto bb
case 4,17,18,60:goto bc
case 6,56,59:goto bd
case 7,8,14:goto be
case 9,55,58:goto bf
case 10,11,15:goto bg
case 12:goto bh
case 20,21,22:goto bi
case 23,26,29,41,51:goto bj
case 24,27,30,42:goto bk
case 25,28,31,43:goto bl
case 32:goto bm
case 33:goto bn
case 34:goto bo
case 35:goto bp
case 36:goto bq
case 37:goto br
default:}
*_i32(a,uint32(d))=ax
Fn2272(m,l0,9551516,d)
a=m.M
kj=m.ExcPending
if kj!=0{goto b
}
c=0
goto a
S:aY=int32(*_u8(a,uint32(l1)+7))
if l8==0{av=aY
goto V
}
bq=aY-7
if 53<uint32(bq&255){av=aY
goto V
}
if base.I32_wrap_i64(int64(base.Ui64(int64(15199858582094655))>>(uint(base.I64_extend_i32_u(bq))%64)))&1==0{av=aY
goto V
}
eT=int32(*_u8(a,uint32(bq&255)+uint32(_consts[2])))
av=eT
V:switch av-1{case 0:goto bs
case 1:goto bt
default:case 3:goto bu
case 6:goto bv
case 7,38:goto bw
case 9:goto bx
case 10,39:goto by
case 22:goto bz
case 24:goto bA
case 25:goto bB
case 60:goto bC
}
fo=int32(*_u8(a,uint32(l0)+40))
if fo&1==0{goto bD
}
*_i32(a,uint32(d)+96)=av
fp= *(*int32)(unsafe.Add(a,_consts[3]))
fq=Fn37939(m,fp,9769901,d+96)
a=m.M
fr=m.ExcPending
if fr!=0{goto b
}
c=0
goto a
c:eP=int32(*_u8(a,uint32(l0)+40))
if eP&1==0{r=k
goto S
}
*_i64(a,uint32(d)+144)=k
eQ= *(*int32)(unsafe.Add(a,_consts[3]))
eR=Fn37939(m,eQ,9764064,d+144)
a=m.M
eS=m.ExcPending
if eS!=0{goto b
}
r=k
goto S
bE:dS=255
k=base.I64_extend_i32_u(ck)&dS|base.I64_extend_i32_u(cl)&dS<<8
goto c
aY:if uint32(e)<uint32(f){c=o
goto a
}
eJ=int32(*_u8(a,uint32(l1)+5))
if uint32(e-f)<uint32(eJ){c=o
goto a
}
kN=Fn37978(m,b,0,8)
a=m.M
eK=m.ExcPending
if eK!=0{goto b
}
k=kN
goto c
aW:if uint64(x-w)<8{c=o
goto a
}
kM= *_i64(a,uint32(l))
k=kM
goto c
aX:if uint64(x-w)<8{c=o
goto a
}
ai= *_i64(a,uint32(l))
dL=56
dM=65280
dN=40
dO=16711680
dP=24
dQ=4278190080
dR=8
k=ai<<(uint(dL)%64)|ai&dM<<(uint(dN)%64)|(ai&dO<<(uint(dP)%64)|ai&dQ<<(uint(dR)%64))|(int64(uint64(ai)>>(uint(dR)%64))&dQ|int64(uint64(ai)>>(uint(dP)%64))&dO|(int64(uint64(ai)>>(uint(dN)%64))&dM|int64(uint64(ai)>>(uint(dL)%64))))
goto c
aV:if uint64(x-w)<4{c=o
goto a
}
cu=int32(*_u8(a,uint32(l)+3))
cv=int32(*_u8(a,uint32(l)+2))
cw=int32(*_u8(a,uint32(l)))
cx=int32(*_u8(a,uint32(l)+1))
if n!=0{k=base.I64_extend_i32_s(cv|(cw<<16|cx<<24|cu<<8))
goto c
}
k=base.I64_extend_i32_u(cv)|(base.I64_extend_i32_u(cw)<<16|base.I64_extend_i32_u(cx)<<24|base.I64_extend_i32_u(cu)<<8)
goto c
aU:if uint64(x-w)<4{c=o
goto a
}
ct= *_i32(a,uint32(l))
if n!=0{k=base.I64_extend_i32_s(ct)
goto c
}
k=base.I64_extend_i32_u(ct)
goto c
aS:if uint64(x-w)<4{c=o
goto a
}
cp=int32(*_u8(a,uint32(l)+2))
cq=int32(*_u8(a,uint32(l)+3))
cr=int32(*_u8(a,uint32(l)+1))
cs=int32(*_u8(a,uint32(l)))
if n!=0{k=base.I64_extend_i32_s(cq|(cr<<16|cs<<24|cp<<8))
goto c
}
k=base.I64_extend_i32_u(cq)|(base.I64_extend_i32_u(cr)<<16|base.I64_extend_i32_u(cs)<<24|base.I64_extend_i32_u(cp)<<8)
goto c
aQ:if uint64(x-w)<4{c=o
goto a
}
co= *_i32(a,uint32(l))
if n!=0{goto bF
}
dK=base.I64_extend_i32_u(co)
bG:k=dK
goto c
aT:if uint64(x-w)<2{c=o
goto a
}
cm=int32(*_u8(a,uint32(l)))
cn=int32(*_u8(a,uint32(l)+1))
if n!=0{k=base.I64_extend16_s(base.I64_extend_i32_u(cm|cn<<8))
goto c
}
dJ=255
k=base.I64_extend_i32_u(cm)&dJ|base.I64_extend_i32_u(cn)&dJ<<8
goto c
aR:if uint64(x-w)<2{c=o
goto a
}
ck=int32(*_u8(a,uint32(l)+1))
cl=int32(*_u8(a,uint32(l)))
if n==0{goto bE
}
k=base.I64_extend16_s(base.I64_extend_i32_u(ck&255|cl<<8))
goto c
aP:if uint64(x-w)<2{c=o
goto a
}
dH=int64(*_u16(a,uint32(l)))
if n!=0{goto bH
}
dI=dH
bI:k=dI
goto c
aO:if uint64(x)<=uint64(w){c=o
goto a
}
dG=int64(*_i8(a,uint32(l)))
if n!=0{k=dG
goto c
}
k=dG&255
goto c
bH:dI=base.I64_extend16_s(dH)
goto bI
bF:dK=base.I64_extend_i32_s(co)
goto bG
W:fG=int32(*_u8(a,uint32(l1)+6))
cL=0
Fn2308(m,l0,b,fG,cL,aW,aw,e,l1)
a=m.M
*_i32(a,uint32(l0)+28)=aw
fH=int32(*_u8(a,uint32(l0)+40))
if fH&1==cL{j=aw
goto R
}
Fn2309(m,aw,b)
a=m.M
fI=m.ExcPending
if fI!=0{goto b
}
Fn2294(m,l1)
a=m.M
fJ=m.ExcPending
if fJ!=0{goto b
}
j=aw
goto R
bJ:if l5==0{goto bK
}
fw= *_i32(a,uint32(d)+396)
fx= *_i32(a,uint32(l0)+12)
fy= *_i32(a,uint32(fx+l5<<4-16))
aE=fw+fy
*_i32(a,uint32(d)+396)=aE
fz= *_i32(a,uint32(l0)+40)
cK=fz&1
if aE==0{goto bL
}
if cK==0{aw=aE
goto W
}
*_i32(a,uint32(d)+112)=aE
fD= *(*int32)(unsafe.Add(a,_consts[3]))
fE=Fn37939(m,fD,9724145,d+112)
a=m.M
fF=m.ExcPending
if fF!=0{goto b
}
aw=aE
goto W
d:fm=int32(*_u8(a,uint32(l1)))
if fm&4!=0{goto bJ
}
fn= *_i32(a,uint32(d)+396)
aw=fn
goto W
bC:a8=0
if uint32(e)<uint32(f){c=a8
goto a
}
fi=int32(*_u8(a,uint32(l1)+5))
if uint32(e-f)<uint32(fi){c=a8
goto a
}
kP=Fn37978(m,b,0,8)
a=m.M
fj=m.ExcPending
if fj!=0{goto b
}
fk=Fn2311(m,l0,l1,d+396,kP,r)
a=m.M
fl=m.ExcPending
if fl!=0{goto b
}
if fk!=0{c=a8
goto a
}
q=a8
goto d
bB:a7=0
if uint32(e)<uint32(f){c=a7
goto a
}
if uint32(e-f)<8{c=a7
goto a
}
aj= *_i64(a,uint32(l0)+80)
d5=56
d6=65280
d7=40
d8=16711680
d9=24
ea=4278190080
eb=8
fg=Fn2311(m,l0,l1,d+396,aj<<(uint(d5)%64)|aj&d6<<(uint(d7)%64)|(aj&d8<<(uint(d9)%64)|aj&ea<<(uint(eb)%64))|(int64(uint64(aj)>>(uint(eb)%64))&ea|int64(uint64(aj)>>(uint(d9)%64))&d8|(int64(uint64(aj)>>(uint(d7)%64))&d6|int64(uint64(aj)>>(uint(d5)%64)))),r)
a=m.M
fh=m.ExcPending
if fh!=0{goto b
}
if fg==0{q=a7
goto d
}
c=a7
goto a
bA:a6=0
if uint32(e)<uint32(f){c=a6
goto a
}
if uint32(e-f)<8{c=a6
goto a
}
kO= *_i64(a,uint32(l0)+80)
fe=Fn2311(m,l0,l1,d+396,kO,r)
a=m.M
ff=m.ExcPending
if ff!=0{goto b
}
if fe==0{q=a6
goto d
}
c=a6
goto a
bu:a5=0
if uint32(e)<uint32(f){c=a5
goto a
}
if uint32(e-f)<4{c=a5
goto a
}
cJ= *_i32(a,uint32(l0)+80)
if n!=0{goto bM
}
d4=base.I64_extend_i32_u(cJ)
bN:fc=Fn2311(m,l0,l1,d+396,d4,r)
a=m.M
fd=m.ExcPending
if fd!=0{goto b
}
if fc==0{q=a5
goto d
}
c=a5
goto a
bz:a4=0
if uint32(e)<uint32(f){c=a4
goto a
}
if uint32(e-f)<4{c=a4
goto a
}
cF=int32(*_u8(a,uint32(l0)+82))
cG=int32(*_u8(a,uint32(l0)+83))
cH=int32(*_u8(a,uint32(l0)+80))
cI=int32(*_u8(a,uint32(l0)+81))
if n!=0{goto bO
}
d3=base.I64_extend_i32_u(cF)|(base.I64_extend_i32_u(cH)<<16|base.I64_extend_i32_u(cI)<<24|base.I64_extend_i32_u(cG)<<8)
bP:fa=Fn2311(m,l0,l1,d+396,d3,r)
a=m.M
fb=m.ExcPending
if fb!=0{goto b
}
if fa==0{q=a4
goto d
}
c=a4
goto a
by:a3=0
if uint32(e)<uint32(f){c=a3
goto a
}
if uint32(e-f)<4{c=a3
goto a
}
cE= *_i32(a,uint32(b))
if av==40{goto bQ
}
bu=cE
bR:if n!=0{goto bS
}
d2=base.I64_extend_i32_u(bu)
bT:e8=Fn2311(m,l0,l1,d+396,d2,r)
a=m.M
e9=m.ExcPending
if e9!=0{goto b
}
if e8==0{q=a3
goto d
}
c=a3
goto a
bw:a2=0
if uint32(e)<uint32(f){c=a2
goto a
}
if uint32(e-f)<4{c=a2
goto a
}
bs= *_i32(a,uint32(l0)+80)
cC=8
cD=int32(uint32((bs^base.I32_rotr(bs,int32(16)))&-16711936)>>(uint(cC)%32))^base.I32_rotr(bs,cC)
if av==39{goto bU
}
bt=cD
bV:if n!=0{goto bW
}
d1=base.I64_extend_i32_u(bt)
bX:e4=Fn2311(m,l0,l1,d+396,d1,r)
a=m.M
e5=m.ExcPending
if e5!=0{goto b
}
if e4==0{q=a2
goto d
}
c=a2
goto a
bt:a1=0
if uint32(e)<uint32(f){c=a1
goto a
}
if uint32(e-f)<2{c=a1
goto a
}
dZ=int64(*_u16(a,uint32(l0)+80))
if n!=0{goto bY
}
d0=dZ
bZ:e0=Fn2311(m,l0,l1,d+396,d0,r)
a=m.M
e1=m.ExcPending
if e1!=0{goto b
}
if e0==0{q=a1
goto d
}
c=a1
goto a
bx:a0=0
if uint32(e)<uint32(f){c=a0
goto a
}
if uint32(e-f)<2{c=a0
goto a
}
cA=int32(*_u8(a,uint32(l0)+80))
cB=int32(*_u8(a,uint32(l0)+81))
if n!=0{goto b0
}
dX=255
dY=base.I64_extend_i32_u(cA)&dX|base.I64_extend_i32_u(cB)&dX<<8
b1:eY=Fn2311(m,l0,l1,d+396,dY,r)
a=m.M
eZ=m.ExcPending
if eZ!=0{goto b
}
if eY==0{q=a0
goto d
}
c=a0
goto a
bv:aZ=0
if uint32(e)<uint32(f){c=aZ
goto a
}
if uint32(e-f)<2{c=aZ
goto a
}
cy=int32(*_u8(a,uint32(l0)+81))
cz=int32(*_u8(a,uint32(l0)+80))
if n!=0{goto b2
}
dV=255
dW=base.I64_extend_i32_u(cy)&dV|base.I64_extend_i32_u(cz)&dV<<8
b3:eW=Fn2311(m,l0,l1,d+396,dW,r)
a=m.M
eX=m.ExcPending
if eX!=0{goto b
}
if eW==0{q=aZ
goto d
}
c=aZ
goto a
bs:br=0
if uint32(e)<=uint32(f){c=br
goto a
}
dT=int64(*_u8(a,uint32(l0)+80))
if n!=0{goto b4
}
dU=dT
b5:eU=Fn2311(m,l0,l1,d+396,dU,r)
a=m.M
eV=m.ExcPending
if eV!=0{goto b
}
if eU==0{q=br
goto d
}
c=br
goto a
b4:dU=base.I64_extend8_s(dT)
goto b5
b2:dW=base.I64_extend16_s(base.I64_extend_i32_u(cy&255|cz<<8))
goto b3
b0:dY=base.I64_extend16_s(base.I64_extend_i32_u(cA&255|cB<<8))
goto b1
bY:d0=base.I64_extend16_s(dZ)
goto bZ
bU:e2=Fn2312(m,l0,cD)
a=m.M
e3=m.ExcPending
if e3!=0{goto b
}
bt=e2
goto bV
bW:d1=base.I64_extend_i32_s(bt)
goto bX
bQ:e6=Fn2312(m,l0,cE)
a=m.M
e7=m.ExcPending
if e7!=0{goto b
}
bu=e6
goto bR
bS:d2=base.I64_extend_i32_s(bu)
goto bT
bO:d3=base.I64_extend_i32_s(cH<<16|cI<<24|cG<<8|cF)
goto bP
bM:d4=base.I64_extend_i32_s(cJ)
goto bN
bD:c=0
goto a
bK:fs=int32(*_u8(a,uint32(l0)+40))
if fs&1==0{c=q
goto a
}
ft= *(*int32)(unsafe.Add(a,_consts[3]))
fu=Fn37951(m,9754609,27,1,ft)
a=m.M
fv=m.ExcPending
if fv!=0{goto b
}
c=q
goto a
bL:if cK==0{c=q
goto a
}
fA= *(*int32)(unsafe.Add(a,_consts[3]))
fB=Fn37951(m,9727607,23,1,fA)
a=m.M
fC=m.ExcPending
if fC!=0{goto b
}
c=q
goto a
a6:gD= *_i32(a,uint32(l0)+40)
if gD&16780304!=0{goto b6
}
*_i32(a,uint32(d)+80)=l1+160
gE=Fn2271(m,l0,8635152,d+80)
a=m.M
gF=m.ExcPending
if gF!=0{goto b
}
if gE== -1{goto b7
}
c7=1
b8:c=c7
goto a
a7:if uint32(e)<uint32(j){goto b9
}
cY=int32(*_u8(a,uint32(l1)+32))
gg=base.B2i32(cY==94)
if cY==94{goto ca
}
bv=l1+32
cb:cZ=d+216
c0= -1
bw= *_i32(a,uint32(l0)+4)
c1= *_i32(a,uint32(bw)+12)
if c1==bw{bB=c0
goto X
}
bd=c1
cc:az= *_i32(a,uint32(bd)+4)
if az!=0{goto cd
}
ce:c3= *_i32(a,uint32(bd)+12)
if bw!=c3{bd=c3
goto cc
}
bB=c0
X:if bB== -1{goto cf
}
bC= *_i32(a,uint32(l0)+12)
bD= *_i32(a,uint32(l0)+8)
bE=bD<<4
bF=Fn11462(m,bE)
a=m.M
gm=m.ExcPending
if gm!=0{goto b
}
*_i32(a,uint32(l0)+12)=bF
if bF==0{goto cg
}
if bE!=0{goto ch
}
ci:gq= *_i32(a,uint32(l12))
gr=int32(*_u8(a,uint32(l1)))
if gr&16!=0{goto cj
}
ck:gs=int32(*_u16(a,uint32(l10)))
gt=gs+1
*_u16(a,uint32(l10))=uint16(gt)
*_i32(a,uint32(d)+212)=0
c5= *_i32(a,uint32(l0)+32)
gu= *_i32(a,uint32(d)+216)
gv= *_i32(a,uint32(d)+220)
bG=Fn2301(m,l0,gu,gv,l2,l4+j,l6,l7,gg^l8,l9,l10,l11,l12,l13,l14,d+212)
a=m.M
gw=m.ExcPending
if gw!=0{goto b
}
c6= *_i32(a,uint32(d)+212)
*_i64(a,uint32(l0)+80)=base.I64_extend_i32_s(c6)
gx= *_i32(a,uint32(l15))
*_i32(a,uint32(l15))=c6|gx
gy=int32(*_u16(a,uint32(l10)))
gz=gy-1
*_u16(a,uint32(l10))=uint16(gz)
gA= *_i32(a,uint32(l0)+12)
Fn11415(m,gA)
a=m.M
gB=m.ExcPending
if gB!=0{goto b
}
*_i32(a,uint32(l0)+12)=bC
*_i32(a,uint32(l0)+8)=bD
if bG==1{goto cl
}
*_i32(a,uint32(l12))=gq
*_i32(a,uint32(l0)+32)=c5
*_i32(a,uint32(l0)+28)=j
if bG!=0{c=bG
goto a
}
gC= *_i32(a,uint32(l15))
c=gC
goto a
a5:a9=0
fL= *_i32(a,uint32(l1)+28)
cR=1
aF=j+(a9-fL&cR)&l4
if uint32(e)<=uint32(aF-cR){c=a9
goto a
}
fM=int32(*_u8(a,uint32(l0)+44))
if fM&1!=0{R=a9
goto Y
}
ba=Fn11435(m)
a=m.M
fN=m.ExcPending
if fN!=0{goto b
}
if ba==0{R=a9
goto Y
}
kQ= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(ba))=kQ
fO= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=0
*_i32(a,uint32(ba)+8)=fO
*_i64(a,uint32(l0)+16)=0
R=ba
Y:if R==0{goto cm
}
fP=int32(*_u16(a,uint32(l9)))
fQ=fP+1
*_u16(a,uint32(l9))=uint16(fQ)
base.MemoryCopy(m,d+216,l2,int32(168))
*_i64(a,uint32(d)+384)=0
*_i32(a,uint32(d)+372)=e-aF
*_i32(a,uint32(d)+368)=aF+aW
cS= *_i32(a,uint32(l0))
cT= *_i32(a,uint32(cS)+12)
if cT==cS{goto cn
}
bb=cT
co:fR= *_i32(a,uint32(bb))
fS= *_i32(a,uint32(bb)+4)
bc=0
cU=Fn2301(m,l0,fR,fS,d+216,bc,32,l7,bc,l9,l10,l11,l12,l13,bc,bc)
a=m.M
fT=m.ExcPending
if fT!=0{goto b
}
if cU!=0{ay=cU
goto Z
}
cV= *_i32(a,uint32(bb)+12)
fU= *_i32(a,uint32(l0))
if cV!=fU{bb=cV
goto co
}
ay=0
Z:Fn2260(m,d+216)
a=m.M
fV=m.ExcPending
if fV!=0{goto b
}
fW=int32(*_u8(a,uint32(l0)+40))
if fW&1!=0{goto cp
}
cq:f0=int32(*_u8(a,uint32(l0)+44))
if f0&1!=0{goto cr
}
f4= *_i32(a,uint32(l0)+16)
kR= *_i64(a,uint32(R))
*_i64(a,uint32(l0)+16)=kR
f5= *_i32(a,uint32(R)+8)
*_i32(a,uint32(l0)+28)=f5
Fn11415(m,R)
a=m.M
f6=m.ExcPending
if f6!=0{goto b
}
Q=f4
cs:if Q!=0{goto aa
}
f7=int32(*_u8(a,uint32(l0)+44))
if f7&1==0{goto aa
}
c= -1
goto a
a3:if uint32(j)<=uint32(e){goto f
}
c=0
goto a
a2:cQ=0
if uint32(e)<uint32(j){c=cQ
goto a
}
fK=int32(*_u8(a,uint32(l1)+5))
if uint32(e-j)<uint32(fK){c=cQ
goto a
}
goto f
a8:cP=0
if uint32(e)<uint32(j){c=cP
goto a
}
if 15<uint32(e-j){goto f
}
c=cP
goto a
a4:cO=0
if uint32(e)<uint32(j){c=cO
goto a
}
if 7<uint32(e-j){goto f
}
c=cO
goto a
a1:cN=0
if uint32(e)<uint32(j){c=cN
goto a
}
if 3<uint32(e-j){goto f
}
c=cN
goto a
a0:cM=0
if uint32(e)<uint32(j){c=cM
goto a
}
if 1<uint32(e-j){goto f
}
c=cM
goto a
aZ:if uint32(j)<uint32(e){goto f
}
c=0
goto a
cm:c= -1
goto a
cn:ay= -1
goto Z
cp: *_i32(a,uint32(d)+52)=ay
*_i32(a,uint32(d)+48)=aF
fX= *(*int32)(unsafe.Add(a,_consts[3]))
fY=Fn37939(m,fX,9774199,d+48)
a=m.M
fZ=m.ExcPending
if fZ!=0{goto b
}
goto cq
aa:if ay!=1{goto ab
}
f8= *_i32(a,uint32(l0)+40)
if f8&16780304!=0{goto ac
}
*_i32(a,uint32(d)+32)=aF
cW= -1
f9=Fn2271(m,l0,l1+160,d+32)
a=m.M
ga=m.ExcPending
if ga!=0{goto b
}
if f9!= -1{goto ac
}
if Q==0{c=cW
goto a
}
Fn11415(m,Q)
a=m.M
gb=m.ExcPending
if gb!=0{goto b
}
c=cW
goto a
cr:f1= *_i32(a,uint32(R))
Fn11415(m,f1)
a=m.M
f2=m.ExcPending
if f2!=0{goto b
}
Fn11415(m,R)
a=m.M
f3=m.ExcPending
if f3!=0{goto b
}
Q=0
goto cs
ab:if Q==0{goto ct
}
Fn11415(m,Q)
a=m.M
gf=m.ExcPending
if gf!=0{goto b
}
c=ay
goto a
ac: *_i32(a,uint32(d)+16)=Q
cX= -1
gc=Fn2271(m,l0,8635152,d+16)
a=m.M
gd=m.ExcPending
if gd!=0{goto b
}
if gc!= -1{goto ab
}
if Q==0{c=cX
goto a
}
Fn11415(m,Q)
a=m.M
ge=m.ExcPending
if ge!=0{goto b
}
c=cX
goto a
ct:c=ay
goto a
b9:c=0
goto a
ca:bv=l1+33
goto cb
cu: *_i32(a,uint32(cZ))=aA
bf=be+1
if uint32(bf)<uint32(az){goto cv
}
bx=bf
cw:if uint32(az)<=uint32(bf){bA=bx
goto ad
}
by=aA+434
bz=bf
cx:gk=int32(*_u8(a,uint32(by)))
if gk!=0{goto cy
}
bA=bz
ad: *_i32(a,uint32(cZ)+4)=bA-be
bB=0
goto X
cd:gh= *_i32(a,uint32(bd))
aA=gh
be=0
cz:gi=int32(*_u8(a,uint32(aA+6)))
if gi==45{goto cA
}
cB:c2=be+1
if az!=c2{aA=aA+432
be=c2
goto cz
}
goto ce
cA:gj=Fn37990(m,aA+32,bv)
a=m.M
if gj==0{goto cu
}
goto cB
cv:bx=az
goto cw
cy:c4=bz+1
if uint32(c4)<uint32(az){by=by+432
bz=c4
goto cx
}
bA=bx
goto ad
cf: *_i32(a,uint32(d)+64)=bv
Fn2270(m,l0,0,9561851,d- -64)
a=m.M
gl=m.ExcPending
if gl!=0{goto b
}
c= -1
goto a
cg: *_i32(a,uint32(l0)+12)=bC
*_i32(a,uint32(l0)+8)=bD
gn= *(*int32)(unsafe.Add(a,_consts[4]))
Fn2270(m,l0,gn,8727128,0)
a=m.M
gp=m.ExcPending
if gp!=0{goto b
}
c= -1
goto a
ch:base.MemoryCopy(m,bF,bC,bE)
goto ci
cj: *_i32(a,uint32(l12))=0
goto ck
cl: *_i32(a,uint32(l0)+32)=c5
*_i32(a,uint32(l0)+28)=j
c=1
goto a
b6:c=1
goto a
b7:c7= -1
goto b8
e:dE=0
Fn2272(m,l0,9551472,dE)
a=m.M
kL=m.ExcPending
if kL!=0{goto b
}
c=dE
goto a
a9:v= *_i64(a,uint32(l1)+24)
kk=int32(*_u8(a,uint32(l1)))
if kk&8!=0{goto cC
}
if v!=0{goto cD
}
cE:kI=int32(*_u8(a,uint32(l1)+9))
if kI&64==0{goto ae
}
cF:kJ=int32(*_u8(a,uint32(b)))
kK=kJ^ -1
*_u8(a,uint32(b))=uint8(kK)
ae:aP=0
D:if aP!= -1{c=p
goto a
}
goto e
br:aV= *_i64(a,uint32(l1)+24)
if aV==0{goto af
}
ki=int32(*_u8(a,uint32(l1)+9))
switch ki&7-3{case 0:goto cG
case 1:goto cH
case 2:goto cI
case 3:goto cJ
default:}
af:c=p
goto a
bq:au= *_i64(a,uint32(l0)+80)
ej=56
ek=65280
el=40
em=16711680
en=24
eo=4278190080
ep=8
*_i64(a,uint32(l0)+80)=au<<(uint(ej)%64)|au&ek<<(uint(el)%64)|(au&em<<(uint(en)%64)|au&eo<<(uint(ep)%64))|(int64(uint64(au)>>(uint(ep)%64))&eo|int64(uint64(au)>>(uint(en)%64))&em|(int64(uint64(au)>>(uint(el)%64))&ek|int64(uint64(au)>>(uint(ej)%64))))
aU= *_i64(a,uint32(l1)+24)
if aU==0{goto ag
}
kh=int32(*_u8(a,uint32(l1)+9))
switch kh&7-3{case 0:goto cK
case 1:goto cL
case 2:goto cM
case 3:goto cN
default:}
ag:c=p
goto a
bp:aT= *_i64(a,uint32(l1)+24)
if aT==0{goto ah
}
kg=int32(*_u8(a,uint32(l1)+9))
switch kg&7-3{case 0:goto cO
case 1:goto cP
case 2:goto cQ
case 3:goto cR
default:}
ah:c=p
goto a
bo:aS= *_i64(a,uint32(l1)+24)
if aS==0{goto ai
}
kf=int32(*_u8(a,uint32(l1)+9))
switch kf&7-3{case 0:goto cS
case 1:goto cT
case 2:goto cU
case 3:goto cV
default:}
ai:c=p
goto a
bn:ce= *_i32(a,uint32(l0)+80)
dD=8
*_i32(a,uint32(l0)+80)=int32(uint32((ce^base.I32_rotr(ce,int32(16)))&-16711936)>>(uint(dD)%32))^base.I32_rotr(ce,dD)
aR= *_i64(a,uint32(l1)+24)
if aR==0{goto aj
}
ke=int32(*_u8(a,uint32(l1)+9))
switch ke&7-3{case 0:goto cW
case 1:goto cX
case 2:goto cY
case 3:goto cZ
default:}
aj:c=1
goto a
bm:aQ= *_i64(a,uint32(l1)+24)
if aQ==0{goto ak
}
kd=int32(*_u8(a,uint32(l1)+9))
switch kd&7-3{case 0:goto c0
case 1:goto c1
case 2:goto c2
case 3:goto c3
default:}
ak:c=p
goto a
bi:jL=int32(*_u8(a,uint32(l0)+82))
jM=int32(*_u8(a,uint32(l0)+80))
jN=int32(*_u8(a,uint32(l0)+81))
jO=int32(*_u8(a,uint32(l0)+83))
dA=8
*_i32(a,uint32(l0)+80)=jL|(jM<<16|jN<<24|jO<<(uint(dA)%32))
B= *_i64(a,uint32(l1)+24)
jP=int32(*_u8(a,uint32(l1)))
if jP&dA!=0{goto c4
}
if B!=0{goto c5
}
c6:kb=int32(*_u8(a,uint32(l1)+9))
if kb&64==0{goto al
}
c7:kc= *_i32(a,uint32(b))
*_i32(a,uint32(b))=kc^ -1
al:aO=0
E:cd=aO
am:if cd== -1{goto e
}
c=p
goto a
bk:i= *_i64(a,uint32(l1)+24)
jG=int32(*_u8(a,uint32(l1)))
if jG&8!=0{goto c8
}
if i!=0{goto c9
}
da:jK=int32(*_u8(a,uint32(l1)+9))
if jK&64==0{goto an
}
db:k6= *_i64(a,uint32(b))
*_i64(a,uint32(b))=k6^ -1
an:b8=0
ao:if b8== -1{goto e
}
c=p
goto a
bg:A= *_i64(a,uint32(l1)+24)
ji=int32(*_u8(a,uint32(l1)))
if ji&8!=0{goto dc
}
if A!=0{goto dd
}
de:jE=int32(*_u8(a,uint32(l1)+9))
if jE&64==0{goto ap
}
df:jF= *_i32(a,uint32(b))
*_i32(a,uint32(b))=jF^ -1
ap:aN=0
F:b7=aN
aq:if b7== -1{goto e
}
c=p
goto a
bf:u= *_i64(a,uint32(l1)+24)
iR=int32(*_u8(a,uint32(l1)))
if iR&8!=0{goto dg
}
if u!=0{goto dh
}
di:jf=int32(*_u8(a,uint32(l1)+9))
if jf&64==0{goto ar
}
dj:jg=int32(*_u16(a,uint32(b)))
jh=jg^ -1
*_u16(a,uint32(b))=uint16(jh)
ar:aM=0
G:if aM== -1{goto e
}
c=p
goto a
bl:an= *_i64(a,uint32(l0)+80)
ec=56
ed=65280
ee=40
ef=16711680
eg=24
eh=4278190080
ei=8
*_i64(a,uint32(l0)+80)=an<<(uint(ec)%64)|an&ed<<(uint(ee)%64)|(an&ef<<(uint(eg)%64)|an&eh<<(uint(ei)%64))|(int64(uint64(an)>>(uint(ei)%64))&eh|int64(uint64(an)>>(uint(eg)%64))&ef|(int64(uint64(an)>>(uint(ee)%64))&ed|int64(uint64(an)>>(uint(ec)%64))))
h= *_i64(a,uint32(l1)+24)
iM=int32(*_u8(a,uint32(l1)))
if iM&8!=0{goto dk
}
if h!=0{goto dl
}
dm:iQ=int32(*_u8(a,uint32(l1)+9))
if iQ&64==0{goto as
}
dn:k1= *_i64(a,uint32(b))
*_i64(a,uint32(b))=k1^ -1
as:b2=0
at:if b2== -1{goto e
}
c=p
goto a
be:bV= *_i32(a,uint32(l0)+80)
bW=8
*_i32(a,uint32(l0)+80)=int32(uint32((bV^base.I32_rotr(bV,int32(16)))&-16711936)>>(uint(bW)%32))^base.I32_rotr(bV,bW)
z= *_i64(a,uint32(l1)+24)
io=int32(*_u8(a,uint32(l1)))
if io&bW!=0{goto do
}
if z!=0{goto dp
}
dq:iK=int32(*_u8(a,uint32(l1)+9))
if iK&64==0{goto au
}
dr:iL= *_i32(a,uint32(b))
*_i32(a,uint32(b))=iL^ -1
au:aL=0
H:b1=aL
av:if b1== -1{goto e
}
c=1
goto a
bd:dv=int32(*_u16(a,uint32(l0)+80))
bU=8
hV=dv<<(uint(bU)%32)|int32(uint32(dv)>>(uint(bU)%32))
*_u16(a,uint32(l0)+80)=uint16(hV)
t= *_i64(a,uint32(l1)+24)
hW=int32(*_u8(a,uint32(l1)))
if hW&bU!=0{goto ds
}
if t!=0{goto dt
}
du:il=int32(*_u8(a,uint32(l1)+9))
if il&64==0{goto aw
}
dv:im=int32(*_u16(a,uint32(b)))
in=im^ -1
*_u16(a,uint32(b))=uint16(in)
aw:aK=0
I:if aK== -1{goto e
}
c=1
goto a
bh:da=0
aI=Fn2250(m,l0,l1)
a=m.M
hC=m.ExcPending
if hC!=0{goto b
}
if aI== -1{c=da
goto a
}
hD=m.G0
bh=hD-16
m.G0=bh
db= *_i32(a,uint32(l1)+28)
bO=db&3968
if base.I32_popcnt(bO)==1{goto dw
}
*_i32(a,uint32(bh))=bO
Fn2270(m,l0,0,9538119,bh)
a=m.M
hI=m.ExcPending
if hI!=0{goto b
}
aJ= -1
ax:m.G0=bh+16
if aJ== -1{c=da
goto a
}
de=128-aI
if uint32(aJ)<uint32(de){goto dx
}
aC=de
dy:if aC==0{bT=b
goto ay
}
df=aC&7
if df==0{goto dz
}
dg=df
bi=b
dA:hL=int32(*_u8(a,uint32(aI+bi)))
*_u8(a,uint32(bi))=uint8(hL)
dh=1
bQ=bi+dh
di=dg-dh
if di!=0{dg=di
bi=bQ
goto dA
}
dj=aC& -8
bR=bQ
dk=aI+bQ
dB:if uint32(aC)<8{bT=bR
goto ay
}
E=dk
dl=dj
F=bR
dC:hM=int32(*_u8(a,uint32(E)))
*_u8(a,uint32(F))=uint8(hM)
dm=1
hN=int32(*_u8(a,uint32(E+dm)))
*_u8(a,uint32(F+dm))=uint8(hN)
dn=2
hO=int32(*_u8(a,uint32(E+dn)))
*_u8(a,uint32(F+dn))=uint8(hO)
do=3
hP=int32(*_u8(a,uint32(E+do)))
*_u8(a,uint32(F+do))=uint8(hP)
dp=4
hQ=int32(*_u8(a,uint32(E+dp)))
*_u8(a,uint32(F+dp))=uint8(hQ)
dq=5
hR=int32(*_u8(a,uint32(E+dq)))
*_u8(a,uint32(F+dq))=uint8(hR)
dr=6
hS=int32(*_u8(a,uint32(E+dr)))
*_u8(a,uint32(F+dr))=uint8(hS)
ds=7
hT=int32(*_u8(a,uint32(E+ds)))
*_u8(a,uint32(F+ds))=uint8(hT)
bS=8
dt=F+bS
du=dl-bS
if du!=0{E=E+bS
dl=du
F=dt
goto dC
}
bT=dt
ay:hU=0
*_u8(a,uint32(bT))=uint8(hU)
c=1
goto a
bc:hB=0
*_u8(a,uint32(l0)+207)=uint8(hB)
c=p
goto a
bj:g= *_i64(a,uint32(l1)+24)
hw=int32(*_u8(a,uint32(l1)))
if hw&8!=0{goto dD
}
if g!=0{goto dE
}
dF:hA=int32(*_u8(a,uint32(l1)+9))
if hA&64==0{goto az
}
dG:kW= *_i64(a,uint32(b))
*_i64(a,uint32(b))=kW^ -1
az:bN=0
aA:if bN== -1{goto e
}
c=p
goto a
bb:y= *_i64(a,uint32(l1)+24)
g8=int32(*_u8(a,uint32(l1)))
if g8&8!=0{goto dH
}
if y!=0{goto dI
}
dJ:hu=int32(*_u8(a,uint32(l1)+9))
if hu&64==0{goto aB
}
dK:hv= *_i32(a,uint32(b))
*_i32(a,uint32(b))=hv^ -1
aB:aH=0
J:bM=aH
aC:if bM== -1{goto e
}
c=p
goto a
ba:s= *_i64(a,uint32(l1)+24)
gH=int32(*_u8(a,uint32(l1)))
if gH&8!=0{goto dL
}
if s!=0{goto dM
}
dN:g5=int32(*_u8(a,uint32(l1)+9))
if g5&64==0{goto aD
}
dO:g6=int32(*_u16(a,uint32(b)))
g7=g6^ -1
*_u16(a,uint32(b))=uint16(g7)
aD:aG=0
K:if aG== -1{goto e
}
c=p
goto a
dL:if s!=0{goto dP
}
dQ:gT=int32(*_u8(a,uint32(l1)+9))
if gT&64!=0{goto dO
}
goto aD
dP:gI=int32(*_u8(a,uint32(l1)+9))
switch gI&7-1{case 0:goto dR
case 1:goto dS
case 2:goto dT
case 3:goto dU
case 4:goto dV
case 5:goto dW
case 6:goto dX
default:}
gJ=int32(*_u16(a,uint32(b)))
S=gJ&base.I32_wrap_i64(s)
g: *_u16(a,uint32(b))=uint16(S)
goto dQ
dX:if s&65535==0{goto dY
}
gR=int32(*_u16(a,uint32(b)))
gS=base.I32_rem_u_s(gR,base.I32_wrap_i64(s)&65535)
S=gS
goto g
dW:if s&65535==0{goto dZ
}
gP=int32(*_u16(a,uint32(b)))
gQ=base.I32_div_u_s(gP,base.I32_wrap_i64(s)&65535)
S=gQ
goto g
dV:gO=int32(*_u16(a,uint32(b)))
S=gO*base.I32_wrap_i64(s)
goto g
dU:gN=int32(*_u16(a,uint32(b)))
S=gN-base.I32_wrap_i64(s)
goto g
dT:gM=int32(*_u16(a,uint32(b)))
S=gM+base.I32_wrap_i64(s)
goto g
dS:gL=int32(*_u16(a,uint32(b)))
S=gL^base.I32_wrap_i64(s)
goto g
dR:gK=int32(*_u16(a,uint32(b)))
S=gK|base.I32_wrap_i64(s)
goto g
dZ:aG= -1
goto K
dY:aG= -1
goto K
dM:C=base.I32_wrap_i64(s)
gU=int32(*_u8(a,uint32(l1)+9))
switch gU&7-1{case 0:goto d0
case 1:goto d1
case 2:goto d2
case 3:goto d3
case 4:goto d4
case 5:goto d5
case 6:goto d6
default:}
gV=int32(*_u16(a,uint32(b)))
T=gV&C
h: *_u16(a,uint32(b))=uint16(T)
goto dN
d6:if C&65535==0{goto d7
}
g3=int32(*_i16(a,uint32(b)))
g4=base.I32_rem_s(g3,base.I32_extend16_s(C))
T=g4
goto h
d5:if C&65535==0{goto d8
}
g1=int32(*_i16(a,uint32(b)))
g2=base.I32_div_s(g1,base.I32_extend16_s(C))
T=g2
goto h
d4:g0=int32(*_u16(a,uint32(b)))
T=g0*C
goto h
d3:gZ=int32(*_u16(a,uint32(b)))
T=gZ-C
goto h
d2:gY=int32(*_u16(a,uint32(b)))
T=gY+C
goto h
d1:gX=int32(*_u16(a,uint32(b)))
T=gX^C
goto h
d0:gW=int32(*_u16(a,uint32(b)))
T=gW|C
goto h
d8:aG= -1
goto K
d7:aG= -1
goto K
dH:if y!=0{goto d9
}
ea:hk=int32(*_u8(a,uint32(l1)+9))
if hk&64!=0{goto dK
}
goto aB
d9:D=base.I32_wrap_i64(y)
g9=int32(*_u8(a,uint32(l1)+9))
switch g9&7-1{case 0:goto eb
case 1:goto ec
case 2:goto ed
case 3:goto ee
case 4:goto ef
case 5:goto eg
case 6:goto eh
default:}
ha= *_i32(a,uint32(b))
U=ha&D
i: *_i32(a,uint32(b))=U
goto ea
eh:if D==0{goto ei
}
hi= *_i32(a,uint32(b))
hj=base.I32_rem_u_s(hi,D)
U=hj
goto i
eg:if D==0{goto ej
}
hg= *_i32(a,uint32(b))
hh=base.I32_div_u_s(hg,D)
U=hh
goto i
ef:hf= *_i32(a,uint32(b))
U=hf*D
goto i
ee:he= *_i32(a,uint32(b))
U=he-D
goto i
ed:hd= *_i32(a,uint32(b))
U=hd+D
goto i
ec:hc= *_i32(a,uint32(b))
U=hc^D
goto i
eb:hb= *_i32(a,uint32(b))
U=hb|D
goto i
ej:bM= -1
goto aC
ei:bM= -1
goto aC
dI:hl=int32(*_u8(a,uint32(l1)+9))
switch hl&7-1{case 0:goto ek
case 1:goto el
case 2:goto em
case 3:goto en
case 4:goto eo
case 5:goto ep
case 6:goto eq
default:}
hm= *_i32(a,uint32(b))
V=hm&base.I32_wrap_i64(y)
j: *_i32(a,uint32(b))=V
goto dJ
eq:bK= -1
bL=base.I32_wrap_i64(y)
c9= *_i32(a,uint32(b))
if base.B2i32(bL==bK)&base.B2i32(c9== -2147483648)!=0{aH=bK
goto J
}
if bL==0{aH=bK
goto J
}
ht=base.I32_rem_s(c9,bL)
V=ht
goto j
ep:bI= -1
bJ=base.I32_wrap_i64(y)
c8= *_i32(a,uint32(b))
if base.B2i32(bJ==bI)&base.B2i32(c8== -2147483648)!=0{aH=bI
goto J
}
if bJ==0{aH=bI
goto J
}
hs=base.I32_div_s(c8,bJ)
V=hs
goto j
eo:hr= *_i32(a,uint32(b))
V=hr*base.I32_wrap_i64(y)
goto j
en:hq= *_i32(a,uint32(b))
V=hq-base.I32_wrap_i64(y)
goto j
em:hp= *_i32(a,uint32(b))
V=hp+base.I32_wrap_i64(y)
goto j
el:ho= *_i32(a,uint32(b))
V=ho^base.I32_wrap_i64(y)
goto j
ek:hn= *_i32(a,uint32(b))
V=hn|base.I32_wrap_i64(y)
goto j
dD:if g!=0{goto er
}
es:hy=int32(*_u8(a,uint32(l1)+9))
if hy&64!=0{goto dG
}
goto az
er:ak= *_i64(a,uint32(b))
hx=int32(*_u8(a,uint32(l1)+9))
switch hx&7-1{case 0:goto et
case 1:goto eu
case 2:goto ev
case 3:goto ew
case 4:goto ex
case 5:goto ey
case 6:goto ez
default:}
al=g&ak
k: *_i64(a,uint32(b))=al
goto es
ez:kT=base.I64_rem_u_s(ak,g)
al=kT
goto k
ey:kS=base.I64_div_u_s(ak,g)
al=kS
goto k
ex:al=g*ak
goto k
ew:al=ak-g
goto k
ev:al=g+ak
goto k
eu:al=g^ak
goto k
et:al=g|ak
goto k
dE:N= *_i64(a,uint32(b))
hz=int32(*_u8(a,uint32(l1)+9))
switch hz&7-1{case 0:goto eA
case 1:goto eB
case 2:goto eC
case 3:goto eD
case 4:goto eE
case 5:goto eF
case 6:goto eG
default:}
am=g&N
l: *_i64(a,uint32(b))=am
goto dF
eG:if g!= -1{goto aE
}
if N!=int64(-9223372036854775807-1){goto aE
}
bN= -1
goto aA
eF:if g!= -1{goto aF
}
if N!=int64(-9223372036854775807-1){goto aF
}
bN= -1
goto aA
eE:am=g*N
goto l
eD:am=N-g
goto l
eC:am=g+N
goto l
eB:am=g^N
goto l
eA:am=g|N
goto l
aF:kU=base.I64_div_s(N,g)
am=kU
goto l
aE:kV=base.I64_rem_s(N,g)
am=kV
goto l
C:if db&4096==0{aJ=aB
goto ax
}
hK= *_i32(a,uint32(dc<<2)+uint32(_consts[5]))
aJ=hK+aB
goto ax
eH:hJ=int32(*_u8(a,uint32(b)))
aB=hJ
goto C
dw:dc=base.I32_ctz(bO)
switch dc-8{case 0:goto eI
case 1:goto eJ
case 2:case 3:goto eK
default:goto eH
}
bP= *_i32(a,uint32(b))
dd=8
aB=int32(uint32((bP^base.I32_rotr(bP,int32(16)))&-16711936)>>(uint(dd)%32))^base.I32_rotr(bP,dd)
goto C
eK:hH= *_i32(a,uint32(b))
aB=hH
goto C
eI:hF=int32(*_u8(a,uint32(b)+1))
hG=int32(*_u8(a,uint32(b)))
aB=hF|hG<<8
goto C
eJ:hE=int32(*_u16(a,uint32(b)))
aB=hE
goto C
dx:aC=aJ
goto dy
dz:dj=aC
bR=b
dk=aI+b
goto dB
ds:if t!=0{goto eL
}
eM:h8=int32(*_u8(a,uint32(l1)+9))
if h8&64!=0{goto dv
}
goto aw
eL:hX=int32(*_u8(a,uint32(l1)+9))
switch hX&7-1{case 0:goto eN
case 1:goto eO
case 2:goto eP
case 3:goto eQ
case 4:goto eR
case 5:goto eS
case 6:goto eT
default:}
hY=int32(*_u16(a,uint32(b)))
W=hY&base.I32_wrap_i64(t)
m: *_u16(a,uint32(b))=uint16(W)
goto eM
eT:if t&65535==0{goto eU
}
h6=int32(*_u16(a,uint32(b)))
h7=base.I32_rem_u_s(h6,base.I32_wrap_i64(t)&65535)
W=h7
goto m
eS:if t&65535==0{goto eV
}
h4=int32(*_u16(a,uint32(b)))
h5=base.I32_div_u_s(h4,base.I32_wrap_i64(t)&65535)
W=h5
goto m
eR:h3=int32(*_u16(a,uint32(b)))
W=h3*base.I32_wrap_i64(t)
goto m
eQ:h2=int32(*_u16(a,uint32(b)))
W=h2-base.I32_wrap_i64(t)
goto m
eP:h1=int32(*_u16(a,uint32(b)))
W=h1+base.I32_wrap_i64(t)
goto m
eO:h0=int32(*_u16(a,uint32(b)))
W=h0^base.I32_wrap_i64(t)
goto m
eN:hZ=int32(*_u16(a,uint32(b)))
W=hZ|base.I32_wrap_i64(t)
goto m
eV:aK= -1
goto I
eU:aK= -1
goto I
dt:G=base.I32_wrap_i64(t)
h9=int32(*_u8(a,uint32(l1)+9))
switch h9&7-1{case 0:goto eW
case 1:goto eX
case 2:goto eY
case 3:goto eZ
case 4:goto e0
case 5:goto e1
case 6:goto e2
default:}
ia=int32(*_u16(a,uint32(b)))
X=ia&G
n: *_u16(a,uint32(b))=uint16(X)
goto du
e2:if G&65535==0{goto e3
}
ij=int32(*_i16(a,uint32(b)))
ik=base.I32_rem_s(ij,base.I32_extend16_s(G))
X=ik
goto n
e1:if G&65535==0{goto e4
}
ih=int32(*_i16(a,uint32(b)))
ii=base.I32_div_s(ih,base.I32_extend16_s(G))
X=ii
goto n
e0:ig=int32(*_u16(a,uint32(b)))
X=ig*G
goto n
eZ:ie=int32(*_u16(a,uint32(b)))
X=ie-G
goto n
eY:id=int32(*_u16(a,uint32(b)))
X=id+G
goto n
eX:ic=int32(*_u16(a,uint32(b)))
X=ic^G
goto n
eW:ib=int32(*_u16(a,uint32(b)))
X=ib|G
goto n
e4:aK= -1
goto I
e3:aK= -1
goto I
do:if z!=0{goto e5
}
e6:iA=int32(*_u8(a,uint32(l1)+9))
if iA&64!=0{goto dr
}
goto au
e5:H=base.I32_wrap_i64(z)
ip=int32(*_u8(a,uint32(l1)+9))
switch ip&7-1{case 0:goto e7
case 1:goto e8
case 2:goto e9
case 3:goto fa
case 4:goto fb
case 5:goto fc
case 6:goto fd
default:}
iq= *_i32(a,uint32(b))
Y=iq&H
o: *_i32(a,uint32(b))=Y
goto e6
fd:if H==0{goto fe
}
iy= *_i32(a,uint32(b))
iz=base.I32_rem_u_s(iy,H)
Y=iz
goto o
fc:if H==0{goto ff
}
iw= *_i32(a,uint32(b))
ix=base.I32_div_u_s(iw,H)
Y=ix
goto o
fb:iv= *_i32(a,uint32(b))
Y=iv*H
goto o
fa:iu= *_i32(a,uint32(b))
Y=iu-H
goto o
e9:it= *_i32(a,uint32(b))
Y=it+H
goto o
e8:is= *_i32(a,uint32(b))
Y=is^H
goto o
e7:ir= *_i32(a,uint32(b))
Y=ir|H
goto o
ff:b1= -1
goto av
fe:b1= -1
goto av
dp:iB=int32(*_u8(a,uint32(l1)+9))
switch iB&7-1{case 0:goto fg
case 1:goto fh
case 2:goto fi
case 3:goto fj
case 4:goto fk
case 5:goto fl
case 6:goto fm
default:}
iC= *_i32(a,uint32(b))
Z=iC&base.I32_wrap_i64(z)
p: *_i32(a,uint32(b))=Z
goto dq
fm:bZ= -1
b0=base.I32_wrap_i64(z)
dx= *_i32(a,uint32(b))
if base.B2i32(b0==bZ)&base.B2i32(dx== -2147483648)!=0{aL=bZ
goto H
}
if b0==0{aL=bZ
goto H
}
iJ=base.I32_rem_s(dx,b0)
Z=iJ
goto p
fl:bX= -1
bY=base.I32_wrap_i64(z)
dw= *_i32(a,uint32(b))
if base.B2i32(bY==bX)&base.B2i32(dw== -2147483648)!=0{aL=bX
goto H
}
if bY==0{aL=bX
goto H
}
iI=base.I32_div_s(dw,bY)
Z=iI
goto p
fk:iH= *_i32(a,uint32(b))
Z=iH*base.I32_wrap_i64(z)
goto p
fj:iG= *_i32(a,uint32(b))
Z=iG-base.I32_wrap_i64(z)
goto p
fi:iF= *_i32(a,uint32(b))
Z=iF+base.I32_wrap_i64(z)
goto p
fh:iE= *_i32(a,uint32(b))
Z=iE^base.I32_wrap_i64(z)
goto p
fg:iD= *_i32(a,uint32(b))
Z=iD|base.I32_wrap_i64(z)
goto p
dk:if h!=0{goto fn
}
fo:iO=int32(*_u8(a,uint32(l1)+9))
if iO&64!=0{goto dn
}
goto as
fn:ao= *_i64(a,uint32(b))
iN=int32(*_u8(a,uint32(l1)+9))
switch iN&7-1{case 0:goto fp
case 1:goto fq
case 2:goto fr
case 3:goto fs
case 4:goto ft
case 5:goto fu
case 6:goto fv
default:}
ap=h&ao
q: *_i64(a,uint32(b))=ap
goto fo
fv:kY=base.I64_rem_u_s(ao,h)
ap=kY
goto q
fu:kX=base.I64_div_u_s(ao,h)
ap=kX
goto q
ft:ap=h*ao
goto q
fs:ap=ao-h
goto q
fr:ap=h+ao
goto q
fq:ap=h^ao
goto q
fp:ap=h|ao
goto q
dl:O= *_i64(a,uint32(b))
iP=int32(*_u8(a,uint32(l1)+9))
switch iP&7-1{case 0:goto fw
case 1:goto fx
case 2:goto fy
case 3:goto fz
case 4:goto fA
case 5:goto fB
case 6:goto fC
default:}
aq=h&O
r: *_i64(a,uint32(b))=aq
goto dm
fC:if h!= -1{goto aG
}
if O!=int64(-9223372036854775807-1){goto aG
}
b2= -1
goto at
fB:if h!= -1{goto aH
}
if O!=int64(-9223372036854775807-1){goto aH
}
b2= -1
goto at
fA:aq=h*O
goto r
fz:aq=O-h
goto r
fy:aq=h+O
goto r
fx:aq=h^O
goto r
fw:aq=h|O
goto r
aH:kZ=base.I64_div_s(O,h)
aq=kZ
goto r
aG:k0=base.I64_rem_s(O,h)
aq=k0
goto r
dg:if u!=0{goto fD
}
fE:i3=int32(*_u8(a,uint32(l1)+9))
if i3&64!=0{goto dj
}
goto ar
fD:iS=int32(*_u8(a,uint32(l1)+9))
switch iS&7-1{case 0:goto fF
case 1:goto fG
case 2:goto fH
case 3:goto fI
case 4:goto fJ
case 5:goto fK
case 6:goto fL
default:}
iT=int32(*_u16(a,uint32(b)))
aa=iT&base.I32_wrap_i64(u)
s: *_u16(a,uint32(b))=uint16(aa)
goto fE
fL:if u&65535==0{goto fM
}
i1=int32(*_u16(a,uint32(b)))
i2=base.I32_rem_u_s(i1,base.I32_wrap_i64(u)&65535)
aa=i2
goto s
fK:if u&65535==0{goto fN
}
iZ=int32(*_u16(a,uint32(b)))
i0=base.I32_div_u_s(iZ,base.I32_wrap_i64(u)&65535)
aa=i0
goto s
fJ:iY=int32(*_u16(a,uint32(b)))
aa=iY*base.I32_wrap_i64(u)
goto s
fI:iX=int32(*_u16(a,uint32(b)))
aa=iX-base.I32_wrap_i64(u)
goto s
fH:iW=int32(*_u16(a,uint32(b)))
aa=iW+base.I32_wrap_i64(u)
goto s
fG:iV=int32(*_u16(a,uint32(b)))
aa=iV^base.I32_wrap_i64(u)
goto s
fF:iU=int32(*_u16(a,uint32(b)))
aa=iU|base.I32_wrap_i64(u)
goto s
fN:aM= -1
goto G
fM:aM= -1
goto G
dh:I=base.I32_wrap_i64(u)
i4=int32(*_u8(a,uint32(l1)+9))
switch i4&7-1{case 0:goto fO
case 1:goto fP
case 2:goto fQ
case 3:goto fR
case 4:goto fS
case 5:goto fT
case 6:goto fU
default:}
i5=int32(*_u16(a,uint32(b)))
ab=i5&I
t: *_u16(a,uint32(b))=uint16(ab)
goto di
fU:if I&65535==0{goto fV
}
jd=int32(*_i16(a,uint32(b)))
je=base.I32_rem_s(jd,base.I32_extend16_s(I))
ab=je
goto t
fT:if I&65535==0{goto fW
}
jb=int32(*_i16(a,uint32(b)))
jc=base.I32_div_s(jb,base.I32_extend16_s(I))
ab=jc
goto t
fS:ja=int32(*_u16(a,uint32(b)))
ab=ja*I
goto t
fR:i9=int32(*_u16(a,uint32(b)))
ab=i9-I
goto t
fQ:i8=int32(*_u16(a,uint32(b)))
ab=i8+I
goto t
fP:i7=int32(*_u16(a,uint32(b)))
ab=i7^I
goto t
fO:i6=int32(*_u16(a,uint32(b)))
ab=i6|I
goto t
fW:aM= -1
goto G
fV:aM= -1
goto G
dc:if A!=0{goto fX
}
fY:ju=int32(*_u8(a,uint32(l1)+9))
if ju&64!=0{goto df
}
goto ap
fX:J=base.I32_wrap_i64(A)
jj=int32(*_u8(a,uint32(l1)+9))
switch jj&7-1{case 0:goto fZ
case 1:goto f0
case 2:goto f1
case 3:goto f2
case 4:goto f3
case 5:goto f4
case 6:goto f5
default:}
jk= *_i32(a,uint32(b))
ac=jk&J
u: *_i32(a,uint32(b))=ac
goto fY
f5:if J==0{goto f6
}
js= *_i32(a,uint32(b))
jt=base.I32_rem_u_s(js,J)
ac=jt
goto u
f4:if J==0{goto f7
}
jq= *_i32(a,uint32(b))
jr=base.I32_div_u_s(jq,J)
ac=jr
goto u
f3:jp= *_i32(a,uint32(b))
ac=jp*J
goto u
f2:jo= *_i32(a,uint32(b))
ac=jo-J
goto u
f1:jn= *_i32(a,uint32(b))
ac=jn+J
goto u
f0:jm= *_i32(a,uint32(b))
ac=jm^J
goto u
fZ:jl= *_i32(a,uint32(b))
ac=jl|J
goto u
f7:b7= -1
goto aq
f6:b7= -1
goto aq
dd:jv=int32(*_u8(a,uint32(l1)+9))
switch jv&7-1{case 0:goto f8
case 1:goto f9
case 2:goto ga
case 3:goto gb
case 4:goto gc
case 5:goto gd
case 6:goto ge
default:}
jw= *_i32(a,uint32(b))
ad=jw&base.I32_wrap_i64(A)
v: *_i32(a,uint32(b))=ad
goto de
ge:b5= -1
b6=base.I32_wrap_i64(A)
dz= *_i32(a,uint32(b))
if base.B2i32(b6==b5)&base.B2i32(dz== -2147483648)!=0{aN=b5
goto F
}
if b6==0{aN=b5
goto F
}
jD=base.I32_rem_s(dz,b6)
ad=jD
goto v
gd:b3= -1
b4=base.I32_wrap_i64(A)
dy= *_i32(a,uint32(b))
if base.B2i32(b4==b3)&base.B2i32(dy== -2147483648)!=0{aN=b3
goto F
}
if b4==0{aN=b3
goto F
}
jC=base.I32_div_s(dy,b4)
ad=jC
goto v
gc:jB= *_i32(a,uint32(b))
ad=jB*base.I32_wrap_i64(A)
goto v
gb:jA= *_i32(a,uint32(b))
ad=jA-base.I32_wrap_i64(A)
goto v
ga:jz= *_i32(a,uint32(b))
ad=jz+base.I32_wrap_i64(A)
goto v
f9:jy= *_i32(a,uint32(b))
ad=jy^base.I32_wrap_i64(A)
goto v
f8:jx= *_i32(a,uint32(b))
ad=jx|base.I32_wrap_i64(A)
goto v
c8:if i!=0{goto gf
}
gg:jI=int32(*_u8(a,uint32(l1)+9))
if jI&64!=0{goto db
}
goto an
gf:ar= *_i64(a,uint32(b))
jH=int32(*_u8(a,uint32(l1)+9))
switch jH&7-1{case 0:goto gh
case 1:goto gi
case 2:goto gj
case 3:goto gk
case 4:goto gl
case 5:goto gm
case 6:goto gn
default:}
as=i&ar
w: *_i64(a,uint32(b))=as
goto gg
gn:k3=base.I64_rem_u_s(ar,i)
as=k3
goto w
gm:k2=base.I64_div_u_s(ar,i)
as=k2
goto w
gl:as=i*ar
goto w
gk:as=ar-i
goto w
gj:as=i+ar
goto w
gi:as=i^ar
goto w
gh:as=i|ar
goto w
c9:P= *_i64(a,uint32(b))
jJ=int32(*_u8(a,uint32(l1)+9))
switch jJ&7-1{case 0:goto gp
case 1:goto gq
case 2:goto gr
case 3:goto gs
case 4:goto gt
case 5:goto gu
case 6:goto gv
default:}
at=i&P
x: *_i64(a,uint32(b))=at
goto da
gv:if i!= -1{goto aI
}
if P!=int64(-9223372036854775807-1){goto aI
}
b8= -1
goto ao
gu:if i!= -1{goto aJ
}
if P!=int64(-9223372036854775807-1){goto aJ
}
b8= -1
goto ao
gt:at=i*P
goto x
gs:at=P-i
goto x
gr:at=i+P
goto x
gq:at=i^P
goto x
gp:at=i|P
goto x
aJ:k4=base.I64_div_s(P,i)
at=k4
goto x
aI:k5=base.I64_rem_s(P,i)
at=k5
goto x
c4:if B!=0{goto gw
}
gx:j1=int32(*_u8(a,uint32(l1)+9))
if j1&64!=0{goto c7
}
goto al
gw:K=base.I32_wrap_i64(B)
jQ=int32(*_u8(a,uint32(l1)+9))
switch jQ&7-1{case 0:goto gy
case 1:goto gz
case 2:goto gA
case 3:goto gB
case 4:goto gC
case 5:goto gD
case 6:goto gE
default:}
jR= *_i32(a,uint32(b))
ae=jR&K
y: *_i32(a,uint32(b))=ae
goto gx
gE:if K==0{goto gF
}
jZ= *_i32(a,uint32(b))
j0=base.I32_rem_u_s(jZ,K)
ae=j0
goto y
gD:if K==0{goto gG
}
jX= *_i32(a,uint32(b))
jY=base.I32_div_u_s(jX,K)
ae=jY
goto y
gC:jW= *_i32(a,uint32(b))
ae=jW*K
goto y
gB:jV= *_i32(a,uint32(b))
ae=jV-K
goto y
gA:jU= *_i32(a,uint32(b))
ae=jU+K
goto y
gz:jT= *_i32(a,uint32(b))
ae=jT^K
goto y
gy:jS= *_i32(a,uint32(b))
ae=jS|K
goto y
gG:cd= -1
goto am
gF:cd= -1
goto am
c5:j2=int32(*_u8(a,uint32(l1)+9))
switch j2&7-1{case 0:goto gH
case 1:goto gI
case 2:goto gJ
case 3:goto gK
case 4:goto gL
case 5:goto gM
case 6:goto gN
default:}
j3= *_i32(a,uint32(b))
af=j3&base.I32_wrap_i64(B)
z: *_i32(a,uint32(b))=af
goto c6
gN:cb= -1
cc=base.I32_wrap_i64(B)
dC= *_i32(a,uint32(b))
if base.B2i32(cc==cb)&base.B2i32(dC== -2147483648)!=0{aO=cb
goto E
}
if cc==0{aO=cb
goto E
}
ka=base.I32_rem_s(dC,cc)
af=ka
goto z
gM:b9= -1
ca=base.I32_wrap_i64(B)
dB= *_i32(a,uint32(b))
if base.B2i32(ca==b9)&base.B2i32(dB== -2147483648)!=0{aO=b9
goto E
}
if ca==0{aO=b9
goto E
}
j9=base.I32_div_s(dB,ca)
af=j9
goto z
gL:j8= *_i32(a,uint32(b))
af=j8*base.I32_wrap_i64(B)
goto z
gK:j7= *_i32(a,uint32(b))
af=j7-base.I32_wrap_i64(B)
goto z
gJ:j6= *_i32(a,uint32(b))
af=j6+base.I32_wrap_i64(B)
goto z
gI:j5= *_i32(a,uint32(b))
af=j5^base.I32_wrap_i64(B)
goto z
gH:j4= *_i32(a,uint32(b))
af=j4|base.I32_wrap_i64(B)
goto z
L: *_f32(a,uint32(b))=bj
goto ak
c3:la= *_f32(a,uint32(b))
bj=base.F32_div(la,base.F32_convert_i64_u(aQ))
goto L
c2:k9= *_f32(a,uint32(b))
bj=base.F32_mul(k9,base.F32_convert_i64_u(aQ))
goto L
c1:k8= *_f32(a,uint32(b))
bj=base.F32_sub(k8,base.F32_convert_i64_u(aQ))
goto L
c0:k7= *_f32(a,uint32(b))
bj=base.F32_add(k7,base.F32_convert_i64_u(aQ))
goto L
M: *_f32(a,uint32(b))=bk
goto aj
cZ:le= *_f32(a,uint32(b))
bk=base.F32_div(le,base.F32_convert_i64_u(aR))
goto M
cY:ld= *_f32(a,uint32(b))
bk=base.F32_mul(ld,base.F32_convert_i64_u(aR))
goto M
cX:lc= *_f32(a,uint32(b))
bk=base.F32_sub(lc,base.F32_convert_i64_u(aR))
goto M
cW:lb= *_f32(a,uint32(b))
bk=base.F32_add(lb,base.F32_convert_i64_u(aR))
goto M
N: *_f32(a,uint32(b))=bl
goto ai
cV:li= *_f32(a,uint32(b))
bl=base.F32_div(li,base.F32_convert_i64_u(aS))
goto N
cU:lh= *_f32(a,uint32(b))
bl=base.F32_mul(lh,base.F32_convert_i64_u(aS))
goto N
cT:lg= *_f32(a,uint32(b))
bl=base.F32_sub(lg,base.F32_convert_i64_u(aS))
goto N
cS:lf= *_f32(a,uint32(b))
bl=base.F32_add(lf,base.F32_convert_i64_u(aS))
goto N
O: *_f64(a,uint32(b))=bm
goto ah
cR:lm= *_f64(a,uint32(b))
bm=base.F64_div(lm,base.F64_convert_i64_u(aT))
goto O
cQ:ll= *_f64(a,uint32(b))
bm=base.F64_mul(ll,base.F64_convert_i64_u(aT))
goto O
cP:lk= *_f64(a,uint32(b))
bm=base.F64_sub(lk,base.F64_convert_i64_u(aT))
goto O
cO:lj= *_f64(a,uint32(b))
bm=base.F64_add(lj,base.F64_convert_i64_u(aT))
goto O
P: *_f64(a,uint32(b))=bn
goto ag
cN:lq= *_f64(a,uint32(b))
bn=base.F64_div(lq,base.F64_convert_i64_u(aU))
goto P
cM:lp= *_f64(a,uint32(b))
bn=base.F64_mul(lp,base.F64_convert_i64_u(aU))
goto P
cL:lo= *_f64(a,uint32(b))
bn=base.F64_sub(lo,base.F64_convert_i64_u(aU))
goto P
cK:ln= *_f64(a,uint32(b))
bn=base.F64_add(ln,base.F64_convert_i64_u(aU))
goto P
Q: *_f64(a,uint32(b))=bo
goto af
cJ:lu= *_f64(a,uint32(b))
bo=base.F64_div(lu,base.F64_convert_i64_u(aV))
goto Q
cI:lt= *_f64(a,uint32(b))
bo=base.F64_mul(lt,base.F64_convert_i64_u(aV))
goto Q
cH:ls= *_f64(a,uint32(b))
bo=base.F64_sub(ls,base.F64_convert_i64_u(aV))
goto Q
cG:lr= *_f64(a,uint32(b))
bo=base.F64_add(lr,base.F64_convert_i64_u(aV))
goto Q
cC:if v!=0{goto gO
}
gP:kw=int32(*_u8(a,uint32(l1)+9))
if kw&64!=0{goto cF
}
goto ae
gO:kl=int32(*_u8(a,uint32(l1)+9))
switch kl&7-1{case 0:goto gQ
case 1:goto gR
case 2:goto gS
case 3:goto gT
case 4:goto gU
case 5:goto gV
case 6:goto gW
default:}
km=int32(*_u8(a,uint32(b)))
ag=km&base.I32_wrap_i64(v)
A: *_u8(a,uint32(b))=uint8(ag)
goto gP
gW:if v&255==0{aP= -1
goto D
}
ku=int32(*_u8(a,uint32(b)))
kv=base.I32_rem_u_s(ku,base.I32_wrap_i64(v)&255)
ag=kv
goto A
gV:if v&255==0{aP= -1
goto D
}
ks=int32(*_u8(a,uint32(b)))
kt=base.I32_div_u_s(ks,base.I32_wrap_i64(v)&255)
ag=kt
goto A
gU:kr=int32(*_u8(a,uint32(b)))
ag=kr*base.I32_wrap_i64(v)
goto A
gT:kq=int32(*_u8(a,uint32(b)))
ag=kq-base.I32_wrap_i64(v)
goto A
gS:kp=int32(*_u8(a,uint32(b)))
ag=kp+base.I32_wrap_i64(v)
goto A
gR:ko=int32(*_u8(a,uint32(b)))
ag=ko^base.I32_wrap_i64(v)
goto A
gQ:kn=int32(*_u8(a,uint32(b)))
ag=kn|base.I32_wrap_i64(v)
goto A
cD:L=base.I32_wrap_i64(v)
kx=int32(*_u8(a,uint32(l1)+9))
switch kx&7-1{case 0:goto gX
case 1:goto gY
case 2:goto gZ
case 3:goto g0
case 4:goto g1
case 5:goto g2
case 6:goto g3
default:}
ky=int32(*_u8(a,uint32(b)))
ah=ky&L
B: *_u8(a,uint32(b))=uint8(ah)
goto cE
g3:if L&255==0{aP= -1
goto D
}
kG=int32(*_i8(a,uint32(b)))
kH=base.I32_rem_s(kG,base.I32_extend8_s(L))
ah=kH
goto B
g2:if L&255==0{aP= -1
goto D
}
kE=int32(*_i8(a,uint32(b)))
kF=base.I32_div_s(kE,base.I32_extend8_s(L))
ah=kF
goto B
g1:kD=int32(*_u8(a,uint32(b)))
ah=kD*L
goto B
g0:kC=int32(*_u8(a,uint32(b)))
ah=kC-L
goto B
gZ:kB=int32(*_u8(a,uint32(b)))
ah=kB+L
goto B
gY:kA=int32(*_u8(a,uint32(b)))
ah=kA^L
goto B
gX:kz=int32(*_u8(a,uint32(b)))
ah=kz|L
goto B
}
func Fn2847(m*base.Module,l0 int32){a:=m.M
var b,o,i,aj,ak,al,am,an,ao,ap,aq,g,n,ar,as,at int32
var au,av,aw,ax,ay,az,aA,aB,aC,p,aD,aE,aF,aG,aH,aI int32
var aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX,aY int32
var aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba,bb,bc,bd,be int32
var bf,bg,bh,bi,bj,bk,bl,bm,bn,bo,bp,bq,br,bs,bt,bu int32
var bv,bw,bx,by,bz,bA,bB,bC,bD,bE,bF,bG,bH,bI,bJ,bK int32
var bL,bM,bN,bO,bP,bQ,bR,fr,fs,ft,fu,fv,fw,fx,fy,fz int32
var fA,fB,fC,fD,fE,fF,fG,fH,fI,fJ,fK,fL,fM,fN,fO,fP int32
var fQ,fR,fS,fT,fU,fV,fW,fX,fY,fZ,f0,q,f1,af,bS,f2 int32
var f3,f4,f5,f6,f7,f8,f9,ga,gb,gc,h,r,gd,bT,c,ge int32
var gf,gg,gh,gi,gj,s,bU,gk,j3,gl,t,bV,bW,u,bX,gm int32
var gn,v,gp,bY,gq,w,bZ,gr,x,b0,gs,j4,y,b1,z,b2 int32
var b3,b4,b5,b6,b7,b8,b9,ca,cb,cc,cd,ce,cf,cg,gt,ch int32
var gu,ci,cj,ck,cl,gv,cm,gw,cn,co,cp,cq,gx,cr,gy,cs int32
var gz,ct,cu,cv,gA,gB,cw,cx,cy,gC,cz,gD,cA,gE,gF,gG int32
var cB,gH,cC,cD,gI,cE,gJ,cF,cG,cH,gK,cI,gL,cJ,gM,gN int32
var cK,gO,gP,gQ,gR,gS,gT,gU,gV,gW,gX,gY,gZ,g0,g1,g2 int32
var g3,g4,g5,g6,g7,g8,g9,ha,hb,hc,hd,he,hf,A,hg,ag int32
var cL,hh,hi,hj,hk,hl,hm,hn,ho,j,B,hp,cM,d,hq,hr int32
var hs,ht,C,cN,hu,j5,D,cO,hv,E,cP,cQ,hw,hx,F,hy int32
var cR,hz,G,cS,hA,H,cT,hB,j6,I,cU,cV,J,cW,cX,cY int32
var hC,cZ,c0,c1,c2,c3,c4,c5,c6,c7,c8,hD,c9,hE,da,db int32
var hF,dc,hG,dd,de,df,dg,dh,di,dj,hH,dk,hI,dl,hJ,dm int32
var dn,do,hK,hL,dp,dq,dr,hM,ds,dt,hN,hO,hP,hQ,du,hR int32
var dv,dw,hS,dx,hT,dy,hU,hV,dz,dA,dB,hW,dC,hX,dD,hY int32
var hZ,h0,h1,h2,h3,h4,h5,h6,h7,h8,h9,ia,ib,ic,id,ie int32
var ig,ih,ii,ij,ik,il,im,in,io,ip,iq,K,ir,ah,dE,is int32
var it,iu,iv,iw,ix,iy,iz,k,L,iA,dF,e,iB,iC,iD,iE int32
var N,dG,iF,j7,iG,O,dH,dI,P,dJ,iH,iI,Q,iJ,dK,iK int32
var R,dL,iL,S,dM,iM,j8,T,dN,U,dO,dP,dQ,dR,dS,dT int32
var dU,dV,dW,dX,dY,dZ,d0,d1,d2,d3,iN,d4,iO,d5,d6,iP int32
var d7,d8,d9,ea,eb,ec,ed,iQ,ee,iR,ef,eg,eh,iS,ei,iT int32
var iU,ej,ek,el,iV,em,iW,en,iX,iY,iZ,eo,i0,ep,eq,i1 int32
var er,i2,es,i3,et,eu,ev,i4,ew,i5,i6,ex,i7,i8,i9,ja int32
var jb,jc,jd,je,jf,jg,jh,ji,jj,jk,jl,jm,jn,jo,jp,jq int32
var jr,js,jt,ju,jv,jw,jx,jy,V,jz,ai,ey,jA,jB,jC,jD int32
var jE,jF,jG,jH,l,W,jI,ez,f,jJ,jK,jL,jM,X,eA,jN int32
var j9,jO,Y,eB,eC,Z,eD,jP,jQ,aa,jR,eE,jS,ab,eF,jT int32
var ac,eG,jU,ka,eH,eI,ad,eJ,eK,eL,eM,eN,eO,ae,eP,eQ int32
var jV,eR,jW,eS,eT,jX,eU,jY,eV,eW,eX,eY,eZ,e0,e1,e2 int32
var jZ,e3,e4,j0,e5,j1,e6,e7,e8,e9,fa,fb,fc,fd,fe,ff int32
var fg,fh,j2,fi,fj,fk,fl,fm,fn,fo,fp,fq,kb int32
b=0
i=b
ak=b
am=b
ao=b
aq=b
n=21261344
as=b
au=b
aw=b
ay=b
aA=b
aC=b
aD=b
aF=b
aH=b
aJ=b
aL=b
aN=b
aP=b
aR=b
aT=b
aV=b
aX=b
aZ=b
a1=b
a3=b
a5=b
a7=b
a9=b
bb=b
bd=b
bf=b
bh=b
bj=b
bl=b
bn=b
bp=b
br=b
bt=b
bv=b
bx=b
bz=b
bB=b
bD=b
bF=b
bH=b
bJ=b
bL=b
bN=b
bP=b
bR=b
o=i
aj=ak
al=am
an=ao
ap=aq
g=n
ar=as
at=au
av=aw
ax=ay
az=aA
aB=aC
p=aD
aE=aF
aG=aH
aI=aJ
aK=aL
aM=aN
aO=aP
aQ=aR
aS=aT
aU=aV
aW=aX
aY=aZ
a0=a1
a2=a3
a4=a5
a6=a7
a8=a9
ba=bb
bc=bd
be=bf
bg=bh
bi=bj
bk=bl
bm=bn
bo=bp
bq=br
bs=bt
bu=bv
bw=bx
by=bz
bA=bB
bC=bD
bE=bF
bG=bH
bI=bJ
bK=bL
bM=bN
bO=bP
bQ=bR
for{switch o{case 0:fr= *_i32(a,uint32(l0)+196)
fs= *_i32(a,uint32(l0)+156)
ft= *_i32(a,uint32(l0)+116)
fu= *_i32(a,uint32(l0)+76)
fv= *_i32(a,uint32(l0)+36)
fw= *_i32(a,uint32(l0)+188)
fx= *_i32(a,uint32(l0)+108)
fy= *_i32(a,uint32(l0)+68)
fz= *_i32(a,uint32(l0)+28)
fA= *_i32(a,uint32(l0)+168)
fB= *_i32(a,uint32(l0)+128)
fC= *_i32(a,uint32(l0)+88)
fD= *_i32(a,uint32(l0)+8)
fE= *_i32(a,uint32(l0)+176)
fF= *_i32(a,uint32(l0)+136)
fG= *_i32(a,uint32(l0)+96)
fH= *_i32(a,uint32(l0)+56)
fI= *_i32(a,uint32(l0)+16)
fJ= *_i32(a,uint32(l0)+148)
fK= *_i32(a,uint32(l0)+164)
fL= *_i32(a,uint32(l0)+124)
fM= *_i32(a,uint32(l0)+84)
fN= *_i32(a,uint32(l0)+44)
fO= *_i32(a,uint32(l0)+4)
fP= *_i32(a,uint32(l0)+184)
fQ= *_i32(a,uint32(l0)+144)
fR= *_i32(a,uint32(l0)+104)
fS= *_i32(a,uint32(l0)+64)
fT= *_i32(a,uint32(l0)+24)
fU=fP^(fQ^(fR^(fS^fT)))
fV= *_i32(a,uint32(l0)+172)
fW= *_i32(a,uint32(l0)+132)
fX= *_i32(a,uint32(l0)+92)
fY= *_i32(a,uint32(l0)+52)
fZ= *_i32(a,uint32(l0)+12)
f0=fV^(fW^(fX^(fY^fZ)))
q=fU^f0
f1= *_i32(a,uint32(l0)+100)
af=22
bS=base.I32_rotl(q^f1,af)
f2= *_i32(a,uint32(l0)+160)
f3= *_i32(a,uint32(l0)+120)
f4= *_i32(a,uint32(l0)+80)
f5= *_i32(a,uint32(l0)+40)
f6= *_i32(a,uint32(l0))
f7=f2^(f3^(f4^(f5^f6)))
f8= *_i32(a,uint32(l0)+180)
f9= *_i32(a,uint32(l0)+140)
ga= *_i32(a,uint32(l0)+60)
gb= *_i32(a,uint32(l0)+20)
gc=f8^(f9^(ga^gb^f1))
h=1
r=f7^base.I32_rotl(gc,h)
gd= *_i32(a,uint32(l0)+48)
bT=base.I32_rotl(r^gd,af)
c= -1
ge= *_i32(a,uint32(l0)+192)
gf= *_i32(a,uint32(l0)+152)
gg= *_i32(a,uint32(l0)+112)
gh= *_i32(a,uint32(l0)+72)
gi= *_i32(a,uint32(l0)+32)
gj=ge^(gf^(gg^(gh^gi)))
s=gj^base.I32_rotl(f0,h)
bU=f6^s
gk=bS&(bT^c)^bU
*_i32(a,uint32(l0))=gk
j3= *_i32(a,uint32(g))
gl=fK^(fL^(fM^(fO^fN)))
t=fU^base.I32_rotl(gl,h)
bV=7
bW=base.I32_rotl(ge^t,bV)
*_i32(a,uint32(l0)+192)=bW^bT&(bU^c)
u=gc^gj
bX=base.I32_rotl(fJ^u,int32(11))
*_i32(a,uint32(l0)+148)=bU&(bW^c)^bX
*_i32(a,uint32(l0)+100)=bW&(bX^c)^bS
*_i32(a,uint32(l0)+48)=bX&(bS^c)^bT
gm=fA^(fB^(fC^(fD^gd)))
gn=fw^(fJ^(fx^(fz^fy)))
v=gm^base.I32_rotl(gn,h)
gp=21
bY=base.I32_rotl(fG^v,gp)
gq=fE^(fF^(fG^(fI^fH)))
w=gl^gq
bZ=base.I32_rotl(fY^w,af)
gr=fr^(fs^(ft^(fu^fv)))
x=gm^gr
b0=fO^x
gs=bY&(bZ^c)^b0
*_i32(a,uint32(l0)+4)=gs
*_i32(a,uint32(l0))=gk^j3
j4= *_i32(a,uint32(g)+4)
y=gn^f7
b1=base.I32_rotl(fr^y,bV)
*_i32(a,uint32(l0)+196)=b1^bZ&(b0^c)
z=gq^base.I32_rotl(gr,h)
b2=10
b3=base.I32_rotl(fQ^z,b2)
*_i32(a,uint32(l0)+144)=b3^b0&(b1^c)
*_i32(a,uint32(l0)+96)=b1&(b3^c)^bY
*_i32(a,uint32(l0)+52)=b3&(bY^c)^bZ
b4=base.I32_rotl(x^fM,int32(2))
b5=31
b6=base.I32_rotl(q^f8,b5)
b7=base.I32_rotl(w^fW,int32(23))
*_i32(a,uint32(l0)+180)=b4^b6&(b7^c)
b8=base.I32_rotl(t^gh,b2)
*_i32(a,uint32(l0)+132)=b8^b7&(b4^c)
b9=14
ca=base.I32_rotl(z^fT,b9)
*_i32(a,uint32(l0)+84)=b4&(b8^c)^ca
cb=base.I32_rotl(s^f4,h)
cc=base.I32_rotl(v^fE,int32(30))
cd=base.I32_rotl(r^fB,af)
*_i32(a,uint32(l0)+176)=cb^cc&(cd^c)
ce=base.I32_rotl(y^fu,b2)
*_i32(a,uint32(l0)+128)=ce^cd&(cb^c)
cf=base.I32_rotl(u^fz,b9)
*_i32(a,uint32(l0)+80)=cf^cb&(ce^c)
*_i32(a,uint32(l0)+72)=b8&(ca^c)^b6
*_i32(a,uint32(l0)+24)=ca&(b6^c)^b7
cg=base.I32_rotl(w^fZ,h)
gt=13
ch=base.I32_rotl(u^fx,gt)
gu=3
ci=base.I32_rotl(v^fH,gu)
*_i32(a,uint32(l0)+160)=cg^ch&(ci^c)
*_i32(a,uint32(l0)+76)=cc^ce&(cf^c)
*_i32(a,uint32(l0)+28)=cf&(cc^c)^cd
cj=r^fD
ck=base.I32_rotl(z^fR,int32(12))
cl=base.I32_rotl(q^ga,gu)
*_i32(a,uint32(l0)+164)=cj^ck&(cl^c)
gv=9
cm=base.I32_rotl(s^f2,gv)
*_i32(a,uint32(l0)+152)=cm^ci&(cg^c)
gw=4
cn=base.I32_rotl(t^gf,gw)
*_i32(a,uint32(l0)+108)=cn^cg&(cm^c)
*_i32(a,uint32(l0)+56)=cm&(cn^c)^ch
*_i32(a,uint32(l0)+12)=cn&(ch^c)^ci
*_i32(a,uint32(l0)+4)=j4^gs
co=base.I32_rotl(x^fK,gv)
*_i32(a,uint32(l0)+156)=co^cl&(cj^c)
cp=base.I32_rotl(y^fs,gw)
*_i32(a,uint32(l0)+104)=cp^cj&(co^c)
*_i32(a,uint32(l0)+60)=co&(cp^c)^ck
*_i32(a,uint32(l0)+8)=cl^cp&(ck^c)
cq=base.I32_rotl(y^fv,b9)
gx=5
cr=base.I32_rotl(r^fC,gx)
gy=18
cs=base.I32_rotl(s^f5,gy)
*_i32(a,uint32(l0)+40)=cq^cr&(cs^c)
gz=8
ct=base.I32_rotl(q^f9,gz)
*_i32(a,uint32(l0)+88)=ct&(cr^c)^cs
cu=28
cv=base.I32_rotl(z^fP,cu)
*_i32(a,uint32(l0)+140)=cv&(ct^c)^cr
gA=ct^cq&(cv^c)
*_i32(a,uint32(l0)+184)=gA
gB=cv^cs&(cq^c)
*_i32(a,uint32(l0)+36)=gB
cw=base.I32_rotl(t^gi,gt)
cx=base.I32_rotl(w^fX,gx)
cy=base.I32_rotl(x^fN,gy)
gC=cw^cx&(cy^c)
*_i32(a,uint32(l0)+44)=gC
cz=base.I32_rotl(v^fF,bV)
gD=cz&(cx^c)^cy
*_i32(a,uint32(l0)+92)=gD
cA=base.I32_rotl(u^fw,cu)
gE=cA&(cz^c)^cx
*_i32(a,uint32(l0)+136)=gE
gF=cw&(cA^c)^cz
*_i32(a,uint32(l0)+188)=gF
gG=cy&(cw^c)^cA
*_i32(a,uint32(l0)+32)=gG
cB=base.I32_rotl(v^fI,b5)
gH=20
cC=base.I32_rotl(y^ft,gH)
cD=base.I32_rotl(u^fy,cu)
gI=cB^cC&(cD^c)
*_i32(a,uint32(l0)+124)=gI
cE=base.I32_rotl(x^fL,gp)
gJ=cE&(cC^c)^cD
*_i32(a,uint32(l0)+168)=gJ
cF=base.I32_rotl(z^fS,int32(27))
cG=base.I32_rotl(s^f3,gH)
cH=base.I32_rotl(t^gg,int32(19))
gK=cF^cG&(cH^c)
*_i32(a,uint32(l0)+172)=gK
cI=base.I32_rotl(q^gb,b5)
gL=cI^cH&(cF^c)
*_i32(a,uint32(l0)+120)=gL
cJ=base.I32_rotl(r^fA,h)
gM=cJ^cD&(cB^c)
*_i32(a,uint32(l0)+116)=gM
*_i32(a,uint32(l0)+68)=cB&(cJ^c)^cE
gN=cC^cJ&(cE^c)
*_i32(a,uint32(l0)+16)=gN
cK=base.I32_rotl(w^fV,h)
gO=cK^cF&(cI^c)
*_i32(a,uint32(l0)+112)=gO
gP=cI&(cK^c)^cG
*_i32(a,uint32(l0)+64)=gP
gQ=cH^cK&(cG^c)
*_i32(a,uint32(l0)+20)=gQ
i=h
n=g+gz
as=gO
au=gN
aH=gG
aJ=gB
aR=gE
aT=gL
a7=gD
a9=gK
bb=gI
bd=gC
bf=gP
bp=gM
br=gJ
bt=gQ
bv=gF
bx=gA
o=i
g=n
ar=as
at=au
aG=aH
aI=aJ
aQ=aR
aS=aT
a6=a7
a8=a9
ba=bb
bc=bd
be=bf
bo=bp
bq=br
bs=bt
bu=bv
bw=bx
continue
case 1:gR= *_i32(a,uint32(l0)+156)
gS= *_i32(a,uint32(l0)+76)
gT= *_i32(a,uint32(l0)+196)
gU= *_i32(a,uint32(l0)+104)
gV= *_i32(a,uint32(l0)+28)
gW= *_i32(a,uint32(l0)+144)
gX= *_i32(a,uint32(l0)+88)
gY= *_i32(a,uint32(l0)+12)
gZ= *_i32(a,uint32(l0)+48)
g0= *_i32(a,uint32(l0)+140)
g1= *_i32(a,uint32(l0)+56)
g2= *_i32(a,uint32(l0)+180)
g3= *_i32(a,uint32(l0)+100)
g4= *_i32(a,uint32(l0)+164)
g5= *_i32(a,uint32(l0)+80)
g6= *_i32(a,uint32(l0)+4)
g7= *_i32(a,uint32(l0)+68)
g8= *_i32(a,uint32(l0)+108)
g9= *_i32(a,uint32(l0)+24)
ha= *_i32(a,uint32(l0)+148)
hb=g7^(g8^(g9^ha)^bw)
hc= *_i32(a,uint32(l0)+8)
hd= *_i32(a,uint32(l0)+128)
he= *_i32(a,uint32(l0)+52)
hf=hc^(hd^he)^a6^a8
A=hb^hf
hg= *_i32(a,uint32(l0)+60)
ag=22
cL=base.I32_rotl(A^hg,ag)
hh= *_i32(a,uint32(l0)+40)
hi= *_i32(a,uint32(l0)+160)
hj= *_i32(a,uint32(l0)+84)
hk= *_i32(a,uint32(l0))
hl=hh^(hi^(hj^hk))^ba
hm= *_i32(a,uint32(l0)+176)
hn= *_i32(a,uint32(l0)+96)
ho=hm^hn^hg^aQ^bs
j=1
B=hl^base.I32_rotl(ho,j)
hp= *_i32(a,uint32(l0)+132)
cM=base.I32_rotl(B^hp,ag)
d= -1
hq= *_i32(a,uint32(l0)+152)
hr= *_i32(a,uint32(l0)+72)
hs= *_i32(a,uint32(l0)+192)
ht=hq^(hr^hs)^aI^bo
C=ht^base.I32_rotl(hf,j)
cN=hk^C
hu=cL&(cM^d)^cN
*_i32(a,uint32(l0))=hu
j5= *_i32(a,uint32(g))
D=ho^ht
cO=base.I32_rotl(bu^D,int32(11))
*_i32(a,uint32(l0)+132)=cO&(cL^d)^cM
hv=g4^(g6^g5)^bc^aS
E=hb^base.I32_rotl(hv,j)
cP=7
cQ=base.I32_rotl(E^bo,cP)
*_i32(a,uint32(l0)+188)=cN&(cQ^d)^cO
*_i32(a,uint32(l0)+60)=cQ&(cO^d)^cL
*_i32(a,uint32(l0)+116)=cQ^cM&(cN^d)
hw=gX^(gY^(hp^gZ))^bq
hx=gU^(gW^gV)^bu^be
F=hw^base.I32_rotl(hx,j)
hy=21
cR=base.I32_rotl(g1^F,hy)
hz=g0^(g1^(g2^g3))^at
G=hv^hz
cS=base.I32_rotl(hd^G,ag)
hA=gR^(gS^gT)^aG^ar
H=hw^hA
cT=g6^H
hB=cR&(cS^d)^cT
*_i32(a,uint32(l0)+4)=hB
*_i32(a,uint32(l0))=hu^j5
j6= *_i32(a,uint32(g)+4)
I=hz^base.I32_rotl(hA,j)
cU=10
cV=base.I32_rotl(bw^I,cU)
*_i32(a,uint32(l0)+128)=cV&(cR^d)^cS
J=hl^hx
cW=base.I32_rotl(J^ar,cP)
*_i32(a,uint32(l0)+184)=cV^cT&(cW^d)
*_i32(a,uint32(l0)+56)=cW&(cV^d)^cR
cX=14
cY=base.I32_rotl(I^ha,cX)
hC=2
cZ=base.I32_rotl(H^g4,hC)
c0=base.I32_rotl(E^hr,cU)
*_i32(a,uint32(l0)+164)=cY^cZ&(c0^d)
*_i32(a,uint32(l0)+112)=cW^cS&(cT^d)
c1=base.I32_rotl(G^a6,int32(23))
*_i32(a,uint32(l0)+92)=c0^c1&(cZ^d)
c2=31
c3=base.I32_rotl(A^bs,c2)
*_i32(a,uint32(l0)+148)=cY&(c3^d)^c1
*_i32(a,uint32(l0)+20)=c3&(c1^d)^cZ
c4=base.I32_rotl(D^gW,cX)
c5=base.I32_rotl(C^hi,j)
c6=base.I32_rotl(J^gS,cU)
*_i32(a,uint32(l0)+160)=c4^c5&(c6^d)
*_i32(a,uint32(l0)+72)=c0&(cY^d)^c3
c7=base.I32_rotl(B^gX,ag)
*_i32(a,uint32(l0)+88)=c6^c7&(c5^d)
c8=base.I32_rotl(F^at,int32(30))
*_i32(a,uint32(l0)+144)=c4&(c8^d)^c7
*_i32(a,uint32(l0)+16)=c8&(c7^d)^c5
hD=13
c9=base.I32_rotl(D^gU,hD)
hE=3
da=base.I32_rotl(F^g2,hE)
db=base.I32_rotl(G^he,j)
*_i32(a,uint32(l0)+124)=c9&(da^d)^db
*_i32(a,uint32(l0)+76)=c8^c6&(c4^d)
hF=9
dc=base.I32_rotl(C^ba,hF)
hG=4
dd=base.I32_rotl(E^aI,hG)
*_i32(a,uint32(l0)+180)=dc&(dd^d)^c9
*_i32(a,uint32(l0)+52)=dd&(c9^d)^da
*_i32(a,uint32(l0)+104)=dd^db&(dc^d)
*_i32(a,uint32(l0)+4)=j6^hB
de=B^gZ
df=base.I32_rotl(I^g8,int32(12))
dg=base.I32_rotl(A^hm,hE)
*_i32(a,uint32(l0)+120)=de^df&(dg^d)
*_i32(a,uint32(l0)+36)=da&(db^d)^dc
dh=base.I32_rotl(J^aG,hG)
*_i32(a,uint32(l0)+48)=dg^dh&(df^d)
di=base.I32_rotl(H^aS,hF)
*_i32(a,uint32(l0)+176)=di&(dh^d)^df
*_i32(a,uint32(l0)+108)=dh^de&(di^d)
dj=base.I32_rotl(J^gT,cX)
hH=5
dk=base.I32_rotl(B^gY,hH)
hI=18
dl=base.I32_rotl(C^hj,hI)
*_i32(a,uint32(l0)+84)=dj^dk&(dl^d)
*_i32(a,uint32(l0)+32)=dg&(de^d)^di
hJ=8
dm=base.I32_rotl(A^aQ,hJ)
*_i32(a,uint32(l0)+12)=dm&(dk^d)^dl
dn=28
do=base.I32_rotl(I^g7,dn)
*_i32(a,uint32(l0)+136)=do&(dm^d)^dk
hK=dm^dj&(do^d)
*_i32(a,uint32(l0)+68)=hK
hL=do^dl&(dj^d)
*_i32(a,uint32(l0)+196)=hL
dp=base.I32_rotl(G^hc,hH)
dq=base.I32_rotl(D^be,dn)
dr=base.I32_rotl(F^g0,cP)
hM=dp^dq&(dr^d)
*_i32(a,uint32(l0)+140)=hM
ds=base.I32_rotl(E^hs,hD)
dt=base.I32_rotl(H^g5,hI)
hN=ds^dp&(dt^d)
*_i32(a,uint32(l0)+80)=hN
hO=dr&(dp^d)^dt
*_i32(a,uint32(l0)+8)=hO
hP=ds&(dq^d)^dr
*_i32(a,uint32(l0)+64)=hP
hQ=dt&(ds^d)^dq
*_i32(a,uint32(l0)+192)=hQ
du=base.I32_rotl(F^g3,c2)
hR=20
dv=base.I32_rotl(J^gR,hR)
dw=base.I32_rotl(D^gV,dn)
hS=du^dv&(dw^d)
*_i32(a,uint32(l0)+44)=hS
dx=base.I32_rotl(H^bc,hy)
hT=dx&(dv^d)^dw
*_i32(a,uint32(l0)+168)=hT
dy=base.I32_rotl(B^bq,j)
hU=dv^dy&(dx^d)
*_i32(a,uint32(l0)+100)=hU
hV=dw&(du^d)^dy
*_i32(a,uint32(l0)+156)=hV
*_i32(a,uint32(l0)+28)=du&(dy^d)^dx
dz=base.I32_rotl(I^g9,int32(27))
dA=base.I32_rotl(C^hh,hR)
dB=base.I32_rotl(E^hq,int32(19))
hW=dz^dA&(dB^d)
*_i32(a,uint32(l0)+172)=hW
dC=base.I32_rotl(A^hn,c2)
hX=dC^dB&(dz^d)
*_i32(a,uint32(l0)+40)=hX
dD=base.I32_rotl(G^a8,j)
hY=dB^dD&(dA^d)
*_i32(a,uint32(l0)+96)=hY
hZ=dz&(dC^d)^dD
*_i32(a,uint32(l0)+152)=hZ
h0=dC&(dD^d)^dA
*_i32(a,uint32(l0)+24)=h0
i=hC
ak=hO
am=hT
n=g+hJ
aw=hL
ay=hV
aF=h0
aN=hK
aV=hQ
aX=hN
bh=hU
bj=hM
bl=hS
bz=hZ
bB=hW
bD=hY
bF=hX
bH=hP
o=i
aj=ak
al=am
g=n
av=aw
ax=ay
aE=aF
aM=aN
aU=aV
aW=aX
bg=bh
bi=bj
bk=bl
by=bz
bA=bB
bC=bD
bE=bF
bG=bH
continue
case 2:h1= *_i32(a,uint32(l0)+32)
h2= *_i32(a,uint32(l0)+76)
h3= *_i32(a,uint32(l0)+112)
h4= *_i32(a,uint32(l0)+108)
h5= *_i32(a,uint32(l0)+144)
h6= *_i32(a,uint32(l0)+184)
h7= *_i32(a,uint32(l0)+12)
h8= *_i32(a,uint32(l0)+52)
h9= *_i32(a,uint32(l0)+132)
ia= *_i32(a,uint32(l0)+136)
ib= *_i32(a,uint32(l0)+180)
ic= *_i32(a,uint32(l0)+20)
id= *_i32(a,uint32(l0)+60)
ie= *_i32(a,uint32(l0)+120)
ig= *_i32(a,uint32(l0)+160)
ih= *_i32(a,uint32(l0)+4)
ii= *_i32(a,uint32(l0)+28)
ij= *_i32(a,uint32(l0)+104)
ik= *_i32(a,uint32(l0)+148)
il= *_i32(a,uint32(l0)+188)
im=ii^(ij^(ik^il)^aM)
in= *_i32(a,uint32(l0)+48)
io= *_i32(a,uint32(l0)+88)
ip= *_i32(a,uint32(l0)+128)
iq=in^(io^ip)^aj^bA
K=im^iq
ir= *_i32(a,uint32(l0)+176)
ah=22
dE=base.I32_rotl(K^ir,ah)
is= *_i32(a,uint32(l0)+84)
it= *_i32(a,uint32(l0)+124)
iu= *_i32(a,uint32(l0)+164)
iv= *_i32(a,uint32(l0))
iw=is^(it^(iu^iv))^bk
ix= *_i32(a,uint32(l0)+16)
iy= *_i32(a,uint32(l0)+56)
iz=ix^iy^ir^bi^bC
k=1
L=iw^base.I32_rotl(iz,k)
iA= *_i32(a,uint32(l0)+92)
dF=base.I32_rotl(L^iA,ah)
e= -1
iB= *_i32(a,uint32(l0)+36)
iC= *_i32(a,uint32(l0)+72)
iD= *_i32(a,uint32(l0)+116)
iE=iB^(iC^iD)^av^ax
N=iE^base.I32_rotl(iq,k)
dG=iv^N
iF=dE&(dF^e)^dG
*_i32(a,uint32(l0))=iF
j7= *_i32(a,uint32(g))
iG=ie^(ih^ig)^aW^bE
O=im^base.I32_rotl(iG,k)
dH=7
dI=base.I32_rotl(O^ax,dH)
P=iE^iz
dJ=base.I32_rotl(bG^P,int32(11))
*_i32(a,uint32(l0)+176)=dI&(dJ^e)^dE
*_i32(a,uint32(l0)+92)=dJ&(dE^e)^dF
*_i32(a,uint32(l0)+156)=dI^dF&(dG^e)
*_i32(a,uint32(l0)+64)=dG&(dI^e)^dJ
iH=h7^(h8^(iA^h9))^al
iI=h4^(h6^h5)^bG^aE
Q=iH^base.I32_rotl(iI,k)
iJ=21
dK=base.I32_rotl(ib^Q,iJ)
iK=ia^(ib^(ic^id))^bg
R=iG^iK
dL=base.I32_rotl(io^R,ah)
iL=h1^(h2^h3)^aU^by
S=iH^iL
dM=ih^S
iM=dK&(dL^e)^dM
*_i32(a,uint32(l0)+4)=iM
*_i32(a,uint32(l0))=iF^j7
j8= *_i32(a,uint32(g)+4)
T=iI^iw
dN=base.I32_rotl(T^by,dH)
U=iK^base.I32_rotl(iL,k)
dO=10
dP=base.I32_rotl(aM^U,dO)
*_i32(a,uint32(l0)+180)=dN&(dP^e)^dK
*_i32(a,uint32(l0)+88)=dP&(dK^e)^dL
*_i32(a,uint32(l0)+152)=dN^dL&(dM^e)
*_i32(a,uint32(l0)+68)=dP^dM&(dN^e)
dQ=14
dR=base.I32_rotl(U^il,dQ)
dS=base.I32_rotl(S^ie,int32(2))
dT=base.I32_rotl(O^iC,dO)
*_i32(a,uint32(l0)+120)=dR^dS&(dT^e)
dU=base.I32_rotl(R^aj,int32(23))
dV=31
dW=base.I32_rotl(K^bC,dV)
*_i32(a,uint32(l0)+188)=dU^dR&(dW^e)
*_i32(a,uint32(l0)+96)=dW&(dU^e)^dS
*_i32(a,uint32(l0)+8)=dT^dU&(dS^e)
dX=base.I32_rotl(P^h6,dQ)
dY=base.I32_rotl(N^it,k)
dZ=base.I32_rotl(T^h2,dO)
*_i32(a,uint32(l0)+124)=dX^dY&(dZ^e)
*_i32(a,uint32(l0)+72)=dT&(dR^e)^dW
d0=base.I32_rotl(h7^L,ah)
d1=base.I32_rotl(Q^bg,int32(30))
*_i32(a,uint32(l0)+184)=d0^dX&(d1^e)
*_i32(a,uint32(l0)+100)=d1&(d0^e)^dY
*_i32(a,uint32(l0)+12)=dZ^d0&(dY^e)
*_i32(a,uint32(l0)+76)=d1^dZ&(dX^e)
d2=3
d3=base.I32_rotl(Q^ic,d2)
iN=4
d4=base.I32_rotl(O^av,iN)
iO=13
d5=base.I32_rotl(P^h4,iO)
*_i32(a,uint32(l0)+128)=d3^d4&(d5^e)
d6=base.I32_rotl(R^ip,k)
*_i32(a,uint32(l0)+44)=d6^d5&(d3^e)
iP=9
d7=base.I32_rotl(N^bk,iP)
*_i32(a,uint32(l0)+196)=d3&(d6^e)^d7
*_i32(a,uint32(l0)+108)=d4^d6&(d7^e)
*_i32(a,uint32(l0)+20)=d7&(d4^e)^d5
*_i32(a,uint32(l0)+4)=j8^iM
d8=base.I32_rotl(K^ix,d2)
d9=base.I32_rotl(T^aU,iN)
ea=base.I32_rotl(U^ij,int32(12))
*_i32(a,uint32(l0)+132)=d8^d9&(ea^e)
eb=L^h9
*_i32(a,uint32(l0)+40)=eb^ea&(d8^e)
ec=base.I32_rotl(S^bE,iP)
*_i32(a,uint32(l0)+16)=ec&(d9^e)^ea
*_i32(a,uint32(l0)+104)=d9^eb&(ec^e)
*_i32(a,uint32(l0)+192)=d8&(eb^e)^ec
ed=base.I32_rotl(T^h3,dQ)
iQ=5
ee=base.I32_rotl(L^h8,iQ)
iR=18
ef=base.I32_rotl(N^iu,iR)
*_i32(a,uint32(l0)+164)=ed^ee&(ef^e)
eg=28
eh=base.I32_rotl(U^ii,eg)
iS=8
ei=base.I32_rotl(K^bi,iS)
*_i32(a,uint32(l0)+140)=eh&(ei^e)^ee
*_i32(a,uint32(l0)+52)=ei&(ee^e)^ef
iT=ei^ed&(eh^e)
*_i32(a,uint32(l0)+28)=iT
iU=eh^ef&(ed^e)
*_i32(a,uint32(l0)+112)=iU
ej=base.I32_rotl(O^iD,iO)
ek=base.I32_rotl(R^in,iQ)
el=base.I32_rotl(S^ig,iR)
iV=ej^ek&(el^e)
*_i32(a,uint32(l0)+160)=iV
em=base.I32_rotl(Q^ia,dH)
iW=em&(ek^e)^el
*_i32(a,uint32(l0)+48)=iW
en=base.I32_rotl(P^aE,eg)
iX=en&(em^e)^ek
*_i32(a,uint32(l0)+136)=iX
iY=ej&(en^e)^em
*_i32(a,uint32(l0)+24)=iY
iZ=el&(ej^e)^en
*_i32(a,uint32(l0)+116)=iZ
eo=base.I32_rotl(Q^id,dV)
i0=20
ep=base.I32_rotl(T^h1,i0)
eq=base.I32_rotl(P^h5,eg)
i1=eo^ep&(eq^e)
*_i32(a,uint32(l0)+80)=i1
er=base.I32_rotl(S^aW,iJ)
i2=er&(ep^e)^eq
*_i32(a,uint32(l0)+168)=i2
es=base.I32_rotl(al^L,k)
i3=ep^es&(er^e)
*_i32(a,uint32(l0)+60)=i3
*_i32(a,uint32(l0)+144)=eo&(es^e)^er
et=base.I32_rotl(ik^U,int32(27))
eu=base.I32_rotl(N^is,i0)
ev=base.I32_rotl(O^iB,int32(19))
i4=et^eu&(ev^e)
*_i32(a,uint32(l0)+172)=i4
ew=base.I32_rotl(K^iy,dV)
i5=ew^ev&(et^e)
*_i32(a,uint32(l0)+84)=i5
i6=eq&(eo^e)^es
*_i32(a,uint32(l0)+32)=i6
ex=base.I32_rotl(R^bA,k)
i7=ew&(ex^e)^eu
*_i32(a,uint32(l0)+148)=i7
i8=ev^ex&(eu^e)
*_i32(a,uint32(l0)+56)=i8
i9=et&(ew^e)^ex
*_i32(a,uint32(l0)+36)=i9
i=d2
ao=iW
aq=i9
aA=iU
aC=iZ
aD=g+iS
aL=iY
aP=i7
aZ=i6
a1=i3
a3=iV
a5=iT
bn=i2
bJ=i4
bL=iX
bN=i8
bP=i1
bR=i5
o=i
an=ao
ap=aq
az=aA
aB=aC
p=aD
aK=aL
aO=aP
aY=aZ
a0=a1
a2=a3
a4=a5
bm=bn
bI=bJ
bK=bL
bM=bN
bO=bP
bQ=bR
continue
default:}
ja= *_i32(a,uint32(l0)+192)
jb= *_i32(a,uint32(l0)+76)
jc= *_i32(a,uint32(l0)+152)
jd= *_i32(a,uint32(l0)+104)
je= *_i32(a,uint32(l0)+184)
jf= *_i32(a,uint32(l0)+68)
jg= *_i32(a,uint32(l0)+52)
jh= *_i32(a,uint32(l0)+128)
ji= *_i32(a,uint32(l0)+92)
jj= *_i32(a,uint32(l0)+140)
jk= *_i32(a,uint32(l0)+20)
jl= *_i32(a,uint32(l0)+96)
jm= *_i32(a,uint32(l0)+176)
jn= *_i32(a,uint32(l0)+40)
jo= *_i32(a,uint32(l0)+124)
jp= *_i32(a,uint32(l0)+4)
jq= *_i32(a,uint32(l0)+144)
jr= *_i32(a,uint32(l0)+108)
js= *_i32(a,uint32(l0)+188)
jt= *_i32(a,uint32(l0)+64)
ju=jq^(jr^(js^jt)^a4)
jv= *_i32(a,uint32(l0)+132)
jw= *_i32(a,uint32(l0)+12)
jx= *_i32(a,uint32(l0)+88)
jy=jv^(jw^jx)^an^bI
V=ju^jy
jz= *_i32(a,uint32(l0)+16)
ai=22
ey=base.I32_rotl(V^jz,ai)
jA= *_i32(a,uint32(l0)+164)
jB= *_i32(a,uint32(l0)+44)
jC= *_i32(a,uint32(l0)+120)
jD= *_i32(a,uint32(l0))
jE=jA^(jB^(jC^jD))^bO
jF= *_i32(a,uint32(l0)+100)
jG= *_i32(a,uint32(l0)+180)
jH=jF^jG^jz^bK^bM
l=1
W=jE^base.I32_rotl(jH,l)
jI= *_i32(a,uint32(l0)+8)
ez=base.I32_rotl(W^jI,ai)
f= -1
jJ= *_i32(a,uint32(l0)+196)
jK= *_i32(a,uint32(l0)+72)
jL= *_i32(a,uint32(l0)+156)
jM=jJ^(jK^jL)^az^aY
X=jM^base.I32_rotl(jy,l)
eA=jD^X
jN=ey&(ez^f)^eA
*_i32(a,uint32(l0))=jN
j9= *_i32(a,uint32(p))
jO=jn^(jp^jo)^a2^bQ
Y=ju^base.I32_rotl(jO,l)
eB=7
eC=base.I32_rotl(Y^aY,eB)
*_i32(a,uint32(l0)+32)=eC^ez&(eA^f)
Z=jH^jM
eD=base.I32_rotl(aK^Z,int32(11))
*_i32(a,uint32(l0)+24)=eA&(eC^f)^eD
*_i32(a,uint32(l0)+16)=eC&(eD^f)^ey
*_i32(a,uint32(l0)+8)=eD&(ey^f)^ez
jP=jg^(jh^(ji^jI))^bm
jQ=jd^(jf^je)^aK^aO
aa=jP^base.I32_rotl(jQ,l)
jR=21
eE=base.I32_rotl(jk^aa,jR)
jS=jj^(jk^(jl^jm))^a0
ab=jO^jS
eF=base.I32_rotl(jw^ab,ai)
jT=ja^(jb^jc)^aB^ap
ac=jP^jT
eG=jp^ac
jU=eE&(eF^f)^eG
*_i32(a,uint32(l0)+4)=jU
*_i32(a,uint32(l0))=jN^j9
ka= *_i32(a,uint32(p)+4)
eH=10
eI=base.I32_rotl(Y^jK,eH)
ad=jS^base.I32_rotl(jT,l)
eJ=14
eK=base.I32_rotl(jt^ad,eJ)
eL=31
eM=base.I32_rotl(V^bM,eL)
*_i32(a,uint32(l0)+72)=eI&(eK^f)^eM
eN=base.I32_rotl(ab^an,int32(23))
*_i32(a,uint32(l0)+64)=eN^eK&(eM^f)
eO=base.I32_rotl(ac^jn,int32(2))
*_i32(a,uint32(l0)+56)=eO^eM&(eN^f)
*_i32(a,uint32(l0)+48)=eI^eN&(eO^f)
*_i32(a,uint32(l0)+40)=eO&(eI^f)^eK
ae=jE^jQ
eP=base.I32_rotl(ae^ap,eB)
*_i32(a,uint32(l0)+36)=eP^eF&(eG^f)
eQ=base.I32_rotl(ad^a4,eH)
*_i32(a,uint32(l0)+28)=eQ^eG&(eP^f)
*_i32(a,uint32(l0)+20)=eP&(eQ^f)^eE
*_i32(a,uint32(l0)+12)=eQ&(eE^f)^eF
jV=9
eR=base.I32_rotl(X^bO,jV)
jW=3
eS=base.I32_rotl(aa^jl,jW)
eT=base.I32_rotl(ab^jx,l)
*_i32(a,uint32(l0)+112)=eR^eS&(eT^f)
jX=4
eU=base.I32_rotl(Y^az,jX)
*_i32(a,uint32(l0)+104)=eU^eT&(eR^f)
jY=13
eV=base.I32_rotl(Z^jd,jY)
*_i32(a,uint32(l0)+96)=eV^eR&(eU^f)
*_i32(a,uint32(l0)+88)=eU&(eV^f)^eS
*_i32(a,uint32(l0)+80)=eV&(eS^f)^eT
eW=base.I32_rotl(aa^a0,int32(30))
eX=base.I32_rotl(ae^jb,eH)
eY=base.I32_rotl(Z^jf,eJ)
*_i32(a,uint32(l0)+76)=eW^eX&(eY^f)
eZ=base.I32_rotl(W^jg,ai)
*_i32(a,uint32(l0)+68)=eZ^eY&(eW^f)
e0=base.I32_rotl(X^jB,l)
*_i32(a,uint32(l0)+60)=eW&(eZ^f)^e0
*_i32(a,uint32(l0)+52)=eX^eZ&(e0^f)
*_i32(a,uint32(l0)+44)=e0&(eX^f)^eY
*_i32(a,uint32(l0)+4)=ka^jU
e1=28
e2=base.I32_rotl(ad^jq,e1)
jZ=18
e3=base.I32_rotl(X^jC,jZ)
e4=base.I32_rotl(ae^jc,eJ)
*_i32(a,uint32(l0)+152)=e2^e3&(e4^f)
j0=8
e5=base.I32_rotl(V^bK,j0)
*_i32(a,uint32(l0)+144)=e5^e4&(e2^f)
j1=5
e6=base.I32_rotl(W^jh,j1)
*_i32(a,uint32(l0)+136)=e2&(e5^f)^e6
*_i32(a,uint32(l0)+128)=e5&(e6^f)^e3
*_i32(a,uint32(l0)+120)=e4^e6&(e3^f)
e7=base.I32_rotl(ac^bQ,jV)
e8=base.I32_rotl(V^jF,jW)
e9=W^ji
*_i32(a,uint32(l0)+116)=e7^e8&(e9^f)
fa=base.I32_rotl(ae^aB,jX)
*_i32(a,uint32(l0)+108)=fa^e9&(e7^f)
fb=base.I32_rotl(ad^jr,int32(12))
*_i32(a,uint32(l0)+100)=e7&(fa^f)^fb
*_i32(a,uint32(l0)+92)=e8^fa&(fb^f)
*_i32(a,uint32(l0)+84)=fb&(e8^f)^e9
fc=base.I32_rotl(Y^jL,jY)
fd=base.I32_rotl(ab^jv,j1)
fe=base.I32_rotl(ac^jo,jZ)
*_i32(a,uint32(l0)+124)=fc^fd&(fe^f)
ff=base.I32_rotl(aa^jj,eB)
*_i32(a,uint32(l0)+132)=ff&(fd^f)^fe
fg=base.I32_rotl(Z^aO,e1)
*_i32(a,uint32(l0)+140)=fg&(ff^f)^fd
*_i32(a,uint32(l0)+148)=fc&(fg^f)^ff
*_i32(a,uint32(l0)+156)=fe&(fc^f)^fg
fh=base.I32_rotl(aa^jm,eL)
j2=20
fi=base.I32_rotl(ae^ja,j2)
fj=base.I32_rotl(Z^je,e1)
*_i32(a,uint32(l0)+160)=fh^fi&(fj^f)
fk=base.I32_rotl(ac^a2,jR)
*_i32(a,uint32(l0)+168)=fk&(fi^f)^fj
fl=base.I32_rotl(W^bm,l)
*_i32(a,uint32(l0)+176)=fi^fl&(fk^f)
*_i32(a,uint32(l0)+184)=fh&(fl^f)^fk
*_i32(a,uint32(l0)+192)=fj&(fh^f)^fl
fm=base.I32_rotl(ab^bI,l)
fn=base.I32_rotl(ad^js,int32(27))
fo=base.I32_rotl(V^jG,eL)
*_i32(a,uint32(l0)+196)=fm^fn&(fo^f)
fp=base.I32_rotl(X^jA,j2)
*_i32(a,uint32(l0)+188)=fp^fo&(fm^f)
fq=base.I32_rotl(Y^jJ,int32(19))
*_i32(a,uint32(l0)+180)=fq^fm&(fp^f)
*_i32(a,uint32(l0)+172)=fp&(fq^f)^fn
*_i32(a,uint32(l0)+164)=fq&(fn^f)^fo
kb= *_i32(a,uint32(p)+8)
if kb!=255{i=0
n=p+j0
o=i
g=n
continue
}
break
break
}
return
}
func Fn3530(m*base.Module,l0 int32,l1 int32){a:=m.M
var aj,gf,gg,gh,o,cK,gi,cL,gj,br,gk,gl,cM,cN,gm,cO int32
var cP,cQ,cR,gn,bs,ak,cS,bt,cT,cU,gp,aD,cV,O,gq,gr int32
var gs,gt,bu,aT,aE,u,b,gu,aU,gv,cW,gw,e,l,cX,gx int32
var al,gy,bv,gz,f,am,aV,gA,cY,v,gB,cZ,aW,gC,c0,c1 int32
var c2,bw,c3,c4,gD,gE,gF,gG,bx,aF,gH,gI,gJ,by,aX,gK int32
var c5,G,c6,gL,bz,aY,gM,c7,an,gN,bA,aZ,gO,c8,ao,gP int32
var aG,bB,a0,gQ,c9,P,da,db,bC,a1,gR,bD,bE,aH,ap,gS int32
var bF,gT,a2,bG,bH,a3,dc,aq,bI,a4,gU,dd,a5,aI,a6,gV int32
var gW,gX,gY,gZ,g0,g1,g2,g3,g4,g5,g6,g7,g8,g9,ha,hb int32
var hc,hd,he,hf,de,hg,hh,hi,hj,df,hk,hl,hm,aJ,dg,hn int32
var g,ho,hp,dh,hq,bJ,bK,hr,hs,ht,hu,w,hv,hw,di,hx int32
var hy,bL,hz,hA,dj,hB,hC,hD,hE,hF,hG,hH,hI,hJ,hK,dk int32
var y,hL,d,c,hM,hN,hO,hP,hQ,hR,ar,hS,hT,hU,hV,hW int32
var hX,p,hY,as,n,a7,a8,hZ,h0,h1,H,dl,h2,h3,bM,dm int32
var dn,h4,do,dp,h5,dq,h6,Q,dr,R,h7,bN,ds,dt,h8,du int32
var dv,h9,dw,ia,S,dx,dy,ib,ic,id,ie,ig,ih,ii,ij,ik int32
var dz,il,dA,im,bO,in,dB,dC,I,io,ip,iq,ir,is,it,dD int32
var dE,dF,dG,iu,T,dH,bP,dI,dJ,iv,dK,dL,iw,dM,ix,U int32
var dN,iy,iz,iA,iB,iC,iD,dO,aK,dP,bQ,iE,iF,dQ,a9,dR int32
var dS,dT,dU,bR,iG,ba,bS,dV,dW,iH,dX,dY,V,dZ,d0,d1 int32
var d2,d3,i,bb,J,d4,d5,iI,d6,d7,bT,bU,aL,bV,d8,bW int32
var iJ,iK,iL,bX,W,iM,iN,iO,iP,iQ,iR,iS,d9,ea,eb,ec int32
var iT,X,ed,bY,ee,ef,iU,eg,eh,iV,ei,iW,Y,ej,iX,iY int32
var at,iZ,i0,i1,i2,ek,i3,i4,el,i5,i6,bZ,i7,i8,i9,em int32
var en,eo,ja,jb,jc,jd,je,jf,jg,ep,jh,ji,eq,b0,jj,k int32
var jk,er,jl,jm,jn,jo,jp,b1,jq,jr,b2,Z,b3,z,x,b4 int32
var aM,au,js,q,jt,ju,jv,jw,jx,jy,jz,jA,jB,jC,jD,jE int32
var es,jF,jG,bc,b5,jH,jI,jJ,jK,jL,jM,et,jN,jO,jP,jQ int32
var aN,jR,jS,jT,jU,jV,jW,jX,jY,jZ,eu,j0,j1,bd,b6,j2 int32
var b7,ev,j3,be,b8,j4,j5,j6,j7,j8,j9,ew,ka,kb,kc,kd int32
var av,ex,ke,ey,kf,ez,kg,kh,aO,A,aa,ab,ki,eA,bf,kj int32
var kk,kl,eB,aP,b9,ac,km,kn,ko,kp,kq,ca,kr,ks,kt,ku int32
var kv,eC,kw,kx,K,eD,cb,ky,kz,kA,bg,aQ,eE,cc,aR,ad int32
var kB,kC,kD,kE,kF,cd,kG,kH,kI,kJ,kK,eF,kL,kM,aw,eG int32
var kN,ce,bh,kO,kP,kQ,bi,kR,kS,kT,kU,kV,kW,kX,kY,kZ int32
var k0,k1,k2,k3,k4,k5,k6,k7,k8,eH,k9,eI,la,lb,lc,ld int32
var le,lf,B,s,ax,j,lg,lh,li,lj,lk,eJ,ll,eK,lm,ln int32
var ay,lo,lp,lq,lr,ls,eL,eM,eN,eO,lt,ae,eP,cf,eQ,eR int32
var lu,eS,eT,lv,eU,lw,af,eV,lx,t,C,h,eW,ly,r,lz int32
var eX,lA,cg,bj,eY,lB,lC,eZ,lD,lE,e0,lF,lG,ch,lH,lI int32
var lJ,lK,lL,lM,lN,lO,lP,lQ,ci,lR,lS,lT,e1,lU,lV,lW int32
var lX,lY,lZ,l2,l3,l4,l5,cj,l6,l7,l8,l9,ck,ma,mb,mc int32
var e2,md,me,mf,mg,mh,e3,e4,bk,mi,e5,e6,mj,mk,ml,mm int32
var e7,mn,mo,az,mp,mq,mr,ms,mt,mu,e8,e9,fa,fb,mv,ag int32
var fc,cl,fd,fe,mw,ff,fg,mx,fh,my,ah,fi,mz,mA,mB,mC int32
var mD,mE,fj,fk,mF,mG,mH,mI,mJ,fl,mK,fm,mL,fn,mM,mN int32
var mO,fo,fp,fq,fr,fs,ft,mP,mQ,cm,mR,mS,mT,bl,mU,mV int32
var mW,cn,bm,fu,mX,mY,fv,fw,co,mZ,m0,fx,fy,cp,m1,fz int32
var bn,m2,m3,fA,fB,fC,cq,aA,D,fD,m4,fE,m5,fF,fG,fH int32
var fI,m6,cr,m7,m8,m9,cs,E,fJ,ct,fK,fL,na,cu,nb,nc int32
var nd,ne,cv,fM,nf,ng,cw,fN,fO,cx,fP,nh,ni,fQ,nj,nk int32
var nl,nm,nn,no,np,cy,nq,nr,ns,fR,fS,fT,fU,cz,fV,fW int32
var bo,cA,nt,nu,nv,cB,nw,nx,ny,cC,nz,nA,nB,cD,nC,nD int32
var nE,fX,fY,fZ,ai,f0,f1,f2,f3,f4,f5,f6,cE,f7,nF,nG int32
var cF,nH,nI,nJ,nK,cG,f8,f9,bp,nL,nM,nN,nO,nP,nQ,cH int32
var aB,L,cI,F,nR,nS,nT,nU,nV,aS,nW,ga,nX,nY,aC int32
var nZ,gb,cJ,n0,n1,n2,bq,gc,gd,ge,N int64
_,_,_,_,_,_,_,_=gD,gW,g2,g6,ht,hI,iz,mA
aj=0
gf=m.G0
gg=m.G4
if gf-gg<65536{goto aC
}
gh=m.G0
o=gh-192
m.G0=o
*_i32(a,uint32(o)+188)=0
cK=1
gi= *_i32(a,uint32(l0)+28)
if gi!=cK{goto aD
}
br=l0+48
gk=int32(*_u8(a,uint32(l0)+56))
if gk==6{goto aE
}
cM=1
cN=Fn11520(m,br,cM)
a=m.M
gm=m.ExcPending
if gm!=0{goto a
}
if cN!=0{bs=cN
goto O
}
cO=9
cP=br
cQ=cM
cR=4
aF:Fn11503(m,cO,cQ,0,cR,cP)
a=m.M
gn=m.ExcPending
if gn!=0{goto a
}
aC=o
k:m.G0=aC+192
return
aC:base.Wasm_trap_unreachable()
for{}
O:ak=bs+20
cS= *_i32(a,uint32(bs)+16)
if 158<=uint32(cS){goto aG
}
aH:O=Fn35681(m,0,o+188)
a=m.M
gq=m.ExcPending
if gq!=0{goto a
}
gr= *_i32(a,uint32(o)+188)
*(*int32)(unsafe.Add(a,_consts[6]))=gr
gs= *_i32(a,uint32(o)+188)
if 0<gs{goto aI
}
bu=o+16
aT=o+12
aE=m.G0
u=aE+ -64
m.G0=u
b=o+188
gu= *_i32(a,uint32(b))
if 0<gu{cH=O
aB=l1
L=aj
cI=u
F=o
goto P
}
if bu==0{goto Q
}
if ak==0{goto Q
}
if O!=0{goto aJ
}
Q: *_i32(a,uint32(b))=1
cH=O
aB=l1
L=aj
cI=u
F=o
P:m.G0=cI- -64
Fn35233(m,cH)
a=m.M
nR=m.ExcPending
if nR!=0{goto a
}
nS= *_i32(a,uint32(F)+188)
*(*int32)(unsafe.Add(a,_consts[6]))=nS
nT= *_i32(a,uint32(F)+188)
if 0<nT{goto aK
}
if 0<=L{goto aL
}
aM: *_i32(a,uint32(aB)+8)=2
aC=F
goto k
aD:cL=1
Fn11502(m,cL,cL)
a=m.M
gj=m.ExcPending
if gj==0{cO=cK
cP=aj
cQ=aj
cR=0
goto aF
}
a:return
aE:gl= *_i32(a,uint32(br))
bs=gl
goto O
aN:Fn3101(m,1,8842090)
a=m.M
nY=m.ExcPending
if nY!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
aC=o
goto k
aG:bt=ak
aO:cT=44
cU=Fn37989(m,bt,cT)
a=m.M
gp=int32(*_u8(a,uint32(cU)))
if gp==cT{goto aP
}
aD=0
aQ:if aD!=0{goto aR
}
cV=cS+ak
aS:if 157<uint32(cV-bt){goto aN
}
if aD!=0{bt=aD+1
goto aO
}
goto aH
aP:aD=cU
goto aQ
aR:cV=aD
goto aS
aI:Fn3097(m,0,8460554)
a=m.M
gt=m.ExcPending
if gt!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
aC=o
goto k
aJ:aU=aE+ -28
*_i32(a,uint32(aU))=ak
if ak==0{goto aT
}
gv=Fn37997(m,ak)
a=m.M
*_i32(a,uint32(aU)+4)=gv
aU:nZ= *_i64(a,uint32(aU))
*_i64(a,uint32(u)+8)=nZ
cW=aE+ -56
gw=m.G0
e=gw-96
m.G0=e
l=aE+ -20
gb=0
*_i64(a,uint32(l))=gb
*_i64(a,uint32(l)+5)=gb
cX=0
*_i32(a,uint32(l)+16)=cX
gx= *_i32(a,uint32(b))
if cX<gx{goto c
}
al=Fn34278(m,252)
a=m.M
gy=m.ExcPending
if gy!=0{goto a
}
if al==0{goto aV
}
base.MemoryFill(m,al+8,int32(0),int32(244))
*_i32(a,uint32(al)+4)=20
*_i32(a,uint32(al))=al+12
*_i32(a,uint32(l))=al
bv= *_i32(a,uint32(cW))
*_i32(a,uint32(e)+92)=bv
gz= *_i32(a,uint32(cW)+4)
f=bv+gz
am=bv
y:if uint32(f)<=uint32(am){v=am
goto R
}
aV=am
aW:gA=int32(*_u8(a,uint32(aV)))
if gA!=32{v=aV
goto R
}
cY=aV+1
if cY!=f{aV=cY
goto aW
}
v=f
R: *_i32(a,uint32(e)+92)=v
if v==f{goto z
}
gB=int32(*_u8(a,uint32(v)))
if gB==44{goto aX
}
if uint32(v)<uint32(f){goto aY
}
aZ: *_i32(a,uint32(b))=1
c:m.G0=e+96
*_i64(a,uint32(u)+24)=0
*_i32(a,uint32(u)+20)=l
*_i32(a,uint32(u)+16)=25896388
hl= *_i32(a,uint32(l)+4)
hm= *_i32(a,uint32(l)+8)
*_i32(a,uint32(u)+32)=hl-hm
aJ=aE+ -48
dg=0
hn=m.G0
g=hn-128
m.G0=g
ho= *_i32(a,uint32(b))
if ho<=dg{goto a0
}
fX=O
fY=l1
fZ=dg
ai=l
f0=g
f1=u
f2=o
a1:m.G0=f0+128
f3=0
f4= *_i32(a,uint32(ai))
if f4==f3{goto S
}
f5= *_i32(a,uint32(ai)+4)
if 0<f5{goto a2
}
bp=f4
a3:nL=int32(*_u8(a,uint32(bp)+8))
if nL!=0{goto a4
}
a5:Fn33742(m,bp)
a=m.M
nO=m.ExcPending
if nO!=0{goto a
}
S:nP= *_i32(a,uint32(ai)+16)
Fn35245(m,nP)
a=m.M
nQ=m.ExcPending
if nQ!=0{goto a
}
cH=fX
aB=fY
L=fZ
cI=f1
F=f2
goto P
aT: *_i32(a,uint32(aU)+4)=0
goto aU
aV: *_i32(a,uint32(b))=7
*_i32(a,uint32(l))=0
goto c
z:hf= *_i32(a,uint32(b))
if 0<hf{goto c
}
de= *_i32(a,uint32(l)+4)
hg= *_i32(a,uint32(l)+8)
if de-hg<2{goto c
}
hh=int32(*_u8(a,uint32(l)+12))
if hh&1==0{goto c
}
hi= *_i32(a,uint32(l))
hj= *_i32(a,uint32(hi))
df=0
Fn34868(m,hj,de,12,22317,df,df,b)
a=m.M
hk=m.ExcPending
if hk!=0{goto a
}
goto c
a6:hd= *_i32(a,uint32(e)+36)
Fn34280(m,hd)
a=m.M
he=m.ExcPending
if he!=0{goto a
}
goto z
aX:cZ=v+1
*_i32(a,uint32(e)+92)=cZ
am=cZ
goto y
a7:c3=0
*_i32(a,uint32(e)+88)=c3
*_i32(a,uint32(e)+40)=40
*_i32(a,uint32(e)+36)=e+45
*_u16(a,uint32(e)+44)=uint16(c3)
c4=bw-v
gD=Fn34270(m,e+36,v,c4,b)
a=m.M
gE=m.ExcPending
if gE!=0{goto a
}
gF= *_i32(a,uint32(b))
if gF<=0{goto a8
}
a9:gY=int32(*_u8(a,uint32(e)+44))
if gY==0{goto c
}
gZ= *_i32(a,uint32(e)+36)
Fn34280(m,gZ)
a=m.M
g0=m.ExcPending
if g0!=0{goto a
}
goto c
aY:aW=v
ba:gC=int32(*_u8(a,uint32(aW)))
c0=gC-32
if int32(1)<<(uint(c0)%32)&134221825!=0{goto bb
}
c1=0
bc:if c1!=0{bw=aW
goto bd
}
c2=aW+1
if c2!=f{aW=c2
goto ba
}
bw=f
bd:if v!=bw{goto a7
}
goto aZ
bb:c1=base.B2i32(uint32(c0)<=27)
goto bc
be:Fn34351(m,l,aF,a6,b)
a=m.M
g5=m.ExcPending
if g5!=0{goto a
}
*_i32(a,uint32(e)+92)=aI+1
g6=Fn34397(m,aF)
a=m.M
g7=m.ExcPending
if g7!=0{goto a
}
g8=int32(*_u8(a,uint32(e)+44))
if g8==0{goto bf
}
ha= *_i32(a,uint32(e)+36)
Fn34280(m,ha)
a=m.M
hb=m.ExcPending
if hb!=0{goto a
}
hc= *_i32(a,uint32(e)+92)
am=hc
goto y
bg:Fn34351(m,l,aF,a6,b)
a=m.M
g1=m.ExcPending
if g1!=0{goto a
}
g2=Fn34397(m,aF)
a=m.M
g3=m.ExcPending
if g3!=0{goto a
}
g4=int32(*_u8(a,uint32(e)+44))
if g4!=0{goto a6
}
goto z
a8:gG= *_i32(a,uint32(e)+36)
bx=0
aF=Fn34401(m,e,gG,bx,bx,bx)
a=m.M
gH=m.ExcPending
if gH!=0{goto a
}
gI=int32(*_u8(a,uint32(e)+4))
if gI==0{goto d
}
gJ= *_i32(a,uint32(e)+92)
by=gJ+c4
if uint32(f)<=uint32(by){G=by
goto T
}
aX=by
bh:gK=int32(*_u8(a,uint32(aX)))
if gK!=32{G=aX
goto T
}
c5=aX+1
if c5!=f{aX=c5
goto bh
}
G=f
T: *_i32(a,uint32(e)+92)=G
c6=1000
if G==f{aI=G
a6=c6
goto U
}
gL=int32(*_u8(a,uint32(G)))
if gL!=59{aI=G
a6=c6
goto U
}
bz=G+1
if uint32(f)<=uint32(bz){an=bz
goto V
}
aY=bz
bi:gM=int32(*_u8(a,uint32(aY)))
if gM!=32{an=aY
goto V
}
c7=aY+1
if c7!=f{aY=c7
goto bi
}
an=f
V: *_i32(a,uint32(e)+92)=an
if an==f{goto d
}
gN=int32(*_u8(a,uint32(an)))
if gN!=113{goto d
}
bA=an+1
if uint32(f)<=uint32(bA){ao=bA
goto W
}
aZ=bA
bj:gO=int32(*_u8(a,uint32(aZ)))
if gO!=32{ao=aZ
goto W
}
c8=aZ+1
if c8!=f{aZ=c8
goto bj
}
ao=f
W: *_i32(a,uint32(e)+92)=ao
if ao==f{goto d
}
gP=int32(*_u8(a,uint32(ao)))
if gP!=61{goto d
}
*_i32(a,uint32(e)+92)=ao+1
aG=e+92
bB= *_i32(a,uint32(aG))
if uint32(f)<=uint32(bB){P=bB
goto X
}
a0=bB
bk:gQ=int32(*_u8(a,uint32(a0)))
if gQ!=32{P=a0
goto X
}
c9=a0+1
if c9!=f{a0=c9
goto bk
}
P=f
X: *_i32(a,uint32(aG))=P
da= -1
if P==f{aq=da
goto m
}
db=int32(*_u8(a,uint32(P)))
if uint32((db-50)&255)<254{aq=da
goto m
}
bC=P+1
*_i32(a,uint32(aG))=bC
a1=db*1000-48000
if bC==f{aq=a1
goto m
}
gR=int32(*_u8(a,uint32(bC)))
if gR!=46{aq=a1
goto m
}
bD=P+2
*_i32(a,uint32(aG))=bD
if bD==f{a3=a1
goto Y
}
bE=bD
aH=a1
ap=100
bl:gS=int32(*_u8(a,uint32(bE)))
bF=(gS-48)&255
if 9<uint32(bF){a3=aH
goto Y
}
if 0<ap{goto bm
}
if ap!=0{a2=aH
bG=ap
goto Z
}
a2=aH+base.B2i32(4<uint32(bF))
bG= -1
Z:bH=bE+1
*_i32(a,uint32(aG))=bH
if bH!=f{bE=bH
aH=a2
ap=bG
goto bl
}
a3=a2
Y:if 1001<=a3{goto bn
}
dc=a3
bo:aq=dc
m:if aq<0{goto d
}
bI= *_i32(a,uint32(e)+92)
if uint32(f)<=uint32(bI){a5=bI
goto aa
}
a4=bI
bp:gU=int32(*_u8(a,uint32(a4)))
if gU!=32{a5=a4
goto aa
}
dd=a4+1
if dd!=f{a4=dd
goto bp
}
a5=f
aa: *_i32(a,uint32(e)+92)=a5
aI=a5
a6=aq
U:if aI==f{goto bg
}
gV=int32(*_u8(a,uint32(aI)))
if gV==44{goto be
}
d: *_i32(a,uint32(b))=1
gW=Fn34397(m,aF)
a=m.M
gX=m.ExcPending
if gX!=0{goto a
}
goto a9
bm:gT=base.I32_div_u_s(ap,int32(10))
a2=bF*ap+aH
bG=gT
goto Z
bn:dc= -1
goto bo
bf:g9= *_i32(a,uint32(e)+92)
am=g9
goto y
a0:cJ=0
*_i64(a,uint32(g)+112)=cJ
hp=1
*_u8(a,uint32(g)+108)=uint8(hp)
*_i32(a,uint32(g)+104)=0
*_i64(a,uint32(g)+96)=8589934591
*_i64(a,uint32(g)+88)=cJ
*_i64(a,uint32(g)+120)=cJ
bq:dh=Fn35238(m,O,0,b)
a=m.M
hq=m.ExcPending
if hq!=0{goto a
}
if dh!=0{goto br
}
hK= *_i32(a,uint32(b))
if 0<hK{goto ab
}
dk= *_i32(a,uint32(g)+88)
if dk<=0{goto ab
}
*_i32(a,uint32(b))=dk
ab:y=g+88
hL=m.G0
d=hL-176
m.G0=d
c=g+28
hM=Fn34453(m,b)
a=m.M
hN=m.ExcPending
if hN!=0{goto a
}
*_i32(a,uint32(c))=hM
hO= *_i32(a,uint32(b))
if hO<=0{goto bs
}
dA=0
bt:im= *_i32(a,uint32(y)+8)
n2= *_i64(a,uint32(y)+24)
bq=0
*_i64(a,uint32(c)+24)=bq
*_i64(a,uint32(c)+32)=bq
*_i64(a,uint32(c)+40)=bq
*_i64(a,uint32(c)+48)=bq
bO=0
*_i32(a,uint32(c)+56)=bO
*_i64(a,uint32(c)+16)=n2
*_i32(a,uint32(c)+4)=dA
*_i32(a,uint32(c)+12)=bO
*_i32(a,uint32(c)+8)=im
in= *_i32(a,uint32(b))
if bO<in{goto ac
}
dB= *_i32(a,uint32(y)+16)
gc=0
*_i64(a,uint32(d)+160)=gc
dC=9844351
*_i32(a,uint32(d)+156)=dC
*_i32(a,uint32(d)+152)=dC
*_i32(a,uint32(d)+148)=9005765
*_i64(a,uint32(d)+168)=gc
if dB!=0{goto bu
}
dO=0
aK=aj
bv:dP= *_i32(a,uint32(y)+4)
if dP==0{goto bw
}
bQ= *_i32(a,uint32(dP)+4)
*_i32(a,uint32(c)+32)=bQ
if bQ<=0{bi=aK
goto n
}
iE=Fn34278(m,bQ<<2)
a=m.M
iF=m.ExcPending
if iF!=0{goto a
}
*_i32(a,uint32(c)+24)=iE
dQ= -1
a9= *_i32(a,uint32(c)+32)
gd=base.I64_extend_i32_u(a9)*28
dR=base.I32_wrap_i64(gd)
dS=dR+4
if uint32(dS)<uint32(dR){goto bx
}
dT=dS
by:if base.I32_wrap_i64(int64(uint64(gd)>>32))!=0{goto bz
}
dU=dT
bA:bR=Fn34278(m,dU)
a=m.M
iG=m.ExcPending
if iG!=0{goto a
}
if bR==0{goto bB
}
*_i32(a,uint32(bR))=a9
ba=bR+4
if a9==0{goto ad
}
bS=28
dV=a9*bS
dW=dV-bS
iH=base.I32_div_u_s(dW,bS)
dX=(iH+1)&3
if dX!=0{goto bC
}
d3=ba
bD:if uint32(dW)<84{goto ad
}
i=d3
bE:bb=9005765
*_i32(a,uint32(i))=bb
N=0
*_i64(a,uint32(i+12))=N
J=9844351
*_i32(a,uint32(i+8))=J
*_i32(a,uint32(i+4))=J
*_i64(a,uint32(i+20))=N
*_i64(a,uint32(i+40))=N
*_i32(a,uint32(i+36))=J
*_i32(a,uint32(i+32))=J
*_i32(a,uint32(i+28))=bb
*_i64(a,uint32(i+48))=N
*_i64(a,uint32(i+68))=N
*_i32(a,uint32(i- -64))=J
*_i32(a,uint32(i+60))=J
*_i32(a,uint32(i+56))=bb
*_i64(a,uint32(i+76))=N
*_i32(a,uint32(i+92))=J
*_i32(a,uint32(i+88))=J
*_i32(a,uint32(i+84))=bb
*_i64(a,uint32(i+104))=N
*_i64(a,uint32(i+96))=N
d4=i+112
if d4!=ba+dV{i=d4
goto bE
}
ad: *_i32(a,uint32(c)+28)=ba
d5= *_i32(a,uint32(c)+24)
if d5!=0{goto bF
}
bG: *_i32(a,uint32(b))=7
b:le= *_i32(a,uint32(d)+160)
if le==0{goto ac
}
Fn34468(m,d+148)
a=m.M
lf=m.ExcPending
if lf!=0{goto a
}
ac:m.G0=d+176
B=g+8
s=g+28
ax=m.G0
j=ax+ -64
m.G0=j
lg= *_i32(a,uint32(b))
if lg<=0{goto bH
}
bI:eJ=0
*_u8(a,uint32(B)+16)=uint8(eJ)
*_i64(a,uint32(B)+8)= -1
*_i32(a,uint32(B))=eJ
ll= *_i32(a,uint32(s)+56)
*_i32(a,uint32(B)+4)=ll
A:m.G0=j- -64
bl=0
mU= *_i32(a,uint32(b))
if mU<=bl{goto bJ
}
fH=bl
bK:fI=g+8
m6=int32(*_u8(a,uint32(fI)+16))
if m6==0{goto ae
}
cr= *_i32(a,uint32(fI))
if cr==0{goto ae
}
m7= *_i32(a,uint32(cr))
m8= *_i32(a,uint32(m7)+4)
m.T0[m8].(func(*base.Module,int32))(m,cr)
a=m.M
m9=m.ExcPending
if m9!=0{goto a
}
ae:cs=0
E=g+28
fJ= *_i32(a,uint32(E)+32)
if cs<fJ{goto bL
}
bM:nf= *_i32(a,uint32(E)+24)
Fn34280(m,nf)
a=m.M
ng=m.ExcPending
if ng!=0{goto a
}
cw= *_i32(a,uint32(E)+28)
if cw!=0{goto bN
}
bO:nk= *_i32(a,uint32(E)+36)
Fn35245(m,nk)
a=m.M
nl=m.ExcPending
if nl!=0{goto a
}
nm= *_i32(a,uint32(E)+40)
Fn34280(m,nm)
a=m.M
nn=m.ExcPending
if nn!=0{goto a
}
no= *_i32(a,uint32(E)+44)
Fn34280(m,no)
a=m.M
np=m.ExcPending
if np!=0{goto a
}
cy= *_i32(a,uint32(E)+52)
if cy!=0{goto bP
}
bQ:fR=O
fS=l1
fT=fH
fU=l
cz=g
fV=u
fW=o
bR:bo=cz+88
cA= *_i32(a,uint32(bo)+4)
if cA!=0{goto bS
}
bT:cB= *_i32(a,uint32(bo)+16)
if cB!=0{goto bU
}
bV:cC= *_i32(a,uint32(bo)+32)
if cC!=0{goto bW
}
bX:cD= *_i32(a,uint32(bo)+36)
if cD!=0{goto bY
}
bZ:fX=fR
fY=fS
fZ=fT
ai=fU
f0=cz
f1=fV
f2=fW
goto a1
br:bJ=0
bK=Fn34401(m,g+28,dh,bJ,bJ,bJ)
a=m.M
hr=m.ExcPending
if hr!=0{goto a
}
hs=int32(*_u8(a,uint32(g)+32))
if hs==0{goto b0
}
w=g+88
hv= *_i32(a,uint32(w))
if 0<hv{goto o
}
hw= *_i32(a,uint32(w)+4)
if hw==0{goto b1
}
b2:dj=Fn34406(m,bK)
a=m.M
hB=m.ExcPending
if hB!=0{goto a
}
if dj!=0{goto af
}
hC= *_i32(a,uint32(w))
if 0<hC{goto af
}
*_i32(a,uint32(w))=7
af:hD= *_i32(a,uint32(w)+4)
Fn35879(m,hD,dj,w)
a=m.M
hE=m.ExcPending
if hE!=0{goto a
}
o:hI=Fn34397(m,bK)
a=m.M
hJ=m.ExcPending
if hJ!=0{goto a
}
goto bq
b0: *_i32(a,uint32(b))=1
ht=Fn34397(m,bK)
a=m.M
hu=m.ExcPending
if hu!=0{goto a
}
fR=O
fS=l1
fT=0
fU=l
cz=g
fV=u
fW=o
goto bR
b3:hF= *_i32(a,uint32(bL))
hG= *_i32(a,uint32(hF)+4)
m.T0[hG].(func(*base.Module,int32))(m,bL)
a=m.M
hH=m.ExcPending
if hH!=0{goto a
}
goto o
b1:di=Fn34278(m,24)
a=m.M
hx=m.ExcPending
if hx!=0{goto a
}
if di==0{goto b4
}
bL=Fn35873(m,di,20621,0,w)
a=m.M
hz=m.ExcPending
if hz!=0{goto a
}
hA= *_i32(a,uint32(w))
if 0<hA{goto b3
}
*_i32(a,uint32(w)+4)=bL
goto b2
b4:hy= *_i32(a,uint32(w))
if 0<hy{goto o
}
*_i32(a,uint32(w))=7
goto o
bs:hP= *(*int32)(unsafe.Add(a,_consts[7]))
if hP==2{goto ag
}
hQ=Fn35370(m,28249824)
a=m.M
hR=m.ExcPending
if hR!=0{goto a
}
if hQ==0{goto ag
}
ar=Fn34453(m,b)
a=m.M
hS=m.ExcPending
if hS!=0{goto a
}
hT= *_i32(a,uint32(b))
if hT<=0{goto b5
}
b6:ij= *_i32(a,uint32(b))
*(*int32)(unsafe.Add(a,_consts[8]))=ij
Fn35371(m,28249824)
a=m.M
ik=m.ExcPending
if ik!=0{goto a
}
ah:il= *(*int32)(unsafe.Add(a,_consts[9]))
dA=il
goto bt
ag:dz= *(*int32)(unsafe.Add(a,_consts[8]))
if dz<=0{goto ah
}
*_i32(a,uint32(b))=dz
goto ah
b5:hU= *_i32(a,uint32(ar)+268)
if hU==0{goto B
}
hV= *_i32(a,uint32(ar)+272)
if hV==0{goto B
}
hW= *_i32(a,uint32(ar)+276)
if hW==0{goto B
}
hX= *_i32(a,uint32(ar)+288)
if hX!=0{goto b7
}
B: *_i32(a,uint32(b))=2
ai:goto b6
b7:p=Fn34278(m,56)
a=m.M
hY=m.ExcPending
if hY!=0{goto a
}
if p==0{goto b8
}
as=m.G0
n=as+ -64
m.G0=n
*_i32(a,uint32(p)+16)= -1
a7=ar+268
n0= *_i64(a,uint32(a7)+12)
*_i64(a,uint32(p)+28)=n0
a8= *_i32(a,uint32(a7)+20)
hZ= *_i32(a,uint32(a8))
*_i32(a,uint32(p)+36)=hZ
h0= *_i32(a,uint32(a8)+4)
*_i32(a,uint32(p)+40)=h0
h1= *_i32(a,uint32(a8)+8)
*_i32(a,uint32(p)+44)=h1
*_i32(a,uint32(p))=ar
H=0
*_i32(a,uint32(p)+4)=H
dl= *_i32(a,uint32(a7))
*_i32(a,uint32(p)+12)=dl
*_i32(a,uint32(p)+8)=dl
n1= *_i64(a,uint32(a7)+4)
*_i64(a,uint32(p)+20)=n1
h2= *_i32(a,uint32(a8)+12)
*_i32(a,uint32(p)+48)=h2
*_i32(a,uint32(n)+48)=H
h3=9205799
*_i32(a,uint32(n)+44)=h3
*_i32(a,uint32(n)+40)=8708758
*_i32(a,uint32(n)+36)=8765670
bM=int32(*(*int8)(unsafe.Add(a,_consts[10])))
if uint32((bM-48)&255)<=9{goto b9
}
dp=bM-65
if 25<uint32(dp){Q=H
goto e
}
h5=int32(*(*int8)(unsafe.Add(a,_consts[11])))
dq=h5-65
if 25<uint32(dq){Q=H
goto e
}
h6=int32(*(*uint8)(unsafe.Add(a,_consts[12])))
if h6!=0{Q=H
goto e
}
Q=dp*26+dq+1001
e:dr=Q
ca: *_i64(a,uint32(n)+56)=7
*_i32(a,uint32(n)+52)=dr
R=0
*_i32(a,uint32(n)+20)=R
h7=9325985
*_i32(a,uint32(n)+16)=h7
*_i32(a,uint32(n)+12)=8708758
*_i32(a,uint32(n)+8)=8765670
bN=int32(*(*int8)(unsafe.Add(a,_consts[13])))
if uint32((bN-48)&255)<=9{goto cb
}
dv=bN-65
if 25<uint32(dv){S=R
goto f
}
h9=int32(*(*int8)(unsafe.Add(a,_consts[14])))
dw=h9-65
if 25<uint32(dw){S=R
goto f
}
ia=int32(*(*uint8)(unsafe.Add(a,_consts[15])))
if ia!=0{S=R
goto f
}
S=dv*26+dw+1001
f:dx=S
cc: *_i64(a,uint32(n)+28)=7
*_i32(a,uint32(n)+24)=dx
*_i32(a,uint32(n)+4)=as+ -56
dy=0
ib=Fn34367(m,p,as+-28,as+-60,1,400,dy,dy)
a=m.M
ic=m.ExcPending
if ic!=0{goto a
}
*_i32(a,uint32(p)+52)=int32(uint32(ib)>>3)&127
id= *_i32(a,uint32(n)+20)
if id!=0{goto cd
}
ce:ig= *_i32(a,uint32(n)+48)
if ig!=0{goto cf
}
cg:m.G0=n- -64
*(*int32)(unsafe.Add(a,_consts[9]))=p
Fn34999(m,11,22324)
a=m.M
ii=m.ExcPending
if ii!=0{goto a
}
goto ai
b8: *_i32(a,uint32(b))=7
*(*int32)(unsafe.Add(a,_consts[9]))=0
goto ai
b9:dm=int32(*(*int8)(unsafe.Add(a,_consts[11])))
if uint32((dm-58)&255)<246{Q=H
goto e
}
dn=int32(*(*int8)(unsafe.Add(a,_consts[12])))
if uint32((dn-58)&255)<246{Q=H
goto e
}
h4=int32(*(*uint8)(unsafe.Add(a,_consts[16])))
if h4!=0{Q=H
goto e
}
do=10
dr=(bM*do+dm)*do+dn-5327
goto ca
cb:ds=int32(*(*int8)(unsafe.Add(a,_consts[14])))
if uint32((ds-58)&255)<246{S=R
goto f
}
dt=int32(*(*int8)(unsafe.Add(a,_consts[15])))
if uint32((dt-58)&255)<246{S=R
goto f
}
h8=int32(*(*uint8)(unsafe.Add(a,_consts[17])))
if h8!=0{S=R
goto f
}
du=10
dx=(bN*du+ds)*du+dt-5327
goto cc
cd:Fn34468(m,as+-56)
a=m.M
ie=m.ExcPending
if ie!=0{goto a
}
goto ce
cf:Fn34468(m,as+-28)
a=m.M
ih=m.ExcPending
if ih!=0{goto a
}
goto cg
bu:I=Fn34406(m,dB)
a=m.M
io=m.ExcPending
if io!=0{goto a
}
*_i32(a,uint32(c)+52)=I
if I==0{goto ch
}
ip= *_i32(a,uint32(b))
if 0<ip{goto C
}
iq=int32(*_u8(a,uint32(I)+4))
if iq==0{goto C
}
ir= *_i32(a,uint32(c))
is=int32(*_u8(a,uint32(I)+4))
switch is{case 0:dF=9844351
goto aj
case 1:goto ci
case 2:goto cj
default:}
base.Wasm_trap_unreachable()
for{}
ch: *_i32(a,uint32(b))=7
goto b
ak:iz=Fn34469(m,d+148,d+36)
a=m.M
iA=m.ExcPending
if iA!=0{goto a
}
iB= *_i32(a,uint32(d)+48)
if iB!=0{goto ck
}
cl:iD= *_i32(a,uint32(b))
if 0<iD{goto b
}
dO=d+148
aK=I
goto bv
cm:Fn34454(m,d+36,ir,I,0,b)
a=m.M
iy=m.ExcPending
if iy!=0{goto a
}
goto ak
C:T=0
*_i32(a,uint32(d)+48)=T
dH=9844351
*_i32(a,uint32(d)+44)=dH
*_i32(a,uint32(d)+40)=dH
*_i32(a,uint32(d)+36)=9005765
bP=int32(*(*int8)(unsafe.Add(a,_consts[18])))
if uint32((bP-48)&255)<=9{goto cn
}
dL=bP-65
if 25<uint32(dL){U=T
goto g
}
iw=int32(*(*int8)(unsafe.Add(a,_consts[19])))
dM=iw-65
if 25<uint32(dM){U=T
goto g
}
ix=int32(*(*uint8)(unsafe.Add(a,_consts[20])))
if ix!=0{U=T
goto g
}
U=dL*26+dM+1001
g:dN=U
co: *_i64(a,uint32(d)+56)=7
*_i32(a,uint32(d)+52)=dN
goto ak
al:iu=int32(*_u8(a,uint32(dG)))
if iu!=0{goto cm
}
goto C
aj:dG=dF
goto al
ci:dF=I+19
goto aj
cj:it= *_i32(a,uint32(I)+28)
dD= *_i32(a,uint32(it)+4)
if dD!=0{goto cp
}
dE=9844351
cq:dG=dE
goto al
cp:dE=dD
goto cq
cn:dI=int32(*(*int8)(unsafe.Add(a,_consts[19])))
if uint32((dI-58)&255)<246{U=T
goto g
}
dJ=int32(*(*int8)(unsafe.Add(a,_consts[20])))
if uint32((dJ-58)&255)<246{U=T
goto g
}
iv=int32(*(*uint8)(unsafe.Add(a,_consts[21])))
if iv!=0{U=T
goto g
}
dK=10
dN=(bP*dK+dI)*dK+dJ-5327
goto co
ck:Fn34468(m,d+36)
a=m.M
iC=m.ExcPending
if iC!=0{goto a
}
goto cl
n: *_i32(a,uint32(c)+56)=bi
kR= *_i32(a,uint32(y)+12)
if kR==1{goto cr
}
cs:kU= *_i32(a,uint32(c)+8)
if 0<=kU{goto b
}
kV= *_i32(a,uint32(y)+32)
if kV!=0{goto ct
}
lc= *_i32(a,uint32(c)+4)
ld= *_i32(a,uint32(lc)+40)
*_i32(a,uint32(c)+8)=ld
goto b
bw: *_i32(a,uint32(c)+32)=0
bi=aK
goto n
bF:iI= *_i32(a,uint32(c)+32)
d6=iI<<2
if d6!=0{goto cu
}
cv:d7= *_i32(a,uint32(c)+32)
if 0<d7{goto cw
}
eo=d7
cx:ja=Fn35242(m,22311,22312,20424,eo,b)
a=m.M
jb=m.ExcPending
if jb!=0{goto a
}
*_i32(a,uint32(c)+36)=ja
jc= *_i32(a,uint32(b))
if 0<jc{goto b
}
jd= *_i32(a,uint32(c)+32)
je=Fn34278(m,jd<<2)
a=m.M
jf=m.ExcPending
if jf!=0{goto a
}
*_i32(a,uint32(c)+40)=je
jg= *_i32(a,uint32(c)+32)
ep=Fn34278(m,jg<<2)
a=m.M
jh=m.ExcPending
if jh!=0{goto a
}
*_i32(a,uint32(c)+44)=ep
ji= *_i32(a,uint32(c)+40)
if ep!=0{goto cy
}
eq=0
cz:if eq==0{goto cA
}
b0= *_i32(a,uint32(c)+32)
jj= *_i32(a,uint32(b))
k=d+36
jk=0
*_u8(a,uint32(k)+8)=uint8(jk)
*_i32(a,uint32(k)+4)=100
*_i32(a,uint32(k))=d+45
if b0<101{goto D
}
if 0<jj{goto D
}
er=Fn34278(m,b0)
a=m.M
jl=m.ExcPending
if jl!=0{goto a
}
if er==0{goto D
}
jm=int32(*_u8(a,uint32(k)+8))
if jm!=0{goto cB
}
cC:jp=1
*_u8(a,uint32(k)+8)=uint8(jp)
*_i32(a,uint32(k)+4)=b0
*_i32(a,uint32(k))=er
D:b1=0
jq= *_i32(a,uint32(b))
if jq<=b1{goto cD
}
ky=int32(*_u8(a,uint32(k)+8))
if ky==0{goto b
}
kz= *_i32(a,uint32(k))
Fn34280(m,kz)
a=m.M
kA=m.ExcPending
if kA!=0{goto a
}
goto b
bx:dT=dQ
goto by
bz:dU=dQ
goto bA
bB: *_i32(a,uint32(c)+28)=0
goto bG
bC:dY=dX*28
V=ba
cE: *_i32(a,uint32(V))=9005765
ge=0
*_i64(a,uint32(V+12))=ge
dZ=9844351
*_i32(a,uint32(V+8))=dZ
*_i32(a,uint32(V+4))=dZ
*_i64(a,uint32(V+20))=ge
d0=28
d1=V+d0
d2=dY-d0
if d2!=0{dY=d2
V=d1
goto cE
}
d3=d1
goto bD
cu:base.MemoryFill(m,d5,int32(0),d6)
goto cv
cw:bT=0
bU=bT
aL=bT
bV=bT
cF:d8= *_i32(a,uint32(y)+4)
bW=0
if aL<bW{bX=bW
goto am
}
iJ= *_i32(a,uint32(d8)+4)
if iJ<=aL{bX=bW
goto am
}
iK= *_i32(a,uint32(d8)+12)
iL= *_i32(a,uint32(iK+aL<<2))
bX=iL
am:W=Fn34406(m,bX)
a=m.M
iM=m.ExcPending
if iM!=0{goto a
}
iN= *_i32(a,uint32(g+52))
*_i32(a,uint32(iN+bU))=W
if W==0{goto cG
}
iO= *_i32(a,uint32(b))
if 0<iO{goto E
}
iP=int32(*_u8(a,uint32(W)+4))
if iP==0{goto E
}
iQ= *_i32(a,uint32(c))
iR=int32(*_u8(a,uint32(W)+4))
switch iR{case 0:eb=9844351
goto an
case 1:goto cH
case 2:goto cI
default:}
base.Wasm_trap_unreachable()
for{}
cJ:eo=en
goto cx
cG: *_i32(a,uint32(b))=7
goto b
ao:iY= *_i32(a,uint32(c)+28)
at=Fn34469(m,iY+bV,d+36)
a=m.M
iZ=m.ExcPending
if iZ!=0{goto a
}
i0= *_i32(a,uint32(d)+48)
if i0!=0{goto cK
}
cL:i2= *_i32(a,uint32(at)+24)
if i2==0{goto cM
}
cN:i9= *_i32(a,uint32(b))
if 0<i9{goto b
}
em=aL+1
en= *_i32(a,uint32(c)+32)
if em<en{bU=bU+4
aL=em
bV=bV+28
goto cF
}
goto cJ
cO:Fn34454(m,d+36,iQ,W,0,b)
a=m.M
iX=m.ExcPending
if iX!=0{goto a
}
goto ao
E:X=0
*_i32(a,uint32(d)+48)=X
ed=9844351
*_i32(a,uint32(d)+44)=ed
*_i32(a,uint32(d)+40)=ed
*_i32(a,uint32(d)+36)=9005765
bY=int32(*(*int8)(unsafe.Add(a,_consts[18])))
if uint32((bY-48)&255)<=9{goto cP
}
eh=bY-65
if 25<uint32(eh){Y=X
goto h
}
iV=int32(*(*int8)(unsafe.Add(a,_consts[19])))
ei=iV-65
if 25<uint32(ei){Y=X
goto h
}
iW=int32(*(*uint8)(unsafe.Add(a,_consts[20])))
if iW!=0{Y=X
goto h
}
Y=eh*26+ei+1001
h:ej=Y
cQ: *_i64(a,uint32(d)+56)=7
*_i32(a,uint32(d)+52)=ej
goto ao
ap:iT=int32(*_u8(a,uint32(ec)))
if iT!=0{goto cO
}
goto E
an:ec=eb
goto ap
cH:eb=W+19
goto an
cI:iS= *_i32(a,uint32(W)+28)
d9= *_i32(a,uint32(iS)+4)
if d9!=0{goto cR
}
ea=9844351
cS:ec=ea
goto ap
cR:ea=d9
goto cS
cP:ee=int32(*(*int8)(unsafe.Add(a,_consts[19])))
if uint32((ee-58)&255)<246{Y=X
goto h
}
ef=int32(*(*int8)(unsafe.Add(a,_consts[20])))
if uint32((ef-58)&255)<246{Y=X
goto h
}
iU=int32(*(*uint8)(unsafe.Add(a,_consts[21])))
if iU!=0{Y=X
goto h
}
eg=10
ej=(bY*eg+ee)*eg+ef-5327
goto cQ
cK:Fn34468(m,d+36)
a=m.M
i1=m.ExcPending
if i1!=0{goto a
}
goto cL
cM:ek= *_i32(a,uint32(at))
i3=Fn37997(m,ek)
a=m.M
i4=Fn35783(m,ek,i3)
a=m.M
el= *_i32(a,uint32(at)+4)
i5=Fn37997(m,el)
a=m.M
i6=Fn35783(m,el,i5)
a=m.M
bZ=37
i7= *_i32(a,uint32(at)+16)
i8= *_i32(a,uint32(at)+20)
*_i32(a,uint32(at)+24)=((i6+i4*bZ)*bZ+i7)*bZ+i8
goto cN
cy:eq=ji
goto cz
cA: *_i32(a,uint32(b))=7
goto b
cB:jn= *_i32(a,uint32(k))
Fn34280(m,jn)
a=m.M
jo=m.ExcPending
if jo!=0{goto a
}
goto cC
F: *_i32(a,uint32(c)+48)=ce
kO=int32(*_u8(a,uint32(k)+8))
if kO==0{bi=bh
goto n
}
kP= *_i32(a,uint32(k))
Fn34280(m,kP)
a=m.M
kQ=m.ExcPending
if kQ!=0{goto a
}
bi=bh
goto n
p:if bg<=0{ce=aQ
bh=aa
goto F
}
eE=0
cc=eE
aR=eE
ad=aQ
cT:kB= *_i32(a,uint32(k))
kC=int32(*_u8(a,uint32(kB+aR)))
if kC!=3{aw=ad
goto q
}
kD= *_i32(a,uint32(b))
if 0<kD{aw=ad
goto q
}
kE= *_i32(a,uint32(c)+36)
kF= *_i32(a,uint32(c)+28)
cd=kF+cc
kG=Fn35262(m,kE,cd)
a=m.M
kH=m.ExcPending
if kH!=0{goto a
}
if kG!=0{aw=ad
goto q
}
kI= *_i32(a,uint32(c)+36)
Fn35258(m,kI,cd,aR,b)
a=m.M
kJ=m.ExcPending
if kJ!=0{goto a
}
kK= *_i32(a,uint32(b))
if 0<kK{aw=ad
goto q
}
eF=ad<<2
kL= *_i32(a,uint32(c)+40)
*_i32(a,uint32(eF+kL))=cd
kM= *_i32(a,uint32(c)+44)
*_i32(a,uint32(kM+eF))=aR
aw=ad+1
q:eG=aR+1
kN= *_i32(a,uint32(c)+32)
if eG<kN{cc=cc+28
aR=eG
ad=aw
goto cT
}
ce=aw
bh=aa
goto F
cD:jr= *_i32(a,uint32(c)+32)
if jr<=0{ce=b1
bh=aK
goto F
}
b2=0
Z=b2
b3=b2
z=dO
x=b1
b4=b2
aM=aK
au=aj
cU:js= *_i32(a,uint32(c)+28)
q=js+b3
if z==0{goto cV
}
b5=0
jH= *_i32(a,uint32(q))
jI= *_i32(a,uint32(z))
jJ=Fn37990(m,jH,jI)
a=m.M
if jJ!=0{aN=b5
goto r
}
jK= *_i32(a,uint32(q)+4)
jL= *_i32(a,uint32(z)+4)
jM=Fn37990(m,jK,jL)
a=m.M
if jM!=0{aN=b5
goto r
}
et= *_i32(a,uint32(q)+16)
jN= *_i32(a,uint32(z)+16)
if et!=jN{aN=b5
goto r
}
if 0<et{aN=1
goto r
}
jO= *_i32(a,uint32(q)+8)
jP= *_i32(a,uint32(z)+8)
jQ=Fn37990(m,jO,jP)
a=m.M
aN=base.B2i32(jQ==0)
r:if aN==0{goto aq
}
jR= *_i32(a,uint32(k))
jS=1
*_u8(a,uint32(jR+Z))=uint8(jS)
jT= *_i32(a,uint32(b))
if 0<jT{goto G
}
jU= *_i32(a,uint32(c)+36)
jV=Fn35262(m,jU,q)
a=m.M
jW=m.ExcPending
if jW!=0{goto a
}
if jV!=0{aO=z
A=x
aa=aM
ab=au
goto s
}
jX= *_i32(a,uint32(c)+36)
Fn35258(m,jX,q,Z,b)
a=m.M
jY=m.ExcPending
if jY!=0{goto a
}
jZ= *_i32(a,uint32(b))
if 0<jZ{goto G
}
eu=x<<2
j0= *_i32(a,uint32(c)+40)
*_i32(a,uint32(eu+j0))=q
j1= *_i32(a,uint32(c)+44)
*_i32(a,uint32(j1+eu))=Z
aO=z
A=x+1
aa=aM
ab=au
s:ki= *_i32(a,uint32(b))
if 0<ki{goto G
}
eA=Z+1
bf= *_i32(a,uint32(c)+32)
if eA<bf{Z=eA
b3=b3+28
z=aO
x=A
b4=b4+4
aM=aa
au=ab
goto cU
}
if bf<=0{bg=bf
aQ=A
goto p
}
if ab<=0{bg=bf
aQ=A
goto p
}
eB=0
aP=eB
b9=eB
ac=A
cW:km= *_i32(a,uint32(k))
kn=int32(*_u8(a,uint32(km+aP)))
if kn!=2{K=ac
goto t
}
ko= *_i32(a,uint32(b))
if 0<ko{K=ac
goto t
}
kp= *_i32(a,uint32(c)+36)
kq= *_i32(a,uint32(c)+28)
ca=kq+b9
kr=Fn35262(m,kp,ca)
a=m.M
ks=m.ExcPending
if ks!=0{goto a
}
if kr!=0{K=ac
goto t
}
kt= *_i32(a,uint32(c)+36)
Fn35258(m,kt,ca,aP,b)
a=m.M
ku=m.ExcPending
if ku!=0{goto a
}
kv= *_i32(a,uint32(b))
if 0<kv{K=ac
goto t
}
eC=ac<<2
kw= *_i32(a,uint32(c)+40)
*_i32(a,uint32(eC+kw))=ca
kx= *_i32(a,uint32(c)+44)
*_i32(a,uint32(kx+eC))=aP
K=ac+1
t:eD=aP+1
cb= *_i32(a,uint32(c)+32)
if cb<=eD{bg=cb
aQ=K
goto p
}
if K<A+ab{aP=eD
b9=b9+28
ac=K
goto cW
}
bg=cb
aQ=K
goto p
cX:kj=int32(*_u8(a,uint32(k)+8))
if kj==0{goto b
}
kk= *_i32(a,uint32(k))
Fn34280(m,kk)
a=m.M
kl=m.ExcPending
if kl!=0{goto a
}
goto b
G:goto cX
aq:bd=0
b6= *_i32(a,uint32(c)+4)
j2= *_i32(a,uint32(b6)+32)
if j2<=bd{ey=bd
goto cY
}
b7=bd
ev=bd
cZ:j3= *_i32(a,uint32(b6)+28)
be=j3+b7
b8=0
j4= *_i32(a,uint32(q))
j5= *_i32(a,uint32(be))
j6=Fn37990(m,j4,j5)
a=m.M
if j6!=0{av=b8
goto u
}
j7= *_i32(a,uint32(q)+4)
j8= *_i32(a,uint32(be)+4)
j9=Fn37990(m,j7,j8)
a=m.M
if j9!=0{av=b8
goto u
}
ew= *_i32(a,uint32(q)+16)
ka= *_i32(a,uint32(be)+16)
if ew!=ka{av=b8
goto u
}
if 0<ew{av=1
goto u
}
kb= *_i32(a,uint32(q)+8)
kc= *_i32(a,uint32(be)+8)
kd=Fn37990(m,kb,kc)
a=m.M
av=base.B2i32(kd==0)
u:if av!=0{goto c0
}
ex=ev+1
ke= *_i32(a,uint32(b6)+32)
if ex<ke{b7=b7+28
ev=ex
goto cZ
}
c0:ey=base.B2i32(av!=0)
cY:kf= *_i32(a,uint32(k))
ez=kf+Z
if ey!=0{goto c1
}
kh=3
*_u8(a,uint32(ez))=uint8(kh)
aO=z
A=x
aa=aM
ab=au
goto s
cV:jt=int32(*_u8(a,uint32(y)+20))
if jt!=1{goto aq
}
ju= *_i32(a,uint32(c)+24)
jv= *_i32(a,uint32(ju+b4))
jw= *_i32(a,uint32(k))
jx=1
*_u8(a,uint32(jw+Z))=uint8(jx)
jy= *_i32(a,uint32(b))
if 0<jy{bc=x
goto H
}
jz= *_i32(a,uint32(c)+36)
jA=Fn35262(m,jz,q)
a=m.M
jB=m.ExcPending
if jB!=0{goto a
}
if jA!=0{bc=x
goto H
}
jC= *_i32(a,uint32(c)+36)
Fn35258(m,jC,q,0,b)
a=m.M
jD=m.ExcPending
if jD!=0{goto a
}
jE= *_i32(a,uint32(b))
if 0<jE{bc=x
goto H
}
es=x<<2
jF= *_i32(a,uint32(c)+40)
*_i32(a,uint32(es+jF))=q
jG= *_i32(a,uint32(c)+44)
*_i32(a,uint32(jG+es))=0
bc=x+1
H:aO=q
A=bc
aa=jv
ab=au
goto s
c1:kg=2
*_u8(a,uint32(ez))=uint8(kg)
aO=z
A=x
aa=aM
ab=au+1
goto s
cr:kS= *_i32(a,uint32(c)+4)
kT= *_i32(a,uint32(kS)+52)
*_i32(a,uint32(c)+12)=kT
goto cs
ct:kW= *_i32(a,uint32(c))
kX= *_i32(a,uint32(y)+36)
Fn34348(m,d+36,kW,kX,b)
a=m.M
kY=m.ExcPending
if kY!=0{goto a
}
*_i32(a,uint32(d)+32)=d+36
kZ= *_i32(a,uint32(c)+4)
k0= *_i32(a,uint32(c))
k1= *_i32(a,uint32(y)+32)
Fn34348(m,d+4,k0,k1,b)
a=m.M
k2=m.ExcPending
if k2!=0{goto a
}
k3= *_i32(a,uint32(c)+16)
k4= *_i32(a,uint32(c)+20)
k5=Fn34367(m,kZ,d+4,d+32,1,800,k3,k4)
a=m.M
k6=m.ExcPending
if k6!=0{goto a
}
k7= *_i32(a,uint32(d)+16)
if k7!=0{goto c2
}
c3:eH=0
k9= *_i32(a,uint32(b))
if k9<=eH{goto c4
}
eI=eH
c5: *_i32(a,uint32(c)+8)=eI
la= *_i32(a,uint32(d)+48)
if la==0{goto b
}
Fn34468(m,d+36)
a=m.M
lb=m.ExcPending
if lb!=0{goto a
}
goto b
c2:Fn34468(m,d+4)
a=m.M
k8=m.ExcPending
if k8!=0{goto a
}
goto c3
c4:eI=int32(uint32(k5)>>3)&127+1
goto c5
c6: *_i64(a,uint32(j)+56)= -4294967296
*_i32(a,uint32(j)+44)=aJ
eK= *_i32(a,uint32(s))
*_i32(a,uint32(j)+40)=eK
*_i32(a,uint32(j)+48)=0
lm= *_i32(a,uint32(aJ))
ln= *_i32(a,uint32(lm)+12)
ay=m.T0[ln].(func(*base.Module,int32)int32)(m,aJ)
a=m.M
lo=m.ExcPending
if lo!=0{goto a
}
*_i32(a,uint32(j)+52)=ay
lp= *_i32(a,uint32(b))
if 0<lp{goto I
}
lq=int32(*_u8(a,uint32(ay)+4))
if lq==0{goto I
}
lr=int32(*_u8(a,uint32(ay)+4))
switch lr{case 0:eN=9844351
goto ar
case 1:goto c7
case 2:goto c8
default:}
base.Wasm_trap_unreachable()
for{}
bH:lh= *_i32(a,uint32(aJ))
li= *_i32(a,uint32(lh)+8)
lj=m.T0[li].(func(*base.Module,int32)int32)(m,aJ)
a=m.M
lk=m.ExcPending
if lk!=0{goto a
}
if lj!=0{goto c6
}
goto bI
as:t=ax+ -32
C=ax+ -60
h=ax+ -24
eW=0
ly=m.G0
r=ly-32
m.G0=r
lz= *_i32(a,uint32(b))
if eW<lz{goto c9
}
lA= *_i32(a,uint32(s)+8)
cg=lA<<3
bj=eW
eY= -1
da:lB= *_i32(a,uint32(s)+36)
if lB==0{goto at
}
lC= *_i32(a,uint32(C)+24)
if lC==0{goto db
}
dc:lJ=0
*_u8(a,uint32(r)+4)=uint8(lJ)
lK= *_i32(a,uint32(s)+36)
lL=Fn35251(m,lK,C,r+4)
a=m.M
lM=m.ExcPending
if lM!=0{goto a
}
lN=int32(*_u8(a,uint32(r)+4))
if lN==0{goto at
}
if h==0{goto v
}
lO= *_i32(a,uint32(b))
if 0<lO{goto v
}
*_i32(a,uint32(h)+20)=bj
lP= *_i32(a,uint32(h)+8)
if lP==1{goto dd
}
ci= *_i32(a,uint32(h)+16)
if ci!=0{goto de
}
df:e1=Fn34278(m,36)
a=m.M
lU=m.ExcPending
if lU!=0{goto a
}
if e1!=0{goto dg
}
*_i32(a,uint32(b))=7
*_i32(a,uint32(h)+16)=0
v:lY=1
*_u8(a,uint32(t)+4)=uint8(lY)
*_i32(a,uint32(t))=lL
l:m.G0=r+32
mI= *_i32(a,uint32(j)+16)
if mI!=0{goto dh
}
di:fl=0
mK= *_i32(a,uint32(b))
if mK<=fl{goto dj
}
dk:fn= -1
fp=0
fq=fn
fr=fl
fs=fn
ft=g+84
dl: *_u8(a,uint32(B)+16)=uint8(fp)
*_i32(a,uint32(B)+12)=fq
*_i32(a,uint32(B)+8)=fs
*_i32(a,uint32(B))=fr
mP= *_i32(a,uint32(ft))
*_i32(a,uint32(B)+4)=mP
mQ= *_i32(a,uint32(j)+48)
if mQ!=0{goto A
}
cm= *_i32(a,uint32(j)+56)
if cm==0{goto A
}
mR= *_i32(a,uint32(cm))
mS= *_i32(a,uint32(mR)+4)
m.T0[mS].(func(*base.Module,int32))(m,cm)
a=m.M
mT=m.ExcPending
if mT!=0{goto a
}
goto A
dm:Fn34454(m,ax+-60,eK,ay,0,b)
a=m.M
lx=m.ExcPending
if lx!=0{goto a
}
goto as
I:ae=0
*_i32(a,uint32(j)+16)=ae
eP=9844351
*_i32(a,uint32(j)+12)=eP
*_i32(a,uint32(j)+8)=eP
*_i32(a,uint32(j)+4)=9005765
cf=int32(*(*int8)(unsafe.Add(a,_consts[18])))
if uint32((cf-48)&255)<=9{goto dn
}
eT=cf-65
if 25<uint32(eT){af=ae
goto i
}
lv=int32(*(*int8)(unsafe.Add(a,_consts[19])))
eU=lv-65
if 25<uint32(eU){af=ae
goto i
}
lw=int32(*(*uint8)(unsafe.Add(a,_consts[20])))
if lw!=0{af=ae
goto i
}
af=eT*26+eU+1001
i:eV=af
do: *_i64(a,uint32(j)+24)=7
*_i32(a,uint32(j)+20)=eV
goto as
au:lt=int32(*_u8(a,uint32(eO)))
if lt!=0{goto dm
}
goto I
ar:eO=eN
goto au
c7:eN=ay+19
goto ar
c8:ls= *_i32(a,uint32(ay)+28)
eL= *_i32(a,uint32(ls)+4)
if eL!=0{goto dp
}
eM=9844351
dq:eO=eM
goto au
dp:eM=eL
goto dq
dn:eQ=int32(*(*int8)(unsafe.Add(a,_consts[19])))
if uint32((eQ-58)&255)<246{af=ae
goto i
}
eR=int32(*(*int8)(unsafe.Add(a,_consts[20])))
if uint32((eR-58)&255)<246{af=ae
goto i
}
lu=int32(*(*uint8)(unsafe.Add(a,_consts[21])))
if lu!=0{af=ae
goto i
}
eS=10
eV=(cf*eS+eQ)*eS+eR-5327
goto do
c9:eX=0
*_u8(a,uint32(t)+4)=uint8(eX)
*_u8(a,uint32(t))=uint8(eX)
goto l
dr:if bk<0{goto ds
}
mF=1
*_u8(a,uint32(t)+4)=uint8(mF)
mG= *_i32(a,uint32(s)+44)
mH= *_i32(a,uint32(mG+bk<<2))
*_i32(a,uint32(t))=mH
goto l
at:lZ= *_i32(a,uint32(s)+4)
l2= *_i32(a,uint32(s)+40)
l3= *_i32(a,uint32(s)+48)
l4= *_i32(a,uint32(s)+16)
l5= *_i32(a,uint32(s)+20)
cj=Fn34367(m,lZ,C,l2,l3,cg,l4,l5)
a=m.M
l6=m.ExcPending
if l6!=0{goto a
}
if 0<=cj{goto dt
}
e4=cg
bk=eY
du:if h==0{goto J
}
mi= *_i32(a,uint32(s)+12)
e5=e4-mi<<3
if e5<=0{goto J
}
e6= *_i32(a,uint32(h)+4)
mj= *_i32(a,uint32(e6))
mk= *_i32(a,uint32(mj)+8)
ml=m.T0[mk].(func(*base.Module,int32)int32)(m,e6)
a=m.M
mm=m.ExcPending
if mm!=0{goto a
}
if ml==0{goto J
}
e7= *_i32(a,uint32(h)+4)
mn= *_i32(a,uint32(e7))
mo= *_i32(a,uint32(mn)+12)
az=m.T0[mo].(func(*base.Module,int32)int32)(m,e7)
a=m.M
mp=m.ExcPending
if mp!=0{goto a
}
*_i32(a,uint32(h)+12)=az
mq= *_i32(a,uint32(b))
if 0<mq{goto K
}
mr=int32(*_u8(a,uint32(az)+4))
if mr==0{goto K
}
ms= *_i32(a,uint32(h))
mt=int32(*_u8(a,uint32(az)+4))
switch mt{case 0:fa=9844351
goto av
case 1:goto dv
case 2:goto dw
default:}
base.Wasm_trap_unreachable()
for{}
db:eZ= *_i32(a,uint32(C))
lD=Fn37997(m,eZ)
a=m.M
lE=Fn35783(m,eZ,lD)
a=m.M
e0= *_i32(a,uint32(C)+4)
lF=Fn37997(m,e0)
a=m.M
lG=Fn35783(m,e0,lF)
a=m.M
ch=37
lH= *_i32(a,uint32(C)+16)
lI= *_i32(a,uint32(C)+20)
*_i32(a,uint32(C)+24)=((lG+lE*ch)*ch+lH)*ch+lI
goto dc
dd:lQ= *_i32(a,uint32(h)+12)
*_i32(a,uint32(h)+16)=lQ
goto v
de:lR= *_i32(a,uint32(ci))
lS= *_i32(a,uint32(lR)+4)
m.T0[lS].(func(*base.Module,int32))(m,ci)
a=m.M
lT=m.ExcPending
if lT!=0{goto a
}
goto df
dg:lV= *_i32(a,uint32(h)+12)
lW=Fn34402(m,e1,lV)
a=m.M
lX=m.ExcPending
if lX!=0{goto a
}
*_i32(a,uint32(h)+16)=lW
goto v
dt:if h==0{goto L
}
l7= *_i32(a,uint32(b))
if 0<l7{goto aw
}
*_i32(a,uint32(h)+20)=bj
l8= *_i32(a,uint32(h)+8)
if l8==1{goto dx
}
ck= *_i32(a,uint32(h)+16)
if ck!=0{goto dy
}
dz:e2=Fn34278(m,36)
a=m.M
md=m.ExcPending
if md!=0{goto a
}
if e2==0{goto dA
}
me= *_i32(a,uint32(h)+12)
mf=Fn34402(m,e2,me)
a=m.M
mg=m.ExcPending
if mg!=0{goto a
}
*_i32(a,uint32(h)+16)=mf
mh= *_i32(a,uint32(b))
if mh<=0{goto L
}
aw:e3=0
*_u8(a,uint32(t)+4)=uint8(e3)
*_u8(a,uint32(t))=uint8(e3)
goto l
L:e4=cj&1023
bk=int32(uint32(cj)>>10)
goto du
dx:l9= *_i32(a,uint32(h)+12)
*_i32(a,uint32(h)+16)=l9
goto L
dy:ma= *_i32(a,uint32(ck))
mb= *_i32(a,uint32(ma)+4)
m.T0[mb].(func(*base.Module,int32))(m,ck)
a=m.M
mc=m.ExcPending
if mc!=0{goto a
}
goto dz
dA: *_i32(a,uint32(b))=7
*_i32(a,uint32(h)+16)=0
goto aw
J:goto dr
ax:mA=Fn34469(m,C,r+4)
a=m.M
mB=m.ExcPending
if mB!=0{goto a
}
mC= *_i32(a,uint32(r)+16)
if mC!=0{goto dB
}
dC:mE= *_i32(a,uint32(b))
if 0<mE{goto dD
}
cg=e5
bj=bj+1
eY=bk
goto da
dE:Fn34454(m,r+4,ms,az,0,b)
a=m.M
mz=m.ExcPending
if mz!=0{goto a
}
goto ax
K:ag=0
*_i32(a,uint32(r)+16)=ag
fc=9844351
*_i32(a,uint32(r)+12)=fc
*_i32(a,uint32(r)+8)=fc
*_i32(a,uint32(r)+4)=9005765
cl=int32(*(*int8)(unsafe.Add(a,_consts[18])))
if uint32((cl-48)&255)<=9{goto dF
}
fg=cl-65
if 25<uint32(fg){ah=ag
goto j
}
mx=int32(*(*int8)(unsafe.Add(a,_consts[19])))
fh=mx-65
if 25<uint32(fh){ah=ag
goto j
}
my=int32(*(*uint8)(unsafe.Add(a,_consts[20])))
if my!=0{ah=ag
goto j
}
ah=fg*26+fh+1001
j:fi=ah
dG: *_i64(a,uint32(r)+24)=7
*_i32(a,uint32(r)+20)=fi
goto ax
ay:mv=int32(*_u8(a,uint32(fb)))
if mv!=0{goto dE
}
goto K
av:fb=fa
goto ay
dv:fa=az+19
goto av
dw:mu= *_i32(a,uint32(az)+28)
e8= *_i32(a,uint32(mu)+4)
if e8!=0{goto dH
}
e9=9844351
dI:fb=e9
goto ay
dH:e9=e8
goto dI
dF:fd=int32(*(*int8)(unsafe.Add(a,_consts[19])))
if uint32((fd-58)&255)<246{ah=ag
goto j
}
fe=int32(*(*int8)(unsafe.Add(a,_consts[20])))
if uint32((fe-58)&255)<246{ah=ag
goto j
}
mw=int32(*(*uint8)(unsafe.Add(a,_consts[21])))
if mw!=0{ah=ag
goto j
}
ff=10
fi=(cl*ff+fd)*ff+fe-5327
goto dG
dB:Fn34468(m,r+4)
a=m.M
mD=m.ExcPending
if mD!=0{goto a
}
goto dC
dD:fj=0
*_u8(a,uint32(t)+4)=uint8(fj)
*_u8(a,uint32(t))=uint8(fj)
goto l
ds:fk=0
*_u8(a,uint32(t)+4)=uint8(fk)
*_u8(a,uint32(t))=uint8(fk)
goto l
dh:Fn34468(m,ax+-60)
a=m.M
mJ=m.ExcPending
if mJ!=0{goto a
}
goto di
dJ:mM= *_i32(a,uint32(j)+56)
*_i32(a,uint32(j)+56)=0
mN= *_i32(a,uint32(j)+60)
mO= *_i32(a,uint32(s)+24)
fo= *_i32(a,uint32(j)+32)
fp=fm
fq=fo
fr=mM
fs=mN
ft=mO+fo<<2
goto dl
dj:fm=1
mL=int32(*_u8(a,uint32(j)+36))
if mL&fm!=0{goto dJ
}
goto dk
bJ:mV= *_i32(a,uint32(g)+16)
if 0<=mV{goto dK
}
if aT==0{D=bl
goto w
}
*_i32(a,uint32(aT))=0
D=bl
w:fD=156
if b==0{goto x
}
if D<0{goto x
}
m4= *_i32(a,uint32(b))
if 0<m4{goto x
}
if D<fD{goto dL
}
if fD==D{goto dM
}
fF=15
dN:fG=fF
dO: *_i32(a,uint32(b))=fG
x:fH=D
goto bK
dK:if aT==0{goto dP
}
cn= *_i32(a,uint32(g)+8)
bm= *_i32(a,uint32(g)+12)
fu=9844351
mX=int32(*_u8(a,uint32(bm)+4))
switch mX{case 0:co=fu
goto M
case 1:goto dQ
case 2:goto dR
default:}
dS:base.Wasm_trap_unreachable()
for{}
az:m2=int32(*_u8(a,uint32(bn)+4))
switch m2{case 0:fC=9844351
goto aA
case 1:goto dT
case 2:goto dU
default:}
base.Wasm_trap_unreachable()
for{}
dP:mW= *_i32(a,uint32(g)+12)
bn=mW
goto az
dV:if m1==0{goto dW
}
fz=2
dX: *_i32(a,uint32(aT))=fz
bn=bm
goto az
N:m1=Fn37990(m,co,cp)
a=m.M
goto dV
dY:cp=cn+19
goto N
M:mZ=int32(*_u8(a,uint32(cn)+4))
switch mZ{case 0:cp=fu
goto N
case 1:goto dY
case 2:goto dZ
default:goto dS
}
dQ:co=bm+19
goto M
dR:mY= *_i32(a,uint32(bm)+28)
fv= *_i32(a,uint32(mY)+4)
if fv!=0{goto d0
}
fw=9844351
d1:co=fw
goto M
d0:fw=fv
goto d1
dZ:m0= *_i32(a,uint32(cn)+28)
fx= *_i32(a,uint32(m0)+4)
if fx!=0{goto d2
}
fy=9844351
d3:cp=fy
goto N
d2:fy=fx
goto d3
dW:fz=1
goto dX
aB:aA=Fn37997(m,cq)
a=m.M
if 156<aA{D=aA
goto w
}
if aA==0{D=aA
goto w
}
base.MemoryCopy(m,bu,cq,aA)
D=aA
goto w
aA:cq=fC
goto aB
dT:fC=bn+19
goto aA
dU:m3= *_i32(a,uint32(bn)+28)
fA= *_i32(a,uint32(m3)+4)
if fA!=0{goto d4
}
fB=9844351
d5:cq=fB
goto aB
d4:fB=fA
goto d5
dL:fE=0
*_u8(a,uint32(bu+D))=uint8(fE)
m5= *_i32(a,uint32(b))
if m5== -124{fG=fE
goto dO
}
goto x
dM:fF= -124
goto dN
bL:ct=cs
fK=fJ
fL=cs
d6:na= *_i32(a,uint32(E)+24)
cu= *_i32(a,uint32(na+ct))
if cu!=0{goto d7
}
cv=fK
d8:fM=fL+1
if fM<cv{ct=ct+4
fK=cv
fL=fM
goto d6
}
goto bM
d7:nb= *_i32(a,uint32(cu))
nc= *_i32(a,uint32(nb)+4)
m.T0[nc].(func(*base.Module,int32))(m,cu)
a=m.M
nd=m.ExcPending
if nd!=0{goto a
}
ne= *_i32(a,uint32(E)+32)
cv=ne
goto d8
bN:fN=cw-4
fO= *_i32(a,uint32(fN))
if fO!=0{goto d9
}
ea:Fn33742(m,fN)
a=m.M
nj=m.ExcPending
if nj!=0{goto a
}
goto bO
d9:cx=fO*28
eb:fP=cx+cw
nh= *_i32(a,uint32(fP-16))
if nh!=0{goto ec
}
ed:fQ=cx-28
if fQ!=0{cx=fQ
goto eb
}
goto ea
ec:Fn34468(m,fP-28)
a=m.M
ni=m.ExcPending
if ni!=0{goto a
}
goto ed
bP:nq= *_i32(a,uint32(cy))
nr= *_i32(a,uint32(nq)+4)
m.T0[nr].(func(*base.Module,int32))(m,cy)
a=m.M
ns=m.ExcPending
if ns!=0{goto a
}
goto bQ
bS:nt= *_i32(a,uint32(cA))
nu= *_i32(a,uint32(nt)+4)
m.T0[nu].(func(*base.Module,int32))(m,cA)
a=m.M
nv=m.ExcPending
if nv!=0{goto a
}
goto bT
bU:nw= *_i32(a,uint32(cB))
nx= *_i32(a,uint32(nw)+4)
m.T0[nx].(func(*base.Module,int32))(m,cB)
a=m.M
ny=m.ExcPending
if ny!=0{goto a
}
goto bV
bW:nz= *_i32(a,uint32(cC))
nA= *_i32(a,uint32(nz)+4)
m.T0[nA].(func(*base.Module,int32))(m,cC)
a=m.M
nB=m.ExcPending
if nB!=0{goto a
}
goto bX
bY:nC= *_i32(a,uint32(cD))
nD= *_i32(a,uint32(nC)+4)
m.T0[nD].(func(*base.Module,int32))(m,cD)
a=m.M
nE=m.ExcPending
if nE!=0{goto a
}
goto bZ
a2:f6=f3
cE=0
f7=f5
ee:nF= *_i32(a,uint32(ai))
nG= *_i32(a,uint32(nF))
cF= *_i32(a,uint32(nG+cE))
if cF!=0{goto ef
}
cG=f7
eg:f8=f6+1
if f8<cG{f6=f8
cE=cE+12
f7=cG
goto ee
}
f9= *_i32(a,uint32(ai))
if f9==0{goto S
}
bp=f9
goto a3
ef:nH= *_i32(a,uint32(cF))
nI= *_i32(a,uint32(nH)+4)
m.T0[nI].(func(*base.Module,int32))(m,cF)
a=m.M
nJ=m.ExcPending
if nJ!=0{goto a
}
nK= *_i32(a,uint32(ai)+4)
cG=nK
goto eg
a4:nM= *_i32(a,uint32(bp))
Fn34280(m,nM)
a=m.M
nN=m.ExcPending
if nN!=0{goto a
}
goto a5
aK:Fn3097(m,0,8956461)
a=m.M
nU=m.ExcPending
if nU!=0{goto a
}
*_i32(a,uint32(aB)+8)=2
aC=F
goto k
eh:aS=Fn11462(m,(L+28)&-8)
a=m.M
nW=m.ExcPending
if nW!=0{goto a
}
*_i32(a,uint32(aS)+16)=L
*_i64(a,uint32(aS)+8)=0
*_i64(a,uint32(aS))=94489280513
ga=aS+20
if L!=0{goto ei
}
ej: *_i32(a,uint32(aB)+8)=262
*_i32(a,uint32(aB))=aS
nX=0
*_u8(a,uint32(L+ga))=uint8(nX)
aC=F
goto k
aL:nV= *_i32(a,uint32(F)+12)
if nV!=0{goto eh
}
goto aM
ei:base.MemoryCopy(m,ga,F+16,L)
goto ej
}
func Fn22849(m*base.Module,l0 int32,l1 int32){a:=m.M
var N,O,P,s,j,t,Q,R,S,T,U,V,W,X,u,b int32
var Y,k,v,Z,w,aa,ab,ac,ad,l,ae,af,ag,ah,ai,x int32
var aj,ak,al,am,an,ao,ap,aq,ar,as,at,au,av,aw,ax,ay int32
var az,y,aA,aB,z,A,i,B,n,aC,C,D,aD,E,o,p int32
var aE,d,aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS int32
var aT,aU,aV,F,aW,G,e,aX,aY,aZ,a0,a1,a2,a3,a4,a5 int32
var a6,a7,a8,a9,ba,bb,bc,bd,q,be,r,H,f,bf,bg,bh int32
var bi,bj,bk,bl,bm,bn,bo,bp,bq,br,bs,bt,bu,bv,I,bw int32
var bx,c,by,bz,bA,bB,bC,bD,bE,bF,bG,bH,bI,bJ,bK,bL int32
var bM,bN,bO,bP,J,bQ,bR,K,bS,g,bT,bU,bV,bW,bX,bY int32
var bZ,b0,b1,b2,b3,b4,b5,b6,b7,b8,b9,h,ca,cb,cc,cd int32
var ce,cf,cg,ch,ci,cj,ck,cl,cm,cn,co,cp,cq,L,cr,cs int32
var ct,cu,cv,cw,cx,cy,cz,cA,cB,cC,cD,cE,cF,cG,cH,cI int32
var cJ int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=U,ab,au,aw,aQ,aS,a8,ba,bq,bs,bJ,bL,b4,b6,cl,cn
_,_=cD,cF
N=m.G0
O=m.G4
if N-O<65536{goto C
}
P=m.G0
m.G0=P-32
s= *_i32(a,uint32(l1)+8)
if s!=0{goto D
}
E:X=int32(*_u8(a,uint32(l1)+43))
switch X{case 0:goto F
case 1:goto G
default:}
y= *_i32(a,uint32(l1)+44)
if y==0{goto b
}
Fn23322(m,l0,y,1)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
b:q= *_i32(a,uint32(l1)+4)
if q==0{goto h
}
be=int32(*_i16(a,uint32(l1)+34))
if 0<be{goto H
}
c=q
I:by= *_i32(a,uint32(l0)+356)
if uint32(by)<=uint32(c){goto k
}
bz= *_i32(a,uint32(l0)+348)
if uint32(bz)<=uint32(c){goto J
}
bB= *_i32(a,uint32(l0)+352)
if uint32(c)<uint32(bB){goto k
}
bC= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(c))=bC
*_i32(a,uint32(l0)+336)=c
d:bP=int32(*_u8(a,uint32(l1)+43))
if bP!=0{goto l
}
J= *_i32(a,uint32(l1)+52)
if J==0{goto l
}
Fn23061(m,l0,J)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
l:bR= *_i32(a,uint32(l0)+528)
if bR!=0{goto h
}
K=0
*_u16(a,uint32(l1)+34)=uint16(K)
*_i32(a,uint32(l1)+4)=K
bS=int32(*_u8(a,uint32(l1)+43))
if bS!=0{goto h
}
*_i32(a,uint32(l1)+52)=0
h:g= *_i32(a,uint32(l1))
if g==0{goto e
}
if l0==0{goto m
}
bT= *_i32(a,uint32(l0)+356)
if uint32(bT)<=uint32(g){goto n
}
bU= *_i32(a,uint32(l0)+348)
if uint32(bU)<=uint32(g){goto K
}
bW= *_i32(a,uint32(l0)+352)
if uint32(g)<uint32(bW){goto n
}
bX= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(g))=bX
*_i32(a,uint32(l0)+336)=g
e:h= *_i32(a,uint32(l1)+12)
if h==0{goto f
}
if l0==0{goto o
}
ca= *_i32(a,uint32(l0)+356)
if uint32(ca)<=uint32(h){goto p
}
cb= *_i32(a,uint32(l0)+348)
if uint32(cb)<=uint32(h){goto L
}
cd= *_i32(a,uint32(l0)+352)
if uint32(h)<uint32(cd){goto p
}
ce= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(h))=ce
*_i32(a,uint32(l0)+336)=h
f:L= *_i32(a,uint32(l1)+16)
if L!=0{goto M
}
N:if l0==0{goto q
}
cs= *_i32(a,uint32(l0)+356)
if uint32(cs)<=uint32(l1){goto r
}
ct= *_i32(a,uint32(l0)+348)
if uint32(ct)<=uint32(l1){goto O
}
cv= *_i32(a,uint32(l0)+352)
if uint32(l1)<uint32(cv){goto r
}
cw= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(l1))=cw
*_i32(a,uint32(l0)+336)=l1
i:cJ=m.G0
m.G0=cJ+32
return
C:base.Wasm_trap_unreachable()
for{}
D:j=s
P:t= *_i32(a,uint32(j)+20)
Q= *_i32(a,uint32(l0)+528)
if Q!=0{goto s
}
R=int32(*_u8(a,uint32(l1)+43))
if R==1{goto s
}
S= *_i32(a,uint32(j)+24)
T= *_i32(a,uint32(j))
U=Fn23095(m,S+24,T,0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
s:Fn23261(m,l0,j)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if t!=0{j=t
goto P
}
goto E
a:return
G:aB= *_i32(a,uint32(l0)+528)
if aB!=0{goto t
}
z= *_i32(a,uint32(l1)+52)
A=0
*_i32(a,uint32(l1)+52)=A
if z==A{goto t
}
i=z
Q:B= *_i32(a,uint32(i)+24)
n= *_i32(a,uint32(i))
if n==0{goto R
}
aC= *_i32(a,uint32(n)+412)
*_i32(a,uint32(n)+412)=i
C=aC
S: *_i32(a,uint32(i)+24)=C
if B!=0{i=B
goto Q
}
t:D= *_i32(a,uint32(l1)+48)
if D==0{goto b
}
aD= *_i32(a,uint32(l1)+44)
if 0<aD{goto T
}
e=D
U:if l0==0{goto u
}
aX= *_i32(a,uint32(l0)+356)
if uint32(aX)<=uint32(e){goto v
}
aY= *_i32(a,uint32(l0)+348)
if uint32(aY)<=uint32(e){goto V
}
a0= *_i32(a,uint32(l0)+352)
if uint32(e)<uint32(a0){goto v
}
a1= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(e))=a1
*_i32(a,uint32(l0)+336)=e
goto b
F:u= *_i32(a,uint32(l1)+48)
if u==0{goto b
}
b=u
W:Y= *_i32(a,uint32(l0)+528)
if Y!=0{goto w
}
k= *_i32(a,uint32(b)+12)
v= *_i32(a,uint32(b)+16)
if v!=0{goto X
}
Z= *_i32(a,uint32(l1)+60)
if k!=0{goto Y
}
w=b
Z:aa= *_i32(a,uint32(w)+8)
ab=Fn23095(m,Z+56,aa,k)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *_i32(a,uint32(b)+12)
l=ad
aa:if l==0{goto w
}
ae= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l)+16)=ae
w:af= *_i32(a,uint32(b)+28)
Fn23291(m,l0,af)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah= *_i32(a,uint32(b)+32)
Fn23291(m,l0,ah)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
x= *_i32(a,uint32(b)+4)
aj= *_i32(a,uint32(l0)+356)
if uint32(aj)<=uint32(b){goto x
}
ak= *_i32(a,uint32(l0)+348)
if uint32(ak)<=uint32(b){goto ab
}
am= *_i32(a,uint32(l0)+352)
if uint32(b)<uint32(am){goto x
}
an= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(b))=an
*_i32(a,uint32(l0)+336)=b
j:if x!=0{b=x
goto W
}
goto b
X: *_i32(a,uint32(v)+12)=k
l=k
goto aa
Y:w=k
goto Z
x:ao= *_i32(a,uint32(l0)+528)
if ao!=0{goto ac
}
aq= *(*int32)(unsafe.Add(a,_consts[22]))
if aq!=0{goto ad
}
ae:ay= *(*int32)(unsafe.Add(a,_consts[23]))
m.T0[ay].(func(*base.Module,int32))(m,b)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto j
ab:al= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(b))=al
*_i32(a,uint32(l0)+344)=b
goto j
ac:Fn22852(m,l0,b)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto j
ad:ar= *(*int32)(unsafe.Add(a,_consts[24]))
as=m.T0[ar].(func(*base.Module,int32)int32)(m,b)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au=28166848
av= *(*int32)(unsafe.Add(a,_consts[25]))
*(*int32)(unsafe.Add(a,_consts[25]))=av-as
aw=28166884
ax= *(*int32)(unsafe.Add(a,_consts[26]))
*(*int32)(unsafe.Add(a,_consts[26]))=ax-1
goto ae
R: *_i32(a,uint32(l1)+52)=i
C=0
goto S
T:E=0
o=E
p=E
af:if o==1{goto c
}
aE= *_i32(a,uint32(l1)+48)
d= *_i32(a,uint32(aE+p))
if d==0{goto c
}
if l0==0{goto y
}
aF= *_i32(a,uint32(l0)+356)
if uint32(aF)<=uint32(d){goto z
}
aG= *_i32(a,uint32(l0)+348)
if uint32(aG)<=uint32(d){goto ag
}
aI= *_i32(a,uint32(l0)+352)
if uint32(d)<uint32(aI){goto z
}
aJ= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(d))=aJ
*_i32(a,uint32(l0)+336)=d
c:F=o+1
aW= *_i32(a,uint32(l1)+44)
if F<aW{o=F
p=p+4
goto af
}
G= *_i32(a,uint32(l1)+48)
if G==0{goto b
}
e=G
goto U
y:aM= *(*int32)(unsafe.Add(a,_consts[22]))
if aM!=0{goto ah
}
ai:aU= *(*int32)(unsafe.Add(a,_consts[23]))
m.T0[aU].(func(*base.Module,int32))(m,d)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
goto c
z:aK= *_i32(a,uint32(l0)+528)
if aK==0{goto y
}
Fn22852(m,l0,d)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto c
ag:aH= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(d))=aH
*_i32(a,uint32(l0)+344)=d
goto c
ah:aN= *(*int32)(unsafe.Add(a,_consts[24]))
aO=m.T0[aN].(func(*base.Module,int32)int32)(m,d)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ=28166848
aR= *(*int32)(unsafe.Add(a,_consts[25]))
*(*int32)(unsafe.Add(a,_consts[25]))=aR-aO
aS=28166884
aT= *(*int32)(unsafe.Add(a,_consts[26]))
*(*int32)(unsafe.Add(a,_consts[26]))=aT-1
goto ai
u:a4= *(*int32)(unsafe.Add(a,_consts[22]))
if a4!=0{goto aj
}
ak:bc= *(*int32)(unsafe.Add(a,_consts[23]))
m.T0[bc].(func(*base.Module,int32))(m,e)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
goto b
v:a2= *_i32(a,uint32(l0)+528)
if a2==0{goto u
}
Fn22852(m,l0,e)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
goto b
V:aZ= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(e))=aZ
*_i32(a,uint32(l0)+344)=e
goto b
aj:a5= *(*int32)(unsafe.Add(a,_consts[24]))
a6=m.T0[a5].(func(*base.Module,int32)int32)(m,e)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
a8=28166848
a9= *(*int32)(unsafe.Add(a,_consts[25]))
*(*int32)(unsafe.Add(a,_consts[25]))=a9-a6
ba=28166884
bb= *(*int32)(unsafe.Add(a,_consts[26]))
*(*int32)(unsafe.Add(a,_consts[26]))=bb-1
goto ak
H:r=q
H=0
al:f= *_i32(a,uint32(r))
if f==0{goto g
}
if l0==0{goto A
}
bf= *_i32(a,uint32(l0)+356)
if uint32(bf)<=uint32(f){goto B
}
bg= *_i32(a,uint32(l0)+348)
if uint32(bg)<=uint32(f){goto am
}
bi= *_i32(a,uint32(l0)+352)
if uint32(f)<uint32(bi){goto B
}
bj= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(f))=bj
*_i32(a,uint32(l0)+336)=f
g:I=H+1
bw=int32(*_i16(a,uint32(l1)+34))
if I<bw{r=r+12
H=I
goto al
}
bx= *_i32(a,uint32(l1)+4)
c=bx
goto I
A:bm= *(*int32)(unsafe.Add(a,_consts[22]))
if bm!=0{goto an
}
ao:bu= *(*int32)(unsafe.Add(a,_consts[23]))
m.T0[bu].(func(*base.Module,int32))(m,f)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
goto g
B:bk= *_i32(a,uint32(l0)+528)
if bk==0{goto A
}
Fn22852(m,l0,f)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
goto g
am:bh= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(f))=bh
*_i32(a,uint32(l0)+344)=f
goto g
an:bn= *(*int32)(unsafe.Add(a,_consts[24]))
bo=m.T0[bn].(func(*base.Module,int32)int32)(m,f)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
bq=28166848
br= *(*int32)(unsafe.Add(a,_consts[25]))
*(*int32)(unsafe.Add(a,_consts[25]))=br-bo
bs=28166884
bt= *(*int32)(unsafe.Add(a,_consts[26]))
*(*int32)(unsafe.Add(a,_consts[26]))=bt-1
goto ao
k:bD= *_i32(a,uint32(l0)+528)
if bD!=0{goto ap
}
if c==0{goto d
}
bF= *(*int32)(unsafe.Add(a,_consts[22]))
if bF!=0{goto aq
}
ar:bN= *(*int32)(unsafe.Add(a,_consts[23]))
m.T0[bN].(func(*base.Module,int32))(m,c)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
goto d
J:bA= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(c))=bA
*_i32(a,uint32(l0)+344)=c
goto d
ap:Fn22852(m,l0,c)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
goto d
aq:bG= *(*int32)(unsafe.Add(a,_consts[24]))
bH=m.T0[bG].(func(*base.Module,int32)int32)(m,c)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
bJ=28166848
bK= *(*int32)(unsafe.Add(a,_consts[25]))
*(*int32)(unsafe.Add(a,_consts[25]))=bK-bH
bL=28166884
bM= *(*int32)(unsafe.Add(a,_consts[26]))
*(*int32)(unsafe.Add(a,_consts[26]))=bM-1
goto ar
m:b0= *(*int32)(unsafe.Add(a,_consts[22]))
if b0!=0{goto as
}
at:b8= *(*int32)(unsafe.Add(a,_consts[23]))
m.T0[b8].(func(*base.Module,int32))(m,g)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
goto e
n:bY= *_i32(a,uint32(l0)+528)
if bY==0{goto m
}
Fn22852(m,l0,g)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
goto e
K:bV= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(g))=bV
*_i32(a,uint32(l0)+344)=g
goto e
as:b1= *(*int32)(unsafe.Add(a,_consts[24]))
b2=m.T0[b1].(func(*base.Module,int32)int32)(m,g)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
b4=28166848
b5= *(*int32)(unsafe.Add(a,_consts[25]))
*(*int32)(unsafe.Add(a,_consts[25]))=b5-b2
b6=28166884
b7= *(*int32)(unsafe.Add(a,_consts[26]))
*(*int32)(unsafe.Add(a,_consts[26]))=b7-1
goto at
o:ch= *(*int32)(unsafe.Add(a,_consts[22]))
if ch!=0{goto au
}
av:cp= *(*int32)(unsafe.Add(a,_consts[23]))
m.T0[cp].(func(*base.Module,int32))(m,h)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
goto f
p:cf= *_i32(a,uint32(l0)+528)
if cf==0{goto o
}
Fn22852(m,l0,h)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
goto f
L:cc= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(h))=cc
*_i32(a,uint32(l0)+344)=h
goto f
au:ci= *(*int32)(unsafe.Add(a,_consts[24]))
cj=m.T0[ci].(func(*base.Module,int32)int32)(m,h)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
cl=28166848
cm= *(*int32)(unsafe.Add(a,_consts[25]))
*(*int32)(unsafe.Add(a,_consts[25]))=cm-cj
cn=28166884
co= *(*int32)(unsafe.Add(a,_consts[26]))
*(*int32)(unsafe.Add(a,_consts[26]))=co-1
goto av
M:Fn23061(m,l0,L)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
goto N
q:cz= *(*int32)(unsafe.Add(a,_consts[22]))
if cz!=0{goto aw
}
ax:cH= *(*int32)(unsafe.Add(a,_consts[23]))
m.T0[cH].(func(*base.Module,int32))(m,l1)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
goto i
r:cx= *_i32(a,uint32(l0)+528)
if cx==0{goto q
}
Fn22852(m,l0,l1)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
goto i
O:cu= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(l1))=cu
*_i32(a,uint32(l0)+344)=l1
goto i
aw:cA= *(*int32)(unsafe.Add(a,_consts[24]))
cB=m.T0[cA].(func(*base.Module,int32)int32)(m,l1)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
cD=28166848
cE= *(*int32)(unsafe.Add(a,_consts[25]))
*(*int32)(unsafe.Add(a,_consts[25]))=cE-cB
cF=28166884
cG= *(*int32)(unsafe.Add(a,_consts[26]))
*(*int32)(unsafe.Add(a,_consts[26]))=cG-1
goto ax
}
func Fn22853(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,o,p,h,b,f,g,i,q,e,r,s,t,j,u,v int32
var d,w,x,y,k,z,A,B,C,D,E,F,G,H,I,J int32
var K,L,N,O,P,Q,l,R,c,S,T,U,V,W,X,Y int32
var Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak int32
_,_,_,_=K,N,ae,ag
n=m.G0
o=m.G4
if n-o<65536{goto h
}
p=m.G0
m.G0=p-32
h= *_i32(a,uint32(l1)+4)
if h&8454144!=0{c=l1
goto b
}
b=l1
f=h
g=l1+4
i:i= *_i32(a,uint32(b)+16)
if i!=0{goto j
}
e= *_i32(a,uint32(b)+20)
if f&4096!=0{goto k
}
if e!=0{goto l
}
j=f
m:if j&16777216==0{goto c
}
u= *_i32(a,uint32(b)+44)
Fn23323(m,l0,u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c:d= *_i32(a,uint32(b)+12)
if d==0{goto n
}
w=int32(*_u8(a,uint32(b)))
if w==178{goto o
}
x=int32(*_u8(a,uint32(g)+3))
if x&8!=0{goto f
}
y=int32(*_u8(a,uint32(d)+7))
if y&8!=0{goto f
}
k=d+4
z= *_i32(a,uint32(l0)+356)
if uint32(z)<=uint32(b){goto g
}
A= *_i32(a,uint32(l0)+348)
if uint32(A)<=uint32(b){goto p
}
C= *_i32(a,uint32(l0)+352)
if uint32(b)<uint32(C){goto g
}
D= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(b))=D
*_i32(a,uint32(l0)+336)=b
e:l= *_i32(a,uint32(k))
if l&8454144==0{b=d
f=l
g=k
goto i
}
c=d
b:S=int32(*_u8(a,uint32(c)+7))
if S&8==0{goto q
}
d:ak=m.G0
m.G0=ak+32
return
h:base.Wasm_trap_unreachable()
for{}
r:Fn22853(m,l0,d)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
c=b
goto b
j:Fn22853(m,l0,i)
a=m.M
q=m.ExcPending
if q==0{goto c
}
a:return
k:if e==0{goto c
}
Fn23322(m,l0,e,1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto c
l:Fn23061(m,l0,e)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(g))
j=t
goto m
n:c=b
goto b
o:c=b
goto b
f:goto r
g:E= *_i32(a,uint32(l0)+528)
if E!=0{goto s
}
G= *(*int32)(unsafe.Add(a,_consts[22]))
if G!=0{goto t
}
u:P= *(*int32)(unsafe.Add(a,_consts[23]))
m.T0[P].(func(*base.Module,int32))(m,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto e
p:B= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(b))=B
*_i32(a,uint32(l0)+344)=b
goto e
s:Fn22852(m,l0,b)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto e
t:H= *(*int32)(unsafe.Add(a,_consts[24]))
I=m.T0[H].(func(*base.Module,int32)int32)(m,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K=28166848
L= *(*int32)(unsafe.Add(a,_consts[25]))
*(*int32)(unsafe.Add(a,_consts[25]))=L-I
N=28166884
O= *(*int32)(unsafe.Add(a,_consts[26]))
*(*int32)(unsafe.Add(a,_consts[26]))=O-1
goto u
q:T= *_i32(a,uint32(l0)+356)
if uint32(T)<=uint32(c){goto v
}
U= *_i32(a,uint32(l0)+348)
if uint32(U)<=uint32(c){goto w
}
W= *_i32(a,uint32(l0)+352)
if!(uint32(c)<uint32(W)){X= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(c))=X
*_i32(a,uint32(l0)+336)=c
goto d
}
v:Y= *_i32(a,uint32(l0)+528)
if Y!=0{goto x
}
aa= *(*int32)(unsafe.Add(a,_consts[22]))
if aa!=0{goto y
}
z:ai= *(*int32)(unsafe.Add(a,_consts[23]))
m.T0[ai].(func(*base.Module,int32))(m,c)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto d
w:V= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(c))=V
*_i32(a,uint32(l0)+344)=c
goto d
x:Fn22852(m,l0,c)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto d
y:ab= *(*int32)(unsafe.Add(a,_consts[24]))
ac=m.T0[ab].(func(*base.Module,int32)int32)(m,c)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae=28166848
af= *(*int32)(unsafe.Add(a,_consts[25]))
*(*int32)(unsafe.Add(a,_consts[25]))=af-ac
ag=28166884
ah= *(*int32)(unsafe.Add(a,_consts[26]))
*(*int32)(unsafe.Add(a,_consts[26]))=ah-1
goto z
}
func Fn23061(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,j,k,c,d,e,l,b,n,o,p,q,r,s,t int32
var u,v,w,x,y,z,A,B,C,D,f,g,E,F,G,H int32
var I,J,K,L,N,O,P,Q,R,S,T,U,V,W int32
_,_,_,_=y,A,Q,S
h=m.G0
i=m.G4
if h-i<65536{goto f
}
j=m.G0
m.G0=j-32
k= *_i32(a,uint32(l1))
c=l1+8
d=k+1
g:e= *_i32(a,uint32(c))
if e!=0{goto h
}
i:b= *_i32(a,uint32(c+4))
if b==0{goto b
}
n= *_i32(a,uint32(l0)+356)
if uint32(n)<=uint32(b){goto d
}
o= *_i32(a,uint32(l0)+348)
if uint32(o)<=uint32(b){goto j
}
q= *_i32(a,uint32(l0)+352)
if uint32(b)<uint32(q){goto d
}
r= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(b))=r
*_i32(a,uint32(l0)+336)=b
b:f=1
g=d-f
if f<g{c=c+16
d=g
goto g
}
E= *_i32(a,uint32(l0)+356)
if uint32(E)<=uint32(l1){goto e
}
F= *_i32(a,uint32(l0)+348)
if uint32(F)<=uint32(l1){goto k
}
H= *_i32(a,uint32(l0)+352)
if uint32(l1)<uint32(H){goto e
}
I= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(l1))=I
*_i32(a,uint32(l0)+336)=l1
c:W=m.G0
m.G0=W+32
return
f:base.Wasm_trap_unreachable()
for{}
h:Fn22853(m,l0,e)
a=m.M
l=m.ExcPending
if l==0{goto i
}
a:return
d:s= *_i32(a,uint32(l0)+528)
if s!=0{goto l
}
u= *(*int32)(unsafe.Add(a,_consts[22]))
if u!=0{goto m
}
n:C= *(*int32)(unsafe.Add(a,_consts[23]))
m.T0[C].(func(*base.Module,int32))(m,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
j:p= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(b))=p
*_i32(a,uint32(l0)+344)=b
goto b
l:Fn22852(m,l0,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
m:v= *(*int32)(unsafe.Add(a,_consts[24]))
w=m.T0[v].(func(*base.Module,int32)int32)(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y=28166848
z= *(*int32)(unsafe.Add(a,_consts[25]))
*(*int32)(unsafe.Add(a,_consts[25]))=z-w
A=28166884
B= *(*int32)(unsafe.Add(a,_consts[26]))
*(*int32)(unsafe.Add(a,_consts[26]))=B-1
goto n
e:J= *_i32(a,uint32(l0)+528)
if J!=0{goto o
}
L= *(*int32)(unsafe.Add(a,_consts[22]))
if L!=0{goto p
}
q:U= *(*int32)(unsafe.Add(a,_consts[23]))
m.T0[U].(func(*base.Module,int32))(m,l1)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto c
k:G= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(l1))=G
*_i32(a,uint32(l0)+344)=l1
goto c
o:Fn22852(m,l0,l1)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto c
p:N= *(*int32)(unsafe.Add(a,_consts[24]))
O=m.T0[N].(func(*base.Module,int32)int32)(m,l1)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q=28166848
R= *(*int32)(unsafe.Add(a,_consts[25]))
*(*int32)(unsafe.Add(a,_consts[25]))=R-O
S=28166884
T= *(*int32)(unsafe.Add(a,_consts[26]))
*(*int32)(unsafe.Add(a,_consts[26]))=T-1
goto q
}
func Fn23261(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,f,e,g,b,h,i,j,k,l,n,o,p,q,r,s int32
var t,u,v,w,x,y,z,c,A,B,C,D,E,F,G,H int32
var I,J,K,L,N,O,P,Q,R,S,T,U,V,W,X,Y int32
var Z,aa,ab,ac,ad,ae,af,ag,ah,ai int32
_,_,_,_,_,_=t,v,L,O,ad,af
d= *_i32(a,uint32(l1)+36)
if d!=0{goto k
}
l:e= *_i32(a,uint32(l1)+40)
if e!=0{goto m
}
n:b= *_i32(a,uint32(l1)+16)
if b==0{goto b
}
if l0==0{goto e
}
h= *_i32(a,uint32(l0)+356)
if uint32(h)<=uint32(b){goto f
}
i= *_i32(a,uint32(l0)+348)
if uint32(i)<=uint32(b){goto o
}
k= *_i32(a,uint32(l0)+352)
if uint32(b)<uint32(k){goto f
}
l= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(b))=l
*_i32(a,uint32(l0)+336)=b
b:z=int32(*_u8(a,uint32(l1)+55))
if z&16==0{goto c
}
c= *_i32(a,uint32(l1)+32)
if c==0{goto c
}
if l0==0{goto g
}
A= *_i32(a,uint32(l0)+356)
if uint32(A)<=uint32(c){goto h
}
B= *_i32(a,uint32(l0)+348)
if uint32(B)<=uint32(c){goto p
}
D= *_i32(a,uint32(l0)+352)
if uint32(c)<uint32(D){goto h
}
E= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(c))=E
*_i32(a,uint32(l0)+336)=c
d:S= *_i32(a,uint32(l0)+356)
if uint32(S)<=uint32(l1){goto i
}
T= *_i32(a,uint32(l0)+348)
if uint32(T)<=uint32(l1){goto q
}
V= *_i32(a,uint32(l0)+352)
if uint32(l1)<uint32(V){goto i
}
W= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(l1))=W
*_i32(a,uint32(l0)+336)=l1
return
k:Fn22853(m,l0,d)
a=m.M
f=m.ExcPending
if f==0{goto l
}
a:return
m:Fn23061(m,l0,e)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
goto n
e:p= *(*int32)(unsafe.Add(a,_consts[22]))
if p!=0{goto r
}
s:x= *(*int32)(unsafe.Add(a,_consts[23]))
m.T0[x].(func(*base.Module,int32))(m,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
f:n= *_i32(a,uint32(l0)+528)
if n==0{goto e
}
Fn22852(m,l0,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
o:j= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(b))=j
*_i32(a,uint32(l0)+344)=b
goto b
r:q= *(*int32)(unsafe.Add(a,_consts[24]))
r=m.T0[q].(func(*base.Module,int32)int32)(m,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=28166848
u= *(*int32)(unsafe.Add(a,_consts[25]))
*(*int32)(unsafe.Add(a,_consts[25]))=u-r
v=28166884
w= *(*int32)(unsafe.Add(a,_consts[26]))
*(*int32)(unsafe.Add(a,_consts[26]))=w-1
goto s
j:Z= *(*int32)(unsafe.Add(a,_consts[22]))
if Z!=0{goto t
}
u:ah= *(*int32)(unsafe.Add(a,_consts[23]))
m.T0[ah].(func(*base.Module,int32))(m,l1)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
return
c:if l0==0{goto j
}
goto d
g:H= *(*int32)(unsafe.Add(a,_consts[22]))
if H!=0{goto v
}
w:Q= *(*int32)(unsafe.Add(a,_consts[23]))
m.T0[Q].(func(*base.Module,int32))(m,c)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto c
h:F= *_i32(a,uint32(l0)+528)
if F==0{goto g
}
Fn22852(m,l0,c)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto d
p:C= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(c))=C
*_i32(a,uint32(l0)+344)=c
goto d
v:I= *(*int32)(unsafe.Add(a,_consts[24]))
J=m.T0[I].(func(*base.Module,int32)int32)(m,c)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L=28166848
N= *(*int32)(unsafe.Add(a,_consts[25]))
*(*int32)(unsafe.Add(a,_consts[25]))=N-J
O=28166884
P= *(*int32)(unsafe.Add(a,_consts[26]))
*(*int32)(unsafe.Add(a,_consts[26]))=P-1
goto w
i:X= *_i32(a,uint32(l0)+528)
if X==0{goto j
}
Fn22852(m,l0,l1)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
return
q:U= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(l1))=U
*_i32(a,uint32(l0)+344)=l1
return
t:aa= *(*int32)(unsafe.Add(a,_consts[24]))
ab=m.T0[aa].(func(*base.Module,int32)int32)(m,l1)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad=28166848
ae= *(*int32)(unsafe.Add(a,_consts[25]))
*(*int32)(unsafe.Add(a,_consts[25]))=ae-ab
af=28166884
ag= *(*int32)(unsafe.Add(a,_consts[26]))
*(*int32)(unsafe.Add(a,_consts[26]))=ag-1
goto u
}
func Fn23291(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,g,h,c,i,d,j,e,k,f,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A,B,C,D int32
_,_=y,A
if l1!=0{goto d
}
e:return
d:b= *_i32(a,uint32(l1)+28)
g= *_i32(a,uint32(b)+12)
Fn23321(m,l0,g)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
c= *_i32(a,uint32(b)+16)
if c!=0{goto f
}
g:d= *_i32(a,uint32(b)+20)
if d!=0{goto h
}
i:e= *_i32(a,uint32(b)+8)
if e!=0{goto j
}
k:f= *_i32(a,uint32(l1)+12)
if f!=0{goto l
}
m:if l0==0{goto b
}
n= *_i32(a,uint32(l0)+356)
if uint32(n)<=uint32(l1){goto c
}
o= *_i32(a,uint32(l0)+348)
if uint32(o)<=uint32(l1){goto n
}
q= *_i32(a,uint32(l0)+352)
if uint32(l1)<uint32(q){goto c
}
r= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(l1))=r
*_i32(a,uint32(l0)+336)=l1
return
a:return
f:Fn22853(m,l0,c)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
goto g
h:Fn23061(m,l0,d)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto i
j:Fn23322(m,l0,e,1)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto k
l:Fn22853(m,l0,f)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto m
b:u= *(*int32)(unsafe.Add(a,_consts[22]))
if u!=0{goto o
}
p:C= *(*int32)(unsafe.Add(a,_consts[23]))
m.T0[C].(func(*base.Module,int32))(m,l1)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto e
c:s= *_i32(a,uint32(l0)+528)
if s==0{goto b
}
Fn22852(m,l0,l1)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
return
n:p= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(l1))=p
*_i32(a,uint32(l0)+344)=l1
return
o:v= *(*int32)(unsafe.Add(a,_consts[24]))
w=m.T0[v].(func(*base.Module,int32)int32)(m,l1)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y=28166848
z= *(*int32)(unsafe.Add(a,_consts[25]))
*(*int32)(unsafe.Add(a,_consts[25]))=z-w
A=28166884
B= *(*int32)(unsafe.Add(a,_consts[26]))
*(*int32)(unsafe.Add(a,_consts[26]))=B-1
goto p
}
func Fn23321(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,s,t,u,g,l,h,b,v,w,x,y,z,A,B,C int32
var D,E,F,G,H,I,J,K,L,c,N,O,P,Q,R,S int32
var T,U,V,W,X,Y,Z,aa,ab,ac,ad,j,ae,d,n,af int32
var ag,ah,ai,aj,ak,al,am,an,ao,ap,aq,ar,as,at,au,av int32
var aw,ax,e,ay,az,aA,aB,aC,aD,aE,aF,aG,aH,aI,aJ,aK int32
var aL,aM,aN,aO,aP,f,aQ,aR,aS,aT,aU,aV,aW,aX,aY,aZ int32
var a0,a1,a2,a3,a4,a5,a6,a7,o,a8,i,a9,ba,p,bb,k int32
var bc,bd,be,q,bf,bg,bh,bi,bj,bk,bl,bm,bn,bo,bp,bq int32
var br,bs,bt,bu,bv,bw,bx int32
_,_,_,_,_,_,_,_,_,_,_,_=G,I,Y,aa,ar,at,aJ,aL,a1,a3,br,bt
r=m.G0
s=m.G4
if r-s<65536{goto r
}
t=m.G0
m.G0=t-32
if l1!=0{goto s
}
d:bx=m.G0
m.G0=bx+32
return
r:base.Wasm_trap_unreachable()
for{}
s:u= *_i32(a,uint32(l1))
if 0<u{goto t
}
u:bg= *_i32(a,uint32(l0)+356)
if uint32(bg)<=uint32(l1){goto g
}
bh= *_i32(a,uint32(l0)+348)
if uint32(bh)<=uint32(l1){goto v
}
bj= *_i32(a,uint32(l0)+352)
if uint32(l1)<uint32(bj){goto g
}
bk= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(l1))=bk
*_i32(a,uint32(l0)+336)=l1
goto d
t:g=l1+52
l=0
w:h=g-44
b= *_i32(a,uint32(h))
if b==0{goto e
}
v= *_i32(a,uint32(l0)+356)
if uint32(v)<=uint32(b){goto h
}
w= *_i32(a,uint32(l0)+348)
if uint32(w)<=uint32(b){goto x
}
y= *_i32(a,uint32(l0)+352)
if uint32(b)<uint32(y){goto h
}
z= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(b))=z
*_i32(a,uint32(l0)+336)=b
e:c= *_i32(a,uint32(h+4))
if c==0{goto f
}
N= *_i32(a,uint32(l0)+356)
if uint32(N)<=uint32(c){goto i
}
O= *_i32(a,uint32(l0)+348)
if uint32(O)<=uint32(c){goto y
}
Q= *_i32(a,uint32(l0)+352)
if uint32(c)<uint32(Q){goto i
}
R= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(c))=R
*_i32(a,uint32(l0)+336)=c
f:j=h+13
ae=int32(*_u8(a,uint32(j)))
if ae&4!=0{goto z
}
ax=int32(*_u8(a,uint32(g-29)))
if ax&1!=0{goto b
}
e= *_i32(a,uint32(g))
if e==0{goto b
}
ay= *_i32(a,uint32(l0)+356)
if uint32(ay)<=uint32(e){goto j
}
az= *_i32(a,uint32(l0)+348)
if uint32(az)<=uint32(e){goto A
}
aB= *_i32(a,uint32(l0)+352)
if uint32(e)<uint32(aB){goto j
}
aC= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(e))=aC
*_i32(a,uint32(l0)+336)=e
b:aP=int32(*_u8(a,uint32(j)))
if aP&2==0{goto c
}
f= *_i32(a,uint32(g-12))
if f==0{goto c
}
if l0==0{goto k
}
aQ= *_i32(a,uint32(l0)+356)
if uint32(aQ)<=uint32(f){goto l
}
aR= *_i32(a,uint32(l0)+348)
if uint32(aR)<=uint32(f){goto B
}
aT= *_i32(a,uint32(l0)+352)
if uint32(f)<uint32(aT){goto l
}
aU= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(f))=aU
*_i32(a,uint32(l0)+336)=f
c:a7=int32(*_u8(a,uint32(j)))
if a7&8==0{goto m
}
o= *_i32(a,uint32(g-12))
if o==0{goto m
}
Fn23061(m,l0,o)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
m:i= *_i32(a,uint32(h+8))
if i==0{goto n
}
a9= *_i32(a,uint32(l0)+528)
if a9==0{goto C
}
D:Fn22849(m,l0,i)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
n:k= *_i32(a,uint32(h+40))
bc=int32(*_u8(a,uint32(h+14)))
if bc&8!=0{goto E
}
if k==0{goto o
}
Fn22853(m,l0,k)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
o:q=l+1
bf= *_i32(a,uint32(l1))
if q<bf{g=g+48
l=q
goto w
}
goto u
h:A= *_i32(a,uint32(l0)+528)
if A!=0{goto F
}
C= *(*int32)(unsafe.Add(a,_consts[22]))
if C!=0{goto G
}
H:K= *(*int32)(unsafe.Add(a,_consts[23]))
m.T0[K].(func(*base.Module,int32))(m,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto e
x:x= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(b))=x
*_i32(a,uint32(l0)+344)=b
goto e
F:Fn22852(m,l0,b)
a=m.M
B=m.ExcPending
if B==0{goto e
}
a:return
G:D= *(*int32)(unsafe.Add(a,_consts[24]))
E=m.T0[D].(func(*base.Module,int32)int32)(m,b)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G=28166848
H= *(*int32)(unsafe.Add(a,_consts[25]))
*(*int32)(unsafe.Add(a,_consts[25]))=H-E
I=28166884
J= *(*int32)(unsafe.Add(a,_consts[26]))
*(*int32)(unsafe.Add(a,_consts[26]))=J-1
goto H
i:S= *_i32(a,uint32(l0)+528)
if S!=0{goto I
}
U= *(*int32)(unsafe.Add(a,_consts[22]))
if U!=0{goto J
}
K:ac= *(*int32)(unsafe.Add(a,_consts[23]))
m.T0[ac].(func(*base.Module,int32))(m,c)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto f
y:P= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(c))=P
*_i32(a,uint32(l0)+344)=c
goto f
I:Fn22852(m,l0,c)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto f
J:V= *(*int32)(unsafe.Add(a,_consts[24]))
W=m.T0[V].(func(*base.Module,int32)int32)(m,c)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y=28166848
Z= *(*int32)(unsafe.Add(a,_consts[25]))
*(*int32)(unsafe.Add(a,_consts[25]))=Z-W
aa=28166884
ab= *(*int32)(unsafe.Add(a,_consts[26]))
*(*int32)(unsafe.Add(a,_consts[26]))=ab-1
goto K
z:d= *_i32(a,uint32(g))
n= *_i32(a,uint32(d))
if n!=0{goto L
}
M:if l0==0{goto p
}
ag= *_i32(a,uint32(l0)+356)
if uint32(ag)<=uint32(d){goto q
}
ah= *_i32(a,uint32(l0)+348)
if uint32(ah)<=uint32(d){goto N
}
aj= *_i32(a,uint32(l0)+352)
if uint32(d)<uint32(aj){goto q
}
ak= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(d))=ak
*_i32(a,uint32(l0)+336)=d
goto b
L:Fn23322(m,l0,n,1)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto M
p:an= *(*int32)(unsafe.Add(a,_consts[22]))
if an!=0{goto O
}
P:av= *(*int32)(unsafe.Add(a,_consts[23]))
m.T0[av].(func(*base.Module,int32))(m,d)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto b
q:al= *_i32(a,uint32(l0)+528)
if al==0{goto p
}
Fn22852(m,l0,d)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto b
N:ai= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(d))=ai
*_i32(a,uint32(l0)+344)=d
goto b
O:ao= *(*int32)(unsafe.Add(a,_consts[24]))
ap=m.T0[ao].(func(*base.Module,int32)int32)(m,d)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar=28166848
as= *(*int32)(unsafe.Add(a,_consts[25]))
*(*int32)(unsafe.Add(a,_consts[25]))=as-ap
at=28166884
au= *(*int32)(unsafe.Add(a,_consts[26]))
*(*int32)(unsafe.Add(a,_consts[26]))=au-1
goto P
j:aD= *_i32(a,uint32(l0)+528)
if aD!=0{goto Q
}
aF= *(*int32)(unsafe.Add(a,_consts[22]))
if aF!=0{goto R
}
S:aN= *(*int32)(unsafe.Add(a,_consts[23]))
m.T0[aN].(func(*base.Module,int32))(m,e)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto b
A:aA= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(e))=aA
*_i32(a,uint32(l0)+344)=e
goto b
Q:Fn22852(m,l0,e)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto b
R:aG= *(*int32)(unsafe.Add(a,_consts[24]))
aH=m.T0[aG].(func(*base.Module,int32)int32)(m,e)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ=28166848
aK= *(*int32)(unsafe.Add(a,_consts[25]))
*(*int32)(unsafe.Add(a,_consts[25]))=aK-aH
aL=28166884
aM= *(*int32)(unsafe.Add(a,_consts[26]))
*(*int32)(unsafe.Add(a,_consts[26]))=aM-1
goto S
k:aX= *(*int32)(unsafe.Add(a,_consts[22]))
if aX!=0{goto T
}
U:a5= *(*int32)(unsafe.Add(a,_consts[23]))
m.T0[a5].(func(*base.Module,int32))(m,f)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
goto c
l:aV= *_i32(a,uint32(l0)+528)
if aV==0{goto k
}
Fn22852(m,l0,f)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
goto c
B:aS= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(f))=aS
*_i32(a,uint32(l0)+344)=f
goto c
T:aY= *(*int32)(unsafe.Add(a,_consts[24]))
aZ=m.T0[aY].(func(*base.Module,int32)int32)(m,f)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
a1=28166848
a2= *(*int32)(unsafe.Add(a,_consts[25]))
*(*int32)(unsafe.Add(a,_consts[25]))=a2-aZ
a3=28166884
a4= *(*int32)(unsafe.Add(a,_consts[26]))
*(*int32)(unsafe.Add(a,_consts[26]))=a4-1
goto U
C:ba= *_i32(a,uint32(i)+24)
p=ba-1
*_i32(a,uint32(i)+24)=p
if p!=0{goto n
}
goto D
E:Fn22854(m,l0,k)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
goto o
g:bl= *_i32(a,uint32(l0)+528)
if bl!=0{goto V
}
bn= *(*int32)(unsafe.Add(a,_consts[22]))
if bn!=0{goto W
}
X:bv= *(*int32)(unsafe.Add(a,_consts[23]))
m.T0[bv].(func(*base.Module,int32))(m,l1)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
goto d
v:bi= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(l1))=bi
*_i32(a,uint32(l0)+344)=l1
goto d
V:Fn22852(m,l0,l1)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
goto d
W:bo= *(*int32)(unsafe.Add(a,_consts[24]))
bp=m.T0[bo].(func(*base.Module,int32)int32)(m,l1)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
br=28166848
bs= *(*int32)(unsafe.Add(a,_consts[25]))
*(*int32)(unsafe.Add(a,_consts[25]))=bs-bp
bt=28166884
bu= *(*int32)(unsafe.Add(a,_consts[26]))
*(*int32)(unsafe.Add(a,_consts[26]))=bu-1
goto X
}
func Fn23322(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var x,y,z,b,j,k,l,A,B,C,n,D,o,E,p,F int32
var q,G,r,H,c,I,e,s,J,t,K,L,N,O,P,Q int32
var R,S,T,U,V,W,X,Y,Z,aa,ab,ac,u,f,v,ad int32
var w,d,g,h,ae,i,af,ag,ah,ai,aj,ak,al,am,an,ao int32
var ap,aq,ar,as,at,au,av,aw int32
_,_,_,_=X,Z,aq,as
x=m.G0
y=m.G4
if x-y<65536{goto g
}
z=m.G0
m.G0=z-32
if l1!=0{goto h
}
i:aw=m.G0
m.G0=aw+32
return
g:base.Wasm_trap_unreachable()
for{}
h:b=l1
j=base.B2i32(l2==0)
j:k= *_i32(a,uint32(b)+44)
l= *_i32(a,uint32(b)+20)
if l!=0{goto k
}
l:B= *_i32(a,uint32(b)+24)
Fn23321(m,l0,B)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
n= *_i32(a,uint32(b)+28)
if n!=0{goto m
}
n:o= *_i32(a,uint32(b)+32)
if o!=0{goto o
}
p:p= *_i32(a,uint32(b)+36)
if p!=0{goto q
}
r:q= *_i32(a,uint32(b)+40)
if q!=0{goto s
}
t:r= *_i32(a,uint32(b)+52)
if r!=0{goto u
}
v:c= *_i32(a,uint32(b)+56)
if c==0{goto b
}
I= *_i32(a,uint32(c))
if 0<I{goto w
}
x:if l0==0{goto d
}
L= *_i32(a,uint32(l0)+356)
if uint32(L)<=uint32(c){goto e
}
N= *_i32(a,uint32(l0)+348)
if uint32(N)<=uint32(c){goto y
}
P= *_i32(a,uint32(l0)+352)
if uint32(c)<uint32(P){goto e
}
Q= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(c))=Q
*_i32(a,uint32(l0)+336)=c
b:u= *_i32(a,uint32(b)+64)
if u!=0{goto z
}
A:w= *_i32(a,uint32(b)+60)
if w!=0{goto B
}
C:if j!=0{goto c
}
af= *_i32(a,uint32(l0)+356)
if uint32(af)<=uint32(b){goto f
}
ag= *_i32(a,uint32(l0)+348)
if uint32(ag)<=uint32(b){goto D
}
ai= *_i32(a,uint32(l0)+352)
if uint32(b)<uint32(ai){goto f
}
aj= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(b))=aj
*_i32(a,uint32(l0)+336)=b
c:if k!=0{b=k
j=0
goto j
}
goto i
k:Fn23061(m,l0,l)
a=m.M
A=m.ExcPending
if A==0{goto l
}
a:return
m:Fn22853(m,l0,n)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto n
o:Fn23061(m,l0,o)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto p
q:Fn22853(m,l0,p)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto r
s:Fn23061(m,l0,q)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto t
u:Fn22853(m,l0,r)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto v
w:e=c+12
s=0
E:Fn23324(m,l0,e)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
t=s+1
K= *_i32(a,uint32(c))
if t<K{e=e+24
s=t
goto E
}
goto x
d:T= *(*int32)(unsafe.Add(a,_consts[22]))
if T!=0{goto F
}
G:ab= *(*int32)(unsafe.Add(a,_consts[23]))
m.T0[ab].(func(*base.Module,int32))(m,c)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
e:R= *_i32(a,uint32(l0)+528)
if R==0{goto d
}
Fn22852(m,l0,c)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
y:O= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(c))=O
*_i32(a,uint32(l0)+344)=c
goto b
F:U= *(*int32)(unsafe.Add(a,_consts[24]))
V=m.T0[U].(func(*base.Module,int32)int32)(m,c)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X=28166848
Y= *(*int32)(unsafe.Add(a,_consts[25]))
*(*int32)(unsafe.Add(a,_consts[25]))=Y-V
Z=28166884
aa= *(*int32)(unsafe.Add(a,_consts[26]))
*(*int32)(unsafe.Add(a,_consts[26]))=aa-1
goto G
z:f=u
H:v= *_i32(a,uint32(f)+36)
Fn23323(m,l0,f)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if v!=0{f=v
goto H
}
goto A
B:d=w
I:g= *_i32(a,uint32(d)+32)
if g!=0{goto J
}
i=d
K:if i!=0{d=i
goto I
}
goto C
J:h= *_i32(a,uint32(d)+36)
*_i32(a,uint32(g))=h
if h!=0{goto L
}
M: *_i32(a,uint32(d)+32)=0
ae= *_i32(a,uint32(b)+60)
i=ae
goto K
L: *_i32(a,uint32(h)+32)=g
goto M
f:ak= *_i32(a,uint32(l0)+528)
if ak!=0{goto N
}
am= *(*int32)(unsafe.Add(a,_consts[22]))
if am!=0{goto O
}
P:au= *(*int32)(unsafe.Add(a,_consts[23]))
m.T0[au].(func(*base.Module,int32))(m,b)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto c
D:ah= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(b))=ah
*_i32(a,uint32(l0)+344)=b
goto c
N:Fn22852(m,l0,b)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto c
O:an= *(*int32)(unsafe.Add(a,_consts[24]))
ao=m.T0[an].(func(*base.Module,int32)int32)(m,b)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq=28166848
ar= *(*int32)(unsafe.Add(a,_consts[25]))
*(*int32)(unsafe.Add(a,_consts[25]))=ar-ao
as=28166884
at= *(*int32)(unsafe.Add(a,_consts[26]))
*(*int32)(unsafe.Add(a,_consts[26]))=at-1
goto P
}
func Fn23323(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,k,g,l,h,n,i,o,j,p,b,q,r,s int32
var t,u,v,w,x,y,z,A,B,C,D,E,F,G,c,H int32
var I,J,K,L,N,O,P,Q,R,S,T,U,V,W,X,Y int32
var Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao int32
var ap int32
_,_,_,_,_,_=B,D,T,V,ak,am
if l1!=0{goto j
}
k:return
j:d= *_i32(a,uint32(l1)+32)
if d!=0{goto l
}
m:f= *_i32(a,uint32(l1)+40)
if f!=0{goto n
}
o:g= *_i32(a,uint32(l1)+8)
if g!=0{goto p
}
q:h= *_i32(a,uint32(l1)+12)
if h!=0{goto r
}
s:i= *_i32(a,uint32(l1)+28)
if i!=0{goto t
}
u:j= *_i32(a,uint32(l1)+24)
if j!=0{goto v
}
w:b= *_i32(a,uint32(l1))
if b==0{goto b
}
if l0==0{goto d
}
q= *_i32(a,uint32(l0)+356)
if uint32(q)<=uint32(b){goto e
}
r= *_i32(a,uint32(l0)+348)
if uint32(r)<=uint32(b){goto x
}
t= *_i32(a,uint32(l0)+352)
if uint32(b)<uint32(t){goto e
}
u= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(b))=u
*_i32(a,uint32(l0)+336)=b
b:c= *_i32(a,uint32(l1)+4)
if c!=0{goto y
}
z:if l0==0{goto f
}
c:Z= *_i32(a,uint32(l0)+356)
if uint32(Z)<=uint32(l1){goto g
}
aa= *_i32(a,uint32(l0)+348)
if uint32(aa)<=uint32(l1){goto A
}
ac= *_i32(a,uint32(l0)+352)
if uint32(l1)<uint32(ac){goto g
}
ad= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(l1))=ad
*_i32(a,uint32(l0)+336)=l1
return
l:e= *_i32(a,uint32(l1)+36)
*_i32(a,uint32(d))=e
if e!=0{goto B
}
C: *_i32(a,uint32(l1)+32)=0
goto m
B: *_i32(a,uint32(e)+32)=d
goto C
n:Fn22853(m,l0,f)
a=m.M
k=m.ExcPending
if k==0{goto o
}
a:return
p:Fn23061(m,l0,g)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto q
r:Fn23061(m,l0,h)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto s
t:Fn22853(m,l0,i)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto u
v:Fn22853(m,l0,j)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto w
d:x= *(*int32)(unsafe.Add(a,_consts[22]))
if x!=0{goto D
}
E:F= *(*int32)(unsafe.Add(a,_consts[23]))
m.T0[F].(func(*base.Module,int32))(m,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
e:v= *_i32(a,uint32(l0)+528)
if v==0{goto d
}
Fn22852(m,l0,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
x:s= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(b))=s
*_i32(a,uint32(l0)+344)=b
goto b
D:y= *(*int32)(unsafe.Add(a,_consts[24]))
z=m.T0[y].(func(*base.Module,int32)int32)(m,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B=28166848
C= *(*int32)(unsafe.Add(a,_consts[25]))
*(*int32)(unsafe.Add(a,_consts[25]))=C-z
D=28166884
E= *(*int32)(unsafe.Add(a,_consts[26]))
*(*int32)(unsafe.Add(a,_consts[26]))=E-1
goto E
f:ag= *(*int32)(unsafe.Add(a,_consts[22]))
if ag!=0{goto F
}
G:ao= *(*int32)(unsafe.Add(a,_consts[23]))
m.T0[ao].(func(*base.Module,int32))(m,l1)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto k
y:if l0==0{goto h
}
H= *_i32(a,uint32(l0)+356)
if uint32(H)<=uint32(c){goto i
}
I= *_i32(a,uint32(l0)+348)
if uint32(I)<=uint32(c){goto H
}
K= *_i32(a,uint32(l0)+352)
if uint32(c)<uint32(K){goto i
}
L= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(c))=L
*_i32(a,uint32(l0)+336)=c
goto c
h:P= *(*int32)(unsafe.Add(a,_consts[22]))
if P!=0{goto I
}
J:X= *(*int32)(unsafe.Add(a,_consts[23]))
m.T0[X].(func(*base.Module,int32))(m,c)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto z
i:N= *_i32(a,uint32(l0)+528)
if N==0{goto h
}
Fn22852(m,l0,c)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto c
H:J= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(c))=J
*_i32(a,uint32(l0)+344)=c
goto c
I:Q= *(*int32)(unsafe.Add(a,_consts[24]))
R=m.T0[Q].(func(*base.Module,int32)int32)(m,c)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T=28166848
U= *(*int32)(unsafe.Add(a,_consts[25]))
*(*int32)(unsafe.Add(a,_consts[25]))=U-R
V=28166884
W= *(*int32)(unsafe.Add(a,_consts[26]))
*(*int32)(unsafe.Add(a,_consts[26]))=W-1
goto J
g:ae= *_i32(a,uint32(l0)+528)
if ae==0{goto f
}
Fn22852(m,l0,l1)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
return
A:ab= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(l1))=ab
*_i32(a,uint32(l0)+344)=l1
return
F:ah= *(*int32)(unsafe.Add(a,_consts[24]))
ai=m.T0[ah].(func(*base.Module,int32)int32)(m,l1)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak=28166848
al= *(*int32)(unsafe.Add(a,_consts[25]))
*(*int32)(unsafe.Add(a,_consts[25]))=al-ai
am=28166884
an= *(*int32)(unsafe.Add(a,_consts[26]))
*(*int32)(unsafe.Add(a,_consts[26]))=an-1
goto G
}
func Fn23324(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,e,d,f,b,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x int32
_,_=s,u
c= *_i32(a,uint32(l1)+4)
if c!=0{goto d
}
e:d= *_i32(a,uint32(l1)+8)
if d!=0{goto f
}
g:b= *_i32(a,uint32(l1))
if b!=0{goto h
}
i:return
d:Fn23061(m,l0,c)
a=m.M
e=m.ExcPending
if e==0{goto e
}
a:return
f:Fn23322(m,l0,d,1)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
goto g
h:if l0==0{goto b
}
g= *_i32(a,uint32(l0)+356)
if uint32(g)<=uint32(b){goto c
}
h= *_i32(a,uint32(l0)+348)
if uint32(h)<=uint32(b){goto j
}
j= *_i32(a,uint32(l0)+352)
if uint32(b)<uint32(j){goto c
}
k= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(b))=k
*_i32(a,uint32(l0)+336)=b
return
b:o= *(*int32)(unsafe.Add(a,_consts[22]))
if o!=0{goto k
}
l:w= *(*int32)(unsafe.Add(a,_consts[23]))
m.T0[w].(func(*base.Module,int32))(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto i
c:l= *_i32(a,uint32(l0)+528)
if l==0{goto b
}
Fn22852(m,l0,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
return
j:i= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(b))=i
*_i32(a,uint32(l0)+344)=b
return
k:p= *(*int32)(unsafe.Add(a,_consts[24]))
q=m.T0[p].(func(*base.Module,int32)int32)(m,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s=28166848
t= *(*int32)(unsafe.Add(a,_consts[25]))
*(*int32)(unsafe.Add(a,_consts[25]))=t-q
u=28166884
v= *(*int32)(unsafe.Add(a,_consts[26]))
*(*int32)(unsafe.Add(a,_consts[26]))=v-1
goto l
}
func Fn23898(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var jQ,jR,jS,b,bC,jT,jU,c8,a2,jV,jW,ah,jX,c9,jY,jZ int32
var j0,j1,j2,da,j3,bD,j4,j5,t,D,j6,db,j7,j8,a3,j9 int32
var dc,ka,kb,dd,kc,kd,p,de,df,ke,ai,a4,E,u,kf,kg int32
var kh,dg,dh,di,bE,bF,dj,dk,dl,dm,bG,aj,dn,ki,kj,do int32
var dp,kk,dq,ak,bH,al,dr,kl,km,kn,ko,kp,bI,am,bJ,ds int32
var an,kq,kr,ao,ks,kt,ku,dt,du,kv,kw,dv,dw,ap,dx,kx int32
var ky,kz,dy,dz,kA,dA,dB,kB,dC,kC,kD,kE,kF,kG,dD,dE int32
var kH,kI,a5,bK,dF,kJ,kK,dG,a6,kL,kM,aq,kN,dH,kO,kP int32
var kQ,kR,kS,kT,kU,dI,kV,dJ,kW,kX,dK,kY,a7,bL,dL,kZ int32
var k0,a8,bM,dM,k1,k2,k3,k4,k5,k6,dN,a9,k7,k8,ar,k9 int32
var dO,la,lb,lc,ld,le,dP,lf,dQ,lg,lh,li,lj,lk,as,at int32
var F,dR,G,dS,dT,ll,lm,ln,lo,lp,au,d,bN,lq,lr,ls int32
var e,j,lt,q,s,ba,dU,bO,dV,dW,lu,dX,lv,lw,lx,ly int32
var lz,bb,dY,bP,dZ,lA,lB,d0,d1,lC,lD,d2,d3,av,d4,lE int32
var lF,lG,d5,d6,lH,d7,d8,lI,d9,lJ,lK,lL,lM,lN,ea,eb int32
var lO,bQ,lP,lQ,lR,bc,ec,bR,ed,lS,lT,ee,ef,lU,lV,eg int32
var eh,aw,ei,lW,lX,lY,ej,ek,lZ,el,em,l4,en,l5,l6,l7 int32
var l8,l9,eo,ep,ma,eq,mb,mc,md,bd,er,bS,es,me,et,mf int32
var mg,mh,mi,be,eu,bT,ev,mj,mk,ew,ml,mm,mn,ex,ey,mo int32
var mp,mq,mr,ez,bf,eA,bU,eB,eC,ms,mt,mu,eD,mv,mw,bV int32
var bW,eE,ax,mx,o,r,eF,bg,my,mz,ay,bh,H,v,mA,mB int32
var mC,eG,eH,eI,bX,bY,eJ,eK,eL,eM,bZ,az,eN,mD,mE,eO int32
var eP,mF,eQ,aA,mG,aB,bi,I,w,mH,mI,mJ,eR,eS,eT,b0 int32
var b1,eU,eV,eW,eX,b2,aC,eY,mK,mL,eZ,e0,mM,e1,aD,n int32
var mN,e2,mO,mP,mQ,mR,mS,mT,mU,mV,mW,mX,mY,mZ,m0,m1 int32
var m2,m3,m4,m5,m6,e3,m7,aE,bj,J,x,m8,m9,na,e4,e5 int32
var e6,b3,b4,e7,e8,e9,fa,b5,aF,fb,nb,nc,fc,fd,nd,fe int32
var aG,ne,aH,bk,K,y,nf,ng,nh,ff,fg,fh,b6,b7,fi,fj int32
var fk,fl,b8,aI,fm,ni,nj,fn,fo,nk,fp,aJ,bl,b9,ca,nl int32
var nm,nn,fq,no,fr,fs,np,ft,cb,fu,fv,fw,fx,fy,nq,nr int32
var ns,nt,nu,cc,nv,fz,fA,nw,nx,fB,fC,fD,fE,aK,fF,fG int32
var ny,fH,nz,cd,bm,ce,fI,bn,nA,nB,aL,nC,nD,fJ,fK,nE int32
var nF,fL,fM,aM,fN,nG,nH,nI,fO,fP,nJ,fQ,fR,nK,fS,nL int32
var nM,nN,nO,nP,fT,fU,nQ,fV,fW,cf,nR,fX,nS,aN,bo,L int32
var z,nT,nU,nV,fY,fZ,f0,cg,ch,f1,f2,f3,f4,ci,aO,f5 int32
var nW,nX,f6,f7,nY,f8,aP,cj,f9,bp,nZ,n0,n1,f,n2,n3 int32
var ga,gb,n4,n5,gc,gd,aQ,ge,n6,n7,n8,gf,gg,n9,gh,gi int32
var oa,gj,ob,oc,od,oe,of,gk,gl,og,oh,oi,gm,gn,oj,ok int32
var gp,gq,aR,gr,ol,om,on,gs,gt,oo,gu,gv,op,gw,oq,or int32
var os,ot,ou,gx,gy,ov,gz,gA,gB,aS,ow,ox,oy,ck,oz,oA int32
var oB,gC,gD,oC,oD,gE,gF,aT,gG,oE,oF,oG,gH,gI,oH,gJ int32
var gK,oI,gL,oJ,oK,oL,oM,oN,gM,gN,oO,gO,gP,cl,bq,cm int32
var oP,br,gQ,gR,gS,oQ,gT,gU,oR,oS,gV,gW,oT,oU,oV,gX int32
var oW,gY,gZ,oX,g0,cn,g1,g2,g3,g4,g5,oY,oZ,o0,o1,o2 int32
var co,o3,g6,g7,o4,g8,o5,bs,o6,g9,o7,cp,o8,o9,pa,pb int32
var ha,pc,hb,hc,pd,hd,cq,he,hf,hg,hh,hi,pe,pf,pg,ph int32
var pi,cr,pj,hj,hk,pk,hl,pl,hm,hn,bt,ho,cs,pm,pn,po int32
var ct,pp,pq,pr,hp,hq,ps,pt,hr,hs,aU,ht,pu,pv,pw,hu int32
var hv,px,hw,hx,py,hy,pz,pA,pB,pC,pD,hz,hA,pE,hB,hC int32
var hD,cu,pF,cv,pG,cw,pH,cx,pI,cy,pJ,cz,pK,cA,pL,cB int32
var pM,h,i,pN,pO,hE,bu,hF,cC,hG,pP,pQ,bv,hH,cD,hI int32
var pR,pS,pT,pU,pV,pW,pX,pY,pZ,cE,p0,p1,hJ,p2,hK,hL int32
var p3,hM,cF,hN,hO,hP,hQ,hR,hS,p4,N,p5,cG,p6,p7,bw int32
var cH,hT,p8,p9,bx,cI,hU,qa,qb,by,cJ,hV,qc,qd,qe,cK int32
var qf,cL,qg,cM,qh,cN,qi,cO,qj,cP,qk,k,l,ql,qm,qn int32
var qo,qp,qq,hW,qr,hX,hY,qs,hZ,cQ,h0,h1,h2,h3,h4,qt int32
var qu,qv,qw,qx,cR,qy,h5,h6,qz,h7,qA,qB,h8,h9,qC,qD int32
var ia,ib,aV,ic,qE,qF,qG,id,ie,qH,ig,ih,qI,ii,qJ,qK int32
var qL,qM,qN,ij,ik,qO,il,bz,im,cS,in,qP,qQ,qR,qS,qT int32
var io,ip,qU,qV,iq,ir,aW,is,qW,qX,qY,it,iu,qZ,iv,iw int32
var q0,ix,q1,q2,q3,q4,q5,iy,iz,q6,cT,q7,q8,q9,g,ra int32
var rb,iA,iB,rc,rd,iC,iD,aX,iE,re,rf,rg,iF,iG,rh,iH int32
var iI,ri,iJ,rj,rk,rl,rm,rn,iK,iL,ro,rp,rq,rr,rs,rt int32
var A,iM,ru,rv,iN,iO,rw,rx,iP,iQ,aY,iR,ry,rz,rA,iS int32
var iT,rB,iU,iV,rC,iW,rD,rE,rF,rG,rH,iX,iY,rI,iZ,rJ int32
var bA,rK,rL,rM,c int32
var O,i0,cU,rN,cV,rO,P,i1,i2,i3,cW,rP,cX,i4,cY,rQ int64
var cZ,i5,Q,i6,i7,R,i8,i9,rR,rS,c0,ja,S,jb,rT,rU int64
var T,jc,jd,rV,U,V,je,jf,rW,W,jg,jh,rX,ji,jj,X int64
var jk,jl,jm,Y,jn,rY,rZ,jo,Z,jp,r0,r1,aa,jq,jr,r2 int64
var js,ab,jt,ju,jv,ac,jw,r3,r4,ad,jx,jy,jz,jA,r5,jB int64
var c1,jC,ae,jD,jE,jF,jG,jH,aZ,c2,af,jI,jJ,r6,jK,a0 int64
var ag,jL,jM,r7 int64
var r8,c3,r9,sa,B,sb,sc,c4,sd,c5,bB,c6,se,sf,sg,c7 float64
var sh,si,sj,sk,C,jN,jO,sl,a1,sm,sn,so,sp float64
var jP,sq float32
_,_,_=lr,m0,m2
jQ=m.G0
jR=m.G4
if jQ-jR<65536{goto ax
}
jS=m.G0
b=jS-176
m.G0=b
O=0
*_i64(a,uint32(l3)+40)=O
*_i64(a,uint32(l3)+32)=O
*_i64(a,uint32(l3)+24)=O
*_i64(a,uint32(l3)+16)=O
*_i64(a,uint32(l3)+8)=O
*_i64(a,uint32(l3))=O
if l1==0{goto ay
}
t= *_i32(a,uint32(l2))
D=int32(*_u16(a,uint32(t)+16))
j6=int32(*_u8(a,uint32(D&63)+uint32(_consts[27])))
db=1
if uint32((j6-db)&255)<=uint32(db){goto az
}
dc=514
if D&dc!=dc{goto K
}
ka=int32(*_u8(a,uint32(t)+18))
if ka!=1{goto K
}
kb= *_i32(a,uint32(t)+8)
p=kb
aA:if p==0{goto aB
}
de=int32(*_u8(a,uint32(p)))
*_i32(a,uint32(b)+88)=b+112
*_i32(a,uint32(b)+84)=b+116
*_i32(a,uint32(b)+80)=b+120
df=p+base.B2i32(de==45)
ke=m.G0
ai=ke-16
*_i32(a,uint32(ai)+12)=b+80
a4=df
E=9091588
u=0
aC:kf=int32(*_u8(a,uint32(E)+1))
kg=int32(*_i8(a,uint32(E)+2))
kh=int32(*_u16(a,uint32(kg<<1)+uint32(_consts[28])))
dg=int32(*_u8(a,uint32(E)+3))
dh=int32(*_u8(a,uint32(E)))
if dh==48{goto aD
}
di=dh-49
bE=a4
bF=di
dj=0
aE:dk=int32(*_u8(a,uint32(bE)))
if uint32((dk-58)&255)<246{ak=u
goto h
}
dl=1
dm=dj*10+dk-48
if bF&255!=0{bE=bE+dl
bF=bF-dl
dj=dm
goto aE
}
bG=a4+di&255+1
aj=dm
aF:if aj<base.I32_extend8_s(kf-48){ak=u
goto h
}
if kh<aj{ak=u
goto h
}
if dg==0{goto aG
}
kj=int32(*_u8(a,uint32(bG)))
if dg!=kj{ak=u
goto h
}
do= *_i32(a,uint32(ai)+12)
dp=4
*_i32(a,uint32(ai)+12)=do+dp
kk= *_i32(a,uint32(do))
*_i32(a,uint32(kk))=aj
dq=1
a4=bG+dq
E=E+dp
u=u+dq
goto aC
ax:base.Wasm_trap_unreachable()
for{}
a:m.G0=b+176
return c
f:if 2<=l1{goto aH
}
aI:ru=int32(*_u8(a,uint32(l3)+40))
if ru!=0{goto p
}
rv=int32(*_u8(a,uint32(l3)+41))
if rv==0{goto aJ
}
iO= *_i32(a,uint32(l3)+8)
if uint32(iO-10000)<4294952583{goto aK
}
rw= *_i32(a,uint32(l3)+16)
rx= *_i32(a,uint32(l3)+12)
iP=iO
iQ=rw
aY=rx
aL:iR=int32(*_u8(a,uint32(l3)+44))
if iR&1==0{goto aM
}
aK:ag=0
*_i64(a,uint32(l3)+40)=ag
*_i64(a,uint32(l3)+32)=ag
*_i64(a,uint32(l3)+24)=ag
*_i64(a,uint32(l3)+16)=ag
*_i64(a,uint32(l3)+8)=ag
*_i64(a,uint32(l3))=ag
ry=2
*_u8(a,uint32(l3)+44)=uint8(ry)
aN:iZ=1
rJ=int32(*_u8(a,uint32(l3)+44))
if rJ&2!=0{c=iZ
goto a
}
r7= *_i64(a,uint32(l3))
if 464269060799999<uint64(r7){c=iZ
goto a
}
bA=0
if l1!=1{c=bA
goto a
}
rK=int32(*_u8(a,uint32(l3)+41))
if rK==0{c=bA
goto a
}
rL= *_i32(a,uint32(l3)+16)
if rL<29{c=bA
goto a
}
rM=0
*_u8(a,uint32(l3)+41)=uint8(rM)
c=bA
goto a
aO:bB= *_f64(a,uint32(b)+168)
*_f64(a,uint32(l3)+32)=bB
li=int32(*_u8(a,uint32(l3)+44))
lj=li|1
*_u8(a,uint32(l3)+44)=uint8(lj)
if base.F64_ge(bB,float64(0))==0{goto f
}
if base.F64_lt(bB,float64(5.3734845e+06))==0{goto f
}
lk=1
*_u8(a,uint32(l3)+40)=uint8(lk)
*_i64(a,uint32(l3))=base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(bB,float64(8.64e+07)),float64(0.5)))
goto f
i:c=1
goto a
L: *_i64(a,uint32(l3))=0
goto i
aP: *_i64(a,uint32(a6))=0
goto L
aQ:i5=0
*_i64(a,uint32(a2))=i5
*_i64(a,uint32(l3))=i5
c=bC
goto a
ay:bC=1
jT=Fn23910(m,l0)
a=m.M
jU=m.ExcPending
if jU!=0{goto b
}
if jT==0{c=bC
goto a
}
c8= *_i32(a,uint32(l0)+12)
i0= *_i64(a,uint32(c8)+56)
if i0==0{goto aR
}
cV=i0
aS: *_i64(a,uint32(l3))=cV
if cV<=0{c=bC
goto a
}
j3=1
*_u16(a,uint32(l3)+40)=uint16(j3)
bD=0
*_u8(a,uint32(l3)+42)=uint8(bD)
*_i32(a,uint32(l3)+28)=bD
j4=int32(*_u8(a,uint32(l3)+44))
j5=j4&231|8
*_u8(a,uint32(l3)+44)=uint8(j5)
c=bD
goto a
b:return 0
aR:a2=c8+56
jV= *_i32(a,uint32(l0))
jW= *_i32(a,uint32(jV)+20)
ah= *_i32(a,uint32(jW))
jX= *_i32(a,uint32(ah))
if jX<2{goto M
}
c9= *_i32(a,uint32(ah)+72)
if c9==0{goto M
}
jY=m.T0[c9].(func(*base.Module,int32,int32)int32)(m,ah,a2)
a=m.M
jZ=m.ExcPending
if jZ!=0{goto b
}
da=jY
aT:if da!=0{goto aQ
}
rN= *_i64(a,uint32(a2))
cV=rN
goto aS
M:j0= *_i32(a,uint32(ah)+64)
j1=m.T0[j0].(func(*base.Module,int32,int32)int32)(m,ah,b+120)
a=m.M
j2=m.ExcPending
if j2!=0{goto b
}
r8= *_f64(a,uint32(b)+120)
c3=base.F64_mul(r8,float64(8.64e+07))
if base.F64_lt(c3,float64(-9.223372036854775e+18))!=0{cU=int64(-9223372036854775807-1)
goto N
}
if base.F64_gt(c3,float64(9.223372036854775e+18))!=0{cU=9223372036854775807
goto N
}
cU=base.I64_trunc_sat_f64_s(c3)
N: *_i64(a,uint32(a2))=cU
da=j1
goto aT
az:if D&8!=0{goto aU
}
if D&36!=0{goto aV
}
if D&18==0{B=float64(0)
a3=1
goto E
}
sa=Fn22865(m,t)
a=m.M
j7=m.ExcPending
if j7!=0{goto b
}
j8=int32(*_u8(a,uint32(l3)+44))
B=sa
a3=j8|1
E: *_u8(a,uint32(l3)+44)=uint8(a3)
*_f64(a,uint32(l3)+32)=B
if base.F64_ge(B,float64(0))==0{goto f
}
if base.F64_lt(B,float64(5.3734845e+06))==0{goto f
}
j9=1
*_u8(a,uint32(l3)+40)=uint8(j9)
*_i64(a,uint32(l3))=base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(B,float64(8.64e+07)),float64(0.5)))
goto f
aU:r9= *_f64(a,uint32(t))
B=r9
a3=1
goto E
aV:rO= *_i64(a,uint32(t))
B=base.F64_convert_i64_s(rO)
a3=1
goto E
K:dd=1
if D&dd!=0{c=dd
goto a
}
kc=Fn22866(m,t,1)
a=m.M
kd=m.ExcPending
if kd!=0{goto b
}
p=kc
goto aA
aB:c=1
goto a
O:kI=Fn23912(m,p,l3)
a=m.M
if kI==0{goto f
}
a5=0
aW:bK=int32(*_u8(a,uint32(a5+p)))
dF=int32(*_u8(a,uint32(a5)+uint32(_consts[29])))
if bK==dF{goto aX
}
kQ=int32(*_u8(a,uint32(bK)+uint32(_consts[30])))
kR=int32(*_u8(a,uint32(dF)+uint32(_consts[30])))
if kQ!=kR{goto P
}
aY:a5=a5+1
goto aW
aZ:if ak!=3{goto O
}
bH=df+9
Q:al=bH+1
dr=int32(*_u8(a,uint32(al)))
kl=int32(*_u8(a,uint32(dr)+uint32(_consts[31])))
if dr==84{bH=al
goto Q
}
if kl&1!=0{bH=al
goto Q
}
km=Fn23912(m,al,l3)
a=m.M
if km!=0{goto a0
}
a1:kp=256
*_u16(a,uint32(l3)+40)=uint16(kp)
bI= *_i32(a,uint32(b)+116)
*_i32(a,uint32(l3)+12)=bI
am= *_i32(a,uint32(b)+112)
*_i32(a,uint32(l3)+16)=am
bJ=0
ds= *_i32(a,uint32(b)+120)
if de==45{goto a2
}
an=ds
a3: *_i32(a,uint32(l3)+8)=an
if am<29{ao=bJ
goto q
}
if int32(1)<<(uint(bI)%32)&5546!=0{ao=bJ
goto q
}
if bI!=2{goto a4
}
if an&3==0{goto a5
}
a6:ao=am-28
q: *_u8(a,uint32(l3)+43)=uint8(ao)
ks= *_i32(a,uint32(l3)+28)
if ks==0{goto f
}
kt=int32(*_u8(a,uint32(l3)+40))
if kt!=0{goto r
}
ku=int32(*_u8(a,uint32(l3)+41))
if ku==0{goto a7
}
du= *_i32(a,uint32(l3)+8)
if uint32(du-10000)<4294952583{goto a8
}
kv= *_i32(a,uint32(l3)+16)
kw= *_i32(a,uint32(l3)+12)
dv=du
dw=kv
ap=kw
a9:dx=int32(*_u8(a,uint32(l3)+44))
if dx&1==0{goto ba
}
a8:P=0
*_i64(a,uint32(l3)+40)=P
*_i64(a,uint32(l3)+32)=P
*_i64(a,uint32(l3)+24)=P
*_i64(a,uint32(l3)+16)=P
*_i64(a,uint32(l3)+8)=P
*_i64(a,uint32(l3))=P
kx=2
*_u8(a,uint32(l3)+44)=uint8(kx)
bb:goto f
h:goto aZ
aD:bG=a4
aj=0
goto aF
aG:dn= *_i32(a,uint32(ai)+12)
*_i32(a,uint32(ai)+12)=dn+4
ki= *_i32(a,uint32(dn))
*_i32(a,uint32(ki))=aj
ak=u+1
goto h
a0:kn=int32(*_u8(a,uint32(al)))
if kn!=0{goto O
}
ko=0
*_u8(a,uint32(l3)+42)=uint8(ko)
goto a1
a2:an=bJ-ds
goto a3
a4:ao=base.B2i32(am==31)
goto q
R:ao=am-29
goto q
a5:kq=base.I32_rem_s(an,int32(400))
kr=base.I32_rem_s(an,int32(100))
if kr!=0{goto R
}
if kq==0{goto R
}
goto a6
r:goto bb
ba:ky=1
*_u8(a,uint32(l3)+40)=uint8(ky)
kz=base.B2i32(ap<3)
if ap<3{goto bc
}
dy=ap
bd:dz=306001
kA=base.I32_div_s(dy*dz+dz,int32(10000))
dA=dv-kz
dB=100
kB=base.I32_div_u_s(dA*36525+172251900,dB)
dC=(dA+4800)&65535
kC=base.I32_div_u_s(dC,dB)
kD=base.I32_div_u_s(dC,int32(400))
i1=base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(dw+kA+kB-kC+kD+38),float64(-1524.5)),float64(8.64e+07)))
*_i64(a,uint32(l3))=i1
kE=int32(*_u8(a,uint32(l3)+42))
if kE==0{goto r
}
kF= *_i32(a,uint32(l3)+24)
kG= *_i32(a,uint32(l3)+20)
sb= *_f64(a,uint32(l3)+32)
i2=base.I64_extend_i32_s(kF*60000+kG*3600000)+(base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(sb,float64(1000)),float64(0.5)))+i1)
*_i64(a,uint32(l3))=i2
dD= *_i32(a,uint32(l3)+28)
if dD==0{goto r
}
dE=0
*_u16(a,uint32(l3)+41)=uint16(dE)
*_i32(a,uint32(l3)+28)=dE
kH=dx&230|8
*_u8(a,uint32(l3)+44)=uint8(kH)
*_i64(a,uint32(l3))=i2-base.I64_extend_i32_s(dD*60000)
goto r
a7:dt=1
dv=2000
dw=dt
ap=dt
goto a9
bc:dy=ap+12
goto bd
P:dK=0
kY=Fn23116(m,p,b+168)
a=m.M
if dK<kY{goto aO
}
a7=dK
be:bL=int32(*_u8(a,uint32(a7+p)))
dL=int32(*_u8(a,uint32(a7)+uint32(_consts[32])))
if bL==dL{goto bf
}
kZ=int32(*_u8(a,uint32(bL)+uint32(_consts[30])))
k0=int32(*_u8(a,uint32(dL)+uint32(_consts[30])))
if kZ==k0{goto S
}
a8=0
bg:bM=int32(*_u8(a,uint32(a8+p)))
dM=int32(*_u8(a,uint32(a8)+uint32(_consts[33])))
if bM==dM{goto bh
}
k1=int32(*_u8(a,uint32(bM)+uint32(_consts[30])))
k2=int32(*_u8(a,uint32(dM)+uint32(_consts[30])))
if k1!=k2{goto i
}
bi:a8=a8+1
goto bg
T: *_i64(a,uint32(l3))=cX
if cX<=0{goto i
}
kV=1
*_u16(a,uint32(l3)+40)=uint16(kV)
dJ=0
*_u8(a,uint32(l3)+42)=uint8(dJ)
*_i32(a,uint32(l3)+28)=dJ
kW=int32(*_u8(a,uint32(l3)+44))
kX=kW&231|8
*_u8(a,uint32(l3)+44)=uint8(kX)
goto f
U:if dI!=0{goto aP
}
rP= *_i64(a,uint32(a6))
cX=rP
goto T
bj:kS= *_i32(a,uint32(aq)+64)
kT=m.T0[kS].(func(*base.Module,int32,int32)int32)(m,aq,b+120)
a=m.M
kU=m.ExcPending
if kU!=0{goto b
}
sc= *_f64(a,uint32(b)+120)
c4=base.F64_mul(sc,float64(8.64e+07))
if base.F64_lt(c4,float64(-9.223372036854775e+18))!=0{cW=int64(-9223372036854775807-1)
goto V
}
if base.F64_gt(c4,float64(9.223372036854775e+18))!=0{cW=9223372036854775807
goto V
}
cW=base.I64_trunc_sat_f64_s(c4)
V: *_i64(a,uint32(a6))=cW
dI=kT
goto U
W:goto bj
aX:if bK!=0{goto aY
}
kJ=Fn23910(m,l0)
a=m.M
kK=m.ExcPending
if kK!=0{goto b
}
if kJ==0{goto P
}
dG= *_i32(a,uint32(l0)+12)
i3= *_i64(a,uint32(dG)+56)
if i3!=0{cX=i3
goto T
}
a6=dG+56
kL= *_i32(a,uint32(l0))
kM= *_i32(a,uint32(kL)+20)
aq= *_i32(a,uint32(kM))
kN= *_i32(a,uint32(aq))
if kN<2{goto W
}
dH= *_i32(a,uint32(aq)+72)
if dH==0{goto W
}
kO=m.T0[dH].(func(*base.Module,int32,int32)int32)(m,aq,a6)
a=m.M
kP=m.ExcPending
if kP!=0{goto b
}
dI=kO
goto U
S:a7=a7+1
goto be
X:k3=Fn23910(m,l0)
a=m.M
k4=m.ExcPending
if k4!=0{goto b
}
if k3==0{goto i
}
k5=int32(*_u8(a,uint32(l3)+44))
k6=k5|4
*_u8(a,uint32(l3)+44)=uint8(k6)
dN= *_i32(a,uint32(l0)+12)
i4= *_i64(a,uint32(dN)+56)
if i4==0{goto bk
}
cZ=i4
bl: *_i64(a,uint32(l3))=cZ
if cZ<=0{goto i
}
lf=1
*_u16(a,uint32(l3)+40)=uint16(lf)
dQ=0
*_u8(a,uint32(l3)+42)=uint8(dQ)
*_i32(a,uint32(l3)+28)=dQ
lg=int32(*_u8(a,uint32(l3)+44))
lh=lg&231|8
*_u8(a,uint32(l3)+44)=uint8(lh)
goto f
bf:if bL==0{goto X
}
goto S
bh:if bM!=0{goto bi
}
goto X
bm: *_i64(a,uint32(a9))=0
goto L
bk:a9=dN+56
k7= *_i32(a,uint32(l0))
k8= *_i32(a,uint32(k7)+20)
ar= *_i32(a,uint32(k8))
k9= *_i32(a,uint32(ar))
if k9<2{goto Y
}
dO= *_i32(a,uint32(ar)+72)
if dO==0{goto Y
}
la=m.T0[dO].(func(*base.Module,int32,int32)int32)(m,ar,a9)
a=m.M
lb=m.ExcPending
if lb!=0{goto b
}
dP=la
bn:if dP!=0{goto bm
}
rQ= *_i64(a,uint32(a9))
cZ=rQ
goto bl
Y:lc= *_i32(a,uint32(ar)+64)
ld=m.T0[lc].(func(*base.Module,int32,int32)int32)(m,ar,b+120)
a=m.M
le=m.ExcPending
if le!=0{goto b
}
sd= *_f64(a,uint32(b)+120)
c5=base.F64_mul(sd,float64(8.64e+07))
if base.F64_lt(c5,float64(-9.223372036854775e+18))!=0{cY=int64(-9223372036854775807-1)
goto Z
}
if base.F64_gt(c5,float64(9.223372036854775e+18))!=0{cY=9223372036854775807
goto Z
}
cY=base.I64_trunc_sat_f64_s(c5)
Z: *_i64(a,uint32(a9))=cY
dP=ld
goto bn
aH:as=l3+8
at=b+128
F=1
bo:dR=l2+F<<2
G= *_i32(a,uint32(dR))
dS=int32(*_u16(a,uint32(G)+16))
dT=514
if dS&dT!=dT{goto aa
}
ll=int32(*_u8(a,uint32(G)+18))
if ll!=1{goto aa
}
lm= *_i32(a,uint32(G)+8)
au=G
d=lm
ab:bN=int32(*_u16(a,uint32(au)+16))
if bN&2!=0{goto bp
}
if bN&17!=0{goto F
}
bq:lr=Fn22983(m,au,1)
a=m.M
ls=m.ExcPending
if ls!=0{goto b
}
F:e=1
if d==0{c=e
goto a
}
j=int32(*_u8(a,uint32(d)))
lt=int32(*_u8(a,uint32(j)+uint32(_consts[30])))
switch lt-43{case 0,2,5,6,7,8,9,10,11,12,13,14:goto br
default:c=e
goto a
case 54:goto bs
case 56:goto bt
case 59:goto bu
case 63:goto bv
case 65:goto bw
case 72:goto bx
case 74:goto by
case 76:goto bz
}
bA:goto aI
aa:if dS&1!=0{au=G
d=0
goto ab
}
ln=Fn22866(m,G,1)
a=m.M
lo=m.ExcPending
if lo!=0{goto b
}
lp= *_i32(a,uint32(dR))
au=lp
d=ln
goto ab
bp:lq=int32(*_u8(a,uint32(au)+18))
if lq==1{goto F
}
if bN&17==0{goto bq
}
goto F
c:iM=F+1
if iM!=l1{F=iM
goto bo
}
goto bA
g:if A!=0{c=e
goto a
}
goto c
ac:bz=0
im=j
bB:cS=im&255
in=int32(*_u8(a,uint32(bz)+uint32(_consts[34])))
if cS==in{goto bC
}
rr=int32(*_u8(a,uint32(cS)+uint32(_consts[30])))
rs=int32(*_u8(a,uint32(in)+uint32(_consts[30])))
if rr!=rs{c=e
goto a
}
bD:rt=int32(*_u8(a,uint32(bz+ez)))
bz=bz+1
im=rt
goto bB
ad:qn=Fn23116(m,d+8,b+168)
a=m.M
if qn<=0{c=e
goto a
}
a1= *_f64(a,uint32(b)+168)
if base.F64_ge(a1,float64(0))==0{c=e
goto a
}
if base.F64_lt(a1,float64(7))==0{c=e
goto a
}
if base.F64_ne(a1,base.F64_trunc(a1))!=0{c=e
goto a
}
qo=int32(*_u8(a,uint32(l3)+41))
if qo!=0{goto ae
}
qp=int32(*_u8(a,uint32(l3)+40))
if qp==0{goto bE
}
jv= *_i64(a,uint32(l3))
if 464269060800000<=uint64(jv){goto bF
}
jw=base.I64_div_u_s(jv+43200000,int64(86400000))
hW=base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i64_u(jw),float64(32044.75)),float64(36524.25)))
qr=base.I32_div_s(hW+48,int32(-4))
hX=base.I32_wrap_i64(jw)+hW+qr+1498
hY=base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i32_s(hX),float64(-122.1)),float64(365.25)))
qs=base.I32_div_u_s(hY&32767*36525,int32(100))
hZ=hX-qs
cQ=base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(hZ),float64(30.6001)))
if cQ<14{goto bG
}
h0= -13
bH:h1=h0+cQ
*_i32(a,uint32(l3)+12)=h1
*_i32(a,uint32(l3)+16)=hZ-base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(cQ),float64(30.6001)))
if 2<h1{goto bI
}
h2= -4715
bJ:h3=h2+hY
h4=8
bK:qt=1
*_u8(a,uint32(l3)+41)=uint8(qt)
*_i32(a,uint32(l3+h4))=h3
ae:qu=int32(*_u8(a,uint32(l3)+42))
if qu==0{goto bL
}
bM:h7=0
*_u8(a,uint32(l3)+40)=uint8(h7)
*_i32(a,uint32(l3)+28)=h7
qA=int32(*_u8(a,uint32(l3)+40))
if qA!=0{goto s
}
qB=int32(*_u8(a,uint32(l3)+41))
if qB==0{goto bN
}
h9= *_i32(a,uint32(l3)+8)
if uint32(h9-10000)<4294952583{goto bO
}
qC= *_i32(a,uint32(l3)+16)
qD= *_i32(a,uint32(l3)+12)
ia=h9
ib=qC
aV=qD
bP:ic=int32(*_u8(a,uint32(l3)+44))
if ic&1==0{goto bQ
}
bO:ad=0
*_i64(a,uint32(l3)+40)=ad
*_i64(a,uint32(l3)+32)=ad
*_i64(a,uint32(l3)+24)=ad
*_i64(a,uint32(l3)+16)=ad
*_i64(a,uint32(l3)+8)=ad
*_i64(a,uint32(l3))=ad
qE=2
*_u8(a,uint32(l3)+44)=uint8(qE)
bR:il=0
*_u16(a,uint32(l3)+41)=uint16(il)
*_i32(a,uint32(l3)+28)=il
jz=base.I64_extend_i32_s(base.I32_trunc_sat_f64_s(a1))
jA= *_i64(a,uint32(l3))
r5=base.I64_div_s(jA+129600000,int64(86400000))
jB=7
c1=base.I64_rem_s(r5,jB)
if jz<c1{goto bS
}
jC=c1
bT: *_i64(a,uint32(l3))=(jz-jC)*86400000+jA
goto c
e:ql=int32(*_u8(a,uint32(l)))
qm=int32(*_u8(a,uint32(ql)+uint32(_consts[30])))
if qm!=k{c=e
goto a
}
goto ad
bU:if bV&223!=69{goto bV
}
cK=int32(*_u8(a,uint32(d)+2))
if cK==0{k=s
l=9603673
goto e
}
if cK&223!=69{goto bW
}
cL=int32(*_u8(a,uint32(d)+3))
if cL==0{k=s
l=9603674
goto e
}
if cL&223!=75{goto bX
}
cM=int32(*_u8(a,uint32(d)+4))
if cM==0{k=s
l=9603675
goto e
}
if cM&223!=68{goto bY
}
cN=int32(*_u8(a,uint32(d)+5))
if cN==0{k=s
l=9603676
goto e
}
if cN&223!=65{goto bZ
}
cO=int32(*_u8(a,uint32(d)+6))
if cO==0{k=s
l=9603677
goto e
}
if cO&223!=89{goto b0
}
cP=int32(*_u8(a,uint32(d)+7))
if cP==0{k=s
l=9603678
goto e
}
if cP==32{goto ad
}
qk=int32(*_u8(a,uint32(cP)+uint32(_consts[30])))
k=qk
l=9603678
goto e
af:pX=int32(*_u8(a,uint32(l3)+40))
if pX==0{goto b1
}
cE=d+9
p0=int32(*_u8(a,uint32(l3)+41))
if p0!=0{N=cE
goto G
}
js= *_i64(a,uint32(l3))
if 464269060800000<=uint64(js){goto b2
}
jt=base.I64_div_u_s(js+43200000,int64(86400000))
hJ=base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i64_u(jt),float64(32044.75)),float64(36524.25)))
p2=base.I32_div_s(hJ+48,int32(-4))
hK=base.I32_wrap_i64(jt)+hJ+p2+1498
hL=base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i32_s(hK),float64(-122.1)),float64(365.25)))
p3=base.I32_div_u_s(hL&32767*36525,int32(100))
hM=hK-p3
cF=base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(hM),float64(30.6001)))
if cF<14{goto b3
}
hN= -13
b4:hO=hN+cF
*_i32(a,uint32(l3)+12)=hO
*_i32(a,uint32(l3)+16)=hM-base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(cF),float64(30.6001)))
if 2<hO{goto b5
}
hP= -4715
b6:hQ=hP+hL
hR=cE
hS=8
b7:p4=1
*_u8(a,uint32(l3)+41)=uint8(p4)
*_i32(a,uint32(l3+hS))=hQ
N=hR
G:p5=1
*_u8(a,uint32(l3)+42)=uint8(p5)
ju=0
*_i64(a,uint32(l3)+32)=ju
*_i64(a,uint32(l3)+20)=ju
cG=0
*_u8(a,uint32(l3)+40)=uint8(cG)
*_i32(a,uint32(l3)+28)=cG
p6=int32(*_u8(a,uint32(l3)+44))
p7=p6&254
*_u8(a,uint32(l3)+44)=uint8(p7)
bw=cG
b8:cH=int32(*_u8(a,uint32(bw+N)))
hT=int32(*_u8(a,uint32(bw)+uint32(_consts[35])))
if cH==hT{goto b9
}
p8=int32(*_u8(a,uint32(cH)+uint32(_consts[30])))
p9=int32(*_u8(a,uint32(hT)+uint32(_consts[30])))
if p8==p9{goto ag
}
bx=0
ca:cI=int32(*_u8(a,uint32(bx+N)))
hU=int32(*_u8(a,uint32(bx)+uint32(_consts[36])))
if cI==hU{goto cb
}
qa=int32(*_u8(a,uint32(cI)+uint32(_consts[30])))
qb=int32(*_u8(a,uint32(hU)+uint32(_consts[30])))
if qa==qb{goto ah
}
by=0
cc:cJ=int32(*_u8(a,uint32(by+N)))
hV=int32(*_u8(a,uint32(by)+uint32(_consts[37])))
if cJ==hV{goto cd
}
qc=int32(*_u8(a,uint32(cJ)+uint32(_consts[30])))
qd=int32(*_u8(a,uint32(hV)+uint32(_consts[30])))
if qc!=qd{c=e
goto a
}
ce:by=by+1
goto cc
d:pN=int32(*_u8(a,uint32(i)))
pO=int32(*_u8(a,uint32(pN)+uint32(_consts[30])))
if pO==h{goto af
}
hE=d+1
bu=0
hF=j
cf:cC=hF&255
hG=int32(*_u8(a,uint32(bu)+uint32(_consts[32])))
if cC==hG{goto cg
}
pP=int32(*_u8(a,uint32(cC)+uint32(_consts[30])))
pQ=int32(*_u8(a,uint32(hG)+uint32(_consts[30])))
if pP==pQ{goto ai
}
bv=0
hH=j
ch:cD=hH&255
hI=int32(*_u8(a,uint32(bv)+uint32(_consts[33])))
if cD==hI{goto ci
}
pR=int32(*_u8(a,uint32(cD)+uint32(_consts[30])))
pS=int32(*_u8(a,uint32(hI)+uint32(_consts[30])))
if pR!=pS{c=e
goto a
}
cj:pT=int32(*_u8(a,uint32(bv+hE)))
bv=bv+1
hH=pT
goto ch
ck:if bW&223!=84{goto cl
}
cv=int32(*_u8(a,uint32(d)+2))
if cv==0{h=q
i=9606209
goto d
}
if cv&223!=65{goto cm
}
cw=int32(*_u8(a,uint32(d)+3))
if cw==0{h=q
i=9606210
goto d
}
if cw&223!=82{goto cn
}
cx=int32(*_u8(a,uint32(d)+4))
if cx==0{h=q
i=9606211
goto d
}
if cx&223!=84{goto co
}
cy=int32(*_u8(a,uint32(d)+5))
if cy==0{h=q
i=9606212
goto d
}
if cy!=32{goto cp
}
cz=int32(*_u8(a,uint32(d)+6))
if cz==0{h=q
i=9606213
goto d
}
if cz&223!=79{goto cq
}
cA=int32(*_u8(a,uint32(d)+7))
if cA==0{h=q
i=9606214
goto d
}
if cA&223!=70{goto cr
}
cB=int32(*_u8(a,uint32(d)+8))
if cB==0{h=q
i=9606215
goto d
}
if cB==32{goto af
}
pM=int32(*_u8(a,uint32(cB)+uint32(_consts[30])))
h=pM
i=9606215
goto d
br:eE=1
ax=d+eE
mx= *_i32(a,uint32(l0))
o= *_i32(a,uint32(mx)+20)
r=eE
c0=2
cs:eF=r+d
bg=int32(*_u8(a,uint32(eF)))
if bg==0{goto j
}
if bg==58{goto j
}
my=int32(*_u8(a,uint32(bg)+uint32(_consts[31])))
if my&1!=0{goto j
}
if bg!=45{goto H
}
switch r-5{case 0:goto ct
case 1:goto cu
default:}
H:r=r+1
c0=c0+1
goto cs
cv:bW=int32(*_u8(a,uint32(d)+1))
if bW!=0{goto ck
}
h=q
i=9606208
goto d
cw:bV=int32(*_u8(a,uint32(d)+1))
if bV!=0{goto bU
}
k=s
l=9603672
goto e
by:ez=d+1
bf=0
eA=j
cx:bU=eA&255
eB=int32(*_u8(a,uint32(bf)+uint32(_consts[38])))
if bU==eB{goto cy
}
ms=int32(*_u8(a,uint32(bU)+uint32(_consts[30])))
mt=int32(*_u8(a,uint32(eB)+uint32(_consts[30])))
if ms!=mt{goto ac
}
cz:mu=int32(*_u8(a,uint32(bf+ez)))
bf=bf+1
eA=mu
goto cx
bw:be=0
eu=j
cA:bT=eu&255
ev=int32(*_u8(a,uint32(be)+uint32(_consts[39])))
if bT==ev{goto cB
}
mp=int32(*_u8(a,uint32(bT)+uint32(_consts[30])))
mq=int32(*_u8(a,uint32(ev)+uint32(_consts[30])))
if mp!=mq{c=e
goto a
}
cC:mr=int32(*_u8(a,uint32(be+(d+1))))
be=be+1
eu=mr
goto cA
bv:bd=0
er=j
cD:bS=er&255
es=int32(*_u8(a,uint32(bd)+uint32(_consts[40])))
if bS==es{goto cE
}
mg=int32(*_u8(a,uint32(bS)+uint32(_consts[30])))
mh=int32(*_u8(a,uint32(es)+uint32(_consts[30])))
if mg!=mh{c=e
goto a
}
cF:mi=int32(*_u8(a,uint32(bd+(d+1))))
bd=bd+1
er=mi
goto cD
bu:bc=0
ec=j
cG:bR=ec&255
ed=int32(*_u8(a,uint32(bc)+uint32(_consts[41])))
if bR==ed{goto cH
}
mb=int32(*_u8(a,uint32(bR)+uint32(_consts[30])))
mc=int32(*_u8(a,uint32(ed)+uint32(_consts[30])))
if mb!=mc{c=e
goto a
}
cI:md=int32(*_u8(a,uint32(bc+(d+1))))
bc=bc+1
ec=md
goto cG
bt:bb=0
dY=j
cJ:bP=dY&255
dZ=int32(*_u8(a,uint32(bb)+uint32(_consts[42])))
if bP==dZ{goto cK
}
lP=int32(*_u8(a,uint32(bP)+uint32(_consts[30])))
lQ=int32(*_u8(a,uint32(dZ)+uint32(_consts[30])))
if lP!=lQ{c=e
goto a
}
cL:lR=int32(*_u8(a,uint32(bb+(d+1))))
bb=bb+1
dY=lR
goto cJ
bs:ba=0
dU=j
cM:bO=dU&255
dV=int32(*_u8(a,uint32(ba)+uint32(_consts[43])))
if bO==dV{goto cN
}
lx=int32(*_u8(a,uint32(bO)+uint32(_consts[30])))
ly=int32(*_u8(a,uint32(dV)+uint32(_consts[30])))
if lx!=ly{c=e
goto a
}
cO:lz=int32(*_u8(a,uint32(ba+(d+1))))
ba=ba+1
dU=lz
goto cM
bz:s=0
if j!=0{goto cw
}
k=s
l=9603671
goto e
bx:q=0
if j!=0{goto cv
}
h=q
i=9606207
goto d
cN:if bO!=0{goto cO
}
if 1<uint32(F){c=e
goto a
}
dW=int32(*_u8(a,uint32(l3)+44))
if dW&1==0{goto aj
}
lu=int32(*_u8(a,uint32(l3)+40))
if lu!=0{goto aj
}
c6= *_f64(a,uint32(l3)+32)
if base.F64_ge(c6,float64(-2.1086676e+11))==0{goto c
}
if base.F64_le(c6,float64(2.53402300799e+11))==0{goto c
}
dX=0
*_u8(a,uint32(l3)+42)=uint8(dX)
lv=1
*_u16(a,uint32(l3)+40)=uint16(lv)
*_i32(a,uint32(l3)+28)=dX
*_i64(a,uint32(l3))=base.I64_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_mul(c6,float64(1000)),float64(2.1086676e+14)),float64(0.5)))
aj:lw=dW&254
*_u8(a,uint32(l3)+44)=uint8(lw)
goto c
cK:if bP!=0{goto cL
}
lA=int32(*_u8(a,uint32(l3)+40))
if lA!=0{goto t
}
lB=int32(*_u8(a,uint32(l3)+41))
if lB==0{goto cP
}
d1= *_i32(a,uint32(l3)+8)
if uint32(d1-10000)<4294952583{goto cQ
}
lC= *_i32(a,uint32(l3)+16)
lD= *_i32(a,uint32(l3)+12)
d2=d1
d3=lC
av=lD
cR:d4=int32(*_u8(a,uint32(l3)+44))
if d4&1==0{goto cS
}
cQ:Q=0
*_i64(a,uint32(l3)+40)=Q
*_i64(a,uint32(l3)+32)=Q
*_i64(a,uint32(l3)+24)=Q
*_i64(a,uint32(l3)+16)=Q
*_i64(a,uint32(l3)+8)=Q
*_i64(a,uint32(l3))=Q
lE=2
*_u8(a,uint32(l3)+44)=uint8(lE)
cT:bQ=0
*_u8(a,uint32(l3)+43)=uint8(bQ)
*_i32(a,uint32(l3)+28)=bQ
*_u16(a,uint32(l3)+41)=uint16(bQ)
goto c
t:goto cT
cS:lF=1
*_u8(a,uint32(l3)+40)=uint8(lF)
lG=base.B2i32(av<3)
if av<3{goto cU
}
d5=av
cV:d6=306001
lH=base.I32_div_s(d5*d6+d6,int32(10000))
d7=d2-lG
d8=100
lI=base.I32_div_u_s(d7*36525+172251900,d8)
d9=(d7+4800)&65535
lJ=base.I32_div_u_s(d9,d8)
lK=base.I32_div_u_s(d9,int32(400))
i6=base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(d3+lH+lI-lJ+lK+38),float64(-1524.5)),float64(8.64e+07)))
*_i64(a,uint32(l3))=i6
lL=int32(*_u8(a,uint32(l3)+42))
if lL==0{goto t
}
lM= *_i32(a,uint32(l3)+24)
lN= *_i32(a,uint32(l3)+20)
se= *_f64(a,uint32(l3)+32)
i7=base.I64_extend_i32_s(lM*60000+lN*3600000)+(base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(se,float64(1000)),float64(0.5)))+i6)
*_i64(a,uint32(l3))=i7
ea= *_i32(a,uint32(l3)+28)
if ea==0{goto t
}
eb=0
*_u16(a,uint32(l3)+41)=uint16(eb)
*_i32(a,uint32(l3)+28)=eb
lO=d4&230|8
*_u8(a,uint32(l3)+44)=uint8(lO)
*_i64(a,uint32(l3))=i7-base.I64_extend_i32_s(ea*60000)
goto t
cP:d0=1
d2=2000
d3=d0
av=d0
goto cR
cU:d5=av+12
goto cV
cH:if bR!=0{goto cI
}
lS=int32(*_u8(a,uint32(l3)+40))
if lS!=0{goto u
}
lT=int32(*_u8(a,uint32(l3)+41))
if lT==0{goto cW
}
ef= *_i32(a,uint32(l3)+8)
if uint32(ef-10000)<4294952583{goto cX
}
lU= *_i32(a,uint32(l3)+16)
lV= *_i32(a,uint32(l3)+12)
eg=ef
eh=lU
aw=lV
cY:ei=int32(*_u8(a,uint32(l3)+44))
if ei&1==0{goto cZ
}
cX:R=0
*_i64(a,uint32(l3)+40)=R
*_i64(a,uint32(l3)+32)=R
*_i64(a,uint32(l3)+24)=R
*_i64(a,uint32(l3)+16)=R
*_i64(a,uint32(l3)+8)=R
*_i64(a,uint32(l3))=R
lW=2
*_u8(a,uint32(l3)+44)=uint8(lW)
c0:eq=0
*_u16(a,uint32(l3)+41)=uint16(eq)
*_i32(a,uint32(l3)+28)=eq
rR= *_i64(a,uint32(l3))
rS=int64(*_i8(a,uint32(l3)+43))
*_i64(a,uint32(l3))=rR-rS*371085174374400000>>32
goto c
u:goto c0
cZ:lX=1
*_u8(a,uint32(l3)+40)=uint8(lX)
lY=base.B2i32(aw<3)
if aw<3{goto c1
}
ej=aw
c2:ek=306001
lZ=base.I32_div_s(ej*ek+ek,int32(10000))
el=eg-lY
em=100
l4=base.I32_div_u_s(el*36525+172251900,em)
en=(el+4800)&65535
l5=base.I32_div_u_s(en,em)
l6=base.I32_div_u_s(en,int32(400))
i8=base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(eh+lZ+l4-l5+l6+38),float64(-1524.5)),float64(8.64e+07)))
*_i64(a,uint32(l3))=i8
l7=int32(*_u8(a,uint32(l3)+42))
if l7==0{goto u
}
l8= *_i32(a,uint32(l3)+24)
l9= *_i32(a,uint32(l3)+20)
sf= *_f64(a,uint32(l3)+32)
i9=base.I64_extend_i32_s(l8*60000+l9*3600000)+(base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(sf,float64(1000)),float64(0.5)))+i8)
*_i64(a,uint32(l3))=i9
eo= *_i32(a,uint32(l3)+28)
if eo==0{goto u
}
ep=0
*_u16(a,uint32(l3)+41)=uint16(ep)
*_i32(a,uint32(l3)+28)=ep
ma=ei&230|8
*_u8(a,uint32(l3)+44)=uint8(ma)
*_i64(a,uint32(l3))=i9-base.I64_extend_i32_s(eo*60000)
goto u
cW:ee=1
eg=2000
eh=ee
aw=ee
goto cY
c1:ej=aw+12
goto c2
cE:if bS!=0{goto cF
}
if 1<uint32(F){c=e
goto a
}
me=int32(*_u8(a,uint32(l3)+40))
if me==0{c=e
goto a
}
et=int32(*_u8(a,uint32(l3)+44))
if et&1==0{c=e
goto a
}
mf=et&254
*_u8(a,uint32(l3)+44)=uint8(mf)
goto c
cB:if bT!=0{goto cC
}
mj=Fn23910(m,l0)
a=m.M
mk=m.ExcPending
if mk!=0{goto b
}
if mj==0{c=e
goto a
}
ew=int32(*_u8(a,uint32(l3)+44))
if ew&16!=0{goto c3
}
ml=Fn23913(m,l3,l0)
a=m.M
mm=m.ExcPending
if mm!=0{goto b
}
mn=int32(*_u8(a,uint32(l3)+44))
ex=ml
ey=mn
c4:mo=ey&231|16
*_u8(a,uint32(l3)+44)=uint8(mo)
A=ex
goto g
c3:ex=0
ey=ew
goto c4
c5:if 1<uint32(F){c=e
goto a
}
sg= *_f64(a,uint32(l3)+32)
c7=base.F64_add(base.F64_mul(sg,float64(1000)),float64(2.1086676e+14))
if base.F64_ge(c7,float64(0))==0{c=e
goto a
}
if base.F64_lt(c7,float64(4.642690608e+14))==0{c=e
goto a
}
eD=0
*_u8(a,uint32(l3)+42)=uint8(eD)
mv=1
*_u16(a,uint32(l3)+40)=uint16(mv)
*_i32(a,uint32(l3)+28)=eD
mw=eC&254
*_u8(a,uint32(l3)+44)=uint8(mw)
*_i64(a,uint32(l3))=base.I64_trunc_sat_f64_s(base.F64_add(c7,float64(0.5)))
goto c
cy:if bU!=0{goto cz
}
eC=int32(*_u8(a,uint32(l3)+44))
if eC&1!=0{goto c5
}
goto ac
j:n=Fn22872(m,o,c0)
a=m.M
mN=m.ExcPending
if mN!=0{goto b
}
if n==0{c=e
goto a
}
if r!=0{goto c6
}
c7:e2=0
*_u8(a,uint32(n+r))=uint8(e2)
mO=Fn23116(m,n,b+168)
a=m.M
if o==e2{goto ak
}
mP= *_i32(a,uint32(o)+356)
if uint32(mP)<=uint32(n){goto al
}
mQ= *_i32(a,uint32(o)+348)
if uint32(mQ)<=uint32(n){goto c8
}
mS= *_i32(a,uint32(o)+352)
if uint32(n)<uint32(mS){goto al
}
mT= *_i32(a,uint32(o)+336)
*_i32(a,uint32(n))=mT
*_i32(a,uint32(o)+336)=n
I:if mO<=0{c=e
goto a
}
m6=int32(*_u8(a,uint32(eF)))
if m6!=45{goto c9
}
switch j-43{case 0,2:goto da
default:A=1
goto g
}
ct: *_i32(a,uint32(b)+48)=b+116
mG=m.G0
aB=mG-16
*_i32(a,uint32(aB)+12)=b+48
bi=ax
I=8869080
w=0
db:mH=int32(*_u8(a,uint32(I)+1))
mI=int32(*_i8(a,uint32(I)+2))
mJ=int32(*_u16(a,uint32(mI<<1)+uint32(_consts[28])))
eR=int32(*_u8(a,uint32(I)+3))
eS=int32(*_u8(a,uint32(I)))
if eS==48{goto dc
}
eT=eS-49
b0=bi
b1=eT
eU=0
dd:eV=int32(*_u8(a,uint32(b0)))
if uint32((eV-58)&255)<246{aD=w
goto k
}
eW=1
eX=eU*10+eV-48
if b1&255!=0{b0=b0+eW
b1=b1-eW
eU=eX
goto dd
}
b2=bi+eT&255+1
aC=eX
de:if aC<base.I32_extend8_s(mH-48){aD=w
goto k
}
if mJ<aC{aD=w
goto k
}
if eR==0{goto df
}
mL=int32(*_u8(a,uint32(b2)))
if eR!=mL{aD=w
goto k
}
eZ= *_i32(a,uint32(aB)+12)
e0=4
*_i32(a,uint32(aB)+12)=eZ+e0
mM= *_i32(a,uint32(eZ))
*_i32(a,uint32(mM))=aC
e1=1
bi=b2+e1
I=I+e0
w=w+e1
goto db
cu: *_i32(a,uint32(b)+64)=b+116
mz=m.G0
ay=mz-16
*_i32(a,uint32(ay)+12)=b- -64
bh=ax
H=8869076
v=0
dg:mA=int32(*_u8(a,uint32(H)+1))
mB=int32(*_i8(a,uint32(H)+2))
mC=int32(*_u16(a,uint32(mB<<1)+uint32(_consts[28])))
eG=int32(*_u8(a,uint32(H)+3))
eH=int32(*_u8(a,uint32(H)))
if eH==48{goto dh
}
eI=eH-49
bX=bh
bY=eI
eJ=0
di:eK=int32(*_u8(a,uint32(bX)))
if uint32((eK-58)&255)<246{aA=v
goto l
}
eL=1
eM=eJ*10+eK-48
if bY&255!=0{bX=bX+eL
bY=bY-eL
eJ=eM
goto di
}
bZ=bh+eI&255+1
az=eM
dj:if az<base.I32_extend8_s(mA-48){aA=v
goto l
}
if mC<az{aA=v
goto l
}
if eG==0{goto dk
}
mE=int32(*_u8(a,uint32(bZ)))
if eG!=mE{aA=v
goto l
}
eO= *_i32(a,uint32(ay)+12)
eP=4
*_i32(a,uint32(ay)+12)=eO+eP
mF= *_i32(a,uint32(eO))
*_i32(a,uint32(mF))=az
eQ=1
bh=bZ+eQ
H=H+eP
v=v+eQ
goto dg
dl:if aA==1{goto j
}
goto H
l:goto dl
dh:bZ=bh
az=0
goto dj
dk:eN= *_i32(a,uint32(ay)+12)
*_i32(a,uint32(ay)+12)=eN+4
mD= *_i32(a,uint32(eN))
*_i32(a,uint32(mD))=az
aA=v+1
goto l
dm:if aD!=1{goto H
}
goto j
k:goto dm
dc:b2=bi
aC=0
goto de
df:eY= *_i32(a,uint32(aB)+12)
*_i32(a,uint32(aB)+12)=eY+4
mK= *_i32(a,uint32(eY))
*_i32(a,uint32(mK))=aC
aD=w+1
goto k
c6:base.MemoryCopy(m,n,d,r)
goto c7
ak:mW= *(*int32)(unsafe.Add(a,_consts[22]))
if mW!=0{goto dn
}
do:m4= *(*int32)(unsafe.Add(a,_consts[23]))
m.T0[m4].(func(*base.Module,int32))(m,n)
a=m.M
m5=m.ExcPending
if m5!=0{goto b
}
goto I
al:mU= *_i32(a,uint32(o)+528)
if mU==0{goto ak
}
Fn22852(m,o,n)
a=m.M
mV=m.ExcPending
if mV!=0{goto b
}
goto I
c8:mR= *_i32(a,uint32(o)+344)
*_i32(a,uint32(n))=mR
*_i32(a,uint32(o)+344)=n
goto I
dn:mX= *(*int32)(unsafe.Add(a,_consts[24]))
mY=m.T0[mX].(func(*base.Module,int32)int32)(m,n)
a=m.M
mZ=m.ExcPending
if mZ!=0{goto b
}
m0=28166848
m1= *(*int32)(unsafe.Add(a,_consts[25]))
*(*int32)(unsafe.Add(a,_consts[25]))=m1-mY
m2=28166884
m3= *(*int32)(unsafe.Add(a,_consts[26]))
*(*int32)(unsafe.Add(a,_consts[26]))=m3-1
goto do
am:nZ=int32(*_u8(a,uint32(cj+bp)))
if nZ==58{goto dp
}
gA=cj+f9-1
dq:gB=1
aS=gA+gB
ow=int32(*_u8(a,uint32(aS)))
ox=int32(*_u8(a,uint32(ow)+uint32(_consts[31])))
if ox&gB!=0{gA=aS
goto dq
}
oy=Fn37997(m,aS)
a=m.M
ck=oy&1073741823
if uint32(ck-11)<4294967288{A=1
goto g
}
oz=int32(*_u8(a,uint32(ck+aS-1)))
oA=int32(*_u8(a,uint32(l3)+40))
if oA!=0{goto v
}
oB=int32(*_u8(a,uint32(l3)+41))
if oB==0{goto dr
}
gD= *_i32(a,uint32(l3)+8)
if uint32(gD-10000)<4294952583{goto ds
}
oC= *_i32(a,uint32(l3)+16)
oD= *_i32(a,uint32(l3)+12)
gE=gD
gF=oC
aT=oD
dt:gG=int32(*_u8(a,uint32(l3)+44))
if gG&1==0{goto du
}
ds:X=0
*_i64(a,uint32(l3)+40)=X
*_i64(a,uint32(l3)+32)=X
*_i64(a,uint32(l3)+24)=X
*_i64(a,uint32(l3)+16)=X
*_i64(a,uint32(l3)+8)=X
*_i64(a,uint32(l3))=X
oE=2
*_u8(a,uint32(l3)+44)=uint8(oE)
dv:gO=0
*_u8(a,uint32(l3)+43)=uint8(gO)
C= *_f64(a,uint32(b)+168)
if base.F64_lt(C,float64(0))!=0{goto dw
}
jN=float64(0.5)
dx:gP=ck-base.B2i32(oz&223==83)
cl=24584177
bq=gO
dy:cm=bq<<4
oP=int32(*_u8(a,uint32(cm)+uint32(_consts[44])))
if gP!=oP{goto w
}
br=0
dz:gQ=br+aS
gR=int32(*_u8(a,uint32(br+cl)))
if gR==0{goto dA
}
gS=int32(*_u8(a,uint32(gR)+uint32(_consts[30])))
oQ=int32(*_u8(a,uint32(gQ)))
gT=int32(*_u8(a,uint32(oQ)+uint32(_consts[30])))
if gS!=gT{gV=gT
gW=gS
goto an
}
gU=br+1
if gP!=gU{br=gU
goto dz
}
dB:jP= *_f32(a,uint32(cm)+uint32(_consts[45]))
if base.F64_gt(C,base.F64_promote_f32(base.F32_neg(jP)))==0{goto w
}
if base.F64_lt(C,base.F64_promote_f32(jP))==0{goto w
}
switch bq-4{case 0:goto dC
case 1:goto dD
default:jO=C
}
dE:pq=int32(*_u8(a,uint32(l3)+40))
if pq!=0{goto x
}
pr=int32(*_u8(a,uint32(l3)+41))
if pr==0{goto dF
}
hq= *_i32(a,uint32(l3)+8)
if uint32(hq-10000)<4294952583{goto dG
}
ps= *_i32(a,uint32(l3)+16)
pt= *_i32(a,uint32(l3)+12)
hr=hq
hs=ps
aU=pt
dH:ht=int32(*_u8(a,uint32(l3)+44))
if ht&1==0{goto dI
}
dG:aa=0
*_i64(a,uint32(l3)+40)=aa
*_i64(a,uint32(l3)+32)=aa
*_i64(a,uint32(l3)+24)=aa
*_i64(a,uint32(l3)+16)=aa
*_i64(a,uint32(l3)+8)=aa
*_i64(a,uint32(l3))=aa
pu=2
*_u8(a,uint32(l3)+44)=uint8(pu)
dJ:r2= *_i64(a,uint32(l3))
sq= *_f32(a,uint32(cm)+uint32(_consts[46]))
*_i64(a,uint32(l3))=r2+base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(base.F64_mul(jO,float64(1000)),base.F64_promote_f32(sq)),jN))
hD=0
dK:cu=0
*_i32(a,uint32(l3)+28)=cu
*_u16(a,uint32(l3)+41)=uint16(cu)
if hD==cu{goto c
}
c=e
goto a
c9:cj=r
f9=d
bp=d
goto am
da:if r==5{goto dL
}
*_i32(a,uint32(b)+40)=b+108
*_i32(a,uint32(b)+36)=b+112
*_i32(a,uint32(b)+32)=b+116
ne=m.G0
aH=ne-16
*_i32(a,uint32(aH)+12)=b+32
bk=ax
K=9091600
y=0
dM:nf=int32(*_u8(a,uint32(K)+1))
ng=int32(*_i8(a,uint32(K)+2))
nh=int32(*_u16(a,uint32(ng<<1)+uint32(_consts[28])))
ff=int32(*_u8(a,uint32(K)+3))
fg=int32(*_u8(a,uint32(K)))
if fg==48{goto dN
}
fh=fg-49
b6=bk
b7=fh
fi=0
dO:fj=int32(*_u8(a,uint32(b6)))
if uint32((fj-58)&255)<246{aJ=y
goto m
}
fk=1
fl=fi*10+fj-48
if b7&255!=0{b6=b6+fk
b7=b7-fk
fi=fl
goto dO
}
b8=bk+fh&255+1
aI=fl
dP:if aI<base.I32_extend8_s(nf-48){aJ=y
goto m
}
if nh<aI{aJ=y
goto m
}
if ff==0{goto dQ
}
nj=int32(*_u8(a,uint32(b8)))
if ff!=nj{aJ=y
goto m
}
fn= *_i32(a,uint32(aH)+12)
fo=4
*_i32(a,uint32(aH)+12)=fn+fo
nk= *_i32(a,uint32(fn))
*_i32(a,uint32(nk))=aI
fp=1
bk=b8+fp
K=K+fo
y=y+fp
goto dM
ao:b9= *_i32(a,uint32(b)+112)
if 11<b9{c=e
goto a
}
ca= *_i32(a,uint32(b)+108)
if 30<ca{c=e
goto a
}
nl=int32(*_u8(a,uint32(l3)+41))
if nl!=0{goto ap
}
nm=int32(*_u8(a,uint32(l3)+40))
if nm==0{goto dR
}
ja= *_i64(a,uint32(l3))
if 464269060800000<=uint64(ja){goto dS
}
jb=base.I64_div_u_s(ja+43200000,int64(86400000))
fq=base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i64_u(jb),float64(32044.75)),float64(36524.25)))
no=base.I32_div_s(fq+48,int32(-4))
fr=base.I32_wrap_i64(jb)+fq+no+1498
fs=base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i32_s(fr),float64(-122.1)),float64(365.25)))
np=base.I32_div_u_s(fs&32767*36525,int32(100))
ft=fr-np
cb=base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(ft),float64(30.6001)))
if cb<14{goto dT
}
fu= -13
dU:fv=fu+cb
*_i32(a,uint32(l3)+12)=fv
*_i32(a,uint32(l3)+16)=ft-base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(cb),float64(30.6001)))
if 2<fv{goto dV
}
fw= -4715
dW:fx=fw+fs
fy=8
dX:nq=1
*_u8(a,uint32(l3)+41)=uint8(nq)
*_i32(a,uint32(l3+fy))=fx
ap:nr=int32(*_u8(a,uint32(l3)+42))
if nr==0{goto dY
}
dZ:nx=0
*_u8(a,uint32(l3)+40)=uint8(nx)
fB= *_i32(a,uint32(l3)+12)
fC= *_i32(a,uint32(l3)+8)
fD= *_i32(a,uint32(b)+116)
if j==45{goto d0
}
aK=b9+fB
fF=ca
fG=fD+fC
d1:if 0<aK{goto d2
}
fH=12
nz=base.I32_div_u_s(fH-aK,fH)
cd=0-nz
d3:bm=fG+cd
*_i32(a,uint32(l3)+8)=bm
ce=cd*-12+aK
*_i32(a,uint32(l3)+12)=ce
fI=0
bn= *_i32(a,uint32(l3)+16)
if bn<29{aL=fI
goto y
}
if int32(1)<<(uint(ce)%32)&5546!=0{aL=0
goto y
}
if ce!=2{aL=base.B2i32(bn==31)
goto y
}
if bm&3==0{goto d4
}
d5:aL=bn-28
y: *_u8(a,uint32(l3)+43)=uint8(aL)
nC=int32(*_u8(a,uint32(l3)+40))
if nC!=0{goto z
}
nD=int32(*_u8(a,uint32(l3)+41))
if nD==0{goto d6
}
fK= *_i32(a,uint32(l3)+8)
if uint32(fK-10000)<4294952583{goto d7
}
nE= *_i32(a,uint32(l3)+16)
nF= *_i32(a,uint32(l3)+12)
fL=fK
fM=nE
aM=nF
d8:fN=int32(*_u8(a,uint32(l3)+44))
if fN&1==0{goto d9
}
d7:T=0
*_i64(a,uint32(l3)+40)=T
*_i64(a,uint32(l3)+32)=T
*_i64(a,uint32(l3)+24)=T
*_i64(a,uint32(l3)+16)=T
*_i64(a,uint32(l3)+8)=T
*_i64(a,uint32(l3))=T
nG=2
*_u8(a,uint32(l3)+44)=uint8(nG)
ea:fV=0
*_u16(a,uint32(l3)+41)=uint16(fV)
rV= *_i64(a,uint32(l3))
*_i64(a,uint32(l3))=rV+base.I64_extend_i32_s(fF)*86400000
fW=int32(*_u8(a,uint32(bl)+11))
if fW==fV{A=fI
goto g
}
cf=1
nR=int32(*_u8(a,uint32(fW)+uint32(_consts[31])))
if nR&cf==0{A=cf
goto g
}
*_i32(a,uint32(b)+4)=b+100
*_i32(a,uint32(b))=b+104
fX=bl+12
nS=m.G0
aN=nS-16
*_i32(a,uint32(aN)+12)=b
bo=fX
L=8996428
z=0
eb:nT=int32(*_u8(a,uint32(L)+1))
nU=int32(*_i8(a,uint32(L)+2))
nV=int32(*_u16(a,uint32(nU<<1)+uint32(_consts[28])))
fY=int32(*_u8(a,uint32(L)+3))
fZ=int32(*_u8(a,uint32(L)))
if fZ==48{goto ec
}
f0=fZ-49
cg=bo
ch=f0
f1=0
ed:f2=int32(*_u8(a,uint32(cg)))
if uint32((f2-58)&255)<246{aP=z
goto n
}
f3=1
f4=f1*10+f2-48
if ch&255!=0{cg=cg+f3
ch=ch-f3
f1=f4
goto ed
}
ci=bo+f0&255+1
aO=f4
ee:if aO<base.I32_extend8_s(nT-48){aP=z
goto n
}
if nV<aO{aP=z
goto n
}
if fY==0{goto ef
}
nX=int32(*_u8(a,uint32(ci)))
if fY!=nX{aP=z
goto n
}
f6= *_i32(a,uint32(aN)+12)
f7=4
*_i32(a,uint32(aN)+12)=f6+f7
nY= *_i32(a,uint32(f6))
*_i32(a,uint32(nY))=aO
f8=1
bo=ci+f8
L=L+f7
z=z+f8
goto eb
dL: *_i32(a,uint32(b)+24)=b+108
*_i32(a,uint32(b)+20)=b+112
*_i32(a,uint32(b)+16)=b+116
e3=16
m7=m.G0
aE=m7-e3
*_i32(a,uint32(aE)+12)=b+e3
bj=ax
J=9091612
x=0
eg:m8=int32(*_u8(a,uint32(J)+1))
m9=int32(*_i8(a,uint32(J)+2))
na=int32(*_u16(a,uint32(m9<<1)+uint32(_consts[28])))
e4=int32(*_u8(a,uint32(J)+3))
e5=int32(*_u8(a,uint32(J)))
if e5==48{goto eh
}
e6=e5-49
b3=bj
b4=e6
e7=0
ei:e8=int32(*_u8(a,uint32(b3)))
if uint32((e8-58)&255)<246{aG=x
goto o
}
e9=1
fa=e7*10+e8-48
if b4&255!=0{b3=b3+e9
b4=b4-e9
e7=fa
goto ei
}
b5=bj+e6&255+1
aF=fa
ej:if aF<base.I32_extend8_s(m8-48){aG=x
goto o
}
if na<aF{aG=x
goto o
}
if e4==0{goto ek
}
nc=int32(*_u8(a,uint32(b5)))
if e4!=nc{aG=x
goto o
}
fc= *_i32(a,uint32(aE)+12)
fd=4
*_i32(a,uint32(aE)+12)=fc+fd
nd= *_i32(a,uint32(fc))
*_i32(a,uint32(nd))=aF
fe=1
bj=b5+fe
J=J+fd
x=x+fe
goto eg
el:if aG==3{bl=d
goto ao
}
c=e
goto a
o:goto el
eh:b5=bj
aF=0
goto ej
ek:fb= *_i32(a,uint32(aE)+12)
*_i32(a,uint32(aE)+12)=fb+4
nb= *_i32(a,uint32(fb))
*_i32(a,uint32(nb))=aF
aG=x+1
goto o
em:if aJ==3{bl=ax
goto ao
}
c=e
goto a
m:goto em
dN:b8=bk
aI=0
goto dP
dQ:fm= *_i32(a,uint32(aH)+12)
*_i32(a,uint32(aH)+12)=fm+4
ni= *_i32(a,uint32(fm))
*_i32(a,uint32(ni))=aI
aJ=y+1
goto m
dR: *_i64(a,uint32(l3)+8)=4294969296
fx=1
fy=16
goto dX
dS:S=0
*_i64(a,uint32(l3)+40)=S
*_i64(a,uint32(l3)+32)=S
*_i64(a,uint32(l3)+24)=S
*_i64(a,uint32(l3)+16)=S
*_i64(a,uint32(l3)+8)=S
*_i64(a,uint32(l3))=S
nn=2
*_u8(a,uint32(l3)+44)=uint8(nn)
goto ap
dT:fu= -1
goto dU
dV:fw= -4716
goto dW
dY:Fn23899(m,l3)
a=m.M
ns=1
*_u8(a,uint32(l3)+42)=uint8(ns)
nt=int32(*_u8(a,uint32(l3)+44))
nu=nt&254
*_u8(a,uint32(l3)+44)=uint8(nu)
rT= *_i64(a,uint32(l3))
rU=base.I64_rem_s(rT+43200000,int64(86400000))
cc=base.I32_wrap_i64(rU)
nv=base.I32_div_s(cc,int32(3600000))
*_i32(a,uint32(l3)+20)=nv
fz=60000
fA=base.I32_div_s(cc,fz)
nw=base.I32_rem_s(base.I32_extend16_s(fA),int32(60))
*_i32(a,uint32(l3)+24)=nw
*_f64(a,uint32(l3)+32)=base.F64_div(base.F64_convert_i32_s(cc-fA*fz),float64(1000))
goto dZ
d0:fE=0-ca
*_i32(a,uint32(b)+108)=fE
aK=fB-b9
fF=fE
fG=fC-fD
goto d1
d2:ny=base.I32_div_u_s(aK-1,int32(12))
cd=ny
goto d3
aq:aL=bn-29
goto y
d4:nA=base.I32_rem_s(bm,int32(400))
nB=base.I32_rem_s(bm,int32(100))
if nB!=0{goto aq
}
if nA==0{goto aq
}
goto d5
z:goto ea
d9:nH=1
*_u8(a,uint32(l3)+40)=uint8(nH)
nI=base.B2i32(aM<3)
if aM<3{goto en
}
fO=aM
eo:fP=306001
nJ=base.I32_div_s(fO*fP+fP,int32(10000))
fQ=fL-nI
fR=100
nK=base.I32_div_u_s(fQ*36525+172251900,fR)
fS=(fQ+4800)&65535
nL=base.I32_div_u_s(fS,fR)
nM=base.I32_div_u_s(fS,int32(400))
jc=base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(fM+nJ+nK-nL+nM+38),float64(-1524.5)),float64(8.64e+07)))
*_i64(a,uint32(l3))=jc
nN=int32(*_u8(a,uint32(l3)+42))
if nN==0{goto z
}
nO= *_i32(a,uint32(l3)+24)
nP= *_i32(a,uint32(l3)+20)
sh= *_f64(a,uint32(l3)+32)
jd=base.I64_extend_i32_s(nO*60000+nP*3600000)+(base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(sh,float64(1000)),float64(0.5)))+jc)
*_i64(a,uint32(l3))=jd
fT= *_i32(a,uint32(l3)+28)
if fT==0{goto z
}
fU=0
*_u16(a,uint32(l3)+41)=uint16(fU)
*_i32(a,uint32(l3)+28)=fU
nQ=fN&230|8
*_u8(a,uint32(l3)+44)=uint8(nQ)
*_i64(a,uint32(l3))=jd-base.I64_extend_i32_s(fT*60000)
goto z
d6:fJ=1
fL=2000
fM=fJ
aM=fJ
goto d8
en:fO=aM+12
goto eo
ep:if aP!=2{A=cf
goto g
}
cj=2
f9=bl
bp=fX
goto am
n:goto ep
ec:ci=bo
aO=0
goto ee
ef:f5= *_i32(a,uint32(aN)+12)
*_i32(a,uint32(aN)+12)=f5+4
nW= *_i32(a,uint32(f5))
*_i32(a,uint32(nW))=aO
aP=z+1
goto n
dp:n0=int32(*_u8(a,uint32(bp)))
U=0
*_i64(a,uint32(b)+160)=U
*_i64(a,uint32(b)+152)=U
*_i64(a,uint32(b)+144)=U
*_i64(a,uint32(b)+136)=U
*_i64(a,uint32(b)+128)=U
*_i64(a,uint32(b)+120)=U
n1=Fn23912(m,bp+base.B2i32(uint32((n0-58)&255)<246),b+120)
a=m.M
if n1!=0{A=1
goto g
}
f=b+120
n2=int32(*_u8(a,uint32(f)+40))
if n2!=0{goto A
}
n3=int32(*_u8(a,uint32(f)+41))
if n3==0{goto eq
}
gb= *_i32(a,uint32(f)+8)
if uint32(gb-10000)<4294952583{goto er
}
n4= *_i32(a,uint32(f)+16)
n5= *_i32(a,uint32(f)+12)
gc=gb
gd=n4
aQ=n5
es:ge=int32(*_u8(a,uint32(f)+44))
if ge&1==0{goto et
}
er:V=0
*_i64(a,uint32(f)+40)=V
*_i64(a,uint32(f)+32)=V
*_i64(a,uint32(f)+24)=V
*_i64(a,uint32(f)+16)=V
*_i64(a,uint32(f)+8)=V
*_i64(a,uint32(f))=V
n6=2
*_u8(a,uint32(f)+44)=uint8(n6)
eu:rW= *_i64(a,uint32(b)+120)
oh=int32(*_u8(a,uint32(l3)+40))
if oh!=0{goto B
}
oi=int32(*_u8(a,uint32(l3)+41))
if oi==0{goto ev
}
gn= *_i32(a,uint32(l3)+8)
if uint32(gn-10000)<4294952583{goto ew
}
oj= *_i32(a,uint32(l3)+16)
ok= *_i32(a,uint32(l3)+12)
gp=gn
gq=oj
aR=ok
ex:gr=int32(*_u8(a,uint32(l3)+44))
if gr&1==0{goto ey
}
ew:W=0
*_i64(a,uint32(l3)+40)=W
*_i64(a,uint32(l3)+32)=W
*_i64(a,uint32(l3)+24)=W
*_i64(a,uint32(l3)+16)=W
*_i64(a,uint32(l3)+8)=W
*_i64(a,uint32(l3))=W
ol=2
*_u8(a,uint32(l3)+44)=uint8(ol)
ez:gz=0
*_i32(a,uint32(l3)+28)=gz
*_u16(a,uint32(l3)+41)=uint16(gz)
rX= *_i64(a,uint32(l3))
ji=base.I64_rem_s(rW-43200000,int64(86400000))
if j==45{goto eA
}
jj=ji
eB: *_i64(a,uint32(l3))=rX+jj
goto c
A:goto eu
et:n7=1
*_u8(a,uint32(f)+40)=uint8(n7)
n8=base.B2i32(aQ<3)
if aQ<3{goto eC
}
gf=aQ
eD:gg=306001
n9=base.I32_div_s(gf*gg+gg,int32(10000))
gh=gc-n8
gi=100
oa=base.I32_div_u_s(gh*36525+172251900,gi)
gj=(gh+4800)&65535
ob=base.I32_div_u_s(gj,gi)
oc=base.I32_div_u_s(gj,int32(400))
je=base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(gd+n9+oa-ob+oc+38),float64(-1524.5)),float64(8.64e+07)))
*_i64(a,uint32(f))=je
od=int32(*_u8(a,uint32(f)+42))
if od==0{goto A
}
oe= *_i32(a,uint32(f)+24)
of= *_i32(a,uint32(f)+20)
si= *_f64(a,uint32(f)+32)
jf=base.I64_extend_i32_s(oe*60000+of*3600000)+(base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(si,float64(1000)),float64(0.5)))+je)
*_i64(a,uint32(f))=jf
gk= *_i32(a,uint32(f)+28)
if gk==0{goto A
}
gl=0
*_u16(a,uint32(f)+41)=uint16(gl)
*_i32(a,uint32(f)+28)=gl
og=ge&230|8
*_u8(a,uint32(f)+44)=uint8(og)
*_i64(a,uint32(f))=jf-base.I64_extend_i32_s(gk*60000)
goto A
eq:ga=1
gc=2000
gd=ga
aQ=ga
goto es
eC:gf=aQ+12
goto eD
B:goto ez
ey:om=1
*_u8(a,uint32(l3)+40)=uint8(om)
on=base.B2i32(aR<3)
if aR<3{goto eE
}
gs=aR
eF:gt=306001
oo=base.I32_div_s(gs*gt+gt,int32(10000))
gu=gp-on
gv=100
op=base.I32_div_u_s(gu*36525+172251900,gv)
gw=(gu+4800)&65535
oq=base.I32_div_u_s(gw,gv)
or=base.I32_div_u_s(gw,int32(400))
jg=base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(gq+oo+op-oq+or+38),float64(-1524.5)),float64(8.64e+07)))
*_i64(a,uint32(l3))=jg
os=int32(*_u8(a,uint32(l3)+42))
if os==0{goto B
}
ot= *_i32(a,uint32(l3)+24)
ou= *_i32(a,uint32(l3)+20)
sj= *_f64(a,uint32(l3)+32)
jh=base.I64_extend_i32_s(ot*60000+ou*3600000)+(base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(sj,float64(1000)),float64(0.5)))+jg)
*_i64(a,uint32(l3))=jh
gx= *_i32(a,uint32(l3)+28)
if gx==0{goto B
}
gy=0
*_u16(a,uint32(l3)+41)=uint16(gy)
*_i32(a,uint32(l3)+28)=gy
ov=gr&230|8
*_u8(a,uint32(l3)+44)=uint8(ov)
*_i64(a,uint32(l3))=jh-base.I64_extend_i32_s(gx*60000)
goto B
ev:gm=1
gp=2000
gq=gm
aR=gm
goto ex
eE:gs=aR+12
goto eF
eA:jj=0-ji
goto eB
v:goto dv
du:oF=1
*_u8(a,uint32(l3)+40)=uint8(oF)
oG=base.B2i32(aT<3)
if aT<3{goto eG
}
gH=aT
eH:gI=306001
oH=base.I32_div_s(gH*gI+gI,int32(10000))
gJ=gE-oG
gK=100
oI=base.I32_div_u_s(gJ*36525+172251900,gK)
gL=(gJ+4800)&65535
oJ=base.I32_div_u_s(gL,gK)
oK=base.I32_div_u_s(gL,int32(400))
jk=base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(gF+oH+oI-oJ+oK+38),float64(-1524.5)),float64(8.64e+07)))
*_i64(a,uint32(l3))=jk
oL=int32(*_u8(a,uint32(l3)+42))
if oL==0{goto v
}
oM= *_i32(a,uint32(l3)+24)
oN= *_i32(a,uint32(l3)+20)
sk= *_f64(a,uint32(l3)+32)
jl=base.I64_extend_i32_s(oM*60000+oN*3600000)+(base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(sk,float64(1000)),float64(0.5)))+jk)
*_i64(a,uint32(l3))=jl
gM= *_i32(a,uint32(l3)+28)
if gM==0{goto v
}
gN=0
*_u16(a,uint32(l3)+41)=uint16(gN)
*_i32(a,uint32(l3)+28)=gN
oO=gG&230|8
*_u8(a,uint32(l3)+44)=uint8(oO)
*_i64(a,uint32(l3))=jl-base.I64_extend_i32_s(gM*60000)
goto v
dr:gC=1
gE=2000
gF=gC
aT=gC
goto dt
eG:gH=aT+12
goto eH
dw:jN=float64(-0.5)
goto dx
w:hB=1
hC=bq+hB
if hC!=6{cl=cl+16
bq=hC
goto dy
}
hD=hB
goto dK
an:if gW!=gV&255{goto w
}
goto dB
dA:oR=int32(*_u8(a,uint32(gQ)))
oS=int32(*_u8(a,uint32(oR)+uint32(_consts[30])))
gV=oS
gW=0
goto an
ar:hn=0
bt= *_i32(a,uint32(l3)+16)
if bt<29{ct=hn
goto J
}
ho= *_i32(a,uint32(l3)+12)
if int32(1)<<(uint(ho)%32)&5546!=0{ct=hn
goto J
}
if ho!=2{goto eI
}
cs= *_i32(a,uint32(l3)+8)
if cs&3==0{goto eJ
}
eK:po=bt-28
*_u8(a,uint32(l3)+43)=uint8(po)
as:pp=0
*_u8(a,uint32(l3)+40)=uint8(pp)
jO=base.F64_sub(C,base.F64_convert_i32_s(hm))
goto dE
dD:o9=int32(*_u8(a,uint32(l3)+41))
if o9!=0{goto at
}
pa=int32(*_u8(a,uint32(l3)+40))
if pa==0{goto eL
}
jo= *_i64(a,uint32(l3))
if 464269060800000<=uint64(jo){goto eM
}
jp=base.I64_div_u_s(jo+43200000,int64(86400000))
ha=base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i64_u(jp),float64(32044.75)),float64(36524.25)))
pc=base.I32_div_s(ha+48,int32(-4))
hb=base.I32_wrap_i64(jp)+ha+pc+1498
hc=base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i32_s(hb),float64(-122.1)),float64(365.25)))
pd=base.I32_div_u_s(hc&32767*36525,int32(100))
hd=hb-pd
cq=base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(hd),float64(30.6001)))
if cq<14{goto eN
}
he= -13
eO:hf=he+cq
*_i32(a,uint32(l3)+12)=hf
*_i32(a,uint32(l3)+16)=hd-base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(cq),float64(30.6001)))
if 2<hf{goto eP
}
hg= -4715
eQ:hh=hg+hc
hi=8
eR:pe=1
*_u8(a,uint32(l3)+41)=uint8(pe)
*_i32(a,uint32(l3+hi))=hh
at:pf=int32(*_u8(a,uint32(l3)+42))
if pf==0{goto eS
}
eT:hl=base.I32_trunc_sat_f64_s(C)
pl= *_i32(a,uint32(l3)+8)
*_i32(a,uint32(l3)+8)=hl+pl
hm=hl
goto ar
dC:oT=int32(*_u8(a,uint32(l3)+41))
if oT!=0{goto au
}
oU=int32(*_u8(a,uint32(l3)+40))
if oU==0{goto eU
}
jm= *_i64(a,uint32(l3))
if 464269060800000<=uint64(jm){goto eV
}
jn=base.I64_div_u_s(jm+43200000,int64(86400000))
gX=base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i64_u(jn),float64(32044.75)),float64(36524.25)))
oW=base.I32_div_s(gX+48,int32(-4))
gY=base.I32_wrap_i64(jn)+gX+oW+1498
gZ=base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i32_s(gY),float64(-122.1)),float64(365.25)))
oX=base.I32_div_u_s(gZ&32767*36525,int32(100))
g0=gY-oX
cn=base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(g0),float64(30.6001)))
if cn<14{goto eW
}
g1= -13
eX:g2=g1+cn
*_i32(a,uint32(l3)+12)=g2
*_i32(a,uint32(l3)+16)=g0-base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(cn),float64(30.6001)))
if 2<g2{goto eY
}
g3= -4715
eZ:g4=g3+gZ
g5=8
e0:oY=1
*_u8(a,uint32(l3)+41)=uint8(oY)
*_i32(a,uint32(l3+g5))=g4
au:oZ=int32(*_u8(a,uint32(l3)+42))
if oZ==0{goto e1
}
e2:g8=base.I32_trunc_sat_f64_s(C)
o5= *_i32(a,uint32(l3)+12)
bs=g8+o5
if 0<bs{goto e3
}
g9=12
o7=base.I32_div_u_s(g9-bs,g9)
cp=0-o7
e4: *_i32(a,uint32(l3)+12)=cp*-12+bs
o8= *_i32(a,uint32(l3)+8)
*_i32(a,uint32(l3)+8)=o8+cp
hm=g8
goto ar
eU: *_i64(a,uint32(l3)+8)=4294969296
g4=1
g5=16
goto e0
eV:Y=0
*_i64(a,uint32(l3)+40)=Y
*_i64(a,uint32(l3)+32)=Y
*_i64(a,uint32(l3)+24)=Y
*_i64(a,uint32(l3)+16)=Y
*_i64(a,uint32(l3)+8)=Y
*_i64(a,uint32(l3))=Y
oV=2
*_u8(a,uint32(l3)+44)=uint8(oV)
goto au
eW:g1= -1
goto eX
eY:g3= -4716
goto eZ
e1:Fn23899(m,l3)
a=m.M
o0=1
*_u8(a,uint32(l3)+42)=uint8(o0)
o1=int32(*_u8(a,uint32(l3)+44))
o2=o1&254
*_u8(a,uint32(l3)+44)=uint8(o2)
rY= *_i64(a,uint32(l3))
rZ=base.I64_rem_s(rY+43200000,int64(86400000))
co=base.I32_wrap_i64(rZ)
o3=base.I32_div_s(co,int32(3600000))
*_i32(a,uint32(l3)+20)=o3
g6=60000
g7=base.I32_div_s(co,g6)
o4=base.I32_rem_s(base.I32_extend16_s(g7),int32(60))
*_i32(a,uint32(l3)+24)=o4
*_f64(a,uint32(l3)+32)=base.F64_div(base.F64_convert_i32_s(co-g7*g6),float64(1000))
goto e2
e3:o6=base.I32_div_u_s(bs-1,int32(12))
cp=o6
goto e4
eL: *_i64(a,uint32(l3)+8)=4294969296
hh=1
hi=16
goto eR
eM:Z=0
*_i64(a,uint32(l3)+40)=Z
*_i64(a,uint32(l3)+32)=Z
*_i64(a,uint32(l3)+24)=Z
*_i64(a,uint32(l3)+16)=Z
*_i64(a,uint32(l3)+8)=Z
*_i64(a,uint32(l3))=Z
pb=2
*_u8(a,uint32(l3)+44)=uint8(pb)
goto at
eN:he= -1
goto eO
eP:hg= -4716
goto eQ
eS:Fn23899(m,l3)
a=m.M
pg=1
*_u8(a,uint32(l3)+42)=uint8(pg)
ph=int32(*_u8(a,uint32(l3)+44))
pi=ph&254
*_u8(a,uint32(l3)+44)=uint8(pi)
r0= *_i64(a,uint32(l3))
r1=base.I64_rem_s(r0+43200000,int64(86400000))
cr=base.I32_wrap_i64(r1)
pj=base.I32_div_s(cr,int32(3600000))
*_i32(a,uint32(l3)+20)=pj
hj=60000
hk=base.I32_div_s(cr,hj)
pk=base.I32_rem_s(base.I32_extend16_s(hk),int32(60))
*_i32(a,uint32(l3)+24)=pk
*_f64(a,uint32(l3)+32)=base.F64_div(base.F64_convert_i32_s(cr-hk*hj),float64(1000))
goto eT
J: *_u8(a,uint32(l3)+43)=uint8(ct)
goto as
eI: *_u8(a,uint32(l3)+43)=uint8(base.B2i32(bt==31))
goto as
av:ct=bt-29
goto J
eJ:pm=base.I32_rem_s(cs,int32(400))
pn=base.I32_rem_s(cs,int32(100))
if pn!=0{goto av
}
if pm==0{goto av
}
goto eK
x:goto dJ
dI:pv=1
*_u8(a,uint32(l3)+40)=uint8(pv)
pw=base.B2i32(aU<3)
if aU<3{goto e5
}
hu=aU
e6:hv=306001
px=base.I32_div_s(hu*hv+hv,int32(10000))
hw=hr-pw
hx=100
py=base.I32_div_u_s(hw*36525+172251900,hx)
hy=(hw+4800)&65535
pz=base.I32_div_u_s(hy,hx)
pA=base.I32_div_u_s(hy,int32(400))
jq=base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(hs+px+py-pz+pA+38),float64(-1524.5)),float64(8.64e+07)))
*_i64(a,uint32(l3))=jq
pB=int32(*_u8(a,uint32(l3)+42))
if pB==0{goto x
}
pC= *_i32(a,uint32(l3)+24)
pD= *_i32(a,uint32(l3)+20)
sl= *_f64(a,uint32(l3)+32)
jr=base.I64_extend_i32_s(pC*60000+pD*3600000)+(base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(sl,float64(1000)),float64(0.5)))+jq)
*_i64(a,uint32(l3))=jr
hz= *_i32(a,uint32(l3)+28)
if hz==0{goto x
}
hA=0
*_u16(a,uint32(l3)+41)=uint16(hA)
*_i32(a,uint32(l3)+28)=hA
pE=ht&230|8
*_u8(a,uint32(l3)+44)=uint8(pE)
*_i64(a,uint32(l3))=jr-base.I64_extend_i32_s(hz*60000)
goto x
dF:hp=1
hr=2000
hs=hp
aU=hp
goto dH
e5:hu=aU+12
goto e6
cl:pF=int32(*_u8(a,uint32(bW)+uint32(_consts[30])))
h=pF
i=9606208
goto d
cm:pG=int32(*_u8(a,uint32(cv)+uint32(_consts[30])))
h=pG
i=9606209
goto d
cn:pH=int32(*_u8(a,uint32(cw)+uint32(_consts[30])))
h=pH
i=9606210
goto d
co:pI=int32(*_u8(a,uint32(cx)+uint32(_consts[30])))
h=pI
i=9606211
goto d
cp:pJ=int32(*_u8(a,uint32(cy)+uint32(_consts[30])))
h=pJ
i=9606212
goto d
cq:pK=int32(*_u8(a,uint32(cz)+uint32(_consts[30])))
h=pK
i=9606213
goto d
cr:pL=int32(*_u8(a,uint32(cA)+uint32(_consts[30])))
h=pL
i=9606214
goto d
ai:pW=int32(*_u8(a,uint32(bu+hE)))
bu=bu+1
hF=pW
goto cf
aw:pU=int32(*_u8(a,uint32(l3)+44))
pV=pU|4
*_u8(a,uint32(l3)+44)=uint8(pV)
goto c
cg:if cC==0{goto aw
}
goto ai
ci:if cD!=0{goto cj
}
goto aw
b1:pY=int32(*_u8(a,uint32(l3)+41))
if pY!=0{N=d+9
goto G
}
pZ=int32(*_u8(a,uint32(l3)+42))
if pZ==0{c=e
goto a
}
*_i64(a,uint32(l3)+8)=4294969296
hQ=1
hR=d+9
hS=16
goto b7
b2:ab=0
*_i64(a,uint32(l3)+40)=ab
*_i64(a,uint32(l3)+32)=ab
*_i64(a,uint32(l3)+24)=ab
*_i64(a,uint32(l3)+16)=ab
*_i64(a,uint32(l3)+8)=ab
*_i64(a,uint32(l3))=ab
p1=2
*_u8(a,uint32(l3)+44)=uint8(p1)
N=cE
goto G
b3:hN= -1
goto b4
b5:hP= -4716
goto b6
ag:bw=bw+1
goto b8
e7: *_i32(a,uint32(l3)+16)=1
goto c
b9:if cH==0{goto e7
}
goto ag
ah:bx=bx+1
goto ca
e8: *_i64(a,uint32(l3)+12)=4294967297
goto c
cb:if cI==0{goto e8
}
goto ah
cd:if cJ!=0{goto ce
}
goto c
bV:qe=int32(*_u8(a,uint32(bV)+uint32(_consts[30])))
k=qe
l=9603672
goto e
bW:qf=int32(*_u8(a,uint32(cK)+uint32(_consts[30])))
k=qf
l=9603673
goto e
bX:qg=int32(*_u8(a,uint32(cL)+uint32(_consts[30])))
k=qg
l=9603674
goto e
bY:qh=int32(*_u8(a,uint32(cM)+uint32(_consts[30])))
k=qh
l=9603675
goto e
bZ:qi=int32(*_u8(a,uint32(cN)+uint32(_consts[30])))
k=qi
l=9603676
goto e
b0:qj=int32(*_u8(a,uint32(cO)+uint32(_consts[30])))
k=qj
l=9603677
goto e
bE: *_i64(a,uint32(l3)+8)=4294969296
h3=1
h4=16
goto bK
bF:ac=0
*_i64(a,uint32(l3)+40)=ac
*_i64(a,uint32(l3)+32)=ac
*_i64(a,uint32(l3)+24)=ac
*_i64(a,uint32(l3)+16)=ac
*_i64(a,uint32(l3)+8)=ac
*_i64(a,uint32(l3))=ac
qq=2
*_u8(a,uint32(l3)+44)=uint8(qq)
goto ae
bG:h0= -1
goto bH
bI:h2= -4716
goto bJ
bL:Fn23899(m,l3)
a=m.M
qv=1
*_u8(a,uint32(l3)+42)=uint8(qv)
qw=int32(*_u8(a,uint32(l3)+44))
qx=qw&254
*_u8(a,uint32(l3)+44)=uint8(qx)
r3= *_i64(a,uint32(l3))
r4=base.I64_rem_s(r3+43200000,int64(86400000))
cR=base.I32_wrap_i64(r4)
qy=base.I32_div_s(cR,int32(3600000))
*_i32(a,uint32(l3)+20)=qy
h5=60000
h6=base.I32_div_s(cR,h5)
qz=base.I32_rem_s(base.I32_extend16_s(h6),int32(60))
*_i32(a,uint32(l3)+24)=qz
*_f64(a,uint32(l3)+32)=base.F64_div(base.F64_convert_i32_s(cR-h6*h5),float64(1000))
goto bM
s:goto bR
bQ:qF=1
*_u8(a,uint32(l3)+40)=uint8(qF)
qG=base.B2i32(aV<3)
if aV<3{goto e9
}
id=aV
fa:ie=306001
qH=base.I32_div_s(id*ie+ie,int32(10000))
ig=ia-qG
ih=100
qI=base.I32_div_u_s(ig*36525+172251900,ih)
ii=(ig+4800)&65535
qJ=base.I32_div_u_s(ii,ih)
qK=base.I32_div_u_s(ii,int32(400))
jx=base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(ib+qH+qI-qJ+qK+38),float64(-1524.5)),float64(8.64e+07)))
*_i64(a,uint32(l3))=jx
qL=int32(*_u8(a,uint32(l3)+42))
if qL==0{goto s
}
qM= *_i32(a,uint32(l3)+24)
qN= *_i32(a,uint32(l3)+20)
sm= *_f64(a,uint32(l3)+32)
jy=base.I64_extend_i32_s(qM*60000+qN*3600000)+(base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(sm,float64(1000)),float64(0.5)))+jx)
*_i64(a,uint32(l3))=jy
ij= *_i32(a,uint32(l3)+28)
if ij==0{goto s
}
ik=0
*_u16(a,uint32(l3)+41)=uint16(ik)
*_i32(a,uint32(l3)+28)=ik
qO=ic&230|8
*_u8(a,uint32(l3)+44)=uint8(qO)
*_i64(a,uint32(l3))=jy-base.I64_extend_i32_s(ij*60000)
goto s
bN:h8=1
ia=2000
ib=h8
aV=h8
goto bP
e9:id=aV+12
goto fa
bS:jC=c1-jB
goto bT
bC:if cS!=0{goto bD
}
qP=Fn23910(m,l0)
a=m.M
qQ=m.ExcPending
if qQ!=0{goto b
}
if qP==0{c=e
goto a
}
qR=int32(*_u8(a,uint32(l3)+44))
if qR&8!=0{goto c
}
qS=int32(*_u8(a,uint32(l3)+40))
if qS!=0{goto C
}
qT=int32(*_u8(a,uint32(l3)+41))
if qT==0{goto fb
}
ip= *_i32(a,uint32(l3)+8)
if uint32(ip-10000)<4294952583{goto fc
}
qU= *_i32(a,uint32(l3)+16)
qV= *_i32(a,uint32(l3)+12)
iq=ip
ir=qU
aW=qV
fd:is=int32(*_u8(a,uint32(l3)+44))
if is&1==0{goto fe
}
fc:ae=0
*_i64(a,uint32(l3)+40)=ae
*_i64(a,uint32(l3)+32)=ae
*_i64(a,uint32(l3)+24)=ae
*_i64(a,uint32(l3)+16)=ae
*_i64(a,uint32(l3)+8)=ae
*_i64(a,uint32(l3))=ae
qW=2
*_u8(a,uint32(l3)+44)=uint8(qW)
ff:jF= *_i64(a,uint32(l3))
cT=0
jG=jF
jH=0
fg:aZ=0
*_i64(a,uint32(at)+32)=aZ
*_i64(a,uint32(at)+24)=aZ
*_i64(a,uint32(at)+16)=aZ
*_i64(a,uint32(at)+8)=aZ
*_i64(a,uint32(at))=aZ
q7=1
*_u8(a,uint32(b)+160)=uint8(q7)
c2=jG-jH
*_i64(a,uint32(b)+120)=c2
q8=Fn23913(m,b+120,l0)
a=m.M
q9=m.ExcPending
if q9!=0{goto b
}
if q8!=0{c=e
goto a
}
g=b+120
ra=int32(*_u8(a,uint32(g)+40))
if ra!=0{goto D
}
rb=int32(*_u8(a,uint32(g)+41))
if rb==0{goto fh
}
iB= *_i32(a,uint32(g)+8)
if uint32(iB-10000)<4294952583{goto fi
}
rc= *_i32(a,uint32(g)+16)
rd= *_i32(a,uint32(g)+12)
iC=iB
iD=rc
aX=rd
fj:iE=int32(*_u8(a,uint32(g)+44))
if iE&1==0{goto fk
}
fi:af=0
*_i64(a,uint32(g)+40)=af
*_i64(a,uint32(g)+32)=af
*_i64(a,uint32(g)+24)=af
*_i64(a,uint32(g)+16)=af
*_i64(a,uint32(g)+8)=af
*_i64(a,uint32(g))=af
re=2
*_u8(a,uint32(g)+44)=uint8(re)
fl:r6= *_i64(a,uint32(b)+120)
jK=r6-jF
if jK!=0{goto fm
}
fn:a0=0
*_i64(a,uint32(as)+32)=a0
*_i64(a,uint32(as)+24)=a0
*_i64(a,uint32(as)+16)=a0
*_i64(a,uint32(as)+8)=a0
*_i64(a,uint32(as))=a0
*_i64(a,uint32(l3))=c2
rp=8
*_u8(a,uint32(l3)+44)=uint8(rp)
rq=1
*_u8(a,uint32(l3)+40)=uint8(rq)
goto c
C:goto ff
fe:qX=1
*_u8(a,uint32(l3)+40)=uint8(qX)
qY=base.B2i32(aW<3)
if aW<3{goto fo
}
it=aW
fp:iu=306001
qZ=base.I32_div_s(it*iu+iu,int32(10000))
iv=iq-qY
iw=100
q0=base.I32_div_u_s(iv*36525+172251900,iw)
ix=(iv+4800)&65535
q1=base.I32_div_u_s(ix,iw)
q2=base.I32_div_u_s(ix,int32(400))
jD=base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(ir+qZ+q0-q1+q2+38),float64(-1524.5)),float64(8.64e+07)))
*_i64(a,uint32(l3))=jD
q3=int32(*_u8(a,uint32(l3)+42))
if q3==0{goto C
}
q4= *_i32(a,uint32(l3)+24)
q5= *_i32(a,uint32(l3)+20)
sn= *_f64(a,uint32(l3)+32)
jE=base.I64_extend_i32_s(q4*60000+q5*3600000)+(base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(sn,float64(1000)),float64(0.5)))+jD)
*_i64(a,uint32(l3))=jE
iy= *_i32(a,uint32(l3)+28)
if iy==0{goto C
}
iz=0
*_u16(a,uint32(l3)+41)=uint16(iz)
*_i32(a,uint32(l3)+28)=iz
q6=is&230|8
*_u8(a,uint32(l3)+44)=uint8(q6)
*_i64(a,uint32(l3))=jE-base.I64_extend_i32_s(iy*60000)
goto C
fb:io=1
iq=2000
ir=io
aW=io
goto fd
fo:it=aW+12
goto fp
D:goto fl
fk:rf=1
*_u8(a,uint32(g)+40)=uint8(rf)
rg=base.B2i32(aX<3)
if aX<3{goto fq
}
iF=aX
fr:iG=306001
rh=base.I32_div_s(iF*iG+iG,int32(10000))
iH=iC-rg
iI=100
ri=base.I32_div_u_s(iH*36525+172251900,iI)
iJ=(iH+4800)&65535
rj=base.I32_div_u_s(iJ,iI)
rk=base.I32_div_u_s(iJ,int32(400))
jI=base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(iD+rh+ri-rj+rk+38),float64(-1524.5)),float64(8.64e+07)))
*_i64(a,uint32(g))=jI
rl=int32(*_u8(a,uint32(g)+42))
if rl==0{goto D
}
rm= *_i32(a,uint32(g)+24)
rn= *_i32(a,uint32(g)+20)
so= *_f64(a,uint32(g)+32)
jJ=base.I64_extend_i32_s(rm*60000+rn*3600000)+(base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(so,float64(1000)),float64(0.5)))+jI)
*_i64(a,uint32(g))=jJ
iK= *_i32(a,uint32(g)+28)
if iK==0{goto D
}
iL=0
*_u16(a,uint32(g)+41)=uint16(iL)
*_i32(a,uint32(g)+28)=iL
ro=iE&230|8
*_u8(a,uint32(g)+44)=uint8(ro)
*_i64(a,uint32(g))=jJ-base.I64_extend_i32_s(iK*60000)
goto D
fh:iA=1
iC=2000
iD=iA
aX=iA
goto fj
fq:iF=aX+12
goto fr
fm:if uint32(cT)<3{cT=cT+1
jG=c2
jH=jK
goto fg
}
goto fn
p:goto aN
aM:rz=1
*_u8(a,uint32(l3)+40)=uint8(rz)
rA=base.B2i32(aY<3)
if aY<3{goto fs
}
iS=aY
ft:iT=306001
rB=base.I32_div_s(iS*iT+iT,int32(10000))
iU=iP-rA
iV=100
rC=base.I32_div_u_s(iU*36525+172251900,iV)
iW=(iU+4800)&65535
rD=base.I32_div_u_s(iW,iV)
rE=base.I32_div_u_s(iW,int32(400))
jL=base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(iQ+rB+rC-rD+rE+38),float64(-1524.5)),float64(8.64e+07)))
*_i64(a,uint32(l3))=jL
rF=int32(*_u8(a,uint32(l3)+42))
if rF==0{goto p
}
rG= *_i32(a,uint32(l3)+24)
rH= *_i32(a,uint32(l3)+20)
sp= *_f64(a,uint32(l3)+32)
jM=base.I64_extend_i32_s(rG*60000+rH*3600000)+(base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(sp,float64(1000)),float64(0.5)))+jL)
*_i64(a,uint32(l3))=jM
iX= *_i32(a,uint32(l3)+28)
if iX==0{goto p
}
iY=0
*_u16(a,uint32(l3)+41)=uint16(iY)
*_i32(a,uint32(l3)+28)=iY
rI=iR&230|8
*_u8(a,uint32(l3)+44)=uint8(rI)
*_i64(a,uint32(l3))=jM-base.I64_extend_i32_s(iX*60000)
goto p
aJ:iN=1
iP=2000
iQ=iN
aY=iN
goto aL
fs:iS=aY+12
goto ft
}
func Fn24099(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var q,gJ,gK,gL,b,an,ds,c,k,gM,gN,gO,W,gP,dt,du int32
var bM,bN,bO,aR,gQ,aS,gR,dv,aT,dw,aU,ao,X,dx,gS,dy int32
var bP,bQ,bR,dz,bS,bT,dA,Y,dB,gT,gU,gV,r,gW,gX,bU int32
var i,x,L,s,gY,gZ,l,g0,g1,N,g2,dC,dD,dE,g,bV int32
var Z,g3,dF,g4,g5,dG,g6,bW,dH,dI,g7,g8,dJ,g9,bX,dK int32
var aV,aa,ab,bY,dL,ha,hb,dM,hc,bZ,dN,hd,t,b0,ap,he int32
var hf,dO,dP,dQ,b1,aW,b2,dR,b3,dS,h,v,b4,b5,b6,e int32
var hg,aq,aX,aY,aZ,hh,hi,b7,b8,b9,dT,dU,dV,ca,dW,cb int32
var dX,hj,hk,cc,dY,hl,hm,hn,ar,ho,dZ,hp,hq,hr,d0,hs int32
var as,ht,hu,hv,hw,d1,d2,hx,d3,hy,hz,hA,hB,hC,hD,hE int32
var hF,hG,hH,d4,d5,d6,f,hI,hJ,a0,hK,hL,hM,hN,hO,d7 int32
var d8,a1,hP,cd,hQ,hR,hS,hT,hU,hV,hW,hX,at,ce,cf,hY int32
var d9,hZ,cg,h0,h1,h2,h3,h4,ea,h5,h6,h7,eb,ec,ed,ac int32
var h8,h9,ee,ia,ib,au,av,ef,ch,eg,a2,ic,u,a3,eh,ei int32
var ej,B,ci,ek,el,em,cj,en,aw,eo,a4,ep,ck,eq,er,cl int32
var a5,es,et,eu,ev,ew,ex,id,ey,C,ie,ax,a6,ig,ih,a7 int32
var ii,D,ij,ik,il,ez,eA,eB,cm,eC,im,eD,cn,in,io,ip int32
var a8,eE,co,eF,eG,eH,iq,ir,cp,cq,cr,eI,eJ,is,ay,it int32
var iu,iv,eK,iw,ix,iy,iz,iA,iB,iC,a9,iD,cs,eL,iE,eM int32
var ba,bb,eN,iF,iG,ad,eO,iH,ct,iI,iJ,eP,iK,iL,iM,cu int32
var iN,iO,eQ,eR,iP,iQ,iR,iS,eS,Q,eT,ae,cv,eU,eV,eW int32
var cw,cx,cy,eX,eY,eZ,cz,e0,cA,iT,cB,iU,iV,iW,iX,iY int32
var iZ,i0,i1,i2,i3,i4,cC,cD,bc,i5,i6,cE,cF,cG,e1,e2 int32
var e3,cH,e4,bd,e5,az,e6,i7,be,i8,i9,ja,e7,jb,jc,jd int32
var je,jf,jg,af,jh,e8,ji,aA,bf,jj,jk,jl,e9,jm,jn,jo int32
var bg,aB,jp,ag,bh,aC,j,E,jq,jr,js,fa,fb,fc,fd,cI int32
var fe,cJ,jt,ju,jv,jw,jx,jy,jz,jA,jB,jC,jD,cK,ff,jE int32
var jF,jG,jH,jI,jJ,jK,jL,jM,jN,aD,jO,jP,fg,jQ,jR,jS int32
var cL,jT,cM,jU,bi,jV,jW,fh,aE,fi,jX,jY,jZ,bj,j0,aF int32
var O,j1,j2,j3,j4,j5,j6,j7,j8,j9,ah,cN,ka,kb,kc,kd int32
var ke,bk,cO,fj,kf,cP,cQ,kg,kh,ki,kj,kk,kl,km,kn,ko int32
var kp,fk,fl,fm,cR,fn,kq,kr,fo,ks,kt,o,ku,fp,fq,aG int32
var kv,kw,kx,ky,kz,kA,fr,kB,kC,kD,bl,kE,kF,kG,kH,kI int32
var cS,kJ,kK,kL,cT,kM,kN,fs,kO,d,ft,kP,p,F,G,cU int32
var fu,fv,fw,cV,fx,aH,fy,bm,fz,cW,fA,fB,cX,bn,fC,fD int32
var fE,fF,fG,fH,kQ,fI,H,kR,kS,kT,kU,kV,kW,bo,kX,I int32
var kY,kZ,k0,fJ,fK,fL,cY,fM,k1,fN,cZ,k2,k3,k4,bp,fO int32
var c0,fP,fQ,fR,k5,k6,c1,c2,c3,fS,fT,k7,aI,k8,bq,k9 int32
var la,lb,br,lc,ld,le,lf,lg,lh,li,lj,lk,ll,c4,lm,ln int32
var lo,lp,lq,fU,bs,lr,fV,c5,ls,lt,lu,lv,lw,lx,ly,lz int32
var lA,lB,fW,fX,fY,fZ,f0,c6,f1,c7,lC,lD,lE,lF,lG,lH int32
var lI,lJ,lK,lL,lM,c8,f2,lN,lO,lP,lQ,lR,lS,lT,lU,lV int32
var lW,c9,lX,lY,lZ,l6,l7,l8,l9,ma,mb,mc,R,md,me,mf int32
var mg,f3,mh,mi,mj,bt,aJ,bu,mk,ml,mm,f4,mn,mo,mp,n int32
var y,f5,f6,da,bv,bw,f7,f8,S,f9,mq,bx,ga,mr,gb,ms int32
var gc,mt,db,gd,ge,by,mu,gf,gg,mv,mw,dc,dd,gh,mx,my int32
var mz,mA,gi,mB,mC,mD,bz,mE,mF,mG,mH,mI,de,mJ,mK,mL int32
var df,mM,mN,gj,mO,dg,dh,mP,w,mQ,mR,bA,gk,gl,gm,gn int32
var gp,di,gq,dj,mS,mT,mU,mV,mW,mX,mY,mZ,m0,m1,m2,dk int32
var gr,m3,m4,m5,m6,m7,m8,m9,na,nb,nc,nd,ne,nf,ng,nh int32
var ni,nj,nk,nl,nm,P,J,z,A,K,dl,nn,bB,bC,bD,bE int32
var bF,bG,bH,no,np,nq,gs,nr,ns,nt,ai,aj,T,U,ak,aK int32
var gt,nu,nv,nw,bI,bJ,aL,aM,al,nx,ny,nz,nA,nB,nC,nD int32
var nE,nF,nG,dm,bK,nH int32
var bL,nI,am,dn,aN,aO,aP,gu,nJ,gv,gw,nK,gx,aQ,do,nL int64
var dp,gy,nM,dq,V,gz,gA,gB,gC,gD,nN,dr,gE,nO,gF,gG int64
var gH,gI int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=hC,hE,hT,h5,iY,i0,jx,jz,jI,jK,kk,km,kK,lg,li,lw
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=ly,lG,lI,lR,lT,l7,l9,mK,mW,mY,m7,m9,nh,nj,nB,nD
q=0
gJ=m.G0
gK=m.G4
if gJ-gK<65536{goto as
}
gL=m.G0
b=gL-80
m.G0=b
an= *_i32(a,uint32(l0))
ds=0
*_i32(a,uint32(b)+12)=ds
c=l0+44
k=l2+1
if k==ds{goto at
}
bL=64
au:if uint64(bL)<uint64(base.I64_extend_i32_u(k)){bL=bL<<1
goto au
}
gN=Fn22857(m)
a=m.M
gO=m.ExcPending
if gO!=0{goto a
}
if gN==0{goto av
}
aw: *_i32(a,uint32(c))=7
dm=b
bK=c
H:nH= *_i32(a,uint32(bK))
*_i32(a,uint32(bK))=0
m.G0=dm+80
return nH
as:base.Wasm_trap_unreachable()
for{}
g: *_i32(a,uint32(bI))=bJ
if al==0{dm=aL
bK=aM
goto H
}
nx= *(*int32)(unsafe.Add(a,_consts[22]))
if nx!=0{goto ax
}
ay:nF= *(*int32)(unsafe.Add(a,_consts[23]))
m.T0[nF].(func(*base.Module,int32))(m,al)
a=m.M
nG=m.ExcPending
if nG!=0{goto a
}
dm=aL
bK=aM
goto H
h:aK=0
*_i32(a,uint32(T)+12)=aK
gt= *_i32(a,uint32(ai)+52)
if gt==aK{bI=aj
bJ=aK
aL=T
aM=U
al=ak
goto g
}
*_i32(a,uint32(ai)+52)=0
nu=Fn23062(m,gt)
a=m.M
nv=m.ExcPending
if nv!=0{goto a
}
nw= *_i32(a,uint32(ai)+44)
if nw!=0{bI=aj
bJ=aK
aL=T
aM=U
al=ak
goto g
}
*_i32(a,uint32(U))=nu
bI=aj
bJ=aK
aL=T
aM=U
al=ak
goto g
I:bH= *_i32(a,uint32(bD)+28)
no= *_i32(a,uint32(bD)+24)
Fn24060(m,no)
a=m.M
np=m.ExcPending
if np!=0{goto a
}
Fn24061(m,bD)
a=m.M
nq=m.ExcPending
if nq!=0{goto a
}
gs= *_i32(a,uint32(bH)+52)
if gs==0{ai=bB
aj=bC
T=bE
U=bF
ak=bG
goto h
}
*_i32(a,uint32(bH)+52)=0
nr=Fn23062(m,gs)
a=m.M
ns=m.ExcPending
if ns!=0{goto a
}
nt= *_i32(a,uint32(bH)+44)
if nt!=0{ai=bB
aj=bC
T=bE
U=bF
ak=bG
goto h
}
*_i32(a,uint32(bH)+44)=nr
ai=bB
aj=bC
T=bE
U=bF
ak=bG
goto h
f:dl= *_i32(a,uint32(z)+12)
nn= *_i32(a,uint32(A))
if nn==0{bI=J
bJ=dl
aL=z
aM=A
al=K
goto g
}
if dl==0{ai=P
aj=J
T=z
U=A
ak=K
goto h
}
bB=P
bC=J
bD=dl
bE=z
bF=A
bG=K
goto I
J:if r==0{goto K
}
gl= *_i32(a,uint32(r))
gm=1
*_i32(a,uint32(r))=gl-gm
if gm<gl{goto K
}
gn= *_i32(a,uint32(r)+28)
if 0<gn{goto az
}
aA:m3= *(*int32)(unsafe.Add(a,_consts[22]))
if m3!=0{goto aB
}
aC:nb= *(*int32)(unsafe.Add(a,_consts[23]))
m.T0[nb].(func(*base.Module,int32))(m,r)
a=m.M
nc=m.ExcPending
if nc!=0{goto a
}
K:if bA!=0{goto aD
}
aE: *_i32(a,uint32(b)+12)=gk
P=l0
J=l5
z=b
A=c
K=Y
goto f
r:base.MemoryFill(m,w,int32(0),int32(296))
*_i32(a,uint32(w)+48)=15705
*_i32(a,uint32(w)+28)=l0
*_i32(a,uint32(w)+72)=w+288
*_i32(a,uint32(w)+24)=n
if gh!=0{goto aF
}
mR=1
*_u8(a,uint32(w)+16)=uint8(mR)
aG:bA=y
gk=w
goto J
s:Fn24060(m,dg)
a=m.M
mP=m.ExcPending
if mP!=0{goto a
}
bA=dh
gk=q
goto J
b:f5=0
f6=base.B2i32(n!=f5)
da= *_i32(a,uint32(c))
if n==f5{dc=f6
dd=da
goto L
}
if da!=0{dc=f6
dd=da
goto L
}
nN= *_i64(a,uint32(n)+32)
if nN<=0{goto aH
}
dr=0
aI:bv= *_i32(a,uint32(n+56+base.I32_wrap_i64(dr)<<2))
bw= *_i32(a,uint32(bv)+52)
if bw<=0{goto M
}
f7=bw&3
f8=0
if 4<=uint32(bw){goto aJ
}
gd=f8
aK:ge=f7
by=bv+gd*104+84
aL:mu= *_i32(a,uint32(by))
gf=1
*_i32(a,uint32(by))=mu|gf
gg=ge-gf
if gg!=0{ge=gg
by=by+104
goto aL
}
M:Fn24115(m,l0,bv)
a=m.M
mv=m.ExcPending
if mv!=0{goto a
}
gE=dr+1
nO= *_i64(a,uint32(n)+32)
if gE<nO{dr=gE
goto aI
}
mw= *_i32(a,uint32(c))
dc=1
dd=mw
L:if dd!=0{dg=n
dh=y
goto s
}
gh=dc
aM:mx=Fn22857(m)
a=m.M
my=m.ExcPending
if my!=0{goto a
}
if mx!=0{goto t
}
mz= *(*int32)(unsafe.Add(a,_consts[22]))
if mz!=0{goto aN
}
mN= *(*int32)(unsafe.Add(a,_consts[47]))
gj=m.T0[mN].(func(*base.Module,int32)int32)(m,296)
a=m.M
mO=m.ExcPending
if mO!=0{goto a
}
if gj!=0{w=gj
goto r
}
t: *_i32(a,uint32(c))=7
dg=n
dh=y
goto s
N:if g==0{n=i
y=aJ
goto b
}
bu= *_i32(a,uint32(g)+28)
mk= *_i32(a,uint32(g)+24)
Fn24060(m,mk)
a=m.M
ml=m.ExcPending
if ml!=0{goto a
}
Fn24061(m,g)
a=m.M
mm=m.ExcPending
if mm!=0{goto a
}
f4= *_i32(a,uint32(bu)+52)
if f4==0{n=i
y=aJ
goto b
}
*_i32(a,uint32(bu)+52)=0
mn=Fn23062(m,f4)
a=m.M
mo=m.ExcPending
if mo!=0{goto a
}
mp= *_i32(a,uint32(bu)+44)
if mp!=0{n=i
y=aJ
goto b
}
*_i32(a,uint32(bu)+44)=mn
n=i
y=aJ
goto b
i: *_i32(a,uint32(c))=7
aJ=bt
goto N
j:if aC<=bh{goto aO
}
V=0
*_i64(a,uint32(b)+56)=V
*_i64(a,uint32(b)+48)=V
*_i64(a,uint32(b)+32)=V
*_i64(a,uint32(b)+40)=V
*_i64(a,uint32(b)+64)=V
*_i64(a,uint32(b)+72)=V
*_i32(a,uint32(b)+56)=32
*_i32(a,uint32(b)+48)=1
*_i64(a,uint32(b)+16)=V
*_i32(a,uint32(b)+24)=0
aD= *_i32(a,uint32(l0))
if ag!=0{bi=aD
goto u
}
jO= *_i32(a,uint32(aD)+68)
if jO!=0{bi=aD
goto u
}
jP= *_i32(a,uint32(aD)+156)
if jP==0{bi=aD
goto u
}
*_i32(a,uint32(b)+72)=b+16
fg=0
jQ= *_i32(a,uint32(c))
if jQ!=0{cM=fg
goto O
}
jR=Fn22857(m)
a=m.M
jS=m.ExcPending
if jS!=0{goto a
}
if jR==0{goto aP
}
aQ: *_i32(a,uint32(c))=7
cM=fg
O: *_i32(a,uint32(b)+16)=cM
jU= *_i32(a,uint32(l0))
bi=jU
u:jV= *_i32(a,uint32(bi)+68)
if jV==1{goto aR
}
*_i32(a,uint32(b)+56)=120
*_i32(a,uint32(b)+48)=15
fh=15711
aE=1440
fi=15712
aS: *_i32(a,uint32(b)+36)=fh
*_i32(a,uint32(b)+32)=fi
jX= *_i32(a,uint32(c))
if jX!=0{goto aT
}
jY=Fn22857(m)
a=m.M
jZ=m.ExcPending
if jZ!=0{goto a
}
if jY==0{goto aU
}
aV:if aE==0{goto aW
}
*_i32(a,uint32(c))=7
aF=0
k: *_i32(a,uint32(b)+52)=aF
O=Fn24015(m,l0)
a=m.M
j1=m.ExcPending
if j1!=0{goto a
}
j2= *_i32(a,uint32(l0)+44)
if j2!=0{goto aX
}
if ag!=0{goto aY
}
aZ:j6=ag+48
*_u8(a,uint32(j))=uint8(j6)
Fn24113(m,l0,l4,j,k,1,15713,b+32)
a=m.M
j7=m.ExcPending
if j7!=0{goto a
}
j8= *_i32(a,uint32(b)+56)
if 0<j8{goto a0
}
a1:kr= *_i32(a,uint32(c))
if kr!=0{goto l
}
fo= *_i32(a,uint32(b)+64)
ks=Fn22857(m)
a=m.M
kt=m.ExcPending
if kt!=0{goto a
}
if ks==0{goto a2
}
a3:if fo< -19{goto l
}
*_i32(a,uint32(c))=7
l:c4= *_i32(a,uint32(b)+16)
lm= *_i32(a,uint32(c))
if lm!=0{bs=c4
goto v
}
ln= *_i32(a,uint32(b)+72)
if ln==0{bs=c4
goto v
}
Fn24114(m,l0,c4)
a=m.M
lo=m.ExcPending
if lo!=0{goto a
}
lp= *_i32(a,uint32(b)+12)
lq= *_i32(a,uint32(b)+16)
*_i32(a,uint32(lp)+24)=lq
fU=0
*_i32(a,uint32(b)+16)=fU
bs=fU
v:Fn24060(m,bs)
a=m.M
lr=m.ExcPending
if lr!=0{goto a
}
fV=b+60
c5= *_i32(a,uint32(b)+60)
if c5!=0{goto a4
}
a5:fW=0
*_i32(a,uint32(fV)+8)=fW
*_i64(a,uint32(fV))=0
if O==fW{goto P
}
fX= *_i32(a,uint32(O))
fY=1
*_i32(a,uint32(O))=fX-fY
if fY<fX{goto P
}
fZ= *_i32(a,uint32(O)+28)
if 0<fZ{goto a6
}
a7:lN= *(*int32)(unsafe.Add(a,_consts[22]))
if lN!=0{goto a8
}
a9:lV= *(*int32)(unsafe.Add(a,_consts[23]))
m.T0[lV].(func(*base.Module,int32))(m,O)
a=m.M
lW=m.ExcPending
if lW!=0{goto a
}
P:c9= *_i32(a,uint32(b)+52)
if c9!=0{goto ba
}
bb:R= *_i32(a,uint32(b)+12)
if R==0{P=l0
J=l5
z=b
A=c
K=j
goto f
}
Fn24106(m,c,R)
a=m.M
md=m.ExcPending
if md!=0{goto a
}
me= *_i32(a,uint32(c))
if me!=0{bB=l0
bC=l5
bD=R
bE=b
bF=c
bG=j
goto I
}
mf= *_i32(a,uint32(R)+72)
mg=int32(*_u16(a,uint32(mf)+4))
f3=R+mg*104
mh= *_i32(a,uint32(f3)+92)
if mh==0{P=l0
J=l5
z=b
A=c
K=j
goto f
}
mi= *_i32(a,uint32(R)+48)
m.T0[mi].(func(*base.Module,int32,int32))(m,R,f3+80)
a=m.M
mj=m.ExcPending
if mj!=0{goto a
}
P=l0
J=l5
z=b
A=c
K=j
goto f
Q:if dA!=0{goto bc
}
dB=1
bd:if dB!=0{goto be
}
gU=48
*_u8(a,uint32(Y))=uint8(gU)
Fn24014(m,l0)
a=m.M
gV=m.ExcPending
if gV!=0{goto a
}
r=Fn24015(m,l0)
a=m.M
gW=m.ExcPending
if gW!=0{goto a
}
gX= *_i32(a,uint32(l0)+44)
if gX!=0{dg=q
dh=q
goto s
}
bU=l0+76
i=q
x=q
L=q
s=q
bf:if i!=0{goto bg
}
l=0
bh:nI=int64(*_i32(a,uint32(r)+24))
am=2
bi:if am<nI{am=am<<1
goto bi
}
dn=am*104+am<<2+80
g0=Fn22857(m)
a=m.M
g1=m.ExcPending
if g1!=0{goto a
}
if g0==0{goto bj
}
bk:dC=0
if dn<=0{g=dC
goto R
}
*_i32(a,uint32(c))=7
g=dC
R:if L!=0{goto bl
}
if k==0{goto bm
}
if uint32(s)<uint32(k){goto bn
}
bX=x
dK=s
bo:if k!=0{goto bp
}
bq:t=bX
b0=dK
ap=k
S:he= *_i32(a,uint32(c))
if he!=0{aJ=t
goto N
}
hf= *_i32(a,uint32(r)+28)
if 0<hf{goto br
}
bs:if l==0{goto m
}
iG= *_i32(a,uint32(l)+92)
if iG!=0{goto m
}
ad= *_i32(a,uint32(L)+4)
eO=0
*_i32(a,uint32(l)+156)=eO
if ad==eO{goto m
}
iH= *_i32(a,uint32(L))
ct= *_i32(a,uint32(l)+160)
if uint32(ad)<=uint32(ct){goto bt
}
iJ= *_i32(a,uint32(l)+28)
if ct!=0{goto bu
}
eP=64
bv:aQ=base.I64_extend_i32_s(eP)
bw:if uint64(aQ)<uint64(base.I64_extend_i32_u(ad)){aQ=aQ<<1
goto bw
}
iK= *_i32(a,uint32(l)+152)
iL=Fn22857(m)
a=m.M
iM=m.ExcPending
if iM!=0{goto a
}
if iL!=0{goto T
}
cu=Fn22861(m,iK,aQ)
a=m.M
iN=m.ExcPending
if iN!=0{goto a
}
if cu==0{goto T
}
*_i32(a,uint32(l)+152)=cu
*_u32(a,uint32(l)+160)=uint32(aQ)
iO= *_i32(a,uint32(l)+156)
eQ=cu
eR=iO
bx:if ad!=0{goto by
}
bz:iP= *_i32(a,uint32(l)+156)
*_i32(a,uint32(l)+156)=iP+ad
m: *_i32(a,uint32(g)+44)=l4
iQ=1
*_u8(a,uint32(g)+60)=uint8(iQ)
Fn24106(m,c,g)
a=m.M
iR=m.ExcPending
if iR!=0{goto a
}
iS= *_i32(a,uint32(g)+52)
if 0<iS{goto bA
}
bB:be= *_i32(a,uint32(g)+28)
i8= *_i32(a,uint32(g)+24)
Fn24060(m,i8)
a=m.M
i9=m.ExcPending
if i9!=0{goto a
}
Fn24061(m,g)
a=m.M
ja=m.ExcPending
if ja!=0{goto a
}
e7= *_i32(a,uint32(be)+52)
if e7==0{n=i
y=t
goto b
}
*_i32(a,uint32(be)+52)=0
jb=Fn23062(m,e7)
a=m.M
jc=m.ExcPending
if jc!=0{goto a
}
jd= *_i32(a,uint32(be)+44)
if jd!=0{n=i
y=t
goto b
}
*_i32(a,uint32(be)+44)=jb
n=i
y=t
goto b
w:X= *_i32(a,uint32(an)+28)
if X<=0{goto bC
}
dx=1
gS= *_i32(a,uint32(an)+32)
dy=0
bP=dy
bQ=gS
bR=dy
bD:dz= *_i32(a,uint32(bQ))
if aU!=dz{goto bE
}
ag=bR
bh=X
aC=bP+1
j=ao
goto j
bF:if l2!=0{goto bG
}
bH:if l3&1==0{dA=dt
Y=W
goto Q
}
bN=q
bO=q
bI:aR=bO+1
gQ=int32(*_u8(a,uint32(l1+bO)))
if uint32(gQ)<192{aT=aR
goto x
}
if l2<=aR{aT=aR
goto x
}
aS=aR
bJ:gR=int32(*_i8(a,uint32(l1+aS)))
if-65<gR{aT=aS
goto x
}
dv=aS+1
if l2!=dv{aS=dv
goto bJ
}
aU=bN+1
ao=W
goto w
U:if l3&1!=0{aU=q
ao=bM
goto w
}
dA=du
Y=bM
goto Q
at:gM= *_i32(a,uint32(an)+60)
du=gM
bM=q
goto U
bK:dt= *_i32(a,uint32(an)+60)
if 0<l2{goto bF
}
du=dt
bM=W
goto U
a:return 0
av:W=Fn22861(m,0,bL)
a=m.M
gP=m.ExcPending
if gP!=0{goto a
}
if W!=0{goto bK
}
goto aw
bG:base.MemoryCopy(m,W+1,l1,l2)
goto bH
bL:aU=dw
ao=W
goto w
x:dw=bN+1
if aT<l2{bN=dw
bO=aT
goto bI
}
goto bL
bC:ag=0
bh=X
aC=1
j=ao
goto j
bE:bS=bP+1
if dz==aU+dx{goto bM
}
bT=bR
bN:if bS!=X{bP=bS
bQ=bQ+4
bR=bT
goto bD
}
ag=bT
bh=X
aC=X+dx
j=ao
goto j
bM:bT=bS
goto bN
bc:dB=l3&136
goto bd
be:gT= *_i32(a,uint32(an)+28)
ag=0
bh=gT
aC=q
j=Y
goto j
bO:n=aB
y=t
goto b
bg:gY= *_i32(a,uint32(i)+32)
gZ= *_i32(a,uint32(i+gY<<2+52))
l=gZ
goto bh
bP:dD=base.I32_wrap_i64(dn)
if dD!=0{goto bQ
}
bR:dE=base.I32_wrap_i64(am)
*_i32(a,uint32(N)+52)=dE
*_i32(a,uint32(N)+48)=15705
*_i32(a,uint32(N)+28)=l0
*_i32(a,uint32(N)+72)=N+dE*104+80
g=N
goto R
bj:N=Fn22859(m,dn)
a=m.M
g2=m.ExcPending
if g2!=0{goto a
}
if N!=0{goto bP
}
goto bk
bQ:base.MemoryFill(m,N,int32(0),dD)
goto bR
y:bY=aV+1
if uint32(ab)<uint32(bY){goto bS
}
bZ=aa
dN=ab
bT:hd=0
*_u8(a,uint32(aV+bZ))=uint8(hd)
t=bZ
b0=dN
ap=bY
goto S
V: *_i32(a,uint32(c))=7
aV=bV
aa=x
ab=s
goto y
bl:bV=0
Z= *_i32(a,uint32(L)+4)
if Z==bV{aV=bV
aa=x
ab=s
goto y
}
g3= *_i32(a,uint32(L))
if uint32(s)<uint32(Z){goto bU
}
bW=x
dH=s
bV:if Z!=0{goto bW
}
bX:aV=Z
aa=bW
ab=dH
goto y
bU:if s!=0{goto bY
}
dF=64
bZ:aN=base.I64_extend_i32_s(dF)
b0:if uint64(aN)<uint64(base.I64_extend_i32_u(Z)){aN=aN<<1
goto b0
}
g4=Fn22857(m)
a=m.M
g5=m.ExcPending
if g5!=0{goto a
}
if g4!=0{goto V
}
dG=Fn22861(m,x,aN)
a=m.M
g6=m.ExcPending
if g6!=0{goto a
}
if dG==0{goto V
}
bW=dG
dH=base.I32_wrap_i64(aN)
goto bV
bY:dF=s
goto bZ
bW:base.MemoryCopy(m,bW,g3,Z)
goto bX
bm:t=x
b0=s
ap=0
goto S
bn:if s!=0{goto b1
}
dI=64
b2:aO=base.I64_extend_i32_s(dI)
b3:if uint64(aO)<uint64(base.I64_extend_i32_u(k)){aO=aO<<1
goto b3
}
g7=Fn22857(m)
a=m.M
g8=m.ExcPending
if g8!=0{goto a
}
if g7!=0{bt=x
goto i
}
dJ=Fn22861(m,x,aO)
a=m.M
g9=m.ExcPending
if g9!=0{goto a
}
if dJ==0{bt=x
goto i
}
bX=dJ
dK=base.I32_wrap_i64(aO)
goto bo
b1:dI=s
goto b2
bp:base.MemoryCopy(m,bX,Y,k)
goto bq
bS:if ab!=0{goto b4
}
dL=64
b5:aP=base.I64_extend_i32_s(dL)
b6:if uint64(aP)<uint64(base.I64_extend_i32_u(bY)){aP=aP<<1
goto b6
}
ha=Fn22857(m)
a=m.M
hb=m.ExcPending
if hb!=0{goto a
}
if ha!=0{bt=aa
goto i
}
dM=Fn22861(m,aa,aP)
a=m.M
hc=m.ExcPending
if hc!=0{goto a
}
if dM==0{bt=aa
goto i
}
bZ=dM
dN=base.I32_wrap_i64(aP)
goto bT
b4:dL=ab
goto b5
br:dO=80
dP=0
if l!=0{goto b7
}
dQ=dP
b8:b1=dQ
aW=g+dO
b2=dP
b9:dR=r+32+b2*12
b3= *_i32(a,uint32(dR)+4)
if b3<=0{ba=b1
bb=aW
goto z
}
dS=56
h=aW+104
v=b1
b4=b3*dS-dS
b5=b3
b6=aW
ca:e=h-104
hg= *_i32(a,uint32(dR)+8)
aq=hg+b4
if v!=0{goto cb
}
Fn24100(m,l0,t,ap,264,aq,e)
a=m.M
hj=m.ExcPending
if hj!=0{goto a
}
hk= *_i32(a,uint32(e))
cc= *_i32(a,uint32(hk)+32)
if cc<=0{goto n
}
dY=0
hl= *_i32(a,uint32(c))
if hl!=0{goto cc
}
hm=Fn22857(m)
a=m.M
hn=m.ExcPending
if hn!=0{goto a
}
if hm==0{goto cd
}
ce: *_i32(a,uint32(c))=7
ba=dY
bb=h
z:eN=b2+1
iF= *_i32(a,uint32(r)+28)
if eN<iF{b1=ba
aW=bb
b2=eN
goto b9
}
goto bs
b7:dQ=l+dO
goto b8
cf:ba=cs
bb=eL-104
goto z
n:if v!=0{goto cg
}
cs=0
ch:eL=h+104
iE= *_i32(a,uint32(c))
if iE==0{goto ci
}
cj:goto cf
c:a9= *_i32(a,uint32(v)+32)
if a9==0{goto n
}
*_i32(a,uint32(h-72))=a9
iD= *_i32(a,uint32(a9))
*_i32(a,uint32(a9))=iD+1
goto n
W:hp= *_i32(a,uint32(v)+52)
hq= *_i32(a,uint32(v)+12)
hr= *_i32(a,uint32(hq)+8)
if hr<hp{goto ck
}
Fn24100(m,l0,t,ap,264,aq,e)
a=m.M
iC=m.ExcPending
if iC!=0{goto a
}
goto c
cb:aX= *_i32(a,uint32(L)+4)
aY= *_i32(a,uint32(v)+76)
if aX<aY{goto cl
}
aZ=aY
cm:if 0<aZ{goto cn
}
if aY==aX{goto W
}
X:dX=104
base.MemoryCopy(m,e,v,dX)
base.MemoryFill(m,v,int32(0),dX)
goto c
cl:aZ=aX
goto cm
cn:hh= *_i32(a,uint32(L))
hi= *_i32(a,uint32(v)+72)
b7=0
if aZ==b7{cb=b7
goto Y
}
b8=hh
b9=hi
dT=aZ
co:dU=int32(*_u8(a,uint32(b8)))
dV=int32(*_u8(a,uint32(b9)))
if dU==dV{goto cp
}
cb=dU-dV
Y:if aY!=aX{goto X
}
if cb!=0{goto X
}
goto W
cp:ca=1
dW=dT-ca
if dW!=0{b8=b8+ca
b9=b9+ca
dT=dW
goto co
}
cb=b7
goto Y
cc:ba=dY
bb=h
goto z
cq:dZ=base.I32_wrap_i64(gu)
if dZ!=0{goto cr
}
cs: *_i32(a,uint32(ar))=1
*_i32(a,uint32(ar)+4)=cc
*_i32(a,uint32(h-72))=ar
goto n
cd:gu=base.I64_extend_i32_u(cc+1)<<2+8
ar=Fn22859(m,gu)
a=m.M
ho=m.ExcPending
if ho!=0{goto a
}
if ar!=0{goto cq
}
goto ce
cr:base.MemoryFill(m,ar,int32(0),dZ)
goto cs
ck:d0= *_i32(a,uint32(bU))
if d0!=0{f=d0
goto Z
}
hs= *_i32(a,uint32(l0))
nJ= *_i64(a,uint32(hs)+8)
*_i64(a,uint32(b))=nJ
as=Fn22877(m,9426499,b)
a=m.M
ht=m.ExcPending
if ht!=0{goto a
}
hu= *_i32(a,uint32(l0)+44)
if hu==0{goto ct
}
if as==0{goto aa
}
cu:hy= *(*int32)(unsafe.Add(a,_consts[22]))
if hy!=0{goto cv
}
cw:hG= *(*int32)(unsafe.Add(a,_consts[23]))
m.T0[hG].(func(*base.Module,int32))(m,as)
a=m.M
hH=m.ExcPending
if hH!=0{goto a
}
aa:d4= *_i32(a,uint32(bU))
if d4!=0{f=d4
goto Z
}
d5=0
d6=96
base.MemoryFill(m,h-d6,d5,d6)
*_i32(a,uint32(h-100))=1
*_i32(a,uint32(e))=aq
au=b6+4
av=d5
o:ef=h-92
ch= *_i32(a,uint32(ef))
if ch==0{goto c
}
eg=h-56
a2= *_i32(a,uint32(ch)+8)
*_i32(a,uint32(eg))=a2
ic= *_i32(a,uint32(ch))
u=a2+ic
a3=int32(*_u8(a,uint32(u)))
if 0<=base.I32_extend8_s(a3){ax=a3
a6=1
goto A
}
eh=int32(*_i8(a,uint32(u)+1))
ei=eh&255
if 0<=eh{goto cx
}
ej=int32(*_i8(a,uint32(u)+2))
if 0<=ej{goto cy
}
B=b+32
ci=int32(*_i8(a,uint32(u)))
if 0<=ci{goto cz
}
ek=255
el=ci&ek
em=int32(*_i8(a,uint32(u)+1))
cj=em&ek
if 0<=em{goto cA
}
en=int32(*_i8(a,uint32(u)+2))
aw=(en&127|el<<14)&2080895
if 0<=en{goto cB
}
eo=int32(*_i8(a,uint32(u)+3))
a4=(cj<<14|eo&127)&2080895
if 0<=eo{goto cC
}
ep=int32(*_u8(a,uint32(u)+4))
ck=ep|aw<<14
eq=base.I32_extend8_s(ep)
if 0<=eq{goto cD
}
er=int32(*_i8(a,uint32(u)+5))
cl=er&255|a4<<14
a5=a4|aw<<7
if 0<=er{goto cE
}
es=int32(*_i8(a,uint32(u)+6))
et=es&255|ck<<14
if 0<=es{goto cF
}
ev=int32(*_i8(a,uint32(u)+7))
ew=ev&255|cl<<14
ex=et&2080895
if 0<=ev{goto cG
}
id=int32(*_u8(a,uint32(u)+8))
ey=15
*_i64(a,uint32(B))=base.I64_extend_i32_u(ew<<8&532709120|(id|ex<<(uint(ey)%32)))|base.I64_extend_i32_u(int32(uint32(eq)>>3)&ey|a5<<4)<<32
C=9
d:ie= *_i32(a,uint32(b)+32)
ax=ie&2147483647
a6=C
A: *_i32(a,uint32(eg))=a2+a6
if a2<ax{goto cH
}
*_i64(a,uint32(h-80))=base.I64_extend_i32_u(ax)
Fn24104(m,l0,e,0)
a=m.M
ig=m.ExcPending
if ig!=0{goto a
}
ih=m.G0
a7=ih-16
m.G0=a7
ii= *_i32(a,uint32(l0)+44)
if ii==0{goto cI
}
cJ:m.G0=a7+16
if av==0{goto c
}
it= *_i32(a,uint32(au))
iu= *_i32(a,uint32(e))
iv= *_i32(a,uint32(iu))
eK= *_i32(a,uint32(h+-64))
iw= *_i32(a,uint32(h-96))
if eK==iw{goto cK
}
cL:iA=Fn24105(m,l0,it&2,iv,eK)
a=m.M
iB=m.ExcPending
if iB!=0{goto a
}
*_i32(a,uint32(h-36))=iA
goto c
Z:gv=int64(*_i32(a,uint32(aq)))
hI=Fn23021(m,f,0)
a=m.M
hJ=m.ExcPending
if hJ!=0{goto a
}
if hI!=0{goto ab
}
a0= *_i32(a,uint32(f)+100)
hK=int32(*_u8(a,uint32(a0)+17))
if hK&144!=0{goto cM
}
hM=4
*_u16(a,uint32(a0)+16)=uint16(hM)
*_i64(a,uint32(a0))=gv
ab:hN=Fn23021(m,f,1)
a=m.M
hO=m.ExcPending
if hO!=0{goto a
}
if t==0{goto B
}
if hN!=0{goto B
}
d7= *_i32(a,uint32(f)+100)
d8=0
a1=Fn22917(m,d7+40,t,base.I64_extend_i32_s(ap-1),d8,d8)
a=m.M
hP=m.ExcPending
if hP!=0{goto a
}
cd= *_i32(a,uint32(f))
hQ=int32(*_u8(a,uint32(cd)+84))
*_u8(a,uint32(d7)+58)=uint8(hQ)
if a1==0{goto B
}
*_i32(a,uint32(cd)+64)=a1
Fn22921(m,cd,a1)
a=m.M
hR=m.ExcPending
if hR!=0{goto a
}
hS= *_i32(a,uint32(f))
hT=Fn22912(m,hS,a1)
a=m.M
hU=m.ExcPending
if hU!=0{goto a
}
B:hV=Fn22901(m,f)
a=m.M
hW=m.ExcPending
if hW!=0{goto a
}
if hV!=100{goto cN
}
gw=Fn22902(m,f,0)
a=m.M
hX=m.ExcPending
if hX!=0{goto a
}
at=base.I32_wrap_i64(gw)&1
ce=base.I32_wrap_i64(int64(uint64(gw)>>1))
cO:cf= *_i32(a,uint32(f))
nK= *_i64(a,uint32(f)+136)
if 0<nK{goto cP
}
cQ:d9=Fn22911(m,f)
a=m.M
hZ=m.ExcPending
if hZ!=0{goto a
}
cg=0
*_i32(a,uint32(f)+36)=cg
h0=1
*_u8(a,uint32(f)+151)=uint8(h0)
gx=0
*_i64(a,uint32(f)+40)=gx
h1=65282
*_u16(a,uint32(f)+148)=uint16(h1)
*_i64(a,uint32(f)+28)= -4294967295
*_i64(a,uint32(f)+64)=gx
*_i32(a,uint32(f)+48)=cg
if d9==cg{goto cR
}
cS:h3=Fn22912(m,cf,d9)
a=m.M
h4=m.ExcPending
if h4!=0{goto a
}
ea=h3
cT: *_i32(a,uint32(c))=ea
h5=Fn23021(m,f,1)
a=m.M
h6=m.ExcPending
if h6!=0{goto a
}
h7= *_i32(a,uint32(c))
if h7!=0{goto c
}
eb=96
ec=h-eb
ed=0
base.MemoryFill(m,ec,ed,eb)
ac=h-100
*_i32(a,uint32(ac))=1
*_i32(a,uint32(e))=aq
if ce<ed{au=ac
av=at
goto o
}
*_i32(a,uint32(ec))=ce-1
Fn24085(m,l0,e)
a=m.M
h8=m.ExcPending
if h8!=0{goto a
}
h9=int32(*_u8(a,uint32(ac)))
if h9&2!=0{goto cU
}
ee=h-68
ia= *_i32(a,uint32(l0))
ib= *_i32(a,uint32(ia)+68)
if ib==1{goto cV
}
*_i32(a,uint32(ee))=15708
au=ac
av=at
goto o
ct:if as==0{*_i32(a,uint32(c))=7
goto aa
}
hv= *_i32(a,uint32(l0))
hw= *_i32(a,uint32(hv))
d1=0
d2=Fn22900(m,hw,as,-1,133,d1,bU,d1)
a=m.M
hx=m.ExcPending
if hx!=0{goto a
}
if d2==1{goto cW
}
d3=d2
cX: *_i32(a,uint32(l0)+44)=d3
goto cu
cW:d3=11
goto cX
cv:hz= *(*int32)(unsafe.Add(a,_consts[24]))
hA=m.T0[hz].(func(*base.Module,int32)int32)(m,as)
a=m.M
hB=m.ExcPending
if hB!=0{goto a
}
hC=28166848
hD= *(*int32)(unsafe.Add(a,_consts[25]))
*(*int32)(unsafe.Add(a,_consts[25]))=hD-hA
hE=28166884
hF= *(*int32)(unsafe.Add(a,_consts[26]))
*(*int32)(unsafe.Add(a,_consts[26]))=hF-1
goto cw
cM:Fn22916(m,a0,gv)
a=m.M
hL=m.ExcPending
if hL!=0{goto a
}
goto ab
cN:at=0
ce= -1
goto cO
cP:Fn22910(m,cf,f)
a=m.M
hY=m.ExcPending
if hY!=0{goto a
}
goto cQ
cR:h2=int32(*_u8(a,uint32(cf)+87))
if h2==0{ea=0
goto cT
}
goto cS
cU: *_i32(a,uint32(h-68))=15706
au=ac
av=at
goto o
cV: *_i32(a,uint32(ee))=15707
au=ac
av=at
goto o
cx:ax=a3<<7&16256|ei
a6=2
goto A
cy:ax=ei<<7&16256|a3<<14&2080768|ej
a6=3
goto A
cz: *_i64(a,uint32(B))=base.I64_extend_i32_u(ci)&255
C=1
goto d
cA: *_i64(a,uint32(B))=base.I64_extend_i32_u(el<<7&16256|cj)
C=2
goto d
cB: *_i64(a,uint32(B))=base.I64_extend_i32_u(aw|cj<<7&16256)
C=3
goto d
cC: *_i64(a,uint32(B))=base.I64_extend_i32_u(a4|aw<<7)
C=4
goto d
cD: *_i64(a,uint32(B))=base.I64_extend_i32_u(ck|a4<<7)|base.I64_extend_i32_u(int32(uint32(aw)>>18))<<32
C=5
goto d
cE: *_i64(a,uint32(B))=base.I64_extend_i32_u(cl|ck<<7&266354560)|base.I64_extend_i32_u(int32(uint32(a5)>>18))<<32
C=6
goto d
cF:eu=7
*_i64(a,uint32(B))=base.I64_extend_i32_u(et&-266354561|cl<<(uint(eu)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(a5)>>11))<<32
C=eu
goto d
cG: *_i64(a,uint32(B))=base.I64_extend_i32_u(ew&-266354561|ex<<7)|base.I64_extend_i32_u(int32(uint32(a5)>>4))<<32
C=8
goto d
cH: *_i32(a,uint32(c))=267
goto c
cI:D= *_i32(a,uint32(e)+24)
ij= *_i32(a,uint32(l0))
ik= *_i32(a,uint32(ij)+68)
if ik==1{goto cY
}
io= *_i32(a,uint32(e)+12)
ip= *_i32(a,uint32(io))
a8=ip+D
eE=int32(*_i8(a,uint32(a8)))
co=eE&255
if 0<=eE{goto cZ
}
eF=int32(*_i8(a,uint32(a8)+1))
eG=eF&255
if 0<=eF{goto c0
}
eH=int32(*_i8(a,uint32(a8)+2))
if 0<=eH{goto c1
}
iq=Fn24086(m,a8,a7+8)
a=m.M
ir= *_i32(a,uint32(a7)+8)
cp=iq
cq=ir&2147483647
ac:cr=cq
eI=cp+D
c2:eJ=1
*_i32(a,uint32(e)+96)=int32(uint32(cr)>>(uint(eJ)%32))
is=cr&eJ
*_u8(a,uint32(e)+100)=uint8(is)
ay=eI
p: *_i64(a,uint32(e)+24)=base.I64_extend_i32_s(ay)
goto cJ
cY:il=0
*_u8(a,uint32(e)+100)=uint8(il)
*_i32(a,uint32(e)+96)=1
ez= *_i32(a,uint32(e)+52)
eA= *_i32(a,uint32(e)+12)
eB= *_i32(a,uint32(eA)+8)
if ez<eB{goto c3
}
cm=eB
c4:if cm<=D{goto c5
}
eC= *_i32(a,uint32(eA))
im=int32(*_u8(a,uint32(eC+D)))
if im!=0{goto c6
}
eD=1
*_u8(a,uint32(e)+100)=uint8(eD)
cn=D+eD
if cm<=cn{goto ad
}
in=int32(*_u8(a,uint32(cn+eC)))
if in!=0{goto ad
}
*_i32(a,uint32(e)+96)=1
ay=D+2
goto p
c3:cm=ez
goto c4
c5:ay=D
goto p
c6:ay=D
goto p
ad: *_i32(a,uint32(e)+96)=0
ay=cn
goto p
cZ:cr=co
eI=D+1
goto c2
c0:cp=2
cq=co<<7&16256|eG
goto ac
c1:cp=3
cq=eG<<7&16256|co<<14&2080768|eH
goto ac
cK:ix= *_i32(a,uint32(h-52))
iy= *_i32(a,uint32(ef))
iz= *_i32(a,uint32(iy)+8)
if ix<iz{goto c
}
goto cL
cg:cs=v+104
goto ch
ci:eM=1
if eM<b5{h=eL
v=cs
b4=b4-56
b5=b5-eM
b6=b6+104
goto ca
}
goto cj
T: *_i32(a,uint32(iJ)+44)=7
goto m
bt:iI= *_i32(a,uint32(l)+152)
eQ=iI
eR=0
goto bx
bu:eP=ct
goto bv
by:base.MemoryCopy(m,eQ+eR,iH,ad)
goto bz
c7:je= *_i32(a,uint32(c))
if je!=0{aA=i
goto ae
}
if i!=0{goto c8
}
dp=16
c9:jf=Fn22857(m)
a=m.M
jg=m.ExcPending
if jg!=0{goto a
}
if jf==0{goto da
}
db: *_i32(a,uint32(c))=7
aA=i
ae:bf= *_i32(a,uint32(g)+28)
jj= *_i32(a,uint32(g)+24)
Fn24060(m,jj)
a=m.M
jk=m.ExcPending
if jk!=0{goto a
}
Fn24061(m,g)
a=m.M
jl=m.ExcPending
if jl!=0{goto a
}
e9= *_i32(a,uint32(bf)+52)
if e9==0{aB=aA
goto C
}
*_i32(a,uint32(bf)+52)=0
jm=Fn23062(m,e9)
a=m.M
jn=m.ExcPending
if jn!=0{goto a
}
jo= *_i32(a,uint32(bf)+44)
if jo!=0{aB=aA
goto C
}
*_i32(a,uint32(bf)+44)=jm
aB=aA
C:jp= *_i32(a,uint32(c))
if jp==0{i=aB
x=t
L=az
s=b0
goto bf
}
goto bO
bA:eS=0
Q=g+92
eT=eS
ae=eS
dc:cv=Q+60
eU=Q- -64
eV= *_i32(a,uint32(eU))
if eV<=l2{goto af
}
eW= *_i32(a,uint32(cv))
cw=0
if k==cw{cA=cw
goto ag
}
cx=eW
cy=Y
eX=k
dd:eY=int32(*_u8(a,uint32(cx)))
eZ=int32(*_u8(a,uint32(cy)))
if eY==eZ{goto de
}
cA=eY-eZ
ag:if cA!=0{goto af
}
if eV==k{goto ah
}
iT=int32(*_u8(a,uint32(eW+k)))
if iT==0{goto ah
}
af:cB= *_i32(a,uint32(Q))
if cB!=0{goto df
}
dg: *_i32(a,uint32(Q))=0
ah:i4= *_i32(a,uint32(Q))
if i4==0{az=ae
goto ai
}
if ae!=0{goto dh
}
di:az=cv
ai:e6=eT+1
i7= *_i32(a,uint32(g)+52)
if e6<i7{Q=Q+104
eT=e6
ae=az
goto dc
}
if az!=0{goto c7
}
goto bB
de:cz=1
e0=eX-cz
if e0!=0{cx=cx+cz
cy=cy+cz
eX=e0
goto dd
}
cA=cw
goto ag
df:iU= *(*int32)(unsafe.Add(a,_consts[22]))
if iU!=0{goto dj
}
dk:i2= *(*int32)(unsafe.Add(a,_consts[23]))
m.T0[i2].(func(*base.Module,int32))(m,cB)
a=m.M
i3=m.ExcPending
if i3!=0{goto a
}
goto dg
dj:iV= *(*int32)(unsafe.Add(a,_consts[24]))
iW=m.T0[iV].(func(*base.Module,int32)int32)(m,cB)
a=m.M
iX=m.ExcPending
if iX!=0{goto a
}
iY=28166848
iZ= *(*int32)(unsafe.Add(a,_consts[25]))
*(*int32)(unsafe.Add(a,_consts[25]))=iZ-iW
i0=28166884
i1= *(*int32)(unsafe.Add(a,_consts[26]))
*(*int32)(unsafe.Add(a,_consts[26]))=i1-1
goto dk
dh:cC= *_i32(a,uint32(ae)+4)
cD= *_i32(a,uint32(eU))
if cC<cD{goto dl
}
bc=cD
dm:if 0<bc{goto dn
}
do:e5=cC-cD
dp:if e5<=0{az=ae
goto ai
}
goto di
dl:bc=cC
goto dm
dn:i5= *_i32(a,uint32(ae))
i6= *_i32(a,uint32(cv))
cE=0
if bc==cE{bd=cE
goto aj
}
cF=i5
cG=i6
e1=bc
dq:e2=int32(*_u8(a,uint32(cF)))
e3=int32(*_u8(a,uint32(cG)))
if e2==e3{goto dr
}
bd=e2-e3
aj:if bd!=0{e5=bd
goto dp
}
goto do
dr:cH=1
e4=e1-cH
if e4!=0{cF=cF+cH
cG=cG+cH
e1=e4
goto dq
}
bd=cE
goto aj
ak: *_i64(a,uint32(bg)+32)=dq+1
*_i32(a,uint32(bg+base.I32_wrap_i64(dq)<<2+56))=g
aB=bg
goto C
ds:nM= *_i64(a,uint32(af)+32)
dq=nM
bg=af
goto ak
c8:do= *_i64(a,uint32(i)+32)
nL= *_i64(a,uint32(i)+40)
if do!=nL{dq=do
bg=i
goto ak
}
dp=do<<1
goto c9
dt:if i!=0{goto al
}
e8=base.I32_wrap_i64(gy)
if e8==0{goto al
}
base.MemoryFill(m,af,int32(0),e8)
al: *_i64(a,uint32(af)+40)=dp
ji= *_i32(a,uint32(c))
if ji==0{goto ds
}
aA=af
goto ae
da:gy=dp*80+136
af=Fn22861(m,i,gy)
a=m.M
jh=m.ExcPending
if jh!=0{goto a
}
if af!=0{goto dt
}
goto db
aO:E=Fn24015(m,l0)
a=m.M
jq=m.ExcPending
if jq!=0{goto a
}
jr=aC+48
*_u8(a,uint32(j))=uint8(jr)
if E==0{P=l0
J=l5
z=b
A=c
K=j
goto f
}
Fn24107(m,l0,E,l3|16,l4,j,k,-1,0,b+12)
a=m.M
js=m.ExcPending
if js!=0{goto a
}
fa= *_i32(a,uint32(E))
fb=1
*_i32(a,uint32(E))=fa-fb
if fb<fa{P=l0
J=l5
z=b
A=c
K=j
goto f
}
fc= *_i32(a,uint32(E)+28)
if 0<fc{goto du
}
dv:jE= *(*int32)(unsafe.Add(a,_consts[22]))
if jE!=0{goto dw
}
dx:jM= *(*int32)(unsafe.Add(a,_consts[23]))
m.T0[jM].(func(*base.Module,int32))(m,E)
a=m.M
jN=m.ExcPending
if jN!=0{goto a
}
P=l0
J=l5
z=b
A=c
K=j
goto f
du:fd=0
cI=E+40
fe=fc
dy:cJ= *_i32(a,uint32(cI))
if cJ!=0{goto dz
}
cK=fe
dA:ff=fd+1
if ff<cK{fd=ff
cI=cI+12
fe=cK
goto dy
}
goto dv
dz:jt= *(*int32)(unsafe.Add(a,_consts[22]))
if jt!=0{goto dB
}
dC:jB= *(*int32)(unsafe.Add(a,_consts[23]))
m.T0[jB].(func(*base.Module,int32))(m,cJ)
a=m.M
jC=m.ExcPending
if jC!=0{goto a
}
jD= *_i32(a,uint32(E)+28)
cK=jD
goto dA
dB:ju= *(*int32)(unsafe.Add(a,_consts[24]))
jv=m.T0[ju].(func(*base.Module,int32)int32)(m,cJ)
a=m.M
jw=m.ExcPending
if jw!=0{goto a
}
jx=28166848
jy= *(*int32)(unsafe.Add(a,_consts[25]))
*(*int32)(unsafe.Add(a,_consts[25]))=jy-jv
jz=28166884
jA= *(*int32)(unsafe.Add(a,_consts[26]))
*(*int32)(unsafe.Add(a,_consts[26]))=jA-1
goto dC
dw:jF= *(*int32)(unsafe.Add(a,_consts[24]))
jG=m.T0[jF].(func(*base.Module,int32)int32)(m,E)
a=m.M
jH=m.ExcPending
if jH!=0{goto a
}
jI=28166848
jJ= *(*int32)(unsafe.Add(a,_consts[25]))
*(*int32)(unsafe.Add(a,_consts[25]))=jJ-jG
jK=28166884
jL= *(*int32)(unsafe.Add(a,_consts[26]))
*(*int32)(unsafe.Add(a,_consts[26]))=jL-1
goto dx
dD:base.MemoryFill(m,cL,int32(0),int32(136))
cM=cL
goto O
aP:cL=Fn22859(m,136)
a=m.M
jT=m.ExcPending
if jT!=0{goto a
}
if cL!=0{goto dD
}
goto aQ
aR:jW= *_i32(a,uint32(b)+56)
fh=15709
aE=jW*12
fi=15710
goto aS
aT:aF=0
goto k
dE:if aE==0{aF=bj
goto k
}
base.MemoryFill(m,bj,int32(0),aE)
aF=bj
goto k
aU:bj=Fn22859(m,base.I64_extend_i32_u(aE))
a=m.M
j0=m.ExcPending
if j0!=0{goto a
}
if bj!=0{goto dE
}
goto aV
aW:aF=0
goto k
aX:j3= *_i32(a,uint32(b)+16)
bs=j3
goto v
aY:j4=48
*_u8(a,uint32(j))=uint8(j4)
Fn24113(m,l0,l4,j,k,0,15713,b+32)
a=m.M
j5=m.ExcPending
if j5!=0{goto a
}
goto aZ
a0:j9= *_i32(a,uint32(b)+48)
ah=0
cN=j9
dF:ka= *_i32(a,uint32(c))
if ka==0{goto dG
}
bk=cN
dH:if bk<=0{goto dI
}
cO=ah*12
fj=ah
dJ:kf= *_i32(a,uint32(b)+52)
cP=kf+cO
cQ= *_i32(a,uint32(cP))
if cQ!=0{goto dK
}
dL: *_i32(a,uint32(cP)+8)=0
*_i64(a,uint32(cP))=0
fk=fj+1
fl= *_i32(a,uint32(b)+48)
fm=fl+ah
if fk<fm{cO=cO+12
fj=fk
goto dJ
}
cR=fm
fn=fl
dM:kq= *_i32(a,uint32(b)+56)
if cR<kq{ah=cR
cN=fn
goto dF
}
goto a1
dG:kb= *_i32(a,uint32(b)+52)
kc= *_i32(a,uint32(b)+32)
m.T0[kc].(func(*base.Module,int32,int32,int32,int32))(m,l0,b+60,cN,kb+ah*12)
a=m.M
kd=m.ExcPending
if kd!=0{goto a
}
ke= *_i32(a,uint32(b)+48)
bk=ke
goto dH
dI:cR=ah+bk
fn=bk
goto dM
dK:kg= *(*int32)(unsafe.Add(a,_consts[22]))
if kg!=0{goto dN
}
dO:ko= *(*int32)(unsafe.Add(a,_consts[23]))
m.T0[ko].(func(*base.Module,int32))(m,cQ)
a=m.M
kp=m.ExcPending
if kp!=0{goto a
}
goto dL
dN:kh= *(*int32)(unsafe.Add(a,_consts[24]))
ki=m.T0[kh].(func(*base.Module,int32)int32)(m,cQ)
a=m.M
kj=m.ExcPending
if kj!=0{goto a
}
kk=28166848
kl= *(*int32)(unsafe.Add(a,_consts[25]))
*(*int32)(unsafe.Add(a,_consts[25]))=kl-ki
km=28166884
kn= *(*int32)(unsafe.Add(a,_consts[26]))
*(*int32)(unsafe.Add(a,_consts[26]))=kn-1
goto dO
dP:fp=base.I32_wrap_i64(gz)
if fp!=0{goto dQ
}
dR:fq=o+12
*_i32(a,uint32(o))=fq
aG= *_i32(a,uint32(b)+64)
*_i32(a,uint32(o)+8)=aG
*_i32(a,uint32(o)+4)=aG
if aG==0{goto am
}
if aG==0{goto am
}
kv= *_i32(a,uint32(b)+60)
base.MemoryCopy(m,fq,kv,aG)
am:kw= *_i32(a,uint32(c))
if kw!=0{br=o
goto an
}
kx=Fn22857(m)
a=m.M
ky=m.ExcPending
if ky!=0{goto a
}
if kx!=0{goto D
}
kz= *(*int32)(unsafe.Add(a,_consts[22]))
if kz!=0{goto dS
}
kN= *(*int32)(unsafe.Add(a,_consts[47]))
fs=m.T0[kN].(func(*base.Module,int32)int32)(m,296)
a=m.M
kO=m.ExcPending
if kO!=0{goto a
}
if fs!=0{d=fs
goto E
}
D: *_i32(a,uint32(c))=7
br=o
an:lc= *(*int32)(unsafe.Add(a,_consts[22]))
if lc!=0{goto dT
}
dU:lk= *(*int32)(unsafe.Add(a,_consts[23]))
m.T0[lk].(func(*base.Module,int32))(m,br)
a=m.M
ll=m.ExcPending
if ll!=0{goto a
}
goto l
a2:gz=base.I64_extend_i32_s(fo)+20
o=Fn22859(m,gz)
a=m.M
ku=m.ExcPending
if ku!=0{goto a
}
if o!=0{goto dP
}
goto a3
dQ:base.MemoryFill(m,o,int32(0),fp)
goto dR
E:ft=0
base.MemoryFill(m,d,ft,int32(296))
*_i32(a,uint32(d)+52)=2
*_i32(a,uint32(d)+72)=d+288
*_i32(a,uint32(d)+188)=1
*_i32(a,uint32(d)+48)=15705
*_i32(a,uint32(d)+28)=l0
kP= *_i32(a,uint32(o)+8)
if ft<kP{goto dV
}
k8=1
*_u8(a,uint32(d)+16)=uint8(k8)
bq=o
ao:k9=int32(*_u8(a,uint32(d)+188))
if k9&2!=0{goto dW
}
la= *_i32(a,uint32(l0))
lb= *_i32(a,uint32(la)+68)
if lb==1{goto dX
}
*_i32(a,uint32(d)+220)=15708
ap: *_i32(a,uint32(b)+12)=d
if bq==0{goto l
}
br=bq
goto an
dS:kA= *(*int32)(unsafe.Add(a,_consts[48]))
fr=m.T0[kA].(func(*base.Module,int32)int32)(m,296)
a=m.M
kB=m.ExcPending
if kB!=0{goto a
}
kC= *(*int32)(unsafe.Add(a,_consts[49]))
if uint32(kC)<=295{goto dY
}
dZ:gA= *(*int64)(unsafe.Add(a,_consts[50]))
if gA<=0{goto F
}
gB=base.I64_extend_i32_s(fr)
gC=int64(*(*uint32)(unsafe.Add(a,_consts[25])))
if gA-gB<=gC{goto d0
}
*(*int32)(unsafe.Add(a,_consts[51]))=0
F:kD= *(*int32)(unsafe.Add(a,_consts[47]))
bl=m.T0[kD].(func(*base.Module,int32)int32)(m,fr)
a=m.M
kE=m.ExcPending
if kE!=0{goto a
}
if bl==0{goto D
}
kF= *(*int32)(unsafe.Add(a,_consts[24]))
kG=m.T0[kF].(func(*base.Module,int32)int32)(m,bl)
a=m.M
kH=m.ExcPending
if kH!=0{goto a
}
kI= *(*int32)(unsafe.Add(a,_consts[25]))
cS=kG+kI
*(*int32)(unsafe.Add(a,_consts[25]))=cS
kJ= *(*int32)(unsafe.Add(a,_consts[52]))
if uint32(kJ)<uint32(cS){goto d1
}
d2:kK=28166884
kL= *(*int32)(unsafe.Add(a,_consts[26]))
cT=kL+1
*(*int32)(unsafe.Add(a,_consts[26]))=cT
kM= *(*int32)(unsafe.Add(a,_consts[53]))
if uint32(cT)<=uint32(kM){d=bl
goto E
}
*(*int32)(unsafe.Add(a,_consts[53]))=cT
d=bl
goto E
dY: *(*int32)(unsafe.Add(a,_consts[49]))=296
goto dZ
d0: *(*int32)(unsafe.Add(a,_consts[51]))=1
gD= *(*int64)(unsafe.Add(a,_consts[54]))
if gD==0{goto F
}
if gC<gD-gB{goto F
}
goto D
d1: *(*int32)(unsafe.Add(a,_consts[52]))=cS
goto d2
dV:p=d+184
*_i32(a,uint32(d)+196)=o
F= *_i32(a,uint32(o))
G=d+272
cU=int32(*_i8(a,uint32(F)))
if 0<=cU{goto d3
}
fu=255
fv=cU&fu
fw=int32(*_i8(a,uint32(F)+1))
cV=fw&fu
if 0<=fw{goto d4
}
fx=int32(*_i8(a,uint32(F)+2))
aH=(fx&127|fv<<14)&2080895
if 0<=fx{goto d5
}
fy=int32(*_i8(a,uint32(F)+3))
bm=(cV<<14|fy&127)&2080895
if 0<=fy{goto d6
}
fz=int32(*_u8(a,uint32(F)+4))
cW=fz|aH<<14
fA=base.I32_extend8_s(fz)
if 0<=fA{goto d7
}
fB=int32(*_i8(a,uint32(F)+5))
cX=fB&255|bm<<14
bn=bm|aH<<7
if 0<=fB{goto d8
}
fC=int32(*_i8(a,uint32(F)+6))
fD=fC&255|cW<<14
if 0<=fC{goto d9
}
fF=int32(*_i8(a,uint32(F)+7))
fG=fF&255|cX<<14
fH=fD&2080895
if 0<=fF{goto ea
}
kQ=int32(*_u8(a,uint32(F)+8))
fI=15
*_i64(a,uint32(G))=base.I64_extend_i32_u(fG<<8&532709120|(kQ|fH<<(uint(fI)%32)))|base.I64_extend_i32_u(int32(uint32(fA)>>3)&fI|bn<<4)<<32
H=9
e: *_i64(a,uint32(d)+208)=base.I64_extend_i32_u(H)
kR= *_i32(a,uint32(o)+4)
*_i32(a,uint32(d)+236)=kR
kS= *_i32(a,uint32(d)+72)
kT=1
*_u16(a,uint32(kS)+4)=uint16(kT)
if l3&2!=0{goto eb
}
kW=m.G0
bo=kW-16
m.G0=bo
kX= *_i32(a,uint32(l0)+44)
if kX==0{goto ec
}
ed:m.G0=bo+16
bq=0
goto ao
d3: *_i64(a,uint32(G))=base.I64_extend_i32_u(cU)&255
H=1
goto e
d4: *_i64(a,uint32(G))=base.I64_extend_i32_u(fv<<7&16256|cV)
H=2
goto e
d5: *_i64(a,uint32(G))=base.I64_extend_i32_u(aH|cV<<7&16256)
H=3
goto e
d6: *_i64(a,uint32(G))=base.I64_extend_i32_u(bm|aH<<7)
H=4
goto e
d7: *_i64(a,uint32(G))=base.I64_extend_i32_u(cW|bm<<7)|base.I64_extend_i32_u(int32(uint32(aH)>>18))<<32
H=5
goto e
d8: *_i64(a,uint32(G))=base.I64_extend_i32_u(cX|cW<<7&266354560)|base.I64_extend_i32_u(int32(uint32(bn)>>18))<<32
H=6
goto e
d9:fE=7
*_i64(a,uint32(G))=base.I64_extend_i32_u(fD&-266354561|cX<<(uint(fE)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(bn)>>11))<<32
H=fE
goto e
ea: *_i64(a,uint32(G))=base.I64_extend_i32_u(fG&-266354561|fH<<7)|base.I64_extend_i32_u(int32(uint32(bn)>>4))<<32
H=8
goto e
eb: *_i32(a,uint32(d)+56)=1
kU= *_i32(a,uint32(d)+188)
*_i32(a,uint32(d)+188)=kU|2
Fn24095(m,l0,p)
a=m.M
kV=m.ExcPending
if kV!=0{goto a
}
bq=0
goto ao
ec:I= *_i32(a,uint32(p)+24)
kY= *_i32(a,uint32(l0))
kZ= *_i32(a,uint32(kY)+68)
if kZ==1{goto ee
}
k3= *_i32(a,uint32(p)+12)
k4= *_i32(a,uint32(k3))
bp=k4+I
fO=int32(*_i8(a,uint32(bp)))
c0=fO&255
if 0<=fO{goto ef
}
fP=int32(*_i8(a,uint32(bp)+1))
fQ=fP&255
if 0<=fP{goto eg
}
fR=int32(*_i8(a,uint32(bp)+2))
if 0<=fR{goto eh
}
k5=Fn24086(m,bp,bo+8)
a=m.M
k6= *_i32(a,uint32(bo)+8)
c1=k5
c2=k6&2147483647
aq:c3=c2
fS=c1+I
ei:fT=1
*_i32(a,uint32(p)+96)=int32(uint32(c3)>>(uint(fT)%32))
k7=c3&fT
*_u8(a,uint32(p)+100)=uint8(k7)
aI=fS
q: *_i64(a,uint32(p)+24)=base.I64_extend_i32_s(aI)
goto ed
ee:k0=0
*_u8(a,uint32(p)+100)=uint8(k0)
*_i32(a,uint32(p)+96)=1
fJ= *_i32(a,uint32(p)+52)
fK= *_i32(a,uint32(p)+12)
fL= *_i32(a,uint32(fK)+8)
if fJ<fL{goto ej
}
cY=fL
ek:if cY<=I{goto el
}
fM= *_i32(a,uint32(fK))
k1=int32(*_u8(a,uint32(fM+I)))
if k1!=0{goto em
}
fN=1
*_u8(a,uint32(p)+100)=uint8(fN)
cZ=I+fN
if cY<=cZ{goto ar
}
k2=int32(*_u8(a,uint32(cZ+fM)))
if k2!=0{goto ar
}
*_i32(a,uint32(p)+96)=1
aI=I+2
goto q
ej:cY=fJ
goto ek
el:aI=I
goto q
em:aI=I
goto q
ar: *_i32(a,uint32(p)+96)=0
aI=cZ
goto q
ef:c3=c0
fS=I+1
goto ei
eg:c1=2
c2=c0<<7&16256|fQ
goto aq
eh:c1=3
c2=fQ<<7&16256|c0<<14&2080768|fR
goto aq
dW: *_i32(a,uint32(d)+220)=15706
goto ap
dX: *_i32(a,uint32(d)+220)=15707
goto ap
dT:ld= *(*int32)(unsafe.Add(a,_consts[24]))
le=m.T0[ld].(func(*base.Module,int32)int32)(m,br)
a=m.M
lf=m.ExcPending
if lf!=0{goto a
}
lg=28166848
lh= *(*int32)(unsafe.Add(a,_consts[25]))
*(*int32)(unsafe.Add(a,_consts[25]))=lh-le
li=28166884
lj= *(*int32)(unsafe.Add(a,_consts[26]))
*(*int32)(unsafe.Add(a,_consts[26]))=lj-1
goto dU
a4:ls= *(*int32)(unsafe.Add(a,_consts[22]))
if ls!=0{goto en
}
eo:lA= *(*int32)(unsafe.Add(a,_consts[23]))
m.T0[lA].(func(*base.Module,int32))(m,c5)
a=m.M
lB=m.ExcPending
if lB!=0{goto a
}
goto a5
en:lt= *(*int32)(unsafe.Add(a,_consts[24]))
lu=m.T0[lt].(func(*base.Module,int32)int32)(m,c5)
a=m.M
lv=m.ExcPending
if lv!=0{goto a
}
lw=28166848
lx= *(*int32)(unsafe.Add(a,_consts[25]))
*(*int32)(unsafe.Add(a,_consts[25]))=lx-lu
ly=28166884
lz= *(*int32)(unsafe.Add(a,_consts[26]))
*(*int32)(unsafe.Add(a,_consts[26]))=lz-1
goto eo
a6:f0=0
c6=O+40
f1=fZ
ep:c7= *_i32(a,uint32(c6))
if c7!=0{goto eq
}
c8=f1
er:f2=f0+1
if f2<c8{f0=f2
c6=c6+12
f1=c8
goto ep
}
goto a7
eq:lC= *(*int32)(unsafe.Add(a,_consts[22]))
if lC!=0{goto es
}
et:lK= *(*int32)(unsafe.Add(a,_consts[23]))
m.T0[lK].(func(*base.Module,int32))(m,c7)
a=m.M
lL=m.ExcPending
if lL!=0{goto a
}
lM= *_i32(a,uint32(O)+28)
c8=lM
goto er
es:lD= *(*int32)(unsafe.Add(a,_consts[24]))
lE=m.T0[lD].(func(*base.Module,int32)int32)(m,c7)
a=m.M
lF=m.ExcPending
if lF!=0{goto a
}
lG=28166848
lH= *(*int32)(unsafe.Add(a,_consts[25]))
*(*int32)(unsafe.Add(a,_consts[25]))=lH-lE
lI=28166884
lJ= *(*int32)(unsafe.Add(a,_consts[26]))
*(*int32)(unsafe.Add(a,_consts[26]))=lJ-1
goto et
a8:lO= *(*int32)(unsafe.Add(a,_consts[24]))
lP=m.T0[lO].(func(*base.Module,int32)int32)(m,O)
a=m.M
lQ=m.ExcPending
if lQ!=0{goto a
}
lR=28166848
lS= *(*int32)(unsafe.Add(a,_consts[25]))
*(*int32)(unsafe.Add(a,_consts[25]))=lS-lP
lT=28166884
lU= *(*int32)(unsafe.Add(a,_consts[26]))
*(*int32)(unsafe.Add(a,_consts[26]))=lU-1
goto a9
ba:lX= *(*int32)(unsafe.Add(a,_consts[22]))
if lX!=0{goto eu
}
ev:mb= *(*int32)(unsafe.Add(a,_consts[23]))
m.T0[mb].(func(*base.Module,int32))(m,c9)
a=m.M
mc=m.ExcPending
if mc!=0{goto a
}
goto bb
eu:lY= *(*int32)(unsafe.Add(a,_consts[24]))
lZ=m.T0[lY].(func(*base.Module,int32)int32)(m,c9)
a=m.M
l6=m.ExcPending
if l6!=0{goto a
}
l7=28166848
l8= *(*int32)(unsafe.Add(a,_consts[25]))
*(*int32)(unsafe.Add(a,_consts[25]))=l8-lZ
l9=28166884
ma= *(*int32)(unsafe.Add(a,_consts[26]))
*(*int32)(unsafe.Add(a,_consts[26]))=ma-1
goto ev
aH:gh=1
goto aM
aJ:S=bv+396
f9=f8
ew:mq= *_i32(a,uint32(S))
bx=1
*_i32(a,uint32(S))=mq|bx
ga=S-312
mr= *_i32(a,uint32(ga))
*_i32(a,uint32(ga))=mr|bx
gb=S-208
ms= *_i32(a,uint32(gb))
*_i32(a,uint32(gb))=ms|bx
gc=S-104
mt= *_i32(a,uint32(gc))
*_i32(a,uint32(gc))=mt|bx
db=f9+4
if bw&2147483644!=db{S=S+416
f9=db
goto ew
}
if f7==0{goto M
}
gd=db
goto aK
aN:mA= *(*int32)(unsafe.Add(a,_consts[48]))
gi=m.T0[mA].(func(*base.Module,int32)int32)(m,296)
a=m.M
mB=m.ExcPending
if mB!=0{goto a
}
mC= *(*int32)(unsafe.Add(a,_consts[49]))
if uint32(mC)<=295{goto ex
}
ey:gF= *(*int64)(unsafe.Add(a,_consts[50]))
if gF<=0{goto G
}
gG=base.I64_extend_i32_s(gi)
gH=int64(*(*uint32)(unsafe.Add(a,_consts[25])))
if gF-gG<=gH{goto ez
}
*(*int32)(unsafe.Add(a,_consts[51]))=0
G:mD= *(*int32)(unsafe.Add(a,_consts[47]))
bz=m.T0[mD].(func(*base.Module,int32)int32)(m,gi)
a=m.M
mE=m.ExcPending
if mE!=0{goto a
}
if bz==0{goto t
}
mF= *(*int32)(unsafe.Add(a,_consts[24]))
mG=m.T0[mF].(func(*base.Module,int32)int32)(m,bz)
a=m.M
mH=m.ExcPending
if mH!=0{goto a
}
mI= *(*int32)(unsafe.Add(a,_consts[25]))
de=mG+mI
*(*int32)(unsafe.Add(a,_consts[25]))=de
mJ= *(*int32)(unsafe.Add(a,_consts[52]))
if uint32(mJ)<uint32(de){goto eA
}
eB:mK=28166884
mL= *(*int32)(unsafe.Add(a,_consts[26]))
df=mL+1
*(*int32)(unsafe.Add(a,_consts[26]))=df
mM= *(*int32)(unsafe.Add(a,_consts[53]))
if uint32(df)<=uint32(mM){w=bz
goto r
}
*(*int32)(unsafe.Add(a,_consts[53]))=df
w=bz
goto r
ex: *(*int32)(unsafe.Add(a,_consts[49]))=296
goto ey
ez: *(*int32)(unsafe.Add(a,_consts[51]))=1
gI= *(*int64)(unsafe.Add(a,_consts[54]))
if gI==0{goto G
}
if gH<gI-gG{goto G
}
goto t
eA: *(*int32)(unsafe.Add(a,_consts[52]))=de
goto eB
aF:Fn24083(m,w)
a=m.M
mQ=m.ExcPending
if mQ!=0{goto a
}
goto aG
az:gp=0
di=r+40
gq=gn
eC:dj= *_i32(a,uint32(di))
if dj!=0{goto eD
}
dk=gq
eE:gr=gp+1
if gr<dk{gp=gr
di=di+12
gq=dk
goto eC
}
goto aA
eD:mS= *(*int32)(unsafe.Add(a,_consts[22]))
if mS!=0{goto eF
}
eG:m0= *(*int32)(unsafe.Add(a,_consts[23]))
m.T0[m0].(func(*base.Module,int32))(m,dj)
a=m.M
m1=m.ExcPending
if m1!=0{goto a
}
m2= *_i32(a,uint32(r)+28)
dk=m2
goto eE
eF:mT= *(*int32)(unsafe.Add(a,_consts[24]))
mU=m.T0[mT].(func(*base.Module,int32)int32)(m,dj)
a=m.M
mV=m.ExcPending
if mV!=0{goto a
}
mW=28166848
mX= *(*int32)(unsafe.Add(a,_consts[25]))
*(*int32)(unsafe.Add(a,_consts[25]))=mX-mU
mY=28166884
mZ= *(*int32)(unsafe.Add(a,_consts[26]))
*(*int32)(unsafe.Add(a,_consts[26]))=mZ-1
goto eG
aB:m4= *(*int32)(unsafe.Add(a,_consts[24]))
m5=m.T0[m4].(func(*base.Module,int32)int32)(m,r)
a=m.M
m6=m.ExcPending
if m6!=0{goto a
}
m7=28166848
m8= *(*int32)(unsafe.Add(a,_consts[25]))
*(*int32)(unsafe.Add(a,_consts[25]))=m8-m5
m9=28166884
na= *(*int32)(unsafe.Add(a,_consts[26]))
*(*int32)(unsafe.Add(a,_consts[26]))=na-1
goto aC
aD:nd= *(*int32)(unsafe.Add(a,_consts[22]))
if nd!=0{goto eH
}
eI:nl= *(*int32)(unsafe.Add(a,_consts[23]))
m.T0[nl].(func(*base.Module,int32))(m,bA)
a=m.M
nm=m.ExcPending
if nm!=0{goto a
}
goto aE
eH:ne= *(*int32)(unsafe.Add(a,_consts[24]))
nf=m.T0[ne].(func(*base.Module,int32)int32)(m,bA)
a=m.M
ng=m.ExcPending
if ng!=0{goto a
}
nh=28166848
ni= *(*int32)(unsafe.Add(a,_consts[25]))
*(*int32)(unsafe.Add(a,_consts[25]))=ni-nf
nj=28166884
nk= *(*int32)(unsafe.Add(a,_consts[26]))
*(*int32)(unsafe.Add(a,_consts[26]))=nk-1
goto eI
ax:ny= *(*int32)(unsafe.Add(a,_consts[24]))
nz=m.T0[ny].(func(*base.Module,int32)int32)(m,al)
a=m.M
nA=m.ExcPending
if nA!=0{goto a
}
nB=28166848
nC= *(*int32)(unsafe.Add(a,_consts[25]))
*(*int32)(unsafe.Add(a,_consts[25]))=nC-nz
nD=28166884
nE= *(*int32)(unsafe.Add(a,_consts[26]))
*(*int32)(unsafe.Add(a,_consts[26]))=nE-1
goto ay
}
func Fn25774(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var Q,g,i,h,hC,hD,di,aq,hE,bc,hF,hG,hH,bd,dj,dk int32
var dl,be,R,hI,bf,hJ,hK,hL,dm,bg,dn,do,dp,dq,bh,bi int32
var dr,ds,S,hM,ar,as,hN,dt,du,hO,bj,at,dv,hP,bk,bl int32
var bm,dw,bn,dx,hQ,dy,dz,dA,dB,T,bo,bp,dC,hR,bq,dD int32
var br,hS,dE,hT,hU,hV,hW,hX,hY,dF,dG,dH,dI,dJ,dK,hZ int32
var u,au,av,aw,h0,h1,bs,h2,h3,h4,bt,dL,dM,h5,h6,bu int32
var dN,h7,bv,dO,dP,bw,dQ,bx,by,dR,h8,h9,dS,bz,bA,bB int32
var dT,bC,bD,c,bE,ia,e,dU,ib,j,dV,ic,dW,id,dX,ie int32
var dY,ig,ih,d,dZ,d0,k,ii,d1,d2,ij,d3,d4,ik,d5,d6 int32
var il,d7,d8,im,d9,ea,in,eb,ec,io,ed,ee,ip,ef,eg,iq int32
var eh,ei,ir,ej,ek,is,el,em,it,en,eo,iu,ep,eq,iv,er int32
var es,iw,et,eu,ix,ev,ew,iy,ex,ey,iz,ez,bF,eA,bG,iA int32
var l,iB,eB,n,eC,bH,ax,bI,bJ,eD,bK,bL,iC,eE,v,iD int32
var w,eF,eG,U,V,W,iE,eH,ay,eI,iF,az,eJ,aA,bM,eK int32
var aB,eL,eM,aC,iG,aD,aE,iH,eN,eO,aF,iI,aG,iJ,aH,eP int32
var eQ,eR,H,I,X,iK,eS,eT,iL,eU,eV,eW,aI,bN,eX,aJ int32
var eY,eZ,aK,iM,aL,e0,iN,e1,bO,e2,iO,e3,iP,e4,e5,e6 int32
var e7,Y,Z,aa,iQ,e8,iR,e9,fa,fb,fc,aM,aN,fd,iS,bP int32
var iT,bQ,fe,ff,iU,iV,fg,iW,f,C,fh,bR,fi,aO,fj,fk int32
var fl,ab,ac,fm,bS,aP,fn,iX,bT,iY,iZ,fo,fp,ad,bU,aQ int32
var i0,i1,i2,aR,i3,i4,i5,i6,o,ae,J,K,D,af,fq,aS int32
var i7,fr,bV,fs,ft,fu,fv,fw,bW,q,fx,i8,bX,fy,i9,ja int32
var fz,fA,jb,ag,bY,jc,fB,bZ,fC,ah,E,aT,fD,b0,b1,b2 int32
var fE,fF,fG,fH,fI,fJ,fK,b3,aU,b4,fL,b5,b6,b7,fM,ai int32
var b8,b9,r,fN,fO,x,fP,fQ,jd,fR,je,fS,jf,jg,fT,jh int32
var ji,ca,fU,fV,jj,jk,aV,cb,cc,L,cd,aj,ce,cf,p,fW int32
var y,jl,cg,jm,jn,fX,fY,jo,N,fZ,jp,ch,f0,ak,z,jq int32
var jr,f1,js,ci,f2,f3,jt,ju,f4,f5,f6,cj,jv,jw,jx,F int32
var f7,f8,jy,ck,f9,aW,cl,cm,ga,gb,cn,aX,gc,gd,ge,gf int32
var gg,gh,co,aY,cp,gi,cq,cr,cs,gj,al,ct,cu,s,gk,gl int32
var A,gm,gn,jz,gp,jA,gq,jB,jC,gr,jD,jE,cv,gs,gt,gu int32
var jF,jG,gv,am,aZ,an,a0,cw,cx,gw,G,jH,cy,ao,gx,cz int32
var gy,a1,O,cA,cB,gz,gA,gB,gC,cC,jI,gD,gE,cD,gF,gG int32
var gH,cE,cF,cG,cH,gI,gJ,cI,cJ,cK,a2,cL,a3,cM,cN,cO int32
var gK,P,cP,jJ,gL,gM,gN,cQ,cR,gO,cS,a4,cT,gP,gQ,cU int32
var cV,jK,gR,gS,gT,gU,cW,cX,gV,gW,gX,ap,cY,a5,cZ,c0 int32
var gY,jL,gZ,g0,c1,g1,jM,g2,g3,g4,g5,g6,g7,c2,g8,g9 int32
var jN,c3,ha,jO,c4,jP,jQ,jR,hb,c5,hc,hd,c6,b,he,jS int32
var hf,hg,hh,hi,jT,hj,hk,jU,jV,hl,hm,jW,hn,ho,hp,hq int32
var jX,hr,hs,jY,c7,c8,a6,c9,da,ht,hu,hv,jZ,B,a7,j0 int32
var hw,j1,j2,hx,j3,j4,j5,j6,db,dc,dd,hy,hz,hA,j7,a8 int32
var a9,j8,j9,ka,t,de,df,hB,dg int32
var ba,bb,dh int64
_=jb
Q=0
g=l4+2380
i=l4+2398
h=l4+8
hC= *_i32(a,uint32(l4)+652)
switch hC{case 0:goto z
case 1:goto A
case 2:goto B
case 3:goto C
case 4:goto D
case 5:goto E
default:dg= -31
}
h:return dg
F: *_i32(a,uint32(l4)+652)=3
return 2
i:dg=1
goto h
b:b=l4+812
he=1
switch c6{case 0:goto G
case 1:goto H
case 2:goto I
case 3:goto J
case 4:goto K
default:t=he
}
a:if t!=256{goto L
}
M:if l3!=0{goto N
}
O: *_i32(a,uint32(l4)+652)=0
goto i
j:if c3!=3{c6=c3
goto b
}
ha= *_i32(a,uint32(l4)+12)
if ha!=0{goto P
}
c4= *_i32(a,uint32(l4)+16)
jP= *_i32(a,uint32(l4)+24)
if c4==jP{goto F
}
jQ=int32(*_u8(a,uint32(c4)))
*_i32(a,uint32(l4)+16)=c4+1
jR= *_i32(a,uint32(l4)+8)
hb=7
c5=jQ|jR
Q: *_i32(a,uint32(l4)+12)=hb
hc=1
*_i32(a,uint32(l4)+8)=int32(uint32(c5)>>(uint(hc)%32))
hd=c5&hc+3
*_i32(a,uint32(l4)+668)=hd
c6=hd
goto b
C:jN= *_i32(a,uint32(l4)+668)
c3=jN
goto j
R: *_i32(a,uint32(l4)+676)=av
*_i32(a,uint32(l4)+672)=aw
*_i32(a,uint32(l4)+656)=au
*_i32(a,uint32(l4)+652)=4
return 2
k:aP=l4+2252
fn= *_i32(a,uint32(h)+4)
if fn!=0{goto S
}
*_i32(a,uint32(h))=0
bT= *_i32(a,uint32(h)+8)
iY= *_i32(a,uint32(h)+16)
if bT==iY{aR=0
goto c
}
iZ=int32(*_u8(a,uint32(bT)))
fo=bT+1
*_i32(a,uint32(h)+8)=fo
fp=8
*_i32(a,uint32(h)+4)=fp
*_i32(a,uint32(h))=iZ
ad=fo
bU=fp
T:aQ=1
if ad&aQ==0{aR=aQ
goto c
}
i0= *_i32(a,uint32(h)+16)
if ad==i0{aR=aQ
goto c
}
i1=int32(*_u8(a,uint32(ad)))
*_i32(a,uint32(h)+8)=ad+1
*_i32(a,uint32(h)+4)=bU+8
i2= *_i32(a,uint32(h))
*_i32(a,uint32(h))=int32(int64(i2)|int64(i1<<(uint(bU)%32)))
aR=aQ
c:if aR==0{goto U
}
if uint32(l1)<=uint32(bS){aj=ab
goto d
}
if ab==0{aj=ab
goto d
}
i5= *_i32(a,uint32(l4)+16)
i6= *_i32(a,uint32(l4)+20)
o=bS
ae=i5
J=fk
K=fl
D=ab
af=fm
V:if uint32(i6)<=uint32(ae){goto W
}
fq= *_i32(a,uint32(l4)+8)
aS= *_i32(a,uint32(l4)+12)
if 16<uint32(aS){goto X
}
i7=int32(*_u16(a,uint32(ae)))
fr=ae+2
*_i32(a,uint32(l4)+16)=fr
bV=int32(int64(i7<<(uint(aS)%32))|int64(fq))
fs=fr
ft=aS+16
Y:fu=l4+680+bV&31<<2
fv=int32(*_u8(a,uint32(fu)))
fw=ft-fv
*_i32(a,uint32(l4)+12)=fw
bW=int32(uint32(bV)>>(uint(fv)%32))
*_i32(a,uint32(l4)+8)=bW
q=int32(*_u16(a,uint32(fu)+2))
if uint32(q)<=15{goto Z
}
jb=base.B2i32(q==16)
if q==16{goto aa
}
ag=3
ab: *_i32(a,uint32(l4)+8)=int32(uint32(bW)>>(uint(ag)%32))
*_i32(a,uint32(l4)+12)=fw-ag
bY=0
jc= *_i32(a,uint32(ag<<2)+uint32(_consts[55]))
fB=jc&bW
if q==16{goto ac
}
bZ=bY
ad:if bZ!=J{goto ae
}
fC=0
if af==fC{ah=bY
E=J
aT=fC
goto l
}
ah=af
E=J
aT=(af-2)<<(uint(ag)%32)
l:fD=fB+aT
b0=fD+3
b1=b0-ah
b2=b1+o
if uint32(l1)<uint32(b2){goto af
}
if E==0{goto ag
}
fF=fD-ah
fG=2
fH=aP+E<<(uint(fG)%32)
fI= *_i32(a,uint32(fH))
fJ=(fF+3)&7
if fJ==0{goto ah
}
b3=fJ
b4=o
b5=fI
fK=b3
aU=b4
fL=b5
ai:b6=1
*_u16(a,uint32(ac+fL<<(uint(b6)%32)))=uint16(aU)
b7=aU+b6
fM=fK-b6
if fM!=0{b3=fM
b4=b7
b5=aU
fK=b3
aU=b4
fL=b5
goto ai
}
ai=b7
b8=b7-1
aj:if 7<=uint32(fF+fG){goto ak
}
fU=b8
al: *_i32(a,uint32(fH))=fU
fV=i+E<<1
jj=int32(*_u16(a,uint32(fV)))
jk=jj+b1
*_u16(a,uint32(fV))=uint16(jk)
aV=b2
cb=E
cc=K
L=D-b1<<(uint(15-E)%32)
cd=b0
m:if uint32(l1)<=uint32(aV){aj=L
goto d
}
if L!=0{o=aV
ae=fs
J=cb
K=cc
D=L
af=cd
goto V
}
aj=L
d: *_i32(a,uint32(l4)+676)=aj
a0=aj
e:if a0==0{goto n
}
return-7
f:if bD==1{goto o
}
if bC==0{goto o
}
return-6
p:hZ= *_i32(a,uint32(l4)+12)
u=hZ
au=dI
av=dJ
aw=dK
am:h0=int32(*_u8(a,uint32(au)+uint32(_consts[56])))
if 4<=uint32(u){goto an
}
bs= *_i32(a,uint32(l4)+16)
h2= *_i32(a,uint32(l4)+24)
if bs==h2{goto ao
}
h3=int32(*_u8(a,uint32(bs)))
*_i32(a,uint32(l4)+16)=bs+1
h4= *_i32(a,uint32(l4)+8)
bt=int32(int64(h4)|int64(h3<<(uint(u)%32)))
dL=u|8
ap:dM=bt&15
h5=int32(*_u8(a,uint32(dM)+uint32(_consts[57])))
bv=dM
dO=bt
dP=dL
bw=h5
aq: *_i32(a,uint32(l4)+8)=int32(uint32(dO)>>(uint(bw)%32))
dQ=dP-bw
*_i32(a,uint32(l4)+12)=dQ
bx=int32(*_u8(a,uint32(bv)+uint32(_consts[58])))
*_u8(a,uint32(h0+g))=uint8(bx)
if int32(1)<<(uint(bv)%32)&4369==0{goto ar
}
bA=av
bB=aw
as:dT=au+1
if dT!=18{u=dQ
au=dT
av=bA
aw=bB
goto am
}
bC=bA
bD=bB
goto f
at: *_i64(a,uint32(l4)+672)=137438953472
ba=0
*_i64(a,uint32(g))=ba
*_i64(a,uint32(g)+8)=ba
*_i64(a,uint32(g)+16)=ba
*_i64(a,uint32(g)+22)=ba
*_i32(a,uint32(l4)+652)=4
dI=be
dJ=32
dK=Q
goto p
D:dF= *_i32(a,uint32(l4)+676)
dG= *_i32(a,uint32(l4)+672)
dH= *_i32(a,uint32(l4)+656)
if 17<uint32(dH){bC=dF
bD=dG
goto f
}
dI=dH
dJ=dF
dK=dG
goto p
E:hT= *_i32(a,uint32(l4)+808)
hU= *_i32(a,uint32(l4)+660)
hV= *_i32(a,uint32(l4)+664)
hW= *_i32(a,uint32(l4)+672)
hX= *_i32(a,uint32(l4)+676)
hY= *_i32(a,uint32(l4)+668)
fk=hU
fl=hV
ab=hX
ac=hT
fm=hW
bS=hY
goto k
au: *_i32(a,uint32(l4)+652)=1
return 2
q:if T==0{goto av
}
bo=l4+814
bp=0
aw:dC=1
hR=int32(*_u16(a,uint32(l4+812+bp<<(uint(dC)%32))))
bq=bp+dC
dD=bq
br=bo
ax:hS=int32(*_u16(a,uint32(br)))
if hS!=hR{goto ay
}
return-5
r:S=32-ds
hM= *_i32(a,uint32(l4)+12)
ar=hM
as=dr
az:if uint32(S)<=uint32(ar){goto aA
}
dt= *_i32(a,uint32(l4)+16)
du= *_i32(a,uint32(l4)+24)
if dt==du{goto aB
}
hO= *_i32(a,uint32(h))
bj=dt
at=ar
dv=hO
aC:hP=int32(*_u8(a,uint32(bj)))
bk=bj+1
*_i32(a,uint32(l4)+16)=bk
bl=at+8
*_i32(a,uint32(l4)+12)=bl
bm=int32(int64(hP<<(uint(at)%32))|int64(dv))
*_i32(a,uint32(l4)+8)=bm
if uint32(S)<=uint32(bl){goto aD
}
if bk!=du{bj=bk
at=at+8
dv=bm
goto aC
}
aB:dz=2
*_i32(a,uint32(l4)+652)=dz
*_i32(a,uint32(l4)+656)=as
return dz
B:dq= *_i32(a,uint32(l4)+656)
bh= *_i32(a,uint32(l4)+668)
if uint32(bh)<uint32(dq){T=bh
goto q
}
bi=bh
dr=dq
ds=base.I32_clz(l0-1)
goto r
s:if 2<=uint32(R){goto aE
}
bf= *_i32(a,uint32(l4)+16)
hJ= *_i32(a,uint32(l4)+24)
if bf==hJ{goto au
}
hK=int32(*_u8(a,uint32(bf)))
*_i32(a,uint32(l4)+16)=bf+1
hL= *_i32(a,uint32(l4)+8)
dm=R|8
bg=int32(int64(hL)|int64(hK<<(uint(R)%32)))
aF:dn=0
*_i32(a,uint32(l4)+656)=dn
do=2
*_i32(a,uint32(l4)+12)=dm-do
dp=bg&3
*_i32(a,uint32(l4)+668)=dp
*_i32(a,uint32(l4)+8)=int32(uint32(bg)>>(uint(do)%32))
bi=dp
dr=dn
ds=base.I32_clz(l0-1)
goto r
z:di=2
aq= *_i32(a,uint32(l4)+12)
if uint32(di)<=uint32(aq){goto aG
}
bc= *_i32(a,uint32(l4)+16)
hF= *_i32(a,uint32(l4)+24)
if bc==hF{dg=di
goto h
}
hG=int32(*_u8(a,uint32(bc)))
*_i32(a,uint32(l4)+16)=bc+1
hH= *_i32(a,uint32(l4)+8)
bd=int32(int64(hH)|int64(hG<<(uint(aq)%32)))
dj=aq|8
aH:dk=2
dl=dj-dk
*_i32(a,uint32(l4)+12)=dl
be=bd&3
*_i32(a,uint32(l4)+656)=be
*_i32(a,uint32(l4)+8)=int32(uint32(bd)>>(uint(dk)%32))
if be!=1{goto at
}
R=dl
goto s
A:hD= *_i32(a,uint32(l4)+12)
R=hD
goto s
aG:hE= *_i32(a,uint32(h))
bd=hE
dj=aq
goto aH
aE:hI= *_i32(a,uint32(h))
dm=R
bg=hI
goto aF
aI:T=bi
goto q
aJ:dA=1
*_u16(a,uint32(l4+812+as<<(uint(dA)%32)))=uint16(dy)
dB=as+dA
if uint32(dB)<=uint32(bi){ar=dx
as=dB
goto az
}
goto aI
t: *_i32(a,uint32(l4)+8)=int32(uint32(bn)>>(uint(S)%32))
dx=dw-S
*_i32(a,uint32(l4)+12)=dx
hQ= *_i32(a,uint32(S<<2)+uint32(_consts[55]))
dy=hQ&bn
if uint32(dy)<uint32(l1){goto aJ
}
return-4
aA:hN= *_i32(a,uint32(h))
dw=ar
bn=hN
goto t
aD:dw=bl
bn=bm
goto t
av:c6=0
goto b
aK:c3=T
goto j
aL:if bq!=T{bo=bo+2
bp=bq
goto aw
}
goto aK
ay:dE=dD+1
if uint32(dE)<=uint32(T){dD=dE
br=br+2
goto ax
}
goto aL
ao:if u!=0{goto aM
}
bu=0
aN:dN=int32(*_u8(a,uint32(bu)+uint32(_consts[57])))
if uint32(u)<uint32(dN){goto R
}
h7= *_i32(a,uint32(h))
bv=bu
dO=h7
dP=u
bw=dN
goto aq
an:h1= *_i32(a,uint32(h))
bt=h1
dL=u
goto ap
aM:h6= *_i32(a,uint32(h))
bu=h6&15
goto aN
ar:by=1
dR=i+bx<<(uint(by)%32)
h8=int32(*_u16(a,uint32(dR)))
h9=h8+by
*_u16(a,uint32(dR))=uint16(h9)
dS=aw+by
bz=av-int32(base.Ui32(int32(32))>>(uint(bx)%32))
if uint32(bz-33)<4294967264{bC=bz
bD=dS
goto f
}
bA=bz
bB=dS
goto as
o:c=l4+680
bE=0
ia=m.G0
e=ia-112
dU=17
*_i32(a,uint32(e))=dU
ib=int32(*_u16(a,uint32(i)+2))
j=1
dV=ib-j
*_i32(a,uint32(e)+4)=dV
ic=int32(*_u16(a,uint32(i)+4))
dW=dV+ic
*_i32(a,uint32(e)+8)=dW
id=int32(*_u16(a,uint32(i)+6))
dX=dW+id
*_i32(a,uint32(e)+12)=dX
ie=int32(*_u16(a,uint32(i)+8))
dY=dX+ie
*_i32(a,uint32(e)+16)=dY
ig=int32(*_u16(a,uint32(i)+10))
*_i32(a,uint32(e)+20)=dY+ig
ih=int32(*_u8(a,uint32(g)+17))
d=2
dZ=e+ih<<(uint(d)%32)
d0= *_i32(a,uint32(dZ))
*_i32(a,uint32(dZ))=d0-j
k=e+32
*_i32(a,uint32(k+d0<<(uint(d)%32)))=dU
ii=int32(*_u8(a,uint32(g)+16))
d1=e+ii<<(uint(d)%32)
d2= *_i32(a,uint32(d1))
*_i32(a,uint32(d1))=d2-j
*_i32(a,uint32(k+d2<<(uint(d)%32)))=16
ij=int32(*_u8(a,uint32(g)+15))
d3=e+ij<<(uint(d)%32)
d4= *_i32(a,uint32(d3))
*_i32(a,uint32(d3))=d4-j
*_i32(a,uint32(k+d4<<(uint(d)%32)))=15
ik=int32(*_u8(a,uint32(g)+14))
d5=e+ik<<(uint(d)%32)
d6= *_i32(a,uint32(d5))
*_i32(a,uint32(d5))=d6-j
*_i32(a,uint32(k+d6<<(uint(d)%32)))=14
il=int32(*_u8(a,uint32(g)+13))
d7=e+il<<(uint(d)%32)
d8= *_i32(a,uint32(d7))
*_i32(a,uint32(d7))=d8-j
*_i32(a,uint32(k+d8<<(uint(d)%32)))=13
im=int32(*_u8(a,uint32(g)+12))
d9=e+im<<(uint(d)%32)
ea= *_i32(a,uint32(d9))
*_i32(a,uint32(d9))=ea-j
*_i32(a,uint32(k+ea<<(uint(d)%32)))=12
in=int32(*_u8(a,uint32(g)+11))
eb=e+in<<(uint(d)%32)
ec= *_i32(a,uint32(eb))
*_i32(a,uint32(eb))=ec-j
*_i32(a,uint32(k+ec<<(uint(d)%32)))=11
io=int32(*_u8(a,uint32(g)+10))
ed=e+io<<(uint(d)%32)
ee= *_i32(a,uint32(ed))
*_i32(a,uint32(ed))=ee-j
*_i32(a,uint32(k+ee<<(uint(d)%32)))=10
ip=int32(*_u8(a,uint32(g)+9))
ef=e+ip<<(uint(d)%32)
eg= *_i32(a,uint32(ef))
*_i32(a,uint32(ef))=eg-j
*_i32(a,uint32(k+eg<<(uint(d)%32)))=9
iq=int32(*_u8(a,uint32(g)+8))
eh=e+iq<<(uint(d)%32)
ei= *_i32(a,uint32(eh))
*_i32(a,uint32(eh))=ei-j
*_i32(a,uint32(k+ei<<(uint(d)%32)))=8
ir=int32(*_u8(a,uint32(g)+7))
ej=e+ir<<(uint(d)%32)
ek= *_i32(a,uint32(ej))
*_i32(a,uint32(ej))=ek-j
*_i32(a,uint32(k+ek<<(uint(d)%32)))=7
is=int32(*_u8(a,uint32(g)+6))
el=e+is<<(uint(d)%32)
em= *_i32(a,uint32(el))
*_i32(a,uint32(el))=em-j
*_i32(a,uint32(k+em<<(uint(d)%32)))=6
it=int32(*_u8(a,uint32(g)+5))
en=e+it<<(uint(d)%32)
eo= *_i32(a,uint32(en))
*_i32(a,uint32(en))=eo-j
*_i32(a,uint32(k+eo<<(uint(d)%32)))=5
iu=int32(*_u8(a,uint32(g)+4))
ep=e+iu<<(uint(d)%32)
eq= *_i32(a,uint32(ep))
*_i32(a,uint32(ep))=eq-j
*_i32(a,uint32(k+eq<<(uint(d)%32)))=4
iv=int32(*_u8(a,uint32(g)+3))
er=e+iv<<(uint(d)%32)
es= *_i32(a,uint32(er))
*_i32(a,uint32(er))=es-j
*_i32(a,uint32(k+es<<(uint(d)%32)))=3
iw=int32(*_u8(a,uint32(g)+2))
et=e+iw<<(uint(d)%32)
eu= *_i32(a,uint32(et))
*_i32(a,uint32(et))=eu-j
*_i32(a,uint32(k+eu<<(uint(d)%32)))=d
ix=int32(*_u8(a,uint32(g)+1))
ev=e+ix<<(uint(d)%32)
ew= *_i32(a,uint32(ev))
*_i32(a,uint32(ev))=ew-j
*_i32(a,uint32(k+ew<<(uint(d)%32)))=j
iy=int32(*_u8(a,uint32(g)))
ex=e+iy<<(uint(d)%32)
ey= *_i32(a,uint32(ex))
*_i32(a,uint32(ex))=ey-j
*_i32(a,uint32(k+ey<<(uint(d)%32)))=bE
iz= *_i32(a,uint32(e))
if iz!=0{goto aO
}
iW= *_i32(a,uint32(e)+32)
f=iW<<16
*_i32(a,uint32(c)+124)=f
*_i32(a,uint32(c)+120)=f
*_i32(a,uint32(c)+116)=f
*_i32(a,uint32(c)+112)=f
*_i32(a,uint32(c)+108)=f
*_i32(a,uint32(c)+104)=f
*_i32(a,uint32(c)+100)=f
*_i32(a,uint32(c)+96)=f
*_i32(a,uint32(c)+92)=f
*_i32(a,uint32(c)+88)=f
*_i32(a,uint32(c)+84)=f
*_i32(a,uint32(c)+80)=f
*_i32(a,uint32(c)+76)=f
*_i32(a,uint32(c)+72)=f
*_i32(a,uint32(c)+68)=f
*_i32(a,uint32(c)+64)=f
*_i32(a,uint32(c)+60)=f
*_i32(a,uint32(c)+56)=f
*_i32(a,uint32(c)+52)=f
*_i32(a,uint32(c)+48)=f
*_i32(a,uint32(c)+44)=f
*_i32(a,uint32(c)+40)=f
*_i32(a,uint32(c)+36)=f
*_i32(a,uint32(c)+32)=f
*_i32(a,uint32(c)+28)=f
*_i32(a,uint32(c)+24)=f
*_i32(a,uint32(c)+20)=f
*_i32(a,uint32(c)+16)=f
*_i32(a,uint32(c)+12)=f
*_i32(a,uint32(c)+8)=f
*_i32(a,uint32(c)+4)=f
*_i32(a,uint32(c))=f
aP:bb=0
*_i64(a,uint32(i)+24)=bb
*_i64(a,uint32(i)+16)=bb
*_i64(a,uint32(i)+8)=bb
*_i64(a,uint32(i))=bb
C= *_i32(a,uint32(l4)+808)
dh= -1
*_i64(a,uint32(C-32))=dh
*_i64(a,uint32(C-24))=dh
*_i64(a,uint32(l4)+2264)= -47244640269
*_i64(a,uint32(l4)+2272)= -38654705675
*_i64(a,uint32(l4)+2256)= -55834574863
*_i64(a,uint32(l4)+2280)= -30064771081
*_i64(a,uint32(l4)+2288)= -21474836487
fh= -1
*_i32(a,uint32(C-12))=fh
bR=8
*_i64(a,uint32(C-bR))=dh
fi=65535
*_u16(a,uint32(C-14))=uint16(fi)
*_u16(a,uint32(C-16))=uint16(fi)
*_i32(a,uint32(l4)+2252)= -16
*_i64(a,uint32(l4)+2296)= -12884901893
*_i32(a,uint32(l4)+2312)=fh
*_i64(a,uint32(l4)+2304)= -4294967299
aO=0
*_i32(a,uint32(l4)+668)=aO
*_i32(a,uint32(l4)+672)=aO
*_i32(a,uint32(l4)+664)=bR
fj=32768
*_i32(a,uint32(l4)+676)=fj
*_i32(a,uint32(l4)+660)=aO
*_i32(a,uint32(l4)+652)=5
fk=Q
fl=bR
ab=fj
ac=C
fm=Q
bS=aO
goto k
aO:ez=int32(*_u16(a,uint32(i)+2))
if ez!=0{goto aQ
}
ax=bE
bI=Q
aR:bJ=int32(*_u16(a,uint32(i)+4))
if bJ!=0{goto aS
}
U=ax
V=bI
aT:W=int32(*_u16(a,uint32(i)+6))
if W==0{H=U
I=V
goto u
}
if W&1!=0{goto aU
}
aA=U
bM=V
eK=W
aV:if W==1{H=aA
I=bM
goto u
}
aB=e+32+aA<<2
eL=eK
eM=aA
aC=bM
aW:iG=int32(*_u8(a,uint32(aC)+uint32(_consts[59])))
aD=2
aE=c+iG<<(uint(aD)%32)
iH= *_i32(a,uint32(aB))
eN=16
eO=3
aF=iH<<(uint(eN)%32)|eO
*_i32(a,uint32(aE)+96)=aF
*_i32(a,uint32(aE)+64)=aF
*_i32(a,uint32(aE)+32)=aF
*_i32(a,uint32(aE))=aF
iI=int32(*_u8(a,uint32(aC)+uint32(_consts[60])))
aG=c+iI<<(uint(aD)%32)
iJ= *_i32(a,uint32(aB+4))
aH=iJ<<(uint(eN)%32)|eO
*_i32(a,uint32(aG)+96)=aH
*_i32(a,uint32(aG)+64)=aH
*_i32(a,uint32(aG)+32)=aH
*_i32(a,uint32(aG))=aH
eP=aC- -64
eQ=eM+aD
eR=eL-aD
if eR!=0{aB=aB+8
eL=eR
eM=eQ
aC=eP
goto aW
}
H=eQ
I=eP
u:X=int32(*_u16(a,uint32(i)+8))
if X==0{Y=H
Z=I
goto v
}
if X&1!=0{goto aX
}
aI=H
bN=I
eX=X
aY:if X==1{Y=aI
Z=bN
goto v
}
aJ=e+32+aI<<2
eY=eX
eZ=aI
aK=bN
aZ:iM=int32(*_u8(a,uint32(aK)+uint32(_consts[59])))
aL=2
e0=c+iM<<(uint(aL)%32)
iN= *_i32(a,uint32(aJ))
e1=16
bO=4
e2=iN<<(uint(e1)%32)|bO
*_i32(a,uint32(e0)+64)=e2
*_i32(a,uint32(e0))=e2
iO=int32(*_u8(a,uint32(aK)+uint32(_consts[61])))
e3=c+iO<<(uint(aL)%32)
iP= *_i32(a,uint32(aJ+bO))
e4=iP<<(uint(e1)%32)|bO
*_i32(a,uint32(e3)+64)=e4
*_i32(a,uint32(e3))=e4
e5=aK+32
e6=eZ+aL
e7=eY-aL
if e7!=0{aJ=aJ+8
eY=e7
eZ=e6
aK=e5
goto aZ
}
Y=e6
Z=e5
v:aa=int32(*_u16(a,uint32(i)+10))
if aa==0{goto w
}
if aa&1!=0{goto a0
}
fa=Y
fb=Z
fc=aa
a1:if aa==1{goto w
}
aM=fb+24646448
aN=e+32+fa<<2
fd=fc
a2:iS=int32(*_u8(a,uint32(aM)))
bP=2
iT= *_i32(a,uint32(aN))
bQ=16
fe=5
*_i32(a,uint32(c+iS<<(uint(bP)%32)))=iT<<(uint(bQ)%32)|fe
ff=8
iU=int32(*_u8(a,uint32(aM+ff)))
iV= *_i32(a,uint32(aN+4))
*_i32(a,uint32(c+iU<<(uint(bP)%32)))=iV<<(uint(bQ)%32)|fe
fg=fd-bP
if fg!=0{aM=aM+bQ
aN=aN+ff
fd=fg
goto a2
}
w:goto aP
aQ:bF=e+32
eA=bE
bG=Q
a3:iA=int32(*_u8(a,uint32(bG)+uint32(_consts[59])))
l=c+iA<<2
iB= *_i32(a,uint32(bF))
eB=1
n=iB<<16|eB
*_i32(a,uint32(l)+120)=n
*_i32(a,uint32(l)+112)=n
*_i32(a,uint32(l)+104)=n
*_i32(a,uint32(l)+96)=n
*_i32(a,uint32(l)+88)=n
*_i32(a,uint32(l)+80)=n
*_i32(a,uint32(l)+72)=n
*_i32(a,uint32(l)+64)=n
*_i32(a,uint32(l)+56)=n
*_i32(a,uint32(l)+48)=n
*_i32(a,uint32(l)+40)=n
*_i32(a,uint32(l)+32)=n
*_i32(a,uint32(l)+24)=n
*_i32(a,uint32(l)+16)=n
*_i32(a,uint32(l)+8)=n
*_i32(a,uint32(l))=n
eC=bG+128
bH=eA+eB
if ez!=bH{bF=bF+4
eA=bH
bG=eC
goto a3
}
ax=bH
bI=eC
goto aR
aS:eD=bJ
bK=e+32+ax<<2
bL=bI
a4:iC=int32(*_u8(a,uint32(bL)+uint32(_consts[59])))
eE=2
v=c+iC<<(uint(eE)%32)
iD= *_i32(a,uint32(bK))
w=iD<<16|eE
*_i32(a,uint32(v)+112)=w
*_i32(a,uint32(v)+96)=w
*_i32(a,uint32(v)+80)=w
*_i32(a,uint32(v)+64)=w
*_i32(a,uint32(v)+48)=w
*_i32(a,uint32(v)+32)=w
*_i32(a,uint32(v)+16)=w
*_i32(a,uint32(v))=w
eF=bL- -64
eG=eD-1
if eG!=0{eD=eG
bK=bK+4
bL=eF
goto a4
}
U=bJ+ax
V=eF
goto aT
aU:iE=int32(*_u8(a,uint32(V)+uint32(_consts[59])))
eH=2
ay=c+iE<<(uint(eH)%32)
eI=32
iF= *_i32(a,uint32(e+eI+U<<(uint(eH)%32)))
az=iF<<16|3
*_i32(a,uint32(ay)+96)=az
*_i32(a,uint32(ay)+64)=az
*_i32(a,uint32(ay)+32)=az
*_i32(a,uint32(ay))=az
eJ=1
aA=U+eJ
bM=V+eI
eK=W-eJ
goto aV
aX:iK=int32(*_u8(a,uint32(I)+uint32(_consts[59])))
eS=2
eT=c+iK<<(uint(eS)%32)
iL= *_i32(a,uint32(e+32+H<<(uint(eS)%32)))
eU=16
eV=iL<<(uint(eU)%32)|4
*_i32(a,uint32(eT)+64)=eV
*_i32(a,uint32(eT))=eV
eW=1
aI=H+eW
bN=I+eU
eX=X-eW
goto aY
a0:iQ=int32(*_u8(a,uint32(Z)+uint32(_consts[59])))
e8=2
iR= *_i32(a,uint32(e+32+Y<<(uint(e8)%32)))
*_i32(a,uint32(c+iQ<<(uint(e8)%32)))=iR<<16|5
e9=1
fa=Y+e9
fb=Z+8
fc=aa-e9
goto a1
n:cw= *_i32(a,uint32(l4)+808)
cx=cw-2
gw=16
a5:G=gw-1
jH=int32(*_u16(a,uint32(cx)))
if jH==65535{cx=cx-2
gw=G
goto a5
}
cy=256
if G<8{goto a6
}
ao=cy
a7:gx=8
if gx<G{goto a8
}
cz=G
a9:if cz<=1{goto ba
}
gy=cz
bb:a1=2
O=1
cA=128
cB=0
bc:gz=int32(*_u16(a,uint32(i+O<<1)))
if gz!=0{goto bd
}
cE=cB
be:cF=1
if gy!=O{a1=a1<<(uint(cF)%32)
O=O+cF
cA=int32(uint32(cA)>>(uint(cF)%32))
cB=cE
goto bc
}
if ao!=256{goto bf
}
bg:if 8<G{goto bh
}
g9=cy
bi:if l3!=0{goto bj
}
bk: *_i32(a,uint32(l4)+652)=0
goto i
x:if uint32(l1)<=uint32(ce){a0=cf
goto e
}
p=ce
fW=0
y=cf
bl:if y==0{goto n
}
if fW==0{goto bm
}
cg= *_i32(a,uint32(l4)+16)
jm= *_i32(a,uint32(l4)+24)
if cg==jm{goto bn
}
jn=int32(*_u8(a,uint32(cg)))
*_i32(a,uint32(l4)+16)=cg+1
fX= *_i32(a,uint32(l4)+12)
fY=fX+8
*_i32(a,uint32(l4)+12)=fY
jo= *_i32(a,uint32(l4)+8)
*_i32(a,uint32(l4)+8)=int32(int64(jo)|int64(jn<<(uint(fX)%32)))
N=fY
bo:fZ=1
if N!=0{goto bp
}
ch=0
bq:f0=l4+680+ch&31<<2
ak=int32(*_u8(a,uint32(f0)))
if uint32(N)<uint32(ak){am=p
aZ=fZ
an=y
goto g
}
z=int32(*_u16(a,uint32(f0)+2))
if uint32(z)<=15{goto br
}
f6=z-14
cj=f6+ak
if uint32(N)<uint32(cj){am=p
aZ=fZ
an=y
goto g
}
*_i32(a,uint32(l4)+12)=N-cj
jv= *_i32(a,uint32(l4)+8)
*_i32(a,uint32(l4)+8)=int32(uint32(jv)>>(uint(cj)%32))
jw= *_i32(a,uint32(f6<<2)+uint32(_consts[55]))
if z!=16{goto bs
}
jx= *_i32(a,uint32(l4)+664)
F=jx
f7=2
bt:f8=int32(uint32(ch)>>(uint(ak)%32))&jw
jy= *_i32(a,uint32(l4)+660)
if F!=jy{goto bu
}
ck= *_i32(a,uint32(l4)+672)
if ck!=0{goto bv
}
bw:f9=0
aW=f9
cl=f9
bx:cm= *_i32(a,uint32(l4)+808)
ga=f8+cl
gb=ga+3
*_i32(a,uint32(l4)+672)=gb
cn=gb-aW
aX=cn+p
if uint32(l1)<uint32(aX){goto by
}
if F!=0{goto bz
}
*_i32(a,uint32(l4)+668)=aX
gv=y
bA:am=aX
aZ=0
an=gv
g:if uint32(am)<uint32(l1){p=am
fW=aZ
y=an
goto bl
}
a0=an
goto e
S:iX= *_i32(a,uint32(h)+8)
ad=iX
bU=fn
goto T
U:i3= *_i32(a,uint32(l4)+676)
i4= *_i32(a,uint32(l4)+668)
ce=i4
cf=i3
goto x
W: *_i32(a,uint32(l4)+672)=af
*_i32(a,uint32(l4)+668)=o
*_i32(a,uint32(l4)+664)=K
*_i32(a,uint32(l4)+676)=D
*_i32(a,uint32(l4)+660)=J
ce=o
cf=D
goto x
X:bV=fq
fs=ae
ft=aS
goto Y
Z:if q!=0{goto bB
}
fz=K
fA=D
bC:aV=o+1
cb=J
cc=fz
L=fA
cd=0
goto m
bB:fx=aP+q<<2
i8= *_i32(a,uint32(fx))
bX=1
*_u16(a,uint32(ac+i8<<(uint(bX)%32)))=uint16(o)
*_i32(a,uint32(fx))=o
fy=i+q<<(uint(bX)%32)
i9=int32(*_u16(a,uint32(fy)))
ja=i9+bX
*_u16(a,uint32(fy))=uint16(ja)
fz=q
fA=D-int32(base.Ui32(int32(32768))>>(uint(q)%32))
goto bC
aa:ag=2
goto ab
ac:bZ=K
goto ad
ae:ah=bY
E=bZ
aT=0
goto l
af:fE=1048575
*_i32(a,uint32(l4)+676)=fE
a0=fE
goto e
ag:aV=b2
cb=0
cc=K
L=D
cd=b0
goto m
ah:ai=o
b8=fI
goto aj
ak:b9=0
r=ac+ai<<1
fN=b8
bD:fO=1
x=b9+ai
*_u16(a,uint32(ac+fN<<(uint(fO)%32)))=uint16(x)
fP=x+7
*_u16(a,uint32(r+12))=uint16(fP)
fQ=6
jd=x+fQ
*_u16(a,uint32(r+10))=uint16(jd)
fR=8
je=x+5
*_u16(a,uint32(r+fR))=uint16(je)
fS=4
jf=x+fS
*_u16(a,uint32(r+fQ))=uint16(jf)
jg=x+3
*_u16(a,uint32(r+fS))=uint16(jg)
fT=2
jh=x+fT
*_u16(a,uint32(r+fT))=uint16(jh)
ji=x+fO
*_u16(a,uint32(r))=uint16(ji)
ca=b9+fR
if ah-aT-o-fB+ai-3+ca!=0{b9=ca
r=r+16
fN=fP
goto bD
}
fU=ca+ai-1
goto al
bm:jl= *_i32(a,uint32(l4)+12)
N=jl
goto bo
bn:return 2
bp:jp= *_i32(a,uint32(h))
ch=jp
goto bq
br: *_i32(a,uint32(l4)+672)=0
*_i32(a,uint32(l4)+12)=N-ak
jq= *_i32(a,uint32(l4)+8)
*_i32(a,uint32(l4)+8)=int32(uint32(jq)>>(uint(ak)%32))
if z!=0{goto bE
}
f4=y
bF:f5=p+1
*_i32(a,uint32(l4)+668)=f5
am=f5
aZ=0
an=f4
goto g
bE:jr= *_i32(a,uint32(l4)+808)
f1=aP+z<<2
js= *_i32(a,uint32(f1))
ci=1
*_u16(a,uint32(jr+js<<(uint(ci)%32)))=uint16(p)
*_i32(a,uint32(l4)+664)=z
f2=y-int32(base.Ui32(int32(32768))>>(uint(z)%32))
*_i32(a,uint32(l4)+676)=f2
*_i32(a,uint32(f1))=p
f3=i+z<<(uint(ci)%32)
jt=int32(*_u16(a,uint32(f3)))
ju=jt+ci
*_u16(a,uint32(f3))=uint16(ju)
f4=f2
goto bF
bs:F=0
f7=3
goto bt
bv:aW=ck
cl=(ck-2)<<(uint(f7)%32)
goto bx
bu: *_i32(a,uint32(l4)+660)=F
goto bw
by: *_i32(a,uint32(l4)+676)=1048575
*_i32(a,uint32(l4)+668)=l1
return-7
bz:gc=ga-aW
gd=2
ge=aP+F<<(uint(gd)%32)
gf= *_i32(a,uint32(ge))
gg=(gc+3)&7
if gg==0{goto bG
}
co=gg
cp=p
cq=gf
gh=co
aY=cp
gi=cq
bH:cr=1
*_u16(a,uint32(cm+gi<<(uint(cr)%32)))=uint16(aY)
cs=aY+cr
gj=gh-cr
if gj!=0{co=gj
cp=cs
cq=aY
gh=co
aY=cp
gi=cq
goto bH
}
al=cs
ct=cs-1
bI:if 7<=uint32(gc+gd){goto bJ
}
gs=ct
bK: *_i32(a,uint32(ge))=gs
*_i32(a,uint32(l4)+668)=aX
gt=y-cn<<(uint(15-F)%32)
*_i32(a,uint32(l4)+676)=gt
gu=i+F<<1
jF=int32(*_u16(a,uint32(gu)))
jG=jF+cn
*_u16(a,uint32(gu))=uint16(jG)
gv=gt
goto bA
bG:al=p
ct=gf
goto bI
bJ:cu=0
s=cm+al<<1
gk=ct
bL:gl=1
A=cu+al
*_u16(a,uint32(cm+gk<<(uint(gl)%32)))=uint16(A)
gm=A+7
*_u16(a,uint32(s+12))=uint16(gm)
gn=6
jz=A+gn
*_u16(a,uint32(s+10))=uint16(jz)
gp=8
jA=A+5
*_u16(a,uint32(s+gp))=uint16(jA)
gq=4
jB=A+gq
*_u16(a,uint32(s+gn))=uint16(jB)
jC=A+3
*_u16(a,uint32(s+gq))=uint16(jC)
gr=2
jD=A+gr
*_u16(a,uint32(s+gr))=uint16(jD)
jE=A+gl
*_u16(a,uint32(s))=uint16(jE)
cv=cu+gp
if aW-cl-p-f8+al-3+cv!=0{cu=cv
s=s+16
gk=gm
goto bL
}
gs=cv+al-1
goto bK
a6:ao=int32(1)<<(uint(G)%32)
goto a7
a8:cz=gx
goto a9
ba:gy=1
goto bb
bd:gA=a1<<2
gB=O-16
gC=gz
cC=cB
bM:jI=int32(*_u8(a,uint32(cC)+uint32(_consts[59])))
gD=int32(*_u16(a,uint32(cw+gB<<1)))
gE=ao
cD=l2+ao<<2-gA+jI<<2
bN: *_i32(a,uint32(cD))=gD<<16|O
gF=gE-a1
if 0<gF{gE=gF
cD=cD+(0-gA)
goto bN
}
gG=cA+cC
gH=gC-1
if gH!=0{gB=gD
gC=gH
cC=gG
goto bM
}
cE=gG
goto be
bf:cG=ao
bO:cH=cG<<2
if cH!=0{goto bP
}
bQ:gI=cG<<1
if gI!=256{cG=gI
goto bO
}
goto bg
bP:base.MemoryCopy(m,l2+cH,l2,cH)
goto bQ
bh:gJ=256
cI=gJ
cJ=gJ
cK=l4+2416
a2=8
cL=l2
a3=2
cM=128
cN=cE
cO=cy
bR:gK=1
P=a2+gK
cP=i+P<<(uint(gK)%32)
jJ=int32(*_u16(a,uint32(cP)))
if jJ!=0{goto bS
}
g4=cI
g5=cJ
g6=cL
g7=cN
c2=cO
bT:g8=1
if P!=G{cI=g4
cJ=g5
cK=cK+2
a2=P
cL=g6
a3=a3<<(uint(g8)%32)
cM=int32(uint32(cM)>>(uint(g8)%32))
cN=g7
cO=c2
goto bR
}
g9=c2
goto bi
bS:gL=0-a3<<2
gM=P-8
gN=int32(1)<<(uint(gM)%32)
cQ=cI
cR=cJ
gO=a2-15
cS=cL
a4=cN
cT=cO
bU:if cR==256{goto bV
}
ap=cQ
cY=cR
a5=cS
cZ=a4
c0=cT
bW:gY=2
jL=int32(*_u8(a,uint32(cY)+uint32(_consts[59])))
gZ=int32(*_u16(a,uint32(cw+gO<<1)))
g0=ap
c1=a5+gL+(ap<<(uint(gY)%32)+jL<<(uint(gY)%32))
bX: *_i32(a,uint32(c1))=gZ<<16|gM&255
g1=g0-a3
if 0<g1{g0=g1
c1=c1+gL
goto bX
}
jM=int32(*_u16(a,uint32(cP)))
g2=jM-1
*_u16(a,uint32(cP))=uint16(g2)
g3=cY+cM
if g2&65535!=0{cQ=ap
cR=g3
gO=gZ
cS=a5
a4=cZ
cT=c0
goto bU
}
g4=ap
g5=g3
g6=a5
g7=cZ
c2=c0
goto bT
bV:gP=cS+cQ<<2
if base.B2i32(13<a2)==0{goto bY
}
cX=gN
gV=P
bZ:gW=int32(*_u8(a,uint32(a4)+uint32(_consts[59])))
gX=2
*_i32(a,uint32(l2+gW<<(uint(gX)%32)))=gV&255|(int32(uint32(gP-l2)>>(uint(gX)%32))-gW)<<16
ap=cX
cY=0
a5=gP
cZ=a4+1
c0=cX+cT
goto bW
bY:gQ=gN
cU=P
cV=cK
b0:jK=int32(*_u16(a,uint32(cV)))
gR=gQ-jK
if gR<=0{goto b1
}
gS=1
gT=15
gU=cU+gS
if gU!=gT{gQ=gR<<(uint(gS)%32)
cU=gU
cV=cV+2
goto b0
}
cW=gT
b2:cX=int32(1)<<(uint(cW-8)%32)
gV=cW
goto bZ
b1:cW=cU
goto b2
bj: *_i32(a,uint32(l3))=g9
goto bk
P:jO= *_i32(a,uint32(h))
hb=ha-1
c5=jO
goto Q
y:db=int32(*_u16(a,uint32(b)+4))
dc=int32(*_u16(a,uint32(b)+2))
if uint32(dc)<=uint32(db){goto b3
}
*_u16(a,uint32(b)+2)=uint16(db)
*_u16(a,uint32(b)+4)=uint16(dc)
dd=db
b4:hy=int32(*_u16(a,uint32(b)+6))
if uint32(hy)<uint32(dd){goto b5
}
b6:hz=int32(*_u16(a,uint32(b)+6))
hA=int32(*_u16(a,uint32(b)+4))
if uint32(hz)<uint32(hA){goto b7
}
b8:j7=int32(*_u16(a,uint32(b)))
a8=16
a9=2
*_i32(a,uint32(l2))=j7<<(uint(a8)%32)|a9
j8=int32(*_u16(a,uint32(b)+2))
*_i32(a,uint32(l2)+8)=j8<<(uint(a8)%32)|a9
j9=int32(*_u16(a,uint32(b)+4))
*_i32(a,uint32(l2)+4)=j9<<(uint(a8)%32)|a9
ka=int32(*_u16(a,uint32(b)+6))
*_i32(a,uint32(l2)+12)=ka<<(uint(a8)%32)|a9
t=4
goto a
K:hu=int32(*_u16(a,uint32(b)+6))
hv=int32(*_u16(a,uint32(b)+4))
if uint32(hu)<uint32(hv){goto b9
}
ca:jZ=int32(*_u16(a,uint32(b)))
B=16
a7=1
*_i32(a,uint32(l2))=jZ<<(uint(B)%32)|a7
j0=int32(*_u16(a,uint32(b)+2))
hw=2
*_i32(a,uint32(l2)+4)=j0<<(uint(B)%32)|hw
j1=int32(*_u16(a,uint32(b)))
*_i32(a,uint32(l2)+8)=j1<<(uint(B)%32)|a7
j2=int32(*_u16(a,uint32(b)+4))
hx=3
*_i32(a,uint32(l2)+12)=j2<<(uint(B)%32)|hx
j3=int32(*_u16(a,uint32(b)))
*_i32(a,uint32(l2)+16)=j3<<(uint(B)%32)|a7
j4=int32(*_u16(a,uint32(b)+2))
*_i32(a,uint32(l2)+20)=j4<<(uint(B)%32)|hw
j5=int32(*_u16(a,uint32(b)))
*_i32(a,uint32(l2)+24)=j5<<(uint(B)%32)|a7
j6=int32(*_u16(a,uint32(b)+6))
*_i32(a,uint32(l2)+28)=j6<<(uint(B)%32)|hx
t=8
goto a
J:c7=int32(*_u16(a,uint32(b)+2))
c8=int32(*_u16(a,uint32(b)))
if uint32(c8)<=uint32(c7){goto cb
}
*_u16(a,uint32(b))=uint16(c7)
*_u16(a,uint32(b)+2)=uint16(c8)
a6=c7
cc:c9=int32(*_u16(a,uint32(b)+4))
if uint32(a6)<=uint32(c9){goto cd
}
*_u16(a,uint32(b))=uint16(c9)
*_u16(a,uint32(b)+4)=uint16(a6)
da=c9
ce:ht=int32(*_u16(a,uint32(b)+6))
if uint32(da)<=uint32(ht){goto y
}
*_u16(a,uint32(b))=uint16(ht)
*_u16(a,uint32(b)+6)=uint16(da)
goto y
I:jV=int32(*_u16(a,uint32(b)))
hl=16
hm=1
*_i32(a,uint32(l2))=jV<<(uint(hl)%32)|hm
jW=int32(*_u16(a,uint32(b)))
*_i32(a,uint32(l2)+8)=jW<<(uint(hl)%32)|hm
hn=int32(*_u16(a,uint32(b)+4))
ho=int32(*_u16(a,uint32(b)+2))
if uint32(ho)<uint32(hn){goto cf
}
hr=16
hs=2
*_i32(a,uint32(l2)+4)=hn<<(uint(hr)%32)|hs
jY=int32(*_u16(a,uint32(b)+2))
*_i32(a,uint32(l2)+12)=jY<<(uint(hr)%32)|hs
t=4
goto a
H:hf=int32(*_u16(a,uint32(b)+2))
hg=int32(*_u16(a,uint32(b)))
if uint32(hg)<uint32(hf){goto cg
}
hj=16
hk=1
*_i32(a,uint32(l2))=hf<<(uint(hj)%32)|hk
jU=int32(*_u16(a,uint32(b)))
*_i32(a,uint32(l2)+4)=jU<<(uint(hj)%32)|hk
t=2
goto a
G:jS=int32(*_u16(a,uint32(b)))
*_i32(a,uint32(l2))=jS<<16
t=he
goto a
cg:hh=16
hi=1
*_i32(a,uint32(l2))=hg<<(uint(hh)%32)|hi
jT=int32(*_u16(a,uint32(b)+2))
*_i32(a,uint32(l2)+4)=jT<<(uint(hh)%32)|hi
t=2
goto a
cf:hp=16
hq=2
*_i32(a,uint32(l2)+4)=ho<<(uint(hp)%32)|hq
jX=int32(*_u16(a,uint32(b)+4))
*_i32(a,uint32(l2)+12)=jX<<(uint(hp)%32)|hq
t=4
goto a
cb:a6=c8
goto cc
cd:da=a6
goto ce
b9: *_u16(a,uint32(b)+4)=uint16(hu)
*_u16(a,uint32(b)+6)=uint16(hv)
goto ca
b3:dd=dc
goto b4
b5: *_u16(a,uint32(b)+2)=uint16(hy)
*_u16(a,uint32(b)+6)=uint16(dd)
goto b6
b7: *_u16(a,uint32(b)+4)=uint16(hz)
*_u16(a,uint32(b)+6)=uint16(hA)
goto b8
L:de=t
ch:df=de<<2
if df!=0{goto ci
}
cj:hB=de<<1
if hB!=256{de=hB
goto ch
}
goto M
ci:base.MemoryCopy(m,l2+df,l2,df)
goto cj
N: *_i32(a,uint32(l3))=256
goto O
}
func Fn27498(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var C,rJ,b,d,rK,rL,rM,bQ,f,rN,rO,hO,rP,rQ,hP,hQ int32
var hR,ak,bR,bS,rR,bT,hS,rS,rT,hT,rU,rV,hU,rW,rX,rY int32
var bU,hV,hW,rZ,r0,r1,r2,r3,r4,r5,r6,r7,bV,hX,hY,hZ int32
var al,h0,bW,bX,r8,bY,h1,r9,sa,h2,sb,sc,h3,sd,se,sf int32
var bZ,h4,h5,h6,am,h7,b0,b1,sg,b2,h8,sh,si,h9,sj,sk int32
var ia,sl,sm,sn,so,sp,sq,sr,ss,ib,an,ic,b3,b4,st,b5 int32
var id,su,sv,ie,sw,sx,ig,sy,sz,sA,sB,ih,ao,ii,b6,b7 int32
var sC,b8,ij,sD,sE,ik,sF,sG,il,sH,sI,im,ap,in,b9,ca int32
var sJ,cb,io,sK,sL,ip,sM,sN,iq,sO,sP,sQ,ir,aq,is,cc int32
var cd,sR,ce,it,sS,sT,iu,sU,sV,iv,sW,sX,sY,sZ,iw,ar int32
var ix,cf,cg,s0,ch,iy,s1,s2,iz,s3,s4,iA,s5,s6,s7,s8 int32
var s9,ta,ci,iB,iC,tb,tc,td,te,tf,tg,iD,th,ti,tj,tk int32
var tl,as,iE,at,cj,ck,tm,cl,iF,tn,to,iG,tp,tq,iH,tr int32
var ts,au,tt,tu,tv,cm,iI,iJ,tw,tx,ty,cn,iK,iL,k,tz int32
var iM,av,tA,iN,co,cp,tB,cq,iO,tC,tD,iP,tE,tF,iQ,tG int32
var tH,tI,tJ,cr,D,cs,ct,tK,tL,cu,tM,tN,tO,tP,cv,iR int32
var iS,tQ,iT,tR,tS,iU,cw,iV,tT,iW,tU,cx,iX,iY,tV,aw int32
var cy,tW,cz,tX,tY,ax,tZ,t0,t1,cA,iZ,i0,t2,ay,az,t3 int32
var t4,t5,t6,t7,t8,t9,ua,ub,uc,ud,ue,uf,i1,ug,i2,uh int32
var ui,uj,E,h,i3,uk,ul,um,cB,F,i4,un,i5,i6,i7,uo int32
var cC,i8,i9,up,G,ja,jb,jc,cD,jd,uq,cE,H,aA,ur,je int32
var aB,cF,cG,us,cH,jf,ut,uu,jg,uv,uw,jh,ux,uy,uz,ji int32
var uA,cI,jj,jk,uB,cJ,jl,jm,cK,uC,cL,cM,uD,uE,aC,r int32
var uF,jn,uG,uH,uI,uJ,uK,jo,cN,jp,jq,uL,cO,uM,jr,uN int32
var uO,uP,cP,js,jt,uQ,uR,cQ,ju,jv,uS,aD,jw,jx,jy,uT int32
var l,jz,uU,uV,uW,uX,jA,uY,uZ,u0,u1,jB,I,jC,aE,cR int32
var cS,u2,cT,jD,u3,u4,jE,u5,u6,jF,u7,u8,cU,u9,va,vb int32
var vc,vd,ve,vf,jG,aF,jH,cV,cW,vg,cX,jI,vh,vi,jJ,vj int32
var vk,jK,vl,vm,jL,aG,jM,cY,cZ,c0,vn,c1,jN,vo,vp,jO int32
var vq,vr,jP,vs,vt,c2,jQ,jR,jS,aH,jT,c3,c4,vu,c5,jU int32
var vv,vw,jV,vx,vy,jW,vz,vA,vB,jX,vC,vD,vE,jY,jZ,c6 int32
var c7,vF,c8,j0,vG,vH,j1,vI,vJ,j2,vK,vL,vM,vN,j3,aI int32
var vO,j4,j5,c9,da,vP,db,j6,vQ,vR,j7,vS,vT,j8,vU,vV int32
var dc,vW,vX,dd,j9,aJ,ka,de,df,vY,dg,kb,vZ,v0,kc,v1 int32
var v2,kd,v3,v4,v5,v6,v7,dh,ke,aK,di,dj,v8,dk,kf,v9 int32
var wa,kg,wb,wc,kh,wd,we,wf,wg,ki,aL,kj,dl,dm,wh,dn int32
var kk,wi,wj,kl,wk,wl,km,wm,wn,wo,wp,do,kn,aM,dp,dq int32
var wq,dr,ko,wr,ws,kp,wt,wu,kq,wv,ww,wx,wy,kr,aN,ks int32
var ds,dt,wz,du,kt,wA,wB,ku,wC,wD,kv,wE,wF,kw,kx,aO int32
var aP,aQ,wG,aR,aS,dv,ky,wH,dw,kz,J,wI,wJ,dx,dy,dz int32
var kA,dA,kB,dB,dC,kC,K,wK,wL,kD,dD,dE,kE,dF,kF,dG int32
var L,wM,wN,wO,wP,dH,kG,kH,dI,kI,kJ,kK,kL,wQ,kM,wR int32
var dJ,kN,kO,dK,kP,kQ,wS,wT,wU,aT,dL,kR,aU,dM,dN,wV int32
var dO,kS,wW,wX,kT,wY,wZ,kU,w0,w1,w2,dP,dQ,kV,dR,kW int32
var dS,kX,kY,aV,kZ,dT,dU,w3,dV,k0,w4,w5,k1,w6,w7,k2 int32
var w8,w9,xa,xb,dW,k3,k4,xc,dX,k5,k6,xd,dY,k7,k8,k9 int32
var aW,la,dZ,d0,xe,d1,lb,xf,xg,lc,xh,xi,ld,xj,xk,xl int32
var xm,le,aX,lf,d2,d3,xn,d4,lg,xo,xp,lh,xq,xr,li,xs int32
var xt,xu,lj,aY,lk,d5,d6,xv,d7,ll,xw,xx,lm,xy,xz,ln int32
var xA,xB,lo,aZ,lp,d8,d9,xC,ea,lq,xD,xE,lr,xF,xG,ls int32
var xH,xI,xJ,eb,a0,ec,s,ed,ee,a1,xK,xL,a2,ef,eg,xM int32
var eh,lt,xN,xO,lu,xP,xQ,lv,xR,xS,N,lw,ei,lx,O,ej int32
var xT,ek,ly,lz,el,n,xU,lA,a3,lB,em,en,xV,eo,lC,xW int32
var xX,lD,xY,xZ,lE,x0,x1,x2,x3,ep,lF,lG,x4,x5,lH,a4 int32
var lI,eq,er,x6,es,lJ,x7,x8,lK,x9,ya,lL,yb,yc,yd,ye int32
var et,lM,lN,lO,a5,lP,eu,ev,yf,ew,lQ,yg,yh,lR,yi,yj int32
var lS,yk,yl,ym,yn,lT,yo,lU,lV,ex,ey,yp,lW,yq,yr,ys int32
var yt,yu,yv,ez,lX,lY,yw,eA,lZ,l5,yx,yy,yz,eB,l6,l7 int32
var yA,eC,l8,l9,yB,eD,ma,mb,mc,a6,md,eE,eF,yC,eG,me int32
var yD,yE,mf,yF,yG,mg,yH,yI,yJ,yK,eH,eI,mh,yL,t,yM int32
var yN,eJ,P,yO,yP,mi,a7,mj,mk,ml,eK,eL,yQ,eM,mm,yR int32
var yS,mn,yT,yU,mo,yV,yW,yX,yY,mp,a8,eN,eO,yZ,eP,mq int32
var y0,y1,mr,y2,y3,ms,y4,y5,eQ,eR,mt,y6,u,y7,y8,Q int32
var mu,R,mv,a9,eS,mw,mx,eT,eU,y9,eV,my,za,zb,mz,zc int32
var zd,mA,ze,zf,mB,ba,eW,mC,mD,eX,eY,zg,eZ,mE,zh,zi int32
var mF,zj,zk,mG,zl,zm,mH,bb,mI,e0,e1,zn,e2,mJ,zo,zp int32
var mK,zq,zr,mL,zs,zt,o,mM,zu,zv,zw,zx,e3,mN,mO,zy int32
var e4,mP,mQ,e5,bc,zz,zA,e6,mR,mS,zB,e7,mT,mU,S,mV int32
var zC,zD,mW,mX,mY,T,bd,p,zE,zF,mZ,be,zG,m0,e8,e9 int32
var zH,fa,m1,zI,zJ,m2,zK,zL,m3,zM,zN,m4,m5,bf,m6,fb int32
var fc,zO,fd,m7,zP,zQ,m8,zR,zS,m9,zT,zU,na,nb,nc,nd int32
var ne,bg,zV,zW,nf,fe,ff,zX,fg,ng,zY,zZ,nh,z0,z1,ni int32
var z2,z3,U,nj,nk,bh,nl,fh,fi,z4,fj,nm,z5,z6,nn,z7 int32
var z8,no,z9,Aa,np,bi,nq,fk,fl,Ab,fm,nr,Ac,Ad,ns,Ae int32
var Af,nt,Ag,Ah,nu,nv,i,Ai,nw,bj,Aj,nx,fn,fo,Ak,fp int32
var ny,Al,Am,nz,An,Ao,nA,Ap,Aq,Ar,nB,bk,As,nC,fq,fr int32
var At,fs,nD,Au,Av,nE,Aw,Ax,nF,Ay,Az,AA,nG,bl,nH,ft int32
var fu,AB,fv,nI,AC,AD,nJ,AE,AF,nK,AG,AH,AI,AJ,AK,AL int32
var nL,bm,nM,fw,fx,AM,fy,nN,AN,AO,nO,AP,AQ,nP,AR,AS int32
var nQ,bn,nR,fz,fA,AT,fB,nS,AU,AV,nT,AW,AX,nU,AY,AZ int32
var A0,V,nV,nW,fC,nX,bo,q,g,nY,nZ,fD,fE,A1,fF,n0 int32
var A2,A3,n1,A4,A5,n2,A6,A7,j,n3,bp,fG,fH,fI,A8,fJ int32
var n4,A9,Ba,n5,Bb,Bc,n6,Bd,Be,n7,bq,n8,fK,fL,Bf,fM int32
var n9,Bg,Bh,oa,Bi,Bj,ob,Bk,Bl,W,Bm,fN,oc,Bn,od,oe int32
var fO,of,og,Bo,oh,oi,Bp,X,oj,br,v,ok,bs,fP,fQ,fR int32
var fS,ol,om,on,fT,Bq,Y,Br,fU,Bs,oo,op,fV,oq,or,Bt int32
var os,ot,Bu,Z,ou,bt,w,ov,bu,fW,fX,fY,fZ,ow,ox,oy int32
var f0,Bv,aa,Bw,f1,Bx,oz,oA,f2,oB,oC,By,oD,oE,Bz,ab int32
var oF,bv,x,oG,bw,f3,f4,f5,f6,oH,oI,oJ,f7,BA,ac,BB int32
var f8,oK,BC,oL,oM,f9,oN,oO,BD,oP,oQ,BE,ad,oR,bx,y int32
var oS,by,ga,gb,gc,gd,oT,oU,oV,ge,BF,ae,bz,BG,af,BH int32
var ag,BI,bA,oW,oX,oY,oZ,o0,o1,o2,o3,BJ,o4,o5,BK,ah int32
var o6,bB,z,o7,bC,gf,gg,gh,gi,o8,o9,pa,gj,BL,ai,BM int32
var BN,bD,pb,pc,pd,pe,pf,pg,ph,pi,BO,pj,pk,BP,aj,pl int32
var bE,A,pm,bF,gk,gl,gm,gn,pn,po,pp,gp,BQ,pq,pr,BR int32
var BS,BT,ps,bG,c,pt,gq,gr,BU,gs,pu,BV,BW,pv,BX,BY int32
var pw,BZ,B0,B1,B2,gt,px,py,B3,pz,bH,pA,gu,gv,B4,gw int32
var pB,B5,B6,pC,B7,B8,pD,B9,Ca,Cb,bI,pE,gx,e,Cc,Cd int32
var Ce,pF,Cf,pG,gy,gz,gA,pH,pI,pJ,gB,pK,gC,pL,Cg,pM int32
var gD,gE,gF,pN,pO,pP,gG,pQ,gH,pR,Ch,pS,gI,gJ,gK,pT int32
var pU,pV,gL,pW,gM,Ci,Cj,gN,Ck,B,gO,gP,gQ,pX,pY,pZ int32
var gR,p0,gS,gT,gU,gV,p1,p2,p3,gW,p4,gX,gY,gZ,g0,p5 int32
var p6,p7,g1,p8,g2,Cl,Cm,Cn,Co,Cp,Cq,Cr,Cs,Ct,Cu,Cv int32
var Cw,Cx,Cy,Cz,CA,CB,CC,CD,CE,CF,CG,CH,CI,p9,g3,qa int32
var qb,CJ,g4,qc,qd,g5,bJ,CK,CL,CM,qe,bK,qf,g6,g7,CN int32
var g8,qg,CO,CP,qh,CQ,CR,qi,CS,CT,g9,CU,CV,CW,CX,CY int32
var CZ,ha,qj,qk,hb,bL,C0,C1,hc,ql,qm,hd,bM,C2,qn,C3 int32
var he,qo,qp,qq,C4,hf,qr,qs,qt,C5,hg,qu,qv,qw,C6,hh int32
var qx,qy,qz,C7,hi,qA,qB,qC,C8,hj,qD,qE,qF,C9,hk,qG int32
var qH,Da,hl,qI,qJ,qK,qL,bN,qM,qN,qO,hm,hn,qP,Db,ho int32
var qQ,qR,qS,qT,Dc,Dd,qU,qV,qW,hp,hq,qX,De,hr,qY,qZ int32
var Df,Dg,q0,q1,q2,hs,ht,q3,Dh,hu,q4,q5,Di,hv,q6,q7 int32
var Dj,hw,q8,q9,Dk,ra,Dl,hx,rb,rc,rd,Dm,hy,re,rf,Dn int32
var hz,rg,rh,Do,ri,Dp,hA,rj,rk,rl,Dq,hB,rm,rn,Dr,hC int32
var ro,rp,rq,bO,rr,hD,hE,Ds,hF,rs,Dt,Du,rt,Dv,Dw,ru int32
var Dx,Dy,rv,bP,rw,hG,hH,Dz,hI,rx,DA,DB,ry,DC,DD,rz int32
var DE,DF,DG,DH,rA,rB,hJ,rC,rD,DI,DJ,hK,rE,rF,hL,rG int32
var rH,hM,DK,rI int32
var hN,DL,DM,DN,DO int64
_=BG
C=0
rJ=m.G0
b=rJ-80
m.G0=b
*_i32(a,uint32(b)+12)=C
*_i32(a,uint32(b)+8)=l3
d= *_i32(a,uint32(l0)+uint32(_consts[62]))
rK=int32(*_u8(a,uint32(l0)+uint32(_consts[63])))
if rK!=1{bQ=C
goto F
}
rL= *_i32(a,uint32(d)+40)
if rL==0{bQ=C
goto F
}
rM= *_i32(a,uint32(d)+52)
bQ=base.B2i32(rM==0)
F:f=l0+243744
*_i32(a,uint32(l0)+uint32(_consts[64]))=bQ
rN=int32(*_u8(a,uint32(d)+58))
if rN!=0{goto o
}
rO= *_i32(a,uint32(l0)+uint32(_consts[65]))
if rO==0{goto ak
}
hO=1
rP=int32(*_u8(a,uint32(l0)+uint32(_consts[66])))
if rP==hO{goto al
}
hP=hO
am:hQ=hP
an:if hQ!=0{goto ao
}
hZ=8
al=b+hZ
h0=0
bW= *_i32(a,uint32(al)+4)
bX=base.I32_div_s(bW,hZ)
r8= *_i32(a,uint32(al))
bY=bX+r8
h1=bW-bX<<3
if h1==h0{goto ap
}
sa=int32(*_u8(a,uint32(bY)))
h2=7-h1
sb=sa&base.I32_rotl(int32(-2),h2)
*_u8(a,uint32(bY))=uint8(sb)
sc= *_i32(a,uint32(al))
h3=sc+bX
sd=int32(*_u8(a,uint32(h3)))
se=int32(int64(sd)|int64(h0<<(uint(h2)%32)))
*_u8(a,uint32(h3))=uint8(se)
aq: *_i32(a,uint32(al)+4)=bW+1
sf=int32(*_u8(a,uint32(l0)+uint32(_consts[67])))
bZ=2
ar:if 0<bZ{goto as
}
h6=8
am=b+h6
h7= *_i32(a,uint32(l0)+uint32(_consts[68]))
b0= *_i32(a,uint32(am)+4)
b1=base.I32_div_s(b0,h6)
sg= *_i32(a,uint32(am))
b2=b1+sg
h8=b0-b1<<3
if h8==0{goto at
}
si=int32(*_u8(a,uint32(b2)))
h9=7-h8
sj=si&base.I32_rotl(int32(-2),h9)
*_u8(a,uint32(b2))=uint8(sj)
sk= *_i32(a,uint32(am))
ia=sk+b1
sl=int32(*_u8(a,uint32(ia)))
sm=int32(int64(sl)|int64(h7<<(uint(h9)%32)))
*_u8(a,uint32(ia))=uint8(sm)
au: *_i32(a,uint32(am)+4)=b0+1
sn= *_i32(a,uint32(l0)+uint32(_consts[68]))
if sn!=0{goto av
}
ib=8
an=b+ib
ic= *_i32(a,uint32(l0)+uint32(_consts[69]))
b3= *_i32(a,uint32(an)+4)
b4=base.I32_div_s(b3,ib)
st= *_i32(a,uint32(an))
b5=b4+st
id=b3-b4<<3
if id==0{goto aw
}
sv=int32(*_u8(a,uint32(b5)))
ie=7-id
sw=sv&base.I32_rotl(int32(-2),ie)
*_u8(a,uint32(b5))=uint8(sw)
sx= *_i32(a,uint32(an))
ig=sx+b4
sy=int32(*_u8(a,uint32(ig)))
sz=int32(int64(sy)|int64(ic<<(uint(ie)%32)))
*_u8(a,uint32(ig))=uint8(sz)
ax: *_i32(a,uint32(an)+4)=b3+1
p:sA=int32(*_u8(a,uint32(l0)+uint32(_consts[67])))
switch sA{case 0:goto ay
default:case 3:goto o
}
az:ih=8
ao=b+ih
ii=int32(*_u8(a,uint32(l0)+uint32(_consts[66])))
b6= *_i32(a,uint32(ao)+4)
b7=base.I32_div_s(b6,ih)
sC= *_i32(a,uint32(ao))
b8=b7+sC
ij=b6-b7<<3
if ij==0{goto aA
}
sE=int32(*_u8(a,uint32(b8)))
ik=7-ij
sF=sE&base.I32_rotl(int32(-2),ik)
*_u8(a,uint32(b8))=uint8(sF)
sG= *_i32(a,uint32(ao))
il=sG+b7
sH=int32(*_u8(a,uint32(il)))
sI=int32(int64(sH)|int64(ii<<(uint(ik)%32)))
*_u8(a,uint32(il))=uint8(sI)
aB: *_i32(a,uint32(ao)+4)=b6+1
o:im=8
ap=b+im
in=int32(*_u8(a,uint32(l0)+uint32(_consts[70])))
b9= *_i32(a,uint32(ap)+4)
ca=base.I32_div_s(b9,im)
sJ= *_i32(a,uint32(ap))
cb=ca+sJ
io=b9-ca<<3
if io==0{goto aC
}
sL=int32(*_u8(a,uint32(cb)))
ip=7-io
sM=sL&base.I32_rotl(int32(-2),ip)
*_u8(a,uint32(cb))=uint8(sM)
sN= *_i32(a,uint32(ap))
iq=sN+ca
sO=int32(*_u8(a,uint32(iq)))
sP=int32(int64(sO)|int64(in<<(uint(ip)%32)))
*_u8(a,uint32(iq))=uint8(sP)
aD: *_i32(a,uint32(ap)+4)=b9+1
sQ=int32(*_u8(a,uint32(d)+56))
if sQ==2{goto aE
}
aF:sY=int32(*_u8(a,uint32(l0)+uint32(_consts[71])))
if sY!=1{goto G
}
sZ=int32(*_u8(a,uint32(d)+59))
if sZ!=2{goto G
}
iw=8
ar=b+iw
ix=int32(*_u8(a,uint32(l0)+uint32(_consts[72])))
cf= *_i32(a,uint32(ar)+4)
cg=base.I32_div_s(cf,iw)
s0= *_i32(a,uint32(ar))
ch=cg+s0
iy=cf-cg<<3
if iy==0{goto aG
}
s2=int32(*_u8(a,uint32(ch)))
iz=7-iy
s3=s2&base.I32_rotl(int32(-2),iz)
*_u8(a,uint32(ch))=uint8(s3)
s4= *_i32(a,uint32(ar))
iA=s4+cg
s5=int32(*_u8(a,uint32(iA)))
s6=int32(int64(s5)|int64(ix<<(uint(iz)%32)))
*_u8(a,uint32(iA))=uint8(s6)
aH: *_i32(a,uint32(ar)+4)=cf+1
G:s7=int32(*_u8(a,uint32(d)+58))
if s7!=0{k=C
goto q
}
s8=int32(*_u8(a,uint32(d)+16))
if s8!=0{goto aI
}
aJ:tb= *_i32(a,uint32(l0)+uint32(_consts[73]))
tc= *_i32(a,uint32(d)+8)
if tb<=tc{goto aK
}
aL:tf= *_i32(a,uint32(l0)+uint32(_consts[74]))
Fn26098(m,tf,5,8580210,0)
a=m.M
tg=m.ExcPending
if tg!=0{goto c
}
aM:iD=1
th=int32(*_u8(a,uint32(l0)+uint32(_consts[67])))
if th!=3{goto aN
}
au=iD
aO:tt= *_i32(a,uint32(d)+40)
if tt!=0{goto aP
}
aQ:tw=int32(*_u8(a,uint32(l0)+uint32(_consts[66])))
if tw!=0{k=au
goto q
}
tx=int32(*_u8(a,uint32(l0)+uint32(_consts[67])))
if tx&253==0{k=au
goto q
}
ty= *_i32(a,uint32(l0)+uint32(_consts[75]))
cn=3
aR:if 0<cn{goto aS
}
k=au
q:tz=int32(*_u8(a,uint32(d)+268))
if tz==0{goto r
}
iM=8
av=b+iM
tA= *_i32(a,uint32(l0))
iN=int32(*_u8(a,uint32(tA)+uint32(_consts[76])))
co= *_i32(a,uint32(av)+4)
cp=base.I32_div_s(co,iM)
tB= *_i32(a,uint32(av))
cq=cp+tB
iO=co-cp<<3
if iO==0{goto aT
}
tD=int32(*_u8(a,uint32(cq)))
iP=7-iO
tE=tD&base.I32_rotl(int32(-2),iP)
*_u8(a,uint32(cq))=uint8(tE)
tF= *_i32(a,uint32(av))
iQ=tF+cp
tG=int32(*_u8(a,uint32(iQ)))
tH=int32(int64(tG)|int64(iN<<(uint(iP)%32)))
*_u8(a,uint32(iQ))=uint8(tH)
aU: *_i32(a,uint32(av)+4)=co+1
tI= *_i32(a,uint32(l0))
tJ=int32(*_u8(a,uint32(tI)+uint32(_consts[76])))
if tJ!=1{goto r
}
cr=0
D=l0+243820
cs=d+360
ct=d+116
aV:tK= *_i32(a,uint32(d)+112)
if tK<cr{goto r
}
tL= *_i32(a,uint32(cs))
if tL==0{goto i
}
cu= *_i32(a,uint32(ct))
if cu!=0{goto aW
}
aX:tO= *_i32(a,uint32(D))
tP= *_i32(a,uint32(d)+280)
cv=tP
aY:if 0<cv{goto aZ
}
tQ= *_i32(a,uint32(D))
iT=tQ+1
*_i32(a,uint32(D))=iT
if iT!=0{goto i
}
tR= *_i32(a,uint32(l0)+uint32(_consts[74]))
Fn26098(m,tR,5,9025876,0)
a=m.M
tS=m.ExcPending
if tS!=0{goto c
}
i:iU=4
cr=cr+1
D=D+iU
cs=cs+48
ct=ct+iU
goto aV
e:if l4!=0{goto a0
}
a1:rI= *_i32(a,uint32(b+8)+4)
m.G0=b+80
return int32(uint32(rI)>>3)+base.B2i32(rI&7!=0)
ak:hQ=0
goto an
al:rQ=int32(*_u8(a,uint32(l0)+uint32(_consts[67])))
hP=base.B2i32(rQ==0)
goto am
ao:hR=8
ak=b+hR
bR= *_i32(a,uint32(ak)+4)
bS=base.I32_div_s(bR,hR)
rR= *_i32(a,uint32(ak))
bT=bS+rR
hS=bR-bS<<3
if hS==0{goto a2
}
rT=int32(*_u8(a,uint32(bT)))
hT=7-hS
rU=rT&base.I32_rotl(int32(-2),hT)
*_u8(a,uint32(bT))=uint8(rU)
rV= *_i32(a,uint32(ak))
hU=rV+bS
rW=int32(*_u8(a,uint32(hU)))
rX=int32(int64(rW)|int64(int32(1)<<(uint(hT)%32)))
*_u8(a,uint32(hU))=uint8(rX)
a3: *_i32(a,uint32(ak)+4)=bR+1
rY= *_i32(a,uint32(l0)+uint32(_consts[77]))
bU=3
a4:if 0<bU{goto a5
}
rZ=int32(*_u8(a,uint32(d)+268))
if rZ==0{goto a6
}
r0= *_i32(a,uint32(d)+260)
if r0==0{r1= *_i32(a,uint32(l0)+uint32(_consts[78]))
r2= *_i32(a,uint32(l0)+uint32(_consts[62]))
r3= *_i32(a,uint32(r2)+284)
Fn27476(m,b+8,r1,r3)
a=m.M
}
a6:r4=int32(*_u8(a,uint32(d)+16))
if r4==0{goto e
}
r5= *_i32(a,uint32(l0)+uint32(_consts[77]))
r6= *_i32(a,uint32(l0+r5<<2)+uint32(_consts[79]))
r7= *_i32(a,uint32(d)+20)
bV=r7
a7:if 0<bV{goto a8
}
goto e
a2:rS=128
*_u8(a,uint32(bT))=uint8(rS)
goto a3
a5:hV=1
hW=bU-hV
Fn27475(m,b+8,int32(uint32(rY)>>(uint(hW)%32))&hV)
a=m.M
bU=hW
goto a4
a8:hX=1
hY=bV-hX
Fn27475(m,b+8,int32(uint32(r6)>>(uint(hY)%32))&hX)
a=m.M
bV=hY
goto a7
ap:r9=0
*_u8(a,uint32(bY))=uint8(r9)
goto aq
as:h4=1
h5=bZ-h4
Fn27475(m,b+8,int32(uint32(sf)>>(uint(h5)%32))&h4)
a=m.M
bZ=h5
goto ar
at:sh=h7<<7
*_u8(a,uint32(b2))=uint8(sh)
goto au
av:so=int32(*_u8(a,uint32(d)+268))
if so==0{goto p
}
sp= *_i32(a,uint32(d)+260)
if sp!=0{goto p
}
sq= *_i32(a,uint32(l0)+uint32(_consts[78]))
sr= *_i32(a,uint32(l0)+uint32(_consts[62]))
ss= *_i32(a,uint32(sr)+284)
Fn27476(m,b+8,sq,ss)
a=m.M
goto p
aw:su=ic<<7
*_u8(a,uint32(b5))=uint8(su)
goto ax
ay:sB= *_i32(a,uint32(l0)+uint32(_consts[68]))
if sB!=0{goto o
}
goto az
aA:sD=ii<<7
*_u8(a,uint32(b8))=uint8(sD)
goto aB
aC:sK=in<<7
*_u8(a,uint32(cb))=uint8(sK)
goto aD
aE:ir=8
aq=b+ir
is=int32(*_u8(a,uint32(l0)+uint32(_consts[71])))
cc= *_i32(a,uint32(aq)+4)
cd=base.I32_div_s(cc,ir)
sR= *_i32(a,uint32(aq))
ce=cd+sR
it=cc-cd<<3
if it==0{goto a9
}
sT=int32(*_u8(a,uint32(ce)))
iu=7-it
sU=sT&base.I32_rotl(int32(-2),iu)
*_u8(a,uint32(ce))=uint8(sU)
sV= *_i32(a,uint32(aq))
iv=sV+cd
sW=int32(*_u8(a,uint32(iv)))
sX=int32(int64(sW)|int64(is<<(uint(iu)%32)))
*_u8(a,uint32(iv))=uint8(sX)
ba: *_i32(a,uint32(aq)+4)=cc+1
goto aF
a9:sS=is<<7
*_u8(a,uint32(ce))=uint8(sS)
goto ba
aG:s1=ix<<7
*_u8(a,uint32(ch))=uint8(s1)
goto aH
aI:s9= *_i32(a,uint32(l0)+uint32(_consts[80]))
ta= *_i32(a,uint32(d)+20)
ci=ta
bb:if!(0<ci){goto aJ
}
iB=1
iC=ci-iB
Fn27475(m,b+8,int32(uint32(s9)>>(uint(iC)%32))&iB)
a=m.M
ci=iC
goto bb
aK:td= *_i32(a,uint32(l0)+uint32(_consts[81]))
te= *_i32(a,uint32(d)+12)
if td<=te{goto aM
}
goto aL
c:return 0
aN:ti= *_i32(a,uint32(l0)+uint32(_consts[73]))
tj= *_i32(a,uint32(d)+8)
if ti==tj{goto bc
}
as=iD
bd:iE=8
at=b+iE
cj= *_i32(a,uint32(at)+4)
ck=base.I32_div_s(cj,iE)
tm= *_i32(a,uint32(at))
cl=ck+tm
iF=cj-ck<<3
if iF==0{goto be
}
to=int32(*_u8(a,uint32(cl)))
iG=7-iF
tp=to&base.I32_rotl(int32(-2),iG)
*_u8(a,uint32(cl))=uint8(tp)
tq= *_i32(a,uint32(at))
iH=tq+ck
tr=int32(*_u8(a,uint32(iH)))
ts=int32(int64(tr)|int64(as<<(uint(iG)%32)))
*_u8(a,uint32(iH))=uint8(ts)
bf: *_i32(a,uint32(at)+4)=cj+1
au=as
goto aO
bc:tk= *_i32(a,uint32(l0)+uint32(_consts[81]))
tl= *_i32(a,uint32(d)+12)
as=base.B2i32(tk!=tl)
goto bd
be:tn=as<<7
*_u8(a,uint32(cl))=uint8(tn)
goto bf
aP:tu= *_i32(a,uint32(l0)+uint32(_consts[82]))
tv= *_i32(a,uint32(d)+44)
cm=tv+1
bg:if!(0<cm){goto aQ
}
iI=1
iJ=cm-iI
Fn27475(m,b+8,int32(uint32(tu)>>(uint(iJ)%32))&iI)
a=m.M
cm=iJ
goto bg
aS:iK=1
iL=cn-iK
Fn27475(m,b+8,int32(uint32(ty)>>(uint(iL)%32))&iK)
a=m.M
cn=iL
goto aR
r:cw=int32(*_u8(a,uint32(l0)+uint32(_consts[67])))
if cw==0{goto bh
}
if 2<uint32(cw){aw=cw
goto bi
}
bj:iW=8
tU= *_i32(a,uint32(l0)+uint32(_consts[83]))
cx=iW
bk:if 0<cx{goto bl
}
tV=int32(*_u8(a,uint32(l0)+uint32(_consts[67])))
aw=tV
bi:if aw&253!=0{cz=aw
goto bm
}
cy=aw
bn:tW= *_i32(a,uint32(l0)+uint32(_consts[83]))
if tW==255{ay=cy
goto s
}
cz=cy
bm:tX=int32(*_u8(a,uint32(l0)+uint32(_consts[66])))
if tX!=1{ay=cz
goto s
}
tY= *_i32(a,uint32(d)+40)
if tY==0{ay=cz
goto s
}
ax=0
bo:if ax!=32{goto bp
}
t2=int32(*_u8(a,uint32(l0)+uint32(_consts[67])))
ay=t2
s:az=b+8
switch ay&255{case 0:goto bq
case 1,3:goto br
case 2:goto bs
default:}
b:vM=int32(*_u8(a,uint32(d)+58))
if vM!=0{goto H
}
vN=int32(*_u8(a,uint32(l0)+uint32(_consts[70])))
if vN!=0{goto H
}
j3=8
aI=b+j3
vO=int32(*_u8(a,uint32(l0)+uint32(_consts[84])))
j4=0
j5=base.B2i32(vO==j4)
c9= *_i32(a,uint32(aI)+4)
da=base.I32_div_s(c9,j3)
vP= *_i32(a,uint32(aI))
db=da+vP
j6=c9-da<<3
if j6==j4{goto bt
}
vR=int32(*_u8(a,uint32(db)))
j7=7-j6
vS=vR&base.I32_rotl(int32(-2),j7)
*_u8(a,uint32(db))=uint8(vS)
vT= *_i32(a,uint32(aI))
j8=vT+da
vU=int32(*_u8(a,uint32(j8)))
vV=int32(int64(vU)|int64(j5<<(uint(j7)%32)))
*_u8(a,uint32(j8))=uint8(vV)
bu: *_i32(a,uint32(aI)+4)=c9+1
H:dc= *_i32(a,uint32(l0)+uint32(_consts[85]))
vW= *_i32(a,uint32(l0)+uint32(_consts[86]))
vX= *_i32(a,uint32(l0)+uint32(_consts[62]))
dd= *_i32(a,uint32(vX)+36)
j9=8
aJ=b+j9
ka= *_i32(a,uint32(l0)+uint32(_consts[87]))
de= *_i32(a,uint32(aJ)+4)
df=base.I32_div_s(de,j9)
vY= *_i32(a,uint32(aJ))
dg=df+vY
kb=de-df<<3
if kb==0{goto bv
}
v0=int32(*_u8(a,uint32(dg)))
kc=7-kb
v1=v0&base.I32_rotl(int32(-2),kc)
*_u8(a,uint32(dg))=uint8(v1)
v2= *_i32(a,uint32(aJ))
kd=v2+df
v3=int32(*_u8(a,uint32(kd)))
v4=int32(int64(v3)|int64(ka<<(uint(kc)%32)))
*_u8(a,uint32(kd))=uint8(v4)
bw: *_i32(a,uint32(aJ)+4)=de+1
v5= *_i32(a,uint32(l0)+uint32(_consts[87]))
if v5!=0{goto bx
}
kw= -1
kx=int32(int64(kw<<(uint(dd)%32))^int64(kw))
aO=l0+259124
aP=(dc+kx)>>(uint(dd)%32)
aQ=0
by:wG= *_i32(a,uint32(l0)+uint32(_consts[88]))
if wG<=aQ{goto bz
}
dC=b+8
kC= *_i32(a,uint32(l0)+uint32(_consts[89]))
if aP<kC{goto bA
}
K=kC
bB:wK= *_i32(a,uint32(aO))
wL= *_i32(a,uint32(aO-4))
kD=wK-wL
dD=kD-1
if K!=0{goto bC
}
I:aO=aO+4
aP=aP-kD
aQ=aQ+1
goto by
aT:tC=iN<<7
*_u8(a,uint32(cq))=uint8(tC)
goto aU
aW:tM= *_i32(a,uint32(l0)+uint32(_consts[90]))
if int32(uint32(cu)>>(uint(tM)%32))&1==0{goto i
}
tN= *_i32(a,uint32(l0)+uint32(_consts[91]))
if int32(uint32(cu)>>(uint(tN+8)%32))&1==0{goto i
}
goto aX
aZ:iR=1
iS=cv-iR
Fn27475(m,b+8,int32(uint32(tO)>>(uint(iS)%32))&iR)
a=m.M
cv=iS
goto aY
bh:iV=0
tT= *_i32(a,uint32(l0)+uint32(_consts[68]))
if tT==iV{goto bj
}
cy=iV
goto bn
bl:iX=1
iY=cx-iX
Fn27475(m,b+iW,int32(uint32(tU)>>(uint(iY)%32))&iX)
a=m.M
cx=iY
goto bk
bp:tZ= *_i32(a,uint32(l0+244140+ax))
t0= *_i32(a,uint32(tZ)+4)
t1= *_i32(a,uint32(d)+44)
cA=t1+1
bD:if!(0<cA){ax=ax+4
goto bo
}
iZ=1
i0=cA-iZ
Fn27475(m,b+8,int32(uint32(t0)>>(uint(i0)%32))&iZ)
a=m.M
cA=i0
goto bD
J:jZ=int32(*_u8(a,uint32(jY+l0)))
c6= *_i32(a,uint32(az)+4)
c7=base.I32_div_s(c6,int32(8))
vF= *_i32(a,uint32(az))
c8=c7+vF
j0=c6-c7<<3
if j0==0{goto bE
}
vH=int32(*_u8(a,uint32(c8)))
j1=7-j0
vI=vH&base.I32_rotl(int32(-2),j1)
*_u8(a,uint32(c8))=uint8(vI)
vJ= *_i32(a,uint32(az))
j2=vJ+c7
vK=int32(*_u8(a,uint32(j2)))
vL=int32(int64(vK)|int64(jZ<<(uint(j1)%32)))
*_u8(a,uint32(j2))=uint8(vL)
bF: *_i32(a,uint32(az)+4)=c6+1
goto b
K:jY=244188
goto J
br:ub= *_i32(a,uint32(l0)+uint32(_consts[64]))
if ub==0{goto bG
}
uc=int32(*_u8(a,uint32(l0)+uint32(_consts[63])))
if uc==1{goto bH
}
*_i32(a,uint32(b)+72)=0
hN=0
*_i64(a,uint32(b)+64)=hN
*_i64(a,uint32(b)+56)=hN
*_i64(a,uint32(b)+48)=hN
E=1
h=C
bI:if E==8{goto bJ
}
i8=0
if 7<uint32((E-1)&255){G=i8
goto L
}
i9= *_i32(a,uint32(f+E<<2+216))
if i9== -1{G=i8
goto L
}
up= *_i32(a,uint32(f+i9<<2+396))
G=up
L:if G==0{cE=h
goto M
}
ja=0
if ja<h{goto bK
}
jb=ja
bL:jc=jb+1
cD=b+48
bM:jd=jc-1
if jd!=0{goto bN
}
*_i32(a,uint32(b+48+h<<2))=G
cE=h+1
M:E=E+1
h=cE
goto bI
bs:Fn27501(m,f,k,b+8)
a=m.M
t7=m.ExcPending
if t7!=0{goto c
}
t8=int32(*_u8(a,uint32(l0)+uint32(_consts[71])))
if t8!=1{goto b
}
t9= *_i32(a,uint32(l0)+uint32(_consts[92]))
ua= *_i32(a,uint32(l0)+uint32(_consts[73]))
if t9==ua{goto K
}
goto b
bq:Fn27501(m,f,k,b+8)
a=m.M
t3=m.ExcPending
if t3!=0{goto c
}
t4=int32(*_u8(a,uint32(l0)+uint32(_consts[71])))
if t4!=1{goto b
}
t5= *_i32(a,uint32(l0)+uint32(_consts[92]))
t6= *_i32(a,uint32(l0)+uint32(_consts[73]))
if t5!=t6{goto b
}
goto K
N:ur= *_i32(a,uint32(d)+40)
if ur!=0{goto bO
}
ji=aA
bP:if ji!=0{goto bQ
}
bR:cK= *_i32(a,uint32(l0))
uC= *_i32(a,uint32(cK)+uint32(_consts[93]))
if uC==0{aC= -1
goto O
}
cL=0
bS:cM=cL+4
if cM==32{aC= -1
goto O
}
uD= *_i32(a,uint32(cL+cK)+uint32(_consts[94]))
if uD!=1{cL=cM
goto bS
}
uE= *_i32(a,uint32(cM+cK)+uint32(_consts[95]))
aC=uE
O:r=243964
bT:if r!=243992{goto bU
}
if k==0{goto P
}
uS=int32(*_u8(a,uint32(l0)+uint32(_consts[66])))
if uS&1!=0{goto P
}
aD=1
bV:if 7<uint32(aD&255){goto bW
}
jw=base.I32_extend8_s(aD)
jx=0
if 7<uint32((jw-1)&255){l=jx
goto Q
}
jy= *_i32(a,uint32(f+jw<<2+216))
if jy== -1{l=jx
goto Q
}
uT= *_i32(a,uint32(f+jy<<2+396))
l=uT
Q:if l==0{goto bX
}
jz=0
uU= *_i32(a,uint32(l0)+uint32(_consts[73]))
uV= *_i32(a,uint32(l)+1244)
if uU==uV{goto bY
}
jA=jz
bZ:uY= *_i32(a,uint32(l0)+uint32(_consts[96]))
uZ= *_i32(a,uint32(l)+1356)
if uY!=uZ{I=jz
goto R
}
u0= *_i32(a,uint32(l0)+uint32(_consts[97]))
u1= *_i32(a,uint32(l)+1360)
if u0==u1{goto b0
}
jB=0
b1:I=jB
R:jC=8
aE=b+jC
cR= *_i32(a,uint32(aE)+4)
cS=base.I32_div_s(cR,jC)
u2= *_i32(a,uint32(aE))
cT=cS+u2
jD=cR-cS<<3
if jD==0{goto b2
}
u4=int32(*_u8(a,uint32(cT)))
jE=7-jD
u5=u4&base.I32_rotl(int32(-2),jE)
*_u8(a,uint32(cT))=uint8(u5)
u6= *_i32(a,uint32(aE))
jF=u6+cS
u7=int32(*_u8(a,uint32(jF)))
u8=int32(int64(u7)|int64(I<<(uint(jE)%32)))
*_u8(a,uint32(jF))=uint8(u8)
b3: *_i32(a,uint32(aE)+4)=cR+1
if I==0{aD=aD+1
goto bV
}
cU=b+8
u9= *_i32(a,uint32(l0)+uint32(_consts[62]))
va=int32(*_u8(a,uint32(u9)+66))
if va!=0{goto b4
}
j:vf=int32(*_u8(a,uint32(l0)+uint32(_consts[72])))
if vf==0{goto b5
}
b6:jL=8
aG=b+jL
jM=int32(*_u8(a,uint32(l0)+uint32(_consts[98])))
cY=base.B2i32(jM==4)
cZ= *_i32(a,uint32(aG)+4)
c0=base.I32_div_s(cZ,jL)
vn= *_i32(a,uint32(aG))
c1=c0+vn
jN=cZ-c0<<3
if jN==0{goto b7
}
vp=int32(*_u8(a,uint32(c1)))
jO=7-jN
vq=vp&base.I32_rotl(int32(-2),jO)
*_u8(a,uint32(c1))=uint8(vq)
vr= *_i32(a,uint32(aG))
jP=vr+c0
vs=int32(*_u8(a,uint32(jP)))
vt=int32(int64(vs)|int64(cY<<(uint(jO)%32)))
*_u8(a,uint32(jP))=uint8(vt)
b8: *_i32(a,uint32(aG)+4)=cZ+1
if cY==0{goto b9
}
ca:jS=8
aH=b+jS
jT=int32(*_u8(a,uint32(l0)+uint32(_consts[99])))
c3= *_i32(a,uint32(aH)+4)
c4=base.I32_div_s(c3,jS)
vu= *_i32(a,uint32(aH))
c5=c4+vu
jU=c3-c4<<3
if jU==0{goto cb
}
vw=int32(*_u8(a,uint32(c5)))
jV=7-jU
vx=vw&base.I32_rotl(int32(-2),jV)
*_u8(a,uint32(c5))=uint8(vx)
vy= *_i32(a,uint32(aH))
jW=vy+c4
vz=int32(*_u8(a,uint32(jW)))
vA=int32(int64(vz)|int64(jT<<(uint(jV)%32)))
*_u8(a,uint32(jW))=uint8(vA)
cc: *_i32(a,uint32(aH)+4)=c3+1
vB=int32(*_u8(a,uint32(l0)+uint32(_consts[66])))
if vB!=0{goto b
}
jX= *_i32(a,uint32(l0)+uint32(_consts[62]))
vC= *_i32(a,uint32(jX)+52)
if vC==0{goto b
}
vD= *_i32(a,uint32(jX)+40)
if vD==0{goto b
}
vE=int32(*_u8(a,uint32(l0)+uint32(_consts[67])))
if vE&253==0{goto b
}
jY=244190
goto J
bG:aA=0
goto N
k: *_i32(a,uint32(l0)+uint32(_consts[64]))=H
aA=H
goto N
bH:ud= *_i32(a,uint32(l0)+uint32(_consts[100]))
ue= *_i32(a,uint32(l0)+uint32(_consts[62]))
uf= *_i32(a,uint32(ue)+44)
i1=uf+1
ug= *_i32(a,uint32(l0)+uint32(_consts[101]))
i2= *_i32(a,uint32(l0+ug<<2)+uint32(_consts[102]))
uh= *_i32(a,uint32(i2)+36)
ui= *_i32(a,uint32(l0)+uint32(_consts[82]))
uj= *_i32(a,uint32(i2)+4)
H=base.B2i32(int32(uint32(ud)>>(uint(i1)%32))==int32(uint32(uh)>>(uint(i1)%32)))&base.B2i32(uint32(ui-uj)<65)
goto k
bJ:i3=0
if h<7{H=i3
goto k
}
uk= *_i32(a,uint32(l0)+uint32(_consts[103]))
ul= *_i32(a,uint32(l0)+uint32(_consts[101]))
Fn27002(m,f,b+16,uk,ul)
a=m.M
um=m.ExcPending
if um!=0{goto c
}
cB=b+16
F=1
cd:if F==8{goto ce
}
i4= *_i32(a,uint32(cB))
if i4!= -1{goto cf
}
i5=0
cg:i6=0
if 7<uint32((F-1)&255){cC=i6
goto S
}
i7= *_i32(a,uint32(f+F<<2+216))
if i7== -1{cC=i6
goto S
}
uo= *_i32(a,uint32(f+i7<<2+396))
cC=uo
S:if i5==cC{cB=cB+4
F=F+1
goto cd
}
H=i3
goto k
ce:H=1
goto k
cf:un= *_i32(a,uint32(l0+244140+i4<<2))
i5=un
goto cg
bK:jb=h
goto bL
bN:uq= *_i32(a,uint32(cD))
if uq!=G{jc=jd
cD=cD+4
goto bM
}
cE=h
goto M
bO:je=8
aB=b+je
cF= *_i32(a,uint32(aB)+4)
cG=base.I32_div_s(cF,je)
us= *_i32(a,uint32(aB))
cH=cG+us
jf=cF-cG<<3
if jf==0{goto ch
}
uu=int32(*_u8(a,uint32(cH)))
jg=7-jf
uv=uu&base.I32_rotl(int32(-2),jg)
*_u8(a,uint32(cH))=uint8(uv)
uw= *_i32(a,uint32(aB))
jh=uw+cG
ux=int32(*_u8(a,uint32(jh)))
uy=int32(int64(ux)|int64(aA<<(uint(jg)%32)))
*_u8(a,uint32(jh))=uint8(uy)
ci: *_i32(a,uint32(aB)+4)=cF+1
uz= *_i32(a,uint32(l0)+uint32(_consts[64]))
ji=uz
goto bP
ch:ut=aA<<7
*_u8(a,uint32(cH))=uint8(ut)
goto ci
bQ:uA= *_i32(a,uint32(l0)+uint32(_consts[103]))
cI=3
cj:if 0<cI{goto ck
}
uB= *_i32(a,uint32(l0)+uint32(_consts[101]))
cJ=3
cl:if 0<cJ{goto cm
}
goto bR
ck:jj=1
jk=cI-jj
Fn27475(m,b+8,int32(uint32(uA)>>(uint(jk)%32))&jj)
a=m.M
cI=jk
goto cj
cm:jl=1
jm=cJ-jl
Fn27475(m,b+8,int32(uint32(uB)>>(uint(jm)%32))&jl)
a=m.M
cJ=jm
goto cl
bU:uF= *_i32(a,uint32(l0)+uint32(_consts[64]))
if uF==0{goto cn
}
co:uL=int32(*_u8(a,uint32(d)+16))
if uL!=0{goto cp
}
cq:r=r+4
goto bT
cn:jn= *_i32(a,uint32(l0))
uG= *_i32(a,uint32(jn)+uint32(_consts[93]))
if uG==0{goto l
}
if aC== -1{goto l
}
uH= *_i32(a,uint32(l0)+uint32(_consts[104]))
if uH!=1{goto l
}
uI= *_i32(a,uint32(d)+40)
if uI!=0{goto l
}
uJ= *_i32(a,uint32(r+jn-163728))
if uJ==0{jo=aC
goto cr
}
l:uK= *_i32(a,uint32(l0+r))
jo=uK
cr:cN=3
cs:if!(0<cN){goto co
}
jp=1
jq=cN-jp
Fn27475(m,b+8,int32(uint32(jo)>>(uint(jq)%32))&jp)
a=m.M
cN=jq
goto cs
cp:cO=1
uM= *_i32(a,uint32(d)+20)
jr=cO<<(uint(uM)%32)
uN= *_i32(a,uint32(l0)+uint32(_consts[80]))
uO= *_i32(a,uint32(l0+r))
uP= *_i32(a,uint32(l0+259688+uO<<2))
cP=base.I32_rem_s(int32(int64(jr)+int64(uN))-uP,jr)
js= *_i32(a,uint32(d)+24)
jt=0
if base.B2i32(cP<=cO<<(uint(js)%32))&base.B2i32(jt<cP)==jt{goto ct
}
cu:cQ=js
cv:if 0<cQ{goto cw
}
goto cq
ct:uQ= *_i32(a,uint32(l0)+uint32(_consts[74]))
Fn26098(m,uQ,1,9419211,0)
a=m.M
uR=m.ExcPending
if uR!=0{goto c
}
goto cu
cw:ju=1
jv=cQ-ju
Fn27475(m,b+8,int32(uint32(cP-cO)>>(uint(jv)%32))&ju)
a=m.M
cQ=jv
goto cv
P:Fn27501(m,f,k,b+8)
a=m.M
ve=m.ExcPending
if ve!=0{goto c
}
goto j
bW:Fn27501(m,f,1,b+8)
a=m.M
vd=m.ExcPending
if vd!=0{goto c
}
goto j
bX:I=0
goto R
bY:uW= *_i32(a,uint32(l0)+uint32(_consts[81]))
uX= *_i32(a,uint32(l)+1252)
jA=base.B2i32(uW==uX)
goto bZ
b0:jB=jA
goto b1
b2:u3=I<<7
*_u8(a,uint32(cT))=uint8(u3)
goto b3
b4:vb=int32(*_u8(a,uint32(l0)+uint32(_consts[105])))
if vb!=8{Fn27475(m,cU,1)
a=m.M
vc=int32(*_u8(a,uint32(l0)+uint32(_consts[105])))
Fn27476(m,cU,vc-9,3)
a=m.M
goto j
}
Fn27475(m,cU,0)
a=m.M
goto j
b5:jG=8
aF=b+jG
jH=int32(*_u8(a,uint32(l0)+uint32(_consts[106])))
cV= *_i32(a,uint32(aF)+4)
cW=base.I32_div_s(cV,jG)
vg= *_i32(a,uint32(aF))
cX=cW+vg
jI=cV-cW<<3
if jI==0{goto cx
}
vi=int32(*_u8(a,uint32(cX)))
jJ=7-jI
vj=vi&base.I32_rotl(int32(-2),jJ)
*_u8(a,uint32(cX))=uint8(vj)
vk= *_i32(a,uint32(aF))
jK=vk+cW
vl=int32(*_u8(a,uint32(jK)))
vm=int32(int64(vl)|int64(jH<<(uint(jJ)%32)))
*_u8(a,uint32(jK))=uint8(vm)
cy: *_i32(a,uint32(aF)+4)=cV+1
goto b6
cx:vh=jH<<7
*_u8(a,uint32(cX))=uint8(vh)
goto cy
b7:vo=cY<<7
*_u8(a,uint32(c1))=uint8(vo)
goto b8
b9:c2=2
cz:if!(0<c2){goto ca
}
jQ=1
jR=c2-jQ
Fn27475(m,b+8,int32(uint32(jM)>>(uint(jR)%32))&jQ)
a=m.M
c2=jR
goto cz
cb:vv=jT<<7
*_u8(a,uint32(c5))=uint8(vv)
goto cc
bE:vG=jZ<<7
*_u8(a,uint32(c8))=uint8(vG)
goto bF
bt:vQ=j5<<7
*_u8(a,uint32(db))=uint8(vQ)
goto bu
bv:vZ=ka<<7
*_u8(a,uint32(dg))=uint8(vZ)
goto bw
t:DL= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l2))=DL
wM= *_i32(a,uint32(l0)+uint32(_consts[88]))
wN= *_i32(a,uint32(l0)+uint32(_consts[107]))
if 2<=wM*wN{goto cA
}
cB:kK= *_i32(a,uint32(l0)+uint32(_consts[62]))
kL=int32(*_u8(a,uint32(kK)+108))
wQ=int32(*_u8(a,uint32(kK)+77))
kM=8
wR= *_i32(a,uint32(l0)+uint32(_consts[108]))
dJ=kM
cC:if 0<dJ{goto cD
}
dK=b+8
kP= *_i32(a,uint32(l0)+uint32(_consts[109]))
if kP!=0{goto cE
}
Fn27475(m,dK,0)
a=m.M
cF:if wQ!=0{goto u
}
kQ= *_i32(a,uint32(l0)+uint32(_consts[110]))
wS= *_i32(a,uint32(l0)+uint32(_consts[111]))
if kQ==wS{goto cG
}
aT=1
cH:dL=b+8
if kL&255!=0{goto cI
}
dP=kQ
cJ:if dP!=0{goto cK
}
Fn27475(m,dL,0)
a=m.M
cL:dQ=b+8
kV= *_i32(a,uint32(l0)+uint32(_consts[112]))
if kV!=0{goto cM
}
Fn27475(m,dQ,0)
a=m.M
cN:if aT==0{goto u
}
dR=b+8
kW= *_i32(a,uint32(l0)+uint32(_consts[111]))
if kW!=0{goto cO
}
Fn27475(m,dR,0)
a=m.M
cP:dS=b+8
kX= *_i32(a,uint32(l0)+uint32(_consts[113]))
if kX!=0{goto cQ
}
Fn27475(m,dS,0)
a=m.M
u:kY=8
aV=b+kY
kZ=int32(*_u8(a,uint32(l0)+uint32(_consts[114])))
dT= *_i32(a,uint32(aV)+4)
dU=base.I32_div_s(dT,kY)
w3= *_i32(a,uint32(aV))
dV=dU+w3
k0=dT-dU<<3
if k0==0{goto cR
}
w5=int32(*_u8(a,uint32(dV)))
k1=7-k0
w6=w5&base.I32_rotl(int32(-2),k1)
*_u8(a,uint32(dV))=uint8(w6)
w7= *_i32(a,uint32(aV))
k2=w7+dU
w8=int32(*_u8(a,uint32(k2)))
w9=int32(int64(w8)|int64(kZ<<(uint(k1)%32)))
*_u8(a,uint32(k2))=uint8(w9)
cS: *_i32(a,uint32(aV)+4)=dT+1
xa=int32(*_u8(a,uint32(l0)+uint32(_consts[114])))
if xa!=1{goto T
}
xb= *_i32(a,uint32(l0)+uint32(_consts[115]))
dW=4
cT:if 0<dW{goto cU
}
xc= *_i32(a,uint32(l0)+uint32(_consts[116]))
dX=4
cV:if 0<dX{goto cW
}
if kL&255==0{goto T
}
xd= *_i32(a,uint32(l0)+uint32(_consts[117]))
dY=4
cX:if 0<dY{goto cY
}
T:k9=8
aW=b+k9
la=int32(*_u8(a,uint32(l0)+uint32(_consts[118])))
dZ= *_i32(a,uint32(aW)+4)
d0=base.I32_div_s(dZ,k9)
xe= *_i32(a,uint32(aW))
d1=d0+xe
lb=dZ-d0<<3
if lb==0{goto cZ
}
xg=int32(*_u8(a,uint32(d1)))
lc=7-lb
xh=xg&base.I32_rotl(int32(-2),lc)
*_u8(a,uint32(d1))=uint8(xh)
xi= *_i32(a,uint32(aW))
ld=xi+d0
xj=int32(*_u8(a,uint32(ld)))
xk=int32(int64(xj)|int64(la<<(uint(lc)%32)))
*_u8(a,uint32(ld))=uint8(xk)
c0: *_i32(a,uint32(aW)+4)=dZ+1
xl=int32(*_u8(a,uint32(l0)+uint32(_consts[118])))
if xl==0{n=L
goto v
}
xm= *_i32(a,uint32(l0)+uint32(_consts[75]))
if xm!=7{goto c1
}
c2:xJ=int32(*_u8(a,uint32(l0)+uint32(_consts[119])))
if xJ==0{n=L
goto v
}
eb=L
a0=0
ec=l0+253540
c3:if a0==8{n=eb
goto v
}
s=0
ed=ec
ee=eb
c4:if s!=8{goto c5
}
eb=ee
a0=a0+1
ec=ec+16
goto c3
bx:v6= *_i32(a,uint32(l0)+uint32(_consts[120]))
v7= *_i32(a,uint32(l0)+uint32(_consts[121]))
dh=v6-v7
c6:if dh!=0{goto c7
}
wf= *_i32(a,uint32(l0)+uint32(_consts[121]))
wg= *_i32(a,uint32(l0)+uint32(_consts[122]))
if wf<wg{goto c8
}
c9:wo= *_i32(a,uint32(l0)+uint32(_consts[123]))
wp= *_i32(a,uint32(l0)+uint32(_consts[124]))
do=wo-wp
da:if do!=0{goto db
}
wx= *_i32(a,uint32(l0)+uint32(_consts[124]))
wy= *_i32(a,uint32(l0)+uint32(_consts[125]))
if wy<=wx{L=dc
goto t
}
kr=8
aN=b+kr
ks=0
ds= *_i32(a,uint32(aN)+4)
dt=base.I32_div_s(ds,kr)
wz= *_i32(a,uint32(aN))
du=dt+wz
kt=ds-dt<<3
if kt==ks{goto dc
}
wB=int32(*_u8(a,uint32(du)))
ku=7-kt
wC=wB&base.I32_rotl(int32(-2),ku)
*_u8(a,uint32(du))=uint8(wC)
wD= *_i32(a,uint32(aN))
kv=wD+dt
wE=int32(*_u8(a,uint32(kv)))
wF=int32(int64(wE)|int64(ks<<(uint(ku)%32)))
*_u8(a,uint32(kv))=uint8(wF)
dd: *_i32(a,uint32(aN)+4)=ds+1
L=dc
goto t
c7:ke=8
aK=b+ke
di= *_i32(a,uint32(aK)+4)
dj=base.I32_div_s(di,ke)
v8= *_i32(a,uint32(aK))
dk=dj+v8
kf=di-dj<<3
if kf==0{goto de
}
wa=int32(*_u8(a,uint32(dk)))
kg=7-kf
wb=wa&base.I32_rotl(int32(-2),kg)
*_u8(a,uint32(dk))=uint8(wb)
wc= *_i32(a,uint32(aK))
kh=wc+dj
wd=int32(*_u8(a,uint32(kh)))
we=int32(int64(wd)|int64(int32(1)<<(uint(kg)%32)))
*_u8(a,uint32(kh))=uint8(we)
df: *_i32(a,uint32(aK)+4)=di+1
dh=dh+1
goto c6
de:v9=128
*_u8(a,uint32(dk))=uint8(v9)
goto df
c8:ki=8
aL=b+ki
kj=0
dl= *_i32(a,uint32(aL)+4)
dm=base.I32_div_s(dl,ki)
wh= *_i32(a,uint32(aL))
dn=dm+wh
kk=dl-dm<<3
if kk==kj{goto dg
}
wj=int32(*_u8(a,uint32(dn)))
kl=7-kk
wk=wj&base.I32_rotl(int32(-2),kl)
*_u8(a,uint32(dn))=uint8(wk)
wl= *_i32(a,uint32(aL))
km=wl+dm
wm=int32(*_u8(a,uint32(km)))
wn=int32(int64(wm)|int64(kj<<(uint(kl)%32)))
*_u8(a,uint32(km))=uint8(wn)
dh: *_i32(a,uint32(aL)+4)=dl+1
goto c9
dg:wi=0
*_u8(a,uint32(dn))=uint8(wi)
goto dh
db:kn=8
aM=b+kn
dp= *_i32(a,uint32(aM)+4)
dq=base.I32_div_s(dp,kn)
wq= *_i32(a,uint32(aM))
dr=dq+wq
ko=dp-dq<<3
if ko==0{goto di
}
ws=int32(*_u8(a,uint32(dr)))
kp=7-ko
wt=ws&base.I32_rotl(int32(-2),kp)
*_u8(a,uint32(dr))=uint8(wt)
wu= *_i32(a,uint32(aM))
kq=wu+dq
wv=int32(*_u8(a,uint32(kq)))
ww=int32(int64(wv)|int64(int32(1)<<(uint(kp)%32)))
*_u8(a,uint32(kq))=uint8(ww)
dj: *_i32(a,uint32(aM)+4)=dp+1
do=do+1
goto da
di:wr=128
*_u8(a,uint32(dr))=uint8(wr)
goto dj
dc:wA=0
*_u8(a,uint32(du))=uint8(wA)
goto dd
bz:aR=l0+259384
aS=(vW+kx)>>(uint(dd)%32)
dv=0
ky=aQ
dk:wH= *_i32(a,uint32(l0)+uint32(_consts[107]))
if wH<=dv{L=ky
goto t
}
dw=b+8
kz= *_i32(a,uint32(l0)+uint32(_consts[126]))
if aS<kz{goto dl
}
J=kz
dm:wI= *_i32(a,uint32(aR))
wJ= *_i32(a,uint32(aR-4))
dx=wI-wJ
dy=dx-1
if J!=0{goto dn
}
U:aR=aR+4
aS=aS-dx
dv=dv+1
ky=dx
goto dk
dl:J=aS
goto dm
dn:dz=base.I32_clz(J)^31
if J!=0{goto do
}
kA=1
dp:dA=kA-J
if dy<dA{goto dq
}
kB=dy-dA
dB=1
Fn27476(m,dw,int32(uint32(kB)>>(uint(dB)%32))+dA,dz)
a=m.M
Fn27476(m,dw,kB&dB,dB)
a=m.M
goto U
do:kA=int32(2)<<(uint(dz)%32)
goto dp
dq:Fn27476(m,dw,dy,dz)
a=m.M
goto U
bA:K=aP
goto bB
bC:dE=base.I32_clz(K)^31
if K!=0{goto dr
}
kE=1
ds:dF=kE-K
if dD<dF{goto dt
}
kF=dD-dF
dG=1
Fn27476(m,dC,int32(uint32(kF)>>(uint(dG)%32))+dF,dE)
a=m.M
Fn27476(m,dC,kF&dG,dG)
a=m.M
goto I
dr:kE=int32(2)<<(uint(dE)%32)
goto ds
dt:Fn27476(m,dC,dD,dE)
a=m.M
goto I
cA:wO= *_i32(a,uint32(l0)+uint32(_consts[124]))
wP= *_i32(a,uint32(l0)+uint32(_consts[121]))
dH=wO+wP
du:if 0<dH{goto dv
}
dI=2
dw:if 0<dI{goto dx
}
goto cB
dv:kG=1
kH=dH-kG
Fn27475(m,b+8,int32(base.Ui32(int32(0))>>(uint(kH)%32))&kG)
a=m.M
dH=kH
goto du
dx:kI=1
kJ=dI-kI
Fn27475(m,b+8,int32(base.Ui32(int32(3))>>(uint(kJ)%32))&kI)
a=m.M
dI=kJ
goto dw
cD:kN=1
kO=dJ-kN
Fn27475(m,b+kM,int32(uint32(wR)>>(uint(kO)%32))&kN)
a=m.M
dJ=kO
goto cC
cE:Fn27475(m,dK,1)
a=m.M
Fn27478(m,dK,kP,6)
a=m.M
goto cF
cG:wT= *_i32(a,uint32(l0)+uint32(_consts[112]))
wU= *_i32(a,uint32(l0)+uint32(_consts[113]))
aT=base.B2i32(wT!=wU)
goto cH
cI:kR=8
aU=b+kR
dM= *_i32(a,uint32(aU)+4)
dN=base.I32_div_s(dM,kR)
wV= *_i32(a,uint32(aU))
dO=dN+wV
kS=dM-dN<<3
if kS==0{goto dy
}
wX=int32(*_u8(a,uint32(dO)))
kT=7-kS
wY=wX&base.I32_rotl(int32(-2),kT)
*_u8(a,uint32(dO))=uint8(wY)
wZ= *_i32(a,uint32(aU))
kU=wZ+dN
w0=int32(*_u8(a,uint32(kU)))
w1=int32(int64(w0)|int64(aT<<(uint(kT)%32)))
*_u8(a,uint32(kU))=uint8(w1)
dz: *_i32(a,uint32(aU)+4)=dM+1
w2= *_i32(a,uint32(l0)+uint32(_consts[110]))
dP=w2
goto cJ
dy:wW=aT<<7
*_u8(a,uint32(dO))=uint8(wW)
goto dz
cK:Fn27475(m,dL,1)
a=m.M
Fn27478(m,dL,dP,6)
a=m.M
goto cL
cM:Fn27475(m,dQ,1)
a=m.M
Fn27478(m,dQ,kV,6)
a=m.M
goto cN
cO:Fn27475(m,dR,1)
a=m.M
Fn27478(m,dR,kW,6)
a=m.M
goto cP
cQ:Fn27475(m,dS,1)
a=m.M
Fn27478(m,dS,kX,6)
a=m.M
goto u
cR:w4=kZ<<7
*_u8(a,uint32(dV))=uint8(w4)
goto cS
cU:k3=1
k4=dW-k3
Fn27475(m,b+8,int32(uint32(xb)>>(uint(k4)%32))&k3)
a=m.M
dW=k4
goto cT
cW:k5=1
k6=dX-k5
Fn27475(m,b+8,int32(uint32(xc)>>(uint(k6)%32))&k5)
a=m.M
dX=k6
goto cV
cY:k7=1
k8=dY-k7
Fn27475(m,b+8,int32(uint32(xd)>>(uint(k8)%32))&k7)
a=m.M
dY=k8
goto cX
cZ:xf=la<<7
*_u8(a,uint32(d1))=uint8(xf)
goto c0
v:xU= *_i32(a,uint32(l0)+uint32(_consts[108]))
if xU<=0{goto w
}
lA=8
a3=b+lA
lB= *_i32(a,uint32(l0)+uint32(_consts[127]))
em= *_i32(a,uint32(a3)+4)
en=base.I32_div_s(em,lA)
xV= *_i32(a,uint32(a3))
eo=en+xV
lC=em-en<<3
if lC==0{goto dA
}
xX=int32(*_u8(a,uint32(eo)))
lD=7-lC
xY=xX&base.I32_rotl(int32(-2),lD)
*_u8(a,uint32(eo))=uint8(xY)
xZ= *_i32(a,uint32(a3))
lE=xZ+en
x0=int32(*_u8(a,uint32(lE)))
x1=int32(int64(x0)|int64(lB<<(uint(lD)%32)))
*_u8(a,uint32(lE))=uint8(x1)
dB: *_i32(a,uint32(a3)+4)=em+1
x2= *_i32(a,uint32(l0)+uint32(_consts[127]))
if x2==0{goto w
}
x3= *_i32(a,uint32(l0)+uint32(_consts[128]))
ep=2
dC:if 0<ep{goto dD
}
x4= *_i32(a,uint32(l0)+uint32(_consts[108]))
*_i32(a,uint32(l1)+uint32(_consts[129]))=x4
x5=int32(*_u8(a,uint32(l0)+uint32(_consts[130])))
if x5==0{goto dE
}
dF:yd= *_i32(a,uint32(l0)+uint32(_consts[131]))
if yd==0{goto w
}
ye= *_i32(a,uint32(l0)+uint32(_consts[132]))
et=2
dG:if 0<et{goto dH
}
lO=8
a5=b+lO
lP= *_i32(a,uint32(l0)+uint32(_consts[133]))
eu= *_i32(a,uint32(a5)+4)
ev=base.I32_div_s(eu,lO)
yf= *_i32(a,uint32(a5))
ew=ev+yf
lQ=eu-ev<<3
if lQ==0{goto dI
}
yh=int32(*_u8(a,uint32(ew)))
lR=7-lQ
yi=yh&base.I32_rotl(int32(-2),lR)
*_u8(a,uint32(ew))=uint8(yi)
yj= *_i32(a,uint32(a5))
lS=yj+ev
yk=int32(*_u8(a,uint32(lS)))
yl=int32(int64(yk)|int64(lP<<(uint(lR)%32)))
*_u8(a,uint32(lS))=uint8(yl)
dJ: *_i32(a,uint32(a5)+4)=eu+1
ym= *_i32(a,uint32(l0)+uint32(_consts[62]))
yn=int32(*_u8(a,uint32(ym)+77))
if yn!=0{goto dK
}
lT=3
dL:yo=0
*_u8(a,uint32(l1)+uint32(_consts[134]))=uint8(yo)
lU=2
if lT<lU{goto dM
}
lV=4
dN:ex=l1+6861
ey=lV
dO:if ey!=0{goto dP
}
w:yq=int32(*_u8(a,uint32(l0)+uint32(_consts[135])))
if yq!=0{i=n
goto d
}
yr=int32(*_u8(a,uint32(l0)+uint32(_consts[136])))
if yr!=0{S=n
goto m
}
ys=int32(*_u8(a,uint32(l0)+uint32(_consts[130])))
if ys!=0{o=n
goto n
}
yt= *_i32(a,uint32(l0)+uint32(_consts[62]))
yu=int32(*_u8(a,uint32(yt)+77))
yv= *_i32(a,uint32(l0)+uint32(_consts[137]))
ez=6
dQ:if 0<ez{goto dR
}
yw= *_i32(a,uint32(l0)+uint32(_consts[138]))
eA=6
dS:if 0<eA{goto dT
}
if yu!=0{goto V
}
yx= *_i32(a,uint32(l0)+uint32(_consts[137]))
if yx==0{goto dU
}
dV:yz= *_i32(a,uint32(l0)+uint32(_consts[139]))
eB=6
dW:if 0<eB{goto dX
}
yA= *_i32(a,uint32(l0)+uint32(_consts[140]))
eC=6
dY:if 0<eC{goto dZ
}
V:yB= *_i32(a,uint32(l0)+uint32(_consts[141]))
eD=3
d0:if 0<eD{goto d1
}
mc=8
a6=b+mc
md=int32(*_u8(a,uint32(l0)+uint32(_consts[142])))
eE= *_i32(a,uint32(a6)+4)
eF=base.I32_div_s(eE,mc)
yC= *_i32(a,uint32(a6))
eG=eF+yC
me=eE-eF<<3
if me==0{goto d2
}
yE=int32(*_u8(a,uint32(eG)))
mf=7-me
yF=yE&base.I32_rotl(int32(-2),mf)
*_u8(a,uint32(eG))=uint8(yF)
yG= *_i32(a,uint32(a6))
mg=yG+eF
yH=int32(*_u8(a,uint32(mg)))
yI=int32(int64(yH)|int64(md<<(uint(mf)%32)))
*_u8(a,uint32(mg))=uint8(yI)
d3: *_i32(a,uint32(a6)+4)=eE+1
yJ=int32(*_u8(a,uint32(l0)+uint32(_consts[142])))
if yJ==0{o=n
goto n
}
yK=int32(*_u8(a,uint32(l0)+uint32(_consts[143])))
if yK!=0{goto d4
}
mH=8
bb=b+mH
mI=0
e0= *_i32(a,uint32(bb)+4)
e1=base.I32_div_s(e0,mH)
zn= *_i32(a,uint32(bb))
e2=e1+zn
mJ=e0-e1<<3
if mJ==mI{goto d5
}
zp=int32(*_u8(a,uint32(e2)))
mK=7-mJ
zq=zp&base.I32_rotl(int32(-2),mK)
*_u8(a,uint32(e2))=uint8(zq)
zr= *_i32(a,uint32(bb))
mL=zr+e1
zs=int32(*_u8(a,uint32(mL)))
zt=int32(int64(zs)|int64(mI<<(uint(mK)%32)))
*_u8(a,uint32(mL))=uint8(zt)
d6: *_i32(a,uint32(bb)+4)=e0+1
o=n
n:mM= *_i32(a,uint32(l0)+uint32(_consts[62]))
zu=int32(*_u8(a,uint32(mM)+67))
if zu==0{S=o
goto m
}
zv=int32(*_u8(a,uint32(l0)+uint32(_consts[130])))
if zv!=0{S=o
goto m
}
zw=int32(*_u8(a,uint32(mM)+77))
zx= *_i32(a,uint32(l0)+uint32(_consts[144]))
e3=2
d7:if 0<e3{goto d8
}
zy= *_i32(a,uint32(l0)+uint32(_consts[145]))
e4=2
d9:if 0<e4{goto ea
}
e5=0
bc=l0+257952
eb:zz= *_i32(a,uint32(l0)+uint32(_consts[146]))
if zz<=e5{S=o
goto m
}
zA= *_i32(a,uint32(bc))
e6=6
ec:if 0<e6{goto ed
}
if zw&255==0{goto ee
}
ef:e5=e5+1
bc=bc+4
goto eb
c1:le=8
aX=b+le
lf=int32(*_u8(a,uint32(l0)+uint32(_consts[147])))
d2= *_i32(a,uint32(aX)+4)
d3=base.I32_div_s(d2,le)
xn= *_i32(a,uint32(aX))
d4=d3+xn
lg=d2-d3<<3
if lg==0{goto eg
}
xp=int32(*_u8(a,uint32(d4)))
lh=7-lg
xq=xp&base.I32_rotl(int32(-2),lh)
*_u8(a,uint32(d4))=uint8(xq)
xr= *_i32(a,uint32(aX))
li=xr+d3
xs=int32(*_u8(a,uint32(li)))
xt=int32(int64(xs)|int64(lf<<(uint(lh)%32)))
*_u8(a,uint32(li))=uint8(xt)
eh: *_i32(a,uint32(aX)+4)=d2+1
xu=int32(*_u8(a,uint32(l0)+uint32(_consts[147])))
if xu!=0{goto ei
}
ej:lo=8
aZ=b+lo
lp=int32(*_u8(a,uint32(l0)+uint32(_consts[119])))
d8= *_i32(a,uint32(aZ)+4)
d9=base.I32_div_s(d8,lo)
xC= *_i32(a,uint32(aZ))
ea=d9+xC
lq=d8-d9<<3
if lq==0{goto ek
}
xE=int32(*_u8(a,uint32(ea)))
lr=7-lq
xF=xE&base.I32_rotl(int32(-2),lr)
*_u8(a,uint32(ea))=uint8(xF)
xG= *_i32(a,uint32(aZ))
ls=xG+d9
xH=int32(*_u8(a,uint32(ls)))
xI=int32(int64(xH)|int64(lp<<(uint(lr)%32)))
*_u8(a,uint32(ls))=uint8(xI)
el: *_i32(a,uint32(aZ)+4)=d8+1
goto c2
eg:xo=lf<<7
*_u8(a,uint32(d4))=uint8(xo)
goto eh
ei:lj=8
aY=b+lj
lk=int32(*_u8(a,uint32(l0)+uint32(_consts[148])))
d5= *_i32(a,uint32(aY)+4)
d6=base.I32_div_s(d5,lj)
xv= *_i32(a,uint32(aY))
d7=d6+xv
ll=d5-d6<<3
if ll==0{goto em
}
xx=int32(*_u8(a,uint32(d7)))
lm=7-ll
xy=xx&base.I32_rotl(int32(-2),lm)
*_u8(a,uint32(d7))=uint8(xy)
xz= *_i32(a,uint32(aY))
ln=xz+d6
xA=int32(*_u8(a,uint32(ln)))
xB=int32(int64(xA)|int64(lk<<(uint(lm)%32)))
*_u8(a,uint32(ln))=uint8(xB)
en: *_i32(a,uint32(aY)+4)=d5+1
goto ej
em:xw=lk<<7
*_u8(a,uint32(d7))=uint8(xw)
goto en
ek:xD=lp<<7
*_u8(a,uint32(ea))=uint8(xD)
goto el
c5:a1=b+8
xK=int32(*_u8(a,uint32(l0)+uint32(_consts[118])))
if xK!=0{goto eo
}
a2=0
ep:ef= *_i32(a,uint32(a1)+4)
eg=base.I32_div_s(ef,int32(8))
xM= *_i32(a,uint32(a1))
eh=eg+xM
lt=ef-eg<<3
if lt==0{goto eq
}
xO=int32(*_u8(a,uint32(eh)))
lu=7-lt
xP=xO&base.I32_rotl(int32(-2),lu)
*_u8(a,uint32(eh))=uint8(xP)
xQ= *_i32(a,uint32(a1))
lv=xQ+eg
xR=int32(*_u8(a,uint32(lv)))
xS=int32(int64(xR)|int64(a2<<(uint(lu)%32)))
*_u8(a,uint32(lv))=uint8(xS)
er: *_i32(a,uint32(a1)+4)=ef+1
if a2==0{el=ee
goto W
}
N= *_i32(a,uint32(s<<2)+uint32(_consts[149]))
lw=0-N
ei=int32(*_i16(a,uint32(ed)))
if ei<N{goto es
}
lx=N
et:if ei<lw{goto eu
}
O=lx
ev:if N!=0{goto ew
}
ej=0
ex:xT= *_i32(a,uint32(s<<2)+uint32(_consts[150]))
if xT!=0{goto ey
}
ek=ej
ez:if 0<ek{goto eA
}
el=O
W:s=s+1
ed=ed+2
ee=el
goto c4
eo:xL= *_i32(a,uint32(l0+253668+a0<<2))
a2=int32(uint32(xL)>>(uint(s)%32))&1
goto ep
eq:xN=a2<<7
*_u8(a,uint32(eh))=uint8(xN)
goto er
es:lx=ei
goto et
eu:O=lw
goto ev
ew:ej=base.I32_clz(N)^31+1
goto ex
ey:Fn27476(m,b+8,O,ej+1)
a=m.M
el=O
goto W
eA:ly=1
lz=ek-ly
Fn27475(m,b+8,int32(uint32(O)>>(uint(lz)%32))&ly)
a=m.M
ek=lz
goto ez
dA:xW=lB<<7
*_u8(a,uint32(eo))=uint8(xW)
goto dB
dD:lF=1
lG=ep-lF
Fn27475(m,b+8,int32(uint32(base.I32_clz(x3)^31)>>(uint(lG)%32))&lF)
a=m.M
ep=lG
goto dC
dE:lH=8
a4=b+lH
lI= *_i32(a,uint32(l0)+uint32(_consts[131]))
eq= *_i32(a,uint32(a4)+4)
er=base.I32_div_s(eq,lH)
x6= *_i32(a,uint32(a4))
es=er+x6
lJ=eq-er<<3
if lJ==0{goto eB
}
x8=int32(*_u8(a,uint32(es)))
lK=7-lJ
x9=x8&base.I32_rotl(int32(-2),lK)
*_u8(a,uint32(es))=uint8(x9)
ya= *_i32(a,uint32(a4))
lL=ya+er
yb=int32(*_u8(a,uint32(lL)))
yc=int32(int64(yb)|int64(lI<<(uint(lK)%32)))
*_u8(a,uint32(lL))=uint8(yc)
eC: *_i32(a,uint32(a4)+4)=eq+1
goto dF
eB:x7=lI<<7
*_u8(a,uint32(es))=uint8(x7)
goto eC
dH:lM=1
lN=et-lM
Fn27475(m,b+8,int32(uint32(base.I32_clz(ye)^31)>>(uint(lN)%32))&lM)
a=m.M
et=lN
goto dG
dI:yg=lP<<7
*_u8(a,uint32(ew))=uint8(yg)
goto dJ
dK:lT=1
goto dL
dM:lV=lU
goto dN
dP:yp=0
*_u8(a,uint32(ex))=uint8(yp)
lW=1
ex=ex+lW
ey=ey-lW
goto dO
d:Ai=int32(*_u8(a,uint32(l0)+uint32(_consts[136])))
if Ai==0{goto eD
}
eE:Ar=int32(*_u8(a,uint32(l0)+uint32(_consts[67])))
if Ar&253!=0{goto eF
}
eG:AA= *_i32(a,uint32(l0)+uint32(_consts[151]))
if AA!=0{goto eH
}
eI:AI=int32(*_u8(a,uint32(l0)+uint32(_consts[66])))
if AI!=0{goto x
}
AJ=int32(*_u8(a,uint32(l0)+uint32(_consts[67])))
if AJ&253==0{goto x
}
AK= *_i32(a,uint32(l0)+uint32(_consts[62]))
AL=int32(*_u8(a,uint32(AK)+65))
if AL==0{goto x
}
nL=8
bm=b+nL
nM=int32(*_u8(a,uint32(l0)+uint32(_consts[152])))
fw= *_i32(a,uint32(bm)+4)
fx=base.I32_div_s(fw,nL)
AM= *_i32(a,uint32(bm))
fy=fx+AM
nN=fw-fx<<3
if nN==0{goto eJ
}
AO=int32(*_u8(a,uint32(fy)))
nO=7-nN
AP=AO&base.I32_rotl(int32(-2),nO)
*_u8(a,uint32(fy))=uint8(AP)
AQ= *_i32(a,uint32(bm))
nP=AQ+fx
AR=int32(*_u8(a,uint32(nP)))
AS=int32(int64(AR)|int64(nM<<(uint(nO)%32)))
*_u8(a,uint32(nP))=uint8(AS)
eK: *_i32(a,uint32(bm)+4)=fw+1
x:nQ=8
bn=b+nQ
nR=int32(*_u8(a,uint32(l0)+uint32(_consts[153])))
fz= *_i32(a,uint32(bn)+4)
fA=base.I32_div_s(fz,nQ)
AT= *_i32(a,uint32(bn))
fB=fA+AT
nS=fz-fA<<3
if nS==0{goto eL
}
AV=int32(*_u8(a,uint32(fB)))
nT=7-nS
AW=AV&base.I32_rotl(int32(-2),nT)
*_u8(a,uint32(fB))=uint8(AW)
AX= *_i32(a,uint32(bn))
nU=AX+fA
AY=int32(*_u8(a,uint32(nU)))
AZ=int32(int64(AY)|int64(nR<<(uint(nT)%32)))
*_u8(a,uint32(nU))=uint8(AZ)
eM: *_i32(a,uint32(bn)+4)=fz+1
A0=int32(*_u8(a,uint32(l0)+uint32(_consts[67])))
if A0&253==0{pr=i
goto X
}
V=0
nV=i
eN:if V==252{pr=nV
goto X
}
nW=int32(*_u8(a,uint32(l0)+uint32(_consts[106])))
fC= *_i32(a,uint32(l0)+uint32(_consts[154]))
nX=8
bo=b+nX
q=l0+V
g=int32(*_u8(a,uint32(q)+uint32(_consts[155])))
nY=0
nZ=base.B2i32(g!=nY)
fD= *_i32(a,uint32(bo)+4)
fE=base.I32_div_s(fD,nX)
A1= *_i32(a,uint32(bo))
fF=fE+A1
n0=fD-fE<<3
if n0==nY{goto eO
}
A3=int32(*_u8(a,uint32(fF)))
n1=7-n0
A4=A3&base.I32_rotl(int32(-2),n1)
*_u8(a,uint32(fF))=uint8(A4)
A5= *_i32(a,uint32(bo))
n2=A5+fE
A6=int32(*_u8(a,uint32(n2)))
A7=int32(int64(A6)|int64(nZ<<(uint(n1)%32)))
*_u8(a,uint32(n2))=uint8(A7)
eP: *_i32(a,uint32(bo)+4)=fD+1
if g!=0{goto eQ
}
pq=fC
eR:V=V+36
nV=pq
goto eN
m:mV= *_i32(a,uint32(l0)+uint32(_consts[62]))
zC=int32(*_u8(a,uint32(mV)+68))
if zC==0{i=S
goto d
}
zD=int32(*_u8(a,uint32(l0)+uint32(_consts[130])))
if zD!=0{i=S
goto d
}
mW=int32(*_u8(a,uint32(mV)+77))
if mW!=0{goto eS
}
mX=132
eT:mY=1
T=0
bd=mY
p=mY
eU:if T==mX{goto eV
}
U= *_i32(a,uint32(T+(l0+257600)))
if U!=0{goto eW
}
nj=bd
eX:if uint32(U)<=3{goto eY
}
eZ:if U!=0{goto e0
}
nu=p
e1:if T!=0{goto e2
}
nv=bd
e3:T=T+44
bd=nv
p=nu
goto eU
dR:lX=1
lY=ez-lX
Fn27475(m,b+8,int32(uint32(yv)>>(uint(lY)%32))&lX)
a=m.M
ez=lY
goto dQ
dT:lZ=1
l5=eA-lZ
Fn27475(m,b+8,int32(uint32(yw)>>(uint(l5)%32))&lZ)
a=m.M
eA=l5
goto dS
dU:yy= *_i32(a,uint32(l0)+uint32(_consts[138]))
if yy==0{goto V
}
goto dV
dX:l6=1
l7=eB-l6
Fn27475(m,b+8,int32(uint32(yz)>>(uint(l7)%32))&l6)
a=m.M
eB=l7
goto dW
dZ:l8=1
l9=eC-l8
Fn27475(m,b+8,int32(uint32(yA)>>(uint(l9)%32))&l8)
a=m.M
eC=l9
goto dY
d1:ma=1
mb=eD-ma
Fn27475(m,b+8,int32(uint32(yB)>>(uint(mb)%32))&ma)
a=m.M
eD=mb
goto d0
d2:yD=md<<7
*_u8(a,uint32(eG))=uint8(yD)
goto d3
d4:eH=0
eI= *_i32(a,uint32(l0)+uint32(_consts[75]))
if eI==7{t=eH
goto y
}
if eI&248!=0{t=eH
goto y
}
mh= *_i32(a,uint32(f+(eI+1)&15<<2+216))
if mh== -1{t=eH
goto y
}
yL= *_i32(a,uint32(f+mh<<2+396))
t=yL
y:if t==0{goto e4
}
DM= *_i64(a,uint32(t)+1404)
*_i64(a,uint32(b)+16)=DM
yN=int32(*_u16(a,uint32(t)+1412))
*_u16(a,uint32(b)+48)=uint16(yN)
e5:eJ=l0+257590
P=0
e6:if P==8{goto e7
}
yX=int32(*_u8(a,uint32(P+eJ)))
yY=int32(*_u8(a,uint32(b+16+P)))
if yX==yY{P=P+1
goto e6
}
e8:mp=8
a8=b+mp
eN= *_i32(a,uint32(a8)+4)
eO=base.I32_div_s(eN,mp)
yZ= *_i32(a,uint32(a8))
eP=eO+yZ
mq=eN-eO<<3
if mq==0{goto e9
}
y1=int32(*_u8(a,uint32(eP)))
mr=7-mq
y2=y1&base.I32_rotl(int32(-2),mr)
*_u8(a,uint32(eP))=uint8(y2)
y3= *_i32(a,uint32(a8))
ms=y3+eO
y4=int32(*_u8(a,uint32(ms)))
y5=int32(int64(y4)|int64(int32(1)<<(uint(mr)%32)))
*_u8(a,uint32(ms))=uint8(y5)
fa: *_i32(a,uint32(a8)+4)=eN+1
fb:eQ=0
eR= *_i32(a,uint32(l0)+uint32(_consts[75]))
if eR==7{u=eQ
goto z
}
if eR&248!=0{u=eQ
goto z
}
mt= *_i32(a,uint32(f+(eR+1)&15<<2+216))
if mt== -1{u=eQ
goto z
}
y6= *_i32(a,uint32(f+mt<<2+396))
u=y6
z:if u==0{goto fc
}
DN= *_i64(a,uint32(u)+1404)
*_i64(a,uint32(b)+16)=DN
y8=int32(*_u16(a,uint32(u)+1412))
*_u16(a,uint32(b)+48)=uint16(y8)
fd:Q=0
fe:if Q==8{goto ff
}
mB=8
ba=b+mB
eW=int32(*_u8(a,uint32(Q+eJ)))
mC=int32(*_u8(a,uint32(b+16+Q)))
mD=base.B2i32(eW!=mC)
eX= *_i32(a,uint32(ba)+4)
eY=base.I32_div_s(eX,mB)
zg= *_i32(a,uint32(ba))
eZ=eY+zg
mE=eX-eY<<3
if mE==0{goto fg
}
zi=int32(*_u8(a,uint32(eZ)))
mF=7-mE
zj=zi&base.I32_rotl(int32(-2),mF)
*_u8(a,uint32(eZ))=uint8(zj)
zk= *_i32(a,uint32(ba))
mG=zk+eY
zl=int32(*_u8(a,uint32(mG)))
zm=int32(int64(zl)|int64(mD<<(uint(mF)%32)))
*_u8(a,uint32(mG))=uint8(zm)
fh: *_i32(a,uint32(ba)+4)=eX+1
if eW!=mC{goto fi
}
fj:Q=Q+1
goto fe
e4: *_i64(a,uint32(b+16))= -280379760050175
yM=0
*_u16(a,uint32(b+48))=uint16(yM)
goto e5
e7:yO=int32(*_u8(a,uint32(l0)+uint32(_consts[156])))
yP=int32(*_u8(a,uint32(b)+48))
if yO!=yP{goto e8
}
mi=8
a7=b+mi
mj=int32(*_u8(a,uint32(l0)+uint32(_consts[157])))
mk=int32(*_u8(a,uint32(b)+49))
ml=base.B2i32(mj!=mk)
eK= *_i32(a,uint32(a7)+4)
eL=base.I32_div_s(eK,mi)
yQ= *_i32(a,uint32(a7))
eM=eL+yQ
mm=eK-eL<<3
if mm==0{goto fk
}
yS=int32(*_u8(a,uint32(eM)))
mn=7-mm
yT=yS&base.I32_rotl(int32(-2),mn)
*_u8(a,uint32(eM))=uint8(yT)
yU= *_i32(a,uint32(a7))
mo=yU+eL
yV=int32(*_u8(a,uint32(mo)))
yW=int32(int64(yV)|int64(ml<<(uint(mn)%32)))
*_u8(a,uint32(mo))=uint8(yW)
fl: *_i32(a,uint32(a7)+4)=eK+1
if mj!=mk{goto fb
}
o=eJ
goto n
fk:yR=ml<<7
*_u8(a,uint32(eM))=uint8(yR)
goto fl
e9:y0=128
*_u8(a,uint32(eP))=uint8(y0)
goto fa
fc: *_i64(a,uint32(b+16))= -280379760050175
y7=0
*_u16(a,uint32(b+48))=uint16(y7)
goto fd
ff:mu=l0+257598
R=0
fm:if R==2{o=mu
goto n
}
mv=8
a9=b+mv
eS=int32(*_u8(a,uint32(R+mu)))
mw=int32(*_u8(a,uint32(b+48+R)))
mx=base.B2i32(eS!=mw)
eT= *_i32(a,uint32(a9)+4)
eU=base.I32_div_s(eT,mv)
y9= *_i32(a,uint32(a9))
eV=eU+y9
my=eT-eU<<3
if my==0{goto fn
}
zb=int32(*_u8(a,uint32(eV)))
mz=7-my
zc=zb&base.I32_rotl(int32(-2),mz)
*_u8(a,uint32(eV))=uint8(zc)
zd= *_i32(a,uint32(a9))
mA=zd+eU
ze=int32(*_u8(a,uint32(mA)))
zf=int32(int64(ze)|int64(mx<<(uint(mz)%32)))
*_u8(a,uint32(mA))=uint8(zf)
fo: *_i32(a,uint32(a9)+4)=eT+1
if eS!=mw{goto fp
}
fq:R=R+1
goto fm
fn:za=mx<<7
*_u8(a,uint32(eV))=uint8(za)
goto fo
fp:Fn27476(m,b+8,base.I32_extend8_s(eS),7)
a=m.M
goto fq
fg:zh=mD<<7
*_u8(a,uint32(eZ))=uint8(zh)
goto fh
fi:Fn27476(m,b+8,base.I32_extend8_s(eW),7)
a=m.M
goto fj
d5:zo=0
*_u8(a,uint32(e2))=uint8(zo)
goto d6
d8:mN=1
mO=e3-mN
Fn27475(m,b+8,int32(uint32(zx-3)>>(uint(mO)%32))&mN)
a=m.M
e3=mO
goto d7
ea:mP=1
mQ=e4-mP
Fn27475(m,b+8,int32(uint32(zy)>>(uint(mQ)%32))&mP)
a=m.M
e4=mQ
goto d9
ed:mR=1
mS=e6-mR
Fn27475(m,b+8,int32(uint32(zA)>>(uint(mS)%32))&mR)
a=m.M
e6=mS
goto ec
ee:zB= *_i32(a,uint32(bc- -64))
e7=6
fr:if!(0<e7){goto ef
}
mT=1
mU=e7-mT
Fn27475(m,b+8,int32(uint32(zB)>>(uint(mU)%32))&mT)
a=m.M
e7=mU
goto fr
eS:mX=44
goto eT
eV:if p!=0{goto Y
}
zE= *_i32(a,uint32(l0)+uint32(_consts[62]))
zF=int32(*_u8(a,uint32(zE)+28))
if zF!=15{goto fs
}
ft:m4= *_i32(a,uint32(l0)+uint32(_consts[158]))
if m4<65{goto Y
}
m5=8
bf=b+m5
m6=base.B2i32(128<uint32(m4))
fb= *_i32(a,uint32(bf)+4)
fc=base.I32_div_s(fb,m5)
zO= *_i32(a,uint32(bf))
fd=fc+zO
m7=fb-fc<<3
if m7==0{goto fu
}
zQ=int32(*_u8(a,uint32(fd)))
m8=7-m7
zR=zQ&base.I32_rotl(int32(-2),m8)
*_u8(a,uint32(fd))=uint8(zR)
zS= *_i32(a,uint32(bf))
m9=zS+fc
zT=int32(*_u8(a,uint32(m9)))
zU=int32(int64(zT)|int64(m6<<(uint(m8)%32)))
*_u8(a,uint32(m9))=uint8(zU)
fv: *_i32(a,uint32(bf)+4)=fb+1
Y:if mW!=0{i=p
goto d
}
na= *_i32(a,uint32(l0)+uint32(_consts[62]))
nb= *_i32(a,uint32(na)+96)
nc= *_i32(a,uint32(na)+100)
if nb<nc{goto fw
}
nd=nc
fx:if nd==0{i=p
goto d
}
if bd!=0{i=p
goto d
}
ne=8
bg=b+ne
zV= *_i32(a,uint32(l0)+uint32(_consts[159]))
zW= *_i32(a,uint32(l0)+uint32(_consts[158]))
nf=base.B2i32(zV!=zW)
fe= *_i32(a,uint32(bg)+4)
ff=base.I32_div_s(fe,ne)
zX= *_i32(a,uint32(bg))
fg=ff+zX
ng=fe-ff<<3
if ng==0{goto fy
}
zZ=int32(*_u8(a,uint32(fg)))
nh=7-ng
z0=zZ&base.I32_rotl(int32(-2),nh)
*_u8(a,uint32(fg))=uint8(z0)
z1= *_i32(a,uint32(bg))
ni=z1+ff
z2=int32(*_u8(a,uint32(ni)))
z3=int32(int64(z2)|int64(nf<<(uint(nh)%32)))
*_u8(a,uint32(ni))=uint8(z3)
fz: *_i32(a,uint32(bg)+4)=fe+1
i=p
goto d
fs:mZ=8
be=b+mZ
zG= *_i32(a,uint32(l0)+uint32(_consts[158]))
m0=base.B2i32(64<zG)
e8= *_i32(a,uint32(be)+4)
e9=base.I32_div_s(e8,mZ)
zH= *_i32(a,uint32(be))
fa=e9+zH
m1=e8-e9<<3
if m1==0{goto fA
}
zJ=int32(*_u8(a,uint32(fa)))
m2=7-m1
zK=zJ&base.I32_rotl(int32(-2),m2)
*_u8(a,uint32(fa))=uint8(zK)
zL= *_i32(a,uint32(be))
m3=zL+e9
zM=int32(*_u8(a,uint32(m3)))
zN=int32(int64(zM)|int64(m0<<(uint(m2)%32)))
*_u8(a,uint32(m3))=uint8(zN)
fB: *_i32(a,uint32(be)+4)=e8+1
goto ft
fA:zI=m0<<7
*_u8(a,uint32(fa))=uint8(zI)
goto fB
fu:zP=m6<<7
*_u8(a,uint32(fd))=uint8(zP)
goto fv
fw:nd=nb
goto fx
fy:zY=nf<<7
*_u8(a,uint32(fg))=uint8(zY)
goto fz
eW:nj=0
goto eX
eY:nk=8
bh=b+nk
nl=int32(*_u8(a,uint32(U)+uint32(_consts[160])))
fh= *_i32(a,uint32(bh)+4)
fi=base.I32_div_s(fh,nk)
z4= *_i32(a,uint32(bh))
fj=fi+z4
nm=fh-fi<<3
if nm==0{goto fC
}
z6=int32(*_u8(a,uint32(fj)))
nn=7-nm
z7=z6&base.I32_rotl(int32(-2),nn)
*_u8(a,uint32(fj))=uint8(z7)
z8= *_i32(a,uint32(bh))
no=z8+fi
z9=int32(*_u8(a,uint32(no)))
Aa=int32(int64(z9)|int64(nl<<(uint(nn)%32)))
*_u8(a,uint32(no))=uint8(Aa)
fD: *_i32(a,uint32(bh)+4)=fh+1
np=8
bi=b+np
nq=int32(*_u8(a,uint32(U)+uint32(_consts[161])))
fk= *_i32(a,uint32(bi)+4)
fl=base.I32_div_s(fk,np)
Ab= *_i32(a,uint32(bi))
fm=fl+Ab
nr=fk-fl<<3
if nr==0{goto fE
}
Ad=int32(*_u8(a,uint32(fm)))
ns=7-nr
Ae=Ad&base.I32_rotl(int32(-2),ns)
*_u8(a,uint32(fm))=uint8(Ae)
Af= *_i32(a,uint32(bi))
nt=Af+fl
Ag=int32(*_u8(a,uint32(nt)))
Ah=int32(int64(Ag)|int64(nq<<(uint(ns)%32)))
*_u8(a,uint32(nt))=uint8(Ah)
fF: *_i32(a,uint32(bi)+4)=fk+1
goto eZ
fC:z5=nl<<7
*_u8(a,uint32(fj))=uint8(z5)
goto fD
fE:Ac=nq<<7
*_u8(a,uint32(fm))=uint8(Ac)
goto fF
e0:nu=0
goto e1
e2:nv=nj
goto e3
eD:nw=8
bj=b+nw
Aj=int32(*_u8(a,uint32(l0)+uint32(_consts[162])))
nx=base.B2i32(Aj==2)
fn= *_i32(a,uint32(bj)+4)
fo=base.I32_div_s(fn,nw)
Ak= *_i32(a,uint32(bj))
fp=fo+Ak
ny=fn-fo<<3
if ny==0{goto fG
}
Am=int32(*_u8(a,uint32(fp)))
nz=7-ny
An=Am&base.I32_rotl(int32(-2),nz)
*_u8(a,uint32(fp))=uint8(An)
Ao= *_i32(a,uint32(bj))
nA=Ao+fo
Ap=int32(*_u8(a,uint32(nA)))
Aq=int32(int64(Ap)|int64(nx<<(uint(nz)%32)))
*_u8(a,uint32(nA))=uint8(Aq)
fH: *_i32(a,uint32(bj)+4)=fn+1
goto eE
fG:Al=nx<<7
*_u8(a,uint32(fp))=uint8(Al)
goto fH
eF:nB=8
bk=b+nB
As=int32(*_u8(a,uint32(l0)+uint32(_consts[163])))
nC=base.B2i32(As==2)
fq= *_i32(a,uint32(bk)+4)
fr=base.I32_div_s(fq,nB)
At= *_i32(a,uint32(bk))
fs=fr+At
nD=fq-fr<<3
if nD==0{goto fI
}
Av=int32(*_u8(a,uint32(fs)))
nE=7-nD
Aw=Av&base.I32_rotl(int32(-2),nE)
*_u8(a,uint32(fs))=uint8(Aw)
Ax= *_i32(a,uint32(bk))
nF=Ax+fr
Ay=int32(*_u8(a,uint32(nF)))
Az=int32(int64(Ay)|int64(nC<<(uint(nE)%32)))
*_u8(a,uint32(nF))=uint8(Az)
fJ: *_i32(a,uint32(bk)+4)=fq+1
goto eG
fI:Au=nC<<7
*_u8(a,uint32(fs))=uint8(Au)
goto fJ
eH:nG=8
bl=b+nG
nH= *_i32(a,uint32(l0)+uint32(_consts[164]))
ft= *_i32(a,uint32(bl)+4)
fu=base.I32_div_s(ft,nG)
AB= *_i32(a,uint32(bl))
fv=fu+AB
nI=ft-fu<<3
if nI==0{goto fK
}
AD=int32(*_u8(a,uint32(fv)))
nJ=7-nI
AE=AD&base.I32_rotl(int32(-2),nJ)
*_u8(a,uint32(fv))=uint8(AE)
AF= *_i32(a,uint32(bl))
nK=AF+fu
AG=int32(*_u8(a,uint32(nK)))
AH=int32(int64(AG)|int64(nH<<(uint(nJ)%32)))
*_u8(a,uint32(nK))=uint8(AH)
fL: *_i32(a,uint32(bl)+4)=ft+1
goto eI
fK:AC=nH<<7
*_u8(a,uint32(fv))=uint8(AC)
goto fL
eJ:AN=nM<<7
*_u8(a,uint32(fy))=uint8(AN)
goto eK
eL:AU=nR<<7
*_u8(a,uint32(fB))=uint8(AU)
goto eM
X:BR=int32(*_u8(a,uint32(d)+109))
if BR==0{goto f
}
BS= *_i32(a,uint32(l0)+uint32(_consts[68]))
if BS==0{goto fM
}
fN:ps=8
bG=b+ps
c= *_i32(a,uint32(l0)+uint32(_consts[165]))
pt= *_i32(a,uint32(c)+568)
gq= *_i32(a,uint32(bG)+4)
gr=base.I32_div_s(gq,ps)
BU= *_i32(a,uint32(bG))
gs=gr+BU
pu=gq-gr<<3
if pu==0{goto fO
}
BW=int32(*_u8(a,uint32(gs)))
pv=7-pu
BX=BW&base.I32_rotl(int32(-2),pv)
*_u8(a,uint32(gs))=uint8(BX)
BY= *_i32(a,uint32(bG))
pw=BY+gr
BZ=int32(*_u8(a,uint32(pw)))
B0=int32(int64(BZ)|int64(pt<<(uint(pv)%32)))
*_u8(a,uint32(pw))=uint8(B0)
fP: *_i32(a,uint32(bG)+4)=gq+1
B1= *_i32(a,uint32(c)+568)
if B1==0{goto f
}
B2=int32(*_u16(a,uint32(c)+1212))
gt=16
fQ:if 0<gt{goto fR
}
B3=int32(*_u8(a,uint32(l0)+uint32(_consts[67])))
if B3==1{goto fS
}
fT:Cb= *_i32(a,uint32(c)+572)
if Cb==0{goto fU
}
CJ= *_i32(a,uint32(c)+688)
g4=4
fV:if 0<g4{goto fW
}
g5=0
bJ=c+580
fX:CK= *_i32(a,uint32(c)+688)
if CK<=g5{goto fY
}
qz=8
C7= *_i32(a,uint32(bJ-4))
hi=qz
fZ:if 0<hi{goto f0
}
qC=8
C8= *_i32(a,uint32(bJ))
hj=qC
f1:if 0<hj{goto f2
}
g5=g5+1
bJ=bJ+8
goto fX
eO:A2=nZ<<7
*_u8(a,uint32(fF))=uint8(A2)
goto eP
eQ:if fC!=0{goto f3
}
j=25353280
f4:n3=8
bp=b+n3
fG=base.B2i32(g==2)
fH= *_i32(a,uint32(bp)+4)
fI=base.I32_div_s(fH,n3)
A8= *_i32(a,uint32(bp))
fJ=fI+A8
n4=fH-fI<<3
if n4==0{goto f5
}
Ba=int32(*_u8(a,uint32(fJ)))
n5=7-n4
Bb=Ba&base.I32_rotl(int32(-2),n5)
*_u8(a,uint32(fJ))=uint8(Bb)
Bc= *_i32(a,uint32(bp))
n6=Bc+fI
Bd=int32(*_u8(a,uint32(n6)))
Be=int32(int64(Bd)|int64(fG<<(uint(n5)%32)))
*_u8(a,uint32(n6))=uint8(Be)
f6: *_i32(a,uint32(bp)+4)=fH+1
if fG==0{goto f7
}
f8:W=b+8
Bm= *_i32(a,uint32(j)+8)
fN=1
oc=32768
Bn= *_i32(a,uint32(q)+uint32(_consts[166]))
od=4096
oe=base.I32_extend16_s(int32(uint32(Bn)>>(uint(fN)%32))^oc)+od
fO=8193
of=base.I32_extend16_s(int32(uint32(Bm)>>(uint(fN)%32))^oc)+od
og=of&65535
if uint32(og<<(uint(fN)%32))<=uint32(fO){goto f9
}
oh=8192
oi=65535
Bp=Fn27480(m,(oh-of)&oi,(oh-oe)&oi)
a=m.M
X=Bp
ga:oj=0
br=oj
v=oj
gb:ok=3
if br!=0{goto gc
}
bs=ok
gd:if fO<=int32(int64(v)+int64(ok<<(uint(bs)%32))){goto ge
}
on=1
fT=int32(int64(on<<(uint(bs)%32))+int64(v))
Bq=base.B2i32(fT<=X)
Fn27475(m,W,Bq)
a=m.M
if fT<=X{br=br+on
v=fT
goto gb
}
Fn27476(m,W,X-v,bs)
a=m.M
A:Y=b+8
Br= *_i32(a,uint32(j)+12)
fU=1
Bs= *_i32(a,uint32(q)+uint32(_consts[167]))
oo=4096
op=base.I32_extend16_s(int32(uint32(Bs)>>(uint(fU)%32)))+oo
fV=8193
oq=base.I32_extend16_s(int32(uint32(Br)>>(uint(fU)%32)))+oo
or=oq&65535
if uint32(or<<(uint(fU)%32))<=uint32(fV){goto gf
}
os=8192
ot=65535
Bu=Fn27480(m,(os-oq)&ot,(os-op)&ot)
a=m.M
Z=Bu
gg:ou=0
bt=ou
w=ou
gh:ov=3
if bt!=0{goto gi
}
bu=ov
gj:if fV<=int32(int64(w)+int64(ov<<(uint(bu)%32))){goto gk
}
oy=1
f0=int32(int64(oy<<(uint(bu)%32))+int64(w))
Bv=base.B2i32(f0<=Z)
Fn27475(m,Y,Bv)
a=m.M
if f0<=Z{bt=bt+oy
w=f0
goto gh
}
Fn27476(m,Y,Z-w,bu)
a=m.M
B:if uint32(g)<3{goto g
}
aa=b+8
Bw= *_i32(a,uint32(j)+16)
f1=1
Bx= *_i32(a,uint32(q)+uint32(_consts[168]))
oz=4096
oA=base.I32_extend16_s(int32(uint32(Bx)>>(uint(f1)%32)))+oz
f2=8193
oB=base.I32_extend16_s(int32(uint32(Bw)>>(uint(f1)%32)))+oz
oC=oB&65535
if uint32(oC<<(uint(f1)%32))<=uint32(f2){goto gl
}
oD=8192
oE=65535
Bz=Fn27480(m,(oD-oB)&oE,(oD-oA)&oE)
a=m.M
ab=Bz
gm:oF=0
bv=oF
x=oF
gn:oG=3
if bv!=0{goto gp
}
bw=oG
gq:if f2<=int32(int64(x)+int64(oG<<(uint(bw)%32))){goto gr
}
oJ=1
f7=int32(int64(oJ<<(uint(bw)%32))+int64(x))
BA=base.B2i32(f7<=ab)
Fn27475(m,aa,BA)
a=m.M
if f7<=ab{bv=bv+oJ
x=f7
goto gn
}
Fn27476(m,aa,ab-x,bw)
a=m.M
C:ac=b+8
BB= *_i32(a,uint32(j)+20)
f8=1
oK=32768
BC= *_i32(a,uint32(q)+uint32(_consts[169]))
oL=4096
oM=base.I32_extend16_s(int32(uint32(BC)>>(uint(f8)%32))^oK)+oL
f9=8193
oN=base.I32_extend16_s(int32(uint32(BB)>>(uint(f8)%32))^oK)+oL
oO=oN&65535
if uint32(oO<<(uint(f8)%32))<=uint32(f9){goto gs
}
oP=8192
oQ=65535
BE=Fn27480(m,(oP-oN)&oQ,(oP-oM)&oQ)
a=m.M
ad=BE
gt:oR=0
bx=oR
y=oR
gu:oS=3
if bx!=0{goto gv
}
by=oS
gw:if f9<=int32(int64(y)+int64(oS<<(uint(by)%32))){goto gx
}
oV=1
ge=int32(int64(oV<<(uint(by)%32))+int64(y))
BF=base.B2i32(ge<=ad)
Fn27475(m,ac,BF)
a=m.M
if ge<=ad{bx=bx+oV
y=ge
goto gu
}
Fn27476(m,ac,ad-y,by)
a=m.M
g:ae=b+8
bz=1
BG=base.B2i32(g==bz)
if g==bz{goto gy
}
af=4097
gz:BH= *_i32(a,uint32(j))
if g==bz{goto gA
}
ag=10
gB:BI= *_i32(a,uint32(q)+uint32(_consts[170]))
bA=1
oW=af-bA
oX=base.I32_extend16_s(BI>>(uint(ag)%32))+oW
oY=af<<(uint(bA)%32)
oZ=oY-bA
o0=65535
o1=oZ&o0
o2=base.I32_extend16_s(BH>>(uint(ag)%32))+oW
o3=o2&o0
if uint32(o3<<(uint(bA)%32))<=uint32(o1){goto gC
}
o4=oY-2
o5=65535
BK=Fn27480(m,(o4-o2)&o5,(o4-oX)&o5)
a=m.M
ah=BK
gD:o6=0
bB=o6
z=o6
gE:o7=3
if bB!=0{goto gF
}
bC=o7
gG:if o1<=int32(int64(z)+int64(o7<<(uint(bC)%32))){goto gH
}
pa=1
gj=int32(int64(pa<<(uint(bC)%32))+int64(z))
BL=base.B2i32(gj<=ah)
Fn27475(m,ae,BL)
a=m.M
if gj<=ah{bB=bB+pa
z=gj
goto gE
}
Fn27476(m,ae,ah-z,bC)
a=m.M
D:ai=b+8
BM= *_i32(a,uint32(j)+4)
BN= *_i32(a,uint32(q)+uint32(_consts[171]))
bD=1
pb=af-bD
pc=base.I32_extend16_s(BN>>(uint(ag)%32))+pb
pd=af<<(uint(bD)%32)
pe=pd-bD
pf=65535
pg=pe&pf
ph=base.I32_extend16_s(BM>>(uint(ag)%32))+pb
pi=ph&pf
if uint32(pi<<(uint(bD)%32))<=uint32(pg){goto gI
}
pj=pd-2
pk=65535
BP=Fn27480(m,(pj-ph)&pk,(pj-pc)&pk)
a=m.M
aj=BP
gJ:pl=0
bE=pl
A=pl
gK:pm=3
if bE!=0{goto gL
}
bF=pm
gM:if pg<=int32(int64(A)+int64(pm<<(uint(bF)%32))){goto gN
}
pp=1
gp=int32(int64(pp<<(uint(bF)%32))+int64(A))
BQ=base.B2i32(gp<=aj)
Fn27475(m,ai,BQ)
a=m.M
if gp<=aj{bE=bE+pp
A=gp
goto gK
}
Fn27476(m,ai,aj-A,bF)
a=m.M
E:pq=j
goto eR
f3:j=V+fC+308
goto f4
f5:A9=fG<<7
*_u8(a,uint32(fJ))=uint8(A9)
goto f6
f7:n7=8
bq=b+n7
n8=base.B2i32(g==1)
fK= *_i32(a,uint32(bq)+4)
fL=base.I32_div_s(fK,n7)
Bf= *_i32(a,uint32(bq))
fM=fL+Bf
n9=fK-fL<<3
if n9==0{goto gO
}
Bh=int32(*_u8(a,uint32(fM)))
oa=7-n9
Bi=Bh&base.I32_rotl(int32(-2),oa)
*_u8(a,uint32(fM))=uint8(Bi)
Bj= *_i32(a,uint32(bq))
ob=Bj+fL
Bk=int32(*_u8(a,uint32(ob)))
Bl=int32(int64(Bk)|int64(n8<<(uint(oa)%32)))
*_u8(a,uint32(ob))=uint8(Bl)
gP: *_i32(a,uint32(bq)+4)=fK+1
if g==1{goto g
}
goto f8
gO:Bg=n8<<7
*_u8(a,uint32(fM))=uint8(Bg)
goto gP
f9:Bo=Fn27480(m,og,oe&65535)
a=m.M
X=Bo
goto ga
gc:bs=br+2
goto gd
ge:fP=(fO-v)&65535
if uint32(fP)<2{goto A
}
fQ=(X-v)&65535
fR=base.I32_clz(fP)^31
fS=int32(2)<<(uint(fR)%32)-fP
if!(fQ<fS){ol=fQ-fS
om=1
Fn27476(m,W,int32(uint32(ol)>>(uint(om)%32))+fS,fR)
a=m.M
Fn27475(m,W,ol&om)
a=m.M
goto A
}
Fn27476(m,W,fQ,fR)
a=m.M
goto A
gf:Bt=Fn27480(m,or,op&65535)
a=m.M
Z=Bt
goto gg
gi:bu=bt+2
goto gj
gk:fW=(fV-w)&65535
if uint32(fW)<2{goto B
}
fX=(Z-w)&65535
fY=base.I32_clz(fW)^31
fZ=int32(2)<<(uint(fY)%32)-fW
if!(fX<fZ){ow=fX-fZ
ox=1
Fn27476(m,Y,int32(uint32(ow)>>(uint(ox)%32))+fZ,fY)
a=m.M
Fn27475(m,Y,ow&ox)
a=m.M
goto B
}
Fn27476(m,Y,fX,fY)
a=m.M
goto B
gl:By=Fn27480(m,oC,oA&65535)
a=m.M
ab=By
goto gm
gp:bw=bv+2
goto gq
gr:f3=(f2-x)&65535
if uint32(f3)<2{goto C
}
f4=(ab-x)&65535
f5=base.I32_clz(f3)^31
f6=int32(2)<<(uint(f5)%32)-f3
if!(f4<f6){oH=f4-f6
oI=1
Fn27476(m,aa,int32(uint32(oH)>>(uint(oI)%32))+f6,f5)
a=m.M
Fn27475(m,aa,oH&oI)
a=m.M
goto C
}
Fn27476(m,aa,f4,f5)
a=m.M
goto C
gs:BD=Fn27480(m,oO,oM&65535)
a=m.M
ad=BD
goto gt
gv:by=bx+2
goto gw
gx:ga=(f9-y)&65535
if uint32(ga)<2{goto g
}
gb=(ad-y)&65535
gc=base.I32_clz(ga)^31
gd=int32(2)<<(uint(gc)%32)-ga
if!(gb<gd){oT=gb-gd
oU=1
Fn27476(m,ac,int32(uint32(oT)>>(uint(oU)%32))+gd,gc)
a=m.M
Fn27475(m,ac,oT&oU)
a=m.M
goto g
}
Fn27476(m,ac,gb,gc)
a=m.M
goto g
gy:af=int32(int64(int32(256)<<(uint(nW)%32))|int64(bz))
goto gz
gA:ag=14-nW
goto gB
gC:BJ=Fn27480(m,o3,oX&65535)
a=m.M
ah=BJ
goto gD
gF:bC=bB+2
goto gG
gH:gf=(oZ-z)&65535
if uint32(gf)<2{goto D
}
gg=(ah-z)&65535
gh=base.I32_clz(gf)^31
gi=int32(2)<<(uint(gh)%32)-gf
if!(gg<gi){o8=gg-gi
o9=1
Fn27476(m,ae,int32(uint32(o8)>>(uint(o9)%32))+gi,gh)
a=m.M
Fn27475(m,ae,o8&o9)
a=m.M
goto D
}
Fn27476(m,ae,gg,gh)
a=m.M
goto D
gI:BO=Fn27480(m,pi,pc&65535)
a=m.M
aj=BO
goto gJ
gL:bF=bE+2
goto gM
gN:gk=(pe-A)&65535
if uint32(gk)<2{goto E
}
gl=(aj-A)&65535
gm=base.I32_clz(gk)^31
gn=int32(2)<<(uint(gm)%32)-gk
if!(gl<gn){pn=gl-gn
po=1
Fn27476(m,ai,int32(uint32(pn)>>(uint(po)%32))+gn,gm)
a=m.M
Fn27475(m,ai,pn&po)
a=m.M
goto E
}
Fn27476(m,ai,gl,gm)
a=m.M
goto E
f:DG= *_i32(a,uint32(l0)+uint32(_consts[172]))
if DG==0{goto e
}
DH= *_i32(a,uint32(b)+12)
rA=DH&7
if rA!=0{goto gQ
}
gR:DO= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l2))=DO
DI= *_i32(a,uint32(l0)+uint32(_consts[88]))
DJ= *_i32(a,uint32(l0)+uint32(_consts[107]))
if DI*DJ<2{goto e
}
hK=2
gS:if 0<hK{goto gT
}
hL=2
gU:if 0<hL{goto gV
}
goto e
fM:BT= *_i32(a,uint32(l0)+uint32(_consts[69]))
if BT==0{goto f
}
goto fN
fO:BV=pt<<7
*_u8(a,uint32(gs))=uint8(BV)
goto fP
fR:px=1
py=gt-px
Fn27475(m,b+8,int32(uint32(B2)>>(uint(py)%32))&px)
a=m.M
gt=py
goto fQ
fS:pz=8
bH=b+pz
pA= *_i32(a,uint32(c)+572)
gu= *_i32(a,uint32(bH)+4)
gv=base.I32_div_s(gu,pz)
B4= *_i32(a,uint32(bH))
gw=gv+B4
pB=gu-gv<<3
if pB==0{goto gW
}
B6=int32(*_u8(a,uint32(gw)))
pC=7-pB
B7=B6&base.I32_rotl(int32(-2),pC)
*_u8(a,uint32(gw))=uint8(B7)
B8= *_i32(a,uint32(bH))
pD=B8+gv
B9=int32(*_u8(a,uint32(pD)))
Ca=int32(int64(B9)|int64(pA<<(uint(pC)%32)))
*_u8(a,uint32(pD))=uint8(Ca)
gX: *_i32(a,uint32(bH)+4)=gu+1
goto fT
gW:B5=pA<<7
*_u8(a,uint32(gw))=uint8(B5)
goto gX
fU:bI=0
pE=pr
gY:if bI==28{p9=pE
goto Z
}
gx= *_i32(a,uint32(bI+(l0+243964)))
e= *_i32(a,uint32(l0+244140+gx<<2))
Cc=int32(*_u8(a,uint32(e)+564))
if Cc==0{goto a
}
Cd= *_i32(a,uint32(c)+568)
Ce= *_i32(a,uint32(e)+568)
if Cd!=Ce{goto a
}
pF= *_i32(a,uint32(c)+688)
Cf= *_i32(a,uint32(e)+688)
if pF!=Cf{goto a
}
pG=pF<<4
gy=0
if pG==gy{gC=gy
goto aa
}
gz=c+576
gA=e+576
pH=pG
gZ:pI=int32(*_u8(a,uint32(gz)))
pJ=int32(*_u8(a,uint32(gA)))
if pI==pJ{goto g0
}
gC=pI-pJ
aa:if gC!=0{goto a
}
pL= *_i32(a,uint32(c)+772)
Cg= *_i32(a,uint32(e)+772)
if pL!=Cg{goto a
}
pM=pL<<4
gD=0
if pM==gD{gH=gD
goto ab
}
gE=c+692
gF=e+692
pN=pM
g1:pO=int32(*_u8(a,uint32(gE)))
pP=int32(*_u8(a,uint32(gF)))
if pO==pP{goto g2
}
gH=pO-pP
ab:if gH!=0{goto a
}
pR= *_i32(a,uint32(c)+856)
Ch= *_i32(a,uint32(e)+856)
if pR!=Ch{goto a
}
pS=pR<<4
gI=0
if pS==gI{gM=gI
goto ac
}
gJ=c+776
gK=e+776
pT=pS
g3:pU=int32(*_u8(a,uint32(gJ)))
pV=int32(*_u8(a,uint32(gK)))
if pU==pV{goto g4
}
gM=pU-pV
ac:if gM!=0{goto a
}
Ci= *_i32(a,uint32(c)+860)
Cj= *_i32(a,uint32(e)+860)
if Ci!=Cj{goto a
}
gN= *_i32(a,uint32(c)+864)
Ck= *_i32(a,uint32(e)+864)
if gN!=Ck{goto a
}
B=gN*(gN+1)<<3
gO=0
if B==gO{gS=gO
goto ad
}
gP=c+868
gQ=e+868
pX=B
g5:pY=int32(*_u8(a,uint32(gP)))
pZ=int32(*_u8(a,uint32(gQ)))
if pY==pZ{goto g6
}
gS=pY-pZ
ad:if gS!=0{goto a
}
gT=0
if B==gT{gX=gT
goto ae
}
gU=c+964
gV=e+964
p1=B
g7:p2=int32(*_u8(a,uint32(gU)))
p3=int32(*_u8(a,uint32(gV)))
if p2==p3{goto g8
}
gX=p2-p3
ae:if gX!=0{goto a
}
gY=0
if B==gY{g2=gY
goto af
}
gZ=c+1064
g0=e+1064
p5=B
g9:p6=int32(*_u8(a,uint32(gZ)))
p7=int32(*_u8(a,uint32(g0)))
if p6==p7{goto ha
}
g2=p6-p7
af:if g2!=0{goto a
}
Cl= *_i32(a,uint32(c)+1164)
Cm= *_i32(a,uint32(e)+1164)
if Cl!=Cm{goto a
}
Cn= *_i32(a,uint32(c)+1168)
Co= *_i32(a,uint32(e)+1168)
if Cn!=Co{goto a
}
Cp= *_i32(a,uint32(c)+1172)
Cq= *_i32(a,uint32(e)+1172)
if Cp!=Cq{goto a
}
Cr= *_i32(a,uint32(c)+1176)
Cs= *_i32(a,uint32(e)+1176)
if Cr!=Cs{goto a
}
Ct= *_i32(a,uint32(c)+1180)
Cu= *_i32(a,uint32(e)+1180)
if Ct!=Cu{goto a
}
Cv= *_i32(a,uint32(c)+1184)
Cw= *_i32(a,uint32(e)+1184)
if Cv!=Cw{goto a
}
Cx= *_i32(a,uint32(c)+1188)
Cy= *_i32(a,uint32(e)+1188)
if Cx!=Cy{goto a
}
Cz= *_i32(a,uint32(c)+1192)
CA= *_i32(a,uint32(e)+1192)
if Cz!=CA{goto a
}
CB= *_i32(a,uint32(c)+1196)
CC= *_i32(a,uint32(e)+1196)
if CB!=CC{goto a
}
CD= *_i32(a,uint32(c)+1200)
CE= *_i32(a,uint32(e)+1200)
if CD!=CE{goto a
}
CF= *_i32(a,uint32(c)+1204)
CG= *_i32(a,uint32(e)+1204)
if CF!=CG{goto a
}
CH= *_i32(a,uint32(c)+1208)
CI= *_i32(a,uint32(e)+1208)
if CH==CI{p9=gx
goto Z
}
a:bI=bI+4
pE=gx
goto gY
hb:g3=3
hc:if 0<g3{goto hd
}
goto f
Z:goto hb
g0:gB=1
pK=pH-gB
if pK!=0{gz=gz+gB
gA=gA+gB
pH=pK
goto gZ
}
gC=gy
goto aa
g2:gG=1
pQ=pN-gG
if pQ!=0{gE=gE+gG
gF=gF+gG
pN=pQ
goto g1
}
gH=gD
goto ab
g4:gL=1
pW=pT-gL
if pW!=0{gJ=gJ+gL
gK=gK+gL
pT=pW
goto g3
}
gM=gI
goto ac
g6:gR=1
p0=pX-gR
if p0!=0{gP=gP+gR
gQ=gQ+gR
pX=p0
goto g5
}
gS=gO
goto ad
g8:gW=1
p4=p1-gW
if p4!=0{gU=gU+gW
gV=gV+gW
p1=p4
goto g7
}
gX=gT
goto ae
ha:g1=1
p8=p5-g1
if p8!=0{gZ=gZ+g1
g0=g0+g1
p5=p8
goto g9
}
g2=gY
goto af
hd:qa=1
qb=g3-qa
Fn27475(m,b+8,int32(uint32(p9)>>(uint(qb)%32))&qa)
a=m.M
g3=qb
goto hc
fW:qc=1
qd=g4-qc
Fn27475(m,b+8,int32(uint32(CJ)>>(uint(qd)%32))&qc)
a=m.M
g4=qd
goto fV
he:qF=8
C9= *_i32(a,uint32(c)+860)
hk=2
hf:if 0<hk{goto hg
}
Da= *_i32(a,uint32(c)+864)
hl=2
hh:if 0<hl{goto hi
}
qK= *_i32(a,uint32(c)+864)
qL=1
bN=qK*(qK+qL)<<(uint(qL)%32)
qM= *_i32(a,uint32(c)+688)
if qM==0{goto ag
}
qN=0
if qN<bN{goto hj
}
qO=qN
hk:hm=c+868
hn=qO
hl:if hn==0{goto ag
}
qP=8
Db= *_i32(a,uint32(hm))
ho=qP
hm:if 0<ho{goto hn
}
hm=hm+4
hn=hn-1
goto hl
h:goto he
fY:CL= *_i32(a,uint32(l0)+uint32(_consts[62]))
CM=int32(*_u8(a,uint32(CL)+77))
if CM!=0{goto h
}
qe=8
bK=b+qe
qf= *_i32(a,uint32(c)+1204)
g6= *_i32(a,uint32(bK)+4)
g7=base.I32_div_s(g6,qe)
CN= *_i32(a,uint32(bK))
g8=g7+CN
qg=g6-g7<<3
if qg==0{goto ho
}
CP=int32(*_u8(a,uint32(g8)))
qh=7-qg
CQ=CP&base.I32_rotl(int32(-2),qh)
*_u8(a,uint32(g8))=uint8(CQ)
CR= *_i32(a,uint32(bK))
qi=CR+g7
CS=int32(*_u8(a,uint32(qi)))
CT=int32(int64(CS)|int64(qf<<(uint(qh)%32)))
*_u8(a,uint32(qi))=uint8(CT)
hp: *_i32(a,uint32(bK)+4)=g6+1
g9= *_i32(a,uint32(l0)+uint32(_consts[62]))
CU=int32(*_u8(a,uint32(g9)+77))
if CU!=0{goto h
}
CV= *_i32(a,uint32(c)+1204)
if CV!=0{goto h
}
CW= *_i32(a,uint32(g9)+96)
if CW!=1{goto ah
}
CX= *_i32(a,uint32(g9)+100)
if CX!=1{goto ah
}
CY= *_i32(a,uint32(c)+688)
if CY==0{goto h
}
ah:CZ= *_i32(a,uint32(c)+772)
ha=4
hq:if 0<ha{goto hr
}
hb=0
bL=c+696
hs:C0= *_i32(a,uint32(c)+772)
if C0<=hb{goto ht
}
qt=8
C5= *_i32(a,uint32(bL-4))
hg=qt
hu:if 0<hg{goto hv
}
qw=8
C6= *_i32(a,uint32(bL))
hh=qw
hw:if 0<hh{goto hx
}
hb=hb+1
bL=bL+8
goto hs
ho:CO=qf<<7
*_u8(a,uint32(g8))=uint8(CO)
goto hp
hr:qj=1
qk=ha-qj
Fn27475(m,b+8,int32(uint32(CZ)>>(uint(qk)%32))&qj)
a=m.M
ha=qk
goto hq
ht:C1= *_i32(a,uint32(c)+856)
hc=4
hy:if 0<hc{goto hz
}
hd=0
bM=c+780
hA:C2= *_i32(a,uint32(c)+856)
if C2<=hd{goto h
}
qn=8
C3= *_i32(a,uint32(bM-4))
he=qn
hB:if 0<he{goto hC
}
qq=8
C4= *_i32(a,uint32(bM))
hf=qq
hD:if 0<hf{goto hE
}
hd=hd+1
bM=bM+8
goto hA
hz:ql=1
qm=hc-ql
Fn27475(m,b+8,int32(uint32(C1)>>(uint(qm)%32))&ql)
a=m.M
hc=qm
goto hy
hC:qo=1
qp=he-qo
Fn27475(m,b+qn,int32(uint32(C3)>>(uint(qp)%32))&qo)
a=m.M
he=qp
goto hB
hE:qr=1
qs=hf-qr
Fn27475(m,b+qq,int32(uint32(C4)>>(uint(qs)%32))&qr)
a=m.M
hf=qs
goto hD
hv:qu=1
qv=hg-qu
Fn27475(m,b+qt,int32(uint32(C5)>>(uint(qv)%32))&qu)
a=m.M
hg=qv
goto hu
hx:qx=1
qy=hh-qx
Fn27475(m,b+qw,int32(uint32(C6)>>(uint(qy)%32))&qx)
a=m.M
hh=qy
goto hw
f0:qA=1
qB=hi-qA
Fn27475(m,b+qz,int32(uint32(C7)>>(uint(qB)%32))&qA)
a=m.M
hi=qB
goto fZ
f2:qD=1
qE=hj-qD
Fn27475(m,b+qC,int32(uint32(C8)>>(uint(qE)%32))&qD)
a=m.M
hj=qE
goto f1
hg:qG=1
qH=hk-qG
Fn27475(m,b+qF,int32(uint32(C9-qF)>>(uint(qH)%32))&qG)
a=m.M
hk=qH
goto hf
hi:qI=1
qJ=hl-qI
Fn27475(m,b+8,int32(uint32(Da)>>(uint(qJ)%32))&qI)
a=m.M
hl=qJ
goto hh
ag:qS=0
qT=base.B2i32(qS<qM)
Dc= *_i32(a,uint32(c)+772)
if Dc==qS{goto hF
}
hG:qU=bN|qT
qV=0
if qV<qU{goto hH
}
qW=qV
hI:hp=c+964
hq=qW
hJ:if hq==0{goto ai
}
qX=8
De= *_i32(a,uint32(hp))
hr=qX
hK:if 0<hr{goto hL
}
hp=hp+4
hq=hq-1
goto hJ
hj:qO=bN
goto hk
hn:qQ=1
qR=ho-qQ
Fn27475(m,b+qP,int32(uint32(Db+128)>>(uint(qR)%32))&qQ)
a=m.M
ho=qR
goto hm
ai:Df= *_i32(a,uint32(c)+856)
if Df==0{goto hM
}
hN:q0=bN|qT
q1=0
if q1<q0{goto hO
}
q2=q1
hP:hs=c+1064
ht=q2
hQ:if ht==0{goto aj
}
q3=8
Dh= *_i32(a,uint32(hs))
hu=q3
hR:if 0<hu{goto hS
}
hs=hs+4
ht=ht-1
goto hQ
hF:Dd= *_i32(a,uint32(c)+1204)
if Dd==0{goto ai
}
goto hG
hH:qW=qU
goto hI
hL:qY=1
qZ=hr-qY
Fn27475(m,b+qX,int32(uint32(De+128)>>(uint(qZ)%32))&qY)
a=m.M
hr=qZ
goto hK
aj:Di= *_i32(a,uint32(c)+1164)
hv=2
hT:if 0<hv{goto hU
}
Dj= *_i32(a,uint32(c)+1208)
hw=2
hV:if 0<hw{goto hW
}
Dk= *_i32(a,uint32(c)+772)
if Dk!=0{goto hX
}
hY:Do= *_i32(a,uint32(c)+856)
if Do!=0{goto hZ
}
h0:rq=8
bO=b+rq
rr= *_i32(a,uint32(c)+1192)
hD= *_i32(a,uint32(bO)+4)
hE=base.I32_div_s(hD,rq)
Ds= *_i32(a,uint32(bO))
hF=hE+Ds
rs=hD-hE<<3
if rs==0{goto h1
}
Du=int32(*_u8(a,uint32(hF)))
rt=7-rs
Dv=Du&base.I32_rotl(int32(-2),rt)
*_u8(a,uint32(hF))=uint8(Dv)
Dw= *_i32(a,uint32(bO))
ru=Dw+hE
Dx=int32(*_u8(a,uint32(ru)))
Dy=int32(int64(Dx)|int64(rr<<(uint(rt)%32)))
*_u8(a,uint32(ru))=uint8(Dy)
h2: *_i32(a,uint32(bO)+4)=hD+1
rv=8
bP=b+rv
rw= *_i32(a,uint32(c)+1196)
hG= *_i32(a,uint32(bP)+4)
hH=base.I32_div_s(hG,rv)
Dz= *_i32(a,uint32(bP))
hI=hH+Dz
rx=hG-hH<<3
if rx==0{goto h3
}
DB=int32(*_u8(a,uint32(hI)))
ry=7-rx
DC=DB&base.I32_rotl(int32(-2),ry)
*_u8(a,uint32(hI))=uint8(DC)
DD= *_i32(a,uint32(bP))
rz=DD+hH
DE=int32(*_u8(a,uint32(rz)))
DF=int32(int64(DE)|int64(rw<<(uint(ry)%32)))
*_u8(a,uint32(rz))=uint8(DF)
h4: *_i32(a,uint32(bP)+4)=hG+1
goto f
hM:Dg= *_i32(a,uint32(c)+1204)
if Dg==0{goto aj
}
goto hN
hO:q2=q0
goto hP
hS:q4=1
q5=hu-q4
Fn27475(m,b+q3,int32(uint32(Dh+128)>>(uint(q5)%32))&q4)
a=m.M
hu=q5
goto hR
hU:q6=1
q7=hv-q6
Fn27475(m,b+8,int32(uint32(Di-6)>>(uint(q7)%32))&q6)
a=m.M
hv=q7
goto hT
hW:q8=1
q9=hw-q8
Fn27475(m,b+8,int32(uint32(Dj)>>(uint(q9)%32))&q8)
a=m.M
hw=q9
goto hV
hX:ra=8
Dl= *_i32(a,uint32(c)+1168)
hx=ra
h5:if 0<hx{goto h6
}
rd=8
Dm= *_i32(a,uint32(c)+1172)
hy=rd
h7:if 0<hy{goto h8
}
Dn= *_i32(a,uint32(c)+1176)
hz=9
h9:if 0<hz{goto ia
}
goto hY
h6:rb=1
rc=hx-rb
Fn27475(m,b+ra,int32(uint32(Dl)>>(uint(rc)%32))&rb)
a=m.M
hx=rc
goto h5
h8:re=1
rf=hy-re
Fn27475(m,b+rd,int32(uint32(Dm)>>(uint(rf)%32))&re)
a=m.M
hy=rf
goto h7
ia:rg=1
rh=hz-rg
Fn27475(m,b+8,int32(uint32(Dn)>>(uint(rh)%32))&rg)
a=m.M
hz=rh
goto h9
hZ:ri=8
Dp= *_i32(a,uint32(c)+1180)
hA=ri
ib:if 0<hA{goto ic
}
rl=8
Dq= *_i32(a,uint32(c)+1184)
hB=rl
id:if 0<hB{goto ie
}
Dr= *_i32(a,uint32(c)+1188)
hC=9
ig:if 0<hC{goto ih
}
goto h0
ic:rj=1
rk=hA-rj
Fn27475(m,b+ri,int32(uint32(Dp)>>(uint(rk)%32))&rj)
a=m.M
hA=rk
goto ib
ie:rm=1
rn=hB-rm
Fn27475(m,b+rl,int32(uint32(Dq)>>(uint(rn)%32))&rm)
a=m.M
hB=rn
goto id
ih:ro=1
rp=hC-ro
Fn27475(m,b+8,int32(uint32(Dr)>>(uint(rp)%32))&ro)
a=m.M
hC=rp
goto ig
h1:Dt=rr<<7
*_u8(a,uint32(hF))=uint8(Dt)
goto h2
h3:DA=rw<<7
*_u8(a,uint32(hI))=uint8(DA)
goto h4
gQ:rB=8
hJ=rB-rA
ii:if!(0<hJ){goto gR
}
rC=1
rD=hJ-rC
Fn27475(m,b+rB,int32(base.Ui32(int32(0))>>(uint(rD)%32))&rC)
a=m.M
hJ=rD
goto ii
gT:rE=1
rF=hK-rE
Fn27475(m,b+8,int32(base.Ui32(int32(0))>>(uint(rF)%32))&rE)
a=m.M
hK=rF
goto gS
gV:rG=1
rH=hL-rG
Fn27475(m,b+8,int32(base.Ui32(int32(0))>>(uint(rH)%32))&rG)
a=m.M
hL=rH
goto gU
a0:hM=b+8
DK=int32(*_u8(a,uint32(hM)+4))
if DK&7==0{goto ij
}
Fn27475(m,hM,1)
a=m.M
ik:goto a1
ij:Fn27476(m,hM,128,8)
a=m.M
goto ik
}
func Fn30767(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var i,ca,cb,cc,b,aG,cd,ce,al,aH,cf,l,aI,r,cg,ch int32
var aJ,ci,cj,aK,aL,aM,ck,cl,X,aN,L,aO,aP,cm,cn,co int32
var aQ,aR,aS,Y,aT,z,cp,cq,aU,cr,cs,ct,aV,aW,N,cu int32
var cv,cw,cx,cy,o,aX,am,cz,cA,aY,cB,aZ,cC,a0,cD,a1 int32
var cE,cF,A,an,ao,a2,B,s,t,a3,a4,e,u,v,a5,ap int32
var cG,cH,a6,aq,a7,cI,cJ,a8,O,cK,Z,cL,cM,cN,a9,cO int32
var cP,ba,cQ,cR,cS,bb,cT,cU,cV,P,bc,aa,ab,ac,ad,ar int32
var n,ae,af,ag,cW,c,bd,w,j,k,f,as,be,at,cX,cY int32
var cZ,c0,c1,c2,c3,c4,c5,c6,c7,c8,c9,da,db,dc,dd,de int32
var df,dg,p,au,bf,C,av,Q,aw,dh,ah,di,bg,dj,bh,dk int32
var ax,dl,bi,bj,D,dm,bk,dn,bl,bm,do,dp,dq,bn,ai,R int32
var bo,bp,bq,dr,ds,br,dt,du,bs,dv,dw,bt,dx,dy,bu,dz int32
var dA,bv,dB,dC,bw,dD,dE,bx,dF,dG,by,dH,dI,ay,bz,bA int32
var bB,bC,S,bD,az,dJ,bE,bF,dK,dL,dM,aA,bG,bH,bI,bJ int32
var E,F,G,T,dN,bK,bL,dO,dP,dQ,bM,dR,x,dS,d,aB int32
var aC,bN,dT,bO,dU,dV,aD,aE,bP,bQ,bR,dW,bS,q,bT,bU int32
var bV,bW,bX,bY,bZ,b0,b1,b2,U,dX,dY,H,I,b3,b4,b5 int32
var b6,aF,J,dZ,b7,aj,ak,d0,d1,d2,K,y,V,W,b8,d3 int32
var g,h int32
var b9 int64
_=dk
i=0
ca=m.G0
cb=m.G4
if ca-cb<65536{goto y
}
cc=m.G0
b=cc-272
m.G0=b
aG=0
*_i32(a,uint32(b)+4)=aG
if l1==aG{goto z
}
cd=int32(*_u8(a,uint32(l1)))
if cd&2!=0{goto A
}
al=i
B: *_u8(a,uint32(b)+3)=uint8(al)
aH=Fn30747(m,l0,l1,b+8)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
if aH!=0{B=aH
s=i
t=i
goto i
}
if l2<0{goto l
}
if l3!=0{goto l
}
E=6
F=i
G=i
e:T= *_i32(a,uint32(b)+8)
if T==0{goto m
}
dN=int32(*_u8(a,uint32(b)+3))
bK= *_i32(a,uint32(T)+28)
bL= *_i32(a,uint32(T)+24)
if bL!=0{goto C
}
D:if dN&255!=0{goto m
}
dP= *_i32(a,uint32(bK)+8)
m.T0[dP].(func(*base.Module,int32,int32))(m,bK,T)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
m:K=E
y=b
V=F
W=G
f:b8= *_i32(a,uint32(y)+4)
if b8==0{g=K
h=y
goto b
}
Fn30773(m,W,b8,V)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
g=K
h=y
b:m.G0=h+272
return g
y:base.Wasm_trap_unreachable()
for{}
z:g=6
h=b
goto b
A:ce= *_i32(a,uint32(l1)+16)
al=base.B2i32(ce!=0)
goto B
n:dR= *_i32(a,uint32(l)+4)
x=m.T0[dR].(func(*base.Module,int32,int32)int32)(m,l,12)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
if x==0{goto E
}
d= *_i32(a,uint32(b)+4)
*_i32(a,uint32(x)+8)=d
*_i32(a,uint32(x)+4)=0
aB= *_i32(a,uint32(d)+96)
aC= *_i32(a,uint32(aB)+20)
*_i32(a,uint32(x))=aC
if aC!=0{goto F
}
*_i32(a,uint32(aB)+16)=x
G: *_i32(a,uint32(aB)+20)=x
if 0<=l2{goto H
}
I:aD= *_i32(a,uint32(d)+8)
if aD&1==0{goto o
}
aE=int32(*_i16(a,uint32(d)+74))
if aE<0{goto J
}
bQ=aE
K:if aD&32!=0{goto o
}
*_u16(a,uint32(d)+78)=uint16(bQ)
o:if aD&2==0{goto p
}
bR= *_i32(a,uint32(d)+28)
if bR<=0{goto p
}
dW= *_i32(a,uint32(d)+32)
bS=bR
q=dW
L:bT=0
bU=int32(*_i16(a,uint32(q)))
if bU<bT{goto M
}
bX=bT
N:bY=q+8
bZ= *_i32(a,uint32(bY))
if bZ<0{goto O
}
P:b0=q+12
b1= *_i32(a,uint32(b0))
if b1<0{goto Q
}
R:if bX!=0{goto S
}
T:b2=bS-1
if b2!=0{bS=b2
q=q+16
goto L
}
p:U= *_i32(a,uint32(d)+128)
*_i32(a,uint32(U)+64)=1
*_i64(a,uint32(U)+16)=0
*_i64(a,uint32(U)+8)=281474976710656
*_i64(a,uint32(U))=65536
dX=255
*_u8(a,uint32(U)+56)=uint8(dX)
if l3!=0{goto U
}
Fn30772(m,d)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
g=0
h=b
goto b
q:bI=2
if aA&255==bI{goto V
}
bJ=aA
W:E=bJ
F=bG
G=bH
goto e
r:az=0
if bD!=0{g=az
h=b
goto b
}
dJ=int32(*_u8(a,uint32(b)+3))
bE= *_i32(a,uint32(S)+28)
bF= *_i32(a,uint32(S)+24)
if bF!=0{goto X
}
Y:if dJ&255!=0{g=az
h=b
goto b
}
dL= *_i32(a,uint32(bE)+8)
m.T0[dL].(func(*base.Module,int32,int32))(m,bE,S)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
g=az
h=b
goto b
s:if ay!=0{aA=ay
bG=bA
bH=bB
goto q
}
S=bz
bD=bC
goto r
j:cW=int32(*_u8(a,uint32(l1)))
if cW&4==0{ay=ar
bz=n
bA=ae
bB=af
bC=ag
goto s
}
c= *_i32(a,uint32(l0))
bd=0
*_i32(a,uint32(b)+12)=bd
w= *_i32(a,uint32(l1)+12)
j=b+144
k=b+96
f=b+48
as=i
Z: *_i32(a,uint32(j))=0
if n!=0{goto aa
}
ab: *_i32(a,uint32(f))=0
switch as-1{case 0:goto ac
case 1:goto ad
case 2:goto ae
case 3:goto af
case 4:goto ag
case 5:goto ah
case 6:goto ai
case 7:goto aj
default:}
cZ=Fn30807(m,f,n,f,j,k)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
p=cZ
c: *_i32(a,uint32(f))=p
ak:au=4
bf=as+1
if bf!=9{j=j+au
k=k+au
f=f+au
as=bf
goto Z
}
C=bd
av=25723604
Q=0
aw=2
al:dh= *_i32(a,uint32(av))
ah=dh-3
if 1<uint32(ah){goto t
}
if C&255==0{goto t
}
ai=1
R=aw
k:bo=Q+4
if bo!=36{C=ai
av=av+8
Q=bo
aw=R
goto al
}
bp=R
am:bq= *_i32(a,uint32(b)+144)
if bq!=0{goto an
}
ao:br= *_i32(a,uint32(b)+148)
if br!=0{goto ap
}
aq:bs= *_i32(a,uint32(b)+152)
if bs!=0{goto ar
}
as:bt= *_i32(a,uint32(b)+156)
if bt!=0{goto at
}
au:bu= *_i32(a,uint32(b)+160)
if bu!=0{goto av
}
aw:bv= *_i32(a,uint32(b)+164)
if bv!=0{goto ax
}
ay:bw= *_i32(a,uint32(b)+168)
if bw!=0{goto az
}
aA:bx= *_i32(a,uint32(b)+172)
if bx!=0{goto aB
}
aC:by= *_i32(a,uint32(b)+176)
if by!=0{goto aD
}
aE:if bp==0{S=n
bD=ag
goto r
}
E=2
F=ae
G=af
goto e
g:ar=85
n=aa
ae=ab
af=ac
ag=ad
goto j
u:a5= *_i32(a,uint32(e)+20)
if a5!=0{goto aF
}
aG:a6=0
*_i32(a,uint32(e)+8)=a6
aq= *_i32(a,uint32(e)+4)
if aq==a6{aa=e
ab=u
ac=v
ad=i
goto g
}
a7= *_i32(a,uint32(e)+20)
if a7!=0{goto aH
}
a8=128
if uint32(a8)<=uint32(aq){goto aI
}
O=aq
aJ:if O==0{Z=O
goto v
}
cK= *_i32(a,uint32(e))
base.MemoryCopy(m,b+144,cK,O)
Z=O
v: *_i32(a,uint32(e)+8)=Z
if uint32(Z)<128{aa=e
ab=u
ac=v
ad=i
goto g
}
cL=int32(*_u8(a,uint32(b)+144))
if cL!=0{goto d
}
cM=int32(*_u8(a,uint32(b)+218))
if cM!=0{goto d
}
cN=int32(*_u8(a,uint32(b)+226))
if cN!=0{goto d
}
a9=int32(*_u8(a,uint32(b)+145))
if uint32((a9-34)&255)<223{goto d
}
cO=int32(*_u8(a,uint32(b)+207))
if cO!=0{goto d
}
cP=int32(*_u8(a,uint32(b+144+a9)+2))
if cP!=0{goto d
}
ba=int32(*_i8(a,uint32(b)+227))
if ba<0{goto d
}
cQ=int32(*_u8(a,uint32(b)+230))
cR=int32(*_u8(a,uint32(b)+228))
cS=int32(*_u8(a,uint32(b)+229))
bb=Fn30770(m,l0,e,(cQ|(cR<<16|ba<<24|cS<<8)+127)&2147483520+128,l2,l3)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
if bb&255!=2{P=bb
goto aK
}
d:cU=Fn30770(m,l0,e,0,l2,l3)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
P=cU
aK:bc=P&255
if bc==85{ar=P
n=e
ae=u
af=v
ag=i
goto j
}
if bc!=2{ay=P
bz=e
bA=u
bB=v
bC=i
goto s
}
ar=P
n=e
ae=u
af=v
ag=i
goto j
i:a3=B&255
switch a3-81{case 0,4:goto aL
case 1,2,3:E=B
F=s
G=t
goto e
default:}
if a3!=2{E=B
F=s
G=t
goto e
}
aL:if l4==0{aA=B
bG=s
bH=t
goto q
}
a4= *_i32(a,uint32(b)+8)
if a4!=0{e=a4
u=s
v=t
goto u
}
aa=0
ab=s
ac=t
ad=1
goto g
a:return 0
l:l= *_i32(a,uint32(l0))
aI= *_i32(a,uint32(l1))
if aI&8==0{goto w
}
r= *_i32(a,uint32(l1)+20)
if r==0{goto w
}
cg= *_i32(a,uint32(r))
ch=int32(*_u8(a,uint32(cg)))
if ch&1==0{goto aM
}
aJ=0
if aI&16!=0{goto aN
}
aK=aJ
aL=aJ
aO:aM=Fn30768(m,r,b+8,b+3,l2,aL,aK,b+4)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
if aM==0{bM=r
goto n
}
cl=int32(*_u8(a,uint32(b)+3))
X=aM
aN=cl
aP:L= *_i32(a,uint32(b)+8)
if L==0{K=X
y=b
V=r
W=l
goto f
}
aO= *_i32(a,uint32(L)+28)
aP= *_i32(a,uint32(L)+24)
if aP!=0{goto aQ
}
aR:if aN&255!=0{K=X
y=b
V=r
W=l
goto f
}
cn= *_i32(a,uint32(aO)+8)
m.T0[cn].(func(*base.Module,int32,int32))(m,aO,L)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
K=X
y=b
V=r
W=l
goto f
w:aQ= *_i32(a,uint32(l0)+16)
if aQ==0{goto aS
}
aR=l0+20
aS=11
Y=aR
aT=0
aT:z= *_i32(a,uint32(Y))
cp= *_i32(a,uint32(z))
cq=int32(*_u8(a,uint32(cp)))
if cq&1!=0{goto aU
}
an=aS
ao=aT
aV:a2=Y+4
if uint32(a2)<uint32(aR+aQ<<2){aS=an
Y=a2
aT=ao
goto aT
}
B=an
s=ao
t=l
goto i
aM:X=32
aN=al
goto aP
aN:ci= *_i32(a,uint32(l1)+24)
cj= *_i32(a,uint32(l1)+28)
aK=cj
aL=ci
goto aO
aQ:m.T0[aP].(func(*base.Module,int32))(m,L)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
goto aR
aS:E=11
F=i
G=l
goto e
aU:aU=0
cr=int32(*_u8(a,uint32(l1)))
if cr&16!=0{goto aW
}
aV=aU
aW=aU
aX:N=Fn30768(m,z,b+8,b+3,l2,aV,aW,b+4)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
if N==0{goto aY
}
if l4==0{A=N
goto h
}
cv= *_i32(a,uint32(Y))
cw= *_i32(a,uint32(cv))
cx= *_i32(a,uint32(cw)+8)
cy=Fn37990(m,cx,8914679)
a=m.M
if N&255!=142{A=N
goto h
}
if cy!=0{A=N
goto h
}
o= *_i32(a,uint32(b)+8)
aX= *_i32(a,uint32(o)+20)
if aX!=0{goto aZ
}
a0: *_i32(a,uint32(o)+8)=0
aY=Fn30769(m,l0,o,l2,l3)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
if aY!=0{A=aY
goto h
}
aZ= *_i32(a,uint32(o)+28)
cC=int32(*_u8(a,uint32(b)+3))
a0= *_i32(a,uint32(o)+24)
if a0!=0{goto a1
}
a2:a1=0
if cC&255!=0{g=a1
h=b
goto b
}
cE= *_i32(a,uint32(aZ)+8)
m.T0[cE].(func(*base.Module,int32,int32))(m,aZ,o)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
g=a1
h=b
goto b
aW:cs= *_i32(a,uint32(l1)+24)
ct= *_i32(a,uint32(l1)+28)
aV=cs
aW=ct
goto aX
aY:bM=z
goto n
h:if A&255!=2{B=A
s=z
t=l
goto i
}
an=A
ao=z
goto aV
aZ:am=0
cz=m.T0[aX].(func(*base.Module,int32,int32,int32,int32)int32)(m,o,am,am,am)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
if cz!=0{e=o
u=z
v=l
goto u
}
goto a0
a1:m.T0[a0].(func(*base.Module,int32))(m,o)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
goto a2
aF:ap=0
cG=m.T0[a5].(func(*base.Module,int32,int32,int32,int32)int32)(m,e,ap,ap,ap)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
if cG!=0{aa=e
ab=u
ac=v
ad=i
goto g
}
goto aG
aH:cI=m.T0[a7].(func(*base.Module,int32,int32,int32,int32)int32)(m,e,0,b+144,128)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
Z=cI
goto v
aI:O=a8
goto aJ
a3: *_i32(a,uint32(f))=85
goto ak
aa:be= *_i32(a,uint32(n)+20)
if be!=0{goto a4
}
a5: *_i32(a,uint32(n)+8)=0
goto ab
a4:at=0
cX=m.T0[be].(func(*base.Module,int32,int32,int32,int32)int32)(m,n,at,at,at)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
if cX!=0{goto a3
}
goto a5
aj:df=Fn30815(m,l0,f,w,j,k)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
p=df
goto c
ai:dd=Fn30814(m,l0,f,w,j,k)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
p=dd
goto c
ah:db=Fn30813(m,l0,f,w,j,k)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
p=db
goto c
ag:c9=Fn30812(m,l0,f,w,j,k)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
p=c9
goto c
af:c7=Fn30811(m,l0,f,w,j,k)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
p=c7
goto c
ae:c5=Fn30810(m,l0,f,w,j,k)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
p=c5
goto c
ad:c3=Fn30809(m,l0,f,w,j,k)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
p=c3
goto c
ac:c1=Fn30808(m,f,n,f,j,k)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
p=c1
goto c
t:di= *_i32(a,uint32(b+48+Q))
if di!=0{ai=C
R=aw
goto k
}
*_i32(a,uint32(b)+16)=4
bg= *_i32(a,uint32(b+144+Q))
if bg!=0{goto a6
}
dj= *_i32(a,uint32(l1)+12)
bh=dj
a7: *_i32(a,uint32(b)+28)=bh
dk=base.B2i32(uint32(ah)<2)
ax=Fn30747(m,l0,b+16,b+12)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
if ax!=0{goto a8
}
D= *_i32(a,uint32(b)+12)
dm= *_i32(a,uint32(b+96+Q))
bk=Fn30770(m,l0,D,dm,l2,l3)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
if D!=0{goto a9
}
ba:if bk==0{goto bb
}
if uint32(ah)<2{goto bc
}
bn=C
bd:ai=bn
R=bk
goto k
a6:bh=bg
goto a7
a8:if ax&255==81{goto be
}
bi=C
bf:if uint32(ah)<2{goto bg
}
bj=C
bh:ai=bj
R=ax
goto k
be:bi=1
goto bf
bg:bj=bi
goto bh
a9:bl= *_i32(a,uint32(D)+28)
bm= *_i32(a,uint32(D)+24)
if bm!=0{goto bi
}
bj:dp= *_i32(a,uint32(bl)+8)
m.T0[dp].(func(*base.Module,int32,int32))(m,bl,D)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
goto ba
bi:m.T0[bm].(func(*base.Module,int32))(m,D)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
goto bj
bb:bp=0
goto am
bc:bn=1
goto bd
an:dr= *_i32(a,uint32(c)+8)
m.T0[dr].(func(*base.Module,int32,int32))(m,c,bq)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
*_i32(a,uint32(b)+144)=0
goto ao
ap:dt= *_i32(a,uint32(c)+8)
m.T0[dt].(func(*base.Module,int32,int32))(m,c,br)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
*_i32(a,uint32(b)+148)=0
goto aq
ar:dv= *_i32(a,uint32(c)+8)
m.T0[dv].(func(*base.Module,int32,int32))(m,c,bs)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
*_i32(a,uint32(b)+152)=0
goto as
at:dx= *_i32(a,uint32(c)+8)
m.T0[dx].(func(*base.Module,int32,int32))(m,c,bt)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
*_i32(a,uint32(b)+156)=0
goto au
av:dz= *_i32(a,uint32(c)+8)
m.T0[dz].(func(*base.Module,int32,int32))(m,c,bu)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
goto aw
ax:dB= *_i32(a,uint32(c)+8)
m.T0[dB].(func(*base.Module,int32,int32))(m,c,bv)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
goto ay
az:dD= *_i32(a,uint32(c)+8)
m.T0[dD].(func(*base.Module,int32,int32))(m,c,bw)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
goto aA
aB:dF= *_i32(a,uint32(c)+8)
m.T0[dF].(func(*base.Module,int32,int32))(m,c,bx)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
goto aC
aD:dH= *_i32(a,uint32(c)+8)
m.T0[dH].(func(*base.Module,int32,int32))(m,c,by)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
goto aE
X:m.T0[bF].(func(*base.Module,int32))(m,S)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
goto Y
V:bJ=bI
goto W
C:m.T0[bL].(func(*base.Module,int32))(m,T)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
goto D
E:K=64
y=b
V=bM
W=l
goto f
F: *_i32(a,uint32(aC)+4)=x
goto G
x:I= *_i32(a,uint32(d)+96)
if I==0{g=H
h=b
goto b
}
b3= *_i32(a,uint32(d)+128)
b4= *_i32(a,uint32(b3)+64)
b5=1
*_i32(a,uint32(b3)+64)=b4-b5
if b5<b4{g=H
h=b
goto b
}
b6= *_i32(a,uint32(I)+16)
if b6==0{g=H
h=b
goto b
}
aF= *_i32(a,uint32(I)+8)
J=b6
bk:dZ= *_i32(a,uint32(J)+8)
if d!=dZ{goto bl
}
aj= *_i32(a,uint32(J)+4)
ak= *_i32(a,uint32(J))
if ak!=0{goto bm
}
*_i32(a,uint32(I)+16)=aj
bn:if aj!=0{goto bo
}
*_i32(a,uint32(I)+20)=ak
bp:d0= *_i32(a,uint32(aF)+8)
m.T0[d0].(func(*base.Module,int32,int32))(m,aF,J)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
Fn30773(m,aF,d,I)
a=m.M
d2=m.ExcPending
if d2!=0{goto a
}
g=H
h=b
goto b
H:bN=Fn30756(m,d,0)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
if bN!=0{H=bN
goto x
}
bO=Fn30771(m,d,b+144)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
if bO!=0{H=bO
goto x
}
dV= *_i32(a,uint32(b)+144)
*_i32(a,uint32(d)+88)=dV
goto I
J:bP=0-aE
*_u16(a,uint32(d)+74)=uint16(bP)
bQ=bP
goto K
M:bV=0
bW=bV-bU
*_u16(a,uint32(q))=uint16(bW)
bX=base.B2i32(base.I32_extend16_s(bW)<bV)
goto N
O: *_i32(a,uint32(bY))=0-bZ
goto P
Q: *_i32(a,uint32(b0))=0-b1
goto R
S:b9=0
*_i64(a,uint32(q)+8)=b9
*_i64(a,uint32(q))=b9
goto T
U: *_i32(a,uint32(l3))=d
g=0
h=b
goto b
bl:b7= *_i32(a,uint32(J)+4)
if b7!=0{J=b7
goto bk
}
g=H
h=b
goto b
bm: *_i32(a,uint32(ak)+4)=aj
goto bn
bo: *_i32(a,uint32(aj))=ak
goto bp
}
func Fn30769(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var a1,c,a2,d,o,Y,a3,a4,a5,Z,aa,i,x,p,ab,ac int32
var ad,a6,a7,a8,a9,ae,y,z,A,ba,bb,af,B,ag,bc,ah int32
var bd,be,ai,C,aj,D,E,ak,g,e,al,q,am,an,ao,bf int32
var bg,bh,bi,ap,j,F,aq,G,H,ar,I,bj,as,bk,bl,J int32
var at,K,au,bm,h,av,r,L,aw,bn,bo,bp,bq,ax,ay,az int32
var aA,N,aB,O,aC,s,k,aD,br,bs,bt,aE,aF,aG,P,aH int32
var aI,t,aJ,aK,aL,aM,aN,aO,aP,aQ,Q,R,S,u,v,aR int32
var f,l,T,aS,U,V,aT,aU,bu,bv,bw,w,bx,aV,by,bz int32
var bA,W,aW,bB,aX,aY,bC,bD,n,X,aZ,a0,bE,bF,bG,b int32
a1=m.G0
c=a1-16
m.G0=c
a2= *_i32(a,uint32(l1)+4)
d= *_i32(a,uint32(l1)+8)
if uint32(a2)<=uint32(d+3){goto e
}
o= *_i32(a,uint32(l0))
Y= *_i32(a,uint32(l1)+20)
if Y!=0{goto t
}
Z= *_i32(a,uint32(l1))
if Z!=0{goto u
}
*_i32(a,uint32(l1)+8)=d+4
X=2
f:aZ= *_i32(a,uint32(l1)+20)
if aZ!=0{goto v
}
bG= *_i32(a,uint32(l1)+4)
if uint32(d)<=uint32(bG){goto g
}
b=85
a:m.G0=c+16
return b
h:b=85
goto a
i:b=85
goto a
j:x= *_i32(a,uint32(aa))
p=i+4
*_i32(a,uint32(l1)+8)=p
ab=8
if int32(uint32((x^base.I32_rotr(x,int32(16)))&-16711936)>>(uint(ab)%32))^base.I32_rotr(x,ab)!=1954115633{X=2
goto f
}
ac= *_i32(a,uint32(l1)+4)
if uint32(ac)<=uint32(i+5){goto h
}
ad= *_i32(a,uint32(l1)+20)
if ad!=0{goto w
}
ae= *_i32(a,uint32(l1))
if ae==0{goto x
}
y=ae+p
z=p
A=0
y:ba=int32(*_u8(a,uint32(y)+1))
bb=int32(*_u8(a,uint32(y)))
*_i32(a,uint32(l1)+8)=z+2
af=8
B=z+af
ag=ba|bb<<(uint(af)%32)
if A==0{goto z
}
ah=0
bd=m.T0[A].(func(*base.Module,int32,int32,int32,int32)int32)(m,l1,B,ah,ah)
a=m.M
be=m.ExcPending
if be!=0{goto b
}
if bd==0{D=B
E=ag
goto k
}
b=85
goto a
e:b=85
goto a
t:a3=m.T0[Y].(func(*base.Module,int32,int32,int32,int32)int32)(m,l1,d,c+12,4)
a=m.M
a4=m.ExcPending
if a4!=0{goto b
}
if a3!=4{goto e
}
a5= *_i32(a,uint32(l1)+8)
aa=c+12
i=a5
goto j
b:return 0
u:aa=Z+d
i=d
goto j
k: *_i32(a,uint32(l1)+8)=D
ak=142
if E==0{b=ak
goto a
}
if 0<l2{goto A
}
g=l2
B:e=D
al=E
q= -1
am=0
C:an= *_i32(a,uint32(l1)+4)
if uint32(an)<=uint32(e+3){goto i
}
ao= *_i32(a,uint32(l1)+20)
if ao!=0{goto D
}
ap= *_i32(a,uint32(l1))
if ap==0{goto E
}
j=e
F=0
aq=ap+e
F:G= *_i32(a,uint32(aq))
*_i32(a,uint32(l1)+8)=j+4
H=8
ar=int32(uint32((G^base.I32_rotr(G,int32(16)))&-16711936)>>(uint(H)%32))^base.I32_rotr(G,H)
I=j+H
if F==0{goto G
}
as=0
bk=m.T0[F].(func(*base.Module,int32,int32,int32,int32)int32)(m,l1,I,as,as)
a=m.M
bl=m.ExcPending
if bl!=0{goto b
}
if bk==0{goto H
}
b=85
goto a
l:if uint32(C)<=uint32(ai){D=C
E=aj
goto k
}
b=85
goto a
x: *_i32(a,uint32(l1)+8)=i+6
ai=ac
C=i+12
aj=0
goto l
w:a6=m.T0[ad].(func(*base.Module,int32,int32,int32,int32)int32)(m,l1,p,c+12,2)
a=m.M
a7=m.ExcPending
if a7!=0{goto b
}
if a6!=2{goto h
}
a8= *_i32(a,uint32(l1)+8)
a9= *_i32(a,uint32(l1)+20)
y=c+12
z=a8
A=a9
goto y
z:bc= *_i32(a,uint32(l1)+4)
ai=bc
C=B
aj=ag
goto l
A:g=l2&65535
goto B
I:aS=8
U= *_i32(a,uint32(l1)+4)
if uint32(U)<uint32(l){b=aS
goto a
}
if uint32(U-l)<uint32(f){b=aS
goto a
}
V=d+l
aT= *_i32(a,uint32(l1)+20)
if aT!=0{goto J
}
if uint32(V)<=uint32(U){goto m
}
b=85
goto a
n: *_i32(a,uint32(l1)+8)=h
if uint32(r)<=uint32(av+11){goto o
}
aw= *_i32(a,uint32(l1)+20)
if aw!=0{goto K
}
ax= *_i32(a,uint32(l1))
if ax==0{goto L
}
ay=h
az=r
aA=h+ax
M:N= *_i32(a,uint32(aA))
aB=8
O=ay
aC=az
s=int32(uint32((N^base.I32_rotr(N,int32(16)))&-16711936)>>(uint(aB)%32))^base.I32_rotr(N,aB)
N:k=O+4
*_i32(a,uint32(l1)+8)=k
if uint32(aC)<=uint32(O+7){goto p
}
aD= *_i32(a,uint32(l1)+20)
if aD!=0{goto O
}
aE= *_i32(a,uint32(l1))
if aE==0{goto P
}
aF=k
aG=aE+k
Q:P= *_i32(a,uint32(aG))
aH=8
aI=aF
t=int32(uint32((P^base.I32_rotr(P,int32(16)))&-16711936)>>(uint(aH)%32))^base.I32_rotr(P,aH)
R:aJ=aI+4
*_i32(a,uint32(l1)+8)=aJ
if L!=1415139377{goto S
}
aO=24
aP=t-aO
aQ=s+aO
Q=0
if g<Q{f=aP
l=aQ
T=Q
goto c
}
R=aP
S=aQ
u=q+1
v=Q
q:if base.B2i32(g==u)&base.B2i32(0<=g)!=0{f=R
l=S
T=v
goto c
}
aR=al-1
if aR==0{b=ak
goto a
}
e=aJ
al=aR
q=u
am=v
goto C
H:bm= *_i32(a,uint32(l1)+4)
h=I
av=j
r=bm
L=ar
goto n
r:if uint32(J)<=uint32(K){h=J
av=at
r=K
L=au
goto n
}
b=85
goto a
E: *_i32(a,uint32(l1)+8)=e+4
J=e+8
at=e
K=an
au=0
goto r
D:bf=m.T0[ao].(func(*base.Module,int32,int32,int32,int32)int32)(m,l1,e,c+12,4)
a=m.M
bg=m.ExcPending
if bg!=0{goto b
}
if bf!=4{goto i
}
bh= *_i32(a,uint32(l1)+20)
bi= *_i32(a,uint32(l1)+8)
j=bi
F=bh
aq=c+12
goto F
G:bj= *_i32(a,uint32(l1)+4)
J=I
at=j
K=bj
au=ar
goto r
L:O=h
aC=r
s=0
goto N
o:b=85
goto a
K:bn=m.T0[aw].(func(*base.Module,int32,int32,int32,int32)int32)(m,l1,h,c+12,4)
a=m.M
bo=m.ExcPending
if bo!=0{goto b
}
if bn!=4{goto o
}
bp= *_i32(a,uint32(l1)+4)
bq= *_i32(a,uint32(l1)+8)
ay=bq
az=bp
aA=c+12
goto M
P:aI=k
t=0
goto R
p:b=85
goto a
O:br=m.T0[aD].(func(*base.Module,int32,int32,int32,int32)int32)(m,l1,k,c+12,4)
a=m.M
bs=m.ExcPending
if bs!=0{goto b
}
if br!=4{goto p
}
bt= *_i32(a,uint32(l1)+8)
aF=bt
aG=c+12
goto Q
c:goto I
S:if L!=1128875040{R=t
S=s
u=q
v=am
goto q
}
aK=22
aL=t-aK
aM=s+aK
aN=1
if g<0{f=aL
l=aM
T=aN
goto c
}
R=aL
S=aM
u=q+1
v=aN
goto q
m: *_i32(a,uint32(l1)+8)=V
if 0<f{goto T
}
if f==0{goto U
}
b=6
goto a
J:aU=0
bu=m.T0[aT].(func(*base.Module,int32,int32,int32,int32)int32)(m,l1,V,aU,aU)
a=m.M
bv=m.ExcPending
if bv!=0{goto b
}
if bu==0{goto m
}
b=85
goto a
d:if n&255!=2{b=n
goto a
}
X=n
goto f
s:if T!=0{goto V
}
aY=9418382
W:bC=Fn30844(m,l0,aX,f,g&(g>>31),aY,l3)
a=m.M
bD=m.ExcPending
if bD!=0{goto b
}
n=bC
goto d
U:W=0
aW=Fn30801(m,l1,W,W)
a=m.M
bB=m.ExcPending
if bB!=0{goto b
}
if aW!=0{n=aW
goto d
}
aX=W
goto s
X:aV=Fn30801(m,l1,w,f)
a=m.M
by=m.ExcPending
if by!=0{goto b
}
if aV==0{aX=w
goto s
}
bz= *_i32(a,uint32(o)+8)
m.T0[bz].(func(*base.Module,int32,int32))(m,o,w)
a=m.M
bA=m.ExcPending
if bA!=0{goto b
}
n=aV
goto d
T:bw= *_i32(a,uint32(o)+4)
w=m.T0[bw].(func(*base.Module,int32,int32)int32)(m,o,f)
a=m.M
bx=m.ExcPending
if bx!=0{goto b
}
if w!=0{goto X
}
b=64
goto a
V:aY=9019902
goto W
g: *_i32(a,uint32(l1)+8)=d
b=X
goto a
v:a0=0
bE=m.T0[aZ].(func(*base.Module,int32,int32,int32,int32)int32)(m,l1,d,a0,a0)
a=m.M
bF=m.ExcPending
if bF!=0{goto b
}
if bE==0{goto g
}
b=85
goto a
}
func Fn30770(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var bO,d,B,ai,bP,b,aj,ak,bQ,bR,al,bS,O,C,am,an int32
var bT,bU,ao,ap,q,bV,D,aq,ar,as,at,bW,bX,au,av,bY int32
var aw,i,bZ,b0,b1,j,ax,b2,ay,az,b3,aA,E,b4,b5,b6 int32
var F,aB,aC,r,aD,aE,b7,b8,b9,ca,aF,cb,aG,cc,aH,aI int32
var aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW,cd,ce int32
var cf,cg,ch,ci,cj,ck,cl,cm,cn,co,cp,cq,cr,cs,ct,P int32
var aX,aY,cu,cv,cw,cx,cy,aZ,a0,G,a1,a2,cz,cA,cB,c int32
var a3,a4,a5,cC,cD,s,a6,a7,Q,H,R,a8,a9,g,ba,bb int32
var cE,cF,cG,bc,bd,be,cH,cI,cJ,bf,bg,t,cK,cL,cM,bh int32
var S,bi,u,bj,v,cN,e,cO,bk,cP,T,h,k,I,l,bl int32
var U,bm,bn,cQ,cR,cS,V,cT,cU,cV,cW,cX,w,bo,x,bp int32
var W,cY,cZ,c0,bq,br,c1,bs,J,bt,bu,bv,bw,bx,c2,X int32
var Y,by,Z,bz,y,aa,ab,bA,c3,bB,ac,c4,c5,c6,c7,c8 int32
var z,bC,c9,ad,ae,af,ag,K,L,bD,bE,da,db,dc,n,dd int32
var bF,de,df,ah,bG,bH,dg,dh,di,dj,A,dk,bI,dl,dm,dn int32
var do,bJ,bK,dp,dq,bL,f,dr,ds,bM,dt,du,bN,o,dv,dw int32
var N,dx,p int32
bO=m.G0
d=bO-32
m.G0=d
B= *_i32(a,uint32(l0))
ai=d+16
bP=m.G0
b=bP-48
m.G0=b
aj= *_i32(a,uint32(l1)+20)
if aj!=0{goto q
}
al= *_i32(a,uint32(l1)+4)
if uint32(l2)<=uint32(al){O=al
goto j
}
c=85
b:m.G0=b+48
if c!=0{p=c
goto f
}
a3=1
a4= *_i32(a,uint32(d)+20)
a5= *_i32(a,uint32(d)+16)
cC=Fn30805(m,l0,l1,a4,a5,1347375956,a3,d+12,d+8)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
if cC==0{goto r
}
bC=Fn30805(m,l0,l1,a4,a5,1936092788,0,d+12,d+8)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
if bC!=0{p=bC
goto f
}
ad= *_i32(a,uint32(d)+12)
ae= *_i32(a,uint32(d)+8)
af=base.I32_rem_s(l3,ae)
ag=af>>31^af
if ag<ae{goto s
}
bL=1
if ad==0{p=bL
goto f
}
f=bL
d:dr= *_i32(a,uint32(B)+8)
m.T0[dr].(func(*base.Module,int32,int32))(m,B,ad)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
if f!=0{p=f
goto f
}
bM= *_i32(a,uint32(l4))
*_i32(a,uint32(bM)+4)=af
*_i32(a,uint32(bM))=ae
t:p=0
f:m.G0=d+32
return p
j: *_i32(a,uint32(l1)+8)=l2
*_i32(a,uint32(b)+44)=0
C=85
if uint32(O)<=uint32(l2){c=C
goto b
}
am= *_i32(a,uint32(l1)+20)
if am!=0{goto u
}
ao=16
ap=O-l2
if uint32(ao)<=uint32(ap){goto v
}
q=ap
w:if q==0{D=q
goto k
}
bV= *_i32(a,uint32(l1))
base.MemoryCopy(m,b+16,bV+l2,q)
D=q
k: *_i32(a,uint32(l1)+8)=l2+D
if uint32(D)<16{c=C
goto b
}
aq=int32(*_i8(a,uint32(b)+16))
if aq<0{goto x
}
ar=int32(*_i8(a,uint32(b)+20))
if ar<0{goto y
}
as=int32(*_i8(a,uint32(b)+24))
if as<0{goto z
}
at=int32(*_i8(a,uint32(b)+28))
if at<0{goto A
}
bW=int32(*_u8(a,uint32(b)+19))
bX=int32(*_u8(a,uint32(b)+17))
au=16
av=24
bY=int32(*_u8(a,uint32(b)+18))
aw=8
i=bW|(bX<<(uint(au)%32)|aq<<(uint(av)%32)|bY<<(uint(aw)%32))
*_i32(a,uint32(ai))=i
bZ=int32(*_u8(a,uint32(b)+23))
b0=int32(*_u8(a,uint32(b)+21))
b1=int32(*_u8(a,uint32(b)+22))
j=bZ|(b0<<(uint(au)%32)|ar<<(uint(av)%32)|b1<<(uint(aw)%32))
if j==0{goto B
}
ax=int32(*_u8(a,uint32(b)+31))
b2=int32(*_u8(a,uint32(b)+29))
ay=16
az=24
b3=int32(*_u8(a,uint32(b)+30))
aA=8
E=ax|(b2<<(uint(ay)%32)|at<<(uint(az)%32)|b3<<(uint(aA)%32))
b4=int32(*_u8(a,uint32(b)+27))
b5=int32(*_u8(a,uint32(b)+25))
b6=int32(*_u8(a,uint32(b)+26))
F=b4|(b5<<(uint(ay)%32)|as<<(uint(az)%32)|b6<<(uint(aA)%32))
if uint32(i)<uint32(j){goto C
}
if j<=i-E{goto l
}
c=2
goto b
D:bS= *_i32(a,uint32(l1)+4)
O=bS
goto j
q:ak=0
bQ=m.T0[aj].(func(*base.Module,int32,int32,int32,int32)int32)(m,l1,l2,ak,ak)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
if bQ==0{goto D
}
c=85
goto b
a:return 0
u:an=16
bT=m.T0[am].(func(*base.Module,int32,int32,int32,int32)int32)(m,l1,l2,b+an,an)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
D=bT
goto k
v:q=ao
goto w
x:c=2
goto b
y:c=2
goto b
z:c=2
goto b
A:c=2
goto b
B:c=2
goto b
l:if uint32(F^2147483647)<uint32(i){goto E
}
if uint32(E^2147483647)<uint32(j){goto F
}
if i+F^2147483647<l2{goto G
}
if j+E^2147483647<l2{goto H
}
aB=l2+i
aC= *_i32(a,uint32(l1)+4)
if uint32(aC)<uint32(F+aB){goto I
}
r=l2+j
if uint32(aC)<uint32(E+r){goto J
}
*_i32(a,uint32(ai))=aB
aD= *_i32(a,uint32(l1)+20)
if aD!=0{goto K
}
ca= *_i32(a,uint32(l1)+4)
if uint32(ca)<uint32(r){c=C
goto b
}
aF=ax
L: *_i32(a,uint32(l1)+8)=r
cb=aF+1
*_u8(a,uint32(b)+15)=uint8(cb)
aG=Fn30801(m,l1,b,16)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
if aG!=0{c=aG
goto b
}
aH=int32(*_u8(a,uint32(b)))
aI=int32(*_u8(a,uint32(b)+1))
aJ=int32(*_u8(a,uint32(b)+2))
aK=int32(*_u8(a,uint32(b)+3))
aL=int32(*_u8(a,uint32(b)+4))
aM=int32(*_u8(a,uint32(b)+5))
aN=int32(*_u8(a,uint32(b)+6))
aO=int32(*_u8(a,uint32(b)+7))
aP=int32(*_u8(a,uint32(b)+8))
aQ=int32(*_u8(a,uint32(b)+9))
aR=int32(*_u8(a,uint32(b)+10))
aS=int32(*_u8(a,uint32(b)+11))
aT=int32(*_u8(a,uint32(b)+12))
aU=int32(*_u8(a,uint32(b)+13))
aV=int32(*_u8(a,uint32(b)+15))
aW=int32(*_u8(a,uint32(b)+14))
if aH|(aI|(aJ|(aK|(aL|(aM|(aN|(aO|(aP|(aQ|(aR|(aS|(aT|(aU|(aV|aW))))))))))))))==0{goto m
}
cd=int32(*_u8(a,uint32(b)+31))
ce=int32(*_u8(a,uint32(b)+30))
cf=int32(*_u8(a,uint32(b)+29))
cg=int32(*_u8(a,uint32(b)+28))
ch=int32(*_u8(a,uint32(b)+27))
ci=int32(*_u8(a,uint32(b)+26))
cj=int32(*_u8(a,uint32(b)+25))
ck=int32(*_u8(a,uint32(b)+24))
cl=int32(*_u8(a,uint32(b)+23))
cm=int32(*_u8(a,uint32(b)+22))
cn=int32(*_u8(a,uint32(b)+21))
co=int32(*_u8(a,uint32(b)+20))
cp=int32(*_u8(a,uint32(b)+19))
cq=int32(*_u8(a,uint32(b)+18))
cr=int32(*_u8(a,uint32(b)+17))
cs=int32(*_u8(a,uint32(b)+16))
if base.B2i32(aV==cd)&base.B2i32(aW==ce)&base.B2i32(aU==cf)&base.B2i32(aT==cg)&base.B2i32(aS==ch)&base.B2i32(aR==ci)&base.B2i32(aQ==cj)&base.B2i32(aP==ck)&base.B2i32(aO==cl)&base.B2i32(aN==cm)&base.B2i32(aM==cn)&base.B2i32(aL==co)&base.B2i32(aK==cp)&base.B2i32(aJ==cq)&base.B2i32(aI==cr)&base.B2i32(aH==cs)!=0{goto m
}
c=2
goto b
C:if i<=j-F{goto l
}
c=2
goto b
E:c=2
goto b
F:c=2
goto b
G:c=2
goto b
H:c=2
goto b
I:c=2
goto b
J:c=2
goto b
K:aE=0
b7=m.T0[aD].(func(*base.Module,int32,int32,int32,int32)int32)(m,l1,r,aE,aE)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
if b7!=0{c=C
goto b
}
b9=int32(*_u8(a,uint32(b)+31))
aF=b9
goto L
m:ct= *_i32(a,uint32(l1)+8)
P=ct+8
aX= *_i32(a,uint32(l1)+20)
if aX!=0{goto M
}
cw= *_i32(a,uint32(l1)+4)
if uint32(cw)<uint32(P){goto n
}
N: *_i32(a,uint32(l1)+8)=P
n:cx=Fn30802(m,l1,b+44)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
aZ= *_i32(a,uint32(b)+44)
if aZ!=0{c=aZ
goto b
}
a0=base.I32_extend16_s(cx)
if a0<0{c=2
goto b
}
G=r+a0
a1= *_i32(a,uint32(l1)+20)
if a1!=0{goto O
}
cB= *_i32(a,uint32(l1)+4)
if uint32(cB)<uint32(G){c=85
goto b
}
P: *_i32(a,uint32(l1)+8)=G
*_i32(a,uint32(d+20))=G
c=0
goto b
M:aY=0
cu=m.T0[aX].(func(*base.Module,int32,int32,int32,int32)int32)(m,l1,P,aY,aY)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
if cu==0{goto N
}
goto n
O:a2=0
cz=m.T0[a1].(func(*base.Module,int32,int32,int32,int32)int32)(m,l1,G,a2,a2)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
if cz==0{goto P
}
c=85
goto b
i:if N!=0{p=N
goto f
}
dx= *_i32(a,uint32(l4))
*_i32(a,uint32(dx))=1
goto t
e:dv= *_i32(a,uint32(B)+8)
m.T0[dv].(func(*base.Module,int32,int32))(m,B,s)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
N=o
goto i
c:dt= *_i32(a,uint32(H)+8)
m.T0[dt].(func(*base.Module,int32,int32))(m,H,e)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
bN=1
if s==0{N=bN
goto i
}
o=bN
goto e
r:s= *_i32(a,uint32(d)+12)
a6=1
if uint32(a6)<uint32(l3+a6){z=a3
goto g
}
a7=10
Q= *_i32(a,uint32(d)+8)
if Q<=0{z=a7
goto g
}
H= *_i32(a,uint32(l0))
R=s
a8=Q
a9=0
Q:g= *_i32(a,uint32(R))
ba= *_i32(a,uint32(l1)+20)
if ba!=0{goto R
}
bc= *_i32(a,uint32(l1)+4)
if uint32(bc)<uint32(g){goto h
}
bd=bc
S: *_i32(a,uint32(l1)+8)=g
if uint32(bd)<=uint32(g+3){goto h
}
be= *_i32(a,uint32(l1)+20)
if be!=0{goto T
}
bf= *_i32(a,uint32(l1))
if bf==0{goto U
}
bg=g
t=g+bf
V:cK=int32(*_u8(a,uint32(t)+2))
cL=int32(*_u8(a,uint32(t)+3))
cM=int32(*_u8(a,uint32(t)+1))
bh=int32(*_u8(a,uint32(t)))
*_i32(a,uint32(l1)+8)=bg+4
if bh==0{S=cM<<16|bh<<24|cL|cK<<8
goto o
}
o=9
goto e
h:o=85
goto e
g:if s!=0{o=z
goto e
}
N=z
goto i
W:if uint32(u)<4{z=a7
goto g
}
v=u+2
cN= *_i32(a,uint32(H)+4)
e=m.T0[cN].(func(*base.Module,int32,int32)int32)(m,H,v)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
if e==0{goto X
}
bk=0
*_i32(a,uint32(e)+2)=bk
cP=384
*_u16(a,uint32(e))=uint16(cP)
T=s
h=bk
k=6
I=1
l=2
bl=Q
Y:U= *_i32(a,uint32(T))
bm= *_i32(a,uint32(l1)+20)
if bm!=0{goto Z
}
cS= *_i32(a,uint32(l1)+4)
if uint32(cS)<uint32(U){goto c
}
aa: *_i32(a,uint32(l1)+8)=U
V=Fn30806(m,l1,d+24)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
cU= *_i32(a,uint32(d)+24)
if cU!=0{goto c
}
if V<0{goto c
}
cV=Fn30802(m,l1,d+24)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
cX= *_i32(a,uint32(d)+24)
if cX!=0{goto c
}
*_i32(a,uint32(d)+24)=10
w=int32(uint32(cV)>>8)
if w!=0{goto ab
}
X=h
Y=k
by=I
Z=l
ac:bz=bl-1
if bz!=0{T=T+4
h=X
k=Y
I=by
l=Z
bl=bz
goto Y
}
y=X
aa=Y
ab=Z
ad:bA=aa+2
if uint32(v)<uint32(bA){goto c
}
c3=896
*_u16(a,uint32(e+aa))=uint16(c3)
bB=ab+3
if uint32(v)<uint32(bB){goto c
}
ac=e+ab
*_u8(a,uint32(ac))=uint8(y)
c4=int32(uint32(y)>>24)
*_u8(a,uint32(bB+e))=uint8(c4)
c5=int32(uint32(y)>>16)
*_u8(a,uint32(ac+2))=uint8(c5)
c6=int32(uint32(y)>>8)
*_u8(a,uint32(ac+1))=uint8(c6)
c7=Fn30844(m,l0,e,bA,0,9418382,l4)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
z=c7
goto g
R:bb=0
cE=m.T0[ba].(func(*base.Module,int32,int32,int32,int32)int32)(m,l1,g,bb,bb)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
if cE!=0{goto h
}
cG= *_i32(a,uint32(l1)+4)
bd=cG
goto S
o:bi=a9+6
if uint32(S^16777215)<uint32(bi){goto ae
}
u=S+bi
bj=a8-1
if bj!=0{R=R+4
a8=bj
a9=u
goto Q
}
goto W
U: *_i32(a,uint32(l1)+8)=g+4
S=0
goto o
T:cH=m.T0[be].(func(*base.Module,int32,int32,int32,int32)int32)(m,l1,g,d+28,4)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
if cH!=4{goto h
}
cJ= *_i32(a,uint32(l1)+8)
bg=cJ
t=d+28
goto V
ae:o=9
goto e
X:o=64
goto e
Z:bn=0
cQ=m.T0[bm].(func(*base.Module,int32,int32,int32,int32)int32)(m,l1,U,bn,bn)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
if cQ==0{goto aa
}
goto c
ab:bo=V-2
if uint32(bo)<=uint32(V){goto af
}
x=0
ag:if w==I{goto ah
}
bp=l+3
if uint32(v)<uint32(bp){goto c
}
W=e+l
*_u8(a,uint32(W))=uint8(h)
cY=int32(uint32(h)>>24)
*_u8(a,uint32(e+bp))=uint8(cY)
cZ=int32(uint32(h)>>16)
*_u8(a,uint32(W+2))=uint8(cZ)
c0=int32(uint32(h)>>8)
*_u8(a,uint32(W+1))=uint8(c0)
if w==5{y=h
aa=k
ab=l
goto ad
}
bq=k+6
if uint32(v)<uint32(bq){goto c
}
br=e+k
c1=128
*_u8(a,uint32(br))=uint8(c1)
bs=k+2
*_i32(a,uint32(e+bs))=0
*_u8(a,uint32(br+1))=uint8(w)
J=bq
bt=w
bu=bs
bv=x
ai:if uint32(u)<uint32(J){goto c
}
bw=x+J
if uint32(u)<uint32(bw){goto c
}
bx=Fn30801(m,l1,e+J,x)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
*_i32(a,uint32(d)+24)=bx
if bx!=0{goto c
}
X=bv
Y=bw
by=bt
Z=bu
goto ac
af:x=bo
goto ag
ah:J=k
bt=I
bu=l
bv=x+h
goto ai
s:K= *_i32(a,uint32(l0))
L= *_i32(a,uint32(ad+ag<<2))
bD= *_i32(a,uint32(l1)+20)
if bD!=0{goto aj
}
dc= *_i32(a,uint32(l1)+4)
if!(uint32(L)<=uint32(dc)){f=85
goto d
}
ak: *_i32(a,uint32(l1)+8)=L
n=Fn30806(m,l1,d+28)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
bF= *_i32(a,uint32(d)+28)
if bF!=0{f=bF
goto d
}
if n==0{goto al
}
if 16777215<uint32(n){goto am
}
de=Fn30769(m,l0,l1,ag,l4)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
if de==0{goto an
}
ah=L+4
bG= *_i32(a,uint32(l1)+20)
if bG!=0{goto ao
}
di= *_i32(a,uint32(l1)+4)
if uint32(ah)<=uint32(di){goto p
}
f=85
goto d
aj:bE=0
da=m.T0[bD].(func(*base.Module,int32,int32,int32,int32)int32)(m,l1,L,bE,bE)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
if da==0{goto ak
}
f=85
goto d
al:f=1
goto d
am:f=9
goto d
an:f=0
goto d
p: *_i32(a,uint32(l1)+8)=ah
dj= *_i32(a,uint32(K)+4)
A=m.T0[dj].(func(*base.Module,int32,int32)int32)(m,K,n)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
if A==0{goto ap
}
bI=Fn30801(m,l1,A,n)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
if bI!=0{goto aq
}
if 5<=uint32(n){goto ar
}
bK=8914679
as:dp=Fn30844(m,l0,A,n,0,bK,l4)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
f=dp
goto d
ao:bH=0
dg=m.T0[bG].(func(*base.Module,int32,int32,int32,int32)int32)(m,l1,ah,bH,bH)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
if dg==0{goto p
}
f=85
goto d
ap:f=64
goto d
aq:dm= *_i32(a,uint32(K)+8)
m.T0[dm].(func(*base.Module,int32,int32))(m,K,A)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
f=bI
goto d
ar:do= *_i32(a,uint32(A))
if do==1330926671{goto at
}
bJ=8914679
au:bK=bJ
goto as
at:bJ=8867288
goto au
}
func Fn30844(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var p,c,d,h,i,f,j,q,r,s,k,l,n,t,u,v int32
var b,w,x,y,o,z,A,e int32
var g int64
p=m.G0
c=p-32
m.G0=c
*_i32(a,uint32(c)+20)=0
d= *_i32(a,uint32(l0))
if l4!=0{goto d
}
l=2
e:if l1!=0{goto f
}
e=6
a:m.G0=c+32
return e
f:v= *_i32(a,uint32(d)+4)
b=m.T0[v].(func(*base.Module,int32,int32)int32)(m,d,40)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
if b==0{goto g
}
g=0
*_i64(a,uint32(b)+24)=g
*_i64(a,uint32(b)+32)=g
*_i64(a,uint32(b)+16)=g
*_i32(a,uint32(b)+12)=d
o=0
*_i32(a,uint32(b)+8)=o
*_i32(a,uint32(b)+4)=l2
*_i32(a,uint32(b))=l1
*_i32(a,uint32(b)+24)=19634
*_i32(a,uint32(c)+16)=b
*_i32(a,uint32(c))=l
z=Fn30767(m,l0,c,l3,l5,o)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
e=z
goto a
c:n=11
if l1==0{e=n
goto a
}
t= *_i32(a,uint32(d)+8)
m.T0[t].(func(*base.Module,int32,int32))(m,d,l1)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
e=n
goto a
d:h= *_i32(a,uint32(l0)+16)
if h==0{goto c
}
i=l0+20
f=i
h:j= *_i32(a,uint32(f))
q= *_i32(a,uint32(j))
r= *_i32(a,uint32(q)+8)
s=Fn37990(m,r,l4)
a=m.M
if s==0{*_i32(a,uint32(c)+20)=j
l=10
goto e
}
k=f+4
if uint32(k)<uint32(i+h<<2){f=k
goto h
}
goto c
b:return 0
g:x= *_i32(a,uint32(d)+8)
m.T0[x].(func(*base.Module,int32,int32))(m,d,l1)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
e=64
goto a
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
